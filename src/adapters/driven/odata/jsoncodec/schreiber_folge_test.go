package jsoncodec_test

import (
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// TestFolgeLinkAbgelehnt (B12, SPEC-177 Nr. 3): der Schreiber der Version 4 lehnt jeden nichtleeren `FolgeLink` mit `ErrUngueltig` ab,
// auch einen Link, der nach Wurzel und Set aussieht, in jeder Stufe der Metadaten und mit und ohne Anzahl; der leere Link ändert
// die Ausgabe nicht. Menge 4 Links x 5 Accept x 2 Anzahlen + 5 x 2.
func TestFolgeLinkAbgelehnt(t *testing.T) {
	links := []string{wurzel + "/Produkte?$skiptoken=a", "x", " ", wurzel + "/Produkte?$top=1&$skiptoken=Zm9v"}
	accepts := [][]string{
		nil, {"application/json"}, {"application/json;odata.metadata=none"}, {"application/json;odata.metadata=minimal"},
		{"application/json;odata.metadata=full"},
	}
	n := 0
	for _, link := range links {
		for _, accept := range accepts {
			for _, anzahl := range []model.Anzahl{{}, {Vorhanden: true, Wert: 3}} {
				c := gutCollection()
				c.FolgeLink, c.Accept, c.Anzahl = link, accept, anzahl
				collectionScheitert(t, "Link "+link, c)
				n++
			}
		}
	}
	for _, accept := range accepts {
		for _, anzahl := range []model.Anzahl{{}, {Vorhanden: true, Wert: 3}} {
			c := gutCollection()
			c.Accept, c.Anzahl = accept, anzahl
			ohne := collectionBody(t, "ohne Link", c)
			c.FolgeLink = ""
			if collectionBody(t, "leerer Link", c) != ohne {
				t.Errorf("der leere Link ändert die Ausgabe")
			}
			n++
		}
	}
	if n != 4*5*2+5*2 {
		t.Errorf("Menge %d, erwartet 50", n)
	}
}
