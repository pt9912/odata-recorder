# Slice slice-v2-filter-funktionen-modell: Zeichenketten-Funktionen im Filter-AST, Typprüfung und Interpreter

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-odata-v2-iam](../welle-odata-v2-iam.md), Punkt 2 des Auftrags, Teil 1.

**Bezug:** `LH-FA-17`, `LH-QA-02`, `LH-RB-01`, [ADR-0001](../../adr/0001-implementierungssprache-go.md), [ADR-0011](../../adr/0011-versionierter-adapter-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-165` (Knoten) · `SPEC-166` · `SPEC-167` (Typprüfung) · `SPEC-191` (Auswertung) · `SPEC-170` Nr. 3 (Menge der Funktionen) · `ARC-001`.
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

**Ziel:** Das Modell führt die entschiedenen Funktionen als Knoten des Filter-AST, prüft ihre Argumente gegen den Typ und wertet sie im Interpreter aus; keine Antwort des Binary ändert sich, weil noch kein Leser den Knoten liefert.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Leser von `$filter` der Version `2.0`, Verdrahtung, Handbuch — [`slice-v2-filter-funktionen`](slice-v2-filter-funktionen.md) (dessen §1 nimmt sie an).
- Funktionen für Version `4.0` — `LH-FA-08` schließt die Funktionsbibliothek für die erste Version aus; der Leser `4.0` bleibt, wie er ist.
- Funktionen außerhalb der entschiedenen Menge und Funktionen in `$orderby` — Out-of-Scope der Welle.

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

- [ ] Knoten und Typprüfung (`LH-FA-17`, `LH-RB-01`): je Funktion der Menge Argumentzahl, Argumenttyp und Stelle im Ausdruck nach dem Vertrag, Verstöße als Fehlerwert.
- [ ] Auswertung im Interpreter mit `null`, Schreibweise und Zeichen jenseits von ASCII nach dem Vertrag, wiederholbar (`LH-QA-02`).
- [ ] Die bestehenden Tests des Interpreters und der Leser laufen unverändert grün.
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
| `src/hexagon/model` (`filter_ast.go`, `filter_typ.go`, `abfrage_filter.go`) | update | Knoten, Typprüfung, Auswertung |
| Tests des Pakets | neu / update | Happy, Boundary, Negative nach `LH-FA-17` |

**Leser:** jede Fallunterscheidung über `model.FilterAusdruck` (am Stand der Anlage in `filter_typ.go` und `abfrage_filter.go`; der Planner sucht beim Start neu).

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): W1 und W2 (§6) sind beantwortet und der Vertrag liegt auf `main`. Der Slice darf vor dem Trigger der Welle starten ([Welle](../welle-odata-v2-iam.md) §2): er ändert allein `src/hexagon/model`.

**Marke:** setzt der Planner beim Start (`SPEC-128` Nr. 1).

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): die Formel stellt beim Start die Schnittfrage; dann schneidet der Planner vor dem Code je Funktion oder zwischen Typprüfung und Auswertung.
- `in-progress` → `open` (blockiert): die Antwort zu W1 verlangt eine neue ADR, die nicht vorliegt.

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

- **W1, Annahme der ADR zum versionierten Adapter** (vor dem ersten Code-Commit der Welle): [ADR-0011](../../adr/0011-versionierter-adapter-fuer-odata-v2.md) nimmt an, dass sich der V2-Umfang auf die vorhandenen Begriffe des Modells abbilden lässt, und sagt: kippt das, weil ein V2-Konstrukt ein neues Modellelement braucht, kippt die Entscheidung gegen die verworfene Option D. Die Welle braucht neue Elemente: Funktionsknoten (hier), die Unterscheidung der zwei Zeittypen ([`slice-v2-datetimeoffset`](slice-v2-datetimeoffset.md)), den Folge-Link ([`slice-v2-paging-bausteine`](slice-v2-paging-bausteine.md)). Trägt die Annahme (versionsneutrale Elemente im gemeinsamen Modell) oder braucht es eine neue ADR? — **Ausgang:** offen; Architect. Die Antwort steht in der Spezifikation oder in der ADR, nicht in diesem Plan.
- **W2, Menge der Funktionen:** der Auftrag nennt „substringof, startswith u. a.“. **Vorschlag** des Planners: `substringof`, `startswith`, `endswith`, `tolower`, `toupper`; jede andere Funktion bleibt `ODR-E6006` — **Ausgang:** offen; der User.
- **W2, Änderung des Vorschlags** (`2026-12-01-sap-handbuch-odata-v2-abgleich`; gelesen, nicht gemessen): der Hersteller nennt als Zeichenketten-Funktionen `endswith`, `startswith`, `substringof`, `tolower`, `toupper` und `trim`; der Vorschlag nimmt `trim` zusätzlich auf. Die Verschachtelung `substringof(…,tolower(…)) eq true` ist dort üblich und gehört ins Raster. Offene Zusatzfragen, nicht Teil des Vorschlags: der Operator `in` (der Hersteller nutzt ihn auch für den Benutzerstatus) und Pfade wie `manager/userId` im Ausdruck; beide sind heute außerhalb des Umfangs — **Ausgang:** offen; der User, in derselben Frage wie W2.
- Verhalten je Funktion (Groß- und Kleinschreibung, `null` als Argument, Reihenfolge der Argumente von `substringof`, Wahrheitswert mit und ohne `eq true`, `tolower` jenseits von ASCII) — **Ausgang:** offen; Architect, im Raster.
- Randformen (`AGENTS.md` §3.12, §3.16): das Raster *Operation × Argumentart* schreibt der Architect vor dem ersten Code-Commit; Operationen: Knoten prüfen, auswerten, je Funktion; Argumentarten: fehlend, zu viele, falscher Typ, `null`, nicht beobachtete oder redigierte Property, Verschachtelung, Wiederholung — **Ausgang:** offen; Architect.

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

**Vorgelagert — offene Beobachtungen sichten:** Register am Tag der Anlage gesichtet (2026-12-01); der Planner zieht Treffer und Zähler beim Start nach. `BEO-REPO/antwort-des-owners-auf-weniger-faelle-als-der-vertrag-traegt` (3×) für die Frage W2: sie nennt jede Funktion und jede Stelle (`$filter`, nicht `$orderby`, nicht Version `4.0`). Der Slice ist nicht nebenläufig. Kein offener Eintrag verlangt vor diesem Slice einen eigenen Slice.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
