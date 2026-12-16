# Slice slice-v2-filter-funktionen: `$filter` der Version 2.0 liest die Zeichenketten-Funktionen

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-odata-v2-iam](../welle-odata-v2-iam.md), Punkt 2 des Auftrags, Teil 2.

**Bezug:** `LH-FA-17`, `LH-FA-08`, `LH-QA-05`, `LH-QA-04`, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) (bestätigt vom Architect, 2026-12-02: der Leser liegt im Paket der Version `2.0`, der Pfad von `4.0` bleibt, Bedingung b; keine Folge-Entscheidung)

**Berührte Spec-Stellen:** `SPEC-173` Nr. 5, 9 und *Ungeprüft* · `SPEC-170` Nr. 2, 3 · `SPEC-165` Nr. 4 · `SPEC-174` Nr. 2 · `SPEC-196` Nr. 4 e und `SPEC-191` *Ungeprüft* (Sendungen des Gebers) · `LH-FA-17.a` · `ARC-011`.
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie.

**Verantwortlich:** —

**Autor:** pt9912. **Datum:** 2026-12-01.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Ein Client filtert im Modus `mock` eines V2-Dienstes mit den entschiedenen Funktionen; jede andere Funktion bleibt der Kompatibilitätsfehler `ODR-E6006` mit der Ursache `filter`.

**Übernimmt** (Geber [`slice-v2-filter-funktionen-modell`](../done/slice-v2-filter-funktionen-modell.md), `AGENTS.md` §3.13): den Leser, der die Funktionsknoten liefert, die Wirkung am Binary und das Handbuch; dazu zwei Sendungen der Closure des Gebers (Planner, 2026-12-02): die Probe von `LH-QA-04` am gebauten Binary (Funktion über einer redigierten Property am Mock der Version `2.0` ergibt `ODR-E9001`, `SPEC-196` Nr. 4 e; beim Geber nur unterhalb des Binary belegt, Verifikation V-2) und im Handbuch die ungeprüften Annahmen über den fremden Dienst (`SPEC-191` *Ungeprüft*, Negativ N1 des Gebers). Die Pflichten, die der Vertrag des Gebers dem Aufrufer stellt, führt der Architect vor dem Code hier mit ihren Nummern. **Stand der Umsetzung** (Implementer, 2026-12-03; entschieden vom Architect, `SPEC-173` Nr. 9 h): die Probe von `LH-QA-04` am Binary gilt als `422` `ODR-E6003` ohne Wert im Body, weil der Import jeden redigierten Wert verwirft und `500` `ODR-E9001` am Binary nicht entsteht (§6).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Knoten, Typprüfung, Interpreter — [`slice-v2-filter-funktionen-modell`](../done/slice-v2-filter-funktionen-modell.md); findet dieser Slice dort einen Fehler, hält er an.
- Funktionen für Version `4.0` und in `$orderby` — Out-of-Scope der Welle.
- Literale von `Edm.DateTimeOffset` — [`slice-v2-datetimeoffset`](../in-progress/slice-v2-datetimeoffset.md).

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

- [x] Der Leser V2 liefert die Funktionen der Menge an jeder Stelle des Ausdrucks (verschachtelt, mit `and`, `or`, `not`); jede andere bleibt `filter` (`LH-FA-17` Negative), Fehlformen und Rang nach dem Vertrag (`LH-QA-05`).
- [x] Am Binary belegt: der Rundlauf V2 filtert mit jeder Funktion der Menge die erwartete Menge (`TestV2Funktionen`); eine Funktion über einer redigierten Property ergibt am Mock `ODR-E6003` ohne Wert im Body (`TestV2FunktionMaskiert`, `LH-QA-04`; Wortlaut nach `SPEC-173` Nr. 9 h, `ODR-E9001` bleibt Zusage des Tests am Port; Sendung von `slice-v2-filter-funktionen-modell` beantwortet).
- [x] Kapitel zu V2 im Handbuch nachgezogen (Funktionen im Umfang und außerhalb, die ungeprüften Annahmen von `SPEC-191` *Ungeprüft*; Sendung N1 von `slice-v2-filter-funktionen-modell`).
- [x] `make gates` grün.
- [x] Review durchgeführt, Report `2026-12-03-slice-v2-filter-funktionen-review` liegt vor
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
| `src/adapters/driven/odata/urlparserv2` (`filter.go`: Aufruf, Argumente, Trenner, Tiefe; `filter_token.go` nur, wenn der Trenner es verlangt) | update | `SPEC-173` Nr. 9 (`LH-FA-17`, `LH-FA-08`) |
| Tests des Pakets (`fl_funktion_test.go` neu; `fl_konstrukte_test.go`, `fl_echt_test.go`, `fl_generator_test.go`, `fl_grenzen_test.go`, `fl_hilfe_test.go`, `nebenlaeufig_test.go`) | neu / update | Tabelle unten |
| Rundlauf V2 und Referenzdienst V2 (`tests/integration/v2_rundlauf_test.go`, `v2_referenzdienst_test.go`) | update | Beleg am Binary; Probe von `LH-QA-04` nur als `ODR-E6003` (§6, offen) |
| `docs/user/benutzerhandbuch.md` | update | Kapitel zu V2 |

**Leser des geänderten Verhaltens** (gesucht am Stand der Anlage nach `substringof`; der Planner sucht beim Start neu, auch im dann gemergten Rundlauf V2): `urlparserv2/fl_echt_test.go`, `urlparserv2/fl_konstrukte_test.go` (führt alle Funktionsnamen), `urlparserv2/fl_generator_test.go`, `src/bootstrap/version_wahl_test.go` (`substringof` als Beispiel außerhalb des Umfangs); `urlparser/filter_lexik_test.go` gehört zu Version `4.0` und bleibt. **Ergänzt vom Architect** (2026-12-02, `main` `62aafdd2`, gelesen, nicht ausgeführt): `src/bootstrap/v2_ursache_test.go` (`substringof` als `filter`) und `tests/integration/v2_rundlauf_test.go` (`TestV2Kompat`, `substringof` als `filter`); beide nehmen statt dessen eine Funktion, die außerhalb bleibt (`length`). `flBibliothek` in `fl_konstrukte_test.go` führt die 22 Namen der alten Menge; die neue Menge von `SPEC-170` Nr. 3 hat 16.

