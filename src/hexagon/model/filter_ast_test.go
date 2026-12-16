package model_test

import (
	"reflect"
	"slices"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// flGestalt meldet jede Slice, Map, jeden Zeiger, Kanal und jede Funktion im Typ, auch in verschachtelten Strukturen; Schnittstellen
// sind die Kinder des Baums und führen nicht weiter (SPEC-165 Nr. 2).
func flGestalt(t *testing.T, typ reflect.Type, pfad string) {
	t.Helper()
	switch typ.Kind() {
	case reflect.Pointer, reflect.Slice, reflect.Map, reflect.Chan, reflect.Func, reflect.UnsafePointer, reflect.Array:
		t.Errorf("%s: %s im Typ", pfad, typ.Kind())
	case reflect.Struct:
		for i := range typ.NumField() {
			flGestalt(t, typ.Field(i).Type, pfad+"."+typ.Field(i).Name)
		}
	}
}

// TestFilterNurWerte (SPEC-165 Nr. 2, 4 und 6, Zeile 33, F1): die acht Knotentypen enthalten keine Slice, keine Map, keinen Zeiger,
// keinen Kanal, keine Funktion und kein Array, auch nicht verschachtelt; der neunte, FilterIn, trägt allein in `Werte` einen
// Slice, dessen Elemente Literale ohne diese Formen sind, und hat sonst nur `Eigenschaft`. Menge 8 Typen und 1 Knoten mit Slice.
func TestFilterNurWerte(t *testing.T) {
	typen := []reflect.Type{reflect.TypeOf(model.FilterVergleich{}), reflect.TypeOf(model.FilterVerknuepfung{}),
		reflect.TypeOf(model.FilterNicht{}), reflect.TypeOf(model.FilterEigenschaft{}), reflect.TypeOf(model.FilterLiteral{}),
		reflect.TypeOf(model.FilterNull{}), reflect.TypeOf(model.FilterFunktion1{}), reflect.TypeOf(model.FilterFunktion2{})}
	for _, typ := range typen {
		flGestalt(t, typ, typ.Name())
	}
	if len(typen) != 8 {
		t.Fatal(len(typen))
	}
	in := reflect.TypeOf(model.FilterIn{})
	if in.NumField() != 2 {
		t.Fatalf("FilterIn hat %d Felder, erwartet 2", in.NumField())
	}
	for i := range in.NumField() {
		f := in.Field(i)
		switch f.Name {
		case "Eigenschaft":
			flGestalt(t, f.Type, "FilterIn.Eigenschaft")
		case "Werte":
			if f.Type.Kind() != reflect.Slice {
				t.Errorf("FilterIn.Werte ist %s, erwartet eine Slice", f.Type.Kind())
				continue
			}
			flGestalt(t, f.Type.Elem(), "FilterIn.Werte[]")
		default:
			t.Errorf("FilterIn hat das Feld %s", f.Name)
		}
	}
}

// TestFilterKnoten (Zeile 33, F1): neun Wertetypen erfüllen FilterAusdruck, die acht Operatoren und die sechs Namen der Funktionen
// tragen ihren Text in Kleinbuchstaben. Menge 23.
func TestFilterKnoten(t *testing.T) {
	knoten := []model.FilterAusdruck{model.FilterVergleich{}, model.FilterVerknuepfung{}, model.FilterNicht{}, model.FilterEigenschaft{},
		model.FilterLiteral{}, model.FilterNull{}, model.FilterFunktion1{}, model.FilterFunktion2{}, model.FilterIn{}}
	for _, k := range knoten {
		if k == nil {
			t.Error("Knoten nil")
		}
	}
	vergleich := []struct {
		op   model.VergleichOp
		text string
	}{{model.VergleichEq, "eq"}, {model.VergleichNe, "ne"}, {model.VergleichGt, "gt"}, {model.VergleichGe, "ge"},
		{model.VergleichLt, "lt"}, {model.VergleichLe, "le"}}
	verknuepfung := []struct {
		op   model.VerknuepfungOp
		text string
	}{{model.VerknuepfungUnd, "and"}, {model.VerknuepfungOder, "or"}}
	for _, v := range vergleich {
		if string(v.op) != v.text {
			t.Errorf("Vergleich %q statt %q", v.op, v.text)
		}
	}
	for _, v := range verknuepfung {
		if string(v.op) != v.text {
			t.Errorf("Verknüpfung %q statt %q", v.op, v.text)
		}
	}
	funktionen := map[model.FunktionName]string{model.FunktionTolower: "tolower", model.FunktionToupper: "toupper", model.FunktionTrim: "trim",
		model.FunktionSubstringof: "substringof", model.FunktionStartswith: "startswith", model.FunktionEndswith: "endswith"}
	for n, text := range funktionen {
		if string(n) != text {
			t.Errorf("Funktion %q statt %q", n, text)
		}
	}
	if len(knoten)+len(vergleich)+len(verknuepfung)+len(funktionen) != 23 {
		t.Fatal("Menge")
	}
}

// --- Funktionen (SPEC-165 Nr. 4 und 5) ---

func fn1(n model.FunktionName, a model.FilterAusdruck) model.FilterFunktion1 {
	return model.FilterFunktion1{Name: n, Argument: a}
}
func fn2(n model.FunktionName, e, z model.FilterAusdruck) model.FilterFunktion2 {
	return model.FilterFunktion2{Name: n, Erstes: e, Zweites: z}
}

// fnNamen1 und fnNamen2 sind die drei Namen je Typ der Funktion (SPEC-165 Nr. 4).
func fnNamen1() []model.FunktionName {
	return []model.FunktionName{model.FunktionTolower, model.FunktionToupper, model.FunktionTrim}
}
func fnNamen2() []model.FunktionName {
	return []model.FunktionName{model.FunktionSubstringof, model.FunktionStartswith, model.FunktionEndswith}
}

// fnStelle ist eine Argumentstelle einer Funktion; baue setzt x an die Stelle und rest an die andere eines FilterFunktion2,
// wurzel macht daraus eine gültige Wurzel: FilterFunktion1 im Vergleich mit einer Zeichenkette, FilterFunktion2 allein.
type fnStelle struct {
	name   string
	zwei   bool
	baue   func(x, rest model.FilterAusdruck) model.FilterAusdruck
	wurzel func(x, rest model.FilterAusdruck) model.FilterAusdruck
}

// fnStellen sind die neun Argumentstellen der sechs Funktionen: je eine von tolower, toupper, trim, je zwei von substringof,
// startswith, endswith.
func fnStellen() []fnStelle {
	var r []fnStelle
	for _, n := range fnNamen1() {
		baue := func(x, _ model.FilterAusdruck) model.FilterAusdruck { return fn1(n, x) }
		r = append(r, fnStelle{string(n) + "(x)", false, baue,
			func(x, rest model.FilterAusdruck) model.FilterAusdruck { return vgl("eq", baue(x, rest), litText()) }})
	}
	for _, n := range fnNamen2() {
		vorn := func(x, rest model.FilterAusdruck) model.FilterAusdruck { return fn2(n, x, rest) }
		hinten := func(x, rest model.FilterAusdruck) model.FilterAusdruck { return fn2(n, rest, x) }
		r = append(r, fnStelle{string(n) + "(x,_)", true, vorn, vorn}, fnStelle{string(n) + "(_,x)", true, hinten, hinten})
	}
	return r
}

// TestFilterFunktionWert (F1, SPEC-165 Nr. 1, 2, 4): zwei unabhängig gebaute gleiche Bäume mit Funktionen sind DeepEqual, je Paar
// der Namen beider Typen, und Bäume mit verschiedenem Namen nicht; eine Kopie teilt nichts: Änderungen an Name und Kindern der
// Kopie (Argument, Erstes, Zweites, auch in der Tiefe) lassen das Original unverändert.
func TestFilterFunktionWert(t *testing.T) {
	baue := func(n1, n2 model.FunktionName) model.FilterAusdruck {
		return fn2(n2, fn1(n1, prop("Name")), fn1(n1, fn1(n1, litText())))
	}
	n := 0
	for i, n1 := range fnNamen1() {
		for j, n2 := range fnNamen2() {
			if !reflect.DeepEqual(baue(n1, n2), baue(n1, n2)) {
				t.Errorf("%s %s: gleiche Bäume ungleich", n1, n2)
			}
			if reflect.DeepEqual(baue(n1, n2), baue(fnNamen1()[(i+1)%3], n2)) || reflect.DeepEqual(baue(n1, n2), baue(n1, fnNamen2()[(j+1)%3])) {
				t.Errorf("%s %s: Bäume mit verschiedenem Namen gleich", n1, n2)
			}
			n++
		}
	}
	orig := fn1(model.FunktionTolower, fn2(model.FunktionStartswith, fn1(model.FunktionTolower, prop("A")), fn1(model.FunktionTrim, prop("B"))))
	soll := fn1(model.FunktionTolower, fn2(model.FunktionStartswith, fn1(model.FunktionTolower, prop("A")), fn1(model.FunktionTrim, prop("B"))))
	kopie := orig
	innen := kopie.Argument.(model.FilterFunktion2)
	innen.Name = model.FunktionEndswith
	innen.Erstes = prop("X")
	tief := innen.Zweites.(model.FilterFunktion1)
	tief.Name, tief.Argument = model.FunktionToupper, prop("Y")
	innen.Zweites = tief
	kopie.Argument = innen
	kopie.Name = model.FunktionTrim
	if !reflect.DeepEqual(orig, soll) || reflect.DeepEqual(kopie, soll) {
		t.Errorf("die Kopie teilt etwas: %+v", orig)
	}
	if n != 9 {
		t.Errorf("%d Fälle", n)
	}
}

// fnBaum ist ein erzeugter Baum mit der Liste der Namen, die er in der Folge des Textes trägt; die Liste entsteht beim Bau aus
// den Listen der Kinder (Orakel ohne Code des Modells).
type fnBaum struct {
	a     model.FilterAusdruck
	namen []string
}

// fnBlaetter sind die Blätter des Generators: zwei Namen, ein FilterIn über einem Namen mit Werten (die Werte tragen keinen Namen
// bei), ein Literal, null, ein Kind nil, ein Zeiger und ein fremder Knoten (die letzten drei tragen keinen Namen bei, SPEC-165
// Nr. 5).
func fnBlaetter() []fnBaum {
	return []fnBaum{{prop("A"), []string{"A"}}, {prop("B"), []string{"B"}}, {inK("I", inZk("A"), inZk("B")), []string{"I"}},
		{litText(), nil}, {nul(), nil}, {nil, nil}, {&model.FilterEigenschaft{Name: "Z"}, nil}, {fremderKnoten{}, nil}}
}

// fnInnere bildet aus der Menge der Teilbäume jeden Knoten mit Kind: not (Operand), FilterFunktion1 (Argument), Vergleich und
// Verknüpfung (Links, Rechts), FilterFunktion2 (Erstes, Zweites); der Name der Funktion wechselt mit der Stelle in der Menge.
func fnInnere(s []fnBaum) []fnBaum {
	var r []fnBaum
	cat := func(a, b []string) []string { return append(append([]string{}, a...), b...) }
	for i, x := range s {
		r = append(r, fnBaum{nicht(x.a), x.namen}, fnBaum{fn1(fnNamen1()[i%3], x.a), x.namen})
		for j, y := range s {
			r = append(r, fnBaum{vgl("eq", x.a, y.a), cat(x.namen, y.namen)}, fnBaum{verk("or", x.a, y.a), cat(x.namen, y.namen)},
				fnBaum{fn2(fnNamen2()[(i+j)%3], x.a, y.a), cat(x.namen, y.namen)})
		}
	}
	return r
}

// fnGenerator sind die Bäume bis Tiefe 3: Blätter, Knoten über Blättern, Knoten über Bäumen bis Tiefe 2.
func fnGenerator() []fnBaum {
	s1 := fnBlaetter()
	s2 := append(append([]fnBaum{}, s1...), fnInnere(s1)...)
	return append(append([]fnBaum{}, s2...), fnInnere(s2)...)
}

// fnGeneratorMenge ist die Zählprüfung: |S1| = 8, |S2| = 8 + 8·2 + 8²·3 = 216, |S3| = 216 + 216·2 + 216²·3 = 140616.
const fnGeneratorMenge = 140616

// TestFilterNamen (F2, SPEC-165 Nr. 5): FilterNamen liefert für jeden erzeugten Baum bis Tiefe 3 über alle Kindstellen der acht
// Typen mit Kindern (Links, Rechts, Operand, Argument, Erstes, Zweites) und mit FilterIn als Blatt die Namen in der Folge des
// Textes mit Wiederholung; nil, Zeiger und
// fremder Knoten tragen nichts bei. Dazu Goldens: ein Name zweimal, ohne Eigenschaft leer.
func TestFilterNamen(t *testing.T) {
	baeume := fnGenerator()
	fehler := 0
	for _, b := range baeume {
		if got := model.FilterNamen(b.a); !slices.Equal(got, b.namen) {
			if fehler++; fehler <= 10 {
				t.Errorf("%#v: %v, erwartet %v", b.a, got, b.namen)
			}
		}
	}
	if fehler > 0 || len(baeume) != fnGeneratorMenge {
		t.Errorf("%d Abweichungen, %d Bäume", fehler, len(baeume))
	}
	for _, g := range []struct {
		a    model.FilterAusdruck
		soll []string
	}{
		{fn2(model.FunktionSubstringof, prop("N"), fn1(model.FunktionTolower, prop("N"))), []string{"N", "N"}},
		{verk("and", vgl("eq", prop("A"), prop("B")), fn2(model.FunktionEndswith, prop("C"), prop("A"))), []string{"A", "B", "C", "A"}},
		{fn2(model.FunktionStartswith, litText(), nul()), nil},
		{nil, nil},
	} {
		if got := model.FilterNamen(g.a); !slices.Equal(got, g.soll) {
			t.Errorf("%#v: %v, erwartet %v", g.a, got, g.soll)
		}
	}
}
