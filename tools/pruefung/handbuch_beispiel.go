package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"unicode/utf8"
)

// ergebnis ist der Lauf des Binary: beide Ströme getrennt, der Ausgangswert, ob ein Signal den
// Prozess beendete, ob die Zeitgrenze ihn beendete und, bei einem Lauf mit Ablauf, ob die Zeilen
// des Starts fehlten (SPEC-200 Nr. 7).
type ergebnis struct {
	stdout, stderr         string
	code                   int
	signal, zeit, unbereit bool
}

// arbeitFehler ist der Fehler, das leere Verzeichnis eines Laufs anzulegen (SPEC-200 Nr. 2 c).
type arbeitFehler struct {
	err error
}

func (a *arbeitFehler) Error() string {
	return a.err.Error()
}

// eingabeText ist der Eingabefehler zu einem Fehler von fahre: das Verzeichnis des Laufs ist
// `Arbeitsverzeichnis nicht anlegbar`, jeder andere Fehler `Binary nicht startbar` (SPEC-200 Nr. 2 c, 7 a).
func eingabeText(err error) string {
	var a *arbeitFehler
	if errors.As(err, &a) {
		return "Arbeitsverzeichnis nicht anlegbar: " + a.Error()
	}
	return "Binary nicht startbar: " + err.Error()
}

// fahre startet bin mit args ohne Shell, in der Umgebung env (jeder Eintrag `Name=Wert`, nil gilt
// als leer; keine Variable des Prozesses der Prüfung), in einem leeren Verzeichnis unter arbeit und
// mit leerer Standardeingabe. Der Fehler ist gesetzt, wenn der Prozess nicht gestartet werden konnte
// oder das Verzeichnis des Laufs nicht anzulegen war (arbeitFehler; SPEC-200 Nr. 7 a, b).
func fahre(bin string, env, args []string, arbeit string, grenze time.Duration) (ergebnis, error) {
	p, err := neuerProzess(bin, env, args, arbeit, grenze)
	if err != nil {
		return ergebnis{}, err
	}
	defer p.cancel()
	var out, errb bytes.Buffer
	p.cmd.Stdout, p.cmd.Stderr = &out, &errb
	err = p.cmd.Run()
	return p.werte(err, out.String(), errb.String())
}

// prozess ist ein noch nicht gestarteter Lauf des Binary mit seiner Zeitgrenze; cancel gehört dem
// Aufrufer und läuft nach dem Ende.
type prozess struct {
	cmd     *exec.Cmd
	cancel  context.CancelFunc
	gekillt *atomic.Bool
}

// neuerProzess richtet den Lauf wie fahre ein; der Aufrufer setzt die Ströme und startet.
func neuerProzess(bin string, env, args []string, arbeit string, grenze time.Duration) (prozess, error) {
	dir, err := os.MkdirTemp(arbeit, "lauf-")
	if err != nil {
		return prozess{}, &arbeitFehler{err}
	}
	ctx, cancel := context.WithTimeout(context.Background(), grenze)
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = dir
	// Eine nil-Umgebung wäre die des eigenen Prozesses, darum immer eine Liste.
	cmd.Env = append([]string{}, env...)
	cmd.WaitDelay = time.Second
	// Die Zeitgrenze gilt dem Binary, nicht dem Warten auf die Ströme (SPEC-200 Nr. 7 c, 7 e): sie
	// ist überschritten, wenn das Binary beim Ablauf noch lebte und beendet wurde; Cancel läuft
	// nur dann, und nur dann ist gekillt gesetzt.
	gekillt := &atomic.Bool{}
	cmd.Cancel = func() error {
		err := cmd.Process.Kill()
		if err == nil {
			gekillt.Store(true)
		}
		return err
	}
	return prozess{cmd: cmd, cancel: cancel, gekillt: gekillt}, nil
}

