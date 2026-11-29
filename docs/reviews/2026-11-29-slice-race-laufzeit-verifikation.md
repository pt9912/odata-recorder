# Verifikationsbericht: slice-race-laufzeit — 2026-11-29

**Art:** Verifikation gegen Plan und DoD („bauen wir es richtig?“). Genau ein Lauf. Kein Review, keine Validierung. Bedingung der Erstabnahme.

**Gegenstand:** Zweig `slice-race-laufzeit`, HEAD `ab538d67` (enthält `main` `30bb1c9f`).

**Eingang:** Plan `slice-race-laufzeit` (DoD, Z1 bis Z20, §3, §6); `SPEC-122`, `SPEC-102`, `SPEC-042`, `SPEC-217`; Review `2026-11-29-slice-race-laufzeit-review`; Entscheidung des Users vom 2026-11-29 (jedes Paket unter 450 s, Zeitgrenze unverändert, kein Laufzeit-Gewinn behauptet); Gate-Logs und Messlogs des Implementers; `LH-QA-06`, `LH-RB-03`, [ADR-0007](../plan/adr/0007-race-detektor-im-gate.md).

## Verdikt

**Bestanden mit Auflagen.** Die Liefer-Punkte 1 bis 3 der DoD sind erfüllt, die Testmenge ist erhalten, `test` und `race` sind ungecacht grün. Keine Auflage blockiert den Merge.

| Nr. | Gewicht | Auflage | Adresse |
|---|---|---|---|
| A1 | LOW | Der Fänger gegen Importe der Hilfspakete führt die Grenze „Endung `_test.go`“ nicht auf der Seite der Produktdateien (K1 und K2 unten grün). `tlstest.go` ist eine vorhandene Produktdatei an dieser Grenze: mit K1 bleibt ein Import von `supporttest` dort unbemerkt (`AGENTS.md` §3.15, beide Seiten jeder Grenze). Der gelieferte Code selbst ist richtig. Beheben (Orte wie `a%test.go` und `a%_test_x.go` in `TestHilfspaketSucheFormen`) oder als Negativ mit Grund in §3 führen | Implementer oder Closure |
| A2 | LOW | Das akzeptierte Negativ in §6 (Weg über ein Paket außerhalb von `src/`) ist bestätigt, aber sein Text trägt nicht ganz: siehe *Bewertung des Negativs*. Text berichtigen und den Ausgang vom Planner oder Architect bestätigen lassen | Planner (Closure), Architect |

## DoD

| Punkt | Ergebnis | Beleg |
|---|---|---|
| 1 Laufzeit je Paket im grünen Lauf, ganze Ausgabe im roten, Fänger | erfüllt | eigener ungecachter Lauf: 44 Zeilen `ok` mit Zeit bei 44 Verzeichnissen mit Testdatei, 4 Zeilen `[no test files]`, `pruefung race: ok`; Tests unter `tools/pruefung/` frisch grün; Fall 34 im Diff, selbst nicht gefahren (die Stufe `gegenproben` fährt die Integration) |
| 2 jedes Paket unter 450 s in drei Läufen, Angaben in §3, kein Gewinn behauptet | erfüllt am Messstand `7e136fa6` | siehe *Messläufe* |
| 3 Menge der Tests und Fänger unverändert | erfüllt | siehe *Testmenge*; `make test-contract` und `make test-security` grün im Gate-Log; die Mutationen zu `TestAbnahmeKeinSkip` stehen in §3 (nicht wiederholt) |
| `make gates` grün, Cache-Stufen genannt, `test` und `race` frisch | erfüllt | siehe *Sensoren* |
| Review und Verifikation | erfüllt mit diesem Bericht | |
| Doku-Update | erfüllt | die Zeile in `harness/README.md` und der Hilfetext sagen die Zeiten allein für den frisch gefahrenen grünen Lauf zu, wie `SPEC-122` Nr. 6 |
| Closure-Notiz, Register, Risiko-Ausgänge, Paarungen | offen | §7 leer, alle Häkchen leer, mehrere Risiken in §6 mit *offen* |

