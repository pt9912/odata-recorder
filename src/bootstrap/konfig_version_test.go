package bootstrap_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pt9912/odata-recorder/src/bootstrap"
)

// Die Gründe der Verstöße, unabhängig vom Code aus SPEC-110 Nr. 9 und 17 abgeschrieben.
const (
	grundVersionAufzaehlung = "Wert nicht in der Aufzählung: 4.0, 2.0"
	grundVersionHybrid      = "Modus hybrid für Version 2.0 nicht unterstützt"
	grundDoppeltGesetzt     = "zugleich mit SERVICES_FILE gesetzt"
	grundNurZeichenkette    = "muss eine Zeichenkette sein"
)

// versionW ist die Menge W: die zwei Versionen (SPEC-110 Nr. 17 a).
func versionW() []string { return []string{"4.0", "2.0"} }

// versionFall ist eine Eingabe der Menge R und der Wert, den die Zusage dazu nennt.
type versionFall struct{ eingabe, soll string }

// versionR ist die Menge R: Randleerraum um jeden Wert von W, 4 Zeichen (Leerzeichen, Tabulator, LF, CR) × 3 Seiten × 2 Werte = 24.
func versionR() []versionFall {
	var aus []versionFall
	for _, w := range versionW() {
		for _, z := range []string{" ", "\t", "\n", "\r"} {
			aus = append(aus, versionFall{z + w, w}, versionFall{w + z, w}, versionFall{z + w + z, w})
		}
	}
	return aus
}

// nbsp ist U+00A0 aus Bytewerten (AGENTS.md §3.18); der Rand zählt nicht als Leerraum (SPEC-110 Nr. 1).
func nbsp() string { return string([]byte{0xC2, 0xA0}) }

// versionF ist die Menge F der fremden Werte, 27: je Wert von W neun Abwandlungen (Präfix v, V und 0; Suffix 0, .0 und x; Komma
// statt Punkt; Punkt entfernt; nur der Major), NBSP vor und nach jedem Wert von W, dazu fünf Nachbarn.
func versionF() []string {
	var f []string
	for _, w := range versionW() {
		f = append(f, "v"+w, "V"+w, "0"+w, w+"0", w+".0", w+"x", strings.Replace(w, ".", ",", 1), strings.Replace(w, ".", "", 1), w[:1])
		f = append(f, nbsp()+w, w+nbsp())
	}
	return append(f, "1.0", "2.1", "3.0", "4.01", "5.0")
}

// versionT sind die rohen JSON-Werte falschen Typs eines Feldes der Datei: Zahl, Wahrheitswert, Array, Objekt.
func versionT() []string { return []string{`1`, `true`, `[]`, `{}`} }

// belegungen sind die Folgen aus W der Länge n (2^n).
func belegungen(n int) [][]string {
	var aus [][]string
	for maske := 0; maske < 1<<n; maske++ {
		b := make([]string, n)
		for i := range b {
			b[i] = versionW()[(maske>>(n-1-i))&1]
		}
		aus = append(aus, b)
	}
	return aus
}

// alleBelegungen sind die Belegungen für N = 1, 2, 3 (2 + 4 + 8 = 14).
func alleBelegungen() [][]string {
	var aus [][]string
	for n := 1; n <= 3; n++ {
		aus = append(aus, belegungen(n)...)
	}
	return aus
}

func mitV2(b []string) bool { return slices.Contains(b, "2.0") }

// versionDatei schreibt eine SERVICES_FILE mit einem Eintrag je Element von roh: id und service_root aus dem Index, dazu das Feld
// odata_version mit dem rohen JSON-Wert, wenn er nicht leer ist.
func versionDatei(t *testing.T, roh []string) string {
	t.Helper()
	var eintraege []string
	for i, v := range roh {
		e := fmt.Sprintf(`{"id":"s%d","service_root":"/s%d"`, i, i)
		if v != "" {
			e += `,"odata_version":` + v
		}
		eintraege = append(eintraege, e+"}")
	}
	return schreibe(t, "["+strings.Join(eintraege, ",")+"]")
}