**Pflichten aus dem Vertrag des Gebers** (Architect, 2026-12-02, `AGENTS.md` §3.13; Sendung von [`slice-v2-filter-funktionen-modell`](../done/slice-v2-filter-funktionen-modell.md)): der Leser liefert jeden Knoten als Wert, nie als Zeiger, ohne Kind `nil` und ohne geteilten Speicher (`SPEC-165` Nr. 1, 2); `Name` ist eine der sechs Konstanten am Typ ihrer Stelligkeit, die Argumente stehen in der Folge des Textes (`SPEC-165` Nr. 4); sonst ist der Baum ein Programmfehler (`SPEC-167` Nr. 7, am Mock `ODR-E9001`) — Fänger F14. Die Probe von `LH-QA-04` am Binary (`SPEC-196` Nr. 4 e) — F19. Die ungeprüften Annahmen von `SPEC-191` *Ungeprüft* im Handbuch — N1.

**Geprüft vom Architect** (2026-12-02, gelesen, nicht ausgeführt): `filter_token.go` liefert `,` schon als eigenes Token (`tokKomma`) und erkennt `vorKlammer`; ein Lauf endet an `,`, und eine Zeichenkette darf an `,` enden (`endeOK`). Keine Stufe unter `tests/integration/` redigiert heute einen Wert eines V2-Service, und der Referenzdienst V2 hat keine Property, die `REDACT_JSON_PATHS` in der Vorgabe trifft (`$..password`, `$..secret` und weitere, `SPEC-085`): F19 braucht eine, am einfachsten in einem eigenen Entity-Set, damit die Mengen der übrigen Stufen bleiben.

**Zusage · Fänger** (`AGENTS.md` §3.15; Architect, 2026-12-02; Orte in `SPEC-173` Nr. 9, wenn nicht anders genannt). Mengen und Achsen: Name (die sechs; die 16 außerhalb von `SPEC-170` Nr. 3; die Namen von V4 aus `flV4Funktionen`; erfunden; Tippfehler; Buchstabe jenseits von ASCII, U+017F und U+212A, deren einfache Faltung ASCII ergibt; qualifiziert; Pfad) × Schreibweise (klein, groß, gemischt) × Stelligkeit (null, eins, zwei, drei Argumente, leeres Argument vorn und hinten) × Art des Arguments (Property, Zeichenkette, Zahl, Guid, `datetime`, `null`, Gruppe, `not`, Vergleich, Verknüpfung, Aufruf beider Typen) × Stelle des Arguments (`Argument`, `Erstes`, `Zweites`) × Stelle des Aufrufs (Wurzel, Operand links und rechts von `eq`, von `and` und `or`, unter `not`, in Gruppe, im Argument) × Leerraum (U+0020 vor und hinter `(`, `,`, `)`; vor `(`; U+0009 und U+00A0 neben `,`) × Lesart von `+` (Leerzeichen, wörtlich). Werte jenseits von ASCII entstehen aus Bytewerten (`AGENTS.md` §3.18).

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| F1 | Erkennung der sechs ohne Beachtung der ASCII-Schreibweise, Knotentyp nach Stelligkeit, `Name` die Konstante (a) | `fl_funktion_test.go`, Schleife Name × Schreibweise, Erwartung aus einer Tabelle des Wortlauts | `Name` aus dem Text; Schreibweise beachtet; `trim` als `FilterFunktion2` | andere |
| F2 | Argumente in der Folge des Textes, `substringof` mit dem Suchtext als `Erstes` (b) | ebenda, je Funktion von `name2` zwei Argumente verschiedener Art, absolute Erwartung des Baums | Vertauschung nur bei `substringof` (Folge von `contains`); bei allen | andere |
| F3 | Jedes Argument ist ein vollständiger Ausdruck, auch ein Aufruf (b) | ebenda, Schleife Art × Stelle des Arguments | Argument nur `primaer` (Vergleich im Argument `wert`); Aufruf im Argument `filter` | andere |
| F4 | Ein Aufruf an jeder Stelle des Ausdrucks, als `primaer` stärker als jeder Operator (f) | ebenda, Schleife über die Stellen des Aufrufs; `not startswith(Name,'a') eq false` mit absolutem Baum | Aufruf nur an der Wurzel; Aufruf als Stufe unter `not` | andere |
| F5 | Jeder andere Lauf vor `(` bleibt `filter`, Inhalt ungelesen (a, Nr. 5, *Ungeprüft*) | `fl_konstrukte_test.go`, Schleife über 16 Namen außerhalb, V4, erfunden, Tippfehler, U+017F und U+212A, `x.tolower(`, `a/trim(`; `length(,,)` ist `filter` | Präfixvergleich (`trimx(` gelesen); Vergleich mit `strings.EqualFold` | andere |
| F6 | Leerraum: U+0020 um `(`, `,`, `)` frei und gleichwertig; vor `(` `wert`; anderer Leerraum neben `,` `wert`, wo der Lauf einen Operanden beginnt oder fortsetzt, hinter einer Zeichenkette `literal` (c nach der Berichtigung vom 2026-12-03, a, `SPEC-164` Nr. 4 a) | `fl_funktion_test.go`, Schleife über die Stellen, Vergleich mit der Form ohne Leerraum | Leerraum vor `(` überlesen; nach `,` kein Leerraum erlaubt | andere |
| F7 | Andere Stelligkeit ist `wert`, je Funktion (d) | ebenda, Schleife Name × Stelligkeit | Stelligkeit ungeprüft (`tolower(Name,'a')` liest das erste); `filter` statt `wert` | andere |
| F8 | `,` ist allein Trenner im Aufruf von `name2` nach dem ersten Argument, sonst `wert` (c) | ebenda, Fälle Wurzel, Gruppe, Gruppe im Argument, Argument von `name1`, zweites `,` | `,` beendet den Operanden in jeder offenen Klammer (`substringof(('a',Name))` gelesen) | andere |
| F9 | `)` schließt die innerste Klammer; fehlende und überzählige `)` sind `wert` (c, d) | ebenda, je Typ am Textende und mit überzähliger `)`; `(tolower(Name) eq 'a')` gelesen | Zähler der Klammern ohne den Aufruf | andere |
| F10 | Der erste Verstoß in der Lesefolge entscheidet, auch im Argument (f) | ebenda, Zusatztabelle *Paare* in §6 | Argumente ganz gelesen, Klasse `ungueltig` zuerst | andere |
| F11 | Literale im Argument nach Nr. 3 und 5; Zeichenkette mit `,`, `(`, `)`, `''` (b) | ebenda, Schleife über die Formen mit Ursache | Zeichenkette endet an `,`; `endeOK` ohne `,` | andere |
| F12 | Die `(` des Aufrufs zählt zur Tiefe bis zu ihrer `)` (e) | `fl_grenzen_test.go`, 32 gemischt lesbar, 33 `zu_viele` je Art an der 33. Stelle; 33 Aufrufe nacheinander lesbar | Aufruf zählt nicht; Aufruf gibt die Tiefe nicht frei | andere |
| F13 | Wächter `SPEC-164` Nr. 7 b, c mit Aufrufen (e) | ebenda, Eingaben aus lauter `tolower(` und `substringof('',` bis 8192 Bytes | Verkettung der Argumente in einer Schleife | andere |
| F14 | Pflichten des Gebers: Wert, kein Kind `nil`, nichts geteilt, `Name` am Typ seiner Stelligkeit; `PruefeFilter` gegen einen Typ mit Text-Properties nie `ErrUngueltig` (`SPEC-165` Nr. 1, 2, 4, `SPEC-167` Nr. 7) | `fl_generator_test.go`, über jeden Baum des Generators mit Aufrufen | Knoten als Zeiger; `FilterFunktion2` mit `trim` | andere |
| F15 | Ohne Zustand: gleichzeitige Aufrufe mit Funktionen ergeben gleiche Bäume (`SPEC-164` Nr. 8) | `nebenlaeufig_test.go` mit Aufrufen, `make test-race`, `-test.count=1`, rot in jedem Prozesslauf | Puffer der Argumente als Variable des Pakets | nebenläufig |
| F16 | `+` im Aufruf nach der Lesart (g) | `fl_funktion_test.go` über `ParseURL` mit `WithPlusLeerzeichen`, Zusatztabelle *Lesart* in §6 | Ersetzung im Leser von `$filter` statt im Parser | andere |
| F17 | Version `4.0` unverändert: jeder Aufruf `filter` (h, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) b) | vorhandene Fälle in `urlparser/filter_lexik_test.go`, unverändert; `src/bootstrap/version_wahl_test.go`, Menge 6 (statt 4) mit den Fällen (`4.0`, `substringof('a',Name)`) als `filter` und (`2.0`, dieselbe) lesbar als `FilterFunktion2`, dazu (`2.0`, `length`) als `filter` | Leser der Version `2.0` im Satz `4.0` | andere |
| F18 | Am Binary im Modus `mock`: je Funktion die erwartete Menge, darunter `substringof('a',tolower(Name))`; eine Funktion außerhalb `501` mit `ODR-E6006`, falsche Stelligkeit `400` mit `ODR-E6005` | `tests/integration/v2_rundlauf_test.go`, Fall je Funktion; Fixture mit Namen länger als der Suchtext | Root ohne den neuen Leser; Vertauschung der Argumente | andere |
| F19 | `LH-QA-04` am Binary: Funktion über einer redigierten Property ist `422` mit `ODR-E6003`, je Stelle (`Argument`, `Erstes`, `Zweites`), ohne Wert im Body (`SPEC-173` Nr. 9 h; `ODR-E9001` nach `SPEC-196` Nr. 4 e bleibt Zusage des Unit-Tests am Port, §6). **Geliefert über `TestV2FunktionMaskiert`, Zusage auf `ODR-E6003` begrenzt** | `TestV2FunktionMaskiert` in `tests/integration/`, Property nach `$..password` in einem eigenen Dienst der Konten | eigener Gang im Mock statt `FilterNamen`, ohne Argumente | andere |
| N1 | Akzeptiertes Negativ: der Inhalt des Kapitels im Handbuch (die sechs im Umfang, andere außerhalb, die drei Annahmen von `SPEC-191` *Ungeprüft*, die Folge von a, `+` nach g) hat keinen Fänger. Grund: `make handbuch-check` prüft Beispiele, Kopf, Ziele und Kennungen, keine Prosa (`SPEC-200`). Folge: eine fehlende Aussage findet erst das Review. Maß: die Prosa des Abschnitts `Funktionen in $filter` und der Tabellenzeile, ohne Fänger; das Verhalten, das sie beschreibt, fängt `TestV2Funktionen` am Binary | keiner | keine | andere |

