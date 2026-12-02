# Verifikation: slice-v2-query-plus — 2026-12-02

**Frage:** Bauen wir es richtig? Geprüft gegen den Plan (DoD, Tabelle Q1 bis Q13 und N1, N2, Raster und Zusatztabellen in §6) und den Vertrag, nicht gegen den Bedarf.

**Gegenstand:** Zweig `slice-v2-query-plus` bei `7505d41d` (enthält `main` mit `f1707cbb`); Produktcode in `src/adapters/driven/odata/urlparserv2/` (`parser.go`, `query.go`) und `src/bootstrap/` (`konfig.go`, `konfig_dienste.go`, `konfig_version.go`, `version.go`), Handbuch, Spezifikation.
**Rolle:** Verifier, ein Lauf · **Modell:** claude-opus-5-5.

**Eingang:** Plan `slice-v2-query-plus` (§1 bis §6, §3 mit *Zusage · Fänger*, *Generatoren und Mengen* und *Mutationen*), Review `2026-12-02-slice-v2-query-plus-review` (F-1 bis F-3), Fix `ab2180cb`, `SPEC-110` Nr. 2, 9, 18, `SPEC-324`, `SPEC-139` Nr. 2, `SPEC-162` Nr. 2, `SPEC-173` Nr. 8, `SPEC-175` Nr. 3 und 8, [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md), das Log `make gates` des Implementers (`gates3.log`) und der Stempel `.harness/state/gates-passed.*`.

## Verdikt

**Konform.** Kein HIGH, kein MEDIUM. Die DoD-Punkte 1 bis 5 sind erfüllt; jede Zusage von `SPEC-110` Nr. 18, `SPEC-139` Nr. 2 (zu `QueryPlus`), `SPEC-173` Nr. 8 und `SPEC-175` Nr. 8 hat eine Zeile mit Fänger oder ein Negativ mit Grund, Folge und Maß. Review F-1 ist geschlossen, F-2 steht mit Adresse Architect in §6, die Frage aus F-3 und §6 *Beleg am Binary* ist hier entschieden: der Beleg am Binary liegt, ein Fall in der Stufe `integration` ist nicht nötig. Die eigene Probe am gebauten Binary deckt sich mit Vertrag und Handbuch. Neun eigene Mutationen an Elementen, die Plan und Review nicht nennen, sind rot. `make gates` ist grün mit frischen Stufen `test` und `race` auf `7505d41d`. Offen bleiben zwei INFO (V-1, V-2) und die Closure-Pflichten des Planners (§2 Punkt 6 bis 9, §7, Ausgänge in §6).

## Eigene Läufe

Je Lauf ein Container aus dem Image `odata-recorder:test` (Toolchain, Module im Image), ohne Netz und ohne Mount, `--memory=4g --memory-swap=4g --cpus=4`, Quellstand `git archive 7505d41d` (`go.mod`, `go.sum`, `src`, `tests`) als Tar-Strom auf stdin, jede Mutation allein in einer Wegwerfkopie, jeder Lauf unter der Sperre des Hosts. Auf dem Host lief keine Toolchain; `make gates` und `make gegenproben` sind nicht gefahren (Auftrag). Host mit 20 Kernen, Last (1 min) zwischen 8,9 und 22,8 während der Läufe; Messender: der Verifier.

