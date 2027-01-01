package bootstrap_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/pt9912/odata-recorder/src/bootstrap"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/inbound"
	"github.com/pt9912/odata-recorder/src/hexagon/services/mock"
)

// Der Upstream ist ein kleiner Dienst V2 mit festen Bytes: ein Set `Products` mit einer Entity.
const (
	v2uMetadaten = `<?xml version="1.0" encoding="utf-8"?><edmx:Edmx Version="1.0" xmlns:edmx="http://schemas.microsoft.com/ado/2007/06/edmx"><edmx:DataServices>` +
		`<Schema Namespace="Ref" xmlns="http://schemas.microsoft.com/ado/2008/09/edm"><EntityType Name="Product"><Key><PropertyRef Name="Id"/></Key>` +
		`<Property Name="Id" Type="Edm.Int32" Nullable="false"/><Property Name="Price" Type="Edm.Decimal"/></EntityType>` +
		`<EntityContainer Name="Container"><EntitySet Name="Products" EntityType="Ref.Product"/></EntityContainer></Schema></edmx:DataServices></edmx:Edmx>`
	v2uProduct  = `{"__metadata":{"type":"Ref.Product"},"Id":1,"Price":"2"}`
	v2uProducts = `{"d":{"results":[` + v2uProduct + `]}}`
)

