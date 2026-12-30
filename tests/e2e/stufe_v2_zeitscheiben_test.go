package e2e_test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

const scheibenDaten = `{"d":{"results":[
	{"Id":1,"startDate":null,"endDate":"/Date(-1)/"},
	{"Id":2,"startDate":"/Date(0)/","endDate":"/Date(86399999)/"},
	{"Id":3,"startDate":"/Date(0)/","endDate":"/Date(86399999)/"},
	{"Id":4,"startDate":"/Date(86400000)/","endDate":null},
	{"Id":5,"startDate":"/Date(253370764800000)/","endDate":null}
]}}`

func v2ZeitscheibenAmBinary(t *testing.T) {
	meta := strings.Replace(v2ZeitMetadaten, `Name="Zeit" Type="Edm.DateTimeOffset"/>`, `Name="startDate" Type="Edm.DateTime"/>`, 1)
	meta = strings.Replace(meta, `Name="Alt" Type="Edm.DateTime"/>`, `Name="endDate" Type="Edm.DateTime"/>`, 1)
	ref := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/odata/$metadata":
			w.Header().Set("Content-Type", "application/xml")
			_, _ = io.WriteString(w, meta)
		case collPfad:
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, scheibenDaten)
		default:
			http.NotFound(w, r)
		}
	}))
	defer ref.Close()
	dir := t.TempDir()
	version := []string{"SERVICE_ODATA_VERSION=2.0"}
	rec := adminStart(t, konfig{modus: "record", dir: dir, upstream: ref.URL, extra: version})
	if r := holen(t, rec.p.adresse, anfrage{pfad: collPfad, header: map[string][]string{"Accept": {"application/json"}}}); r.status != http.StatusOK {
		t.Fatalf("Aufnahme: %d %s", r.status, r.body)
	}
	session := rec.session()
	rec.rufe(200, "POST", "/__admin/sessions/"+session+"/close", "")
	importAnfrage := fmt.Sprintf(`{"import_id":"v2-fenster","service_id":"ref","source_session_ids":[%q]}`, session)
	basis := rec.feld(rec.rufe(201, "POST", "/__admin/imports", importAnfrage), "baseline_snapshot_id")
	ws := rec.feld(rec.rufe(201, "POST", "/__admin/workspaces", fmt.Sprintf(`{"baseline_snapshot_id":%q}`, basis)), "id")
	rec.beende()
	ref.Close()
	mock := starte(t, konfig{modus: "mock", dir: dir, extra: version})
	mock.bereit()
	frage := func(pfad string) antwort {
		return holen(t, mock.adresse, anfrage{pfad: pfad, header: map[string][]string{wsKopf: {ws}}})
	}
	for _, fall := range []struct {
		query string
		ids   []int
	}{
		{"", []int{4}},
		{"?asOfDate=1969-12-31", []int{1}},
		{"?fromDate=1970-01-01&$orderby=startDate,Id%20desc", []int{3, 2}},
		{"?fromDate=1970-01-01&toDate=1970-01-02", []int{2, 3, 4}},
		{"?toDate=9999-12-31", []int{1, 2, 3, 4, 5}},
		{"?toDate=1970-01-01&$filter=Id%20gt%201&$top=1", []int{2}},
	} {
		var d struct {
			D struct{ Results []struct{ ID int } }
		}
		v2ZeitAntwortAmBinary(t, fall.query, frage(collPfad+fall.query), &d)
		var ids []int
		for _, e := range d.D.Results {
			ids = append(ids, e.ID)
		}
		if !slices.Equal(ids, fall.ids) {
			t.Errorf("%s: IDs %v, erwartet %v", fall.query, ids, fall.ids)
		}
	}
	r := frage(collPfad + "/$count?toDate=1970-01-01&$filter=Id%20gt%201")
	if r.status != http.StatusOK || string(r.body) != "2" {
		t.Errorf("Anzahl %d %s", r.status, r.body)
	}
	for _, q := range []string{"asOfDate=2025-02-29", "toDate=1970-01-01&fromDate=1970-01-02"} {
		pruefeFehler(t, q, frage(collPfad+"?"+q), 400, "ODR-E6005")
	}
	pruefeFehler(t, "Einzelzugriff", frage(collPfad+"(1)?asOfDate=1970-01-01"), 501, "ODR-E6006")
	if code := mock.beende(); code != 0 {
		t.Errorf("Mock SIGTERM: Exit %d, stderr: %s", code, mock.fehl)
	}
}
