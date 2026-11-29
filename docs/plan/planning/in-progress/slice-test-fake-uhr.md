# Slice slice-test-fake-uhr: `TestFakeUhr` prüft die Frist von `mitFrist` am Wartenden von `mitFrist` und flackert nicht mehr

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** ohne Welle — keine Closure-Bedingung, die von der DoD verschieden wäre. Kein Kettenslice (Nr. 7 der [Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln)): er ändert allein eine Testdatei unter `tests/lasttest/`, und `tests/` ist keine Eingabe des Stempels der Gegenproben.

**Bezug:** `LH-QA-06` (Reproduzierbarkeit der Prüfläufe), [ADR-0007](../../adr/0007-race-detektor-im-gate.md) (das Rot kam aus der Stufe `race`), Register `BEO-REPO/test-fremden-pakets-flackert-unter-last`.

**Berührte Spec-Stellen:** `SPEC-216` Nr. 4 c (die Frist ist bei Erreichen abgelaufen, Gleichheit eingeschlossen) und Nr. 14 a (Zeit über die Uhr). Der Slice ändert keine Stelle.
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie.

**Verantwortlich:** pt9912 (Zweig `slice-test-fake-uhr`, Worktree `/Development/odata-recorder-wt-uhr`; der Zweig entsteht von `main` nach den Start-Commits, der Start liegt auf `main`)

**Autor:** pt9912 (Planner, nach dem roten CI-Lauf auf `main`). **Datum:** 2026-11-29.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar.

**Ziel:** `TestFakeUhr` (`tests/lasttest/uhr_test.go`) wird nicht mehr aus einem Grund rot, den das Programm nicht hat, seine Prüfung „vor der Frist nicht frei“ liest den Wartenden von `mitFrist`, und er prüft, dass die Frist mit dem Aufruf beginnt (Befund F-1 des Reviews `2026-11-29-slice-test-fake-uhr-review`).

**Anlass** (gelesen am Log, `gh run view 46242015993 --log-failed`): CI-Lauf 46242015993 auf `main` (`f3c3a949`) war im Schritt `make gates`, Stufe `race`, rot: `--- FAIL: TestFakeUhr`, `uhr_test.go:208: mitFrist ließ den Wartenden vor der Frist frei`, Paket `tests/lasttest` 60,376 s. `git diff d5b7dae7..f3c3a949` ist unter `src/`, `tests/` und `tools/` leer; der Lauf auf `d5b7dae7` und die vier davor waren grün.

**Gelesene Ursache** (Planner, 2026-11-29, `f3c3a949`; aus dem Quelltext gelesen; vom Implementer vor der Änderung nachgestellt und bestätigt, §3 *Nachstellung*):