| Lauf | Ergebnis |
|---|---|
| 1. Probe am gebauten Binary: `go build -trimpath -buildvcs=false -ldflags="-s -w -X main.version=dev" ./src/bootstrap/main` (die Flags der Stufe `build`), `odata-recorder start` als eigener Prozess über Umgebungsvariablen; Ablage aus dem Aufbau `v2Aufbau` bzw. `v2GemischtAufbau` im Testprozess; eigene Testdatei im Scratchpad, nicht im Repo | Tabelle *Probe am Binary* unten; `gofmt` und `go vet` der Probe ohne Meldung |
| 2. Mutationen V1 bis V5, je `go test -count=1 -run "QueryPlus\|Doppelkonfiguration" ./src/bootstrap/` | je rot (Tabelle unten) |
| 3. Mutation V6, `-run "BuildQueryPlus"`; Mutation V7, das ganze Paket `urlparserv2` | je rot |
| 4. Mutation V8 (Achse Modus), `-run "Konfig\|Version\|Plus\|Doppel\|Hybrid\|Lade\|Modus\|Dienst\|Datei\|Start" ./src/bootstrap/`; Mutation V5b, `-run Doppelkonfiguration` | je rot |

**Beleg `make gates`** (Log des Implementers): `gates3.log` endet mit Exit 0, der Stempel nennt `7505d41d`, und der Hash des Arbeitsbaums (`tools/harness/working-tree-hash.sh`) gleicht dem Stempel; nach `7505d41d` kein Commit im Zweig. Frisch gelaufen, nicht aus dem Cache: die Stufe `test` (`pruefung test: ok` nach 307,8 s), die Stufe `race` (`pruefung race: ok` nach 422,6 s; `urlparserv2` 7,7 s, `src/bootstrap` 365,8 s, `tests/integration` 139,1 s), `build`, `handbuch` (`pruefung handbuch: ok`), `katalog` (`katalog: ok`), `lint`, `groessenmarke` (`Messung 820 von Marke 1800`), `test-image`, `migration-check`, `test-contract`, `test-determinism` (100 Läufe, 0 abweichend), `test-integration`, `zeichen`, `baseline-verify`, `docs-check`. Aus dem Cache (`CACHED`) kamen allein Vorstufen (`deps`, `pruefung`, `source`) und in der Stufe `handbuch` die im selben Lauf vorher gebaute Stufe `build`. Ein Nachlauf mit `--no-cache-filter` ist deshalb nicht nötig. Die Größenmarke ist nachgerechnet: `git diff --numstat 4577a4eb..7505d41d` über die elf Pfade des Blocks ergibt 820, gleich der Ausgabe.

## DoD

| Punkt | Urteil | Beleg |
|---|---|---|
| 1. Konfiguration: `SERVICE_QUERY_PLUS`, Feld `query_plus`, Werte `space` und `literal`, Satz je Service; anderer Wert und Version `4.0` sind `ODR-E2001` | erfüllt | Q1 bis Q5; eigene V1 bis V6 rot; am Binary Exit 1 mit den Zeilen nach `SPEC-110` Nr. 18 a, b, ohne den Wert, `DATA_DIR` nicht angelegt (Probe unten) |
| 2. Leser V2: `+` nach der Einstellung, ohne Angabe Leerzeichen; Pfad, `%2B` und Version `4.0` unverändert; am Binary belegt | erfüllt | Q6 bis Q13; eigene V7 rot; Probe am gebauten Binary unten (dazu die Probe des Reviews). Zur Frage in §6 *Beleg am Binary* unten |
| 3. Handbuch und Kataloge | erfüllt | Zeilen `SERVICE_QUERY_PLUS` und `SERVICES_FILE`, Kapitel `Pluszeichen in der Abfrage`: jede Aussage am Binary gesehen (unten); die Folge im Betrieb nennt Modus, Version und fehlende Einstellung als Bedingung, `%2B` und `literal` als Ausweg, Pfad, Name, die Modi `record` und `replay` und Version `4.0` als unverändert. `make handbuch-check` und `make katalog-check` liefen frisch im Gate-Lauf; der Schlüssel steht als Konstante in `konfig_version.go`, in `SPEC-110` Nr. 2 und 9, in `SPEC-324` und im Handbuch |
| 4. `make gates` grün | erfüllt | oben |
| 5. Review mit Report | erfüllt | `2026-12-02-slice-v2-query-plus-review`; Befunde unten |
| 6 bis 9. Closure-Notiz, Register, Ausgänge der Risiken, Paarungen | offen | Closure des Planners; §7 ist leer, die Häkchen in §2 fehlen |

