package e2e_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
)

const v2ZeitMetadaten = `<?xml version="1.0" encoding="utf-8"?>
<edmx:Edmx Version="1.0" xmlns:edmx="http://schemas.microsoft.com/ado/2007/06/edmx">
  <edmx:DataServices m:DataServiceVersion="2.0" xmlns:m="http://schemas.microsoft.com/ado/2007/08/dataservices/metadata">
    <Schema Namespace="Ref" xmlns="http://schemas.microsoft.com/ado/2008/09/edm">
      <EntityType Name="Product">
        <Key><PropertyRef Name="Id"/></Key>
        <Property Name="Id" Type="Edm.Int32" Nullable="false"/>
        <Property Name="Zeit" Type="Edm.DateTimeOffset"/>
        <Property Name="Alt" Type="Edm.DateTime"/>
      </EntityType>
      <EntityType Name="ZeitSchluessel">
        <Key><PropertyRef Name="Zeit"/></Key>
        <Property Name="Zeit" Type="Edm.DateTimeOffset" Nullable="false"/>
      </EntityType>
      <EntityType Name="AltSchluessel">
        <Key><PropertyRef Name="Alt"/></Key>
        <Property Name="Alt" Type="Edm.DateTime" Nullable="false"/>
      </EntityType>
      <EntityContainer Name="Container">
        <EntitySet Name="Products" EntityType="Ref.Product"/>
        <EntitySet Name="Zeiten" EntityType="Ref.ZeitSchluessel"/>
        <EntitySet Name="AlteZeiten" EntityType="Ref.AltSchluessel"/>
      </EntityContainer>
    </Schema>
  </edmx:DataServices>
</edmx:Edmx>`

func v2ZeitAntwortAmBinary(t *testing.T, was string, a antwort, aus any) {
	t.Helper()
	if a.status != http.StatusOK || a.header.Get("DataServiceVersion") != "2.0" {
		t.Fatalf("%s: %d %s, erwartet HTTP 200 und OData V2", was, a.status, a.body)
	}
	if err := json.Unmarshal(a.body, aus); err != nil {
		t.Fatalf("%s: %v", was, err)
	}
}

func v2ZeitMockAmBinary(t *testing.T, p *prozess, ws, format string, zeitwerte []string) {
	t.Helper()
	frage := func(pfad string) antwort {
		return holen(t, p.adresse, anfrage{pfad: pfad, header: map[string][]string{wsKopf: {ws}}})
	}
	for _, f := range []struct {
		query string
		ids   []int
	}{
		{"", []int{1, 2, 3, 4}},
		{"?$filter=Zeit%20eq%201970-01-01T05:30:00.001%2B05:30", []int{1, 2}},
		{"?$orderby=Zeit", []int{4, 3, 1, 2}},
		{"?$filter=Alt%20eq%20datetime'1970-01-01T00:00:00.001'", []int{2}},
		{"?$orderby=Alt", []int{4, 3, 2, 1}},
	} {
		var d struct {
			D struct {
				Results []struct {
					ID        int
					Zeit, Alt string
				}
			}
		}
		v2ZeitAntwortAmBinary(t, format+f.query, frage(collPfad+f.query), &d)
		var ids []int
		altwerte := []string{"/Date(2)/", "/Date(1)/", "/Date(0)/", "/Date(-1)/"}
		for _, e := range d.D.Results {
			ids = append(ids, e.ID)
			if e.ID < 1 || e.ID > len(zeitwerte) || e.Zeit != zeitwerte[e.ID-1] || e.Alt != altwerte[e.ID-1] {
				t.Errorf("Format %q, Abfrage %s: abweichende Entity %+v", format, f.query, e)
			}
		}
		if !slices.Equal(ids, f.ids) {
			t.Errorf("Format %q, Abfrage %s: IDs %v, erwartet %v", format, f.query, ids, f.ids)
		}
	}
	for _, f := range []struct {
		pfad, typ, property, wert string
	}{
		{"/odata/Zeiten(1970-01-01T00:00:00.001Z)", "datetimeoffset", "Zeit", zeitwerte[0]},
		{"/odata/Zeiten(datetimeoffset'1969-12-31T21:00:00.001-03:00')", "datetimeoffset", "Zeit", zeitwerte[0]},
		{"/odata/AlteZeiten(datetime'1970-01-01T00:00:00.001')", "datetime", "Alt", "/Date(1)/"},
	} {
		var d struct{ D map[string]json.RawMessage }
		v2ZeitAntwortAmBinary(t, f.pfad, frage(f.pfad), &d)
		var meta struct{ URI string }
		var wert string
		if err := json.Unmarshal(d.D["__metadata"], &meta); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(d.D[f.property], &wert); err != nil || wert != f.wert {
			t.Errorf("%s: Wert %q, Fehler %v, erwartet %q", f.pfad, wert, err, f.wert)
		}
		u, err := url.Parse(meta.URI)
		if err != nil || !strings.Contains(u.Path, "("+f.typ+"'") {
			t.Fatalf("%s: Adresse %q, Fehler %v", f.pfad, meta.URI, err)
		}
		v2ZeitAntwortAmBinary(t, meta.URI, frage(u.RequestURI()), &d)
	}
	pruefeFehler(t, "ungültige Zeitzone", frage(collPfad+"?$filter=Zeit%20eq%201970-01-01T00:00:00%2B24:00"), 400, "ODR-E6005")
}

