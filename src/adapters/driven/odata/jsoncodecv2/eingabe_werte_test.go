package jsoncodecv2_test

import (
	"context"
	"errors"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/adapters/driven/odata/jsoncodecv2"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// eWertFall ist ein Element der Menge der Wertformen (E11): der JSON-Wert und der Text oder die Ursache.
type eWertFall struct {
	json, text string
	ursache    model.EingabeUrsache
}

func eGut(json, text string) eWertFall { return eWertFall{json: json, text: text} }

func eSchlecht(json string, u model.EingabeUrsache) eWertFall {
	return eWertFall{json: json, ursache: u}
}

// eWertTabelle ist das Orakel von E11 nach SPEC-172 Nr. 4: je Property von W gültige und ungültige Formen, beide Seiten der
// Grenzen; Escape-Folgen aus Bytewerten.
func eWertTabelle() map[string][]eWertFall {
	nul, u1, u2 := esc("0000"), esc("D83D"), esc("DE00")
	wert, typ := model.EingabeWert, model.EingabeTyp
	return map[string][]eWertFall{
		"S": {eGut(`""`, ""), eGut(`"abc"`, "abc"), eGut("\"\xc3\xa9\"", "\xc3\xa9"), eGut("\"e\xcc\x81\"", "e\xcc\x81"), eGut(`"`+nul+`"`, "\x00"),
			eGut(`"`+u1+u2+`"`, "\xf0\x9f\x98\x80"), eGut(`"&&NO_OVERWRITE&&"`, "&&NO_OVERWRITE&&"), eGut(eDt("0"), "/Date(0)/"),
			eSchlecht("5", typ), eSchlecht("true", typ), eSchlecht("{}", typ), eSchlecht("[]", typ)},
		"B": {eGut("true", "true"), eGut("false", "false"),
			eSchlecht(`"true"`, typ), eSchlecht(`""`, typ), eSchlecht("1", typ), eSchlecht("{}", typ), eSchlecht("[]", typ)},
		"I32": {eGut("0", "0"), eGut("-0", "0"), eGut("1.0", "1"), eGut("1e2", "100"), eGut("2147483647", "2147483647"), eGut("-2147483648", "-2147483648"),
			eSchlecht("2147483648", wert), eSchlecht("-2147483649", wert), eSchlecht("1.5", wert), eSchlecht("1e-1", wert),
			eSchlecht(`"5"`, typ), eSchlecht("true", typ), eSchlecht("1e999999999", wert), eSchlecht("{}", typ)},
		"I64": {eGut("0", "0"), eGut("-0", "0"), eGut("5", "5"), eGut("1e2", "100"), eGut("9223372036854775807", "9223372036854775807"),
			eGut("-9223372036854775808", "-9223372036854775808"), eGut(`"5"`, "5"), eGut(`"9223372036854775807"`, "9223372036854775807"),
			eGut(`"-9223372036854775808"`, "-9223372036854775808"),
			eSchlecht("9223372036854775808", wert), eSchlecht("-9223372036854775809", wert), eSchlecht(`"9223372036854775808"`, wert),
			eSchlecht("1.5", wert), eSchlecht(`"1.5"`, wert), eSchlecht(`"abc"`, wert), eSchlecht(`""`, wert), eSchlecht(`"5L"`, wert),
			eSchlecht("true", typ), eSchlecht("{}", typ), eSchlecht(`" 5"`, wert)},
		"Dec": {eGut("0", "0"), eGut("-0", "0"), eGut("1.0", "1"), eGut(`"1"`, "1"), eGut("1.50", "1.5"), eGut(`"1.50"`, "1.5"),
			eGut("-1.25", "-1.25"), eGut("1e2", "100"), eGut("0.001", "0.001"), eGut(`"123456789012345678901234567890.5"`, "123456789012345678901234567890.5"),
			eSchlecht(`"abc"`, wert), eSchlecht(`""`, wert), eSchlecht(`"1,5"`, wert), eSchlecht(`" 5"`, wert), eSchlecht(`"1.5M"`, wert),
			eSchlecht(`"NaN"`, wert), eSchlecht("true", typ), eSchlecht("[]", typ), eSchlecht(`"+1"`, wert), eSchlecht("1e999999999", model.EingabeZahlZuLang)},
		"G": {eGut(`"`+eGUID+`"`, eGUID), eGut(`"`+strings.ToUpper(eGUID)+`"`, eGUID),
			eSchlecht(`"{`+eGUID+`}"`, wert), eSchlecht(`"guid'`+eGUID+`'"`, wert), eSchlecht(`"0f8fad5bd9cb469fa16570867728950e"`, wert),
			eSchlecht(`"`+eGUID[1:]+`"`, wert), eSchlecht(`"`+eGUID+`0"`, wert), eSchlecht(`"`+eGUID[:35]+`g"`, wert), eSchlecht("5", typ)},
		"T": {eGut(eDt("0"), "1970-01-01T00:00:00Z"), eGut(`"/Date(0)/"`, "1970-01-01T00:00:00Z"),
			eGut(`"`+esc("002F")+"Date(0)"+esc("002f")+`"`, "1970-01-01T00:00:00Z"), eGut(eDt("1577836800500"), "2020-01-01T00:00:00.5Z"),
			eGut(eDt("1577836800120"), "2020-01-01T00:00:00.12Z"), eGut(eDt("-1"), "1969-12-31T23:59:59.999Z"),
			eGut(eDt("-62135596800000"), "0001-01-01T00:00:00Z"), eGut(eDt("253402300799999"), "9999-12-31T23:59:59.999Z"),
			eSchlecht(eDt("-62135596800001"), wert), eSchlecht(eDt("253402300800000"), wert), eSchlecht(eDt("0+0060"), wert),
			eSchlecht(eDt("0-0100"), wert), eSchlecht(eDt("0 "), wert), eSchlecht(eDt("-0"), wert), eSchlecht(eDt("+5"), wert), eSchlecht(eDt("05"), wert),
			eSchlecht(`"2020-01-01T00:00:00Z"`, wert), eSchlecht(`"datetime'2020-01-01T00:00:00'"`, wert), eSchlecht(`""`, wert),
			eSchlecht("0", typ), eSchlecht("true", typ)},
	}
}

// eWArt ist die Art der Property name des Typs W.
func eWArt(name string) model.WertArt {
	return map[string]model.WertArt{"S": model.ArtString, "B": model.ArtBoolean, "I32": model.ArtInt32, "I64": model.ArtInt64,
		"Dec": model.ArtDecimal, "G": model.ArtGUID, "T": model.ArtDateTimeOffset}[name]
}

// eWertPruefen liest den Wert f der Property name des Typs W bei der Art und Hülle und prüft Ergebnis oder Fehler.
func eWertPruefen(t *testing.T, name string, f eWertFall, art model.EingabeArt, h eHuelle) {
	t.Helper()
	got, err := eA("Ws", art, h.body(eObj("Id", "1", name, f.json))).los()
	was := name + " " + f.json + " " + string(art) + " " + h.name
	if f.ursache != "" {
		eFehler(t, was, got, err, f.ursache, h.ort("/"+name))
		return
	}
	eOK(t, was, got, err, model.EntityEingabe{Typ: "Ns.W", Schluessel: "1", Properties: []model.PropertyWert{pw("Id", model.ArtInt32, "1"), pw(name, eWArt(name), f.text)}})
}

// TestEingabeWerte hält E11: Art und kanonischer Text, jeder andere Wert `typ`, `wert` oder `zahl_zu_lang`. Menge 103 Formen
// (45 gültig, 58 ungültig) × 3 Arten × 2 Hüllen.
func TestEingabeWerte(t *testing.T) {
	gueltig, ungueltig := 0, 0
	for name, faelle := range eWertTabelle() {
		for _, f := range faelle {
			if f.ursache == "" {
				gueltig++
			} else {
				ungueltig++
			}
			for _, art := range eArten() {
				for _, h := range eHuellen() {
					eWertPruefen(t, name, f, art, h)
				}
			}
		}
	}
	if gueltig != 45 || ungueltig != 58 {
		t.Errorf("gültig %d, ungültig %d, erwartet 45 und 58", gueltig, ungueltig)
	}
}

// TestEingabeWerteWieAntwort hält E11 für „Werte allein nach SPEC-172 Nr. 4, keine zweite Stelle“: jede Form der Tabelle liest
// der Leser der Client-Bodies wie der Leser der Antworten (gleiche Properties oder gleichnamige Ursache am selben Ort).
func TestEingabeWerteWieAntwort(t *testing.T) {
	antwort := jsoncodecv2.New()
	n := 0
	for name, faelle := range eWertTabelle() {
		for _, f := range faelle {
			body := eObj("Id", "1", name, f.json)
			e, err := antwort.ParseEntity(context.Background(), strings.NewReader(`{"d":`+body+`}`), eModell(), "Ws", eGrenze)
			got, gerr := eA("Ws", model.EingabePatch, body).los()
			var df *model.DatenFehler
			var ef *model.EingabeFehler
			switch {
			case err == nil:
				if gerr != nil || !reflect.DeepEqual(got.Properties, e.Properties) {
					t.Errorf("%s %s: Eingabe %+v %v, Antwort %+v", name, f.json, got, gerr, e.Properties)
				}
			case !errors.As(err, &df) || !errors.As(gerr, &ef) || string(df.Ursache) != string(ef.Ursache) || df.Ort != "/d"+ef.Ort:
				t.Errorf("%s %s: Eingabe %v, Antwort %v", name, f.json, gerr, err)
			}
			n++
		}
	}
	if n != 103 {
		t.Errorf("Menge %d, erwartet 103", n)
	}
}

// TestEingabeMarker hält E11: `[REDACTED]` ist ein gewöhnlicher Text, `redigiert` kommt nie vor, für jeden der sieben Typen in vier
// Schreibweisen. Menge 7 × 4 × 3 Arten × 2 Hüllen = 168.
func TestEingabeMarker(t *testing.T) {
	schreibweisen := []string{`"[REDACTED]"`, `"[redacted]"`, `"[REDACTED] "`, `"` + esc("005B") + `REDACTED]"`}
	texte := []string{"[REDACTED]", "[redacted]", "[REDACTED] ", "[REDACTED]"}
	ursachen := map[string]model.EingabeUrsache{"S": "", "B": model.EingabeTyp, "I32": model.EingabeTyp, "I64": model.EingabeWert,
		"Dec": model.EingabeWert, "G": model.EingabeWert, "T": model.EingabeWert}
	n := 0
	for _, name := range eWNamen() {
		for i, s := range schreibweisen {
			for _, art := range eArten() {
				for _, h := range eHuellen() {
					eWertPruefen(t, name, eWertFall{json: s, text: texte[i], ursache: ursachen[name]}, art, h)
					n++
				}
			}
		}
	}
	if n != 168 {
		t.Errorf("Menge %d, erwartet 168", n)
	}
	// am Schlüssel ist der Marker ein gewöhnlicher Schlüsselwert, nie `schluessel`
	for _, art := range eArten() {
		got, err := eA("Sts", art, `{"Id":"[REDACTED]"}`).los()
		if art == model.EingabePatch {
			eOK(t, "Marker am Schlüssel", got, err, model.EntityEingabe{Typ: "Ns.St", Schluessel: "'[REDACTED]'", Properties: []model.PropertyWert{pw("Id", model.ArtString, "[REDACTED]")}})
		} else {
			eFehler(t, "Marker am Schlüssel "+string(art), got, err, model.EingabeFehlend, "/ap")
		}
	}
}

// eZaehler ist ein src, der nur die Bytes zählt, die er liefert.
type eZaehler struct {
	r *strings.Reader
	n int64
}

func (z *eZaehler) Read(p []byte) (int, error) {
	n, err := z.r.Read(p)
	z.n += int64(n)
	return n, err
}

// eMessen führt den Aufruf aus und liefert seine Gesamtzuteilung (`TotalAlloc`, Differenz vor und nach dem Aufruf).
func eMessen(a eAufruf) (int64, model.EntityEingabe, error) {
	var vor, nach runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&vor)
	got, err := a.los()
	runtime.ReadMemStats(&nach)
	return int64(nach.TotalAlloc - vor.TotalAlloc), got, err
}

