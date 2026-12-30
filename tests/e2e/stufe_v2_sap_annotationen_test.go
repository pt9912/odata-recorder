package e2e_test

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func v2SAPAmBinary(t *testing.T) {
	roh := strings.Replace(v2ZeitMetadaten, "<Schema ", `<Schema xmlns:sap="http://www.sap.com/Protocols/SAPData" `, 1)
	roh = strings.Replace(roh, `Name="Id" Type="Edm.Int32"`, `Name="Id" Type="Edm.Int32" sap:updatable = 'fals&#x65;'`, 1)
	roh = strings.Replace(roh, `Name="Zeit" Type="Edm.DateTimeOffset"/>`, `Name="Zeit" Type="Edm.DateTimeOffset" sap:required="true"/>`, 1)
	const inhalt = `{"d":{"results":[{"Id":1,"Zeit":"/Date(1+0000)/","Alt":"/Date(2)/"}]}}`
	ref := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/odata/$metadata":
			w.Header().Set("Content-Type", "application/xml")
			_, _ = io.WriteString(w, roh)
		case collPfad:
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, inhalt)
		default:
			http.NotFound(w, r)
		}
	}))
	defer ref.Close()
	dir := t.TempDir()
	extra := []string{"SERVICE_ODATA_VERSION=2.0"}
	rec := adminStart(t, konfig{modus: "record", dir: dir, upstream: ref.URL, extra: extra})
	erfasst := holen(t, rec.p.adresse, anfrage{pfad: collPfad})
	if erfasst.status != 200 || string(erfasst.body) != inhalt {
		t.Fatalf("Aufnahme: %d %s", erfasst.status, erfasst.body)
	}
	session := rec.session()
	rec.rufe(200, "POST", "/__admin/sessions/"+session+"/close", "")
	importAnfrage := fmt.Sprintf(`{"import_id":"v2-sap","service_id":"ref","source_session_ids":[%q]}`, session)
	basis := rec.feld(rec.rufe(201, "POST", "/__admin/imports", importAnfrage), "baseline_snapshot_id")
	ws := rec.feld(rec.rufe(201, "POST", "/__admin/workspaces", fmt.Sprintf(`{"baseline_snapshot_id":%q}`, basis)), "id")
	rec.beende()
	mock := starte(t, konfig{modus: "mock", dir: dir, extra: extra})
	mock.bereit()
	for _, methode := range []string{"GET", "HEAD"} {
		sapFrageAmBinary(t, mock, methode, ws, roh)
	}
	if code := mock.beende(); code != 0 {
		t.Errorf("Mock SIGTERM: Exit %d, stderr %s", code, mock.fehl)
	}
}

func sapFrageAmBinary(t *testing.T, p *prozess, methode, ws, roh string) {
	t.Helper()
	for _, f := range []struct {
		pfad, typ, soll string
	}{
		{"/odata/$metadata", "application/atom+xml", roh},
		{"/odata/Ref.Product,Product/$metadata", "application/atom+xml", ""},
		{"/odata/Entity('Product')?$format=json", "application/json;charset=utf-8", `{"d":{"businessKeys":["Id"]}}`},
	} {
		a := holen(t, p.adresse, anfrage{methode: methode, pfad: f.pfad, header: map[string][]string{wsKopf: {ws}}})
		if a.status != 200 || a.header.Get("Content-Type") != f.typ || a.header.Get("DataServiceVersion") != "2.0" {
			t.Fatalf("%s %s: %d, %v, %s", methode, f.pfad, a.status, a.header, a.body)
		}
		switch {
		case methode == "HEAD":
			if len(a.body) != 0 {
				t.Errorf("HEAD %s: %q", f.pfad, a.body)
			}
		case f.soll != "":
			if string(a.body) != f.soll {
				t.Errorf("%s: %q statt %q", f.pfad, a.body, f.soll)
			}
		default:
			for _, merkmal := range []string{`sap:updatable = 'fals&#x65;'`, `sap:required="true"`, `Name="Product"`, `Name="Products"`} {
				if !bytes.Contains(a.body, []byte(merkmal)) {
					t.Errorf("Teilmenge ohne %s: %s", merkmal, a.body)
				}
			}
			if bytes.Contains(a.body, []byte("ZeitSchluessel")) {
				t.Errorf("Fremde Typen in Auswahl: %s", a.body)
			}
		}
	}
}
