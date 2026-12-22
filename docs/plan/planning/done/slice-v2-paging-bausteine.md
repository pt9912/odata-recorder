# Slice slice-v2-paging-bausteine: `$skiptoken` lesen und `__next` schreiben, noch nicht verdrahtet

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-odata-v2-iam](../welle-odata-v2-iam.md), Punkt 3 des Auftrags, Teil 1.

**Bezug:** `LH-FA-17`, `LH-QA-02`, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-177` Nr. 1 bis 4 und 7 (Leser, Folge-Link, Schreiber, Token) · `SPEC-173` Nr. 4, 6, 10 e und 11 (`$skiptoken`, Menge der Optionen) · `SPEC-172` Nr. 6 b und 7 (Schreiben, Gegenstück) · `SPEC-168` (Folge-Link der Collection) · `SPEC-169` (Version `4.0` unverändert) · `SPEC-160` Nr. 8 (Einhängestelle) · `ARC-004`, `ARC-011`.
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie.

**Verantwortlich:** —

**Autor:** pt9912. **Datum:** 2026-12-01.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Der URL-Leser der Version `2.0` liest `$skiptoken` hinter einer Einhängestelle. Der Schreiber gibt einen Folge-Link als `__next` aus. Am V2-Mock des gestarteten Binary ergibt `$skiptoken` `ODR-E6006` (HTTP 501), Zeile B15. Die Länge des dekodierten Tokens zählt Unicode-Codepunkte (`SPEC-177` Nr. 1 a). Der Grenztest des Tokens greift über `export_test.go` auf dessen Prüfung zu. Der öffentliche Leser prüft die Token- und Query-Grenzen gemeinsam mit der Einhängestelle. Er bewahrt den Vorrang eines ungültigen Werts vor einer unverträglichen Optionskombination.

Der Leser behält mit `WithBlaettern` die V2-Bytegrenze für die ganze rohe Query (`SPEC-173` Nr. 10 e). Eine Wiederholung des Schreibaufrufs liefert dieselben Body-Bytes und denselben Darstellungskopf (`SPEC-168` Nr. 9).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Seitengröße, Konfiguration, Mock-Dienst, Handbuch — [`slice-v2-paging`](../in-progress/slice-v2-paging.md) (dessen §1 nimmt sie an). Dort wird auch die Folge-Link-Länge an der Query-Grenze behandelt (F-8, §6).
- Serverseitiges Blättern für Version `4.0` — Out-of-Scope der Welle.
- Das Folgen von `__next` beim Import — geliefert (`SPEC-175` Nr. 4).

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

- [x] URL-Leser: mit der Einhängestelle liest er `$skiptoken` nach dem Vertrag und weist ungültige Werte ab, ohne sie wie heute (`LH-RB-01`).
- [x] Schreiber: `__next` in der Collection nach dem Vertrag; der Leser der Antworten liest ihn als Folge-Link zurück; Version `4.0` unverändert.
- [x] `make gates` grün auf `e8a40d81`.
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Registerbelege in §7 benannt. Das Register wird durch den Integrationsschritt nachgezogen (Parallelbetrieb Nr. 4).
- [x] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [x] Die Paarungen für diesen Slice sind in §7 benannt. Die Prüfung im Wellenbetrieb trägt die nächste Welle-Closure.

## 3. Plan (vor Code)

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8,
nicht die Antwort: Pfad-Berührung ist nicht hinreichend, und eine
Aussagen-Berührung steht hier gar nicht.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/hexagon/model` | update | Token im Query-AST, Folge-Link der Collection-Antwort |
| `src/adapters/driven/odata/urlparserv2` | update | Einhängestelle und `$skiptoken` |
| `src/adapters/driven/odata/jsoncodecv2` | update | `__next` schreiben |
| `src/adapters/driven/odata/jsoncodec` | update | nur, falls der Vertrag dort eine Abweisung des Feldes verlangt |
| Tests der Pakete | neu / update | Externe Tests für Leser und Schreiber. `export_test.go` macht allein die Token-Prüfung für B1 erreichbar. `TestBlaetternVertraeglichkeit` und `TestBlaetternRang` führen die fünf unverträglichen Paare. `TestBlaetternTokenLaenge` führt die öffentliche Einhängestelle. |
| `tests/e2e/stufe_mock_test.go` | update | $skiptoken am gestarteten V2-Mock nach `SPEC-173` Nr. 11, B15 |

