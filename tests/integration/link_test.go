package integration_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/inbound"
)

// Geheimnisse in URLs innerhalb von Bodies über beide Modi (LH-QA-04, LH-FA-14, SPEC-118 Nr. 13): der Client blättert beim
// Abspielen weiter, und der Import übernimmt eine URL mit geschwärztem Parameter.

const linkCSDL = `<?xml version="1.0" encoding="utf-8"?>
<edmx:Edmx Version="4.0" xmlns:edmx="http://docs.oasis-open.org/odata/ns/edmx">
  <edmx:DataServices>
    <Schema Namespace="Ref" xmlns="http://docs.oasis-open.org/odata/ns/edm">
      <EntityType Name="Link">
        <Key><PropertyRef Name="Url"/></Key>
        <Property Name="Url" Type="Edm.String" Nullable="false"/>
        <Property Name="Ziel" Type="Edm.String"/>
      </EntityType>
      <EntityContainer Name="Container">
        <EntitySet Name="Links" EntityType="Ref.Link"/>
      </EntityContainer>
    </Schema>
  </edmx:DataServices>
</edmx:Edmx>
`

func linkGeheimnisse() []string {
	return []string{"S3CR3T-U", "S3CR3T-P1", "S3CR3T-P2", "S3CR3T-K", "S3CR3T-Z"}
}

