package urlparserv2_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// Die Tests dieser Datei sind Schleifen über die Mengen der Zusagen der Zeilen 6, 19 und 23; die Zeichen jenseits von ASCII
// entstehen aus Werten (flRune, AGENTS.md §3.18).

// flAufrufZeichen sind die Zeichen in der Mitte eines Wortlaufs vor `(`: U+0001 bis U+007F außer U+0020, `(`, `)`, `,` und `'`
// (die Läufe beenden), dazu sechs Zeichen jenseits von ASCII. Menge 128 = 122 + 6.
func flAufrufZeichen() []string {
	var zeichen []string
	for c := byte(1); c < 0x80; c++ {
		if c != ' ' && c != '(' && c != ')' && c != ',' && c != '\'' {
			zeichen = append(zeichen, string([]byte{c}))
		}
	}
	for _, r := range []int{0x85, 0xA0, 0x2003, 0x200B, 0x3000, 0xFEFF} {
		zeichen = append(zeichen, flRune(r))
	}
	return zeichen
}

// TestFlAufrufWortlaeufe (Zeile 23, SPEC-164 Nr. 4 c 1): ein Wortlauf unmittelbar vor `(` ist ein Aufruf, `filter`, und der Aufruf
// geht der Prüfung des Namens, von `$` und `@` voraus: auch mit jedem Zeichen in der Mitte, das kein Name erlaubt, mit `$` und `@`
// am Anfang, mit einem Pfad oder qualifizierten Namen mit ungültigem Glied und mit einem Namen über 128 Zeichen.
// Menge 267 = 128 Zeichen × 2 Stellen (256) + 6 Anfänge mit `$` oder `@` + 1 Name über 128 Zeichen + 4 Pfade. Die Wortarten der
// Lesefolge und die Anfänge mit `_` oder Nicht-ASCII: flAufrufWortarten.
func TestFlAufrufWortlaeufe(t *testing.T) {
	flAufrufWortarten(t)
	n := 0
	flAufruf := func(text string) {
		t.Helper()
		flFehler(t, text, flK(model.KompatFilter))
		n++
	}
	zeichen := flAufrufZeichen()
	if len(zeichen) != 128 {
		t.Fatalf("%d Zeichen, erwartet 128", len(zeichen))
	}
	for _, c := range zeichen {
		flAufruf("a" + c + "b(1)")
		flAufruf("a" + c + "(1)")
	}
	for _, s := range []string{"$x(1)", "@p(1)", "$(1)", "@(1)", "$it(1)", "$root/a(1)"} {
		flAufruf(s)
	}
	flAufruf(flWiederholt("a", 129) + "(1)")
	for _, s := range []string{"a//b(1)", "a/1(1)", "a..b(1)", "a/b.c(1)"} {
		flAufruf(s)
	}
	if n != 267 {
		t.Errorf("%d Fälle, erwartet 267", n)
	}
}

// flAufrufWortarten (SPEC-164 Nr. 4 c 1, 4 d): am Platz eines Operanden ist jedes Wort der Lesefolge unmittelbar vor `(` ein
// Aufruf, in jeder ASCII-Schreibweise: `null`, `true`, `false`, `INF`, `NaN` und die Operatorwörter außer `not`, dazu Läufe, die
// mit `_` oder einem Buchstaben jenseits von ASCII beginnen. `not(` ist in keiner ASCII-Schreibweise ein Aufruf. `-INF` und die
// Guid-Form sind Literal-Läufe (Nr. 4 b) und stehen nicht in der Menge.
// Menge 414 = (200 Schreibweisen von 21 Wörtern + 7 Anfänge) × 2 Plätze, dazu 16 = 8 Schreibweisen von `not` × 2 Plätze.
func flAufrufWortarten(t *testing.T) {
	t.Helper()
	woerter := []string{"null", "true", "false", "inf", "nan", "eq", "ne", "gt", "ge", "lt", "le", "and", "or",
		"has", "in", "add", "sub", "mul", "div", "divby", "mod"}
	var namen []string
	for _, w := range woerter {
		namen = append(namen, flSchreibweisen(w)...)
	}
	// U+00E4, U+4E2D und U+03A9 sind Buchstaben.
	namen = append(namen, "_", "_a", "_null", flRune(0xE4), flRune(0xE4)+"rger", flRune(0x4E2D)+"a", flRune(0x3A9))
	n := 0
	for _, name := range namen {
		flBeide(t, name+"(1)", flK(model.KompatFilter))
		n += 2
	}
	nicht := 0
	for _, s := range flSchreibweisen("not") {
		flGut(t, s+"(Id)", flNicht(flEig("Id")))
		flGut(t, "Id eq "+s+"(Id)", flBin("eq", flEig("Id"), flNicht(flEig("Id"))))
		nicht += 2
	}
	if len(woerter) != 21 || n != 414 || nicht != 16 {
		t.Errorf("%d Wörter, %d Aufrufe, %d mit `not`; erwartet 21, 414, 16", len(woerter), n, nicht)
	}
}

