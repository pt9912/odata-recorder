# Slice slice-v2-filter-in: Operator `in` in `$filter` der Version 2.0

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese Datei liegt (`open/`, `next/`, `in-progress/`, `done/`); er wechselt nur durch `git mv`, siehe Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.

**Welle:** [welle-odata-v2-iam](../welle-odata-v2-iam.md), Bedarf-Schritt 1 (Roadmap, *Reihenfolge nach Bedarf*).

**Bezug:** [LH-FA-17](../../../../spec/lastenheft.md#lh-fa-17--weitere-odata-versionen-kann) Zusage i, `LH-QA-05`, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-173` (Filter lesen) · `SPEC-165` bis `SPEC-167`, `SPEC-191` (Filter-Modell, Auswertung) · `SPEC-174` (Kompatibilitätsfehler) · `LH-FA-17.a`.
Der Verweis zeigt **aufwärts**: Die Spezifikation nennt diesen Slice nie.

**Verantwortlich:** —

**Autor:** pt9912 (Architect-Lauf, Bedarf von open-iam). **Datum:** 2026-12-03.

---

## 1. Ziel und Abgrenzung

**Ziel:** Ein V2-Dienst im Modus `mock` beantwortet `$filter=Name in ('a','b')`, allein und verknüpft mit `eq` und `and` (`LH-FA-17` Zusage i).

**Bedarf** (Beleg, `/Development/open-iam/spec/specification.md`): SPEC-505 Nr. 6 (zweite Abfrage „gefiltert mit `in` in Blöcken von höchstens 1000 Werten“), Nr. 7 („ein `in`-Filter höchstens 1000 Werte“), SPEC-507 Nr. 4 (`status in 't','f','T','F','e','d'` bei jedem Lesen von `User`).

**Entscheidungen des Architect** (kein Owner-Entscheid nötig, der Bedarf trägt sie): `in` ist die Verkürzung von `eq` verknüpft mit `or` über die Werte (ein Treffer genügt, jede Entität höchstens einmal); links steht allein ein Property-Pfad; Liste von 1 bis 1000 Werten (die Grenze ist der Wert des Bedarfs); Literale vom Typ der Property, `null` in der Liste ist ein Kompatibilitätsfehler; `in` ist klein geschrieben (wie `eq`); Version `4.0` bleibt unverändert.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- `in` mit Ausdruck links (Funktion, Arithmetik) — der Bedarf nennt es nicht; Kompatibilitätsfehler (`SPEC-174`).
- `in` in `$orderby`, `$select`, `$expand` — kein Bedarf.
- Dienste der Version `4.0` — unverändert (`LH-FA-17` Satz „Dienste der Version V4 verhalten sich unverändert“).
- Aufzeichnung und Match-Key — die Query bleibt wie aufgezeichnet.

## 2. Definition of Done

- [ ] Leser von `$filter` V2 liest `in` nach dem Vertrag, Auswertung im Interpreter ohne Verzweigung nach der Version; ungültige Formen sind Fehler nach dem Raster (§6).
- [ ] Am Binary belegt: Abfrage mit `in` allein, mit `and` und `eq`, mit 1000 Werten; Kapitel zu V2 im Handbuch und Kataloge nachgezogen.
- [ ] `make gates` grün; Review, Closure-Notiz, Register, Ausgänge in §6 (Pflichten nach `AGENTS.md` §6 und Modul 5).

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/adapters/driven/odata/urlparserv2` (Filter-Leser) | update | `in` lesen, Obergrenze 1000 |
| `src/hexagon/model` (Filter-AST) und `src/hexagon/services/mock/deuten.go` | update | Knoten oder Umschreibung zu `eq`/`or` |
| Referenzdienst V2, Handbuch, Kataloge | update | Beleg und Kapitel |

**Zusage · Fänger** (`AGENTS.md` §3.15; Mutation je Zeile vom Implementer selbst rot zu sehen):

| Zusage | Fänger |
|---|---|
| Jeder Wert der Liste trifft (ein Fall je Element, Position erste/mittlere/letzte) | Test über Schleife der Positionen; Mutation „letzter Wert nicht geprüft“ |
| 1000 Werte gehen, 1001 nicht (beide Seiten der Grenze) | Test 1000 / 1001 |
| `in` und `eq` und `and` verknüpft liefern die Schnittmenge | Test Verknüpfung; Mutation „`and` als `or`“ |
| Doppelter Wert in der Liste liefert jede Entität einmal | Test mit `('a','a')` |
| Version `4.0` unverändert | Test an V4-Dienst: Antwort wie vor dem Slice |
| Kein Treffer ist gültig leer | Test leere Menge, V2-Format |

## 4. Trigger

**Start** (`next` → `in-progress`): `slice-v2-filter-funktionen` liegt in `done/` (derselbe Leser und Filter-Baum; Kollision, der Planner prüft sie beim Start), der Vertrag liegt auf `main`. **Marke:** setzt der Planner vor dem ersten Code-Commit nach `SPEC-128` Nr. 1 (Metrik wie `AGENTS.md` §3.14). Rückführung `in-progress` → `open`: eine Randform ohne Ort.

## 5. Closure-Trigger

DoD vollständig, Review und Verifikation ohne offenes HIGH oder MEDIUM, `make gates` grün, Closure-Notiz mit Lerneintrag in §7.

## 6. Risiken und offene Punkte

**Raster Operation × Argumentart** (`AGENTS.md` §3.16). Operation: `in` lesen und auswerten. Ort: der Architect schreibt den Vertragstext vor dem Start in `SPEC-173` Nr. 9 (neue Unternummer) und `SPEC-174`; die Entscheidung steht hier und gilt als Vorgabe.

| Argumentart | Entscheidung | Fänger |
|---|---|---|
| fehlende Klammer, fehlende Liste | Syntaxfehler wie jeder Filterfehler | Test je Form |
| leere Liste `()` | Fehler (Negative i) | Test |
| ein Wert / 1000 / 1001 Werte | Treffer / Treffer / Fehler | Test |
| Wert anderen Typs als die Property | Typfehler wie bei `eq` | Test je Typ |
| `null` in der Liste | Kompatibilitätsfehler | Test |
| `IN`, `In` | nicht lesbar (Syntaxfehler) | Test |
| unbekannte Property | Fehler wie bei `eq` | Test |
| `+` statt `%20` im Query | wie bei `eq` (Einstellung je Dienst) | Test mit beiden Formen |
| `/$count`, Einzel-Entity | wie `eq` (gleiche Menge bzw. Fehler nach Bestand) | Test |
| Record, Replay | Query unverändert aufgezeichnet | vorhandener Test, ein Fall mit `in` |

- Kollision mit `slice-v2-filter-funktionen` auf `urlparserv2` — **Ausgang:** offen; Planner beim Start.
- Folge im Betrieb im Handbuch (`BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch`) — **Ausgang:** offen.

## 7. Closure-Notiz

*Wird bei der Closure gefüllt.*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** Berührt ist allein der Default `*` aus `harness/conventions.md`. **Vorgelagert — offene Beobachtungen sichten:** der Planner sichtet das Register beim Start. Alle berührten Sub-Areas GF.