**Zusage · Fänger** (`AGENTS.md` §3.15; je Zeile eine Mutation, vom Implementer rot gesehen; Ort in Klammern):

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| B1 | `$skiptoken`: 1 bis 16384 Unicode-Codepunkte nach dem Dekodieren. Längenfehler gehen Alphabetfehlern vor (`SPEC-177` Nr. 1 a). Die rohe V2-Query ist auf 32768 Byte begrenzt (`SPEC-173` Nr. 10 e). | `TestBlaetternTokenAlphabet`, `TestPruefeTokenGrenze`, `TestBlaetternTokenLaenge` und `TestBlaetternQueryGrenze` mit unterschiedlichen Blätteroptionen | Alphabet zu weit (`=`, `+`, `/`), Grenze 16385, Bytes statt Codepunkte, Alphabet vor Länge, Bytegrenze 32767 | andere |
| B2 | `paging`: genau drei Werte, alles andere `wert` (Nr. 1 b) | `TestBlaetternPaging`, `TestBlaetternFremdeModi` | Vergleich ohne Beachtung der Schreibweise, Leerraum entfernen, vierten Modus annehmen | andere |
| B3 | `customPageSize`: 1 und 1000 gehen; 0, 1001, `-1`, `01`, `1.0`, `+5`, `1e3`, leer sind `wert` (Nr. 1 c) | `TestBlaetternGroesse` | Obergrenze 1001; führende Null oder Leerraum zugelassen | andere |
| B4 | Doppelte Option je Name: `option_doppelt` (Nr. 1 d) | `TestBlaetternDoppelt` | zweiter Wert gilt still | andere |
| B5 | Verträglichkeit: `snapshot` mit `$top`/`$skip`, `cursor` mit `$orderby`/`$top`/`$skip` sind `option`, Ort die spätere (Nr. 1 e) | `TestBlaetternVertraeglichkeit` | Ort die frühere | andere |
| B6 | `ungueltig` geht `option` voraus (Nr. 1 e, `SPEC-173` Nr. 6) | `TestBlaetternRang`, fünf Paare in beiden Reihenfolgen, Fehler an einem Paarende oder jeder Stellung eines zusätzlichen Verstoßes | vor der Prüfung eines späteren Optionsfehlers abbrechen | andere |
| B7 | Der Leser übernimmt formgültige Tokens unverändert (`SPEC-177` Nr. 1 a). Gültigkeit für den Mock und Position im aktuellen Bestand folgen Nr. 4 und 7 c. | `TestBlaetternDeutetNichtToken` | Leser dekodiert das Token | andere |
| B8 | `urlparser` (Version 4) unverändert: `$skiptoken` ist `option_nicht_unterstuetzt`, `paging` in `Sonstige` (Nr. 1) | `TestBlaetternNichtGelesen` | Leser der Version 4 liest `$skiptoken` | andere |
| B9 | Leer schreibt kein `__next`. Ein nichtleerer Folge-Link beginnt mit `Wurzel/Set?`, hat gültiges UTF-8 und kein Zeichen unter U+0020. Ein Verstoß ergibt `ErrUngueltig` (Nr. 3). | `TestFolgeLinkLeer`, `TestFolgeLinkSetUndWurzel`, `TestFolgeLinkAbgewiesen` | Host nicht geprüft | andere |
| B10 | `"__next"` steht als letztes Mitglied hinter `results` und vor nichts (Nr. 3, `SPEC-172` Nr. 6 b) | `TestFolgeLinkAusgabe` | `__next` vor `__count` | andere |
| B11 | Rundlauf Schreiber, Leser (`SPEC-172` Nr. 7) | `TestRundlaufFolgeLink` | Leser kürzt den Link | andere |
| B12 | Schreiber der Version 4 lehnt einen Folge-Link ab (Nr. 3) | `TestFolgeLinkAbgelehnt` | Version 4 schreibt `__next` | andere |
| B13 | `$skiptoken` fehlend setzt nichts; leer und nur Leerraum sind `wert` (Nr. 1 a) | `TestBlaetternTokenFehlt` | leerer Wert als nicht gesetzt | andere |
| B14 | `$skiptoken` zugleich mit `paging` ist lesbar, der Mock prüft die Übereinstimmung (Nr. 1 e) | `TestBlaetternVerbindung` | Verbindung als `option` abgewiesen | andere |
| B15 | Einhängestelle: ohne `WithBlaettern` bleibt `$skiptoken` `option`, `paging` und `customPageSize` bleiben in `Sonstige`; mit ihr gelesen (`SPEC-173` Nr. 11); das Binary weist `$skiptoken` mit `ODR-E6006` ab | `TestEinhaengungBlaettern` je Name mit und ohne Einhängestelle; `TestE2EMock/V2_ohne_Blättern` vergleicht die HTTP-Antwort mit und ohne `$skiptoken` | Einhängestelle fest eingeschaltet oder im Composition Root gesetzt | andere |
| B16 | Link schreiben: `ctx` beendet und Fehler von `dst` wie ohne Link (`SPEC-168` Nr. 1, 6) | `TestFolgeLinkVertrag` | Link vor der Prüfung von `ctx` geschrieben | andere |
| B17 | Link schreiben: Wiederholung ergibt gleiche Bytes und gleiche `Darstellung` (`SPEC-168` Nr. 9) | `TestFolgeLinkWiederholung`, direkt und nach einem anderen Link am selben Schreiber sowie an einem zweiten Schreiber | Zähler an den ausgegebenen Link oder den Darstellungskopf hängen | andere |

