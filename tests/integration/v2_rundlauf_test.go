package integration_test

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"net/url"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/pt9912/odata-recorder/src/adapters/driven/blobs"
	"github.com/pt9912/odata-recorder/src/adapters/driven/sqlite"
	"github.com/pt9912/odata-recorder/src/bootstrap"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/inbound"
)

const (
	v2Basis   = "http://mock.example"
	v2Version = "SERVICE_ODATA_VERSION=2.0"
)

// Die Entities, wie der Mock sie in V2 schreibt: `__metadata` mit der Adresse unter PUBLIC_BASE_URL, die Properties der sieben
// Typen in der Folge des Dokuments, ohne `Weight`.
const (
	v2Produkt1 = `{"__metadata":{"uri":"http://mock.example/odata/Products(1)","type":"Ref.Product"},"Id":1,"Name":"Anvil","Active":true,"Qty":"7","Price":"1.5","Created":"\/Date(1577934245000)\/","Ref":"0a1b2c3d-4e5f-6a7b-8c9d-0e1f2a3b4c5d","Stock":10}`
	v2Produkt2 = `{"__metadata":{"uri":"http://mock.example/odata/Products(2)","type":"Ref.Product"},"Id":2,"Name":"Bolt","Active":false,"Qty":"9007199254740993","Price":"12.25","Created":"\/Date(1609459200123)\/","Ref":"11111111-2222-3333-4444-555555555555","Stock":-3}`
	v2Produkt3 = `{"__metadata":{"uri":"http://mock.example/odata/Products(3)","type":"Ref.Product"},"Id":3,"Name":null,"Active":null,"Qty":null,"Price":null,"Created":null,"Ref":null,"Stock":null}`

	v2Collection = `{"d":{"results":[` + v2Produkt1 + `,` + v2Produkt2 + `,` + v2Produkt3 + `]}}`
	v2Entity     = `{"d":` + v2Produkt1 + `}`

	v2KopfJSON = "application/json;charset=utf-8"
	v2KopfText = "text/plain;charset=utf-8"
)

