# Slice slice-v2-zeitscheiben: `fromDate`, `toDate` und `asOfDate` an zeitlich gestaffelten Entitäten der Version 2.0

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese Datei liegt (`open/`, `next/`, `in-progress/`, `done/`); er wechselt nur durch `git mv`, siehe Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.

**Welle:** [welle-odata-v2-iam](../welle-odata-v2-iam.md), Bedarf-Schritt 3 (Lösung zu W5 für diese drei Namen).

**Bezug:** [LH-FA-17](../../../../spec/lastenheft.md#lh-fa-17--weitere-odata-versionen-kann) Zusage e, `LH-QA-02`, `LH-QA-05`, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-170` Nr. 2, 3 · `SPEC-173` Nr. 4 (Optionen ohne `$`) · `SPEC-174` · `SPEC-195`, `SPEC-196` · `SPEC-110` (Uhr, Zeitzone) · `LH-FA-17.a`.

**Verantwortlich:** —

**Autor:** pt9912 (Architect-Lauf, Bedarf von open-iam). **Datum:** 2026-12-03.

---

## 1. Ziel und Abgrenzung

**Ziel:** Eine Abfrage an eine zeitlich gestaffelte Entität eines V2-Dienstes im Modus `mock` liefert ohne Angabe allein den heute geltenden Stand, mit `fromDate` und `toDate` jede Zeitscheibe, die den Zeitraum schneidet, mit `asOfDate` den Stand des Tages (`LH-FA-17` Zusage e).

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
| Option an nicht gestaffelter Entität, ungültiges Datum, leerer Wert, andere Schreibweise des Namens: Fehler (Boundary e, Negative e) | Test je Form |
| Version `4.0` unverändert | Test an V4 |

## 4. Trigger

**Start:** [welle-odata-v2](../done/welle-odata-v2.md) und [`slice-metadata-xml-typen`](../done/slice-metadata-xml-typen.md) in `done/`, `slice-v2-paging` nicht nötig (anderer Pfad), Vertrag auf `main`; läuft nicht zugleich mit [`slice-v2-fremdoptionen`](slice-v2-fremdoptionen.md) (derselbe Leser). **Marke:** setzt der Planner nach `SPEC-128` Nr. 1.

## 5. Closure-Trigger

DoD vollständig, Review und Verifikation ohne offenes HIGH oder MEDIUM, `make gates` grün, Closure-Notiz mit Lerneintrag in §7.

## 6. Risiken und offene Punkte

- **F1 (Owner, nur dort, wo der Bedarf nicht entscheidet):** Was liefert `toDate` allein? Der Bedarf (SPEC-505 Nr. 6) ruft die zweite Abfrage „allein mit `toDate=9999-12-31`“ und erwartet auch künftige und vergangene Sätze. **Empfehlung:** `toDate` allein ohne `fromDate` liefert jede Zeitscheibe mit `startDate` ≤ T (F = frühester Tag), das ist die Lesart, die den Bedarf trägt. **Ausgang:** offen; Owner, über den Orchestrator; bis zur Antwort gilt die Empfehlung als Annahme, der Vertrag nennt sie als Annahme.
- Zeitzone: der Bedarf nennt „heute in der Zeitzone der Installation“ und „Kalendertag in UTC“ (SPEC-505 Nr. 6, 8); Entscheidung: Datum ist ein Kalendertag ohne Zone; „heute“ nach der Zeitzone des Mock-Prozesses (`TZ`), sie steht im Handbuch — **Ausgang:** entschieden (Architect).

**Raster Operation × Argumentart** (`AGENTS.md` §3.16; Ort: Vertragstext von `SPEC-173` Nr. 4 vor dem Start, Entscheidung in §1):

| Argumentart | `fromDate` | `toDate` | `asOfDate` |
|---|---|---|---|
| fehlend | heute (nur mit `toDate`: siehe F1) | siehe F1 | heute |
| leer | Fehler | Fehler | Fehler |
| `9999-12-31` | gültig, Zukunft | gültig, offen | gültig |
| Datum vor `startDate` aller Scheiben | leeres Ergebnis, gültig | leeres Ergebnis | leeres Ergebnis |
| ungültige Form / unmögliches Datum (`2026-02-30`) | Fehler | Fehler | Fehler |
| `fromDate` > `toDate` | Fehler | Fehler | – |
| `asOfDate` zugleich mit `fromDate` oder `toDate` | Fehler | Fehler | Fehler |
| Entität ohne `startDate`/`endDate` | Kompatibilitätsfehler | dito | dito |
| Einzel-Entity, `/$count`, `$expand` | Einzel: wie Collection; `/$count`: wie Collection; `$expand`: Kompatibilitätsfehler | dito | dito |
| Namen in anderer Schreibweise (`fromdate`) | Kompatibilitätsfehler (Boundary e) | dito | dito |

- Folge im Betrieb im Handbuch — **Ausgang:** offen.

## 7. Closure-Notiz

*Wird bei der Closure gefüllt.*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** Berührt ist allein der Default `*`. **Vorgelagert — offene Beobachtungen sichten:** der Planner beim Start. Alle berührten Sub-Areas GF.
