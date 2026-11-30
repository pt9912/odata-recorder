# Slice slice-redaction-orte: Redaction an den Orten, an denen ein konfiguriertes Geheimnis im Klartext liegen bleibt

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** ohne Welle. Dieser Slice und [slice-redaction-body-links](slice-redaction-body-links.md) haben keine Closure-Bedingung, die mehr beobachtet als ihre DoD: Der neue Lasttest und das Urteil über `LH-QA-04` sind Bedingungen des Meilensteins M7 und stehen in der [Roadmap](../in-progress/roadmap.md) (Baseline-Regelwerk `modul-06-roadmap.md` §Wann Arbeit eine Welle braucht).

**Bezug:** `LH-QA-04` (Datensicherheit), `LH-FA-14` (Schutz sensibler Aufzeichnungsdaten), `LH-RB-04` (Schutz von Daten und Zugangsdaten). Keine ADR.

**Berührte Spec-Stellen:** `LH-FA-14.a` und `LH-FA-01.a` in der Spezifikation · `SPEC-045` und `SPEC-046` (Matrix der Replayfähigkeit, Capture) · `SPEC-115` Nr. 3 und 8 (URL-Header, URL-Regel) · `SPEC-116` Nr. 5 (Vary) · `SPEC-118` Nr. 3, 12 (`$batch`, Geheimnis-Pfad) · `SPEC-119`, `SPEC-121` Nr. 5, `SPEC-135` Nr. 7 und 13 (Aufrufer) · `SPEC-084` (Ausgangsliste der Query) · `SPEC-041` Nr. 4 bis 6 und 11 (`harness/vertraege/`, Security-Tests).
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

**Ziel:** Beim Aufzeichnen legt der Dienst in den vier Formen unten keinen Klartext eines gelisteten Geheimnisses mehr ab, und Record und Replay bilden weiter denselben Match-Key.

**Entscheidung des fachlichen Owners** (User, 2026-11-30, Antwort „a und b, ja“): Die Härtung läuft in zwei Slices, A (dieser) und B ([slice-redaction-body-links](slice-redaction-body-links.md)), beide vor `Accepted` des Lastenhefts. Grundlage ist `2026-11-29-redaction-audit` (§4.1, §5.1, §5.4, §6). Dem User wurde Slice A so genannt: JSON-`$batch` nicht mehr speichern, einzelne Eigenschaft `password`/`secret`, Kopfzeilen mit Adressen, Query-Standardliste.

**Die vier Formen** (Regeln im Einzelnen in der Spezifikation, Vorschlag aus `2026-11-29-redaction-audit` §5.1):

1. **`$batch` als JSON** wird in beiden Richtungen nicht gespeichert, wie ein unbekannter Medientyp (`SPEC-118` Nr. 3).
2. **Eigenschaft im Pfad.** Nennt ein Pfadsegment ab dem zweiten einen gelisteten JSON-Namen, wird in Anfrage und Antwort jeder String des Bodys geschwärzt und eine Zahl verwirft ihn (`SPEC-118` Nr. 12).
3. **Header mit URL.** In `Location`, `Content-Location`, `Link`, `Refresh`, `OData-EntityId`, `OData-Location`, `Referer` und `X-Original-URL` werden die Werte gelisteter Parameter (auch im Fragment) geschwärzt und die Benutzerangabe entfernt (`SPEC-115` Nr. 3, 8). `X-Original-URL` nennt `2026-11-29-redaction-audit` §3.2 als Klartext, §5.1 nicht; er gehört zu den Kopfzeilen mit Adressen.
4. **Query-Ausgangsliste** zusätzlich mit `password`, `passwd`, `secret`, `refresh_token` (`SPEC-084`).

**Match-Key** (`record`, `replay`, Replay-Fallback in `hybrid` gleich, weil beide Seiten denselben Pfad und dieselben Listen übergeben; `mock` bildet keinen Key und redigiert nicht): ein JSON-`$batch` hat keinen Key; ein Request unter einem Geheimnis-Pfad trifft mit jedem Wert denselben Key (`key_redacted`); Anfragen, die sich allein in den neuen Query-Namen unterscheiden, teilen den Key; ein URL-Header wirkt nur als Vary-Header.

**Folgen im Betrieb:** Ein aufgezeichneter JSON-`$batch` ist nicht abspielbar (`ODR-E5001`), die Weiterleitung bleibt unverändert; Antworten unter einem Geheimnis-Pfad, auch ihre Fehler-Bodies, brauchen `REPLAY_REDACTED_BODIES=true`; trägt eine Navigation oder Aktion ab dem zweiten Segment einen gelisteten Namen, gilt dasselbe, und ein Body mit Zahlen wird dort nicht gespeichert; die Benutzerangabe eines URL-Headers fehlt auch beim Abspielen; bestehende Datenverzeichnisse behalten den Klartext und werden neu aufgezeichnet, und Anfragen mit betroffenen Werten finden alte Aufzeichnungen nicht mehr.

