package bootstrap_test

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/adapters/driving/cli"
	"github.com/pt9912/odata-recorder/src/bootstrap"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/support/tlstest"
)

// Die Kurzhilfe gegen Konfiguration und Handbuch (SPEC-138 Nr. 12 a). Der Adapter liest keine Konfiguration; dieser Test
// liest die Ausgabe von cli.Run und hält ihre Angaben gegen den Quelltext der Konfiguration und das Handbuch.

// handbuchPfad ist der Pfad des Benutzerhandbuchs, vom Paket aus gesehen.
const handbuchPfad = "../../docs/user/benutzerhandbuch.md"

// hilfeEintrag ist eine Zeile des Abschnitts Einstellungen der Kurzhilfe.
type hilfeEintrag struct {
	name, text, standard string
	hatStandard          bool
}

var eintragZeile = regexp.MustCompile(`^\s*([A-Z][A-Z0-9_]*)\s+(.*)$`)

// kurzhilfe liefert die Ausgabe von Run(["help"]).
func kurzhilfe(t *testing.T) string {
	t.Helper()
	var out bytes.Buffer
	if code := cli.Run([]string{"help"}, cli.Konfig{Version: "dev", Stdout: &out}); code != 0 {
		t.Fatalf("help: Code %d, erwartet 0", code)
	}
	return out.String()
}

// einstellungen liest die Einträge des Abschnitts Einstellungen: jede Zeile, die mit einem Namen in Großbuchstaben
// beginnt, bis zur Leerzeile.
func einstellungen(t *testing.T, hilfe string) []hilfeEintrag {
	t.Helper()
	zeilen := strings.Split(hilfe, "\n")
	von := slices.Index(zeilen, "Einstellungen (Umgebungsvariablen, Auswahl):")
	if von < 0 {
		t.Fatal("Abschnitt Einstellungen fehlt")
	}
	var liste []hilfeEintrag
	for _, z := range zeilen[von+1:] {
		if z == "" {
			break
		}
		m := eintragZeile.FindStringSubmatch(z)
		if m == nil {
			continue
		}
		e := hilfeEintrag{name: m[1], text: m[2]}
		if i := strings.LastIndex(m[2], "Standard: "); i >= 0 {
			e.standard, e.hatStandard = m[2][i+len("Standard: "):], true
		}
		liste = append(liste, e)
	}
	return liste
}

// leereUmgebung lädt die Konfiguration bei leerer Umgebung im Wegwerfverzeichnis (DATA_DIR gleich data wird angelegt).
func leereUmgebung(t *testing.T) bootstrap.Konfiguration {
	t.Helper()
	t.Chdir(t.TempDir())
	k, err := bootstrap.LadeKonfiguration(nil)
	if err != nil {
		t.Fatalf("leere Umgebung: %v", err)
	}
	return k
}

// handbuch liest den Text des Handbuchs; der Aufruf steht vor jedem Wechsel des Arbeitsverzeichnisses.
func handbuch(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(handbuchPfad)
	if err != nil {
		t.Fatalf("Handbuch: %v", err)
	}
	return string(b)
}

// handbuchZeile liefert die Zeile des Schlüssels in der Tabelle Einstellungen des Handbuchs, genau eine.
func handbuchZeile(t *testing.T, text, name string) string {
	t.Helper()
	var treffer []string
	for _, z := range strings.Split(text, "\n") {
		if strings.HasPrefix(z, "| `"+name+"` |") {
			treffer = append(treffer, z)
		}
	}
	if len(treffer) != 1 {
		t.Fatalf("Handbuch: %d Zeilen für %s, erwartet 1", len(treffer), name)
	}
	return treffer[0]
}