**Mutationsnachweis, Implementer, 2026-12-16.** Die Übergabe meldet 63 rote Leser- und Schreiber-Mutationen auf `01d88dc8`. Die Einzelprotokolle dieses Laufs liegen nicht im Worktree. Die Tabelle nennt die Fänger der Zusagen.

**Fixrunde nach dem [Review-Bericht](../../../reviews/2026-12-16-slice-v2-paging-bausteine-review.md).** F-1 prüft die fünf unverträglichen Paare in beiden Reihenfolgen an je drei Positionen eines weiteren Fehlers. Pro Stellung gibt es elf Fälle zu Optionsname, Kodierung und Werten, zwei weitere Kompatibilitätsfehler und zwei Duplikate (450 Fälle). F-2 prüft den öffentlichen Parser mit 8192 Byte Rohquery und in einer temporären Integration mit `slice-v2-filter-in` mit 32768 Byte Rohquery. F-3 führt 25 dekodierte Leerraumzeichen an jeder Stelle aller drei Moduswörter und je beider Grenzen der Ziffernlänge von 1 bis 1000 (575 Fälle für `paging`, 575 für `customPageSize`). Die 16 ASCII-Schreibweisen von `auto` ergeben `wert`. F-4 bis F-7 korrigieren Raster, Vertragsnachweis, Port-Signatur und Gate-Stand. F-8 steht im Anschlussplan.

| Befund | Mutation | Roter Fänger |
|---|---|---|
| F-1 | Nach `snapshot` und `$skip` vor einem späteren ungültigen Wert abbrechen | `TestBlaetternRang` |
| F-2 | Nur mit `WithBlaettern` auf 8192 Byte begrenzen. Token-Längenfehler in `wert` umsetzen. | `TestBlaetternTokenLaenge` in der temporären Integration |
| F-3 | Vertikaltab am Anfang von `paging` entfernen. Modus `AuTo` annehmen. Form-Feed nach `customPageSize` entfernen. | `TestBlaetternPaging`, `TestBlaetternGroesse` |

Fokusläufe des Lesers getrennt und in der temporären Integration mit `f24d553e` grün. Vier von vier Mutationen im Paging-Zweig und zwei von zwei in der temporären Integration rot im benannten Fänger, je ein Prozess ohne Detektor. Hostlast 7,27 bis 7,51 bei vier Container-CPUs, gemessen durch `SPEC-210`. `blaettern_test.go`, Spezifikation und beide Slice-Pläne auf Rohbytes gegengelesen.

**Nachzug der Verifier-Befunde.** Die Rohquery-Grenze prüft `TestBlaetternQueryGrenze` an 32767, 32768 und 32769 Byte, mit fünf Vorspannen für Blätteroptionen sowie ASCII, Prozentkodierung und UTF-8 als Füllwert (45 Fälle). `TestBlaetternRang` prüft je unverträglichem Paar, Reihenfolge und Stellung 22 ungültige dritte Optionen, zwei weitere Kompatibilitätsfehler und zwei Duplikate (780 Fälle). Weitere 60 Fälle setzen einen leeren, ungültig kodierten oder grammatisch ungültigen Wert an ein Ende des Paars. `TestBlaetternGroesse` führt 25 Leerraumzeichen an jeder Stelle aller 1000 gültigen Größen (97325 Fälle). `TestBlaetternFremdeModi` prüft Folgen bis Länge zwei über 64 ASCII-Symbolen sowie alle Schreibweisen von `auto` und `legacy` (4241 Fälle). `TestFolgeLinkWiederholung` vergleicht auch die beiden Felder des Darstellungskopfs.

| Befund | Rote Mutationen des Implementers | Fänger |
|---|---|---|
| F-1, B6 | Nach einem Konflikt eine leere Auswahl oder eine ungültige Ordnung übergehen; bei ungültigem `$skip` des Paars `option` vorziehen | `TestBlaetternRang` |
| F-2, B1 | Bei aktiver Einhängestelle 32768 rohe Bytes abweisen | `TestBlaetternQueryGrenze` |
| F-3, B2 und B3 | `legacy` oder `qZ` als Modus annehmen; Leerraum innerhalb `42` oder `76` entfernen | `TestBlaetternFremdeModi`, `TestBlaetternGroesse` |
| B17 | `Content-Type` oder Versionswert beim zweiten Schreibaufruf ändern | `TestFolgeLinkWiederholung` |

Zehn von zehn Mutationen waren im vorgesehenen Test rot, je ein Prozess ohne Detektor. Hostlast 7,16 bis 7,54, gemessen durch `SPEC-210` bei vier Container-CPUs. `blaettern_test.go`, `schreiber_folge_test.go` und der Slice-Plan wurden auf Rohbytes gegengelesen.

