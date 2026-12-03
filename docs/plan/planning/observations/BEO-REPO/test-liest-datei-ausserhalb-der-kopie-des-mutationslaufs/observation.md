# Ein Test liest eine Datei außerhalb von `src` und `tests`, und der Mutationslauf kopiert sie nicht

**Sub-Area:** `*` (gesamtes Repo, Kürzel `REPO`)

`SPEC-210` Nr. 4 a kopiert je Modul nur `go.mod`, `go.sum`, `src` und `tests`. Liest ein Test des Moduls eine weitere Datei (hier das Benutzerhandbuch), meldet die Nullprobe jeder Liste mit diesem Paket `Ausgangsstand rot`, und die Rollen fahren Mutationen dort von Hand.
