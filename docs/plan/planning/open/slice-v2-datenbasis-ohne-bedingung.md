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

**Bezug:** `LH-FA-16`, `LH-FA-17`, `LH-FA-11`, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-264` Nr. 1 (Datenbasis allein aus Referenzbedingungen) · `SPEC-127` (Import) · `SPEC-171` Nr. 4 (Navigationen der Metadaten V2) · `SPEC-172` (Leser der Antworten V2, eingebettete Entities) · `SPEC-175` Nr. 4 · Persistenzschema (`tools/schema/schema.yaml`), falls die Ablage es verlangt · `ARC-011`.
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

**Ziel:** Für eine Navigation eines V2-Dienstes, die das `$metadata` ohne Referenzbedingung beschreibt, kennt der Workspace die Verknüpfungen als Paare von Schlüsseln, gelesen beim Import aus den eingebetteten Entities aufgezeichneter Antworten mit `$expand` und über einen Port les- und schreibbar, auch viele-zu-viele; am Binary ändert sich keine Antwort (`$expand` für V2 bleibt `ODR-E6006`).

**Übernimmt** (`AGENTS.md` §3.13): von [`slice-v2-expand-bausteine`](slice-v2-expand-bausteine.md) §6 W6 die zweite Datenbasis (Antwort des Users vom 2026-12-01) und aus dessen §1 das Lesen eingebetteter Entities beim Import, soweit es die Paare liefert; von [`slice-v2-links`](slice-v2-links.md) §6 S6 die eigene Ablage der Verknüpfungen, schreibbar auch für viele-zu-viele.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Ausführen von `$expand` mit dieser Datenbasis, Schreiber und URL-Leser — [`slice-v2-expand-bausteine`](slice-v2-expand-bausteine.md) und [`slice-v2-expand`](slice-v2-expand.md) (deren §1 nimmt sie an).
- Setzen und Lösen einer Verknüpfung durch einen Client (Navigation im Body, `$links`) — [`slice-v2-links`](slice-v2-links.md); dieser Slice liefert nur den Port, den jener ruft.
- Version `4.0` — dort bleibt die Datenbasis allein die Referenzbedingung (`SPEC-264` Nr. 1); die Antwort des Users gilt V2.
- Eine eingebettete Entity als eigene Entity der Baseline, wo keine eigene Aufnahme ihrer Menge sie belegt, und `__deferred` — Out-of-Scope der Welle; ob eine eingebettete Entity zusätzlich als Entity zählt, entscheidet der Vertrag (§6), nicht dieser Slice still.
- Verknüpfungen, die keine Aufzeichnung zeigt — der Recorder rät keine; eine Navigation ohne Bedingung und ohne Paar ist leer.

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

- [ ] Modell: das Element der Verknüpfung ohne Bedingung (Paare von Schlüsseln je Navigation, beide Richtungen, 1:1, 1:n, n:m) nach dem Vertrag, vom Architect vor dem Code gegen die Bedingungen (a) bis (d) von [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) geprüft; `model.Beziehungen` liefert für eine beschriebene Navigation weiter die Bedingung, für eine nicht beschriebene die Paare (`LH-RB-01`).
- [ ] Import: eingebettete Entities einer aufgezeichneten Antwort mit `$expand` eines V2-Dienstes ergeben die Paare nach dem Vertrag (Widerspruch zweier Antworten, unvollständige Aufnahme, `LH-FA-11`); Version `4.0` unverändert.
- [ ] Ablage: die Paare gehören zum Zustand des Workspace (lesen, schreiben über den Port, Reset, Snapshot und Restore stellen sie her, `LH-FA-16` Boundary); der Port bindet an jeder Aufrufstelle (`BEO-REPO/dienst-erfuellt-den-port-ohne-bindung`).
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
| `src/hexagon/model` | update / neu | Element der Paare, `model.Beziehungen` für eine Navigation ohne Bedingung |
| `src/adapters/driven/odata/jsoncodecv2` (Leser der Antworten) | update | eingebettete Entities einer Antwort mit `$expand` lesen (`SPEC-172`) |
| `src/hexagon/services/baselineimport` | update | Paare beim Import bilden (`SPEC-127`, `SPEC-175` Nr. 4) |
| Port der Ablage, `src/hexagon/services/workspace`, `src/hexagon/services/snapshot`, `src/adapters/driven/sqlite` | update | Paare im Zustand des Workspace; Form der Ablage legt der Architect fest |
| `tools/schema/schema.yaml` und eingebettete Migration | update, nur falls die Ablage eine Tabelle braucht | `make schema-check`, `make migration-check` |
| Tests der Pakete, Fakes des Ports, `outboundtest` | neu / update | Happy, Boundary, Negative nach `LH-FA-16`, `LH-FA-11` |

**Leser des geänderten Verhaltens** (gesucht am Stand der Anlage nach `ReferentialConstraint` und `__deferred`, `main` `2dec3b07`; `model.Beziehungen` liefert erst [`slice-expand-bausteine`](slice-expand-bausteine.md); der Planner sucht beim Start neu): unter `src/hexagon/ports/outbound/outboundtest` die Dateien `metadata_codec_v2_funde.go`, `metadata_codec_v2_lesen.go`, `odata_codec_v2_lesen.go` (heute verworfene Navigationen im Body); `src/bootstrap/mock_lesen_ende_zu_ende_test.go`; die Tests von Reset, Snapshot und Restore unter `src/hexagon/services/workspace` und `src/hexagon/services/snapshot`; bei einer neuen Tabelle die Prüfungen von `make schema-check` und `make migration-check`.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): der Trigger der [Welle](../welle-odata-v2-iam.md) ist eingetreten, [`slice-expand-bausteine`](slice-expand-bausteine.md) liegt in `done/` (liefert `model.Beziehung`, `model.Beziehungen`), der Architect hat das Element gegen die Bedingungen von [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) geprüft, und der Vertrag samt Raster liegt auf `main`; verlangt die Ablage eine eigene ADR (etwa eine zweite Schemaversion), ist sie `Accepted`.

**Marke und Schnitt:** Die Größenmarke setzt der Planner beim Start (`SPEC-128` Nr. 1); erwartet groß, Schnittfrage wahrscheinlich. Vorab benannte Naht: das Modell und die Ablage (Liefer-Punkte 1 und 3) gegen das Lesen beim Import (Liefer-Punkt 2); der Import ruft den Port und teilt mit der Ablage keinen Code.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): die Marke ist überschritten, bevor der Import geschrieben ist.
- `in-progress` → `open` (blockiert): die Ablage braucht eine Migration des Schemas, deren Kette es noch nicht gibt, ohne `Accepted` ADR; oder eine Randform ohne Ort.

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

- **Neues Element des Modells** unter [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md): Prüfung gegen die Bedingungen (a) bis (d) vor dem Code — **Ausgang:** offen; Architect.
- **Form der Ablage:** im Zustand des Workspace neben den Entities, mit Reset, Snapshot und Restore; braucht sie eine Tabelle, ist das die erste Änderung des Schemas nach der Erstversion, und die Migrationskette fehlt (`harness/README.md` §Sensors, *Nicht behauptet*) — **Ausgang:** offen; Architect (Vertrag, ob ADR).
- **Vollständigkeit:** eine Antwort mit `$expand` zeigt die Paare der Entities dieser Antwort; ob eine Navigation ohne Paar leer heißt oder nicht beobachtet (`LH-FA-11`, Coverage), und was bei zwei Antworten gilt, die sich widersprechen — **Ausgang:** offen; Architect.
- **Pflichten des Ports an die Nehmer** (`AGENTS.md` §3.13): die Nummern des Vertrags, die dem Aufrufer eine Pflicht auferlegen, führt der Architect vor dem Code in §1 von [`slice-v2-expand-bausteine`](slice-v2-expand-bausteine.md) und [`slice-v2-links`](slice-v2-links.md) — **Ausgang:** offen; Architect.
- Die Aufzeichnung eines Dienstes von SuccessFactors enthält eine Antwort mit `$expand` nur, wenn der Anwender so aufnimmt; das Aufnahmerezept steht bei W9 in [`slice-v2-expand`](slice-v2-expand.md) §6 — **Ausgang:** offen.
- Laufzeit der Tests unter dem Detektor im Paket `src/hexagon/model`, das in der CI über der Zeitgrenze lag ([CO-040](../../carveouts/done/CO-040-race-gate-rot-in-der-ci.md), aufgelöst am 2026-12-02 mit 168,521 s für `model`, ein Lauf ohne Zusage über die Maschine; `BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze`, 7×) — **Ausgang:** offen; Planner beim Start.
- Randformen (`AGENTS.md` §3.12, §3.16): das Raster schreibt der Architect vor dem ersten Code-Commit; Operationen: Paare beim Import bilden, lesen, setzen, lösen, Reset, Restore; Argumentarten: Navigation unbekannt, mit Bedingung (keine Paare), Ziel ohne Entity, Schlüssel zusammengesetzt, Paar doppelt, Widerspruch zweier Antworten, eingebettet leer und `null`, `__deferred`, Abbruch und Wiederholung — **Ausgang:** offen; Architect.

- **Einplanung** ([Roadmap](../in-progress/roadmap.md)): Der Architect kann den Vertrag für Verknüpfungen aus aufgezeichneten Antworten parallel zum Bedarfspfad vorbereiten. Die Implementierung braucht die gemeinsamen Expand-Bausteine und den Vertrag auf `main` (§4).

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