// werte ordnet das Ende des Laufs ein: err ist der Fehler von Run oder Wait, stdout und stderr die
// erfassten Ströme.
func (p prozess) werte(err error, stdout, stderr string) (ergebnis, error) {
	r := ergebnis{stdout: stdout, stderr: stderr}
	if p.gekillt.Load() {
		r.zeit = true
		return r, nil
	}
	var ee *exec.ExitError
	switch {
	case err == nil, errors.Is(err, exec.ErrWaitDelay):
	case errors.As(err, &ee):
		r.code = ee.ExitCode()
		ws, ok := ee.Sys().(syscall.WaitStatus)
		r.signal = ok && ws.Signaled()
	default:
		return ergebnis{}, err
	}
	return r, nil
}

func regexpBindung() *regexp.Regexp {
	return regexp.MustCompile(`^Datei: \[(beispiele/` + beispielName + `)\]\((beispiele/` + beispielName + `)\)$`)
}

func regexpName() *regexp.Regexp {
	return regexp.MustCompile(`^` + beispielName + `$`)
}

// beispiel ist der Inhalt einer Beispiel-Datei (SPEC-200 Nr. 6); signal ist 0 ohne Abschnitt
// `--- Ablauf`, sonst das Signal, das den Lauf beendet (Nr. 6 e).
type beispiel struct {
	env, args      []string
	signal         syscall.Signal
	stdout, stderr string
	code           int
}

// Die Teile der Kopfzeile jeder Beispiel-Datei: davor, vor jedem Paar der Umgebung und dahinter
// bis zu den Argumenten (SPEC-200 Nr. 6 a).
const (
	aufrufStart = "$ docker run --rm"
	aufrufPaar  = " -e "
	aufrufImage = " odata-recorder:build /out/odata-recorder"
	// aufrufPraefix ist die Kopfzeile ohne Umgebung bis zu den Argumenten.
	aufrufPraefix = aufrufStart + aufrufImage
)

func trennzeilen() []string {
	return []string{"--- Standardausgabe", "--- Fehlerausgabe", "--- Ausgangswert"}
}

// leseBeispiel liest eine Beispiel-Datei; der zweite Wert ist der Grund eines Verstoßes.
func leseBeispiel(b []byte) (beispiel, string) {
	s := string(b)
	switch {
	case !utf8.Valid(b):
		return beispiel{}, "kein UTF-8"
	case strings.Contains(s, "\r"):
		return beispiel{}, "enthält \\r"
	case !strings.HasSuffix(s, "\n"):
		return beispiel{}, "endet nicht mit einem Zeilenumbruch"
	}
	zeilen := strings.Split(strings.TrimSuffix(s, "\n"), "\n")
	var bsp beispiel
	var grund string
	if bsp.env, bsp.args, grund = kopfzeile(zeilen[0]); grund != "" {
		return beispiel{}, grund
	}
	var rest []string
	if bsp.signal, rest, grund = leseAblauf(zeilen[1:]); grund != "" {
		return beispiel{}, grund
	}
	abschnitte, grund := schneide(rest)
	if grund != "" {
		return beispiel{}, grund
	}
	bsp.stdout, bsp.stderr = text(abschnitte[0]), text(abschnitte[1])
	if bsp.signal != 0 && zeitZeilen(bsp.stderr) == 0 {
		return beispiel{}, "Ablauf: Fehlerausgabe beginnt nicht mit " + zeitFeld
	}
	if bsp.code, grund = ausgangswert(abschnitte[2]); grund != "" {
		return beispiel{}, grund
	}
	return bsp, ""
}

// kopfzeile liest das wörtliche Präfix, die Paare der Umgebung und die Argumente (SPEC-200 Nr. 6 a).
// env trägt jedes Paar als `Name=Wert` in der Reihenfolge der Zeile; der dritte Wert ist der Grund
// eines Verstoßes.
func kopfzeile(z string) (env, args []string, grund string) {
	rest, ok := strings.CutPrefix(z, aufrufStart)
	if !ok {
		return nil, nil, "Kopfzeile: Präfix"
	}
	if env, rest, grund = umgebungsPaare(rest); grund != "" {
		return nil, nil, grund
	}
	rest, ok = strings.CutPrefix(rest, aufrufImage)
	if !ok || (rest != "" && rest[0] != ' ') {
		return nil, nil, "Kopfzeile: Präfix"
	}
	if rest == "" {
		return env, nil, ""
	}
	args = strings.Split(rest[1:], " ")
	for _, a := range args {
		if a == "" {
			return nil, nil, "Kopfzeile: leeres Argument"
		}
		for _, c := range []byte(a) {
			if !argumentZeichen(c) {
				return nil, nil, fmt.Sprintf("Kopfzeile: Zeichen %q im Argument", c)
			}
		}
	}
	return env, args, ""
}

