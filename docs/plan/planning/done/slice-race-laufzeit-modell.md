# Slice slice-race-laufzeit-modell: Die Pakete, die auf dem Runner die Marke von 450 s unter dem Detektor reißen, bekommen Abstand zur Zeitgrenze

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** ohne Welle. Die Closure-Bedingung ist die DoD dieses Slice; der grüne Lauf auf dem Runner ist der Auflösungs-Trigger von [CO-040](../../carveouts/done/CO-040-race-gate-rot-in-der-ci.md) und keine Welle (Baseline-Regelwerk `modul-06-roadmap.md` §Wann Arbeit eine Welle braucht). Nachfolger von [slice-race-laufzeit](../done/welle-betrieb/slice-race-laufzeit.md).

**Bezug:** `LH-QA-06` (Reproduzierbarkeit der Prüfläufe), `LH-RB-03` (Docker-basierte CI), [ADR-0007](../../adr/0007-race-detektor-im-gate.md) (Race-Detektor als Gate; der Re-Evaluierungs-Trigger „ein Paket erreicht die 10 Minuten ohne Rennen“ ist eingetreten, §6), [CO-040](../../carveouts/done/CO-040-race-gate-rot-in-der-ci.md), Register `BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze`.

**Berührte Spec-Stellen:** `SPEC-122` Nr. 5 (Zeitgrenze, Marke und *Nicht mit einer höheren Grenze* bleiben unverändert; ein Test, der Zeit misst, nennt die Rolle des Architect, nach dem Review) und Nr. 11 (Aufteilung; Nr. 11 d um die Hilfspakete `model/rueckgabetest` und `admin/admintest`, neu Nr. 11 j *Teilen eines Tests*; beides vom Architect vor dem Code; Nr. 11 j um *Fänger, die Zeit messen* nach dem Review) · `SPEC-217` Nr. 5 c (eine Vorprobe belegt keinen Abstand auf dem Runner, nach dem Review) · die Zusagen der Tests, die umziehen oder sich ändern, bleiben unverändert.
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie.

**Verantwortlich:** pt9912 (Zweig `slice-race-laufzeit-modell`).

**Autor:** pt9912 (Planner). **Datum:** 2026-12-01.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Unter dem Detektor liegt jedes Paket, das Tests von `src/hexagon/model` (Teil A) oder von `src/adapters/driven/odata/csdlv2` und `src/adapters/driving/admin` (Teil B) trägt, unter 450 s, ohne dass ein Fänger weniger fängt. Zielwert und Messform sind die von [slice-race-laufzeit](../done/welle-betrieb/slice-race-laufzeit.md) (Entscheidung des Users vom 2026-11-29, Antwort „a“): die Marke aus `SPEC-122` Nr. 5, in der Form von `SPEC-217` Nr. 5 c; die Zeitgrenze von 10 Minuten je Paket bleibt. Jene Entscheidung sagt auch, dass nachgebessert wird, sobald die Ausgabe auf dem Runner Enge zeigt; das ist hier der Fall.

