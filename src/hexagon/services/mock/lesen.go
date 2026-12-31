package mock

import (
	"bytes"
	"context"
	"errors"
	"io"
	"slices"
	"strings"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/inbound"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/support"
)

// headerCoverage ist der Header der Coverage auf Collection und Anzahl (SPEC-197 Nr. 4).
const headerCoverage = "X-Recorder-Coverage"

// Attribute und Anfangswerte des Spans der Query (SPEC-290 Nr. 4): der Platzhalter `_.` ist nie der Name eines Sets, weil ein einfacher
// Name kein `.` enthält; `nicht_gelesen` steht, bis die Coverage gelesen ist.
const (
	attrEntitySet        = "recorder.entity_set"
	attrCoverageStatus   = "recorder.coverage_status"
	platzhalterSet       = "_."
	coverageNichtGelesen = "nicht_gelesen"
)

// headerEtag ist die Kopfzeile des ETag (SPEC-281 Nr. 1).
const headerEtag = "ETag"

// lauf trägt, was die Schritte nach dem Lesen des Modells brauchen: nur Werte (SPEC-195 Nr. 12).
type lauf struct {
	kopf     bool
	rohQuery string
	d        Dienst
	w        model.Workspace
	u        model.ODataURL
	modell   model.ServiceModel
	set      string
	typ      model.EntityType
	accept   []string
	// span ist der Span der Query (SPEC-290); die Mutation führt ihn nicht und liest die Coverage über liesCoverage.
	span support.Span
}

// frage führt Collection, Entity und Anzahl unter dem Span `odata.mock.query` aus (SPEC-290): der Span beginnt nach dem Lesen des
// Workspace und endet mit der Rückkehr, auf jedem Weg; das `ctx` des Spans verwirft der Dienst.
func (m *Mocker) frage(ctx context.Context, a inbound.Anfrage, d Dienst, w model.Workspace, u model.ODataURL) (inbound.Antwort, error) {
	span := m.querySpan(ctx)
	defer span.End()
	s, err := m.holeService(ctx, d)
	if err != nil {
		return inbound.Antwort{}, err
	}
	return m.lese(ctx, a, d, w, s, u, span)
}

func (m *Mocker) querySpan(ctx context.Context) support.Span {
	_, span := m.k.Telemetrie.StartSpan(ctx, support.SpanMockQuery,
		support.Str(attrEntitySet, platzhalterSet), support.Str(attrCoverageStatus, coverageNichtGelesen))
	return span
}

// lese beantwortet Collection, Entity und Anzahl (SPEC-196, SPEC-197, SPEC-198): das Modell, das Entity-Set, dann der
// Ablauf der Art. Das Modell lebt nur für den Aufruf. Der Name des Sets aus dem Modell, nicht der des Requests, ist das Attribut des Spans.
func (m *Mocker) lese(ctx context.Context, a inbound.Anfrage, d Dienst, w model.Workspace, s model.Service, u model.ODataURL, span support.Span) (inbound.Antwort, error) {
	l, err := m.leseLauf(ctx, a, d, w, s, u, span)
	if err != nil {
		return inbound.Antwort{}, err
	}
	if l.set == "" {
		if !u.FormatJSON {
			return inbound.Antwort{}, mitCode(model.CodeE6005, &model.URLFehler{Ursache: model.URLWert, Ort: "query"})
		}
		x := u.Ressource.Schluessel[0].Literal.Text
		return sapSchluessel(ctx, l.kopf, d, l.modell, strings.ReplaceAll(x[1:len(x)-1], "''", "'"))
	}
	switch u.Ressource.Art {
	case model.RessourceMenge:
		return m.collection(ctx, l)
	case model.RessourceAnzahl:
		return m.anzahl(ctx, l)
	}
	return m.entity(ctx, l)
}

