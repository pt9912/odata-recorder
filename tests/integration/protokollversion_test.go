package integration_test

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/pt9912/odata-recorder/src/bootstrap"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/inbound"
)

// Nachrichten mit einer Protokollversion unter 1.1 am gestarteten Dienst (SPEC-121 Nr. 5, SPEC-120 Nr. 5, SPEC-136 Nr. 4 k,
// LH-QA-04, LH-FA-14). Die Nachricht unter 1.1 schreibt die jeweilige Gegenstelle als rohe Bytes über TCP.

// protoCRLF ist das Zeilenende aus seinen Bytes.
func protoCRLF() string { return string([]byte{0x0d, 0x0a}) }

// protoChunk rahmt die Teile als chunked mit Abschluss.
func protoChunk(teile ...string) string {
	var b strings.Builder
	for _, t := range teile {
		b.WriteString(strconv.FormatInt(int64(len(t)), 16) + protoCRLF() + t + protoCRLF())
	}
	return b.String() + "0" + protoCRLF() + protoCRLF()
}

// protoAntwort ist eine Antwort 200 mit der Version, dem Typ und den Zeilen weitere; mitLaenge schreibt Content-Length.
// Ohne Länge endet der Body mit dem Schließen der Verbindung.
func protoAntwort(version, typ, body string, mitLaenge bool, weitere ...string) string {
	kopf := append([]string{"HTTP/" + version + " 200 OK", "Content-Type: " + typ}, weitere...)
	if mitLaenge {
		kopf = append(kopf, "Content-Length: "+strconv.Itoa(len(body)))
	}
	return strings.Join(kopf, protoCRLF()) + protoCRLF() + protoCRLF() + body
}