| Zusage | Mutation | Roter Test |
|---|---|---|
| B1 | Bytes statt Codepunkte zählen | `TestPruefeTokenGrenze` |
| B1 | Alphabet vor Länge prüfen | `TestPruefeTokenGrenze` |
| B15 | Einhängestelle im Leser fest einschalten | `TestEinhaengungBlaettern` |
| B15 | `WithBlaettern` im Composition Root setzen | `TestE2EMock/V2_ohne_Blättern`. Die Anfrage mit Token meldet HTTP 404 `ODR-E7001`. Der Fänger erwartet HTTP 501 `ODR-E6006`. |
| B17 | Aufrufzähler an den Link hängen | `TestFolgeLinkWiederholung` |

Vier Mutationen im Werkzeug `SPEC-210`, je ein roter Prozess ohne Detektor. Beobachtete Hostlast 6,71 bis 6,81 bei vier Container-CPUs, gemessen durch den Mutationslauf. Dazu die Mutationsprobe am gebauten Binary in einem separaten Docker-Container. `make test-integration` meldet auf dem Slice alle elf Stufen grün, einschließlich der Kontrolle von B15.

Der erste vollständige Lauf mit Systemd- und Builder-Limits war bis auf `make lint` grün. `testpackage` verlangt den externen Grenztest und `gochecknoglobals` die lokale Verträglichkeitstabelle. Der Testzugang in `export_test.go` ist auf die Token-Prüfung begrenzt.

**Leser des geänderten Verhaltens** (gesucht am Start, 2026-12-03, `grep` nach `skiptoken` unter `src/`, `tests/`, `tools/`, `harness/vertraege/`, `docs/user/`; Treffer außerhalb des Blocks, die der Implementer prüft und bei Änderung als Pfad nachträgt: `src/bootstrap/v2_ursache_test.go` (Ursache `$skiptoken` am V2-Dienst), `src/hexagon/ports/outbound/outboundtest/odata_codec_v2_huelle.go` und `odata_codec_v2_entity.go`/`odata_codec_v2_lesen.go` (Suite des Ports: `__next` im Leser; ein Schreiber mit Link ist dort kein Fall), `src/hexagon/services/baselineimport/` und `record/capture/parameter_test.go` (Version 4, unverändert); in `docs/user/` kein Treffer): `urlparserv2/query.go`, `urlparserv2/query_test.go`, `urlparserv2/orakel_test.go` (`$skiptoken=x` als `option`), `urlparserv2/helfer_test.go` (Liste der Optionen außerhalb); die Aufrufer von `SchreibeCollection` und die Fakes des Schreibers.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): [welle-odata-v2](../done/welle-odata-v2.md) und [`slice-metadata-xml-typen`](../done/slice-metadata-xml-typen.md) (Trigger der [Welle](../welle-odata-v2-iam.md)) liegen in `done/`, W1 ist beantwortet ([`slice-v2-filter-funktionen-modell`](../done/slice-v2-filter-funktionen-modell.md) §6) und der Vertrag samt Form des Tokens liegt auf `main`.

**Marke und Schnitt** (Planner, Start 2026-12-03, [SPEC-128](../../../../harness/vertraege/SPEC-128-groessenmarke.md) Nr. 1): 17 Zeilen `andere` (B1 bis B17), keine `nebenläufig` (Leser und Schreiber bleiben zustandslos), `fakes` 0, `produktcode` 280 (Typ `Blaettern` und Feld des Folge-Links im Modell rund 45, Leser der drei Optionen mit Verträglichkeit rund 130, Einhängestelle `WithBlaettern` rund 15, `__next` im Schreiber der Version 2 rund 40, Prüfung des Links rund 35, Abweisung im Schreiber der Version 4 rund 15); Schätzung 1640, Marke 2300; keine Schnittfrage, kein Schnitt. Basis `d91cc5d1` (reiner Move-Commit; der Zweig entsteht nach dem Start-Commit). Metrik: Summe aus Einfügungen und Löschungen von `git diff --numstat d91cc5d1..<letzter Commit des Slice>` über die Pfade des Blocks, Tests eingeschlossen; `docs/` zählt nicht (`SPEC-128` Nr. 3 m). Die Pfade sind Dateien, kein Verzeichnis (`SPEC-128` Nr. 11 a): `urlparserv2/parser.go` ändert auch [`slice-v2-filter-in`](../done/slice-v2-filter-in.md) (`maxQuery`), in anderen Zeilen; hat einer der zwei Slices den anderen vor dem Ende nach `main` gebracht, zählt die Messung des späteren dessen Zeilen an dieser Datei mit (`SPEC-128` Nr. 10 g): der Eintrag `ueberschreitung` nennt es dann als Grund. Eine Testdatei, die der Implementer zusätzlich anlegt oder ändert, trägt er dem Planner als Pfad nach.