// flV4Form ist eine Form von V4 ohne Präfix: text, davon die ersten praefix Zeichen sind die Form, der Rest bleibt ungeprüft.
type flV4Form struct {
	text    string
	praefix int
}

// flV4Formen sind neun Formen: drei Datum und Zeitpunkt, drei Uhrzeit, drei Guid (Buchstabe am Anfang, groß, Ziffer am Anfang).
// Länge 10, 20, 25, 5, 8, 10, 36, 36, 36 (Summe 186 Stellen).
func flV4Formen() []flV4Form {
	return []flV4Form{
		{"2020-01-01", 10}, {"2020-01-01T00:00:00Z", 10}, {"2020-01-01T00:00:00+02:00", 10},
		{"12:30", 5}, {"12:30:00", 5}, {"12:30:00.5", 5},
		{guidBasis, 36}, {strings.ToUpper(guidBasis), 36}, {"00" + guidBasis[2:], 36},
	}
}

// flV4Urteil ist das Urteil über einen Lauf, der nicht mehr die Form von V4 hat: beginnt er mit einer ASCII-Ziffer, ist er ein
// Literal-Lauf und `literal`, sonst ein Wortlauf mit einem Zeichen außerhalb der Namen und `wert` (SPEC-173 Nr. 5, Absatz
// *Literal-Lauf ohne Präfix* d; SPEC-164 Nr. 4 b und c 4).
func flV4Urteil(s string) flV {
	if s[0] >= '0' && s[0] <= '9' {
		return flU(model.URLLiteral)
	}
	return flU(model.URLWert)
}

// flBeide prüft s als linken und als rechten Operanden.
func flBeide(t *testing.T, s string, want flV) {
	t.Helper()
	flFehler(t, "Id eq "+s, want)
	flFehler(t, s+" eq 1", want)
}

// TestFlV4FormPositionen (Zeile 19, SPEC-173 Nr. 5 *Literal-Lauf ohne Präfix* c und d): die Form von V4 gilt Position für Position:
// ist an einer Stelle der Form ein `x`, ist der Lauf `literal` (Ziffer am Anfang) bzw. `wert` (`x` am Anfang), hinter der Form
// bleibt ein `x` ungeprüft (`wert`). Dazu die Guid-Form in der Länge: jede Löschung (35 Zeichen), jedes Einfügen (37 Zeichen),
// 38 bis 40 Zeichen und jede Kürzung auf 30 bis 34 Zeichen sind keine Guid-Form.
// Menge 350 = 186 Stellen + 72 Löschungen + 74 Einfügungen + 6 Verlängerungen + 12 Kürzungen. Die Ersatzzeichen je Stelle der
// Form: flV4Ersatzzeichen.
func TestFlV4FormPositionen(t *testing.T) {
	flV4Ersatzzeichen(t)
	n := 0
	stellen := 0
	for _, f := range flV4Formen() {
		stellen += len(f.text)
		for p := range len(f.text) {
			s := f.text[:p] + "x" + f.text[p+1:]
			want := flU(model.URLWert)
			if p < f.praefix {
				want = flV4Urteil(s)
			}
			flBeide(t, s, want)
			n++
		}
	}
	if stellen != 186 {
		t.Fatalf("%d Stellen, erwartet 186", stellen)
	}
	loesch, einfuegen, verlaengert, gekuerzt := 0, 0, 0, 0
	for _, g := range []string{guidBasis, "00" + guidBasis[2:]} {
		for p := range len(g) {
			s := g[:p] + g[p+1:]
			flBeide(t, s, flV4Urteil(s))
			loesch++
		}
		for p := 0; p <= len(g); p++ {
			s := g[:p] + "a" + g[p:]
			flBeide(t, s, flV4Urteil(s))
			einfuegen++
		}
		for k := 2; k <= 4; k++ {
			s := g + flWiederholt("a", k)
			flBeide(t, s, flV4Urteil(s))
			verlaengert++
		}
		for k := 1; k <= 6; k++ {
			s := g[:len(g)-k]
			flBeide(t, s, flV4Urteil(s))
			gekuerzt++
		}
	}
	if loesch != 72 || einfuegen != 74 || verlaengert != 6 || gekuerzt != 12 {
		t.Errorf("%d, %d, %d, %d Fälle, erwartet 72, 74, 6, 12", loesch, einfuegen, verlaengert, gekuerzt)
	}
	if n+loesch+einfuegen+verlaengert+gekuerzt != 350 {
		t.Errorf("%d Fälle, erwartet 350", n+loesch+einfuegen+verlaengert+gekuerzt)
	}
}

