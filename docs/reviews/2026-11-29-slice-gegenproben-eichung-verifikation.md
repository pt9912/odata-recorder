# Verifikationsbericht: slice-gegenproben-eichung (nur DoD-Punkt 1, Begrenzung) — 2026-11-29

**Art:** Verifikation gegen Plan und DoD („bauen wir es richtig?“). Genau ein Lauf. Kein Review, keine Validierung. DoD-Punkte 2 und 3 (voller Lauf, Eichung, Stempel) sind nicht Gegenstand; was vor dem Lauf fehlt, steht unten.

**Gegenstand:** Zweig `slice-gegenproben-eichung`, HEAD `476926bd`; eigener Anteil `63460a8b..HEAD` an `tools/gegenproben`, `SPEC-102` und Plan.

**Eingang:** Plan `slice-gegenproben-eichung`; `SPEC-102` *Begrenzung* Nr. 1 bis 7; `LH-QA-06`; [ADR-0005](../plan/adr/0005-gegenproben-ausserhalb-der-gate-kette.md), [ADR-0013](../plan/adr/0013-zeitbudget-der-gegenproben-als-soll-mit-messvorschrift.md); Review `2026-11-29-slice-gegenproben-eichung-review`; Gate-Stempel und Gate-Log der Fix-Runde.

## Verdikt

**Bestanden mit Auflagen.** Das Verhalten der Begrenzung entspricht an HEAD dem Vertrag. Die in F-1 und F-2 genannten Mutationen sind jetzt rot. Als Klasse decken die Fänger F-1 und F-2 aber nur zum Teil: Sechs eigene Mutationen bleiben mit der ganzen Test-Suite des Moduls grün.

| Nr. | Gewicht | Auflage |
|---|---|---|
| A1 | MEDIUM | Die Klasse von F-1 und F-2 schließen, **vor** dem vollen Lauf (eine Änderung unter `tools/gegenproben` ändert die Prüfsumme der Eingaben und verlangt den Lauf sonst erneut). Vorschlag, in einem Probe-Test geprüft: `schwerePlaetze` und `fallFrist` sind als Konstante deklariert, und `fuehreFall` hat genau einen Aufruf und steht sonst nur in der Deklaration. Der Probe-Test ist an HEAD grün und auf V1, V1b, V2, V2b, W1 und W1b rot. Was danach offen bleibt (ein zweiter Ausführer, der `fuehreFall` nachbaut), gehört in das Negativ (2) in §3. Adresse: Implementer |
| A2 | LOW | Plan §3: Das Negativ (2) nennt als ungefangen von Nr. 2 allein „einen Aufbau um den einen Aufruf von `fahre` in `run`“; die Klasse ist jeder Weg, Fälle an den festgehaltenen Plätzen vorbei zu fahren. Die Zeilen Z2 und Z7 samt den Testkommentaren auf den Stand nach A1 ziehen; in §6 den Ausgang zu Z7 setzen (unten: kein Einspruch). Adresse: Implementer, §6 Planner |

Will der Planner A1 nicht vor dem Lauf, ist die Alternative allein die Berichtigung im Plan (A2, mit der ungefangenen Klasse samt V1 bis W1b). Sie ändert keine Eingabe des Stempels. Dann bleibt Z2 gegen „keine Umgebungsvariable setzt die Zahl“ eine Zusage ohne Fänger (`AGENTS.md` §3.15).

## DoD

| Punkt | Ergebnis |
|---|---|
| 1 Begrenzung: Nr. 1 bis 7, Z1 bis Z6 mit Tests und Mutationen, Z7 als Negativ, Zeile *Nicht geliefert* gestrichen | erfüllt mit A1 und A2. Z7 trägt Fänger und Negativ statt allein Negativ; die Abweichung steht in §6 |
| 2 Lauf und Eichung | offen, nicht Gegenstand |
| 3 Stempel | offen, nicht Gegenstand; der Zweig hat ihn nicht geändert |
| 4 `make gates` grün, Report nennt Cache-Stufen | erfüllt (Gate-Nachweis) |
| 5 Review und Verifikation | Review liegt; Verifikation von Punkt 1 ist dieser Bericht |
| 6 Closure | offen |

## Vertrag gegen Code

| *Begrenzung* | Stelle | Beleg |
|---|---|---|
| Nr. 1 | `speicherschwer`: Gate `lint.sh` oder Bau | `TestSpeicherschwerSindLintUndBau` (12 + 3); C1 rot |
| Nr. 2 | `schwerePlaetze = 2`, Kanal in `fahre`; kein Argument, keine Option, keine Umgebungsvariable an HEAD | Tests grün; Fänger gegen eine künftige Setzung: A1 |
| Nr. 3, 4 | Platz der Klasse vor dem Gesamtplatz; `Plaetze` 0 wird `runtime.NumCPU()` | Z5, Z6 |
| Nr. 5 | beide Plätze per `defer` um `fuehreFall` | Z3, Z4 (27 Paare aus Klasse und Ausgang); abgelaufene Frist ungeprüft, Negativ (3) |
| Nr. 6 | Frist unverändert in `starteStroeme`; `faelle.go`, `Dockerfile`, `harness/mk/` ohne Diff | Z7; Wert der Frist: A1 |
| Nr. 7 | leere Liste, Signal-Ausgänge ohne `Zeit überschritten` | `TestLeereFalllisteEndet`, Z4 |

