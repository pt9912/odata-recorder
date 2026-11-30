package model_test

import (
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"unicode/utf8"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// Die URL-Regel (SPEC-115 Nr. 3, 4 und 8, LH-QA-04, LH-FA-14). Die Generator-Tests führen in beiden Profilen und mit zwei
// Parameter-Mengen jeden Text eines Zeichen-Alphabets bis urlPrueflaenge und jede Folge von Bausteinen (darunter `//`, `&t=`
// und `?t=`, damit Autorität, Wert und `@` zusammenfallen, und `;t=`, `$filter=`, `&$filter=` für den Namen hinter `;` und
// seine Ausnahmen) bis urlPrueflaenge-1 Bausteine; das ist die Prüfgrenze. Ihr Orakel rechnet mit Indizes auf dem ganzen Text
// und ohne Code der Regel.

// urlReihe ist eine Menge von Texten: alle Folgen von symbole bis laenge, im Profil eingebettet oder einzeln.
type urlReihe struct {
	name        string
	eingebettet bool
	symbole     []string
	laenge      int
}

func urlReihen() []urlReihe {
	zeichen := []string{"/", "@", "?", "&", "#", "=", ";", "t", "a"}
	bausteine := []string{"/", "//", "@", "?", "&", "#", "=", "a", "&t=", "?t="}
	semikolon := []string{"?", "&", "#", ";t=", "=", "//", "@", "t=", "&$filter=", "$filter=", " "}
	return []urlReihe{
		{"Zeichen einzeln", false, zeichen, urlPrueflaenge},
		{"Zeichen eingebettet", true, append(slices.Clone(zeichen), " ", `"`), urlPrueflaenge},
		{"Bausteine einzeln", false, bausteine, urlPrueflaenge - 1},
		{"Bausteine eingebettet", true, append(slices.Clone(bausteine), `"`), urlPrueflaenge - 1},
		{"Semikolon einzeln", false, semikolon, urlPrueflaenge - 1},
		{"Semikolon eingebettet", true, semikolon, urlPrueflaenge - 1},
	}
}

// urlMengen sind die zwei Parameter-Mengen der Generator-Tests: nie mit `//`.
func urlMengen() [][]string { return [][]string{{"t"}, {"t", "a@t", "t/a"}} }

// urlOrakelBegrenzer ist die Menge von Nr. 8 c des Profils eingebettet.
func urlOrakelBegrenzer(c byte, eingebettet bool) bool {
	return eingebettet && (c <= 0x20 || c == 0x7f || c == '"' || c == '<' || c == '>')
}

func urlOrakelKlein(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 32
		}
	}
	return string(b)
}

// urlOrakelTrifft vergleicht einen Namen: einmal `%XX` dekodiert (`+` bleibt, ungültig: unverändert), ohne ASCII-Schreibweise,
// nie länger als das Dreifache des längsten Eintrags.
func urlOrakelTrifft(name string, parameter []string) bool {
	laengste := 0
	for _, p := range parameter {
		laengste = max(laengste, len(p))
	}
	if len(name) > 3*laengste {
		return false
	}
	if d, err := url.PathUnescape(name); err == nil && utf8.ValidString(d) {
		name = d
	}
	return slices.ContainsFunc(parameter, func(p string) bool { return urlOrakelKlein(p) == urlOrakelKlein(name) })
}

// urlOrakelAusnahme sind die Schlüssel, in deren Wert kein `;` einen Namen beginnt (SPEC-115 Nr. 4).
func urlOrakelAusnahme(name string) bool {
	if d, err := url.PathUnescape(name); err == nil && utf8.ValidString(d) {
		name = d
	}
	return slices.Contains([]string{"$filter", "$search", "$apply"}, urlOrakelKlein(name))
}

// urlOrakelFragment ist der zusätzliche Vergleich eines Namens hinter `#` (SPEC-115 Nr. 8 a): hinter einem der Anfänge `!`,
// `/` und `!/` steht ein nichtleerer Rest, der nicht mit `/` beginnt und trifft.
func urlOrakelFragment(name string, parameter []string) bool {
	return slices.ContainsFunc([]string{"!", "/", "!/"}, func(anfang string) bool {
		rest, ok := strings.CutPrefix(name, anfang)
		return ok && rest != "" && !strings.HasPrefix(rest, "/") && urlOrakelTrifft(rest, parameter)
	})
}

// urlOrakelWerte ist Schritt 1: allein aus dem Eingabetext und den `@`, mit denen eine Benutzerangabe entfällt (entfaellt), je
// Anfang eines Werts sein Ende, sonst -1. Ein Name endet am ersten `=`; der hinter `?`, `&` oder `#` und der hinter `;` werden
// je ab ihrem Anfang vorausgelesen.
func urlOrakelWerte(s string, parameter []string, eingebettet bool, entfaellt []bool, enden []int) {
	for i := range enden {
		enden[i] = -1
	}
	anfang := func(c byte) bool { return c == '?' || c == '&' || c == '#' }
	// gleichNach ist das `=`, an dem der Name ab j endet, sonst -1; hinter `;` endet er auch an einem weiteren `;`.
	gleichNach := func(j int, semikolon bool) int {
		for ; j < len(s) && !anfang(s[j]) && !urlOrakelBegrenzer(s[j], eingebettet) && (!semikolon || s[j] != ';'); j++ {
			if s[j] == '=' {
				return j
			}
		}
		return -1
	}
	// frage und start: ein `?` bzw. `?` oder `#` stand; ausnahme gilt; treffer und setzt sind das `=`, an dem ein Wert bzw. die
	// Ausnahme beginnt.
	frage, start, ausnahme, treffer, setzt := false, false, false, -1, -1
	for i := 0; i < len(s); i++ {
		c := s[i]
		if entfaellt[i] {
			ausnahme = false
		}
		switch {
		case urlOrakelBegrenzer(c, eingebettet):
			frage, start, ausnahme = false, false, false
		case anfang(c):
			erstes := c == '?' && !frage
			frage = frage || c == '?'
			start = start || c != '&'
			ausnahme = ausnahme && c == '?'
			if j := gleichNach(i+1, false); j >= 0 {
				if urlOrakelTrifft(s[i+1:j], parameter) || c == '#' && urlOrakelFragment(s[i+1:j], parameter) {
					treffer = j
				}
				if (c == '&' || erstes) && urlOrakelAusnahme(s[i+1:j]) {
					setzt = j
				}
			}
		case c == ';' && start && !ausnahme:
			if j := gleichNach(i+1, true); j > i+1 && urlOrakelTrifft(s[i+1:j], parameter) {
				treffer = j
			}
		case c == '=':
			ausnahme = ausnahme || i == setzt
			if i != treffer {
				continue
			}
			k := i + 1
			for ; k < len(s) && s[k] != '&' && s[k] != '#' && !urlOrakelBegrenzer(s[k], eingebettet); k++ {
				frage, start = frage || s[k] == '?', start || s[k] == '?'
				ausnahme = ausnahme && !entfaellt[k]
			}
			enden[i+1] = k
			i = k - 1
		}
	}
}