// leseLauf prüft das Modell und den Set-Typ vor allen Daten- und Paging-Tokenprüfungen.
func (m *Mocker) leseLauf(ctx context.Context, a inbound.Anfrage, d Dienst, w model.Workspace, s model.Service, u model.ODataURL, span support.Span) (lauf, error) {
	modell, bericht, err := m.ladeModell(ctx, d, s)
	if err != nil {
		return lauf{}, err
	}
	set, ok := modell.EntitySet(u.Ressource.EntitySet)
	if !ok && istSAPAbruf(d, u.Ressource) {
		return lauf{kopf: a.Methode == "HEAD", d: d, u: u, modell: modell}, nil
	}
	if !ok {
		return lauf{}, mitCode(ohneSet(bericht, u.Ressource.EntitySet), nil)
	}
	span.Set(support.Str(attrEntitySet, set.Name))
	typ, ok := modell.EntityType(set.EntityType)
	if !ok {
		return lauf{}, mitCode(model.CodeE9001, nil)
	}
	if d.Zeitfenster && u.Zeit.Angegeben() && u.Ressource.Art != model.RessourceEntity && (!typ.Gestaffelt() || u.Optionen.Expand != nil) {
		return lauf{}, zeitFehler(a.RawQuery)
	}
	return lauf{kopf: a.Methode == "HEAD", rohQuery: a.RawQuery, d: d, w: w, u: u, modell: modell, set: set.Name, typ: typ, accept: werteVon(a.Header, "accept"), span: span}, nil
}

// ohneSet ist der Code eines Namens, den das Modell nicht als Entity-Set führt: der eines Funktionsimports, bytegleich, ist
// nicht unterstützt, jeder andere nicht vorhanden (SPEC-174 Nr. 7).
func ohneSet(bericht model.ValidierungsBericht, name string) model.Code {
	if slices.Contains(bericht.Funktionsimporte, name) {
		return model.CodeE6001
	}
	return model.CodeE6008
}

// ladeModell öffnet den Blob, liest Modell und Bericht und schließt den Strom genau einmal (SPEC-196 Nr. 2).
func (m *Mocker) ladeModell(ctx context.Context, d Dienst, s model.Service) (model.ServiceModel, model.ValidierungsBericht, error) {
	var leer model.ServiceModel
	strom, err := m.k.Blobs.Open(ctx, s.MetadataBlob)
	if err != nil {
		return leer, model.ValidierungsBericht{}, abbilden(err, outbound.GegenstandSonstiges)
	}
	modell, bericht, err := d.Codecs.Metadaten.ParseMetadata(ctx, strom, m.k.MaxBytes)
	_ = strom.Close()
	if err != nil {
		return leer, model.ValidierungsBericht{}, abbilden(err, outbound.GegenstandSonstiges)
	}
	return modell, bericht, nil
}

// kontextFehler sagt, ob err einen Kontextfehler enthält (SPEC-109 Nr. 6).
func kontextFehler(err error) bool {
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}

// nichtGefunden sagt, ob err die fehlende Zeile des Speichers ist; ein Kontextfehler daneben gewinnt.
func nichtGefunden(err error) bool {
	return errors.Is(err, outbound.ErrNichtGefunden) && !kontextFehler(err)
}

// coverage liest den Zustand des Sets an der Baseline des Workspace und setzt ihn als Attribut des Spans (SPEC-290 Nr. 4 b), vor der
// Entscheidung des strikten Modus; ein Lesefehler und ein Status außerhalb der drei lassen `nicht_gelesen` stehen.
func (m *Mocker) coverage(ctx context.Context, l lauf) (model.CoverageStatus, error) {
	status, err := m.liesCoverage(ctx, l)
	if err == nil {
		l.span.Set(support.Str(attrCoverageStatus, string(status)))
	}
	return status, err
}