// roh sendet eine Anfrage nur mit den genannten Headern; pfad trägt Pfad und Query, wie sie auf dem Draht stehen.
func (c *client) roh(methode, pfad string, header map[string]string, body string) antwort {
	c.t.Helper()
	var leser io.Reader
	if body != "" {
		leser = strings.NewReader(body)
	}
	req, err := http.NewRequest(methode, c.basis+pfad, leser)
	if err != nil {
		c.t.Fatal(err)
	}
	for k, v := range header {
		req.Header[k] = []string{v}
	}
	resp, err := c.c.Do(req)
	if err != nil {
		c.t.Fatalf("%s %s: %v", methode, pfad, err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		c.t.Fatalf("%s %s: Body: %v", methode, pfad, err)
	}
	return antwort{status: resp.StatusCode, header: resp.Header, body: b}
}

// v2Welt ist der Zustand nach der Aufnahme der 13 Austausche, dem Beenden, dem Import und der Anlage eines Workspace; der
// Referenzdienst ist beendet.
type v2Welt struct {
	t           *testing.T
	dir         string
	ref         *v2Dienst
	aufgenommen []antwort
	sessionID   string
	status      model.SessionStatus
	neu         bool
	report      string
	ws          model.Workspace
}

// v2Aufnahme fährt den Modus record hoch und schickt die 13 Austausche; der Handle läuft noch.
func v2Aufnahme(t *testing.T) (*v2Welt, *bootstrap.Handle) {
	t.Helper()
	return v2AufnahmeVon(t, neuerV2Dienst(t), v2Austausche())
}

// v2AufnahmeVon fährt den Modus record gegen den Dienst ref hoch und schickt die Austausche; der Handle läuft noch.
func v2AufnahmeVon(t *testing.T, ref *v2Dienst, austausche []v2Austausch) (*v2Welt, *bootstrap.Handle) {
	t.Helper()
	ctx := context.Background()
	w := &v2Welt{t: t, dir: t.TempDir(), ref: ref}
	rec := hochgefahren(ctx, t, konfig(t, "record", w.dir, w.ref.URL()+"/odata", v2Version))
	sessions, err := rec.Sessions().List(ctx)
	if err != nil || len(sessions) != 1 {
		t.Fatalf("erste Session: %+v, %v", sessions, err)
	}
	w.sessionID = sessions[0].ID
	c := neuerClient(t, rec.Adresse())
	for _, a := range austausche {
		kopfzeilen := map[string]string{}
		if a.accept != "" {
			kopfzeilen["Accept"] = a.accept
		}
		w.aufgenommen = append(w.aufgenommen, c.roh(http.MethodGet, a.pfad, kopfzeilen, ""))
	}
	return w, rec
}

// v2Aufbau nimmt auf, beendet die Session, importiert, legt einen Workspace an und beendet den Recorder und den Referenzdienst.
func v2Aufbau(t *testing.T) *v2Welt {
	t.Helper()
	return v2AufbauVon(t, neuerV2Dienst(t), v2Austausche(), v2MetadatenHash())
}

// v2AufbauVon ist v2Aufbau für den Dienst ref mit den Austauschen und dem Hash seiner Metadaten.
func v2AufbauVon(t *testing.T, ref *v2Dienst, austausche []v2Austausch, metadatenHash string) *v2Welt {
	t.Helper()
	ctx := context.Background()
	w, rec := v2AufnahmeVon(t, ref, austausche)
	beendet, err := rec.Sessions().Beenden(ctx, w.sessionID)
	if err != nil {
		t.Fatalf("Beenden: %v", err)
	}
	w.status = beendet.Status
	erg, err := rec.Import().Import(ctx, inbound.ImportAnfrage{
		ImportID: "v2-import", ServiceID: serviceID, SourceSessionIDs: []string{w.sessionID}, MetadataHash: metadatenHash,
	})
	if err != nil {
		t.Fatalf("Import: %v", err)
	}
	w.neu, w.report = erg.Neu, erg.Import.ReportJSON
	if w.ws, err = rec.Workspaces().Create(ctx, erg.Import.BaselineSnapshotID, ""); err != nil {
		t.Fatalf("Workspace: %v", err)
	}
	if err := rec.Herunterfahren(ctx); err != nil {
		t.Fatalf("Herunterfahren(record): %v", err)
	}
	w.ref.srv.Close()
	return w
}

// start fährt den Dienst in modus auf DATA_DIR mit der Version 2.0 hoch.
func (w *v2Welt) start(modus string, extra ...string) (*bootstrap.Handle, *client) {
	w.t.Helper()
	zeilen := append([]string{v2Version, "PUBLIC_BASE_URL=" + v2Basis}, extra...)
	h := hochgefahren(context.Background(), w.t, konfig(w.t, modus, w.dir, "", zeilen...))
	return h, neuerClient(w.t, h.Adresse())
}

// mock fährt den Modus mock hoch und liefert eine Anfrage mit dem Header des Workspace und den Zusatz-Headern.
func (w *v2Welt) mock() func(methode, pfad string, zusatz ...string) antwort {
	w.t.Helper()
	_, c := w.start("mock")
	return w.anfrageAn(c)
}

// anfrageAn liefert die Anfrage an c mit dem Header des Workspace; zusatz sind Paare `Name`, `Wert`.
func (w *v2Welt) anfrageAn(c *client) func(methode, pfad string, zusatz ...string) antwort {
	return func(methode, pfad string, zusatz ...string) antwort {
		w.t.Helper()
		kopfzeilen := kopf(w.ws)
		for i := 0; i+1 < len(zusatz); i += 2 {
			kopfzeilen[zusatz[i]] = zusatz[i+1]
		}
		return c.roh(methode, pfad, kopfzeilen, "")
	}
}

// v2Stand ist der Zustand des Workspace in der Ablage: Revision, Entities und Coverage.
type v2Stand struct {
	ws       model.Workspace
	entities []model.EntityState
	coverage []model.Coverage
}

func (w *v2Welt) stand() v2Stand {
	w.t.Helper()
	ctx := context.Background()
	db, err := sqlite.Open(ctx, filepath.Join(w.dir, "odata-recorder.db"), sqlite.Options{})
	if err != nil {
		w.t.Fatalf("Ablage öffnen: %v", err)
	}
	defer func() { _ = db.Close() }()
	var s v2Stand
	if s.ws, err = db.Workspaces().Get(ctx, w.ws.ID); err != nil {
		w.t.Fatalf("Workspace lesen: %v", err)
	}
	if s.entities, err = db.Entities().List(ctx, w.ws.ID); err != nil {
		w.t.Fatalf("Entities lesen: %v", err)
	}
	if s.coverage, err = db.Coverage().List(ctx, w.ws.BaselineSnapshotID); err != nil {
		w.t.Fatalf("Coverage lesen: %v", err)
	}
	return s
}

// ausgang ist der Zustand vor den Anfragen; er trägt Entities und Coverage, sonst vergliche der Test zweimal nichts.
func (w *v2Welt) ausgang() v2Stand {
	w.t.Helper()
	s := w.stand()
	if len(s.entities) == 0 || len(s.coverage) == 0 {
		w.t.Fatalf("Ausgangszustand: %d Entities, %d Einträge der Coverage", len(s.entities), len(s.coverage))
	}
	return s
}

// zaehle meldet eine Menge, die nicht die erwartete Zahl an Elementen hat.
func v2Zaehle(t *testing.T, was string, got, soll int) {
	t.Helper()
	if got != soll {
		t.Errorf("Menge %s hat %d Elemente, erwartet %d", was, got, soll)
	}
}

// TestV2Aufzeichnung: jeder der 13 Austausche ist angehängt, der Client erhält die Bytes der Fixture, 12 Antwort-Blobs gleichen
// ihnen, E4 (Atom) ist failed ohne Blob.
func TestV2Aufzeichnung(t *testing.T) {
	ctx := context.Background()
	w, rec := v2Aufnahme(t)
	soll := v2Austausche()
	v2Zaehle(t, "Antworten am Client", len(w.aufgenommen), 13)
	for i, a := range soll {
		got := w.aufgenommen[i]
		if got.status != 200 || string(got.body) != a.body || got.header.Get("Content-Type") != a.typ {
			t.Errorf("%s: Client %d %q %q", a.nr, got.status, got.header.Get("Content-Type"), got.body)
		}
	}
	gesehen := w.ref.alle()
	v2Zaehle(t, "Requests am Referenzdienst", len(gesehen), len(soll))
	for i, g := range gesehen {
		a := soll[i]
		pfad, query, _ := strings.Cut(a.pfad, "?")
		if g.methode != http.MethodGet || g.pfad != pfad || g.query != query || g.header.Get("Accept") != a.accept || len(g.body) != 0 {
			t.Errorf("%s am Referenzdienst: %s %s ?%s Accept %q, %d Bytes", a.nr, g.methode, g.pfad, g.query, g.header.Get("Accept"), len(g.body))
		}
	}
	if w.ref.verbindungen.Load() < 1 || w.ref.requests.Load() != int64(len(soll)) {
		t.Errorf("Zähler: %d Verbindungen, %d Requests", w.ref.verbindungen.Load(), w.ref.requests.Load())
	}
	if _, err := rec.Sessions().Beenden(ctx, w.sessionID); err != nil {
		t.Fatalf("Beenden: %v", err)
	}
	if err := rec.Herunterfahren(ctx); err != nil {
		t.Fatalf("Herunterfahren: %v", err)
	}
	db, err := sqlite.Open(ctx, filepath.Join(w.dir, "odata-recorder.db"), sqlite.Options{})
	if err != nil {
		t.Fatalf("Ablage öffnen: %v", err)
	}
	defer func() { _ = db.Close() }()
	exs, err := db.Recording().ListBySession(ctx, w.sessionID)
	if err != nil {
		t.Fatalf("Exchanges: %v", err)
	}
	store, err := blobs.New(filepath.Join(w.dir, "blobs"))
	if err != nil {
		t.Fatalf("Blobs: %v", err)
	}
	v2Zaehle(t, "Exchanges", len(exs), 13)
	complete, failed := 0, 0
	for i, e := range exs {
		a := soll[i]
		if a.nr == "E4" {
			if e.Capture != model.CaptureFailed || e.ResponseBlob != "" || e.ResponseBody == model.BodyPresent {
				t.Errorf("E4: capture %s, Blob %q, Body %s", e.Capture, e.ResponseBlob, e.ResponseBody)
			}
			failed++
			continue
		}
		if e.Capture != model.CaptureComplete {
			t.Errorf("%s: capture %s", a.nr, e.Capture)
			continue
		}
		strom, err := store.Open(ctx, e.ResponseBlob)
		if err != nil {
			t.Errorf("%s: Blob: %v", a.nr, err)
			continue
		}
		b, err := io.ReadAll(strom)
		_ = strom.Close()
		if err != nil || string(b) != a.body {
			t.Errorf("%s: Antwort-Blob %q, %v", a.nr, b, err)
		}
		complete++
	}
	v2Zaehle(t, "complete", complete, 12)
	v2Zaehle(t, "failed", failed, 1)
}

// v2Report ist der Teil des Reports, den B02 und B03 lesen.
type v2Report struct {
	Coverage []struct {
		EntitySet string `json:"entity_set"`
		Status    string `json:"status"`
	} `json:"coverage"`
	Report struct {
		Exchanges struct {
			Read    int `json:"read"`
			Total   int `json:"total"`
			Skipped []struct {
				Count  int    `json:"count"`
				Reason string `json:"reason"`
			} `json:"skipped"`
		} `json:"exchanges"`
		Provenance []struct {
			Kind string `json:"kind"`
		} `json:"provenance"`
	} `json:"report"`
}

func (w *v2Welt) liesReport() v2Report {
	w.t.Helper()
	var r v2Report
	if err := json.Unmarshal([]byte(w.report), &r); err != nil {
		w.t.Fatalf("Report: %v", err)
	}
	return r
}

// TestV2Import: die Session ist incomplete (E4), der Import ist neu, 11 gelesen (Metadaten 1, Collection 2, Entity 8), 2
// übersprungen (capture 1, query 1).
func TestV2Import(t *testing.T) {
	w := v2Aufbau(t)
	if w.status != model.SessionIncomplete || !w.neu {
		t.Errorf("Session %s, Neu %v", w.status, w.neu)
	}
	r := w.liesReport().Report
	arten := map[string]int{}
	for _, p := range r.Provenance {
		arten[p.Kind]++
	}
	if !reflect.DeepEqual(arten, map[string]int{"metadata": 1, "collection": 2, "entity": 8}) {
		t.Errorf("gelesen je Art: %v", arten)
	}
	gruende := map[string]int{}
	summe := r.Exchanges.Read
	for _, s := range r.Exchanges.Skipped {
		gruende[s.Reason] = s.Count
		summe += s.Count
	}
	if !reflect.DeepEqual(gruende, map[string]int{"capture": 1, "query": 1}) {
		t.Errorf("übersprungen: %v", gruende)
	}
	if r.Exchanges.Read != 11 || r.Exchanges.Total != 13 || summe != 13 {
		t.Errorf("gelesen %d, gesamt %d, Summe %d; erwartet 11, 13, 13", r.Exchanges.Read, r.Exchanges.Total, summe)
	}
}

// TestV2Coverage: Products (ungefilterte Abfrage ohne Folgelink) und Archive (leere Kette) sind complete, die sieben Sätze der
// Schlüsseltypen (nur Einzelabfrage) partial.
func TestV2Coverage(t *testing.T) {
	w := v2Aufbau(t)
	soll := map[string]string{"Products": "complete", "Archive": "complete"}
	for _, s := range v2Saetze() {
		soll[s.set] = "partial"
	}
	got := map[string]string{}
	for _, c := range w.liesReport().Coverage {
		got[c.EntitySet] = c.Status
	}
	v2Zaehle(t, "Sets", len(soll), 9)
	if !reflect.DeepEqual(got, soll) {
		t.Errorf("Coverage %v, erwartet %v", got, soll)
	}
}

// v2Erwartet ist die Antwort einer Art in V2.
type v2Erwartet struct{ art, pfad, body, typ string }

func v2Arten() []v2Erwartet {
	return []v2Erwartet{
		{"$metadata", "/odata/$metadata", v2Metadaten, "application/atom+xml"},
		{"Collection", "/odata/Products", v2Collection, v2KopfJSON},
		{"Entity", "/odata/Products(1)", v2Entity, v2KopfJSON},
		{"Anzahl", "/odata/Products/$count", "3", v2KopfText},
	}
}

// TestV2Antwortarten: 4 Arten × {Body, Content-Type, Kennzeichen}, gegen die Konstanten; kein Kennzeichen von V4.
func TestV2Antwortarten(t *testing.T) {
	w := v2Aufbau(t)
	frage := w.mock()
	n := 0
	for _, e := range v2Arten() {
		r := frage("GET", e.pfad)
		for teil, ok := range map[string]bool{
			"Status":       r.status == 200,
			"Body":         string(r.body) == e.body,
			"Content-Type": r.header.Get("Content-Type") == e.typ,
			"Kennzeichen":  slices.Equal(r.header.Values("DataServiceVersion"), []string{"2.0"}) && len(r.header.Values("OData-Version")) == 0,
		} {
			if !ok {
				t.Errorf("%s: %s: %d %v %s", e.art, teil, r.status, r.header, r.body)
			}
			if teil != "Status" {
				n++
			}
		}
	}
	v2Zaehle(t, "Zellen", n, 4*3)
}

// v2Mitglieder zerlegt das Objekt einer Entity in seine Mitglieder mit den Bytes des Dokuments.
func v2Mitglieder(t *testing.T, roh json.RawMessage) map[string]json.RawMessage {
	t.Helper()
	var m map[string]json.RawMessage
	if err := json.Unmarshal(roh, &m); err != nil {
		t.Fatalf("keine Entity: %s: %v", roh, err)
	}
	return m
}

// v2Elemente liefert die Entities und `__count` (leer: keines) einer Collection von V2.
func v2Elemente(t *testing.T, body []byte) (entities []json.RawMessage, anzahl string) {
	t.Helper()
	var d struct {
		D struct {
			Count   json.RawMessage   `json:"__count"`
			Results []json.RawMessage `json:"results"`
		} `json:"d"`
	}
	if err := json.Unmarshal(body, &d); err != nil || d.D.Results == nil {
		t.Fatalf("keine Collection von V2: %s: %v", body, err)
	}
	return d.D.Results, string(d.D.Count)
}

// v2ProduktAus ist die Entity einer Antwort: bei einer Collection das Element i.
func v2ProduktAus(t *testing.T, body []byte, i int) map[string]json.RawMessage {
	t.Helper()
	if i < 0 {
		var d struct{ D json.RawMessage }
		if err := json.Unmarshal(body, &d); err != nil {
			t.Fatalf("keine Entity von V2: %s: %v", body, err)
		}
		return v2Mitglieder(t, d.D)
	}
	es, _ := v2Elemente(t, body)
	return v2Mitglieder(t, es[i])
}

// TestV2Typen: die sieben Typen mit Wert und mit null in Collection und Entity in der Schreibweise von V2; `Weight`
// (`Edm.Double`, nicht unterstützt) erscheint nie.
func TestV2Typen(t *testing.T) {
	w := v2Aufbau(t)
	frage := w.mock()
	collection := frage("GET", "/odata/Products").body
	entity := map[bool][]byte{false: frage("GET", "/odata/Products(1)").body, true: frage("GET", "/odata/Products(3)").body}
	typen := []struct{ typ, property, wert string }{
		{"Edm.String", "Name", `"Anvil"`},
		{"Edm.Boolean", "Active", `true`},
		{"Edm.Int32", "Stock", `10`},
		{"Edm.Int64", "Qty", `"7"`},
		{"Edm.Decimal", "Price", `"1.5"`},
		{"Edm.DateTime", "Created", `"\/Date(1577934245000)\/"`},
		{"Edm.Guid", "Ref", `"0a1b2c3d-4e5f-6a7b-8c9d-0e1f2a3b4c5d"`},
	}
	n := 0
	for _, typ := range typen {
		for _, istNull := range []bool{false, true} {
			n++
			soll, index := typ.wert, 0
			if istNull {
				soll, index = "null", 2
			}
			for art, m := range map[string]map[string]json.RawMessage{
				"Collection": v2ProduktAus(t, collection, index), "Entity": v2ProduktAus(t, entity[istNull], -1),
			} {
				if got := string(m[typ.property]); got != soll {
					t.Errorf("%s null=%v %s: %q, erwartet %q", typ.typ, istNull, art, got, soll)
				}
			}
		}
	}
	v2Zaehle(t, "Typen × {Wert, null}", n, 7*2)
	for art, ms := range map[string][]map[string]json.RawMessage{
		"Collection": {v2ProduktAus(t, collection, 0), v2ProduktAus(t, collection, 1), v2ProduktAus(t, collection, 2)},
		"Entity":     {v2ProduktAus(t, entity[false], -1), v2ProduktAus(t, entity[true], -1)},
	} {
		for _, m := range ms {
			if _, da := m["Weight"]; da {
				t.Errorf("%s: Weight geliefert", art)
				break
			}
		}
	}
}

// v2Ids sind die Werte `Id` der Entities in ihrer Folge, als `1,2`.
func v2Ids(t *testing.T, entities []json.RawMessage) string {
	t.Helper()
	var ids []string
	for _, e := range entities {
		ids = append(ids, string(v2Mitglieder(t, e)["Id"]))
	}
	return strings.Join(ids, ",")
}

// TestV2Abfragen: 6 Optionen und 10 Filterformen, Menge und Folge aus der Fixture.
func TestV2Abfragen(t *testing.T) {
	w := v2Aufbau(t)
	frage := w.mock()
	collection := func(query string) (string, string, []json.RawMessage) {
		r := frage("GET", "/odata/Products?"+query)
		if r.status != 200 {
			t.Errorf("%s: %d %s", query, r.status, r.body)
			return "", "", nil
		}
		es, anzahl := v2Elemente(t, r.body)
		return v2Ids(t, es), anzahl, es
	}
	pruefe := func(query, ids, anzahl string) []json.RawMessage {
		got, n, es := collection(query)
		if got != ids || n != anzahl {
			t.Errorf("%s: Ids %q, __count %q; erwartet %q, %q", query, got, n, ids, anzahl)
		}
		return es
	}
	optionen := map[string]func(){
		"$filter":  func() { pruefe("$filter=Active%20eq%20false", "2", "") },
		"$orderby": func() { pruefe("$orderby=Id%20desc", "3,2,1", "") },
		"$top":     func() { pruefe("$top=2", "1,2", "") },
		"$skip":    func() { pruefe("$skip=1", "2,3", "") },
		"$select": func() {
			es := pruefe("$select=Id,Name", "1,2,3", "")
			for _, e := range es {
				namen := slices.Sorted(maps.Keys(v2Mitglieder(t, e)))
				if !slices.Equal(namen, []string{"Id", "Name", "__metadata"}) {
					t.Errorf("$select: Mitglieder %v", namen)
				}
			}
		},
		"$inlinecount": func() {
			pruefe("$inlinecount=allpages&$top=1", "1", `"3"`)
			pruefe("$inlinecount=none&$top=1", "1", "")
		},
	}
	for _, f := range optionen {
		f()
	}
	v2Zaehle(t, "Optionen", len(optionen), 6)
	filter := map[string]struct{ ausdruck, ids string }{
		"eq":      {"Name%20eq%20'Bolt'", "2"},
		"ne":      {"Id%20ne%202", "1,3"},
		"gt":      {"Id%20gt%202", "3"},
		"ge":      {"Id%20ge%202", "2,3"},
		"lt":      {"Id%20lt%202", "1"},
		"le":      {"Id%20le%202", "1,2"},
		"and":     {"Id%20gt%201%20and%20Id%20ne%203", "2"},
		"or":      {"Id%20eq%201%20or%20Id%20eq%203", "1,3"},
		"not":     {"not%20(Id%20eq%201)", "2,3"},
		"Klammer": {"(Id%20eq%201%20or%20Id%20eq%202)%20and%20Id%20gt%201", "2"},
	}
	for _, f := range filter {
		pruefe("$filter="+f.ausdruck, f.ids, "")
	}
	v2Zaehle(t, "Filterformen", len(filter), 10)
}

// TestV2PlusLesart fängt Q13 (LH-FA-17, LH-FA-08): am Prozess im Modus mock liest ein V2-Service ohne Einstellung ein `+` im Wert
// einer Option als Leerzeichen, in der Schreibweise der Beispiele des Herstellers; jede Anfrage mit `+` gleicht der mit `%20`. Mit
// SERVICE_QUERY_PLUS=literal ist dieselbe Anfrage 400 mit ODR-E6005, die mit `%20` antwortet unverändert. Menge 4 Anfragen × 2 Lesarten.
func TestV2PlusLesart(t *testing.T) {
	w := v2Aufbau(t)
	anfragen := []struct{ query, ids string }{
		{"$filter=Name+eq+'Bolt'", "2"},
		{"$filter=Id+gt+1+and+Id+ne+3", "2"},
		{"$orderby=Id+desc", "3,2,1"},
		{"$orderby=Name+desc&$top=3", ""},
	}
	v2Zaehle(t, "Anfragen", len(anfragen), 4)
	for _, lesart := range []string{"", "literal"} {
		var extra []string
		if lesart != "" {
			extra = []string{"SERVICE_QUERY_PLUS=" + lesart}
		}
		h, c := w.start("mock", extra...)
		frage := w.anfrageAn(c)
		for _, a := range anfragen {
			mitPlus := frage("GET", "/odata/Products?"+a.query)
			mitEscape := frage("GET", "/odata/Products?"+strings.ReplaceAll(a.query, "+", "%20"))
			was := fmt.Sprintf("Lesart %q, %s", lesart, a.query)
			if mitEscape.status != 200 {
				t.Errorf("%s mit %%20: %d %s", was, mitEscape.status, mitEscape.body)
				continue
			}
			if lesart == "literal" {
				v2Fehlerobjekt(t, was, mitPlus, 400, "ODR-E6005")
				continue
			}
			if !v2GleicheAntwort(mitPlus, mitEscape) {
				t.Errorf("%s: %d %s, mit %%20 %d %s", was, mitPlus.status, mitPlus.body, mitEscape.status, mitEscape.body)
			}
			if es, _ := v2Elemente(t, mitPlus.body); a.ids != "" && v2Ids(t, es) != a.ids {
				t.Errorf("%s: Ids %q, erwartet %q", was, v2Ids(t, es), a.ids)
			}
		}
		if err := h.Herunterfahren(context.Background()); err != nil {
			t.Fatalf("Herunterfahren: %v", err)
		}
	}
}

// v2Vergleichsfall ist ein Vergleich in `$filter` über `Products` mit den Ids seines Ergebnisses.
type v2Vergleichsfall struct{ ausdruck, ids string }

// v2Schreibweisen ist ein Wort in Klein-, Groß- und gemischter ASCII-Schreibweise.
func v2Schreibweisen(wort string) []string {
	return []string{wort, strings.ToUpper(wort), strings.ToUpper(wort[:1]) + wort[1:]}
}

// v2FilterLiterale sind die Literale im Umfang (SPEC-170 Nr. 3, SPEC-173 Nr. 3 und 5) je Form mit ihren Achsen; die Ids folgen aus
// der Fixture.
func v2FilterLiterale() map[string][]v2Vergleichsfall {
	f := map[string][]v2Vergleichsfall{
		"Zeichenkette": {{"Name eq 'Bolt'", "2"}, {"Name eq ''", ""}, {"Name ne ''", "1,2,3"}},
		// führende Nullen und Nullen am Ende des Bruchteils ändern den Wert nicht
		"Nullen": {{"Qty eq 007L", "1"}, {"Stock eq -003", "2"}, {"Price eq 12.250", "2"}, {"Price eq 001.50M", "1"}},
	}
	for wert, ids := range map[string]string{"true": "1", "false": "2"} {
		for _, w := range v2Schreibweisen(wert) {
			f["Wahrheitswert"] = append(f["Wahrheitswert"], v2Vergleichsfall{"Active eq " + w, ids})
		}
	}
	// Zahl: Suffix × Vorzeichen, ganz und mit Dezimalpunkt; `gt` mit negativem Dezimalwert trennt vom positiven
	for _, s := range []string{"", "L", "l", "M", "m"} {
		f["ganze Zahl"] = append(f["ganze Zahl"], v2Vergleichsfall{"Qty eq 7" + s, "1"}, v2Vergleichsfall{"Stock eq -3" + s, "2"})
	}
	for _, s := range []string{"", "M", "m"} {
		f["Dezimalzahl"] = append(f["Dezimalzahl"], v2Vergleichsfall{"Price eq 12.25" + s, "2"}, v2Vergleichsfall{"Price gt -12.25" + s, "1,2"})
	}
	// jenseits der Genauigkeit eines float64: die Nachbarzahl trifft nichts
	for _, s := range []string{"", "L", "l"} {
		f["Int64"] = append(f["Int64"], v2Vergleichsfall{"Qty eq 9007199254740993" + s, "2"}, v2Vergleichsfall{"Qty eq 9007199254740992" + s, ""})
	}
	for _, p := range v2Schreibweisen("guid") {
		for _, wert := range []string{"0a1b2c3d-4e5f-6a7b-8c9d-0e1f2a3b4c5d", "0A1B2C3D-4E5F-6A7B-8C9D-0E1F2A3B4C5D"} {
			f["guid"] = append(f["guid"], v2Vergleichsfall{"Ref eq " + p + "'" + wert + "'", "1"})
		}
	}
	// datetime: Präfix × Genauigkeit (ohne Sekunden, mit Sekunden, 1 bis 7 Ziffern); Entity 1 ist 2020-01-02T03:04:05,
	// Entity 2 ist 2021-01-01T00:00:00.123
	genauigkeiten := []struct{ op, wert, ids string }{
		{"gt", "2021-01-01T00:00", "2"},
		{"eq", "2020-01-02T03:04:05", "1"},
		{"lt", "2021-01-01T00:00:00.2", "1,2"},
		{"lt", "2021-01-01T00:00:00.13", "1,2"},
		{"eq", "2021-01-01T00:00:00.123", "2"},
		{"eq", "2021-01-01T00:00:00.1230", "2"},
		{"eq", "2021-01-01T00:00:00.12300", "2"},
		{"eq", "2021-01-01T00:00:00.123000", "2"},
		{"eq", "2021-01-01T00:00:00.1230000", "2"},
		{"lt", "2021-01-01T00:00:00.1230001", "1,2"},
	}
	for _, p := range v2Schreibweisen("datetime") {
		for _, g := range genauigkeiten {
			f["datetime"] = append(f["datetime"], v2Vergleichsfall{"Created " + g.op + " " + p + "'" + g.wert + "'", g.ids})
		}
	}
	f["datetimeoffset"] = []v2Vergleichsfall{
		{"Created eq 2020-01-02T03:04:05Z", "1"},
		{"2020-01-01T21:34:05-0530 eq Created", "1"},
		{"Created eq DateTimeOffset'2020-01-01T21:34:05-05:30'", "1"},
		{"Created eq datetimeoffset'2020-12-31T23:00:00.123000000000-0100'", "2"},
		{"Created in (datetimeoffset'2020-01-02T03:04:05Z',2020-12-31T23:00:00.123-01:00)", "1,2"},
		{"Created in 2020-01-02T03:04:05Z,datetimeoffset'2020-12-31T23:00:00.123-0100'", "1,2"},
	}
	for _, property := range []string{"Name", "Active", "Stock", "Qty", "Price", "Created", "Ref"} {
		f["null"] = append(f["null"], v2Vergleichsfall{property + " eq null", "3"}, v2Vergleichsfall{property + " ne null", "1,2"})
	}
	return f
}

// TestV2LiteralFormen: jede Form eines Literals im Umfang filtert und adressiert über URL-Leser und Interpreter die erwartete
// Menge; ein Literal außerhalb ist ODR-E6006, die Formen von V4 und die fehlerhaften sind ODR-E6005.
func TestV2LiteralFormen(t *testing.T) {
	w := v2Aufbau(t)
	// STRICT_COVERAGE=false: die Sätze der Schlüsseltypen sind partial, ihre Collection ist sonst nicht abfragbar.
	_, c := w.start("mock", "STRICT_COVERAGE=false")
	frage := w.anfrageAn(c)
	filter := func(set, ausdruck string) antwort {
		return frage("GET", "/odata/"+set+"?$filter="+url.PathEscape(ausdruck))
	}
	ergebnis := func(set, ausdruck, ids string) {
		t.Helper()
		r := filter(set, ausdruck)
		if r.status != 200 {
			t.Errorf("%s %s: %d %s", set, ausdruck, r.status, r.body)
			return
		}
		es, _ := v2Elemente(t, r.body)
		if got := v2Ids(t, es); got != ids {
			t.Errorf("%s %s: Ids %q, erwartet %q", set, ausdruck, got, ids)
		}
	}
	anzahl := map[string]int{}
	for form, faelle := range v2FilterLiterale() {
		for _, f := range faelle {
			anzahl[form]++
			ergebnis("Products", f.ausdruck, f.ids)
		}
	}
	soll := map[string]int{
		"Zeichenkette": 3, "Nullen": 4, "Wahrheitswert": 2 * 3, "ganze Zahl": 5 * 2, "Dezimalzahl": 3 * 2, "Int64": 3 * 2,
		"guid": 3 * 2, "datetime": 3 * 10, "datetimeoffset": 6, "null": 7 * 2,
	}
	if !maps.Equal(anzahl, soll) {
		t.Errorf("Fälle je Form %v, erwartet %v", anzahl, soll)
	}
	// das verdoppelte Anführungszeichen: `Products` trägt keines, `KString` im Schlüssel
	ergebnis("KString", `Id eq 'a''b'`, `"a'b"`)
	ergebnis("KString", `Id eq 'ab'`, "")

	// Schlüssel: die Schreibweisen über die elf von TestV2SchluesselLiteral hinaus
	schluessel := []struct{ set, literal, name string }{
		{"KBoolean", "TRUE", "Wahr"},
		{"KBoolean", "True", "Wahr"},
		{"KInt32", "01", "Ganz"},
		{"KInt64", "007L", "Lang"},
		{"KDecimal", "1.50", "Dezimal"},
		{"KDecimal", "01.50M", "Dezimal"},
		{"KGuid", "GUID'0A1B2C3D-4E5F-6A7B-8C9D-0E1F2A3B4C5D'", "Kennung"},
		{"KGuid", "Guid'0a1b2c3d-4e5f-6a7b-8c9d-0e1f2a3b4c5d'", "Kennung"},
		{"KDateTime", "DATETIME'2020-01-02T03:04:05'", "Zeit"},
		{"KDateTime", "DateTime'2020-01-02T03:04:05.0'", "Zeit"},
		{"KDateTime", "datetime'2020-01-02T03:04:05.0000000'", "Zeit"},
		{"KDateTime", "2020-01-02T08:34:05+05:30", "Zeit"},
		{"KDateTime", "DateTimeOffset'2020-01-01T21:34:05-0530'", "Zeit"},
	}
	for _, f := range schluessel {
		r := frage("GET", "/odata/"+f.set+"("+f.literal+")")
		if r.status != 200 || string(v2ProduktAus(t, r.body, -1)["Name"]) != strconv.Quote(f.name) {
			t.Errorf("%s(%s): %d %s", f.set, f.literal, r.status, r.body)
		}
	}
	v2Zaehle(t, "Schreibweisen des Schlüssels", len(schluessel), 13)

	ausserhalb := []string{
		"1.5d", "1.5D", "1.5f", "1.5F", "1e3", "1.5E-3", "INF", "-INF", "NaN",
		"binary'AA'", "X'AA'", "time'PT1H'", "geographyPoint'a'", "geography'a'", "geometry'a'",
	}
	for _, literal := range ausserhalb {
		v2Fehlerobjekt(t, literal, filter("Products", "Price eq "+literal), 501, "ODR-E6006")
	}
	v2Zaehle(t, "Literale außerhalb", len(ausserhalb), 15)
	// die verbleibenden Formen von V4 ohne Präfix (Guid, Datum, Uhrzeit) und fehlerhafte Literale, je gegen eine Property des Typs,
	// den die Form meint: ein angenommenes Literal ergäbe sonst denselben Fehler wie ein abgewiesenes
	ungueltig := []string{
		"Ref eq 0a1b2c3d-4e5f-6a7b-8c9d-0e1f2a3b4c5d", "Created eq 2021-01-01", "Created eq 2021-01-01T00:00:60Z",
		"Created eq 00:00:00", "Created eq datetime'2021-01-01T00:00:00Z'", "Created eq datetime'2021-01-01'",
		"Created eq datetime'2021-01-01T00:00:00.12345678'", "Ref eq guid'0a1b'", "Price eq 7.5L",
	}
	for _, ausdruck := range ungueltig {
		v2Fehlerobjekt(t, ausdruck, filter("Products", ausdruck), 400, "ODR-E6005")
	}
	v2Zaehle(t, "ungültige Literale", len(ungueltig), 9)
}

// v2Funktionsfaelle sind Ausdrücke mit den sechs Funktionen und die Ids ihres Ergebnisses über `Products` (Name: `Anvil`, `Bolt`,
// `null`); der Suchtext ist kürzer als der Name, damit eine Vertauschung der Argumente ein anderes Ergebnis ergibt.
func v2Funktionsfaelle() []v2Vergleichsfall {
	return []v2Vergleichsfall{
		{"substringof('nv',Name)", "1"}, {"substringof('o',Name)", "2"}, {"substringof('l',Name)", "1,2"}, {"substringof('',Name)", "1,2"},
		{"substringof('Anvil',Name)", "1"}, {"substringof(Name,'Anvil')", "1"}, {"substringof('a,b)',Name)", ""},
		{"startswith(Name,'An')", "1"}, {"startswith(Name,'Bo')", "2"}, {"startswith('An',Name)", ""}, {"startswith(Name,'Anvil')", "1"},
		{"endswith(Name,'lt')", "2"}, {"endswith(Name,'il')", "1"}, {"endswith('lt',Name)", ""},
		{"tolower(Name) eq 'anvil'", "1"}, {"toupper(Name) eq 'BOLT'", "2"}, {"trim('  Bolt ') eq Name", "2"}, {"trim(Name) eq 'Bolt'", "2"},
		{"substringof('a',tolower(Name))", "1"}, {"substringof('B',tolower(Name))", ""}, {"substringof('b',tolower(Name))", "2"},
		{"startswith(toupper(trim(Name)),'AN')", "1"}, {"tolower(toupper(Name)) eq 'bolt'", "2"},
		{"SUBSTRINGOF('nv',Name)", "1"}, {"StartsWith(Name,'An')", "1"}, {"STARTSWITH(Name,'An')", "1"}, {"EndsWith(Name,'lt')", "2"},
		{"ToLower(Name) eq 'anvil'", "1"}, {"substringof( 'o' , Name )", "2"},
		{"not startswith(Name,'An')", "2"}, {"startswith(Name,'An') ne true", "2,3"}, {"startswith(Name,'An') eq false", "2"},
		{"startswith(Name,'An') or endswith(Name,'lt')", "1,2"}, {"startswith(Name,'An') and Id gt 1", ""},
		{"tolower(Name) eq 'bolt' and Id eq 2", "2"}, {"(substringof('n',Name))", "1"}, {"Id eq 3 or substringof('o',Name)", "2,3"},
	}
}

// TestV2Funktionen (F18): am Prozess im Modus mock filtert ein V2-Service mit jeder der sechs Funktionen die erwartete Menge, auch
// verschachtelt, mit `not`, `and`, `or`, in jeder ASCII-Schreibweise des Namens und mit Leerraum; `Name` `null` besteht keine
// Funktion (SPEC-191 Nr. 2 d). Eine Funktion außerhalb ist 501 `ODR-E6006`, eine falsche Zahl der Argumente und ein Fehler der Typen
// sind 400 `ODR-E6005`. Menge 37 Ausdrücke, 6 außerhalb, 7 falsch.
func TestV2Funktionen(t *testing.T) {
	w := v2Aufbau(t)
	frage := w.mock()
	filter := func(ausdruck string) antwort {
		return frage("GET", "/odata/Products?$filter="+url.PathEscape(ausdruck))
	}
	faelle := v2Funktionsfaelle()
	v2Zaehle(t, "Ausdrücke mit Funktionen", len(faelle), 37)
	for _, f := range faelle {
		r := filter(f.ausdruck)
		if r.status != 200 {
			t.Errorf("%s: %d %s", f.ausdruck, r.status, r.body)
			continue
		}
		es, _ := v2Elemente(t, r.body)
		if got := v2Ids(t, es); got != f.ids {
			t.Errorf("%s: Ids %q, erwartet %q", f.ausdruck, got, f.ids)
		}
	}
	ausserhalb := []struct{ ausdruck, wort string }{
		{"length(Name) eq 5", "length"}, {"contains(Name,'a')", "contains"}, {"indexof(Name,'a') eq 1", "indexof"},
		{"substring(Name,1) eq 'n'", "substring"}, {"concat(Name,'a') eq 'x'", "concat"}, {"x.tolower(Name) eq 'a'", "x.tolower"},
	}
	for _, a := range ausserhalb {
		v2Fehlerobjekt(t, a.ausdruck, filter(a.ausdruck), 501, "ODR-E6006", a.wort)
	}
	falsch := []string{"substringof('a')", "tolower(Name,'a')", "substringof(,Name)", "startswith(Name,'a'", "tolower()", "tolower(Id) eq 'a'",
		"substringof(1,Name)"}
	for _, ausdruck := range falsch {
		v2Fehlerobjekt(t, ausdruck, filter(ausdruck), 400, "ODR-E6005", "Name")
	}
	v2Zaehle(t, "Funktionen außerhalb", len(ausserhalb), 6)
	v2Zaehle(t, "falsche Formen", len(falsch), 7)
}

// TestV2FunktionMaskiert (LH-QA-04): eine Funktion über einer Property, deren Wert die Aufnahme redigiert hat, ist am Mock 422
// `ODR-E6003` (die Property ist nicht beobachtet: der Import übernimmt keinen redigierten Wert, SPEC-127), je Stelle des Arguments
// (`Argument`, `Erstes`, `Zweites`) und je Funktion, auch hinter einem `and`, dessen linke Seite nie wahr ist; kein Wert der Property
// steht im Body. Der Dienst der Konten trägt `password` (`$..password`); die Property ohne Funktion ist die Kontrolle. Der Fall `500`
// `ODR-E9001` für einen Wert der Art `redigiert` (SPEC-196 Nr. 4 e) ist über den Import nicht erreichbar und hier nicht belegt.
// Menge 12 Formen (9 mit einer Funktion an einer der drei Stellen, 2 verschachtelt oder unter `not`, 1 Kontrolle) × 2 (allein,
// hinter `and`), dazu 2 Anfragen ohne die Property.
func TestV2FunktionMaskiert(t *testing.T) {
	w := v2AufbauVon(t, neuerV2DienstMit(t, v2KontenAntwort), v2KontenAustausche(), v2HashVon(v2KontenMetadaten))
	frage := w.mock()
	filter := func(ausdruck string) antwort {
		return frage("GET", "/odata/Konten?$filter="+url.PathEscape(ausdruck))
	}
	formen := []string{"tolower(password) eq 'x'", "toupper(password) eq 'x'", "trim(password) eq 'x'"}
	for _, f := range []string{"substringof", "startswith", "endswith"} {
		formen = append(formen, f+"(password,'x')", f+"('x',password)")
	}
	formen = append(formen, "tolower(Name) eq 'x' or substringof('x',tolower(password))", "not startswith(password,'x')", "password eq 'x'")
	n := 0
	for _, f := range formen {
		for _, ausdruck := range []string{f, "Id eq 99 and " + f} {
			n++
			v2Fehlerobjekt(t, ausdruck, filter(ausdruck), 422, "ODR-E6003", v2Geheimnis1, v2Geheimnis2, "REDACTED")
		}
	}
	v2Zaehle(t, "Ausdrücke über `password`", n, 2*len(formen))
	v2Zaehle(t, "Formen", len(formen), 12)
	// ohne die Property bleibt das Lesen möglich, und kein Geheimnis steht in der Antwort
	for _, a := range []struct{ ausdruck, ids string }{{"startswith(Name,'An')", "1"}, {"substringof('o',Name)", "2"}} {
		r := filter(a.ausdruck)
		es, _ := v2Elemente(t, r.body)
		if r.status != 200 || v2Ids(t, es) != a.ids || strings.Contains(string(r.body), "S3CR3T") || strings.Contains(string(r.body), "REDACTED") {
			t.Errorf("%s: %d %s", a.ausdruck, r.status, r.body)
		}
	}
}

// v2InFaelle sind Ausdrücke mit `in` und die Ids ihres Ergebnisses über `Products` (Name `Anvil`, `Bolt`, `null`; die übrigen
// Properties tragen die Werte der Fixture, die dritte Entity überall `null`); der Treffer steht an jeder Stelle der Liste, beide Formen.
func v2InFaelle() []v2Vergleichsfall {
	g1, g2 := "0a1b2c3d-4e5f-6a7b-8c9d-0e1f2a3b4c5d", "11111111-2222-3333-4444-555555555555"
	var f []v2Vergleichsfall
	for _, treffer := range []struct{ name, ids string }{{"Anvil", "1"}, {"Bolt", "2"}} {
		for _, werte := range [][]string{{treffer.name, "x", "y"}, {"x", treffer.name, "y"}, {"x", "y", treffer.name}} {
			liste := "'" + strings.Join(werte, "','") + "'"
			f = append(f, v2Vergleichsfall{"Name in (" + liste + ")", treffer.ids}, v2Vergleichsfall{"Name in " + liste, treffer.ids})
		}
	}
	return append(f,
		// beide Treffer, jede Folge; ein Duplikat liefert die Entity einmal; die Schreibweise des Werts zählt
		v2Vergleichsfall{"Name in ('Anvil','Bolt')", "1,2"}, v2Vergleichsfall{"Name in 'Anvil','Bolt'", "1,2"}, v2Vergleichsfall{"Name in 'Bolt','Anvil'", "1,2"},
		v2Vergleichsfall{"Name in ('Anvil','Anvil')", "1"}, v2Vergleichsfall{"Name in 'Bolt','Anvil','Bolt'", "1,2"},
		v2Vergleichsfall{"Name in 'anvil'", ""}, v2Vergleichsfall{"Name in ('x')", ""},
		// die Schreibweisen des Operators und der Leerraum
		v2Vergleichsfall{"Name IN 'Bolt'", "2"}, v2Vergleichsfall{"Name In ('Bolt')", "2"}, v2Vergleichsfall{"Name in('Bolt')", "2"},
		v2Vergleichsfall{"Name in ( 'Anvil' , 'Bolt' )", "1,2"},
		// ein Literal je Typ der Properties
		v2Vergleichsfall{"Id in 1,3", "1,3"}, v2Vergleichsfall{"Id in (2)", "2"}, v2Vergleichsfall{"Stock in 10,-3", "1,2"}, v2Vergleichsfall{"Stock in (-3)", "2"},
		v2Vergleichsfall{"Active in true", "1"}, v2Vergleichsfall{"Active in (false)", "2"}, v2Vergleichsfall{"Active in TRUE,False", "1,2"},
		v2Vergleichsfall{"Qty in 7L,9007199254740993L", "1,2"}, v2Vergleichsfall{"Qty in 9007199254740993", "2"}, v2Vergleichsfall{"Qty in 9007199254740992", ""},
		v2Vergleichsfall{"Price in 1.5M,12.25M", "1,2"}, v2Vergleichsfall{"Price in (12.250)", "2"}, v2Vergleichsfall{"Price in 1.5", "1"},
		v2Vergleichsfall{"Ref in guid'" + g1 + "'", "1"}, v2Vergleichsfall{"Ref in (guid'" + g2 + "',guid'" + g1 + "')", "1,2"},
		v2Vergleichsfall{"Created in datetime'2020-01-02T03:04:05'", "1"},
		v2Vergleichsfall{"Created in (datetime'2021-01-01T00:00:00.123',datetime'2020-01-02T03:04:05')", "1,2"},
		// verknüpft mit `eq`, `and`, `or`, `not`
		v2Vergleichsfall{"Name in 'Anvil','Bolt' and Id eq 2", "2"}, v2Vergleichsfall{"Id eq 2 and Name in ('Anvil','Bolt')", "2"},
		v2Vergleichsfall{"Name in 'Anvil','Bolt' and Id gt 5", ""}, v2Vergleichsfall{"Id eq 3 or Name in 'Anvil'", "1,3"},
		v2Vergleichsfall{"Name in 'Anvil' or Name in 'Bolt'", "1,2"}, v2Vergleichsfall{"(Name in 'Anvil','Bolt') and Id in 1,2", "1,2"},
		v2Vergleichsfall{"Name in 'Anvil','Bolt' and not (Id in 1)", "2"},
		// `null` trifft nie; `not`, `eq false` und `ne true` treffen die Entity ohne Wert
		v2Vergleichsfall{"not (Name in 'Anvil')", "2,3"}, v2Vergleichsfall{"not (Name in 'Anvil','Bolt')", "3"},
		v2Vergleichsfall{"Name in 'Anvil' eq false", "2,3"}, v2Vergleichsfall{"Stock in 10 ne true", "2,3"},
	)
}

// TestV2In (I1, I2, I5 bis I8, I13, I15, I16; LH-FA-17 Zusage i): am Prozess im Modus mock filtert ein V2-Service mit `in` in beiden
// Formen die erwartete Menge, mit einem Literal je Typ der Properties, verknüpft und mit `not`; ein Wert ohne Treffer ist die leere
// Liste, `/$count` zählt die Treffer, an einer einzelnen Entity ist es 501 `ODR-E6001`. 1000 Werte sind lesbar, 1001 sind 400.
func TestV2In(t *testing.T) {
	w := v2Aufbau(t)
	frage := w.mock()
	filter := func(ausdruck string) antwort {
		return frage("GET", "/odata/Products?$filter="+url.PathEscape(ausdruck))
	}
	faelle := v2InFaelle()
	v2Zaehle(t, "Ausdrücke mit in", len(faelle), 12+7+4+17+7+4)
	for _, f := range faelle {
		r := filter(f.ausdruck)
		if r.status != 200 {
			t.Errorf("%s: %d %s", f.ausdruck, r.status, r.body)
			continue
		}
		es, _ := v2Elemente(t, r.body)
		if got := v2Ids(t, es); got != f.ids {
			t.Errorf("%s: Ids %q, erwartet %q", f.ausdruck, got, f.ids)
		}
	}
	// die Grenze: 1000 Werte (roh, unter 8192 Bytes) in beiden Formen, der 1001. ist 400 `ODR-E6005`
	werte := func(n int) string {
		var teile []string
		for i := range n {
			teile = append(teile, "'v"+strconv.Itoa(i)+"'")
		}
		teile[n-1] = "'Bolt'"
		return strings.Join(teile, ",")
	}
	for _, form := range []string{"Name%%20in%%20(%s)", "Name%%20in%%20%s"} {
		r := frage("GET", "/odata/Products?$filter="+fmt.Sprintf(form, werte(1000)))
		es, _ := v2Elemente(t, r.body)
		if r.status != 200 || v2Ids(t, es) != "2" {
			t.Errorf("1000 Werte: %d, Ids %q", r.status, v2Ids(t, es))
		}
		v2Fehlerobjekt(t, "1001 Werte", frage("GET", "/odata/Products?$filter="+fmt.Sprintf(form, werte(1001))), 400, "ODR-E6005", "Bolt")
	}
	// `/$count` zählt die Treffer; an einer einzelnen Entity ist `$filter` 501
	if r := frage("GET", "/odata/Products/$count?$filter="+url.PathEscape("Name in 'Anvil','Bolt'")); r.status != 200 || string(r.body) != "2" {
		t.Errorf("$count mit in: %d %s", r.status, r.body)
	}
	if r := frage("GET", "/odata/Products/$count?$filter="+url.PathEscape("Name in 'Nichts'")); r.status != 200 || string(r.body) != "0" {
		t.Errorf("$count ohne Treffer: %d %s", r.status, r.body)
	}
	v2Fehlerobjekt(t, "Einzel-Entity", frage("GET", "/odata/Products(1)?$filter="+url.PathEscape("Name in 'Anvil'")), 501, "ODR-E6001")
}

// TestV2InPlus (I14; SPEC-173 Nr. 8 und 10 g): ein `+` statt `%20` im Query liest `in` wie jedes Wort: mit der Vorgabe gleicht die
// Anfrage der mit `%20`, mit `SERVICE_QUERY_PLUS=literal` ist sie nicht 200, die mit `%20` antwortet unverändert. Menge 4 Anfragen ×
// 2 Lesarten.
func TestV2InPlus(t *testing.T) {
	w := v2Aufbau(t)
	anfragen := []struct{ query, ids string }{
		{"$filter=Name+in+('Anvil','Bolt')", "1,2"}, {"$filter=Name+in+'Bolt'", "2"}, {"$filter=Name+in+('Bolt')+and+Id+eq+2", "2"},
		{"$filter=Id+in+1,3", "1,3"},
	}
	v2Zaehle(t, "Anfragen", len(anfragen), 4)
	for _, lesart := range []string{"", "literal"} {
		var extra []string
		if lesart != "" {
			extra = []string{"SERVICE_QUERY_PLUS=" + lesart}
		}
		h, c := w.start("mock", extra...)
		frage := w.anfrageAn(c)
		for _, a := range anfragen {
			mitPlus := frage("GET", "/odata/Products?"+a.query)
			mitEscape := frage("GET", "/odata/Products?"+strings.ReplaceAll(a.query, "+", "%20"))
			was := fmt.Sprintf("Lesart %q, %s", lesart, a.query)
			es, _ := v2Elemente(t, mitEscape.body)
			if mitEscape.status != 200 || v2Ids(t, es) != a.ids {
				t.Errorf("%s mit %%20: %d %s", was, mitEscape.status, mitEscape.body)
			}
			switch {
			case lesart == "literal" && mitPlus.status == 200:
				t.Errorf("%s: %d %s, erwartet einen Fehler (das `+` gehört zum Wort)", was, mitPlus.status, mitPlus.body)
			case lesart == "" && !v2GleicheAntwort(mitPlus, mitEscape):
				t.Errorf("%s: %d %s, mit %%20 %d %s", was, mitPlus.status, mitPlus.body, mitEscape.status, mitEscape.body)
			}
		}
		if err := h.Herunterfahren(context.Background()); err != nil {
			t.Fatalf("Herunterfahren: %v", err)
		}
	}
}

// TestV2InFehler (I8 bis I11): ein Wert anderen Typs, eine Zahl außerhalb des Bereichs, eine unbekannte Property und eine ungültige
// Form der Liste sind 400 `ODR-E6005`; `null`, eine Property und ein Aufruf als Wert und ein anderer Operand links sind 501 `ODR-E6006`;
// eine Property eines nicht unterstützten Typs ist 501 `ODR-E6001`. Menge 17 + 9 + 1.
func TestV2InFehler(t *testing.T) {
	w := v2Aufbau(t)
	frage := w.mock()
	filter := func(ausdruck string) antwort {
		return frage("GET", "/odata/Products?$filter="+url.PathEscape(ausdruck))
	}
	ungueltig := []string{"Id in 'a'", "Name in 1", "Active in 1", "Ref in 'x'", "Created in 1", "Price in 'x'", "Name in 'a',1", "Stock in 2147483648",
		"Stock in (1,2147483648)", "Id in 1.5", "Unbekannt in 1", "Name in ()", "Name in", "Name in 'a',", "Name in ('a'", "Name in ('a'),'b'", "Name in 'a' 'b'"}
	for _, ausdruck := range ungueltig {
		v2Fehlerobjekt(t, ausdruck, filter(ausdruck), 400, "ODR-E6005")
	}
	ausserhalb := []string{"Name in null", "Name in ('a',null)", "Name in Id", "Name in tolower('A')", "tolower(Name) in 'a'", "1 in 'a'",
		"Name eq 1 in 'a'", "not Name in 'a'", "Name in 'a' in 'b'"}
	for _, ausdruck := range ausserhalb {
		v2Fehlerobjekt(t, ausdruck, filter(ausdruck), 501, "ODR-E6006")
	}
	v2Fehlerobjekt(t, "Weight in 1.5", filter("Weight in 1.5"), 501, "ODR-E6001")
	v2Zaehle(t, "ungültig", len(ungueltig), 17)
	v2Zaehle(t, "außerhalb", len(ausserhalb), 9)
}

// TestV2InMaskiert (LH-QA-04): `in` über einer Property, deren Wert die Aufnahme redigiert hat, ist am Mock 422 `ODR-E6003` (die
// Property ist nicht beobachtet), in beiden Formen und mit einem oder mehreren Werten, auch hinter einem `and`, dessen linke Seite nie wahr
// ist; kein Wert der Property steht im Body. Die Property ohne `in` und `in` über `Name` sind die Kontrollen. Menge 3 Formen × 2 + 1.
func TestV2InMaskiert(t *testing.T) {
	w := v2AufbauVon(t, neuerV2DienstMit(t, v2KontenAntwort), v2KontenAustausche(), v2HashVon(v2KontenMetadaten))
	frage := w.mock()
	filter := func(ausdruck string) antwort {
		return frage("GET", "/odata/Konten?$filter="+url.PathEscape(ausdruck))
	}
	formen := []string{"password in 'x'", "password in ('x','y')", "password in 'x','y'"}
	n := 0
	for _, f := range formen {
		for _, ausdruck := range []string{f, "Id eq 99 and " + f} {
			n++
			v2Fehlerobjekt(t, ausdruck, filter(ausdruck), 422, "ODR-E6003", v2Geheimnis1, v2Geheimnis2, "REDACTED")
		}
	}
	v2Zaehle(t, "Ausdrücke über `password`", n, 2*len(formen))
	r := filter("Name in 'Anvil'")
	es, _ := v2Elemente(t, r.body)
	if r.status != 200 || v2Ids(t, es) != "1" || strings.Contains(string(r.body), "S3CR3T") || strings.Contains(string(r.body), "REDACTED") {
		t.Errorf("Name in 'Anvil': %d %s", r.status, r.body)
	}
}

// TestV2InAufzeichnung (I17, SPEC-173 Nr. 10 g): die Query mit `in` erreicht Upstream und Ablage unverändert.
// Replay ordnet die unterschiedlichen Antworten ihren Queries zu, auch in umgekehrter Anfragereihenfolge.
func TestV2InAufzeichnung(t *testing.T) {
	faelle := []struct{ query, body string }{
		{"$filter=Name%20in%20('Anvil','Bolt')", v2RefProducts},
		{"$filter=Name%20in%20'Anvil','Bolt'", v2RefProductsAll},
		{"$filter=Name+in+('Nichts')", v2RefArchiv},
		{"$filter=Name%20IN%20'Bolt'", `{"d":{"results":[` + v2RefProdukt2 + `]}}`},
	}
	ref := neuerV2DienstMit(t, func(pfad, query string, json bool) (string, string, bool) {
		for _, f := range faelle {
			if pfad == "/odata/Products" && query == f.query {
				return v2TypJSON, f.body, true
			}
		}
		return v2Antwort(pfad, query, json)
	})
	austausche := slices.Clone(v2Austausche()[:2])
	for i, f := range faelle {
		austausche = append(austausche, v2Austausch{"I" + strconv.Itoa(i+1), "/odata/Products?" + f.query, acceptJSON, v2TypJSON, f.body})
	}
	w := v2AufbauVon(t, ref, austausche, v2MetadatenHash())
	gesehen := w.ref.alle()
	v2Zaehle(t, "Requests am Referenzdienst", len(gesehen), len(austausche))

	ctx := context.Background()
	db, err := sqlite.Open(ctx, filepath.Join(w.dir, "odata-recorder.db"), sqlite.Options{})
	if err != nil {
		t.Fatalf("Ablage öffnen: %v", err)
	}
	defer func() { _ = db.Close() }()
	exs, err := db.Recording().ListBySession(ctx, w.sessionID)
	if err != nil {
		t.Fatalf("Exchanges: %v", err)
	}
	if len(gesehen) != len(austausche) || len(exs) != len(austausche) {
		t.Fatalf("%d Requests und %d Exchanges, erwartet je %d", len(gesehen), len(exs), len(austausche))
	}

	_, c := w.start("replay")
	header := kopf(w.ws)
	header["Accept"] = acceptJSON
	header["X-Recorder-Recording-Session"], header["X-Recorder-Replay-Session"] = w.sessionID, "v2-in-replay"
	for i := len(faelle) - 1; i >= 0; i-- {
		f := faelle[i]
		n := len(austausche) - len(faelle) + i
		if g, e := gesehen[n].query, exs[n].RawQuery; g != f.query || e != f.query {
			t.Errorf("Upstream %q und Ablage %q, erwartet jeweils %q", g, e, f.query)
		}
		if r := w.aufgenommen[n]; r.status != 200 || string(r.body) != f.body {
			t.Errorf("Record %q: %d %s", f.query, r.status, r.body)
		}
		if r := c.roh("GET", "/odata/Products?"+f.query, header, ""); r.status != 200 || string(r.body) != f.body {
			t.Errorf("Replay %q: %d %s", f.query, r.status, r.body)
		}
	}
	v2Zaehle(t, "Requests nach Replay", len(w.ref.alle()), len(austausche))
}

// TestV2Abdeckung: eine Collection und ihre Anzahl über ein Entity-Set, das partial ist, sind ohne Angabe ODR-E6003, mit
// STRICT_COVERAGE=false die bekannten Entities; `X-Recorder-Coverage` nennt den Zustand.
func TestV2Abdeckung(t *testing.T) {
	w := v2Aufbau(t)
	n := 0
	for _, strikt := range []bool{true, false} {
		extra := []string{"STRICT_COVERAGE=false"}
		if strikt {
			extra = nil
		}
		h, c := w.start("mock", extra...)
		frage := w.anfrageAn(c)
		for _, e := range []struct{ pfad, set, zustand, body string }{
			{"/odata/KInt32", "KInt32", "partial", `{"d":{"results":[{"__metadata":{"uri":"http://mock.example/odata/KInt32(1)","type":"Ref.KInt32"},"Id":1,"Name":"Ganz"}]}}`},
			{"/odata/KInt32/$count", "KInt32", "partial", "1"},
			{"/odata/Products", "Products", "complete", v2Collection},
			{"/odata/Products/$count", "Products", "complete", "3"},
		} {
			n++
			r := frage("GET", e.pfad)
			if strikt && e.zustand != "complete" {
				v2Fehlerobjekt(t, e.pfad, r, 422, "ODR-E6003")
				continue
			}
			if r.status != 200 || string(r.body) != e.body || r.header.Get("X-Recorder-Coverage") != e.zustand {
				t.Errorf("strikt=%v %s: %d %q %s", strikt, e.pfad, r.status, r.header.Get("X-Recorder-Coverage"), r.body)
			}
		}
		if err := h.Herunterfahren(context.Background()); err != nil {
			t.Fatalf("Herunterfahren: %v", err)
		}
	}
	v2Zaehle(t, "Werte × Anfragen", n, 2*4)
}

// TestV2Leer: vier Wege zu einem leeren Ergebnis, ohne und mit `$inlinecount`, byte-gleich.
func TestV2Leer(t *testing.T) {
	w := v2Aufbau(t)
	frage := w.mock()
	wege := []struct{ name, set, query, anzahl string }{
		{"Filter ohne Treffer", "Products", "$filter=Id%20gt%2099", "0"},
		{"$skip über das Ende", "Products", "$skip=10", "3"},
		{"$top=0", "Products", "$top=0", "3"},
		{"leeres Set", "Archive", "", "0"},
	}
	n := 0
	for _, weg := range wege {
		for _, mit := range []bool{false, true} {
			query, soll := weg.query, `{"d":{"results":[]}}`
			if mit {
				query += "&$inlinecount=allpages"
				soll = `{"d":{"__count":"` + weg.anzahl + `","results":[]}}`
			}
			pfad := "/odata/" + weg.set
			if q := strings.TrimPrefix(query, "&"); q != "" {
				pfad += "?" + q
			}
			n++
			r := frage("GET", pfad)
			if r.status != 200 || string(r.body) != soll {
				t.Errorf("%s mit=%v: %d %s, erwartet %s", weg.name, mit, r.status, r.body, soll)
			}
		}
	}
	v2Zaehle(t, "Wege × {ohne, mit}", n, 4*2)
}

// v2Fehlerobjekt prüft Status, Kopfzeilen und Body der Fehlerantwort eines V2-Service im Modus mock in der Form von OData V2: der
// Body ist byte-gleich `code` und `message` mit `lang` `de` und `value` des Codes, ohne `target`, dazu `Content-Type` mit charset,
// `Content-Length`, `DataServiceVersion: 2.0`, kein `OData-Version` und die Korrelations-ID; keiner der Werte der Anfrage steht im Body.
func v2Fehlerobjekt(t *testing.T, was string, r antwort, status int, code string, werte ...string) {
	t.Helper()
	c, ok := model.ParseCode(code)
	if !ok {
		t.Fatalf("%s: kein Code %q", was, code)
	}
	soll := `{"error":{"code":"` + code + `","message":{"lang":"de","value":"` + c.Message() + `"}}}`
	if r.status != status || string(r.body) != soll {
		t.Errorf("%s: %d %s, erwartet %d %s", was, r.status, r.body, status, soll)
	}
	if !slices.Equal(r.header.Values("DataServiceVersion"), []string{"2.0"}) || len(r.header.Values("OData-Version")) != 0 ||
		r.header.Get("X-Correlation-Id") == "" || r.header.Get("Content-Type") != "application/json;charset=utf-8" ||
		r.header.Get("Content-Length") != strconv.Itoa(len(soll)) {
		t.Errorf("%s: Kopfzeilen %v", was, r.header)
	}
	for _, wert := range werte {
		if strings.Contains(string(r.body), wert) {
			t.Errorf("%s: der Body nennt %q: %s", was, wert, r.body)
		}
	}
}

// v2GemeinsamesObjekt prüft die gemeinsame Form der Fehlerantwort: der Body ist das Objekt des Codes mit `code`, `message` und
// `target`, `Content-Type: application/json`, `Content-Length`, kein Kennzeichen der Version und die Korrelations-ID.
func v2GemeinsamesObjekt(t *testing.T, was string, r antwort, status int, code model.Code) {
	t.Helper()
	soll := `{"error":{"code":"` + code.String() + `","message":"` + code.Message() + `","target":"` + string(code.Zielbereich()) + `"}}`
	if r.status != status || string(r.body) != soll {
		t.Errorf("%s: %d %s, erwartet %d %s", was, r.status, r.body, status, soll)
	}
	if len(r.header.Values("DataServiceVersion")) != 0 || len(r.header.Values("OData-Version")) != 0 || r.header.Get("X-Correlation-Id") == "" ||
		r.header.Get("Content-Type") != "application/json" || r.header.Get("Content-Length") != strconv.Itoa(len(soll)) {
		t.Errorf("%s: Kopfzeilen %v", was, r.header)
	}
}

// TestV2Kompat: 6 Ursachen × 2 Anfragen außerhalb des Umfangs sind 501 ODR-E6006; der Zustand des Workspace bleibt.
func TestV2Kompat(t *testing.T) {
	w := v2Aufbau(t)
	vorher := w.ausgang()
	h, c := w.start("mock")
	frage := w.anfrageAn(c)
	faelle := map[string][]struct {
		methode, pfad string
		werte         []string
	}{
		"format":      {{"GET", "/odata/Products?$format=atom", []string{"atom"}}, {"GET", "/odata/Products?$format=xml", []string{"xml"}}},
		"methode":     {{"post", "/odata/Products", []string{"post"}}, {"Merge", "/odata/Products(1)", []string{"Merge"}}},
		"pfad":        {{"GET", "/odata/", nil}, {"GET", "/odata/Products(1)/Category", []string{"Category"}}},
		"option":      {{"GET", "/odata/Products?$expand=Category", []string{"Category", "expand"}}, {"GET", "/odata/Products?$count=true", []string{"$count"}}},
		"filter":      {{"GET", "/odata/Products?$filter=length(Name)%20eq%201", []string{"length"}}, {"GET", "/odata/Products?$filter=Price%20add%201%20gt%202", []string{"Price"}}},
		"literal_typ": {{"GET", "/odata/Products?$filter=Price%20gt%201.5f", []string{"1.5f"}}, {"GET", "/odata/Products?$filter=Id%20eq%20X'AA'", []string{"X'AA'"}}},
	}
	v2Zaehle(t, "Ursachen", len(faelle), 6)
	n := 0
	for ursache, anfragen := range faelle {
		v2Zaehle(t, "Anfragen je Ursache "+ursache, len(anfragen), 2)
		for _, a := range anfragen {
			n++
			v2Fehlerobjekt(t, ursache+" "+a.methode+" "+a.pfad, frage(a.methode, a.pfad), 501, "ODR-E6006", a.werte...)
		}
	}
	v2Zaehle(t, "Fälle", n, 6*2)
	if err := h.Herunterfahren(context.Background()); err != nil {
		t.Fatalf("Herunterfahren: %v", err)
	}
	if nachher := w.stand(); !reflect.DeepEqual(nachher, vorher) {
		t.Errorf("Zustand geändert: %+v statt %+v", nachher, vorher)
	}
}

// v2OhneBody sendet die Anfrage mit `Expect: 100-continue` und angekündigtem Body, den er nie schickt, und liefert die erste
// Antwort: ein Dienst, der den Body liest, antwortet zuerst mit `100 Continue`.
func v2OhneBody(t *testing.T, adresse, methode, pfad, ws string) antwort {
	t.Helper()
	conn, err := (&net.Dialer{}).DialContext(context.Background(), "tcp", adresse)
	if err != nil {
		t.Fatalf("Verbindung: %v", err)
	}
	defer func() { _ = conn.Close() }()
	_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
	_, err = fmt.Fprintf(conn, "%s %s HTTP/1.1\r\nHost: %s\r\nX-Recorder-Workspace: %s\r\nContent-Type: application/json\r\n"+
		"Content-Length: 9\r\nExpect: 100-continue\r\nConnection: close\r\n\r\n", methode, pfad, adresse, ws)
	if err != nil {
		t.Fatalf("Anfrage: %v", err)
	}
	leser := bufio.NewReader(conn)
	resp, err := http.ReadResponse(leser, &http.Request{Method: methode})
	if err != nil {
		t.Fatalf("%s %s: %v", methode, pfad, err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("%s %s: Body: %v", methode, pfad, err)
	}
	return antwort{status: resp.StatusCode, header: resp.Header, body: b}
}

// TestV2Methoden prüft unbekannte Verben vor dem Body und HEAD gegen GET.
func TestV2Methoden(t *testing.T) {
	w := v2Aufbau(t)
	vorher := w.ausgang()
	h, c := w.start("mock")
	frage := w.anfrageAn(c)
	methoden := []string{"post", "put", "patch", "Merge", "delete", "OPTIONS"}
	ressourcen := []string{"/odata/Products", "/odata/Products(1)", "/odata/Products/$count", "/odata/$metadata"}
	n := 0
	for _, m := range methoden {
		for _, p := range ressourcen {
			n++
			r := v2OhneBody(t, h.Adresse(), m, p, w.ws.ID)
			v2Fehlerobjekt(t, m+" "+p, r, 501, "ODR-E6006")
		}
	}
	v2Zaehle(t, "Methoden × Ressourcen", n, 6*4)
	koepfe := 0
	for _, p := range ressourcen {
		koepfe++
		get, head := frage("GET", p), frage("HEAD", p)
		if head.status != 200 || len(head.body) != 0 || !reflect.DeepEqual(v2Vergleich(get, "Content-Length"), v2Vergleich(head, "Content-Length")) {
			t.Errorf("HEAD %s: %d %v %q, GET %v", p, head.status, head.header, head.body, get.header)
		}
	}
	v2Zaehle(t, "HEAD", koepfe, 4)
	// HEAD auf einen Fehler: der Kopf der Form von V2 samt Content-Length, kein Body; ein Pfad ohne Service behält die gemeinsame Form.
	get, head := frage("GET", "/odata/BestProducts"), frage("HEAD", "/odata/BestProducts")
	v2Fehlerobjekt(t, "GET auf einen Fehler", get, 404, "ODR-E6008")
	if head.status != 404 || len(head.body) != 0 || !reflect.DeepEqual(v2Vergleich(get), v2Vergleich(head)) {
		t.Errorf("HEAD auf einen Fehler: %d %v %q, GET %v", head.status, head.header, head.body, get.header)
	}
	v2GemeinsamesObjekt(t, "Pfad ohne Service", frage("GET", "/nichts/Products"), 404, model.CodeE5005)
	if err := h.Herunterfahren(context.Background()); err != nil {
		t.Fatalf("Herunterfahren: %v", err)
	}
	if nachher := w.stand(); !reflect.DeepEqual(nachher, vorher) {
		t.Errorf("Zustand geändert: %+v statt %+v", nachher, vorher)
	}
}

// v2Vergleich sind die Header ohne die, die der Prozess je Antwort setzt (Date, X-Correlation-Id), und ohne die genannten.
func v2Vergleich(a antwort, ohne ...string) http.Header {
	h := a.header.Clone()
	for _, n := range append([]string{"Date", "X-Correlation-Id"}, ohne...) {
		h.Del(n)
	}
	return h
}

// v2GleicheAntwort sagt, ob zwei Antworten in Status, Body und Headern (ohne Date und X-Correlation-Id) gleich sind.
func v2GleicheAntwort(a, b antwort) bool {
	return a.status == b.status && string(a.body) == string(b.body) && reflect.DeepEqual(v2Vergleich(a), v2Vergleich(b))
}

// v2FuenfArten sind die vier Arten des Erfolgs und der Fehler ODR-E6006.
func v2FuenfArten() []string {
	return []string{"/odata/$metadata", "/odata/Products", "/odata/Products(1)", "/odata/Products/$count", "/odata/Products?$format=atom"}
}

// TestV2Kopfzeilen: jede der 17 Formen der Versions-Kopfzeilen ändert an den fünf Arten nichts.
func TestV2Kopfzeilen(t *testing.T) {
	w := v2Aufbau(t)
	frage := w.mock()
	namen := []string{"DataServiceVersion", "MaxDataServiceVersion", "MinDataServiceVersion", "OData-Version"}
	werte := []string{"2.0", "4.0", "1.0", "3.0"}
	var formen [][]string
	for _, n := range namen {
		for _, v := range werte {
			formen = append(formen, []string{n, v})
		}
	}
	formen = append(formen, []string{namen[0], "1.0", namen[1], "1.0", namen[2], "3.0", namen[3], "4.0"})
	v2Zaehle(t, "Namen", len(namen), 4)
	v2Zaehle(t, "Werte", len(werte), 4)
	v2Zaehle(t, "Formen", len(formen), 17)
	arten := v2FuenfArten()
	v2Zaehle(t, "Arten", len(arten), 5)
	ohne := map[string]antwort{}
	for _, p := range arten {
		ohne[p] = frage("GET", p)
	}
	n := 0
	for _, f := range formen {
		for _, p := range arten {
			n++
			if got := frage("GET", p, f...); !v2GleicheAntwort(got, ohne[p]) {
				t.Errorf("%v %s: %d %v %s", f, p, got.status, got.header, got.body)
			}
		}
	}
	v2Zaehle(t, "Fälle", n, 17*5)
	if ohne[arten[0]].status != 200 || ohne[arten[4]].status != 501 {
		t.Errorf("Ausgangsantworten: %d, %d", ohne[arten[0]].status, ohne[arten[4]].status)
	}
}

// TestV2Accept: `Accept` ändert an Collection, Entity und Anzahl nichts, auch `application/atom+xml`.
func TestV2Accept(t *testing.T) {
	w := v2Aufbau(t)
	frage := w.mock()
	accepts := []string{"", "application/json", "application/atom+xml", "application/xml", "*/*"}
	arten := v2Arten()[1:]
	n := 0
	for _, a := range accepts {
		for _, e := range arten {
			n++
			var r antwort
			if a == "" {
				r = frage("GET", e.pfad)
			} else {
				r = frage("GET", e.pfad, "Accept", a)
			}
			if r.status != 200 || string(r.body) != e.body || r.header.Get("Content-Type") != e.typ {
				t.Errorf("Accept %q %s: %d %q %s", a, e.art, r.status, r.header.Get("Content-Type"), r.body)
			}
		}
	}
	v2Zaehle(t, "Accept × Arten", n, 5*3)
}

// TestV2SchluesselLiteral: der Mock findet jede importierte Entity der sieben Schlüsseltypen über jede der 11 Formen des
// Literals.
func TestV2SchluesselLiteral(t *testing.T) {
	w := v2Aufbau(t)
	frage := w.mock()
	formen := []struct{ set, literal, name string }{
		{"KString", `'a''b'`, "Zeichen"},
		{"KBoolean", `true`, "Wahr"},
		{"KInt32", `1`, "Ganz"},
		{"KInt64", `7`, "Lang"},
		{"KInt64", `7L`, "Lang"},
		{"KInt64", `7l`, "Lang"},
		{"KDecimal", `1.5`, "Dezimal"},
		{"KDecimal", `1.5M`, "Dezimal"},
		{"KDecimal", `1.5m`, "Dezimal"},
		{"KGuid", `guid'0a1b2c3d-4e5f-6a7b-8c9d-0e1f2a3b4c5d'`, "Kennung"},
		{"KDateTime", `datetime'2020-01-02T03:04:05'`, "Zeit"},
	}
	sets := map[string]bool{}
	for _, f := range formen {
		sets[f.set] = true
		r := frage("GET", "/odata/"+f.set+"("+f.literal+")")
		if r.status != 200 || string(v2ProduktAus(t, r.body, -1)["Name"]) != strconv.Quote(f.name) {
			t.Errorf("%s(%s): %d %s", f.set, f.literal, r.status, r.body)
		}
	}
	v2Zaehle(t, "Typen", len(sets), 7)
	v2Zaehle(t, "Formen", len(formen), 11)
}

// TestV2Kreuzdokument: ein Dokument anderer Version als der deklarierten ist ODR-E6004, nichts ist geschrieben.
func TestV2Kreuzdokument(t *testing.T) {
	faelle := []struct {
		name, version string
		upstream      func(*testing.T) string
		hash          string
	}{
		{"V2-Dokument unter 4.0", "4.0", func(t *testing.T) string { return neuerV2Dienst(t).URL() }, v2MetadatenHash()},
		{"V4-Dokument unter 2.0", "2.0", func(t *testing.T) string { return neuerReferenzdienst(t).URL() }, csdlHash()},
	}
	v2Zaehle(t, "Richtungen", len(faelle), 2)
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			ctx := context.Background()
			dir := t.TempDir()
			rec := hochgefahren(ctx, t, konfig(t, "record", dir, f.upstream(t)+"/odata", "SERVICE_ODATA_VERSION="+f.version))
			sessions, err := rec.Sessions().List(ctx)
			if err != nil || len(sessions) != 1 {
				t.Fatalf("Session: %+v, %v", sessions, err)
			}
			c := neuerClient(t, rec.Adresse())
			if r := c.roh("GET", "/odata/$metadata", map[string]string{"Accept": acceptXML}, ""); r.status != 200 {
				t.Fatalf("$metadata: %d", r.status)
			}
			if s, err := rec.Sessions().Beenden(ctx, sessions[0].ID); err != nil || s.Status != model.SessionComplete {
				t.Fatalf("Beenden: %+v, %v", s, err)
			}
			_, err = rec.Import().Import(ctx, inbound.ImportAnfrage{
				ImportID: "v2-kreuz", ServiceID: serviceID, SourceSessionIDs: []string{sessions[0].ID}, MetadataHash: f.hash,
			})
			var fe *inbound.Fehler
			if !errors.As(err, &fe) || fe.Code != model.CodeE6004 {
				t.Errorf("Import: %v, erwartet ODR-E6004", err)
			}
			if imp, err := rec.Import().Get(ctx, "v2-kreuz"); err == nil {
				t.Errorf("Import-Eintrag: %+v", imp)
			}
			if err := rec.Herunterfahren(ctx); err != nil {
				t.Fatalf("Herunterfahren: %v", err)
			}
			db, err := sqlite.Open(ctx, filepath.Join(dir, "odata-recorder.db"), sqlite.Options{})
			if err != nil {
				t.Fatalf("Ablage öffnen: %v", err)
			}
			defer func() { _ = db.Close() }()
			if snaps, err := db.Snapshots().List(ctx, serviceID); err != nil || len(snaps) != 0 {
				t.Errorf("Baselines: %d, %v", len(snaps), err)
			}
			if svc, err := db.Metadata().Get(ctx, serviceID); err != nil || svc.MetadataBlob != "" {
				t.Errorf("metadata_blob %q, %v", svc.MetadataBlob, err)
			}
		})
	}
}

