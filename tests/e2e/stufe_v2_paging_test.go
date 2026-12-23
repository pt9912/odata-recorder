package e2e_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/pt9912/odata-recorder/tests/e2e/fixture"
)

type pagingDienst struct {
	ID        string `json:"id"`
	Root      string `json:"service_root"`
	Version   string `json:"odata_version"`
	Groesse   int    `json:"page_size,omitempty,string"`
	QueryPlus string `json:"query_plus,omitempty"`
	Upstream  string `json:"upstream_url,omitempty"`
}

// pagingStart setzt nur SERVICES_FILE für die Dienstkonfiguration und übernimmt den Admin-Client der anderen Stufen.
func pagingStart(t *testing.T, dir, modus string, dienste []pagingDienst) *adminProz {
	t.Helper()
	pfad := filepath.Join(t.TempDir(), "services.json")
	b, err := json.Marshal(dienste)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pfad, b, 0o600); err != nil {
		t.Fatal(err)
	}
	listen := freierPort(t)
	a := &adminProz{t: t, dir: dir, adresse: freierPort(t)}
	k := konfig{modus: modus, dir: dir, extra: []string{"SERVICES_FILE=" + pfad, "ADMIN_LISTEN=" + a.adresse}}
	env := slices.DeleteFunc(k.env(listen), func(s string) bool {
		return strings.HasPrefix(s, "SERVICE_ID=") || strings.HasPrefix(s, "SERVICE_ROOT_PATH=")
	})
	if modus == "mock" {
		env = append(env, "PUBLIC_BASE_URL=http://"+listen)
	}
	a.p = startRoh(t, listen, env)
	a.p.modus = modus
	a.p.bereitOhneRequest()
	b, err = os.ReadFile(filepath.Join(dir, "admin.token"))
	if err != nil {
		t.Fatalf("Token-Datei: %v", err)
	}
	a.token = strings.TrimSpace(string(b))
	if len(a.token) != 64 {
		t.Fatalf("Token mit %d Zeichen", len(a.token))
	}
	if err := os.WriteFile(filepath.Join(dir, "kontrolle.txt"), []byte(adminMarke), 0o600); err != nil {
		t.Fatal(err)
	}
	return a
}

func pagingReferenz(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		root, weg, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/")
		switch weg {
		case "$metadata":
			w.Header().Set("Content-Type", "application/xml")
			if root == "vier" {
				_, _ = io.WriteString(w, fixture.CSDL)
			} else {
				_, _ = io.WriteString(w, cursorPagingMetadaten())
			}
		case "CursorKeys":
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w, `{"d":{"results":[{"K":%q,"Name":"lang"},{"K":"z","Name":"ende"}]}}`, strings.Repeat("b", 7000))
		case "Products":
			w.Header().Set("Content-Type", "application/json")
			switch root {
			case "vier":
				w.Header().Set("OData-Version", "4.0")
				_, _ = fmt.Fprintf(w, `{"@odata.context":"http://%s/vier/$metadata#Products","value":[{"Id":1,"Name":"A"},{"Id":2,"Name":"B"}]}`, r.Host)
			case "default":
				_, _ = io.WriteString(w, `{"d":{"results":[`)
				for i := 1001; i >= 1; i-- {
					if i != 1001 {
						_, _ = io.WriteString(w, ",")
					}
					_, _ = fmt.Fprintf(w, `{"__metadata":{"uri":"http://%s/default/Products(%d)","type":"Ref.Product"},"Id":%d,"Name":"A","Status":"a","Typ":"x"}`, r.Host, i, i)
				}
				_, _ = io.WriteString(w, `]}}`)
			default:
				_, _ = fmt.Fprintf(w, strings.ReplaceAll(v2FilterEntitaeten, "/odata/", "/"+root+"/"), r.Host)
			}
		default:
			http.NotFound(w, r)
		}
	}))
}