// protoWiedergabe beendet die erste Session von rec, die wegen der verworfenen Bodies `incomplete` ist, prüft mit abgelegt
// den Bestand, importiert die Session, legt einen Workspace an, fährt rec herunter und liefert den Namen der Session und des
// Workspace. Der Bestand steht vor dem Import: so nennt ein fehlender oder ein verbotener Eintrag den Grund auch dann, wenn
// der Import scheitert.
func protoWiedergabe(ctx context.Context, t *testing.T, rec *bootstrap.Handle, abgelegt func()) (sitzung, workspace string) {
	t.Helper()
	sitzung = ersteSitzung(ctx, t, rec)
	s, err := rec.Sessions().Beenden(ctx, sitzung)
	if err != nil {
		t.Fatalf("Beenden: %v", err)
	}
	if s.Status != model.SessionIncomplete {
		t.Errorf("Beenden: Status %s, erwartet incomplete", s.Status)
	}
	abgelegt()
	erg, err := protoImport(ctx, rec, sitzung)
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

// protoImport importiert die Session mit dem Hash von linkCSDL.
func protoImport(ctx context.Context, h *bootstrap.Handle, sitzung string) (inbound.ImportErgebnis, error) {
	hash := sha256.Sum256([]byte(linkCSDL))
	return h.Import().Import(ctx, inbound.ImportAnfrage{
		ImportID: "proto-import", ServiceID: serviceID, SourceSessionIDs: []string{sitzung},
		MetadataHash: "sha256:" + hex.EncodeToString(hash[:]),
	})
}

// protoRoh sendet eine Anfrage mit der Version, den Zeilen weitere und body über TCP und liest die Antwort; nennt weitere
// kein Connection, steht `Connection: close` in der Anfrage.
func protoRoh(t *testing.T, adresse, version, methode, pfad, body string, weitere ...string) antwort {
	t.Helper()
	c, err := net.Dial("tcp", adresse)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	_ = c.SetDeadline(time.Now().Add(20 * time.Second))
	kopf := append([]string{methode + " " + pfad + " HTTP/" + version, "Host: h"}, weitere...)
	if !slices.ContainsFunc(weitere, func(z string) bool { return strings.HasPrefix(z, "Connection:") }) {
		kopf = append(kopf, "Connection: close")
	}
	if _, err := io.WriteString(c, strings.Join(kopf, protoCRLF())+protoCRLF()+protoCRLF()+body); err != nil {
		t.Fatal(err)
	}
	resp, err := http.ReadResponse(bufio.NewReader(c), &http.Request{Method: methode})
	if err != nil {
		t.Fatalf("%s %s: %v", methode, pfad, err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("%s %s: Body: %v", methode, pfad, err)
	}
	return antwort{status: resp.StatusCode, header: resp.Header, body: b}
}

// protoSuche verlangt: kein Eintrag aus verboten steht in einer Datei unter dir, jeder aus kontrollen steht in einer.
func protoSuche(t *testing.T, dir string, verboten, kontrollen []string) {
	t.Helper()
	_, funde := durchsuche(t, dir, append(append([]string{}, verboten...), kontrollen...))
	gefunden := map[string][]string{}
	for _, f := range funde {
		gefunden[f.geheimnis] = append(gefunden[f.geheimnis], f.datei)
	}
	for _, v := range verboten {
		if len(gefunden[v]) != 0 {
			t.Errorf("%q steht in DATA_DIR: %v", v, gefunden[v])
		}
	}
	for _, k := range kontrollen {
		if len(gefunden[k]) == 0 {
			t.Errorf("Kontrolle %q steht nicht in DATA_DIR", k)
		}
	}
}

// protoFall ist eine Antwort des Upstreams unter pfad: was er schreibt, was der Client erhält und was unter DATA_DIR nicht
// stehen darf.
type protoFall struct {
	name, version, body string
	zeilen              []string
	mitLaenge           bool
	client              string
	verboten            []string
}

// protoFaelle sind die Antworten unter 1.1, je ein `$value`; verboten sind die Bytes ihres Bodys, an denen die Suche unter
// DATA_DIR ihn erkennt.
func protoFaelle() []protoFall {
	// gepackt ist `?m=!!` in zlib (TestRahmungMitLeerzeichenAmEnde belegt die Bytes); die Bytes sind gültiges UTF-8.
	gepackt := string([]byte{0x78, 0xda, 0xb3, 0xcf, 0xb5, 0x55, 0x54, 0x04, 0x00, 0x04, 0x0e, 0x01, 0x2c})
	const te = "Transfer-Encoding: chunked"
	// Der Rahmen zerteilt den Namen access_token und den Wert.
	v11 := protoChunk("https://h.example/cb?acces", "s_token=CANARY-PV-VORN", "HINTEN-PV")
	roh := func(name, marke string, mitLaenge bool, zeilen ...string) protoFall {
		return protoFall{name: name, version: "1.0", body: marke, zeilen: zeilen, mitLaenge: mitLaenge, client: marke,
			verboten: []string{marke}}
	}
	gerahmt := func(name, version, marke string, mitLaenge bool, zeilen ...string) protoFall {
		b := protoChunk(marke)
		return protoFall{name: name, version: version, body: b, zeilen: zeilen, mitLaenge: mitLaenge, client: b,
			verboten: []string{marke}}
	}
	faelle := []protoFall{
		{name: "chunked bis Verbindungsende, Name zerteilt", version: "1.0", body: v11, zeilen: []string{te}, client: v11,
			verboten: []string{"CANARY-PV-VORN", "HINTEN-PV", "cb?acces" + protoCRLF()}},
		gerahmt("chunked mit Content-Length", "1.0", "CANARY-PV-LAENGE", true, te),
		roh("ohne Zeile, mit Content-Length", "CANARY-PV-OHNE-LAENGE", true),
		roh("ohne Zeile, bis Verbindungsende", "CANARY-PV-OHNE-ENDE", false),
		roh("gzip, gepackte Bytes", gepackt, false, "Transfer-Encoding: gzip"),
		roh("identity", "CANARY-PV-IDENTITY", false, "Transfer-Encoding: identity"),
		roh("unbekannter Wert", "CANARY-PV-UNBEKANNT", false, "Transfer-Encoding: x-unbekannt"),
		roh("leerer Wert", "CANARY-PV-LEERWERT", false, "Transfer-Encoding: "),
		gerahmt("zwei Zeilen", "1.0", "CANARY-PV-ZWEI", false, te, "Transfer-Encoding: gzip"),
		gerahmt("Kleinschreibung", "1.0", "CANARY-PV-KLEIN", false, "transfer-encoding: chunked"),
		gerahmt("keep-alive mit Content-Length", "1.0", "CANARY-PV-KEEP-LAENGE", true, te, "Connection: keep-alive"),
		gerahmt("keep-alive bis Verbindungsende", "1.0", "CANARY-PV-KEEP-ENDE", false, te, "Connection: keep-alive"),
		gerahmt("Version 0.9", "0.9", "CANARY-PV-V09", false, te),
		// Bei HTTP/0.0 wendet `net/http` chunked an; verworfen wird auch dort.
		{name: "Version 0.0", version: "0.0", body: protoChunk("CANARY-PV-V00"), zeilen: []string{te}, client: "CANARY-PV-V00",
			verboten: []string{"CANARY-PV-V00"}},
	}
	return faelle
}

// TestProtokollversionAntwort (SPEC-121 Nr. 5, Protokollversion unter 1.1): kein Byte eines Bodys unter 1.1 steht in
// DATA_DIR, der Client erhält die Bytes wie ohne die Regel, das Abspielen ist ODR-E5008; ab 1.1 wird chunked entrahmt und
// gespeichert.
func TestProtokollversionAntwort(t *testing.T) {
	ctx := context.Background()
	faelle := protoFaelle()
	if len(faelle) != 14 {
		t.Fatalf("%d Fälle, erwartet 14", len(faelle))
	}
	pfadVon := func(i int) string { return "/odata/Products(" + strconv.Itoa(10+i) + ")/Name/$value" }
	const (
		kontrolleNamen = "/odata/Products(1)/Name/$value"
		kontrolleRahma = "/odata/Products(2)/Name/$value"
	)
	antworten := map[string]string{
		"/odata/$metadata": rohAntwort("application/xml", linkCSDL),
		// Dieselbe Antwort wie der erste Fall, als HTTP/1.1.
		kontrolleNamen: protoAntwort("1.1", acceptText, faelle[0].body, false, "Transfer-Encoding: chunked", "Connection: close"),
		kontrolleRahma: protoAntwort("1.1", acceptText, protoChunk("ENTRAHMT-", "PV-KONTROLLE"), false,
			"Transfer-Encoding: chunked", "Connection: close"),
	}
	for i, f := range faelle {
		antworten[pfadVon(i)] = protoAntwort(f.version, acceptText, f.body, f.mitLaenge,
			append([]string{"X-Angelegt: ANGELEGT-" + strconv.Itoa(i) + "-X"}, f.zeilen...)...)
	}
	basis := rohUpstream(t, func(pfad string) string { return antworten[pfad] })

	dir := t.TempDir()
	rec := hochgefahren(ctx, t, konfig(t, "record", dir, basis+"/odata"))
	rc := neuerClient(t, rec.Adresse())
	rc.hole(anfrage{"/odata/$metadata", acceptXML}, nil)
	var kontrollen, verboten []string
	for i, f := range faelle {
		w := rc.hole(anfrage{pfadVon(i), acceptText}, nil)
		if w.status != 200 || string(w.body) != f.client || w.header.Get("X-Angelegt") == "" {
			t.Errorf("%s: record %d %q %v, erwartet %q", f.name, w.status, w.body, w.header, f.client)
		}
		kontrollen = append(kontrollen, "ANGELEGT-"+strconv.Itoa(i)+"-X")
		verboten = append(verboten, f.verboten...)
	}
	for pfad, soll := range map[string]string{
		kontrolleNamen: "https://h.example/cb?access_token=CANARY-PV-VORNHINTEN-PV", kontrolleRahma: "ENTRAHMT-PV-KONTROLLE",
	} {
		if w := rc.hole(anfrage{pfad, acceptText}, nil); w.status != 200 || string(w.body) != soll {
			t.Errorf("%s: record %d %q, erwartet %q", pfad, w.status, w.body, soll)
		}
	}
	// Kontrollen: die Exchanges unter 1.1 sind angelegt; als 1.1 ist entrahmt gespeichert und redigiert.
	sitzung, ws := protoWiedergabe(ctx, t, rec, func() {
		protoSuche(t, dir, verboten, append(kontrollen, "ENTRAHMT-PV-KONTROLLE", "cb?access_token="+model.Marker))
	})

	for _, mitRedigiertem := range []string{"false", "true"} {
		rep := hochgefahren(ctx, t, konfig(t, "replay", dir, basis+"/odata", "REPLAY_REDACTED_BODIES="+mitRedigiertem))
		c := neuerClient(t, rep.Adresse())
		z := map[string]string{"X-Recorder-Workspace": ws, "X-Recorder-Recording-Session": sitzung,
			"X-Recorder-Replay-Session": "rep-proto-" + mitRedigiertem}
		for i, f := range faelle {
			nichtAbspielbar(t, "replay "+mitRedigiertem+", "+f.name, c.hole(anfrage{pfadVon(i), acceptText}, z))
		}
		if w := c.hole(anfrage{kontrolleRahma, acceptText}, z); w.status != 200 || string(w.body) != "ENTRAHMT-PV-KONTROLLE" {
			t.Errorf("replay %s, Kontrolle ab 1.1: %d %q", mitRedigiertem, w.status, w.body)
		}
		if err := rep.Herunterfahren(ctx); err != nil {
			t.Fatalf("Herunterfahren(replay): %v", err)
		}
	}
}

// protoDienst ist ein Upstream mit HTTP/1.1, der den Body jeder Anfrage je Pfad festhält.
func protoDienst(t *testing.T) (basis string, gesehen func(pfad string) string) {
	t.Helper()
	var (
		mu     sync.Mutex
		bodies = map[string]string{}
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("Upstream: %v", err)
		}
		mu.Lock()
		bodies[r.URL.Path] = string(b)
		mu.Unlock()
		if r.URL.Path == "/odata/$metadata" {
			w.Header().Set("Content-Type", acceptXML)
			_, _ = io.WriteString(w, linkCSDL)
			return
		}
		w.Header().Set("Content-Type", acceptJSON)
		_, _ = io.WriteString(w, `{"ok":true}`)
	}))
	t.Cleanup(srv.Close)
	return srv.URL, func(pfad string) string {
		mu.Lock()
		defer mu.Unlock()
		return bodies[pfad]
	}
}

