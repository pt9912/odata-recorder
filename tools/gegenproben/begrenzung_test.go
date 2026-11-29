package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Tests der Begrenzung gleichzeitiger Fälle (SPEC-102, Begrenzung). Haltepunkte sind die Fakes
// Befehl und Bauen der Umgebung und Nachher eines Falls: dort bleibt ein Fall stehen, bis der Test
// ihn freigibt, und der Test zählt, welche zugleich darin sind. Dass kein weiterer Fall ankommt,
// liest ein Test aus einer Ruhezeit ohne Ankunft.

const (
	phaseBau  = "bau"
	phaseGate = "gate"
	phaseNach = "nach"

	// ankunftFrist und endeFrist begrenzen allein das Warten eines Tests, damit er nicht hängt.
	ankunftFrist = 10 * time.Second
	endeFrist    = 10 * time.Second
	ruheLang     = 200 * time.Millisecond
	ruheKurz     = 20 * time.Millisecond
)

type halt struct {
	fall, phase string
	weiter      chan struct{}
}

type halter struct {
	an   chan halt
	ende chan struct{}
}

func neuerHalter() *halter {
	return &halter{an: make(chan halt, 4096), ende: make(chan struct{})}
}

// halte meldet den Fall an seinem Haltepunkt und wartet auf die Freigabe oder das Ende des Tests.
func (h *halter) halte(fall, phase string) {
	x := halt{fall: fall, phase: phase, weiter: make(chan struct{})}
	h.an <- x
	select {
	case <-x.weiter:
	case <-h.ende:
	}
}

func (h *halter) umgebung(plaetze int) Umgebung {
	return Umgebung{
		Aufraeumen: os.RemoveAll,
		Plaetze:    plaetze,
		Befehl: func(_ string, f Fall) (string, []string, string) {
			h.halte(f.Name, phaseGate)
			return "true", nil, ""
		},
		Bauen: func(_ string, b Bau) (string, []string) {
			h.halte(b.Version, phaseBau)
			return "true", nil
		},
	}
}

// starte fährt die Fälle nebenbei; am Ende des Tests laufen alle Haltepunkte durch.
func (h *halter) starte(t *testing.T, plaetze int, fs []Fall) <-chan []Ergebnis {
	t.Helper()
	fertig := make(chan []Ergebnis, 1)
	vorbei := make(chan struct{})
	wurzel := t.TempDir()
	go func() {
		defer close(vorbei)
		erg, err := fahre(h.umgebung(plaetze), fs, wurzel)
		if err != nil {
			t.Errorf("fahre: %v", err)
		}
		fertig <- erg
	}()
	t.Cleanup(func() {
		close(h.ende)
		select {
		case <-vorbei:
		case <-time.After(endeFrist):
			t.Error("fahre kehrt nicht zurück")
		}
	})
	return fertig
}

// warte nimmt n Haltepunkte an.
func (h *halter) warte(t *testing.T, n int) []halt {
	t.Helper()
	var erg []halt
	frist := time.After(ankunftFrist)
	for len(erg) < n {
		select {
		case x := <-h.an:
			erg = append(erg, x)
		case <-frist:
			t.Fatalf("nur %d von %d Haltepunkten erreicht: %v", len(erg), n, stellen(erg))
		}
	}
	return erg
}

// keiner prüft, dass in der Ruhezeit kein weiterer Haltepunkt erreicht wird.
func (h *halter) keiner(t *testing.T, ruhe time.Duration, wo string) {
	t.Helper()
	select {
	case x := <-h.an:
		t.Fatalf("%s: unerwartet erreicht %s:%s", wo, x.fall, x.phase)
	case <-time.After(ruhe):
	}
}

func stellen(hs []halt) []string {
	var erg []string
	for _, x := range hs {
		erg = append(erg, x.fall+":"+x.phase)
	}
	slices.Sort(erg)
	return erg
}

func gibFrei(hs []halt) {
	for _, x := range hs {
		close(x.weiter)
	}
}

func ende(t *testing.T, fertig <-chan []Ergebnis, n int) {
	t.Helper()
	select {
	case erg := <-fertig:
		if len(erg) != n {
			t.Fatalf("%d Ergebnisse, erwartet %d", len(erg), n)
		}
		for _, e := range erg {
			if e.Rot != "" {
				t.Fatalf("%s ist rot: %s", e.Name, e.Rot)
			}
		}
	case <-time.After(endeFrist):
		t.Fatal("die Fälle enden nicht")
	}
}

func lintFall(name string) Fall { return Fall{Name: name, Gate: gateLint, Wegwerfmodul: true} }

