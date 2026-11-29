# Review-Report: slice-test-fake-uhr — 2026-11-29

**Review-Art:** Code gegen Plan, Entscheidungen und Hard Rules. Kein Review gegen die DoD (Aufgabe des Verifiers). Genau ein Lauf.

**Gegenstand:** `986cd0eb..ec7fdf1e` (Commit `ec7fdf1e`): `tests/lasttest/uhr_test.go` und der Plan; *alt* ist der Stand `f3c3a949` (Basis des Plans), *neu* der Stand `ec7fdf1e`.

**Skill:** `.harness/skills/reviewer.md` @ Stand des Zweigs (`ec7fdf1e`) · **Modell:** Sonnet 5.5 · **Datum:** 2026-11-29

**Eingangs-Kontext:** Plan `slice-test-fake-uhr` (FU1 bis FU7, Akzeptierte Negative, §6); `LH-QA-06`; [ADR-0007](../plan/adr/0007-race-detektor-im-gate.md); `SPEC-216` Nr. 4 c und 14 a; `AGENTS.md` §3; frühere Reviews am selben Test (`2026-11-24-slice-lasttest-fixtures-review`, Befunde F-5 und F-9) und zur selben Art Änderung (`2026-11-28-slice-test-flackern-review`).

**Urteil:** Kein HIGH, 1 MEDIUM, 0 LOW, 2 INFO. Das Flackern ist behoben, die Prüfung vor der Frist liest den Wartenden von `mitFrist` und fängt die genannten Verkürzungen. Eine Mutation, die der alte Test in jedem Prozess fing, fängt der neue in keinem (F-1).

**Vorgehen.** Image `odata-recorder:race`, je Lauf ein Container mit `--network none --memory=4g --memory-swap=4g --cpus=4`, ein Container zur Zeit, unter `flock /tmp/odata-recorder-heavy.lock`. Wegwerfkopien aus `git archive` beider Stände, nur lesend eingehängt; jede Mutation an einer Kopie im Container, jede Ersetzung verlangt genau eine Fundstelle. „ohne“ ist ohne, „det“ mit `-race`. Messend: Reviewer, geteilter Host mit 20 Prozessoren, 1-Minuten-Last 2,0 bis 18. `make gegenproben` und `make gates` wurden nicht gefahren.

**Unverändertes Programm** (je Prozess `TestFakeUhr` einmal):

| Lauf | alt rot | neu rot |
|---|---|---|
| ohne, 2000 Prozesse, 40 zugleich | 0 | 0 |
| det, 2000 Prozesse, 40 zugleich | 5 (Meldung der CI) | 0 |
| ohne und det, `-test.cpu=1`, je 500 Prozesse, 20 zugleich | nicht gefahren | 0 und 0 |
| ohne und det, ein Prozess mit `-test.count=3000` | nicht gefahren | grün |
| das Paket, ohne, ein Lauf | nicht gefahren | grün |

**Eigene Mutationen an `TestFakeUhr`** (in `uhr.go`; je 20 Prozesse, wenn nicht anders genannt; „rot ohne / det“):

| Mutation | alt | neu |
|---|---|---|
| M1: `bis := uhr.Jetzt().Add(d)` erst in der Goroutine | 20 / 20 („nach 5s kein Wert“) | **0 / 0** (F-1) |
| M1 mit 200 ms Pause davor | 20 / 20 | **0 / 0** |
| M2: Goroutine ruft `cancel(errFrist)` vor `WarteBis`, trägt also ein | 0 / 0 | 0 / 0 (F-2) |
| M3: zweiter Weg über `uhr.Ticker(d/2)` beendet mit `errFrist`, der Wartende bleibt | 0 / 1 (das Flackern, nicht die Mutation) | 0 / 0 (F-2) |
| `d` um 1 s weniger 1 ns verkürzt | nicht gefahren | 0 / 0 (Negativ (1)) |
| `d` um 1 s bzw. um 1 s und 1 ns verkürzt | nicht gefahren | 20 / 20 („vor der Frist frei“) |
| `d` um `d/4` verkürzt (nur ohne) | nicht gefahren | 20 |
| Frist 0; keine Goroutine (je nur ohne) | nicht gefahren | 20 und 20 („trug keinen Wartenden ein“) |
| die Funktion zum Beenden gibt `errFrist` | nicht gefahren | 20 / 20 |
| zwei Goroutinen mit `WarteBis` | nicht gefahren | 17 / 12 (Meldung meist „trug keinen Wartenden ein“; keine Zusage des Plans) |