// umgebungsPaare liest die Paare ` -e Name=Wert` am Anfang von rest und liefert sie mit dem Rest der
// Zeile; jeder Name steht höchstens einmal (SPEC-200 Nr. 6 a).
func umgebungsPaare(rest string) (env []string, hinter, grund string) {
	namen := map[string]bool{}
	for {
		r, ok := strings.CutPrefix(rest, aufrufPaar)
		if !ok {
			return env, rest, ""
		}
		ende := strings.IndexByte(r, ' ')
		if ende < 0 {
			ende = len(r)
		}
		paar := r[:ende]
		name, wert, gleich := strings.Cut(paar, "=")
		switch {
		case !gleich:
			return nil, "", "Kopfzeile: Paar ohne ="
		case !umgebungsName(name):
			return nil, "", "Kopfzeile: Name " + strconv.Quote(name)
		case !umgebungsWert(wert):
			return nil, "", "Kopfzeile: Wert von " + name
		case namen[name]:
			return nil, "", "Kopfzeile: Name " + name + " zweimal"
		}
		namen[name] = true
		env = append(env, paar)
		rest = r[ende:]
	}
}

// umgebungsName: ein Zeichen A-Z, dann A-Z 0-9 _ (SPEC-200 Nr. 6 a).
func umgebungsName(n string) bool {
	for i, c := range []byte(n) {
		if c >= 'A' && c <= 'Z' || i > 0 && (c >= '0' && c <= '9' || c == '_') {
			continue
		}
		return false
	}
	return n != ""
}

// umgebungsWert: ein oder mehr Zeichen A-Z a-z 0-9 . _ = - : / (SPEC-200 Nr. 6 a).
func umgebungsWert(w string) bool {
	for _, c := range []byte(w) {
		if !argumentZeichen(c) && c != ':' && c != '/' {
			return false
		}
	}
	return w != ""
}

// argumentZeichen: A-Z a-z 0-9 . _ = - (SPEC-200 Nr. 6 a).
func argumentZeichen(c byte) bool {
	return c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || strings.IndexByte("._=-", c) >= 0
}

// schneide trennt die Zeilen nach der Kopfzeile in die Zeilen der drei Abschnitte; die drei
// Trennzeilen stehen je einmal in der Reihenfolge Standardausgabe, Fehlerausgabe, Ausgangswert,
// die erste unmittelbar nach der Kopfzeile (SPEC-200 Nr. 6 b).
func schneide(zeilen []string) ([3][]string, string) {
	var pos [3]int
	for k, t := range trennzeilen() {
		pos[k] = -1
		for i, z := range zeilen {
			if z != t {
				continue
			}
			if pos[k] >= 0 {
				return [3][]string{}, "Trennzeile doppelt: " + t
			}
			pos[k] = i
		}
		if pos[k] < 0 {
			return [3][]string{}, "Trennzeile fehlt: " + t
		}
	}
	if pos[0] >= pos[1] || pos[1] >= pos[2] {
		return [3][]string{}, "Trennzeilen nicht in der Reihenfolge Standardausgabe, Fehlerausgabe, Ausgangswert"
	}
	if pos[0] != 0 {
		return [3][]string{}, "Zeilen zwischen Kopfzeile und erster Trennzeile"
	}
	return [3][]string{zeilen[pos[0]+1 : pos[1]], zeilen[pos[1]+1 : pos[2]], zeilen[pos[2]+1:]}, ""
}

// text hängt an jede Zeile einen Zeilenumbruch.
func text(zeilen []string) string {
	var b strings.Builder
	for _, z := range zeilen {
		b.WriteString(z + "\n")
	}
	return b.String()
}

