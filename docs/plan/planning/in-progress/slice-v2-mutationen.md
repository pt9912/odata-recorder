# Slice slice-v2-mutationen: Insert, Teiländerung, PUT und DELETE eines V2-Service im Mock-Workspace

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-odata-v2-schreiben](../welle-odata-v2-schreiben.md), Position 3.

**Bezug:** `LH-FA-17` f und h, `LH-FA-07`, `LH-FA-09`, `LH-FA-12`, `LH-QA-02`, `LH-QA-03`, `LH-QA-05`, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-195` Nr. 3, 5, 8 und 11 · `SPEC-139` Nr. 11 b · `SPEC-170` Nr. 2, 3 · `SPEC-172` Nr. 8 · `SPEC-174` Nr. 2, 3, 7 · `SPEC-175` Nr. 3 · `SPEC-192` Nr. 10 und `SPEC-193` bis `SPEC-195`, für die Statusmatrix `SPEC-194` Nr. 6 · `SPEC-280`, `SPEC-283`, `SPEC-287` · `SPEC-290` Nr. 4 d · `SPEC-006` · `SPEC-129` Nr. 10, 20 · `LH-FA-07.a`, `SPEC-044` · `LH-FA-17.a`. **Wiederverwendete Spec-Stellen:** `SPEC-110` Nr. 19 · `SPEC-172` Nr. 9 · `SPEC-173` Nr. 3 · `SPEC-196` Nr. 7.
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie.

**Verantwortlich:** pt9912 (Zweig slice-v2-mutationen)

**Autor:** pt9912. **Datum:** 2026-12-01.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Ein V2-Service im Modus `mock` führt Insert (`POST`), Teiländerung (`PATCH` und `MERGE` als Verb oder über `X-HTTP-Method`), `PUT` und `DELETE` im Workspace aus. Nach Bestätigung sieht der nächste Lesezugriff den Zustand, und `reset` stellt die Baseline her (`SPEC-192` Nr. 10). Der bestätigte Erfolgsstatus und die Antwortform je Aufrufweg stehen in `SPEC-194` Nr. 6.

**Liefergrenze:** Der Composition Root bindet Eingabe und Schreibregeln gemeinsam je Dienst. Alle sechs Wege durchlaufen dieselbe Auswahl vor dem Workspace und denselben Bestätigungspfad. Der V4-Satz dient als Vergleich im gemischten Prozess. Der Mock verwendet für alle Wege die wirksame Operation vom Eingabeleser bis zum Span. Die beiden bestehenden Prüfungen zur Ursache `methode` führen die abweichenden Schreibweisen `post` und `Merge`. Zur Grenze gehört bei allen sechs Schreibwegen der Zustand der Eingabe beim Rücksprung an den Aufrufer (`SPEC-192` Nr. 10 a).

**Übernimmt** (Geber [`slice-v2-schreib-eingabe`](../done/slice-v2-schreib-eingabe.md), `AGENTS.md` §3.13): den Leser der Client-Bodies im schreibenden Satz nach `SPEC-175` Nr. 3 verdrahten und im Handbuch beschreiben. `SPEC-192` Nr. 5 und 10 e tragen die Aufruferpflichten. Die Modelloperation für jede Teiländerungsform ist `PATCH`.

**Übernimmt** (Geber [`slice-v2-funktionsimport`](../done/slice-v2-funktionsimport.md), `AGENTS.md` §3.13): An der Set-Suche liefern alle gültigen Methoden-Ressourcen-Paare auf den Namen eines deklarierten Funktionsimports `ODR-E6001`, ohne Body-Lesen oder Mutation (`SPEC-174` Nr. 7, `SPEC-192` Nr. 10 e). Ein echtes Set desselben Namens geht vor. Die eigene Ausführung von `upsert` ist Umfang von [`slice-v2-upsert`](../open/slice-v2-upsert.md).

**Übernimmt** (Geber [`slice-v2-datetimeoffset`](../done/slice-v2-datetimeoffset.md) §6 *Abnahmefälle*, `AGENTS.md` §3.13): den noch ausstehenden HTTP-Schreibnachweis für `LH-FA-17` f am Binary über Insert (`POST`), `PATCH`, direktes und getunneltes `MERGE`, `PUT` sowie `DELETE` mit Zeit-Schlüssel. Der Zeitwertvertrag (`SPEC-172` Nr. 9, `SPEC-173` Nr. 3, `SPEC-193` Nr. 3, `SPEC-129` Nr. 20) ist geliefert; Fänger T6 prüft seine tatsächliche Verdrahtung einschließlich Rücklesen und Snapshot/Restore sowie unveränderten Zustand bei abgewiesenen Zeitwerten.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Upsert — [`slice-v2-upsert`](../open/slice-v2-upsert.md).
- Verknüpfungen (Navigation im Body, `$links`) — [`slice-v2-links`](../open/slice-v2-links.md); bis dahin ergeben sie einen Fehler ohne Änderung.
- Aufzeichnen und Abspielen — [`slice-v2-schreib-replay`](../done/slice-v2-schreib-replay.md).
- Geschäftliche Schreibregeln und `sap:`-Durchsetzung, `$batch`, ETags für Version `2.0` und der Modus `hybrid` liegen außerhalb dieses Slice. `SPEC-192` Nr. 10 d und f legen die Wirkung im Mock fest. Das Sichtbarkeitsfenster ist Gegenstand von [`slice-v2-sichtbarkeitsfenster`](../open/slice-v2-sichtbarkeitsfenster.md).
- Fehlerobjekt in der V2-Form — [`slice-v2-fehlerobjekt`](../done/slice-v2-fehlerobjekt.md) in [welle-odata-v2](../done/welle-odata-v2.md), vor dem Trigger dieser Welle.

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

- [x] Der Mock erfüllt den V2-Schreibvertrag (`SPEC-192` Nr. 10 und `SPEC-194` Nr. 6, S4). M8 prüft die Statusmatrix und die Antwortform am Binary. `PATCH` und `MERGE` ändern allein die genannten Properties, `PUT` ersetzt, `DELETE` löscht. Jeder Fehler erhält Zustand und Revision. Die Set-Suche für deklarierte Funktionsimporte und die Rangfolge der Verstöße haben je Operation einen Fänger.
- [x] Rundlauf V2 am Binary: Import, Workspace, schreiben, zurücklesen, Reset; der DateTimeOffset-Schreibnachweis T6 führt die sechs HTTP-Aufrufwege mit beiden Darstellungsformaten sowie Fehler, Snapshot und Restore aus; ein Dienst der Version `4.0` verhält sich wie vorher (`LH-FA-17.a`).
- [x] Kapitel zu V2 im Handbuch und Kataloge: Operationen, Statuscodes, was der Mock nicht prüft, Teiländerung an einer unvollständigen Entity (`ODR-E6003`), geschriebene Kennwörter liegen unverändert im Entity-State und in Snapshots.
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
| `src/hexagon/services/mock` | update | wirksame Operation, Vorbedingungen, Wiederverwendung des Transaktionspfads und Wahl der Antwort durch den Satz (`SPEC-192` Nr. 10, `SPEC-194` Nr. 6) |
| `src/hexagon/ports/outbound`, `src/bootstrap` | update | unveränderliche Schreibangaben und Eingabeleser im Satz des V2-Dienstes (`SPEC-175` Nr. 3) |
| `src/adapters/driven/odata/urlparserv2`, `jsoncodecv2` | Bestand prüfen | die gelesene Ressource, die Client-Bodies und die V2-Antwortform tragen `SPEC-173` und `SPEC-172` |
| Rundlauf V2 und Referenzdienst V2 | update | Beleg am Binary (`LH-FA-07`, `LH-FA-09`) |
| `docs/user/benutzerhandbuch.md`, Kataloge der Spezifikation | update | Kapitel zu V2 |

**Umsetzung der Satzwahl.** Die Auswahl der Methode liegt im Mock vor der Verteilung auf Lesen und Schreiben. Das Feld `CodecSatz.Mutation` fasst die zusammengehörigen Regeln für Tunnel, Optionen, Vorbedingungen und Antwort als Wert zusammen. Der Nullwert trägt den Standardweg. Die Tests `TestSchreibwege`, `TestSchreibziele`, `TestSchreibzustand`, `TestSchreibportfehler`, `TestSchreibabbruch`, `TestSchreibbestaetigung` und `TestSchreibrevision` führen alle sechs Aufrufwege am selben Mock-Aufbau. `TestV2Mutationen`, `TestV2ZeitSchreiben` und `TestV2ZeitSchluesselSchreiben` prüfen den HTTP-Weg am Composition Root. `TestV2ZeitMillisekunden` erwartet bei einer ISO-Zeit ohne Zone Nullversatz nach `SPEC-172` Nr. 9 a und b in beiden Ausgabeformen. Der ungültige Kalendertag 31. Februar deckt den Zeitfehler im Body. `TestV2MutationenNebenV4` prüft den gemischten Dienst mit ETag und Prefer.

**Leser am Start** (`9456eea9`, Suche nach `NurLesend`): Satz und Bindung in `codec_satz.go`, `version.go`, `version_wahl_test.go`, `m3_wurzel_test.go`; im Mock `mock.go`, `schreiben.go`, `fakes_test.go`, `schreiben_ablauf_test.go`, `schreiben_zweige_test.go`, `telemetrie_ablauf_test.go`. Auch `baselineimport/satz_test.go`, `hybrid/policy/entscheide_test.go` und `urlparserv2/einhaengung_test.go` prüfen. Den Lieferstand im Absatz zur Satzwahl (`SPEC-175` Nr. 3), Handbuch §Methoden und Katalog zu `ODR-E6006` nachziehen. Eigene V2-Testdateien halten die Rundläufe getrennt.

**Zusage · Fänger** (geplant, `AGENTS.md` §3.15). Die Operationen sind Insert, Ersetzen, Löschen und Teiländerung über `PATCH`, `MERGE` oder `POST` mit Tunnel. Jede Tabelle iteriert über die jeweils genannten Achsen.

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| M1 | Satzwahl je Dienst, wirksames Verb und Tunnel (`SPEC-175` Nr. 3, `SPEC-192` Nr. 10 a) | V2 und V4 im selben Prozess. Schleife über Verben und Schreibweisen von Header-Name und -Wert, Raster T1 unten. Fake zählt bei Abweisung Body, Workspace, Transaktion. Rote Probe: `TestTunnel`. | Tunnelwert PATCH statt MERGE annehmen | andere |
| M2 | Entschiedene Ressourcen, Query-Optionen und Vorbedingungen (`SPEC-192` Nr. 10 b–d) | Matrix aus Ressourcentyp, Query und Vorbedingung, Fänger T2. Vor Fehlern Workspace und Leser ungerufen. Rote Probe: `TestSchreiboptionen`. | Top übergehen | andere |
| M3 | Funktionsimport-Abweisung am Modell, Set hat Vorrang (`SPEC-174` Nr. 7, `SPEC-192` Nr. 10 e) | Fake-Metadaten: unbekannt, nur Funktionsimport, nur Set, gleicher Name in beiden, je gültigem Paar. Zählt Coverage, Entity- und Body-Zugriffe. Rote Probe: `TestSchreibziele`. | Import vor vorhandenem Set wählen | andere |
| M4 | Eingabeart und Aufruferpflichten, Typ, Schlüssel, Navigation und reservierter Wert (`SPEC-172` Nr. 8, `SPEC-192` Nr. 5 und 10 e, `SPEC-193` Nr. 1, 3) | Leser-Fake hält alle Argumente und Aufrufzahlen fest. Je Körperform und Art Fänger T3. Für `DELETE` Strom mit Lese- und Schließzähler. T6: ungültige Zeitwerte im Body an jedem Body-Leseweg, ungültiges Zeitliteral an jedem schlüsselgebundenen Weg; DELETE ohne Body-Lesen. Rote Probe: `TestSchreibziele`. | PUT als feste Eingabeart übergeben | andere |
| M5 | Existenz und Coverage bestimmen die Wirkung, beides ohne Änderung bei Fehler (`SPEC-193` Nr. 2, 3, 6 und 7) | Kreuzprodukt der vier wirksamen Operationen mit `complete`, `partial`, Tombstone sowie fehlend je Coverage-Zustand, einschließlich `STRICT_COVERAGE` an und aus. Zustand, Revision, Version, Coverage und zweiter Workspace vor und nach jedem Aufruf lesen. Rote Probe: `TestSchreibzustand`. | Löschung unmarkiert schreiben | andere |
| M6 | Gemeinsamer Transaktionspfad, Abbruch, Rollback und Fenster (`SPEC-192` Nr. 6 bis 8) | Je gültigem Aufrufweg: Kontextidentität und Fehler der erreichbaren Ports nach `SPEC-195` Nr. 11 zählen. Transaktions-Fake hält am jeweiligen Port aus Raster T4. Rote Probe: `TestSchreibbestaetigung`. | nach Advance ohne Darstellung bestätigen | andere |
| M7 | Bestätigter Zustand sichtbar, Reset, Wiederholung, keine Geschäftsregeln und kein CSRF (`SPEC-192` Nr. 10 f) | Rundlauf am Binary je Operation, GET und Collection vor und nach Mutation und Reset. Zwei Workspaces, künstliche Geschäftsregel und `X-CSRF-Token` als Kontrollfälle. T6: gültige versetzte Zeitwerte über die fünf Body-Lesewege und Zeit-Schlüssel bei DELETE; nach jedem schreibenden Zeitwert-Aufruf Rücklesen, Snapshot und Restore, nach DELETE Tombstone und Restore eines zuvor gesicherten Zeitwerts; Fehlerzustand und Revision zurücklesen. Rote Probe: `TestSchreibzustand`. | CSRF bei Insert verlangen | andere |
| M8 | Statusmatrix S4, V2-Antwortform, Fehler und deterministische Header (`SPEC-194` Nr. 1, 5 und 6, T5) | Binary mit sechs Aufrufwegen. Für jeden Status, Body und Header prüfen und eine Mutation des Status rot sehen. `POST` prüft die V2-Entity und `Location` gleich `__metadata.uri` bei abweichendem `Host` und konfiguriertem `PUBLIC_BASE_URL`. Die fünf übrigen Wege prüfen null Bodybytes und fehlendes `Content-Type` und `Location`, auch für `200`. Alle sechs prüfen `DataServiceVersion: 2.0` und das Fehlen von `ETag`, `Preference-Applied` und `OData-EntityId` je `Prefer`-Fall. S24 bis S26 mit Fake einschließlich Fehler und Rollback. Rote Probe: `TestSchreibwege`. | Prefer im MERGE-Satz auswerten | andere |
| M9 | Telemetrie meldet `patch` für jeden Weg der Teiländerung (`SPEC-290` Nr. 4 d) | Span-Fake hält Attribute fest; Schleife über `PATCH`, direktes und getunneltes `MERGE` mit Verstoß vor bzw. nach Beginn. Rote Probe: `TestSchreibziele`. | Span immer als put melden | andere |
| M10 | Record, Replay und V4 übernehmen keine V2-Schreibregel (`SPEC-170` Nr. 6, `SPEC-175` Nr. 5 und `SPEC-192` Nr. 10) | Bestehende Belege des Replay-Slice auf Pfad, Methode, Vary-Header und Status. V4-CRUD, `Prefer`, ETags und ein V4-`POST` mit V2-Methoden-Header am Binary. Rote Probe: `TestSchreibsatzJeDienst`. | Tunnel im Standardsatz aktivieren | andere |
| M11 | Vor Workspace gilt die Reihenfolge aus 192/10 | T2 je Fehlerpaar, alle Portzähler und Code Rote Probe: `TestSchreiboptionen`. | Filter neben Select durchlassen | andere |
| M12 | DELETE liest keinen Body | T3 mit unlesbarem Strom und Zähler Rote Probe: `TestSchreibziele`. | DELETE durch den Leser führen | andere |
| M13 | Stern prüft Existenz in der Mutation | M5 mit und ohne Stern je Zustand, auch beim Tunnel Rote Probe: `TestSchreibzustand`. | Tag statt Stern akzeptieren | andere |
| M14 | Insert gibt 201 | T5 mit allen Prefer-Formen Rote Probe: `TestSchreibwege`. | 204 statt 201 senden | andere |
| M15 | PATCH gibt 200 | T5 je Headerform Rote Probe: `TestSchreibwege`. | 204 statt 200 senden | andere |
| M16 | Direktes MERGE gibt 200 | T5 je Headerform Rote Probe: `TestSchreibwege`. | 204 statt 200 senden | andere |
| M17 | Tunnel gibt 200 | T5 je Headerform Rote Probe: `TestSchreibwege`. | 201 statt 200 senden | andere |
| M18 | PUT gibt 204 | T5 je Setform Rote Probe: `TestSchreibwege`. | 200 statt 204 senden | andere |
| M19 | DELETE gibt 200 | T5 je Headerform Rote Probe: `TestSchreibwege`. | 204 statt 200 senden | andere |
| M20 | Zeitidentität und Versatz bleiben erhalten | T6 je Weg und Ausgabeformat nach Restore Rote Probe: `TestV2ZeitSchreiben`. | Versatz vor der Bestätigung löschen | andere |

Wo der Vertrag mehrere Wege für dieselbe Operation nennt, läuft der Fänger über alle Wege, auch für den Zustand nach einem Fehler. Vorhandene Testhilfen im Mock halten einen Port an; im Implementer-Bericht stehen je Fenster die gesehene Mutation und ihr Ergebnis.

**Messbeleg am Produktstand `336feba0`.** Aus grüner Nullprobe meldet der Mutationslauf nach `SPEC-210` für M1 bis M20 je 1 von 1 Prozessen rot im benannten Fänger. Gesamt: 20 rot, 0 rot im restlichen Paket, 0 grün, 0 flatternd, 0 Übersetzungsfehler, 0 Abbrüche. M15 bis M17 treffen dieselbe normalisierte Statusstelle. Test und Lint liefen grün. `make gates` endete mit Exit 0, einschließlich der Race-Prüfung, des binären Rundlaufs und der Dokumentation.

**Getrennte Gegenproben.** Sieben weitere Proben liefen aus grüner Nullprobe je 1/1 rot im benannten Fänger. Gesamt mit der Tabelle: 27/27 rot, keine Paketfehlzuordnung. Eine Statusänderung an je genau einem Originalverb unterscheidet die drei Aufrufe trotz gemeinsamer Operation.

| Zusage | Veränderung am Prüfgegenstand | Roter Fänger |
|---|---|---|
| M6c, Zuordnung vor Transaktionsbeginn | zweites Workspace-Lesen durch erstes Ergebnis ersetzen | `TestSchreibzuordnung` |
| M6d, Kontext des Eingabeports | den Kontext des Aufrufs gegen einen leeren austauschen | `TestSchreibziele` |
| M12a, DELETE lässt Body stehen | ein Byte vor der Verzweigung lesen | `TestSchreibziele` |
| M15a, Verb PATCH | nur für dieses Verb 204 senden | `TestSchreibwege` |
| M16a, direktes MERGE | nur für dieses Verb 204 senden | `TestSchreibwege` |
| M17a, getunneltes MERGE | nur für diesen POST mit wirksamem PATCH 201 senden | `TestSchreibwege` |
| M20a, UTC-Identität | den nichtleeren Versatz bei Abweichung von +00:00 in den Schlüsseltext aufnehmen | `TestV2ZeitSchluesselSchreiben` |

**M6b — Revision beim Eintritt (Klasse nebenläufig).** `TestSchreibrevision` hält je Aufrufweg 32 echte Goroutinen an `Transaktion.WithWorkspaceTransaction` nach dem ersten Lesen an. Sechs Wege, 192 Aufrufe je Prozess. Der unmutierte Fänger war je Arm grün. Die Mutation setzt vor `Advance` die gelesene Revision auf den Wert vor der Transaktion. Jeder der 20 Prozesse ohne Detektor und jeder der 20 mit Detektor zeigte denselben Befund schon bei Insert: einmal 201, 31-mal `ODR-E9001`, Revision 1 statt 32. Rot mit Detektor 20/20 und ohne Detektor 20/20, je 1/1 Wiederholungen pro Prozess (`-test.count=1`). Rechnerlast (erstes Feld von `/proc/loadavg` zu Start und Ende jedes Laufs): ohne Detektor 13,01, mit Detektor 12,53. Wirkung am Revisionszähler. `TestSchreibkonkurrenz` zählt zusätzlich die Gewinner bei gleichem Schlüssel, `TestSchreibzuordnung` prüft Löschen und Reset nach der ersten Workspace-Lesung.

**Code-Review** · `2026-12-31-slice-v2-mutationen-review` meldet F-1 (MEDIUM) zu SPEC-192 Nr. 10 a. Die Änderung der Eingabe-Header nach erfolgreichem Schreiben blieb in R8 grün.

**F-1, Klasse „Fänger führt nur eine Form der Eingabe“.** Der Reviewbefund R8 betrifft die Eingabe nach einem erfolgreichen Dienstaufruf. `pruefeSchreibanfrage` kopiert vor dem Eintritt das Verb sowie die Zuordnung aller Header-Namen mitsamt den einzelnen Wertlisten. Die Probe vergleicht direkt nach Rückkehr Namen, Anzahl, Schreibweise, Positionen, Werte und den Unterschied zwischen einer nil-Liste und einer leeren Liste. Sie läuft auch an den Ablehnungen sowie in den parallelen Einzelaufrufen. `TestSchreibwege` führt sechs Aufrufwege mal fünf Formen von `Prefer`, `TestTunnel` die 32 Schreibweisen von MERGE am getunnelten Erfolg und `TestSchreiboptionen` Vorbedingungen ohne Zeile und mit Stern. Der Sensor legt die Änderung nach der Rückkehr aus `schreibe` und vor der Antwort des Mock fest. Die Achsen und Ergebnisse stehen bei M21.

| Zusage | Eingaben und Gegenproben | Fänger |
|---|---|---|
| M21a | R8: nach Erfolg einen fremden Schlüssel eintragen | `TestSchreibwege` |
| M21b | 6 Schreibwege × 9 Änderungen: ergänzen, entfernen, Liste ersetzen, Element überschreiben, Reihenfolge umkehren, Name umschreiben, Liste kürzen, nil durch leer ersetzen und leer durch nil | `TestSchreibwege` |
| M21c | Tunnelwert in der vorhandenen Liste normalisieren, gemischt geschriebenen Tunnelnamen löschen | `TestSchreibwege`, `TestTunnel` |
| M21d | Vorbedingungen `If-Match` und `If-None-Match` je für sich entfernen | `TestSchreiboptionen` |


**M21, Messung nach F-1 auf der Basis `e04fd0dd`.** Unverändert war das gesamte Mock-Paket grün. Jede Probe änderte nach erfolgreichem Port-Rückweg die vom Aufrufer übergebene Header-Map. Von 59 isolierten Änderungen traf jede den benannten Test in 1/1 Prozessen. `TestSchreibwege` fing 56/56 (R8 mit `X-Review`, das Produkt aus sechs Wegen und neun Änderungen und die Normalisierung in der vorhandenen Tunnelliste). `TestTunnel` fing 1/1 beim Löschen des gemischt geschriebenen Namens, `TestSchreiboptionen` 2/2 bei den Vorbedingungen. Keine Paketfehlzuordnung, keine grüne Probe, keine Übersetzungsfehler, kein Abbruch. `make gates` Exit 0 einschließlich Race und `docs-check` mit null Befunden.

**Verifikation** · `2026-12-31-slice-v2-mutationen-verifikation` prüft die Lieferpunkte und M21 einschließlich der mittleren Position einer dreielementigen Wertliste.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): `slice-v2-schreib-eingabe` liegt in `done/`, der Vertrag einschließlich der Statuswahl S4 (§6) liegt auf `main` und die Randformen haben ihren Vertragsort. Der Planner setzt die Marke vor dem ersten Code-Commit.

**Startprüfung** (Planner, 2026-12-30) auf `9456eea9` vor Code. Eingabeleser in `done/`, S4 nach `SPEC-194` Nr. 6 und Raster T1–T6 liegen vor. Messung über die Summe der Einfügungen und Löschungen aus `git diff --numstat 9456eea9..<letzter Commit des Slice>` auf den Blockpfaden einschließlich Tests. Ansatz für Satz, Auswahl, Vorbedingungen, Set-Suche und Antwort zusammen 700 Produktzeilen, zwei Fakes für Eingabe und Portzählung. M6 trägt die Sperrfenster. Berechnung nach `SPEC-128` Nr. 1.

~~~groessenmarke
basis: 9456eea91c02c619acbc007bf73aa6f68b174f0c
pfad: src/hexagon/ports/outbound/codec_satz.go
pfad: src/bootstrap/v2_ursache_test.go
pfad: src/bootstrap/version.go
pfad: src/bootstrap/version_wahl_test.go
pfad: src/bootstrap/m3_wurzel_test.go
pfad: src/hexagon/services/mock/mock.go
pfad: src/hexagon/services/mock/schreiben.go
pfad: src/hexagon/services/mock/schreiben_antwort.go
pfad: src/hexagon/services/mock/schreiben_v2.go
pfad: src/hexagon/services/mock/schreiben_v2_test.go
pfad: src/hexagon/services/mock/schreiben_ablauf_test.go
pfad: src/hexagon/services/mock/schreiben_zweige_test.go
pfad: src/hexagon/services/mock/schreiben_antwort_test.go
pfad: src/hexagon/services/mock/fakes_test.go
pfad: src/hexagon/services/mock/fakes_schreiben_test.go
pfad: src/hexagon/services/mock/telemetrie_ablauf_test.go
pfad: src/hexagon/services/mock/telemetrie_mutation_test.go
pfad: src/hexagon/services/mock/zustand_schreiben.go
pfad: src/adapters/driven/odata/urlparserv2/einhaengung_test.go
pfad: src/hexagon/services/baselineimport/satz_test.go
pfad: src/hexagon/services/hybrid/policy/entscheide_test.go
pfad: tests/integration/v2_rundlauf_test.go
pfad: tests/integration/v2_mutationen_test.go
pfad: tests/integration/v2_mutationen_zeit_test.go
produktcode: 700
fakes: 2
schaetzung: 2705
marke: 3700
schnitt-grund: Insert und DELETE teilen mit PATCH, MERGE und PUT die Aktivierung des Schreibsatzes. Schon POST entscheidet zwischen Insert und getunnelter Teiländerung vor dem Workspace. DELETE teilt die Sternprüfung mit PATCH und PUT. Der vorab geprüfte Schnitt Insert und DELETE zuerst, danach Teiländerung und PUT, scheitert an diesen gemeinsamen Regeln. Ein erstes Paar bräuchte eine zusätzliche zeitweilige Verbauswahl samt Fehlervertrag im selben Satz. Eingabeleser und Replay sind bereits eigenständig geliefert.
~~~

**Messpunkt:** Am 31.12.2026 gegen Basis `9456eea9`, Produktstand `336feba0`, 12 getroffene Blockpfade: 1008 Einfügungen + 32 Löschungen = 1040 bei Marke 3700. Der gemeinsame Transaktionspfad trägt die sechs Wege. Der zusätzliche Satz umfasst die V2-Prüfungen samt Wahl der Antwort.

**Kollisionen:** Der offene Plan `slice-expand-ausfuehrung` misst den ganzen Mock und Bootstrap. Der Block benennt die einzelnen Dateien. SAP-Annotationen und Zeitscheiben berühren `mock.go` und `fakes_test.go`. SAP-Annotationen und Zeitscheiben teilen auch `codec_satz.go`, `version.go` und `version_wahl_test.go`. Fremdoptionen teilt die beiden Bootstrap-Dateien. Bei Integration die dienstbezogenen Optionen zusammenführen und M1 sowie M10 erneut prüfen. Neue Messpfade vor dem jeweiligen Commit ergänzen.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): ein selbständig lieferbarer Teil mit eigenem Mechanismus tritt vor dem Code hervor. Beim Handoff alle Pfade gemeinsam messen und jede Überschreitung begründen.
- `in-progress` → `open` (blockiert): eine Randform ohne Ort.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

DoD vollständig, Review und Verifikation ohne offenes HIGH oder MEDIUM, `make gates` grün, und die Closure-Notiz mit Lerneintrag liegt in §7.

## 6. Risiken und offene Punkte

- **F-1, Alias auf eine Wertliste** — **Ausgang:** entfallen. entschieden durch `SPEC-192` Nr. 10 a. Eine flache Kopie teilte das geänderte Element mit dem Orakel. Der Vorherwert in `pruefeSchreibanfrage` hat je Schlüssel eine eigene Wertliste. Die Probe beobachtet den vom Aufrufer sichtbaren Wert beim Rücksprung. `Anfrage` läuft als Wert über den Port, die Normalisierung des Verbs bleibt lokal; den wirksamen Weg fangen Leserart, Span und Revision.


- **Zeitgrenze der Nullprobe** — **Ausgang:** weiter offen (`BEO-REPO/nullprobe-grenze-unter-der-paketlaufzeit`). Werkzeugbefund an den Planner. Der Ausgang des gesamten Mock-Pakets mit Detektor erreicht bei `TestPagingNew` die Zweiminutengrenze der Nullprobe (`SPEC-210`). Auch `n_detektor=0` löst sie für die Klasse nebenläufig aus. Die Messung M6b läuft daher gezielt in einzelnen Testprozessen unter derselben CPU-, Speicher- und Netzgrenze, beide Arme mit unverändertem Fänger. Die volle Race-Prüfung ist grün.


- **ISO ohne Zone** — **Ausgang:** entfallen. entschieden durch `SPEC-172` Nr. 9 a und b. Die fehlende Zone ist Nullversatz. Bei ungültigem Kalendertag oder Versatz gilt für die Eingabe `ODR-E6007` (`SPEC-172` Nr. 8).


- **Alte Methodenproben** — **Ausgang:** entfallen. entschieden durch `SPEC-192` Nr. 10 a. Die beiden zusätzlichen Messpfade `v2_ursache_test.go` und `v2_rundlauf_test.go` fangen den Fehler für abweichende Verbschreibweise weiter. Die Erfolgsmatrix der gültigen Verben misst `TestV2Mutationen` je Operation und Vorliebe.


Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- **Gemeinsame Pfade** — **Ausgang:** entfallen für die Größenmessung durch die Einzelpfade, gemessen in §4. Beim Zusammenführen die dort genannten gemeinsamen Pfade auf Konflikte prüfen.
- **Abnahme-Sendung DateTimeOffset** — **Ausgang:** entfallen. belegt durch `TestV2ZeitSchreiben`, `TestV2ZeitMillisekunden` und `TestV2ZeitSchluesselSchreiben` (Geber [`slice-v2-datetimeoffset`](../done/slice-v2-datetimeoffset.md) §6, `LH-FA-17` f). T6 führt je V2-Dienst mit Einstellung `sap` bzw. `iso8601` jeden Body-Leseweg mit den zulässigen SAP- und ISO-Eingabeformen (bei Submillisekunden ISO) und einem vom Vergleichszeitwert verschiedenen Versatz aus; Rücklesen prüft Zeitpunkt und Versatz in der gewählten Ausgabeform, der nach dem Schreiben erzeugte Snapshot und ein Restore nach einer weiteren Zustandsänderung erhalten beide Angaben. Zeit-Schlüssel-Lookups der schlüsselgebundenen Wege verwenden denselben UTC-Zeitpunkt mit anderem Versatz sowie die gelieferte Adresse; der Insert prüft die Zeit-Schlüsseladresse mit `Location`. Bei DELETE bleibt der Body ungelesen, der Tombstone ist sichtbar und Restore stellt den zuvor gesicherten Zeitwert her. Jeder Body-Leseweg mit ungültigem Zeitwert/Versatz endet mit `ODR-E6007`, jede schlüsselgebundene Operation mit ungültigem Zeitliteral/Versatz mit `ODR-E6005`; nach jeder Abweisung werden Zustand und Revision unverändert nachgelesen. `Edm.DateTime` und V4 sind Vergleichsfälle. Fänger M4, M5, M7 und M8; Mutationen: am Body-/Stateweg den Versatz verlieren, bei einem URL-Zeit-Schlüssel die UTC-Identität verlassen oder fehlerhaften Zeitwert zur Mutation durchlassen.

- **S4, Statuswahl je Operation einschließlich MDF-Randform** — **Ausgang:** entfallen. entschieden (Owner, `SPEC-194` Nr. 6). `POST` liefert `201` mit V2-Entity und `Location`. `PATCH`, direktes und getunneltes `MERGE` sowie `DELETE` liefern `200` ohne Body. `PUT` liefert `204` ohne Body. Eine passende Aufzeichnung ist Voraussetzung für eine künftige MDF-Ausnahme. Ein Client mit festem Statuserwartungswert kann eine erfolgreich bestätigte Mutation als Fehlschlag behandeln, wenn der Upstream in demselben Fall anders antwortet. Record und Replay behalten dessen Statuscodes (`SPEC-170` Nr. 6).
- **S10, Methode und Vorbedingungen** — **Ausgang:** entfallen. entschieden (Architect, `SPEC-175` Nr. 3, `SPEC-192` Nr. 10, `SPEC-194` Nr. 6). Der Satz des Dienstes trägt die Angaben, die wirksame Schreiboperation und der Client-Body-Leser bleiben die vier des Bestands. Eine Tag-Vorbedingung am V2-Dienst ergibt eine Abweisung vor der Änderung. [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) trägt die bestehende Satzwahl.
- **S5, S8, S11** — **Ausgang:** entfallen. entschieden (`SPEC-192` Nr. 10 c und f). Der Mock führt keine `sap:`-Schreibregeln aus, verwendet kein CSRF-Token und weist Sonderparameter wie `processInactiveEmployees` und `apiOptionProfileID` ab. `SPEC-173` Nr. 11 trägt die Behandlung von `sap-` und Parameter-Aliasen.
- **Teiländerung an einer unvollständigen Entity** — **Ausgang:** entfallen. entschieden (`SPEC-193` Nr. 2). Der Fall ergibt `ODR-E6003` und bleibt bis zum Nachweis des Fängers M5 in der DoD.
- **Fremde Geschäftsregeln und vom Dienst berechnete Felder** — **Ausgang:** entfallen. entschieden (`SPEC-192` Nr. 10 f und `SPEC-193` Nr. 1). Eine Entity des Mock lässt sich nach seiner generischen Regel löschen und ihr Schlüssel stammt beim Insert aus dem Body. Ein fremder Dienst kann die Mutation abweisen oder weitere Felder berechnen. Der Handbuch-Punkt der DoD trägt diese Folge.
- **Folge im Betrieb im Handbuch** (`BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch`) — **Ausgang:** entfallen. belegt im Handbuch unter Methoden und durch `TestV2Mutationen` (M7, M8).

**Raster Operation × Argumentart** (`AGENTS.md` §3.12 und 3.16). `192/10` bedeutet `SPEC-192` Nr. 10, `193/2` bedeutet `SPEC-193` Nr. 2. Die Fänger nennen die Zeilen aus §3.

| Operation | fehlender/leer/fremder Workspace | unbekanntes Set und Funktionsimport | fehlender, leerer, fremder oder falscher Schlüssel | Body fehlend, leer, falsch | Kontextabbruch oder Shutdown | Wiederholung |
|---|---|---|---|---|---|---|
| Insert | Zuordnung, Besitz und Existenz: `SPEC-195` Nr. 5 und 8 | `192/10 e`, M3 | im Body erforderlich, Typ/Wert nach `SPEC-172` Nr. 8 h; vorhandener Schlüssel `ODR-E6009`, `193/2` | `SPEC-180` Nr. 1 und 3, `SPEC-172` Nr. 8, M4 | `SPEC-192` Nr. 5–7, `SPEC-139` Nr. 11 d, M6 | vorhandener Schlüssel `ODR-E6009` nach `193/2` |
| Teiländerung (alle Wege) | `SPEC-195` Nr. 5 und 8 | `192/10 e`, M3 | URL nach `SPEC-196` Nr. 7 a; Body optional, abweichender Teil `ODR-E6007`, `SPEC-193` Nr. 1 | `SPEC-180` Nr. 1 und 3; `{}` gültig für `EingabePatch`, `SPEC-172` Nr. 8 a, h und `SPEC-193` Nr. 3 d | `SPEC-192` Nr. 5–7, `SPEC-139` Nr. 11 d, M6 | dieselbe Änderung auf neuem Zustand; beide Zähler nach `SPEC-193` Nr. 4 |
| Ersetzen | `SPEC-195` Nr. 5 und 8 | `192/10 e`, M3 | URL nach `SPEC-196` Nr. 7 a; Pflicht und Widerspruch nach `SPEC-172` Nr. 8 h und `SPEC-193` Nr. 1 | `SPEC-180` Nr. 1 und 3, fehlende Pflicht und nullbare Felder nach `SPEC-193` Nr. 3 c | `SPEC-192` Nr. 5–7, `SPEC-139` Nr. 11 d, M6 | erneut ersetzen, `193/2` und `SPEC-193` Nr. 4 |
| Löschen | `SPEC-195` Nr. 5 und 8 | `192/10 e`, M3 | URL nach `SPEC-196` Nr. 7 a; Body-Schlüssel ohne Wirkung (`SPEC-192` Nr. 5) | gilt nicht, Body ungelesen (`SPEC-192` Nr. 5) | `SPEC-192` Nr. 6 und 7, `SPEC-139` Nr. 11 d, M6 | Tombstone, `ODR-E6008` (`193/2`) |
| Lesen danach | `SPEC-195` Nr. 5 und 8 | `SPEC-196` Nr. 2, `SPEC-174` Nr. 7 | `SPEC-196` Nr. 7, einschließlich Tombstone | gilt nicht, Lesen ruft den Body-Leser nicht (`SPEC-195` Nr. 2) | `SPEC-195` Nr. 2 | gleiche Antwort bei gleichem Zustand (`SPEC-198`, `192/10 f`) |
| `reset` | fehlender Workspace: `SPEC-129` Nr. 10; ein Workspace eines anderen Service ist kein Argument dieser Operation | gilt nicht: der Dienst stellt die Baseline wieder her (`SPEC-129` Nr. 10) | gilt nicht: `reset` hat keinen Entity-Schlüssel | gilt nicht: `reset` ist eine Workspace-Operation (`SPEC-129` Nr. 10) | `SPEC-129` Nr. 10, 12 | `SPEC-129` Nr. 14: Inhalt der Baseline, neue Revision |

| Operation | `__metadata.uri` leer, fremd, abweichend oder fehlt | Methoden-Header | Vorbedingung | Query-Option | fremder Eintrag, Zustand nach Fehler |
|---|---|---|---|---|---|
| Insert | ohne Wirkung, `SPEC-172` Nr. 8 e | T1, `192/10 a, b` | T2, `192/10 d` | T2, `192/10 c` | fremder Workspace bleibt getrennt, doppelter Key `ODR-E6009`, `193/2`, `SPEC-192` Nr. 7 und 8 d |
| Teiländerung (alle Wege) | ohne Wirkung, `SPEC-172` Nr. 8 e | T1, `192/10 a, b` | T2, `192/10 d` | T2, `192/10 c` | `partial`, Tombstone und fehlend je Coverage, `193/2`; Trennung und Rollback `SPEC-192` Nr. 7 und 8 d |
| Ersetzen | ohne Wirkung, `SPEC-172` Nr. 8 e | T1, `192/10 a` | T2, `192/10 d` | T2, `192/10 c` | `partial` ersetzbar, Tombstone/fehlend nach `193/2`; Trennung und Rollback `SPEC-192` Nr. 7 und 8 d |
| Löschen | gilt nicht: Body ungelesen (`SPEC-192` Nr. 5) | T1, `192/10 a` | T2, `192/10 d` | T2, `192/10 c` | Tombstone/fehlend nach `193/2`; Trennung und Rollback `SPEC-192` Nr. 7 und 8 d |
| Lesen danach | gilt nicht: Body ungelesen (`SPEC-195` Nr. 2) | T1, `192/10 a` | ohne Wirkung, `192/10 d` | `SPEC-173` Nr. 4, 5, 11 | `SPEC-196` Nr. 7, `192/10 f` |
| `reset` | gilt nicht: Workspace-Operation | gilt nicht: Admin-Pfad (`SPEC-298` Nr. 3) | gilt nicht: Admin-Pfad (`SPEC-298` Nr. 3) | gilt nicht: Admin-Pfad (`SPEC-298` Nr. 3) | Grundzustand und Fehler nach `SPEC-129` Nr. 10 und 12 |

| Zusatzraster: jeder Fall beider Spaltenachsen | Entscheidung | Fänger |
|---|---|---|
| T1: V2 `GET`/`HEAD`/`POST`/`PATCH`/`MERGE`/`PUT`/`DELETE` und fremdes Verb jeweils auch in abweichender Verbschreibweise × Header fehlt, keine Zeile, genau `MERGE` in jeder ASCII-Schreibweise, leer, anderer Wert, Leerraum, Komma, zwei gleiche oder verschiedene Zeilen je Schreibweise, jeder der beiden anderen Namen, Kombination der Namen | `192/10 a` | M1, M9 |
| T2: jede Mutation × die vier Ressourcen, `$filter`, alle gelesenen Optionsarten aus (c), je Name Sonderoption, `If-Match` fehlt/ein Stern/leer/Tag/Liste/mehrfach, `If-None-Match` fehlt/gesetzt je Form; V2 und V4 | `192/10 b–d`, `SPEC-283` Nr. 1 für V4 | M2; Status und Code, Fälle mit und ohne Portaufruf |
| T2: je früherer Fehler × jeder späteren Fehlerklasse der Schritte (a)–(j); je konkurrierende Verstöße im selben Query-Schlüssel und in den beiden Vorbedingungs-Headern | `SPEC-195` Nr. 3, `SPEC-192` Nr. 2 und 10, `SPEC-173` Nr. 6 | M2, M3; beide Einzelverstöße und jedes Paar, beide Reihenfolgen, auch mit gleich geschriebenen Namen |
| T3: Insert, Teiländerung und Ersetzen × gültige Eingabe mit/ohne Hülle, leeres Objekt, fehlende und doppelte Property, falscher Property-Typ, fehlende/falsche Pflicht und Schlüssel, fehlender/falscher `Content-Type`, lesbare `__deferred`, jeder abgewiesene Navigationstyp, Body mit `__metadata.uri` in jeder Form, reservierter Text | `SPEC-172` Nr. 8, `SPEC-180` Nr. 6, `SPEC-192` Nr. 10 e und `SPEC-193` Nr. 1, 3 b | M4 und Rücklesen im Fehlerfall M5 |
| T4: V2-Workspace × Prüfen→Schreiben, Schreiben→Revision, Revision→Darstellung, Darstellung→Bestätigung, Workspace-Lesen→Transaktionsbeginn | `SPEC-192` Nr. 6–8, `SPEC-129` Nr. 11 b | M6. Haltepunkte an vorhandenen Fake-Ports `Entities.Get`, `Entities.Put`, `Workspaces.Advance`, Schreiber und `Workspaces.Get`. Wirkungs-Fänger zählen Gewinner, Zustand, Revision und Ausgabe am jeweiligen Fenster. |
| Modus × Aufrufweg | Mock `192/10`; Record und Replay `SPEC-170` Nr. 6, `SPEC-116` Nr. 5, `SPEC-121` Nr. 4; V2-Hybrid-Start `SPEC-175` Nr. 5 | M7, M10 |
| T5: Insert `POST` × Erfolg, Fehler, fehlendes, leeres oder gesetztes `Prefer` und abweichender `Host` | `201` mit V2-Entity und `Location`. Fehler nach `SPEC-136` Nr. 8. `SPEC-194` Nr. 6 | M8 |
| T5: `PATCH`, `MERGE` als Verb, `POST` mit `X-HTTP-Method: MERGE` und `DELETE` × Erfolg, Fehler, fehlendes, leeres oder gesetztes `Prefer` | Je `200` ohne Body. Fehler nach `SPEC-136` Nr. 8. `SPEC-194` Nr. 6 | M8 |
| T5: `PUT` × Erfolg, Fehler, fehlendes, leeres oder gesetztes `Prefer` sowie Set mit oder ohne zusätzliche SAP-Annotationen | `204` ohne Body für jedes Set. Fehler nach `SPEC-136` Nr. 8. `SPEC-194` Nr. 6 | M8 |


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

**Closure** (Planner, 2026-12-31). `TestV2Mutationen` belegt die Schreibwirkungen am Binary, T6 übernimmt die Zeitwerte aus `slice-v2-datetimeoffset`. `TestV2MutationenNebenV4` prüft die Trennung der Dienste. Die Vollgates auf `f76fa306` sind grün. Die zwölf Blockpfade ergeben gegen `9456eea9` auf `f004e894` mit Tests 1030 Einfügungen und 32 Löschungen, zusammen 1062 von 3700.

**Prüfrunden.** [Review](../../../reviews/2026-12-31-slice-v2-mutationen-review.md) F-1, Fix `f76fa306`, [Verifikation](../../../reviews/2026-12-31-slice-v2-mutationen-verifikation.md) PASS auf dem Fix, Bericht `f004e894`. HIGH und MEDIUM jeweils null offen.

**Lerneintrag (neuer Sensor).** M21 vergleicht auf allen sechs Erfolgswegen die Header mit einer unabhängigen Kopie jeder Wertliste. Die Änderung allein des mittleren Wertes bei unveränderten Randwerten macht `TestSchreibwege` rot. Die Klasse „Fänger führt nur eine Form der Eingabe“ steht unter `BEO-REPO/zustand-des-arguments-als-dimension`.

**Paarungen.** Die Zeitgrenze aus §6 steht unter `BEO-REPO/nullprobe-grenze-unter-der-paketlaufzeit`. Der Planner prüft bei der Integration die SAP-Überschneidungen aus §4 und wiederholt M1 und M10. Die nächste Welle-Closure prüft die Paarungen. Die beiden Belege gehören zu bestehenden Einträgen.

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

**Vorgelagert — offene Beobachtungen sichten:** Belege beim Start auf `9456eea9` gezählt. `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (9×), `BEO-REPO/antwort-des-owners-auf-weniger-faelle-als-der-vertrag-traegt` (3×) für S4, S5 und S8, `BEO-REPO/zustand-unveraendert-nach-fehler-ohne-ruecklesen` (1×) für den Fänger nach einem Fehler. Kein offener Eintrag verlangt vor diesem Slice einen eigenen Slice.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
