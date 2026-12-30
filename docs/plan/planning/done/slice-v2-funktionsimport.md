# Slice slice-v2-funktionsimport: Ein Funktionsimport eines V2-Service ergibt im Mock den expliziten Kompatibilitätsfehler (Fix eines nicht erfüllten Kriteriums)

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-odata-v2](welle-odata-v2.md).

**Bezug:** `LH-FA-17`, `LH-QA-05`, `LH-RB-01`, [ADR-0001](../../adr/0001-implementierungssprache-go.md), [ADR-0011](../../adr/README.md)

**Berührte Spec-Stellen:** `SPEC-174` *Begriff*, Nr. 7 und 8 · `LH-RB-01.a` (die Ausnahme vom `501`) · `SPEC-170` Nr. 3 (ein Funktionsimport ist dem URL-Leser ein Set-Name, unverändert) und Einleitung (Ports und Domain-Modell, unverändert) · `SPEC-171` Nr. 4 und 9 · `SPEC-125` (Typ des Berichts) · `SPEC-196` Nr. 2 (Prüfung des Sets im Modell) · `SPEC-022`, `SPEC-199` (Bedingung der Codes) · `LH-FA-17.a` (keine Vermischung von V2 und V4).
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie
(Baseline-Regelwerk `grundlagen-referenz-richtung.md`
§Referenz-Richtung (SDP), `grundlagen-source-precedence.md` §ID-Schema als Klammer).

**Verantwortlich:** pt9912 (Zweig slice-v2-funktionsimport).