// urlOrakelImWert liefert den Wert, der die Stelle p enthält.
func urlOrakelImWert(enden []int, p int) (int, bool) {
	for a, e := range enden {
		if e >= 0 && a <= p && p < e {
			return a, true
		}
	}
	return 0, false
}

// urlOrakelSchnitt ist das letzte `@` der Autorität ab i innerhalb der Grenze, sonst -1; jedes `@` dabei trägt es in entfaellt
// ein. Die Autorität ist der Eingabetext bis vor `/`, `?`, `#` (eingebettet auch einen Begrenzer) außerhalb eines Werts; ein
// Wert in ihr wird ganz durchlaufen.
func urlOrakelSchnitt(s string, i int, enden []int, eingebettet bool, entfaellt []bool) int {
	schnitt, gezaehlt := -1, 0
	for p := i; p < len(s); p++ {
		_, drin := urlOrakelImWert(enden, p)
		if !drin && (s[p] == '/' || s[p] == '?' || s[p] == '#' || urlOrakelBegrenzer(s[p], eingebettet)) {
			break
		}
		if s[p] == '@' {
			schnitt, gezaehlt = p, 0
			entfaellt[p] = true
			continue
		}
		if drin {
			continue
		}
		if gezaehlt++; gezaehlt > 4096 {
			break
		}
	}
	return schnitt
}

// urlOrakel wiederholt beide Schritte, bis die `@`, mit denen eine Benutzerangabe entfällt, feststehen: welche das sind, hängt
// allein an den Werten davor, also steht nach jeder Runde mindestens eines mehr fest.
func urlOrakel(s string, parameter []string, eingebettet bool) (string, bool) {
	entfaellt := make([]bool, len(s))
	for {
		neu := make([]bool, len(s))
		aus, geaendert := urlOrakelLauf(s, parameter, eingebettet, entfaellt, neu)
		if slices.Equal(neu, entfaellt) {
			return aus, geaendert
		}
		entfaellt = neu
	}
}

// urlOrakelLauf ist Schritt 2: von links nach rechts mit dem Ergebnis in der Hand; neu nimmt die `@` auf, mit denen dabei eine
// Benutzerangabe entfällt.
func urlOrakelLauf(s string, parameter []string, eingebettet bool, entfaellt, neu []bool) (string, bool) {
	var puffer [16]int
	enden := puffer[:]
	if len(s)+1 > len(enden) {
		enden = make([]int, len(s)+1)
	}
	enden = enden[:len(s)+1]
	urlOrakelWerte(s, parameter, eingebettet, entfaellt, enden)
	aus, geaendert := make([]byte, 0, 32), false
	geschrieben := -1
	for i := 0; ; {
		if e := enden[i]; e >= 0 && geschrieben != i {
			geschrieben = i
			aus = append(aus, model.Marker...)
			geaendert = geaendert || s[i:e] != model.Marker
			i = e
			continue
		}
		if i >= len(s) {
			break
		}
		c := s[i]
		davor := len(aus) > 0 && aus[len(aus)-1] == '/'
		aus = append(aus, c)
		i++
		if c != '/' || !davor {
			continue
		}
		p := urlOrakelSchnitt(s, i, enden, eingebettet, neu)
		if p < 0 {
			continue
		}
		geaendert = true
		if a, drin := urlOrakelImWert(enden, p); drin {
			aus = append(aus, model.Marker...)
			i = enden[a]
			continue
		}
		i = p + 1
	}
	return string(aus), geaendert
}

// urlWoerter ruft f für jede Folge von symbole bis laenge, verteilt nach dem ersten Symbol auf je eine Goroutine, und liefert
// die Zahl der Texte.
func urlWoerter(symbole []string, laenge int, f func(string)) int {
	zahlen := make([]int, len(symbole))
	var wg sync.WaitGroup
	for i := range symbole {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var tiefer func(wort []byte, tiefe int)
			tiefer = func(wort []byte, tiefe int) {
				zahlen[i]++
				f(string(wort))
				if tiefe == laenge {
					return
				}
				for _, s := range symbole {
					tiefer(append(wort, s...), tiefe+1)
				}
			}
			tiefer([]byte(symbole[i]), 1)
		}()
	}
	wg.Wait()
	f("")
	n := 1
	for _, z := range zahlen {
		n += z
	}
	return n
}

// urlAnzahl ist die Zahl der Folgen über k Symbole bis laenge.
func urlAnzahl(k, laenge int) int {
	n, potenz := 1, 1
	for range laenge {
		potenz *= k
		n += potenz
	}
	return n
}

// urlMelder meldet höchstens zehn Fehler aus beliebigen Goroutinen.
type urlMelder struct {
	mu sync.Mutex
	n  int
	t  *testing.T
}

func (m *urlMelder) melde(format string, args ...any) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.n++; m.n <= 10 {
		m.t.Errorf(format, args...)
	}
}

// pct ist die Kodierung eines Bytes als `%XX`, aus dem Bytewert gebildet (AGENTS.md §3.18).
func pct(c byte, ziffern string) string {
	return string([]byte{'%', ziffern[c>>4], ziffern[c&0xf]})
}

func pctAlle(s, ziffern string) string {
	var b strings.Builder
	for i := range len(s) {
		b.WriteString(pct(s[i], ziffern))
	}
	return b.String()
}

const (
	hexGross = "0123456789ABCDEF"
	hexKlein = "0123456789abcdef"
)

type urlFall struct {
	in, soll  string
	geaendert bool
}

func urlFaelle(t *testing.T, parameter []string, eingebettet bool, faelle []urlFall) {
	t.Helper()
	regel := model.URLRegel(parameter)
	for _, f := range faelle {
		got, geaendert := regel(f.in, eingebettet)
		if got != f.soll || geaendert != f.geaendert {
			t.Errorf("%.80q (eingebettet %v): %.80q geändert %v, erwartet %.80q %v", f.in, eingebettet, got, geaendert, f.soll, f.geaendert)
		}
		if o, og := urlOrakel(f.in, parameter, eingebettet); o != f.soll || og != f.geaendert {
			t.Errorf("Orakel %.80q: %.80q %v, erwartet %.80q %v", f.in, o, og, f.soll, f.geaendert)
		}
		if zwei, nochmal := regel(got, eingebettet); zwei != got || nochmal {
			t.Errorf("zweite Anwendung %.80q: %.80q %v", f.in, zwei, nochmal)
		}
	}
}

