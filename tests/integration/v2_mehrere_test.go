package integration_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/pt9912/odata-recorder/src/bootstrap"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/inbound"
)

// v2Gemischt ist ein Datenverzeichnis mit einem Dienst der Version 4.0 unter `/v4` und einem der Version 2.0 unter `/v2`, je
// aufgenommen, importiert und mit einem Workspace; beide Referenzdienste sind beendet.
type v2Gemischt struct {
	t       *testing.T
	dir     string
	eintrag map[string]map[string]string
	ws      map[string]model.Workspace
}

// konfig lädt die Konfiguration mit den Diensten aus einer SERVICES_FILE; nur Listen ist auf Port 0 überschrieben.
func (g *v2Gemischt) konfig(modus string, dienste []string, extra ...string) bootstrap.Konfiguration {
	g.t.Helper()
	var eintraege []map[string]string
	for _, d := range dienste {
		eintraege = append(eintraege, g.eintrag[d])
	}
	b, err := json.Marshal(eintraege)
	if err != nil {
		g.t.Fatal(err)
	}
	datei := filepath.Join(g.t.TempDir(), "dienste.json")
	if err := os.WriteFile(datei, b, 0o600); err != nil {
		g.t.Fatal(err)
	}
	env := append([]string{"MODE=" + modus, "LISTEN=127.0.0.1:8080", "DATA_DIR=" + g.dir, "SERVICES_FILE=" + datei,
		"PUBLIC_BASE_URL=" + v2Basis}, extra...)
	k, err := bootstrap.LadeKonfiguration(env)
	if err != nil {
		g.t.Fatalf("Konfiguration: %v", err)
	}
	k.Listen, k.AdminListen = "127.0.0.1:0", ""
	return k
}

func v2GemischtAufbau(t *testing.T) *v2Gemischt {
	t.Helper()
	ctx := context.Background()
	v4, v2 := neuerReferenzdienst(t), neuerV2Dienst(t)
	g := &v2Gemischt{t: t, dir: t.TempDir(), ws: map[string]model.Workspace{}, eintrag: map[string]map[string]string{
		"v4": {"id": "v4", "service_root": "/v4", "upstream_url": v4.URL() + "/odata", "odata_version": "4.0"},
		"v2": {"id": "v2", "service_root": "/v2", "upstream_url": v2.URL() + "/odata", "odata_version": "2.0"},
	}}
	rec := hochgefahren(ctx, t, g.konfig("record", []string{"v4", "v2"}))
	sessions, err := rec.Sessions().List(ctx)
	if err != nil || len(sessions) != 2 {
		t.Fatalf("Sessions: %+v, %v", sessions, err)
	}
	c := neuerClient(t, rec.Adresse())
	for _, a := range []anfrage{
		{"/v4/$metadata", acceptXML}, {"/v4/Products", acceptJSON}, {"/v4/Products?$skiptoken=1", acceptJSON}, {"/v4/Products(1)", acceptJSON},
		{"/v2/$metadata", acceptXML}, {"/v2/Products", acceptJSON}, {"/v2/Products(1)", acceptJSON},
	} {
		if r := c.roh("GET", a.pfad, map[string]string{"Accept": a.accept}, ""); r.status != 200 {
			t.Fatalf("Aufnahme %s: %d %s", a.pfad, r.status, r.body)
		}
	}
	hashes := map[string]string{"v4": csdlHash(), "v2": v2MetadatenHash()}
	for _, s := range sessions {
		if _, err := rec.Sessions().Beenden(ctx, s.ID); err != nil {
			t.Fatalf("Beenden: %v", err)
		}
		erg, err := rec.Import().Import(ctx, inbound.ImportAnfrage{
			ImportID: "v2-gemischt-" + s.ServiceID, ServiceID: s.ServiceID, SourceSessionIDs: []string{s.ID}, MetadataHash: hashes[s.ServiceID],
		})
		if err != nil {
			t.Fatalf("Import %s: %v", s.ServiceID, err)
		}
		if g.ws[s.ServiceID], err = rec.Workspaces().Create(ctx, erg.Import.BaselineSnapshotID, ""); err != nil {
			t.Fatalf("Workspace %s: %v", s.ServiceID, err)
		}
	}
	if err := rec.Herunterfahren(ctx); err != nil {
		t.Fatalf("Herunterfahren(record): %v", err)
	}
	v4.srv.Close()
	v2.srv.Close()
	return g
}

// v2SechsArten sind die Anfragen der sechs Antwortarten von B11, ohne den Root.
func v2SechsArten() []struct{ art, pfad string } {
	return []struct{ art, pfad string }{
		{"$metadata", "/$metadata"}, {"Collection", "/Products?$orderby=Id"}, {"Entity", "/Products(1)"},
		{"Anzahl", "/Products/$count"}, {"$filter", "/Products?$filter=Id%20eq%201"}, {"Fehler", "/Products(99)"},
	}
}

