# Slice slice-redaction-body-links: Geheimnisse in URLs innerhalb eines Bodys werden geschwärzt

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** ohne Welle, aus demselben Grund wie bei den Vorgängern [slice-redaction-orte](../done/slice-redaction-orte.md) und [slice-redaction-header-query](../in-progress/slice-redaction-header-query.md).

**Bezug:** `LH-QA-04` (Datensicherheit), `LH-FA-14` (Schutz sensibler Aufzeichnungsdaten), `LH-RB-04` (Schutz von Daten und Zugangsdaten). Keine ADR.

**Berührte Spec-Stellen:** `LH-FA-14.a` (samt *Redaction und Import*) in der Spezifikation · `SPEC-115` Nr. 8 (URL-Regel) · `SPEC-116` (Match-Key) · `SPEC-117` (Replayfähigkeit) · `SPEC-118` Nr. 13 · `SPEC-119` (`Parameter` der Pipeline) · `SPEC-135` Nr. 7 (Replay) · `SPEC-041` Nr. 11 (`harness/vertraege/`, Matrix M11 bis M13).
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie.

**Verantwortlich:** —

**Autor:** pt9912. **Datum:** 2026-11-30.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Ein Geheimnis unter einem gelisteten Query-Namen in einer URL, die in einem String eines JSON-Bodys steht, wird nicht mehr im Klartext gespeichert, und ein Client kann beim Abspielen weiterblättern.

**Entscheidung des fachlichen Owners** (User, 2026-11-30, Antwort „a und b, ja“): Slice B läuft nach A, beide vor `Accepted` des Lastenhefts; A hat der Planner in [slice-redaction-orte](../done/slice-redaction-orte.md) und [slice-redaction-header-query](../in-progress/slice-redaction-header-query.md) geschnitten. Dem User wurde B so genannt: Geheimnisse in Links werden geschwärzt, das Weiterblättern beim Abspielen bleibt, betroffene Antworten brauchen `REPLAY_REDACTED_BODIES=true`. Grundlage ist `2026-11-29-redaction-audit` §5.2.

**Liefert** (Regeln im Einzelnen: `SPEC-118` Nr. 13 mit der URL-Regel `SPEC-115` Nr. 8):

- In jedem JSON-String, der ein Wert ist, und im Text von `$value` wird der Wert hinter `?`, `&` oder `#` mit gelistetem Query-Namen und `=` ersetzt und die Benutzerangabe einer URL (`//…@`) entfernt, auch bei maskierten Schrägstrichen und Zeichen in der Escape-Schreibweise, streamend mit festem Speicher. Das trifft `@odata.nextLink`, `deltaLink`, `id`, `__next`, `uri` und künftige Annotationen ohne Namensliste.
- Der falsche Satz in `LH-FA-14.a`, Link-Annotationen seien über `REDACT_JSON_PATHS` schwärzbar, ist mit dem Vertrag berichtigt.

**Match-Key** (`record`, `replay`, Replay-Fallback in `hybrid` gleich; `mock` bildet keinen): ein Request-Body mit einer solchen URL trifft mit jedem Wert denselben Key (`key_redacted`); der Folge-Request zu einem ausgelieferten Link trifft den aufgezeichneten, weil der Wert unter dem Namen in der Query ohnehin zum Marker wird, roh oder `%XX`-kodiert.

**Folgen im Betrieb:** Das Blättern trifft beim Abspielen; die betroffene Seite gilt als geschwärzt und liefert ohne `REPLAY_REDACTED_BODIES=true` `ODR-E5008`. Der ausgelieferte Link trägt `[REDACTED]` im Parameter und keine Benutzerangabe; ein Client, der `[` und `]` in der Query abweist, kann ihm nicht folgen. Falschtreffer in Freitext mit `?code=` oder `//name@` sind möglich. Der Import übernimmt eine Property mit geschwärztem Link samt Marker. Bestehende Datenverzeichnisse behalten den Klartext und werden neu aufgezeichnet.

**Sendungen an diesen Slice** (Planner, 2026-11-30, `AGENTS.md` §3.13):

