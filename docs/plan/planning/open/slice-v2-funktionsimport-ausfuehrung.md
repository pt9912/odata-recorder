# Slice slice-v2-funktionsimport-ausfuehrung: V2-Funktionsimporte ausführen und Antworten aus Aufzeichnungen verwenden

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** `welle-odata-v2-hybrid-funktionen` ([Roadmap](../in-progress/roadmap.md#nächste-wellen)).

**Bezug:** `LH-FA-17` b, `LH-FA-12`, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-170` Nr. 6 · `SPEC-171` Nr. 9 · `SPEC-174` Nr. 7 · `SPEC-175` Nr. 4 · `SPEC-116` · `SPEC-127` Nr. 8 und 9.

**Verantwortlich:** —

**Autor:** Codex (Planner). **Datum:** 2026-12-16.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** V2-Funktionsimporte lassen sich aufzeichnen und im Replay abspielen. Der Mock führt den Upsert aus und liefert für ausdrücklich freigegebene GET-Funktionsimporte die passende aufgezeichnete Antwort ohne Änderung des Workspace (`LH-FA-17` b).

**Übernimmt** die bestätigte Entscheidung [H2](../observations/BEO-REPO/h2-v2-funktionsimport-ausfuehrung-ohne-entscheidung/state.md) und die Upsert-Ausführung aus [`slice-v2-upsert`](slice-v2-upsert.md) als bereits gelieferte Schreibfunktion beim Start.

**Ausdrücklich NICHT in diesem Slice**

- Ausführung weiterer schreibender Funktionen gehört erst mit einzeln spezifizierter Wirkung zum Umfang. Unbekannte Geschäftslogik gehört außerhalb des Mock.
- Hybrid-Fallback übernimmt [`slice-v2-hybrid`](slice-v2-hybrid.md).

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst — die
Gate-Läufe und die fünf Closure-Pflichten darunter zählen nicht mit.

- [ ] Record und Replay belegen GET und einen schreibenden Funktionsimport einschließlich Parametern an einem Referenzdienst.
- [ ] Der Mock belegt einen freigegebenen, passenden GET-Funktionsimport mit unverändertem Workspace und einen ausgeführten Upsert mit sichtbarer Änderung.
- [ ] Fehlende Aufzeichnung, fremde Parameter und fehlende Freigabe ergeben eine explizite Antwort gemäß Vertrag. Das Handbuch nennt die Bedingungen.
- [ ] `make gates` grün.
- [ ] Unabhängiger Review und Verifikation liegen vor.
- [ ] Closure-Notiz mit Steering-Loop-Eintrag, Risiken und Beobachtungs-Register sind nachgezogen.

## 3. Plan (vor Code)

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8,
nicht die Antwort: Pfad-Berührung ist nicht hinreichend, und eine
Aussagen-Berührung steht hier gar nicht.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/hexagon/services/mock` | update | Auswahl einer aufgezeichneten Antwort für freigegebene GET-Funktion |
| Import und Replay-Ports | update | Zuordnung freigegebener Aufzeichnungen, Gültigkeit und Abgleich nach Vertrag |
| Referenzdienst und Tests | update | Record, Replay und Mock, sichtbare Schreibwirkung und Zustandsvergleich |
| `docs/user/benutzerhandbuch.md` | update | Freigabe und Ausführungsgrenze |

**Geplante Fänger.** Die Tabelle Zusage · Fänger wird anhand des Vertrags vor der Implementierung vervollständigt.

| Zusage | Fänger |
|---|---|
| Passender aufgezeichneter GET | Zähler der Zustandsschreibungen bleibt null. Zwei Parameterwerte mit unterschiedlichen Antworten belegen die Zuordnung |
| Freigabe und Aufzeichnung fehlen | Je ein negativer Fall an der Route, mit gelesenem Workspace vor und nach der Anfrage |
| Separater Upsert-Pfad | Integrationsfall mit erfolgreicher Änderung, die der nächste GET sieht |

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): [`slice-v2-upsert`](slice-v2-upsert.md) und der V2-Schreibpfad liegen in `done/`. Der Architect bindet H2 in der Spezifikation und das Randformenraster liegt auf `main`. Der Planner setzt die Größenmarke nach `SPEC-128` Nr. 1 vor dem Code.

- `in-progress` → `next` bei Rückführung zum Schnitt nach §4 und `SPEC-128`.
- `in-progress` → `open` bei einer Randform ohne Vertragsort.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

DoD vollständig. `make gates` grün. Unabhängiger Review und Verifikation haben keine offenen HIGH- oder MEDIUM-Befunde. §7 enthält die Closure-Notiz.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- Form und Rang der Freigabe, Scope der Aufzeichnung und Abgleich von Parametern und Redaktion — **Ausgang:** offen; Architect bestimmt die Vertragsstelle und Fehlerform vor dem Start.
- Zwei passende Aufzeichnungen, fehlender oder fehlerhafter Body, fremde Version und Abbruch beim Lesen — **Ausgang:** offen; Architect trägt den jeweiligen Fall in das Raster ein.
- Ergebnis der Nutzerentscheidung zu H2 steht im [Register](../observations/BEO-REPO/h2-v2-funktionsimport-ausfuehrung-ohne-entscheidung/state.md).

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

Die Closure-Notiz folgt nach der Verifikation.

## 8. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung — dort die **zwei vorgelagerten
Schritte** (sie stehen in jedem Slice-Plan, unabhängig von Modus und
Slice-Typ) und die **vier Pflichtkriterien** (Konventionen-Dichte ·
Phase-Reife · Evidenz-/Diskrepanz-Risiko · Reconciliation-Aufwand), vier und
nicht mehr.

**Vorgelagert — Sub-Area-Wahl prüfen:** Der Default `*` aus `harness/conventions.md` trägt die betroffenen Pfade.

**Vorgelagert — offene Beobachtungen sichten:** H2 ist die geprüfte fachliche Beobachtung. Der Planner prüft die Belege zum vorhandenen [Funktionsimport-Slice](../done/slice-v2-funktionsimport.md) beim Start.

Alle berührten Sub-Areas sind Greenfield.