## Review-Befunde

| Befund | Stand | Beleg |
|---|---|---|
| F-1 (LOW, Handbuch-Satz zu `record` und `replay` breiter als der Vertrag) | geschlossen | `ab2180cb`: der Satz nennt jetzt Aufzeichnen, Schwärzen und den Schlüssel des Abspielens, die die Abfrage nicht über den Leser des Mock lesen; deckt sich mit `SPEC-110` Nr. 18 c |
| F-2 (INFO, Lesart der Version falschen Typs) | weitergegeben, wie verlangt | §6 trägt die Zeile mit Ausgang *offen* und Adresse Architect (`AGENTS.md` §3.13); der Fänger (`TestQueryPlusFeld`, *Version falschen Typs*) liegt |
| F-3 (INFO, Q13 „am Binary“, Fänger im Testprozess) | hier entschieden | unten, *Beleg am Binary* |

**Beleg am Binary** (§6, Adresse Verifier). Der Liefer-Punkt 2 verlangt einen Beleg am Binary, keinen dauerhaften Fall in `tests/e2e`; der Beleg liegt: die Probe des Reviews und die eigene Probe unten, beide am gebauten Binary als eigener Prozess. Als dauerhafter Fänger trägt Q13: zwischen dem Test im Prozess und dem Binary liegen allein `main` und `start(ctx, os.Environ(), …)`, das dieselbe `LadeKonfiguration` und denselben `Build` ruft; dort steht keine Regel zu `+`, und HTTP-Adapter und Leser sind dieselben. Ein Fall in der Stufe `integration` ist nicht nötig. Der Wortlaut der Zeile Q13 („Am Binary im Modus `mock`“) nennt mehr als ihr Fänger fährt (`AGENTS.md` §3.11); V-1.

## Zusage · Fänger gegen den Vertrag

Gelesen gegen jeden Satz von `SPEC-110` Nr. 18 a bis d, `SPEC-139` Nr. 2 (Sätze zu `QueryPlus`), `SPEC-173` Nr. 8 a bis d, `SPEC-175` Nr. 3 und 8 und `SPEC-162` Nr. 2: jeder Satz hat eine Zeile in Q1 bis Q13 oder ein Negativ (N1 mit Maß 1 von 2 Lesarten, N2 mit 3 von 3 Lesern) mit Grund und Folge. Der Satz „beide werden in jedem Modus geprüft“ (Nr. 18, Nr. 2) hat keine eigene Zeile, wird aber gefangen: der Einzelschlüssel läuft in Q1 im Modus `record`, das Feld im Modus `replay`, die Wirkung in Q13 im Modus `mock`; V8 ist rot. Die gleichwertigen Mutanten (Ersetzung im Namen und in der ganzen Query) trägt `SPEC-173` Nr. 8 b; das Review hat sie unabhängig gelesen. Jede Zelle des Rasters nennt eine Nummer des Vertrags oder „gilt nicht“ mit Grund; die Zusatztabellen führen Lesart × Stelle und die Paare von Verstößen am selben Schlüssel.

Am Code: `plusWert` liegt allein am Aufruf von `dekodiere` für den Wert (`query.go`), Name und Pfad gehen nicht hindurch; `liesQueryPlus` meldet je Schlüssel genau einen Grund; `waehle` weist fremdes und an `4.0` nichtleeres `QueryPlus` vor der Ablage ab, der Eintrag `4.0` der Tabelle liefert in einer Tabelle denselben Satz, jeder V2-Dienst bekommt einen eigenen. Kein Port ändert seine Signatur, die Einstellung ist kein Element des Modells, die Wahl liegt im Root ([ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)).

**Eigene Mutationen** an Elementen, die Plan und Review nicht nennen (`AGENTS.md` §3.17; je ein Prozess, die Mengen sind ohne Zufall):

