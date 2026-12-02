package jsoncodecv2

import "strings"

// eingabeContentTypeGueltig prüft die Kopfzeilen Content-Type nach SPEC-172 Nr. 8 b mit SPEC-181 Nr. 1: genau eine Zeile, deren
// Medientyp `application/json` ist, und jedes Vorkommen von `charset` mit dem Wert `utf-8`; die Schreibweise zählt nur in ASCII
// nicht. Jeder andere Parameter, auch `odata=verbose`, ist ohne Wirkung; Atom und XML sind andere Medientypen.
func eingabeContentTypeGueltig(zeilen []string) bool {
	if len(zeilen) != 1 {
		return false
	}
	teile := strings.Split(zeilen[0], ";")
	if !eingabeGleichASCII(eingabeRand(teile[0]), "application/json") {
		return false
	}
	for _, teil := range teile[1:] {
		name, wert, hatWert := strings.Cut(teil, "=")
		if !eingabeGleichASCII(eingabeRand(name), "charset") {
			continue
		}
		if !hatWert || !eingabeGleichASCII(eingabeRand(wert), "utf-8") {
			return false
		}
	}
	return true
}

// eingabeRand entfernt Leerzeichen und Tabulatoren am Rand.
func eingabeRand(s string) string { return strings.Trim(s, " \t") }

// eingabeGleichASCII vergleicht ohne Beachtung der Schreibweise der ASCII-Buchstaben; ein anderes Zeichen wird nicht gefaltet
// (kein U+017F für `s`). soll steht in Kleinbuchstaben.
func eingabeGleichASCII(s, soll string) bool {
	if len(s) != len(soll) {
		return false
	}
	for i := range len(s) {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		if c != soll[i] {
			return false
		}
	}
	return true
}
