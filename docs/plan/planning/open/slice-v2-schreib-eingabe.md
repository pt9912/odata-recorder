# Slice slice-v2-schreib-eingabe: Leser der Client-Bodies der Version 2.0

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-odata-v2-schreiben](../welle-odata-v2-schreiben.md), Position 2.

**Bezug:** `LH-FA-17`, `LH-FA-07`, `LH-QA-05`, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-180` (Vertrag von `ODataEingabe`) · `SPEC-181` (Leser der Version `4.0`, Bezugspunkt, unverändert) · `SPEC-170` Nr. 2, 4 · `SPEC-172` (Formen der Werte in V2) · `SPEC-175` Nr. 3 (Satz je Version) · `LH-FA-17.a` · `ARC-011`.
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

**Ziel:** Für die Version `2.0` gibt es einen Leser der JSON-Bodies, die ein Client bei Insert, `MERGE` und `PUT` sendet; am Binary bleibt jede Schreiboperation eines V2-Service `ODR-E6006`.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Verdrahten, `NurLesend` und Ausführen — [`slice-v2-mutationen`](slice-v2-mutationen.md) (dessen §1 nimmt sie an).
- Array von Sätzen und der Schlüssel aus `__metadata.uri` eines Upsert — [`slice-v2-upsert`](slice-v2-upsert.md) (dessen §1 nimmt sie an).
- Navigationen im Body (`{"__metadata":{"uri":…}}`) — [`slice-v2-links`](slice-v2-links.md) (dessen §1 nimmt sie an); bis dahin lehnt der Leser sie als nicht unterstützt ab.
- Deep Insert und Atom/XML — Out-of-Scope der Welle.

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

- [ ] Der Leser erfüllt den Port `ODataEingabe` für Version `2.0` mit den Wertformen nach `SPEC-170` Nr. 4 samt `Edm.DateTimeOffset` und dem Vertrag des Architect; Pflicht-Properties, unbekannte und doppelte Namen und ein Widerspruch der Typen ergeben die Fehlerklassen nach dem Vertrag (`LH-FA-07` Negative, `LH-QA-05`).
- [ ] Test über die Klassen fremder Bytes des Rasters, mit Orakel ohne Code des Lesers; alles Nicht-Unterstützte (Navigation, Deep Insert, anderer Medientyp) wird abgewiesen und nie still übergangen (`LH-RB-01`).
- [ ] Am Binary unverändert: ein Test belegt, dass `POST`, `MERGE`, `PUT` und `DELETE` eines V2-Service weiter `ODR-E6006` ergeben.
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
| `src/adapters/driven/odata/jsoncodecv2` | update | Leser der Client-Bodies neben dem Leser der Antworten |
| Tests im selben Paket | neu | Happy, Boundary, Negative und Klassen fremder Bytes (`LH-FA-07`, `LH-QA-05`) |
| `spec/spezifikation.md` | update (Architect) | Vertrag des Lesers der Version `2.0` |

**Leser des geänderten Verhaltens:** keine; der Leser ist nicht verdrahtet.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): [welle-odata-v2](../done/welle-odata-v2.md) und [`slice-v2-datetimeoffset`](slice-v2-datetimeoffset.md) liegen in `done/`, S1 (§6) ist beantwortet und der Vertrag liegt auf `main`.

**Marke:** setzt der Planner beim Start (`SPEC-128` Nr. 1).

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): die Antwort zu S1 verlangt Atom/XML.
- `in-progress` → `open` (blockiert): eine Randform ohne Ort, oder das Modell trägt eine Form eines Client-Bodys nicht.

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

- **S1, Nutzung:** welche Schreiboperationen die Connectoren nutzen, `MERGE` getunnelt oder als Verb, JSON oder Atom/XML, welche Entitäten, wie sie Verknüpfungen setzen, ob sie `$links` lesen. **Vorschlag** des Planners: ein Lauf eines Connectors gegen eine Testinstanz mit Testdaten wird aufgezeichnet und die Liste daran gebildet; ohne ihn JSON, Insert, `MERGE`, Upsert und Verknüpfung im Body, `PUT` und `DELETE` mit — **Ausgang:** offen; der User.
- Client-Bodies weichen von den aufgezeichneten Antworten ab (keine Hülle `d`, `__metadata.uri` relativ, Zahlen als Zahl oder Zeichenkette, `/Date(…)/` oder ISO); die Formen stehen allein im Handbuch des Herstellers — **Ausgang:** offen; Architect, Bestätigung an einer Aufzeichnung.
- Randformen (`AGENTS.md` §3.12, §3.16): das Raster schreibt der Architect vor dem ersten Code-Commit; Operationen: Insert, `MERGE`, `PUT` lesen; Argumentarten: Property fehlend, `null`, leer, unbekannt, doppelt, falscher Typ, Grenze der Größe und Tiefe, `__metadata` mit `type` oder fremder `uri`, Medientyp mit Parametern (`application/json;odata=verbose`), Abbruch — **Ausgang:** offen; Architect.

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

**Vorgelagert — offene Beobachtungen sichten:** Register am Tag der Anlage gesichtet (2026-12-01); der Planner zieht Treffer und Zähler beim Start nach. `BEO-REPO/antwort-des-owners-auf-weniger-faelle-als-der-vertrag-traegt` (3×) für S1. Kein offener Eintrag verlangt vor diesem Slice einen eigenen Slice.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
