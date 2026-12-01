package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
	"unicode"
)

// Fänger von SPEC-200 Nr. 6 e, 7 f und 7 h (Abschnitt `--- Ablauf`, Lauf mit Signal, Maske M1); die
// Orakel stehen von Hand im Test, nie im Code.

const (
	ablaufKopf = "--- Ablauf"
	sigTerm    = "signal SIGTERM"
	sigInt     = "signal SIGINT"
	// zeitStart ist die Zeile des Starts mit eigener Zeit, wie das Ersatz-Binary sie schreibt.
	zeitStart = "time=2026-12-01T10:11:12.123Z level=INFO msg=bereit listen=127.0.0.1:8080"
	// zeitDatei ist dieselbe Zeile, wie die Beispiel-Datei sie schreibt.
	zeitDatei = "time=<ZEIT> level=INFO msg=bereit listen=127.0.0.1:8080"
)

// ablaufDatei ist eine Beispiel-Datei mit Abschnitt `--- Ablauf`, ohne Standardausgabe.
func ablaufDatei(signal string, stderr []string, ex string) string {
	z := append([]string{praef, ablaufKopf, signal, sepStd, sepErr}, stderr...)
	return strings.Join(append(z, sepEx, ex), "\n") + "\n"
}

// leseGrund ist der Grund des Verstoßes einer Beispiel-Datei aus den Zeilen z.
func leseGrund(z []string) (beispiel, string) {
	return leseBeispiel([]byte(strings.Join(z, "\n") + "\n"))
}