**Entscheidungs-Konformität:** [ADR-0005](../plan/adr/0005-gegenproben-ausserhalb-der-gate-kette.md) gewahrt (kein Eintrag in `GATE_CHECKS`), [ADR-0013](../plan/adr/0013-zeitbudget-der-gegenproben-als-soll-mit-messvorschrift.md) gewahrt (Soll und Frist unverändert), `AGENTS.md` §3.6 nicht berührt, §3.2: `golangci-lint` auf dem Modul 0 Befunde.

**Plan gegen Code:** Der Diff trifft die in §3 genannten Dateien, keine weiteren außer Review-Report und der Roadmap-Zeile des Starts. Größenmarke: 835 Zeilen (`git diff --numstat 63460a8b..HEAD -- tools/gegenproben`) bei Marke 1000.

## Fix-Runde als Klasse (eigene Mutationen)

Je Mutation `go vet` und `go test -count=1 ./...` des ganzen Moduls, mit `a-check`, `d-check` und `pruefung` im Container (keine übersprungenen Tests).

| Mutation an `main.go` | Klasse | Ergebnis |
|---|---|---|
| N1 des Reviews: zweite Frist von 60 s in `starteStroeme` | F-1, genannt | rot (`TestNurDerProzessHatEineFrist`) |
| N2 des Reviews: Kapazität `max(schwerePlaetze, plaetze/10)` | F-2, genannt | rot (zwei Tests) |
| W4: `fuehreFall` ruft `starteStroeme` mit `fallFrist/2` | F-1 | rot (`TestJederAufrufNenntDieFallFrist`) |
| C1: `speicherschwer` nimmt auch die Fälle der Migration | F-2 | rot (zwei Tests) |
| W1: `fallFrist` als `var`, `init` halbiert sie bei gesetzter Umgebungsvariable | F-1 | **grün** |
| W1b: dasselbe bei mehr als 30 Kernen | F-1 | **grün** |
| V1: `schwerePlaetze` als `var`, `init` setzt 8 bei gesetzter Umgebungsvariable | F-2 | **grün** |
| V1b: `var schwerePlaetze = max(2, runtime.NumCPU()/10)` (auf 20 Kernen 2, ab 30 mehr) | F-2 | **grün** |
| V2: frühe Rückkehr in `fahre` vor den Plätzen in einen unbegrenzten zweiten Ausführer, bei gesetzter Umgebungsvariable | F-2 | **grün** |
| V2b: dasselbe bei mehr als 30 Kernen | F-2 | **grün** |

V1, V2 und W1 sind wirksam: Mit gesetzter Variable werden die Verhaltens- oder Wert-Tests rot. Ursache ist eine: Festgehalten sind Rümpfe, nicht die Deklarationsform der Werte und nicht die Wege neben den festgehaltenen Zeilen. F-3 ist in §3 und §6 benannt, F-4 steht offen beim Architect.

## Die wortgleich festgehaltenen Quelltext-Fänger (Z7, Z2)

**Angemessen, kein Einspruch; der Architect wird dafür nicht gebraucht.** Das Verhalten von Nr. 6 ist sonst nur durch einen Lauf von 120 s zu sehen, eine Ableitung aus Kernen auf diesem Host gar nicht; eine Liste verbotener Bezeichner hat das Review als zu schmal belegt. Die festgehaltenen Stellen sind klein, Kommentare bleiben frei, die Kosten (rot auch bei zulässiger Änderung, Nachzug im Test) stehen in §6. Die Grenze der Bauart: Sie fängt jede Änderung **im** festgehaltenen Text und keine außerhalb davon (A1).

## Gate-Nachweis

- Stempel: `gates-passed.head` = `476926bd` = HEAD; `gates-passed.diffsha` `d6b8f5f7…` = Hash des Arbeitsbaums vor diesem Bericht.
- Gate-Log der Fix-Runde (Ende 07:59, Image-Kennung `:zeichen` `0914a263ab27` gleich dem liegenden Image), grün; die Treiber `test-contract`, `test-determinism`, `test-integration`, `test-security` und `test-image` mit grüner Ausgabe.
- **Frisch:** `test` (448,7 s), `race` (556,4 s), `lint` (34,7 s), `pruefung` (Bau und Tests, erster Aufruf), `build`, `handbuch`, `katalog-bin`, `katalog`, `zeichen`.
- **Aus dem Cache (`CACHED`):** `deps`, `groessenmarke` (Bau und Tests), dazu `pruefung` und `build` bei ihrer Wiederverwendung in späteren Aufrufen desselben Laufs. Ihre Eingaben ändert der Slice nicht.
- `test` und `race` liefen frisch; ein Nachlauf mit `--no-cache-filter` ist nicht nötig.
- Die Tests von `tools/gegenproben` fährt `make gates` nicht (allein `lint` liest das Modul). Selbst gefahren, siehe unten.
- Nach diesem Bericht: `make docs-check` und `make zeichen-check` grün.
- Stufe `gegenproben` nicht gebaut, `make gegenproben` nicht gefahren.

