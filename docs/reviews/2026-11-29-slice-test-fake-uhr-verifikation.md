# Verifikationsbericht: slice-test-fake-uhr (`TestFakeUhr` prüft `mitFrist` am eigenen Wartenden) — 2026-11-29

**Art:** Verifikation gegen Plan und DoD („bauen wir es richtig?“). Genau ein Lauf. Kein Review, keine Validierung.

**Gegenstand:** Zweig `slice-test-fake-uhr`, HEAD `092a5287`, Basis `986cd0eb`; Code allein `tests/lasttest/uhr_test.go` (54 Einfügungen, 5 Löschungen gegen `f3c3a949`) und der Plan. *alt* ist `f3c3a949`, *neu* ist `092a5287`.

**Eingang:** Plan `slice-test-fake-uhr` (DoD, §1, FU1 bis FU7, §3 mit Negativen 1 bis 3, §6); `LH-QA-06`; [ADR-0007](../plan/adr/0007-race-detektor-im-gate.md); Review `2026-11-29-slice-test-fake-uhr-review` (F-1 MEDIUM, F-2 und F-3 INFO); Gate-Stempel, Gate-Log und Mutations-Logs des Implementers.

## Verdikt

**Bestanden.** Die Liefer-Punkte der DoD sind belegt. F-1 ist gegen die Klasse „Zeitpunkt, an dem die Frist festgelegt wird“ geschlossen, soweit die Frist über `Jetzt` entsteht. Kein HIGH, kein MEDIUM, 1 LOW, 2 INFO.

| ID | Gewicht | Befund | Adresse |
|---|---|---|---|
| V-1 | LOW | Ein Element der Klasse bleibt ungefangen und steht in keinem Negativ: `mitFrist` legt das Ende in der Goroutine über `uhr.Ticker(d)` fest und ruft daneben `WarteBis` mit dem richtigen Zeitpunkt ohne Wirkung (W7b). *alt* ist in 20 von 20 Wiederholungen ohne und mit Detektor rot („nach 5s kein Wert“), *neu* in 20 von 20 grün. Die Prüfung liest den Zeitpunkt des ersten `WarteBis`, nicht, was den Kontext beendet. Die Form braucht zwei Änderungen, von denen eine keinen Zweck hat; mit dem Ticker allein ist *neu* rot (W7a, 20 von 20). Negativ 1 deckt allein ein Ende **vor** der Frist | Planner: Negativ 1 um diese Form erweitern |
| V-2 | INFO | Der Wächter „`goroutine()` unterscheidet zwei Goroutinen“ prüft ein anderes Paar als das, auf dem die Aussage ruht (Aufrufer gegen Goroutine von `mitFrist`). Ein stilles Versagen habe ich nicht gefunden (siehe unten); das Format der Kopfzeile sagt Go nicht zu, das Image ist per Digest gepinnt | keine Aktion |
| V-3 | INFO | Beim Handoff offen: DoD-Häkchen, §7, Register, Paarungen, fünf Risiken in §6 mit Ausgang *offen*, und nach §5 das benannte Negativ zum CI-Lauf, falls vor der Closure nicht gepusht wird | Planner (Closure) |

## DoD

| Punkt | Ergebnis |
|---|---|
| Ursache vor der Änderung nachgestellt, Behebung in derselben Form grün | erfüllt. Log des Implementers von 10:00 bis 10:02, erster Commit 11:03. Selbst nachgestellt, je 10 Wiederholungen: 200 ms Pause im Test und Warten auf 2 Einträge sind *alt* (ohne Detektor) 10 von 10 rot mit der Meldung der CI, *neu* (ohne und det) 0 von 10 |
| Kein Fänger schwächer, der unwirksame wirksam, je Aussage *alt* gegen *neu* mit Zahl, Last, Messendem; keine Zeitgrenze erhöht | erfüllt mit der Ausnahme V-1. Die an den Logs gelesenen Zeilen der Tabellen in §3 decken sich. `wache` 30 s und die Grenzen von 5 s sind unverändert; `bisWahr` ersetzt eine Schleife ohne Grenze |
| `make gates` grün | erfüllt (Gate-Nachweis unten) |
| Review mit Report | erfüllt; der Fix-Commit `092a5287` ist hier gegen F-1 geprüft |
| Closure-Notiz, Register, Risiko-Ausgänge, Paarungen | offen, Sache der Closure |