func v2uUpstream(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		typ, body := "application/json", ""
		switch r.URL.Path {
		case "/odata/$metadata":
			typ, body = "application/xml", v2uMetadaten
		case "/odata/Products":
			body = v2uProducts
		case "/odata/Products(1)":
			body = `{"d":` + v2uProduct + `}`
		default:
			w.WriteHeader(http.StatusNotFound)
		}
		w.Header().Set("Content-Type", typ)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

// v2uAufruf ist ein Aufruf des Mock-Ports: die Anfrage, der Zustand des ctx, das Ergebnis.
type v2uAufruf struct {
	anfrage   inbound.Anfrage
	ctxFehler error
	err       error
	status    int
	body      []byte
}

// v2uWache umhüllt den Mock-Port, den der Root baut, und hält jeden Aufruf mit Argument und Ergebnis fest.
type v2uWache struct {
	inner   inbound.MockUseCase
	mu      sync.Mutex
	aufrufe []v2uAufruf
}

func (w *v2uWache) Mock(ctx context.Context, a inbound.Anfrage) (inbound.Antwort, error) {
	eintrag := v2uAufruf{anfrage: a, ctxFehler: ctx.Err()}
	r, err := w.inner.Mock(ctx, a)
	eintrag.err, eintrag.status = err, r.Status
	if r.Body != nil {
		b, lese := io.ReadAll(r.Body)
		_ = r.Body.Close()
		if lese != nil {
			return inbound.Antwort{}, lese
		}
		eintrag.body = b
		r.Body = io.NopCloser(bytes.NewReader(b))
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.aufrufe = append(w.aufrufe, eintrag)
	return r, err
}

func (w *v2uWache) alle() []v2uAufruf {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([]v2uAufruf(nil), w.aufrufe...)
}

func v2uKonfig(t *testing.T, modus, dir string, extra ...string) bootstrap.Konfiguration {
	t.Helper()
	env := append([]string{"MODE=" + modus, "LISTEN=127.0.0.1:8080", "DATA_DIR=" + dir, "SERVICE_ID=v2", "SERVICE_ROOT_PATH=/odata",
		"SERVICE_ODATA_VERSION=2.0"}, extra...)
	k, err := bootstrap.LadeKonfiguration(env)
	if err != nil {
		t.Fatalf("Konfiguration: %v", err)
	}
	k.Listen, k.AdminListen = "127.0.0.1:0", ""
	return k
}

func v2uSende(t *testing.T, adresse, methode, pfad, ws string) (int, []byte) {
	t.Helper()
	req, err := http.NewRequest(methode, "http://"+adresse+pfad, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Accept", "application/json")
	if ws != "" {
		req.Header.Set("X-Recorder-Workspace", ws)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", methode, pfad, err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("%s %s: Body: %v", methode, pfad, err)
	}
	return resp.StatusCode, b
}

// v2uMock nimmt den Upstream auf, importiert, legt einen Workspace an und fährt den Modus mock mit der Wache um den Port.
func v2uMock(t *testing.T) (adresse, workspace string, wache *v2uWache) {
	t.Helper()
	ctx := context.Background()
	dir := t.TempDir()
	rec, err := bootstrap.Build(ctx, v2uKonfig(t, "record", dir, "UPSTREAM_URL="+v2uUpstream(t)+"/odata"), nil)
	if err != nil {
		t.Fatalf("Build record: %v", err)
	}
	t.Cleanup(func() { _ = rec.Herunterfahren(context.Background()) })
	if err := rec.Hochfahren(ctx); err != nil {
		t.Fatalf("Hochfahren record: %v", err)
	}
	sessions, err := rec.Sessions().List(ctx)
	if err != nil || len(sessions) != 1 {
		t.Fatalf("Session: %+v, %v", sessions, err)
	}
	for _, p := range []string{"/odata/$metadata", "/odata/Products", "/odata/Products(1)"} {
		if status, b := v2uSende(t, rec.Adresse(), "GET", p, ""); status != 200 {
			t.Fatalf("Aufnahme %s: %d %s", p, status, b)
		}
	}
	if _, err := rec.Sessions().Beenden(ctx, sessions[0].ID); err != nil {
		t.Fatalf("Beenden: %v", err)
	}
	erg, err := rec.Import().Import(ctx, inbound.ImportAnfrage{ImportID: "v2-ursache", ServiceID: "v2", SourceSessionIDs: []string{sessions[0].ID}})
	if err != nil {
		t.Fatalf("Import: %v", err)
	}
	ws, err := rec.Workspaces().Create(ctx, erg.Import.BaselineSnapshotID, "")
	if err != nil {
		t.Fatalf("Workspace: %v", err)
	}
	if err := rec.Herunterfahren(ctx); err != nil {
		t.Fatalf("Herunterfahren record: %v", err)
	}

	wache = &v2uWache{}
	b := bootstrap.StandardBauteile()
	echt := b.NeuerMock
	gebaut := 0
	b.NeuerMock = func(k mock.Konfig) (inbound.MockUseCase, error) {
		gebaut++
		m, err := echt(k)
		wache.inner = m
		return wache, err
	}
	h, err := bootstrap.BuildMit(ctx, v2uKonfig(t, "mock", dir, "PUBLIC_BASE_URL=http://mock.example"), nil, b)
	if err != nil {
		t.Fatalf("Build mock: %v", err)
	}
	t.Cleanup(func() { _ = h.Herunterfahren(context.Background()) })
	if err := h.Hochfahren(ctx); err != nil {
		t.Fatalf("Hochfahren mock: %v", err)
	}
	if gebaut != 1 {
		t.Fatalf("Mock %d-mal gebaut", gebaut)
	}
	return h.Adresse(), ws.ID, wache
}

// v2uSendeAmPort sendet die Anfrage und liefert den einen Aufruf, den sie am Port auslöste.
func v2uSendeAmPort(t *testing.T, adresse string, wache *v2uWache, methode, pfad, ws string) (v2uAufruf, bool) {
	t.Helper()
	vor := len(wache.alle())
	v2uSende(t, adresse, methode, pfad, ws)
	alle := wache.alle()
	if len(alle) != vor+1 {
		t.Errorf("%s %s: %d Aufrufe des Ports, erwartet 1", methode, pfad, len(alle)-vor)
		return v2uAufruf{}, false
	}
	a := alle[vor]
	pf, query, _ := strings.Cut(pfad, "?")
	if a.anfrage.Methode != methode || a.anfrage.Pfad != pf || a.anfrage.RawQuery != query || a.ctxFehler != nil {
		t.Errorf("%s %s: am Port %s %s ?%s, ctx %v", methode, pfad, a.anfrage.Methode, a.anfrage.Pfad, a.anfrage.RawQuery, a.ctxFehler)
	}
	return a, true
}

// TestV2Ursache: Ursache und Ort je Fall außerhalb des Umfangs und die Rangfolge der Paare, an dem Fehler, den der Port liefert.
func TestV2Ursache(t *testing.T) {
	adresse, ws, wache := v2uMock(t)
	faelle := []struct {
		methode, pfad string
		ursache       model.KompatUrsache
		ort           string
	}{
		{"GET", "/odata/Products?$format=atom", model.KompatFormat, "query/1"},
		{"GET", "/odata/Products?$format=xml", model.KompatFormat, "query/1"},
		{"post", "/odata/Products", model.KompatMethode, ""},
		{"Merge", "/odata/Products(1)", model.KompatMethode, ""},
		{"GET", "/odata/", model.KompatPfad, "pfad"},
		{"GET", "/odata/Products(1)/Category", model.KompatPfad, "pfad/2"},
		{"GET", "/odata/Products?$expand=Category", model.KompatOption, "query/1"},
		{"GET", "/odata/Products?$count=true", model.KompatOption, "query/1"},
		{"GET", "/odata/Products?$filter=length(Name)%20eq%201", model.KompatFilter, "query/1"},
		{"GET", "/odata/Products?$filter=Price%20add%201%20gt%202", model.KompatFilter, "query/1"},
		{"GET", "/odata/Products?$filter=Price%20gt%201.5f", model.KompatLiteralTyp, "query/1"},
		{"GET", "/odata/Products?$filter=Id%20eq%20X'AA'", model.KompatLiteralTyp, "query/1"},
	}
	je := map[model.KompatUrsache]int{}
	for _, f := range faelle {
		je[f.ursache]++
		a, ok := v2uSendeAmPort(t, adresse, wache, f.methode, f.pfad, ws)
		if !ok {
			continue
		}
		var k *model.KompatFehler
		var fe *inbound.Fehler
		if !errors.As(a.err, &k) || !errors.As(a.err, &fe) || fe.Code != model.CodeE6006 {
			t.Errorf("%s %s: %v", f.methode, f.pfad, a.err)
			continue
		}
		if k.Ursache != f.ursache || k.Ort != f.ort {
			t.Errorf("%s %s: Ursache %s Ort %q, erwartet %s %q", f.methode, f.pfad, k.Ursache, k.Ort, f.ursache, f.ort)
		}
	}
	if len(faelle) != 12 || len(je) != len(model.AlleKompatUrsachen()) {
		t.Errorf("Menge: %d Fälle, %d Ursachen; erwartet 12 und 6", len(faelle), len(je))
	}
	for u, n := range je {
		if n != 2 {
			t.Errorf("Ursache %s: %d Fälle", u, n)
		}
	}
	// Paare der Rangfolge: der erste Verstoß entscheidet. kompat leer heißt: kein KompatFehler.
	paare := []struct {
		name, methode, pfad, ws string
		code                    model.Code
		kompat                  model.KompatUrsache
	}{
		{"E5003 vor Kompatibilität", "GET", "/odata/Products?$format=atom", "", model.CodeE5003, ""},
		{"E6005 vor Kompatibilität", "GET", "/odata/Products?$format=atom&$top=-1", ws, model.CodeE6005, ""},
		{"URL-Leser vor methode", "post", "/odata/Products?$expand=Category", ws, model.CodeE6006, model.KompatOption},
		{"methode vor E7001", "post", "/odata/Products", "ws-unbekannt", model.CodeE6006, model.KompatMethode},
	}
	for _, p := range paare {
		a, ok := v2uSendeAmPort(t, adresse, wache, p.methode, p.pfad, p.ws)
		if !ok {
			continue
		}
		var k *model.KompatFehler
		var fe *inbound.Fehler
		if !errors.As(a.err, &fe) || fe.Code != p.code || errors.As(a.err, &k) != (p.kompat != "") || k != nil && k.Ursache != p.kompat {
			t.Errorf("%s: %v, Ursache %+v", p.name, a.err, k)
		}
	}
	if len(paare) != 4 {
		t.Errorf("Menge: %d Paare, erwartet 4", len(paare))
	}
	// Kontrolle des vierten Paares: der Workspace ist unbekannt.
	if a, ok := v2uSendeAmPort(t, adresse, wache, "GET", "/odata/Products", "ws-unbekannt"); ok {
		var fe *inbound.Fehler
		if !errors.As(a.err, &fe) || fe.Code != model.CodeE7001 {
			t.Errorf("GET mit unbekanntem Workspace: %v", a.err)
		}
	}
}

// TestV2AtomProtokoll: die Aufnahme einer Antwort im Format Atom schreibt eine Meldung mit ODR-E2401 auf die Senke des Prozesses,
// eine Antwort in JSON keine.
func TestV2AtomProtokoll(t *testing.T) {
	ctx := context.Background()
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		typ := "application/json"
		if r.Header.Get("Accept") != typ {
			typ = "application/atom+xml;charset=utf-8"
		}
		w.Header().Set("Content-Type", typ)
		_, _ = w.Write([]byte(v2uProducts))
	}))
	t.Cleanup(upstream.Close)
	var senke bytes.Buffer
	h, err := bootstrap.BuildMitSenke(ctx, v2uKonfig(t, "record", t.TempDir(), "UPSTREAM_URL="+upstream.URL+"/odata"), nil, &senke,
		bootstrap.StandardBauteile())
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	t.Cleanup(func() { _ = h.Herunterfahren(context.Background()) })
	if err := h.Hochfahren(ctx); err != nil {
		t.Fatalf("Hochfahren: %v", err)
	}
	if status, b := v2uSende(t, h.Adresse(), "GET", "/odata/Products", ""); status != 200 || string(b) != v2uProducts {
		t.Fatalf("JSON: %d %s", status, b)
	}
	req, err := http.NewRequest(http.MethodGet, "http://"+h.Adresse()+"/odata/Products", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("Atom: %v", err)
	}
	b, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil || resp.StatusCode != 200 || string(b) != v2uProducts {
		t.Fatalf("Atom: %d %s %v", resp.StatusCode, b, err)
	}
	if err := h.Herunterfahren(ctx); err != nil {
		t.Fatalf("Herunterfahren: %v", err)
	}
	if n := strings.Count(senke.String(), "ODR-E2401"); n != 1 {
		t.Errorf("%d Meldungen mit ODR-E2401, erwartet 1: %s", n, senke.String())
	}
}

