package integration_test

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/inbound"
)

// Kopfzeilennamen mit Leerzeichen am Ende aus den Rohbytes eines Upstreams (SPEC-115 Nr. 2, SPEC-120 Nr. 5, LH-QA-04, LH-FA-14).
// Der Upstream ist ein TCP-Server, weil der Go-Server einen solchen Namen nicht schreibt.

// kopfUpstream beantwortet `$metadata` mit linkCSDL ohne zeilen, jede andere Anfrage mit den Kopfzeilen zeilen und dem JSON
// body, und liefert seine Basis-URL.
func kopfUpstream(t *testing.T, zeilen []string, body string) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var offen sync.WaitGroup
	t.Cleanup(func() {
		_ = l.Close()
		offen.Wait()
	})
	crlf := string([]byte{0x0d, 0x0a})
	baue := func(typ, inhalt string, weitere ...string) string {
		kopf := append([]string{"HTTP/1.1 200 OK", "Content-Type: " + typ,
			"Content-Length: " + strconv.Itoa(len(inhalt)), "Connection: close"}, weitere...)
		return strings.Join(kopf, crlf) + crlf + crlf + inhalt
	}
	daten, metadaten := baue("application/json", body, zeilen...), baue("application/xml", linkCSDL)
	offen.Add(1)
	go func() {
		defer offen.Done()
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			offen.Add(1)
			go func() {
				defer offen.Done()
				defer func() { _ = c.Close() }()
				_ = c.SetDeadline(time.Now().Add(20 * time.Second))
				anfrage, err := http.ReadRequest(bufio.NewReader(c))
				if err != nil {
					return
				}
				if strings.HasSuffix(anfrage.URL.Path, "/$metadata") {
					_, _ = io.WriteString(c, metadaten)
					return
				}
				_, _ = io.WriteString(c, daten)
			}()
		}
	}()
	return "http://" + l.Addr().String()
}

// TestKopfnameMitLeerzeichenAmEnde (SPEC-115 Nr. 2 und 8 a, LH-QA-04): kein Wert unter `Location : …`, `Set-Cookie : …` und
// `Link  : …` und hinter `#!/` steht in DATA_DIR; Namen und Werte ohne Treffer sind gespeichert.
func TestKopfnameMitLeerzeichenAmEnde(t *testing.T) {
	ctx := context.Background()
	basis := kopfUpstream(t, []string{
		"Location : https://h.example/cb?access_token=CANARY-KOPF-LOCATION",
		"Set-Cookie : s=CANARY-KOPF-COOKIE",
		`Link  : <https://h.example/p?token=CANARY-KOPF-LINK>; rel="next"`,
		"Content-Location: https://h.example/cb#!/access_token=CANARY-KOPF-FRAGMENT",
		"X-Kopfkontrolle : KOPF-KONTROLLE",
	}, `{"u":"https://h.example/cb#/access_token=CANARY-KOPF-BODY"}`)
	dir := t.TempDir()
	rec := hochgefahren(ctx, t, konfig(t, "record", dir, basis+"/odata"))
	w := neuerClient(t, rec.Adresse()).hole(anfrage{"/odata/Links", acceptJSON}, nil)
	if w.status != 200 || !strings.Contains(string(w.body), "CANARY-KOPF-BODY") {
		t.Fatalf("Aufnahme: %d %s", w.status, w.body)
	}
	if err := rec.Herunterfahren(ctx); err != nil {
		t.Fatalf("Herunterfahren: %v", err)
	}
	if _, funde := durchsuche(t, dir, []string{"CANARY-KOPF"}); len(funde) != 0 {
		t.Errorf("Geheimnis in DATA_DIR: %v", funde)
	}
	// Kontrolle zum Leerstand: die Header des Upstreams und der Body sind gespeichert.
	kontrollen := []string{"X-Kopfkontrolle ", "KOPF-KONTROLLE", "Location ", "Set-Cookie ", "Link  ",
		"cb?access_token=" + model.Marker, "cb#!/access_token=" + model.Marker, "cb#/access_token=" + model.Marker}
	_, funde := durchsuche(t, dir, kontrollen)
	gefunden := map[string]bool{}
	for _, f := range funde {
		gefunden[f.geheimnis] = true
	}
	for _, k := range kontrollen {
		if !gefunden[k] {
			t.Errorf("%q steht nicht in DATA_DIR", k)
		}
	}
}

