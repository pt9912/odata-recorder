# Slice slice-redaction-orte: Redaction in Bodies (`$batch` als JSON, Eigenschaft im Pfad) und die Matrix der Orte

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** ohne Welle. Dieser Slice, [slice-redaction-header-query](../done/slice-redaction-header-query.md) und [slice-redaction-body-links](../done/slice-redaction-body-links.md) haben keine Closure-Bedingung, die mehr beobachtet als ihre DoD: Der neue Lasttest und das Urteil über `LH-QA-04` sind Bedingungen des Meilensteins M7 und stehen in der [Roadmap](../in-progress/roadmap.md) (Baseline-Regelwerk `modul-06-roadmap.md` §Wann Arbeit eine Welle braucht).

**Bezug:** `LH-QA-04` (Datensicherheit), `LH-FA-14` (Schutz sensibler Aufzeichnungsdaten), `LH-RB-04` (Schutz von Daten und Zugangsdaten). Keine ADR.

**Berührte Spec-Stellen:** `LH-FA-14.a` und `LH-FA-01.a` in der Spezifikation · `SPEC-045` und `SPEC-046` (Matrix der Replayfähigkeit, Capture) · `SPEC-118` Nr. 3, 12 (`$batch`, Geheimnis-Pfad), Nr. 14 (Teile des Pfads) · `SPEC-119`, `SPEC-121` Nr. 5, `SPEC-135` Nr. 7 (Aufrufer) · `SPEC-041` Nr. 11 (`harness/vertraege/`, Matrix).
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie.

**Verantwortlich:** pt9912 (Zweig slice-redaction-orte)

**Autor:** pt9912. **Datum:** 2026-11-30.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Beim Aufzeichnen legt der Dienst in den zwei Body-Formen unten keinen Klartext eines gelisteten Geheimnisses mehr ab, Record und Replay bilden weiter denselben Match-Key, und der Canary führt die Orte als Matrix.

**Entscheidung des fachlichen Owners** (User, 2026-11-30, Antwort „a und b, ja“): Die Härtung läuft in zwei Slices, A und B, beide vor `Accepted` des Lastenhefts. Grundlage ist `2026-11-29-redaction-audit` (§4.1, §5.1, §5.4, §6). Dem User wurde Slice A so genannt: JSON-`$batch` nicht mehr speichern, einzelne Eigenschaft `password`/`secret`, Kopfzeilen mit Adressen, Query-Standardliste. B ist [slice-redaction-body-links](../done/slice-redaction-body-links.md).

**Schnitt** (Planner, 2026-11-30, vor dem ersten Code-Commit, `AGENTS.md` §3.14): A liegt als Ganzes über der Schnittgrenze und ist in zwei Teile geschnitten. Teil I ist dieser Slice (Formen 1 und 2, Aufbau der Matrix), Teil II [slice-redaction-header-query](../done/slice-redaction-header-query.md) (Formen 3 und 4: Kopfzeilen mit Adressen, Query-Standardliste). Reihenfolge: I, II, B.

**Die zwei Formen** (Regeln im Einzelnen in der Spezifikation, Vorschlag aus `2026-11-29-redaction-audit` §5.1; die Nummern sind die Zählung von A):

1. **`$batch` als JSON** wird in beiden Richtungen nicht gespeichert, wie ein unbekannter Medientyp (`SPEC-118` Nr. 3).
2. **Eigenschaft im Pfad.** Nennt ein Teil des Pfads ab dem zweiten einen gelisteten JSON-Namen, wird in Anfrage und Antwort jeder String des Bodys geschwärzt und eine Zahl verwirft ihn (`SPEC-118` Nr. 12).

Beide Formen vergleichen die Teile des Pfads nach `SPEC-118` Nr. 14 (mehrfache und trennende Kodierung, `;`-Zusatz, Punkt und Leerzeichen am Ende; Entscheidung des Architect zum Review, F-4). Nicht erfasst und als Klartext-Grenze bestätigt (`LH-FA-14.a`): §6, offene Entscheidung 3.

**Match-Key** (`record`, `replay`, Replay-Fallback in `hybrid` gleich, weil beide Seiten denselben Pfad übergeben; `mock` bildet keinen Key und redigiert nicht): ein JSON-`$batch` hat keinen Key; ein Request unter einem Geheimnis-Pfad trifft mit jedem Wert denselben Key (`key_redacted`).

**Folgen im Betrieb:** Ein aufgezeichneter JSON-`$batch` ist nicht abspielbar (`ODR-E5001`), die Weiterleitung bleibt unverändert; Antworten unter einem Geheimnis-Pfad, auch ihre Fehler-Bodies, brauchen `REPLAY_REDACTED_BODIES=true`; trägt eine Navigation oder Aktion ab dem zweiten Segment einen gelisteten Namen, gilt dasselbe, und ein Body mit Zahlen wird dort nicht gespeichert; ebenso ein Schlüssel als Segment, aus dem nach `SPEC-118` Nr. 14 ein Teil mit gelistetem Namen entsteht; bestehende Datenverzeichnisse behalten den Klartext und werden neu aufgezeichnet, und Anfragen mit betroffenen Werten finden alte Aufzeichnungen nicht mehr.

**Sendungen an diesen Slice** (Planner, 2026-11-30, `AGENTS.md` §3.13):

