package model_test

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// Die Tests der Auswertung der Funktionen (SPEC-191 Nr. 2 d). model.FilterWert erreicht die Programmfehler der Auswertung selbst,
// FuehreAus die Auswertung hinter der Typprüfung. Die Orakel kommen aus der Standardbibliothek je Codepunkt und aus eigenen
// Schleifen, nicht aus dem Code des Pakets.

// ffL ist ein Literal der Art Zeichenkette in der Literalform (SPEC-165 Nr. 2).
func ffL(s string) model.FilterLiteral {
	return lit(model.LiteralZeichenkette, "'"+strings.ReplaceAll(s, "'", "''")+"'")
}

func ffArt(name string, art model.WertArt, text string) model.PropertyWert {
	return model.PropertyWert{Name: name, Wert: model.Wert{Art: art, Text: text}}
}
func ffText(name, s string) model.PropertyWert { return ffArt(name, model.ArtString, s) }
func ffNull(name string) model.PropertyWert    { return ffArt(name, model.ArtNull, "") }

// ffE ist eine Entity des Typs ffTyp mit der Key-Property Id.
func ffE(id int, props ...model.PropertyWert) model.Entity {
	return model.Entity{Typ: "Ns.F", Schluessel: strconv.Itoa(id),
		Properties: append([]model.PropertyWert{ffArt("Id", model.ArtInt32, strconv.Itoa(id))}, props...)}
}

// ffTyp hat den Schlüssel Id und die Texte N und M.
func ffTyp() model.EntityType {
	return model.EntityType{Name: "Ns.F", Keys: []string{"Id"}, Properties: []model.Property{
		{Name: "Id", EdmType: "Edm.Int32"}, {Name: "N", EdmType: "Edm.String"}, {Name: "M", EdmType: "Edm.String"}}}
}

// ffIDs führt den Filter über FuehreAus aus und liefert die Schlüssel des Ergebnisses.
func ffIDs(es []model.Entity, a model.FilterAusdruck) ([]string, error) {
	r, err := model.FuehreAus(ffTyp(), es, model.Optionen{Filter: abF(a)}, nil)
	if err != nil {
		return nil, err
	}
	ids := []string{}
	for _, e := range r.Entities {
		ids = append(ids, e.Schluessel)
	}
	return ids, nil
}

type fremdFF struct{}

func (fremdFF) IstFilterAusdruck() {}

// TestFunktionAuswertungProgrammfehler (F9, SPEC-167 Nr. 7, SPEC-190 Nr. 3 g): in der Auswertung selbst sind ein Name außerhalb der
// sechs, ein Name am anderen Typ, ein Argument nil, als Zeiger oder fremder Knoten ErrUngueltig, auch wenn ein Argument null ist.
func TestFunktionAuswertungProgrammfehler(t *testing.T) {
	e := ffE(1, ffText("N", "x"), ffNull("Z"))
	var faelle []model.FilterAusdruck
	for _, nm := range []model.FunktionName{"", "TOLOWER", "contains", "x"} {
		faelle = append(faelle, fn1(nm, prop("N")), fn1(nm, prop("Z")), fn2(nm, prop("N"), prop("N")), fn2(nm, prop("Z"), prop("N")))
	}
	for _, nm := range fnNamen2() {
		faelle = append(faelle, fn1(nm, prop("N")), fn1(nm, prop("Z")))
	}
	for _, nm := range fnNamen1() {
		faelle = append(faelle, fn2(nm, prop("N"), prop("N")), fn2(nm, prop("N"), prop("Z")))
	}
	for _, s := range fnStellen() {
		for _, rest := range []model.FilterAusdruck{prop("N"), prop("Z")} {
			faelle = append(faelle, s.baue(nil, rest), s.baue(&model.FilterEigenschaft{Name: "N"}, rest), s.baue(fremdFF{}, rest))
		}
	}
	for _, a := range faelle {
		if _, err := model.FilterWert(a, e); !errors.Is(err, model.ErrUngueltig) {
			t.Errorf("%#v: %v, erwartet ErrUngueltig", a, err)
		}
	}
	if len(faelle) != 4*4+3*2+3*2+9*2*3 {
		t.Errorf("%d Fälle", len(faelle))
	}
}

