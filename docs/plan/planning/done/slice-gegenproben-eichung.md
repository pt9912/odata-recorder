# Slice slice-gegenproben-eichung: Der erste gültige Lauf von `make gegenproben` auf ruhigem Host

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** ohne Welle — kein Produkt-Slice und keine Closure-Bedingung, die von der DoD verschieden wäre (Baseline-Regelwerk `modul-06-roadmap.md` §Wann Arbeit eine Welle braucht). Linie C der [Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln): berührt `tools/gegenproben/`, `harness/vertraege/SPEC-102-gegenproben.md` und den Stempel `harness/gegenproben.stempel`, Nr. 7 (ein Besitzer der Gate-Kette zugleich).

**Bezug:** `LH-QA-06` (Reproduzierbarkeit der Prüfläufe; das Lastenheft führt keine Anforderung an die Laufzeit der Gegenproben, der Bezug ist der nächste, den es gibt), [ADR-0013](../../adr/0013-zeitbudget-der-gegenproben-als-soll-mit-messvorschrift.md) (Eichung als Folgepflicht, Re-Evaluierungs-Trigger), [ADR-0005](../../adr/0005-gegenproben-ausserhalb-der-gate-kette.md) (Gegenproben außerhalb der Kette, Stempel), Register `BEO-REPO/laufzeitmessung-widerspricht-sich-unter-last`.

**Berührte Spec-Stellen:** `SPEC-102` (*Begrenzung* Nr. 1 bis 7 mit Messwerten und Messvorschrift zum Eigenverbrauch, vor dem Code vom Architect, 2026-11-29, samt *Aufbau*, Randform 6, *Zeitbudget* und *Stand*; *Zeitbudget* Nr. 6 und 7: Eintrag der Messung und Absatz *Eichung* hinter den Messreihen; die Fälle 205 bis 216 und Randform 6 für `build/ohne-trimpath`; nach dem Lauf vom Architect *Begrenzung* Nr. 1, Nr. 7 und *Grenze*), `SPEC-217` Nr. 10 a (Begründung nachgezogen); keine neue Nummer.
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie
(Baseline-Regelwerk `grundlagen-referenz-richtung.md`
§Referenz-Richtung (SDP), `grundlagen-source-precedence.md` §ID-Schema als Klammer).

**Verantwortlich:** pt9912 (Zweig `slice-gegenproben-eichung`, Worktree `/Development/odata-recorder-wt-eich`; der Zweig entsteht von `main` nach den Start-Commits, der Start liegt auf `main`)

**Autor:** pt9912 (Planner der Closure von `slice-gegenproben-zeitbudget`). **Datum:** 2026-11-18.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar.

**Ziel:** Ein gültiger Lauf von `time make gegenproben` (beide Lesungen von `/proc/loadavg` höchstens gleich `nproc --all`, Eingaben vom Stempel abweichend, Images lokal) steht nach `SPEC-102` *Zeitbudget* Nr. 6 in den Messreihen und als Absatz *Eichung* nach Nr. 7; er sagt, ob das Soll von 120 s hält, wie groß der Eigenanteil des Laufs an der Lesung am Ende ist und ob die Fälle 205 bis 216 und `build/ohne-trimpath` bei gültiger Last grün sind. Davor begrenzt der Slice die Zahl gleichzeitiger speicherschwerer Fälle im Programm `tools/gegenproben` (`SPEC-102` *Begrenzung*), damit der Lauf in den Speicher des Hosts passt.

**Übernimmt:** die Folgepflichten aus `slice-gegenproben-zeitbudget` (Eichung nach Nr. 7; Eigenanteil der Lesung am Ende; Dauerlast) und aus `slice-gates-ohne-worktrees` (Geber, liegt in `done/`; Messung von `time make gegenproben` mit den Fällen 205 bis 216 auf ruhigem Host, die neun Fälle `lint/*` mit `Zeit überschritten`, Ursache des Rot von `build/ohne-trimpath` bei Last 175 bis 222). Der Geber `slice-gates-ohne-worktrees` liegt in `done/` und ist keine Adresse; die Sendung ging über `slice-gegenproben-zeitbudget` §6 (Nehmer bis zur Closure) an diesen Slice.

**Übernimmt außerdem** aus [slice-container-image](../done/slice-container-image.md) §6, Review F-8 (Planner, 2026-11-28, Closure): die Stufe `gegenproben` war im Review zweimal rot allein durch `lint/*` mit `Zeit überschritten` (9 und 5 von 236 Fällen, wechselnde Menge; Last von 10 und 6 auf 127 bis 254; die elf Fälle `testimage/*` in beiden grün). Der Lauf dieses Slice führt die Fälle bis dorthin und die neue Zahl. Ein grüner Lauf von `make gegenproben` samt Stempel ist zugleich Bedingung der Closure von [welle-betrieb](../welle-betrieb.md); ob der Slice dafür vorgezogen wird, ist entschieden (nächster Absatz).

**Vorziehen und Begrenzung** (Entscheidung des Users vom 2026-11-28, [welle-betrieb](../welle-betrieb.md) §4, eingetragen vom Planner; Entscheidung des Users vom 2026-11-29, den Slice jetzt mit Begrenzung umzusetzen, mitgeteilt im Auftrag an den Architect): Der freigegebene Lauf von `make gegenproben` am 2026-11-28 23:31 auf `e618e3b6` (Last 4 bis 7 beim Start, rund 15 GB verfügbar, Swap belegt) wurde von der Umgebung wegen kritisch wenig Arbeitsspeicher im Schritt `RUN` abgebrochen, ohne Fallergebnis; zwei frühere Teilläufe waren allein durch `lint/*` mit `Zeit überschritten` rot (Angaben aus dem Auftrag). Der Slice **begrenzt die Zahl gleichzeitiger speicherschwerer Fälle** (`lint/*` und die Fälle mit Bau) im Programm `tools/gegenproben` nach `SPEC-102` *Begrenzung*; Frist je Fall und Soll werden nicht angehoben. Der zweite Ausschluss unten gilt für die Begrenzung nicht. Den Fänger tragen die Tests von `tools/gegenproben` (§3); die Größenmarke setzt der Planner (§4).

**Voraussetzung (Start und jeder Lauf):** Es gibt einen Host; die schweren Läufe laufen unter `flock /tmp/odata-recorder-heavy.lock` (Nr. 1 der [Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln)). Entscheidung des Users vom 2026-11-29 (mitgeteilt im Auftrag an den Architect, eingetragen vom Architect): ein Termin mehrerer Maschinen ist keine Bedingung; der Slice startet jetzt. Vor dem Lauf von `make gegenproben` nennt `free -g` mindestens 10 GB verfügbaren Speicher, und die Last (1 Minute) liegt höchstens bei der Kernzahl; sonst wartet der Lauf.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Eine Anhebung des Soll oder der Frist je Fall — Lockerung (`AGENTS.md` §3.6); liegt der gültige Lauf über 120 s, gilt der Re-Evaluierungs-Trigger von [ADR-0013](../../adr/0013-zeitbudget-der-gegenproben-als-soll-mit-messvorschrift.md) und eine neue ADR mit dieser Messung ist ein eigener Vorgang des Planners.
- Jede andere Änderung am Programm `tools/gegenproben` als die Begrenzung (Absatz *Vorziehen und Begrenzung* oben) und jede am `Dockerfile` oder an `harness/mk/`, ausdrücklich auch ein Vorwärmen des Cache, eine Begrenzung der Parallelität innerhalb eines Falls (`GOMAXPROCS`) und ein Schalter für die Zahl — außer der Begrenzung misst der Slice und baut nichts um; ein Befund (Bruch, Fall mit `Zeit überschritten`, Rot von `build/ohne-trimpath`) geht an den Planner und wird ein eigener Slice.
- Eine Ausgabe der Fallzeiten oder eine Aufteilung der Fälle auf Stufen — beide erst nach einem Befund nach `SPEC-102` *Zeitbudget* Nr. 5 b oder c.
- Eine Entscheidung zu `Zeitbudget` Nr. 4 und 5 d gegenüber [ADR-0013](../../adr/0013-zeitbudget-der-gegenproben-als-soll-mit-messvorschrift.md) und zum Sperrpfad in Nr. 1 der Übergangsregeln — Entscheidungen des Users (§6 von `slice-gegenproben-zeitbudget`), kein Gegenstand einer Messung.

