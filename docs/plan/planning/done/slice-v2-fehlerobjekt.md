# Slice slice-v2-fehlerobjekt: Fehlerantworten eines Service der Version `2.0` im Modus `mock` in der Form von OData V2

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-odata-v2](welle-odata-v2.md).

**Bezug:** `LH-FA-17`, `LH-QA-05`, [ADR-0001](../../adr/0001-implementierungssprache-go.md), [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-006` (Format je Version, *Stand*) · `SPEC-170` Nr. 2 (*Stand*) · `SPEC-172` Nr. 6 e und g · `SPEC-168` Nr. 5 f, 7 und 10 · `SPEC-136` Signatur, Nr. 7 und 8 · `SPEC-139` Nr. 11 e · `SPEC-175` Nr. 3 und 7 · `SPEC-195` Nr. 10 · `SPEC-294` Nr. 5 · `SPEC-200` Nr. 1 · `LH-FA-17.a`.
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie
(Baseline-Regelwerk `grundlagen-referenz-richtung.md`
§Referenz-Richtung (SDP), `grundlagen-source-precedence.md` §ID-Schema als Klammer).

**Verantwortlich:** pt9912 (Zweig slice-v2-fehlerobjekt).

**Autor:** pt9912 (Planner; Schnitt nach der Antwort des Users). **Datum:** 2026-12-01.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Ein Client eines als V2 deklarierten Service im Modus `mock` findet den Grund eines Fehlers in der Form von OData V2 (`error.code`, `error.message.lang`, `error.message.value`) mit dem Kennzeichen der Version, wie `SPEC-006` und `SPEC-172` Nr. 6 e und g es zusagen (`LH-FA-17`, `LH-QA-05`).

**Antwort des Users** (Nr. 43 der offenen Entscheidungen, 2026-12-01, wörtlich „deine Empfehlungen“): **nachliefern**. Gemeint ist die Empfehlung des Orchestrators, dieselbe wie die des Planners in [welle-odata-v2-schreiben](../welle-odata-v2-schreiben.md); die Empfehlung des Architect, ein gemeinsames Fehlerobjekt ohne Code, gilt damit nicht. Die Antwort steht in [offene-entscheidungen](../README.md#frühere-liste-offener-entscheidungen) unter *Beantwortet* mit diesem Slice.

**Befund** (Architect, 2026-12-01, in §6 von [slice-v2-rundlauf](../done/slice-v2-rundlauf.md) *Fehlerform*, an Vertrag und Code gelesen, vom Rundlauf am Binary belegt): der HTTP-Adapter schreibt in jeder Version das Objekt mit `code`, `message` und `target` ohne Versionskennzeichen; `SchreibeFehler` ruft kein Dienst. Die *Stand*-Sätze dazu stehen in `SPEC-006` und `SPEC-170` Nr. 2.

**Übernimmt** (Geber [slice-v2-rundlauf](../done/slice-v2-rundlauf.md), `AGENTS.md` §3.13; sein §1 *Ausdrücklich NICHT* nimmt die Fehlerform aus, sein §6 *Fehlerform* sendet sie an diesen Slice):

1. Die Zusagen der Zeilen B08, B11 und B12 zur Form einer Fehlerantwort am V2-Service und der Teil c der Sendung 4 dort.
2. Die Prüfung des Fehlerobjekts mit drei Feldern in `tests/integration/v2_rundlauf_test.go` (`v2Fehlerobjekt`) samt jeder Aufrufstelle, auch derer, die [slice-v2-funktionsimport](../done/slice-v2-funktionsimport.md) anlegt (dessen Antwort am Funktionsimport gehört zur Menge der Fehler).
3. Der Satz im Kapitel zu V2 des Handbuchs, eine Fehlerantwort trage auch bei Version `2.0` das gemeinsame Objekt.
4. Die *Stand*-Sätze in `SPEC-006`, `SPEC-170` Nr. 2 und `SPEC-136` Nr. 8.

**Herkunft in §6 des Gebers:** *Fehlerform* in §6 von [slice-v2-rundlauf](../done/slice-v2-rundlauf.md) trägt den Ausgang *eingetreten* mit diesem Slice.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Fehlerantworten der Version `4.0` — kein Befund, und Änderungen am V4-Pfad sind Out-of-Scope der Welle (`LH-FA-17.a`).
- Fehlerantworten der Admin-Schnittstelle — eigener Vertrag, sie hängt an keiner OData-Version.
- Die Codes, Meldungen oder die Sprachkennung eines fremden Dienstes (SAP) — Out-of-Scope von `LH-FA-17`; Status und Code des Recorders tragen die Fehlerklasse (`LH-QA-05`). Die Abweichungen von der Form des Herstellers stehen in §6 als Frage.
- Die Adresse in `__metadata.uri` — [slice-v2-adresse-schluessel](../done/slice-v2-adresse-schluessel.md).
- Welcher Code zu welchem Fall gehört (`ODR-E6001` gegen `ODR-E6006`, `SPEC-174` Nr. 8) — entschieden; der Slice ändert die Form, nicht die Zuordnung.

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

- [x] Fehlerantwort (`LH-FA-17`, `LH-QA-05`): jede Fehlerantwort der Menge nach dem Vertrag des Architect trägt am Service der Version `2.0` im Modus `mock` die Form von `SPEC-172` Nr. 6 e mit `Content-Type` und Kennzeichen nach Nr. 6 g, Status, Code und Korrelations-ID bleiben, `HEAD` ohne Body; Schleife über die Menge, je Zusage eine rote Mutation (`AGENTS.md` §3.10, §3.15, §3.17).
- [x] Nichts anderes ändert sich: ein Service der Version `4.0` (auch neben einem V2-Service im selben Prozess), die Admin-Schnittstelle und die Betriebsarten außerhalb des Vertrags antworten byte-gleich wie vorher (`LH-FA-17.a`); am Binary belegt, die Fälle in `tests/integration/v2_rundlauf_test.go` sind umgekehrt.
- [x] Doku: der Handbuch-Satz nennt die gelieferte Form samt Folge (`target` entfällt), die *Stand*-Sätze in `SPEC-006` und `SPEC-170` Nr. 2 entfallen; `make handbuch-check` und `make katalog-check` grün.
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
| `spec/spezifikation.md` | update | der Vertrag steht (Architect, `SPEC-136` Nr. 8); die *Stand*-Sätze entfernt der Implementer |
| `src/adapters/driving/httpodata/` (`server.go`, `fehler.go`, `antwort.go`) | update | `Konfig.Fehlerform`, angewandt an der einen Stelle des Fehlerobjekts (`LH-FA-17`) |
| `src/bootstrap/fehlerform.go`, `lebenszyklus.go` | neu / update | Funktion je Pfad aus dem Satz des Service, allein im Modus `mock` (`LH-FA-17`) |
| `src/bootstrap/version.go` | update | `v2FormFuerSatz` neben `etagFuerSatz`: die Datei bleibt die eine des Root, die eine Version nennt (Implementer; außerhalb des Blocks, 6 Zeilen) |
| `httpodata/fehlerform_test.go`, `bootstrap/fehlerform_test.go` | neu | Zeilen G1 bis G7 und G10; Version `4.0` unverändert (`LH-QA-05`) |
| `src/bootstrap/export_test.go` | update | `Fehlerform` als Naht für G6, G7 und G10 mit der Wahl von Build (Implementer; außerhalb des Blocks) |
| `src/bootstrap/version_wahl_test.go` | update | `TestVersionLiteraleAnEinerStelle` zählt die Stellen, die die Version lesen; `v2FormFuerSatz` ist eine neue mit einem Zugriff (Implementer; außerhalb des Blocks) |
| `tests/integration/v2_rundlauf_test.go`, `v2_mehrere_test.go` | update | Umkehr der Prüfung des Fehlerobjekts und der Zeile *Fehler* in `TestV2NebenV4` (`LH-FA-17`); `v2GemeinsamesObjekt` für N1 (replay, Pfad ohne Service) und den V4-Service daneben, `HEAD` auf einen Fehler |
| `docs/user/benutzerhandbuch.md` | update | Satz zur Fehlerantwort im Kapitel zu V2, Verweis aus *Fehlerbilder beim Aufzeichnen und Wiedergeben* |

`jsoncodecv2.SchreibeFehler` liegt vor und ist an `SPEC-172` Nr. 6 e getestet; der Slice ändert den Schreiber nicht, solange der Architect die Form nicht ändert.

**Leser des geänderten Verhaltens** (gesucht am 2026-12-01 auf `main` und im Zweig `slice-v2-rundlauf`, Stand `5d28d720`, nach `SchreibeFehler`, `Fehlerobjekt` und `v2Fehlerobjekt`; der Planner sucht beim Start neu):

- unter `src/hexagon/services/mock/`: `rang_test.go`, `lesen_fehler_test.go`, `prefer_test.go`, `schreiben_antwort_test.go`, `fakes_test.go` (sie halten fest, dass der Dienst `SchreibeFehler` nie ruft; das bleibt wahr, keine Änderung);
- unter `tests/integration/` außerdem: `v2_mehrere_test.go`, `TestV2NebenV4` (erwartet beim Fehler beider Versionen kein Kennzeichen; Architect, 2026-12-01);
- `src/adapters/driving/httpodata/fehler.go` (die eine Stelle, die das Fehlerobjekt schreibt und zählt, `SPEC-294` Nr. 5);
- unter `tests/integration/`: im Zweig `v2_rundlauf_test.go` (`v2Fehlerobjekt`); `vertrag_fehlerklassen_test.go` führt Version `4.0` und bleibt;
- unter `harness/vertraege/`: [SPEC-041](../../../../harness/vertraege/SPEC-041-test-security.md) und [SPEC-042](../../../../harness/vertraege/SPEC-042-test-contract.md) nennen das Fehlerobjekt für Admin-Schnittstelle und Version `4.0`; keine Änderung erwartet.

**Neu gesucht beim Start** (Planner, 2026-12-01, `main` `0b46b544` und Zweig `slice-v2-funktionsimport` `e3bc086c`, nach `Fehlerobjekt`, `SchreibeFehler`, `v2Fehlerobjekt`, `"error"` und `"target"`; gelesen, nicht ausgeführt): dieselben Stellen wie oben, `v2_rundlauf_test.go` liegt jetzt auf `main`. Im Zweig des Funktionsimports kommt eine Aufrufstelle hinzu: `TestV2Funktionsimport` ruft `v2Fehlerobjekt` für 13 Pfade mit `GET` und vergleicht die Kopfzeilen von `HEAD` mit denen von `GET` samt `Content-Length` (bleibt nach G4 wahr); `TestV2UnbekanntesSet` nennt dort `BestProducts` statt `TopProducts`. Weitere Treffer lesen keine Fehlerantwort eines V2-Service im Mock: die Tests unter `src/bootstrap/` und `src/bootstrap/abnahme/` mit dem Fehlerobjekt führen allein Services der Version `4.0`; `"error"` in `tests/e2e/referenz_test.go`, `tests/e2e/sicherheit_matrix_test.go` und `tests/integration/v2_referenzdienst_test.go` ist der Body eines Upstream-Fakes, kein Leser der Antwort des Recorders; `src/adapters/driving/admin/` ist die Admin-Schnittstelle (§1).

**Zusage · Fänger** (`AGENTS.md` §3.15; Architect, 2026-12-01).

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| G1 | Mit `ok` wahr trägt die Fehlerantwort `body`, `Content-Type` und Kennzeichen der Darstellung und die passende `Content-Length`; Status und `X-Correlation-Id` bleiben, `Connection: close` beim Herunterfahren | `httpodata/fehlerform_test.go`, Schleife über die vier Stellen: Herunterfahren, rohes `#`, Fehler des Dienstes, Verstoß gegen die Antwort | eine Stelle umgeht die Funktion; `Content-Length` der alten Form | andere |
| G2 | `nil` oder `ok` falsch: Bytes und Kopfzeilen wie ohne die Funktion | ebenda; dazu die Tests des Bestands unverändert | die Form wird ohne `ok` angewandt | andere |
| G3 | Die Funktion bekommt den Pfad vor dem ersten `?` und das Fehlerobjekt des Codes, je Fehlerantwort genau einmal | ebenda, Schleife über `model.AlleCodes` mit erlaubtem Status; der Fake zählt; `TestFehlerformPfad` als Schleife über 17 Formen des Request-Targets (Pfadform, Query, rohes `#`, Prozentkodierung, Punktsegmente, absolute Form, authority-form, `*`), der Request aus der Anfragezeile wie beim Server (Review F-1) | Pfad mit Query; zwei Aufrufe; Pfad der URL statt des Request-Targets | andere |
| G4 | `HEAD`: Kopfzeilen samt `Content-Length` der gewählten Form, kein Body; die Zählung je Fehlerobjekt bleibt eins; ein Kontextfehler ruft die Funktion nicht | ebenda | Body bei `HEAD`; Aufruf vor dem Abbruch; doppelt gezählt | andere |
| G5 | Der Root setzt die Funktion allein im Modus `mock` mit einem Service der Version `2.0` | `bootstrap/fehlerform_test.go`: Schleife über die vier Modi, mit und ohne V2-Service | Funktion in `replay`; ohne V2-Service gesetzt | andere |
| G6 | Zuordnung wie beim Mock: Pfad gleich dem Root, darunter, Präfix ohne Segmentgrenze, Root `/`, ein V4-Service daneben, kein Service | ebenda, Fall je Element | Präfix ohne `/`; jeder Pfad bekommt die Form von V2 | andere |
| G7 | Der Body ist die Ausgabe von `SchreibeFehler` des Satzes für jeden Code (`error.code`, `message.lang` `de`, `message.value`; kein `target`) | ebenda, Schleife über `model.AlleCodes`, Erwartung als eigene Zeichenfolge | Schreiber der Version `4.0` | andere |
| G8 | Am Binary: jede Fehlerantwort am V2-Service im Modus `mock` trägt die Form, `Content-Type: application/json;charset=utf-8`, `DataServiceVersion: 2.0`, kein `OData-Version`, mit Korrelations-ID; auch `HEAD` | `tests/integration/v2_rundlauf_test.go`, `v2Fehlerobjekt` umgekehrt samt jeder Aufrufstelle, ein Fall mit `HEAD` | der Root setzt die Funktion nicht | andere |
| G9 | Am Binary: der V4-Service daneben antwortet im Fehler byte-gleich wie allein und wie vorher | `tests/integration/v2_mehrere_test.go` | die Form gilt für alle Services | andere |
| G10 | Die Funktion des Root ist für gleichzeitigen Aufruf sicher (`SPEC-136` Nr. 8): gleichzeitige Aufrufe liefern dasselbe wie einzeln, ohne Datenrennen | `bootstrap/fehlerform_test.go`: die Fälle von G6 und G7 rufen **eine** Funktion, je Fall eine Goroutine, Vergleich mit dem Einzelaufruf; `make test-race` (`-test.count=1`). Gefangen nur, wenn rot in jedem Prozesslauf (mindestens 10); Rate mit Zahl der Prozesse und Messendem trägt der Implementer hier ein (`AGENTS.md` §3.10; eingetragen im Absatz *Mutationen des Implementers* unter dieser Tabelle: je 10 von 10). Ein Zustand unter Sperre bleibt grün und ist zulässig: zugesagt ist Sicherheit, nicht Zustandslosigkeit | die Funktion merkt sich den letzten Pfad oder legt Treffer ohne Sperre in einer Map ab | nebenläufig |
| N1 | Akzeptiertes Negativ: `record` und `replay` eines V2-Service und ein Pfad ohne Service behalten das gemeinsame Objekt. Grund: `SPEC-006` sagt die Form dem Mock-Dienst zu. Maß: 2 von 3 Betriebsarten eines V2-Service | G5, G6 halten den Zustand fest; am Binary `v2GemeinsamesObjekt` in `TestV2Replay` (`replay`) und `TestV2Methoden` (Pfad ohne Service) | keine | andere |
| N2 | Akzeptiertes Negativ: die Klartext-Antworten von `net/http` (Kopf zu groß, unlesbare Anfrage) bleiben. Grund: sie entstehen vor dem Adapter | keiner | keine | andere |
| N3 | Akzeptiertes Negativ: scheitert `SchreibeFehler`, gilt die gemeinsame Form. Grund: unerreichbar, das Objekt stammt aus der Tabelle und der Puffer scheitert nicht (`SPEC-168` Nr. 5 f und 6). Folge: Status und Code bleiben lesbar | keiner | keine | andere |

**Mutationen des Implementers** (2026-12-01, `AGENTS.md` §3.10, §3.15; je Mutation ein eigener Container ohne Netz unter der geteilten Sperre, Image der Stufe `race`, `--memory=4g --cpus=4`, Quellstand dieses Zweigs vor und nach dem Merge von `main`; gemessen vom Implementer). Zusage · Mutation · roter Test:

| Zeile | Zusage (Teil) | Mutation | rot |
|---|---|---|---|
| G1 | Stelle Herunterfahren | die Funktion gilt bei 503 nicht | `TestFehlerformStellen`, `TestFehlerformJeCode` (`httpodata`) |
| G1 | Stelle rohes `#` | ebenso bei 400 | ebenda |
| G1 | Stelle Fehler des Dienstes | ebenso bei 404 | ebenda |
| G1 | Stelle Verstoß gegen die Antwort | ebenso bei 500 | ebenda |
| G1 | Kennzeichen | die Kopfzeile `d.Kennzeichen` fehlt | `TestFehlerformStellen` |
| G1 | `Content-Type` | `application/json` statt `d.ContentType` | ebenda |
| G1 | `Content-Length` | Länge der gemeinsamen Form | ebenda |
| G1 | Status | 200 statt des Status in der Form der Funktion | `TestFehlerformStellen`, `TestFehlerformJeCode` |
| G1 | `X-Correlation-Id` | fehlt in der Form der Funktion | `TestFehlerformStellen` |
| G1 | `Connection: close` | entfernt in der Form der Funktion | ebenda |
| G2 | `ok` falsch | die Form gilt, sobald eine Funktion gesetzt ist | ebenda |
| G2 | `nil` | die Prüfung auf `nil` entfällt | ebenda (Panik am Aufruf der fehlenden Funktion) |
| G3 | Pfad vor dem ersten `?` | der Pfad trägt die Query | `TestFehlerformStellen`, `TestFehlerformPfad` |
| G3 | Pfad wie `Anfrage.Pfad` in jeder Form des Targets (Review F-1) | `r.URL.EscapedPath()` statt des Request-Targets (M1 des Reviews) | `TestFehlerformPfad`: `#` ohne und vor Query, absolute Form mit und ohne Query, authority-form |
| G3 | ebenso, Element, das das Review nicht nannte | `r.URL.Path` (dekodiert) | `TestFehlerformPfad`: kodierter `/`, unnötig kodiert, UTF-8 kodiert, absolute Form, authority-form |
| G3 | ebenso, `#` gehört zum Pfad | Schnitt zusätzlich am ersten `#` | `TestFehlerformPfad`: `#` ohne Query, `#` vor Query (ohne Mutation grün, je ein eigener Container der Fix-Runde) |
| G3 | genau einmal | ein zweiter Aufruf | `TestFehlerformStellen` |
| G3 | Fehlerobjekt des Codes | ein Objekt mit leerem `target` | ebenda |
| G4 | `HEAD` ohne Body | Body bei `HEAD` in der Form der Funktion | ebenda |
| G4 | Kontextfehler ruft nicht | Aufruf beim Kontextfehler vor dem Abbruch | `TestFehlerformKontextfehler` |
| G4 | Zählung eins | doppelt gezählt in der Form der Funktion | `TestFehlerformStellen` |
| G5 | nicht in `replay` | die Funktion auch in `replay` | `TestFehlerformJeModus` (`bootstrap`) |
| G5 | nicht in `record` | auch in `record` | ebenda |
| G5 | nur mit V2-Service | auch ohne V2-Service | ebenda |
| G5 | der Root setzt sie | `Konfig.Fehlerform` nicht gesetzt | ebenda |
| G6 | Segmentgrenze | Präfix ohne `/` | `TestFehlerformZuordnung` |
| G6 | V4-Service daneben | jeder Satz gilt als Form von V2 | `TestFehlerformZuordnung`, `TestFehlerformJeModus` |
| G6 | längster Root | kürzester Root gewinnt | `TestFehlerformZuordnung` |
| G6 | Root `/` | der Sonderfall `/` entfällt | ebenda |
| G7 | Schreiber des Satzes | Schreiber der Version `4.0` | `TestFehlerformZuordnung`, `TestFehlerformJeCode` |
| G7 | Fehler des Schreibers: `ok` falsch | `ok` wahr beim Fehler | `TestFehlerformJeCode` |
| G7 | ohne Kontext des Starts (Abbruch des Starts ändert nichts) | `SchreibeFehler` erhält den Kontext des Starts mit Abbruch | `TestFehlerformZuordnung`, `TestFehlerformJeCode` |
| G8 | am Binary | der Root setzt die Funktion nicht | `TestV2NebenV4`, `TestV2Kompat` (`tests/integration`) |
| G9 | am Binary | jeder Satz gilt als Form von V2 | `TestV2NebenV4` |
| G10 | gleichzeitig sicher | die Funktion merkt sich den letzten Pfad ohne Sperre | `TestFehlerformGleichzeitig` unter `-race`, 10 von 10 Prozessen |
| G10 | ebenso | Treffer in einer Map ohne Sperre | ebenda, 10 von 10 Prozessen |

Grün bleibt die Mutation „die Funktion auch in `hybrid`“: sie ist gleichwertig, denn `hybrid` startet mit keinem V2-Service (`SPEC-175` Nr. 5), und ohne V2-Service ist die Funktion nil. G10, Rate je Mutation (Prozesse mit `go test -race -count=1 -run '^TestFehlerformGleichzeitig$'`, je Lauf ein Prozess, Last des Hosts als Mittel über eine Minute vor und nach dem Lauf in Klammern; 4 CPU des Containers, 20 Kerne des Hosts, gemessen vom Implementer): ohne Mutation 0 von 10 rot (6,3; 9,7); letzter Pfad ohne Sperre 10 von 10 rot, je Prozess 2 Meldungen `DATA RACE` (9,7; 6,5); Map ohne Sperre 10 von 10 rot, je Prozess 1 bis 3 Meldungen `DATA RACE`, in 9 davon zusätzlich `concurrent map writes` (6,5; 9,8). Der Fänger der Map rief die Funktion zuerst einzeln und füllte so die Map, bevor die Goroutinen liefen (0 von 10 rot); er ruft jetzt eine frische Funktion zuerst gleichzeitig und vergleicht mit einer zweiten.

**Umsetzung, die der Vertrag offen lässt** (Implementer, zur Prüfung durch Review und Verifikation): `SchreibeFehler` verlangt einen Kontext, die Funktion hat keinen; der Root gibt ihr den Kontext des Starts ohne Abbruch und Frist (`context.WithoutCancel`), denn `contextcheck` verlangt an der Aufrufstelle den vorhandenen Kontext, und ein abgebrochener Kontext des Starts ergäbe sonst die gemeinsame Form. Das Raster (Zeile *Fehlerobjekt schreiben*, Spalte *Abbruch*: „gilt nicht“) bleibt wahr; der Fänger ist die Zeile G7 *ohne Kontext des Starts*. Die Kopfzeile `d.Kennzeichen` setzt der Adapter mit `Add`: `TestPaketNenntOperationenJeEinmal` zählt jedes `Set` ohne Namen als Literal als Operation des Spans. Die Zuordnung nach `SPEC-195` Nr. 4 steht im Root ein zweites Mal neben `dienstFuer` des Mock-Dienstes, den dieser Slice nicht ändert; G6 hält die Seite des Root. **Akzeptiertes Negativ** (Architect auf Review F-2, 2026-12-01): dass beide Kopien gleich bleiben, fängt kein Fall; 0 von 85 Fällen (G6: 25, `TestDienstWahl`: 60) vergleichen beide Seiten. Grund: der Root kann die Funktion des Mock nicht rufen, ein Export allein für ihn weitete die Schnittstelle des Dienstes; jede Kopie hält eine eigene Fallmenge gegen denselben Wortlaut (gleich, an der Segmentgrenze, Root `/`), und die Konfiguration schließt überlappende Roots aus (`SPEC-110` Nr. 9), so dass je Pfad höchstens ein Root passt. Folge im Betrieb, wenn eine Kopie abweicht: allein im Modus `mock` mit einem Service der Version `2.0` trägt eine Fehlerantwort die Form eines anderen Service oder die gemeinsame Form; Status, Code und Korrelations-ID bleiben. Die Closure trägt die Evidenz an `BEO-REPO/regel-in-zwei-adaptern-ohne-sensor`.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`open` → `next` → `in-progress`): [slice-v2-rundlauf](../done/slice-v2-rundlauf.md) liegt in `done/` und ist nach `main` gemergt (damit liegen die Tests, das Kapitel zu V2 und die *Stand*-Sätze auf `main`). **Eingetreten** (Merge `7a5dc585`). Worktree `/Development/odata-recorder-wt-v2err`, Zweig `slice-v2-fehlerobjekt` von `main`.

