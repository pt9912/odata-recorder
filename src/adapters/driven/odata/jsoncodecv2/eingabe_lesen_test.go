package jsoncodecv2_test

import (
	"errors"
	"io"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

func errEOF() error { return io.EOF }

// eMitteLeer ist das Ergebnis von `{}` bei PATCH und der Fehler `fehlend` bei POST und PUT am Typ Mitte (Schlüssel Id).
func eMitteLeer(t *testing.T, was string, art model.EingabeArt, got model.EntityEingabe, err error, ort string) {
	t.Helper()
	if art == model.EingabePatch {
		eOK(t, was, got, err, model.EntityEingabe{Typ: "Ns.Mitte"})
		return
	}
	eFehler(t, was, got, err, model.EingabeFehlend, ort)
}

// TestEingabeLeerBody hält E5: fehlender und leerer Body sind `syntax`, Ort leer. Menge 18 = 6 Bodys × 3 Arten.
func TestEingabeLeerBody(t *testing.T) {
	n := 0
	for _, b := range []string{"", " ", "\t", "\n", "\r", strings.Repeat(" ", 4096)} {
		for _, art := range eArten() {
			got, err := eA("Mitten", art, b).los()
			eFehler(t, "Body "+eQuote(b[:min(len(b), 3)]), got, err, model.EingabeSyntax, "")
			n++
		}
	}
	if n != 18 {
		t.Errorf("Menge %d, erwartet 18", n)
	}
}

// eReferenzBody ist der Referenz-Body von 66 Bytes für E16: Hülle, ein Escape, Zeichen mit 2 und 4 Bytes, ein Wahrheitswert,
// eine Dezimalzahl, `null`.
func eReferenzBody() []byte {
	return []byte(`{"d":{"Id":123,"S":"a` + esc("00e9") + "\xc3\xa9\xf0\x9f\x98\x80" + `","B":true,"Dec":-1.50,"T":null}}`)
}

func eReferenzErgebnis() model.EntityEingabe {
	return model.EntityEingabe{Typ: "Ns.W", Schluessel: "123", Properties: []model.PropertyWert{
		pw("Id", model.ArtInt32, "123"), pw("S", model.ArtString, "a\xc3\xa9\xc3\xa9\xf0\x9f\x98\x80"), pw("B", model.ArtBoolean, "true"),
		pw("Dec", model.ArtDecimal, "-1.5"), pw("T", model.ArtNull, ""),
	}}
}

// TestEingabeZerlegung hält E16: das Ergebnis hängt nicht von der Zerlegung des Stroms ab, und `src` bekommt allein `Read`.
// Menge 3 × (2 + 65 Zweiteilungen) = 201, dazu leere Reads zwischen den Bytes × 3.
func TestEingabeZerlegung(t *testing.T) {
	body := eReferenzBody()
	if len(body) != 66 {
		t.Fatalf("Referenz-Body hat %d Bytes, erwartet 66", len(body))
	}
	zerlegungen := [][]int{nil, slices.Repeat([]int{1}, len(body))}
	for i := 1; i < len(body); i++ {
		zerlegungen = append(zerlegungen, []int{i})
	}
	n := 0
	for _, art := range eArten() {
		for z, laengen := range zerlegungen {
			s := eStromGeteilt(body, laengen...)
			a := eA("Ws", art, "")
			a.src = s
			got, err := a.los()
			eOK(t, "Zerlegung "+eP(z), got, err, eReferenzErgebnis())
			s.verboten(t, "Zerlegung "+eP(z))
			n++
		}
		var schritte []eSchritt
		for i := range body {
			schritte = append(schritte, eSchritt{}, eSchritt{daten: body[i : i+1]})
		}
		a := eA("Ws", art, "")
		a.src = eNeuerStrom(schritte...)
		got, err := a.los()
		eOK(t, "leere Reads", got, err, eReferenzErgebnis())
	}
	if n != 201 {
		t.Errorf("Menge %d, erwartet 201", n)
	}
}

// TestEingabeSrcFehler hält Raster `src` × unbekannt: ein Fehler von `src` bleibt unverändert (`==`), gleich wann er kommt, auch
// ein DatenFehler; der Verstoß des Lesens in den Bytes desselben Reads geht ihm vor. Menge 18 + 3.
func TestEingabeSrcFehler(t *testing.T) {
	quelle := errors.New("src kaputt")
	vonSrc := &model.DatenFehler{Ursache: model.DatenSyntax}
	faelle := []struct {
		name     string
		schritte []eSchritt
		fehler   error
	}{
		{"vor dem ersten Byte", []eSchritt{{err: quelle}}, quelle},
		{"zwischen zwei Reads", []eSchritt{{daten: []byte(`{"Id"`)}, {err: quelle}}, quelle},
		{"mit Bytes im selben Read", []eSchritt{{daten: []byte(`{"Id":1`), err: quelle}}, quelle},
		{"nach dem vollständigen Dokument", []eSchritt{{daten: []byte(`{"Id":1}`)}, {err: quelle}}, quelle},
		{"ErrUnexpectedEOF", []eSchritt{{daten: []byte(`{"Id":1`)}, {err: io.ErrUnexpectedEOF}}, io.ErrUnexpectedEOF},
		{"DatenFehler von src", []eSchritt{{daten: []byte(`{"Id":1`)}, {err: vonSrc}}, vonSrc},
	}
	n := 0
	for _, f := range faelle {
		for _, art := range eArten() {
			s := eNeuerStrom(f.schritte...)
			a := eA("Mitten", art, "")
			a.src = s
			got, err := a.los()
			if err != f.fehler || got.Properties != nil {
				t.Errorf("%s %s: Fehler %v Ergebnis %+v, erwartet den Fehler von src unverändert", f.name, art, err, got)
			}
			s.verboten(t, f.name)
			n++
		}
	}
	if n != 18 {
		t.Errorf("Menge %d, erwartet 18", n)
	}
	for _, art := range eArten() {
		a := eA("Mitten", art, "")
		a.src = eNeuerStrom(eSchritt{daten: []byte(`{x`), err: quelle})
		got, err := a.los()
		eFehler(t, "Verstoß und Fehler im selben Read", got, err, model.EingabeSyntax, "")
	}
}

// eRumpf ist ein Body der Länge n (n >= 2): `{`, Leerraum, `}`.
func eRumpf(n int) string { return "{" + strings.Repeat(" ", n-2) + "}" }

// TestEingabeGroesse hält E5 und E6 (i): höchstens `grenze` Bytes, das Byte `grenze + 1` ist `zu_gross`, kein Read fordert mehr an,
// als `grenze + 1` abzüglich der gelieferten Bytes zulassen, nach dem Verstoß kein Read. Menge (7 Grenzen × 3 Längen + MaxInt64) × 3.
func TestEingabeGroesse(t *testing.T) {
	n := 0
	for _, art := range eArten() {
		for _, g := range []int64{1, 2, 3, 100, 32767, 32768, 32769, math.MaxInt64} {
			laengen := []int64{g - 1, g, g + 1}
			if g == math.MaxInt64 {
				laengen = []int64{3}
			}
			for _, l := range laengen {
				var body string
				switch {
				case l <= 0:
				case l == 1:
					body = "5"
				default:
					body = eRumpf(int(l))
				}
				ueber := l > g
				if ueber {
					body = strings.Repeat(" ", int(l)) + "}}}garbage" // der Müll hinter dem Byte grenze + 1 wird nie gesehen
				}
				s := eStromText(body)
				a := eA("Mitten", art, "")
				a.src, a.grenze = s, g
				got, err := a.los()
				was := "grenze " + eP(int(min(g, 99999999))) + " Länge " + eP(int(l)) + " " + string(art)
				switch {
				case ueber:
					eFehler(t, was, got, err, model.EingabeZuGross, "")
				case l <= 0:
					eFehler(t, was, got, err, model.EingabeSyntax, "")
				case l == 1:
					eFehler(t, was, got, err, model.EingabeStruktur, "")
				default:
					eMitteLeer(t, was, art, got, err, "/Id")
				}
				var geliefert int64
				for i, x := range s.geliefert {
					if a := int64(s.angefordert[i]); a < 1 || (g != math.MaxInt64 && a > g+1-geliefert) {
						t.Errorf("%s: Read %d fordert %d Bytes an, nach %d gelieferten Bytes", was, i, a, geliefert)
					}
					geliefert += int64(x)
				}
				if g != math.MaxInt64 && (geliefert > g+1 || (ueber && geliefert != g+1)) {
					t.Errorf("%s: geliefert %d, höchstens %d erlaubt und bei zu_gross genau so viele", was, geliefert, g+1)
				}
				if ueber && s.nachEnde != 0 {
					t.Errorf("%s: Read nach dem Verstoß", was)
				}
				n++
			}
		}
	}
	if n != 66 {
		t.Errorf("Menge %d, erwartet 66", n)
	}
}

// eTiefeBody ist ein Body der Tiefe d (d >= 2): ein fremdes Mitglied von `__metadata` (ohne Wirkung) verschachtelt Arrays oder
// Objekte; mit Hülle zählt sie als eine Ebene.
func eTiefeBody(d int, objekte bool, h eHuelle) string {
	if h.praefix != "" {
		d--
	}
	innen := strings.Repeat("[", d-2) + strings.Repeat("]", d-2)
	if objekte {
		innen = strings.Repeat(`{"a":`, d-2) + "0" + strings.Repeat("}", d-2)
	}
	if d == 2 {
		innen = "0"
	}
	return h.body(`{"__metadata":{"x":` + innen + `},"Id":1}`)
}

// TestEingabeTiefe hält E5: 512 Ebenen sind erlaubt, die 513. offene Klammer ist `tiefe`; die Hülle zählt mit. Menge 6 × 2 × 2 × 3.
func TestEingabeTiefe(t *testing.T) {
	n := 0
	for _, d := range []int{3, 511, 512, 513, 514, 1000} {
		for _, objekte := range []bool{false, true} {
			for _, h := range eHuellen() {
				for _, art := range eArten() {
					got, err := eA("Mitten", art, eTiefeBody(d, objekte, h)).los()
					was := "Tiefe " + eP(d) + " " + h.name + " " + string(art)
					if d <= 512 {
						eOK(t, was, got, err, model.EntityEingabe{Typ: "Ns.Mitte", Schluessel: "1", Properties: []model.PropertyWert{pw("Id", model.ArtInt32, "1")}})
					} else {
						eFehler(t, was, got, err, model.EingabeTiefe, "")
					}
					n++
				}
			}
		}
	}
	if n != 72 {
		t.Errorf("Menge %d, erwartet 72", n)
	}
}

// TestEingabeDoppelterName hält E5: `doppelter_name` in jedem Objekt des Dokuments (Wurzel, Hülle, Entity in der Hülle,
// `__metadata`, `__deferred`, Wert einer Navigation, Wert einer Property nicht unterstützten Typs, tiefer in `__metadata`) in vier
// Formen (gleicher Wert, anderer Wert, Escape, mit Mitglied dazwischen). Menge (9 Stellen × 4 Formen + 2 Formen der Hülle) × 3 = 114.
func TestEingabeDoppelterName(t *testing.T) {
	formen := []string{`"N":1,"N":1`, `"N":1,"N":2`, `"N":1,"` + esc("004E") + `":1`, `"N":1,"M":2,"N":3`}
	stellen := []string{
		"{%s}", `{"d":{%s}}`, `{"Id":1,"__metadata":{%s}}`, `{"d":{"Id":1,"__metadata":{%s}}}`, `{"Id":1,"Einzel":{"__deferred":{%s}}}`,
		`{"Id":1,"Einzel":{%s}}`, `{"Id":1,"Liste":[{%s}]}`, `{"Id":1,"Dbl":{%s}}`, `{"Id":1,"__metadata":{"x":{%s}}}`,
	}
	n := 0
	for s, stelle := range stellen {
		for f, form := range formen {
			for _, art := range eArten() {
				got, err := eA("Ms", art, strings.Replace(stelle, "%s", form, 1)).los()
				eFehler(t, "Stelle "+eP(s)+" Form "+eP(f), got, err, model.EingabeDoppelterName, "")
				n++
			}
		}
	}
	for _, b := range []string{`{"d":{"Id":1},"d":{"Id":1}}`, `{"d":{"Id":1},"` + esc("0064") + `":{"Id":2}}`} {
		for _, art := range eArten() {
			got, err := eA("Ms", art, b).los()
			eFehler(t, "Hülle doppelt", got, err, model.EingabeDoppelterName, "")
			n++
		}
	}
	if n != 114 {
		t.Errorf("Menge %d, erwartet 114", n)
	}
}

// eLesenAusloeser sind die Auslöser der fünf Ursachen des Lesens: ein Body und die Grenze; hinter `vor` steht der Rest, der einen
// Verstoß des Lesens trägt, wenn ein Verstoß des Deutens davor steht (E15, Paar Lesen und Deuten).
type eLesenAusloeser struct {
	ursache model.EingabeUrsache
	body    func(vor string) (string, int64)
}

func eLesenAusloeserListe() []eLesenAusloeser {
	return []eLesenAusloeser{
		{model.EingabeSyntax, func(v string) (string, int64) { return `{` + v + `,"n1":x}`, eGrenze }},
		{model.EingabeKodierung, func(v string) (string, int64) { return `{` + v + `,"n1":"` + "\xff" + `"}`, eGrenze }},
		{model.EingabeTiefe, func(v string) (string, int64) {
			return `{` + v + `,"n1":` + strings.Repeat("[", 513) + strings.Repeat("]", 513) + `}`, eGrenze
		}},
		{model.EingabeZuGross, func(v string) (string, int64) {
			k := `{` + v + `,"n1":1}`
			return k + strings.Repeat(" ", 10), int64(len(k)) + 5
		}},
		{model.EingabeDoppelterName, func(v string) (string, int64) { return `{` + v + `,"n1":1,"n1":2}`, eGrenze }},
	}
}

// TestEingabeLesenUrsachen hält E5: jede Ursache des Lesens kommt als gleichnamige Ursache der Klasse `ungueltig` mit leerem Ort
// an, auch mit Hülle, `zahl_zu_lang` mit dem Ort des Wertes. Menge (5 + 1) × 2 Hüllen × 3 Arten = 36.
func TestEingabeLesenUrsachen(t *testing.T) {
	n := 0
	for _, h := range eHuellen() {
		for _, art := range eArten() {
			for _, l := range eLesenAusloeserListe() {
				body, g := l.body(`"Id":1`)
				a := eA("Ws", art, h.body(body))
				a.grenze = g + int64(len(h.body(""))) // die Hülle verlängert den Body um so viele Bytes
				got, err := a.los()
				eFehler(t, string(l.ursache)+" "+h.name, got, err, l.ursache, "")
				n++
			}
			got, err := eA("Ws", art, h.body(`{"Id":1,"Dec":1e1024}`)).los()
			eFehler(t, "zahl_zu_lang", got, err, model.EingabeZahlZuLang, h.ort("/Dec"))
			n++
		}
	}
	if n != 36 {
		t.Errorf("Menge %d, erwartet 36", n)
	}
}
