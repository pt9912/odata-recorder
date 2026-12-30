# Slice slice-v2-hybrid: Hybrid-Betrieb für OData V2

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** `welle-odata-v2-hybrid-funktionen` ([Roadmap](../in-progress/roadmap.md#nächste-wellen)).

**Bezug:** `LH-FA-12`, `LH-FA-17` a, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-110` Nr. 17 · `SPEC-175` Nr. 5 · `SPEC-284` · `SPEC-116` · `SPEC-172` Nr. 6 e.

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

**Ziel:** Ein V2-Dienst im Modus `hybrid` antwortet zuerst lokal und greift nur nach der ausdrücklichen Fallback-Regel auf den Upstream zu (`LH-FA-12`, `LH-FA-17` a). Bei freigegebenem Schreib-Fallback bleibt `x-http-method` erhalten. Für lesende Funktionsimporte ist die deklarierte Methode `GET` in `$metadata` maßgebend. Lokale Fehler haben die V2-Form. Der Upstream liefert seine Antwort in seiner Form.

**Übernimmt** die bestätigte Entscheidung [H1](../observations/BEO-REPO/h1-v2-hybrid-randformen-ohne-entscheidung/state.md). Die freigegebenen Schreiboperationen setzen den V2-Schreibpfad aus [`slice-v2-mutationen`](../in-progress/slice-v2-mutationen.md) voraus.

**Ausdrücklich NICHT in diesem Slice**

- `$batch` bleibt wegen des bestätigten Umfangs von H1 außerhalb.
- Funktionsimporte im Mock ausführen übernimmt [`slice-v2-funktionsimport-ausfuehrung`](slice-v2-funktionsimport-ausfuehrung.md).

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst — die
Gate-Läufe und die fünf Closure-Pflichten darunter zählen nicht mit.

- [ ] V2-Hybrid startet und benutzt die freigegebenen Fallback-Wege je Methode. Nicht freigegebene schreibende Anfragen erreichen den Upstream nicht.
- [ ] Am Binary geprüft: lokaler Treffer ohne Upstream, erlaubter GET-Fallback, getunnelter Schreib-Fallback mit und ohne Freigabe und unveränderte Upstream-Antwort.
- [ ] Handbuch erklärt die Freigabe und die V2-Fehlerform.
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
| `src/bootstrap` | update | Satz und Konfigurationsprüfung für V2-Hybrid |
| `src/hexagon/services/hybrid` und Ports | update | Fallback-Klasse, Freigabe und Durchgabe des Methoden-Headers nach Vertrag |
| Prozess- und Integrationstests | update | Upstream-Aufrufzahl, Methode, Header und Antwort nach `LH-FA-17` a |
| `docs/user/benutzerhandbuch.md` | update | V2-Hybrid und explizite Fallback-Freigabe |

**Geplante Fänger.** Die Tabelle Zusage · Fänger wird anhand des Vertrags vor der Implementierung vervollständigt.

| Zusage | Fänger |
|---|---|
| Kein versteckter Schreib-Fallback | Referenzdienst zählt alle Aufrufe bei `POST`, `PUT`, `DELETE` und POST mit den drei Tunnelwerten, je mit und ohne Freigabe |
| Methoden-Header und Antwortform | Referenzdienst spiegelt die empfangene Methode und den Tunnel-Header. Der Test prüft lokale und Upstream-Antworten getrennt |
| GET-Funktionsimport | Metadatenfälle mit `GET`, fremder Methode und fehlender Deklaration |

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): [`slice-v2-mutationen`](../in-progress/slice-v2-mutationen.md) und [`slice-v2-upsert`](slice-v2-upsert.md) liegen in `done/`. Der Architect bindet H1 in der Spezifikation und das Randformenraster liegt auf `main`. Der Planner setzt die Größenmarke nach `SPEC-128` Nr. 1 vor dem Code.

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

- Einstufung eines Funktionsimports ohne lesbare Metadaten, widersprüchliche Methodendeklaration oder abweichende Schreibweise des Tunnel-Headers — **Ausgang:** offen; Architect entscheidet in `SPEC-284`, bevor Code beginnt.
- Auswertung der Fallback-Freigabe bei getunnelter Methode und beim Replay-Treffer sowie Fehlerreihenfolge — **Ausgang:** offen; Architect bindet die Randformen an `SPEC-284` und `SPEC-116`.
- Ergebnis der Nutzerentscheidung zu H1 steht im [Register](../observations/BEO-REPO/h1-v2-hybrid-randformen-ohne-entscheidung/state.md).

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

**Vorgelagert — offene Beobachtungen sichten:** H1 ist die geprüfte fachliche Beobachtung. Fallback-Vertragsstellen und Berichte bisheriger Hybrid-Slices prüft der Planner beim Start auf anwendbare Fänger.

Alle berührten Sub-Areas sind Greenfield.