**Keine Mindestzahl.** Ein Slice mit *einem* echten Ausschluss ist besser als
einer mit vier erfundenen.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung.

- [x] **Begrenzung:** `tools/gegenproben` begrenzt die gleichzeitigen speicherschweren Fälle nach `SPEC-102` *Begrenzung* Nr. 1 bis 7; die Zusagen Z1 bis Z6 aus §3 haben ihre Tests, je Mutation rot gesehen (`AGENTS.md` §3.10), Z7 steht als Negativ; die Zeile *Nicht geliefert* zur Begrenzung unter *Stand* ist gestrichen.
- [x] **Lauf und Eichung** (mit den Abweichungen in §3, *Messung zu Z8*): Ein gültiger Lauf von `time make gegenproben` mit der Begrenzung ist gemessen (beide Lesungen höchstens `nproc --all`, Messender genannt, Wanduhr, Zahl der Fälle) und steht nach `SPEC-102` *Zeitbudget* Nr. 6 in der Reihe und als Absatz *Eichung* nach Nr. 7, samt Ausgang nach Nr. 5 a bis c; die Lesung am Ende nennt den Eigenanteil des Laufs (Vergleich mit der Last zu Beginn); liegt sie bei ruhigem Host über der Kernzahl, ist das ein Befund an den Planner (Nr. 7). Der Lauf ist bei unveränderter Frist je Fall grün, und der Eintrag nennt den Speicher nach der *Messvorschrift zum Eigenverbrauch* (b) (Zusage Z8). Die Fälle 205 bis 216 und `build/ohne-trimpath` sind im selben Lauf gültig grün oder als Befund mit Text und Last berichtet (Geber `slice-gates-ohne-worktrees`); ein Rot von `build/ohne-trimpath` ohne Last ist ein Befund, kein Eintrag in die Reihe.
- [x] Der Stempel `harness/gegenproben.stempel` ist vom Integrationsschritt nach dem grünen Lauf allein committet (Nr. 2 der Übergangsregeln); der Slice-Zweig committet ihn nicht.
- [x] `make gates` grün; der Report nennt die Stufen aus dem Cache. Belegt am Zweig über dem Inhalt von `fa23c29f` (letzter Code-Stand); die Cache-Stufen sind allein für den Lauf auf `476926bd` genannt, und **der Beleg am gemergten Stand folgt im Integrationsschritt** und ist hier nicht abgehakt (§7, *Gate*).
- [x] Review und Verifikation durchgeführt, Reports unter `docs/reviews/` (die Eintragungen in `SPEC-102` lesen sie nach, `SPEC-102` *Grenze*: der Eintrag trägt beide Lesungen). **Abweichung:** Review und Verifikation liefen je einmal vor dem Lauf; die Eintragungen in `SPEC-102` und die Fix-Runde nach der Verifikation hat keiner von beiden gelesen (§7, *Nicht erneut geprüft*).
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag; Beobachtungs-Register (`../observations/`) fortgeschrieben (`BEO-REPO/gegenproben-erzeugen-die-last-selbst`, `BEO-REPO/laufzeitmessung-widerspricht-sich-unter-last`); jedes Risiko aus §6 trägt einen Ausgang; die drei Paarungen sind getragen.

## 3. Plan (vor Code)

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `harness/vertraege/SPEC-102-gegenproben.md` | update | *Begrenzung* vor dem Code (Architect, geschrieben); nach dem Lauf Zeile der Messreihe (Nr. 6), Absatz *Eichung* (Nr. 7), *Stand*, *Begrenzung* Nr. 1 (`a-check`) und *Grenze* (Architect, geschrieben) |
| `harness/vertraege/SPEC-217-ci.md` | update | Nr. 10 a: die Begründung nannte den roten Lauf ohne Begrenzung als geltenden Stand |
| `tools/gegenproben` (`main.go` samt Test) | update | Begrenzung gleichzeitiger speicherschwerer Fälle (§1) |
| `harness/gegenproben.stempel` | Integrationsschritt | nur nach grünem Lauf, allein im Commit (Nr. 2 der Übergangsregeln) |
| `Dockerfile`, `harness/mk/` | keine Änderung | §1 |

**Ablauf des Laufs:** als Hintergrundlauf unter `flock /tmp/odata-recorder-heavy.lock`; **innerhalb** der Sperre, damit die Wartezeit weder in die Wanduhr noch in die Lesungen fällt: `free -g` (mindestens 10 GB verfügbar), Last (1 Minute) und `nproc --all` lesen, `time make gegenproben`, dabei `/proc/meminfo` nach `SPEC-102` *Messvorschrift zum Eigenverbrauch* (b) abtasten, Last am Ende lesen; die Ausgabe geht in eine Datei, die über den Lauf hinaus lesbar bleibt, und die Zahlen stehen sofort im Plan oder Vertrag. Ein ungültiger Lauf (Lesung über der Kernzahl) wird nach `SPEC-102` Nr. 4 behandelt (ein roter mit nur `Zeit überschritten` wird wiederholt, höchstens dreimal; ein grüner nicht, §6). Andere schwere Läufe warten auf der Sperre oder pausieren (Orchestrator); fremde Container bleiben unberührt. Der volle Lauf ist der letzte Schritt: vorher laufen nur die Tests des Moduls (in einem Container mit `--memory`-Grenze). Der Implementer fährt ihn im Slice-Worktree (Z8) und stellt den Stempel danach zurück (`git restore harness/gegenproben.stempel`); nach dem Merge fährt der Integrationsschritt `make gegenproben` erneut und committet den Stempel (Nr. 2 der Übergangsregeln).

**Leser des geänderten Verhaltens** (Planner, 2026-11-29, `grep` über `tests/`, `src/`, `harness/vertraege/` und `tools/gegenproben/`; `plan-welle`, seit welle-betrieb): die Zahl der gleichzeitigen Fälle beschreibt von den Verträgen allein `SPEC-102` (*Aufbau*, *Begrenzung*, Randform 6, *Zeitbudget*); unter `tests/` und `src/` liest sie nichts. Im Modul bauen Tests `Umgebung{…}` als Literal (`main_test.go`: `umgebungMit` und `TestFuehreFallBauScheitertRuftKeinGate`) und fahren `run` oder `fahre`; ein neues Feld der `Umgebung` muss deshalb mit dem Nullwert die Vorgabe bedeuten, sonst wartet ein Kanal ohne Platz für immer. Weitere Aufrufer von `fahre`: `arbeitsbaeume_test.go`, `guide_test.go`, `handbuch_test.go`, `lasttest_test.go`, `testimage_test.go`; die ersten drei überspringen ohne die Programme der Stufe.