**Reihenfolge:** nach [slice-v2-adresse-schluessel](../done/slice-v2-adresse-schluessel.md) (in `done/`, gemergt `0b46b544`), **neben** [slice-v2-funktionsimport](../done/slice-v2-funktionsimport.md) statt nach ihm. Geändert gegenüber „der Code beginnt, wenn beide in `done/` und gemergt sind“ (Planner, 2026-12-01, Drift-Log der [Roadmap](../in-progress/roadmap.md)), wie beim Start des Funktionsimports neben der Adresse. Grund, geprüft an `git diff main...slice-v2-funktionsimport` (Stand `e3bc086c`, Review und Verifikation liegen, Fix-Runde committet): der Produktcode ist disjunkt (dort `src/adapters/driven/odata/csdl/`, `csdlv2/`, `src/hexagon/model/metadaten.go`, `outboundtest/` und `src/hexagon/services/mock/`, hier allein `src/adapters/driving/httpodata/` und `src/bootstrap/`; den Mock-Dienst ändert dieser Slice nicht, §3); die gemeinsamen Dateien ändern beide an verschiedenen Stellen: `tests/integration/v2_rundlauf_test.go` (dort `TestV2UnbekanntesSet` und der neue `TestV2Funktionsimport`, hier der Helfer `v2Fehlerobjekt` und die Erwartungen der Aufrufstellen), das Kapitel zu V2 (dort der Absatz zu den Antworten mit anderem Code, hier der Satz unter *Fehlerantworten*), `spec/spezifikation.md` (dort `SPEC-171`, `SPEC-174`, `LH-RB-01.a`, hier `SPEC-006`, `SPEC-170`, `SPEC-136`; beide legen eine Zeile in der Änderungs-Tabelle an, beim Merge bleiben beide). Die Kopplung ist eine des Inhalts, nicht des Texts: die Aufrufstelle in `TestV2Funktionsimport` gehört zur Menge von G8 (§1 *Übernimmt* Nr. 2). Wer zuerst gemergt ist, gilt; dieser Zweig nimmt `main` mit dem Funktionsimport vor seinem Handoff auf und fährt `make gates` neu (Übergangsregeln Nr. 5), damit G8 die Aufrufstelle führt; geht dieser Slice zuerst, gilt dasselbe für den anderen Zweig.

