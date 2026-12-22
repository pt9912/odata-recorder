# Slice slice-v2-fehlerinjektion: Fehler und Verzögerungen je Dienst und Aufruf einstellen

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese Datei liegt (`open/`, `next/`, `in-progress/`, `done/`); er wechselt nur durch `git mv`, siehe Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.

**Welle:** `welle-odata-v2-protokoll` (geplant, Roadmap *Nächste Wellen*), Bedarf-Schritt 7.

**Bezug:** [LH-FA-17](../../../../spec/lastenheft.md#lh-fa-17--weitere-odata-versionen-kann) Zusage l, `LH-FA-13`, `LH-QA-02`, `LH-QA-05`

**Berührte Spec-Stellen:** HTTP-Adapter des Mock · Verträge der Verwaltung (`SPEC-300` bis `SPEC-319`) · `SPEC-168` (Folge-Link) · `SPEC-174` (Fehlerobjekt) · `SPEC-110` · `SPEC-201` · `LH-FA-17.a`.

**Verantwortlich:** —

**Autor:** pt9912 (Architect-Lauf, Bedarf von open-iam). **Datum:** 2026-12-03.

---

## 1. Ziel und Abgrenzung

**Ziel:** Über die Verwaltung lassen sich je Workspace Regeln setzen, nach denen der Mock bei passenden Aufrufen eines V2-Dienstes einen Fehler, eine Verzögerung oder eine verfälschte Folgeseite erzeugt.

**Bedarf** (Beleg, `/Development/open-iam/spec/specification.md`): SF-E2E-003 (`429` einmal und dauerhaft, `Retry-After`), SF-E2E-004 (fehlende Folgeseite; Folgeseite auf fremdem Host; Kopf `offset` bzw. keiner; unbekanntes Feld; 300 000 Sätze), SF-E2E-007 (`401`, `403`, `429`, `5xx` beim Schreiben; „bei schreibendem Ausgang unbekannt“, SPEC-507 Nr. 8), SPEC-139 (Timeout).

**Entscheidungen des Architect:** Eine Regel nennt *Treffer* (Dienst, Methode, Pfadanfang oder Entität, Nummer des Aufrufs `nth` oder jeder `k`-te, Anzahl der Treffer `times`, Vorgabe unbegrenzt) und *Wirkung* genau einer Art: (a) `status` (`401`, `403`, `429` mit `retry_after`, `5xx`) mit V2-Fehlerobjekt; (b) `delay` (Dauer, Obergrenze 600 s; der Aufrufer läuft in seine Frist); (c) `next_page`: `missing` (Folgeseite antwortet `404`), `duplicate` (`__next` wiederholt den Verweis der eigenen Seite), `foreign_host` (Host des `__next` ist der genannte); (d) `paging_header`: `offset` oder `absent`; (e) `drop_property` (Name aus jeder Entität der Antwort entfernt); (f) `record_limit` N (Standard 300 000 nach dem Bedarf): die Folge endet mit der Seite, die N Sätze erreicht, ohne `__next` — das Verhalten jenseits der Grenze ist nicht dokumentiert (open-iam SPEC-505 Nr. 8), die Emulation nimmt dies an. Bei Schreibaufrufen gilt `effect_on_state`: `before` (Vorgabe, nichts wird geschrieben) oder `after` (geschrieben, die Antwort ist der Fehler: „Ausgang unbekannt“). Die erste passende Regel in der Reihenfolge des Setzens gilt. Die Regeln gehören dem Workspace, sind nicht Teil von Snapshot und Baseline, `reset` löscht sie (Negative l). Gesetzt, gelesen, gelöscht wird über die Verwaltung; ein ungültiges Bündel wird als Ganzes abgewiesen.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Zufallsfehler und Raten (`10 % 503`) — Reproduzierbarkeit (`LH-QA-02`); der Bedarf nennt feste Fälle.
- Regeln für Record, Replay, Hybrid — Bedarf allein am Mock.
- Das Journal selbst — [`slice-v2-journal`](slice-v2-journal.md); jede Regel-Wirkung erscheint dort mit dem Statuscode.
- Folge-Verweis, der Antworten ohne Seitengröße ändert — außerhalb der Liste.
- Kommandozeile — `LH-FA-19` nicht freigegeben.

## 2. Definition of Done

- [ ] Regeln setzen, lesen, löschen über die Verwaltung; jede Wirkung (a bis f) am Binary belegt; `reset` löscht.
- [ ] Handbuch (Kapitel zu V2 und Verwaltung), Kataloge, Schwärzung der Regeln (kein Geheimnis in Regeln).
- [ ] `make gates` grün; Review, Closure-Notiz, Register, Ausgänge in §6.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/hexagon/services` (Regeln je Workspace, Treffer) | add | Treffer, Zähler |
| HTTP-Adapter des Mock, Mock-Dienst (`__next`, Property, Grenze) | update | Wirkungen |
| Admin-Adapter | update | Endpunkte, Token |
| Handbuch, Kataloge | update | Kapitel |

**Zusage · Fänger** (`AGENTS.md` §3.15; die Wirkung zählt der Fänger, ein Datenrennen allein reicht nicht):

| Zusage | Fänger |
|---|---|
| Jede Wirkung (a bis f) bei passendem Aufruf; je Wirkung ein Fall je Wert (`401`, `403`, `429`, `500`, `503`, `599`-Grenze) | Schleife über Wirkungen und Statuscodes am Binary; Mutation „Wirkung nicht angewandt“ |
| Treffer: `nth` genau der n-te (n−1, n, n+1), `k`-te, `times` begrenzt, Methode, Pfadanfang | Test je Seite der Grenze |
| Nicht passender Aufruf unberührt | Test, Fake zählt den Zugriff |
| `Retry-After` als Wert der Regel | Test |
| `foreign_host`: der Verweis nennt den Host; `duplicate`: gleiche Folge; `missing`: `404` | Test je Form am Binary, `__next` ungeändert gefolgt |
| `record_limit`: genau N, N−1, N+1 Sätze | Test beide Seiten |
| `effect_on_state` `before` schreibt nichts, `after` schreibt | Test an Zustand und Antwort |
| Nebenläufige Aufrufe zählen jeden genau einmal (`nth`) | Wirkungs-Fänger: n parallele Aufrufe, genau ein Treffer; `make test-race` für fehlende Sperre |
| Ungültige Regel (unbekannte Wirkung, Status außerhalb 400–599, `delay` über Grenze, Grenze < 1, zwei Wirkungen) abgewiesen, Bestand der Regeln unverändert | Test je Form |
| `reset` löscht | Test |

## 4. Trigger

**Start:** [`slice-v2-paging-modi`](../in-progress/slice-v2-paging-modi.md), [`slice-v2-token-endpunkt`](slice-v2-token-endpunkt.md) und [`slice-v2-journal`](slice-v2-journal.md) in `done/` (Folge-Verweise, `401`/`403`, Wirkung im Journal), Vertrag auf `main`. **Marke und Schnitt:** setzt der Planner vor dem Code nach `SPEC-128` Nr. 1; fällt sie über die Schnittgrenze, ist der Teil mit `next_page`, `drop_property` und `record_limit` (c bis f) der vorab benannte Schnitt (eigener Slice, teilt keinen Mechanismus mit a und b außer der Regelablage).

## 5. Closure-Trigger

DoD vollständig, Review und Verifikation ohne offenes HIGH oder MEDIUM, `make gates` grün, Closure-Notiz mit Lerneintrag in §7.

## 6. Risiken und offene Punkte

- Verhalten des echten Dienstes jenseits der Satzgrenze und bei `5xx` nach dem Schreiben ist nicht dokumentiert (open-iam SPEC-505 Nr. 8); die Emulation belegt das Protokollverhalten des Verbrauchers, nicht das von SAP — akzeptiertes Negativ, im Handbuch genannt; **Ausgang:** entschieden (Architect).
- Zwei Wirkungen in einer Regel, Regel auf `/oauth/token` — **Ausgang:** entschieden: eine Wirkung je Regel; `/oauth/token` ist als Pfad zulässig (nur `status`, `delay`).

**Raster Operation × Argumentart** (`AGENTS.md` §3.16; Ort: Vertragstext der Verwaltung und `SPEC-168` vor dem Start; Entscheidungen §1):

| Operation × Argumentart | Entscheidung | Fänger |
|---|---|---|
| Regel setzen × Feld fehlend / leer / unbekannt / doppelt | Abweisung des Bündels | Test je Form |
| Regel setzen × Dienst unbekannt oder Version `4.0` | Abweisung | Test |
| Regel setzen × `times` 0 / negativ / `nth` 0 | Abweisung | Test |
| Regel lesen / löschen × unbekannte Kennung | `404`, Bestand unverändert | Test |
| Aufruf × zwei Regeln treffen | die erste gilt | Test |
| Abbruch des Clients während `delay` | Regel zählt als getroffen, kein Zustand geändert (`before`) | Test |
| Wiederholung des Aufrufs | `nth` zählt Aufrufe, nicht Clients | Test |
| Herunterfahren | Regeln sind weg | Test |

## 7. Closure-Notiz

*Wird bei der Closure gefüllt.*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** Berührt ist allein der Default `*`. **Vorgelagert — offene Beobachtungen sichten:** der Planner beim Start. Alle berührten Sub-Areas GF.
