# Verifikation: slice-v2-funktionsimport — 2026-12-01

**Frage:** Bauen wir es richtig? Geprüft gegen den Plan (DoD, Tabelle Z1 bis Z10 und N1) und die Spezifikation, nicht gegen den Bedarf.

**Gegenstand:** `git diff 252ff7a2..ac15f190` (Zweig `slice-v2-funktionsimport`, enthält `main` `252ff7a2`; Produktcode in `b89d2c1f` und `c0e1fca8`).
**Rolle:** Verifier, ein Lauf · **Modell:** claude-sonnet-5-5.

**Eingang:** Plan `slice-v2-funktionsimport` (§1 bis §6, Berichte des Implementers in §3), Review `2026-12-01-slice-v2-funktionsimport-review` (F-1 bis F-4), `SPEC-171` Nr. 9, `SPEC-174` Nr. 7 und 8, `SPEC-196` Nr. 2, `LH-RB-01.a`, `LH-FA-17`, [ADR-0011](../plan/adr/0011-versionierter-adapter-fuer-odata-v2.md), das Kapitel zu V2 im Handbuch.

## Verdikt

**Konform mit einer Auflage.** Verhalten und Produktcode sind richtig: am gebauten Binary ergeben `GET` und `HEAD` auf jeden Funktionsimport eines V2-Service `501` `ODR-E6001`, die Version `4.0` ist unverändert, `make gates` ist grün, `test` und `race` sind frisch grün, die Befunde F-1 und F-2 des Reviews sind geschlossen. Offen ist ein Fänger: **V-1 (MEDIUM)** — die Zusage „die Version `4.0` bleibt unverändert“ trägt für den Dienst keinen Fänger (eine Mutation, die den Dienst die Namen zusätzlich aus den Funden lesen lässt, bleibt in jedem Test grün). Kein Fehler am Verhalten. Nach `AGENTS.md` §3.15 ist eine Zusage ohne Fänger ein MEDIUM, und §5 des Plans verlangt eine Verifikation ohne offenes MEDIUM; der Slice geht mit V-1 (eine Testzeile) zurück an den Implementer, nicht nach `done/`. Die Closure-Pflichten des Planners (§2 Punkt 6 bis 9, §7) sind ohnehin offen.

## Eigene Läufe

Alle schweren Läufe unter der Sperre des Hosts, ohne Netz, `--memory=4g --memory-swap=4g --cpus=4`. Mutationen und Probe liefen auf Wegwerfkopien im Scratchpad (eigenes Image `v2fi-verify-warm` aus `git archive` beider Stände, Mutanten nur lesend eingehängt, Umschaltung je Mutation über eine Umgebungsvariable, ein Container je Lauf), auf dem Host lief keine Toolchain. `make gegenproben` ist nicht gefahren.

| Lauf | Ergebnis | Last des Hosts (1 Minute) |
|---|---|---|
| `make gates` mit `DOCKER_BUILD='docker build --progress=plain --no-cache-filter test,race'` | Exit 0 | 7,3 beim Start der Läufe, 7,1 nach dem Ende |
| Stufe `test` (`pruefung test`) in diesem Lauf | frisch, grün, 289,6 s | wie oben |
| Stufe `race` (`pruefung race`) in diesem Lauf | frisch, grün, 366,1 s; `tests/integration` 112,6 s | wie oben |
| Stufen aus dem Cache (`CACHED`) | `build` (samt `pruefung build`), `handbuch` (samt `pruefung handbuch`), `katalog`, `lint`, die Stufe der Prüfer von `groessenmarke`, `zeichen` und `katalog-bin`, die Basisschichten | — |
| `make test-contract`, `test-determinism` (100 Läufe, 0 abweichend), `test-integration` (elf Stufen), `test-security`, `migration-check`, `schema-check`, `a-check`, `docs-check` (1638 Dateien, 0 Befunde) | grün | — |
| `make groessenmarke` | Messung 633 von Marke 1200; eigene Zählung mit `git diff --numstat 8be23490..c0e1fca8` über die 13 Pfade des Blocks: 633; die Zählung zum letzten Commit (`ac15f190`) ist gleich | — |

