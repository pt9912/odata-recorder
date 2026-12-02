# Review-Report: slice-csdlv2-speicher-a4 — 2026-12-02

**Review-Art:** Code (gegen Plan, Vertrag und Hard Rules)

**Gegenstand:** Zweig `slice-csdlv2-speicher-a4`, Spitze `928588da`, Diff gegen Merge-Basis `733822cb` (3 Commits; `metadata_codec_v2_vertrag.go`, Vertrag zu `make test-race`, Plan).

**Skill:** `.harness/skills/reviewer.md` · **Modell:** Sonnet 5.5 · **Datum:** 2026-12-02

**Eingangs-Kontext:**

- `slice-csdlv2-speicher-a4` (§1, §3 Zeilen A1 bis A4, §6)
- [ADR-0007](../plan/adr/0007-race-detektor-im-gate.md)
- `LH-QA-06`
- `AGENTS.md` §3.6, §3.10, §3.15, §3.17

**Messform der Mutationen:** Wegwerfkopien des Quellstands (`git archive` der Spitze) im Scratchpad unter `speicher-review/`; Container mit `--network none --memory=4g --memory-swap=4g --cpus=4`, Image von `RACE_IMAGE`, Kopie schreibgeschützt eingehängt, Modulcache schreibgeschützt; je Lauf `go test -count=1 -run '^TestVertrag$/^A4' -v` im Paket `csdlv2`, ohne Detektor, ein Prozess je Mutation; Load Average vor den Läufen 8,4 (`uptime`). Keine vollen Race-Läufe, kein `make gates`.

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Der Fänger bindet die Klasse „großes Dokument" nicht an `a4Probe`: Die Mutation `len(f.doc) > a4Probe` auf `> 3000000` in `a4TeilungV2` (nur 2 statt 19 große, 17 große laufen über den Kanal auf allen Arbeitern zugleich) bleibt grün (`höchstens 1 zugleich`, `2 große Dokumente`, PASS in 29 s; 1 von 1 Lauf). Die Zusage des Vertrags (Fänger rot, wenn weniger große gelaufen sind, als die Suite führt) und der Plan (A2 mindestens 2) sehen die Verschiebung der Schwelle nicht; die Heap-Wirkung (mehrere große Dokumente zugleich) kehrt zurück, ohne dass etwas rot wird. | `AGENTS.md` §3.15 (Fänger schmaler als Zusage), §3.17 | `metadata_codec_v2_vertrag.go` · `if len(f.doc) > a4Probe {` in `a4TeilungV2`; `g.gelaufen.Load() != int64(len(gross)) \|\| len(gross) < 2` | ja: die genannte Mutation in einer Wegwerfkopie, `go test -run '^TestVertrag$/^A4'` | Fänger gegen dieselbe Liste wie der Code (Orakel aus dem Code der Aufteilung) |
| F-2 | INFO | Die Zählung der gleichzeitigen großen Dokumente liegt um den ganzen Aufruf von `a4Fall` (Plan, Zeile A1 „zählt zwischen Erwerb und Freigabe"); eine Mutation, die `laufend.Add(-1)` vor `fahre()` setzt, bleibt zusammen mit der alten Verteilung grün (`höchstens 1 zugleich`, 4 Arbeiter, 1 von 1 Lauf). Es ist eine Mutation am Zähler des Fängers, nicht am Code der Suite; die Mutationstabelle führt sie nicht, und es gibt keinen Test des Zählers. | `AGENTS.md` §3.15 | `metadata_codec_v2_vertrag.go` · `g.gelaufen.Add(1)` / `fahre()` / `g.laufend.Add(-1)` in `a4Gross.lauf` | ja: Wegwerfkopie | Zähler des Fängers ohne eigenen Fänger |
| F-3 | INFO | Beleg Laufzeit: `csdlv2` unter 5c im Mittel 166,1 auf 180,5 s (+14 s), Projektion mit *k* = 2,73 auf 453 s vorher und 493 s nachher; beide über 450 s, der Zuwachs wechselt also die Seite der Grenze nicht. Der Plan nennt die Abweichung von der Annahme (19 statt 2 große Dokumente) offen mit Adresse Architect und Planner (§6); die Messung (je 3 Läufe) liegt im Plan, das Review hat die Zeit nicht neu gemessen (eine Zeile A4 allein ohne Detektor: 36,8 s gegen 35,2 s im Plan, ein Lauf). Kein Blocker für diesen Slice; Befund an den Planner (Abstand auf dem Runner). | [ADR-0007](../plan/adr/0007-race-detektor-im-gate.md); der Abstand zu 450 s ist laut Plan nicht zugesagt | Plan §3 *Beleg Laufzeit* und §6 *Abweichung von der Bewertung vor dem Code* | nein (Projektion) | Laufzeit über Grenze der CI, Zuwachs ohne Übergang |

## Prüfung der Aufträge

- **Grenze 512 MiB (`AGENTS.md` §3.6):** `speicherLimit` ist im Diff nicht berührt (Datei `metadata_codec_vertrag.go` unverändert); der Vertrag bestätigt „bleibt, höhere Grenze ist Lockerung". Keine Lockerung. Nebenbefund: das Maß der akzeptierten Negative (a) steht mit Zahl, Last und Zahl der Läufe da.
- **A1-Fänger als Klasse:** Die Zählung (`hoechst > 1`) wird mit der alten Verteilung (`i := w; i += 4`, Variante der Implementer-Mutation) in 1 von 1 Lauf rot (`höchstens 4 zugleich, 19 gelaufen`); ohne Mutation grün (`höchstens 1 zugleich`, 19 gelaufen). Rot bei weniger gelaufenen als geführt gilt gegen `len(gross)`; die Klasse der Schwelle fehlt (F-1).
- **A2/A3-Zählungen:** `a4Voll` (5000) liegt unter `a4Probe` (100000), also zählen `dokumente` und `erwartet` in `a4TeilungV2` dieselben Dokumente wie vorher (alle über `a4Voll` trugen 0 bei); Baseline-Lauf der Spitze: 1536 Dokumente bis 5000 Bytes, 2329540 Zweiteilungen, 19 große. Die Bedingung `dokumente < 300` und `laeufe != erwartet && !unterDetektor` sind unverändert.
- **Aufteilung `a4TeilungV2` und `a4Gross`:** verhält sich wie die Fassung davor (Reihenfolge der Fälle in der Teilung erhalten, Zählung gleich); die großen laufen nun auf dem ersten Arbeiter nacheinander, die kleinen aus einem Kanal. Keine Auffälligkeit in Datenrennen (Zähler atomar); Detektor nicht gefahren (Auftrag).
- **Laufzeit und CI-Projektion:** siehe F-3.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/hexagon/ports/outbound/outboundtest/` (außer F-1, F-2) | geprüft, ohne Befund |
| `harness/vertraege/` (Vertrag zu `make test-race`, Nr. 5 und Stand) | geprüft, ohne Befund (Wortlaut deckt den Code bis auf die Schwelle aus F-1; Maße mit Zahl, Last, Zahl der Läufe) |
| `docs/plan/planning/in-progress/` (Plan §1, §3, §6) | geprüft, ohne Befund (Plan-Nachzug im selben Commit, offener Punkt mit Adresse in §6) |

## Summary

0 HIGH, 1 MEDIUM, 0 LOW, 2 INFO. Gerechnet wurden 3 Mutationen in Wegwerfkopien (alte Verteilung rot; Zähler vor `fahre()` grün; Schwelle der Teilung grün) plus ein Lauf der Spitze grün; je 1 Lauf, ohne Detektor, Zahlen mit Last oben. Die Zusage „zugleich höchstens ein großes Dokument" ist gegen die alte Verteilung gefangen; die Klasse der Schwelle ist die Lücke (F-1).

## Behandlung der Befunde (Planner, Closure 2026-12-02)

| ID | Ausgang |
|---|---|
| F-1 | behoben in `e8fbdfaa` (`a4PruefeTeilungV2`; die Mutation der Schwelle auf `> 3000000` ist rot); Beleg im Register `BEO-REPO/fix-deckt-die-genannte-mutation-nicht-die-klasse` |
| F-2 | INFO vermerkt: Mutation am Zähler des Fängers, nicht am Code der Suite, ohne eigenen Fänger; Vermerk in §3 des Plans |
| F-3 | akzeptiert: Projektion auf dem Runner 453 auf 493 s, beide über 450 s, der Zuwachs wechselt die Seite nicht; Adresse Planner im Register `BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze`; jede CI-Zeile zu `csdlv2` wird gelesen, über 450 s auf dem Runner ist ein Befund, Rot an der Zeitgrenze ein neuer Carveout |

Eine zweite Prüfrunde und eine Verifikation fanden nicht statt (bewusste Abweichung, §7 des Plans).
