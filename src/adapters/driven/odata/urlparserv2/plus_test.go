package urlparserv2_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/adapters/driven/odata/urlparserv2"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// plusLesart ist eine Folge der Optionen WithPlusLeerzeichen und die Lesart, die SPEC-173 Nr. 8 dazu nennt: ohne Option und mit
// false wörtlich, mit true Leerzeichen, die letzte Option gilt.
type plusLesart struct {
	name        string
	folge       []bool
	leerzeichen bool
}

// plusLesarten ist die Menge der Lesarten: ohne Option, false, true und zwei Optionen in beiden Folgen (5).
func plusLesarten() []plusLesart {
	return []plusLesart{
		{"ohne Option", nil, false},
		{"false", []bool{false}, false},
		{"true", []bool{true}, true},
		{"false, true", []bool{false, true}, true},
		{"true, false", []bool{true, false}, false},
	}
}

// plusParser baut den Parser einer Lesart mit dem Leser von `$filter`, wie der Root ihn baut.
func plusParser(l plusLesart) *urlparserv2.Parser {
	opts := []urlparserv2.Option{urlparserv2.WithFilter(urlparserv2.NewFilterLeser())}
	for _, an := range l.folge {
		opts = append(opts, urlparserv2.WithPlusLeerzeichen(an))
	}
	return urlparserv2.New(opts...)
}

// plusVorlage ist eine Option mit einem Wert, in dem `|` die Stelle der Mitte markiert. unterscheidet sagt, ob die Grammatik der
// Option ein Leerzeichen anders liest als ein `+` (SPEC-173 Nr. 8 b: sie sieht das Leerzeichen und entscheidet nach ihrer Regel).
// Keinen Unterschied kennen `$top` und `$skip` (`+1` und Leerraum sind `wert`, SPEC-162 Nr. 4), `$select` (ohne Leerraum, `+` ist
// kein Zeichen eines Namens, Nr. 6), `$inlinecount` (`allpages+` ist `wert`, SPEC-173 Nr. 8 c) und `$format` (am Rand `format`,
// hinter `application/json;` gilt jeder Rest, Nr. 4).
type plusVorlage struct {
	option, wert  string
	unterscheidet bool
}

// plusVorlagen ist die Menge der Optionen: die sieben im Umfang (SPEC-173 Nr. 4), `$filter` zweimal (zwischen Wörtern und in einer
// Zeichenkette), ein Name ohne `$` und ein Parameter-Alias (Sonstige, Nr. 8 b) = 10.
func plusVorlagen() []plusVorlage {
	return []plusVorlage{
		{"$select", "Name,|Id", false},
		{"$orderby", "Name|desc", true},
		{"$top", "1|0", false},
		{"$skip", "1|0", false},
		{"$inlinecount", "all|pages", false},
		{"$filter", "Id%20eq|5", true},
		{"$filter", "Name%20eq%20'a|b'", true},
		{"$format", "application/json;|odata=verbose", false},
		{"sap-client", "0|01", true},
		{"@p", "'a|b'", true},
	}
}

// plusStelle bildet aus dem Wert vor und nach der Marke einen Wert mit `+` an einer Stelle.
type plusStelle struct {
	name  string
	bilde func(vor, nach string) string
}

// plusStellen ist die Menge der Stellen des `+` im Wert: Anfang, Mitte, Ende, zwei hintereinander und vor und nach `%2B`, `%2b`
// und `%20` an der Mitte = 10.
func plusStellen() []plusStelle {
	s := []plusStelle{
		{"Anfang", func(v, n string) string { return "+" + v + n }},
		{"Mitte", func(v, n string) string { return v + "+" + n }},
		{"Ende", func(v, n string) string { return v + n + "+" }},
		{"zwei hintereinander", func(v, n string) string { return v + "++" + n }},
	}
	for _, esc := range []string{"%2B", "%2b", "%20"} {
		s = append(s,
			plusStelle{"vor " + esc, func(v, n string) string { return v + "+" + esc + n }},
			plusStelle{"nach " + esc, func(v, n string) string { return v + esc + "+" + n }})
	}
	return s
}

