package main

import (
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"math"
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
	t.Parallel()
	for _, m := range []struct{ lint, bau int }{{4, 0}, {0, 4}, {3, 3}, {4, 1}, {1, 4}} {
		t.Run(strconv.Itoa(m.lint)+"-lint-"+strconv.Itoa(m.bau)+"-bau", func(t *testing.T) {
			t.Parallel()
			h := neuerHalter()
			stufenweise(t, h, 8, 8, h.mischung(m.lint, m.bau, 0))
		})
	}
}

// Z2: die Zahl der speicherschweren folgt nicht der Gesamtzahl: auch bei sehr vielen Plätzen stehen
// nie mehr als zwei in den Fakes (Nr. 2).
func TestZweiSpeicherschwereAuchBeiVielenPlaetzen(t *testing.T) {
	t.Parallel()
	for _, plaetze := range []int{30, 1000, math.MaxInt} {
		t.Run(strconv.Itoa(plaetze)+"-plaetze", func(t *testing.T) {
			t.Parallel()
			h := neuerHalter()
			stufenweise(t, h, plaetze, plaetze, h.mischung(3, 3, 2))
		})
	}
}

// Z3: der Platz gilt vom Bau (bei lint vom Gate) bis zum Ende der Nachprüfung (Nr. 5).
func TestPlatzGiltBisZumEndeDerNachpruefung(t *testing.T) {
	t.Parallel()
	for _, art := range []struct {
		name   string
		neu    func(string) Fall
		phasen []string
	}{
		{"bau", bauFall, []string{phaseBau, phaseGate, phaseNach}},
		{"lint", lintFall, []string{phaseGate, phaseNach}},
	} {
		t.Run(art.name, func(t *testing.T) {
			t.Parallel()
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
	t.Parallel()
	for _, plaetze := range []int{1, 3, 5} {
		for _, m := range []struct{ lint, bau, leicht int }{{2, 2, 0}, {0, 0, 7}, {2, 2, 4}} {
			t.Run(strconv.Itoa(plaetze)+"-plaetze-"+strconv.Itoa(m.lint+m.bau)+"-schwer-"+strconv.Itoa(m.leicht)+"-leicht", func(t *testing.T) {
				t.Parallel()
				h := neuerHalter()
				stufenweise(t, h, plaetze, plaetze, h.mischung(m.lint, m.bau, m.leicht))
			})
		}
	}
}

// Z5: der Nullwert von Plaetze bedeutet runtime.NumCPU(); der Lauf der Gegenproben setzt ihn nicht.
func TestOhneAngabeGeltenSoVielePlaetzeWieKerne(t *testing.T) {
	t.Parallel()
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
	t.Parallel()
	for _, plaetze := range []int{3, 5} {
		t.Run(strconv.Itoa(plaetze)+"-plaetze", func(t *testing.T) {
			t.Parallel()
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

// Die festgehaltenen Stellen stehen so, wie quelltext sie liefert: gofmt-Form ohne Kommentare und
// Leerzeilen. Wer eine dieser Stellen ändert, liest die Zusage (SPEC-102, Begrenzung) und zieht den
// Text hier nach.
const (
	festStarte = `func starte(frist time.Duration, dir string, env []string, name string, args ...string) (int, string, bool) {
	code, out, _, abgelaufen := starteStroeme(frist, dir, env, false, name, args...)
	return code, out, abgelaufen
}`

	festStarteStroeme = `func starteStroeme(frist time.Duration, dir string, env []string, getrennt bool, name string, args ...string) (code int, out, errOut string, abgelaufen bool) {
	ctx, stop := context.WithTimeout(context.Background(), frist)
	defer stop()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = 5 * time.Second
	var buf, bufErr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &buf, &buf
	if getrennt {
		cmd.Stderr = &bufErr
	}
	err := cmd.Run()
	if ctx.Err() != nil {
		return -1, buf.String(), bufErr.String(), true
	}
	var ee *exec.ExitError
	switch {
	case err == nil:
		return 0, buf.String(), bufErr.String(), false
	case errors.As(err, &ee):
		return ee.ExitCode(), buf.String(), bufErr.String(), false
	default:
		return -1, err.Error(), "", false
	}
}`

	festSpeicherschwer = `func speicherschwer(f Fall) bool { return f.Gate == gateLint || f.Bau != nil }`

	// festPlaetze ist der Rest von fahre ab der Zuweisung an erg: Zahl und Reihenfolge der Plätze.
	festPlaetze = `erg = make([]Ergebnis, len(fs))
	plaetze := u.Plaetze
	if plaetze == 0 {
		plaetze = runtime.NumCPU()
	}
	sem := make(chan struct{}, plaetze)
	schwer := make(chan struct{}, schwerePlaetze)
	var wg sync.WaitGroup
	for i := range fs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if speicherschwer(fs[i]) {
				schwer <- struct{}{}
				defer func() { <-schwer }()
			}
			sem <- struct{}{}
			defer func() { <-sem }()
			erg[i] = fuehreFall(u, fs[i], dirs[i], tmps[i])
		}()
	}
	wg.Wait()
	return erg, nil
}`
)

// quelltext liefert die Funktion name aus main.go ohne Kommentare und Leerzeilen.
func quelltext(t *testing.T, name string) string {
	t.Helper()
	fset := token.NewFileSet()
	datei, err := parser.ParseFile(fset, "main.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range datei.Decls {
		if fd, ok := d.(*ast.FuncDecl); ok && fd.Name.Name == name {
			var b strings.Builder
			if err := format.Node(&b, fset, fd); err != nil {
				t.Fatal(err)
			}
			var zeilen []string
			for z := range strings.SplitSeq(b.String(), "\n") {
				if strings.TrimSpace(z) != "" {
					zeilen = append(zeilen, z)
				}
			}
			return strings.Join(zeilen, "\n")
		}
	}
	t.Fatalf("main.go führt keine Funktion %s", name)
	return ""
}

func gleichFest(t *testing.T, stelle, ist, fest string) {
	t.Helper()
	if ist != fest {
		t.Errorf("%s weicht von der festgehaltenen Fassung ab; ist:\n%s", stelle, ist)
	}
}

// modulQuellen liest die Quelldateien des Moduls ohne Tests.
func modulQuellen(t *testing.T) (*token.FileSet, []*ast.File) {
	t.Helper()
	eintraege, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	var dateien []*ast.File
	for _, e := range eintraege {
		n := e.Name()
		if e.IsDir() || !strings.HasSuffix(n, ".go") || strings.HasSuffix(n, "_test.go") {
			continue
		}
		datei, err := parser.ParseFile(fset, n, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		dateien = append(dateien, datei)
	}
	if len(dateien) < 10 {
		t.Fatalf("%d Quelldateien gelesen, erwartet mindestens 10", len(dateien))
	}
	return fset, dateien
}

// deklarationen zählt je Name die Stellen, die ihn einführen: Konstante, Variable, Kurzdeklaration,
// range, Parameter, Ergebnis, Feld, Funktion und Typ.
func deklarationen(dateien []*ast.File) map[string]int {
	anzahl := map[string]int{}
	zaehle := func(namen ...ast.Expr) {
		for _, n := range namen {
			if id, ok := n.(*ast.Ident); ok {
				anzahl[id.Name]++
			}
		}
	}
	for _, datei := range dateien {
		ast.Inspect(datei, func(k ast.Node) bool {
			switch x := k.(type) {
			case *ast.ValueSpec:
				for _, id := range x.Names {
					zaehle(id)
				}
			case *ast.Field:
				for _, id := range x.Names {
					zaehle(id)
				}
			case *ast.AssignStmt:
				if x.Tok == token.DEFINE {
					zaehle(x.Lhs...)
				}
			case *ast.RangeStmt:
				if x.Tok == token.DEFINE {
					zaehle(x.Key, x.Value)
				}
			case *ast.FuncDecl:
				zaehle(x.Name)
			case *ast.TypeSpec:
				zaehle(x.Name)
			}
			return true
		})
	}
	return anzahl
}

// gleichKonstante verlangt, dass name eine Konstante auf Paketebene ist, deren Wert als wert
// geschrieben steht.
func gleichKonstante(t *testing.T, fset *token.FileSet, dateien []*ast.File, name, wert string) {
	t.Helper()
	var geschrieben []string
	for _, datei := range dateien {
		for _, d := range datei.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok || gd.Tok != token.CONST {
				continue
			}
			for _, spec := range gd.Specs {
				vs, istWert := spec.(*ast.ValueSpec)
				if !istWert {
					continue
				}
				for i, ausdruck := range vs.Values {
					if vs.Names[i].Name != name {
						continue
					}
					var b strings.Builder
					if err := format.Node(&b, fset, ausdruck); err != nil {
						t.Fatal(err)
					}
					geschrieben = append(geschrieben, b.String())
				}
			}
		}
	}
	if !slices.Equal(geschrieben, []string{wert}) {
		t.Errorf("%s ist keine Konstante mit dem Wert %s; als Konstante geschrieben: %q", name, wert, geschrieben)
	}
}

// aufrufe zählt je Name der Menge seine Aufrufe und nennt jede Stelle, an der er anders steht als
// in seiner Deklaration oder als gerufene Funktion.
func aufrufe(fset *token.FileSet, dateien []*ast.File, menge ...string) (anzahl map[string]int, andere []string) {
	anzahl = map[string]int{}
	for _, datei := range dateien {
		erlaubt := map[*ast.Ident]bool{}
		ast.Inspect(datei, func(k ast.Node) bool {
			switch x := k.(type) {
			case *ast.FuncDecl:
				erlaubt[x.Name] = true
			case *ast.CallExpr:
				if id, ok := x.Fun.(*ast.Ident); ok && slices.Contains(menge, id.Name) {
					erlaubt[id] = true
					anzahl[id.Name]++
				}
			case *ast.Ident:
				if slices.Contains(menge, x.Name) && !erlaubt[x] {
					andere = append(andere, fset.Position(x.Pos()).String()+": "+x.Name)
				}
			}
			return true
		})
	}
	return anzahl, andere
}

// fristVerstoesse nennt in einer Quelldatei jeden Weg zu einer weiteren Frist oder Uhr: ein Import
// außerhalb der aufgezählten Pakete oder umbenannt, außerhalb von starteStroeme ein Bezeichner aus
// context oder syscall, aus time außer Second und Duration, aus os/exec außer LookPath.
func fristVerstoesse(fset *token.FileSet, datei *ast.File) (verstoesse []string) {
	importe := []string{
		"archive/tar", "bytes", "context", "crypto/sha256", "errors", "fmt", "io", "io/fs", "os", "os/exec",
		"path", "path/filepath", "regexp", "runtime", "slices", "sort", "strconv", "strings", "sync",
		"syscall", "time",
	}
	nur := map[string][]string{"context": nil, "syscall": nil, "time": {"Second", "Duration"}, "exec": {"LookPath"}}
	for _, im := range datei.Imports {
		if im.Name != nil || !slices.Contains(importe, strings.Trim(im.Path.Value, `"`)) {
			verstoesse = append(verstoesse, fset.Position(im.Pos()).String()+": Import "+im.Path.Value)
		}
	}
	for _, d := range datei.Decls {
		if fd, ok := d.(*ast.FuncDecl); ok && fd.Name.Name == "starteStroeme" {
			continue
		}
		ast.Inspect(d, func(k ast.Node) bool {
			s, ok := k.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			paket, ok := s.X.(*ast.Ident)
			if !ok {
				return true
			}
			if namen, begrenzt := nur[paket.Name]; begrenzt && !slices.Contains(namen, s.Sel.Name) {
				verstoesse = append(verstoesse, fset.Position(s.Pos()).String()+": "+paket.Name+"."+s.Sel.Name)
			}
			return true
		})
	}
	return verstoesse
}

// Z7: die Frist beginnt mit dem Prozess, nicht mit dem Warten, und es gibt keine zweite (Nr. 6).
// Gelesen wird der Quelltext ohne Tests: starte und starteStroeme sind die festgehaltenen, sonst
// gilt fristVerstoesse, starte und starteStroeme stehen nur als Aufruf, und fallFrist ist einmal
// deklariert, als Konstante mit dem Wert 120 * time.Second. Ungeprüft: eine Zeitgrenze, die ein
// gestartetes Programm selbst setzt (Programm, Argumente, Umgebung und Skripte der Aufrufe).
func TestNurDerProzessHatEineFrist(t *testing.T) {
	gleichFest(t, "starte", quelltext(t, "starte"), festStarte)
	gleichFest(t, "starteStroeme", quelltext(t, "starteStroeme"), festStarteStroeme)
	fset, dateien := modulQuellen(t)
	for _, datei := range dateien {
		for _, v := range fristVerstoesse(fset, datei) {
			t.Errorf("Weg zu einer weiteren Frist oder Uhr: %s", v)
		}
	}
	if _, andere := aufrufe(fset, dateien, "starte", "starteStroeme"); len(andere) != 0 {
		t.Errorf("nicht als Aufruf: %v", andere)
	}
	if n := deklarationen(dateien)["fallFrist"]; n != 1 {
		t.Errorf("fallFrist ist %d-mal deklariert, erwartet 1", n)
	}
	gleichKonstante(t, fset, dateien, "fallFrist", "120 * time.Second")
}

// Nr. 2: die Zahl der speicherschweren folgt weder Speicher noch Kernen und keiner Einstellung.
// Gelesen wird der Quelltext ohne Tests: speicherschwer und der Rest von fahre ab den Plätzen sind
// die festgehaltenen, schwerePlaetze und speicherschwer sind je einmal deklariert, schwerePlaetze
// als Konstante mit dem Wert 2, und fahre und fuehreFall haben je genau einen Aufruf und stehen
// sonst nur in ihrer Deklaration. Ungeprüft: ein Ausführer an den Plätzen vorbei, der fuehreFall
// nachbaut statt es zu rufen, und ein Aufbau um den Aufruf von fahre oder run, der ihn mehrfach
// zugleich fährt.
func TestZahlDerSpeicherschwerenWirdNichtAbgeleitet(t *testing.T) {
	gleichFest(t, "speicherschwer", quelltext(t, "speicherschwer"), festSpeicherschwer)
	fahrt := quelltext(t, "fahre")
	_, rest, ok := strings.Cut(fahrt, "\terg = make(")
	if !ok {
		t.Fatalf("fahre weist erg nicht mit make zu:\n%s", fahrt)
	}
	gleichFest(t, "fahre ab erg", "erg = make("+rest, festPlaetze)
	fset, dateien := modulQuellen(t)
	deklariert := deklarationen(dateien)
	for _, name := range []string{"schwerePlaetze", "speicherschwer"} {
		if deklariert[name] != 1 {
			t.Errorf("%s ist %d-mal deklariert, erwartet 1", name, deklariert[name])
		}
	}
	gleichKonstante(t, fset, dateien, "schwerePlaetze", "2")
	einmal := []string{"fahre", "fuehreFall"}
	anzahl, andere := aufrufe(fset, dateien, einmal...)
	for _, name := range einmal {
		if anzahl[name] != 1 {
			t.Errorf("%s: %d Aufrufe, erwartet genau 1", name, anzahl[name])
		}
	}
	if len(andere) != 0 {
		t.Errorf("nicht als Aufruf: %v", andere)
	}
}
