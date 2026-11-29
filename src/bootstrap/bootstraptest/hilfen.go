// Package bootstraptest trägt die Hilfen, die mehrere Testpakete des Composition Root brauchen: den
// Aufbau über der echten SQLite-Datei und Blob-Ablage und die Ausgangsdaten der Abnahme. Kein
// Produktcode importiert es (SPEC-122 Nr. 11 d).
//
// Es importiert testing nicht und nimmt TB, in dem Skip fehlt: die Dateien der Abnahme prüft
// TestAbnahmeKeinSkip auf t.Skip und testing.Short, dieses Paket liest er nicht (SPEC-049 Nr. 9 a).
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
