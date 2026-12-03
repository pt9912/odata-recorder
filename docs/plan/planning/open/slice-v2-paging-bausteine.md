# Slice slice-v2-paging-bausteine: `$skiptoken` lesen und `__next` schreiben, noch nicht verdrahtet

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-odata-v2-iam](../welle-odata-v2-iam.md), Punkt 3 des Auftrags, Teil 1.

**Bezug:** `LH-FA-17`, `LH-QA-02`, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-168` (Folge-Link der Collection) · `SPEC-169` (Version `4.0` unverändert) · `SPEC-172` Nr. 6 · `SPEC-173` Nr. 4 · `SPEC-160` Nr. 8 (Einhängestelle) · `ARC-004`, `ARC-011`.
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie.

**Verantwortlich:** —

**Autor:** pt9912. **Datum:** 2026-12-01.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Der URL-Leser der Version `2.0` liest `$skiptoken` hinter einer Einhängestelle, und der Schreiber gibt einen Folge-Link als `__next` aus; ohne Verdrahtung bleibt jede Antwort des Binary wie heute (`$skiptoken` ist `ODR-E6006`).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Seitengröße, Konfiguration, Mock-Dienst, Handbuch — [`slice-v2-paging`](slice-v2-paging.md) (dessen §1 nimmt sie an).
- Serverseitiges Blättern für Version `4.0` — Out-of-Scope der Welle.
- Das Folgen von `__next` beim Import — geliefert (`SPEC-175` Nr. 4).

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

- [ ] URL-Leser: mit der Einhängestelle liest er `$skiptoken` nach dem Vertrag und weist ungültige Werte ab, ohne sie wie heute (`LH-RB-01`).
- [ ] Schreiber: `__next` in der Collection nach dem Vertrag; der Leser der Antworten liest ihn als Folge-Link zurück; Version `4.0` unverändert.
- [ ] `make gates` grün.
- [ ] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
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
| `src/hexagon/model` | update | Token im Query-AST, Folge-Link der Collection-Antwort |
| `src/adapters/driven/odata/urlparserv2` | update | Einhängestelle und `$skiptoken` |
| `src/adapters/driven/odata/jsoncodecv2` | update | `__next` schreiben |
| `src/adapters/driven/odata/jsoncodec` | update | nur, falls der Vertrag dort eine Abweisung des Feldes verlangt |
| Tests der Pakete | neu / update | Happy, Boundary, Negative nach `LH-FA-17` |

**Leser des geänderten Verhaltens** (gesucht am Stand der Anlage nach `skiptoken`; der Planner sucht beim Start neu): `urlparserv2/query.go`, `urlparserv2/query_test.go`, `urlparserv2/orakel_test.go` (`$skiptoken=x` als `option`), `urlparserv2/helfer_test.go` (Liste der Optionen außerhalb); die Aufrufer von `SchreibeCollection` und die Fakes des Schreibers.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): [welle-odata-v2](../done/welle-odata-v2.md) und [`slice-metadata-xml-typen`](../done/slice-metadata-xml-typen.md) (Trigger der [Welle](../welle-odata-v2-iam.md)) liegen in `done/`, W1 ist beantwortet ([`slice-v2-filter-funktionen-modell`](../done/slice-v2-filter-funktionen-modell.md) §6) und der Vertrag samt Form des Tokens liegt auf `main`.

**Marke:** setzt der Planner beim Start (`SPEC-128` Nr. 1).

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): die Formel stellt beim Start die Schnittfrage; die Naht ist dann Leser gegen Schreiber.
- `in-progress` → `open` (blockiert): eine Randform ohne Ort.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

DoD vollständig, Review und Verifikation ohne offenes HIGH oder MEDIUM, `make gates` grün, und die Closure-Notiz mit Lerneintrag liegt in §7.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- Form und Inhalt des Tokens (Vorschlag des Planners: ohne Zustand im Dienst, aus der Position in der geordneten Ergebnisfolge) und sein Verhalten nach Reset und Restore — **Ausgang:** offen; Architect.
- Ein Leser, der `$skiptoken` annimmt, ohne dass der Mock blättert, lieferte still die erste Seite; die Einhängestelle verhindert das und braucht einen Fänger am Binary-Stand dieses Slice — **Ausgang:** offen.
- Randformen (`AGENTS.md` §3.12, §3.16): das Raster schreibt der Architect vor dem ersten Code-Commit; Operationen: Token lesen, Link schreiben; Argumentarten: fehlend, leer, ungültig, fremd (anderes Set), doppelt, hinter dem Ende, Schreibweise der Kodierung — **Ausgang:** offen; Architect.

- **Bedarf von open-iam (Architect, 2026-12-03):** der Slice rückt auf Schritt 2 der Reihenfolge nach Bedarf (nach `slice-v2-filter-in`, vor [`slice-v2-paging`](slice-v2-paging.md) und [`slice-v2-paging-modi`](slice-v2-paging-modi.md)); `$skiptoken` ist undurchsichtig und trägt Modus und Position (W7, entschieden) — **Ausgang:** entschieden (Architect); der Vertrag zum Token entsteht vor dem Start.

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

*Wird bei der Closure gefüllt.*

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

**Vorgelagert — offene Beobachtungen sichten:** Register am Tag der Anlage gesichtet (2026-12-01); der Planner zieht Treffer und Zähler beim Start nach. `BEO-REPO/dienst-erfuellt-den-port-ohne-bindung` (2×) für die erweiterte Schreib-Schnittstelle; `BEO-REPO/fehlertext-nennt-ort-und-wert-ohne-faenger` (2×). Kein offener Eintrag verlangt vor diesem Slice einen eigenen Slice.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