- `TestFakeUhr` ruft vor dem Abschnitt `mitFrist` einmal `u.WarteBis` mit beendetem Kontext und dem Zeitpunkt `start` plus 1 h. `fakeUhr.WarteBis` trägt den Wartenden in `warter` ein und kehrt über `ctx.Done()` zurück, **ohne den Eintrag zu entfernen**; `Vorstellen` erreicht den Zeitpunkt im Test nicht.
- Im Abschnitt `mitFrist` ist `wartende()` deshalb schon vorher 1, und `for u.wartende() < 1` wartet nicht auf die Goroutine von `mitFrist`.
- Hat die Goroutine ihr `WarteBis` bei der Prüfung noch nicht erreicht, liest `u.wartende() != 1` den alten Eintrag: grün, ohne Aussage über `mitFrist`. Hat sie es erreicht, ist die Zahl **2**: rot mit der Meldung der CI. Die Zahl 0 kommt dabei nicht vor. Ticker stehen in `tickers` und zählen in `wartende()` nicht.
- Folge neben dem Flackern: bei einer um 1 s zu kurzen Frist ist die Zahl in beiden Lagen 1, die Prüfung fängt sie also nicht. Die Warteschleife kam mit `cef92627` (Fix-Runde zum Befund F-5 des Reviews `2026-11-24-slice-lasttest-fixtures-review`: 59 s zu kurz, 0 von 40 rot); der alte Eintrag stand damals schon davor.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Eine Änderung an `tests/lasttest/uhr.go` (`mitFrist`, `systemuhr`) oder an anderem Code, der keine Testdatei ist — nach der gelesenen Ursache liegt der Fehler im Aufbau des Tests; zeigt die Nachstellung etwas anderes, hält der Implementer an (§4).
- Eine Änderung, wie `fakeUhr` abgebrochene Wartende zählt (Entfernen bei `ctx.Done()`) — `wartende()` und `warter` lesen auch Tests in `auswertung_test.go`, `prozess_test.go` und `takt_test.go`; deren Zählbasis zu ändern ist ein anderer Vorgang mit eigenen Mutationen, und keiner dieser Tests ist als rot festgehalten. Der Kommentar an `wartende()` („Zahl der Wartenden in WarteBis“) darf der Slice berichtigen (`AGENTS.md` §3.11).
- Dieselbe Form in anderen Tests (ein Warten auf eine Zahl, die ein früherer Abschnitt schon erfüllt) — der Slice sucht und nennt sie in §6, er ändert sie nicht.
- Eine höhere Zeitgrenze, ein Zurückstellen (`t.Skip`), eine Wiederholung oder eine feste Pause als Behebung — sie verschiebt den Bruch oder nimmt dem Test die Aussage (Lehre aus [slice-test-flackern](../done/slice-test-flackern.md) §7).
- `slice-race-laufzeit` — er ändert nichts unter `tests/`, dieser Slice nichts außerhalb von `tests/lasttest/uhr_test.go` und seinem Plan.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**.

- [ ] Die Ursache ist **vor** der Änderung nachgestellt: eine erzwungene Form macht den unveränderten Test mit der Meldung der CI rot (Wegwerfkopie im Container); mit der Behebung ist dieselbe Form grün. Trifft die gelesene Ursache nicht zu, steht die belegte hier, bevor Code entsteht.
- [ ] Kein Fänger wird schwächer und der unwirksame wird wirksam: je geänderter Aussage dieselbe Mutation **alt gegen neu** (FU2 bis FU5), mit Zahl der Prozesse, Last und Messendem; keine Zeitgrenze erhöht.
- [ ] `make gates` grün.
- [ ] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register (`../observations/`) fortgeschrieben; keine Beobachtung angefallen ist ebenfalls eine Antwort und wird in §7 notiert.
- [ ] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [ ] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen.

## 3. Plan (vor Code)

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `tests/lasttest/uhr_test.go` | update | `TestFakeUhr`: der Abschnitt `mitFrist` liest die Zahl der Einträge vor dem Aufruf (`vorher`), wartet mit `bisWahr` (eigenes Ende, 5 s wie bisher in der Datei) auf `vorher+1`, sonst Meldung „mitFrist trug keinen Wartenden ein“, und prüft 1 s vor der Frist auf `vorher+1`; Kommentar an `wartende()` und Kopfkommentar von `TestFakeUhr` (er nannte „erst über der Frist“; geprüft sind 1 s davor und das Erreichen) auf den Stand des Codes (DoD 1 und 2). Fix-Runde nach dem Review: am Ende von `TestFakeUhr` ein eigener Abschnitt mit der Uhr `aufrufUhr`, die allein der Goroutine des Aufrufs die Zeit der Uhr zeigt, jeder anderen eine um 1 h spätere, und den Zeitpunkt meldet, auf den `WarteBis` warten soll; der Test verlangt „Zeit beim Aufruf plus Frist“, auf die Nanosekunde (Uhr und Frist ohne volles Maß). Davor prüft er, dass `goroutine()` zwei Goroutinen unterscheidet. Kein Warten auf eine Reihenfolge, keine Pause |

