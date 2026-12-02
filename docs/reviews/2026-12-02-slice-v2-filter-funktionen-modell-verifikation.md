# Verifikation: slice-v2-filter-funktionen-modell — 2026-12-02

**Frage:** Bauen wir es richtig? Geprüft gegen den Plan (DoD, Tabelle F1 bis F16 und N1, N2, Raster und Zusatztabelle in §6) und den Vertrag, nicht gegen den Bedarf.

**Gegenstand:** Zweig `slice-v2-filter-funktionen-modell` bei `9f22a25f` (enthält `main` `21d0f963`); Produktcode in `src/hexagon/model/` (`filter_ast.go`, `filter_typ.go`, `filter_funktion.go`, `abfrage_filter.go`, `abfrage.go`) und `src/hexagon/services/mock/deuten.go`.
**Rolle:** Verifier, ein Lauf · **Modell:** claude-opus-5-5.

**Eingang:** Plan `slice-v2-filter-funktionen-modell` (§1 bis §6 mit Mutations-Tabelle, Rate von F15, Mengen, Prüfgrenzen und Messung in §3), Review `2026-12-02-slice-v2-filter-funktionen-modell-review` (F-1 bis F-7), Antwort des Architect `6d3e87cc` (F-2, F-3, F-7), `SPEC-165` Nr. 1, 2, 4, 5, `SPEC-167` Nr. 2, 3 e, 4 d, 7, `SPEC-191` Nr. 2 b, 2 c, 2 d und *Ungeprüft*, `SPEC-196` Nr. 4 e, `SPEC-170` Einleitung, [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) Bedingungen (a) bis (d), die Logs `make gates` des Implementers (`gates-3.out` auf `bf552b8e`, `gates-4.out` auf `9f22a25f`).

## Verdikt

**Konform.** Kein HIGH, kein MEDIUM. Jede Zusage des Vertrags hat eine Zeile mit Fänger oder ein benanntes Negativ mit Maß; die Review-Befunde F-1 bis F-7 sind geschlossen, F-1 auch gegen die Klasse (zwei eigene Mutationen an Elementen über U+FFFF, die Plan und Review nicht nennen). Zehn eigene Mutationen an Elementen, die Plan und Review nicht nennen, sind rot, die nebenläufige in 10 von 10 Prozessen. Die Bedingungen (a) bis (d) von [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) halten am Code. `make gates` ist grün mit frischen Stufen `test` und `race` auf demselben Code; meine eigenen Läufe von `gofmt`, `go vet` und allen Unit-Tests ohne Cache sind grün. Offen bleiben zwei INFO (V-1, V-2) und die Closure-Pflichten des Planners (§2 Punkt 6 bis 9, §7, Ausgänge in §6).

## Eigene Läufe

Je Lauf ein Container ohne Netz und ohne Mount, `--memory=4g --memory-swap=4g --cpus=4`, Quellstand `git archive 9f22a25f` (`go.mod`, `go.sum`, `src`, `tests`) per `docker cp`, jede Mutation allein in der Kopie im Container, jeder Lauf unter der Sperre des Hosts. Images: `odata-recorder:test` (Go 1.27.1, Module im Image) für Lauf 1, das gepinnte `RACE_IMAGE` (`golang:1.27.1-trixie`, mit `gcc` und `perl`) für Lauf 2 bis 4. Auf dem Host lief keine Toolchain; `make gates` und `make gegenproben` sind nicht gefahren (Auftrag). Host mit 20 Kernen; Messender: der Verifier.

| Lauf | Ergebnis |
|---|---|
| 1. `gofmt -l src tests`, `go vet ./...`, `go test -count=1 ./...` (ohne Cache, alle Pakete des Moduls) | `gofmt` leer, `vet` ohne Meldung, 47 Pakete `ok`, kein `FAIL`; `src/hexagon/model` 46,7 s, `services/mock` 4,3 s, `urlparser` 16,4 s, `urlparserv2` 2,0 s, `tests/integration` 89,9 s; Last (1 min) 5,80 vorher, 4,28 nachher |
| 2. Nullprobe und Mutationen V1 bis V7, je `go test -count=1 -run 'Funktion\|Filter' ./src/hexagon/model/` | Nullprobe grün; V1 bis V7 je rot (Tabelle unten) |
| 3. F15 unter dem Detektor: `go test -race -c` ohne und mit Mutation V8, je 10 Prozesse `-test.run '^TestFunktionGleichzeitig$' -test.count=1` | ohne: rot in 0 von 10; mit: rot in 10 von 10, Meldung `WARNING: DATA RACE`; Last (1 min) 3,62 nach dem Lauf |
| 4. Mutationen V9, V10 gegen die Klasse von Review F-1, `-run TestFunktionFallabbildung` | je rot (Tabelle unten); Last (1 min) 5,77 vor dem Warten auf die Sperre, 7,59 nach dem Lauf |

