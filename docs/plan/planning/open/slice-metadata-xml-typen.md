# Slice slice-metadata-xml-typen: `$metadata` in jedem XML-Typ, erkannt am Inhalt

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** ohne Welle — die Closure-Bedingung ist die DoD; der Slice ändert beide Versionen und gehört deshalb zu keiner V2-Welle. Er liegt vor dem ersten Slice von [welle-odata-v2-iam](../welle-odata-v2-iam.md) mit Wirkung am Binary (Trigger dort, §2; Antwort des Users zu Nr. 44 und 16 der [offenen Entscheidungen](../offene-entscheidungen.md)).

**Bezug:** `LH-FA-17`, `LH-FA-06`, `LH-FA-18`, `LH-FA-14`, `LH-QA-04`

**Berührte Spec-Stellen:** `SPEC-046` Nr. 3 · `SPEC-118` Nr. 3 (ungeschwärzter Durchgang des EDMX) · `SPEC-127` Nr. 7 a, 8 g · `SPEC-175` Nr. 4 b · `SPEC-170` Nr. 6 (Atom auf anderen Pfaden, nur gelesen) · `SPEC-041` (Matrix von `make test-security`, falls sich Zahlen ändern) · `SPEC-200` (Handbuch).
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

**Ziel:** Eine Antwort auf `/$metadata` in jedem XML-Typ des Vertrags (darunter `application/xml`, `text/xml`, `application/atom+xml`) wird aufgezeichnet und importiert, wenn ihre Wurzel ein `Edmx` ist, für Dienste der Version `2.0` und `4.0`; der ungeschwärzte Durchgang des EDMX wird dabei strenger (Wurzel `Edmx` statt erstes Zeichen `<`), nie weiter.

**Übernimmt:** Nr. 44 und Nr. 16 der [offenen Entscheidungen](../offene-entscheidungen.md) (Antwort des Users vom 2026-12-01; Träger bis dahin keiner), samt der Berichtigung des Satzes in *Was unterstützt ist* im [Benutzerhandbuch](../../../user/benutzerhandbuch.md), die Nr. 16 dem ändernden Slice zuweist.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Eine Antwort im Format Atom auf jedem anderen Pfad als `/$metadata` — sie bleibt unbekannt und wird verworfen (`SPEC-170` Nr. 6); die Antwort des Users gilt allein dem `$metadata`.
- Der Typ, mit dem der Mock `$metadata` ausliefert — Bestand (`application/xml`); ob er dem Typ der Aufzeichnung folgen soll, ist eine Frage an den Architect (§6), keine Zusage dieses Slice.
- Neue Elemente des V2-Umfangs und jede Änderung an den Lesern des EDMX (`csdl`, `csdlv2`) — der Slice ändert, welche Antwort als `$metadata` gilt, nicht, wie sie gelesen wird.
- Andere Bodies, die heute verworfen werden (`multipart/mixed`, `$batch` als JSON) — kein Gegenstand der Antwort des Users.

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