- aus den [offenen Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 13: die Berichtigung der Handbuch-Sätze, die dieser Teil falsch macht (DoD, Punkt 3), und die Matrix des Canary nach `2026-11-29-redaction-audit` §6 (DoD, Punkt 2);
- aus den offenen Entscheidungen Nr. 14, soweit am 2026-11-30 bestätigt: die Klartext-Grenzen in `LH-FA-14.a` (DoD, erster Punkt ohne Zählung);
- aus [slice-handbuch-record-replay](../done/slice-handbuch-record-replay.md) §6: die Befunde V-1 (Einzel-Property) und V-2 (`$batch` als JSON); V-3 geht an [slice-redaction-header-query](../done/slice-redaction-header-query.md).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Header mit URL und die vier Query-Namen `password`, `passwd`, `secret`, `refresh_token` (Formen 3 und 4) — [slice-redaction-header-query](../done/slice-redaction-header-query.md); eigener Mechanismus (URL-Regel), teilt keinen Produktmechanismus mit diesem Teil. Die Matrix führt ihre Zellen hier als *Klartext* (noch nicht geliefert).
- Query-Werte in URLs innerhalb von Strings eines Bodys (`@odata.nextLink`, `__next`, `uri` und verwandte; Befund F-10) — [slice-redaction-body-links](../done/slice-redaction-body-links.md); ein eigener Mechanismus (streamender Leser in jedem String) mit eigener Folge für das Abspielen.
- `token`, `code`, `key`, `sig`, `authorization`, `cookie` in die Ausgangsliste der JSON-Namen — oft Fachfelder; ein Objekt darunter verwirft den Body, ein geschwärzter Schlüssel bricht den Import (`2026-11-29-redaction-audit` §5.1, nicht empfohlen). Der Betreiber ergänzt sie selbst.
- Die vom Owner am 2026-11-30 bestätigten Klartext-Grenzen: Pfad und Schlüssel, `$filter`, Freitext, nicht gelistete Namen, URL kodiert in einer URL, URL in einem Mitgliedsnamen, Benutzerangabe mit unkodiertem `/`, `?`, `#` oder über 4096 Bytes, dazu der Rest der Pfadschreibweisen (§6, offene Entscheidung 3) — kein Code; sie werden dokumentiert (`LH-FA-14.a`, Lastenheft `LH-FA-14` Out-of-Scope) und im Canary als *akzeptiert Klartext* geführt, soweit die Matrix sie führt (M16, M18).
- Die weiteren Punkte aus `2026-11-29-redaction-audit` §5.4 (`$search`, `$apply`, Parameter-Alias, Alias aus `$compute`, JSON Patch, Name-Wert-Paare, kodierte Strings, EDMX, `$value` mit Schlüssel als Segment) — am 2026-11-30 als Klartext-Grenzen bestätigt ([offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 14), kein Code; die Matrix führt sie in M17, der Slice ändert an ihnen nichts.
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

- [x] **Redaction** (`LH-FA-14`, `LH-QA-04`): die Formen 1 und 2 aus §1 wirken im Aufzeichnen, und Record, Replay und der Replay-Fallback in `hybrid` bilden denselben Match-Key; je Zusage ein Test mit gesehener Mutation (`AGENTS.md` §3.10, §3.15). Die Verifikation fand den Punkt *teilweise* (V-1: ein Fänger fehlte, das Verhalten entsprach dem Vertrag); die Fänger sind danach nachgezogen (`0f78d535`, §3) und nicht erneut geprüft.
- [x] **Canary** (`LH-QA-04`, Nachweis zu `LH-RB-04`): `make test-security` führt die Matrix nach `SPEC-041` Nr. 11 (nach `2026-11-29-redaction-audit` §6): Orte als literale Liste, über die Namenslisten gekreuzt, jede Zelle mit Soll *geschwärzt*, *verworfen* oder *Klartext* mit Grund (bestätigte Grenze, ungeprüft oder noch nicht geliefert; die Zellen von [slice-redaction-header-query](../done/slice-redaction-header-query.md) und [slice-redaction-body-links](../done/slice-redaction-body-links.md) sind noch nicht geliefert), dazu die Folgephasen Import, Workspace, Snapshot und Replay; die Zellenzahlen in `SPEC-041` und in `harness/README.md` stimmen, der Satz *Stand* dort und die `*Stand:*`-Sätze der gelieferten Regeln in der Spezifikation sind nachgezogen.
- [x] **Handbuch** (`LH-RB-04`), `make handbuch-check` grün: Im Kapitel *Aufzeichnen und Wiedergeben* sind berichtigt die Absätze *Einzelne Property ohne `$value`* und *`$batch` als JSON*; unter *Was unterstützt ist* die Zeile *Bodies* (`$batch` als JSON); im Absatz *Nicht geschwärzt werden außerdem* die bestätigte Grenze Freitext und, was diese Formen dort falsch machen; ebenso im Satz *Die Namen der Tabelle schützen nicht jede Stelle*. Das Handbuch sagt, dass bestehende Datenverzeichnisse den Klartext behalten und neu aufzuzeichnen sind. Weitere Sätze, die dieser Teil falsch macht (etwa in *Welche Antwort beim Abspielen kommt* und unter *Fehlerbilder*), gehören dazu (`AGENTS.md` §3.9). Die Sätze zu `Location`, den Query-Parametern und den anderen Headern gehören [slice-redaction-header-query](../done/slice-redaction-header-query.md).

Ohne Zählung:

- [x] Vor dem ersten Code-Commit (Architect, für den ungeschnittenen Plan): Vertrag der vier Formen in der Spezifikation, `SPEC-041` fortgeschrieben, die bestätigten Klartext-Grenzen mit Grund in `LH-FA-14.a`, Raster in §6 gefüllt.
- [x] `make gates` grün: auf `e3176edb`, belegt durch den Stempel unter `.harness/state/` (§7, *Gates*).
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beleg-Stand zur Erstabnahme ([beleg-erstabnahme](../beleg-erstabnahme.md), *Redaction*) und Roadmap Zeile M7 nachgezogen (Planner, Closure); `LH-QA-04` und `LH-FA-14` bleiben bis zur Closure von [slice-redaction-body-links](../done/slice-redaction-body-links.md) nicht belegt.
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
| `spec/spezifikation.md`, `harness/vertraege/SPEC-041-test-security.md` | erledigt (Architect, vor dem Code und nach dem Review) | Vertrag der vier Formen, Matrix des Canary, Grenzen in `LH-FA-14.a`; beim Code ergänzt vom Implementer: `SPEC-041` Nr. 11 c (`$metadata` nennt den Namen als Property, `SPEC-126` Nr. 9 d; vom Architect angenommen, F-3) und die `*Stand:*`-Sätze; nach dem Review: `SPEC-118` Nr. 14, `SPEC-041` Nr. 10 n und 11 d |
| `src/hexagon/model/redaktor.go`, `redaktor_json.go`, `redaktor_pfad.go` (neu), `export_test.go` (neu, Fix-Runde) | update / neu | Geheimnis-Pfad; `$batch` mit JSON-Typ; Feld `Pfad`; Vergleichsform (`SPEC-118` Nr. 14), die zwei Pfadregeln für den Erzeuger der Tests; `redaktor_text.go` und `redaction.go` unverändert |
| `src/hexagon/services/record/capture/pipeline.go`, `src/hexagon/services/record/ende.go` | update | `Pfad` in beiden Richtungen (`SPEC-119`, `SPEC-121` Nr. 5); `capture/aufnahme.go` unverändert |
| `src/hexagon/services/replay/key.go` | update | derselbe `Pfad` wie beim Aufzeichnen (`SPEC-135` Nr. 7) |
| Tests neben den genannten Dateien, `tests/integration/` | update / neu | je Zusage Happy, Boundary, Negative (`LH-FA-14`) |
| `tests/e2e/`, `tools/harness/test-security.sh`, `harness/README.md` | neu / update | Matrix, Testname, Zeile des Ziels |
| `docs/user/benutzerhandbuch.md` | update | DoD, Punkt 3 |

Leser des geänderten Verhaltens (`grep` unter `src/`, `tests/`, `harness/vertraege/`, Planner 2026-11-30): `RedigiereBody` rufen allein `capture/aufnahme.go` und `replay/key.go`. Die Liste ist keine Messung der Leser; der Implementer ergänzt sie. Ergänzung (Implementer): im Produkt bleibt es dabei, in den Tests ruft ihn zusätzlich `replay/body_test.go`; `capture.Eingang` setzt allein `record/ende.go` (zwei Aufrufstellen); `neuerJSONRedaktor` und `klassifiziereBody` ruft allein `waehleVerarbeiter`.

**Schnitt** (Planner, 2026-11-30; Naht nach dem Vorschlag des Architect, `AGENTS.md` §3.14, `SPEC-128` Nr. 1): Der ungeschnittene Plan lag über der Schnittgrenze (29 Zeilen, *S* = 2785). Dieser Teil führt die Zeilen `I`, [slice-redaction-header-query](../done/slice-redaction-header-query.md) die Zeilen `II`; die Teile teilen keinen Produktmechanismus, Teil II stellt in der Matrix allein das Soll seiner Zellen um. [slice-redaction-body-links](../done/slice-redaction-body-links.md) nutzt die URL-Regel aus Teil II und die Matrix aus diesem Teil.

**Folge des Schnitts für die Matrix** (Planner): `SPEC-041` Nr. 11 führt die Namensmengen als Literale, Q mit den dreizehn Namen von `SPEC-084`; die wirksame Liste der Query hat bis zur Closure von Teil II neun. Die Matrix dieses Teils führt alle 591 Zellen; die Zellen der vier fehlenden Namen und die der noch nicht gelieferten Header stehen mit Soll *Klartext* und ihrer Regel als Grund (`SPEC-041` Nr. 11 b). Der Abgleich der Namensmengen mit den wirksamen Listen (I12) nennt die vier Query-Namen als Literal der noch nicht gelieferten; Teil II streicht die Ausnahme.

**Tabelle *Zusage · Fänger*** (`AGENTS.md` §3.15; Architect; Testnamen sind Vorgaben, die der Implementer im Plan nachzieht; Orakel und Erwartungen entstehen im Test ohne Code der Redaction):

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| I1 | JSON auf einem Pfad mit einem Teil `$batch` (`SPEC-118` Nr. 14) ist `unsafe`/`typ` ohne Ausgabe: jede Stelle, `%24batch`, jede Schreibweise, `application/json` mit Parameter und `+json`, auch auf `/$batch/password`; `batch`, `$batchx`, `x$batch` treffen nicht (`SPEC-118` Nr. 3) | `TestRedigiereBodyBatchJSON` (Schleife Segmentform × Stelle × Typ, kaputtes JSON darunter) | Regel entfernt; nur letztes Segment; ohne Dekodierung; Schreibweise beachtet | andere |
| I2 | Leere Eingabe auf `$batch` bleibt `none`; `multipart/mixed` bleibt `typ` (`SPEC-118` Nr. 2, 3) | `TestRedigiereBodyBatchLeerUndMultipart` | `$batch` vor der Leerprüfung | andere |
| I3 | Geheimnis-Pfad: Teil ab dem zweiten (Nr. 14), der erste nie, leere zählen nicht, Klammer abgeschnitten, `%XX` (auch ungültig), Schreibweise, `$`-Segmente nie, eigene Muster; leerer `Pfad` ohne Wirkung (`SPEC-118` Nr. 12) | `TestRedigiereBodyGeheimnisPfad` (Segmentform × Stelle × Muster, beide Seiten der Position) | erstes Segment zählt; Klammer nicht abgeschnitten; nur letztes Segment | andere |
| I4 | Im Geheimnis-Pfad wird jeder Wert-String jeder Tiefe zum Marker (Mitglied, Element, Wurzel, Hülle `d`, Fehler-Body); `null` und Wahrheitswerte bleiben (`SPEC-118` Nr. 12 a) | `TestRedigiereBodyGeheimnisPfadStrings`, `TestRedigiereBodyGeheimnisPfadBaum` | nur Wurzel-Mitglieder; Elemente ausgenommen; Wurzel-String ausgenommen | andere |
| I5 | Eine Zahl im Geheimnis-Pfad ist `nichtstring` an jeder Stelle und Tiefe; die Namensregel gilt daneben (Objekt unter gelistetem Namen bleibt `nichtstring`) | `TestRedigiereBodyGeheimnisPfadZahl` | Zahl geht durch; Namensregel durch Pfadregel ersetzt | andere |
| I6 | Ein Mitglied mit `@`-Anfang samt Teilbaum ist ausgenommen, die Namensregel gilt dort; danach gilt die Pfadregel wieder (`SPEC-118` Nr. 12 a) | `TestRedigiereBodyGeheimnisPfadAnnotation` (Zahl und String vor, in und nach dem Teilbaum) | Ausnahme entfernt; Ausnahme bleibt nach dem Teilbaum an | andere |
| I7 | `$value`-Text im Geheimnis-Pfad wird ganz ersetzt (`/…/secret/pw/$value`); `$count` und `$metadata` unverändert (Nr. 12 b, c) | `TestRedigiereBodyGeheimnisPfadText` | nur der Name vor `$value` zählt; Zählung ersetzt | andere |
| I8 | Status `applied` nur bei Änderung; zweite Anwendung `none` (`SPEC-118` Nr. 8) | `TestRedigiereBodyGeheimnisPfadWiederholung` | Marker zählt als Änderung | andere |
| I9 | Record übergibt `Pfad` für Request und Response, Pipeline reicht ihn an den Redaktor (`SPEC-119` Nr. 8, `SPEC-121` Nr. 5) | `TestAufnahmePfadJeRichtung` (beide Aufrufstellen), `TestAufrufstelleAntwortPfad`, `TestAufrufstelleRequestPfad` (Schleifen über die Aufrufe, V-1) | `Pfad` nur bei Response; Pipeline lässt ihn weg; leer bei `$value`, bei `Content-Encoding`, ohne Länge | andere |
| I10 | Replay übergibt denselben `Pfad`: Key wie beim Record, anderer Wert derselben Eigenschaft trifft, `key_redacted`; JSON-`$batch` ist `ODR-E5001` (`SPEC-135` Nr. 7 c), auch als Replay-Fallback in `hybrid` (derselbe Dienst) | `TestReplayPfadWieRecord` (Rundlauf im Paket `integration`), `TestReplayPfadGeheimnisUndBatch`, `TestAufrufstelleReplayPfad` (Paket `replay`; Schleife über die Aufrufe, V-1); den unveränderten Pfad im Replay-Fallback von `hybrid` fängt `TestM4/Replay-Fallback` | `Pfad` in `key.go` leer; veränderter Pfad im Replay-Fallback | andere |
| I11 | Ein JSON-`$batch` wird unverändert weitergeleitet; der Exchange ist `failed`, auch bei totem Upstream (`ODR-E4001`) (`SPEC-118` Nr. 3) | `TestRecordBatchJSONWeiterleitung` | Weiterleitung hängt an der Aufnahme | andere |
| I12 | Matrix: Zellenzahlen als Literale je Soll, Namensmengen gleich den wirksamen Listen, Q zuzüglich der vier noch nicht gelieferten Namen als Literal (`SPEC-041` Nr. 11 a, b) | `TestSicherheitMatrix` (Zählteil) | eine Zeile oder ein Name fehlt | andere |
| I13 | Matrix: jede Zelle hat ihr Soll am Binary; Spurwerte je Austausch und Klartext-Zellen anwesend (`SPEC-041` Nr. 11 b, c) | `TestSicherheitMatrix` | Redaction einer Zeile entfernt; Klartext-Zelle nicht gesendet | andere |
| I14 | Matrix: nach Import, Workspace, Snapshot und Replay steht kein Wert *geschwärzt* oder *verworfen* in Artefakten und Antworten; Kontrolle des Imports über `entity_count` (`SPEC-041` Nr. 11 d) | `TestSicherheitMatrix` (Folgephasen) | Kontrollen der Phasen; Phase ausgelassen; Import meldet Erfolg und übernimmt die Entity nicht | andere |
| I15 | Akzeptiert: Navigation oder Aktion mit gelistetem Namen ab dem zweiten Teil wird mitgeschwärzt, Zahlen verwerfen den Body (Grund: der Pfad allein unterscheidet sie nicht von der Eigenschaft; Folge: nur mit `REPLAY_REDACTED_BODIES` oder nicht abspielbar; Maß: jede solche Navigation) | benanntes Negativ (`SPEC-118` Nr. 12, Entscheidung) | — | andere |
| I16 | Teile des Pfads (`SPEC-118` Nr. 14 a bis e) gelten für `$batch` und Geheimnis-Pfad gleich | `TestRedigiereBodyBatchJSON`, `TestRedigiereBodyGeheimnisPfad`, `TestRedigiereBodyPfadErzeuger` (Erzeuger über das Alphabet), `TestRedigiereBodyPfadBytes` (jedes Byte) | je Buchstabe eine, Liste in A2 | andere |
| I17 | `Pfad` der Antwort gilt für jeden Status mit Body (`SPEC-118` Nr. 3 und 12, `SPEC-121` Nr. 5; F-1) | `TestAufnahmePfadJeRichtung` (Schleife über Status, Auftrag A1) | `Pfad` nur unter 400; nur 2xx; nur 200 | andere |

**Gesehen** (Implementer, `AGENTS.md` §3.10; je Mutation ein Lauf von `go test -count=1` in einem Container ohne Netz auf einer Kopie des Arbeitsbaums; kein Fänger ist vom Zufall oder von der Reihenfolge der Goroutinen abhängig, der Slice sagt nichts über Nebenläufigkeit zu):

| Nr. | Mutation am geprüften Code, je für sich rot | Roter Test |
|---|---|---|
| I1 | `$batch`-Regel entfernt; nur letztes Segment; ohne Dekodierung; Schreibweise beachtet; nur `application/json`, nicht `+json`; Präfix statt Gleichheit | `TestRedigiereBodyBatchJSON` |
| I2 | `$batch` vor der Leerprüfung | `TestRedigiereBodyBatchLeerUndMultipart` |
| I3 | erstes Segment zählt; Klammer nicht abgeschnitten; nur letztes Segment; ohne Dekodierung; Klammer vor der Dekodierung abgeschnitten; leere Segmente zählen; Pfadregel nie | `TestRedigiereBodyGeheimnisPfad` |
| I4 | nur Wurzel-Mitglieder; Elemente ausgenommen; Wurzel-String ausgenommen; `null` und Wahrheitswert verworfen | `TestRedigiereBodyGeheimnisPfadStrings`, `…Baum` |
| I5 | Zahl geht durch; negative Zahl geht durch; Namensregel durch Pfadregel ersetzt | `TestRedigiereBodyGeheimnisPfadZahl`, `…Baum` |
| I6 | Ausnahme entfernt; Ausnahme bleibt nach dem Teilbaum; `@` an jeder Stelle des Namens; `@` nur bei kurzem Namen erkannt; Merker nicht je Name zurückgesetzt (blieb im ersten Lauf grün: der Fall *leerer Name nach `@`-Name* fehlte und ist ergänzt, im Generator und als Fall) | `TestRedigiereBodyGeheimnisPfadAnnotation`, `…Baum` |
| I7 | nur der Name vor `$value` zählt; Zählung ersetzt | `TestRedigiereBodyGeheimnisPfadText` |
| I8 | Marker zählt als Änderung | `TestRedigiereBodyGeheimnisPfadWiederholung`, `…Baum` |
| I9 | `Pfad` nur bei der Antwort; nur beim Request; Pipeline lässt ihn weg; voller Pfad samt Root beim Request; ebenso bei der Antwort | `TestAufnahmePfadJeRichtung` |
| I10 | `Pfad` in `key.go` leer; voller Pfad samt Root | `TestReplayPfadWieRecord`, `TestReplayPfadGeheimnisUndBatch` (je beide Mutationen) |
| I11 | auf `/$batch` Länge 0 an den Upstream (Weiterleitung verändert); JSON-`$batch` wird abgelegt | `TestRecordBatchJSONWeiterleitung` |
| I12 | Zeilen M6 und M7 fehlen; `uri` aus A fehlt; `api_key` aus J fehlt; ein offener Query-Name fehlt; anderer Name in J bei gleicher Zahl; `passwd` in der Query-Liste des Produkts; zusätzlicher Header im Produkt | `TestSicherheitMatrix` (Zählteil) |
| I13 | Geheimnis-Pfad entfernt (M1); `$batch`-Regel entfernt (M6); Namensregel im JSON entfernt (M10); `Location` nicht geschwärzt (M8); jeder Pfad ist geheim (Zellen *Klartext* sind dann geschwärzt); eine Klartext-Zelle nicht gesendet | `TestSicherheitMatrix` |
| I14 | Replay schreibt den Header `Location` der Anfrage auf `stderr`; Phase Replay ausgelassen; (Fix-Runde, A3) Import meldet Erfolg und übernimmt die Entity der Collection nicht (`Entities[:0]`), rot mit `entity_count` nicht 1 | `TestSicherheitMatrix` |
| I16 | (Fix-Runde, A2, je für sich) nur ein Dekodier-Durchgang; nach dem Dekodieren nicht an `/` geteilt; nicht an `\` geteilt; Hochkommas ignoriert; Hochkomma-Zustand läuft ins nächste Segment; `;` schneidet nicht; am Ende nicht gekürzt; nur Leerzeichen gekürzt; Steuerbytes bleiben (`== 0x20`); auch am Anfang gekürzt; gekürzt vor dem Schneiden; Leere an der Vergleichsform entschieden; Vergleichsform nur in der Geheimnis-Regel; nur in der `$batch`-Regel; `$batch` ohne Schnitt an `(`. Nicht in A2 genannt: `0x20` selbst bleibt; auch `!` gekürzt; auch an `)` geschnitten; erster Teil zählt; ganzer Pfad vor dem Teilen dekodiert; drei Dekodier-Durchgänge | je mindestens einer von `TestRedigiereBodyBatchJSON`, `…GeheimnisPfad`, `…PfadErzeuger`, `…PfadBytes`; „auch `!` gekürzt" allein `…PfadBytes`, „Leere an der Vergleichsform" `…GeheimnisPfad` und `…PfadErzeuger` |
| I17 | (Fix-Runde, A1, je für sich) `Pfad` der Antwort nur unter 400; nur 2xx; nur 200. Nicht in A1 genannt: nur unter 500; nicht bei 599; nicht bei 3xx | `TestAufnahmePfadJeRichtung`, je am ersten und letzten Status außerhalb der Grenze |

**Klassen und ihre Zählung** (`AGENTS.md` §3.15, §3.17; Orakel jeweils im Test, ohne Code der Redaction): `$batch` 22 treffende Schreibweisen × 9 Stellen × 7 Typen × 7 Bodies = 9702 und 14 nicht treffende × 9 × 7 = 882; Geheimnis-Pfad 62 Segmentformen × 14 Stellen = 868, davon 330 Treffer (29 Formen ab der zweiten Stelle × 8, 7 Formen mit zwei Teilen × 14); Pfad-Erzeuger je Regel 12 Symbole (`password` bzw. `$batch`, `a`, `/`, `%2F`, `%252F`, `\`, `'`, `(`, `)`, `;`, `.`, `%20`), Länge 0 bis 5 = 271453 Folgen × 2 Vorspanne (`/`, `/E/`) = 542906 Pfade; Pfad-Bytes 256 Bytes × 2 Regeln × 5 (einfach und zweifach kodiert, hinten und vorn; dreifach hinten) = 2560; Status der Antwort 11 × 2 Formen; Zahl 10 Formen × 8 Stellen; Annotation 5 Namen × 9 Werte; Baum 7480 erzeugte Werte × 2 Pfade (Wurzel Blatt oder Container, Objekt aus zwei Mitgliedern, Array aus Wert und Blatt; Namen `a`, `@a` roh und mit Escape, `a@`, `password`, `@password`, leer). *Als ungültig* gilt eine Kodierung je Durchgang: ein `%` ohne zwei Hex-Ziffern lässt den Text dieses Durchgangs, wie er ist (`SPEC-118` Nr. 14 b); `p%61ssword(%FF)` wird dekodiert und trifft.

**Akzeptierte Negative** (Implementer):

- *Prüfgrenze der unbeschränkten Mengen* (Pfade, Formen eines JSON-Werts). Grund: beide Grammatiken sind unbeschränkt; geführt sind die Zählungen oben, Bäume bis drei Ebenen, der Pfad-Erzeuger bis fünf Symbole seines Alphabets, die Byte-Schleife mit einem Byte je Pfad. Folge: ein Fehler, der erst bei tieferer Verschachtelung unter `@`, bei längeren Folgen oder bei einem Zeichen außerhalb des Alphabets in Verbindung mit einem zweiten auftritt, bleibt grün.
- *Neue Pfadformen am Replay* (I10, I16). Grund: Record und Replay rufen dieselbe Funktion über denselben `Pfad`; `TestReplayPfadWieRecord` führt die Pfade des Rundlaufs, nicht jede Form aus Nr. 14. Folge: ein Weg, der den Pfad beim Abspielen anders übergäbe als beim Aufzeichnen und nur bei einer neuen Form wirkte, bliebe grün. Maß: 0 Formen aus Nr. 14 mit eigenem Rundlauf.
- *Matrix: geschwärzt gegen verworfen und Ankunft je Zelle* (Review F-6; Text und Maß in `SPEC-041` Nr. 10 n). Grund: die Zusage ist die Abwesenheit des Werts; den Unterschied fangen die Unit-Tests (I4, I5). Folge: eine Redaction, die verwirft statt zu schwärzen, und eine nicht mehr gesendete Zelle dieser zwei Soll bleiben in der Matrix grün.
- *Zeile von `make test-security` in `harness/README.md`* (Review F-7): bleibt auf Stichworte gekürzt. Grund: die Zelle ist durch das Gate begrenzt, die Zusagen trägt `SPEC-041`, auf den die Zeile zeigt. Folge: die Zeile allein nennt nicht jede Zusage.
- *Modus `hybrid` ohne eigenen Fall mit Geheimnis-Pfad* (I10, Review F-2). Grund: `hybrid` ruft denselben Dienst, den unveränderten Pfad fängt `TestM4/Replay-Fallback`. Folge: ein Weg in `hybrid`, der allein den Pfad eines Geheimnisses oder eines `$batch` anders übergäbe, bliebe grün. Maß: 0 von 2 Formen in `hybrid` mit eigenem Fall.

**Fix-Runde nach dem Review** (Architect, 2026-11-30, `2026-11-30-slice-redaction-orte-review`; einmalig). Ausgänge: F-1 an den Implementer (A1); F-2 im Plan nachgezogen (I10, Negativ oben); F-3 angenommen, Zeile in der Tabelle oben; F-4 im Vertrag erfasst (`SPEC-118` Nr. 14, A2), der Rest ist offene Entscheidung 3 in §6; F-5 Vertrag berichtigt (`SPEC-041` Nr. 11 d, A3); F-6 und F-7 ohne Code, Negative oben.

- **A1 (F-1).** `TestAufnahmePfadJeRichtung` führt die Antwort als Schleife über die Status 200, 201, 299, 300, 399, 400, 401, 404, 499, 500, 599, je mit Geheimnis-Pfad und `$batch`: der Wert wird geschwärzt bzw. der Body verworfen. Mutationen, je für sich rot: `Pfad` der Antwort nur bei Status unter 400; nur bei 2xx; nur bei 200.
- **A2 (F-4, `SPEC-118` Nr. 14).** Eine Funktion in `redaktor_pfad.go` für beide Regeln; Kopfkommentar, `*Stand:*`-Sätze (`SPEC-118` Nr. 3, 12, 14, `LH-FA-14.a`) und die Zählungen oben nachziehen.
  - Umziehende Fälle: `%2524batch`, `a%2F$batch`, `$batch()`, `$batch(1)` treffen jetzt; `%2570assword`, `a%2Fpassword`, `password ` (mit Leerzeichen), `password;v=1` treffen jetzt. Ein Segment mit `%2F` trägt zwei Teile: `/a%2Fpassword` trifft auch an erster Stelle.
  - Neu treffend: `$batch;jsessionid=1`, `$batch%2F`, `x%2F$batch`, `$batch%20`, `$batch.`, `password.`, `password%20`, `password%00`, `password.;x`, `x%5Cpassword`, `Users(1)%2Fpassword`, `pass%2577ord`, `/./password`, `/it's/x%2Fpassword`, `/Users(1)/%2570assword/$value` (Text).
  - Weiter nicht treffend: `password.x`, `NS.password`, `%252570assword`, `%252524batch`, `%20password`, `Files('a%2Fpassword')`, `Products('x%2F$batch')`.
  - Fänger der Klasse (`AGENTS.md` §3.17): Erzeuger über die Symbole `password` bzw. `$batch`, `a`, `/`, `%2F`, `%252F`, `\`, `'`, `(`, `)`, `;`, `.`, `%20`, Orakel ohne Code der Redaction, Länge als genannte Prüfgrenze.
  - Mutationen, je für sich rot: nur ein Dekodier-Durchgang; nach dem Dekodieren nicht an `/` geteilt; nicht an `\` geteilt; Hochkommas beim Teilen ignoriert; Hochkomma-Zustand läuft ins nächste Segment; `;` schneidet nicht; am Ende nicht gekürzt; nur Leerzeichen gekürzt (`.` bleibt); Steuerbytes bleiben; auch am Anfang gekürzt; gekürzt vor dem Schneiden an `(` und `;`; Leere an der Vergleichsform statt am Teil entschieden; Vergleichsform nur in der Geheimnis-Regel; nur in der `$batch`-Regel; `$batch` ohne Schnitt an `(`.
  - Handbuch: die Absätze *Eigenschaft im Pfad* (womit verglichen wird) und *`$batch` als JSON* nachziehen; unter *Nicht geschwärzt werden außerdem* den qualifizierten Namen und die Statusadresse eines asynchronen `$batch` nennen, ohne Kennung und ohne sie als zugesagt darzustellen; `make handbuch-check`.
- **A3 (F-5).** Die Folgephasen der Matrix prüfen `entity_count` der Import-Antwort gegen ein Literal; die Prüfung des Spurwerts nach dem Replay entfällt, ebenso im *Stand* von `SPEC-041` der Satz zu `entity_count`. Mutation: der Import meldet Erfolg und übernimmt die Entity der Collection nicht, rot aus diesem Grund. `make test-security`.
- Danach: `make gates`, Messung der Größe neu, die Mutationen in *Gesehen* nachtragen.

**Am Binary** (Implementer, Wegwerfprobe außerhalb des Repos wie das Audit, eigener Upstream auf der Loopback, nicht eingecheckt): 14 Fälle mit 20 Canary-Werten der Formen 1 und 2, mit `SERVICE_ODATA_VERSION` 4.0 und 2.0. Das Binary vom Stand auf `main` vor diesem Slice hielt in `DATA_DIR`, `stdout` und `stderr` 16 Werte, die weg sein sollen, das neue keinen; die Klartext-Werte (erstes Segment, nicht gelisteter Name) stehen bei beiden.

**Am Binary, Fix-Runde** (Implementer, Wegwerfprobe über die Hilfen von `tests/e2e`, nicht eingecheckt, Container ohne Netz): 36 Pfade im Modus `record` mit je vier Canary-Werten (Anfrage, Antwort, Kopfzeilen je eines Teils in Anfrage und Antwort), 27 mit Soll weg (16 Geheimnis-Pfade, 11 `$batch`), 9 als Grenze. Das neue Binary hielt bei den 27 keinen Wert in `DATA_DIR`, `stdout` und `stderr`, das Binary mit der Pfadregel vor der Fix-Runde bei 23 von ihnen; die 9 Grenzfälle (darunter `NS.password`, `%252570assword`, `Files('a%2Fpassword')`) trugen bei beiden alle vier. Der Upstream sah jeden Pfad wie vom Client gesendet. Das Abspielen prüft die Probe nicht.

**Auflagen nach der Verifikation** (Implementer, `2026-11-30-slice-redaction-orte-verifikation`; ohne zweites Review und Verify):

- *V-1* (Fänger an den Aufrufstellen, Zeilen I9, I10; Produktcode unverändert). Menge: die vier Stellen, die den `Pfad` weiterreichen: Aufnahme der Antwort und des Requests (`record/ende.go`), die Weitergabe in `capture/pipeline.go`, der Request beim Abspielen (`replay/key.go`). Fänger: `TestAufrufstelleAntwortPfad` (768 Fälle), `TestAufrufstelleRequestPfad` (384), `TestAufrufstelleReplayPfad` (192), je eine Schleife mit Zählprüfung. In keinem Pfad nennt der Name vor `$value` ein gelistetes Wort (`/Users(7)/password/hash`, `/Users(8)/password%20`).

| Achse | Antwort | Request | Replay | Rot gesehene Mutation, nicht im Befund genannt |
|---|---|---|---|---|
| Stelle der Weitergabe | `ende.go`, `pipeline.go` | `ende.go`, `pipeline.go` | `key.go` | `Pfad` in `pipeline.go` leer bei `$value`, bei `Content-Encoding`, bei `$count` |
| Pfad (2 mit Soll weg, 1 mit gelistetem Namen allein im ersten Teil, 1 `$batch`) | 4 | 4 | 4 | voller Pfad samt Root: Antwort bei `Content-Encoding`, Request und Replay ohne Länge |
| Body und Suffix (ohne, `/$count`, `/$value`; Antwort dazu Text eines `$value`) | 4 | 3 | 3 | `Pfad` leer bei `/$count` (Antwort), bei `/$value` (Replay) |
| `Content-Encoding` (ohne, `identity`, `gzip`, `deflate`; Replay die ersten zwei) | 4 | 4 | 2 | `Pfad` leer bei `Content-Encoding` (Request, Replay), bei `deflate` (Antwort) |
| Länge (bekannt, -1) | gilt nicht | 2 | 2 | voller Pfad samt Root ohne Länge (Request, Replay) |
| Status (200, 302, 404, 500) | 4 | gilt nicht | gilt nicht | `Pfad` leer bei `$value` ab Status 400 |
| Methode | 3 | 4 | 4 | `Pfad` leer bei `DELETE` (Antwort, Replay), bei `PATCH` (Request) |

  19 Mutationen, je für sich: die vier genannten (`Pfad` der Antwort leer bei `$value`; leer bei `Content-Encoding`; im Replay leer ohne Länge; beim Request leer ohne Länge), die zwölf der letzten Spalte in `ende.go` und `key.go` und die drei in `pipeline.go`. Jede ist mit den neuen Tests rot, aus der Zusage (Blob mit Klartext, geschwärzt statt Klartext oder `ODR-E5001`), und mit dem Stand der zwei Testdateien vor dieser Änderung grün. Je Mutation ein Lauf von `go test -count=1` über die Pakete `record` und `replay` in einem Container ohne Netz; die Nullprobe ist mit beiden Ständen grün. Kein Fänger hängt an Nebenläufigkeit.

- *Akzeptiertes Negativ zu V-1* (Grund: die Eigenschaften eines Aufrufs sind unbeschränkt). Geführt sind die Achsen und Elemente der Tabelle. Nicht geführt: weitere Methoden und Statuswerte, Ketten aus zwei Kodierungen, weitere Header und Query. Folge: eine Weitergabe, die allein davon abhinge, bliebe grün. Ohne Wirkung und darum ohne Fall: der Request als Text (auf jedem Pfad `typ`), `$metadata` (der Pfad trifft keine Regel), die Zählung als Text (`SPEC-118` Nr. 12 c) und im Replay jede andere Kodierung als `identity` (`ODR-E5001`).
- *V-4* (Handbuch): am gebauten Binary bestätigt (Wegwerfprobe über die Hilfen von `tests/e2e`, nicht eingecheckt, Container ohne Netz, Modus `record`): unter `/Users(1)/%2570assword;q=50%25` stehen Anfrage- und Antwortwert in der Ablage, unter `/Users(1)/%2570assword` und `/Users(1)/p%61ssword;x=%25zz` nicht. Der Absatz *Eigenschaft im Pfad* nennt den Durchgang mit ungültiger Kodierung (`SPEC-118` Nr. 14 b); Vertrag und Code unverändert.
- *V-3* nur vermerkt (§6). *V-2* ist hier nicht bearbeitet.

**Messung der Größe** (Implementer, `AGENTS.md` §3.14): 2063 Zeilen (2030 Einfügungen und 33 Löschungen; Summe aus `git diff --numstat 295c4d66..<letzter Commit>` über die Pfade des Blocks), unter der Marke 2100 (*S* = 1515). Darin 53 Zeilen aus `main` (`src/hexagon/services/record/capture/ursachen_test.go`, [slice-test-aufnahme-zaehlung](../done/slice-test-aufnahme-zaehlung.md), `SPEC-128` Nr. 10 g); ohne sie 2010.

**Größenmarke** (Teil des Architect: `pfad`, `produktcode`, `fakes`; Teil des Planner: `basis`, `schaetzung`, `marke`; Planner, 2026-11-30, `SPEC-128` Nr. 1: 15 Zeilen, *a* = 0, *b* = 15, *f* = 1, *p* = 115):

```groessenmarke
pfad: src/hexagon/model/redaction.go
pfad: src/hexagon/model/redaction_test.go
pfad: src/hexagon/model/redaktor.go
pfad: src/hexagon/model/redaktor_json.go
pfad: src/hexagon/model/redaktor_pfad.go
pfad: src/hexagon/model/redaktor_pfad_test.go
pfad: src/hexagon/model/export_test.go
pfad: src/hexagon/model/redaktor_text.go
pfad: src/hexagon/model/redaktor_test.go
pfad: src/hexagon/model/redaktor_text_test.go
pfad: src/hexagon/services/record
pfad: src/hexagon/services/replay
pfad: tests/e2e
pfad: tests/integration
pfad: tools/harness/test-security.sh
produktcode: 115
fakes: 1
basis: 295c4d66
schaetzung: 1515
marke: 2100
```

Der Implementer ergänzt eine Datei, die er neu anlegt und die der Block nicht deckt (etwa eine weitere Datei unter `src/hexagon/model/`), im Block (`AGENTS.md` §3.9).

**Verzeichnisse des Blocks** (`SPEC-128` Nr. 11; das Programm prüft die Nummer noch nicht und kennt den Schlüssel `teilt` nicht): `src/hexagon/services/record`, `src/hexagon/services/replay`, `tests/e2e` und `tests/integration` nennen auch [slice-redaction-header-query](../done/slice-redaction-header-query.md) (außer `tests/integration`) und [slice-redaction-body-links](../done/slice-redaction-body-links.md); beide starten erst nach diesem Slice. Unter `tests/integration` nennen [slice-expand-ausfuehrung](../open/slice-expand-ausfuehrung.md) und [slice-v2-rundlauf](../done/slice-v2-rundlauf.md) einzelne Dateien. Wird einer davon vor dem Ende dieses Slice gemergt und per `git merge main` aufgenommen, zählt die Messung seine Zeilen mit (`SPEC-128` Nr. 10 g); der Eintrag `ueberschreitung` oder die Handoff-Notiz nennt sie dann.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): Der Architect ist fertig (Spezifikation, `SPEC-041`, Raster, Tabelle, Teil des Blocks nach `SPEC-128`), der Planner hat geschnitten und die Größenmarke gesetzt, und kein anderer Slice der Gate-Kette oder des Handbuchs liegt in `in-progress/`: Der Slice ändert `harness/README.md` und den Treiber von `make test-security` ([Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln) Nr. 7) und schreibt dasselbe Handbuch wie die offenen Slices von [welle-benutzerhandbuch](../welle-benutzerhandbuch.md). Reihenfolge: dieser Slice, [slice-redaction-header-query](../done/slice-redaction-header-query.md), [slice-redaction-body-links](../done/slice-redaction-body-links.md); alle drei vor den offenen Handbuch-Slices, weil nur sie an M7 hängen (Setzung des Planners).

**Größe:** Marke 2100 Zeilen (Summe aus `git diff --numstat` über die Pfade des Blocks, Tests eingeschlossen; *S* = 1515, keine Schnittfrage).

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): Eine der Formen verlangt beim Bauen einen Eingriff, den der Vertrag nicht nennt (etwa in Import, Mock oder Persistenz).
- `in-progress` → `open` (blockiert — Carveout?): Eine Form lässt sich nur mit einer Folge umsetzen, die der Owner nicht bestätigt hat (etwa Verlust der Replayfähigkeit über die in §1 genannten Folgen hinaus oder ein Bruch des Imports); die Frage geht an den User.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Die DoD ist vollständig, `make test-security` mit der Matrix und `make gates` sind grün, Review und Verifikation liegen vor, der Zweig ist gemergt und die Closure-Notiz trägt den Lerneintrag. Der neue Lasttest ist keine Bedingung dieses Slice; er läuft nach [slice-redaction-body-links](../done/slice-redaction-body-links.md) (Roadmap, M7). `make gegenproben` und der Stempel gehören dem Integrationsschritt.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

**Fragen an den Architect** (vor dem ersten Code-Commit, `AGENTS.md` §3.12; Frage 3 und 4 führt [slice-redaction-header-query](../done/slice-redaction-header-query.md)):

1. `$batch` als JSON — **Ausgang:** entschieden, `SPEC-118` Nr. 3: jedes Segment, einmal dekodiert, ohne Beachtung der Schreibweise; jeder JSON-Typ; beide Richtungen, V2 wie V4, auch eine JSON-Fehlerantwort; `unsafe`/`typ`, `failed`, Weiterleitung unverändert, auch bei totem Upstream.
2. Eigenschaft im Pfad — **Ausgang:** entschieden, `SPEC-118` Nr. 12: Segmente ab dem zweiten, eigene Muster eingeschlossen; jeder String jeder Tiefe (damit sind Hülle `d`, Sammlungen und Fehler-Bodies gedeckt und nicht verworfen), Zahl `nichtstring`, `@`-Mitglieder ausgenommen; `Pfad` in beiden Richtungen; Import liest Property-Pfade nicht (`SPEC-127` Nr. 8 b).
5. `LH-FA-14.a` — **Ausgang:** eingetragen, im bestätigten Umfang. Ob eine Grenze zusätzlich ins Lastenheft gehört, entscheidet der Architect nicht: offene Entscheidung 1 unten. Der Start hängt nicht daran.
6. Canary — **Ausgang:** entschieden, `SPEC-041` Nr. 11: Matrix M1 bis M18 mit Soll je Zeile, 591 Zellen, Folgephasen; dieser Slice stellt M1 bis M3 und M6 um, [slice-redaction-header-query](../done/slice-redaction-header-query.md) M8, M9 und die neuen Query-Namen, [slice-redaction-body-links](../done/slice-redaction-body-links.md) M11 bis M13.

**Offene Entscheidungen** (`AGENTS.md` §3.13; keine blockiert den Start):

1. **Lastenheft.** `LH-QA-04` sagt „Konfigurierte Geheimnisse dürfen nicht in persistenten Recordings … erscheinen“. Dasselbe Passwort in Pfad, `$filter` oder Freitext steht nach der bestätigten Grenze im Klartext; die Spezifikation kann das Lastenheft nicht verengen. Soll `LH-FA-14` (Out-of-Scope) oder `LH-QA-04` einen Satz dazu bekommen, solange das Lastenheft `Draft` ist? Vorschlag des Architect: ein Satz in `LH-FA-14` Out-of-Scope („Werte in Pfad und Schlüssel, in `$filter`, in Freitext und unter nicht konfigurierten Namen“). — **Ausgang:** entschieden (User, 2026-11-30): ja; Lastenheft 0.12.0, `LH-FA-14` Out-of-Scope mit allen bestätigten Grenzen und Bezugnahme bei `LH-QA-04`.
2. **Neue Klartext-Fälle der Textregel** (URL in einer URL kodiert, URL in einem Mitgliedsnamen, Benutzerangabe mit unkodiertem Trennzeichen oder über der Grenze): die Matrix dieses Slice führt die ersten zwei in M18. — **Ausgang:** entschieden (User, 2026-11-30): anerkannt, `LH-FA-14.a`; M18 nennt sie als bestätigte Grenze, die Zahl der Zellen bleibt.
3. **Rest der Pfadschreibweisen** (Review F-4; `LH-FA-14`, `LH-QA-04`; Frage an den User): Bleiben diese drei Fälle Klartext-Grenzen im *Out-of-Scope* von `LH-FA-14`, oder werden sie gehärtet? (a) ein qualifizierter Name im Pfad (`/Users(1)/NS.password`); (b) die JSON-Antwort eines asynchronen `$batch` unter einer Statusadresse ohne den Teil `$batch`; (c) Schreibweisen, die erst der Dienst als `$batch` oder gelisteten Namen deutet und die `SPEC-118` Nr. 14 nicht erfasst. Vorschlag des Architect: Grenze, alle drei. Der Satz „unter Namen, die keine Redaktionsregel nennt" lässt sich darauf lesen, ist dafür aber nicht bestätigt; die Spezifikation führt sie als *Ungeprüft*. — **Ausgang:** entschieden (User, 2026-11-30): ja, alle drei sind Klartext-Grenzen, keine Härtung; Lastenheft 0.14.0 (`LH-FA-14` Out-of-Scope), `LH-FA-14.a`, [offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 20. Am Verhalten ändert sich nichts; `SPEC-118` *Ungeprüft* und das Handbuch nennen die Fälle als Grenze.

4. **Gelisteter Name hinter `;` in der Query** (Verifikation V-2; `LH-FA-14`, `LH-QA-04`): `raw_query` wird allein an `&` zerlegt, der Wert hinter `;access_token=` steht im Klartext. Bestand, nicht von diesem Slice eingeführt. Dem User am 2026-11-30 vorgelegt, mit der Empfehlung: härten in Teil II, sofern ohne Nebenwirkung auf `$expand`. — **Ausgang:** offen; **Adresse:** der User, [offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 21.
5. **Fünf weitere unbestätigte Randfälle** (`LH-FA-14`): `null` und Wahrheitswert unter treffendem Namen; Fragment ohne `name=`; konfigurierter Name mit `?`, `"`, `<` oder `>`; Groß- und Kleinschreibung jenseits von ASCII; kodierte URL außerhalb von URL, Freitext und verpacktem Inhalt. Dem User am 2026-11-30 vorgelegt, mit der Empfehlung: alle fünf als Grenze. — **Ausgang:** offen; **Adresse:** der User, [offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 22.

**Vermerkt aus der Verifikation** (V-3, `2026-11-30-slice-redaction-orte-verifikation`) — **Ausgang:** entfallen; die zwei Risiken stehen unten getrennt, jedes mit Ausgang. Die Tabelle in §3 hat 17 Zeilen (I16 und I17 aus der Fix-Runde), die Schätzung 1515 stammt von 15; die Marke ist vor dem Code gesetzt und bleibt (§7, *Größe*).

**Risiken** (Ausgang: Planner, Closure, 2026-11-30):

- Record und Replay laufen im Match-Key auseinander, weil nur eine Seite den `Pfad` übergibt (`BEO-REPO/schreiber-und-leser-nicht-als-paar-geprueft`). — **Ausgang:** entfallen; beide Seiten übergeben den Pfad (I9, I10), die Verifikation sah am Binary in `replay` mit anderem Wert 22 Treffer mit `X-Recorder-Match-Redacted`. Ohne eigenen Rundlauf bleiben die Formen aus `SPEC-118` Nr. 14 und ein Geheimnis-Pfad in `hybrid` (akzeptierte Negative in §3).
- Die Property-Regel verwirft oder schwärzt mehr als gemeint (Entity-Set oder Navigation mit gelistetem Namen, Hülle der Version 2), und Replay oder Import brechen. — **Ausgang:** entfallen; der erste Teil des Pfads zählt nie, Import und Replay blieben in Review und Verifikation heil. Die Mitschwärzung einer Navigation ist vertraglich und steht im Handbuch (akzeptiertes Negativ I15).
- Die Härtung deckt die gemessenen Fälle, nicht die Klasse (`BEO-REPO/fix-deckt-die-genannte-mutation-nicht-die-klasse`); das Audit maß jede Zelle einmal und nicht Version 2, Trailer, TLS, mehrere Services, den schreibenden Upstream-Fallback und freie Seiten der Datenbank (§7 dort). — **Ausgang:** weiter offen; Register `BEO-REPO/fix-deckt-die-genannte-mutation-nicht-die-klasse`. Im Slice trat die Form zweimal auf und ist behoben (Pfadschreibweisen, F-4; Fänger der Text-Antwort, V-1). Weiter ungemessen: Trailer, TLS, mehrere Services, der schreibende Upstream-Fallback, freie Seiten der Datenbank, Version 2 beim Abspielen; geführt im [Beleg-Stand](../beleg-erstabnahme.md), *Redaction*.
- Ein Handbuch-Satz bleibt falsch stehen, weil kein Gate ihn bindet (`BEO-REPO/berichtigung-erreicht-nicht-jede-stelle`). — **Ausgang:** entfallen für diesen Slice; die Verifikation fand alle Absätze aus DoD Punkt 3 berichtigt. Die Sätze zu Kopfzeilen und Query ändert Teil II, die zu Links im Body [slice-redaction-body-links](../done/slice-redaction-body-links.md).
- Eine Folge im Betrieb aus §1 fehlt im Handbuch (`BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch`). — **Ausgang:** entfallen; die Folgen aus §1 stehen im Handbuch. Eine Grenze außerhalb von §1 (V-4, Durchgang mit ungültiger Kodierung) fehlte und ist nachgetragen; sie zählt im Register.

**Randformen** (`AGENTS.md` §3.16):

| Operation | fehlender Wert | leerer Wert | unbekannter oder fremder Wert | Abbruch | Wiederholung |
|---|---|---|---|---|---|
| `$batch` als JSON verwerfen | kein `Content-Type`: `typ` (`SPEC-118` Nr. 3); `Pfad` leer: keine Regel (`SPEC-118` Eingang `Pfad`) | leerer Body: `none` (`SPEC-118` Nr. 2, 3) | Teil `batch`, `$batchx`: keine Regel; anderer Typ: wie bisher (`SPEC-118` Nr. 3); andere Schreibweisen: Nr. 14 | `SPEC-118` Nr. 7 (`eingabe`) und Nr. 9; Upstream tot: `SPEC-118` Nr. 3 | `SPEC-118` Nr. 8 |
| Body unter Geheimnis-Pfad schwärzen | kein Teil ab dem zweiten: keine Regel (`SPEC-118` Nr. 12) | leere Teile zählen nicht (Nr. 14 d), leere Vergleichsform trifft nie (Nr. 12); leerer String: Änderung wie Nr. 5; leerer Body: Nr. 2 | nicht gelisteter Name, `$`-Teil (Nr. 12); ungültiges `%XX`, qualifizierter Name, `;`, Hochkomma (Nr. 14) | `SPEC-118` Nr. 7, 9 | `SPEC-118` Nr. 8 |
| Match-Key beim Abspielen bilden | Request ohne Body: `SPEC-135` Nr. 7 a | leerer Body: `SPEC-116` Nr. 6 | nicht redigierbarer Body (`$batch`, Zahl im Geheimnis-Pfad): `ODR-E5001` (`SPEC-135` Nr. 7 c) | Kontextfehler ohne Code (`SPEC-135` Nr. 7 c) | `SPEC-116` Nr. 8 (Idempotenz) |

**Zusatztabelle** (Paare von Verstößen und Modi):

| Fall | Entscheidung | Fänger |
|---|---|---|
| JSON-`$batch` mit kaputtem JSON | `typ` vor jeder Inhaltsprüfung (`SPEC-118` Nr. 3) | I1 |
| `$batch` und Geheimnis-Segment | `typ` (`SPEC-118` Nr. 3) | I1 |
| Geheimnis-Pfad und gelisteter Name mit Objekt | `nichtstring` (`SPEC-118` Nr. 5, 12 a) | I5 |
| `record` | Formen 1 und 2 (`SPEC-119` Nr. 8, `SPEC-121` Nr. 5) | I9 (Aufrufstellen: §3, V-1), I11, Matrix |
| `replay` | gleicher Key (`SPEC-135` Nr. 7) | I10 (Aufrufstelle: §3, V-1), I14 |
| `mock` | gilt nicht: kein Match-Key, Geschriebenes wird nicht redigiert (`SPEC-053`) | akzeptiertes Negativ (Entscheidung des Owners) |
| `hybrid` | Replay-Fallback wie `replay`; der Upstream-Fallback speichert nichts | I10 (`TestM4/Replay-Fallback` für den Pfad; Geheimnis-Pfad in `hybrid`: Negativ in §3) |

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

**Closure** (Planner, 2026-11-30, Zweig `slice-redaction-orte`, Stand `e3176edb`). Geliefert: ein `$batch` als JSON wird in beiden Richtungen nicht gespeichert; unter einem Pfad, der eine gelistete Eigenschaft nennt, werden Strings geschwärzt, und eine Zahl verwirft den Body; beides mit der Vergleichsform der Pfade (`SPEC-118` Nr. 3, 12, 14); Record und Replay übergeben denselben Pfad; `make test-security` führt die Matrix der Orte; das Handbuch beschreibt beide Formen.

**Beleg-Stand** (`LH-FA-14`, `LH-QA-04`):

- **Belegt durch Teil I:** aus dem Audit die zwei klar verletzten Fälle (JSON-`$batch` samt `Authorization`, `Cookie`, `Set-Cookie` und `url` seiner Teile; Einzel- und komplexe Eigenschaft `password` und `secret`), in den Formen aus `SPEC-118` Nr. 14, nur für neue Aufzeichnungen. Fänger: Unit- und Rundlauf-Tests (I1 bis I11, I16, I17), Matrix mit 591 Zellen (99 geschwärzt, 41 verworfen, 451 Klartext) samt Import, Workspace, Snapshot und Replay.
- **Offen:** Kopfzeilen mit Adressen samt Benutzerangabe und Fragment, vier Query-Namen ([slice-redaction-header-query](../done/slice-redaction-header-query.md)); Query-Werte in Links im Body ([slice-redaction-body-links](../done/slice-redaction-body-links.md)); Nr. 21 und 22 der [offenen Entscheidungen](../README.md#frühere-liste-offener-entscheidungen). `LH-FA-14` und `LH-QA-04` sind damit weiter nicht erfüllt.

**Befunde** (je ein Lauf, keine zweite Runde): Review `2026-11-30-slice-redaction-orte-review` (1 MEDIUM, 2 LOW, 4 INFO), Verifikation `2026-11-30-slice-redaction-orte-verifikation` (V-1 bis V-4).

- F-1 (MEDIUM), F-2, F-3, F-4, F-5: in der Fix-Runde bearbeitet (§3); F-4 mit `SPEC-118` Nr. 14 und drei vom User bestätigten Grenzen, F-5 mit `SPEC-041` Nr. 11 d. F-6, F-7 (INFO): ohne Code, als Negative in §3.
- V-1 (MEDIUM) und V-4 (INFO): in `0f78d535` umgesetzt; Produktcode unverändert, **nicht erneut geprüft**. V-2 (LOW): Nr. 21. V-3 (INFO): §6.
- Gesehen, ohne Folge-Auftrag (Verifikation): unter einem Geheimnis-Pfad wird auch `value@odata.type` zum Marker (nur ein `@` am Anfang des Namens nimmt aus); ein typisierter Client kann mit `REPLAY_REDACTED_BODIES=true` daran scheitern. Das entspricht dem Vertrag.

**Gates:** `make gates` auf `e3176edb` (enthält `main` `d6b7a876`): der Stempel unter `.harness/state/` nennt diesen HEAD und passt zum Arbeitsbaum (Zeitpunkt 11:31). Die Closure hat den Lauf nicht wiederholt und kennt seine Ausgabe nicht; ob `test` und `race` darin ausgeführt wurden oder aus dem Schicht-Cache kamen, belegt der Stempel nicht. Frisch (`--no-cache-filter`) belegt sind beide Stufen allein durch die Verifikation auf `17d5fad6`, vor den Tests zu V-1. Für die Änderungen der Closure (nur Doku) sind `make docs-check`, `make zeichen-check` und `make groessenmarke` gefahren. `make gegenproben` ist nicht gefahren.

**Größe:** 2063 Zeilen von Marke 2100 (`make groessenmarke`, auf `e3176edb` vor der Closure), darin 53 aus `main` über das Verzeichnis `src/hexagon/services/record`; ohne sie 2010. Die Schätzung 1515 stammt von 15 Tabellenzeilen, die Tabelle hat 17 (`SPEC-128` ergibt 1675). Die Marke ist nicht ersetzt, kein Eintrag `ueberschreitung`.

**Abweichung zu §5:** *der Zweig ist gemergt* ist beim Wechsel nach `done/` noch nicht erfüllt; der Merge gehört dem Integrationsschritt.

**Lerneintrag** (`modul-05-planning-harness.md` §Closure- und Lerneintrag-Regeln; keine Regel ist verkörpert, darum kein Anker):

- Neuer Sensor: die Matrix der Orte in `make test-security` (`SPEC-041` Nr. 11) führt Ort mal Name als literale Liste mit Soll je Zelle, auch die Zellen, die bewusst Klartext sind. Sie ist der Ort, an dem Teil II und die Body-Links ihr Soll umstellen. Sie prüft die Formen ihrer Zeilen, nicht jede Pfadschreibweise.
- Benannte Spec-Lücke (`LH-FA-14`, `LH-QA-04`): ein gelisteter Query-Name hinter `;` wird nicht erkannt; das Lastenheft nennt den Fall nicht ausdrücklich, und ob seine Grenze *nicht gelistete Namen* ihn deckt, ist Lesart (Nr. 21).
- Gezählt, nicht verkörpert (Test): ein Fänger für eine neue Redaction-Regel führt mindestens einen Fall, in dem keine ältere Regel dasselbe Ergebnis erzeugt. In jedem `$value`-Fall der Aufrufer-Tests und der Matrix stand der gelistete Name unmittelbar vor `$value`; dort schwärzt schon die Namensregel, und die Mutation am `Pfad` blieb grün (V-1).
- Gezählt, nicht verkörpert (Vertrag): vergleicht eine Regel Namen in einem Pfad, gehört die Vergleichsform (Kodierung, Trennzeichen, Zusätze) vor den Code; sie kam erst mit dem Review (F-4).

**Register:** je eine Datei `evidence/slice-redaction-orte.md` in `BEO-REPO/fix-deckt-die-genannte-mutation-nicht-die-klasse` (V-1), `fixture-gleicht-dem-wert-der-mutation` (V-1), `vertrag-sagt-mehr-zu-als-ein-gate-prueft` (F-1), `akzeptiertes-negativ-ohne-folge` (F-2), `randform-erst-im-review-entschieden` (F-4), `folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (V-4), `bedingter-blockpfad-zaehlt-fremde-zeilen` (53 Zeilen). `folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` erreicht damit 3×; ihr Ausgang gehört dem Lese-Schritt der nächsten Welle-Closure, dieser Slice weist keinen zu (§8 hatte ihn *bei der Closure* genannt). Die Zeile *Stand* von `luecke-gegen-die-anforderung-erst-beim-beschreiben-gefunden` ist nachgezogen.

**Paarungen:** Anker: kein Feld `liegt in`, nichts zu paaren. Folge-Slices: [slice-redaction-header-query](../done/slice-redaction-header-query.md) und [slice-redaction-body-links](../done/slice-redaction-body-links.md) bestehen unter `open/` und führen die Sendung in §1. Register: jede genannte Kennung besteht als Verzeichnis mit `evidence/`.

**Offen für den Integrationsschritt:** Merge nach `main`, danach `make gates` im Hauptbaum mit frisch ausgeführten Stufen `test` und `race`, `make gegenproben` samt Stempel (`src` ist Eingabe), CI-Lauf nach einem Push auf Anweisung des Users; danach der Stand `basis` für Teil II. Der Lasttest `abnahme` folgt nach den drei Härtungs-Slices (Roadmap, M7).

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
- `BEO-REPO/antwort-des-owners-auf-weniger-faelle-als-der-vertrag-traegt` (1×, offen): der Klartext in M17 und M18 ist seit dem 2026-11-30 bestätigt ([offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 14).
- `BEO-REPO/bedingter-blockpfad-zaehlt-fremde-zeilen` (6×, geplant): der Block nennt vier Verzeichnisse (§3).
- Verkörpert und hier einschlägig: `BEO-REPO/fix-deckt-die-genannte-mutation-nicht-die-klasse` (85), `BEO-REPO/berichtigung-erreicht-nicht-jede-stelle` (64), `BEO-REPO/vertrag-sagt-mehr-zu-als-ein-gate-prueft` (96), `BEO-REPO/unbeschraenkte-menge-ohne-benannte-pruefgrenze` (43), `BEO-REPO/menge-ohne-ihre-positionen` (31), `BEO-REPO/schreiber-und-leser-nicht-als-paar-geprueft` (3).

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