// TestV2Replay: im Modus replay sind die 12 vollständig aufgezeichneten Austausche in Status und Body byte-gleich, E4 ist
// 422 ODR-E5008; der Referenzdienst bleibt unberührt.
func TestV2Replay(t *testing.T) {
	w := v2Aufbau(t)
	vor := w.ref.requests.Load()
	_, c := w.start("replay")
	z := kopf(w.ws)
	z["X-Recorder-Recording-Session"], z["X-Recorder-Replay-Session"] = w.sessionID, "v2-replay"
	n, gleich, abgewiesen := 0, 0, 0
	for i, a := range v2Austausche() {
		n++
		kopfzeilen := map[string]string{}
		for k, v := range z {
			kopfzeilen[k] = v
		}
		if a.accept != "" {
			kopfzeilen["Accept"] = a.accept
		}
		r := c.roh("GET", a.pfad, kopfzeilen, "")
		if a.nr == "E4" {
			v2GemeinsamesObjekt(t, "E4 im Modus replay", r, 422, model.CodeE5008)
			abgewiesen++
			continue
		}
		if r.status != w.aufgenommen[i].status || string(r.body) != string(w.aufgenommen[i].body) || string(r.body) != a.body {
			t.Errorf("%s: %d %s", a.nr, r.status, r.body)
		}
		gleich++
	}
	v2Zaehle(t, "Austausche", n, 13)
	v2Zaehle(t, "byte-gleich", gleich, 12)
	v2Zaehle(t, "nicht abspielbar", abgewiesen, 1)
	if got := w.ref.requests.Load(); got != vor {
		t.Errorf("Requests am Referenzdienst %d, vor dem Replay %d", got, vor)
	}
}

