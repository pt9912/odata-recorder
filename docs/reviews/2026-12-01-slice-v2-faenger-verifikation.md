# Verifikation: slice-v2-faenger — 2026-12-01

**Frage:** Bauen wir es richtig? Geprüft gegen den Plan (DoD, Tabelle F01 bis F09) und die Spezifikation, nicht gegen den Bedarf.

**Gegenstand:** `git diff 71add0e7..073188f8` (Zweig `slice-v2-faenger`).
**Rolle:** Verifier, ein Lauf · **Modell:** claude-sonnet-5-5.

**Eingang:** Plan `slice-v2-faenger` (§1 bis §6, Bericht des Implementers in §3), Review `2026-12-01-slice-v2-faenger-review` (F-1 bis F-3), `SPEC-162` Nr. 6 und 7, `SPEC-164` Nr. 3 und 4, `SPEC-172` Nr. 3, `SPEC-173` Nr. 1, 3 bis 6, `SPEC-122`, [ADR-0011](../plan/adr/0011-versionierter-adapter-fuer-odata-v2.md), die Absätze *Akzeptierte Negative nach der Verifikation* der drei Geber.

## Verdikt

**Konform.** Die Liefer-Punkte der DoD sind erfüllt, die drei Befunde des Reviews sind geschlossen, der Produktcode ist unverändert, `make gates` ist grün, `test` und `race` sind frisch grün. Kein Befund mit Kategorie HIGH, MEDIUM oder LOW. Offen sind allein die Closure-Pflichten des Planners.

## Eigene Läufe

Alle Läufe unter der Sperre des Hosts. Mutationen auf Wegwerfkopien im Scratchpad (nur lesend eingehängt, Arbeitskopie im Container), Image `odata-recorder:race`, `--network none --memory=4g --memory-swap=4g --cpus=4`, `go test -count=1` ohne Detektor, ein Prozess je Mutation. `make gegenproben` ist nicht gefahren.

| Lauf | Ergebnis | Last des Hosts (1 Minute) vor und nach |
|---|---|---|
| `make gates` | Exit 0; die Stufen `test` und `race` kamen aus dem Cache (`CACHED`) | 4,6 und 5,5 |
| `make test` mit `--no-cache-filter test` | grün, Stufe frisch (290,0 s) | 4,3 und 5,3 |
| `make test-race` mit `--no-cache-filter race` | grün, Stufe frisch (366,2 s) | 5,3 und 4,7 (dazwischen über 12) |
| `make groessenmarke` (Teil von `make gates`) | Messung 467 von Marke 1000; eigene Zählung mit `git diff --numstat` über die Pfade des Blocks: 467 | — |
| Grundlinie der Wegwerfkopie (`urlparserv2`, `jsoncodecv2`) | grün | — |

Laufzeit unter dem Detektor (frischer Lauf): `jsoncodecv2` 58,7 s, `urlparserv2` 6,4 s. Beide liegen weit unter der Schwelle von 450 s aus `SPEC-122` Nr. 5. Die Zahlen sind höher als die im Plan genannten (40,0 s und 3,7 s); hier laufen alle Pakete zugleich unter fremder Last, ein Gewinn oder Verlust folgt daraus nicht.

## DoD

| Punkt | Urteil | Beleg |
|---|---|---|
| 1. Kreis in `BaseType` (F01, F02) | erfüllt | `v2N1Kreis` führt Ringlängen 1 bis 12, Anhänge 0 bis 4, jeden Abstand zum Typ des Sets, drei Formen des Bodys (180 und 1170, Zählprüfung im Test); Mutanten der Geber und eigene rot |
| 2. Rangfolgen des URL-Lesers (F03 bis F05) | erfüllt | Teilezahl 2 bis 16 mit jedem geordneten Stellenpaar; Zählung 1525 Paare und 75 Einzelverstöße getrennt; Formen und Paare je Stelle über und an der Grenze; Mutanten rot |
| 3. Filter-Leser (F06 bis F08, F09 als Negativ) | erfüllt | Mutanten rot, mit der einen äquivalenten Mutante aus §6; F09 trägt Grund, Folge und Maß |
| 4. `make gates` grün | erfüllt | eigener Lauf, siehe oben; der Plan selbst nennt keinen Gate-Lauf des Implementers |
| 5. Review mit Report | erfüllt | Report liegt vor, F-1 bis F-3 geschlossen (unten) |
| 6. Doku-Update | erfüllt | in `spec/spezifikation.md` allein `SPEC-162` Nr. 7 und die Zeile der Historie; der Wortlaut deckt den Code (`leseOrderBy`: erst `(` und `/`, dann die Zahl, dann die Elemente) und lag vor dem ersten Code-Commit (`912d7014` vor `0fa3ffdf`) |
| 7 bis 11. Closure-Notiz, Register, Ausgänge der Risiken, Paarungen | offen | Closure des Planners; §7 ist leer |

Die Häkchen in §2 sind noch nicht gesetzt.

**Closure-Trigger (§5):** je Zeile F01 bis F08 Mutant des Gebers und Mutation an einem nicht genannten Element rot: erfüllt. Die Ausnahme (`-iNf` allein im Fall `-INF` von `laufLiteral`) ist äquivalent und in §6 geführt; das Review hat die Äquivalenz bestätigt.

## Mutanten der Geber, nachgefahren

34 Mutanten, alle rot am Zieltest.