**Sendungen an diesen Slice** (Planner, 2026-11-30, `AGENTS.md` §3.13):

- aus den [offenen Entscheidungen](../offene-entscheidungen.md) Nr. 13: die Berichtigung der Handbuch-Sätze, die A falsch macht (DoD, Punkt 3), und die Erweiterung des Canary-Tests nach `2026-11-29-redaction-audit` §6 (DoD, Punkt 2);
- aus den offenen Entscheidungen Nr. 14, soweit am 2026-11-30 bestätigt: die Klartext-Grenzen in `LH-FA-14.a` (DoD, erster Punkt ohne Zählung);
- aus [slice-handbuch-record-replay](../done/slice-handbuch-record-replay.md) §6: die Befunde V-1 (Einzel-Property), V-2 (`$batch` als JSON) und V-3 (Benutzerangabe und Fragment in `Location`).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Query-Werte in URLs innerhalb von Strings eines Bodys (`@odata.nextLink`, `__next`, `uri` und verwandte; Befund F-10) — [slice-redaction-body-links](slice-redaction-body-links.md); ein eigener Mechanismus (streamender Leser in jedem String) mit eigener Folge für das Abspielen.
- `token`, `code`, `key`, `sig`, `authorization`, `cookie` in die Ausgangsliste der JSON-Namen — oft Fachfelder; ein Objekt darunter verwirft den Body, ein geschwärzter Schlüssel bricht den Import (`2026-11-29-redaction-audit` §5.1, nicht empfohlen). Der Betreiber ergänzt sie selbst.
- Die vom Owner am 2026-11-30 bestätigten Klartext-Grenzen: Pfad und Schlüssel, `$filter`, Freitext, nicht gelistete Namen — kein Code; sie werden dokumentiert und im Canary als *akzeptiert Klartext* geführt.
- Die nicht bestätigten Punkte aus `2026-11-29-redaction-audit` §5.4 (`$search`, `$apply`, Parameter-Alias, Alias aus `$compute`, JSON Patch, Name-Wert-Paare, kodierte Strings, EDMX, `$value` mit Schlüssel als Segment) — offen beim User ([offene Entscheidungen](../offene-entscheidungen.md) Nr. 14); der Slice ändert an ihnen nichts.
- Strukturelles Schwärzen des JSON-`$batch` — mehr Code für ein Format eines Soll-Merkmals, das nicht zur ersten Abnahme gehört (`2026-11-29-redaction-audit` §5.1, Alternative). Die Ausführung von `$batch` im Mock gehört [welle-expand-batch](../welle-expand-batch.md).
- Werte, die ein Client in `mock` oder `hybrid` schreibt — Entscheidung des Owners vom 2026-11-27 und 2026-11-28.
- Umschreiben bestehender Datenverzeichnisse — der Slice wirkt allein auf neue Aufzeichnungen; ein Migrationswerkzeug wäre ein anderer Vorgang.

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

- [ ] **Redaction** (`LH-FA-14`, `LH-QA-04`): die vier Formen aus §1 wirken im Aufzeichnen, und Record, Replay und der Replay-Fallback in `hybrid` bilden denselben Match-Key; je Zusage ein Test mit gesehener Mutation (`AGENTS.md` §3.10, §3.15).
- [ ] **Canary** (`LH-QA-04`, Nachweis zu `LH-RB-04`): `make test-security` führt die Matrix nach `SPEC-041` Nr. 11 (nach `2026-11-29-redaction-audit` §6): Orte als literale Liste, über die Namenslisten gekreuzt, jede Zelle mit Soll *geschwärzt*, *verworfen* oder *Klartext* mit Grund (bestätigte Grenze, ungeprüft oder noch nicht geliefert), dazu die Folgephasen Import, Workspace, Snapshot und Replay; die Zellenzahlen in `SPEC-041` und in `harness/README.md` stimmen, der Satz *Stand* dort und die `*Stand:*`-Sätze der gelieferten Regeln in der Spezifikation sind nachgezogen.
- [ ] **Handbuch** (`LH-RB-04`), `make handbuch-check` grün: Im Kapitel *Aufzeichnen und Wiedergeben* sind berichtigt die Absätze *Einzelne Property ohne `$value`*, *`$batch` als JSON* und *`Location` und `Content-Location`*; in der Tabelle unter *Geschwärzte Werte* die Zeile der Query-Parameter; der Absatz *Nicht geschwärzt werden außerdem* (andere Header, andere Query-Parameter, dazu die bestätigte Grenze Freitext); beim Abspielen der Punkt zu `Location`; unter *Was unterstützt ist* die Zeile *Bodies* (`$batch` als JSON); der Satz *Die Namen der Tabelle schützen nicht jede Stelle*. Das Handbuch sagt, dass bestehende Datenverzeichnisse den Klartext behalten und neu aufzuzeichnen sind. Weitere Sätze, die A falsch macht (etwa in *Welche Antwort beim Abspielen kommt* und unter *Fehlerbilder*), gehören dazu (`AGENTS.md` §3.9).

