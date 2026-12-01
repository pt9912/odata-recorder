package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// Die Umgebung der Beispiel-Datei (SPEC-200 Nr. 6 a, 6 d, 7 b). Das Ersatz-Binary dieser Datei schreibt je
// Lauf die Umgebung, mit der der Kernel es gestartet hat (/proc/<PID>/environ der Shell, nicht die der
// Shell selbst), und seine Argumente in Dateien, benannt nach dem ersten Argument, und zählt jeden Start.
// Auf `version` antwortet es mit der Version dev, auf `hang` schläft es, sonst endet es ohne Ausgabe mit 0.

const umgSkript = `#!/bin/sh
d=${0%/*}
echo START >> "$d/starts"
case "$1" in
hang) exec sleep 5;;
esac
cat /proc/$$/environ > "$d/env.$1"
for a in "$@"; do printf '%s\n' "$a"; done > "$d/args.$1"
[ "$1" = version ] && echo 'odata-recorder dev'
exit 0
`

type umgErsatz struct {
	m   umfeld
	dir string
}

// neuesUmgUmfeld ist eine Wurzel mit dem Ersatz-Binary dieser Datei und den gebundenen Beispiel-Dateien
// dateien (Name zu Inhalt); die Läufe geschehen in der Bytefolge der Namen.
func neuesUmgUmfeld(t *testing.T, dateien map[string]string) umgErsatz {
	t.Helper()
	m := neuesUmfeld(t, standardAntworten())
	d := t.TempDir()
	bin := filepath.Join(d, "odata-recorder")
	if err := os.WriteFile(bin, []byte(umgSkript), 0o755); err != nil {
		t.Fatal(err)
	}
	m.e = ersatz{bin: bin, dir: d}
	m.entferne("docs/user/beispiele/aufruf.txt")
	namen := make([]string, 0, len(dateien))
	for n := range dateien {
		namen = append(namen, n)
	}
	slices.Sort(namen)
	var bloecke []string
	for _, n := range namen {
		m.schreibe("docs/user/beispiele/"+n, dateien[n])
		bloecke = append(bloecke, binde("beispiele/"+n)+zaunVon(dateien[n]))
	}
	m.handbuch(rumpf(strings.Join(bloecke, "\n")))
	return umgErsatz{m: m, dir: d}
}

// kopfzeileMit ist die Kopfzeile mit den Paaren der Umgebung und den Argumenten.
func kopfzeileMit(paare, args []string) string {
	k := "$ docker run --rm"
	for _, p := range paare {
		k += " -e " + p
	}
	k += " odata-recorder:build /out/odata-recorder"
	for _, a := range args {
		k += " " + a
	}
	return k
}

func leereDatei(paare, args []string) string {
	return bspDatei(kopfzeileMit(paare, args), nil, nil, "0\n")
}

// umgebung liest die Umgebung des Laufs mit dem ersten Argument k, in der Reihenfolge des Starts.
func (u umgErsatz) umgebung(t *testing.T, k string) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(u.dir, "env."+k))
	if err != nil {
		t.Fatalf("Lauf %q fehlt: %v", k, err)
	}
	if len(b) == 0 {
		return nil
	}
	return strings.Split(strings.TrimSuffix(string(b), "\x00"), "\x00")
}

func (u umgErsatz) argumente(t *testing.T, k string) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(u.dir, "args."+k))
	if err != nil {
		t.Fatalf("Lauf %q fehlt: %v", k, err)
	}
	return strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
}

func (u umgErsatz) starts(t *testing.T) int {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(u.dir, "starts"))
	if err != nil {
		t.Fatal(err)
	}
	return strings.Count(string(b), "START")
}

func (u umgErsatz) laufGruen(t *testing.T) {
	t.Helper()
	if code, out, errText := u.m.lauf(); code != exitOK {
		t.Fatalf("Exit %d, %q %q", code, out, errText)
	}
}

// Null, ein und drei Paare erreichen das Binary byte-gleich und in der Reihenfolge der Datei; das erste =
// trennt Name und Wert; Werte mit =, :, /, . und mit jedem Zeichen der Wert-Menge (SPEC-200 Nr. 6 a, 7 b).
// Keine Variable des Prozesses der Prüfung erreicht das Binary, mit null und mit Paaren.
func TestHandbuchBeispielUmgebungWeitergabe(t *testing.T) {
	t.Setenv("PRUEFUNG_PROBE", "durchgereicht")
	alle := "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789._=-:/"
	faelle := [][]string{
		nil,
		{"K==x"},
		{"ZETA=a=b=c", "ALPHA_1=http://x.example:80/y", "M2=" + alle},
	}
	for _, paare := range faelle {
		u := neuesUmgUmfeld(t, map[string]string{"k.txt": leereDatei(paare, []string{"lauf"})})
		u.laufGruen(t)
		if got := u.umgebung(t, "lauf"); !slices.Equal(got, paare) {
			t.Fatalf("Umgebung %q, erwartet %q", got, paare)
		}
		if got := u.umgebung(t, "version"); len(got) != 0 {
			t.Fatalf("%q: Umgebung von version %q", paare, got)
		}
	}
}