// TestURLRegelParameter (II2, SPEC-115 Nr. 8 a): die Goldens und jeder Text über dem Alphabet gegen das Orakel.
func TestURLRegelParameter(t *testing.T) {
	m := model.Marker
	p := []string{"token", "password"}
	kodiert := pctAlle("token", hexGross)
	for _, eingebettet := range []bool{false, true} {
		urlFaelle(t, p, eingebettet, []urlFall{
			{"?token=a", "?token=" + m, true},
			{"x&token=a", "x&token=" + m, true},
			{"x#token=a", "x#token=" + m, true},
			{"/p#access?token=a", "/p#access?token=" + m, true},
			{"token=a", "token=a", false},
			{";token=a", ";token=a", false},
			{"?x=1;token=a", "?x=1;token=" + m, true},
			{"?token=a;b,c'd?e&x=1", "?token=" + m + "&x=1", true},
			{"?token=a#f", "?token=" + m + "#f", true},
			{"?token=", "?token=" + m, true},
			{"?token=&token=", "?token=" + m + "&token=" + m, true},
			{"?token=" + m, "?token=" + m, false},
			{"?token=" + m + "x", "?token=" + m, true},
			{"?token=[REDACTE", "?token=" + m, true},
			{"?token", "?token", false},
			{"?token&x=1", "?token&x=1", false},
			{"?x?token=a", "?x?token=" + m, true},
			{"?x#token=a", "?x#token=" + m, true},
			{"?x=?token=a", "?x=?token=" + m, true},
			{"?ToKeN=a&PASSWORD=b", "?ToKeN=" + m + "&PASSWORD=" + m, true},
			{"?" + kodiert + "=a", "?" + kodiert + "=" + m, true},
			{"?" + pctAlle("token", hexKlein) + "=a", "?" + pctAlle("token", hexKlein) + "=" + m, true},
			{"?to" + pct('k', hexKlein) + "en=a", "?to" + pct('k', hexKlein) + "en=" + m, true},
			{"?" + pct('T', hexGross) + "oken=a", "?" + pct('T', hexGross) + "oken=" + m, true},
			// Ungültige Kodierung: der Name wird unverändert verglichen.
			{"?token%=a", "?token%=a", false},
			{"?%zztoken=a", "?%zztoken=a", false},
			{"?to+ken=a", "?to+ken=a", false},
			{"?token+=a", "?token+=a", false},
			{"?a=token&token=b", "?a=token&token=" + m, true},
			{"?x==token=a", "?x==token=a", false},
			// Im ersetzten Wert beginnt weder ein Name noch eine Autorität.
			{"?token=a?password=b", "?token=" + m, true},
			{"?token=a//b&u@h", "?token=" + m + "&u@h", true},
		})
	}
	urlFaelle(t, []string{"token", "password", "a@b"}, false, []urlFall{
		{"//h&a@b=v", "//b=" + m, true},
		{"?a@b=v", "?a@b=" + m, true},
	})
	// Ein Name, dessen `%XX` ungültig ist und der selbst gelistet ist, wird unverändert verglichen.
	urlFaelle(t, []string{"a%"}, false, []urlFall{{"?a%=v", "?a%=" + m, true}})
	n := 0
	melder := &urlMelder{t: t}
	for _, reihe := range urlReihen() {
		for _, menge := range urlMengen() {
			regel := model.URLRegel(menge)
			n += urlWoerter(reihe.symbole, reihe.laenge, func(s string) {
				got, geaendert := regel(s, reihe.eingebettet)
				if soll, g := urlOrakel(s, menge, reihe.eingebettet); got != soll || geaendert != g {
					melder.melde("%s %v %q: %q %v, erwartet %q %v", reihe.name, menge, s, got, geaendert, soll, g)
				}
			})
		}
	}
	urlZaehle(t, n, melder)
}

// urlZaehle hält die Zahl der geführten Texte gegen die Mengen (2 Parameter-Mengen × (9 und 11 Zeichen bis urlPrueflaenge,
// 10 und 11 Bausteine und zweimal 11 Bausteine mit `;` bis urlPrueflaenge-1)) und gegen die feste Zahl urlPrueftexte der
// Bau-Variante.
func urlZaehle(t *testing.T, n int, melder *urlMelder) {
	t.Helper()
	l := urlPrueflaenge
	if soll := 2 * (urlAnzahl(9, l) + urlAnzahl(11, l) + urlAnzahl(10, l-1) + 3*urlAnzahl(11, l-1)); n != soll {
		t.Errorf("%d Texte geführt, erwartet %d", n, soll)
	}
	if n != urlPrueftexte {
		t.Errorf("%d Texte bei Länge %d geführt, erwartet %d", n, l, urlPrueftexte)
	}
	if melder.n > 10 {
		t.Errorf("%d Fehler insgesamt", melder.n)
	}
}

// TestNameEinmalDekodiertAlphabet (II2, II11, SPEC-115 Nr. 4 und 8 a): jeder Name aus `%`, `2`, `5`, `7`, `4` und `t` bis Länge 7
// (die Prüfgrenze), in der URL-Regel und in RedigiereQuery gegen urlOrakelTrifft. Die zwei Parameter-Mengen führen `t` bzw.
// seine `%XX`-Form als Eintrag; der lange Eintrag hält die Namensgrenze über der Prüfgrenze.
func TestNameEinmalDekodiertAlphabet(t *testing.T) {
	m := model.Marker
	symbole := []string{"%", "2", "5", "7", "4", "t"}
	lang := "refresh_token"
	melder := &urlMelder{t: t}
	// treffer je Menge: bei `t` der Name `t` und die `%XX`-Formen von `t` und `T`, bei der `%XX`-Form allein ihre zweite Kodierung.
	for _, tc := range []struct {
		parameter []string
		treffer   int64
	}{{[]string{"t", lang}, 3}, {[]string{pct('t', hexGross), lang}, 1}} {
		regel := model.URLRegel(tc.parameter)
		var treffer atomic.Int64
		n := urlWoerter(symbole, 7, func(name string) {
			ist := urlOrakelTrifft(name, tc.parameter)
			soll, sollQuery := "?"+name+"=v", name+"=v"
			if ist {
				treffer.Add(1)
				soll, sollQuery = "?"+name+"="+m, name+"="+m
			}
			if got, g := regel("?"+name+"=v", false); got != soll || g != ist {
				melder.melde("URL %q %q: %q %v, erwartet %q %v", tc.parameter, name, got, g, soll, ist)
			}
			if got, g := model.RedigiereQuery(name+"=v", tc.parameter); got != sollQuery || g != ist {
				melder.melde("Query %q %q: %q %v, erwartet %q %v", tc.parameter, name, got, g, sollQuery, ist)
			}
		})
		if n != urlAnzahl(6, 7) || n != 335923 {
			t.Errorf("%d Namen geführt, erwartet 335923", n)
		}
		if treffer.Load() != tc.treffer {
			t.Errorf("%q: %d Treffer, erwartet %d", tc.parameter, treffer.Load(), tc.treffer)
		}
	}
	if melder.n > 10 {
		t.Errorf("%d Fehler insgesamt", melder.n)
	}
}

