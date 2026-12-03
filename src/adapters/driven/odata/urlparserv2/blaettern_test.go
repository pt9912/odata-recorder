package urlparserv2_test

import (
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/adapters/driven/odata/urlparserv2"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// Die Zeilen B1 bis B7, B13 und B14 des Plans (SPEC-177 Nr. 1): der Leser von `$skiptoken`, `paging` und `customPageSize` mit der
// Einhängestelle WithBlaettern. Jede Menge wird gezählt; das Orakel steht in dieser Datei und ruft den Leser nicht.

func mitBlaettern() *urlparserv2.Parser { return urlparserv2.New(urlparserv2.WithBlaettern()) }

func mitBlaetternPlus() *urlparserv2.Parser {
	return urlparserv2.New(urlparserv2.WithBlaettern(), urlparserv2.WithPlusLeerzeichen(true))
}

// blOk ist das Ergebnis `/S` ohne Optionen mit dem Blättern b.
func blOk(b model.Blaettern) erw {
	return erw{url: &model.ODataURL{Ressource: mengeR("S"), Blaettern: b}}
}

// tokenAlphabet ist das Alphabet des Tokens: base64url ohne Auffüllung (SPEC-177 Nr. 1 a), 64 Zeichen.
const tokenAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"

// erwToken ist das Orakel für `$skiptoken=<tok>` (tok dekodiert, höchstens 8000 Zeichen): ein Zeichen U+0000 ist `kodierung`, jedes
// andere Zeichen außerhalb des Alphabets `wert`, sonst gilt das Token.
func erwToken(tok string) erw {
	if strings.ContainsRune(tok, 0) {
		return ung(model.URLKodierung, "query/1")
	}
	for _, r := range tok {
		if !strings.ContainsRune(tokenAlphabet, r) {
			return ung(model.URLWert, "query/1")
		}
	}
	return blOk(model.Blaettern{Token: tok})
}

// tokenStellen setzt das Zeichen z an die vier Stellen: allein, vorn, in der Mitte, hinten.
func tokenStellen(z string) []string { return []string{z, z + "ab", "a" + z + "b", "ab" + z} }

// TestBlaetternTokenAlphabet (B1): jedes der 128 ASCII-Zeichen an vier Stellen, kodiert (`%XX`), und jedes druckbare, das roh in der
// Query stehen kann, roh unter beiden Lesarten von `+`; dazu Zeichen jenseits von ASCII. Menge 128 x 4 + 93 x 4 x 2 + 9 x 4.
func TestBlaetternTokenAlphabet(t *testing.T) {
	if len(tokenAlphabet) != 64 {
		t.Fatalf("Alphabet hat %d Zeichen", len(tokenAlphabet))
	}
	n, gueltig := 0, 0
	for c := range 128 {
		for _, tok := range tokenStellen(string(rune(c))) {
			e := erwToken(tok)
			if e.url != nil {
				gueltig++
			}
			pruefe(t, mitBlaettern(), "/S", "$skiptoken="+pct(tok), e)
			n++
		}
	}
	roh := 0
	for c := 0x20; c < 0x7f; c++ {
		if c == '&' || c == '%' {
			continue
		}
		for _, tok := range tokenStellen(string(rune(c))) {
			for _, p := range []*urlparserv2.Parser{mitBlaettern(), mitBlaetternPlus()} {
				pruefe(t, p, "/S", "$skiptoken="+tok, erwToken(tok))
				roh++
			}
		}
	}
	fremd := 0
	for _, cp := range []int{0xA0, 0x2007, 0x3000, 0xFF21, 0x3B1, 0xE9, 0x10000, 0x200B, 0xFEFF} {
		for _, tok := range tokenStellen(zeichen(cp)) {
			pruefe(t, mitBlaettern(), "/S", "$skiptoken="+pct(tok), ung(model.URLWert, "query/1"))
			fremd++
		}
	}
	// Gültig sind die 64 Zeichen des Alphabets an je vier Stellen.
	if n != 512 || gueltig != 256 || roh != 744 || fremd != 36 {
		t.Errorf("Menge %d (gültig %d), roh %d, fremd %d; erwartet 512 (256), 744, 36", n, gueltig, roh, fremd)
	}
}

// TestBlaetternTokenLaenge (B1): Länge 1 und die größte Länge, die die Query fasst, gelten; die Grenze 16384 und 16385 prüft
// TestPruefeTokenGrenze am Leser des Tokens, denn `rawQuery` ist auf die Länge des Pakets begrenzt (SPEC-160 Nr. 6).
func TestBlaetternTokenLaenge(t *testing.T) {
	for _, n := range []int{1, 2, 63, 64, 65, 1000, 4096, 8000} {
		tok := strings.Repeat("aZ0-_", n/5+1)[:n]
		pruefe(t, mitBlaettern(), "/S", "$skiptoken="+tok, blOk(model.Blaettern{Token: tok}))
	}
	// Die Grenze selbst: 16385 Zeichen sind `zu_lang`, an der Gesamtform der Query (`query`) oder am Token (`query/1`), je nach
	// Länge von `rawQuery`, die das Paket zulässt; 16384 Zeichen sind das Token oder an der Gesamtform `zu_lang`.
	lang := strings.Repeat("a", 16385)
	_, err := mitBlaettern().ParseURL("/S", "$skiptoken="+lang)
	var uf *model.URLFehler
	if !errors.As(err, &uf) || uf.Ursache != model.URLZuLang || (uf.Ort != "query" && uf.Ort != "query/1") {
		t.Errorf("16385 Zeichen: %v, erwartet zu_lang an query oder query/1", err)
	}
	u, err := mitBlaettern().ParseURL("/S", "$skiptoken="+lang[:16384])
	switch {
	case err == nil && u.Blaettern.Token != lang[:16384]:
		t.Errorf("16384 Zeichen: Token %d Zeichen", len(u.Blaettern.Token))
	case err != nil && (!errors.As(err, &uf) || uf.Ursache != model.URLZuLang || uf.Ort != "query"):
		t.Errorf("16384 Zeichen: %v, erwartet das Token oder zu_lang an query", err)
	}
}

// TestBlaetternPaging (B2): genau `offset`, `snapshot`, `cursor`, klein geschrieben; jede Abweichung ist `wert`: ein Buchstabe groß an
// jeder Stelle, jedes echte Präfix, Zusatz hinten und vorn, jedes andere Wort. Menge 3 + 3 + 20 + 20 + 9 + 12 + 3 + 3.
func TestBlaetternPaging(t *testing.T) {
	modi := []model.BlaetternModus{model.BlaetternOffset, model.BlaetternSnapshot, model.BlaetternCursor}
	n := 0
	for _, m := range modi {
		w := string(m)
		pruefe(t, mitBlaettern(), "/S", "paging="+w, blOk(model.Blaettern{Modus: m}))
		pruefe(t, mitBlaettern(), "/S", "%70aging="+pct(w), blOk(model.Blaettern{Modus: m}))
		n += 2
		for i := range len(w) {
			grossgeschrieben := w[:i] + strings.ToUpper(w[i:i+1]) + w[i+1:]
			pruefe(t, mitBlaettern(), "/S", "paging="+grossgeschrieben, ung(model.URLWert, "query/1"))
			n++
		}
		for i := range len(w) {
			pruefe(t, mitBlaettern(), "/S", "paging="+w[:i], ung(model.URLWert, "query/1"))
			n++
		}
		for _, z := range []string{w + "x", w + "%20", "%20" + w, w + "%09", w + ",cursor", w + ";", "x" + w, w + w} {
			pruefe(t, mitBlaettern(), "/S", "paging="+z, ung(model.URLWert, "query/1"))
			n++
		}
		pruefe(t, mitBlaettern(), "/S", "paging="+w+"%00", ung(model.URLKodierung, "query/1"))
		pruefe(t, mitBlaettern(), "/S", "paging="+strings.ToUpper(w), ung(model.URLWert, "query/1"))
		n += 2
	}
	for _, w := range []string{"x", "all", "0", "1", "true", "none", "page", "Offset"} {
		pruefe(t, mitBlaettern(), "/S", "paging="+w, ung(model.URLWert, "query/1"))
		n++
	}
	pruefe(t, mitBlaettern(), "/S", "paging", ung(model.URLWert, "query/1"))
	n++
	if n != 3*2+20+20+3*8+3*2+9 {
		t.Errorf("Menge %d, erwartet %d", n, 3*2+20+20+3*8+3*2+9)
	}
}

// TestBlaetternGroesse (B3): `customPageSize` ist 1 bis 1000 in Dezimalschreibweise; jede Zahl von 0 bis 10000 trägt das Orakel, dazu
// jede Form mit führender Null, Vorzeichen, Bruch, Exponent, Leerraum und Ziffern jenseits von ASCII. Menge 10001 + 1000 + 100 + 22.
func TestBlaetternGroesse(t *testing.T) {
	n := 0
	for v := 0; v <= 10000; v++ {
		e := ung(model.URLWert, "query/1")
		if v >= 1 && v <= 1000 {
			e = blOk(model.Blaettern{Groesse: v})
		}
		pruefe(t, mitBlaettern(), "/S", "customPageSize="+strconv.Itoa(v), e)
		n++
	}
	for v := 0; v < 1000; v++ {
		pruefe(t, mitBlaettern(), "/S", "customPageSize=0"+strconv.Itoa(v), ung(model.URLWert, "query/1"))
		n++
	}
	for v := 0; v < 100; v++ {
		pruefe(t, mitBlaettern(), "/S", "customPageSize=00"+strconv.Itoa(v), ung(model.URLWert, "query/1"))
		n++
	}
	formen := []string{
		"", "-1", "-0", "+5", "%2B5", "1.0", "1.", ".5", "1e3", "0x10", "%205", "5%20", "5%09", "99999999999999999999", "4294967296",
		"2147483648", "10000000000", "18446744073709551617", "18446744073709552616", pct(zeichen(0x663)), pct(zeichen(0xFF11)), pct(zeichen(0xFF11) + "0"), "1,0", "1_0",
	}
	for _, f := range formen {
		pruefe(t, mitBlaettern(), "/S", "customPageSize="+f, ung(model.URLWert, "query/1"))
		n++
	}
	pruefe(t, mitBlaettern(), "/S", "customPageSize", ung(model.URLWert, "query/1"))
	pruefe(t, mitBlaettern(), "/S", "customPageSize=5%00", ung(model.URLKodierung, "query/1"))
	pruefe(t, mitBlaetternPlus(), "/S", "customPageSize=+5", ung(model.URLWert, "query/1"))
	pruefe(t, mitBlaettern(), "/S", "customPageSize=%31%30%30%30", blOk(model.Blaettern{Groesse: 1000}))
	n += 4
	if n != 10001+1000+100+len(formen)+4 {
		t.Errorf("Menge %d", n)
	}
}

// TestBlaetternDoppelt (B4): jede der drei Optionen zweimal ist `option_doppelt`, gleich welcher Wert und welche Schreibweise des
// Namens; ein Verstoß des ersten Vorkommens geht vor, der Wert des zweiten wird nicht gelesen. Menge 3 x 14.
func TestBlaetternDoppelt(t *testing.T) {
	namen := []struct{ name, escName, gut, anders, schlecht string }{
		{"$skiptoken", "%24skiptoken", "a", "b", "="},
		{"paging", "%70aging", "offset", "cursor", "x"},
		{"customPageSize", "%63ustomPageSize", "5", "7", "0"},
	}
	n := 0
	for _, f := range namen {
		dop := ung(model.URLOptionDoppelt, "query/2")
		erst := ung(model.URLWert, "query/1")
		faelle := []struct {
			q string
			e erw
		}{
			{f.name + "=" + f.gut + "&" + f.name + "=" + f.gut, dop},
			{f.name + "=" + f.gut + "&" + f.name + "=" + f.anders, dop},
			{f.name + "=" + f.gut + "&" + f.escName + "=" + f.anders, dop},
			{f.escName + "=" + f.gut + "&" + f.name + "=" + f.anders, dop},
			{f.name + "=" + f.gut + "&" + f.name + "=" + f.schlecht, dop},
			{f.name + "=" + f.gut + "&" + f.name + "=%FF", dop},
			{f.name + "=" + f.gut + "&" + f.name, dop},
			{f.name + "=" + f.gut + "&$top=1&" + f.name + "=" + f.anders, ung(model.URLOptionDoppelt, "query/3")},
			{f.name + "=" + f.gut + "&&" + f.name + "=" + f.anders, dop},
			{f.name + "=" + f.schlecht + "&" + f.name + "=" + f.gut, erst},
			{f.name + "=" + f.schlecht + "&" + f.name + "=" + f.schlecht, erst},
			{f.name + "=&" + f.name + "=", erst},
			{f.name + "=" + f.gut + "&" + f.name + "=" + f.gut + "&" + f.name + "=" + f.gut, dop},
			{"$top=1&" + f.name + "=" + f.gut + "&$skip=1&" + f.name + "=" + f.gut, ung(model.URLOptionDoppelt, "query/4")},
		}
		for _, c := range faelle {
			pruefe(t, mitBlaettern(), "/S", c.q, c.e)
			n++
		}
	}
	if n != 3*14 {
		t.Errorf("Menge %d, erwartet 42", n)
	}
}

// vertraeglichkeit ist die Menge der Verbindungen nach SPEC-177 Nr. 1 e: je Modus (und ohne `paging`) die Optionen, die er ausschließt.
var vertraeglichkeit = map[string][]string{
	"snapshot": {"$top=1", "$skip=1"},
	"cursor":   {"$orderby=Name", "$top=1", "$skip=1"},
	"offset":   nil,
	"":         nil,
}

// TestBlaetternVertraeglichkeit (B5): `snapshot` mit `$top` oder `$skip`, `cursor` mit `$orderby`, `$top` oder `$skip` sind `option`,
// Ort die spätere der beiden im Text, in beiden Reihenfolgen und mit einer Option dazwischen; `offset`, `snapshot` mit `$orderby` und
// jeder Modus mit den übrigen Optionen sind lesbar. Menge 4 Modi x 4 Optionen x 4 Stellungen + 6.
func TestBlaetternVertraeglichkeit(t *testing.T) {
	andere := []string{"$top=1", "$skip=1", "$orderby=Name", "$inlinecount=allpages"}
	filler := "$format=json"
	n := 0
	for _, modus := range []string{"snapshot", "cursor", "offset", ""} {
		for _, o := range andere {
			schliesst := false
			for _, s := range vertraeglichkeit[modus] {
				schliesst = schliesst || s == o
			}
			p := "paging=" + modus
			if modus == "" {
				p = "customPageSize=5"
			}
			stellungen := []struct {
				q   string
				ort string
			}{
				{p + "&" + o, "query/2"}, {o + "&" + p, "query/2"}, {p + "&" + filler + "&" + o, "query/3"}, {o + "&" + filler + "&" + p, "query/3"},
			}
			for _, s := range stellungen {
				if schliesst {
					pruefe(t, mitBlaettern(), "/S", s.q, kmp(model.KompatOption, s.ort))
				} else if u, err := mitBlaettern().ParseURL("/S", s.q); err != nil || u.Blaettern.Modus != model.BlaetternModus(modus) {
					t.Errorf("ParseURL(%q) = %+v, %v; erwartet lesbar mit dem Modus %q", s.q, u.Blaettern, err, modus)
				}
				n++
			}
		}
	}
	// Mehrere Verbindungen: der erste Verstoß im Text gilt, die frühere Option steht nie im Ort.
	pruefe(t, mitBlaettern(), "/S", "paging=snapshot&$top=1&$skip=1", kmp(model.KompatOption, "query/2"))
	pruefe(t, mitBlaettern(), "/S", "$top=1&$skip=1&paging=snapshot", kmp(model.KompatOption, "query/3"))
	pruefe(t, mitBlaettern(), "/S", "$top=1&paging=cursor&$skip=1", kmp(model.KompatOption, "query/2"))
	pruefe(t, mitBlaettern(), "/S", "paging=cursor&$orderby=Name&$top=1", kmp(model.KompatOption, "query/2"))
	pruefe(t, mitBlaettern(), "/S", "%70aging=%63ursor&%24top=1", kmp(model.KompatOption, "query/2"))
	pruefe(t, mitBlaettern(), "/S", "$orderby=tolower(N)&paging=cursor", kmp(model.KompatOption, "query/1"))
	n += 6
	if n != 4*4*4+6 {
		t.Errorf("Menge %d, erwartet 70", n)
	}
}

// TestBlaetternRang (B6): ein Verstoß der Klasse `ungueltig` geht der Verbindung `option` vor, gleich ob er vor oder hinter ihr steht;
// unter mehreren Kompatibilitätsfehlern gilt der erste im Text. Menge 3 Verstöße x 3 Stellungen x 2 Verbindungen + 6.
func TestBlaetternRang(t *testing.T) {
	verbindungen := [][]string{{"paging=snapshot", "$top=1"}, {"$skip=1", "paging=cursor"}}
	verstoesse := []struct {
		q string
		u model.URLUrsache
	}{{"$skiptoken=", model.URLWert}, {"$skiptoken=a%3Db", model.URLWert}, {"$skiptoken=%FF", model.URLKodierung}}
	n := 0
	for _, v := range verbindungen {
		for _, x := range verstoesse {
			for stelle := range 3 {
				teile := append([]string(nil), v...)
				teile = append(teile[:stelle], append([]string{x.q}, teile[stelle:]...)...)
				pruefe(t, mitBlaettern(), "/S", strings.Join(teile, "&"), ung(x.u, "query/"+strconv.Itoa(stelle+1)))
				n++
			}
		}
	}
	pruefe(t, mitBlaettern(), "/S", "$expand=x&paging=snapshot&$top=1", kmp(model.KompatOption, "query/1"))
	pruefe(t, mitBlaettern(), "/S", "paging=snapshot&$top=1&$expand=x", kmp(model.KompatOption, "query/2"))
	pruefe(t, mitBlaettern(), "/S", "paging=snapshot&$expand=x&$top=1", kmp(model.KompatOption, "query/2"))
	pruefe(t, mitBlaettern(), "/S", "paging=snapshot&$top=1&$format=xml", kmp(model.KompatOption, "query/2"))
	pruefe(t, mitBlaettern(), "/S", "$format=xml&paging=snapshot&$top=1", kmp(model.KompatFormat, "query/1"))
	pruefe(t, mitBlaettern(), "/S", "paging=snapshot&$top=1&$top=2", ung(model.URLOptionDoppelt, "query/3"))
	n += 6
	if n != 2*3*3+6 {
		t.Errorf("Menge %d, erwartet 24", n)
	}
}

// TestBlaetternDeutetNichtToken (B7, B13): der Leser gibt das Token bytegleich zurück, ohne es zu deuten: gültiges und ungültiges
// base64url, Längen, die kein base64 ergeben, Wörter, die ein Modus oder eine Zahl wären. Menge 24.
func TestBlaetternDeutetNichtToken(t *testing.T) {
	toks := []string{
		"a", "ab", "abc", "abcd", "AAAAA", "A", "AAAA", "AB", "Zm9v", "Zm9vYg", "Zm9vYmE", "eyJtIjoib2Zmc2V0IiwicCI6MTB9",
		"offset", "snapshot", "cursor", "snapshot-1", "10", "0", "-", "_", "__--", "ABC", "abc", "aBc",
	}
	for i := range 256 {
		if i%97 == 0 {
			toks = append(toks, strings.Repeat("_-", i%7+1))
		}
	}
	n := 0
	for _, tok := range toks {
		pruefe(t, mitBlaettern(), "/S", "$skiptoken="+tok, blOk(model.Blaettern{Token: tok}))
		pruefe(t, mitBlaettern(), "/S", "$skiptoken="+pct(tok), blOk(model.Blaettern{Token: tok}))
		n++
	}
	if len(toks) != n || n != 24+3 {
		t.Errorf("Menge %d, erwartet 27", n)
	}
}

// TestBlaetternTokenFehlt (B13): ohne `$skiptoken` ist nichts gesetzt, auch nicht der Modus; leer, nur Leerraum und `+` sind `wert`.
func TestBlaetternTokenFehlt(t *testing.T) {
	pruefe(t, mitBlaettern(), "/S", "", blOk(model.Blaettern{}))
	pruefe(t, mitBlaettern(), "/S", "$top=1&$select=Id", erw{url: &model.ODataURL{Ressource: mengeR("S"), Optionen: model.Optionen{
		Top: model.ZahlOption{Gesetzt: true, Wert: 1}, Select: &model.SelectOption{Namen: []string{"Id"}}}}})
	formen := []string{"$skiptoken=", "$skiptoken", "$skiptoken=%20", "$skiptoken=%20%20", "$skiptoken=%09", "$skiptoken=%0A", "$skiptoken=%C2%A0",
		"$skiptoken=%E3%80%80", "$skiptoken=+", "$skiptoken=%20a", "$skiptoken=a%20", "$skiptoken=a%20b"}
	for _, q := range formen {
		pruefe(t, mitBlaettern(), "/S", q, ung(model.URLWert, "query/1"))
		pruefe(t, mitBlaetternPlus(), "/S", q, ung(model.URLWert, "query/1"))
	}
}

// TestBlaetternVerbindung (B14, B7): `$skiptoken` zugleich mit `paging` und `customPageSize` ist lesbar, in jeder Reihenfolge und mit
// jedem der drei Werte; der Leser setzt keinen Modus, wenn `paging` fehlt. Menge 3 x 6 + 6.
func TestBlaetternVerbindung(t *testing.T) {
	modi := []model.BlaetternModus{model.BlaetternOffset, model.BlaetternSnapshot, model.BlaetternCursor}
	reihenfolgen := [][3]int{{0, 1, 2}, {0, 2, 1}, {1, 0, 2}, {1, 2, 0}, {2, 0, 1}, {2, 1, 0}}
	n := 0
	for _, m := range modi {
		teile := [3]string{"$skiptoken=abc_-9", "paging=" + string(m), "customPageSize=25"}
		for _, r := range reihenfolgen {
			q := teile[r[0]] + "&" + teile[r[1]] + "&" + teile[r[2]]
			pruefe(t, mitBlaettern(), "/S", q, blOk(model.Blaettern{Modus: m, Groesse: 25, Token: "abc_-9"}))
			n++
		}
		pruefe(t, mitBlaettern(), "/S", teile[0]+"&"+teile[1], blOk(model.Blaettern{Modus: m, Token: "abc_-9"}))
		pruefe(t, mitBlaettern(), "/S", teile[1]+"&"+teile[0], blOk(model.Blaettern{Modus: m, Token: "abc_-9"}))
		n += 2
	}
	pruefe(t, mitBlaettern(), "/S", "$skiptoken=abc_-9&customPageSize=25", blOk(model.Blaettern{Groesse: 25, Token: "abc_-9"}))
	pruefe(t, mitBlaettern(), "/S", "customPageSize=25&$skiptoken=abc_-9", blOk(model.Blaettern{Groesse: 25, Token: "abc_-9"}))
	pruefe(t, mitBlaettern(), "/S", "$skiptoken=abc_-9", blOk(model.Blaettern{Token: "abc_-9"}))
	pruefe(t, mitBlaettern(), "/S", "customPageSize=1", blOk(model.Blaettern{Groesse: 1}))
	n += 4
	if n != 3*6+3*2+4 {
		t.Errorf("Menge %d", n)
	}
}

// TestBlaetternNamenBytegleich (SPEC-173 Nr. 11): die Schreibweise der drei Namen zählt; jede andere Schreibweise ist ein Name ohne
// Wirkung (`Sonstige`) oder, mit `$`, ein unbekannter Name.
func TestBlaetternNamenBytegleich(t *testing.T) {
	for _, name := range []string{"Paging", "PAGING", "pagin", "custompagesize", "CustomPageSize", "customPageSizes", "page_size", "sap-client"} {
		pruefe(t, mitBlaettern(), "/S", name+"=x", optOk(sonstige(name, "x")))
	}
	for _, name := range []string{"$Skiptoken", "$SKIPTOKEN", "$skiptokens", "$skiptoken%20"} {
		pruefe(t, mitBlaettern(), "/S", name+"=x", ung(model.URLOptionName, "query/1"))
	}
}