**Tabelle *Zusage · Fänger*** (`AGENTS.md` §3.15; Planner beim Start; kein Architect-Lauf, weil der Slice keinen neuen Vertrag liefert und keine Entscheidung offen ist: er ändert einen Test, dessen Zusagen in `SPEC-216` Nr. 4 c und 14 a und in seinem Kopfkommentar stehen). Spalten nach `SPEC-128` Nr. 3 a. Nachstellung und Mutation laufen nur in einer Wegwerfkopie im Container, nie als Änderung im Zweig. *Alt* ist der Stand `f3c3a949`, *neu* der Stand des Slice. „Verzögert“ heißt: die Goroutine von `mitFrist` erreicht ihr `WarteBis` erst nach der Prüfung bzw. so spät wie möglich; „vorab eingetragen“: sie steht vor der Prüfung in der Uhr. Beide Lagen werden erzwungen, nicht dem Zufall überlassen.

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| FU1 | Ist der Wartende von `mitFrist` vor der Prüfung eingetragen, ist `TestFakeUhr` mit unverändertem Programm grün (Nachstellung: alt rot mit der Meldung der CI, neu grün) | `TestFakeUhr` mit erzwungener Lage „vorab eingetragen“ | die Behebung entfernt, die erzwungene Lage bleibt | nebenläufig |
| FU2 | Die Prüfung vor der Frist fängt eine zu kurze Frist: 1 s und 59 s zu kurz sind in jedem Prozess rot, in beiden Lagen | `TestFakeUhr` | `bis` in `mitFrist` um 1 s bzw. 59 s verkürzt; je ohne Zwang, verzögert und vorab eingetragen; alt gegen neu | nebenläufig |
| FU3 | Die Frist beginnt mit dem Aufruf von `mitFrist` und läuft bei Erreichen von *Beginn + Frist* ab (Gleichheit eingeschlossen), Ursache `errFrist` (`SPEC-216` Nr. 4 c) | `TestFakeUhr` | `mitFrist` beendet nie; Ursache `context.Canceled`; die Uhr des Tests weckt bei Gleichheit nicht; der Zeitpunkt entsteht auf einer anderen Goroutine als der des Aufrufs oder weicht von *Beginn + Frist* ab; alt gegen neu | nebenläufig |
| FU4 | Die Funktion zum Beenden gibt nicht `errFrist` als Ursache | `TestFakeUhr` | die zurückgegebene Funktion beendet mit `errFrist`; alt gegen neu | nebenläufig |
| FU5 | Trägt `mitFrist` keinen Wartenden ein, endet der Test mit eigener Meldung, nicht mit dem `panic` der Wache und nicht an der Zeitgrenze des Pakets | `TestFakeUhr` | `mitFrist` startet seine Goroutine nicht; alt gegen neu | nebenläufig |
| FU6 | Die übrigen Aussagen von `TestFakeUhr` (`WarteBis` vor, bei und nach der Zeit und mit beendetem Kontext; Ticker vor und nach dem Intervall und gestoppt) bleiben | `TestFakeUhr`, Diff: keine dieser Zeilen geändert | ändert der Slice eine davon oder `fakeUhr`, je Zeile dieselbe Mutation alt gegen neu | andere |
| FU7 | Außer `tests/lasttest/uhr_test.go` ändert sich kein Code; keine Zeitgrenze steigt, keine Prüfung entfällt, die übrigen Tests des Pakets bleiben grün | `git diff --stat` und Diff der Datei; `make test`, `make test-race` (`TestPaketOhneZeit`) | eine feste Pause über eine Funktion der Zeit in einer anderen Testdatei: `TestPaketOhneZeit` rot; eine erhöhte Grenze fällt allein dem Review auf | andere |

Der Bericht nennt je Zeile Mutation, alten und neuen Befund (Meldung) und die Rate mit Zahl der Prozesse, Last und Messendem (`AGENTS.md` §3.10); der Implementer trägt dieselbe Tabelle in §3 ein. Dazu die Läufe des unveränderten Programms mit dem neuen Test: viele Prozesse ohne und mit Detektor (Zahl, Last, Messender), dazu die natürliche Rate des alten Tests, wenn sie sich zeigt; zeigt sie sich nicht, ruht die Aussage auf der erzwungenen Form, und das steht so da.