// TestEingabeDezimalLaenge hält E5 und E6 (iii): 1024 Zeichen kanonisch sind erlaubt, 1025 `zahl_zu_lang`; ein Exponent wird
// nicht ausgeschrieben (Zuteilung höchstens 256 · n + 1 MiB), auch für Int32 und Int64. Menge 6 × 3 + 3 × 3.
func TestEingabeDezimalLaenge(t *testing.T) {
	n := 0
	for _, l := range []int{1024, 1025} {
		text := "1" + strings.Repeat("0", l-1)
		for _, json := range []string{text, `"` + text + `"`, "1e" + eP(l-1)} {
			f := eGut(json, text)
			if l == 1025 {
				f = eSchlecht(json, model.EingabeZahlZuLang)
			}
			for _, art := range eArten() {
				eWertPruefen(t, "Dec", f, art, eHuellen()[n%2])
				n++
			}
		}
	}
	for _, f := range []struct {
		typ     string
		ursache model.EingabeUrsache
	}{{"Dec", model.EingabeZahlZuLang}, {"I32", model.EingabeWert}, {"I64", model.EingabeWert}} {
		for _, art := range eArten() {
			z := &eZaehler{r: strings.NewReader(eObj("Id", "1", f.typ, "1e9999999"))}
			a := eA("Ws", art, "")
			a.src = z
			zugeteilt, got, err := eMessen(a)
			eFehler(t, f.typ+" 1e9999999 "+string(art), got, err, f.ursache, "/"+f.typ)
			if grenze := 256*z.n + 1<<20; zugeteilt > grenze {
				t.Fatalf("%s %s: %d Bytes zugeteilt, höchstens %d erlaubt (n = %d)", f.typ, art, zugeteilt, grenze, z.n)
			}
			n++
		}
	}
	if n != 27 {
		t.Errorf("Menge %d, erwartet 27", n)
	}
}
