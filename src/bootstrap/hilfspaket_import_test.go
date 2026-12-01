package bootstrap_test

import (
	"errors"
	"go/parser"
	"go/scanner"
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

// Der Importpfad der Modulwurzel und die sechs Hilfspakete der Tests, als Verzeichnis unter src/ (SPEC-122 Nr. 11 d);
// das Paket admintest besteht nicht, der Vertrag nennt es.
const (
	importModul    = "github.com/pt9912/odata-recorder/"
	hilfsAufbau    = "bootstrap/bootstraptest"
	hilfsFixture   = "hexagon/ports/support/supporttest"
	hilfsTLS       = "hexagon/ports/support/tlstest"
	hilfsOutbound  = "hexagon/ports/outbound/outboundtest"
	hilfsRueckgabe = "hexagon/model/rueckgabetest"
	hilfsAdmin     = "adapters/driving/admin/admintest"
)

// verboteneImporte liest den Baum unter wurzel (dem Verzeichnis src). dateien führt jede Datei *.go, gleich welche
// Build-Bedingung sie trägt und in welchem Verzeichnis sie liegt, mit ihren Importen, die einer Produktdatei verboten
// sind, als Pfad ab der Modulwurzel. links nennt jeden symbolischen Link; die Suche folgt ihm nicht. Eine nicht lesbare
// oder nicht zu parsende Datei ist ein Fehler.
func verboteneImporte(wurzel fs.FS) (dateien map[string][]string, links []string, err error) {
	dateien = map[string][]string{}
	err = fs.WalkDir(wurzel, ".", func(pfad string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type()&fs.ModeSymlink != 0 {
			links = append(links, pfad)
			return nil
		}
		if d.IsDir() || !strings.HasSuffix(pfad, ".go") {
			return nil
		}
		quelle, err := fs.ReadFile(wurzel, pfad)
		if err != nil {
			return err
		}
		f, err := parser.ParseFile(token.NewFileSet(), pfad, quelle, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		dateien[pfad] = nil
		for _, imp := range f.Imports {
			p, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				return err
			}
			if ziel, verboten := verbotenesZiel(p); verboten {
				dateien[pfad] = append(dateien[pfad], ziel)
			}
		}
		return nil
	})
	return dateien, links, err
}

// verbotenesZiel: der Importpfad nennt ein Hilfspaket, tests oder ein Verzeichnis darunter; ziel ist dann der Pfad ab
// der Modulwurzel.
func verbotenesZiel(importpfad string) (ziel string, verboten bool) {
	ziel, imModul := strings.CutPrefix(importpfad, importModul)
	unterSrc, inSrc := strings.CutPrefix(ziel, "src/")
	return ziel, imModul && (imBaum(ziel, "tests") || inSrc && imHilfspaket(unterSrc))
}

// imBaum: der Pfad ist das Verzeichnis oder liegt darunter.
func imBaum(pfad, verzeichnis string) bool {
	return pfad == verzeichnis || strings.HasPrefix(pfad, verzeichnis+"/")
}

// imHilfspaket: der Pfad unter src/ ist ein Hilfspaket oder liegt darunter.
func imHilfspaket(pfad string) bool {
	return slices.ContainsFunc([]string{hilfsAufbau, hilfsFixture, hilfsTLS, hilfsOutbound, hilfsRueckgabe, hilfsAdmin}, func(paket string) bool {
		return imBaum(pfad, paket)
	})
}

// produktdatei: eine Datei ohne die Endung _test.go, die in keinem Hilfspaket liegt.
func produktdatei(pfad string) bool {
	return !strings.HasSuffix(pfad, "_test.go") && !imHilfspaket(pfad)
}

// produktFunde nennt je symbolischem Link eine Zeile "<Pfad> ist ein symbolischer Link" und je verbotenem Import einer
// Produktdatei eine Zeile "<Datei> importiert <Pfad>", sortiert.
func produktFunde(dateien map[string][]string, links []string) []string {
	var funde []string
	for _, link := range links {
		funde = append(funde, link+" ist ein symbolischer Link")
	}
	for _, datei := range slices.Sorted(maps.Keys(dateien)) {
		if !produktdatei(datei) {
			continue
		}
		for _, ziel := range dateien[datei] {
			funde = append(funde, datei+" importiert "+ziel)
		}
	}
	slices.Sort(funde)
	return funde
}

// TestKeinProduktcodeImportiertHilfspaket: keine Produktdatei unter src/ importiert ein Hilfspaket oder ein Paket in
// tests/, und unter src/ liegt kein symbolischer Link (SPEC-122 Nr. 11 d). Die Pflichtlisten halten fest, dass die
// Suche Produktdateien je Schicht liest und vorhandene Importe der fünf bestehenden Hilfspakete sieht.
func TestKeinProduktcodeImportiertHilfspaket(t *testing.T) {
	dateien, links, err := verboteneImporte(os.DirFS(".."))
	if err != nil {
		t.Fatal(err)
	}
	for _, fund := range produktFunde(dateien, links) {
		t.Errorf("unter src/: %s", fund)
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
		"bootstrap/bootstraptest/abnahme.go":          hilfsFixture,
		"bootstrap/bootstraptest_hilfen_test.go":      hilfsAufbau,
		"bootstrap/admintls_test.go":                  hilfsTLS,
		"adapters/driven/sqlite/repositories_test.go": hilfsOutbound,
		"hexagon/model/rueckgabe_test.go":             hilfsRueckgabe,
	} {
		if !slices.Contains(dateien[datei], "src/"+paket) {
			t.Errorf("Pflicht-Treffer fehlt: %s importiert %s, gesehen %v", datei, paket, dateien[datei])
		}
	}
}

// gesperrt ist ein Baum, in dem das Lesen eines Pfads (Datei oder Verzeichnis) scheitert.
type gesperrt struct {
	fstest.MapFS
	pfad string
}

func (g gesperrt) ReadFile(name string) ([]byte, error) {
	if name == g.pfad {
		return nil, fs.ErrPermission
	}
	return g.MapFS.ReadFile(name)
}

func (g gesperrt) ReadDir(name string) ([]fs.DirEntry, error) {
	if name == g.pfad {
		return nil, fs.ErrPermission
	}
	return g.MapFS.ReadDir(name)
}

// TestHilfspaketSucheFormen hält verboteneImporte und produktFunde gegen erzeugte Bäume: je Ziel (die sechs Hilfspakete,
// je eines darunter, drei Pfade in tests/), Importform und Ort einer Produktdatei ein Fund; je Name, Ort und Ziel eines
// symbolischen Links ein Fund; kein Fund für Importe in Testdateien und in den Hilfspaketen und keiner für einen
// Nachbarn der Pfade. Eine nicht lesbare oder nicht zu parsende Datei ist ein Fehler.
func TestHilfspaketSucheFormen(t *testing.T) {
	const modul = "github.com/pt9912/odata-recorder/"
	ziele := []string{
		"src/bootstrap/bootstraptest", "src/bootstrap/bootstraptest/tief",
		"src/hexagon/ports/support/supporttest", "src/hexagon/ports/support/supporttest/tief",
		"src/hexagon/ports/support/tlstest", "src/hexagon/ports/support/tlstest/tief",
		"src/hexagon/ports/outbound/outboundtest", "src/hexagon/ports/outbound/outboundtest/tief",
		"src/hexagon/model/rueckgabetest", "src/hexagon/model/rueckgabetest/tief",
		"src/adapters/driving/admin/admintest", "src/adapters/driving/admin/admintest/tief",
		"tests", "tests/e2e", "tests/e2e/fixture",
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
		"hexagon/ports/support/tlstestx/a%.go", "hexagon/ports/outbound/outboundtestx/a%.go",
		"hexagon/ports/outbound/a%.go", "bootstrap/a%test.go", "bootstrap/a%_test_x.go", "a%_TEST.go",
		"bootstrap/x_test/a%.go", "bootstrap/testdata/a%.go", "_verborgen/a%.go", "bootstrap/_a%.go",
		"bootstrap/.punkt/a%.go", "hexagon/model/rueckgabetestx/a%.go", "hexagon/model/a%.go",
	}
	ohneFund := []string{
		"bootstrap/a%_test.go", "a%_test.go", "bootstrap/testdata/a%_test.go", "_verborgen/a%_test.go",
		"bootstrap/bootstraptest/a%.go", "bootstrap/bootstraptest/tief/a%.go",
		"hexagon/ports/support/supporttest/a%.go", "hexagon/ports/support/supporttest/tief/a%.go",
		"hexagon/ports/support/tlstest/a%.go", "hexagon/ports/support/tlstest/tief/a%.go",
		"hexagon/ports/outbound/outboundtest/a%.go", "hexagon/ports/outbound/outboundtest/testdata/a%.go",
		"hexagon/model/rueckgabetest/a%.go", "hexagon/model/rueckgabetest/tief/a%.go",
	}
	nachbarn := []string{
		modul + "src/bootstrap", modul + "src/bootstrap/bootstraptestx", modul + "src/hexagon/ports/support",
		modul + "src/hexagon/ports/support/supporttestx", modul + "src/hexagon/ports/support/tlstestx",
		modul + "src/hexagon/ports/outbound", modul + "src/hexagon/ports/outbound/outboundtestx",
		modul + "src/hexagon/model", modul + "src/hexagon/model/rueckgabetestx",
		modul + "src/tests", modul + "src/tests/e2e", modul + "testsx", modul + "testsx/e2e", modul + "test",
		modul + "tools/tests", modul + "bootstrap/bootstraptest",
		"example.org/src/bootstrap/bootstraptest", "github.com/pt9912/odata-recorderx/tests", "tests/e2e", "testing",
	}
	baum, erwartet := fstest.MapFS{}, []string{}
	lege := func(ort, kopf, importe string) string {
		datei := strings.Replace(ort, "%", strconv.Itoa(len(baum)), 1)
		baum[datei] = &fstest.MapFile{Data: []byte(kopf + "package p\n\n" + importe + "\n")}
		return datei
	}
	for _, ziel := range ziele {
		for _, form := range formen {
			for i, ort := range orte {
				// Jeder zweite Ort trägt eine Build-Bedingung, die kein Bau setzt.
				kopf := []string{"", "//go:build nie\n\n"}[i%2]
				erwartet = append(erwartet, lege(ort, kopf, form(modul+ziel))+" importiert "+ziel)
			}
			for _, ort := range ohneFund {
				lege(ort, "", form(modul+ziel))
			}
		}
	}
	for _, form := range formen {
		for _, nachbar := range nachbarn {
			lege("bootstrap/a%.go", "", form(nachbar))
		}
	}
	lege("bootstrap/a%.go", "",
		"// "+modul+"src/"+hilfsAufbau+"\nconst x, y = \""+modul+"src/"+hilfsFixture+`", "`+modul+`tests/e2e"`)

	dateien, links, err := verboteneImporte(baum)
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(erwartet)
	funde := produktFunde(dateien, links)
	if n := len(ziele) * len(formen) * len(orte); n != 2880 || len(erwartet) != n || len(dateien) != len(baum) {
		t.Errorf("Menge: %d Fälle, %d erwartet, %d von %d Dateien gelesen", n, len(erwartet), len(dateien), len(baum))
	}
	for _, fund := range erwartet {
		if _, gefunden := slices.BinarySearch(funde, fund); !gefunden {
			t.Errorf("fehlt: %s", fund)
		}
	}
	for _, fund := range funde {
		if _, gefunden := slices.BinarySearch(erwartet, fund); !gefunden {
			t.Errorf("zu viel: %s", fund)
		}
	}

	// Je symbolischem Link ein eigener Baum: das Ziel ist eine Datei, ein Verzeichnis, nichts, ein Pfad außerhalb der
	// Wurzel oder ein absoluter Pfad.
	linkNamen := []string{"l.go", "l_test.go", "l", "l.txt"}
	linkOrte := []string{
		"", "bootstrap/", "adapters/driven/odata/a/b/c/", "bootstrap/bootstraptest/",
		"hexagon/ports/support/tlstest/tief/", "bootstrap/testdata/", "_verborgen/",
	}
	linkZiele := []string{"ziel/z.go", "ziel", "fehlt", "../tests/e2e", "/ziel"}
	linkZahl := 0
	for _, name := range linkNamen {
		for _, ort := range linkOrte {
			for _, ziel := range linkZiele {
				if !strings.HasPrefix(ziel, "/") {
					ziel = strings.Repeat("../", strings.Count(ort, "/")) + ziel
				}
				linkZahl++
				dateien, links, err := verboteneImporte(fstest.MapFS{
					ort + name:  &fstest.MapFile{Data: []byte(ziel), Mode: fs.ModeSymlink},
					"ziel/z.go": &fstest.MapFile{Data: []byte("package p\n")},
				})
				funde, soll := produktFunde(dateien, links), []string{ort + name + " ist ein symbolischer Link"}
				if err != nil || !slices.Equal(funde, soll) {
					t.Errorf("Link %s auf %s: Funde %q, Fehler %v", ort+name, ziel, funde, err)
				}
			}
		}
	}
	if linkZahl != 140 {
		t.Errorf("Menge: %d Links", linkZahl)
	}

	datei := func(quelle string) fstest.MapFS { return fstest.MapFS{"d/a.go": &fstest.MapFile{Data: []byte(quelle)}} }
	for name, quelle := range map[string]string{
		"ohne Paketklausel":               "import \"fmt\"\n",
		"Importblock offen":               "package p\n\nimport (\n\t\"fmt\"\n",
		"Rumpf offen":                     "package p\n\nfunc f() {\n",
		"Import hinter einer Deklaration": "package p\n\nconst x = 1\n\nimport \"fmt\"\n",
	} {
		var syntax scanner.ErrorList
		if _, _, err := verboteneImporte(datei(quelle)); !errors.As(err, &syntax) {
			t.Errorf("%s: kein Syntaxfehler, sondern %v", name, err)
		}
	}
	for _, pfad := range []string{"d/a.go", "d"} {
		baum := gesperrt{MapFS: datei("package p\n"), pfad: pfad}
		if _, _, err := verboteneImporte(baum); !errors.Is(err, fs.ErrPermission) {
			t.Errorf("%s nicht lesbar: kein Fehler des Lesens, sondern %v", pfad, err)
		}
	}
}
