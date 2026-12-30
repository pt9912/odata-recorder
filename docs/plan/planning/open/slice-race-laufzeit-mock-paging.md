# Slice slice-race-laufzeit-mock-paging: Abstand zur Race-Zeitgrenze des Mock-Pakets

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** ohne Welle. Die DoD beobachtet die Abhilfe vollständig; die CI-Paketzeilen liest der Integrationsschritt nach `SPEC-122` Nr. 5 (Baseline-Regelwerk `modul-06-roadmap.md` §Wann Arbeit eine Welle braucht).

**Bezug:** `LH-QA-06`, `LH-RB-03`, `LH-FA-17` d, [ADR-0007](../../adr/0007-race-detektor-im-gate.md), `BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze`.

**Berührte Spec-Stellen:** `SPEC-122` Nr. 5/11 (Paketschnitt; Nr. 11 d bei notwendigem neuem Hilfspaket) · `SPEC-217` Nr. 5 c (Messform) · `SPEC-039` Nr. 2 (Schichtgrenzen) · `SPEC-177` Nr. 6 a, b, e, h, j, Nr. 7 c · `SPEC-195`, `SPEC-196`, `SPEC-198`, `SPEC-290` (bestehende Mock-/Snapshot-Vertragsfänger). Die Spec nennt diesen Slice nie.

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

**Ziel:** Das Mock-Paket und die Pakete seiner aufgeteilten Tests besitzen unter dem Detektor Abstand zur Planermarke von 450 s; alle Fälle, Orakel und Fänger der gelieferten Paging-Verträge bleiben wirksam.

**Übernimmt von** [`slice-v2-paging-modi`](../done/slice-v2-paging-modi.md) (§1, §6): Abhilfe des tatsächlichen Laufzeitbefunds im Paket `src/hexagon/services/mock` nach `SPEC-122` Nr. 5. Der kombiniertes `make -k -j1 gates` auf `fb809cfbc60d232d20ab872c2027e6f72bf7b037` (Tree `8ae53ff83e4d2ea1154f543580b29896af469016`), Exit 0 um `2026-12-23T06:23:27+01:00`, kanonischer Hash und Gate-Stempel `793b35d93c6898e6bfc7a49b61a401685e1e6689ed0aab3a53af2e923a371acf`, Log `/tmp/snapshot-review-fix/vollgate-fb809cfb.log`, SHA256 `19356a5138aeb043d9dff208e4f5f1d2c568491f3e065c61c3810e89af5134a5`, Hostlast vor 11,88/9,33/11,19 und nach 7,54/12,43/14,52, Messender Implementer, vom Planner gelesen enthält die frische Race-Stufe (1191,7 s bis `pruefung race: ok`), Paketzeile `src/hexagon/services/mock` 515,929 s (Zeile 358), 65,929 s über 450 s und 84,071 s unter 600 s. Einzelmessung, keine vergleichende Laufzeitaussage. Der kombinierte Stand enthält sowohl A als auch Snapshot. Die Gesamt-Liefergrenze und alle Fänger der Snapshot-DoD bleiben beim Geber. Der Modell-Paketbefund desselben Laufs ist in [`slice-race-laufzeit-beziehungen`](../in-progress/slice-race-laufzeit-beziehungen.md) angenommen; jeder Empfänger bearbeitet sein eigenes Paket.

Zur vollständigen Fangweite gehören die geschärften Mock-Fänger der Verifikations-Fixrunde V-1–V-4 und V-6–V-8 des Gebers (§3/6): Dienstgrößen an jeder Position, Token-/Setrang, vollständige Entity-/Coverage-Orakel, alle Prüfsummenbit-/Polaritätsformen und alle S29-Erwerbs- und Kontextpaarformen. Der tatsächliche Testinventarstand beim Start umfasst diese Klassen.

