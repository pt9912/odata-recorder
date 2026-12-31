package jsoncodecv2

import (
	"context"
	"unicode"
	"unicode/utf8"
)

// Geschaeftsschluessel schreibt die wirksamen Schlüsselnamen in ihrer Deklarationsfolge (SPEC-198 Nr. 4 b).
func (*Schreiber) Geschaeftsschluessel(ctx context.Context, namen []string) ([]byte, error) {
	if ctx == nil {
		return nil, ungueltig("Kontext fehlt")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var a ausgabe
	a.roh(`{"d":{"businessKeys":[`)
	for i, name := range namen {
		if !schluesselName(name) {
			return nil, ungueltig("Ungültiger Schlüsselname")
		}
		if i > 0 {
			a.roh(",")
		}
		a.text(name)
	}
	a.roh(`]}}`)
	return a.ergebnis()
}

func schluesselName(name string) bool {
	if name == "" || utf8.RuneCountInString(name) > 128 {
		return false
	}
	for i, r := range name {
		if r != '_' && !unicode.IsLetter(r) && (i == 0 || !unicode.IsDigit(r)) {
			return false
		}
	}
	return true
}