// ffBMP ruft f für jeden Codepunkt von U+0000 bis U+FFFF ohne die Surrogate und liefert ihre Zahl.
func ffBMP(f func(r rune)) int {
	n := 0
	for r := rune(0); r <= 0xFFFF; r++ {
		if r >= 0xD800 && r <= 0xDFFF {
			continue
		}
		f(r)
		n++
	}
	return n
}

// ffBMPMenge ist die Zählprüfung: 65536 Codepunkte ohne 2048 Surrogate.
const ffBMPMenge = 63488

// Zählprüfung über U+FFFF je Richtung (Tabellen von Go 1.27.1): Codepunkte, die unicode.ToLower bzw. unicode.ToUpper ändert,
// und davon die Vielfachen von 64.
const (
	ffUeberMitAbbildung           = 307
	ffUeberStichprobeMitAbbildung = 6
)

// ffEins wertet eine Funktion mit einem Argument auf dem Text s aus.
func ffEins(n model.FunktionName, s string) (model.Wert, error) {
	return model.FilterWert(fn1(n, prop("N")), ffE(1, ffText("N", s)))
}

// TestFunktionFallabbildung (F10, SPEC-191 Nr. 2 d): tolower und toupper bilden jeden Codepunkt von U+0000 bis U+FFFF ohne
// Surrogate einzeln ab (Orakel unicode.ToLower bzw. unicode.ToUpper je Codepunkt), mit dem Codepunkt vorn, in der Mitte und
// hinten zwischen ASCII-Buchstaben beider Schreibweisen; die Zahl der Codepunkte bleibt gleich. Über U+FFFF je Richtung jeder
// Codepunkt mit Abbildung an den drei Stellen und von den übrigen jeder 64. in der Mitte. Dazu Goldens ohne Sonderfälle.
func TestFunktionFallabbildung(t *testing.T) {
	fehler, n := 0, 0
	abb := []struct {
		name model.FunktionName
		f    func(rune) rune
	}{{model.FunktionTolower, unicode.ToLower}, {model.FunktionToupper, unicode.ToUpper}}
	cp := ffBMP(func(r rune) {
		for _, a := range abb {
			for _, ein := range [][]rune{{r, 'A', 'b'}, {'A', r, 'b'}, {'A', 'b', r}} {
				soll := make([]rune, len(ein))
				for i, c := range ein {
					soll[i] = a.f(c)
				}
				w, err := ffEins(a.name, string(ein))
				if err != nil || w.Art != model.ArtString || w.Text != string(soll) || utf8.RuneCountInString(w.Text) != len(ein) {
					if fehler++; fehler <= 10 {
						t.Errorf("%s(U+%04X an %v): %+v %v, erwartet %q", a.name, r, ein, w, err, string(soll))
					}
				}
				n++
			}
		}
	})
	if fehler != 0 || cp != ffBMPMenge || n != ffBMPMenge*6 {
		t.Errorf("%d Abweichungen, %d Codepunkte, %d Fälle", fehler, cp, n)
	}
	// über U+FFFF je Richtung jeder Codepunkt, den das Orakel ändert, an allen drei Stellen; von den übrigen jeder 64. in der
	// Mitte, die anderen sind ungeprüft
	for _, a := range abb {
		mit, stichprobe := 0, 0
		for r := rune(0x10000); r <= unicode.MaxRune; r++ {
			var formen [][]rune
			switch {
			case a.f(r) != r:
				formen = [][]rune{{r, 'A', 'b'}, {'A', r, 'b'}, {'A', 'b', r}}
				mit++
			case r%64 == 0:
				formen = [][]rune{{'A', r, 'b'}}
				stichprobe++
			}
			for _, ein := range formen {
				soll := make([]rune, len(ein))
				for i, c := range ein {
					soll[i] = a.f(c)
				}
				if w, err := ffEins(a.name, string(ein)); err != nil || w.Text != string(soll) {
					t.Errorf("%s(U+%X an %v): %+v %v", a.name, r, ein, w, err)
				}
			}
		}
		if mit != ffUeberMitAbbildung || stichprobe != 16384-ffUeberStichprobeMitAbbildung {
			t.Errorf("%s über U+FFFF: %d mit Abbildung, %d in der Stichprobe ohne", a.name, mit, stichprobe)
		}
	}
	for _, g := range []struct {
		name      model.FunktionName
		ein, soll string
	}{
		{model.FunktionTolower, "ÄÖÜ", "äöü"}, {model.FunktionToupper, "straße", "STRAßE"}, {model.FunktionTolower, "ΣΑΣ", "σασ"},
		{model.FunktionToupper, "i", "I"}, {model.FunktionTolower, "I", "i"}, {model.FunktionTolower, string(rune(0x130)), "i"},
		{model.FunktionTolower, "", ""},
	} {
		if w, err := ffEins(g.name, g.ein); err != nil || w != (model.Wert{Art: model.ArtString, Text: g.soll}) {
			t.Errorf("%s(%q): %+v %v, erwartet %q", g.name, g.ein, w, err, g.soll)
		}
	}
}

