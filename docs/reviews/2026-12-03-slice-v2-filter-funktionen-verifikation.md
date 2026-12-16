# Verifikation: slice-v2-filter-funktionen — 2026-12-03

**Frage:** Bauen wir es richtig? Geprüft gegen den Plan (DoD, Tabelle *Zusage · Fänger* F1 bis F19 und N1 bis N4, Raster und Zusatztabellen in §6) und den Vertrag, nicht gegen den Bedarf.

**Gegenstand:** Zweig `slice-v2-filter-funktionen` bei `6b8a2678` (Basis `6247f16a`); Produktcode `src/adapters/driven/odata/urlparserv2/filter.go`, Tests des Pakets, `src/bootstrap/` (Tests), `tests/integration/` (Rundlauf und Referenzdienst V2), Handbuch, Spezifikation.
**Rolle:** Verifier, ein Lauf · **Modell:** claude-sonnet-5-5.

**Eingang:** Plan `slice-v2-filter-funktionen` (§1 bis §6, §3 mit Tabellen, Mengen, Mutationen, Raten und Negativen), Review `2026-12-03-slice-v2-filter-funktionen-review` (M10 als MEDIUM, LOW 1 und 2, INFO), Fix `6b8a2678`, `SPEC-173` Nr. 9 a bis h, `SPEC-165` Nr. 4, `SPEC-170` Nr. 2 und 3, `SPEC-196` Nr. 4 e, `SPEC-191` Nr. 2 d und *Ungeprüft*, `SPEC-164`, `SPEC-127` Nr. 10, [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md), der Stempel `.harness/state/gates-passed.*`.

## Verdikt

**Nicht bestanden, ein MEDIUM (V-1), sonst konform.** Der Code folgt dem Vertrag; DoD 1 und 3 sind erfüllt, DoD 2 ist zur Hälfte erfüllt und zur Hälfte mit Adresse offen (F19), DoD 4 ist belegt. Die Fixrunde zu M10 ist wirksam: `TestFlFunktionKommaFehlt` hat Menge 96 und fängt die Klasse. Offen ist eine Lücke derselben Bauart in der Zeile F12: der Fänger der Tiefe führt von den sechs Namen nur `tolower` und `startswith`; drei eigene Mutationen an `trim`, `toupper` und `substringof` blieben grün. Mit dem Fix von V-1 (eine Schleife über die sechs Namen) ist der Slice für die Closure bereit. F6 und F19 stehen als offene §6-Zeilen mit Adresse Architect bzw. User und sind hier kein Befund; die DoD-Haken zu F19 bleiben offen.

## Eigene Läufe

Alle Läufe in Containern ohne Netz, `--memory=3g --memory-swap=3g --cpus=4`, je unter der Sperre `/tmp/odata-recorder-heavy.lock`, Container und Wegwerf-Images danach entfernt; Mutationen allein in Kopien im Scratchpad, nie im Arbeitsbaum. Last (1 min) des Hosts während der Läufe zwischen 11 und 38 (anderer Betrieb auf dem Host); Messender: der Verifier.

| Lauf | Ergebnis |
|---|---|
| `docker build --no-cache-filter test --target test` (Stufe von `make test`, `pruefung test`: `gofmt`, `go vet`, Unit-Tests) | `pruefung test: ok`, 324,7 s, **frisch**; aus dem Cache nur die Werkzeug-Stufen `deps` und `pruefung` (Bau des Prüfprogramms) |
| `docker build --no-cache-filter race --target race` (Stufe von `make test-race`) | `pruefung race: ok`, 410,3 s, **frisch**; `urlparserv2` 8,1 s, `urlparser` 59,9 s, `csdlv2` 195,7 s, `sqlite` 167,3 s; aus dem Cache nur `deps` und `pruefung` |
| `make groessenmarke` | `ok, Messung 975 von Marke 2300` (Stufe `groessenmarke` aus dem Cache, die Messung selbst frisch) |
| Mutationen V1 bis V7 und F15 | Tabellen unten |
| `make docs-check` | nach dem Schreiben dieses Reports gefahren, Ergebnis unten |

