package model_test

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// Die Tests des Knotens FilterIn (SPEC-165 Nr. 6): Namen, Typprüfung (SPEC-167 Nr. 3 f, 7) und Auswertung (SPEC-191 Nr. 2 e). Die
// Orakel sind Listen aus dem Wortlaut der Spezifikation, nie der Code des Pakets.

// inK baut `Eigenschaft in Werte`.
func inK(name string, werte ...model.Literal) model.FilterIn {
	return model.FilterIn{Eigenschaft: prop(name), Werte: werte}
}

// inL ist ein Literal der Art mit dem Text.
func inL(art model.LiteralArt, text string) model.Literal { return model.Literal{Art: art, Text: text} }

// inZk, inZahl sind Literale der Arten Zeichenkette (mit Anführungszeichen) und Zahl.
func inZk(s string) model.Literal   { return inL(model.LiteralZeichenkette, "'"+s+"'") }
func inZahl(s string) model.Literal { return inL(model.LiteralZahl, s) }

// inWiederholt ist n Mal l.
func inWiederholt(l model.Literal, n int) []model.Literal {
	out := make([]model.Literal, n)
	for i := range out {
		out[i] = l
	}
	return out
}

// inAnPosition ist eine Liste aus n Elementen von grund, an der Stelle pos steht l.
func inAnPosition(grund, l model.Literal, n, pos int) []model.Literal {
	out := inWiederholt(grund, n)
	out[pos] = l
	return out
}

// inArten sind die sechs Literalarten mit einem gültigen Wert je Art.
func inArten() map[model.LiteralArt]model.Literal {
	return map[model.LiteralArt]model.Literal{
		model.LiteralZeichenkette: inZk("x"), model.LiteralWahrheitswert: inL(model.LiteralWahrheitswert, "true"), model.LiteralZahl: inZahl("1"),
		model.LiteralGUID: inL(model.LiteralGUID, "00000000-0000-0000-0000-000000000000"), model.LiteralDatum: inL(model.LiteralDatum, "2020-01-01"),
		model.LiteralZeitpunkt: inL(model.LiteralZeitpunkt, "2020-01-01T00:00:00Z"),
	}
}

// inEigenschaften sind die acht Properties von typMit mit der Art des Literals ihrer Klasse (SPEC-166 Nr. 2), aus dem Wortlaut.
func inEigenschaften() []struct {
	name string
	art  model.LiteralArt
} {
	return []struct {
		name string
		art  model.LiteralArt
	}{
		{"Name", model.LiteralZeichenkette}, {"Active", model.LiteralWahrheitswert}, {"Id", model.LiteralZahl}, {"Big", model.LiteralZahl},
		{"Price", model.LiteralZahl}, {"Ref", model.LiteralGUID}, {"Day", model.LiteralDatum}, {"At", model.LiteralZeitpunkt},
	}
}

// TestInKlassen (I8, SPEC-167 Nr. 3 f): jede der acht Properties nimmt die Literale ihrer Klasse und weist jede andere der sechs
// Arten mit `typ_unvertraeglich` ab, an jeder Stelle der Liste von drei Werten, nicht nur am ersten. Menge 144 = 8 Properties ×
// 6 Arten × 3 Stellen.
func TestInKlassen(t *testing.T) {
	n := 0
	arten := inArten()
	for _, e := range inEigenschaften() {
		for art, l := range arten {
			for pos := range 3 {
				werte := inAnPosition(arten[e.art], l, 3, pos)
				u := model.FilterTypUrsache("")
				if art != e.art {
					u = model.FilterTypUnvertraeglich
				}
				erwarte(t, e.name+" in "+strconv.Itoa(int(art))+" an Stelle "+strconv.Itoa(pos), typMit(), inK(e.name, werte...), nil, u)
				n++
			}
		}
	}
	if n != 144 {
		t.Errorf("%d Fälle, erwartet 144", n)
	}
}