// TestNameEinmalDekodiert (II2, II11, SPEC-115 Nr. 4 und 8 a): der gelistete Name `token`, an jeder seiner Stellen und ganz
// kodiert, trifft einmal kodiert und zwei- oder dreimal kodiert nie, hinter `?`, `&` und `#` in jedem URL-Header und als
// Schlüssel der Query. Die zweite Schicht kodiert das `%` allein oder dazu eine oder beide Hex-Ziffern.
func TestNameEinmalDekodiert(t *testing.T) {
	// Der lange Eintrag hält jede Eingabe unter der Namensgrenze von Nr. 8 d.
	parameter := []string{"token", strings.Repeat("x", 40)}
	prozent := pct('%', hexGross)
	type form struct {
		tiefe int
		bilde func(c byte, ziffern string) string
	}
	formen := []form{
		{1, pct},
		{3, func(c byte, z string) string { return prozent + prozent[1:] + pct(c, z)[1:] }},
	}
	for maske := range 4 {
		formen = append(formen, form{2, func(c byte, z string) string {
			out, ziffern := prozent, pct(c, z)[1:]
			for i := range 2 {
				if maske&(1<<i) != 0 {
					out += pct(ziffern[i], hexGross)
				} else {
					out += ziffern[i : i+1]
				}
			}
			return out
		}})
	}
	const name = "token"
	namen, faelle := 0, 0
	// stelle ist die kodierte Stelle des Namens, len(name) steht für alle Stellen.
	for stelle := range len(name) + 1 {
		for _, ziffern := range []string{hexGross, hexKlein} {
			for _, f := range formen {
				var b strings.Builder
				for i := range len(name) {
					if stelle == i || stelle == len(name) {
						b.WriteString(f.bilde(name[i], ziffern))
					} else {
						b.WriteByte(name[i])
					}
				}
				kodiert, ist := b.String(), f.tiefe == 1
				namen++
				if len(kodiert) > 3*40 {
					t.Fatalf("%q liegt über der Namensgrenze", kodiert)
				}
				wert := "v"
				if ist {
					wert = model.Marker
				}
				if got, g := model.RedigiereQuery(kodiert+"=v", parameter); got != kodiert+"="+wert || g != ist {
					t.Errorf("Query Tiefe %d %q: %q %v", f.tiefe, kodiert, got, g)
				}
				for header := range urlHeaderNamen() {
					for _, anfang := range []string{"?", "&", "#"} {
						faelle++
						in, soll := "/p"+anfang+kodiert+"=v", "/p"+anfang+kodiert+"="+wert
						got := model.RedigiereHeader(hmap{header: {in}}, nil, parameter)[http.CanonicalHeaderKey(header)]
						if !reflect.DeepEqual(got, []string{soll}) {
							t.Errorf("%s Tiefe %d: %q, erwartet %q", header, f.tiefe, got, soll)
						}
					}
				}
			}
		}
	}
	if namen != 6*2*6 || faelle != 6*2*6*8*3 {
		t.Errorf("%d Namen, %d Header-Fälle; erwartet 72 und 1728", namen, faelle)
	}
}

// TestURLRegelBenutzerangabe (II3, SPEC-115 Nr. 8 b und f): jede Zeile der Beispiele und die Grenzformen.
func TestURLRegelBenutzerangabe(t *testing.T) {
	m := model.Marker
	p := []string{"password", "token"}
	beispiele := []urlFall{
		{"http://app.example&password=p@ssw0rd", "http://" + m, true},
		{"//u&token=x@h&a=1", "//" + m + "&a=1", true},
		{"//u&token=x&y@h", "//h", true},
		{"?token=a//b&u@h", "?token=" + m + "&u@h", true},
		{"////u:pw@h", "////h", true},
		{"//a@/b@c", "///c", true},
		{"file:///x@y/z", "file:///y/z", true},
		{"?x//u@y=v", "?x//y=v", true},
		{"//u&token=a/b@c&d", "//" + m + "&d", true},
	}
	urlFaelle(t, p, false, beispiele)
	// Keine Zeile trägt einen Begrenzer: im Profil eingebettet gilt dasselbe Ergebnis.
	urlFaelle(t, p, true, beispiele)
	urlFaelle(t, []string{"password", "token", "a@b"}, false, []urlFall{{"//h&a@b=v", "//b=" + m, true}})
	if len(beispiele)+1 != 10 {
		t.Errorf("%d Beispiele, Nr. 8 f führt 10", len(beispiele)+1)
	}
	faelle := []urlFall{
		{"http://u:pw@h/p", "http://h/p", true},
		{"//u:pw@h/p", "//h/p", true},
		{"//u@h", "//h", true},
		{"//@h", "//h", true},
		{"//u@", "//", true},
		{"//a@b@h", "//h", true},
		{"//a@b@h?x@y", "//h?x@y", true},
		{"//a&b=c@h", "//h", true},
		{"//u#f@g", "//u#f@g", false},
		{"//u?q@g", "//u?q@g", false},
		{"//u/p@g", "//u/p@g", false},
		{"//h/p", "//h/p", false},
		{"//h", "//h", false},
		{"/u@h", "/u@h", false},
		{"u@h", "u@h", false},
		{"/p//u@h/q", "/p//h/q", true},
		{"///u:pw@h", "///h", true},
		{"//u@h//v@w", "//h//w", true},
		{"x//u@h?y=//v@w", "x//h?y=//w", true},
		{"mailto:u@h", "mailto:u@h", false},
		{"//u&token=x&a=1", "//u&token=" + m + "&a=1", true},
		{"//u&token=x@h&token=y", "//" + m + "&token=" + m, true},
		{"//u&token=x@h&a@w", "//w", true},
		{"//u&token=x@h&token=y@w", "//" + m, true},
		{"//u&token=x@h/p", "//" + m, true},
		{"//u&token=x@h?q", "//" + m, true},
		{"//u&token=x@h#f", "//" + m + "#f", true},
		// Ein `/` oder `?` in einem Wert beendet die Autorität nicht: sie reicht über den Wert hinweg.
		{"//u&token=a/b@c&d@e", "//e", true},
		{"//u&token=a?b@c&d@e", "//e", true},
		{"//u&token=a/b&d@e", "//e", true},
		{"//u&token=a/b", "//u&token=" + m, true},
		{"//&token=/&@", "//", true},
		{"//u&token=//v@w/x", "//" + m, true},
		{"//" + m + "&token=" + m, "//" + m + "&token=" + m, false},
		{"//u&token=" + m + "@h", "//" + m, true},
		{"//u&token=@h", "//" + m, true},
		{"//u@h&token=" + m, "//h&token=" + m, true},
		// Zwei Autoritäten nacheinander mit Marker in der ersten: die zweite trägt keinen.
		{"//u&token=x@h&a/p//v", "//" + m + "&a/p//v", true},
		// Eine Adresse ohne Pfad im Wert eines Namens außerhalb der Liste: sie entfällt bis zum `@` eines folgenden Parameters.
		{"?redirect_uri=https://app.example&login_hint=user@corp.example", "?redirect_uri=https://corp.example", true},
	}
	for _, eingebettet := range []bool{false, true} {
		urlFaelle(t, p, eingebettet, faelle)
	}
	// Der vorgemerkte Marker endet mit seiner Autorität, gleich wodurch sie endet: `/`, `?`, `#`, die Grenze von Nr. 8 d und im
	// Profil eingebettet jeder Begrenzer; die folgende Autorität ohne `@` trägt keinen.
	n := 0
	for _, eingebettet := range []bool{false, true} {
		enden := []string{"/", "?", "#", strings.Repeat("a", 4096)}
		for i := range 256 {
			if urlOrakelBegrenzer(byte(i), eingebettet) {
				enden = append(enden, string([]byte{byte(i)}))
			}
		}
		for _, ende := range enden {
			n++
			rest := "&a" + ende + "p//v"
			urlFaelle(t, p, eingebettet, []urlFall{{"//u&token=x@h" + rest, "//" + m + rest, true}})
		}
	}
	if n != 4+4+37 {
		t.Errorf("%d Enden der ersten Autorität, erwartet 45", n)
	}
}

