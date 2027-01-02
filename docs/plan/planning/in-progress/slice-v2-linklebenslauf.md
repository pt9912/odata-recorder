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

**Bezug:** `LH-FA-09`, `LH-FA-10`, `LH-FA-11`, `LH-FA-16`, `LH-FA-17` g, `LH-FA-18`, `LH-QA-02`, `LH-QA-03`, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-103` Nr. 3, `SPEC-108` Nr. 1 bis 5, 9 und 13, `SPEC-109` Nr. 5 und 6, `SPEC-129` Nr. 4 bis 20, `SPEC-139` Nr. 11 c und f, `SPEC-260` Nr. 21 bis 26, `SPEC-264` Nr. 1 bis 5, `SPEC-127` Nr. 19 h und i.

**Verantwortlich:** pt9912 (Zweig slice-v2-linklebenslauf)

**Autor:** pt9912. **Datum:** 2027-01-01.

---

## 1. Ziel und Abgrenzung

Der Workspace macht den gerichteten Baseline-Nachweis über seinen gesamten Lebenslauf für die Auflösung von Navigationen ohne Referenzbedingung nutzbar. Anlage und Reset verwenden die eigene Baseline. Das Wiederherstellen übernimmt ausschließlich den Bestand des Workspace-Snapshots, auch wenn er keine Links enthält. Altbestand bleibt bis zu einer ausdrücklichen Zustandsänderung unbekannt.

Die Dienste verarbeiten den versionsneutralen Linkzustand gemäß [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) (a) bis (d). Ein einziges Modell trägt Status, Identität und Ziele. Die Dienste entscheiden anhand des Zustands, die Leser und Schreiber der Version `4.0` benötigen keine zusätzliche Angabe. Ein Snapshot ohne Linkbestand behält seine Bytes. Die Vertragsorte in §6 decken beide Leser, die drei Ersetzungsvorgänge und die Erzeugung ab.

**Übernimmt** von [slice-v2-datenbasis-ohne-bedingung](../done/slice-v2-datenbasis-ohne-bedingung.md) die Materialisierung beim Anlegen und Reset, Snapshot und Restore. Er nimmt den transaktionalen Port samt Löschpflege und SQLite-Schema v2 an. Vom [Baseline-Geber](../done/slice-v2-linknachweis-baseline.md) übernimmt er das optionale Manifestglied und seine Gültigkeitsgrenze. Die Wahl der Datenbasis im Modell übernimmt [slice-v2-linkresolver](../open/slice-v2-linkresolver.md) mit den bisherigen Resolver-Fällen.

**Schutz bei erneuter Vergabe derselben Kennung.** Die drei Operationen Reset, Restore und Snapshot-Erzeugung binden die Schreibwirkung an die zuerst gelesene Instanz. Auch nach Löschen und sofortiger Wiederanlage mit identischen sichtbaren Feldern dürfen alte Entities oder Verknüpfungen nie in die neue Instanz gelangen.

**Ausdrücklich NICHT in diesem Slice**

- Migration und Einzeloperationen am Linkbestand liefert `slice-v2-datenbasis-ohne-bedingung` als direkt prüfbaren Port.
- [V2-Expand-Bausteine](../open/slice-v2-expand-bausteine.md) und [V2-Links](../open/slice-v2-links.md) binden die Datenbasis ein, weil sie die jeweiligen Protokollaufrufe besitzen.

## 2. Definition of Done

- [ ] Anlegen und Reset materialisieren die Baseline atomar, auch ohne optionales Glied. Entfernen berücksichtigt den Linkbestand.
- [ ] Snapshot und Restore erhalten gerichtete Paare und den Kenntnisstand unbekannt, teilweise oder vollständig.
- [ ] Der Root bindet die gemeinsame Ablage. Ein SQLite-Rundlauf prüft Anlage, Snapshot, Reset, Restore und Löschung.

- [ ] `make gates` grün.
- [ ] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [ ] Doku-Update für die betroffenen Workspace- und Snapshot-Aufrufe falls öffentlicher Vertrag berührt.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register (`../observations/`) fortgeschrieben — neues Verzeichnis `BEO-<KUERZEL>/<slug>/` oder eine weitere Datei in dessen `evidence/`; **kein Zaehler wird gesetzt**, er folgt aus den Dateien. Keine Beobachtung angefallen ist ebenfalls eine Antwort und wird in §7 notiert.
- [ ] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [ ] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen — im Repo **ohne** Wellen-Betrieb hier geprüft, im Repo **mit** Wellen von der nächsten Welle-Closure (auch für Slices ohne Wellen-Zugehörigkeit).

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/hexagon/services/workspace` | update | Manifestfelder nach `SPEC-129` Nr. 6 e und f und 20 f prüfen, bei Anlage, Reset und Restore S9a nach S9 ausführen, Löschkaskade nach `SPEC-108` Nr. 9 d belegen |
| `src/hexagon/services/snapshot` | update | Entities und Links bei N3 in gemeinsamer Sicht lesen, optionale Liste `links` nach `SPEC-129` Nr. 20 kanonisch schreiben |
| `src/bootstrap` einschließlich Konstruktoren der Testaufbauten | update | `Links` des Snapshot-Dienstes an `db.Links()` der gemeinsamen Ablage binden, Rundlauf über die Dienste nach `SPEC-139` Nr. 11 c und f |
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