// TestProtokollversionAnfrage (SPEC-121 Nr. 5, SPEC-136 Nr. 4 k): der Body einer Anfrage mit HTTP/1.0 steht nicht in
// DATA_DIR, auch mit `Connection: keep-alive`, und geht unverändert zum Upstream; sie hat keinen Match-Key (ODR-E5001). Mit
// HTTP/1.1 wird chunked entrahmt, gespeichert und abgespielt, auch an einen Client mit HTTP/1.0.
func TestProtokollversionAnfrage(t *testing.T) {
	ctx := context.Background()
	basis, gesehen := protoDienst(t)
	typ := []string{"Content-Type: " + acceptJSON, "Accept: " + acceptJSON}
	mitLaenge := func(body string, mehr ...string) []string {
		return append(append([]string{"Content-Length: " + strconv.Itoa(len(body))}, typ...), mehr...)
	}
	const chunked = "Transfer-Encoding: chunked"
	// Unter 1.0 mit Länge sind die Rahmen Teil des Bodys; der Rahmen zerteilt den Namen access_token.
	gerahmt := protoChunk("https://h.example/cb?acces", "s_token=CANARY-PV-ANFRAGE-RAHMEN")
	klar := `{"note":"CANARY-PV-ANFRAGE-LAENGE"}`
	offen := `{"note":"CANARY-PV-ANFRAGE-KEEP-ALIVE"}`
	entrahmt := protoChunk(`{"note":"ENTRAHMT-`, `PV-ANFRAGE"}`)
	kontrolle := `{"note":"PV-KONTROLLE-LAENGE"}`

	dir := t.TempDir()
	rec := hochgefahren(ctx, t, konfig(t, "record", dir, basis+"/odata"))
	neuerClient(t, rec.Adresse()).hole(anfrage{"/odata/$metadata", acceptXML}, nil)
	for _, f := range []struct {
		version, pfad, body, upstream string
		zeilen                        []string
	}{
		{"1.0", "/odata/Rahmen", gerahmt, gerahmt, mitLaenge(gerahmt, chunked)},
		{"1.0", "/odata/Laenge", klar, klar, mitLaenge(klar)},
		{"1.0", "/odata/KeepAlive", offen, offen, mitLaenge(offen, "Connection: keep-alive")},
		{"1.1", "/odata/Entrahmt", entrahmt, `{"note":"ENTRAHMT-PV-ANFRAGE"}`, append([]string{chunked}, typ...)},
		{"1.1", "/odata/Kontrolle", kontrolle, kontrolle, mitLaenge(kontrolle)},
	} {
		w := protoRoh(t, rec.Adresse(), f.version, "POST", f.pfad, f.body, f.zeilen...)
		if w.status != 200 || string(w.body) != `{"ok":true}` || gesehen(f.pfad) != f.upstream {
			t.Errorf("%s: record %d %q, Upstream sah %q, erwartet %q", f.pfad, w.status, w.body, gesehen(f.pfad), f.upstream)
		}
	}
	sitzung, ws := protoWiedergabe(ctx, t, rec, func() {
		protoSuche(t, dir, []string{"CANARY-PV-ANFRAGE", "cb?acces" + protoCRLF()},
			[]string{"/Rahmen", "/Laenge", "/KeepAlive", "ENTRAHMT-PV-ANFRAGE", "PV-KONTROLLE-LAENGE"})
	})

	rep := hochgefahren(ctx, t, konfig(t, "replay", dir, basis+"/odata"))
	z := []string{"X-Recorder-Workspace: " + ws, "X-Recorder-Recording-Session: " + sitzung,
		"X-Recorder-Replay-Session: rep-proto-anfrage"}
	for _, f := range []struct {
		pfad, body, code string
		status           int
	}{
		{"/odata/Rahmen", gerahmt, "ODR-E5001", 404},
		{"/odata/Laenge", klar, "ODR-E5001", 404},
		// Ohne Match-Key passt auch dieselbe Anfrage ohne Body nicht.
		{"/odata/Laenge", "", "ODR-E5001", 404},
		{"/odata/KeepAlive", offen, "ODR-E5001", 404},
		{"/odata/Entrahmt", `{"note":"ENTRAHMT-PV-ANFRAGE"}`, "", 200},
		{"/odata/Kontrolle", kontrolle, "", 200},
	} {
		w := protoRoh(t, rep.Adresse(), "1.1", "POST", f.pfad, f.body, append(mitLaenge(f.body), z...)...)
		if w.status != f.status || odrCode(w.body) != f.code {
			t.Errorf("replay %s: %d %q, erwartet %d %q", f.pfad, w.status, w.body, f.status, f.code)
		}
	}
	// Eine eigene Replay-Session: ihr Cursor steht am Anfang.
	alt := []string{z[0], z[1], "X-Recorder-Replay-Session: rep-proto-anfrage-10"}
	for pfad, body := range map[string]string{"/odata/Entrahmt": `{"note":"ENTRAHMT-PV-ANFRAGE"}`, "/odata/Kontrolle": kontrolle} {
		w := protoRoh(t, rep.Adresse(), "1.0", "POST", pfad, body, append(mitLaenge(body), alt...)...)
		if w.status != 200 || string(w.body) != `{"ok":true}` {
			t.Errorf("replay %s an HTTP/1.0: %d %q", pfad, w.status, w.body)
		}
	}
}