// antworten fährt den Modus mock mit den Diensten und ETAG_ENABLED hoch und liefert je Dienst die sechs Antworten.
func (g *v2Gemischt) antworten(dienste []string) map[string]map[string]antwort {
	g.t.Helper()
	ctx := context.Background()
	h := hochgefahren(ctx, g.t, g.konfig("mock", dienste, "ETAG_ENABLED=true"))
	c := neuerClient(g.t, h.Adresse())
	aus := map[string]map[string]antwort{}
	for _, d := range dienste {
		aus[d] = map[string]antwort{}
		for _, a := range v2SechsArten() {
			aus[d][a.art] = c.roh("GET", "/"+d+a.pfad, kopf(g.ws[d]), "")
		}
	}
	if err := h.Herunterfahren(ctx); err != nil {
		g.t.Fatalf("Herunterfahren: %v", err)
	}
	return aus
}

// TestV2NebenV4: neben einem Dienst der anderen Version antwortet jeder wie allein; die Antworten tragen die Kopfzeile ihrer Version,
// der Fehler des V4-Service keine und die gemeinsame Form, der des V2-Service die Form von V2; nur die V4-Entity trägt einen ETag.
func TestV2NebenV4(t *testing.T) {
	g := v2GemischtAufbau(t)
	beide := g.antworten([]string{"v4", "v2"})
	allein := map[string]map[string]antwort{"v4": g.antworten([]string{"v4"})["v4"], "v2": g.antworten([]string{"v2"})["v2"]}
	kennzeichen := map[string][2]string{"v4": {"4.0", ""}, "v2": {"", "2.0"}}
	n := 0
	for d, arten := range allein {
		for _, a := range v2SechsArten() {
			n++
			got, soll := beide[d][a.art], arten[a.art]
			if !v2GleicheAntwort(got, soll) {
				t.Errorf("%s %s: beide %d %v %s, allein %d %v %s", d, a.art, got.status, got.header, got.body, soll.status, soll.header, soll.body)
			}
			k := kennzeichen[d]
			status := 200
			if a.art == "Fehler" {
				k[0], status = "", 404
			}
			if got.status != status || got.header.Get("OData-Version") != k[0] || got.header.Get("DataServiceVersion") != k[1] {
				t.Errorf("%s %s: %d, OData-Version %q, DataServiceVersion %q", d, a.art, got.status, got.header.Get("OData-Version"), got.header.Get("DataServiceVersion"))
			}
		}
	}
	v2Zaehle(t, "Antwortarten × Dienste", n, 6*2)
	v2GemeinsamesObjekt(t, "Fehler des V4-Service neben V2", beide["v4"]["Fehler"], 404, model.CodeE6008)
	v2Fehlerobjekt(t, "Fehler des V2-Service neben V4", beide["v2"]["Fehler"], 404, "ODR-E6008")
	if e := beide["v4"]["Entity"].header.Values("Etag"); !slices.Equal(e, []string{`W/"0"`}) {
		t.Errorf("ETag der V4-Entity: %v", e)
	}
	if e := beide["v2"]["Entity"].header.Values("Etag"); len(e) != 0 {
		t.Errorf("ETag der V2-Entity: %v", e)
	}
}

// TestV2PlusNebenV4 fängt Q13 neben einem Dienst der Version 4.0 (SPEC-175 Nr. 6, 8, SPEC-162 Nr. 2): mit `query_plus` ungesetzt
// liest der V2-Service `$orderby=Name+desc` wie mit `%20`, mit `literal` ist es 400 mit ODR-E6005; der V4-Service daneben antwortet
// in beiden Fällen wie allein, mit `+` als `+` (400 in der gemeinsamen Form). Menge: 2 Einstellungen × 2 Dienste.
func TestV2PlusNebenV4(t *testing.T) {
	g := v2GemischtAufbau(t)
	const query = "/Products?$orderby=Name+desc"
	hole := func(dienste []string) map[string][2]antwort {
		t.Helper()
		ctx := context.Background()
		h := hochgefahren(ctx, t, g.konfig("mock", dienste))
		c := neuerClient(t, h.Adresse())
		aus := map[string][2]antwort{}
		for _, d := range dienste {
			aus[d] = [2]antwort{c.roh("GET", "/"+d+query, kopf(g.ws[d]), ""), c.roh("GET", "/"+d+strings.ReplaceAll(query, "+", "%20"), kopf(g.ws[d]), "")}
		}
		if err := h.Herunterfahren(ctx); err != nil {
			t.Fatalf("Herunterfahren: %v", err)
		}
		return aus
	}
	v4Allein := hole([]string{"v4"})["v4"][0]
	v2GemeinsamesObjekt(t, "V4 allein mit +", v4Allein, 400, model.CodeE6005)
	zellen := 0
	for _, plus := range []string{"", "literal"} {
		if plus == "" {
			delete(g.eintrag["v2"], "query_plus")
		} else {
			g.eintrag["v2"]["query_plus"] = plus
		}
		beide := hole([]string{"v4", "v2"})
		zellen += 2
		if !v2GleicheAntwort(beide["v4"][0], v4Allein) {
			t.Errorf("query_plus %q: V4 neben V2 %d %s, allein %d %s", plus, beide["v4"][0].status, beide["v4"][0].body, v4Allein.status, v4Allein.body)
		}
		mitPlus, mitEscape := beide["v2"][0], beide["v2"][1]
		switch {
		case mitEscape.status != 200:
			t.Errorf("query_plus %q: V2 mit %%20 %d %s", plus, mitEscape.status, mitEscape.body)
		case plus == "literal":
			v2Fehlerobjekt(t, "V2 mit literal", mitPlus, 400, "ODR-E6005")
		case !v2GleicheAntwort(mitPlus, mitEscape):
			t.Errorf("V2 ohne Einstellung: mit + %d %s, mit %%20 %d %s", mitPlus.status, mitPlus.body, mitEscape.status, mitEscape.body)
		}
	}
	v2Zaehle(t, "Einstellungen × Dienste", zellen, 4)
}