// TestV2KopfOhneBody: bei HEAD liefert der Port an einem V2-Dienst einen leeren Body, bei GET nicht; der Server schneidet bei
// HEAD jeden Body ab, deshalb zählt der Wert am Port.
func TestV2KopfOhneBody(t *testing.T) {
	adresse, ws, wache := v2uMock(t)
	ressourcen := []string{"/odata/Products", "/odata/Products(1)", "/odata/Products/$count", "/odata/$metadata"}
	n := 0
	for _, p := range ressourcen {
		n++
		get, ok1 := v2uSendeAmPort(t, adresse, wache, "GET", p, ws)
		head, ok2 := v2uSendeAmPort(t, adresse, wache, "HEAD", p, ws)
		if ok1 && ok2 && (get.status != 200 || len(get.body) == 0 || head.status != 200 || len(head.body) != 0) {
			t.Errorf("%s: GET %d %d Bytes (%v), HEAD %d %d Bytes (%v)", p, get.status, len(get.body), get.err, head.status, len(head.body), head.err)
		}
	}
	if n != 4 {
		t.Errorf("Menge: %d Ressourcen, erwartet 4", n)
	}
}

// TestV2CursorUrsache hält den Ort inkompatibler Optionen in beiden Textfolgen und den Tokenfehler am gebauten Port.
func TestV2CursorUrsache(t *testing.T) {
	adresse, ws, wache := v2uMock(t)
	for _, option := range []string{"$orderby=Id", "$top=1", "$skip=1"} {
		for _, query := range []string{"paging=cursor&" + option, option + "&paging=cursor"} {
			a, ok := v2uSendeAmPort(t, adresse, wache, "GET", "/odata/Products?"+query, ws)
			if !ok {
				continue
			}
			var k *model.KompatFehler
			if !errors.As(a.err, &k) || k.Ursache != model.KompatOption || k.Ort != "query/2" {
				t.Errorf("Cursor-Kompatibilität %q: %v", query, a.err)
			}
		}
	}
	for _, query := range []struct{ roh, ort string }{{"paging=cursor&$skiptoken=A", "query/2"}, {"%24skiptoken=A&paging=cursor", "query/1"}} {
		a, ok := v2uSendeAmPort(t, adresse, wache, "GET", "/odata/Products?"+query.roh, ws)
		if !ok {
			continue
		}
		var f *model.URLFehler
		if !errors.As(a.err, &f) || f.Ursache != model.URLWert || f.Ort != query.ort {
			t.Errorf("Cursor-Token %q: %v", query.roh, a.err)
		}
	}
}