**Beleg `make gates`** (Logs des Implementers; nach `9f22a25f` kein Commit im Zweig, Arbeitsbaum sauber): `gates-3.out` auf `bf552b8e` endet mit Exit 0; frisch gelaufen sind die Stufe `test` (`pruefung test: ok` nach 292,9 s) und die Stufe `race` (`pruefung race: ok` nach 379,9 s, `src/hexagon/model` 161,3 s), dazu `build`, `lint` (`0 issues.`), `handbuch`, `katalog`, `groessenmarke`, `test-image`, `migration-check`, `test-contract`, `test-determinism` (100 Läufe, 0 abweichend), `test-integration` (Stufen 1 bis 11 grün), `test-security`, `zeichen`, `baseline-verify`. `gates-4.out` auf `9f22a25f` endet mit Exit 0; dort kamen `test` und `race` aus dem Cache (`CACHED`). Zwischen `bf552b8e` und `9f22a25f` ändert sich allein eine Zeile des Plans (`git diff --stat`), der Code der beiden frischen Stufen ist derselbe; ein Lauf mit `--no-cache-filter` ist nicht nötig, und Lauf 1 hat die Unit-Tests ohne Cache wiederholt. Die Größenmarke ist nachgerechnet: `git diff --numstat 6f4196d5..9f22a25f` über die zwölf Pfade des Blocks ergibt 1281 von 2300, gleich der Ausgabe von `make groessenmarke`; der Slice ändert keinen Pfad unter `src/` außerhalb des Blocks.

## DoD

| Punkt | Urteil | Beleg |
|---|---|---|
| 1. Knoten und Typprüfung: je Funktion Argumentzahl, Argumenttyp, Stelle im Ausdruck, Verstöße als Fehlerwert | erfüllt | `FilterFunktion1`, `FilterFunktion2` mit Wertempfänger, die Zahl der Argumente ist der Typ (`SPEC-165` Nr. 4); `TestFilterNurWerte`, `TestFunktionArgumentKlasse` (270), `TestFunktionTypImElternknoten` (606), `TestFunktionFolge`, `TestFunktionArgumentEigenschaft`, `TestFunktionProgrammfehler`; eigene V3, V6 rot |
| 2. Auswertung mit `null`, Schreibweise und Zeichen jenseits von ASCII, wiederholbar | erfüllt | `TestFunktionFallabbildung` (BMP und 307 je Richtung über U+FFFF an drei Stellen), `TestFunktionTrim`, `TestFunktionVergleich` (21675), `TestFunktionNull` (150), `TestFunktionArgumentArt` (324), `TestFunktionGleichzeitig`; eigene V1, V2, V4, V5, V7 bis V10 rot |
| 3. Bestehende Tests des Interpreters und der Leser unverändert grün | erfüllt | Lauf 1: `urlparser`, `urlparserv2`, `model`, `mock`, `tests/integration` grün; der Diff ändert keine bestehende Testerwartung (in `filter_ast_test.go`, `abfrage_filter_test.go`, `filter_typ_test.go` nur Ergänzungen) |
| 4. `make gates` grün | erfüllt | Logs des Implementers, siehe oben |
| 5. Review mit Report | erfüllt | `2026-12-02-slice-v2-filter-funktionen-modell-review`; Befunde unten |
| 6 bis 9. Closure-Notiz, Register, Ausgänge der Risiken, Paarungen | offen | Closure des Planners; §7 ist leer, die Häkchen in §2 fehlen (V-1) |

## Review-Befunde