## Sensoren

**Gate-Lauf des Implementers** (`make gates`, Exit 0): der Stempel unter `.harness/state/` nennt `ab538d67`, sein Hash ist gleich dem des Arbeitsbaums. Im Log kam jeder sichtbare `RUN`-Schritt aus dem Cache (`CACHED`): `deps`, `pruefung`, `build`, `test`, `race`, `lint`, `handbuch`, `katalog-bin`, `katalog`, `groessenmarke`, `zeichen`. Dieser Lauf allein belegt `test` und `race` also nicht.

**Eigene Läufe** (unter der gemeinsamen Sperre, ab 14:22):

| Lauf | Ergebnis |
|---|---|
| `make test` mit `--no-cache-filter test` | Exit 0, `pruefung test: ok`, Stufe lief 299 s |
| `make test-race` mit `--no-cache-filter race,pruefung` | Exit 0, `pruefung race: ok`, Stufe lief 369 s; `tools/pruefung` frisch `ok` |

Zeiten dieses Race-Laufs in der Form des Gates (alle CPUs des Hosts, nicht die Form von `SPEC-217` Nr. 5 c): `bootstrap` 321,3 s, `abnahme` 173,0 s, `ablage` 80,2 s, `codecvertrag` 59,5 s, `hexagon/model` 202,8 s. Ein Lauf, Load Average (1 Minute) 5,99 davor und 4,26 danach; allein Größenordnung, kein Vergleich.

Nicht gefahren: `make gegenproben` und die Stufe `gegenproben` (Auftrag), die Messläufe nach DoD Punkt 2.

## Testmenge

`go test -count=1 -json ./src/bootstrap/...` ohne Detektor, selbst gefahren an `main` `30bb1c9f` (vorher) und an `ab538d67`.

| | `main` | `ab538d67` |
|---|---|---|
| Namen (Tests und Untertests) | 1461 | 1463 |
| `pass` / `skip` / `fail` | 1461 / 0 / 0 | 1463 / 0 / 0 |
| oberste Ebene | 387 | 389 |
| doppelte Namen über Pakete | 0 | 0 |

- Die Liste von `main` ist gleich `vorher.namen` des Implementers.
- Die Liste des Zweigs ist die von `main` und genau zwei Namen mehr: `TestKeinProduktcodeImportiertHilfspaket`, `TestHilfspaketSucheFormen`. Kein Name fehlt.
- Je Paket: `bootstrap` 1200, `abnahme` 190, `ablage` 22, `codecvertrag` 51.
- `SPEC-122` Nr. 11 c: 12 der 15 verschobenen Dateien ändern allein die Paketklausel (1 Zeile). In den drei übrigen ändern sich Hilfen und `TestAbnahmeKeinSkip`. Die Zeichenketten-Literale der Hilfen vor und nach dem Umzug (Dateien gegen Dateien samt `bootstraptest`) sind dieselbe Menge, je 357: kein Fixture- oder Orakelwert ist geändert.
- `SPEC-122` Nr. 11 g: `ce8d0bd6` ist ein reiner Move (15 Dateien, 0 Einfügungen, 0 Löschungen), `7e136fa6` folgt unmittelbar. Kein `TestVertrag…` und kein `TestSicherheit…` liegt in einem Paket, das sein Treiber nicht mehr fährt.
- `SPEC-122` Nr. 11 a, b, f: `.a-check.yml` und `.golangci.yml` ohne Diff, kein Produktcode geändert, in den neuen Verzeichnissen keine feste Adresse, kein `t.Chdir`, `os.Setenv` oder fester Pfad.

## Der Fänger gegen Importe der Hilfspakete (Fix zu F-1)

Wegwerfkopien aus `git archive`, ohne Detektor, `go test -run` auf die zwei Tests, dazu `go list -deps ./src/bootstrap/main`. Review und Plan nennen keine dieser Mutationen; V6 stellt das Negativ aus §6 nach. Ohne Mutation grün, kein Hilfspaket im Binary. In der Spalte *Binary* heißt „—“: nicht geprüft.

