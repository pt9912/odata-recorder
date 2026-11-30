# Slice slice-redaction-body-links: Geheimnisse in URLs innerhalb eines Bodys werden geschwärzt

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** ohne Welle, aus demselben Grund wie beim Vorgänger [slice-redaction-orte](slice-redaction-orte.md).

**Bezug:** `LH-QA-04` (Datensicherheit), `LH-FA-14` (Schutz sensibler Aufzeichnungsdaten), `LH-RB-04` (Schutz von Daten und Zugangsdaten). Keine ADR.

**Berührte Spec-Stellen:** `LH-FA-14.a` in der Spezifikation · `SPEC-115` (Query-Namen) · `SPEC-116` (Match-Key) · `SPEC-117` (Replayfähigkeit) · `SPEC-118` (Redaktor der Bodies) · `SPEC-135` (Replay) · die Regel *Redaction und Import* · `SPEC-041` (`harness/vertraege/`, Security-Tests). Der Architect berichtigt die Liste, wenn er den Vertrag schreibt.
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

**Entscheidung des fachlichen Owners** (User, 2026-11-30, Antwort „a und b, ja“): Slice B läuft nach A ([slice-redaction-orte](slice-redaction-orte.md)), beide vor `Accepted` des Lastenhefts. Dem User wurde B so genannt: Geheimnisse in Links werden geschwärzt, das Weiterblättern beim Abspielen bleibt, betroffene Antworten brauchen `REPLAY_REDACTED_BODIES=true`. Grundlage ist `2026-11-29-redaction-audit` §5.2.

**Liefert** (Vorschlag des Audits; die Regeln im Einzelnen setzt der Architect vor dem Code in die Spezifikation):

- In jedem JSON-String wird der Wert hinter `?`, `&` oder `#` mit gelistetem Query-Namen und `=` ersetzt, auch bei maskierten Schrägstrichen und Zeichen in der Escape-Schreibweise, streamend mit festem Speicher. Das trifft `@odata.nextLink`, `deltaLink`, `id`, `__next`, `uri` und künftige Annotationen ohne Namensliste.
- Der falsche Satz in `LH-FA-14.a`, Link-Annotationen seien über `REDACT_JSON_PATHS` schwärzbar, wird berichtigt.

**Folgen im Betrieb** (`2026-11-29-redaction-audit` §5.2, §5.3): Das Blättern trifft beim Abspielen, weil der Folge-Request denselben redigierten Match-Key bildet; die betroffene Seite gilt als geschwärzt und liefert ohne `REPLAY_REDACTED_BODIES=true` `ODR-E5008`. Falschtreffer in Freitext mit `?code=` und Ähnlichem sind möglich. Bestehende Datenverzeichnisse behalten den Klartext und werden neu aufgezeichnet.

**Sendungen an diesen Slice** (Planner, 2026-11-30, `AGENTS.md` §3.13):