- [ ] Aufzeichnung (Modi `record` und `hybrid`): eine Antwort auf `/$metadata` in jedem XML-Typ des Vertrags wird gespeichert, wenn die Wurzel ein `Edmx` ist, sonst wird nichts gespeichert (`unsafe`); der begrenzte Vorlauf vor dem ersten geschriebenen Byte und `DOCTYPE`, Kommentare und Deklaration vor der Wurzel nach dem Vertrag (`LH-FA-14`, `LH-QA-04`).
- [ ] Import: eine so aufgezeichnete Session ist für beide Versionen importierbar (`LH-FA-06`, `LH-FA-17`, `LH-FA-18`); die Menge der Typen steht an einer Stelle, die Aufzeichnung und Import lesen, mit einem Fänger über jedes Element der Menge in beiden Wegen.
- [ ] Am Binary belegt (ein Dienst der Version `4.0` mit `text/xml`, einer der Version `2.0` mit `application/atom+xml`: aufzeichnen, importieren, `mock`), und das Handbuch nennt das Verhalten samt Folge im Betrieb für Version `4.0` (ein Dienst mit `text/xml` wird importierbar; ein `$metadata` ohne Wurzel `Edmx` wird nicht mehr gespeichert).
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
| `src/hexagon/model/redaktor.go` | update | Durchgang des EDMX: Menge der Typen, Wurzel `Edmx` statt erstes Zeichen `<`, begrenzter Vorlauf (`SPEC-118` Nr. 3, `LH-QA-04`) |
| `src/hexagon/services/baselineimport/auswahl.go` | update | Kandidaten des `$metadata` aus derselben Menge (`SPEC-127` Nr. 7 a, 8 g, `SPEC-175` Nr. 4 b) |
| Stelle der Menge der Typen (Ort legt der Architect fest) | neu / update | eine Menge für Aufzeichnung und Import (`BEO-REPO/regel-in-zwei-adaptern-ohne-sensor`) |
| `src/hexagon/services/record` | update | nur, falls die Erkennung am Inhalt dort und nicht im Redaktor liegt |
| Tests: `redaktor_test.go` und Nachbarn unter `src/hexagon/model`, `inhaltstyp_test.go` und `metadaten_test.go` unter `src/hexagon/services/baselineimport`, Tests unter `src/hexagon/services/record` | update / neu | Happy, Boundary, Negative nach `LH-FA-14`, `LH-FA-17` |
| `tests/integration` (Rundlauf je Version mit fremdem XML-Typ) | update / neu | Beleg am Binary (`LH-FA-18`) |
| `docs/user/benutzerhandbuch.md` | update | *Was unterstützt ist*, Absatz zu Atom, Folge im Betrieb |

**Leser des geänderten Verhaltens** (gesucht am Stand der Anlage nach `application/xml` und `text/xml`, `main` `2dec3b07`; der Planner sucht beim Start neu): im Produktcode `src/hexagon/model/redaktor.go` (Zweig `application/xml` mit `Metadata`, Prüfung des ersten Zeichens `<`), `src/hexagon/services/baselineimport/auswahl.go` (Menge `application/xml`, `text/xml`), `src/hexagon/services/mock/metadaten.go` (Typ der Auslieferung, unverändert); in Tests `src/hexagon/model/redaktor_test.go`, `redaktor_pfad_test.go`, `redaktor_url_body_test.go`, `src/hexagon/services/record/aufnahme_test.go`, `capture/konfig_test.go`, `protokollversion_test.go`, `kopfname_test.go`, `src/hexagon/services/baselineimport/inhaltstyp_test.go`, `metadaten_test.go`, `helfer_test.go`, `src/bootstrap/v2_ursache_test.go`, `admin_imports_test.go`, `src/bootstrap/abnahme/abnahme_matrix_test.go`, `tests/e2e/sicherheit_matrix_test.go` (Matrix von `make test-security`; ändern sich deren Zahlen, zieht derselbe Commit die Zeile in `harness/README.md` §Sensors nach, `AGENTS.md` §3.9), `tests/integration/v2_rundlauf_test.go`, `v2_referenzdienst_test.go`, `referenzdienst_test.go`, `m2_test.go`; im Handbuch der Satz `$metadata` als `text/xml` unter *Was unterstützt ist* und der Absatz zu `application/atom+xml`.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): der Vertrag (`SPEC-046` Nr. 3, `SPEC-118` Nr. 3, `SPEC-127` Nr. 7 a und 8 g, `SPEC-175` Nr. 4 b) samt Raster der Randformen (§6) liegt auf `main` (Architect). Kein Slice muss vorher in `done/` liegen; die laufenden Slices teilen mit ihm allein das Handbuch an anderen Stellen (Prüfung der Kollision beim Start).

**Marke und Schnitt:** Die Größenmarke setzt der Planner beim Start (`SPEC-128` Nr. 1). Aufzeichnung und Import teilen die Menge der Typen und sind kein Schnitt ohne geteilten Mechanismus; stellt die Formel die Schnittfrage, schneidet der Planner vor dem Code zwischen Aufzeichnung (mit der Menge) und Import samt Handbuch.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): die Marke ist überschritten, bevor der Import geschrieben ist.
- `in-progress` → `open` (blockiert): eine Randform ohne Ort, oder eine Zahl der Matrix von `make test-security` sinkt an einer geschwärzten Stelle (der Durchgang würde weiter statt strenger).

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

