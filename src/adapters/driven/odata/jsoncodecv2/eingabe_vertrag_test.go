package jsoncodecv2_test

import (
	"context"
	"errors"
	"io"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/pt9912/odata-recorder/src/adapters/driven/odata/jsoncodecv2"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// eZuteilungFormen sind die Formen von E6 (ii); jede liefert einen Body von etwa der gewünschten Größe. Was der Leser nicht
// deutet, steht in einem fremden Mitglied von `__metadata`.
func eZuteilungFormen() []struct {
	name string
	body func(groesse int) string
} {
	namen := func(praefix string, groesse int) string {
		var b strings.Builder
		b.WriteString(`{"__metadata":{`)
		for i := 0; b.Len() < groesse; i++ {
			b.WriteString(`"` + praefix + strconv.Itoa(i) + `":1,`)
		}
		b.WriteString(`"z":1}}`)
		return b.String()
	}
	return []struct {
		name string
		body func(groesse int) string
	}{
		{"lauter [", func(g int) string { return strings.Repeat("[", g) }},
		{"lauter {\"a\":", func(g int) string { return strings.Repeat(`{"a":`, g/5) }},
		{"[0,-Folge", func(g int) string { return `{"__metadata":{"x":[` + strings.Repeat("0,", g/2) + `0]}}` }},
		{"1,-Folge mit Hülle", func(g int) string { return `{"d":{"__metadata":{"x":[` + strings.Repeat("1,", g/2) + `1]}}}` }},
		{"Mitglieder", func(g int) string { return namen("a", g) }},
		{"Escape-Folgen in einem String", func(g int) string { return `{"__metadata":{"s":"` + strings.Repeat(esc("0041"), g/6) + `"}}` }},
		{"lange Namen", func(g int) string { return `{"` + strings.Repeat("a", g) + `":1}` }},
		{"lange Strings", func(g int) string { return `{"S":"` + strings.Repeat("a", g) + `"}` }},
		{"__deferred", func(g int) string { return `{"Einzel":{"__deferred":{"uri":"` + strings.Repeat("a", g) + `"}}}` }},
	}
}

// TestEingabeZuteilung hält E6 (ii): die Gesamtzuteilung eines Aufrufs (`TotalAlloc`) ist höchstens 256 · n + 1 MiB, n die Zahl der
// Bytes aus `src`, für 9 Formen über die Stufen bis zur Standardgrenze von 8 MiB: 1 KiB, 64 KiB, 1 bis 7 MiB, 4 278 618 Bytes (dort
// liegt das Maximum der Formen `[0,` und `1,`, eine Wachstumsstufe des Slice `kinder`) und 8 MiB − 64 (9 × 11 = 99). Unter dem
// Detektor braucht der Lauf über 1 MiB ein Vielfaches des Speichers: dort laufen die Stufen bis 1 MiB (27), die übrigen unter
// `make test`. Das Verhältnis steht im Protokoll (`go test -v`).
func TestEingabeZuteilung(t *testing.T) {
	groessen := []int{1 << 10, 64 << 10, 1 << 20, 2 << 20, 3 << 20, 4 << 20, 4278618, 5 << 20, 6 << 20, 7 << 20, 8<<20 - 64}
	if eUnterDetektor {
		groessen = groessen[:3]
	}
	n := 0
	for _, f := range eZuteilungFormen() {
		for _, g := range groessen {
			z := &eZaehler{r: strings.NewReader(f.body(g))}
			a := eA("Ms", model.EingabePatch, "")
			a.src = z
			zugeteilt, _, _ := eMessen(a)
			gelesen := z.n
			grenze := 256*gelesen + 1<<20
			t.Logf("%-32s Größe %7d: %9d Bytes zugeteilt für %7d gelesen (%.1f je Byte)", f.name, g, zugeteilt, gelesen, float64(zugeteilt)/float64(max(gelesen, 1)))
			if zugeteilt > grenze {
				t.Fatalf("%s %d: %d Bytes zugeteilt, höchstens %d erlaubt (n = %d)", f.name, g, zugeteilt, grenze, gelesen)
			}
			n++
		}
	}
	if n != 9*len(groessen) || (!eUnterDetektor && n != 99) {
		t.Errorf("Menge %d, erwartet 99 (unter dem Detektor 27)", n)
	}
}

// TestEingabeOrt hält E14 für den Ort: ein JSON-Pointer, `~` als `~0`, `/` als `~1`, sonst nichts ersetzt, mit und ohne Hülle;
// `Error()` quotet den Ort. Menge 8 × 2.
func TestEingabeOrt(t *testing.T) {
	faelle := []struct{ name, ort string }{
		{"Price", "/Price"}, {"a~b", "/a~0b"}, {"a/b", "/a~1b"}, {"a" + bs + "b", "/a" + bs + "b"}, {`a"b`, `/a"b`}, {"a\x01b", "/a\x01b"},
		{"\xc3\xa9", "/\xc3\xa9"}, {"~/", "/~0~1"},
	}
	for _, h := range eHuellen() {
		for _, f := range faelle {
			got, err := eA("Ws", model.EingabePatch, h.body(eObj("Id", "1", f.name, "1"))).los()
			eFehler(t, "Name "+strconv.Quote(f.name), got, err, model.EingabeUnbekannteProperty, h.ort(f.ort))
			if want := "ODR-E6007: Request-Body ungültig: unbekannte_property " + strconv.Quote(h.ort(f.ort)); err != nil && err.Error() != want {
				t.Errorf("Error() %q, erwartet %q", err.Error(), want)
			}
		}
	}
	got, err := eA("Ms", model.EingabePatch, `{"d":{"Einzel":5}}`).los()
	eFehler(t, "navigation", got, err, model.EingabeNavigation, "/d/Einzel")
	if want := `ODR-E6002: Request-Body nicht unterstützt: navigation "/d/Einzel"`; err.Error() != want {
		t.Errorf("Error() %q, erwartet %q", err.Error(), want)
	}
}

// TestEingabeErgebnisGehoertDemAufrufer hält E16: der Aufrufer ändert das Ergebnis, ein späterer Aufruf bleibt gleich und ändert das
// erste nicht. Menge 3 × 2.
func TestEingabeErgebnisGehoertDemAufrufer(t *testing.T) {
	l := jsoncodecv2.NewEingabe()
	for _, art := range eArten() {
		for _, f := range [][2]string{{"Ws", `{"d":{"Id":1,"S":"x"}}`}, {"OhneKey", `{}`}} {
			frisch, errFrisch := eA(f[0], art, f[1]).los()
			r1, err1 := eA(f[0], art, f[1]).mit(l)
			if err1 != nil || errFrisch != nil {
				t.Fatalf("%s %s: %v %v", art, f[1], err1, errFrisch)
			}
			r1.Typ, r1.Schluessel = "X", "X"
			if len(r1.Properties) > 0 {
				r1.Properties[0].Name, r1.Properties[0].Wert.Text = "X", "X"
			}
			r1.Properties = append(r1.Properties, pw("Y", model.ArtString, "Y"))
			if r2, err2 := eA(f[0], art, f[1]).mit(l); err2 != nil || !reflect.DeepEqual(r2, frisch) {
				t.Errorf("%s %s: zweiter Aufruf %+v %v, erwartet %+v", art, f[1], r2, err2, frisch)
			}
			if r1.Typ != "X" || r1.Properties[len(r1.Properties)-1].Name != "Y" || (len(frisch.Properties) > 0 && r1.Properties[0].Name != "X") {
				t.Errorf("%s %s: das erste Ergebnis hat sich durch den zweiten Aufruf geändert: %+v", art, f[1], r1)
			}
		}
	}
}

// TestEingabeModellUnveraendert hält E16: der Leser ändert das Modell nicht (auch nicht über die Typen, die er auflöst).
func TestEingabeModellUnveraendert(t *testing.T) {
	m := eModell()
	vorher := m.EntityTypes()
	for _, art := range eArten() {
		a := eAm(m, "Mitten", art, `{"__metadata":{"type":"Ns.Blatt"},"Id":1,"Extra":"x"}`)
		if _, err := a.los(); err != nil {
			t.Fatal(err)
		}
	}
	if !reflect.DeepEqual(m.EntityTypes(), vorher) {
		t.Error("das Modell hat sich geändert")
	}
}

// eGleichzeitigFall ist ein Zweig des Lesers: der Aufruf mit Modell m und der Art, mit frischem Strom je Aufruf.
type eGleichzeitigFall struct {
	name string
	weg  string // der Weg, den der Aufruf nimmt (eWeg), bei jeder Art
	bau  func(m model.ServiceModel, art model.EingabeArt) eAufruf
}

// eWeg ist der Weg eines Aufrufs: `ok`, die Ursache des EingabeFehler, `kontext` (der Fehler des Kontexts unverändert), `src` (der
// Fehler von src unverändert) oder `programmfehler` (model.ErrUngueltig ohne EingabeFehler).
func eWeg(err error) string {
	var ef *model.EingabeFehler
	switch {
	case err == nil:
		return "ok"
	case errors.As(err, &ef):
		return string(ef.Ursache)
	case err == context.Canceled:
		return "kontext"
	case err == io.ErrUnexpectedEOF:
		return "src"
	case errors.Is(err, model.ErrUngueltig):
		return "programmfehler"
	}
	return "anderer Fehler " + err.Error()
}

// eGleichzeitigFaelle sind die 26 Zweige von E17 mit ihrem Weg: jede erreichbare Ursache, gültige Bodys mit und ohne Hülle und
// `__metadata`, der beendete Kontext an zwei Stellen, Programmfehler und Fehler von `src`.
func eGleichzeitigFaelle() []eGleichzeitigFall {
	// mit baut einen Zweig mit fester Art; ohne Art (leer) gilt die Art des Aufrufs.
	mit := func(name, weg, set, body string, fest model.EingabeArt) eGleichzeitigFall {
		return eGleichzeitigFall{name, weg, func(m model.ServiceModel, art model.EingabeArt) eAufruf {
			if fest != "" {
				art = fest
			}
			return eAm(m, set, art, body)
		}}
	}
	mitAufruf := func(name, weg string, aendere func(a *eAufruf)) eGleichzeitigFall {
		return eGleichzeitigFall{name, weg, func(m model.ServiceModel, art model.EingabeArt) eAufruf {
			a := eAm(m, "Ws", art, `{"Id":1}`)
			aendere(&a)
			return a
		}}
	}
	out := []eGleichzeitigFall{
		mit("gültig", "ok", "Ws", `{"Id":1,"S":"x","Dec":1.50,"T":"\/Date(1000)\/"}`, ""), mit("gültig Hülle", "ok", "Ws", `{"d":{"Id":2,"S":"y"}}`, ""),
		mit("abgeleitet", "ok", "Mitten", `{"d":{"__metadata":{"uri":"x","type":"Ns.Blatt"},"Id":1,"Extra":"x"}}`, ""),
		mit("deferred", "ok", "Ms", `{"Id":1,"Einzel":{"__deferred":{"uri":"x"}}}`, ""), mit("Hülle Typ d", "ok", "DP", `{"d":"x","Id":1}`, ""),
		mit("programmfehler", "programmfehler", "Unbekannt", `{}`, ""),
		mitAufruf("content_type", "content_type", func(a *eAufruf) { a.ct = []string{"application/atom+xml"} }),
		mitAufruf("zu_gross", "zu_gross", func(a *eAufruf) { a.grenze = 5 }),
		mitAufruf("Kontext vor Content-Type", "kontext", func(a *eAufruf) {
			c, cancel := context.WithCancel(context.Background())
			cancel()
			a.ctx, a.ct = c, []string{"text/plain"} // der Kontext geht dem Content-Type vor
		}),
		mitAufruf("Kontext nach dem Lesen", "kontext", func(a *eAufruf) {
			s := eNeuerStrom(eSchritt{daten: []byte(`{"Id":1}`), err: io.EOF})
			a.src, a.ctx = s, &eKontext{log: s.log, err: context.Canceled, ab: 3}
		}),
		mitAufruf("Fehler von src", "src", func(a *eAufruf) {
			a.src = eNeuerStrom(eSchritt{daten: []byte(`{"Id":`)}, eSchritt{err: io.ErrUnexpectedEOF})
		}),
	}
	for _, f := range eNullwertFaelle() {
		if f.ursache != model.EingabeContentType && f.ursache != model.EingabeZuGross {
			out = append(out, mit(string(f.ursache), string(f.ursache), f.set, f.body, f.art))
		}
	}
	return out
}

// TestEingabeGleichzeitigWege hält die Menge der Zweige von E17: jeder der 26 Zweige nimmt bei jeder Art seinen Weg, und die Wege
// decken alle 17 erreichbaren Ursachen, beide Stellen des Kontexts, den Fehler von `src`, den Programmfehler und den Gutfall.
func TestEingabeGleichzeitigWege(t *testing.T) {
	m := eModell()
	wege := map[string]int{}
	for _, f := range eGleichzeitigFaelle() {
		for _, art := range eArten() {
			_, err := f.bau(m, art).los()
			if got := eWeg(err); got != f.weg {
				t.Errorf("Zweig %q %s: Weg %q, erwartet %q", f.name, art, got, f.weg)
			}
		}
		wege[f.weg]++
	}
	soll := map[string]int{"ok": 5, "kontext": 2, "src": 1, "programmfehler": 1}
	for _, u := range model.AlleEingabeUrsachen() {
		if u != model.EingabeOffen && u != model.EingabeBind {
			soll[string(u)] = 1
		}
	}
	if !reflect.DeepEqual(wege, soll) {
		t.Errorf("Wege der Zweige %v, erwartet %v", wege, soll)
	}
}

// TestEingabeGleichzeitig hält E17: gleichzeitige Aufrufe auf einer Instanz und auf je einer Instanz pro Aufruf gleichen je dem
// einzelnen Aufruf. 32 Goroutinen × 4 Runden × 3 Arten × 26 Zweige je Form. Die gleichzeitigen Aufrufe laufen vor jedem einzelnen
// im Prozess (ein Zustand, der erst beim ersten Aufruf entsteht, entsteht gleichzeitig); danach zählt der Test die Ergebnisse, die
// vom einzelnen Aufruf abweichen (Wirkungs-Fänger). Unter `make test-race` meldet der Detektor den ungeordneten Zugriff.
func TestEingabeGleichzeitig(t *testing.T) {
	type erg struct {
		e   model.EntityEingabe
		err string
	}
	m := eModell()
	einzeln := func(l *jsoncodecv2.EingabeLeser, f eGleichzeitigFall, art model.EingabeArt) erg {
		e, err := f.bau(m, art).mit(l)
		if err != nil {
			return erg{e, err.Error()}
		}
		return erg{e, ""}
	}
	faelle := eGleichzeitigFaelle()
	gleichzeitig := map[bool][][]erg{}
	for _, geteilt := range []bool{true, false} {
		l := jsoncodecv2.NewEingabe()
		ergebnisse := make([][]erg, 32)
		var wg sync.WaitGroup
		start := make(chan struct{})
		for g := range ergebnisse {
			wg.Go(func() {
				<-start
				for range 4 {
					for _, art := range eArten() {
						for _, f := range faelle {
							leser := l
							if !geteilt {
								leser = jsoncodecv2.NewEingabe()
							}
							ergebnisse[g] = append(ergebnisse[g], einzeln(leser, f, art))
						}
					}
				}
			})
		}
		close(start)
		wg.Wait()
		gleichzeitig[geteilt] = ergebnisse
	}
	var soll []erg
	ursachen := map[model.EingabeUrsache]bool{}
	for _, art := range eArten() {
		for _, f := range faelle {
			soll = append(soll, einzeln(jsoncodecv2.NewEingabe(), f, art))
			var ef *model.EingabeFehler
			if _, err := f.bau(m, art).los(); errors.As(err, &ef) {
				ursachen[ef.Ursache] = true
			}
		}
	}
	if len(ursachen) != 17 {
		t.Errorf("Ursachen der Zweige %d, erwartet 17", len(ursachen))
	}
	for geteilt, ergebnisse := range gleichzeitig {
		abweichend, aufrufe := 0, 0
		for _, eg := range ergebnisse {
			for i, got := range eg {
				aufrufe++
				if !reflect.DeepEqual(got, soll[i%len(soll)]) {
					abweichend++
				}
			}
		}
		if abweichend != 0 || aufrufe != 32*4*len(soll) {
			t.Errorf("geteilt %v: %d von %d Aufrufen weichen vom einzelnen Aufruf ab", geteilt, abweichend, aufrufe)
		}
	}
}

// TestEingabeKeinZustand hält E17 ohne Nebenläufigkeit: derselbe Leser liefert für die drei Arten in beiden Folgen und für zwei
// Modelle mit demselben Set im Wechsel das Ergebnis der Tabelle (ein Zustand im Paket oder ein Cache nach dem Namen des Sets träfe
// es). Menge 3 × 2 × 3 + 2 × 3 × 8.
func TestEingabeKeinZustand(t *testing.T) {
	l := jsoncodecv2.NewEingabe()
	arten := eArten()
	idS := []model.PropertyWert{pw("Id", model.ArtInt32, "1"), pw("S", model.ArtString, "x")}
	n := 0
	for _, folge := range [][]model.EingabeArt{arten, {arten[2], arten[1], arten[0]}} {
		for _, art := range folge {
			for _, body := range []string{`{"Id":1,"S":"x"}`, `{"d":{"S":"x"}}`, `{}`} {
				got, err := eA("Ws", art, body).mit(l)
				switch {
				case body != `{"Id":1,"S":"x"}` && art != model.EingabePatch:
					eFehler(t, body+" "+string(art), got, err, model.EingabeFehlend, map[bool]string{true: "/d/Id", false: "/Id"}[body != `{}`])
				case body == `{"Id":1,"S":"x"}`:
					eOK(t, body, got, err, model.EntityEingabe{Typ: "Ns.W", Schluessel: "1", Properties: idS})
				case body == `{}`:
					eOK(t, body, got, err, model.EntityEingabe{Typ: "Ns.W"})
				default:
					eOK(t, body, got, err, model.EntityEingabe{Typ: "Ns.W", Properties: idS[1:]})
				}
				n++
			}
		}
	}
	m2 := model.NeuesServiceModel("2.0", []string{"Ns"}, []model.EntityType{{Name: "Ns.W", Keys: []string{"Id"},
		Properties: []model.Property{prop("Id", "Edm.Int32", false), prop("S", "Edm.Int32", true)}}}, []model.EntitySet{{Name: "Ws", EntityType: "Ns.W"}}, nil)
	modelle := []struct {
		m       model.ServiceModel
		body    string
		ursache model.EingabeUrsache
		props   []model.PropertyWert
	}{
		{eModell(), `{"Id":1,"S":"x"}`, "", idS}, {m2, `{"Id":1,"S":"x"}`, model.EingabeTyp, nil},
		{m2, `{"Id":1,"S":5}`, "", []model.PropertyWert{pw("Id", model.ArtInt32, "1"), pw("S", model.ArtInt32, "5")}},
		{eModell(), `{"Id":1,"S":5}`, model.EingabeTyp, nil},
	}
	for _, reihe := range [][]int{{0, 1, 2, 3, 0, 1, 2, 3}, {3, 2, 1, 0, 3, 2, 1, 0}} {
		for _, art := range arten {
			for _, i := range reihe {
				c := modelle[i]
				got, err := eAm(c.m, "Ws", art, c.body).mit(l)
				if c.ursache != "" {
					eFehler(t, "Modell "+eP(i), got, err, c.ursache, "/S")
				} else {
					eOK(t, "Modell "+eP(i), got, err, model.EntityEingabe{Typ: "Ns.W", Schluessel: "1", Properties: c.props})
				}
				n++
			}
		}
	}
	if n != 18+48 {
		t.Errorf("Menge %d, erwartet 66", n)
	}
}

// TestEingabeOhneZustand hält E1: der Leser hat kein Feld und erfüllt den Port (Prüfung zur Übersetzungszeit in
// eingabe_helfer_test.go).
func TestEingabeOhneZustand(t *testing.T) {
	if n := reflect.TypeFor[jsoncodecv2.EingabeLeser]().NumField(); n != 0 || jsoncodecv2.NewEingabe() == nil {
		t.Errorf("EingabeLeser hat %d Felder oder NewEingabe liefert nil", n)
	}
}

// eGegenstueck schreibt e mit dem Schreiber und liest die Ausgabe mit EingabePut (E18, SPEC-172 Nr. 8 h).
func eGegenstueck(t *testing.T, was, set string, e model.Entity) {
	t.Helper()
	var b strings.Builder
	if _, err := jsoncodecv2.NewSchreiber().SchreibeEntity(context.Background(), &b, testModell(), model.EntityAntwort{Wurzel: wurzel, Set: set, Entity: e}); err != nil {
		t.Fatalf("%s: Schreiber %v", was, err)
	}
	got, err := eAm(testModell(), set, model.EingabePut, b.String()).los()
	eOK(t, was+" "+b.String(), got, err, model.EntityEingabe{Typ: e.Typ, Schluessel: e.Schluessel, Properties: slices.Clone(e.Properties)})
}

// TestEingabeGegenstueck hält E18: die Ausgabe des Schreibers für eine Entity liest der Leser mit `EingabePut` zu Typ, Schlüssel und
// Properties der Ausgabe, für jede gültige Form der sieben Typen (nicht nullbar und nullbar), `null`, `[REDACTED]`, abgeleitete
// Typen und Schlüssel der sieben Typen.
func TestEingabeGegenstueck(t *testing.T) {
	_, namen := siebenTypen()
	alleSieben := func(ersetze string, w model.PropertyWert) model.Entity {
		werte := map[string]model.PropertyWert{"S": pw("S", model.ArtString, "k"), "B": pw("B", model.ArtBoolean, "true"), "I32": pw("I32", model.ArtInt32, "1"),
			"I64": pw("I64", model.ArtInt64, "2"), "Dec": pw("Dec", model.ArtDecimal, "3"), "G": pw("G", model.ArtGUID, eGUID), "T": pw("T", model.ArtDateTimeOffset, "1970-01-01T00:00:00Z")}
		var props []model.PropertyWert
		ersetzt := false
		for _, n := range namen {
			if n == ersetze {
				props, ersetzt = append(props, w), true
			} else {
				props = append(props, werte[n])
			}
		}
		if !ersetzt {
			props = append(props, w) // die nullbaren stehen im Modell hinter den sieben
		}
		lit := "'k'"
		if ersetze == "S" {
			lit = "'" + strings.ReplaceAll(w.Wert.Text, "'", "''") + "'"
		}
		return model.Entity{Typ: "Ns.Alle", Schluessel: lit, Properties: props}
	}
	n := 0
	for _, m := range artMengen() {
		for _, g := range m.gueltig {
			if m.prop != "S" || !strings.ContainsRune(g.text, 0) { // S ist der Schlüssel von Alle und trägt kein U+0000
				eGegenstueck(t, m.prop+" "+g.text, "Alles", alleSieben(m.prop, pw(m.prop, m.art, g.text)))
				n++
			}
			eGegenstueck(t, "N"+m.prop+" "+g.text, "Alles", alleSieben("N"+m.prop, pw("N"+m.prop, m.art, g.text)))
			n++
		}
		eGegenstueck(t, "N"+m.prop+" null", "Alles", alleSieben("N"+m.prop, pw("N"+m.prop, model.ArtNull, "")))
		n++
	}
	eGegenstueck(t, "Marker", "Alles", alleSieben("NS", pw("NS", model.ArtString, "[REDACTED]")))
	for _, typ := range []string{"Ns.Sonder", "Ns.Sonder2"} {
		eGegenstueck(t, typ, "Produkte", model.Entity{Typ: typ, Schluessel: "1", Properties: []model.PropertyWert{pw("Id", model.ArtInt32, "1"), pw("Name", model.ArtString, "A"), pw("Extra", model.ArtString, "e")}})
	}
	literal := map[string]string{"S": "'o''k'", "B": "true", "I32": "42", "I64": "-1", "Dec": "1.5", "G": eGUID, "T": "2020-01-01T00:00:00.5Z"}
	werte := map[string]model.PropertyWert{"S": pw("K", model.ArtString, "o'k"), "B": pw("K", model.ArtBoolean, "true"), "I32": pw("K", model.ArtInt32, "42"),
		"I64": pw("K", model.ArtInt64, "-1"), "Dec": pw("K", model.ArtDecimal, "1.5"), "G": pw("K", model.ArtGUID, eGUID), "T": pw("K", model.ArtDateTimeOffset, "2020-01-01T00:00:00.5Z")}
	for _, name := range namen {
		eGegenstueck(t, "Schlüssel "+name, "K"+name, model.Entity{Typ: "Ns.K" + name, Schluessel: literal[name], Properties: []model.PropertyWert{werte[name]}})
	}
	if n != 68 {
		t.Errorf("Wert-Zellen %d, erwartet 68", n)
	}
}
