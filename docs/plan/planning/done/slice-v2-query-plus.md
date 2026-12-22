# Slice slice-v2-query-plus: `+` im Query eines V2-Dienstes nach einer Einstellung je Dienst

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-odata-v2-iam](../welle-odata-v2-iam.md), Punkt (d) der Entscheidung zur Toleranz (§5 dort).

**Bezug:** `LH-FA-17`, `LH-FA-08`, `LH-RB-01`

**Berührte Spec-Stellen:** `SPEC-162` Nr. 2 (`+` bleibt `+`; Version `4.0` unverändert, Verweis auf Nr. 8 von `SPEC-173`) · `SPEC-110` Nr. 2, 9 und 18 (Schlüssel, Feld, Prüfung je Version) · `SPEC-324` (Zeile der Tabelle in §3 der Spezifikation) · `SPEC-173` Nr. 8 (Lesart im Leser der Query V2) · `SPEC-175` Nr. 3 und 8 (Satz je Service aus Version und Einstellungen) · `SPEC-139` Nr. 2 (Fehler von `Build`) · `SPEC-201` (Katalog der Schlüssel) · `SPEC-200` (Handbuch).
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie.

**Verantwortlich:** pt9912 (Zweig slice-v2-query-plus)

**Autor:** pt9912. **Datum:** 2026-12-01.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Der Leser der Query eines Dienstes der Version `2.0` liest ein `+` in den Werten der Optionen nach einer Einstellung je Dienst (Vorgabe Leerzeichen, `literal` lässt `+` stehen), sichtbar am Binary im Modus `mock`; der Pfad, `%2B` und jeder Dienst der Version `4.0` bleiben unberührt, die Einstellung an einem Dienst der Version `4.0` ist `ODR-E2001`.

**Übernimmt:** Nr. 45 der [offenen Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) (Antwort des Users vom 2026-12-01; Träger bis dahin keiner).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Ein `+` im Pfad und `%2B` — die Antwort des Users nimmt sie aus.
- Der Match-Key der Modi `replay` und `hybrid` und das Schwärzen der Query bei der Aufzeichnung — sie hängen nicht an der Version (`SPEC-170` Nr. 6) und lesen die rohe Query; die Einstellung wirkt allein im Leser des Mock.
- Weitere Einstellungen je Dienst (`datetime_format`, `page_size`) — [`slice-v2-datetimeoffset`](../in-progress/slice-v2-datetimeoffset.md) und [`slice-v2-paging`](../in-progress/slice-v2-paging.md); dieser Slice legt den Mechanismus einer V2-Einstellung je Dienst an, die beiden nutzen ihn (§6).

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

- [x] Konfiguration: Einzelschlüssel `SERVICE_QUERY_PLUS` und Feld `query_plus` der `SERVICES_FILE`, Werte `space` (Vorgabe) und `literal` (`SPEC-110` Nr. 18), Satz je Service (`SPEC-175` Nr. 8); ein anderer Wert und die Einstellung an einem Dienst der Version `4.0` verhindern den Start (`ODR-E2001`, kein neuer Code).
- [x] Leser V2: `+` in den Werten der Optionen nach der Einstellung, ohne Angabe Leerzeichen; Pfad, `%2B` und Version `4.0` unverändert (`LH-FA-17`, `LH-FA-08`); am Binary belegt (Rundlauf V2: `$filter` in der Schreibweise der Beispiele des Herstellers).
- [x] Kapitel zu V2 im Handbuch und Kataloge nachgezogen (Schlüssel, Werte, Vorgabe, Folge im Betrieb mit ihrer Bedingung: im Modus `mock` liest ein vorhandener Aufbau mit einem Service der Version `2.0` ohne Einstellung ein `+` im Wert einer Option danach als Leerzeichen; Pfad, Name der Option, `%2B`, die Modi `record` und `replay` und Version `4.0` bleiben; ein Client, der `+` wörtlich meint, kodiert `%2B` oder der Service setzt `literal`; `SPEC-110` Nr. 18 c, `SPEC-173` Nr. 8 b und d).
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
| `src/bootstrap` (`konfig*.go`: Schlüssel, Feld, Prüfung je Version; `version.go`: Satz je Service mit der Option, die Tabelle Version → Bau des Satzes aus dem Dienst; Prüfung in `Build`; `export_test.go`: `SatzTabelle` liefert je Eintrag den Satz eines Dienstes ohne Einstellung) | update | `ODR-E2001` (`SPEC-110` Nr. 18), Satz je Service (`SPEC-175` Nr. 8), `model.ErrUngueltig` (`SPEC-139` Nr. 2); der Name des Schlüssels steht als Literal in einer Datei `konfig*.go` (`SPEC-201` Nr. 4 a) |
| `src/adapters/driven/odata/urlparserv2` (`parser.go`: `WithPlusLeerzeichen`; `query.go`: Ersetzung im Wert vor `dekodiere`) | update | `SPEC-173` Nr. 8; `pfad.go` ruft `dekodiere` ebenso, deshalb liegt die Ersetzung nicht in `dekodiere`, sondern allein am Aufruf für den Wert (Architect, 2026-12-02); ohne Option bleibt das Verhalten, die vorhandenen Tests des Pakets mit `+` (`query_test.go`: `$orderby=Name+desc`, `+1` in `$top`) bleiben gültig |
| Tests der Pakete, Rundlauf V2 und Referenzdienst V2 | update / neu | Happy, Boundary, Negative nach `LH-FA-17`; Beleg am Binary |
| `docs/user/benutzerhandbuch.md`, Kataloge der Spezifikation | update | Kapitel zu V2, Tabelle der Konfiguration |