## Gate-Nachweis

- Stempel: `gates-passed.head` = `092a5287` = HEAD; `gates-passed.diffsha` `d399c186…` = Hash des Arbeitsbaums vor diesem Bericht; beide von 13:18:18, dem Ende des Gate-Logs (`EXIT 0`).
- **Frisch:** `test` (Stufe 508,5 s), `race` (521,9 s), `build`, `lint`, `handbuch` (Prüfschritt); `contract`, `determinism`, `integration`, `security`, `docs-check`, `a-check`, `workflow-check`, `zeichen-check`, `schema-check`, `migration-check`, `baseline-verify` mit grüner Ausgabe; `groessenmarke`: Messung 59 von Marke 800.
- **Aus dem Cache (`CACHED`):** `deps`, `pruefung` (Bau und eigene Tests), Bau von `groessenmarke` und `zeichen`, `katalog-bin` und `katalog` (auch der Lauf `katalog 8/8`), Versionsprüfung der Stufe `race`, in `handbuch` die zuvor frisch gebaute Stufe `build`. Der Slice ändert keine ihrer Eingaben.
- `test` und `race` liefen frisch auf HEAD; ein Nachlauf mit `--no-cache-filter` ist nicht nötig. Zusätzlich selbst: das Paket `tests/lasttest` mit `-count=1` ohne Detektor (45,4 s) und mit Detektor (85,1 s) grün.
- `make gegenproben` nicht gefahren.

## F-1 gegen die Klasse

Achsen: *wo* und *wann* der Zeitpunkt entsteht, *welcher Wert* wartet, *woran* das Ende hängt. Die Mutationen W1 bis W7b nennen weder Review noch Implementer. „Rot“ zählt Wiederholungen in einem Prozess (`-count`), W1 wegen seines Merkers je ein Prozess.

| Mutation in `mitFrist` | *alt* ohne / det | *neu* ohne / det |
|---|---|---|
| W1: Beginn **vor** dem Aufruf (beim ersten Aufruf gemerkt, je Prozess) | 0 von 1 / 0 von 1 | 1 von 1 / 1 von 1 („die Frist beginnt mit dem Aufruf“) |
| W2: der Aufrufer wartet auf den Start der Goroutine, nicht auf das Lesen der Zeit | 20 / 20, nicht aus dem benannten Grund: ohne 20 mit der Meldung der CI, det 18 mit ihr und 2 „nach 5s kein Wert“ | 20 / 20 (benannte Meldung) |
| W3: Ausdruck steht im Aufrufer, ausgewertet erst in der Goroutine | 20 / 20 („nach 5s kein Wert“) | 20 / 20 (benannte Meldung) |
| W5: Zeit auf anderer Goroutine, auf die der Aufrufer wartet (Negativ 3) | nicht gefahren | 20 / 20; das Negativ 3 trifft zu |
| W7a: Ende allein über `uhr.Ticker(d)` in der Goroutine | 20 / 20 („nach 5s kein Wert“) | 20 / 20 („mitFrist trug keinen Wartenden ein“) |
| W7b: wie W7a, daneben `WarteBis` ohne Wirkung | 20 / 20 („nach 5s kein Wert“) | **0 / 0** (V-1) |

**Lücken der Tabellen in §3, selbst geschlossen:**

| Fall | Ergebnis |
|---|---|
| K2 (200 ms, dann `Jetzt` in der Goroutine) *alt*, ohne | 5 von 5 rot, also keine Lockerung |
| K7 (`d` um 1 ns verlängert) *alt*, ohne | 3 von 3 rot |
| M2 *alt*, ohne und det | 0 von 20, ungefangen *alt* wie *neu* (Negativ 1) |
| Lage „verzögert“ am Endstand: unverändert / `d` um 1 s / 59 s kürzer | 0 von 10 / 10 von 10 (auch det für 1 s) / 10 von 10 rot |
| Lage „vorab eingetragen“ am Endstand: `d` um 1 s / 59 s kürzer | 10 von 10 (auch det für 1 s) / 10 von 10 rot |
| Uhr des Tests weckt den Wartenden von `mitFrist` bei Gleichheit nicht, Endstand, ohne | 10 von 10 rot („nach 5s kein Wert“) |

