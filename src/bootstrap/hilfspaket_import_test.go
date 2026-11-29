package bootstrap_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
)

// Die zwei Hilfspakete der Tests, als Verzeichnis unter src/, und der Importpfad von src/.
const (
	importSrc    = "github.com/pt9912/odata-recorder/src/"
	hilfsAufbau  = "bootstrap/bootstraptest"
	hilfsFixture = "hexagon/ports/support/supporttest"
)

// hilfsImporte liest jede Datei *.go unter wurzel (dem Verzeichnis src), gleich welche Build-Bedingung sie trägt, und
// liefert je Datei die importierten Hilfspakete samt Paketen darunter, als Pfad unter src/.
func hilfsImporte(wurzel fs.FS) (map[string][]string, error) {
	dateien := map[string][]string{}
	err := fs.WalkDir(wurzel, ".", func(pfad string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(pfad, ".go") {
			return err
		}
		quelle, err := fs.ReadFile(wurzel, pfad)
		if err != nil {
			return err
		}
		f, err := parser.ParseFile(token.NewFileSet(), pfad, quelle, parser.ImportsOnly)
		if err != nil {
			return err
		}
		dateien[pfad] = nil
		for _, imp := range f.Imports {
			p, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				return err
			}
			if unter, ok := strings.CutPrefix(p, importSrc); ok && imHilfspaket(unter) {
				dateien[pfad] = append(dateien[pfad], unter)
			}
		}
		return nil
	})
	return dateien, err
}

// imHilfspaket: der Pfad unter src/ ist ein Hilfspaket oder liegt darunter.
func imHilfspaket(pfad string) bool {
	for _, paket := range []string{hilfsAufbau, hilfsFixture} {
		if pfad == paket || strings.HasPrefix(pfad, paket+"/") {
			return true
		}
	}
	return false
}

// produktdatei: eine Datei ohne die Endung _test.go, die in keinem Hilfspaket liegt.
func produktdatei(pfad string) bool {
	return !strings.HasSuffix(pfad, "_test.go") && !imHilfspaket(pfad)
}

// produktFunde nennt je Produktdatei mit Import eines Hilfspakets eine Zeile "<Datei> importiert <Paket>", sortiert.
func produktFunde(dateien map[string][]string) []string {
	var funde []string
	for _, datei := range slices.Sorted(maps.Keys(dateien)) {
		if !produktdatei(datei) {
			continue
		}
		for _, paket := range dateien[datei] {
			funde = append(funde, datei+" importiert "+paket)
		}
	}
	return funde
}

// TestKeinProduktcodeImportiertHilfspaket: keine Datei *.go unter src/ außerhalb der Hilfspakete und ohne die Endung
// _test.go importiert bootstraptest oder supporttest (SPEC-122 Nr. 11 d). Die Pflichtlisten halten fest, dass die
// Suche Produktdateien je Schicht liest und vorhandene Importe beider Pakete sieht.
func TestKeinProduktcodeImportiertHilfspaket(t *testing.T) {
	dateien, err := hilfsImporte(os.DirFS(".."))
	if err != nil {
		t.Fatal(err)
	}
	for _, fund := range produktFunde(dateien) {
		t.Errorf("Produktcode: %s", fund)
	}
	for _, datei := range []string{
		"bootstrap/bootstrap.go", "bootstrap/main/main.go", "adapters/driven/sqlite/sqlite.go",
		"adapters/driving/cli/cli.go", "hexagon/model/fehler.go", "hexagon/ports/support/support.go",
		"hexagon/services/record/capture/pipeline.go",
	} {
		if _, gelesen := dateien[datei]; !gelesen || !produktdatei(datei) {
			t.Errorf("Pflicht-Produktdatei %s ist nicht in der Prüfmenge", datei)
		}
	}
	for datei, paket := range map[string]string{
		"bootstrap/bootstraptest/abnahme.go":     hilfsFixture,
		"bootstrap/bootstraptest_hilfen_test.go": hilfsAufbau,
	} {
		if !slices.Contains(dateien[datei], paket) {
			t.Errorf("Pflicht-Treffer fehlt: %s importiert %s, gesehen %v", datei, paket, dateien[datei])
		}
	}
}