**Schnitt und Größenmarke.** Der [Linkresolver](../open/slice-v2-linkresolver.md) übernimmt vor Code die eigenständig prüfbare Wahl der Datenbasis im Modell. Die zwei Schichten hier sind die Dienste und die Verdrahtung. Die Snapshot-Lesung und der Schreiber gehören zusammen, weil sonst Restore einen belegten Bestand verlieren würde. Eine frühere Materialisierung allein würde denselben Verlust bei der ersten Sicherung erzeugen. Die bestehenden Port-Tests decken den Speicher. Die beiden Dienst-Fakes binden den Link-Port. Die Summe der Einfügungen und Löschungen aus `git diff --numstat dcd6aba7..<letzter Commit des Slice>` zählt alle Blockpfade einschließlich Tests.

~~~groessenmarke
basis: dcd6aba7bdcc3ffa8a8504025fa3080f9544fd43
pfad: src/hexagon/services/workspace
pfad: src/hexagon/services/snapshot
pfad: src/bootstrap/wurzel.go
pfad: src/bootstrap/m3_wurzel_test.go
pfad: src/bootstrap/m4_wurzel_test.go
pfad: src/bootstrap/bootstraptest/abnahme.go
pfad: src/bootstrap/abnahme/absturz_test.go
pfad: src/bootstrap/ablage/snapshot_sqlite_test.go
pfad: src/bootstrap/ablage/linklebenslauf_test.go
pfad: src/adapters/driven/sqlite
pfad: src/hexagon/ports/outbound
pfad: src/hexagon/services/mock
pfad: src/hexagon/services/replay
pfad: src/hexagon/services/baselineimport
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

**Messung vor der Übergabe.** Die Blockpfade zählen 1368 Zeilen bei einer Marke von 3200. Die Implementer lasen die geänderten Workspace- und Snapshot-Dateien einschließlich der Escape-Fixtures auf Rohbytes zurück. Die Integration las zusätzlich die Bootstrap-Dateien, die Architektursicht, das Handbuch und diesen Plan gegen die vorgemerkten Bytes.

**Fixrunde nach dem Review.** Die Identität betrifft den gesamten Lebenslauf. Die direkte SQLite-Ablage stellt die Instanz bereit, der Dienst und der Port prüfen sie beim Schreiben. Das Verfahren braucht die gleiche Transaktion wie das Ersetzen beziehungsweise die Veröffentlichung. Ein separater Vorabvergleich ließe dasselbe Fenster offen. Die Schätzung und die Marke vor Code bleiben als Messbasis stehen. Gezählt werden zusätzlich alle betroffenen Port-, Adapter- und Testpfade. Die Fakes von Import, Replay und Mock zählen auch die beiden neuen, dort unzulässigen Methoden. Die ursprüngliche Fängertabelle und ihre Messung stehen oben.