- aus den [offenen Entscheidungen](../offene-entscheidungen.md) Nr. 13: die Berichtigung der Handbuch-Sätze, die B falsch macht (DoD, Punkt 3), und die Zellen des Canary zu URLs im Body (DoD, Punkt 2);
- aus [slice-handbuch-record-replay](../done/slice-handbuch-record-replay.md) §6: der Befund F-10 (Query-Werte in Links innerhalb von Bodies);
- aus [slice-redaction-orte](../done/slice-redaction-orte.md) §1 und [slice-redaction-header-query](../in-progress/slice-redaction-header-query.md) §1: die URLs in Strings eines Bodys;
- aus [slice-redaction-header-query](../in-progress/slice-redaction-header-query.md) §6, offene Entscheidung 3 (Herkunft: Closure von [slice-redaction-orte](../done/slice-redaction-orte.md)): **bedingt**, allein bei einem Ja des Users auf [offene Entscheidungen](../offene-entscheidungen.md) Nr. 21: ein gelisteter Query-Name hinter `;` in der Query (`?x=1;access_token=…`) wird erkannt, in `raw_query` (`SPEC-115`) wie in der URL-Regel (Nr. 8 a) und damit auch in URLs eines Bodys, samt Fänger. Dann schreibt der Architect vor dem Code den Vertrag und zieht Tabelle, Raster und §6 nach (Zeile 3 führt heute „`;` beendet“ als Mutation), die Härtung gehört zu Liefer-Punkt 1 der DoD, und der Planner setzt die Marke danach. Ein `;` im Pfad vor dem `?` bleibt bestätigte Grenze. Ohne Ja gehört nichts davon zum Slice. Kommt ein Ja erst, wenn dieser Slice in `done/` liegt, geht der Fall an den Planner.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Die vier Formen von A: JSON-`$batch` und Eigenschaft im Pfad — [slice-redaction-orte](../done/slice-redaction-orte.md); Header mit URL und Query-Ausgangsliste — [slice-redaction-header-query](../in-progress/slice-redaction-header-query.md); B setzt sie voraus.
- Die vom Owner am 2026-11-30 bestätigten Klartext-Grenzen, auch innerhalb eines Links: Pfad und Schlüssel, `$filter`, Freitext ohne URL-Form, nicht gelistete Namen und die drei Fälle der URL-Regel aus §6 — Entscheidung, kein Code.
- Die weiteren Punkte aus `2026-11-29-redaction-audit` §5.4 (`$search`, `$apply`, Alias, JSON Patch, Name-Wert-Paare, kodierte Strings, EDMX, `$value` mit Schlüssel als Segment) — am 2026-11-30 als Klartext-Grenzen bestätigt ([offene Entscheidungen](../offene-entscheidungen.md) Nr. 14), kein Code.
- Umschreiben der Links auf die Adresse des Dienstes — ein anderer Vorgang als das Schwärzen; absolute Links bleiben bis auf die geschwärzten Werte, wie sie sind.
- Werte, die ein Client in `mock` oder `hybrid` schreibt — Entscheidung des Owners vom 2026-11-27 und 2026-11-28.
- Umschreiben bestehender Datenverzeichnisse — der Slice wirkt allein auf neue Aufzeichnungen.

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

Liefer-Punkte:

- [ ] **Redaction** (`LH-FA-14`, `LH-QA-04`): URLs in Strings eines JSON-Bodys werden nach dem Vertrag geschwärzt, streamend mit festem Speicher; Record und Replay bilden denselben Match-Key; ein Test folgt beim Abspielen mit `REPLAY_REDACTED_BODIES=true` einem geschwärzten Link und trifft den nächsten Austausch, ohne die Einstellung ist die Antwort `ODR-E5008`; je Zusage ein Test mit gesehener Mutation, bei der unbeschränkten Menge nach `AGENTS.md` §3.17.
- [ ] **Canary** (`LH-QA-04`, Nachweis zu `LH-RB-04`): `make test-security` führt die Zellen der URLs im Body (jede Annotation aus `2026-11-29-redaction-audit` §6 samt `__next` und `uri`, mit Query, Benutzerangabe und Fragment) mit dem Soll nach dem Vertrag von B (`SPEC-041` Nr. 11, M11 bis M13); die Zahlen in `SPEC-041` und `harness/README.md` stimmen, und die `*Stand:*`-Sätze der gelieferten Regeln in der Spezifikation und in `SPEC-041` sind nachgezogen.
- [ ] **Handbuch** (`LH-RB-04`), `make handbuch-check` grün: Im Kapitel *Aufzeichnen und Wiedergeben* sind berichtigt die Absätze *Query-Werte in Links innerhalb eines Bodys* und *Steht ein Link in einem Mitglied*, der Zusatz *nicht in Links im Body* in der Zeile der Query-Parameter unter *Geschwärzte Werte*, der Satz *Die Namen der Tabelle schützen nicht jede Stelle*, unter *Was unterstützt ist* die Zeile *Absolute Links* (unverändert gespeichert gilt dann nicht mehr für geschwärzte Werte) und, falls [slice-redaction-orte](../done/slice-redaction-orte.md) ihn nicht schon entfernt hat, der Punkt zu `url` unter *`$batch` als JSON*. Die Folgen aus §1 stehen dort; weitere Sätze, die B falsch macht, gehören dazu (`AGENTS.md` §3.9).