// TestV2FremdAmPort prüft Ort und Ursache vor der Methoden-, Workspace- und Mengenauswahl.
func TestV2FremdAmPort(t *testing.T) {
	adresse, ws, wache := v2uMock(t)
	for _, pfad := range []string{"/odata/Products", "/odata/Products(1)", "/odata/Products/$count", "/odata/$metadata", "/odata/NichtDa"} {
		for _, methode := range []string{"GET", "HEAD", "post"} {
			for _, raum := range []string{ws, "ws-unbekannt"} {
				q := pfad + "?sap-client=100&%72ecordStatus=x"
				a, ok := v2uSendeAmPort(t, adresse, wache, methode, q, raum)
				if !ok {
					continue
				}
				var k *model.KompatFehler
				var f *inbound.Fehler
				if methode == "HEAD" && len(a.body) != 0 {
					t.Errorf("HEAD %s: %d Bytes", q, len(a.body))
				}
				if !errors.As(a.err, &k) || k.Ursache != model.KompatOption || k.Ort != "query/2" ||
					!errors.As(a.err, &f) || f.Code != model.CodeE6006 {
					t.Errorf("%s %s %s: %v, %+v", methode, q, raum, a.err, k)
				}
			}
		}
	}
	for _, f := range []struct {
		pfad, raum string
		code       model.Code
	}{
		{"/odata/Products?versionId=x", "", model.CodeE5003},
		{"/odata/Products", "ws-unbekannt", model.CodeE7001},
		{"/odata/NichtDa", ws, model.CodeE6008},
		{"/odata/Products?versionId=x&$top=-1", ws, model.CodeE6005},
	} {
		a, ok := v2uSendeAmPort(t, adresse, wache, "GET", f.pfad, f.raum)
		var fe *inbound.Fehler
		if ok && (!errors.As(a.err, &fe) || fe.Code != f.code) {
			t.Errorf("%s mit %q: %v, erwartet %s", f.pfad, f.raum, a.err, f.code)
		}
	}
}
