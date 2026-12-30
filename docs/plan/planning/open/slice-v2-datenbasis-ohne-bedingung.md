# Slice slice-v2-datenbasis-ohne-bedingung: Verknüpfungen ohne Referenzbedingung aus der Aufzeichnung

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-odata-v2-iam](../welle-odata-v2-iam.md), Punkt (b) der Entscheidung zur Toleranz (§5 dort); Vorgänger von `slice-v2-expand-bausteine` in dieser Welle und von [`slice-v2-links`](slice-v2-links.md) in [welle-odata-v2-schreiben](../welle-odata-v2-schreiben.md).

**Bezug:** `LH-FA-16`, `LH-FA-17` g, `LH-FA-18`, `LH-FA-11`, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-264` Nr. 1, 3 a und 5 · `SPEC-044` · `SPEC-108` · `SPEC-129` Nr. 6, 10, 16 und 20 · `SPEC-260`. **Vorgänger-Vertrag:** `SPEC-127` Nr. 19 h und i (Baseline-Nachweis) · `SPEC-264` Nr. 1/2/4 (Annahme des reinen A-Resolvers).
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

**Ziel:** Der Workspace übernimmt den gerichteten Linknachweis ohne deklarierte Referenzbedingung aus seiner Baseline. Vollständig belegte, teilweise beobachtete und unbekannte Verknüpfungen bleiben beim Anlegen, Lesen, Reset, Snapshot und Restore unterscheidbar. Für die spätere Link-Mutation braucht der Workspace einen transaktionalen Port.

**Übernimmt** von [`slice-v2-linknachweis-baseline`](../done/slice-v2-linknachweis-baseline.md) das optionale Baseline-Manifestglied und dessen Gültigkeitsgrenze (`SPEC-127` Nr. 19 h und i). Aus [`slice-v2-expand-bausteine`](slice-v2-expand-bausteine.md) §6 W6 übernimmt er die zweite Datenbasis. Aus [`slice-v2-links`](slice-v2-links.md) §6 S6 übernimmt er die schreibbare Ablage der Verknüpfungen, einschließlich vieler Ziele und Quellen.

**Nimmt an** (A-Lieferung von [`slice-expand-bausteine`](../done/slice-expand-bausteine.md)): `model.Beziehungen` mit drei Argumenten, geerbten Angaben und unabhängiger Kopie der Paare, Vorrang der Programmfehler und unveränderter V2-Deklarationsmarker nach `SPEC-171` Nr. 6 und `SPEC-264` Nr. 2/4. Die zweite Datenbasis ergänzt später die ausdrücklich gebundene Satzfähigkeit und den Linkbefund des Modells (`SPEC-264` Nr. 5). Die vorbereitete Port- und Modellpräzisierung dieser zweiten Datenbasis muss vor Code auf main liegen. [`slice-expand-schreiber`](../in-progress/slice-expand-schreiber.md) (B) ist keine Voraussetzung; der Workspace materialisiert Linkzustand unabhängig vom Ausgabe-Wert.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Aufnahme, Metadatenkennzeichnung, Codec und Import des Linknachweises — [`slice-v2-linknachweis-baseline`](../done/slice-v2-linknachweis-baseline.md). Der Workspace konsumiert dessen unveränderliche Baseline.
- Ausführen von `$expand`, Schreiber und URL-Leser — [`slice-v2-expand-bausteine`](slice-v2-expand-bausteine.md) und [`slice-v2-expand`](slice-v2-expand.md).
- Setzen und Lösen per Navigation im Body und `$links` — [`slice-v2-links`](slice-v2-links.md). Der Workspace liefert die transaktionale Ablage für seinen Port.
- Version `4.0` verwendet weiter die Referenzbedingung (`SPEC-264` Nr. 1).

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

- [ ] `model.Beziehungen` bewahrt die gelieferten Paar-/Rang-/Bindingfälle der V4-Referenzbedingungen aus A; es wählt bei deklarierter Bedingung auch den Referenzzweig gemäß `SPEC-264` Nr. 5. Die zweite Datenbasis verwendet den Linkzustand des Workspace und trennt unbekannt, teilweise und vollständig.
- [ ] Zustand, Reset, Snapshot und Restore geben die Linkbestände und ihren Kenntnisstand nach dem vorab festgelegten Vertrag wieder (`LH-FA-16` Boundary, `LH-FA-09`, `LH-FA-10`). Der Fall Baseline ohne das optionale Glied ist belegt.
- [ ] Der Port kann Verknüpfungen atomar lesen, setzen und lösen. Seine Aufruferpflichten sind in den beiden Nehmern verankert.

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
| `src/hexagon/model` | update | Linkzustand des Workspace und Wahl der Datenbasis für `model.Beziehungen` |
| `src/hexagon/ports/outbound`, `src/adapters/driven/sqlite` | Entwurf ausstehend | transaktionale Speicherung, Kenntnisstand, Gültigkeit nach Änderungen |
| `src/hexagon/services/workspace` und `src/hexagon/services/snapshot` | update | Baseline materialisieren, Snapshot, Reset und Restore fortschreiben |
| Tests der Pakete, Fakes des Ports und `outboundtest` | neu / update | Besitz, Altbestand, atomare Lebenslauf-Schritte und Aufruferpflichten |

**Vor Code:** Der Architect trägt Speicherform, Altbestand, Fehlerrang, Testfälle und Wirkungs-Fänger je Transaktionsfenster nach. Die Ports aus `SPEC-107` und `SPEC-108` stammen aus dem Bestand. `ImportRepository.Publish` liefert die Baseline, `WorkspaceStores` führt heute Workspace, Entity, Cursor und Snapshot.

**Annahme-Fänger:** Die spätere Erweiterung des Resolvers um die gerichtete Satzfähigkeit bewahrt alle A-Resolver-Fälle und den Fehler-Rang, auch bei deaktivierter Fähigkeit. Der schon gelieferte Deklarationsmarker hat Vorrang auch bei unbrauchbarer Bedingung; fehlende Deklaration allein aktiviert die neue Datenbasis nur bei der ausdrücklich gesetzten Fähigkeit. Die tatsächlichen Portformen und Fänger der zweiten Datenbasis sind vor Code auf main zu übernehmen.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): die [Welle](../welle-odata-v2-iam.md) ist gestartet, [`slice-v2-linknachweis-baseline`](../done/slice-v2-linknachweis-baseline.md) und [`slice-expand-bausteine`](../done/slice-expand-bausteine.md) liegen in `done/`. A bezeichnet die Metadaten-/Resolver-Lieferung; [`slice-expand-schreiber`](../in-progress/slice-expand-schreiber.md) ist keine Voraussetzung. Der Architect hat den Workspace-, Port-, Gültigkeits- und Snapshot-Vertrag samt Raster auf `main` verkörpert. Ist eine Änderung des Datenbankschemas nötig, liegt ihr Verfahren vor. Der Planner setzt die Marke nach `SPEC-128` Nr. 1.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` bei einer Schnittfrage nach `SPEC-128`. Naht für den Planner ist transaktionale Ablage gegen deren Verbraucher in Workspace und Snapshot.
- `in-progress` → `open` bei einer Randform ohne Vertragsort.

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

