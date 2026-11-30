# Slice slice-test-aufnahme-zaehlung: Die Gegenprobe von `TestGoroutineEndetImmer` zählt die Goroutine ihrer eigenen Aufnahme und flackert nicht mehr

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** ohne Welle — keine Closure-Bedingung, die von der DoD verschieden wäre. Kein Kettenslice (Nr. 7 der [Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln)): er ändert allein eine Testdatei unter `src/`. `src` ist Eingabe des Stempels der Gegenproben (Nr. 2 dort); den Stempel führt der Integrationsschritt.

**Bezug:** `LH-QA-06` (Reproduzierbarkeit der Prüfläufe), [ADR-0007](../../adr/0007-race-detektor-im-gate.md) (das Rot kam aus der Stufe `race`), Register `BEO-REPO/test-fremden-pakets-flackert-unter-last`.

**Berührte Spec-Stellen:** `SPEC-119` Nr. 14 (die Goroutine jeder Aufnahme endet). Der Slice ändert keine Stelle.
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie.

**Verantwortlich:** pt9912 (Zweig `slice-test-aufnahme-zaehlung`, Worktree `/Development/odata-recorder-wt-zaehl`; der Zweig entsteht von `main` nach den Start-Commits, der Start liegt auf `main`)

**Autor:** pt9912 (Planner, nach dem roten CI-Lauf auf `main`). **Datum:** 2026-11-30.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar.

**Ziel:** Die Gegenprobe „die Zählung sieht eine laufende Aufnahme“ in `TestGoroutineEndetImmer` (`src/hexagon/services/record/capture/ursachen_test.go`) wird nicht mehr aus einem Grund rot, den das Programm nicht hat: sie prüft das Starten und das Ende der Goroutine ihrer eigenen Aufnahme, gleich ob Goroutinen früherer Aufnahmen daneben enden oder weiterlaufen.

**Anlass** (gelesen am Log, `gh run view 46360252976 --log-failed`): CI-Lauf 46360252976 auf `main` (`e60987ef`, eine reine Doku-Änderung) war im Schritt `make gates`, Stufe `race`, rot: `--- FAIL: TestGoroutineEndetImmer/Gegenprobe: die Zählung sieht eine laufende Aufnahme`, `ursachen_test.go:423: Goroutinen der Aufnahmen 1 -> 1, erwartet +1`, Paket `capture` 21,525 s. Der Lauf 46357710312 davor war grün.

**Vermutete Ursache** (Planner, 2026-11-30, `e60987ef`; aus dem Quelltext gelesen, **nicht nachgestellt**):

- `aufnahmeGoroutinen` zählt alle Goroutinen des Prozesses mit `created by …(*Pipeline).Tee`, gleich zu welcher Aufnahme und welchem Test sie gehören.
- `arbeite` (`aufnahme.go`) schließt `fertig` als letzte Anweisung; `abwarten` kehrt damit zurück, bevor die Goroutine beendet sein muss. Auch ein früherer Test kann eine Goroutine hinterlassen, die erst mit ihrer Frist endet.
- `vorher` zählt eine solche Goroutine mit (1). Endet sie vor der zweiten Zählung, während `Tee` die neue startet, ist die Zahl wieder 1. Die neue ist durch `AnhaltenAmStart` gehalten und kann bis dahin nicht enden.
- Welche Goroutine es in dem CI-Lauf war, ist nicht bekannt.
- Dieselbe Zählung hat eine zweite, stille Seite: die Warte-Bedingung `<= vorher` ist auch erfüllt, wenn die alte Goroutine endet und die eigene weiterläuft.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Eine Änderung an Code, der keine Testdatei ist, `pipeline.go` und `aufnahme.go` eingeschlossen — nach der gelesenen Ursache liegt der Fehler im Aufbau des Tests, und `pipeline.go` ändert [slice-redaction-orte](../in-progress/slice-redaction-orte.md). Zeigt die Nachstellung etwas anderes, hält der Implementer an (§4).
- Dieselbe Form an anderen Stellen: die Schleife über `captureFaelle` in `TestGoroutineEndetImmer` und `TestSrcNieGeschlossen` (`durchreichen_test.go`) warten auf `aufnahmeGoroutinen() <= vorher`; `konfig_test.go` und `text_test.go` desselben Pakets vergleichen `runtime.NumGoroutine`. Keine dieser Stellen ist als rot festgehalten; der Slice nennt sie in §6 und ändert ihre Prüfungen nicht. Er darf die Hilfe `aufnahmeGoroutinen` umbauen, wenn ihr Ergebnis an diesen Stellen gleich bleibt (Tabelle, AZ5).
- Eine höhere Zeitgrenze, eine feste Pause, eine Wiederholung, ein `t.Skip` oder eine abgeschwächte Aussage (etwa „mindestens eine Goroutine“ statt der eigenen) als Behebung — sie verschiebt den Bruch oder nimmt dem Test die Aussage ([Implementer](../../../../.claude/agents/implementer.md): eine Testanpassung schwächt keinen Fänger).
- Eine Prüfung, dass vor dem Test keine Goroutine einer Aufnahme läuft — das Aufräumen früherer Tests ist ein anderer Vorgang.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**.

