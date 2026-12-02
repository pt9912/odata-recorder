# Slice slice-gegenproben-ohne-export: Der Lauf der Gegenproben exportiert kein Image

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** ohne Welle: es gibt keine Closure-Bedingung, die von der DoD dieses Slice verschieden ist.

**Bezug:** `LH-QA-06` (Reproduzierbarkeit der Prüfläufe), [ADR-0033](../../adr/0033-gegenproben-ohne-image-export-soll-bleibt.md) (Entscheidung, die dieser Slice umsetzt), [ADR-0005](../../adr/0005-gegenproben-ausserhalb-der-gate-kette.md) (Rahmen der Gegenproben).

**Berührte Spec-Stellen:** `SPEC-102` (`harness/vertraege/`): *Zeitbudget* (Einleitung, Nr. 1, 6 und 7), Absatz zum Stempel, *Grenze*, *Stand*.
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie.

**Verantwortlich:** pt9912 (Zweig slice-gegenproben-ohne-export)

**Autor:** pt9912. **Datum:** 2026-11-30.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** `make gegenproben` baut und fährt die Stufe `gegenproben`, ohne ein Image zu exportieren; Fälle, Erwartungen, Frist, *Begrenzung*, Soll und Stempel bleiben.

**Sendungen an diesen Slice** (Planner, 2026-11-30, `AGENTS.md` §3.13):