**Übernimmt zusätzlich** aus dem [CI-Lauf 51262483037](https://github.com/pt9912/odata-recorder/actions/runs/51262483037/attempts/1), Attempt 1, Job 158347638495, auf `be4ee7d4276567f2d3d440e6d69651e9692cc070` den Planner-Befund der Race-Paketzeile `src/hexagon/services/mock` 517,790 s (23.12.2026 06:46:39,5700613 UTC, grün, 67,790 s über 450 und 82,210 s unter 600 s). Der lokale vollständige Lauf auf derselben SHA war grün und meldete 422,341 s für Mock, Log `/tmp/odata-main-gates-be4ee7d4.log`, SHA256 `671f745b44fd7d18454e7340908565c8f06aedd79e78ed52249021c9dcd717ab`. Diese Einzelmessungen und die zuvor angenommene kombinierte Snapshot-Messung 515,929 s belegen keinen Vergleichsgewinn/-verlust. Beide Befunde über 450 s sind Gegenstand der DoD; die vollständigen Fänger auf dem tatsächlichen Lieferstand des Snapshot-Gebers bleiben. Das harte Rot des Modells liegt bei CO-041 und dem Modell-Empfänger.

**Zweite CI-Paketzeile, angenommen:** [CI-Lauf 51262483037 Attempt 2](https://github.com/pt9912/odata-recorder/actions/runs/51262483037/attempts/2) auf derselben SHA `be4ee7d4`, Job 158370916155, 23.12.2026 07:29:13,1603962 UTC, `src/hexagon/services/mock` 520,679 s grün (70,679 s über 450 s, 79,321 s unter 600 s). Die Race-Stufe insgesamt ist erneut am Modellpaket rot. Beide CI-Versuche und der kombinierte Snapshot-Befund stehen in der DoD; die Fangweite bleibt vollständig. Es folgt daraus keine Aussage zu einem Laufzeitgewinn oder -verlust durch Code.

**Weitere lokale Messung des Snapshot-Gebers, angenommen:** `make -k -j1 gates` auf `ab4c442f35576542ce44b54a0bf9679fd0ef22c9`, Tree `f7ef542b5520041b1daed1b6a9ae29c01f24580a`, Arbeitsbaumhash vor/nach `229200105807cbb503606f853e2e9b3a32a0fa849c9faf9825438be4827484c9`, Exit 2 um `2026-12-23T08:45:57+01:00`, Log `/tmp/snapshot-verifier-fix-round/vollgate-ab4c442f.log`, SHA256 `cd46868c9ae6b5abc4de5d7aa66c6529ceb69415c32aaa3fa3b975955792604b`, Hostlast vor 27,95/22,97/19,77 und nach 20,01/27,52/29,72, Messender Implementer, vom Planner gelesen. `src/hexagon/services/mock` `ok` 597,935 s (Zeile 403), 147,935 s über der 450-s-Planermarke und 2,065 s unter der harten 600-s-Grenze. Das Gate ist allein am Modellpaket rot. Die vorhandenen 515,929 s und beide CI-Zeilen bleiben ebenfalls angenommen. Die Einzellaufwerte belegen keine Laufzeitänderung durch Code. Der ursprüngliche Snapshot-Fachvertrag und sämtliche Verifikations-Fänger bleiben vollständig.

**Übernimmt auch die lokale Messung des abschließenden Integrationsschritts**: `make -k -j1 gates` auf `main` `8278c50c4b82de40c00adea94234790cd9b0c025`, Tree `2eb7252b2b3a5cb3168fa984073922045fb640e2`, kanonischer Arbeitsbaumhash `2add2553cb743efaf4dbaa046f996673cda1e03740794407e9ce6dfbed6fca1a`, Exit 2 am 23.12.2026 09:50:07 MEZ, Log `/tmp/odata-main-gates-8278c50c.log`, SHA256 `1ed5612533581d853fa27e9266e937f1c5c0f874d526d486eed137523f9ce832`, Hostlast vor 27,92/29,03/24,97 und nach 24,35/24,42/23,88, Messender Integrationsrolle. `src/hexagon/services/mock` `ok` 595,841 s, 145,841 s über 450 s und 4,159 s unter 600 s. Der vollständige Gate-Lauf ist allein an der Modell-Paketgrenze rot; alle übrigen Gate-Sensoren grün. [Integrations-Log-Abgleich](../../../reviews/2026-12-23-main-integrationsgate-8278c50c.md). Der bestehende Paketschnitt-Auftrag umfasst auch diese Messung bei unveränderter Fangweite. Die Einzellaufwerte sind Paketbefunde nach `SPEC-122` Nr. 5/11.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Produktcode, neue Produkt-Exporte/Testnaht, Ausführung oder weitere Paging-Funktion — der vollständige Snapshot-Vertrag ist im Geber fachlich geliefert; Nr. 11 b von `SPEC-122` trägt die Grenze des Paketschnitts.
- Anhebung von `-timeout`, Ausschluss eines Pakets, andere Paketauswahl/Reihenfolge des Gates, weniger Fälle/Wiederholungen, andere Orakel, neuer Parallelitätsarm oder Entfall von bestehenden Journal-/Cleanup-Zusagen — `SPEC-122` Nr. 5 und 11 c tragen die Grenzen. Der vorhandene sichere Speicherbetrieb der Fänger ist Teil der Lieferung.
- Verschieben nach `tests/integration/` — `SPEC-039` Nr. 2 und `.a-check.yml` erlauben dort den direkten Zugriff auf `mock.New` und die verwendeten Port-/Fixtureformen nicht. Der Test bleibt unter `src/hexagon/services/mock/` in einem Test-Unterpaket.
- Änderungen an Modellpaket und dessen Fängern — dort nimmt [`slice-race-laufzeit-beziehungen`](../in-progress/slice-race-laufzeit-beziehungen.md) bereits den unabhängigen kombinierten Paketbefund an.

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

- [ ] **Abstand:** Abhilfe der gemeldeten Paketzahlen 515,929 s, 517,790 s, 520,679 s, 597,935 s und 595,841 s. Drei frische Vorproben nach `SPEC-217` Nr. 5 c (4 CPUs, 4 GiB, alle Pakete in einem Aufruf, ohne Netz und ohne schreibbaren Mount) zeigen `src/hexagon/services/mock` und seine Test-Unterpakete unter 450 s. Baseline und Endmessungen nennen Zeiten je Paket, per Test, Hostlast vor/nach, Messenden und Stand. Die Integrationsrolle liest die spätere CI-Zeile, sobald ein Push autorisiert ist; die lokale Vorprobe belegt den Runner-Abstand allein nicht.
- [ ] **Unveränderte Fangweite:** vor/nach Namen und Ergebnisse aller Tests/Untertests nach `SPEC-122` Nr. 11 h gleich, ohne neues `SKIP`; je tatsächlich umgezogenem oder geändertem Fänger eine kausale Rotmutation der ursprünglichen Zusage. Alle Snapshot-Fälle einschließlich S3/S5/S10/S15/S16, der durch Review geschärften Port-, Rang-, Fehler-, Journal-, Kontext-, Kopier- und Nebenläufigkeitsklassen sowie der Bestand von Offset/Cursor bleiben erhalten. Bei einem geteilten Test nach Nr. 11 j je Menge Nachweis von Fällen, Zählung, Orakel, Goroutinen und Mutation; keine Änderung der Prüfgrenze, Wiederholungen oder Aufrufe der Fänger.
- [ ] **Hilfen und Speicher-/Lastfestigkeit:** gemeinsame Fixture und Orakel stehen einmal; alle gelesenen Quelltextmengen bleiben erfasst. Falls ein neues Hilfspaket nötig ist, ist dessen Ort und Importverbot vor Code nach Nr. 11 d verankert und der Fänger kausal rot. Journalabschnitt-/Cleanup-/Port-/Eigentumszusagen und tatsächliche 300000-Entity-Fälle behalten ihre vollständige Form. Speicher- und Zeit-Fänger bleiben unter gleichzeitiger Paketlast grün; Ergebnisraten und Speicherpeaks sind belegt.
- [ ] `make gates` grün; `test` und `test-race` frisch, Cache-Zustand übriger Stufen benannt.
- [ ] Review und unabhängige Verifikation durchgeführt, Reports unter `docs/reviews/` liegen vor (`AGENTS.md` §6, kein Self-Review).
- [ ] Doku-/Vertragsnachzug, wenn zusätzliche Hilfen oder tatsächliche Namens-/Pfadbezüge geändert wurden.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register (`../observations/`) fortgeschrieben. Belegdateien erzeugen den Zähler.
- [ ] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [ ] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen — bei der nächsten Wellen-Closure.

## 3. Plan (vor Code)


Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8,
nicht die Antwort: Pfad-Berührung ist nicht hinreichend, und eine
Aussagen-Berührung steht hier gar nicht.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/hexagon/services/mock/paging_snapshot_test.go` | Kandidat für Abtrennen der drei vollständigen Testfunktionen mit Hilfen in eine eigene Datei | `TestSnapshotTokenNamen`, `TestSnapshotTokenOrte`, `TestSnapshotMengengrenze` (S3/S5/S10), tatsächliche große Namens-, Orts- und W-Mengen; unveränderte Rümpfe, Tests und Untertestnamen. |
| `src/hexagon/services/mock/paging_snapshot_mengen_test.go` → `src/hexagon/services/mock/pagingmengen/paging_snapshot_mengen_test.go` | Kandidat, erst Inhaltscommit im Ursprung, später reiner `git mv` | unabhängige Testfunktionen; nach Pure-Move unmittelbar eigener Folgecommit mit Paketklausel und ggf. vereinbarten Hilfennamen/relativen Pfaden. |
| `src/hexagon/services/mock/{fakes_test.go,lesen_helfer_test.go,fakes_schreiben_test.go,telemetrie_fake_test.go,blaettern_test.go}` und tatsächlich gebundene weitere Hilfen | Hülle vor Code inventarisieren | umfangreiche bestehende gemeinsame Fixture, unexportierte Felder und zusätzliche Methoden von `*umg`; eine mechanische Teilung ist erst nach vollständiger Abgrenzung zulässig. Keine zweite Fixture-/Orakelimplementierung. |
| `src/hexagon/services/mock/mocktest/`, `src/bootstrap/hilfspaket_import_test.go`, `harness/vertraege/SPEC-122-test-race.md` | bedingt, erst nach Architect-Entscheidung vor Code | ein nötiges neues Hilfspaket nimmt die einmalige gemeinsame Fixture/Hilfen auf. Nr. 11 d benennt `hexagon/services/mock/mocktest` samt Unterverzeichnissen, der Importverbot-Fänger kommt mit der tatsächlichen Pfad-/Importform. |
| `src/hexagon/services/mock/{paging_snapshot_fenster_test.go,export_test.go,konfig_test.go,schreiben_weitere_test.go,telemetrie_gleichzeitig_test.go}` | bleiben am Ursprungspaket | test-only `SnapshotGrenze` und lokale `*.go`-Quelltextleser; ggf. nach Nr. 11 e tatsächlich mitgewanderte gelesene Testbestandteile mitlesen und kausale Mutation fangen. |

**Messung vor Code:** gepinntes Race-Image, Docker-only, Rechner-Sperre und begrenzte Container/Builder nach `harness/README.md`. Je Test der Ausgangszeitträger die tatsächliche Zeit und je Paket die Messform von `SPEC-217` Nr. 5 c, mit und ohne Nachbarsuite; Inventar der vollständigen Namen/Untertestergebnisse aus `go test -count=1 -json ./src/hexagon/services/mock/...`. Bei Vergleichsaussage mehrere Läufe je Seite, Last vor/nach jedem Lauf, Unterschied über der Streuung. Die tatsächliche 515,929-s-Paketzeile allein trägt den heutigen Befund; die Vorprobe bestimmt den späteren kleinsten Schnitt. Die früheren getrennten Indikatorwerte (86,81 s Namen, 10,78 s Orte, 98,29 s W aus `/tmp/snapshot-freeze-breit-e96da0a1.log`) sind Größenordnungen auf anderem Stand, kein Zeitvergleich.

**Konkreter Kandidat am kombinierten Stand `fb809cfb`:** `paging_snapshot_test.go` hat 1911 Zeilen. Die drei Funktionen benutzen `snapshotUmg`, `pagingUmg`, die `*umg`-Fixture und ihre unexportierten Felder/Methoden, `pagingFehler`, `pagingURL`, `letzteCollection`, `snapshotRoh`, `snapshotTokenOrakel` sowie die vorhandenen Port-Fakes. Die fünf genannten Hilfs-/Bestandsdateien haben 865, 207, 143, 130 und 1084 Zeilen. `*umg` hat in weiteren Testdateien zusätzliche Methoden. Eine einfache Typalias-Lösung kann diese Methoden nicht tragen; ein sofortiger kleiner Dateiumzug ist daher kein belegter Schnitt. Der Architect bestimmt die tatsächlich benötigte Hülle aus dem Aufrufgraph, einschließlich der Hilfspaket-Entscheidung vor Code. Die Rümpfe ändern allein Hilfennamen/relative Pfade nach Nr. 11 c; eine darüber hinausgehende Änderung der Fixture-Semantik braucht vor Code eine eigene Entscheidung, Vertrags-/Fänger-Raster und Planner-Schnittprüfung. Bei unauflösbarem Umfang Rückführung (§4), kein stiller Umbau der Prüfbedeutung.

**Fangweite der Kandidaten:** S3/S5 führt je GET/HEAD und Ausgang die 5184 Namensformen × 19 Rohstellen (590976 tatsächliche Namen-Token-Aufrufe) und 4159 Segmentzahl-/Ordinal-/Namensfälle (24954 Token-Ortsaufrufe), jeweils gültiger publizierter Folge, syntaktisch lesbarer ungültiger Token und kanonisch unbekannter Folge. `TestSnapshotGrenzorte` (bleibt im Ursprung; 599040 reine W-Ortsfälle) benutzt den test-only Export. `TestSnapshotMengengrenze` führt je GET/HEAD fünf reale W-Klassen (299999, 300000, 300001 Treffer und zwei 300001er-Roh-/300000er-Filterformen mit/ohne Key), Projektion, Rang/FIFO, vollständige Port- und Antwortprüfung. Die großen W-Fixtures bleiben nacheinander; die vorhandenen kontrollierten Parallelgruppen der Namens-/Ortsraster bleiben. `journalAbschnitt` prüft je 128 abgeschlossene Aufrufe samt Cleanup-Rest die Span-Enden, Metadatenströme und Mit-Phasen, die bestehende Nichtaufruf-/`SchreibeFehler`-Prüfung bleibt. Benannte akzeptierte Negative des Snapshot-Plans §6 und die exakten Fänger der Review-Fixes bleiben unverändert. Nebenläufige Klassen N1–N7/S9/S16 bleiben am tatsächlichen Haltepunkt mit ihren Wirkung-/Race-Fängern; kein Teil einer gemeinsamen Gleichzeitigkeit über zwei Testprozesse teilen.

**Abgrenzung der Aufteilung vor Code:** Wenn sich zur Wahrung der gemeinsamen Hilfen tatsächlich ein Paket `mocktest` ergibt, führt der Architect den Ort in `SPEC-122` Nr. 11 d und den Importverbot-Fänger in `src/bootstrap/hilfspaket_import_test.go` nach: je Produkt-/Test-/Buildrandform, Importformen, Ziele root/tief/Nachbarn, Orte mit/ohne Fund und tatsächliche importierende Testdatei, je Zusage kausale Mutation. Bestehende Quelltextleser, welche die verteilten Testbestandteile lesen müssen, nach Nr. 11 e mit realem Fund am leicht verlorenen Ort. Kein neues Produkt-Export oder Änderung der Schicht-/Lint-Gates. Namensgebundene Treiber beim Start erneut suchen, tatsächliche relative Dateipfade und feste Adressen nach Nr. 11 e–g prüfen. Wenn eine Testfunktion allein die Paketreserve verbraucht, gestattet Nr. 11 j eine Teilung an unabhängigen Mengen mit eigenen Zählungen und Prüfungen; je Menge Name, Elemente, Orakel, Zählung und Rotbeleg. Bei einem bloßen Paketschnitt gilt die Gleichheit aller bisherigen Namen/Untertestergebnisse.

**Plan vor Code:** Inventar der tatsächlichen Bestandshilfen und der Zusagen/Randformen vervollständigen; Tabelle *Zusage · Fänger* und je konkrete Kausalprobe aus dem Snapshot-Plan. Kein Größenblock im offenen Zustand. Der Planner bewertet die Formel/Geltungsgrenze nach `SPEC-128` Nr. 1/2 auf der tatsächlichen Startbasis, benennt die Pfade vor Änderungen und schneidet bei Überschreitung der Schnittgrenze vor Code.

## 4. Trigger


Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): [`slice-v2-paging-modi`](../done/slice-v2-paging-modi.md) liegt in `done/` und ist auf `main` aufgenommen. Nach der vom User bestimmten Pause erfolgt eine ausdrücklich autorisierte reguläre Priorisierung; die Closure der aktiven Slices löst keinen Start aus. Der Architect hat den exakten Schnitt der gemeinsamen Fixture/Hilfen einschließlich ggf. Nr. 11 d, Randformen und Fänger auf der tatsächlichen aufgenommenen Basis entschieden. Der Planner prüft den tatsächlichen Diff der konkurrierenden Modell-/Mock-/Workspace-Slices gegen die Pfad-Hülle; der Bedarfspfad behält Vorrang. Die Messform und Fänger-Inventare werden festgestellt, die Größenmarke setzt der Planner vor Code nach `SPEC-128` Nr. 1/2 (oder begründet die Geltungsgrenze).

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` wenn die gemessenen Testzeiten einen anderen eigenständig lieferbaren Paketschnitt verlangen oder die Hülle gemäß `SPEC-128` Nr. 1 vor Code geteilt werden muss; Planner benennt Pfade/Teil und Fänger.
- `in-progress` → `open` bei einer Fixture-Semantik oder Randform ohne Vertragsort, unentschiedenem Hilfspaket oder kollidierender Arbeit; Adresse Architect/Planner in §6.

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

- Der Paketzeitabstand kann je nach Host und Last schwanken — **Ausgang:** offen; tatsächliche Vorproben und CI-Lesung nach Nr. 5; Adresse Planner bei erneuter Überschreitung der 450-s-Marke.
- Kleine Testaufteilung erfordert eine große geteilte Fixture-Hülle — **Ausgang:** offen; Architect entscheidet vor Code die zulässige Namens-/Hilfen-Extraktion und ggf. Nr. 11 d. Der Planner schneidet vor Code nach `SPEC-128`. Keine neue Produktnaht.
- Journalretention und große W-Fälle unter gleichzeitiger Paketlast können den Speicher beanspruchen — **Ausgang:** offen; die vollständigen Abschnitte/Cleanup, die vorhandenen Orakel und Fälle bleiben. Last-/Speicherbeleg (§3), Adresse Implementer; ein rotes Gate nach Nr. 5 braucht Abhilfe innerhalb seiner Grenze.
- Umzug könnte relative Quelltext-/Treibermengen oder bisherige Nichtaufruf-/Wirkungsfänger verlieren — **Ausgang:** offen; Names-/Ergebnismenge und kausale Fänger nach Nr. 11 e–h, ggf. j; Adresse Implementer, bei fehlendem Vertragsort Architect.
- Akzeptiertes Negativ aus `SPEC-122` Nr. 11 i: mögliche Rennen zwischen nachlaufenden Goroutinen und abgeteilten Testprozessen — **Ausgang:** offen bis zur Prüfung der tatsächlichen Aufteilung. Alle zugesagten gemeinsamen Argumente, Sperrfenster und zugehörigen Zugriffe innerhalb eines Tests bleiben im selben Prozess.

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

**Vorgelagert — offene Beobachtungen sichten:** am 23.12. auf `fb809cfb` gesichtet; `BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze` (9 Belege) ist der tatsächliche Anlass, der Geber-Beleg kommt bei Snapshot-Closure dazu. `BEO-REPO/fanger-endet-an-der-speichergrenze-des-containers` (2×) trägt die getrennte Speicher-/Lastprüfung an den großen Fängern; `BEO-REPO/anpassung-eines-bestehenden-tests-lockert-seinen-faenger` (6×), `BEO-REPO/menge-ohne-ihre-positionen` (40×), `BEO-REPO/rate-ohne-detektor-schwankt-mit-der-last` (15×) und `BEO-REPO/gate-lauf-stufen-aus-dem-schicht-cache` (23×) tragen die Fänger-, Raten- und Gate-Nachweise. Zähler und tatsächliche Treffer beim Start neu sichten.

Alle berührten Sub-Areas GF.
