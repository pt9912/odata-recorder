package model

import (
	"strings"
	"unicode"
)

// funktion1Wert wertet tolower, toupper und trim aus (SPEC-191 Nr. 2 d): das Argument ist ein Wert der Art `string` oder
// `null`; ist es `null`, ist das Ergebnis `null`, sonst ein Wert der Art `string`.
func funktion1Wert(n FilterFunktion1, e Entity) (Wert, error) {
	a, err := filterWert(n.Argument, e)
	if err != nil {
		return Wert{}, err
	}
	if err := verlangeText(a); err != nil {
		return Wert{}, err
	}
	var f func(string) string
	switch n.Name {
	case FunktionTolower:
		f = func(s string) string { return strings.Map(unicode.ToLower, s) }
	case FunktionToupper:
		f = func(s string) string { return strings.Map(unicode.ToUpper, s) }
	case FunktionTrim:
		f = func(s string) string { return strings.TrimFunc(s, unicode.IsSpace) }
	default:
		return Wert{}, formFehler("Name der Funktion")
	}
	if a.Art == ArtNull {
		return Wert{Art: ArtNull}, nil
	}
	return Wert{Art: ArtString, Text: f(a.Text)}, nil
}

// funktion2Wert wertet substringof, startswith und endswith aus (SPEC-191 Nr. 2 d): beide Argumente werden ausgewertet, auch
// nach einem `null`; ist eines `null`, ist das Ergebnis unbekannt (der Wert `null`), sonst `boolean`.
func funktion2Wert(n FilterFunktion2, e Entity) (Wert, error) {
	erstes, zweites, err := operanden2(n.Erstes, n.Zweites, e)
	if err != nil {
		return Wert{}, err
	}
	if err := verlangeText(erstes); err != nil {
		return Wert{}, err
	}
	if err := verlangeText(zweites); err != nil {
		return Wert{}, err
	}
	var f func(erstes, zweites string) bool
	switch n.Name {
	case FunktionSubstringof:
		f = func(erstes, zweites string) bool { return strings.Contains(zweites, erstes) }
	case FunktionStartswith:
		f = strings.HasPrefix
	case FunktionEndswith:
		f = strings.HasSuffix
	default:
		return Wert{}, formFehler("Name der Funktion")
	}
	if erstes.Art == ArtNull || zweites.Art == ArtNull {
		return Wert{Art: ArtNull}, nil
	}
	if f(erstes.Text, zweites.Text) {
		return wahrheitAlsWert(WahrheitWahr), nil
	}
	return wahrheitAlsWert(WahrheitFalsch), nil
}

// verlangeText lässt die Arten `string` und `null` durch; jede andere Art, auch `redigiert`, ist ein Programmfehler
// (SPEC-190 Nr. 3 g).
func verlangeText(w Wert) error {
	if w.Art != ArtString && w.Art != ArtNull {
		return formFehler("Argument der Funktion ist kein Text")
	}
	return nil
}