// TestV2FormatJSON: eine Aufnahme mit `$format=json` ohne `Accept` ist JSON, importierbar und im Mock lesbar.
func TestV2FormatJSON(t *testing.T) {
	ctx := context.Background()
	ref, dir := neuerV2Dienst(t), t.TempDir()
	rec := hochgefahren(ctx, t, konfig(t, "record", dir, ref.URL()+"/odata", v2Version))
	sessions, err := rec.Sessions().List(ctx)
	if err != nil || len(sessions) != 1 {
		t.Fatalf("Session: %+v, %v", sessions, err)
	}
	c := neuerClient(t, rec.Adresse())
	c.roh("GET", "/odata/$metadata", nil, "")
	if r := c.roh("GET", "/odata/Products?$format=json", nil, ""); r.status != 200 || string(r.body) != v2RefProducts {
		t.Fatalf("Products?$format=json: %d %s", r.status, r.body)
	}
	if s, err := rec.Sessions().Beenden(ctx, sessions[0].ID); err != nil || s.Status != model.SessionComplete {
		t.Fatalf("Beenden: %+v, %v", s, err)
	}
	erg, err := rec.Import().Import(ctx, inbound.ImportAnfrage{ImportID: "v2-format", ServiceID: serviceID, SourceSessionIDs: []string{sessions[0].ID}})
	if err != nil {
		t.Fatalf("Import: %v", err)
	}
	ws, err := rec.Workspaces().Create(ctx, erg.Import.BaselineSnapshotID, "")
	if err != nil {
		t.Fatalf("Workspace: %v", err)
	}
	if err := rec.Herunterfahren(ctx); err != nil {
		t.Fatalf("Herunterfahren: %v", err)
	}
	w := &v2Welt{t: t, dir: dir, ws: ws}
	if r := w.mock()("GET", "/odata/Products?$format=json"); r.status != 200 || string(r.body) != v2Collection {
		t.Errorf("Mock: %d %s", r.status, r.body)
	}
}

