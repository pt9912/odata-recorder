# Slice slice-csdlv2-speicher-a4: Höchstens ein großes Dokument zugleich in A4 der Metadaten-Suite für Version 2.0

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** ohne Welle — eine Testzeile, keine Closure-Bedingung neben der DoD. Er ändert keine Datei der Gate-Kette (`Makefile`-Fragmente, `Dockerfile`, `harness/README.md`, `tools/gegenproben/`).

**Bezug:** `LH-QA-06` (Reproduzierbarkeit der Prüfläufe: ein Gate, das ohne Fehler im Code rot wird, ist nicht reproduzierbar), [ADR-0007](../../adr/0007-race-detektor-im-gate.md) (Race-Detektor im Gate; bestätigt, keine Folge-ADR: die Grenze des Speicherwächters bleibt, nichts wird gelockert).

**Berührte Spec-Stellen:** [SPEC-122](../../../../harness/vertraege/SPEC-122-test-race.md) Nr. 5 (*Speicherwächter der Suiten*, vom Architect vor dem Code geschrieben).
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie
(Baseline-Regelwerk `grundlagen-referenz-richtung.md`
§Referenz-Richtung (SDP), `grundlagen-source-precedence.md` §ID-Schema als Klammer).

**Verantwortlich:** pt9912 (Zweig slice-csdlv2-speicher-a4)

**Autor:** pt9912 (Architect, Befund aus dem Gate-Lauf des Zweigs von [slice-v2-schreib-eingabe](../done/slice-v2-schreib-eingabe.md)). **Datum:** 2026-12-02.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar.

**Anlass.** Der erste `make gates` im Zweig von `slice-v2-schreib-eingabe` war rot in `make test-race`, Paket `src/adapters/driven/odata/csdlv2`, das der Zweig nicht berührt: `Speicherwächter: Heap 514 MiB über 512 MiB in der Zeile "A4 Zerlegung in Reads"`; der zweite Lauf war grün (140 s). Seit [slice-race-laufzeit-modell](../done/slice-race-laufzeit-modell.md) laufen in `zeileV2A4` die Dokumente über `a4Probe` reihum auf allen Arbeitern zugleich; das Review dort maß den höchsten Heap von A4 ohne Detektor mit 163 MiB vorher und 305 MiB nachher (je ein Lauf). Das Negativ jenes Plans nannte als Auslöser nur „ein weiteres großes Dokument“; eingetreten ist es ohne neues Dokument. Gezählt (Implementer, eine Protokollzeile je Fall in einer Wegwerfkopie): über `a4Probe` liegen 19 Dokumente, nicht zwei — 14 Paare der Rangfolge (`Paar … vor b Summe`, 2.807.300 bis 2.807.460 Bytes), `65 536 Properties` und `65 537 Properties` (2.807.222 und 2.807.265), `32 768 Properties und 32 768 Navigation-Properties` und `eine Navigation-Property mehr` (3.975.887 und 3.975.966) und `66 Typen mit je 1000 Members` (2.703.439); bei 4 CPUs liefen davon bis zu vier zugleich (Zähler A1 unter der Mutation A1, die die alte Verteilung herstellt: `höchstens 4 zugleich`).

**Ziel:** In A4 der Metadaten-Suite für Version 2.0 läuft zugleich höchstens ein großes Dokument, die kleinen laufen daneben auf den Arbeitern weiter; die Grenze des Speicherwächters (512 MiB), die Fälle, Zerlegungen und Zählungen bleiben (`SPEC-122` Nr. 5, *Speicherwächter der Suiten*).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Eine höhere Grenze des Speicherwächters, weniger Fälle oder Zerlegungen unter dem Detektor — eine Lockerung (`AGENTS.md` §3.6, `SPEC-122` Nr. 5 *Nicht mit einer höheren Grenze*).
- A4 der Suite für Version 4.0 (`zeileA4` in `metadata_codec_vertrag.go`) — Bestand: sie fährt die großen Dokumente schon nacheinander nach den kleinen und blieb seit ihrer Einführung unter der Grenze.
- Ein Abstand des Pakets `csdlv2` unter 450 s auf dem Runner — bleibt das akzeptierte Negativ Z1c von `slice-race-laufzeit-modell`; dieser Slice verspricht ihn nicht und misst nur, dass er ihn nicht verschlechtert (§3, *Laufzeit*).
- Andere Zeilen der Suiten (D9, D10, die Generatoren) — sie liefen nicht über die Grenze; ein Umbau ohne Befund wäre ein anderer Vorgang.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**.

