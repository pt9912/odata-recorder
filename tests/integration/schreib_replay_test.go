package integration_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/pt9912/odata-recorder/src/bootstrap"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/inbound"
)

// Schreibzugriffe aufzeichnen und abspielen, mit den Headern zum Überschreiben der Methode (SPEC-116 Nr. 5, SPEC-121 Nr. 4,
// SPEC-117, LH-FA-04, LH-FA-05, LH-FA-14, LH-QA-02). Der Upstream ist ein eigener Fake: er hält jede Anfrage mit Methode, Pfad,
// Headern und Body fest und antwortet je Anfrage mit eigenem Status und eigenem Body. Jede Prüfung läuft über die drei Namen.

// schreibCSDL ist das Dokument von `$metadata` des Fakes.
const schreibCSDL = `<?xml version="1.0" encoding="utf-8"?>
<edmx:Edmx Version="4.0" xmlns:edmx="http://docs.oasis-open.org/odata/ns/edmx">
  <edmx:DataServices>
    <Schema Namespace="Schreib" xmlns="http://docs.oasis-open.org/odata/ns/edm">
      <EntityType Name="Satz">
        <Key><PropertyRef Name="Id"/></Key>
        <Property Name="Id" Type="Edm.String" Nullable="false"/>
        <Property Name="Ziel" Type="Edm.String"/>
      </EntityType>
      <EntityContainer Name="Container">
        <EntitySet Name="Satz" EntityType="Schreib.Satz"/>
      </EntityContainer>
    </Schema>
  </edmx:DataServices>
</edmx:Edmx>
`

// schreibFuenf ist die Liste der fünf Namen ohne die drei, als Wert von MATCH_VARY_HEADERS.
const schreibFuenf = "Accept,OData-Version,Content-Type,If-Match,Prefer"

// schreibNamen ist die Menge von SPEC-116 Nr. 5.
func schreibNamen() []string {
	return []string{"X-HTTP-Method", "X-HTTP-Method-Override", "X-Method-Override"}
}

// schreibGesehen ist eine Anfrage, wie der Fake sie empfing.
type schreibGesehen struct {
	methode, pfad string
	header        http.Header
	body          []byte
}

type schreibUpstream struct {
	srv     *httptest.Server
	mu      sync.Mutex
	gesehen []schreibGesehen
}

// neuerSchreibUpstream beantwortet `$metadata` mit schreibCSDL. Jede andere Anfrage hält er fest; der Status hängt an Methode und
// Werten der drei Header (schreibStatus). Ein `GET` erhält die Entity mit dem Schlüssel aus dem Pfad; jede andere Anfrage einen
// Body mit der laufenden Nummer und dem, was der Fake sah, ein `POST` ohne die drei dazu den Body der Anfrage unter `eingang`
// (wie ein Dienst, der die angelegte Entity zurückgibt). `DELETE` erhält keinen Body.
func neuerSchreibUpstream(t *testing.T) *schreibUpstream {
	t.Helper()
	u := &schreibUpstream{}
	u.srv = httptest.NewServer(http.HandlerFunc(u.antworte))
	t.Cleanup(u.srv.Close)
	return u
}