// TestInBereich (I8, SPEC-167 Nr. 3 f): ein Zahlliteral gegen `Edm.Int32` und `Edm.Int64` ist ganzzahlig und im Bereich, sonst
// `literal_bereich`, je Wert der Liste an jeder Stelle (drei Werte); `Edm.Decimal` kennt keine Grenze. Menge 57 = (3 + 5 + 2 + 3 +
// 6) Werte der drei Typen × 3 Stellen.
func TestInBereich(t *testing.T) {
	faelle := []struct {
		prop      string
		gut, boes []string
	}{
		{"Id", []string{"-2147483648", "2147483647", "0"}, []string{"2147483648", "-2147483649", "1.5", "1.0", "9223372036854775807"}},
		{"Big", []string{"-9223372036854775808", "9223372036854775807"}, []string{"9223372036854775808", "-9223372036854775809", "2.5"}},
		{"Price", []string{"9223372036854775808", "1.5", "-99999999999999999999", "1.0", "0", "7"}, nil},
	}
	n := 0
	for _, f := range faelle {
		for _, text := range f.gut {
			for pos := range 3 {
				erwarte(t, f.prop+" in "+text, typMit(), inK(f.prop, inAnPosition(inZahl("1"), inZahl(text), 3, pos)...), nil, "")
				n++
			}
		}
		for _, text := range f.boes {
			for pos := range 3 {
				erwarte(t, f.prop+" in "+text, typMit(), inK(f.prop, inAnPosition(inZahl("1"), inZahl(text), 3, pos)...), nil, model.FilterLiteralBereich)
				n++
			}
		}
	}
	if n != 3*(3+5+2+3+6) {
		t.Errorf("%d Fälle", n)
	}
	// der erste Verstoß der Folge des Textes entscheidet, gleich welcher Art
	erwarte(t, "Bereich vor Klasse", typMit(), inK("Id", inZahl("1"), inZahl("2147483648"), inZk("x")), nil, model.FilterLiteralBereich)
	erwarte(t, "Klasse vor Bereich", typMit(), inK("Id", inZahl("1"), inZk("x"), inZahl("2147483648")), nil, model.FilterTypUnvertraeglich)
}

// TestInEigenschaft (I9, SPEC-167 Nr. 3 a, 3 f): die Property des Knotens wird wie an jeder Stelle geprüft, je Ursache, und vor
// den Werten; `beobachtet` wird einmal je Knoten gerufen, nicht je Wert, und nicht mehr nach einem Verstoß.
func TestInEigenschaft(t *testing.T) {
	offen := typMit()
	offen.Open = true
	nichtUnterstuetzt := typMit(model.Property{Name: "Bin", EdmType: "Edm.Binary"})
	werte := []model.Literal{inZk("x"), inZk("y")}
	faelle := []struct {
		beschr string
		typ    model.EntityType
		name   string
		beob   func(string) bool
		u      model.FilterTypUrsache
	}{
		{"unbekannt", typMit(), "Fehlt", nil, model.FilterEigenschaftUnbekannt},
		{"Navigation", typMit(), "Nav", nil, model.FilterTypNichtUnterstuetzt},
		{"Typ außerhalb der acht", nichtUnterstuetzt, "Bin", nil, model.FilterTypNichtUnterstuetzt},
		{"Name im offenen Typ", offen, "Frei", nil, model.FilterTypNichtUnterstuetzt},
		{"nicht beobachtet", typMit(), "Name", func(string) bool { return false }, model.FilterNichtBeobachtet},
		{"nicht unterstützt geht der Maske vor", nichtUnterstuetzt, "Bin", func(string) bool { return false }, model.FilterTypNichtUnterstuetzt},
		{"beobachtet", typMit(), "Name", alleBeobachtet, ""},
	}
	for _, f := range faelle {
		erwarte(t, f.beschr, f.typ, inK(f.name, werte...), f.beob, f.u)
		// der Verstoß der Property geht dem der Werte vor
		erwarte(t, f.beschr+", Wert falsch", f.typ, inK(f.name, inZahl("1")), f.beob, ersatz(f.u, model.FilterTypUnvertraeglich))
	}
	for pos := range 3 {
		var gerufen []string
		beob := func(n string) bool { gerufen = append(gerufen, n); return true }
		erwarte(t, "beobachtet einmal", typMit(), inK("Name", inAnPosition(inZk("a"), inZk("b"), 3, pos)...), beob, "")
		if !slices.Equal(gerufen, []string{"Name"}) {
			t.Errorf("beobachtet gerufen mit %v, erwartet [Name]", gerufen)
		}
	}
}