// TestHilfeNamenSindSchluessel: jeder Name der Einstellungen der Hilfe ist ein Schlüssel der Konfiguration. Der Beleg ist
// die Wirkung: die Konfiguration, mit einem gültigen Wert unter genau diesem Namen geladen, meldet keinen Verstoß und
// liefert den Wert im Feld des Schlüssels. Ein Verstoß unter dem Namen belegt nichts, denn die Konfiguration meldet auch
// jeden nicht gelesenen Namen mit dem Präfix ADMIN_ unter seinem eigenen Namen. Elemente: die neun Namen der Auswahl.
func TestHilfeNamenSindSchluessel(t *testing.T) {
	w := neueWerkstatt(t)
	cert, key, _ := w.tlsPaar(w.wurzel, tlstest.Optionen{})
	daten := filepath.Join(t.TempDir(), "d")
	const upstream = "https://upstream.example.test/odata"
	const basisURL = "https://pub.example.test/base"
	// Je Name der Auswahl in der Reihenfolge von SPEC-138 Nr. 3 b (5): Umgebung, das Feld und sein Sollwert.
	faelle := []struct {
		name string
		env  []string
		feld func(bootstrap.Konfiguration) string
		soll string
	}{
		{"MODE", []string{"MODE=record", "UPSTREAM_URL=" + upstream}, func(k bootstrap.Konfiguration) string { return k.Modus }, "record"},
		{"UPSTREAM_URL", []string{"MODE=record", "UPSTREAM_URL=" + upstream}, func(k bootstrap.Konfiguration) string { return k.Dienste[0].UpstreamURL }, upstream},
		{"LISTEN", []string{"LISTEN=127.0.0.1:9100"}, func(k bootstrap.Konfiguration) string { return k.Listen }, "127.0.0.1:9100"},
		{"ADMIN_LISTEN", []string{"ADMIN_LISTEN=127.0.0.1:9101"}, func(k bootstrap.Konfiguration) string { return k.AdminListen }, "127.0.0.1:9101"},
		{"ADMIN_TLS_CERT", []string{"ADMIN_TLS_CERT=" + cert, "ADMIN_TLS_KEY=" + key}, func(k bootstrap.Konfiguration) string { return k.AdminTLSCert }, cert},
		{"ADMIN_TLS_KEY", []string{"ADMIN_TLS_CERT=" + cert, "ADMIN_TLS_KEY=" + key}, func(k bootstrap.Konfiguration) string { return k.AdminTLSKey }, key},
		{"ADMIN_ALLOW_PLAINTEXT", []string{"ADMIN_ALLOW_PLAINTEXT=true"}, func(k bootstrap.Konfiguration) string { return strconv.FormatBool(k.AdminAllowPlaintext) }, "true"},
		{"DATA_DIR", []string{"DATA_DIR=" + daten}, func(k bootstrap.Konfiguration) string { return k.DataDir }, daten},
		{"PUBLIC_BASE_URL", []string{"PUBLIC_BASE_URL=" + basisURL}, func(k bootstrap.Konfiguration) string { return k.PublicBaseURL }, basisURL},
	}
	eintraege := einstellungen(t, kurzhilfe(t))
	if len(eintraege) != len(faelle) {
		t.Fatalf("Die Hilfe führt %d Einstellungen, erwartet %d", len(eintraege), len(faelle))
	}
	for i, f := range faelle {
		if eintraege[i].name != f.name {
			t.Errorf("Eintrag %d heißt %q, erwartet %q", i, eintraege[i].name, f.name)
		}
		env := append([]string{"DATA_DIR=" + filepath.Join(t.TempDir(), "d")}, f.env...)
		k, zeilen := lade(t, env...)
		if len(zeilen) != 0 {
			t.Errorf("%s: die Konfiguration meldet bei gültigem Wert Verstöße: %q", f.name, zeilen)
			continue
		}
		if got := f.feld(k); got != f.soll {
			t.Errorf("%s: das Feld des Schlüssels trägt %q, erwartet %q", f.name, got, f.soll)
		}
	}
}

// TestHilfeOhneUmgebungswerte: die Hilfe und die Ablehnung tragen keinen Wert aus der Umgebung. Die Menge ist jeder Schlüssel
// der Tabelle Einstellungen des Handbuchs, je auf einen eigenen Marker gesetzt; kein Marker steht in stdout oder stderr von
// `help`, `--help`, `-h`, ohne Argument und einer Ablehnung.
func TestHilfeOhneUmgebungswerte(t *testing.T) {
	schluessel := handbuchSchluessel(t, handbuch(t))
	if len(schluessel) < 40 || !slices.Contains(schluessel, "ADMIN_TOKEN_FILE") || !slices.Contains(schluessel, "ADMIN_TLS_KEY") {
		t.Fatalf("Die Tabelle Einstellungen nennt %d Schlüssel, darunter nicht alle erwarteten: %q", len(schluessel), schluessel)
	}
	for _, s := range schluessel {
		t.Setenv(s, "MARKER-"+s+"-4711")
	}
	for _, args := range [][]string{nil, {"help"}, {"--help"}, {"-h"}, {"foo"}, {"help", "x"}} {
		var out, errw bytes.Buffer
		cli.Run(args, cli.Konfig{Version: "dev", Stdout: &out, Stderr: &errw})
		for _, s := range schluessel {
			if strings.Contains(out.String()+errw.String(), "MARKER-"+s+"-4711") {
				t.Errorf("Aufruf %q: die Ausgabe trägt den Wert von %s", args, s)
			}
		}
	}
}