Ohne Zählung:

- [x] Vor dem ersten Code-Commit (Architect): Vertrag der vier Formen in der Spezifikation, `SPEC-041` fortgeschrieben, die bestätigten Klartext-Grenzen mit Grund in `LH-FA-14.a`, Raster in §6 gefüllt.
- [ ] `make gates` grün.
- [ ] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beleg-Stand zur Erstabnahme ([beleg-erstabnahme](../beleg-erstabnahme.md), *Redaction*) und Roadmap Zeile M7 nachgezogen (Planner, Closure); `LH-QA-04` und `LH-FA-14` bleiben bis zur Closure von B nicht belegt.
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
| `spec/spezifikation.md`, `harness/vertraege/SPEC-041-test-security.md` | erledigt (Architect, vor dem Code) | Vertrag der vier Formen, Matrix des Canary, Grenzen in `LH-FA-14.a` |
| `src/hexagon/model/redaction.go`, `redaktor.go`, `redaktor_json.go`, `redaktor_text.go`, neu `redaktor_url.go` | update / neu | URL-Regel und URL-Header; Geheimnis-Pfad; `$batch` mit JSON-Typ; Feld `Pfad` |
| `src/hexagon/services/record/capture/` (`pipeline.go`, `aufnahme.go`), `src/hexagon/services/record/ende.go` | update | `Pfad` in beiden Richtungen (`SPEC-119`, `SPEC-121` Nr. 5) |
| `src/hexagon/services/replay/key.go`, `antwort.go` | update / prüfen | derselbe `Pfad` wie beim Aufzeichnen (`SPEC-135` Nr. 7); URL-Header in der Antwort (Nr. 13) |
| `src/bootstrap/konfig_werte.go` | update | Ausgangsliste der Query-Namen |
| Tests neben den genannten Dateien, `src/bootstrap/m4_konfig_klassen_test.go` | update / neu | je Zusage Happy, Boundary, Negative (`LH-FA-14`); der Konfigurationstest liest die Listen |
| `tests/e2e/sicherheit_canary_test.go`, `tests/e2e/sicherheit_suche_test.go`, `tools/harness/test-security.sh`, `harness/README.md` | update | Matrix, Zählprüfung, Testnamen, Zeile des Ziels |
| `docs/user/benutzerhandbuch.md` | update | DoD, Punkt 3 |

Leser des geänderten Verhaltens (`grep` unter `src/`, `tests/`, `harness/vertraege/`, Planner 2026-11-30): `RedigiereBody` rufen allein `capture/aufnahme.go` und `replay/key.go`; `SPEC-041` Nr. 4, 6 und `sicherheit_suche_test.go` tragen die Zahlen der Listen und Stellen (9 Query-Namen, 94 Stellen), `harness/README.md` die 94; unter `tests/` und `src/` fand die Suche keine Anfrage mit `password=`, `passwd=`, `secret=` oder `refresh_token=` in der Query. Die Liste ist keine Messung der Leser; Architect und Implementer ergänzen sie.

**Schnitt-Vorschlag des Architect** (`AGENTS.md` §3.14, `SPEC-128` Nr. 1): Als Ganzes liegt der Plan über der Schnittgrenze (29 Zeilen, *a* = 0, *b* = 29, *f* = 1, *p* = 265, *S* = 2785). Naht: **I** Bodies (Formen 1 und 2, Matrix des Canary; Zeilen `I`, 15 Zeilen, *f* = 1, *p* = 115, *S* = 1515) und **II** Header und Query (Formen 3 und 4, Zahlen in `SPEC-041` Nr. 4; Zeilen `II`, 14 Zeilen, *f* = 0, *p* = 150, *S* = 1270). Beide Teile liegen unter der Grenze und teilen keinen Produktmechanismus; II stellt in der Matrix aus I allein das Soll seiner Zellen um. Reihenfolge I, II, dann [slice-redaction-body-links](slice-redaction-body-links.md), das die URL-Regel aus II und die Matrix aus I nutzt. Handbuch (DoD, Punkt 3): zu I gehören *Einzelne Property ohne `$value`*, *`$batch` als JSON*, die Zeile *Bodies* und der Satz zu den Datenverzeichnissen; zu II die Sätze zu `Location`, Query-Parametern und anderen Headern; *Nicht geschwärzt werden außerdem* und *Die Namen der Tabelle schützen nicht jede Stelle* ändern beide. Den Schnitt setzt der Planner.