// ffLeerraum ist die Menge von SPEC-191 Nr. 2 d, aus dem Wortlaut gebildet: U+0009 bis U+000D, U+0020, U+0085, U+00A0 und die
// Kategorie Z.
func ffLeerraum(r rune) bool {
	return (r >= 0x09 && r <= 0x0D) || r == 0x20 || r == 0x85 || r == 0xA0 || unicode.Is(unicode.Z, r)
}

// ffLeerraumMenge ist die Zählprüfung der Menge im Bereich U+0000 bis U+FFFF.
const ffLeerraumMenge = 25

// TestFunktionTrim (F11, SPEC-191 Nr. 2 d): trim entfernt jeden Codepunkt der Menge am Anfang und am Ende und keinen im Inneren;
// Schleife über U+0000 bis U+FFFF ohne Surrogate an Anfang, Ende, Mitte und als Text allein aus zwei Vorkommen. U+200B und U+FEFF
// sind nicht in der Menge und bleiben; gemischter Leerraum an beiden Rändern geht ganz.
func TestFunktionTrim(t *testing.T) {
	fehler, leer := 0, 0
	pruefe := func(ein, soll string) {
		if w, err := ffEins(model.FunktionTrim, ein); err != nil || w != (model.Wert{Art: model.ArtString, Text: soll}) {
			if fehler++; fehler <= 10 {
				t.Errorf("trim(%q): %+v %v, erwartet %q", ein, w, err, soll)
			}
		}
	}
	cp := ffBMP(func(r rune) {
		c := string(r)
		if ffLeerraum(r) {
			leer++
			pruefe(c+"ab", "ab")
			pruefe("ab"+c, "ab")
			pruefe(c+c, "")
		} else {
			pruefe(c+"ab", c+"ab")
			pruefe("ab"+c, "ab"+c)
			pruefe(c+c, c+c)
		}
		pruefe("a"+c+"b", "a"+c+"b")
	})
	if fehler != 0 || cp != ffBMPMenge || leer != ffLeerraumMenge {
		t.Errorf("%d Abweichungen, %d Codepunkte, %d im Leerraum", fehler, cp, leer)
	}
	if ffLeerraum(0x200B) || ffLeerraum(0xFEFF) || !ffLeerraum(0x3000) {
		t.Error("die Menge folgt nicht dem Wortlaut")
	}
	rand := string([]rune{0x09, 0x20, 0x3000, 0x0A, 0x85})
	pruefe(rand+"a b"+string([]rune{0xA0, 0x2029, 0x0D}), "a b")
	pruefe(string(rune(0x200B))+"ab"+string(rune(0xFEFF)), string(rune(0x200B))+"ab"+string(rune(0xFEFF)))
	pruefe("", "")
}

// ffEnthalten, ffBeginnt und ffEndet sind die Orakel über Bytes, ohne Code des Pakets und ohne das Paket strings.
func ffEnthalten(heu, nadel string) bool {
	for i := 0; i+len(nadel) <= len(heu); i++ {
		if heu[i:i+len(nadel)] == nadel {
			return true
		}
	}
	return false
}
func ffBeginnt(s, p string) bool { return len(s) >= len(p) && s[:len(p)] == p }
func ffEndet(s, p string) bool   { return len(s) >= len(p) && s[len(s)-len(p):] == p }

