# Slice slice-v2-mutationen: Insert, MERGE, PUT und DELETE eines V2-Service im Mock-Workspace

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-odata-v2-schreiben](../welle-odata-v2-schreiben.md), Position 3.

**Bezug:** `LH-FA-17`, `LH-FA-07`, `LH-FA-09`, `LH-FA-12`, `LH-QA-02`, `LH-QA-03`, `LH-QA-05`, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-170` Nr. 2, 3 · `SPEC-172` · `SPEC-174` Nr. 3 · `SPEC-175` Nr. 3 (`NurLesend`) · `SPEC-192` bis `SPEC-195` · `SPEC-280`, `SPEC-283` (`If-Match`, Version `2.0`) · `SPEC-290` Nr. 4 d (Art der Mutation in der Telemetrie) · `SPEC-006` · `LH-FA-07.b`, `SPEC-044` · `LH-FA-17.a`.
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

**Ziel:** Ein V2-Service im Modus `mock` führt Insert, `MERGE` (getunnelt über `x-http-method` und als Verb), `PUT` und `DELETE` im Workspace aus; der nächste Lesezugriff sieht den neuen Zustand, Reset stellt die Baseline her.

**Übernimmt** (Geber [`slice-v2-schreib-eingabe`](../done/slice-v2-schreib-eingabe.md), `AGENTS.md` §3.13): Verdrahten des Lesers der Client-Bodies, der Satz `2.0` liest nicht mehr nur, Handbuch. Die Pflichten, die der Vertrag des Lesers dem Aufrufer stellt, führt der Architect vor dem Code hier mit ihren Nummern.

**Übernimmt** (Geber [`slice-v2-funktionsimport`](../done/slice-v2-funktionsimport.md), `AGENTS.md` §3.13): liest der Satz `2.0` nicht mehr nur, erreichen `POST`, `MERGE`, `PUT` und `DELETE` auf den Namen eines Funktionsimports die Suche des Sets (`SPEC-192` Nr. 4). Er ergibt den Kompatibilitätsfehler wie beim Lesen nach `SPEC-174`, nicht `ODR-E6008`, ohne Änderung (`LH-FA-17` Negative). Das gilt auch für `upsert`, bis [`slice-v2-upsert`](slice-v2-upsert.md) ihn ausführt.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Upsert — [`slice-v2-upsert`](slice-v2-upsert.md).
- Verknüpfungen (Navigation im Body, `$links`) — [`slice-v2-links`](slice-v2-links.md); bis dahin ergeben sie einen Fehler ohne Änderung.
- Aufzeichnen und Abspielen — [`slice-v2-schreib-replay`](../done/slice-v2-schreib-replay.md).
- Regeln des fremden Dienstes (berechnete Felder, Vorgabewerte, Zeitscheiben, Annotationen `sap:`), `$batch`, ETags für Version `2.0`, Modus `hybrid` — Out-of-Scope der Welle.
- Fehlerobjekt in der V2-Form — [`slice-v2-fehlerobjekt`](../done/slice-v2-fehlerobjekt.md) in [welle-odata-v2](../done/welle-odata-v2.md), vor dem Trigger dieser Welle.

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

- [ ] Der Mock führt die vier Operationen mit den Antworten nach S4 aus: `MERGE` ändert allein die genannten Properties, `PUT` ersetzt nach `SPEC-193` Nr. 3, nach `DELETE` ist die Entity nicht gefunden; jede gescheiterte Operation lässt Zustand und Revision unverändert (`LH-FA-07`); eine der vier Operationen auf den Namen eines Funktionsimports ergibt den Kompatibilitätsfehler, je Operation mit Fänger (Sendung aus [`slice-v2-funktionsimport`](../done/slice-v2-funktionsimport.md), `LH-FA-17`).
- [ ] Rundlauf V2 am Binary: Import, Workspace, schreiben, zurücklesen, Reset; ein Dienst der Version `4.0` verhält sich wie vorher (`LH-FA-17.a`).
- [ ] Kapitel zu V2 im Handbuch und Kataloge: Operationen, Statuscodes, was der Mock nicht prüft, Teiländerung an einer unvollständigen Entity (`ODR-E6003`), geschriebene Kennwörter liegen unverändert im Entity-State und in Snapshots.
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
| `src/hexagon/services/mock` | update | Methode und Statuscode je Satz, ohne Verzweigung nach der Version (S10) |
| `src/hexagon/ports/outbound`, `src/bootstrap` | update | Satz `2.0` mit Leser der Bodies, nicht mehr nur lesend |
| `src/adapters/driven/odata/urlparserv2`, `jsoncodecv2` | update | URL der Mutationen, Antworten |
| Rundlauf V2 und Referenzdienst V2 | update | Beleg am Binary (`LH-FA-07`, `LH-FA-09`) |
| `docs/user/benutzerhandbuch.md`, Kataloge der Spezifikation | update | Kapitel zu V2 |

**Leser des geänderten Verhaltens** (am Stand der Anlage gesucht nach `NurLesend` und `ODR-E6006`; der Planner sucht beim Start neu): `src/hexagon/services/mock/mock.go`, `schreiben.go` und dort die Tests zum Ablauf der Mutationen, zu den Zweigen und zur Telemetrie; `src/bootstrap/version.go`, `version_wahl_test.go`; `urlparserv2/einhaengung_test.go`; die Aussagen des Handbuchs und der Spezifikation, ein V2-Service sei nur lesend.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): `slice-v2-schreib-eingabe` liegt in `done/`, S4 und S10 (§6) sind beantwortet und der Vertrag liegt auf `main`.

**Marke und Schnitt:** Die Größenmarke setzt der Planner beim Start (`SPEC-128` Nr. 1). Stellt die Formel die Schnittfrage, schneidet er vor dem Code: erst Insert und `DELETE` (Verben, die der Bestand kennt), dann `MERGE` und `PUT` samt Tunnel.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): die Marke ist vor dem zweiten Paar überschritten.
- `in-progress` → `open` (blockiert): eine Randform ohne Ort, oder die Antwort zu S10 verlangt eine ADR, die nicht `Accepted` ist.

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

- **S4, Statuscodes:** nach dem Handbuch von SAP Insert `201`, `MERGE` `200` ohne Body, `PUT` `204`, `DELETE` `200` ohne Body; der Mock der Version `4.0` antwortet `204` (`LH-FA-07.b`). **Vorschlag** des Planners: die Codes von SAP für Version `2.0`, an einer Aufzeichnung bestätigt, nicht konfigurierbar — **Ausgang:** offen; der User.
- **S4, Ausnahme** (`2026-12-01-sap-handbuch-odata-v2-abgleich`; gelesen, nicht gemessen): für ein Ersetzen per `PUT` an Objekten des MDF nennt der Hersteller `200` ohne Body statt `204`; ob die Entitäten des Users darunter fallen, zeigt eine Aufzeichnung — **Ausgang:** offen; der User, mit S4.
- **S11, Parameter an Schreibzugriffen** (gleiche Quelle): `processInactiveEmployees`, `replaceMatrixManager`, `workflowConfirmed`, `suppressUpdateOfIdenticalData` blieben an `POST`, `MERGE` und `PUT` ohne Wirkung und ohne Fehler (`LH-RB-01`). **Vorschlag** des Planners: abweisen, wie beim Upsert — **Ausgang:** offen; der User, Architect.
- Nach derselben Quelle ist ein Benutzer nicht hart löschbar, nur inaktiv zu setzen; der Mock löschte ihn. **Vorschlag** des Planners: nicht nachbilden (`LH-FA-07` Out-of-Scope), die Folge ins Handbuch — **Ausgang:** offen; Planner beim Start.
- **S5, Annotationen:** `sap:creatable`, `sap:updatable`, `sap:deletable`, `sap:required` am Set und an der Property. **Vorschlag:** nicht durchsetzen; Folge im Betrieb: der Mock nimmt einen Schreibzugriff an, den der Dienst abweist — **Ausgang:** offen; der User.
- **S8, Token:** holt ein Connector vor dem Schreiben `X-CSRF-Token: Fetch`, scheitert er heute am fehlenden Header der Antwort (nicht gemessen). **Vorschlag:** nur auf Bedarf ein festes Token ohne Prüfung — **Ausgang:** offen; der User.
- **S10, Ort der Version:** die Dienste verzweigen nie nach der Version (`SPEC-175` Nr. 3); Methode, Tunnel und Statuscode unterscheiden sich je Version; `SPEC-192` führt vier Methoden, die Telemetrie nennt die Methode des Requests (ein getunneltes `MERGE` erschiene als `post`). Ob eine ADR nötig ist ([ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md), löst [ADR-0011](../../adr/README.md) ab), entscheidet der Architect. **ADR-Frage entschieden** (Architect, 2026-12-02, beim Vertrag von [`slice-v2-schreib-eingabe`](../done/slice-v2-schreib-eingabe.md)): keine ADR. Methode, Tunnel und Statuscode als Angaben des Satzes sind eine Regel von `SPEC-175` Nr. 3 (der Satz ist ein Wert des Ports, kein Element des Modells); [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) übernimmt „Satz je Service, Wahl im Composition Root“ unverändert, und die Bedingungen (a) bis (d) berührt das nicht; `MERGE` liest der Leser als `EingabePatch` (`SPEC-172` Nr. 8 a), eine neue Art entsteht nicht. Offen bleibt der Vertrag in `SPEC-175`, `SPEC-192` bis `SPEC-194` vor dem Start — **Ausgang:** offen; Architect.
- **S10, `If-Match`:** für Version `2.0` gibt es keinen ETag; still ignoriert, überschriebe ein bedingter Zugriff unbemerkt. **Vorschlag:** jeder Wert außer `*` ist ein Kompatibilitätsfehler. Keine ADR (Architect, 2026-12-02): `SPEC-280` und `SPEC-283` hängen an keiner ADR, die Abweisung ist eine Regel der Spezifikation — **Ausgang:** offen; Architect (Vertrag vor dem Start).
- Eine Entity, die aus einem Abruf mit `$select` stammt, ist unvollständig; `MERGE` an ihr ergibt `ODR-E6003` (`SPEC-193` Nr. 2). Connectoren lesen häufig mit `$select`; bei der Antwort auf die Welle zeigt der Rundlauf den Fall — **Ausgang:** offen.
- Der Client erwartet einen vom Dienst vergebenen Schlüssel oder berechnete Felder in der Antwort auf Insert; der Mock vergibt nichts (`SPEC-193` Nr. 1) — **Ausgang:** offen.
- Eine Folge im Betrieb fehlt im Handbuch (`BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch`) — **Ausgang:** offen.
- Randformen (`AGENTS.md` §3.12, §3.16): das Raster schreibt der Architect vor dem ersten Code-Commit; Operationen: Insert, `MERGE`, `PUT`, `DELETE`, Lesen danach; Argumentarten: unbekanntes Set, fehlende Entity, doppelter Schlüssel, Schlüssel im Body gegen URL, `__metadata.uri` gegen URL, `x-http-method` mit unbekanntem Wert, an `GET`, doppelt, Systemoption an der Mutation, leerer Body; Modus je Betriebsart — **Ausgang:** offen; Architect.
- **Lastenheft 1.1.0 (Owner, 2026-12-03, `LH-FA-17` Zusage h):** `POST`, `PUT`, `PATCH`, `MERGE` und `DELETE` im Workspace sind Zusage; der Slice trägt `PATCH` und `MERGE` gleichermaßen und den Methoden-Tunnel `x-http-method`. S4 (Statuscodes), S10 (Ort von Methode und Statuscode je Version, `If-Match`) und S11 (Parameter ohne `$` an den Schreibvorgängen) sind Entwurfsentscheidungen unter der Zusage, Empfehlung in [welle-odata-v2-schreiben](../welle-odata-v2-schreiben.md) §5 — **Ausgang:** offen; User (S4, S11), Architect (S10).

- **Bedarf von open-iam (Architect, 2026-12-03; Beleg `/Development/open-iam/spec/specification.md` SPEC-507 Nr. 7 a)):** der Slice rückt auf Schritt 4 der Reihenfolge nach Bedarf. Der Connector schreibt `User` mit `POST /odata/v2/User('<userId>')` und dem Header `X-HTTP-METHOD: MERGE` (Zusage h), allein die abgebildeten Eigenschaften; nie `PUT`, nie `upsert` auf `User`. **Entschieden:** (a) der Header `X-HTTP-METHOD` gilt gleich `x-http-method` (HTTP-Header ohne Beachtung der Schreibweise, Wert `MERGE` ohne Beachtung der Schreibweise) — Fänger über beide Schreibweisen und beide Wertformen; (b) S1 beantwortet für den Bedarf: JSON, `MERGE` getunnelt, kein Atom; Insert, `PUT` und `DELETE` bleiben Zusage h, nur nicht dringlich; (c) S8 (CSRF-Token) entschieden: nein, der Bedarf holt keines; (d) S11: Parameter ohne `$` an `POST`/`MERGE`/`PUT` (`processInactiveEmployees`, `apiOptionProfileID`) werden abgewiesen, der Connector sendet sie nie; (e) S4 bleibt Empfehlung (Statuscodes von SAP); (f) Sichtbarkeit nach dem Schreiben: [`slice-v2-sichtbarkeitsfenster`](slice-v2-sichtbarkeitsfenster.md) — **Ausgang:** entschieden (Architect) bis auf S4 und S10 (offen wie bisher).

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

**Vorgelagert — offene Beobachtungen sichten:** Register am Tag der Anlage gesichtet (2026-12-01); der Planner zieht Treffer und Zähler beim Start nach. `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (7×), `BEO-REPO/antwort-des-owners-auf-weniger-faelle-als-der-vertrag-traegt` (3×) für S4, S5 und S8, `BEO-REPO/zustand-unveraendert-nach-fehler-ohne-ruecklesen` für den Fänger nach einem Fehler. Kein offener Eintrag verlangt vor diesem Slice einen eigenen Slice.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