**Weitere gemeinsame Dateien** (beim Start geprüft, 2026-12-01): [slice-race-laufzeit-modell](../done/slice-race-laufzeit-modell.md) (`git diff main...slice-race-laufzeit-modell`, Stand `cbae3b42`) hat keine Datei mit dem Block oder mit §3 gemeinsam (dort unter `src/bootstrap/` allein `hilfspaket_import_test.go`). Die übrigen Slices, die `src/adapters/driving/httpodata/` oder `src/bootstrap/` ändern, liegen in `open/`.

**Vor dem ersten Code-Commit:** Vertrag, Raster und Tabelle liegen (Architect, 2026-12-01); `basis`, `schaetzung` und `marke` stehen im Block (Planner, 2026-12-01). Die Zeile zur Zusage „für gleichzeitigen Aufruf sicher“ ist G10 (Architect, 2026-12-01, §6); die Marke ist danach neu gesetzt.

**Größenmarke** (Teil des Architect):

```groessenmarke
pfad: src/adapters/driving/httpodata/server.go
pfad: src/adapters/driving/httpodata/fehler.go
pfad: src/adapters/driving/httpodata/antwort.go
pfad: src/adapters/driving/httpodata/fehlerform_test.go
pfad: src/bootstrap/fehlerform.go
pfad: src/bootstrap/fehlerform_test.go
pfad: src/bootstrap/lebenszyklus.go
pfad: tests/integration/v2_rundlauf_test.go
pfad: tests/integration/v2_mehrere_test.go
produktcode: 80
fakes: 0
basis: cc803ce0
schaetzung: 1125
marke: 1600
ersetzt: 1500 | Zeile G10 (nebenläufig) nach §6 vor dem ersten Code-Commit
```

