package urlparserv2_test

import (
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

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

// flAufrufAlphabet führt jeden Wortlauf bis zur Länge 4 über einem Alphabet unmittelbar vor `(` (SPEC-164 Nr. 4 c 1): er beginnt mit
// einem Buchstaben, `_`, `$` oder `@` (Strukturmenge des Anfangs, Nr. 4 c), jedes weitere Zeichen ist eines des Anfangs oder
// Ziffer, Ziffer jenseits von ASCII, `.`, `/`, `-`, `#` oder `:`; jeder ist ein Aufruf, `filter`. Ausgenommen sind die
// Schreibweisen von `not`, die das Alphabet bildet (`not`, `noT`). Die Buchstaben `a`, `n`, `o`, `t`, `T` und U+00E4.
// Menge 39319 = 9 Anfänge × (1 + 16 + 256 + 4096) minus 2, je links und rechts. Prüfgrenze: Länge 4 und dieses Alphabet.
func flAufrufAlphabet(t *testing.T) {
	t.Helper()
	anfang := []string{"a", "n", "o", "t", "T", flRune(0xE4), "_", "$", "@"}
	weiter := append(slices.Clone(anfang), "1", flRune(0x663), ".", "/", "-", "#", ":")
	n, nicht := 0, 0
	laeufe := slices.Clone(anfang)
	for laenge := 1; laenge <= 4; laenge++ {
		for _, s := range laeufe {
			if s == "not" || s == "noT" {
				nicht++
				continue
			}
			flBeide(t, s+"(1)", flK(model.KompatFilter))
			n++
		}
		if t.Failed() {
			return
		}
		if laenge == 4 {
			break
		}
		laenger := make([]string, 0, len(laeufe)*len(weiter))
		for _, s := range laeufe {
			for _, c := range weiter {
				laenger = append(laenger, s+c)
			}
		}
		laeufe = laenger
	}
	if len(anfang) != 9 || len(weiter) != 16 || n != 39319 || nicht != 2 {
		t.Errorf("%d Anfänge, %d Zeichen, %d Läufe, %d ausgenommen; erwartet 9, 16, 39319, 2", len(anfang), len(weiter), n, nicht)
	}
}

// flAufrufWortarten (SPEC-164 Nr. 4 c 1, 4 d): am Platz eines Operanden ist jedes Wort der Lesefolge unmittelbar vor `(` ein
// Aufruf, in jeder ASCII-Schreibweise: `null`, `true`, `false`, `INF`, `NaN` und die Operatorwörter außer `not`, dazu Läufe, die
// mit `_` oder einem Buchstaben jenseits von ASCII beginnen. `not(` ist in keiner ASCII-Schreibweise ein Aufruf. `-INF` und die
// Guid-Form sind Literal-Läufe (Nr. 4 b) und stehen nicht in der Menge. Die Läufe über einem Alphabet: flAufrufAlphabet.
// Menge 414 = (200 Schreibweisen von 21 Wörtern + 7 Anfänge) × 2 Plätze, dazu 16 = 8 Schreibweisen von `not` × 2 Plätze.
func flAufrufWortarten(t *testing.T) {
	t.Helper()
	flAufrufAlphabet(t)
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
// entscheidet bei einem ISO-Kandidaten die Zeitform (`literal` bei einem `x` hinter `T`), für die übrigen Formen gilt `wert`.
// Dazu die Guid-Form in der Länge: jede Löschung (35 Zeichen), jedes Einfügen (37 Zeichen),
// 38 bis 40 Zeichen und jede Kürzung auf 30 bis 34 Zeichen sind keine Guid-Form.
// Menge 350 = 186 Stellen + 72 Löschungen + 74 Einfügungen + 6 Verlängerungen + 12 Kürzungen. Jedes Zeichen eines Alphabets an
// jeder Stelle der Form: flV4Ersatzzeichen.
func TestFlV4FormPositionen(t *testing.T) {
	flV4Ersatzzeichen(t)
	n := 0
	stellen := 0
	for _, f := range flV4Formen() {
		stellen += len(f.text)
		for p := range len(f.text) {
			s := f.text[:p] + "x" + f.text[p+1:]
			want := flU(model.URLWert)
			switch {
			case p < f.praefix:
				want = flV4Urteil(s)
			case flISOAnfang.MatchString(s):
				want = flU(model.URLLiteral)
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
	flISOAnfang  = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T`)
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

// flV4Alphabet sind die Ersatzzeichen jeder Stelle der Form, an Ziffer, Hex-Ziffer und Trenner dieselben: die 128 Zeichen von
// flAufrufZeichen (U+0001 bis U+007F ohne die fünf Zeichen, die einen Lauf beenden, und sechs Zeichen jenseits von ASCII) und acht
// Doppelgänger jenseits von ASCII: U+00E4 und U+FF21 (Buchstaben), U+0663 und U+FF10 (Ziffern), U+2010, U+2212 und U+FF0D
// (Striche), U+FF1A (Doppelpunkt). Menge 136 = 122 ASCII + 14.
func flV4Alphabet() []string {
	zeichen := flAufrufZeichen()
	for _, r := range []int{0xE4, 0x663, 0x2010, 0x2212, 0xFF0D, 0xFF10, 0xFF1A, 0xFF21} {
		zeichen = append(zeichen, flRune(r))
	}
	return zeichen
}

// flV4Ersatzzeichen (SPEC-173 Nr. 5 *Literal-Lauf ohne Präfix* c und d, SPEC-164 Nr. 4 b): je Stelle der Form eine Ersetzung durch
// jedes Zeichen von flV4Alphabet, Urteil nach flV4Orakel. Zu den neun Formen kommt eine Guid mit zwei Buchstaben am Anfang: mit
// `-` an der ersten Stelle ist sie ein unäres Minus. Menge 25704 = 189 Stellen (3 Datum und Zeitpunkt × 10, 3 Uhrzeit × 5, 4 Guid
// × 36) × 136 Zeichen; darin 11 Zahlen (`12.30`, `12030` bis `12930`), 2 mit Exponent (`12e30`, `12E30`) und ein unäres Minus.
// Prüfgrenze: eine Ersetzung je Lauf und dieses Alphabet; U+0000 (`kodierung`, SPEC-164 Nr. 1) und die Zeichen, die den Lauf
// beenden (Nr. 2), gehören nicht dazu.
func flV4Ersatzzeichen(t *testing.T) {
	t.Helper()
	alphabet := flV4Alphabet()
	ascii := 0
	for _, c := range alphabet {
		if len(c) == 1 {
			ascii++
		}
	}
	if len(alphabet) != 136 || ascii != 122 {
		t.Fatalf("%d Zeichen, davon %d ASCII; erwartet 136 und 122", len(alphabet), ascii)
	}
	formen := append(flV4Formen(), flV4Form{"ab" + guidBasis[2:], 36})
	n, zahlen, exponenten, minus := 0, 0, 0, 0
	for _, f := range formen {
		for p := range f.praefix {
			for _, c := range alphabet {
				s := f.text[:p] + c + f.text[p+1:]
				n++
				if flISOAnfang.MatchString(s) {
					if z, err := time.Parse(time.RFC3339, s); err == nil && z.Year() >= 1 && z.UTC().Year() >= 1 && z.UTC().Year() <= 9999 {
						l := flLit(model.LiteralZeitpunkt, z.UTC().Format(time.RFC3339))
						flGut(t, "Id eq "+s, flBin("eq", flEig("Id"), l))
						flGut(t, s+" eq 1", flBin("eq", l, flZahl("1")))
					} else {
						flBeide(t, s, flU(model.URLLiteral))
					}
					continue
				}
				want, zahl := flV4Orakel(t, s)
				if zahl {
					kanonisch := s
					if strings.Contains(s, ".") {
						kanonisch = strings.TrimRight(strings.TrimRight(s, "0"), ".")
					}
					flGut(t, "Id eq "+s, flBin("eq", flEig("Id"), flZahl(kanonisch)))
					flGut(t, s+" eq 1", flBin("eq", flZahl(kanonisch), flZahl("1")))
					zahlen++
					continue
				}
				switch want {
				case flK(model.KompatFilter):
					minus++
				case flK(model.KompatLiteralTyp):
					exponenten++
				}
				flBeide(t, s, want)
			}
			if t.Failed() {
				return
			}
		}
	}
	if len(formen) != 10 || n != 25704 || zahlen != 11 || exponenten != 2 || minus != 1 {
		t.Errorf("%d Formen, %d Fälle, %d Zahlen, %d mit Exponent, %d Minus; erwartet 10, 25704, 11, 2, 1",
			len(formen), n, zahlen, exponenten, minus)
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