- **Vertrag vor dem Code:** die Menge der Typen (mit Parametern wie `charset`, Schreibweise, Typen auf `+xml`), die Form der Wurzel (Präfix, Namensraum je Version, `Edmx` ohne Namensraum), die Grenze des Vorlaufs und was davor stehen darf (Deklaration, BOM, Leerraum, `DOCTYPE`, Kommentare, Verarbeitungsanweisungen) — **Ausgang:** offen; Architect.
- **Strenger, nie weiter** (`LH-QA-04`): der ungeschwärzte Durchgang darf keinen Body mehr ungeschwärzt speichern als heute; ein Atom-Feed mit Daten auf `/$metadata` (Wurzel `feed`) und ein Body, der nach dem Vorlauf keine Wurzel `Edmx` zeigt, werden nicht gespeichert. Fänger und Zahlen der Matrix nennt der Architect im Raster — **Ausgang:** offen; Architect.
- **Änderung des Verhaltens für Version `4.0`:** ein Dienst mit `text/xml` wird importierbar, ein `$metadata` mit `application/xml` ohne Wurzel `Edmx` wird nicht mehr gespeichert; beides ist eine Folge im Betrieb und gehört ins Handbuch (`BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch`, 8×) — **Ausgang:** offen.
- **Erstabnahme:** der Slice ändert den Redaktor vor einer Entscheidung des Users über `Accepted`. Der Lasttest `abnahme` misst `replay` und `mock`; die Aufzeichnung und der Import, die dieser Slice ändert, liegen nicht in seinem Pfad, und die Auslieferung von `$metadata` im Mock bleibt. **Vorschlag** des Planners: kein neuer Lasttest, der [Beleg-Stand](../beleg-erstabnahme.md) zu `LH-QA-04` nennt die strengere Regel — **Ausgang:** offen; Architect beim Vertrag.
- Typ der Auslieferung im Mock (§1): heute `application/xml` unabhängig von der Aufzeichnung — **Ausgang:** offen; Architect.
- Die Menge steht heute in zwei Kopien (Redaktor, Auswahl des Imports); bleibt eine zweite, braucht sie einen Fänger, der beide gegen dieselbe Menge hält (`BEO-REPO/regel-in-zwei-adaptern-ohne-sensor`, 1×) — **Ausgang:** offen.
- Randformen (`AGENTS.md` §3.12, §3.16): das Raster schreibt der Architect vor dem ersten Code-Commit; Operationen: aufzeichnen (Modi `record`, `hybrid`), importieren (Version `2.0`, `4.0`); Argumentarten: Typ fehlend, leer, unbekannt, mit Parametern, in anderer Schreibweise; Body leer, über `MAX_CAPTURE_BODY`, Wurzel fremd, Wurzel hinter der Grenze des Vorlaufs, gepackt (`Content-Encoding`); Abbruch des Stroms vor der Wurzel; Wiederholung (zwei Antworten auf `/$metadata` in einer Session) — **Ausgang:** offen; Architect.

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

**Vorgelagert — offene Beobachtungen sichten:** Register am Tag der Anlage gesichtet (2026-12-01); der Planner zieht Treffer und Zähler beim Start nach. `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (8×, Ausgang beim Lese-Schritt der nächsten Welle-Closure) für die Änderung an Version `4.0`; `BEO-REPO/handbuch-satz-breiter-als-das-verhalten` (2×) für den Satz zu Atom, der nach dem Slice nur noch für andere Pfade gilt; `BEO-REPO/regel-in-zwei-adaptern-ohne-sensor` (1×) für die Menge der Typen. Kein offener Eintrag verlangt vor diesem Slice einen eigenen Slice, keiner erreicht durch ihn 3×.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