- [x] Die Ursache ist **vor** der Änderung nachgestellt: eine erzwungene Form macht den unveränderten Test mit der Meldung der CI rot (Wegwerfkopie im Container); mit der Behebung ist dieselbe Form grün. Daneben steht der Versuch, das Rot natürlich zu sehen (viele Prozesse mit Detektor, Zahl, Last, Messender), auch wenn er 0 ergibt. Welche Goroutine beim ersten Zählen steht, ist erschlossen, nicht beobachtet (berichtigt bei der Closure nach V-1; Grund in §7). Trifft die vermutete Ursache nicht zu, steht die belegte hier, bevor Code entsteht.
- [x] Die Gegenprobe ist unabhängig von fremden Goroutinen, und kein Fänger wird schwächer: je Zeile der Tabelle dieselbe Mutation **alt gegen neu** (Zahl der Prozesse, Last, Messender), je Mutation rot aus dem benannten Grund; keine Zeitgrenze erhöht (`LH-QA-06`).
- [x] `make gates` grün (auf `44970a28`; der Lauf nach dem Merge steht aus, §6).
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register (`../observations/`) fortgeschrieben — neues Verzeichnis `BEO-<KUERZEL>/<slug>/` oder eine weitere Datei in dessen `evidence/`; **kein Zaehler wird gesetzt**, er folgt aus den Dateien. Keine Beobachtung angefallen ist ebenfalls eine Antwort und wird in §7 notiert.
- [x] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [x] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen.

