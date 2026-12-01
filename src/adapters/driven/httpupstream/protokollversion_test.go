package httpupstream_test

import (
	"context"
	"strings"
	"testing"
)

// versionAntwort ist eine Antwort 200 mit der Version in der Statuszeile, der Länge 2 und dem Body `ok`.
func versionAntwort(version string) string {
	crlf := string([]byte{0x0d, 0x0a})
	return "HTTP/" + version + " 200 OK" + crlf + "Content-Length: 2" + crlf + crlf + "ok"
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

// TestProtokollversionDerAntwortMitKopfzeilen (SPEC-120 Nr. 5, SPEC-121 Nr. 5, LH-QA-04): keine Kopfzeile aus
// versionKopfzeilen und kein Status der Fälle ändert UnterHTTP11; er folgt der Version auf beiden Seiten der Grenze.
func TestProtokollversionDerAntwortMitKopfzeilen(t *testing.T) {
	crlf := string([]byte{0x0d, 0x0a})
	type fall struct {
		kopf  []string
		code  int
		unter bool
	}
	var faelle []fall
	for _, v := range []struct {
		version string
		unter   bool
	}{{"0.0", true}, {"0.9", true}, {"1.0", true}, {"1.1", false}} {
		zeile := "HTTP/" + v.version + " "
		for _, z := range versionKopfzeilen() {
			faelle = append(faelle, fall{append([]string{zeile + "200 OK"}, z...), 200, v.unter})
		}
		faelle = append(faelle,
			fall{[]string{zeile + "201 Created"}, 201, v.unter},
			fall{[]string{zeile + "404 Not Found"}, 404, v.unter},
			fall{[]string{zeile + "500 Internal Server Error"}, 500, v.unter})
	}
	if len(faelle) != 4*(34+3) {
		t.Fatalf("%d Fälle, erwartet 148", len(faelle))
	}
	for _, f := range faelle {
		roh := strings.Join(append(f.kopf, "Content-Length: 2"), crlf) + crlf + crlf + "ok"
		s := antwortServer(t, roh, nil)
		ant, err := sende(context.Background(), t, neuerClient(t, zeitgrenze), anfrage(s.ziel(), "GET", "/"))
		if err != nil {
			t.Fatalf("%q: %v", f.kopf, err)
		}
		body, err := liesAlles(t, ant.Body)
		if ant.Status != f.code || err != nil || string(body) != "ok" || ant.UnterHTTP11 != f.unter {
			t.Errorf("%q: Status %d, Body %q, %v, UnterHTTP11 %v, erwartet %v", f.kopf, ant.Status, body, err,
				ant.UnterHTTP11, f.unter)
		}
	}
}

// zwischenAntwort ist eine Antwort 103 ohne Header mit der Version in der Statuszeile.
func zwischenAntwort(version string) string {
	crlf := string([]byte{0x0d, 0x0a})
	return "HTTP/" + version + " 103 Early Hints" + crlf + crlf
}

// TestProtokollversionDerAntwort (SPEC-120 Nr. 5, LH-QA-04): UnterHTTP11 ist genau bei einer Version unter 1.1 in der
// Statuszeile der Antwort wahr, die Senden liefert; die Version einer Zwischenantwort zählt nicht.
func TestProtokollversionDerAntwort(t *testing.T) {
	type fall struct {
		name, antwort string
		unter         bool
	}
	versionen := []struct {
		version string
		unter   bool
	}{{"0.0", true}, {"0.9", true}, {"1.0", true}, {"1.1", false}, {"1.2", false}, {"2.0", false}}
	var faelle []fall
	for _, v := range versionen {
		faelle = append(faelle, fall{v.version, versionAntwort(v.version), v.unter})
		// Die Zwischenantwort trägt die Version der anderen Seite der Grenze.
		andere := "1.0"
		if v.unter {
			andere = "1.1"
		}
		faelle = append(faelle, fall{v.version + " nach Zwischenantwort " + andere,
			zwischenAntwort(andere) + versionAntwort(v.version), v.unter})
	}
	if len(faelle) != 12 {
		t.Fatalf("%d Fälle, erwartet 12", len(faelle))
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			s := antwortServer(t, f.antwort, nil)
			ant, err := sende(context.Background(), t, neuerClient(t, zeitgrenze), anfrage(s.ziel(), "GET", "/"))
			if err != nil {
				t.Fatal(err)
			}
			body, err := liesAlles(t, ant.Body)
			if ant.Status != 200 || err != nil || string(body) != "ok" {
				t.Errorf("Status %d, Body %q, %v", ant.Status, body, err)
			}
			if ant.UnterHTTP11 != f.unter {
				t.Errorf("UnterHTTP11 = %v, erwartet %v", ant.UnterHTTP11, f.unter)
			}
		})
	}
}