- aus [ADR-0033](../../adr/0033-gegenproben-ohne-image-export-soll-bleibt.md), Folgepflicht, und [offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 23: die Änderung am Ziel und der Nachzug in `SPEC-102`;
- aus `BEO-REPO/soll-der-gegenproben-nicht-gehalten` (Ausgang *geplant*): derselbe Gegenstand.

**Bestand beim Start** (Planner, 2026-12-01, `main` `98a89182`; Quelle der Zahlen: Reihe in `SPEC-102` *Zeitbudget*):

- `harness/mk/gegenproben.mk` baut die Stufe mit `-t odata-recorder:gegenproben`; `SPEC-102` führt im *Stand*, dass Änderung und Einzelregeln ausstehen.
- Die Stufe fährt 237 Fälle; hinzugekommen ist Fall 237 (`handbuch/h11-umgebung`) mit [slice-handbuch-mock](../done/slice-handbuch-mock.md). Er ändert nichts an Aufruf, Zeitbudget oder Einzelregel dieses Slice.
- Gültige Läufe mit Export seit der Entscheidung, alle grün, alle über 120 s, keiner gezählt (die Zählung steht bei null von drei): mit 236 Fällen 143,3 s (Stand `2fba47b9`, Export 53,8 s), 157,5 s (Stand `d220b6d5`, Export 56,7 s) und 146,8 s (Stand `ae848091`, Zeit des Exports nicht eingetragen); mit 237 Fällen 180,9 s (Stand `dd5fa2ad`, Zeit des Exports nicht eingetragen).
- Der Stempel `harness/gegenproben.stempel` gleicht der Ausgabe von `gegenproben-eingabe.sh` auf diesem Stand (`49215fb2`, Commit `0cb48875`): ein Aufruf ohne `GEGENPROBEN_STEMPEL` fährt nichts.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Soll, Frist je Fall, *Begrenzung*, Fälle und Erwartungen — [ADR-0033](../../adr/0033-gegenproben-ohne-image-export-soll-bleibt.md) lässt sie stehen; eine Änderung wäre eine neue ADR.
- Die Fälle beschleunigen oder die Stufe aufteilen — in [ADR-0033](../../adr/0033-gegenproben-ohne-image-export-soll-bleibt.md) als Option D verworfen.
- Die Tags der übrigen Gate-Stufen und ein Präfix je Arbeitsbaum — die Entscheidung nennt allein die Stufe `gegenproben`; die Tags gehören [slice-worktree-parallel](../open/slice-worktree-parallel.md).
- Die Eingaben der Prüfsumme (`tools/harness/gegenproben-eingabe.sh`) und der versionierte Stempel — ein anderer Vorgang; der Zweig committet keinen Stempel ([Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln) Nr. 2).
- Die Messungen ohne Export und die Zählung des Re-Evaluierungs-Triggers — sie gehören dem Integrationsschritt ([Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln) Nr. 5).
- Das alte lokale Image `odata-recorder:gegenproben` löschen — Bestand je Host, in [ADR-0033](../../adr/0033-gegenproben-ohne-image-export-soll-bleibt.md) als Folge genannt.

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

- [x] **Kein Export** (`LH-QA-06`): in `harness/mk/gegenproben.mk` ersetzt `--output type=cacheonly` das `-t odata-recorder:gegenproben`. Ein erzwungener Lauf, `make gegenproben GEGENPROBEN_STEMPEL=<Datei im Scratchpad, noch nicht vorhanden>`, ist grün, führt den Schritt mit den Fällen aus (nicht aus dem Cache), zeigt in der Ausgabe keinen Export-Schritt und schreibt die genannte Datei. Ohne die Variable meldet das Ziel „nichts läuft neu“, weil `harness/mk/` nicht zu den Eingaben gehört. (Der Aufruf ohne die Variable ist allein beim Implementer gesehen, §7.)
- [x] **Rot bleibt rot** (`LH-QA-06`): mit einem vorübergehend rot gemachten Fall (danach zurückgenommen, nicht committet) endet derselbe erzwungene Lauf mit Exit ungleich 0, und die Datei aus `GEGENPROBEN_STEMPEL` entsteht nicht.
- [x] **Vertrag:** `SPEC-102` trägt die Einzelregel (Bau ohne Ausgabe, kein Image), die Negative (nach dem Lauf liegt kein neues Image vor; die Rückkehr des Exports fängt kein Fall und kein Gate), die berichtigten Sätze zum *Zeitbudget* (die Gesamtzeit schließt keinen Export mehr ein; Nr. 1; Nr. 6 verlangt die Zeit des Exports nicht mehr; die bisherigen Messwerte bleiben als Messungen mit Export) und den *Stand* ohne „stehen aus“.

Ohne Zählung:

- [x] `make gates` grün.
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Doku-Update im Integrationsschritt (Planner, im selben Zug wie der Merge): `:gegenproben` verlässt die Tag-Liste der [Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln); [slice-worktree-parallel](../open/slice-worktree-parallel.md) Kopf, §1 und §3 nennen den Tag und die Stufe `gegenproben` als Träger eines Tags nicht mehr; Roadmap und Register nachgezogen. (Im Zweig vor dem Merge geschrieben, §7.)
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
| `harness/vertraege/SPEC-102-gegenproben.md` | update, **vor** der Änderung am Ziel in eigenem Commit | Einzelregel und Nachzug (DoD, Punkt 3; `AGENTS.md` §3.12); der Wortlaut folgt der *Entscheidung* von [ADR-0033](../../adr/0033-gegenproben-ohne-image-export-soll-bleibt.md) und entscheidet nichts darüber hinaus |
| `harness/mk/gegenproben.mk` | update | der Aufruf von `docker build` (DoD, Punkt 1) |
| `docs/plan/planning/README.md`, [slice-worktree-parallel](../open/slice-worktree-parallel.md), Roadmap, Register, [offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 23, [Beleg-Stand](../beleg-erstabnahme.md) | update, Integrationsschritt | Tag-Liste, Plan-Sätze und Zustandssätze zum Slice (DoD, ohne Zählung) |

Leser des geänderten Verhaltens (`grep` nach `odata-recorder:gegenproben` und `:gegenproben`, Planner 2026-11-30, am 2026-12-01 wiederholt): die Tag-Liste der Übergangsregeln und [ADR-0033](../../adr/0033-gegenproben-ohne-image-export-soll-bleibt.md); [slice-worktree-parallel](../open/slice-worktree-parallel.md) nennt den Tag in §1. Kein Skript, Ziel oder Programm unter `tools/` fand die Suche. Der Zeitbudget-Teil von `SPEC-102` nennt den Export als Teil der Gesamtzeit und des Eintrags. Die Sätze von `SPEC-102` zum „Image der Stufe `gegenproben`“ als Basis-Image der Fälle bleiben wahr und sind kein Gegenstand; die datierten Messwerte mit Export bleiben, wie sie sind.

**Vor dem Code braucht es keinen eigenen Lauf des Architect** (Setzung des Planners, 2026-12-01): die Entscheidung steht in [ADR-0033](../../adr/0033-gegenproben-ohne-image-export-soll-bleibt.md), samt der Probe zum Verhalten bei rotem Schritt, Aufruf und Einzelregel sind oben benannt, jede Zelle des Rasters in §6 hat ihren Ort. Der Implementer schreibt `SPEC-102` als ersten eigenen Commit und hält an, wenn er dafür etwas entscheiden müsste, das weder die ADR noch dieser Plan trägt (`AGENTS.md` §3.12); dann geht die Frage an den Architect. Der Reviewer hält den Wortlaut gegen die *Entscheidung* und die *Konsequenzen* der ADR.

**Tabelle *Zusage · Fänger*** (`AGENTS.md` §3.15; der Implementer trägt die gesehenen Mutationen ein, `AGENTS.md` §3.10):

| Nr. | Zusage | Fänger | Mutation |
|---|---|---|---|
| 1 | Der Lauf exportiert kein Image | Ausgabe des erzwungenen Laufs: kein Export-Schritt | `-t odata-recorder:gegenproben` statt `--output type=cacheonly`: der Export-Schritt erscheint |
| 2 | Der Schritt mit den Fällen läuft weiter ohne Cache | Ausgabe des erzwungenen Laufs, auch beim zweiten Lauf nacheinander: der Schritt steht nicht als `CACHED` | `--no-cache-filter gegenproben` entfernt |
| 3 | Grüner Lauf schreibt den Stempel | Datei aus `GEGENPROBEN_STEMPEL` gleicht der Ausgabe von `gegenproben-eingabe.sh` | Schreiben des Stempels entfernt |
| 4 | Roter Fall: Exit ungleich 0, kein Stempel | erzwungener Lauf mit rot gemachtem Fall (DoD, Punkt 2) | `;` statt `&&` vor dem Schreiben des Stempels |
| 5 | Akzeptiert: die Rückkehr des Exports fängt kein Fall und kein Gate (Grund: eine Zeile, deren Rückkehr nur Zeit kostet; Folge: längerer Lauf, sichtbar allein in der Messung; Maß: jede Form des Exports) | benanntes Negativ in `SPEC-102` | — |

**Gesehen** (Implementer, 2026-12-01, Handläufe im Worktree des Zweigs auf einem Host mit 20 Kernen und fremder Last; je ein Lauf; jede Mutation vorübergehend und zurückgenommen, keine committet; jeder Lauf mit `GEGENPROBEN_STEMPEL` auf eine noch nicht vorhandene Datei im Scratchpad):

| Zu Nr. | Lauf | Gesehen |
|---|---|---|
| 1, 3 | erzwungen, unverändert | Exit 0, 237 Fälle, 0 rot, keine Zeile `exporting`, `naming to` oder `writing image`; die Datei gleicht dem Stempel der unveränderten Eingaben; Kennung und Zeitpunkt des vorhandenen Image `odata-recorder:gegenproben` sind vor und nach dem Lauf gleich |
| 2 | derselbe ein zweites Mal | der Schritt `RUN gegenproben` lief (74,3 s), nicht `CACHED`; Exit 0, keine Export-Zeile |
| 1 | Mutation: `-t` statt `--output type=cacheonly` | die Ausgabe führt `exporting to image` (Schritt 56,3 s, davon `exporting layers` 48,4 s) und `naming to`; Exit 0. Das Tag war ein eigenes (`odata-recorder:gpexport-mutation`, danach entfernt) statt des geteilten `odata-recorder:gegenproben` |
| 2 | Mutation: `--no-cache-filter gegenproben` entfernt | der Schritt `RUN gegenproben` steht als `CACHED`, der Aufruf endet nach 3,7 s mit Exit 0 und schreibt die Datei |
| 4 | Fall `migration/gleich` vorübergehend rot (erwarteter Text in `tools/gegenproben/faelle.go` geändert) | 237 Fälle, 1 rot, `make` Exit 2, die Datei entsteht nicht, `harness/gegenproben.stempel` unverändert |
| 4 | derselbe rote Fall, Mutation `;` statt `&&` vor dem Schreiben des Stempels | 237 Fälle, 1 rot, `make` Exit 0, die Datei entsteht |
| 3 | `DOCKER_BUILD=true` als Ersatz für den Bau, einmal unverändert und einmal mit entferntem Schreiben des Stempels | unverändert entsteht die Datei, mit der Mutation nicht; beide Exit 0. Ergänzend `DOCKER_BUILD=false`: Exit 2, keine Datei |
| DoD 1 | ohne `GEGENPROBEN_STEMPEL` | „Eingaben unverändert seit dem letzten grünen Lauf … nichts läuft neu“, Exit 0 |

Wanduhr (`time`, `real`; Load Average über 1 Minute vor und nach dem Lauf; Messender der Implementer): erster erzwungener Lauf 98,0 s (7,99 und 48,29; `MemAvailable` Minimum 13873476 kB), zweiter 89,5 s (41,80 und 54,02; Minimum 12996288 kB). Beide haben mindestens eine Lesung über der Kernzahl, sind nach `SPEC-102` *Zeitbudget* Nr. 3 ungültig und gehen nicht in die Reihe ein; sie belegen weder Gewinn noch Verlust und keine Einhaltung des Soll.

**Fix-Runde** (Implementer, 2026-12-01; F-1 aus `2026-12-01-slice-gegenproben-ohne-export-review`): `SPEC-102` bindet die Grenze zwischen Messungen mit und ohne Export an die Messung am Stand `dd5fa2ad` statt an ein Datum, und *Zeitbudget* Nr. 6 verlangt je Eintrag ohne Export den Vermerk **ohne** Export des Images. Beide Stellen sind Wortlaut ohne Prüfer; eine Mutation dazu gibt es nicht. F-2 und F-3 gehören dem Planner.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`open` → `next` → `in-progress`): [slice-redaction-header-query](../done/slice-redaction-header-query.md) und [slice-redaction-body-links](../done/slice-redaction-body-links.md) liegen in `done/` und sind nach `main` gemergt (die Härtung hat Vorrang), [slice-handbuch-mock](../done/slice-handbuch-mock.md) liegt in `done/` und ist nach `main` gemergt, und kein anderer Slice der Gate-Kette liegt in `in-progress/` ([Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln) Nr. 7). Die Stellung zu den übrigen offenen Kettenslices legt der Start fest. Beim Start liest der Planner `SPEC-102` neu: `slice-handbuch-mock` fügt einen Fall hinzu und ändert den Absatz *Stand*.

**Rückführung ohne Code** (`in-progress` → `open`, Planner, 2026-12-01): Der Slice wurde neben `slice-handbuch-mock` gestartet, obwohl Nr. 7 der [Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln) zwei Slices der Gate-Kette zugleich ausschließt. Das Kriterium *allein Textüberschneidung* ersetzt die Regel nicht, eine Abweichung ist nicht gedeckt (Orchestrator). Start-Commit `4e73b92d`; Zweig und Worktree sind ohne eigenen Commit entfernt.

**Beim Start geprüft** (Planner, 2026-12-01, `main` `98a89182`):

- Erfüllt: [slice-redaction-header-query](../done/slice-redaction-header-query.md), [slice-redaction-body-links](../done/slice-redaction-body-links.md) und [slice-handbuch-mock](../done/slice-handbuch-mock.md) (Merge `dd5fa2ad`) liegen in `done/` und sind in `main`; in `in-progress/` liegt kein Slice.
- Stellung in der Kette (Drift-Log der Roadmap, 2026-12-01): dieser Slice hält die Gate-Kette vor [slice-handbuch-telemetrie](../done/slice-handbuch-telemetrie.md) und den weiteren offenen Kettenslices; deren Reihenfolge untereinander bleibt.
- `SPEC-102` neu gelesen: *Zeitbudget* (Einleitung, Nr. 6) nennt den Export weiter als Teil der Gesamtzeit und des Eintrags, *Stand* führt 237 Fälle und die ausstehende Änderung. Keine neue Randform.

**Größe:** klein (ein Aufruf in einem Fragment, ein Vertrag). Keine Marke nach `SPEC-128` und kein Block: die Fänger sind Handläufe und Ausgaben des Laufs, nicht Tests mit Code (`SPEC-128` Nr. 2, *Geltungsgrenze*).

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): Die Änderung verlangt mehr als den Aufruf im Fragment (etwa `Dockerfile`, Eingaben der Prüfsumme oder neue Fälle).
- `in-progress` → `open` (blockiert — Carveout?): Ohne Ausgabe endet ein roter Fall nicht mit Exit ungleich 0, oder der Schritt mit den Fällen läuft nicht; dann trägt die Entscheidung nicht, und die Frage geht an den Architect.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Die DoD ist vollständig, `make gates` ist grün, Review und Verifikation liegen vor, der Zweig ist gemergt und die Closure-Notiz trägt den Lerneintrag. Eine Messung ohne Export unter dem Soll ist keine Bedingung: die Ersparnis ist gerechnet, und der erste Lauf eines Integrationsschritts, der die Stufe danach fährt, ist die erste Messung ([ADR-0033](../../adr/0033-gegenproben-ohne-image-export-soll-bleibt.md)). Der Merge allein löst keinen aus, weil `harness/mk/` nicht zu den Eingaben gehört; der erzwungene Lauf im Zweig ist kein Eintrag der Reihe.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