| Zusage der Fixrunde | Fänger | Eingriff |
|---|---|---|
| Instanz beim Anlegen, auch nach Löschung, Rollback und über mehrere Verbindungen | TestWorkspaceInstanzAltbestand, TestWorkspaceInstanzZweiHandles, TestWorkspaceInstanzGrenze, TestWorkspaceInstanzRollback | Vergabe, Sicherung oder Überlaufprüfung entfernen |
| Alte und neue Portmethoden, Kontext und Fehler, direkter und transaktionaler Zugriff | TestInstanzVertrag, TestInstanzVertragInTransaktion, TestTransaktionAbbruchHaltepunkt | falsche Nummer liefern oder Prüfung übergehen |
| Reset und Restore an S10 und S11 | TestWorkspaceInstanzwechsel, TestWorkspaceWiederanlageSQLite | Vergleich auslassen, kürzen oder sichtbare Werte vergleichen |
| Snapshot an N1 und N10 | TestSnapshotInstanzwechsel, TestWorkspaceWiederanlageSQLite | Nummer austauschen oder Wechsel ignorieren |
| Leser M3/M6/M7 und doppelte Entities mit Tombstones | TestManifestLinksStatus, TestManifestLinksHash, TestManifestLinksRang, TestManifestLinksDuplikate | zusätzlichen Status, gleich langen fremden Hash oder spätere Fehler zulassen, Werte nennen oder tote Einträge übergehen |
| Ziele je Tripel | TestManifestLinkfolge | Zielliste zwischen Tripeln übernehmen |

## 4. Trigger

**Start** (`next` → `in-progress`): Wellentrigger erfüllt, `slice-v2-datenbasis-ohne-bedingung` in `done/`, Verträge aus dem Kopf auf `main`, Raster und Marke nach `SPEC-128` Nr. 1 vor Code festgelegt.

- `in-progress` → `next`, wenn die Lieferpunkte einen weiteren unabhängigen Schnitt verlangen.
- `in-progress` → `open`, wenn eine Randform ohne Vertragsort bleibt.

## 5. Closure-Trigger

DoD erfüllt, Änderung auf `main` integriert und Lerneintrag in §7 dokumentiert.

## 6. Risiken und offene Punkte

- **Gültigkeitsgrenze und Altbestand.** `SPEC-103` Nr. 3, `SPEC-127` Nr. 19 h und i sowie `SPEC-129` Nr. 6 e und f, 17 und 20 f regeln die Bindung an den Hash, fehlende Einträge, leere Ziele, Endpunkte und die Übernahme beim Restore. **Ausgang:** entschieden.
- **Sicht und Abbruch.** `SPEC-129` Nr. 7, 10 bis 12, 14 bis 16 und 19 und `SPEC-260` Nr. 21 bis 26 regeln die Fenster um S9a und N3 samt Fehlerabbildung, Kontext, Cursor und Wiederholung. **Ausgang:** entschieden.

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
| Zwei fehlerhafte Einträge oder zwei Verstöße in einem Eintrag | erster Index, im Eintrag gleicher Ort (§6 f, §20 f) | TestManifestLinksRang |
| Kontext und Portfehler je S9a und N3 | §12, S21, S24 und S26 | TestKontextfehlerDesPorts, TestKontextSnapshot, TestRangCreate |
| record, replay, mock, hybrid | gleiche Ablage nach SPEC-139 Nr. 11 c | TestM3WahlJeModus, TestM4Lebenszyklus |

| Operation | Fenster in der Transaktion | Fänger |
|---|---|---|
| Anlage | Create bis S9 | TestLinkfenster |
| Anlage | S9 bis S9a | TestLinkfenster |
| Reset | Get bis S9 | TestLinkfenster |
| Reset | S9 bis S9a | TestLinkfenster |
| Reset | S9a bis ResetAll | TestLinkfenster |
| Reset | ResetAll bis Advance | TestLinkfenster |
| Restore | Get bis S9 | TestLinkfenster |
| Restore | S9 bis S9a | TestLinkfenster |
| Restore | S9a bis Advance | TestLinkfenster |