// plusNachbarn ist die Menge der Folgen einer weiteren Option hinter der geprüften: keine und ein Name ohne `$` mit `+` im Wert (2).
func plusNachbarn() []string { return []string{"", "&z=a+b"} }

// plusErgebnis ist Ergebnis und Fehler eines Aufrufs.
type plusErgebnis struct {
	url model.ODataURL
	err error
}

func plusLies(p *urlparserv2.Parser, pfad, q string) plusErgebnis {
	u, err := p.ParseURL(pfad, q)
	return plusErgebnis{u, err}
}

// gleich vergleicht Ergebnis und Fehler: Typ und Felder des Fehlers (Ursache, Ort), nicht nur sein Text.
func (a plusErgebnis) gleich(b plusErgebnis) bool {
	return reflect.DeepEqual(a.url, b.url) && reflect.DeepEqual(a.err, b.err)
}

// TestPlusLesartAnJederStelle fängt Q6 und Q7 (SPEC-173 Nr. 8 a, b): jeder Aufruf mit `+` im Wert gleicht in der Lesart Leerzeichen
// dem Aufruf mit `%20`, in der Lesart wörtlich dem mit `%2B` an der Stelle jedes `+`, in Ergebnis und Fehler (Typ, Ursache, Ort).
// Generator: Option (10) × Stelle (10) × Nachbar (2) × Lesart (5) = 1000 Aufrufe; Orakel: dieselbe Query, in der jedes `+` als
// Escape steht, gelesen von einem Parser ohne Option (die Query enthält dann kein `+`). Dazu zählt der Test je Option die Zellen ohne
// Nachbarn, in denen beide Lesarten verschieden lesen: wo die Grammatik einen Unterschied kennt, ist ihre Zahl größer als 0, sonst 0.
func TestPlusLesartAnJederStelle(t *testing.T) {
	vorlagen, stellen, nachbarn, lesarten := plusVorlagen(), plusStellen(), plusNachbarn(), plusLesarten()
	zaehleMenge(t, "Optionen", len(vorlagen), 10)
	zaehleMenge(t, "Stellen", len(stellen), 10)
	zaehleMenge(t, "Nachbarn", len(nachbarn), 2)
	zaehleMenge(t, "Lesarten", len(lesarten), 5)
	referenz := urlparserv2.New(urlparserv2.WithFilter(urlparserv2.NewFilterLeser()))
	leer, woertlich := plusParser(plusLesart{folge: []bool{true}}), plusParser(plusLesart{})
	aufrufe := 0
	for _, v := range vorlagen {
		vor, nach, ok := strings.Cut(v.wert, "|")
		if !ok {
			t.Fatalf("Vorlage %s %q ohne Marke", v.option, v.wert)
		}
		verschieden := 0
		for _, s := range stellen {
			for _, nb := range nachbarn {
				q := v.option + "=" + s.bilde(vor, nach) + nb
				alsLeer := plusLies(referenz, "/S", strings.ReplaceAll(q, "+", "%20"))
				alsPlus := plusLies(referenz, "/S", strings.ReplaceAll(q, "+", "%2B"))
				for _, l := range lesarten {
					aufrufe++
					soll, wie := alsPlus, "%2B"
					if l.leerzeichen {
						soll, wie = alsLeer, "%20"
					}
					if got := plusLies(plusParser(l), "/S", q); !got.gleich(soll) {
						t.Errorf("Lesart %s, %s an Stelle %s: ParseURL(%q) = %+v, %v; erwartet wie mit %s: %+v, %v",
							l.name, v.option, s.name, q, got.url, got.err, wie, soll.url, soll.err)
					}
				}
				if nb == "" && !plusLies(leer, "/S", q).gleich(plusLies(woertlich, "/S", q)) {
					verschieden++
				}
			}
		}
		if v.unterscheidet != (verschieden > 0) {
			t.Errorf("%s %q: %d Zellen lesen in beiden Lesarten verschieden, die Spezifikation kennt einen Unterschied: %v",
				v.option, v.wert, verschieden, v.unterscheidet)
		}
	}
	zaehleMenge(t, "Aufrufe", aufrufe, 1000)
}

