package httpupstream_test

import (
	"context"
	"testing"
)

// versionAntwort ist eine Antwort 200 mit der Version in der Statuszeile, der Länge 2 und dem Body `ok`.
func versionAntwort(version string) string {
	crlf := string([]byte{0x0d, 0x0a})
	return "HTTP/" + version + " 200 OK" + crlf + "Content-Length: 2" + crlf + crlf + "ok"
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