// v2DateTimeOffsetAmBinary führt Zeitwerte über Record, Import, Replay und beide Schreibformen am Mock.
func v2DateTimeOffsetAmBinary(t *testing.T) {
	aufnahmen := map[string]string{
		collPfad: `{"d":{"results":[
			{"Id":1,"Zeit":"1970-01-01T05:30:00.001+05:30","Alt":"/Date(2)/"},
			{"Id":2,"Zeit":"1969-12-31T21:00:00.001-03:00","Alt":"/Date(1)/"},
			{"Id":3,"Zeit":"1970-01-01T00:00:00.0001Z","Alt":"/Date(0)/"},
			{"Id":4,"Zeit":"/Date(-1+0000)/","Alt":"/Date(-1)/"}
		]}}`,
		"/odata/Zeiten":     `{"d":{"results":[{"Zeit":"1970-01-01T05:30:00.001+05:30"}]}}`,
		"/odata/AlteZeiten": `{"d":{"results":[{"Alt":"/Date(1)/"}]}}`,
	}
	ref := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/odata/$metadata" {
			w.Header().Set("Content-Type", "application/xml")
			_, _ = io.WriteString(w, v2ZeitMetadaten)
		} else if body, ok := aufnahmen[r.URL.Path]; ok {
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, body)
		} else {
			http.NotFound(w, r)
		}
	}))
	defer ref.Close()
	for _, f := range []struct {
		format    string
		zeitwerte []string
	}{
		{"sap", []string{"/Date(1+0530)/", "/Date(1-0300)/", "1970-01-01T00:00:00.0001+00:00", "/Date(-1+0000)/"}},
		{"iso8601", []string{"1970-01-01T05:30:00.001+05:30", "1969-12-31T21:00:00.001-03:00", "1970-01-01T00:00:00.0001+00:00", "1969-12-31T23:59:59.999+00:00"}},
	} {
		t.Run(f.format, func(t *testing.T) {
			dir := t.TempDir()
			extra := []string{"SERVICE_ODATA_VERSION=2.0", "SERVICE_DATETIME_FORMAT=" + f.format}
			rec := adminStart(t, konfig{modus: "record", dir: dir, upstream: ref.URL, extra: extra})
			pfade := []string{collPfad, "/odata/Zeiten", "/odata/AlteZeiten"}
			for _, pfad := range pfade {
				a := holen(t, rec.p.adresse, anfrage{pfad: pfad})
				if a.status != http.StatusOK || !bytes.Equal(a.body, []byte(aufnahmen[pfad])) {
					t.Fatalf("Aufnahme %s: %d %s", pfad, a.status, a.body)
				}
			}
			session := rec.session()
			rec.rufe(200, "POST", "/__admin/sessions/"+session+"/close", "")
			importAnfrage := fmt.Sprintf(`{"import_id":"v2-zeit","service_id":"ref","source_session_ids":[%q]}`, session)
			baseline := rec.feld(rec.rufe(201, "POST", "/__admin/imports", importAnfrage), "baseline_snapshot_id")
			workspaceAnfrage := fmt.Sprintf(`{"baseline_snapshot_id":%q}`, baseline)
			ws := rec.feld(rec.rufe(201, "POST", "/__admin/workspaces", workspaceAnfrage), "id")
			rec.beende()

			replay := starte(t, konfig{modus: "replay", dir: dir, extra: extra})
			replay.bereit()
			lauf := lauf{t: t, workspace: ws, session: session}
			for _, pfad := range pfade {
				a := lauf.replay(replay, anfrage{pfad: pfad}, "zeit")
				if a.status != http.StatusOK || !bytes.Equal(a.body, []byte(aufnahmen[pfad])) {
					t.Errorf("Replay %s: %d %s", pfad, a.status, a.body)
				}
			}
			if code := replay.beende(); code != 0 {
				t.Fatalf("Replay SIGTERM: Exit %d\nstderr: %s", code, replay.fehl)
			}

			if f.format == "sap" {
				extra = extra[:1]
			}
			mock := starte(t, konfig{modus: "mock", dir: dir, extra: extra})
			mock.bereit()
			v2ZeitMockAmBinary(t, mock, ws, f.format, f.zeitwerte)
			if code := mock.beende(); code != 0 {
				t.Errorf("Mock SIGTERM: Exit %d\nstderr: %s", code, mock.fehl)
			}
		})
	}
}