**Risiken** (Ausgang bei der Closure):

- Der Lauf bleibt ohne Export über 120 s, vor allem wenn er die Stufe `pruefung` neu baut (`BEO-REPO/soll-der-gegenproben-nicht-gehalten`). Der jüngste Lauf mit Export (180,9 s) läge mit den Exportzeiten der Läufe davor rechnerisch bei 124 bis 127 s; das ist nicht gemessen und belegt nichts. **Ausgang:** weiter offen. Eine gültige Messung ohne Export liegt nicht vor; Register `BEO-REPO/soll-der-gegenproben-nicht-gehalten`.
- `harness/mk/gegenproben.mk` ist keine Eingabe der Prüfsumme: eine fehlerhafte Änderung am Aufruf lässt den Stempel gelten, und allein der erzwungene Lauf fährt sie (`BEO-REPO/stempel-gehoert-zu-keinem-committeten-stand`). **Ausgang:** entfallen für die Änderung dieses Slice: Implementer, Reviewer und Verifier haben den neuen Aufruf erzwungen grün gefahren und je an anderen Fällen rot, ohne dass dabei ein Stempel geschrieben oder geändert wurde. Dass `harness/mk/` nicht zu den Eingaben gehört, bleibt (§7, *Lerneintrag*).
- Der erzwungene Lauf reißt unter Last die Frist je Fall; er läuft unter der Sperre der schweren Läufe (`BEO-REPO/gegenprobe-haengt-an-der-laufzeit-des-produkts`). **Ausgang:** entfallen: die erzwungenen Läufe ohne vorsätzlich roten Fall sind beim Implementer, beim Reviewer und beim Verifier mit 237 Fällen und 0 rot belegt; die Berichte nennen keine Überschreitung der Frist.
- Ein Satz, der den Export oder das Image nennt, bleibt stehen (`BEO-REPO/berichtigung-erreicht-nicht-jede-stelle`). **Ausgang:** eingetreten: F-1 des Reviews (Grenze der Messungen als Datum, berichtigt in `c898db78`) und F-2 (der Kopf von [slice-worktree-parallel](../open/slice-worktree-parallel.md) stand in keiner Zuweisung). Folge-Slice [slice-worktree-parallel](../open/slice-worktree-parallel.md): Kopf, §1 und §3 sind in dieser Closure berichtigt; kein Carveout.