Tabelle *Zusage · Fänger* zur *Begrenzung* (`AGENTS.md` §3.15; Architect, 2026-11-29, vor dem Code). Haltepunkt (`AGENTS.md` §3.10) sind die Fakes `Befehl` und `Bauen` der `Umgebung`, die der Test übergibt: er hält Fälle darin fest und zählt, welche zugleich darin sind. Die Zahl der Gesamtplätze braucht der Test unabhängig vom Host (Vorschlag: ein Feld der `Umgebung`, Vorgabe `runtime.NumCPU()`).

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| Z1 | Speicherschwer sind genau die Fälle mit Gate `lint.sh` und die mit Bau (`SPEC-102` *Begrenzung* Nr. 1) | Test als Schleife über `faelle()`; Orakel nach Namen ohne die Funktion des Programms: `lint/*`, `build/basis`, `build/ohne-trimpath`, `build/falsche-version`, sonst keiner | nur Gate `lint.sh`; nur Bau; jeder Fall von `pruefung` | andere |
| Z2 | Zwei speicherschwere laufen zugleich, nie drei, auch gemischt aus `lint` und Bau; die Zahl ist weder abgeleitet noch gesetzt (Nr. 2) | mehr als zwei Fälle beider Arten, festgehalten: genau zwei sind in den Fakes, ein dritter erst nach einer Freigabe; dasselbe mit 30, 1000 und `math.MaxInt` Gesamtplätzen; Quelltext-Test `TestZahlDerSpeicherschwerenWirdNichtAbgeleitet` (`speicherschwer` und `fahre` ab den Plätzen gleich der festgehaltenen Fassung; `schwerePlaetze` Konstante mit dem Wert `2`; `schwerePlaetze` und `speicherschwer` einmal deklariert; `fahre` und `fuehreFall` je genau ein Aufruf und sonst nur in der Deklaration); *Akzeptierte Negative* 2 | Zahl 1; Zahl 3; keine Begrenzung; je Art ein eigener Zähler; Zahl aus Gesamtplätzen, Kernen, Umgebung oder Argument; zweiter Ausführer, der `fuehreFall` ruft | nebenläufig |
| Z3 | Der Platz gilt vom Bau bis zum Ende der Nachprüfung (Nr. 5) | zwei Fälle mit Bau, gehalten im Bau, dann im Gate, dann in `Nachher`: kein dritter speicherschwerer beginnt | Platz nach dem Bau frei; Platz nur um den Bau; Platz vor `Nachher` frei | nebenläufig |
| Z4 | Der Platz wird bei jedem Ausgang frei (Nr. 5) | speicherschwere Fälle mit gescheitertem Bau und mit rotem Gate vor weiteren: alle enden, mit Frist des Tests statt Hängen; abgelaufene Frist je Fall nur über den Rückweg von `fuehreFall` (derselbe Weg wie rot) | Freigabe nur bei grünem Fall; keine Freigabe nach gescheitertem Bau | nebenläufig |
| Z5 | Insgesamt höchstens so viele wie Plätze, speicherschwere zählen mit; bei einem Platz läuft einer (Nr. 3) | Gesamtplätze 1 und 3 mit Fällen beider Klassen, festgehalten: nie mehr in den Fakes | speicherschwere belegen keinen Gesamtplatz; Gesamtgrenze entfällt | nebenläufig |
| Z6 | Ein wartender speicherschwerer belegt keinen Gesamtplatz (Nr. 4) | viel mehr speicherschwere als Gesamtplätze *P* und *P* - 2 übrige, alle speicherschweren gehalten: alle *P* - 2 übrigen sind zugleich in den Fakes; die Rate der Mutation nennt der Bericht, unter 20 von 20 braucht es mehr speicherschwere Fälle | Gesamtplatz vor dem Platz der Klasse belegt | nebenläufig |
| Z7 | Die Frist beginnt mit dem Prozess, nicht mit dem Warten, und es gibt keine zweite (Nr. 6) | Quelltext-Test `TestNurDerProzessHatEineFrist` (`starte` und `starteStroeme` gleich der festgehaltenen Fassung; außerhalb von `starteStroeme` nichts aus `context` und `syscall`, aus `time` nur `Second` und `Duration`, aus `os/exec` nur `LookPath`; nur die aufgezählten Importe, keiner umbenannt; `starte` und `starteStroeme` nur als Aufruf; `fallFrist` einmal deklariert, als Konstante mit dem Wert `120 * time.Second`), dazu `TestJederAufrufNenntDieFallFrist` und `TestFallFristIst120Sekunden`; akzeptiertes Negativ für das Verhalten: ein Lauf bis zur Frist dauert 120 s; ungefangen ist eine Zeitgrenze, die ein gestartetes Programm selbst setzt (*Akzeptierte Negative* 5) | eigener Kontext vor dem Warten; zweite Frist oder Warten in `starteStroeme`; `fallFrist` als Variable | andere |
| Z8 | Mit der Begrenzung ist der volle Lauf grün und passt in den Speicher des Hosts (Nr. 2, Messwerte) | Ausgabe von `make gegenproben` und die Werte nach *Messvorschrift zum Eigenverbrauch* (b); Handlauf, kein Test | Begrenzung entfernt (nicht gefahren: der Lauf bräche den Host) | andere |

```groessenmarke
pfad: tools/gegenproben
produktcode: 30
fakes: 0
basis: 63460a8b
schaetzung: 695
marke: 1000
```

**Stand der Begrenzung** (Implementer, 2026-11-29): `speicherschwer`, `schwerePlaetze = 2` und das Feld `Plaetze` der `Umgebung` (0 bedeutet `runtime.NumCPU()`) in `tools/gegenproben/main.go`, Tests in `tools/gegenproben/begrenzung_test.go`. Gemessen im Container des golangci-lint-Images (`--memory=4g --memory-swap=4g --cpus=4`, ohne Netz, Messender der Implementer, Host mit 20 Kernen, Load Average 1,5 bis 11): der unveränderte Code ist mit `-test.count=20` bei `-test.cpu` 1, 4 und 20 und bei `-test.parallel=20` grün (je ein Prozess), `go test -race` des Moduls in 4 Prozessen grün (kein Gate fährt ihn). Jede Mutation unten ist in jeder Wiederholung rot (`-test.count=20`, ein Prozess je Mutation, bis zu vier Prozesse zugleich; Z2, Z3, Z5 und Z6 je bei `-test.parallel` 4 und 20; Z1 und Z4, deren Tests nacheinander laufen, aus der Messung mit bis zu sechs Prozessen):

| Zusage | Mutation | roter Test | rot |
|---|---|---|---|
| Z1 | nur Gate `lint.sh`; nur Bau; jeder Fall von `pruefung`; Bau ohne `build/ohne-trimpath` | `TestSpeicherschwerSindLintUndBau` | je 20/20 |
| Z2 | Zahl 1; Zahl 3; keine Begrenzung; je Art ein Zähler mit 2 und mit 1 | `TestHoechstensZweiSpeicherschwereZugleich`, `TestZweiSpeicherschwereAuchBeiVielenPlaetzen` | je 20/20 |
| Z3 | Platz nach dem Bau frei; Platz nur um den Bau; Platz vor `Nachher` frei, auch allein bei `lint` | `TestPlatzGiltBisZumEndeDerNachpruefung` | je 20/20 |
| Z4 | Freigabe nur bei grünem Fall; keine Freigabe nach gescheitertem Bau, nach „Verstoß nicht gemeldet“, nach rotem `Nachher`, nach Exit -1; Gesamtplatz nur bei grünem Fall frei | `TestPlatzWirdBeiJedemAusgangFrei` | je 20/20 |
| Z5 | speicherschwere ohne Gesamtplatz; keine Gesamtgrenze; `Plaetze` ignoriert; Nullwert bedeutet 1; jeder Fall belegt den Platz der speicherschweren | `TestGesamtzahlZaehltSpeicherschwereMit`, `TestOhneAngabeGeltenSoVielePlaetzeWieKerne` | je 20/20 |
| Z6 | Gesamtplatz vor dem Platz der Klasse belegt (bei `-test.cpu` 1, 4 und 20) | `TestWartendeBelegenKeinenGesamtplatz` | 60/60 |
| Z7 | Kontext vor dem Warten; `time.Now` davor; fremder Eltern-Kontext der Frist; zweite Frist (`WithTimeout`, `WithDeadline`); Warten an einer Sperre hinter der Frist; `frist` halbiert in `starteStroeme` und in `starte`; `fallFrist` überdeckt; `starteStroeme` als Funktionswert; Import `os/signal`; `syscall.Setrlimit`; `exec.Command` daneben; `time.After`; umbenannter Import `syscall`; anderes `WaitDelay`; `stop` vor dem Ende des Prozesses | `TestNurDerProzessHatEineFrist` | 17 von 17 (Quelltext, je ein Lauf) |

Die Zahl ist gegen Ableitung auf zwei Wegen gefangen:

| Zusage | Mutation | roter Test | rot |
|---|---|---|---|
| Z2 | Kapazität `max(schwerePlaetze, plaetze/10)` und `/1000` | `TestZweiSpeicherschwereAuchBeiVielenPlaetzen` | je 20/20 |
| Z2 | Kapazität aus den Gesamtplätzen (`/10`, `/1000`, Bedingung `plaetze < 30`) und aus Kernen; Überdeckung von `schwerePlaetze` und von `speicherschwer`; Klasse nach Kernen; Umgebungsvariable; zweiter Aufruf von `fahre` | `TestZahlDerSpeicherschwerenWirdNichtAbgeleitet` | 9 von 9 (Quelltext, je ein Lauf) |

**Nach den Auflagen der Verifikation** (`2026-11-29-slice-gegenproben-eichung-verifikation`, A1; Implementer, 2026-11-29): je Mutation `gofmt`, `go vet` und `go test` des ganzen Moduls, ohne übersprungene Tests, in einem Container des golangci-lint-Images (`--memory=4g --memory-swap=4g --cpus=4`, ohne Netz, Host mit 20 Kernen, 1-Minuten-Last 6 bis 12), ein Prozess je Mutation, Quelltext-Fänger ohne Zeitverhalten. Die sechs Mutationen der ersten zwei Zeilen waren mit dem Stand davor grün (selbst gefahren).