// linkDienst liefert drei Seiten von Links, jede mit einem Folge-Link: der erste mit Benutzerangabe, `token` und maskierten
// Schrägstrichen, der zweite mit `access_token` hinter `;`. Die Entity der ersten Seite trägt URLs als Schlüssel und Property.
func linkDienst(t *testing.T) *httptest.Server {
	t.Helper()
	var srv *httptest.Server
	maskiert := func(s string) string { return strings.ReplaceAll(s, "/", string([]byte{0x5c, '/'})) }
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/odata/$metadata" {
			w.Header().Set("Content-Type", "application/xml")
			_, _ = io.WriteString(w, linkCSDL)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		kontext := `{"@odata.context":"` + srv.URL + `/odata/$metadata#Links","value":`
		mitAngabe := strings.Replace(srv.URL, "http://", "http://u:S3CR3T-U@", 1)
		switch r.URL.RawQuery {
		case "":
			_, _ = io.WriteString(w, kontext+`[{"Url":"http://u:S3CR3T-K@h/x?token=S3CR3T-K","Ziel":"http://h/y?sig=S3CR3T-Z"}],`+
				`"@odata.nextLink":"`+maskiert(mitAngabe+"/odata/Links?$skiptoken=1&token=S3CR3T-P1")+`"}`)
		case "$skiptoken=1&token=S3CR3T-P1":
			_, _ = io.WriteString(w, kontext+`[{"Url":"b"}],"@odata.nextLink":"`+srv.URL+`/odata/Links?$skiptoken=2;access_token=S3CR3T-P2"}`)
		case "$skiptoken=2;access_token=S3CR3T-P2":
			_, _ = io.WriteString(w, kontext+`[{"Url":"c"}]}`)
		default:
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

// folgeAnfrage ist der GET auf einen Folge-Link, ohne Schema, Benutzerangabe und Host.
func folgeAnfrage(t *testing.T, link string) anfrage {
	t.Helper()
	u, err := url.Parse(link)
	if err != nil {
		t.Fatalf("Link %q: %v", link, err)
	}
	return anfrage{u.Path + "?" + u.RawQuery, acceptJSON}
}

func folgeLink(t *testing.T, a antwort) string {
	t.Helper()
	var s struct {
		Next string `json:"@odata.nextLink"`
	}
	if err := json.Unmarshal(a.body, &s); err != nil {
		t.Fatalf("%d %s: %v", a.status, a.body, err)
	}
	return s.Next
}

type linkAufnahme struct {
	dir, sitzung, workspace string
	seiten                  []antwort
	upstream                string
}

// nimmLinksAuf zeichnet die drei Seiten auf, indem der Client den Folge-Links folgt, importiert die Session und legt einen
// Workspace an; keine Datei unter DATA_DIR trägt ein Geheimnis.
func nimmLinksAuf(ctx context.Context, t *testing.T) linkAufnahme {
	t.Helper()
	srv := linkDienst(t)
	dir := t.TempDir()
	rec := hochgefahren(ctx, t, konfig(t, "record", dir, srv.URL+"/odata"))
	sessions, err := rec.Sessions().List(ctx)
	if err != nil || len(sessions) != 1 {
		t.Fatalf("erste Session: %+v, %v", sessions, err)
	}
	rc := neuerClient(t, rec.Adresse())
	rc.hole(anfrage{"/odata/$metadata", acceptXML}, nil)
	a := anfrage{"/odata/Links", acceptJSON}
	l := linkAufnahme{dir: dir, sitzung: sessions[0].ID, upstream: srv.URL}
	for i := range 3 {
		w := rc.hole(a, nil)
		if w.status != 200 {
			t.Fatalf("Seite %d: %d %s", i+1, w.status, w.body)
		}
		l.seiten = append(l.seiten, w)
		if i < 2 {
			a = folgeAnfrage(t, folgeLink(t, w))
		}
	}
	if _, err := rec.Sessions().Beenden(ctx, l.sitzung); err != nil {
		t.Fatalf("Beenden: %v", err)
	}
	hash := sha256.Sum256([]byte(linkCSDL))
	erg, err := rec.Import().Import(ctx, inbound.ImportAnfrage{
		ImportID: "link-import", ServiceID: serviceID, SourceSessionIDs: []string{l.sitzung}, MetadataHash: "sha256:" + hex.EncodeToString(hash[:]),
	})
	if err != nil || !erg.Neu {
		t.Fatalf("Import: %+v, %v", erg, err)
	}
	ws, err := rec.Workspaces().Create(ctx, erg.Import.BaselineSnapshotID, "")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	l.workspace = ws.ID
	if err := rec.Herunterfahren(ctx); err != nil {
		t.Fatalf("Herunterfahren(record): %v", err)
	}
	if _, funde := durchsuche(t, dir, linkGeheimnisse()); len(funde) != 0 {
		t.Errorf("nach der Aufnahme: %v", funde)
	}
	if _, funde := durchsuche(t, dir, []string{"$skiptoken=1&token=" + model.Marker}); len(funde) == 0 {
		t.Error("die Suche findet den geschwärzten Link nicht: ohne ihn ist der Leerstand nichts wert")
	}
	return l
}

// TestRundlaufGeschwaerzterNextLink (SPEC-118 Nr. 13, SPEC-115 Nr. 4, SPEC-045, LH-FA-14): mit REPLAY_REDACTED_BODIES=true
// folgt der Client den geschwärzten Links, der Wert roh und `%XX`-kodiert und ein Name hinter `;`, und trifft je den nächsten
// Austausch; ohne die Einstellung ist die erste Seite ODR-E5008.
func TestRundlaufGeschwaerzterNextLink(t *testing.T) {
	ctx := context.Background()
	l := nimmLinksAuf(ctx, t)
	m := model.Marker
	rep := hochgefahren(ctx, t, konfig(t, "replay", l.dir, l.upstream+"/odata", "REPLAY_REDACTED_BODIES=true"))
	pc := neuerClient(t, rep.Adresse())
	for _, kodiert := range []bool{false, true} {
		z := map[string]string{"X-Recorder-Workspace": l.workspace, "X-Recorder-Recording-Session": l.sitzung,
			"X-Recorder-Replay-Session": "rep-link-" + map[bool]string{false: "roh", true: "kodiert"}[kodiert]}
		a := anfrage{"/odata/Links", acceptJSON}
		for i, soll := range []string{l.upstream + "/odata/Links?$skiptoken=1&token=" + m, l.upstream + "/odata/Links?$skiptoken=2;access_token=" + m, ""} {
			w := pc.hole(a, z)
			got := ""
			if w.status == 200 {
				got = folgeLink(t, w)
			}
			if w.status != 200 || got != soll {
				t.Fatalf("kodiert %v, Seite %d (%s): %d %s", kodiert, i+1, a.pfad, w.status, w.body)
			}
			if i > 0 && w.header.Get("X-Recorder-Match-Redacted") != "true" {
				t.Errorf("Seite %d ohne X-Recorder-Match-Redacted", i+1)
			}
			if i == 2 {
				break
			}
			a = folgeAnfrage(t, got)
			if kodiert {
				a.pfad = strings.ReplaceAll(a.pfad, m, "%5BREDACTED%5D")
				if strings.Contains(a.pfad, "[") {
					t.Fatalf("nicht kodiert: %s", a.pfad)
				}
			}
		}
	}
	if err := rep.Herunterfahren(ctx); err != nil {
		t.Fatalf("Herunterfahren(replay): %v", err)
	}
	ohne := hochgefahren(ctx, t, konfig(t, "replay", l.dir, l.upstream+"/odata"))
	w := neuerClient(t, ohne.Adresse()).hole(anfrage{"/odata/Links", acceptJSON},
		map[string]string{"X-Recorder-Workspace": l.workspace, "X-Recorder-Recording-Session": l.sitzung, "X-Recorder-Replay-Session": "rep-ohne"})
	if w.status == 200 || !strings.Contains(string(w.body), "ODR-E5008") {
		t.Errorf("ohne REPLAY_REDACTED_BODIES: %d %s", w.status, w.body)
	}
	if _, funde := durchsuche(t, l.dir, linkGeheimnisse()); len(funde) != 0 {
		t.Errorf("nach dem Replay: %v", funde)
	}
	fragmentRundlauf(ctx, t)
}

// fragmentRundlauf (SPEC-115 Nr. 8 a *Folge im Betrieb*): ein POST mit dem Wert hinter `#/` im Request-Body und hinter `#!/` in
// der Antwort wird mit anderem Wert getroffen und mit dem Marker beantwortet, hinter `#//` nicht getroffen und ohne
// REPLAY_REDACTED_BODIES als ODR-E5008 abgewiesen; kein Wert steht in DATA_DIR.
func fragmentRundlauf(ctx context.Context, t *testing.T) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/odata/$metadata" {
			w.Header().Set("Content-Type", "application/xml")
			_, _ = io.WriteString(w, linkCSDL)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"@odata.context":"`+"http://"+r.Host+`/odata/$metadata#Links","value":[{"Url":"https://h.example/cb#!/token=S3CR3T-F2"}]}`)
	}))
	t.Cleanup(srv.Close)
	anfrageBody := func(anfang, wert string) string {
		return `{"Url":"https://h.example/cb#` + anfang + `token=` + wert + `"}`
	}
	dir := t.TempDir()
	rec := hochgefahren(ctx, t, konfig(t, "record", dir, srv.URL+"/odata"))
	sitzung := ersteSitzung(ctx, t, rec)
	rc := neuerClient(t, rec.Adresse())
	rc.hole(anfrage{"/odata/$metadata", acceptXML}, nil)
	if w := rc.sende(http.MethodPost, "/odata/Links", anfrageBody("/", "S3CR3T-F1"), "", nil); w.status != 200 {
		t.Fatalf("Aufnahme: %d %s", w.status, w.body)
	}
	if _, err := rec.Sessions().Beenden(ctx, sitzung); err != nil {
		t.Fatalf("Beenden: %v", err)
	}
	hash := sha256.Sum256([]byte(linkCSDL))
	erg, err := rec.Import().Import(ctx, inbound.ImportAnfrage{
		ImportID: "fragment-import", ServiceID: serviceID, SourceSessionIDs: []string{sitzung}, MetadataHash: "sha256:" + hex.EncodeToString(hash[:]),
	})
	if err != nil {
		t.Fatalf("Import: %v", err)
	}
	ws, err := rec.Workspaces().Create(ctx, erg.Import.BaselineSnapshotID, "")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := rec.Herunterfahren(ctx); err != nil {
		t.Fatalf("Herunterfahren(record): %v", err)
	}
	spiele := func(replaySitzung, body string, extra ...string) antwort {
		rep := hochgefahren(ctx, t, konfig(t, "replay", dir, srv.URL+"/odata", extra...))
		w := neuerClient(t, rep.Adresse()).sende(http.MethodPost, "/odata/Links", body, "", map[string]string{
			"X-Recorder-Workspace": ws.ID, "X-Recorder-Recording-Session": sitzung, "X-Recorder-Replay-Session": replaySitzung})
		if err := rep.Herunterfahren(ctx); err != nil {
			t.Fatalf("Herunterfahren(replay): %v", err)
		}
		return w
	}
	w := spiele("rep-fragment", anfrageBody("/", "S3CR3T-F3"), "REPLAY_REDACTED_BODIES=true")
	if w.status != 200 || !strings.Contains(string(w.body), "https://h.example/cb#!/token="+model.Marker) ||
		w.header.Get("X-Recorder-Match-Redacted") != "true" {
		t.Errorf("anderer Wert: %d %v %s", w.status, w.header, w.body)
	}
	if w := spiele("rep-doppelt", anfrageBody("//", "S3CR3T-F1"), "REPLAY_REDACTED_BODIES=true"); w.status == 200 ||
		!strings.Contains(string(w.body), "ODR-E5001") {
		t.Errorf("hinter #//: %d %s", w.status, w.body)
	}
	if w := spiele("rep-ohne", anfrageBody("/", "S3CR3T-F3")); w.status == 200 || !strings.Contains(string(w.body), "ODR-E5008") {
		t.Errorf("ohne REPLAY_REDACTED_BODIES: %d %s", w.status, w.body)
	}
	if _, funde := durchsuche(t, dir, []string{"S3CR3T-F"}); len(funde) != 0 {
		t.Errorf("in DATA_DIR: %v", funde)
	}
}