- aus den [offenen Entscheidungen](../offene-entscheidungen.md) Nr. 13: die Berichtigung der Handbuch-Sätze, die B falsch macht (DoD, Punkt 3), und die Zellen des Canary zu URLs im Body (DoD, Punkt 2);
- aus [slice-handbuch-record-replay](../done/slice-handbuch-record-replay.md) §6: der Befund F-10 (Query-Werte in Links innerhalb von Bodies);
- aus [slice-redaction-orte](slice-redaction-orte.md) §1: die URLs in Strings eines Bodys.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Die vier Formen von A (JSON-`$batch`, Eigenschaft im Pfad, Header mit URL, Query-Ausgangsliste) — [slice-redaction-orte](slice-redaction-orte.md); B setzt sie voraus.
- Die vom Owner am 2026-11-30 bestätigten Klartext-Grenzen, auch innerhalb eines Links: Pfad und Schlüssel, `$filter`, Freitext ohne URL-Form, nicht gelistete Namen — Entscheidung, kein Code.
- Die nicht bestätigten Punkte aus `2026-11-29-redaction-audit` §5.4 (`$search`, `$apply`, Alias, JSON Patch, Name-Wert-Paare, kodierte Strings, EDMX, `$value` mit Schlüssel als Segment) — offen beim User ([offene Entscheidungen](../offene-entscheidungen.md) Nr. 14).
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
- [ ] **Canary** (`LH-QA-04`, Nachweis zu `LH-RB-04`): `make test-security` führt die Zellen der URLs im Body (jede Annotation aus `2026-11-29-redaction-audit` §6 samt `__next` und `uri`, mit Query, Benutzerangabe und Fragment) mit dem Soll nach dem Vertrag von B; die Zahlen in `SPEC-041` und `harness/README.md` stimmen.
- [ ] **Handbuch** (`LH-RB-04`), `make handbuch-check` grün: Im Kapitel *Aufzeichnen und Wiedergeben* sind berichtigt die Absätze *Query-Werte in Links innerhalb eines Bodys* und *Steht ein Link in einem Mitglied*, der Zusatz *nicht in Links im Body* in der Zeile der Query-Parameter unter *Geschwärzte Werte*, der Satz *Die Namen der Tabelle schützen nicht jede Stelle*, unter *Was unterstützt ist* die Zeile *Absolute Links* (unverändert gespeichert gilt dann nicht mehr für geschwärzte Werte) und, falls A ihn nicht schon entfernt hat, der Punkt zu `url` unter *`$batch` als JSON*. Die Folgen aus §1 stehen dort; weitere Sätze, die B falsch macht, gehören dazu (`AGENTS.md` §3.9).

Ohne Zählung:

- [ ] Vor dem ersten Code-Commit (Architect): Vertrag in der Spezifikation, der Satz in `LH-FA-14.a` berichtigt, `SPEC-041` fortgeschrieben, Raster in §6 gefüllt.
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
| `spec/spezifikation.md`, `harness/vertraege/SPEC-041-test-security.md` | update (Architect, vor dem Code) | Vertrag der Schwärzung im String, Berichtigung in `LH-FA-14.a`, Zellen des Canary |
| `src/hexagon/model/redaktor.go`, `src/hexagon/model/redaction.go` | update | Leser der URL im String, streamend; den Leser der Header aus A mitnutzen |
| `src/hexagon/services/record/`, `src/hexagon/services/replay/` | update | soweit die Regeln dort eingehen (Match-Key, Replayfähigkeit) |
| `src/hexagon/services/baselineimport/` | prüfen | Import geschwärzter Strings und die Ketten der Coverage (`link_redigiert`) |
| Tests neben den genannten Dateien | neu / update | je Zusage Happy, Boundary, Negative (`LH-FA-14`); Rundlauf des Blätterns |
| `tests/e2e/sicherheit_canary_test.go`, `tests/e2e/sicherheit_suche_test.go`, `harness/README.md` | update | Zellen der Links |
| `docs/user/benutzerhandbuch.md` | update | DoD, Punkt 3 |

Die Leser des geänderten Verhaltens sucht der Architect vor dem Block der Größenmarke unter `tests/`, `src/` und `harness/vertraege/` und trägt sie hier ein (nach A, weil A dieselben Dateien ändert). Die Tabelle *Zusage · Fänger* und die Größenmarke samt Block entstehen vor dem Code (`AGENTS.md` §3.14, §3.15).

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): [slice-redaction-orte](slice-redaction-orte.md) liegt in `done/` (gemeinsamer Redaktor, Matrix des Canary und Handbuch-Kapitel), der Architect ist fertig, der Planner hat die Größenmarke gesetzt, und kein anderer Slice der Gate-Kette oder des Handbuchs liegt in `in-progress/` ([Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln) Nr. 7).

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

**Fragen an den Architect** (vor dem ersten Code-Commit, `AGENTS.md` §3.12; jede mit **Ausgang:** offen, Adresse Architect):