// ersatz liefert u, oder fallback, wenn u leer ist.
func ersatz(u, fallback model.FilterTypUrsache) model.FilterTypUrsache {
	if u == "" {
		return fallback
	}
	return u
}

// TestInStellen (SPEC-167 Nr. 2, 3 f): der Typ des Knotens ist Wahrheit: er gilt an jeder der acht Stellen, im Vergleich mit einem
// Wahrheitswert und mit `null`, und ist gegen jede andere Klasse `typ_unvertraeglich`, als Argument einer Funktion
// `typ_unvertraeglich` (Text verlangt).
func TestInStellen(t *testing.T) {
	in := inK("Name", inZk("a"))
	for _, s := range stellen() {
		erwarte(t, s.name, typMit(), s.baue(in), nil, "")
	}
	erwarte(t, "eq true", typMit(), vgl("eq", in, wahrLit()), nil, "")
	erwarte(t, "eq null", typMit(), vgl("eq", nul(), in), nil, "")
	for _, x := range nichtBoolesch() {
		erwarte(t, "eq gegen Nicht-Wahrheit", typMit(), vgl("eq", in, x), nil, model.FilterTypUnvertraeglich)
	}
	erwarte(t, "Argument von tolower", typMit(), vgl("eq", fn1(model.FunktionTolower, in), litText()), nil, model.FilterTypUnvertraeglich)
	erwarte(t, "Erstes von startswith", typMit(), fn2(model.FunktionStartswith, in, litText()), nil, model.FilterTypUnvertraeglich)
}

// inFremd ist ein Knoten außerhalb der neun Typen.
type inFremd struct{}

func (inFremd) IstFilterAusdruck() {}

// TestInProgrammfehler (SPEC-167 Nr. 7): ein FilterIn mit leerem Werte, mit einem Literal einer unbekannten Art (die Art `null`
// gibt es nicht) oder als Zeiger, und ein fremder Knoten sind `ErrUngueltig`, an jeder der acht Stellen; die Property geht dem
// leeren Werte vor (`FilterTypFehler`), die Folge der Werte dem Programmfehler einer späteren Stelle. Menge 7 Formen × 8 Stellen.
func TestInProgrammfehler(t *testing.T) {
	formen := map[string]model.FilterAusdruck{
		"Werte nil":         inK("Name"),
		"Werte leer":        model.FilterIn{Eigenschaft: prop("Name"), Werte: []model.Literal{}},
		"Art 0":             inK("Name", inZk("a"), inL(0, "")),
		"Art 0 allein":      inK("Name", inL(0, "x")),
		"Art 99 an letzter": inK("Name", inZk("a"), inZk("b"), inL(99, "x")),
		"Zeiger":            &model.FilterIn{Eigenschaft: prop("Name"), Werte: []model.Literal{inZk("a")}},
		"fremder Knoten":    inFremd{},
	}
	for name, f := range formen {
		for _, s := range stellen() {
			erwarteProgrammfehler(t, name+" "+s.name, typMit(), s.baue(f), nil)
		}
	}
	erwarte(t, "Property vor leerem Werte", typMit(), inK("Fehlt"), nil, model.FilterEigenschaftUnbekannt)
	erwarte(t, "Verstoß vor Programmfehler der Folge", typMit(), inK("Name", inZahl("1"), inL(0, "")), nil, model.FilterTypUnvertraeglich)
	erwarteProgrammfehler(t, "Programmfehler vor Verstoß der Folge", typMit(), inK("Name", inL(0, ""), inZahl("1")), nil)
}

// --- Namen (SPEC-165 Nr. 5) ---

