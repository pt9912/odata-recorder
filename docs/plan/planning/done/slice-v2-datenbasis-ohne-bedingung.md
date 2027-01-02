# Slice slice-v2-datenbasis-ohne-bedingung: Verknüpfungen ohne Referenzbedingung aus der Aufzeichnung

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-odata-v2-iam](../welle-odata-v2-iam.md), Punkt (b) der Entscheidung zur Toleranz (§5 dort); Vorgänger von `slice-v2-expand-bausteine` in dieser Welle und von [`slice-v2-links`](../open/slice-v2-links.md) in [welle-odata-v2-schreiben](../welle-odata-v2-schreiben.md).

**Bezug:** `LH-FA-16`, `LH-FA-17` g, `LH-FA-18`, `LH-FA-11`, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-004` Nr. 6, `SPEC-103` Nr. 2/3/8, `SPEC-108` Nr. 1/9, `SPEC-264` Nr. 5, `SPEC-104` und `SPEC-102` im Harness. **Vorgänger-Vertrag:** `SPEC-127` Nr. 19 h und i (Baseline-Nachweis).

Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie.

**Verantwortlich:** pt9912 (Zweig slice-v2-datenbasis-ohne-bedingung)

**Autor:** pt9912. **Datum:** 2026-12-01.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Ein Workspace speichert gerichtete Verknüpfungen auch ohne Referenzbedingung. Leser bekommen Entities und Links aus demselben Stand. Eine Änderung entfernt veraltete Endpunkte innerhalb derselben Transaktion. Nach dem Öffnen vorhandener Dateien bleiben bisherige Daten erhalten und alte Workspaces starten mit unbekanntem Linkbestand.

**Planer-Rückgabe zur Gate-Kette.** Die zweite Schemafassung braucht weitere Gegenfälle in `tools/gegenproben/`. Die Roadmap weist diesen Vorgang als einzigen aktiven Slice aus. Er belegt die Kette deshalb seriell nach der Parallelregel Nr. 7 bis einschließlich der Stempelprüfung. Die Laufzeitbeobachtung des Mock-Pakets geht mit dem Beleg aus dem Gate an den Planner.

**Übernimmt** die gerichtete Form des Nachweises von [Baseline-Import](../done/slice-v2-linknachweis-baseline.md) nach `SPEC-127` Nr. 19 h/i. Aus [V2-Links](../open/slice-v2-links.md) S6 übernimmt dieser Slice die schreibbare Ablage auch für viele Quellen und viele Ziele. Die Bestandspflege greift bei allen schon vorhandenen Entity-Schreibern.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- [Linklebenslauf](../in-progress/slice-v2-linklebenslauf.md) übernimmt die Übertragung aus Manifesten beim Anlegen und Reset, Snapshot und Restore sowie die Resolver-Zusage von [Expand-Bausteine](../done/slice-expand-bausteine.md). Diese Vorgänge besitzen die Baseline-, Snapshot- und Metadatenprüfung.
- [V2-Expand-Bausteine](../open/slice-v2-expand-bausteine.md) und [V2-Expand](../open/slice-v2-expand.md) binden die V2-Protokollseite ein. Der neue Port kennt nur gerichtete Identitäten.
- [V2-Links](../open/slice-v2-links.md) prüft beim Schreiben die Navigation und Multiplizität, führt die Revision und bindet die Nutzlast an den Port. Ohne diese Angaben erzeugt der Speicher keine Gegenrichtung.
- Die Baseline bleibt unveränderlich. Die Migration liest keine Aufzeichnungen nach, weil ein früher gelöschter Link sonst wieder auftreten könnte.

**Keine Mindestzahl.** Ein Slice mit *einem* echten Ausschluss ist besser als
einer mit vier erfundenen; die vier Klassen sind ein Suchraster, keine
Ausfüll-Liste. Suchreihenfolge: Was übernimmt ein **Folge-Slice** (mit
Kennung — und die Kennung muss den Punkt auch annehmen)? Was bleibt als
**Bestand** bewusst stehen (mit Begründung)? Was wäre ein **anderer Vorgang**?
Welche **Schicht** rührt der Slice nicht an?

Was hier steht, ist die Grenze, an der ein wachsender Slice sich messen lässt:
Wer später etwas mitnimmt, das hier ausgeschlossen war, hat den Plan
**geändert**, nicht nur ergänzt.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst — die
Gate-Läufe und die fünf Closure-Pflichten darunter zählen nicht mit.

- [x] Neue und vorhandene Dateien erhalten die geprüfte Kette bis SQLite 2, einschließlich Fehler, Wiederholung und Bestandsschutz (`LH-RB-01`, `LH-FA-09`).
- [x] Der Port kann Verknüpfungen im Workspace mit Entities atomar lesen, ersetzen, setzen und lösen. Er unterscheidet unbekannt, teilweise und vollständig, auch ohne Ziel. Die Aufruferpflichten stehen in den Nehmern.
- [x] Änderungen und Löschungen an Entities sowie das Entfernen eines Workspace hinterlassen keine ungültigen Paare. Die Port-Suite belegt Rollback, Neustart und Trennung der Workspaces.
- [x] `make gates` grün.
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register (`../observations/`) fortgeschrieben — neues Verzeichnis `BEO-<KUERZEL>/<slug>/` oder eine weitere Datei in dessen `evidence/`; **kein Zaehler wird gesetzt**, er folgt aus den Dateien. Keine Beobachtung angefallen ist ebenfalls eine Antwort und wird in §7 notiert.
- [x] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [x] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen — im Repo **ohne** Wellen-Betrieb hier geprüft, im Repo **mit** Wellen von der nächsten Welle-Closure (auch für Slices ohne Wellen-Zugehörigkeit).

## 3. Plan (vor Code)

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8,
nicht die Antwort: Pfad-Berührung ist nicht hinreichend, und eine
Aussagen-Berührung steht hier gar nicht.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `tools/schema`, `harness/mk`, `tools/harness`, `tools/gegenproben` | update | unveränderte Erstversion, DDL-Vergleich, befüllte Kopie und Gegenfälle |
| `src/hexagon/model`, `ports/outbound` und `outboundtest` | neu / update | Linkzustand und Form, Bestand und Vertragslauf direkt und in der Transaktion |
| `src/adapters/driven/sqlite` | neu / update | Versionswechsel, gerichtete Änderungen und atomare Löschpflege |

**Schnitt vor Code** nach `SPEC-128` Nr. 1 und Modul 05. Der Gesamtauftrag umfasst bereits für die Ablage das unten stehende Raster. Manifest, Reset, Snapshot, Restore und Resolver bringen je mindestens eine weitere Zusage und die Dienste als dritte Schicht. Die übernommene Naht aus §4 liefert den vollständigen gerichteten Bestand über den Port, einschließlich der Pflege durch bestehende Entity-Aufrufe. [Linklebenslauf](../in-progress/slice-v2-linklebenslauf.md) nimmt die Verbraucher in §1 und in seiner DoD an.

**Reihenfolge.** Erst die unveränderte Version 1 und die generierte Erweiterung gegen neue und befüllte Dateien prüfen. Dann den Modellvertrag, dieselben Operationen einzeln und in der Workspace-Transaktion, zuletzt die Lebensdauer bei Änderungen beider Enden belegen. Die Fänger unterscheiden bei Fehlern den Zustand vor und nach Wiederöffnung.

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| M1 | Version 1 bleibt unverändert, Kopf und Rumpf beider Versionen stammen aus dem Generator. | migration/gleich, abweichung-v1, kopf-zwei, rumpf-zwei | Kopf, Rumpf oder Index auslassen | andere |
| M2 | Fehlende Eingabe, fremde SQL-Datei und Mehrfachbefunde und falscher Aufruf behalten je Version ihren Rang. | migration/* nach SPEC-102 Nr. 17–24 und 241–247 | eine Version überspringen oder weitere Datei zulassen | andere |
| M3 | Schema 2 hält Schlüssel, Pflichtfelder, Status, Verweis, Kaskade und Integrität. | schema-check je Spalte, Status und Schlüsselform auf Neuaufbau und Kopie | Constraint je Art entfernen | andere |
| M4 | Neu, Alt und Wiederöffnung ergeben Version 2 und bewahren bestehende Daten, für Altbestand ist keine Beziehung bekannt. | TestMigrationVonVersionEins, TestNeueDateiWirdMigriert | Migration 2 bei Version 1 überspringen | andere |
| M5 | Fremde, neuere und beschädigte Datei werden passend abgelehnt, Abbruch lässt Bestand und Version am Ausgangspunkt. | TestMigrationRollbackJeSchritt und Öffnungsfälle nach SPEC-103 Nr. 4–7 | Versionsschritt vorziehen | andere |
| M6 | Zwei Öffner derselben Datei wenden den Schritt einmal an. | TestGleichzeitigesOeffnenMigrierteinmal für 0 und 1 und TestMigrationVersionsabfrageUnterSperre | Versionsabfrage vor Sperre ziehen | nebenläufig |
| L1 | Vier Identitätsfelder und jedes Ziel sind nichtleer und UTF-8. Schlüssel und Tripel sind verschieden. | TestLinkzustandForm über jede Stelle, Gleichheit und gemeinsame Präfixe | ein Identitätsfeld oder Dublette übergehen | andere |
| L2 | Lesen und Schreiben unterscheiden partial, complete und Abwesenheit. Listen gehören dem Empfänger. | TestLinkVertrag mit nil, leer, einem und mehreren Zielen, Eingabe- und Ausgabemutation | leere Befunde verwerfen | andere |
| L3 | Entities und Links stammen aus derselben Sicht und folgen der Byteordnung. | TestLinkSicht, TestLinkVertrag und TestLinkVertragInTransaktion mit unsortierten Einträgen, zweitem Leser und Commit | Sicht zwischen beiden Lesungen trennen | nebenläufig |
| L4 | ReplaceAll ersetzt nur den benannten Workspace und prüft alle Endpunkte vor Wirkung. | TestLinkVertrag mit leeren, gleichen und fremden Mengen sowie Fehler je Listenposition | andere Workspaces mit leeren | andere |
| L5 | Setze ersetzt genau die benannte Richtung vollständig. Ein erneuter Aufruf ändert daran nichts. | TestLinkVertrag mit Gegenrichtung, Selbstbezug und komplett leerer Liste | bisheriges Ziel behalten | andere |
| L6 | Loese entfernt genau ein Paar, bewahrt Status und ist idempotent. | TestLinkVertrag für fehlendes Tripel, fehlendes, erstes, mittleres, letztes und einziges Ziel | letzten Link samt Status löschen | andere |
| L7 | Form, Kontext, Workspace, Ziel-Set und Endpunkte haben die Reihenfolge aus SPEC-108 Nr. 9 d. | TestLinkVertrag direkt und in Transaktion mit paarweisen Verstößen je Operation | Endpunkte vor dem Ziel-Set prüfen | andere |
| L8 | Defekte Zeile und tote Endpunkte liefern einen Speicherfehler ohne Teilmenge oder Werte. | TestLinkBeschaedigt je Identitätsart, Status, Ziel-JSON und Endpunkt | fehlerhafte Zeile ignorieren | andere |
| L9 | Tombstones entfernen ausgehende Nachweise und eingehende Ziele einschließlich Schleifen. Lebendes Schreiben und Wiederanlage erzeugen keine Paare. | TestLinkVertrag mit zwei Quellen, zwei Zielen, Selbstbezug und Fremdworkspace | eingehenden Schlüssel stehen lassen | andere |
| L10 | Entity-Ersatz und Workspace-Löschung entfernen die eigene Linkmenge, Rollback erhält sie. | TestLinkRollback und TestLinkNeustart für Erfolg und Fehler | Linkmenge bei Ersetzung erhalten | andere |
| L11 | Fehler, Panik und Kontextabbruch rollen Entity- und Linkschritte gemeinsam zurück. | TestTransaktionAbbruchImStatement, TestTransaktionAbbruchHaltepunkt und TestLinkRollback vor und nach jedem Schreibschritt | Fehler verschlucken | andere |
| L12 | Der gebundene Port bleibt beim Wiederöffnen verfügbar und verwendet die Transaktion des Aufrufers. | TestLinkNeustart, TestTransaktionVertrag und TestLinkVertragInTransaktion | Port in WorkspaceStores auslassen | andere |

**Randraster vor Code.** Je Operation greift §6. Alle Portfälle laufen direkt und im Transaktionsvertrag. Der Vertragslauf liest Bestand und Revision nach dem Fehler erneut.

**Größenmarke und Schnitt** (Planner, 2027-01-01). Die gemeinsame Größenbasis von 18 Zusagen, davon zwei nebenläufig, 740 Produktzeilen und keinem neuen Fake ergibt 2190 und die Marke 3000. Allein vier zusätzliche Zusagen für Anlegen, Reset, Snapshot und Restore ergäben mindestens 2510 und damit die Schnittfrage. Die bestehenden Transaktionshüllen und die Port-Suite tragen die Tests. Die Messung schließt die Testpfade ein.

~~~groessenmarke
basis: 8b40b2fac48890e73d0bc31c5ac9f4325e788eb9
pfad: tools/schema
pfad: tools/harness/migration-check.sh
pfad: harness/mk/schema.mk
pfad: tools/gegenproben/faelle.go
pfad: tools/gegenproben/main.go
pfad: src/hexagon/model/linkzustand.go
pfad: src/hexagon/model/linkzustand_test.go
pfad: src/hexagon/ports/outbound/workspace_repository.go
pfad: src/hexagon/ports/outbound/outboundtest/vertrag.go
pfad: src/hexagon/ports/outbound/outboundtest/in_transaktion.go
pfad: src/hexagon/ports/outbound/outboundtest/link_vertrag.go
pfad: src/hexagon/ports/outbound/outboundtest/transaktion_operationen.go
pfad: src/hexagon/ports/outbound/outboundtest/transaktion_vertrag.go
pfad: src/adapters/driven/sqlite/migrations/0002_workspace_links.sql
pfad: src/adapters/driven/sqlite/sqlite.go
pfad: src/adapters/driven/sqlite/migrate.go
pfad: src/adapters/driven/sqlite/sqlite_test.go
pfad: src/adapters/driven/sqlite/fehler_test.go
pfad: src/adapters/driven/sqlite/export_test.go
pfad: src/adapters/driven/sqlite/migration_test.go
pfad: src/adapters/driven/sqlite/links.go
pfad: src/adapters/driven/sqlite/entities.go
pfad: src/adapters/driven/sqlite/workspace_tx.go
pfad: src/adapters/driven/sqlite/repositories_test.go
pfad: src/adapters/driven/sqlite/links_test.go
pfad: src/adapters/driven/sqlite/transaktion_abbruch_test.go
pfad: src/adapters/driven/sqlite/aufrufstellen_test.go
pfad: src/adapters/driven/sqlite/transaktion_haltepunkt_test.go
pfad: src/adapters/driven/sqlite/transaktion_reihenfolge_test.go
pfad: src/adapters/driven/sqlite/transaktion_steuerung_test.go
pfad: src/adapters/driven/sqlite/transaktion_unbrauchbar_test.go
produktcode: 740
fakes: 0
schaetzung: 2190
marke: 3000
~~~


**Erster Implementer-Nachweis für L1.** `TestLinkzustandForm` sah je einen grünen Ausgangslauf und dann je einen roten Prozess ohne Detektor mit sieben einzelnen Eingriffen: Tripelprüfung abschalten, Navigation aus der Identität entfernen, mehrfache Ziele annehmen, bei Lösen Status zulassen, mehrere Ziele zulassen, Formprüfung auslassen oder ein fehlendes Ziel-Set ersetzen. Der Test vergleicht auch die Eingabe nach dem Lesen. Das Modell nutzt die Text- und Statusprüfung der aufgezeichneten Beobachtung mit Sammlung, weil die Kardinalität dem Aufrufer gehört.

**Transaktionsraster.** Die gemeinsame Suite bindet den Port direkt und in der Transaktion. `TestLinkSicht` legt den Commit auf jeden erreichten Kontextaufruf der Leseseite und verlangt jeweils nur alten oder neuen Bestand. Die Fehlerproben umfassen auch den neuen Schreibpfad nach der Löschung der Linkmenge. Die Rücknahme prüft beim vorhandenen Schlüssel das UPDATE des Tombstones, bei der Ersetzung das INSERT.

**Nachweis der Portfälle.** Fokussierter Lauf mit `go test -count=1` im Race-Image ohne Detektor. Alle Ausgangstests grün. Die zweite Zeile lief mit 20 Wiederholungen in einem Prozess. Die Kontrolle des Lesefensters benennt die Sperre und die beobachtete Wirkung.

| Zusage | Eingriff in der isolierten Kopie | Roter Test |
|---|---|---|
| L2 | `ziele := append([]string{}, l.Zielschluessel...)` in `links.go` durch `if len(l.Zielschluessel) == 0 { return nil }; ziele := append([]string{}, l.Zielschluessel...)` ersetzen | `TestLinkVertrag` 1/1 |
| L3 | `leseBestand(ctx, c, id)` in `links.go` durch `leseBestand(ctx, r.z, id)` ersetzen | `TestLinkSicht` 20/20 mit Kontrolllauf 20/20 grün |
| L4 | `DELETE FROM workspace_links WHERE workspace_id = ?", id` in `links.go` durch `DELETE FROM workspace_links WHERE workspace_id <> ? OR workspace_id = ?", id, id` ersetzen | `TestLinkVertrag` 1/1 |
| L5 | `if l.Status == model.LinkComplete {` in `links.go` durch `if l.Status == model.LinkComplete && alt.QuellSet == "" {` ersetzen | `TestLinkVertrag` 1/1 |
| L6 | `l.Zielschluessel = slices.Delete(l.Zielschluessel, i, i+1)` in `links.go` durch `if len(l.Zielschluessel) == 1 { return nil }; l.Zielschluessel = slices.Delete(l.Zielschluessel, i, i+1)` ersetzen | `TestLinkVertrag` 1/1 |
| L7 | `if a.ZielSet != l.ZielSet {` in `links.go` durch `if a.ZielSet != l.ZielSet && false {` ersetzen | `TestLinkVertrag` 1/1 |
| L8 | `!slices.IsSorted(l.Zielschluessel)` in `links.go` durch `false` ersetzen | `TestLinkBeschaedigt` 1/1 |
| L9 | `case l.ZielSet == e.EntitySet:` in `links.go` durch `case false && l.ZielSet == e.EntitySet:` ersetzen | `TestLinkVertrag` 1/1 |
| L10 | `if err := leereLinks(ctx, q, workspaceID); err != nil {` in `entities.go` durch `if err := pruefeWorkspace(ctx, q, workspaceID); err != nil && false {` ersetzen | `TestLinkVertrag` 1/1 |
| L11 | `if err := entferneBezug(ctx, q, e); err != nil {` in `entities.go` durch `if err := entferneBezug(ctx, q, e); false && err != nil {` ersetzen | `TestLinkRollback` 1/1 |
| L12 | `&LinkRepository{z: z}` in `workspace_tx.go` durch `nil` ersetzen | `TestLinkNeustart` 1/1 |

Die Form des Endpunkts, das gelesene Tripel und das Schreiben liegen bei Setzen und Lösen unter derselben Schreibsperre. Der Abbruch im Statement deckt die Reihenfolge beider Abbruchauslöser. Das Haltepunktraster enthält den Zustand vor und nach jedem erreichten Statement, auch beim Ersetzen des Entity-Bestands.

**M1, M2 und M4 bis M6.** Der unveränderte Migrationstreiber bestand die 14 Fälle. In isolierten Kopien wurde jede Änderung einmal geprüft. Wegfall von Kopf, Tabellenrumpf oder Index färbte `migration/gleich` rot, der fehlende V1-Vergleich `migration/abweichung-v1`. Das Übergehen der Dateiliste traf `weitere-datei` und `beide-befunde`, das Überspringen der Eingaben beide fehlenden DDLs bzw. beide fehlenden Migrationen und `fehlt-und-abweichung`. Fehlende Argumentprüfung traf beide Aufrufgrenzen, ein vorzeitiger Erfolg die Abweichung. Pro Eingriff ein Prozess ohne Detektor. Nur beim Neuaufbau das zweite DDL ausführen traf `TestMigrationVonVersionEins` an der fehlenden Tabelle. Version 2 vor Abschluss in einer eigenen Transaktion schreiben traf `TestMigrationRollbackJeSchritt` für beide Ausgangsversionen. Vor der Sperre die Version lesen traf `TestMigrationVersionsabfrageUnterSperre` an der schreibbaren zweiten Verbindung. Alle drei gezielten Go-Proben je 1/1 kausal rot nach grüner Nullprobe.

**Sensorkorrekturen.** Für die Abbruchprüfung folgt dem Löschen beim Ersetzen ein Schreibschritt. Das Sichtpaar erhält den eigenen Aufbau in einer Testhilfe. Die Rangprüfung trennt die Endpunktfälle vom Workspace-Raster. Das betrifft die Fänger L3, L7 und L11.

**M3 auf Neubau und befüllter Kopie.** Der unveränderte Prüfer war grün. Je isolierter Gegenprobe änderte der Implementer frisches DDL und zweiten Schritt identisch, sodass die inhaltliche Prüfung beide Wege traf. Je eine der sieben Pflichtspalten nullable machen ergab den NULL-Befund der Spalte. Ein entfernter Verweis traf den fremden Workspace, eine fehlende Kaskade die Löschung. Ein unbeschränkter Status traf den unbekannten Status. Der um das Ziel-Set erweiterte alternative Schlüssel traf den doppelten Schlüssel bei veränderter Nutzlast. 11 Prozesse ohne Detektor, 11/11 rot, je ein Befund auf beiden Wegen, zusammen 22/22.

**Aufbau für die Rücknahme.** Im gemeinsamen Schreibfall liegen Quelle und Ziel in `Products`. Die erste Probe verwendete das nicht belegte Set der kleinen Port-Fixture. Die Endpunktprüfung wies dies schon vor dem beabsichtigten Callback-Fehler ab. `TestTransaktionVertrag` liest den eigenen Bestand und prüft nach Fehler oder Panik alle fünf Repositories. Das Loch im Statement-Raster bei einer leeren Ersetzung schließt der folgende Insert.

**Fixrunde nach dem [Review](../../../reviews/2027-01-01-slice-v2-datenbasis-ohne-bedingung-review.md).** F-1 prüft die vom JSON-Leser ersetzbare Byteklasse mit lebendem Endpunkt. `TestLinkZielUTF8` setzt erst ein gültiges U+FFFD ein und liest es erfolgreich. Es ersetzt dieses Zeichen an vier Stellen (allein, Anfang, Mitte, Ende) durch jede einzeln ungültige Byteform von 128 bis 255. Damit gehören 512 Kontrollfälle zur Formprüfung von L8, die Länge beliebiger Präfixe und Suffixe bleibt durch die Byteprüfung im Leser begründet. F-2 beobachtet bei Setzen den Stand direkt nach jeder Operation auf beiden Portwegen. `TestLinkVertrag/Setze` und `TestLinkVertragInTransaktion/Setze` kreuzen zwei Eingangsstatus mit null, einem, zwei und drei Zielen in zwei Durchgängen je Weg. Sie verlangen den sortierten Ersatz, erhalten die Nachbarnavigation und prüfen Eigentum der Eingaben vor dem nächsten Befehl. Die gesamte Zielmenge ist durch beliebig viele weitere zulässige Workspace-Entities erweiterbar. Größen jenseits der drei lebenden Zielwerte haben denselben Schleifenrumpf. Ein nur ab vier Zielen abweichender Schreiber bleibt außerhalb der Grenze.

**Handoff und Fixrunde.** Auf `f474a47d` ergeben die Blockpfade 2140 von 3000 Zeilen, die vollständigen Gates im ersten Lauf ein Timeout im unveränderten Mock-Paket und im zweiten Lauf Exit 0. Die Race-Zeit des Mock lag im zweiten Lauf bei 558,828 s. Die Tabelle M1 bis L12 gilt auch für den Handoff. Ohne Prüfung der Zielbytes war `TestLinkZielUTF8` rot (1/1). Ein erfolgreicher Schreibverzicht bei mehr als einem Ziel, nur bei zwei und nur bei drei Zielen war je 1/1 in beiden Bindungen rot. Die Ausgangsläufe waren grün, die Eingriffe liefen ohne Detektor. Keine Aussage über die Rate unter weiteren Lastverhältnissen. Das erste Raster mit zwei aufeinanderfolgenden beschädigten Zielwerten in derselben Datei stieß beim späteren Setzen auf die Schutzprüfung. Daher beginnt jede Positionsklasse in einer eigenen Datei.

**Integration, M2.** Die vier Handbuchfälle H11 bis H14 haben die festen Nummern 237 bis 240. Der bestehende Aufruf mit allen vierzehn Fällen an Position 121 verschob die Zusagen 205 bis 216 um vier. Bei der Übergabe des gesamten Katalogs sah `TestArbeitsbaumFaelleHabenDieNamenAusDemVertrag` die Abweichung. Der Runner führt die beiden Blöcke an ihren eigenen Positionen. Der Migrationsnachtrag 241 bis 247 liest seine Ströme getrennt nach Randform 13. `TestStroemeJeNachFall` fand bei der ersten Integration sieben zusammengeführte Ausgaben. Die fehlenden Eingaben prüft die Gegenprobe jetzt auf stderr, die DDL-Abweichungen auf stdout. Die Ablage im Workspace ist davon unabhängig. Der Integrationsschritt hält für die Korrektur allein die Gate-Kette.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): die [Welle](../welle-odata-v2-iam.md) ist gestartet, [`slice-v2-linknachweis-baseline`](../done/slice-v2-linknachweis-baseline.md) und [`slice-expand-bausteine`](../done/slice-expand-bausteine.md) liegen in `done/`. A bezeichnet die Metadaten-/Resolver-Lieferung; [`slice-expand-schreiber`](../done/slice-expand-schreiber.md) ist keine Voraussetzung. Der Architect hat den Ablage-, Port- und Gültigkeitsvertrag samt Raster auf `main` verkörpert. Ist eine Änderung des Datenbankschemas nötig, liegt ihr Verfahren vor. Der Planner setzt die Marke nach `SPEC-128` Nr. 1.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` bei einer Schnittfrage nach `SPEC-128`. Naht für den Planner ist transaktionale Ablage gegen deren Verbraucher in Workspace und Snapshot.
- `in-progress` → `open` bei einer Randform ohne Vertragsort.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

DoD vollständig, Review und Verifikation ohne offenes HIGH oder MEDIUM, `make gates` grün, und die Closure-Notiz mit Lerneintrag liegt in §7.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- **Unveränderliche Baseline** — **Ausgang:** entschieden (`SPEC-127` Nr. 19 h und i). [`slice-v2-linknachweis-baseline`](../done/slice-v2-linknachweis-baseline.md) liefert kanonische Identitäten, Kenntnisstand und Provenienz.
- **Veränderlicher Linkzustand und Port** — **Ausgang:** entschieden in `SPEC-108` Nr. 9. Die Prüfung umfasst beide Richtungen auch bei Selbstbezug, die drei Kenntnisstände und das Löschen des letzten Ziels.
- **Altbestand** — **Ausgang:** entschieden in `SPEC-103` Nr. 2 und 3. Die zweite Version beginnt für vorhandene Workspaces ohne Eintrag. Den Snapshot-Vertrag und die Modellwahl nach `SPEC-264` Nr. 5 übernimmt [Linklebenslauf](../in-progress/slice-v2-linklebenslauf.md) in §1 und §6.
- **Konsistenz** — **Ausgang:** entschieden in `SPEC-108` Nr. 1 und 9. Das Raster in §3 benennt die Formen, die Fehlerpaare und die Beobachtungspunkte. Die Aufrufer binden Set, Navigation und Kardinalität vor dem Schreiben.
- **Schema** — **Ausgang:** entschieden in `SPEC-004`, `SPEC-103` und `SPEC-104`. Die erste Migration bleibt bytegleich. Das Gate vergleicht die zweite mit der Generierung und migriert eine befüllte Kopie.

- **Verdeckte Fehlerursache und zu schmale Abfrage** — **Ausgang:** eingetreten. F-1 und F-2 aus dem ersten Review haben eigene Wirkungsprüfungen in §3. Fehlerhafte Eingaben treffen in einer frischen Datei auf gültige Endpunkte. Setzen wird vor jeder weiteren Änderung gelesen.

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

**Lieferung.** Zwei reale Öffnungen unter der Schreibsperre decken Version 1 und den Neuaufbau ab. Die Port-Suite zeigt mit beiden Aufrufwegen den Unterschied zwischen unbekannt und vollständig leer. Nach abgebrochenem Entity-Ersatz sind die bisherigen Ziele wieder lesbar. Die Anwendung des Ports auf Import und Wiederherstellung ist in [Linklebenslauf](../in-progress/slice-v2-linklebenslauf.md) angenommen.

**Belege.** Der [Review](../../../reviews/2027-01-01-slice-v2-datenbasis-ohne-bedingung-review.md) führte zu zwei Korrekturen. Die [Verifikation](../../../reviews/2027-01-01-slice-v2-datenbasis-ohne-bedingung-verifikation.md) bestätigt F-1 und F-2 ohne offenen HIGH- oder MEDIUM-Befund. `make -k -j1 gates` endete auf `087f745a` mit Exit 0. Die Größenprüfung maß 2196 von 3000 Zeilen. Die Registeradresse [BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze](../observations/BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze/evidence/slice-v2-datenbasis-ohne-bedingung.md) trägt die Race-Laufzeiten. Der Planner ordnet die Befunde dem vorhandenen Zeitbudget zu. Die drei Paarungen prüft die Welle bei ihrem Abschluss.

**Lerneintrag.** Bei einem Decoder mit Ersetzung den reparierten Wert zuerst als gültigen Endpunkt lesen. So scheitert die beschädigte Form nur an der Byteprüfung. Bei zwei Schreiboperationen nacheinander den bestätigten Zwischenstand vor dem nächsten Ersetzen prüfen. Andernfalls löscht der zweite Schritt auch den Beleg für ein ausgebliebenes Schreiben.

## 8. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung — dort die **zwei vorgelagerten
Schritte** (sie stehen in jedem Slice-Plan, unabhängig von Modus und
Slice-Typ) und die **vier Pflichtkriterien** (Konventionen-Dichte ·
Phase-Reife · Evidenz-/Diskrepanz-Risiko · Reconciliation-Aufwand), vier und
nicht mehr.

**Der Abschnitt selbst entfällt nie.** Die zwei vorgelagerten Prüfungen laufen
in **jedem** Slice-Plan — sie hängen weder am Modus noch am Slice-Typ. Bedingt
ist allein der Modus-Begründungsblock am Ende; deshalb nennt der Titel beide
Hälften.

**Vorgelagert — Sub-Area-Wahl prüfen:** Berührt ist allein der Default `*` aus der Modus-Deklaration in `harness/conventions.md`; es gibt keine feinere Sub-Area, die zu prüfen wäre.

**Vorgelagert — offene Beobachtungen sichten:** Register beim Schnitt am 2027-01-01 gesichtet. Die Portbindung wird in beiden Vertragswegen mitgeprüft. `BEO-REPO/dienst-erfuellt-den-port-ohne-bindung` (2×) für den neuen Port; `BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze` (7×, geplant in [slice-race-laufzeit-modell](../done/slice-race-laufzeit-modell.md)) für Tests unter `src/hexagon/model`; `BEO-REPO/antwort-des-owners-auf-weniger-faelle-als-der-vertrag-traegt` (3×, Ausgang beim Lese-Schritt der nächsten Welle-Closure) für die Antwort des Users, die viele-zu-viele einschließt. Kein offener Eintrag verlangt vor diesem Slice einen eigenen Slice, keiner erreicht durch ihn 3×.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
