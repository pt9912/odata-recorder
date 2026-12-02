# Review-Report: slice-v2-filter-funktionen-modell — 2026-12-02

**Review-Art:** Code — geprüft gegen Plan, Vertrag, Entscheidungen und Hard Rules, nicht gegen die DoD.

**Gegenstand:** `git diff 6f4196d5..45b06bd0` (Zweig `slice-v2-filter-funktionen-modell`; Start `c7155e2e`, Code `05011559`, `c0ca41bb`, `45b06bd0`; `36455a15` ist der Stempel von `main` vor dem Start und nicht Teil des Slice).

**Skill:** `.harness/skills/reviewer.md` @ `c3741274` ·
**Modell:** claude-opus-5-5 · **Datum:** 2026-12-02

> **Zitier-Form** *(dieser Block bleibt stehen — er ist Norm, kein
> Ausfüll-Hinweis)*. Dieser Report friert ein; was er zitiert, bewegt sich
> weiter. Deshalb: **Kennung, nicht Adresse** — `slice-<Kennung>` statt seines
> Lifecycle-Pfads, `make <target>` statt eines Links auf die Sensor-Datei, eine
> Baseline-Stelle als Tag und Pfad in Inline-Code statt als Link. Ein `pfad`-Feld
> auf den geprüften Gegenstand ist davon nicht betroffen.

**Eingangs-Kontext:**

- Plan `slice-v2-filter-funktionen-modell` (§1, §3 mit F1 bis F16, N1, N2, Mutationstabelle, Mengen, Prüfgrenzen und Messung, §4, §6 mit Raster und Zusatztabelle)
- `SPEC-165` Nr. 1, 2, 4, 5; `SPEC-167` Nr. 2, 3, 3 e, 4 d, 7; `SPEC-191` Nr. 2 b, 2 c, 2 d und *Ungeprüft*; `SPEC-196` Nr. 4 e; `SPEC-170` Einleitung; `SPEC-190` Nr. 3 g
- [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) mit den Bedingungen (a) bis (d)
- `LH-FA-17`, `LH-FA-08`, `LH-QA-02`, `LH-QA-04`, `LH-FA-14`, `LH-RB-01`
- `AGENTS.md` (Hard Rules, besonders §3.7, §3.9, §3.11, §3.12, §3.13, §3.15, §3.16, §3.17, §3.18)
- vorige Reviews am Modul: `2026-12-01-slice-race-laufzeit-modell-review`, `2026-12-01-slice-v2-rundlauf-review`