**Leser des geänderten Verhaltens** (gesucht am Stand der Anlage nach `'+'`, `%2B` und `odata_version`, `main` `2dec3b07`; der Planner sucht beim Start neu): `urlparserv2/dekodieren.go` (dekodiert Namen und Werte der Query; ob der Pfad dieselbe Funktion nutzt, prüft der Architect), `urlparserv2/query.go`, `urlparserv2/filter.go` (ein `+` beginnt eine Zahl, `+5`), `urlparserv2/literal.go` (Vorzeichen des Exponenten); in Tests `urlparserv2/fl_lexik_test.go`, `fl_dienst_test.go`, `fl_literal_test.go`, `fl_menge_test.go`; unter `src/bootstrap` `konfig_version.go`, `lebenszyklus.go` (Felder je Dienst) und in Tests `konfig_version_test.go`, `version_anlage_test.go`, `wurzel_test.go`; `make katalog-check` (neuer Schlüssel); im Handbuch die Tabelle der Konfiguration und das Kapitel zu V2.
**Beim Start neu gesucht** (Planner, 2026-12-02, `main` `4577a4eb`, nach `'+'`, `%2B`/`%2b`, `odata_version` und `SERVICE_ODATA_VERSION` unter `src/`, `tests/`, `tools/`, `harness/vertraege/`): die Liste oben gilt; `'+'` und `%2B` stehen sonst nur in `src/bootstrap/m4_konfig_test.go` und `m4_konfig_klassen_test.go` (Namen eines Tokens, nicht die Query) und unberührt. Hinzu kommen Leser der Menge der Schlüssel von `SPEC-110` Nr. 2: `tools/katalog/schl_test.go` und `tools/pruefung/handbuch_umgebung_test.go` (eigene Fixtures der Werkzeuge, nicht gegen den Quelltext gehalten; den neuen Schlüssel prüfen `make katalog-check` und `make handbuch-check` am Quelltext), `src/hexagon/services/inspection/diagnose_test.go` (geschlossene Liste `inspection.Erlaubt`, der Schlüssel kommt nicht hinein), `src/bootstrap/admin_tls_lesen_test.go` und `src/bootstrap/v2_ursache_test.go` (Konfigurationen mit `SERVICE_ODATA_VERSION=2.0`: die erste wird in `hybrid` abgewiesen, die zweite trägt ab jetzt den wirksamen Wert `space`; keine fragt eine Query mit `+` ab, gelesen, nicht ausgeführt). Unter `sqlite` und `model` ist `odata_version` die Version des Service, nicht die Einstellung. Kein Pfad kommt in den Block.
**Geprüft vom Architect** (2026-12-02, `main` `c2869d20`, gelesen, nicht ausgeführt): `ParseURL` ruft allein der Mock-Dienst (`src/hexagon/services/mock/mock.go`); Import, Aufzeichnung und Replay rufen den URL-Leser nicht, die Einstellung wirkt dort nicht (N2).

**Zusage · Fänger** (`AGENTS.md` §3.15; Architect, 2026-12-02). Mengen und Achsen: Wert (fehlend, leer, nur Leerraum, `space`, `literal`, mit Leerraum am Rand, `Space`, `LITERAL`, `plus`, NBSP am Rand) × Ort (Einzelschlüssel, Feld) × Version (ungesetzt, `4.0`, `2.0`, ungültig); Option (die sieben im Umfang, ein Name ohne `$`, ein Alias) × Stelle des `+` im Wert (Anfang, Mitte, Ende, zwei hintereinander, neben `%2B`, neben `%2b`, neben `%20`, in einer Zeichenkette) × Lesart (ohne Option, `false`, `true`, zwei Optionen in beiden Folgen). Keine Fixture gleicht dem Wert einer Mutation: die Erwartungen der Zeilen Q8 bis Q11 stehen als eigene Werte, nicht aus dem Code des Lesers.

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| Q1 | Lesen nach `SPEC-110` Nr. 18 a bis c: Aufzählung mit Schreibweise, ungesetzt bei fehlend, leer und nur Leerraum, wirksamer Wert `space` bei Version `2.0` und leer bei `4.0`, `nur für Version 2.0` bei gültigem gesetztem Wert an `4.0` (auch ohne Version), bei ungültigem Wert allein die Form, bei ungültiger Version kein Grund am Wert; Zeile byte-gleich, ohne den Wert | `src/bootstrap/konfig_version_test.go` `TestQueryPlusLesen`, Schleife über Wert (10) × Ort (2) × Version (4) = 80 Zellen, Erwartung aus der Tabelle `plusTabelle` (Klasse × wirksame Version) | Schreibweise frei; Vorgabe `literal`; Prüfung der Version fehlt; zwei Gründe am Schlüssel; Version ungesetzt gilt nicht als `4.0`; ungültige Version meldet am Wert | andere |
| Q2 | Feld `query_plus`: bekannt (kein „unbekanntes Feld“), `null` ungesetzt, falscher Typ (Zahl, Wahrheitswert, Array, Objekt) allein „muss eine Zeichenkette sein“, auch an `4.0`; doppelt im Objekt gilt der letzte | ebenda `TestQueryPlusFeld`: Typ (4) × Version (3) × Stelle des Eintrags in Dateien mit 1 bis 3 Einträgen (6) = 72, `null` je Version (3), doppelt (3), Version falschen Typs neben gültigem Wert (1); „bekannt“ in `TestQueryPlusLesen` (Ort Feld) | Feld nicht in der Liste; falscher Typ zählt als gesetzt; `null` nicht ungesetzt | andere |
| Q3 | `SERVICE_QUERY_PLUS` nichtleer mit `SERVICES_FILE`: allein „zugleich mit SERVICES_FILE gesetzt“, auch bei fremdem Wert und neben einem Service der Version `4.0` | ebenda `TestDoppelkonfiguration` (Wert `space`, `plus`) und `TestDoppelkonfigurationWertformen` (20 Formen), je über die fünf Einzelschlüssel | Schlüssel fehlt in der Liste der fünf; Wert wird trotzdem geprüft | andere |
| Q4 | `Build` mit Dienst von Hand: `QueryPlus` fremd und nichtleer an `4.0` sind `model.ErrUngueltig` ohne geöffnete Ablage; leer an `2.0` gilt `space` (`SPEC-139` Nr. 2) | `src/bootstrap/version_wahl_test.go` `TestBuildQueryPlus`, 13 Fälle × Modi `record`, `replay`, `mock` = 39, Lesart am Leser im Modus `mock` | Prüfung fehlt (fremd; an `4.0`); leer gilt `literal` | andere |
| Q5 | Satz je Service: zwei Services der Version `2.0` mit `space` und `literal` und ein Service der Version `4.0` in einer Konfiguration; jeder Satz liest `$orderby=Name+desc` nach seiner Lesart (lesbar, `wert`, `wert`), keiner nach der eines anderen (`SPEC-175` Nr. 6, 8) | ebenda `TestWahlQueryPlus`, über `Build` und die Wahl des Root, alle sechs Folgen der drei Services, je Dienst ein eigener URL-Leser | Wert des ersten Service für alle; Option nicht gesetzt; Abbildung vertauscht | andere |
| Q6 | Lesart Leerzeichen: jeder Aufruf gleich dem mit `%20` an der Stelle jedes `+` im Wert, Ergebnis und Fehler (Typ, Ursache, Ort) (`SPEC-173` Nr. 8 a, b) | `src/adapters/driven/odata/urlparserv2/plus_test.go` `TestPlusLesartAnJederStelle`, Generator Option (10) × Stelle (10) × Nachbar (2) × Lesart (5) = 1000 Aufrufe, Orakel: dieselbe Query mit Escape statt `+` | Ersetzung allein in `$filter`; `Sonstige` ausgelassen; Ersetzung nur des ersten `+` | andere |
| Q7 | Lesart wörtlich: gleich dem Aufruf mit `%2B`; ohne Option und mit `false` wörtlich, mit `true` Leerzeichen, die letzte Option gilt | ebenda, dieselbe Schleife je Lesart | Vorgabe Leerzeichen im Adapter; erste Option gilt | andere |
| Q8 | `%2B` und `%2b` bleiben in beiden Lesarten `+` | ebenda `TestPlusRandformen`, absolute Erwartung (`$filter=Name eq 'a%2Bb'` ergibt die Zeichenkette `'a+b'`, ebenso `%2b` und in `Sonstige`) | Ersetzung nach der Dekodierung | andere |
| Q9 | Unberührt in beiden Lesarten: Pfad und Schlüssel in Klammern (`/S('a+b')` ergibt `'a+b'`), Name mit `+` (`option_name`), Wert einer Option außerhalb (`$expand=a+b` ergibt `option`) | ebenda, Fall je Element und Lesart | Ersetzung im Pfad (Ersetzung im Namen und in der ganzen Query sind gleichwertige Mutanten, Absatz *Mutationen*) | andere |
| Q10 | Randformen von `SPEC-173` Nr. 8 c je Lesart mit ihrer Ursache: `Name+desc`, `Id eq +5`, `1e+3`, `+` am Anfang und Ende von `$filter`, `'a+b'`, `datetime'…+01:00'`, `allpages+`, `application/atom+xml`, `%+1` | ebenda, 20 Fälle × 5 Lesarten = 100 Zellen mit absoluter Erwartung; `+` am Anfang und Ende von `$filter` wörtlich als Relation „wie `%2B`“ (der Vertrag nennt dort keine Ursache) | Grammatik nimmt `+5` als Zahl; Ersetzung erst im Leser von `$filter` | andere |
| Q11 | `LeseFilter` unmittelbar kennt keine Lesart: `Id eq +5` ist `literal` | ebenda `TestPlusLeseFilterOhneLesart` | Ersetzung im Leser von `$filter` statt im Parser | andere |
| Q12 | Version `4.0` unverändert: `urlparser` liest `+` als `+` | vorhandener Fall `$orderby=a+desc` in `TestOrderby` (`src/adapters/driven/odata/urlparser/query_test.go`); die Tests des Pakets laufen unverändert ([ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md), Fitness Function) | Ersetzung im gemeinsamen Code (`model.QuerySegmente`) | andere |
| Q13 | Im Testprozess über den Composition Root im Modus `mock` (Probe am gebauten Binary durch Review und Verifikation, §6 *Beleg am Binary*): `$filter=Name+eq+'Bolt'` am V2-Service ohne Einstellung liefert die gefilterte Antwort und `$orderby=Name+desc` die sortierte; mit `literal` ist `$orderby=Name+desc` `400` mit `ODR-E6005`; der V4-Service daneben antwortet wie allein | `tests/integration/v2_rundlauf_test.go` `TestV2PlusLesart` (4 Anfragen × 2 Lesarten, über `LadeKonfiguration`, `Build` und HTTP im Testprozess wie die übrigen Fälle des Rundlaufs V2; §6, *Beleg am Binary*), `tests/integration/v2_mehrere_test.go` `TestV2PlusNebenV4` (eigener Test statt einer Erweiterung von `TestV2NebenV4`, dessen Mengen gezählt sind) | Root setzt die Option nicht; `literal` wirkt nicht; V4 liest `+` als Leerzeichen | andere |
| N1 | Akzeptiertes Negativ: gleichzeitiger Aufruf eines Parsers mit Lesart Leerzeichen (`SPEC-160` Nr. 7) hat keinen eigenen Fall. Grund: die Lesart ist ein Feld, das allein `New` schreibt, die Ersetzung arbeitet auf einer Kopie des Werts wie die Dekodierung, deren gleichzeitigen Aufruf `nebenlaeufig_test.go` fährt. Folge: ein künftiger geteilter Puffer allein im Zweig der Ersetzung bliebe ungesehen. Maß: 1 von 2 Lesarten ohne gleichzeitigen Fall | keiner | keine | andere |
| N2 | Akzeptiertes Negativ: in `record` und `replay` und im Import bleibt die Einstellung ohne Wirkung (`SPEC-110` Nr. 18 c) ohne eigenen Fall. Grund: dort ruft kein Dienst den URL-Leser (oben, *Geprüft vom Architect*). Folge: keine im Betrieb. Maß: 3 von 3 Lesern der Query außerhalb des Mock ohne Fall | keiner | keine | andere |

