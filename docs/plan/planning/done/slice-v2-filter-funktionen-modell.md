# Slice slice-v2-filter-funktionen-modell: Zeichenketten-Funktionen im Filter-AST, Typprüfung und Interpreter

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-odata-v2-iam](../welle-odata-v2-iam.md), Punkt 2 des Auftrags, Teil 1.

**Bezug:** `LH-FA-17`, `LH-FA-08`, `LH-QA-02`, `LH-RB-01`, `LH-FA-14`, [ADR-0001](../../adr/0001-implementierungssprache-go.md), [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) (löst [ADR-0011](../../adr/README.md) ab)

**Berührte Spec-Stellen:** `SPEC-165` Nr. 1, 4, 5 (Knoten, Menge der Funktionen, `FilterNamen`) · `SPEC-167` Nr. 2, 3 e, 4 d, 7 (Typprüfung) · `SPEC-191` Nr. 2 b, 2 d, *Ungeprüft* (Auswertung) · `SPEC-196` Nr. 4 e (Mock: Namen im Argument) · `SPEC-170` Einleitung (Satz zum Modell) · `ARC-001`.
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie.

**Verantwortlich:** pt9912 (Zweig `slice-v2-filter-funktionen-modell`).

**Autor:** pt9912. **Datum:** 2026-12-01.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Das Modell führt die entschiedenen Funktionen als Knoten des Filter-AST, prüft ihre Argumente gegen den Typ und wertet sie im Interpreter aus; keine Antwort des Binary ändert sich, weil noch kein Leser den Knoten liefert.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Leser von `$filter` der Version `2.0`, Verdrahtung, Handbuch — [`slice-v2-filter-funktionen`](../in-progress/slice-v2-filter-funktionen.md) (dessen §1 nimmt sie an).
- Funktionen für Version `4.0` — `LH-FA-08` schließt die Funktionsbibliothek für die erste Version aus; der Leser `4.0` bleibt, wie er ist.
- Funktionen außerhalb der entschiedenen Menge und Funktionen in `$orderby` — Out-of-Scope der Welle.

**Keine Mindestzahl.** Ein Slice mit *einem* echten Ausschluss ist besser als
einer mit vier erfundenen; die vier Klassen sind ein Suchraster, keine
Ausfüll-Liste. Suchreihenfolge: Was übernimmt ein **Folge-Slice** (mit
Kennung — und die Kennung muss den Punkt auch annehmen)? Was bleibt als
**Bestand** bewusst stehen (mit Begründung)? Was wäre ein **anderer Vorgang**?
Welche **Schicht** rührt der Slice nicht an?

Was hier steht, ist die Grenze, an der ein wachsender Slice sich messen lässt:
Wer später etwas mitnimmt, das hier ausgeschlossen war, hat den Plan
**geändert**, nicht nur ergänzt.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst — die
Gate-Läufe und die fünf Closure-Pflichten darunter zählen nicht mit.

- [x] Knoten und Typprüfung (`LH-FA-17`, `LH-RB-01`): je Funktion der Menge Argumentzahl, Argumenttyp und Stelle im Ausdruck nach dem Vertrag, Verstöße als Fehlerwert.
- [x] Auswertung im Interpreter mit `null`, Schreibweise und Zeichen jenseits von ASCII nach dem Vertrag, wiederholbar (`LH-QA-02`).
- [x] Die bestehenden Tests des Interpreters und der Leser laufen unverändert grün.
- [x] `make gates` grün.
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register (`../observations/`) fortgeschrieben — neues Verzeichnis `BEO-<KUERZEL>/<slug>/` oder eine weitere Datei in dessen `evidence/`; **kein Zaehler wird gesetzt**, er folgt aus den Dateien. Keine Beobachtung angefallen ist ebenfalls eine Antwort und wird in §7 notiert.
- [x] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [x] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen — im Repo **ohne** Wellen-Betrieb hier geprüft, im Repo **mit** Wellen von der nächsten Welle-Closure (auch für Slices ohne Wellen-Zugehörigkeit).

