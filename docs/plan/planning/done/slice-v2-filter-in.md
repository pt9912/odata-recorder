# Slice slice-v2-filter-in: Operator `in` in `$filter` der Version 2.0

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese Datei liegt (`open/`, `next/`, `in-progress/`, `done/`); er wechselt nur durch `git mv`, siehe Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.

**Welle:** [welle-odata-v2-iam](../welle-odata-v2-iam.md), Bedarf-Schritt 1 (Roadmap, *Reihenfolge nach Bedarf*).

**Bezug:** [LH-FA-17](../../../../spec/lastenheft.md#lh-fa-17--weitere-odata-versionen-kann) Zusage i, `LH-QA-05`, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-173` Nr. 10 (`in` lesen und Query-Grenze; Nr. 5 und 11 geändert) · `SPEC-165` Nr. 6 (Knoten `FilterIn`) · `SPEC-167` Nr. 3 f und Nr. 7 (Typprüfung) · `SPEC-191` Nr. 2 e (Auswertung) · `SPEC-174` (Kompatibilitätsfehler) · `SPEC-164` Nr. 2 und *Ungeprüft* (Leerzeichen am Textrand, V4-Abgrenzung) · `SPEC-170` Kopf, Nr. 2 und 3 (V2-Umfang) · `LH-FA-17.a`.
Der Verweis zeigt **aufwärts**: Die Spezifikation nennt diesen Slice nie.

**Verantwortlich:** —

**Autor:** pt9912 (Architect-Lauf, Bedarf von open-iam). **Datum:** 2026-12-03.

---

## 1. Ziel und Abgrenzung

**Ziel:** Ein V2-Dienst im Modus `mock` beantwortet `$filter=Name in ('a','b')` und `$filter=Name in 'a','b'`, allein und verknüpft mit `eq` und `and` (`LH-FA-17` Zusage i). Die Abnahme prüft an einer Collection mit fünf Entities die Schnittmenge für `Status in ('a','b') and Typ eq 'x'`. Der unterstützte Umfang ist in `SPEC-170` dokumentiert.

**Bedarf** (Beleg, `/Development/open-iam/spec/specification.md`): SPEC-505 Nr. 6 (zweite Abfrage „gefiltert mit `in` in Blöcken von höchstens 1000 Werten“), Nr. 7 („ein `in`-Filter höchstens 1000 Werte“), SPEC-507 Nr. 4 (`status in 't','f','T','F','e','d'` bei jedem Lesen von `User`: **ohne Klammer**).

**Entscheidungen des Architect** (kein Owner-Entscheid nötig, der Bedarf trägt sie; Vertrag: `SPEC-173` Nr. 10):

- **Beide Formen:** geklammert (`in ('a','b')`, Wortlaut der Zusage i) und ohne Klammer (`in 'a','b'`, die Form, die der Bedarf schreibt). Der Plan des Planners kannte nur die geklammerte; der Bedarf entscheidet.
- `in` ist ein eigener Knoten `FilterIn{Eigenschaft, Werte}`, keine Umschreibung zu `eq` und `or` (1000 Werte ergäben rund 4000 Knoten und verletzten die Grenzen von `SPEC-164` Nr. 7); die Wirkung ist die von `eq` mit `or`, ohne unbekannt (`null` trifft nie).
- Links steht eine Property, in der Liste stehen Literale. Ein Lauf oder eine Zeichenkette am 1001. Wertplatz ist `zu_viele` (HTTP 400). `not` und Funktionsanfänge am Wertplatz folgen `SPEC-173` Nr. 10 c. Ein Wort unmittelbar vor einem Hochkomma gehört zum Literal. Leerzeichen am Ende des dekodierten Filters sind `wert` (`SPEC-164` Nr. 2).
- **Abweichung vom Plan der Anlage:** `in` gilt ohne Beachtung der ASCII-Schreibweise wie jedes Schlüsselwort (`SPEC-164` Nr. 3; die Zeile „`IN`, `In` nicht lesbar“ und „klein geschrieben (wie `eq`)“ widersprach der Regel, die `eq` selbst hat).
- **Länge der Query:** `urlparserv2` liest bis 32768 Bytes vor dem Dekodieren (`SPEC-173` Nr. 10 e). Die Länge schließt alle Optionen und Prozentkodierungen ein. Das Handbuch nennt die Grenze für Blöcke von 1000 Werten. Version `4.0` hat die Grenze aus `SPEC-160` Nr. 6.
- Version `4.0` bleibt unverändert.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- `in` mit Ausdruck links (Funktion, Arithmetik) — der Bedarf nennt es nicht; Kompatibilitätsfehler `filter` (`SPEC-173` Nr. 10 a).
- `in` in `$orderby`, `$select`, `$expand` — kein Bedarf.
- Dienste der Version `4.0` — unverändert (`LH-FA-17` Satz „Dienste der Version V4 verhalten sich unverändert“).
- Aufzeichnung und Match-Key folgen `SPEC-173` Nr. 10 g. Der Test zu I17 vergleicht die rohe Query an Upstream und Ablage sowie die Wiedergabe der zugehörigen Antworten.

## 2. Definition of Done

- [x] Leser von `$filter` V2 liest `in` nach dem Vertrag, Auswertung im Interpreter ohne Verzweigung nach der Version; ungültige Formen sind Fehler nach dem Raster (§6).
- [x] Am Binary belegt: Abfrage mit `in` allein (beide Formen), mit `and` und `eq` an fünf Entities nach Happy Path i, mit 1000 Werten; Kapitel zu V2 im Handbuch und Kataloge nachgezogen.
- [x] `make gates` grün auf `fa62c00e`; unabhängiger Review und Verifikation, Closure-Notiz und Ausgänge in §6. Registerbelege nimmt der Planner mit der Integration auf (`AGENTS.md` §6, Parallelbetrieb Nr. 4).

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/adapters/driven/odata/urlparserv2` (Filter-Leser, Grenze der Query) | update | `in` lesen, Obergrenze 1000, Query bis 32768 Bytes |
| `src/hexagon/model` (Filter-AST, `PruefeFilter`, `FilterNamen`) und `src/hexagon/services/mock/deuten.go`, Interpreter | update | Knoten `FilterIn`, Prüfung, Auswertung |
| Referenzdienst V2, Handbuch, Kataloge | update | Beleg und Kapitel |
| `spec/spezifikation.md` | update | V2-Umfang von `in`, V4-Abgrenzung und Zahl der Filterknoten mit dem Vertrag abgleichen |
| `tests/e2e/stufe_v2_filter_test.go` und `tests/e2e/stufe_admin_test.go` | neu / update | Aufnahme, Import und V2-Mock am gebauten Binary. Beide Listenformen, Happy Path i mit fünf Entities, `and` mit `eq`, 1000 und 1001 Werte. |

**Zusage · Fänger** (`AGENTS.md` §3.15; Mutation je Zeile vom Implementer selbst rot zu sehen; Ort der Zusage in Klammern):

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| I1 | Jeder Wert der Liste trifft (ein Fall je Position: erste, mittlere, letzte; geklammert und ohne Klammer) (`SPEC-191` Nr. 2 e) | `TestFlInPositionen`, `TestFlInQueryLaenge`, `TestInTrifft` und `TestV2In` | letzter Wert nicht geprüft | andere |
| I2 | 1000 Werte sind lesbar. Ein Lauf oder eine Zeichenkette am 1001. Wertplatz ist `zu_viele`, ein Strukturzeichen oder fehlender Wert ist `wert` (`SPEC-173` Nr. 10 b, d) | `TestFlInGrenze` je Listenform, `TestFlInReihenfolge` für frühere Verstöße | Grenze 1001, Wertprüfung vor Zähler, Zähler vor Strukturprüfung | andere |
| I3 | 1000 Werte von 29 Zeichen gehen, mehr als 32768 Bytes der Query sind `zu_lang` (`SPEC-173` Nr. 10 e) | `TestGrenzen` (32768 und 32769 Bytes) und `TestFlInQueryLaenge` (beide Listenformen und beide Seiten der Grenze vor dem Dekodieren) | Grenze 8192 für V2 belassen; Grenze 32769 | andere |
| I4 | Beide Formen ergeben denselben Baum, `in('a')`, `( 'a' , 'b' )`, `IN` (`SPEC-173` Nr. 10 a, b) | `TestFlInSchreibweisen` | `IN` nicht lesbar; Leerraum um `,` nicht erlaubt | andere |
| I5 | `in` und `eq` und `and` verknüpft liefern die Schnittmenge, `or` die Vereinigung (`SPEC-191` Nr. 2 e) | `TestFlInVerknuepfung`, `TestInVerknuepft`, `TestV2In` und `TestE2EAdmin/V2_in` | `and` als `or` | andere |
| I6 | Doppelter Wert in der Liste liefert jede Entität einmal (`SPEC-191` Nr. 2 e) | `TestInDuplikat` und `TestV2In` für beide Listenformen | Treffer je Wert statt je Entität | andere |
| I7 | `null` der Property trifft nie, `not (Name in …)` trifft sie (`SPEC-191` Nr. 2 e) | `TestInNull` und `TestV2In` | unbekannt statt falsch | andere |
| I8 | Jeder Typ der Property nimmt Literale seiner Klasse und weist andere ab, `literal_bereich` je Wert der Liste (`SPEC-167` Nr. 3 f) | `TestInKlassen`, `TestInBereich` und `TestV2InFehler` | nur der erste Wert geprüft | andere |
| I9 | Eine Property im Knoten wird wie jede Property geprüft (unbekannt, nicht unterstützt, nicht beobachtet, `redigiert`) (`SPEC-165` Nr. 5, `SPEC-167` Nr. 3 a) | `TestInEigenschaft`, `TestInNamen`, `TestV2InFehler` und `TestV2InMaskiert` und `TestRedigiertImArgument` | `FilterNamen` überspringt `FilterIn` | andere |
| I10 | Links ein anderer Operand als eine Property ist `filter` (`SPEC-173` Nr. 10 a) | `TestFlInLinks` und `TestV2InFehler` | Aufruf links zugelassen | andere |
| I11 | Freies `not`, Aufrufanfänge und sonstige gültige Operanden ergeben `filter`. Ein unmittelbar angehängtes Hochkomma leitet ein Literal ein. Listenstruktur und Textrand ergeben `wert`. Der erste Verstoß entscheidet (`SPEC-164` Nr. 2, `SPEC-173` Nr. 10 b, c und f). | `TestFlInWerte`, `TestFlInStruktur`, `TestFlInRechterRand`, `TestFlInReihenfolge` und `TestFlInStrukturReihenfolge`, je Listenform | Literalpräfix als Aufruf, späteren Längen- oder Strukturfehler vorziehen, Textrand trimmen | andere |
| I12 | Version `4.0` unverändert, `in` bleibt dort `filter` (`SPEC-173` Nr. 10 g) | `TestWahlFilterLeser` für beide Dienste und beide Formen | Leser der Version 4 liest `in` | andere |
| I13 | Kein Treffer ist gültig leer | `TestV2In` mit einer Collection ohne Treffer | leere Menge als Fehler | andere |
| I14 | `+` statt `%20` im Query wie bei `eq` (Einstellung je Dienst) (`SPEC-173` Nr. 10 g) | `TestFlInPlus` und `TestV2InPlus` | `in` liest `+` stets als Leerzeichen | andere |
| I15 | `/$count` zählt die Treffer (`SPEC-196` Nr. 1) | `TestV2In`, Anzahl mit und ohne Treffer | zählt vor dem Filter | andere |
| I16 | Einzel-Entity mit `$filter=… in …` ist `501` mit `ODR-E6001` wie jedes `$filter` (`SPEC-196` Nr. 1) | `TestV2In`, Einzel-Entity mit `in` | Einzel-Entity wertet `in` aus | andere |
| I17 | Record und Replay behalten die Query und ihre Zuordnung (`SPEC-173` Nr. 10 g) | `TestV2InAufzeichnung`: vier Query-Schreibweisen mit verschiedenen Antworten, Replay in umgekehrter Reihenfolge | Aufzeichnung verändert die Query, Replay sucht ohne Query | andere |

**Mutationsnachweis, Implementer, 2026-12-16.** Die Übergabe meldet 18 rote Mutationen am Modell auf `5ecbb226`, deren Einzelprotokolle nicht im Worktree liegen. Die Leser- und Integrationslisten sind aus Vertrag und Fängern rekonstruiert.

| Zusage | Mutation | Roter Test |
|---|---|---|
| I1 | Letzten Wert aus dem Baum oder aus der Auswertung entfernen | `TestFlInPositionen` und `TestV2In` |
| I2 | 1001 Werte zulassen. Einen doppelten Wert überspringen. `wert` statt `zu_viele` melden. Den Tokenfehler vor dem Zähler oder den Zähler vor der Strukturprüfung werten. | `TestFlInGrenze` |
| I3 | Grenze 8192 oder 32769 setzen oder die Länge nach Dekodierung prüfen | `TestFlInQueryLaenge` |
| I4 | Nur Kleinschreibung zulassen, Klammer erzwingen, Klammer ignorieren oder Leerraum vor Komma abweisen | `TestFlInSchreibweisen` |
| I5 | `in` wie `eq` binden, Gleichheit invertieren oder `and` als `or` auswerten | `TestFlInVerknuepfung` und `TestV2In` |
| I6 | Eine Entity je gleichem Listenwert anhängen | `TestV2In` |
| I7 | Wahrheit als unbekannt initialisieren | `TestV2In` |
| I8 | Unvereinbaren Typ zulassen oder nur den ersten Wert gegen den Bereich prüfen | `TestV2InFehler` |
| I9 | Unbeobachtete Property als unbekannt melden. `FilterIn` bei `FilterNamen` auslassen. | `TestV2InMaskiert` bzw. `TestRedigiertImArgument` |
| I10 | Linken Operanden ohne Property annehmen | `TestFlInLinks` |
| I11 | Property als Wert annehmen. Aufruf oder `not` als Syntaxfehler behandeln. Literalfehler als `filter` melden. Ein direktes Hochkomma ignorieren. | `TestFlInWerte` |
| I11 | Schließklammer oder Wert nach Komma entfallen lassen | `TestFlInStruktur` |
| I11 | Listenklammer aus der Tiefenprüfung nehmen | `TestFlInTiefe` |
| I11 | Komma im Aufruf verbrauchen oder die Gruppe wie einen Aufruf lesen | `TestFlInAufruf` |
| I11 | Ersten Fehler der Liste übergehen | `TestFlInReihenfolge`, `TestFlInStrukturReihenfolge` |
| I11 | Leerzeichen am Textende entfernen | `TestFlInRechterRand` |
| I11 | Zahl als Zeichenkette liefern | `TestFlInLiterale` |
| I12 | `in` aus den V4-Kompatibilitätswörtern entfernen | `TestWahlFilterLeser` meldet für beide V4-Formen `wert` statt `filter`. |
| I13 | Leere Treffermenge ablehnen | `TestV2In` |
| I14 | `+` in jeder Dienstkonfiguration als Leerzeichen lesen | `TestV2InPlus` |
| I15 | Anzahl ohne Filter bestimmen | `TestV2In` |
| I16 | `in` an einer Einzel-Entity annehmen | `TestV2In` |
| I17 | Query auf dem Weg zum Upstream, beim Speichern oder bei der Replay-Suche leeren | `TestV2InAufzeichnung` |

Im Werkzeug `SPEC-210` roter zuständiger Test bei 23 von 23 Leser-Mutationen, 3 von 3 I3-Mutationen und 12 Integrations-Mutationen mit dem passenden I9-Fänger (11 im Listenlauf, I9 im Nachlauf). Dazu drei Integrationsmutationen und `TestRedigiertImArgument`. Je roter Mutation ein Prozess ohne Detektor. Beobachtete Hostlast 3,46 bis 12,52 bei vier Container-CPUs, gemessen durch den Mutationslauf. `TestV2InMaskiert` führt die HTTP-Abweisung einer unbeobachteten Property. Bei Auslassen von `FilterIn` in `FilterNamen` waren dieser Test und sein Paket grün. Dieselbe Mutation macht bei redigiertem Modellwert `TestRedigiertImArgument` rot. I12 lief in einem gezielten Docker-Prozess rot bei einem unverändert grünen Ausgangslauf. Die Nullprobe über das ganze Bootstrap-Paket im ersten Integrationslauf war rot, bevor eine Mutation lief.

`make test-integration` meldet auf dem Slice alle elf Stufen grün. `TestE2EAdmin/V2_in` prüft beide Listenformen, die Verbindung mit `and` und `eq` sowie 1000 und 1001 Werte am gebauten Binary.

**Fixrunde nach dem [Review-Bericht](../../../reviews/2026-12-16-slice-v2-filter-in.md).** F-1 prüft alle 3608 ASCII-Schreibweisen der sechs Funktionsnamen und `not`, je erste, mittlere und letzte Position in beiden Listenformen. Zur Prüfung gehören fünf Aufrufreste und fünf Literalfälle (kurz, genau 512 Bytes, offen, Rest nach Hochkomma, 513 Bytes). Ein weiterer Aufrufname führt die fünf Aufrufreste. F-2 prüft 25 geordnete Ursachenpaare in beiden Listenformen sowie 55 Wert- und Strukturpaare mit elf Kontrollfällen, die den späteren Strukturfehler bei gültigem Wert belegen. Alle fünf Ursachen werden am 1000. Wertplatz vor einem 1001. Wert geprüft. F-3 führt ein und zwei abschließende Leerzeichen und dieselben Abstände vor `and`. F-4 bindet den V4-Fehler im Handbuch an `mock`. F-5 bindet den grünen Gate-Stand an den geprüften Commit.

| Befund | Mutation | Roter Fänger |
|---|---|---|
| F-1 | `TRiM'x'` als Aufruf und `nOT(` als Literal melden | `TestFlInWerte` |
| F-2 | Spätere Länge vor frühem `literal` werten. Listenrest `),'b'` vor früherem `literal_typ` werten. | `TestFlInReihenfolge`, `TestFlInStrukturReihenfolge` |
| F-3 | Abschließenden Leerraum im dekodierten Filter mit `in` trimmen | `TestFlInRechterRand` |

Fünf von fünf Mutationen waren im jeweiligen Fänger rot, je ein Prozess ohne Detektor. Im Werkzeug `SPEC-210` gemessene Hostlast 7,10 bis 7,19 bei vier Container-CPUs. Der fokussierte Lauf über das Leserpaket und die V2-Integrationsfälle war grün. `fl_in_test.go`, das Handbuch und der Slice-Plan wurden auf Rohbytes gegengelesen.

**Nachzug der Verifier-Befunde.** `SPEC-170` (Kopf, Filterzeile und Menge der Operatoren), V4-Aussage in `SPEC-164`, Zahl der Knotentypen in `SPEC-165` und Abschluss der Liste im Handbuch stimmen mit dem Vertrag überein. `TestE2EAdmin/V2_in` belegt zuerst die fünf aufgenommenen Entities und fragt dann `Status in ('a','b') and Typ eq 'x'` in beiden Formen ab. `TestFlInReihenfolge` führt 25 Ursachenpaare × 6 Positionspaare × 2 Listenformen. `TestFlInStrukturReihenfolge` führt die elf ursprünglichen Formen und 84 Kombinationen der Anschlüsse an die Schließklammer, mit je fünf Fehlern und einem gültigen Wert als Kontrolle. `TestFlInRechterRand` führt je Listenform 67 Leerraumlängen am Textrand und als inneren Abstand vor `and`. Die Prüfgrenzen stehen in §6.

| Befund | Rote Mutationen des Implementers | Fänger |
|---|---|---|
| V-2, Stellen | `wert` nach `literal_typ` auf dem ersten Wertplatz vorziehen; `literal_typ` nach `literal` auf dem 999. Wertplatz vorziehen | `TestFlInReihenfolge` |
| V-2, Struktur | `wert` für an `)` angehängtes Literal vor einer Überlänge melden; `wert` für an `)` angehängten Lauf mit `(` vor `filter` melden | `TestFlInStrukturReihenfolge` |
| V-3 | Genau drei oder genau 17 Leerzeichen am rechten Textrand entfernen | `TestFlInRechterRand` |

Sechs von sechs Mutationen waren im benannten Fänger rot, je ein Prozess ohne Detektor mit vier Container-CPUs. Hostlast 6,86 bis 7,27, gemessen durch `SPEC-210`. Gegengelesen auf Rohbytes wurden `fl_in_test.go`, `stufe_v2_filter_test.go`, die Spezifikation, das Handbuch und der Slice-Plan.

## 4. Trigger

**Start** (`next` → `in-progress`): `slice-v2-filter-funktionen` liegt in `done/` (erfüllt; derselbe Leser und Filter-Baum, die Kollision prüft der Planner beim Start), der Vertrag liegt auf `main`.

**Marke und Schnitt** (Planner, Start 2026-12-03, [SPEC-128](../../../../harness/vertraege/SPEC-128-groessenmarke.md) Nr. 1): 17 Zeilen `andere` (I1 bis I17), keine `nebenläufig` (der Leser bleibt zustandslos, der Fänger `nebenlaeufig_test.go` bekommt einen Fall mit `in`, ohne neue Zusage), `fakes` 0, `produktcode` 250 (Knoten `FilterIn` mit `FilterNamen` rund 30, Typprüfung je Wert rund 45, Auswertung rund 40, Leser beider Formen mit Liste, Grenze 1000 und Fehlerformen rund 120, Grenze der Query für V2 rund 15); Schätzung 1610, Marke 2200; keine Schnittfrage, kein Schnitt. Basis `54e4f963` (reiner Move-Commit; der Zweig entsteht nach dem Start-Commit). Metrik: Summe aus Einfügungen und Löschungen von `git diff --numstat 54e4f963..<letzter Commit des Slice>` über die Pfade des Blocks, Tests eingeschlossen; `docs/` (Handbuch, Beispiele) zählt nicht (`SPEC-128` Nr. 3 m). Die Pfade sind Dateien, kein Verzeichnis (`SPEC-128` Nr. 11 a): `parser.go` ändert auch [`slice-v2-paging-bausteine`](slice-v2-paging-bausteine.md) (Einhängestelle `WithBlaettern`), in anderen Zeilen; hat einer der zwei Slices den anderen vor dem Ende nach `main` gebracht, zählt die Messung des späteren dessen Zeilen an dieser Datei mit (`SPEC-128` Nr. 10 g): der Eintrag `ueberschreitung` nennt es dann als Grund. Eine Testdatei, die der Implementer zusätzlich anlegt oder ändert, trägt er dem Planner als Pfad nach.

```groessenmarke
pfad: src/adapters/driven/odata/urlparserv2/filter.go
pfad: src/adapters/driven/odata/urlparserv2/filter_token.go
pfad: src/adapters/driven/odata/urlparserv2/parser.go
pfad: src/adapters/driven/odata/urlparserv2/fl_in_test.go
pfad: src/adapters/driven/odata/urlparserv2/fl_grenzen_test.go
pfad: src/adapters/driven/odata/urlparserv2/argumente_test.go
pfad: src/adapters/driven/odata/urlparserv2/rang_test.go
pfad: src/adapters/driven/odata/urlparserv2/nebenlaeufig_test.go
pfad: src/adapters/driven/odata/urlparserv2/fl_hilfe_test.go
pfad: src/adapters/driven/odata/urlparserv2/fl_generator_test.go
pfad: src/adapters/driven/odata/urlparserv2/fl_konstrukte_test.go
pfad: src/adapters/driven/odata/urlparserv2/fl_lexik_test.go
pfad: src/hexagon/model/filter_ast.go
pfad: src/hexagon/model/filter_typ.go
pfad: src/hexagon/model/abfrage_filter.go
pfad: src/hexagon/model/filter_in_test.go
pfad: src/hexagon/model/filter_ast_test.go
pfad: src/hexagon/services/mock/filter_namen_test.go
pfad: src/bootstrap/version_wahl_test.go
pfad: tests/integration/v2_referenzdienst_test.go
pfad: tests/integration/v2_rundlauf_test.go
pfad: tests/e2e/stufe_admin_test.go
pfad: tests/e2e/stufe_v2_filter_test.go
produktcode: 250
fakes: 0
basis: 54e4f963
schaetzung: 1610
marke: 2200
```

**Messung zum Implementer-Handoff** auf `21bb3024`: 1700 Zeilen von Marke 2200 nach der Metrik des Blocks.

**Rückführungen — vorab benannt:**

- `in-progress` → `next`: die Marke ist überschritten; der vorab benannte Schnitt ist die Länge der Query für V2 (I3, `parser.go`, `argumente_test.go`, `fl_grenzen_test.go`, `rang_test.go`), zuletzt in eigenem Commit geschrieben; sie teilt keinen Mechanismus mit dem Knoten `in`. Bei Überschreitung zählt der Planner neu.
- `in-progress` → `open`: eine Randform ohne Ort.

## 5. Closure-Trigger

DoD vollständig, Review und Verifikation ohne offenes HIGH oder MEDIUM, `make gates` grün, Closure-Notiz mit Lerneintrag in §7.

## 6. Risiken und offene Punkte

**Vertrag:** `SPEC-173` Nr. 10, `SPEC-165` Nr. 6, `SPEC-167` Nr. 3 f, `SPEC-191` Nr. 2 e (der Architect hat sie vor dem Start geschrieben; der Implementer hält an einer Zelle ohne Ort an, `AGENTS.md` §3.12).

**Raster Operation × Argumentart** (`AGENTS.md` §3.16). Operation: `in` lesen und auswerten. Jede Zelle hat einen Ort:

| Argumentart | Entscheidung | Ort | Fänger |
|---|---|---|---|
| fehlende Liste (`in` am Textende), leere Liste `()`, `,` am Ende oder Anfang, `,,`, fehlendes `)`, Rest hinter `)` | `wert` (`400`) | `SPEC-173` Nr. 10 b | Test je Form |
| geklammert / ohne Klammer, mit Leerraum um `(`, `,`, `)` | gleicher Baum | `SPEC-173` Nr. 10 b | Test |
| ein Wert / 1000 / Lauf oder Zeichenkette am 1001. Wertplatz | lesbar / lesbar / `zu_viele` | `SPEC-173` Nr. 10 d | `TestFlInGrenze` je Form |
| 1001. Wertplatz mit `(`, `)` oder `,`, fehlend oder nur Leerzeichen | `wert` | `SPEC-173` Nr. 10 b, d | `TestFlInGrenze` je Form |
| Query über 32768 Bytes | `zu_lang` | `SPEC-173` Nr. 10 e | Test |
| Wert anderen Typs als die Property | `typ_unvertraeglich` (`400`) | `SPEC-167` Nr. 3 f | Test je Typ |
| Zahl außerhalb des Bereichs von `Edm.Int32` / `Edm.Int64` | `literal_bereich` | `SPEC-167` Nr. 3 f | Test je Wert der Liste |
| `null`, Property, freies `not` oder Funktionsanfang als Wert | `filter` (`501`) | `SPEC-173` Nr. 10 c | `TestFlInWerte` |
| Wort unmittelbar vor dem Hochkomma | Literal nach Form und Länge, bei unbekanntem Präfix `literal_typ` | `SPEC-173` Nr. 10 c | `TestFlInWerte` |
| Leerzeichen nach letztem Wert oder nach `)` am Ende des Filters | `wert` | `SPEC-164` Nr. 2 | `TestFlInRechterRand` |
| `IN`, `In` | lesbar wie `in` | `SPEC-173` Nr. 10 a | Test |
| Links Literal, Aufruf, `not Name`, Vergleich, zweites `in` | `filter` (`501`) | `SPEC-173` Nr. 10 a | Test je Operand |
| unbekannte Property / nicht beobachtet | `400` / `ODR-E6003` | `SPEC-167` Nr. 3 a | Test |
| `+` statt `%20` im Query | wie bei `eq` (Einstellung je Dienst) | `SPEC-173` Nr. 10 g | Test mit beiden Formen |
| `/$count` | zählt die Treffer | `SPEC-196` Nr. 1 | Test |
| Einzel-Entity | `501` mit `ODR-E6001` wie jedes `$filter` | `SPEC-196` Nr. 1 | Test |
| Property mit dem Wert `null` | trifft nie | `SPEC-191` Nr. 2 e | Test |
| Record, Replay | Query unverändert aufgezeichnet, Antworten nach Match-Key zugeordnet | `SPEC-173` Nr. 10 g | `TestV2InAufzeichnung` |
| Modus `hybrid` | nicht zulässig für V2 | `SPEC-175` Nr. 5 | — (gilt nicht, Grund dort) |

**Fehlerpaare am selben `$filter`** (`SPEC-173` Nr. 10 c und f). Die erste Ursache gewinnt in beiden Listenformen.

| Früher | Später | Fänger |
|---|---|---|
| `filter` | `filter` | `TestFlInReihenfolge` |
| `filter` | `wert` | `TestFlInReihenfolge` |
| `filter` | `literal` | `TestFlInReihenfolge` |
| `filter` | `literal_typ` | `TestFlInReihenfolge` |
| `filter` | `zu_lang` | `TestFlInReihenfolge` |
| `wert` | `filter` | `TestFlInReihenfolge` |
| `wert` | `wert` | `TestFlInReihenfolge` |
| `wert` | `literal` | `TestFlInReihenfolge` |
| `wert` | `literal_typ` | `TestFlInReihenfolge` |
| `wert` | `zu_lang` | `TestFlInReihenfolge` |
| `literal` | `filter` | `TestFlInReihenfolge` |
| `literal` | `wert` | `TestFlInReihenfolge` |
| `literal` | `literal` | `TestFlInReihenfolge` |
| `literal` | `literal_typ` | `TestFlInReihenfolge` |
| `literal` | `zu_lang` | `TestFlInReihenfolge` |
| `literal_typ` | `filter` | `TestFlInReihenfolge` |
| `literal_typ` | `wert` | `TestFlInReihenfolge` |
| `literal_typ` | `literal` | `TestFlInReihenfolge` |
| `literal_typ` | `literal_typ` | `TestFlInReihenfolge` |
| `literal_typ` | `zu_lang` | `TestFlInReihenfolge` |
| `zu_lang` | `filter` | `TestFlInReihenfolge` |
| `zu_lang` | `wert` | `TestFlInReihenfolge` |
| `zu_lang` | `literal` | `TestFlInReihenfolge` |
| `zu_lang` | `literal_typ` | `TestFlInReihenfolge` |
| `zu_lang` | `zu_lang` | `TestFlInReihenfolge` |

`TestFlInStrukturReihenfolge` führt zu jeder der fünf frühen Ursachen einen gültigen Wert in derselben Struktur als Kontrolle des späteren Verstoßes. Hinter der Listenschließklammer kombiniert er einen Anschluss aus Wort, offenem Literal, geschlossenem Literal, `(`, `)` und `,` mit jedem zweiten solchen Anschluss oder dem Textende, direkt und mit Leerzeichen. Das sind 84 Kombinationen zusätzlich zu den elf Formen für fehlende, doppelte und fehlplatzierte Trenner, Klammern und Werte.

**Prüfgrenzen zur Verifier-Fixrunde** (`AGENTS.md` §3.15 und §3.17):

- `TestFlInReihenfolge` führt alle 3 von 3 Positionspaaren bei drei Werten und 3 von 499500 bei 1000 Werten. Die Menge der Abstände und Positionen dazwischen bleibt stichprobenartig: der Code beurteilt den ersten Fehler im einheitlichen Wertleser, mit eigenem Grenztest am 1001. Wertplatz. Eine positionsabhängige Regression zwischen den Prüfstellen könnte ein anderes Urteil liefern.
- Anschlüsse hinter der Klammer: Die sechs Formen des Fängers bilden die Zeichen- und Strukturklassen bis zwei Anschlüsse ab. Längere Folgen und weitere Schreibweisen der Zeichenklassen sind ungeprüft. Ein längenabhängiger Fehler im Rest könnte den früheren Wertfehler verdecken; der Lexer und die Struktur behandeln je das nächste Token.
- `TestFlInRechterRand` führt alle U+0020-Folgen der Längen 1 bis 64, zwei an der Query-Grenze und zusätzlich je einen Wert darüber am direkten Leser. Ungeprüft an den beiden kurzen Beispielen sind bei unkodiertem Abstand 32681 von 32747 Längen hinter `)` und 32683 von 32749 hinter dem Literal. Die 64 kurzen Folgen prüfen denselben Leerraum-Lauf, die Grenzproben prüfen lange Läufe. Ein von einer ungeprüften Anzahl abhängiger Fehler könnte einen Filter statt HTTP 400 durchlassen. `TestFlInQueryLaenge` führt getrennt das rohe Query-Limit vor der Dekodierung.

- Kollision mit `slice-v2-filter-funktionen` auf `urlparserv2` — **Ausgang:** entfallen; der Slice liegt in `done/` und auf `main` (Stand `48b6cb35`, am Start geprüft).
- Kollision mit [`slice-v2-paging-bausteine`](slice-v2-paging-bausteine.md) (läuft zugleich, eigener Zweig und Arbeitsbaum): gemeinsam ist allein `urlparserv2/parser.go` (hier `maxQuery`, dort die Einhängestelle `WithBlaettern` und ihr Feld im `Parser`); `query.go`, `url_ast.go` und `schreiben.go` ändert nur der andere, `filter*.go`, `filter_ast.go`, `filter_typ.go` und `abfrage_filter.go` nur dieser. Der Block nennt Dateien, kein Verzeichnis (`SPEC-128` Nr. 11 verlangt keinen Eintrag `teilt`). Der zweite Merge nach `main` löst einen Konflikt in `parser.go` im selben Commit auf. — **Ausgang:** entfallen (beide Änderungen wurden ohne Konflikt im Parser zusammengeführt).
- Die Messung zählt nach einem Merge von `main` Zeilen des anderen Slice an `parser.go` mit (`SPEC-128` Nr. 10 g; `BEO-REPO/bedingter-blockpfad-zaehlt-fremde-zeilen`, 7 Belege) — **Ausgang:** weiter offen; der Implementer merged `main` nicht vor dem Handoff, es sei denn, der Planner verlangt es.
- Länge der V2-Query — **Ausgang:** entschieden (`SPEC-173` Nr. 10 e). `TestGrenzen` und `TestFlInQueryLaenge` prüfen die Grenze vor dem Dekodieren, Zeile I3 in §3. `TestStufeNull` und `TestUrlFehlerWert` führen zu lange Queries für Fehlervorrang und Fehlerwert. Die Wächter-Fixtures führen die neue Obergrenze.
- Vollständiges Gate des Review-Stands `86f18977` — **Ausgang:** entfallen. Der serielle Lauf mit Ressourcenlimits und die [GitHub-Prüfung](https://github.com/pt9912/odata-recorder/actions/runs/49735546887) sind grün.
- 1001. Wertplatz und Rangfolge der Fehler — **Ausgang:** entschieden (Architect, `SPEC-173` Nr. 10 b, d und f). `TestFlInGrenze`, `TestFlInReihenfolge` und `TestFlInStrukturReihenfolge` führen die Wert-, Längen- und Strukturfehler.
- `not` und Funktionsanfang am Wertplatz — **Ausgang:** entschieden (Architect, `SPEC-173` Nr. 10 c). `TestFlInWerte` führt freie Wörter, Aufrufanfänge und Literalpräfixe mit Form- und Längengrenzen.
- Dokumentierter Filterumfang und Abnahmefall des Verifier-Berichts — **Ausgang:** eingetreten. `SPEC-170` führt `in` im V2-Umfang der Filteroption, der Handbuchsatz folgt der Grammatik, der Binary-Fall prüft die fünf Entities der Abnahme.
- Laufzeit der Auswertung (1000 Werte mal Entities): keine Zusage; **akzeptiertes Negativ** — Grund: eine Menge von 1000 Vergleichen je Entity ist linear und der Mock liest ohnehin alle Entities des Sets (`SPEC-196` Nr. 5); Folge: ein Set von 300000 Entities mit 1000 Werten rechnet rund 3 · 10^8 Vergleiche (Sekunden); ein Fänger der Zeit fehlt (Maß: einmalig an dem einen Fall gemessen, falls der Implementer es misst, im Plan).
- Folge im Betrieb im [Handbuch](../../../user/benutzerhandbuch.md#operator-in-in-filter) (`BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch`) — **Ausgang:** eingetreten. Die Grenze gilt für die gesamte Query vor dem Dekodieren. Längere Blöcke werden aufgeteilt.

## 7. Closure-Notiz

**Start-Notiz** (Planner, 2026-12-03): Zustand `in-progress` auf `main` (Move-Commit `54e4f963`), Marke 2200 gesetzt (Schätzung 1610), Roadmap *In Arbeit*; der Zweig `slice-v2-filter-in` im Arbeitsbaum `/Development/odata-recorder-wt-filterin` entsteht danach aus `main`. §1 *Ausdrücklich NICHT* und DoD der Nehmer gelesen (`AGENTS.md` §3.13): dieser Slice weist keinem anderen eine Sendung zu. Die Tabelle *Zusage · Fänger* trägt die fünf Köpfe nach `SPEC-128` Nr. 3 a; die Zeilen I14 bis I17 sind aus dem Raster in §6 nachgetragen (je Zeile mit Ort und Fänger dort), die Spalte *Mutation* nennt die geplante Mutation, die der Implementer rot sieht und mit dem roten Test einträgt (`AGENTS.md` §3.10).

**Closure** (Planner, 2026-12-16, `fa62c00e`). Der Mock liest `in` mit bis zu 1000 Werten in beiden Listenformen und verarbeitet zusammen mit `eq` und `and` die Schnittmenge aus Happy Path i. Das Binary belegt die erwarteten Treffer in der Collection mit fünf Entities und die Grenze 1000/1001. Handbuch und Spezifikation führen den Umfang.

**Prüfrunden.** Review `2026-12-16-slice-v2-filter-in`; Verifikation `2026-12-16-slice-v2-filter-in-verifikation`. Alle Befunde sind geschlossen. Sechs Mutationen der letzten Fixrunde wurden vom vorgesehenen Fänger erkannt. Der unabhängige Nachlauf prüfte fünf Leser-Mutanten und den Binary-Rundlauf mit Gegenprobe. Die 18 historischen Modellmutationen stammen aus der Übergabe, ihre Einzelprotokolle sind nicht verfügbar.

**Gates und Größe.** Serielles `make gates` auf `fa62c00e` unter der Rechner-Sperre mit CPU- und RAM-Limits (4 CPUs, 4 GiB). Messpunkt nach `SPEC-128` Nr. 9 `zeilen=17 nebenlaeufig=0 fakes=0 produktcode=250 schaetzung=1610 marke=2200 messung=1767`. Stand `Ende`, Produktcode von Hand nicht gemessen. Auslastung 0,80.

**Lerneintrag.** Im Rangfolgetest gehören Wertplatz und Abstand zur Zusage. Eine spätere Ursache konnte vorgezogen werden, wenn der frühe Fehler an einem bislang ungeprüften Wertplatz stand. Der Fix führt alle drei Positionspaare bei drei Werten und die Grenzpositionen der großen Liste (§6). Beleg für `BEO-REPO/allaussage-an-jeder-stelle-mit-faenger-an-erster-und-zweiter-stelle`; die Regel ist in `AGENTS.md` §3.15 verkörpert. Die Übersicht unter `SPEC-170` nennt den gleichen Filterumfang wie der Detailvertrag. Beleg für `BEO-REPO/berichtigung-erreicht-nicht-jede-stelle`.

**Risiko-Ausgänge.** Eingetreten und bearbeitet sind die Dokumentation der Grenzwerte, die Erweiterung der Testklassen und der Abgleich der Umfangstabelle. Die Größenmarke hält, die Grenze für das gleichzeitige Paging bleibt bis zu dessen Integration zu prüfen, wie in §6 beschrieben. Für das Laufzeitverhalten der Auswertung gilt das dort benannte akzeptierte Negativ.

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** Berührt ist allein der Default `*` aus `harness/conventions.md`. **Vorgelagert — offene Beobachtungen sichten:** Register am Start gesichtet (2026-12-03): `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (9 Dateien, schon Lücke: das Handbuch-Kapitel trägt die Folge `in` ohne Klammer, Obergrenze 1000 und Länge 32768, §6), `BEO-REPO/filter-an-einer-einzelnen-entity-eines-v2-dienstes-ergibt-501` (1×, Zeile I16), `BEO-REPO/bedingter-blockpfad-zaehlt-fremde-zeilen` (7×, §6), `BEO-REPO/fixture-gleicht-dem-wert-der-mutation` (18×, Fixtures der Zeilen I1 bis I8 unterscheiden sich vom Wert der Mutation); kein offener Eintrag verlangt vor diesem Slice einen eigenen Slice. Alle berührten Sub-Areas GF.