func leichtFall(name string) Fall { return Fall{Name: name, Gate: gateACheck, Wegwerfmodul: true} }

// bauFall trägt seinen Namen als Version, damit der Fake von Bauen den Fall erkennt.
func bauFall(name string) Fall {
	return Fall{Name: name, Gate: gatePruefung, Bau: &Bau{Version: name}, Wegwerfmodul: true}
}

func (h *halter) mitNachher(f Fall) Fall {
	name := f.Name
	f.Nachher = func(Lauf) string {
		h.halte(name, phaseNach)
		return ""
	}
	return f
}

// mischung liefert lint, bau und leichte Fälle; jeder zweite jeder Art hält auch in Nachher.
func (h *halter) mischung(lint, bau, leicht int) []Fall {
	var fs []Fall
	for _, art := range []struct {
		name string
		n    int
		neu  func(string) Fall
	}{{"lint", lint, lintFall}, {"bau", bau, bauFall}, {"leicht", leicht, leichtFall}} {
		for i := range art.n {
			f := art.neu(art.name + "-" + strconv.Itoa(i))
			if i%2 == 0 {
				f = h.mitNachher(f)
			}
			fs = append(fs, f)
		}
	}
	return fs
}

func haltepunkte(f Fall) int {
	n := 1
	if f.Bau != nil {
		n++
	}
	if f.Nachher != nil {
		n++
	}
	return n
}

// stufenweise gibt je Schritt einen gehaltenen Fall frei und prüft in jedem Stand, dass genau so
// viele Fälle in den Fakes stehen, wie grenze Gesamtplätze und zwei Plätze der speicherschweren
// zulassen. Die Klasse liest der Test am Namen (lint-, bau-), nicht an speicherschwer.
func stufenweise(t *testing.T, h *halter, plaetze, grenze int, fs []Fall) {
	t.Helper()
	fertig := h.starte(t, plaetze, fs)
	offen := map[string]int{}
	for _, f := range fs {
		offen[f.Name] = haltepunkte(f)
	}
	var drin []halt
	for schritt := 0; len(offen) > 0; schritt++ {
		schwer, leicht := 0, 0
		for name := range offen {
			if strings.HasPrefix(name, "leicht-") {
				leicht++
			} else {
				schwer++
			}
		}
		want := min(grenze, leicht+min(2, schwer))
		drin = append(drin, h.warte(t, want-len(drin))...)
		ruhe := ruheKurz
		if schritt == 0 {
			ruhe = ruheLang
		}
		h.keiner(t, ruhe, "Schritt "+strconv.Itoa(schritt)+" mit "+strings.Join(stellen(drin), " "))
		schwerDrin := 0
		for _, x := range drin {
			if !strings.HasPrefix(x.fall, "leicht-") {
				schwerDrin++
			}
		}
		if schwerDrin > 2 {
			t.Fatalf("%d speicherschwere zugleich: %v", schwerDrin, stellen(drin))
		}
		x := drin[0]
		drin = drin[1:]
		offen[x.fall]--
		if offen[x.fall] == 0 {
			delete(offen, x.fall)
		}
		close(x.weiter)
	}
	ende(t, fertig, len(fs))
}

// Z1: speicherschwer sind genau die Fälle von lint.sh und die mit Bau; das Orakel nennt sie nach
// Namen. Am Stand sind es 15 (SPEC-102, Begrenzung Nr. 1).
func TestSpeicherschwerSindLintUndBau(t *testing.T) {
	bauNamen := []string{"build/basis", "build/ohne-trimpath", "build/falsche-version"}
	lint, bau := 0, 0
	for _, f := range faelle() {
		istLint := strings.HasPrefix(f.Name, "lint/")
		istBau := slices.Contains(bauNamen, f.Name)
		if istLint {
			lint++
		}
		if istBau {
			bau++
		}
		if got := speicherschwer(f); got != (istLint || istBau) {
			t.Errorf("%s: speicherschwer = %v", f.Name, got)
		}
	}
	if lint != 12 || bau != 3 {
		t.Errorf("%d Fälle lint/* und %d mit Bau, erwartet 12 und 3", lint, bau)
	}
}

// Z2: zwei speicherschwere laufen zugleich, nie drei, je Art und gemischt (Nr. 2).
func TestHoechstensZweiSpeicherschwereZugleich(t *testing.T) {
	for _, m := range []struct{ lint, bau int }{{4, 0}, {0, 4}, {3, 3}, {4, 1}, {1, 4}} {
		t.Run(strconv.Itoa(m.lint)+"-lint-"+strconv.Itoa(m.bau)+"-bau", func(t *testing.T) {
			h := neuerHalter()
			stufenweise(t, h, 8, 8, h.mischung(m.lint, m.bau, 0))
		})
	}
}