| Nr. | Zeile | Element | Mutation | Ergebnis |
|---|---|---|---|---|
| V1 | Q1 | NBSP am Rand (Nr. 18 a: Teil der Form, kein Leerraum) | `liesQueryPlus` entfernt Leerraum nach `strings.TrimSpace` (nimmt U+00A0 mit) | rot: `TestQueryPlusLesen`, Form *NBSP am Rand* an beiden Orten und allen vier Versionen |
| V2 | Q1 | `literal` (nicht `space`) an Version `4.0` | `nur für Version 2.0` allein bei `space` | rot: `TestQueryPlusLesen`, `literal` und `literal` mit Leerraum am Rand, Version ungesetzt und `4.0`, beide Orte |
| V3 | Q1 | Wortlaut des Grundes byte-gleich (Folge der Aufzählung) | Grund `… literal, space` | rot: `TestQueryPlusLesen`, jede ungültige Form |
| V4 | Q1, Nr. 18 d | Meldung ohne den Wert | Grund mit angehängtem Wert | rot: `TestQueryPlusLesen` |
| V5 | Q3 | nur Leerraum neben `SERVICES_FILE` ist ungesetzt, keine Doppelkonfiguration | Liste der fünf Schlüssel prüft den rohen Wert statt des Werts ohne Rand | rot: `TestDoppelkonfigurationWertformen` (*nur Leerraum*, je Schlüssel) |
| V5b | Q3 | wie V5, allein am Schlüssel `SERVICE_QUERY_PLUS` | roher Wert allein für diesen Schlüssel | rot: `TestDoppelkonfigurationWertformen`, `SERVICE_QUERY_PLUS` mit Leerzeichen, Tabulator, LF und CR allein |
| V6 | Q4 | `literal` an `4.0` und ohne Version in `Build` | Abweisung an `4.0` allein bei `space` | rot: `TestBuildQueryPlus`, `literal` an `4.0` und an leerer Version, je Modus `record`, `replay`, `mock` |
| V7 | Q6, Q7 | Parameter-Alias (`@p`) in `Sonstige` | Ersetzung für Namen mit `@` ausgelassen | rot: `TestPlusLesartAnJederStelle`, `@p` an jeder Stelle und Lesart |
| V8 | Nr. 18 Satz 1 („in jedem Modus geprüft“) | Modus `record` | Einzelschlüssel allein gelesen, wenn der Upstream keine Pflicht ist (nicht in `record`) | rot: `TestQueryPlusLesen`, Einzelschlüssel (die Umgebung des Falls liegt im Modus `record`): fehlend, leer und `space` an `2.0` tragen kein `space`, `space` und `literal` an `4.0` und ohne Version melden nichts |

## Probe am Binary

Modus `mock`, Ablage aus Aufnahme und Import der Referenzdienste. Andere Elemente als die Probe des Reviews: mehrere `+` in einem Wert, zwei hintereinander, `%2B` und `%2b` an jeder Stelle des Ausdrucks, zwei Klauseln von `$orderby`, `$top`, `$inlinecount`, Schlüssel mit `+` im Pfad, `literal` mit Leerraum am Rand, NBSP, `true`, `LITERAL`, Modus `record`, `replay`, `hybrid`, Leerraum allein neben `SERVICES_FILE`, mehrere Verstöße in der Datei.

