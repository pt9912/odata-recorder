# Slice slice-gegenproben-eichung: Der erste gültige Lauf von `make gegenproben` auf ruhigem Host

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** ohne Welle — kein Produkt-Slice und keine Closure-Bedingung, die von der DoD verschieden wäre (Baseline-Regelwerk `modul-06-roadmap.md` §Wann Arbeit eine Welle braucht). Linie C der [Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln): berührt `harness/vertraege/SPEC-102-gegenproben.md` und den Stempel `harness/gegenproben.stempel`, Nr. 7 (ein Besitzer der Gate-Kette zugleich).

**Bezug:** `LH-QA-06` (Reproduzierbarkeit der Prüfläufe; das Lastenheft führt keine Anforderung an die Laufzeit der Gegenproben, der Bezug ist der nächste, den es gibt), [ADR-0013](../../adr/0013-zeitbudget-der-gegenproben-als-soll-mit-messvorschrift.md) (Eichung als Folgepflicht, Re-Evaluierungs-Trigger), [ADR-0005](../../adr/0005-gegenproben-ausserhalb-der-gate-kette.md) (Gegenproben außerhalb der Kette, Stempel), Register `BEO-REPO/laufzeitmessung-widerspricht-sich-unter-last`.

**Berührte Spec-Stellen:** `SPEC-102` (*Begrenzung* Nr. 1 bis 7 mit Messwerten und Messvorschrift zum Eigenverbrauch, vor dem Code vom Architect, 2026-11-29, samt *Aufbau*, Randform 6, *Zeitbudget* und *Stand*; *Zeitbudget* Nr. 6 und 7: Eintrag der Messung und Absatz *Eichung* hinter den Messreihen; die Fälle 205 bis 216 und Randform 6 für `build/ohne-trimpath`); keine neue Nummer.
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie
(Baseline-Regelwerk `grundlagen-referenz-richtung.md`
§Referenz-Richtung (SDP), `grundlagen-source-precedence.md` §ID-Schema als Klammer).

**Verantwortlich:** —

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
- Eine Änderung am Programm `tools/gegenproben`, am `Dockerfile` oder an `harness/mk/` — außer der Begrenzung misst der Slice und baut nichts um; ein Befund (Bruch, Fall mit `Zeit überschritten`, Rot von `build/ohne-trimpath`) geht an den Planner und wird ein eigener Slice. **Ausnahme:** die Begrenzung gleichzeitiger speicherschwerer Fälle im Programm `tools/gegenproben` (Absatz *Vorziehen und Begrenzung* oben); `Dockerfile` und `harness/mk/` bleiben ausgeschlossen, ebenso ein Vorwärmen des Cache, eine Begrenzung der Parallelität innerhalb eines Falls (`GOMAXPROCS`) und ein Schalter für die Zahl.
- Eine Ausgabe der Fallzeiten oder eine Aufteilung der Fälle auf Stufen — beide erst nach einem Befund nach `SPEC-102` *Zeitbudget* Nr. 5 b oder c.
- Eine Entscheidung zu `Zeitbudget` Nr. 4 und 5 d gegenüber [ADR-0013](../../adr/0013-zeitbudget-der-gegenproben-als-soll-mit-messvorschrift.md) und zum Sperrpfad in Nr. 1 der Übergangsregeln — Entscheidungen des Users (§6 von `slice-gegenproben-zeitbudget`), kein Gegenstand einer Messung.

**Keine Mindestzahl.** Ein Slice mit *einem* echten Ausschluss ist besser als
einer mit vier erfundenen.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung.