## 3. Plan (vor Code)

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8,
nicht die Antwort: Pfad-Berührung ist nicht hinreichend, und eine
Aussagen-Berührung steht hier gar nicht.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/hexagon/model` (`filter_ast.go`, `filter_typ.go`, `abfrage_filter.go`, `abfrage.go`, neu `filter_funktion.go`) | update / neu | Knoten, `FilterNamen`, Typprüfung, Auswertung |
| `src/hexagon/services/mock/deuten.go` | update | `redigiertFrei` ruft `model.FilterNamen`, der eigene Gang `filterNamen` entfällt (`SPEC-196` Nr. 4 e); ohne Leser, der den Knoten liefert, ändert sich keine Antwort |
| Tests: `filter_ast_test.go`, `filter_typ_test.go`, `abfrage_filter_test.go`, neu `filter_funktion_test.go` unter `src/hexagon/model`; neu `filter_namen_test.go` unter `src/hexagon/services/mock` | neu / update | Zeilen F1 bis F16 |
| `src/hexagon/model/export_test.go` | update | `model.FilterWert` ruft `filterWert` für die externen Tests: die Programmfehler der Auswertung selbst (F9) erreicht kein Aufruf von `FuehreAus`, das `PruefeFilter` vorher ruft, und der Linter `testpackage` lässt eine Testdatei im Paket `model` allein unter diesem Namen zu (Implementer, §6 *Pfad nachgetragen*) |
| `spec/spezifikation.md` | update | der Vertrag steht (Architect); die sechs *Stand*-Sätze „nicht geliefert“ in `SPEC-165` Nr. 4 und 5, `SPEC-167` Nr. 3 e, `SPEC-191` Nr. 2 d, `SPEC-196` Nr. 4 e und `SPEC-170` Einleitung entfernt der Implementer, wenn das Gelieferte sie trägt (Planner beim Start, 2026-12-02; nicht im Block, `SPEC-128` Nr. 3 m) |

**Leser:** jede Fallunterscheidung über `model.FilterAusdruck`. Gesucht vom Architect am 2026-12-01 auf `main` `e48f8583` (`grep` nach `FilterVergleich`, `FilterNicht`, `FilterVerknuepfung`, `FilterNull` unter `src/`, ohne Tests): `model/filter_typ.go` (Typprüfung), `model/abfrage_filter.go` (`filterNamen`, `filterWert`), `model/filter_ast.go`, `services/mock/deuten.go` (`filterNamen` für `redigiertFrei`; vorher nicht genannt) und die zwei Leser `urlparser/filter.go`, `urlparserv2/filter.go` (bauen Knoten, gehen nicht über den Baum; dieser Slice ändert sie nicht). Der Planner sucht beim Start neu.

**Neu gesucht beim Start** (Planner, 2026-12-02, `main` `6f4196d5`; `grep` nach `FilterVergleich`, `FilterNicht`, `FilterVerknuepfung`, `FilterNull`, `FilterAusdruck` und nach `.(type)` unter `src/`, `tests/` und `harness/vertraege/`; gelesen, nicht ausgeführt). **Gehen über den Baum** (Fallunterscheidung über `model.FilterAusdruck`) im Produktcode genau die vier Stellen der Anlage: `model/filter_typ.go` (Zeile 46), `model/abfrage_filter.go` (`filterNamen` Zeile 6, `filterWert` Zeile 45; Aufruf in `model/abfrage.go` Zeile 61), `services/mock/deuten.go` (`filterNamen` Zeile 198, gerufen allein von `redigiertFrei` Zeile 185); alle im Block. Kein weiterer Leser im Produktcode: `model/url_ast.go` deklariert den Typ, `model/abfrage_fehler.go`, `model/filter_typ_fehler.go` und `ports/outbound/abbildung.go` treffen allein den Namen `ErrFilterNichtBeobachtet`, `urlparser/parser.go` und `urlparserv2/parser.go` nennen den Typ in der Signatur von `LeseFilter`. **Bleiben gleich** (bauen Bäume von Hand oder gehen in Tests über sie, ohne dass ein Leser den neuen Knoten liefert, §1): die Hilfen und Generatoren der Tests `urlparser/filter_generator_test.go`, `filter_hilfe_test.go`, `urlparserv2/fl_generator_test.go`, `fl_hilfe_test.go` (Fallunterscheidung über die sechs Knoten, ohne Funktion), die Tests der Leser und `nebenlaeufig_test.go`, `zustand_test.go`, `einhaengung_test.go`, `helfer_test.go`; unter `src/hexagon/services/mock` `lesen_fehler_test.go`, `lesen_gleichzeitig_test.go`, `lesen_helfer_test.go`, `lesen_pflichten_test.go` (Bäume ohne Funktion, `redigiertFrei` liefert für sie dieselben Namen); `admin/fehlerabbildung_test.go`, `outbound/abbildung_test.go`, `inspection/port_test.go`, `session/beenden_test.go`, `workspace/helfer_test.go` und `tests/integration/filter_instant_test.go` (Bäume oder Fehlerwerte ohne Funktion). Unter `harness/vertraege/` kein Treffer. Kein Leser außerhalb des Blocks ändert sein Ergebnis (F16).

**Zusage · Fänger** (`AGENTS.md` §3.15; Architect, 2026-12-01). Alle Fänger bauen den Baum von Hand (kein Leser liefert den Knoten, §1); Generatoren und Orakel ohne Code des Modells.

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| F1 | Die zwei Typen erfüllen `FilterAusdruck` als Wert, zwei unabhängig gebaute gleiche Bäume sind `reflect.DeepEqual`, eine Kopie teilt nichts (`SPEC-165` Nr. 1, 2, 4) | `filter_ast_test.go`, Schleife über die acht Knotentypen; Kopie eines Baums mit Funktion, Änderung an der Kopie, Original unverändert | Argumente als Slice `[]FilterAusdruck` | andere |
| F2 | `FilterNamen` liefert jeden Namen an jeder Stelle in der Folge des Textes mit Wiederholung (`SPEC-165` Nr. 5) | `filter_ast_test.go`, Generator über die Kindstellen der acht Typen (Links, Rechts, Operand, Argument, Erstes, Zweites) bis Tiefe 3, Orakel eigene Liste; Name zweimal | Argument von `FilterFunktion1` ausgelassen; `Zweites` ausgelassen; Folge `Zweites` vor `Erstes`; Doppelte entfernt | andere |
| F3 | Interpreter: ein Name allein im Argument einer Funktion, den eine Entity nicht kennt, ist `nicht_beobachtet` (`SPEC-191` Nr. 2 b) | `abfrage_filter_test.go`, Schleife über die sechs Funktionen und jede Argumentstelle | der Interpreter sammelt ohne `FilterNamen` | andere |
| F4 | Mock: ein Wert der Art `redigiert` in einer Property, die allein im Argument einer Funktion steht, ergibt `ODR-E9001` vor der Auswertung (`SPEC-196` Nr. 4 e) | `services/mock/filter_namen_test.go`, Optionen von Hand mit `FilterFunktion1` und `FilterFunktion2`, je Argumentstelle | `deuten.go` behält den eigenen Gang ohne Funktion | andere |
| F5 | Klasse jedes Arguments: Text und `null` gelten, Wahrheit, Zahl, Guid, Datum, Zeitpunkt sind `typ_unvertraeglich` (`SPEC-167` Nr. 3 e, 4 d) | `filter_typ_test.go`, Schleife sechs Funktionen × Argumentstelle × sieben Klassen (als Literal und als Property) | `Zweites` nicht geprüft; `null` abgewiesen; Zahl als Text angenommen | andere |
| F6 | Typ des Knotens im Elternknoten: `FilterFunktion1` ist Text (Vergleich mit Text gilt, mit Zahl `typ_unvertraeglich`, als Wurzel und unter `not`, `and`, `or` `nicht_boolesch`), `FilterFunktion2` ist Wahrheit (Wurzel, `not`, `and`, `or`, `eq true`, `eq null` gelten, `eq 'a'` `typ_unvertraeglich`) (`SPEC-167` Nr. 2, 3 e) | ebenda, Schleife Knotentyp × Stelle im Elternknoten | `FilterFunktion2` als Text; `FilterFunktion1` als Wahrheit | andere |
| F7 | Folge: Teilbaum und Klasse von `Erstes` vor `Zweites`, erster Verstoß entscheidet, `beobachtet` danach nicht mehr gerufen (`SPEC-167` Nr. 3, 3 e) | ebenda, Zusatztabelle unten: je Paar von Verstößen in `Erstes` und `Zweites` beide Reihenfolgen; Fake von `beobachtet` zählt die Aufrufe | beide Teilbäume vor der Klasse; `Zweites` zuerst | andere |
| F8 | Im Argument: nicht unterstützter Typ, Navigation, offener Typ `typ_nicht_unterstuetzt`, nicht beobachtet `nicht_beobachtet`, unbekannt `eigenschaft_unbekannt` (`SPEC-167` Nr. 3 a, 3 e) | ebenda, Schleife Argumentstelle × fünf Fälle | Property im Argument ohne die Regel von Nr. 3 a | andere |
| F9 | Programmfehler: `Name` außerhalb der sechs, `Name` am anderen Typ (sechs Paare), Argument `nil` je Stelle sind `ErrUngueltig`, in `PruefeFilter` und in der Auswertung (`SPEC-167` Nr. 7, `SPEC-190` Nr. 3 g) | ebenda und `filter_funktion_test.go`, Schleife über die Paare und Stellen | `Name` nicht gegen den Typ geprüft; `nil` als `null` gelesen | andere |
| F10 | `tolower`, `toupper`: einfache Fallabbildung je Codepunkt, Zahl der Codepunkte gleich (`SPEC-191` Nr. 2 d) | `filter_funktion_test.go`, Schleife über U+0000 bis U+FFFF ohne Surrogate, Orakel `unicode.ToLower`/`ToUpper` je Codepunkt, Wert mit dem Codepunkt vorn, in der Mitte, hinten | nur ASCII `A` bis `Z`; `strings.ToUpperSpecial` mit Locale | andere |
| F11 | `trim`: `White_Space` am Anfang und am Ende entfernt, im Inneren nichts, U+200B und U+FEFF bleiben, nur Leerraum ergibt den leeren Text (`SPEC-191` Nr. 2 d) | ebenda, Schleife über U+0000 bis U+FFFF an Anfang, Ende und Mitte, Orakel `unicode.IsSpace` | nur U+0020; nur links; auch innen | andere |
| F12 | `substringof`, `startswith`, `endswith`: bytegleich, Schreibweise zählt, Folge der Argumente, der leere Text (`SPEC-191` Nr. 2 d) | ebenda, Tabelle der Paare: gleich, Präfix, Suffix, Mitte, fehlt, leer in beiden Stellen, nur Schreibweise verschieden, Zeichen jenseits von ASCII; je Paar beide Argumentfolgen | Argumente vertauscht; `strings.EqualFold`; leerer Text falsch | andere |
| F13 | `null` in einem Argument: `FilterFunktion1` `null`, `FilterFunktion2` unbekannt; Wurzel, `not`, `eq false` lassen nicht durch, `ne true` lässt durch (`SPEC-191` Nr. 2 d) | ebenda, Schleife sechs Funktionen × Argumentstelle × Quelle des `null` (Property, `FilterNull`, innere Funktion) × fünf Einbettungen | `null` als leerer Text; unbekannt als falsch | andere |
| F14 | Verschachtelung und Ergebnis als Operand: `substringof('a',tolower(Name)) eq true`, `tolower(tolower(Name))`, `tolower(A) eq toupper(B)`; jedes Argument ausgewertet, auch nach `null` (`SPEC-191` Nr. 2 c, 2 d) | ebenda, Fälle je Form; ein Argument mit `redigiert` nach einem `null` ergibt `ErrUngueltig` | Auswertung endet am ersten `null` | andere |
| F15 | Gleichzeitige Aufrufe der Auswertung und von `FilterNamen` beeinflussen sich nicht; kein Zustand des Pakets (`SPEC-190` Nr. 6, `SPEC-166` Nr. 8) | `filter_funktion_test.go`, 8 Goroutinen auf demselben Baum und denselben Entities unter `make test-race`, je Prozess `-test.count=1` | Cache der Fallabbildung in einer Map des Pakets | nebenläufig |
| F16 | Keine Antwort des Binary ändert sich; der Leser der Version `4.0` liefert für jeden Aufruf weiter `filter` (`SPEC-165` Nr. 4, `SPEC-170`) | die bestehenden Tests der Leser, des Interpreters und von `tests/integration` laufen unverändert | keine (Bestand) | andere |
| N1 | Akzeptiertes Negativ: die Regeln des fremden Dienstes (Schreibweise, Leerraum von `trim`, Locale und Sonderfälle der Fallabbildung) sind nicht gemessen. Grund und Folge: `SPEC-191` *Ungeprüft*. Maß: 3 von 3 Annahmen ungemessen; das Handbuch nennt sie mit [`slice-v2-filter-funktionen`](../in-progress/slice-v2-filter-funktionen.md) | keiner | keine | andere |
| N2 | Akzeptiertes Negativ: ein Text, der kein gültiges UTF-8 ist, in einer Funktion. Grund: die Leser liefern gültiges UTF-8. Maß: jede ungültige Bytefolge, 0 Fälle geprüft (`SPEC-191` *Ungeprüft*) | keiner | keine | andere |

**Handoff (Implementer, 2026-12-02): Mutation je Zusage** (`AGENTS.md` §3.10, §3.15). Je Zeile eine Änderung am Produktcode, angewandt auf eine Kopie im Container (Image `golang:1.27.1-trixie` aus dem Pin von `RACE_IMAGE`, 4 CPUs, 4 GiB, ohne Netz, ohne Mount), danach `go test -count=1 -run <Test>` über das Paket; *rot* heißt: der Test schlägt mit der genannten Meldung fehl, nicht der Bau. Jede Mutation: 1 Lauf, rot in 1 von 1 (die Mengen sind erschöpfend und ohne Zufall); F15 je Prozess unter dem Detektor wie unten. Messender: Implementer.

| Zeile | Mutation | roter Test | Meldung (gekürzt) |
|---|---|---|---|
| F1 | zusätzliches Feld `[]FilterAusdruck` in `FilterFunktion1`; `map` in `FilterFunktion2` | `TestFilterNurWerte` | `FilterFunktion1.x: slice im Typ`, `FilterFunktion2.x: map im Typ` |
| F2 | `Argument` ausgelassen; `Zweites` ausgelassen; `Zweites` vor `Erstes`; Doppelte entfernt | `TestFilterNamen` | `[] erwartet [A]`; `[A] erwartet [A B]`; `[B A] erwartet [A B]`; `eq(A,A): [A] erwartet [A A]` |
| F3 | Stufe 5 sammelt mit eigenem Gang über die sechs alten Knoten statt `FilterNamen` | `TestFilterFunktionEigenschaftFehlt` | `ErrUngueltig` statt `$filter:nicht_beobachtet` |
| F4 | `redigiertFrei` mit eigenem Gang ohne Funktion; mit `FilterNamen` über einen Baum ohne `Zweites` | `TestRedigiertImArgument` | `ODR-E6005` statt `ODR-E9001` (an `tolower(Name)` bzw. `substringof('a',Name)`) |
| F5 | Klasse von `Zweites` nicht geprüft; `null` abgewiesen; Zahl als Text | `TestFunktionArgumentKlasse` | `substringof(_,x) mit Literal Wahrheit: nil`; `tolower(x) mit null: typ_unvertraeglich`; `tolower(x) mit Literal Zahl: nil` |
| F6 | `FilterFunktion2` als Text; `FilterFunktion1` als Wahrheit | `TestFunktionTypImElternknoten` | `tolower(Name) eq endswith: nil`; `tolower(Name) an Wurzel: nil, erwartet nicht_boolesch` |
| F7 | beide Teilbäume vor den Klassen; `Zweites` zuerst | `TestFunktionFolge` | `substringof(1,Foo): eigenschaft_unbekannt, erwartet typ_unvertraeglich`, Maske `[Id]` statt `[]`; `substringof(Foo,not Id): nicht_boolesch, erwartet eigenschaft_unbekannt` |
| F8 | eine Property im Argument gilt als Text ohne Nr. 3 a | `TestFunktionArgumentEigenschaft` | `tolower(x) nicht unterstützt: nil` |
| F9 | Typprüfung: `FilterFunktion1` nimmt die Namen von `FilterFunktion2` an; `FilterFunktion2` nimmt `trim` an; Argument `nil` als `null`; Name vor den Argumenten (§6, *Lesart*). Auswertung: Name nicht geprüft; Argument `nil` als `null` | `TestFunktionProgrammfehler`; `TestFunktionAuswertungProgrammfehler` | `FilterFunktion1 mit endswith an Links von eq: <nil>`; `FilterFunktion2 mit trim an Wurzel: <nil>`; `nil an substringof(x,_): <nil>`; `Verstoß vor Name1: kein FilterTypFehler`; `FilterFunktion1{Name:""}: <nil>`; `tolower(nil): <nil>` |
| F10 | nur ASCII `A` bis `Z`; `strings.ToUpperSpecial(unicode.TurkishCase)`; nur bis U+FFFF; Fix-Runde (Review F-1): `toupper` ohne Osage klein U+104D8 bis U+104FB (R11 des Reviews); `tolower` ohne Warang Citi groß U+118A0 bis U+118BF (kein Vielfaches von 64 im Block); `toupper` über U+FFFF an der letzten Stelle ausgelassen | `TestFunktionFallabbildung` | `tolower(U+00C0): Àab, erwartet àab`; `toupper(U+0069): İAB, erwartet IAB`; `tolower(U+10400)`; `toupper(U+104D8 an [U+104D8 A b])` an allen drei Stellen; `tolower(U+118A0 …)` an allen drei Stellen; `toupper(U+10428 an [A b U+10428])` |
| F11 | nur U+0020; nur links; auch innen | `TestFunktionTrim` | `trim("\tab")` (Tab); `trim("ab\t")`; `trim("a\tb"): ab` |
| F12 | Argumente von `substringof` vertauscht; `startswith` mit `strings.EqualFold`; der leere Text kommt nicht vor | `TestFunktionVergleich` | `substringof("","a"): false`; `startswith("a","A"): true`; `substringof("",""): false` |
| F13 | `null` als leerer Text; unbekannt als falsch | `TestFunktionNull` | `tolower(x), null aus Property, eq null: [] erwartet [1]`; `substringof(x,_), null aus Property, not: [1] erwartet []` |
| F14 | Auswertung endet am ersten `null`; `null` vor der Prüfung der Art | `TestFunktionArgumentArt` | `startswith(N,tolower(M)) mit Art boolean: <nil>`; `substringof(M,N) mit Art boolean: <nil>` |
| F15 | Cache der Fallabbildung in einer Map des Pakets | `TestFunktionGleichzeitig` unter dem Detektor | `WARNING: DATA RACE`; Rate unten |
| F16 | keine (Bestand) | alle bestehenden Tests der Pakete grün, `make gates` | — |

**F15, Rate** (`AGENTS.md` §3.10): Test-Binary mit `go test -race -c`, je Seite 20 Prozessläufe `-test.run '^TestFunktionGleichzeitig$' -test.count=1` im selben Container (4 CPUs): mit der Mutation rot in 20 von 20, ohne sie in 0 von 20; Last des Hosts (Load Average, 1 min) 4,77 vor beiden Blöcken. Ein Datenrennen zählt der Detektor je Prozess; die Zusage ist damit in jedem Lauf gefangen. Messender: Implementer.

**Mengen, Generatoren, Orakel** (`implement-slice` Schritt 14; Zahl der Elemente, die der Test zählt):

- F2: Generator `fnGenerator` über die Kindstellen der acht Typen bis Tiefe 3; Blätter `A`, `B`, Literal, `null`, Kind `nil`, Zeiger, fremder Knoten (7), Knoten `not`, `FilterFunktion1`, Vergleich, Verknüpfung, `FilterFunktion2`; Orakel: die Liste jedes Knotens entsteht beim Bau aus den Listen der Kinder; 85176 Bäume (Zählprüfung `fnGeneratorMenge`), dazu 4 Goldens.
- F3: 9 Argumentstellen und eine Tiefe von zwei Funktionen × Lücke an jeder von 3 Entities: 30. F4: 9 Argumentstellen und 2 in der Tiefe: 11.
- F5: 9 Argumentstellen × 15 Argumente (7 Klassen als Literal, 8 Properties) × Rest Text und `null`: 270. F6: 2 Typen × 3 Namen × (8 Stellen + 6 Operatoren × 14 Partner beider Seiten + 9 Argumentstellen): 606. F7: 3 Namen × (9 × 9 Paare + 9) + 3 Namen × 9 × 3 Einbettungen; die Maske zählt jeden Aufruf. F8: 9 × 6. F9: 8 Stellen × 53 Programmfehler, dazu 9 × 5 Fälle der Folge; in der Auswertung 82.
- F10: Codepunkte U+0000 bis U+FFFF ohne Surrogate (63488, Zählprüfung `ffBMPMenge`) × 2 Funktionen × 3 Stellen, Orakel `unicode.ToLower` bzw. `unicode.ToUpper` je Codepunkt; über U+FFFF je Richtung jeder Codepunkt, den das Orakel ändert (307 je Richtung, Tabellen von Go 1.27.1, Zählprüfung `ffUeberMitAbbildung`), an allen drei Stellen, und von den übrigen jeder 64. (16384 Vielfache von 64, davon 6 mit Abbildung: 16378 je Richtung, Zählprüfung `ffUeberStichprobeMitAbbildung`) in der Mitte; 7 Goldens.
- F11: dieselben 63488 × 4 Formen (Anfang, Ende, Mitte, zweimal allein); Orakel aus dem Wortlaut von `SPEC-191` Nr. 2 d (U+0009 bis U+000D, U+0020, U+0085, U+00A0, Kategorie `Z`), 25 Codepunkte im Leerraum (Zählprüfung `ffLeerraumMenge`); 3 Goldens.
- F12: alle Texte der Länge 0 bis 3 über `a`, `b`, `A`, `é` (85) als geordnete Paare × 3 Funktionen: 21675; Orakel über Bytes ohne das Paket `strings`; 19 Goldens mit Namen der Form und 4 über Literale.
- F13: 9 × 3 Quellen × 5 Einbettungen + 3 × 5 mit beiden Argumenten `null`: 150. F14: 12 Goldens über `FuehreAus`; 9 Arten × 9 Stellen × 4 Formen: 324, dazu 9 über `FuehreAus`. F15: 8 Goroutinen × 1000 Aufrufe über die 12 Goldens.

**Prüfgrenzen** (akzeptierte Negative, `implement-slice` Schritt 14): (1) `tolower`, `toupper` über U+FFFF (Fix-Runde, Festlegung des Architect zu Review F-1): jeder Codepunkt mit Fallabbildung ist an allen drei Stellen geprüft (307 von 307 je Richtung); das Auslassen eines Codepunkts oder Blocks mit Abbildung ist rot (R11, Warang Citi, letzte Stelle). Ungefangene Klasse sind die Codepunkte über U+FFFF **ohne** Fallabbildung, die eine fehlerhafte Abbildung trotzdem veränderte: geprüft 16378 von 1048269 je Richtung, an einer von drei Stellen (der Mitte). Grund: die volle Menge an drei Stellen kostete nach der Messung der BMP-Schleife (rund 1,2 µs je Auswertung unter dem Detektor) geschätzt 3,8 s je Richtung, 7,5 s für beide (Schätzung, kein Beleg), für Codepunkte, die die Tabelle der Standardbibliothek nicht abbildet. Folge: eine Abbildung, die einen Codepunkt ohne Fallabbildung über U+FFFF verändert und keines der 16378 Vielfachen von 64 trifft, bliebe grün; der Code ruft `unicode.ToLower` und `unicode.ToUpper` je Codepunkt, eine solche Abbildung entstünde nur durch eigenen Code. (2) `trim` über U+FFFF: 0 Codepunkte geprüft; die Menge von `SPEC-191` Nr. 2 d hat dort kein Element. Folge: ein `trim`, das einen Codepunkt über U+FFFF als Leerraum entfernte, bliebe grün.

**Messung der Laufzeit** (§6, *Laufzeit des Pakets*; `AGENTS.md` §3.10). Messender: Implementer; Host mit 20 Kernen, Last als Load Average (1 min) vor und nach jedem Lauf; je Lauf ein Container mit 4 CPUs, 4 GiB, `--memory-swap=4g`, ohne Netz, ohne Mount, leerer Bau-Cache, Image `golang:1.27.1-trixie` (Pin von `RACE_IMAGE`).

- *Zeit je Test* (`go test -count=1 -json` über `src/hexagon/model` und `src/hexagon/services/mock` in einem Aufruf, ohne und mit `-race`; Stand des Slice mit der Schleife über U+FFFF; Last 5,53 vorher, 4,59 nach dem Lauf ohne, 3,43 nach dem Lauf mit dem Detektor). In Sekunden, ohne / mit Detektor: `TestFunktionFallabbildung` 0,12 / 0,51; `TestFunktionTrim` 0,05 / 0,15; `TestFilterNamen` 0,02 / 0,06; `TestFunktionVergleich` 0,00 / 0,01; `TestFunktionGleichzeitig` 0,00 / 0,01; `TestFunktionTypImElternknoten` 0,00 / 0,01; die übrigen neuen Tests (`TestFilterFunktionWert`, `TestFunktionAuswertungProgrammfehler`, `TestFunktionNull`, `TestFunktionVerschachtelt`, `TestFunktionArgumentArt`, `TestFunktionArgumentKlasse`, `TestFunktionFolge`, `TestFunktionArgumentEigenschaft`, `TestFunktionProgrammfehler`, `TestFilterFunktionEigenschaftFehlt`, `TestRedigiertImArgument`) und die geänderten `TestFilterNurWerte`, `TestFilterKnoten` je 0,00 / 0,00 (unter 5 ms). Summe der neuen Tests unter dem Detektor rund 0,75 s. Paket `model` in diesem Lauf 30,9 / 97,2.
- *Zeit je Test nach der Fix-Runde* (gleiche Form, Stand mit der vollen Menge über U+FFFF aus Review F-1, nach dem Merge von `main`; Last 4,69 vorher, 5,39 nach dem Lauf ohne, 3,70 nach dem Lauf mit dem Detektor): `TestFunktionFallabbildung` 0,27 / 0,79; `TestFunktionTrim` 0,08 / 0,16; `TestFilterNamen` 0,01 / 0,07; `TestFunktionVergleich` 0,01 / 0,01; `TestFunktionGleichzeitig` 0,00 / 0,01; `TestFunktionTypImElternknoten` 0,00 / 0,01; die übrigen wie oben unter 5 ms. Summe der neuen Tests unter dem Detektor rund 1,05 s. Paket `model` in diesem Lauf 32,6 / 99,6.
- *Zeile des Pakets `model` aus einem frischen Lauf in der Form von `SPEC-217` Nr. 5 c* (`go test -race -count=1 -trimpath -buildvcs=false ./...`, alle Pakete in einem Aufruf): vor dem Slice (Stand `c7155e2e`, Code gleich der Basis `6f4196d5`) 164,99 s, Last 4,93 vorher und 6,35 nachher; nach dem Slice (Stand `05011559`, ohne die Schleife über U+FFFF, die nach der Zeit je Test rund 0,05 s trägt) 163,35 s, Last 3,70 vorher und 5,76 nachher. Je ein Lauf je Seite: der Unterschied liegt in der Streuung, ein Gewinn oder Verlust ist nicht behauptet. Lokal weit unter 450 s; kein Befund an den Planner. Kein neuer Test misst Zeit (`SPEC-122` Nr. 11 j entfällt).
- *Zeile des Pakets `model` nach dem Merge von `main`* (Review F-6; mit den Tests von [slice-metadata-xml-typen](../done/slice-metadata-xml-typen.md) und der vollen Menge über U+FFFF; frischer Lauf der Stufe `race` von `make gates` auf `bf552b8e`, `pruefung race`, Bau durch `docker build` ohne Begrenzung der CPUs): 161,3 s; Last 4,34 (1 min) kurz nach dem Lauf, vor dem Lauf nicht erfasst. Ein Lauf, andere Form als die beiden Zeilen darüber; lokal weit unter 450 s, kein Befund.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): W1 und W2 (§6) sind beantwortet und der Vertrag liegt auf `main`; für W1 heißt das: [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) ist `Accepted` (erfüllt, Entscheidung des Users 2026-12-01). Der Vertrag liegt auf `main` (Architect, 2026-12-01). Der Slice darf vor dem Trigger der Welle starten ([Welle](../welle-odata-v2-iam.md) §2): er ändert `src/hexagon/model` und den Gang über den Baum in `src/hexagon/services/mock/deuten.go` (§3), keinen V2-Adapter, kein Handbuch und keine Antwort des Binary. **Eingetreten** (Planner, 2026-12-02): [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) ist `Accepted`, der Vertrag samt Raster und Tabelle liegt auf `main` (seit `a15c8f26`), und [slice-race-laufzeit-modell](../done/slice-race-laufzeit-modell.md) ist gemergt (`d3e5e284`; Bedingung aus §6, *Gemeinsame Dateien beim Start*). Worktree `/Development/odata-recorder-wt-filter`, Zweig `slice-v2-filter-funktionen-modell` von `main` nach dem Commit des Starts.

**Kollision beim Start geprüft** (Planner, 2026-12-02, gelesen, nicht ausgeführt): [slice-metadata-xml-typen](../done/slice-metadata-xml-typen.md) (`git diff main...slice-metadata-xml-typen`, Stand `74b25ba9`) hat keinen Pfad des Blocks gemeinsam. Unter `src/hexagon/model` ändert er `redaktor.go`, `redaktor_test.go`, `redaktor_url_body_test.go` und legt `redaktor_edmx_test.go`, `xmltyp.go`, `xmltyp_test.go` an, dieser Slice die Dateien des Filters und `filter_funktion.go`; neue Hilfen in Tests desselben Pakets tragen ein eigenes Präfix, damit beim Merge kein Name doppelt ist. `deuten.go` und `src/hexagon/services/mock` berührt er nicht. In `spec/spezifikation.md` ändert er `SPEC-118`, `SPEC-170` Nr. 6 (*Atom*, rund 40 Zeilen nach der Einleitung von `SPEC-170`), drei weitere Stellen und eine Zeile am Ende der Änderungs-Tabelle; dieser Slice entfernt die *Stand*-Sätze in `SPEC-165`, `SPEC-167`, `SPEC-191`, `SPEC-196` und der Einleitung von `SPEC-170` (§3). Legen beide eine Zeile am Ende der Änderungs-Tabelle an, bleiben beim Merge beide. Die gemeinsame Kopplung ist die Laufzeit des Pakets `model` unter dem Detektor: beide fügen ihm Tests hinzu (§6). Sein Plan nennt allein Dateien im Block, eine Überdeckung von Verzeichnissen nach `SPEC-128` Nr. 11 gibt es nicht. Kein Plan in `open/` oder `next/` nennt `deuten.go`.

**Marke:** beim Start gesetzt, unten.

**Größenmarke** (Teil des Architect):

```groessenmarke
pfad: src/hexagon/model/filter_ast.go
pfad: src/hexagon/model/filter_ast_test.go
pfad: src/hexagon/model/filter_typ.go
pfad: src/hexagon/model/filter_typ_test.go
pfad: src/hexagon/model/abfrage.go
pfad: src/hexagon/model/abfrage_filter.go
pfad: src/hexagon/model/abfrage_filter_test.go
pfad: src/hexagon/model/filter_funktion.go
pfad: src/hexagon/model/filter_funktion_test.go
pfad: src/hexagon/services/mock/deuten.go
pfad: src/hexagon/services/mock/filter_namen_test.go
pfad: src/hexagon/model/export_test.go
produktcode: 220
fakes: 0
basis: 6f4196d5
schaetzung: 1665
marke: 2300
```

Marke beim Start gesetzt (Planner, 2026-12-02, `AGENTS.md` §3.14, `SPEC-128` Nr. 1): 17 Zeilen `andere` (F1 bis F14, F16, N1, N2), eine `nebenläufig` (F15), `produktcode` 220, `fakes` 0 ergeben *S* = 1665 und *M* = 2300; keine Schnittfrage. Metrik: Summe aus Einfügungen und Löschungen von `git diff --numstat 6f4196d5..<letzter Commit des Slice>` über die Pfade des Blocks, Tests eingeschlossen. Basis ist der letzte Commit von `slice-mv` auf `main` vor dem Start, ohne Code des Slice. Beim Start kam kein Pfad hinzu (§3, *Neu gesucht beim Start*); `spec/spezifikation.md` steht nicht im Block (`SPEC-128` Nr. 3 m). Bekommt die Tabelle eine Zeile mehr, setzt der Planner die Marke vor dem ersten Code-Commit neu (`ersetzt` mit Grund). Kein Teil ist für einen Schnitt beim Handoff benannt.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): die Formel stellt beim Start die Schnittfrage; dann schneidet der Planner vor dem Code je Funktion oder zwischen Typprüfung und Auswertung.
- `in-progress` → `open` (blockiert): [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) ist nicht `Accepted`, oder eine Randform hat keinen Ort.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

DoD vollständig, Review und Verifikation ohne offenes HIGH oder MEDIUM, `make gates` grün, und die Closure-Notiz mit Lerneintrag liegt in §7.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- **W1, Annahme der ADR zum versionierten Adapter** (vor dem ersten Code-Commit der Welle): [ADR-0011](../../adr/README.md) nimmt an, dass sich der V2-Umfang auf die vorhandenen Begriffe des Modells abbilden lässt, und sagt: kippt das, weil ein V2-Konstrukt ein neues Modellelement braucht, kippt die Entscheidung gegen die verworfene Option D. Die Welle braucht neue Elemente: Funktionsknoten (hier), die Unterscheidung der zwei Zeittypen ([`slice-v2-datetimeoffset`](../open/slice-v2-datetimeoffset.md)), den Folge-Link ([`slice-v2-paging-bausteine`](../open/slice-v2-paging-bausteine.md)). Trägt die Annahme (versionsneutrale Elemente im gemeinsamen Modell) oder braucht es eine neue ADR? **Antwort des Architect (2026-12-01):** die angenommene ADR trägt nicht; ihr Re-Evaluierungs-Trigger (Annahme 1) ist eingetreten, und ihr Satz „Die Ports und das Domain-Modell bleiben, wie sie sind“ schließt die Knoten aus. Eine Nachbesserung der angenommenen ADR gibt es nicht: die Folge-ADR [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) (löst die vorige ab) entscheidet G mit versionsneutraler Erweiterung unter vier Bedingungen; sie gilt für alle drei Elemente der Welle, die zwei übrigen prüft der Architect vor dem Code ihres Slice gegen die Bedingungen. Der Vertrag (`SPEC-165` Nr. 4, 5, `SPEC-167`, `SPEC-191` Nr. 2 d, `SPEC-170` Einleitung) liegt unter ihr, *Stand:* nicht geliefert — **Ausgang:** beantwortet, Entscheidung des Users 2026-12-01: die Folge-ADR ist `Accepted`, die vorige `Superseded`.
- **W2, Menge der Funktionen:** der Auftrag nennt „substringof, startswith u. a.“. **Vorschlag** des Planners: `substringof`, `startswith`, `endswith`, `tolower`, `toupper`; jede andere Funktion bleibt `ODR-E6006` — **Ausgang:** beantwortet als gekennzeichnete Annahme (Architect, 2026-12-01, nach der Freigabe der Empfehlungen durch den User): die Menge des geänderten Vorschlags darunter, mit `trim`; sie steht in `SPEC-165` Nr. 4. Widerspricht der User, ändert der Architect die Menge vor dem ersten Code-Commit.
- **W2, Änderung des Vorschlags** (`2026-12-01-sap-handbuch-odata-v2-abgleich`; gelesen, nicht gemessen): der Hersteller nennt als Zeichenketten-Funktionen `endswith`, `startswith`, `substringof`, `tolower`, `toupper` und `trim`; der Vorschlag nimmt `trim` zusätzlich auf. Die Verschachtelung `substringof(…,tolower(…)) eq true` ist dort üblich und gehört ins Raster. Offene Zusatzfragen, nicht Teil des Vorschlags: der Operator `in` (der Hersteller nutzt ihn auch für den Benutzerstatus) und Pfade wie `manager/userId` im Ausdruck; beide sind heute außerhalb des Umfangs — **Ausgang:** beantwortet als gekennzeichnete Annahme (Architect, 2026-12-01): die sechs Funktionen; `in` und Pfade bleiben außerhalb (`ODR-E6006`, `SPEC-173` Nr. 5), weil sie neue Knoten ohne Auftrag wären; die Verschachtelung steht in F14 und im Raster.
- Verhalten je Funktion (Groß- und Kleinschreibung, `null` als Argument, Reihenfolge der Argumente von `substringof`, Wahrheitswert mit und ohne `eq true`, `tolower` jenseits von ASCII) — **Ausgang:** entschieden in `SPEC-165` Nr. 4 (Folge der Argumente), `SPEC-167` Nr. 3 e (`eq true`) und `SPEC-191` Nr. 2 d (Schreibweise, `null`, Fallabbildung, Leerraum, je mit Entscheidung); was der fremde Dienst tut, ist N1.
- **Startausnahme der Welle** (`welle-odata-v2-iam` §2: „ändert allein `src/hexagon/model`“): der Slice ändert auch `src/hexagon/services/mock/deuten.go` (§3; ohne Wirkung am Binary, solange kein Leser den Knoten liefert). Die Ausnahme trägt in der Sache; ihr Wortlaut ist zu eng — **Ausgang:** beantwortet, Planner 2026-12-01: §2 der Welle nennt `deuten.go`; die Ausnahme gilt auch gegenüber [`slice-metadata-xml-typen`](../done/slice-metadata-xml-typen.md) im Trigger der Welle. Beim Start nachgeprüft (Planner, 2026-12-02): [§2 der Welle](../welle-odata-v2-iam.md) nennt `deuten.go`; `filterNamen` in `deuten.go` ist auf `main` `6f4196d5` der eigene Gang über die sechs Knoten (Zeile 198), gerufen allein von `redigiertFrei`; [slice-metadata-xml-typen](../done/slice-metadata-xml-typen.md) und kein Plan in `open/` oder `next/` nennen die Datei.
- **Gemeinsame Dateien beim Start:** [slice-race-laufzeit-modell](../done/slice-race-laufzeit-modell.md) ändert Tests unter `src/hexagon/model` (am 2026-12-01 ohne gemeinsame Datei mit §3), [slice-v2-funktionsimport](../done/slice-v2-funktionsimport.md) ändert `src/hexagon/services/mock/` (ohne `deuten.go`). Zusatz des Planners (2026-12-01): F10 und F11 laufen über U+0000 bis U+FFFF im Paket `src/hexagon/model`, dessen Laufzeit unter dem Detektor in der CI über der Grenze liegt ([CO-040](../../carveouts/done/CO-040-race-gate-rot-in-der-ci.md)); ein Start vor dem Merge von `slice-race-laufzeit-modell` verschiebt dessen Messung und Projektion. Empfehlung: Start nach dessen Merge, sonst misst der Implementer die Zeit seiner neuen Tests unter dem Detektor und nennt sie im Plan — **Ausgang:** beantwortet (Planner beim Start, 2026-12-02): Start nach dem Merge (`d3e5e284`); die Messung der Laufzeit bleibt als eigenes Risiko darunter, weil sie nicht am Zeitpunkt des Starts hängt.
- **Laufzeit des Pakets `src/hexagon/model` unter dem Detektor** (Planner beim Start, 2026-12-02): F10 und F11 laufen je über U+0000 bis U+FFFF ohne Surrogate an drei Stellen, F2 über einen Generator bis Tiefe 3, F5, F7 und F13 über Produkte von Mengen; alle im Paket `model`, das [CO-040](../../carveouts/done/CO-040-race-gate-rot-in-der-ci.md) (aufgelöst) im Geltungsbereich führte und für das [slice-race-laufzeit-modell](../done/slice-race-laufzeit-modell.md) lokal 173,5 bis 219,3 s in der Form von `SPEC-217` Nr. 5 c und auf einer Maschine wie im roten Lauf rund 290 s schätzt (Schätzung, kein Beleg). [slice-metadata-xml-typen](../done/slice-metadata-xml-typen.md) fügt demselben Paket Generatoren hinzu; beide Zeiten addieren sich nach beiden Merges (`BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze`, 7×). Der Implementer nennt in §3 die Zeit jedes neuen Tests in `model` aus einem Lauf mit `-json` ohne und unter dem Detektor und die Zeile des Pakets `model` aus einem frischen Lauf der Stufe `race` vor und nach dem Slice, mit Last des Hosts und Messendem (`AGENTS.md` §3.10); mehr als 450 s ist ein Befund an den Planner (`SPEC-122` Nr. 5, *Abstand zur Grenze*), kein Fall und keine Wiederholung entfällt (*Nicht mit einer höheren Grenze*); ein Unterpaket nach `SPEC-122` Nr. 11 wäre eine Änderung von §3 und des Blocks. Misst ein neuer Test Zeit, gilt `SPEC-122` Nr. 11 j *Fänger, die Zeit messen* — **Ausgang:** offen; Adresse: Implementer (Messung), Planner (Befund). Messung geliefert (Implementer, 2026-12-02, §3 *Messung der Laufzeit*): die neuen Tests tragen unter dem Detektor rund 0,75 s, die Zeile von `model` lag vor und nach dem Slice bei 165,0 und 163,4 s; kein Befund, kein neuer Test misst Zeit. **Ausgang bei der Closure** (Planner, 2026-12-02, Verifikation V-1): entfallen; nach dem Merge von `main` 161,3 s in der frischen Stufe `race` auf `bf552b8e`, weit unter 450 s, kein Befund an den Planner.
- **Pfad nachgetragen** (Implementer, 2026-12-02): die Fänger von F9 in der Auswertung und F10 bis F12 rufen `filterWert` ohne die Typprüfung davor; eine Testdatei im Paket `model` (nicht `model_test`) meldet der Linter `testpackage`, außer unter dem Namen `export_test.go` (`.golangci.yml`, `skip-regexp`). Deshalb trägt `src/hexagon/model/export_test.go` die Hilfe `FilterWert` (vier Zeilen); §3 und der Block nennen den Pfad, die Marke bleibt (die Formel von `SPEC-128` Nr. 1 zählt die Zeilen der Tabelle, keine Pfade), und kein anderer offener Plan nennt die Datei — **Ausgang:** offen; Adresse: Planner (Bestätigung des Pfades im Block). **Ausgang bei der Closure** (Planner, 2026-12-02, Verifikation V-1): eingetreten; der Pfad ist bestätigt, er steht im Block und in §3, die Marke bleibt 2300 (die Formel zählt Zeilen der Tabelle), Messung 1281 auf `9f22a25f` (Verifikation, gleich `make groessenmarke`).
- **Lesart: der Name einer Funktion ist die Regel ihres Knotens** (Implementer, 2026-12-02): `SPEC-167` Nr. 7 („auch hier entscheidet der erste Fund der Folge von Nr. 3“) und Nr. 3 („die Kinder eines Knotens vor seiner eigenen Regel“) tragen die Folge; ein Name außerhalb der sechs oder am anderen Typ wird nach beiden Argumenten geprüft, wie der Operator einer Verknüpfung und eines Vergleichs. Ein Verstoß im Argument geht dem falschen Namen vor, ein Argument `nil` in `Erstes` einem Verstoß in `Zweites` (Fänger `TestFunktionProgrammfehler`, Mutation F9d) — **Ausgang:** offen; Adresse: Architect (Bestätigung der Lesart; widerspricht er, prüft der Code den Namen vor den Argumenten, und F9d kehrt sich um). **Antwort des Architect (2026-12-02, Review F-3):** die Lesart gilt; der Plan hat richtig behauptet, der Bestand prüft den `Op` ebenso nach den Operanden. `SPEC-167` Nr. 7 sagt es jetzt ausdrücklich (Wortlaut, Verhalten unverändert), die Zusatztabelle des Rasters führt die zwei Paare mit Fänger F9d — **Ausgang:** beantwortet.
- **Wortlaut von `SPEC-165` Nr. 4** (Review F-7): „die Zeichenketten-Funktionen von OData V2“ nannte die Version in der Regel des Elements, gegen Bedingung (a) von [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md); die Entscheidung gilt, der Satz war Herkunft im Wortlaut einer Regel. Die Menge heißt jetzt „sechs Funktionen über Text“; dass allein der Leser der Version `2.0` den Knoten liefert, bleibt, denn das ist eine Regel des Lesers, nicht des Elements — **Ausgang:** beantwortet (Architect, 2026-12-02).
- **Allaussage „keiner geht selbst über den Baum“** (`SPEC-165` Nr. 5; Review F-2): akzeptiertes Negativ (Architect, 2026-12-02). Ungefangene Klasse: ein zweiter, *vollständiger* Gang über den Baum neben `FilterNamen`; von den zwei Formen eines eigenen Gangs (lässt das Argument einer Funktion aus · führt es) fangen F3 und F4 die erste, die zweite 0 von 1. Grund: heute gibt es keinen (Fallunterscheidungen über `FilterAusdruck` im Produktcode allein in `filter_typ.go`, `abfrage_filter.go`, `filter_ast.go`, `FilterNamen` gerufen allein von `abfrage.go` und `deuten.go`; Negativbefund des Reviews 2026-12-02), und ein vollständiger zweiter Gang verhält sich gleich; schädlich wird er erst mit einem weiteren Knotentyp des Filters, und die Welle plant keinen (Zeittypen und Folge-Link sind keine Knoten des Filters). Ein Struktur-Test, der Fallunterscheidungen im Quelltext zählt, kostete einen Mechanismus ohne Verhaltensbezug für eine Form ohne Vorkommen. Folge: ein neuer Knotentyp unterliegt Bedingung (d) von [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) (jede Stelle, die über den Baum läuft, führt ihn) bzw. einer neuen Entscheidung (ihr Re-Evaluierungs-Trigger für Funktionen der Version `4.0`); die Prüfung vor seinem Code sucht dann die Gänge über den Baum, und dort fällt ein zweiter auf — **Ausgang:** beantwortet.
- **Maß der Prüfgrenze (1) über U+FFFF** (Review F-1, MEDIUM): Festlegung des Architect (2026-12-02): F10 führt über U+FFFF **jeden** Codepunkt von U+10000 bis U+10FFFF, den `unicode.ToLower` bzw. `unicode.ToUpper` ändert (Menge aus dem Orakel je Richtung gebildet, Zählprüfung je Richtung; der Reviewer zählte je 307, Go 1.27.1), an **allen drei** Stellen (vorn, Mitte, hinten). Die Stichprobe jedes 64. Codepunkts bleibt für die Codepunkte ohne Fallabbildung; die Prüfgrenze (1) in §3 nennt danach ihr Maß über die ungefangene Klasse (Codepunkte über U+FFFF ohne Fallabbildung, die eine Mutation abbildete: geprüft n von m, an einer Stelle) statt über den Eingaberaum. R11 des Reviews (`toupper` ohne U+104D8 bis U+104FB) wird damit rot; die Zeit je Test unter dem Detektor steht in §3 *Messung* nachgemessen — **Ausgang:** offen; Adresse: Implementer (Fänger, Mutation R11 und eine an einem weiteren Block, Prüfgrenze, Messung). Geliefert (Implementer, Fix-Runde 2026-12-02): `TestFunktionFallabbildung` führt die 307 je Richtung an drei Stellen (Zählprüfung bestätigt 307 und 6 Vielfache von 64 mit Abbildung), R11, Warang Citi (U+118A0 bis U+118BF) und das Auslassen der letzten Stelle sind rot (§3, Zeile F10), die Prüfgrenze (1) nennt 16378 von 1048269 je Richtung, die Zeit je Test steht in §3 *Messung* — Ausgang beim Reviewer. **Ausgang bei der Closure** (Planner, 2026-12-02, Verifikation V-1; keine zweite Review-Runde): eingetreten; das Maß über die ungefangene Klasse ist geliefert (16378 von 1048269 je Richtung, eine Stelle), F-1 ist in der Verifikation auch gegen die Klasse geschlossen (V9, V10 rot).
- Randformen (`AGENTS.md` §3.12, §3.16): das Raster *Operation × Argumentart* schreibt der Architect vor dem ersten Code-Commit; Operationen: Knoten prüfen, auswerten, je Funktion; Argumentarten: fehlend, zu viele, falscher Typ, `null`, nicht beobachtete oder redigierte Property, Verschachtelung, Wiederholung — **Ausgang:** entschieden (Raster unten, Architect, 2026-12-01).

**Raster** (`AGENTS.md` §3.16; Architect, 2026-12-01). Abbruch gilt in keiner Zeile: reine Funktionen ohne `ctx` und ohne Wartestelle (`SPEC-166` Nr. 7, `SPEC-190`).

| Operation | fehlendes Argument (`nil`) | zu wenige, zu viele Argumente | falsche Klasse | `null` | nicht beobachtete, nicht unterstützte, redigierte Property | Verschachtelung | unbekannter Name | Wiederholung |
|---|---|---|---|---|---|---|---|---|
| Namen sammeln (`FilterNamen`) | Stelle ohne Namen, kein Fehler (`SPEC-165` Nr. 5) | gilt nicht: die Zahl ist der Typ (`SPEC-165` Nr. 4) | gilt nicht: sammelt ohne Typ | kein Name (`FilterNull`) | Name wird geliefert, die Prüfung macht der Aufrufer (`SPEC-191` Nr. 2 b, `SPEC-196` Nr. 4 e) | jede Tiefe (`SPEC-165` Nr. 5) | gilt nicht: der Name der Funktion ist keine Property | gleiche Liste (`SPEC-165` Nr. 2, 5) |
| Typprüfung `FilterFunktion1` | `ErrUngueltig` (`SPEC-167` Nr. 7) | gilt nicht: Typ; ein Name des anderen Typs `ErrUngueltig` (Nr. 7) | `typ_unvertraeglich` (Nr. 3 e) | gilt (Nr. 4 d) | Nr. 3 a an jeder Stelle (Nr. 3 e) | Typ der inneren Funktion (Nr. 3 e) | `ErrUngueltig` (Nr. 7) | `SPEC-167` Nr. 8 |
| Typprüfung `FilterFunktion2` | wie oben, je Stelle | wie oben | `typ_unvertraeglich`, `Erstes` vor `Zweites` (Nr. 3 e) | gilt (Nr. 4 d) | wie oben | wie oben | wie oben | wie oben |
| Auswertung `tolower`, `toupper` | `ErrUngueltig` (`SPEC-190` Nr. 3 g) | gilt nicht: Typ | `ErrUngueltig`, nach der Typprüfung unerreichbar (`SPEC-191` Nr. 2 d) | `null` (Nr. 2 d) | `nicht_beobachtet` vorher (Nr. 2 b); `redigiert` `ErrUngueltig` (Nr. 2 d) | Ergebnis geht als `string` ein (Nr. 2 d) | gilt nicht: geprüft | `SPEC-190` Nr. 6 |
| Auswertung `trim` | wie oben | wie oben | wie oben | `null` | wie oben | wie oben | wie oben | wie oben |
| Auswertung `substringof`, `startswith`, `endswith` | wie oben | wie oben | wie oben | unbekannt (Nr. 2 d) | wie oben | Ergebnis geht als Wahrheit ein (Nr. 2 d) | wie oben | wie oben |

| Zusatz | Entscheidung | Fänger |
|---|---|---|
| `Erstes` falsche Klasse, `Zweites` unbekannte Property | `typ_unvertraeglich` (`SPEC-167` Nr. 3 e) | F7 |
| `Erstes` unbekannte Property, `Zweites` falsche Klasse | `eigenschaft_unbekannt` (Nr. 3, erster Verstoß) | F7 |
| `Erstes` nicht beobachtet, `Zweites` nicht unterstützt | `nicht_beobachtet` (`422`) vor `typ_nicht_unterstuetzt` (`501`): Lesefolge vor Klasse (Nr. 3) | F7 |
| Argument falsche Klasse, `FilterFunktion1` als Wurzel | `typ_unvertraeglich` vor `nicht_boolesch` (Kinder vor der Regel des Knotens, Nr. 3) | F6, F7 |
| Verstoß in einem Argument (`Erstes` oder `Zweites`), `Name` außerhalb der sechs oder am anderen Typ | der Verstoß des Arguments: der `Name` ist die Regel des Knotens und folgt auf dessen Kinder (`SPEC-167` Nr. 7, Nr. 3) | F9 (`TestFunktionProgrammfehler`, Mutation F9d) |
| Argument `nil` in `Erstes`, Verstoß in `Zweites`; Verstoß in `Erstes`, `nil` in `Zweites` | der erste Fund: `ErrUngueltig` bzw. der Verstoß (`SPEC-167` Nr. 7, Nr. 3) | F9 (`TestFunktionProgrammfehler`), F7 |
| Allaussage: die Namen sammelt allein `FilterNamen`, keiner geht selbst über den Baum (`SPEC-165` Nr. 5) | ein eigener Gang ohne das Argument einer Funktion fällt; ein vollständiger zweiter Gang ist akzeptiertes Negativ (§6, *Allaussage*) | F3, F4; Negativ 0 von 1 |
| Version `4.0` | kein Leser liefert den Knoten (`SPEC-165` Nr. 4) | F16 |
| gleichzeitige Aufrufe | ohne Zustand (`SPEC-190` Nr. 6) | F15 |

## 7. Closure-Notiz

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Das Beobachtungs-Register (vorhandene `BEO-<KUERZEL>/<slug>` **zitieren** statt neu
formulieren — sonst zählt das Register zwei Namen getrennt) ·
`grundlagen-traceability.md` §Herkunfts-Anker für Steering-Loop-Regeln (das
Feld `liegt in` steht **nur**, wenn mit diesem Slice wirklich etwas verkörpert
wurde; Feld und Zielort auf **einer** Zeile, Sektionsangabe innerhalb der
Backticks). Ging der Gegenstand an einen anderen Slice oder entfiel er, trägt
diese Sektion die Zeile `Gegenstand:` mit Kennung oder Grund und jedes Risiko
aus §6 seinen Ausgang; die Liefer-Punkte der DoD bleiben leer
(`modul-05-planning-harness.md` §Ein Slice, dessen Gegenstand ein anderer
übernimmt).

**Closure** (Planner, 2026-12-02, Zweig `slice-v2-filter-funktionen-modell`; geprüfter Code-Stand `bf552b8e`, danach allein Plan und Bericht; `main` `f6217456` ist enthalten, Merge-Konflikt allein in der Historie der Spezifikation, beide Zeilen behalten). Geliefert (`LH-FA-17`, `LH-FA-08`, `LH-QA-02`, `LH-RB-01`): Knoten `FilterFunktion1` und `FilterFunktion2` für die sechs Funktionen über Text, Typprüfung, Auswertung im Interpreter und `FilterNamen` als einziger Gang der Namen (auch für `redigiertFrei` im Mock-Dienst); keine Antwort des Binary ändert sich, kein Leser liefert den Knoten.

**Prüfrunden** (je einmal): Review `2026-12-02-slice-v2-filter-funktionen-modell-review` (1 MEDIUM, 1 LOW, 5 INFO; F-1 in der Fix-Runde geschlossen, F-2 als akzeptiertes Negativ, F-3 und F-7 vom Architect beantwortet). Verifikation `2026-12-02-slice-v2-filter-funktionen-modell-verifikation` auf `9f22a25f`: konform, kein HIGH und kein MEDIUM, zehn eigene Mutationen rot; V-1 (Ausgänge in §6) und V-2 (Sendung an den Nehmer) setzt diese Closure.

**Gates:** `make gates` grün auf `bf552b8e` (`test` und `race` frisch, `src/hexagon/model` 161,3 s) und auf `9f22a25f` (Stempel `.harness/state/gates-passed.head`; `test` und `race` aus dem Cache, Code gleich). Für die Closure gefahren: `make docs-check`, `make zeichen-check`. Nicht gefahren: `make gates` auf dem Merge von `main` und den Commits der Closure, ein Lauf der CI.

**Größe** (`SPEC-128` Nr. 9): Messung 1281 von Marke 2300 (`git diff --numstat 6f4196d5..9f22a25f` über die zwölf Pfade des Blocks, Verifikation, gleich `make groessenmarke`); 1281 ÷ 2300 = 0,56, zwischen 0,45 und 1,00, keine Meldung an den Architect.

**Lerneintrag** (`modul-05-planning-harness.md` §Closure- und Lerneintrag-Regeln; keine Regel ist verkörpert, darum kein Anker):

- Gezählt, an der Schwelle: eine Regel mit zwei gepflegten Kopien und ohne Sensor gegen die zweite (F-2; hier ersetzt der Slice die Kopie in `deuten.go`, ein vollständiger zweiter Gang bliebe grün). `BEO-REPO/regel-in-zwei-adaptern-ohne-sensor` steht damit bei 3×; der Ausgang fällt im Lese-Schritt der nächsten Welle-Closure.
- Gezählt, nicht verkörpert: Ein Slice, der ein Element des Modells vor seinem Leser liefert, belegt eine Zusage zu `LH-QA-04` nur unterhalb des Binary; die Probe am Binary gehört in die Sendung an den Leser, schon bei der Planung (V-2). Die Regel steht in `.claude/commands/plan-welle.md` Schritt 6; keine neue Regel.

**Register:** je eine Datei `evidence/slice-v2-filter-funktionen-modell.md` in `BEO-REPO/regel-in-zwei-adaptern-ohne-sensor` (F-2, jetzt 3×, `state.md` nennt den Ausgang beim Lese-Schritt), `BEO-REPO/ein-negativ-benennt-die-ungefangene-klasse-zu-eng` (F-1; verkörpert) und `BEO-REPO/sendung-nennt-nicht-alle-pflichten-des-vertrags` (V-2; verkörpert). F-3 bis F-7 ohne Eintrag: F-5 (Klasse „Element einer Menge nur auf einer Achse“) fängt der Bestand (`TestRedigiertInOptionen`), die übrigen sind Wortlaut oder Pfad. Kein weiterer Eintrag neu an der Schwelle.

**Risiko-Ausgänge** (§6): eingetreten: W1 (die abgelöste ADR trug nicht, Folge-ADR [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)), Startausnahme (Wortlaut der Welle nachgezogen), Pfad nachgetragen, Lesart des Namens (`SPEC-167` Nr. 7), Wortlaut von `SPEC-165` Nr. 4, Allaussage (F-2, akzeptiertes Negativ 0 von 1 mit Folge über Bedingung d), Maß der Prüfgrenze (1). Entfallen: W2 und seine Änderung (Menge vor dem Code entschieden), Verhalten je Funktion, gemeinsame Dateien beim Start, Laufzeit des Pakets `model`, Randformen. Weiter offen: keines.

**Sendung** (`AGENTS.md` §3.13, V-2): [`slice-v2-filter-funktionen`](../in-progress/slice-v2-filter-funktionen.md) führt in §1 und DoD die Probe von `LH-QA-04` am Binary (`ODR-E9001`) und die ungeprüften Annahmen von N1 im Handbuch; kein Ausschluss dort trifft sie, der Nehmer liegt in `open/`.

**Paarungen:** Anker: kein Feld `liegt in`, nichts zu paaren. Folge-Slice: [`slice-v2-filter-funktionen`](../in-progress/slice-v2-filter-funktionen.md) besteht. Register: jede genannte Kennung besteht als Verzeichnis mit nicht leerem `evidence/`.

**Welle:** [welle-odata-v2-iam](../welle-odata-v2-iam.md) §2 trägt, dass die Bedingung von `slice-v2-filter-funktionen` mit dem Merge dieses Zweigs erfüllt ist; die Roadmap führt den Slice nicht mehr unter *In Arbeit*.

**Abweichung zu §5:** keine; Merge, `make gates` auf `main` und der Lauf der CI gehören dem Integrationsschritt.

## 8. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung — dort die **zwei vorgelagerten
Schritte** (sie stehen in jedem Slice-Plan, unabhängig von Modus und
Slice-Typ) und die **vier Pflichtkriterien** (Konventionen-Dichte ·
Phase-Reife · Evidenz-/Diskrepanz-Risiko · Reconciliation-Aufwand), vier und
nicht mehr.

**Der Abschnitt selbst entfällt nie.** Die zwei vorgelagerten Prüfungen laufen
in **jedem** Slice-Plan — sie hängen weder am Modus noch am Slice-Typ. Bedingt
ist allein der Modus-Begründungsblock am Ende; deshalb nennt der Titel beide
Hälften.

**Vorgelagert — Sub-Area-Wahl prüfen:** Berührt ist allein der Default `*` aus der Modus-Deklaration in `harness/conventions.md`; es gibt keine feinere Sub-Area, die zu prüfen wäre.

**Vorgelagert — offene Beobachtungen sichten:** Register am Tag der Anlage gesichtet (2026-12-01); der Planner zieht Treffer und Zähler beim Start nach. `BEO-REPO/antwort-des-owners-auf-weniger-faelle-als-der-vertrag-traegt` (3×) für die Frage W2: sie nennt jede Funktion und jede Stelle (`$filter`, nicht `$orderby`, nicht Version `4.0`). Der Slice ist nicht nebenläufig. Kein offener Eintrag verlangt vor diesem Slice einen eigenen Slice.

**Beim Start nachgezogen** (Planner, 2026-12-02, `main` `6f4196d5`; Zähler: die Dateien unter `evidence/`): `BEO-REPO/antwort-des-owners-auf-weniger-faelle-als-der-vertrag-traegt` 3× (Schwelle erreicht, Ausgang beim Lese-Schritt der nächsten Welle-Closure), unverändert für W2. Neu einschlägig: `BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze` (7×, geliefert in [slice-race-laufzeit-modell](../done/slice-race-laufzeit-modell.md), Rest im Auflösungs-Trigger von [CO-040](../../carveouts/done/CO-040-race-gate-rot-in-der-ci.md), Stand: aufgelöst) für die Mengen F10 und F11 in `src/hexagon/model` (§6, *Laufzeit*); `BEO-REPO/regel-in-zwei-adaptern-ohne-sensor` (2×, offen) für die zweite Kopie des Gangs über den Baum in `deuten.go`, die dieser Slice durch `model.FilterNamen` ersetzt (`SPEC-165` Nr. 5, Fänger F4; Modell und Mock-Dienst sind keine zwei Adapter, die Klasse ist dieselbe: zwei gepflegte Kopien einer Regel); `BEO-REPO/menge-ohne-ihre-positionen` (34×, verkörpert in `AGENTS.md` §3.15) für die Stellen in F2, F10, F11 und die Argumentstellen in F3 bis F9 und F13. Kein offener Eintrag verlangt vor diesem Slice einen eigenen Slice. Legt die Closure für `regel-in-zwei-adaptern-ohne-sensor` eine Datei an, steht der Eintrag bei 3× (Ausgang dann beim Lese-Schritt der nächsten Welle-Closure).

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