**Beleg `make gates`** (nicht selbst gefahren, Auftrag): der Stempel `.harness/state/gates-passed.diffsha` (`1c31c8c4…`) gleicht dem Hash des Arbeitsbaums (`tools/harness/working-tree-hash.sh`) bei `6b8a2678`; der Stempel entstand um 07:22:41, der Fix-Commit um 07:22:58 ohne Inhaltsänderung dazwischen. Der Stempel trägt als Beleg, was der Implementer zugesagt hat; `build`, `lint`, `handbuch`, `katalog`, `a-check`, `test-integration`, `test-contract`, `test-security`, `test-image` und die übrigen Stufen sind hier nicht neu gefahren und nur über den Stempel belegt (`CACHED`-Frage für sie offen). Frisch von mir gesehen: `test`, `test-race`, `groessenmarke`. `make test-integration` und `make test-contract` fuhr ich nicht (Auftrag); `TestV2Funktionen`, `TestV2FunktionMaskiert` und `TestV2Kompat` laufen im Stempel mit.

## DoD

| Punkt | Urteil | Beleg |
|---|---|---|
| 1. Leser V2 liefert die Funktionen an jeder Stelle, jede andere bleibt `filter`, Fehlformen und Rang nach dem Vertrag | erfüllt | F1 bis F14, F16; `filter.go` (`funktionsname`, `aufruf`, Feld `komma`, Fall `tokKomma`) gegen `SPEC-173` Nr. 9 a bis g gelesen; eigene Mutationen unten |
| 2. Am Binary: Rundlauf V2 je Funktion; Funktion über redigierter Property ergibt `ODR-E9001` | **zur Hälfte offen, adressiert** | erste Hälfte: `TestV2Funktionen` (37 Ausdrücke, 6 außerhalb, 7 falsche Formen) im Stempel; zweite Hälfte (F19): nicht geliefert, §6 trägt die Zeile mit Ausgang *offen* und Adresse Architect, mit dem User. Der Grund stimmt: `SPEC-127` Nr. 10 lässt eine redigierte Nicht-Key-Property nicht in den Workspace, ein Filter über ihr endet nach `SPEC-196` Nr. 4 a mit `ODR-E6003` vor der Auswertung. `TestV2FunktionMaskiert` begrenzt die Zusage ehrlich. Haken bleiben offen |
| 3. Handbuch: Funktionen im Umfang und außerhalb, die ungeprüften Annahmen | erfüllt | Abschnitt `Funktionen in $filter` und Tabellenzeile gegen Code und Spezifikation gelesen (Absatz *Handbuch*) |
| 4. `make gates` grün | belegt über Stempel; `test`, `test-race`, `groessenmarke` frisch von mir grün | oben |
| Review durchgeführt (Haken gesetzt) | erfüllt | `2026-12-03-slice-v2-filter-funktionen-review`; M10 behoben, siehe unten |
| Closure-Notiz, Register, Ausgänge der Risiken, Paarungen | offen | Closure des Planners; §7 ist leer (`Wird bei der Closure gefüllt`), die Zeilen in §6 stehen auf *offen* |

## Review-Befunde

| Befund | Stand | Beleg |
|---|---|---|
| M10 (MEDIUM, Prüfung auf das `,` ungefangen) | geschlossen | `6b8a2678`: `TestFlFunktionKommaFehlt`, Menge 96 = 6 Funktionen × 4 Stellen × 4 Fortsetzungen. Die Menge folgt der Klasse (jede Funktion, jede Stelle, jede Fortsetzung), nicht der genannten Mutation. Meine Mutation V3 (überzählige `)` an der Wurzel gilt als Ende) ist ebenfalls rot und gehört zur selben Nachbarschaft |
| LOW 1 (Spec-Ungenauigkeit zu F6 ohne Adresse in §6) | geschlossen | §6 trägt die Zeile *Spec-Ungenauigkeit zu F6* mit Ausgang *offen*, Adresse Architect (`AGENTS.md` §3.13) |
| LOW 2 (Maß von N1) | geschlossen | N1 nennt Maß ohne Zahl und beschreibt die Prosa als Ganzes; kein Satz der Prosa trägt einen Fänger, und das ist ausgewiesen |
| INFO 1 (F19) | weitergegeben | §6, Adresse Architect/User, wie oben |