**Generatoren und Mengen** (Implementer, 2026-12-02, `AGENTS.md` §3.15, §3.17; Schritt 14 von `implement-slice`). Q6/Q7: Generator `plusVorlagen` × `plusStellen` × `plusNachbarn` × `plusLesarten` (10 × 10 × 2 × 5 = 1000 Aufrufe, gezählt), Orakel die Relation „wie mit `%20`“ bzw. „wie mit `%2B`“ an jedem `+` der Query, gelesen von einem Parser ohne Option, ohne Code des Lesers; dazu je Option die Zahl der Zellen ohne Nachbarn, in denen beide Lesarten verschieden lesen: größer als 0 bei `$orderby`, `$filter` (beide Vorlagen), Name ohne `$` und Alias; 0 bei `$select`, `$top`, `$skip`, `$inlinecount` und `$format`, deren Grammatik ein Leerzeichen und ein `+` gleich abweist bzw. annimmt (`SPEC-162` Nr. 4, 6, `SPEC-173` Nr. 4, 8 c). Q1: Generator Form (10) × Ort (2) × Version (4) = 80, Orakel `plusTabelle` (3 Klassen × 3 wirksame Versionen) und die Zeile der Version bei ungültiger Version. Q2: Typ (4) × Version (3) × Stelle (6) = 72. Q4: 13 Fälle × 3 Modi = 39. Q5: 6 Folgen. Q10: 20 Fälle × 5 Lesarten = 100.

**Mutationen** (Implementer, 2026-12-02; je Zeile einmal angewandt, der zuständige Test mit `go test -count=1 -run` im Container ohne Netz aus dem Image `odata-recorder:test`, Klasse `andere`, ein Prozess je Mutation; Werkzeug: eigenes Programm im Scratchpad, weil die Nullprobe des Mutationslaufs das ganze Paket `src/bootstrap` mit `-test.timeout=2m` fährt und das Paket länger braucht):