// TestInNamen (I9, SPEC-165 Nr. 5): FilterNamen liefert die Eigenschaft eines FilterIn einmal an der Stelle des Knotens, an jeder
// Kindstelle, und keinen Namen aus den Werten; der Generator von TestFilterNamen führt den Knoten als Blatt.
func TestInNamen(t *testing.T) {
	in := inK("N", inZk("A"), inZk("B"))
	for _, s := range stellen() {
		if got := model.FilterNamen(s.baue(in)); !slices.Equal(got, []string{"N"}) {
			t.Errorf("%s: %v, erwartet [N]", s.name, got)
		}
	}
	got := model.FilterNamen(verk("and", vgl("eq", prop("A"), prop("B")), verk("or", in, fn2(model.FunktionEndswith, prop("C"), prop("A")))))
	if !slices.Equal(got, []string{"A", "B", "N", "C", "A"}) {
		t.Errorf("%v, erwartet [A B N C A]", got)
	}
	if got := model.FilterNamen(inK("X")); !slices.Equal(got, []string{"X"}) {
		t.Errorf("ohne Werte: %v, erwartet [X]", got)
	}
}

// --- Auswertung (SPEC-191 Nr. 2 e) ---

// inzTyp hat den Schlüssel Id und je eine Property der sieben anderen unterstützten Typen.
func inzTyp() model.EntityType {
	return model.EntityType{Name: "Ns.I", Keys: []string{"Id"}, Properties: []model.Property{
		{Name: "Id", EdmType: "Edm.Int32"}, {Name: "N", EdmType: "Edm.String"}, {Name: "B", EdmType: "Edm.Boolean"},
		{Name: "Q", EdmType: "Edm.Int64"}, {Name: "P", EdmType: "Edm.Decimal"}, {Name: "G", EdmType: "Edm.Guid"},
		{Name: "D", EdmType: "Edm.Date"}, {Name: "T", EdmType: "Edm.DateTimeOffset"},
	}}
}

// inzArt ist die Art des Wertes je Property von inzTyp.
func inzArt(name string) model.WertArt {
	return map[string]model.WertArt{"Id": model.ArtInt32, "N": model.ArtString, "B": model.ArtBoolean, "Q": model.ArtInt64,
		"P": model.ArtDecimal, "G": model.ArtGUID, "D": model.ArtDate, "T": model.ArtDateTimeOffset}[name]
}

// inzE ist eine Entity des Typs mit den Texten je Property in der Folge Id, N, B, Q, P, G, D, T; ein leerer Text ist `null`.
func inzE(id int, texte ...string) model.Entity {
	namen := []string{"Id", "N", "B", "Q", "P", "G", "D", "T"}
	e := model.Entity{Typ: "Ns.I", Schluessel: strconv.Itoa(id), Properties: []model.PropertyWert{{Name: "Id", Wert: model.Wert{Art: model.ArtInt32, Text: strconv.Itoa(id)}}}}
	for i, text := range texte {
		w := model.Wert{Art: inzArt(namen[i+1]), Text: text}
		if text == "" {
			w = model.Wert{Art: model.ArtNull}
		}
		e.Properties = append(e.Properties, model.PropertyWert{Name: namen[i+1], Wert: w})
	}
	return e
}

// inzEntities sind drei Entities: zwei mit Werten, die dritte trägt in jeder Property außer dem Schlüssel `null`.
func inzEntities() []model.Entity {
	return []model.Entity{
		inzE(1, "a", "true", "9007199254740993", "1.5", "0a1b2c3d-4e5f-6a7b-8c9d-0e1f2a3b4c5d", "2020-01-01", "2020-01-01T00:00:00Z"),
		inzE(2, "b", "false", "7", "12.25", "11111111-2222-3333-4444-555555555555", "2021-02-03", "2021-02-03T04:05:06Z"),
		inzE(3, "", "", "", "", "", "", ""),
	}
}

// inzIDs führt den Filter über FuehreAus aus und liefert die Schlüssel des Ergebnisses.
func inzIDs(t *testing.T, a model.FilterAusdruck) []string {
	t.Helper()
	r, err := model.FuehreAus(inzTyp(), inzEntities(), model.Optionen{Filter: abF(a)}, nil)
	if err != nil {
		t.Errorf("%#v: %v", a, err)
		return nil
	}
	return abIDs(r.Entities)
}