Marke vor dem ersten Code-Commit neu gesetzt (`AGENTS.md` §3.14, `SPEC-128` Nr. 1): 12 Zeilen `andere` (G1 bis G9, N1 bis N3), eine `nebenläufig` (G10), `produktcode` 80, `fakes` 0 ergeben *S* = 1125 und *M* = 1600; keine Schnittfrage. Die ältere Marke 1500 (*S* = 1040, ohne G10) steht unter `ersetzt`. Metrik: Summe aus Einfügungen und Löschungen von `git diff --numstat cc803ce0..<letzter Commit des Slice>` über die Pfade des Blocks, Tests eingeschlossen. Nimmt der Zweig `main` mit dem Funktionsimport auf, zählt die Messung dessen Zeilen in `v2_rundlauf_test.go` mit (Stand `e3bc086c`: 42; `SPEC-128` Nr. 4 g); die Notiz zur Messung nennt sie getrennt. Bekommt die Tabelle nach §6 eine Zeile mehr, setzt der Planner die Marke vor dem ersten Code-Commit neu (`ersetzt` mit Grund). Kein Teil ist für einen Schnitt beim Handoff benannt.

**Messung beim Handoff** (Implementer, `git diff --numstat cc803ce0..<letzter Commit>` über die Pfade des Blocks): 697 von 1600, davon 42 Zeilen des Funktionsimports in `v2_rundlauf_test.go` aus dem Merge von `main` (`SPEC-128` Nr. 4 g), also 655 dieses Slice. Nach der Fix-Runde (F-1, zweiter Merge von `main` `0613327d`): 740 von 1600, davon 42 aus dem Merge, 698 dieses Slice. Außerhalb des Blocks, nicht gezählt: `src/bootstrap/version.go` 6, `src/bootstrap/export_test.go` 12, `src/bootstrap/version_wahl_test.go` 6 (§3).

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): nur vor dem Code und nur über der Schnittgrenze (`SPEC-128` Nr. 1).
- `in-progress` → `open` (blockiert): eine Randform ohne Ort, die der Architect nicht im laufenden Slice entscheiden kann, oder die Entscheidung verlangt eine neue ADR, die nicht `Accepted` ist.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Die DoD ist vollständig, Review und Verifikation ohne offenes HIGH oder MEDIUM, `make gates` ist grün, und die Closure-Notiz mit Lerneintrag liegt in §7.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- **Ort der Version:** der HTTP-Adapter kennt die Version nicht (`SPEC-175` Nr. 7), ein Teil der Fehler entsteht in ihm, und der Mock-Dienst ruft `SchreibeFehler` nach seinem Vertrag nie (`SPEC-195` Nr. 10). Wo die Form gewählt wird, ohne dass ein Dienst nach der Version verzweigt (`SPEC-175` Nr. 3), und ob die geltende Entscheidung [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) (sie löst [ADR-0011](../../adr/README.md) ab und übernimmt Ports, Satz je Service und Wahl im Composition Root unverändert) das trägt, war zu entscheiden. **Entschieden** (Architect, 2026-12-01, `SPEC-136` Nr. 8): der Composition Root, der den Satz je Version ohnehin wählt, gibt dem Adapter eine Funktion je Pfad; Adapter und Dienste kennen keine Version. **Keine neue ADR:** [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) trägt das (Wahl allein im Composition Root, kein Dienst verzweigt, Ports unverändert, das Modell wächst nicht); ersetzt wird eine Entscheidung der Spezifikation, nicht eine ADR. Die Ableitung der Form aus dem Satz zählt zur einen Stelle der Wahl (`SPEC-139` Nr. 11 b, berichtigt auf Review F-3; Fänger `TestVersionLiteraleAnEinerStelle` mit der Zeile `v2FormFuerSatz` in `versionStellen`) — **Ausgang:** entfallen: der Diff hält [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md), keine neue ADR (Review F-4, Verifikation: kein Port, Modell oder Dienst geändert, die Wahl allein im Root).
- **Menge der Fehler:** `SPEC-006` nennt den Mock-OData-Dienst. Zu entscheiden je Fall: Fehler des Mock-Dienstes, Abweisungen des HTTP-Adapters vor dem Dienst (rohes `#`, Grenzen, Herunterfahren), ein Pfad ohne Service, die Betriebsarten `record` und `replay` desselben Service, Antworten von `net/http` im Klartext. Entschieden: alles, was der Adapter unter dem Root eines V2-Service im Modus `mock` als Fehlerobjekt schreibt; der Rest sind N1 und N2 (§3) — **Ausgang:** entfallen: die Menge ist entschieden und gefangen (G1 bis G9), am Binary bestätigt (Verifikation, Probe mit 40 Anfragen).
- **Abweichung von der Form des Herstellers:** nach dem Handbuch von SAP (Stand 2611, `2026-12-01-sap-handbuch-odata-v2-abgleich`, gelesen, nicht gemessen) trägt der Dienst eigene Codes, `lang` `en-US` und `DataServiceVersion` `1.0`; der Vertrag sagt `lang` `de`, den Code des Recorders und das Kennzeichen `2.0` (`SPEC-172` Nr. 6 e und g). **Vorschlag** des Planners: beim Vertrag bleiben und die Folge im Handbuch nennen (ein Client, der Codes des Herstellers auswertet, wird nicht bedient); an einer Aufzeichnung prüfen, ob ein Connector an `lang` oder am Kennzeichen scheitert. **Architect, 2026-12-01:** beim Vertrag bleiben, nicht blockierend; **an den User** zur Kenntnis mit Empfehlung: Folge im Handbuch nennen, `lang` oder Kennzeichen erst ändern, wenn ein Connector daran nachweislich scheitert (eine Zeile im Schreiber) — **Ausgang:** weiter offen; Adresse: der User ([offene Entscheidungen](../observations/BEO-REPO/fehlerantwort-der-version-2-0-weicht-vom-dienst-des-herstellers-ab/observation.md) Nr. 55). **Beim Start** (Planner, 2026-12-01): Nr. 55 ist unbeantwortet; der Slice startet unter der **Annahme** der Empfehlung „beim Vertrag bleiben“ (Form nach `SPEC-172` Nr. 6 e und g, Folge im Handbuch). Antwortet der User anders, ändern sich der Schreiber `jsoncodecv2.SchreibeFehler` (nach dem Architect eine Zeile; außerhalb des Blocks und von §3, also eine Änderung des Plans) und die Erwartungen in G7 und G8; vor dem Merge liest der Integrationsschritt die Antwort. **Bei der Closure** (Planner, 2026-12-02): nicht blockierend. Geliefert ist die Form des Vertrags unter der Annahme, das Handbuch nennt Code, Sprachkennung und Kennzeichen als Folge (F-7, `73333321`); eine andere Antwort ist ein neuer Slice.
- **`target` entfällt** in der Form von V2 (`SPEC-172` Nr. 6 e); ein Client, der das Feld heute liest, findet es nicht mehr — **Ausgang:** eingetreten: `target` entfällt in der Form von V2, das Handbuch nennt die Folge (Verifikation, *Handbuch gegen Verhalten*).
- **Scheitern des Schreibens:** was der Client erhält, wenn `SchreibeFehler` selbst scheitert, der Kontext beendet ist oder die Anfrage `HEAD` ist. Entschieden: `SPEC-136` Nr. 8 (Raster unten) — **Ausgang:** entfallen: vor dem Code entschieden, gefangen von G4, N3 als Negativ mit Grund.
- **Umkehr der Fänger:** die Rundlauf-Zeilen B08, B11 und B12 und die Tests, die `SchreibeFehler` verbieten, ändern ihre Aussage; die Aussagen zu Status, Code und Korrelations-ID bleiben scharf (`BEO-REPO/ausgabeformat-wechsel-zieht-tests-ausserhalb-des-blocks-mit`) — **Ausgang:** eingetreten: `v2Fehlerobjekt` ist an jeder Aufrufstelle umgekehrt und vergleicht byte-genau, `v2GemeinsamesObjekt` hält den Rest (Review, Negativbefund `tests/integration/`).
- **Handbuch und Vertrag nach der Änderung** (`BEO-REPO/berichtigung-erreicht-nicht-jede-stelle`): jede Stelle, die das gemeinsame Objekt für Version `2.0` oder den *Stand* trägt, zieht im selben Commit nach — **Ausgang:** eingetreten: das Review fand `SPEC-139` Nr. 11 b und die abgelöste ADR im Plan (F-3, F-4) und zwei Lücken im Handbuch (F-5, F-7), alle geschlossen (`27f5b47f`, `73333321`). Fix-Runde (Review F-5, F-7): das Handbuch nennt die Randform `#` am Root und der absoluten Form und das Kennzeichen `2.0` als Folge (`73333321`).
- **Randformen** (`AGENTS.md` §3.12, §3.16): das Raster schreibt der Architect vor dem ersten Code-Commit; Operationen: Fehlerantwort je Entstehungsort und Betriebsart; Argumentarten: Methode `HEAD`, Anfrage ohne Service, mehrere Services verschiedener Versionen, Abbruch, Herunterfahren, Wiederholung — **Ausgang:** entfallen: das Raster stand vor dem Code, keine Zelle ist im Code entschieden (Review, Verifikation).
- **Zusage ohne Zeile** (Planner beim Start, 2026-12-01, `AGENTS.md` §3.10, §3.15): `SPEC-136` Nr. 8 sagt „Die Funktion ist für gleichzeitigen Aufruf sicher“, das Raster nennt es in der Zeile *Pfad zuordnen*, Spalte *Wiederholung*; die Tabelle in §3 hat dafür keine Zeile, weder einen Fänger (Klasse `nebenläufig`) noch ein akzeptiertes Negativ mit Grund (etwa: die Funktion hält keinen veränderlichen Zustand). Vor dem ersten Code-Commit entscheidet der Architect Zeile oder Negativ; eine neue Zeile ändert die Marke (§4). **Entschieden** (Architect, 2026-12-01): Zeile G10 mit Fänger, kein Negativ. Grund: die Fälle von G6 und G7 liegen ohnehin vor, sie gleichzeitig gegen eine Funktion zu fahren kostet wenige Zeilen, und `make test-race` meldet dann jeden geteilten Schreibzugriff, den ein Fall erreicht; ein Negativ ließe einen künftigen Cache ohne Sperre ungesehen. Marke neu (§4) — **Ausgang:** entfallen: G10 gefangen, je Mutation 10 von 10 Prozessen (Implementer, zwei Mutationen; Verifier VE).
- **Parallel zum Funktionsimport** (§4, *Reihenfolge*): dessen Zweig kann bis zum Merge weitere Änderungen an den gemeinsamen Dateien tragen; neue Hilfen dieses Slice im Paket `tests/integration` tragen ein eigenes Präfix (der Zweig dort legt dort keine neue Hilfe an, Stand `e3bc086c`). Die Summe beider (Fehlerform an der Aufrufstelle von `TestV2Funktionsimport`) belegt erst `make gates` nach dem zweiten Merge — **Ausgang:** eingetreten: der Funktionsimport ging zuerst nach `main`, dieser Zweig nahm `main` zweimal auf (`92f69edf`, `0613327d`), `make gates` grün auf `897039e4`. **Stand beim Handoff** (Implementer): der Funktionsimport ist zuerst gemergt; dieser Zweig hat `main` aufgenommen (Merge `92f69edf`, Konflikt allein in der Historie der Spezifikation), `TestV2Funktionsimport` ruft `v2Fehlerobjekt` mit der Form von V2 und ist grün. Nach dem Merge ist `TopProducts` im Dokument ein Funktionsimport: der neue Fall `HEAD` auf einen Fehler in `TestV2Methoden` nimmt `BestProducts` (`6b97a3ef`). Die neue Hilfe heißt `v2GemeinsamesObjekt`.

