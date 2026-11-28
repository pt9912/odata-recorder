# Der Trockenlauf `make -n gates` endet vor dem letzten Rezept

**Sub-Area:** `*` (gesamtes Repo, Kürzel `REPO`)

Verträge und Prüfungen stützen die Frage, ob ein Ziel an `GATE_CHECKS` hängt, auf die Rezepte, die `make -n gates` nennt. Der Aufruf endet mit Exit 2 beim Rezept von `schema-check`, dessen Zeilen mit `make` auch im Trockenlauf laufen, und nennt die Rezepte danach nicht; wer die Ausgabe ohne `-k` liest, hält eine unvollständige Liste für die ganze.
