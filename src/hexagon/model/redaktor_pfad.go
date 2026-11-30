package model

import (
	"iter"
	"net/url"
	"slices"
	"strings"
)

// Die Regeln, die RedigiereBody aus dem OData-Pfad ableitet (SPEC-118 Nr. 3 und 12, LH-FA-14). Beide vergleichen die Teile des
// Pfads in der Vergleichsform von pfadTeile (Nr. 14); ein leerer Pfad trifft keine von ihnen. TextZiel, der Match-Key und die
// Weiterleitung lesen diese Teile nicht.

// pfadTeile liefert für jeden nichtleeren Teil des Pfads, in dessen Reihenfolge, die Vergleichsform (SPEC-118 Nr. 14). Ob ein
// Teil leer ist, entscheidet der Teil, nicht die Vergleichsform: diese kann leer sein.
func pfadTeile(pfad string) iter.Seq[string] {
	return func(yield func(string) bool) {
		for segment := range strings.SplitSeq(pfad, "/") {
			for _, teil := range teileAusserhalbHochkommas(prozentDekodiert(prozentDekodiert(segment))) {
				if teil != "" && !yield(vergleichsform(teil)) {
					return
				}
			}
		}
	}
}

// prozentDekodiert ist ein Durchgang der %XX-Dekodierung; ist die Kodierung ungültig, bleibt der Text, wie er ist.
func prozentDekodiert(text string) string {
	if d, err := url.PathUnescape(text); err == nil {
		return d
	}
	return text
}

// teileAusserhalbHochkommas teilt an `/` und `\`, außer zwischen einfachen Hochkommas; jedes `'` schaltet um, und der Text
// beginnt außerhalb.
func teileAusserhalbHochkommas(text string) []string {
	var teile []string
	anfang, innen := 0, false
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case '\'':
			innen = !innen
		case '/', '\\':
			if !innen {
				teile = append(teile, text[anfang:i])
				anfang = i + 1
			}
		}
	}
	return append(teile, text[anfang:])
}

// vergleichsform ist der Text vor dem ersten `(` oder `;`, am Ende ohne jedes Byte bis 0x20 und ohne `.`.
func vergleichsform(teil string) string {
	if i := strings.IndexAny(teil, "(;"); i >= 0 {
		teil = teil[:i]
	}
	for teil != "" && (teil[len(teil)-1] <= 0x20 || teil[len(teil)-1] == '.') {
		teil = teil[:len(teil)-1]
	}
	return teil
}

// batchPfad sagt, ob die Vergleichsform eines Teils an beliebiger Stelle ohne Beachtung der ASCII-Schreibweise `$batch` ist
// (SPEC-118 Nr. 3).
func batchPfad(pfad string) bool {
	for form := range pfadTeile(pfad) {
		if asciiKlein(form) == "$batch" {
			return true
		}
	}
	return false
}

// geheimnisPfad sagt, ob die Vergleichsform eines Teils ab dem zweiten ein Muster trifft (SPEC-118 Nr. 12). Eine leere
// Vergleichsform und eine mit `$` am Anfang treffen kein Muster, weil die Form `$..name` beides nicht zulässt.
func geheimnisPfad(pfad string, pfade []JSONPfad) bool {
	erstes := true
	for form := range pfadTeile(pfad) {
		if erstes {
			erstes = false
			continue
		}
		if slices.ContainsFunc(pfade, func(p JSONPfad) bool { return p.Passt(form) }) {
			return true
		}
	}
	return false
}
