# Der Satz zur Reichweite in `SPEC-121` Nr. 5 nennt neben `mock` nicht `hybrid`

**Sub-Area:** `*` (gesamtes Repo, Kürzel `REPO`)

Am Binary gemessen: ein `POST` unter `HTTP/1.0`, den der Mock in `hybrid` selbst beantwortet, steht unter `DATA_DIR` (`2026-12-01-slice-redaction-http10-verifikation`, V-4), am Stand davor ebenso. Handbuch und die Entscheidung des Owners zu `mock` und `hybrid` sagen es schon, die Spezifikation nennt in `SPEC-121` Nr. 5, *Protokollversion unter 1.1*, allein `mock` (was ein Client dort schreibt, wird nicht redigiert, auch unter `HTTP/1.0`; `LH-FA-14`, `LH-QA-04`). Früher Nr. 56 der Liste offener Entscheidungen.
