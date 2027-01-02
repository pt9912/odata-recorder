# Verifikation von slice-v2-linklebenslauf am 02.01.2027

Codex als unabhängiger Verifier nach Modul 11, Basis `dcd6aba7`, Stand
`93e56edd` und Nachtrag `d17a0739`. Maßgeblich sind LH-FA-04, LH-FA-09,
LH-FA-10, LH-FA-11, LH-FA-16, LH-FA-17 g, LH-FA-18, LH-QA-02,
LH-QA-03 und LH-RB-01.

## Plan und Lieferung

PASS für die technischen Lieferpunkte einschließlich der Korrekturen
zu F-1 bis F-8 und des Nachtrags. Auf den Blockpfaden ergeben sich
2805 von 3200 Zeilen einschließlich der Tests.

Anlage, Reset und Restore schreiben die gerichteten Tripel unmittelbar
nach den Entities in derselben Transaktion, auch mit leerer Liste.
`TestLinkbestandDerTransaktion` unterscheidet die Quellen und prüft die
Wiederholung. `TestLinkfenster` deckt die neun inneren Fenster ab,
`TestLinkRollback` die Rücknahme bei Fehler, Abbruch oder Panik.
Nur Reset setzt die Cursor zurück. `TestLinkNeustart` zählt nach dem
Löschen die verbleibenden Zeilen in SQLite. Das entspricht SPEC-108
Nr. 9 und SPEC-129 Nr. 6 bis 19.

Der Snapshot liest an N3 beide Mengen gemeinsam. `TestLinkSicht`
prüft Änderungen nach dem Lesen. `TestManifestLinks` prüft die Bytes
und den Hash mit und ohne Links, auch für leere Ziele mit beiden Status.
`TestLinklebenslaufSQLite` unterscheidet die teilweise belegte Richtung
von der vollständig belegten leeren Gegenrichtung. Im Mutationsprotokoll
melden Anlage, Reset und Restore bei geleerter Linkliste jeweils drei
Entities und fehlende Links. Ein zweiter Datenbankgriff löst in den vier
Modi Fehler in `TestM3WahlJeModus` und `TestM4Lebenszyklus` aus.

Die Dienste verarbeiten einen versionsneutralen Linkzustand nach
[ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md).
Die Modellauflösung bleibt bei `slice-v2-linkresolver`. Die Sicht in §2 und
§4.5 der Architektur und das Handbuch zur Admin-Schnittstelle beschreiben
die gemeinsame Ablage, die Zustandsquellen und den Instanzwechsel.

## Befunde und Prüfbelege

Die Belege zum [Review](2027-01-02-slice-v2-linklebenslauf-review.md)
sind gegen die Testfälle und Verträge geprüft.

| Befund | Abgleich mit der Fixrunde |
|---|---|
| F-1 | Reset und Restore vergleichen die vollständige Instanznummer aus S10 nach erfolgreichem S11 vor S9. `TestWorkspaceInstanzwechsel` prüft vier Haltepunkte, `TestInstanzvergleich` auch gleiche Nummern bei geänderter Revision. |
| F-2 | N10 bindet Prüfung und Anlage an die Nummer aus N1. `TestSnapshotInstanzwechsel` prüft 144 Wechsel an acht Haltepunkten und sechs stabile Instanzen. `TestInstanzVertrag` und sein transaktionales Gegenstück prüfen den Fehlerrang vor Service und Kollision. |
| F-3 | `TestManifestLinksHash` weist gleich lange fremde Hashes an jeder der 64 Hexstellen und Änderungen am Präfix auf drei Wegen ab. Der gelockerte Vergleich öffnete die Transaktion. |
| F-4 | `TestManifestLinksStatus` führt 14976 Einzeländerungen an beiden Wörtern. Die Annahme eines Leerzeichens und gemischter Schreibweise führte zu Erfolg bei ungültigem Status. |
| F-5 | `TestManifestLinksForm` findet die Navigation im Zielfehler und das Ziel-Set im Quellfehler anhand der eingegebenen Werte. |
| F-6 | `TestManifestLinksDuplikate` prüft 80 Kombinationen aus Positionen, Löschmarken und Linkglied. Die Auswertung allein des Lebenszustands ließ doppelte Paare zu. |
| F-7 | `TestManifestLinksEintragsrang` kombiniert 17 Fehlerarten paarweise auf drei Wegen. Das Zurückstellen eines Tripeldoppels oder einer fehlenden Quelle meldete den späteren Index. |
| F-8 | `TestManifestLinkfolge` prüft in 2432 Fällen die Zuordnung der Ziele und die Kanonform mit eigenem Orakel. Die Übernahme fremder Ziellisten änderte die erwarteten Bytes. |