// zaehleMenge verlangt die Zahl der Elemente einer Menge, damit eine Schleife nicht still leer läuft.
func zaehleMenge(t *testing.T, name string, ist, soll int) {
	t.Helper()
	if ist != soll {
		t.Fatalf("Menge %s hat %d Elemente, erwartet %d", name, ist, soll)
	}
}

// filterVergleich ist `$filter` mit dem Text und dem Vergleich `name eq <Literal>`.
func filterVergleich(text, name string, art model.LiteralArt, literal string) model.Optionen {
	return model.Optionen{Filter: &model.FilterOption{Text: text, Ausdruck: model.FilterVergleich{
		Op: model.VergleichEq, Links: model.FilterEigenschaft{Name: name}, Rechts: model.FilterLiteral{Literal: model.Literal{Art: art, Text: literal}},
	}}}
}

// plusAbsolut ist ein Aufruf mit seiner Erwartung je Lesart, als eigener Wert aus SPEC-173 Nr. 8 und den Nummern, die es nennt,
// nicht aus dem Code des Lesers; der Text einer Zeichenkette trägt ihre Anführungszeichen (SPEC-161 Nr. 6 a). Ist woertlichWieEscape gesetzt, nennt die Spezifikation für die Lesart wörtlich allein „wie `%2B`“
// (Nr. 8 a); die Erwartung ist dann der Aufruf mit `%2B`.
type plusAbsolut struct {
	name, pfad, q      string
	leer, woertlich    erw
	woertlichWieEscape bool
}

func plusAbsolute() []plusAbsolut {
	nameDesc := optOk(model.Optionen{OrderBy: []model.Sortierung{{Name: "Name", Absteigend: true}}})
	q1 := "query/1"
	return []plusAbsolut{
		// Q8: das Escape bleibt `+`, in jeder Schreibweise, in `$filter` und in Sonstige.
		{"%2B in einer Zeichenkette", "/S", "$filter=Name%20eq%20'a%2Bb'",
			optOk(filterVergleich("Name eq 'a+b'", "Name", model.LiteralZeichenkette, "'a+b'")),
			optOk(filterVergleich("Name eq 'a+b'", "Name", model.LiteralZeichenkette, "'a+b'")), false},
		{"%2b in einer Zeichenkette", "/S", "$filter=Name%20eq%20'a%2bb'",
			optOk(filterVergleich("Name eq 'a+b'", "Name", model.LiteralZeichenkette, "'a+b'")),
			optOk(filterVergleich("Name eq 'a+b'", "Name", model.LiteralZeichenkette, "'a+b'")), false},
		{"%2B in Sonstige", "/S", "x=a%2Bb", optOk(sonstige("x", "a+b")), optOk(sonstige("x", "a+b")), false},
		{"%2b in Sonstige", "/S", "x=a%2bb", optOk(sonstige("x", "a+b")), optOk(sonstige("x", "a+b")), false},
		// Q9: Pfad, Name und der Wert einer Option außerhalb bleiben unberührt.
		{"Schlüssel im Pfad", "/S('a+b')", "", okR(entityR("S", teil("", model.LiteralZeichenkette, "'a+b'"))),
			okR(entityR("S", teil("", model.LiteralZeichenkette, "'a+b'"))), false},
		{"Schlüssel im Pfad mit Query", "/S('a+b')", "x=c+d", ok(entityR("S", teil("", model.LiteralZeichenkette, "'a+b'")), sonstige("x", "c d")),
			ok(entityR("S", teil("", model.LiteralZeichenkette, "'a+b'")), sonstige("x", "c+d")), false},
		{"Name mit +", "/S", "a+b=1", ung(model.URLOptionName, q1), ung(model.URLOptionName, q1), false},
		{"Systemoption mit + im Namen", "/S", "$top+=1", ung(model.URLOptionName, q1), ung(model.URLOptionName, q1), false},
		{"Option außerhalb", "/S", "$expand=a+b", kmp(model.KompatOption, q1), kmp(model.KompatOption, q1), false},
		// Q10: die Randformen von Nr. 8 c.
		{"Name+desc", "/S", "$orderby=Name+desc", nameDesc, ung(model.URLWert, q1), false},
		{"Vorzeichen", "/S", "$filter=Id%20eq%20+5", optOk(filterVergleich("Id eq  5", "Id", model.LiteralZahl, "5")),
			ung(model.URLLiteral, q1), false},
		{"Exponent", "/S", "$filter=Id%20eq%201e+3", ung(model.URLLiteral, q1), kmp(model.KompatLiteralTyp, q1), false},
		{"+ am Anfang von $filter", "/S", "$filter=+Id%20eq%201", ung(model.URLWert, q1), erw{}, true},
		{"+ am Ende von $filter", "/S", "$filter=Id%20eq%201+", ung(model.URLWert, q1), erw{}, true},
		{"Zeichenkette", "/S", "$filter=Name%20eq%20'a+b'", optOk(filterVergleich("Name eq 'a b'", "Name", model.LiteralZeichenkette, "'a b'")),
			optOk(filterVergleich("Name eq 'a+b'", "Name", model.LiteralZeichenkette, "'a+b'")), false},
		{"Versatz", "/S", "$filter=Created%20eq%20datetime'2020-01-01T00:00:00+01:00'", ung(model.URLLiteral, q1), ung(model.URLLiteral, q1), false},
		{"allpages+", "/S", "$inlinecount=allpages+", ung(model.URLWert, q1), ung(model.URLWert, q1), false},
		{"application/atom+xml", "/S", "$format=application/atom+xml", kmp(model.KompatFormat, q1), kmp(model.KompatFormat, q1), false},
		{"%+1 in $filter", "/S", "$filter=%+1", ung(model.URLKodierung, q1), ung(model.URLKodierung, q1), false},
		{"%+1 in Sonstige", "/S", "x=%+1", ung(model.URLKodierung, q1), ung(model.URLKodierung, q1), false},
	}
}