// TestV2AdresseFolgt: `__metadata.uri` einer Entity jedes der sieben Schlüsseltypen trägt den Schlüssel in der Literalform der
// V2-URL (Guid und DateTime mit Präfix, der Zeitpunkt ohne `Z`); `GET` darauf ist 200 mit demselben Body.
func TestV2AdresseFolgt(t *testing.T) {
	w := v2Aufbau(t)
	frage := w.mock()
	faelle := []struct{ typ, url, uri string }{
		{"String", "/odata/KString('a''b')", "/odata/KString('a''b')"},
		{"Boolean", "/odata/KBoolean(true)", "/odata/KBoolean(true)"},
		{"Int32", "/odata/KInt32(1)", "/odata/KInt32(1)"},
		{"Int64", "/odata/KInt64(7L)", "/odata/KInt64(7)"},
		{"Decimal", "/odata/KDecimal(1.5M)", "/odata/KDecimal(1.5)"},
		{"Guid", "/odata/KGuid(guid'0a1b2c3d-4e5f-6a7b-8c9d-0e1f2a3b4c5d')", "/odata/KGuid(guid'0a1b2c3d-4e5f-6a7b-8c9d-0e1f2a3b4c5d')"},
		{"DateTime", "/odata/KDateTime(datetime'2020-01-02T03:04:05')", "/odata/KDateTime(datetime'2020-01-02T03%3A04%3A05')"},
	}
	gefolgt := 0
	for _, f := range faelle {
		r := frage("GET", f.url)
		if r.status != 200 {
			t.Errorf("%s %s: %d %s", f.typ, f.url, r.status, r.body)
			continue
		}
		var meta struct {
			URI string `json:"uri"`
		}
		if err := json.Unmarshal(v2ProduktAus(t, r.body, -1)["__metadata"], &meta); err != nil {
			t.Fatalf("%s: __metadata: %v", f.typ, err)
		}
		if meta.URI != v2Basis+f.uri {
			t.Errorf("%s: uri %q, erwartet %q", f.typ, meta.URI, v2Basis+f.uri)
		}
		pfad := strings.TrimPrefix(meta.URI, v2Basis)
		if zweite := frage("GET", pfad); zweite.status != 200 || string(zweite.body) != string(r.body) {
			t.Errorf("%s GET %s: %d %s, erwartet 200 mit %s", f.typ, pfad, zweite.status, zweite.body, r.body)
			continue
		}
		gefolgt++
	}
	v2Zaehle(t, "Schlüsseltypen", len(faelle), 7)
	v2Zaehle(t, "gefolgte Adressen", gefolgt, 7)
}

