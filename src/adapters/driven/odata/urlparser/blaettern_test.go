package urlparser_test

import (
	"reflect"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// TestBlaetternNichtGelesen (B8, SPEC-177 Nr. 1): der Leser der Version 4 liest `$skiptoken` weiter als `option_nicht_unterstuetzt`
// (mit jedem Wert, auch dem Alphabet des Tokens), `paging` und `customPageSize` mit jedem Wert als Option ohne Wirkung in `Sonstige`,
// und das Ergebnis trägt kein Blättern. Menge 6 Token + 2 x 6 Werte.
func TestBlaetternNichtGelesen(t *testing.T) {
	n := 0
	for _, wert := range []string{"x", "", "abc-_9", "a=b", "%FF", "offset"} {
		qf(t, "$skiptoken="+wert, optNU)
		n++
	}
	for _, name := range []string{"paging", "customPageSize"} {
		for _, wert := range []string{"snapshot", "offset", "cursor", "x", "", "5"} {
			u := gelesen(t, "/S", name+"="+wert)
			want := []model.SonstigeOption{{Name: name, Wert: wert}}
			if !reflect.DeepEqual(u.Optionen.Sonstige, want) || u.Blaettern != (model.Blaettern{}) {
				t.Errorf("%s=%s: Sonstige %+v, Blättern %+v; erwartet %+v ohne Blättern", name, wert, u.Optionen.Sonstige, u.Blaettern, want)
			}
			n++
		}
	}
	if n != 6+2*6 {
		t.Errorf("Menge %d, erwartet 18", n)
	}
}