// TestImportTeilMarker (LH-FA-14.a *Redaction und Import*): der Import übernimmt eine URL mit dem Marker als Teil als
// gewöhnlichen Wert, auch als Schlüssel; der Mock liefert sie so.
func TestImportTeilMarker(t *testing.T) {
	ctx := context.Background()
	l := nimmLinksAuf(ctx, t)
	m := model.Marker
	// Die Kette endet wie ohne Schwärzung an der Seite mit geschwärzter Query (`key_redacted`): ohne STRICT_COVERAGE=false gäbe
	// der Mock die Menge nicht aus.
	mock := hochgefahren(ctx, t, konfig(t, "mock", l.dir, "", "PUBLIC_BASE_URL=http://mock.example", "STRICT_COVERAGE=false"))
	w := neuerClient(t, mock.Adresse()).hole(anfrage{"/odata/Links", acceptJSON}, map[string]string{"X-Recorder-Workspace": l.workspace})
	var s struct {
		Value []map[string]any `json:"value"`
	}
	if err := json.Unmarshal(w.body, &s); w.status != 200 || err != nil {
		t.Fatalf("Mock: %d %s (%v)", w.status, w.body, err)
	}
	gefunden := false
	for _, e := range s.Value {
		if e["Url"] == "http://h/x?token="+m {
			gefunden = true
			if e["Ziel"] != "http://h/y?sig="+m {
				t.Errorf("Property mit Teil-Marker: %v", e)
			}
		}
	}
	// Eine Entity je Seite.
	if !gefunden || len(s.Value) != 3 {
		t.Errorf("Entity mit Teil-Marker im Schlüssel: %s", w.body)
	}
}