// Z3: der Platz gilt vom Bau (bei lint vom Gate) bis zum Ende der Nachprüfung (Nr. 5).
func TestPlatzGiltBisZumEndeDerNachpruefung(t *testing.T) {
	for _, art := range []struct {
		name   string
		neu    func(string) Fall
		phasen []string
	}{
		{"bau", bauFall, []string{phaseBau, phaseGate, phaseNach}},
		{"lint", lintFall, []string{phaseGate, phaseNach}},
	} {
		t.Run(art.name, func(t *testing.T) {
			h := neuerHalter()
			var fs []Fall
			for i := range 3 {
				fs = append(fs, h.mitNachher(art.neu(art.name+"-"+strconv.Itoa(i))))
			}
			fertig := h.starte(t, 8, fs)
			var erste []string
			for i, phase := range art.phasen {
				drin := h.warte(t, 2)
				h.keiner(t, ruheLang, "zwei Fälle in "+phase)
				namen := []string{drin[0].fall, drin[1].fall}
				slices.Sort(namen)
				if i == 0 {
					erste = namen
				}
				if !slices.Equal(namen, erste) || drin[0].phase != phase || drin[1].phase != phase {
					t.Fatalf("in %s stehen %v, erwartet %v", phase, stellen(drin), erste)
				}
				// Einer nach dem anderen: auch zwischen zwei Freigaben beginnt kein dritter.
				if i < len(art.phasen)-1 {
					gibFrei(drin)
				} else {
					gibFrei(drin[:1])
					dritter := h.warte(t, 1)
					h.keiner(t, ruheKurz, "nach einer Freigabe")
					if slices.Contains(erste, dritter[0].fall) || dritter[0].phase != art.phasen[0] {
						t.Fatalf("nach der Freigabe erreicht %v", stellen(dritter))
					}
					gibFrei(drin[1:])
					gibFrei(dritter)
				}
			}
			for range len(art.phasen) - 1 {
				gibFrei(h.warte(t, 1))
			}
			ende(t, fertig, len(fs))
		})
	}
}

// Z4: der Platz wird bei jedem Ausgang frei, für jede Klasse; auch der Gesamtplatz (Nr. 5, Nr. 7).
// Eine abgelaufene Frist nimmt denselben Rückweg wie ein roter Fall und ist hier nicht gefahren.
func TestPlatzWirdBeiJedemAusgangFrei(t *testing.T) {
	type ausgang struct {
		name      string
		bau, gate []string // Programm und Argumente von Bauen bzw. Befehl
		wantExit  int
		wantText  []string
		nachher   string
		grund     string // Teiltext von Rot, leer: grün
		nurBau    bool
	}
	gut, schlecht := []string{"true"}, []string{"false"}
	fehlt := []string{"gibt-es-nicht-gegenproben"}
	signal := []string{"sh", "-c", "kill -9 $$"}
	ausgaenge := []ausgang{
		{name: "gruen", bau: gut, gate: gut},
		{name: "gate-rot", bau: gut, gate: schlecht, grund: "erlaubter Fall abgelehnt"},
		{name: "verstoss-nicht-gemeldet", bau: gut, gate: gut, wantExit: 1, grund: "Verstoß nicht gemeldet"},
		{name: "anderer-exit", bau: gut, gate: schlecht, wantExit: 2, grund: "erwartet Exit 2"},
		{name: "text-fehlt", bau: gut, gate: schlecht, wantExit: 1, wantText: []string{"x"}, grund: "nennt"},
		{name: "gate-nicht-startbar", bau: gut, gate: fehlt, grund: "Exit -1"},
		{name: "gate-vom-signal-beendet", bau: gut, gate: signal, grund: "erlaubter Fall abgelehnt (Exit -1)"},
		{name: "nachher-rot", bau: gut, gate: gut, nachher: "Protokoll", grund: "Protokoll"},
		{name: "bau-scheitert", bau: schlecht, gate: gut, grund: "Bau des Binary scheitert", nurBau: true},
		{name: "bau-nicht-startbar", bau: fehlt, gate: gut, grund: "Bau des Binary scheitert", nurBau: true},
		{name: "bau-vom-signal-beendet", bau: signal, gate: gut, grund: "Bau des Binary scheitert", nurBau: true},
	}
	gefahren := 0
	for _, klasse := range []string{"lint", "bau", "leicht"} {
		for _, a := range ausgaenge {
			if a.nurBau && klasse != "bau" {
				continue
			}
			gefahren++
			var fs []Fall
			for i := range 5 {
				name := a.name + "-" + strconv.Itoa(i)
				var f Fall
				switch klasse {
				case "lint":
					f = lintFall(name)
				case "bau":
					f = bauFall(name)
				default:
					f = leichtFall(name)
				}
				f.WantExit, f.WantText = a.wantExit, a.wantText
				if a.nachher != "" {
					f.Nachher = func(Lauf) string { return a.nachher }
				}
				fs = append(fs, f)
			}
			fs = append(fs, lintFall("danach-0"), lintFall("danach-1"), lintFall("danach-2"))
			u := Umgebung{
				Aufraeumen: os.RemoveAll,
				Plaetze:    3,
				Befehl: func(_ string, f Fall) (string, []string, string) {
					if strings.HasPrefix(f.Name, "danach-") {
						return "true", nil, ""
					}
					return a.gate[0], a.gate[1:], ""
				},
				Bauen: func(string, Bau) (string, []string) { return a.bau[0], a.bau[1:] },
			}
			fertig := make(chan []Ergebnis, 1)
			wurzel := t.TempDir()
			go func() {
				erg, err := fahre(u, fs, wurzel)
				if err != nil {
					t.Errorf("fahre: %v", err)
				}
				fertig <- erg
			}()
			var erg []Ergebnis
			select {
			case erg = <-fertig:
			case <-time.After(endeFrist):
				t.Fatalf("%s/%s: die Fälle enden nicht, ein Platz blieb belegt", klasse, a.name)
			}
			if len(erg) != len(fs) {
				t.Fatalf("%s/%s: %d Ergebnisse", klasse, a.name, len(erg))
			}
			for i, e := range erg {
				switch {
				case i >= 5 || a.grund == "":
					if e.Rot != "" {
						t.Fatalf("%s/%s: %s ist rot: %s", klasse, a.name, e.Name, e.Rot)
					}
				case !strings.Contains(e.Rot, a.grund) || strings.Contains(e.Rot, "Zeit überschritten"):
					t.Fatalf("%s/%s: %s: Rot = %q, erwartet %q", klasse, a.name, e.Name, e.Rot, a.grund)
				}
			}
		}
	}
	if gefahren != 27 {
		t.Fatalf("%d Paare aus Klasse und Ausgang gefahren, erwartet 27", gefahren)
	}
}