**Umsetzung** (Implementer, 2026-12-03, Zweig `slice-v2-filter-funktionen`). Der Leser liegt in `urlparserv2/filter.go` (`funktionsname`, `aufruf`, das Feld `komma` und der Fall `tokKomma` in `operator`); `filter_token.go` blieb unverändert (der Lauf endet schon an `,`, `endeOK` führt `,`). Das Handbuch trägt das Kapitel `Funktionen in $filter`; die *Stand*-Sätze in `SPEC-165` Nr. 4, `SPEC-170` und `SPEC-173` Nr. 9 sind entfallen, die Historie führt eine Zeile. F19 ist über `TestV2FunktionMaskiert` auf `422` `ODR-E6003` geliefert (Entscheidung des Architects, §6); jede Zeile der Tabelle hat ihren Fänger.

*Mengen* (die Tests zählen sie): F1 3600 (Summe über die sechs Namen von 2^Länge, jede ASCII-Schreibweise, Orakel die Tabelle des Wortlauts) · F2 9 · F3 135 (15 Arten × 9 Stellen) · F4 26 (2 Aufrufe × 13 Stellen) · F5 142 (20 Läufe × 6 Inhalte + 22 Namen) und 81 in `TestFlAusserhalbAllaussage` · F6 156 (alle 4 bzw. 16 Teilmengen der Lücken × 2 Breiten, 6 Namen vor `(`, 3 × 2 × 3 neben `,`) · F7 42 und 96 (`TestFlFunktionKommaFehlt`) · F8 20 · F9 28 · F10 10 · F11 24 · F12 137 (64 Paare der 8 Arten `(`, `not` und die sechs Funktionen × {32 lesbar, 33 `zu_viele`}, 8 Folgen aus 40 Teilen, 1) · F13 48 Eingaben (12 Familien × 2 Längen + 24 aus Bruchstücken) · F14 und der Generator mit Aufrufen: 2000 Läufe, Saat 1 bis 2000, in jeder zweiten Saat mit Einsprengseln, Orakel der Renderer (Schreibweise des Namens, 0 bis 3 Leerzeichen um `(`, `,` und `)` zufällig), je Baum ohne Einsprengsel `PruefeFilter` gegen einen Typ mit Text-Properties (nie `ErrUngueltig`) und die Gestalt nach `SPEC-165` Nr. 1, 2, 4; mindestens 200 Knoten je Art `funktion1` und `funktion2` · F15 16 Goroutinen × 15 Eingaben × 10 Runden auf 1 und 2 Instanzen · F16 4 Texte × 3 Parser (Option `true`, ohne, `false`) und 4 Aufrufe des Lesers allein · F17 6 · F18 37 Ausdrücke, 6 außerhalb, 7 falsche Formen am Binary.