// liesCoverage liest den Zustand des Sets an der Baseline des Workspace (SPEC-197 Nr. 1); kein Eintrag ist `unknown`.
func (m *Mocker) liesCoverage(ctx context.Context, l lauf) (model.CoverageStatus, error) {
	c, err := m.k.Coverage.Get(ctx, l.w.BaselineSnapshotID, l.set)
	switch {
	case nichtGefunden(err):
		return model.CoverageUnknown, nil
	case err != nil:
		return "", abbilden(err, outbound.GegenstandSonstiges)
	case !slices.Contains(model.AlleCoverageStatus(), c.Status):
		return "", mitCode(model.CodeE9001, nil)
	}
	return c.Status, nil
}

// vorErgebnis ist der gemeinsame Anfang von Collection und Anzahl: Coverage vor der Ausführung (SPEC-197 Nr. 2),
// ListSet genau einmal, Deuten und die Pflichten 1, 3 e und 3 f (SPEC-196 Nr. 3, 4).
func (m *Mocker) vorErgebnis(ctx context.Context, l lauf) (model.CoverageStatus, []model.Entity, func(string) bool, error) {
	status, err := m.coverage(ctx, l)
	if err != nil {
		return "", nil, nil, err
	}
	if status != model.CoverageComplete && m.k.StrictCoverage {
		return "", nil, nil, mitCode(model.CodeE6003, nil)
	}
	liste, err := m.k.Entities.ListSet(ctx, l.w.ID, l.set)
	if err != nil {
		return "", nil, nil, abbilden(err, outbound.GegenstandWorkspace)
	}
	entities, err := deuteListe(l, liste)
	if err != nil {
		return "", nil, nil, err
	}
	beobachtet := maske(liste, status)
	if l.d.Zeitfenster && l.typ.Gestaffelt() {
		entities, err = m.zeitfenster(l, entities, beobachtet)
		if err != nil {
			return "", nil, nil, err
		}
	}
	return status, entities, beobachtet, nil
}

// collection beantwortet die Collection (SPEC-196 Nr. 5).
func (m *Mocker) collection(ctx context.Context, l lauf) (inbound.Antwort, error) {
	seite, err := leseBlaetterSeite(l)
	if err != nil {
		return inbound.Antwort{}, err
	}
	status, entities, beobachtet, err := m.vorErgebnis(ctx, l)
	if err != nil {
		return inbound.Antwort{}, err
	}
	o := l.u.Optionen
	opt := model.Optionen{Filter: o.Filter, OrderBy: o.OrderBy, Top: o.Top, Skip: o.Skip, Select: o.Select}
	var erg model.Ergebnis
	folge := ""
	if seite.modus == model.BlaetternCursor {
		erg, folge, err = m.cursorErgebnis(l, seite, entities, opt, beobachtet)
	} else {
		erg, err = fuehreAus(l.typ, entities, opt, beobachtet)
		if err == nil && l.d.PageSize > 0 {
			folge = m.schneideSeite(l, seite, &erg)
		}
	}
	if err != nil {
		return inbound.Antwort{}, err
	}
	return m.schreibeCollection(ctx, l, seite.modus, erg, folge, status)
}

// schreibeCollection übergibt die bereits bestimmte Seite und bildet die Antwort samt Paging-Kopf (SPEC-177 Nr. 3/8).
func (m *Mocker) schreibeCollection(ctx context.Context, l lauf, modus model.BlaetternModus, erg model.Ergebnis, folge string, status model.CoverageStatus) (inbound.Antwort, error) {
	o := l.u.Optionen
	var buf bytes.Buffer
	dar, err := l.d.Codecs.Schreiber.SchreibeCollection(ctx, &buf, l.modell, model.CollectionAntwort{
		Wurzel:    m.wurzel(l.d),
		Set:       l.set,
		Entities:  erg.Entities,
		FolgeLink: folge,
		Anzahl:    model.Anzahl{Vorhanden: o.Count.Gesetzt && o.Count.Wert, Wert: int64(erg.Anzahl)},
		Auswahl:   auswahl(o.Select),
		Accept:    l.accept,
	})
	if err != nil {
		return inbound.Antwort{}, abbilden(err, outbound.GegenstandSonstiges)
	}
	a, err := liefere(l, dar, buf.Bytes(), string(status), "")
	if err == nil && l.d.PageSize > 0 {
		a.Header["X-SF-Paging"] = []string{string(modus)}
	}
	return a, err
}

