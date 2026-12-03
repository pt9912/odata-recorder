package urlparserv2_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/adapters/driven/odata/urlparserv2"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// Die Tests dieser Datei lesen die sechs Funktionen von `$filter` der Version 2.0 (SPEC-173 Nr. 9). Jede Erwartung steht im Test
// aus dem Wortlaut des Vertrags, nie aus dem Code des Lesers.

// flFunktionsfolge sind die sechs Funktionen, drei mit einem Argument, dann drei mit zweien (SPEC-165 Nr. 4).
func flFunktionsfolge() []model.FunktionName {
	return []model.FunktionName{model.FunktionTolower, model.FunktionToupper, model.FunktionTrim,
		model.FunktionSubstringof, model.FunktionStartswith, model.FunktionEndswith}
}

// flStellig ist die Zahl der Argumente der Funktion.
func flStellig(n model.FunktionName) int { return flSechs()[n] }

// flAufruf baut den erwarteten Knoten eines Aufrufs.
func flAufruf(n model.FunktionName, args ...flBaum) interface{ IstFilterAusdruck() } {
	if flStellig(n) == 1 {
		return flF1(n, args[0])
	}
	return flF2(n, args[0], args[1])
}

// flText schreibt `name(a,b)` ohne Leerraum.
func flText(n string, args ...string) string { return n + "(" + strings.Join(args, ",") + ")" }

// flArt ist eine Art des Arguments mit ihrem Text und Baum.
type flArt struct {
	text string
	baum flBaum
}

// flArten sind die 15 Arten eines Arguments: Property, Zeichenkette, Zahl, Guid, `datetime`, `null`, Wahrheitswert, Gruppe, `not`,
// Vergleich zweier Stufen, Verknüpfung beider Operatoren und ein Aufruf je Typ (SPEC-173 Nr. 9 b).
func flArten() []flArt {
	id := flEig("Id")
	return []flArt{
		{"Id", id}, {"'a'", flZk("'a'")}, {"7", flZahl("7")}, {"guid'" + flGUIDZufall + "'", flLit(model.LiteralGUID, flGUIDZufall)},
		{"datetime'2020-01-02T03:04:05'", flLit(model.LiteralZeitpunkt, "2020-01-02T03:04:05Z")}, {"null", flNull()},
		{"true", flWahr("true")}, {"(Id)", id}, {"not Id", flNicht(id)}, {"Id eq 1", flBin("eq", id, flZahl("1"))},
		{"Id gt 1", flBin("gt", id, flZahl("1"))}, {"Id and Name", flBin("and", id, flEig("Name"))},
		{"Id or Name", flBin("or", id, flEig("Name"))}, {"tolower(Id)", flF1(model.FunktionTolower, id)},
		{"startswith(Id,'a')", flF2(model.FunktionStartswith, id, flZk("'a'"))},
	}
}

// TestFlFunktionName (F1): die sechs Namen in jeder ASCII-Schreibweise ergeben den Knoten nach Stelligkeit, `Name` ist die
// Konstante, nie der geschriebene Text. Menge 3600 = Summe über die sechs Namen von 2^Länge (128, 128, 16, 2048, 1024, 256).
func TestFlFunktionName(t *testing.T) {
	n := 0
	for _, name := range flFunktionsfolge() {
		for _, schreibweise := range flSchreibweisen(string(name)) {
			flGut(t, flArgText(schreibweise, flStellig(name)), flAufruf(name, flEig("Id"), flZk("'a'")))
			n++
		}
	}
	if n != 3600 || len(flSechs()) != 6 {
		t.Fatalf("%d Fälle", n)
	}
}

// flArgText schreibt den Aufruf mit Id (und 'a') für die Stelligkeit.
func flArgText(name string, stellig int) string {
	if stellig == 1 {
		return flText(name, "Id")
	}
	return flText(name, "Id", "'a'")
}

// TestFlFunktionFolge (F2): die Argumente stehen in der Folge des Textes; `substringof('a',Name)` hat die Zeichenkette als
// `Erstes`, keine Funktion vertauscht. Menge 9 = 3 Funktionen mit zwei Argumenten × 3 Paare verschiedener Art.
func TestFlFunktionFolge(t *testing.T) {
	n := 0
	for _, name := range flFunktionsfolge()[3:] {
		for _, p := range []struct {
			a, b   string
			ba, bb flBaum
		}{
			{"'a'", "Name", flZk("'a'"), flEig("Name")}, {"Name", "'a'", flEig("Name"), flZk("'a'")}, {"1", "null", flZahl("1"), flNull()},
		} {
			flGut(t, flText(string(name), p.a, p.b), flF2(name, p.ba, p.bb))
			n++
		}
	}
	if n != 9 {
		t.Fatalf("%d Fälle", n)
	}
}