*Zusage · Mutation · roter Test* (jede Mutation vom Implementer im Dev-Container gefahren, Quelle `filter.go`, wenn nicht anders genannt; „rot“ nennt die Tests, die aus dem benannten Grund rot wurden):

| Zusage | Mutation | roter Test |
|---|---|---|
| F1 | `Name` aus dem Text · ASCII-Schreibweise beachtet · `trim` als `FilterFunktion2` | `TestFlFunktionName`, `TestFlGenerator`; die dritte auch `TestFlFunktionStelligkeit`, `TestFlFunktionArgumentArt` |
| F2 | Vertauschung nur bei `substringof` · bei allen | `TestFlFunktionFolge`, `TestFlEchteV2Filter`, `TestFlFunktionName` u. a.; am Binary `TestV2Funktionen` (Vertauschung bei allen) |
| F3 | Argument, `Erstes` nur `primaer` · `Zweites` nur bis `and` · Aufruf nur außerhalb jeder Klammer | `TestFlFunktionArgumentArt`, `TestFlGenerator`; die letzte auch `TestFlFunktionStelle`, `TestFlFunktionKomma` |
| F4 | Aufruf nur an der Wurzel · `not` bindet schwächer als `eq` | `TestFlFunktionStelle` (beide), `TestFlFunktionArgumentArt`, `TestFlGenerator`; die zweite auch `TestFlKorpus`, `TestFlRangfolge` |
| F5 | Präfixvergleich (ohne die Längengrenze des Namens) · `strings.EqualFold` | `TestFlAufrufAndereNamen` (beide); die Präfix-Mutation auch `TestFlFunktionLeerraum`, `TestFlFunktionLesart` |
| F6 | Leerraum vor `(` überlesen · nach `,` kein Leerraum | `TestFlFunktionLeerraum`, `TestFlAufruf` · `TestFlFunktionLeerraum`, `TestFlFunktionLiteral`, `TestFlGenerator` |
| F7 | `name1` nimmt ein zweites Argument · `name2` ein drittes · die Prüfung auf das `,` nach dem ersten Argument entfällt (Befund des Reviews; Fänger `TestFlFunktionKommaFehlt`, Menge 96 = 6 Funktionen × 4 Stellen × 4 Fortsetzungen, Orakel `wert` nach Nr. 9 d) · `)` gilt als `,` (nicht im Befund genannt, rot) | `TestFlFunktionStelligkeit`, `TestFlFunktionKomma`; die letzten zwei allein `TestFlFunktionKommaFehlt` |
| F8 | die Gruppe liest `,` als Liste · `komma` nach dem Aufruf nicht wiederhergestellt · `,` ist überall Trenner | `TestFlFunktionKomma` (alle drei) |
| F9 | der Aufruf zählt nicht zu den offenen Klammern · die Zahl wird nach dem Aufruf nicht abgebaut | `TestFlFunktionKlammer` (die zweite allein), die erste fast jeder Test dieser Datei |
| F10 | Klasse `ungueltig` zuerst (Prüfung der Klammerbilanz vor der Grammatik) | `TestFlFunktionPaare`, `TestFlRangImAusdruck`, `TestFlFunktionLiteral` u. a. |
| F11 | `endeOK` ohne `,` (`filter_token.go`) · die Zeichenkette endet am `,` | `TestFlFunktionLiteral` (beide), `TestFlFunktionFolge` u. a.; `TestFlGenerator` |
| F12 | der Aufruf zählt nicht zur Tiefe · gibt sie nicht frei · je einer der sechs Namen zählt nicht (sechs Mutationen, `tolower`, `toupper`, `trim`, `substringof`, `startswith`, `endswith`, einzeln gefahren) | `TestFlTiefeAufruf` (jede, allein) |
| F13 | Kopie des Rests des Textes je Aufruf (quadratisch) | `TestFlWaechter` (allein) |
| F14 | Knoten als Zeiger · `FilterFunktion2` mit `trim` · `Zweites` ohne Wert | `TestFlFunktionName`, `TestFlGenerator`, `TestFlFunktionStelle` u. a. (alle drei) |
| F15 | Puffer der Argumente als Variable des Pakets | `TestGleichzeitigFunktionen`; Rate unten |
| F16 | `+` im Leser von `$filter` ersetzt statt im Parser | `TestFlFunktionLesart`, `TestPlusLeseFilterOhneLesart`, `TestPlusRandformen` u. a. |
| F17 | der Leser der Version `2.0` im Satz `4.0` (`bootstrap/version.go`) | `TestWahlFilterLeser` |
| F18 | der Satz `2.0` ohne Leser von `$filter` · Vertauschung der Argumente im Leser | `TestV2Funktionen` (beide) |

*Raten* (`AGENTS.md` §3.10; Messender der Implementer, Dev-Container auf dem Image `odata-recorder:race` mit 4 CPU und 3 GiB, Last des Hosts 3,8 (1 Minute) vor und 3,9 nach dem Lauf): F15, Mutation „Puffer der Argumente als Variable des Pakets“, `go test -race -count=1 -run TestGleichzeitigFunktionen`, ein Prozess je Lauf: rot in 20 von 20 Prozessläufen (der Detektor, wie `make test-race` ihn fährt). Der Wirkungs-Fänger allein, `go test -count=1` ohne Detektor: rot in 4 von 20 Prozessläufen, eine Größenordnung unter Last. Die Zusage gilt allein durch den Detektor als gefangen; der Wirkungs-Fänger sieht das Fenster zwischen Schreiben und Lesen des Puffers selten.

*Akzeptierte Negative* (`AGENTS.md` §3.15):

