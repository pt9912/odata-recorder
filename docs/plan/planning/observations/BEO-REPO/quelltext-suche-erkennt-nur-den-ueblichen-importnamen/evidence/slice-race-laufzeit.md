**Vorgang:** slice-race-laufzeit
**Fund:** `abSucheSkip` erkennt `testing.Short` allein am Namen `testing`; mit `import tt "testing"` und `tt.Short()` bleibt `TestAbnahmeKeinSkip` grün, am Stand vor dem Slice ebenso. Beleg: Plan §3 *Gesehen, Hilfspaket* und §6; Report `2026-11-29-slice-race-laufzeit-review` (F-3).