| Zusage | Mutation | roter Test | rot |
|---|---|---|---|
| Z2 | `schwerePlaetze` als Variable mit Umgebungsvariable und aus Kernen; früher Zweig in `fahre` in einen zweiten Ausführer mit `fuehreFall`, bei Umgebungsvariable und bei mehr als 30 Kernen | `TestZahlDerSpeicherschwerenWirdNichtAbgeleitet` | 4 von 4 |
| Z7 | `fallFrist` als Variable, halbiert bei Umgebungsvariable und bei mehr als 30 Kernen | `TestNurDerProzessHatEineFrist` | 2 von 2 |
| Z2 | Variable, die ein Argument setzt; Konstante aus der Wortbreite; `fuehreFall` als Funktionswert; Wiederholung eines roten Falls aus `faelle.go`; Vorwärmen ohne Platz; zweiter Aufruf von `fahre` | `TestZahlDerSpeicherschwerenWirdNichtAbgeleitet` | 6 von 6 |
| Z7 | `fallFrist` als Variable, die die Fallzahl setzt; Konstante anderer Schreibform mit 120 s | `TestNurDerProzessHatEineFrist` | 2 von 2 |

**Laufzeit der Tests des Moduls** (zählt in jedem Lauf der Stufe gegen das Soll, `SPEC-102` *Zeitbudget*; die Tests, die auf Ruhezeiten warten, laufen nebeneinander mit `t.Parallel`): je fünf abwechselnde Läufe des Test-Binary, 4 CPU, Messender der Implementer, Host mit 20 Kernen, Last 3,2 bis 4,7: ohne `begrenzung_test.go` 0,80 bis 0,85 s; mit ihr und wartenden Tests nacheinander (Stand des Reviews) 8,66 bis 8,71 s; nebeneinander 3,39 bis 3,51 s bei `-test.parallel` 4 und 1,79 bis 1,86 s bei 20.

Akzeptierte Negative: (1) Dass kein weiterer Fall beginnt, lesen die Tests aus 200 ms (Folgeschritte 20 ms) ohne Ankunft; ein Host, der eine Ankunft länger verzögert, ließe eine Mutation grün, nicht den unveränderten Code rot (ungefangen: die Verzögerung, kein Maß). (2) Ungefangen von Nr. 2 ist jeder Weg, Fälle an den festgehaltenen Plätzen vorbei zu fahren, der ohne zweiten Aufruf und ohne Funktionswert von `fahre` und `fuehreFall` auskommt: ein Ausführer, der `fuehreFall` nachbaut, und ein Aufbau um den einen Aufruf von `fahre` oder um `run`, der mehrere Läufe zugleich fährt. Von 14 Mutationen „Zahl oder Weg an den Plätzen vorbei“ fängt `TestZahlDerSpeicherschwerenWirdNichtAbgeleitet` 10; von den übrigen vier sind drei mit der ganzen Test-Suite des Moduls grün (Nachbau; die zwei Hälften der Fallliste zugleich; ein zweiter `run` neben dem ersten), eine ist rot allein über `TestJederFallHatEigenesTmpdir`, das Verzeichnisse zählt und nicht, was zugleich läuft (dieselbe Fallliste zweimal zugleich). Grund: der Fänger liest Namen, und einen Fall auszuführen verlangt keinen bestimmten Namen; Folge: mehr als zwei Läufe von `lint.sh` zugleich, sichtbar nur im Speicher. (3) Die abgelaufene Frist eines Falls fährt kein Test (Z4, derselbe Rückweg wie rot). (4) Z8 hat keinen Test; es belegt allein die Messung (unten, *Messung zu Z8*). (5) Eine Zeitgrenze, die ein gestartetes Programm selbst setzt (Programm, Argumente, Umgebung, Skripte), liest der Fänger zu Z7 nicht; von 21 Mutationen „weitere Frist oder Zeitgrenze“ fängt er 17, von den übrigen vier fangen drei Tests, die Programm oder Umgebung eines Falls festhalten (`timeout` vor `lint.sh`, um das Gate in `fuehreFall`, `GOFLAGS=-timeout`), und eine ist grün (`timeout` vor dem Bau). Grund: Programm und Argumente sind Eingaben der Fälle, die Menge ist unbeschränkt; Folge: ein Fall ist nach der kürzeren Grenze rot.

**Messung zu Z8** (2026-11-29, Messender der Orchestrator, eingetragen vom Architect): grün, 236 Fälle, gültig, 215 s; Zahlen, Speicher und Ausgang stehen allein in `SPEC-102` *Zeitbudget* (Messung vom 2026-11-29 und *Eichung*). Abweichend vom *Ablauf des Laufs* oben: kein eigener Lauf im Slice-Worktree, sondern der eine Lauf des Integrationsschritts auf `main` `37a793e0`, der auch den Stempel geschrieben hat (`d5b7dae7`); Wanduhr aus `date +%s` statt `time` (Folge und Schranken im Eintrag). Die Protokolle liegen im Scratchpad der Sitzung und sind nicht versioniert.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`open` → `next` → `in-progress`): `slice-gegenproben-zeitbudget` liegt in `done/` und in `main`; die *Begrenzung* steht in `SPEC-102` und Tabelle (§3) und Raster (§6) liegen vor (Architect, 2026-11-29); kein anderer Slice der Gate-Kette liegt in `in-progress/` (Nr. 7 der Übergangsregeln). Der Slice ist vorgezogen (§1, *Vorziehen und Begrenzung*; Drift-Log der Roadmap, 2026-11-29): die Position 17 (nach [slice-groessenmarke-blockpfad](../open/slice-groessenmarke-blockpfad.md)) gilt nicht; er läuft nach `slice-ci-github-actions` und vor `slice-race-laufzeit`, und die Fallzahl seines Laufs ist die ohne die Fälle von `slice-groessenmarke-blockpfad`. Der Termin des ruhigen Hosts (`SPEC-102` *Zeitbudget* Nr. 7) ist kein Kalendertag: er ist erreicht, wenn die zwei Bedingungen aus §1 *Voraussetzung* gelten und kein anderer schwerer Lauf auf dem Host läuft.

**Größenmarke** (`SPEC-128` Nr. 1, `AGENTS.md` §3.14; Planner beim Start, vor dem ersten Code-Commit; Teil des Architect `pfad`, `produktcode`, `fakes` unverändert): acht Zeilen der Tabelle (Z1 bis Z8), *a* = 5 (Z2 bis Z6), *b* = 3 (Z1, Z7, Z8), *f* = 0, *p* = 30: *S* = 85·5 + 80·3 + 30 = 695, Marke **1000**, keine Schnittfrage; ein Schnitt beim Handoff ist nicht benannt. Geltungsgrenze (Nr. 2): sechs der acht Zeilen tragen einen Test mit Code. Metrik: Summe aus Einfügungen und Löschungen von `git diff --numstat <Basis>..<letzter Commit des Slice>` über den Pfad des Blocks, Tests eingeschlossen. `basis` ist der letzte Commit von `main` vor dem Commit des Blocks.

**Rückführungen — vorab benannt:**

- `in-progress` → `next` (zu groß): gilt nicht: ein Mechanismus in einem Programm, *S* weit unter der Schnittgrenze; eine Messung über der Marke ist ein Eintrag mit Grund (`SPEC-128` Nr. 5), und eine Änderung außerhalb von `tools/gegenproben` wäre ein Befund an den Planner (§1).
- `in-progress` → `open` (blockiert): der Host liefert keinen Lauf (weniger als 10 GB verfügbar, dauerhaft fremde Last, Abbruch durch die Umgebung wegen Speicher trotz Begrenzung); die Begrenzung samt Tests bleibt, der Befund geht mit den Speicherwerten an den Planner.
- Ein grüner, aber ungültiger Lauf führt nicht zurück; was dann gilt, steht in §6 (*Grün, aber ungültig*).

## 5. Closure-Trigger

DoD vollständig, Review und Verifikation bestanden, `make gates` grün im Hauptbaum, Closure-Notiz in §7 mit Lerneintrag (der gemessene Wert und sein Ausgang nach Nr. 5; bei Bruch die benannte Folge, bei Bestehen die Aussage, dass 120 s tragen).

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst.