// TestV2WeitereFolgen: die Antworten auf weitere Anfragen, die das Handbuch zu V2 nennt.
func TestV2WeitereFolgen(t *testing.T) {
	w := v2Aufbau(t)
	frage := w.mock()
	faelle := []struct {
		pfad   string
		status int
		code   string
	}{
		{"/odata/Products(1)/Name", 501, "ODR-E6006"},
		{"/odata/Products(1)/$value", 501, "ODR-E6006"},
		{"/odata/Products(1)/$links/Category", 501, "ODR-E6006"},
		{"/odata/$batch", 501, "ODR-E6006"},
		{"/odata/Products?$callback=f", 501, "ODR-E6006"},
		{"/odata/Products?$count=true", 501, "ODR-E6006"},
		{"/odata/Products(1)?$filter=Id%20eq%201", 501, "ODR-E6001"},
		{"/odata/Products?$filter=Weight%20eq%201", 501, "ODR-E6001"},
		{"/odata/Products?$orderby=Weight", 501, "ODR-E6001"},
		{"/odata/Products?$select=Weight", 501, "ODR-E6001"},
		{"/odata/Products?$filter=Category/Name%20eq%20'a'", 501, "ODR-E6006"},
		{"/odata/Products?$orderby=Ref", 501, "ODR-E6001"},
		{"/odata/KString", 422, "ODR-E6003"},
	}
	for _, op := range []string{"gt", "ge", "lt", "le"} {
		faelle = append(faelle, struct {
			pfad   string
			status int
			code   string
		}{"/odata/Products?$filter=Ref%20" + op + "%20guid'0a1b2c3d-4e5f-6a7b-8c9d-0e1f2a3b4c5d'", 501, "ODR-E6001"})
	}
	for _, f := range faelle {
		v2Fehlerobjekt(t, f.pfad, frage("GET", f.pfad), f.status, f.code)
	}
	if r := frage("GET", "/odata/Products?$format=application/json;odata=verbose"); r.status != 200 || string(r.body) != v2Collection {
		t.Errorf("$format=application/json;odata=verbose: %d %s", r.status, r.body)
	}
}