Zu den Stufen aus dem Cache: sie sind grün, weil ihre Eingaben mit einem früheren grünen Lauf übereinstimmen (Quellstand und Handbuch sind die des Implementers); ein frischer Lauf ist für sie nicht gezeigt. Der Slice ändert Code und Tests, deshalb sind `test` und `race` mit `--no-cache-filter` frisch gefahren. Die Laufzeit je Paket aus dem Detektor steht im Log (`tests/integration` 112,6 s, kein Paket nahe der Schwelle von `SPEC-122` Nr. 5).

## DoD

| Punkt | Urteil | Beleg |
|---|---|---|
| 1. Namen der Funktionsimporte (Z1 bis Z4, Z10) | erfüllt bis auf V-1 | Feld `Funktionsimporte` am Bericht, allein `csdlv2` füllt es (`merke`), Fund `konstrukt` und Modell bleiben; `csdl` füllt es nie (Probe: Bericht und Hash des Imports an `4.0` vorher und nachher gleich). Fänger siehe unten; für `4.0` im Dienst fehlt einer (V-1) |
| 2. Antwort am Mock und am Binary (Z5 bis Z9) | erfüllt | Probe am Binary, siehe unten; `TestV2Funktionsimport` und `TestV2UnbekanntesSet` grün; die Tests von `welle-mock` sind unverändert (im Paket `services/mock` ändert der Diff allein `fakes_test.go`, ein Feld am Fake des Metadatenlesers, und fügt `funktionsimport_test.go` hinzu) |
| 3. Doku | erfüllt | beide *Stand*-Sätze (`SPEC-171` Nr. 9, `SPEC-174` Nr. 7) und die befristete Ausnahme in `LH-RB-01.a` sind entfernt, die Zeile der Änderungs-Tabelle steht; der Fall steht in `SPEC-174` Nr. 7 und in der Tabelle der Fehlercodes (`SPEC-022`, `SPEC-199`); der Handbuch-Satz nennt die gelieferte Antwort ohne Kennung der Planung; `make handbuch-check` und `make katalog-check` laufen in `make gates` (aus dem Cache) |
| 4. `make gates` grün | erfüllt | eigener Lauf, siehe oben; der Plan nennt keinen Lauf des Implementers |
| 5. Review mit Report | erfüllt | `2026-12-01-slice-v2-funktionsimport-review` liegt vor; F-1 und F-2 geschlossen (unten) |
| 6 bis 9. Closure-Notiz, Register, Ausgänge der Risiken, Paarungen | offen | Closure des Planners; §7 ist leer, jedes Risiko in §6 trägt den Ausgang *offen*, die Häkchen in §2 fehlen |

## Probe am gebauten Binary

Gebautes Binary aus `go build ./src/bootstrap/main`, vorher (`252ff7a2`) und nachher (`ac15f190`), je Version `2.0` und `4.0`, je `STRICT_COVERAGE` `true` und `false`. Eigener Upstream im Container mit eigenem `$metadata` (V2: Funktionsimporte `Top` mit `m:HttpMethod` `GET`, `Poster` und `upsert` mit `POST`, `Plain` ohne Attribut, `Übersicht`, und einer mit dem Namen des Sets `Products`; V4: `FunctionImport` `Top`, `Poster`, `Plain`, `ActionImport` `upsert`). Weg: Aufzeichnen, Session beenden, Import, Workspace, Neustart als `mock`. 49 Pfade je `GET` und `HEAD`, dazu sieben Methoden an vier Namen, ohne und mit fremdem Workspace.