- Der Host liefert keinen gültigen Lauf wegen fremder Last oder fehlenden Speichers (ein Host, auf dem auch andere Sitzungen laufen; beim Start rund 15 GB verfügbar und rund 11 GB Swap belegt, Lesung des Planners am 2026-11-29) — **Ausgang:** entfallen: ein gültiger Lauf liegt vor (2026-11-29, `SPEC-102` *Eichung*), mit Fremdlast von 9,43 zu Beginn; die Folge der Dauerlast ohne gültigen Lauf aus `slice-gegenproben-zeitbudget` ist damit nicht eingetreten.
- Die Lesung am Ende enthält die Last des Laufs selbst und kann auf ruhigem Host die Kernzahl erreichen — **Ausgang:** weiter offen, Register `BEO-REPO/gegenproben-erzeugen-die-last-selbst`. Ohne Begrenzung war der Eichlauf vom 2026-11-18 rot allein durch `lint/*` mit `Zeit überschritten` (Last am Ende 273,6; Evidence `slice-gegenproben-eichung` dort); mit der Begrenzung ist der Lauf vom 2026-11-29 grün, die Lesung am Ende 18,49 bei 20 Kernen (ein Lauf, Abstand 1,5). Die Frist wird nicht angehoben.
- `build/ohne-trimpath` ist auch bei gültiger Last rot — **Ausgang:** entfallen: im gültigen Lauf vom 2026-11-29 grün. Die Ursache des Rot bei Last 175 bis 222 bleibt unbelegt; sie ist ein akzeptiertes Negativ (Architect): gesehen ist das Rot allein in einem ungültigen Lauf ohne Begrenzung, bei Last 10 war der Fall zweimal grün, und eine Nachstellung verlangte die Überlast, die die Begrenzung abbaut; Folge: die Ursache ist unbekannt, und ein erneutes Rot wäre von vorn zu untersuchen.
- Der Lauf liegt über 120 s bei gültiger Last — **Ausgang:** weiter offen, Register `BEO-REPO/soll-der-gegenproben-nicht-gehalten`. Gemessen sind 215 s am 2026-11-29 (`SPEC-102` *Eichung*, Nr. 5 b), der erste von drei gültigen Läufen für den Re-Evaluierungs-Trigger von [ADR-0013](../../adr/0013-zeitbudget-der-gegenproben-als-soll-mit-messvorschrift.md). Soll, Frist und Zahl der Begrenzung bleiben; ein grüner Lauf über 120 s bleibt grün und schreibt den Stempel. Die Adresse steht im nächsten Punkt.
- Befund an den Planner (`SPEC-102` Nr. 5 b): der Bruch des Soll braucht eine Adresse über diesen Slice hinaus. Vorschlag des Architect, ohne neues Dokument: (a) jeder Lauf von `make gegenproben` im Integrationsschritt wird nach `SPEC-102` Nr. 6 gemessen und eingetragen, so entstehen der zweite und dritte Lauf von selbst; (b) wer vorher kürzen will, prüft den Export des Images (62,4 s von 215 s): der Name `odata-recorder:gegenproben` steht allein in `harness/mk/gegenproben.mk`, und ein Bau ohne Ausgabe (`--output type=cacheonly`) wäre keine Lockerung. Beides ist nicht gemessen, und (b) allein reicht nicht (rechnerisch bleiben ohne den Export rund 150 s). Die *Empfehlung* in [ADR-0013](../../adr/0013-zeitbudget-der-gegenproben-als-soll-mit-messvorschrift.md) liest sich, als trüge die Eichung allein eine neue ADR; ihr Re-Evaluierungs-Trigger und `SPEC-102` Nr. 5 b verlangen drei Läufe, und danach richtet sich der Vertrag — **Ausgang:** entfallen: die Adresse ist vergeben (Planner, 2026-11-29, nach [ADR-0013](../../adr/0013-zeitbudget-der-gegenproben-als-soll-mit-messvorschrift.md)). (a) ist angenommen: jeder Lauf des Integrationsschritts, der die Stufe fährt, wird gemessen und eingetragen (Nr. 5 der [Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln)); ohne diese Messung zählt niemand bis drei. (b) wird jetzt nicht geschnitten; der Vorschlag steht in `BEO-REPO/soll-der-gegenproben-nicht-gehalten` als Eingabe für die ADR beim dritten Lauf.
- Auch mit der Begrenzung endet der Lauf mit einer Last über der Kernzahl, weil jeder der zwei Läufe von `golangci-lint` alle Kerne nutzt (im Container Load Average bis 59, Quote von 8 Kernen); ein gültiger Lauf, den DoD Punkt 2 verlangt, ist dann nicht erreichbar — **Ausgang:** entfallen: die Lesung am Ende war 18,49 bei 20 Kernen (ein Lauf, Abstand 1,5); *Grün, aber ungültig* (unten) ist nicht eingetreten.
- Die Zahl zwei reicht auf diesem Host nicht (weniger als rund 8 GB verfügbar: zwei kalte Läufe 5,3 GiB, dazu Bauten und übrige Fälle) — **Ausgang:** entfallen: der Lauf vom 2026-11-29 begann mit 10 GiB verfügbar und fiel nicht unter 9,0 GiB (`SPEC-102`, Messung vom 2026-11-29). Die Startbedingung von 10 GB (§1) hält den Abstand; bricht ein Lauf trotzdem, gilt `SPEC-102` *Begrenzung* Nr. 7.
- Ein neuer Fall, der den Quellbaum auf anderem Weg übersetzt als `lint.sh` oder ein Bau, läuft unbegrenzt — **Ausgang:** entfallen als Risiko dieses Slice: es ist eine benannte Grenze des Vertrags (`SPEC-102` *Begrenzung* Nr. 1 und *Grenze*), akzeptiertes Negativ des Architect: die Klasse hängt an Gate und Bau, weil ein Merkmal am Fall von Hand vergessen würde wie die Klasse selbst; ungefangen ist jede künftige Art; Folge: höherer Speicher, kein falsches Grün; Reviewer prüft neue Arten von Fällen gegen `SPEC-102` *Begrenzung* Nr. 1.
- Z7 ist abweichend vom Plan des Architect nicht allein Negativ: der Implementer hat vor dem Negativ den Quelltext-Fänger `TestNurDerProzessHatEineFrist` gebaut (§3, Zeile Z7); DoD Punkt 1 nennt Z7 als Negativ, und für das Verhalten bleibt es eines. Die Fänger zu Z2 und Z7 halten `starte`, `starteStroeme`, `speicherschwer` und den Schluss von `fahre` wortgleich fest (Review F-1, F-2): jede Änderung dort, auch eine zulässige, ist rot, bis die Fassung im Test nachgezogen ist; Grund: eine Liste verbotener Bezeichner deckt die Klasse „jede weitere Frist, jedes Warten, jede Ableitung“ nicht. Dasselbe gilt für die Schreibform der Konstanten `schwerePlaetze` und `fallFrist` und für den einen Aufruf von `fuehreFall` (Auflage A1 der Verifikation) — **Ausgang:** entfallen: der Verifier hat die Fänger gegen Nr. 2 und Nr. 6 gelesen, kein Einspruch, der Architect wird dafür nicht gebraucht (`2026-11-29-slice-gegenproben-eichung-verifikation`); was außerhalb des festgehaltenen Texts ungefangen bleibt, steht in §3, *Akzeptierte Negative* 2 und 5.
- Die Aufzählung in `SPEC-102` *Begrenzung* Nr. 1 führt die Fälle von `a-check` auf der Kopie nicht, obwohl sie den Quellbaum des Produkts lesen und der Schlusssatz jeden neuen Fall, der ihn auf anderem Weg analysiert, in die Klasse stellt; die *Messwerte* führen `a-check` nicht, ein Versagen ist nicht abgeleitet (Review F-4) — **Ausgang:** entfallen: entschieden vom Architect (2026-11-29): `a-check` bleibt außerhalb der Klasse, weil es Importe als Text liest und nichts übersetzt (`SPEC-039`); `SPEC-102` *Begrenzung* Nr. 1 sagt das samt ungemessenem Speicherbedarf als Negativ und engt den Schlusssatz auf Übersetzen und Analyse mit Typen ein. Code und Zahl bleiben.
- Der Absatz *Grenze* von `SPEC-102` nennt zur Frist vier Tests und zur *Begrenzung* weder `begrenzung_test.go` noch die ungefangenen Klassen (§3, *Akzeptierte Negative*); der Implementer ändert dort allein *Stand* — **Ausgang:** entfallen: vom Architect nachgetragen (2026-11-29), samt der Berichtigung des Satzes *Ungeprüft* zur Frist, den `TestNurDerProzessHatEineFrist` überholt hat (offen bleibt dort `os.StartProcess`, 1 Weg, aus dem Quelltext des Fängers gelesen, nicht als Mutation gefahren).
- Roadmap, [welle-betrieb](../welle-betrieb.md) und Register nennen den Abbruch vom 2026-11-28 und die Entscheidung vom 2026-11-29 nicht — **Ausgang:** entfallen: der Planner hat sie beim Start nachgetragen (Drift-Log 2026-11-29, [welle-betrieb](../welle-betrieb.md) §4, `BEO-REPO/gegenproben-erzeugen-die-last-selbst`, Evidence `slice-test-flackern`).
- Die Liste *Entscheidungen des Users, die an keinem Slice hängen* (unten) liegt allein in diesem Plan; mit dem Move nach `done/` verlöre sie ihre Adresse (`AGENTS.md` §3.13) — **Ausgang:** entfallen: die noch offenen Punkte stehen mit der Closure in [Offene Entscheidungen](../offene-entscheidungen.md).
- `SPEC-102` *Eingaben* nennt `tools/katalog` nicht, `tools/harness/gegenproben-eingabe.sh` führt es (Nebenbefund der Verifikation, nicht vom Diff dieses Slice berührt) — **Ausgang:** eingetreten; Folge-Slice [slice-race-laufzeit](../in-progress/slice-race-laufzeit.md), der die Sendung in §1 führt; geschrieben wird der Satz vom Architect.

