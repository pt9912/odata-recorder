# Slice slice-v2-links: Verknüpfungen setzen über die Navigation im Body und über `$links`

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-odata-v2-schreiben](../welle-odata-v2-schreiben.md), Position 5.

**Bezug:** `LH-FA-16`, `LH-FA-17`, `LH-FA-07`, `LH-QA-05`, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-170` Nr. 2, 3 · `SPEC-173`, `SPEC-174` · `SPEC-193` Nr. 5 (Navigation und Bindung beim Schreiben) · `SPEC-264`, `SPEC-266` (Referenzbedingungen als Datenbasis) · `LH-FA-17.a`. · `SPEC-108` Nr. 9 a bis d · `SPEC-264` Nr. 5.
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

**Ziel:** Ein Connector setzt und löst im Modus `mock` eine Verknüpfung eines V2-Service (etwa den Vorgesetzten) über eine Navigation im Body oder über `$links`, und der nächste Lesezugriff, auch mit `$expand`, zeigt sie.

**Übernimmt** (Geber [`slice-v2-schreib-eingabe`](../done/slice-v2-schreib-eingabe.md), `AGENTS.md` §3.13): Navigationen im Body (`{"__metadata":{"uri":…}}`) bei Insert, `MERGE`, `PUT` und Upsert.


**Nimmt an** (Port aus [`slice-v2-datenbasis-ohne-bedingung`](../done/slice-v2-datenbasis-ohne-bedingung.md), Materialisierung aus [`slice-v2-linklebenslauf`](../in-progress/slice-v2-linklebenslauf.md), Resolver aus [`slice-v2-linkresolver`](slice-v2-linkresolver.md), `AGENTS.md` §3.13): Dieser Slice prüft vor dem Schreiben Bindung, Kardinalität und lebende Endpunkte. Er führt `Setze` je genannter Collection mit allen Zielen einschließlich der leeren Menge und `Loese` je einzeln gelöstem Paar zusammen mit Entity und Revision in einer Transaktion aus. Ausgelassene Navigationen und die Gegenrichtung bleiben eigenständig. Jeder Portfehler bricht die Transaktion ab (`SPEC-108` Nr. 9 a bis d, `SPEC-264` Nr. 5).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Deep Insert und Ändern der verknüpften Entity im selben Body — Out-of-Scope der Welle.
- Die Ablage der Paare ohne Referenzbedingung selbst — [`slice-v2-datenbasis-ohne-bedingung`](../done/slice-v2-datenbasis-ohne-bedingung.md), den dieser Slice in `done/` voraussetzt.
- Sonderregeln des Herstellers zu `$links` (je Art der Entity verschiedenes Verhalten bei 1:1, Regeln zwischen Zeitscheiben) — herstellerspezifische Navigations-Erweiterungen (`LH-FA-16` Out-of-Scope).
- Lesen über `$links`, solange S1 es nicht nennt.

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

- [ ] Navigation im Body und `$links` mit `POST`, `PUT` und `DELETE` nach dem Vertrag, mit und ohne Referenzbedingung (ohne über die Paare des Gebers); eine unbekannte Navigation und ein fehlendes Ziel ergeben einen Fehler ohne Änderung (`LH-RB-01`, `LH-FA-07`).
- [ ] Die Wirkung ist im nächsten Lesezugriff und in `$expand` sichtbar, Reset stellt sie zurück; Rundlauf V2 am Binary erweitert.
- [ ] Kapitel zu V2 im Handbuch und Kataloge nennen, welche Verknüpfungen setzbar sind.
- [ ] `make gates` grün.
- [ ] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register (`../observations/`) fortgeschrieben — neues Verzeichnis `BEO-<KUERZEL>/<slug>/` oder eine weitere Datei in dessen `evidence/`; **kein Zaehler wird gesetzt**, er folgt aus den Dateien. Keine Beobachtung angefallen ist ebenfalls eine Antwort und wird in §7 notiert.
- [ ] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [ ] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen — im Repo **ohne** Wellen-Betrieb hier geprüft, im Repo **mit** Wellen von der nächsten Welle-Closure (auch für Slices ohne Wellen-Zugehörigkeit).

## 3. Plan (vor Code)

Die Aufruferpflichten aus §1 werden je Navigation mit und ohne Deklaration und für jede betroffene Aufrufstelle geprüft.

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8,
nicht die Antwort: Pfad-Berührung ist nicht hinreichend, und eine
Aussagen-Berührung steht hier gar nicht.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/adapters/driven/odata/urlparserv2`, `jsoncodecv2` | update | `$links` in der URL, Navigation im Body, Body eines Links |
| `src/hexagon/model`, `src/hexagon/services/mock` | update | Verknüpfung mit Referenzbedingung als Änderung der abhängigen Properties, ohne Bedingung über den Port der Paare von [`slice-v2-datenbasis-ohne-bedingung`](../done/slice-v2-datenbasis-ohne-bedingung.md) |
| Rundlauf V2 und Referenzdienst V2 | update | Beleg am Binary (`LH-FA-16`, `LH-FA-07`) |
| `docs/user/benutzerhandbuch.md`, Kataloge der Spezifikation | update | Kapitel zu V2 |

