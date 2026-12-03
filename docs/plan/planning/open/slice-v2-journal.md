# Slice slice-v2-journal: Journal aller Aufrufe an den Mock, lesbar über die Verwaltung

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese Datei liegt (`open/`, `next/`, `in-progress/`, `done/`); er wechselt nur durch `git mv`, siehe Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.

**Welle:** `welle-odata-v2-protokoll` (geplant, Roadmap *Nächste Wellen*), Bedarf-Schritt 7.

**Bezug:** [LH-FA-17](../../../../spec/lastenheft.md#lh-fa-17--weitere-odata-versionen-kann) Zusage j, `LH-FA-13`, `LH-QA-04`, `LH-QA-05`

**Berührte Spec-Stellen:** HTTP-Adapter des Mock · Verträge der Verwaltung (`SPEC-300` bis `SPEC-319`, Admin-API, Token) · Redaction (`LH-QA-04`) · `SPEC-110` (Schlüssel) · `SPEC-201` (Kataloge) · `LH-FA-17.a`.

**Verantwortlich:** —

**Autor:** pt9912 (Architect-Lauf, Bedarf von open-iam). **Datum:** 2026-12-03.

---

## 1. Ziel und Abgrenzung

**Ziel:** Die Verwaltung (Admin-Listener, mit Token) liefert je Workspace das Journal aller Aufrufe an die Dienste des Mock in der Reihenfolge des Eingangs.

**Bedarf** (Beleg, `/Development/open-iam/spec/specification.md`): SPEC-508 („führt ein Journal aller Aufrufe“), SF-E2E-005 („Journal aller Läufe der Quelle … Außer dem Token allein `GET`“), SF-E2E-006 („nie `purgeType`, `operation`, `PUT` oder `upsert` auf `User`“), SF-E2E-014 und SF-E2E-015 („Journal aller Schreibaufrufe“): der Verbraucher prüft Methode, Pfad, Optionen und bei Schreibaufrufen den Body.

**Entscheidungen des Architect:** Eintrag: laufende Nummer, Zeit (Uhr des Mock), Dienst, Methode, Pfad, Optionen, Statuscode, bei `POST`, `PUT`, `PATCH`, `MERGE` der Body; Header allein eine Liste benannter Namen (`X-HTTP-METHOD`, `x-http-method`, `X-SF-Paging`, `If-Match`), nie `Authorization`. Alle Werte laufen durch die Schwärzung von `LH-QA-04` (Token, Assertion, Anmeldedaten, `client_id`-Geheimnisse und `assertion` im Body von `/oauth/token` sind immer geschwärzt, unabhängig von der Konfiguration). Das Journal gehört dem Workspace, `reset` leert es, Snapshot und Baseline tragen es nicht. Grenze: 10 000 Einträge je Workspace; ältere verfallen, die Antwort nennt die Zahl der verfallenen (`dropped`). Lesen: ein Endpunkt der Admin-API mit Filter nach Dienst, Methode und ab laufender Nummer; Löschen allein über `reset`.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Journal für Record, Replay und Hybrid — der Bedarf nennt allein den Mock; Aufzeichnungen halten die Austausche schon.
- Das Setzen von Fehlern — [`slice-v2-fehlerinjektion`](slice-v2-fehlerinjektion.md).
- Kommandozeile für das Journal — der Change Request `LH-FA-19` ([ADR-0037](../../adr/0037-einstellungen-und-verwaltung-auch-per-kommandozeile.md)) ist nicht freigegeben; der Client der Verwaltung folgt ihm.

## 2. Definition of Done

- [ ] Journal in den Mock-Diensten verdrahtet, Endpunkt der Admin-API nach dem Vertrag, Schwärzung belegt (Canary).
- [ ] Am Binary belegt (Reihenfolge, Optionen, Body, Obergrenze, `reset`); Handbuch, Kataloge der Verwaltung.
- [ ] `make gates` grün; Review, Closure-Notiz, Register, Ausgänge in §6.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/hexagon/services` (Journal je Workspace, Port) | add | Ablage, Obergrenze |
| HTTP-Adapter des Mock | update | Eintrag je Aufruf, auch bei Fehlerantworten |
| Admin-Adapter | update | Endpunkt, Token, Filter |
| Sicherheitsprüfung (Canary), Handbuch, Kataloge | update | Beleg |

**Zusage · Fänger** (`AGENTS.md` §3.15):

| Zusage | Fänger |
|---|---|
| Jede Art Aufruf erscheint (Collection, Entität, `$metadata`, `$count`, Schreiben, `/oauth/token`, Fehlerantwort `4xx`/`5xx`) | Schleife über die Arten; der Fake zählt Aufrufe |
| Reihenfolge des Eingangs, laufende Nummer lückenlos | Test mit parallelen Aufrufen (`make test-race`); Wirkungs-Fänger: Nummern ohne Lücke und Doppel |
| Body nur bei schreibenden Methoden | Test je Methode |
| Kein Token, keine Assertion, keine Anmeldedaten in irgendeinem Feld | Canary über Header, Query, Pfad, Body, `/oauth/token` |
| Lesen verlangt das Token der Verwaltung | Test ohne/mit falschem Token (17 Endpunkte der Sicherheitsprüfung erweitert) |
| Grenze 10 000: Eintrag 10 001 verdrängt den ältesten, `dropped` zählt | Test an beiden Seiten der Grenze |
| `reset` leert; leer ist gültig (Boundary j) | Test |

## 4. Trigger

**Start:** [`slice-v2-token-endpunkt`](slice-v2-token-endpunkt.md) in `done/` (dieselbe Schwärzung, derselbe Eingang im HTTP-Adapter), Vertrag auf `main`. **Marke:** setzt der Planner nach `SPEC-128` Nr. 1.

## 5. Closure-Trigger

DoD vollständig, Review und Verifikation ohne offenes HIGH oder MEDIUM, `make gates` grün, Closure-Notiz mit Lerneintrag in §7.

## 6. Risiken und offene Punkte

- Speicher und Personenbezug der Bodies: Obergrenze nach Einträgen, nicht nach Bytes — akzeptiertes Negativ mit Maß: höchstens 10 000 Einträge mal die Body-Grenze des Mock; **Ausgang:** offen; Architect beim Vertrag (Body-Grenze je Eintrag nennen).

**Raster Operation × Argumentart** (`AGENTS.md` §3.16; Ort: Vertragstext der Verwaltung, vor dem Start):

| Operation × Argumentart | Entscheidung | Fänger |
|---|---|---|
| Journal lesen × Workspace unbekannt / ohne Aufruf / gelöscht | `404` / leer / `404` | Test je Fall |
| Journal lesen × Filter leer, unbekannter Dienst, `ab` hinter dem Ende, negativ | alle / leer / leer / Fehler | Test |
| Eintrag × Body binär, größer als Grenze, ungültiges JSON | als Länge und Hash, abgeschnitten mit Marke, roh geschwärzt | Test |
| Eintrag × Abbruch des Clients, Zeitablauf | Eintrag mit Status des Abbruchs (`0`) | Test |
| Wiederholung desselben Aufrufs | zwei Einträge | Test |
| Herunterfahren | Journal ist weg | Test |

## 7. Closure-Notiz

*Wird bei der Closure gefüllt.*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** Berührt ist allein der Default `*`. **Vorgelagert — offene Beobachtungen sichten:** der Planner beim Start. Alle berührten Sub-Areas GF.