// ffZwei wertet eine Funktion mit zwei Argumenten auf den Texten e und z aus.
func ffZwei(n model.FunktionName, e, z string) (model.Wert, error) {
	return model.FilterWert(fn2(n, prop("N"), prop("M")), ffE(1, ffText("N", e), ffText("M", z)))
}

// ffWoerter sind alle Texte der Länge 0 bis 3 über a, b, A und é (zwei Bytes).
func ffWoerter() []string {
	r := []string{""}
	stufe := []string{""}
	for range 3 {
		var naechste []string
		for _, w := range stufe {
			for _, z := range []string{"a", "b", "A", "é"} {
				naechste = append(naechste, w+z)
			}
		}
		r = append(r, naechste...)
		stufe = naechste
	}
	return r
}

// TestFunktionVergleich (F12, SPEC-191 Nr. 2 d): substringof, startswith und endswith über jedes geordnete Paar der 85 Texte
// (Länge 0 bis 3 über a, b, A, é): bytegleich, Schreibweise zählt, Folge der Argumente, der leere Text; Orakel über Bytes. Dazu
// Goldens mit Namen der Form und über Literale.
func TestFunktionVergleich(t *testing.T) {
	orakel := map[model.FunktionName]func(e, z string) bool{
		model.FunktionSubstringof: func(e, z string) bool { return ffEnthalten(z, e) },
		model.FunktionStartswith:  ffBeginnt,
		model.FunktionEndswith:    ffEndet,
	}
	woerter := ffWoerter()
	fehler, n := 0, 0
	for _, nm := range fnNamen2() {
		for _, e := range woerter {
			for _, z := range woerter {
				soll := model.Wert{Art: model.ArtBoolean, Text: strconv.FormatBool(orakel[nm](e, z))}
				if w, err := ffZwei(nm, e, z); err != nil || w != soll {
					if fehler++; fehler <= 10 {
						t.Errorf("%s(%q,%q): %+v %v, erwartet %s", nm, e, z, w, err, soll.Text)
					}
				}
				n++
			}
		}
	}
	if fehler != 0 || len(woerter) != 85 || n != 3*85*85 {
		t.Errorf("%d Abweichungen, %d Texte, %d Fälle", fehler, len(woerter), n)
	}
	zerlegt := "cafe" + string(rune(0x301))
	for _, g := range []struct {
		form string
		nm   model.FunktionName
		e, z string
		soll bool
	}{
		{"gleich", model.FunktionSubstringof, "abc", "abc", true}, {"gleich", model.FunktionStartswith, "abc", "abc", true},
		{"gleich", model.FunktionEndswith, "abc", "abc", true},
		{"Mitte", model.FunktionSubstringof, "b", "abc", true}, {"Mitte vertauscht", model.FunktionSubstringof, "abc", "b", false},
		{"Präfix", model.FunktionStartswith, "abc", "ab", true}, {"Präfix vertauscht", model.FunktionStartswith, "ab", "abc", false},
		{"Suffix", model.FunktionEndswith, "abc", "bc", true}, {"Suffix vertauscht", model.FunktionEndswith, "bc", "abc", false},
		{"fehlt", model.FunktionSubstringof, "x", "abc", false},
		{"leer in Erstes", model.FunktionSubstringof, "", "abc", true}, {"leer in Zweites", model.FunktionStartswith, "abc", "", true},
		{"leer in Zweites", model.FunktionEndswith, "abc", "", true}, {"leer in Zweites", model.FunktionSubstringof, "abc", "", false},
		{"Schreibweise", model.FunktionSubstringof, "A", "abc", false}, {"Schreibweise", model.FunktionStartswith, "Abc", "a", false},
		{"jenseits ASCII", model.FunktionEndswith, "café", "é", true}, {"ohne Normalisierung", model.FunktionEndswith, zerlegt, "é", false},
		{"ohne Normalisierung", model.FunktionSubstringof, "é", zerlegt, false},
	} {
		if w, err := ffZwei(g.nm, g.e, g.z); err != nil || w != (model.Wert{Art: model.ArtBoolean, Text: strconv.FormatBool(g.soll)}) {
			t.Errorf("%s: %s(%q,%q): %+v %v", g.form, g.nm, g.e, g.z, w, err)
		}
	}
	for _, g := range []struct {
		a    model.FilterAusdruck
		soll string
	}{
		{fn2(model.FunktionStartswith, ffL("abc"), ffL("a")), "true"}, {fn2(model.FunktionStartswith, ffL("a"), ffL("abc")), "false"},
		{fn2(model.FunktionStartswith, ffL("O'Hara"), ffL("O'")), "true"}, {fn2(model.FunktionSubstringof, ffL("'"), ffL("O'Hara")), "true"},
	} {
		if w, err := model.FilterWert(g.a, ffE(1)); err != nil || w != (model.Wert{Art: model.ArtBoolean, Text: g.soll}) {
			t.Errorf("%#v: %+v %v, erwartet %s", g.a, w, err, g.soll)
		}
	}
}