- [x] `zeileV2A4` fährt die Dokumente über `a4Probe` höchstens eines zugleich (Sperre oder eigener Arbeiter, Wahl des Implementer), die übrigen auf `min(GOMAXPROCS, 8)` Arbeitern; jede Zeile der Tabelle *Zusage · Fänger* (§3) hat eine vom Implementer rot gesehene Mutation, A1 in jedem Prozesslauf (`AGENTS.md` §3.10, §3.15).
- [x] Beleg in §3 (*Heap* und *Laufzeit*): höchster Heap der Zeile A4 und Zeit des Pakets `csdlv2` in der Form von `SPEC-217` Nr. 5 c, vorher und nachher, mit Last und Messendem.
- [x] `make gates` grün (auf `1dc2f1f2`).
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register (`../observations/`) fortgeschrieben: Beleg `evidence/slice-csdlv2-speicher-a4.md` in `BEO-REPO/test-fremden-pakets-flackert-unter-last` (Auftreten 2026-12-02 in `csdlv2`, Ausgang dort *geplant* in diesem Slice).
- [x] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [x] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen.

## 3. Plan (vor Code)

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/hexagon/ports/outbound/outboundtest/metadata_codec_v2_vertrag.go` (`zeileV2A4`) | update | große Dokumente höchstens eines zugleich; Zähler der gleichzeitig laufenden und der gelaufenen großen (A1, A2); der Kommentar der Funktion nennt die Reihenfolge (`AGENTS.md` §3.11) |
| `harness/vertraege/SPEC-122-test-race.md` Nr. 5 | update (Architect, vor dem Code, erledigt) | *Speicherwächter der Suiten*: Zusage, Fänger, akzeptierte Negative |

**Beim Start neu gesucht** (Planner, 2026-12-02, `main` `bcebb568`, nach `zeileV2A4`, `a4Probe`, `a4Voll`, `a4RandDetektor`, `A4 Zerlegung`, `MetadataCodecV2Vertrag` und `Speicherwächter` unter `src/`, `tests/`, `tools/`, `harness/vertraege/`): der einzige Aufrufer der Suite ist `src/adapters/driven/odata/csdlv2/leser_test.go`; kein Werkzeug und keine Gegenprobe liest die Zeile oder ihre Protokollzeile. `a4Fall`, `a4Zweiteilungen`, die Konstanten von A4, `speicherLimit` und `speicherwaechter` stehen in `metadata_codec_vertrag.go` (Suite für Version 4.0, dort auch `zeileA4`) und werden von den Suiten für Version 4.0 und 2.0 und von `odata_codec_v2_vertrag.go` gerufen; der Plan ruft sie unverändert (A1 zählt um den Aufruf von `a4Fall`). `drossel` (Rückfall c) steht in `odata_codec_vertrag.go` und ist im selben Paket ohne Änderung rufbar. Kein Pfad kommt in den Block. Braucht der Implementer eine Änderung in `metadata_codec_vertrag.go` (etwa die Protokollzeile des Belegs *Heap* im Wächter statt einer Wegwerfkopie), kommt der Pfad vor dem Code-Commit in den Block, mit Rückgabe an den Planner (`AGENTS.md` §3.13).

**Entscheidung (Architect, 2026-12-02).** *Alternativen:* (a) die großen Dokumente wie in der Suite für Version 4.0 nach den kleinen nacheinander; (b) höchstens eines zugleich, die kleinen daneben; (c) Müllsammlung ab einer Schwelle (`drossel` der Suite der Antworten) bei weiter zwei großen zugleich; (d) höhere Grenze. *Gewählt:* (b). *Verworfen:* (a) verliert die Überlappung mit den kleinen, die Zeit der großen kommt ganz hinzu; (c) lässt zwei lebende Dokumente zugleich im Heap, der Abstand bliebe bei 1,7-fach aus einem Lauf, und eine erzwungene Müllsammlung unter dem Detektor kostet Zeit an einer ungemessenen Stelle; (d) Lockerung. *Folge:* der höchste Heap liegt wieder in der Größenordnung vor `slice-race-laufzeit-modell` (163 MiB, ein großes Dokument), die Zeit wächst höchstens um die Überlappung der zwei großen. (c) bleibt als Rückfall im Vertrag erlaubt: zeigt der Beleg *Heap* in einem Lauf über 256 MiB, nimmt der Implementer ihn in diesem Slice dazu (ab 128 MiB Heap, wie `drossel`), ohne Rückgabe, und nennt die Messung danach.

**Betriebsregeln für alle Rollen:** `Edit` und `Write` auf Repo-Dateien (kein `sed -i`, kein Heredoc, kein `>>`); Commit-Messages per `git commit -F <datei>`; schwere Läufe unter `flock /tmp/odata-recorder-heavy.lock`; `docker run` mit `--memory`.

**Tabelle *Zusage · Fänger*** (`AGENTS.md` §3.15; Architect):

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| A1 | In `zeileV2A4` läuft zugleich höchstens ein Dokument über `a4Probe`, gleich wie viele Arbeiter (`SPEC-122` Nr. 5) | Zähler der laufenden großen Dokumente (atomar, Höchststand je Aufruf der Zeile, zwischen Erwerb und Freigabe um den ganzen Aufruf von `a4Fall`); `t.Errorf` bei Höchststand über 1; mit und ohne Detektor, mit der Mutation in jedem Prozesslauf rot, ohne sie grün (`-count=1`, je mindestens 10 Prozessläufe) | Sperre bzw. eigener Arbeiter entfernt (die großen wieder auf zwei Arbeitern zugleich) | nebenläufig |
| A2 | Jedes Dokument über `a4Probe` läuft weiter durch `a4Fall`, ganz und Byte für Byte (`SPEC-122` Nr. 5, *Fälle bleiben*) | Zähler der gelaufenen großen gleich der Zahl der großen in `alleFaelleV2` und mindestens 2; dazu die Mutation Z4 von `slice-race-laufzeit-modell` (`TestVertrag/A4_Zerlegung_in_Reads` rot) | das zweite große Dokument ausgelassen; die Liste der großen nicht gefahren | andere |
| A3 | Zählung der kleinen unverändert: ohne Detektor `laeufe == erwartet`, mit und ohne mindestens 300 Dokumente bis `a4Voll` | bestehende Prüfung der Zeile, Achse Detektor (mit Detektor allein die Mindestzahl) | ein kleiner Fall ausgelassen (Schleife überspringt den ersten der Liste der kleinen) | andere |
| A4 | Die Grenze des Speicherwächters bleibt 512 MiB, der Wächter bleibt in `MetadataCodecV2Vertrag` | keiner; akzeptiertes Negativ: eine Konstante, ihre Änderung steht im Diff, Review gegen `AGENTS.md` §3.6 (eine höhere Grenze ist eine Lockerung) | `speicherLimit` auf `1 << 30` (bleibt grün, Maß 0 von 1) | andere |

**Beleg *Heap*** (Implementer; kein Fänger, `SPEC-122` Nr. 5 Negativ a): höchster Heap der Zeile A4 (`HeapAlloc`, Takt wie der Wächter, Protokollzeile oder Wegwerfkopie), je drei Läufe mit und ohne Detektor, vorher und nachher, Last vor und nach jedem Lauf, Messender.

**Beleg *Laufzeit*** (Implementer): Zeit von `csdlv2` in der Form von `SPEC-217` Nr. 5 c, vorher und nachher, je mehrere Läufe mit Last (`AGENTS.md` §3.10). *Bewertung vor dem Code (Architect):* lokal lief A4 allein mit den großen nacheinander 68,6 s und auf den Arbeitern 31,9 s bei freien Kernen; in der Form 5c zeigte die Parallelisierung keinen Gewinn (176,3 s vorher, 160,3 bis 178,5 s nachher). Die CI nannte `csdlv2` danach 177 bis 313 s (höchste Zeile im Lauf der Auflösung von [CO-040](../../carveouts/done/CO-040-race-gate-rot-in-der-ci.md) 213,7 s). (b) kostet höchstens die Zeit eines großen Dokuments, weil das zweite nicht mehr neben dem ersten läuft; die kleinen füllen die übrigen Arbeiter. Erwartet ist eine Änderung innerhalb der Streuung; der Abstand zu 450 s auf dem Runner ist nicht zugesagt (§1).

**Umsetzung (Implementer).** Die Dokumente über `a4Probe` laufen nacheinander auf dem ersten Arbeiter (eigener Arbeiter, keine Sperre); die kleinen liegen in einem Kanal, aus dem alle Arbeiter nehmen, der erste nach den großen. Zähler: gleichzeitig laufende große (atomar, Höchststand per Vergleich und Tausch, um den ganzen Aufruf von `a4Fall`), gelaufene große gegen `len(gross)` aus `alleFaelleV2` und mindestens 2, gelaufene kleine gegen `len(klein)` (dazu, über die Tabelle hinaus: fängt das Auslassen eines kleinen Falls auch unter dem Detektor). `dokumente` und `erwartet` zählt die Zeile jetzt aus der Liste der kleinen vor dem Lauf, nicht im Arbeiter, mit denselben Werten; so fängt `laeufe == erwartet` einen kleinen Fall, den der Arbeiter auslässt. Die Teilung in kleine und große steht in `a4TeilungV2`, die Zähler der großen in `a4Gross` (Grenzen der Komplexität des Lint); die Mutationen unten liefen auf der Fassung vor dieser Teilung mit derselben Logik, A1 ist auf der geteilten Fassung wiederholt (unten). `metadata_codec_vertrag.go` bleibt unverändert; die Protokollzeile des Heaps stand allein in einer Wegwerfkopie des Speicherwächters (Höchststand von `HeapAlloc` je Zeile im Takt des Wächters, 20 ms).

**Messform.** Container mit `--network none --memory=4g --memory-swap=4g --cpus=4`, ohne Mount, Image `golang:1.27.1-trixie` (Digest von `RACE_IMAGE`) mit dem Quellstand der Stufe `source`; Host mit 20 Kernen; Last = Load Average (1 min) vor und nach jedem Lauf; Messender Implementer, 2026-12-02, jeder Block unter `flock /tmp/odata-recorder-heavy.lock`. *5c:* `go test -race -count=1 -trimpath -buildvcs=false -json ./...`, alle Pakete in einem Aufruf, leerer Bau-Cache. *A4 allein:* Testbinary des Pakets `csdlv2` (`go test [-race] -c`), je Prozesslauf `-test.run '^TestVertrag$/^A4' -test.count=1 -test.v`.

**Beleg *Heap*** (höchster `HeapAlloc` der Zeile A4, MiB):

| Form | vorher (bis zu vier große zugleich) | nachher (höchstens eines) | Last vorher / nachher |
|---|---|---|---|
| 5c, unter dem Detektor | 289,1 · 275,1 · 279,1 | 162,8 · 164,2 · 160,8 | 8,3 bis 12,5 / 6,6 bis 11,7 |
| A4 allein, unter dem Detektor | 283,9 · 271,0 | 160,9 · 162,5 und 8 weitere 158,8 bis 164,3 | 10,0 bis 12,5 / 4,6 bis 12,4 |
| A4 allein, ohne Detektor | 285,2 · 323,5 · 294,3 | 178,9 · 177,8 · 182,0 | 6,9 bis 7,6 / 6,7 bis 7,4 |

Kein Lauf über 256 MiB nachher; der Rückfall (c) entfällt, die Rückführung nach §4 ebenso. Unter der Mutation A1 (alte Verteilung) lag der Heap bei 272 bis 320 MiB ohne und 275 bis 299 MiB mit Detektor (je 10 Läufe).

**Beleg *Laufzeit*** (Sekunden, Zeile `pass` des Pakets bzw. des Teiltests aus `-json`):

| Form | vorher | nachher |
|---|---|---|
| 5c, Paket `csdlv2` | 172,9 · 170,8 · 154,5 (Mittel 166,1) | 180,5 · 185,9 · 175,0 (Mittel 180,5) |
| 5c, Teiltest A4 in `csdlv2` | 91,2 · 87,4 · 85,2 | 112,0 · 114,5 · 109,8 |
| 5c, Paket `src/bootstrap` (Bezug, unverändert) | 434,7 · 444,1 · 411,2 | 411,3 · 412,9 · 390,1 |
| A4 allein, unter dem Detektor | 32,8 · 36,6 | 62,6 · 60,5 und 8 weitere 56,7 bis 59,3 |
| A4 allein, ohne Detektor | 27,5 · 26,8 · 27,1 | 35,2 · 35,3 · 35,2 |

Last je 5c-Lauf (vor / nach): vorher 8,3/8,6 · 9,7/11,1 · 12,5/9,3; nachher 6,6/10,2 · 11,7/11,2 · 9,3/8,1. *Bewertung:* `csdlv2` wird um rund 14 s länger (Mittel; die Bereiche 154,5 bis 172,9 und 175,0 bis 185,9 überlappen nicht, der Unterschied übersteigt die Streuung dieser drei Läufe knapp); A4 allein unter dem Detektor fast doppelt so lang. Grund: die Bewertung vor dem Code ging von zwei großen Dokumenten aus, es sind 19 (§1 *Anlass*); der erste Arbeiter fährt sie nacheinander, und unter dem Detektor tragen sie den größten Teil der Zeit von A4, weil die kleinen dort nur eine Probe der Zweiteilungen fahren. Mit dem Faktor *k* = 2,73 aus `slice-race-laufzeit-modell` (Projektion, kein Beleg) läge `csdlv2` auf dem Runner bei 180,5 × 2,73 ≈ 493 s nachher gegen 166,1 × 2,73 ≈ 453 s vorher; beide über 450 s. Offener Punkt an Architect und Planner in §6.

**Mutationen** (`AGENTS.md` §3.10; je Prozesslauf ein Prozess, `-test.count=1`):

| Nr. | Mutation | roter Test, Meldung | ohne Detektor | mit Detektor |
|---|---|---|---|---|
| A1 | die großen reihum auf allen Arbeitern (`for i := w; i < len(gross); i += min(GOMAXPROCS, 8)`, die alte Verteilung; Zahl der gelaufenen bleibt 19) | `TestVertrag/A4_Zerlegung_in_Reads`: `große Dokumente: höchstens 4 zugleich, 19 gelaufen` | rot in 10 von 10 Prozessläufen (Last 5,1 bis 11,8) | rot in 10 von 10 (Last 6,9 bis 14,6) |
| A1, ohne Mutation | — | grün, `höchstens 1 zugleich` | grün in 10 von 10 | grün in 10 von 10 A4 allein und in 3 von 3 Läufen 5c |
| A2 | das zweite große ausgelassen (`gross[:1]`, nur das erste der 19 läuft) | `große Dokumente: höchstens 1 zugleich, 1 gelaufen` | rot, 1 von 1 | rot, 1 von 1 |
| A2 | die Liste der großen nicht gefahren (Block des ersten Arbeiters entfernt) | `… höchstens 0 zugleich, 0 gelaufen` | rot, 1 von 1 | rot, 1 von 1 |
| A2, Z4 (Produktcode `csdlv2`) | `strom.Read`: ein Read von einem Byte hinter 100000 gelesenen Bytes endet mit `io.ErrUnexpectedEOF` | `… (2807319 Bytes) zerlegt bei -1 …: … ODR-E6004 …`, 19 Meldungen, eine je großem Dokument | rot, 1 von 1 | rot, 1 von 1 |
| A3 | der erste kleine Fall nicht in den Kanal (`klein[1:]`) | `1537 kleine Dokumente gelaufen, erwartet 1538` | rot, 1 von 1 | rot, 1 von 1 |
| A3 | ein kleiner Fall mit Zweiteilungen gezählt, aber nicht gefahren | `2329536 Läufe der Zweiteilungen, erwartet 2329540` | rot, 1 von 1 | grün, 1 von 1 (Achse Detektor: dort prüft die Zeile allein die Mindestzahl, Negativ der Zeile A3) |
| A4 | `speicherLimit` auf `1 << 30` | keiner | grün, 1 von 1 (Negativ der Zeile A4, Maß 0 von 1) | nicht gefahren |
| A1, Grenze (F-1 des Review) | Schwelle der Teilung in `a4TeilungV2` auf `> 3000000` (2 statt 19 große, 17 laufen über den Kanal zugleich) | `a4PruefeTeilungV2`: `Teilung: 2 große und 1555 kleine, erwartet 19 große über a4Probe von 1557 Fällen` und je großem Dokument unter den kleinen eine Zeile (17) | rot, 1 von 1 (Last 3,7 bis 5,4) | nicht gefahren |
| A1, Grenze, andere Seite | Schwelle auf `> 50000` | keiner: kein Fall der Suite liegt zwischen 50000 und 100000 Bytes, die Mutation ist gleichwertig; ein solcher Fall unter den großen machte `… bis a4Probe unter den großen` rot | grün, 1 von 1 | nicht gefahren |

Last der Einzelläufe 5,9 bis 23,6. Vermerkt (F-2 des Review, INFO): ein Zähler, der `laufend` vor dem Aufruf von `a4Fall` senkt, lässt die alte Verteilung grün; das ist eine Mutation am Fänger selbst, nicht am geprüften Code, ohne eigenen Fänger. Nicht gefahren: die Mutation A1 mit einem Arbeiter (Negativ b von `SPEC-122` Nr. 5; mit einem Arbeiter ist die Mutation gleich dem Code).

Rate A1: rot in jedem Prozesslauf beider Blöcke (20 von 20), mit 4 Arbeitern; auf der Fassung mit `a4TeilungV2` und `a4Gross` wiederholt: rot in 3 von 3 ohne und 3 von 3 mit Detektor, ohne Mutation grün in 2 von 2 ohne Detektor (Last 5,7 bis 7,2); `make gates` fährt die geteilte Fassung; die Rate hängt nicht an der Last, weil die großen Dokumente je Sekunden laufen und die Arbeiter zugleich starten. Mit einem Arbeiter fängt A1 nichts (Negativ b von `SPEC-122` Nr. 5).

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): sofort möglich; das Rot trifft jeden Zweig, der `make gates` fährt. Berührt dieselbe Datei wie ein laufender Zweig von `welle-odata-v2` (Suite für Version 2.0), nimmt dieser Slice `main` vor dem Handoff auf. Eingetreten am 2026-12-02 (Vertrag auf `main` seit `bcebb568`, ein Worktree-Platz frei); keiner der laufenden Zweige berührt die Datei (§6, *Kollision*).

**Größenmarke** (`SPEC-128`; Teil des Architect, den Teil des Planner setzt der Planner vor dem ersten Code-Commit). Der Produktcode ist 0: die Änderung liegt allein im Hilfspaket `outboundtest`, dessen Zeilen der Tabelle zugerechnet sind.

```groessenmarke
pfad: src/hexagon/ports/outbound/outboundtest/metadata_codec_v2_vertrag.go
produktcode: 0
fakes: 0
basis: bcebb568
schaetzung: 325
marke: 500
```

Teil des Planner (2026-12-02, nach `SPEC-128` Nr. 1): 1 Zeile `nebenläufig` (A1), 3 Zeilen `andere` (A2 bis A4), `fakes` 0, `produktcode` 0; keine Schnittfrage. Die Basis ist `main` vor dem Start, der Stand mit dem Vertrag. Kein Teil ist für einen Schnitt beim Handoff benannt.

**Rückführungen — vorab benannt:**

- `in-progress` → `next` (zu groß): gilt praktisch nicht; die Marke liegt weit unter der Schnittgrenze.
- `in-progress` → `open` (blockiert): der Beleg *Heap* liegt auch mit Rückfall (c) über 384 MiB; dann gibt der Implementer an den Architect zurück (`AGENTS.md` §3.13).

## 5. Closure-Trigger

DoD vollständig, Review und Verifikation bestanden (je einmal), `make gates` grün im Hauptbaum, Closure-Notiz in §7 mit Lerneintrag.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst.

**Raster *Operation × Argumentart*** (`AGENTS.md` §3.16; Operation: `zeileV2A4` verteilt die Fälle):

| Argumentart | Ort / Entscheidung |
|---|---|
| kein großes Dokument in der Suite | A2 rot (mindestens 2): weniger Fälle, `SPEC-122` Nr. 5 *Nicht mit einer höheren Grenze* |
| ein großes | A1 trivial erfüllt, A2 rot (mindestens 2), wie oben |
| zwei und mehr (heute 19, §1 *Anlass*) | nacheinander, höchstens eines zugleich, `SPEC-122` Nr. 5 *Speicherwächter der Suiten* |
| ein Arbeiter (`GOMAXPROCS` 1) | Negativ (b) in `SPEC-122` Nr. 5 |
| unter dem Detektor | dieselbe Zusage; die kürzeren Zweiteilungen sind Bestand (`a4RandDetektor`), `SPEC-122` Nr. 5 |
| Abbruch: `a4Fall` endet am ersten Unterschied | gilt nicht: ein gewöhnliches Ende des Aufrufs, die Freigabe folgt ihm (A1 zählt zwischen Erwerb und Freigabe) |
| Abbruch: Panik des Lesers oder des Wächters | gilt nicht: der Prozess endet, ein roter Test nach `SPEC-122` Nr. 3 |
| Wiederholung (`-count=N`) | gilt nicht: die Zähler sind lokal je Aufruf der Zeile |

- Der Heap bleibt auch mit einem großen Dokument zugleich unter Last über 256 MiB — **Ausgang:** entfallen: Heap nachher 161 bis 182 MiB in allen gemessenen Läufen, der Rückfall (c) ist nicht nötig, die Rückführung nach §4 ebenso.
- Die Zeit von `csdlv2` auf dem Runner steigt über 450 s — **Ausgang:** weiter offen, akzeptiert (F-3 des Review): die Projektion auf dem Runner (*k* = 2,73) liegt vorher bei 453 s und nachher bei 493 s, beide über 450 s; sie ist gerechnet, nicht auf dem Runner gelesen. Adresse Planner: `BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze` (Beleg `evidence/slice-csdlv2-speicher-a4.md`); jede CI-Zeile zu `csdlv2` wird weiter gelesen, über 450 s auf dem Runner ist ein Befund nach `SPEC-122` Nr. 5 (Optionen: §6 *Abstand auf dem Runner* von `slice-race-laufzeit-modell`), Rot an der Zeitgrenze ein neuer Carveout.
- **Abweichung von der Bewertung vor dem Code** (Implementer, 2026-12-02): über `a4Probe` liegen 19 Dokumente, nicht zwei (§1 *Anlass*); mit höchstens einem zugleich wird `csdlv2` in der Form 5c um rund 14 s länger (Mittel 166,1 auf 180,5 s, A4 85 bis 91 auf 110 bis 114 s, §3 *Beleg Laufzeit*), statt um höchstens die Zeit eines Dokuments; die Projektion mit *k* = 2,73 liegt vorher und nachher über 450 s. Der Heap liegt nachher bei 161 bis 182 MiB, der Rückfall (c) ist nicht nötig. Zu entscheiden: ob der Zuwachs hingenommen wird oder die großen Dokumente anders verteilt werden (etwa die Paare der Rangfolge aus A4, wenn eine andere Zeile sie ganz und Byte für Byte fährt — eine Änderung der Fälle, nicht Gegenstand dieses Slice); die Maße in `SPEC-122` Nr. 5 Negativ (a) hat der Implementer als Tatsachen nachgezogen. — **Ausgang:** eingetreten, hingenommen (Entscheidung beim Closure, 2026-12-02: der Zuwachs von rund 14 s wechselt die Seite der Grenze nicht, die Projektion lag schon vorher darüber; die Verteilung der Paare der Rangfolge bleibt eine Änderung der Fälle und kein Gegenstand dieses Slice); der Abstand auf dem Runner steht im vorigen Punkt.
- **Kollision mit [`slice-v2-query-plus`](../done/slice-v2-query-plus.md) und [`slice-v2-schreib-eingabe`](../done/slice-v2-schreib-eingabe.md)** (Worktrees `-wt-qplus` und `-wt-eingabe`; Planner beim Start, gelesen an den Diffs ab der Merge-Basis mit `main`, Spitzen `7505d41d` und `df0985b2`): keiner nennt `outboundtest`, `csdlv2` oder `harness/vertraege/`; der erste ändert `urlparserv2`, `src/bootstrap`, `tests/integration`, Handbuch und Spezifikation, der zweite `jsoncodecv2` (eigene Suite im Paket, nicht `metadata_codec_v2_vertrag.go`) und die Spezifikation. Kein gemeinsamer Pfad, kein Konflikt beim Merge erwartet. Bis zum Merge dieses Slice und ihrer Aufnahme von `main` kann ihr `make gates` weiter an A4 rot werden — **Ausgang:** entfallen: beide Slices liegen in `done/`, der Merge von `main` in diesen Zweig (`1dc2f1f2`) lief ohne Konflikt, kein gemeinsamer Pfad.

## 7. Closure-Notiz

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Das Beobachtungs-Register · `grundlagen-traceability.md` §Herkunfts-Anker für Steering-Loop-Regeln.

Angelegt vom Architect am 2026-12-02; gestartet und geschlossen am 2026-12-02. Das zu enge Negativ von `slice-race-laufzeit-modell` steht als Beleg in `BEO-REPO/ein-negativ-benennt-die-ungefangene-klasse-zu-eng`.

**Abweichung vom Ablauf (bewusst, auf Wunsch der Schnelligkeit, weil ein Release wartet):** keine Verifikation. Begründung: reiner Code der Testsuite (`metadata_codec_v2_vertrag.go`) und Belege im Plan, kein Produktcode; das Review lief einmal ([Report](../../../reviews/2026-12-02-slice-csdlv2-speicher-a4-review.md), Spitze `928588da`: 0 HIGH, 1 MEDIUM, 2 INFO), `make gates` ist grün auf `1dc2f1f2` (nach Fix und Merge von `main`). Das Fehlen der Verifikation ist hier benannt, nicht stillschweigend: der Fix von F-1 (`e8fbdfaa`) hat keine zweite Prüfrunde.

- **Geliefert:** `zeileV2A4` fährt die 19 Dokumente über `a4Probe` nacheinander auf dem ersten Arbeiter, die kleinen aus einem Kanal; Heap von 272 bis 323 MiB auf 161 bis 182 MiB, `csdlv2` unter 5c rund 14 s länger (§3 *Beleg Heap*, *Beleg Laufzeit*, Mutationen).
- **Befunde des Review:** F-1 (MEDIUM, die Klasse „großes Dokument" war nicht an `a4Probe` gebunden) behoben in `e8fbdfaa` (`a4PruefeTeilungV2`; die Mutation der Schwelle auf `> 3000000` ist rot). F-2 (INFO, ein Zähler, der vor dem Aufruf von `a4Fall` senkt, ließe die alte Verteilung grün) vermerkt: Mutation am Fänger selbst, ohne eigenen Fänger. F-3 (INFO, Projektion 453 auf 493 s auf dem Runner) akzeptiert, §6.
- **Was hat funktioniert:** A1 als Zähler des Höchststands je Aufruf fängt die alte Verteilung in jedem Prozesslauf (20 von 20 in zwei Blöcken); die Wegwerfkopien des Review fanden die Lücke an der Schwelle, die die Mutationen des Implementer nicht trafen.
- **Was ging anders als geplant:** die Bewertung vor dem Code rechnete mit zwei großen Dokumenten, es sind 19 (§6 *Abweichung*); der Zuwachs der Laufzeit war deshalb 14 s statt höchstens die Zeit eines Dokuments.
- **Steering-Loop-Eintrag:** Sensor ergänzt: Die Teilung der Fälle in einer Suite prüft die Klasse gegen die benannte Schwelle (`a4PruefeTeilungV2`: kein kleines Dokument über, kein großes bis `a4Probe`, Zahl der großen gleich der Fälle über `a4Probe`), nicht nur die Zahl der gelaufenen großen. Lerneintrag: Die Menge, die eine Annahme im Plan zählt („zwei große Dokumente"), wird vor dem Code am Bestand gezählt, und der Fänger bindet die Klasse an die Konstante, die sie bestimmt. Gezählt, nicht verkörpert. Auslöser: `BEO-REPO/ein-negativ-benennt-die-ungefangene-klasse-zu-eng` und `BEO-REPO/fix-deckt-die-genannte-mutation-nicht-die-klasse`. Benannte Spec-Lücke: keine (`SPEC-122` Nr. 5 trägt Zusage, Fänger und Negative).
- **Beobachtungs-Register (`../observations/`):** `evidence/slice-csdlv2-speicher-a4.md` in `BEO-REPO/test-fremden-pakets-flackert-unter-last/` ergänzt (Ausgang: geliefert), in `BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze/` (Adresse Planner, F-3) und in `BEO-REPO/fix-deckt-die-genannte-mutation-nicht-die-klasse/` (F-1); die ersten beiden Einträge trugen schon mehr als 3 Belege und sind in ihrem Ausgang unverändert geführt, kein neuer Eintrag über der Schwelle.
- **Folge-Slices:** keine.
- **Risiken aus §6:** Heap entfallen · Zeit auf dem Runner weiter offen, akzeptiert (Adresse Planner im Register) · Abweichung eingetreten, hingenommen · Kollision entfallen.
- **Drei Paarungen:** Anker: kein Feld `liegt in`, nichts zu prüfen · Folge-Slice: keiner genannt · Register: die drei Belege liegen unter `evidence/`, die Zeigerzeilen in den `state.md` lösen auf.

## 8. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung.

**Vorgelagert — Sub-Area-Wahl prüfen:** eine Sub-Area, `*` (Kürzel `REPO`); alle berührten Sub-Areas GF.

**Vorgelagert — offene Beobachtungen sichten:** `BEO-REPO/test-fremden-pakets-flackert-unter-last` (dieses Auftreten, Ausgang *geplant* hier), `BEO-REPO/rate-ohne-detektor-schwankt-mit-der-last` (Rate von A1 je Prozesslauf, nicht als Größenordnung), `BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze` (Beleg *Laufzeit*); kein Eintrag erreicht mit diesem Slice eine neue Schwelle.
Beim Start nachgezählt (Planner, 2026-12-02): die drei Einträge tragen 7, 15 und 7 Belege. Dazu: `BEO-REPO/laufzeitmessung-widerspricht-sich-unter-last` (verkörpert in `AGENTS.md` §3.10, gilt für den Beleg *Laufzeit*: mehrere Läufe je Seite, Last vor und nach jedem), `BEO-REPO/nebenlaeufiger-lauf-nur-im-glueck-gruen` (verkörpert in `AGENTS.md` §3.10: A1 rot in jedem Prozesslauf) und `BEO-REPO/schwerer-lauf-ohne-die-sperre` (offen, 3×, Sensor ausstehend: jeder Lauf von `csdlv2` unter dem Detektor und jede Messung unter `flock`, §3 *Betriebsregeln*). `BEO-REPO/raten-messung-mit-zusatzlast-im-selben-container` betrifft Zeit-Fänger; A1 ist keiner. Kein Treffer verschiebt den Schnitt.