**Grün, aber ungültig** (Planner, 2026-11-29; der Lauf ist grün, eine Lesung liegt über der Kernzahl; der Fall ist nicht eingetreten, der Lauf war gültig). Es gilt der Vertrag, nichts wird dafür gelockert:

- Der Lauf bleibt grün und wird nicht wiederholt, um eine Zahl zu bekommen (`SPEC-102` *Zeitbudget* Nr. 4 und 5 d). Der Stempel wird geschrieben und vom Integrationsschritt committet (DoD Punkt 3); [welle-betrieb](../welle-betrieb.md) §3 verlangt einen grünen Lauf, nicht einen gültigen.
- Seine Zeit wertet niemand: kein Absatz *Eichung*, keine Aussage über das Soll, kein Trigger von [ADR-0013](../../adr/0013-zeitbudget-der-gegenproben-als-soll-mit-messvorschrift.md). In der Reihe steht er höchstens mit beiden Lesungen und dem Wort *ungültig*, samt Speicher.
- DoD Punkt 2 ist damit **nicht** erfüllt, und der Slice geht nicht nach `done/`. Mit ihm warten [slice-race-laufzeit](../in-progress/slice-race-laufzeit.md) und die Gate-Kette.
- Lief er bei ruhigem Host (Voraussetzung aus §1 erfüllt, kein anderer schwerer Lauf), ist das der Befund nach `SPEC-102` *Zeitbudget* Nr. 7: die Grenze am Ende wird mit dieser Messung neu gesetzt (Änderung von Nr. 3 durch den Architect, im selben Slice; [ADR-0013](../../adr/0013-zeitbudget-der-gegenproben-als-soll-mit-messvorschrift.md) legt die Lastgrenze in den Vertrag), danach wird DoD Punkt 2 gegen die neue Vorschrift gelesen. Der Implementer ändert Nr. 3 nicht selbst.
- Eine Entscheidung des Users braucht es, wenn der Architect aus einer Messung keine Grenze bilden kann oder DoD Punkt 2 stattdessen geändert werden soll. Empfehlung des Planners für diesen Fall: der Slice schließt mit Begrenzung, grünem Lauf, Stempel und der als *ungültig* eingetragenen Messung, und die Eichung wird ein eigener Slice ohne Platz in der Kette; Soll, Frist und die Zahl der Begrenzung bleiben, und dass 120 s tragen, wird nicht behauptet. Ohne die Antwort ändert der Planner DoD Punkt 2 nicht.

**Bestätigter Entscheidungs-Bezug** (Architect, 2026-11-29): [ADR-0005](../../adr/0005-gegenproben-ausserhalb-der-gate-kette.md) und [ADR-0013](../../adr/0013-zeitbudget-der-gegenproben-als-soll-mit-messvorschrift.md) gelten; keine Folge-ADR. Keine von beiden entscheidet die Parallelität (der Satz im Kontext der zweiten, die Fälle liefen bis zur Kernzahl nebenläufig, beschreibt den Stand beim Entscheiden); die Begrenzung hebt weder Frist noch Soll und streicht keinen Fall (`AGENTS.md` §3.6), die Einzelregeln stehen in `SPEC-102` (`AGENTS.md` §3.8). Nach der Messung (2026-11-29) gelten beide weiter, keine Folge-ADR: der Trigger der zweiten steht bei einem von drei Läufen. Fest statt abgeleitet: eine Ableitung aus freiem Speicher brächte Randformen (nicht lesbar, Grenze des Containers, Schwankung zwischen zwei Läufen) und eine Zahl, die kein Test gegen den Host halten kann.

**Raster *Operation × Argumentart*** (`AGENTS.md` §3.16; Architect, 2026-11-29; *B n* ist `SPEC-102` *Begrenzung* Nr. n):

| Operation | fehlender Wert | leerer Wert | unbekannter oder fremder Wert | Abbruch | Wiederholung |
|---|---|---|---|---|---|
| Fall einteilen | Fall ohne Bau und mit anderem Gate: nicht speicherschwer (B 1) | gilt nicht: ein Gate ist immer gesetzt (Wert 0 ist `a-check`, nicht speicherschwer, B 1) | neue Art, die den Quellbaum übersetzt: B 1 (Nachzug; Negativ oben) | gilt nicht: reine Funktion des Falls | gilt nicht: reine Funktion des Falls |
| Platz belegen | ohne speicherschweren Fall wirkt nichts (B 7) | gilt nicht: eine leere Fallliste belegt nichts, kein Platz wird verlangt (B 7) | gilt nicht: die Zahl kommt von keinem Aufrufer (B 2); ein Kern: B 3 | Abbruch des Builds verwirft den Container (B 7) | zweiter speicherschwerer wartet, ohne Gesamtplatz und ohne Frist (B 2, B 4, B 6) |
| Platz halten und freigeben | Fall ohne Bau hält allein um Gate und Nachprüfung (B 5) | gilt nicht: kein Wert | Prozess vom Kernel beendet: Fall rot, Platz frei (B 5, B 7) | gescheiterter Bau, rot, abgelaufene Frist: frei (B 5); Abbruch des Builds: B 7 | gilt nicht: ein Fall läuft in einem Lauf einmal (doppelter Name ist ein Fehler vor jedem Fall, bestehend) |
| Lauf fahren (`make gegenproben`) | keine Option für die Zahl (B 2) | gilt nicht: keine Option | Abbruch der Umgebung wegen Speicher: Befund (B 7) | `SPEC-102` *Zeitbudget* Nr. 5 | `SPEC-102` *Zeitbudget* Nr. 4 |

*Zusatz nach Modus:* gilt nicht, die Begrenzung kennt keinen Modus und meldet keinen Verstoß.

**Entscheidungen des Users, die an keinem Slice hängen** (gesammelt am Ende der Sitzung der Linie C, 2026-11-18; Stand von damals). **Diese Liste ist keine Adresse mehr:** die offenen Punkte stehen seit der Closure in [Offene Entscheidungen](../offene-entscheidungen.md). Nicht übernommen, weil erledigt: `close-welle` (gestrichen), [ADR-0009](../../adr/0009-groessenmarke-als-gate-mit-messung-durch-den-host.md) (angenommen) und die zwei Regeln an der 3×-Schwelle, (a) und (b) (verkörpert durch `slice-regeln-verkoerpern`, Stand in ihrer `state.md`); (c) lebt als Frage nach dem Konsumenten von E4 weiter.