- [ ] Ein gültiger Lauf von `time make gegenproben` ist gemessen (beide Lesungen höchstens `nproc --all`, Messender genannt, Wanduhr, Zahl der Fälle) und steht nach `SPEC-102` *Zeitbudget* Nr. 6 in der Reihe und als Absatz *Eichung* nach Nr. 7, samt Ausgang nach Nr. 5 a bis c; die Lesung am Ende nennt den Eigenanteil des Laufs (Vergleich mit der Last zu Beginn); liegt sie bei ruhigem Host über der Kernzahl, ist das ein Befund an den Planner (Nr. 7). Die Zahl gleichzeitiger speicherschwerer Fälle ist vor diesem Lauf nach `SPEC-102` *Begrenzung* begrenzt, mit den Tests aus §3, und der Lauf ist bei unveränderter Frist je Fall grün; der Eintrag nennt den Speicher nach der *Messvorschrift zum Eigenverbrauch* (b), und die Zeile *Nicht geliefert* zur Begrenzung unter *Stand* ist gestrichen.
- [ ] Die Fälle 205 bis 216 und `build/ohne-trimpath` sind im selben Lauf gültig grün oder als Befund mit Text und Last berichtet (Geber `slice-gates-ohne-worktrees`); ein Rot von `build/ohne-trimpath` ohne Last ist ein Befund, kein Eintrag in die Reihe.
- [ ] Der Stempel `harness/gegenproben.stempel` ist vom Integrationsschritt nach dem grünen Lauf allein committet (Nr. 2 der Übergangsregeln); der Slice-Zweig committet ihn nicht.
- [ ] Review und Verifikation durchgeführt, Reports unter `docs/reviews/` (die Eintragungen in `SPEC-102` lesen sie nach, `SPEC-102` *Grenze*: der Eintrag trägt beide Lesungen).
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag; Beobachtungs-Register (`../observations/`) fortgeschrieben (`BEO-REPO/laufzeitmessung-widerspricht-sich-unter-last`); jedes Risiko aus §6 trägt einen Ausgang; die drei Paarungen sind getragen.

## 3. Plan (vor Code)

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `harness/vertraege/SPEC-102-gegenproben.md` | update | *Begrenzung* vor dem Code (Architect, geschrieben); nach dem Lauf Zeile der Messreihe (Nr. 6), Absatz *Eichung* (Nr. 7), *Stand* |
| `tools/gegenproben` (`main.go` samt Test) | update | Begrenzung gleichzeitiger speicherschwerer Fälle (§1) |
| `harness/gegenproben.stempel` | Integrationsschritt | nur nach grünem Lauf, allein im Commit (Nr. 2 der Übergangsregeln) |
| `Dockerfile`, `harness/mk/` | keine Änderung | §1 |

**Ablauf des Laufs:** `free -g` (mindestens 10 GB verfügbar), Last (1 Minute) und `nproc --all` lesen, `flock /tmp/odata-recorder-heavy.lock make gegenproben` unter `time` als Hintergrundlauf, dabei `/proc/meminfo` nach `SPEC-102` *Messvorschrift zum Eigenverbrauch* (b) abtasten, Last am Ende lesen; ein ungültiger Lauf (Lesung über der Kernzahl) wird nach `SPEC-102` Nr. 4 behandelt (ein roter mit nur `Zeit überschritten` wird wiederholt, höchstens dreimal). Andere schwere Läufe warten auf der Sperre; fremde Container bleiben unberührt. Der volle Lauf ist der letzte Schritt: vorher laufen nur die Tests des Moduls (in einem Container mit `--memory`-Grenze).