// TestFlFunktionArgumentArt (F3): jedes Argument ist ein vollständiger Ausdruck, an jeder Stelle (das Argument, `Erstes`,
// `Zweites`) und für jede Funktion. Menge 135 = 15 Arten × (3 Funktionen mit einem Argument + 3 × 2 Stellen).
func TestFlFunktionArgumentArt(t *testing.T) {
	id := flEig("Id")
	n := 0
	for _, name := range flFunktionsfolge() {
		for _, a := range flArten() {
			if flStellig(name) == 1 {
				flGut(t, flText(string(name), a.text), flF1(name, a.baum))
				n++
				continue
			}
			flGut(t, flText(string(name), a.text, "Id"), flF2(name, a.baum, id))
			flGut(t, flText(string(name), "Id", a.text), flF2(name, id, a.baum))
			n += 2
		}
	}
	if n != 135 {
		t.Fatalf("%d Fälle", n)
	}
}

// TestFlFunktionStelle (F4): ein Aufruf steht an jeder Stelle des Ausdrucks und bindet als `primaer` stärker als jeder Operator.
// Menge 26 = 2 Aufrufe × 13 Stellen.
func TestFlFunktionStelle(t *testing.T) {
	id, wahr := flEig("Id"), flWahr("true")
	aufrufe := []flArt{{"tolower(Id)", flF1(model.FunktionTolower, id)}, {"startswith(Id,'a')", flF2(model.FunktionStartswith, id, flZk("'a'"))}}
	n := 0
	for _, a := range aufrufe {
		for _, s := range []struct {
			vorlage string
			baum    flBaum
		}{
			{"%s", a.baum}, {"%s eq true", flBin("eq", a.baum, wahr)}, {"true eq %s", flBin("eq", wahr, a.baum)},
			{"%s and Id", flBin("and", a.baum, id)}, {"Id and %s", flBin("and", id, a.baum)},
			{"%s or Id", flBin("or", a.baum, id)}, {"Id or %s", flBin("or", id, a.baum)},
			{"not %s", flNicht(a.baum)}, {"(%s)", a.baum}, {"((%s) and Id)", flBin("and", a.baum, id)},
			{"not %s eq false", flBin("eq", flNicht(a.baum), flWahr("false"))}, {"Id gt %s", flBin("gt", id, a.baum)},
			{"Id or Id and %s", flBin("or", id, flBin("and", id, a.baum))},
		} {
			flGut(t, fmt.Sprintf(s.vorlage, a.text), s.baum)
			n++
		}
	}
	if n != 26 {
		t.Fatalf("%d Fälle", n)
	}
}

// flLuecken schreibt die Teile eines Aufrufs und setzt `leer` in jede Lücke, deren Bit in maske steht.
func flLuecken(teile []string, maske int, leer string) string {
	var b strings.Builder
	for i, t := range teile {
		b.WriteString(t)
		if i < len(teile)-1 && maske&(1<<i) != 0 {
			b.WriteString(leer)
		}
	}
	return b.String()
}

// TestFlFunktionLeerraum (F6): U+0020 vor und hinter `(`, `,` und `)` eines Aufrufs ist frei und ergibt denselben Baum wie ohne;
// zwischen dem Namen und `(` ist es `wert`, ein Tab dort gehört zum Lauf und ist `filter`; anderer Leerraum neben `,` ist
// Zeichen eines Laufs (`wert`) oder, hinter einer Zeichenkette, `literal` (SPEC-164 Nr. 4 a). Menge 156 = 120 + 18 + 18: Lücken
// (3 × 4 + 3 × 16 Teilmengen, je mit einem und mit drei Leerzeichen), 6 Namen mit 1 und 3 Leerzeichen und mit Tab vor `(`, 3 Namen
// × 2 Zeichen × 3 Stellen neben `,`.
func TestFlFunktionLeerraum(t *testing.T) {
	id, a := flEig("Id"), flZk("'a'")
	n := 0
	for _, name := range flFunktionsfolge() {
		teile, soll := []string{string(name) + "(", "Id", ")"}, flAufruf(name, id, id)
		if flStellig(name) == 2 {
			teile, soll = []string{string(name) + "(", "Id", ",", "'a'", ")"}, flAufruf(name, id, a)
		}
		for maske := range 1 << (len(teile) - 1) {
			for _, leer := range []string{" ", "   "} {
				flGut(t, flLuecken(teile, maske, leer), soll)
				n++
			}
		}
		for _, leer := range []string{" ", "   "} {
			flFehler(t, string(name)+leer+"(Id)", flU(model.URLWert))
			n++
		}
		flFehler(t, string(name)+"\t(Id)", flK(model.KompatFilter)) // der Tab gehört zum Lauf vor `(`, der keine der sechs ist
		n++
	}
	nbsp, tab := flRune(0xA0), "\t"
	for _, name := range flFunktionsfolge()[3:] {
		for _, z := range []string{tab, nbsp} {
			flFehler(t, flText(string(name), "Id"+z, "Id"), flU(model.URLWert))
			flFehler(t, flText(string(name), "Id", z+"Id"), flU(model.URLWert))
			flFehler(t, flText(string(name), "'a'"+z, "Id"), flU(model.URLLiteral))
			n += 3
		}
	}
	if n != 156 {
		t.Fatalf("%d Fälle", n)
	}
}