// TestURLRegelGrenzen (II4, SPEC-115 Nr. 8 d): der Abschnitt von 4096 Bytes, die nicht gezählten Werte, das zuvor entfernte `@`
// und die Länge eines Namens.
func TestURLRegelGrenzen(t *testing.T) {
	m := model.Marker
	a := func(n int) string { return strings.Repeat("a", n) }
	x := strings.Repeat("x", 5000)
	p := []string{"t", "token"}
	faelle := []urlFall{
		{"//" + a(4095) + "@h", "//h", true},
		{"//" + a(4096) + "@h", "//h", true},
		{"//" + a(4097) + "@h", "//" + a(4097) + "@h", false},
		{"//" + a(9000) + "@h", "//" + a(9000) + "@h", false},
		{"//" + a(4096) + "@h/p//u@w", "//h/p//w", true},
		{"//" + a(4097) + "@h/p//u@w", "//" + a(4097) + "@h/p//w", true},
		// Nach einem `@` beginnt der Abschnitt neu.
		{"//u@" + a(4096) + "@h", "//h", true},
		{"//u@" + a(4097) + "@h", "//" + a(4097) + "@h", true},
		{"//" + a(4096) + "@" + a(4096) + "@h", "//h", true},
		// Bytes ersetzter Werte zählen nicht.
		{"//h&token=" + x + "&b@y", "//y", true},
		{"//h&token=" + x + "@y", "//" + m, true},
		// Der Name und das `=` zählen: mit 4096 gezählten Bytes entfällt der Abschnitt, mit 4097 am `=` nicht; der Wert wird
		// auch dann ersetzt.
		{"//" + a(4089) + "&token=" + x + "@y", "//" + m, true},
		{"//" + a(4090) + "&token=" + x + "@y", "//" + a(4090) + "&token=" + m, true},
		{"//" + a(4089) + "&token=v@y", "//" + m, true},
		{"//" + a(4090) + "&token=v@y", "//" + a(4090) + "&token=" + m, true},
		{"//" + a(4088) + "&token=" + x + "&@y", "//y", true},
		{"//" + a(4089) + "&token=" + x + "&@y", "//" + a(4089) + "&token=" + m + "&@y", true},
		// Was bis zu einem davor gelesenen `@` entfällt, bleibt entfallen, samt Marker; die Parameter wirken weiter.
		{"//u&token=x@h&" + a(5000) + "@w", "//" + m + "&" + a(5000) + "@w", true},
		{"//u@" + a(5000) + "@w", "//" + a(5000) + "@w", true},
		{"//" + a(5000) + "&token=v", "//" + a(5000) + "&token=" + m, true},
	}
	for _, eingebettet := range []bool{false, true} {
		urlFaelle(t, p, eingebettet, faelle)
	}
	// Ein Name trifft bis zum Dreifachen des längsten Eintrags, vollständig kodiert; ein Byte mehr trifft nie.
	lang := "refresh_token"
	kodiert := pctAlle(lang, hexGross)
	if len(kodiert) != 3*len(lang) {
		t.Fatalf("Kodierung hat %d Bytes", len(kodiert))
	}
	urlFaelle(t, []string{"t", lang, "sig"}, false, []urlFall{
		{"?" + kodiert + "=v", "?" + kodiert + "=" + m, true},
		{"?" + kodiert + "x=v", "?" + kodiert + "x=v", false},
		{"?" + kodiert + "xy=v", "?" + kodiert + "xy=v", false},
		{"?" + a(5000) + "=v&t=w", "?" + a(5000) + "=v&t=" + m, true},
		{"?" + lang + "=v", "?" + lang + "=" + m, true},
	})
	urlFaelle(t, nil, false, []urlFall{
		{"?=v&t=w", "?=v&t=w", false},
		{"//u:pw@h?t=w", "//h?t=w", true},
	})
}

// urlHeaderNamen sind die acht URL-Header mit ihrem Profil (SPEC-115 Nr. 3), als Literal.
func urlHeaderNamen() map[string]bool {
	return map[string]bool{"Location": false, "Content-Location": false, "Link": true, "Refresh": true, "OData-EntityId": false,
		"OData-Location": false, "Referer": false, "X-Original-URL": false}
}