Der FIFO-Fake hält den Schreiber am übergebenen Port. Der Test beobachtet den Zugriff des zweiten Schreibers und die zusammen sichtbaren Werte. Der Snapshot hat keine Schreibtransaktion über die Blob-Veröffentlichung. Die Sicht nach N3 prüft der Fake über die Änderung am Rückweg des Lesens (`SPEC-260` Nr. 25 a). Der integrierte SQLite-Lauf prüft die Kopplung der beiden Dienste mit dem Port.

**Fehlerraster.** Von 38 Paaren nach `SPEC-129` Nr. 15 liefern 33 einen Fehler. `TestStellenMenge` zählt 31 nach Abzug von S17 und S18. `TestKontextUnveraendertAnJedemPort` prüft 28 Paare mit Kontext, S20 prüft `TestRestoreKontext`. Beide Mengen schließen die drei Aufrufe von S9a ein. Die Reihenfolge von Entity- und Linkprüfung, die Hashbindung der Baseline bei vorhandenem Glied und den ersten fehlerhaften Eintrag prüft M7. Je Eintrag gilt derselbe Ort für alle Verstöße. Für N3 prüft `TestStellenSnapshot` den Kontext. Der Fake erfasst alle vier Operationen des Link-Ports, auch die unzulässigen.

**Wiederanlage derselben Kennung.** Im Review eingetreten. Die Instanznummer ist intern und bleibt bei Revisionen stabil. Die Prüfungen schließen auch identische Zeitstempel und unterschiedliche Verbindungen ein.

| Operation | Fehlend | Leer | Unbekannt oder fremd | Abbruch | Wiederholung |
|---|---|---|---|---|---|
| Instanz vergeben und sichern | SPEC-108 Nr. 2 und 5 | leere Tabelle Nr. 2 | Altbestand und Zahlengrenze Nr. 2 und 5 | Nr. 1 und 2 | Nr. 2 und 5 auch nach Rücknahme |
| Instanz lesen | SPEC-108 Nr. 3 | Nr. 3 | alle int64 nach Nr. 3 | Nr. 1 und 3 | Nr. 2 und 3 |
| S10 bis S11 bei Reset | SPEC-129 Nr. 10 | Nr. 10 b | Nr. 11 d | Nr. 12 | Nr. 14 |
| S10 bis S11 bei Restore | SPEC-129 Nr. 16 | Nr. 16 | Nr. 19 f | Nr. 18 | Nr. 17 |
| N1 bis N10 bei Snapshot | SPEC-260 Nr. 22 | Nr. 21 und 22 | Nr. 25 c, SPEC-108 Nr. 13 | SPEC-260 Nr. 24 | Nr. 25 |

S11-Fehler gehen dem Vergleich vor, der Vergleich dem Schreiben (TestWorkspaceInstanzwechsel). N10 prüft nach Eingabe und Kontext den Wechsel vor Service und Kollision (TestInstanzVertrag). Die Wirkung einer zwischenzeitlichen Wiederanlage prüft TestSnapshotInstanzwechsel vor und nach dem gemeinsamen Lesen.

## 7. Closure-Notiz

- **Was hat funktioniert:** —
- **Was ging anders als geplant:** —
- **Steering-Loop-Eintrag:** —
- **Beobachtungs-Register:** —
- **Folge-Slices:** —
- **Risiken aus §6:** —

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** Default `*` aus `harness/conventions.md`, alle berührten Sub-Areas GF.

**Vorgelagert — offene Beobachtungen sichten:** Am 2027-01-02 gesichtet. Portbindung (2 Belege) über B1/B2 und W2/S2 prüfen, Paketlaufzeit unter Race (15 Belege) im Integrationslauf lesen. Der Resolver folgt getrennt. Die Modelltests des Gebers liefen im Integrationsgate auf `fd0e11d6` grün. Keine weitere aktive Linie berührt die sieben Bootstrap-Pfade oder die beiden Dienste.
