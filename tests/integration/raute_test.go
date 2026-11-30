package integration_test

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/pt9912/odata-recorder/src/bootstrap"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/inbound"
)

// Ein rohes `#` im Request-Target am Start-Befehl (SPEC-136 Nr. 4 j, LH-QA-04, LH-FA-14): bootstrap.Start läuft mit der Umgebung eines
// Betriebs in einem eigenen Prozess, dem erneut gestarteten Test-Binary. Durchsucht wird, was dieser Prozess auf Standardausgabe und
// Fehlerausgabe schreibt, auf welchem Weg auch immer (Log und Spans von Start, Standard-Log, direktes Schreiben); ein Ziel, das der
// Prozess selbst öffnet (Datei außerhalb von DATA_DIR, Socket), sieht der Test nicht. Die Anfragen gehen als rohe Request-Zeile über
// TCP, weil der Go-Client ein `#` als Fragment liest und nicht sendet.

const (
	rauteMarke  = "CANARY-RAUTE"
	offeneMarke = "OFFEN-MARKE"
	// rauteKindUmgebung macht aus TestRauteAmProzess den Prozess mit Start.
	rauteKindUmgebung = "ODR_RAUTE_KIND"
	// rauteLogProbe schreibt der Prozess in das Standard-Log; sie belegt, dass dessen Ausgabe durchsucht wird.
	rauteLogProbe = "raute-standard-log"
)

// rauteKind ist der Prozess mit Start; er läuft, bis seine Standardeingabe endet. log.Writer ist ohne SetOutput die Fehlerausgabe.
func rauteKind(t *testing.T) {
	t.Helper()
	log.Print(rauteLogProbe)
	ctx, beende := context.WithCancel(context.Background())
	defer beende()
	go func() {
		_, _ = io.Copy(io.Discard, os.Stdin)
		beende()
	}()
	if code := bootstrap.Start(ctx, io.Discard, log.Writer()); code != 0 {
		t.Fatalf("Start endete mit %d", code)
	}
}

// ausgabe sammelt Standardausgabe und Fehlerausgabe des Prozesses.
type ausgabe struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (a *ausgabe) Write(p []byte) (int, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.b.Write(p)
}

func (a *ausgabe) text() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.b.String()
}

type prozess struct {
	t       *testing.T
	adresse string
	aus     *ausgabe
	eingabe io.Closer
	ende    chan error
}

func freieAdresse(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = l.Close() }()
	return l.Addr().String()
}

// startBefehl fährt bootstrap.Start im Modus modus auf dir in einem eigenen Prozess und wartet auf die Zeile „bereit“.
func startBefehl(t *testing.T, modus, dir, upstream string) *prozess {
	t.Helper()
	p := &prozess{t: t, adresse: freieAdresse(t), aus: &ausgabe{}, ende: make(chan error, 1)}
	ctx, abbruch := context.WithTimeout(context.Background(), 2*time.Minute)
	t.Cleanup(abbruch)
	// -test.v: die Zeile „=== RUN“ steht auf der Standardausgabe und belegt, dass diese durchsucht wird.
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestRauteAmProzess$", "-test.v", "-test.count=1")
	cmd.Env = append(os.Environ(), rauteKindUmgebung+"=1",
		"MODE="+modus, "LISTEN="+p.adresse, "ADMIN_LISTEN="+freieAdresse(t), "DATA_DIR="+dir,
		"SERVICE_ID="+serviceID, "SERVICE_ROOT_PATH=/odata", "UPSTREAM_URL="+upstream)
	cmd.Stdout, cmd.Stderr = p.aus, p.aus
	eingabe, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	p.eingabe = eingabe
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	go func() { p.ende <- cmd.Wait() }()
	frist := time.Now().Add(20 * time.Second)
	for !strings.Contains(p.aus.text(), "start: bereit") {
		select {
		case err := <-p.ende:
			t.Fatalf("Start(%s) endete mit %v: %s", modus, err, p.aus.text())
		case <-time.After(10 * time.Millisecond):
		}
		if time.Now().After(frist) {
			t.Fatalf("Start(%s) wurde nicht bereit: %s", modus, p.aus.text())
		}
	}
	return p
}

// halt beendet den Prozess und liefert, was er bis zu seinem Ende ausgab.
func (p *prozess) halt() string {
	p.t.Helper()
	_ = p.eingabe.Close()
	select {
	case err := <-p.ende:
		if err != nil {
			p.t.Errorf("der Prozess endete mit %v: %s", err, p.aus.text())
		}
	case <-time.After(60 * time.Second):
		p.t.Fatal("Start endete nicht")
	}
	return p.aus.text()
}