| Zusage | Mutation | roter Test |
|---|---|---|
| Q6 | Ersetzung allein in `$filter` | `TestPlusLesartAnJederStelle` (`$orderby` an der Mitte) |
| Q6 | `Sonstige` ausgelassen | ebenda (`z=a+b` hinter jeder Option) |
| Q6 | nur das erste `+` ersetzt | ebenda (Stelle „zwei hintereinander“) |
| Q7 | Vorgabe Leerzeichen im Adapter (`&Parser{plusLeerzeichen: true}`) | ebenda (Lesart ohne Option) |
| Q7 | erste Option gilt (Optionen rückwärts angewandt) | ebenda (Lesarten `false, true` und `true, false`) |
| Q8 | Ersetzung nach der Dekodierung | `TestPlusRandformen` (`%2B`, `%2b` in `$filter` und `Sonstige`) |
| Q9 | Ersetzung im Pfad | `TestPlusRandformen` (`/S('a+b')`) |
| Q9 | Ersetzung im Namen; Ersetzung in der ganzen rohen Query | grün: gleichwertige Mutanten. Jeder Name mit `+` und jeder mit Leerzeichen ist `option_name` (`+` und Leerzeichen liegen beide außerhalb des Alphabets eines Namens, `SPEC-162` Nr. 3 c bis e), die Zerlegung trennt an keinem von beiden, und der Wert einer Option außerhalb wird nicht gelesen; `SPEC-173` Nr. 8 b sagt für den Namen „keine Lesart ändert das Ergebnis“ |
| Q10 | Grammatik nimmt `+5` als Zahl (`+` vor dem Vorzeichen abgeschnitten) | `TestPlusRandformen` (`Id eq +5` wörtlich) |
| Q11 | Ersetzung im Leser von `$filter` | `TestPlusLeseFilterOhneLesart` |
| Q12 | Ersetzung im gemeinsamen Code (`model.QuerySegmente`) | `TestOrderby` in `urlparser` (`$orderby=a+desc`), `TestV2PlusNebenV4` (V4 allein) |
| Q1 | Schreibweise frei (`strings.ToLower` am Einzelschlüssel) | `TestQueryPlusLesen` (`Space`) |
| Q1 | Vorgabe `literal` | ebenda (fehlend, leer an `2.0`) |
| Q1 | Prüfung der Version fehlt | ebenda (`space` ohne Version) |
| Q1 | zwei Gründe am Schlüssel (fremder Wert an `4.0` meldet auch `nur für Version 2.0`) | ebenda (`Space` an `4.0`) |
| Q1 | Version ungesetzt gilt nicht als `4.0` (rohe Angabe statt wirksamer Version) | ebenda (`space` ohne Version) |
| Q1 | ungültige Version meldet am Wert | ebenda (`space` an `v2.0`) |
| Q2 | Feld nicht in der Liste | `TestQueryPlusLesen` (Ort Feld) |
| Q2 | falscher Typ zählt als gesetzt | `TestQueryPlusFeld` (Typ an Version ungesetzt) |
| Q2 | `null` an `2.0` nicht ungesetzt | `TestQueryPlusFeld` (`null an 2.0`) |
| Q3 | Schlüssel fehlt in der Liste der fünf | `TestDoppelkonfiguration` |
| Q3 | Wert wird trotzdem geprüft | `TestDoppelkonfiguration` (`space`, `plus`) |
| Q4 | Prüfung eines fremden `QueryPlus` in `Build` fehlt | `TestBuildQueryPlus` (`Space` an `2.0`, Ablage berührt) |
| Q4 | Prüfung eines nichtleeren `QueryPlus` an `4.0` fehlt | ebenda (`space` an `4.0`) |
| Q4 | leer gilt `literal` | ebenda (leer an `2.0` im Modus `mock`) |
| Q5 | Wert des ersten Service für alle | `TestWahlQueryPlus` |
| Q5 | Option nicht gesetzt (`WithPlusLeerzeichen(false)`) | ebenda |
| Q5 | Abbildung vertauscht (`literal` ist Leerzeichen) | ebenda |
| `SPEC-175` Nr. 8 („Ein Service der Version `4.0` erhält seinen Satz unverändert“) | Eintrag `4.0` bildet je Dienst einen neuen Satz | `TestM3KonfigDesMock` (vorhanden: die Codecs der Konfig des Mock sind die des Satzes 4.0 jedes Dienstes), im ersten Lauf von `make gates` rot gesehen |
| Q13 | Root setzt die Option nicht (`WithPlusLeerzeichen(false)`) | `TestV2PlusLesart`, `TestV2PlusNebenV4` |
| Q13 | `literal` wirkt nicht (`WithPlusLeerzeichen(true)`) | `TestV2PlusLesart` |
| Q13 | V4 liest `+` als Leerzeichen (`model.QuerySegmente`) | `TestV2PlusNebenV4` |

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): der Trigger der [Welle](../welle-odata-v2-iam.md) (§2 dort, samt [`slice-metadata-xml-typen`](../done/slice-metadata-xml-typen.md) in `done/`) ist eingetreten, und der Vertrag samt Raster liegt auf `main` (Architect: `SPEC-162` Nr. 2, `SPEC-110`, `SPEC-173`, `SPEC-175` Nr. 1 und 3).

**Eingetreten** (Planner, 2026-12-02): Trigger der Welle mit dem Merge `f085987d`, Vertrag auf `main` seit `84c07beb`; kein anderer Slice mit einer Einstellung je Dienst in `in-progress/` (§5 der Welle); der Block nennt keine Datei der Gate-Kette (Übergangsregeln Nr. 7). Zweig `slice-v2-query-plus` im Worktree `/Development/odata-recorder-wt-qplus`, von `main` nach dem Start-Commit.

**Vertrag:** liegt (Architect, 2026-12-02): `SPEC-110` Nr. 2, 9 und 18, `SPEC-324`, `SPEC-162` Nr. 2, `SPEC-173` Nr. 8, `SPEC-175` Nr. 3 und 8, `SPEC-139` Nr. 2, jeweils *Stand:* nicht geliefert; Tabelle in §3, Raster in §6.

**Marke und Schnitt** (Planner, Start 2026-12-02, `SPEC-128` Nr. 1): 15 Zeilen `andere`, 0 `nebenläufig`, `fakes` 0, `produktcode` 75; Schätzung 1275, Marke 1800; keine Schnittfrage, kein Schnitt. Basis `4577a4eb` (`main` vor dem Start-Commit; der Zweig entsteht nach ihm).

**Größenmarke** (Teil des Architect, 2026-12-02; 15 Zeilen `andere`, keine `nebenläufig`):

```groessenmarke
pfad: src/bootstrap/konfig.go
pfad: src/bootstrap/konfig_dienste.go
pfad: src/bootstrap/konfig_version.go
pfad: src/bootstrap/konfig_version_test.go
pfad: src/bootstrap/version.go
pfad: src/bootstrap/version_wahl_test.go
pfad: src/bootstrap/export_test.go
pfad: src/adapters/driven/odata/urlparserv2/parser.go
pfad: src/adapters/driven/odata/urlparserv2/query.go
pfad: src/adapters/driven/odata/urlparserv2/plus_test.go
pfad: tests/integration/v2_rundlauf_test.go
pfad: tests/integration/v2_mehrere_test.go
produktcode: 75
fakes: 0
basis: 4577a4eb
schaetzung: 1275
marke: 1800
```

