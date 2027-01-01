# SPEC-104 — Migrations-Gate (`make migration-check`)

**Werkzeug:** `make migration-check`; Prüfung `tools/harness/migration-check.sh`.

**Festlegung** (`SPEC-004`, `SPEC-103`). Die Migrationen liegen in `src/adapters/driven/sqlite/migrations/`. `make migration-check` erzeugt mit dem gepinnten Generator beide vollständigen DDLs aus `tools/schema/schema-v1.yaml` und `tools/schema/schema.yaml` in einem temporären Verzeichnis und ruft `migration-check.sh <DDL v1> <DDL v2> <Migrationsverzeichnis>`. Ein Generatorfehler beendet das Ziel mit dessen Fehler. Das Ziel entfernt das temporäre Verzeichnis auf jedem Weg.

1. `0001_init.sql` gleicht dem DDL der Version 1 einschließlich Kopf byteweise.
2. Das DDL der Version 2 gleicht byteweise dieser Folge: Kopf von `0002_workspace_links.sql` (erste vier Zeilen einschließlich der Leerzeile), Tabellen von `0001_init.sql` (ab Zeile 5 bis unmittelbar vor dem abschließenden `CREATE INDEX`), Rest von `0002_workspace_links.sql` ab Zeile 5 einschließlich Leerzeile nach der neuen Tabelle, abschließender Index aus `0001_init.sql`. Die zweite Migration enthält damit genau den Kopf und den Zuwachs des generierten Schemas.
3. `make schema-check` führt die Kette auf einer Kopie einer mit Daten befüllten Datenbank der Version 1 aus und prüft Bestand, Schema gegen die frisch erzeugte Version 2, Fremdschlüssel und Integrität. Die Versionsführung durch den Adapter prüft `SPEC-103`.

**Randformen des Skripts:**

1. Genau drei Argumente, beide Vergleiche gleich und keine weitere SQL-Datei: Exit 0, nur `migration-check: ok`.
2. Bei Abweichung Exit 1, Meldung `migration-check: <Datei> weicht vom erzeugten DDL ab` und die ersten Zeilen von `diff`. Die Datei bezeichnet die jeweilige Migration.
3. Fehlt ein erzeugtes DDL oder eine der beiden Migrationen, Exit 2 mit Bezeichnung der fehlenden Datei.
4. Jede weitere Datei `*.sql` im Migrationsverzeichnis führt zu Exit 1 und `migration-check: <Datei> ist ungeprüft`. Bei gleichzeitiger Abweichung nach Nr. 2 erscheinen beide Befunde.
5. Weniger oder mehr als drei Argumente führen vor der Dateiprüfung zu Exit 2 mit Aufrufhilfe. Nr. 3 geht Nr. 2 und 4 vor. Nur Nr. 1 meldet Erfolg.