- Das Verhältnis von `SPEC-102` *Zeitbudget* Nr. 4 und 5 d zu [ADR-0013](../../adr/0013-zeitbudget-der-gegenproben-als-soll-mit-messvorschrift.md): Ein grüner ungültiger Lauf wird nicht wiederholt und schreibt den Stempel (Schärfung in `SPEC-102`); der Entscheidungssatz der ADR sagt allgemein, ein ungültiger Lauf werde wiederholt. Bestätigen oder eine neue ADR mit `Supersedes`.
- Der Pfad der Sperre in Nr. 1 der Übergangsregeln (`/tmp/odata-recorder-heavy.lock`) gegen `.wt/heavy.lock` im Arbeitsverzeichnis, und die Folge daraus: Jede Maschine läuft in einem eigenen Container mit eigenem Dateisystem, eine Datei verbindet sie nicht; zwischen Maschinen gilt nur die Absprache im Topic, Host-Last und Docker-Daemon sind geteilt (für diesen Slice entschieden am 2026-11-29: ein Host, die Sperre unter `/tmp`, §1 *Voraussetzung*). Dazu der Pfad der Arbeitsbäume in Nr. 3 (`/Development/odata-recorder-wt-<kurzname>` gegen `.wt/<kurzname>` im Arbeitsverzeichnis, wie der Betrieb es nutzt).
- `/.wt/` in einer versionierten `.gitignore`: Heute steht der Ausschluss nur in der lokalen `.git/info/exclude` jedes Klons (die Bedingung „kein Pfad unter `.wt/` ist getrackt“ aus `SPEC-212` Nr. 6 a hängt daran).
- Herkunfts-Anker `· seit slice-gates-ohne-worktrees` in den Kommentarzeilen zu `exclude` in `.a-check.yml` und zu `scan.ignore` in `.d-check.yml`: Ohne ihn hat der Register-Stand „verkörpert“ von `BEO-REPO/worktrees-im-arbeitsverzeichnis-vom-gate-mitgescannt` keinen Anker im Ziel; beide Dateien sind Eingabe der Gegenproben-Prüfsumme.
- `.claude/commands/close-welle.md`, Schritt 1, Absatz *Pflichtlauf neben der Gate-Kette* — erledigt: vom User gestrichen (2026-11-28, `03430518`).
- Zwei Regeln an der 3×-Schwelle (`BEO-REPO/laufzeitmessung-widerspricht-sich-unter-last`, `BEO-REPO/ein-negativ-benennt-die-ungefangene-klasse-zu-eng`), Vorschläge zur Verkörperung, jeweils mit Anker `seit slice-gegenproben-zeitbudget`: (a) in `AGENTS.md` §3.15 nach „Jedes akzeptierte Negativ nennt Grund und Folge“: „Ein Negativ, dessen Grund eine Laufzeit ist („ein Lauf bis zur Frist dauert N s“), gilt nur für einen Fänger, der den Lauf abwartet. Vor dem Negativ sucht der Plan einen Fänger über Quelltext oder Fake (Haltepunkt am Argument, §3.10) und führt jedes Element der Menge, auch die Gate-Seite neben der Bau-Seite.“ (b) eine Regel zur Laufzeitmessung (nach §3.10): „Eine Laufzeit steht nur mit Last (1 Minute) zu Beginn und am Ende und mit `nproc --all`. Eine Zahl, deren beide Lesungen nicht unter der Kernzahl liegen, belegt weder Gewinn noch Bruch. Ein Rot unter Last wird auf ruhigem Host wiederholt, bevor es ein Befund ist.“ (c) im Reviewer-Skill eine MEDIUM-Zeile: „Akzeptiertes Negativ, dessen Grund (Laufzeit, Prozess) für einen Quelltext- oder Fake-Fänger nicht gilt, oder das nur ein Element einer Menge nennt (Bau ohne Gate).“ Beachte (b): Der Eichlauf vom 2026-11-18 zeigt, dass „auf ruhigem Host wiederholen“ für `make gegenproben` nicht trägt, weil der Lauf die Last selbst erzeugt; (b) braucht diese Ausnahme, bevor sie verkörpert wird.
- [ADR-0009](../../adr/0009-groessenmarke-als-gate-mit-messung-durch-den-host.md) (Größenmarke als Gate, schärft `SPEC-128`) ist entschieden: `Accepted` (Entscheidung des Users vom 2026-11-28; Geber `slice-groessenformel-neu`, §6 dort).
- Der Wortlaut der Regel E4 (Negativ mit Klasse und Maß, `AGENTS.md` §3.15) und ein Konsument für Klasse und Maß im Reviewer-Skill und in Schritt 14 von `implement-slice.md` (V-2): Einspruch zum Wortlaut oder Auftrag an den Architect (Geber `slice-regeln-verkoerpern`, §6 dort).
- Der Nachzug von `SPEC-214` und ein `timeout` des Hooks in `.claude/settings.json` (Geber `slice-guard-schreibwege`, §7 dort, *Entscheidungen beim User*).
- Der ADR-Entwurf zu eingecheckten Gate-Stempeln liegt als [ADR-0030](../../adr/0030-eingecheckte-gate-staempel-mit-voller-gegenprobe.md) `Proposed` im Repo, mit den sieben offenen Fragen; ein Slice dazu ist nicht gestartet und wartet auf die Entscheidung zu den Gegenproben (beide halten die Gate-Kette).

## 7. Closure-Notiz

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Das Beobachtungs-Register · `grundlagen-traceability.md` §Herkunfts-Anker für Steering-Loop-Regeln.

Beim Anlegen entstanden aus der Closure von `slice-gegenproben-zeitbudget` (2026-11-18); *Begrenzung*, Tabelle und Raster vom Architect (2026-11-29).

**Closure** (Planner, 2026-11-29; Zweig `slice-gegenproben-eichung`, Stand vor der Closure `dce4c397`; der Code liegt als `37a793e0` auf `main`, der Stempel als `d5b7dae7`). Register, Roadmap, Welle-Pläne, Beleg-Stand, die Sendung an [slice-race-laufzeit](../in-progress/slice-race-laufzeit.md) und Nr. 5 der Übergangsregeln sind abweichend von deren Nr. 4 mit dieser Closure im Zweig geschrieben (Auftrag an den Planner über den Orchestrator).

**Was geliefert ist** (`LH-QA-06`, [ADR-0013](../../adr/0013-zeitbudget-der-gegenproben-als-soll-mit-messvorschrift.md)): die Begrenzung auf zwei speicherschwere Fälle zugleich in `tools/gegenproben` mit ihren Tests (`SPEC-102` *Begrenzung*); der erste gültige Lauf von `make gegenproben` als Eichung (236 Fälle, 0 rot, 215 s, Last 9,43 vor und 18,49 nach dem Lauf bei 20 Kernen, `MemAvailable` mindestens rund 9,0 GiB; Messender der Orchestrator, Zahlen in `SPEC-102`) und der Stempel zu diesem Lauf. Die Fälle 205 bis 216 und `build/ohne-trimpath` sind darin grün. Kein Produktcode, keine Frist, kein Soll geändert.

**Das Soll von 120 s hält nicht** (§5 verlangt bei Bruch die benannte Folge): 215 s, mindestens 210 s (die Wanduhr stammt aus zwei Lesungen von `date +%s`, nicht aus `time`). Es ist der erste von drei gültigen Läufen für den Re-Evaluierungs-Trigger; er ist nicht ausgelöst, Soll, Frist und die Zahl zwei bleiben. Folge: jeder Lauf des Integrationsschritts wird gemessen (Nr. 5 der [Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln)); beim dritten gültigen Lauf über 120 s geht eine neue ADR an den Architect. Welchen Anteil die Begrenzung an der Zeit hat, ist nicht gemessen; Gewinn oder Verlust wird nicht behauptet.

**Review und Verifikation** liefen je einmal, beide vor dem vollen Lauf und beide allein zu DoD-Punkt 1: `2026-11-29-slice-gegenproben-eichung-review` (0 HIGH, 2 MEDIUM, 1 LOW, 1 INFO) und `2026-11-29-slice-gegenproben-eichung-verifikation` (bestanden mit Auflagen: A1 MEDIUM, A2 LOW). F-1 bis F-3 sind in der Fix-Runde bearbeitet (`476926bd`), F-4 hat der Architect entschieden (`dce4c397`).

**Nicht erneut geprüft:**