**Tabelle *Zusage · Fänger*** (`AGENTS.md` §3.15; Architect; Testnamen sind Vorgaben, die der Implementer im Plan nachzieht; Orakel und Erwartungen entstehen im Test ohne Code der Redaction):

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| I1 | JSON auf einem Pfad mit Segment `$batch` ist `unsafe`/`typ` ohne Ausgabe: jede Stelle des Segments, `%24batch`, jede Schreibweise, `application/json` mit Parameter und `+json`, auch auf `/$batch/password`; `batch`, `$batchx`, `x$batch` treffen nicht (`SPEC-118` Nr. 3) | `TestRedigiereBodyBatchJSON` (Schleife Segmentform × Stelle × Typ, kaputtes JSON darunter) | Regel entfernt; nur letztes Segment; ohne Dekodierung; Schreibweise beachtet | andere |
| I2 | Leere Eingabe auf `$batch` bleibt `none`; `multipart/mixed` bleibt `typ` (`SPEC-118` Nr. 2, 3) | `TestRedigiereBodyBatchLeerUndMultipart` | `$batch` vor der Leerprüfung | andere |
| I3 | Geheimnis-Pfad: Segment ab dem zweiten, das erste nie, leere zählen nicht, Klammer abgeschnitten, `%XX` (auch ungültig), Schreibweise, `$`-Segmente nie, eigene Muster; leerer `Pfad` ohne Wirkung (`SPEC-118` Nr. 12) | `TestRedigiereBodyGeheimnisPfad` (Segmentform × Stelle × Muster, beide Seiten der Position) | erstes Segment zählt; Klammer nicht abgeschnitten; nur letztes Segment | andere |
| I4 | Im Geheimnis-Pfad wird jeder Wert-String jeder Tiefe zum Marker (Mitglied, Element, Wurzel, Hülle `d`, Fehler-Body); `null` und Wahrheitswerte bleiben (`SPEC-118` Nr. 12 a) | `TestRedigiereBodyGeheimnisPfadStrings` | nur Wurzel-Mitglieder; Elemente ausgenommen; Wurzel-String ausgenommen | andere |
| I5 | Eine Zahl im Geheimnis-Pfad ist `nichtstring` an jeder Stelle und Tiefe; die Namensregel gilt daneben (Objekt unter gelistetem Namen bleibt `nichtstring`) | `TestRedigiereBodyGeheimnisPfadZahl` | Zahl geht durch; Namensregel durch Pfadregel ersetzt | andere |
| I6 | Ein Mitglied mit `@`-Anfang samt Teilbaum ist ausgenommen, die Namensregel gilt dort; danach gilt die Pfadregel wieder (`SPEC-118` Nr. 12 a) | `TestRedigiereBodyGeheimnisPfadAnnotation` (Zahl und String vor, in und nach dem Teilbaum) | Ausnahme entfernt; Ausnahme bleibt nach dem Teilbaum an | andere |
| I7 | `$value`-Text im Geheimnis-Pfad wird ganz ersetzt (`/…/secret/pw/$value`); `$count` und `$metadata` unverändert (Nr. 12 b, c) | `TestRedigiereBodyGeheimnisPfadText` | nur der Name vor `$value` zählt; Zählung ersetzt | andere |
| I8 | Status `applied` nur bei Änderung; zweite Anwendung `none` (`SPEC-118` Nr. 8) | `TestRedigiereBodyGeheimnisPfadWiederholung` | Marker zählt als Änderung | andere |
| I9 | Record übergibt `Pfad` für Request und Response, Pipeline reicht ihn an den Redaktor (`SPEC-119` Nr. 8, `SPEC-121` Nr. 5) | `TestAufnahmePfadJeRichtung` (beide Aufrufstellen) | `Pfad` nur bei Response; Pipeline lässt ihn weg | andere |
| I10 | Replay übergibt denselben `Pfad`: Key wie beim Record, anderer Wert derselben Eigenschaft trifft, `key_redacted`; JSON-`$batch` ist `ODR-E5001` (`SPEC-135` Nr. 7 c), auch als Replay-Fallback in `hybrid` | `TestReplayPfadWieRecord` (Rundlauf Aufzeichnen und Abspielen im Paket `integration` oder `replay`) | `Pfad` in `key.go` leer | andere |
| I11 | Ein JSON-`$batch` wird unverändert weitergeleitet; der Exchange ist `failed`, auch bei totem Upstream (`ODR-E4001`) (`SPEC-118` Nr. 3) | `TestRecordBatchJSONWeiterleitung` | Weiterleitung hängt an der Aufnahme | andere |
| I12 | Matrix: Zellenzahlen als Literale je Soll, Namensmengen gleich den wirksamen Listen (`SPEC-041` Nr. 11 a, b) | `TestSicherheitMatrix` (Zählteil) | eine Zeile oder ein Name fehlt | andere |
| I13 | Matrix: jede Zelle hat ihr Soll am Binary; Spurwerte je Austausch und Klartext-Zellen anwesend (`SPEC-041` Nr. 11 b, c) | `TestSicherheitMatrix` | Redaction einer Zeile entfernt; Klartext-Zelle nicht gesendet | andere |
| I14 | Matrix: nach Import, Workspace, Snapshot und Replay steht kein Wert *geschwärzt* oder *verworfen* in Artefakten und Antworten (`SPEC-041` Nr. 11 d) | `TestSicherheitMatrix` (Folgephasen) | Kontrollen der Phasen; Phase ausgelassen | andere |
| I15 | Akzeptiert: Navigation oder Aktion mit gelistetem Namen ab dem zweiten Segment wird mitgeschwärzt, Zahlen verwerfen den Body (Grund: der Pfad allein unterscheidet sie nicht von der Eigenschaft; Folge: nur mit `REPLAY_REDACTED_BODIES` oder nicht abspielbar; Maß: jede solche Navigation) | benanntes Negativ (`SPEC-118` Nr. 12, Entscheidung) | — | andere |
| II1 | URL-Header: die acht Namen, jede Schreibweise, Request und Response; ein neunter Header bleibt (`SPEC-115` Nr. 3) | `TestRedigiereHeaderURLHeader` (Schleife über die Menge) | ein Name fehlt | andere |
| II2 | Parameter: Anfang `?`, `&`, `#`; Name `%XX`, ungültig, ohne `=`; leerer Wert; Ende `&`, `#`, Textende; `;`, `,`, `'`, `?` beenden nicht (`SPEC-115` Nr. 8 a) | `TestURLRegelParameter` (Alphabet bis zur Prüflänge, Orakel ohne Code der Regel) | `;` beendet; `#` kein Anfang; Name ohne Dekodierung | andere |
| II3 | Benutzerangabe entfällt bis zum letzten `@`, ohne Marker, auch relativ `//`; ohne `@` unverändert (Nr. 8 b) | `TestURLRegelBenutzerangabe` | Marker statt Entfernen; erstes `@` | andere |
| II4 | Grenzen: Abschnitt 4096 entfernt, 4097 bleibt; Name am Dreifachen des längsten Parameters (Nr. 8 d) | `TestURLRegelGrenzen` | Grenze um eins verschoben | andere |
| II5 | Profile: einzeln (Wert mit Leerzeichen ganz ersetzt) gegen eingebettet (`Link`, `Refresh`: jeder Begrenzer beendet, `rel=` bleibt, mehrere URLs) (Nr. 8 c) | `TestURLRegelProfile` (Begrenzer × Header) | Profile vertauscht | andere |
| II6 | `REDACT_HEADERS` geht vor; ein geänderter URL-Header ist nicht „redigiert“ (`SPEC-115` Nr. 3, 5) | `TestRedigiereHeaderVorrang` | URL-Regel vor der Liste | andere |
| II7 | Wiederholung ohne Änderung (Nr. 8 e) | `TestURLRegelWiederholung` | Marker zählt als Änderung | andere |
| II8 | Vary: ein URL-Header geht redigiert in den Key; anderes Geheimnis, gleicher Key (`SPEC-116` Nr. 5) | `TestMatchKeyVaryURLHeader` | Key aus dem Rohwert | andere |
| II9 | Replay liefert URL-Header mit Marker und ohne Benutzerangabe aus (`SPEC-135` Nr. 13) | `TestReplayURLHeader` | Header weggelassen | andere |
| II10 | Query-Ausgangsliste hat 13 Namen, die Konfiguration ergänzt (`SPEC-084`, `SPEC-110` Nr. 1) | `m4_konfig_klassen_test.go` (Liste gelesen) | ein Name fehlt | andere |
| II11 | Die neuen Namen in `raw_query`, auch `?Password=` eines Funktionsimports der Version 2: geschwärzt, gleicher Key, `key_redacted` | `TestSchluesselNeueQueryNamen` | Vergleich mit Schreibweise | andere |
| II12 | Canary mit 106 Stellen und 2912 Suchzellen (`SPEC-041` Nr. 4, 6) | `TestSicherheitListen`, `TestSicherheitCanary` | ein Name der Liste fehlt | andere |
| II13 | Matrix: M8, M9 und die Zellen der neuen Query-Namen wechseln auf *geschwärzt*, Literale mit | `TestSicherheitMatrix` | URL-Regel eines Headers entfernt | andere |
| II14 | Akzeptiert: die Fälle von `SPEC-115` *Ungeprüft* zur URL-Regel bleiben Klartext (Grund: Textregel ohne Dekodierung; Folge: Wert gespeichert; Maß: die dort genannten Klassen) | Matrix M18, soweit dort geführt; sonst benanntes Negativ | — | andere |