// Die Muster des Orakels von flV4Orakel, aus dem Wortlaut von SPEC-164 Nr. 4 b und SPEC-173 Nr. 3 und 5.
var (
	flGUIDMuster = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	flZahlMuster = regexp.MustCompile(`^-?[0-9]+([Ll]|[Mm]|\.[0-9]+[Mm]?)?$`)
	flTypMuster  = regexp.MustCompile(`^(-INF|-?[0-9]+(\.[0-9]+)?([dDfF]|[eE][+-]?[0-9]+))$`)
	flV4Muster   = regexp.MustCompile(`^([0-9]{4}-[0-9]{2}-[0-9]{2}|[0-9]{2}:[0-9]{2})`)
	flLiteralAn  = regexp.MustCompile(`^([0-9+.]|-[0-9.])`)
)

// flV4Orakel ist das Urteil über einen Lauf ohne Präfix, unabhängig vom Leser: die Guid-Form ist `wert`; ein Literal-Lauf (Beginn
// mit Ziffer, `+`, `.` oder `-` vor Ziffer oder `.`, oder `-INF`) ist eine Zahl (gelesen, zahl wahr), `literal_typ`, bei einem
// Beginn nach der Form von V4 `wert`, sonst `literal`; ein anderer Lauf mit `-` ist `filter`; jeder übrige Lauf der Menge trägt
// `-` oder `:`, die in keinem Namen stehen, und ist `wert`.
func flV4Orakel(t *testing.T, s string) (want flV, zahl bool) {
	t.Helper()
	switch {
	case flGUIDMuster.MatchString(s):
		return flU(model.URLWert), false
	case flLiteralAn.MatchString(s) || s == "-INF":
		switch {
		case flZahlMuster.MatchString(s):
			return flV{}, true
		case flTypMuster.MatchString(s):
			return flK(model.KompatLiteralTyp), false
		case flV4Muster.MatchString(s):
			return flU(model.URLWert), false
		}
		return flU(model.URLLiteral), false
	case strings.HasPrefix(s, "-"):
		return flK(model.KompatFilter), false
	}
	if !strings.ContainsAny(s, "-:") {
		t.Fatalf("%q: das Orakel ist für diesen Lauf nicht ausgelegt", s)
	}
	return flU(model.URLWert), false
}

// flV4Ersatz liefert die Ersatzzeichen an der Stelle p einer Form: an einer Ziffer die Nachbarn der Ziffern (`:`, `/`) und eine
// Ziffer jenseits von ASCII (U+0663), an einer Hex-Ziffer der Guid-Form `g`, `G`, `:`, `/`, `@`, an einem Trenner `_` und `.`, an
// der ersten Stelle zusätzlich `+`, `.` und `-`.
func flV4Ersatz(form string, p int) []string {
	var out []string
	switch {
	case form[p] == '-' || form[p] == ':':
		out = []string{"_", "."}
	case len(form) == 36:
		out = []string{"g", "G", ":", "/", "@"}
	default:
		out = []string{":", "/", flRune(0x663)}
	}
	if p == 0 {
		out = append(out, "+", ".", "-")
	}
	return out
}

// flV4Ersatzzeichen (SPEC-173 Nr. 5 *Literal-Lauf ohne Präfix* c und d, SPEC-164 Nr. 4 b): je Stelle der Form eine Ersetzung durch
// jedes Zeichen von flV4Ersatz, Urteil nach flV4Orakel. Zu den neun Formen kommt eine Guid mit zwei Buchstaben am Anfang: mit `-`
// an der ersten Stelle ist sie ein unäres Minus. Menge 828 = 3 Datum und Zeitpunkt × 31 + 3 Uhrzeit × 17 + 4 Guid × 171; eine
// Zahl (`12.30`) und ein unäres Minus je einmal. Prüfgrenze: eine Ersetzung je Lauf.
func flV4Ersatzzeichen(t *testing.T) {
	t.Helper()
	formen := append(flV4Formen(), flV4Form{"ab" + guidBasis[2:], 36})
	n, zahlen, minus := 0, 0, 0
	for _, f := range formen {
		for p := range f.praefix {
			for _, c := range flV4Ersatz(f.text[:f.praefix], p) {
				s := f.text[:p] + c + f.text[p+1:]
				want, zahl := flV4Orakel(t, s)
				n++
				if zahl {
					text := flZahl(strings.TrimRight(strings.TrimRight(s, "0"), "."))
					flGut(t, "Id eq "+s, flBin("eq", flEig("Id"), text))
					flGut(t, s+" eq 1", flBin("eq", text, flZahl("1")))
					zahlen++
					continue
				}
				if want == flK(model.KompatFilter) {
					minus++
				}
				flBeide(t, s, want)
			}
		}
	}
	if len(formen) != 10 || n != 828 || zahlen != 1 || minus != 1 {
		t.Errorf("%d Formen, %d Fälle, %d Zahlen, %d Minus; erwartet 10, 828, 1, 1", len(formen), n, zahlen, minus)
	}
}