Tabelle *Zusage · Fänger* zur *Begrenzung* (`AGENTS.md` §3.15; Architect, 2026-11-29, vor dem Code). Haltepunkt (`AGENTS.md` §3.10) sind die Fakes `Befehl` und `Bauen` der `Umgebung`, die der Test übergibt: er hält Fälle darin fest und zählt, welche zugleich darin sind. Die Zahl der Gesamtplätze braucht der Test unabhängig vom Host (Vorschlag: ein Feld der `Umgebung`, Vorgabe `runtime.NumCPU()`).

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| Z1 | Speicherschwer sind genau die Fälle mit Gate `lint.sh` und die mit Bau (`SPEC-102` *Begrenzung* Nr. 1) | Test als Schleife über `faelle()`; Orakel nach Namen ohne die Funktion des Programms: `lint/*`, `build/basis`, `build/ohne-trimpath`, `build/falsche-version`, sonst keiner | nur Gate `lint.sh`; nur Bau; jeder Fall von `pruefung` | andere |
| Z2 | Zwei speicherschwere laufen zugleich, nie drei, auch gemischt aus `lint` und Bau (Nr. 2) | mehr als zwei Fälle beider Arten, festgehalten: genau zwei sind in den Fakes, ein dritter erst nach einer Freigabe | Zahl 1; Zahl 3; keine Begrenzung; je Art ein eigener Zähler | nebenläufig |
| Z3 | Der Platz gilt vom Bau bis zum Ende der Nachprüfung (Nr. 5) | zwei Fälle mit Bau, gehalten im Bau, dann im Gate, dann in `Nachher`: kein dritter speicherschwerer beginnt | Platz nach dem Bau frei; Platz nur um den Bau; Platz vor `Nachher` frei | nebenläufig |
| Z4 | Der Platz wird bei jedem Ausgang frei (Nr. 5) | speicherschwere Fälle mit gescheitertem Bau und mit rotem Gate vor weiteren: alle enden, mit Frist des Tests statt Hängen; abgelaufene Frist je Fall nur über den Rückweg von `fuehreFall` (derselbe Weg wie rot) | Freigabe nur bei grünem Fall; keine Freigabe nach gescheitertem Bau | nebenläufig |
| Z5 | Insgesamt höchstens so viele wie Plätze, speicherschwere zählen mit; bei einem Platz läuft einer (Nr. 3) | Gesamtplätze 1 und 3 mit Fällen beider Klassen, festgehalten: nie mehr in den Fakes | speicherschwere belegen keinen Gesamtplatz; Gesamtgrenze entfällt | nebenläufig |
| Z6 | Ein wartender speicherschwerer belegt keinen Gesamtplatz (Nr. 4) | viel mehr speicherschwere als Gesamtplätze *P* und *P* - 2 übrige, alle speicherschweren gehalten: alle *P* - 2 übrigen sind zugleich in den Fakes; die Rate der Mutation nennt der Bericht, unter 20 von 20 braucht es mehr speicherschwere Fälle | Gesamtplatz vor dem Platz der Klasse belegt | nebenläufig |
| Z7 | Die Frist beginnt mit dem Prozess, nicht mit dem Warten (Nr. 6) | akzeptiertes Negativ: ein Lauf bis zur Frist dauert 120 s; `TestJederAufrufNenntDieFallFrist` und `TestFallFristIst120Sekunden` halten Wert und Aufruf je Prozess; ungefangen ist eine Frist, die vor dem Warten beginnt (1 von 1 Form); Folge: rote `Zeit überschritten` im Lauf | eigener Kontext vor dem Warten | andere |
| Z8 | Mit der Begrenzung ist der volle Lauf grün und passt in den Speicher des Hosts (Nr. 2, Messwerte) | Ausgabe von `make gegenproben` und die Werte nach *Messvorschrift zum Eigenverbrauch* (b); Handlauf, kein Test | Begrenzung entfernt (nicht gefahren: der Lauf bräche den Host) | andere |

```groessenmarke
pfad: tools/gegenproben
produktcode: 30
fakes: 0
```

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`open` → `next` → `in-progress`): `slice-gegenproben-zeitbudget` liegt in `done/` und in `main`; die *Begrenzung* steht in `SPEC-102` und Tabelle (§3) und Raster (§6) liegen vor (Architect, 2026-11-29); kein anderer Slice der Gate-Kette liegt in `in-progress/` (Nr. 7 der Übergangsregeln). Der Slice ist vorgezogen (§1, *Vorziehen und Begrenzung*): die Position 17 des Drift-Log der Roadmap (nach [slice-groessenmarke-blockpfad](slice-groessenmarke-blockpfad.md)) gilt nicht; er läuft nach `slice-ci-github-actions` und vor `slice-race-laufzeit`, und die Fallzahl seines Laufs ist die ohne die Fälle von `slice-groessenmarke-blockpfad`.

**Größenmarke:** Block in §3 mit dem Teil des Architect (`pfad`, `produktcode`, `fakes`); `basis`, `schaetzung` und `marke` setzt der Planner vor dem ersten Code-Commit nach `SPEC-128` Nr. 1.

**Rückführungen — vorab benannt:**

- `in-progress` → `open` (blockiert): der Host liefert keinen Lauf (weniger als 10 GB verfügbar, dauerhaft fremde Last, Abbruch durch die Umgebung wegen Speicher trotz Begrenzung); die Begrenzung samt Tests bleibt, der Befund geht mit den Speicherwerten an den Planner.

## 5. Closure-Trigger

DoD vollständig, Review und Verifikation bestanden, `make gates` grün im Hauptbaum, Closure-Notiz in §7 mit Lerneintrag (der gemessene Wert und sein Ausgang nach Nr. 5; bei Bruch die benannte Folge, bei Bestehen die Aussage, dass 120 s tragen).

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst.