// TestFlFunktionStelligkeit (F7): eine andere Zahl der Argumente ist `wert`, je Funktion; ein leeres Argument vorn oder hinten
// ebenso. Menge 42 = 6 Funktionen × 7 falsche Formen von 8.
func TestFlFunktionStelligkeit(t *testing.T) {
	formen := [][]string{{}, {"Id"}, {"Id", "'a'"}, {"Id", "'a'", "1"}, {"", "Id"}, {"Id", ""}, {"", ""}, {"Id", "", "1"}}
	n := 0
	for _, name := range flFunktionsfolge() {
		for _, f := range formen {
			if len(f) == flStellig(name) && f[0] != "" && f[len(f)-1] != "" {
				continue
			}
			flFehler(t, flText(string(name), f...), flU(model.URLWert))
			n++
		}
	}
	if n != 42 {
		t.Fatalf("%d Fälle", n)
	}
}

// TestFlFunktionKomma (F8): `,` ist allein Trenner im Aufruf einer Funktion mit zwei Argumenten nach dem ersten Argument; an jeder
// anderen Stelle ist es `wert`. Menge 20 = 7 gelesene und 13 abgewiesene Texte.
func TestFlFunktionKomma(t *testing.T) {
	id, a, b := flEig("Id"), flZk("'a'"), flZk("'b'")
	gut := []struct {
		text string
		baum flBaum
	}{
		{"substringof(tolower(Id),'a')", flF2(model.FunktionSubstringof, flF1(model.FunktionTolower, id), a)},
		{"substringof((Id),'a')", flF2(model.FunktionSubstringof, id, a)},
		{"substringof(startswith(Id,'a'),'b')", flF2(model.FunktionSubstringof, flF2(model.FunktionStartswith, id, a), b)},
		{"substringof('a',startswith(Id,'b'))", flF2(model.FunktionSubstringof, a, flF2(model.FunktionStartswith, id, b))},
		{"endswith(not (Id),'a')", flF2(model.FunktionEndswith, flNicht(id), a)},
		{"startswith(Id,'a') and startswith(Id,'b')", flBin("and", flF2(model.FunktionStartswith, id, a), flF2(model.FunktionStartswith, id, b))},
		{"tolower(substringof(Id,'a'))", flF1(model.FunktionTolower, flF2(model.FunktionSubstringof, id, a))},
	}
	schlecht := []string{"Id,'a'", "(Id,'a')", "substringof(('a',Id))", "substringof(Id,('a',Id))", "substringof(not ('a',Id),'b')",
		"tolower(Id,'a')", "tolower(substringof(Id,'a'),'b')", "substringof('a',Id,'b')", "substringof('a',tolower(Id),'b')",
		"tolower(Id),'a'", "not Id,'a'", "substringof(Id,'a'),'b'", "startswith(Id,(Id,'a'))"}
	for _, g := range gut {
		flGut(t, g.text, g.baum)
	}
	for _, s := range schlecht {
		flFehler(t, s, flU(model.URLWert))
	}
	if len(gut) != 7 || len(schlecht) != 13 {
		t.Fatal("Menge")
	}
}