// TestV2UnbekanntesSet: ein Name, den das Dokument weder als Entity-Set noch als Funktionsimport führt, ist ODR-E6008.
func TestV2UnbekanntesSet(t *testing.T) {
	w := v2Aufbau(t)
	frage := w.mock()
	v2Fehlerobjekt(t, "unbekanntes Set", frage("GET", "/odata/BestProducts"), 404, "ODR-E6008", "BestProducts")
}

// TestV2Funktionsimport: GET und HEAD auf den Funktionsimport `TopProducts` des Referenzdienstes sind in jeder Form der
// Ressource und mit `$top` 501 ODR-E6001; der Fremdname anzahl hat Vorrang (SPEC-173 Nr. 11), `TopProducts()` und ein Literal außerhalb des Umfangs sind
// ODR-E6006, eine nicht lesbare Schlüsselform ODR-E6005, ein Name in anderer Schreibweise ODR-E6008, und der Zustand des
// Workspace bleibt (SPEC-174 Nr. 4, 7).
func TestV2Funktionsimport(t *testing.T) {
	w := v2Aufbau(t)
	vorher := w.ausgang()
	h, c := w.start("mock")
	frage := w.anfrageAn(c)
	n := 0
	pruefe := func(pfad string, status int, code string) {
		n++
		get, head := frage("GET", pfad), frage("HEAD", pfad)
		v2Fehlerobjekt(t, "GET "+pfad, get, status, code, "TopProducts", "topproducts")
		if head.status != status || len(head.body) != 0 ||
			!reflect.DeepEqual(v2Vergleich(get, "Content-Length"), v2Vergleich(head, "Content-Length")) {
			t.Errorf("HEAD %s: %d %v %q, GET %d %v", pfad, head.status, head.header, head.body, get.status, get.header)
		}
	}
	for _, form := range []string{"/odata/TopProducts", "/odata/TopProducts(1)", "/odata/TopProducts/$count"} {
		for _, query := range []string{"", "?$top=1"} {
			pruefe(form+query, 501, "ODR-E6001")
		}
		pruefe(form+"?anzahl=1", 501, "ODR-E6006")
	}
	v2Zaehle(t, "Formen × Querys", n, 3*3)
	pruefe("/odata/TopProducts()", 501, "ODR-E6006")
	pruefe("/odata/TopProducts(1.5f)", 501, "ODR-E6006")
	pruefe("/odata/TopProducts(abc)", 400, "ODR-E6005")
	pruefe("/odata/topproducts", 404, "ODR-E6008")
	v2Zaehle(t, "Pfade", n, 3*3+4)
	if err := h.Herunterfahren(context.Background()); err != nil {
		t.Fatalf("Herunterfahren: %v", err)
	}
	if nachher := w.stand(); !reflect.DeepEqual(nachher, vorher) {
		t.Errorf("Zustand geändert: %+v statt %+v", nachher, vorher)
	}
}