// TestFlInfNanSchreibweise (Zeile 19, SPEC-164 Nr. 4 b, 4 c 7): `INF` und `NaN` sind genau in dieser Schreibweise `literal_typ`; jede
// andere ASCII-Schreibweise von `inf` und `nan` ist ein Name, und ein Name mit Anhang ebenso. Mit Vorzeichen: `-INF` genau so ist
// `literal_typ`, jede andere Schreibweise hinter `-` ein unäres Minus (`filter`), hinter `+` ist jede `literal`.
// Menge 21 = 16 Schreibweisen (2 genau, 14 Namen) + 5 Namen mit Anhang oder Vorsatz, dazu 32 = 16 Schreibweisen × 2 Vorzeichen,
// je links und rechts.
func TestFlInfNanSchreibweise(t *testing.T) {
	flInfNanMitVorzeichen(t)
	n, genau := 0, 0
	for _, w := range []string{"inf", "nan"} {
		for _, s := range flSchreibweisen(w) {
			if s == "INF" || s == "NaN" {
				flBeide(t, s, flK(model.KompatLiteralTyp))
				genau++
			} else {
				flGut(t, "Id eq "+s, flBin("eq", flEig("Id"), flEig(s)))
				flGut(t, s+" eq 1", flBin("eq", flEig(s), flZahl("1")))
			}
			n++
		}
	}
	for _, s := range []string{"INFx", "INF1", "xINF", "NaNN", "_NaN"} {
		flGut(t, "Id eq "+s, flBin("eq", flEig("Id"), flEig(s)))
		flGut(t, s+" eq 1", flBin("eq", flEig(s), flZahl("1")))
		n++
	}
	if n != 21 || genau != 2 {
		t.Errorf("%d Schreibweisen, %d genau; erwartet 21 und 2", n, genau)
	}
}

// flInfNanMitVorzeichen führt die 16 Schreibweisen von `inf` und `nan` hinter `-` und hinter `+`.
func flInfNanMitVorzeichen(t *testing.T) {
	t.Helper()
	n, genau := 0, 0
	for _, w := range []string{"inf", "nan"} {
		for _, s := range flSchreibweisen(w) {
			minus := flK(model.KompatFilter)
			if s == "INF" {
				minus = flK(model.KompatLiteralTyp)
				genau++
			}
			flBeide(t, "-"+s, minus)
			flBeide(t, "+"+s, flU(model.URLLiteral))
			n += 2
		}
	}
	if n != 32 || genau != 1 {
		t.Errorf("%d Läufe mit Vorzeichen, %d genau `-INF`; erwartet 32 und 1", n, genau)
	}
}

// TestFlSchreibweiseNichtASCII (Zeile 6, SPEC-164 Nr. 3): Schlüsselwörter gelten ohne Beachtung der ASCII-Schreibweise, und ein
// Zeichen jenseits von ASCII, das eine Kleinschreibung oder Faltung zu einem ASCII-Buchstaben hat (U+0130, U+0131, U+017F,
// U+212A), ist kein Buchstabe des Wortes: an jeder Stelle jedes der zwanzig Wörter ist der Lauf am Platz eines Operators `wert`
// und am Platz eines Operanden ein Name. Menge 464 = 58 Buchstaben × 4 Zeichen × 2 Plätze.
func TestFlSchreibweiseNichtASCII(t *testing.T) {
	woerter := []string{"eq", "ne", "gt", "ge", "lt", "le", "and", "or", "not", "true", "false", "null",
		"has", "in", "add", "sub", "mul", "div", "divby", "mod"}
	n, buchstaben := 0, 0
	for _, w := range woerter {
		buchstaben += len(w)
		for p := range len(w) {
			for _, r := range []int{0x130, 0x131, 0x17F, 0x212A} {
				s := w[:p] + flRune(r) + w[p+1:]
				flFehler(t, "Id "+s+" 1", flU(model.URLWert))
				flGut(t, s+" eq 1", flBin("eq", flEig(s), flZahl("1")))
				n += 2
			}
		}
	}
	if len(woerter) != 20 || buchstaben != 58 || n != 464 {
		t.Errorf("%d Wörter, %d Buchstaben, %d Fälle; erwartet 20, 58, 464", len(woerter), buchstaben, n)
	}
}
