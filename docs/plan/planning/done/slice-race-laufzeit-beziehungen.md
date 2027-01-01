# Slice slice-race-laufzeit-beziehungen: Abstand zur Race-Zeitgrenze des Modellpakets durch Paketschnitt

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** ohne Welle. Die DoD dieses Slice beobachtet die Abhilfe vollständig; die CI-Lesung nach `SPEC-122` Nr. 5 bleibt Teil der Integration (Baseline-Regelwerk `modul-06-roadmap.md` §Wann Arbeit eine Welle braucht).

**Bezug:** `LH-QA-06`, `LH-RB-03`, `LH-FA-16` (Fangweite der Beziehungen), `LH-FA-17` d (Snapshot-Modell-Fänger), [ADR-0007](../../adr/0007-race-detektor-im-gate.md), [CO-041](../../carveouts/CO-041-race-gate-rot-in-der-ci.md), `BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze`.

**Berührte Spec-Stellen:** `SPEC-122` Nr. 5 und 11 (Aufteilung nach bestehendem Vertrag) · `SPEC-217` Nr. 5 c (Messform) · `SPEC-264` Nr. 2–4 (unveränderte Zusagen des Beziehungsresolvers) · `SPEC-177` Nr. 6 a/h/j (unveränderte Snapshot-Modell-Fänger). Die Spec nennt diesen Slice nie.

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

**Umfang auf caff3da3.** Die Datei mit allen 21 Funktionen bildet das externe Testpaket `beziehungvertrag_test`. Das Paging-Inventar bleibt am Ursprung.

**Ziel:** `src/hexagon/model` und die Pakete seiner aufgeteilten Beziehungs- und gegebenenfalls Paging-Fänger besitzen unter dem Detektor Abstand zur Planermarke von 450 s, bei unveränderter Fangweite.

**Übernimmt von** [`slice-expand-bausteine`](../done/slice-expand-bausteine.md) (§1, §6): Abhilfe des tatsächlichen Laufzeitbefunds nach `SPEC-122` Nr. 5. Der frische Race-Schritt in `make -k -j1 gates` auf `05cd022534b0a01cf113bcdaa0c34195d6eba7fe` (2026-12-23) meldete `ok` für `src/hexagon/model` in 520,778 s, 70,778 s über der Planermarke und 79,222 s unter der harten 600-s-Grenze. Die Stufe `race` brauchte 1062,6 s und war grün. Log `/tmp/expand-bausteine-gates-05cd0225.log`, Zeile 284; Gesamtlauf mit separatem `test-image`-Umgebungsbefund, SHA256 `c448e336de9a537ff1a4d658b45fe2d51b2985da8620342fbe892fdb452743bc`, Ausgangslast 16,72/15,84/14,94, Endlast 8,30/10,36/12,52. Messender: Implementer, vom Planner im Log gelesen. Der Vorgängerstand `c2dcaddc` meldete 364,060 s und die gezielte Race-Nullprobe des Fixstands 219,998 s (§3 des Gebers). Das sind einzelne Läufe unterschiedlicher Messform bzw. Last, keine Aussage über die Laufzeitänderung durch Code. Der Befund hängt allein an der gemessenen Paketzeile. Die 19 Testfunktionen in `src/hexagon/model/beziehung_test.go` (1460 Zeilen auf `05cd0225`) sind der erste Schnittkandidat, weil sie eine eigene Test-Fixture ohne Produktnaht bilden.

Die Fänger der Verifikations-Fixrunde V-1/V-2 von `slice-expand-bausteine` (`TestBeziehungenVerschiedenePaarlisten`, `TestBeziehungenWiederholteNichtschluessel`) gehören zur selben übernommenen Fangweite; §3 des Gebers führt die Positions- und Längenraster und die kausalen Rotbelege. Der Kandidat für die Aufteilung umfasst auf `7bef7d38` alle 21 Testfunktionen (1600 Zeilen) in derselben Datei. Der Implementer inventarisiert sie beim Start auf der tatsächlichen Basis.

**Zweite Messung des Gebers, angenommen:** exaktes Vollgate auf `7bef7d386833392a7ea948635fb0727423e2c7ce`, Exit 0 am 23.12.2026 05:33:06 MEZ. `src/hexagon/model` meldet in Zeile 283 549,626 s (99,626 s über 450 s, 50,374 s unter 600 s), die Race-Stufe ist grün; Log `/tmp/expand-verifikationsfix/gates-7bef7d38.log`, SHA256 `6a0b03c03c20c14b6a96027772ba28c994e8a0da772450c6ccfc40e1a36ed5e2`, Hostlast vor 26,38/28,15/24,61 und nach 7,29/10,88/14,85. Einzelmessung, keine vergleichende Laufzeitaussage. Beide Paketbefunde und die erweiterte Fangweite des Gebers sind Gegenstand der DoD.

**Übernimmt zusätzlich von** [`slice-v2-paging-modi`](../done/slice-v2-paging-modi.md) (§1, §6) den tatsächlichen kombinierten Modell-Paketbefund: kombiniertes `make -k -j1 gates` auf `fb809cfbc60d232d20ab872c2027e6f72bf7b037` (Tree `8ae53ff83e4d2ea1154f543580b29896af469016`), Exit 0 um `2026-12-23T06:23:27+01:00`, kanonischer Hash und Gate-Stempel `793b35d93c6898e6bfc7a49b61a401685e1e6689ed0aab3a53af2e923a371acf`, Log `/tmp/snapshot-review-fix/vollgate-fb809cfb.log`, SHA256 `19356a5138aeb043d9dff208e4f5f1d2c568491f3e065c61c3810e89af5134a5`, Hostlast vor 11,88/9,33/11,19 und nach 7,54/12,43/14,52, Messender Implementer, vom Planner gelesen. `src/hexagon/model` meldet 563,201 s (Zeile 343), 113,201 s über 450 s und 36,799 s unter der harten 600-s-Grenze; frische Race-Stufe 1191,7 s bis `pruefung race: ok`. Die bisherige A-Planannahme einschließlich aller 21 Beziehungs-Fänger bleibt. Die 13 Testfunktionen des hinzugekommenen `src/hexagon/model/paging_folgen_test.go` (601 Zeilen auf `fb809cfb`) erhalten ihre vollständige Fangweite nach `SPEC-177` Nr. 6 a/h/j; der erste Kandidat bleibt der ganze Beziehungs-Dateiumzug. Die Messung vor Code zeigt, ob weitere Abhilfe für den dann tatsächlich vorhandenen Modellbestand nötig ist. Die drei Paketwerte aus A und dem kombinierten Stand sind einzelne Messungen unter wechselnder Last; kein Vergleich behauptet eine Zunahme durch Code. Der Mock-Paketbefund desselben Laufs ist angenommen in [`slice-race-laufzeit-mock-paging`](../open/slice-race-laufzeit-mock-paging.md).

Die Verifikations-Fixrunde des Snapshot-Gebers ergänzt `TestPagingLeereKapazitaeten` (14 Modellfunktionen gesamt). Der Nehmer wahrt die vollständigen 19×19 Listenformen und beide Kopierrichtungen samt allen W-/Seitenpositionen und den kausalen Fängern V-5 im selben Fangweiteninventar (§3/6 des Gebers).

