package rueckgabezeichen_test

import (
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/model/rueckgabetest"
)

// TestLiesRueckgabeErschoepfendZeichen (Z6d, SPEC-285 Nr. 1 bis 3): die erschöpfende Zeichenmenge, je Zeile gleich dem Orakel aus Z9, das keinen Code mit dem
// Leser teilt: jede Folge von 0 bis 7 Zeichen über {Backslash, `"`, `,`, `;`, `=`, Leerzeichen, Tabulator, `a`} vor `,return=minimal`, 2.396.745 Zeilen. Die Menge
// führt jede Lage des Backslash zu den Zeichen davor und dahinter und zu den Paaren bis zu ihrer Länge; die Zählung steht im Test. Die Symbolmenge und die
// Strukturmenge stehen in ../rueckgabesymbole. Ungeprüft bleibt in dieser Menge: mehr als sieben Zeichen, mehr als eine Zeile, ein anderer Buchstabe als `a` und
// ein Element `return` vor dem festen.
func TestLiesRueckgabeErschoepfendZeichen(t *testing.T) {
	zeichen := []string{`\`, `"`, ",", ";", "=", " ", "\t", "a"}
	n, erg := rueckgabetest.Erschoepfend(t, zeichen, 7, func(s string) []string { return []string{s + ",return=minimal"} })
	if want := rueckgabetest.SummeHoch(len(zeichen), 7); n != want || want != 2396745 {
		t.Errorf("Menge der Zeichenfolgen %d, erwartet %d", n, want)
	}
	if erg[model.RueckgabeKeine] == 0 || erg[model.RueckgabeMinimal] == 0 {
		t.Errorf("Zeichenmenge: Ergebnisse %v trennen Keine und Minimal nicht", erg)
	}
}