- **`2.0` nachher:** `Top`, `Top(1)`, `Top('a')`, `Top(guid'…')`, `Top(Id=1)`, `Top(a=1,b=2)`, `Top/$count`, jeder eigene Parameter, `$top`, `$skip`, `$filter` (auch an `Top(1)`), `$orderby`, `$select`, `$inlinecount`, `$format=json`, `%54op`, `Poster`, `Poster(1)`, `upsert`, `upsert?key=1`, `Plain`, `Plain/$count`, der Name mit Umlaut: `501` `ODR-E6001`; vorher alle `404` `ODR-E6008`. `HEAD` hat jeweils den Status von `GET`, leeren Body, und nichts steht im Header `X-Recorder-Coverage`.
- **Behält den Code der URL (wie das Handbuch sagt):** `Top()` und `Top(1.5f)` `501` `ODR-E6006`; `Top(abc)` und `Top?$top=x` `400` `ODR-E6005`; `Top?$format=atom`, `$expand`, `$skiptoken`, `$count=true`, `Top(1)/Name`, `Top/Name`, `Top/$value` `501` `ODR-E6006`; `Top/` `400`.
- **Bleibt `404` `ODR-E6008`:** `top`, `Topx`, `To`, `Unknown`. Das Set `Products` antwortet `200`, obwohl ein Funktionsimport denselben Namen trägt (Set geht vor).
- **Andere Methoden** (`POST`, `PUT`, `PATCH`, `DELETE`, `OPTIONS`, `MERGE`, `get`) an `Top`, `Top(1)`, `upsert`, `Unknown`: `501` `ODR-E6006`, vor jeder Prüfung des Namens (kein Vorgriff auf `upsert`). Ohne Workspace `400` `ODR-E5003`, fremder Workspace `404` `ODR-E7001`. Der Workspace ist nach allen Anfragen unverändert (Antwort der Admin-Schnittstelle byte-gleich).
- **`strict` gegen nicht strikt:** gleiche Antworten für alle Funktionsimporte (die Coverage wird nicht gelesen).
- **`4.0`:** vor und nachher gleich bis auf die Kennungen von Session und Austausch im Bericht des Imports; `Top`, `Top(1)`, `Top?n=1`, `Poster`, `upsert` bleiben `404` `ODR-E6008` (N1 hält).
- **Import V2:** Bericht und `metadata_hash` sind vorher und nachher gleich bis auf die Kennungen; je Funktionsimport steht der Fund `konstrukt` weiter im Bericht.

Der Satz des Handbuchs trägt damit (F-2): jede genannte Form ist `501` `ODR-E6001`, was schon der URL-Leser abweist, behält seinen Code.

## Zusage · Fänger, gegen den Vertrag geprüft

Jede Zeile Z1 bis Z10 und N1 hat in der Tabelle des Plans einen Fänger, und der Test steht im Diff mit der genannten Menge (gezählt vom Test selbst: Z1 9, Z2 22, Z3 11 Funde und 9 Namen, Z5 120, Z6 27, Z7 6, Z8 27, Z10 14 Fehlerfälle). `SPEC-174` Nr. 7 trägt jeden Satz: Collection, Einzel-Lookup und Anzahl (Z5), eigener Parameter (Z5, Probe), keine Coverage und keine Entities (Z5 zählt die Aufrufe), Set geht vor (Z7), `/Name()` und Rest-Segment am URL-Leser (Z9, Probe), `m:HttpMethod` ohne Wirkung (Z1, Probe), andere Methode vorher (Probe), keine Verzweigung nach der Version (Z4, Z8; V-1), Modell und Ports bleiben (Diff: ein Feld am Bericht).

Die 40 Mutationen des Implementers (34 und 6) sind nicht nachgefahren: die Liste steht nicht im Repo. Stattdessen eigene Mutationen an Elementen, die Plan und Review nicht nannten.

## Befunde des Reviews: geschlossen?

Aufgelöst gegen die Klasse (`AGENTS.md` §3.17).

| Befund | Klasse | Eigene Mutationen an Elementen, die der Befund nicht nannte | Urteil |
|---|---|---|---|
| F-1 (Bericht bei Fehler ist Nullwert) | jedes Feld des Berichts (2) an jedem Rückweg der beiden Leser (je 7: Argument `ctx`, `src`, `grenze`, Kontext vor dem Lesen, Lesefehler, Kontext nach dem Lesen, Auflösen; zusammen 14) | je Rückweg ein Mutant, der ein Element in `Funktionsimporte` trägt (siehe Tabelle): 13 von 14 rot, darunter V2 Auflösen (die Mutation M2 des Reviews), V2 Lesen und V2 Kontext nach dem Lesen (`TestFunktionsimportBeiFehler`) und V4 an vier weiteren Rückwegen (`TestVertrag`); ein Rückweg grün (V-2) | geschlossen für das Feld und den V2-Leser; ein Fenster des V4-Lesers bleibt (V-2, LOW) |
| F-2 (Handbuch sagt mehr zu) | jede Form der Ressource und Query, die das Handbuch nennt | Probe am Binary mit 49 Pfaden (oben): `/<Name>(1)`, `/<Name>/$count` und Parameter `501` `ODR-E6001`; `/<Name>()`, `(1.5f)` `ODR-E6006`, `(abc)` `ODR-E6005` | geschlossen |
| F-3, F-4 (INFO) | — | keine Aktion verlangt | — |

