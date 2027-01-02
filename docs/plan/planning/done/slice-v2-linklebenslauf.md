# Slice slice-v2-linklebenslauf: Verknüpfungen aus der Baseline im Workspace erhalten

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).


**Welle:** [welle-odata-v2-iam](../welle-odata-v2-iam.md), W6 und W9.

**Bezug:** `LH-FA-04`, `LH-FA-09`, `LH-FA-10`, `LH-FA-11`, `LH-FA-16`, `LH-FA-17` g, [ADR-0003](../../adr/0003-lint-profil-golangci.md), `LH-FA-18`, `LH-QA-02`, `LH-QA-03`, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** [SPEC-101](../../../../harness/vertraege/SPEC-101-lint-profil.md), `SPEC-103` Nr. 3, `SPEC-108` Nr. 1 bis 5, 9 und 13, `SPEC-109` Nr. 5 und 6, `SPEC-129` Nr. 4 bis 20, `SPEC-135` Nr. 8, 11 und 18, `SPEC-139` Nr. 11 c und f, `SPEC-260` Nr. 21 bis 26, `SPEC-264` Nr. 1 bis 5, `SPEC-127` Nr. 19 h und i.

**Verantwortlich:** pt9912 (Zweig slice-v2-linklebenslauf)

**Autor:** pt9912. **Datum:** 2027-01-01.

---

## 1. Ziel und Abgrenzung

Der Workspace macht den gerichteten Baseline-Nachweis über seinen gesamten Lebenslauf für die Auflösung von Navigationen ohne Referenzbedingung nutzbar. Anlage und Reset verwenden die eigene Baseline. Das Wiederherstellen übernimmt ausschließlich den Bestand des Workspace-Snapshots, auch wenn er keine Links enthält. Altbestand bleibt bis zu einer ausdrücklichen Zustandsänderung unbekannt.

Die Dienste verarbeiten den versionsneutralen Linkzustand gemäß [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) (a) bis (d). Ein einziges Modell trägt Status, Identität und Ziele. Die Dienste entscheiden anhand des Zustands, die Leser und Schreiber der Version `4.0` benötigen keine zusätzliche Angabe. Ein Snapshot ohne Linkbestand behält seine Bytes. Die Vertragsorte in §6 decken beide Leser, die drei Ersetzungsvorgänge und die Erzeugung ab.

**Übernimmt** von [slice-v2-datenbasis-ohne-bedingung](../done/slice-v2-datenbasis-ohne-bedingung.md) die Materialisierung beim Anlegen und Reset, Snapshot und Restore. Er nimmt den transaktionalen Port samt Löschpflege und SQLite-Schema v2 an. Vom [Baseline-Geber](../done/slice-v2-linknachweis-baseline.md) übernimmt er das optionale Manifestglied und seine Gültigkeitsgrenze. Die Wahl der Datenbasis im Modell übernimmt [slice-v2-linkresolver](../open/slice-v2-linkresolver.md) mit den bisherigen Resolver-Fällen.

**Schutz bei erneuter Vergabe derselben Kennung.** Alle SQLite-Verbindungen des Prozesses teilen die Obergrenze der Instanznummern, auch beim Schließen und erneuten Öffnen und bei getrennten Dateien. Der Speicher liest die Instanznummer mit dem Workspace und prüft sie vor der Veröffentlichung eines Snapshots. Die drei Operationen Reset, Restore und Snapshot-Erzeugung binden die Schreibwirkung an die zuerst gelesene Instanz. Auch nach Löschen und sofortiger Wiederanlage mit identischen sichtbaren Feldern dürfen alte Entities oder Verknüpfungen nie in die neue Instanz gelangen.

Replay darf keine der beiden neuen Operationen aufrufen. Sein Test zählt sie bei allen vier Strategien und im Fehlerfall mit.

**Ausdrücklich NICHT in diesem Slice**

- Migration und Einzeloperationen am Linkbestand liefert `slice-v2-datenbasis-ohne-bedingung` als direkt prüfbaren Port.
- [V2-Expand-Bausteine](../open/slice-v2-expand-bausteine.md) und [V2-Links](../open/slice-v2-links.md) binden die Datenbasis ein, weil sie die jeweiligen Protokollaufrufe besitzen.

## 2. Definition of Done

- [x] Anlegen und Reset materialisieren die Baseline atomar, auch ohne optionales Glied. Entfernen berücksichtigt den Linkbestand.
- [x] Snapshot und Restore erhalten gerichtete Paare und den Kenntnisstand unbekannt, teilweise oder vollständig.
- [x] Der Root bindet die gemeinsame Ablage. Ein SQLite-Rundlauf prüft Anlage, Snapshot, Reset, Restore und Löschung.