Ohne Zählung:

- [x] Vor dem ersten Code-Commit (Architect): Vertrag in der Spezifikation, der Satz in `LH-FA-14.a` berichtigt, `SPEC-041` fortgeschrieben, Raster in §6 gefüllt.
- [ ] `make gates` grün.
- [ ] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beleg-Stand zur Erstabnahme ([beleg-erstabnahme](../beleg-erstabnahme.md)) und Roadmap Zeile M7 nachgezogen (Planner, Closure): `LH-QA-04` und `LH-FA-14` verlieren *verletzt* nur, soweit die Messung aus §5 es trägt.
- [ ] Beobachtungs-Register (`../observations/`) fortgeschrieben — neues Verzeichnis `BEO-<KUERZEL>/<slug>/` oder eine weitere Datei in dessen `evidence/`; **kein Zaehler wird gesetzt**, er folgt aus den Dateien. Keine Beobachtung angefallen ist ebenfalls eine Antwort und wird in §7 notiert.
- [ ] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [ ] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen — im Repo **ohne** Wellen-Betrieb hier geprüft, im Repo **mit** Wellen von der nächsten Welle-Closure (auch für Slices ohne Wellen-Zugehörigkeit).

## 3. Plan (vor Code)

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8,
nicht die Antwort: Pfad-Berührung ist nicht hinreichend, und eine
Aussagen-Berührung steht hier gar nicht.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `spec/spezifikation.md`, `harness/vertraege/SPEC-041-test-security.md` | erledigt (Architect, vor dem Code) | Vertrag der Schwärzung im String, Berichtigung in `LH-FA-14.a`, Zellen M11 bis M13 |
| `src/hexagon/model/redaktor_url.go`, `redaktor.go`, `redaktor_json.go`, `redaktor_text.go` | update | URL-Regel aus [slice-redaction-header-query](../in-progress/slice-redaction-header-query.md) streamend in String und Text; `BodyRegeln.Parameter` |
| `src/hexagon/services/record/capture/`, `src/hexagon/services/replay/key.go`, `src/bootstrap/wurzel.go` | update | `Parameter` an Pipeline und Replay (`SPEC-119`, `SPEC-135` Nr. 7) |
| `src/hexagon/services/baselineimport/` | Test | Ketten mit geschwärztem Link und Property mit Teil-Marker; kein Produktcode (`LH-FA-14.a`) |
| Tests neben den genannten Dateien | neu / update | je Zusage Happy, Boundary, Negative (`LH-FA-14`); Rundlauf des Blätterns |
| `tests/e2e/sicherheit_canary_test.go`, `tests/e2e/sicherheit_suche_test.go`, `harness/README.md` | update | Zellen der Links |
| `docs/user/benutzerhandbuch.md` | update | DoD, Punkt 3 |

Leser des geänderten Verhaltens (`grep` unter `src/`, `tests/`, Architect 2026-11-30, vor A; die Aufrufer von `capture.Standard` hat der Planner nachgelesen): `RedigiereBody` rufen `capture/aufnahme.go` und `replay/key.go`; `capture.Standard` rufen `src/bootstrap/wurzel.go` und `src/hexagon/services/record/capture/konfig_test.go` (die neue Signatur ändert sie); `SPEC-041` Nr. 11 und `sicherheit_*_test.go`. Nach A liest der Implementer die Aufrufer erneut. Der Block gilt unter der Voraussetzung, dass [slice-redaction-header-query](../in-progress/slice-redaction-header-query.md) die URL-Regel als Byte-Leser gebaut hat; eine Marke setzt der Planner, wenn beide Teile von A in `done/` liegen.