**Größenmarke, Teil des Architect** (ganzer Plan; nach dem Schnitt nimmt jeder Teil seine Zeilen, `produktcode` und `fakes` wie oben):

```groessenmarke
pfad: src/hexagon/model/redaction.go
pfad: src/hexagon/model/redaction_test.go
pfad: src/hexagon/model/redaktor.go
pfad: src/hexagon/model/redaktor_json.go
pfad: src/hexagon/model/redaktor_text.go
pfad: src/hexagon/model/redaktor_test.go
pfad: src/hexagon/model/redaktor_text_test.go
pfad: src/hexagon/model/redaktor_url.go
pfad: src/hexagon/model/redaktor_url_test.go
pfad: src/hexagon/model/schluessel_test.go
pfad: src/hexagon/services/record
pfad: src/hexagon/services/replay
pfad: src/bootstrap/konfig_werte.go
pfad: src/bootstrap/m4_konfig_klassen_test.go
pfad: tests/e2e
pfad: tests/integration
pfad: tools/harness/test-security.sh
produktcode: 265
fakes: 1
```

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): Der Architect ist fertig (Spezifikation, `SPEC-041`, Raster, Tabelle, Teil des Blocks nach `SPEC-128`), der Planner hat die Größenmarke gesetzt, und kein anderer Slice der Gate-Kette oder des Handbuchs liegt in `in-progress/`: Der Slice ändert `harness/README.md` und den Treiber von `make test-security` ([Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln) Nr. 7) und schreibt dasselbe Handbuch wie die offenen Slices von [welle-benutzerhandbuch](../welle-benutzerhandbuch.md). Reihenfolge: A vor B; beide vor den offenen Handbuch-Slices, weil nur sie an M7 hängen (Setzung des Planners).