```groessenmarke
pfad: src/hexagon/model/url_ast.go
pfad: src/hexagon/model/schreiben.go
pfad: src/hexagon/model/blaettern_test.go
pfad: src/adapters/driven/odata/urlparserv2/parser.go
pfad: src/adapters/driven/odata/urlparserv2/query.go
pfad: src/adapters/driven/odata/urlparserv2/blaettern.go
pfad: src/adapters/driven/odata/urlparserv2/blaettern_intern_test.go
pfad: src/adapters/driven/odata/urlparserv2/export_test.go
pfad: src/adapters/driven/odata/urlparserv2/blaettern_test.go
pfad: src/adapters/driven/odata/urlparserv2/einhaengung_test.go
pfad: src/adapters/driven/odata/urlparserv2/query_test.go
pfad: src/adapters/driven/odata/urlparserv2/orakel_test.go
pfad: src/adapters/driven/odata/urlparserv2/helfer_test.go
pfad: src/adapters/driven/odata/jsoncodecv2/schreiber.go
pfad: src/adapters/driven/odata/jsoncodecv2/schreiber_bau.go
pfad: src/adapters/driven/odata/jsoncodecv2/schreiber_folge_test.go
pfad: src/adapters/driven/odata/jsoncodecv2/schreiber_rundlauf_test.go
pfad: src/adapters/driven/odata/jsoncodec/schreiber_bau.go
pfad: src/adapters/driven/odata/jsoncodec/schreiber_folge_test.go
pfad: src/adapters/driven/odata/urlparser/blaettern_test.go
pfad: tests/integration/v2_referenzdienst_test.go
pfad: tests/e2e/stufe_mock_test.go
produktcode: 280
fakes: 0
basis: d91cc5d1
schaetzung: 1640
marke: 2300
```

**Messung mit Lint-Korrektur:** 1096 Zeilen von Marke 2300 nach der Metrik des Blocks.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): die Marke ist überschritten; die Naht ist Leser gegen Schreiber, der vorab benannte Schnitt der Schreiber (B9 bis B12, B16, B17: `jsoncodecv2/schreiber*.go`, `jsoncodec/schreiber_bau.go`, `model/schreiben.go` und ihre Tests), zuletzt in eigenem Commit geschrieben; er teilt keinen Mechanismus mit dem Leser, allein die Rundlauf-Zeile B11 braucht beide. Bei Überschreitung zählt der Planner neu.
- `in-progress` → `open` (blockiert): eine Randform ohne Ort.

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