`produktcode` 75: Schlüssel, Feld und Prüfung je Version rund 45, Option und Ersetzung im Leser rund 15, Satz je Service und Prüfung in `Build` rund 15. Der Teil `urlparserv2` (`parser.go`, `query.go`, `plus_test.go`) teilt keinen Mechanismus mit dem Rest außer der Option, die er anbietet.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): der Mechanismus der Einstellung je Dienst verlangt einen Satz je Dienst statt je Version (§6) und die Marke ist vor dem Leser überschritten.
- `in-progress` → `open` (blockiert): eine Randform ohne Ort.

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

- **Mechanismus der Einstellung je Dienst:** die Sätze der Codecs stehen je Version, ohne Zustand (`SPEC-175` Nr. 3); eine Einstellung je Dienst am Leser verlangt einen Satz je Dienst oder ein Argument je Aufruf. Derselbe Mechanismus trägt `datetime_format` ([`slice-v2-datetimeoffset`](../in-progress/slice-v2-datetimeoffset.md)); `page_size` ([`slice-v2-paging`](../in-progress/slice-v2-paging.md)) wirkt im Mock, nicht im Codec. Dieser Slice ist der kleinste der drei und legt ihn zuerst an. **Entschieden** (Architect, 2026-12-02, `SPEC-175` Nr. 3 und 8): Satz je Service; der Root bildet ihn aus Version und Einstellungen des Service und gibt die Einstellung der Implementierung als Option ihres Konstruktors (`urlparserv2.WithPlusLeerzeichen`); kein Argument je Aufruf, kein Port ändert sich, der Satz der Version `4.0` bleibt. Eine Einstellung, die im Dienst wirkt (`page_size`), gibt der Root ebenso je Service beim Bau des Dienstes. **Keine neue ADR:** [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) übernimmt „Satz je Service, Wahl im Composition Root“ unverändert aus [ADR-0011](../../adr/README.md); die Tabelle Version → Satz ist eine Regel der Spezifikation (`SPEC-175` Nr. 3), nicht der ADR, und die Einstellung ist kein Element des Modells, die Bedingungen (a) bis (d) der ADR berührt sie nicht (der V4-Pfad bleibt, Q12). Die Rückführung `in-progress` → `next` in §4 bleibt als Grenze der Marke — **Ausgang:** entfallen (Closure, 2026-12-02): der Mechanismus ist wie entschieden gebaut, die Messung liegt bei 830 von 1800 und löst keine Rückführung aus; Fänger Q4 und Q5, dazu V6 des Verifiers rot.
- **Vorgabe ändert ein Verhalten:** ohne Angabe liest ein vorhandener Aufbau der Version `2.0` `+` als Leerzeichen; ein Client, der `+` wörtlich meint und nicht kodiert, sieht eine andere Antwort (Folge im Betrieb, `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch`, 9×, verkörpert seit welle-odata-v2). Die Folge steht im Vertrag (`SPEC-110` Nr. 18, `SPEC-173` Nr. 8 d); ins Handbuch trägt sie Liefer-Punkt 3 mit ihrer Bedingung (beim Start geschärft) — **Ausgang:** eingetreten (Closure, 2026-12-02): die Vorgabe ändert das Verhalten eines Aufbaus der Version `2.0` ohne Einstellung im Modus `mock`; die Folge steht im Vertrag und im Kapitel *Pluszeichen in der Abfrage* des Handbuchs mit Modus, Version und fehlender Einstellung als Bedingung, jede Aussage am Binary gesehen (Verifikation).
- **Kollision mit [`slice-v2-filter-funktionen-modell`](../done/slice-v2-filter-funktionen-modell.md)** (Zweig im Worktree `-wt-filter`; Planner beim Start, gelesen am Diff `main...slice-v2-filter-funktionen-modell`, Spitze `e11756c4`): kein Pfad des Blocks, kein Paket unter `src/bootstrap`, `urlparserv2` oder `tests/integration`; die Spezifikation ändert er in `SPEC-165`, `SPEC-167`, `SPEC-191`, `SPEC-196` und im ersten Absatz von `SPEC-170`, dieser Slice in `SPEC-110`, `SPEC-139`, `SPEC-162`, `SPEC-173`, `SPEC-175`. Gemeinsam ist allein die Tabelle der Historie am Ende der Spezifikation: beide hängen eine Zeile an, der zweite Merge sieht einen Konflikt an derselben Stelle, aufzulösen durch beide Zeilen in der Folge der Daten. Wer zuerst nach `main` kommt, entscheidet der erste Verifier-Pass (Übergangsregeln Nr. 5) — **Ausgang:** entfallen (Closure, 2026-12-02): `slice-v2-filter-funktionen-modell` liegt vor diesem Zweig auf `main`, und `git merge main` in den Zweig ergab keinen Konflikt, auch nicht in der Historie der Spezifikation.
- `+` als Vorzeichen einer Zahl in `$filter` (`eq +5`, Exponent `1e+3`). **Entschieden** (Architect, 2026-12-02, `SPEC-173` Nr. 8 c): die Grammatik bleibt, sie sieht das Leerzeichen; `eq +5` ist mit der Vorgabe die Zahl `5`, `1e+3` der Lauf `1e` und `literal`; wörtlich und als `%2B` gelten die bisherigen Ursachen — **Ausgang:** entfallen (Closure, 2026-12-02): die Randform ist vor dem Code entschieden, der Fänger Q10 (100 Zellen mit absoluter Erwartung) ist rot unter der Mutation „Grammatik nimmt `+5` als Zahl“, und die Probe am Binary sah `Id eq +2` und `1e+3` nach Vertrag.
- Randformen (`AGENTS.md` §3.12, §3.16). **Entschieden** (Architect, 2026-12-02): Raster und Zusatztabellen unten, jede Zelle mit Ort — **Ausgang:** entfallen (Closure, 2026-12-02): keine Zelle ohne Ort hat den Code angehalten; Reviewer und Verifier lösten das Raster auf (Review m1 bis m5b, Verifikation V1 bis V8, alle rot). Die eine Zelle, die der Implementer setzte, steht als eigener Punkt unten.
- **Beleg am Binary** (Implementer, 2026-12-02): Q13 fährt den Composition Root mit `LadeKonfiguration`, `Build` und HTTP im Testprozess (`tests/integration`), wie die übrigen Fälle des Rundlaufs V2, die die DoD als Beleg nennt; das gebaute Binary im Container fährt keinen Fall mit `+`. Ob das den Liefer-Punkt 2 („am Binary belegt“) trägt oder ein Fall in `tests/e2e` (Stufe `integration`) nötig ist, entscheidet der Verifier gegen die DoD — **Ausgang:** eingetreten (Closure, 2026-12-02): der Fänger fährt den Composition Root, nicht das Binary, und der Wortlaut der Zeile Q13 sagte mehr (Verifikation V-1; Zeile berichtigt). **Entschieden** (Verifier, vom Planner übernommen): die Probe am gebauten Binary durch Review und Verifikation belegt Liefer-Punkt 2; dazwischen liegen allein `main` und `start`, die dieselbe `LadeKonfiguration` und denselben `Build` rufen und keine Regel zu `+` tragen. Ein Fall in `tests/e2e` (Stufe `integration`) ist nicht nötig.
- **Lesart: Version falschen Typs neben gültigem `query_plus`** (Implementer, 2026-12-02; Review `2026-12-02-slice-v2-query-plus-review` F-2: vom Wortlaut gedeckt): ein Feld `odata_version` falschen Typs ist ein Verstoß der Version (`SPEC-110` Nr. 9, 17 a), die Version gilt weder als `2.0` noch als `4.0`, und ein gültiger Wert meldet nichts (Nr. 18 b); eine Zeile allein an `odata_version` (Zusatztabelle unten, Fänger `TestQueryPlusFeld`) — **Ausgang:** weiter offen (Closure, 2026-12-02): Frage Nr. 64 in [offene-entscheidungen](../observations/BEO-REPO/lesart-zu-spec-110-version-falschen-typs-neben-query-plus/observation.md), Adresse Architect (Bestätigung der Lesart, die Entscheidung bleibt bei ihm; nicht blockierend, kein Code).
- **Review F-3** (vermerkt, Review `2026-12-02-slice-v2-query-plus-review`): die Zeile Q13 nennt „am Binary“, der Fänger fährt den Composition Root im Testprozess; die Probe des Reviews am gebauten Binary sah das zugesagte Verhalten. Teil des Punkts *Beleg am Binary* oben, mit dessen Ausgang: eingetreten, entschieden.
- **Gleichwertige Mutanten** (Implementer, 2026-12-02): die Ersetzung im Namen einer Option und in der ganzen rohen Query bleiben grün (§3, *Mutationen*); sie ändern kein beobachtbares Ergebnis, weil der Vertrag für den Namen jedes Ergebnis gleich hält (`SPEC-173` Nr. 8 b) — **Ausgang:** entfallen (Closure, 2026-12-02): Review und Verifikation lasen die Begründung unabhängig und tragen sie; beide Mutanten ändern kein beobachtbares Ergebnis.