**Randformen** (`AGENTS.md` §3.12, §3.16; alle Zellen sind entschieden, der Implementer hält an einer fehlenden an):

| Operation | fehlender Wert | leerer Wert | unbekannter oder fremder Wert | Abbruch | Wiederholung |
|---|---|---|---|---|---|
| Lauf von `make gegenproben` ohne Export | fehlender Stempel erzwingt den Lauf (`SPEC-102`, Absatz zum Stempel) | leere Stempel-Datei weicht von der Prüfsumme ab: der Lauf fährt (ebenda) | Bau ohne BuildKit: gilt nicht, das `Dockerfile` verlangt es schon (`RUN --network=none`); roter Fall: Stempel unverändert (ebenda) | kein Ergebnis, kein Stempel (*Zeitbudget* Nr. 5) | passender Stempel: nichts läuft neu (ebenda) |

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

**Closure** (Planner, 2026-12-01, Zweig `slice-gegenproben-ohne-export`, Stand `63ba9740`; `main` steht bei `c0e76ec0`, dem Ausgang des Zweigs). Geliefert (`LH-QA-06`, [ADR-0033](../../adr/0033-gegenproben-ohne-image-export-soll-bleibt.md)):

- `make gegenproben` baut und fährt die Stufe `gegenproben` mit `--output type=cacheonly`: kein Export, kein Tag. Fälle, Erwartungen, Frist, *Begrenzung*, Soll und Stempel sind unverändert.
- `SPEC-102`: Absatz *Bau ohne Ausgabe*, zwei Negative unter *Grenze*, *Zeitbudget* und *Stand*; Messungen mit und ohne Export sind am Stand `dd5fa2ad` und am Vermerk im Eintrag getrennt.