// inzTypen sind die sieben Properties mit Werten, je zwei Literale, die genau Entity 1 bzw. 2 treffen, und Füllwerte, die keine trifft.
func inzTypen() []struct {
	prop       string
	e1, e2     model.Literal
	fuellwerte []model.Literal
} {
	zahlen := func(von int) []model.Literal {
		var out []model.Literal
		for i := range 5 {
			out = append(out, inZahlI(von+i))
		}
		return out
	}
	// je Füllwert die Ziffer an der Stelle X der Vorlage
	vorlage := func(art model.LiteralArt, muster string) []model.Literal {
		var out []model.Literal
		for i := range 5 {
			out = append(out, inL(art, strings.Replace(muster, "X", strconv.Itoa(i+3), 1)))
		}
		return out
	}
	return []struct {
		prop       string
		e1, e2     model.Literal
		fuellwerte []model.Literal
	}{
		{"Id", inZahlI(1), inZahlI(2), zahlen(100)},
		{"N", inZk("a"), inZk("b"), []model.Literal{inZk("f0"), inZk("f1"), inZk("f2"), inZk("f3"), inZk("f4")}},
		{"Q", inZahl("9007199254740993"), inZahl("7"), zahlen(100)},
		{"P", inZahl("1.5"), inZahl("12.25"), zahlen(100)},
		{"G", inL(model.LiteralGUID, "0a1b2c3d-4e5f-6a7b-8c9d-0e1f2a3b4c5d"), inL(model.LiteralGUID, "11111111-2222-3333-4444-555555555555"),
			vorlage(model.LiteralGUID, "00000000-0000-0000-0000-00000000000X")},
		{"D", inL(model.LiteralDatum, "2020-01-01"), inL(model.LiteralDatum, "2021-02-03"), vorlage(model.LiteralDatum, "2019-01-0X")},
		{"T", inL(model.LiteralZeitpunkt, "2020-01-01T00:00:00Z"), inL(model.LiteralZeitpunkt, "2021-02-03T04:05:06Z"),
			vorlage(model.LiteralZeitpunkt, "2019-01-01T00:00:0XZ")},
	}
}

func inZahlI(i int) model.Literal { return inZahl(strconv.Itoa(i)) }

// TestInTrifft (I1, I13, SPEC-191 Nr. 2 e): ein Wert an jeder der fünf Stellen der Liste trifft, für jede der sieben Properties
// mit Werten (`Edm.Boolean` steht in TestInBoolean): der Wert von Entity 1, der von Entity 2 und beide an zwei Stellen; keine
// Füllwerte ergeben die leere Menge ohne Fehler. Menge 112 = 7 Properties × (5 Stellen × 3 Formen + die leere Menge).
func TestInTrifft(t *testing.T) {
	n := 0
	for _, f := range inzTypen() {
		if got := inzIDs(t, inK(f.prop, slices.Clone(f.fuellwerte)...)); len(got) != 0 {
			t.Errorf("%s ohne Treffer: %v", f.prop, got)
		}
		n++
		for pos := range 5 {
			for _, c := range []struct {
				name string
				soll []string
				pos  map[int]model.Literal
			}{
				{"Entity 1", []string{"1"}, map[int]model.Literal{pos: f.e1}},
				{"Entity 2", []string{"2"}, map[int]model.Literal{pos: f.e2}},
				{"beide", []string{"1", "2"}, map[int]model.Literal{pos: f.e2, (pos + 2) % 5: f.e1}},
			} {
				werte := slices.Clone(f.fuellwerte)
				for p, l := range c.pos {
					werte[p] = l
				}
				if got := inzIDs(t, inK(f.prop, werte...)); !slices.Equal(got, c.soll) {
					t.Errorf("%s in %s an Stelle %d: %v, erwartet %v", f.prop, c.name, pos, got, c.soll)
				}
				n++
			}
		}
	}
	if n != 7*(1+5*3) {
		t.Errorf("%d Fälle", n)
	}
}

