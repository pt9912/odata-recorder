package cli_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/adapters/driving/cli"
)

// hinweis ist die zweite Zeile der Ablehnung (SPEC-138 Nr. 4).
const hinweis = "Hilfe: odata-recorder help\n"

// sollZeilen ist die Soll-Form der Kurzhilfe (SPEC-138 Nr. 3 b), eine Zeile je Eintrag ohne Zeilenende; die Gruppen
// (1) bis (6) des Vertrags stehen in dieser Reihenfolge, die Leerzeilen trennen sie.
func sollZeilen(version string) []string {
	return []string{
		"odata-recorder " + version,
		"",
		"Aufruf: odata-recorder [Kommando]",
		"",
		"Kommandos:",
		"  start    Startet den Dienst mit den Einstellungen aus den Umgebungsvariablen.",
		"  version  Gibt die Software-Version aus.",
		"  help     Zeigt diese Hilfe; ebenso --help und -h.",
		"Ohne Argument zeigt der Aufruf diese Hilfe. Hinter einem Kommando steht kein weiteres Argument.",
		"",
		"Einstellungen (Umgebungsvariablen, Auswahl):",
		"Es gibt keine Optionen für Adresse oder Port; sie kommen aus diesen Variablen.",
		"  MODE                   Betriebsart: record, replay, mock oder hybrid. Standard: mock",
		"  UPSTREAM_URL           URL des Upstreams; Pflicht in record.",
		"  LISTEN                 Adresse und Port des OData-Listeners. Standard: 127.0.0.1:8080",
		"  ADMIN_LISTEN           Adresse und Port der Verwaltungsschnittstelle. Standard: 127.0.0.1:8081",
		"  ADMIN_TLS_CERT         PEM-Datei mit dem Zertifikat der Verwaltungsschnittstelle.",
		"  ADMIN_TLS_KEY          PEM-Datei mit dem privaten Schlüssel dazu.",
		"  ADMIN_ALLOW_PLAINTEXT  Erlaubt ADMIN_LISTEN außerhalb von Loopback ohne TLS. Standard: false",
		"  DATA_DIR               Verzeichnis der Daten. Standard: data",
		"  PUBLIC_BASE_URL        Öffentliche Basis der Links; Pflicht in mock und hybrid bei einem LISTEN außerhalb von Loopback.",
		"",
		"Beispiel: LISTEN=127.0.0.1:9000 odata-recorder start",
		"Alle Einstellungen: docs/user/benutzerhandbuch.md",
	}
}

// sollHilfe ist der ganze Text der Kurzhilfe mit dem Zeilenende am Schluss.
func sollHilfe(version string) string { return strings.Join(sollZeilen(version), "\n") + "\n" }

// ergebnis hält Code, beide Ausgaben und die Zähler des Fake nach einem Aufruf von Run.
type ergebnis struct {
	code           int
	stdout, stderr string
	aufrufe        int
	anm, abm       int
}

// rufe führt Run mit den Fakes aus; startNil setzt Konfig.Start auf nil.
func rufe(t *testing.T, args []string, version string, startNil bool) ergebnis {
	t.Helper()
	var start *FakeStart
	if !startNil {
		start = NewFakeStart(t, 0)
	}
	sig := NewFakeSignale()
	var out, errw bytes.Buffer
	code := cli.Run(args, konfig(version, start, sig, &out, &errw))
	e := ergebnis{code: code, stdout: out.String(), stderr: errw.String(), anm: sig.Anmeldungen(), abm: sig.Abmeldungen()}
	if start != nil {
		e.aufrufe = start.Zustand().Aufrufe
	}
	return e
}