## 3. Plan (vor Code)

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/hexagon/services/record/capture/ursachen_test.go` | update | Gegenprobe von `TestGoroutineEndetImmer` und, falls nötig, die Hilfe `aufnahmeGoroutinen` samt Kommentar (`AGENTS.md` §3.11); `LH-QA-06` (DoD 1 und 2) |

**Ansatz-Hinweis** (Vorschlag, nicht bindend; die Zusagen stehen in der Tabelle): statt der Zahl die Menge der Goroutinen-Nummern aus `runtime.Stack` (Kopfzeile `goroutine <n> [`, nur Blöcke mit `created by …(*Pipeline).Tee`) vor und nach `Tee` bilden; genau eine Nummer ist neu, und nach `frei()` wartet der Test, bis **diese** Nummer fehlt. `AnhaltenAmStart` ist der Haltepunkt, an dem die neue nicht enden kann. Gegenprobe und `aufnahmeGoroutinen` lesen dieselbe Suche, sonst belegt die Gegenprobe die Zählung der übrigen Stellen nicht mehr.

**Tabelle *Zusage · Fänger*** (`AGENTS.md` §3.15; Planner beim Start; kein Architect-Lauf, weil der Slice keinen neuen Vertrag liefert und keine Entscheidung offen ist: er ändert einen Test, dessen Zusage in `SPEC-119` Nr. 14 und in seinem Kommentar steht). Spalten nach `SPEC-128` Nr. 3 a. Nachstellung und Mutation laufen nur in einer Wegwerfkopie im Container, nie als Änderung im Zweig; Mutationen dürfen dort auch `pipeline.go` und `aufnahme.go` treffen. *Alt* ist der Stand `e60987ef`, *neu* der Stand des Slice. „Fremde“ heißt die Goroutine einer früheren Aufnahme, die beim ersten Zählen läuft: „früh endend“ ist sie vor dem zweiten Zählen beendet, „spät endend“ nach dem zweiten Zählen und vor dem Ende der Wartezeit, „bleibend“ läuft sie über den Test hinaus. Jede Lage wird erzwungen, nicht dem Zufall überlassen.

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| AZ1 | Mit früh endender fremder ist die Gegenprobe bei unverändertem Programm grün (Nachstellung: alt rot mit „1 -> 1, erwartet +1“, neu grün) | Gegenprobe mit erzwungener Lage | die Behebung entfernt, die erzwungene Lage bleibt | nebenläufig |
| AZ2 | Die Gegenprobe sieht die laufende Aufnahme dieses Aufrufs: genau eine neue Goroutine von `Tee`, ohne fremde und in jeder der drei Lagen | Gegenprobe | die Suche findet nichts (anderer Text); `Tee` startet eine zweite Goroutine; die Aufnahme läuft in einer Goroutine, die nicht `Tee` startet; alt gegen neu | nebenläufig |
| AZ3 | Die Gegenprobe sieht das Ende genau dieser Goroutine; das Ende einer fremden zählt nicht | Gegenprobe | die eigene Goroutine endet nach dem Ergebnis nicht: ohne fremde (alt rot, neu rot) und mit spät endender fremder (alt erwartet grün, neu rot) | nebenläufig |
| AZ4 | Eine bleibende fremde macht die Gegenprobe nicht rot | Gegenprobe mit erzwungener Lage | der Test wartet darauf, dass keine Goroutine von `Tee` mehr läuft, statt auf das Ende der eigenen | nebenläufig |
| AZ5 | Die Zählung, mit der die Schleife über `captureFaelle` und `TestSrcNieGeschlossen` warten, bleibt gleich in der Wirkung und bleibt durch die Gegenprobe belegt | Gegenprobe; beide Schleifen | die gemeinsame Suche findet nichts: Gegenprobe rot; die Goroutine endet nicht: beide Schleifen rot; alt gegen neu | nebenläufig |
| AZ6 | Außer `ursachen_test.go` ändert sich kein Code; keine Zeitgrenze steigt, keine Prüfung entfällt, die übrigen Tests bleiben grün | `git diff --stat` und Diff der Datei; `make test`, `make test-race` | entfällt (Prüfung am Diff; eine erhöhte Grenze fällt allein dem Review auf) | andere |

Der Bericht nennt je Zeile Mutation, alten und neuen Befund (Meldung) und die Rate mit Zahl der Prozesse, Last und Messendem (`AGENTS.md` §3.10); der Implementer trägt dieselbe Tabelle hier ein. Dazu die Läufe des unveränderten Programms mit dem neuen Test: viele Prozesse mit Detektor und ohne. Zeigt sich das alte Rot natürlich nicht, ruht die Aussage auf der erzwungenen Form, und das steht so da.

**Umsetzung** (Implementer, 2026-11-30; `AGENTS.md` §3.9). In `ursachen_test.go` liefert `aufnahmeNummern` die Menge der Nummern aus den Kopfzeilen `goroutine <n> [` der Blöcke mit `created by …(*Pipeline).Tee`; `aufnahmeGoroutinen` ist die Größe dieser Menge, ihre übrigen Aufrufstellen bleiben unverändert. Die Gegenprobe verlangt genau eine neue Nummer, wartet nach `frei()` auf deren Fehlen und prüft `aufnahmeGoroutinen` zweimal (während die eigene läuft und nach ihrem Ende) gegen die Größen der Menge davor und danach.

**Messbedingungen** (`AGENTS.md` §3.10): Wegwerfkopien im Container (Image der Stufe `race`, `--network none`, 4 GiB, 4 CPUs, unter der Sperre), Messender der Implementer, Host mit 20 Kernen; Load Average je Reihe genannt. In den erzwungenen Lagen startet eine zusätzliche Datei des Pakets vor dem Test eine fremde Aufnahme über `Tee` und hält sie am Start; ein Haken am Ende von `Tee` (früh endend) oder am Anfang von `Abbrechen` (spät endend) lässt sie los und wartet, bis ihre Nummer fehlt; bleibend wird sie nie losgelassen. Alt und neu bekommen denselben Haken.

**Nachstellung** (DoD 1):

- Erzwungen: unveränderter Test, Lage früh: rot in 10 von 10 Prozessen mit `ursachen_test.go:423: Goroutinen der Aufnahmen 1 -> 1, erwartet +1` (die Meldung der CI); neuer Test in derselben Lage grün in 10 von 10, die fremde in jedem Prozess beendet. Eine Goroutine, die beim ersten Zählen läuft und vor dem zweiten endet, erzeugt dieses Rot; Code außerhalb der Testdateien ist daran nicht zu ändern.
- Natürlich, unveränderter Stand, ganzes Paket je Prozess mit Detektor: gesehen in 1 von 124 Prozessen (4 Prozesse zu 4 parallel, 120 zu 8; Load Average 15 bis 19) mit derselben Meldung. Eine zweite Reihe mit einem Test, der beim ersten Zählen nur zusätzlich protokolliert: nicht gesehen in 320 Prozessen (8 parallel, Load Average 8 bis 16).
- Welche Goroutine beim ersten Zählen steht: **nicht beobachtet.** In allen instrumentierten Reihen war die Zahl beim ersten Zählen 0 (320 Prozesse wie oben; dazu 508 Prozesse und 800 Wiederholungen mit Reihen, deren Instrumentierung auch `Tee` oder die Puffergröße änderte). Gesehen ist die Art, die dafür in Frage kommt: in 40 Prozessen stand 10-mal am Ende eines Tests, dessen Aufnahme ihr Ergebnis schon geliefert hatte, noch deren Goroutine im Rahmen `runtime.goexit1` mit `created by …(*Pipeline).Tee`; `TestReadLaengeNull` lässt zudem eine laufende Aufnahme zurück (liest ihr Ergebnis nicht). Dass im CI-Lauf eine Goroutine dieser Art stand, ist daraus geschlossen, nicht beobachtet.

**Mutationen alt gegen neu** (alt: `e60987ef`; 10 Prozesse je Zelle mit Detektor, 5 parallel, Load Average 8 bis 18). Die vier Werte je Zelle sind die Lagen *ohne fremde / früh / spät / bleibend*; `R` heißt rot in 10 von 10, `g` grün in 10 von 10. Zeilennummern des neuen Tests: `:457` genau eine neue, `:459` und `:467` Zählung, `:463` Warten.

| Nr. | Mutation | alt | neu |
|---|---|---|---|
| AZ1 | keine (alt ist die entfernte Behebung) | g R g g; früh: `1 -> 1, erwartet +1` | g g g g |
| AZ2 | die Suche findet nichts (anderer Text) | R R R R | R R R R: `neue Goroutinen der Aufnahmen: [], erwartet genau eine` (`:457`) |
| AZ2 | `Tee` startet eine zweite Goroutine, die mit dem Ergebnis endet | R **g** R R | R R R R (`:457`, zwei Nummern) |
| AZ2 | die Aufnahme läuft in einer Goroutine, die eine Methode statt `Tee` startet | R R R R | R R R R (`:457`, `[]`) |
| AZ3 | die eigene Goroutine endet nach dem Ergebnis nicht (die fremde ausgenommen) | R R **g** R (früh nur wegen `1 -> 1`) | R R R R: `Zeitgrenze beim Warten auf die Goroutine der Aufnahme endet` (`:463`) |
| AZ4 | das Warten verlangt, dass keine Goroutine von `Tee` mehr läuft | g R g R (früh wegen `1 -> 1`) | g g g R (`:463`) |
| AZ5 | `aufnahmeGoroutinen` liefert 0 | R R R R | R R R R (`:459`) |
| AZ5 | liefert 5 | R R R R | R R R R (`:459`, `:467`) |
| AZ5 | Zahl plus 1 | g R g g | R R R R (`:459`, `:467`) |
| AZ5 | Zahl minus 1 | g R g g | R R R R (`:459`, `:467`) |
| AZ5 | Zahl nie kleiner als 1 | R R g g | R R R g (`:467`) |

Beide Schleifen (je 3 Prozesse, ohne Lage; `TestGoroutineEndetImmer` ohne die Gegenprobe und `TestSrcNieGeschlossen`), alt wie neu gleich: *die Goroutine endet nicht* rot in 3 von 3 an beiden (Zeitgrenze beim Warten); *die Suche findet nichts* und jede der fünf Mutationen der Zahl grün in 3 von 3. Was die Schleifen von der Zählung voraussetzen, belegt allein die Gegenprobe (Zeilen AZ2 und AZ5). In keiner Zelle ist alt aus dem Grund der Mutation rot und neu grün. AZ6: `git diff --stat` nennt als Code allein `ursachen_test.go`, keine Zeitgrenze geändert; `make gates` fährt `make test` und `make test-race`.

**Unverändertes Programm, neuer Test** (rot in 0, Load Average 2 bis 19, 8 parallel): ganzes Paket je Prozess 120 Prozesse mit Detektor und 200 ohne; `TestGoroutineEndetImmer` 16 Prozesse zu je 10 Wiederholungen mit und zu je 20 ohne; die Gegenprobe 16 Prozesse zu je 500 mit Detektor (8000) und zu je 2000 ohne (32000). Bei einem natürlichen Rot in 1 von 124 sagen diese Läufe allein wenig; die Aussage ruht auf der erzwungenen Form.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): kein Vorgänger; kein anderer Slice in `in-progress/` ändert `ursachen_test.go`. [slice-redaction-orte](../in-progress/slice-redaction-orte.md) ändert in `capture/` allein `pipeline.go` und keine Testdatei (`git diff --stat main...slice-redaction-orte`, Planner, 2026-11-30).

**Größenmarke** (`SPEC-128` Nr. 1, `AGENTS.md` §3.14; Planner, vor dem ersten Code-Commit): sechs Zeilen (AZ1 bis AZ6), *a* = 5, *b* = 1, *f* = 0, *p* = 0: *S* = 505, Marke **700**, keine Schnittfrage. Den Teil des Blocks, den sonst der Architect setzt, hat der Planner gesetzt. `basis` ist `e60987ef`; der Pfad ist eine Datei. Metrik: Summe aus Einfügungen und Löschungen von `git diff --numstat <Basis>..<letzter Commit des Slice>` über den Pfad des Blocks. Für einen Schnitt beim Handoff ist kein Teil vorab benannt.

```groessenmarke
pfad: src/hexagon/services/record/capture/ursachen_test.go
produktcode: 0
fakes: 0
basis: e60987ef
schaetzung: 505
marke: 700
```

**Verzeichnis eines anderen Blocks** (`SPEC-128` Nr. 10 g): der Block von [slice-redaction-orte](../in-progress/slice-redaction-orte.md) nennt das Verzeichnis `src/hexagon/services/record`, unter dem die Datei dieses Slice liegt. Wird dieser Slice vor dessen Ende gemergt und per `git merge main` aufgenommen, zählt dessen Messung die Zeilen dieses Slice mit; der Integrationsschritt nennt sie dort in der Handoff-Notiz oder im Eintrag.

**Messung bei der Closure** (2026-11-30, Planner, `85f130d0` nach `git merge main`): `git diff --numstat e60987ef..HEAD` über den Pfad des Blocks nennt 46 und 7, `make groessenmarke` *ok, Messung 53 von Marke 700*. Derselbe Lauf nennt für [slice-redaction-orte](../in-progress/slice-redaction-orte.md) *Messung 53 von Marke 2100*: das sind die 53 Zeilen dieses Slice in `capture/ursachen_test.go`, keine Zeile von dessen eigener Lieferung (dessen Zweig ist in diesem Stand nicht enthalten). Wer die Messung von [slice-redaction-orte](../in-progress/slice-redaction-orte.md) nach dem Merge dieses Slice liest, zieht sie ab oder nennt sie; Adresse Integrationsschritt.

**Rückführungen — vorab benannt:**

- `in-progress` → `next` (zu groß): über 700 Zeilen (Metrik wie oben). Eine Überschreitung schneidet nicht (`SPEC-128` Nr. 10 c); sie bekommt einen Eintrag `ueberschreitung` mit Grund im Block.
- `in-progress` → `open` (blockiert): die Nachstellung widerlegt die vermutete Ursache und die belegte liegt in Code, der keine Testdatei ist, oder die Behebung ist nur mit einer Änderung an Code außerhalb von Testdateien zu haben (`pipeline.go`, `aufnahme.go`); Rückgabe an den Planner. Braucht die Behebung eine zweite Testdatei, kommt sie in den Block und in §3 (`AGENTS.md` §3.9).

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

DoD vollständig, Review und Verifikation je einmal bestanden, `make gates` grün im Hauptbaum nach dem Merge, Closure-Notiz in §7 mit Lerneintrag. Nach dem nächsten Push auf Anweisung des Users liest der Integrationsschritt den Lauf der CI (Nr. 5 der [Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln)); wird vor der Closure nicht gepusht, steht das als benanntes Negativ mit Adresse in §6.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

Kein neuer Vertrag; ein Raster der Randformen entfällt (`AGENTS.md` §3.12 gilt für Slices mit neuem Vertrag).

- Die Ursache ist nur gelesen. Bestätigt die Nachstellung sie nicht, sind §1, die Tabelle und die Marke vor dem Code nachzuziehen (`AGENTS.md` §3.9) oder der Slice geht zurück (§4) — **Ausgang:** entfallen; die erzwungene Form bringt am unveränderten Test die Meldung der CI (§3, vom Verifier selbst nachgebaut), natürlich gesehen in 1 von 124 Prozessen.
- Dieselbe Form steht in weiteren Tests (gelesen vom Planner per `grep` nach `aufnahmeGoroutinen`, `NumGoroutine` und `runtime.Stack` in den Testdateien, 2026-11-30; nicht gemessen). Keine Stelle ändert dieser Slice (§1). Der Implementer prüft die Liste und die Richtung des Fehlers je Stelle:
  (a) `ursachen_test.go`, Schleife über `captureFaelle` in `TestGoroutineEndetImmer`: wartet auf `<= vorher`; kann nicht falsch rot werden, kann ein Leck übersehen, wenn eine fremde endet.
  (b) `durchreichen_test.go`, `TestSrcNieGeschlossen`: wie (a).
  (c) `konfig_test.go` und `text_test.go` in `capture/`: `runtime.NumGoroutine` mit `nachher > vorher`; kann falsch rot werden, wenn eine unbeteiligte Goroutine entsteht, und falsch grün, wenn eine endet.
  (d) `src/adapters/driving/admin/`: `imports_routen_test.go`, `workspaces_routen_test.go`, `inspektion_test.go`, `sessions_route_test.go` (`nachher > vorher+10`) und `konfig_test.go` (nicht gelesen, nur gefunden).
  Prüfung des Implementers (2026-11-30; gelesen per `grep` über `src`, `tests` und `tools`, nicht gemessen): die Liste ist vollständig; die Treffer von `runtime.Stack` in `record/wahl_test.go` und `tests/lasttest/uhr_test.go` lesen allein den eigenen Stapel und zählen nicht. (a), (b) wie beschrieben, ihre Wirkung ist unverändert (§3). (c) falsch rot, wenn zwischen den Zählungen eine unbeteiligte Goroutine entsteht und bleibt; falsch grün, wenn zugleich eine endet, auch die einer früheren Aufnahme. (d) die vier Routen-Tests mit 100 Aufrufen: falsch rot erst ab 11 zusätzlichen unbeteiligten, ein Leck von einer Goroutine je Aufruf bleibt rot, solange weniger als 90 andere enden; `admin/konfig_test.go` (`TestNewRuftNichts`) vergleicht `stabileGoroutinen` mit `vorher != nachher`: falsch rot, wenn zwischen den beiden Messungen eine unbeteiligte endet oder entsteht, falsch grün, wenn gleich viele enden, wie `New` startet.
  — **Ausgang:** weiter offen; Register `BEO-REPO/form-eines-behobenen-flackerns-steht-in-weiteren-tests`.
- Akzeptiertes Negativ (`AGENTS.md` §3.15): die Gegenprobe prüft `aufnahmeGoroutinen` an zwei Zeitpunkten und nur mit den Goroutinen, die der Prozess dann hat. Gemessen an sieben Mutationen von Zahl und Suche (die fünf aus §3; *Zahl nie größer als 1* und *Suche endet nach dem ersten Treffer* vom Verifier, V-2) bleiben grün: ohne fremde und früh je 2 von 7 (die zwei des Verifiers), spät 0 von 7, bleibend 1 von 7 (*nie kleiner als 1*). Ungefangene Klassen: eine Zählung, die erst ab zwei laufenden Goroutinen von `Tee` falsch ist (ohne und früh), und eine Zählung mit unterer Schranke 1 (bleibend). Grund: ohne fremde und früh läuft beim Prüfen höchstens eine, solange eine fremde läuft, ist die Zahl nie 0. Folge: eine so falsche Zählung ließe die Schleifen ein Leck übersehen, sobald eine fremde läuft; schwächer als vorher ist kein Fänger. Ebenso hält kein Lauf, dass der Schlüssel allein die Nummer ist (Review F-2: mit dem Status im Schlüssel bleibt die Gegenprobe grün, auch zusammen mit einer Goroutine, die nicht endet); Folge: eine solche Änderung an der Hilfe nähme dem Test das Ende der Goroutine, nur das Review sähe sie. Daneben bleibt, was (a) und (b) sagen: die Schleifen übersehen ein Leck, wenn zugleich eine fremde endet — **Ausgang:** weiter offen; Register `BEO-REPO/form-eines-behobenen-flackerns-steht-in-weiteren-tests`.
- DoD 1 fragte, welche Goroutine beim ersten Zählen steht: sie ist nicht beobachtet (§3); die Suche ist nach der Vorgabe des Koordinators beendet, eine Reihe nur über die Tests der Datei wurde ohne Ergebnis abgebrochen — **Ausgang:** entfallen; der Planner hat den Teilsatz von DoD 1 berichtigt, weil das Ergebnis an Code und Aussage nichts ändert (§7; Review F-3, Verifikation V-1).
- Beobachtet, nicht Gegenstand dieses Slice: bei 16 Prozessen zugleich auf 4 CPUs (240 Prozesse, instrumentierter alter Stand) waren 15 rot, die gezeigten Meldungen `Ergebnis() kehrt nicht zurück` in `writer_test.go` und `dekodierung_test.go` (Zeitgrenze 10 s unter selbst erzeugter Überlast); `TestReadLaengeNull` liest das Ergebnis seiner zweiten Aufnahme nicht — **Ausgang:** weiter offen; Register `BEO-REPO/zeitgrenze-eines-tests-reisst-unter-selbst-erzeugter-ueberlast` (die Meldungen) und `BEO-REPO/form-eines-behobenen-flackerns-steht-in-weiteren-tests` (`TestReadLaengeNull`).
- Bis zum Merge kann jeder Lauf von `make test`, `make test-race`, `make gates` und der CI an diesem Test rot werden, auch die von [slice-redaction-orte](../in-progress/slice-redaction-orte.md); ein solches Rot ist dort kein Befund an dessen Änderung — **Ausgang:** weiter offen; Register `BEO-REPO/test-fremden-pakets-flackert-unter-last`, Adresse Integrationsschritt (Merge so früh wie möglich).
- Die Nummer einer Goroutine steht in der Kopfzeile von `runtime.Stack`, deren Format Go nicht zusagt. Eine Suche, die nichts findet, macht die Gegenprobe rot (AZ2); das per Digest gepinnte Image hält das Format — **Ausgang:** entfallen für den gepinnten Stand; ein Formatwechsel, der die Suche leer laufen lässt, fällt laut (AZ2), die stille Form eines falschen Schlüssels steht im akzeptierten Negativ.
- Benanntes Negativ (§5): vor der Closure ist nicht gepusht; `make gates` im Hauptbaum nach dem Merge, der Lauf der CI mit der Behebung und `make gegenproben` samt Stempel (`src` ist Eingabe) stehen aus. Nach `git merge main` (`f65d4bd8`, allein Doku-Dateien) ist `make gates` im Zweig nicht erneut gefahren; gefahren sind `make docs-check`, `make zeichen-check` und `make groessenmarke` — **Ausgang:** weiter offen; Register `BEO-REPO/test-fremden-pakets-flackert-unter-last` (Stand: kein CI-Lauf mit der Behebung), Adresse Integrationsschritt.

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

**Closure** (Planner, 2026-11-30, Zweig `slice-test-aufnahme-zaehlung`). Geliefert: die Gegenprobe von `TestGoroutineEndetImmer` folgt der Nummer der Goroutine ihrer eigenen Aufnahme (`44970a28`); als Code ist allein `capture/ursachen_test.go` geändert, kein Produktcode, keine Zeitgrenze. Größe 53 von Marke 700 (§4). Review (1 HIGH, 2 INFO) und Verifikation (AZ1 bis AZ6 bestätigt, DoD 2 bis 4 erfüllt, DoD 1 in einem Teilsatz nicht) liegen unter `docs/reviews/2026-11-30-slice-test-aufnahme-zaehlung-review.md` und `-verifikation.md`; je ein Lauf, keine zweite Runde.

**Befunde:** F-1 (HIGH, Chronik in der Zelle `Stand` eines Registereintrags): auf Zustand und Anker gekürzt; die gestrichenen Glieder stehen in `git` und unter `evidence/`. F-2 (INFO): im akzeptierten Negativ (§6). V-2 (LOW): die Klassen stehen im akzeptierten Negativ (§6). F-3 und V-1: nächster Absatz.

**Abweichung zu DoD 1** (V-1): der Teilsatz *welche Goroutine beim ersten Zählen steht* ist nicht erfüllt, wie er beim Start stand, und bei der Closure berichtigt. Grund: die Meldung „1 -> 1“ lässt bei unverändertem Programm nur eine Lesart zu (die eigene Goroutine ist am Start gehalten und steht in der zweiten Zählung; die erste zählte also eine andere, die dazwischen endete), und die neue Gegenprobe hängt nicht davon ab, welche es ist. Dass im CI-Lauf eine Goroutine eines früheren Tests stand, ist ein Schluss, keine Beobachtung.

**Lerneintrag** (`modul-05-planning-harness.md` §Closure- und Lerneintrag-Regeln):

- Geschärfter Fänger (Test, kein Gate; kein `liegt in`, weil keine Regel verkörpert ist): ein Test, der das Ende einer Goroutine prüft, hält ihre Identität fest, nicht die Zahl aller gleichartigen im Prozess. Die Zahl wird falsch rot, wenn eine fremde dazwischen endet, und lässt still ein Leck durch, wenn eine fremde statt der eigenen endet.
- Gezählt, nicht verkörpert (Planung): ein DoD-Punkt, der eine Beobachtung eines seltenen Zustands verlangt, braucht eine Obergrenze (Prozesse oder Zeit) und sagt, was ohne Fund gilt; sonst hält die Suche die gemeinsame Sperre (`BEO-REPO/lange-suchreihe-haelt-die-gemeinsame-sperre`).

**Register:** je eine Datei `evidence/slice-test-aufnahme-zaehlung.md` in `BEO-REPO/test-fremden-pakets-flackert-unter-last` (fortgeschrieben), `form-eines-behobenen-flackerns-steht-in-weiteren-tests`, `ein-negativ-benennt-die-ungefangene-klasse-zu-eng`, `schaetzformel-ueberschaetzt-den-slice`; neu angelegt `zeitgrenze-eines-tests-reisst-unter-selbst-erzeugter-ueberlast`, `lange-suchreihe-haelt-die-gemeinsame-sperre`, `zustandsfeld-traegt-chronik`.

**Paarungen:** Anker: kein Feld `liegt in`, nichts zu paaren. Folge-Slice: keiner genannt. Register: jede genannte Kennung besteht als Verzeichnis mit `evidence/`.

**Offen für den Integrationsschritt** (§6): Merge nach `main` so früh wie möglich, danach `make gates` und `make gegenproben` im Hauptbaum, der CI-Lauf nach dem nächsten Push auf Anweisung des Users, die Zeile *Stand* in `test-fremden-pakets-flackert-unter-last` nach diesem Lauf, und die 53 Zeilen in der Messung von [slice-redaction-orte](../in-progress/slice-redaction-orte.md) (§4).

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

**Vorgelagert — Sub-Area-Wahl prüfen:** eine Sub-Area, `*` (Kürzel `REPO`); alle berührten Sub-Areas GF.

**Vorgelagert — offene Beobachtungen sichten** (Planner, 2026-11-30; Zähler gleich der Zahl der Dateien unter `evidence/`, alle im Kürzel `BEO-REPO`):

- **Einschlägig:** `test-fremden-pakets-flackert-unter-last` (6× mit dem Beleg dieses Slice; Ausgang: dieser Slice), `form-eines-behobenen-flackerns-steht-in-weiteren-tests` (1×, offen; Risiko in §6).
- **Zu beachten:** `anpassung-eines-bestehenden-tests-lockert-seinen-faenger` (5×; Mutationen alt gegen neu), `fix-deckt-die-genannte-mutation-nicht-die-klasse` (85×; AZ2 und AZ3 in allen Lagen, nicht nur in der der CI), `fixture-gleicht-dem-wert-der-mutation` (17×), `rate-ohne-detektor-schwankt-mit-der-last` (15×), `teil-zusage-ohne-isolierende-mutation` (3×), `betriebsregel-fuer-repo-dateien-verletzt` (25×; Übergangsregeln Nr. 8).
- **Planung:** `schaetzformel-ueberschaetzt-den-slice` (36×; bei einem kleinen Test-Slice liegt das Ende eher weit unter der Marke).

Kein Eintrag verlangt vor diesem Slice einen weiteren Slice.