// TestPlusRandformen fängt Q8, Q9 und Q10 (SPEC-173 Nr. 8 a bis c): 20 Aufrufe mit absoluter Erwartung je Lesart (5), 100 Zellen.
// Für `+` am Anfang und Ende von `$filter` nennt die Spezifikation in der Lesart wörtlich allein „wie `%2B`“; dort gilt die Relation.
func TestPlusRandformen(t *testing.T) {
	faelle, lesarten := plusAbsolute(), plusLesarten()
	zaehleMenge(t, "Fälle", len(faelle), 20)
	referenz := urlparserv2.New(urlparserv2.WithFilter(urlparserv2.NewFilterLeser()))
	zellen := 0
	for _, f := range faelle {
		for _, l := range lesarten {
			zellen++
			p := plusParser(l)
			switch {
			case l.leerzeichen:
				pruefe(t, p, f.pfad, f.q, f.leer)
			case f.woertlichWieEscape:
				soll := plusLies(referenz, f.pfad, strings.ReplaceAll(f.q, "+", "%2B"))
				if got := plusLies(p, f.pfad, f.q); !got.gleich(soll) || soll.err == nil {
					t.Errorf("Lesart %s, %s: %+v, %v; erwartet den Fehler wie mit %%2B: %v", l.name, f.name, got.url, got.err, soll.err)
				}
			default:
				pruefe(t, p, f.pfad, f.q, f.woertlich)
			}
		}
	}
	zaehleMenge(t, "Zellen", zellen, 100)
}

// TestPlusLeseFilterOhneLesart fängt Q11 (SPEC-173 Nr. 8 b): der Leser von `$filter` unmittelbar kennt keine Lesart, ein `+` ist `+`.
func TestPlusLeseFilterOhneLesart(t *testing.T) {
	g := urlparserv2.NewFilterLeser()
	_, err := g.LeseFilter("Id eq +5")
	var uf *model.URLFehler
	if !errors.As(err, &uf) || uf.Ursache != model.URLLiteral || uf.Ort != "" {
		t.Errorf("LeseFilter(%q): %v, erwartet URLFehler literal ohne Ort", "Id eq +5", err)
	}
	a, err := g.LeseFilter("Name eq 'a+b'")
	soll := filterVergleich("", "Name", model.LiteralZeichenkette, "'a+b'").Filter.Ausdruck
	if err != nil || !reflect.DeepEqual(a, soll) {
		t.Errorf("LeseFilter(%q) = %+v, %v; erwartet %+v", "Name eq 'a+b'", a, err, soll)
	}
}