**Raster** (`AGENTS.md` §3.16; Architect, 2026-12-01).

| Operation | fehlender oder leerer Wert | unbekannter oder fremder Wert | `HEAD` | Abbruch | Herunterfahren | Wiederholung |
|---|---|---|---|---|---|---|
| Funktion rufen (Adapter) | `nil`: gemeinsame Form (`SPEC-136` Nr. 8) | `ok` falsch: gemeinsame Form (Nr. 8) | Kopfzeilen ohne Body (Nr. 8) | Kontextfehler: kein Aufruf (Nr. 9 a) | Form der Funktion, mit `Connection: close` (Nr. 8, 13 b) | je Antwort ein Aufruf (Nr. 8) |
| Pfad zuordnen (Root) | Pfad gleich dem Root: Service des Roots (`SPEC-195` Nr. 4) | kein Service: `ok` falsch (`SPEC-136` Nr. 8) | gilt nicht: die Methode geht nicht ein | gilt nicht: ohne Kontext | wie sonst: die Funktion hat keinen Zustand | gleichzeitig sicher (Nr. 8; G10) |
| Fehlerobjekt schreiben (V2) | gilt nicht: das Objekt stammt aus dem Code | Fehler des Schreibers: gemeinsame Form (Nr. 8) | wie oben | gilt nicht: ohne Kontext des Requests | wie oben | `SPEC-168` Nr. 9 |