func pagingSession(t *testing.T, a *adminProz) map[string]string {
	t.Helper()
	var doc struct {
		Sessions []struct {
			ID        string
			ServiceID string `json:"service_id"`
			Status    string
		}
	}
	r := a.rufe(200, "GET", "/__admin/sessions", "")
	if err := json.Unmarshal(r.body, &doc); err != nil {
		t.Fatalf("Sessions: %v", err)
	}
	sessions := map[string]string{}
	for _, s := range doc.Sessions {
		if s.Status == "open" {
			sessions[s.ServiceID] = s.ID
		}
	}
	return sessions
}

// pagingVoll ruft den absoluten, von der Antwort gelesenen Link unverändert auf.
func pagingVoll(t *testing.T, link, ws string) antwort {
	t.Helper()
	req, err := http.NewRequest("GET", link, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set(wsKopf, ws)
	req.Host = "fremd.test"
	tr := &http.Transport{DisableKeepAlives: true}
	defer tr.CloseIdleConnections()
	r, err := (&http.Client{Transport: tr, Timeout: 20 * time.Second}).Do(req)
	if err != nil {
		t.Fatalf("Folgelink: %v", err)
	}
	defer func() { _ = r.Body.Close() }()
	b, err := io.ReadAll(r.Body)
	if err != nil {
		t.Fatal(err)
	}
	return antwort{status: r.StatusCode, header: r.Header, body: b}
}

type pagingSeite struct {
	D struct {
		Results []struct {
			ID          int `json:"Id"`
			Name        string
			Status, Typ *string
		}
		Next  *string `json:"__next"`
		Count *string `json:"__count"`
	}
}

func pagingLeseSeiteModus(t *testing.T, r antwort, modus string) pagingSeite {
	t.Helper()
	var s pagingSeite
	if r.status != 200 || r.header.Get("DataServiceVersion") != "2.0" || !slices.Equal(r.header.Values("X-SF-Paging"), []string{modus}) {
		t.Fatalf("Collection: Status %d, Köpfe %v, Body %q", r.status, r.header, r.body)
	}
	if err := json.Unmarshal(r.body, &s); err != nil {
		t.Fatal(err)
	}
	return s
}

func pagingIDs(s pagingSeite) []int {
	var ids []int
	for _, e := range s.D.Results {
		ids = append(ids, e.ID)
	}
	return ids
}

func pagingKette(t *testing.T, anfang, ws, basis string, g int, ids []int, count *string, projiziert bool) {
	t.Helper()
	link := anfang
	modus := "offset"
	if strings.Contains(basis, "paging=cursor") {
		modus = "cursor"
	}
	if strings.Contains(basis, "paging=snapshot") {
		modus = "snapshot"
	}
	for pos := 0; ; pos += g {
		r := pagingVoll(t, link, ws)
		s := pagingLeseSeiteModus(t, r, modus)
		wieder := pagingVoll(t, link, ws)
		if modus == "snapshot" && pos == 0 && s.D.Next != nil {
			zweite := pagingLeseSeiteModus(t, wieder, modus)
			if zweite.D.Next == nil || *zweite.D.Next == *s.D.Next || !reflect.DeepEqual(zweite.D.Results, s.D.Results) || !reflect.DeepEqual(zweite.D.Count, s.D.Count) {
				t.Fatalf("Neue Snapshot-Erstanfrage: %+v, %+v", s.D, zweite.D)
			}
		} else {
			pruefeGleich(t, "Wiederholung derselben URL", r, wieder)
		}
		ende := min(pos+g, len(ids))
		if got := pagingIDs(s); !slices.Equal(got, ids[pos:ende]) {
			t.Fatalf("Seite ab %d: %v, erwartet %v", pos, got, ids[pos:ende])
		}
		if (s.D.Count == nil) != (count == nil) || count != nil && *s.D.Count != *count {
			t.Errorf("__count an Position %d: %s", pos, r.body)
		}
		if projiziert {
			for _, e := range s.D.Results {
				if e.Name == "" || e.Status != nil || e.Typ != nil {
					t.Errorf("Projektion an %d: %+v", pos, e)
				}
			}
		}
		if ende == len(ids) {
			if s.D.Next != nil || strings.Contains(string(r.body), `"__next"`) {
				t.Fatalf("Link am Ende des Fensters: %s", r.body)
			}
			return
		}
		prefix := basis
		if strings.Contains(prefix, "?") {
			prefix += "&"
		} else {
			prefix += "?"
		}
		prefix += "$skiptoken="
		if s.D.Next == nil || !strings.HasPrefix(*s.D.Next, prefix) || strings.Count(*s.D.Next, "$skiptoken=") != 1 {
			t.Fatalf("Folge-Link an Position %d fehlt oder hat andere Query", pos)
		}
		link = *s.D.Next
	}
}

// v2OffsetAmBinary (P01/P05/P22) belegt die je Dienst wirksamen Seiten und den tatsächlichen absoluten Folgeverweis an beiden Query-Grenzen.
func v2OffsetAmBinary(t *testing.T) {
	ref := pagingReferenz(t)
	defer ref.Close()
	dienste := []pagingDienst{{ID: "klein", Root: "/klein", Version: "2.0", Groesse: 2, QueryPlus: "space"}, {ID: "andere", Root: "/andere", Version: "2.0", Groesse: 3, QueryPlus: "literal"}, {ID: "default", Root: "/default", Version: "2.0"}, {ID: "vier", Root: "/vier", Version: "4.0"}}
	dir := t.TempDir()
	for i := range dienste {
		dienste[i].Upstream = ref.URL + dienste[i].Root
	}
	rec := pagingStart(t, dir, "record", dienste)
	sessions := pagingSession(t, rec)
	workspaces := map[string]string{}
	baselines := map[string]string{}
	for _, d := range dienste {
		for _, pfad := range []string{"/$metadata", "/Products"} {
			r := holen(t, rec.p.adresse, anfrage{pfad: d.Root + pfad})
			if r.status != 200 {
				t.Fatalf("Aufnahme %s: %d %s", d.ID, r.status, r.body)
			}
		}
	}
	if r := holen(t, rec.p.adresse, anfrage{pfad: "/klein/CursorKeys"}); r.status != 200 {
		t.Fatalf("Aufnahme CursorKeys: %d", r.status)
	}
	const replayPfad = "/klein/Products?paging=cursor&$top=1&$skiptoken=abc&customPageSize=1"
	aufgenommen := holen(t, rec.p.adresse, anfrage{pfad: replayPfad})
	if aufgenommen.status != 200 || aufgenommen.header.Get("X-SF-Paging") != "" {
		t.Fatalf("Record mit Blätteroptionen: %d %s", aufgenommen.status, aufgenommen.body)
	}
	for _, d := range dienste {
		s := sessions[d.ID]
		if s == "" {
			t.Fatalf("Keine Session für %s", d.ID)
		}
		rec.rufe(200, "POST", "/__admin/sessions/"+s+"/close", "")
		anfrage := fmt.Sprintf(`{"import_id":%q,"service_id":%q,"source_session_ids":[%q]}`, "e2e-paging-"+d.ID, d.ID, s)
		baseline := rec.feld(rec.rufe(201, "POST", "/__admin/imports", anfrage), "baseline_snapshot_id")
		baselines[d.ID] = baseline
		workspaces[d.ID] = rec.feld(rec.rufe(201, "POST", "/__admin/workspaces", fmt.Sprintf(`{"baseline_snapshot_id":%q}`, baseline)), "id")
	}
	rec.beende()
	ref.Close()
	for i := range dienste {
		dienste[i].Upstream = ""
	}
	replay := pagingStart(t, dir, "replay", dienste)
	pruefeGleich(t, "Replay V2-Blätteroptionen", aufgenommen, holen(t, replay.p.adresse, anfrage{pfad: replayPfad, header: map[string][]string{
		wsKopf: {workspaces["klein"]}, "X-Recorder-Recording-Session": {sessions["klein"]}, "X-Recorder-Replay-Session": {"e2e-paging"},
	}}))
	replay.beende()
	m := pagingStart(t, dir, "mock", dienste)
	origin := "http://" + m.p.adresse
	klein := origin + "/klein/Products"
	ws := workspaces["klein"]
	for _, d := range dienste[:2] {
		link := origin + d.Root + "/Products"
		pagingKette(t, link, workspaces[d.ID], link, d.Groesse, []int{1, 2, 3, 4, 5}, nil, false)
		countNone := link + "?$inlinecount=none&customPageSize=1"
		pagingKette(t, countNone, workspaces[d.ID], countNone, 1, []int{1, 2, 3, 4, 5}, nil, false)
	}
	kodierterPfad := strings.Replace(klein, "/Products", "/%50roducts", 1)
	pagingKette(t, kodierterPfad, ws, klein, 2, []int{1, 2, 3, 4, 5}, nil, false)
	head := holen(t, m.p.adresse, anfrage{methode: "HEAD", pfad: "/klein/Products?customPageSize=1", header: map[string][]string{wsKopf: {ws}}})
	if head.status != 200 || !slices.Equal(head.header.Values("X-SF-Paging"), []string{"offset"}) || len(head.body) != 0 {
		t.Errorf("HEAD Collection: %d %v %q", head.status, head.header, head.body)
	}
	leer := klein + "?$top=0&customPageSize=1"
	pagingKette(t, leer, ws, leer, 1, nil, nil, false)
	for _, g := range []int{1, 2, 3} {
		link := klein + "?customPageSize=" + strconv.Itoa(g)
		pagingKette(t, link, ws, link, g, []int{1, 2, 3, 4, 5}, nil, false)
	}
	inv := klein + "?paging=offset&$filter=Id%20gt%201&$orderby=Status%20desc&$skip=1&$top=3&$select=Id,Name&$inlinecount=allpages&customPageSize=1"
	count := "4"
	pagingKette(t, inv, ws, inv, 1, []int{5, 2, 3}, &count, true)
	var ids []int
	for i := 1; i <= 1001; i++ {
		ids = append(ids, i)
	}
	def := origin + "/default/Products"
	pagingKette(t, def, workspaces["default"], def, 1000, ids, nil, false)
	for _, top := range []int{999, 1000} {
		link := def + "?$top=" + strconv.Itoa(top)
		pagingKette(t, link, workspaces["default"], link, 1000, ids[:top], nil, false)
	}
	t.Run("Querygrenzen", func(t *testing.T) {
		for _, d := range dienste[:2] {
			for _, modus := range []string{"offset", "cursor", "snapshot"} {
				t.Run(d.QueryPlus+"_"+modus, func(t *testing.T) { v2PagingGrenzen(t, origin+d.Root+"/Products", workspaces[d.ID], modus) })
			}
		}
	})
	t.Run("Ressourcen", func(t *testing.T) { v2PagingRessourcen(t, klein, ws) })
	t.Run("Cursor", func(t *testing.T) { v2CursorAmBinary(t, m.p.adresse, klein, ws, def, workspaces["default"], ids) })
	vier := origin + "/vier/Products?paging=offset&customPageSize=1"
	r := pagingVoll(t, vier, workspaces["vier"])
	var doc struct {
		Value []struct {
			ID int `json:"Id"`
		}
		Next *string `json:"@odata.nextLink"`
	}
	if err := json.Unmarshal(r.body, &doc); err != nil || r.status != 200 || len(doc.Value) != 2 || doc.Next != nil || r.header.Get("X-SF-Paging") != "" {
		t.Fatalf("V4 mit Blätteroptionen: %d %s, %v", r.status, r.body, err)
	}
	pruefeFehler(t, "V4 Token", pagingVoll(t, vier+"&$skiptoken=abc", workspaces["vier"]), 501, "ODR-E6001")
	t.Run("Snapshot", func(t *testing.T) {
		alt := v2SnapshotAmBinary(t, m, klein, ws, baselines["klein"], origin+"/andere/Products", workspaces["andere"])
		m.beende()
		neu := pagingStart(t, dir, "mock", dienste)
		neuOrigin := "http://" + neu.p.adresse
		pagingFehlerV2(t, "Snapshot nach Neustart", pagingVoll(t, neuOrigin+strings.TrimPrefix(alt, origin), ws), 400, "ODR-E6005")
		q := neuOrigin + "/klein/Products?paging=snapshot&customPageSize=1"
		pagingKette(t, q, ws, q, 1, []int{1, 2, 3, 4, 5}, nil, false)
		neu.beende()
	})
}

func v2PagingGrenzen(t *testing.T, klein, ws, modus string) {
	t.Helper()
	q := "paging=" + modus + "&customPageSize=1&$select=Id,Name&sap-client=a%23b+a&" + strings.Repeat("sap-x=x&", 59) + "sap-puffer="
	q += strings.Repeat("x", 32768-len(q))
	if len(q) != 32768 || strings.Count(q, "&")+1 != 64 {
		t.Fatal("Queryaufbau am Limit")
	}
	link := klein + "?" + q
	pagingKette(t, link, ws, link, 1, []int{1, 2, 3, 4, 5}, nil, false)
	for _, roh := range []string{q + "x", q[:len(q)-len("&sap-extra=x")] + "&sap-extra=x"} {
		pagingFehlerV2(t, "Query über Grenze", pagingVoll(t, klein+"?"+roh, ws), 400, "ODR-E6005")
	}
	seg := []string{"", "paging=" + modus, "customPageSize=1", "sap-client=a%23b", "sap-language=%44E", "sap-flag", "", "$format=json", ""}
	basis := strings.Join(seg, "&")
	s := pagingLeseSeiteModus(t, pagingVoll(t, klein+"?"+basis, ws), modus)
	if s.D.Next == nil {
		t.Fatal("Folgelink fehlt")
	}
	token, ok := strings.CutPrefix(*s.D.Next, klein+"?"+basis+"&$skiptoken=")
	if !ok {
		t.Fatalf("Folge-Link: %q", *s.D.Next)
	}
	for _, name := range []string{"$skiptoken", "%24skiptoken"} {
		for i := 0; i <= len(seg); i++ {
			roh := strings.Join(slices.Insert(slices.Clone(seg), i, name+"="+token), "&")
			s := pagingLeseSeiteModus(t, pagingVoll(t, klein+"?"+roh, ws), modus)
			if !slices.Equal(pagingIDs(s), []int{2}) || s.D.Next == nil || !strings.HasPrefix(*s.D.Next, klein+"?"+basis+"&$skiptoken=") || strings.Count(*s.D.Next, "$skiptoken=") != 1 {
				t.Errorf("Token an Position %d: %+v", i, s.D)
			}
		}
	}
}

// pagingFehlerV2 hält Fehlerstatus, V2-Form und das Ausbleiben des Paging-Kopfs am Binary.
func pagingFehlerV2(t *testing.T, name string, r antwort, status int, code string) {
	t.Helper()
	pruefeFehler(t, name, r, status, code)
	var f struct {
		Error struct {
			Code    string
			Message struct{ Lang, Value string }
		}
	}
	if err := json.Unmarshal(r.body, &f); err != nil || f.Error.Code != code || f.Error.Message.Lang != "de" || f.Error.Message.Value == "" ||
		r.header.Get("DataServiceVersion") != "2.0" || r.header.Get("Content-Type") != "application/json;charset=utf-8" || len(r.header.Values("X-SF-Paging")) != 0 || strings.Contains(string(r.body), `"__next"`) || strings.Contains(string(r.body), `"target"`) {
		t.Errorf("%s: V2-Fehlerform %d %q, Kopf %v", name, r.status, r.body, r.header)
	}
}

func v2PagingRessourcen(t *testing.T, klein, ws string) {
	t.Helper()
	for _, methode := range []string{"GET", "HEAD"} {
		for _, auswahl := range []string{"", "?$select=Id", "?$select=Name", "?$select=Id,Name", "?$select=*", "?$select=*,Name"} {
			r := holen(t, strings.TrimPrefix(strings.TrimSuffix(klein, "/klein/Products"), "http://"), anfrage{methode: methode, pfad: "/klein/Products(1)" + auswahl, header: map[string][]string{wsKopf: {ws}}})
			if r.status != 200 || len(r.header.Values("X-SF-Paging")) != 0 || methode == "HEAD" && len(r.body) != 0 {
				t.Errorf("Einzel-Entity %s %q: %d, %v, %q", methode, auswahl, r.status, r.header, r.body)
			}
		}
		for _, suffix := range []string{"(1)/Name", "(1)?$select=Nav/Name"} {
			r := holen(t, strings.TrimPrefix(strings.TrimSuffix(klein, "/klein/Products"), "http://"), anfrage{methode: methode, pfad: "/klein/Products" + suffix, header: map[string][]string{wsKopf: {ws}}})
			if methode == "HEAD" {
				if r.status != 501 || len(r.body) != 0 || len(r.header.Values("X-SF-Paging")) != 0 {
					t.Errorf("HEAD Einzel-Entity mit Pfad %q: %d, %v, %q", suffix, r.status, r.header, r.body)
				}
			} else {
				pagingFehlerV2(t, "Einzel-Entity mit Pfad", r, 501, "ODR-E6006")
			}
		}
	}
	for _, q := range []string{"$count=true&$skiptoken=x", "$skiptoken=x&$count=true"} {
		pagingFehlerV2(t, "Rang URL-Leser", pagingVoll(t, klein+"?"+q, ws), 501, "ODR-E6006")
	}
	pagingFehlerV2(t, "Token ohne Ursprung", pagingVoll(t, klein+"?$skiptoken=x", ws), 400, "ODR-E6005")
	pagingFehlerV2(t, "Token vor Workspace", pagingVoll(t, klein+"?$skiptoken=x", "unbekannt"), 404, "ODR-E7001")
	pagingFehlerV2(t, "URL vor Workspace", pagingVoll(t, klein+"?$count=true", "unbekannt"), 501, "ODR-E6006")
	for _, modus := range []string{"snapshot", "cursor"} {
		for _, token := range []string{"", "&$skiptoken=abc"} {
			r := pagingVoll(t, klein+"?paging="+modus+token, ws)
			if token != "" {
				pagingFehlerV2(t, "Cursor-Token", r, 400, "ODR-E6005")
			} else {
				pagingLeseSeiteModus(t, r, modus)
			}
		}
		r := pagingVoll(t, klein+"/$count?customPageSize=1&paging="+modus, ws)
		if r.status != 200 || string(r.body) != "5" || r.header.Get("X-SF-Paging") != "" {
			t.Errorf("$count mit %s: %d %s", modus, r.status, r.body)
		}
	}
	metadata := strings.TrimSuffix(klein, "/Products") + "/$metadata?paging=cursor&customPageSize=1&$skiptoken=abc"
	meta := pagingVoll(t, metadata, ws)
	if meta.status != 200 || meta.header.Get("X-SF-Paging") != "" || !strings.Contains(string(meta.body), "edmx:Edmx") {
		t.Errorf("Metadaten mit Optionen: %d %q", meta.status, meta.body)
	}
	for _, suffix := range []string{"/$count?paging=cursor&$orderby=Id", "/$count?paging=snapshot&$top=1"} {
		r := pagingVoll(t, klein+suffix, ws)
		pagingFehlerV2(t, "Ressourcen zuerst URL-Leser", r, 501, "ODR-E6006")
	}
	for _, suffix := range []string{"/$count?$skiptoken=abc", "(1)?customPageSize=1", "(1)?paging=offset", "(1)?$skiptoken=abc"} {
		r := pagingVoll(t, klein+suffix, ws)
		pagingFehlerV2(t, "Ressourcenoption", r, 501, "ODR-E6006")
	}
}
