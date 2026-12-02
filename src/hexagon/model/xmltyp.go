package model

import "strings"

// medienTyp ist der Media-Type eines Werts von Content-Type (SPEC-118 Nr. 3, erster Satz): der
// Text bis zum ersten `;`, ohne Leerzeichen und Tabulatoren an den Rändern, ASCII-klein.
func medienTyp(wert string) string {
	mt, _, _ := strings.Cut(wert, ";")
	return asciiKlein(strings.Trim(mt, " \t"))
}

// XMLTyp meldet, ob der Media-Type eines Werts von Content-Type ein XML-Typ ist (SPEC-118 Nr. 3):
// `application/xml`, `text/xml`, `application/<x>+xml` und `text/<x>+xml` mit nichtleerem <x>,
// dessen Bytes nicht geprüft werden. Parameter haben keine Wirkung. Die Menge steht allein hier;
// der Redaktor und die Auswahl des Imports (SPEC-127 Nr. 8 g) rufen diese Funktion.
func XMLTyp(wert string) bool {
	mt := medienTyp(wert)
	for _, ober := range []string{"application/", "text/"} {
		rest, ok := strings.CutPrefix(mt, ober)
		if !ok {
			continue
		}
		if rest == "xml" {
			return true
		}
		x, ok := strings.CutSuffix(rest, "+xml")
		return ok && x != ""
	}
	return false
}