Die Prüfgrenzen zu Mehrfachänderungen, dem Statusalphabet und längeren
Ziellisten stehen in §3 des Plans. Für F-1 und F-2 zeigt das SQLite-Protokoll
bei ausgeschaltetem Vergleich je Operation und Baseline 20 von 20 rote Fälle.
Statt `ODR-E7001` entstand Revision 1 oder ein fremder Snapshot.

## Instanzbindung und Nachtrag

In meiner netzlosen Docker-Kopie unter Rechnersperre und systemd mit vier
CPUs und 4 GiB ersetzte ich die gemeinsame Obergrenze durch ein Feld je
`*sqlite.DB`. Auf `93e56edd` blieb die SQLite-Auswahl `-run Instanz`
grün. Die Gegenprobe legte über den ersten Griff an, löschte dort und
legte über den zweiten Griff neu an. Sie war am Original grün und zeigte
mit der Mutation die Annahme eines Snapshots für die alte Instanz. Je ein Lauf
ohne Detektor, Hostlast 23,96 und 25,49.

Der Nachtrag schließt die Lücke. `TestWorkspaceInstanzZweiHandles`
variiert die Wahl zwischen zwei Griffen für Anlage, Löschen und Wiederanlage mit und
ohne erneutes Öffnen in 16 Kombinationen. Das Protokoll zeigt eine
grüne Ausgangsprobe. Die Grenze je Griff lässt zehn Fälle scheitern,
darunter den Wechsel ohne Schließen. Nach Rollback wurde außerdem
die reservierte 2 erneut vergeben, die zweite Datei erhielt 1.
`TestWorkspaceInstanzNachRollbackAufAndererVerbindung` erkennt beides.
Eine beim Schließen gelöschte Grenze lässt alle acht Fälle mit erneutem
Öffnen scheitern. Die Folgen sind synchron und belegen den Fortbestand
der Grenze nach SPEC-108 Nr. 2 und 5. Die Tests erzwingen keine
Überlappung einzelner atomarer Zugriffe.

Der Verstoß von `gochecknoglobals` ist im Lint-Protokoll belegt.
Die Ausnahme nach [ADR-0003](../plan/adr/0003-lint-profil-golangci.md)
und SPEC-101 bindet genau diesen Linter, den Dateipfad, den Meldungstext
und die Deklaration `var instanzGrenze atomic.Int64`. Der Kommentar
begründet die gemeinsame Grenze. Für Replay schließen SPEC-135 Nr. 11
und 18 beide neuen Aufrufe aus. `TestNurDieAchtOperationen` erkennt
das Streichen jedes der beiden Einträge mit 150 statt 155 Prüfungen.

## Sensoren und Übergabe

Der Stempel von `make -k -j1 gates` und das grüne Protokoll gelten für
`93e56edd`. SHA-256 des Protokolls ist
`037804430832e94eb451c2e66273d32538932ae2c3b9fcf4efd2123453fe56dd`.
Der Race-Lauf zeigt Mock mit 578,508 s und Bootstrap mit 476,374 s.
Für `d17a0739` ist die gezielte Instanzprüfung belegt. Das Gesamtgate
für den integrierten Stand steht noch aus.
Der Planner übernimmt beide Paketzeiten ins Beobachtungsregister,
die Closure-Notiz mit Lerneintrag und die abschließenden Haken.
