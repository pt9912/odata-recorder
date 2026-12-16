package e2e_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const v2FilterMetadaten = `<?xml version="1.0" encoding="utf-8"?>
<edmx:Edmx Version="1.0" xmlns:edmx="http://schemas.microsoft.com/ado/2007/06/edmx">
  <edmx:DataServices m:DataServiceVersion="2.0" xmlns:m="http://schemas.microsoft.com/ado/2007/08/dataservices/metadata">
    <Schema Namespace="Ref" xmlns="http://schemas.microsoft.com/ado/2008/09/edm">
      <EntityType Name="Product">
        <Key><PropertyRef Name="Id"/></Key>
        <Property Name="Id" Type="Edm.Int32" Nullable="false"/>
        <Property Name="Name" Type="Edm.String"/>
        <Property Name="Status" Type="Edm.String"/>
        <Property Name="Typ" Type="Edm.String"/>
      </EntityType>
      <EntityContainer Name="Container">
        <EntitySet Name="Products" EntityType="Ref.Product"/>
      </EntityContainer>
    </Schema>
  </edmx:DataServices>
</edmx:Edmx>`

const v2FilterEntitaeten = `{"d":{"results":[
{"__metadata":{"uri":"http://%[1]s/odata/Products(1)","type":"Ref.Product"},"Id":1,"Name":"Anvil","Status":"a","Typ":"x"},
{"__metadata":{"uri":"http://%[1]s/odata/Products(2)","type":"Ref.Product"},"Id":2,"Name":"Bolt","Status":"b","Typ":"x"},
{"__metadata":{"uri":"http://%[1]s/odata/Products(3)","type":"Ref.Product"},"Id":3,"Name":"Cap","Status":"a","Typ":"y"},
{"__metadata":{"uri":"http://%[1]s/odata/Products(4)","type":"Ref.Product"},"Id":4,"Name":"Dog","Status":"c","Typ":"x"},
{"__metadata":{"uri":"http://%[1]s/odata/Products(5)","type":"Ref.Product"},"Id":5,"Name":"End","Status":"c","Typ":"y"}
]}}`

// v2FilterAmBinary nimmt einen V2-Dienst auf und prüft die Treffer nach dem Import am gestarteten V2-Mock.
func v2FilterAmBinary(t *testing.T) {
	ref := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/odata/$metadata":
			w.Header().Set("Content-Type", "application/xml")
			_, _ = io.WriteString(w, v2FilterMetadaten)
		case collPfad:
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w, v2FilterEntitaeten, r.Host)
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
	importAnfrage := fmt.Sprintf(`{"import_id":"e2e-v2-filter","service_id":"ref","source_session_ids":[%q]}`, session)
	baseline := rec.feld(rec.rufe(201, "POST", "/__admin/imports", importAnfrage), "baseline_snapshot_id")
	workspaceAnfrage := fmt.Sprintf(`{"baseline_snapshot_id":%q}`, baseline)
	ws := rec.feld(rec.rufe(201, "POST", "/__admin/workspaces", workspaceAnfrage), "id")
	rec.beende()
	ref.Close()

	mock := starte(t, konfig{modus: "mock", dir: dir, extra: version})
	mock.bereit()
	frage := func(rawFilter string) antwort {
		return holen(t, mock.adresse, anfrage{pfad: collPfad + "?$filter=" + rawFilter, header: map[string][]string{wsKopf: {ws}}})
	}
	pruefe := func(name string, r antwort, ids ...int) {
		t.Helper()
		var doc struct {
			D struct{ Results []struct{ ID int } }
		}
		if r.status != http.StatusOK || r.header.Get("DataServiceVersion") != "2.0" {
			t.Fatalf("%s: %d %s, erwartet HTTP 200 und OData V2", name, r.status, r.body)
		}
		if err := json.Unmarshal(r.body, &doc); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		var got []int
		for _, entity := range doc.D.Results {
			got = append(got, entity.ID)
		}
		if !slices.Equal(got, ids) {
			t.Errorf("%s: IDs %v, erwartet %v", name, got, ids)
		}
	}
	werte := make([]string, 1000)
	for i := range werte {
		werte[i] = "'v" + strconv.Itoa(i) + "'"
	}
	werte[len(werte)-1] = "'Bolt'"
	pruefe("Collection", holen(t, mock.adresse, anfrage{pfad: collPfad, header: map[string][]string{wsKopf: {ws}}}), 1, 2, 3, 4, 5)
	for _, form := range []string{"(%s)", "%s"} {
		pruefe("Happy Path i", frage(url.PathEscape("Status in "+fmt.Sprintf(form, "'a','b'")+" and Typ eq 'x'")), 1, 2)
		pruefe("in", frage(url.PathEscape("Name in "+fmt.Sprintf(form, "'Anvil','Bolt'"))), 1, 2)
		pruefe("in und eq", frage(url.PathEscape("Name in "+fmt.Sprintf(form, "'Anvil','Bolt'")+" and Id eq 2")), 2)
		pruefe("1000 Werte", frage("Name%20in%20"+fmt.Sprintf(form, strings.Join(werte, ","))), 2)
		zuViele := strings.Join(werte, ",") + ",'Anvil'"
		pruefeFehler(t, "1001 Werte", frage("Name%20in%20"+fmt.Sprintf(form, zuViele)), http.StatusBadRequest, "ODR-E6005")
	}
	if code := mock.beende(); code != 0 {
		t.Errorf("SIGTERM: Exit %d\nstderr: %s", code, mock.fehl)
	}
}
