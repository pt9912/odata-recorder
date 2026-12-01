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

- aus [ADR-0033](../../adr/0033-gegenproben-ohne-image-export-soll-bleibt.md), Folgepflicht, und [offene Entscheidungen](../offene-entscheidungen.md) Nr. 23: die Änderung am Ziel und der Nachzug in `SPEC-102`;
- aus `BEO-REPO/soll-der-gegenproben-nicht-gehalten` (Ausgang *geplant*): derselbe Gegenstand.

**Bestand beim Start** (Planner, 2026-12-01, `main` `9f8f3e29`; Quelle der Zahlen: Reihe in `SPEC-102` *Zeitbudget*):

- `harness/mk/gegenproben.mk` baut die Stufe mit `-t odata-recorder:gegenproben`; `SPEC-102` führt im *Stand*, dass Änderung und Einzelregeln ausstehen.
- Gültige Läufe mit Export seit der Entscheidung, alle grün mit 236 Fällen, alle über 120 s, keiner gezählt (die Zählung steht bei null von drei): 143,3 s (Stand `2fba47b9`, Export 53,8 s), 157,5 s (Stand `d220b6d5`, Export 56,7 s), 146,8 s (Stand `ae848091`, Zeit des Exports nicht eingetragen). Rechnerisch ohne Export blieben aus den zwei ersten 89,5 und 100,8 s; das ist nicht gemessen und belegt nichts.
- Der Stempel `harness/gegenproben.stempel` gleicht der Ausgabe von `gegenproben-eingabe.sh` auf diesem Stand (`3c7d4e24`): ein Aufruf ohne `GEGENPROBEN_STEMPEL` fährt nichts.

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

- [ ] **Kein Export** (`LH-QA-06`): in `harness/mk/gegenproben.mk` ersetzt `--output type=cacheonly` das `-t odata-recorder:gegenproben`. Ein erzwungener Lauf, `make gegenproben GEGENPROBEN_STEMPEL=<Datei im Scratchpad, noch nicht vorhanden>`, ist grün, führt den Schritt mit den Fällen aus (nicht aus dem Cache), zeigt in der Ausgabe keinen Export-Schritt und schreibt die genannte Datei. Ohne die Variable meldet das Ziel „nichts läuft neu“, weil `harness/mk/` nicht zu den Eingaben gehört.
- [ ] **Rot bleibt rot** (`LH-QA-06`): mit einem vorübergehend rot gemachten Fall (danach zurückgenommen, nicht committet) endet derselbe erzwungene Lauf mit Exit ungleich 0, und die Datei aus `GEGENPROBEN_STEMPEL` entsteht nicht.
- [ ] **Vertrag:** `SPEC-102` trägt die Einzelregel (Bau ohne Ausgabe, kein Image), die Negative (nach dem Lauf liegt kein neues Image vor; die Rückkehr des Exports fängt kein Fall und kein Gate), die berichtigten Sätze zum *Zeitbudget* (die Gesamtzeit schließt keinen Export mehr ein; Nr. 1; Nr. 6 verlangt die Zeit des Exports nicht mehr; die bisherigen Messwerte bleiben als Messungen mit Export) und den *Stand* ohne „stehen aus“.

Ohne Zählung:

- [ ] `make gates` grün.
- [ ] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [ ] Doku-Update im Integrationsschritt (Planner, im selben Zug wie der Merge): `:gegenproben` verlässt die Tag-Liste der [Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln); [slice-worktree-parallel](../open/slice-worktree-parallel.md) §1 und §3 nennen den Tag und die Stufe `gegenproben` als Träger eines Tags nicht mehr; Roadmap und Register nachgezogen.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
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
| `harness/vertraege/SPEC-102-gegenproben.md` | update, **vor** der Änderung am Ziel in eigenem Commit | Einzelregel und Nachzug (DoD, Punkt 3; `AGENTS.md` §3.12); der Wortlaut folgt der *Entscheidung* von [ADR-0033](../../adr/0033-gegenproben-ohne-image-export-soll-bleibt.md) und entscheidet nichts darüber hinaus |
| `harness/mk/gegenproben.mk` | update | der Aufruf von `docker build` (DoD, Punkt 1) |
| `docs/plan/planning/README.md`, [slice-worktree-parallel](../open/slice-worktree-parallel.md), Roadmap, Register | update, Integrationsschritt | Tag-Liste und Plan-Sätze (DoD, ohne Zählung) |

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

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): [slice-redaction-header-query](../done/slice-redaction-header-query.md) und [slice-redaction-body-links](../done/slice-redaction-body-links.md) liegen in `done/` und sind nach `main` gemergt (die Härtung hat Vorrang), und kein anderer Slice der Gate-Kette liegt in `in-progress/` ([Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln) Nr. 7). Die Stellung zu den übrigen offenen Kettenslices legt der Start fest.

**Beim Start geprüft** (Planner, 2026-12-01, `main` `9f8f3e29`):