// TestHilfspaketSucheFormen hält hilfsImporte und produktFunde gegen erzeugte Bäume: je Paket (beide und je eines
// darunter), Importform und Ort einer Produktdatei ein Fund; kein Fund in Testdateien und in den Hilfspaketen und
// keiner für einen Nachbarn der Pfade.
func TestHilfspaketSucheFormen(t *testing.T) {
	pakete := []string{
		"bootstrap/bootstraptest", "bootstrap/bootstraptest/tief",
		"hexagon/ports/support/supporttest", "hexagon/ports/support/supporttest/tief",
	}
	formen := []func(p string) string{
		func(p string) string { return `import "` + p + `"` },
		func(p string) string { return `import alias "` + p + `"` },
		func(p string) string { return `import _ "` + p + `"` },
		func(p string) string { return `import . "` + p + `"` },
		func(p string) string { return "import `" + p + "`" },
		func(p string) string { return "import (\n\t\"fmt\"\n\n\t_ \"" + p + "\"\n)" },
		func(p string) string { return `import ("fmt"; alias "` + p + `")` },
		func(p string) string { return "import \"fmt\"\nimport _ \"" + p + `"` },
	}
	orte := []string{
		"a%.go", "bootstrap/a%.go", "bootstrap/main/a%.go", "bootstrap/abnahme/a%.go",
		"adapters/driven/odata/a/b/c/a%.go", "bootstrap/bootstraptestx/a%.go",
		"hexagon/ports/support/supporttestx/a%.go", "hexagon/ports/support/a%.go",
		"x/bootstrap/bootstraptest/a%.go", "bootstrap/atest%.go", "bootstrap/a%_windows.go",
	}
	ohneFund := []string{
		"bootstrap/a%_test.go", "a%_test.go", "bootstrap/bootstraptest/a%.go", "bootstrap/bootstraptest/tief/a%.go",
		"hexagon/ports/support/supporttest/a%.go", "hexagon/ports/support/supporttest/tief/a%.go",
	}
	nachbarn := []string{
		importSrc + "bootstrap", importSrc + "bootstrap/bootstraptestx", importSrc + "hexagon/ports/support",
		importSrc + "hexagon/ports/support/supporttestx", importSrc + "hexagon/ports/support/tlstest",
		"example.org/src/bootstrap/bootstraptest", "testing",
	}
	baum, erwartet := fstest.MapFS{}, []string{}
	lege := func(ort, kopf, importe string) string {
		datei := strings.Replace(ort, "%", strconv.Itoa(len(baum)), 1)
		baum[datei] = &fstest.MapFile{Data: []byte(kopf + "package p\n\n" + importe + "\n")}
		return datei
	}
	for _, paket := range pakete {
		for _, form := range formen {
			for i, ort := range orte {
				// Jeder zweite Ort trägt eine Build-Bedingung, die kein Bau setzt.
				kopf := []string{"", "//go:build nie\n\n"}[i%2]
				erwartet = append(erwartet, lege(ort, kopf, form(importSrc+paket))+" importiert "+paket)
			}
			for _, ort := range ohneFund {
				lege(ort, "", form(importSrc+paket))
			}
		}
	}
	for _, form := range formen {
		for _, nachbar := range nachbarn {
			lege("bootstrap/a%.go", "", form(nachbar))
		}
	}
	lege("bootstrap/a%.go", "", "// "+importSrc+hilfsAufbau+"\nconst x = \""+importSrc+hilfsFixture+`"`)
	dateien, err := hilfsImporte(baum)
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(erwartet)
	funde := produktFunde(dateien)
	if n := len(pakete) * len(formen) * len(orte); n != 352 || len(erwartet) != n || len(dateien) != len(baum) {
		t.Fatalf("Menge: %d Fälle, %d erwartet, %d von %d Dateien gelesen", n, len(erwartet), len(dateien), len(baum))
	}
	for _, fund := range erwartet {
		if !slices.Contains(funde, fund) {
			t.Errorf("fehlt: %s", fund)
		}
	}
	for _, fund := range funde {
		if !slices.Contains(erwartet, fund) {
			t.Errorf("zu viel: %s", fund)
		}
	}
}
