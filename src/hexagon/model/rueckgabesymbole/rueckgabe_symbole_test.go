package rueckgabesymbole_test

import (
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model/rueckgabetest"
)

// TestLiesRueckgabeErschoepfendSymbole (Z6d, SPEC-285 Nr. 1 bis 3): die erschöpfende Symbolmenge, je Zeile gleich dem Orakel aus Z9, das keinen Code mit dem
// Leser teilt: jede Folge von 0 bis 6 Symbolen über {Backslash, `"`, `,`, `;`, `=`, Leerzeichen, Tabulator, `a`, `return`, `minimal`, `representation`} als eine
// Zeile, 1.948.717 Zeilen. Die Menge führt jede Lage des Backslash zu den Zeichen davor und dahinter und zu den Paaren (am Elementanfang, hinter `;`, hinter einem
// Paar, späteres Paar) bis zu ihrer Länge; die Zählung steht im Test. Die Zeichenmenge steht in ../rueckgabezeichen. Ungeprüft bleibt in dieser Menge: mehr als
// sechs Symbole, mehr als eine Zeile und ein anderer Buchstabe als `a`.
func TestLiesRueckgabeErschoepfendSymbole(t *testing.T) {
	symbole := []string{`\`, `"`, ",", ";", "=", " ", "\t", "a", "return", "minimal", "representation"}
	n, erg := rueckgabetest.Erschoepfend(t, symbole, 6, func(s string) []string { return []string{s} })
	if want := rueckgabetest.SummeHoch(len(symbole), 6); n != want || want != 1948717 {
		t.Errorf("Menge der Symbolfolgen %d, erwartet %d", n, want)
	}
	for r, c := range erg {
		if c == 0 {
			t.Errorf("Symbolmenge: kein Fall mit dem Ergebnis %d", r)
		}
	}
}

// TestLiesRueckgabeErschoepfendStruktur (Z6d, SPEC-285 Nr. 1 bis 3): die erschöpfende Strukturmenge, je Zeile gleich dem Orakel aus Z9: jede Folge von 0 bis 7
// Symbolen über {Backslash, `"`, `,`, `;`, `=`, Leerzeichen, `return`, `minimal`} als eine Zeile, 2.396.745 Zeilen. Sie lässt Tabulator, `a` und `representation`
// weg, weil der Leser sie wie Leerzeichen, ein Tokenzeichen und `minimal` behandelt (die Symbolmenge führt sie). Ungeprüft bleibt in dieser Menge: mehr als sieben
// Symbole und mehr als eine Zeile.
func TestLiesRueckgabeErschoepfendStruktur(t *testing.T) {
	struktur := []string{`\`, `"`, ",", ";", "=", " ", "return", "minimal"}
	n, erg := rueckgabetest.Erschoepfend(t, struktur, 7, func(s string) []string { return []string{s} })
	if want := rueckgabetest.SummeHoch(len(struktur), 7); n != want || want != 2396745 {
		t.Errorf("Menge der Strukturfolgen %d, erwartet %d", n, want)
	}
	for r, c := range erg[:2] {
		if c == 0 {
			t.Errorf("Strukturmenge: kein Fall mit dem Ergebnis %d", r)
		}
	}
}