**Tabelle *Zusage · Fänger*** (`AGENTS.md` §3.15; Architect; Testnamen sind Vorgaben):

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| 1 | Jeder Wert-String folgt der URL-Regel (Mitglied, Element, Wurzel, `@`-Annotation), in Request und Response; Mitgliedsnamen und ganz ersetzte Strings nicht (`SPEC-118` Nr. 13) | `TestRedigiereBodyURLStellen` (Schleife über die Stellen, mit Geheimnis-Pfad und gelistetem Namen) | nur Mitglieder; Name mitbehandelt; Elemente ausgenommen | andere |
| 2 | Jedes Zeichen der Regel (`?`, `&`, `#`, `=`, `/`, `@`, jeder Begrenzer, Namenszeichen) wirkt roh und in jeder Escape-Schreibweise gleich (Nr. 13 a) | `TestRedigiereBodyURLEscapes` (Menge der Zeichen × Schreibweisen, aus Bytewerten) | ein Escape zählt als gewöhnliches Zeichen | andere |
| 3 | Im Body gilt die Regel wie `SPEC-115` Nr. 8 im Profil *eingebettet*: Ergebnis gleich der Textregel für jeden Text des Alphabets bis zur Prüflänge, samt dem Zusammenwirken von Parameter und Benutzerangabe (`SPEC-115` Nr. 8 a, b, f) | `TestRedigiereBodyURLWieTextregel` (Orakel ohne Code des Lesers) | `;` beendet; Stringende beendet nicht | andere |
| 4 | Außerhalb des Ersetzten byte-gleich; Marker roh; das beendende Escape bleibt; Benutzerangabe samt Escapes entfällt (Nr. 13 b) | `TestRedigiereBodyURLBytegleich` | beendendes Escape verschluckt | andere |
| 5 | `applied` nur bei Änderung; zweite Anwendung gleich und `none` (Nr. 13 c) | `TestRedigiereBodyURLWiederholung` | Marker zählt als Änderung | andere |
| 6 | Unabhängig von der Zerlegung in Reads (`SPEC-118` Nr. 8) | `TestRedigiereBodyURLZerlegung` (jede Zweiteilung, einzelne Bytes) | Zustand je Read zurückgesetzt | andere |
| 7 | Fester Speicher bei langem String und langer Autorität; 4096 entfernt, 4097 bleibt, in Rohbytes außerhalb ersetzter Werte (Nr. 13 d) | `TestRedigiereBodyURLSpeicher` | String gepuffert; Grenze um eins | andere |
| 8 | Bei jedem Fehler steht kein Byte eines ersetzten Werts und kein zurückgehaltener Abschnitt im `dst` (`SPEC-118` Nr. 9) | `TestRedigiereBodyURLFehlerausgabe` (Abbruch, `syntax`, `utf8`, `zu_gross` an jeder Stelle) | Wert vor dem Fehler geschrieben | andere |
| 9 | `$value`-Text: nicht treffender Name folgt der Regel, treffender wird ganz ersetzt; `Zaehlung`, EDMX unverändert (Nr. 13, 13 e) | `TestRedigiereBodyURLText` | Text ausgenommen | andere |
| 10 | Ohne `Parameter` entfällt allein die Benutzerangabe (`SPEC-118` Kopf) | `TestRedigiereBodyURLOhneParameter` | leere Liste schaltet die Regel ab | andere |
| 11 | `Parameter` kommt in Pipeline, Record, Replay und Start-Verdrahtung an (`SPEC-119`, `SPEC-135` Nr. 7) | `TestAufnahmeParameter`, `TestReplayParameter`, Test der Wurzel | an einer Stelle leer | andere |
| 12 | Rundlauf: Aufzeichnen, Abspielen mit `REPLAY_REDACTED_BODIES=true`, dem Link folgen (Wert roh und `%XX`-kodiert) trifft den nächsten Austausch; ohne die Einstellung `ODR-E5008` | `TestRundlaufGeschwaerzterNextLink` | Parameter im Replay nicht ersetzt | andere |
| 13 | Request-Body mit URL: Key beim Record gleich beim Replay, anderer Wert trifft, `key_redacted` (`SPEC-116` Nr. 7) | `TestSchluesselURLImRequestBody` | Replay ohne `Parameter` | andere |
| 14 | Import: Kette mit geschwärztem Folge-Link endet wie ohne Schwärzung; Property und Schlüssel mit Teil-Marker werden übernommen (`LH-FA-14.a`) | `TestImportGeschwaerzterLink` | Teil-Marker als nicht beobachtet | andere |
| 15 | Matrix M11 bis M13 auf *geschwärzt*, Literale mit (`SPEC-041` Nr. 11) | `TestSicherheitMatrix` | Regel für Bodies entfernt | andere |
| 16 | Akzeptiert: URL in Mitgliedsnamen, kodierte URL, Benutzerangabe über der Grenze und die weiteren Fälle von `SPEC-115` *Ungeprüft* bleiben Klartext (Grund: Textregel ohne Dekodierung, fester Speicher; Folge: Wert gespeichert; Maß: die dort genannten Klassen) | Matrix M18, soweit dort geführt | — | andere |