- Form und Inhalt des Tokens und sein Verhalten nach Reset und Restore — **Ausgang:** entschieden (Architect, 2026-12-03): Alphabet und Länge im Leser, Inhalt und Zusagen in `SPEC-177` Nr. 1 und 7 (der Leser deutet nicht; das Token trägt Modus, Service, Fingerabdruck der Query und Position; bei `snapshot` die Kennung der Folge); nach `reset` und `restore` verfällt `snapshot`, `offset` und `cursor` lesen den neuen Bestand (`SPEC-177` Nr. 4 bis 6). Abweichung vom Vorschlag „ohne Zustand“: allein `snapshot` hält Zustand, und der gehört dem Slice [`slice-v2-paging-modi`](../open/slice-v2-paging-modi.md).
- Aktivierung vor Anschluss an den Mock — **Ausgang:** entfallen (B15 in §3). Ohne Token erreicht die Anfrage die Workspace-Prüfung mit `ODR-E7001`. Mit Token ergibt sie am unveränderten Binary `ODR-E6006`.
- Vollständiges Gate des Review-Stands `b9a115e4` — **Ausgang:** entfallen. Der serielle Lauf mit Ressourcenlimits und die [GitHub-Prüfung](https://github.com/pt9912/odata-recorder/actions/runs/49735547129) sind grün.
- Zweiter Schreiber an `urlparserv2/parser.go`: [`slice-v2-filter-in`](../done/slice-v2-filter-in.md) liegt in `done/` und enthält die Änderung an `maxQuery`; hier kommen `WithBlaettern` und ein Feld des `Parser` hinzu, in anderen Zeilen. `filter*.go`, `filter_ast.go`, `filter_typ.go` und `abfrage_filter.go` ändert nur jener, `query.go`, `url_ast.go` und `schreiben.go` nur dieser. Der Block nennt Dateien, kein Verzeichnis (`SPEC-128` Nr. 11 a: kein Eintrag `teilt` nötig); Git führt beide Änderungen ohne Konflikt zusammen. Der Parser enthält `WithBlaettern` und `maxQuery = 32768` — **Ausgang:** entfallen.
- Die Messung nach Aufnahme des benachbarten Filter-Slice umfasst auch dessen Änderungen an `parser.go` (`SPEC-128` Nr. 10 g). Die Gesamtmessung bleibt unter der Marke — **Ausgang:** entfallen.
- Randformen (`AGENTS.md` §3.12, §3.16) — **Ausgang:** entschieden (Architect, 2026-12-03), Raster unten; die Deutung (fremd, hinter dem Ende, verfallen) gehört dem Mock-Dienst ([`slice-v2-paging`](../in-progress/slice-v2-paging.md), [`slice-v2-paging-modi`](../open/slice-v2-paging-modi.md)), nicht dem Leser.

**Raster Operation × Argumentart** (`AGENTS.md` §3.16; Operationen: Token lesen, Optionen lesen, Link schreiben):

| Operation × Argumentart | Entscheidung | Ort | Fänger |
|---|---|---|---|
| `$skiptoken` fehlend / leer / nur Leerraum | nichts gesetzt / `wert` / `wert` | `SPEC-177` Nr. 1 a | Test je Form |
| `$skiptoken` Zeichen außerhalb des Alphabets (`=`, `+`, `/`, `%`-kodiertes Fremdzeichen, NBSP) | `wert` | `SPEC-177` Nr. 1 a | Schleife über Zeichen |
| `$skiptoken` 16384 / 16385 Zeichen | gültig / `zu_lang` | `SPEC-177` Nr. 1 a | `TestPruefeTokenGrenze` am Leser des Tokens (beide Seiten, 14 Fälle); am `ParseURL` `TestBlaetternTokenLaenge`, soweit `rawQuery` es fasst (Negativ unten) |
| `$skiptoken` über 16384 Unicode-Codepunkte und zugleich ein Zeichen außerhalb des Alphabets | `zu_lang` | `SPEC-177` Nr. 1 a | `TestPruefeTokenGrenze` über beide Seiten der Grenze und alphabetfremde Zeichen mit einem und mehreren Bytes |
| `$skiptoken` zweimal | `option_doppelt` | `SPEC-177` Nr. 1 d | Test |
| `$skiptoken` zugleich mit `paging` | lesbar (der Mock prüft die Übereinstimmung) | `SPEC-177` Nr. 1 e | Test |
| Formgültiges Token, das der Mock später wegen Herkunft, unvollständiger Daten oder Ablauf abweist | unverändert an den Mock | `SPEC-177` Nr. 1 a; Entscheidung im Mock Nr. 7 c | `TestBlaetternDeutetNichtToken` |
| Formgültiges Offset-Token, Position hinter dem aktuellen Fenster | unverändert an den Mock, dort leere Seite ohne Link | `SPEC-177` Nr. 1 a und 4 | B7 prüft den Leser. Die Abnahme des Mock steht im [Anschlussplan](../in-progress/slice-v2-paging.md). |
| `paging` oder `customPageSize` mit Leerraum an einer beliebigen Stelle, `paging` mit fremdem Modus | `wert` | `SPEC-177` Nr. 1 b und c | `TestBlaetternPaging`, `TestBlaetternGroesse` |
| `$skiptoken` in Version `4.0` | `option_nicht_unterstuetzt` wie bisher | `SPEC-177` Nr. 1 | vorhandener Test |
| Link schreiben: fremder Host, fremdes Set, leer, Steuerzeichen | `ErrUngueltig` / kein `__next` bei leer | `SPEC-177` Nr. 3 | Test je Form |
| Link schreiben: Abbruch (`ctx` beendet), Fehler von `dst` | wie `SPEC-168` Nr. 1 und 6 | `SPEC-168` Nr. 1, 6 | vorhandene Tests, ein Fall mit Link |
| Link schreiben: Wiederholung | gleiche Bytes und `Darstellung` | `SPEC-168` Nr. 9 | `TestFolgeLinkWiederholung`, B17 in §3 |
| Version `4.0` mit Link | `ErrUngueltig` | `SPEC-177` Nr. 3 | Test |

**Zusatztabelle: Verträglichkeit je Modus und je Paar von Verstößen** (`AGENTS.md` §3.16; Ort: `SPEC-177` Nr. 1 e, `SPEC-173` Nr. 6; Fänger: `TestBlaetternVertraeglichkeit` je Zelle in beiden Reihenfolgen und mit einer Option dazwischen, `TestBlaetternRang`):

| Modus der Anfrage | `$top` / `$skip` | `$orderby` | Fänger |
|---|---|---|---|
| ohne `paging` | lesbar | lesbar | Zellen mit `customPageSize` statt `paging` |
| `offset` | lesbar | lesbar | Zellen `offset` |
| `snapshot` | `option`, Ort die spätere | lesbar | Zellen `snapshot`; Mutation `snapshot` mit `$orderby` abgewiesen |
| `cursor` | `option`, Ort die spätere | `option`, Ort die spätere | Zellen `cursor` |

| Paar von Verstößen am selben Lauf | Entscheidung | Fänger |
|---|---|---|
| Ungültiger Optionsname oder Optionswert und `snapshot` mit `$top` | `ungueltig`, Ort der fehlerhaften Option | `TestBlaetternRang`, beide Paarreihenfolgen, drei Positionen |
| Ungültiger Optionsname oder Optionswert und `snapshot` mit `$skip` | `ungueltig`, Ort der fehlerhaften Option | `TestBlaetternRang`, beide Paarreihenfolgen, drei Positionen |
| Ungültiger Optionsname oder Optionswert und `cursor` mit `$orderby` | `ungueltig`, Ort der fehlerhaften Option | `TestBlaetternRang`, beide Paarreihenfolgen, drei Positionen |
| Ungültiger Optionsname oder Optionswert und `cursor` mit `$top` | `ungueltig`, Ort der fehlerhaften Option | `TestBlaetternRang`, beide Paarreihenfolgen, drei Positionen |
| Ungültiger Optionsname oder Optionswert und `cursor` mit `$skip` | `ungueltig`, Ort der fehlerhaften Option | `TestBlaetternRang`, beide Paarreihenfolgen, drei Positionen |
| Verbindung und ein früheres `$expand` | `option` am `$expand` (der erste im Text) | `TestBlaetternRang` |
| Verbindung und ein späteres `$expand` oder `$format=xml` | `option` an der Verbindung (der erste im Text) | `TestBlaetternRang` |
| Verbindung und `option_doppelt` einer der beiden Optionen | `option_doppelt` | `TestBlaetternRang` |
| `$skiptoken` zugleich mit `paging` und `customPageSize`, jede Reihenfolge | lesbar, kein Modus aus dem Token | `TestBlaetternVerbindung`, 28 Fälle |

- Länge und Alphabet des `$skiptoken` — **Ausgang:** entschieden (Architect, `SPEC-177` Nr. 1 a). Der Leser zählt Unicode-Codepunkte des dekodierten Werts und prüft die Länge vor dem Alphabet. Die rohe Query hat eine eigene Grenze in Bytes. Der Testzugang in `export_test.go` hält die Randfälle auch bei der früher greifenden Query-Grenze erreichbar.
- **Abweichung aus F-5:** Der Code in `01d88dc8` ging der ausdrücklichen Entscheidung über Codepunkte und den Vorrang der Länge voraus. **Ausgang:** eingetreten. `a0264955` trägt die Entscheidung in `SPEC-177` Nr. 1 a. Der Verifier prüft den geltenden Vertrag gegen beide Seiten der Grenze.
- **Akzeptiertes Negativ vor I3** (`AGENTS.md` §3.15): Bei 8192 Byte Rohquery-Grenze ist die öffentliche Abbildung des ersten überlangen Tokens ungefangen (1 von 1 Zeilenarm). Grund: Stufe 0 weist die Query ab, bevor der Tokenleser ausgeführt wird. `TestPruefeTokenGrenze` prüft den Tokenleser direkt. `TestBlaetternTokenLaenge` fordert am Paging-Parser genau die erreichbare Grenze: bis 8192 Byte vor `in`, bis 16384 Tokenzeichen und striktes `zu_lang` an `query/1` mit `in`. Ein kurzer Filter am separaten V2-Leser stellt den Stand von `in` fest. Eine Absenkung der Query-Grenze allein für `WithBlaettern` lässt den Kurzfilter unberührt und macht den Test nach Integration von I3 rot.
- **Bedarf von open-iam (Architect, 2026-12-03):** der Slice rückt auf Schritt 2 der Reihenfolge nach Bedarf (nach `slice-v2-filter-in`, vor [`slice-v2-paging`](../in-progress/slice-v2-paging.md) und [`slice-v2-paging-modi`](../open/slice-v2-paging-modi.md)); `$skiptoken` ist undurchsichtig und trägt Modus und Position (W7, entschieden) — **Ausgang:** entschieden (Architect); der Vertrag zum Token entsteht vor dem Start.
- **Folge-Link bei maximaler Query-Länge (F-8)** — **Ausgang:** eingetreten. Die Integrationsbedingung zur Länge eines Folgeverweises steht im [Anschlussplan](../in-progress/slice-v2-paging.md) §1 und in seiner DoD. Der Architect entscheidet den Grenzfall vor dessen Start.
- **Prüfgrenze fremder Modusnamen** (`AGENTS.md` §3.15 und §3.17). Über dem Alphabet aus ASCII-Buchstaben, Ziffern, `-` und `_` führt der Fänger alle Wörter bis Länge zwei und ausgewählte längere Klassen (Schreibweisen von `auto` und `legacy`, Präfixe und Varianten der drei Modi). Ab Länge drei bleiben die übrigen Wörter ungeprüft (von allein 262144 Wörtern der Länge drei führt das Raster nur die benannten Klassen). Die Klasse wächst je Stelle um den Faktor 64, der Parser vergleicht den gesamten Text. Ein fälschlich erkannter vierter Modus außerhalb dieser Prüfgrenze könnte gelesen werden. — **Ausgang:** eingetreten und als Prüfgrenze dokumentiert.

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

**Start-Notiz** (Planner, 2026-12-03): Zustand `in-progress` auf `main` (Move-Commit `d91cc5d1`), Marke 2300 gesetzt (Schätzung 1640), Roadmap *In Arbeit*; der Zweig `slice-v2-paging-bausteine` im Arbeitsbaum `/Development/odata-recorder-wt-paging` entsteht danach aus `main`. Der Trigger des Starts (§4) ist erfüllt: `welle-odata-v2`, `slice-metadata-xml-typen` und W1 liegen in `done/`, der Vertrag samt Token liegt auf `main`, die Reihenfolge nach Bedarf (Schritt 2) lässt diesen Slice neben `slice-v2-filter-in` zu (Datei-Überschneidung allein `parser.go`, §6). Nehmer gelesen (`AGENTS.md` §3.13): [`slice-v2-paging`](../in-progress/slice-v2-paging.md) §1 *Übernimmt* nennt Einhängen von `$skiptoken`, Setzen des Folge-Links, Seitengröße und Handbuch mit diesem Slice als Geber; [`slice-v2-paging-modi`](../open/slice-v2-paging-modi.md) §1 führt Seitengröße, `customPageSize` und den Leser `$skiptoken` als Voraussetzung; beide liegen in `open/`, kein Ausschluss trifft die Sendung. Die Tabelle *Zusage · Fänger* trägt die fünf Köpfe nach `SPEC-128` Nr. 3 a; die Zeilen B13 bis B17 sind aus dem Raster in §6 nachgetragen, die Spalte *Mutation* nennt die geplante Mutation, die der Implementer rot sieht und mit dem roten Test einträgt (`AGENTS.md` §3.10).

**Closure** (Planner, 2026-12-16, `e8a40d81`). Geliefert sind der Parser mit `WithBlaettern`, die Validierung von Token, Modus und Seitengröße und die Ausgabe und das Rücklesen von `__next` für V2. Das Binary belegt das Verhalten des noch nicht verdrahteten Lesers (`TestE2EMock/V2_ohne_Blättern`). Der Slice [`slice-v2-paging`](../in-progress/slice-v2-paging.md) trägt die Verdrahtung sowie den aufrufbaren Folge-Link an der Query-Grenze (F-8).

**Prüfrunden.** Review `2026-12-16-slice-v2-paging-bausteine-review` und Verifikation `2026-12-16-slice-v2-paging-bausteine-verifikation`. Die Fixrunde für die Verifier-Befunde ergänzt die Rohquery-Grenze, den Fehlervorrang je Option, weitere Fremdmodi, alle Positionen dekodierten Leerraums bei Größen 1 bis 1000 und den Darstellungskopf. Zehn Implementer-Mutationen und fünf gezielte unabhängige Mutationen sind im jeweiligen Fänger rot. Der Verifier bestätigt B15 am Binary. Die Übergabe meldet 63 frühere Mutationen, deren Einzelprotokolle nicht vorliegen (siehe §3).

**Gates und Größe.** Serielles `make gates` auf `e8a40d81` unter der Rechner-Sperre mit 4 CPUs und 4 GiB. Messpunkt `zeilen=17 nebenlaeufig=0 fakes=0 produktcode=280 schaetzung=1640 marke=2300 messung=1230`. Stand `Ende`, Produktcode von Hand nicht gemessen. Auslastung 0,53 nach `SPEC-128` Nr. 9.

**Lerneintrag.** Beim Rang zweier Optionen gehören Grammatik, Paarende und Stellung des zusätzlichen Verstoßes in den Fänger. Der Fänger für die rohe Query prüft die tatsächliche 32768-Byte-Grenze unabhängig von der Länge eines Tokens. Die Wiederholungsprobe am Schreiber beobachtet Body und `Darstellung`. Das Register erhält die Belege `BEO-REPO/allaussage-an-jeder-stelle-mit-faenger-an-erster-und-zweiter-stelle` und `BEO-REPO/teil-zusage-ohne-isolierende-mutation`.

**Paarungen.** Die Sendung F-8 trägt die DoD von `slice-v2-paging`. Die beiden Registerkennungen sind vorhandene Beobachtungen. Die Welle prüft die Paarungen bei ihrer Closure. Die Risiko-Ausgänge stehen in §6.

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

**Vorgelagert — offene Beobachtungen sichten:** Register am Tag der Anlage gesichtet (2026-12-01); am Start nachgezogen (2026-12-03): `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (9 Dateien; das Handbuch trägt dieser Slice nicht, der Nehmer `slice-v2-paging`), `BEO-REPO/bedingter-blockpfad-zaehlt-fremde-zeilen` (7×, §6), `BEO-REPO/unbeschraenkte-menge-ohne-benannte-pruefgrenze` (Alphabet des Tokens: Schleife über jedes ASCII-Zeichen, B1). `BEO-REPO/dienst-erfuellt-den-port-ohne-bindung` (2×) für die erweiterte Schreib-Schnittstelle; `BEO-REPO/fehlertext-nennt-ort-und-wert-ohne-faenger` (2×). Kein offener Eintrag verlangt vor diesem Slice einen eigenen Slice.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
