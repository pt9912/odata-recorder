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

**Ziel:** `TestFakeUhr` (`tests/lasttest/uhr_test.go`) wird nicht mehr aus einem Grund rot, den das Programm nicht hat, und seine Prüfung „vor der Frist nicht frei“ liest den Wartenden von `mitFrist`.

**Anlass** (gelesen am Log, `gh run view 46242015993 --log-failed`): CI-Lauf 46242015993 auf `main` (`f3c3a949`) war im Schritt `make gates`, Stufe `race`, rot: `--- FAIL: TestFakeUhr`, `uhr_test.go:208: mitFrist ließ den Wartenden vor der Frist frei`, Paket `tests/lasttest` 60,376 s. `git diff d5b7dae7..f3c3a949` ist unter `src/`, `tests/` und `tools/` leer; der Lauf auf `d5b7dae7` und die vier davor waren grün.

**Gelesene Ursache** (Planner, 2026-11-29, `f3c3a949`; aus dem Quelltext gelesen, **nicht nachgestellt**, nicht gemessen):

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
| `tests/lasttest/uhr_test.go` | update | `TestFakeUhr`: der Abschnitt `mitFrist` wartet auf den Wartenden von `mitFrist` und prüft ihn; Kommentar an `wartende()`, soweit er mehr sagt als der Code (DoD 1 und 2) |

**Tabelle *Zusage · Fänger*** (`AGENTS.md` §3.15; Planner beim Start; kein Architect-Lauf, weil der Slice keinen neuen Vertrag liefert und keine Entscheidung offen ist: er ändert einen Test, dessen Zusagen in `SPEC-216` Nr. 4 c und 14 a und in seinem Kopfkommentar stehen). Spalten nach `SPEC-128` Nr. 3 a. Nachstellung und Mutation laufen nur in einer Wegwerfkopie im Container, nie als Änderung im Zweig. *Alt* ist der Stand `f3c3a949`, *neu* der Stand des Slice. „Verzögert“ heißt: die Goroutine von `mitFrist` erreicht ihr `WarteBis` erst nach der Prüfung bzw. so spät wie möglich; „vorab eingetragen“: sie steht vor der Prüfung in der Uhr. Beide Lagen werden erzwungen, nicht dem Zufall überlassen.

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| FU1 | Ist der Wartende von `mitFrist` vor der Prüfung eingetragen, ist `TestFakeUhr` mit unverändertem Programm grün (Nachstellung: alt rot mit der Meldung der CI, neu grün) | `TestFakeUhr` mit erzwungener Lage „vorab eingetragen“ | die Behebung entfernt, die erzwungene Lage bleibt | nebenläufig |
| FU2 | Die Prüfung vor der Frist fängt eine zu kurze Frist: 1 s und 59 s zu kurz sind in jedem Prozess rot, in beiden Lagen | `TestFakeUhr` | `bis` in `mitFrist` um 1 s bzw. 59 s verkürzt; je ohne Zwang, verzögert und vorab eingetragen; alt gegen neu | nebenläufig |
| FU3 | Die Frist läuft bei Erreichen ab (Gleichheit eingeschlossen), Ursache `errFrist` (`SPEC-216` Nr. 4 c) | `TestFakeUhr` | `mitFrist` beendet nie; Ursache `context.Canceled`; die Uhr des Tests weckt bei Gleichheit nicht; alt gegen neu | nebenläufig |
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

- Die Ursache ist nur gelesen. Bestätigt die Nachstellung sie nicht, sind §1, die Tabelle und die Marke vor dem Code nachzuziehen (`AGENTS.md` §3.9) oder der Slice geht zurück (§4) — **Ausgang:** offen.
- Dieselbe Form kann in weiteren Tests stehen: `wartende()` zählt abgebrochene Einträge mit, und `auswertung_test.go`, `prozess_test.go` und `takt_test.go` warten auf diese Zahl oder lesen `warter`. Der Planner hat die Stellen gesucht, ihr Urteil nicht geprüft. Der Implementer nennt hier je Stelle, ob ein abgebrochener Eintrag die Bedingung erfüllen kann (Menge: jeder Leser von `wartende()` und `warter`) — **Ausgang:** offen; Adresse Planner (Closure: Register `BEO-REPO/form-eines-behobenen-flackerns-steht-in-weiteren-tests`).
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