// signalErsatz ist ein Ersatz-Binary für Läufe mit Ablauf: auf `version` antwortet es, sonst hält es
// seine PID fest, fängt TERM und INT, schreibt jedes empfangene Signal nach signale und führt koerper
// aus; `warte` wartet höchstens 10 s auf ein Signal.
func signalErsatz(t *testing.T, koerper string) (bin, dir string) {
	t.Helper()
	d := t.TempDir()
	skript := `#!/bin/sh
d=${0%/*}
if [ "$*" = version ]; then echo "odata-recorder dev"; exit 0; fi
echo $$ > "$d/pid"
sig=
trap 'sig=TERM; echo TERM >> "$d/signale"' TERM
trap 'sig=INT; echo INT >> "$d/signale"' INT
warte() { n=0; while [ -z "$sig" ] && [ $n -lt 200 ]; do sleep 0.05; n=$((n+1)); done; }
` + koerper + "\n"
	bin = filepath.Join(d, "odata-recorder")
	if err := os.WriteFile(bin, []byte(skript), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin, d
}

// zeile schreibt eine Zeile auf die Fehlerausgabe; die Zeile trägt kein einfaches Anführungszeichen.
func zeile(z string) string { return "printf '%s\\n' '" + z + "' >&2\n" }

// gesendet hält je Aufruf des Sendens das Signal und die PID fest.
type gesendet struct {
	signale []os.Signal
	pids    []int
}

// ablaufUmfeld ist ein Umfeld mit der Beispiel-Datei k.txt gegen ein Signal-Ersatz-Binary; jedes
// Senden steht im zweiten Wert und geht an den Prozess weiter.
func ablaufUmfeld(t *testing.T, datei, koerper string) (umfeld, *gesendet, string) {
	t.Helper()
	m := bspUmfeld(t, "k.txt", datei, okAntworten())
	bin, dir := signalErsatz(t, koerper)
	m.e.bin = bin
	m.u.Zeitgrenze = 5 * time.Second
	g := &gesendet{}
	m.u.Signal = func(p *os.Process, s os.Signal) error {
		g.signale = append(g.signale, s)
		g.pids = append(g.pids, p.Pid)
		return p.Signal(s)
	}
	return m, g, dir
}

func liesOder(t *testing.T, pfad string) string {
	t.Helper()
	b, err := os.ReadFile(pfad)
	if os.IsNotExist(err) {
		return ""
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// zeilenDer sind die Befunde in errText ohne den Kopf der Ausgabe.
func zeilenDer(errText string) []string {
	var out []string
	for _, z := range strings.Split(strings.TrimRight(errText, "\n"), "\n") {
		out = append(out, strings.TrimPrefix(z, "pruefung handbuch: "))
	}
	return out
}

// Zeile 1: `--- Ablauf` nur unmittelbar nach der Kopfzeile und höchstens einmal (SPEC-200 Nr. 6 b, 6 e).
// Schleife über jede Stelle einer Datei ohne und einer mit Abschnitt, dazu das Verschieben des
// Abschnitts an jede andere Stelle.
func TestHandbuchAblaufStellen(t *testing.T) {
	ohne := []string{praef, sepStd, "a", sepErr, zeitDatei, sepEx, "0"}
	mit := []string{praef, ablaufKopf, sigTerm, sepStd, "a", sepErr, zeitDatei, sepEx, "0"}
	bsp, grund := leseGrund(ohne)
	if grund != "" || bsp.signal != 0 || bsp.stdout != "a\n" || bsp.stderr != zeitDatei+"\n" {
		t.Fatalf("ohne Abschnitt: %q %+v", grund, bsp)
	}
	bsp, grund = leseGrund(mit)
	if grund != "" || bsp.signal != syscall.SIGTERM || bsp.stdout != "a\n" || bsp.stderr != zeitDatei+"\n" || bsp.code != 0 {
		t.Fatalf("mit Abschnitt: %q %+v", grund, bsp)
	}
	n := 0
	for name, basis := range map[string][]string{"ohne": ohne, "mit": mit} {
		for i := 0; i <= len(basis); i++ {
			n++
			z := slices.Insert(slices.Clone(basis), i, ablaufKopf)
			if _, grund := leseGrund(z); grund == "" {
				t.Errorf("%s: %s an Stelle %d angenommen: %q", name, ablaufKopf, i, z)
			}
		}
	}
	// Der ganze Abschnitt an Stelle i der Datei ohne Abschnitt; gültig allein unmittelbar nach der
	// Kopfzeile.
	for i := 0; i <= len(ohne); i++ {
		n++
		z := slices.Insert(slices.Clone(ohne), i, ablaufKopf, sigTerm)
		if _, grund := leseGrund(z); (grund == "") != (i == 1) {
			t.Errorf("Abschnitt an Stelle %d: Grund %q", i, grund)
		}
	}
	if n != 8+10+8 {
		t.Fatalf("%d Elemente, erwartet 26", n)
	}
	// Am Ziel: der Verstoß ist ein Befund, und die Datei wird nicht gefahren.
	erwarteUngueltig(t, "k.txt", strings.Join([]string{praef, sepStd, ablaufKopf, sigTerm, sepErr, zeitDatei, sepEx, "0"}, "\n")+"\n")
}

// signalOrakel nennt die zwei gültigen Zeilen des Abschnitts.
func signalOrakel(z string) bool { return z == "signal SIGTERM" || z == "signal SIGINT" }

// einAenderungen sind alle Zeilen, die aus z durch Streichen, Ersetzen oder Einfügen eines Zeichens
// aus alphabet entstehen.
func einAenderungen(z string, alphabet []string) []string {
	var out []string
	for i := 0; i <= len(z); i++ {
		for _, c := range alphabet {
			out = append(out, z[:i]+c+z[i:])
			if i < len(z) {
				out = append(out, z[:i]+c+z[i+1:])
			}
		}
		if i < len(z) {
			out = append(out, z[:i]+z[i+1:])
		}
	}
	return out
}

// Zeile 2: genau eine Zeile `signal`, `SIGTERM` oder `SIGINT` (SPEC-200 Nr. 6 e). Generator: jede
// Änderung eines Zeichens an beiden gültigen Zeilen; dazu die Folgen aus Zeilen, darunter `anfrage`,
// `header` und `body`, die dieses Programm nicht liefert.
func TestHandbuchAblaufSignalzeile(t *testing.T) {
	alphabet := []string{" ", "\t", "a", "s", "S", "G", "I", "K", "L", "T", "E", "R", "M", "N", "9", "_", "="}
	n, gueltig := 0, 0
	for _, basis := range []string{sigTerm, sigInt} {
		for _, z := range append(einAenderungen(basis, alphabet), basis) {
			n++
			bsp, grund := leseGrund([]string{praef, ablaufKopf, z, sepStd, sepErr, zeitDatei, sepEx, "0"})
			if (grund == "") != signalOrakel(z) {
				t.Errorf("Zeile %q: Grund %q", z, grund)
			}
			if grund == "" {
				gueltig++
				want := syscall.SIGTERM
				if z == sigInt {
					want = syscall.SIGINT
				}
				if bsp.signal != want {
					t.Errorf("Zeile %q: Signal %v", z, bsp.signal)
				}
			}
		}
	}
	// Je Basis der Länge l: (l+1) Einfügungen und l Ersetzungen je Zeichen, l Streichungen, die Basis.
	soll := 0
	for _, l := range []int{len(sigTerm), len(sigInt)} {
		soll += (2*l+1)*len(alphabet) + l + 1
	}
	if n != soll {
		t.Fatalf("%d Elemente, erwartet %d", n, soll)
	}
	if gueltig < 2 {
		t.Fatalf("%d gültige Zeilen", gueltig)
	}
	anfrage := "anfrage GET http://127.0.0.1:8080/"
	folgen := [][]string{
		nil, {""}, {sigTerm, sigTerm}, {sigTerm, sigInt}, {sigTerm, ""}, {"", sigTerm}, {sigTerm, "x"}, {"x", sigTerm},
		{"signal"}, {"signal "}, {"signal SIGKILL"}, {"signal SIGHUP"}, {"signal SIGQUIT"}, {"signal 15"}, {"signal TERM"},
		{"signal sigterm"}, {"signal  SIGTERM"}, {" signal SIGTERM"}, {"signal SIGTERM "}, {"Signal SIGTERM"},
		{"sende SIGTERM"}, {"signal SIGTERM SIGINT"},
		{anfrage}, {anfrage, sigTerm}, {"header Accept: x", sigTerm}, {"body x", sigTerm},
		{anfrage, "header Accept: x", sigTerm}, {anfrage, "body x", sigTerm},
		{anfrage, "header Accept: x", "body x", sigTerm}, {sigTerm, anfrage},
	}
	for _, f := range folgen {
		z := append(append([]string{praef, ablaufKopf}, f...), sepStd, sepErr, zeitDatei, sepEx, "0")
		if _, grund := leseGrund(z); grund == "" {
			t.Errorf("Abschnitt %q angenommen", f)
		}
	}
	if len(folgen) != 30 {
		t.Fatalf("%d Folgen, erwartet 30", len(folgen))
	}
	// Am Ziel: je ein Verstoß wird nicht gefahren.
	for _, f := range [][]string{{anfrage, sigTerm}, {"signal SIGKILL"}} {
		z := append(append([]string{praef, ablaufKopf}, f...), sepStd, sepErr, zeitDatei, sepEx, "0")
		erwarteUngueltig(t, "k.txt", strings.Join(z, "\n")+"\n")
	}
}

// Zeile 3: die erwartete Fehlerausgabe beginnt mit einer Zeile `time=` (SPEC-200 Nr. 6 e).
func TestHandbuchAblaufBeginntMitZeit(t *testing.T) {
	json := `{"timestamp":"x"}`
	ungueltig := [][]string{nil, {""}, {json}, {json, zeitDatei}, {"", zeitDatei}, {" " + zeitDatei}, {"x " + zeitDatei}}
	anfang := "time="
	for i := range anfang {
		ungueltig = append(ungueltig, []string{anfang[:i] + "X" + anfang[i+1:] + "a"}, []string{anfang[:i] + anfang[i+1:] + "a"})
	}
	for _, f := range ungueltig {
		z := append(append([]string{praef, ablaufKopf, sigTerm, sepStd, sepErr}, f...), sepEx, "0")
		if _, grund := leseGrund(z); grund == "" {
			t.Errorf("Fehlerausgabe %q angenommen", f)
		}
	}
	if len(ungueltig) != 17 {
		t.Fatalf("%d Fälle, erwartet 17", len(ungueltig))
	}
	for _, f := range [][]string{{zeitDatei}, {"time="}, {zeitDatei, json}} {
		z := append(append([]string{praef, ablaufKopf, sigTerm, sepStd, sepErr}, f...), sepEx, "0")
		if _, grund := leseGrund(z); grund != "" {
			t.Errorf("Fehlerausgabe %q: %q", f, grund)
		}
	}
	erwarteUngueltig(t, "k.txt", ablaufDatei(sigTerm, []string{json, zeitDatei}, "0"))
}

// Zeile 4: die Zahl der Zeilen, auf die der Lauf wartet, ist die Zahl der `time=`-Zeilen am Anfang
// der erwarteten Fehlerausgabe (SPEC-200 Nr. 7 f).
func TestHandbuchAblaufZeilenzahl(t *testing.T) {
	for text, want := range map[string]int{
		"time=a\n":                 1,
		"time=a\ntime=b\n":         2,
		"time=a\ntime=b\ntime=c\n": 3,
		"time=a\n{x}\ntime=b\n":    1,
		"time=a\ntime=b\nende\n":   2,
		"{x}\ntime=a\n":            0,
		"time=a\n time=b\n":        1,
		"":                         0,
	} {
		if got := zeitZeilen(text); got != want {
			t.Errorf("%q: %d, erwartet %d", text, got, want)
		}
	}
}

// Zeile 4: bereit ist die Fehlerausgabe genau dann, wenn das k-te Zeilenende einer Zeile `time=`
// geschrieben ist, gleich wie sie in Stücke zerfällt (SPEC-200 Nr. 7 f). Orakel: die Längen von Hand.
func TestHandbuchAblaufBereitschaft(t *testing.T) {
	// Zeilen: time=1 | x time=2 | time=3 | Zeit | time=4 ohne Zeilenende.
	teile := []string{"time=1\n", "x time=2\n", "time=3\n", " time=\n", "time=4"}
	inhalt := strings.Join(teile, "")
	ab := map[int]int{1: len(teile[0]), 2: len(teile[0] + teile[1] + teile[2]), 3: len(inhalt) + 1}
	n := 0
	for k, grenze := range ab {
		for i := 0; i <= len(inhalt); i++ {
			// Zwei Stücke an Stelle i, dann Byte für Byte bis zur Länge i.
			zwei, einzeln := neueBereitschaft(k), neueBereitschaft(k)
			_, _ = zwei.Write([]byte(inhalt[:i]))
			for j := 0; j < i; j++ {
				_, _ = einzeln.Write([]byte{inhalt[j]})
			}
			for _, b := range []*bereitschaft{zwei, einzeln} {
				if b.istBereit() != (i >= grenze) {
					t.Errorf("k=%d, %d Bytes: bereit %v", k, i, b.istBereit())
				}
				n++
			}
			rest := inhalt[i:]
			if m, err := zwei.Write([]byte(rest)); m != len(rest) || err != nil {
				t.Fatalf("Write liefert %d, %v", m, err)
			}
			if zwei.istBereit() != (k < 3) || zwei.inhalt.String() != inhalt {
				t.Errorf("k=%d, Schnitt %d: bereit %v, Inhalt %q", k, i, zwei.istBereit(), zwei.inhalt.String())
			}
		}
	}
	if soll := 3 * (len(inhalt) + 1) * 2; n != soll {
		t.Fatalf("%d Elemente, erwartet %d", n, soll)
	}
}

// Zeile 4: vor dem Signal zählt allein eine Zeile, die mit `time=` beginnt, und k zählt dieselben
// Zeilen (SPEC-200 Nr. 7 f). Generator: jede Änderung eines Zeichens an der Zeile `time=a`; Orakel: die
// ersten fünf Bytes sind `time=`.
func TestHandbuchAblaufZeitPraefix(t *testing.T) {
	basis := "time=a"
	alphabet := []string{" ", "\t", "a", "e", "t", "T", "=", ":", "x"}
	n, mit, ohne := 0, 0, 0
	for _, z := range append(einAenderungen(basis, alphabet), basis) {
		n++
		zaehlt := len(z) >= 5 && z[:5] == "time="
		want := 0
		if zaehlt {
			want = 1
			mit++
		} else {
			ohne++
		}
		b := neueBereitschaft(1)
		_, _ = b.Write([]byte(z + "\n"))
		if b.istBereit() != zaehlt {
			t.Errorf("Zeile %q: bereit %v", z, b.istBereit())
		}
		if got := zeitZeilen(z + "\n"); got != want {
			t.Errorf("k aus %q: %d, erwartet %d", z, got, want)
		}
		if got := zeitZeilen("time=b\n" + z + "\n"); got != 1+want {
			t.Errorf("k aus der zweiten Zeile %q: %d, erwartet %d", z, got, 1+want)
		}
	}
	if soll := (2*len(basis)+1)*len(alphabet) + len(basis) + 1; n != soll || mit < 2 || ohne < 2 {
		t.Fatalf("%d Elemente (erwartet %d), %d mit und %d ohne `time=`", n, soll, mit, ohne)
	}
}

// Zeile 4: der Lauf richtet nichts an den Prozess, bevor die zweite Zeile geschrieben ist
// (SPEC-200 Nr. 7 f). Das Ersatz-Binary schreibt sie 1 s nach der ersten; beim Senden und beim
// Empfang steht die Marke.
func TestHandbuchAblaufWartetAufAlleZeilen(t *testing.T) {
	koerper := `trap 'sig=TERM; echo TERM >> "$d/signale"; if [ -f "$d/zwei" ]; then echo ja; else echo nein; fi >> "$d/beim"' TERM
` + zeile(zeitStart) + "sleep 1\n: > \"$d/zwei\"\n" + zeile(zeitStart) + "warte\nexit 0"
	m, g, dir := ablaufUmfeld(t, ablaufDatei(sigTerm, []string{zeitDatei, zeitDatei}, "0"), koerper)
	var beimSenden []bool
	weiter := m.u.Signal
	m.u.Signal = func(p *os.Process, s os.Signal) error {
		_, err := os.Stat(filepath.Join(dir, "zwei"))
		beimSenden = append(beimSenden, err == nil)
		return weiter(p, s)
	}
	code, _, errText := m.lauf()
	if code != exitOK {
		t.Fatalf("Exit %d %q", code, errText)
	}
	if !slices.Equal(beimSenden, []bool{true}) || liesOder(t, filepath.Join(dir, "beim")) != "ja\n" || len(g.signale) != 1 {
		t.Fatalf("beim Senden %v, beim Empfang %q, %d Signale", beimSenden, liesOder(t, filepath.Join(dir, "beim")), len(g.signale))
	}
}

// Zeile 4: eine Zeile ohne Zeilenende und eine Zeile `time=` auf der Standardausgabe zählen nicht:
// es geht kein Signal an den Prozess, und der Lauf endet in der Zeitgrenze (SPEC-200 Nr. 7 f).
func TestHandbuchAblaufUnvollstaendigeZeile(t *testing.T) {
	for name, koerper := range map[string]string{
		"ohne Zeilenende": "printf '%s' '" + zeitStart + "' >&2\nwarte\nexit 0",
		"Standardausgabe": "printf '%s\\n' '" + zeitStart + "'\nwarte\nexit 0",
	} {
		m, g, dir := ablaufUmfeld(t, ablaufDatei(sigTerm, []string{zeitDatei}, "0"), koerper)
		m.u.Zeitgrenze = 2 * time.Second
		code, _, errText := m.lauf()
		erwarte(t, code, errText, exitBefund, "k.txt: Zeitgrenze überschritten")
		if len(g.signale) != 0 || liesOder(t, filepath.Join(dir, "signale")) != "" {
			t.Errorf("%s: Signal gesendet: %v", name, g.signale)
		}
	}
}

// Zeile 5: genau das genannte Signal, genau einmal, an den Prozess (SPEC-200 Nr. 7 f): über das
// Senden des Aufrufers und unmittelbar (Signal nil), je Signal ein Fall.
func TestHandbuchAblaufSignal(t *testing.T) {
	for _, fall := range []struct {
		zeile, name string
		signal      os.Signal
	}{{sigTerm, "TERM", syscall.SIGTERM}, {sigInt, "INT", syscall.SIGINT}} {
		koerper := zeile(zeitStart) + "warte\nsleep 0.2\nexit 0"
		for _, eigen := range []bool{true, false} {
			m, g, dir := ablaufUmfeld(t, ablaufDatei(fall.zeile, []string{zeitDatei}, "0"), koerper)
			if !eigen {
				m.u.Signal = nil
			}
			code, _, errText := m.lauf()
			if code != exitOK {
				t.Fatalf("%s eigen=%v: Exit %d %q", fall.name, eigen, code, errText)
			}
			if got := liesOder(t, filepath.Join(dir, "signale")); got != fall.name+"\n" {
				t.Errorf("%s eigen=%v: empfangen %q", fall.name, eigen, got)
			}
			if !eigen {
				continue
			}
			pid := zahl(liesOder(t, filepath.Join(dir, "pid")))
			if !slices.Equal(g.signale, []os.Signal{fall.signal}) || !slices.Equal(g.pids, []int{pid}) {
				t.Errorf("%s: gesendet %v an %v, Prozess %d", fall.name, g.signale, g.pids, pid)
			}
		}
	}
}

// Zeile 6: endet das Binary vor dem k-ten Zeilenende, ist es allein `Ablauf gescheitert:
// Bereitschaft` mit der unmaskierten Fehlerausgabe; nichts wird gesendet und nichts verglichen
// (SPEC-200 Nr. 7 f).
func TestHandbuchAblaufEndetVorBereitschaft(t *testing.T) {
	zwei := []string{zeitDatei, zeitDatei}
	eine := []string{zeitDatei}
	faelle := []struct {
		name, koerper, stderr string
		datei                 []string
	}{
		{"ohne Zeile", "exit 3", "", eine},
		{"eine von zwei", zeile(zeitStart) + "exit 3", zeitStart + "\n", zwei},
		{"Zeile ohne time=", zeile("level=INFO") + "exit 3", "level=INFO\n", eine},
		{"time= nicht am Anfang", zeile("x "+zeitStart) + "exit 3", "x " + zeitStart + "\n", eine},
		{"ohne Zeilenende", "printf '%s' '" + zeitStart + "' >&2\nexit 3", zeitStart, eine},
		{"Standardausgabe", "echo '" + zeitStart + "'\nexit 3", "", eine},
		{"Ende durch Signal", "kill -KILL $$", "", eine},
	}
	for _, f := range faelle {
		m, g, _ := ablaufUmfeld(t, ablaufDatei(sigTerm, f.datei, "0"), f.koerper)
		code, _, errText := m.lauf()
		soll := []string{"k.txt: Ablauf gescheitert: Bereitschaft (Fehlerausgabe " + strconv.Quote(f.stderr) + ")"}
		if code != exitBefund || !slices.Equal(zeilenDer(errText), soll) || len(g.signale) != 0 {
			t.Errorf("%s: Exit %d, %q, Signale %v, erwartet %q", f.name, code, errText, g.signale, soll)
		}
	}
	// q ist wie bei den Abweichungen auf 200 Zeichen gekürzt.
	lang := strings.Repeat("x", 300)
	m, _, _ := ablaufUmfeld(t, ablaufDatei(sigTerm, eine, "0"), zeile(lang)+"exit 0")
	_, _, errText := m.lauf()
	soll := []string{"k.txt: Ablauf gescheitert: Bereitschaft (Fehlerausgabe \"" + strings.Repeat("x", 199) + ")"}
	if !slices.Equal(zeilenDer(errText), soll) {
		t.Errorf("gekürzt: %q", errText)
	}
}

// SPEC-200 Nr. 14 k: schreibt das Binary alle Zeilen und ist vor dem Signal von selbst beendet, ist
// der Lauf ein gewöhnlicher Vergleich, auch wenn das Senden scheitert. Das Senden wartet hier, bis
// der Prozess abgeräumt ist.
func TestHandbuchAblaufSelbstende(t *testing.T) {
	m, g, _ := ablaufUmfeld(t, ablaufDatei(sigTerm, []string{zeitDatei}, "3"), zeile(zeitStart)+"exit 3")
	weiter := m.u.Signal
	var fehler []error
	m.u.Signal = func(p *os.Process, s os.Signal) error {
		for i := 0; i < 500 && syscall.Kill(p.Pid, 0) == nil; i++ {
			time.Sleep(10 * time.Millisecond)
		}
		err := weiter(p, s)
		fehler = append(fehler, err)
		return err
	}
	code, _, errText := m.lauf()
	if code != exitOK {
		t.Fatalf("Exit %d %q", code, errText)
	}
	if len(g.signale) != 1 || len(fehler) != 1 || fehler[0] == nil {
		t.Fatalf("gesendet %v, Fehler %v: der Prozess lebte beim Senden", g.signale, fehler)
	}
}

// Zeile 7: die Zeitgrenze gilt dem ganzen Lauf; ihr Befund steht allein, und der Prozess ist danach
// beendet (SPEC-200 Nr. 7 c, 7 f).
func TestHandbuchAblaufZeitgrenze(t *testing.T) {
	faelle := map[string]string{
		"nie bereit":         "exec sleep 5",
		"nie bereit, stderr": zeile("level=INFO") + "exec sleep 5",
		"ignoriert Signal":   "trap '' TERM\n" + zeile(zeitStart) + "exec sleep 5",
		"Ende nach Signal":   zeile(zeitStart) + "warte\nexec sleep 5",
	}
	for name, koerper := range faelle {
		m, _, dir := ablaufUmfeld(t, ablaufDatei(sigTerm, []string{zeitDatei}, "0"), koerper)
		m.u.Zeitgrenze = 2 * time.Second
		code, _, errText := m.lauf()
		soll := []string{"k.txt: Zeitgrenze überschritten"}
		if code != exitBefund || !slices.Equal(zeilenDer(errText), soll) {
			t.Errorf("%s: Exit %d %q", name, code, errText)
		}
		pid := zahl(liesOder(t, filepath.Join(dir, "pid")))
		if err := syscall.Kill(pid, 0); pid == 0 || err != syscall.ESRCH {
			t.Errorf("%s: Prozess %d läuft noch (%v)", name, pid, err)
		}
	}
}

// Zeile 7: an der Aufrufstelle mit Ablauf gilt die Zeitgrenze dem Binary, nicht dem Warten auf offene
// Ströme (SPEC-200 Nr. 7 c, 7 e, 7 f). Grenze 2 s. Menge: das Ende nach dem Signal und von selbst vor der
// Bereitschaft, je vor der Grenze (1,5 s) und zwischen Grenze und doppelter Grenze (3 s), je ohne und
// mit einem Kindprozess, der die Ströme 5 s hält (8 Zellen). Orakel von Hand: Befund, Dauer und Zahl der
// Signale. Die obere Schranke der Dauer ist eine Uhr-Schranke.
func TestHandbuchAblaufZeitgrenzeUndWarten(t *testing.T) {
	const (
		zeitgrenze   = "k.txt: Zeitgrenze überschritten"
		bereitschaft = "k.txt: Ablauf gescheitert: Bereitschaft (Fehlerausgabe \"\")"
	)
	zellen := []struct {
		signal, kind bool
		ende, befund string
		dauer        float64 // Sekunden, ungefähr
	}{
		{true, false, "1.5", "", 1.5},
		{true, true, "1.5", "", 2.5},
		{true, false, "3", zeitgrenze, 2.0},
		{true, true, "3", zeitgrenze, 3.0},
		{false, false, "1.5", bereitschaft, 1.5},
		{false, true, "1.5", bereitschaft, 2.5},
		{false, false, "3", zeitgrenze, 2.0},
		{false, true, "3", zeitgrenze, 3.0},
	}
	n := 0
	for _, z := range zellen {
		n++
		name := fmt.Sprintf("Signal=%v/Kind=%v/Ende=%s", z.signal, z.kind, z.ende)
		t.Run(name, func(t *testing.T) {
			koerper, signale := "", 0
			if z.kind {
				koerper = "sleep 5 &\n"
			}
			if z.signal {
				koerper, signale = koerper+zeile(zeitStart)+"warte\n", 1
			}
			m, g, _ := ablaufUmfeld(t, ablaufDatei(sigTerm, []string{zeitDatei}, "0"), koerper+"exec sleep "+z.ende)
			m.u.Zeitgrenze = 2 * time.Second
			t0 := time.Now()
			code, _, errText := m.lauf()
			dauer := time.Since(t0).Seconds()
			if z.befund == "" {
				if code != exitOK {
					t.Errorf("Exit %d %q, erwartet kein Befund", code, errText)
				}
			} else if code != exitBefund || !slices.Equal(zeilenDer(errText), []string{z.befund}) {
				t.Errorf("Exit %d %q, erwartet allein %q", code, errText, z.befund)
			}
			if len(g.signale) != signale {
				t.Errorf("Signale %v, erwartet %d", g.signale, signale)
			}
			if dauer < z.dauer-0.05 || dauer > z.dauer+0.6 {
				t.Errorf("Dauer %.2f s, erwartet %.2f s bis %.2f s", dauer, z.dauer-0.05, z.dauer+0.6)
			}
		})
	}
	if n != 8 {
		t.Fatalf("%d Zellen, erwartet 8", n)
	}
}

// Zeile 8: verglichen werden nach dem Ende beide Ströme und der Ausgangswert, auch was nach dem
// Signal geschrieben ist (SPEC-200 Nr. 7 d, 7 f).
func TestHandbuchAblaufVergleichNachEnde(t *testing.T) {
	danach := zeile(zeitStart) + "warte\nsleep 0.2\n" + zeile("ende")
	mitEnde, ohneEnde := []string{zeitDatei, "ende"}, []string{zeitDatei}
	faelle := []struct {
		name, koerper, ex string
		datei             []string
		befunde           []string
	}{
		{"Zeile nach dem Signal, erwartet", danach + "exit 0", "0", mitEnde, nil},
		{"Zeile nach dem Signal, nicht erwartet", danach + "exit 0", "0", ohneEnde, []string{"Fehlerausgabe"}},
		{"Zeile nach dem Signal fehlt", zeile(zeitStart) + "warte\nexit 0", "0", mitEnde, []string{"Fehlerausgabe"}},
		{"Standardausgabe", zeile(zeitStart) + "warte\necho x\nexit 0", "0", ohneEnde, []string{"Standardausgabe"}},
		{"Ausgangswert", zeile(zeitStart) + "warte\nexit 1", "0", ohneEnde, []string{"Ausgangswert"}},
		{"Ausgangswert erwartet", zeile(zeitStart) + "warte\nexit 1", "1", ohneEnde, nil},
		{"Tod durch Signal", "trap - TERM\n" + zeile(zeitStart) + "warte\nexit 0", "0", ohneEnde, []string{"Ausgangswert"}},
		{"alle drei", zeile(zeitStart) + "warte\necho x\n" + zeile("y") + "exit 2", "0", ohneEnde, []string{"Standardausgabe", "Fehlerausgabe", "Ausgangswert"}},
	}
	for _, f := range faelle {
		m, _, _ := ablaufUmfeld(t, ablaufDatei(sigTerm, f.datei, f.ex), f.koerper)
		code, _, errText := m.lauf()
		var was []string
		for _, z := range zeilenDer(errText) {
			if rest, ok := strings.CutPrefix(z, "k.txt: "); ok {
				erstes, _, _ := strings.Cut(rest, " ")
				was = append(was, erstes)
			}
		}
		if (code == exitOK) != (f.befunde == nil) || !slices.Equal(was, f.befunde) {
			t.Errorf("%s: Exit %d %q", f.name, code, errText)
		}
		if f.name == "Tod durch Signal" && !strings.Contains(errText, "Ausgangswert weicht ab (erwartet 0, erhalten Signal)") {
			t.Errorf("%s: %q", f.name, errText)
		}
	}
}

// zeitForm ist das Orakel der Regel M1 für eine Zeile: `time=`, die Zeit der Form
// dddd-dd-ddTdd:dd:dd.dddZ (d eine ASCII-Ziffer) und ein Leerzeichen.
func zeitForm(z string) (string, bool) {
	const form = "time=dddd-dd-ddTdd:dd:dd.dddZ "
	if len(z) < len(form) {
		return z, false
	}
	for i := range len(form) {
		if form[i] == 'd' && (z[i] < '0' || z[i] > '9') || form[i] != 'd' && z[i] != form[i] {
			return z, false
		}
	}
	return "time=<ZEIT> " + z[len(form):], true
}

// Zeile 9: M1 trifft nur am Zeilenanfang und nur in der Form (SPEC-200 Nr. 7 h). Generator: jede
// Änderung eines Zeichens an einer Zeile der Form; Orakel zeitForm.
func TestHandbuchAblaufMaskeForm(t *testing.T) {
	basis := "time=2026-12-01T10:11:12.123Z x"
	alphabet := []string{"0", "7", "a", "x", "-", ":", ".", ",", "T", "Z", " ", "+", "=", "\t"}
	n, maskiert := 0, 0
	for _, z := range append(einAenderungen(basis, alphabet), basis) {
		n++
		want, ok := zeitForm(z)
		if ok {
			maskiert++
		}
		if got := maskiere(z + "\n"); got != want+"\n" {
			t.Errorf("Zeile %q: %q, erwartet %q", z, got, want+"\n")
		}
	}
	if soll := (2*len(basis)+1)*len(alphabet) + len(basis) + 1; n != soll || maskiert < 2 {
		t.Fatalf("%d Elemente (erwartet %d), %d maskiert", n, soll, maskiert)
	}
	// Je Stelle: die Zahl der Nachkommastellen, ein Offset, eine Stelle mitten in der Zeile, leer, fehlt.
	for _, z := range []string{
		"time=2026-12-01T10:11:12.12Z x", "time=2026-12-01T10:11:12.1234Z x", "time=2026-12-01T10:11:12Z x",
		"time=2026-12-01T10:11:12.123+00:00 x", "time=2026-12-01T10:11:12.123456789Z x",
		" time=2026-12-01T10:11:12.123Z x", "a time=2026-12-01T10:11:12.123Z x", "time= x", "x", "time=2026-12-01T10:11:12.123Z",
		"TIME=2026-12-01T10:11:12.123Z x", "{\"timestamp\":\"2026-12-01T10:11:12.123456789Z\",",
	} {
		if got := maskiere(z + "\n"); got != z+"\n" {
			t.Errorf("Zeile %q maskiert: %q", z, got)
		}
	}
	// `d` ist eine ASCII-Ziffer: an jeder Ziffern-Stelle der Form bleibt jede Dezimalziffer außerhalb
	// von ASCII (Unicode Nd) unmaskiert.
	stellen, andere, ersetzt := 0, 0, 0
	for r := rune(0x80); r <= unicode.MaxRune; r++ {
		if !unicode.IsDigit(r) {
			continue
		}
		andere++
		for i := range len(basis) {
			if basis[i] < '0' || basis[i] > '9' {
				continue
			}
			stellen++
			z := basis[:i] + string(r) + basis[i+1:] + "\n"
			if got := maskiere(z); got != z {
				ersetzt++
				if ersetzt <= 3 {
					t.Errorf("U+%04X an Stelle %d maskiert: %q", r, i, got)
				}
			}
		}
	}
	if andere != 760 || stellen != 760*17 || ersetzt != 0 {
		t.Fatalf("%d Dezimalziffern außerhalb von ASCII (erwartet 760), %d Elemente (erwartet 12920), %d maskiert", andere, stellen, ersetzt)
	}
	// Je Zeile höchstens einmal, jede Zeile für sich, auch die letzte ohne Zeilenende (SPEC-200 Nr. 7 h).
	zeit := "2026-12-01T10:11:12.123Z"
	in := "time=" + zeit + " time=" + zeit + " x\nfoo\ntime=" + zeit + " y\ntime=" + zeit + " z"
	want := "time=<ZEIT> time=" + zeit + " x\nfoo\ntime=<ZEIT> y\ntime=<ZEIT> z"
	if got := maskiere(in); got != want {
		t.Errorf("mehrere Zeilen: %q", got)
	}
}

// Zeile 9 und 12: am Ziel ist eine Zeit in anderer Form rot, und die Meldung zeigt die maskierte
// Fehlerausgabe; jedes andere Byte bleibt verglichen (SPEC-200 Nr. 7 h).
func TestHandbuchAblaufByteGleich(t *testing.T) {
	const zeit = "time=2026-12-01T10:11:12.123Z "
	rest := "level=INFO msg=bereit listen=127.0.0.1:8080"
	faelle := map[string]string{
		"Zeit ohne Nachkommastellen": "time=2026-12-01T10:11:12Z " + rest,
		"Zeit mit Offset":            "time=2026-12-01T10:11:12.123+01:00 " + rest,
		"Stufe":                      zeit + "level=WARN msg=bereit listen=127.0.0.1:8080",
		"Text":                       zeit + "level=INFO msg=fertig listen=127.0.0.1:8080",
		"Adresse":                    zeit + "level=INFO msg=bereit listen=127.0.0.1:8081",
		"Attribut zusätzlich":        zeit + rest + " mode=mock",
		"Attribut fehlt":             zeit + "level=INFO msg=bereit",
		"zwei Leerzeichen":           zeit + " " + rest,
		"Leerzeichen am Ende":        zeit + rest + " ",
		"zweite Zeile":               zeitStart + "\nmehr",
		"keine Zeit":                 "time= " + rest,
	}
	for name, ausgabe := range faelle {
		koerper := "printf '%s\\n' '" + ausgabe + "' >&2\nwarte\nexit 0"
		m, _, _ := ablaufUmfeld(t, ablaufDatei(sigTerm, []string{zeitDatei}, "0"), koerper)
		code, _, errText := m.lauf()
		ist := ausgabe + "\n"
		if form, ok := zeitForm(ausgabe); ok {
			ist = form + "\n"
		}
		soll := []string{"k.txt: Fehlerausgabe weicht ab (erwartet " + strconv.Quote(zeitDatei+"\n") + ", erhalten " + strconv.Quote(ist) + ")"}
		if code != exitBefund || !slices.Equal(zeilenDer(errText), soll) {
			t.Errorf("%s: Exit %d %q, erwartet %q", name, code, errText, soll)
		}
	}
}

// Zeile 10: trägt die Fehlerausgabe des Binary selbst einen Platzhalter, ist es allein dieser Befund
// an der Stelle der Fehlerausgabe (SPEC-200 Nr. 7 h, 7 d). Menge: beide Signale mal beide Platzhalter.
func TestHandbuchAblaufPlatzhalter(t *testing.T) {
	befundText := "k.txt: Fehlerausgabe trägt einen Platzhalter"
	for _, sig := range []string{sigTerm, sigInt} {
		for _, p := range []string{"<ZEIT>", "<DAUER>"} {
			faelle := map[string][]string{
				"Zeile der Zeit wie erwartet": {"time=" + p + " level=INFO msg=bereit listen=127.0.0.1:8080"},
				"zweite Zeile":                {zeitStart, "x " + p},
				"mitten in der Zeile":         {zeitStart + " a=" + p},
			}
			for name, ausgabe := range faelle {
				// k zählt die Zeilen `time=` am Anfang der Datei; das Ersatz-Binary schreibt dieselbe Zahl.
				koerper := ""
				for _, z := range ausgabe {
					koerper += zeile(z)
				}
				m, _, _ := ablaufUmfeld(t, ablaufDatei(sig, ausgabe, "0"), koerper+"warte\nexit 0")
				code, _, errText := m.lauf()
				if code != exitBefund || !slices.Equal(zeilenDer(errText), []string{befundText}) {
					t.Errorf("%s %s %s: Exit %d %q", sig, p, name, code, errText)
				}
			}
			m, _, _ := ablaufUmfeld(t, ablaufDatei(sig, []string{zeitDatei}, "0"), zeile("time="+p+" a")+"warte\necho x\nexit 4")
			_, _, errText := m.lauf()
			z := zeilenDer(errText)
			if len(z) != 3 || !strings.HasPrefix(z[0], "k.txt: Standardausgabe weicht ab") || z[1] != befundText ||
				z[2] != "k.txt: Ausgangswert weicht ab (erwartet 0, erhalten 4)" {
				t.Errorf("%s %s neben anderen Befunden: %q", sig, p, errText)
			}
		}
	}
}

// Zeile 11: die Maske gilt nur der Fehlerausgabe und nur mit `--- Ablauf` (SPEC-200 Nr. 7 h).
func TestHandbuchAblaufMaskeNurHier(t *testing.T) {
	// Die Zeit auf der Standardausgabe bleibt unmaskiert.
	datei := strings.Join([]string{praef, ablaufKopf, sigTerm, sepStd, zeitDatei, sepErr, zeitDatei, sepEx, "0"}, "\n") + "\n"
	koerper := "echo '" + zeitStart + "'\n" + zeile(zeitStart) + "warte\nexit 0"
	m, _, _ := ablaufUmfeld(t, datei, koerper)
	code, _, errText := m.lauf()
	if z := zeilenDer(errText); code != exitBefund || len(z) != 1 || !strings.HasPrefix(z[0], "k.txt: Standardausgabe weicht ab") {
		t.Errorf("Standardausgabe: Exit %d %q", code, errText)
	}
	// Ohne `--- Ablauf` gilt der Byte-Vergleich: kein Platzhalter passt auf eine Zeit, eine Zeit und
	// ein Platzhalter bleiben, was sie sind.
	for _, f := range []struct {
		name, datei, ausgabe string
		exit                 int
	}{
		{"Platzhalter gegen Zeit", zeitDatei, zeitStart, exitBefund},
		{"Zeit gegen Zeit", zeitStart, zeitStart, exitOK},
		{"Platzhalter gegen Platzhalter", zeitDatei, zeitDatei, exitOK},
		{"DAUER gegen DAUER", "x <DAUER>", "x <DAUER>", exitOK},
	} {
		a := okAntworten()
		a[""] = antwort{err: f.ausgabe + "\n"}
		m := bspUmfeld(t, "k.txt", bspDatei(praef, nil, []string{f.datei}, "0\n"), a)
		code, _, errText := m.lauf()
		if code != f.exit || strings.Contains(errText, "Platzhalter") {
			t.Errorf("%s: Exit %d %q", f.name, code, errText)
		}
	}
}

// maskeSeitenZelle ist eine Zelle von TestHandbuchAblaufMaskeSeiten: der Strom, ob die Datei den
// Abschnitt `--- Ablauf` trägt, und die Zeile, die die Datei in diesem Strom erwartet.
type maskeSeitenZelle struct {
	strom   string
	ablauf  bool
	erwarte string
}

// Zeile 11: die Maske ersetzt allein in der Ausgabe des Binary, allein in der Fehlerausgabe und allein
// mit `--- Ablauf`; die erwartete Zeile der Datei bleibt, wie sie steht (SPEC-200 Nr. 7 h). Menge: beide
// Ströme mal mit und ohne Abschnitt mal Platzhalter, dieselbe Zeit und eine andere Zeit in der Datei
// (12 Zellen). Das Ersatz-Binary schreibt in jeder Zelle zeitStart in den Strom. Orakel von Hand.
func TestHandbuchAblaufMaskeSeiten(t *testing.T) {
	andereZeit := "time=2020-01-02T03:04:05.678Z" + strings.TrimPrefix(zeitDatei, "time=<ZEIT>")
	var zellen []maskeSeitenZelle
	for _, strom := range []string{"Standardausgabe", "Fehlerausgabe"} {
		for _, ablauf := range []bool{true, false} {
			for _, e := range []string{zeitDatei, zeitStart, andereZeit} {
				zellen = append(zellen, maskeSeitenZelle{strom, ablauf, e})
			}
		}
	}
	if len(zellen) != 12 {
		t.Fatalf("%d Zellen, erwartet 12", len(zellen))
	}
	gruen := 0
	for _, z := range zellen {
		maskiert := z.ablauf && z.strom == "Fehlerausgabe"
		ist := zeitStart
		if maskiert {
			ist = zeitDatei
		}
		std, errZeilen, koerper := []string(nil), []string(nil), ""
		if z.strom == "Standardausgabe" {
			std = []string{z.erwarte}
			koerper = "echo '" + zeitStart + "'\n"
			if z.ablauf {
				errZeilen, koerper = []string{zeitDatei}, koerper+zeile(zeitStart)
			}
		} else {
			errZeilen, koerper = []string{z.erwarte}, zeile(zeitStart)
		}
		datei := bspDatei(praef, std, errZeilen, "0\n")
		if z.ablauf {
			datei = strings.Replace(datei, praef+"\n", praef+"\n"+ablaufKopf+"\n"+sigTerm+"\n", 1)
			koerper += "warte\n"
		}
		m, g, _ := ablaufUmfeld(t, datei, koerper+"exit 0")
		code, _, errText := m.lauf()
		if len(g.signale) != 0 != z.ablauf {
			t.Errorf("%+v: Signale %v", z, g.signale)
		}
		if z.erwarte == ist {
			gruen++
			if code != exitOK {
				t.Errorf("%+v: Exit %d %q, erwartet grün", z, code, errText)
			}
			continue
		}
		soll := []string{"k.txt: " + z.strom + " weicht ab (erwartet " + strconv.Quote(z.erwarte+"\n") + ", erhalten " + strconv.Quote(ist+"\n") + ")"}
		if code != exitBefund || !slices.Equal(zeilenDer(errText), soll) {
			t.Errorf("%+v: Exit %d %q, erwartet %q", z, code, errText, soll)
		}
	}
	if gruen != 4 {
		t.Fatalf("%d grüne Zellen, erwartet 4", gruen)
	}
}

// aufrufSkript hält je Lauf außer `version` in lauf.<n> neben dem Skript fest, womit es gestartet ist:
// die Umgebung des Kernels (/proc/<PID>/environ), die Argumente, das Arbeitsverzeichnis, dessen
// Einträge und die Standardeingabe. Danach legt es eine Datei im Arbeitsverzeichnis ab, schreibt eine
// Zeile auf jeden Strom und endet 0,2 s später mit 0; TERM und INT beenden es nicht vorher.
const aufrufSkript = `#!/bin/sh
d=${0%/*}
if [ "$*" = version ]; then echo "odata-recorder dev"; exit 0; fi
trap : TERM INT
n=0; while ! mkdir "$d/lauf.$n" 2>/dev/null; do n=$((n+1)); done
r=$d/lauf.$n
cat /proc/$$/environ > "$r/env"
for a in "$@"; do printf '%s\n' "$a"; done > "$r/args"
pwd -P > "$r/cwd"
ls -A . > "$r/eintraege"
cat > "$r/stdin"
: > spur
echo aus
printf '%s\n' '` + zeitStart + `' >&2
sleep 0.2
exit 0
`

// aufrufInhalt ist das, was eine Beispiel-Datei dem Binary mitgibt: Paare der Umgebung und Argumente.
type aufrufInhalt struct{ paare, args []string }

// zeilenText sind die Zeilen eines Textes ohne den letzten Zeilenumbruch, nil für den leeren Text.
func zeilenText(s, ende string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(s, ende), ende)
}

// Je Aufrufstelle eines Beispiels (mit und ohne `--- Ablauf`) erreichen das Binary genau die Argumente
// und die Paare der Datei, in ihrer Reihenfolge, keine Variable des Prozesses der Prüfung, ein eigenes
// leeres Arbeitsverzeichnis unter dem der Prüfung und eine leere Standardeingabe; die Ströme bleiben
// getrennt (SPEC-200 Nr. 7 a, b, f). Menge: 0, 1 und 3 Paare mit 0, 1 und 7 Argumenten, je zwei Dateien
// in einem Lauf der Prüfung mit jeder Folge der zwei Aufrufstellen (24 Läufe). Orakel von Hand.
func TestHandbuchAufrufStellen(t *testing.T) {
	t.Setenv("PRUEFUNG_PROBE", "durchgereicht")
	t.Setenv("HOME", "/prozess")
	inhalte := []aufrufInhalt{
		{},
		{[]string{"MODE=mock"}, []string{"start"}},
		{[]string{"ZETA=a=b", "HOME=/datei", "ALPHA=http://x.example:80/y"}, []string{"start", "-e", "A=1", "--x", "start", "a.b_c-d", "Z"}},
	}
	laeufe := 0
	for i := range inhalte {
		for _, folge := range [][2]bool{{false, false}, {false, true}, {true, false}, {true, true}} {
			zwei := [2]aufrufInhalt{inhalte[i], inhalte[(i+1)%len(inhalte)]}
			var dateien [2]string
			for j, in := range zwei {
				kopf := kopfzeileMit(in.paare, in.args)
				dateien[j] = bspDatei(kopf, []string{"aus"}, []string{zeitStart}, "0\n")
				if folge[j] {
					dateien[j] = strings.Replace(bspDatei(kopf, []string{"aus"}, []string{zeitDatei}, "0\n"),
						kopf+"\n", kopf+"\n"+ablaufKopf+"\n"+sigTerm+"\n", 1)
				}
			}
			m := bspUmfeld(t, "k.txt", dateien[0], okAntworten())
			m.schreibe("docs/user/beispiele/l.txt", dateien[1])
			m.handbuch(rumpf(binde("beispiele/k.txt") + zaunVon(dateien[0]) + "\n" + binde("beispiele/l.txt") + zaunVon(dateien[1])))
			dir := t.TempDir()
			m.e.bin = filepath.Join(dir, "odata-recorder")
			if err := os.WriteFile(m.e.bin, []byte(aufrufSkript), 0o755); err != nil {
				t.Fatal(err)
			}
			if code, _, errText := m.lauf(); code != exitOK {
				t.Fatalf("Inhalt %d, Folge %v: Exit %d %q", i, folge, code, errText)
			}
			var verzeichnisse []string
			for j, in := range zwei {
				laeufe++
				fall := fmt.Sprintf("Inhalt %d, Folge %v, Datei %d", i, folge, j)
				lies := func(n string) string { return liesOder(t, filepath.Join(dir, "lauf."+strconv.Itoa(j), n)) }
				if got := zeilenText(lies("env"), "\x00"); !slices.Equal(got, in.paare) {
					t.Errorf("%s: Umgebung %q, erwartet %q", fall, got, in.paare)
				}
				if got := zeilenText(lies("args"), "\n"); !slices.Equal(got, in.args) {
					t.Errorf("%s: Argumente %q, erwartet %q", fall, got, in.args)
				}
				cwd := strings.TrimSuffix(lies("cwd"), "\n")
				verzeichnisse = append(verzeichnisse, cwd)
				if !strings.HasPrefix(filepath.Base(cwd), "lauf-") || !strings.HasPrefix(filepath.Base(filepath.Dir(cwd)), "pruefung-handbuch-") {
					t.Errorf("%s: Arbeitsverzeichnis %q", fall, cwd)
				}
				if got := lies("eintraege") + lies("stdin"); got != "" {
					t.Errorf("%s: Verzeichnis oder Standardeingabe nicht leer: %q", fall, got)
				}
			}
			if verzeichnisse[0] == verzeichnisse[1] {
				t.Errorf("Inhalt %d, Folge %v: dasselbe Verzeichnis %q", i, folge, verzeichnisse[0])
			}
			if _, err := os.Stat(filepath.Join(dir, "lauf.2")); !os.IsNotExist(err) {
				t.Errorf("Inhalt %d, Folge %v: mehr als zwei Läufe (%v)", i, folge, err)
			}
		}
	}
	if laeufe != 24 {
		t.Fatalf("%d Läufe, erwartet 24", laeufe)
	}
}

// Je Aufrufstelle ist ein Strom, den ein Kindprozess über das Ende des Binary hinaus offen hält, weder
// Befund noch Eingabefehler; Ausgabe und Ausgangswert des Binary gelten (SPEC-200 Nr. 7 e). Menge: beide
// Aufrufstellen mal die Ausgangswerte 0 und 3.
func TestHandbuchAufrufStellenOffenerStrom(t *testing.T) {
	for _, ex := range []string{"0", "3"} {
		koerper := "sleep 2 &\n" + zeile(zeitStart) + "exit " + ex
		for name, datei := range map[string]string{
			"ohne Ablauf": bspDatei(praef, nil, []string{zeitStart}, ex+"\n"),
			"mit Ablauf":  ablaufDatei(sigTerm, []string{zeitDatei}, ex),
		} {
			m, _, _ := ablaufUmfeld(t, datei, koerper)
			if code, _, errText := m.lauf(); code != exitOK {
				t.Errorf("%s, Ausgangswert %s: Exit %d %q", name, ex, code, errText)
			}
		}
	}
}

// SPEC-200 Nr. 7 f: die Dateien laufen nacheinander, nie zugleich: von zwei Dateien mit Ablauf beginnt
// der zweite Lauf, nachdem der erste geendet hat, und beide sind grün. Grenze: das Ersatz-Binary öffnet
// keinen Port.
func TestHandbuchAblaufNacheinander(t *testing.T) {
	koerper := `if mkdir "$d/laeuft" 2>/dev/null; then :; else echo x >> "$d/gleichzeitig"; fi
` + zeile(zeitStart) + "warte\nsleep 0.3\nrmdir \"$d/laeuft\" 2>/dev/null\necho x >> \"$d/laeufe\"\nexit 0"
	datei := ablaufDatei(sigTerm, []string{zeitDatei}, "0")
	m, _, dir := ablaufUmfeld(t, datei, koerper)
	m.schreibe("docs/user/beispiele/l.txt", datei)
	m.handbuch(rumpf(binde("beispiele/k.txt") + zaunVon(datei) + "\n" + binde("beispiele/l.txt") + zaunVon(datei)))
	if code, _, errText := m.lauf(); code != exitOK {
		t.Fatalf("Exit %d %q", code, errText)
	}
	if got := liesOder(t, filepath.Join(dir, "gleichzeitig")); got != "" || liesOder(t, filepath.Join(dir, "laeufe")) != "x\nx\n" {
		t.Fatalf("gleichzeitig %q, Läufe %q", got, liesOder(t, filepath.Join(dir, "laeufe")))
	}
}

// SPEC-200 Nr. 2 c, 7 a: lässt sich das Binary für den Lauf mit Ablauf nicht starten, ist es der
// Eingabefehler.
func TestHandbuchAblaufNichtStartbar(t *testing.T) {
	m, _, _ := ablaufUmfeld(t, ablaufDatei(sigTerm, []string{zeitDatei}, "0"), "exit 0")
	// `version` nimmt sich alle Ausführrechte; ein Eintrag ohne sie startet auch als Root nicht.
	bin := filepath.Join(t.TempDir(), "odata-recorder")
	skript := "#!/bin/sh\nchmod -x \"$0\"\necho 'odata-recorder dev'\n"
	if err := os.WriteFile(bin, []byte(skript), 0o755); err != nil {
		t.Fatal(err)
	}
	m.e.bin = bin
	code, _, errText := m.lauf()
	erwarte(t, code, errText, exitAufruf, "pruefung handbuch: Eingabe: Binary nicht startbar: ")
}