**Raster** (`AGENTS.md` §3.16; Architect, 2026-12-02). Konfiguration; Orte in `SPEC-110`, wenn nicht anders genannt.

| Operation | fehlend | leer oder nur Leerraum | unbekannt oder andere Schreibweise | Service der Version `4.0` | Version ungültig | Schlüssel und Datei zugleich | Abbruch | Wiederholung |
|---|---|---|---|---|---|---|---|---|
| Einzelschlüssel `SERVICE_QUERY_PLUS` lesen | ungesetzt; Version `2.0`: `space` (Nr. 18 a, c) | ungesetzt (Nr. 1, 18 a) | Verstoß `Wert nicht in der Aufzählung: space, literal` (Nr. 18 a) | gesetzt: `nur für Version 2.0`; ungesetzt: kein Verstoß (Nr. 18 b) | allein die Form (Nr. 18 b) | allein „zugleich mit SERVICES_FILE gesetzt“, Wert nicht gelesen (Nr. 9, 18 a) | gilt nicht: das Laden ist synchron ohne Kontext (Nr. 13) | dasselbe Ergebnis (Nr. 13) |
| Feld `query_plus` lesen | fehlend oder `null`: ungesetzt (Nr. 18 a) | ungesetzt (Nr. 9, 18 a) | wie oben; falscher Typ allein „muss eine Zeichenkette sein“ (Nr. 9) | wie oben, am Schlüssel `SERVICES_FILE[<i>].query_plus` (Nr. 18 b) | wie oben (Nr. 18 b) | wie oben (Nr. 9) | wie oben | doppelt im Objekt: der letzte Wert (Nr. 9) |
| `Build` mit Dienst von Hand | `space` an `2.0`, nichts an `4.0` (`SPEC-139` Nr. 2) | wie fehlend (`SPEC-139` Nr. 2) | `model.ErrUngueltig`, Ablage nicht geöffnet (`SPEC-139` Nr. 2) | nichtleer: `model.ErrUngueltig` (`SPEC-139` Nr. 2) | gilt nicht: die Version allein ist schon `model.ErrUngueltig` (`SPEC-139` Nr. 2) | gilt nicht: `Build` liest keine Umgebung | gilt nicht: die Prüfung liegt vor der Ablage, ohne Wartestelle (`SPEC-139` Nr. 2) | dasselbe Ergebnis (`SPEC-139` Nr. 2: Programmfehler, ohne Zustand) |
| Satz je Service bilden (Root) | gilt nicht: der wirksame Wert ist an `2.0` nie leer (Nr. 18 c, `SPEC-139` Nr. 2) | wie fehlend | gilt nicht: vorher abgewiesen | Satz wie bisher (`SPEC-175` Nr. 8) | gilt nicht: vorher abgewiesen | gilt nicht | gilt nicht: einmal beim Start, ohne Kontext (`SPEC-175` Nr. 8) | je Service ein Satz, keiner liest den Wert eines anderen (`SPEC-175` Nr. 6, 8) |

**Zusatztabelle Query lesen** (Lesart × Stelle des `+`; Orte in `SPEC-173` Nr. 8).

| Stelle des `+` | Leerzeichen | wörtlich | Ort | Fänger |
|---|---|---|---|---|
| Wert einer der sieben Optionen im Umfang | wie `%20` | wie `%2B` | a, b | Q6, Q7 |
| Wert eines Namens ohne `$` oder eines Alias (`Sonstige`) | wie `%20` | wie `%2B` | b | Q6, Q7 |
| neben `%2B` oder `%2b` | das Escape bleibt `+` | `+` | a | Q8 |
| neben `%20` | zwei Leerzeichen | Leerzeichen und `+` | a | Q6, Q7 |
| Name einer Option | `option_name` | `option_name` | b | Q9 |
| Wert einer Option außerhalb des Umfangs | `option` (nicht gelesen) | `option` | b, Nr. 4 | Q9 |
| Pfad, Schlüssel in Klammern | bleibt `+` | bleibt `+` | b, `SPEC-161` Nr. 2 | Q9 |
| Zeichenkette in `$filter` (`'a+b'`) | Inhalt `a b` | Inhalt `a+b` | c | Q10 |
| Vorzeichen `eq +5`, Exponent `1e+3`, Anfang oder Ende des Werts | Zahl `5`; `literal`; `wert` | `literal`; `literal_typ`; wie `%2B` (Nr. 5) | c | Q10 |
| Versatz `datetime'…+01:00'`, `allpages+`, `application/atom+xml`, `%+1` | `literal`, `wert`, `format`, `kodierung` | dieselben | c | Q10 |
| Text an `LeseFilter` unmittelbar | gilt nicht: keine Lesart | `+` | b | Q11 |
| Abbruch | gilt nicht: `ParseURL` hat keinen Kontext (`SPEC-160` Nr. 1) | ebenso | — | — |
| Wiederholung einer Option | `option_doppelt` wie bisher (`SPEC-162` Nr. 3) | ebenso | — | vorhandene Fälle in `query_test.go` |