- [x] `make gates` grün.
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Doku-Update für die betroffenen Workspace- und Snapshot-Aufrufe falls öffentlicher Vertrag berührt.
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register (`../observations/`) fortgeschrieben — neues Verzeichnis `BEO-<KUERZEL>/<slug>/` oder eine weitere Datei in dessen `evidence/`; **kein Zaehler wird gesetzt**, er folgt aus den Dateien. Keine Beobachtung angefallen ist ebenfalls eine Antwort und wird in §7 notiert.
- [x] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [x] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen — im Repo **ohne** Wellen-Betrieb hier geprüft, im Repo **mit** Wellen von der nächsten Welle-Closure (auch für Slices ohne Wellen-Zugehörigkeit).

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/hexagon/services/workspace` | update | Manifestfelder nach `SPEC-129` Nr. 6 e und f und 20 f prüfen, bei Anlage, Reset und Restore S9a nach S9 ausführen, Löschkaskade nach `SPEC-108` Nr. 9 d belegen |
| `src/hexagon/services/snapshot` | update | Entities und Links bei N3 in gemeinsamer Sicht lesen, optionale Liste `links` nach `SPEC-129` Nr. 20 kanonisch schreiben |
| `src/bootstrap` einschließlich Konstruktoren der Testaufbauten | update | `Links` des Snapshot-Dienstes an `db.Links()` der gemeinsamen Ablage binden, Rundlauf über die Dienste nach `SPEC-139` Nr. 11 c und f |
| `src/hexagon/ports/outbound` und `src/adapters/driven/sqlite` | update | `GetMitInstanz` an S10, S11 und N1, `CreateWorkspaceFuerInstanz` an N10 und gemeinsame Vergabe der Nummern nach SPEC-108 Nr. 2, 3, 5 und 13 |
| `.golangci.yml` | update | Ausnahme nach [ADR-0003](../../adr/0003-lint-profil-golangci.md) und SPEC-101 für die exakte Deklaration von `instanzGrenze` in der SQLite-Ablage. `make lint` meldete an dieser Stelle `gochecknoglobals`. Pfad, Meldung und Quellzeile begrenzen die Regel. |
| Port-Fakes und Tests der Dienste und des Root | neu / update | `LH-FA-09`, `LH-FA-10`, `LH-FA-16`, `LH-FA-17` einschließlich Abbruch und Altbestand |

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| M1 | Baseline und Snapshot ohne Glied liefern eine leere Liste. Anwesend ist das Glied ein nichtleeres Array aus Objekten. | TestManifestLinksWerte, TestManifestLinksForm | leere oder null Liste annehmen | andere |
| M2 | Pflichttexte und Ziele je Feld und Position haben den vereinbarten Typ und Inhalt. | TestManifestLinksForm | leeren Schlüssel oder falsche Art zulassen | andere |
| M3 | Status vollständig und teilweise mit null, einem oder mehreren Zielen. Fehlendes Tripel bleibt unbekannt. | TestManifestLinksWerte, TestManifestLinksForm | Status ersetzen, leere Zielliste verwerfen | andere |
| M4 | Verschiedene Ziele und verschiedene Tripel in Manifestfolge, Vergleich jeder Komponente nach Bytes. | TestManifestLinksWerte, TestManifestLinksForm | Duplikat annehmen oder sortieren | andere |
| M5 | Quelle und jedes Ziel leben im benannten Set desselben Manifests. | TestManifestLinksForm | Quell- oder Zielprüfung auslassen | andere |
| M6 | Baseline mit Linknachweis prüft Metadatenbindung. Provenienz und fremde Glieder werden nicht übertragen. | TestManifestLinksHerkunft | Hashvergleich streichen, Zusatzfeld verlangen | andere |
| M7 | Erst Entities, dann Links. Fehler mit Ort ohne Nutzwerte vor der Transaktion. | TestManifestLinksRang | Reihenfolge oder Ort verändern | andere |
| W1 | Create, Reset und Restore ersetzen nach S9 genau einmal die gerichteten Tripel auch bei leerem Bestand. | TestLinkbestandDerTransaktion | S9a je Aufruf auslassen oder falsche ID übergeben | andere |
| W2 | Je S9a derselbe Kontext und Gegenstand Workspace, Fehler vor den Folgeaufrufen. | TestKontextUnveraendertAnJedemPort, TestKontextfehlerDesPorts, TestFehlerAbbildungJedeStelle | Kontext oder Gegenstand je Stelle ändern | andere |
| W3 | S9 bis S9a und S9a bis zum nächsten Schritt bleiben in derselben Transaktion. | TestLinkfenster | Transaktion am Fenster trennen | nebenläufig |
| W4 | Ein Fehler beim Ersetzen oder danach lässt den gesamten Vorzustand bestehen. | TestLinkRollback | Fehler verschlucken | andere |
| S1 | Der Snapshot-Dienst verlangt den Link-Port und liest unter N3 beide Mengen gemeinsam genau einmal. | TestKonfigSnapshot, TestLesenSnapshot, TestIsolationSnapshot, TestLinkSicht | Pflichtprüfung auslassen, zweimal lesen | andere |
| S2 | N3 behält Kontext, Gegenstand und Fehlerrang, Abbruch vor dem Blob. | TestPortFehlerSnapshot, TestStellenSnapshot, TestKontextSnapshot, TestRangCreate | Kontext ersetzen oder Fehler umdeuten | andere |
| S3 | Änderungen nach N3 gehen weder in Entities noch in Links dieses Snapshots ein. | TestFensterLesenAnlegen, TestLinkSicht | nach N3 erneut lesen | nebenläufig |
| S4 | Ohne Tripel unveränderte Bytes, sonst sechs Zustandsfelder mit Status und Zielarray. | TestManifestLinks | leere Liste schreiben oder Feld entfernen | andere |
| S5 | Tripel und Ziele ergeben unabhängig von der Eingabefolge kanonische Bytes und Hash ohne Eingabeänderung. | TestManifestLinkfolge | Sortierachse streichen oder Eingabe sortieren | andere |
| B1 | Der Root übergibt den Link-Port derselben Ablage an den Snapshot-Dienst. | TestM3KonfigDesMock, TestM3WahlJeModus, TestM4Lebenszyklus | andere Datenbank für Links verwenden | andere |
| B2 | SQLite-Rundlauf hält beide Richtungen getrennt. Reset nimmt die Baseline, Restore den Snapshot. Löschen räumt den Bestand auf. | TestLinklebenslaufSQLite | jeweils eine leere Linkmenge übergeben | andere |

**Schnitt und Größenmarke.** Der [Linkresolver](../open/slice-v2-linkresolver.md) übernimmt vor Code die eigenständig prüfbare Wahl der Datenbasis im Modell. Der Zuschnitt vor dem Review umfasst Dienste und Verdrahtung. Den zusätzlichen Zugriff auf die Ablage für die Instanzprüfung begründet die Fixrunde unten. Die Snapshot-Lesung und der Schreiber gehören zusammen, weil sonst Restore einen belegten Bestand verlieren würde. Eine frühere Materialisierung allein würde denselben Verlust bei der ersten Sicherung erzeugen. Die bestehenden Port-Tests decken den Linkbestand im Speicher. Die beiden Dienst-Fakes binden den Link-Port. Die Summe der Einfügungen und Löschungen aus `git diff --numstat dcd6aba7..<letzter Commit des Slice>` zählt alle Blockpfade einschließlich Tests.

~~~groessenmarke
basis: dcd6aba7bdcc3ffa8a8504025fa3080f9544fd43
pfad: .golangci.yml
pfad: src/hexagon/services/workspace
pfad: src/hexagon/services/snapshot
pfad: src/bootstrap/wurzel.go
pfad: src/bootstrap/m3_wurzel_test.go
pfad: src/bootstrap/m4_wurzel_test.go
pfad: src/bootstrap/bootstraptest/abnahme.go
pfad: src/bootstrap/abnahme/absturz_test.go
pfad: src/bootstrap/ablage/snapshot_sqlite_test.go
pfad: src/bootstrap/ablage/linklebenslauf_test.go
pfad: src/adapters/driven/sqlite/aufrufstellen_test.go
pfad: src/adapters/driven/sqlite/export_test.go
pfad: src/adapters/driven/sqlite/instanz_test.go
pfad: src/adapters/driven/sqlite/repositories_test.go
pfad: src/adapters/driven/sqlite/transaktion_haltepunkt_test.go
pfad: src/adapters/driven/sqlite/transaktion_reihenfolge_test.go
pfad: src/adapters/driven/sqlite/transaktion_steuerung_test.go
pfad: src/adapters/driven/sqlite/transaktion_unbrauchbar_test.go
pfad: src/adapters/driven/sqlite/workspace_snapshots.go
pfad: src/adapters/driven/sqlite/workspaces.go
pfad: src/hexagon/ports/outbound/baseline_repository.go
pfad: src/hexagon/ports/outbound/outboundtest/in_transaktion.go
pfad: src/hexagon/ports/outbound/outboundtest/instanz_vertrag.go
pfad: src/hexagon/ports/outbound/outboundtest/transaktion_operationen.go
pfad: src/hexagon/ports/outbound/workspace_repository.go
pfad: src/hexagon/services/baselineimport/fakes_test.go
pfad: src/hexagon/services/baselineimport/helfer_test.go
pfad: src/hexagon/services/mock/fakes_schreiben_test.go
pfad: src/hexagon/services/mock/fakes_test.go
pfad: src/hexagon/services/mock/konfig_test.go
pfad: src/hexagon/services/mock/lesen_fehler_test.go
pfad: src/hexagon/services/mock/schreiben_antwort_test.go
pfad: src/hexagon/services/replay/fakes_pruefen_test.go
pfad: src/hexagon/services/replay/fakes_test.go
pfad: src/hexagon/services/replay/konfig_test.go
pfad: src/hexagon/services/replay/nebenlaeufig_test.go
produktcode: 460
fakes: 2
schaetzung: 2310
marke: 3200
schnitt-grund: Resolver vorab getrennt. Anlage und Reset benötigen die Sicherung und Wiederherstellung derselben Daten gegen Verlust beim ersten Restore.
~~~

**Verdrahtung und Betrieb.** Die gemeinsame Ablage verbindet die Dienste in allen vier Betriebsmodi. `spec/architecture.md` §2 und §4.5 zeigen die gemeinsame Lesesicht und die Reihenfolge der Schreibzugriffe. Das Handbuch beschreibt im Admin-Abschnitt die Wirkung auf Altbestand und die Quelle von Reset und Restore.

**Prüfprotokoll der Implementer.** Die Eingriffe liefen getrennt in netzlosen Docker-Containern mit vier CPUs und 4 GiB unter der Rechnersperre. Jeder Eingriff hat einen eigenen Aufruf von `go test` ohne Detektor. Außer bei den genannten Wiederholungen war das Ergebnis jeweils 1 von 1 rot. Die Lastangaben sind die Ein-Minuten-Werte vor und nach der jeweiligen Reihe. Die Zahlen beschreiben diese Läufe.

| Zusage | Eingriff | Roter Test |
|---|---|---|
| M1 | Leeres Array annehmen oder fehlendes Glied als nil liefern (2) | TestManifestLinksForm, TestManifestLinksWerte |
| M2 | Formprüfung entfernen oder null als Zielliste zulassen (2) | TestManifestLinksForm |
| M3 | Status immer vollständig oder leere Zielmenge abweisen (2) | TestManifestLinksWerte |
| M4 | Doppelte Tripel zulassen, Folge umkehren, erstes Ziel ersetzen, Formprüfung ab zwei Zielen auslassen, Zielduplikat zulassen und je eine der drei Identitätsachsen auslassen (8) | TestManifestLinksForm, TestManifestLinksWerte |
| M5 | Quelle, Ziel oder Löschmarke übergehen (3) | TestManifestLinksForm |
| M6 | Hashbindung auslassen, Hash immer verlangen oder Provenienz ablehnen (3) | TestManifestLinksHerkunft |
| M7 | Falscher Index, Nutzwert im Fehler oder null vor dem Hash prüfen (3) | TestManifestLinksRang |
| W1 | Je Create, Reset und Restore fremde ID und Auslassen bei leerer Menge (6) | TestLinkbestandDerTransaktion |
| W2 | Je Stelle Kontext ersetzen, Snapshot als Gegenstand oder Kontextfehler als beschädigten Bestand melden (9) | TestKontextUnveraendertAnJedemPort, TestFehlerAbbildungJedeStelle, TestKontextfehlerDesPorts |
| W3 | Je innerem Fenster aus §6 zwei getrennte Transaktionen (9) | TestLinkfenster je 20 von 20 im selben Prozess mit `-count=20` |
| W4 | Fehler von S9a je Stelle als Erfolg behandeln (3) | TestLinkRollback |
| S1 | Pflichtprüfung auslassen, N3 doppelt oder fremde ID (3) | TestKonfigSnapshot, TestLesenSnapshot, TestIsolationSnapshot |
| S2 | Kontext ersetzen, Gegenstand Snapshot, Abbruch übergehen oder Blob nach Fehler (4) | TestStellenSnapshot, TestPortFehlerSnapshot, TestKontextSnapshot, TestRangCreate |
| S3 | Zweites Lesen nach Zustandswechsel (1) | TestLinkSicht 20 von 20 im selben Prozess mit `-count=20` |
| S4 | Leere Liste ausgeben, Einzellink auslassen, null schreiben, konstanter Status, Feldname oder eines von fünf weiteren Feldern verfälscht (10) | TestManifestLinks |
| S5 | Eine von drei Tripelachsen auslassen, Ziele unsortiert lassen, Tripel oder Ziele am Ort sortieren (6) | TestManifestLinkfolge |

Implementer Manifestleser, 23 von 23 Prozessen rot. Implementer Workspace, Last 27,67 und 23,70, 27 von 27 Prozessen rot. Implementer Snapshot, Last 28,74 und 27,67, 24 von 24 Prozessen rot. Die unveränderten Paketläufe und je 20 Wiederholungen von TestLinkfenster und TestLinkSicht waren grün.

**Root und Rundlauf.** Der Implementer der Verdrahtung prüfte B1 durch einen zweiten Datenbankgriff anstelle der gemeinsamen Ablage. TestM3WahlJeModus meldete die drei Modi und TestM4Lebenszyklus den Hybrid-Modus, jeweils wegen der fremden Ablage. Bei B2 ersetzte jeder der drei Eingriffe die übergebene Linkmenge in genau einem Schreibweg durch die leere Menge. TestLinklebenslaufSQLite wurde bei Anlage, Reset und Restore jeweils mit drei Entities und fehlenden Links rot. Vier von vier Prozessen rot, vorab beide Pakete mit diesen Tests grün. Die zusätzliche Probe ohne Pflichtport scheiterte beim Aufbau und zählt nicht. Es gibt keine Schätzung einer Rate unter anderen Lastbedingungen.

**Messung bei der Übergabe an den Reviewer auf `27bdd1cb`.** Die Blockpfade zählen 1368 Zeilen bei einer Marke von 3200. Die Implementer lasen die geänderten Workspace- und Snapshot-Dateien einschließlich der Escape-Fixtures auf Rohbytes zurück. Die Integration las zusätzlich die Bootstrap-Dateien, die Architektursicht, das Handbuch und diesen Plan gegen die vorgemerkten Bytes.

**Fixrunde nach dem Review.** Die Identität betrifft den gesamten Lebenslauf. Die direkte SQLite-Ablage stellt die Instanz bereit, der Dienst und der Port prüfen sie beim Schreiben. Das Verfahren braucht die gleiche Transaktion wie das Ersetzen beziehungsweise die Veröffentlichung. Ein separater Vorabvergleich ließe dasselbe Fenster offen. Die Schätzung und die Marke vor Code bleiben als Messbasis stehen. Gezählt werden zusätzlich alle betroffenen Port-, Adapter- und Testpfade. Die Fakes von Replay und Mock zählen auch die beiden neuen, dort unzulässigen Methoden. Der Import besitzt nur den Snapshot-Port der beiden und zählt dessen zusätzliche Methode. Die ursprüngliche Fängertabelle und ihre Messung stehen oben.

| Zusage der Fixrunde | Fänger | Eingriff |
|---|---|---|
| Instanz beim Anlegen, auch nach Löschung, Rollback und über mehrere Verbindungen | TestWorkspaceInstanzAltbestand, TestWorkspaceInstanzZweiHandles, TestWorkspaceInstanzNachRollbackAufAndererVerbindung, TestWorkspaceInstanzGrenze, TestWorkspaceInstanzRollback, TestWorkspaceInstanzSavepoint, TestWorkspaceInstanzSicherung | Vergabe, Sicherung oder Überlaufprüfung entfernen |
| Alte und neue Portmethoden, Kontext und Fehler, direkter und transaktionaler Zugriff | TestInstanzVertrag, TestInstanzVertragInTransaktion, TestTransaktionAbbruchHaltepunkt | falsche Nummer liefern oder Prüfung übergehen |
| Reset und Restore an S10 und S11 | TestWorkspaceInstanzwechsel, TestInstanzvergleich, TestWorkspaceWiederanlageSQLite | Vergleich auslassen, kürzen oder sichtbare Werte vergleichen |
| Snapshot an N1 und N10 | TestSnapshotInstanzwechsel, TestWorkspaceWiederanlageSQLite | Nummer austauschen oder Wechsel ignorieren |
| Leser M3/M6/M7 und doppelte Entities mit Tombstones | TestManifestLinksStatus, TestManifestLinksHash, TestManifestLinksRang, TestManifestLinksEintragsrang, TestManifestLinksForm, TestManifestLinksDuplikate | zusätzlichen Status, gleich langen fremden Hash oder spätere Fehler zulassen, Werte nennen oder tote Einträge übergehen |
| Ziele je Tripel | TestManifestLinkfolge | Zielliste zwischen Tripeln übernehmen |

**Gegenproben nach dem [Review](../../../reviews/2027-01-02-slice-v2-linklebenslauf-review.md).** Die Implementer maßen je Mutation in einem eigenen Prozess ohne Detektor. Die Haltepunkte liegen an übergebenen Ports oder Strömen. Eine Angabe 20 von 20 bezeichnet die beobachtete Wirkung bei `-count=20`. Alle übrigen Mutationen wurden je einmal ausgeführt und erkannt.

| Befund und Klasse | Mutation und Messung | Roter Test |
|---|---|---|
| F-1, je Reset und Restore mit oder ohne Glied, vier Haltepunkte und zwei Baselines, 32 Wechsel und zwei Rangfälle | Je Weg Vergleich auslassen, nur sichtbare Änderungen werten, falscher Gegenstand oder Vergleich vor Portfehler, je 20 von 20 | TestWorkspaceInstanzwechsel |
| F-1, je Operation alle 36 geordneten Paare aus Minimum, −1, 0, 1, 1 + 2³² und Maximum bei steigender Revision | Je Weg auf 32 Bit kürzen, null ausnehmen, nur positive Nummern prüfen, Revision vergleichen, je 20 von 20 | TestInstanzvergleich |
| F-1, vier Aufrufstellen von S10 und S11 | Je Stelle Kontext ersetzen, Gegenstand Snapshot, Kontextfehler umdeuten, zwölf Eingriffe | TestKontextUnveraendertAnJedemPort, TestFehlerAbbildungJedeStelle, TestKontextfehlerDesPorts |
| F-2, sechs Instanzen an acht Haltepunkten mit identischen Feldern, anderer Baseline oder anderem Dienst, 144 Wechsel und sechs stabile Instanzen | Alte Methode, erneute Lesung, Kürzung auf 32 Bit, Bit 32 umkehren, 0 auf 1 setzen, Wechsel als Erfolg oder erneute Veröffentlichung nach Wechsel, je 20 von 20 | TestSnapshotInstanzwechsel |
| F-2, N1 und N10, Fake mit 26 Operationen | Je Stelle Kontext und Gegenstand vertauschen, nach Fehler von N1 fortfahren, Abbruch an N10 verschlucken, sechs Eingriffe | TestStellenSnapshot, TestPortFehlerSnapshot, TestRangCreate, TestKontextSnapshot |
| F-3, drei Wege, jede der 64 Hexstellen gegen alle 21 anderen Hexzeichen und jeder der sieben Präfixplätze gegen einen Bindestrich, 4053 Fälle | Gleich langen fremden Wert zulassen oder erstes Präfixbyte ignorieren | TestManifestLinksHash |
| F-4, beide Statuswerte auf allen drei Wegen mit Einfügung, Ersetzung oder Löschung an jeder Position, 14976 Fälle | Nachgestelltes Leerzeichen bei `partial` oder `cOmplete` akzeptieren | TestManifestLinksStatus |
| F-5, alle drei Wege, fünf Textfelder, Zielwerte und Metadatenbindung in der Fehlerkette | Navigation im Zielfehler und Zielset im Quellfehler ausgeben | TestManifestLinksForm |
| F-6, zehn Positionspaare mal vier Kombinationen der Löschmarken mit und ohne Linkglied, 80 Fälle | Erste gelöschte Entity übergehen oder zwei gelöschte zulassen | TestManifestLinksDuplikate |
| F-7, 17 Fehlerarten an beiden Stellen über drei Positionspaare und drei Wege, 2601 Fälle | Doppeltes Tripel oder fehlende Quelle erst am Ende melden | TestManifestLinksEintragsrang |
| F-8, zwei Tripel mit je 16 Zielfolgen in beiden Reihenfolgen mit vier Statuspaaren und vier Tripel in 24 Permutationen mit 16 Statuskombinationen, 2432 Fälle | Erste oder benachbarte Mehrzielliste verwenden, letztes Array statt Einzelziel, Vertauschung nur bei Länge zwei und alle sechs Eingriffe von S5 | TestManifestLinkfolge |

Der Implementer Workspace beobachtete 28 von 28 roten Prozessen bei Last 21,54 und 34,25, davon 16 mit Wiederholung. Der Implementer Snapshot beobachtete 21 von 21 bei Last 52,52 und 52,17, davon fünf mit Wiederholung. Die beiden weiteren Eingriffe in die Wirkung bei N10 trafen bei Last 36,62 und 36,62 in beiden Prozessen je 20 von 20. Der Implementer Manifestleser beobachtete zehn von zehn roten Prozessen. Alle drei Pakete und die wiederholten Instanztests waren ohne Eingriff grün.

**Prüfgrenzen.** Die Statusprobe umfasst 156 von 1112064 Unicode-Skalarwerten, alle 128 ASCII-Zeichen, 19 weitere Leerzeichen und neun Randwerte. Die übrigen 1111908 Zeichen und Mehrfachänderungen am Wort bleiben wegen der Paketfrist ungeprüft. Sie könnten einen ungültigen Status durchlassen. Beim Hash sind Änderungen an mehr als einer Stelle und andere Präfixersetzungen jenseits der Prüfgrenze. Ein nur dort gelockerter Vergleich könnte fremde Metadaten binden. Bei F-8 genügen drei Schlüssel einschließlich eines Präfixpaares für alle 16 injektiven Folgen bis Länge drei und vier Tripel für die Positionswechsel. Wegen des kombinatorischen Aufwands bleiben Verwechslungen erst bei größeren Längen ungeprüft, die dort fremde Ziele erzeugen könnten.

**Wiederanlage in SQLite.** Der Implementer der Verdrahtung prüfte Reset und Restore unmittelbar vor Transaktionsbeginn, die Snapshot-Erzeugung nach der Blob-Veröffentlichung. Jede Operation lief mit einer Neuanlage unter derselben Kennung sowohl mit identischen sichtbaren Feldern als auch mit anderer Baseline. `TestWorkspaceWiederanlageSQLite` prüft Fehlercode, Revision, Entities, Verknüpfungen und die leere Snapshot-Liste. Alle sechs Fälle liefen im Original je 20 Mal grün. Entfernen des Vergleichs im jeweiligen Schreibweg machte in drei Prozessen ohne Detektor beide Fälle je 20 von 20 Mal rot. Die Last vor und nach der Reihe betrug 36,62 und 24,31.

**Instanzvertrag im Speicher.** Der Implementer der SQLite-Ablage prüfte die alten und gebundenen Methoden direkt und in der Transaktion. Die isolierte Obergrenze im Test erlaubt Grenzwerte ohne Auswirkung auf andere Tests. Die Reihe umfasst 16 verschiedene Eingriffe in 17 Prozessen ohne Detektor, jeweils einmal kausal rot. Der nicht kompilierende Vorversuch ohne Verwendung der Nummer zählt nicht. Gemeinsame Handles, Rücknahme und Fehler am Savepoint sind geordnete Folgen. Die Proben erzwingen keine bestimmte Verschachtelung konkurrierender atomarer Operationen.

| Zusage | Eingriff | Roter Test |
|---|---|---|
| Vergabe bei leerem oder gefülltem Bestand, Obergrenze einschließlich Maximalwert | Datenbankmaximum weglassen, Überlaufgrenze um eins vorziehen | TestWorkspaceInstanzGrenze |
| Reservierung bei Abbruch der gesamten Transaktion oder eines Schreibschritts erhalten | Prozessgrenze ignorieren oder neue Grenze im Schreibschritt erzeugen | TestWorkspaceInstanzRollback, TestWorkspaceInstanzSavepoint |
| Löschen berücksichtigt auch eine zurückgenommene Altzeile und eine höhere Grenze | Null sichern (zweimal), größere Grenze überschreiben | TestWorkspaceInstanzSicherung |
| Zwei Öffnungen derselben Datei teilen die Grenze | Grenze je Anlage neu erzeugen | TestWorkspaceInstanzZweiHandles |
| Leseergebnis, Abgleich über alle 64 Bit, Rang bei fremder Instanz und Dienst, Erfolg für passende Instanz | Null liefern, Vergleich entfernen, auf 32 Bit kürzen, fremden Dienst zulassen, gebundene Aufrufe stets ablehnen | TestInstanzVertrag |
| Auch null ist eine konkrete Instanz | Null als Platzhalter behandeln | TestInstanzVertragInTransaktion |
| Bestehende Werte einschließlich null und negativer Nummern, alter Port ohne Bindung | Nur positive Nummern prüfen, alten Port an null binden | TestWorkspaceInstanzAltbestand |
| Kontext der zusätzlichen Abfrage beim Anlegen | Abbruch beim Lesen des Maximums abkoppeln | TestTransaktionAbbruchHaltepunkt, Position Workspaces.Create |

**Replay.** Im Pakettest auf `c374f368` zählte TestNurDieAchtOperationen die beiden neuen verbotenen Aufrufe, der Sollwert enthielt sie noch nicht. Bei vier Strategien und einem Fehlerlauf prüft der Test je 30 verbotene Portoperationen und CountError, zusammen 155 Prüfungen. Der Implementer der Verdrahtung entfernte aus der Operationsliste einzeln GetMitInstanz und CreateWorkspaceFuerInstanz. Beide Eingriffe machten TestNurDieAchtOperationen mit 29 Operationen und 150 Prüfungen rot, je ein Prozess ohne Detektor, ein Treffer von einem Versuch. Vorher war das vollständige Replay-Paket grün.

**Verifikation der gemeinsamen Grenze.** Der Verifier konnte die Obergrenze pro geöffnetem Griff führen, ohne dass die ursprüngliche Zwei-Griff-Probe anschlug. TestWorkspaceInstanzZweiHandles führt Anlage, Löschen und Wiederanlage jeweils über beide Griffe aus, mit und ohne zwischenzeitliches Schließen beider Griffe, 16 Kombinationen. Die Gegenstelle liest jeweils die Instanz und prüft beim Snapshot die alte und neue Nummer. TestWorkspaceInstanzNachRollbackAufAndererVerbindung prüft außerdem eine zurückgenommene Reservierung vor der Anlage am zweiten Griff und die anschließende Vergabe in einer anderen Datei. Der Implementer der Verdrahtung prüfte die Instanztests grün und sah je Eingriff einmal in einem Prozess ohne Detektor Rot. Eine Grenze pro Griff traf zehn der 16 Kombinationen und den Test nach Rollback, ein Zurücksetzen beim Schließen alle acht Fälle mit erneutem Öffnen. Die Ein-Minuten-Last vor, zwischen und nach den beiden Eingriffen betrug 26,49, 35,14 und 34,06.

**Messung nach der Fixrunde und der ergänzten Griffprüfung.** Die Blockpfade zählen 2805 von 3200 Zeilen einschließlich der Port- und Adaptertests und der einzelnen Profilausnahme. Der Implementer der Verdrahtung verglich alle geänderten Dateien einschließlich Plan, Handbuch, Sicht und Profil mit den vorgemerkten Bytes. Die Implementer lasen die Escape-Fixtures der Dienste auf Rohbytes zurück.

## 4. Trigger

**Start** (`next` → `in-progress`): Wellentrigger erfüllt, `slice-v2-datenbasis-ohne-bedingung` in `done/`, Verträge aus dem Kopf auf `main`, Raster und Marke nach `SPEC-128` Nr. 1 vor Code festgelegt.

- `in-progress` → `next`, wenn die Lieferpunkte einen weiteren unabhängigen Schnitt verlangen.
- `in-progress` → `open`, wenn eine Randform ohne Vertragsort bleibt.

## 5. Closure-Trigger

DoD erfüllt, Änderung auf `main` integriert und Lerneintrag in §7 dokumentiert.

## 6. Risiken und offene Punkte

- **Gültigkeitsgrenze und Altbestand.** `SPEC-103` Nr. 3, `SPEC-127` Nr. 19 h und i sowie `SPEC-129` Nr. 6 e und f, 17 und 20 f regeln die Bindung an den Hash, fehlende Einträge, leere Ziele, Endpunkte und die Übernahme beim Restore. **Ausgang:** entfallen. Die Leser prüfen alte und neue Manifeste auf allen drei Wegen nach M1 bis M7.
- **Sicht und Abbruch.** `SPEC-129` Nr. 7, 10 bis 12, 14 bis 16 und 19 und `SPEC-260` Nr. 21 bis 26 regeln die Fenster um S9a und N3 samt Fehlerabbildung, Kontext, Cursor und Wiederholung. **Ausgang:** entfallen. Die Fenster- und Rücknahmeprüfungen W3, W4 und S3 decken die gemeinsame Sicht und den Abbruch ab.

| Operation | Fehlend | Leer | Unbekannt oder fremd | Abbruch | Wiederholung |
|---|---|---|---|---|---|
| Baseline lesen | §6 e unbekannt | §6 f Array unzulässig, Ziele erlaubt | §6 e/f Hash, Status, Endpunkte, Zusatzglieder | §2, 5 und 12 | §4, 5 und 14 |
| Anlegen | §4 b/c ID | §4 b/c und 7 auch ohne Tripel | §5 a und 7 Baseline und Kollision | §2, 7 und 12 | §7 und 14 |
| Reset | §10 Workspace und Baseline | §10 d gesamte Menge ersetzen | §10 a–d, §12 | §10 d, 11 und 12 | §10 und 14 Revision |
| Entfernen | §9 b | §9 b | §9 b sowie SPEC-108 Nr. 9 d Kaskade | §2 und 12 | §9 und 14 |
| Snapshot erzeugen | S21 Konfig und Name | S21, S22 e und §20 ohne Tripel | S22, S24 und S26 Workspace und Portfehler | S21, S22, S25 | S25 und §20 Kanonform |
| Workspace-Manifest lesen | §20 f unbekannt | §20 f und §6 f | §20 b–f, fremde ID und tote Endpunkte | §16 e–g, §12 | §16 und 17 |
| Restore | §16 Workspace und Snapshot | §16 h und 17 leer ersetzen | §16 b–g, §20 | §16 h und 19 | §17 und 19 |

§ bezeichnet die Nummer in `SPEC-129`, S mit Zahl in diesem Raster die Nummer in `SPEC-260`. Die Tests M1 bis M7 führen die zwei Manifestarten getrennt. Das Soll je Paar von Verstößen und je Aufrufstelle folgt dem Rang im Vertrag.

| Verstöße oder Modus | Vorrang | Fänger |
|---|---|---|
| Fehlerhafte Entity und Fehler im Linkglied beider Arten | Entity (§6 und §20) | TestManifestLinksRang |
| Fehlerhafte Entity und falscher Baseline-Hash | Entity (§6 e) | TestManifestLinksRang |
| Falscher Baseline-Hash und falsche Liste | Hash (§6 e) | TestManifestLinksRang |
| Zwei fehlerhafte Einträge oder zwei Verstöße in einem Eintrag | erster Index, im Eintrag gleicher Ort (§6 f, §20 f) | TestManifestLinksRang, TestManifestLinksEintragsrang |
| Kontext und Portfehler je S9a und N3 | §12, S21, S24 und S26 | TestKontextfehlerDesPorts, TestKontextSnapshot, TestRangCreate |
| record, replay, mock, hybrid | gleiche Ablage nach SPEC-139 Nr. 11 c | TestM3WahlJeModus, TestM4Lebenszyklus |

| Operation | Fenster in der Transaktion | Fänger |
|---|---|---|
| Anlage | Create bis S9 | TestLinkfenster |
| Anlage | S9 bis S9a | TestLinkfenster |
| Reset | GetMitInstanz bis S9 | TestLinkfenster |
| Reset | S9 bis S9a | TestLinkfenster |
| Reset | S9a bis ResetAll | TestLinkfenster |
| Reset | ResetAll bis Advance | TestLinkfenster |
| Restore | GetMitInstanz bis S9 | TestLinkfenster |
| Restore | S9 bis S9a | TestLinkfenster |
| Restore | S9a bis Advance | TestLinkfenster |

Der FIFO-Fake hält den Schreiber am übergebenen Port. Der Test beobachtet den Zugriff des zweiten Schreibers und die zusammen sichtbaren Werte. Der Snapshot hat keine Schreibtransaktion über die Blob-Veröffentlichung. Die Sicht nach N3 prüft der Fake über die Änderung am Rückweg des Lesens (`SPEC-260` Nr. 25 a). Der integrierte SQLite-Lauf prüft die Kopplung der beiden Dienste mit dem Port.

**Unerlaubte Aufrufe bei Replay.** Die neuen Methoden bleiben nach `SPEC-135` Nr. 11 und 18 unzulässig. Ausgang eingetreten und behoben, die Zählung in §3 umfasst beide Methoden.

**Fehlerraster.** Von 38 Paaren nach `SPEC-129` Nr. 15 liefern 33 einen Fehler. `TestStellenMenge` zählt 31 nach Abzug von S17 und S18. `TestKontextUnveraendertAnJedemPort` prüft 28 Paare mit Kontext, S20 prüft `TestRestoreKontext`. Beide Mengen schließen die drei Aufrufe von S9a ein. Die Reihenfolge von Entity- und Linkprüfung, die Hashbindung der Baseline bei vorhandenem Glied und den ersten fehlerhaften Eintrag prüft M7. Je Eintrag gilt derselbe Ort für alle Verstöße. Für N3 prüft `TestStellenSnapshot` den Kontext. Der Fake erfasst alle vier Operationen des Link-Ports, auch die unzulässigen.

**Wiederanlage derselben Kennung.** **Ausgang:** eingetreten und behoben. Die prozessweite Obergrenze bleibt auch bei Rücknahme und Verbindungswechsel erhalten. Ihre Deklaration trägt die begründete Profilausnahme nach [ADR-0003](../../adr/0003-lint-profil-golangci.md). Die Instanznummer ist intern und bleibt bei Revisionen stabil. Die Prüfungen schließen auch identische Zeitstempel und unterschiedliche Verbindungen ein. Die vom Verifier gefundene Lücke bei wechselnden Griffen ist mit dem vollständigen Rollenwechsel und dem Öffnen nach dem Schließen behoben (§3).

| Operation | Fehlend | Leer | Unbekannt oder fremd | Abbruch | Wiederholung |
|---|---|---|---|---|---|
| Instanz vergeben und sichern | SPEC-108 Nr. 2 und 5 | leere Tabelle Nr. 2 | Altbestand und Zahlengrenze Nr. 2 und 5 | Nr. 1 und 2 | Nr. 2 und 5 auch nach Rücknahme |
| Instanz lesen | SPEC-108 Nr. 3 | Nr. 3 | alle int64 nach Nr. 3 | Nr. 1 und 3 | Nr. 2 und 3 |
| S10 bis S11 bei Reset | SPEC-129 Nr. 10 | Nr. 10 b | Nr. 11 d | Nr. 12 | Nr. 14 |
| S10 bis S11 bei Restore | SPEC-129 Nr. 16 | Nr. 16 | Nr. 19 f | Nr. 18 | Nr. 17 |
| N1 bis N10 bei Snapshot | SPEC-260 Nr. 22 | Nr. 21 und 22 | Nr. 25 c, SPEC-108 Nr. 13 | SPEC-260 Nr. 24 | Nr. 25 |

S11-Fehler gehen dem Vergleich vor, der Vergleich dem Schreiben (TestWorkspaceInstanzwechsel). N10 prüft nach Eingabe und Kontext den Wechsel vor Service und Kollision (TestInstanzVertrag). Die Wirkung einer zwischenzeitlichen Wiederanlage prüft TestSnapshotInstanzwechsel vor und nach dem gemeinsamen Lesen.

**Lücken der Manifestprüfungen.** **Ausgang:** eingetreten und behoben. Die Nachweise zu F-3 bis F-8 stehen mit den verbleibenden Prüfgrenzen in §3.

## 7. Closure-Notiz

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Das Beobachtungs-Register (vorhandene `BEO-<KUERZEL>/<slug>` **zitieren** statt neu
formulieren — sonst zählt das Register zwei Namen getrennt) ·
`grundlagen-traceability.md` §Herkunfts-Anker für Steering-Loop-Regeln (das
Feld `liegt in` steht **nur**, wenn mit diesem Slice wirklich etwas verkörpert
wurde; Feld und Zielort auf **einer** Zeile, Sektionsangabe innerhalb der
Backticks). Ging der Gegenstand an einen anderen Slice oder entfiel er, trägt
diese Sektion die Zeile `Gegenstand:` mit Kennung oder Grund und jedes Risiko
aus §6 seinen Ausgang; die Liefer-Punkte der DoD bleiben leer
(`modul-05-planning-harness.md` §Ein Slice, dessen Gegenstand ein anderer
übernimmt).

- **Was hat funktioniert:** Anlage und Reset materialisieren die gerichteten Verknüpfungen der Baseline. Snapshot und Restore erhalten den Kenntnisstand und die Zielmengen. Der SQLite-Rundlauf prüft auch die Löschung. `make -k -j1 gates` endete auf `93e56edd` und nach Ergänzung der Verbindungsprüfung auf `d17a0739` mit Exit 0. Die Größenprüfung maß 2805 von 3200 Zeilen. Alle elf Integrationsstufen waren grün.
- **Was ging anders als geplant:** Der [Review](../../../reviews/2027-01-02-slice-v2-linklebenslauf-review.md) zeigte zwei Wege zur Übertragung eines alten Zustands nach Wiederanlage und sechs Lücken in den Tests. Die Instanzbindung erforderte Änderungen an Ports, Ablage und Diensten. Die [Verifikation](../../../reviews/2027-01-02-slice-v2-linklebenslauf-verifikation.md) bestätigt die technische DoD und die Korrekturen. Die zusätzliche Verbindungsprüfung erkennt getrennte Obergrenzen und den Verlust der Grenze beim Schließen.
- **Steering-Loop-Eintrag:** Wenn ein Dienst vor einer Transaktion liest, den Workspace am übergebenen Port löschen und vor dem Schreiben neu anlegen. Gleiche sichtbare Felder decken einen unzureichenden Vergleich auf. Eine andere Baseline macht übernommene Daten sichtbar.
- **Beobachtungs-Register (`../observations/`):** [BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze](../observations/BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze/state.md), Beleg `evidence/slice-v2-linklebenslauf.md` im Integrationsschritt. Mock und Bootstrap überschritten die Beobachtungsmarke von 450 s. Die drei Paarungen prüft die Welle bei ihrem Abschluss.
- **Folge-Slices:** [slice-v2-linkresolver](../open/slice-v2-linkresolver.md) übernimmt die Wahl der Datenbasis je Navigation.
- **Risiken aus §6:** Altbestand und Abbruch entfallen. Die Wiederanlage, die Manifestprüfungen und die Zählung der unerlaubten Replay-Aufrufe sind eingetreten und behoben.

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** Default `*` aus `harness/conventions.md`, alle berührten Sub-Areas GF.

**Vorgelagert — offene Beobachtungen sichten:** Am 2027-01-02 gesichtet. Portbindung (2 Belege) über B1/B2 und W2/S2 prüfen, Paketlaufzeit unter Race (15 Belege) im Integrationslauf lesen. Der Resolver folgt getrennt. Die Modelltests des Gebers liefen im Integrationsgate auf `fd0e11d6` grün. Keine weitere aktive Linie berührt die sieben Bootstrap-Pfade oder die beiden Dienste.