**Läufe dieses Reviews:** ein Container, ohne Netz, ohne Mount, `--memory=4g --memory-swap=4g --cpus=4`, unter der Sperre des Hosts; Image `odata-recorder:test` (Stufe `test`, Go 1.27.1, Modul-Cache im Image), darin eine Kopie von `45b06bd0` (`git archive`, nur `go.mod`, `go.sum`, `src`); je Mutation eine Datei getauscht und danach zurückgesetzt; je Lauf `go test -count=1` über die neuen und geänderten Tests von `src/hexagon/model` und über das ganze Paket `src/hexagon/services/mock`. Host mit 20 Kernen, Load Average (1 min) 1,64 vor und 4,50 nach dem Block; Messender: der Reviewer. Kein Lauf unter dem Detektor (F15 und seine Rate 20 von 20 sind nicht nachgemessen), kein `make gates`, kein `make gegenproben`; `make docs-check` ist über diesen Report gefahren.

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Das akzeptierte Negativ (1) über U+FFFF nennt sein Maß über den Eingaberaum (16384 von 1048576 Codepunkten), nicht über die ungefangene Klasse: über U+FFFF ändern 307 Codepunkte unter `unicode.ToLower` und 307 unter `unicode.ToUpper` ihren Wert, die Stichprobe trifft je 6 davon (Zählung des Reviewers, Go 1.27.1). Die Folge „eine Abbildung, die nur einzelne Codepunkte jenseits der BMP auslässt, bliebe grün“ ist zu eng: R11 lässt einen ganzen Block aus (`toupper` auf Osage klein, U+104D8 bis U+104FB, 36 Codepunkte), und `TestFunktionFallabbildung` bleibt grün; wer den Plan liest, nimmt einen Schutz gegen das Auslassen einer Schrift an, den der Test nicht hat. | `AGENTS.md` §3.15, §3.17 | `docs/plan/planning/in-progress/slice-v2-filter-funktionen-modell.md` · „Folge: eine Abbildung, die nur einzelne Codepunkte jenseits der BMP auslässt, bliebe grün“ | ja — `make test` mit der Mutation R11 bleibt grün | Maß des Negativs über den Eingaberaum statt über die ungefangene Klasse |
| F-2 | LOW | Vertrag (`SPEC-165` Nr. 5 „keiner geht selbst über den Baum“) und Kommentar sagen zu, dass Interpreter und Mock-Dienst die Namen allein über `FilterNamen` sammeln; die Fänger F3 und F4 werden nur rot, wenn ein eigener Gang das Argument einer Funktion auslässt. Ein zweiter, vollständiger Gang bliebe grün; heute verhält er sich gleich, und die Wirkung entstünde erst bei einem weiteren Knoten der Welle (Bedingung d von [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md), `BEO-REPO/regel-in-zwei-adaptern-ohne-sensor`). | `AGENTS.md` §3.11, §3.16 | `src/hexagon/model/filter_ast.go` · „Interpreter und Mock-Dienst sammeln die Namen allein hier.“ | nein — eine Strukturzusage; kein Verhaltenstest trennt sie | Strukturzusage ohne Fänger |
| F-3 | INFO | Bewertung der offenen Lesart für den Architect (§6, *Lesart*): sie trägt. `SPEC-167` Nr. 7 („auch hier entscheidet der erste Fund der Folge von Nr. 3“) mit Nr. 3 („die Kinder eines Knotens vor seiner eigenen Regel“) deckt den Namen als Regel des Knotens; der Bestand prüft den `Op` von `FilterVerknuepfung` ebenso erst nach beiden Operanden samt `verlangeWahrheit`, und die Auswertung (`verknuepfeWerte`) ebenso nach beiden Werten, wie es der Code jetzt für die Funktionen tut. Unterscheidbar ist die Folge allein an einem von Hand gebauten Baum (kein Leser liefert einen fremden Namen); ein Client sieht keinen Unterschied. Die Zusatztabelle des Rasters führt das Paar „Verstoß im Argument × falscher Name oder `nil`“ nicht; der Fänger dazu besteht (`TestFunktionProgrammfehler`, Mutation F9d; R12 unten zeigt, dass F7 die Folge der Klassen hält). | `AGENTS.md` §3.12, §3.16 | `src/hexagon/model/filter_typ.go` · „Der Name der Funktion ist die Regel des Knotens und folgt auf die Argumente“ | ja — `make test` | — |
| F-4 | INFO | Die neue Hilfe in `export_test.go` lockert nichts: sie liegt allein im Test-Binary des Pakets, erweitert die Schnittstelle des Produktcodes nicht, und `.golangci.yml` ist im Diff unverändert; sie ruft `filterWert` ohne Abweichung. Die Fänger F10 bis F12 umgehen über sie die Typprüfung, F13 und F14 laufen über `FuehreAus`; der Pfad steht in §3 und im Block, die Messung ergibt 1259 Zeilen gegen die Marke 2300. | `AGENTS.md` §3.2, §3.14 | `src/hexagon/model/export_test.go` · „func FilterWert(a FilterAusdruck, e Entity) (Wert, error) { return filterWert(a, e) }“ | ja — `make lint`, `make groessenmarke` | — |
| F-5 | INFO | `TestRedigiertImArgument` setzt den Namen im Argument stets an die erste Stelle der Namensliste; R8 (nur der erste Name zählt) bleibt in ihm grün und wird im Bestand rot (`TestRedigiertInOptionen`, „Verknüpfung rechts“, „Tiefe 3“). Beide Tests treffen denselben Wächter `redigiertFrei`, also kein Paar zweier Wächter; benannt ist allein, dass die Achse „Stelle in der Liste“ für F4 an einem älteren Test hängt. | Maintainability | `src/hexagon/services/mock/filter_namen_test.go` · „Links: a, Rechts: unbekannt“ | ja — `make test` | Element einer Menge nur auf einer Achse geführt |
| F-6 | INFO | Für den Merge mit `main`: dort liegt `CO-040` seit `2b034eb4` unter `carveouts/done/`, und `slice-metadata-xml-typen` ist gemergt (weitere Tests im Paket `model`). Der Plan verlinkt `CO-040` viermal unter dem alten Pfad und nennt es in §6 *aktiv*; die Zeile des Pakets `model` unter dem Detektor ist ohne die Tests des anderen Slice gemessen. | `AGENTS.md` §3.9 | `docs/plan/planning/in-progress/slice-v2-filter-funktionen-modell.md` · „im Paket unter [CO-040]“ | ja — `make docs-check` nach dem Merge | — |
| F-7 | INFO | Bedingung (a) von [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) („seine Regeln nennen weder `2.0` noch V2“) hält am Code; `SPEC-165` Nr. 4 nennt die Menge aber „die Zeichenketten-Funktionen von OData V2“. Der Satz stammt aus dem Vertrag vor dem Code (der Diff ändert in dem Absatz nur den *Stand*); ob er als Herkunft oder als Regel gilt, entscheidet der Architect. | [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) | `spec/spezifikation.md` · „die Zeichenketten-Funktionen von OData V2“ | nein | — |

## Mutationen dieses Reviews

Je Mutation ein Lauf, 1 von 1 (die Mengen sind ohne Zufall). R5, R6, R8, R11 und R12 liegen an Elementen, die die Mutationstabelle des Implementers nicht nennt.

