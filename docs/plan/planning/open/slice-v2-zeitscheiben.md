# Slice slice-v2-zeitscheiben: `fromDate`, `toDate` und `asOfDate` an zeitlich gestaffelten Entitäten der Version 2.0

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese Datei liegt (`open/`, `next/`, `in-progress/`, `done/`); er wechselt nur durch `git mv`, siehe Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.

**Welle:** [welle-odata-v2-iam](../welle-odata-v2-iam.md), Bedarf-Schritt 3 (Lösung zu W5 für diese drei Namen).

**Bezug:** [LH-FA-17](../../../../spec/lastenheft.md#lh-fa-17--weitere-odata-versionen-kann) Zusage e, `LH-QA-02`, `LH-QA-05`, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-178` (Zeitscheiben: Leser, gestaffelt, Wirkung, heute) · `SPEC-173` Nr. 11 (Namen, Einhängestelle `WithZeit()`) · `SPEC-174` Nr. 3 (`option` vom Mock) · `SPEC-170` Nr. 2, 3 · `SPEC-195`, `SPEC-196` · `SPEC-110` (Uhr, Zeitzone) · `LH-FA-17.a`.

**Verantwortlich:** —

**Autor:** pt9912 (Architect-Lauf, Bedarf von open-iam). **Datum:** 2026-12-03.

---

## 1. Ziel und Abgrenzung

**Ziel:** Eine Abfrage an eine zeitlich gestaffelte Entität eines V2-Dienstes im Modus `mock` liefert ohne Angabe allein den heute geltenden Stand, mit `fromDate` und `toDate` jede Zeitscheibe, die den Zeitraum schneidet, mit `asOfDate` den Stand des Tages (`LH-FA-17` Zusage e). Für die V2-Zeit-Properties der Staffelung gilt der Typ ohne `VersatzErhalten` (`SPEC-178` Nr. 2).

**Bedarf** (Beleg, `/Development/open-iam/spec/specification.md`): SPEC-505 Nr. 6 („jede Abfrage zeitlich gestaffelter Entitäten nennt `fromDate` (heute in der Zeitzone der Installation) und `toDate=9999-12-31`; ohne Angabe lieferte die Schnittstelle allein den heutigen Stand“; zweite Abfrage allein mit `toDate`; „bei mehreren Änderungen an einem Tag der mit der höchsten `seqNumber`“), SF-E2E-001, SF-E2E-003 („Zukunfts- und Vergangenheitssätze“).

**Entscheidungen des Architect** (vom Bedarf getragen): *Zeitlich gestaffelt* heißt: die Metadaten der Entität führen die Properties `startDate` und `endDate` (SF-Konvention; andere Entitäten ignorieren die drei Optionen nicht, sie weisen sie als Kompatibilitätsfehler ab). Gültig an einem Tag D ist eine Zeitscheibe mit `startDate` ≤ D ≤ `endDate`, beide Grenzen eingeschlossen; `endDate` leer oder `9999-12-31` heißt offen. Ohne Option gilt D = heute nach der Uhr des Mock (Fake-Uhr der Tests, Zeitzone der Installation); `asOfDate=D` ersetzt D; `fromDate=F` und `toDate=T` liefern jede Zeitscheibe mit [`startDate`, `endDate`] schneidet [F, T]; `fromDate` allein: T = F; `toDate` allein: Lesart offen (Frage F1, §6; der Bedarf ruft so die zweite Abfrage und erwartet auch vergangene Sätze). Format der Werte: `YYYY-MM-DD`; andere Form ist ein Fehler. Die Reihenfolge bestimmt der Client mit `$orderby` (`startDate`, `seqNumber`) oder, wie der Bedarf, selbst.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- `recordStatus`, `versionId`, `filterParentDate` — der Bedarf nennt sie nicht; bleiben Kompatibilitätsfehler ([`slice-v2-fremdoptionen`](slice-v2-fremdoptionen.md)).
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
| `src/hexagon/services/mock` | update | Auswahl nach Gültigkeit, Uhr |
| Referenzdienst V2, Handbuch, Kataloge | update | Beleg, Kapitel |

**Zusage · Fänger** (`AGENTS.md` §3.15):

| Zusage | Fänger |
|---|---|
| Ohne Option nur heutige Scheibe | Test mit drei Scheiben; Mutation „alle Scheiben“ |
| `fromDate`/`toDate`: Schnitt, beide Grenzen eingeschlossen (Tag = `startDate`, Tag = `endDate`, einen Tag davor/danach) | Test je Grenze und Seite |
| `asOfDate` unterscheidet sich vom Ergebnis ohne Option (Happy e) | Test mit vergangenem Datum |
| Zwei Änderungen an einem Tag erscheinen beide mit `seqNumber` | Test, Reihenfolge nach `$orderby` |
| Option an nicht gestaffelter Entität, ungültiges Datum, leerer Wert, andere Schreibweise des Namens: Fehler (Boundary e, Negative e) | Test je Form. Für beide Datumsgrenzen je ein Fall mit einem anderen Typ oder gesetztem `VersatzErhalten`. |
| Version `4.0` unverändert | Test an V4 |
| `toDate` allein liefert vergangene, heutige und künftige Scheiben (`SPEC-178` Nr. 3, F1) | Test mit drei Scheiben; Mutation „`toDate` allein wie `fromDate`=T“ |
| Gültigkeit je Grenze: Tag gleich `startDate` und gleich `endDate` ist gültig, davor und danach nicht, `null` ist offen (`SPEC-178` Nr. 2) | Test Schleife über Grenzen und beide Seiten; Mutation „`<` statt `<=` bei `endDate`“ |
| Der Tag eines Zeitpunkts ist der in UTC (`2026-12-03T23:30:00Z` und `…T00:30:00Z`) (`SPEC-178` Nr. 2) | Test beider Zeitpunkte um Mitternacht; Mutation „Tag in Ortszeit“ |
| *heute* nach der Uhr und der Zone des Mock (`SPEC-178` Nr. 4) | Test mit Fake-Uhr und `TZ` an zwei Tagesgrenzen |
| Die Verträglichkeitsregeln des Lesers (Nr. 1: `asOfDate` mit den anderen, `fromDate` nach `toDate`) lösen je Paar aus | Test je Paar, in beiden Reihenfolgen im Text |
| Eine Option an Set ohne Staffelung, an Einzel-Entity, mit `$expand` ist `ODR-E6006`, ohne dass Entities gelesen werden (`SPEC-178` Nr. 3) | Test mit Fake-Port, der jede Operation zählt (keine Lesung) |
| Fenster und `$filter` gelten zugleich; `__count` und `/$count` zählen dasselbe (`SPEC-178` Nr. 3) | Test: gleiche Menge je Weg |
| Maske: nicht beobachtetes `startDate` oder `endDate` ist `ODR-E6003`, auch ohne Option (`SPEC-178` Nr. 3) | Test je Property |

## 4. Trigger

**Start:** [welle-odata-v2](../done/welle-odata-v2.md) und [`slice-metadata-xml-typen`](../done/slice-metadata-xml-typen.md) in `done/`, `slice-v2-paging` nicht nötig (anderer Pfad), Vertrag auf `main`; läuft nicht zugleich mit [`slice-v2-fremdoptionen`](slice-v2-fremdoptionen.md) (derselbe Leser). **Marke:** setzt der Planner nach `SPEC-128` Nr. 1.

## 5. Closure-Trigger

DoD vollständig, Review und Verifikation ohne offenes HIGH oder MEDIUM, `make gates` grün, Closure-Notiz mit Lerneintrag in §7.

## 6. Risiken und offene Punkte

- **F1 (Owner, nur dort, wo der Bedarf nicht entscheidet):** Was liefert `toDate` allein? Der Bedarf (SPEC-505 Nr. 6) ruft die zweite Abfrage „allein mit `toDate=9999-12-31`“ und erwartet auch künftige und vergangene Sätze. **Empfehlung:** `toDate` allein ohne `fromDate` liefert jede Zeitscheibe mit `startDate` ≤ T (F = frühester Tag), das ist die Lesart, die den Bedarf trägt. **Ausgang:** entschieden (Entscheidung des Owners, 2026-12-03, „Deine Empfehlungen“): `toDate` allein liefert jede Zeitscheibe mit `startDate` ≤ `toDate`, vergangene, heutige und künftige (`SPEC-178` Nr. 3).
- Zeitzone: der Bedarf nennt „heute in der Zeitzone der Installation“ und „Kalendertag in UTC“ (SPEC-505 Nr. 6, 8); Entscheidung: Datum ist ein Kalendertag ohne Zone; „heute“ nach der Zeitzone des Mock-Prozesses (`TZ`), sie steht im Handbuch — **Ausgang:** entschieden (Architect).

**Vertrag:** `SPEC-178` (Leser Nr. 1, gestaffelt Nr. 2, Wirkung Nr. 3, heute Nr. 4) und `SPEC-173` Nr. 11 (Namen, Einhängestelle `WithZeit()`), der Architect hat ihn vor dem Start geschrieben. **Abweichungen vom Plan der Anlage** (Architect, 2026-12-03, mit Grund): (1) die Einzel-Entity weist jede der drei Optionen als `option` ab, statt „wie Collection“ zu filtern: der Schlüssel einer Zeitscheibe nennt `startDate`, ein Fenster darüber ist ohne Sinn und ein Filter machte `GET Entity(...)` einer vergangenen Zeitscheibe zu `404`; ohne Option liest sie die genannte Zeitscheibe; (2) Typ der Properties: `Edm.DateTimeOffset` (in V2 `Edm.DateTime`) oder `Edm.Date`, Tag in UTC; `null` ist offen; (3) `fromDate` nach `toDate` und `asOfDate` mit einer der beiden sind `wert` (`400`), nicht `option`.

**Raster Operation × Argumentart** (`AGENTS.md` §3.16; Ort je Zeile in der Spalte *Ort*, Entscheidung in §1 und im Vertrag; Fänger: ein Test je Zelle, Mutation je Zeile):

| Argumentart | `fromDate` | `toDate` | `asOfDate` | Ort |
|---|---|---|---|---|
| fehlend (Collection) | heute; mit `toDate` allein: jede Scheibe mit `startDate` ≤ T | jede Scheibe mit `startDate` ≤ T (F1) | heute | `SPEC-178` Nr. 3 |
| leer (`fromDate=`) | `wert` (`400`) | `wert` | `wert` | `SPEC-178` Nr. 1 |
| `9999-12-31` | gültig, Zukunft | gültig, offen | gültig | `SPEC-178` Nr. 1, 2 |
| `0001-01-01` und `0000-01-01`, `10000-01-01` | gültig / `wert` / `wert` | dito | dito | `SPEC-178` Nr. 1 |
| Datum vor `startDate` aller Scheiben | leeres Ergebnis, gültig | leeres Ergebnis | leeres Ergebnis | `SPEC-178` Nr. 3 |
| Tag F gleich `endDate` einer Scheibe / einen Tag danach; Tag T gleich `startDate` / einen Tag davor; Tag D gleich `startDate`, gleich `endDate`, einen Tag davor, einen Tag danach | F: schneidet / schneidet nicht | T: trifft / trifft nicht | D: gültig / gültig / nicht / nicht | `SPEC-178` Nr. 2 |
| `endDate` oder `startDate` mit dem Wert `null` | `null` ist offen | dito | dito | `SPEC-178` Nr. 2 |
| ungültige Form / unmögliches Datum (`2026-02-30`, `2025-02-29`, `2026-1-1`, mit Uhrzeit) | `wert` | `wert` | `wert` | `SPEC-178` Nr. 1 |
| `fromDate` > `toDate` (gleiche Tage sind gültig) | `wert` | `wert` | – | `SPEC-178` Nr. 1 |
| `asOfDate` zugleich mit `fromDate` oder `toDate` | `wert` | `wert` | `wert` | `SPEC-178` Nr. 1 |
| jede Option zweimal | `option_doppelt` | dito | dito | `SPEC-178` Nr. 1 |
| Set ohne `startDate` oder `endDate` oder mit abweichendem Zeittyp (in V2 auch mit `VersatzErhalten` wahr) | `ODR-E6006` (`option`) | dito | dito | `SPEC-178` Nr. 3, `SPEC-174` Nr. 3 |
| Properties nicht beobachtet (Teilprojektion) | `ODR-E6003` | dito | dito | `SPEC-178` Nr. 3 |
| `/$count` | zählt das Fenster, gleich `@count` der Collection | dito | dito | `SPEC-178` Nr. 3 |
| Einzel-Entity | `ODR-E6006` (`option`); ohne Option die genannte Scheibe | dito | dito | `SPEC-178` Nr. 3 |
| `$expand` zugleich | `ODR-E6006` (`option`) | dito | dito | `SPEC-178` Nr. 3 |
| Namen in anderer Schreibweise (`fromdate`, `FROMDATE`), `$fromDate` | `ODR-E6006` (Boundary e); `$fromDate`: `option_name` | dito | dito | `SPEC-173` Nr. 11 c |
| Zusammen mit `$filter`, `$orderby=startDate,seqNumber`, `$top` | Fenster und Filter gelten zugleich, Ordnung nach `$orderby` | dito | dito | `SPEC-178` Nr. 3, `SPEC-191` Nr. 2 |
| Zwei Scheiben mit demselben `startDate` | beide, Ordnung nach `seqNumber` bei `$orderby`, sonst Schlüssel | dito | dito | `SPEC-178` Nr. 3 |
| Tageswechsel der Zone, Fake-Uhr auf `00:00` und `23:59` | *heute* nach `TZ` | – | – | `SPEC-178` Nr. 4 |
| Record, Replay, Import | unverändert, Beobachtung | dito | dito | `SPEC-178` (Kopf) |

- Folge im Betrieb im Handbuch — **Ausgang:** offen.

## 7. Closure-Notiz

*Wird bei der Closure gefüllt.*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** Berührt ist allein der Default `*`. **Vorgelagert — offene Beobachtungen sichten:** der Planner beim Start. Alle berührten Sub-Areas GF.