- Erfüllt: [slice-redaction-header-query](../done/slice-redaction-header-query.md) und [slice-redaction-body-links](../done/slice-redaction-body-links.md) liegen in `done/` und sind in `main`.
- Nicht erfüllt: [slice-handbuch-mock](../in-progress/slice-handbuch-mock.md) ist ein Slice der Gate-Kette und liegt in `in-progress/`.

**Abweichung, einmalig** (Planner, 2026-12-01, Auftrag des Orchestrators mit dem Kriterium *allein Textüberschneidung*; Eintrag im Drift-Log der Roadmap): Dieser Slice startet neben `slice-handbuch-mock`, entgegen dem zweiten Halbsatz oben und Nr. 7 der [Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln). Die Regel bleibt, wie sie ist. Grundlage: Der Zweig dort ändert nach Diff und Arbeitsbaum vom Start `tools/gegenproben/`, `tools/pruefung/`, `SPEC-200`, die Spezifikation und Pläne, dazu laut seinem Plan Handbuch, Beispiele und Stempel; dieser Slice ändert `harness/mk/gegenproben.mk`, `SPEC-102` und seinen Plan. Keine Datei außer allenfalls `SPEC-102` (dort ein neuer Fall, hier *Zeitbudget* und Einzelregel) ist gemeinsam. Die Läufe beider Zweige liegen unter der Sperre (Nr. 1), und dieser Zweig vergibt kein Image-Tag mehr. Bedingungen: Braucht einer der beiden Slices eine Datei der Kette, die der andere ändert, außer dem Text in `SPEC-102`, wartet dieser Slice. Wer als Zweiter merged, löst `SPEC-102` auf und fährt `make docs-check`; dieser Zweig nimmt `main` vor dem Handoff auf.

Die Merge-Reihenfolge bestimmt, welcher Lauf die erste Messung ohne Export ist: Merged dieser Slice zuerst, ist es der nächste Lauf eines Integrationsschritts, der die Stufe fährt; merged `slice-handbuch-mock` zuerst, exportiert dessen Lauf noch und zählt nicht.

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

- Der Lauf bleibt ohne Export über 120 s, vor allem wenn er die Stufe `pruefung` neu baut (`BEO-REPO/soll-der-gegenproben-nicht-gehalten`).
- `harness/mk/gegenproben.mk` ist keine Eingabe der Prüfsumme: eine fehlerhafte Änderung am Aufruf lässt den Stempel gelten, und allein der erzwungene Lauf fährt sie (`BEO-REPO/stempel-gehoert-zu-keinem-committeten-stand`).
- Der erzwungene Lauf reißt unter Last die Frist je Fall; er läuft unter der Sperre der schweren Läufe (`BEO-REPO/gegenprobe-haengt-an-der-laufzeit-des-produkts`).
- Ein Satz, der den Export oder das Image nennt, bleibt stehen (`BEO-REPO/berichtigung-erreicht-nicht-jede-stelle`).
- Der Parallellauf neben `slice-handbuch-mock` (§4, Abweichung) trifft mehr als Text: Konflikt in `SPEC-102`, ein Lauf unter Last, eine Datei der Kette in beiden Zweigen.
- Der Plan von `slice-handbuch-mock` sagt in §4, er laufe nie zugleich mit einem anderen Kettenslice; mit diesem Start gilt der Satz nicht mehr. Er wird auf `main` nicht geändert, weil der Zweig dieselbe Datei schreibt — **Ausgang:** offen; Adresse: Planner (Integrationsschritt beim Merge von `slice-handbuch-mock`).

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

**Vorgelagert — offene Beobachtungen sichten** (Zähler = Dateien unter `evidence/`, Stand beim Start am 2026-12-01):

- `BEO-REPO/soll-der-gegenproben-nicht-gehalten` (3×, geplant mit diesem Slice).
- `BEO-REPO/gegenprobe-haengt-an-der-laufzeit-des-produkts` (7×, geplant in `slice-coverage-gate`) und `BEO-REPO/gegenproben-erzeugen-die-last-selbst` (3×, geplant, geliefert): beide betreffen die Wanduhr des Laufs; dieser Slice ändert weder Fälle noch *Begrenzung*.
- `BEO-REPO/adr-satz-und-delegierte-einzelregel-lesen-sich-verschieden` (1×, offen): die Einzelregel in `SPEC-102` sagt nicht mehr und nicht weniger als die ADR.
- `BEO-REPO/stempel-gehoert-zu-keinem-committeten-stand` (4×, verkörpert in Nr. 2 der Übergangsregeln): der Zweig committet keinen Stempel; der erzwungene Lauf schreibt in das Scratchpad.
- `BEO-REPO/gate-lauf-stufen-aus-dem-schicht-cache` (23×): ob der Schritt mit den Fällen lief, sagt die Ausgabe, nicht das Grün (Zeile 2 der Tabelle in §3).
- `BEO-REPO/image-tag-race-von-allen-worktrees-geteilt` (2×) und `BEO-REPO/betriebsregel-fuer-repo-dateien-verletzt` (25×): Sperre der schweren Läufe, Repo-Dateien nur mit `Edit` und `Write`.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
