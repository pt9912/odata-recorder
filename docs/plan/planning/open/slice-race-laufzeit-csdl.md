# Slice slice-race-laufzeit-csdl: Abstand zur Race-Zeitgrenze des V4-Metadaten-Pakets

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** ohne Welle. Die DoD beobachtet die Abhilfe vollständig; die CI-Paketzeilen liest der Integrationsschritt nach `SPEC-122` Nr. 5.

**Bezug:** `LH-QA-06`, `LH-RB-03`, `LH-FA-16` (Metadaten und Beziehungs-Angaben), [ADR-0007](../../adr/0007-race-detektor-im-gate.md), `BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze`.

**Berührte Spec-Stellen:** `SPEC-122` Nr. 5/11 (Paketschnitt und Speicherwächter) · `SPEC-217` Nr. 5 c (Messform) · `SPEC-125` (V4-Metadatenvertrag) · `SPEC-264` Nr. 2 (Navigationen) · `SPEC-039` Nr. 2 (Schichtgrenzen). Die Spec nennt diesen Slice nie.

**Verantwortlich:** —

**Autor:** pt9912 (Planner). **Datum:** 2026-12-23.

---

## 1. Ziel und Abgrenzung


Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** `src/adapters/driven/odata/csdl` und die Pakete seiner aufgeteilten Testmengen besitzen unter dem Detektor Abstand zur Planermarke von 450 s; alle Fälle, Wiederholungen und Orakel des V4-Metadatenvertrags bleiben erhalten.