**Größe:** Das Audit schätzt grob 700 bis 1000 Zeilen Diff samt Tests, Spezifikation und Canary; das ist keine Marke. Die Marke setzt der Planner nach `SPEC-128`. Der ungeschnittene Plan liegt über der Schnittgrenze; vor dem Code wird geschnitten, Naht und Zahlen je Teil in §3.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): Eine der Formen verlangt beim Bauen einen Eingriff, den der Vertrag nicht nennt (etwa in Import, Mock oder Persistenz).
- `in-progress` → `open` (blockiert — Carveout?): Eine Form lässt sich nur mit einer Folge umsetzen, die der Owner nicht bestätigt hat (etwa Verlust der Replayfähigkeit über die in §1 genannten Folgen hinaus oder ein Bruch des Imports); die Frage geht an den User.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Die DoD ist vollständig, `make test-security` mit der Matrix und `make gates` sind grün, Review und Verifikation liegen vor, der Zweig ist gemergt und die Closure-Notiz trägt den Lerneintrag. Der neue Lasttest ist keine Bedingung dieses Slice; er läuft nach B (Roadmap, M7). `make gegenproben` und der Stempel gehören dem Integrationsschritt.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

**Fragen an den Architect** (vor dem ersten Code-Commit, `AGENTS.md` §3.12):