// anzahl beantwortet `/$count`: wie die Collection, der Interpreter erhält allein den Filter (SPEC-196 Nr. 6).
func (m *Mocker) anzahl(ctx context.Context, l lauf) (inbound.Antwort, error) {
	if l.u.Blaettern.Token != "" {
		return inbound.Antwort{}, optionBlaettern(blaetterOrt(l.rohQuery, "$skiptoken"))
	}
	status, entities, beobachtet, err := m.vorErgebnis(ctx, l)
	if err != nil {
		return inbound.Antwort{}, err
	}
	erg, err := fuehreAus(l.typ, entities, model.Optionen{Filter: l.u.Optionen.Filter}, beobachtet)
	if err != nil {
		return inbound.Antwort{}, err
	}
	var buf bytes.Buffer
	dar, err := l.d.Codecs.Schreiber.SchreibeAnzahl(ctx, &buf, int64(erg.Anzahl))
	if err != nil {
		return inbound.Antwort{}, abbilden(err, outbound.GegenstandSonstiges)
	}
	return liefere(l, dar, buf.Bytes(), string(status), "")
}

// entity beantwortet den Einzel-Lookup (SPEC-196 Nr. 7).
func (m *Mocker) entity(ctx context.Context, l lauf) (inbound.Antwort, error) {
	schluessel, ok := bildeSchluessel(l.typ, l.u.Ressource.Schluessel)
	if !ok {
		return inbound.Antwort{}, mitCode(model.CodeE6005, nil)
	}
	if l.u.Optionen.Filter != nil {
		return inbound.Antwort{}, mitCode(model.CodeE6001, nil)
	}
	if l.u.Blaettern != (model.Blaettern{}) {
		return inbound.Antwort{}, optionBlaettern(blaetterOrt(l.rohQuery, "$skiptoken", "paging", "customPageSize"))
	}
	if l.d.Zeitfenster && l.u.Zeit.Angegeben() {
		return inbound.Antwort{}, zeitFehler(l.rohQuery)
	}
	es, err := m.k.Entities.Get(ctx, l.w.ID, l.set, schluessel)
	switch {
	case nichtGefunden(err):
		return m.ohneTreffer(ctx, l)
	case err != nil:
		return inbound.Antwort{}, abbilden(err, outbound.GegenstandWorkspace)
	case es.Deleted:
		return inbound.Antwort{}, mitCode(model.CodeE6008, nil)
	}
	entities, err := deuteListe(l, []model.EntityState{es})
	if err != nil {
		return inbound.Antwort{}, err
	}
	sel := l.u.Optionen.Select
	erg, err := fuehreAus(l.typ, entities, model.Optionen{Select: sel}, nil)
	if err != nil {
		return inbound.Antwort{}, err
	}
	if len(erg.Entities) != 1 {
		return inbound.Antwort{}, mitCode(model.CodeE9001, nil)
	}
	if !vollstaendig(l.modell, erg.Entities[0], es, sel) {
		return inbound.Antwort{}, mitCode(model.CodeE6003, nil)
	}
	var buf bytes.Buffer
	dar, err := l.d.Codecs.Schreiber.SchreibeEntity(ctx, &buf, l.modell, model.EntityAntwort{
		Wurzel:  m.wurzel(l.d),
		Set:     l.set,
		Entity:  erg.Entities[0],
		Auswahl: auswahl(sel),
		Accept:  l.accept,
	})
	if err != nil {
		return inbound.Antwort{}, abbilden(err, outbound.GegenstandSonstiges)
	}
	return liefere(l, dar, buf.Bytes(), "", erg.Entities[0].Etag)
}

