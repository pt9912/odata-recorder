package integration_test

import (
	"bufio"
	"context"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// Kopfzeilennamen mit Leerzeichen am Ende aus den Rohbytes eines Upstreams (SPEC-115 Nr. 2, SPEC-120 Nr. 5, LH-QA-04, LH-FA-14).
// Der Upstream ist ein TCP-Server, weil der Go-Server einen solchen Namen nicht schreibt.

// kopfUpstream beantwortet jede Anfrage mit den Kopfzeilen zeilen und dem JSON body und liefert seine Basis-URL.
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
	antwort := strings.Join(append([]string{"HTTP/1.1 200 OK", "Content-Type: application/json",
		"Content-Length: " + strconv.Itoa(len(body)), "Connection: close"}, zeilen...), crlf) + crlf + crlf + body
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
				if _, err := http.ReadRequest(bufio.NewReader(c)); err != nil {
					return
				}
				_, _ = io.WriteString(c, antwort)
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