**Dieselben Mutationen am Paket** (neu, ohne, ein Lauf je Mutation): M1 rot an `TestGesamtfrist`, `TestAbbruchUndFrist`, `TestMeldungBeiBeendetemKontext`; M2 rot (unter anderem `TestAblauf`, `TestAbbruch`, dann `panic`); M3 rot (unter anderem `TestAufbauFrist`, `TestNachlaufWarten`); `d` um 1 ns verkürzt rot (`TestAufbauFrist`, `TestNachlaufWarten`, `TestBeendeBinaer` und weitere, wie Negativ (1) sagt).

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Wird der Zeitpunkt der Frist erst in der Goroutine von `mitFrist` berechnet (die Frist beginnt dann nicht mit dem Aufruf, `SPEC-216` Nr. 4 c *Beginn + Frist*), war der alte `TestFakeUhr` in 80 von 80 Prozessen rot, der neue ist in 80 von 80 grün, weil er auf den Eintrag wartet, bevor er die Uhr vorstellt. Übrig bleiben drei Tests des Ablaufs, die es nicht nennen und je nach Reihenfolge fangen: det zusammen 17 von 20 (einzeln 17, 14 und 1 von 20), ohne 20 von 20 (einzeln 20, 20 und 17), je 20 Prozesse, 4 zugleich; eine solche Änderung kann die Stufe `race` also grün passieren. Der Plan führt weder den Verlust noch ein Negativ mit Grund, Folge und Maß. | `AGENTS.md` §3.15 (Negativ mit Grund, Folge, Maß), §3.10 (Rate); Reviewer-Skill (Fänger nur mit Wahrscheinlichkeit, Rate nicht benannt); `SPEC-216` Nr. 4 c; `LH-QA-06` | `tests/lasttest/uhr_test.go` · `if !bisWahr(func() bool { return u.wartende() == vorher+1 }) {` | ja — M1: `TestFakeUhr` bleibt grün | Anpassung eines bestehenden Tests lockert seinen Fänger |
| F-2 | INFO | Endet der Kontext vor der Frist auf einem anderen Weg, während der Wartende noch wartet (M2, M3), bleibt `TestFakeUhr` grün, alt wie neu; die Prüfung liest allein den Eintrag, wie Kopfkommentar und Ziel es sagen. Das Paket wird in je einem Lauf rot; Negativ (1) spricht allein von der um weniger als 1 s verkürzten Frist. Kein Verlust durch diesen Diff; zuständig: Planner. | Maintainability; `AGENTS.md` §3.15 | `tests/lasttest/uhr_test.go` · `t.Fatal("mitFrist ließ den Wartenden vor der Frist frei")` | ja — M2, M3 an `TestFakeUhr` | Prüfung liest den Wartenden, nicht den Kontext |
| F-3 | INFO | Der Satz „Grenze: … bleibt sein Eintrag und zählt mit“ stimmt mit dem Code überein und hat keinen Test: das Paket bleibt grün, wenn die Uhr den Eintrag beim Ende des Kontexts entfernt, und ebenso (eine Form, die der Plan nicht nennt), wenn sie bei schon beendetem Kontext nichts einträgt. Er sagt als Grenze eines Test-Helfers kein Verhalten des Programms zu, und Negativ (2) nennt Grund und Folge; keine Aktion erwartet. | `AGENTS.md` §3.7 (Klasse Grenze), §3.11, §3.15 | `tests/lasttest/uhr_test.go` · `endet ein Aufruf über seinen Kontext, bleibt sein Eintrag und zählt mit.` | ja — beide Mutationen, ein Lauf des Pakets je | Grenze eines Test-Helfers ohne Test |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| Flackern des neuen Tests: `vorher` wird gelesen, nachdem jedes frühere `WarteBis` zurückgekehrt oder per `<-fertig` abgeholt ist, es gibt keinen Nachzügler auf dieser Uhr; `Vorstellen` entfernt erreichte Einträge unter der Sperre vor seiner Rückkehr; der Eintrag mit 1 h wird von den Vorstellungen des Tests (zusammen 85 s) nicht erreicht | geprüft, ohne Befund (Läufe oben) |
| Zeitgrenzen: `wache` 30 s und `warteAuf` 5 s unverändert, keine erhöht; die unbegrenzte Schleife vor der Prüfung ist durch `bisWahr` (5 s) ersetzt, die Summe der drei Grenzen bleibt unter der Wache; keine Pause, kein `t.Skip`, keine Wiederholung | geprüft, ohne Befund |
| Übrige Abschnitte von `TestFakeUhr` und die Anweisungen von `fakeUhr` unverändert (FU6); außer `tests/lasttest/uhr_test.go` ändert sich unter `src/`, `tests/`, `tools/` nichts (FU7) | geprüft, ohne Befund |
| Kommentare im Diff (§3.7, §3.11): Kopfkommentar von `TestFakeUhr`, `wartende()`, Zeile vor `vorher` | geprüft, ohne Befund außer F-2 und F-3 |
| Nachstellung und Ursache: die Meldung der CI am alten Test natürlich beobachtet (5 von 2000, det), am neuen nicht; die gelesene Ursache deckt sich mit dem Quelltext. Die erzwungenen Formen des Plans (§3 *Nachstellung*) wurden nicht nachgestellt, seine Mutationstabelle nicht Zeile für Zeile nachgemessen | geprüft, ohne Befund |
| Plan §6, Menge der Leser von `wartende()` und `warter` (a bis g) gegen eine Suche über `tests/lasttest/` und das Urteil je Stelle am Quelltext | geprüft, ohne Befund |
| Plan §1, §3, §6 als Zustandsfelder; Größenmarke (14 Zeilen Differenz an der Datei des Blocks, Marke 800); Commit-Message mit `LH-QA-06` und [ADR-0007](../plan/adr/0007-race-detektor-im-gate.md); keine Suppression, kein Gate geändert | geprüft, ohne Befund außer F-1 |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 1 |
| LOW | 0 |
| INFO | 2 |

**Finding-Klassen dieses Laufs:** Anpassung eines bestehenden Tests lockert seinen Fänger · Prüfung liest den Wartenden, nicht den Kontext · Grenze eines Test-Helfers ohne Test

## Verdikt

**Merge-blockierend:** ja, wegen F-1 (Fänger oder Negativ mit Grund, Folge und Maß). Die Behebung des Flackerns selbst ist ohne Befund.

**Übergabe:** F-1 an den Implementer, F-2 an den Planner; F-3 ohne Aktion. Die Finding-Klassen gehen in die Slice-Closure §7. Der Report ersetzt keine Verifikation.