- **Unveränderliche Baseline** — **Ausgang:** entschieden (`SPEC-127` Nr. 19 h und i). [`slice-v2-linknachweis-baseline`](../done/slice-v2-linknachweis-baseline.md) liefert kanonische Identitäten, Kenntnisstand und Provenienz.
- **Veränderlicher Linkzustand und Port** — **Ausgang:** offen; Architect. Zu entscheiden sind atomare Materialisierung aus der Baseline, Gültigkeit bei Änderung oder Löschen eines Endpunkts, Regeln für Setzen und Lösen, Speicherdarstellung und Fehler bei inkonsistenter Identität. Vor dem Code brauchen `slice-v2-expand-bausteine` und `slice-v2-links` je Aufruf ihre angenommenen Pflichten (`AGENTS.md` §3.13).
- **Snapshot und Altbestand** — **Ausgang:** offen; Architect. `SPEC-129` Nr. 20 und `SPEC-260` führen heute nur Entity-State. Für alte Baselines und Workspace-Snapshots ist der fehlende Linkbestand im Vertrag zu behandeln. Die Prüfung umfasst Metadatenwechsel, Reset und Restore sowie Abbruch vor und nach Bestätigung. Erfordert die Speicherdarstellung eine zweite SQLite-Schemaversion, ist die Migrationskette vor dem Start zu klären.
- **Modellwahl** — **Ausgang:** offen; Architect. Die effektive Beziehung im Workspace braucht den Nachweis der Bedingungen (a) bis (d) von [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) und je Gang einen Fänger. Der Baseline-Teil bringt die vorhandenen Set- und Schlüsselidentitäten mit.

- A-Geber und getrennte Schreiber-Lieferung — **Ausgang:** entschieden (`SPEC-264` Nr. 4/5); der Resolver wird unabhängig vom Ausgabe-Wert ergänzt. Geber-Closure von A und Übernahme des vorbereiteten Datenbasisvertrags bleiben Startbedingungen.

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

**Vorgelagert — offene Beobachtungen sichten:** Register am Tag der Anlage gesichtet (2026-12-01); der Planner zieht Treffer und Zähler beim Start nach. `BEO-REPO/dienst-erfuellt-den-port-ohne-bindung` (2×) für den neuen Port; `BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze` (7×, geplant in [slice-race-laufzeit-modell](../done/slice-race-laufzeit-modell.md)) für Tests unter `src/hexagon/model`; `BEO-REPO/antwort-des-owners-auf-weniger-faelle-als-der-vertrag-traegt` (3×, Ausgang beim Lese-Schritt der nächsten Welle-Closure) für die Antwort des Users, die viele-zu-viele einschließt. Kein offener Eintrag verlangt vor diesem Slice einen eigenen Slice, keiner erreicht durch ihn 3×.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