- **A1 und A2** (`fa23c29f`: Fänger gegen die Deklarationsform von `schwerePlaetze` und `fallFrist` und den einen Aufruf von `fuehreFall`, Negativ (2) in §3). Weder Reviewer noch Verifier haben den Stand gesehen; die Mutationstabelle in §3 ist die Angabe des Implementers.
- **Die Messeintragung** (`dce4c397`: Messreihe, *Eichung* und die Änderungen an *Begrenzung* Nr. 1 und *Grenze* in `SPEC-102`, `SPEC-217` Nr. 10 a, die Ausgänge in §6). Keine Rolle außer dem Architect hat sie geprüft; DoD Punkt 5 verlangte das Nachlesen und ist darin nicht erfüllt. Der Planner hat allein gelesen, dass Fallzahl, Wanduhr, Last und Speicher dort zur Nachricht von `d5b7dae7` passen; die Protokolle des Laufs sind nicht versioniert.

**Abweichungen vom Plan:** kein eigener Lauf im Slice-Worktree, Z8 belegt allein der Lauf des Integrationsschritts (§3, *Messung zu Z8*); Z7 trägt Fänger und Negativ statt allein Negativ (§6, ohne Einspruch der Verifikation).

**Gate:** `make gates` ist am Zweig über dem Inhalt von `fa23c29f` grün: der Gate-Nachweis des Worktrees (`gates-passed.diffsha` `8d40efea…`) gleicht dem Inhalts-Hash dieses Commits, vom Planner nachgerechnet. Die Cache-Stufen dieses Laufs liegen dem Planner nicht vor; genannt sind sie für den Lauf auf `476926bd` (Verifikationsbericht: `deps` und `groessenmarke` aus dem Cache, `test` und `race` frisch). Die Tests von `tools/gegenproben` fährt `make gates` nicht; sie liefen in der Stufe `gegenproben` des Laufs auf `37a793e0`. **Der Beleg von `make gates` am gemergten Stand fehlt bei der Closure** (er läuft auf `main`) und folgt im Integrationsschritt. Planner bei der Closure: `make docs-check`, `make zeichen-check`, `make groessenmarke`; kein `make gates`, kein `make gegenproben`.

**Größe** (`SPEC-128`): 880 Zeilen (`git diff --numstat 63460a8b..fa23c29f` über `tools/gegenproben`: `begrenzung_test.go` 852, `main.go` 25 und 3) bei Marke 1000; kein Eintrag. `make groessenmarke` vor dem Move: `Messpunkt slice-gegenproben-eichung.md: zeilen=8 nebenlaeufig=5 fakes=0 produktcode=30 schaetzung=695 marke=1000 messung=880`.

**Finding-Klassen:** Quelltext-Fänger schmaler als seine Zusage · Negativ benennt die ungefangene Klasse zu eng · Test eines Werkzeugs verlängert den gemessenen Lauf unbenannt · Klassendefinition und Aufzählung nicht deckungsgleich (Review); in der Verifikation: der Fix deckt die genannten Mutationen, nicht die Klasse.

**Steering-Loop-Einträge:**

1. **Geschärfte Regel.** Ein Soll ohne Gate braucht jemanden, der misst: jeder Lauf von `make gegenproben` im Integrationsschritt, der die Stufe fährt, wird gemessen und eingetragen (Nr. 5 der Übergangsregeln). Die Regel folgt aus [ADR-0013](../../adr/0013-zeitbudget-der-gegenproben-als-soll-mit-messvorschrift.md), nicht aus der 3×-Schwelle; ein Zielort-Feld mit Anker entsteht nicht.
2. **Neuer Sensor.** `tools/gegenproben/begrenzung_test.go` wird rot, wenn die Klasse, die Zahl, die Freigabe oder die Reihenfolge der Plätze bricht, und liest Zahl und Frist gegen den festgehaltenen Quelltext. Grenzen: §3, *Akzeptierte Negative*, und `SPEC-102` *Grenze*. Der Sensor läuft in der Stufe `gegenproben`, nicht in `make gates`.
3. **Ein Fänger über festgehaltenen Text sieht nichts neben dem Text.** Rümpfe festzuhalten ließ sechs Mutationen an der Deklaration der Werte und am Weg um die Plätze grün (Verifikation, W1, W1b, V1, V1b, V2, V2b). Die Regel steht (`AGENTS.md` §3.17); gezählt in `BEO-REPO/fix-deckt-die-genannte-mutation-nicht-die-klasse`.
4. **Benannte Spec-Lücke** (`LH-QA-06`): `SPEC-102` *Eingaben* nennt `tools/katalog` nicht, die Prüfsumme führt es; Adresse [slice-race-laufzeit](../in-progress/slice-race-laufzeit.md) §1.

**Register** (Evidenz `slice-gegenproben-eichung` mit dem Closure-Commit, kein Zähler gesetzt):

- `BEO-REPO/gegenproben-erzeugen-die-last-selbst`: Stand auf *geliefert* fortgeschrieben; kein neuer Beleg, die Datei dieses Vorgangs liegt schon (Eichlauf 2026-11-18).
- `BEO-REPO/laufzeitmessung-widerspricht-sich-unter-last`: kein neues Auftreten (ein Lauf, kein Vergleich); Stand unverändert.
- Neu: `BEO-REPO/soll-der-gegenproben-nicht-gehalten` (ein Beleg, offen).
- Weitere Belege: `BEO-REPO/fix-deckt-die-genannte-mutation-nicht-die-klasse`, `BEO-REPO/ein-negativ-benennt-die-ungefangene-klasse-zu-eng`, `BEO-REPO/kommentar-nennt-mehr-elemente-als-der-test-prueft`, `BEO-REPO/risiko-ausgang-ausserhalb-der-drei-werte` (§6 führte *akzeptiertes Negativ* als Ausgang). Der letzte erreicht damit 3×; den Ausgang weist die nächste Welle-Closure zu ([welle-betrieb](../welle-betrieb.md) §7).

**Drei Paarungen:** Anker (kein Eintrag trägt ein Zielort-Feld) · Folge-Slice ([slice-race-laufzeit](../in-progress/slice-race-laufzeit.md) liegt in `open/` und führt die Sendung) · Register (die genannten Verzeichnisse bestehen und tragen ein nicht leeres `evidence/`). Der Slice ist wellenlos; die nächste Welle-Closure prüft erneut.

**Was damit erfüllt ist:** das Kriterium „`make gegenproben` ist grün“ von [welle-betrieb](../welle-betrieb.md) §3 und [welle-admin-api](../welle-admin-api.md) §3 für den Stand von `37a793e0`, solange sich keine Eingabe der Prüfsumme ändert; Start-Bedingung 3 von [slice-race-laufzeit](../in-progress/slice-race-laufzeit.md), sobald diese Closure in `main` liegt.

**Offen für den Integrationsschritt:** Merge nach `main` (allein Dokumente; der Stempel bleibt gültig), das Ergebnis des laufenden `make gates` auf `main` hier nicht vorweggenommen; ist es rot, ist das ein Befund mit Carveout oder Folge-Slice.

**Gegenlesen** (`AGENTS.md` §3.18): Plan, Welle-Pläne, Roadmap und Register-Dateien sind mit dem Edit- und Write-Werkzeug geschrieben; Rohbytes deckt `make zeichen-check`.

## 8. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung.

**Vorgelagert — Sub-Area-Wahl prüfen:** eine Sub-Area, `*` (Kürzel `REPO`); alle berührten Sub-Areas GF.

**Vorgelagert — offene Beobachtungen sichten** (Planner, 2026-11-29; Zähler: Dateien unter `evidence/`):

- `gegenproben-erzeugen-die-last-selbst` (3×): Ausgang *geplant* in diesem Slice; §6 führt Speicher, Lauf über 120 s und Last am Ende als Risiken.
- `laufzeitmessung-widerspricht-sich-unter-last` (3×, verkörpert in `AGENTS.md` §3.10): jede Laufzeit steht mit Last und Messendem; die Eichung ist ein Lauf, kein Vergleich, und nennt keinen Gewinn oder Verlust.
- `stempel-gehoert-zu-keinem-committeten-stand` (4×, verkörpert): der Stempel gehört dem Integrationsschritt, nach dem letzten Eingabe-Commit (DoD Punkt 3).
- `nebenlaeufiger-lauf-nur-im-glueck-gruen` (verkörpert in `AGENTS.md` §3.10): `tools/gegenproben` ist ein Modul unter `tools/`, `make test-race` sieht es nicht; Z2 bis Z6 brauchen Fänger, die die Wirkung zählen, mit Rate über Wiederholungen.
- `gegenprobe-haengt-an-der-laufzeit-des-produkts` (geplant in `slice-coverage-gate`): die Zeit des Laufs wächst mit dem Quellbaum, den `lint/*` und die Bauten übersetzen; die Messung nennt den Stand.
