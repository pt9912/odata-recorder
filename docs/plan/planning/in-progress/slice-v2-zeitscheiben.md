# Slice slice-v2-zeitscheiben: `fromDate`, `toDate` und `asOfDate` an zeitlich gestaffelten Entitäten der Version 2.0

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese Datei liegt (`open/`, `next/`, `in-progress/`, `done/`); er wechselt nur durch `git mv`, siehe Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.

**Welle:** [welle-odata-v2-iam](../welle-odata-v2-iam.md), Bedarf-Schritt 3 (Lösung zu W5 für diese drei Namen).

**Bezug:** [LH-FA-17](../../../../spec/lastenheft.md#lh-fa-17--weitere-odata-versionen-kann) Zusage e, `LH-QA-02`, `LH-QA-05`, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-178` (Zeitscheiben: Leser, gestaffelt, Wirkung, heute) · `SPEC-173` Nr. 11 (Namen, Einhängestelle `WithZeit()`) · `SPEC-174` Nr. 3 (`option` vom Mock) · `SPEC-170` Nr. 2, 3 · `SPEC-114` Nr. 1 bis 5 (Clock) · `SPEC-139` Nr. 2 und 3 (Zeitzone, Root-Uhr) · `SPEC-195` Nr. 1, 3, 11 und 12, `SPEC-196` Nr. 2 bis 7 · `SPEC-191` Nr. 1 und 2 (Filterstufe) · `SPEC-177` Nr. 4 bis 6 (Seitenausführung) · `LH-FA-17.a`.

**Verantwortlich:** pt9912 (Zweig slice-v2-zeitscheiben)

**Autor:** pt9912 (Architect-Lauf, Bedarf von open-iam). **Datum:** 2026-12-03.

---

## 1. Ziel und Abgrenzung

**Ziel:** Eine Abfrage an eine zeitlich gestaffelte Entität eines V2-Dienstes im Modus `mock` liefert ohne Angabe allein den heute geltenden Stand, mit `fromDate` und `toDate` jede Zeitscheibe, die den Zeitraum schneidet, mit `asOfDate` den Stand des Tages (`LH-FA-17` Zusage e). Die wirksamen, auch geerbten Properties `startDate` und `endDate` sind `Edm.Date` oder `Edm.DateTimeOffset` mit `VersatzErhalten` falsch (`SPEC-178` Nr. 2). Der Kalendertag eines gespeicherten Zeitpunkts ist sein UTC-Tag. Die gemeinsame Root-Uhr und der einmal gebundene Prozessort bestimmen *heute* nur für eine frisch gebildete Collection oder Anzahl ohne Zeitoption. Offset und Cursor ermitteln das Fenster je Seite, eine gehaltene Snapshot-Folge behält ihr bereits gewähltes Fenster.

**Nimmt an** von [`slice-v2-paging-modi`](../done/slice-v2-paging-modi.md) (§6 dort): Die zulässig angenommene gehaltene Folgeseite bewahrt nach `SPEC-177` Nr. 6 und `SPEC-178` Nr. 4 ihr bereits gewähltes Zeitfenster; ihre Annahme und die vorhandene Portreihenfolge bleiben wirksam. Z13/Z20/Z21 prüfen die frischen Offset-/Cursor-Wege und die gehaltene Snapshot-Seite einschließlich der ausbleibenden S31-/Coverage-/Entity-Aufrufe auf der Folgeseite.

**Nimmt an** von [`slice-v2-paging-cursor`](../done/slice-v2-paging-cursor.md) (§6 dort): Auf frischen Cursor-Seiten wird das Zeitfenster vor der Schlüsselposition gebildet. Z13/Z20/Z21 führen die gelieferte Position, Tokenbindung und den F1-Fehlerpfad weiter (`SPEC-177` Nr. 5/7, `SPEC-178` Nr. 3–5).

**Bedarf** (Beleg, `/Development/open-iam/spec/specification.md`): SPEC-505 Nr. 6 („jede Abfrage zeitlich gestaffelter Entitäten nennt `fromDate` (heute in der Zeitzone der Installation) und `toDate=9999-12-31`; ohne Angabe lieferte die Schnittstelle allein den heutigen Stand“; zweite Abfrage allein mit `toDate`; „bei mehreren Änderungen an einem Tag der mit der höchsten `seqNumber`“), SF-E2E-001, SF-E2E-003 („Zukunfts- und Vergangenheitssätze“).

**Entscheidungen des Architect** (vom Bedarf getragen): *Zeitlich gestaffelt* heißt: die Metadaten der Entität führen die Properties `startDate` und `endDate` (SF-Konvention; andere Entitäten ignorieren die drei Optionen nicht, sie weisen sie als Kompatibilitätsfehler ab). Gültig an einem Tag D ist eine Zeitscheibe mit `startDate` ≤ D ≤ `endDate`, beide Grenzen eingeschlossen. `startDate=null` bedeutet von jeher, `endDate=null` offen; `9999-12-31` ist der gewöhnliche obere Kalendertag. Ohne Option gilt D = heute nach der Uhr des Mock und der gebundenen Prozesszone; `asOfDate=D` ersetzt D; `fromDate=F` und `toDate=T` liefern jede Zeitscheibe, die [F, T] schneidet; `fromDate` allein: T = F; `toDate=T` allein umfasst jede Scheibe mit Starttag ≤ T unabhängig vom Ende (F1, Entscheidung des Owners, `SPEC-178` Nr. 3). Beide Zeitwerte müssen auch ohne Zeitoption in jeder nicht gelöschten Entity beobachtet sein, bevor das Fenster eine Entity aussondert. Die übrige Query und die Zählung verwenden das danach gebildete Fenster. Format der Werte: `YYYY-MM-DD`; andere Form ist ein Fehler. Die Reihenfolge bestimmt der Client mit `$orderby` (`startDate`, `seqNumber`) oder, wie der Bedarf, selbst.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- `recordStatus`, `versionId`, `filterParentDate` — der Bedarf nennt sie nicht; bleiben Kompatibilitätsfehler ([`slice-v2-fremdoptionen`](../next/slice-v2-fremdoptionen.md)).
- Schreiben von Zeitscheiben (Nachbarscheiben, Enddaten berechnen) — Out-of-Scope von [welle-odata-v2-schreiben](../welle-odata-v2-schreiben.md) (S2).
- `$expand` mit Zeitoptionen — Folge von `$expand` für V2.
- Dienste der Version `4.0` — unverändert.

## 2. Definition of Done

- [ ] Leser und Mock werten die drei Optionen nach dem Vertrag aus; ungültige Werte und Optionen an einer nicht gestaffelten Entität sind Fehler (§6).
- [ ] Am Binary belegt (Referenzdienst V2 mit vergangener, heutiger, künftiger Zeitscheibe und zwei Änderungen an einem Tag); Kapitel zu V2 im Handbuch, Kataloge.
- [ ] `make gates` grün; Review, Closure-Notiz, Register, Ausgänge in §6.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/adapters/driven/odata/urlparserv2` | update | Optionen lesen, Datumsform prüfen |
| `src/hexagon/model` | update | Datum, Zeitoptionen und Auswertung des zeitlichen Fensters. |
| `src/hexagon/services/mock` | update | Auswahl nach Gültigkeit, Maske, Fehlerfolge, Uhr und Paging-Zusammenspiel. |
| `src/bootstrap` | update | Fähigkeit und `WithZeit()` für V2-Mock, eine bestehende Root-Uhr, einmal gebundene Zeitzone aus `SPEC-139` Nr. 2 und 3. Direkte Konstruktor-/Build-Fänger und Quelltext-Fänger für die enge Ausnahme nachziehen. |
| Referenzdienst V2, Handbuch, Kataloge | update | Beleg, Kapitel |

**Zusage · Fänger** (`AGENTS.md` §3.15):

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| Z1 | Ohne Option nur heutige Scheibe | Test mit drei Scheiben; Mutation „alle Scheiben“ | Alle Scheiben oder den Tag ohne Option auslassen. | andere |
| Z2 | `fromDate`/`toDate`: Schnitt, beide Grenzen eingeschlossen (Tag = `startDate`, Tag = `endDate`, einen Tag davor/danach) | Test je Grenze und Seite | Eine der Schnittgrenzen strikt machen. | andere |
| Z3 | `asOfDate` unterscheidet sich vom Ergebnis ohne Option (Happy e) | Test mit vergangenem Datum | asOfDate wie fehlende Option behandeln. | andere |
| Z4 | Zwei Änderungen an einem Tag erscheinen beide mit `seqNumber` | Test, Reihenfolge nach `$orderby` | Nur höchste seqNumber behalten oder Reihenfolge ändern. | andere |
| Z5 | Option an nicht gestaffelter Entität, ungültiges Datum oder leerer Wert: Fehler (`SPEC-178` Nr. 1 und 3). Andere gültige Schreibweise ohne `$` bleibt mit allein `WithZeit()` in `Sonstige` (`SPEC-173` Nr. 11); unbekannter Name mit `$` ist `option_name`. | Je Form und Name, beide Einhängungszustände; für beide Metadaten-Properties direkte/geerbte, fehlende und fremde Typen, `VersatzErhalten`. Mutation „Property-Typ oder Leser-Schalter ignorieren“. | WithZeit-Schalter, Wertgrammatik oder eine Typprüfung auslassen. | andere |
| Z6 | Version `4.0` unverändert | Test an V4 | Zeitfenster an V4 oder anderem Modus einschalten. | andere |
| Z7 | `toDate` allein liefert jede Scheibe mit Starttag ≤ T unabhängig vom Ende (`SPEC-178` Nr. 3, F1) | Test: Start vor/an/nach T, vergangene, heutige, künftige Scheiben und `startDate=null`; Mutation „`toDate` allein wie `fromDate`=T“ | toDate allein wie fromDate=T behandeln oder Endtag berücksichtigen. | andere |
| Z8 | Gültigkeit je Grenze: Tag gleich `startDate` und gleich `endDate` ist gültig, davor und danach nicht, `null` ist offen (`SPEC-178` Nr. 2) | Test Schleife über Grenzen und beide Seiten; Mutation „`<` statt `<=` bei `endDate`“ | Eine inklusive oder Nullgrenze falsch auslegen. | andere |
| Z9 | Der Tag eines Zeitpunkts ist der in UTC (`2026-12-03T23:30:00Z` und `…T00:30:00Z`) (`SPEC-178` Nr. 2) | Test beider Zeitpunkte um Mitternacht; Mutation „Tag in Ortszeit“ | Gespeicherten Tag in Ortszeit bilden. | andere |
| Z10 | *heute* nach der Uhr und der Zone des Mock (`SPEC-178` Nr. 4) | Fake-Uhr und zwei definierte Orte auf beiden Seiten des UTC-/Orts-Tageswechsels; mehrere Entities in einem Aufruf, genau eine Uhrablesung. Mutation „UTC als heute“, „Uhr je Entity“. | UTC als heute oder Uhr je Entity verwenden. | andere |
| Z11 | Root-Zeitzone und Uhrbindung (`SPEC-139` Nr. 2 und 3; `SPEC-178` Nr. 4) | Direkter Build mit nil/gesetztem Ort, gemischte Dienste und alle Modi, dieselbe Uhrinstanz am Mock; Prozessläufe mit fehlendem/leeren `TZ`, UTC, gültiger abweichender Zone und nicht auflösbarer Zone. Mutation „Prozesszone bei ungesetztem TZ“, „Uhr aus zweiter Instanz“, „Version 4 aktiviert“. | Falsche Root-Uhr/Zone, andere Modi aktivieren. | andere |
| Z12 | Direkte Mock-Konfig und Uhr-Randformen (`SPEC-178` Nr. 4) | New mit aktiver/inaktiver Fähigkeit und nil/vorhandener Uhr, nil/gesetztem Ort. S31 nur nach erfolgreichen Vorstufen, keine Uhr bei jeder expliziten Zeitoption und ausgenommenen Ressource; fehlerhafte Nullzeit und UTC-/Lokaljahresgrenzen liefern `ODR-E9001`. Mutation je Aufrufbedingung, fehlende Nil-Prüfung, ungültigen Tag ersetzen. | Eine Aufrufbedingung/Nil-Prüfung auslassen oder ungültigen Tag ersetzen. | andere |
| Z13 | Paging × gewähltes Zeitfenster (`SPEC-177` Nr. 4 bis 6; `SPEC-178` Nr. 4) | Je Modus und expliziter/nicht expliziter Zeitoption erste und Folgeseite, Fake-Uhr über Tageswechsel. Offset/Cursor ermitteln ohne Option neu, Snapshot übernimmt gehaltene Seite, Uhr und Coverage/Entity-Aufrufzähler bleiben bei Folgesnapshot unverändert. Mutationen „Snapshot neu filtern“, „Offset/Cursor altes Heute“. | Snapshot neu filtern oder Offset/Cursor altes Heute geben. | andere |
| Z14 | Die Verträglichkeitsregeln des Lesers (Nr. 1: `asOfDate` mit den anderen, `fromDate` nach `toDate`) lösen je Paar aus | Test je Paar, in beiden Reihenfolgen im Text | Je Paar eine Textfolge akzeptieren oder falschen Fehlerort setzen. | andere |
| Z15 | Eine Option an Set ohne Staffelung, an Einzel-Entity, mit `$expand` ist `ODR-E6006`, ohne dass Entities gelesen werden (`SPEC-178` Nr. 3) | Test mit Fake-Port, der jede Operation zählt (keine Lesung) | Eine Zeitoption/Ressource akzeptieren oder nach Coverage prüfen. | andere |
| Z16 | Fenster und `$filter` gelten zugleich; `__count` und `/$count` zählen dasselbe (`SPEC-178` Nr. 3) | Test: gleiche Menge je Weg | Eine Filterstufe bei einem der beiden Count-Wege auslassen. | andere |
| Z17 | Maske: nicht beobachtetes `startDate` oder `endDate` ist `ODR-E6003`, auch ohne Option (`SPEC-178` Nr. 3) | Test je Property, jeder Zustand (nicht in Maske, nicht im Eintrag, Marker, null, konkreter Wert) und Position im Set, auch bei außerhalb des Fensters/Filters liegender Entity; leere Menge und Tombstones je Coverage. Mutation „erst nach zeitlichem Aussortieren prüfen“. | Maske erst nach Aussortieren prüfen oder eine Property auslassen. | andere |
| Z18 | Kanonische Zeitwerte, gültige Nullgrenzen und Fehlerfolge (`SPEC-178` Nr. 2, 3, 5) | Je erlaubtem Typ, Property und Grenze, gespeicherte fehlerhafte Zeit ergibt `ODR-E9001` vor S31; andere Fehlerpaare aus §6. Mutation „ungültige gespeicherte Zeit als offen deuten“. | Ungültige gespeicherte Zeit als offen deuten. | andere |
| Z19 | Die drei Zeitnamen haben die Datum-/Dekodier-/Duplikatregeln nach SPEC-178 Nr. 1 und SPEC-173 Nr. 11; AST/Sonstige je Einhängung. | Name × Wertklasse (fehlend, leer, ohne Gleichheitszeichen, Prozentform, Grenzjahr/-monat/-tag, Schaltjahr, Zeit/Zone, Leerraum), gültig/ungültig; beide Einhängungen. | Eine Grammatik-/Dekodierregel lösen oder Gutfall als Sonstige liefern. | andere |
| Z20 | Rangfolge, Kontext und Aufrufstellen bleiben je Ressource und Fehlerklasse nach SPEC-178 Nr. 3–5 und SPEC-195/196. | Jedes §6-Rangpaar und Portstelle × Fehlerklasse/ctx; Count/Collection/Einzel/Metadaten und GET/HEAD; S31 und Nicht-Aufrufe zählen. | Je Paar späteren Fehler zuerst liefern, Kontext ersetzen, späteren Port rufen. | andere |
| Z21 | Wiederholung bei gleichem Tag/Bestand, Snapshot hält den gewählten Tag; SPEC-178 Nr. 6. | Alle Fensterformen, explizit/implizit, Fake-Uhr gleicher Tag bzw. Tageswechsel, beide frischen Modi und gehaltene Folge; Vergleich Entity-Folge/Count/Kopf. | Datum/Ergebnis global merken, gehaltenen Snapshot neu lesen oder Uhr außerhalb des Fensters lesen. | andere |

## 4. Trigger

**Start:** [welle-odata-v2](../done/welle-odata-v2.md) und [`slice-metadata-xml-typen`](../done/slice-metadata-xml-typen.md) in `done/`, [`slice-v2-paging-modi`](../done/slice-v2-paging-modi.md) und [`slice-v2-datetimeoffset`](../done/slice-v2-datetimeoffset.md) liegen auf `main` in `done/`; Vertrag entschieden. Die gemeinsamen Parser-, Mock-Ausführungs- und Bootstrap-Dateien werden nach den Paging-Modi integriert. Läuft nicht zugleich mit [`slice-v2-fremdoptionen`](../next/slice-v2-fremdoptionen.md) (derselbe Leser). **Marke:** setzt der Planner nach `SPEC-128` Nr. 1 vor Code auf der tatsächlichen Startbasis. Der vollständige B2-Anker trägt die Cursor- und Snapshot-Lieferung.

~~~groessenmarke
basis: caeaa3f861a80dd9a439b235a015d3fafb18c6b7
pfad: src/adapters/driven/odata/urlparserv2/parser.go
pfad: src/adapters/driven/odata/urlparserv2/query.go
pfad: src/adapters/driven/odata/urlparserv2/zeitoptionen.go
pfad: src/adapters/driven/odata/urlparserv2/zeitoptionen_test.go
pfad: src/adapters/driven/odata/urlparserv2/query_test.go
pfad: src/hexagon/model/url_ast.go
pfad: src/hexagon/model/abfrage.go
pfad: src/hexagon/model/zeitfenster.go
pfad: src/hexagon/model/zeitfenster_test.go
pfad: src/hexagon/ports/outbound/codec_satz.go
pfad: src/hexagon/services/mock/mock.go
pfad: src/hexagon/services/mock/lesen.go
pfad: src/hexagon/services/mock/blaettern.go
pfad: src/hexagon/services/mock/zeitfenster.go
pfad: src/hexagon/services/mock/zeitfenster_test.go
pfad: src/hexagon/services/mock/fakes_test.go
pfad: src/hexagon/services/mock/zustand_test.go
pfad: src/hexagon/services/mock/lesen_pflichten_test.go
pfad: src/bootstrap/konfig.go
pfad: src/bootstrap/start.go
pfad: src/bootstrap/wurzel.go
pfad: src/bootstrap/version.go
pfad: src/bootstrap/start_test.go
pfad: src/bootstrap/wurzel_test.go
pfad: src/bootstrap/version_wahl_test.go
pfad: src/bootstrap/v2_ursache_test.go
pfad: tests/integration/v2_rundlauf_test.go
pfad: tests/e2e/stufe_v2_zeitscheiben_test.go
produktcode: 400
fakes: 0
schaetzung: 2080
marke: 2900
~~~

Die Größenmarke misst Einfügungen und Löschungen aus `git diff --numstat <Basis>..<letzter Commit des Slice>` über die Blockpfade, Tests eingeschlossen. Vorab gerechnet: 21 Zeilen andere, 0 nebenläufig, 400 Produktcodezeilen (Parser/AST 100, Zeitfenster/Modell 130, Mock 100, Root 70), bestehende Clock-/Port-Fakes. Schätzung 2080, Marke 2900. Die Typisierung, Zeitfenster-Ausführung und Uhrbindung bilden einen gemeinsamen Lieferwert. Startbasis nach B2, gemeinsame Parser- und Mock-Pfade seriell.

**Rückführungen:** `in-progress` → `next` bei einer Schnittfrage nach `SPEC-128` Nr. 1 auf der Startbasis; `in-progress` → `open` bei einer Randform ohne Vertragsort.

## 5. Closure-Trigger

DoD vollständig, Review und Verifikation ohne offenes HIGH oder MEDIUM, `make gates` grün, Closure-Notiz mit Lerneintrag in §7.

## 6. Risiken und offene Punkte

- **F1, `toDate` allein** — **Ausgang:** entschieden (Owner, 2026-12-03, `SPEC-178` Nr. 3): jede Zeitscheibe mit Starttag ≤ T unabhängig vom Ende. Das umfasst auch vergangene Scheiben und trägt die zweite Abfrage mit `toDate=9999-12-31`.
- Zeitzone — **Ausgang:** entschieden (`SPEC-178` Nr. 4, `SPEC-139` Nr. 2/3). *Heute* folgt der einmal bei Start gebundenen Prozesszone bzw. UTC, der gespeicherte Zeitwert dem UTC-Kalendertag. Direktes Build erhält den typisierten Ort. Der Uhr-Port ist die vorhandene eine Root-Uhr; neue Fähigkeit pro Dienst und Aufrufstelle S31 nach Datenprüfung. Keine Uhrablesung bei gehaltenen Folgeseiten, ausdrücklichen Zeitoptionen oder sonst ausgeschlossener Ressource.

**Vertrag:** `SPEC-178` (Leser Nr. 1, gestaffelt Nr. 2, Wirkung Nr. 3, heute Nr. 4) und `SPEC-173` Nr. 11 (Namen, Einhängestelle `WithZeit()`), der Architect hat ihn vor dem Start geschrieben. **Ressourcen- und Fehlerentscheidungen** (Architect, `SPEC-178` Nr. 3 bis 5): (1) die Einzel-Entity weist jede der drei Optionen als `option` ab, statt „wie Collection“ zu filtern: der Schlüssel einer Zeitscheibe nennt `startDate`, ein Fenster darüber ist ohne Sinn und ein Filter machte `GET Entity(...)` einer vergangenen Zeitscheibe zu `404`; ohne Option liest sie die genannte Zeitscheibe; (2) Typ der Properties: `Edm.DateTimeOffset` (in V2 `Edm.DateTime`) oder `Edm.Date`, Tag in UTC; `null` ist offen; (3) `fromDate` nach `toDate` und `asOfDate` mit einer der beiden sind `wert` (`400`), nicht `option`.

**Raster Operation × Argumentart** (`AGENTS.md` §3.16; Ort je Zeile in der Spalte *Ort*, Entscheidung in §1 und im Vertrag; Fänger: ein Test je Zelle, Mutation je Zeile):

| Argumentart | `fromDate` | `toDate` | `asOfDate` | Ort | Fänger |
|---|---|---|---|---|---|
| Alle drei Zeitoptionen fehlen (gestaffelte Collection/Anzahl) | heute | heute | heute | `SPEC-178` Nr. 3 und 4 | Z1,Z10,Z19 |
| Nur jeweils diese Option gesetzt | [F,F] | Starttag ≤ T unabhängig vom Ende | gültig an D | `SPEC-178` Nr. 3 | Z2,Z3,Z7 |
| `fromDate` und `toDate` gesetzt | Schnitt [F,T] | Schnitt [F,T] | gilt nicht, kein `asOfDate` | `SPEC-178` Nr. 3 | Z2,Z14 |
| leer (`fromDate=`) | `wert` (`400`) | `wert` | `wert` | `SPEC-178` Nr. 1 | Z19 |
| `9999-12-31` | gültig, Zukunft | gültig, offen | gültig | `SPEC-178` Nr. 1, 2 | Z19,Z8 |
| `0001-01-01` und `0000-01-01`, `10000-01-01` | gültig / `wert` / `wert` | dito | dito | `SPEC-178` Nr. 1 | Z19 |
| Datum vor `startDate` aller Scheiben | leeres Ergebnis, gültig | leeres Ergebnis | leeres Ergebnis | `SPEC-178` Nr. 3 | Z2,Z7,Z8 |
| Tag F gleich `endDate` einer Scheibe / einen Tag danach; Tag T gleich `startDate` / einen Tag davor; Tag D gleich `startDate`, gleich `endDate`, einen Tag davor, einen Tag danach | F: schneidet / schneidet nicht | T: trifft / trifft nicht | D: gültig / gültig / nicht / nicht | `SPEC-178` Nr. 2 | Z2,Z8 |
| `endDate=null` / `startDate=null` | Ende offen / Start von jeher | Ende offen / Start von jeher | Ende offen / Start von jeher | `SPEC-178` Nr. 2 | Z8,Z18 |
| ungültige Form / unmögliches Datum (`2026-02-30`, `2025-02-29`, `2026-1-1`, mit Uhrzeit) | `wert` | `wert` | `wert` | `SPEC-178` Nr. 1 | Z19 |
| `fromDate` > `toDate` (gleiche Tage sind gültig) | `wert` | `wert` | – | `SPEC-178` Nr. 1 | Z14,Z19 |
| `asOfDate` zugleich mit `fromDate` oder `toDate` | `wert` | `wert` | `wert` | `SPEC-178` Nr. 1 | Z14,Z19 |
| jede Option zweimal | `option_doppelt` | dito | dito | `SPEC-178` Nr. 1 | Z14,Z19 |
| Set ohne `startDate` oder `endDate` oder mit abweichendem Zeittyp (in V2 auch mit `VersatzErhalten` wahr) | `ODR-E6006` (`option`) | dito | dito | `SPEC-178` Nr. 3, `SPEC-174` Nr. 3 | Z5,Z15 |
| Properties nicht beobachtet (Teilprojektion), fehlend oder Marker in beliebiger Entity des Sets | `ODR-E6003`, auch ohne Option und wenn Entity später aus dem Fenster fiele | dito | dito | `SPEC-178` Nr. 3 | Z17 |
| Ungültige gespeicherte kanonische Zeit nach erfolgreicher Beobachtungsprüfung | `ODR-E9001` | dito | dito | `SPEC-178` Nr. 3, `SPEC-196` Nr. 3 d | Z18 |
| `/$count` | zählt Zeitfenster und Filter, gleich `__count` der Collection vor Seitenschnitt | dito | dito | `SPEC-178` Nr. 3 | Z16 |
| Einzel-Entity | `ODR-E6006` (`option`); ohne Option die genannte Scheibe | dito | dito | `SPEC-178` Nr. 3 | Z15,Z20 |
| `$expand` zugleich | `ODR-E6006` (`option`) | dito | dito | `SPEC-178` Nr. 3 | Z15 |
| Andere gültige Schreibweise (`fromdate`, `FROMDATE`) / unbekannter Name mit `$` | `Sonstige` ohne `WithFremdoptionen()`; mit jener Einhängung `option`; `$fromDate`: `option_name` | entsprechend `toDate` | entsprechend `asOfDate` | `SPEC-173` Nr. 4 und 11, `SPEC-178` Nr. 1 | Z5,Z19 |
| `WithZeit()` fehlt / gesetzt | gültiger Name in `Sonstige` / verarbeitet | dito | dito | `SPEC-173` Nr. 11, `SPEC-178` Nr. 1 | Z5,Z19 |
| Zusammen mit `$filter`, `$orderby=startDate,seqNumber`, `$top` | Fenster und Filter gelten zugleich, Ordnung nach `$orderby` | dito | dito | `SPEC-178` Nr. 3, `SPEC-191` Nr. 2 | Z16,Z13 |
| Zwei Scheiben mit demselben `startDate` | beide, Ordnung nach `seqNumber` bei `$orderby`, sonst Schlüssel | dito | dito | `SPEC-178` Nr. 3 | Z4 |
| Keine Zeitoption, Tageswechsel der UTC-/Ortszone | *heute* einmal aus Root-Uhr und gebundener Zone | dasselbe | dasselbe | `SPEC-178` Nr. 4 | Z10,Z21 |
| Uhr fehlt bei aktiver bzw. inaktiver Fähigkeit | `New`: `ErrUngueltig` ohne Port / angenommen | dito | dito | `SPEC-178` Nr. 4 | Z12 |
| Heute: Nullzeit, UTC-Jahr oder Ortsjahr außerhalb 0001..9999 | `ODR-E9001` ohne Wert, nur wenn Uhr gebraucht wird | dito | dito | `SPEC-178` Nr. 4, `SPEC-114` Nr. 3 | Z12 |
| `TZ` fehlt/leer/UTC/gültig abweichend/nicht auflösbar; direktes Build nil/Ort | UTC / UTC / UTC / Prozesszone / UTC; typisierter Ort im direkten Build | dito | dito | `SPEC-139` Nr. 2 | Z11 |
| `$metadata` nach erfolgreichem URL-Lesen | ohne Wirkung | dito | dito | `SPEC-178` Nr. 3 | Z15 |
| Record, Replay, Import | unverändert, Beobachtung | dito | dito | `SPEC-178` (Kopf) | Z6 |

**Operation × Abbruch und Wiederholung** (Ort jeder Zelle, Fänger in §3):

| Operation | Fehlend/leer | Fremd/ungültig | Abbruch oder Fehler | Wiederholung | Fänger |
|---|---|---|---|---|---|
| `ParseURL`: drei Zeitnamen | fehlend kein AST-Wert, leer `wert` (`SPEC-178` Nr. 1) | Datum/Wert/Name nach Nr. 1 und `SPEC-173` Nr. 11, Duplikat und Paare | kein ctx, reine Funktion (`SPEC-160` Nr. 1); Lese- und Optionsfehler vor Mock | gleiche Texte, gleiches Resultat (`SPEC-160` Nr. 3) | Z19,Z20 |
| Collection, `/$count` mit/ohne Zeitoption | Raster oben, Zeitfenster nach `SPEC-178` Nr. 3 | Zeitoption an nicht gestaffeltem Set `option`, Set unbekannt zuvor nach `SPEC-196` Nr. 2 | Fehler vorheriger Ports und Kontext nach `SPEC-195` Nr. 2 und 3; Uhr ohne ctx (`SPEC-178` Nr. 4, 5), Abbruch an nächster Kontextprüfung | gleiches Datum und Bestand gleiche Auswahl, geänderter Tag bei neu gelesener Anfrage (`SPEC-178` Nr. 4, 6) | Z1–Z20 |
| Snapshot-Folgeseite | kein Token neue Erstanfrage (`SPEC-177` Nr. 6 a) | Tokenprüfung nach `SPEC-177` Nr. 6 b und 7 c nach Ressourcenprüfung (`SPEC-178` Nr. 5) | Kontextfehler nach `SPEC-177` Nr. 6 e/f; keine S31 oder S6/S7 für angenommene gehaltene Seite | gehaltenes Fenster auch nach Tageswechsel (`SPEC-178` Nr. 4, `SPEC-177` Nr. 6 b) | Z13,Z20,Z21 |
| Einzel-Entity / `$metadata` | bestehende Ressource ohne Fenster (`SPEC-178` Nr. 3) | Einzel-Entity weist jede gültige Zeitoption nach Schlüssel-/Filterregel ab, `$metadata` ignoriert sie (`SPEC-178` Nr. 3) | URL- und Portfehler nach `SPEC-195` Nr. 2, 3 und 9, keine S31 | gleiches Resultat bei gleichem Zustand (`SPEC-195` Nr. 12) | Z15,Z20 |

**Rangpaare** (je Fänger aus §3, Schleife über betroffene Zeitnamen/Positionen, beide Query-Reihenfolgen, wenn zutreffend):

| Früherer Verstoß | Späterer Verstoß | Urteil und Ort | Fänger |
|---|---|---|---|
| ungültiges Datum, leerer Wert, Duplikat, unverträgliches Datumspaar | Kompatibilitätsfehler (Paging/Filter/`$expand`) | URL-Fehler der Klasse `ungueltig` vor `option` etc.; unter ungültigen Optionsfehlern Leserfolge (`SPEC-173` Nr. 6, `SPEC-178` Nr. 1, 5) | Z14,Z19,Z20 |
| Workspace/Metadaten/Set unbekannt oder Portfehler | Zeitoption an unpassender Ressource/Set, ungültiges gelesene Token | früherer Fehler vor Coverage (`SPEC-195` Nr. 3, `SPEC-196` Nr. 2, `SPEC-178` Nr. 5) | Z15,Z20 |
| Set-/Ressourcen-Zeitkompatibilität | syntaktisch zulässiges, ursprungsloses/verfallenes Snapshot-Token, strikte Coverage | `ODR-E6006` an erster betroffener Zeitoption, keine Token-Deutung, Coverage-/Entity-Lesung (`SPEC-178` Nr. 3 und 5) | Z15,Z20 |
| Ungültiger Schlüssel oder `$filter` an Einzel-Entity | Zeitoption | Schlüssel-/Filterfehler vor `option` (`SPEC-196` Nr. 7 a/b, `SPEC-178` Nr. 3) | Z15,Z20 |
| Strikte Coverage, Entity-Port oder Deuten scheitert | unbeobachtete/ungültige Zeit-Property oder Uhr | früherer Fehler, keine S31 (`SPEC-178` Nr. 5) | Z17,Z18,Z20 |
| Fehlende Beobachtung einer Zeit-Property | ungültiger konkreter Zeitwert oder fehlerhafte Uhr | `ODR-E6003`, vor Zeitprüfung/Uhr (`SPEC-178` Nr. 3 und 5) | Z17,Z18,Z20 |
| Ungültiger konkreter gespeicherter Zeitwert | fehlerhafte Uhr | `ODR-E9001` vom Payload, keine S31 (`SPEC-178` Nr. 3 und 5) | Z18,Z20 |

Der Fänger je Ressourcenweg führt GET/HEAD und die drei Optionen einzeln, die zulässigen und unzulässigen Paare mit der Lage im Text. Die Port-Fakes zählen jede Operation; die Uhr-Fake zählt S31 einzeln, über alle Wege und bei mehreren Entities. §3 führt Z1–Z21 mit Mutation und Klasse. Der Planner rechnet die Marke vor Code anhand der tatsächlichen Startbasis neu.

- Folge im Betrieb im Handbuch — **Ausgang:** offen.

## 7. Closure-Notiz

*Wird bei der Closure gefüllt.*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** Berührt ist allein der Default `*`. **Vorgelagert — offene Beobachtungen sichten:** Der Planner zählt beim Start erneut. Auf b693a206 relevant: BEO-REPO/zeitscheiben-ohne-datumsparameter-liefern-nur-die-heutige-scheibe (1), zwei-zeitregeln-ueberlagern-sich-an-der-grenze (1), randform-erst-im-review-entschieden (54), menge-ohne-ihre-positionen (36), folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch (9). Alle berührten Sub-Areas GF.