// TestInBoolean (I1, SPEC-191 Nr. 2 e): `Edm.Boolean` hat zwei Werte; beide Folgen der Liste treffen beide Entities, ein Wert allein
// eine.
func TestInBoolean(t *testing.T) {
	wahr, falsch := inL(model.LiteralWahrheitswert, "true"), inL(model.LiteralWahrheitswert, "false")
	for _, c := range []struct {
		werte []model.Literal
		soll  []string
	}{
		{[]model.Literal{wahr}, []string{"1"}}, {[]model.Literal{falsch}, []string{"2"}},
		{[]model.Literal{falsch, wahr}, []string{"1", "2"}}, {[]model.Literal{wahr, falsch}, []string{"1", "2"}},
		{[]model.Literal{falsch, falsch, wahr}, []string{"1", "2"}},
	} {
		if got := inzIDs(t, inK("B", c.werte...)); !slices.Equal(got, c.soll) {
			t.Errorf("B in %v: %v, erwartet %v", c.werte, got, c.soll)
		}
	}
}

// TestInDuplikat (I6, SPEC-191 Nr. 2 e): ein Wert, der mehrfach in der Liste steht, liefert jede Entity einmal; die Folge der Liste
// ändert die Folge des Ergebnisses nicht (der Schlüssel ordnet). Menge: 4 Listen.
func TestInDuplikat(t *testing.T) {
	for _, werte := range [][]model.Literal{
		{inZk("a"), inZk("a")}, {inZk("a"), inZk("b"), inZk("a")}, {inZk("b"), inZk("a"), inZk("b"), inZk("a"), inZk("b")}, {inZk("a"), inZk("a"), inZk("a")},
	} {
		soll := []string{"1"}
		if slices.Contains(werte, inZk("b")) {
			soll = []string{"1", "2"}
		}
		if got := inzIDs(t, inK("N", werte...)); !slices.Equal(got, soll) {
			t.Errorf("N in %v: %v, erwartet %v", werte, got, soll)
		}
	}
}

// TestInNull (I7, SPEC-191 Nr. 2 e): eine Property mit dem Wert `null` trifft nie, für jede der sieben Properties mit Werten und
// `Edm.Boolean`; `not` trifft sie, ebenso `eq false` und `ne true`; die Wahrheit des Knotens ist nie unbekannt.
func TestInNull(t *testing.T) {
	for _, f := range inzTypen() {
		in := inK(f.prop, f.e1, f.e2)
		if got := inzIDs(t, in); !slices.Equal(got, []string{"1", "2"}) {
			t.Errorf("%s in: %v, erwartet [1 2]", f.prop, got)
		}
		for name, a := range map[string]model.FilterAusdruck{"not": nicht(in), "eq false": vgl("eq", in, falschLi()), "ne true": vgl("ne", in, wahrLit())} {
			if got := inzIDs(t, a); !slices.Equal(got, []string{"3"}) {
				t.Errorf("%s %s: %v, erwartet [3]", f.prop, name, got)
			}
		}
		if got := inzIDs(t, vgl("eq", in, nul())); len(got) != 0 {
			t.Errorf("%s eq null: %v, erwartet leer (wahr und falsch sind nie null)", f.prop, got)
		}
	}
	if got := inzIDs(t, nicht(inK("B", inL(model.LiteralWahrheitswert, "true")))); !slices.Equal(got, []string{"2", "3"}) {
		t.Errorf("not B in true: %v, erwartet [2 3]", got)
	}
}