**Größenmarke, Teil des Architect:**

```groessenmarke
pfad: src/hexagon/model/redaktor.go
pfad: src/hexagon/model/redaktor_json.go
pfad: src/hexagon/model/redaktor_text.go
pfad: src/hexagon/model/redaktor_url.go
pfad: src/hexagon/model/redaktor_url_test.go
pfad: src/hexagon/model/redaktor_test.go
pfad: src/hexagon/model/redaktor_text_test.go
pfad: src/hexagon/model/schluessel_test.go
pfad: src/hexagon/services/record
pfad: src/hexagon/services/replay
pfad: src/hexagon/services/baselineimport
pfad: src/bootstrap/wurzel.go
pfad: src/bootstrap/wurzel_test.go
pfad: tests/e2e
pfad: tests/integration
produktcode: 210
fakes: 0
```

Nach `SPEC-128` Nr. 1 ergibt das 16 Zeilen, *b* = 16, *S* = 1490 (Marke 2100): keine Schnittfrage. Unter `src/bootstrap/` nennt der Block Dateien statt des Verzeichnisses (Planner, 2026-11-30; [slice-expand-ausfuehrung](slice-expand-ausfuehrung.md) nennt das Verzeichnis, `SPEC-128` Nr. 11); legt der Implementer dort eine weitere Datei an oder ändert eine, ergänzt er sie im Block. Die Verzeichnisse `src/hexagon/services/record`, `src/hexagon/services/replay`, `tests/e2e` und `tests/integration` teilt der Block mit den beiden Teilen von A, die vor diesem Slice in `done/` liegen; unter `tests/integration` nennen [slice-expand-ausfuehrung](slice-expand-ausfuehrung.md) und [slice-v2-rundlauf](slice-v2-rundlauf.md) einzelne Dateien (`SPEC-128` Nr. 10 g).

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): [slice-redaction-orte](../done/slice-redaction-orte.md) (gemeinsamer Redaktor, Matrix des Canary, Handbuch-Kapitel) und danach [slice-redaction-header-query](../in-progress/slice-redaction-header-query.md) (URL-Regel) liegen in `done/`, der Architect ist fertig, der Planner hat die Größenmarke gesetzt, und kein anderer Slice der Gate-Kette oder des Handbuchs liegt in `in-progress/` ([Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln) Nr. 7).

**Größe:** Das Audit schätzt grob 700 bis 1000 Zeilen Diff; das ist keine Marke. Die Marke setzt der Planner nach dem Architect nach `SPEC-128`.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): Die Schwärzung verlangt eine eigene Regel im Import oder in der Coverage, die der Vertrag nicht nennt.
- `in-progress` → `open` (blockiert — Carveout?): Die Schwärzung lässt sich nicht mit festem Speicher oder nur mit Verlust des Weiterblätterns umsetzen, oder sie bricht den Import von Aufzeichnungen, die heute importierbar sind; die Frage geht an den User.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Die DoD ist vollständig, `make test-security` und `make gates` sind grün, Review und Verifikation liegen vor, der Zweig ist gemergt und die Closure-Notiz trägt den Lerneintrag. Weil B der letzte Härtungs-Slice ist, misst der Verifier die Zellen aus `2026-11-29-redaction-audit` §4.1, Stufe 1 bis 3, am gebauten Binary und nennt je Zelle das Ergebnis; was klar bleibt und weder bestätigte Grenze noch offene Frage ist, geht als Befund an den Planner. Danach, außerhalb der DoD: der Lasttest `abnahme` (`LH-QA-01`, Bedingung von M7) und im Integrationsschritt `make gegenproben` mit neuem Stempel.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

