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

**Anlass.** Der erste `make gates` im Zweig von `slice-v2-schreib-eingabe` war rot in `make test-race`, Paket `src/adapters/driven/odata/csdlv2`, das der Zweig nicht berührt: `Speicherwächter: Heap 514 MiB über 512 MiB in der Zeile "A4 Zerlegung in Reads"`; der zweite Lauf war grün (140 s). Seit [slice-race-laufzeit-modell](../done/slice-race-laufzeit-modell.md) laufen in `zeileV2A4` die zwei Dokumente über `a4Probe` (2.807.319 und 2.807.369 Bytes) zugleich auf zwei Arbeitern; das Review dort maß den höchsten Heap von A4 ohne Detektor mit 163 MiB vorher und 305 MiB nachher (je ein Lauf). Das Negativ jenes Plans nannte als Auslöser nur „ein weiteres großes Dokument“; eingetreten ist es ohne neues Dokument.

**Ziel:** In A4 der Metadaten-Suite für Version 2.0 läuft zugleich höchstens ein großes Dokument, die kleinen laufen daneben auf den Arbeitern weiter; die Grenze des Speicherwächters (512 MiB), die Fälle, Zerlegungen und Zählungen bleiben (`SPEC-122` Nr. 5, *Speicherwächter der Suiten*).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Eine höhere Grenze des Speicherwächters, weniger Fälle oder Zerlegungen unter dem Detektor — eine Lockerung (`AGENTS.md` §3.6, `SPEC-122` Nr. 5 *Nicht mit einer höheren Grenze*).
- A4 der Suite für Version 4.0 (`zeileA4` in `metadata_codec_vertrag.go`) — Bestand: sie fährt die großen Dokumente schon nacheinander nach den kleinen und blieb seit ihrer Einführung unter der Grenze.
- Ein Abstand des Pakets `csdlv2` unter 450 s auf dem Runner — bleibt das akzeptierte Negativ Z1c von `slice-race-laufzeit-modell`; dieser Slice verspricht ihn nicht und misst nur, dass er ihn nicht verschlechtert (§3, *Laufzeit*).
- Andere Zeilen der Suiten (D9, D10, die Generatoren) — sie liefen nicht über die Grenze; ein Umbau ohne Befund wäre ein anderer Vorgang.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**.

- [ ] `zeileV2A4` fährt die Dokumente über `a4Probe` höchstens eines zugleich (Sperre oder eigener Arbeiter, Wahl des Implementer), die übrigen auf `min(GOMAXPROCS, 8)` Arbeitern; jede Zeile der Tabelle *Zusage · Fänger* (§3) hat eine vom Implementer rot gesehene Mutation, A1 in jedem Prozesslauf (`AGENTS.md` §3.10, §3.15).
- [ ] Beleg in §3 (*Heap* und *Laufzeit*): höchster Heap der Zeile A4 und Zeit des Pakets `csdlv2` in der Form von `SPEC-217` Nr. 5 c, vorher und nachher, mit Last und Messendem.
- [ ] `make gates` grün.
- [ ] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register (`../observations/`) fortgeschrieben: Beleg `evidence/slice-csdlv2-speicher-a4.md` in `BEO-REPO/test-fremden-pakets-flackert-unter-last` (Auftreten 2026-12-02 in `csdlv2`, Ausgang dort *geplant* in diesem Slice).
- [ ] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [ ] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen.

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
| zwei (heute) und mehr | nacheinander, höchstens eines zugleich, `SPEC-122` Nr. 5 *Speicherwächter der Suiten* |
| ein Arbeiter (`GOMAXPROCS` 1) | Negativ (b) in `SPEC-122` Nr. 5 |
| unter dem Detektor | dieselbe Zusage; die kürzeren Zweiteilungen sind Bestand (`a4RandDetektor`), `SPEC-122` Nr. 5 |
| Abbruch: `a4Fall` endet am ersten Unterschied | gilt nicht: ein gewöhnliches Ende des Aufrufs, die Freigabe folgt ihm (A1 zählt zwischen Erwerb und Freigabe) |
| Abbruch: Panik des Lesers oder des Wächters | gilt nicht: der Prozess endet, ein roter Test nach `SPEC-122` Nr. 3 |
| Wiederholung (`-count=N`) | gilt nicht: die Zähler sind lokal je Aufruf der Zeile |