| Befund | Stand | Beleg |
|---|---|---|
| F-1 (MEDIUM, Maß des Negativs über U+FFFF über den Eingaberaum) | geschlossen, auch gegen die Klasse | `TestFunktionFallabbildung` bildet die Menge je Richtung aus dem Orakel (`unicode.ToLower` bzw. `unicode.ToUpper` ändert den Codepunkt) mit Zählprüfung und führt sie an allen drei Stellen; die Prüfgrenze (1) in §3 nennt ihr Maß über die ungefangene Klasse (16378 von 1048269 je Richtung, Codepunkte ohne Fallabbildung, eine Stelle). R11 und Warang Citi rot beim Implementer; hier rot an zwei weiteren Elementen der Klasse: V9 (ein Block, Adlam klein, 34 Codepunkte × 3 Stellen = 102 Meldungen) und V10 (ein einzelner Codepunkt, kein Vielfaches von 64, 3 Meldungen) |
| F-2 (LOW, Allaussage „keiner geht selbst über den Baum“ ohne Fänger) | geschlossen als akzeptiertes Negativ | §6 *Allaussage* und Zusatztabelle: Grund, Folge, Maß (0 von 1 Form). Am Code gelesen: Fallunterscheidungen über `FilterAusdruck` im Produktcode allein in `filter_typ.go`, `abfrage_filter.go`, `filter_ast.go`; `deuten.go` ruft `model.FilterNamen`, sein eigener Gang ist entfernt |
| F-3 (INFO, Lesart der Folge beim Namen) | geschlossen | `SPEC-167` Nr. 7 sagt jetzt, dass `Op` und `Name` als Regel des Knotens nach den Kindern geprüft werden; `funktion1`, `funktion2` und `verknuepfung` prüfen so; Zusatztabelle mit Fänger F9d |
| F-4 (INFO, `export_test.go`) | ohne Handlung | Hilfe allein im Test-Binary; Pfad in §3 und im Block |
| F-5 (INFO, Achse „Stelle in der Liste“ an älterem Test) | ohne Handlung | `TestRedigiertInOptionen` hält die Achse weiter (Lauf 1 grün) |
| F-6 (INFO, Pfad von `CO-040`, Zeile von `model` nach dem Merge) | geschlossen | Plan verlinkt `carveouts/done/`; §3 *Messung* führt die Zeile nach dem Merge (161,3 s), passend zum Log `gates-3.out` |
| F-7 (INFO, Version im Wortlaut von `SPEC-165` Nr. 4) | geschlossen | die Menge heißt „sechs Funktionen über Text“; die Version steht nur noch in der Regel des Lesers |

## Zusage · Fänger gegen den Vertrag

Gelesen gegen jeden Satz von `SPEC-165` Nr. 4 und 5, `SPEC-167` Nr. 2, 3 e, 4 d, 7, `SPEC-191` Nr. 2 b und 2 d, `SPEC-196` Nr. 4 e: jeder Satz hat eine Zeile in F1 bis F16 oder im Raster; die zwei Annahmen von `SPEC-191` *Ungeprüft* stehen als N1 (3 von 3 Annahmen ungemessen) und N2 (0 Fälle) mit Grund und Maß. Jede Zelle des Rasters nennt eine Nummer des Vertrags oder „gilt nicht“ mit Grund; die Zusatztabelle führt die Paare von Verstößen am selben Knoten, beide Reihenfolgen und die Allaussage mit ihrem Negativ. Am Code: `funktion1Wert` und `funktion2Wert` werten jedes Argument aus, prüfen die Art vor dem `null` (ein `redigiert` nach `null` ist `ErrUngueltig`), dann den Namen, dann `null`; `funktion2` prüft die Klasse von `Erstes` vor dem Teilbaum von `Zweites`.

Eigene Mutationen, je eine an einem Element, das Plan und Review nicht nennen (`AGENTS.md` §3.17; je ein Lauf, die Mengen sind ohne Zufall):

| Nr. | Zeile | Element | Mutation | Ergebnis |
|---|---|---|---|---|
| V1 | F10 | Titelform statt Großform (BMP) | `toupper` über `unicode.ToTitle` | rot: `TestFunktionFallabbildung` (`toupper` auf U+01C4, U+01C5, U+01C6 an allen drei Stellen) |
| V2 | F12 | Folge der Argumente von `endswith` | `HasSuffix(Zweites, Erstes)` | rot: `TestFunktionVergleich` (`endswith("","a")` und weitere) |
| V3 | F5 | Klasse Datum im Argument | `argument` nimmt Datum an | rot: `TestFunktionArgumentKlasse` (Literal und Property, je Funktion) |
| V4 | F14, `LH-QA-04` | Art eines Arguments von `FilterFunktion1` ohne `null` davor | `funktion1Wert` liest jede Art als Text, auch `redigiert` | rot: `TestFunktionArgumentArt` (die Menge der Arten enthält `ArtRedigiert`) |
| V5 | F11 | U+3000 allein am Ende | `trim` rechts ohne U+3000 | rot: `TestFunktionTrim` (`ab` mit U+3000 am Ende; 1 Abweichung von 63488 Codepunkten) |
| V6 | F6 | Typ von `trim` allein | `trim` hat die Klasse `null` | rot: `TestFunktionTypImElternknoten` (Wurzel, `not`, `and`, `or`, `eq` Wahrheit) |
| V7 | F13 | `null` allein in `Zweites` von `endswith` | als leerer Text gelesen | rot: `TestFunktionNull` (Property, `FilterNull`, innere Funktion) |
| V8 | F15 | Variable des Pakets in `funktion2Wert` (kein Cache, keine Map) | `letzteFunktion2` gelesen und geschrieben | rot in 10 von 10 Prozessen unter dem Detektor, `WARNING: DATA RACE`; ohne Mutation 0 von 10 |
| V9 | F10 | Block über U+FFFF in `toupper` (Adlam klein, U+1E922 bis U+1E943) | `toupper` lässt den Block aus | rot: `TestFunktionFallabbildung`, 102 Meldungen (34 Codepunkte an drei Stellen) |
| V10 | F10 | einzelner Codepunkt über U+FFFF, kein Vielfaches von 64 (U+16E41, Medefaidrin) | `tolower` lässt ihn aus | rot: `TestFunktionFallabbildung`, 3 Meldungen (drei Stellen) |