## Eigene Läufe

Ein Container des golangci-lint-Images am Pin (`--network none --memory=4g --memory-swap=4g --cpus=4`, Zeitgrenze im Container), Wegwerfkopie aus `git archive HEAD`, Go 1.27.1, Host mit 20 Prozessoren, 1-Minuten-Last 5,6 bis 10,8. Messend: Verifier. Container danach entfernt, fremde Container nicht berührt.

| Lauf | Ergebnis |
|---|---|
| `gofmt`, `go vet`, `go test -count=1 ./...` | grün (drei Tests ohne die Programme übersprungen, mit ihnen nachgefahren: grün) |
| `golangci-lint` auf dem Modul | 0 Befunde |
| `go test -race -count=1 ./...` | grün |
| Tests der Begrenzung, `-test.count=20 -test.cpu=1,4,20` | grün |
| Speicherspitze des Containers über Tests, Lint und Race | rund 0,6 GiB, kein `oom_kill` |

Die Mutationstabelle des Plans ist nicht Zeile für Zeile nachgemessen, die Laufzeiten und Raten aus §3 nicht.

## Speicher des vollen Laufs (Schätzung, nicht gemessen)

Aus den Messwerten des Architect (`SPEC-102`, je ein Lauf, Größenordnungen, Quote von 8 Kernen):

| Anteil | Wert |
|---|---|
| zwei speicherschwere zugleich, kalter Cache (erstes Paar) | rund 5,3 GiB |
| danach zwei Läufe `lint.sh`, warmer Cache | rund 3,1 GiB |
| übrige Fälle zugleich: etwa sieben übersetzen Wegwerfmodule (`test`, `race`; 0,3 GiB je kaltem `race`), die anderen ohne Compiler | obere Annahme rund 2 GiB, nicht gemessen |

**Erwartete Spitze im Schritt `RUN gegenproben`: rund 6 GiB, als obere Annahme 7 bis 8 GiB.** Die Vorstufen der Stufe sind dann fertig (der Schritt hängt an ihren `COPY --from`). Bei der Lesung während der Verifikation (`MemAvailable` rund 13 GiB, `SwapFree` rund 5 GiB, 11 GiB Swap belegt) bleiben rund 5 GiB Abstand, an der Startgrenze von 10 GB nur 2 bis 4 GiB. Ein `docker build` trägt keine Speichergrenze.

## Vor dem Lauf

**Fehlt noch:** A1 (oder die Entscheidung dagegen) samt A2, danach `make gates` über dem neuen HEAD. Sonst nichts aus Punkt 1: `main` liegt nicht vor dem Zweig; die Prüfsumme der Eingaben (`05689eb4…`) weicht vom Stempel (`39ea6316…`) ab, der Lauf fährt also; die Images von golangci-lint, `a-check` und d-check liegen lokal.

**Empfehlung für den Lauf:**

1. Unter `flock /tmp/odata-recorder-heavy.lock`, **innerhalb** der Sperre: `free -g` (mindestens 10 GB verfügbar), 1-Minuten-Last höchstens `nproc --all`; sonst warten. Kein anderer `make`- oder `docker build`-Lauf aus anderen Worktrees oder Sitzungen, keine weiteren Rollen mit Containern. Fremde Container bleiben unberührt.
2. Als Hintergrundlauf (länger als die Vordergrundgrenze möglich); Ausgabe samt Exit-Code und die Abtastung von `MemAvailable` und `SwapFree` (höchstens alle 5 s, mit Zeitstempel) in Dateien außerhalb des Repos, die über den Lauf hinaus lesbar bleiben.
3. Zusätzlich, nicht im Vertrag: ein Abbruchwächter, der bei `MemAvailable` unter 2 GiB den Aufruf samt Prozessgruppe mit SIGINT beendet. Das schützt den Host (die Umgebung brach den Lauf am 2026-11-28 wegen Speichermangel ab); ein so beendeter Lauf ist nach *Zeitbudget* Nr. 5 kein Ergebnis und geht mit den Speicherwerten an den Planner.
4. Bei rotem Fall ohne `Zeit überschritten` (auch ein vom Kernel beendeter Prozess): Befund, kein Wiederholen bis grün (*Begrenzung* Nr. 7).
5. Mit einer Last am Ende über 20 ist zu rechnen (§6); dann gilt *Grün, aber ungültig*, und DoD-Punkt 2 ist allein durch den Lauf nicht erfüllt.
6. Der Implementer stellt danach den Stempel zurück (`git restore harness/gegenproben.stempel`); der Integrationsschritt fährt nach dem Merge erneut und committet ihn allein.

## Nebenbefund (außerhalb des Slice, für den Planner)

`SPEC-102` *Eingaben* nennt `tools/katalog` nicht, `tools/harness/gegenproben-eingabe.sh` führt es. Der Diff dieses Slice berührt die Stelle nicht.