## `goroutine()` und das Format von `runtime.Stack`

- Quelltext des Images (Go 1.27.1): `goroutineheader` schreibt `goroutine ` und die `goid`, danach ` [`. `runtime.Stack` setzt die Traceback-Stufe fest auf 1; `gp=`, `m=` und `mp=` erscheinen deshalb nicht, auch nicht unter `GOTRACEBACK=system` oder `crash` (mit einem Probeprogramm bestätigt). Labels stehen hinter der Klammer.
- Format so geändert, dass der Schnitt für alle Goroutinen gleich ist (Puffer 8 Bytes; Schnitt am ersten Leerzeichen): je 10 von 10 rot am Wächter.
- Format so geändert, dass der Schnitt je Aufruf anders ist (Zähler angehängt): 10 von 10 rot an der Prüfung des Zeitpunkts.
- Beide Richtungen scheitern also laut. Still wirkungslos würde der Test erst, wenn der Schnitt Aufrufer und Goroutine von `mitFrist` gleichsetzte, die zwei Goroutinen des Wächters aber trennte; bei einer eindeutigen, nie wiederverwendeten `goid` kommt das nicht vor (V-2).
- **Flackern:** unverändertes Programm, *neu*, 0 rot in 3000 (ohne), 2000 (det), 2000 und 1000 (`-test.cpu=1`, ohne und det), 2000 (`GOTRACEBACK=system`, ohne) und 1000 (`crash`, det) Wiederholungen. Die `goid` ist je Goroutine fest; ein Wechsel des Threads ändert sie nicht. Als Quelle bleiben die Grenzen der wirklichen Zeit (fünf Grenzen von 5 s, zusammen 25 s unter `wache` 30 s, dazu die erste Schleife ohne eigene Grenze).

## Plan gegen Code

| Prüfung | Ergebnis |
|---|---|
| §3 Zeile `uhr_test.go` gegen den Diff (`vorher`, `bisWahr`, Abschnitt mit `aufrufUhr`, Wächter, zwei Kommentare) | deckt sich |
| §1 *Ausdrücklich NICHT*: `uhr.go`, Zählung in `fakeUhr`, andere Tests, Zeitgrenze, `t.Skip`, Wiederholung, Pause | eingehalten |
| FU6, FU7: übrige Abschnitte unverändert; unter `src/`, `tests/`, `tools/` allein die eine Datei | trifft zu |
| §6, Leser von `wartende()` und `warter` (a bis g) gegen eine Suche in `tests/lasttest/` | vollständig; (c) am Quelltext nachgelesen |
| Größenmarke | 59 Zeilen, Marke 800 |
| Commit-Messages | `LH-QA-06` und ADR genannt |

## Eigene Läufe

Messend: Verifier. Wegwerfkopien im Scratchpad, nur lesend eingehängt, je Lauf ein Container mit `--network none --memory=4g --memory-swap=4g --cpus=4`, im Container allein Go-Befehle. Go 1.27.1, Host mit 20 Prozessoren, geteilt.

- W2, W3, W5, die erste Probe von W1 und das Probeprogramm: Race-Image des Gate-Laufs des Implementers, **ohne die Sperre** (Abweichung von den Übergangsregeln Nr. 1), 1-Minuten-Last 9 bis 20. Die Mutationsläufe daraus sind rot aus dem benannten Grund und hängen an keiner Reihenfolge der Goroutinen. Den Lauf habe ich selbst beendet, als ich die Abweichung bemerkte.
- Alles Übrige unter `flock /tmp/odata-recorder-heavy.lock`, 13:36 bis 14:14, 1-Minuten-Last 3,7 bis 6,3 an den Messpunkten, Image `odata-recorder:race` von 09:10 unter dem eigenen Tag `odata-recorder:uhr-verifier`. Ein erster Anlauf endete in jedem `docker run` mit 125 (Image während des Wartens umgetaggt) und zählt nicht.
- Die Mutationen des Implementers K1 bis K6, K8, K9 habe ich nicht wiederholt, sondern gegen seine Logs gelesen.