```groessenmarke
pfad: tests/lasttest/uhr_test.go
produktcode: 0
fakes: 0
basis: f3c3a949
schaetzung: 585
marke: 800
```

**Messbedingungen** (Implementer, 2026-11-29): Image `odata-recorder:race` (Go 1.27.1), je Lauf ein Container mit `--network none --memory=4g --memory-swap=4g --cpus=4`, Worktree nur lesend eingehängt, Änderungen allein an der Kopie unter `/tmp` des Containers (jede Ersetzung verlangt genau eine Fundstelle), unter `flock /tmp/odata-recorder-heavy.lock`. Je Prozess `-test.run '^TestFakeUhr$' -test.count=1`; „ohne“ ist ohne, „det“ mit `-race`. 1-Minuten-Last des Hosts (geteilt, 20 Kerne) 2,6 bis 7,9; bei der Pause im Test mit der Behebung 8 bis 14, bei der Rate mit 20 Prozessen 4,5 bis 19. Die Skripte liegen im Scratchpad und sind nicht Teil des Repos.

**Nachstellung** (am unveränderten Test, Stand `f3c3a949`, vor der ersten Änderung; je 20 Prozesse ohne und 20 det, 4 zugleich):

| Form in der Wegwerfkopie | alt: rot ohne / det | Meldung |
|---|---|---|
| unverändert | 0 / 0 | — |
| 200 ms Pause im Test vor dem Vorstellen auf 1 s vor der Frist | 20 / 20 | „mitFrist ließ den Wartenden vor der Frist frei“ (Meldung der CI) |
| Warten auf 2 Einträge an derselben Stelle (Lage „vorab eingetragen“) | 20 / 20 | dieselbe |
| 200 ms Pause in `mitFrist` vor `WarteBis` (Lage „verzögert“) | 0 / 0 | grün, ohne Aussage über `mitFrist` |

Vor dem Aufruf von `mitFrist` steht 1 Eintrag, bei der Prüfung ohne Zwang ebenfalls 1 (ausgegeben mit `t.Logf`). Die gelesene Ursache trifft zu. Mit der Behebung: die Pause im Test 0 / 0 rot, das Warten auf 2 Einträge 0 / 0 rot (je 20 und 20).

**Zusage · Mutation · Befund** (alt `f3c3a949` gegen neu; je 20 Prozesse ohne und 20 det, wenn nicht anders genannt; Zahlen „rot ohne / det“; Mutationen in `uhr.go`, außer wo „Uhr des Tests“ steht):

| Zeile | Mutation und Lage | alt | neu (Meldung) |
|---|---|---|---|
| FU1 | Behebung entfernt (alt), Lage „vorab eingetragen“, Programm unverändert | 20 / 20 | 0 / 0 |
| FU2 | `d` um 1 s verkürzt; ohne Zwang, verzögert, vorab eingetragen | je 0 / 0 | je 20 / 20 („mitFrist ließ den Wartenden vor der Frist frei“) |
| FU2 | `d` um 59 s verkürzt; dieselben drei Lagen | je 0 / 0 | je 20 / 20 (dieselbe) |
| FU2 | `d` um 30 s verkürzt (nur ohne, 20 zugleich) | 0 | 20 (dieselbe) |
| FU2 | Frist 0 (`0 * d`; nur ohne, 20 zugleich) | 0 | 20 („mitFrist trug keinen Wartenden ein“) |
| FU2 | `d` um 1 ns verkürzt (nur ohne, 20 zugleich; Stand vor der Fix-Runde: 0) | 0 | seit der Fix-Runde gefangen, Tabelle *Fix-Runde* (K6) |
| FU3 | `mitFrist` beendet nie | 20 / 20 | 20 / 20 („nach 5s kein Wert“) |
| FU3 | Ursache `context.Canceled` statt `errFrist` | 20 / 20 | 20 / 20 („Ursache context canceled, erwartet errFrist“) |
| FU3 | `d` um 1 ns verlängert | 20 / 20 | 20 / 20 („nach 5s kein Wert“) |
| FU3 | Uhr des Tests weckt bei Gleichheit nicht (jeder Wartende; 4 Prozesse ohne) | 4 von 4 | 4 von 4 (`panic` der Wache im ersten Abschnitt, den der Slice nicht ändert) |
| FU3 | Uhr des Tests weckt bei Gleichheit allein den Wartenden von `mitFrist` nicht | 0 / 2 (beide mit der Meldung der CI, nicht wegen der Gleichheit) | 20 / 20 („nach 5s kein Wert“) |
| FU4 | die zurückgegebene Funktion beendet mit `errFrist` | 20 / 20 | 20 / 20 („die Funktion zum Beenden gibt errFrist als Ursache an“) |
| FU4 | `mitFrist` beendet sofort mit `errFrist` und trägt trotzdem ein (nur ohne) | 20 | 20 (dieselbe, aus dem Abschnitt `ctx2`, nicht aus der Prüfung vor der Frist) |
| FU5 | `mitFrist` startet seine Goroutine nicht | 20 / 20 („nach 5s kein Wert“) | 20 / 20 („mitFrist trug keinen Wartenden ein“; kein `panic`) |
| FU7 | `time.Sleep` in `auswertung_test.go`; ebenso in `uhr_test.go` (je 1 Lauf von `TestPaketOhneZeit`; unverändert grün) | — | rot, „außerhalb der Uhr: … time.Sleep“ |

