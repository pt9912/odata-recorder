package mock_test

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/inbound"
	"github.com/pt9912/odata-recorder/src/hexagon/services/mock"
)

// TestSnapshotGrenzorte führt die reine W-Grenzentscheidung für sämtliche Namen und Nichtleer-Orte bis zum Parserbudget.
func TestSnapshotGrenzorte(t *testing.T) {
	namen := []string{""}
	for _, c := range []byte("paging") {
		varianten := []string{string(c), fmt.Sprintf("%%%02X", c)}
		klein := fmt.Sprintf("%%%02x", c)
		if klein != varianten[1] {
			varianten = append(varianten, klein)
		}
		var weitere []string
		for _, p := range namen {
			for _, v := range varianten {
				weitere = append(weitere, p+v)
			}
		}
		namen = weitere
	}
	gesehen := map[string]bool{}
	for _, name := range namen {
		s, e := url.QueryUnescape(name)
		if e != nil || s != "paging" || gesehen[name] {
			t.Fatalf("Name %q: %q %v", name, s, e)
		}
		gesehen[name] = true
	}
	if len(namen) != 96 {
		t.Fatalf("Namensklasse %d", len(namen))
	}
	anzahl := 0
	for n := 1; n <= 64; n++ {
		seg := make([]string, n)
		for i := range seg {
			seg[i] = fmt.Sprintf("sap-%d=x", i)
		}
		for p := range n {
			alt := seg[p]
			for _, name := range namen {
				seg[p] = name + "=snapshot"
				roh := "&" + strings.Join(seg, "&&") + "&"
				for _, w := range []int{299999, 300000, 300001} {
					anzahl++
					e := mock.SnapshotGrenze(w, roh)
					if w <= 300000 {
						if e != nil {
							t.Fatalf("W %d an %d: %v", w, p, e)
						}
						continue
					}
					var k *model.KompatFehler
					var f *inbound.Fehler
					if !errors.As(e, &f) || f.Code != model.CodeE6006 || f.Status != 501 || !errors.As(e, &k) || k.Ursache != model.KompatOption || k.Ort != fmt.Sprintf("query/%d", p+1) {
						t.Fatalf("W %d Name %s an %d/%d: %v", w, name, p, n, e)
					}
				}
			}
			seg[p] = alt
		}
	}
	if anzahl != 599040 {
		t.Fatalf("Raster %d", anzahl)
	}
}