// TestKopfnameMitLeerzeichenBeimClient (SPEC-115 Nr. 2, SPEC-136 Ungeprüft, LH-FA-14): eine Kopfzeile des Upstreams mit
// Leerzeichen vor dem `:` erreicht den Client weder beim Aufzeichnen noch beim Abspielen; die ohne Leerzeichen erreicht ihn in
// beiden. Die Zeilen führen einen Header mit Adresse, einen gelisteten, zwei nicht genannte (ein und zwei Leerzeichen) und die
// zwei zum Inhalt.
func TestKopfnameMitLeerzeichenBeimClient(t *testing.T) {
	ctx := context.Background()
	// Je Zeile steht im Wert ein Kennwort `WERT-…`, das keine Regel ersetzt.
	const kontrolle = "X-Ohne: WERT-KONTROLLE"
	body := `{"@odata.context":"$metadata#Links","value":[{"Url":"a"}]}`
	basis := kopfUpstream(t, []string{
		"Location : https://h.example/WERT-ADRESSE?access_token=a",
		"Set-Cookie : s=WERT-GELISTET",
		"X-Frei : WERT-FREI",
		"X-Zwei  : WERT-ZWEI",
		"Content-Type : WERT-TYP",
		"Content-Encoding : WERT-CODIERUNG",
		kontrolle,
	}, body)
	pruefe := func(wo string, w antwort) {
		if w.status != 200 || string(w.body) != body {
			t.Errorf("%s: %d %s", wo, w.status, w.body)
		}
		var gesehen []string
		for name, werte := range w.header {
			for _, wert := range werte {
				if strings.Contains(wert, "WERT-") {
					gesehen = append(gesehen, name+": "+wert)
				}
			}
		}
		slices.Sort(gesehen)
		if !slices.Equal(gesehen, []string{kontrolle}) {
			t.Errorf("%s: beim Client %q, erwartet allein %q", wo, gesehen, kontrolle)
		}
	}
	dir := t.TempDir()
	rec := hochgefahren(ctx, t, konfig(t, "record", dir, basis+"/odata"))
	sitzung := ersteSitzung(ctx, t, rec)
	rc := neuerClient(t, rec.Adresse())
	rc.hole(anfrage{"/odata/$metadata", acceptXML}, nil)
	pruefe("record", rc.hole(anfrage{"/odata/Links", acceptJSON}, nil))
	if _, err := rec.Sessions().Beenden(ctx, sitzung); err != nil {
		t.Fatalf("Beenden: %v", err)
	}
	hash := sha256.Sum256([]byte(linkCSDL))
	erg, err := rec.Import().Import(ctx, inbound.ImportAnfrage{
		ImportID: "kopf-import", ServiceID: serviceID, SourceSessionIDs: []string{sitzung}, MetadataHash: "sha256:" + hex.EncodeToString(hash[:]),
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
	// Kontrolle: die nicht genannten Zeilen sind gespeichert, die Wiedergabe hat sie also wegzulassen.
	if _, funde := durchsuche(t, dir, []string{"WERT-FREI"}); len(funde) == 0 {
		t.Error("WERT-FREI steht nicht in DATA_DIR")
	}
	rep := hochgefahren(ctx, t, konfig(t, "replay", dir, basis+"/odata"))
	pruefe("replay", neuerClient(t, rep.Adresse()).hole(anfrage{"/odata/Links", acceptJSON}, map[string]string{
		"X-Recorder-Workspace": ws.ID, "X-Recorder-Recording-Session": sitzung, "X-Recorder-Replay-Session": "rep-kopf"}))
}
