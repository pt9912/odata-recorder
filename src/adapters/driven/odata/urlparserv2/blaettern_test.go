package urlparserv2_test

import (
	"errors"
	"slices"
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

// TestBlaetternTokenLaenge prueft die wirksame Grenze am oeffentlichen Leser mit eingebundenem Blaettern.
func TestBlaetternTokenLaenge(t *testing.T) {
	const name = "$skiptoken="
	const tokengrenze = 16384
	querygrenze := 8192
	// Der Nachbarslice liefert in und I3 im selben Zweig. Sein Kurzfilter erkennt die Integration ohne Abfrage der Längengrenze.
	filter := urlparserv2.New(urlparserv2.WithFilter(urlparserv2.NewFilterLeser()))
	_, err := filter.ParseURL("/S", "$filter=Name%20in%20%27a%27")
	if err == nil {
		querygrenze = 32768
	} else {
		var kf *model.KompatFehler
		if !errors.As(err, &kf) || kf.Ursache != model.KompatFilter {
			t.Fatalf("V2-Kurzfilter mit in: %v", err)
		}
	}

	laengstesToken := min(tokengrenze, querygrenze-len(name))
	for _, n := range []int{1, 2, 63, 64, 65, 1000, 4096, laengstesToken - 1, laengstesToken} {
		tok := strings.Repeat("aZ0-_", n/5+1)[:n]
		pruefe(t, mitBlaettern(), "/S", name+tok, blOk(model.Blaettern{Token: tok}))
	}
	pruefe(t, mitBlaettern(), "/S", name+strings.Repeat("a", querygrenze-len(name)+1), ung(model.URLZuLang, "query"))

	if querygrenze == 32768 {
		pruefe(t, mitBlaettern(), "/S", name+strings.Repeat("a", tokengrenze+1), ung(model.URLZuLang, "query/1"))
		for i, ursache := range []model.URLUrsache{model.URLWert, model.URLZuLang} {
			token := strings.Repeat("a", tokengrenze-1+i) + pct(zeichen(0xe9))
			pruefe(t, mitBlaettern(), "/S", name+token, ung(ursache, "query/1"))
		}
	}
}

// TestBlaetternQueryGrenze fuehrt die rohe Query-Laenge am oeffentlichen Leser mit und ohne Token.
func TestBlaetternQueryGrenze(t *testing.T) {
	const grenze = 32768
	const puffer = "sap-puffer="
	parser := mitBlaettern()
	vorspanne := []struct {
		text string
		wert model.Blaettern
	}{
		{"", model.Blaettern{}},
		{"paging=offset&", model.Blaettern{Modus: model.BlaetternOffset}},
		{"customPageSize=7&", model.Blaettern{Groesse: 7}},
		{"$skiptoken=Az-0_&", model.Blaettern{Token: "Az-0_"}},
		{"paging=offset&customPageSize=7&%24skiptoken=Az-0_&", model.Blaettern{Modus: model.BlaetternOffset, Groesse: 7, Token: "Az-0_"}},
	}
	for _, v := range vorspanne {
		for _, symbol := range []string{"a", "%61", zeichen(0xe9)} {
			for _, n := range []int{grenze - 1, grenze, grenze + 1} {
				rest := n - len(v.text) - len(puffer)
				roh := v.text + puffer + strings.Repeat(symbol, rest/len(symbol)) + strings.Repeat("a", rest%len(symbol))
				blPruefeQueryGrenze(t, parser, roh, v.wert, n <= grenze)
			}
		}
	}
}

func blPruefeQueryGrenze(t *testing.T, parser *urlparserv2.Parser, roh string, want model.Blaettern, lesbar bool) {
	t.Helper()
	got, err := parser.ParseURL("/S", roh)
	if lesbar {
		if err != nil || got.Blaettern != want {
			t.Errorf("Query mit %d Bytes: %+v, %v, erwartet %+v", len(roh), got.Blaettern, err, want)
		}
		return
	}
	var uf *model.URLFehler
	if !errors.As(err, &uf) || uf.Ursache != model.URLZuLang || uf.Ort != "query" {
		t.Errorf("Query mit %d Bytes: %v, erwartet zu_lang an query", len(roh), err)
	}
}

// blLeerraum prueft die Leerraumzeichen an jeder Stelle eines gueltigen Optionswerts.
func blLeerraum(t *testing.T, name, wert string) {
	t.Helper()
	parser := mitBlaettern()
	leerraum := []int{9, 10, 11, 12, 13, 32, 0x85, 0xa0, 0x1680,
		0x2000, 0x2001, 0x2002, 0x2003, 0x2004, 0x2005, 0x2006, 0x2007, 0x2008, 0x2009, 0x200a,
		0x2028, 0x2029, 0x202f, 0x205f, 0x3000}
	for _, z := range leerraum {
		for i := 0; i <= len(wert); i++ {
			pruefe(t, parser, "/S", name+"="+wert[:i]+pct(zeichen(z))+wert[i:], ung(model.URLWert, "query/1"))
		}
	}
}

// TestBlaetternPaging (B2): genau `offset`, `snapshot`, `cursor`, klein geschrieben; jede Abweichung ist `wert`: ein Buchstabe groß an
// jeder Stelle, echte Präfixe, Zusätze, Leerraum und andere Modusnamen.
func TestBlaetternPaging(t *testing.T) {
	modi := []model.BlaetternModus{model.BlaetternOffset, model.BlaetternSnapshot, model.BlaetternCursor}
	n := 0
	for _, m := range modi {
		w := string(m)
		blLeerraum(t, "paging", w)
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

// TestBlaetternFremdeModi prueft alle Folgen bis Laenge zwei ueber dem ASCII-Namensalphabet und die Schreibweisen zweier Namen.
func TestBlaetternFremdeModi(t *testing.T) {
	parser := mitBlaettern()
	fehler := ung(model.URLWert, "query/1")
	pruefe(t, parser, "/S", "paging=", fehler)
	for i := range len(tokenAlphabet) {
		erstes := tokenAlphabet[i : i+1]
		pruefe(t, parser, "/S", "paging="+erstes, fehler)
		for j := range len(tokenAlphabet) {
			pruefe(t, parser, "/S", "paging="+erstes+tokenAlphabet[j:j+1], fehler)
		}
	}
	for _, name := range []string{"auto", "legacy"} {
		for _, w := range flSchreibweisen(name) {
			pruefe(t, parser, "/S", "paging="+w, fehler)
		}
	}
}

// TestBlaetternGroesse (B3): `customPageSize` ist 1 bis 1000 in Dezimalschreibweise; jede Zahl von 0 bis 10000 trägt das Orakel, dazu
// Formen mit führender Null, Vorzeichen, Bruch, Exponent, Leerraum und Ziffern jenseits von ASCII.
func TestBlaetternGroesse(t *testing.T) {
	for v := 1; v <= 1000; v++ {
		blLeerraum(t, "customPageSize", strconv.Itoa(v))
	}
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

// TestBlaetternVertraeglichkeit (B5): `snapshot` mit `$top` oder `$skip`, `cursor` mit `$orderby`, `$top` oder `$skip` sind `option`,
// Ort die spätere der beiden im Text, in beiden Reihenfolgen und mit einer Option dazwischen; `offset`, `snapshot` mit `$orderby` und
// jeder Modus mit den übrigen Optionen sind lesbar. Menge 4 Modi x 4 Optionen x 4 Stellungen + 6.
func TestBlaetternVertraeglichkeit(t *testing.T) {
	vertraeglichkeit := map[string][]string{
		"snapshot": {"$top=1", "$skip=1"},
		"cursor":   {"$orderby=Name", "$top=1", "$skip=1"},
		"offset":   nil,
		"":         nil,
	}
	andere := []string{"$top=1", "$skip=1", "$orderby=Name", "$inlinecount=allpages"}
	filler := "$format=json"
	n := 0
	for _, modus := range []string{"snapshot", "cursor", "offset", ""} {
		for _, o := range andere {
			schliesst := slices.Contains(vertraeglichkeit[modus], o)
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

// TestBlaetternRang prueft alle unvertraeglichen Paare mit beiden Reihenfolgen und jeder Position eines weiteren Fehlers.
func TestBlaetternRang(t *testing.T) {
	parser := urlparserv2.New(urlparserv2.WithBlaettern(), urlparserv2.WithFilter(urlparserv2.NewFilterLeser()))
	verbindungen := [][2]string{
		{"paging=snapshot", "$top=1"}, {"paging=snapshot", "$skip=1"},
		{"paging=cursor", "$orderby=Name"}, {"paging=cursor", "$top=1"}, {"paging=cursor", "$skip=1"},
	}
	verstoesse := []struct {
		q string
		u model.URLUrsache
	}{
		{"$skiptoken=", model.URLWert}, {"$skiptoken=a%3Db", model.URLWert}, {"$skiptoken=%FF", model.URLKodierung},
		{"customPageSize=0", model.URLWert}, {"customPageSize=1001", model.URLWert}, {"customPageSize=%FF", model.URLKodierung},
		{"%FF=w", model.URLKodierung}, {"%3F=w", model.URLOptionName}, {"$inlinecount=0", model.URLWert},
		{"$filter=Name%20eq%201x", model.URLLiteral}, {"$filter=Name%20eq%20%28", model.URLWert},
		{"$select=", model.URLWert}, {"$select=Id,,Name", model.URLWert}, {"$select=1Name", model.URLWert},
		{"$orderby=", model.URLWert}, {"$orderby=Name%20auf", model.URLWert}, {"$orderby=Name,Name", model.URLWert},
		{"$top=", model.URLWert}, {"$top=-1", model.URLWert}, {"$top=1.5", model.URLWert},
		{"$skip=", model.URLWert}, {"$skip=-1", model.URLWert}, {"$skip=1.5", model.URLWert},
		{"$format=", model.URLWert}, {"$format=%FF", model.URLKodierung},
	}
	for _, paar := range verbindungen {
		for _, v := range [2][2]string{paar, {paar[1], paar[0]}} {
			blVerstossImPaar(t, parser, v)
			for stelle := range 3 {
				teile := func(q string) string {
					return strings.Join(slices.Insert([]string{v[0], v[1]}, stelle, q), "&")
				}
				for _, x := range verstoesse {
					name, _, _ := strings.Cut(x.q, "=")
					if strings.HasPrefix(v[0], name+"=") || strings.HasPrefix(v[1], name+"=") {
						continue
					}
					pruefe(t, parser, "/S", teile(x.q), ung(x.u, "query/"+strconv.Itoa(stelle+1)))
				}
				ort := "query/" + strconv.Itoa(min(stelle+1, 2))
				pruefe(t, parser, "/S", teile("$expand=x"), kmp(model.KompatOption, ort))
				ursache := model.KompatOption
				if stelle < 2 {
					ursache = model.KompatFormat
				}
				pruefe(t, parser, "/S", teile("$format=xml"), kmp(ursache, ort))
				for pos, q := range v {
					ort := "query/" + strconv.Itoa(max(stelle+1, pos+2))
					pruefe(t, parser, "/S", teile(q), ung(model.URLOptionDoppelt, ort))
				}
			}
		}
	}
}

// blVerstossImPaar prueft jedes fehlerhafte Ende des Paars in beiden Leserpositionen.
func blVerstossImPaar(t *testing.T, parser *urlparserv2.Parser, paar [2]string) {
	t.Helper()
	schlechterWert := map[string]string{"paging": "auto", "$orderby": "Name%20auf", "$top": "-1", "$skip": "-1"}
	for i, option := range paar {
		name, _, _ := strings.Cut(option, "=")
		verstoesse := []struct {
			wert    string
			ursache model.URLUrsache
		}{{"", model.URLWert}, {"%FF", model.URLKodierung}, {schlechterWert[name], model.URLWert}}
		for _, v := range verstoesse {
			teile := paar
			teile[i] = name + "=" + v.wert
			pruefe(t, parser, "/S", strings.Join(teile[:], "&"), ung(v.ursache, "query/"+strconv.Itoa(i+1)))
		}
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