1. Welche Strings: allein Werte oder auch Mitgliedsnamen; Request-Bodies; Texte (`$value`, `$count`), die eine URL tragen; EDMX bleibt nach dem Vorschlag des Audits unverändert. Was nicht erfasst wird, steht als Grenze, und eine Grenze, die der Owner nicht bestätigt hat, geht an ihn — offen.
2. Grammatik: Beginn und Ende eines Werts, `\/`, `?`, `&`, `%XX` im Namen, Schreibweise, relative URLs, `;token=`, mehrere URLs je String, Marker erneut (Idempotenz), Grenze zwischen zwei Reads — offen.
3. Benutzerangabe und Fragment in einer URL **im Body**: Das Audit maß die Benutzerangabe dort als Klartext (§3.3), der Vorschlag §5.2 nennt allein Query-Werte hinter `?`, `&`, `#`. Dem User wurde „Geheimnisse in Links werden geschwärzt“ genannt. In den Umfang nehmen, oder als Grenze mit Frage an den User — offen.
4. Import und Coverage: Gilt ein String, der den Marker nur zum Teil trägt, als nicht beobachtet wie heute ein Wert mit Marker; was gilt für einen Schlüssel mit URL (`ODR-E6101`), für `@odata.id`, `editLink` und die Angaben `__metadata.uri` der Version 2, und wie wirkt es auf die Ketten (`link_redigiert`) — offen.
5. Replay: Welche Austausche werden dadurch nur mit `REPLAY_REDACTED_BODIES=true` abspielbar; Wirkung unter `strict`; Folge-Request mit dem Marker in der Query (`[REDACTED]`, auch kodiert) trifft denselben Match-Key — offen.

**Risiken** (Ausgang bei der Closure):

- Mehr Antworten als erwartet gelten als geschwärzt (jeder Link mit `?key=`, `?code=` oder `?sig=`), und das Abspielen verlangt häufig `REPLAY_REDACTED_BODIES=true`.
- Der Import bricht oder maskiert Werte, die bisher übernommen wurden.
- Die Menge der Schreibweisen ist unbeschränkt; die Härtung deckt die gemessenen Formen, nicht die Klasse (`BEO-REPO/fix-deckt-die-genannte-mutation-nicht-die-klasse`, `BEO-REPO/unbeschraenkte-menge-ohne-benannte-pruefgrenze`).
- Der Leser in jedem String verschlechtert den Durchsatz; der Lasttest misst Replay und Mock, nicht das Aufzeichnen.
- Ein Handbuch-Satz bleibt falsch stehen (`BEO-REPO/berichtigung-erreicht-nicht-jede-stelle`).

**Randformen** (`AGENTS.md` §3.16; Gerüst, die Zellen füllt der Architect vor dem ersten Code-Commit):

| Operation | fehlender Wert | leerer Wert | unbekannter oder fremder Wert | Abbruch | Wiederholung |
|---|---|---|---|---|---|
| URL im String eines Bodys schwärzen | Architect | Architect | Architect | Architect | Architect |
| Match-Key des Folge-Requests bilden | Architect | Architect | Architect | Architect | Architect |
| Geschwärzten Body abspielen | Architect | Architect | Architect | Architect | Architect |
| Geschwärzten Body importieren | Architect | Architect | Architect | Architect | Architect |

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
- `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (2×, offen): ein weiterer Fall erreicht die Schwelle.
- Verkörpert und hier einschlägig: `BEO-REPO/fix-deckt-die-genannte-mutation-nicht-die-klasse` (85), `BEO-REPO/unbeschraenkte-menge-ohne-benannte-pruefgrenze` (43), `BEO-REPO/menge-ohne-ihre-positionen` (31), `BEO-REPO/berichtigung-erreicht-nicht-jede-stelle` (64), `BEO-REPO/schreiber-und-leser-nicht-als-paar-geprueft` (3).

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