1. `$batch` als JSON — **Ausgang:** entschieden, `SPEC-118` Nr. 3: jedes Segment, einmal dekodiert, ohne Beachtung der Schreibweise; jeder JSON-Typ; beide Richtungen, V2 wie V4, auch eine JSON-Fehlerantwort; `unsafe`/`typ`, `failed`, Weiterleitung unverändert, auch bei totem Upstream.
2. Eigenschaft im Pfad — **Ausgang:** entschieden, `SPEC-118` Nr. 12: Segmente ab dem zweiten, eigene Muster eingeschlossen; jeder String jeder Tiefe (damit sind Hülle `d`, Sammlungen und Fehler-Bodies gedeckt und nicht verworfen), Zahl `nichtstring`, `@`-Mitglieder ausgenommen; `Pfad` in beiden Richtungen; Import liest Property-Pfade nicht (`SPEC-127` Nr. 8 b).
3. Header mit URL — **Ausgang:** entschieden, `SPEC-115` Nr. 3 und 8: `X-Original-URL` aufgenommen; Profile *einzeln* und *eingebettet*; `;` beendet keinen Wert (abweichend vom Vorschlag des Audits, sonst bliebe der Rest eines Geheimnisses stehen); die Benutzerangabe entfällt ohne Marker (`[REDACTED]@host` ist keine gültige URL); Vary `SPEC-116` Nr. 5, Auslieferung `SPEC-135` Nr. 13.
4. Query-Liste — **Ausgang:** entschieden, `SPEC-084`; der Vergleich ohne Schreibweise erfasst `?Password=` (`SPEC-115` Nr. 4); Anfragen, die sich allein darin unterscheiden, teilen den Match-Key.
5. `LH-FA-14.a` — **Ausgang:** eingetragen, im bestätigten Umfang. Ob eine Grenze zusätzlich ins Lastenheft gehört, entscheidet der Architect nicht: offene Entscheidung 1 unten. Der Start hängt nicht daran.
6. Canary — **Ausgang:** entschieden, `SPEC-041` Nr. 11: Matrix M1 bis M18 mit Soll je Zeile, 591 Zellen, Folgephasen; B stellt M11 bis M13 um, I stellt M1 bis M3 und M6 um, II M8, M9 und die neuen Query-Namen.

**Offene Entscheidungen** (`AGENTS.md` §3.13; keine blockiert den Start):

1. **Lastenheft.** `LH-QA-04` sagt „Konfigurierte Geheimnisse dürfen nicht in persistenten Recordings … erscheinen“. Dasselbe Passwort in Pfad, `$filter` oder Freitext steht nach der bestätigten Grenze im Klartext; die Spezifikation kann das Lastenheft nicht verengen. Soll `LH-FA-14` (Out-of-Scope) oder `LH-QA-04` einen Satz dazu bekommen, solange das Lastenheft `Draft` ist? Vorschlag des Architect: ein Satz in `LH-FA-14` Out-of-Scope („Werte in Pfad und Schlüssel, in `$filter`, in Freitext und unter nicht konfigurierten Namen“). — **Ausgang:** offen, **Adresse:** der User.
2. **Neue Klartext-Fälle der Textregel**, nicht bestätigt: eine URL, die `%XX`- oder HTML-kodiert in einer anderen steht; eine URL in einem Mitgliedsnamen; eine Benutzerangabe mit unkodiertem `/`, `?`, `#` oder über 4096 Bytes (`SPEC-115` und `SPEC-118`, *Ungeprüft*). Erkennt der Owner sie an? Vorschlag: ja, zusammen mit den offenen Punkten der [offenen Entscheidungen](../offene-entscheidungen.md) Nr. 14. — **Ausgang:** offen, **Adresse:** der User; den Eintrag in Nr. 14 macht der Planner.

**Risiken** (Ausgang bei der Closure):

- Record und Replay laufen im Match-Key auseinander, weil nur eine Seite das neue Ziel übergibt (`BEO-REPO/schreiber-und-leser-nicht-als-paar-geprueft`).
- Die Property-Regel verwirft oder schwärzt mehr als gemeint (Entity-Set oder Navigation mit gelistetem Namen, Hülle der Version 2), und Replay oder Import brechen.
- Die Härtung deckt die gemessenen Fälle, nicht die Klasse (`BEO-REPO/fix-deckt-die-genannte-mutation-nicht-die-klasse`); das Audit maß jede Zelle einmal und nicht Version 2, Trailer, TLS, mehrere Services, den schreibenden Upstream-Fallback und freie Seiten der Datenbank (§7 dort).
- Ein Handbuch-Satz bleibt falsch stehen, weil kein Gate ihn bindet (`BEO-REPO/berichtigung-erreicht-nicht-jede-stelle`).
- Eine Folge im Betrieb aus §1 fehlt im Handbuch (`BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch`).

**Randformen** (`AGENTS.md` §3.16):