// TestFlFunktionKommaFehlt (F7, F8): fehlt das `,` (oder steht dort ein anderes Token) und folgt danach noch ein lesbares Argument
// oder Operand, ist es `wert` am Token, das statt des `,` steht (SPEC-173 Nr. 9 d). Menge 96 = 6 Funktionen × 4 Stellen (Wurzel,
// Argument von `tolower`, `Erstes` und `Zweites` von `substringof`) × 4 Fortsetzungen (Literal, Name, Klammer, Leerraum und Literal).
func TestFlFunktionKommaFehlt(t *testing.T) {
	stellen := []func(string) string{
		func(s string) string { return s },
		func(s string) string { return "tolower(" + s + ")" },
		func(s string) string { return "substringof(" + s + ",'z')" },
		func(s string) string { return "substringof('z'," + s + ")" },
	}
	n := 0
	for _, name := range flFunktionsfolge() {
		for _, cont := range []string{"'b'", " Name", "(Id)", "   'b'"} {
			for _, stelle := range stellen {
				flFehler(t, stelle(string(name)+"('a')"+cont+")"), flU(model.URLWert))
				n++
			}
		}
	}
	if n != 96 {
		t.Fatalf("%d Fälle", n)
	}
}

// TestFlFunktionKlammer (F9): `)` schließt die innerste Klammer; eine fehlende und eine überzählige `)` sind `wert`, je Funktion.
// Menge 4 + 24 = 28 Fälle.
func TestFlFunktionKlammer(t *testing.T) {
	id, a := flEig("Id"), flZk("'a'")
	flGut(t, "(tolower(Id) eq 'a')", flBin("eq", flF1(model.FunktionTolower, id), a))
	flGut(t, "((tolower(Id)))", flF1(model.FunktionTolower, id))
	flGut(t, "(startswith(Id,'a') and (Id eq 1))", flBin("and", flF2(model.FunktionStartswith, id, a), flBin("eq", id, flZahl("1"))))
	flGut(t, "tolower((Id))", flF1(model.FunktionTolower, id))
	n := 4
	for _, name := range flFunktionsfolge() {
		voll := flArgText(string(name), flStellig(name))
		for _, schlecht := range []string{voll[:len(voll)-1], voll + ")", "(" + voll, voll + " )"} {
			flFehler(t, schlecht, flU(model.URLWert))
			n++
		}
	}
	if n != 28 {
		t.Fatalf("%d Fälle", n)
	}
}

// TestFlFunktionPaare (F10): zwei Verstöße im selben Ausdruck, der erste in der Lesefolge entscheidet, auch im Argument (Tabelle
// *Paare* des Plans, dazu zwei Fälle mit einem zweiten Argument hinter dem Verstoß). Menge 10.
func TestFlFunktionPaare(t *testing.T) {
	lang := "'" + flWiederholt("a", 512) + "'" // 514 Bytes
	faelle := []struct {
		text string
		v    flV
	}{
		{"substringof(,length(Name))", flU(model.URLWert)}, {"substringof(length(Name),)", flK(model.KompatFilter)},
		{"tolower(Name,length(Name))", flU(model.URLWert)}, {"substringof('a',Name) and (", flU(model.URLWert)},
		{"length(Name) eq 1 and (", flK(model.KompatFilter)}, {"tolower(X'AA'", flK(model.KompatLiteralTyp)},
		{"tolower(" + lang + ") eq 1 and length(", flU(model.URLZuLang)}, {"substringof(" + lang + ",length(Name))", flU(model.URLZuLang)},
		{"substringof(length(Name),'a',)", flK(model.KompatFilter)}, {"substringof('a',Name/X)", flK(model.KompatFilter)},
	}
	for _, f := range faelle {
		flFehler(t, f.text, f.v)
	}
	if len(faelle) != 10 {
		t.Fatal("Menge")
	}
}