| Nr. | Zeile | Mutation (Produktcode) | Ergebnis |
|---|---|---|---|
| N0 | — | keine | `model` und `mock` grün |
| R1 | F6 | `funktion1` liefert die Klasse `null` statt Text | `TestFunktionTypImElternknoten` rot |
| R2 | F6 | `funktion2` liefert die Klasse `null` statt Wahrheit | `TestFunktionTypImElternknoten` rot |
| R3 | F5 | `argument` nimmt auch Wahrheit an | `TestFunktionArgumentKlasse`, `TestFunktionFolge`, `TestFunktionProgrammfehler`, `TestFunktionTypImElternknoten` rot |
| R4 | F14 | Auswertung: Art von `Zweites` nicht geprüft | `TestFunktionArgumentArt` rot |
| R5 | F9 | `funktion1Wert`: `null` vor der Prüfung des Namens | `TestFunktionAuswertungProgrammfehler` rot |
| R6 | F9 | `funktion2Wert`: `null` vor der Prüfung des Namens | `TestFunktionAuswertungProgrammfehler` rot |
| R7 | F2, F3, F4 | `FilterNamen` lässt eine Funktion im Argument von `FilterFunktion1` aus | `TestFilterNamen`, `TestFilterFunktionEigenschaftFehlt`, `TestFunktionGleichzeitig`, `TestRedigiertImArgument` rot |
| R8 | F4 | `redigiertFrei` prüft nur den ersten Namen des Filters | `TestRedigiertInOptionen` rot (Bestand), `TestRedigiertImArgument` grün (F-5) |
| R9 | F11 | `trim` ohne U+0085 | `TestFunktionTrim` rot |
| R10 | N (1) | `tolower` über U+FFFF nur an den Stichproben | grün — wie das Negativ sagt |
| R11 | F10 | `toupper` lässt U+104D8 bis U+104FB aus | grün (F-1) |
| R12 | F7 | `funktion2`: Klasse von `Erstes` erst nach dem Teilbaum von `Zweites` | `TestFunktionFolge`, `TestFunktionProgrammfehler` rot |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/hexagon/model/filter_ast.go`, `filter_typ.go`, `filter_funktion.go`, `abfrage.go`, `abfrage_filter.go` | geprüft, ohne Befund außer F-2 und F-3: [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) (a) kein Name und kein Zweig nach der Version im neuen Code, (b) kein Leser und kein Schreiber der Version `4.0` geändert, (c) ein Modell und ein Interpreter, (d) jeder der drei Gänge über den Baum (`knoten`, `filterWert`, `filterNamen`) führt beide Knoten; `null` nach `SPEC-191` Nr. 2 d (Funktion1 `null`, Funktion2 unbekannt, jedes Argument ausgewertet, `redigiert` nach `null` ist `ErrUngueltig`) |
| Sammelstelle der Namen | geprüft, ohne Befund außer F-2: Fallunterscheidungen über `FilterAusdruck` im Produktcode allein in `filter_typ.go`, `abfrage_filter.go`, `filter_ast.go`; `FilterNamen` gerufen allein von `abfrage.go` und `services/mock/deuten.go`; `Optionen.Filter` sonst nur auf `nil` geprüft (`lesen.go`, `schreiben.go`) |
| `LH-QA-04` in der Auswertung | geprüft, ohne Befund: die Fehler der Funktionen tragen feste Texte, keinen Wert; `redigiert` ist an jeder der neun Argumentstellen, vor und nach `null`, `ErrUngueltig`; der Mock prüft vor `FuehreAus` über `FilterNamen` |
| `src/hexagon/services/mock/deuten.go` | geprüft, ohne Befund außer F-5 |
| Tests unter `src/hexagon/model` und `src/hexagon/services/mock` | geprüft, ohne Befund außer F-1 und F-5: Generatoren mit Zählprüfung, Orakel ohne Code des Pakets; `é` liegt als U+00E9 vor (Rohbytes gegengelesen in `filter_funktion_test.go`), kein unsichtbares Zeichen in den neuen Dateien |
| `src/adapters`, `tests/` | nicht im Diff; Leser der Version `4.0` unverändert |
| `spec/spezifikation.md` | geprüft, ohne Befund außer F-7: die *Stand*-Sätze entfallen, wo das Gelieferte sie trägt; `SPEC-165` Nr. 4 nennt den Leser der Version `2.0` weiter |
| Plan, Roadmap, Commits | geprüft, ohne Befund außer F-1 und F-6: §6 führt die Rückgaben mit Ausgang *offen* und Adresse; jede Commit-Nachricht nennt `LH-FA-17` und `LH-FA-08` |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 1 |
| LOW | 1 |
| INFO | 5 |

**Finding-Klassen dieses Laufs:** Maß des Negativs über den Eingaberaum statt über die ungefangene Klasse · Strukturzusage ohne Fänger · Element einer Menge nur auf einer Achse geführt

## Verdikt

**Merge-blockierend:** ja — F-1 (MEDIUM); F-2 ist LOW, F-3 geht als Bewertung an den Architect.

**Übergabe:** Findings gehen an den Implementer; F-3 und F-7 an den Architect; die Finding-Klassen gehen in die Slice-Closure §7 und von dort in den Zähler. Der Report ersetzt keine Verifikation.
