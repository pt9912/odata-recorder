# Slice slice-v2-expand: `$expand` im Mock der Version 2.0 und der Rundlauf der Welle

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-odata-v2-iam](../welle-odata-v2-iam.md), Punkt 5 des Auftrags, Teil 2.

**Bezug:** `LH-FA-16`, `LH-FA-17`, `LH-FA-11`, `LH-FA-12`, `LH-QA-02`, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-170` Nr. 2, 3 · `SPEC-175` Nr. 3 · `SPEC-265` Nr. 1 (die Version `2.0` antwortet dort mit `501`) · `SPEC-264`, `SPEC-266` (als Aufrufer) · `LH-FA-16.a`, `LH-FA-17.a` · `SPEC-177` Nr. 6 i (Ausgabe-Wert im gehaltenen W). · `SPEC-108` Nr. 9 a bis d · `SPEC-264` Nr. 5.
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

**Ziel:** Ein V2-Dienst im Modus `mock` beantwortet `$expand` über eine oder mehrere Navigationen auf einer Ebene mit eingebetteten Entities, und der Rundlauf am Binary belegt das Closure-Kriterium der Welle.

**Übernimmt** (`AGENTS.md` §3.13): von [`slice-v2-expand-bausteine`](slice-v2-expand-bausteine.md) Ausführen, Handbuch und Rundlauf; vom Welle-Plan den Rundlauf der Welle. Die Pflichten, die die Verträge dem Aufrufer stellen, führt der Architect vor dem Code hier mit ihren Nummern.

**Nimmt an** (Sendung aus [`slice-expand-schreiber`](../done/slice-expand-schreiber.md) und [`slice-v2-paging-modi`](../done/slice-v2-paging-modi.md)): Die technische Kopiergrenze von `SPEC-177` Nr. 6 i wird erst bei der verbundenen W8-Expand-/Snapshot-Ausführung erweitert. Dann darf die direkte W eine gültige Erweiterungsebene tragen; jede Erweiterungs- und Kind-Entity-Liste samt den strukturellen Listen ist bei Veröffentlichung und Seitenübernahme eigenständig zu kopieren. Tiefere Formen bleiben vor Publikation/Verdrängung ungültig. Die vorhandene offene Frage zur konkreten Ausführung, Projektion, Coverage und Rang entscheidet der Ausführungsvertrag vor Code (§6); die Datenform allein schaltet keine Ausführungsfähigkeit ein.

**Nimmt an** (Port aus [`slice-v2-datenbasis-ohne-bedingung`](../done/slice-v2-datenbasis-ohne-bedingung.md), Materialisierung aus [`slice-v2-linklebenslauf`](../in-progress/slice-v2-linklebenslauf.md), Resolver aus [`slice-v2-linkresolver`](slice-v2-linkresolver.md), `AGENTS.md` §3.13): Dieser Slice liest je Ausführung Entities und Linkzustände derselben Sicht über `ListMitLinks` und wertet genau die gewählte Richtung mit gebundenem Ziel-Set aus. Er prüft fehlenden, teilweisen und vollständigen Befund auch bei leerer Zielmenge und führt die Navigation mit Bedingung nach der bestehenden Vorrangregel aus (`SPEC-108` Nr. 9 a bis d, `SPEC-264` Nr. 5).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Die Datenbasis selbst — Referenzbedingungen aus [`slice-v2-expand-bausteine`](slice-v2-expand-bausteine.md), Paare ohne Bedingung aus [`slice-v2-linklebenslauf`](../in-progress/slice-v2-linklebenslauf.md) mit Auflösung durch [`slice-v2-linkresolver`](slice-v2-linkresolver.md); dieser Slice führt `$expand` über beide aus (W6, Antwort des Users vom 2026-12-01) und liefert keine eigene.
- Mehr als eine Ebene, Optionen innerhalb der Erweiterung, Blättern in eingebetteten Collections — Out-of-Scope der Welle.
- Änderungen an der Ausführung für Version `4.0` — [`slice-expand-ausfuehrung`](slice-expand-ausfuehrung.md) liefert sie, dieser Slice setzt sie in `done/` voraus.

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

- [ ] Mock V2 führt `$expand` aus, über eine Navigation mit und eine ohne Referenzbedingung (verknüpfte Daten, leere Navigation, Coverage und Fehlerfälle wie in Version `4.0`, `LH-FA-16`, `LH-FA-11`), ohne Verzweigung nach der Version im Dienst. Bei verbundener W8-Paging-Ausführung gilt der einlagige W-Kopiervertrag aus §1/3 (`SPEC-177` Nr. 6 i), einschließlich Tiefenabweisung.
- [ ] Rundlauf der Welle am Binary nach dem Closure-Kriterium des [Welle-Plans](../welle-odata-v2-iam.md) §3.
- [ ] Kapitel zu V2 im Handbuch nachgezogen (`$expand`, Datenbasis, Grenzen).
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
| `src/bootstrap` (Satz der Version `2.0`) | update | `$expand` einhängen |
| `src/hexagon/services/mock` | update | V2-Ausführung, Auswahl der eingebetteten Properties durch passende `$select`-Navigationspfade (W8) |
| Rundlauf V2 und Referenzdienst V2 | neu / update | W9-Beleg nach `SPEC-127` Nr. 19: gewöhnliche vollständige Quell-/Ziel-Ketten und getrennte `$expand`-Ketten. Je eine belegte leere, eine teilweise und eine unbekannte Navigation unterscheiden. |
| `docs/user/benutzerhandbuch.md` | update | Kapitel zu V2 |

**Leser des geänderten Verhaltens** (am Stand der Anlage; der Planner sucht beim Start neu, nach dem Merge von `slice-expand-ausfuehrung`): `src/bootstrap/expand_wurzel_test.go`, der Fall „Version 2.0 ergibt `501`“ der Tests zu `SPEC-265` Nr. 1, die Wahl je Version unter `src/bootstrap`, die Aussagen zu `$expand` im Handbuch.

**W-Kopie (bei verbundener W8-Ausführung):** `SPEC-177` Nr. 6 i. Fänger am direkten gehaltenen W und bei der Ausführung: nil/leer/gültige einfache Erweiterung, mehrere Navigationen und Kind-Entities, jede W-/Erweiterungs-/Kindposition; die Eingabe nach Veröffentlichung und die übernommene Seite nach dem Lesen samt `Properties`/`Uebersprungen`, Namen, Set, Sammlung, Reihenfolge und skalaren Werten verändern und Wiederholung gegen das gehaltene Orakel prüfen. Eine tiefer erweiterte Kind-Entity je Position ergibt vor Bestandsänderung `ErrUngueltig`; acht vorhandene Folgen bleiben, gültige Kontrolle veröffentlicht. Mutation: jeweils eine Liste/Position nur flach übernehmen oder Tiefenprüfung entfernen. Eigene Fängerklasse bei tatsächlicher gemeinsamer Aktivierung; Pfade und Marke beim Planner.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): `slice-expand-ausfuehrung` und alle anderen Slices der [Welle](../welle-odata-v2-iam.md) liegen in `done/`, der Vertrag liegt auf `main`. Zusätzlich liegen [`slice-v2-linklebenslauf`](../in-progress/slice-v2-linklebenslauf.md) und [`slice-v2-linkresolver`](slice-v2-linkresolver.md) in `done/`.

**Marke und Schnitt:** Die Größenmarke setzt der Planner beim Start (`SPEC-128` Nr. 1). Vorab benannter Teil (`AGENTS.md` §3.14): der Rundlauf der Welle (Liefer-Punkt 2), ein Test ohne Produktcode, zuletzt in eigenem Commit.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): die Marke ist vor dem Rundlauf überschritten.
- `in-progress` → `open` (blockiert): der Rundlauf findet einen Fehler in einem gelieferten Teil, den dieser Slice nicht behebt.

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

- Die Ausführung für Version `4.0` legt für `2.0` ein `501` fest (`SPEC-265` Nr. 1); die Änderung braucht den Architect und die dortigen Tests — **Ausgang:** offen; Architect.
- `$expand` zusammen mit Blättern und `$select` — **Ausgang:** offen; Architect, im Raster. Zum `$select` mit Navigationspfad: W8 in [`slice-v2-expand-bausteine`](slice-v2-expand-bausteine.md) §6.
- **W9, Aufnahmerezept** — **Ausgang:** entschieden (`SPEC-127` Nr. 19 a–c). Gewöhnliche vollständige Quell-/Ziel-Collections und `$expand`-Ketten getrennt aufnehmen, alle obersten `__next` verfolgen. Im Rundlauf die Set-Coverage getrennt vom Kenntnisstand je Navigation belegen.
- **W6 beantwortet** (User, 2026-12-01; [`slice-v2-expand-bausteine`](slice-v2-expand-bausteine.md) §6): `$expand` gilt mit und ohne Referenzbedingung. Der Ausschluss „eine andere Datenbasis“ in §1 und die Navigation „mit Referenzbedingung“ im Closure-Trigger der [Welle](../welle-odata-v2-iam.md) §3 stehen dagegen — **Ausgang:** beantwortet, Planner 2026-12-01: Die zweite Datenbasis liefern [`slice-v2-linklebenslauf`](../in-progress/slice-v2-linklebenslauf.md) und [`slice-v2-linkresolver`](slice-v2-linkresolver.md). §1 und Liefer-Punkt 1 dieses Slice und der Closure-Trigger der Welle nennen beide Navigationen, der Rundlauf führt je eine.
- Eine Folge im Betrieb fehlt im Handbuch (`BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch`) — **Ausgang:** offen.
- Randformen (`AGENTS.md` §3.12, §3.16): das Raster schreibt der Architect vor dem ersten Code-Commit; Operationen: Collection und Entity mit `$expand` lesen, `/$count`, Folgeseite; Argumentarten: leere Navigation, unvollständige Zielmenge, unbekannte Navigation, Abbruch und Wiederholung — **Ausgang:** offen; Architect.
- **Importnachweis** (`LH-FA-17` g, `LH-FA-11`) — **Ausgang:** entschieden für Beobachtung, Ketten, Abgleich und Widerspruch (`SPEC-127` Nr. 19). Der Laufzeitvertrag muss die Kenntnisstände der Datenbasis aus [`slice-v2-linklebenslauf`](../in-progress/slice-v2-linklebenslauf.md) unterscheiden. Die Ablage folgt `SPEC-108` Nr. 9 a bis d.

- **Einplanung** ([Roadmap](../in-progress/roadmap.md)): Der Architect kann den Vertrag zur Aufnahme und zum Import parallel zum Bedarfspfad vorbereiten. Der Start der Implementierung folgt §4. Die Entscheidung zum Umfang steht unter W8, die Aufnahmeschritte unter W9.

- Gehaltener Wert in verbundener Ausführung — **Ausgang:** entschieden für die Form und Kopie (`SPEC-177` Nr. 6 i): strukturell oder eine gültige Erweiterungsebene bei aktivierter Kombination. Tiefe über eins ist am direkten Eingang ungültig. Der darüberstehende Ausführungs-/Rangvertrag zu Blättern, `$expand` und `$select` bleibt vor Code offen; Fänger W-Kopie in §3.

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

**Vorgelagert — offene Beobachtungen sichten:** Register am Tag der Anlage gesichtet (2026-12-01); der Planner zieht Treffer und Zähler beim Start nach. `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (7×), `BEO-REPO/dienst-erfuellt-den-port-ohne-bindung` (2×). Kein offener Eintrag verlangt vor diesem Slice einen eigenen Slice.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