// handbuchSchluessel liefert die Schlüssel der Tabelle des Abschnitts Einstellungen: der erste Name in Backticks je Zeile.
func handbuchSchluessel(t *testing.T, text string) []string {
	t.Helper()
	_, rest, ok := strings.Cut(text, "\n## Einstellungen\n")
	if !ok {
		t.Fatal("Abschnitt Einstellungen fehlt im Handbuch")
	}
	abschnitt, _, _ := strings.Cut(rest, "\n## ")
	var liste []string
	for _, z := range strings.Split(abschnitt, "\n") {
		if m := tabellenSchluessel.FindStringSubmatch(z); m != nil {
			liste = append(liste, m[1])
		}
	}
	return liste
}

var tabellenSchluessel = regexp.MustCompile("^\\| `([A-Z][A-Z0-9_]*)` \\|")

// TestHilfeStandardGleichKonfigurationUndHandbuch: jede Angabe `Standard: <Wert>` der Hilfe gleicht dem Wert der Konfiguration
// bei leerer Umgebung und steht in der Zeile des Schlüssels im Handbuch hinter dem Wort gilt in Backticks; genau die fünf
// Schlüssel mit Standard tragen die Angabe. Elemente: die fünf Schlüssel mit Standard.
func TestHilfeStandardGleichKonfigurationUndHandbuch(t *testing.T) {
	text := handbuch(t)
	k := leereUmgebung(t)
	konfiguration := map[string]string{
		"MODE":                  k.Modus,
		"LISTEN":                k.Listen,
		"ADMIN_LISTEN":          k.AdminListen,
		"ADMIN_ALLOW_PLAINTEXT": strconv.FormatBool(k.AdminAllowPlaintext),
		"DATA_DIR":              k.DataDir,
	}
	n := 0
	for _, e := range einstellungen(t, kurzhilfe(t)) {
		soll, hat := konfiguration[e.name]
		if e.hatStandard != hat {
			t.Errorf("%s: Angabe Standard in der Hilfe %v, in der Konfiguration ein Standard %v", e.name, e.hatStandard, hat)
		}
		if !hat || !e.hatStandard {
			continue
		}
		n++
		if e.standard != soll {
			t.Errorf("%s: Hilfe nennt %q, die Konfiguration liefert %q", e.name, e.standard, soll)
		}
		if z := handbuchZeile(t, text, e.name); !strings.Contains(z, "gilt `"+e.standard+"`") {
			t.Errorf("%s: die Zeile im Handbuch trägt nicht `gilt `%s``: %s", e.name, e.standard, z)
		}
	}
	if n != len(konfiguration) {
		t.Errorf("%d Schlüssel mit Standard geprüft, erwartet %d", n, len(konfiguration))
	}
}

// TestHilfeBeispielLaedt: die Umgebung der Zeile `Beispiel:` lädt ohne Verstoß, und der Aufruf endet mit `odata-recorder start`.
func TestHilfeBeispielLaedt(t *testing.T) {
	var zeile string
	for _, z := range strings.Split(kurzhilfe(t), "\n") {
		if r, ok := strings.CutPrefix(z, "Beispiel: "); ok {
			zeile = r
		}
	}
	felder := strings.Fields(zeile)
	if len(felder) < 3 || !slices.Equal(felder[len(felder)-2:], []string{"odata-recorder", "start"}) {
		t.Fatalf("Zeile Beispiel: %q hat nicht die Form `NAME=Wert ... odata-recorder start`", zeile)
	}
	env := felder[:len(felder)-2]
	for _, e := range env {
		if !strings.Contains(e, "=") {
			t.Fatalf("Zeile Beispiel: %q: %q ist keine Zuweisung", zeile, e)
		}
	}
	t.Chdir(t.TempDir())
	if _, err := bootstrap.LadeKonfiguration(env); err != nil {
		t.Errorf("Die Umgebung des Beispiels %q lädt nicht: %v", env, err)
	}
}

// TestHilfeSchlusszeilePfad: der Pfad der Schlusszeile liegt im Repo.
func TestHilfeSchlusszeilePfad(t *testing.T) {
	var pfad string
	for _, z := range strings.Split(kurzhilfe(t), "\n") {
		if r, ok := strings.CutPrefix(z, "Alle Einstellungen: "); ok {
			pfad = r
		}
	}
	if pfad == "" {
		t.Fatal("Schlusszeile `Alle Einstellungen: <Pfad>` fehlt")
	}
	if _, err := os.Stat("../../" + pfad); err != nil {
		t.Errorf("Der Pfad %q der Schlusszeile liegt nicht im Repo: %v", pfad, err)
	}
}