**Leser des geänderten Verhaltens** (der Planner sucht beim Start neu): die Tests zu Navigation und Bindung als nicht unterstützt (`SPEC-193` Nr. 5) und die zu `$links` als Kompatibilitätsfehler im URL-Leser V2.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): `slice-v2-mutationen`, `slice-v2-upsert`, [`slice-v2-datenbasis-ohne-bedingung`](../done/slice-v2-datenbasis-ohne-bedingung.md) und [`slice-v2-expand-bausteine`](slice-v2-expand-bausteine.md) liegen in `done/` (geht `slice-v2-upsert` als entfallen nach `done/`, bleibt sein Anteil an den Sätzen weg), S6 ist beantwortet und der Vertrag liegt auf `main`. Zusätzlich liegen [`slice-v2-linklebenslauf`](../in-progress/slice-v2-linklebenslauf.md) und [`slice-v2-linkresolver`](slice-v2-linkresolver.md) in `done/`.

**Marke und Schnitt:** Die Größenmarke setzt der Planner beim Start (`SPEC-128` Nr. 1). Stellt die Formel die Schnittfrage, ist `$links` der Teil, der vor dem Code abgetrennt wird.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): die Marke ist überschritten, bevor `$links` geschrieben ist.
- `in-progress` → `open` (blockiert): eine Randform ohne Ort, oder der Port des Gebers trägt das Setzen oder Lösen einer Verknüpfung nicht.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

DoD vollständig, Review und Verifikation ohne offenes HIGH oder MEDIUM, `make gates` grün, und die Closure-Notiz mit Lerneintrag liegt in §7.

## 6. Risiken und offene Punkte

- **Übernahme der gerichteten Ablage** — **Ausgang:** Port entschieden in `SPEC-108` Nr. 9 a bis d. Die Anbindung nach `SPEC-264` Nr. 5 setzt [`slice-v2-linklebenslauf`](../in-progress/slice-v2-linklebenslauf.md) und [`slice-v2-linkresolver`](slice-v2-linkresolver.md) voraus.

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- **S6, Datenbasis:** beschrieben ist eine Verknüpfung allein durch Referenzbedingungen des `$metadata` (`SPEC-264` Nr. 1). Ob die Metadaten des Users `manager` und `hr` so beschreiben, ist nicht bekannt. **Vorschlag** des Planners: nur beschriebene Verknüpfungen; der User stellt das `$metadata` seiner Entitäten bereit (ohne Daten) — **Ausgang:** beantwortet, User 2026-12-01 (Toleranz, [welle-odata-v2-iam](../welle-odata-v2-iam.md) §5): Verknüpfungen gelten mit und ohne Referenzbedingung, ohne Prüfung an einem Mandanten; ohne Bedingung braucht es die zweite Datenbasis aus [`slice-v2-expand-bausteine`](slice-v2-expand-bausteine.md) §6 W6, schreibbar auch für viele-zu-viele. Der Ausschluss in §1 steht dagegen, und die Rückführung „eigene Ablage der Verknüpfungen“ (§4, vor dem Start) ist eingetreten — **Ausgang:** beantwortet, Planner 2026-12-01: die Ablage ist ein eigener Slice, [`slice-v2-datenbasis-ohne-bedingung`](../done/slice-v2-datenbasis-ohne-bedingung.md) in [welle-odata-v2-iam](../welle-odata-v2-iam.md), vor diesem (§1, §4); der Vertrag liegt dort beim Architect.
- Eine erforderliche Verknüpfung (nicht nullbare Property) lässt sich nicht lösen; zusammengesetzte Schlüssel des Ziels, relative und absolute `uri` mit fremdem Host — **Ausgang:** offen; Architect.
- Randformen (`AGENTS.md` §3.12, §3.16): das Raster schreibt der Architect vor dem ersten Code-Commit; Operationen: Navigation im Body, `$links` anlegen, ersetzen, löschen; Argumentarten: Navigation unbekannt, nicht beschrieben, `null`, Array bei 1:1, Ziel fehlt oder gelöscht, Verknüpfung schon vorhanden, Schlüssel in der URL bei 1:1 und 1:n, leerer Body — **Ausgang:** offen; Architect.
- Eine Folge im Betrieb fehlt im Handbuch (`BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch`) — **Ausgang:** offen.

- **Einplanung** ([Roadmap](../in-progress/roadmap.md)): Der Architect kann den Vertrag für `$links` parallel zum Bedarfspfad vorbereiten. Die Implementierung braucht den V2-Schreibpfad und die Navigationsbausteine (§4). Die Datenbasis steht unter S6.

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

**Vorgelagert — offene Beobachtungen sichten:** Register am Tag der Anlage gesichtet (2026-12-01); der Planner zieht Treffer und Zähler beim Start nach. `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (7×), `BEO-REPO/antwort-des-owners-auf-weniger-faelle-als-der-vertrag-traegt` (3×) für S6. Kein offener Eintrag verlangt vor diesem Slice einen eigenen Slice.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