- Der Host liefert auch zum Termin keinen gültigen Lauf (Last durch fremde Prozesse, die der Slice nicht pausieren kann) — **Ausgang:** entfallen für fremde Prozesse: am 2026-11-18 hatten w1, w2 und w3 ihre schweren Läufe pausiert, die Last vor dem Lauf lag bei 1,99; die Last kam vom Lauf selbst (nächste Zeile). Jede Maschine läuft in einem eigenen Container mit eigenem Dateisystem, eine Sperrdatei verbindet sie nicht; der Termin ist eine Absprache im Topic, keine Sperre.
- Die Lesung am Ende enthält die Last des Laufs selbst (neun parallele `golangci-lint`-Läufe, bis zu so viele Fälle wie Kerne) und kann auf ruhigem Host die Kernzahl erreichen — **Ausgang:** eingetreten (Eichlauf 2026-11-18, `main` `9b3a0c64`, Host vor dem Lauf ruhig): 143 s, neun Fälle `lint/*` rot mit `Zeit überschritten` bei 127,3 s, Last von 1,99 auf 20 (20 s), 76 (31 s), 110 bis 131 (41 bis 101 s) und 273,6 am Ende; die Zahlen und der Verlauf stehen in `BEO-REPO/gegenproben-erzeugen-die-last-selbst` (Evidence `slice-gegenproben-eichung`). Der Lauf ist nach `SPEC-102` Nr. 3 ungültig, weil die Last aus ihm selbst stammt, und ein Wiederholen ergäbe dasselbe; nach Nr. 7 ist das ein Befund an den Planner. Entschieden (User, 2026-11-28, [welle-betrieb](../welle-betrieb.md) §4): nach einem Lauf auf ruhigem Host, der allein durch `lint/*` mit `Zeit überschritten` rot wird, der erste der drei Wege (Parallelität der `lint`-Fälle begrenzen, §1); die Frist wird nicht angehoben. Bis dahin gibt es keinen neuen Stempel; kein anderer Kettenslice zugleich (Nr. 7 der Übergangsregeln).
- `build/ohne-trimpath` ist auch bei gültiger Last rot — **Ausgang:** weiter offen; Befund an den Planner, Folge-Slice mit Ursache (Geber `slice-gates-ohne-worktrees`).
- Der Lauf liegt über 120 s bei gültiger Last — **Ausgang:** offen, mit der Begrenzung wahrscheinlich (Schätzung des Architect, nicht gemessen: im Container mit 8 Kernen brauchen zwölf Läufe von `lint.sh` zu zweit bei warmem Cache 108 s; auf 20 Kernen weniger, dazu Export und Vorstufen); Re-Evaluierungs-Trigger von [ADR-0013](../../adr/0013-zeitbudget-der-gegenproben-als-soll-mit-messvorschrift.md) (Anhebung nur als neue ADR, drei gültige Läufe nach `SPEC-102` Nr. 5 b). Bis dahin bleibt ein grüner Lauf über 120 s grün und schreibt den Stempel; Soll, Frist und Zahl der Begrenzung bleiben.
- Auch mit der Begrenzung endet der Lauf mit einer Last über der Kernzahl, weil jeder der zwei Läufe von `golangci-lint` alle Kerne nutzt (im Container Load Average bis 59, Quote von 8 Kernen); ein gültiger Lauf, den DoD-Punkt 1 verlangt, ist dann nicht erreichbar — **Ausgang:** offen; Adresse Planner nach dem ersten Lauf (`SPEC-102` Nr. 7: Befund, Grenze am Ende mit dieser Messung neu setzen; oder DoD-Punkt 1 auf den grünen Lauf mit beiden Lesungen ändern). Keine Zusage: ein grüner ungültiger Lauf erfüllt die Bedingung von [welle-betrieb](../welle-betrieb.md) über den Stempel (Nr. 5 d).
- Die Zahl zwei reicht auf diesem Host nicht (weniger als rund 8 GB verfügbar: zwei kalte Läufe 5,3 GiB, dazu Bauten und übrige Fälle) — **Ausgang:** offen; die Startbedingung von 10 GB (§1) hält den Abstand; bricht der Lauf trotzdem, Befund an den Planner (§4 Rückführung, `SPEC-102` *Begrenzung* Nr. 7).
- Ein neuer Fall, der den Quellbaum auf anderem Weg übersetzt als `lint.sh` oder ein Bau, läuft unbegrenzt — **Ausgang:** akzeptiertes Negativ (Architect): die Klasse hängt an Gate und Bau, weil ein Merkmal am Fall von Hand vergessen würde wie die Klasse selbst; ungefangen ist jede künftige Art; Folge: höherer Speicher, kein falsches Grün; Reviewer prüft neue Arten von Fällen gegen `SPEC-102` *Begrenzung* Nr. 1.
- Roadmap (Drift-Log, Position 17 und Termin), [welle-betrieb](../welle-betrieb.md) und `BEO-REPO/gegenproben-erzeugen-die-last-selbst` nennen den Abbruch vom 2026-11-28 wegen Speicher und die Entscheidung vom 2026-11-29 noch nicht; die Beobachtung nennt allein die Frist als Wirkung — **Ausgang:** offen; Adresse Planner (Integrationsschritt, Nr. 4 der Übergangsregeln).

