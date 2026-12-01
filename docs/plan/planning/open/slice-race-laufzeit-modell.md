# Slice slice-race-laufzeit-modell: Die Pakete, die auf dem Runner die Marke von 450 s unter dem Detektor reißen, bekommen Abstand zur Zeitgrenze

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** ohne Welle. Die Closure-Bedingung ist die DoD dieses Slice; der grüne Lauf auf dem Runner ist der Auflösungs-Trigger von [CO-040](../../carveouts/CO-040-race-gate-rot-in-der-ci.md) und keine Welle (Baseline-Regelwerk `modul-06-roadmap.md` §Wann Arbeit eine Welle braucht). Nachfolger von [slice-race-laufzeit](../done/welle-betrieb/slice-race-laufzeit.md).

**Bezug:** `LH-QA-06` (Reproduzierbarkeit der Prüfläufe), `LH-RB-03` (Docker-basierte CI), [ADR-0007](../../adr/0007-race-detektor-im-gate.md) (Race-Detektor als Gate; der Re-Evaluierungs-Trigger „ein Paket erreicht die 10 Minuten ohne Rennen“ ist eingetreten, §6), [CO-040](../../carveouts/CO-040-race-gate-rot-in-der-ci.md), Register `BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze`.

**Berührte Spec-Stellen:** `SPEC-122` Nr. 5 (Zeitgrenze und Marke bleiben) und Nr. 11 (Aufteilung; Nr. 11 d nur, wenn ein Hilfspaket dazukommt) · `SPEC-122` Nr. 5 *Nicht mit einer höheren Grenze* nur, wenn Hebel 3 aus §3 nötig wird (§6) · die Zusagen der Tests, die umziehen oder sich ändern, bleiben unverändert.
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
- Die laufenden Slices von `welle-odata-v2` ([slice-v2-adresse-schluessel](../in-progress/slice-v2-adresse-schluessel.md), [slice-v2-funktionsimport](../in-progress/slice-v2-funktionsimport.md)) — sie behalten ihren Gegenstand; ihre Zweige werden von hier aus nicht geändert.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst — die
Gate-Läufe und die fünf Closure-Pflichten darunter zählen nicht mit.

- [ ] **Teil A, `src/hexagon/model`** (`LH-QA-06`): in drei Läufen der Form von `SPEC-217` Nr. 5 c (4 CPUs, 4 GiB, ohne Netz, leerer Bau-Cache, alle Pakete in einem Aufruf) liegt jedes Paket mit Tests des heutigen `model` unter 450 s; §3 nennt je Lauf die Zeiten, die Last vor und nach dem Lauf und den Messenden, dazu die Zeit je Test unter dem Detektor vor und nach der Änderung und die Projektion auf den roten Lauf (§3, *Messung*).
- [ ] **Teil B, `csdlv2` und `driving/admin`** (`LH-QA-06`): dasselbe für jedes Paket mit ihren heutigen Tests, mit Projektion.
- [ ] **Die Fänger fangen unverändert:** Namen und Ergebnisse aller Tests und Untertests sind vorher und nachher gleich (`SPEC-122` Nr. 11 h), jede Menge führt ohne Detektor (`make test`) dieselben Fälle, und je geändertem oder umgezogenem Fänger ist eine Mutation rot gesehen. Läuft eine Menge unter dem Detektor kürzer (§3, Hebel 3), stehen Länge und Zahl je Bau-Variante fest im Test und sind gegen eine kürzere Länge rot gesehen.
- [ ] `make gates` grün; `test` und `test-race` liefen frisch, der Report nennt die Stufen aus dem Cache.
- [ ] Review und Verifikation, Reports unter `docs/reviews/` (kein Self-Review).
- [ ] Doku-Update, falls ein Vertrag nach der Änderung zu viel oder zu wenig sagt (`SPEC-122`, Pfade umgezogener Tests).
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register (`../observations/`) fortgeschrieben.
- [ ] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [ ] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen (nächste Welle-Closure).