// TestV2CursorRundlauf führt die erste und folgenden Seiten über den gebauten V2-Satz mit PageSize 1.
func TestV2CursorRundlauf(t *testing.T) {
	w := v2Aufbau(t)
	frage := w.mock()
	basis := "/odata/Products?paging=cursor&customPageSize=1&$inlinecount=allpages&$select=Id"
	pfad := basis
	for i := 1; i <= 3; i++ {
		r := frage("GET", pfad)
		if r.status != 200 || !slices.Equal(r.header.Values("X-SF-Paging"), []string{"cursor"}) {
			t.Fatalf("Cursor-Seite %d: %d %v", i, r.status, r.header)
		}
		es, count := v2Elemente(t, r.body)
		if len(es) != 1 || count != `"3"` || string(v2Mitglieder(t, es[0])["Id"]) != strconv.Itoa(i) {
			t.Fatalf("Cursor-Seite %d: %s", i, r.body)
		}
		var d struct {
			D struct {
				Next string `json:"__next"`
			}
		}
		if err := json.Unmarshal(r.body, &d); err != nil {
			t.Fatal(err)
		}
		if i == 3 {
			if d.D.Next != "" {
				t.Fatal("Letzte Cursor-Seite mit Link")
			}
		} else {
			if !strings.HasPrefix(d.D.Next, v2Basis+basis+"&$skiptoken=") {
				t.Fatalf("Link: %q", d.D.Next)
			}
			pfad = strings.TrimPrefix(d.D.Next, v2Basis)
		}
	}
}

func TestV2SnapshotRundlauf(t *testing.T) {
	w := v2Aufbau(t)
	h, c := w.start("mock")
	frage := w.anfrageAn(c)
	basis := "/odata/Products?paging=snapshot&customPageSize=1&$inlinecount=allpages&$orderby=Id%20desc&$select=Id"
	pfad := basis
	var ersterLink string
	for i := 3; i >= 1; i-- {
		r := frage("GET", pfad)
		if r.status != 200 || !slices.Equal(r.header.Values("X-SF-Paging"), []string{"snapshot"}) {
			t.Fatalf("Snapshot-Seite %d: %d %v", i, r.status, r.header)
		}
		es, count := v2Elemente(t, r.body)
		if len(es) != 1 || count != `"3"` || string(v2Mitglieder(t, es[0])["Id"]) != strconv.Itoa(i) {
			t.Fatalf("Snapshot-Seite %d: %s", i, r.body)
		}
		var d struct {
			D struct {
				Next string `json:"__next"`
			}
		}
		if e := json.Unmarshal(r.body, &d); e != nil {
			t.Fatal(e)
		}
		if i == 3 {
			ersterLink = strings.TrimPrefix(d.D.Next, v2Basis)
		} else {
			wieder := frage("GET", pfad)
			if wieder.status != 200 || string(wieder.body) != string(r.body) {
				t.Fatalf("Wiederholung %s", wieder.body)
			}
		}
		if i == 1 {
			if d.D.Next != "" {
				t.Fatal("Letzte Snapshot-Seite mit Link")
			}
		} else {
			if !strings.HasPrefix(d.D.Next, v2Basis+basis+"&$skiptoken=") {
				t.Fatalf("Folgelink %s", d.D.Next)
			}
			pfad = strings.TrimPrefix(d.D.Next, v2Basis)
		}
	}
	if _, e := h.Workspaces().Reset(context.Background(), w.ws.ID); e != nil {
		t.Fatal(e)
	}
	if r := frage("GET", ersterLink); r.status != 400 || !strings.Contains(string(r.body), "ODR-E6005") {
		t.Errorf("Token nach Reset %d %s", r.status, r.body)
	}
	if r := frage("GET", basis); r.status != 200 {
		t.Errorf("Neue erste Seite %d %s", r.status, r.body)
	}
}

func TestV2Fremdoptionen(t *testing.T) {
	w := v2Aufbau(t)
	frage := w.mock()
	vor := w.ausgang()
	for _, name := range []string{"recordStatus", "versionId", "filterParentDate", "fromDateX", "Fremd"} {
		for _, pfad := range []string{"/odata/Products", "/odata/Products(1)", "/odata/Products/$count", "/odata/$metadata"} {
			q := pfad + "?sap-client=1&" + name + "=x"
			v2Fehlerobjekt(t, q, frage("GET", q), 501, "ODR-E6006")
		}
	}
	if nach := w.ausgang(); !reflect.DeepEqual(nach, vor) {
		t.Errorf("Fremdoption ändert den Workspace: %+v statt %+v", nach, vor)
	}
}