FU6: der Diff ändert keine Zeile der übrigen Abschnitte und keine Anweisung von `fakeUhr` (nur den Kommentar an `wartende()`), eine Mutation alt gegen neu entfällt. FU7: `git diff --stat f3c3a949 -- src tests tools` nennt allein `tests/lasttest/uhr_test.go`; das ganze Paket ohne Detektor war einmal grün, mit Detektor fährt es `make gates`.

**Unverändertes Programm:** 4 Prozesse zugleich: alt 0 von 2000 ohne und 0 von 1000 det, neu 0 von 2000 ohne und 0 von 1000 det. 20 Prozesse zugleich (det): **alt 14 von 2000 rot** mit der Meldung der CI (natürliche Rate, Größenordnung, lastabhängig), **neu 0 von 2000**.

**Fix-Runde nach dem Review** (Implementer, 2026-11-29; Befund F-1): dieselben Messbedingungen, Image mit dem Stand von `odata-recorder:race` zur Zeit der Fix-Runde (Go 1.27.1), 4 zugleich. *Vor* ist der Stand `ec7fdf1e`. Menge (`AGENTS.md` §3.17): „Zeitpunkt, an dem die Frist festgelegt wird“ mit zwei Achsen, *wo* er entsteht (Goroutine, Stelle) und *welcher Wert* wartet (*Beginn + Frist*, gerundet, um 1 ns daneben). Der Beginn steht in der Zeile FU3, nicht in einer eigenen: eine Zeile mehr änderte die Marke, die der Planner vor dem Code setzt (§6). „Rot ohne / det“ je 20 Prozesse; Meldung neu, wo nichts anderes steht: „mitFrist wartet bis …, erwartet …: die Frist beginnt mit dem Aufruf“.