// TestFlFunktionLiteral (F11): die Literale im Argument sind die von SPEC-173 Nr. 3 und 5; eine Zeichenkette darf `,`, `(`, `)` und
// das verdoppelte Anführungszeichen enthalten und endet am schließenden `'`. Menge 24 = 8 lesbare, 16 abgewiesene Formen.
func TestFlFunktionLiteral(t *testing.T) {
	b := flZk
	gut := []struct{ text, zk string }{
		{"'a,b)'", "'a,b)'"}, {"'('", "'('"}, {"')'", "')'"}, {"','", "','"}, {"'it''s,'", "'it''s,'"}, {"''''", "''''"}, {"''", "''"}, {"' , '", "' , '"},
	}
	for _, g := range gut {
		flGut(t, flText("substringof", g.text, "Name"), flF2(model.FunktionSubstringof, b(g.zk), flEig("Name")))
		flGut(t, flText("startswith", "Name", g.text), flF2(model.FunktionStartswith, flEig("Name"), b(g.zk)))
	}
	flGut(t, "tolower('a,b)')", flF1(model.FunktionTolower, b("'a,b)'")))
	lang := "'" + flWiederholt("a", 511) + "'"
	schlecht := []struct {
		text string
		v    flV
	}{
		{"tolower('abc)", flU(model.URLLiteral)}, {"tolower('a'b)", flU(model.URLLiteral)}, {"substringof('a'b,Name)", flU(model.URLLiteral)},
		{"tolower(X'AA')", flK(model.KompatLiteralTyp)}, {"tolower(1.5d)", flK(model.KompatLiteralTyp)}, {"tolower(2020-01-01)", flU(model.URLWert)},
		{"tolower(1x)", flU(model.URLLiteral)}, {"tolower(" + lang + ")", flU(model.URLZuLang)}, {"substringof(" + lang + ",Name)", flU(model.URLZuLang)},
		{"startswith(Name," + lang + ")", flU(model.URLZuLang)}, {"tolower(datetime'2020-01-01T00:00:00Z')", flU(model.URLLiteral)},
		{"tolower(binary'AA')", flK(model.KompatLiteralTyp)}, {"substringof('a,Name)", flU(model.URLLiteral)}, {"tolower(INF)", flK(model.KompatLiteralTyp)},
		{"substringof('a', 'b'c)", flU(model.URLLiteral)}, {"substringof(-Id,'a')", flK(model.KompatFilter)},
	}
	for _, s := range schlecht {
		flFehler(t, s.text, s.v)
	}
	if len(gut) != 8 || len(schlecht) != 16 {
		t.Fatal("Menge")
	}
}

// flQPlus ist `$filter` mit text, jedes Byte als `%XX`, außer `+`: es bleibt roh.
func flQPlus(text string) string {
	teile := strings.Split(text, "+")
	for i := range teile {
		teile[i] = pct(teile[i])
	}
	return "$filter=" + strings.Join(teile, "+")
}

// flAusgang ist das Ergebnis einer Lesart: der gelesene Text mit Baum oder der Verstoß.
type flAusgang struct {
	text string
	baum flBaum
	v    flV
}

// TestFlFunktionLesart (F16): `+` im Wert von `$filter` folgt der Lesart des Parsers, die Grammatik sieht das Leerzeichen
// (SPEC-173 Nr. 9 g, Nr. 8); der Leser allein, ohne Lesart, lässt `+` stehen. Menge 8 = 4 Texte × 2 Lesarten, dazu 4 Aufrufe des
// Lesers und der Parser mit der Option `false`.
func TestFlFunktionLesart(t *testing.T) {
	name, a := flEig("Name"), flZk("'a'")
	faelle := []struct {
		q          string
		leer, wort flAusgang
	}{
		{"substringof('a',+Name)+eq+true", flAusgang{"substringof('a', Name) eq true", flBin("eq", flF2(model.FunktionSubstringof, a, name), flWahr("true")), flV{}},
			flAusgang{v: flU(model.URLLiteral)}},
		{"substringof+('a',Name)", flAusgang{v: flU(model.URLWert)}, flAusgang{v: flK(model.KompatFilter)}},
		{"substringof('a+b',Name)", flAusgang{"substringof('a b',Name)", flF2(model.FunktionSubstringof, flZk("'a b'"), name), flV{}},
			flAusgang{"substringof('a+b',Name)", flF2(model.FunktionSubstringof, flZk("'a+b'"), name), flV{}}},
		{"tolower(Name)+eq+'x'", flAusgang{"tolower(Name) eq 'x'", flBin("eq", flF1(model.FunktionTolower, name), flZk("'x'")), flV{}},
			flAusgang{v: flU(model.URLWert)}},
	}
	leer := urlparserv2.New(urlparserv2.WithFilter(urlparserv2.NewFilterLeser()), urlparserv2.WithPlusLeerzeichen(true))
	woertlich := []*urlparserv2.Parser{flMitLeser(), urlparserv2.New(urlparserv2.WithFilter(urlparserv2.NewFilterLeser()), urlparserv2.WithPlusLeerzeichen(false))}
	erwarte := func(x flAusgang) erw {
		if x.v != (flV{}) {
			return flOrt(x.v, 1)
		}
		return flFilterOk(x.text, x.baum, model.Optionen{})
	}
	for _, f := range faelle {
		pruefe(t, leer, "/S", flQPlus(f.q), erwarte(f.leer))
		for _, p := range woertlich {
			pruefe(t, p, "/S", flQPlus(f.q), erwarte(f.wort))
		}
		// der Leser allein kennt keine Lesart: ein `+` im Text bleibt `+`
		if f.wort.v == (flV{}) {
			flGut(t, f.q, f.wort.baum)
		} else {
			flFehler(t, f.q, f.wort.v)
		}
	}
}