// TestURLRegelProfile (II5, SPEC-115 Nr. 8 c): jedes der 256 Bytes als Ende von Wert und Autorität in jedem der acht Header, und
// die Begrenzer des Profils eingebettet an Name, Autorität und Textanfang.
func TestURLRegelProfile(t *testing.T) {
	m := model.Marker
	p := []string{"token"}
	n, begrenzer := 0, 0
	for i := range 256 {
		c := string([]byte{byte(i)})
		ist := i <= 0x20 || i == 0x7f || c == `"` || c == "<" || c == ">"
		if ist {
			begrenzer++
		}
		for name, eingebettet := range urlHeaderNamen() {
			n++
			endet := c == "&" || c == "#" || eingebettet && ist
			wert := "/p?token=" + m
			if endet {
				wert = "/p?token=" + m + c + "b"
			}
			angabe := "//h"
			if c == "/" || c == "?" || c == "#" || eingebettet && ist {
				angabe = "//u" + c + "@h"
			}
			for in, soll := range map[string]string{"/p?token=a" + c + "b": wert, "//u" + c + "@h": angabe} {
				got := model.RedigiereHeader(hmap{name: {in}}, nil, p)[http.CanonicalHeaderKey(name)]
				if !reflect.DeepEqual(got, []string{soll}) {
					t.Errorf("%s Byte %#02x %q: %q, erwartet %q", name, i, in, got, soll)
				}
			}
		}
	}
	if n != 256*8 || begrenzer != 37 {
		t.Errorf("%d Fälle, %d Begrenzer; erwartet 2048 und 37", n, begrenzer)
	}
	// Ein Begrenzer verwirft einen Namen; danach folgen Anfang und `//` wie am Textbeginn.
	for i := range 256 {
		if !urlOrakelBegrenzer(byte(i), true) {
			continue
		}
		d := string([]byte{byte(i)})
		urlFaelle(t, p, true, []urlFall{
			{"?" + d + "token=a", "?" + d + "token=a", false},
			{"x" + d + "?token=1" + d + "//u@h", "x" + d + "?token=" + m + d + "//h", true},
			{"//u@h" + d + "v@w", "//h" + d + "v@w", true},
			{"/" + d + "/u@h", "/" + d + "/u@h", false},
		})
		urlFaelle(t, p, false, []urlFall{{"x" + d + "?token=1" + d + "//u@h", "x" + d + "?token=" + m, true}})
	}
	for _, d := range []string{`"`, "<", ">"} {
		name := "a" + d + "b"
		urlFaelle(t, []string{name}, false, []urlFall{{"?" + name + "=1", "?" + name + "=" + m, true}})
		urlFaelle(t, []string{name}, true, []urlFall{{"?" + name + "=1", "?" + name + "=1", false}})
	}
	for _, tc := range []struct{ name, in, soll string }{
		{"Link", `<http://u:p@h/a?token=1>; rel="next", <//v@h?x=2&token=3#token=4>; rel="prev"`,
			`<http://h/a?token=` + m + `>; rel="next", <//h?x=2&token=` + m + `#token=` + m + `>; rel="prev"`},
		{"Refresh", "0; url=http://u:p@h/?token=1", "0; url=http://h/?token=" + m},
		{"Refresh", "0; url=https://host.example/?token=abc def", "0; url=https://host.example/?token=" + m + " def"},
		{"Refresh", "0; url=https://name:pass wort@host.example/", "0; url=https://name:pass wort@host.example/"},
		{"Location", "http://u:p@h/a b?token=1 2&x=3", "http://h/a b?token=" + m + "&x=3"},
	} {
		got := model.RedigiereHeader(hmap{tc.name: {tc.in}}, nil, p)[tc.name]
		if !reflect.DeepEqual(got, []string{tc.soll}) {
			t.Errorf("%s: %q, erwartet %q", tc.name, got, tc.soll)
		}
	}
}

// TestURLRegelWiederholung (II7, SPEC-115 Nr. 8 e): über dieselben Texte liefert die zweite Anwendung dasselbe ohne Änderung, und
// ohne Änderungsmeldung ist das Ergebnis der Eingabetext.
func TestURLRegelWiederholung(t *testing.T) {
	n := 0
	melder := &urlMelder{t: t}
	for _, reihe := range urlReihen() {
		for _, menge := range urlMengen() {
			regel := model.URLRegel(menge)
			n += urlWoerter(reihe.symbole, reihe.laenge, func(s string) {
				eins, geaendert := regel(s, reihe.eingebettet)
				if !geaendert && eins != s {
					melder.melde("%s %v %q: ohne Meldung geändert zu %q", reihe.name, menge, s, eins)
				}
				if zwei, nochmal := regel(eins, reihe.eingebettet); zwei != eins || nochmal {
					melder.melde("%s %v %q: %q, zweite Anwendung %q %v", reihe.name, menge, s, eins, zwei, nochmal)
				}
			})
		}
	}
	urlZaehle(t, n, melder)
}

// standardURLParameter sind die Ausgangswerte von REDACT_QUERY_PARAMS (SPEC-084).
func standardURLParameter() []string {
	return []string{"access_token", "token", "api_key", "apikey", "key", "sig", "signature", "code", "client_secret", "password",
		"passwd", "secret", "refresh_token"}
}

// fragmentAnfaenge sind die Anfänge, ohne die ein Name hinter `#` zusätzlich verglichen wird (SPEC-115 Nr. 8 a).
func fragmentAnfaenge() []string { return []string{"!", "/", "!/"} }

// TestURLRegelFragmentRouting (SPEC-115 Nr. 8 a, LH-QA-04, LH-FA-14): die Beispiele des Vertrags und jeder gelistete Name hinter
// jedem Anfang in beiden Profilen und in jedem URL-Header; Ende und Ersatz des Werts wie sonst.
func TestURLRegelFragmentRouting(t *testing.T) {
	m := model.Marker
	p := standardURLParameter()
	beispiele := []urlFall{
		{"https://h/cb#/access_token=abc", "https://h/cb#/access_token=" + m, true},
		{"#!access_token=abc", "#!access_token=" + m, true},
		{"#!/access_token=abc&x=1", "#!/access_token=" + m + "&x=1", true},
		{"/p?x=1&/token=abc", "/p?x=1&/token=abc", false},
		{"#//access_token=abc", "#//access_token=abc", false},
		{"#/route/access_token=abc", "#/route/access_token=abc", false},
		{"#" + pct('/', hexGross) + "access_token=abc", "#" + pct('/', hexGross) + "access_token=abc", false},
		{"#//x@access_token=abc", "#//access_token=abc", true},
	}
	if len(beispiele) != 8 {
		t.Fatalf("%d Beispiele, Nr. 8 a führt 8", len(beispiele))
	}
	faelle := []urlFall{
		// Ein leerer Wert wird Marker, der Marker bleibt ohne Meldung; ohne `=` ändert sich nichts.
		{"#!/token=", "#!/token=" + m, true},
		{"#/token=" + m, "#/token=" + m, false},
		{"#/token", "#/token", false},
		{"#!/token&x=1", "#!/token&x=1", false},
		// Der Wert endet vor `&` und `#`, nicht an `;`, `?` oder `/`.
		{"#/token=a;b?c/d#!token=e", "#/token=" + m + "#!token=" + m, true},
		// `#` setzt keine Ausnahme: der Name hinter `;` wird auch hinter `#/$filter` verglichen.
		{"#/$filter=x;token=v", "#/$filter=x;token=" + m, true},
		{"#!$search=x;token=v", "#!$search=x;token=" + m, true},
		{"#!/$apply=x;token=v", "#!/$apply=x;token=" + m, true},
		// Der Name hinter `#` bleibt es auch hinter einem früheren `?`.
		{"?a=1#!/token=v", "?a=1#!/token=" + m, true},
	}
	urlFaelle(t, p, false, append(beispiele, faelle...))
	urlFaelle(t, p, true, append(beispiele, faelle...))
	n := 0
	for _, anfang := range fragmentAnfaenge() {
		for _, name := range p {
			for _, eingebettet := range []bool{false, true} {
				for _, schreib := range []string{name, strings.ToUpper(name), pctAlle(name[:1], hexGross) + name[1:]} {
					for _, davor := range []string{"", "https://h/cb", "?x=1"} {
						n++
						vor := davor + "#" + anfang + schreib + "="
						urlFaelle(t, p, eingebettet, []urlFall{{vor + "v&x=1", vor + m + "&x=1", true}})
					}
				}
			}
		}
		in, soll := "https://h/cb#"+anfang+"access_token=v", "https://h/cb#"+anfang+"access_token="+m
		for kopf := range urlHeaderNamen() {
			got := model.RedigiereHeader(hmap{kopf: {in}}, nil, p)[http.CanonicalHeaderKey(kopf)]
			if !reflect.DeepEqual(got, []string{soll}) {
				t.Errorf("%s %q: %q", kopf, in, got)
			}
		}
		// In `raw_query` gilt die Regel nicht.
		for _, roh := range []string{anfang + "token=v", "a#" + anfang + "token=v"} {
			if got, geaendert := model.RedigiereQuery(roh, p); got != roh || geaendert {
				t.Errorf("RedigiereQuery %q: %q %v", roh, got, geaendert)
			}
		}
	}
	if n != 3*13*2*3*3 {
		t.Errorf("%d Fälle, erwartet 702", n)
	}
}