// TestInVerknuepft (I5, SPEC-191 Nr. 2 e): `in` verknüpft mit `eq` über `and` ist die Schnittmenge, über `or` die Vereinigung.
func TestInVerknuepft(t *testing.T) {
	in := inK("N", inZk("a"), inZk("b"))
	faelle := []struct {
		a    model.FilterAusdruck
		soll []string
	}{
		{verk("and", in, vgl("eq", prop("Id"), inZahlKnoten(2))), []string{"2"}},
		{verk("and", vgl("eq", prop("Id"), inZahlKnoten(2)), in), []string{"2"}},
		{verk("and", in, vgl("eq", prop("Id"), inZahlKnoten(3))), nil},
		{verk("or", inK("N", inZk("a")), vgl("eq", prop("Id"), inZahlKnoten(3))), []string{"1", "3"}},
		{verk("or", vgl("eq", prop("Id"), inZahlKnoten(3)), inK("N", inZk("b"))), []string{"2", "3"}},
		{verk("and", inK("N", inZk("a")), inK("Id", inZahlI(1), inZahlI(2))), []string{"1"}},
		{verk("or", inK("N", inZk("a")), inK("Id", inZahlI(2), inZahlI(3))), []string{"1", "2", "3"}},
	}
	for _, f := range faelle {
		if got := inzIDs(t, f.a); !slices.Equal(got, f.soll) && (len(got) != 0 || len(f.soll) != 0) {
			t.Errorf("%#v: %v, erwartet %v", f.a, got, f.soll)
		}
	}
}

func inZahlKnoten(i int) model.FilterLiteral {
	return model.FilterLiteral{Literal: inZahlI(i)}
}

// TestInFehlendeProperty (I9, SPEC-191 Nr. 2 b): eine Entity, die die Property des Knotens nicht nennt, ist `nicht_beobachtet`
// (nicht `ErrUngueltig`), an jeder der acht Stellen; FilterNamen trägt die Property des Knotens.
func TestInFehlendeProperty(t *testing.T) {
	es := inzEntities()
	es[1].Properties = slices.DeleteFunc(slices.Clone(es[1].Properties), func(p model.PropertyWert) bool { return p.Name == "N" })
	for _, s := range stellen() {
		_, err := model.FuehreAus(inzTyp(), es, model.Optionen{Filter: abF(s.baue(inK("N", inZk("a"))))}, nil)
		if !errors.Is(err, model.ErrFilterNichtBeobachtet) {
			t.Errorf("%s: %v, erwartet nicht_beobachtet", s.name, err)
		}
	}
}

// TestInAuswertungProgrammfehler (SPEC-191 Nr. 2 e, 3 g): die Auswertung selbst weist ab, was kein Leser liefert, mit `ErrUngueltig`:
// leeres Werte, ein Wert einer anderen Klasse oder mit unbekannter Art an jeder Stelle der Liste auch nach einem Treffer (jeder
// Wert wird ausgewertet), eine Property der Art `redigiert`, eine Property, die die Entity nicht nennt.
func TestInAuswertungProgrammfehler(t *testing.T) {
	e := inzEntities()[0]
	redigiert := inzE(1, "a")
	redigiert.Properties[1].Wert = model.Wert{Art: model.ArtRedigiert}
	type fall struct {
		a model.FilterAusdruck
		e model.Entity
	}
	faelle := map[string]fall{
		"leeres Werte":    {inK("N"), e},
		"Property fehlt":  {inK("Fehlt", inZk("a")), e},
		"redigiert":       {inK("N", inZk("a")), redigiert},
		"redigiert, leer": {inK("N"), redigiert},
	}
	for pos := range 4 {
		p := strconv.Itoa(pos)
		faelle["Klasse an "+p] = fall{inK("N", inAnPosition(inZk("a"), inZahlI(1), 4, pos)...), e}
		faelle["Art 0 an "+p] = fall{inK("N", inAnPosition(inZk("a"), inL(0, "x"), 4, pos)...), e}
		faelle["Zeichenkette ohne Anführung an "+p] = fall{inK("N", inAnPosition(inZk("a"), inL(model.LiteralZeichenkette, "a"), 4, pos)...), e}
	}
	for name, f := range faelle {
		if _, err := model.FilterWert(f.a, f.e); !errors.Is(err, model.ErrUngueltig) {
			t.Errorf("%s: %v, erwartet ErrUngueltig", name, err)
		}
	}
	if len(faelle) != 4+4*3 {
		t.Errorf("%d Fälle", len(faelle))
	}
}