| Zeile | Mutanten | Roter Test |
|---|---|---|
| F01 | Markierung bei 4 Einträgen geleert (Leser kehrt nicht zurück) | `TestVertrag`, N1 |
| F02 | Kreisprüfung vor der Suche nach dem Typ des Sets | `TestVertrag`, N1 |
| F03 | Rückkehr nach `literal_typ` ab Teil 2, bei mehr als 2 Teilen, am dritten Teil | `TestSchluesselLiteralPaar` |
| F04 | leeres und doppeltes Element in `$select` vor der Zählung | `TestRangElementzahl` |
| F05 | Zählung hinter der Schleife; Zählung bei leerem Element übergangen; Richtung `up` vor der Zählung | `TestRangElementzahl` |
| F06 | kein Aufruf für `null`; `false`; `INF` und `NaN`; `and`, `or`, `eq`; `_` am Anfang; Nicht-ASCII am Anfang | `TestFlAufrufWortlaeufe` |
| F07 | die 15: Hex-Ziffer nimmt `g`, `G`, `:`, `/`, `@`, `g` bis `w`; Ziffer an Stelle 0 von Datum und Uhrzeit; Trenner von Guid, Datum (zweimal) und Uhrzeit; Ziffer nimmt `:`, `/`, U+0663 | `TestFlV4FormPositionen` |
| F08 | `-iNf` als `-INF` im Test des Literal-Laufs; `+INF` und `-NaN` als `literal_typ` | `TestFlInfNanSchreibweise` |

## Befunde des Reviews: geschlossen?

Aufgelöst gegen die Klasse (`AGENTS.md` §3.17). Die sieben im Review grün gesehenen Mutanten sind nachgefahren: alle rot.

| Befund | Klasse | Eigene Mutationen an Elementen, die weder Plan noch Review nannten | Urteil |
|---|---|---|---|
| F-1 | Ersetzung je Stelle der Form von V4 | rot: `~` als Hex-Ziffer; `=` als Trenner der Guid an Stelle 23; Buchstabe `O` als Ziffer der Minute; `+` als Trenner des Datums an Stelle 4 | geschlossen |
| F-2 | Formen und Paare der Elemente gegen die Zahl | rot: führender Leerraum und `a.b` in `$select` vor der Zählung; Wort hinter dem Namen (`mul`) und überlanger Name an der ersten Stelle in `$orderby`; derselbe Name im Abstand 2 | geschlossen |
| F-3 | Wortläufe vor `(` mit benannter Prüfgrenze | rot: `TrUe`; `@` mit einem Zeichen jenseits von ASCII; Lauf mit U+0663 am Ende; Lauf mit `..`; Lauf aus U+00E4 mit `#` | geschlossen; die Prüfgrenze steht in §3 mit Grund und Folge |

Weitere eigene Mutationen außerhalb der Befunde, alle rot: F01 ein Kreis mit 13 besuchten Typen gilt als abgeleitet; F02 der Typ des Sets wird nach 11 besuchten Typen nicht erkannt; F03 Rückkehr bei 9 Teilen am fünften und `zu_lang` als `literal_typ` bei 13 Teilen am ersten; F08 `+Inf` und `-nan` als `literal_typ`.

Zwei Mutationen blieben grün, beide ohne Befund:

- Derselbe Name im Abstand 3 vor der Zählung als `wert` (ganzes Paket grün): jenseits der benannten Prüfgrenze von F04 (drei Abstände: 1, 2, 128).
- Der Datums-Trenner an Stelle 7 nimmt das Byte `0xE2`: äquivalent. Der Leser nimmt nur gültiges UTF-8, hinter `0xE2` stehen zwei Folgebytes, und die Prüfung der zwei Ziffern dahinter scheitert in jedem Fall.

Gesamt: 22 eigene Mutationen, 20 rot.

## Produktcode

Unverändert. Außerhalb von `_test.go`-Dateien ändert der Diff nur `src/hexagon/ports/outbound/outboundtest/` (zwei Dateien der Vertragssuite), den Plan, den Review-Report und die Spezifikation. `outboundtest` wird von keiner Datei ohne Endung `_test.go` importiert und geht nicht in das Binary.

## Plan gegen Code

| Stelle | Plan | Code | Urteil |
|---|---|---|---|
| §3 Dateitabelle | fünf Dateien geändert, `fl_konstrukte_test.go` nicht | ebenso | deckt sich |
| §3 Tabelle *Zusage · Fänger* | F01 bis F08 mit Mengen | die Zählprüfungen der Tests nennen dieselben Zahlen (180, 1170, 1525, 75, 2720, 9234, 1950, 39319, 414, 25704, 32) und laufen grün | deckt sich |
| §3 F09 | akzeptiertes Negativ, kein Fänger | kein neuer Fänger | deckt sich |
| §1 Abgrenzung | kein Produktcode, keine Spezifikation durch den Implementer | eingehalten; die Spezifikation ändert allein der Commit des Architect | deckt sich |
| Größenmarke | 1000 | 467 | unter der Marke |

## Hinweise an den Planner

| ID | Kategorie | Hinweis |
|---|---|---|
| V-1 | INFO | §3 *Dateitabelle* führt `spec/spezifikation.md` nicht; Kopf, §1 und DoD nennen die Änderung. |
| V-2 | INFO | [welle-odata-v2](../plan/planning/done/welle-odata-v2.md) §5 führt die Rückgabe zu `SPEC-162` Nr. 7 noch als *offen* (in §6 des Plans mit Adresse Planner geführt). |
| V-3 | INFO | Vor `done/`: jedes Risiko in §6 mit Ausgang *offen* braucht seinen Ausgang, die Häkchen in §2 und §7 fehlen. |

## Grenzen dieser Verifikation

Nicht gefahren sind `make gegenproben` und die 54 und 27 Mutationen des Implementers als Ganzes; nachgefahren sind die oben genannten. Ein eigenes Probe-Paket über die Klassen ist nicht gebaut. Die Raten entfallen: alle Zeilen haben die Klasse `andere`, jede Mutation ist in einem Prozess gelaufen.