**Bestätigter Entscheidungs-Bezug** (Architect, 2026-11-29): [ADR-0005](../../adr/0005-gegenproben-ausserhalb-der-gate-kette.md) und [ADR-0013](../../adr/0013-zeitbudget-der-gegenproben-als-soll-mit-messvorschrift.md) gelten; keine Folge-ADR. Keine von beiden entscheidet die Parallelität (der Satz im Kontext der zweiten, die Fälle liefen bis zur Kernzahl nebenläufig, beschreibt den Stand beim Entscheiden); die Begrenzung hebt weder Frist noch Soll und streicht keinen Fall (`AGENTS.md` §3.6), die Einzelregeln stehen in `SPEC-102` (`AGENTS.md` §3.8). Fest statt abgeleitet: eine Ableitung aus freiem Speicher brächte Randformen (nicht lesbar, Grenze des Containers, Schwankung zwischen zwei Läufen) und eine Zahl, die kein Test gegen den Host halten kann.

**Raster *Operation × Argumentart*** (`AGENTS.md` §3.16; Architect, 2026-11-29; *B n* ist `SPEC-102` *Begrenzung* Nr. n):

| Operation | fehlender Wert | leerer Wert | unbekannter oder fremder Wert | Abbruch | Wiederholung |
|---|---|---|---|---|---|
| Fall einteilen | Fall ohne Bau und mit anderem Gate: nicht speicherschwer (B 1) | gilt nicht: ein Gate ist immer gesetzt (Wert 0 ist `a-check`, nicht speicherschwer, B 1) | neue Art, die den Quellbaum übersetzt: B 1 (Nachzug; Negativ oben) | gilt nicht: reine Funktion des Falls | gilt nicht: reine Funktion des Falls |
| Platz belegen | ohne speicherschweren Fall wirkt nichts (B 7) | gilt nicht: eine leere Fallliste belegt nichts, kein Platz wird verlangt (B 7) | gilt nicht: die Zahl kommt von keinem Aufrufer (B 2); ein Kern: B 3 | Abbruch des Builds verwirft den Container (B 7) | zweiter speicherschwerer wartet, ohne Gesamtplatz und ohne Frist (B 2, B 4, B 6) |
| Platz halten und freigeben | Fall ohne Bau hält allein um Gate und Nachprüfung (B 5) | gilt nicht: kein Wert | Prozess vom Kernel beendet: Fall rot, Platz frei (B 5, B 7) | gescheiterter Bau, rot, abgelaufene Frist: frei (B 5); Abbruch des Builds: B 7 | gilt nicht: ein Fall läuft in einem Lauf einmal (doppelter Name ist ein Fehler vor jedem Fall, bestehend) |
| Lauf fahren (`make gegenproben`) | keine Option für die Zahl (B 2) | gilt nicht: keine Option | Abbruch der Umgebung wegen Speicher: Befund (B 7) | `SPEC-102` *Zeitbudget* Nr. 5 | `SPEC-102` *Zeitbudget* Nr. 4 |

*Zusatz nach Modus:* gilt nicht, die Begrenzung kennt keinen Modus und meldet keinen Verstoß.

**Entscheidungen des Users, die an keinem Slice hängen** (Adresse: User; gesammelt am Ende der Sitzung der Linie C, 2026-11-18; jede ist eine Entscheidung, kein Auftrag an einen Slice):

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

Beim Anlegen entstanden aus der Closure von `slice-gegenproben-zeitbudget` (2026-11-18); *Begrenzung*, Tabelle und Raster vom Architect (2026-11-29); noch kein Code.

## 8. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung.

**Vorgelagert — Sub-Area-Wahl prüfen:** eine Sub-Area, `*` (Kürzel `REPO`); alle berührten Sub-Areas GF.

**Vorgelagert — offene Beobachtungen sichten:** das Register trägt `laufzeitmessung-widerspricht-sich-unter-last` (3× mit der Closure von `slice-gegenproben-zeitbudget`, Zuweisung beim User); die Eichung ist die Messung, die die Beobachtung bei gültiger Last auflöst oder bestätigt. Dazu `gegenproben-erzeugen-die-last-selbst`: die Begrenzung ist die Antwort auf sie, und als Risiko führt §6 den Speicher, den Lauf über 120 s und die Last am Ende.