func (u *schreibUpstream) antworte(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	if strings.HasSuffix(r.URL.Path, "/$metadata") {
		w.Header().Set("Content-Type", "application/xml")
		_, _ = io.WriteString(w, schreibCSDL)
		return
	}
	u.mu.Lock()
	u.gesehen = append(u.gesehen, schreibGesehen{methode: r.Method, pfad: r.URL.Path, header: r.Header.Clone(), body: body})
	nr := len(u.gesehen)
	u.mu.Unlock()
	tunnel := schreibTunnel(r.Header)
	status := schreibStatus(r.Method, tunnel)
	if status == http.StatusNoContent {
		w.WriteHeader(status)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if r.Method == http.MethodGet {
		// Ein GET liest die Entity mit dem Schlüssel aus dem Pfad, damit der Import sie lesen kann; der Pfad unterscheidet die Fälle.
		id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/odata/Satz('"), "')")
		_, _ = fmt.Fprintf(w, `{"@odata.context":%q,"Id":%q,"Ziel":"lesen"}`, u.srv.URL+"/odata/$metadata#Satz/$entity", id)
		return
	}
	text := fmt.Sprintf(`{"nr":%d,"gesehen":%q`, nr, r.Method+" "+tunnel)
	if r.Method == http.MethodPost && tunnel == "" && len(body) > 0 {
		text += `,"eingang":` + string(body)
	}
	_, _ = io.WriteString(w, text+"}")
}

// schreibTunnel nennt die Werte der drei Header in der Folge der Namen, getrennt durch `|`.
func schreibTunnel(h http.Header) string {
	var werte []string
	for _, n := range schreibNamen() {
		werte = append(werte, h.Values(n)...)
	}
	return strings.Join(werte, "|")
}

// schreibStatus: Insert 201, getunneltes MERGE 200, getunneltes PUT 202, DELETE 204, sonst 200.
func schreibStatus(methode, tunnel string) int {
	switch {
	case methode == http.MethodDelete:
		return http.StatusNoContent
	case methode == http.MethodPost && tunnel == "":
		return http.StatusCreated
	case methode == http.MethodPost && tunnel == "PUT":
		return http.StatusAccepted
	}
	return http.StatusOK
}

// letzte liefert die zuletzt empfangene Anfrage und die Zahl aller.
func (u *schreibUpstream) letzte() (schreibGesehen, int) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if len(u.gesehen) == 0 {
		return schreibGesehen{}, 0
	}
	return u.gesehen[len(u.gesehen)-1], len(u.gesehen)
}

// schreibFall ist eine Anfrage des Clients; header geht mit den Namen so, wie sie dastehen, auf die Leitung.
type schreibFall struct {
	name, methode, pfad string
	header              map[string][]string
	body                string
}