// roh sendet eine Request-Zeile mit dem Target, wie es ist, und liest die Antwort.
func (p *prozess) roh(methode, target string, kopf map[string]string) antwort {
	p.t.Helper()
	c, err := net.Dial("tcp", p.adresse)
	if err != nil {
		p.t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	_ = c.SetDeadline(time.Now().Add(20 * time.Second))
	var b bytes.Buffer
	fmt.Fprintf(&b, "%s %s HTTP/1.1\r\nHost: h\r\nConnection: close\r\nContent-Length: 0\r\n", methode, target)
	for k, v := range kopf {
		fmt.Fprintf(&b, "%s: %s\r\n", k, v)
	}
	b.WriteString("\r\n")
	if _, err := c.Write(b.Bytes()); err != nil {
		p.t.Fatal(err)
	}
	resp, err := http.ReadResponse(bufio.NewReader(c), &http.Request{Method: methode})
	if err != nil {
		p.t.Fatalf("%s %s: %v", methode, target, err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		p.t.Fatalf("%s %s: Body: %v", methode, target, err)
	}
	return antwort{status: resp.StatusCode, header: resp.Header, body: body}
}

// abgewiesen sendet die Anfrage zweimal und verlangt beide Male 400 ODR-E5006 mit demselben Body und je eigener Korrelations-ID.
func (p *prozess) abgewiesen(methode, target string, kopf map[string]string) {
	p.t.Helper()
	erste, zweite := p.roh(methode, target, kopf), p.roh(methode, target, kopf)
	for _, a := range []antwort{erste, zweite} {
		if a.status != 400 || odrCode(a.body) != "ODR-E5006" || a.header.Get("X-Correlation-Id") == "" ||
			bytes.Contains(a.body, []byte(rauteMarke)) {
			p.t.Errorf("%s %s: %d %s %v, erwartet 400 ODR-E5006 ohne das Target", methode, target, a.status, a.body, a.header)
		}
	}
	if !bytes.Equal(erste.body, zweite.body) || erste.header.Get("X-Correlation-Id") == zweite.header.Get("X-Correlation-Id") {
		p.t.Errorf("%s %s: Wiederholung %s und %s mit IDs %q und %q", methode, target, erste.body, zweite.body,
			erste.header.Get("X-Correlation-Id"), zweite.header.Get("X-Correlation-Id"))
	}
}

// ohneRauteMarke verlangt, dass keine Datei unter dir und die Ausgabe nicht den Wert hinter `#` tragen.
func ohneRauteMarke(t *testing.T, dir, aus string) {
	t.Helper()
	if _, funde := durchsuche(t, dir, []string{rauteMarke}); len(funde) != 0 {
		t.Errorf("Wert hinter `#` unter DATA_DIR: %v", funde)
	}
	if strings.Contains(aus, rauteMarke) {
		t.Errorf("die Ausgabe des Prozesses nennt den Wert: %s", aus)
	}
	// Je Weg ein Beleg, dass er in der durchsuchten Ausgabe ankommt: Standardausgabe, Standard-Log, Spans von Start.
	for _, beleg := range []string{"=== RUN", rauteLogProbe, "odata.gateway.request"} {
		if !strings.Contains(aus, beleg) {
			t.Errorf("die Ausgabe trägt %q nicht; ihre Durchsuchung belegt nichts: %s", beleg, aus)
		}
	}
}

// TestRauteAmProzess (SPEC-136 Nr. 4 j): im Modus record erreicht eine Anfrage mit `#` den Upstream nicht und ändert die Ablage nicht;
// im Modus replay bewegt sie keinen Cursor. Auch ein Pfad ohne passenden Service ist 400 und nicht 404.
func TestRauteAmProzess(t *testing.T) {
	if os.Getenv(rauteKindUmgebung) != "" {
		rauteKind(t)
		return
	}
	t.Run("record", rauteRecord)
	t.Run("replay", rauteReplay)
}

func rauteRecord(t *testing.T) {
	ref := neuerReferenzdienst(t)
	dir := t.TempDir()
	p := startBefehl(t, "record", dir, ref.URL()+"/odata")
	vorher, anfragen := m6Zustand(t, dir), ref.requests.Load()
	for _, f := range []struct{ methode, target string }{
		{"GET", "/odata/Products(1)?x=1#password=" + rauteMarke},
		{"GET", "/odata/Products(1)#" + rauteMarke},
		{"POST", "/odata/Products?a=%zz#" + rauteMarke},
		{"GET", "/odata/Products?a=" + rauteMarke + "#x"},
		{"GET", "/anders/" + rauteMarke + "#x"},
	} {
		p.abgewiesen(f.methode, f.target, nil)
	}
	if n := ref.requests.Load() - anfragen; n != 0 {
		t.Errorf("der Upstream erhielt %d Anfragen", n)
	}
	if d := vorher.unterschiede(m6Zustand(t, dir)); len(d) != 0 {
		t.Errorf("die Ablage änderte sich: %v", d)
	}
	// Gegenprobe: eine gültige Anfrage geht weiter und steht in der Ablage, die Suche findet ihren Wert.
	if a := p.roh("GET", "/odata/Products(1)?x="+offeneMarke, nil); a.status != 200 {
		t.Fatalf("gültige Anfrage: %d %s", a.status, a.body)
	}
	if n := ref.requests.Load() - anfragen; n != 1 {
		t.Errorf("nach der gültigen Anfrage: %d Anfragen am Upstream, erwartet 1", n)
	}
	aus := p.halt()
	if d := vorher.unterschiede(m6Zustand(t, dir)); len(d) == 0 {
		t.Errorf("der Vergleich der Ablage sieht die gültige Anfrage nicht")
	}
	if _, funde := durchsuche(t, dir, []string{offeneMarke}); len(funde) == 0 {
		t.Errorf("die Suche findet den Wert der gültigen Anfrage nicht")
	}
	ohneRauteMarke(t, dir, aus)
}

// zweiZaehler zeichnet zwei Antworten auf $count auf (7, 11), importiert sie und legt einen Workspace an.
func zweiZaehler(t *testing.T, dir, upstream string) (session, workspace string) {
	t.Helper()
	ctx := context.Background()
	rec := hochgefahren(ctx, t, konfig(t, "record", dir, upstream))
	sessions, err := rec.Sessions().List(ctx)
	if err != nil || len(sessions) != 1 {
		t.Fatalf("erste Session: %+v, %v", sessions, err)
	}
	c := neuerClient(t, rec.Adresse())
	for _, a := range []anfrage{{"/odata/$metadata", acceptXML}, {"/odata/Products/$count", acceptText}, {"/odata/Products/$count", acceptText}} {
		if w := c.hole(a, nil); w.status != 200 {
			t.Fatalf("%s: %d %s", a.pfad, w.status, w.body)
		}
	}
	if _, err := rec.Sessions().Beenden(ctx, sessions[0].ID); err != nil {
		t.Fatalf("Beenden: %v", err)
	}
	erg, err := rec.Import().Import(ctx, inbound.ImportAnfrage{
		ImportID: "raute-import", ServiceID: serviceID, SourceSessionIDs: []string{sessions[0].ID}, MetadataHash: csdlHash(),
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
	return sessions[0].ID, ws.ID
}

func rauteReplay(t *testing.T) {
	ref := neuerReferenzdienst(t)
	dir := t.TempDir()
	session, workspace := zweiZaehler(t, dir, ref.URL()+"/odata")
	anfragen := ref.requests.Load()
	p := startBefehl(t, "replay", dir, ref.URL()+"/odata")
	zuordnung := map[string]string{
		"Accept": acceptText, "Authorization": "Bearer " + geheimA, "X-Recorder-Workspace": workspace,
		"X-Recorder-Recording-Session": session, "X-Recorder-Replay-Session": "raute",
	}
	zaehler := "/odata/Products/$count"
	pruefe := func(schritt, soll string) {
		t.Helper()
		vorher := m6Zustand(t, dir)
		for _, target := range []string{zaehler + "#" + rauteMarke, zaehler + "?#" + rauteMarke} {
			p.abgewiesen("GET", target, zuordnung)
		}
		p.abgewiesen("GET", "/anders#"+rauteMarke, zuordnung)
		p.abgewiesen("GET", zaehler+"#"+rauteMarke, nil)
		if d := vorher.unterschiede(m6Zustand(t, dir)); len(d) != 0 {
			t.Errorf("%s: die Ablage änderte sich (Cursor): %v", schritt, d)
		}
		if a := p.roh("GET", zaehler, zuordnung); a.status != 200 || string(a.body) != soll {
			t.Fatalf("%s: %d %q, erwartet 200 %q", schritt, a.status, a.body, soll)
		}
		if d := vorher.unterschiede(m6Zustand(t, dir)); len(d) == 0 {
			t.Errorf("%s: der Vergleich der Ablage sieht die Bewegung des Cursors nicht", schritt)
		}
	}
	pruefe("erste Antwort", "7")
	pruefe("zweite Antwort", "11")
	aus := p.halt()
	if n := ref.requests.Load() - anfragen; n != 0 {
		t.Errorf("der Replay erreichte den Upstream %d-mal", n)
	}
	ohneRauteMarke(t, dir, aus)
}