// Z5: insgesamt höchstens so viele wie Plätze, speicherschwere zählen mit; bei einem Platz läuft
// einer; ohne speicherschweren Fall wirkt allein die Gesamtzahl (Nr. 3, Nr. 7).
func TestGesamtzahlZaehltSpeicherschwereMit(t *testing.T) {
	for _, plaetze := range []int{1, 3, 5} {
		for _, m := range []struct{ lint, bau, leicht int }{{2, 2, 0}, {0, 0, 7}, {2, 2, 4}} {
			t.Run(strconv.Itoa(plaetze)+"-plaetze-"+strconv.Itoa(m.lint+m.bau)+"-schwer-"+strconv.Itoa(m.leicht)+"-leicht", func(t *testing.T) {
				h := neuerHalter()
				stufenweise(t, h, plaetze, plaetze, h.mischung(m.lint, m.bau, m.leicht))
			})
		}
	}
}

// Z5: der Nullwert von Plaetze bedeutet runtime.NumCPU(); der Lauf der Gegenproben setzt ihn nicht.
func TestOhneAngabeGeltenSoVielePlaetzeWieKerne(t *testing.T) {
	if got := standard().Plaetze; got != 0 {
		t.Fatalf("standard().Plaetze = %d, erwartet 0", got)
	}
	h := neuerHalter()
	n := runtime.NumCPU()
	stufenweise(t, h, 0, n, h.mischung(0, 0, n+2))
}

// Z6: ein wartender speicherschwerer belegt keinen Gesamtplatz (Nr. 4): bei P Plätzen und weit mehr
// gehaltenen speicherschweren stehen alle P-2 übrigen zugleich in den Fakes.
func TestWartendeBelegenKeinenGesamtplatz(t *testing.T) {
	for _, plaetze := range []int{3, 5} {
		t.Run(strconv.Itoa(plaetze)+"-plaetze", func(t *testing.T) {
			var fs []Fall
			offen := map[string]bool{}
			for i := range 120 {
				if i == 60 {
					for k := range plaetze - 2 {
						name := "leicht-" + strconv.Itoa(k)
						offen[name] = true
						fs = append(fs, leichtFall(name))
					}
				}
				if i%2 == 0 {
					fs = append(fs, lintFall("lint-"+strconv.Itoa(i)))
				} else {
					fs = append(fs, bauFall("bau-"+strconv.Itoa(i)))
				}
			}
			h := neuerHalter()
			h.starte(t, plaetze, fs)
			drin := h.warte(t, plaetze)
			h.keiner(t, ruheKurz, "alle Plätze belegt")
			for _, x := range drin {
				delete(offen, x.fall)
			}
			if len(offen) != 0 {
				t.Fatalf("nicht zugleich in den Fakes: %v; dort stehen %v", offen, stellen(drin))
			}
		})
	}
}