// Der Lauf von version hat die leere Umgebung, auch wenn jede Datei Paare trägt; die Paare einer Datei
// gelten nur für ihren Lauf, in beiden Folgen der Namen (SPEC-200 Nr. 7 b).
func TestHandbuchBeispielUmgebungJeDatei(t *testing.T) {
	eins, zwei := []string{"EINS=1", "GEMEINSAM=a"}, []string{"ZWEI=2", "GEMEINSAM=b"}
	folgen := []map[string][]string{
		{"a.txt": eins, "b.txt": zwei, "c.txt": nil},
		{"a.txt": nil, "b.txt": zwei, "c.txt": eins},
		{"a.txt": eins, "b.txt": zwei, "c.txt": {"DREI=3"}},
	}
	for _, f := range folgen {
		dateien := map[string]string{}
		for name, paare := range f {
			dateien[name] = leereDatei(paare, []string{strings.TrimSuffix(name, ".txt")})
		}
		u := neuesUmgUmfeld(t, dateien)
		u.laufGruen(t)
		if got := u.umgebung(t, "version"); len(got) != 0 {
			t.Fatalf("%v: Umgebung von version %q", f, got)
		}
		for name, paare := range f {
			if got := u.umgebung(t, strings.TrimSuffix(name, ".txt")); !slices.Equal(got, paare) {
				t.Fatalf("%v, %s: Umgebung %q, erwartet %q", f, name, got, paare)
			}
		}
		if n := u.starts(t); n != 4 {
			t.Fatalf("%v: %d Starts, erwartet 4", f, n)
		}
	}
}

// Hinter dem Pfad des Binary ist -e ein Argument und setzt keine Umgebung (SPEC-200 Nr. 6 a).
func TestHandbuchBeispielUmgebungHinterDemPfad(t *testing.T) {
	for _, paare := range [][]string{nil, {"A=1"}} {
		args := []string{"-e", "B=2"}
		u := neuesUmgUmfeld(t, map[string]string{"k.txt": leereDatei(paare, args)})
		u.laufGruen(t)
		if got := u.argumente(t, "-e"); !slices.Equal(got, args) {
			t.Fatalf("%q: Argumente %q", paare, got)
		}
		if got := u.umgebung(t, "-e"); !slices.Equal(got, paare) {
			t.Fatalf("%q: Umgebung %q", paare, got)
		}
	}
}

// Jedes Byte an erster und an späterer Stelle eines Namens, dazu der leere Name (513 Elemente). Orakel:
// erstes Zeichen A-Z, weitere A-Z 0-9 _; an späterer Stelle ist = der Trenner, der Name endet davor.
func TestHandbuchUmgebungNamen(t *testing.T) {
	gross := func(c byte) bool { return c >= 'A' && c <= 'Z' }
	weiter := func(c byte) bool { return gross(c) || c >= '0' && c <= '9' || c == '_' }
	n := 0
	pruefe := func(paar string, soll bool) {
		n++
		env, _, grund := kopfzeile("$ docker run --rm -e " + paar + " odata-recorder:build /out/odata-recorder")
		if (grund == "") != soll || soll && !slices.Equal(env, []string{paar}) {
			t.Errorf("%q: Grund %q, Umgebung %q, erwartet gültig=%v", paar, grund, env, soll)
		}
	}
	for i := range 256 {
		c := byte(i)
		pruefe(string([]byte{c, 'B', '=', 'v'}), gross(c))
		pruefe(string([]byte{'A', c, 'B', '=', 'v'}), weiter(c) || c == '=')
	}
	pruefe("=v", false)
	if n != 513 {
		t.Fatalf("%d Elemente, erwartet 513", n)
	}
}