## Eigene Mutationen

Eine Mutation je Prozess, ohne Detektor, Klasse `andere`, keine Rate. Der Test heißt, wo er rot wurde.

| Nr. | Mutation | Ergebnis |
|---|---|---|
| 1 | V4-Leser, Argument `ctx` fehlt, trägt `Funktionsimporte` | rot, `TestVertrag` (`csdl`) |
| 2 | V4-Leser, Argument `src` fehlt | rot, `TestVertrag` |
| 3 | V4-Leser, `grenze` kleiner 1 | rot, `TestVertrag` |
| 4 | V4-Leser, Kontext vor dem Lesen beendet | rot, `TestVertrag` |
| 5 | V4-Leser, Fehler beim Lesen | rot, `TestVertrag` |
| 6 | V4-Leser, Kontext nach dem Lesen beendet | **grün** (V-2) |
| 7 | V4 Auflösen | rot, `TestVertrag` |
| 8 bis 11 | V2-Leser, Argument `ctx`, `src`, `grenze`, Kontext vor dem Lesen | rot, `TestVertrag` (`csdlv2`), je Mutation |
| 12 | V2-Leser, Fehler beim Lesen | rot, `TestFunktionsimportBeiFehler` und `TestVertrag` |
| 13 | V2-Leser, Kontext nach dem Lesen | rot, `TestFunktionsimportBeiFehler` |
| 14 | V2 Auflösen (M2 des Reviews) | rot, `TestFunktionsimportBeiFehler` und `TestVertrag` |
| 15 | Der Dienst liest die Namen zusätzlich aus den Funden des Berichts (Fund `konstrukt`, Name `FunctionImport`, Ort endet auf `/<Name>`; die in `SPEC-174` Nr. 7 verworfene Alternative) | **grün** in `services/mock`, `bootstrap`, `bootstrap/ablage`, `bootstrap/abnahme`, `bootstrap/codecvertrag` und `tests/integration` (V-1); allein `TestPaketOhneZustand` meldet den Import `os` meiner Umschaltung, in Basis und Mutant gleich, nicht diese Mutation |

Gesamt: 15 Mutationen, 13 rot, 2 grün (beide ohne Verhaltensfehler im Code, beide ein fehlender Fänger).

## Befunde

| ID | Kategorie | Befund | Quelle | Ort |
|---|---|---|---|---|
| V-1 | MEDIUM | Die Zusage „für die Version `4.0` entsteht keine neue Wirkung“ (DoD Punkt 1, `SPEC-174` Nr. 7 *Der Dienst verzweigt nicht nach der Version*, Plan N1 „Z4, Z8 halten den Zustand fest“) hat für den Dienst keinen Fänger. Z4 hält das Feld des V4-Lesers leer, Z8 lässt bei leerem Feld `ODR-E6008`; beide Fixtures tragen einen Bericht ohne Fund `FunctionImport`. Liest der Dienst die Namen auch aus `Funde` (Mutation 15; das ist Weg (b) aus §6, ausdrücklich verworfen, weil er `4.0` änderte), bleibt jeder Test grün, und am Binary würde ein V4-Dokument mit `FunctionImport` aus `404` ein `501` (der V4-Leser meldet genau diesen Fund, Probe: `Ref.Container/Top`, `FunctionImport`). Kein Test an Mock oder Binary führt irgendwo einen V4-Service mit Funktionsimport. Das Verhalten ist heute richtig (Probe, `4.0` unverändert). | `AGENTS.md` §3.15; DoD Punkt 1; Plan N1 | `src/hexagon/services/mock/funktionsimport_test.go` · `TestFunktionsimportJeAufruf` und `fiNamen`; `tests/integration/` (kein V4-Fall) |
| V-2 | LOW | Z10 sagt „bei jedem Fehler ist jedes Feld des Berichts der Nullwert“; für den V4-Leser führt kein Test den Rückweg „Kontext nach dem Lesen beendet“ (Mutation 6, 1 von 14 Rückwegen beider Leser). Für `Funde` besteht die Lücke vor dem Slice, für das neue Feld ist sie ein Teilbericht, den der V4-Leser nie bilden müsste (er füllt das Feld nie); die Klasse „Rückweg“ führt der Plan nur für den V2-Leser (`TestFunktionsimportBeiFehler`). | `AGENTS.md` §3.15, §3.17; Plan Z10 | `src/adapters/driven/odata/csdl/leser.go` · `if err := ctx.Err(); err != nil` hinter `l.lies()`; `src/adapters/driven/odata/csdl/funktionsimport_test.go` |
| V-3 | INFO | `make groessenmarke` meldet „Tabelle ergibt 930, Schätzung 850“: der Block führt seit der Fix-Runde 11 Pfade (Vertragshilfe) und `schaetzung: 850` aus dem Start. Die Messung (633) liegt unter der Marke (1200), der Hinweis ändert das Ergebnis nicht. | `SPEC-128` Nr. 1 | `docs/plan/planning/in-progress/slice-v2-funktionsimport.md` · Block `groessenmarke` |
| V-4 | INFO | `SPEC-174` *Begriff* und `SPEC-170` Nr. 3 ordnen `ODR-E6001` allein Nr. 8 zu und nennen den Funktionsimport (Nr. 7) nicht; die Aussage bleibt wahr, Nr. 7 und die Tabelle der Fehlercodes nennen den Fall (Review F-3). Die offene Zeile *Code-Klammer* in §6 hat die Adresse Architect (Bestätigung). | `AGENTS.md` §3.9 | `spec/spezifikation.md` · „und `ODR-E6001` für das, was erst gegen das Modell entscheidbar ist (Nr. 8)“ |