// TestProtokollversionImport (SPEC-121 Nr. 5, Folge im Betrieb; SPEC-127 Nr. 7): `$metadata`, das allein aus einer Antwort
// mit HTTP/1.0 stammt, ist kein Kandidat; der Import ist ODR-E6004.
func TestProtokollversionImport(t *testing.T) {
	ctx := context.Background()
	basis := rohUpstream(t, func(pfad string) string {
		if strings.HasSuffix(pfad, "/$metadata") {
			return protoAntwort("1.0", acceptXML, linkCSDL, true)
		}
		return rohAntwort(acceptJSON, `{"@odata.context":"$metadata#Links","value":[{"Url":"a"}]}`)
	})
	rec := hochgefahren(ctx, t, konfig(t, "record", t.TempDir(), basis+"/odata"))
	rc := neuerClient(t, rec.Adresse())
	if w := rc.hole(anfrage{"/odata/$metadata", acceptXML}, nil); w.status != 200 || string(w.body) != linkCSDL {
		t.Fatalf("$metadata: %d %q", w.status, w.body)
	}
	rc.hole(anfrage{"/odata/Links", acceptJSON}, nil)
	sitzung := ersteSitzung(ctx, t, rec)
	if _, err := rec.Sessions().Beenden(ctx, sitzung); err != nil {
		t.Fatalf("Beenden: %v", err)
	}
	_, err := protoImport(ctx, rec, sitzung)
	var fe *inbound.Fehler
	if !errors.As(err, &fe) || fe.Code != model.CodeE6004 {
		t.Errorf("Import: %v, erwartet ODR-E6004", err)
	}
}

