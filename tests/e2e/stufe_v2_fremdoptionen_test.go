package e2e_test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/tests/e2e/fixture"
)

func fremdeOptionenV2() []string {
	return []string{"recordStatus=active", "versionId=7", "filterParentDate=true", "fromdate=1970-01-01", "eigene="}
}

func fremdReferenz() *httptest.Server {
	meta := strings.Replace(v2ZeitMetadaten, `Name="Zeit" Type="Edm.DateTimeOffset"/>`, `Name="startDate" Type="Edm.DateTime"/>`, 1)
	meta = strings.Replace(meta, `Name="Alt" Type="Edm.DateTime"/>`, `Name="endDate" Type="Edm.DateTime"/>`, 1)
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Query", r.URL.RawQuery)
		switch r.URL.Path {
		case "/vier/$metadata":
			w.Header().Set("Content-Type", "application/xml")
			_, _ = io.WriteString(w, fixture.CSDL)
		case "/vier/Products":
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("OData-Version", "4.0")
			_, _ = fmt.Fprintf(w, `{"@odata.context":"http://%s/vier/$metadata#Products","value":[{"Id":1,"Name":"A"}]}`, r.Host)
		case "/eins/$metadata", "/zwei/$metadata":
			w.Header().Set("Content-Type", "application/xml")
			_, _ = io.WriteString(w, meta)
		case "/eins/Products", "/zwei/Products":
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, scheibenDaten)
		default:
			http.NotFound(w, r)
		}
	}))
}

func v2FremdoptionenAmBinary(t *testing.T) {
	ref := fremdReferenz()
	defer ref.Close()
	dir := t.TempDir()
	dienste := []pagingDienst{{ID: "eins", Root: "/eins", Version: "2.0"}, {ID: "vier", Root: "/vier", Version: "4.0"}, {ID: "zwei", Root: "/zwei", Version: "2.0", QueryPlus: "literal"}}
	for i := range dienste {
		dienste[i].Upstream = ref.URL + dienste[i].Root
	}
	rec := pagingStart(t, dir, "record", dienste)
	sessions := pagingSession(t, rec)
	workspaces := map[string]string{}
	aufnahmen := map[string]antwort{}
	for _, d := range dienste {
		wege := []string{"/$metadata", "/Products"}
		for _, q := range fremdeOptionenV2() {
			wege = append(wege, "/Products?"+q)
		}
		for _, weg := range wege {
			pfad := d.Root + weg
			r := holen(t, rec.p.adresse, anfrage{pfad: pfad})
			_, query, _ := strings.Cut(weg, "?")
			if r.status != 200 || r.header.Get("X-Query") != query {
				t.Fatalf("Record %s: %d %v", pfad, r.status, r.header)
			}
			aufnahmen[pfad] = r
		}
		s := sessions[d.ID]
		rec.rufe(200, "POST", "/__admin/sessions/"+s+"/close", "")
		auftrag := fmt.Sprintf(`{"import_id":%q,"service_id":%q,"source_session_ids":[%q]}`, "fremd-"+d.ID, d.ID, s)
		bericht := rec.rufe(201, "POST", "/__admin/imports", auftrag)
		soll := fmt.Sprintf(`"exchanges":{"read":%d,"skipped":[],"total":%d}`, len(wege), len(wege))
		if !strings.Contains(string(bericht.body), soll) {
			t.Errorf("Import %s: %s, erwartet %s", d.ID, bericht.body, soll)
		}
		basis := rec.feld(bericht, "baseline_snapshot_id")
		workspaces[d.ID] = rec.feld(rec.rufe(201, "POST", "/__admin/workspaces", fmt.Sprintf(`{"baseline_snapshot_id":%q}`, basis)), "id")
	}
	rec.beende()
	ref.Close()
	for i := range dienste {
		dienste[i].Upstream = ""
	}
	replay := pagingStart(t, dir, "replay", dienste)
	for _, d := range dienste {
		for _, q := range fremdeOptionenV2() {
			pfad := d.Root + "/Products?" + q
			h := map[string][]string{wsKopf: {workspaces[d.ID]}, "X-Recorder-Recording-Session": {sessions[d.ID]}, "X-Recorder-Replay-Session": {"fremd-" + d.ID}}
			pruefeFehler(t, pfad, holen(t, replay.p.adresse, anfrage{pfad: pfad + "X", header: h}), 404, "ODR-E5001")
			pruefeGleich(t, pfad, aufnahmen[pfad], holen(t, replay.p.adresse, anfrage{pfad: pfad, header: h}))
		}
	}
	replay.beende()
	m := pagingStart(t, dir, "mock", dienste)
	defer m.beende()
	for _, d := range dienste {
		ws := workspaces[d.ID]
		basis := "http://" + m.p.adresse + d.Root + "/Products"
		if d.Version == "4.0" {
			ohne := pagingVoll(t, basis, ws)
			if ohne.status != 200 {
				t.Fatalf("V4: %d %s", ohne.status, ohne.body)
			}
			for _, q := range fremdeOptionenV2() {
				pruefeGleich(t, q, ohne, pagingVoll(t, basis+"?"+q, ws))
			}
			continue
		}
		v2FremdRang(t, m.p.adresse, d.Root, ws)
		for _, fall := range []struct {
			query   string
			groesse int
			ids     []int
		}{
			{"asOfDate=1969-12-31", 1000, []int{1}},
			{"fromDate=1970-01-01&toDate=1970-01-02&paging=cursor&customPageSize=1", 1, []int{2, 3, 4}},
			{"toDate=1970-01-01&sap-client=100&@x=7&sap-client=200&@x=8", 1000, []int{1, 2, 3}},
		} {
			link := basis + "?" + fall.query
			pagingKette(t, link, ws, link, fall.groesse, fall.ids, nil, false)
		}
	}
}

func v2FremdRang(t *testing.T, adresse, root, ws string) {
	t.Helper()
	for _, weg := range []string{"/Products", "/Products(1)", "/Products/$count", "/$metadata"} {
		for _, methode := range []string{"GET", "HEAD", "POST"} {
			pruefe := func(query, workspace string, status int, code string) {
				t.Helper()
				pfad := root + weg + "?" + query
				r := holen(t, adresse, anfrage{methode: methode, pfad: pfad, header: map[string][]string{wsKopf: {workspace}}})
				if methode == "HEAD" {
					if r.status != status || len(r.body) != 0 {
						t.Errorf("HEAD %s: %d %s", pfad, r.status, r.body)
					}
					return
				}
				pagingFehlerV2(t, methode+" "+pfad, r, status, code)
			}
			for _, q := range fremdeOptionenV2() {
				pruefe(q, ws, 501, "ODR-E6006")
			}
			for _, q := range []string{"recordStatus=x&paging=falsch", "asOfDate=falsch&versionId=1"} {
				pruefe(q, "unbekannt", 400, "ODR-E6005")
			}
		}
	}
}
