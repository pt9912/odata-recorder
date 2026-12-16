package urlparserv2_test

import (
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/adapters/driven/odata/urlparserv2"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// TestPruefeTokenGrenze (B1): die Grenze von 16384 Zeichen des Tokens (SPEC-177 Nr. 1 a) hat der Leser des Tokens selbst, denn
// `rawQuery` ist auf die Länge des Pakets begrenzt (SPEC-160 Nr. 6) und fasst keinen Wert dieser Länge. Die Zahlen stehen als
// Literale: das Orakel kennt die Konstante des Lesers nicht. Ein Wert über der Grenze ist `zu_lang`, auch mit einem Zeichen
// außerhalb des Alphabets; die Länge zählt Zeichen, nicht Bytes. Menge 14.
func TestPruefeTokenGrenze(t *testing.T) {
	nbsp := string(rune(0xA0))
	faelle := []struct {
		was  string
		wert string
		u    model.URLUrsache
		ok   bool
	}{
		{"1", "a", "", true},
		{"16383", strings.Repeat("a", 16383), "", true},
		{"16384", strings.Repeat("a", 16384), "", true},
		{"16385", strings.Repeat("a", 16385), model.URLZuLang, false},
		{"16386", strings.Repeat("a", 16386), model.URLZuLang, false},
		{"100000", strings.Repeat("a", 100000), model.URLZuLang, false},
		{"leer", "", model.URLWert, false},
		{"16384 mit fremdem Zeichen hinten", strings.Repeat("a", 16383) + "=", model.URLWert, false},
		{"16384 mit fremdem Zeichen vorn", "=" + strings.Repeat("a", 16383), model.URLWert, false},
		{"16385 mit fremdem Zeichen vorn", "=" + strings.Repeat("a", 16384), model.URLZuLang, false},
		{"16385 mit fremdem Zeichen hinten", strings.Repeat("a", 16384) + "=", model.URLZuLang, false},
		{"16384 Zeichen zu 32768 Bytes", strings.Repeat(nbsp, 16384), model.URLWert, false},
		{"16385 Zeichen zu 32770 Bytes", strings.Repeat(nbsp, 16385), model.URLZuLang, false},
		{"16384 Zeichen aus dem Alphabet bis zum letzten", strings.Repeat("-_09azAZ", 2048), "", true},
	}
	for _, f := range faelle {
		u, ok := urlparserv2.PruefeToken(f.wert)
		if ok != f.ok || u != f.u {
			t.Errorf("%s: pruefeToken = %q, %v; erwartet %q, %v", f.was, u, ok, f.u, f.ok)
		}
	}
	if len(faelle) != 14 {
		t.Errorf("Menge %d, erwartet 14", len(faelle))
	}
}