**Ausgangslage.** [Lauf 46641764187](https://github.com/pt9912/odata-recorder/actions/runs/46641764187) auf `cf0b5859`: `make test-race` rot, allein `src/hexagon/model` (600,061 s, `panic: test timed out after 10m0s`, laufend `TestLiesRueckgabeErschoepfend` seit 5 m 43 s), keine Meldung `DATA RACE`. Zeiten aus den Logs, je Zeile ein Lauf auf dem Runner mit 4 Kernen, in Sekunden, vom Planner gelesen:

| Lauf | Stand | Stufe `race` | `model` | `csdlv2` | `driving/admin` | `driven/telemetry` |
|---|---|---|---|---|---|---|
| [46620961493](https://github.com/pt9912/odata-recorder/actions/runs/46620961493) | `69f15963` | 604,4 | 265,7 | 202,6 | 170,0 | 133,6 |
| [46630972235](https://github.com/pt9912/odata-recorder/actions/runs/46630972235) | `8be23490` | 753,8 | 297,8 | 268,4 | 248,2 | 198,9 |
| [46587872208](https://github.com/pt9912/odata-recorder/actions/runs/46587872208) | `a313251b` | 1013,4 | 419,9 | 379,7 | 344,0 | 272,1 |
| [46533503852](https://github.com/pt9912/odata-recorder/actions/runs/46533503852) | `17c2f104` | 1011,6 | 420,4 | 378,9 | 339,6 | 264,2 |
| [46641764187](https://github.com/pt9912/odata-recorder/actions/runs/46641764187) | `cf0b5859` | 1328,5 (rot) | über 600 | **481,8** | **470,7** | 416,5 |

Zwischen `8be23490` (grün) und `cf0b5859` (rot) ändert sich unter `src/`, `tests/`, `tools/`, `harness/` und am `Dockerfile` nichts (`git diff`, leer): der Unterschied dieser zwei Läufe kommt nicht aus dem Code. Die Stufe `test` brauchte im roten Lauf 633,4 s, im Lauf auf `69f15963` 302,6 s. Die Werte sind Einzelläufe auf wechselnden Maschinen; sie belegen weder eine Ursache noch eine Zu- oder Abnahme durch Code (`AGENTS.md` §3.10). Im roten Lauf liegen auch `csdlv2` und `driving/admin` über 450 s: nach `SPEC-122` Nr. 5 ein Befund an den Planner, deshalb Teil B.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Eine Anhebung der Zeitgrenze (`-timeout`), ein ausgenommenes Paket, ein entfallener Test, Pakete unter dem Detektor nacheinander oder ein anderer Runner — Lockerung (`AGENTS.md` §3.6, `SPEC-122` Nr. 5) bzw. nicht gewählte Wege aus `SPEC-217` Nr. 5 d; jede davon ist eine Frage an den User.
- Weniger Fälle in `make test`, also ohne Detektor — dort bleibt jede Menge vollständig.
- Eine Änderung am Verhalten des Produkts oder eine Naht im Produktcode für schnellere Tests (`SPEC-122` Nr. 11 b) — der Slice ändert Tests und, falls nötig, Verträge des Gates.
- Die übrigen Pakete (`driven/telemetry` im roten Lauf 416,5 s, `driven/odata/csdl` 329,6 s, `src/bootstrap` 288,2 s) — sie liegen auch im roten Lauf unter 450 s; ihr Abstand bleibt in `BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze`.
- Die Nullprobe des Mutationslaufs im Paket `model` — [slice-mutationslauf-modulwurzel](../open/slice-mutationslauf-modulwurzel.md).
- Die laufenden Slices von `welle-odata-v2` ([slice-v2-adresse-schluessel](../done/slice-v2-adresse-schluessel.md), [slice-v2-funktionsimport](../done/slice-v2-funktionsimport.md)) — sie behalten ihren Gegenstand; ihre Zweige werden von hier aus nicht geändert.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst — die
Gate-Läufe und die fünf Closure-Pflichten darunter zählen nicht mit.

- [x] **Teil A, `src/hexagon/model`** (`LH-QA-06`): in drei Läufen der Form von `SPEC-217` Nr. 5 c (4 CPUs, 4 GiB, ohne Netz, leerer Bau-Cache, alle Pakete in einem Aufruf) liegt jedes Paket mit Tests des heutigen `model` unter 450 s; §3 nennt je Lauf die Zeiten, die Last vor und nach dem Lauf und den Messenden, dazu die Zeit je Test unter dem Detektor vor und nach der Änderung und die Projektion auf den roten Lauf (§3, *Messung*).
- [x] **Teil B, `csdlv2` und `driving/admin`** (`LH-QA-06`): dasselbe für jedes Paket mit ihren heutigen Tests, mit Projektion.
- [x] **Die Fänger fangen unverändert:** Namen und Ergebnisse aller Tests und Untertests sind vorher und nachher gleich (`SPEC-122` Nr. 11 h; einzige Ausnahme die Teilung nach Nr. 11 j), jede Menge führt mit und ohne Detektor (`make test-race`, `make test`) dieselben Fälle wie vorher, und je geändertem oder umgezogenem Fänger ist eine Mutation rot gesehen. Keine Menge läuft durch diesen Slice unter dem Detektor kürzer.
- [x] `make gates` grün; `test` und `test-race` liefen frisch, der Report nennt die Stufen aus dem Cache.
- [x] Review und Verifikation, Reports unter `docs/reviews/` (kein Self-Review).
- [x] Doku-Update, falls ein Vertrag nach der Änderung zu viel oder zu wenig sagt (`SPEC-122`, Pfade umgezogener Tests).
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register (`../observations/`) fortgeschrieben.
- [x] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [x] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen (nächste Welle-Closure).

## 3. Plan (vor Code)

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8,
nicht die Antwort: Pfad-Berührung ist nicht hinreichend, und eine
Aussagen-Berührung steht hier gar nicht.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/hexagon/model/rueckgabetest/` | neu (Hilfspaket) | Orakel der Grammatik (`OrakelZeilen`, `PreferOrakel`, `preferOrakelZeile`, die vier Ausdrücke), `AlsRunen`, `Erschoepfend`, `folgenParallel`, `SummeHoch`, einmal, nicht kopiert (Teil A) |
| `src/hexagon/model/rueckgabezeichen/`, `src/hexagon/model/rueckgabesymbole/` | neu | die drei Mengen von `TestLiesRueckgabeErschoepfend` als eigene Testfunktionen: die Zeichenmenge allein in `rueckgabezeichen`, die Symbolmenge und die Strukturmenge in `rueckgabesymbole` (`SPEC-122` Nr. 11 j) |
| `src/hexagon/model/rueckgabe_test.go`, `src/hexagon/model/vorbedingung_test.go` | update | die übrigen Tests bleiben im Paket und nutzen das Hilfspaket; `AlsRunen` steht dort, weil auch `vorbedingung_test.go` es ruft (Teil A); `TestLiesRueckgabeZeit` misst gegen Last fest (Z6, `SPEC-122` Nr. 11 j), Grenze, Längen und Formen bleiben |
| `src/hexagon/ports/outbound/outboundtest/metadata_codec_v2_vertrag.go` (`zeileV2A4`) | update, zuletzt und in eigenem Commit | die großen Dokumente laufen auf denselben Arbeitern wie die kleinen (Teil B, `csdlv2`) |
| `src/adapters/driving/admin/tokenentropie/` | neu; `TestEntropieDerPositionen` zieht aus `tokendatei_zusagen_test.go` um, zuletzt und in eigenem Commit | Teil B (§4), `SPEC-122` Nr. 11; statt einer Dateigruppe (§6, Punkt *Weg 3*): der Test ruft allein `admin.LadeToken` und die Standardbibliothek, braucht keine Hilfe und kein Hilfspaket |
| der Test zum Importverbot in `src/bootstrap/` | update | `rueckgabetest` mit Teil A; `admintest` steht in der Liste, ohne zu bestehen (Vertrag und Test nennen es, §6) |
| `harness/vertraege/SPEC-122-test-race.md` | update (Architect, vor dem Code) | Nr. 11 d und Nr. 11 j |
| Produktcode, `Dockerfile`, `harness/mk/`, `tools/` | **unverändert** | §1; eine nötige Änderung dort ist eine Rückgabe an den Planner (Übergangsregeln Nr. 7) |

**Messung (vor dem ersten Umbau).** Je Test der drei Pakete die Zeit unter dem Detektor (`go test -race -count=1 -trimpath -buildvcs=false -json`, 4 CPUs, 4 GiB, ohne Netz) und je Paket die Zeit in der Form von `SPEC-217` Nr. 5 c, dazu die Liste der Namen nach `SPEC-122` Nr. 11 h; Last vor und nach jedem Lauf, Messender. Die lokale Messform bildet den Runner nicht ab (bei [slice-race-laufzeit](../done/welle-betrieb/slice-race-laufzeit.md) lag `src/bootstrap` lokal bei 377,6 bis 402,1 s und auf dem Runner bei 157,8 s); ein lokaler Wert unter 450 s belegt allein deshalb nichts über den roten Lauf. Deshalb die **Projektion**: *k* = die höchste der Zahlen „Zeit im roten Lauf ÷ lokale Zeit vorher“ von `csdlv2`, `driving/admin` und `driven/telemetry`; je Paket aus Teil A und B steht *k* × lokale Zeit nachher im Plan. Die Projektion ist eine Schätzung aus verschiedenen Ständen und Maschinen und kein Beleg; liegt sie bei 450 s oder darüber, geht das vor dem Handoff mit den Zahlen an den Planner (§6).

**Messung des Architect** (2026-12-01, Stand vor jedem Umbau; `golang:1.27.1-trixie`, 4 CPUs, 4 GiB, ohne Netz; je **ein** Lauf, jedes Paket allein, also **nicht** die Form von `SPEC-217` Nr. 5 c; Last des Hosts mit 20 Kernen zwischen 6,4 und 3,2; Größenordnung, kein Beleg im Sinn von `AGENTS.md` §3.10):

| Paket | Zeit | davon |
|---|---|---|
| `model` (337 Tests) | 173,5 s | `TestLiesRueckgabeErschoepfend` 78,9 s; `TestTextSpeicher` 16,6 s; `TestRedigiereBodyURLSpeicher` 12,6 s; `TestBodySpeicher` 11,8 s |
| `csdlv2` | 121,9 s | allein `TestVertrag` (120,8 s): darin A4 68,6 s, D10 15,8 s, D9 12,6 s |
| `driving/admin` (358 Tests) | 105,8 s | kein Test ab 10 s; 23 zwischen 1 und 10 s mit zusammen 83 s |

- Wo die Zeit in `TestLiesRueckgabeErschoepfend` liegt (Längen verkürzt auf 5, 6, 6): ganz 9,6 s; ohne Orakel 0,29 s; ohne Leser 8,1 s; ohne den gemeinsamen Zähler 8,0 s; allein der Erzeuger 0,07 s. Die Kosten sind das Orakel (reguläre Ausdrücke unter dem Detektor), nicht die atomaren Zähler.
- Eine Abkürzung ohne Änderung am Orakel (`alsRunen` ohne Umkopieren bei ASCII), zwei Läufe je Seite: 8,9 und 8,2 s gegen 8,2 und 7,9 s, in der Streuung. Kein Hebel.
- `zeileV2A4` mit den großen Dokumenten auf denselben Arbeitern wie die kleinen, in einer Wegwerfkopie: A4 70,5 s auf 31,9 s bei gleicher Rechenzeit (92 und 98 s), grün. Auf einem ausgelasteten Runner ist der Unterschied vermutlich kleiner.

**Hebel (vom Architect entschieden, alle ohne Verlust eines Falls):**

1. **Teil A:** `TestLiesRueckgabeErschoepfend` an seinen drei Mengen in drei Testfunktionen teilen (`SPEC-122` Nr. 11 j) und auf zwei Testverzeichnisse verteilen; Orakel und Hilfen in `model/rueckgabetest`. Alle anderen Tests bleiben in `model`. Der Aufruf von `LiesRueckgabe` läuft weiter aus mehreren Goroutinen (Z5). Die ganze Datei umzuziehen reicht nicht verlässlich: der eine Test lief im roten Lauf über 343 s, ohne zu enden. Erwartung, kein Beleg: je neues Paket etwa 25 bis 55 s lokal allein, `model` etwa 95 s.
2. **Teil B, `csdlv2`:** `zeileV2A4` parallelisieren wie gemessen; keine Teilung. Reicht es nicht, dieselbe Behandlung für D10 und D9. Die Suite ist ein Test; sie wird nicht geteilt, ohne dass die Zahlen es verlangen.
3. **Teil B, `driving/admin`:** aufteilen nach `SPEC-122` Nr. 11 (viele kleine, serielle Tests; ein Teil des Pakets in ein Verzeichnis darunter reicht, gebraucht werden gegenüber dem roten Lauf rund 5 %, mit Abstand mehr). Gelesen, nicht gebaut: `imports_*_test.go` und `workspaces_*_test.go` nennen keine Funktion und keinen Typ aus `export_test.go`; die zwei Methoden darin prüft der Implementer.

Weniger Fälle unter dem Detektor sind **nicht** nötig und in diesem Slice nicht freigegeben. Reicht ein Paket mit diesen Wegen und weiterem Aufteilen nach Nr. 11 nicht, greift die Rückführung aus §4.

**Zusage · Fänger** (`AGENTS.md` §3.15; „Nr.“ der Zusagen meint `SPEC-122`; vom Implementer fortgeführt):

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| Z1a | die Mengen, die die Zeit trugen, laufen nicht mehr im Prozess ihres Pakets: die drei Mengen von `TestLiesRueckgabeErschoepfend` nicht in `model`, `TestEntropieDerPositionen` nicht in `driving/admin` | `go test -list .` je Paket vorher und nachher, die Spalte des Pakets gezählt (anders als Nr. 11 h) | ein Test zurück in sein altes Paket: dessen Liste weicht ab | andere |
| Z1b | jedes Paket mit Tests der drei Pakete liegt in der lokalen Messform unter 450 s | drei Läufe; Beleg ohne Trennkraft, denn der Stand vorher liegt ebenso darunter | kein Fänger | andere |
| Z1c | Abstand unter 450 s auf dem Runner | keiner; akzeptiertes Negativ mit Grund, Folge und Maß in §6 (*Abstand auf dem Runner*) | — | andere |
| Z2 | Namen und Ergebnisse aller Tests und Untertests unverändert, bis auf die Teilung nach Nr. 11 j (ein Name wird drei) | Vergleich der Listen | eine Datei beim Umzug ausgelassen: Liste weicht ab | andere |
| Z3 | jede erschöpfende Menge führt ohne Detektor dieselben Fälle | die Zählungen in den Tests | eine kürzere Länge: Zählung rot | andere |
| Z4 | ein geänderter oder umgezogener Fänger fängt dasselbe | je Fänger eine Mutation am Produktcode, rot gesehen, in `make test` und unter dem Detektor | je Menge eine Verletzung, die allein in ihr liegt | andere |
| Z5 | der Detektor sieht weiter den Produktcode, den der Test vorher nebenläufig rief | Vergleich, welche Funktion unter dem Detektor aus mehreren Goroutinen läuft | der Aufruf läuft nach dem Umbau nur noch aus einer Goroutine: allein Review | andere |
| Z6 | `TestLiesRueckgabeZeit` bleibt neben den abgeteilten Mengen ohne Fehler im Code grün; Grenze (128-fach), Längen (2000, 64000) und die 20 Formen bleiben (`SPEC-122` Nr. 11 j) | Rate in mindestens 20 Prozessläufen des Tests unter dem Detektor, während `rueckgabezeichen` und `rueckgabesymbole` im selben Container mit 4 CPUs laufen, auf dem Stand vor und nach der Abhilfe; je Lauf Last des Hosts, Messender. Erster Weg: kleine und große Länge abwechselnd messen, je das Minimum über mehr Runden, bestanden beim ersten Minimum der großen unter der Grenze; reicht er nicht für 0 von N, die Rechenzeit des Threads statt der Wandzeit (beides Nr. 11 j, keine Rückgabe nötig) | ohne Fehler nachher 0 von N rot, vorher die Rate (ist sie 0 von N, trennt die Last nicht, und das steht als Maß hier); ein Leser, der an einer der 20 Stellen quadratisch liest, unter derselben Last in N von N Läufen rot | andere |

**Umsetzung Teil A** (Implementer, 2026-12-01; Host mit 20 Kernen, Last 4 bis 12 vor und nach den Läufen; jeder Lauf mit `--memory=4g --memory-swap=4g --cpus=4`, ohne Netz und ohne Mount, unter der Sperre des Hosts gegen andere schwere Läufe):

- *Aufteilung:* `TestLiesRueckgabeErschoepfend` entfällt; an seine Stelle treten `TestLiesRueckgabeErschoepfendZeichen` (Zeichenmenge, 8 Symbole, Länge 0 bis 7, 2.396.745 Folgen, 8 Goroutinen), `TestLiesRueckgabeErschoepfendSymbole` (11 Symbole, Länge 0 bis 6, 1.948.717 Folgen, 11 Goroutinen) und `TestLiesRueckgabeErschoepfendStruktur` (8 Symbole, Länge 0 bis 7, 2.396.745 Folgen, 8 Goroutinen). Elemente, Orakel, Zählung (`n != want || want != …` je Menge), Prüfung der Ergebnisse (`Erschoepfend`: höchstens zehn Meldungen, Zählung der Ergebnisse) und Goroutinen (je erstes Symbol eine) stehen unverändert.
- *Verteilung:* die Zeichenmenge ist die teuerste (unter dem Detektor, `go test -json`, drei Pakete zugleich: 99,4 s gegen 53,9 s und 53,1 s); sie steht allein, die anderen zwei zusammen, so dass beide Verzeichnisse etwa gleich lang laufen.
- *Rümpfe:* `folgenParallel`, `summeHoch`, `erschoepfend`, `orakelZeilen`, `preferOrakel`, `preferOrakelZeile`, `alsRunen` und die vier Ausdrücke sind mit dem Stand vor dem Umzug Zeile für Zeile verglichen (nach Rückübersetzung der exportierten Namen und der Konstanten von `model`): kein Unterschied.
- *Namen* (`SPEC-122` Nr. 11 h; `go test -count=1 -json ./...` ohne Detektor, vorher auf `3d69de7a`, nachher auf dem Stand des Teils): vorher 11755 Zeilen (11738 `pass`, 17 `skip`), nachher 11757 (11740 `pass`, 17 `skip`); der Unterschied ist genau: `TestLiesRueckgabeErschoepfend` entfällt, die drei Namen oben kommen hinzu, alles andere ist gleich, kein neues `SKIP`.
- *Importverbot* (`SPEC-122` Nr. 11 d): `rueckgabetest` steht in der Liste der Hilfspakete des Tests in `src/bootstrap`, mit Pflicht-Treffer (`rueckgabe_test.go` importiert es), zwei Zielen (das Paket und eines darunter), zwei Orten ohne Fund, zwei weiteren Orten mit Fund und zwei Nachbarn; mit Teil B steht auch `admintest` in der Liste (Ziel und eines darunter, ohne Pflicht-Treffer, das Paket besteht nicht). Menge der Formen 15 × 8 × 24 = 2880 statt 1936.

| Zusage | Mutation am Produktcode oder am Test | roter Test (aus dem benannten Grund) | ohne Detektor | unter dem Detektor |
|---|---|---|---|---|
| Z4, Symbolmenge | `return=representation;` liefert Keine (nur mit dem Wort `representation`, das die anderen zwei Mengen nicht bilden) | `TestLiesRueckgabeErschoepfendSymbole`, Meldung `…,return=representation;: 0, Orakel 2`; die anderen zwei grün | 1 von 1 | 1 von 1 |
| Z4, Zeichenmenge | die Zeile aus 22 Zeichen mit `a` an den Stellen 0 und 6 und `,` an Stelle 7 liefert Keine (sieben Zeichen vor `,return=minimal`; die Symbolmenge bildet sie nicht) | `TestLiesRueckgabeErschoepfendZeichen`; die anderen zwei grün | 1 von 1 | 1 von 1 |
| Z4, Strukturmenge | `return=minimal;;;;` liefert Keine (sieben Symbole, die Symbolmenge hat höchstens sechs) | `TestLiesRueckgabeErschoepfendStruktur`; die anderen zwei grün | 1 von 1 | 1 von 1 |
| Z3 | je Menge eine Länge weniger im Aufruf | alle drei an der Zählung (`299593`, `177156`, `299593` statt der drei Zahlen oben) | 3 von 3 | — |
| Z5 | `LiesRueckgabe` erhöht eine Zählvariable des Pakets | jede Menge für sich in einem Prozess: `WARNING: DATA RACE`, Test rot | — | 3 von 3 (je Menge ein Prozess) |
| Z2 | das Verzeichnis `rueckgabezeichen` beim Umzug ausgelassen | `go test -list Erschoepfend`: zwei Namen statt drei | 1 von 1 | — |
| Importverbot | `rueckgabetest` aus der Liste der Hilfspakete genommen | `TestKeinProduktcodeImportiertHilfspaket` (Pflicht-Treffer fehlt) und `TestHilfspaketSucheFormen` (Fund fehlt) | 1 von 1 | — |
| Importverbot | eine Produktdatei unter `src/hexagon/services/` importiert `rueckgabetest` | `TestKeinProduktcodeImportiertHilfspaket` (`… importiert src/hexagon/model/rueckgabetest`) | 1 von 1 | — |

Raten: je Mutation ein Lauf (`-count=1`, ein Prozess je Test beim Detektor); die Mengen sind erschöpfend und ohne Zufall, ein Datenrennen zählt der Detektor je Prozess (`SPEC-122` Nr. 8). Messender: Implementer.

**Umsetzung Teil B** (Implementer, 2026-12-01):

- *`csdlv2`:* `zeileV2A4` führt die Fälle in einer Liste (die über `a4Probe` Bytes zuerst) auf denselben Arbeitern (`min(GOMAXPROCS, 8)`); die Zählung der Dokumente bis `a4Voll` Bytes und der Zweiteilungen ist unverändert (die großen zählen in keiner der beiden Zahlen), `a4Fall` prüft jeden Fall wie vorher.
- *`driving/admin`:* `TestEntropieDerPositionen` zieht ohne Änderung des Rumpfes nach `src/adapters/driving/admin/tokenentropie/`; Name, Menge (1000 Token, 32 Positionen, 496 Paare) und Prüfungen bleiben; der Grund, nur diesen Test umzuziehen, steht in §6 (*Weg 3*). Namen (`SPEC-122` Nr. 11 h; `go test -count=1 -json` ohne Detektor über `src/hexagon/model/...`, `csdlv2`, `src/adapters/driving/admin/...` und `src/bootstrap`, vorher auf `3d69de7a`, nachher auf `b9cd586b`): vorher 3794, nachher 3796 Zeilen, alle `pass`; der Unterschied ist allein die Teilung aus Teil A, der Name des umgezogenen Tests steht in beiden Listen, kein `SKIP` in diesen Verzeichnissen.

| Zusage | Mutation | roter Test | ohne Detektor | unter dem Detektor |
|---|---|---|---|---|
| Z4, `csdlv2` A4, große Dokumente (über `a4Probe` Bytes, Byte für Byte) | `strom.Read`: ein Read von einem Byte hinter 100000 gelesenen Bytes endet mit `io.ErrUnexpectedEOF` (trifft allein Dokumente über `a4Probe`, 2.807.319 und 2.807.369 Bytes) | `TestVertrag/A4_Zerlegung_in_Reads` (`… zerlegt bei -1 …: unexpected EOF, ganz: … ODR-E6004`); vorher auf `3d69de7a` und nachher rot | vorher 1 von 1, nachher 1 von 1 | vorher 1 von 1, nachher 1 von 1 |
| Z4, Entropie, Position konstant | `LadeToken`: Byte 0 des Tokens auf 0 (nur bei 32 Bytes, die Hilfsnamen bleiben) | `TestEntropieDerPositionen` (`Position 0 in 1000 Token konstant`), vorher in `admin`, nachher in `tokenentropie` | 1 von 1 je Stand | 1 von 1 je Stand |
| Z4, Entropie, Spiegel (ein Element, das der Test nicht nennt) | Bytes 16 bis 31 gleich den gespiegelten Bytes 0 bis 15 | `TestEntropieDerPositionen` (`Positionen 0 und 31 … stets gleich`) | 1 von 1 je Stand | 1 von 1 je Stand |
| Z4, Entropie, Abstand 11 (ein Element, das der Test nicht nennt) | `copy(b[11:22], b[:11])` | `TestEntropieDerPositionen` (`Positionen 0 und 11 … stets gleich`) | 1 von 1 je Stand | 1 von 1 je Stand |

Eine erste Fassung der zweiten und dritten Entropie-Mutation brach den Aufbau (ein Schnitt mit `/` im Muster von `sed`; ein Panik, weil `zufallHex` auch für kürzere Namen gerufen wird) und zählte nicht; die Tabelle gibt die zweite Fassung mit der Bedingung `len(b) == 32` wieder.

**Messung** (Form von `SPEC-217` Nr. 5 c: ein Container, 4 CPUs, 4 GiB, `--memory-swap=4g`, ohne Netz, ohne Mount, leerer Bau-Cache, alle Pakete in einem Aufruf `go test -race -count=1 -trimpath -buildvcs=false ./...`, Image `golang:1.27.1-trixie`; Messender Implementer; Host mit 20 Kernen, Load Average (1 min) vor und nach dem Lauf: Lauf 1 7,0 und 8,2; Lauf 2 6,6 und 8,0; Lauf 3 36,4 und 7,2, die hohe Last zu Beginn kam von fremden Läufen unmittelbar davor). Zeit je Paket in Sekunden aus der Zeile `ok` (Lauf 1 aus `-json`):

| Paket | vorher (`3d69de7a`, ein Lauf) | Lauf 1 | Lauf 2 | Lauf 3 | k × höchster Wert (k = 5,07) |
|---|---|---|---|---|---|
| `hexagon/model` | 245,9 | 219,3 | 200,9 (rot, s. u.) | 173,5 | 1112 |
| `hexagon/model/rueckgabesymbole` | — | 121,4 | 105,2 | 80,2 | 616 |
| `hexagon/model/rueckgabezeichen` | — | 112,3 | 91,6 | 77,0 | 569 |
| `driven/odata/csdlv2` | 176,3 | 173,1 | 178,5 | 160,3 | 905 |
| `driving/admin` | 131,8 | 131,2 | 136,1 | 115,5 | 690 |
| `driving/admin/tokenentropie` | — | 16,9 | 18,1 | 19,6 | 99 |
| `driven/telemetry` | 82,1 | 96,4 | 105,3 | 89,5 | 534 |
| `bootstrap` (nicht Gegenstand) | 381,9 | 429,2 | 411,5 | 403,7 | — |

*k* = höchste Zahl „Zeit im roten Lauf ÷ lokale Zeit vorher“: `csdlv2` 481,8 ÷ 176,3 = 2,73; `driving/admin` 470,7 ÷ 131,8 = 3,57; `driven/telemetry` 416,5 ÷ 82,1 = 5,07. Zeit je Test vorher (ein Lauf je Paket allein, `-json`): `model` 170,8 (davon `TestLiesRueckgabeErschoepfend` 76,8), `csdlv2` 122,3 (A4 69,2; D10 15,8; D9 12,5), `admin` 105,5 (kein Test ab 10 s; `TestEntropieDerPositionen` 8,87); nachher in Lauf 1 (alle Pakete zugleich, nicht vergleichbar mit einem Lauf allein): `TestLiesRueckgabeErschoepfendZeichen` 111,2, `…Struktur` 79,8, `…Symbole` 40,6, A4 von `csdlv2` 95,4 (A4 des V4-Lesers `csdl`, unverändert, 126,5), `TestRedigiereBodyURLSpeicher` 38,8. Ohne Detektor, je Paket in Sekunden (`go test -count=1 -json ./...`): `model` vorher 53,7, nachher auf dem Stand von Teil A 66,2 (andere Last, kein Gewinn zugesagt).

Lesung (Zahlen, kein Urteil über die Abnahme):

- Jedes Paket der drei Läufe liegt lokal unter 450 s (höchster Wert `bootstrap` 429,2 s, nicht Gegenstand; Gegenstand höchstens `model` mit 219,3 s). Z1b ist in dieser Messform erfüllt, in der es schon vorher erfüllt war.
- **Die Projektion liegt für `model`, beide neuen Pakete, `csdlv2` und `admin` bei 450 s oder darüber** (Spalte rechts); nach §3 geht das mit den Zahlen an den Planner. Mit dem eigenen Faktor des Pakets statt *k* ergibt sich `csdlv2` 2,73 × 178,5 = 487 und `admin` 3,57 × 136,1 = 486; die Projektion ist eine Schätzung aus verschiedenen Ständen und Maschinen und kein Beleg (`zielwert-aus-verhaeltnis-verschiedener-staende-nicht-erreicht`).
- Für `csdlv2` und `admin` zeigt die Messung keinen Gewinn in dieser Form: die Zeiten liegen nach der Änderung (173,1; 178,5; 160,3 und 131,2; 136,1; 115,5) innerhalb der Streuung der Zeit vorher (176,3 und 131,8, je ein Lauf); das unveränderte `csdl` stieg zwischen den Ständen von 127,8 auf 174,7 s, die Läufe liegen also auf verschieden belasteten Hosts. Die Parallelisierung in `zeileV2A4` verschiebt Zeit nur bei freien Kernen (§6); vier Pakete teilen sich hier vier Kerne.
- `model` verliert sichtbar (245,9 gegen 173,5 bis 219,3), die zwei neuen Pakete tragen 77 bis 121 s und laufen neben `model`; die Summe der Zeit sinkt nicht (`SPEC-122` Nr. 11 *Aufteilen statt beschleunigen*).
- Lauf 2 ist rot: `TestLiesRueckgabeZeit` (`Wort ohne Backslash: 42,4 ms für 64000 Wiederholungen, 58 µs für 2000; Grenze das 128-fache`), ein Fänger, der Zeit misst und unter Last ohne Fehler im Code rot werden kann (sein Kopf sagt es). Läufe 1 und 3 sind grün. Die Zeiten je Paket aus Lauf 2 sind gültig, der Lauf ist als rot gezählt. Rate: 1 von 3 Läufen der Form 5c nach dem Umbau, ein Lauf davor (grün); die Mengen, die vorher im Prozess von `model` nacheinander liefen, laufen jetzt als zwei Prozesse neben ihm um dieselben vier Kerne (Vermutung, nicht gemessen).

**Umsetzung der Fix-Runde** (Implementer, 2026-12-01 und 2026-12-02; nach Review und Architect; Z1a und Z6):

- *Zeitmessende Tests in `model`* (Nr. 11 j, *Fänger, die Zeit messen*; gesucht in allen `*_test.go` von `src/hexagon/model` nach `time.Now`, `time.Since`, `time.Sleep`, `time.After`, `time.NewTimer`, `time.NewTicker`, `time.Tick`, `context.WithTimeout`, `context.WithDeadline` und nach Dateien mit dem Import `time`): allein `TestLiesRueckgabeZeit` misst Zeit (Wandzeit über `besteZeit`). `model_test.go`, `replay_test.go` und `wert_vergleich_test.go` nutzen `time` für Werte (Zeitpunkte, `time.Second` als Versatz), keine Messung. `TestQuerySegmenteLinear` (`query_segmente_test.go`) und die Tests in `redaktor_test.go` und `redaktor_text_test.go`, die `runtime.MemStats` lesen, messen Bytes, keine Zeit; die zwei neuen Pakete und `tokenentropie` messen keine Zeit. Für einen weiteren Test gilt Z6 ebenso: es gibt keinen.
- *Z6, Abhilfe* (`SPEC-122` Nr. 11 j, erster Weg): `TestLiesRueckgabeZeit` misst die kleine und die große Länge abwechselnd. Je Form steht das Minimum der kleinen Länge aus 20 Messungen am Anfang; dann folgen bis zu 16 Runden aus einer Messung der großen und fünf Messungen der kleinen Länge, beide Zeiten je als Minimum über alle Messungen; bestanden ist die Form beim ersten Minimum der großen Länge von höchstens dem 128-fachen des Minimums der kleinen, rot, wenn es nach der letzten Runde darüber liegt. Grenze (128-fach), Längen (2000, 64000), die 20 Formen, die Prüfung der Wahl und die Zählung der Formen stehen unverändert; der Test gilt als Fänger jeder Form wie vorher. Die Rechenzeit des Threads war nicht nötig (nachher 0 von N, unten).
- *Messform Z6*: ein Container mit `--memory=4g --memory-swap=4g --cpus=4`, ohne Netz, ohne Mount; Test-Binaries mit `go test -race -c` (`model.test`, `rueckgabezeichen.test`, `rueckgabesymbole.test`, im Image gebaut); je Prozesslauf `model.test -test.run '^TestLiesRueckgabeZeit$' -test.count=1`, während im selben Container Schleifen die Zeichenmenge und die Symbol- und Strukturmenge mit dem Detektor fahren (zwei Prozesse; oder dazu drei weitere Schleifen der Zeichenmenge, fünf Prozesse um vier Kerne). Last des Hosts (Load Average, 1 min, 20 Kerne) zwischen 3 und 20 während der Läufe (je Lauf in der Ausgabe des Blocks); Messender: Implementer; Blöcke von 5 bis 100 Läufen, je einer unter der Sperre des Hosts.

| Stand | Last neben dem Test | rot von N Prozessläufen | rote Formen |
|---|---|---|---|
| vorher (Test von `6cd710a6`) | zwei Prozesse | 0 von 110 | — |
| vorher | fünf Prozesse | 7 von 300 (1, 2 und 4 in drei Blöcken zu 100) | `Name`, `Wort ohne Backslash`, `Zeilen`, `offenes fremdes Paar` |
| nachher | zwei Prozesse | 0 von 100 | — |
| nachher | fünf Prozesse | 0 von 300 (drei Blöcke zu 100) | — |

Bei der Rate von 7 von 300 vorher hätte ein Lauf von 300 ohne Rot nachher eine Wahrscheinlichkeit von rund 0,1 % (0,977³⁰⁰); unter zwei Prozessen trennt die Last nicht (0 von 110 vorher), das ist das Maß dafür. Ein Lauf von `go test -race ./...` mit vier Paketen zugleich hat vorher in 1 von 3 Läufen rot gemacht (§3, Messung); die Last dieser Blöcke bildet ihn nicht ab, sie trennt den Stand vorher vom Stand nachher.

| Z6, Mutation (Stand nachher, fünf Prozesse Last, Minimum über Runden gilt) | Stelle der 20 Formen | rot von N |
|---|---|---|
| `liesPreferZeile`: je Byte des Tokens Zusatzarbeit (i − name) ÷ 64, quadratisch in der Länge des Namens | `Name` | 25 von 25 |
| `liesAnfuehrung`: je Byte des Worts in Anführungszeichen Zusatzarbeit (j − i) ÷ 512 | `Wort ohne Backslash`, `Wort mit Backslash` | 20 von 20 (8 und 12 in zwei Blöcken) |
| `LiesRueckgabe`: je Zeile Zusatzarbeit Index ÷ 256, quadratisch in der Zahl der Zeilen | `Zeilen` | 20 von 20 (8 und 12) |
| `liesPreferZeile`: je 512 Bytes der Zeile eine Durchsicht ihrer halben Länge, quadratisch in der Länge jeder Zeile | alle 19 Formen mit einer langen Zeile (die zwanzigste, `Zeilen`, trägt die Mutation darüber) | 5 von 5, je Lauf 19 von 19 Formen rot (200 s je Lauf) |

Die vier Mutationen decken die 20 Formen: eine Mutation je Stelle für drei Stellen und eine über alle 19 Formen mit einer Zeile in jedem Lauf. Ungeführt bleibt: ein Fehler, der quadratisch nur unter einer Eingabe liest, die die 20 Formen nicht bilden (`SPEC-285` *Ungeprüft*).

- *Z1a* (`go test -count=1 -list . ./src/hexagon/model/... ./src/adapters/driving/admin/...`, die Spalte des Pakets gezählt): vorher auf `3d69de7a` 695 Zeilen (Paket und Name), nachher auf dem Stand der Fix-Runde 697; der Unterschied ist genau: `src/hexagon/model`: `TestLiesRueckgabeErschoepfend` entfällt; `src/hexagon/model/rueckgabesymbole`: `…Struktur` und `…Symbole`; `src/hexagon/model/rueckgabezeichen`: `…Zeichen`; `src/adapters/driving/admin`: `TestEntropieDerPositionen` entfällt; `src/adapters/driving/admin/tokenentropie`: `TestEntropieDerPositionen`. Der Zähler (Tests mit `Erschoepfend` im Paket `model`, `TestEntropieDerPositionen` im Paket `driving/admin`) ist vorher 1 und 1, nachher 0 und 0. Mutation: die Datei der Zeichenmenge als Datei in `model` zurück (Paketklausel `model_test`): die Liste von `model` nennt wieder einen Test mit `Erschoepfend` (1); `TestEntropieDerPositionen` als Datei in `driving/admin` zurück: die Liste nennt ihn wieder (1); je 1 von 1.

**Größenmarke:** kein Block. Die Fänger dieses Slice sind überwiegend Messläufe, Ausgaben eines Gates und Listenvergleiche (Geltungsgrenze, `SPEC-128` Nr. 2); ein Umzug von Testdateien zählte zudem seine Zeilen als Änderung. Gemessen wird nach dem Code nicht nach der Formel.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`open` → `next` → `in-progress`): ein Lauf der CI auf `main` ist wegen der Zeitgrenze von `make test-race` rot. **Eingetreten** (2026-12-01, [Lauf 46641764187](https://github.com/pt9912/odata-recorder/actions/runs/46641764187)); ein Worktree-Platz ist frei. Worktree `/Development/odata-recorder-wt-race`, Zweig `slice-race-laufzeit-modell`.

**Reihenfolge der Arbeit:** Architect (§6, die Punkte mit Adresse Architect), Messung, Teil A, Teil B. Teil A geht vor: er nimmt das Rot.

**Vorab benannter Schnitt:** Teil B (`csdlv2`, `driving/admin`) steht zuletzt, in eigenem Commit, davor gemessen, und teilt mit Teil A keinen Mechanismus (eigene Pakete). Er darf beim Handoff abgetrennt werden; dann legt der Planner den Folge-Slice an, und [CO-040](../../carveouts/done/CO-040-race-gate-rot-in-der-ci.md) nennt ihn für diese zwei Pakete.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): allein über den vorab benannten Schnitt.
- `in-progress` → `open` (blockiert): ein Paket erreicht die Marke mit den Hebeln aus §3 und weiterem Aufteilen nach `SPEC-122` Nr. 11 nicht. Dann geht die Frage mit den Zahlen an den User (weniger Fälle unter dem Detektor ist eine Lockerung und braucht eine Folge-ADR); die Zeitgrenze bleibt, CO-040 bleibt aktiv.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

DoD erfüllt, Zweig in `main` gemergt, `make gates` dort grün, Closure-Notiz mit Lerneintrag. Der Lauf auf dem Runner ist nicht Teil der Closure (gepusht wird auf Anweisung): er ist der Auflösungs-Trigger von [CO-040](../../carveouts/done/CO-040-race-gate-rot-in-der-ci.md), den der Integrationsschritt liest.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

**Offene Punkte vor dem Code** (`AGENTS.md` §3.13):

- Der Re-Evaluierungs-Trigger von [ADR-0007](../../adr/0007-race-detektor-im-gate.md) ist eingetreten (ein Paket erreicht 10 Minuten ohne Rennen). Bleibt die Entscheidung, oder braucht es eine neue ADR? — **Ausgang:** entschieden (Architect, 2026-12-01): die Entscheidung gilt, keine Folge-ADR. Ihre zwei Annahmen stehen (der Detektor findet Rennen ohne falschen Wert, das Image ist gepinnt und baut ohne Netz); gerissen ist die Zeit eines Pakets, und dafür trägt `SPEC-122` Nr. 5 den Weg (schneller oder aufteilen), der nach §3 reicht. Neu zu bewerten ist sie, wenn ein Paket nur mit einem Verlust von Fällen, einer höheren Grenze oder einer Ausnahme unter 10 Minuten käme. Die angenommene ADR bleibt unberührt.
- Hebel 3 (weniger Fälle unter dem Detektor) widerspricht dem Wortlaut von `SPEC-122` Nr. 5 (*Nicht mit einer höheren Grenze*) — **Ausgang:** entfallen (Architect, 2026-12-01): nicht nötig (§3), Nr. 5 bleibt unverändert, keine Frage an den User. Mengen, die schon heute unter dem Detektor kürzer laufen (Generatoren der URL-Regel, Zweiteilungen von A4 und weitere Proben in `outboundtest`), sind kein Präzedenzfall für diesen Slice; akzeptiertes Negativ: sie bleiben, wie sie sind, denn sie ändert dieser Slice nicht, die volle Menge fährt `make test`, und ein Rückbau verlängerte die knappen Pakete.
- *Weg 3 (Dateigruppe `imports_*`, `workspaces_*` in ein Verzeichnis darunter) trägt nicht, wie gelesen* (Implementer, 2026-12-01, `AGENTS.md` §3.13): die Dateien nennen nichts aus `export_test.go`, wie §3 sagt, aber ihre Hilfen. Gezählt (Namen als Wort, Zeilenkommentare entfernt, Hülle der Hilfen aus anderen Testdateien, nicht gebaut): `imports_*_test.go` nennt über die Hülle 116 Namen mit 719 Zeilen Deklaration aus 18 anderen Testdateien, `imports_*` und `workspaces_*` zusammen 125 Namen mit 779 Zeilen aus 19; darunter Fakes mit unexportierten Feldern und Methoden, die die Rümpfe ansprechen (`importsFake`: `nurDiagonale`, `anfrageListe`). Ein Umzug nach `admintest` hieße diese Namen exportieren und Rümpfe ändern; `SPEC-122` Nr. 11 c erlaubt allein die Namen von Hilfen. Auch die kleinste Gruppe ohne `export_test.go` (`abweisen_fenster_gleichzeitig_test.go`, 7,8 s) braucht 28 Namen mit 188 Zeilen. Umgesetzt ist der Teil des Wegs, der ohne Hilfe auskommt: `TestEntropieDerPositionen` (8,87 s von 104,3 s der Testzeiten der obersten Ebene, ein Lauf allein, unter dem Detektor; 8,5 %) zieht nach `src/adapters/driving/admin/tokenentropie/`; er ruft allein `admin.LadeToken` und die Standardbibliothek, und Nr. 11 b bindet die Datei, nicht diesen Test. Das Paket `admintest` entsteht nicht; der Test zum Importverbot führt es (`SPEC-122` Nr. 11 d nennt es). — **Ausgang:** entschieden (Architect, 2026-12-01, nach dem Review): kein größerer Schnitt in diesem Slice, Nr. 11 c bleibt. Grund: ein Umzug von 116 bis 125 Namen mit Änderung der Rümpfe ist genau die Anpassung, die einen Fänger still lockert (`BEO-REPO/anpassung-eines-bestehenden-tests-lockert-seinen-faenger`), und sein Gewinn ist allein auf einem Runner wie im roten Lauf gefragt, den kein lokaler Lauf zeigt; nach der Schätzung des Reviews liegt `driving/admin` dort mit dem Umzug bei rund 431 s. `admintest` bleibt in Vertrag und Test, wie es ist (Review F-5, INFO: akzeptiertes Negativ, ein Paket, das nicht besteht, hat keinen Ort ohne Fund und keinen Nachbarn; das Entfernen aus der Liste fängt der Fall der Ziele). Zeigt der Lauf der CI `driving/admin` über 450 s, ist der größere Schnitt eine Option der Zeile *Abstand auf dem Runner*.
- Randformen (§3.12, §3.16): kein neuer Vertrag. Für das Teilen eines Tests ist entschieden: Elemente, Orakel, Zählung, Prüfungen und Goroutinen je Menge bleiben, die Namen stehen im Beleg (`SPEC-122` Nr. 11 j); eine Menge selbst wird nicht geteilt, dafür gibt es keinen Ort. Ein Hilfspaket, das nicht gebraucht wird (`admintest`), darf im Vertrag und im Test stehen, ohne zu bestehen; braucht es ein drittes, geht das an den Architect — **Ausgang:** entschieden (Architect, 2026-12-01).
- Randform von Nr. 11 j, *ein Fänger des Ursprungspakets, der Zeit misst, läuft neben den abgeteilten Mengen* (Review F-1; die Zelle fehlte vor dem Code und ging erst nach Lauf 2 offen an den Architect) — **Ausgang:** entschieden (Architect, 2026-12-01): `SPEC-122` Nr. 11 j *Fänger, die Zeit messen*: die Teilung gilt erst, wenn jeder solche Test im Beleg grün ist; die Abhilfe macht die Messung gegen Last fest (abwechselnd, Minimum über mehr Runden, sonst Rechenzeit des Threads), Grenze, Längen, Formen und Fälle bleiben; eigenes Paket, Reihenfolge und anderer Schnitt sind verworfen. Fänger: Z6. Der Implementer nennt in §3 jeden Test in `model`, der Zeit misst; für einen weiteren als `TestLiesRueckgabeZeit` gilt Z6 ebenso.
- **Abstand auf dem Runner** (Review F-2, F-3; `AGENTS.md` §3.13, §3.15). Was der Slice zusagt: Z1a (die Zeit tragenden Mengen laufen in eigenen Prozessen), Z1b (lokal in der Form 5c unter 450 s), Z2 bis Z6 (kein Fänger fängt weniger). Akzeptiertes Negativ (Z1c): kein Abstand unter 450 s auf dem Runner. Grund: die Zeit eines Pakets dort hängt an der Maschine (Stufe `test` bei unverändertem Code 302,6 und 633,4 s), eine Vorprobe belegt ihn nicht (`SPEC-217` Nr. 5 c), und kein lokaler Lauf trennt den Stand vor dem Umbau von dem danach (Z1b). Folge: auf einer Maschine wie im roten Lauf kann ein Paket über 450 s liegen (Befund nach `SPEC-122` Nr. 5, das Gate bleibt grün); rot wird es erst über 600 s. Maß: auf dem Runner belegt 0 von 6 Paketen mit Tests des Gegenstands. Schätzungen für eine Maschine wie im roten Lauf (Review F-7, keine Belege): `model` rund 290 s, `driving/admin` rund 431 s, `csdlv2` rund 487 s mit eigenem Faktor (die Änderung an `zeileV2A4` zeigt in der Form 5c keinen Gewinn); für `rueckgabezeichen` und `rueckgabesymbole` nur eine Untergrenze des Faktors (4,47), ihre Mengen trugen dort zusammen über 343 s und liegen jetzt auf zwei Prozessen. Den Abstand für `csdlv2` und `driving/admin` verspricht der Slice nicht. Kein Folge-Slice und kein neuer Träger: der Auflösungs-Trigger von [CO-040](../../carveouts/done/CO-040-race-gate-rot-in-der-ci.md) liest die Zeilen des ersten Laufs auf `main` nach dem Merge, und er ist die einzige Messung, die trennt. Nennt dort eine Zeile mehr als 450 s, legt der Planner den nächsten Schritt fest; ohne Lockerung offen: weiteres Teilen nach `SPEC-122` Nr. 11 (`csdlv2`: `TestVertrag` an seinen Zeilen; `driving/admin`: der Schnitt mit Hilfen in `admintest`, der Nr. 11 c erweitert, eine Entscheidung des Architect), weniger Pakete zugleich unter dem Detektor (Änderung an `SPEC-122` Nr. 1, längere Gesamtzeit), der Lauf der Stufe `race` auf zwei Jobs der CI (Änderung an `SPEC-217` Nr. 2, eine zweite Liste der Pakete), ein größerer Runner (Kosten, User). Eine höhere Zeitgrenze ist eine Lockerung: Folge-ADR zu [ADR-0007](../../adr/0007-race-detektor-im-gate.md) und Entscheidung des Users. — **Ausgang:** entschieden (Planner, 2026-12-02, Verifikation V-4; Empfehlung des Koordinators, vom User generell genehmigt): der Slice wird mit Z1c als akzeptiertem Negativ gemergt. Der Rest bleibt *weiter offen* im Auflösungs-Trigger von [CO-040](../../carveouts/done/CO-040-race-gate-rot-in-der-ci.md).
- **Beleg nach `SPEC-122` Nr. 11 j auf dem Stand nach der Fix-Runde** (Verifikation V-1, LOW, Adresse Planner): die drei Läufe der Form 5c liegen vor der Fix-Runde, Lauf 2 dort rot an `TestLiesRueckgabeZeit`. — **Ausgang:** entschieden (Planner, 2026-12-02; Empfehlung des Koordinators, vom User generell genehmigt): als Beleg für Nr. 11 j gelten die Blöcke von Z6 (nachher 0 von 300 unter fünf Prozessen, Verifier 0 von 40) und der grüne `make gates` auf `02f1e7de` (Stufe `race` frisch, `model` 152,5 s, `rueckgabesymbole` 91,4 s, `rueckgabezeichen` 79,8 s, `csdlv2` 134,6 s, `driving/admin` 162,4 s, `tokenentropie` 17,1 s; Log des Implementers). Kein weiterer Lauf der Form 5c vor dem Merge; die Messung, die zählt, ist der erste Lauf der CI auf `main` nach dem Merge (Trigger von CO-040).
- **Kopf von `TestLiesRueckgabeZeit` sagt mehr zu, als der Test fängt** (Verifikation V-2, LOW; `AGENTS.md` §3.11): „Ein Leser, der quadratisch liest, liegt in jeder Messung über der Grenze“ gilt nur, wenn der quadratische Anteil bei der kleinen Länge über rund 10,7 % des linearen liegt (G3 3 von 5 grün); dieselbe Fassung trägt Z6. Kein offener Slice fasst `rueckgabe_test.go` oder `SPEC-285` an (gelesen: `open/`, `next/`, `in-progress/`). — **Ausgang:** offen; Adresse Planner (Zuweisung an den nächsten Slice, der den Test oder `SPEC-285` anfasst) und Architect (ob `SPEC-285` *Ungeprüft* den Anteil unter der Grenze nennt): [offene Entscheidungen](../observations/BEO-REPO/kopf-von-testliesrueckgabezeit-sagt-mehr-als-der-test-faengt/observation.md) Nr. 58.

**Risiken:**

- Der Runner ist langsamer und wechselnder als die lokale Messform; der Slice kann lokal erfüllt sein und der Lauf dort wieder über 450 s oder rot liegen. — **Ausgang:** weiter offen; Träger: Auflösungs-Trigger von [CO-040](../../carveouts/done/CO-040-race-gate-rot-in-der-ci.md) (erster Lauf der CI auf `main` nach dem Merge, jede Zeile der Pakete des Geltungsbereichs und der abgeteilten höchstens 450 s).
- Bis zum Merge kann jeder weitere Push auf einer langsamen Maschine am selben Test rot werden, unabhängig von seinem Inhalt. — **Ausgang:** weiter offen bis zum Merge; [CO-040](../../carveouts/done/CO-040-race-gate-rot-in-der-ci.md) deckt dieses Rot.
- `make test` hat dieselbe Grenze je Paket und nennt keine Zeit je Paket; die Stufe brauchte im roten Lauf 633,4 s über alle Pakete. Wie nah `model` dort an 600 s liegt, ist nicht gemessen. Der Implementer nennt die lokale Zeit je Paket ohne Detektor mit; die Hebel aus §3 wirken auch dort. — **Ausgang:** weiter offen; lokal ohne Detektor `model` vorher 53,7 s, nachher 66,2 s (§3, andere Last), auf dem Runner ungemessen; Register `BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze`.
- Die Parallelisierung in `zeileV2A4` verschiebt Zeit nur, wenn Kerne frei sind: unter vier Paketen auf vier Kernen kann der Gewinn deutlich unter dem lokal gesehenen liegen, und mehrere große Dokumente zugleich brauchen mehr Speicher (Speicherwächter der Suite). Die Messung in der Form von `SPEC-217` Nr. 5 c entscheidet; sonst Aufteilen. — **Ausgang:** eingetreten (Messung in §3, Teil B: kein Gewinn in der Form 5c für `csdlv2`, 160,3 bis 178,5 s gegen 176,3 s; Speicher: maßgeblich ist die Grenze des Speicherwächters der Suite, `speicherLimit` 512 MiB, nicht der Container; höchster Heap von A4 ohne Detektor vorher 163, nachher 305 MiB, Abstand 1,7-fach, je ein Lauf des Reviews (F-8). Zugleich laufen höchstens die Dokumente über `a4Probe`, heute zwei, gleich wie viele Arbeiter; ein Überschreiten bricht mit `Speicherwächter:` rot ab, nicht still. Akzeptiertes Negativ (Architect): ein weiteres großes Dokument in der Suite kann den Wächter ohne Fehler im Leser auslösen; dann laufen die großen nacheinander, kein eigener Träger, das Rot nennt die Zeile); Adresse Planner: die Projektion von `csdlv2` und `driving/admin` liegt bei 450 s oder darüber, nächster Schritt nach `SPEC-122` Nr. 11 (die Suite `TestVertrag` an ihren Zeilen teilen, D10 und D9 auf die Arbeiter; für `admin` ein größerer Schnitt, siehe *Weg 3* oben) oder eine Frage an den User. Entschieden (Planner, 2026-12-02) mit der Zeile *Abstand auf dem Runner*: kein Schritt vor dem ersten Lauf der CI auf `main` nach dem Merge.
- `TestLiesRueckgabeZeit` (Fänger, der Zeit misst) wurde in einem von drei Läufen der Form 5c nach dem Umbau rot, ohne Fehler im Code (§3, Messung); die zwei neuen Pakete laufen neben `model` um dieselben Kerne. — **Ausgang:** eingetreten, in der Fix-Runde dieses Slice behoben (Zuordnung des Planners nach Review F-6, 2026-12-02; Implementer, 2026-12-02, §3 *Umsetzung der Fix-Runde*: vorher 7 von 300, nachher 0 von 300 Prozessläufen unter fünf Prozessen Last, quadratische Leser an allen 20 Formen rot); Vertragsteil entschieden (Architect, 2026-12-01): der Fänger wird nicht gelockert (`SPEC-285` Nr. 1 und sein *Ungeprüft* bleiben), die Messung wird nach `SPEC-122` Nr. 11 j gegen Last fest gemacht (Randform oben, Fänger Z6). Adresse (Review F-6): nach `SPEC-122` Nr. 5 ordnet der Planner die Abhilfe einem Slice zu; Vorschlag des Architect: diese Fix-Runde, denn Teil A setzt die Last neben den Fänger, und ohne grünen Z6 gilt die Teilung nicht (Nr. 11 j).
- Ein Umbau oder Umzug lockert still einen Fänger (`BEO-REPO/anpassung-eines-bestehenden-tests-lockert-seinen-faenger`). — **Ausgang:** entfallen: Rümpfe und Hilfen nach Rückübersetzung gleich (Review und Verifikation, je selbst verglichen), je Menge eine Mutation an eigenem Element rot, `TestLiesRueckgabeZeit` mit unveränderter Grenze, Längen und Formen (Verifikation G0 bis G2). Was der Kopf dieses Tests zu viel sagt, ist keine Lockerung, sondern V-2 (oben).
- Die laufenden Zweige von `welle-odata-v2` ändern Testdateien, die dieser Slice berührt (`slice-v2-funktionsimport`; `csdlv2` und seine Suite in `outboundtest`, `driving/admin`); eine Änderung an derselben Stelle kollidiert beim Merge. Der Zweig nimmt `main` vor dem Handoff auf und teilt neue Tests mit auf. — **Ausgang:** entfallen: `main` bis `3f863dea` (mit [slice-v2-funktionsimport](../done/slice-v2-funktionsimport.md)) ist in `02f1e7de` aufgenommen und so verifiziert; die vier Tests aus `funktionsimport_test.go` laufen in `csdlv2` mit. Die noch laufenden Zweige teilen keinen Pfad: `slice-v2-fehlerobjekt` (`git diff main...slice-v2-fehlerobjekt`, gelesen, 2026-12-02), `slice-metadata-xml-typen` (dessen §3, *Kollision beim Start geprüft*).
- Wächst die Zeit wieder mit jedem Slice, reicht der gewonnene Abstand nur begrenzt; kein Gate wird bei 450 s rot (`SPEC-122` Nr. 9). — **Ausgang:** weiter offen; Register `BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze`, gelesen vom Integrationsschritt an den Zeilen jedes Laufs der CI.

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

**Closure** (Planner, 2026-12-02, Zweig `slice-race-laufzeit-modell`; geprüfter Code-Stand `02f1e7de`, danach allein der Report der Verifikation in `1852293f`; `main` `3f863dea` ist enthalten, `main` stand bei der Closure nicht weiter). Geliefert (`LH-QA-06`, [ADR-0007](../../adr/0007-race-detektor-im-gate.md) unverändert):

- Teil A: `TestLiesRueckgabeErschoepfend` an seinen drei Mengen geteilt, in `model/rueckgabezeichen` und `model/rueckgabesymbole`, Orakel und Hilfen in `model/rueckgabetest`; `TestLiesRueckgabeZeit` misst gegen Last fest (Z6);
- Teil B: `zeileV2A4` mit den großen Dokumenten auf den Arbeitern; `TestEntropieDerPositionen` in `driving/admin/tokenentropie`;
- `SPEC-122` Nr. 5, Nr. 11 d und Nr. 11 j (*Teilen eines Tests*, *Fänger, die Zeit messen*), `SPEC-217` Nr. 5 c. Zeitgrenze, Marke und jede Menge bleiben.

**Prüfrunden** (je einmal): Review `2026-12-01-slice-race-laufzeit-modell-review` (3 MEDIUM, 1 LOW, 4 INFO; F-1 bis F-4 über Architect `91515023` und Fix-Runde `15098c25` geschlossen, F-5 bis F-8 mit Ausgang in §6). Verifikation `2026-12-02-slice-race-laufzeit-modell-verifikation`: ohne MEDIUM; V-1 und V-4 entschieden, V-2 offen mit Adresse (§6), V-3 ohne Adresse.

**Gates:** `make gates` grün auf `02f1e7de` mit frischen Stufen `test` und `race` (Log des Implementers, von der Verifikation gelesen; aus dem Cache u. a. `deps`, `pruefung`, `katalog`). Für die Closure gefahren: `make docs-check`, `make zeichen-check`. Nicht gefahren: `make gates` auf den Commits der Closure (allein `docs/plan/`), ein Lauf der Form 5c nach der Fix-Runde (V-1), ein Lauf der CI.

**Größe:** kein Block (§3), keine Messpunkt-Zeile.

**Lerneintrag** (`modul-05-planning-harness.md` §Closure- und Lerneintrag-Regeln; keine Regel ist verkörpert, darum kein Anker):

- Benannte Spec-Lücke (`LH-QA-06`): `SPEC-122` Nr. 11 j kannte vor dem Code die Randform *ein Fänger, der Zeit misst, läuft neben abgeteilten Mengen* nicht; ein Teilen, das Prozesse nebeneinander stellt, setzt Last neben jeden Zeit-Fänger des Ursprungspakets (Lauf 2 rot, ohne Fehler im Code). Jetzt in Nr. 11 j entschieden.
- Gezählt, nicht verkörpert: Ein lokaler Lauf trennt einen Abstand auf dem Runner nicht vom Stand vorher (F-3); die einzige trennende Messung ist der Lauf der CI, und die Projektion aus Verhältnissen verschiedener Stände streut um das 3,8-fache (F-7).

**Register:** je eine Datei `evidence/slice-race-laufzeit-modell.md` in `BEO-REPO/randform-erst-im-review-entschieden` (F-1), `befund-an-rolle-ohne-artefakt` (F-2, V-4), `akzeptiertes-negativ-ohne-folge` (F-3), `berichtigung-erreicht-nicht-jede-stelle` (F-4) und `kommentar-nennt-mehr-elemente-als-der-test-prueft` (V-2); alle lagen über der Schwelle und sind verkörpert. `paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze`: `state.md` fortgeschrieben (der Beleg dieses Slice lag seit dem Start bei). Kein Eintrag neu an der Schwelle 3x.

**Risiko-Ausgänge** (§6): eingetreten: Parallelisierung ohne Gewinn in der Form 5c, `TestLiesRueckgabeZeit` rot unter Last (behoben). Entfallen: stille Lockerung, Kollision mit `welle-odata-v2`. Weiter offen: Runner, Pushes bis zum Merge, `make test` auf dem Runner, Wachstum der Zeit. V-2 offen mit Adresse.

**Paarungen:** Anker: kein Feld `liegt in`, nichts zu paaren. Folge-Slice: keiner genannt; V-2 steht als [offene Entscheidung](../observations/BEO-REPO/kopf-von-testliesrueckgabezeit-sagt-mehr-als-der-test-faengt/observation.md) Nr. 58 (kein offener Slice fasst `rueckgabe_test.go` oder `SPEC-285` an). Register: jede genannte Kennung besteht als Verzeichnis mit nicht leerem `evidence/`.

**CO-040 bleibt aktiv.** Auflösungs-Trigger ([CO-040](../../carveouts/done/CO-040-race-gate-rot-in-der-ci.md)): der erste Lauf der CI auf `main` nach dem Merge ist grün, und jede Zeile der Stufe `race` für `model`, `rueckgabezeichen`, `rueckgabesymbole`, `csdlv2`, `driving/admin` und `tokenentropie` nennt höchstens 450 s. Nennt eine mehr, legt der Planner den nächsten Schritt fest (§6, *Abstand auf dem Runner*). Eingetreten am 2026-12-02, CO-040 ist aufgelöst (dort *Auflösung*: Lauf 46789442933 auf `c7155e2e`, höchste Zeit 213,653 s); die Ausgänge *weiter offen* zum Runner und zum Wachstum der Zeit trägt seither das Register `BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze` mit der Lesung des Integrationsschritts.

**Abweichung zu §5:** *der Zweig ist nach `main` gemergt* ist beim Wechsel nach `done/` nicht erfüllt; Merge, `make gates` auf `main` und der Lauf der CI gehören dem Integrationsschritt.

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

**Vorgelagert — Sub-Area-Wahl prüfen:** berührt ist allein `*` (Kürzel `REPO`, [`harness/conventions.md`](../../../../harness/conventions.md)); eine feinere Sub-Area ist nicht deklariert.

**Vorgelagert — offene Beobachtungen sichten** (Planner, 2026-12-01; Zähler: Dateien unter `evidence/`, vor diesem Slice):

- `paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze` (6): der Gegenstand; Evidenz dieses Slice liegt bei.
- `anpassung-eines-bestehenden-tests-lockert-seinen-faenger` (6, verkörpert): Risiko in §6, DoD Punkt 3.
- `nullprobe-grenze-unter-der-paketlaufzeit` (18, geplant in [slice-mutationslauf-modulwurzel](../open/slice-mutationslauf-modulwurzel.md)): die Klasse `nebenläufig` des Mutationslaufs läuft in `model` nicht; Mutationen unter dem Detektor fährt der Implementer ohne das Werkzeug.
- `zielwert-aus-verhaeltnis-verschiedener-staende-nicht-erreicht` (1): trifft die Projektion in §3; sie ist deshalb keine Abnahme.
- `gate-lauf-stufen-aus-dem-schicht-cache` (23, verkörpert): DoD *`make gates`* nennt die frischen Stufen.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