**Fragen an den Architect** (vor dem ersten Code-Commit, `AGENTS.md` §3.12):

1. Welche Strings — **Ausgang:** entschieden, `SPEC-118` Nr. 13: jeder Wert-String, Request wie Response, und der Text von `$value`; nicht Mitgliedsnamen (offene Entscheidung unten), `$count` (nur Ziffern), EDMX (offene Entscheidungen Nr. 14).
2. Grammatik — **Ausgang:** entschieden, `SPEC-115` Nr. 8 und `SPEC-118` Nr. 13 a bis e: Anfang `?`, `&`, `#`; Name einmal `%XX`-dekodiert; Ende `&`, `#`, im Body auch jeder Begrenzer; `;` beendet nicht und beginnt nichts (`;token=` gehört zum Pfad, bestätigte Grenze); Idempotenz und Zerlegung in Reads.
3. Benutzerangabe und Fragment — **Ausgang:** abgedeckt: die Benutzerangabe entfällt ohne Marker (ein Marker dort ergäbe keine gültige URL), das Fragment ist über `#` erfasst, soweit es `name=` trägt.
4. Import und Coverage — **Ausgang:** entschieden, `LH-FA-14.a` *Redaction und Import*: nicht beobachtet ist genau der Marker; ein Teil-Marker ist ein gewöhnlicher Wert, auch in einem Schlüssel; `@odata.id`, `editLink`, `__metadata.uri` liest der Import nicht; die Ketten enden wie ohne Schwärzung (heute schon `key_redacted` bei redigierter Folge-Query, nicht `link_redigiert`). Keine neue Regel im Import.
5. Replay — **Ausgang:** entschieden, `SPEC-118` Nr. 13: jeder Austausch, dessen Antwort sich änderte, braucht `REPLAY_REDACTED_BODIES=true`, auch unter `strict`; der Folge-Request trifft denselben Key, roh oder `%XX`-kodiert.

**Offene Entscheidungen** (`AGENTS.md` §3.13; keine blockiert den Start):

1. **Neue Klartext-Fälle**: URL in einem Mitgliedsnamen; URL `%XX`- oder HTML-kodiert in einer anderen; Benutzerangabe mit unkodiertem `/`, `?`, `#` oder über 4096 Bytes. Dieselbe Frage steht in [slice-redaction-header-query](../in-progress/slice-redaction-header-query.md) §6. — **Ausgang:** entschieden (User, 2026-11-30): anerkannte Klartext-Grenzen, `LH-FA-14.a` und Lastenheft `LH-FA-14` Out-of-Scope.
2. **Gelisteter Query-Name hinter `;`** (bedingte Sendung in §1): härten oder Klartext-Grenze? — **Ausgang:** offen; **Adresse:** der User, [offene Entscheidungen](../offene-entscheidungen.md) Nr. 21. Der Planner liest die Antwort beim Start.

**Risiken** (Ausgang bei der Closure):

- Mehr Antworten als erwartet gelten als geschwärzt (jeder Link mit `?key=`, `?code=` oder `?sig=`), und das Abspielen verlangt häufig `REPLAY_REDACTED_BODIES=true`.
- Der Import bricht oder maskiert Werte, die bisher übernommen wurden.
- Die Menge der Schreibweisen ist unbeschränkt; die Härtung deckt die gemessenen Formen, nicht die Klasse (`BEO-REPO/fix-deckt-die-genannte-mutation-nicht-die-klasse`, `BEO-REPO/unbeschraenkte-menge-ohne-benannte-pruefgrenze`).
- Der Leser in jedem String verschlechtert den Durchsatz; der Lasttest misst Replay und Mock, nicht das Aufzeichnen.
- Ein Handbuch-Satz bleibt falsch stehen (`BEO-REPO/berichtigung-erreicht-nicht-jede-stelle`).