| Nr. | Mutation am Produktstand | Fänger | Binary |
|---|---|---|---|
| V1 | Importpfad mit Escape-Folge im Literal (`boot\x73traptest`), Driving Adapter `httpodata` | rot | — |
| V2 | Paket unter `testdata/` importiert `supporttest`, der Composition Root importiert es | rot | trägt `supporttest` |
| V3 | dasselbe unter `_verborgen/` mit `bootstraptest` | rot | trägt beide |
| V4 | Symlink-Datei in `src/bootstrap/main/` auf eine Datei unter `tests/` | rot | trägt beide |
| V5 | Symlink-Verzeichnis `src/bootstrap/verlinkt` auf ein Paket unter `tests/`, vom Composition Root importiert | **grün** | **trägt beide** |
| V6 | neues Paket unter `tests/` als Zwischenglied, vom Composition Root importiert | **grün**; `a-check` 0 Befunde | **trägt beide** |
| V7 | Nicht-Test-Datei in `src/bootstrap/abnahme/` | rot | — |
| V8 | vorhandene Datei `tlstest.go` importiert `supporttest` | rot | — |

| Nr. | Mutation am Fänger | Ergebnis |
|---|---|---|
| K1 | Ausnahme für die Endung `test.go` statt `_test.go` | **grün**, auch zusammen mit V8 (A1) |
| K2 | Ausnahme für jeden Pfad mit `_test` | **grün** (A1) |
| K3 | Parser liest keine Importe | rot (Pflicht-Treffer fehlen) |
| K4 | die Suche liefert keine Datei | rot (Pflicht-Produktdateien fehlen) |
| K5 | keine Funde | rot |
| K6 | Verzeichnisse `testdata` und `_*` übersprungen | grün; V2 und V3 fängt der gelieferte Code, kein Fall hält das fest (A1, dieselbe Art) |

**Leere Prüfmenge:** nicht unbemerkt möglich. Die Pflichtliste von sieben Produktdateien und die zwei Pflicht-Treffer werden rot, wenn die Suche nichts oder keine Importe liest (K3, K4). Ein fehlendes Wurzelverzeichnis ist ein Fehler der Suche und beendet den Test (am Quelltext gelesen).

### Bewertung des Negativs

Zugesagt ist in `SPEC-122` Nr. 11 d, dass der Produktcode das Hilfspaket nicht importiert. Den direkten Import und den Weg über ein Paket unter `src/` fängt der Test. Der Weg über ein Paket unter `tests/` bleibt offen (V6): als Negativ tragbar, heute importiert keine Produktdatei etwas unter `tests/`. Drei Punkte am Text in §6:

1. Der Grund („ein Verbot dort nähme den Prüfprogrammen eine Nutzung“) trifft allein ein Verbot **für Pakete unter `tests/`**. Die Gegenrichtung, keine Produktdatei unter `src/` importiert etwas unter `tests/`, nimmt den Prüfprogrammen nichts, kostet am Stand keine Ausnahme und schlösse den Weg. Sie ist weder genannt noch verworfen.
2. „Von den drei Wegen eines Imports“ ist nicht vollständig: V5 ist ein vierter (Symlink-Verzeichnis). Er verlangt einen eingecheckten Symlink; unter `src/` gibt es keinen. Als Maß genügt ein Satz.
3. Den Ausgang *akzeptiert* hat der Implementer selbst gesetzt, obwohl kein Vertrag sagt, ob der mittelbare Weg zählt; die benachbarten Punkte derselben Art stehen als *offen* beim Architect (`AGENTS.md` §3.12, §3.13).

## Messläufe

Nicht wiederholt. Geprüft sind `lauf1.log` bis `lauf3.log` und die Skripte `messe.sh`, `drei.sh`, `zwei.sh` des Implementers.