- N2: eine der 42 gefahrenen Mutationen ist äquivalent und bleibt grün: „`,` beendet den Operanden in jeder offenen Klammer“ (`operator` fragt `klammern` statt `komma`; der umschließende Aufruf oder die Gruppe meldet dann `wert` an derselben Stelle, das Ergebnis ist gleich). Folge: keine, kein Verhalten ändert sich; rot werden dagegen die Mutationen, die ein `,` an einer Stelle zulassen oder `komma` nicht zurücksetzen (F8). Maß: 1 von 42.
- N3: U+212A (Kelvin-Zeichen) faltet zu `k`; keiner der sechs Namen enthält ein `k`. Der Fänger führt U+212A deshalb nur als Anhang an Namen, nie als Buchstabe eines der sechs; U+017F (`s`) führt er als Ersatz je Stelle eines `s` in `substringof`, `startswith` und `endswith`. Folge: eine Mutation „Faltung von U+212A“ gibt es für die sechs Namen nicht, kein Fänger ist an ihr rot gesehen. Maß: 1 von 2 genannten Zeichen ohne Ersatzstelle.
- N4: die Prüfung gegen `redigiert` am Binary hat zwei Schichten (die Maske `beobachtet` in `PruefeFilter` und `FilterNamen` in der Prüfung der Properties); die Mutation einer Schicht allein (Argument von `FilterFunktion1` oder `Erstes` in `PruefeFilter` ungeprüft) bleibt in `TestV2FunktionMaskiert` grün. Folge: der Test belegt das Ergebnis am Binary (`422`, kein Wert im Body), nicht eine Schicht. Maß: 2 von 2 Mutationen der einen Schicht (in `TestV2Funktionen` rot).
- Testanpassungen (was vorher rot war, bleibt rot): `TestFlAufruf` und `TestFlAusserhalbAllaussage` führen 16 statt 22 Namen (die sechs sind seit `SPEC-170` Nr. 3 im Umfang; ihre Fälle führen `fl_funktion_test.go` und `TestFlAufrufAndereNamen`), das Einsprengsel `funktion` des Generators nimmt `length(Name)` statt `substringof(Name)`, `TestFlEchteV2Filter` liest `substringof` und `startswith` als Bäume und führt `length` als `filter`, `TestV2Ursache` und `TestV2Kompat` nehmen `length`. Gegen die Mutation „jeder Aufruf `filter`“ sind alle rot geblieben.
- F6: hinter einer Zeichenkette ist anderer Leerraum neben `,` (`'a'<Tab>,`) `literal` nach `SPEC-164` Nr. 4 a, nicht `wert`; der Satz „anderer Leerraum neben `,` ist `wert`“ in `SPEC-173` Nr. 9 c gilt für einen Lauf, der Fänger führt beide Formen.

*Messung der Marke* (`SPEC-128` Nr. 1; Summe aus Einfügungen und Löschungen von `git diff --numstat 6247f16a` über die Pfade des Blocks, dazu `fl_hilfe_test.go`, den der Plan nicht nannte und der jetzt im Block steht): 976 Zeilen (`make groessenmarke`: Messung 976 von Marke 2300), die Marke ist nicht erreicht; kein Schnitt.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): [welle-odata-v2](../done/welle-odata-v2.md), [`slice-metadata-xml-typen`](../done/slice-metadata-xml-typen.md) (Trigger der [Welle](../welle-odata-v2-iam.md)) und `slice-v2-filter-funktionen-modell` liegen in `done/`, der Vertrag der Grammatik liegt auf `main` (Architect, 2026-12-02: `SPEC-173` Nr. 9, *Stand:* nicht geliefert); dazu [`slice-v2-query-plus`](../done/slice-v2-query-plus.md) in `done/` (§6, Kollision; F16 braucht `WithPlusLeerzeichen`).

**Marke und Schnitt** (Planner, Start 2026-12-03, `SPEC-128` Nr. 1): 19 Zeilen `andere` (F1 bis F14, F16 bis F19, N1), 1 `nebenläufig` (F15), `fakes` 0, `produktcode` 80; Schätzung 1685, Marke 2300; keine Schnittfrage, kein Schnitt. Basis `6247f16a` (`main` vor dem Start-Commit; der Zweig entsteht nach ihm).

**Größenmarke** (Teil des Architect, 2026-12-02; 19 Zeilen `andere`, eine `nebenläufig`). `produktcode` 80: Erkennung und Aufruf mit Argumenten und Stelligkeit rund 50, Trenner nach der innersten Klammer und Tiefe rund 20, Knoten rund 10. `spec/` und `docs/` stehen nicht im Block (`SPEC-128` Nr. 3 m).

```groessenmarke
pfad: src/adapters/driven/odata/urlparserv2/filter.go
pfad: src/adapters/driven/odata/urlparserv2/filter_token.go
pfad: src/adapters/driven/odata/urlparserv2/fl_funktion_test.go
pfad: src/adapters/driven/odata/urlparserv2/fl_konstrukte_test.go
pfad: src/adapters/driven/odata/urlparserv2/fl_echt_test.go
pfad: src/adapters/driven/odata/urlparserv2/fl_generator_test.go
pfad: src/adapters/driven/odata/urlparserv2/fl_grenzen_test.go
pfad: src/adapters/driven/odata/urlparserv2/fl_hilfe_test.go
pfad: src/adapters/driven/odata/urlparserv2/nebenlaeufig_test.go
pfad: src/bootstrap/version_wahl_test.go
pfad: src/bootstrap/v2_ursache_test.go
pfad: tests/integration/v2_rundlauf_test.go
pfad: tests/integration/v2_referenzdienst_test.go
produktcode: 80
fakes: 0
basis: 6247f16a
schaetzung: 1685
marke: 2300
```

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): die Formel stellt beim Start die Schnittfrage.
- `in-progress` → `open` (blockiert): eine Randform ohne Ort oder ein Fehler in den Bausteinen des Gebers.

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