**Prüfrunden und ihre Reichweite** (je einmal):

- Review `2026-12-01-slice-gegenproben-ohne-export-review` (Stand `325d655d`): 0 HIGH, 0 MEDIUM, 2 LOW, 1 INFO. F-1 berichtigt (`c898db78`) und von der Verifikation als geschlossen bestätigt; F-2 und F-3 sind in dieser Closure umgesetzt.
- Verifikation `2026-12-01-slice-gegenproben-ohne-export-verifikation` (Stand `c898db78`): Liefer-Punkte 1 bis 3 erfüllt, kein blockierender Befund; V-1 (gleich F-2 und F-3) in dieser Closure umgesetzt, V-2 steht unter *Nicht belegt*.
- **Von der Verifikation nicht selbst gesehen und weiter ungeprüft:** (a) der Aufruf ohne `GEGENPROBEN_STEMPEL` („nichts läuft neu“, DoD Punkt 1): gesehen allein beim Implementer (§3, Zeile *DoD 1*), die Verifikation belegt ihn nur mittelbar; (b) die Zelle *leere Stempel-Datei* des Rasters in §6: kein Lauf einer Rolle ist dafür belegt, sie ist **ungeprüft**. Ein Befehl der Verifikation dazu wurde von der Berechtigungsprüfung der Sitzung abgelehnt. Die Closure holt beides nicht nach. Die Zelle beschreibt das Verhalten vor diesem Slice; die Zeile des Rezepts, die den Stempel vergleicht, ist unverändert.
- Der Planner hat die Berichte gelesen und weder `make gegenproben` noch eine Mutation noch eine Probe zum Stempel gefahren.