// H1: Menge Aufruf {nil, leere Liste, help, --help, -h} × Start {gesetzt, nil} = 10.
func TestHilfeAufrufe(t *testing.T) {
	aufrufe := [][]string{nil, {}, {"help"}, {"--help"}, {"-h"}}
	n := 0
	for _, args := range aufrufe {
		for _, startNil := range []bool{false, true} {
			n++
			e := rufe(t, args, "1.2.3", startNil)
			if e.code != 0 || e.stdout != sollHilfe("1.2.3") || e.stderr != "" || e.aufrufe != 0 || e.anm != 0 || e.abm != 0 {
				t.Errorf("Aufruf %q, Start nil %v: Code %d, stdout %q, stderr %q, Aufrufe %d, Anmeldungen %d, Abmeldungen %d",
					args, startNil, e.code, e.stdout, e.stderr, e.aufrufe, e.anm, e.abm)
			}
		}
	}
	if n != 10 {
		t.Fatalf("Menge hat %d Elemente, erwartet 10", n)
	}
}

// H2: Der Text der Kurzhilfe stimmt Zeile für Zeile mit der Soll-Form überein, endet mit einem Zeilenende und nennt
// weder ein Token noch ADMIN_TOKEN_FILE.
func TestHilfeZeilen(t *testing.T) {
	e := rufe(t, []string{"help"}, "1.2.3", false)
	if !strings.HasSuffix(e.stdout, "\n") || strings.HasSuffix(e.stdout, "\n\n") {
		t.Errorf("Der Text endet nicht mit genau einem Zeilenende: %q", e.stdout)
	}
	ist := strings.Split(strings.TrimSuffix(e.stdout, "\n"), "\n")
	soll := sollZeilen("1.2.3")
	if len(ist) != len(soll) {
		t.Errorf("%d Zeilen, erwartet %d", len(ist), len(soll))
	}
	for i, s := range soll {
		t.Run(fmt.Sprintf("Zeile %d", i+1), func(t *testing.T) {
			if i >= len(ist) || ist[i] != s {
				t.Errorf("Zeile %d: %q, erwartet %q", i+1, ist[min(i, len(ist)-1)], s)
			}
		})
	}
	for _, verboten := range []string{"ADMIN_TOKEN_FILE", "Token", "token"} {
		if strings.Contains(e.stdout, verboten) {
			t.Errorf("Der Text enthält %q", verboten)
		}
	}
}

// H3 als Klasse: Die Version steht unverändert in der ersten Zeile der Kurzhilfe, der Rest ist gleich dem Text mit 1.2.3.
// Elemente: die Klasse von TestVersionKlasse (1035, darunter Leerraum an jeder Stelle) und die leere Version: 1036.
func TestHilfeVersionKlasse(t *testing.T) {
	versionen := append(versionenKlasse(), "")
	if len(versionen) != 1036 {
		t.Fatalf("Klasse hat %d Elemente, erwartet 1036", len(versionen))
	}
	_, rest, _ := strings.Cut(sollHilfe("1.2.3"), "\n")
	for _, v := range versionen {
		for _, args := range [][]string{nil, {"help"}} {
			e := rufe(t, args, v, false)
			if want := "odata-recorder " + v + "\n" + rest; e.code != 0 || e.stdout != want || e.stderr != "" {
				t.Errorf("Version %q, Aufruf %q: Code %d, stdout %.80q, stderr %q; erwartet 0, die Hilfe mit dieser Version, leer", v, args, e.code, e.stdout, e.stderr)
			}
		}
	}
}

// ablehnung prüft einen Verstoß: Code 2, stdout leer, beide Zeilen der Meldung, kein Start, keine Anmeldung.
func ablehnung(t *testing.T, args []string, erster string) {
	t.Helper()
	e := rufe(t, args, "1.2.3", false)
	if want := "Unbekanntes Kommando: " + erster + "\n" + hinweis; e.code != 2 || e.stdout != "" || e.stderr != want ||
		e.aufrufe != 0 || e.anm != 0 || e.abm != 0 {
		t.Errorf("Aufruf %q: Code %d, stdout %q, stderr %q, Aufrufe %d, Anmeldungen %d; erwartet 2, leer, %q, 0, 0",
			args, e.code, e.stdout, e.stderr, e.aufrufe, e.anm, want)
	}
}