## 3. Plan (vor Code)

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8,
nicht die Antwort: Pfad-Berührung ist nicht hinreichend, und eine
Aussagen-Berührung steht hier gar nicht.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/hexagon/model/rueckgabe_test.go`, ggf. `vorbedingung_test.go` (`alsRunen`) | update oder move | der längste bekannte Test des Pakets (Teil A) |
| weitere `*_test.go` in `src/hexagon/model/`, nach der Messung | update oder move | Teil A |
| Verzeichnisse unter den drei Paketen, ggf. ein Hilfspaket | neu | Aufteilung nach `SPEC-122` Nr. 11 |
| `*_test.go` in `src/adapters/driven/odata/csdlv2/` und `src/adapters/driving/admin/` | update oder move, zuletzt und in eigenem Commit | Teil B (§4) |
| `harness/vertraege/SPEC-122-test-race.md`, bei Nr. 11 d dazu der Test zum Importverbot in `src/bootstrap/` | update (Architect vor dem Code), nur falls ein Hilfspaket dazukommt oder Hebel 3 nötig wird | §6 |
| Produktcode, `Dockerfile`, `harness/mk/`, `tools/` | **unverändert** | §1; eine nötige Änderung dort ist eine Rückgabe an den Planner (Übergangsregeln Nr. 7) |

**Messung (vor dem ersten Umbau).** Je Test der drei Pakete die Zeit unter dem Detektor (`go test -race -count=1 -trimpath -buildvcs=false -json`, 4 CPUs, 4 GiB, ohne Netz) und je Paket die Zeit in der Form von `SPEC-217` Nr. 5 c, dazu die Liste der Namen nach `SPEC-122` Nr. 11 h; Last vor und nach jedem Lauf, Messender. Die lokale Messform bildet den Runner nicht ab (bei [slice-race-laufzeit](../done/welle-betrieb/slice-race-laufzeit.md) lag `src/bootstrap` lokal bei 377,6 bis 402,1 s und auf dem Runner bei 157,8 s); ein lokaler Wert unter 450 s belegt allein deshalb nichts über den roten Lauf. Deshalb die **Projektion**: *k* = die höchste der Zahlen „Zeit im roten Lauf ÷ lokale Zeit vorher“ von `csdlv2`, `driving/admin` und `driven/telemetry`; je Paket aus Teil A und B steht *k* × lokale Zeit nachher im Plan. Die Projektion ist eine Schätzung aus verschiedenen Ständen und Maschinen und kein Beleg; liegt sie bei 450 s oder darüber, geht das vor dem Handoff mit den Zahlen an den Planner (§6).

**Hebel, in dieser Reihenfolge** (der nächste erst, wenn die Messung zeigt, dass die vorigen nicht reichen):

1. Den Testaufbau billiger machen, ohne Fälle, Orakel oder Aussagen zu ändern. Vermutung, nicht gemessen: `TestLiesRueckgabeErschoepfend` zählt je Zeile über gemeinsame atomare Zähler aus mehreren Goroutinen, was der Detektor teuer macht; die Messung entscheidet.
2. Aufteilen in eigene Testpakete (`SPEC-122` Nr. 11): kein Fall entfällt, jedes Paket bekommt seine eigene Grenze. Gelesen, nicht gebaut: `rueckgabe_test.go` ist ein externer Test und nutzt aus anderen Dateien des Pakets `alsRunen` (`vorbedingung_test.go`); `export_test.go` braucht er nicht. Die Summe der Rechenzeit sinkt dadurch nicht, die Pakete laufen weiter zugleich.
3. Weniger Fälle **unter dem Detektor**, allein mit der Begründung, die die Generator-Tests der URL-Regel tragen (`urlpruefung_detektor_test.go`): die geprüfte Funktion ist rein, ohne gemeinsamen Zustand, und die volle Menge führt `make test` ohne Detektor; Länge und Zahl stehen je Bau-Variante fest. `SPEC-122` Nr. 5 sagt heute „ohne dass ein Test, ein Fall oder eine Wiederholung entfällt“: Hebel 3 beginnt erst, wenn der Architect den Vertrag davor geändert hat (§6). Was über diese Begründung hinausginge, ist eine Frage an den User.

**Zusage · Fänger** (`AGENTS.md` §3.15; „Nr.“ der Zusagen meint `SPEC-122`; vom Implementer fortgeführt):

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| Z1 | jedes Paket mit Tests der drei Pakete liegt in der lokalen Messform unter 450 s | drei Läufe; Beleg im Plan | kein Gate (`SPEC-122` Nr. 9, benanntes Negativ) | andere |
| Z2 | Namen und Ergebnisse aller Tests und Untertests unverändert | Vergleich der Listen | eine Datei beim Umzug ausgelassen: Liste weicht ab | andere |
| Z3 | jede erschöpfende Menge führt ohne Detektor dieselben Fälle | die Zählungen in den Tests | eine kürzere Länge: Zählung rot | andere |
| Z4 | ein geänderter oder umgezogener Fänger fängt dasselbe | je Fänger eine Mutation am Produktcode, rot gesehen, in `make test` und unter dem Detektor | je Menge eine Verletzung, die allein in ihr liegt | andere |
| Z5 | der Detektor sieht weiter den Produktcode, den der Test vorher nebenläufig rief | Vergleich, welche Funktion unter dem Detektor aus mehreren Goroutinen läuft | der Aufruf läuft nach dem Umbau nur noch aus einer Goroutine: allein Review | andere |

**Größenmarke:** kein Block. Die Fänger dieses Slice sind überwiegend Messläufe, Ausgaben eines Gates und Listenvergleiche (Geltungsgrenze, `SPEC-128` Nr. 2); ein Umzug von Testdateien zählte zudem seine Zeilen als Änderung. Gemessen wird nach dem Code nicht nach der Formel.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`open` → `next` → `in-progress`): ein Lauf der CI auf `main` ist wegen der Zeitgrenze von `make test-race` rot. **Eingetreten** (2026-12-01, [Lauf 46641764187](https://github.com/pt9912/odata-recorder/actions/runs/46641764187)); ein Worktree-Platz ist frei. Worktree `/Development/odata-recorder-wt-race`, Zweig `slice-race-laufzeit-modell`.

**Reihenfolge der Arbeit:** Architect (§6, die Punkte mit Adresse Architect), Messung, Teil A, Teil B. Teil A geht vor: er nimmt das Rot.

**Vorab benannter Schnitt:** Teil B (`csdlv2`, `driving/admin`) steht zuletzt, in eigenem Commit, davor gemessen, und teilt mit Teil A keinen Mechanismus (eigene Pakete). Er darf beim Handoff abgetrennt werden; dann legt der Planner den Folge-Slice an, und [CO-040](../../carveouts/CO-040-race-gate-rot-in-der-ci.md) nennt ihn für diese zwei Pakete.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): allein über den vorab benannten Schnitt.
- `in-progress` → `open` (blockiert): ein Paket erreicht die Marke mit den Hebeln 1 bis 3 nicht, oder Hebel 3 wird gebraucht und der Architect oder der User gibt ihn nicht frei. Dann geht die Frage mit den Zahlen an den User; die Zeitgrenze bleibt, CO-040 bleibt aktiv.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

DoD erfüllt, Zweig in `main` gemergt, `make gates` dort grün, Closure-Notiz mit Lerneintrag. Der Lauf auf dem Runner ist nicht Teil der Closure (gepusht wird auf Anweisung): er ist der Auflösungs-Trigger von [CO-040](../../carveouts/CO-040-race-gate-rot-in-der-ci.md), den der Integrationsschritt liest.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

**Offene Punkte vor dem Code** (`AGENTS.md` §3.13):

- Der Re-Evaluierungs-Trigger von [ADR-0007](../../adr/0007-race-detektor-im-gate.md) ist eingetreten (ein Paket erreicht 10 Minuten ohne Rennen). Bleibt die Entscheidung, oder braucht es eine neue ADR? — **Ausgang:** offen; Adresse Architect.
- Hebel 3 widerspricht dem Wortlaut von `SPEC-122` Nr. 5 (*Nicht mit einer höheren Grenze*), obwohl die URL-Generator-Tests seit [slice-redaction-header-query](../done/slice-redaction-header-query.md) unter dem Detektor kürzer laufen und dort neu so entstanden; [slice-race-laufzeit](../done/welle-betrieb/slice-race-laufzeit.md) §1 hat eine kleinere Menge als Lockerung ausgeschlossen. Der Architect entscheidet vor dem Code, ob und wie der Vertrag die Ausnahme führt (reine Funktion ohne gemeinsamen Zustand, volle Menge in `make test`, Zahl je Bau-Variante fest) und ob das eine ADR braucht (`AGENTS.md` §3.6) — **Ausgang:** offen; Adresse Architect, bei einer Lockerung darüber hinaus der User.
- Randformen eines neuen Vertrags (§3.12, §3.16): gilt nicht, der Slice liefert keinen neuen Vertrag; ändert der Architect `SPEC-122`, prüft er das — **Ausgang:** offen; Adresse Architect.

**Risiken:**

- Der Runner ist langsamer und wechselnder als die lokale Messform; der Slice kann lokal erfüllt sein und der Lauf dort wieder über 450 s oder rot liegen. — **Ausgang:** offen; Auflösung über [CO-040](../../carveouts/CO-040-race-gate-rot-in-der-ci.md).
- Bis zum Merge kann jeder weitere Push auf einer langsamen Maschine am selben Test rot werden, unabhängig von seinem Inhalt. — **Ausgang:** offen; [CO-040](../../carveouts/CO-040-race-gate-rot-in-der-ci.md).
- `make test` hat dieselbe Grenze je Paket und nennt keine Zeit je Paket; die Stufe brauchte im roten Lauf 633,4 s über alle Pakete. Wie nah `model` dort an 600 s liegt, ist nicht gemessen. Der Implementer nennt die lokale Zeit je Paket ohne Detektor mit; Hebel 1 und 2 wirken auch dort, Hebel 3 nicht. — **Ausgang:** offen.
- Ein Umbau oder Umzug lockert still einen Fänger (`BEO-REPO/anpassung-eines-bestehenden-tests-lockert-seinen-faenger`). — **Ausgang:** offen; DoD Punkt 3.
- Die laufenden Zweige von `welle-odata-v2` ändern Testdateien in `csdlv2` (`slice-v2-funktionsimport`); ein Umzug dort kollidiert beim Merge. Der Zweig nimmt `main` vor dem Handoff auf und teilt neue Tests mit auf. — **Ausgang:** offen.
- Wächst die Zeit wieder mit jedem Slice, reicht der gewonnene Abstand nur begrenzt; kein Gate wird bei 450 s rot (`SPEC-122` Nr. 9). — **Ausgang:** offen; Register `BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze`.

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

Noch offen; wird bei der Closure geschrieben.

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
