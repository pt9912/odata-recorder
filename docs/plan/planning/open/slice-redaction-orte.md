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

**Berührte Spec-Stellen:** `LH-FA-14.a` und `LH-QA-04.a` in der Spezifikation · `SPEC-115` (Header, Query, `Location`) · `SPEC-116` (Match-Key) · `SPEC-118` (Redaktor der Bodies) · `SPEC-135` (Replay) · `SPEC-084` (Ausgangsliste der Query) · `SPEC-041` (`harness/vertraege/`, Security-Tests). Der Architect berichtigt die Liste, wenn er den Vertrag schreibt.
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

**Die vier Formen** (Vorschlag aus `2026-11-29-redaction-audit` §5.1; die Regeln im Einzelnen setzt der Architect vor dem Code in die Spezifikation):

1. **`$batch` als JSON** wird in beiden Richtungen nicht gespeichert, wie ein unbekannter Medientyp.
2. **Eigenschaft im Pfad.** Nennt ein Pfadsegment einen gelisteten JSON-Namen, gilt die Redaction auch für `{"value":…}` und die komplexe Property dieser Antwort und Anfrage.
3. **Header mit URL.** Benutzerangabe und Fragment werden geschwärzt, und neben `Location` und `Content-Location` werden `Link`, `Refresh`, `OData-EntityId`, `OData-Location` und `Referer` untersucht.
4. **Query-Ausgangsliste** zusätzlich mit `password`, `passwd`, `secret`, `refresh_token`.

**Folgen im Betrieb** (`2026-11-29-redaction-audit` §5): Ein aufgezeichneter JSON-`$batch` ist nicht abspielbar (`ODR-E5001`), die Weiterleitung bleibt unverändert; betroffene Antworten einer Eigenschaft brauchen `REPLAY_REDACTED_BODIES=true`; Anfragen, die sich allein in den neuen Query-Namen unterscheiden, teilen den Match-Key; bestehende Datenverzeichnisse behalten den Klartext und werden neu aufgezeichnet, und Anfragen mit betroffenen Werten finden alte Aufzeichnungen nicht mehr.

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
- [ ] **Canary** (`LH-QA-04`, Nachweis zu `LH-RB-04`): `make test-security` führt die Matrix nach `2026-11-29-redaction-audit` §6: Orte als literale Liste, über die Namenslisten gekreuzt, jede Zelle mit Soll *geschwärzt*, *verworfen* oder *Klartext* mit Grund (bestätigte Grenze, offen beim User Nr. 14 oder folgt in B), dazu die Folgephasen Import, Workspace, Snapshot und Replay; die Zellenzahlen in `SPEC-041` und in `harness/README.md` stimmen.
- [ ] **Handbuch** (`LH-RB-04`), `make handbuch-check` grün: Im Kapitel *Aufzeichnen und Wiedergeben* sind berichtigt die Absätze *Einzelne Property ohne `$value`*, *`$batch` als JSON* und *`Location` und `Content-Location`*; in der Tabelle unter *Geschwärzte Werte* die Zeile der Query-Parameter; der Absatz *Nicht geschwärzt werden außerdem* (andere Header, andere Query-Parameter, dazu die bestätigte Grenze Freitext); beim Abspielen der Punkt zu `Location`; unter *Was unterstützt ist* die Zeile *Bodies* (`$batch` als JSON); der Satz *Die Namen der Tabelle schützen nicht jede Stelle*. Das Handbuch sagt, dass bestehende Datenverzeichnisse den Klartext behalten und neu aufzuzeichnen sind. Weitere Sätze, die A falsch macht (etwa in *Welche Antwort beim Abspielen kommt* und unter *Fehlerbilder*), gehören dazu (`AGENTS.md` §3.9).

Ohne Zählung:

- [ ] Vor dem ersten Code-Commit (Architect): Vertrag der vier Formen in der Spezifikation, `SPEC-041` fortgeschrieben, die bestätigten Klartext-Grenzen mit Grund in `LH-FA-14.a`, Raster in §6 gefüllt.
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
| `spec/spezifikation.md`, `harness/vertraege/SPEC-041-test-security.md` | update (Architect, vor dem Code) | Vertrag der vier Formen, Matrix des Canary, Grenzen in `LH-FA-14.a` |
| `src/hexagon/model/redaction.go`, `src/hexagon/model/redaktor.go` | update | Header mit URL; Ziel der Eigenschaft; `$batch` mit JSON-Typ |
| `src/hexagon/services/record/capture/aufnahme.go`, `src/hexagon/services/record/ende.go` | update | Aufrufer des Redaktors beim Aufzeichnen |
| `src/hexagon/services/replay/key.go` | update | dasselbe Ziel wie beim Aufzeichnen; `redigiereBody` übergibt heute keines |
| `src/bootstrap/konfig_werte.go` | update | Ausgangsliste der Query-Namen |
| Tests neben den genannten Dateien, `src/bootstrap/m4_konfig_klassen_test.go` | update / neu | je Zusage Happy, Boundary, Negative (`LH-FA-14`); der Konfigurationstest liest die Listen |
| `tests/e2e/sicherheit_canary_test.go`, `tests/e2e/sicherheit_suche_test.go`, `tools/harness/test-security.sh`, `harness/README.md` | update | Matrix, Zählprüfung, Testnamen, Zeile des Ziels |
| `docs/user/benutzerhandbuch.md` | update | DoD, Punkt 3 |

Leser des geänderten Verhaltens (`grep` unter `src/`, `tests/`, `harness/vertraege/`, Planner 2026-11-30): `RedigiereBody` rufen allein `capture/aufnahme.go` und `replay/key.go`; `SPEC-041` Nr. 4, 6 und `sicherheit_suche_test.go` tragen die Zahlen der Listen und Stellen (9 Query-Namen, 94 Stellen), `harness/README.md` die 94; unter `tests/` und `src/` fand die Suche keine Anfrage mit `password=`, `passwd=`, `secret=` oder `refresh_token=` in der Query. Die Liste ist keine Messung der Leser; Architect und Implementer ergänzen sie.

Die Tabelle *Zusage · Fänger* und die Größenmarke samt Block entstehen vor dem Code (`AGENTS.md` §3.14, §3.15).

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): Der Architect ist fertig (Spezifikation, `SPEC-041`, Raster, Tabelle, Teil des Blocks nach `SPEC-128`), der Planner hat die Größenmarke gesetzt, und kein anderer Slice der Gate-Kette oder des Handbuchs liegt in `in-progress/`: Der Slice ändert `harness/README.md` und den Treiber von `make test-security` ([Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln) Nr. 7) und schreibt dasselbe Handbuch wie die offenen Slices von [welle-benutzerhandbuch](../welle-benutzerhandbuch.md). Reihenfolge: A vor B; beide vor den offenen Handbuch-Slices, weil nur sie an M7 hängen (Setzung des Planners).

**Größe:** Das Audit schätzt grob 700 bis 1000 Zeilen Diff samt Tests, Spezifikation und Canary; das ist keine Marke. Die Marke setzt der Planner nach dem Architect nach `SPEC-128`. Liegt sie über der Schnittgrenze, wird vor dem Code geschnitten; als Naht kommt Bodies (Formen 1 und 2) gegen Header und Query (Formen 3 und 4) in Frage, die Matrix des Canary geht dann mit dem ersten Teil.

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

**Fragen an den Architect** (vor dem ersten Code-Commit, `AGENTS.md` §3.12; jede mit **Ausgang:** offen, Adresse Architect):