**Übernimmt** aus dem [CI-Lauf 51262483037](https://github.com/pt9912/odata-recorder/actions/runs/51262483037/attempts/1), Attempt 1, Job 158347638495 auf `be4ee7d4276567f2d3d440e6d69651e9692cc070`, den tatsächlichen Planner-Befund `src/adapters/driven/odata/csdl` 506,796 s (grün, 56,796 s über 450 s und 93,204 s unter 600 s), Logzeile vom 23.12.2026 06:46:39,5639109 UTC in der frischen Stufe `race`, die an der Modell-Paketgrenze rot endete. Gemessene Zeile des Runners, gelesen vom Planner. Der lokale Vollgate-Lauf auf derselben SHA war grün und meldete für `csdl` 294,996 s (`/tmp/odata-main-gates-be4ee7d4.log`, SHA256 `671f745b44fd7d18454e7340908565c8f06aedd79e78ed52249021c9dcd717ab`). Die beiden Einzelmessungen in verschiedenen Umgebungen belegen keine Laufzeitänderung durch Code. Der harte Modell-Befund geht an [`slice-race-laufzeit-beziehungen`](../in-progress/slice-race-laufzeit-beziehungen.md), der Mock-Befund an [`slice-race-laufzeit-mock-paging`](../open/slice-race-laufzeit-mock-paging.md). Der vorliegende Slice übernimmt allein das V4-CSDL-Paket und die vollständige Fangweite.

**Übernimmt auch die Wiederholungsmessung:** [CI-Lauf 51262483037 Attempt 2](https://github.com/pt9912/odata-recorder/actions/runs/51262483037/attempts/2), Job 158370916155, dieselbe SHA `be4ee7d4`, 23.12.2026 07:29:13,1561616 UTC, `csdl` erneut `ok` 505,975 s (55,975 s über 450 s und 94,025 s unter 600 s). Die Race-Stufe insgesamt endete erneut an der Modell-Paketzeitgrenze rot. Die selbständige Abhilfe beider CSDL-Paketbefunde und vollständige Fangweite sind in der DoD übernommen. Die Einzelmessungen liefern keinen Laufzeitvergleich durch Code.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Anhebung von `-timeout` oder des Speicherwächters (512 MiB), weniger Fälle/Zerlegungen/Wiederholungen, ein ausgenommenes Paket, Änderungen an GATE_CHECKS oder Runner — `SPEC-122` Nr. 5/11 trägt die Grenzen; kein Gate-Verzicht.
- Produktcode, neue Produkt-Exporte/Testnaht, Änderung der Leser- oder Modellregeln — die vorhandenen Verträge `SPEC-125`, `SPEC-264` und ihre Fangweite sind Bestand.
- V2-Metadatensuite (`csdlv2`) und andere Pakete — der CI-Befund betrifft den V4-Leser `csdl`; der V2-Leser und seine Suite bleiben vollständig. Gemeinsame Helfer oder die Speicherwächterfunktion dürfen nur unter nachgewiesener Bestandserhaltung geändert werden.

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

- [ ] **Abstand:** Abhilfe der beiden gemeldeten CSDL-Paketbefunde. Drei frische Vorproben der Form `SPEC-217` Nr. 5 c (4 CPUs, 4 GiB, alle Pakete, ohne Netz und ohne schreibbaren Mount) zeigen `csdl` und seine Test-Unterpakete unter 450 s. Baseline und Endmessungen nennen Zeiten je Paket und je Test/Zeile, Stand, Messenden und Last vor/nach jedem Lauf. Den Runner-Abstand belegt der Integrationsschritt anhand eines später autorisierten CI-Laufs.
- [ ] **Fangweite:** die 45 Zeilen/Mengen des heutigen `MetadataCodecVertrag` führen je alle Bestandselemente, das Orakel, die Zählungen, Prüfungen, Wiederholungen und Goroutinen mit und ohne Detektor. Die vollständige Namens-/Ergebnismenge nach `SPEC-122` Nr. 11 h ist gleich, bei Teilung nach Nr. 11 j ist je alter/neuer Testname die Menge und je Menge eine kausale Rotmutation belegt. Keine neue SKIP-Form; übrige Tests bleiben gleich.
- [ ] **Speicher und Last:** der 512-MiB-Speicherwächter prüft jede ausgeführte Gruppe in ihrem Prozess, die Meldung nennt die laufende Zeile. Alte Speicher- und Zeit-Fänger bleiben vollständig, Zeit-Fänger auch unter Last der neu abgeteilten Pakete grün. Falls der Wächter oder die Suite-Aufteilung geändert wird, sind deren Einschluss-, Zuordnungs- und Funktionszusagen kausal rot gefangen; V2-Vertragsprobe ohne Verlust.
- [ ] `make gates` grün; `test` und `test-race` frisch, Cache-Zustand übriger Stufen benannt.
- [ ] Review und unabhängige Verifikation durchgeführt, Reports unter `docs/reviews/` liegen vor (`AGENTS.md` §6, kein Self-Review).
- [ ] Doku-/Vertragsnachzug zu tatsächlich umgezogenen Pfaden, Suite-Zusagen oder Namens-/Mengenaufteilung, falls betroffen.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register (`../observations/`) fortgeschrieben. Belegdateien erzeugen den Zähler.
- [ ] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [ ] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen — nächste Wellen-Closure.

## 3. Plan (vor Code)


Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8,
nicht die Antwort: Pfad-Berührung ist nicht hinreichend, und eine
Aussagen-Berührung steht hier gar nicht.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/adapters/driven/odata/csdl/leser_test.go` | Kandidat für Teilung von `TestVertrag` an unabhängigen Mengen | ruft heute genau einmal `outboundtest.MetadataCodecVertrag(t, func() outbound.MetadataCodec { return csdl.New() })`. `TestLeserOhneZustand` und die vorhandene Port-Typzusicherung bleiben. |
| `src/hexagon/ports/outbound/outboundtest/metadata_codec_vertrag.go` | Kandidat für Gruppierung vorhandener Zeilen nach gemessener Zeit | eine gemeinsame Tabelle/Orakel und dieselbe `CodecNeu`; `speicherwaechter` mit 512 MiB pro tatsächlich laufender Gruppe. Das Hilfspaket `outboundtest` besteht bereits und steht in Nr. 11 d. |
| `src/adapters/driven/odata/csdl/` Test-Unterpaket(e) | nach Messung benannte konkrete Ziele | einzelne Testfunktion je unabhängiger Zeilengruppe nach `SPEC-122` Nr. 11 j. Die neuen Testpakete fahren dieselbe Suite über `./...` und importieren den vorhandenen Adapter. |
| `src/hexagon/ports/outbound/outboundtest/metadata_codec_*.go`, `src/adapters/driven/odata/csdl/funktionsimport_test.go` | bestehende Fälle und Hilfen bleiben | keine Änderung des Orakels, der Fälle oder Wiederholungen; gemeinsame Helfer und V2-Aufrufer erhalten. |

**Konkrete Leseprobe am Stand `be4ee7d4`:** die V4-Suite `MetadataCodecVertrag` enthält genau 45 Zeilen: A1–A5, B1–B6, C1–C2, D1–D10, E1–E3, F1–F4/F6, G1–G5, H1, I1–I3 und fünf Navigation-Zeilen (`NavigationPartner`, `NavigationBedingungen`, `NavigationBedingungenGrenze`, `NavigationBedingungenBericht`, `NavigationGleichzeitig`). Sie hält die `CodecNeu`-Funktion und die jeweils aktuelle Meldungszeile im Wächter; die Zeilen laufen nacheinander mit ihrer eigenen Testfunktion. Die A-Nav-Raster einschließlich F-1-Fix und A12 behalten alle Fälle an beiden Navigationsarten und ihre gemeinsam verwendeten Leser. V2 nutzt einen eigenen Einstieg `MetadataCodecV2Vertrag` im bestehenden Hilfspaket.

**Messung vor Code:** gepinntes Race-Image, Docker-only, Rechner-Sperre und begrenzte Container/Builder nach `harness/README.md`. `go test -race -count=1 -trimpath -buildvcs=false -json` ermittelt die Zeiten je Test/Untertest und in der Form `SPEC-217` Nr. 5 c die Paketzeiten. Vor/nach Namens-/Ergebnismenge gemäß Nr. 11 h aus `go test -count=1 -json ./src/adapters/driven/odata/csdl/...`. Falls eine Zeitdifferenz als Gewinn oder Verlust beansprucht wird, mehrere vergleichbare Läufe je Seite, Last vor/nach und Unterschied über Streuung (`AGENTS.md` §3.10). Der gemeldete 506,796-s-Befund entscheidet den Auftrag; die späteren Messungen bestimmen den kleinsten Abschnitt.

**Paketschnitt nach Nr. 11 j:** erst aus der Messung bestimmt der Planner/Architect unabhängige Gruppen, Kandidaten sind die vollständigen Zeilen der Suite. Keine Teilung einer Zeile, solange ganze Zeilen den Abstand herstellen. Je Gruppe eigene Testfunktion und eigener Speicherwächter, einmalige bestehende Orakel und Hilfen, kein neuer Test-Export. Alle 45 Namen werden einmal mit ihrer Gruppe und allen unveränderten Elementen belegt; Benennung der alten und neuen Top-Level-Tests, alle übrigen Namen gleich. Der Wächter bleibt bei 512 MiB und überwacht jede Gruppe; keine neue Parallelität innerhalb der Zeilen. Die gemeinsame Funktion des Wächters wird von V2 weiter genutzt. Falls eine einzelne Zeile allein knapp ist, prüft der Architect vor Code, ob ihre unabhängigen Mengen Nr. 11 j erfüllen; andernfalls Rückgabe an Planner/Architect (§4). Bei nötigem Datei-Umzug reiner Move-Commit und unmittelbarer Folgecommit mit dem, was ihn wieder baubar macht (`AGENTS.md` §3.3).

**Fänger:** je tatsächlich umgezogener oder geteilter Menge eine kausale Mutation der getragenen Zusage; einschließlich vorhandener A12-Wirkungs-/Race-Fänger, der in A bestätigten F-1-Klasse und des vollständigen bestehenden Verstoß-/Speicher-Rasters. Kontrolle der Zuordnung jeder Zeile genau einmal, der Wächterausführung je Gruppe und der Fehlmeldung mit dem laufenden Namen; falls diese Kopplung geändert wird, müssen Entfernen eines Wächteraufrufs und Verfälschen des Namens aus dem benannten Grund rot sein. Quelltext-/relative Pfade und Treibernamen nach Nr. 11 e/g beim Start erneut suchen, tatsächliche gelesene Menge durch Mutation belegen. Die eingebetteten `testdata`-Fixtures bleiben an `outboundtest`. Kein neues Hilfspaket vorgesehen. Die Entscheidung zur tatsächlichen Randform und Gruppierung steht vor Code in §3/6; der Planner setzt die Marke oder begründet die Geltungsgrenze nach `SPEC-128` Nr. 1/2 auf der Startbasis.

## 4. Trigger


Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): Nach der vom User bestimmten Pause erfolgt eine ausdrücklich autorisierte reguläre Priorisierung; die Closure laufender Slices löst keinen Start aus. Der vollständige fachliche Geber A liegt in `done/` und ist aufgenommen. Der Planner prüft den tatsächlich aufgenommenen V4-/V2-Stand und die Kollisionen insbesondere weiterer Metadaten-/W8-Arbeit gegen die tatsächliche Pfadhülle. Architect bestätigt die unabhängigen Zeilengruppen und die unveränderte Wächter-/Orakelzusage, Planner setzt vor Code die Größenmarke oder begründet die Geltungsgrenze. Kein Block im offenen Plan.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` wenn die gemessenen Zeilenzeiten einen anderen eigenständig lieferbaren Paketschnitt verlangen oder die Schnittgrenze nach `SPEC-128` Nr. 1 vor Code überschritten wird. Planner legt Pfade/Teil fest.
- `in-progress` → `open` bei einer benötigten, durch `SPEC-122` Nr. 11 unentschiedenen Mengenaufteilung, Wächter-Randform oder kollidierender Arbeit; Adresse Architect/Planner (§6).

## 5. Closure-Trigger


Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

DoD vollständig, `make gates` grün, unabhängiger Review und Verifikation ohne offenes HIGH/MEDIUM, Closure-Notiz mit Lerneintrag in §7.

## 6. Risiken und offene Punkte


Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- Der Paketzeitabstand schwankt mit Maschine und Last — **Ausgang:** offen; tatsächliche Vorproben und CI-Lesung nach Nr. 5, Adresse Planner bei erneuter Überschreitung der 450-s-Marke.
- Die Suite-Teilung könnte Fälle, Zeilen-Zuordnung, Speicherwächter oder V2-Bestandsverhalten verlieren — **Ausgang:** offen, Adresse Implementer/Architect. Vollständiges Inventar, Mutation je Menge, Wächter-/Fänger-/V2-Nachweis (§3).
- Eine Zeile könnte allein einen Großteil der Paketzeit tragen oder geteilter Prozesszustand eine Teilung verbieten — **Ausgang:** offen, Adresse Architect/Planner. Baseline-Messung, echte unabhängige Mengen nach Nr. 11 j und konkrete Rückführung §4.
- Akzeptiertes Negativ aus `SPEC-122` Nr. 11 i: mögliche Rennen zwischen nachlaufenden Goroutinen und abgeteilten Testprozessen — **Ausgang:** offen bis zur tatsächlichen Teilung. Die gemeinsam verwendeten Leser und alle Zugriffe einer zugesagten Parallelklasse bleiben im selben Testprozess.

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

Wird bei Closure ausgefüllt.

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

**Vorgelagert — Sub-Area-Wahl prüfen:** allein der Default `*` aus `harness/conventions.md`; eine feinere Sub-Area ist nicht deklariert.

**Vorgelagert — offene Beobachtungen sichten:** am 23.12. auf `be4ee7d4` gesichtet; `BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze` (9 Belege) ist der tatsächliche Anlass, der CI-Log-Abgleich hält den neuen Befund. `BEO-REPO/fanger-endet-an-der-speichergrenze-des-containers` (2×), `BEO-REPO/anpassung-eines-bestehenden-tests-lockert-seinen-faenger` (6×), `BEO-REPO/rate-ohne-detektor-schwankt-mit-der-last` (15×) und `BEO-REPO/gate-lauf-stufen-aus-dem-schicht-cache` (23×) tragen die Wächter-, Fänger- und Messnachweise. Zähler und tatsächliche Treffer beim Start neu sichten.

Alle berührten Sub-Areas GF.