## Zusage · Fänger gegen den Vertrag

Gelesen gegen jeden Satz von `SPEC-173` Nr. 9 a bis h und die Zeilen von `SPEC-165` Nr. 4 und `SPEC-170` Nr. 2, 3: a (Erkennung, Schreibweise, Name als Konstante, Leerraum vor `(`) F1, F5, F6; b (Argumente, Folge, Literale) F2, F3, F11; c (Trenner, Leerraum) F6, F8; d (Stelligkeit, Klammer) F7, F9; e (Tiefe, Wächter) F12, F13; f (Rangfolge, erster Verstoß) F4, F10; g (`+`) F16; h (Version `4.0`, Auswertung) F17, F18, F19. Keine Zusage des Vertrags ohne Zeile; F19 und N1 tragen ihr Negativ bzw. ihre Adresse mit Grund. Die Zeilen der *Mutation*-Tabelle des Plans nennen je Zeile Mutation und roten Test; die Mengen stehen mit Zahl im Plan, die Tests prüfen ihre Zahl (`t.Fatalf("%d Fälle")`).

Am Code: `funktionsname` greift nur bei `vorKlammer` und einer Länge bis 11 und vergleicht über `asciiKlein`; `aufruf` zählt die `(` zur Tiefe und zu `klammern`, setzt `komma` je Typ und stellt es nach dem Aufruf wieder her; `operator` beendet den Operanden an `,` nur bei `komma`. `filter_token.go` blieb unverändert. Das Paket importiert kein Paket der Version 4 (`a-check` im Stempel). Der Handbuch-Satz zu `contains` und der zu `+` vor `(` stimmen mit `SPEC-173` Nr. 9 a und g.

**Eigene Mutationen** (`AGENTS.md` §3.17; Quelle `filter.go` in einer Kopie, je ein Prozess gegen das ganze Paket `urlparserv2`; Elemente, die weder der Plan noch das Review nennt):

| Nr. | Zeile | Menge und Element | Mutation | Ergebnis |
|---|---|---|---|---|
| V1 | F1, F7 | Menge der Namen von `name2` (3 Elemente); `startswith`, im Review nur `endswith` und `substringof` | `startswith` aus der Behandlung mit zwei Argumenten genommen (fällt in die mit einem) | rot, 13 Tests (`TestFlFunktionName`, `TestFlFunktionFolge`, `TestFlFunktionStelligkeit`, `TestFlGenerator` u. a.) |
| V2 | F12 | Menge der sechs Namen; `trim` | `trim` ruft `betrete` nicht (zählt `tiefe` ohne Grenze) | **grün** |
| V6a | F12 | wie V2; `toupper` | dieselbe Mutation für `toupper` | **grün** |
| V6b | F12 | wie V2; `substringof` | dieselbe Mutation für `substringof` | **grün** |
| V3 | F9 | Menge der Fehlformen der `)`; überzählige `)` an der Wurzel | `operator` nimmt `)` bei `klammern >= 0` als Ende des Operanden | rot, 3 (`TestFlStruktur`, `TestFlFunktionKlammer`, `TestFlZeichenAussenGrammatik`) |
| V4 | F3 | Menge der Stufen für das Argument von `name1`; Stufe `and` (im Review: `Argument` bis `and`, `Zweites` bis `eq`, `Erstes` bis `lt`) | Argument von `name1` mit `stufeUnd` statt `stufeOder` (`or` im Argument nicht gelesen) | rot, 2 (`TestFlFunktionArgumentArt`, `TestFlGenerator`) |
| V5 | F3 | wie V4; `Zweites` mit `stufeRelation` | `Zweites` nur bis zur Stufe der Relation | rot, 2 (dieselben) |
| V7 | F8 | Menge der Stellen eines `,`; Wurzel | `,` beendet den Operanden auch außerhalb jeder Klammer | rot, 4 (`TestFlStruktur`, `TestFlFunktionKomma`, `TestFlZeichenAussenGrammatik`, `TestFlLiteralEnde`); kein gleichwertiger Mutant |