**Autor:** pt9912 (Planner; Schnitt nach der Entscheidung zu Nr. 51 der [offenen Entscheidungen](../README.md#frühere-liste-offener-entscheidungen)). **Datum:** 2026-12-01.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Ein `GET` oder `HEAD` auf den Namen eines Funktionsimports eines als V2 deklarierten Service im Modus `mock` ergibt den expliziten Kompatibilitätsfehler statt „nicht gefunden“ (`LH-FA-17` Negative).

**Entscheidung** (Nr. 51 der [offenen Entscheidungen](../README.md#frühere-liste-offener-entscheidungen), 2026-12-01): beheben, nicht als Grenze führen. Getroffen hat sie der Orchestrator nach seiner Empfehlung in Anwendung der Genehmigung des Users („deine Empfehlungen sind genehmigt“) und dem User gemeldet.

**Befund** (am Code und an der Spezifikation gelesen; die Antwort `404` `ODR-E6008` führt `SPEC-174` Nr. 7 als *Stand*, geliefert mit [slice-v2-rundlauf](../done/slice-v2-rundlauf.md)): ein Aufruf eines Funktionsimports mit `GET` oder `HEAD` ist `404` mit `ODR-E6008` und kein Kompatibilitätsfehler. Der V2-Leser meldet `FunctionImport` als Fund `konstrukt`, das Modell führt keine Namen dafür, und der Mock-Dienst verwirft den Validierungsbericht. Am Binary hat der Fall keinen Fänger: der Referenzdienst V2 führt keinen Funktionsimport. Die *Stand*-Sätze stehen in der Spezifikation, der Handbuch-Satz im Kapitel zu V2.

**Übernimmt** (Geber [slice-v2-rundlauf](../done/slice-v2-rundlauf.md), `AGENTS.md` §3.13; sein §6 *Funktionsimport gegen `LH-FA-17` Negative* nennt die Umsetzung als eigenen Slice):

1. Der Kompatibilitätsfehler für den Funktionsimport in `csdlv2` und Mock-Dienst; die Namen erreichen den Dienst über den Validierungsbericht (`SPEC-171` Nr. 9, `SPEC-174` Nr. 7; §6, entschieden), das Domain-Modell der Sicht bleibt.
2. Das akzeptierte Negativ *Funktionsimport eines V2-Dienstes im Mock* seiner Zusatztabelle: der Referenzdienst V2 führt künftig einen Funktionsimport, und der Rundlauf belegt die Antwort.
3. In der Spezifikation: die *Stand*-Sätze in `SPEC-174` Nr. 7 und `SPEC-171` Nr. 9 und die befristete „Ausnahme vom `501`“ in `LH-RB-01.a` entfallen (den Vertrag selbst und die Aufzählung unter *Begriff* hat der Architect vor dem Code geschrieben).
4. Der Handbuch-Satz, ein Funktionsimport sei `ODR-E6008` (`404`).

**Herkunft in §6 des Gebers:** die Zeilen zum Funktionsimport in §6 von [slice-v2-rundlauf](../done/slice-v2-rundlauf.md) tragen den Ausgang *eingetreten* mit diesem Slice (Nr. 51).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Funktionsimporte ausführen — außerhalb des dokumentierten V2-Umfangs (`LH-FA-17`). Der eine Funktionsimport, der ausgeführt werden soll, ist `upsert`: [slice-v2-upsert](../open/slice-v2-upsert.md).
- Andere Methoden als `GET` und `HEAD` — ein V2-Service weist sie heute vor jedem Zugriff auf das Modell mit `ODR-E6006` (Ursache `methode`, `SPEC-174` Nr. 3 und 4) ab, schon ein Kompatibilitätsfehler. Ab dem Schreiben über V2 gilt die Sendung an [slice-v2-mutationen](../in-progress/slice-v2-mutationen.md) (dort §1 und DoD).
- Funktionsimporte eines Service der Version `4.0` — Änderungen am Verhalten des V4-Pfads sind Out-of-Scope der Welle; ob dort eine Lücke besteht, ist die Frage in §6.
- Der URL-Leser (`urlparserv2`) — er kennt das Modell nicht; ein Funktionsimport bleibt ihm ein Set-Name (`SPEC-170` Nr. 3).
- Die Form des Fehlerobjekts — [slice-v2-fehlerobjekt](../done/slice-v2-fehlerobjekt.md).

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

- [x] Namen der Funktionsimporte (`LH-FA-17`): der Mock-Dienst erfährt auf dem Weg nach der Entscheidung des Architect, welche Namen das `$metadata` eines V2-Service als Funktionsimport führt; der Fund `konstrukt` bleibt, ein heute lesbares Dokument bleibt lesbar, und für die Version `4.0` entsteht keine neue Wirkung. Je Zusage eine rote Mutation (`AGENTS.md` §3.10, §3.15, §3.17).
- [x] Antwort am Mock und am Binary (`LH-FA-17` Negative, `LH-QA-05`): `GET` und `HEAD` auf einen Funktionsimport, in jeder Form der Ressource, die der Vertrag nennt, ergeben `501` mit dem Code des Vertrags und keine Antwort aus dem Bestand; ein Name, den das Dokument weder als Entity-Set noch als Funktionsimport führt, bleibt `404` `ODR-E6008`; der Referenzdienst V2 führt einen Funktionsimport, `tests/integration/v2_rundlauf_test.go` belegt beides, und die Tests von `welle-mock` laufen unverändert grün (`LH-FA-17.a`).
- [x] Doku: die Spezifikation nach §1 Punkt 3 samt dem neuen Fall in `SPEC-174`, der Handbuch-Satz nennt die gelieferte Antwort (ohne Kennung der Planung); `make handbuch-check` und `make katalog-check` grün.
- [x] `make gates` grün.
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register (`../observations/`) fortgeschrieben — neues Verzeichnis `BEO-<KUERZEL>/<slug>/` oder eine weitere Datei in dessen `evidence/`; **kein Zaehler wird gesetzt**, er folgt aus den Dateien. Keine Beobachtung angefallen ist ebenfalls eine Antwort und wird in §7 notiert.
- [x] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [x] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen — im Repo **ohne** Wellen-Betrieb hier geprüft, im Repo **mit** Wellen von der nächsten Welle-Closure (auch für Slices ohne Wellen-Zugehörigkeit).

## 3. Plan (vor Code)

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8,
nicht die Antwort: Pfad-Berührung ist nicht hinreichend, und eine
Aussagen-Berührung steht hier gar nicht.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `spec/spezifikation.md` | update | der Vertrag steht (Architect); der Implementer entfernt die *Stand*-Sätze nach §1 Punkt 3 (`LH-FA-17`) |
| `src/hexagon/model/metadaten.go` | update | Feld `Funktionsimporte` am Validierungsbericht (`SPEC-171` Nr. 9); `service_model.go` und die Ports bleiben |
| `src/adapters/driven/odata/csdlv2/` (`elemente.go`, `dokument.go`, `aufloesen.go`) | update | Namen sammeln, Fund `konstrukt` bleibt (`LH-FA-17`) |
| `src/hexagon/services/mock/lesen.go`, `schreiben.go` | update | `ladeModell` gibt den Bericht weiter (in `schreiben.go` verworfen); ein Funktionsimport ergibt `ODR-E6001` statt `ODR-E6008`, ohne Verzweigung nach der Version (`SPEC-175` Nr. 3) |
| `csdlv2/funktionsimport_test.go`, `csdl/funktionsimport_test.go`, `services/mock/funktionsimport_test.go`, `services/mock/fakes_test.go` | neu / update | Zeilen Z1 bis Z8; der Fake des Metadatenlesers trägt den Bericht |
| `src/hexagon/ports/outbound/outboundtest/metadata_codec_vertrag.go` | update | die Vertragshilfe prüft bei jedem Fehler jedes Feld des Berichts, nicht allein `Funde` (Review F-1) |
| `tests/integration/v2_referenzdienst_test.go`, `v2_rundlauf_test.go` | update | Funktionsimport im `$metadata` des Referenzdienstes, Fall am Binary |
| `docs/user/benutzerhandbuch.md` | update | Satz zum Funktionsimport; zählt nicht in die Größenmarke (`SPEC-128` Nr. 3 m) |

**Leser des geänderten Verhaltens** (gesucht am 2026-12-01 nach `ODR-E6008`, `FunctionImport` und `Funktionsimport` unter `src/`, `tests/`, `spec/`, `harness/vertraege/` und `docs/user/`, auf `main` und im Zweig `slice-v2-rundlauf`, Stand `43e4afde`; der Planner sucht beim Start neu):

- unter `tests/integration/` (im Zweig): `v2_rundlauf_test.go`, `TestV2UnbekanntesSet` (sein Kommentar nennt den Funktionsimport als unbekanntes Set);
- unter `src/hexagon/ports/outbound/outboundtest/`: `metadata_codec_v2_funde.go` und `metadata_codec_funde.go` (Fund `konstrukt` für `FunctionImport`, beide Versionen);
- `src/adapters/driven/odata/urlparserv2/`: `pfad.go` (Kommentar) und `pfad_test.go` (`TestFunktionsimport`); beide Aussagen bleiben wahr;
- `spec/spezifikation.md` (im Zweig): `SPEC-170` Nr. 3, `SPEC-174` *Begriff* und Nr. 7, `LH-RB-01.a`;
- `docs/user/benutzerhandbuch.md` (im Zweig): der Satz zu den Antworten mit anderem Code;
- unter `harness/vertraege/` und `tests/e2e/`: kein Treffer zum Funktionsimport.

**Neu gesucht beim Start** (Planner, 2026-12-01, `main` `8be23490`, nach denselben Termen und nach `ValidierungsBericht`; gelesen, nicht ausgeführt): zum Funktionsimport dieselben Stellen wie oben. Den Bericht lesen außerhalb des Blocks `src/hexagon/services/baselineimport/` (`importer.go` übernimmt allein `Funde`, das neue Feld ändert den Bericht des Imports nicht) und der Vertragstest unter `src/hexagon/ports/outbound/outboundtest/` (`metadata_codec_vertrag.go`); ob einer seiner Fälle das neue Feld sieht, zeigt `make test` beim Implementer. Die übrigen Treffer zu `ODR-E6008` betreffen Sets und Entities ohne Funktionsimport.

**Zusage · Fänger** (`AGENTS.md` §3.15; Architect, 2026-12-01).

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| Z1 | Der V2-Leser führt den Namen jedes `FunctionImport` im Container in der Folge des Dokuments, in jedem der drei Namensräume von CSDL, mit und ohne `m:HttpMethod` | `csdlv2/funktionsimport_test.go`, Schleife über die drei Namensräume, je mehrere Elemente vor und hinter einem `EntitySet` | nur der erste Name; nur ein Namensraum | andere |
| Z2 | Nicht geführt: ohne Namen, mit leerem Namen, Element eines fremden Namensraums, `FunctionImport` außerhalb des Containers (Kind von `Schema`, `EntityType`, `EntitySet`), andere Kinder des Containers; ohne Element ist das Feld leer | `csdlv2/funktionsimport_test.go`, Fall je Element der Menge | jedes Element mit diesem lokalen Namen wird geführt | andere |
| Z3 | Gültigkeit, Modell und Funde bleiben: ohne Namen, doppelt und gleich einem Entity-Set bleibt das Dokument lesbar, je Vorkommen ein Fund `konstrukt` | `csdlv2/funktionsimport_test.go`; die Fälle des Bestands unter `outboundtest/` unverändert | fehlender Name wird `struktur`; der Fund entfällt | andere |
| Z4 | Der Leser der Version `4.0` füllt das Feld nie | `csdl/funktionsimport_test.go`: Dokument mit `FunctionImport` und `ActionImport` | der V4-Leser füllt das Feld | andere |
| Z5 | Mock: `GET` und `HEAD` auf `/Name`, `/Name(1)`, `/Name/$count`, mit eigenem Parameter und mit `$top`, sind `ODR-E6001` (501); weder Coverage noch Entities werden gelesen, der Zustand bleibt | `services/mock/funktionsimport_test.go`, Schleife über Methode und Form; die Fakes zählen | Prüfung nur in einer der drei Arten; Prüfung hinter der Coverage; `ODR-E6008` | andere |
| Z6 | Ein Name, der weder Set noch Funktionsimport ist, auch in anderer Schreibweise, bleibt `ODR-E6008` | ebenda | jeder Fehlschlag wird `ODR-E6001`; Vergleich ohne Schreibweise | andere |
| Z7 | Ein Entity-Set gleichen Namens geht vor | ebenda | Funktionsimport wird zuerst geprüft | andere |
| Z8 | Rang wie beim unbekannten Set: Fehler der URL, der Methode, des Workspace und der Metadaten gehen vor; ein leeres Feld (Version `4.0`) lässt `ODR-E6008` | ebenda | die Prüfung rückt vor das Laden des Modells | andere |
| Z9 | Am Binary: der Referenzdienst V2 führt einen Funktionsimport mit `m:HttpMethod`; `GET` und `HEAD` in den Formen von Z5 sind `501` `ODR-E6001`, `/Name()` ist `501` `ODR-E6006`, ein unbekannter Name `404` `ODR-E6008`, der Zustand bleibt | `tests/integration/v2_rundlauf_test.go`; `TestV2UnbekanntesSet` nimmt einen anderen Namen als den des Funktionsimports (heute `TopProducts`) | der V2-Leser führt keine Namen | andere |
| Z10 | Bei jedem Fehler ist jedes Feld des Berichts der Nullwert (`SPEC-125`, `SPEC-171` Nr. 9; Review F-1) | `csdlv2/funktionsimport_test.go`, Dokumente mit Funktionsimport und Fund je Rückweg des Lesers; `csdl/funktionsimport_test.go` für den Rückweg „Kontext nach dem Lesen“ der Version `4.0` (Verifikation V-2); `outboundtest/` prüft in beiden Verträgen alle Felder | ein Rückweg liefert einen Teilbericht | andere |
| N1 | Akzeptiertes Negativ: ein Funktionsimport eines Service der Version `4.0` mit Parametern bleibt `404` `ODR-E6008`. Grund: die Welle ändert das Verhalten von `4.0` nicht (§6, offene Frage). Maß: 1 von 2 Versionen | Z4, Z8 und `services/mock/funktionsimport_test.go` `TestFunktionsimportVersionVierBleibt` (Bericht mit Fund `konstrukt` `FunctionImport` und leerem Feld lässt `ODR-E6008`; Art 3 × Methode 2) halten den Zustand fest; Verifikation V-1 | der Dienst liest die Namen auch aus den Funden | andere |

**Zusage · Mutation · roter Test** (`AGENTS.md` §3.10; Implementer, 2026-12-01). Alle Mutationen sind Klasse `andere`, Rate gibt es keine. Gefahren mit `tools/harness/mutationslauf.sh` (ein Container, 4 GiB, 4 CPU, ohne Netz): 34 Mutationen, 34 `rot` am genannten Test, keine `rot-paket`, `gruen`, `uebersetzungsfehler` oder `abbruch` (155 s).

| Zusage | Mutation | roter Test |
|---|---|---|
| Z1 | nur der erste Name; nur der Namensraum 2008/09; nur ohne `m:HttpMethod`; das Feld steht nicht im Bericht | `TestFunktionsimportNamen` (Schema 3 × Element 3 = 9) |
| Z2 | auch `edmx`; auch fremder Namensraum; auch außerhalb des Containers; auch leerer Name; jedes Kind des Containers; auch `Name` mit Namensraum | `TestFunktionsimportNichtGefuehrt` (22 Fälle je allein und mit Zeuge) |
| Z3 | ohne Name ist `struktur`; der Fund entfällt; Doppelte zusammengefasst; Name getrimmt; nur gültige Form geführt | `TestFunktionsimportWirkungslos` |
| Z4 | der V4-Leser füllt das Feld | `TestFunktionsimportBleibtLeer` |
| Z5 | je eine der drei Arten ausgenommen; nur der erste Name; hinter die Coverage; liest Entities; `ODR-E6008`; Name im Span; `HEAD` anders | `TestFunktionsimportAbgewiesen` (Methode 2 × Name 2 × Art 3 × Query 5 × strikt 2 = 120) |
| Z6 | jeder Fehlschlag `ODR-E6001`; ohne Schreibweise; Anfang genügt; getrimmt | `TestFunktionsimportAndererName` (Name 9 × Art 3 = 27) |
| Z7 | der Funktionsimport wird zuerst geprüft | `TestFunktionsimportSetGehtVor` (6) |
| Z8 | Abweisung vor dem Laden des Service (an einem festen Namen, denn die Prüfung braucht den Bericht, den erst das Laden liefert); der Bericht wird über Aufrufe gemerkt | `TestFunktionsimportRang` (Verstoß 9 × Art 3 = 27), `TestFunktionsimportJeAufruf` |
| Z9 | der V2-Leser führt keine Namen; der Mock antwortet `ODR-E6008` | `TestV2Funktionsimport` (3 Formen × 3 Querys, dazu `/TopProducts()`, `/TopProducts(1.5f)`, `/TopProducts(abc)` und eine andere Schreibweise, je `GET` und `HEAD`) |

**Fix-Runde nach dem Review** (Implementer, 2026-12-01). F-1, Menge: jedes Feld des Berichts (2: `Funde`, `Funktionsimporte`) bei jedem Fehler; Achse Rückweg des V2-Lesers mit gelesenen Daten (3: Lesen, Kontextende danach, Auflösen). `TestFunktionsimportBeiFehler` führt 14 Fehlerfälle über diese Rückwege. Mutationsbilanz: 6 Mutationen, 6 `rot` am genannten Test. F-2: der Handbuch-Satz nennt die Formen einzeln, am Binary belegt (Z9). F-4 nicht umgesetzt: die Bedingung „allein unter `Schema`“ besteht vor diesem Slice, der Report verlangt keine Aktion.

| Zusage | Mutation | roter Test |
|---|---|---|
| Z10 | der Rückweg des Auflösens, des Lesens oder nach dem Kontextende trägt die gelesenen `Funktionsimporte` | `TestFunktionsimportBeiFehler` (je eine Mutation, 3) |
| Z10 | ein Fehlerweg trägt einen erfundenen Eintrag in `Funktionsimporte` (V2 Auflösen und Lesen, V4 Auflösen) | `TestVertrag` in `csdlv2` und `csdl` (3) |

**Auflagen der Verifikation** (Implementer, 2026-12-01). V-1: `TestFunktionsimportVersionVierBleibt` (Art 3 × Methode 2 = 6) trägt N1; die Mutation 15 der Verifikation (der Dienst liest die Namen auch aus den Funden) ist rot. V-2: `TestFunktionsimportKontextNachDemLesen` führt den Rückweg „Kontext nach dem Lesen“ des V4-Lesers. Mutationsbilanz: 4 Mutationen, 4 `rot` am genannten Test. V-3 und V-4 sind vermerkt, ohne Aktion des Implementers.

| Zusage | Mutation | roter Test |
|---|---|---|
| N1 | der Dienst liest die Namen auch aus den Funden (für jeden Namen; für einen Namen allein) | `TestFunktionsimportVersionVierBleibt` (2) |
| Z10 | der V4-Leser trägt nach dem Kontextende einen Teilbericht (`Funktionsimporte`; `Funde`) | `TestFunktionsimportKontextNachDemLesen` (2) |

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`open` → `next` → `in-progress`): [slice-v2-rundlauf](../done/slice-v2-rundlauf.md) liegt in `done/` und ist nach `main` gemergt (damit liegen der Referenzdienst V2, der Rundlauf, das Kapitel zu V2 und die *Stand*-Sätze auf `main`). **Eingetreten** (2026-12-01, Merge `7a5dc585`). Worktree `/Development/odata-recorder-wt-v2fi`, Zweig `slice-v2-funktionsimport`.

**Reihenfolge:** neben [slice-v2-adresse-schluessel](../done/slice-v2-adresse-schluessel.md), vor [slice-v2-fehlerobjekt](../done/slice-v2-fehlerobjekt.md). Geändert gegenüber „nach dem Fix der Adresse“ (Planner, 2026-12-01, Drift-Log der [Roadmap](../in-progress/roadmap.md)). Grund, geprüft an `git diff main...slice-v2-adresse-schluessel` (Stand `730921af`, Produktcode committet, im Review): der Produktcode ist disjunkt (dort allein `src/adapters/driven/odata/jsoncodecv2/`, hier `model/metadaten.go`, `csdlv2/` und `services/mock/`), und die gemeinsamen Dateien ändern beide an verschiedenen Stellen: `tests/integration/v2_rundlauf_test.go` (dort der Test zur Adresse, hier der zum unbekannten Set und ein neuer Fall), das Kapitel zu V2 (dort der Absatz zu `__metadata.uri`, hier der Satz zu den Antworten mit anderem Code), `spec/spezifikation.md` (dort `SPEC-172`, hier `SPEC-171`, `SPEC-174`, `LH-RB-01.a`; beide können eine Zeile in der Änderungs-Tabelle anlegen, beim Merge bleiben beide). Wer zuerst gemergt ist, gilt; der andere nimmt `main` vor dem Handoff auf und fährt `make gates` neu (Übergangsregeln Nr. 5). Das Fehlerobjekt läuft seit seinem Start (Planner, 2026-12-01) neben diesem Slice, nicht nach ihm: der Produktcode ist disjunkt, und die Aufrufstelle von `v2Fehlerobjekt` in `TestV2Funktionsimport` gehört zu seiner Menge; der zweite Zweig nimmt `main` mit dem ersten vor dem Handoff auf (§4 von [slice-v2-fehlerobjekt](../done/slice-v2-fehlerobjekt.md)).

**Weitere gemeinsame Dateien** (beim Start geprüft, 2026-12-01): [slice-expand-ausfuehrung](../open/slice-expand-ausfuehrung.md) und [slice-batch-changesets](../open/slice-batch-changesets.md) (`src/hexagon/services/mock/`) liegen in `open/`. [slice-redaction-http10](../done/slice-redaction-http10.md) (`git diff main...slice-redaction-http10`, im Review) hat keine Quell- oder Testdatei mit dem Block gemeinsam; Handbuch und Spezifikation ändern beide.

**Vor dem ersten Code-Commit:** Weg der Namen, Vertrag, Raster und Tabelle liegen (Architect, 2026-12-01); `basis`, `schaetzung` und `marke` stehen im Block (Planner, 2026-12-01).

**Größenmarke** (Teil des Architect):

```groessenmarke
pfad: src/hexagon/model/metadaten.go
pfad: src/adapters/driven/odata/csdlv2/elemente.go
pfad: src/adapters/driven/odata/csdlv2/dokument.go
pfad: src/adapters/driven/odata/csdlv2/aufloesen.go
pfad: src/adapters/driven/odata/csdlv2/funktionsimport_test.go
pfad: src/adapters/driven/odata/csdl/funktionsimport_test.go
pfad: src/hexagon/ports/outbound/outboundtest/metadata_codec_vertrag.go
pfad: src/hexagon/services/mock/lesen.go
pfad: src/hexagon/services/mock/schreiben.go
pfad: src/hexagon/services/mock/funktionsimport_test.go
pfad: src/hexagon/services/mock/fakes_test.go
pfad: tests/integration/v2_referenzdienst_test.go
pfad: tests/integration/v2_rundlauf_test.go
produktcode: 50
fakes: 0
basis: 8be23490
schaetzung: 850
marke: 1200
```

Marke beim Start gesetzt (Planner, 2026-12-01, `AGENTS.md` §3.14, `SPEC-128` Nr. 1): 10 Zeilen `andere`, keine `nebenläufig`, `produktcode` 50, `fakes` 0 ergeben *S* = 850 und *M* = 1200; keine Schnittfrage. Metrik: Summe aus Einfügungen und Löschungen von `git diff --numstat 8be23490..<letzter Commit des Slice>` über die Pfade des Blocks, Tests eingeschlossen. Nimmt der Zweig `main` mit dem Fix der Adresse auf, zählt die Messung dessen Zeilen in `v2_rundlauf_test.go` mit (Stand `730921af`: 27; `SPEC-128` Nr. 4 g); die Notiz zur Messung nennt sie getrennt. Kein Teil ist für einen Schnitt beim Handoff benannt.

**Messung** (Implementer, 2026-12-01, nach den Auflagen der Verifikation): 698 Zeilen (`git diff --numstat 8be23490..e3bc086c` über die Pfade des Blocks), unter der Marke 1200. Der Block führt seit der Fix-Runde die Vertragshilfe (4 Zeilen). `main` (Merge `b8ac0c64`) trägt den Fix der Adresse nicht, die Zahl enthält keine fremden Zeilen.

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

- **Weg der Namen und das Domain-Modell:** [ADR-0011](../../adr/README.md) sagt, die Ports und das Domain-Modell blieben, wie sie sind, und nennt Funktionsimporte als nicht im Umfang; `SPEC-170` (Einleitung) und `welle-odata-v2` §1 sagen dasselbe zum Modell. Namen im Modell sind ein neues Element dafür. Weg (a): das Modell führt die Namen (Rahmen der Entscheidung zu Nr. 51); eine `Accepted`-ADR wird nicht überschrieben, ob eine Folge-ADR nötig ist, ist zu entscheiden. Weg (b), vom Planner am Code gelesen: `ParseMetadata` liefert den Namen schon im Validierungsbericht (Fund `konstrukt` mit Ort `<Container>/<Name>`), ohne Änderung an Port und Modell; der V4-Leser meldet `FunctionImport` aber ebenso, und der Dienst verzweigt nie nach der Version (`SPEC-175` Nr. 3). **Entschieden** (Architect, 2026-12-01): ein eigenes Feld `Funktionsimporte` am Validierungsbericht, das allein der V2-Leser füllt (`SPEC-171` Nr. 9). **Keine Folge-ADR:** die Entscheidung gilt unverändert; Ports (Signaturen) und Domain-Modell (`SPEC-002`) bleiben, der Funktionsimport liegt außerhalb des Umfangs und erscheint, wie dort angenommen, als Fund oder Kompatibilitätsfehler, und der Re-Evaluierungs-Trigger (neues Element des Domain-Modells für ein Konstrukt im Umfang) greift nicht. Weg (a) verworfen: neues Element des Modells ohne Not. Weg (b) verworfen: er änderte den V4-Service — **Ausgang:** entfallen (Review, *Negativbefunde* `src/hexagon/model/`: kein Widerspruch zur ADR; Verifikation, *Plan gegen Code*: ein Feld am Bericht, keine Verzweigung nach der Version).
- **Code der Antwort:** entschieden `ODR-E6001` (`SPEC-174` Nr. 7): erst gegen das Modell entscheidbar, keine neue Ursache — **Ausgang:** entfallen (Z5 mit 120 Fällen; Probe der Verifikation am gebauten Binary: jede Form `501` `ODR-E6001`).
- **Randformen** (`AGENTS.md` §3.12, §3.16): das Raster schreibt der Architect vor dem ersten Code-Commit. Operationen: Metadaten lesen, Name auflösen (`GET`, `HEAD`), Fehler zählen und Span. Argumentarten: `FunctionImport` ohne, mit leerem oder ungültigem Namen; derselbe Name zweimal; Name gleich dem eines Entity-Sets; `m:HttpMethod` `POST` bei `GET`; `/Name`, `/Name()`, `/Name(1)`, `/Name/$count`, mit eigenen Parametern, mit Systemoptionen; andere Schreibweise des Namens; Rang gegen fehlenden Workspace, fehlende oder ungültige Metadaten und Coverage; Abbruch, Wiederholung, mehrere Services — **Ausgang:** entfallen (Raster unten vor dem Code entschieden, Fänger Z1 bis Z10; keine Prüfrunde fand eine im Code entschiedene Zelle; eine Probe mit mehreren Services ist nicht gefahren, Verifikation *Grenzen*).
- **`/Name()` und eigene Parameter:** am Code gelesen (Architect, 2026-12-01): `/Name()` endet im URL-Leser als Kompatibilitätsfehler (`ODR-E6006`, `501`, nie `400`; `SPEC-161` Nr. 4), eigene Parameter ohne `$` hält er in `Sonstige` fest (`SPEC-173` Nr. 4) und die Suche des Sets wird erreicht. Kein Eingriff in `urlparserv2` — **Ausgang:** entfallen (Z9; Probe der Verifikation: `Top()` `501` `ODR-E6006`, eigene Parameter `501` `ODR-E6001`; `urlparserv2` unverändert).
- **Funktionsimport an Version `4.0`** (an Spezifikation und Code gelesen, nicht gemessen): `LH-RB-01.a` sagt, alles außerhalb liefere `501`; ein Funktionsimport als erstes Segment ist am Mock der Version `4.0` nach dem Code dieselbe Suche eines Sets, also `404`. Dieser Slice ändert das nicht. Gelesen (Architect, 2026-12-01): `/Name()`, die Aufrufform eines Funktionsimports von `4.0` ohne Parameter, ist schon `501` (`ODR-E6001`, `SPEC-161` Nr. 4); allein der Aufruf mit Parametern in der Klammer und der ohne Klammer sind `404`. **Frage an den User**, nicht blockierend: soll das auch für `4.0` ein `501` werden? **Empfehlung:** nein, nicht in dieser Welle (sie ändert `4.0` nicht, die Antwort ist ausdrücklich und erscheint nicht als unterstützt); wer es will, lässt den V4-Leser dasselbe Feld füllen, ein eigener kleiner Slice — **Ausgang:** weiter offen; Adresse: der User ([offene Entscheidungen](../observations/BEO-REPO/funktionsimport-am-mock-der-version-4-0-ergibt-404-statt-501/observation.md) Nr. 54). Bis dahin hält N1 den Zustand fest, mit Fänger im Dienst (`TestFunktionsimportVersionVierBleibt`, Verifikation V-1).
- **`upsert` ist ein Funktionsimport:** die Abweisung darf die Ausführung von `POST` auf `upsert` nicht vorwegnehmen; die Sendungen stehen in [slice-v2-upsert](../open/slice-v2-upsert.md) und [slice-v2-mutationen](../in-progress/slice-v2-mutationen.md) (jeweils §1 und DoD) — **Ausgang:** entfallen (Probe der Verifikation: jede andere Methode an `upsert` ist `501` `ODR-E6006` vor der Prüfung des Namens; beide Nehmer führen die Sendung in §1).
- **Referenzdienst und Rundlauf ziehen mit:** ein Funktionsimport im `$metadata` ändert die Bytes des Dokuments und den Bericht des Imports, die der Rundlauf prüft (`BEO-REPO/ausgabeformat-wechsel-zieht-tests-ausserhalb-des-blocks-mit`) — **Ausgang:** entfallen (`v2_referenzdienst_test.go` und `v2_rundlauf_test.go` liegen im Block, `make gates` grün; Bericht und `metadata_hash` des Imports vorher und nachher gleich bis auf die Kennungen).
- **Handbuch und Vertrag nach der Änderung** (`BEO-REPO/berichtigung-erreicht-nicht-jede-stelle`): jede Stelle, die den Funktionsimport als unbekanntes Set oder als Ausnahme führt, zieht im selben Commit nach; der Plan von `slice-v2-rundlauf` bleibt als Zeitdokument stehen — **Ausgang:** eingetreten: der Handbuch-Satz sagte mehr zu als das Verhalten (Review F-2, in `c0e1fca8` berichtigt, Probe der Verifikation trägt ihn); `SPEC-174` *Begriff* und `SPEC-170` Nr. 3 nennen für `ODR-E6001` Nr. 7 nicht (Review F-3, Verifikation V-4), weiter getragen von der Zeile *Code-Klammer* unten.
- **Parallel zum Fix der Adresse** (§4, *Reihenfolge*): dessen Review kann dort weitere Änderungen auslösen, auch an den gemeinsamen Dateien; im Paket `tests/integration` tragen die Hilfen dort das Präfix `adr`, bei [slice-redaction-http10](../done/slice-redaction-http10.md) `proto`, die Hilfen dieses Slice ein anderes. `TestV2AdresseFolgt` des anderen Zweigs liest den Referenzdienst V2, den dieser Slice um einen Funktionsimport ergänzt; die Summe beider belegt erst `make gates` nach dem zweiten Merge — **Ausgang:** weiter offen; Adresse: Planner (Integrationsschritt). Der Fix der Adresse ist auf `main` gemergt; bei der Closure ist `main` `e48f8583` aufgenommen (Konflikt allein in der Änderungs-Tabelle der Spezifikation, beide Zeilen bleiben). `make gates` auf dem Merge ist nicht gefahren.
- **Mock-Lesepfad im Abnahme-Lasttest** (Planner, Closure): der Slice ändert `services/mock/lesen.go`, den Lesepfad, den der Lasttest `abnahme` nach `LH-QA-01.a` gemessen hat ([Beleg der Erstabnahme](../beleg-erstabnahme.md)). Ein Merge nach `main` vor der Entscheidung über `Accepted` änderte den gemessenen Stand — **Ausgang:** weiter offen; Adresse: der User (Merge vor oder nach der Entscheidung über `Accepted`). Bis dahin bleibt der Zweig ungemergt.

- **Code-Klammer in `LH-RB-01.a`** (Implementer, 2026-12-01): mit dem Entfall der befristeten Ausnahme nannte der Satz davor für einen V2-Service `ODR-E6006` „außer den Fällen von `SPEC-174` Nr. 8“, womit er dem Funktionsimport `ODR-E6006` zuschrieb; er nennt jetzt „Nr. 7 und 8“. Keine neue Entscheidung (der Code steht in `SPEC-174` Nr. 7), aber über §1 Punkt 3 hinaus. Der Reviewer hält die Änderung für richtig und nötig (Report `2026-12-01-slice-v2-funktionsimport-review`, F-3) — **Ausgang:** weiter offen; Adresse: Architect (Bestätigung, dazu Verifikation V-4: `SPEC-174` *Begriff* und `SPEC-170` Nr. 3 nennen Nr. 7 nicht; die Aussage bleibt wahr).

**Raster** (`AGENTS.md` §3.16; Architect, 2026-12-01).

| Operation | fehlender oder leerer Wert | unbekannter oder fremder Wert | Doppelt oder gleich einem Set | Abbruch | Wiederholung |
|---|---|---|---|---|---|
| Metadaten lesen (V2) | ohne `Name`, leer: nicht geführt, lesbar (`SPEC-171` Nr. 9) | fremder Namensraum, außerhalb des Containers: nicht geführt (`SPEC-171` Nr. 9); ungültige Form des Namens: geführt, trifft keine URL (`SPEC-161` Nr. 4) | geführt wie im Dokument (`SPEC-171` Nr. 9) | `SPEC-171` Nr. 1 | `SPEC-171` Nr. 1 |
| Metadaten lesen (V4) | gilt nicht: das Feld bleibt leer (`SPEC-171` Nr. 9) | ebenso | ebenso | `SPEC-125` Nr. 1, unverändert | `SPEC-125` Nr. 14 |
| Name auflösen (`GET`, `HEAD`) | `/Name()`: `SPEC-174` Nr. 7 | andere Schreibweise: `ODR-E6008` (`SPEC-196` Nr. 2); andere Methode: `SPEC-174` Nr. 3; `m:HttpMethod` ohne Wirkung (Nr. 7) | das Set geht vor (`SPEC-174` Nr. 7) | Kontext wie `SPEC-195` Nr. 10 | `SPEC-195` Nr. 12; je Service sein Dokument (`SPEC-175` Nr. 6) |
| Fehler zählen und Span | gilt nicht: kein neuer Wert | Span behält den Platzhalter (`SPEC-290` Nr. 4 a) | gilt nicht | `SPEC-109` Nr. 6 | gilt nicht: je Request wie jeder Fehler |

| Zusatz | Entscheidung | Fänger |
|---|---|---|
| Rang gegen URL, Methode, Workspace, Metadaten, Coverage | Stelle der Suche des Sets (`SPEC-196` Nr. 2) | Z5, Z8 |
| ungültige Option neben dem Funktionsimport (`$expand`, `$top=x`) | der URL-Leser geht vor (`SPEC-174` Nr. 4) | Z8 |
| Modus | allein `mock`; `record` und `replay` kennen den Fall nicht (`SPEC-170` Nr. 6), `hybrid` startet nicht (`SPEC-175` Nr. 5) | Z9 für `mock` |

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

**Closure** (Planner, 2026-12-01, Zweig `slice-v2-funktionsimport`; geprüfter Code-Stand `e3bc086c`, danach allein der Plan in `4dec9c1e`; bei der Closure `main` `e48f8583` aufgenommen, Konflikt allein in der Änderungs-Tabelle der Spezifikation). Geliefert (`LH-FA-17` Negative, `LH-QA-05`, `LH-RB-01`):

- `GET` und `HEAD` auf einen Funktionsimport eines V2-Service sind im Mock `501` `ODR-E6001` statt `404` `ODR-E6008`, in jeder Form von `SPEC-174` Nr. 7; das Set gleichen Namens geht vor, ein unbekannter Name bleibt `ODR-E6008`, die Version `4.0` ist unverändert (N1);
- die Namen erreichen den Dienst über das Feld `Funktionsimporte` am Validierungsbericht, das allein der V2-Leser füllt; Modell, Ports und Fund `konstrukt` bleiben;
- der Referenzdienst V2 führt einen Funktionsimport, der Rundlauf belegt die Antwort am Binary; *Stand*-Sätze und die Ausnahme in `LH-RB-01.a` entfallen, der Handbuch-Satz nennt die gelieferte Antwort.

**Prüfrunden** (je einmal):

- Review `2026-12-01-slice-v2-funktionsimport-review` (Stand `dcd88e14`): 0 HIGH, 1 MEDIUM (F-1, Nullbericht für das neue Feld ohne Fänger), 1 LOW (F-2, Handbuch-Satz breiter als das Verhalten), 2 INFO. F-1 und F-2 in `c0e1fca8` geschlossen.
- Verifikation `2026-12-01-slice-v2-funktionsimport-verifikation` (Stand `ac15f190`): F-1 und F-2 in der Klasse geschlossen, kein Fehler am Verhalten; V-1 (MEDIUM, „`4.0` unverändert“ ohne Fänger im Dienst), V-2 (LOW, Rückweg „Kontext nach dem Lesen“ des V4-Lesers), V-3 und V-4 (INFO).
- **Die Auflagen V-1 und V-2 sind in `e3bc086c` umgesetzt** (§3, *Auflagen der Verifikation*: 4 Mutationen, 4 rot, darunter die Mutation 15 der Verifikation). **Diese Fix-Runde hat keine Prüfrunde gesehen**; §5 (*ohne offenes MEDIUM*) gilt für V-1 allein durch den Bericht des Implementers und die Mutationen in §3.
- V-3 (Hinweis `Tabelle ergibt 930, Schätzung 850`): nach `SPEC-128` Nr. 5 c im Code ein Hinweis, kein Befund; die Marke bleibt, die Messpunkt-Zeile unten trägt *S* aus der Tabelle. Erledigt vom Planner. V-4 bleibt beim Architect (§6, *Code-Klammer*).

**Gates:** `make gates` grün am Stand `e3bc086c` (Stempel `.harness/state/`); welche Stufen frisch liefen, nennt der Stempel nicht, die Verifikation fuhr `test` und `race` frisch auf `ac15f190`. Für die Closure sind `make docs-check` und `make zeichen-check` gefahren. Nicht gefahren: `make gates` auf dem Merge von `main` und den Commits der Closure, `make groessenmarke`, `make gegenproben`; ein CI-Lauf liegt nicht vor.

**Größe** (`SPEC-128` Nr. 9; von Hand, `make groessenmarke` nicht gefahren): `Messpunkt slice-v2-funktionsimport: zeilen=11 nebenlaeufig=0 fakes=0 produktcode=50 schaetzung=930 marke=1200 messung=698` (Stand `Ende`, `git diff --numstat 8be23490..4dec9c1e` über die 13 Pfade des Blocks, ohne fremde Zeilen); Produktcode von Hand 55 (erwartet 50). Ende ÷ *S* = 698 ÷ 930 = 0,75; Auslastung 698 ÷ 1200 = 0,58: zwischen 0,45 und 1,00, keine Meldung an den Architect.

**Abweichung zu §5:** *ohne offenes MEDIUM* ist für V-1 nicht durch eine Prüfrunde belegt (oben); `make gates` deckt den Merge von `main` nicht.

**Lerneintrag** (`modul-05-planning-harness.md` §Closure- und Lerneintrag-Regeln; keine Regel ist verkörpert, darum kein Anker):

- Neuer Sensor (`LH-FA-17`, `LH-QA-05`): die Vertragshilfe `outboundtest/metadata_codec_vertrag.go` prüft bei jedem Fehler jedes Feld des Validierungsberichts, nicht allein `Funde`; ein künftiges Feld am Bericht ist damit an beiden Lesern gefangen.
- Gezählt, nicht verkörpert: Eine Zusage „die andere Version bleibt unverändert“ braucht eine Fixture, die den Weg trägt, den der Plan verworfen hat (hier den Fund `FunctionImport` bei leerem Feld); ohne ihn bleibt die verworfene Alternative als Mutation grün (V-1).

**Register:** je eine Datei `evidence/slice-v2-funktionsimport.md` in `BEO-REPO/universalaussage-im-vertrag-ungeprueft` (F-1), `handbuch-satz-breiter-als-das-verhalten` (F-2), `vertrag-sagt-mehr-zu-als-ein-gate-prueft` (V-1), `fix-deckt-die-genannte-mutation-nicht-die-klasse` (V-2) und `bericht-der-rolle-liegt-nicht-im-repo` (Mutationsliste des Implementers nicht nachfahrbar). Neu an der Schwelle 3x: keiner (`handbuch-satz-breiter-als-das-verhalten` steht bei 2, die übrigen lagen darüber).

**Paarungen:** Anker: kein Feld `liegt in`, nichts zu paaren. Folge-Slice: keiner neu genannt; [slice-v2-upsert](../open/slice-v2-upsert.md) und [slice-v2-mutationen](../in-progress/slice-v2-mutationen.md) führen die Sendungen aus §1 in ihrem §1. Register: jede genannte Kennung besteht als Verzeichnis mit nicht leerem `evidence/`.

**Offen für den Integrationsschritt:** **Der Merge nach `main` wartet auf die Entscheidung des Users zu `Accepted`** (§6, *Mock-Lesepfad im Abnahme-Lasttest*); danach `make gates` im Hauptbaum mit frisch ausgeführten Stufen `test` und `race`, `make groessenmarke`, `make gegenproben` samt Stempel, CI-Lauf nach einem Push auf Anweisung des Users. Offen mit Adresse: Nr. 54 beim User, *Code-Klammer* samt V-4 beim Architect.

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

**Vorgelagert — offene Beobachtungen sichten:** Register beim Start gesichtet (2026-12-01, `main` `8be23490`; Zähler: die Dateien unter `evidence/`). Einschlägig: `BEO-REPO/vertrag-sagt-mehr-zu-als-ein-gate-prueft` (102×, verkörpert) und `BEO-REPO/universalaussage-im-vertrag-ungeprueft` (20×, verkörpert) für „in jeder Form der Ressource“; `BEO-REPO/fix-deckt-die-genannte-mutation-nicht-die-klasse` (88×, verkörpert) für die Mengen in Z1, Z2 und Z5; `BEO-REPO/bedingter-blockpfad-zaehlt-fremde-zeilen` (7×) für die Messung in §4; `BEO-REPO/betriebsregel-fuer-repo-dateien-verletzt` (25×, verkörpert) für die Betriebsregel; `BEO-REPO/berichtigung-erreicht-nicht-jede-stelle` (71×, verkörpert) für *Stand*, Ausnahme und Handbuch; `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (7×, offen); `BEO-REPO/ausgabeformat-wechsel-zieht-tests-ausserhalb-des-blocks-mit` (5×, verkörpert) für die Leser in §3; `BEO-REPO/fixture-gleicht-dem-wert-der-mutation` (18×, verkörpert) für die Erwartungen am Binary. Kein offener Eintrag verlangt vor diesem Slice einen eigenen Slice.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