// Nr. 2: die Zahl der Plätze der speicherschweren ist fest.
func TestZahlDerSpeicherschwerenIstZwei(t *testing.T) {
	if schwerePlaetze != 2 {
		t.Fatalf("schwerePlaetze = %d, erwartet 2", schwerePlaetze)
	}
}

// Nr. 7 und Raster: eine leere Fallliste verlangt keinen Platz und endet.
func TestLeereFalllisteEndet(t *testing.T) {
	h := neuerHalter()
	fertig := h.starte(t, 1, []Fall{})
	ende(t, fertig, 0)
	h.keiner(t, ruheKurz, "ohne Fall")
}

// uhrVerstoesse nennt in einer Quelldatei jede Stelle, die eine eigene Frist oder Uhr anlegen kann:
// ein Bezeichner aus context außerhalb von starteStroeme, einer aus time außer Second und Duration,
// ein umbenannter Import beider. fristen zählt context.WithTimeout(context.Background(), frist).
func uhrVerstoesse(fset *token.FileSet, datei *ast.File) (verstoesse []string, fristen int) {
	for _, im := range datei.Imports {
		if (im.Path.Value == `"context"` || im.Path.Value == `"time"`) && im.Name != nil {
			verstoesse = append(verstoesse, fset.Position(im.Pos()).String()+": umbenannter Import "+im.Path.Value)
		}
	}
	for _, d := range datei.Decls {
		fd, istFunktion := d.(*ast.FuncDecl)
		inStarte := istFunktion && fd.Name.Name == "starteStroeme"
		ast.Inspect(d, func(k ast.Node) bool {
			if c, ok := k.(*ast.CallExpr); ok && inStarte && istFristAusHintergrund(c) {
				fristen++
			}
			s, ok := k.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			paket, ok := s.X.(*ast.Ident)
			if !ok {
				return true
			}
			name := paket.Name + "." + s.Sel.Name
			erlaubt := paket.Name != "context" && paket.Name != "time" ||
				name == "time.Second" || name == "time.Duration" ||
				inStarte && (name == "context.WithTimeout" || name == "context.Background")
			if !erlaubt {
				verstoesse = append(verstoesse, fset.Position(s.Pos()).String()+": "+name)
			}
			return true
		})
	}
	return verstoesse, fristen
}

func istFristAusHintergrund(c *ast.CallExpr) bool {
	if !istSelektor(c.Fun, "context", "WithTimeout") || len(c.Args) != 2 {
		return false
	}
	eltern, ok := c.Args[0].(*ast.CallExpr)
	frist, istName := c.Args[1].(*ast.Ident)
	return ok && istSelektor(eltern.Fun, "context", "Background") && istName && frist.Name == "frist"
}

func istSelektor(e ast.Expr, paket, name string) bool {
	s, ok := e.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	p, ok := s.X.(*ast.Ident)
	return ok && p.Name == paket && s.Sel.Name == name
}

// Z7: die Frist beginnt mit dem Prozess, nicht mit dem Warten (Nr. 6). Gelesen wird der Quelltext
// ohne Tests: die einzige Frist ist die in starteStroeme aus seinem Parameter, und kein anderer
// Bezeichner aus context oder time legt eine Uhr an. Ungeprüft: ein überdecktes fallFrist, eine
// Zeitgrenze über ein anderes Paket oder Programm.
func TestNurDerProzessHatEineFrist(t *testing.T) {
	eintraege, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	dateien, fristen := 0, 0
	for _, e := range eintraege {
		n := e.Name()
		if e.IsDir() || !strings.HasSuffix(n, ".go") || strings.HasSuffix(n, "_test.go") {
			continue
		}
		datei, err := parser.ParseFile(fset, n, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		dateien++
		verstoesse, f := uhrVerstoesse(fset, datei)
		fristen += f
		for _, v := range verstoesse {
			t.Errorf("eigene Frist oder Uhr: %s", v)
		}
	}
	if dateien < 10 || fristen != 1 {
		t.Fatalf("%d Quelldateien gelesen und %d Fristen aus dem Parameter, erwartet mindestens 10 und 1", dateien, fristen)
	}
}