**Nicht belegt:** Ob der Lauf ohne Export das Soll von 120 s hält und wie viel er spart. Die erzwungenen Läufe im Zweig sind nach `SPEC-102` *Zeitbudget* Nr. 3 ungültig und kein Eintrag der Reihe. Der Merge ändert keine Eingabe der Prüfsumme, `make gegenproben` meldet danach „nichts läuft neu“; die erste Messung ohne Export entsteht mit dem nächsten Lauf eines Integrationsschritts nach einer geänderten Eingabe. Die Zählung des Re-Evaluierungs-Triggers von [ADR-0033](../../adr/0033-gegenproben-ohne-image-export-soll-bleibt.md) steht bei **null von drei**; die Ersparnis ist gerechnet, nicht gemessen.

**Gates:** `make gates` grün (Verifikation an `c898db78`). Aus dem Cache (`CACHED`) kamen die Stufen `deps`, `build`, `pruefung`, `test`, `race`, `handbuch`, `lint`, `katalog-bin`, `katalog`, `zeichen` und `groessenmarke`; der Slice ändert weder Code noch Tests, ein frischer Testlauf ist damit nicht belegt. Für die Closure sind `make docs-check` und `make zeichen-check` gefahren, `make gates` auf den Commits der Closure nicht. Ein CI-Lauf liegt nicht vor.

