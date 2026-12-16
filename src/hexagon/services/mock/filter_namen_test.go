package mock_test

import (
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// fnStelle ist ein Filter mit Name allein im Argument einer Funktion, verknüpft mit einer unbekannten Property.
type fnStelle struct {
	name string
	a    model.FilterAusdruck // der Baum ohne die unbekannte Property
	o    model.Optionen
}

// fnRedigiertStellen sind die Stellen von Name allein im Argument einer Funktion oder als Eigenschaft von `in`: die neun
// Argumentstellen der sechs Funktionen, zwei in der Tiefe (eine Funktion im Argument einer Funktion, unter not) und `in` allein und
// unter not. Jede Stelle trägt zusätzlich eine unbekannte Property: fehlt die Prüfung des Dienstes an der Stelle, meldet der
// Interpreter ODR-E6005 statt ODR-E9001.
func fnRedigiertStellen() []fnStelle {
	name := model.FilterEigenschaft{Name: "Name"}
	text := model.FilterLiteral{Literal: model.Literal{Art: model.LiteralZeichenkette, Text: "'a'"}}
	unbekannt := vergleich(model.VergleichEq, "Unbekannt", model.Literal{Art: model.LiteralZahl, Text: "1"})
	stelle := func(n string, a model.FilterAusdruck) fnStelle {
		return fnStelle{n, a, model.Optionen{Filter: filterOpt(model.FilterVerknuepfung{Op: model.VerknuepfungUnd, Links: a, Rechts: unbekannt})}}
	}
	var r []fnStelle
	for _, n := range []model.FunktionName{model.FunktionTolower, model.FunktionToupper, model.FunktionTrim} {
		r = append(r, stelle(string(n)+"(Name) eq 'a'", model.FilterVergleich{Op: model.VergleichEq, Links: model.FilterFunktion1{Name: n, Argument: name}, Rechts: text}))
	}
	for _, n := range []model.FunktionName{model.FunktionSubstringof, model.FunktionStartswith, model.FunktionEndswith} {
		r = append(r, stelle(string(n)+"(Name,'a')", model.FilterFunktion2{Name: n, Erstes: name, Zweites: text}),
			stelle(string(n)+"('a',Name)", model.FilterFunktion2{Name: n, Erstes: text, Zweites: name}))
	}
	tief := model.FilterFunktion2{Name: model.FunktionSubstringof, Erstes: text,
		Zweites: model.FilterFunktion1{Name: model.FunktionTolower, Argument: model.FilterFunktion1{Name: model.FunktionTrim, Argument: name}}}
	in := model.FilterIn{Eigenschaft: name, Werte: []model.Literal{text.Literal, {Art: model.LiteralZeichenkette, Text: "'b'"}}}
	return append(r, stelle("substringof('a',tolower(trim(Name)))", tief), stelle("not substringof('a',tolower(trim(Name)))", model.FilterNicht{Operand: tief}),
		stelle("Name in ('a','b')", in), stelle("not (Name in ('a','b'))", model.FilterNicht{Operand: in}))
}

// TestRedigiertImArgument hält F4 (SPEC-196 Nr. 4 e, SPEC-165 Nr. 5): ein Wert `redigiert` in einer Property, die allein im Argument
// einer Funktion oder als Eigenschaft von `in` steht, ist ODR-E9001 vor der Auswertung, an jeder der 13 Stellen, auch bei nur einer
// Entity unter dreien; der
// Schreiber wird nicht gerufen. Ohne den Wert und ohne die unbekannte Property gilt derselbe Baum.
func TestRedigiertImArgument(t *testing.T) {
	stellen := fnRedigiertStellen()
	for _, s := range stellen {
		u := leseUmg(t)
		u.en.setze(setProducts,
			eintrag(setProducts, "1", `{"Id":1,"Name":"a","Count":1}`, alleNamen()...),
			eintrag(setProducts, "2", `{"Id":2,"Name":"`+model.Marker+`","Count":2}`, alleNamen()...),
			eintrag(setProducts, "3", `{"Id":3,"Name":"b","Count":3}`, alleNamen()...))
		u.menge(s.o)
		_, err := u.leseGET()
		_ = erwarteFehler(t, s.name, err, model.CodeE9001)
		if u.p.anzahl("Schreiber.SchreibeCollection") != 0 {
			t.Errorf("%s: der Schreiber wurde gerufen", s.name)
		}
		u = leseUmg(t)
		u.menge(model.Optionen{Filter: filterOpt(s.a)})
		if _, err := u.leseGET(); err != nil {
			t.Errorf("%s ohne redigiert: %v", s.name, err)
		}
	}
	if len(stellen) != 13 {
		t.Errorf("%d Stellen, erwartet 13", len(stellen))
	}
}