// ohneTreffer entscheidet den Lookup ohne Treffer nach der Coverage (SPEC-197 Nr. 3), in beiden Modi gleich.
func (m *Mocker) ohneTreffer(ctx context.Context, l lauf) (inbound.Antwort, error) {
	status, err := m.coverage(ctx, l)
	switch {
	case err != nil:
		return inbound.Antwort{}, err
	case status == model.CoverageComplete:
		return inbound.Antwort{}, mitCode(model.CodeE6008, nil)
	}
	return inbound.Antwort{}, mitCode(model.CodeE6003, nil)
}

// vollstaendig prüft, ob jede angeforderte Property in KnownProperties des Eintrags steht (SPEC-196 Nr. 7 e).
func vollstaendig(modell model.ServiceModel, e model.Entity, es model.EntityState, sel *model.SelectOption) bool {
	var gefragt []string
	if sel == nil || sel.Alle {
		t, _ := modell.EntityType(e.Typ)
		for _, p := range t.Properties {
			if p.Unterstuetzt() {
				gefragt = append(gefragt, p.Name)
			}
		}
	} else {
		gefragt = sel.Namen
	}
	return !slices.ContainsFunc(gefragt, func(n string) bool { return !slices.Contains(es.KnownProperties, n) })
}

// fuehreAus ruft den Interpreter mit den Pflichten des Aufrufers (SPEC-196 Nr. 4, 8): die Eingabe ist auf Key-Properties,
// Schlüssel und `redigiert` in den Optionen geprüft; die Werte `redigiert` entfernt es aus dem Ergebnis.
func fuehreAus(typ model.EntityType, entities []model.Entity, opt model.Optionen, beobachtet func(string) bool) (model.Ergebnis, error) {
	if !redigiertFrei(entities, opt) {
		return model.Ergebnis{}, mitCode(model.CodeE9001, nil)
	}
	erg, err := model.FuehreAus(typ, entities, opt, beobachtet)
	if err != nil {
		return model.Ergebnis{}, abbilden(err, outbound.GegenstandSonstiges)
	}
	erg.Entities = ohneRedigiert(erg.Entities)
	return erg, nil
}

// liefere prüft die Darstellung des Schreibers (SPEC-198 Nr. 8) und bildet die Antwort; bei HEAD ist der Body leer. Ein
// nichtleerer etag steht als Kopfzeile `ETag` (SPEC-281 Nr. 1), und zwar der, den die Entity des Bodys trägt.
func liefere(l lauf, dar model.Darstellung, body []byte, coverage, etag string) (inbound.Antwort, error) {
	if dar.ContentType == "" || dar.Kennzeichen.Name == "" || dar.Kennzeichen.Wert == "" {
		return inbound.Antwort{}, mitCode(model.CodeE9001, nil)
	}
	h := map[string][]string{"Content-Type": {dar.ContentType}, dar.Kennzeichen.Name: {dar.Kennzeichen.Wert}}
	if coverage != "" {
		h[headerCoverage] = []string{coverage}
	}
	if etag != "" {
		h[headerEtag] = []string{etag}
	}
	if l.kopf {
		body = nil
	}
	return inbound.Antwort{Status: 200, Header: h, Body: io.NopCloser(bytes.NewReader(body))}, nil
}

// wurzel ist PublicBaseURL und der Root ohne abschließenden `/`, nie ein Header der Anfrage (SPEC-198 Nr. 6).
func (m *Mocker) wurzel(d Dienst) string {
	return m.k.PublicBaseURL + strings.TrimSuffix(d.Root, "/")
}

// auswahl ist `Auswahl` des Schreibers: nil ohne `$select`, sonst `*` (wenn Alle) und die Namen der URL (SPEC-198 Nr. 3).
func auswahl(s *model.SelectOption) []string {
	if s == nil {
		return nil
	}
	var r []string
	if s.Alle {
		r = append(r, "*")
	}
	return append(r, s.Namen...)
}