| Zeile | Mutation in `mitFrist` | alt | vor | neu |
|---|---|---|---|---|
| FU3 | K1: `bis` erst in der Goroutine (F-1) | 20 / 20 („nach 5s kein Wert“) | 0 / 0 | 20 / 20 |
| FU3 | K2: wie K1, davor 200 ms Pause | nicht gefahren | nicht gefahren | 20 / 20 |
| FU3 | K3: `bis` beim Aufruf, in der Goroutine neu berechnet | 20 / 20 | 0 / 0 | 20 / 20 |
| FU3 | K4: `uhr.Jetzt().Add(d)` als Argument von `WarteBis` in der Goroutine | 20 / 20 | 0 / 0 | 20 / 20 |
| FU3 | K5: Zeit beim Aufruf gelesen, die Frist als Rest ab dem Lauf der Goroutine | 20 / 20 | 0 / 0 | 20 / 20 |
| FU2 | K6: `d` um 1 ns verkürzt | 0 / 0 | 0 / 0 | 20 / 20 |
| FU3 | K7: `d` um 1 ns verlängert | nicht gefahren | nicht gefahren | 20 / 20 („nach 5s kein Wert“) |
| FU3 | K8: Beginn auf die Mikrosekunde gerundet | 0 / 0 | 0 / 0 | 20 / 20 |
| FU3 | K9: Frist auf die Mikrosekunde gerundet | 0 / 0 | 0 / 0 | 20 / 20 |
| Negativ (1) | M2: Goroutine beendet mit `errFrist` vor `WarteBis`; M3: Ticker über die halbe Frist beendet mit `errFrist` | nicht gefahren | je 0 / 0 | je 0 / 0 |
| Wächter des Tests | `goroutine()` liefert für jede Goroutine dasselbe | — | — | 20 / 20 („goroutine unterscheidet zwei Goroutinen nicht“) |

K1 bis K6, K8 und K9 hängen an keiner Reihenfolge der Goroutinen: der Zeitpunkt, den `WarteBis` bekommt, folgt daraus, auf welcher Goroutine `Jetzt` gelesen wird, und aus der Rechnung. K1 zusätzlich: je 500 von 500 Prozessen rot, ohne und det, 20 zugleich, mit und ohne `-test.cpu=1`.

Am selben Stand nachgemessen, je 20 ohne und det, jede 20 / 20 mit der Meldung der Tabelle oben: `d` um 1 s, 59 s und 30 s verkürzt, Frist 0, `mitFrist` beendet nie, Ursache `context.Canceled`, die zurückgegebene Funktion beendet mit `errFrist`, `mitFrist` beendet sofort mit `errFrist` und trägt ein, keine Goroutine. Die erzwungenen Lagen (verzögert, vorab eingetragen) und die Uhr des Tests ohne Wecken bei Gleichheit sind nicht erneut gefahren; die Abschnitte, die sie treffen, ändert die Fix-Runde nicht.

**Unverändertes Programm** am Stand der Fix-Runde (je ohne und det, jeweils 0 rot): 2000 Prozesse, 4 zugleich; 2000 Prozesse, 20 zugleich; 500 Prozesse mit `-test.cpu=1`, 20 zugleich. 1-Minuten-Last des Hosts (geteilt, 20 Kerne) vor und nach den Läufen der Fix-Runde 1,9 bis 7,1; Messender: Implementer.

**Akzeptierte Negative:**

1. Endet der Kontext vor der Frist auf einem zweiten Weg, während der Wartende von `mitFrist` auf den richtigen Zeitpunkt wartet, bleibt `TestFakeUhr` grün (Befund F-2 des Reviews; 2 von 2 gemessenen Formen ungefangen: die Goroutine beendet mit `errFrist` vor ihrem `WarteBis`; ein Ticker über die halbe Frist beendet mit `errFrist`). Grund: die Prüfungen lesen den Eintrag in der Uhr und den Zeitpunkt, auf den gewartet wird, nicht den Kontext vor der Frist. Folge: für diese Klasse trägt allein der Rest des Pakets (Review: beide Formen rot, je ein Lauf ohne Detektor); alt wie neu, zuständig für eine Prüfung am Kontext ist der Planner.
2. Der Satz „Grenze: … bleibt sein Eintrag und zählt mit“ im Kommentar an `wartende()` hat keinen Test: mit Entfernen des Eintrags beim Ende des Kontexts bleibt das Paket grün (ein Lauf ohne Detektor), ebenso, wenn die Uhr bei schon beendetem Kontext nichts einträgt (Review, F-3). Grund: ein Test darauf legte die Zählweise fest, die §1 ausschließt. Folge: ändert jemand die Zählung, wird nichts rot, und der Kommentar an `wartende()` sowie der an `vorher` sind von Hand nachzuziehen.
3. Der Abschnitt mit `aufrufUhr` unterscheidet nach Goroutine, nicht nach Zeitpunkt: liest `mitFrist` die Zeit auf einer anderen Goroutine, auf die sie vor ihrer Rückkehr wartet, ist er rot, obwohl die Frist mit dem Aufruf begänne; ein Lesen auf der Goroutine des Aufrufs gilt als Zeit des Aufrufs, an welcher Stelle vor der Rückkehr es auch steht. Grund: die Schnittstelle `Uhr` hat keinen anderen Haltepunkt an `Jetzt`. Folge: ein Umbau der ersten Form zieht den Test nach.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): kein Vorgänger; kein anderer Slice in `in-progress/` ändert `tests/lasttest/`.