- Bestehende Fänger führen die Funktionen als außerhalb; sie ändern sich allein für die entschiedene Menge und bleiben für den Rest scharf (§3, Leser) — **Ausgang:** entfallen (Testanpassungen in §3 *Akzeptierte Negative*; gegen die Mutation „jeder Aufruf `filter`“ sind alle rot geblieben).
- Eine Folge im Betrieb fehlt im Handbuch (`BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch`): die Folgen von `SPEC-173` Nr. 9 a (`SubstringOf(` lesbar) und g (`+` vor `(`) und die drei Annahmen von `SPEC-191` *Ungeprüft* gehören in das Kapitel zu V2 (Liefer-Punkt 3, N1) — **Ausgang:** eingetreten und geliefert: der Abschnitt `Funktionen in $filter` und die Tabellenzeile tragen die Folgen (Verifikation, Absatz *Handbuch*).
- Randformen (`AGENTS.md` §3.12, §3.16). **Entschieden** (Architect, 2026-12-02, `SPEC-173` Nr. 9 a bis h): Raster und Zusatztabellen unten, jede Zelle mit Ort — **Ausgang:** entfallen (Zellen mit Ort, zwei Berichtigungen des Architects am 2026-12-03 in Nr. 9 c und h; keine Randform im Code entschieden, Review und Verifikation fanden keine).
- **Kollision mit [`slice-v2-query-plus`](../done/slice-v2-query-plus.md)** (Architect, 2026-12-02, gelesen am Diff `main...slice-v2-query-plus`, Spitze `5ad388e0`): keine Datei des Lesers von `$filter` gemeinsam (dort `parser.go`, `query.go`, `plus_test.go`); gemeinsam sind `src/bootstrap/version_wahl_test.go`, `tests/integration/v2_rundlauf_test.go`, das Kapitel zu V2 im Handbuch und die Tabelle der Historie der Spezifikation, und F16 braucht `WithPlusLeerzeichen`. **Entschieden:** dieser Slice startet nach jenem (§4); dann zählt die Messung keine fremden Zeilen, und kein Merge-Konflikt entsteht außer in der Historie (beide Zeilen behalten) — **Ausgang:** eingetreten, gelöst: der Merge von `main` am 2026-12-03 hatte allein in der Historie der Spezifikation einen Konflikt, beide Zeilen blieben.
- Probe von `LH-QA-04` am Binary braucht eine redigierte Property eines V2-Service, die es in den Stufen noch nicht gibt (§3, *Geprüft vom Architect*). Erreicht der Import der Aufzeichnung keinen Wert der Art `redigiert`, ist das ein Fehler beim Geber, und der Slice hält an (§1) — **Ausgang:** *eingetreten*, **entschieden** (Architect, 2026-12-03, `SPEC-173` Nr. 9 h, `main` `9a0691e3`: die Probe von `LH-QA-04` am Binary gilt als `422` `ODR-E6003` ohne Wert im Body, `ODR-E9001` bleibt Zusage des Unit-Tests am Port; geliefert über `TestV2FunktionMaskiert`) — Stand beim Anhalten (Implementer, 2026-12-03, `AGENTS.md` §3.13): Der Import hält keinen Wert der Art `redigiert`: `SPEC-127` Nr. 10 (`Redigierte Nicht-Key-Properties werden nicht übernommen und als unbekannt maskiert`, `LH-FA-14.a`), im Code `baselineimport/zusammen.go`. Ein Filter über einer solchen Property endet am Mock vor jeder Auswertung mit `422` `ODR-E6003` (die Property ist nicht beobachtet, `SPEC-196` Nr. 4 a), nie mit `500` `ODR-E9001` (`SPEC-196` Nr. 4 e); gemessen an einem eigenen Dienst der Konten mit `password` (`$..password`), je Funktion und je Stelle (`TestV2FunktionMaskiert`). Ein Weg zu einem Wert der Art `redigiert` im Workspace eines V2-Service ist nicht gefunden (Schreiben ist `NurLesend`, der Import verwirft den Marker). F19 und der zweite Teil von DoD Punkt 2 sind nicht geliefert; der Implementer hält an dieser Zeile an. Adresse war: Architect, mit dem User. **Beantwortet** (`SPEC-173` Nr. 9 h): die Probe gilt als `ODR-E6003` ohne Wert im Body, `SPEC-196` Nr. 4 e bleibt in den Tests des Dienstes belegt; die Sendung von `slice-v2-filter-funktionen-modell` (Verifikation V-2 dort) ist damit beantwortet, die DoD-Haken zu F19 sind gesetzt.
- Spec-Ungenauigkeit zu F6 (Implementer, 2026-12-03, `AGENTS.md` §3.13): `SPEC-173` Nr. 9 c sagt pauschal, anderer Leerraum neben `,` sei `wert`; hinter einer Zeichenkette (`'a'<Tab>,`) ist es nach `SPEC-164` Nr. 4 a `literal`. Der Fänger pinnt beide Formen (`TestFlFunktionLeerraum`), der Code folgt `SPEC-164`. **Ausgang:** *eingetreten*, **entschieden** (Architect, 2026-12-03, `SPEC-173` Nr. 9 c, `main` `9a0691e3`): anderer Leerraum neben `,` ist `wert`, wo der Lauf einen Operanden beginnt oder fortsetzt; hinter einer Zeichenkette ist er `literal` (`'a'`, Tab, `,`) nach `SPEC-164` Nr. 4 a. Code und `TestFlFunktionLeerraum` folgen dem Wortlaut, keine Änderung nötig.
**Raster** (`AGENTS.md` §3.16; Architect, 2026-12-02). Orte in `SPEC-173` Nr. 9, wenn nicht anders genannt.

