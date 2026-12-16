package urlparserv2_test

import (
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/adapters/driven/odata/urlparserv2"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// Die Tests des Operators `in` (SPEC-173 Nr. 10). Orakel sind die Bäume, die der Test aus dem Wortlaut der Spezifikation baut, und
// die Urteile der Raster; der Leser selbst ist nie das Orakel.

// flInWerte liefert n verschiedene Zeichenketten `'v<i>'` als Texte und als Literale.
func flInWerte(n int) ([]string, []model.Literal) {
	texte, lits := make([]string, n), make([]model.Literal, n)
	for i := range n {
		texte[i] = "'v" + strconv.Itoa(i) + "'"
		lits[i] = flZkLit(texte[i])
	}
	return texte, lits
}

// flInFormen schreibt `kopf` mit der Liste in beiden Formen: geklammert und ohne Klammer.
func flInFormen(kopf string, texte []string) [2]string {
	liste := strings.Join(texte, ",")
	return [2]string{kopf + " (" + liste + ")", kopf + " " + liste}
}

// TestFlInPositionen (I1, SPEC-173 Nr. 10): die Werte stehen im Baum in der Folge des Textes, jeder, in beiden Formen: eins bis
// hundert Werte. Menge 12 = 6 Längen × 2 Formen.
func TestFlInPositionen(t *testing.T) {
	n := 0
	for _, laenge := range []int{1, 2, 3, 5, 10, 100} {
		texte, lits := flInWerte(laenge)
		for _, text := range flInFormen("Name in", texte) {
			flGut(t, text, flIn("Name", lits...))
			n++
		}
	}
	if n != 12 {
		t.Errorf("%d Fälle, erwartet 12", n)
	}
}

// TestFlInGrenze (I2, SPEC-173 Nr. 10 d): 1000 Werte sind lesbar, der 1001. ist `zu_viele`, in beiden Formen; der Zähler urteilt am
// Token, das den 1001. Wert beginnt, vor dem Token selbst (ein Name, `null`, ein Aufruf, ein ungültiges Literal an dieser Stelle
// sind `zu_viele`), ein Token ohne Wert (`)`, `,`, `(`, das Ende) ist `wert`.
func TestFlInGrenze(t *testing.T) {
	n := 0
	for _, laenge := range []int{1, 999, 1000} {
		texte, lits := flInWerte(laenge)
		for _, text := range flInFormen("Name in", texte) {
			flGut(t, text, flIn("Name", lits...))
			n++
		}
	}
	for _, laenge := range []int{1001, 1002, 2000, 3000} {
		texte, _ := flInWerte(laenge)
		for _, text := range flInFormen("Name in", texte) {
			flFehler(t, text, flU(model.URLZuViele))
			n++
		}
	}
	beginnen := []string{"'x'", "1", "null", "Name", "1e", "1x", "foo(1)", "tolower(Name)", "not", "-Id", "$it", "a.b",
		"'" + strings.Repeat("a", 600) + "'", "=", "1e3", "foo(", "'x"}
	nichtBeginnen := []string{")", ",", "(", "", " "}
	texte, _ := flInWerte(1000)
	for _, ende := range beginnen {
		for _, text := range flInFormen("Name in", append(texte[:1000:1000], ende)) {
			flFehler(t, text, flU(model.URLZuViele))
			n++
		}
	}
	for _, ende := range nichtBeginnen {
		for _, text := range flInFormen("Name in", append(texte[:1000:1000], ende)) {
			flFehler(t, text, flU(model.URLWert))
			n++
		}
	}
	if n != 2*(3+4+17+5) {
		t.Errorf("%d Fälle", n)
	}

	duplikate := make([]string, 1001)
	for i := range duplikate {
		duplikate[i] = "'wiederholt'"
	}
	for _, text := range flInFormen("Name in", duplikate) {
		flFehler(t, text, flU(model.URLZuViele))
	}

	for _, frueher := range flInFehlerklassen() {
		grenze := append(texte[:999:999], frueher.text, "'x'")
		for _, text := range flInFormen("Name in", grenze) {
			flFehler(t, text, frueher.v)
		}
	}
}

// flInLeerzeichen schreibt die Ziffern von belegung (Stellen zur Basis 3, die niedrigste zuerst) als Zahl der Leerzeichen 0 bis 2
// an stellen Orten.
func flInLeerzeichen(belegung, stellen int) []string {
	out := make([]string, stellen)
	for i := range out {
		out[i] = strings.Repeat(" ", belegung%3)
		belegung /= 3
	}
	return out
}

// TestFlInSchreibweisen (I4, SPEC-173 Nr. 10 a, b; SPEC-164 Nr. 9): jede ASCII-Schreibweise von `in`, jede Zahl von Leerzeichen
// (0 bis 2 hinter `in` vor der `(`, hinter der `(`, um das `,` und vor der `)`; 1 bis 2 vor `in` und, in der Form ohne Klammer,
// hinter `in`) und beide Formen ergeben denselben Baum. Menge 2088 = 4 Schreibweisen × 2 vor `in` × (243 geklammert + 18 ohne
// Klammer).
func TestFlInSchreibweisen(t *testing.T) {
	soll := flIn("Name", flZkLit("'a'"), flZkLit("'b'"))
	n := 0
	for _, in := range flSchreibweisen("in") {
		for vor := 1; vor <= 2; vor++ {
			kopf := "Name" + strings.Repeat(" ", vor) + in
			for b := range 243 {
				s := flInLeerzeichen(b, 5)
				flGut(t, kopf+s[0]+"("+s[1]+"'a'"+s[2]+","+s[3]+"'b'"+s[4]+")", soll)
				n++
			}
			for b := range 18 {
				s := flInLeerzeichen(b, 3)
				flGut(t, kopf+strings.Repeat(" ", 1+b/9)+"'a'"+s[0]+","+s[1]+"'b'", soll)
				n++
			}
		}
	}
	if n != 4*2*(243+18) {
		t.Errorf("%d Fälle", n)
	}
	// ein Leerraum anderer Art ist Zeichen eines Laufs (Nr. 10 b), die Property links darf geklammert sein
	for _, text := range []string{"(Name) in 'a','b'", "((Name)) in ('a','b')", "( Name ) in('a' ,'b')", "(Name)in('a','b')"} {
		flGut(t, text, soll)
	}
}

// TestFlInLinks (I10, SPEC-173 Nr. 10 a): links steht allein eine Property, jeder andere Operand ist `filter`, auch wenn die Liste
// danach ungültig ist oder fehlt (das Urteil über den Operanden geht der Liste voraus). Menge 4 Listen × 19 Operanden + 7 Properties.
func TestFlInLinks(t *testing.T) {
	links := []string{"1", "'a'", "true", "null", "datetime'2020-01-02T03:04'", "guid'0a1b2c3d-4e5f-6a7b-8c9d-0e1f2a3b4c5d'", "(1)", "((null))",
		"tolower(Name)", "substringof('a',Name)", "startswith(Name,'a')", "not Name", "(not Name)", "(Name eq 1)", "Name gt 1",
		"(Name in 'a')", "Name in ('a')", "Name in 'a','b'", "(Name) eq 1"}
	if len(links) != 19 {
		t.Fatalf("%d Operanden", len(links))
	}
	n := 0
	for _, l := range links {
		for _, liste := range []string{" in 'a'", " in ('a','b')", " in ()", " in"} {
			flFehler(t, l+liste, flK(model.KompatFilter))
			n++
		}
	}
	// Properties links, auch geklammert und mit dem Namen `in` (am Platz eines Operanden ist `in` ein Name)
	for _, name := range []string{"Name", "x_1", "in", "and", "eq", "has", flRune(0xE4) + "b"} {
		flGut(t, name+" in 'a'", flIn(name, flZkLit("'a'")))
		n++
	}
	// `in` bindet an den Operanden unmittelbar davor: die Property rechts eines `eq` oder `and` ist die des Knotens
	flGut(t, "Name eq Id in 'a'", flBin("eq", flEig("Name"), flIn("Id", flZkLit("'a'"))))
	flGut(t, "Id eq 1 and Name in 'a'", flBin("and", flBin("eq", flEig("Id"), flZahl("1")), flIn("Name", flZkLit("'a'"))))
	if n != 4*19+7 {
		t.Errorf("%d Fälle", n)
	}
}

// flInUrteile sind Formen eines Werts mit dem Urteil, das der Leser an seiner Stelle fällen muss (SPEC-173 Nr. 10 c).
func flInUrteile() []struct {
	text string
	v    flV
} {
	f, w, l, lt, zl := flK(model.KompatFilter), flU(model.URLWert), flU(model.URLLiteral), flK(model.KompatLiteralTyp), flU(model.URLZuLang)
	return []struct {
		text string
		v    flV
	}{
		{"null", f}, {"NULL", f}, {"Name", f}, {"x_1", f}, {"tolower(Name)", f}, {"substringof('a',Name)", f}, {"foo(1)", f}, {"not", f},
		{"not 'a'", f}, {"-Id", f}, {"- 5", f}, {"$it", f}, {"@p", f}, {"a.b", f}, {"a/b", f},
		{"1x", l}, {"'a", l}, {"'a'b", l}, {"+", l},
		{"1e3", lt}, {"1.5d", lt}, {"X'aa'", lt}, {"binary'AA'", lt}, {"INF", lt}, {"-INF", lt}, {"NaN", lt},
		{"2020-01-01", w}, {"12:30", w}, {"a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a1", w}, {"0a1b2c3d-4e5f-6a7b-8c9d-0e1f2a3b4c5d", w}, {"=", w},
		{"[1]", w}, {"#x", w},
		{"'" + strings.Repeat("a", 511) + "'", zl},
	}
}

// TestFlInWerte prueft die Wertplaetze beider Listenformen nach SPEC-173 Nr. 10 c.
func TestFlInWerte(t *testing.T) {
	pruefe := func(wert string, want flV) {
		t.Helper()
		for i := range 3 {
			liste := []string{"'a'", "'b'", "'c'"}
			liste[i] = wert
			for _, text := range flInFormen("Name in", liste) {
				if _, got := flUrteil(t, text); got != want {
					t.Fatalf("%q: %v, erwartet %v", text, got, want)
				}
			}
		}
	}
	for _, fall := range flInUrteile() {
		pruefe(fall.text, fall.v)
	}

	filter := flK(model.KompatFilter)
	aufrufreste := []string{"(", "()", "(=)", "('a'", "(Name,'b')"}
	for _, rest := range aufrufreste {
		pruefe("andereFunktion"+rest, filter)
	}
	for _, wort := range flSchreibweisen("not") {
		for _, rest := range []string{"", " =", " 1x", " (", " 'a'"} {
			pruefe(wort+rest, filter)
		}
	}

	for _, name := range []string{"not", "tolower", "toupper", "trim", "substringof", "startswith", "endswith"} {
		kurz := strings.Repeat("x", 512-len(name)-2)
		for _, wort := range flSchreibweisen(name) {
			for _, rest := range aufrufreste {
				pruefe(wort+rest, filter)
			}
			pruefe(wort+"'x'", flK(model.KompatLiteralTyp))
			pruefe(wort+"'"+kurz+"'", flK(model.KompatLiteralTyp))
			pruefe(wort+"'x", flU(model.URLLiteral))
			pruefe(wort+"'x'z", flU(model.URLLiteral))
			pruefe(wort+"'"+kurz+"x'", flU(model.URLZuLang))
		}
	}
}

// flInFehlerklassen liefert je einen Vertreter der fuenf Fehlerklassen am Listenwertplatz.
func flInFehlerklassen() []struct {
	text string
	v    flV
} {
	return []struct {
		text string
		v    flV
	}{
		{"null", flK(model.KompatFilter)},
		{"=", flU(model.URLWert)},
		{"1x", flU(model.URLLiteral)},
		{"1e3", flK(model.KompatLiteralTyp)},
		{"'" + strings.Repeat("x", 511) + "'", flU(model.URLZuLang)},
	}
}

// TestFlInReihenfolge prueft jede geordnete Paarung der Fehlerklassen an jedem Stellenpaar
// einer Liste mit drei Werten und an den Raendern einer Liste mit 1000 Werten, je in beiden Formen.
func TestFlInReihenfolge(t *testing.T) {
	stellen := [][3]int{{3, 0, 1}, {3, 0, 2}, {3, 1, 2}, {1000, 0, 1}, {1000, 0, 999}, {1000, 998, 999}}
	for _, stelle := range stellen {
		flInFehlerpaare(t, stelle[0], stelle[1], stelle[2])
	}
}

func flInFehlerpaare(t *testing.T, laenge, frueh, spaet int) {
	t.Helper()
	klassen := flInFehlerklassen()
	liste := make([]string, laenge)
	for i := range liste {
		liste[i] = "'a'"
	}
	for _, a := range klassen {
		for _, b := range klassen {
			liste[frueh], liste[spaet] = a.text, b.text
			for _, text := range flInFormen("Name in", liste) {
				flFehler(t, text, a.v)
			}
		}
	}
}

// TestFlInStrukturReihenfolge prueft den Vorrang eines Wertfehlers vor der nachfolgenden Listenstruktur.
func TestFlInStrukturReihenfolge(t *testing.T) {
	formen := []string{
		"Name in ($wert", "Name in ($wert,)", "Name in ($wert,,'b')", "Name in ($wert 'b')",
		"Name in ($wert),'b'", "Name in ($wert) 'b'", "Name in ($wert))",
		"Name in $wert,", "Name in $wert,,'b'", "Name in $wert 'b'", "Name in $wert)",
	}
	// Jeder Rest beginnt mit einem Wort, Literal oder Strukturzeichen hinter der Listenschliessklammer.
	anschluesse := []string{"x", "'b'", "'b", "(", ")", ","}
	for _, abstand := range []string{"", " "} {
		for _, erster := range anschluesse {
			for _, zweiter := range append([]string{""}, anschluesse...) {
				formen = append(formen, "Name in ($wert)"+abstand+erster+zweiter)
			}
		}
	}
	for _, form := range formen {
		flFehler(t, strings.Replace(form, "$wert", "'a'", 1), flU(model.URLWert))
		for _, fall := range flInFehlerklassen() {
			flFehler(t, strings.Replace(form, "$wert", fall.text, 1), fall.v)
		}
	}
}

func TestFlInRechterRand(t *testing.T) {
	for _, text := range flInFormen("Name in", []string{"'a'"}) {
		grenze := 32768 - len("$filter=") - len(text)
		laengen := make([]int, 0, 67)
		for n := 1; n <= 64; n++ {
			laengen = append(laengen, n)
		}
		laengen = append(laengen, grenze-1, grenze, grenze+1)
		for _, n := range laengen {
			abstand := strings.Repeat(" ", n)
			flFehler(t, text+abstand, flU(model.URLWert))
			flGut(t, text+abstand+"and Id eq 2", flBin("and",
				flIn("Name", flZkLit("'a'")), flBin("eq", flEig("Id"), flZahl("2"))))
		}
	}
}

// TestFlInStruktur (I11, SPEC-173 Nr. 10 b): die Syntaxformen der Liste sind `wert`: die fehlende Liste, die leere Liste, `,` am
// Anfang, am Ende und doppelt, die fehlende `)`, der Rest hinter der geklammerten Liste, eine weitere `(` und ein `)`, `,` oder `(` am
// Platz eines Werts, ein Literal mit Präfix unmittelbar hinter `in`. Menge 31.
func TestFlInStruktur(t *testing.T) {
	texte := []string{
		"Name in", "Name in ", "Name in ()", "Name in( )", "Name in (,)", "Name in (", "Name in (,'a')", "Name in ('a',)", "Name in ('a',,'b')",
		"Name in ('a'", "Name in ('a',", "Name in ('a' 'b')", "Name in ('a'),'b'", "Name in ('a') 'b'", "Name in (('a'))", "Name in ('a',('b'))",
		"Name in 'a',", "Name in ,'a'", "Name in 'a',,'b'", "Name in 'a' 'b'", "Name in 'a',('b')", "Name in )", "Name in 'a')", "Name in ('a'))",
		"Name in(", "Name in'a'", "Name in'a','b'", "Name in ('a')'b'", "Name in 'a','b',", "Name in (,", "Name in ,",
	}
	for _, text := range texte {
		flFehler(t, text, flU(model.URLWert))
	}
	if len(texte) != 31 {
		t.Errorf("%d Fälle", len(texte))
	}
}

// flInKlammern öffnet n Gruppen um den Ausdruck.
func flInKlammern(n int, ausdruck string) string {
	return strings.Repeat("(", n) + ausdruck + strings.Repeat(")", n)
}

// TestFlInTiefe (I11, SPEC-173 Nr. 10 f): die `(` der geklammerten Liste zählt zur Tiefe bis zu ihrer `)`, die Liste ohne Klammer
// nicht; 32 offene sind lesbar, die 33. ist `zu_viele`, auch wenn die Liste danach unvollständig ist; die Tiefe wird nach der Liste
// abgebaut (40 Listen hintereinander); die `(` der Liste zählt mit der eines Aufrufs. Menge 11 Texte.
func TestFlInTiefe(t *testing.T) {
	soll := flIn("Name", flZkLit("'a'"))
	flGut(t, flInKlammern(31, "Name in ('a')"), soll)
	flGut(t, flInKlammern(32, "Name in 'a'"), soll)
	flGut(t, flInKlammern(31, "Name in 'a'"), soll)
	flFehler(t, flInKlammern(32, "Name in ('a')"), flU(model.URLZuViele))
	flFehler(t, flInKlammern(33, "Name in 'a'"), flU(model.URLZuViele))
	flFehler(t, flInKlammern(33, "Name in ('a')"), flU(model.URLZuViele))
	flFehler(t, strings.Repeat("(", 32)+"Name in (", flU(model.URLZuViele))
	flFehler(t, strings.Repeat("(", 32)+"Name in", flU(model.URLWert))
	teile := strings.TrimSuffix(strings.Repeat("Name in ('a') and ", 40), " and ")
	a, err := flLies(teile)
	if err != nil || flZaehleKnoten(t, a) != 79 {
		t.Errorf("40 Listen hintereinander: %v %v", a, err)
	}
	flFehler(t, strings.Repeat("(", 31)+"tolower(Name in ('a')", flU(model.URLZuViele))
}

// TestFlInAufruf (I11, SPEC-173 Nr. 10 b): im Argument eines Aufrufs beendet ein `,` die Liste ohne Klammer, und der Aufruf nimmt
// es als Trenner (`startswith(Name in 'a','b')` ist der Aufruf mit `Name in 'a'` und `'b'`); an jeder anderen Stelle des Aufrufs ist
// das `,` ein Verstoß; in einer Gruppe im Aufruf und in der geklammerten Liste gehört das `,` der Liste; hinter dem Aufruf gilt die
// Regel außerhalb wieder, nach einer Gruppe im Argument die des Aufrufs. Menge 15.
func TestFlInAufruf(t *testing.T) {
	a, b := flZkLit("'a'"), flZkLit("'b'")
	inA, inAB := flIn("Name", a), flIn("Name", a, b)
	flGut(t, "startswith(Name in 'a','b')", flF2(model.FunktionStartswith, inA, flZk("'b'")))
	flGut(t, "substringof(Name in 'a' , 'b')", flF2(model.FunktionSubstringof, inA, flZk("'b'")))
	flGut(t, "endswith(Name in ('a','b'),'b')", flF2(model.FunktionEndswith, inAB, flZk("'b'")))
	flGut(t, "startswith((Name in 'a','b'),'c')", flF2(model.FunktionStartswith, inAB, flZk("'c'")))
	flGut(t, "startswith(((Name in 'a','b')),'c')", flF2(model.FunktionStartswith, inAB, flZk("'c'")))
	flGut(t, "startswith('c',(Name in 'a','b'))", flF2(model.FunktionStartswith, flZk("'c'"), inAB))
	flGut(t, "startswith('c',Name in 'a')", flF2(model.FunktionStartswith, flZk("'c'"), inA))
	flGut(t, "tolower(Name in 'a')", flF1(model.FunktionTolower, inA))
	flGut(t, "tolower((Name in 'a','b'))", flF1(model.FunktionTolower, inAB))
	// hinter einem Aufruf und hinter einer Gruppe gilt wieder die Regel außerhalb: die Liste ohne Klammer nimmt jeden Wert
	flGut(t, "tolower(Name) eq 'a' and Name in 'a','b'", flBin("and", flBin("eq", flF1(model.FunktionTolower, flEig("Name")), flZk("'a'")), inAB))
	flGut(t, "startswith(Name,'a') and Name in 'a','b'", flBin("and", flF2(model.FunktionStartswith, flEig("Name"), flZk("'a'")), inAB))
	// nach einer Gruppe im Argument gilt wieder die Regel des Aufrufs
	flGut(t, "startswith((Id eq 1) and Name in 'a','b')", flF2(model.FunktionStartswith,
		flBin("and", flBin("eq", flEig("Id"), flZahl("1")), inA), flZk("'b'")))
	flFehler(t, "startswith('c',Name in 'a','b')", flU(model.URLWert))
	flFehler(t, "tolower(Name in 'a','b')", flU(model.URLWert))
	flFehler(t, "startswith(Name in 'a','b','c')", flU(model.URLWert))
}

// TestFlInVerknuepfung (I5, SPEC-173 Nr. 10 a; SPEC-164 Nr. 3): `in` bindet wie `gt`, `ge`, `lt` und `le`; die Liste ohne Klammer endet an
// `and`, `or`, `)` und dem Textende; `not` vor `in` braucht die Klammer; `in` ist der linke Operand eines Vergleichs. Menge 12.
func TestFlInVerknuepfung(t *testing.T) {
	a, b := flZkLit("'a'"), flZkLit("'b'")
	inAB, id1 := flIn("Name", a, b), flBin("eq", flEig("Id"), flZahl("1"))
	flGut(t, "Name in 'a','b' and Id eq 1", flBin("and", inAB, id1))
	flGut(t, "Id eq 1 and Name in 'a','b'", flBin("and", id1, inAB))
	flGut(t, "Name in ('a','b') or Id eq 1", flBin("or", inAB, id1))
	flGut(t, "Id eq 1 or Name in 'a','b' and Id eq 1", flBin("or", id1, flBin("and", inAB, id1)))
	flGut(t, "(Name in 'a','b') and Id eq 1", flBin("and", inAB, id1))
	flGut(t, "not (Name in 'a','b')", flNicht(inAB))
	flGut(t, "Name in 'a','b' eq true", flBin("eq", inAB, flWahr("true")))
	flGut(t, "(Name in 'a','b') eq false", flBin("eq", inAB, flWahr("false")))
	flGut(t, "Name in 'a','b' gt 1", flBin("gt", inAB, flZahl("1")))
	flGut(t, "Id eq Name in 'a'", flBin("eq", flEig("Id"), flIn("Name", a)))
	flFehler(t, "not Name in 'a'", flK(model.KompatFilter))
	flFehler(t, "Name in 'a' in 'b'", flK(model.KompatFilter))
}

// TestFlInLiterale (I8, SPEC-173 Nr. 3 und 10 c): jede Art von Literal steht in der Liste, mit dem kanonischen Text der Literale
// des Operanden; die Arten dürfen gemischt sein (der Leser prüft keinen Typ). Menge 16 Formen.
func TestFlInLiterale(t *testing.T) {
	guid := flLiteral(model.LiteralGUID, "0a1b2c3d-4e5f-6a7b-8c9d-0e1f2a3b4c5d")
	zeit := flLiteral(model.LiteralZeitpunkt, "2020-01-02T03:04:05Z")
	faelle := []struct {
		text string
		want model.Literal
	}{
		{"'a''b'", flZkLit("'a''b'")}, {"''", flZkLit("''")}, {"true", flLiteral(model.LiteralWahrheitswert, "true")},
		{"FALSE", flLiteral(model.LiteralWahrheitswert, "false")}, {"42", flZahlLit("42")}, {"-7", flZahlLit("-7")}, {"42L", flZahlLit("42")},
		{"42l", flZahlLit("42")}, {"1.50", flZahlLit("1.5")}, {"1.5M", flZahlLit("1.5")}, {"7m", flZahlLit("7")}, {"0.0", flZahlLit("0")},
		{"guid'0A1B2C3D-4E5F-6A7B-8C9D-0E1F2A3B4C5D'", guid}, {"GUID'0a1b2c3d-4e5f-6a7b-8c9d-0e1f2a3b4c5d'", guid},
		{"datetime'2020-01-02T03:04:05'", zeit}, {"DateTime'2020-01-02T03:04:05'", zeit},
	}
	for _, f := range faelle {
		for _, text := range flInFormen("Name in", []string{f.text}) {
			flGut(t, text, flIn("Name", f.want))
		}
	}
	gemischt := flIn("Name", flZahlLit("1"), flZkLit("'a'"), flLiteral(model.LiteralWahrheitswert, "true"), guid, zeit)
	for _, text := range flInFormen("Name in", []string{"1", "'a'", "true", "guid'0a1b2c3d-4e5f-6a7b-8c9d-0e1f2a3b4c5d'", "datetime'2020-01-02T03:04:05'"}) {
		flGut(t, text, gemischt)
	}
	if len(faelle) != 16 {
		t.Errorf("%d Formen", len(faelle))
	}
	// eine Guid ohne Präfix ist die Form von V4 und `wert`, auch mit Buchstaben in jeder Schreibweise (Nr. 5)
	for _, text := range flInFormen("Name in", []string{"0A1B2C3D-4E5F-6A7B-8C9D-0E1F2A3B4C5D"}) {
		flFehler(t, text, flU(model.URLWert))
	}
}

// TestFlInWaechter (SPEC-164 Nr. 7 b, c; SPEC-173 Nr. 10 f): die Zuteilung eines Aufrufs ist höchstens 64 · Länge des Textes + 65536
// Bytes und der Baum hat höchstens so viele Knoten wie der Text Bytes, auch für Listen mit 1000 und mehr Werten in beiden Formen,
// für viele Knoten `in` hintereinander und für Texte, die in der Liste enden. Menge 9 Texte.
func TestFlInWaechter(t *testing.T) {
	werte := func(n int, wert string) string { return strings.TrimSuffix(strings.Repeat(wert+",", n), ",") }
	texte := []string{
		"a in " + werte(1000, "1"), "a in (" + werte(1000, "1") + ")", "a in " + werte(4000, "1"), "a in (" + werte(4000, "'x'") + ")",
		"a in (" + werte(999, "'x'") + ",'x')", strings.Repeat("a in 1 and ", 700) + "a in 1", strings.Repeat("a in (1,2,3) or ", 500) + "a in 1",
		"a in " + strings.Repeat("'", 8000), strings.Repeat("a in ", 1500) + "1",
	}
	flAlloc("a in 1") // Aufwärmen: erste Aufrufe teilen Tabellen zu
	for _, s := range texte {
		if got, grenze := flAlloc(s), uint64(64*len(s)+65536); got > grenze {
			t.Errorf("Länge %d, Anfang %.20q: Zuteilung %d über %d", len(s), s, got, grenze)
		}
		if a, err := flLies(s); err == nil && flZaehleKnoten(t, a) > len(s) {
			t.Errorf("Länge %d: mehr Knoten als Bytes", len(s))
		}
	}
	if len(texte) != 9 {
		t.Errorf("%d Texte", len(texte))
	}
}

// TestFlInPlus (I14, SPEC-173 Nr. 8 und 10 g): `+` statt `%20` im Query liest `in` wie jedes Wort: in der Lesart Leerzeichen gleicht der
// Aufruf dem mit `%20`, in der Lesart wörtlich dem mit `%2B` an jeder Stelle des `+`, in Ergebnis und Fehler; beide Formen, alle
// fünf Lesarten. Menge 6 Texte × 5 Lesarten.
func TestFlInPlus(t *testing.T) {
	referenz := urlparserv2.New(urlparserv2.WithFilter(urlparserv2.NewFilterLeser()))
	n := 0
	for _, wert := range []string{"Name+in+('a','b')", "Name+in+'a','b'", "Name+in+('a'+,+'b')", "Name+in+'a'+,+'b'", "(Name+in+'a','b')+and+Id+eq+1",
		"Name+in+('a+b','b')"} {
		q := "$filter=" + wert
		alsLeer := plusLies(referenz, "/S", strings.ReplaceAll(q, "+", "%20"))
		alsPlus := plusLies(referenz, "/S", strings.ReplaceAll(q, "+", "%2B"))
		for _, l := range plusLesarten() {
			soll := alsPlus
			if l.leerzeichen {
				soll = alsLeer
			}
			if got := plusLies(plusParser(l), "/S", q); !got.gleich(soll) {
				t.Errorf("Lesart %s: ParseURL(%q) = %+v, %v; erwartet %+v, %v", l.name, q, got.url, got.err, soll.url, soll.err)
			}
			n++
		}
	}
	if n != 6*5 {
		t.Errorf("%d Aufrufe", n)
	}
	// die Lesart Leerzeichen liest die Liste; wörtlich ist `Name+in+(` ein Name und die Query `wert`
	u, err := plusParser(plusLesart{folge: []bool{true}}).ParseURL("/S", "$filter=Name+in+'a','b'")
	if err != nil || u.Optionen.Filter == nil {
		t.Fatalf("ParseURL: %v", err)
	}
	if soll := flIn("Name", flZkLit("'a'"), flZkLit("'b'")); !reflect.DeepEqual(u.Optionen.Filter.Ausdruck, soll) {
		t.Errorf("Ausdruck %#v, erwartet %#v", u.Optionen.Filter.Ausdruck, soll)
	}
	if _, err := plusParser(plusLesart{}).ParseURL("/S", "$filter=Name+in+'a','b'"); err == nil {
		t.Errorf("wörtlich gelesen ist `Name+in+'a'` kein Operator, erwartet einen Fehler")
	}
}