**Rate F15** (Messender: der Verifier; Container 4 CPU, 3 GiB, Image `odata-recorder:race`, Quelle der Kopie eingehängt; Last des Hosts 11,5 vor und 14,1 nach dem Lauf, 1-Minuten-Wert): eigene Mutation „Variable des Pakets `verifZuletzt` wird am Anfang von `aufruf` geschrieben“ (andere als die Mutation des Plans und des Reviews), `go test -race -c`, danach 20 Prozesse mit `-test.count=1 -test.run TestGleichzeitigFunktionen`: **rot in 20 von 20 Prozessläufen**, Meldung `WARNING: DATA RACE`. Der Plan nennt 20 von 20 (Last 3,8), das Review 20 von 20 (Last 5,5): die Rate hält auch bei Last 11 bis 14.

## Handbuch (3.11)

Jede Aussage des Abschnitts `Funktionen in $filter` und der Tabellenzeile gegen den Vertrag gelesen: sechs Namen und Stellen im Ausdruck (`SPEC-173` Nr. 9 f); Folge der Argumente (`SPEC-165` Nr. 4); Schreibweise des Namens ohne Beachtung der ASCII-Buchstaben, kein Leerzeichen vor `(`, Leerzeichen um `(`, `,`, `)` erlaubt (Nr. 9 a, c); `+` vor `(` mit Vorgabe `ODR-E6005` und mit `literal` `ODR-E6006` (Nr. 9 g); Typprüfung beim Auswerten `400` mit `ODR-E6005` (`SPEC-167` Nr. 3 e, Tabelle der Codes); falsche Stelligkeit und fehlende `)` `ODR-E6005` (Nr. 9 d); jede andere Funktion, Tippfehler und Pfad `ODR-E6006`, die Folge `501` statt `400` (`SPEC-173` Nr. 5, *Ungeprüft*); `null` und `ne true` (`SPEC-191` Nr. 2 d); Byte-Vergleich, einfache Fallabbildung, `ß`, `trim` nach `White_Space` mit U+00A0 (ebenda); die drei ungeprüften Annahmen. Der Satz „Zwischen dem Namen und `(` darf kein Leerzeichen stehen“ deckt sich mit Nr. 9 a. Die V4-Zeile des Handbuchs (Zeile 453, `startswith` außerhalb) bleibt richtig, die Version `4.0` ist unverändert. Kein Satz sagt mehr zu, als der Vertrag trägt. Der Stand der *Stand*-Sätze: in `SPEC-165` Nr. 4, `SPEC-170` und `SPEC-173` Nr. 9 entfernt, in der Historie eine Zeile; die übrigen *Stand*-Sätze der Spezifikation (Zeilen der Historie) beschreiben frühere Stände und bleiben.

## Plan-vs-Code-Diff (`git diff 6247f16a..HEAD`, 22 Dateien)

Alle Pfade des Blocks der Größenmarke sind berührt (`fl_hilfe_test.go` steht im Block, im Text von §3 nicht in der Tabelle der Dateien; das Review kennt den Fall). Außerhalb des Blocks: Plan, Roadmap, `state.md`, die vier Verweis-Nachzüge von `slice-mv` (`done/slice-v2-filter-funktionen-modell.md`, `done/slice-v2-query-plus.md`, `in-progress/slice-v2-datetimeoffset.md`, `welle-odata-v2-iam.md`), Handbuch, Spezifikation, Review-Report: jede Zeile hat einen Grund im Plan oder im Vorgang. Keine Datei, keine Änderung ohne Plan-Zeile; `filter_token.go` blieb unberührt, wie §3 unter *Umsetzung* sagt. Der Fix `6b8a2678` fasst nur `fl_funktion_test.go` und den Plan an.

