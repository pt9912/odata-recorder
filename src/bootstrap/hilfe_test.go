package bootstrap_test

import (
	"bytes"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/adapters/driving/cli"
	"github.com/pt9912/odata-recorder/src/bootstrap"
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
// das Verhalten der Konfiguration: mit einem ungültigen Wert unter diesem Namen meldet sie einen Verstoß, der den Namen nennt;
// ein Name, den die Konfiguration nicht liest, meldet keinen. Elemente: die neun Namen der Auswahl.
func TestHilfeNamenSindSchluessel(t *testing.T) {
	// Die neun Namen der Auswahl in der Reihenfolge von SPEC-138 Nr. 3 b (5).
	auswahl := []string{
		"MODE", "UPSTREAM_URL", "LISTEN", "ADMIN_LISTEN", "ADMIN_TLS_CERT", "ADMIN_TLS_KEY", "ADMIN_ALLOW_PLAINTEXT",
		"DATA_DIR", "PUBLIC_BASE_URL",
	}
	ungueltig := map[string][]string{
		"MODE":                  {"MODE=x"},
		"UPSTREAM_URL":          {"UPSTREAM_URL=x"},
		"LISTEN":                {"LISTEN=x"},
		"ADMIN_LISTEN":          {"ADMIN_LISTEN=x"},
		"ADMIN_TLS_CERT":        {"ADMIN_TLS_CERT=/nicht/da.pem", "ADMIN_TLS_KEY=/nicht/da.pem"},
		"ADMIN_TLS_KEY":         {"ADMIN_TLS_CERT=/nicht/da.pem", "ADMIN_TLS_KEY=/nicht/da.pem"},
		"ADMIN_ALLOW_PLAINTEXT": {"ADMIN_ALLOW_PLAINTEXT=x"},
		"DATA_DIR":              {"DATA_DIR=a\x00b"},
		"PUBLIC_BASE_URL":       {"MODE=mock", "PUBLIC_BASE_URL=x"},
	}
	eintraege := einstellungen(t, kurzhilfe(t))
	if len(eintraege) != len(auswahl) {
		t.Fatalf("Die Hilfe führt %d Einstellungen, erwartet %d", len(eintraege), len(auswahl))
	}
	for i, e := range eintraege {
		if e.name != auswahl[i] {
			t.Errorf("Eintrag %d heißt %q, erwartet %q", i, e.name, auswahl[i])
		}
		env, ok := ungueltig[e.name]
		if !ok {
			t.Errorf("%s: kein Schlüssel der Konfiguration (keine Probe)", e.name)
			continue
		}
		_, zeilen := lade(t, append(basis(t), env...)...)
		if !slices.ContainsFunc(zeilen, func(z string) bool { return strings.HasPrefix(z, "ODR-E2001 "+e.name+": ") }) {
			t.Errorf("%s: die Konfiguration meldet keinen Verstoß unter diesem Namen: %q", e.name, zeilen)
		}
	}
}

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