| Operation | fehlend | leer | unbekannt oder fremd | Schreibweise | Leerraum | Tiefe und Länge | Abbruch | Wiederholung |
|---|---|---|---|---|---|---|---|---|
| Name vor `(` erkennen | kein Lauf vor `(`: Gruppe (`SPEC-164` Nr. 3) | gilt nicht: ein Lauf ist nie leer (`SPEC-164` Nr. 2) | `filter`, auch Buchstabe jenseits von ASCII, qualifiziert, Pfad, Tippfehler (a, *Ungeprüft*) | ASCII frei, `Name` die Konstante (a) | vor `(`: Name, dann `wert` (a) | ein Lauf vor `(` ist Aufruf in jeder Länge, außer den sechs `filter` (`SPEC-164` Nr. 4 c 1) | gilt nicht: kein `ctx` (`SPEC-164` Nr. 1) | gleicher Text, gleicher Baum (`SPEC-164` Nr. 8) |
| Argument lesen | zu wenige: `wert` (d) | leeres Argument vorn oder hinten: `wert` (d) | Konstrukt außerhalb im Argument: sein Fehler, erster Verstoß (f); Nichttext lesbar, der Dienst prüft (b, `SPEC-167` Nr. 3 e) | Schlüsselwörter wie `SPEC-164` Nr. 3, Namen bytegleich | U+0020 frei, anderer `wert` (c) | Aufruf im Argument bis Tiefe 32 (e); Literal 512 Bytes (`SPEC-164` Nr. 7) | wie oben | zweites Argument nach `,` (c); drittes `wert` (d) |
| Trenner und Schluss | `,` fehlt: `wert` an `)`; `)` fehlt: `wert` am Textende (d) | `,,`: `wert` am zweiten `,` (d) | `,` außerhalb des Aufrufs von `name2`: `wert`; überzählige `)`: `wert` (c, d) | gilt nicht: Zeichen ohne Schreibweise | frei vor und hinter (c) | `(` des Aufrufs zählt (e) | wie oben | zweites `,`: `wert` (c) |
| `ParseURL` mit Lesart (`SPEC-173` Nr. 8) | ohne Option: wörtlich (Nr. 8) | gilt nicht: der Wert von `$filter` ist nie leer (`SPEC-164` Nr. 1) | `+` vor `(`: Leerzeichen `wert`, wörtlich `filter` (g) | gilt nicht | `+` wie U+0020 (g, Nr. 8 a) | Länge gleich in beiden Lesarten (Nr. 8 b) | gilt nicht: kein `ctx` (`SPEC-160` Nr. 1) | gleiches Ergebnis (`SPEC-160` Nr. 3) |
| Mock wertet aus (Binary) | Property fehlt in einer Entity: `ODR-E6003` (`SPEC-191` Nr. 2 b) | leerer Text kommt in jedem vor (`SPEC-191` Nr. 2 d) | `redigiert`: am Binary `ODR-E6003` (`SPEC-173` Nr. 9 h), `ODR-E9001` am Port (`SPEC-196` Nr. 4 e); `null`: `SPEC-191` Nr. 2 d | zählt, keine Normalisierung (`SPEC-191` Nr. 2 d) | `trim` nach `White_Space` (`SPEC-191` Nr. 2 d) | wie Leser | gilt nicht: `FuehreAus` ohne `ctx` (`SPEC-195` Nr. 11, S14) | gleiche Bytes (`SPEC-195` Nr. 12) |

**Zusatztabelle *Paare*** (zwei Verstöße im selben Ausdruck; F10).

| Text | Ergebnis | Ort | Fänger |
|---|---|---|---|
| `substringof(,length(Name))` | `wert` | f | F10 |
| `substringof(length(Name),)` | `filter` | f | F10 |
| `tolower(Name,length(Name))` | `wert` am `,` | d, f | F10 |
| `substringof('a',Name) and (` | `wert` | f | F10 |
| `length(Name) eq 1 and (` | `filter` | Nr. 5 | F10 |
| `tolower(X'AA'` | `literal_typ` (vor der fehlenden `)`) | f | F10 |
| Zeichenkette über 512 Bytes im Argument, dahinter `length(` | `zu_lang` | f, `SPEC-164` Nr. 6 | F11 |
| 33. offene Klammer als Aufruf, dahinter `length(` | `zu_viele` | e | F12 |

**Zusatztabelle *Lesart*** (Stelle des `+` × Lesart; F16).

| Text in der Query | Leerzeichen | wörtlich | Ort |
|---|---|---|---|
| `substringof('a',+Name)+eq+true` | wie mit `%20`, lesbar | `literal` (`+Name`) | g |
| `substringof+('a',Name)` | `wert` | `filter` | g, a |
| `substringof('a+b',Name)` | sucht `a b` | sucht `a+b` | g, Nr. 8 c |
| `tolower(Name)+eq+'x'` | lesbar | `wert` (Lauf `+eq+` als Präfix der Zeichenkette am Platz eines Operators, `SPEC-164` Nr. 4) | g |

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