**Was anders ging als geplant:**

- Der erste Start lag neben `slice-handbuch-mock` in der Gate-Kette und wurde ohne Code zurückgeführt (§4, *Rückführung ohne Code*).
- Das *Doku-Update* der DoD und die Nachzüge in Roadmap und Register schreibt die Closure im Slice-Zweig vor dem Merge (Anweisung an den Planner), nicht im Hauptbaum (Nr. 4 der [Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln)); `main` ist seit dem Ausgang des Zweigs unverändert.
- §5 nennt den Merge als Bedingung. Der Move nach `done/` liegt vor ihm (Nr. 5 der Übergangsregeln: Merge nach Verifikation und Closure) und gelangt erst mit ihm nach `main`.

**Lerneintrag** (`modul-05-planning-harness.md` §Closure- und Lerneintrag-Regeln; keine Regel ist verkörpert, darum kein Anker):

- Benannte Spec-Lücke (`LH-QA-06`): `SPEC-102` *Grenze* nennt, dass die Rückkehr des Exports kein Fall und kein Gate fängt; die Wirkung der Entscheidung ist allein in der Messung sichtbar.
- Gezählt, nicht verkörpert: Eine Änderung am Rezept eines Ziels, das nicht zu den Eingaben seiner eigenen Prüfsumme gehört, fährt allein ein erzwungener Lauf, und der Merge liefert keine Messung. Hier trug das der Plan (DoD, §5).
- Gezählt, nicht verkörpert: Eine Grenze zwischen Ständen vor und nach einer Änderung bindet an einen Stand und an ein Merkmal im Eintrag, nicht an ein Datum, an dem beide Zustände vorkommen (`BEO-REPO/grenze-zwischen-vorher-und-nachher-als-datum`).

**Register:** je eine Datei `evidence/slice-gegenproben-ohne-export.md` in `BEO-REPO/berichtigung-erreicht-nicht-jede-stelle` (F-2) und in den zwei neuen Beobachtungen `BEO-REPO/grenze-zwischen-vorher-und-nachher-als-datum` (F-1, 1×) und `BEO-REPO/kettenslice-neben-belegter-gate-kette-gestartet` (§4, 1×). `BEO-REPO/soll-der-gegenproben-nicht-gehalten`: kein neuer Beleg, `state.md` nennt den Stand nach der Lieferung. Kein Eintrag erreicht mit diesem Slice neu die Schwelle von drei.