| Fall | ohne Einstellung und `space` | ` literal\t` (Leerraum am Rand) |
|---|---|---|
| `$filter=Name+eq+'Bolt'`, `Name++eq++'Bolt'`, `Name+eq+'Bolt'+or+Id+eq+1` | 200, Ergebnis wie mit `%20` | 400 `ODR-E6005` |
| `$filter=Name%2Beq%2B'Bolt'`, ebenso `%2b` | 400 `ODR-E6005` | 400 `ODR-E6005` |
| `$orderby=Name+desc,Id+asc`; `$top=1&$orderby=Id+desc`; `$inlinecount=allpages&$filter=Id+eq+2` (`__count` 1) | 200 | 400 `ODR-E6005` |
| `$orderby=Name%2Bdesc`; `$top=+1` | 400 `ODR-E6005` | 400 `ODR-E6005` |
| `$filter=Name%20eq%20'Bolt'` | 200 | 200 |
| Pfad `/Products(+2)`; `/Products(2)` | 400 `ODR-E6005`; 200 | dieselben |

| Fall | beobachtet |
|---|---|
| `SERVICES_FILE` mit `2.0` (ohne, `space`, `literal`) und `4.0` | V2 liest `Id+eq+1` und `Id+desc` nach seiner Einstellung (200, 200, 400); V4 in allen drei gleich: `+` 400 `ODR-E6005`, `%20` 200; `Id%20eq%20%2B1` an beiden 400 |
| Start mit NBSP vor `space`, `LITERAL`, `true` an `2.0` | Exit 1, allein `ODR-E2001 SERVICE_QUERY_PLUS: Wert nicht in der Aufzählung: space, literal`, `DATA_DIR` nicht angelegt |
| `literal` ohne Version; `space` an `4.0` im Modus `record` | Exit 1, allein `ODR-E2001 SERVICE_QUERY_PLUS: nur für Version 2.0`, `DATA_DIR` nicht angelegt |
| `literal` an `2.0` im Modus `hybrid` | Exit 1, allein die Zeile von `MODE` (Nr. 17 b) |
| nur Leerraum an `4.0`; `literal` an `2.0` im Modus `replay`; nur Leerraum in `SERVICE_QUERY_PLUS` neben `SERVICES_FILE` mit `literal` an Eintrag 1 | startet |
| Datei: Zahl an Eintrag 0 (`4.0`), `plus` an Eintrag 1 (`2.0`) | Exit 1, zwei Zeilen: `SERVICES_FILE[0].query_plus: muss eine Zeichenkette sein`, `SERVICES_FILE[1].query_plus: Wert nicht in der Aufzählung: space, literal` |
| Datei: `literal` an einem Eintrag ohne Version an Stelle 1 | Exit 1, `SERVICES_FILE[1].query_plus: nur für Version 2.0` |

Jede Beobachtung deckt sich mit `SPEC-110` Nr. 18, `SPEC-173` Nr. 8 c (die Grammatik von `$top` weist Leerzeichen und `+` gleich ab) und mit dem Handbuch. Die NBSP der Probe entstand aus Bytewerten (`"\xc2\xa0"`); die Probedatei ist auf Rohbytes gegengelesen (kein U+00A0 im Text, `AGENTS.md` §3.18).

## Findings

| ID | Kategorie | Befund | Adresse |
|---|---|---|---|
| V-1 | INFO | Zeile Q13 in §3 nennt „Am Binary im Modus `mock`“; ihr Fänger fährt den Composition Root im Testprozess (`LadeKonfiguration`, `Build`, HTTP), nicht das Binary (`AGENTS.md` §3.11). Der Liefer-Punkt trägt (oben, *Beleg am Binary*); der Wortlaut der Zeile und der Ausgang der Zeile *Beleg am Binary* in §6 (*entschieden* mit Verweis auf diesen Bericht) gehören in die Closure. | Planner |
| V-2 | INFO | `src/bootstrap/export_test.go` (§3, Tabelle der Dateien; 10 Zeilen im Diff) steht nicht im Block der Größenmarke. Mit ihm ist die Messung 830 statt 820 von 1800; die Marke bleibt unberührt. Ob der Pfad in den Block gehört, entscheidet die Closure. | Planner |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 0 |
| LOW | 0 |
| INFO | 2 |

**Übergabe:** an den Planner (Closure, V-1, V-2). Die Verifikation ersetzt kein Review.