| Zusatz | Entscheidung | Fänger |
|---|---|---|
| Modus `mock` | Form von V2 unter dem Root eines V2-Service | G5, G8 |
| Modus `record`, `replay` | gemeinsame Form (`SPEC-136` Nr. 8) | G5 |
| Modus `hybrid` | gilt nicht: startet mit einem V2-Service nicht (`SPEC-175` Nr. 5); für Services der Version `4.0` ist die Funktion nicht gesetzt | G5 |
| mehrere Services verschiedener Versionen | je Pfad sein Service (`SPEC-136` Nr. 8, `SPEC-175` Nr. 6) | G6, G9 |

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

**Closure** (Planner, 2026-12-02, Zweig `slice-v2-fehlerobjekt`; geprüfter Code-Stand `897039e4`, danach allein der Bericht der Verifikation in `c8d7ca46`; `main` `3f863dea` ist enthalten, `git merge main` bei der Closure: bereits aktuell). Geliefert (`LH-FA-17`, `LH-QA-05`):

- Jede Fehlerantwort, die der HTTP-Adapter unter dem Root eines V2-Service im Modus `mock` schreibt, trägt die Form von V2 (`error.code`, `message.lang`, `message.value`, kein `target`) mit `Content-Type: application/json;charset=utf-8` und `DataServiceVersion: 2.0`; Status, Code und Korrelations-ID bleiben, `HEAD` ohne Body. Die Form wählt der Composition Root je Pfad, Adapter und Dienste kennen keine Version (`SPEC-136` Nr. 8, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) unverändert).
- `record`, `replay`, ein Pfad ohne Service und ein V4-Service daneben behalten das gemeinsame Objekt byte-gleich (N1, G9); am Binary belegt.
- Handbuch-Satz mit Form, Folgen (`target`, Code, Sprachkennung, Kennzeichen) und Randformen (`#` am Root, absolute Form); die *Stand*-Sätze in `SPEC-006`, `SPEC-136` Nr. 8 und `SPEC-170` Nr. 2 sind entfernt.