// v2Hole sendet einen GET ohne den Testlauf zu beenden; es dient den gleichzeitigen Anfragen.
func v2Hole(c *client, pfad string, header map[string]string) (antwort, error) {
	req, err := http.NewRequest(http.MethodGet, c.basis+pfad, nil)
	if err != nil {
		return antwort{}, err
	}
	for k, v := range header {
		req.Header.Set(k, v)
	}
	resp, err := c.c.Do(req)
	if err != nil {
		return antwort{}, err
	}
	defer func() { _ = resp.Body.Close() }()
	b, err := io.ReadAll(resp.Body)
	return antwort{status: resp.StatusCode, header: resp.Header, body: b}, err
}

// einzelantworten fährt einen eigenen Prozess mit beiden Diensten hoch, fragt jede Art nacheinander und fährt ihn herunter.
func (g *v2Gemischt) einzelantworten(dienste, arten []string) map[string]antwort {
	g.t.Helper()
	ctx := context.Background()
	h := hochgefahren(ctx, g.t, g.konfig("mock", dienste))
	c := neuerClient(g.t, h.Adresse())
	aus := map[string]antwort{}
	for _, d := range dienste {
		for _, p := range arten {
			a := c.roh("GET", "/"+d+p, kopf(g.ws[d]), "")
			soll := 200
			if strings.HasSuffix(p, "atom") {
				soll = 501
			}
			if a.status != soll {
				g.t.Fatalf("Einzelantwort /%s%s: %d %s", d, p, a.status, a.body)
			}
			aus["/"+d+p] = a
		}
	}
	if err := h.Herunterfahren(ctx); err != nil {
		g.t.Fatalf("Herunterfahren: %v", err)
	}
	return aus
}

// TestV2Gleichzeitig: 16 Goroutinen, je 8 je Dienst, fragen nach gemeinsamem Start an einem frischen Prozess fünf
// Antwortarten in 10 Runden; jede Antwort gleicht der Einzelantwort.
func TestV2Gleichzeitig(t *testing.T) {
	const goroutinen, runden = 16, 10
	g := v2GemischtAufbau(t)
	dienste := []string{"v4", "v2"}
	arten := []string{"/$metadata", "/Products", "/Products(1)", "/Products/$count", "/Products?$format=atom"}
	einzeln := g.einzelantworten(dienste, arten)
	v2Zaehle(t, "Antwortarten × Dienste", len(einzeln), 5*2)
	h := hochgefahren(context.Background(), t, g.konfig("mock", dienste))
	c := neuerClient(t, h.Adresse())
	start := make(chan struct{})
	var wg sync.WaitGroup
	var verglichen atomic.Int64
	for i := range goroutinen {
		d := dienste[i%2]
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for range runden {
				for _, p := range arten {
					got, err := v2Hole(c, "/"+d+p, kopf(g.ws[d]))
					soll := einzeln["/"+d+p]
					verglichen.Add(1)
					if err != nil || !v2GleicheAntwort(got, soll) {
						t.Errorf("/%s%s: %d %s %v, einzeln %d %s", d, p, got.status, got.body, err, soll.status, soll.body)
						return
					}
				}
			}
		}()
	}
	close(start)
	wg.Wait()
	if !t.Failed() {
		v2Zaehle(t, "verglichene Antworten", int(verglichen.Load()), goroutinen*5*runden)
	}
}