1. `$batch` als JSON: Welches Pfadsegment (letztes oder jedes, `%24batch`, Schreibweise) und welche Content-Types (Parameter, `+json`) lösen die Regel aus? Was gilt für eine JSON-Fehlerantwort auf einen `multipart/mixed`-Batch, für eine tote Verbindung zum Upstream und für Version 2? Welcher `capture_status` und welcher Grund? — offen.
2. Eigenschaft im Pfad: welche Segmente (Klammern, `%XX`, Schreibweise, Navigation oder Typumwandlung mit gelistetem Namen, `$count`, `$value`); gelten eigene Einträge aus `REDACT_JSON_PATHS`; wie wirkt die Regel auf die Hülle `d` der Version 2 (dort ist das Wurzel-Mitglied ein Objekt und verwürfe nach dem Vorschlag den Body), auf Sammlungen und auf Fehler-Bodies; wie auf Import und Coverage (ein geschwärzter Schlüssel ergibt `ODR-E6101`)? `SPEC-118` verbietet heute Ziele für Request-Bodies — offen.
3. Header mit URL: Der Vorschlag nennt fünf Header; das Audit maß in §3.2 auch `X-Original-URL` im Klartext, §5.1 nennt ihn nicht. Aufnehmen oder als Grenze führen (dann Frage an den User)? Trennzeichen (`>`, `"`, `;`, Leerraum), mehrere URLs in `Link`, relative und ungültige URLs, Verhältnis zu `REDACT_HEADERS`, Wirkung als Vary-Header auf den Match-Key, Auslieferung des Markers beim Abspielen — offen.
4. Query-Liste: Zusammenspiel mit `SPEC-084`, Funktionsimport der Version 2 mit `?Password=`, Folge für den Match-Key — offen.
5. `LH-FA-14.a`: Eintrag der am 2026-11-30 bestätigten Grenzen im bestätigten Umfang (Pfad und Schlüssel, `$filter`, Freitext, nicht gelistete Namen) und nicht weiter. Die Spezifikation kann das Lastenheft nicht verengen: Reicht der Eintrag dort, oder braucht eine Grenze (vor allem der Pfad gegen `LH-QA-04`) einen Satz im Lastenheft, solange es `Draft` ist? Falls ja, geht die Frage an den Owner — offen.
6. Canary: Form der Matrix in `SPEC-041` (Orte, Soll und Grund je Zelle, Folgephasen), und welche Zellen B umstellt — offen.

**Risiken** (Ausgang bei der Closure):

- Record und Replay laufen im Match-Key auseinander, weil nur eine Seite das neue Ziel übergibt (`BEO-REPO/schreiber-und-leser-nicht-als-paar-geprueft`).
- Die Property-Regel verwirft oder schwärzt mehr als gemeint (Entity-Set oder Navigation mit gelistetem Namen, Hülle der Version 2), und Replay oder Import brechen.
- Die Härtung deckt die gemessenen Fälle, nicht die Klasse (`BEO-REPO/fix-deckt-die-genannte-mutation-nicht-die-klasse`); das Audit maß jede Zelle einmal und nicht Version 2, Trailer, TLS, mehrere Services, den schreibenden Upstream-Fallback und freie Seiten der Datenbank (§7 dort).
- Ein Handbuch-Satz bleibt falsch stehen, weil kein Gate ihn bindet (`BEO-REPO/berichtigung-erreicht-nicht-jede-stelle`).
- Eine Folge im Betrieb aus §1 fehlt im Handbuch (`BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch`).

**Randformen** (`AGENTS.md` §3.16; Gerüst, die Zellen füllt der Architect vor dem ersten Code-Commit):

| Operation | fehlender Wert | leerer Wert | unbekannter oder fremder Wert | Abbruch | Wiederholung |
|---|---|---|---|---|---|
| `$batch` als JSON verwerfen | Architect | Architect | Architect | Architect | Architect |
| Body nach der Eigenschaft im Pfad schwärzen | Architect | Architect | Architect | Architect | Architect |
| Header mit URL schwärzen | Architect | Architect | Architect | Architect | Architect |
| Query-Namen der Ausgangsliste | Architect | Architect | Architect | gilt nicht: reine Funktion ohne Strom, Architect bestätigt | Architect |
| Match-Key beim Abspielen bilden | Architect | Architect | Architect | Architect | Architect |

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