// produktSchluessel sind die 41 Schlüssel der Konfiguration des Produkts (SPEC-110 Nr. 2); der längste,
// UPSTREAM_TLS_INSECURE_SKIP_VERIFY, hat 33 Zeichen.
func produktSchluessel() []string {
	return strings.Fields(`MODE LISTEN LISTEN_TLS_CERT LISTEN_TLS_KEY ADMIN_LISTEN ADMIN_TOKEN_FILE ADMIN_TLS_CERT
		ADMIN_TLS_KEY ADMIN_ALLOW_PLAINTEXT DATA_DIR SERVICE_ID SERVICE_ROOT_PATH UPSTREAM_URL SERVICE_ODATA_VERSION
		SERVICES_FILE REPLAY_STRATEGY REPLAY_ASSIGNMENT REPLAY_REDACTED_BODIES MATCH_VARY_HEADERS
		MATCH_INVALID_ENCODING MATCH_BODY_MODE REDACT_HEADERS REDACT_QUERY_PARAMS REDACT_JSON_PATHS MAX_CAPTURE_BODY
		UPSTREAM_TIMEOUT UPSTREAM_CA_FILE UPSTREAM_TLS_VERIFY UPSTREAM_TLS_INSECURE_SKIP_VERIFY SHUTDOWN_TIMEOUT
		RETENTION_MAX_AGE SQLITE_BUSY_TIMEOUT VOLATILE_HEADERS LINK_REWRITE STRICT_COVERAGE ETAG_ENABLED
		PUBLIC_BASE_URL HYBRID_FALLBACK HYBRID_REPLAY_FALLBACK FALLBACK_ALLOW_HOSTS FALLBACK_WRITE_ALLOW`)
}

// Jeder Schlüssel des Produkts ist als Name einer Umgebung gültig, und alle zugleich erreichen das Binary in
// der Reihenfolge der Datei (SPEC-200 Nr. 6 a, 7 b).
func TestHandbuchUmgebungSchluesselDesProdukts(t *testing.T) {
	namen := produktSchluessel()
	if len(namen) != 41 || !slices.Contains(namen, "UPSTREAM_TLS_INSECURE_SKIP_VERIFY") {
		t.Fatalf("%d Namen, erwartet 41", len(namen))
	}
	var paare []string
	for _, n := range namen {
		paare = append(paare, n+"=v")
		env, _, grund := kopfzeile(kopfzeileMit([]string{n + "=v"}, nil))
		if grund != "" || !slices.Equal(env, []string{n + "=v"}) {
			t.Errorf("%s: Grund %q, Umgebung %q", n, grund, env)
		}
	}
	u := neuesUmgUmfeld(t, map[string]string{"k.txt": leereDatei(paare, []string{"lauf"})})
	u.laufGruen(t)
	if got := u.umgebung(t, "lauf"); !slices.Equal(got, paare) {
		t.Fatalf("Umgebung %q, erwartet %q", got, paare)
	}
}

// Länge des Namens und des Werts und Zahl der Paare haben keine Grenze. Prüfgrenze: ein Name jeder Länge von
// 1 bis 256, ein Wert jeder Länge von 1 bis 4096 (über den 2048 Bytes von PUBLIC_BASE_URL), 1 bis 128 Paare.
func TestHandbuchUmgebungLaengen(t *testing.T) {
	n := 0
	pruefe := func(paare []string) {
		n++
		env, _, grund := kopfzeile(kopfzeileMit(paare, nil))
		if grund != "" || !slices.Equal(env, paare) {
			t.Fatalf("%d Paare, letztes %d Zeichen: Grund %q, %d Paare gelesen", len(paare), len(paare[len(paare)-1]), grund, len(env))
		}
	}
	for l := 1; l <= 256; l++ {
		pruefe([]string{"A" + strings.Repeat("B_9", l)[:l-1] + "=v"})
	}
	for l := 1; l <= 4096; l++ {
		pruefe([]string{"A=" + strings.Repeat("a", l)})
	}
	var paare []string
	for i := range 128 {
		paare = append(paare, fmt.Sprintf("N%d=v", i))
		pruefe(paare)
	}
	if n != 256+4096+128 {
		t.Fatalf("%d Elemente, erwartet %d", n, 256+4096+128)
	}
}

// Jedes Byte als ganzer Wert und im Wert, dazu der leere Wert und das Paar ohne = (514 Elemente). Orakel:
// A-Z a-z 0-9 . _ = - : / als Liste.
func TestHandbuchUmgebungWerte(t *testing.T) {
	menge := "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789._=-:/"
	n := 0
	pruefe := func(paar string, soll bool) {
		n++
		env, _, grund := kopfzeile("$ docker run --rm -e " + paar + " odata-recorder:build /out/odata-recorder")
		if (grund == "") != soll || soll && !slices.Equal(env, []string{paar}) {
			t.Errorf("%q: Grund %q, Umgebung %q, erwartet gültig=%v", paar, grund, env, soll)
		}
	}
	for i := range 256 {
		c := byte(i)
		in := strings.IndexByte(menge, c) >= 0
		pruefe(string([]byte{'A', '=', c}), in)
		pruefe(string([]byte{'A', '=', 'x', c, 'y'}), in)
	}
	pruefe("A=", false)
	pruefe("A", false)
	if n != 514 {
		t.Fatalf("%d Elemente, erwartet 514", n)
	}
}