// ffEinbettung ist ein Elternknoten um eine Funktion f mit der Erwartung, ob eine Entity durchgeht, wenn f null bzw. unbekannt
// ist (SPEC-191 Nr. 2 d, SPEC-166 Nr. 4, 5).
type ffEinbettung struct {
	name   string
	baue   func(f model.FilterAusdruck) model.FilterAusdruck
	durchl bool
}

func ffEinbettungen(zwei bool) []ffEinbettung {
	if zwei {
		return []ffEinbettung{
			{"Wurzel", func(f model.FilterAusdruck) model.FilterAusdruck { return f }, false},
			{"not", func(f model.FilterAusdruck) model.FilterAusdruck { return nicht(f) }, false},
			{"eq false", func(f model.FilterAusdruck) model.FilterAusdruck { return vgl("eq", f, falschLi()) }, false},
			{"ne true", func(f model.FilterAusdruck) model.FilterAusdruck { return vgl("ne", f, wahrLit()) }, true},
			{"eq null", func(f model.FilterAusdruck) model.FilterAusdruck { return vgl("eq", f, nul()) }, true},
		}
	}
	return []ffEinbettung{
		{"eq M", func(f model.FilterAusdruck) model.FilterAusdruck { return vgl("eq", f, prop("M")) }, false},
		{"ne M", func(f model.FilterAusdruck) model.FilterAusdruck { return vgl("ne", f, prop("M")) }, true},
		{"eq null", func(f model.FilterAusdruck) model.FilterAusdruck { return vgl("eq", f, nul()) }, true},
		{"ne null", func(f model.FilterAusdruck) model.FilterAusdruck { return vgl("ne", f, nul()) }, false},
		{"startswith(f,M) ne true", func(f model.FilterAusdruck) model.FilterAusdruck {
			return vgl("ne", fn2(model.FunktionStartswith, f, prop("M")), wahrLit())
		}, true},
	}
}

// TestFunktionNull (F13, SPEC-191 Nr. 2 d): null in einem Argument macht FilterFunktion1 zu null und FilterFunktion2 zu unbekannt.
// Neun Argumentstellen × drei Quellen des null (Property mit Wert null, FilterNull, innere Funktion über null) × fünf Einbettungen
// je Typ, über FuehreAus; die andere Stelle trägt einen Text. Dazu beide Argumente null.
func TestFunktionNull(t *testing.T) {
	es := []model.Entity{ffE(1, ffNull("N"), ffText("M", "abc"))}
	quellen := []struct {
		name string
		x    model.FilterAusdruck
	}{{"Property", prop("N")}, {"FilterNull", nul()}, {"innere Funktion", fn1(model.FunktionTolower, prop("N"))}}
	n := 0
	for _, s := range fnStellen() {
		for _, q := range quellen {
			for _, eb := range ffEinbettungen(s.zwei) {
				soll := []string{}
				if eb.durchl {
					soll = []string{"1"}
				}
				got, err := ffIDs(es, eb.baue(s.baue(q.x, prop("M"))))
				if err != nil || !slices.Equal(got, soll) {
					t.Errorf("%s, null aus %s, %s: %v %v, erwartet %v", s.name, q.name, eb.name, got, err, soll)
				}
				n++
			}
		}
	}
	for _, nm := range fnNamen2() {
		for _, eb := range ffEinbettungen(true) {
			soll := []string{}
			if eb.durchl {
				soll = []string{"1"}
			}
			if got, err := ffIDs(es, eb.baue(fn2(nm, prop("N"), nul()))); err != nil || !slices.Equal(got, soll) {
				t.Errorf("%s(null,null), %s: %v %v", nm, eb.name, got, err)
			}
			n++
		}
	}
	if n != 9*3*5+3*5 {
		t.Errorf("%d Fälle", n)
	}
}