**Randformen** (`AGENTS.md` §3.16):

| Operation | fehlender Wert | leerer Wert | unbekannter oder fremder Wert | Abbruch | Wiederholung |
|---|---|---|---|---|---|
| URL im String eines Bodys schwärzen | ohne Anfang oder `//` unverändert (`SPEC-115` Nr. 8 a, b); `Parameter` leer (`SPEC-118` Kopf) | leerer String unverändert; `?token=` wird Marker (`SPEC-115` Nr. 8 a) | nicht gelisteter Name bleibt; ungültiges `%XX` im Namen: unverändert verglichen (Nr. 8 a) | `SPEC-118` Nr. 7, 9 | `SPEC-118` Nr. 13 c |
| Match-Key des Folge-Requests bilden | Client lässt den Parameter weg: anderer Key (`SPEC-116` Nr. 4) | `token=` wird Marker (`SPEC-115` Nr. 4) | anderer Wert: gleicher Key (`SPEC-118` Nr. 13, Folge) | `SPEC-135` Nr. 7 c | gleiche Folge-Requests: Wahl nach `SPEC-135` Nr. 9 |
| Geschwärzten Body abspielen | `REPLAY_REDACTED_BODIES` ungesetzt: `ODR-E5008` (`SPEC-083`, `SPEC-117`) | leer ist der Default (`SPEC-110` Nr. 1) | fremder Wert: `ODR-E2001` (`SPEC-110` Nr. 3) | gilt nicht: ausgeliefert wie jeder gespeicherte Body (`SPEC-135` Nr. 12) | `SPEC-135` Nr. 9 |
| Geschwärzten Body importieren | kein Link: nichts anders (`LH-FA-14.a`) | Property genau der Marker: nicht beobachtet (`LH-FA-14.a`) | Teil-Marker, auch im Schlüssel: gewöhnlicher Wert (`LH-FA-14.a`) | gilt nicht: der Import-Abbruch ist unverändert (`SPEC-127`) | gilt nicht: die Wiederholung eines Imports ist unverändert (`SPEC-127`) |

**Zusatztabelle** (Paare und Modi):

| Fall | Entscheidung | Fänger |
|---|---|---|
| gelisteter JSON-Name oder Geheimnis-Pfad und URL im String | ganzer String wird Marker (`SPEC-118` Nr. 13) | Zeile 1 |
| ersetzter Wert und späterer Verstoß | Body verworfen, kein Byte des Werts (`SPEC-118` Nr. 9) | Zeile 8 |
| `record` | Regel in beiden Richtungen | Zeilen 11, 13, 15 |
| `replay` | gleicher Key, Auslieferung nur mit der Einstellung | Zeilen 12, 13 |
| `mock` | gilt nicht: kein Match-Key, Geschriebenes wird nicht redigiert (`SPEC-053`) | akzeptiertes Negativ |
| `hybrid` | Replay-Fallback wie `replay`; Upstream-Fallback speichert nichts | Zeile 13 (gemeinsamer Aufruf; ohne eigenen Fall am Modus: akzeptiert) |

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

Noch offen.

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

**Vorgelagert — Sub-Area-Wahl prüfen:** Berührt ist allein die deklarierte Sub-Area `*` (Kürzel `REPO`, `harness/conventions.md`).

**Vorgelagert — offene Beobachtungen sichten** (Zähler = Dateien unter `evidence/`, Stand 2026-11-30):

- `BEO-REPO/luecke-gegen-die-anforderung-erst-beim-beschreiben-gefunden` (1×, offen): der Anlass der Härtung.
- `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (3×, offen): Schwelle erreicht, Ausgang beim Lese-Schritt der nächsten Welle-Closure.
- Verkörpert und hier einschlägig: `BEO-REPO/fix-deckt-die-genannte-mutation-nicht-die-klasse` (85), `BEO-REPO/unbeschraenkte-menge-ohne-benannte-pruefgrenze` (43), `BEO-REPO/menge-ohne-ihre-positionen` (31), `BEO-REPO/berichtigung-erreicht-nicht-jede-stelle` (64), `BEO-REPO/schreiber-und-leser-nicht-als-paar-geprueft` (3).

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