// Jede andere Schreibung als ` -e Name=Wert` vor dem Image ist `Beispiel-Datei ungültig`, und das Binary
// läuft für die Datei nicht (SPEC-200 Nr. 6 a, 6 d; 21 Formen).
func TestHandbuchUmgebungSchreibung(t *testing.T) {
	const img, pfad = "odata-recorder:build", "/out/odata-recorder"
	ende := " " + img + " " + pfad
	koepfe := []string{
		"$ docker run --rm -e",
		"$ docker run --rm -e" + ende,
		"$ docker run --rm -e " + ende,
		"$ docker run --rm --env A=1" + ende,
		"$ docker run --rm --env=A=1" + ende,
		"$ docker run --rm -eA=1" + ende,
		"$ docker run --rm -e=A=1" + ende,
		"$ docker run --rm -E A=1" + ende,
		"$ docker run --rm  -e A=1" + ende,
		"$ docker run --rm -e  A=1" + ende,
		"$ docker run --rm -e\tA=1" + ende,
		"$ docker run --rm -e A=1 " + ende,
		"$ docker run --rm " + ende,
		"$ docker run -i --rm" + ende,
		"$ docker run --rm -i" + ende,
		"$ docker run --rm -e A=1 -t" + ende,
		"$ docker run --rm A=1" + ende,
		"$ docker run --rm -e A=1 B=2" + ende,
		"$ docker run --rm " + img + " -e A=1 " + pfad,
		"$ docker run --rm -e A=1" + img + " " + pfad,
		"$ docker run --rm -e A=1" + ende + "x",
	}
	if len(koepfe) != 21 {
		t.Fatalf("%d Formen, erwartet 21", len(koepfe))
	}
	for _, k := range koepfe {
		erwarteUngueltig(t, "k.txt", bspDatei(k, nil, nil, "0\n"))
	}
}

// Ein Name steht höchstens einmal, gleich ob mit gleichem oder anderem Wert, benachbart oder mit einem
// Paar dazwischen; Namen, die einander als Anfang haben, sind verschieden (SPEC-200 Nr. 6 a).
func TestHandbuchUmgebungDublette(t *testing.T) {
	for _, paare := range [][]string{
		{"A=1", "A=1"}, {"A=1", "A=2"}, {"A=1", "B=1", "A=1"}, {"A=1", "B=2", "A=3"}, {"B=0", "A=1", "A=2"},
	} {
		erwarteUngueltig(t, "k.txt", leereDatei(paare, nil))
	}
	paare := []string{"A=1", "AB=1", "A_=1", "B=1"}
	u := neuesUmgUmfeld(t, map[string]string{"k.txt": leereDatei(paare, []string{"lauf"})})
	u.laufGruen(t)
	if got := u.umgebung(t, "lauf"); !slices.Equal(got, paare) {
		t.Fatalf("Umgebung %q", got)
	}
}

// Ein Lauf mit Umgebung, der nicht endet, ist `Zeitgrenze überschritten` (SPEC-200 Nr. 6 d, 7 c).
func TestHandbuchUmgebungZeitgrenze(t *testing.T) {
	u := neuesUmgUmfeld(t, map[string]string{"k.txt": leereDatei([]string{"A=1"}, []string{"hang"})})
	u.m.u.Zeitgrenze = 200 * time.Millisecond
	code, _, errText := u.m.lauf()
	erwarte(t, code, errText, exitBefund, "k.txt: Zeitgrenze überschritten")
}

// Zwei Verstöße in einer Kopfzeile geben genau einen Befund; ein Verstoß der Kopfzeile geht dem der
// Trennzeilen und des Ausgangswerts vor; die Datei wird nicht gefahren (SPEC-200 Nr. 6 d).
func TestHandbuchUmgebungEinBefund(t *testing.T) {
	zweiImKopf := "$ docker run --rm -e A=1 -e A=1 -e b=1 odata-recorder:build /out/odata-recorder"
	kopfDoppelt := "$ docker run --rm -e A=1 -e A=2 odata-recorder:build /out/odata-recorder"
	for _, inhalt := range []string{
		bspDatei(zweiImKopf, nil, nil, "0\n"),
		strings.Join([]string{kopfDoppelt, sepStd, sepErr, "256"}, "\n") + "\n",
		strings.Join([]string{zweiImKopf, sepErr, sepStd, sepEx, "x"}, "\n") + "\n",
	} {
		m := bspUmfeld(t, "k.txt", inhalt, okAntworten())
		code, _, errText := m.lauf()
		if c := strings.Count(errText, "k.txt: Beispiel-Datei ungültig: "); code != exitBefund || c != 1 {
			t.Fatalf("%q: Exit %d, %d Befunde: %q", inhalt, code, c, errText)
		}
		enthaelt2(t, errText, "k.txt: Beispiel-Datei ungültig: Kopfzeile: ")
		if n := len(m.e.starts(t)); n != 1 {
			t.Fatalf("%q: %d Starts", inhalt, n)
		}
	}
}
