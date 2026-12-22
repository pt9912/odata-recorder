package e2e_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func cursorPagingMetadaten() string {
	s := strings.Replace(v2FilterMetadaten, `<EntityContainer Name="Container">`, `<EntityType Name="CursorKey"><Key><PropertyRef Name="K"/></Key><Property Name="K" Type="Edm.String" Nullable="false"/><Property Name="Name" Type="Edm.String"/></EntityType><EntityContainer Name="Container">`, 1)
	return strings.Replace(s, `<EntitySet Name="Products" EntityType="Ref.Product"/>`, `<EntitySet Name="Products" EntityType="Ref.Product"/><EntitySet Name="CursorKeys" EntityType="Ref.CursorKey"/>`, 1)
}

func v2CursorAmBinary(t *testing.T, adresse, klein, ws, def, wsDef string, ids []int) {
	t.Helper()
	count := "4"
	q := klein + "?paging=cursor&customPageSize=1&$filter=Id%20gt%201&$select=Id,Name&$inlinecount=allpages&sap-client=a%23b&&"
	pagingKette(t, q, ws, q, 1, []int{2, 3, 4, 5}, &count, true)
	q = klein + "?paging=cursor&$filter=Id%20gt%209"
	pagingKette(t, q, ws, q, 2, nil, nil, false)
	q = def + "?paging=cursor"
	pagingKette(t, q, wsDef, q, 1000, ids, nil, false)
	q = klein + "?paging=cursor&customPageSize=1&$select=Name"
	for _, name := range []string{"Anvil", "Bolt", "Cap", "Dog", "End"} {
		r := pagingVoll(t, q, ws)
		s := pagingLeseSeiteModus(t, r, "cursor")
		if len(s.D.Results) != 1 || s.D.Results[0].ID != 0 || s.D.Results[0].Name != name {
			t.Fatalf("Cursor ohne Key-Projektion: %s, erwartet %s", r.body, name)
		}
		if s.D.Next == nil {
			if name != "End" {
				t.Fatal("Folgelink fehlt")
			}
			break
		}
		if name == "End" {
			t.Fatal("Letzte Cursor-Seite mit Link")
		}
		q = *s.D.Next
	}
	for _, form := range []string{"$orderby=Id", "$top=1", "$skip=1"} {
		for _, roh := range []string{"paging=cursor&" + form, form + "&paging=cursor"} {
			pagingFehlerV2(t, "Cursor-Kompatibilität", pagingVoll(t, klein+"?"+roh, ws), 501, "ODR-E6006")
		}
	}
	pagingFehlerV2(t, "Cursor-Token über Eingabebudget", pagingVoll(t, klein+"?paging=cursor&$skiptoken="+strings.Repeat("A", 16385), ws), 400, "ODR-E6005")
	for _, methode := range []string{"GET", "HEAD"} {
		for _, fall := range []struct {
			q      string
			status int
			modus  string
		}{{"/klein/Products?paging=cursor&customPageSize=1", 200, "cursor"}, {"/klein/CursorKeys?paging=cursor&customPageSize=1", 501, ""}, {"/klein/CursorKeys?paging=cursor&customPageSize=2", 200, "cursor"}, {"/klein/Products?paging=snapshot&$skiptoken=A", 400, ""}} {
			r := holen(t, adresse, anfrage{methode: methode, pfad: fall.q, header: map[string][]string{wsKopf: {ws}}})
			if r.status != fall.status || methode == "HEAD" && len(r.body) != 0 || fall.modus == "" && len(r.header.Values("X-SF-Paging")) != 0 || fall.modus != "" && !slices.Equal(r.header.Values("X-SF-Paging"), []string{fall.modus}) {
				t.Errorf("Cursor %s %s: %d %v", methode, fall.q, r.status, r.header)
			}
			if methode == "GET" && fall.status == 400 {
				pagingFehlerV2(t, "Snapshot-Token", r, 400, "ODR-E6005")
			}
			if methode == "GET" && fall.status == 501 {
				pagingFehlerV2(t, "Cursor Grenzfehler", r, 501, "ODR-E6006")
			}
			if methode == "GET" && strings.Contains(fall.q, "CursorKeys") && fall.status == 200 {
				var doc struct {
					D struct {
						Results []json.RawMessage
						Next    *string `json:"__next"`
					}
				}
				if err := json.Unmarshal(r.body, &doc); err != nil || len(doc.D.Results) != 2 || doc.D.Next != nil {
					t.Errorf("Letzte Cursor-Seite: %d, %v", len(doc.D.Results), err)
				}
			}
		}
	}
}