**Prüfrunden** (je einmal):

- Review `2026-12-01-slice-v2-fehlerobjekt-review` (Stand `4fe7e785`): 0 HIGH, 1 MEDIUM (F-1, Pfad nur in Pfadform geprüft), 3 LOW (F-2 Zuordnung zweimal, F-3 `SPEC-139` Nr. 11 b, F-4 abgelöste ADR im Plan), 3 INFO. F-1, F-5 und F-7 in `73333321`, F-3 und F-4 in `27f5b47f`; F-2 als akzeptiertes Negativ des Architect (§3).
- Verifikation `2026-12-02-slice-v2-fehlerobjekt-verifikation` (Stand `897039e4`, nach der Fix-Runde): konform, F-1 bis F-4 geschlossen, sechs eigene Mutationen rot (VE in 10 von 10 Prozessen); V-1 (Name des Kennzeichens kanonisiert auf der Leitung) und V-2 (Form der Probe mit `nc`) sind INFO ohne Aktion.

**Gates:** `make gates` grün auf `897039e4` (Log des Implementers, gelesen von der Verifikation; `test` und `race` frisch). Für die Closure sind `make docs-check` und `make zeichen-check` gefahren. Nicht gefahren: `make gates` auf den Commits der Closure, `make gegenproben`; ein CI-Lauf liegt nicht vor.

