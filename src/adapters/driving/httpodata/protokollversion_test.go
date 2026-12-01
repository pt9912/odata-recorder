package httpodata_test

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

	"github.com/pt9912/odata-recorder/src/hexagon/ports/inbound"
)

// versionsFall ist eine rohe Anfrage mit den Kopfzeilen zeilen und den Bytes body und, was der Dienst davon sieht: der
// Wert UnterHTTP11, ob Body nil ist, Laenge und die Bytes aus Body.
type versionsFall struct {
	version string
	zeilen  []string
	body    string
	unter   bool
	istNil  bool
	laenge  int64
	gelesen string
}

// versionsFaelle sind die Versionen {1.0, 1.1, 1.2} mal die Formen der Rahmung einer Anfrage. Unter 1.1 wendet `net/http`
// `Transfer-Encoding` nicht an: mit Länge stehen die Rahmen in Body, ohne Länge ist Body nil.
func versionsFaelle() []versionsFall {
	crlf := string([]byte{0x0d, 0x0a})
	gerahmt := "2" + crlf + "ab" + crlf + "0" + crlf + crlf
	laenge := "Content-Length: " + strconv.Itoa(len(gerahmt))
	const chunked = "Transfer-Encoding: chunked"
	var faelle []versionsFall
	for _, v := range []struct {
		version string
		unter   bool
	}{{"1.0", true}, {"1.1", false}, {"1.2", false}} {
		f := func(zeilen []string, body string, istNil bool, l int64, gelesen string) {
			faelle = append(faelle, versionsFall{v.version, zeilen, body, v.unter, istNil, l, gelesen})
		}
		f(nil, "", true, 0, "")
		f([]string{"Content-Length: 0"}, "", true, 0, "")
		f([]string{"Content-Length: 4"}, "abcd", false, 4, "abcd")
		if v.unter {
			f([]string{laenge, chunked}, gerahmt, false, int64(len(gerahmt)), gerahmt)
			f([]string{chunked}, gerahmt, true, 0, "")
		} else {
			f([]string{laenge, chunked}, gerahmt, false, -1, "ab")
			f([]string{chunked}, gerahmt, false, -1, "ab")
		}
	}
	return faelle
}

// versionKopfzeilen sind Sätze von Kopfzeilen, bei denen UnterHTTP11 allein der Version folgt: keine; Connection mit close,
// keep-alive in drei Schreibweisen, in einer Liste vorn und hinten, neben close in zwei Zeilen, ein anderes Wort und leer;
// Content-Encoding mit jeder Folge aus einem oder zwei der Namen gzip, deflate und identity in einer Zeile, bei zwei Gliedern
// auch in zwei Zeilen, und jeder einzelne Name groß.
func versionKopfzeilen() [][]string {
	saetze := [][]string{nil}
	for _, w := range []string{"close", "keep-alive", "Keep-Alive", "KEEP-ALIVE", "keep-alive, x-a", "x-a,keep-alive", "x-a", ""} {
		saetze = append(saetze, []string{"Connection: " + w})
	}
	saetze = append(saetze, []string{"Connection: keep-alive", "Connection: close"})
	const ce = "Content-Encoding: "
	namen := []string{"gzip", "deflate", "identity"}
	for _, a := range namen {
		saetze = append(saetze, []string{ce + a}, []string{ce + strings.ToUpper(a)})
		for _, b := range namen {
			saetze = append(saetze, []string{ce + a + ", " + b}, []string{ce + a, ce + b})
		}
	}
	return saetze
}

