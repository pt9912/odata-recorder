# Die Kommentarzeilen zu `exclude` und `scan.ignore` tragen keinen Herkunfts-Anker

**Sub-Area:** `*` (gesamtes Repo, Kürzel `REPO`)

Die Kommentarzeilen zu `exclude` in `.a-check.yml` und zu `scan.ignore` in `.d-check.yml` tragen den Anker `seit slice-gates-ohne-worktrees` nicht; beide Dateien sind Eingabe der Prüfsumme der Gegenproben. Der Registerstand *verkörpert* von `BEO-REPO/worktrees-im-arbeitsverzeichnis-vom-gate-mitgescannt` hat im Ziel deshalb keinen Anker. Früher Nr. 4 der Liste offener Entscheidungen.