**Zusatztabelle Version, Modus und Paare von Verstößen am selben Schlüssel.**

| Zusatz | Entscheidung | Fänger |
|---|---|---|
| Leser der Version `4.0` | unverändert (`SPEC-162` Nr. 2) | Q12, Q13 |
| Modus `mock` | die Lesart wirkt (`SPEC-110` Nr. 18 c) | Q5, Q13 |
| Modi `record`, `replay`, Import | ohne Wirkung (`SPEC-110` Nr. 18 c) | N2 |
| Modus `hybrid` | startet mit einem Service der Version `2.0` nicht (`SPEC-110` Nr. 17 b) | vorhandener Fall in `konfig_version_test.go` |
| mehrere Services | je Service sein Satz (`SPEC-175` Nr. 6, 8) | Q5, Q13 |
| ungültiger Wert und Version `4.0` | allein die Form (`SPEC-110` Nr. 18 b) | Q1 |
| falscher Typ und Version `4.0` | allein „muss eine Zeichenkette sein“ (Nr. 9) | Q2 |
| Doppelkonfiguration und fremder Wert oder Version `4.0` | allein „zugleich mit SERVICES_FILE gesetzt“ (Nr. 9, 18 a) | Q3 |
| gültiger Wert und Version ungültig | kein Grund am Wert (Nr. 18 b) | Q1 |
| gültiger Wert und Feld `odata_version` falschen Typs (Implementer, 2026-12-02: der falsche Typ ist ein Verstoß der Version nach Nr. 17 a, die Version gilt dann weder als `2.0` noch als `4.0`) | allein „muss eine Zeichenkette sein“ an `odata_version`, kein Grund am Wert (Nr. 9, 17 a, 18 b) | Q2 |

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