// ffGolden ist ein Filter mit verschachtelten Funktionen und den Schlüsseln, die er über ffDaten durchlässt.
type ffGolden struct {
	name  string
	a     model.FilterAusdruck
	soll  []string
	namen []string
}

// ffDaten: N und M in verschiedener Schreibweise, N mit Leerraum am Rand, einmal N null.
func ffDaten() []model.Entity {
	return []model.Entity{ffE(1, ffText("N", " Abc "), ffText("M", "aBC")), ffE(2, ffText("N", "xyz"), ffText("M", "XYZ")),
		ffE(3, ffNull("N"), ffText("M", "q"))}
}

func ffGoldens() []ffGolden {
	tl := func(a model.FilterAusdruck) model.FilterAusdruck { return fn1(model.FunktionTolower, a) }
	tu := func(a model.FilterAusdruck) model.FilterAusdruck { return fn1(model.FunktionToupper, a) }
	tr := func(a model.FilterAusdruck) model.FilterAusdruck { return fn1(model.FunktionTrim, a) }
	n, m := prop("N"), prop("M")
	return []ffGolden{
		{"substringof('b',tolower(N)) eq true", vgl("eq", fn2(model.FunktionSubstringof, ffL("b"), tl(n)), wahrLit()), []string{"1"}, []string{"N"}},
		{"substringof('b',N)", fn2(model.FunktionSubstringof, ffL("b"), n), []string{"1"}, []string{"N"}},
		{"substringof('B',N)", fn2(model.FunktionSubstringof, ffL("B"), n), []string{}, []string{"N"}},
		{"tolower(tolower(trim(N))) eq 'abc'", vgl("eq", tl(tl(tr(n))), ffL("abc")), []string{"1"}, []string{"N"}},
		{"tolower(trim(N)) eq tolower(M)", vgl("eq", tl(tr(n)), tl(m)), []string{"1", "2"}, []string{"N", "M"}},
		{"toupper(trim(N)) eq toupper(M)", vgl("eq", tu(tr(n)), tu(m)), []string{"1", "2"}, []string{"N", "M"}},
		{"tolower(N) eq toupper(M)", vgl("eq", tl(n), tu(m)), []string{}, []string{"N", "M"}},
		{"startswith(N,' A') and endswith(M,'C')", verk("and", fn2(model.FunktionStartswith, n, ffL(" A")), fn2(model.FunktionEndswith, m, ffL("C"))),
			[]string{"1"}, []string{"N", "M"}},
		{"not startswith(N,'x')", nicht(fn2(model.FunktionStartswith, n, ffL("x"))), []string{"1"}, []string{"N"}},
		{"startswith(N,'x') or endswith(M,'q')", verk("or", fn2(model.FunktionStartswith, n, ffL("x")), fn2(model.FunktionEndswith, m, ffL("q"))),
			[]string{"2", "3"}, []string{"N", "M"}},
		{"trim(N) eq null", vgl("eq", tr(n), nul()), []string{"3"}, []string{"N"}},
		{"startswith(tolower(M),tolower(N)) ne false", vgl("ne", fn2(model.FunktionStartswith, tl(m), tl(n)), falschLi()), []string{"2", "3"}, []string{"M", "N"}},
	}
}

// TestFunktionVerschachtelt (F14, SPEC-191 Nr. 2 c, 2 d): eine Funktion als Argument und als Operand eines Vergleichs, einer
// Verknüpfung und von not, gegen die ausgeschriebene Erwartung.
func TestFunktionVerschachtelt(t *testing.T) {
	for _, g := range ffGoldens() {
		if got, err := ffIDs(ffDaten(), g.a); err != nil || !slices.Equal(got, g.soll) {
			t.Errorf("%s: %v %v, erwartet %v", g.name, got, err, g.soll)
		}
	}
}