## Findings

| ID | Kategorie | Befund | Adresse |
|---|---|---|---|
| V-1 | **MEDIUM** | Zeile F12 (`SPEC-173` Nr. 9 e: „die 33., gleich ob Gruppe, Aufruf oder `not`, ist `zu_viele`“): der Fänger `TestFlTiefeAufruf` führt als Arten des Aufrufs nur `tolower(` und `startswith(` (`flKlammerArten`, 4 Arten: Gruppe, `tolower`, `startswith`, `not`). Von den sechs Namen, die der Plan als Achse *Name (die sechs)* nennt, bleiben vier ohne Fall in der Tiefe. Meine Mutation „`betrete` wird für den Namen nicht gerufen“ (`tiefe` zählt ohne Grenze) bleibt für `trim`, `toupper` und `substringof` grün (V2, V6a, V6b), ist also je Name ungefangen; ein 33. offener Aufruf dieser Namen würde als lesbar durchgehen. Der Code hat heute eine einzige Stelle (`betrete` vor der Verzweigung nach Typ), die Mutation ist daher künstlich; die Klasse der Zusage (jeder der sechs Namen) hat dennoch keinen Fänger (`AGENTS.md` §3.15, §3.17; gleiche Bauart wie M10, die das Review als MEDIUM wertete). Fix: `flKlammerArten` führt die sechs Namen (je Name `name(` mit passendem Schluss), die Menge in der Doppelschleife und der Zahl `n` wächst von 16 Paaren auf 64 (8 × 8: Gruppe, `not` und die sechs Namen), im Plan §3 *Mengen* nachziehen; danach rote Mutation an einem Namen, den der Fix nicht prüft, bei dem Bericht nennen | Implementer (Fix), Planner (Mengen in §3) |
| V-2 | LOW | §3 des Plans (*Messung der Marke*) nennt „951 Zeilen (`make groessenmarke`: Messung 951 von Marke 2300)“. Nach dem Fix `6b8a2678` misst `make groessenmarke` 975 von 2300 (frisch, oben). Die Marke bleibt weit unterschritten, kein Schnitt, aber die Zahl im Plan ist nach der Fixrunde überholt (`AGENTS.md` §3.9, §3.14) | Implementer oder Planner (bei der Closure) |
| V-3 | INFO | DoD Punkt 2, zweite Hälfte und F19: nicht geliefert, adressiert (§6, Architect/User). Kein Verifier-Befund; die Sendung von `slice-v2-filter-funktionen-modell` (Verifikation V-2 dort) bleibt bis zur Entscheidung offen. Der Plan trägt F19 mit *Stand: offen, nicht geliefert*, die DoD-Haken bleiben offen | Architect, User |
| V-4 | INFO | Spec-Ungenauigkeit zu F6 (`SPEC-173` Nr. 9 c gegen `SPEC-164` Nr. 4 a, Zeichenkette vor `,` ist `literal`): adressiert, Fänger pinnt beide Formen, Code folgt `SPEC-164`. Kein Verifier-Befund | Architect |
| V-5 | INFO | Gleichwertige Mutanten über N2 hinaus (M12, M21, M22 des Reviews): bestätigt als gleichwertig durch den Quelltext (`wert` ohne Ort an derselben Stelle). V7 ist dagegen nicht gleichwertig (rot, 4) | — |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 1 (V-1) |
| LOW | 1 (V-2) |
| INFO | 3 (V-3, V-4, V-5) |

**Übergabe:** an den Planner. V-1 braucht eine kleine Fixrunde des Implementers (ein Test) und danach einen erneuten Lauf von `test` und `race` mit `--no-cache-filter`; V-2 gehört in die Closure; F6 und F19 liegen bei Architect und User. Die Verifikation ersetzt kein Review.