**Größenmarke** (`SPEC-128` Nr. 1, `AGENTS.md` §3.14; Planner, vor dem ersten Code-Commit): sieben Zeilen (FU1 bis FU7), *a* = 5, *b* = 2, *f* = 0, *p* = 0: *S* = 585, Marke **800**, keine Schnittfrage. Den Teil des Blocks, den sonst der Architect setzt, hat der Planner gesetzt. `basis` ist `f3c3a949`; der Pfad ist eine Datei, die kein anderer Slice in Arbeit ändert. Metrik: Summe aus Einfügungen und Löschungen von `git diff --numstat <Basis>..<letzter Commit des Slice>` über den Pfad des Blocks. Für einen Schnitt beim Handoff ist kein Teil vorab benannt.

**Rückführungen — vorab benannt:**

- `in-progress` → `next` (zu groß): über 800 Zeilen (Metrik wie oben). Eine Überschreitung schneidet nicht (`SPEC-128` Nr. 10 c); sie bekommt einen Eintrag `ueberschreitung` mit Grund im Block.
- `in-progress` → `open` (blockiert): die Nachstellung widerlegt die gelesene Ursache und die belegte liegt in `uhr.go` oder in anderem Code, oder die Behebung ist ohne Änderung der Zählung in `fakeUhr` nicht zu haben; Rückgabe an den Planner.

## 5. Closure-Trigger

DoD vollständig, Review und Verifikation je einmal bestanden, `make gates` grün im Hauptbaum nach dem Merge, Closure-Notiz in §7 mit Lerneintrag. Nach dem nächsten Push auf Anweisung des Users liest der Integrationsschritt den Lauf der CI (Nr. 5 der [Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln)); wird vor der Closure nicht gepusht, steht das als benanntes Negativ mit Adresse in §6.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst.

Kein neuer Vertrag; ein Raster der Randformen entfällt (`AGENTS.md` §3.12 gilt für Slices mit neuem Vertrag).

- Die Ursache ist nur gelesen. Bestätigt die Nachstellung sie nicht, sind §1, die Tabelle und die Marke vor dem Code nachzuziehen (`AGENTS.md` §3.9) oder der Slice geht zurück (§4). Stand Implementer: nachgestellt und bestätigt (§3 *Nachstellung*), keine Rückführung — **Ausgang:** offen; Adresse Planner (Closure).
- Dieselbe Form kann in weiteren Tests stehen: `wartende()` zählt abgebrochene Einträge mit, und `auswertung_test.go`, `prozess_test.go` und `takt_test.go` warten auf diese Zahl oder lesen `warter`. Der Planner hat die Stellen gesucht, ihr Urteil nicht geprüft. Der Implementer nennt hier je Stelle, ob ein abgebrochener Eintrag die Bedingung erfüllen kann (Menge: jeder Leser von `wartende()` und `warter`) — **Ausgang:** offen; Adresse Planner (Closure: Register `BEO-REPO/form-eines-behobenen-flackerns-steht-in-weiteren-tests`).
  Urteil des Implementers (gelesen am Quelltext, 2026-11-29, nicht gemessen). Ein abgebrochener Eintrag entsteht nur, wenn vor dem Warten auf derselben Uhr ein `WarteBis` über seinen Kontext zurückkehrte. Je Stelle:
  (a) `uhr_test.go`, erste Schleife `wartende() < 1`: neue Uhr, nichts davor — nein.
  (b) `uhr_test.go`, Abschnitt `mitFrist`: ja; in diesem Slice behoben.
  (c) `auswertung_test.go`, `wartender` (`wartende() == 1`, danach `fristen`): jeder Aufruf bekommt eine neue Uhr, nichts davor — nein.
  (d) `auswertung_test.go`, `nachlaufRaender` (`fristen` nach dem Vorstellen): dieselbe Uhr wie (c), der eine Wartende läuft noch — nein.
  (e) `prozess_test.go`, `TestBereitschaft` (`wartende() >= 2`): neue Uhr je `bereitschaftsFall`; `warteBereit` beendet ein `WarteBis` über den Kontext nur beim Ende des Aufrufs, danach wartet der Test nicht mehr auf diese Uhr — nein.
  (f) `prozess_test.go`, `TestBeendeBinaer` (`wartende() >= 1`): neue Uhr je Schleifendurchlauf — nein.
  (g) `takt_test.go`, `TestVerspaetung` (`wartende() >= 1` und Zahl der Rückkehren): neue Uhr, `context.Background` — nein.
  Dieselbe Form steht damit an keiner weiteren dieser Stellen.
