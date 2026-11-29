// Package bootstraptest trägt die Hilfen, die mehrere Testpakete des Composition Root brauchen: den
// Aufbau über der echten SQLite-Datei und Blob-Ablage und die Ausgangsdaten der Abnahme. Kein
// Produktcode importiert es (SPEC-122 Nr. 11 d); TestKeinProduktcodeImportiertHilfspaket in
// src/bootstrap liest dafür jede Datei unter src/.
//
// TestAbnahmeKeinSkip durchsucht jede Datei *.go dieses Verzeichnisses nach den Selektoren Skip, SkipNow,
// Skipf und testing.Short, wie die Dateien der Abnahme (SPEC-049 Nr. 9 a, SPEC-122 Nr. 11 e).
package bootstraptest

// TB ist, was die Hilfen von einem Test brauchen. Skip gehört nicht dazu.
type TB interface {
	Helper()
	Fatal(args ...any)
	Fatalf(format string, args ...any)
	Cleanup(f func())
	TempDir() string
}

// Must bricht den Test bei einem Fehler ab.
func Must(t TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