**Closure** (Planner, 2026-12-02, Zweig `slice-v2-query-plus`; geprüfter Code-Stand `7505d41d`, danach allein Plan, Register und Berichte; `main` `5e0171b3` ist enthalten, der Merge verlief ohne Konflikt, auch in der Historie der Spezifikation und in der Roadmap). Geliefert (`LH-FA-17`, `LH-FA-08`, `LH-RB-01`): Einzelschlüssel `SERVICE_QUERY_PLUS` und Feld `query_plus` mit den Werten `space` (Vorgabe an `2.0`) und `literal`, ein fremder Wert und die Einstellung an `4.0` als `ODR-E2001` (kein neuer Code, ein Grund je Schlüssel, ohne den Wert); `+` in den Werten der Optionen des Lesers der Query V2 nach der Einstellung (Option `urlparserv2.WithPlusLeerzeichen`), Pfad, Name, `%2B` und Version `4.0` unberührt; der Satz je Service im Composition Root aus Version und Einstellungen (`SPEC-175` Nr. 8), die Prüfung in `Build` (`SPEC-139` Nr. 2); im Handbuch die Zeilen der Konfiguration und das Kapitel *Pluszeichen in der Abfrage* mit der Folge im Betrieb. Übernommen: Nr. 45 der [offenen Entscheidungen](../README.md#frühere-liste-offener-entscheidungen).

**Prüfrunden** (je einmal): Review `2026-12-02-slice-v2-query-plus-review` (kein HIGH, kein MEDIUM, 1 LOW, 2 INFO; F-1 in der Fix-Runde `ab2180cb` geschlossen, F-2 als Nr. 64 an den Architect, F-3 an den Verifier). Verifikation `2026-12-02-slice-v2-query-plus-verifikation` auf `7505d41d`: konform, kein HIGH, kein MEDIUM, 2 INFO, neun eigene Mutationen (V1 bis V8, V5b) rot, Probe am gebauten Binary deckt sich mit Vertrag und Handbuch. V-1 und V-2 setzt diese Closure: Q13 im Wortlaut berichtigt („im Testprozess über den Composition Root“), `src/bootstrap/export_test.go` in den Block der Größenmarke aufgenommen (Marke unverändert: sie hängt an den Zeilen der Tabelle, nicht an der Zahl der Pfade).

**Gates:** `make gates` grün auf `7505d41d` (Stempel; `test` und `race` frisch, `src/bootstrap` 365,8 s unter dem Detektor, `urlparserv2` 7,7 s, `tests/integration` 139,1 s; Verifikation, Abschnitt *Eigene Läufe*). Für die Closure gefahren: `make groessenmarke` (unter der Sperre), `make docs-check`, `make zeichen-check`. Nicht gefahren: `make gates` auf dem zweiten Merge von `main` (Lastenheft, Release-Dokument, Roadmap, `SPEC-122`, Plan eines anderen Slice; kein Pfad des Blocks, kein Code) und auf den Commits der Closure, ein Lauf der CI.

**Größe** (`SPEC-128` Nr. 9), Ende, `make groessenmarke` (selbst gefahren unter der Sperre, Exit 0, auf dem Stand nach dem Merge von `main`): `Messpunkt slice-v2-query-plus.md: zeilen=15 nebenlaeufig=0 fakes=0 produktcode=75 schaetzung=1275 marke=1800 messung=830` und `groessenmarke slice-v2-query-plus.md: ok, Messung 830 von Marke 1800`. Von Hand: Produktcode 107 (erwartet 75), Tests 723 (Summe aus Einfügungen und Löschungen von `git diff --numstat 4577a4eb..HEAD` über die zwölf Pfade des Blocks, mit `export_test.go`; 830). Auslastung 830 ÷ 1800 = 0,46, Ende ÷ *S* 830 ÷ 1275 = 0,65: weder über 1,00 noch unter 0,45, **keine Meldung** an den Architect, keine Überschreitung (Nr. 5 d). Ohne `export_test.go` (10 Zeilen) stünde die Messung bei 820.

**Lerneintrag** (`modul-05-planning-harness.md` §Closure- und Lerneintrag-Regeln; keine Regel ist verkörpert, darum kein Anker):

- Benannte Spec-Lücke: die Lesart eines Feldes `odata_version` falschen Typs neben einem gültigen `query_plus` (`SPEC-110` Nr. 9, 17 a, 18 b; `LH-FA-17`) trägt der Wortlaut, das Raster des Architect führte die Zelle nicht; der Implementer setzte sie und nannte sie in §6. Die Bestätigung steht als Nr. 64 bei den [offenen Entscheidungen](../observations/BEO-REPO/lesart-zu-spec-110-version-falschen-typs-neben-query-plus/observation.md), Adresse Architect.
- Gezählt, nicht verkörpert (die Regeln stehen): ein Satz im Handbuch breiter als die Bedingung im Code (F-1, jetzt 4×, `BEO-REPO/handbuch-satz-breiter-als-das-verhalten`, vom Review gefunden); eine Zeile des Plans nennt „am Binary“, der Fänger fährt den Composition Root im Testprozess (V-1; hier hatte der Implementer die Lücke selbst in §6 genannt, und der Verifier entschied sie gegen die DoD: der Beleg am Binary braucht eine Probe, keinen dauerhaften Fall in `tests/e2e`). Dasselbe Schema der Einstellung je Dienst (Option des Konstruktors, Satz je Service im Root, Prüfung je Version) tragen `slice-v2-datetimeoffset` und `slice-v2-paging` ohne neuen Mechanismus.
- Gezählt, an keiner Schwelle neu: die Nullprobe des Mutationslaufs reißt am Paket `src/bootstrap` (`BEO-REPO/nullprobe-grenze-unter-der-paketlaufzeit`, Ausgang *geplant* in `slice-mutationslauf-modulwurzel`); alle drei Rollen fuhren eigene Treiber.

**Register:** je eine Datei `evidence/slice-v2-query-plus.md` in `BEO-REPO/handbuch-satz-breiter-als-das-verhalten` (F-1; verkörpert), `BEO-REPO/kommentar-nennt-mehr-elemente-als-der-test-prueft` (V-1; verkörpert), `BEO-REPO/randform-erst-im-review-entschieden` (F-2; verkörpert) und `BEO-REPO/nullprobe-grenze-unter-der-paketlaufzeit` (geplant). Kein neues Verzeichnis, kein Eintrag erreicht neu die Schwelle. Die Einträge des Sichtungs-Schritts (§8) traten nicht auf: `fehlertext-nennt-ort-und-wert-ohne-faenger` (Q1 byte-gleich, Reviewer und Verifier ohne Befund), `tabelle-nennt-test-der-nicht-existiert` (jeder genannte Test liegt), `regel-in-zwei-adaptern-ohne-sensor` (Lesart allein in `urlparserv2`, Q12), `auswahl-statt-menge-der-konfiguration` (Q1 als Schleife über Wert, Ort, Version), `fehlerzweig-eines-konstruktors-im-root-ohne-lauf` (Q4 löst die Prüfung in `Build` aus).

**Risiko-Ausgänge** (§6): eingetreten: Vorgabe ändert ein Verhalten (Folge im Vertrag und im Handbuch), Beleg am Binary mit F-3 (Wortlaut von Q13 berichtigt, Probe trägt). Entfallen: Mechanismus der Einstellung je Dienst (Marke bei 830 von 1800), Kollision mit `slice-v2-filter-funktionen-modell`, `+` als Vorzeichen, Randformen, gleichwertige Mutanten. Weiter offen: die Lesart zur Version falschen Typs (Nr. 64, Adresse Architect).

**Sendung** (`AGENTS.md` §3.13): [`slice-v2-filter-funktionen`](../done/slice-v2-filter-funktionen.md) führt die Bedingung *query-plus in `done/`* schon in §4 und §6 (Start, Kollision); mit dieser Closure ist sie erfüllt, sobald der Zweig auf `main` liegt. [`slice-v2-datetimeoffset`](../in-progress/slice-v2-datetimeoffset.md) und [`slice-v2-paging`](../in-progress/slice-v2-paging.md) legen keinen Mechanismus der Einstellung je Dienst mehr an (Absatz *Marke und Schnitt* dort nachgezogen); kein Ausschluss dort trifft das, beide liegen in `open/`.

**Paarungen:** Anker: kein Feld `liegt in`, nichts zu paaren. Folge-Slice: [`slice-v2-filter-funktionen`](../done/slice-v2-filter-funktionen.md), [`slice-v2-datetimeoffset`](../in-progress/slice-v2-datetimeoffset.md) und [`slice-v2-paging`](../in-progress/slice-v2-paging.md) bestehen. Register: jede genannte Kennung besteht als Verzeichnis mit nicht leerem `evidence/`.

**Welle:** [welle-odata-v2-iam](../welle-odata-v2-iam.md) §2 trägt, dass die Bedingung von `slice-v2-filter-funktionen` aus `slice-v2-query-plus` erfüllt ist, und §5, wer den Mechanismus der Einstellung je Dienst angelegt hat; die Roadmap führt den Slice nicht mehr unter *In Arbeit*.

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

**Vorgelagert — offene Beobachtungen sichten:** Register beim Start nachgezogen (Planner, 2026-12-02, `main` `4577a4eb`). `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (9×) ist verkörpert (`seit welle-odata-v2`) und wirkt über Liefer-Punkt 3 (Bedingung geschärft), nicht als Risiko. Offen und Risiko dieses Slice: `BEO-REPO/fehlertext-nennt-ort-und-wert-ohne-faenger` (2×) für die Gründe von `ODR-E2001` (Fänger Q1 bis Q3, Zeile byte-gleich); `BEO-REPO/tabelle-nennt-test-der-nicht-existiert` (2×): die Tabelle nennt Dateien, die liegen, außer `plus_test.go`, die der Slice anlegt, und `TestV2NebenV4` liegt — der Reviewer hält die Spalte *Fänger* gegen den Quelltext; `BEO-REPO/regel-in-zwei-adaptern-ohne-sensor` (2×): die Lesart steht allein in `urlparserv2`, `urlparser` behält `+` (Q12), keine zweite Kopie; `BEO-REPO/auswahl-statt-menge-der-konfiguration` (1×) für den Fänger über Werte, Orte und Versionen (Q1, Schleife); `BEO-REPO/fehlerzweig-eines-konstruktors-im-root-ohne-lauf` (1×) für die Prüfung in `Build` (Q4 löst sie aus). An der Schwelle offen und ohne Sub-Area dieses Slice: `BEO-REPO/schwerer-lauf-ohne-die-sperre` (3×; jeder schwere Lauf unter `flock`, Übergangsregeln Nr. 1). Kein offener Eintrag verlangt vor diesem Slice einen eigenen Slice, keiner erreicht durch ihn 3×.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