- Review F-2 (INFO, „zuständig: Planner“): `TestFakeUhr` prüft den Kontext vor der Frist nicht, ein zweiter Weg, der ihn beendet, bleibt dort grün (§3 *Akzeptierte Negative* 1) — **Ausgang:** offen; Adresse Planner (Closure).
- Fix-Runde: die Zeile FU3 trägt zwei Zusagen (Beginn und Ablauf der Frist). Ob der Beginn eine eigene Zeile samt neuer Marke bekommt, ist nicht Sache des Implementers (`AGENTS.md` §3.14) — **Ausgang:** offen; Adresse Planner (Closure).
- Bis zum Merge kann jeder Lauf von `make test`, `make test-race`, `make gates` und der CI an diesem Test rot werden, auch die des parallelen [slice-race-laufzeit](../in-progress/slice-race-laufzeit.md) — **Ausgang:** offen; Adresse Planner (Integrationsschritt: diesen Slice zuerst mergen, sobald Review und Verifikation vorliegen).

## 7. Closure-Notiz

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Das Beobachtungs-Register · `grundlagen-traceability.md` §Herkunfts-Anker für Steering-Loop-Regeln.

*(bei der Closure)*

## 8. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung.

**Vorgelagert — Sub-Area-Wahl prüfen:** eine Sub-Area, `*` (Kürzel `REPO`); alle berührten Sub-Areas GF.

**Vorgelagert — offene Beobachtungen sichten** (Planner, 2026-11-29; Zähler gleich der Zahl der Dateien unter `evidence/`, alle im Kürzel `BEO-REPO`):

- **Einschlägig:** `test-fremden-pakets-flackert-unter-last` (5× mit dem Beleg dieses Slice; Ausgang neu: dieser Slice), `form-eines-behobenen-flackerns-steht-in-weiteren-tests` (1×, offen; Risiko in §6).
- **Zu beachten:** `anpassung-eines-bestehenden-tests-lockert-seinen-faenger` (3×; Mutationen alt gegen neu), `fix-deckt-die-genannte-mutation-nicht-die-klasse` (84×; FU2 in beiden Lagen, nicht nur in der der CI), `fixture-gleicht-dem-wert-der-mutation` (17×), `rate-ohne-detektor-schwankt-mit-der-last` (15×), `teil-zusage-ohne-isolierende-mutation` (3×), `kommentar-nennt-mehr-elemente-als-der-test-prueft` (23×), `betriebsregel-fuer-repo-dateien-verletzt` (25×; Übergangsregeln Nr. 8).
- **Planung:** `schaetzformel-ueberschaetzt-den-slice` (35×; bei einem kleinen Test-Slice liegt das Ende eher weit unter der Marke).

Kein Eintrag verlangt vor diesem Slice einen weiteren Slice.