// schreibSende schickt f über c, mit den Headern zusatz.
func schreibSende(c *client, f schreibFall, zusatz map[string]string) antwort {
	c.t.Helper()
	var body io.Reader = http.NoBody
	if f.body != "" {
		body = strings.NewReader(f.body)
	}
	req, err := http.NewRequest(f.methode, c.basis+f.pfad, body)
	if err != nil {
		c.t.Fatal(err)
	}
	for n, w := range f.header {
		req.Header[n] = slices.Clone(w)
	}
	if f.body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", acceptJSON)
	for n, w := range zusatz {
		req.Header.Set(n, w)
	}
	resp, err := c.c.Do(req)
	if err != nil {
		c.t.Fatalf("%s: %v", f.name, err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		c.t.Fatalf("%s: Body: %v", f.name, err)
	}
	return antwort{status: resp.StatusCode, header: resp.Header, body: b}
}

// schreibAufnahme fährt einen Recorder auf ein neues Datenverzeichnis hoch, ruft `$metadata` ab und schickt die Fälle; er
// liefert das Verzeichnis, den Handle und die Antworten.
func schreibAufnahme(ctx context.Context, t *testing.T, u *schreibUpstream, faelle []schreibFall, env ...string) (string, *bootstrap.Handle, []antwort) {
	t.Helper()
	dir := t.TempDir()
	rec := hochgefahren(ctx, t, konfig(t, "record", dir, u.srv.URL+"/odata", env...))
	c := neuerClient(t, rec.Adresse())
	if w := c.hole(anfrage{"/odata/$metadata", acceptXML}, nil); w.status != http.StatusOK {
		t.Fatalf("$metadata: %d %s", w.status, w.body)
	}
	var aufgenommen []antwort
	for _, f := range faelle {
		aufgenommen = append(aufgenommen, schreibSende(c, f, nil))
	}
	return dir, rec, aufgenommen
}

// schreibAbschluss beendet die Session von rec, importiert sie, legt einen Workspace an und fährt rec herunter.
func schreibAbschluss(ctx context.Context, t *testing.T, rec *bootstrap.Handle) (sitzung, workspace string) {
	t.Helper()
	sitzung = ersteSitzung(ctx, t, rec)
	if _, err := rec.Sessions().Beenden(ctx, sitzung); err != nil {
		t.Fatalf("Beenden: %v", err)
	}
	hash := sha256.Sum256([]byte(schreibCSDL))
	erg, err := rec.Import().Import(ctx, inbound.ImportAnfrage{
		ImportID: "schreib-import", ServiceID: serviceID, SourceSessionIDs: []string{sitzung}, MetadataHash: "sha256:" + hex.EncodeToString(hash[:]),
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
	return sitzung, ws.ID
}

// schreibAbspieler fährt einen Replay auf dir hoch; spiele schickt ihm einen Fall unter der Replay-Session replay. Der Aufrufer
// fährt den Handle herunter.
func schreibAbspieler(ctx context.Context, t *testing.T, dir, upstream, sitzung, ws, replay string, env ...string) (*bootstrap.Handle, func(schreibFall) antwort) {
	t.Helper()
	rep := hochgefahren(ctx, t, konfig(t, "replay", dir, upstream, env...))
	c := neuerClient(t, rep.Adresse())
	return rep, func(f schreibFall) antwort {
		return schreibSende(c, f, map[string]string{
			"X-Recorder-Workspace": ws, "X-Recorder-Recording-Session": sitzung, "X-Recorder-Replay-Session": replay})
	}
}

// schreibGleich verlangt Status und Body der Aufnahme.
func schreibGleich(t *testing.T, wo string, aufnahme, wieder antwort) {
	t.Helper()
	if wieder.status != aufnahme.status || string(wieder.body) != string(aufnahme.body) {
		t.Errorf("%s: abgespielt %d %s, aufgenommen %d %s", wo, wieder.status, wieder.body, aufnahme.status, aufnahme.body)
	}
}

// schreibNichtGefunden verlangt 404 mit ODR-E5001.
func schreibNichtGefunden(t *testing.T, wo string, w antwort) {
	t.Helper()
	if w.status != http.StatusNotFound || !strings.Contains(string(w.body), "ODR-E5001") {
		t.Errorf("%s: %d %s, erwartet 404 ODR-E5001", wo, w.status, w.body)
	}
}

// TestSchreibWeiterleitung fängt R6 (SPEC-121 Nr. 4): `record` reicht jeden der drei Header mit seinen Werten in ihrer Folge an
// den Upstream, an einem `POST` mit leerem Body und an einem `GET`; die Methode bleibt die des Requests. Je Name vier Fälle: ein
// Wert in Kleinschreibung des Namens, zwei Wertzeilen (`merge`, `FOO`), ein leerer Wert, `DELETE` an `GET` (12 Fälle).
func TestSchreibWeiterleitung(t *testing.T) {
	ctx := context.Background()
	u := neuerSchreibUpstream(t)
	rec := hochgefahren(ctx, t, konfig(t, "record", t.TempDir(), u.srv.URL+"/odata"))
	c := neuerClient(t, rec.Adresse())
	n := 0
	for _, name := range schreibNamen() {
		for _, f := range []struct {
			methode, schreibweise string
			werte                 []string
		}{
			{http.MethodPost, strings.ToLower(name), []string{"MERGE"}},
			{http.MethodPost, name, []string{"merge", "FOO"}},
			{http.MethodPost, name, []string{""}},
			{http.MethodGet, name, []string{"DELETE"}},
		} {
			fall := schreibFall{name: name + " " + f.methode, methode: f.methode, pfad: "/odata/Satz('w')",
				header: map[string][]string{f.schreibweise: f.werte}}
			if w := schreibSende(c, fall, nil); w.status/100 != 2 {
				t.Errorf("%s %v: %d %s", fall.name, f.werte, w.status, w.body)
			}
			g, _ := u.letzte()
			if g.methode != f.methode || g.pfad != "/odata/Satz('w')" || len(g.body) != 0 {
				t.Errorf("%s %v: am Upstream %s %s mit %d Bytes", fall.name, f.werte, g.methode, g.pfad, len(g.body))
			}
			for _, andere := range schreibNamen() {
				soll := []string(nil)
				if andere == name {
					soll = f.werte
				}
				if got := g.header.Values(andere); !slices.Equal(got, soll) {
					t.Errorf("%s %v: %s am Upstream %q, erwartet %q", fall.name, f.werte, andere, got, soll)
				}
			}
			n++
		}
	}
	if n != 12 {
		t.Errorf("%d Fälle, erwartet 12", n)
	}
}

// schreibRundlaufFaelle: Insert, je Name ein getunneltes `MERGE` und ein getunneltes `PUT` mit gleicher Adresse und gleichem
// Body (6), `PUT`, `DELETE` und Upsert (`PATCH` an eine neue Entity).
func schreibRundlaufFaelle() []schreibFall {
	faelle := []schreibFall{{name: "Insert", methode: http.MethodPost, pfad: "/odata/Satz", body: `{"Id":"n1","Ziel":"neu"}`}}
	for i, n := range schreibNamen() {
		pfad := fmt.Sprintf("/odata/Satz('t%d')", i)
		for _, wert := range []string{"MERGE", "PUT"} {
			faelle = append(faelle, schreibFall{name: wert + " über " + n, methode: http.MethodPost, pfad: pfad,
				header: map[string][]string{n: {wert}}, body: `{"Ziel":"gleich"}`})
		}
	}
	return append(faelle,
		schreibFall{name: "PUT", methode: http.MethodPut, pfad: "/odata/Satz('t0')", body: `{"Ziel":"gleich"}`},
		schreibFall{name: "DELETE", methode: http.MethodDelete, pfad: "/odata/Satz('t0')"},
		schreibFall{name: "Upsert", methode: http.MethodPatch, pfad: "/odata/Satz('u1')", body: `{"Ziel":"upsert"}`},
	)
}

// TestSchreibRundlauf fängt R7 (LH-FA-04, LH-QA-02): aufgezeichnet unter der Vorgabe, Upstream gestoppt, abgespielt in
// umgekehrter Folge der Aufnahme, damit `sequential` gleiche Keys nicht in der Folge der Aufnahme verdeckt; jede Anfrage erhält
// Status und Body ihrer Aufnahme, auch die zwei getunnelten mit gleicher Adresse und gleichem Body je Name.
func TestSchreibRundlauf(t *testing.T) {
	ctx := context.Background()
	u := neuerSchreibUpstream(t)
	faelle := schreibRundlaufFaelle()
	dir, rec, aufgenommen := schreibAufnahme(ctx, t, u, faelle)
	soll := []int{201, 200, 202, 200, 202, 200, 202, 200, 204, 200}
	if len(faelle) != len(soll) {
		t.Fatalf("%d Fälle, erwartet %d", len(faelle), len(soll))
	}
	for i, a := range aufgenommen {
		if a.status != soll[i] {
			t.Errorf("Aufnahme %s: %d %s, erwartet %d", faelle[i].name, a.status, a.body, soll[i])
		}
	}
	sitzung, ws := schreibAbschluss(ctx, t, rec)
	_, vorher := u.letzte()
	u.srv.Close()
	rep, spiele := schreibAbspieler(ctx, t, dir, u.srv.URL+"/odata", sitzung, ws, "schreib-rundlauf")
	for i := len(faelle) - 1; i >= 0; i-- {
		schreibGleich(t, faelle[i].name, aufgenommen[i], spiele(faelle[i]))
	}
	if err := rep.Herunterfahren(ctx); err != nil {
		t.Fatalf("Herunterfahren(replay): %v", err)
	}
	if _, nachher := u.letzte(); nachher != vorher {
		t.Errorf("der Upstream erhielt beim Abspielen %d Anfragen", nachher-vorher)
	}
}

// TestSchreibAeltereAufzeichnung fängt R8 (SPEC-116 Nr. 5, Folge): aufgezeichnet mit den fünf Namen ohne die drei, abgespielt
// zuerst unter der Vorgabe, dann mit den fünf Namen (schreibListenLauf).
func TestSchreibAeltereAufzeichnung(t *testing.T) {
	schreibListenLauf(t, []string{"MATCH_VARY_HEADERS=" + schreibFuenf}, nil)
}

// TestSchreibGemischterBestand fängt R8, gemischter Bestand (SPEC-116 Nr. 5, Folge im Betrieb): aufgezeichnet unter der Vorgabe,
// abgespielt zuerst mit den fünf Namen, dann unter der Vorgabe (schreibListenLauf). Der Key des Austauschs bleibt der der Aufnahme.
func TestSchreibGemischterBestand(t *testing.T) {
	schreibListenLauf(t, nil, []string{"MATCH_VARY_HEADERS=" + schreibFuenf})
}

// schreibListenLauf zeichnet mit den Zeilen eigen auf und spielt zweimal ab, je in eigener Replay-Session und eigenem Prozess:
// mit den Zeilen fremd finden Insert und DELETE ohne die drei, jede Anfrage mit einem der drei ist ODR-E5001 (je Name die Werte
// `MERGE`, `merge`, leer, `FOO`, zwei Wertzeilen in Kleinschreibung des Namens und `DELETE` an `GET`, 18 Fälle); mit den Zeilen
// eigen, der Liste der Aufnahme, findet jede Anfrage ihren Austausch.
func schreibListenLauf(t *testing.T, eigen, fremd []string) {
	t.Helper()
	ctx := context.Background()
	u := neuerSchreibUpstream(t)
	ohne := []schreibFall{
		{name: "Insert", methode: http.MethodPost, pfad: "/odata/Satz", body: `{"Id":"a1","Ziel":"alt"}`},
		{name: "DELETE", methode: http.MethodDelete, pfad: "/odata/Satz('d1')"},
	}
	var mit []schreibFall
	for i, n := range schreibNamen() {
		for j, w := range []struct {
			schreibweise string
			werte        []string
		}{{n, []string{"MERGE"}}, {n, []string{"merge"}}, {n, []string{""}}, {n, []string{"FOO"}}, {strings.ToLower(n), []string{"MERGE", "PUT"}}} {
			mit = append(mit, schreibFall{name: fmt.Sprintf("%s %q", w.schreibweise, w.werte), methode: http.MethodPost,
				pfad: fmt.Sprintf("/odata/Satz('a%d%d')", i, j), header: map[string][]string{w.schreibweise: w.werte}, body: `{"Ziel":"alt"}`})
		}
		mit = append(mit, schreibFall{name: n + " an GET", methode: http.MethodGet, pfad: fmt.Sprintf("/odata/Satz('g%d')", i),
			header: map[string][]string{n: {"DELETE"}}})
	}
	if len(mit) != 18 {
		t.Fatalf("%d Fälle mit den drei, erwartet 18", len(mit))
	}
	faelle := slices.Concat(ohne, mit)
	dir, rec, aufgenommen := schreibAufnahme(ctx, t, u, faelle, eigen...)
	sitzung, ws := schreibAbschluss(ctx, t, rec)
	u.srv.Close()

	rep, spiele := schreibAbspieler(ctx, t, dir, u.srv.URL+"/odata", sitzung, ws, "schreib-fremd", fremd...)
	for i, f := range faelle {
		if i < len(ohne) {
			schreibGleich(t, fmt.Sprintf("Liste %q, %s", fremd, f.name), aufgenommen[i], spiele(f))
			continue
		}
		schreibNichtGefunden(t, fmt.Sprintf("Liste %q, %s", fremd, f.name), spiele(f))
	}
	if err := rep.Herunterfahren(ctx); err != nil {
		t.Fatalf("Herunterfahren(replay): %v", err)
	}

	rep, spiele = schreibAbspieler(ctx, t, dir, u.srv.URL+"/odata", sitzung, ws, "schreib-eigen", eigen...)
	for i, f := range faelle {
		schreibGleich(t, fmt.Sprintf("Liste %q, %s", eigen, f.name), aufgenommen[i], spiele(f))
	}
	if err := rep.Herunterfahren(ctx); err != nil {
		t.Fatalf("Herunterfahren(replay): %v", err)
	}
}

// TestSchreibKennwort fängt R9 (LH-FA-14.a, SPEC-117): `password` im Body von Insert und Upsert steht in keiner Datei des
// Datenverzeichnisses (Rohbytes jeder Datei, auch Datenbank, -wal und Blobs). Die Antwort auf Insert wiederholt das Kennwort und
// ist geschwärzt: ohne REPLAY_REDACTED_BODIES ODR-E5008, mit dem Schalter abgespielt mit dem Marker; die Antwort auf Upsert ist
// nicht geschwärzt und spielt ab. Eine Anfrage mit anderem Kennwort findet denselben Austausch (SPEC-116 Nr. 8).
func TestSchreibKennwort(t *testing.T) {
	ctx := context.Background()
	const eins, zwei, drei, offen = "SCHREIB-KENNWORT-EINS", "SCHREIB-KENNWORT-ZWEI", "SCHREIB-KENNWORT-DREI", "SCHREIB-OFFEN"
	insert := func(k string) schreibFall {
		return schreibFall{name: "Insert", methode: http.MethodPost, pfad: "/odata/Satz", body: `{"Id":"k1","password":"` + k + `","Ziel":"` + offen + `"}`}
	}
	upsert := func(k string) schreibFall {
		return schreibFall{name: "Upsert", methode: http.MethodPatch, pfad: "/odata/Satz('k2')", body: `{"password":"` + k + `","Ziel":"` + offen + `"}`}
	}
	u := neuerSchreibUpstream(t)
	dir, rec, aufgenommen := schreibAufnahme(ctx, t, u, []schreibFall{insert(eins), upsert(zwei)})
	if aufgenommen[0].status != http.StatusCreated || !strings.Contains(string(aufgenommen[0].body), eins) {
		t.Fatalf("Insert beim Aufzeichnen: %d %s, erwartet 201 mit dem Kennwort", aufgenommen[0].status, aufgenommen[0].body)
	}
	sitzung, ws := schreibAbschluss(ctx, t, rec)
	u.srv.Close()
	if _, funde := durchsuche(t, dir, []string{eins, zwei}); len(funde) != 0 {
		t.Errorf("Kennwort im Datenverzeichnis: %v", funde)
	}
	_, funde := durchsuche(t, dir, []string{offen, model.Marker})
	gefunden := map[string]bool{}
	for _, f := range funde {
		gefunden[f.geheimnis] = true
	}
	if !gefunden[offen] || !gefunden[model.Marker] {
		t.Errorf("die Suche sieht die Bodies nicht: %v", funde)
	}

	rep, spiele := schreibAbspieler(ctx, t, dir, u.srv.URL+"/odata", sitzung, ws, "schreib-ohne")
	if w := spiele(insert(eins)); w.status != 422 || !strings.Contains(string(w.body), "ODR-E5008") {
		t.Errorf("Insert ohne REPLAY_REDACTED_BODIES: %d %s, erwartet 422 ODR-E5008", w.status, w.body)
	}
	w := spiele(upsert(drei))
	schreibGleich(t, "Upsert mit anderem Kennwort", aufgenommen[1], w)
	if w.header.Get("X-Recorder-Match-Redacted") != "true" {
		t.Errorf("Upsert: X-Recorder-Match-Redacted %q", w.header.Get("X-Recorder-Match-Redacted"))
	}
	if err := rep.Herunterfahren(ctx); err != nil {
		t.Fatalf("Herunterfahren(replay): %v", err)
	}

	rep, spiele = schreibAbspieler(ctx, t, dir, u.srv.URL+"/odata", sitzung, ws, "schreib-mit", "REPLAY_REDACTED_BODIES=true")
	soll := antwort{status: http.StatusCreated, body: []byte(strings.ReplaceAll(string(aufgenommen[0].body), eins, model.Marker))}
	schreibGleich(t, "Insert mit REPLAY_REDACTED_BODIES und anderem Kennwort", soll, spiele(insert(drei)))
	if err := rep.Herunterfahren(ctx); err != nil {
		t.Fatalf("Herunterfahren(replay): %v", err)
	}
}