**Übernimmt zusätzlich** den tatsächlichen roten CI-Befund auf `be4ee7d4276567f2d3d440e6d69651e9692cc070`, [CI-Lauf 51262483037](https://github.com/pt9912/odata-recorder/actions/runs/51262483037/attempts/1), Attempt 1, Job 158347638495, 23.12.2026 06:46:39 UTC: `src/hexagon/model` `FAIL` nach 600,086 s, `panic: test timed out after 10m0s`, Race-Stufe 1549,6 s bis zur Ausgabe, keine Meldung `WARNING: DATA RACE`. Zur Zeitgrenze lief `TestTypAusserhalb (0s)`; die Paketgrenze ist erreicht, keine Einzeltestursache ist belegt. Der lokale Vollgate-Lauf auf derselben SHA war grün und meldete für `model` 569,248 s (bereits über 450 s; Log `/tmp/odata-main-gates-be4ee7d4.log`, SHA256 `671f745b44fd7d18454e7340908565c8f06aedd79e78ed52249021c9dcd717ab`). Die CI-Zeitgrenze ist ein Befund an den Planner und löst den Re-Evaluierungs-Trigger von [ADR-0007](../../adr/0007-race-detektor-im-gate.md) aus. [CO-041](../../carveouts/CO-041-race-gate-rot-in-der-ci.md) trägt ihn bis zu seiner Abhilfe. Alle drei zuvor gemeldeten A-/Snapshot-Modellbefunde, 21 A-Beziehungs-Funktionen und die vollständige Snapshot-Modellfangweite bleiben angenommen. Die späteren Messungen bestimmen den kleinsten hinreichenden Paketschnitt. Die heutigen Einzelmessungen in verschiedenen Umgebungen belegen keine Laufzeitänderung durch Code.

**Übernimmt auch die Wiederholungsmessung:** [CI-Lauf 51262483037 Attempt 2](https://github.com/pt9912/odata-recorder/actions/runs/51262483037/attempts/2) auf derselben SHA `be4ee7d4`, Job 158370916155, am 23.12.2026 07:29:13 UTC: erneut `FAIL` Modell 600,154 s und `panic: test timed out after 10m0s`, Race-Stufe 1546,2 s, keine DATA-RACE-Meldung. Aktuell war `TestPruefeExpandGleichzeitig (8s)`; im ersten Versuch `TestTypAusserhalb (0s)`. Zwei Momentaufnahmen am Ablauf der Paketzeitgrenze, keine Einzeltestursache. Die vollständige Abhilfe ist Gegenstand der DoD; CO-041 bleibt bis zu seinem Auflösungs-Trigger aktiv.

**Übernimmt auch den lokalen Zeitgrenzenbefund des Snapshot-Endstands** [`slice-v2-paging-modi`](../done/slice-v2-paging-modi.md) (§1, §6): `make -k -j1 gates` auf `ab4c442f35576542ce44b54a0bf9679fd0ef22c9`, Tree `f7ef542b5520041b1daed1b6a9ae29c01f24580a`, Arbeitsbaumhash vor/nach `229200105807cbb503606f853e2e9b3a32a0fa849c9faf9825438be4827484c9`, Exit 2 um `2026-12-23T08:45:57+01:00`, Log `/tmp/snapshot-verifier-fix-round/vollgate-ab4c442f.log`, SHA256 `cd46868c9ae6b5abc4de5d7aa66c6529ceb69415c32aaa3fa3b975955792604b`, Hostlast vor 27,95/22,97/19,77 und nach 20,01/27,52/29,72, Messender Implementer, vom Planner gelesen. Modell `FAIL` 600,080 s, harte Zeitgrenze 10 min (Race-Stufe 1364,9 s; Zeile 388), beim Ablauf `TestURLRegelGrenzen (1s)`, keine DATA-RACE-Meldung. Früherer kombinierter Snapshot-Befund 563,201 s bleibt aufgenommen. Der tatsächliche lokale Gate-Lauf ist rot; der Stand `ab4c442f` enthält 14 Snapshot-Modellfunktionen in `paging_folgen_test.go` (767 Zeilen) und den bestehenden `TestPaging` in `abfrage_test.go`, insgesamt 15 `TestPaging*`-Funktionen. Alle V-5-W-/Seiten-/Fenster-/Kapazitätsfänger bleiben in der Fangweite. Kein Fall oder Fänger wird aus der fachlichen Snapshot-Lieferung entfernt. CO-041 umfasst den lokalen und den CI-Befund desselben Modellpakets.

**Übernimmt auch den Befund des abschließenden lokalen Integrationsschritts**: `make -k -j1 gates` auf `main` `8278c50c4b82de40c00adea94234790cd9b0c025`, Tree `2eb7252b2b3a5cb3168fa984073922045fb640e2`, kanonischer Arbeitsbaumhash `2add2553cb743efaf4dbaa046f996673cda1e03740794407e9ce6dfbed6fca1a`, Exit 2 am 23.12.2026 09:50:07 MEZ, Log `/tmp/odata-main-gates-8278c50c.log`, SHA256 `1ed5612533581d853fa27e9266e937f1c5c0f874d526d486eed137523f9ce832`, Hostlast vor 27,92/29,03/24,97 und nach 24,35/24,42/23,88, Messender Integrationsrolle. `src/hexagon/model` `FAIL` nach 600,118 s (Zeitgrenze 10 min, Race-Stufe 1322,7 s). Beim Erreichen der Paketgrenze läuft `TestLiesRueckgabeBackslashWort (0s)` aus `rueckgabe_test.go`; die Momentaufnahme belegt keine Einzeltestursache. Keine DATA-RACE-Meldung. `src/hexagon/services/mock` `ok` 595,841 s, 145,841 s über 450 s und 4,159 s unter 600 s. Alle übrigen Paketzeiten höchstens 450 s, alle übrigen Gate-Sensoren grün. [Integrations-Log-Abgleich](../../../reviews/2026-12-23-main-integrationsgate-8278c50c.md). Der bestehende Auflösungs-Trigger von CO-041 nimmt die erneute Modell-Paketzeitgrenze an; alle 21 Beziehungs- und die vollständigen 15 Modell-Paging-Funktionen des aufgenommenen Snapshot-Bestands bleiben in der Fangweite. Die Mock-Zeit geht an `slice-race-laufzeit-mock-paging`.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Anhebung von `-timeout`, Ausschluss eines Pakets, Änderungen an `GATE_CHECKS`, Runner-Größe, Test-/Fall-/Wiederholungszahl oder Orakel — `SPEC-122` Nr. 5 und Nr. 11 c, g, h tragen die Grenzen. Eine Lockerung wäre eine andere Entscheidung nach `AGENTS.md` §3.6.
- Produktcode, neue Datenbasis (`SPEC-264` Nr. 5), Metadaten-/Serializer- oder Ausführungsarbeit — die Beziehungs-Fänger bleiben vollständig, die fachlichen Geber/Nehmer der Expand-Welle behalten ihren Gegenstand.
- Fachliche Snapshot-Lieferung [`slice-v2-paging-modi`](../done/slice-v2-paging-modi.md) und ihr Review/Verifier — ihr Zweig trägt die vollständige Lieferung und die bisherige Fangweite. Der vorliegende Folge-Slice übernimmt den tatsächlichen Modell-Paketbefund. Die Kollisionsprüfung beim Start und die Rechner-Sperre gelten auch für diesen Slice.
- Andere Pakete ohne neuen Befund in `make test-race` sowie die Nullproben-Grenze des Mutationswerkzeugs (dafür [`slice-mutationslauf-modulwurzel`](../open/slice-mutationslauf-modulwurzel.md)) — der Gegenstand ist der konkrete Abstand des Modellpakets.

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

- [x] **Abstand:** Abhilfe aller angenommenen Modell-Paketbefunde einschließlich der tatsächlichen Zeitgrenze 600,118 s im lokalen Integrationsstand `8278c50c`; in drei frischen Läufen der Form `SPEC-217` Nr. 5 c (4 CPUs, 4 GiB, alle Pakete, ohne Netz und ohne schreibbaren Mount) liegt `src/hexagon/model` samt seinen Test-Unterpaketen unter 450 s. §3 nennt je Lauf alle Paketzeiten, Last vor und nach, Messenden und Stand. Der Baseline-Beleg nennt je Test die Zeit und die Ausgangslage. Der Integrationsschritt liest die CI-Paketzeilen nach dem Push nach `SPEC-122` Nr. 5, sobald ein Push autorisiert ist; die Vorprobe allein belegt den Runner-Abstand nicht. Der Auflösungs-Trigger von CO-041 verlangt ein frisches lokales Vollgate und einen grünen CI-Lauf auf main nach Aufnahme dieses Slice, alle betreffenden Modell-Pakete höchstens 450 s.
- [x] **Fangweite:** alle bisherigen Tests/Untertests mit Ergebnis, Fälle, Wiederholungen, Orakel und Goroutinen sind unverändert (`SPEC-122` Nr. 11 c, h und ggf. j); je umgezogenem oder geändertem Fänger eine kausale Rotmutation aus den A-/Snapshot-Zusagen, auch die Wirkungs- und Datenrennen-Fänger. Die 14 neuen Snapshot-Modellfunktionen samt bestehendem `TestPaging` (15 Funktionen) einschließlich Kennungsbytealphabet, Bindungsbits, Coverage-Rohform, Null-/Fehler-/Publikations-/Annahme-/Verfallformen und S15-Kopierpositionsraster bleiben vollständig erhalten. Bei Datenrennen je Prozess, sonst je zugesagter Wirkung nach `AGENTS.md` §3.10, einschließlich protokollierter Rotrate. Die Namen und Ergebnisse sind als Mengen vor/nach belegt, ohne übergangenen Test und ohne neues `SKIP`.
- [x] **Lastfestigkeit:** Zeit messende Tests im Ursprungspaket (darunter `TestLiesRueckgabeZeit`) und die vorhandenen Speicher-/Wirkungs-Fänger bleiben grün. Der Beleg nennt die wiederholten Läufe unter gleichzeitiger Last der abgeteilten Mengen, Ergebnisraten und beobachtete Auswirkungen. `SPEC-122` Nr. 5 und 11 j tragen die zulässigen Grenzen.
- [x] `make gates` grün; `test` und `test-race` frisch, Cache-Zustand übriger Stufen benannt.
- [x] Review und Verifikation durchgeführt, Reports unter `docs/reviews/` liegen vor (`AGENTS.md` §6, kein Self-Review).
- [x] Doku-Update, falls ein Pfad oder eine Zusage eines Tests durch den Umzug nachgezogen werden muss.
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register (`../observations/`) an den Planner zur Integration übergeben (§7).
- [x] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [x] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen — bei der nächsten Welle-Closure.

## 3. Plan (vor Code)


Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8,
nicht die Antwort: Pfad-Berührung ist nicht hinreichend, und eine
Aussagen-Berührung steht hier gar nicht.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/hexagon/model/beziehung_test.go` → `src/hexagon/model/beziehungvertrag/beziehung_test.go` | Reiner Move `952cbcdf` (R100), danach Paketklausel `beziehungvertrag_test` | A1–A12/G1/G2 soweit die Beziehungs-Fänger betroffen sind; die 21 vollständigen Testfunktionen des Lieferstands samt Hilfen bleiben zusammen, `SPEC-122` Nr. 11 a–c, f, h. `go test ./...` führt das Testpaket. |
| `src/hexagon/model/paging_folgen_test.go` | Bestand (14 Testfunktionen), bedingt ein weiterer Schnittkandidat nach Messung | vollständige Snapshot-Modellfülle bewahren, einschließlich TestPagingFolgenKopierpositionen. Die Datei verwendet auch die testinterne `abS`-Hilfe; vor einem tatsächlichen Move muss die Abhängigkeitshülle nach Nr. 11 c/d geklärt sein. |
| `src/hexagon/model/` übrige Testdateien | Bestand; gegebenenfalls weitere vorab geplante Testgruppen | nur falls die Baseline/der erste Schnitt keinen Abstand liefert; vor Änderung Kandidaten, Zeit und Pfade im Plan festlegen. |
| Testaufrufe und relative Pfade | Bestand geprüft, beim Start neu suchen | `SPEC-122` Nr. 11 e, g; eine tatsächlich berührte Quelle in den Plan aufnehmen und aus den gelesenen Mengen eine Mutation rot sehen. |
| Produktdateien, `Dockerfile`, `harness/mk/`, `.a-check.yml`, `.golangci.yml` | unverändert | `SPEC-122` Nr. 11 a–b, die Prüfverdrahtung gilt unverändert. Kein neuer Helper im Produktquellbaum vorgesehen. |

**Messung vor Code:** im gepinnten Race-Image auf regulär aufgenommener Basis, Ressourcen/Sperre nach `harness/README.md` und den [Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln). Die Baseline führt `go test -race -count=1 -trimpath -buildvcs=false -json` im Modellpaket zur Zeit je Test und in der Form `SPEC-217` Nr. 5 c alle Pakete; `go test -count=1 -json ./src/hexagon/model/...` liefert die Namens-/Ergebnismenge nach `SPEC-122` Nr. 11 h. Wird eine Differenz als Laufzeitgewinn oder -verlust berichtet, liegen mehrere Läufe je Seite, Last vor/nach jedem Lauf und ein Unterschied über der Streuung vor (`AGENTS.md` §3.10). Der 520,778-s-Befund bleibt unabhängig von der Baseline bestehen.

**Historische Vorprüfung, am 23.12. auf `05cd0225` gelesen:** Die Datei hat `package model_test`, importiert allein `model` und Standardbibliothek, enthält die `bez`-Hilfen und 19 `TestBeziehungen`-Funktionen. Die Quelltextsuche der anderen Dateien fand weder Nutzung der `bez`-Hilfen noch einen Namensaufruf der `TestBeziehungen`-Funktionen aus einem Treiber, und die Datei nutzt keine sichtbaren relativen Dateipfade. Das ist eine Leseprobe, der Implementer prüft die tatsächliche Basis vor dem Move. Der ganze Dateiumzug ist ein eigener reiner Move-Commit (`AGENTS.md` §3.3), geänderte Paketklausel und etwaige nach `SPEC-122` Nr. 11 e/g nötige Änderungen folgen im nächsten Commit. Beide Commits gelangen gemeinsam in die Aufnahme. Kein Fänger wird aus dem Lieferumfang des Gebers herausgerechnet.

**Fänger-Übernahme:** Inventar der 21 Funktionen des Lieferstands und der tatsächlich gelaufenen Untertests gegen die Angaben/Matrizen in §3/§6 des Gebers auflösen. Je Funktion mindestens eine kausale Mutation der getragenen Zusage reproduzieren (Grund und Rotdiagnose wie in A; bei nebenläufigen Zusagen Raten je Prozess bzw. Wirkung). Modelleigentums-, Fehlerwert-, Rang-, Positions-, Nullform-, Ordnungs- und Parallelfälle bleiben einschließlich der Fixklassen F-2 bis F-7 vollständig. Die übrigen A-Fänger im CSDL, Modellkopien und V2-Marker sowie deren Pfade bleiben erhalten. Auf der kombinierten Basis werden die Snapshot-Modell-Fänger, darunter S15 und F-2/F-3/F-4/F-5, gegen das vollständige Inventar von `slice-v2-paging-modi` §3/§6 geprüft; jedem tatsächlich bewegten/angepassten Test eine kausale Mutation. Kein Gate-/Fallverlust. Bei einem tatsächlich geteilten Test gilt zusätzlich Nr. 11 j mit Mengen-/Namensbeleg und je Menge Mutation.

**Falls der ganze Move nicht reicht:** je Paket/Test messen, vor weiterem Eingriff den kleinsten zusätzlichen Paketschnitt bestimmen und vorab in §3/§4 planbar machen. Ein Test darf erst an seinen voneinander unabhängigen Mengen nach `SPEC-122` Nr. 11 j geteilt werden; gemeinsames Orakel bleibt einmal. Erfordert dies ein Hilfspaket, benennt die Architect-Entscheidung vor Code dessen Eintrag im Importverbot und Fänger nach Nr. 11 d. Bei unentschiedener Testform oder erforderlicher Vertragsänderung folgt die Rückgabe (§6). Tests, die Zeit messen, bleiben an ihren vorhandenen Grenzen und sind unter der Nachbarlast erneut nachzuweisen. Das Gate bleibt auf den heutigen Stufen, Grenzen und Paketauswahlregeln.

**Architect-Entscheidung vor Code auf `c47309f1`, 30.12.2026** (`LH-QA-06`, `LH-RB-03`, `LH-FA-16`, `LH-FA-17` d). Der Trigger von [ADR-0007](../../adr/0007-race-detektor-im-gate.md) ist durch die Paketabbrüche ohne Race-Meldung eingetreten. Die vier Momentaufnahmen in §1 nennen verschiedene gerade aktive Tests. Die Frist gilt dem Paketprozess und misst keine einzelne Testursache. Für den Detektor selbst, die Plattform und den Compiler liegt kein gegenteiliger Befund vor. **Die Entscheidung bleibt angenommen.** Der vorhandene Vertragsweg `SPEC-122` Nr. 5 und 11 a bis i trägt den ersten Schnitt. Der Detektor erfasst weiterhin alle Pakete über `./...`, unter dem gleichen gepinnten Image und der unveränderten Zehn-Minuten-Grenze je Paket. Eine höhere Frist, Ausnahmen, weniger Fälle, Parallelisierung der einzelnen Testfunktionen oder ein Wechsel der CPU-/RAM-Vorgabe scheiden aus. Keine neue oder ersetzende ADR und keine Änderung des Vertrags. CO-041 bleibt bis zu seinem eigenen beobachtbaren Trigger aktiv.

**Pfadprüfung auf der Aufnahmebasis.** `src/hexagon/model/beziehung_test.go`, Blob `c7bdb3b0a6f8e89d088515caac263f490e17ff04`, 1600 Zeilen, 21 Testfunktionen, 36 lokale Hilfsfunktionen und fünf lokale Typen. Die Datei enthält ausschließlich das externe Testpaket, Standardbibliothek und das öffentliche Modell. Die vier Brücken von `export_test.go` (`BatchPfad`, `GeheimnisPfad`, `URLRegel`, `FilterWert`) werden nicht verwendet. Andere Quellen unter `src/`, `tests/`, `tools/`, die Treiber, Stufen und CI enthalten keinen weiteren Treffer für den Dateinamen, die Testnamen oder die privaten `bez`-Namen. Keine gelesene Datei, kein Dateimuster, keine feste Adresse, kein Prozesspfad, kein `TestMain`, keine Uhr, kein eigener Dateischreibzugriff im Kandidaten. Der Katalog liest weiter `model/fehler.go`. Vor Code und Handoff erneut gegen tatsächlichen Stand prüfen.

**Freigabe des Schnitts.** Unter dem Messvorbehalt in §3/4 bleibt die vollständige Datei einschließlich aller lokalen Hilfen und derselben Modellimporte beisammen. Erst ein reiner R100 nach `src/hexagon/model/beziehungvertrag/beziehung_test.go`, anschließend allein der Paketname von `model_test` zu `beziehungvertrag_test`. Das Ziel enthält nur die Testdatei. Folglich weder neuer Hilfspfad nach Nr. 11 d noch Änderung der Importwächter, des Exports, der Treiber oder des Produktcodes. Die zwei Commits sind gemeinsam aufzunehmen. Die Multiplikität der Aufrufe und alle sieben `t.Run`-Stellen sind Teil des Vergleichs. Die beiden Startstellen in `bezGemeinsamerLauf` und `TestBeziehungenParallel` bleiben im selben Binary mit je acht Goroutinen und je 16 Wiederholungen je Goroutine. Alle 14 Modellfunktionen aus `paging_folgen_test.go`, die Bestandsfunktion `TestPaging` aus `abfrage_test.go` und `abS` bleiben im Ursprungspaket. Ein weiterer Schnitt einschließlich eines Funktionssplits nach Nr. 11 j hat hier keine Freigabe. Sein Trigger ist das tatsächlich fehlende Zeitpolster nach Messung, mit Rückgabe an Planner/Architect vor weiterem Code. Die Abhilfe ist Testorganisation ohne neue fachliche Zusage.

**Zusage · Fänger** (Leseschlüssel: die Funktionsnamen in der zweiten Spalte tragen jeweils das Präfix `TestBeziehungen`, soweit kein anderer Name angegeben ist. Die Klassen übernehmen das vollständige Raster von [Expand-Bausteine](../done/slice-expand-bausteine.md) §3/6. Jede der 21 Funktionen braucht einen eigenen gezielten kausalen Rotbeleg mit präziser Diagnose, je davor und nach Restore eine grüne Null. Eine Mutation zählt für eine Funktion nur bei beobachtetem Rot in genau dieser Funktion.)

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| R1 | A6/A7: Ordnungs- und Typformen je Richtung | `Entity`, `Collection` | Längen 1–32, Typachsen und sämtliche Ordnungen aus `bezOrdnungsRaster`; je Richtung die Paarfolge vertauschen. | andere |
| R2 | F-2: unwirksame Gegenrichtung | `SingularPartnerIgnoriert`, `CollectionEigeneIgnoriert` | Leere, fremde, vorhandene und untaugliche Angaben über alle vorhandenen Formen; je Richtung die ignorierte Quelle auswerten. | andere |
| R3 | A8: eindeutiges Binding und Rang | `Binding`, `BindingPositionen` | Fehlendes, fremdes und mehrfaches Binding, Typbezug, alle Einfügepositionen; falsches Ziel bzw. spätes zweites Binding annehmen. | andere |
| R4 | A9/F-3: Schlüssel und Properties | `AbstrakteNullschluessel`, `Untauglich`, `WiederholteNichtschluessel` | Beide Richtungen, nil und leer, Gestalt und Typ je Paar, nicht benachbarte Wiederholung; schlüssellose Rolle annehmen, Typprüfung auslassen bzw. Wiederholung zurückweisen. | andere |
| R5 | A10/G2: Partner und Rückbindung | `PartnerUntauglich`, `PartnerBindingPositionen` | Alle Partnerformen und Positionen einschließlich fehlender Rückbindung; Rückpartner erzwingen bzw. späteren Widerspruch übergehen. | andere |
| R6 | A11/F-4/F-5: Fehlerform, Rang und Ergebnisfolge | `Fehler`, `GemischteErgebnisfelder`, `VerschiedenePaarlisten` | Fehlerursache, Rang, Teilergebnis, sechs Set-/Richtungsformen sowie Paarlängen und Positionen getrennt; Teilergebnis ausgeben, Richtung einer Einzelposition ändern bzw. benachbarte Paarliste wiederverwenden. | andere |
| R7 | A12/F-6: Eigentum je Ausgabe | `EigentumGleicherPaare`, `EigentumGemischterPaare`, `Eigenstaendig` | Gleiche und gemischte Werte, jede geführte Position und Längengrenze, zwei Aufrufe; je Form getrennt geteilten Paarpuffer einschleusen und Überschreibung sehen. | andere |
| R8 | A12/F-5/F-7: Argumenttreue und Nebenläufigkeit | `ArgumenteUnveraendert`, `GemeinsameArgumente`, `GemeinsameVerschiedeneWerte`, `Parallel` | Fehler und Erfolg, gemeinsames Modell, gemeinsamer Knoten und beide, identische und verschiedene Werte; Argument verändern, gemeinsames Argument beschreiben, fremdes Resultat liefern bzw. gemeinsamen Puffer schreiben. Wirkung je 20 Wiederholungen, Detektor je eigenem Prozess mit `-count=1`, jede Rate mit Last und Messendem nach `AGENTS.md` §3.10. | nebenläufig |
| R9 | Nr. 11 a–h: Pfad, Auswahl und Zählung | vor und nach dem Move `go test -count=1 -json ./src/hexagon/model/...` samt Ergebnissen und vollständiger Test- und Untertestnamen | Paketspalte separat, Namen mit Häufigkeit und letztem Testurteil vergleichen. Ein abgebrochenes Paket und ein leeres Raster liefern keinen Gleichheitsbeleg. Löschung eines Namens oder ein neuer Skip muss im Abgleich auffallen. Kein Pfad- oder Treibernachzug auf der geprüften Basis. | andere |
| R10 | Nr. 5 und 11 j: Abstand und Zeit-Fänger | drei frische Vorproben über alle Pakete laut §2 und `TestLiesRueckgabeZeit` im Ursprung unter der parallelen Last des neuen Pakets | Jedes Paket einzeln unter 450 s; Last vor/nach, Messender, Basis, Zeiten und Trefferquote der Zeitprüfung je Durchlauf. Klein 2000, groß 64000, 16 Runden und Verhältnis 128 bleiben. Eine Überschreitung löst den Ausgang in §6 aus. | andere |

Die tatsächlichen Laufzeiten, die Inventare vor/nach, die Rotbelege und die Abstandsentscheidung trägt der jeweilige Messende nach. Solange die Vorprobe nicht vollständig ist, gibt es keine Behauptung über die Ursache eines Einzeltests oder einen Zeitgewinn. Die Größenentscheidung verbleibt beim Planner (`SPEC-128` Nr. 1/2).

**Ausgangsmessung am 30.12.2026 durch den Planner.** Die Eingaben von 943ecd54 und c47309f1 sind in src, tests, docs/user, go.mod, go.sum, Dockerfile und Makefile identisch (git diff --exit-code). Der vollständige Gate-Lauf auf 943ecd54 brach im Modell nach 600,102 s ab. Der isolierte Modelllauf im Race-Image mit vier CPUs und 4 GiB auf diesem Quellstand bestand in 469,604 s. Die 21 Beziehungstests summieren sich auf 244,54 s. Last vor und nach dem Lauf 16,90/14,26/20,67 und 27,24/20,52/20,72. Damit ist der erste Schnitt auf die Beziehungsdatei begrenzt. Der Namensabgleich folgt aus dem gesicherten Quellarchiv. Messdaten unter /tmp/odata-race-modell.L0SgRK auf dem Messrechner.

**Abgleich nach der Teilung auf `9ffd46de`.** Der Implementer hat die Datei ab dem ersten LF bytegleich gegen die Vorlage geprüft. Damit bleiben alle 1600 Zeilen mit Ausnahme der Paketklausel, die 21 Funktionen, sieben Aufrufe von `t.Run`, beide Startstellen und je acht Goroutinen mit 16 Aufrufen erhalten. Die Ausgangsmessung und der erneute Lauf am 30.12.2026 mit `go test -count=1 -json ./src/hexagon/model/...` haben dieselben 1217 Testnamen mit Urteil und Häufigkeit, beide Male ohne ausgelassenen Test. Allein das Hilfspaket rueckgabetest ohne Testdatei hat in beiden Protokollen das Paketereignis skip. Der Vergleich der beiden sortierten Listen stimmt bytegenau samt obigem SHA-256. Nur die 784 Namen der Beziehungen wechselten das Paket. Das Quellpaket bestand in 73,239 s, `beziehungvertrag` in 57,216 s, `rueckgabezeichen` in 6,086 s und `rueckgabesymbole` in 6,960 s. Hostlast 19,08/23,98/22,85 vor und 23,91/24,72/23,25 nach der Messung. Die 14 Namen aus `paging_folgen_test.go` und TestPaging aus `abfrage_test.go` bleiben im Quellpaket grün.

**Zeit und Speicher am gleichen Quellstand.** Die 1214 Erfolge des isolierten Race-Laufs entsprechen dem Wurzelinventar des Ausgangslaufs ohne Detektor. Nach dem Move stimmen die Paketpfade aller 433 Namen außerhalb der Beziehungsgruppe. Modell und neues Paket haben im Namensabgleich beide um 15:53:13 angefangen, die Ereigniszeiten stammen aus Go JSON und stehen hier in MEZ. Die folgende Tabelle nennt Sekunden je Einzeltest. Auf eine Leistungsaussage wird verzichtet.

| Funktion | Ursprung Race | Vorher ohne Detektor | Nachher ohne Detektor |
|---|---:|---:|---:|
| `TestBodySpeicher` | 18,18 | 0,75 | 0,91 |
| `TestLiesRueckgabeZeit` | 0,05 | 0,01 | 0,01 |
| `TestQuerySegmenteLinear` | 0 | 0 | 0 |
| `TestRedigiereBodyURLSpeicher` | 17,41 | 4,74 | 4,76 |
| `TestTextSpeicher` | 23,54 | 1,47 | 1,1 |

**Kausale Rotproben R1 bis R8.** Gemessen durch den Implementer am 30.12.2026 auf `9ffd46de` im isolierten Race-Image mit vier CPUs und 4 GiB. Die Last der Nullprobe ohne Detektor ist nur als Rahmen des ersten Slots mit 21,40/23,88/23,03 bis 24,57/24,00/23,11 bekannt. Analog gilt 17,36/21,87/22,46 bis 18,02/19,67/21,31 im Detektorslot. Nur im Container wechselt für den adressierten Test je eine Fassung von `beziehung.go`. Vor jeder Baureihe bestand das ganze Zielpaket unverändert. Ohne Detektor 45,517 s, mit Detektor 247,232 s. Nach jeder Probe kehrt die Originaldatei zurück. Die letzte Kopie stimmt laut cmp. Die Prozessaufzeichnung nennt bei den Detektorproben sowohl die vollständige Ausgabe als auch eine wiederholte Diagnosezeile. Die Rate zählt je Prozess ein einziges Urteil. Die Last nennt das Mittel des Hosts über eine, fünf und 15 Minuten jeweils vor und nach der Probe. Die ersten 16 Zeilen zeigen einzeln je einen Prozess ohne Detektor. Die Wirkungsproben 17, 18 und 20 fahren je einen Prozess mit `-count=20`. Die Zeilen 19 und 21 verwenden je 20 getrennte Prozesse mit `-test.count=1` aus dem Race-Binary. Jeder Prozess meldet einen Konflikt in der mutierten Produktdatei und endet mit dem adressierten Testfehler. Eine Rate gilt je Variante am Messpunkt.

| Nr. | Name nach `TestBeziehungen` | Mutation | Befund | Rate | Last vor und nach |
|---|---|---|---|---|---|
| 1 | `Entity` | Paarfolge der Entity umkehren | QF1 vor QF0 | 1/1 | 23,34/23,75/23,02 bis 23,34/23,75/23,02 |
| 2 | `Collection` | Paarfolge der Collection umkehren | QK1 vor QK0 | 1/1 | 23,34/23,75/23,02 bis 23,34/23,75/23,02 |
| 3 | `SingularPartnerIgnoriert` | Singular mit Partnerpfad ablehnen | fachlicher Fehler statt eigener Paare | 1/1 | 23,34/23,75/23,02 bis 23,34/23,75/23,02 |
| 4 | `CollectionEigeneIgnoriert` | Eigene nil-Liste der Collection ablehnen | fachlicher Fehler trotz Partner | 1/1 | 23,34/23,75/23,02 bis 22,60/23,59/22,97 |
| 5 | `AbstrakteNullschluessel` | Leere Bedingungen bei null Schlüsseln zulassen | leere Paarliste als Erfolg | 1/1 | 22,60/23,59/22,97 bis 22,60/23,59/22,97 |
| 6 | `Binding` | Quellset als Ziel liefern | Quellen statt Ziele im Kettenfall | 1/1 | 22,60/23,59/22,97 bis 22,60/23,59/22,97 |
| 7 | `BindingPositionen` | Mehrere Bindings zulassen | zweites Binding ergibt Erfolg | 1/1 | 22,60/23,59/22,97 bis 22,60/23,59/22,97 |
| 8 | `Untauglich` | EDM-Typgleichheit auslassen | verschiedene Typen angenommen | 1/1 | 22,60/23,59/22,97 bis 22,60/23,59/22,97 |
| 9 | `WiederholteNichtschluessel` | Doppelte Property der Gegenseite ablehnen | berechtigte Wiederholung abgelehnt | 1/1 | 22,60/23,59/22,97 bis 24,79/24,03/23,12 |
| 10 | `PartnerUntauglich` | Rückpartner verlangen | Partner ohne eigene Partnerangabe abgelehnt | 1/1 | 24,79/24,03/23,12 bis 24,79/24,03/23,12 |
| 11 | `PartnerBindingPositionen` | Widersprechende Rückbindung ignorieren | ungültige Rückbindung als Erfolg | 1/1 | 24,79/24,03/23,12 bis 24,79/24,03/23,12 |
| 12 | `Fehler` | Teilergebnis beim Fachfehler liefern | leere Liste statt nil | 1/1 | 24,79/24,03/23,12 bis 24,79/24,03/23,12 |
| 13 | `GemischteErgebnisfelder` | Sammlung der zweiten Beziehung von der ersten nehmen | N1 mit falscher Kardinalität | 1/1 | 24,79/24,03/23,12 bis 24,79/24,03/23,12 |
| 14 | `VerschiedenePaarlisten` | vorherige Paarliste verwenden | zwei erwartete Paare durch eines ersetzt | 1/1 | 24,79/24,03/23,12 bis 24,57/24,00/23,11 |
| 15 | `EigentumGleicherPaare` | gleiche Paare auf erste Liste verweisen | fremde Schreibmarke der zweiten Beziehung | 1/1 | 24,57/24,00/23,11 bis 24,57/24,00/23,11 |
| 16 | `EigentumGemischterPaare` | gemischte Navigationen bei identischen Paaren auf erste Liste verweisen | Schreibmarke in geteiltem Puffer | 1/1 | 24,57/24,00/23,11 bis 24,57/24,00/23,11 |
| 17 | `Eigenstaendig` | Paarpuffer zwischen Aufrufen teilen | zweiter Aufruf überschreibt QF0 | 20/20 | 24,57/24,00/23,11 bis 24,57/24,00/23,11 |
| 18 | `ArgumenteUnveraendert` | ersten Knotennamen nach Erfolg ersetzen | Knoten nach Aufruf verändert | 20/20 | 24,57/24,00/23,11 bis 24,57/24,00/23,11 |
| 19 | `GemeinsameArgumente/false/Erfolg/Knoten` | geteilten ersten Knotennamen mit N überschreiben | Schreibkonflikt im gemeinsamen Knoten | 20/20 Detektor, 20/20 Test-FAIL | 18,72/19,84/21,38 bis 18,72/19,84/21,38 |
| 20 | `GemeinsameVerschiedeneWerte/Knoten/2` | Set und Kardinalität des Vorgängers liefern | N1 trägt fremdes Ziel und falsche Kardinalität | 20/20 | 24,57/24,00/23,11 bis 24,57/24,00/23,11 |
| 21 | `Parallel` | globalen Paarpuffer in allen Aufrufen beschreiben | Schreibkonflikt im Paarpuffer | 20/20 Detektor, 20/20 Test-FAIL | 18,72/19,84/21,38 bis 18,02/19,67/21,31 |


**Vorproben nach dem Schnitt.** Messender ist der Implementer. Jede Vorprobe verwendet ein frisches Archiv der Eingaben aus der Dockerfile-Stufe source (`src`, `tests`, Handbuch, `go.mod` und `go.sum`) auf `9ffd46de`. Die im Image enthaltenen Quellen und Tests werden vor dem Entpacken entfernt. Unter der Rechnersperre und im begrenzten systemd-Scope baut das Race-Image mit lokalem `go1.27.1`, unverändertem Modulstand und leerem GOCACHE. Für alle Pakete gilt `CGO_ENABLED=1 go test -race -count=1 -trimpath -buildvcs=false ./...` ohne Netzwerk und Mount. Der Container meldet vier Kerne als CPU-Quote, 4294967296 Bytes RAM und null Swap im Kontrollsystem. Die Last vor und nach dem Lauf stammt vom Host. Die Tabelle gibt die Zeiten je Paket in Sekunden wieder.

Archiv SHA-256 `33245dd4a1e59d8f39019fd8bc1e4c1997d647f50622fbc3e29a6dbb27bf7abc`. Die fünf Pakete ohne Testdatei liefern in jeder Messung die Meldung `no test files`.

| Lauf | Beginn MEZ | Ende MEZ | Last vorher | Last nachher | Paketurteil |
|---|---|---|---|---|---|
| 1 | 16:02:36 | 16:23:04 | 18,02/19,67/21,31 | 13,83/18,62/19,77 | 48/48 |
| 2 | 16:24:53 | 16:47:11 | 24,59/20,07/20,10 | 20,41/19,84/21,82 | 48/48 |
| 3 | 17:24:47 | 17:43:26 | 13,68/17,46/20,08 | 10,63/11,34/15,00 | 48/48 |

| Paket | Vorprobe 1 | Vorprobe 2 | Vorprobe 3 |
|---|---:|---:|---:|
| `src/adapters/driven/audit` | 13,578s | 11,767s | 10,083s |
| `src/adapters/driven/blobs` | 1,715s | 1,686s | 1,596s |
| `src/adapters/driven/clock` | 1,750s | 1,865s | 1,823s |
| `src/adapters/driven/httpupstream` | 1,623s | 1,773s | 1,749s |
| `src/adapters/driven/odata` | 1,025s | 1,020s | 1,027s |
| `src/adapters/driven/odata/batchcodec` | 20,189s | 22,343s | 23,298s |
| `src/adapters/driven/odata/csdl` | 286,432s | 285,948s | 284,467s |
| `src/adapters/driven/odata/csdlv2` | 190,073s | 190,495s | 182,574s |
| `src/adapters/driven/odata/jsoncodec` | 35,482s | 38,068s | 36,650s |
| `src/adapters/driven/odata/jsoncodecv2` | 101,896s | 105,710s | 97,219s |
| `src/adapters/driven/odata/urlparser` | 51,040s | 54,573s | 53,650s |
| `src/adapters/driven/odata/urlparserv2` | 11,276s | 10,862s | 10,473s |
| `src/adapters/driven/sqlite` | 115,548s | 141,787s | 107,098s |
| `src/adapters/driven/telemetry` | 107,376s | 99,559s | 98,944s |
| `src/adapters/driving/admin` | 140,965s | 148,603s | 152,467s |
| `src/adapters/driving/admin/tokenentropie` | 13,683s | 19,751s | 13,664s |
| `src/adapters/driving/cli` | 2,107s | 2,118s | 2,103s |
| `src/adapters/driving/httpodata` | 32,600s | 41,991s | 38,127s |
| `src/bootstrap` | 471,464s | 490,322s | 447,034s |
| `src/bootstrap/ablage` | 77,728s | 75,898s | 76,929s |
| `src/bootstrap/abnahme` | 168,782s | 171,719s | 165,437s |
| `src/bootstrap/bootstraptest` | ohne Tests | ohne Tests | ohne Tests |
| `src/bootstrap/codecvertrag` | 50,874s | 61,814s | 61,426s |
| `src/bootstrap/main` | ohne Tests | ohne Tests | ohne Tests |
| `src/hexagon/model` | 257,175s | 270,315s | 267,853s |
| `src/hexagon/model/beziehungvertrag` | 334,190s | 373,503s | 323,007s |
| `src/hexagon/model/rueckgabesymbole` | 109,569s | 162,408s | 106,385s |
| `src/hexagon/model/rueckgabetest` | ohne Tests | ohne Tests | ohne Tests |
| `src/hexagon/model/rueckgabezeichen` | 87,184s | 124,295s | 78,774s |
| `src/hexagon/ports/inbound` | 1,014s | 1,017s | 1,009s |
| `src/hexagon/ports/outbound` | 1,045s | 1,077s | 1,041s |
| `src/hexagon/ports/outbound/outboundtest` | ohne Tests | ohne Tests | ohne Tests |
| `src/hexagon/ports/support` | 1,307s | 1,252s | 1,159s |
| `src/hexagon/ports/support/supporttest` | 6,733s | 5,856s | 4,394s |
| `src/hexagon/ports/support/tlstest` | 1,011s | 1,021s | 1,010s |
| `src/hexagon/services/baselineimport` | 91,176s | 111,571s | 75,994s |
| `src/hexagon/services/hybrid` | 6,585s | 4,799s | 3,919s |
| `src/hexagon/services/hybrid/policy` | 7,990s | 8,571s | 6,430s |
| `src/hexagon/services/inspection` | 4,990s | 5,266s | 4,369s |
| `src/hexagon/services/maintenance` | 1,809s | 1,833s | 1,793s |
| `src/hexagon/services/mock` | 508,343s | 519,623s | 422,678s |
| `src/hexagon/services/record` | 6,012s | 4,453s | 4,050s |
| `src/hexagon/services/record/capture` | 20,657s | 24,192s | 18,556s |
| `src/hexagon/services/replay` | 69,100s | 73,049s | 53,810s |
| `src/hexagon/services/replay/begrenzt` | 1,011s | 1,012s | 1,012s |
| `src/hexagon/services/session` | 13,129s | 15,132s | 10,423s |
| `src/hexagon/services/snapshot` | 1,435s | 1,450s | 1,268s |
| `src/hexagon/services/workspace` | 21,988s | 26,234s | 16,172s |
| `tests/e2e` | 1,204s | 1,290s | 1,199s |
| `tests/e2e/fixture` | ohne Tests | ohne Tests | ohne Tests |
| `tests/e2e/uebergang` | 1,548s | 1,733s | 1,435s |
| `tests/integration` | 120,409s | 125,566s | 122,113s |
| `tests/lasttest` | 128,087s | 120,913s | 124,625s |

**Entscheidung zur Runner-Größe.** Im ersten Lauf verursachen 471,464 s in `src/bootstrap` und 508,343 s in `src/hexagon/services/mock` zwei Meldungen an den Planner nach `SPEC-122` Nr. 5. Der User hält die bestehende Runner-Größe auf die Frage nach `SPEC-217` Nr. 5 c am 30.12.2026 bei. Die Integrationsrolle liest die Paketzeilen nach dem autorisierten Push in der CI.

Die zweite Messung überschreitet die Planermarke im Bootstrap und im Mock erneut. In der dritten Messung ist der größte Wert außerhalb der Modellgruppe mit 447,034 s im Bootstrap. Die wiederholten Befunde lagen dem Planner vor. Die Grenzwerte und Runner-Größe gelten unverändert.

**Abstand der Modellpakete.** Die vier Pakete mit Testdateien liegen in allen drei Durchgängen unter 450 s. Der kleinste gemessene Abstand zur Planermarke ist 76,497 s und zur Paketgrenze von 600 s 226,497 s. Der Zeit-Fänger und die vier Speicher-Fänger im Quellpaket bestehen einzeln je 3/3 parallele Vorproben anhand der Paketzeile. Der Integrationsschritt liest die CI-Zeile auf dem integrierten Stand nach. Das ursprüngliche Fehlersignal in der CI bleibt bis zu diesem Abgleich im Carveout.

**Größenmessung und Pfadkontrolle.** Gegen die Basis aus dem Block in §4 misst der Implementer mit `git diff --numstat` über beide dort genannten Pfade 1 + 1 = 2 Zeilen bei aktiver Rename-Erkennung. Der erste Commit zeigt R100, über beide Commits ergibt sich R099. Alle weiteren Eingaben von `source` stimmen bytegleich mit der Schnittbasis überein. Das unveränderte Prüfset aus Paging und den beiden Rückgabepaketen bleibt am Ort. Eine zweite Teilung ist nach den Paketzeiten nicht erforderlich.

**Gate-Messung mit ausgeschalteter Umzugserkennung.** Der Sensor zählt gemäß `SPEC-128` Nr. 4 die gesamte Datei auf beiden Pfaden. `git diff --numstat --no-renames c47309f1..95ac9b27` über die beiden Pfade in §4 liefert 1600 Löschungen und 1600 Einfügungen. Mit der Größenmarke von 1100 liegt der Befund bei 3200 Zeilen. Die Messung mit Umzugserkennung nennt allein die inhaltliche Differenz. Der Block in §4 trägt den vollen Messwert und den Grund für die Überschreitung. Die ursprüngliche Schätzung und die Marke bleiben erhalten.

**Erstes Vollgate auf `95ac9b27`.** Der Implementer fuhr am 30.12.2026 zwischen 17:51:16 und 18:24:41 MEZ unter der Rechnersperre `make -k -j1 gates`. Last vor dem Lauf 5,42/7,67/11,97 und nachher 6,31/6,48/8,28. Exit 2. Die Sensoren `docs-check` und `groessenmarke` meldeten den fehlenden zweiten ADR-Link in der Architect-Entscheidung bzw. die offene Überschreitung. Der Nachzug erhält den Link an der ersten Erwähnung und fügt den erklärten Messwert in §4 ein. Die frischen Stufen `test` und `race` bestanden nach 537,6 s und 1156,5 s. Das Quellpaket meldete 227,837 s und das Beziehungspaket 327,215 s, die beiden Testpakete der Rückgabe 169,323 s und 150,200 s. Das Bootstrap-Paket bestand in 385,004 s, Mock in 404,916 s. Die Paketzeiten bleiben im Runner nachzulesen.

**Code-Review:** `2026-12-30-slice-race-laufzeit-beziehungen-review` · Übergabe an den Verifier.
**Verifikation:** `2026-12-30-slice-race-laufzeit-beziehungen-verifikation`

## 4. Trigger

**Namensinventar vor dem Umzug.** Der Planner fuhr auf der Quelle `943ecd54` den Modellbaum mit `go test -count=1 -json ./src/hexagon/model/...`. Der Implementer hat die JSON-Ereignisse auf Anzahl, Namen und Urteil abgeglichen. In 146,688 s bestanden alle 1217 Test- und Untertestnamen, davon 443 Funktionen auf der ersten Ebene. Die 21 Beziehungstests tragen 784 Namen mit Untertests. Die vier Untertestgruppen Binding, PartnerUntauglich, GemeinsameArgumente und GemeinsameVerschiedeneWerte tragen 37, 23, 609 und 98 Namen samt Eltern. Jede weitere Funktion der Datei hat genau einen Namen. Alle 15 Paging-Namen und TestLiesRueckgabeZeit bestanden. SHA-256 der sortierten Zeilen aus Name, Leerzeichen, Urteil, Leerzeichen, Anzahl und LF ohne Paketspalte: `d5ae678ef5ec3b533c22fab8ff4f109df52e8d868a91a6c84b4f7563eba63a52`. Der gesonderte Detektorlauf im Ursprungspaket ist ein Zeitprofil, die Vergleichsbasis ist der gesamte Modellbaum ohne Detektor. Seine drei weiteren Namen TestLiesRueckgabeErschoepfendSymbole, TestLiesRueckgabeErschoepfendZeichen und TestLiesRueckgabeErschoepfendStruktur stammen aus den vorbestehenden Unterpaketen rueckgabesymbole und rueckgabezeichen. Der isolierte Detektorlauf erreicht nur das Ursprungspaket. Alle 1214 dort ermittelten Tests bestanden.

**Startprüfung auf c47309f1.** Acht von zehn Zeilen tragen Go-Tests. Der reine Umzug erhält alle 21 Funktionen. Die einzige erwartete inhaltliche Änderung ist die Paketzeile. Die Datenbasis der Welle W9 folgt dem Umzug. Zeitscheiben und Expand bearbeiten andere Dateien im Modell, ihre Integration erfordert eine erneute Laufzeitprüfung. SAP lässt die Beziehungsdatei frei. Die beiden abgeschlossenen Geber liegen in done/. Die Messung zählt Einfügungen und Löschungen einschließlich Tests gegenüber der Basis über beide Pfade mit git diff --numstat.

```groessenmarke
pfad: src/hexagon/model/beziehung_test.go
pfad: src/hexagon/model/beziehungvertrag/beziehung_test.go
produktcode: 0
fakes: 0
basis: c47309f1
schaetzung: 805
marke: 1100
ueberschreitung: 3200 | Der Sensor misst den geschlossenen Wechsel der 1600 Testzeilen ohne Rename-Erkennung als vollständige Löschung und Einfügung. Der bytegleiche Funktionsbestand trägt alle 21 unveränderten Tests. Seine gemeinsame Datei bewahrt die geteilten Hilfen und Orakel nach SPEC-122 Nr. 11 c.
```



Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): [`slice-expand-bausteine`](../done/slice-expand-bausteine.md) und [`slice-v2-paging-modi`](../done/slice-v2-paging-modi.md) liegen in `done/` und sind auf `main` aufgenommen. Die spätere reguläre Priorisierung weist nach der vom User bestimmten Pause einen freien Worktree-Platz zu. Die Closure der beiden aktiven Slices löst keinen Start aus. Der Planner prüft die tatsächliche aufgenommene Snapshot-Lieferung und jedes Modell-Slice mit möglicher Kollision (`SPEC-128` Nr. 11), insbesondere die Datenbasis der Welle W9 [`slice-v2-datenbasis-ohne-bedingung`](../in-progress/slice-v2-datenbasis-ohne-bedingung.md), dessen Erweiterung den Beziehungsresolver und vorhandene Fänger berührt. Der Paketschnitt kommt vor einer kollidierenden weiteren Beziehungs-Fänger-Arbeit; der Bedarfspfad behält bei später konkurrierender Arbeit Vorrang. Die Snapshot-Lieferung ist geschlossen und lokal integriert. Die Messform und Fänger-Inventare werden auf der tatsächlichen Basis festgestellt; die Größenmarke setzt der Planner vor Code nach `SPEC-128` Nr. 1/2 oder nennt die Geltungsgrenze mit Grund. Noch keine Marke und kein Block am offenen Plan.

**Re-Evaluierungs-Trigger [ADR-0007](../../adr/0007-race-detektor-im-gate.md):** Ausgelöst durch die beiden CI-Versuche zu `be4ee7d4` und die beiden lokalen Paketabbrüche in §1. Geprüft durch den Architect auf `c47309f1` am 30.12.2026, Entscheidung und Messvorbehalt in §3. Der User hat den Modell-Zeitgrenzenbefund ausdrücklich priorisiert. Der tatsächliche Abstand wird je Paket belegt. Der [Carveout CO-041](../../carveouts/CO-041-race-gate-rot-in-der-ci.md) hat seinen eigenen Auflösungstrigger.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` wenn die gemessenen Testzeiten einen anderen, eigenständig lieferbaren Paketschnitt nötig machen oder ein nach `SPEC-128` Nr. 1 nötiger Schnitt vor Code die Gruppe verändert. Der Planner schreibt vor Code den konkret betroffenen Teil mit Pfaden; kein nachträglicher Schnitt der A-Lieferung.
- `in-progress` → `open` wenn die vorhandenen Regeln aus `SPEC-122` Nr. 11 für eine benötigte Aufteilung oder einen Zeit-Fänger keine Entscheidung tragen, oder eine Kollision im geplanten Pfadbereich die Arbeit blockiert. Adresse bei Vertragsfragen Architect, bei Reihenfolge/Schnitt Planner (§6).

## 5. Closure-Trigger


Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

DoD vollständig, `make gates` grün, unabhängiger Review und Verifikation ohne offenes HIGH oder MEDIUM, Closure-Notiz mit Lerneintrag in §7.

## 6. Risiken und offene Punkte


Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- Der gemessene Abstand ist auf wechselnden Hosts und unter Last verschieden — **Ausgang:** weiter offen. Drei lokale Vorproben unter der Marke in der Modellgruppe, CI-Messung am integrierten Stand bleibt beim Planner.
- Hilfen könnten beim Paketwechsel andere Fälle ausführen oder der Umzug könnte relative Pfade/Treiber verlieren — **Ausgang:** entfallen. Namens- und Urteilsabgleich, Dateiinventar und alle 21 Rotvarianten in §3 belegen die Zusagen.
- Neue Parallelität zwischen zwei Testprozessen könnte eine Zeitmessung des Ursprungspakets rot machen; der bekannte Fänger dort ist `TestLiesRueckgabeZeit` — **Ausgang:** entfallen. Alle drei gemeinsamen Paketläufe bestehen. Messform und Fängerquote stehen in §3.
- Der erste Schnitt könnte zu wenig Paketzeit abtragen oder mit einer anderen Modell-Lieferung kollidieren — **Ausgang:** entfallen. §3 belegt Abstand und den einzigen geänderten Testpfad. Weitere Modelländerungen brauchen die Integrationsprüfung.
- Prozessgrenze nach `SPEC-122` Nr. 11 i — **Ausgang:** entfällt als offene Vertragsfrage, der Architect bestätigt das akzeptierte Negativ auf `c47309f1`. Ein nicht zugesagtes Rennen zwischen nachlaufender Goroutine im Ursprung und Zielprozess bleibt unsichtbar. Von zwei Startstellen mit zugesagten geteilten Argumenten bleiben beide einschließlich ihrer sämtlichen Zugriffe innerhalb des Zielprozesses. Die tatsächliche Übernahme belegen die Prozess- und Wirkungsproben in §3.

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

**Closure (Planner, 30.12.2026).** Auf dem Zweig mit Basis main `414eb149` liegen die 21 Beziehungsprüfungen im eigenen Testpaket. §3 belegt drei gemeinsame Race-Läufe unter 450 s je Modellpaket und die 21 Rotproben. Review `01c562c3` und Verifikation `1108876d` bestätigen den Umzug.

**Lerneintrag.** Für weitere Paketwechsel die Namens- und Ergebnislisten je Prozess vor dem Zusammenführen prüfen. Die vereinigte Liste allein erkennt eine Ausführung im falschen Prozess nicht. Die Wirkungsprobe an beiden Startstellen belegt die gemeinsame Nutzung der Argumente innerhalb des Zielprozesses.

**Integration (Planner).** Für `BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze` beide CI-Versuche und lokale Abbrüche aus §1 als zusammengehörigen Modellbefund abgleichen. Roadmap und Register nachziehen, Vollgate und CI-Paketzeiten gemäß §2 prüfen und CO-041 bei erfülltem Trigger auflösen.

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

**Vorgelagert — offene Beobachtungen sichten:** am 23.12. auf `05cd0225` gesichtet; `BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze` (9 Belegdateien auf `fb809cfb`) ist der Anlass; der A-Closure-Beleg ist `evidence/slice-expand-bausteine.md`, der zusätzliche Snapshot-Beleg entsteht bei dessen Closure, einmal je Vorgang. `BEO-REPO/anpassung-eines-bestehenden-tests-lockert-seinen-faenger` (6×), `BEO-REPO/gate-lauf-stufen-aus-dem-schicht-cache` (23×), `BEO-REPO/rate-ohne-detektor-schwankt-mit-der-last` (15×) tragen die unveränderten Fänger, frischen Läufe und Last-/Rotratenbelege. Der Planner sichtet erneut beim Start.

Alle berührten Sub-Areas GF.