**Größe** (`SPEC-128` Nr. 9; Messung aus dem Gate-Lauf auf `897039e4`): `Messpunkt slice-v2-fehlerobjekt: zeilen=13 nebenlaeufig=1 fakes=0 produktcode=80 schaetzung=1125 marke=1600 messung=740` (Stand `Ende`; 42 Zeilen davon aus dem Merge des Funktionsimports, `SPEC-128` Nr. 4 g); Produktcode von Hand 149 (Summe aus `--numstat` über die sechs Dateien des Produktcodes, davon 6 in `version.go` außerhalb des Blocks; erwartet 80). Ende ÷ *S* = 740 ÷ 1125 = 0,66; Auslastung 740 ÷ 1600 = 0,46: zwischen 0,45 und 1,00, keine Meldung an den Architect. Ohne die 42 fremden Zeilen läge sie bei 0,44; genannt, weil die Grenze knapp ist.

**Lerneintrag** (`modul-05-planning-harness.md` §Closure- und Lerneintrag-Regeln; keine Regel ist verkörpert, darum kein Anker):

- Neuer Sensor (`LH-FA-17`, `LH-QA-05`): `TestFehlerformPfad` liest das Request-Target über `http.ReadRequest` wie der Server, als Schleife über 17 Formen (Pfadform, Query, rohes `#`, Prozentkodierung, Punktsegmente, absolute Form, authority-form, `*`); eine Zusage „wie `Anfrage.Pfad`“ ist damit an jeder Form gefangen, nicht nur an der Pfadform.
- Gezählt, nicht verkörpert: Eine Regel, die der Root ohne Aufruf des Dienstes braucht, steht als zweite Kopie neben der des Dienstes; jede Kopie hält ihre Fallmenge gegen den Wortlaut, die Gleichheit fängt niemand (F-2, akzeptiertes Negativ).

**Register:** je eine Datei `evidence/slice-v2-fehlerobjekt.md` in `BEO-REPO/regel-in-zwei-adaptern-ohne-sensor` (F-2), `BEO-REPO/menge-ohne-ihre-positionen` (F-1, Achse *Form des Request-Targets*) und `BEO-REPO/berichtigung-erreicht-nicht-jede-stelle` (F-3, F-4). Neu an der Schwelle 3x: keiner (`regel-in-zwei-adaptern-ohne-sensor` steht bei 2, die übrigen lagen darüber und sind verkörpert).

**Paarungen:** Anker: kein Feld `liegt in`, nichts zu paaren. Folge-Slice: keiner genannt. Register: jede genannte Kennung besteht als Verzeichnis mit nicht leerem `evidence/`.

**Offen für den Integrationsschritt:** Merge nach `main`, danach `make gates` im Hauptbaum mit frisch ausgeführten Stufen `test` und `race`, `make gegenproben` samt Stempel, CI-Lauf nach einem Push auf Anweisung des Users. Offen mit Adresse: Nr. 55 beim User (§6, nicht blockierend).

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

**Vorgelagert — offene Beobachtungen sichten:** Register beim Start gesichtet (2026-12-01, `main` `0b46b544`; Zähler: die Dateien unter `evidence/`). Einschlägig: `BEO-REPO/vertrag-sagt-mehr-zu-als-ein-gate-prueft` (103×, verkörpert), denn so blieb die Zusage der Form ungeliefert stehen; `BEO-REPO/universalaussage-im-vertrag-ungeprueft` (21×, verkörpert) für „jede Fehlerantwort“ und „für gleichzeitigen Aufruf sicher“ (§6); `BEO-REPO/fix-deckt-die-genannte-mutation-nicht-die-klasse` (88×, verkörpert) für die Schleifen über `model.AlleCodes` und die vier Stellen; `BEO-REPO/berichtigung-erreicht-nicht-jede-stelle` (71×, verkörpert); `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (8×, offen, Lese-Schritt der nächsten Welle-Closure) für die Folgen `target` und Form des Herstellers im Handbuch; `BEO-REPO/handbuch-satz-breiter-als-das-verhalten` (1×, offen) für den Handbuch-Satz, der allein den Modus `mock` meint (N1); `BEO-REPO/bedingter-blockpfad-zaehlt-fremde-zeilen` (7×, geplant in [slice-groessenmarke-blockpfad](../open/slice-groessenmarke-blockpfad.md)) für die Messung in §4; `BEO-REPO/ausgabeformat-wechsel-zieht-tests-ausserhalb-des-blocks-mit` (5×, verkörpert) für die Leser in §3; `BEO-REPO/fixture-gleicht-dem-wert-der-mutation` (18×, verkörpert) für die Erwartungen am Binary. Kein offener Eintrag verlangt vor diesem Slice einen eigenen Slice.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
