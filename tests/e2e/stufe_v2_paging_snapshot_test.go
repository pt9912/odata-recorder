package e2e_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// v2SnapshotAmBinary führt Paging und den Verfall am vorhandenen gemischten Binary durch.
func v2SnapshotAmBinary(t *testing.T, m *adminProz, klein, ws, baseline, andere, wsAndere string) string {
	t.Helper()
	q := klein + "?paging=snapshot&customPageSize=1&$filter=Id%20gt%201&$orderby=Id%20desc&$select=Id,Name&$inlinecount=allpages&sap-client=a%23b&&"
	count := "4"
	pagingKette(t, q, ws, q, 1, []int{5, 4, 3, 2}, &count, true)
	q = klein + "?paging=snapshot&$filter=Id%20gt%209"
	pagingKette(t, q, ws, q, 2, nil, nil, false)
	for _, opt := range []string{"$top=0", "$skip=1"} {
		for _, r := range []string{"paging=snapshot&" + opt, opt + "&paging=snapshot"} {
			pagingFehlerV2(t, "Snapshot-Kompatibilität", pagingVoll(t, klein+"?"+r, ws), 501, "ODR-E6006")
		}
	}
	ws2 := "snapshot-zweit"
	create := func() {
		m.rufe(201, "POST", "/__admin/workspaces", fmt.Sprintf(`{"baseline_snapshot_id":%q,"id":%q}`, baseline, ws2))
	}
	create()
	snap := m.feld(m.rufe(201, "POST", "/__admin/workspaces/"+ws+"/snapshots", `{"name":"Paging"}`), "id")
	type folge struct{ link, ws string }
	erst := func(root, workspace string) folge {
		r := pagingVoll(t, root+"?paging=snapshot&customPageSize=1", workspace)
		s := pagingLeseSeiteModus(t, r, "snapshot")
		if s.D.Next == nil {
			t.Fatalf("Keine Folge für %s", root)
		}
		return folge{*s.D.Next, workspace}
	}
	gut := func(f folge) {
		r := pagingVoll(t, f.link, f.ws)
		pagingLeseSeiteModus(t, r, "snapshot")
		pruefeGleich(t, "Wiederholung Snapshot", r, pagingVoll(t, f.link, f.ws))
	}
	verfallen := func(f folge) { pagingFehlerV2(t, "Verfall", pagingVoll(t, f.link, f.ws), 400, "ODR-E6005") }
	andereFolge := erst(andere, wsAndere)
	urspruenglich := erst(klein, ws)
	pagingFehlerV2(t, "Fremder Workspace", pagingVoll(t, urspruenglich.link, ws2), 400, "ODR-E6005")
	gut(urspruenglich)
	var gehalten []folge
	roots := []string{klein, strings.TrimSuffix(klein, "Products") + "CursorKeys"}
	workspaces := []string{ws, ws2}
	for i := range 8 {
		gehalten = append(gehalten, erst(roots[i/2%2], workspaces[i%2]))
	}
	for _, i := range []int{0, 3, 7} {
		gut(gehalten[i])
	}
	// HEAD benötigt eine Folge und verdrängt wie GET eine alte Veröffentlichung.
	head := holen(t, m.p.adresse, anfrage{methode: "HEAD", pfad: "/klein/Products?paging=snapshot&customPageSize=1", header: map[string][]string{wsKopf: {ws}}})
	if head.status != 200 || len(head.body) != 0 || !slices.Equal(head.header.Values("X-SF-Paging"), []string{"snapshot"}) {
		t.Errorf("HEAD Snapshot: %d %v %q", head.status, head.header, head.body)
	}
	verfallen(gehalten[0])
	for _, f := range gehalten[1:] {
		gut(f)
	}
	gut(andereFolge)
	for _, op := range []string{"reset", "restore"} {
		a, b, c := erst(klein, ws), erst(klein, ws2), erst(roots[1], ws2)
		body := ""
		if op == "restore" {
			body = fmt.Sprintf(`{"snapshot_id":%q}`, snap)
		}
		m.rufe(200, "POST", "/__admin/workspaces/"+ws+"/"+op, body)
		for _, f := range []folge{a, b, c} {
			verfallen(f)
		}
		gut(andereFolge)
		gut(erst(klein, ws))
	}
	fremd := erst(klein, ws)
	alt := erst(klein, ws2)
	m.rufe(200, "DELETE", "/__admin/workspaces/"+ws2, "")
	pagingFehlerV2(t, "Gelöschter Workspace", pagingVoll(t, alt.link, ws2), 404, "ODR-E7001")
	create()
	verfallen(alt)
	gut(erst(klein, ws2))
	gut(fremd)
	gut(andereFolge)
	// Eine lange Schlüsselposition wird bei Snapshot nicht in das Token übernommen.
	r := pagingVoll(t, roots[1]+"?paging=snapshot&customPageSize=1", ws)
	var d struct {
		D struct {
			Next string `json:"__next"`
		}
	}
	if e := json.Unmarshal(r.body, &d); e != nil || r.status != 200 || d.D.Next == "" {
		t.Fatalf("Snapshot mit langem Schlüssel: %d %v", r.status, e)
	}
	return erst(klein, ws).link
}