**Auflage an den Implementer:**
(a) V-1: ein Fall, der den Dienst bei einem Bericht mit Fund `konstrukt` `FunctionImport` am Namen und leerem Feld `Funktionsimporte` `ODR-E6008` liefern lässt, für jede der drei Arten und `GET` und `HEAD` (Schleife über beide Mengen, `AGENTS.md` §3.15); der Plan rührt N1 nach (Fänger nennt den Fall). Wer den Fall am Binary belegen will, nimmt ein V4-Dokument mit `FunctionImport` und `404`. Die Mutation 15 muss rot werden.
(b) V-2 (LOW): der Rückweg „Kontext nach dem Lesen“ des V4-Lesers in Z10 oder als benanntes Negativ.
V-3 und V-4 verlangen keine Aktion beim Implementer; V-4 geht an den Architect.

## Plan gegen Code

| Stelle | Plan | Code | Urteil |
|---|---|---|---|
| §3 Dateitabelle | 9 Pfade plus Spec, Handbuch | der Diff ändert 17 Dateien; keine Quelldatei außerhalb der Tabelle; zusätzlich Plan, Review-Report | deckt sich |
| §1 Abgrenzung | kein URL-Leser, keine Ausführung, kein V4, keine Form des Fehlerobjekts | `urlparserv2` und `csdl` (Produktcode) unverändert; `schreiben.go` verwirft den Bericht | deckt sich |
| §6 *Weg der Namen* | eigenes Feld am Bericht, allein V2 füllt | `model/metadaten.go` ein Feld; `ohneSet` ohne Version; keine Folge-ADR nötig ([ADR-0011](../plan/adr/0011-versionierter-adapter-fuer-odata-v2.md) bleibt) | deckt sich |
| §3 Zusage · Mutation · roter Test | 34 und 6 Mutationen, alle rot | Liste nicht im Repo, nicht nachgefahren; 13 eigene von 15 rot | Beleg dünn (V-1, V-2) |
| §4 Messung | 633 | 633 | deckt sich |
| Commits | je Commit `LH-FA-17`, keine `SPEC-`-Kennung | geprüft für die Commits ab `252ff7a2` | deckt sich |

## Grenzen dieser Verifikation

Nicht gefahren: `make gegenproben` und die 40 Mutationen des Implementers als Ganzes (die Liste liegt nicht im Repo). Ein Probe-Paket über die Klassen ist nicht gebaut; die Probe am Binary hat 49 Pfade und sieben Methoden, nicht alle Formen von Schlüsseln und Querys. Eine Probe mit mehreren Services (jeder mit seinem Dokument, `SPEC-175` Nr. 6) und eine mit Funktionsimporten in einem zweiten `Schema` sind nicht gefahren; `TestFunktionsimportJeAufruf` hält den Bericht je Aufruf. Die Stufen `build`, `handbuch`, `katalog` und `lint` stammen aus dem Cache. Die Last des Hosts lag bei 7 bis 12 (fremde Läufe unter der Sperre); aus den Laufzeiten folgt kein Gewinn oder Verlust.