**Finding-Klassen des Reviews:** Zeitliche Grenze als Datum, das beide Zustände trägt · Nachzug ohne den Kopf des Folge-Slice · Zugewiesener Nachzug offen.

**Folge-Slices:** keiner neu angelegt; keine Sendung. [slice-worktree-parallel](../open/slice-worktree-parallel.md) ist berichtigt.

**Risiken aus §6:** je eine Zeile *weiter offen* und *eingetreten*, zwei *entfallen*.

**Drei Paarungen:** Anker (kein Feld `liegt in`, nichts zu prüfen) · Folge-Slice (jeder genannte besteht als Datei im Planungs-Baum) · Register (jede in dieser Notiz genannte Kennung besteht als Verzeichnis mit nicht leerem `evidence/`). Der Slice ist ohne Welle; die nächste Welle-Closure prüft erneut.

**Offen für den Integrationsschritt:** Merge nach `main`; `make gates` im Hauptbaum unter der Sperre; ein Lauf von `make gegenproben` meldet voraussichtlich „nichts läuft neu“ und ist keine Messung; CI-Lauf nach einem Push auf Anweisung des Users.

**Nach dem Merge startbar:** [slice-handbuch-telemetrie](../done/slice-handbuch-telemetrie.md) ist der nächste Slice der Gate-Kette (Drift-Log der Roadmap, 2026-12-01). Seine Vorgänger liegen in `done/`, und kein Kettenslice ist in Arbeit; vor dem Code erweitert der Architect `SPEC-200` samt Tabelle und Raster, und der Planner setzt die Marke. Er ändert `tools/`; sein Integrationsschritt ist damit der erste absehbare Anlass einer Messung ohne Export.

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

**Vorgelagert — offene Beobachtungen sichten** (Zähler = Dateien unter `evidence/`, Stand beim Start am 2026-12-01, `main` `98a89182`):

- `BEO-REPO/soll-der-gegenproben-nicht-gehalten` (3×, geplant mit diesem Slice).
- `BEO-REPO/gegenprobe-haengt-an-der-laufzeit-des-produkts` (7×, geplant in `slice-coverage-gate`) und `BEO-REPO/gegenproben-erzeugen-die-last-selbst` (3×, geplant, geliefert): beide betreffen die Wanduhr des Laufs; dieser Slice ändert weder Fälle noch *Begrenzung*.
- `BEO-REPO/adr-satz-und-delegierte-einzelregel-lesen-sich-verschieden` (1×, offen): die Einzelregel in `SPEC-102` sagt nicht mehr und nicht weniger als die ADR.
- `BEO-REPO/stempel-gehoert-zu-keinem-committeten-stand` (4×, verkörpert in Nr. 2 der Übergangsregeln): der Zweig committet keinen Stempel; der erzwungene Lauf schreibt in das Scratchpad.
- `BEO-REPO/gate-lauf-stufen-aus-dem-schicht-cache` (23×): ob der Schritt mit den Fällen lief, sagt die Ausgabe, nicht das Grün (Zeile 2 der Tabelle in §3).
- `BEO-REPO/image-tag-race-von-allen-worktrees-geteilt` (2×) und `BEO-REPO/betriebsregel-fuer-repo-dateien-verletzt` (25×): Sperre der schweren Läufe, Repo-Dateien nur mit `Edit` und `Write`.
- `BEO-REPO/berichtigung-erreicht-nicht-jede-stelle` (68×, verkörpert in `AGENTS.md` §3.9): jede Stelle, die den Export trägt, im selben Commit (§6).
- `BEO-REPO/laufzeitmessung-widerspricht-sich-unter-last` (3×, verkörpert in `AGENTS.md` §3.10): ein Lauf ohne Export belegt weder Gewinn noch Verlust.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