// TestURLRegelFragmentRoutingGrenzen (SPEC-115 Nr. 8 a, b und e): genau ein `!`, dann ein `/`. Die Grenzformen, und jede Folge
// der Bausteine bis urlPrueflaenge-1 (die Prüfgrenze) in beiden Profilen und mit zwei Parameter-Mengen gegen das Orakel, jedes
// Ergebnis zweimal angewandt. Die zweite Menge führt Einträge, die mit `/` und `!` beginnen.
func TestURLRegelFragmentRoutingGrenzen(t *testing.T) {
	m := model.Marker
	p := []string{"token"}
	// Je Form bleibt der Text, in beiden Profilen.
	gleich := []string{
		"#//token=v", "#!!token=v", "#/!token=v", "#/pfad/token=v", "#!//token=v", "#!/!token=v", "#!!/token=v", "#///token=v",
		"#" + pct('!', hexGross) + "token=v", "#" + pct('/', hexKlein) + "token=v", "#!" + pct('/', hexGross) + "token=v",
		"#" + pct('!', hexGross) + "/token=v",
		// `!` und `/` hinter `?`, `&` oder `;` zählen nicht, auch hinter einem `#`.
		"?!token=v", "?/token=v", "?!/token=v", "&!token=v", "&/token=v", "&!/token=v", ";!token=v", "#x;/token=v", "#x;!token=v",
		"#a?/token=v", "#a?!token=v", "#a&!/token=v", "?#x?/token=v",
		// Ein leerer Rest trifft nie.
		"#/=v", "#!=v", "#!/=v", "#=v",
	}
	for _, eingebettet := range []bool{false, true} {
		for _, in := range gleich {
			urlFaelle(t, p, eingebettet, []urlFall{{in, in, false}})
		}
		urlFaelle(t, p, eingebettet, []urlFall{
			{"?a#!token=v", "?a#!token=" + m, true},
			{"#//x@token=v", "#//token=v", true},
			{"#!//x@token=v", "#!//token=v", true},
		})
	}
	// Ein Begrenzer verwirft den Namen samt seinem Anfang.
	urlFaelle(t, p, true, []urlFall{{"# !token=v", "# !token=v", false}, {"#! token=v", "#! token=v", false}})
	n := 0
	melder := &urlMelder{t: t}
	for _, eingebettet := range []bool{false, true} {
		symbole := []string{"#", "!", "/", "//", "=", "t", "@", "?", "&", ";"}
		if eingebettet {
			symbole = append(symbole, " ")
		}
		for _, menge := range [][]string{{"t"}, {"t", "/t", "!t"}} {
			regel := model.URLRegel(menge)
			n += urlWoerter(symbole, urlPrueflaenge-1, func(s string) {
				got, geaendert := regel(s, eingebettet)
				if soll, g := urlOrakel(s, menge, eingebettet); got != soll || geaendert != g {
					melder.melde("%v %v %q: %q %v, erwartet %q %v", eingebettet, menge, s, got, geaendert, soll, g)
				}
				if zwei, nochmal := regel(got, eingebettet); zwei != got || nochmal {
					melder.melde("%v %v %q: %q, zweite Anwendung %q %v", eingebettet, menge, s, got, zwei, nochmal)
				}
			})
		}
	}
	if n != 2*(urlAnzahl(10, urlPrueflaenge-1)+urlAnzahl(11, urlPrueflaenge-1)) || n != urlFragmentTexte {
		t.Errorf("%d Texte geführt, erwartet %d", n, urlFragmentTexte)
	}
	if melder.n > 10 {
		t.Errorf("%d Fehler insgesamt", melder.n)
	}
}

// TestURLRegelFragmentRoutingEigenerName (SPEC-115 Nr. 8 a): ein konfigurierter Name, der mit `/` oder `!` beginnt, wird
// samt diesem Anfang wie bisher verglichen; der zusätzliche Vergleich nimmt höchstens ein `!` und danach ein `/` weg.
func TestURLRegelFragmentRoutingEigenerName(t *testing.T) {
	m := model.Marker
	n := 0
	for _, name := range []string{"/t", "!t", "!/t", "/!t", "!!t"} {
		for _, eingebettet := range []bool{false, true} {
			n++
			urlFaelle(t, []string{name}, eingebettet, []urlFall{
				{"#" + name + "=v", "#" + name + "=" + m, true},
				{"?" + name + "=v", "?" + name + "=" + m, true},
			})
		}
	}
	if n != 10 {
		t.Errorf("%d Fälle", n)
	}
	urlFaelle(t, []string{"/t"}, false, []urlFall{
		{"#!/t=v", "#!/t=v", false},
		{"#//t=v", "#//t=v", false},
		{"#!//t=v", "#!//t=v", false},
		{"#/t=v", "#/t=" + m, true},
	})
	// Ein `!` weniger ist der Rest, auch wenn er wieder mit `!` beginnt.
	urlFaelle(t, []string{"!t"}, false, []urlFall{
		{"#!!t=v", "#!!t=" + m, true},
		{"#!/!t=v", "#!/!t=" + m, true},
		{"#!!!t=v", "#!!!t=v", false},
	})
}