// ausgangswert liest genau eine Zeile mit einer Dezimalzahl von 0 bis 255 ohne führende Null.
func ausgangswert(zeilen []string) (int, string) {
	if len(zeilen) != 1 {
		return 0, "Ausgangswert: genau eine Zeile erwartet"
	}
	z := zeilen[0]
	n := ziffern(z)
	if z == "" || n < 0 || len(z) > 3 || (len(z) > 1 && z[0] == '0') || n > 255 {
		return 0, "Ausgangswert: " + strconv.Quote(z)
	}
	return n, ""
}

// pruefeBeispiele fährt jede Datei, auf die eine gültige Bindung zeigt und die vorhanden und
// formgültig ist, einmal und vergleicht beide Ströme und den Ausgangswert (SPEC-200 Nr. 6, 7).
func pruefeBeispiele(u Umgebung, bin, wurzel, arbeit string, bindungen []string) ([]befund, []string) {
	namen := map[string]bool{}
	for _, p := range bindungen {
		namen[path.Base(p)] = true
	}
	sortiert := make([]string, 0, len(namen))
	for n := range namen {
		sortiert = append(sortiert, n)
	}
	sort.Strings(sortiert)
	var bf []befund
	for _, name := range sortiert {
		inhalt, err := os.ReadFile(filepath.Join(wurzel, beispielVerz, name))
		if err != nil {
			continue
		}
		bsp, grund := leseBeispiel(inhalt)
		if grund != "" {
			bf = append(bf, befund{nr: nrBeispiel, name: name, text: fmt.Sprintf("%s: Beispiel-Datei ungültig: %s", name, grund)})
			continue
		}
		l, err := laufe(u, bin, bsp, arbeit)
		if err != nil {
			return nil, []string{eingabeText(err)}
		}
		bf = append(bf, vergleiche(name, bsp, l)...)
	}
	return bf, nil
}

// laufe fährt das Beispiel einmal; die Dateien laufen nacheinander (SPEC-200 Nr. 7 a, f).
func laufe(u Umgebung, bin string, bsp beispiel, arbeit string) (ergebnis, error) {
	if bsp.signal != 0 {
		return fahreAblauf(u, bin, bsp, arbeit)
	}
	return fahre(bin, bsp.env, bsp.args, arbeit, u.Zeitgrenze)
}

// vergleiche hält beide Ströme und den Ausgangswert je für sich gegen die Datei (SPEC-200 Nr. 7 c, d, f);
// bei einem Lauf mit Ablauf gilt für die Fehlerausgabe die Maske (Nr. 7 h).
func vergleiche(name string, bsp beispiel, l ergebnis) []befund {
	befundVon := func(text string) befund { return befund{nr: nrLauf, name: name, text: name + ": " + text} }
	if l.zeit {
		return []befund{befundVon("Zeitgrenze überschritten")}
	}
	if l.unbereit {
		return []befund{befundVon(fmt.Sprintf("Ablauf gescheitert: Bereitschaft (Fehlerausgabe %s)", kuerze(strconv.Quote(l.stderr))))}
	}
	var bf []befund
	abw := func(was, soll, ist string) {
		bf = append(bf, befundVon(fmt.Sprintf("%s weicht ab (erwartet %s, erhalten %s)", was, kuerze(soll), kuerze(ist))))
	}
	if l.stdout != bsp.stdout {
		abw("Standardausgabe", strconv.Quote(bsp.stdout), strconv.Quote(l.stdout))
	}
	ist := l.stderr
	if bsp.signal != 0 {
		ist = maskiere(ist)
	}
	switch {
	case bsp.signal != 0 && traegtPlatzhalter(l.stderr):
		bf = append(bf, befundVon("Fehlerausgabe trägt einen Platzhalter"))
	case ist != bsp.stderr:
		abw("Fehlerausgabe", strconv.Quote(bsp.stderr), strconv.Quote(ist))
	}
	if l.signal {
		abw("Ausgangswert", strconv.Itoa(bsp.code), "Signal")
	} else if l.code != bsp.code {
		abw("Ausgangswert", strconv.Itoa(bsp.code), strconv.Itoa(l.code))
	}
	return bf
}

// kuerze schneidet die Zeichenkette in Go-Schreibweise auf 200 Zeichen.
func kuerze(q string) string {
	if r := []rune(q); len(r) > 200 {
		return string(r[:200])
	}
	return q
}
