# Slice slice-v2-funktionsimport: Ein Funktionsimport eines V2-Service ergibt im Mock den expliziten Kompatibilitätsfehler (Fix eines nicht erfüllten Kriteriums)

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-odata-v2](../welle-odata-v2.md).

**Bezug:** `LH-FA-17`, `LH-QA-05`, `LH-RB-01`, [ADR-0001](../../adr/0001-implementierungssprache-go.md), [ADR-0011](../../adr/0011-versionierter-adapter-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-174` *Begriff*, Nr. 7 und 8 · `LH-RB-01.a` (die Ausnahme vom `501`) · `SPEC-170` Nr. 3 (ein Funktionsimport ist dem URL-Leser ein Set-Name, unverändert) und Einleitung (Ports und Domain-Modell, §6) · `SPEC-171` Nr. 4 und 8 · `SPEC-125` Nr. 11 (Sicht auf das Modell) · `SPEC-195`, `SPEC-196` Nr. 2 (Prüfung des Sets im Modell) · `SPEC-199` (Bedingung der Codes) · `LH-FA-17.a` (keine Vermischung von V2 und V4).
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie
(Baseline-Regelwerk `grundlagen-referenz-richtung.md`
§Referenz-Richtung (SDP), `grundlagen-source-precedence.md` §ID-Schema als Klammer).

**Verantwortlich:** — (bis zur Priorisierung).

**Autor:** pt9912 (Planner; Schnitt nach der Entscheidung zu Nr. 51 der [offenen Entscheidungen](../offene-entscheidungen.md)). **Datum:** 2026-12-01.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Ein `GET` oder `HEAD` auf den Namen eines Funktionsimports eines als V2 deklarierten Service im Modus `mock` ergibt den expliziten Kompatibilitätsfehler statt „nicht gefunden“ (`LH-FA-17` Negative).

**Entscheidung** (Nr. 51 der [offenen Entscheidungen](../offene-entscheidungen.md), 2026-12-01): beheben, nicht als Grenze führen. Getroffen hat sie der Orchestrator nach seiner Empfehlung in Anwendung der Genehmigung des Users („deine Empfehlungen sind genehmigt“) und dem User gemeldet.

**Befund** (am Code und an der Spezifikation gelesen; die Antwort `404` `ODR-E6008` führt der Zweig von [slice-v2-rundlauf](../in-progress/slice-v2-rundlauf.md) als *Stand* von `SPEC-174` Nr. 7): ein Aufruf eines Funktionsimports mit `GET` oder `HEAD` ist `404` mit `ODR-E6008` und kein Kompatibilitätsfehler. Der V2-Leser meldet `FunctionImport` als Fund `konstrukt`, das Modell führt keine Namen dafür, und der Mock-Dienst verwirft den Validierungsbericht. Am Binary hat der Fall keinen Fänger: der Referenzdienst V2 führt keinen Funktionsimport. Die *Stand*-Sätze und der Handbuch-Satz liegen im Zweig des Gebers und kommen mit dessen Merge nach `main`.

**Übernimmt** (Geber [slice-v2-rundlauf](../in-progress/slice-v2-rundlauf.md), `AGENTS.md` §3.13; sein §6 *Funktionsimport gegen `LH-FA-17` Negative* nennt die Umsetzung als eigenen Slice):

1. Der Kompatibilitätsfehler für den Funktionsimport in `csdlv2`, Modell und Mock-Dienst; auf welchem Weg die Namen den Dienst erreichen, entscheidet der Architect (§6).
2. Das akzeptierte Negativ *Funktionsimport eines V2-Dienstes im Mock* seiner Zusatztabelle: der Referenzdienst V2 führt künftig einen Funktionsimport, und der Rundlauf belegt die Antwort.
3. In der Spezifikation: der *Stand* in `SPEC-174` Nr. 7, der Funktionsimport in der Aufzählung unter *Begriff* („Keinen Kompatibilitätsfehler ergeben …“) und die „Ausnahme vom `501`“ in `LH-RB-01.a` entfallen.
4. Der Handbuch-Satz, ein Funktionsimport sei `ODR-E6008` (`404`).

**Nachzug beim Merge** (Integrationsschritt): die Zeile in §6 von `slice-v2-rundlauf` steht dort mit Ausgang *offen*; er erhält den Ausgang *entschieden* (Nr. 51) mit diesem Slice.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Funktionsimporte ausführen — außerhalb des dokumentierten V2-Umfangs (`LH-FA-17`). Der eine Funktionsimport, der ausgeführt werden soll, ist `upsert`: [slice-v2-upsert](slice-v2-upsert.md).
- Andere Methoden als `GET` und `HEAD` — ein V2-Service weist sie heute vor jedem Zugriff auf das Modell mit `ODR-E6006` (Ursache `methode`, `SPEC-174` Nr. 3 und 4) ab, schon ein Kompatibilitätsfehler. Ab dem Schreiben über V2 gilt die Sendung an [slice-v2-mutationen](slice-v2-mutationen.md) (dort §1 und DoD).
- Funktionsimporte eines Service der Version `4.0` — Änderungen am Verhalten des V4-Pfads sind Out-of-Scope der Welle; ob dort eine Lücke besteht, ist die Frage in §6.
- Der URL-Leser (`urlparserv2`) — er kennt das Modell nicht; ein Funktionsimport bleibt ihm ein Set-Name (`SPEC-170` Nr. 3).
- Die Form des Fehlerobjekts — [slice-v2-fehlerobjekt](slice-v2-fehlerobjekt.md).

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

- [ ] Namen der Funktionsimporte (`LH-FA-17`): der Mock-Dienst erfährt auf dem Weg nach der Entscheidung des Architect, welche Namen das `$metadata` eines V2-Service als Funktionsimport führt; der Fund `konstrukt` bleibt, ein heute lesbares Dokument bleibt lesbar, und für die Version `4.0` entsteht keine neue Wirkung. Je Zusage eine rote Mutation (`AGENTS.md` §3.10, §3.15, §3.17).
- [ ] Antwort am Mock und am Binary (`LH-FA-17` Negative, `LH-QA-05`): `GET` und `HEAD` auf einen Funktionsimport, in jeder Form der Ressource, die der Vertrag nennt, ergeben `501` mit dem Code des Vertrags und keine Antwort aus dem Bestand; ein Name, den das Dokument weder als Entity-Set noch als Funktionsimport führt, bleibt `404` `ODR-E6008`; der Referenzdienst V2 führt einen Funktionsimport, `tests/integration/v2_rundlauf_test.go` belegt beides, und die Tests von `welle-mock` laufen unverändert grün (`LH-FA-17.a`).
- [ ] Doku: die Spezifikation nach §1 Punkt 3 samt dem neuen Fall in `SPEC-174`, der Handbuch-Satz nennt die gelieferte Antwort (ohne Kennung der Planung); `make handbuch-check` und `make katalog-check` grün.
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
| `spec/spezifikation.md` | update | Architect: Weg der Namen, Code, Randformen; die Stellen nach §1 Punkt 3 (`LH-FA-17`) |
| `src/hexagon/model/service_model.go` | update, soweit der Architect das Modell als Weg wählt | Namen der Funktionsimporte in der Sicht auf das Modell (`LH-FA-17`) |
| `src/adapters/driven/odata/csdlv2/` (`elemente.go`, `aufloesen.go`, `dokument.go`) | update | Namen lesen, Fund `konstrukt` bleibt (`LH-FA-17`) |
| `src/hexagon/services/mock/lesen.go` | update | ein Name, der Funktionsimport ist, ergibt den Kompatibilitätsfehler statt `ODR-E6008`, ohne Verzweigung nach der Version (`SPEC-175` Nr. 3) |
| Tests der berührten Pakete, Fälle des Lesers unter `src/hexagon/ports/outbound/outboundtest/` | neu / update | Happy, Boundary, Negative (`LH-FA-17` Negative); Version `4.0` unverändert |
| `tests/integration/v2_referenzdienst_test.go`, `v2_rundlauf_test.go` | update | Funktionsimport im `$metadata` des Referenzdienstes, Fall am Binary |
| `docs/user/benutzerhandbuch.md` | update | Satz zum Funktionsimport; zählt nicht in die Größenmarke (`SPEC-128` Nr. 3 m) |

**Leser des geänderten Verhaltens** (gesucht am 2026-12-01 nach `ODR-E6008`, `FunctionImport` und `Funktionsimport` unter `src/`, `tests/`, `spec/`, `harness/vertraege/` und `docs/user/`, auf `main` und im Zweig `slice-v2-rundlauf`, Stand `43e4afde`; der Planner sucht beim Start neu):

- unter `tests/integration/` (im Zweig): `v2_rundlauf_test.go`, `TestV2UnbekanntesSet` (sein Kommentar nennt den Funktionsimport als unbekanntes Set);
- unter `src/hexagon/ports/outbound/outboundtest/`: `metadata_codec_v2_funde.go` und `metadata_codec_funde.go` (Fund `konstrukt` für `FunctionImport`, beide Versionen);
- `src/adapters/driven/odata/urlparserv2/`: `pfad.go` (Kommentar) und `pfad_test.go` (`TestFunktionsimport`); beide Aussagen bleiben wahr;
- `spec/spezifikation.md` (im Zweig): `SPEC-170` Nr. 3, `SPEC-174` *Begriff* und Nr. 7, `LH-RB-01.a`;
- `docs/user/benutzerhandbuch.md` (im Zweig): der Satz zu den Antworten mit anderem Code;
- unter `harness/vertraege/` und `tests/e2e/`: kein Treffer zum Funktionsimport.

Die Tabelle *Zusage · Fänger* (`AGENTS.md` §3.15) steht hier vor dem ersten Code-Commit (§4).

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`open` → `next` → `in-progress`): [slice-v2-rundlauf](../in-progress/slice-v2-rundlauf.md) liegt in `done/` und ist nach `main` gemergt (damit liegen der Referenzdienst V2, der Rundlauf, das Kapitel zu V2 und die *Stand*-Sätze auf `main`).

**Reihenfolge:** nach [slice-v2-adresse-schluessel](slice-v2-adresse-schluessel.md), vor [slice-v2-fehlerobjekt](slice-v2-fehlerobjekt.md). Alle drei ändern `tests/integration/v2_rundlauf_test.go`, das Kapitel zu V2 und `spec/spezifikation.md`, und dieser Slice und das Fehlerobjekt beide `src/hexagon/services/mock/`; nicht zwei zugleich in getrennten Zweigen. Der Code beginnt, wenn der Vorgänger in `done/` und gemergt ist; die Arbeit des Architect darf davor laufen. Der Fix der Adresse geht vor, weil sein Vertrag entschieden ist; dieser folgt vor dem Fehlerobjekt, weil er ein nicht erfülltes Kriterium schließt und das Fehlerobjekt seinen Fall dann in seiner Menge hat. Ist ein Vorgänger blockiert, tauscht der Planner die Reihenfolge im Drift-Log der [Roadmap](../in-progress/roadmap.md).

**Weitere gemeinsame Dateien** (der Planner prüft beim Start): `src/hexagon/model/service_model.go` mit [slice-expand-bausteine](slice-expand-bausteine.md), `src/hexagon/services/mock/` mit [slice-expand-ausfuehrung](slice-expand-ausfuehrung.md) und [slice-batch-changesets](slice-batch-changesets.md).

**Vor dem ersten Code-Commit:** die Entscheidung des Architect zum Weg der Namen (mit der Frage zu [ADR-0011](../../adr/0011-versionierter-adapter-fuer-odata-v2.md), §6), der Vertrag samt Raster und Tabelle (`AGENTS.md` §3.12, §3.15, §3.16), dann die Größenmarke samt Block (Planner, `SPEC-128` Nr. 1). Die Marke fehlt bis dahin mit Absicht.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): nur vor dem Code und nur über der Schnittgrenze (`SPEC-128` Nr. 1).
- `in-progress` → `open` (blockiert): eine Randform ohne Ort, die der Architect nicht im laufenden Slice entscheiden kann, oder der Weg der Namen verlangt eine neue ADR, die nicht `Accepted` ist.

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

- **Weg der Namen und das Domain-Modell:** [ADR-0011](../../adr/0011-versionierter-adapter-fuer-odata-v2.md) sagt, die Ports und das Domain-Modell blieben, wie sie sind, und nennt Funktionsimporte als nicht im Umfang; `SPEC-170` (Einleitung) und `welle-odata-v2` §1 sagen dasselbe zum Modell. Namen im Modell sind ein neues Element dafür. Weg (a): das Modell führt die Namen (Rahmen der Entscheidung zu Nr. 51); eine `Accepted`-ADR wird nicht überschrieben, ob eine Folge-ADR nötig ist, ist zu entscheiden. Weg (b), vom Planner am Code gelesen: `ParseMetadata` liefert den Namen schon im Validierungsbericht (Fund `konstrukt` mit Ort `<Container>/<Name>`), ohne Änderung an Port und Modell; der V4-Leser meldet `FunctionImport` aber ebenso, und der Dienst verzweigt nie nach der Version (`SPEC-175` Nr. 3) — **Ausgang:** offen; Adresse: Architect, vor dem Code.
- **Code der Antwort:** **Vorschlag** des Planners: `ODR-E6001`, weil erst gegen das Modell entscheidbar (`SPEC-174` *Begriff* und Nr. 8); `ODR-E6006` verlangte eine neue Ursache — **Ausgang:** offen; Adresse: Architect.
- **Randformen** (`AGENTS.md` §3.12, §3.16): das Raster schreibt der Architect vor dem ersten Code-Commit. Operationen: Metadaten lesen, Name auflösen (`GET`, `HEAD`), Fehler zählen und Span. Argumentarten: `FunctionImport` ohne, mit leerem oder ungültigem Namen; derselbe Name zweimal; Name gleich dem eines Entity-Sets; `m:HttpMethod` `POST` bei `GET`; `/Name`, `/Name()`, `/Name(1)`, `/Name/$count`, mit eigenen Parametern, mit Systemoptionen; andere Schreibweise des Namens; Rang gegen fehlenden Workspace, fehlende oder ungültige Metadaten und Coverage; Abbruch, Wiederholung, mehrere Services — **Ausgang:** offen; Adresse: Architect.
- **`/Name()` und eigene Parameter:** was der URL-Leser mit leeren Klammern an einem Funktionsimport tut, hat der Planner nicht geprüft; endet er vor dem Modell mit `400`, bleibt das Kriterium für diese Form unerfüllt — **Ausgang:** offen; Adresse: Architect (Raster).
- **Funktionsimport an Version `4.0`** (an Spezifikation und Code gelesen, nicht gemessen): `LH-RB-01.a` sagt, alles außerhalb liefere `501`; ein Funktionsimport als erstes Segment ist am Mock der Version `4.0` nach dem Code dieselbe Suche eines Sets, also `404`. Dieser Slice ändert das nicht. Ist es eine Lücke, nimmt der Planner sie als Frage in die [offenen Entscheidungen](../offene-entscheidungen.md) auf — **Ausgang:** offen; Adresse: Architect.
- **`upsert` ist ein Funktionsimport:** die Abweisung darf die Ausführung von `POST` auf `upsert` nicht vorwegnehmen; die Sendungen stehen in [slice-v2-upsert](slice-v2-upsert.md) und [slice-v2-mutationen](slice-v2-mutationen.md) (jeweils §1 und DoD) — **Ausgang:** offen.
- **Referenzdienst und Rundlauf ziehen mit:** ein Funktionsimport im `$metadata` ändert die Bytes des Dokuments und den Bericht des Imports, die der Rundlauf prüft (`BEO-REPO/ausgabeformat-wechsel-zieht-tests-ausserhalb-des-blocks-mit`) — **Ausgang:** offen.
- **Handbuch und Vertrag nach der Änderung** (`BEO-REPO/berichtigung-erreicht-nicht-jede-stelle`): jede Stelle, die den Funktionsimport als unbekanntes Set oder als Ausnahme führt, zieht im selben Commit nach; der Plan von `slice-v2-rundlauf` bleibt als Zeitdokument stehen — **Ausgang:** offen.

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

**Vorgelagert — offene Beobachtungen sichten:** Register bei der Anlage gesichtet (2026-12-01; Zähler: die Dateien unter `evidence/`; der Planner sichtet beim Start neu). Einschlägig: `BEO-REPO/vertrag-sagt-mehr-zu-als-ein-gate-prueft` (99×, verkörpert) und `BEO-REPO/universalaussage-im-vertrag-ungeprueft` (20×, verkörpert) für „in jeder Form der Ressource“; `BEO-REPO/berichtigung-erreicht-nicht-jede-stelle` (69×, verkörpert) für *Stand*, Ausnahme und Handbuch; `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (7×, offen); `BEO-REPO/ausgabeformat-wechsel-zieht-tests-ausserhalb-des-blocks-mit` (5×, verkörpert) für die Leser in §3; `BEO-REPO/fixture-gleicht-dem-wert-der-mutation` (18×, verkörpert) für die Erwartungen am Binary. Kein offener Eintrag verlangt vor diesem Slice einen eigenen Slice.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