// versionJSON ist der Wert als JSON-Zeichenkette.
func versionJSON(t *testing.T, s string) string {
	t.Helper()
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// zaehle verlangt die Zahl der Elemente einer Menge, damit eine Schleife nicht still leer läuft.
func zaehle(t *testing.T, name string, ist, soll int) {
	t.Helper()
	if ist != soll {
		t.Fatalf("Menge %s hat %d Elemente, erwartet %d", name, ist, soll)
	}
}

// versionEinzel ist eine gültige Umgebung im Modus record mit Einzelschlüsseln.
func versionEinzel(t *testing.T, extra ...string) []string { return append(basis(t), extra...) }

// keinDatenverzeichnis verlangt, dass DATA_DIR der Umgebung nicht angelegt ist (SPEC-110 Nr. 11).
func keinDatenverzeichnis(t *testing.T, env []string) {
	t.Helper()
	for i := len(env) - 1; i >= 0; i-- {
		if dir, ok := strings.CutPrefix(env[i], "DATA_DIR="); ok {
			if _, err := os.Stat(dir); err == nil {
				t.Errorf("DATA_DIR %s ist angelegt", dir)
			}
			return
		}
	}
	t.Fatal("kein DATA_DIR in der Umgebung")
}

// TestVersionEinzelGueltig fängt A01: der Einzelschlüssel mit 4.0 oder 2.0, auch mit Randleerraum, erreicht Dienste[0].Version ohne
// den Rand (SPEC-110 Nr. 17 a). Menge W und R, 26 Eingaben, Erwartung aus der Menge.
func TestVersionEinzelGueltig(t *testing.T) {
	var faelle []versionFall
	for _, w := range versionW() {
		faelle = append(faelle, versionFall{w, w})
	}
	zaehle(t, "W", len(faelle), 2)
	zaehle(t, "R", len(versionR()), 24)
	faelle = append(faelle, versionR()...)
	for _, f := range faelle {
		k, zeilen := lade(t, versionEinzel(t, "SERVICE_ODATA_VERSION="+f.eingabe)...)
		if len(zeilen) != 0 || len(k.Dienste) != 1 || k.Dienste[0].Version != f.soll {
			t.Errorf("SERVICE_ODATA_VERSION=%q: Zeilen %q, Dienste %+v, erwartet Version %q", f.eingabe, zeilen, k.Dienste, f.soll)
		}
	}
}

// TestVersionEinzelFehlt fängt A02: fehlend, leer und nur Leerraum gelten 4.0, die Konfiguration trägt nie einen leeren Wert.
func TestVersionEinzelFehlt(t *testing.T) {
	eingaben := [][]string{nil, {"SERVICE_ODATA_VERSION="}}
	for _, z := range []string{" ", "\t", "\n", "\r"} {
		eingaben = append(eingaben, []string{"SERVICE_ODATA_VERSION=" + z})
	}
	zaehle(t, "fehlend, leer, Leerraum", len(eingaben), 6)
	for _, e := range eingaben {
		k, zeilen := lade(t, versionEinzel(t, e...)...)
		if len(zeilen) != 0 || len(k.Dienste) != 1 || k.Dienste[0].Version != "4.0" {
			t.Errorf("Eingabe %q: Zeilen %q, Dienste %+v, erwartet Version 4.0", e, zeilen, k.Dienste)
		}
	}
}

// TestVersionEinzelFremd fängt A03: jeder fremde Wert ist genau eine Zeile ohne den Wert, und DATA_DIR bleibt unangelegt
// (SPEC-110 Nr. 11, 17 a und c). Menge F, 27, disjunkt zu W und R.
func TestVersionEinzelFremd(t *testing.T) {
	f := versionF()
	zaehle(t, "F", len(f), 27)
	bekannt := map[string]bool{}
	for _, w := range versionW() {
		bekannt[w] = true
	}
	for _, r := range versionR() {
		bekannt[r.eingabe] = true
	}
	gesehen := map[string]bool{}
	for _, w := range f {
		if bekannt[w] || gesehen[w] {
			t.Fatalf("F enthält %q doppelt oder aus W und R", w)
		}
		gesehen[w] = true
	}
	for _, w := range f {
		env := versionEinzel(t, "SERVICE_ODATA_VERSION="+w)
		_, zeilen := lade(t, env...)
		if want := []string{zeile("SERVICE_ODATA_VERSION", grundVersionAufzaehlung)}; !slices.Equal(zeilen, want) {
			t.Errorf("SERVICE_ODATA_VERSION=%q: Zeilen %q, erwartet %q", w, zeilen, want)
		}
		keinDatenverzeichnis(t, env)
	}
}

// TestVersionDatei fängt A04: odata_version je Eintrag wirkt für diesen Eintrag und für keinen anderen (SPEC-110 Nr. 9, 17 a). Die Datei
// hat 1, 2 oder 3 Einträge (6 Positionen) und je Position fünf Wertklassen (30); die Nachbarn tragen den anderen Wert.
func TestVersionDatei(t *testing.T) {
	klassen := []struct{ name, roh, soll string }{
		{"2.0", `"2.0"`, "2.0"},
		{"2.0 mit Randleerraum", versionJSON(t, " \t2.0\r\n "), "2.0"},
		{"fehlend", ``, "4.0"},
		{"null", `null`, "4.0"},
		{"leer", `""`, "4.0"},
	}
	zaehle(t, "Wertklassen", len(klassen), 5)
	positionen, zellen := 0, 0
	for n := 1; n <= 3; n++ {
		for pos := 0; pos < n; pos++ {
			positionen++
			for _, kl := range klassen {
				zellen++
				nachbarRoh, nachbarSoll := `"2.0"`, "2.0"
				if kl.soll == "2.0" {
					nachbarRoh, nachbarSoll = `"4.0"`, "4.0"
				}
				roh := make([]string, n)
				soll := make([]string, n)
				for i := range roh {
					roh[i], soll[i] = nachbarRoh, nachbarSoll
				}
				roh[pos], soll[pos] = kl.roh, kl.soll
				env := []string{"MODE=replay", "DATA_DIR=" + filepath.Join(t.TempDir(), "d"), "SERVICES_FILE=" + versionDatei(t, roh)}
				k, zeilen := lade(t, env...)
				got := make([]string, len(k.Dienste))
				for i, d := range k.Dienste {
					got[i] = d.Version
				}
				if len(zeilen) != 0 || !slices.Equal(got, soll) {
					t.Errorf("Klasse %q an Position %d von %d: Zeilen %q, Versionen %q, erwartet %q", kl.name, pos, n, zeilen, got, soll)
				}
			}
		}
	}
	zaehle(t, "Positionen", positionen, 6)
	zaehle(t, "Zellen", zellen, 30)
}

// TestVersionDateiFremd fängt A05: ein fremder Wert ist die Zeile mit dem Index des Eintrags, ein Feld falschen Typs allein „muss eine
// Zeichenkette sein“, keine zweite Zeile (SPEC-110 Nr. 9, 17 a). F und T × 6 Positionen, 186 Zellen.
func TestVersionDateiFremd(t *testing.T) {
	f, typen := versionF(), versionT()
	zaehle(t, "F", len(f), 27)
	zaehle(t, "T", len(typen), 4)
	var faelle []struct{ roh, grund string }
	for _, w := range f {
		faelle = append(faelle, struct{ roh, grund string }{versionJSON(t, w), grundVersionAufzaehlung})
	}
	for _, roh := range typen {
		faelle = append(faelle, struct{ roh, grund string }{roh, grundNurZeichenkette})
	}
	positionen := 0
	for n := 1; n <= 3; n++ {
		for pos := 0; pos < n; pos++ {
			positionen++
			for _, fall := range faelle {
				roh := make([]string, n)
				roh[pos] = fall.roh
				env := []string{"MODE=replay", "DATA_DIR=" + filepath.Join(t.TempDir(), "d"), "SERVICES_FILE=" + versionDatei(t, roh)}
				_, zeilen := lade(t, env...)
				want := []string{zeile(fmt.Sprintf("SERVICES_FILE[%d].odata_version", pos), fall.grund)}
				if !slices.Equal(zeilen, want) {
					t.Errorf("Eintrag %d von %d mit %s: Zeilen %q, erwartet %q", pos, n, fall.roh, zeilen, want)
				}
			}
		}
	}
	zaehle(t, "Positionen", positionen, 6)
	zaehle(t, "Zellen", positionen*len(faelle), 186)
}

// TestDoppelkonfiguration fängt A06 und Q3: jeder der fünf Einzelschlüssel zugleich mit SERVICES_FILE ist allein die Zeile der
// Doppelkonfiguration, auch SERVICE_ODATA_VERSION und SERVICE_QUERY_PLUS mit fremdem Wert, neben einem Service der Version 4.0
// (SPEC-110 Nr. 9, 17 a, 18 a). 5 Schlüssel × {gültig, fremd}.
func TestDoppelkonfiguration(t *testing.T) {
	schluessel, werte := doppelSchluessel(), doppelWerte()
	zaehle(t, "Einzelschlüssel", len(schluessel), 5)
	zellen := 0
	for _, key := range schluessel {
		zaehle(t, "Werte von "+key, len(werte[key]), 2)
		for _, w := range werte[key] {
			zellen++
			env := []string{"MODE=replay", "DATA_DIR=" + filepath.Join(t.TempDir(), "d"), "SERVICES_FILE=" + versionDatei(t, []string{""}), key + "=" + w}
			_, zeilen := lade(t, env...)
			if want := []string{zeile(key, grundDoppeltGesetzt)}; !slices.Equal(zeilen, want) {
				t.Errorf("%s=%q: Zeilen %q, erwartet %q", key, w, zeilen, want)
			}
		}
	}
	zaehle(t, "Zellen", zellen, 10)
}

// doppelSchluessel sind die fünf Einzelschlüssel des einen Services (SPEC-110 Nr. 9, 17 a, 18 a).
func doppelSchluessel() []string {
	return []string{"SERVICE_ID", "SERVICE_ROOT_PATH", "UPSTREAM_URL", "SERVICE_ODATA_VERSION", "SERVICE_QUERY_PLUS"}
}

// doppelWerte sind je Einzelschlüssel ein gültiger und ein fremder Wert.
func doppelWerte() map[string][2]string {
	return map[string][2]string{
		"SERVICE_ID":            {"x", "a b"},
		"SERVICE_ROOT_PATH":     {"/x", "x"},
		"UPSTREAM_URL":          {"https://h.test/odata", "ftp://h"},
		"SERVICE_ODATA_VERSION": {"2.0", "v2.0"},
		"SERVICE_QUERY_PLUS":    {"space", "plus"},
	}
}

// leerraumZeichen sind die vier Zeichen des Leerraums (SPEC-110 Nr. 1).
func leerraumZeichen() []string { return []string{" ", "\t", "\n", "\r"} }

// keinLeerraum sind Zeichen, die dem Leerraum gleichen und im Wert bleiben (SPEC-110 Nr. 1): U+00A0 und U+0085 aus ihren Bytes, VT und FF.
func keinLeerraum() []string {
	return []string{nbsp(), string([]byte{0xC2, 0x85}), string([]byte{0x0B}), string([]byte{0x0C})}
}

// versionFremd ist das erwartete Ergebnis einer Wertform, die ein Verstoß am Schlüssel ist.
const versionFremd = "fremd"

// versionWertform ist eine Form des Werts einer Version (roh) und die wirksame Version, die SPEC-110 Nr. 1 und 17 a dazu nennen.
type versionWertform struct{ name, roh, soll string }

// versionWertformen ist die Menge der Formen eines Werts: W (2), R (24), leer (1), nur Leerraum je Zeichen (4), ein Zeichen, das kein
// Leerraum ist (4), ein solches Zeichen zwischen Leerraum (4) und der Text null (1) = 40. Die Erwartung steht je Form in der Menge.
func versionWertformen() []versionWertform {
	var f []versionWertform
	for _, w := range versionW() {
		f = append(f, versionWertform{"W", w, w})
	}
	for _, r := range versionR() {
		f = append(f, versionWertform{"R", r.eingabe, r.soll})
	}
	f = append(f, versionWertform{"leer", "", "4.0"})
	for _, z := range leerraumZeichen() {
		f = append(f, versionWertform{"nur Leerraum", z, "4.0"})
	}
	for _, z := range keinLeerraum() {
		f = append(f, versionWertform{"kein Leerraum", z, versionFremd})
	}
	for _, z := range keinLeerraum() {
		f = append(f, versionWertform{"kein Leerraum zwischen Leerraum", " " + z + "\t", versionFremd})
	}
	return append(f, versionWertform{"Text null", "null", versionFremd})
}

// pruefeWertform verlangt zu einer Wertform das Ergebnis der Konfiguration: die wirksame Version ohne Zeile oder allein die Zeile des
// Verstoßes am Schlüssel.
func pruefeWertform(t *testing.T, quelle string, f versionWertform, schluessel string, k bootstrap.Konfiguration, zeilen []string) {
	t.Helper()
	if f.soll == versionFremd {
		if want := []string{zeile(schluessel, grundVersionAufzaehlung)}; !slices.Equal(zeilen, want) {
			t.Errorf("%s, Form %s (%q): Zeilen %q, erwartet %q", quelle, f.name, f.roh, zeilen, want)
		}
		return
	}
	if len(zeilen) != 0 || len(k.Dienste) != 1 || k.Dienste[0].Version != f.soll {
		t.Errorf("%s, Form %s (%q): Zeilen %q, Dienste %+v, erwartet Version %q", quelle, f.name, f.roh, zeilen, k.Dienste, f.soll)
	}
}

// TestVersionWertformen fängt die Formen eines Werts an jeder Quelle (A01 bis A05, A09; SPEC-110 Nr. 1, 9, 17 a): der Rand wird nur um
// die vier Zeichen des Leerraums entfernt, ein Wert aus Leerraum gilt als ungesetzt, jedes andere Zeichen bleibt, auch eines, das dem
// Leerraum gleicht, und der Text null ist fremd. Menge: die 40 Formen × die Quellen Einzelschlüssel, Feld der Datei und Einzelschlüssel
// im Modus hybrid (120), dazu in der Datei das fehlende Feld und das JSON-null (2), die 4.0 gelten.
func TestVersionWertformen(t *testing.T) {
	formen := versionWertformen()
	zaehle(t, "Wertformen", len(formen), 40)
	dir := func() string { return "DATA_DIR=" + filepath.Join(t.TempDir(), "d") }
	zellen := 0
	for _, f := range formen {
		zellen++
		k, zeilen := lade(t, versionEinzel(t, "SERVICE_ODATA_VERSION="+f.roh)...)
		pruefeWertform(t, "Einzelschlüssel", f, "SERVICE_ODATA_VERSION", k, zeilen)
		zellen++
		k, zeilen = lade(t, "MODE=replay", dir(), "SERVICES_FILE="+versionDatei(t, []string{versionJSON(t, f.roh)}))
		pruefeWertform(t, "Datei", f, "SERVICES_FILE[0].odata_version", k, zeilen)
		zellen++
		_, zeilen = lade(t, "MODE=hybrid", dir(), "SERVICE_ODATA_VERSION="+f.roh)
		var want []string
		switch f.soll {
		case "2.0":
			want = []string{zeile("MODE", grundVersionHybrid)}
		case versionFremd:
			want = []string{zeile("SERVICE_ODATA_VERSION", grundVersionAufzaehlung)}
		}
		if !slices.Equal(zeilen, want) {
			t.Errorf("hybrid, Form %s (%q): Zeilen %q, erwartet %q", f.name, f.roh, zeilen, want)
		}
	}
	zaehle(t, "Zellen", zellen, 3*40)
	for _, e := range []versionWertform{{"Feld fehlt", "", "4.0"}, {"JSON-null", "null", "4.0"}} {
		zellen++
		k, zeilen := lade(t, "MODE=replay", dir(), "SERVICES_FILE="+versionDatei(t, []string{e.roh}))
		pruefeWertform(t, "Datei", e, "SERVICES_FILE[0].odata_version", k, zeilen)
	}
	zaehle(t, "Zellen mit den zwei Formen der Datei", zellen, 3*40+2)
}

// TestDoppelkonfigurationWertformen fängt A06 für jede Form eines Werts: ein Einzelschlüssel zugleich mit SERVICES_FILE ist allein die
// Zeile der Doppelkonfiguration, sobald sein Wert nach dem Entfernen des Rands nicht leer ist; ein leerer Wert und ein Wert aus Leerraum
// gelten als ungesetzt und nehmen die Datei an (SPEC-110 Nr. 1, 9, 17 a, 18 a). Menge: 5 Schlüssel × 20 Formen (leer, nur Leerraum je Zeichen,
// ein Zeichen, das kein Leerraum ist, ein solches zwischen Leerraum, der Text null, ein gültiger Wert, der gültige Wert mit Rand aus je
// einem Leerraumzeichen, ein fremder Wert) = 100.
func TestDoppelkonfigurationWertformen(t *testing.T) {
	werte := doppelWerte()
	zellen := 0
	for _, key := range doppelSchluessel() {
		type form struct {
			name, roh string
			gesetzt   bool
		}
		formen := []form{{"leer", "", false}}
		for _, z := range leerraumZeichen() {
			formen = append(formen, form{"nur Leerraum", z, false}, form{"gültig mit Rand", z + werte[key][0] + z, true})
		}
		for _, z := range keinLeerraum() {
			formen = append(formen, form{"kein Leerraum", z, true}, form{"kein Leerraum zwischen Leerraum", " " + z + "\t", true})
		}
		formen = append(formen, form{"Text null", "null", true}, form{"gültig", werte[key][0], true}, form{"fremd", werte[key][1], true})
		zaehle(t, "Formen von "+key, len(formen), 20)
		for _, f := range formen {
			zellen++
			env := []string{"MODE=replay", "DATA_DIR=" + filepath.Join(t.TempDir(), "d"), "SERVICES_FILE=" + versionDatei(t, []string{""}), key + "=" + f.roh}
			_, zeilen := lade(t, env...)
			var want []string
			if f.gesetzt {
				want = []string{zeile(key, grundDoppeltGesetzt)}
			}
			if !slices.Equal(zeilen, want) {
				t.Errorf("%s=%q (%s): Zeilen %q, erwartet %q", key, f.roh, f.name, zeilen, want)
			}
		}
	}
	zaehle(t, "Zellen", zellen, 100)
}

// TestHybridMitV2 fängt A07: hybrid mit mindestens einem Service 2.0 ist genau eine Zeile am Schlüssel MODE, gleich wie viele und an
// welcher Stelle, und DATA_DIR bleibt unangelegt; Start endet mit Exit 1 und derselben Zeile (SPEC-110 Nr. 11, 17 b und c).
// Menge 12: der Einzelschlüssel (1) und die Datei mit N = 1, 2, 3 Einträgen, jede Belegung mit mindestens einem 2.0 (1 + 3 + 7).
func TestHybridMitV2(t *testing.T) {
	type konfig struct {
		name string
		env  []string
	}
	var faelle []konfig
	dir := func() string { return "DATA_DIR=" + filepath.Join(t.TempDir(), "d") }
	faelle = append(faelle, konfig{"Einzelschlüssel", []string{"MODE=hybrid", "SERVICE_ODATA_VERSION=2.0", dir()}})
	je := map[int]int{}
	for n := 1; n <= 3; n++ {
		for _, b := range belegungen(n) {
			if !mitV2(b) {
				continue
			}
			je[n]++
			roh := make([]string, n)
			for i, v := range b {
				roh[i] = versionJSON(t, v)
			}
			faelle = append(faelle, konfig{fmt.Sprint("Datei ", b), []string{"MODE=hybrid", dir(), "SERVICES_FILE=" + versionDatei(t, roh)}})
		}
	}
	if je[1] != 1 || je[2] != 3 || je[3] != 7 || len(faelle) != 12 {
		t.Fatalf("Menge: %v, %d Konfigurationen, erwartet 1, 3, 7 und 12", je, len(faelle))
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	for _, f := range faelle {
		want := zeile("MODE", grundVersionHybrid)
		_, zeilen := lade(t, f.env...)
		if !slices.Equal(zeilen, []string{want}) {
			t.Errorf("%s: Zeilen %q, erwartet allein %q", f.name, zeilen, want)
		}
		keinDatenverzeichnis(t, f.env)
		var stderr syncPuffer
		if exit := bootstrap.StartMit(ctx, f.env, &stderr, bootstrap.StandardBauteile()); exit != bootstrap.ExitKonfiguration || stderr.String() != want+"\n" {
			t.Errorf("%s: Start endet mit %d und %q, erwartet %d und %q", f.name, exit, stderr.String(), bootstrap.ExitKonfiguration, want+"\n")
		}
		keinDatenverzeichnis(t, f.env)
	}
}

// TestVersionModus fängt A08: allein hybrid mit 2.0 verletzt; record, replay und mock nehmen jede Version; bei ungültigem MODE
// meldet allein MODE seine Form (SPEC-110 Nr. 8, 17 b). Tabelle 5 Modi × 2 Versionen.
func TestVersionModus(t *testing.T) {
	modi := []string{"record", "replay", "mock", "hybrid", "Mock"}
	zaehle(t, "Modi", len(modi), 5)
	zaehle(t, "Versionen", len(versionW()), 2)
	for _, modus := range modi {
		for _, v := range versionW() {
			env := []string{"MODE=" + modus, "SERVICE_ODATA_VERSION=" + v, "UPSTREAM_URL=https://h.test/odata", "DATA_DIR=" + filepath.Join(t.TempDir(), "d")}
			var want []string
			switch {
			case modus == "Mock":
				want = []string{zeile("MODE", "Wert nicht in der Aufzählung: record, replay, mock, hybrid")}
			case modus == "hybrid" && v == "2.0":
				want = []string{zeile("MODE", grundVersionHybrid)}
			}
			if _, zeilen := lade(t, env...); !slices.Equal(zeilen, want) {
				t.Errorf("MODE=%s, Version %s: Zeilen %q, erwartet %q", modus, v, zeilen, want)
			}
		}
	}
}

// TestVersionFremdHybrid fängt A09: ein fremder Wert zählt weder als 2.0 noch als 4.0; mit hybrid meldet er allein seine Form
// (SPEC-110 Nr. 17 b). Menge F, 27.
func TestVersionFremdHybrid(t *testing.T) {
	f := versionF()
	zaehle(t, "F", len(f), 27)
	for _, w := range f {
		env := []string{"MODE=hybrid", "SERVICE_ODATA_VERSION=" + w, "DATA_DIR=" + filepath.Join(t.TempDir(), "d")}
		_, zeilen := lade(t, env...)
		if want := []string{zeile("SERVICE_ODATA_VERSION", grundVersionAufzaehlung)}; !slices.Equal(zeilen, want) {
			t.Errorf("hybrid mit SERVICE_ODATA_VERSION=%q: Zeilen %q, erwartet %q", w, zeilen, want)
		}
	}
}

// TestVersionMeldung fängt A10: alle Verstöße stehen in einer Meldung, nach Schlüssel in Bytefolge, MODE vor SERVICE_ODATA_VERSION und
// vor SERVICES_FILE[…] (SPEC-110 Nr. 12, 17 c). Vier Begleitverstöße zu hybrid mit 2.0, deren Schlüssel vor MODE stehen oder (die
// Datei) nach ihm; zwei weitere Schlüssel hinter MODE halten die Folge auch dort.
func TestVersionMeldung(t *testing.T) {
	hybridV2 := func(extra ...string) []string {
		return append([]string{"MODE=hybrid", "SERVICE_ODATA_VERSION=2.0", "DATA_DIR=" + filepath.Join(t.TempDir(), "d")}, extra...)
	}
	datei := func() []string {
		return []string{"MODE=hybrid", "DATA_DIR=" + filepath.Join(t.TempDir(), "d"), "SERVICES_FILE=" + versionDatei(t, []string{`"2.0"`, versionJSON(t, "v2.0")})}
	}
	modus := zeile("MODE", grundVersionHybrid)
	vorher := []struct {
		name string
		env  []string
		want []string
	}{
		{"LISTEN", hybridV2("LISTEN=kaputt"), []string{zeile("LISTEN", "Adresse muss host:port sein, Port 1 bis 65535"), modus}},
		{"HYBRID_FALLBACK", hybridV2("HYBRID_FALLBACK=vielleicht"), []string{zeile("HYBRID_FALLBACK", "Wert nicht in der Aufzählung: disabled, enabled"), modus}},
		{"SERVICE_ID", hybridV2("SERVICE_ID=a b"), []string{modus, zeile("SERVICE_ID", "1 bis 64 Zeichen aus Buchstaben, Ziffern, ., _ und -")}},
		{"fremde Version eines zweiten Eintrags", datei(), []string{modus, zeile("SERVICES_FILE[1].odata_version", grundVersionAufzaehlung)}},
	}
	zaehle(t, "Begleitverstöße", len(vorher), 4)
	nachher := []struct {
		name string
		env  []string
		want []string
	}{
		{"SERVICE_ROOT_PATH", hybridV2("SERVICE_ROOT_PATH=x"), []string{modus, zeile("SERVICE_ROOT_PATH", "muss / sein oder Segmente /a/b ohne abschließenden Schrägstrich")}},
		{"UPSTREAM_URL", hybridV2("UPSTREAM_URL=ftp://h"), []string{modus, zeile("UPSTREAM_URL", "keine absolute http- oder https-URL ohne Zugangsdaten, Query und Fragment")}},
	}
	zaehle(t, "Begleitverstöße hinter MODE", len(nachher), 2)
	for _, f := range append(vorher, nachher...) {
		if _, zeilen := lade(t, f.env...); !slices.Equal(zeilen, f.want) {
			t.Errorf("%s: Zeilen %q, erwartet %q", f.name, zeilen, f.want)
		}
		keinDatenverzeichnis(t, f.env)
	}
}

// Die Gründe von SPEC-110 Nr. 18 a und b, unabhängig vom Code abgeschrieben.
const (
	grundPlusAufzaehlung = "Wert nicht in der Aufzählung: space, literal"
	grundPlusNurV2       = "nur für Version 2.0"
)

// plusKlasse ist die Klasse einer Form des Werts der Lesart von `+` nach SPEC-110 Nr. 1 und 18 a.
type plusKlasse int

const (
	plusUngesetzt plusKlasse = iota
	plusGueltig
	plusFremd
)

// plusForm ist eine Form des Werts: fehlt sagt, ob Schlüssel bzw. Feld fehlen; soll ist bei einer gültigen Form der Wert ohne Rand.
type plusForm struct {
	name, roh string
	fehlt     bool
	klasse    plusKlasse
	soll      string
}

// plusFormen ist die Menge der Formen (SPEC-110 Nr. 1, 18 a): fehlend, leer, nur Leerraum, space, literal, mit Leerraum am Rand,
// Space, LITERAL, plus und NBSP am Rand = 10.
func plusFormen() []plusForm {
	return []plusForm{
		{"fehlend", "", true, plusUngesetzt, ""},
		{"leer", "", false, plusUngesetzt, ""},
		{"nur Leerraum", " \t\r\n", false, plusUngesetzt, ""},
		{"space", "space", false, plusGueltig, "space"},
		{"literal", "literal", false, plusGueltig, "literal"},
		{"mit Leerraum am Rand", "\t literal \r\n", false, plusGueltig, "literal"},
		{"Space", "Space", false, plusFremd, ""},
		{"LITERAL", "LITERAL", false, plusFremd, ""},
		{"plus", "plus", false, plusFremd, ""},
		{"NBSP am Rand", nbsp() + "space", false, plusFremd, ""},
	}
}

// plusVersion ist die Angabe der Version neben der Lesart und ihre wirksame Version: ungesetzt gilt 4.0 (SPEC-110 Nr. 17 a).
type plusVersion struct {
	name, roh, wirksam string
	fehlt              bool
}

// versionUngueltig ist die wirksame Version eines fremden Werts: weder 2.0 noch 4.0 (SPEC-110 Nr. 17 b).
const versionUngueltig = "ungültig"

// plusVersionen ist die Menge der Versionen: ungesetzt, 4.0, 2.0 und ein ungültiger Wert = 4.
func plusVersionen() []plusVersion {
	return []plusVersion{
		{"ungesetzt", "", "4.0", true}, {"4.0", "4.0", "4.0", false}, {"2.0", "2.0", "2.0", false},
		{versionUngueltig, "v2.0", versionUngueltig, false},
	}
}

// plusSoll ist der Grund am Schlüssel der Lesart (leer: keiner) und der wirksame Wert ohne Verstoß; `=` steht für den Wert der Form.
type plusSoll struct{ grund, plus string }

// plusTabelle ist die Erwartung je Klasse und wirksamer Version aus SPEC-110 Nr. 18 a bis c; eine ungültige Version meldet daneben
// allein ihre Form (Nr. 17 a), nie einen Grund am Wert der Lesart, wenn dieser gültig ist (Nr. 18 b).
func plusTabelle() map[plusKlasse]map[string]plusSoll {
	return map[plusKlasse]map[string]plusSoll{
		plusUngesetzt: {"4.0": {"", ""}, "2.0": {"", "space"}, versionUngueltig: {"", ""}},
		plusGueltig:   {"4.0": {grundPlusNurV2, ""}, "2.0": {"", "="}, versionUngueltig: {"", ""}},
		plusFremd:     {"4.0": {grundPlusAufzaehlung, ""}, "2.0": {grundPlusAufzaehlung, ""}, versionUngueltig: {grundPlusAufzaehlung, ""}},
	}
}

// plusUmgebung bildet die Umgebung am Ort (Einzelschlüssel oder Feld der Datei) mit Form und Version und liefert die Schlüssel, an
// denen Lesart und Version melden.
func plusUmgebung(t *testing.T, ort string, f plusForm, v plusVersion) (env []string, schlPlus, schlVersion string) {
	t.Helper()
	if ort == "Einzelschlüssel" {
		env = versionEinzel(t)
		if !v.fehlt {
			env = append(env, "SERVICE_ODATA_VERSION="+v.roh)
		}
		if !f.fehlt {
			env = append(env, "SERVICE_QUERY_PLUS="+f.roh)
		}
		return env, "SERVICE_QUERY_PLUS", "SERVICE_ODATA_VERSION"
	}
	e := `,"odata_version":` + versionJSON(t, v.roh)
	if v.fehlt {
		e = ""
	}
	if !f.fehlt {
		e += `,"query_plus":` + versionJSON(t, f.roh)
	}
	return plusDateiUmgebung(t, e), "SERVICES_FILE[0].query_plus", "SERVICES_FILE[0].odata_version"
}

// plusDateiUmgebung ist eine Umgebung im Modus replay mit einer SERVICES_FILE, die je Element von felder einen Eintrag mit id,
// service_root und den Feldern des Elements (ein Text, der mit `,` beginnt, oder leer) führt.
func plusDateiUmgebung(t *testing.T, felder ...string) []string {
	t.Helper()
	var eintraege []string
	for i, f := range felder {
		eintraege = append(eintraege, fmt.Sprintf(`{"id":"s%d","service_root":"/s%d"%s}`, i, i, f))
	}
	return []string{"MODE=replay", "DATA_DIR=" + filepath.Join(t.TempDir(), "d"), "SERVICES_FILE=" + schreibe(t, "["+strings.Join(eintraege, ",")+"]")}
}

// TestQueryPlusLesen fängt Q1 (SPEC-110 Nr. 18 a bis d): je Form, Ort und Version genau die Zeilen der Tabelle, byte-gleich und ohne
// den Wert, DATA_DIR bei einem Verstoß nicht angelegt; ohne Verstoß trägt der Dienst die wirksame Version und den wirksamen Wert.
// Generator: Form (10) × Ort (2) × Version (4) = 80 Zellen; Orakel: plusTabelle.
func TestQueryPlusLesen(t *testing.T) {
	formen, versionen, tabelle := plusFormen(), plusVersionen(), plusTabelle()
	zaehle(t, "Formen", len(formen), 10)
	zaehle(t, "Versionen", len(versionen), 4)
	zaehle(t, "Klassen der Tabelle", len(tabelle), 3)
	zellen := 0
	for _, f := range formen {
		for _, v := range versionen {
			soll := tabelle[f.klasse][v.wirksam]
			if soll.plus == "=" {
				soll.plus = f.soll
			}
			for _, ort := range []string{"Einzelschlüssel", "Feld"} {
				zellen++
				env, schlPlus, schlVersion := plusUmgebung(t, ort, f, v)
				var want []string
				if v.wirksam == versionUngueltig {
					want = append(want, zeile(schlVersion, grundVersionAufzaehlung))
				}
				if soll.grund != "" {
					want = append(want, zeile(schlPlus, soll.grund))
				}
				k, zeilen := lade(t, env...)
				if !slices.Equal(zeilen, want) {
					t.Errorf("%s, Form %s (%q), Version %s: Zeilen %q, erwartet %q", ort, f.name, f.roh, v.name, zeilen, want)
				}
				if len(want) > 0 {
					keinDatenverzeichnis(t, env)
					continue
				}
				if len(k.Dienste) != 1 || k.Dienste[0].Version != v.wirksam || k.Dienste[0].QueryPlus != soll.plus {
					t.Errorf("%s, Form %s (%q), Version %s: Dienste %+v, erwartet Version %s und QueryPlus %q", ort, f.name, f.roh, v.name, k.Dienste, v.wirksam, soll.plus)
				}
			}
		}
	}
	zaehle(t, "Zellen", zellen, 80)
}

// TestQueryPlusFeld fängt Q2 (SPEC-110 Nr. 9, 18 a, b): ein Feld query_plus falschen Typs meldet allein „muss eine Zeichenkette
// sein“ an seinem Eintrag, auch an 4.0, ohne Grund zur Version; null gilt als ungesetzt; steht das Feld doppelt im Objekt, gilt der
// letzte Wert. Menge: Typ (4) × Version (ungesetzt, 4.0, 2.0) × Stelle des Eintrags in Dateien mit 1 bis 3 Einträgen (6) = 72, null ×
// Version (3), doppelt (3), eine Version falschen Typs neben einem gültigen Wert (1).
func TestQueryPlusFeld(t *testing.T) {
	versionen := plusVersionen()[:3]
	zaehle(t, "Versionen", len(versionen), 3)
	zaehle(t, "Typen", len(versionT()), 4)
	versionsFeld := func(v plusVersion) string {
		if v.fehlt {
			return ""
		}
		return `,"odata_version":` + versionJSON(t, v.roh)
	}
	zellen := 0
	for _, roh := range versionT() {
		for _, v := range versionen {
			for n := 1; n <= 3; n++ {
				for pos := 0; pos < n; pos++ {
					zellen++
					felder := make([]string, n)
					for i := range felder {
						felder[i] = `,"odata_version":"2.0"`
					}
					felder[pos] = versionsFeld(v) + `,"query_plus":` + roh
					_, zeilen := lade(t, plusDateiUmgebung(t, felder...)...)
					if want := []string{zeile(fmt.Sprintf("SERVICES_FILE[%d].query_plus", pos), grundNurZeichenkette)}; !slices.Equal(zeilen, want) {
						t.Errorf("query_plus %s an Eintrag %d von %d, Version %s: Zeilen %q, erwartet %q", roh, pos, n, v.name, zeilen, want)
					}
				}
			}
		}
	}
	zaehle(t, "Zellen mit falschem Typ", zellen, 72)
	faelle := []struct {
		name, felder string
		zeilen       []string
		plus         string
	}{
		{"null ohne Version", `,"query_plus":null`, nil, ""},
		{"null an 4.0", `,"odata_version":"4.0","query_plus":null`, nil, ""},
		{"null an 2.0", `,"odata_version":"2.0","query_plus":null`, nil, "space"},
		{"doppelt, zuletzt gültig", `,"odata_version":"2.0","query_plus":"plus","query_plus":"literal"`, nil, "literal"},
		{"doppelt, zuletzt fremd", `,"odata_version":"2.0","query_plus":"literal","query_plus":"plus"`,
			[]string{zeile("SERVICES_FILE[0].query_plus", grundPlusAufzaehlung)}, ""},
		{"doppelt an 4.0, zuletzt gültig", `,"odata_version":"4.0","query_plus":"plus","query_plus":"space"`,
			[]string{zeile("SERVICES_FILE[0].query_plus", grundPlusNurV2)}, ""},
		// Eine Version falschen Typs ist ein Verstoß der Version (Nr. 9, 17 a) und gilt weder als 2.0 noch als 4.0: ein gültiger Wert
		// meldet nichts (Nr. 18 b).
		{"Version falschen Typs", `,"odata_version":2,"query_plus":"space"`,
			[]string{zeile("SERVICES_FILE[0].odata_version", grundNurZeichenkette)}, ""},
	}
	zaehle(t, "null, doppelt und Version falschen Typs", len(faelle), 7)
	for _, f := range faelle {
		k, zeilen := lade(t, plusDateiUmgebung(t, f.felder)...)
		if !slices.Equal(zeilen, f.zeilen) {
			t.Errorf("%s: Zeilen %q, erwartet %q", f.name, zeilen, f.zeilen)
		}
		if f.zeilen == nil && (len(k.Dienste) != 1 || k.Dienste[0].QueryPlus != f.plus) {
			t.Errorf("%s: Dienste %+v, erwartet QueryPlus %q", f.name, k.Dienste, f.plus)
		}
	}
}