- Form von `SPEC-217` Nr. 5 c: `go.mod`, `go.sum`, `src`, `tests`, leerer `GOCACHE`, `cpu.max` 400000/100000, `memory.max` 4 GiB, ohne Netz, `pruefung race` über alle Pakete. Je Log Stand `7e136fa6` ohne Änderung, Exit 0, `oom_kill` 0, 44 Zeilen `ok`, kein `FAIL`.
- Die Werte der Tabelle in §3 (vier Pakete je Lauf, Gesamtdauer, Last davor und danach, Container) stimmen mit den Logs überein. Längstes Paket: `bootstrap` mit 383,0 s, 377,6 s und 402,1 s.
- Hinweis: `lauf2-abgebrochen.log` (Abbruch nach rund 48 s, `docker=143`, ohne eine Ergebniszeile) nennt der Plan nicht. DoD Punkt 2 berührt das nicht.

**Reicht ein Stand vor dem Fix?** Ja. Seit `7e136fa6` ändern sich unter `src/` und `tests/` allein: die Erweiterung von `TestAbnahmeKeinSkip` (liest drei Dateien mehr), Kommentare in `hilfen.go` und `fest.go` und die zwei neuen Tests; die Merges von `main` brachten dort keinen Code. Die zwei neuen Tests liefen unter dem Detektor mit 4 CPUs und 4 GiB selbst in 0,07 s und 0,01 s (ein Lauf; Paketlauf mit allein diesen Tests 1,1 s). Der Abstand des längsten gemessenen Werts zur Marke ist 47,9 s. Die Messung gilt nicht für spätere Tests in `src/bootstrap/`.

**Kein Laufzeit-Gewinn behauptet:** hinzugefügte Zeilen des Diffs und die Commit-Texte auf Wörter wie schneller, Gewinn, Verlust, beschleunigt, kürzer, gesunken durchsucht; keine Behauptung. `SPEC-122` Nr. 11 trägt von vor dem Code den Satz „die Summe der Zeit sinkt nicht, nur die je Paket“ (Folge der Aufteilung, keine Messaussage); die Closure sollte ihn nicht in eine Zahl übersetzen.

## Plan gegen Code

| Prüfung | Ergebnis |
|---|---|
| Dateien des Diffs gegen die Tabelle in §3 | gedeckt; `SPEC-217` wurde laut §3 vom Architect vor dem Code auf `main` geändert und steht deshalb nicht im Diff |
| Tabelle Zusage · Fänger gegen `SPEC-122` Nr. 1, 5, 6, 10, 11 a bis h | je Zusage eine Zeile oder ein benanntes Negativ; Nr. 11 i ist das Negativ des Vertrags |
| `SPEC-042` Nr. 1 und 2 gegen Stufe `contract` und Treiber | gleich (`abnahme.test`, `/src/src/bootstrap/abnahme`) |
| `SPEC-102` Fall 34 und *Eingaben* gegen `faelle.go` und `gegenproben-eingabe.sh` | gleich |
| `SPEC-048`, `SPEC-049`, `SPEC-129`: Orte nach dem Umzug | nachgezogen; Zeile in der Historie |
| *Stand*-Zeilen „Nicht geliefert“ | entfernt |
| `SPEC-217` Nr. 5 d, Zeitgrenze | unverändert: kein `-timeout`, kein ausgenommenes Paket |

**Entscheidungs-Konformität:** [ADR-0007](../plan/adr/0007-race-detektor-im-gate.md) gewahrt, `AGENTS.md` §3.3 und §3.6 gewahrt.

## Offen an den Planner

- A1 und A2.
- Closure: §7, Register, Ausgänge der Risiken in §6. Für das Risiko „Aufteilung lockert einen Fänger“ liegen oben Namensliste und Literal-Vergleich als Beleg.
- Zeit je Paket auf dem Runner: bleibt offen bis zum ersten Push (§6, *Offen aus der Umsetzung*).
- `main` ist während der Verifikation auf `36299a45` weitergegangen; geändert ist darin unter `src/`, `tests/`, `tools/` allein `tests/lasttest/uhr_test.go`. Dieser Bericht gilt für `ab538d67`; den gemergten Stand prüft der Gate-Lauf der Integration.
