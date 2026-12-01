# Slice slice-v2-fehlerobjekt: Fehlerantworten eines Service der Version `2.0` im Modus `mock` in der Form von OData V2

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-odata-v2](../welle-odata-v2.md).

**Bezug:** `LH-FA-17`, `LH-QA-05`, [ADR-0001](../../adr/0001-implementierungssprache-go.md), [ADR-0011](../../adr/0011-versionierter-adapter-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-006` (Format je Version, *Stand*) · `SPEC-170` Nr. 2 (*Stand*) · `SPEC-172` Nr. 6 e und g · `SPEC-168` Nr. 5 f, 7 und 10 · `SPEC-136` Nr. 7 und 8 · `SPEC-175` Nr. 3 und 7 · `SPEC-195` Nr. 10 · `SPEC-294` Nr. 5 · `SPEC-200` Nr. 1 · `LH-FA-17.a`.
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie
(Baseline-Regelwerk `grundlagen-referenz-richtung.md`
§Referenz-Richtung (SDP), `grundlagen-source-precedence.md` §ID-Schema als Klammer).

**Verantwortlich:** — (bis zur Priorisierung).

**Autor:** pt9912 (Planner; Schnitt nach der Antwort des Users). **Datum:** 2026-12-01.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Ein Client eines als V2 deklarierten Service im Modus `mock` findet den Grund eines Fehlers in der Form von OData V2 (`error.code`, `error.message.lang`, `error.message.value`) mit dem Kennzeichen der Version, wie `SPEC-006` und `SPEC-172` Nr. 6 e und g es zusagen (`LH-FA-17`, `LH-QA-05`).

**Antwort des Users** (Nr. 43 der offenen Entscheidungen, 2026-12-01, wörtlich „deine Empfehlungen“): **nachliefern**. Gemeint ist die Empfehlung des Orchestrators, dieselbe wie die des Planners in [welle-odata-v2-schreiben](../welle-odata-v2-schreiben.md); die Empfehlung des Architect, die die Zeile selbst führt (ein gemeinsames Fehlerobjekt, kein Code), gilt damit nicht. Die Zeile Nr. 43 liegt allein im Zweig `slice-v2-rundlauf`. **Nachzug beim Merge** (Integrationsschritt): die Zeile verlässt die Tabelle von [offene-entscheidungen](../offene-entscheidungen.md) und steht unter *Beantwortet* mit diesem Ausgang und diesem Slice; der Satz „Nr. 43 vom Architect“ im Kopf bleibt als Herkunft.

**Befund** (Architect, 2026-12-01, in §6 von [slice-v2-rundlauf](../in-progress/slice-v2-rundlauf.md) *Fehlerform*, an Vertrag und Code gelesen, vom Rundlauf am Binary belegt): der HTTP-Adapter schreibt in jeder Version das Objekt mit `code`, `message` und `target` ohne Versionskennzeichen; `SchreibeFehler` ruft kein Dienst. Die *Stand*-Sätze dazu stehen im Zweig des Gebers und kommen mit dessen Merge nach `main`.

**Übernimmt** (Geber [slice-v2-rundlauf](../in-progress/slice-v2-rundlauf.md), `AGENTS.md` §3.13; sein §1 *Ausdrücklich NICHT* nennt die Fehlerform als offene Frage Nr. 43, sein §6 *Fehlerform* sendet sie an den Slice der Antwort):

1. Die Zusagen der Zeilen B08, B11 und B12 zur Form einer Fehlerantwort am V2-Service und der Teil c der Sendung 4 dort.
2. Die Prüfung des Fehlerobjekts mit drei Feldern in `tests/integration/v2_rundlauf_test.go` (`v2Fehlerobjekt`) samt jeder Aufrufstelle, auch derer, die [slice-v2-funktionsimport](slice-v2-funktionsimport.md) anlegt (dessen Antwort am Funktionsimport gehört zur Menge der Fehler).
3. Der Satz im Kapitel zu V2 des Handbuchs, eine Fehlerantwort trage auch bei Version `2.0` das gemeinsame Objekt.
4. Die *Stand*-Sätze in `SPEC-006` und `SPEC-170` Nr. 2.

**Nachzug beim Merge:** §6 *Fehlerform* von `slice-v2-rundlauf` nennt diesen Slice nicht; der Integrationsschritt trägt die Kennung dort ein (Ausgang entschieden, 2026-12-01).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Fehlerantworten der Version `4.0` — kein Befund, und Änderungen am V4-Pfad sind Out-of-Scope der Welle (`LH-FA-17.a`).
- Fehlerantworten der Admin-Schnittstelle — eigener Vertrag, sie hängt an keiner OData-Version.
- Die Codes, Meldungen oder die Sprachkennung eines fremden Dienstes (SAP) — Out-of-Scope von `LH-FA-17`; Status und Code des Recorders tragen die Fehlerklasse (`LH-QA-05`). Die Abweichungen von der Form des Herstellers stehen in §6 als Frage.
- Die Adresse in `__metadata.uri` — [slice-v2-adresse-schluessel](slice-v2-adresse-schluessel.md).
- Welcher Code zu welchem Fall gehört (`ODR-E6001` gegen `ODR-E6006`, `SPEC-174` Nr. 8) — entschieden; der Slice ändert die Form, nicht die Zuordnung.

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

- [ ] Fehlerantwort (`LH-FA-17`, `LH-QA-05`): jede Fehlerantwort der Menge nach dem Vertrag des Architect trägt am Service der Version `2.0` im Modus `mock` die Form von `SPEC-172` Nr. 6 e mit `Content-Type` und Kennzeichen nach Nr. 6 g, Status, Code und Korrelations-ID bleiben, `HEAD` ohne Body; Schleife über die Menge, je Zusage eine rote Mutation (`AGENTS.md` §3.10, §3.15, §3.17).
- [ ] Nichts anderes ändert sich: ein Service der Version `4.0` (auch neben einem V2-Service im selben Prozess), die Admin-Schnittstelle und die Betriebsarten außerhalb des Vertrags antworten byte-gleich wie vorher (`LH-FA-17.a`); am Binary belegt, die Fälle in `tests/integration/v2_rundlauf_test.go` sind umgekehrt.
- [ ] Doku: der Handbuch-Satz nennt die gelieferte Form samt Folge (`target` entfällt), die *Stand*-Sätze in `SPEC-006` und `SPEC-170` Nr. 2 entfallen; `make handbuch-check` und `make katalog-check` grün.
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
| `spec/spezifikation.md` | update | Architect: wo die Version das Fehlerobjekt bestimmt, Menge der Fehler, Randformen; *Stand* entfällt |
| `src/hexagon/services/mock`, `src/adapters/driving/httpodata/fehler.go`, `src/bootstrap` | update, welche davon entscheidet der Architect | Fehlerantwort in der Form der Version (`LH-FA-17`) |
| Tests der berührten Pakete | neu / update | Happy, Boundary, Negative je Fehlerklasse; Version `4.0` unverändert (`LH-QA-05`) |
| `tests/integration/v2_rundlauf_test.go` | update | Umkehr der Prüfung des Fehlerobjekts (`LH-FA-17`) |
| `docs/user/benutzerhandbuch.md` | update | Satz zur Fehlerantwort im Kapitel zu V2 |

`jsoncodecv2.SchreibeFehler` liegt vor und ist an `SPEC-172` Nr. 6 e getestet; der Slice ändert den Schreiber nicht, solange der Architect die Form nicht ändert.

**Leser des geänderten Verhaltens** (gesucht am 2026-12-01 auf `main` und im Zweig `slice-v2-rundlauf`, Stand `5d28d720`, nach `SchreibeFehler`, `Fehlerobjekt` und `v2Fehlerobjekt`; der Planner sucht beim Start neu):

- unter `src/hexagon/services/mock/`: `rang_test.go`, `lesen_fehler_test.go`, `prefer_test.go`, `schreiben_antwort_test.go`, `fakes_test.go` (sie halten fest, dass der Dienst `SchreibeFehler` nie ruft);
- `src/adapters/driving/httpodata/fehler.go` (die eine Stelle, die das Fehlerobjekt schreibt und zählt, `SPEC-294` Nr. 5);
- unter `tests/integration/`: im Zweig `v2_rundlauf_test.go` (`v2Fehlerobjekt`); `vertrag_fehlerklassen_test.go` führt Version `4.0` und bleibt;
- unter `harness/vertraege/`: [SPEC-041](../../../../harness/vertraege/SPEC-041-test-security.md) und [SPEC-042](../../../../harness/vertraege/SPEC-042-test-contract.md) nennen das Fehlerobjekt für Admin-Schnittstelle und Version `4.0`; keine Änderung erwartet.

Die Tabelle *Zusage · Fänger* (`AGENTS.md` §3.15) steht hier vor dem ersten Code-Commit (§4).

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`open` → `next` → `in-progress`): [slice-v2-rundlauf](../in-progress/slice-v2-rundlauf.md) liegt in `done/` und ist nach `main` gemergt (damit liegen die Tests, das Kapitel zu V2 und die *Stand*-Sätze auf `main`).

**Reihenfolge:** nach [slice-v2-adresse-schluessel](slice-v2-adresse-schluessel.md) und [slice-v2-funktionsimport](slice-v2-funktionsimport.md), in dieser Folge. Alle drei ändern `tests/integration/v2_rundlauf_test.go`, das Kapitel zu V2 im Handbuch und `spec/spezifikation.md`, der Funktionsimport und dieser Slice auch `src/hexagon/services/mock/`; sie laufen nicht zugleich in getrennten Zweigen. Die beiden gehen vor, weil sie je ein nicht erfülltes Verhalten schließen und diesem Slice die Entscheidung des Architect noch fehlt; der Code beginnt, wenn beide in `done/` und gemergt sind. Die Arbeit des Architect darf davor laufen. Ist ein Vorgänger blockiert, tauscht der Planner die Reihenfolge im Drift-Log der [Roadmap](../in-progress/roadmap.md).

**Vor dem ersten Code-Commit:** der Vertrag samt Raster und Tabelle (Architect, `AGENTS.md` §3.12, §3.15, §3.16), dann die Größenmarke (Planner, `SPEC-128` Nr. 1). Die Marke fehlt bis dahin mit Absicht.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): nur vor dem Code und nur über der Schnittgrenze (`SPEC-128` Nr. 1).
- `in-progress` → `open` (blockiert): eine Randform ohne Ort, die der Architect nicht im laufenden Slice entscheiden kann, oder die Entscheidung verlangt eine neue ADR, die nicht `Accepted` ist.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Die DoD ist vollständig, Review und Verifikation ohne offenes HIGH oder MEDIUM, `make gates` ist grün, und die Closure-Notiz mit Lerneintrag liegt in §7.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- **Ort der Version:** der HTTP-Adapter kennt die Version nicht (`SPEC-175` Nr. 7), ein Teil der Fehler entsteht in ihm, und der Mock-Dienst ruft `SchreibeFehler` nach seinem Vertrag nie (`SPEC-195` Nr. 10). Wo die Form gewählt wird, ohne dass ein Dienst nach der Version verzweigt (`SPEC-175` Nr. 3), und ob [ADR-0011](../../adr/0011-versionierter-adapter-fuer-odata-v2.md) das trägt, ist nicht entschieden — **Ausgang:** offen; Adresse: Architect, vor dem Code.
- **Menge der Fehler:** `SPEC-006` nennt den Mock-OData-Dienst. Zu entscheiden je Fall: Fehler des Mock-Dienstes, Abweisungen des HTTP-Adapters vor dem Dienst (rohes `#`, Grenzen, Herunterfahren), ein Pfad ohne Service, die Betriebsarten `record` und `replay` desselben Service, Antworten von `net/http` im Klartext — **Ausgang:** offen; Adresse: Architect (Raster). Wer eine Fehlerklasse auslässt, führt sie als akzeptiertes Negativ mit Maß.
- **Abweichung von der Form des Herstellers:** nach dem Handbuch von SAP (Stand 2611, `2026-12-01-sap-handbuch-odata-v2-abgleich`, gelesen, nicht gemessen) trägt der Dienst eigene Codes, `lang` `en-US` und `DataServiceVersion` `1.0`; der Vertrag sagt `lang` `de`, den Code des Recorders und das Kennzeichen `2.0` (`SPEC-172` Nr. 6 e und g). **Vorschlag** des Planners: beim Vertrag bleiben und die Folge im Handbuch nennen (ein Client, der Codes des Herstellers auswertet, wird nicht bedient); an einer Aufzeichnung prüfen, ob ein Connector an `lang` oder am Kennzeichen scheitert — **Ausgang:** offen; Adresse: Architect, der User wird informiert.
- **`target` entfällt** in der Form von V2 (`SPEC-172` Nr. 6 e); ein Client, der das Feld heute liest, findet es nicht mehr — **Ausgang:** offen; Handbuch.
- **Scheitern des Schreibens:** was der Client erhält, wenn `SchreibeFehler` selbst scheitert, der Kontext beendet ist oder die Anfrage `HEAD` ist — **Ausgang:** offen; Adresse: Architect (Raster).
- **Umkehr der Fänger:** die Rundlauf-Zeilen B08, B11 und B12 und die Tests, die `SchreibeFehler` verbieten, ändern ihre Aussage; die Aussagen zu Status, Code und Korrelations-ID bleiben scharf (`BEO-REPO/ausgabeformat-wechsel-zieht-tests-ausserhalb-des-blocks-mit`) — **Ausgang:** offen.
- **Handbuch und Vertrag nach der Änderung** (`BEO-REPO/berichtigung-erreicht-nicht-jede-stelle`): jede Stelle, die das gemeinsame Objekt für Version `2.0` oder den *Stand* trägt, zieht im selben Commit nach — **Ausgang:** offen.
- **Randformen** (`AGENTS.md` §3.12, §3.16): das Raster schreibt der Architect vor dem ersten Code-Commit; Operationen: Fehlerantwort je Entstehungsort und Betriebsart; Argumentarten: Methode `HEAD`, Anfrage ohne Service, mehrere Services verschiedener Versionen, Abbruch, Herunterfahren, Wiederholung — **Ausgang:** offen; Adresse: Architect.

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

**Vorgelagert — offene Beobachtungen sichten:** Register bei der Anlage gesichtet (2026-12-01; Zähler: die Dateien unter `evidence/`; der Planner sichtet beim Start neu). Einschlägig: `BEO-REPO/vertrag-sagt-mehr-zu-als-ein-gate-prueft` (99×, verkörpert), denn so blieb die Zusage der Form ungeliefert stehen; `BEO-REPO/berichtigung-erreicht-nicht-jede-stelle` (69×); `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (7×); `BEO-REPO/ausgabeformat-wechsel-zieht-tests-ausserhalb-des-blocks-mit` (5×, verkörpert) für die Leser in §3; `BEO-REPO/fixture-gleicht-dem-wert-der-mutation` (18×, verkörpert) für die Erwartungen am Binary.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