// TestFunktionArgumentArt (F14, SPEC-191 Nr. 2 d, SPEC-190 Nr. 3 g): jedes Argument wird ausgewertet, auch nach einem null; ein
// Wert einer anderen Art als string und null (die sieben anderen Arten von Werten, redigiert und eine unbekannte Art) ist
// ErrUngueltig an jeder der neun Argumentstellen, vor und nach einem null an der anderen Stelle (Property, FilterNull, innere
// Funktion über null) und als Kind eines Knotens, der ohne den Fehler keinen meldete.
func TestFunktionArgumentArt(t *testing.T) {
	arten := []struct {
		art  model.WertArt
		text string
	}{{model.ArtBoolean, "true"}, {model.ArtInt32, "1"}, {model.ArtInt64, "1"}, {model.ArtDecimal, "1.5"},
		{model.ArtGUID, "00000000-0000-0000-0000-000000000000"}, {model.ArtDate, "2020-01-01"},
		{model.ArtDateTimeOffset, "2020-01-01T00:00:00Z"}, {model.ArtRedigiert, ""}, {"x", "y"}}
	n := 0
	for _, a := range arten {
		es := []model.Entity{ffE(1, ffNull("N"), ffArt("M", a.art, a.text))}
		for _, s := range fnStellen() {
			baeume := []model.FilterAusdruck{s.baue(prop("M"), prop("N")), s.baue(prop("M"), nul()), s.baue(prop("M"), fn1(model.FunktionTrim, prop("N")))}
			if s.zwei {
				baeume = append(baeume, nicht(s.baue(prop("M"), prop("N"))))
			} else {
				baeume = append(baeume, fn2(model.FunktionStartswith, prop("N"), s.baue(prop("M"), prop("N"))))
			}
			for _, b := range baeume {
				if _, err := model.FilterWert(b, es[0]); !errors.Is(err, model.ErrUngueltig) {
					t.Errorf("%s mit Art %q, %#v: %v", s.name, a.art, b, err)
				}
				n++
			}
		}
		// über FuehreAus: die Typprüfung lässt den Baum zu, die Auswertung meldet den Programmfehler (SPEC-190 Nr. 5 Stufe 6)
		if _, err := ffIDs(es, fn2(model.FunktionEndswith, prop("N"), prop("M"))); !errors.Is(err, model.ErrUngueltig) {
			t.Errorf("FuehreAus mit Art %q: %v", a.art, err)
		}
	}
	if n != 9*9*4 {
		t.Errorf("%d Fälle", n)
	}
}

// TestFunktionGleichzeitig (F15, SPEC-190 Nr. 6, SPEC-166 Nr. 8): acht Goroutinen rufen je mindestens 1000 mal FuehreAus mit den
// Goldens von F14 und FilterNamen auf denselben Bäumen und Entities; jedes Ergebnis gleicht der ausgeschriebenen Erwartung. Das
// Datenrennen findet `make test-race`.
func TestFunktionGleichzeitig(t *testing.T) {
	goldens := ffGoldens()
	daten := ffDaten()
	const goroutinen = 8
	durchlaeufe := max(1000, 3*len(goldens))
	var wg sync.WaitGroup
	var mu sync.Mutex
	start := make(chan struct{})
	abweichungen := 0
	for g := range goroutinen {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for i := range durchlaeufe {
				k := (i + g*5) % len(goldens)
				got, err := ffIDs(daten, goldens[k].a)
				if err != nil || !slices.Equal(got, goldens[k].soll) || !slices.Equal(model.FilterNamen(goldens[k].a), goldens[k].namen) {
					mu.Lock()
					abweichungen++
					mu.Unlock()
				}
			}
		}()
	}
	close(start)
	wg.Wait()
	if abweichungen != 0 {
		t.Errorf("%d Abweichungen", abweichungen)
	}
	if len(goldens) != 12 {
		t.Errorf("%d Goldens", len(goldens))
	}
}