// H5 Zeile 4: Zusatz hinter einem Hilfe-Wort: 3 Wörter × 4 Zusätze (x, --x, help, leer) = 12.
func TestHilfeZusatz(t *testing.T) {
	n := 0
	for _, w := range []string{"help", "--help", "-h"} {
		for _, z := range []string{"x", "--x", "help", ""} {
			n++
			ablehnung(t, []string{w, z}, w)
		}
	}
	if n != 12 {
		t.Fatalf("Menge hat %d Elemente, erwartet 12", n)
	}
}

// H5 Zeile 5: andere Schreibweisen der Hilfe = 12.
func TestHilfeSchreibweisen(t *testing.T) {
	formen := []string{"Help", "HELP", "-help", "--hel", "--h", "-H", "--Help", "-?", "/?", "help ", " help", "-h "}
	if len(formen) != 12 {
		t.Fatalf("Menge hat %d Elemente, erwartet 12", len(formen))
	}
	for _, f := range formen {
		ablehnung(t, []string{f}, f)
	}
}

// H5 Zeile 5 als Klasse: jede Schreibweise der drei Hilfe-Wörter mit anderer Groß- und Kleinschreibung (jeder Buchstabe
// groß oder klein, ohne die geltende Form: 15 für help, 15 für --help, 1 für -h = 31) und die Fragezeichen-Formen
// (?, /?, -?, --?: 4) werden abgelehnt = 35. Prüfgrenze: andere Zeichenfolgen ohne Bezug zu einem Hilfe-Wort trägt die
// Klasse des Bestands (TestAblehnungKlasse: jedes Byte vor, hinter und neben dem Wort, echte Präfixe).
func TestHilfeGrossKlein(t *testing.T) {
	var formen []string
	for _, w := range []string{"help", "--help", "-h"} {
		var buchstaben []int
		for i := range w {
			if strings.ToUpper(w[i:i+1]) != w[i:i+1] {
				buchstaben = append(buchstaben, i)
			}
		}
		for maske := 1; maske < 1<<len(buchstaben); maske++ {
			b := []byte(w)
			for j, i := range buchstaben {
				if maske&(1<<j) != 0 {
					b[i] = strings.ToUpper(w[i : i+1])[0]
				}
			}
			formen = append(formen, string(b))
		}
	}
	formen = append(formen, "?", "/?", "-?", "--?")
	if len(formen) != 35 {
		t.Fatalf("Klasse hat %d Elemente, erwartet 35", len(formen))
	}
	for _, f := range formen {
		ablehnung(t, []string{f}, f)
	}
}

// H5 Zeile 7: Hilfe-Wort hinter start, version oder x: 3 × 3 = 9.
func TestHilfeHinterKommando(t *testing.T) {
	n := 0
	for _, k := range []string{"start", "version", "x"} {
		for _, w := range []string{"--help", "-h", "help"} {
			n++
			ablehnung(t, []string{k, w}, k)
		}
	}
	if n != 9 {
		t.Fatalf("Menge hat %d Elemente, erwartet 9", n)
	}
}

// Zeile „zwei Aufrufe nacheinander“: help zweimal, dann version; jede Ausgabe gleich der des ersten Aufrufs.
func TestHilfeWiederholung(t *testing.T) {
	k := func(out *bytes.Buffer) cli.Konfig { return konfig("1.2.3", nil, nil, out, nil) }
	var a, b, c bytes.Buffer
	if cli.Run([]string{"help"}, k(&a)) != 0 || cli.Run([]string{"help"}, k(&b)) != 0 || cli.Run([]string{"version"}, k(&c)) != 0 {
		t.Fatal("ein Aufruf lieferte nicht 0")
	}
	if a.String() != sollHilfe("1.2.3") || b.String() != a.String() || c.String() != "odata-recorder 1.2.3\n" {
		t.Errorf("Ausgaben %q, %q, %q", a.String(), b.String(), c.String())
	}
}
