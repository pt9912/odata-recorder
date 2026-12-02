package model_test

import (
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// xmlTypFormen sind die Formen eines Media-Type im Wert von Content-Type (SPEC-118 Nr. 3, erster
// Satz): drei Schreibweisen mal fünf Ränder aus Leerzeichen und Tabulator (links und rechts
// gleich) mal drei Parameterfolgen (45).
func xmlTypFormen(mt string) []string {
	var out []string
	gemischt := []byte(mt)
	for i := 0; i < len(gemischt); i += 2 {
		if c := gemischt[i]; c >= 'a' && c <= 'z' {
			gemischt[i] = c - ('a' - 'A')
		}
	}
	for _, s := range []string{mt, strings.ToUpper(mt), string(gemischt)} {
		for _, rand := range []string{"", " ", "\t", " \t", "\t "} {
			for _, par := range []string{"", ";charset=iso-8859-1", "; odata.metadata=full;charset=utf-8"} {
				out = append(out, rand+s+rand+par)
			}
		}
	}
	return out
}

// TestXMLTyp (X1, SPEC-118 Nr. 3): XMLTyp ist wahr genau für die fünf positiven Typen und falsch
// für die elf negativen, je in 45 Formen (720); dazu ein Rand aus anderem Leerraum, der nicht
// befreit wird (10). Die Listen sind Literale, kein Code des Lesers.
func TestXMLTyp(t *testing.T) {
	positiv := []string{"application/xml", "text/xml", "application/atom+xml", "text/a+xml", "application/x+xml"}
	negativ := []string{"application/xml-dtd", "application/+xml", "text/+xml", "image/svg+xml", "+xml", "xml",
		"application/xmlx", "application/a+xmlx", "text/plain", "application/json", ""}
	n := 0
	for _, liste := range []struct {
		typen []string
		soll  bool
	}{{positiv, true}, {negativ, false}} {
		for _, mt := range liste.typen {
			for _, wert := range xmlTypFormen(mt) {
				n++
				if got := model.XMLTyp(wert); got != liste.soll {
					t.Errorf("XMLTyp(%q) = %v, erwartet %v", wert, got, liste.soll)
				}
			}
		}
	}
	for _, mt := range positiv {
		for _, rand := range []string{"\r", "\n"} {
			n++
			if model.XMLTyp(rand + mt) {
				t.Errorf("XMLTyp(%q) ist wahr", rand+mt)
			}
		}
	}
	if n != 16*45+10 {
		t.Errorf("Menge %d, erwartet %d", n, 16*45+10)
	}
}