| Operation | fehlender Wert | leerer Wert | unbekannter oder fremder Wert | Abbruch | Wiederholung |
|---|---|---|---|---|---|
| `$batch` als JSON verwerfen | kein `Content-Type`: `typ` (`SPEC-118` Nr. 3); `Pfad` leer: keine Regel (`SPEC-118` Eingang `Pfad`) | leerer Body: `none` (`SPEC-118` Nr. 2, 3) | Segment `batch`, `$batchx`: keine Regel; anderer Typ: wie bisher (`SPEC-118` Nr. 3) | `SPEC-118` Nr. 7 (`eingabe`) und Nr. 9; Upstream tot: `SPEC-118` Nr. 3 | `SPEC-118` Nr. 8 |
| Body unter Geheimnis-Pfad schwärzen | kein Segment ab dem zweiten: keine Regel (`SPEC-118` Nr. 12) | leere Segmente zählen nicht (Nr. 12); leerer String: Änderung wie Nr. 5; leerer Body: Nr. 2 | nicht gelisteter Name, ungültiges `%XX`, `$`-Segment (Nr. 12) | `SPEC-118` Nr. 7, 9 | `SPEC-118` Nr. 8 |
| URL-Header schwärzen | Header fehlt: leere Eingabe (`SPEC-115` Nr. 2) | leerer Wert bleibt; `?token=` wird Marker (Nr. 8 a) | anderer Header bleibt (Nr. 3, Entscheidung); relative und ungültige URL gleich (Nr. 8) | gilt nicht: reine Funktion ohne Strom (`SPEC-115` Kopf) | Nr. 8 e |
| Query-Namen der Ausgangsliste | `REDACT_QUERY_PARAMS` ungesetzt: Default (`SPEC-084`, `SPEC-110` Nr. 1) | leere Liste ist der Default (`SPEC-110` Nr. 1); leerer Wert wird Marker, Segment ohne `=` bleibt (`SPEC-115` Nr. 4) | nicht gelisteter Name bleibt (`LH-FA-14.a`, Grenzen) | gilt nicht: reine Funktion ohne Strom | doppelt: Menge (`SPEC-110` Nr. 6); zweite Anwendung `SPEC-115` Nr. 4 |
| Match-Key beim Abspielen bilden | Request ohne Body: `SPEC-135` Nr. 7 a | leerer Body: `SPEC-116` Nr. 6 | nicht redigierbarer Body (`$batch`, Zahl im Geheimnis-Pfad): `ODR-E5001` (`SPEC-135` Nr. 7 c) | Kontextfehler ohne Code (`SPEC-135` Nr. 7 c) | `SPEC-116` Nr. 8 (Idempotenz) |

**Zusatztabelle** (Paare von Verstößen und Modi):

| Fall | Entscheidung | Fänger |
|---|---|---|
| JSON-`$batch` mit kaputtem JSON | `typ` vor jeder Inhaltsprüfung (`SPEC-118` Nr. 3) | I1 |
| `$batch` und Geheimnis-Segment | `typ` (`SPEC-118` Nr. 3) | I1 |
| Geheimnis-Pfad und gelisteter Name mit Objekt | `nichtstring` (`SPEC-118` Nr. 5, 12 a) | I5 |
| URL-Header, der auch in `REDACT_HEADERS` steht | ganzer Marker (`SPEC-115` Nr. 3) | II6 |
| `record` | alle vier Formen (`SPEC-119` Nr. 8, `SPEC-121` Nr. 5, 6) | I9, I11, II-Zeilen, Matrix |
| `replay` | gleicher Key (`SPEC-135` Nr. 7), URL-Header ausgeliefert (Nr. 13) | I10, II8, II9, I14 |
| `mock` | gilt nicht: kein Match-Key, Geschriebenes wird nicht redigiert (`SPEC-053`) | akzeptiertes Negativ (Entscheidung des Owners) |
| `hybrid` | Replay-Fallback wie `replay`; der Upstream-Fallback speichert nichts | I10 (gemeinsamer Aufruf; am Modus `hybrid` ohne eigenen Fall: akzeptiert, derselbe Dienst) |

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

- `BEO-REPO/luecke-gegen-die-anforderung-erst-beim-beschreiben-gefunden` (1×, offen): der Anlass dieses Slice; der dort vorgeschlagene Sensor ist die Matrix aus DoD Punkt 2.
- `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (2×, offen): ein weiterer Fall erreicht die Schwelle; dann braucht er bei der Closure einen Ausgang.
- Verkörpert und hier einschlägig: `BEO-REPO/fix-deckt-die-genannte-mutation-nicht-die-klasse` (85), `BEO-REPO/berichtigung-erreicht-nicht-jede-stelle` (64), `BEO-REPO/vertrag-sagt-mehr-zu-als-ein-gate-prueft` (96), `BEO-REPO/unbeschraenkte-menge-ohne-benannte-pruefgrenze` (43), `BEO-REPO/menge-ohne-ihre-positionen` (31), `BEO-REPO/schreiber-und-leser-nicht-als-paar-geprueft` (3).

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