Start 2026-12-03 (Planner): Trigger von §4 erfüllt (`welle-odata-v2`, `slice-metadata-xml-typen`, `slice-v2-filter-funktionen-modell` und `slice-v2-query-plus` in `done/`, Vertrag `SPEC-173` Nr. 9 auf `main`); kein anderer Slice in `in-progress/`, die Kollision mit `slice-v2-query-plus` ist mit dessen Merge erledigt. Zweig `slice-v2-filter-funktionen`, Arbeitsbaum `/Development/odata-recorder-wt-filter`. Register am Start gesichtet: `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (9 Dateien), `BEO-REPO/regel-in-zwei-adaptern-ohne-sensor` (3 Dateien), `BEO-REPO/fehlertext-nennt-ort-und-wert-ohne-faenger` (2 Dateien); kein offener Eintrag verlangt vor diesem Slice einen eigenen Slice.

**Closure** (Planner, 2026-12-03, Zweig `slice-v2-filter-funktionen`; geprüfter Code-Stand `6b8a2678` mit der Fixrunde `4dfb63c6` (Tiefe je Name), danach allein Plan, Register und der Merge von `main` samt Berichtigungen des Architects in `SPEC-173` Nr. 9 c und h, Commit `9a0691e3`). Geliefert (`LH-FA-17`, `LH-FA-08`, `LH-QA-05`, `LH-QA-04`): der Leser von `$filter` der Version `2.0` liest `substringof`, `startswith`, `endswith`, `tolower`, `toupper` und `trim` an jeder Stelle des Ausdrucks; jede andere Funktion bleibt `filter` (`ODR-E6006`); am Binary filtert der Rundlauf V2 mit jeder (`TestV2Funktionen`), eine Funktion über einer redigierten Property endet mit `422` `ODR-E6003` ohne Wert im Body (`TestV2FunktionMaskiert`); das Handbuch trägt den Abschnitt `Funktionen in $filter`, die Tabellenzeile und die drei ungeprüften Annahmen (`SPEC-191`).

**Prüfrunden** (je einmal): Review `2026-12-03-slice-v2-filter-funktionen-review` (1 MEDIUM M10, 2 LOW, INFO; M10 in der Fixrunde `6b8a2678` geschlossen, `TestFlFunktionKommaFehlt`, Menge 96). Verifikation `2026-12-03-slice-v2-filter-funktionen-verifikation` auf `6b8a2678`: nicht bestanden wegen V-1 (MEDIUM: Fänger der Tiefe führte von den sechs Namen zwei) und V-2 (LOW: Marke im Plan überholt); beide behoben in `4dfb63c6` und `e50553a9` (`TestFlTiefeAufruf` führt alle sechs Namen, 137 Elemente, je Name eine Mutation rot; Marke 976 von 2300). V-3 (F19) und V-4 (F6) beantwortete der Architect (§6); V-5 gleichwertige Mutanten, N2 trägt sie.

**Gates:** `make gates` grün im Arbeitsbaum nach dem Merge von `main` und den Commits der Closure (Stempel auf dem Hash des Baums, nicht committet); `make docs-check` und `make groessenmarke` grün. Nicht gefahren: ein Lauf der CI, Merge nach `main` und Push (Integrationsschritt).

**Größe** (`SPEC-128` Nr. 9): Messung 976 von Marke 2300 (`git diff --numstat 6247f16a..HEAD` über die Pfade des Blocks, gleich `make groessenmarke`); 976 ÷ 2300 = 0,42, unter 0,45. Messpunkt (aus Block und Tabelle des Plans, 20 Zeilen, davon 1 `nebenläufig`; die Ausgabe des Programms steht im Lauf von `make gates`): `zeilen=20 nebenlaeufig=1 fakes=0 produktcode=80 schaetzung=1685 marke=2300 messung=976`; Stand `Ende`, Produktcode von Hand nicht gemessen. **Meldung an den Architect** (`SPEC-128` Nr. 9: Auslastung unter 0,45): die Formel überschätzt diesen Slice; Ende ÷ *S* ist 0,58. Der Architect rechnet die Faktoren aus allen Messpunkten neu oder lässt sie; der Slice ändert nichts an Nr. 2.

**Lerneintrag** (`modul-05-planning-harness.md` §Closure- und Lerneintrag-Regeln; keine Regel ist verkörpert, darum kein Anker):

- Neu, 1×, nicht verkörpert: eine Sendung nennt eine Probe am Binary (`500` `ODR-E9001` für eine Funktion über einer redigierten Property), und die Spezifikation verhindert zugleich den Zustand, den die Probe braucht (`SPEC-127` Nr. 10: der Import übernimmt keinen redigierten Wert). Sichtbar wurde es erst beim Implementer am Code, der anhielt (§6); der Architect berichtigte `SPEC-173` Nr. 9 h. Die Frage „auf welchem Weg erreicht der Bestand den Zustand der Probe, und welche Stelle nennt ihn?“ gehört vor die Sendung. `BEO-REPO/probe-am-binary-ohne-erreichbaren-weg` steht bei 1×; unter der Schwelle ist das Register der Ort, nicht `AGENTS.md` und keine Vertragsvorlage.
- Benannte Spec-Lücke, geschlossen: `SPEC-173` Nr. 9 c sagte „anderer Leerraum neben `,` ist `wert`“ und widersprach `SPEC-164` Nr. 4 a für eine Zeichenkette vor dem `,`; der Architect berichtigte den Satz (`main` `9a0691e3`), der Code folgte dem Vertrag schon.
- Gezählt, bereits verkörpert, keine neue Regel: V-1 (Allaussage über die sechs Namen mit Fänger an zwei: `BEO-REPO/allaussage-an-jeder-stelle-mit-faenger-an-erster-und-zweiter-stelle`, jetzt 8×) und M10 (Zusage, deren Fälle auch ohne die Prüfung `wert` ergeben: `BEO-REPO/teil-zusage-ohne-isolierende-mutation`, jetzt 4×); beide Regeln sind verkörpert (`AGENTS.md` §3.15, `.claude/agents/implementer.md`) und trafen den Implementer trotzdem, der Fänger kam erst mit dem Befund. Kein Sensor möglich: welche Menge die Allaussage meint, steht allein im Wortlaut des Vertrags.

**Register:** je eine Datei `evidence/slice-v2-filter-funktionen.md` in `BEO-REPO/probe-am-binary-ohne-erreichbaren-weg` (neu, 1×), `BEO-REPO/allaussage-an-jeder-stelle-mit-faenger-an-erster-und-zweiter-stelle` (V-1) und `BEO-REPO/teil-zusage-ohne-isolierende-mutation` (M10) und `BEO-REPO/schaetzformel-ueberschaetzt-den-slice` (Auslastung 0,42). Ohne Eintrag: die LOW des Reviews (Wortlaut und Maß von N1) und V-2 (Zahl der Marke im Plan nach der Fixrunde, eine einmalige Nachführung).

**Risiko-Ausgänge** (§6): eingetreten: Probe von `LH-QA-04` am Binary (entschieden, `SPEC-173` Nr. 9 h), Spec-Ungenauigkeit zu F6 (entschieden, `SPEC-173` Nr. 9 c), Folge im Betrieb im Handbuch (geliefert), Kollision mit `slice-v2-query-plus` (Konflikt allein in der Historie, gelöst). Entfallen: bestehende Fänger, Randformen. Weiter offen: keines.

**Sendung** (`AGENTS.md` §3.13): die Sendung von `slice-v2-filter-funktionen-modell` (V-2 dort: Probe von `LH-QA-04` am Binary) ist beantwortet, mit der Zusage auf `ODR-E6003` begrenzt (`SPEC-173` Nr. 9 h); die Sendung N1 (Annahmen im Handbuch) ist geliefert. Keine neue Sendung an einen anderen Slice.

**Paarungen:** Anker: kein Feld `liegt in`, nichts zu paaren. Folge-Slice: keiner zugewiesen. Register: jede genannte Kennung besteht als Verzeichnis mit nicht leerem `evidence/`.

**Welle:** [welle-odata-v2-iam](../welle-odata-v2-iam.md) führt den Slice in der Liste; die Roadmap führt ihn nicht mehr unter *In Arbeit*. **Handbuch:** der Abschnitt und die Zeile `Funktionen wie substringof` stehen im Zweig und sind auf `main` erst mit dem Merge; die Fassung auf `main` nennt `substringof` noch als außerhalb des Umfangs, der Merge von `main` in den Zweig hatte dort keinen Konflikt.

**Abweichung zu §5:** keine; Merge, Push und der Lauf der CI gehören dem Integrationsschritt.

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

**Vorgelagert — offene Beobachtungen sichten:** Register am Tag der Anlage gesichtet (2026-12-01); der Planner zieht Treffer und Zähler beim Start nach. `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (7×), `BEO-REPO/regel-in-zwei-adaptern-ohne-sensor` (1×), `BEO-REPO/fehlertext-nennt-ort-und-wert-ohne-faenger` (2×). Kein offener Eintrag verlangt vor diesem Slice einen eigenen Slice.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