// eineAntwort sendet anfrage und liest genau eine Antwort 200 samt Body; die Verbindung darf offen bleiben.
func eineAntwort(t *testing.T, adresse, methode, anfrage string) {
	t.Helper()
	c, err := net.Dial("tcp", adresse)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	_ = c.SetDeadline(time.Now().Add(10 * time.Second))
	if _, err := io.WriteString(c, anfrage); err != nil {
		t.Fatal(err)
	}
	resp, err := http.ReadResponse(bufio.NewReader(c), &http.Request{Method: methode})
	if err != nil {
		t.Fatalf("%q: %v", anfrage, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if _, err := io.ReadAll(resp.Body); err != nil || resp.StatusCode != 200 {
		t.Fatalf("%q: Status %d, %v", anfrage, resp.StatusCode, err)
	}
}

// TestProtokollversionDerAnfrageMitKopfzeilen (SPEC-136 Nr. 4 k, SPEC-121 Nr. 5, LH-QA-04): keine Kopfzeile aus
// versionKopfzeilen und keine Methode der Fälle ändert UnterHTTP11; Body und Laenge sind die der Anfrage mit Länge.
func TestProtokollversionDerAnfrageMitKopfzeilen(t *testing.T) {
	type fall struct {
		version, methode string
		zeilen           []string
		unter            bool
	}
	var faelle []fall
	for _, v := range []struct {
		version string
		unter   bool
	}{{"1.0", true}, {"1.1", false}} {
		for _, z := range versionKopfzeilen() {
			faelle = append(faelle, fall{v.version, "POST", z, v.unter})
		}
		for _, m := range []string{"GET", "PUT", "PATCH", "DELETE"} {
			faelle = append(faelle, fall{v.version, m, nil, v.unter})
		}
	}
	if len(faelle) != 2*(34+4) {
		t.Fatalf("%d Fälle, erwartet 76", len(faelle))
	}
	crlf := string([]byte{0x0d, 0x0a})
	for _, b := range bindungen() {
		var (
			mu      sync.Mutex
			gelesen []string
		)
		u := neuUmgebung(t, b, func(_ context.Context, a inbound.Anfrage) (inbound.Antwort, error) {
			var daten []byte
			if a.Body != nil {
				var err error
				if daten, err = io.ReadAll(a.Body); err != nil {
					t.Errorf("Body: %v", err)
				}
			}
			mu.Lock()
			defer mu.Unlock()
			gelesen = append(gelesen, string(daten))
			return inbound.Antwort{Status: 200, Body: leer()}, nil
		})
		for i, f := range faelle {
			kopf := append([]string{f.methode + " /p HTTP/" + f.version, "Host: h", "Content-Length: 4"}, f.zeilen...)
			eineAntwort(t, u.addr, f.methode, strings.Join(kopf, crlf)+crlf+crlf+"abcd")
			alle := u.d.alle()
			if len(alle) != i+1 {
				t.Fatalf("%s %q: %d Aufrufe, erwartet %d", b, kopf, len(alle), i+1)
			}
			a := alle[i].a
			mu.Lock()
			got := gelesen[i]
			mu.Unlock()
			if a.UnterHTTP11 != f.unter || a.Body == nil || a.Laenge != 4 || got != "abcd" {
				t.Errorf("%s %q: UnterHTTP11 %v, Body nil %v, Laenge %d, gelesen %q, erwartet %v", b, kopf, a.UnterHTTP11,
					a.Body == nil, a.Laenge, got, f.unter)
			}
		}
	}
}

// TestProtokollversionDerAnfrage (SPEC-136 Nr. 4 e und k, LH-QA-04): UnterHTTP11 ist bei `HTTP/1.0` wahr und ab 1.1 falsch;
// Body und Laenge reicht der Adapter, wie `net/http` sie liefert.
func TestProtokollversionDerAnfrage(t *testing.T) {
	faelle := versionsFaelle()
	if len(faelle) != 15 {
		t.Fatalf("%d Fälle, erwartet 15", len(faelle))
	}
	crlf := string([]byte{0x0d, 0x0a})
	for _, b := range bindungen() {
		var (
			mu      sync.Mutex
			gelesen []string
		)
		u := neuUmgebung(t, b, func(_ context.Context, a inbound.Anfrage) (inbound.Antwort, error) {
			var daten []byte
			if a.Body != nil {
				var err error
				if daten, err = io.ReadAll(a.Body); err != nil {
					t.Errorf("Body: %v", err)
				}
			}
			mu.Lock()
			defer mu.Unlock()
			gelesen = append(gelesen, string(daten))
			return inbound.Antwort{Status: 200, Body: leer()}, nil
		})
		for i, f := range faelle {
			kopf := append([]string{"POST /p HTTP/" + f.version, "Host: h", "Connection: close"}, f.zeilen...)
			u.roh(t, []byte(strings.Join(kopf, crlf)+crlf+crlf+f.body))
			alle := u.d.alle()
			if len(alle) != i+1 {
				t.Fatalf("%s %s %q: %d Aufrufe, erwartet %d", b, f.version, f.zeilen, len(alle), i+1)
			}
			a := alle[i].a
			mu.Lock()
			got := gelesen[i]
			mu.Unlock()
			if a.UnterHTTP11 != f.unter || (a.Body == nil) != f.istNil || a.Laenge != f.laenge || got != f.gelesen {
				t.Errorf("%s %s %q: UnterHTTP11 %v, Body nil %v, Laenge %d, gelesen %q, erwartet %v %v %d %q",
					b, f.version, f.zeilen, a.UnterHTTP11, a.Body == nil, a.Laenge, got, f.unter, f.istNil, f.laenge, f.gelesen)
			}
		}
	}
}
