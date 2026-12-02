package model_test

import (
	"bytes"
	"errors"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// Die URL-Regel in Strings eines Bodys und im Text eines `$value` (SPEC-118 Nr. 13, SPEC-115 Nr. 4 und 8, LH-QA-04, LH-FA-14).
// Jede Escape-Folge der Fixtures entsteht aus Bytewerten (AGENTS.md §3.18).

// uEsc ist die Escape-Schreibweise `\uXXXX` eines Zeichens der BMP, aus Bytewerten gebildet.
func uEsc(c rune, ziffern string) string {
	return string([]byte{0x5c, 'u', ziffern[c>>12&0xf], ziffern[c>>8&0xf], ziffern[c>>4&0xf], ziffern[c&0xf]})
}

// bsl ist der Backslash gefolgt von c: eine kurze Escape-Folge.
func bsl(c byte) string { return string([]byte{0x5c, c}) }

// uAlle schreibt jedes Byte eines ASCII-Texts als `\uXXXX`.
func uAlle(s string) string {
	var b strings.Builder
	for i := range len(s) {
		b.WriteString(uEsc(rune(s[i]), hexKlein))
	}
	return b.String()
}

// jsonFormen sind die Formen, in denen ein ASCII-Zeichen in einem JSON-String stehen darf: roh, kurz und `\uXXXX` in beiden
// Schreibweisen der Ziffern.
func jsonFormen(c byte) []string {
	var out []string
	if c >= 0x20 && c != '"' && c != 0x5c {
		out = append(out, string([]byte{c}))
	}
	kurzformen := map[byte]byte{'"': '"', 0x5c: 0x5c, '/': '/', 0x08: 'b', 0x0c: 'f', 0x0a: 'n', 0x0d: 'r', 0x09: 't'}
	if k, ok := kurzformen[c]; ok {
		out = append(out, bsl(k))
	}
	return append(out, uEsc(rune(c), hexKlein), uEsc(rune(c), hexGross))
}

// jsonInhalt ist ein ASCII-Text als Inhalt eines JSON-Strings: `"`, `\` und Steuerzeichen als Escape.
func jsonInhalt(s string) string {
	var b strings.Builder
	for i := range len(s) {
		switch c := s[i]; {
		case c == '"' || c == 0x5c:
			b.WriteString(bsl(c))
		case c < 0x20:
			b.WriteString(uEsc(rune(c), hexKlein))
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

// urlBodyRegeln sind die Ausgangswerte der Pfadmuster mit parameter.
func urlBodyRegeln(t *testing.T, parameter ...string) model.BodyRegeln {
	t.Helper()
	return model.BodyRegeln{Pfade: standardPfade(t), Parameter: parameter, MaxBytes: 16 << 20}
}

// urlString redigiert einen Body, dessen Wurzel der String mit dem Inhalt inhalt ist, und prüft Ausgabe und Status.
func urlString(t *testing.T, regeln model.BodyRegeln, name, inhalt, soll string) {
	t.Helper()
	doc := `"` + inhalt + `"`
	status := model.RedactionApplied
	if inhalt == soll {
		status = model.RedactionNone
	}
	g := redigiere(t, einmal(doc), jsonEingang(), regeln)
	if g.err != nil || g.aus != `"`+soll+`"` || g.status != status {
		t.Errorf("%s %q: %q %q %v, erwartet %q %q", name, doc, g.aus, g.status, g.err, `"`+soll+`"`, status)
	}
}

// TestRedigiereBodyURLStellen (SPEC-118 Nr. 13): jeder Wert-String folgt der URL-Regel, Mitgliedsnamen und ganz ersetzte Strings
// nicht; jeder String ist ein Text für sich. Unter dem Geheimnis-Pfad wird ein Wert ganz ersetzt, nur der Wert einer
// `@`-Annotation folgt allein der URL-Regel (Nr. 12 a).
func TestRedigiereBodyURLStellen(t *testing.T) {
	m := model.Marker
	url, red := "http://u:pw@h/p?token=S3CR3T", "http://h/p?token="+m
	regeln := urlBodyRegeln(t, "token")
	for _, f := range []struct{ name, pfad, in, soll string }{
		{"Mitglied", "", `{"a":"` + url + `"}`, `{"a":"` + red + `"}`},
		{"Element", "", `["` + url + `",1,"` + url + `"]`, `["` + red + `",1,"` + red + `"]`},
		{"Wurzel", "", `"` + url + `"`, `"` + red + `"`},
		{"Annotation", "", `{"@odata.nextLink":"` + url + `"}`, `{"@odata.nextLink":"` + red + `"}`},
		{"tief", "", `{"d":{"results":[{"__next":"` + url + `"}]}}`, `{"d":{"results":[{"__next":"` + red + `"}]}}`},
		{"Name", "", `{"` + url + `":null}`, `{"` + url + `":null}`},
		{"Name und Wert", "", `{"` + url + `":"` + url + `"}`, `{"` + url + `":"` + red + `"}`},
		{"gelisteter Name", "", `{"password":"` + url + `"}`, `{"password":"` + m + `"}`},
		{"Geheimnis-Pfad", "/Users(1)/password", `{"value":"` + url + `"}`, `{"value":"` + m + `"}`},
		{"Annotation unter Geheimnis-Pfad", "/Users(1)/password", `{"@odata.id":"` + url + `","value":"x"}`,
			`{"@odata.id":"` + red + `","value":"` + m + `"}`},
		{"Teilbaum der Annotation", "/Users(1)/password", `{"@x":{"y":["` + url + `"]}}`, `{"@x":{"y":["` + red + `"]}}`},
		{"Autorität endet mit dem String", "", `{"a":"//u","b":"@h"}`, `{"a":"//u","b":"@h"}`},
		{"Name endet mit dem String", "", `{"a":"?token","b":"=x"}`, `{"a":"?token","b":"=x"}`},
		{"Wert endet mit dem String", "", `{"a":"?token=","b":"x"}`, `{"a":"?token=` + m + `","b":"x"}`},
		{"kein ? aus dem String davor", "", `{"a":"?x=1","b":";token=2"}`, `{"a":"?x=1","b":";token=2"}`},
		{"keine Ausnahme aus dem String davor", "", `{"a":"?$filter=","b":"?x;token=1"}`, `{"a":"?$filter=","b":"?x;token=` + m + `"}`},
		{"Slash aus dem String davor", "", `{"a":"x/","b":"/u@h"}`, `{"a":"x/","b":"/u@h"}`},
		{"andere Werte", "", `{"a":12.5,"b":null,"c":true,"d":""}`, `{"a":12.5,"b":null,"c":true,"d":""}`},
	} {
		ein := jsonEingang()
		ein.Pfad = f.pfad
		status := model.RedactionApplied
		if f.in == f.soll {
			status = model.RedactionNone
		}
		g := redigiere(t, einmal(f.in), ein, regeln)
		if g.err != nil || g.aus != f.soll || g.status != status {
			t.Errorf("%s: %q %q %v, erwartet %q %q", f.name, g.aus, g.status, g.err, f.soll, status)
		}
	}
}

// urlRolle ist ein Zeichen in der Rolle, die es in der Regel hat: in und soll bilden Eingabe und Erwartung aus seiner Schreibweise.
type urlRolle struct {
	name string
	z    byte
	in   func(e string) string
	soll func(e string) string
}

// urlRollen sind die Rollen jedes Zeichens der Regel: Anfang, `=`, `/`, `@`, `;`, `%`, die Zeichen eines Namens und eines
// Schlüssels der Ausnahme, jeder Begrenzer und ein Zeichen ohne Rolle.
func urlRollen() []urlRolle {
	m := model.Marker
	um := func(vor, nach string) func(string) string { return func(e string) string { return vor + e + nach } }
	rollen := []urlRolle{
		{"?", '?', um("X", "token=v"), um("X", "token="+m)},
		{"&", '&', um("?a=1", "token=v"), um("?a=1", "token="+m)},
		{"#", '#', um("x", "token=v"), um("x", "token="+m)},
		{"=", '=', um("?token", "v"), um("?token", m)},
		{"erster /", '/', um("", "/u@h"), um("", "/h")},
		{"zweiter /", '/', um("/", "u@h"), um("/", "h")},
		{"@", '@', um("//u", "h"), func(string) string { return "//h" }},
		{";", ';', um("?x", "token=v"), um("?x", "token="+m)},
		{"%", '%', um("?", "74oken=v"), um("?", "74oken="+m)},
		{"ohne Rolle", 'w', um("?token=v", "x&a"), func(string) string { return "?token=" + m + "&a" }},
	}
	for i, name := 0, "token"; i < len(name); i++ {
		vor, nach := "?"+name[:i], name[i+1:]+"="
		rollen = append(rollen, urlRolle{"Name " + name[i:i+1], name[i], um(vor, nach+"v"), um(vor, nach+m)})
	}
	for i, name := 0, "$filter"; i < len(name); i++ {
		f := um("?"+name[:i], name[i+1:]+"=x;token=v")
		rollen = append(rollen, urlRolle{"Ausnahme " + name[i:i+1], name[i], f, f})
	}
	for c := range 256 {
		if c < 0x80 && urlOrakelBegrenzer(byte(c), true) {
			angabe := um("//u", "@h")
			rollen = append(rollen,
				urlRolle{"Begrenzer am Wert", byte(c), um("?token=v", "w"), um("?token="+m, "w")},
				urlRolle{"Begrenzer an der Autorität", byte(c), angabe, angabe})
		}
	}
	return rollen
}

// TestRedigiereBodyURLEscapes (SPEC-118 Nr. 13 a, SPEC-115 Nr. 4 und 8): jedes Zeichen der Regel wirkt roh und in jeder
// Escape-Schreibweise gleich; die Länge eines Namens und die Ausnahme zählen dekodierte Zeichen.
func TestRedigiereBodyURLEscapes(t *testing.T) {
	m := model.Marker
	regeln := urlBodyRegeln(t, "token")
	faelle := 0
	rollen := urlRollen()
	for _, r := range rollen {
		for _, e := range jsonFormen(r.z) {
			faelle++
			urlString(t, regeln, r.name, r.in(e), r.soll(e))
		}
	}
	// 10 Rollen, 5 Zeichen des Namens, 7 des Schlüssels `$filter`, je 2 für jeden der 37 Begrenzer. Schreibweisen: 3 je Zeichen
	// dieser 22 Rollen und 4 für `/` (68), je Rolle eines Begrenzers 2 ohne rohe Form, 3 mit kurzer Form oder roh (2 × 84).
	if len(rollen) != 10+5+7+2*37 || faelle != 68+2*84 {
		t.Errorf("%d Rollen, %d Fälle", len(rollen), faelle)
	}
	// Ein Name ganz in Escape-Schreibweise trifft; seine Rohbytes sind länger als das Dreifache des Eintrags.
	kurz := urlBodyRegeln(t, "t")
	urlString(t, kurz, "Name ganz escapt", "?"+uAlle("t")+"=v", "?"+uAlle("t")+"="+m)
	urlString(t, kurz, "alles escapt", uAlle("?t=v"), uAlle("?t=")+m)
	// Der Schlüssel der Ausnahme wirkt bis zu jedem Byte als %XX (21 Bytes), auch wenn die Parameter kürzer sind.
	for _, name := range []string{"$filter", "$search", "$apply"} {
		kodiert := pctAlle(name, hexGross)
		urlString(t, kurz, "Ausnahme "+name, "?"+kodiert+"=x;t=y", "?"+kodiert+"=x;t=y")
		urlString(t, kurz, "Ausnahme escapt "+name, "?"+uAlle(name)+"=x;t=y", "?"+uAlle(name)+"=x;t=y")
	}
	// Ein Zeichen jenseits von ASCII, ein Surrogat-Paar und ein einzelnes Surrogat sind keine Zeichen der Regel.
	for _, e := range []string{uEsc(0xe9, hexKlein), uEsc(0x20ac, hexKlein), uEsc(0xd83d, hexKlein) + uEsc(0xde00, hexKlein),
		uEsc(0xd800, hexGross), zeichenE, zeichenEu, zeichenSm, uEsc(0x2f00, hexKlein), uEsc(0x012f, hexKlein)} {
		urlString(t, regeln, "Wert", "?token=a"+e+"b&c", "?token="+m+"&c")
		urlString(t, regeln, "Name", "?tok"+e+"en=a", "?tok"+e+"en=a")
		urlString(t, regeln, "Autorität", "//u"+e+"v@h", "//h")
		urlString(t, regeln, "Slash", e+"/u@h", e+"/u@h")
	}
}

// urlStrom führt eine Menge von Texten als Elemente eines Arrays: jeder Body trägt viele Strings, und jeder ist ein Text für sich.
type urlStrom struct {
	melder    *urlMelder
	regeln    model.BodyRegeln
	menge     []string
	kodiert   func(string) string
	texte     []string
	ein       strings.Builder
	soll      strings.Builder
	geaendert bool
}

func (s *urlStrom) nimm(text string) {
	got, g := urlOrakel(text, s.menge, true)
	s.geaendert = s.geaendert || g
	trenner := ","
	if len(s.texte) == 0 {
		trenner = "["
	}
	s.texte = append(s.texte, text)
	s.ein.WriteString(trenner + `"` + s.kodiert(text) + `"`)
	teile := strings.Split(got, model.Marker)
	for i := range teile {
		teile[i] = s.kodiert(teile[i])
	}
	s.soll.WriteString(trenner + `"` + strings.Join(teile, model.Marker) + `"`)
	if len(s.texte) == 2000 {
		s.leere()
	}
}

// leere redigiert den gesammelten Body, vergleicht ihn mit der Erwartung und wendet die Funktion auf ihre Ausgabe an (Nr. 8).
func (s *urlStrom) leere() {
	if len(s.texte) == 0 {
		return
	}
	s.ein.WriteString("]")
	s.soll.WriteString("]")
	status := model.RedactionNone
	if s.geaendert {
		status = model.RedactionApplied
	}
	soll := s.soll.String()
	var aus, zwei bytes.Buffer
	st, err := model.RedigiereBody(&aus, strings.NewReader(s.ein.String()), jsonEingang(), s.regeln)
	if err != nil || aus.String() != soll || st != status {
		s.melder.melde("%v: %v %q: %s", s.menge, err, st, urlUnterschied(s.texte, aus.String(), soll))
	}
	st, err = model.RedigiereBody(&zwei, bytes.NewReader(aus.Bytes()), jsonEingang(), s.regeln)
	if err != nil || zwei.String() != aus.String() || st != model.RedactionNone {
		s.melder.melde("%v zweite Anwendung: %v %q: %s", s.menge, err, st, urlUnterschied(s.texte, zwei.String(), aus.String()))
	}
	s.texte, s.geaendert = s.texte[:0], false
	s.ein.Reset()
	s.soll.Reset()
}

// urlUnterschied nennt den ersten Text, dessen Element abweicht; die Alphabete führen kein Komma.
func urlUnterschied(texte []string, ist, soll string) string {
	a, b := strings.Split(ist, ","), strings.Split(soll, ",")
	for i := range min(len(a), len(b), len(texte)) {
		if a[i] != b[i] {
			return "Text " + texte[i] + " ergibt " + a[i] + " statt " + b[i]
		}
	}
	return "Länge oder Status"
}

// TestRedigiereBodyURLWieTextregel (SPEC-118 Nr. 13, SPEC-115 Nr. 4 und 8): im String eines Bodys gilt die Regel im Profil
// eingebettet. Jeder Text der Alphabete im Profil eingebettet bis urlPrueflaenge-1 (Zeichen) bzw. urlPrueflaenge-2 (Bausteine),
// roh und ganz in `\uXXXX`, ergibt im Body dasselbe wie urlOrakel; die zweite Anwendung ändert nichts.
func TestRedigiereBodyURLWieTextregel(t *testing.T) {
	melder := &urlMelder{t: t}
	formen := []func(string) string{jsonInhalt, uAlle}
	n, soll := 0, 0
	var mu sync.Mutex
	for _, reihe := range urlReihen() {
		if !reihe.eingebettet {
			continue
		}
		laenge := urlPrueflaenge - 2
		if reihe.name == "Zeichen eingebettet" {
			laenge = urlPrueflaenge - 1
		}
		for _, menge := range urlMengen() {
			regeln := model.BodyRegeln{Parameter: menge, MaxBytes: 16 << 20}
			for _, kodiert := range formen {
				soll += urlAnzahl(len(reihe.symbole), laenge)
				var wg sync.WaitGroup
				for _, erstes := range append(slices.Clone(reihe.symbole), "") {
					wg.Add(1)
					go func() {
						defer wg.Done()
						s := &urlStrom{melder: melder, regeln: regeln, menge: menge, kodiert: kodiert}
						k := 0
						var tiefer func(wort string, tiefe int)
						tiefer = func(wort string, tiefe int) {
							k++
							s.nimm(wort)
							if tiefe == laenge || tiefe == 0 {
								return
							}
							for _, z := range reihe.symbole {
								tiefer(wort+z, tiefe+1)
							}
						}
						if erstes == "" {
							tiefer("", 0)
						} else {
							tiefer(erstes, 1)
						}
						s.leere()
						mu.Lock()
						n += k
						mu.Unlock()
					}()
				}
				wg.Wait()
			}
		}
	}
	if n != soll || n < 4*urlAnzahl(11, urlPrueflaenge-1) {
		t.Errorf("%d Texte geführt, erwartet %d", n, soll)
	}
	if melder.n > 10 {
		t.Errorf("%d Fehler insgesamt", melder.n)
	}
}

// TestRedigiereBodyURLBytegleich (SPEC-118 Nr. 13 b): außerhalb des Ersetzten bleiben die Rohbytes samt Escapes, der Marker steht
// roh, das Zeichen oder Escape, das einen Wert beendet, bleibt, und von der Benutzerangabe entfallen die Rohbytes samt Escapes.
func TestRedigiereBodyURLBytegleich(t *testing.T) {
	m := model.Marker
	regeln := urlBodyRegeln(t, "token")
	s := bsl('/')
	rest := bsl(0x5c) + bsl('"') + bsl('b') + zeichenE + zeichenEu + zeichenSm + uEsc(0xd83d, hexKlein) + uEsc(0xde00, hexGross) +
		uEsc(0x41, hexKlein) + " "
	urlString(t, regeln, "Rest", rest+"x"+s+s+"u:pw"+uEsc('@', hexGross)+"h"+s+"p?q="+uEsc(0x61, hexKlein)+"&token=S3&y="+rest,
		rest+"x"+s+s+"h"+s+"p?q="+uEsc(0x61, hexKlein)+"&token="+m+"&y="+rest)
	for _, ende := range []string{"&", "#", " ", "<", uEsc('&', hexKlein), uEsc('#', hexGross), bsl('"'), bsl('n'), bsl('t'), uEsc(0x7f, hexKlein)} {
		urlString(t, regeln, "Ende "+ende, "?token="+uAlle("S3CR3T")+ende+"y", "?token="+m+ende+"y")
	}
	urlString(t, regeln, "Angabe", s+s+uEsc('u', hexKlein)+uEsc(':', hexKlein)+bsl(0x5c)+"@h", s+s+"h")
	urlString(t, regeln, "gemischt", s+"/u@h/"+s+"v"+uEsc('@', hexKlein)+"w", s+"/h/"+s+"w")
	urlString(t, regeln, "Marker an der Stelle der Angabe", s+s+"u&token=x"+uEsc('@', hexKlein)+"h"+uEsc('/', hexKlein)+"p&a",
		s+s+m+"&a")
	urlString(t, regeln, "Marker vor dem Ende", "//u&token=x@h"+uEsc('#', hexKlein)+"f", "//"+m+uEsc('#', hexKlein)+"f")
	urlString(t, regeln, "Marker vor dem Begrenzer", "//u&token=x@h"+bsl('n')+"f", "//"+m+bsl('n')+"f")
}

// TestRedigiereBodyURLWiederholung (SPEC-118 Nr. 13 c und Nr. 8): applied meldet allein eine Änderung der Rohbytes eines Werts
// oder eine entfallene Benutzerangabe; die zweite Anwendung ergibt dasselbe mit none. Die erzeugten Texte führt
// TestRedigiereBodyURLWieTextregel zweimal.
func TestRedigiereBodyURLWiederholung(t *testing.T) {
	m := model.Marker
	regeln := urlBodyRegeln(t, "token")
	faelle := []struct{ in, soll string }{
		{"?token=" + m, "?token=" + m},
		{"?token=" + m + "&token=" + m, "?token=" + m + "&token=" + m},
		{"?x;token=" + m, "?x;token=" + m},
		{"?token=" + uEsc('[', hexKlein) + "REDACTED]", "?token=" + m},
		{"?token=[REDACTED" + uEsc(']', hexGross), "?token=" + m},
		{"?token=[REDACTE", "?token=" + m},
		{"?token=" + m + "x", "?token=" + m},
		{"?token=", "?token=" + m},
		{"?token=a&x", "?token=" + m + "&x"},
		{"//u@h", "//h"},
		{"//" + m + "&token=" + m, "//" + m + "&token=" + m},
		{"//u&token=" + m + "@h", "//" + m},
		{"keine URL", "keine URL"},
	}
	for _, f := range faelle {
		urlString(t, regeln, "erste", f.in, f.soll)
		urlString(t, regeln, "zweite", f.soll, f.soll)
	}
	g := redigiere(t, einmal(`["?token=a","x"]`), jsonEingang(), regeln)
	if g.status != model.RedactionApplied {
		t.Errorf("Änderung allein im ersten String: %q", g.status)
	}
}

// urlDokument ist ein Body mit Escapes in Name, Wert, Autorität, Begrenzer und Schlüssel der Ausnahme, in zwei Strings.
func urlDokument() (ein, aus string) {
	m := model.Marker
	s := bsl('/')
	ein = `{"@odata.nextLink":"http:` + s + s + `u` + uEsc(':', hexKlein) + `pw` + uEsc('@', hexGross) + `h?a=1&` + uEsc('t', hexKlein) +
		`oken` + uEsc('=', hexKlein) + `S3&$filter=x;token=1` + uEsc('#', hexKlein) + `x;token=2` + bsl('n') + `?y=//v@w","b":["` +
		zeichenEu + `//a&token=q@r&c` + uEsc(0xd83d, hexKlein) + uEsc(0xde00, hexKlein) + `","//` + zeichenE + `//p?token=z"]}`
	aus = `{"@odata.nextLink":"http:` + s + s + `h?a=1&` + uEsc('t', hexKlein) + `oken` + uEsc('=', hexKlein) + m +
		`&$filter=x;token=1` + uEsc('#', hexKlein) + `x;token=` + m + bsl('n') + `?y=//w","b":["` +
		zeichenEu + `//` + m + `&c` + uEsc(0xd83d, hexKlein) + uEsc(0xde00, hexKlein) + `","//` + zeichenE + `//p?token=` + m + `"]}`
	return ein, aus
}

// TestRedigiereBodyURLZerlegung (SPEC-118 Nr. 8): Ausgabe und Status hängen nicht davon ab, wie der Strom in Reads zerfällt, für
// JSON und den Text eines `$value`.
func TestRedigiereBodyURLZerlegung(t *testing.T) {
	regeln := urlBodyRegeln(t, "token")
	ein, aus := urlDokument()
	text := "x;token=0 http://u:pw@h/p?token=S3;a&$filter=b;token=c " + zeichenSm + "?x;token=d"
	textAus := "x;token=0 http://h/p?token=" + model.Marker + "&$filter=b;token=c " + zeichenSm + "?x;token=" + model.Marker
	for _, f := range []struct {
		name, ein, aus string
		eingang        model.BodyEingang
	}{{"JSON", ein, aus, jsonEingang()}, {"Text", text, textAus, wertEin("Name", "text/plain")}} {
		for _, z := range append(zerlegungen(f.ein), zerlegung{name: "ein Read", teile: []string{f.ein}}) {
			g := redigiere(t, z.leser(), f.eingang, regeln)
			if g.err != nil || g.aus != f.aus || g.status != model.RedactionApplied {
				t.Fatalf("%s %s: %q %q %v, erwartet %q", f.name, z.name, g.aus, g.status, g.err, f.aus)
			}
		}
	}
}

// TestRedigiereBodyURLSpeicher (SPEC-118 Nr. 6 und 13 d): bei Strömen von urlStromBytes (9 MiB) in einem String bleibt der
// Zuwachs unter 1 MiB, und kein Write ist länger als 32 KiB plus die Reserve; die Grenze der Autorität zählt Rohbytes außerhalb
// ersetzter Werte.
func TestRedigiereBodyURLSpeicher(t *testing.T) {
	m := model.Marker
	regeln := urlBodyRegeln(t, "token")
	for _, f := range []struct{ name, kopf, muster, schluss string }{
		{"String", `"`, "a", `"`},
		{"Autorität", `"//`, "a", `"`},
		{"Autorität mit Werten", `"//`, "&token=" + strings.Repeat("v", 20), `"`},
		{"Wert", `"?token=`, "a", `"`},
		{"Wert in der Autorität", `"//x&token=`, "a", `@h"`},
		{"Name", `"?`, "a", `=v"`},
		{"Name hinter ;", `"?;`, "a", `=v"`},
		{"Escapes", `"?token=`, uEsc(0x61, hexKlein), `"`},
		{"Begrenzer", `"`, "?token=v ", `"`},
		{"viele Strings", `["x"`, `,"//u@h"`, `]`},
	} {
		n := urlStromBytes / len(f.muster) * len(f.muster)
		for _, art := range []string{"JSON", "Text"} {
			ein, kopf, schluss := jsonEingang(), f.kopf, f.schluss
			if art == "Text" {
				ein, kopf, schluss = wertEin("Name", "text/plain"), strings.Trim(f.kopf, `["`), strings.Trim(f.schluss, `"]`)
			}
			w := &zaehlWriter{}
			var vor, nach runtime.MemStats
			runtime.ReadMemStats(&vor)
			_, err := model.RedigiereBody(w, &genReader{kopf: kopf, muster: f.muster, n: n, schluss: schluss}, ein, regeln)
			runtime.ReadMemStats(&nach)
			if err != nil || w.n == 0 {
				t.Errorf("%s %s: %v, %d Bytes", art, f.name, err, w.n)
			}
			if zuwachs := nach.TotalAlloc - vor.TotalAlloc; zuwachs >= 1<<20 {
				t.Errorf("%s %s: Zuwachs %d Bytes bei %d Bytes Strom", art, f.name, zuwachs, n)
			}
		}
	}
	// Der größte Abschnitt, den der Leser auf einmal freigibt, kurz vor vollem Puffer: kein Write über 32 KiB plus Reserve.
	// Die Füllungen bis 28000 liegen mit dem Abschnitt im ersten Read, sodass er bei fast vollem Puffer freigegeben wird.
	for _, fuell := range []int{20000, 24000, 26000, 28000, 32700} {
		ein := `"` + strings.Repeat("a", fuell) + urlGrosserAbschnitt() + strings.Repeat("a", 40000) + `"`
		w := &langWriter{}
		_, err := model.RedigiereBody(w, einmal(ein), jsonEingang(), regeln)
		if err != nil || w.max > 32<<10+16 || strings.Count(w.String(), m) != 584 || w.Len() != len(ein)+584*len(m) {
			t.Errorf("Füllung %d: %v, längster Write %d, %d Marker, %d Bytes", fuell, err, w.max, strings.Count(w.String(), m), w.Len())
		}
	}
	// Genau 4096 Rohbytes vor dem `@` entfallen, 4097 bleiben; ein Escape zählt mit seinen Rohbytes, ein ersetzter Wert nicht.
	a := func(n int) string { return strings.Repeat("a", n) }
	escapes := strings.Repeat(uEsc(0x61, hexKlein), 682)
	if len(escapes) != 4092 {
		t.Fatalf("%d Rohbytes", len(escapes))
	}
	for _, abschnitt := range []struct {
		in     string
		bleibt bool
	}{
		{a(4096), false}, {a(4097), true},
		{escapes + a(4), false}, {escapes + a(5), true},
		{a(4090) + uEsc(0x61, hexKlein), false}, {a(4091) + uEsc(0x61, hexKlein), true},
		{a(4089) + "&token=" + a(9000), false}, {a(4090) + "&token=" + a(9000), true},
	} {
		in := "//" + abschnitt.in + uEsc('@', hexKlein) + "h"
		soll := "//h"
		switch {
		case strings.Contains(abschnitt.in, "&token=") && abschnitt.bleibt:
			soll = "//" + a(4090) + "&token=" + m
		case strings.Contains(abschnitt.in, "&token="):
			soll = "//" + m
		case abschnitt.bleibt:
			soll = in
		}
		urlString(t, regeln, "Grenze", in, soll)
		// Im Text zählen die Bytes selbst.
		if !strings.Contains(abschnitt.in, "token") {
			textIn := "//" + a(len(abschnitt.in)) + "@h"
			textSoll := "//h"
			if abschnitt.bleibt {
				textSoll = textIn
			}
			g := redigiere(t, einmal(textIn), wertEin("Name", "text/plain"), regeln)
			if g.err != nil || g.aus != textSoll {
				t.Errorf("Text mit %d Bytes: %d Bytes %v", len(abschnitt.in), len(g.aus), g.err)
			}
		}
	}
}

// urlGrosserAbschnitt ist eine Autorität, die knapp unter der Grenze 584 leere Werte eines gelisteten Namens trägt und an `/`
// endet: freigegeben werden die Rohbytes mit den Markern auf einmal, rund 10 KiB.
func urlGrosserAbschnitt() string { return "//" + strings.Repeat("&token=", 584) + "&x/" }

// urlKeinRest prüft, dass dst weder ein Byte eines ersetzten Werts (`Q`) noch der zurückgehaltenen Benutzerangabe (`Z`) trägt,
// auch nicht als Escape.
func urlKeinRest(t *testing.T, name string, aus string) {
	t.Helper()
	for _, rest := range []string{"Q", "Z", "0051", "005a", "005A"} {
		if strings.Contains(aus, rest) {
			t.Errorf("%s: %q trägt %q", name, aus, rest)
			return
		}
	}
}

// TestRedigiereBodyURLFehlerausgabe (SPEC-118 Nr. 9): bei jedem Fehler an jeder Stelle (Abbruch, syntax, utf8, zu_gross, ausgabe)
// steht kein Byte eines ersetzten Werts und kein zurückgehaltener Abschnitt im dst; außerhalb beider steht auch ein halbes
// Escape vor dem Verstoßbyte.
func TestRedigiereBodyURLFehlerausgabe(t *testing.T) {
	m := model.Marker
	regeln := urlBodyRegeln(t, "token")
	z, q := uEsc('Z', hexKlein), uEsc('Q', hexGross)
	jsonDoc := `["a` + bsl('n') + `//Z` + z + `ZZ:ZZ@h?token=Q` + q + `QQ` + zeichenE + `&x","//Z` + z + `@h","//x&token=Q@Z&y@h","?x;token=` +
		q + `Q"]`
	textDoc := "a //ZZZ:ZZ@h?token=QQ" + zeichenE + "Q&x //Z@h ?x;token=QQQ"
	faelle := 0
	for _, f := range []struct {
		doc string
		ein model.BodyEingang
	}{{jsonDoc, jsonEingang()}, {textDoc, wertEin("Name", "text/plain")}} {
		g := redigiere(t, einmal(f.doc), f.ein, regeln)
		if g.err != nil || g.status != model.RedactionApplied {
			t.Fatalf("Referenz: %+v", g)
		}
		urlKeinRest(t, "Referenz", g.aus)
		for k := 0; k <= len(f.doc); k++ {
			for _, zusammen := range []bool{false, true} {
				for _, teil := range []int{0, 1} {
					urlKeinRest(t, "eingabe", redigiere(t, &abbruchReader{daten: f.doc, k: k, err: errTest, zusammen: zusammen, teil: teil}, f.ein, regeln).aus)
					faelle++
				}
			}
			if k < len(f.doc) {
				grenze := regeln
				grenze.MaxBytes = int64(max(k, 1))
				for _, ein := range []*teilReader{einmal(f.doc), teile(false, false, einzelneBytes(f.doc)...)} {
					urlKeinRest(t, "zu_gross", redigiere(t, ein, f.ein, grenze).aus)
				}
				// 0xFF verletzt in beiden Typen UTF-8, ein Steuerzeichen allein in JSON die Grammatik.
				verstoesse := []byte{0xff, 0x01}
				if f.ein.Wert {
					verstoesse = verstoesse[:1]
				}
				for _, v := range verstoesse {
					g := redigiere(t, einmal(f.doc[:k]+string([]byte{v})+f.doc[k:]), f.ein, regeln)
					if g.err == nil {
						t.Errorf("Byte %#02x an %d ist kein Verstoß", v, k)
					}
					urlKeinRest(t, "Verstoß", g.aus)
				}
			}
		}
	}
	if faelle != 4*(len(jsonDoc)+len(textDoc)+2) {
		t.Errorf("%d Fälle", faelle)
	}
	// Was vor dem Verstoß steht: im Wert und in der Autorität nichts vom halben Escape, außerhalb das halbe Escape.
	halb := string([]byte{0x5c, 'u', '0', '0'})
	for _, f := range []struct{ name, ein, aus string }{
		{"im Wert", `"?token=Q` + halb, `"?token=` + m},
		{"im Wert nach Backslash", `"?token=` + bsl('n')[:1], `"?token=` + m},
		{"in der Autorität", `"//Z` + halb, `"//`},
		{"außerhalb", `"a?b` + halb, `"a?b` + halb},
		{"außerhalb nach der Autorität", `"//x/` + halb, `"//x/` + halb},
		{"offene Autorität", `"x//ZZ`, `"x//`},
		{"offene Autorität mit Marker", `"//Z&token=Q@`, `"//`},
		{"offener Wert", `"?token=QQ`, `"?token=` + m},
	} {
		g := redigiere(t, einmal(f.ein), jsonEingang(), regeln)
		if g.err == nil || g.aus != f.aus {
			t.Errorf("%s: %q %v, erwartet %q", f.name, g.aus, g.err, f.aus)
		}
	}
	// Scheitert dst beim Leeren mitten in einem freigegebenen Abschnitt, bekommt es nichts mehr, der Grund ist ausgabe, und kein
	// Byte dahinter wird verarbeitet, auch kein Verstoß. Am Ende eines Texts ist der Puffer leer: nach jedem Read wird er geleert.
	kopf := strings.Repeat("a", 28000)
	scheitern := 0
	for _, doc := range []struct {
		name string
		ein  model.BodyEingang
		text string
		rest string // ein Verstoß hinter dem Abschnitt
	}{
		{"JSON", jsonEingang(), `["` + kopf + urlGrosserAbschnitt() + `"`, `,x]`},
		// Am Ende eines Strings gibt der Leser den offenen Abschnitt frei; dahinter schreibt der Redaktor das Anführungszeichen.
		{"Stringende", jsonEingang(), `["` + kopf + "//" + strings.Repeat("&token=", 584) + `"`, `,x]`},
		{"Text", wertEin("Name", "text/plain"), kopf + urlGrosserAbschnitt(), string([]byte{0xff})},
	} {
		sauber := doc.text
		if !doc.ein.Wert {
			sauber += "]"
		}
		ref := &langWriter{}
		if _, err := model.RedigiereBody(ref, einmal(sauber), doc.ein, regeln); err != nil || ref.writes != 2 || ref.max != 32<<10 {
			t.Fatalf("%s: %v, %d Writes, längster %d: der erste Write kommt nicht aus dem Abschnitt", doc.name, err, ref.writes, ref.max)
		}
		for _, text := range []string{sauber, doc.text + doc.rest} {
			scheitern++
			w := &scheiterWriter{bei: 1, err: errVoll}
			_, err := model.RedigiereBody(w, einmal(text), doc.ein, regeln)
			var uf *model.UnsicherFehler
			if !errors.As(err, &uf) || uf.Grund != model.GrundAusgabe || !errors.Is(err, errVoll) || w.writes != 1 {
				t.Errorf("%s: %v nach %d Writes, erwartet ausgabe nach einem", doc.name, err, w.writes)
			}
		}
	}
	if scheitern != 6 {
		t.Errorf("%d Läufe", scheitern)
	}
}

// TestRedigiereBodyURLText (SPEC-118 Nr. 11 b, 13 und 13 e): der Text eines `$value` mit nicht treffendem Namen folgt der
// URL-Regel; ein treffender Name und der Geheimnis-Pfad ersetzen ihn ganz; Zählung und EDMX bleiben.
func TestRedigiereBodyURLText(t *testing.T) {
	m := model.Marker
	regeln := urlBodyRegeln(t, "token")
	url := "http://u:pw@h/p?token=S3#x;token=T"
	red := "http://h/p?token=" + m + "#x;token=" + m
	geheim := wertEin("Name", "text/plain")
	geheim.Pfad = "/Users(1)/password/Name/$value"
	edmx := `<Edmx x="` + url + `"/>`
	for _, f := range []struct {
		name, ein, aus string
		eingang        model.BodyEingang
		status         model.RedactionStatus
	}{
		{"ohne Treffer", url, red, wertEin("Name", "text/plain"), model.RedactionApplied},
		{"Ende des Texts", "//u", "//u", wertEin("Name", "text/plain"), model.RedactionNone},
		{"nur Marker", "?token=" + m, "?token=" + m, wertEin("Name", "text/plain"), model.RedactionNone},
		{"Begrenzer", "//a b@c", "//a b@c", wertEin("Name", "text/plain"), model.RedactionNone},
		{"Escapes sind kein Escape", "?token=a" + uEsc('&', hexKlein) + "x", "?token=" + m, wertEin("Name", "text/plain"), model.RedactionApplied},
		{"Treffer", url, m, wertEin("password", "text/plain"), model.RedactionApplied},
		{"Geheimnis-Pfad", url, m, geheim, model.RedactionApplied},
		{"Zählung", "12345", "12345", zielEin("zaehlung", "text/plain"), model.RedactionNone},
		{"EDMX", edmx, edmx, model.BodyEingang{ContentType: []string{"application/xml"}, Metadata: true}, model.RedactionNone},
	} {
		g := redigiere(t, einmal(f.ein), f.eingang, regeln)
		if g.err != nil || g.aus != f.aus || g.status != f.status {
			t.Errorf("%s: %q %q %v, erwartet %q %q", f.name, g.aus, g.status, g.err, f.aus, f.status)
		}
	}
}

// TestRedigiereBodyURLOhneParameter (SPEC-118 Kopf): ohne Parameter, nil und leer, trifft kein Name, und die Benutzerangabe
// entfällt dennoch.
func TestRedigiereBodyURLOhneParameter(t *testing.T) {
	for _, parameter := range [][]string{nil, {}} {
		regeln := urlBodyRegeln(t, parameter...)
		regeln.Parameter = parameter
		urlString(t, regeln, "ohne Parameter", "//u:pw@h?token=1&x;token=2&=3", "//h?token=1&x;token=2&=3")
		urlString(t, regeln, "ohne Parameter ohne Angabe", "?=v&;=w", "?=v&;=w")
		g := redigiere(t, einmal("//u@h?token=1"), wertEin("Name", "text/plain"), regeln)
		if g.err != nil || g.aus != "//h?token=1" || g.status != model.RedactionApplied {
			t.Errorf("Text: %+v", g)
		}
	}
}

// TestRedigiereBodyURLFragmentRouting (SPEC-115 Nr. 8 a, SPEC-118 Nr. 8 und 13, LH-FA-14): `#`, `!` und `/` hinter `#` wirken in
// jeder Schreibweise eines JSON-Strings gleich, unabhängig von der Zerlegung in Reads, im JSON und im Text eines `$value`.
func TestRedigiereBodyURLFragmentRouting(t *testing.T) {
	m := model.Marker
	regeln := urlBodyRegeln(t, "token")
	faelle := 0
	for _, anfang := range fragmentAnfaenge() {
		vorn := jsonFormen('#')
		for i := range len(anfang) {
			var weiter []string
			for _, vor := range vorn {
				for _, e := range jsonFormen(anfang[i]) {
					weiter = append(weiter, vor+e)
				}
			}
			vorn = weiter
		}
		for _, vor := range vorn {
			faelle++
			urlString(t, regeln, "Anfang "+anfang, "x"+vor+"token=S3&y", "x"+vor+"token="+m+"&y")
		}
	}
	// 3 Schreibweisen von `#` und `!`, 4 von `/`: `#!` 9, `#/` 12, `#!/` 36.
	if faelle != 9+12+36 {
		t.Errorf("%d Schreibweisen, erwartet 57", faelle)
	}
	// Auch in Escape-Schreibweise zählen genau ein `!` und danach ein `/`, und `%21` und `%2F` sind keine Anfänge.
	for _, e := range jsonFormen('/') {
		in := "#" + e + e + "token=v"
		urlString(t, regeln, "zwei /", in, in)
		for _, a := range jsonFormen('!') {
			in = "#" + e + a + "token=v"
			urlString(t, regeln, "/ vor !", in, in)
		}
	}
	for _, e := range jsonFormen('%') {
		for _, in := range []string{"#" + e + "21token=v", "#" + e + "2Ftoken=v"} {
			urlString(t, regeln, "Prozent", in, in)
		}
	}
	// Die Länge gilt für den Rest, dekodiert aus den Escapes: ein Eintrag ganz `%XX`-kodiert an der Grenze.
	lang := urlBodyRegeln(t, "refresh_token")
	kodiert := pctAlle("refresh_token", hexGross)
	vor := uEsc('#', hexKlein) + uEsc('!', hexKlein) + bsl('/')
	urlString(t, lang, "an der Grenze", vor+uAlle(kodiert)+"=v", vor+uAlle(kodiert)+"="+m)
	urlString(t, lang, "darüber", vor+uAlle(kodiert+"x")+"=v", vor+uAlle(kodiert+"x")+"=v")

	s := bsl('/')
	json := `{"a":"https:` + s + s + `h` + s + `cb#` + s + `token=S1","b":["#` + uEsc('!', hexKlein) + `token=S2",` +
		`"` + uEsc('#', hexGross) + `!` + s + `token=S3` + uEsc('#', hexKlein) + `x","#` + s + s + `token=bleibt"]}`
	jsonAus := `{"a":"https:` + s + s + `h` + s + `cb#` + s + `token=` + m + `","b":["#` + uEsc('!', hexKlein) + `token=` + m + `",` +
		`"` + uEsc('#', hexGross) + `!` + s + `token=` + m + uEsc('#', hexKlein) + `x","#` + s + s + `token=bleibt"]}`
	text := "x#/token=S1 #!token=S2 " + zeichenEu + "#!/token=S3#x #//token=bleibt"
	textAus := "x#/token=" + m + " #!token=" + m + " " + zeichenEu + "#!/token=" + m + "#x #//token=bleibt"
	for _, f := range []struct {
		name, ein, aus string
		eingang        model.BodyEingang
	}{{"JSON", json, jsonAus, jsonEingang()}, {"Text", text, textAus, wertEin("Name", "text/plain")}} {
		for _, z := range append(zerlegungen(f.ein), zerlegung{name: "ein Read", teile: []string{f.ein}}) {
			g := redigiere(t, z.leser(), f.eingang, regeln)
			if g.err != nil || g.aus != f.aus || g.status != model.RedactionApplied {
				t.Fatalf("%s %s: %q %q %v, erwartet %q", f.name, z.name, g.aus, g.status, g.err, f.aus)
			}
		}
	}
}

// TestRedigiereBodyURLSemikolon (SPEC-115 Nr. 4, SPEC-118 Nr. 13, LH-FA-14): der Name hinter `;` in der URL-Regel, in URL-Headern
// und im Body, mit `;` auch in Escape-Schreibweise, und seine Ausnahmen. Die erzeugten Texte führen TestURLRegelParameter und
// TestURLRegelWiederholung.
func TestRedigiereBodyURLSemikolon(t *testing.T) {
	m := model.Marker
	p := []string{"access_token", "token", "api_key", "apikey", "key", "sig", "signature", "code", "client_secret", "password",
		"passwd", "secret", "refresh_token"}
	faelle := []urlFall{
		// Die Zeilen URL-Regel der Beispiele aus SPEC-115 Nr. 4.
		{"/p;token=abc?x=1;token=abc&y=2", "/p;token=abc?x=1;token=" + m + "&y=2", true},
		{"Server=a;Password=b", "Server=a;Password=b", false},
		{"&token=a?b&x;password=c", "&token=" + m + "&x;password=" + m, true},
		{"?//u&$filter=x@h;token=y", "?//h;token=" + m, true},
		{"?$filter=//u@h;code=1", "?$filter=//h;code=" + m, true},
		// Hinter `?` und hinter `#`; vor beiden nicht.
		{"#x;token=a", "#x;token=" + m, true},
		{"x;token=a", "x;token=a", false},
		{"&x;token=a", "&x;token=a", false},
		// Ein weiteres `;`, `?`, `&` oder `#` beendet den Namen, `;` nicht den Wert; ein leerer Name trifft nie.
		{"?x;to;ken=a;token=b;c&d", "?x;to;ken=a;token=" + m + "&d", true},
		{"?x;token?=a", "?x;token?=a", false},
		{"?x;token&=a", "?x;token&=a", false},
		{"?x;token#=a", "?x;token#=a", false},
		{"?;=a&;;=b", "?;=a&;;=b", false},
		{"?x;token=a;b#f", "?x;token=" + m + "#f", true},
		{"?x;token=a=b", "?x;token=" + m, true},
		{"?x=1=2;token=a", "?x=1=2;token=" + m, true},
		// Eine Ausnahme gilt in `$filter`, `$search`, `$apply` hinter `&` und hinter dem ersten `?`, in jeder Schreibweise.
		{"?$filter=n;code=1", "?$filter=n;code=1", false},
		{"?a=1&$search=x;token=1", "?a=1&$search=x;token=1", false},
		{"?%24APPLY=x;token=1", "?%24APPLY=x;token=1", false},
		{"&$filter=x?y;token=1", "&$filter=x?y;token=1", false},
		{"?a=1?$filter=x;code=1", "?a=1?$filter=x;code=" + m, true},
		{"?a=1&$filter=x;code=1", "?a=1&$filter=x;code=1", false},
		{"?a#$filter=x;code=1", "?a#$filter=x;code=" + m, true},
		{"#$filter=x;code=1", "#$filter=x;code=" + m, true},
		{"?$filter=x&y;code=1", "?$filter=x&y;code=" + m, true},
		{"?$filter=x#y;code=1", "?$filter=x#y;code=" + m, true},
		{"?$filters=x;code=1", "?$filters=x;code=" + m, true},
		{"?filter=x;code=1", "?filter=x;code=" + m, true},
		{"?$filter&x;code=1", "?$filter&x;code=" + m, true},
		// Ein `@` ohne entfallende Benutzerangabe beendet die Ausnahme nicht, auch nicht über der Grenze der Autorität.
		{"?$filter=x@y;code=1", "?$filter=x@y;code=1", false},
		{"?$filter=//" + strings.Repeat("a", 5000) + "@h;code=1", "?$filter=//" + strings.Repeat("a", 5000) + "@h;code=1", false},
		// Eine entfallende Benutzerangabe beendet sie, auch aus einem ersetzten Wert.
		{"?$filter=//u@h;code=1", "?$filter=//h;code=" + m, true},
		{"//&$filter=a&token=x@h&?;code=1", "//" + m + "&?;code=" + m, true},
		{"?$filter=//&token=x@h;code=1&y;code=2", "?$filter=//" + m + "&y;code=" + m, true},
		// Ein `?` in einem ersetzten Wert zählt: für „stand“ und als erstes `?`.
		{"&token=a?b&x;code=c", "&token=" + m + "&x;code=" + m, true},
		{"&token=a?b&?$filter=x;code=1", "&token=" + m + "&?$filter=x;code=" + m, true},
	}
	urlFaelle(t, p, false, faelle)
	urlFaelle(t, p, true, faelle)
	// Im Profil eingebettet setzt jeder Begrenzer zurück: kein `;` ohne neues `?`, und das nächste `?` ist wieder das erste.
	begrenzer := []urlFall{
		{"?a ;code=1", "?a ;code=1", false},
		{"?a=1 ?$filter=x;code=1", "?a=1 ?$filter=x;code=1", false},
		{"?$filter=x ?y;code=1", "?$filter=x ?y;code=" + m, true},
		{"?x;tok en=1", "?x;tok en=1", false},
	}
	urlFaelle(t, p, true, begrenzer)
	urlFaelle(t, p, false, []urlFall{
		{"?a ;code=1", "?a ;code=" + m, true},
		{"?a=1 ?$filter=x;code=1", "?a=1 ?$filter=x;code=" + m, true},
		{"?$filter=x ?y;code=1", "?$filter=x ?y;code=1", false},
	})
	// In jedem URL-Header mit seinem Profil.
	for name := range urlHeaderNamen() {
		got := model.RedigiereHeader(hmap{name: {"/p;token=a?x;access%5Ftoken=b;c&$filter=d;code=e"}}, nil, p)
		soll := "/p;token=a?x;access%5Ftoken=" + m + "&$filter=d;code=e"
		for _, werte := range got {
			if len(werte) != 1 || werte[0] != soll {
				t.Errorf("%s: %q, erwartet %q", name, werte, soll)
			}
		}
	}
	// Im Body wirkt `;` in jeder Schreibweise, und `$filter` ganz escapt setzt die Ausnahme.
	regeln := urlBodyRegeln(t, p...)
	for _, e := range jsonFormen(';') {
		urlString(t, regeln, "; im Body", "?x"+e+"token=a"+e+"b&c", "?x"+e+"token="+m+"&c")
		urlString(t, regeln, "; vor ?", "x"+e+"token=a", "x"+e+"token=a")
		urlString(t, regeln, "; in $filter", "?$filter=x"+e+"token=a", "?$filter=x"+e+"token=a")
	}
}