// TestURLRegelFragmentRoutingUnmittelbar (SPEC-115 Nr. 4, 8 a und Ungeprüft, LH-QA-04, LH-FA-14): hinter `#` trifft der Name
// unmittelbar hinter `#`, `#!`, `#/` und `#!/`; steht anderes davor, bleibt der Text. Mit `?`, `&`, `;` oder `#` unmittelbar vor
// dem Namen wird er ersetzt. Geführt werden die Formen, die das Handbuch nennt, und jedes Zwischenstück bis vier der sieben
// Bausteine (die Prüfgrenze), in beiden Profilen.
func TestURLRegelFragmentRoutingUnmittelbar(t *testing.T) {
	regel := model.URLRegel([]string{"access_token"})
	melder := &urlMelder{t: t}
	pruefe := func(text string, ersetzt bool) {
		soll := text
		if ersetzt {
			soll = strings.TrimSuffix(text, "v") + model.Marker
		}
		for _, eingebettet := range []bool{false, true} {
			if got, geaendert := regel(text, eingebettet); got != soll || geaendert != ersetzt {
				melder.melde("%q (eingebettet %v): %q %v, erwartet %q %v", text, eingebettet, got, geaendert, soll, ersetzt)
			}
		}
	}
	for _, vor := range []string{
		"#!/seite/", "#seite/", "#/seite/", "#//", "#!//", "#!/!", "#!!", "#/!",
		"#" + pct('/', hexGross), "#" + pct('!', hexGross), "#!/seite/mehr/", "#/seite", "#a=1/",
	} {
		pruefe("https://h.example/app"+vor+"access_token=v", false)
	}
	for _, vor := range []string{"#!/seite?", "#!/seite&", "#!/seite;", "#!/seite#", "#a=1&"} {
		pruefe("https://h.example/app"+vor+"access_token=v", true)
	}
	symbole := []string{"!", "/", "s", "=", pct('!', hexGross), pct('/', hexKlein), `\`}
	n := urlWoerter(symbole, 4, func(zwischen string) {
		pruefe("#"+zwischen+"access_token=v", slices.Contains([]string{"", "!", "/", "!/"}, zwischen))
		for _, trenner := range []string{"?", "&", ";", "#"} {
			pruefe("#"+zwischen+trenner+"access_token=v", true)
		}
	})
	if n != 2801 {
		t.Errorf("%d Zwischenstücke, erwartet 2801", n)
	}
	if melder.n > 10 {
		t.Errorf("%d Fehler insgesamt", melder.n)
	}
}

// TestURLRegelFragmentRoutingLaenge (SPEC-115 Nr. 8 a und d): die Grenze eines Namens gilt für den Rest hinter dem Anfang. Ein
// ganz `%XX`-kodierter Eintrag an der Grenze trifft hinter jedem Anfang, ein längerer Rest nie.
func TestURLRegelFragmentRoutingLaenge(t *testing.T) {
	m := model.Marker
	p := []string{"t", "refresh_token", "sig"}
	kodiert := pctAlle("refresh_token", hexGross)
	if len(kodiert) != 3*len("refresh_token") {
		t.Fatalf("Kodierung hat %d Bytes", len(kodiert))
	}
	n := 0
	for _, anfang := range append(fragmentAnfaenge(), "") {
		vor := "#" + anfang
		for _, eingebettet := range []bool{false, true} {
			urlFaelle(t, p, eingebettet, []urlFall{
				{vor + kodiert + "=v", vor + kodiert + "=" + m, true},
				{vor + "refresh_token=v", vor + "refresh_token=" + m, true},
			})
			for _, mehr := range []string{"x", "xy", "xyz", "xyzw", strings.Repeat("a", 5000)} {
				n++
				in := vor + kodiert + mehr + "=v"
				urlFaelle(t, p, eingebettet, []urlFall{{in, in, false}})
			}
			// Hinter einem zu langen Namen wirkt der nächste.
			lang := vor + strings.Repeat("a", 5000) + "=v"
			urlFaelle(t, p, eingebettet, []urlFall{{lang + "&t=w", lang + "&t=" + m, true}})
		}
	}
	if n != 4*2*5 {
		t.Errorf("%d Fälle über der Grenze", n)
	}
}

// TestRedigiereHeaderURLHeader (II1, SPEC-115 Nr. 3): jeder der acht Namen in drei Schreibweisen, jeder Wert für sich; ein anderer
// Header bleibt. Die Werte erzeugt keine ältere Regel: Benutzerangabe, Fragment und ein Name außerhalb der Query.
func TestRedigiereHeaderURLHeader(t *testing.T) {
	m := model.Marker
	p := []string{"token", "api_key"}
	in := []string{"http://u:" + geheimnis + "@h/p?token=" + geheimnis + "#api_key=" + geheimnis, "//u", "x@h", "//v@w"}
	soll := []string{"http://h/p?token=" + m + "#api_key=" + m, "//u", "x@h", "//w"}
	n := 0
	for name := range urlHeaderNamen() {
		for _, schreib := range []string{name, strings.ToUpper(name), strings.ToLower(name)} {
			n++
			got := model.RedigiereHeader(hmap{schreib: slices.Clone(in)}, standardNamen(), p)
			if len(got) != 1 || !reflect.DeepEqual(got[http.CanonicalHeaderKey(name)], soll) {
				t.Errorf("%s: %q, erwartet %q", schreib, got, soll)
			}
		}
	}
	if n != 24 {
		t.Errorf("%d Fälle, erwartet 8 Namen × 3 Schreibweisen", n)
	}
	// Leerzeichen am Ende ändern den Vergleich, nicht den Namen (Nr. 2).
	if got := model.RedigiereHeader(hmap{"Location ": slices.Clone(in)}, standardNamen(), p); !reflect.DeepEqual(got, hmap{"Location ": soll}) {
		t.Errorf("Location mit Leerzeichen: %q", got)
	}
	for _, name := range []string{"Origin", "Referrer", "Locations", "Link-Template", "X-Rewrite-Url", "Content-Base", "Destination"} {
		h := hmap{name: slices.Clone(in)}
		if got := model.RedigiereHeader(h, standardNamen(), p); !reflect.DeepEqual(got, h) {
			t.Errorf("%q wird untersucht: %q", name, got)
		}
	}
}

// TestRedigiereHeaderVorrang (II6, SPEC-115 Nr. 3 und 5): ein Name aus REDACT_HEADERS trägt allein den Marker; ein von der Regel
// geänderter URL-Header ist nicht redigiert und bleibt in der Auslieferung.
func TestRedigiereHeaderVorrang(t *testing.T) {
	p := []string{"token"}
	in := "//u@h/?token=1"
	for name := range urlHeaderNamen() {
		h := hmap{name: {in, "x"}}
		key := http.CanonicalHeaderKey(name)
		got := model.RedigiereHeader(h, append(standardNamen(), strings.ToUpper(name)), p)
		if !reflect.DeepEqual(got, hmap{key: {model.Marker}}) {
			t.Errorf("%s gelistet: %q", name, got)
		}
		got = model.RedigiereHeader(h, standardNamen(), p)
		if aus := model.OhneRedigierte(got); !reflect.DeepEqual(aus, got) || len(aus[key]) != 2 || aus[key][0] != "//h/?token="+model.Marker {
			t.Errorf("%s geändert: %q ausgeliefert %q", name, got, aus)
		}
	}
}