// TestProtokollversionAusgabe (SPEC-121 Nr. 5 und 12, LH-QA-04): am Start-Befehl in eigenem Prozess meldet das Protokoll je
// verworfener Richtung ODR-E2401 mit encoding, und keine Ausgabe nennt einen Wert der Nachrichten.
func TestProtokollversionAusgabe(t *testing.T) {
	antwortBytes := protoAntwort("1.0", acceptText, protoChunk("CANARY-PV-AUSGABE-ANTWORT"), false,
		"Transfer-Encoding: chunked", "X-Frei: KOPF-AUSGABE-ANTWORT")
	basis := rohUpstream(t, func(string) string { return antwortBytes })
	dir := t.TempDir()
	p := startBefehl(t, "record", dir, basis+"/odata")
	body := `{"note":"CANARY-PV-AUSGABE-ANFRAGE"}`
	w := protoRoh(t, p.adresse, "1.0", "POST", "/odata/Products(1)/Name/$value", body,
		"Content-Type: "+acceptJSON, "Content-Length: "+strconv.Itoa(len(body)), "X-Frei: KOPF-AUSGABE-ANFRAGE")
	if w.status != 200 || !bytes.Equal(w.body, []byte(protoChunk("CANARY-PV-AUSGABE-ANTWORT"))) {
		t.Errorf("Antwort: %d %q", w.status, w.body)
	}
	aus := p.halt()
	// Kontrolle: die Header beider Richtungen sind gespeichert, die Bodies nicht.
	protoSuche(t, dir, []string{"CANARY-PV-AUSGABE"}, []string{"KOPF-AUSGABE-ANTWORT", "KOPF-AUSGABE-ANFRAGE"})
	for _, wert := range []string{"CANARY-PV", "KOPF-AUSGABE"} {
		if strings.Contains(aus, wert) {
			t.Errorf("die Ausgabe nennt den Wert %q einer Nachricht: %s", wert, aus)
		}
	}
	richtungen := map[string]int{}
	for _, z := range strings.Split(aus, "\n") {
		if !strings.Contains(z, "ODR-E2401") || !strings.Contains(z, "encoding") {
			continue
		}
		for _, r := range []string{"request", "response"} {
			if strings.Contains(z, r) {
				richtungen[r]++
			}
		}
	}
	if richtungen["request"] != 1 || richtungen["response"] != 1 {
		t.Errorf("Einträge je Richtung %v, erwartet je einer: %s", richtungen, aus)
	}
}