## [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) am Code

| Bedingung | Urteil | Beleg |
|---|---|---|
| (a) keine Version im Element | hält | Typen, Konstanten, Kommentare und Zweige in `filter_ast.go`, `filter_typ.go`, `filter_funktion.go` nennen weder `2.0` noch V2; `SPEC-165` Nr. 4 nennt die Version nur in der Regel des Lesers |
| (b) kein Leser oder Schreiber der Version `4.0` erzeugt es | hält | `src/adapters` nicht im Diff; `grep FilterFunktion` unter `src/adapters` und `tests` trifft allein den Testnamen `TestAnfrageFilterFunktion` des Admin-Adapters (fremder Gegenstand); Tests der Leser in Lauf 1 grün |
| (c) ein Modell, ein Interpreter | hält | die Knoten liegen in `model`, die Auswertung in `filterWert` |
| (d) jede Stelle, die über den Baum läuft, führt das Element | hält | `knoten` (Typprüfung), `filterWert` (Auswertung), `filterNamen` (Namen) führen beide Typen; kein weiterer Gang im Produktcode |

## `LH-QA-04`: redigierte Werte in Funktionsargumenten am Mock

Am gebauten Binary ist die Abweisung nicht erreichbar: kein Leser liefert den Knoten (§1), der Leser der Version `2.0` weist jede Funktion mit `501` `ODR-E6006` ab, bevor der Mock-Dienst auswertet. Belegt ist sie deshalb unterhalb des Binary, und so genannt:

- Mock-Dienst: `TestRedigiertImArgument` setzt einen Wert `redigiert` in eine Property, die allein im Argument einer Funktion steht, an 11 Stellen (neun Argumentstellen, zwei in der Tiefe), und erwartet `ODR-E9001` ohne Aufruf des Schreibers; grün in Lauf 1. `redigiertFrei` sammelt über `model.FilterNamen` (am Code gelesen).
- Interpreter: ein `redigiert` im Argument ist `ErrUngueltig` an jeder Argumentstelle, vor und nach `null` (`TestFunktionArgumentArt`); V4 nimmt die Prüfung bei `FilterFunktion1` weg und ist rot.
- Über HTTP im Prozess: `TestV2Kompat` (`tests/integration`) fragt `$filter=substringof('a',Name)` am Mock der Version `2.0` und erwartet `501` `ODR-E6006`, Zustand unverändert; grün in Lauf 1.

Die Probe am Binary (Mock, Version `2.0`, Funktion über einer redigierten Property, Antwort `ODR-E9001`) wird erst möglich, wenn ein Leser den Knoten liefert (V-2).

## Findings

| ID | Kategorie | Befund | Adresse |
|---|---|---|---|
| V-1 | INFO | §6 trägt drei Zeilen ohne abschließenden Ausgang: *Laufzeit des Pakets* (offen; Messung geliefert, kein Befund über 450 s), *Pfad nachgetragen* (offen; Bestätigung des Pfades `export_test.go` im Block) und *Maß der Prüfgrenze (1)* („Ausgang beim Reviewer“; eine zweite Review-Runde ist nicht vorgesehen, die Schließung von F-1 ist oben belegt). Die Ausgänge setzt die Closure. | Planner |
| V-2 | INFO | Die Probe von `LH-QA-04` am gebauten Binary (Funktion über einer redigierten Property am Mock der Version `2.0`, `ODR-E9001`) ist erst mit dem Leser möglich. `slice-v2-filter-funktionen` nennt in §1 und DoD weder `LH-QA-04` noch `ODR-E9001`; ob er die Probe aufnimmt, entscheidet der Planner (`AGENTS.md` §3.13: nicht von hier zugewiesen). | Planner |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 0 |
| LOW | 0 |
| INFO | 2 |

**Übergabe:** an den Planner (Closure, V-1, V-2). Die Verifikation ersetzt kein Review.