- Der Heap bleibt auch mit einem großen Dokument zugleich unter Last über 256 MiB — **Ausgang:** weiter offen: Rückfall (c) in §3, Rückführung in §4.
- Die Zeit von `csdlv2` auf dem Runner steigt über 450 s — **Ausgang:** weiter offen: Beleg *Laufzeit*; ein Befund nach `SPEC-122` Nr. 5 geht an den Planner, die Optionen stehen in §6 *Abstand auf dem Runner* von `slice-race-laufzeit-modell`.
- **Kollision mit [`slice-v2-query-plus`](../done/slice-v2-query-plus.md) und [`slice-v2-schreib-eingabe`](../done/slice-v2-schreib-eingabe.md)** (Worktrees `-wt-qplus` und `-wt-eingabe`; Planner beim Start, gelesen an den Diffs ab der Merge-Basis mit `main`, Spitzen `7505d41d` und `df0985b2`): keiner nennt `outboundtest`, `csdlv2` oder `harness/vertraege/`; der erste ändert `urlparserv2`, `src/bootstrap`, `tests/integration`, Handbuch und Spezifikation, der zweite `jsoncodecv2` (eigene Suite im Paket, nicht `metadata_codec_v2_vertrag.go`) und die Spezifikation. Kein gemeinsamer Pfad, kein Konflikt beim Merge erwartet. Bis zum Merge dieses Slice und ihrer Aufnahme von `main` kann ihr `make gates` weiter an A4 rot werden — **Ausgang:** weiter offen: erneuter Lauf, kein Befund an ihrem Zweig.

## 7. Closure-Notiz

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Das Beobachtungs-Register · `grundlagen-traceability.md` §Herkunfts-Anker für Steering-Loop-Regeln.

Angelegt vom Architect am 2026-12-02; gestartet am 2026-12-02, noch ohne Code. Das zu enge Negativ von `slice-race-laufzeit-modell` steht als Beleg in `BEO-REPO/ein-negativ-benennt-die-ungefangene-klasse-zu-eng`.

## 8. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung.

**Vorgelagert — Sub-Area-Wahl prüfen:** eine Sub-Area, `*` (Kürzel `REPO`); alle berührten Sub-Areas GF.

**Vorgelagert — offene Beobachtungen sichten:** `BEO-REPO/test-fremden-pakets-flackert-unter-last` (dieses Auftreten, Ausgang *geplant* hier), `BEO-REPO/rate-ohne-detektor-schwankt-mit-der-last` (Rate von A1 je Prozesslauf, nicht als Größenordnung), `BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze` (Beleg *Laufzeit*); kein Eintrag erreicht mit diesem Slice eine neue Schwelle.
Beim Start nachgezählt (Planner, 2026-12-02): die drei Einträge tragen 7, 15 und 7 Belege. Dazu: `BEO-REPO/laufzeitmessung-widerspricht-sich-unter-last` (verkörpert in `AGENTS.md` §3.10, gilt für den Beleg *Laufzeit*: mehrere Läufe je Seite, Last vor und nach jedem), `BEO-REPO/nebenlaeufiger-lauf-nur-im-glueck-gruen` (verkörpert in `AGENTS.md` §3.10: A1 rot in jedem Prozesslauf) und `BEO-REPO/schwerer-lauf-ohne-die-sperre` (offen, 3×, Sensor ausstehend: jeder Lauf von `csdlv2` unter dem Detektor und jede Messung unter `flock`, §3 *Betriebsregeln*). `BEO-REPO/raten-messung-mit-zusatzlast-im-selben-container` betrifft Zeit-Fänger; A1 ist keiner. Kein Treffer verschiebt den Schnitt.
