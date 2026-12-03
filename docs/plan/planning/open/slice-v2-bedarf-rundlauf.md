# Slice slice-v2-bedarf-rundlauf: Rundlauf des Bedarfs von open-iam am Binary (Meilenstein M8a)

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese Datei liegt (`open/`, `next/`, `in-progress/`, `done/`); er wechselt nur durch `git mv`, siehe Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.

**Welle:** `welle-odata-v2-protokoll` (geplant, Roadmap *Nächste Wellen*), letzter Slice vor dem Rest von M8.

**Bezug:** [LH-FA-17](../../../../spec/lastenheft.md#lh-fa-17--weitere-odata-versionen-kann) Zusagen c, d, e, h, i, j, k, l, `LH-QA-02`, `LH-RB-01`

**Berührte Spec-Stellen:** keine neuen; Test und Beleg (`SPEC-037`, `SPEC-211` Zeitbudget, `LH-FA-17.a`).

**Verantwortlich:** —

**Autor:** pt9912 (Architect-Lauf, Bedarf von open-iam). **Datum:** 2026-12-03.

---

## 1. Ziel und Abgrenzung

**Ziel:** Ein Test am Binary fährt die Aufrufe, die der Connector von open-iam nach SPEC-505 bis SPEC-507 macht, gegen einen Referenzdienst V2 im Modus `mock` und belegt das Orakel von SF-E2E-001, -003, -004, -005, -007 und -009, soweit es den Recorder betrifft.

**Ablauf (am Bedarf):** Token holen; `$metadata` als Atom für zwei Entitäten und `Entity('<Name>')`; Lesen mit `paging=snapshot`, `customPageSize=1000`, `fromDate` und `toDate=9999-12-31`, `$filter` mit `in`, mehr als eine Seite, `__next` ungeändert folgen, Kopf prüfen; `User` mit `paging=cursor`; Schreiben per `upsert` (ein Satz, Ergebnis `status`/`httpCode`) und per `POST User('<id>')` mit `X-HTTP-METHOD: MERGE`; Lesen nach Schreiben, mit Sichtbarkeitsfenster; Fehlerinjektion je Fall; Journal prüfen (allein `GET` und die zwei Schreibwege, nie `purgeType`, `operation`, `PUT`).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Der Lauf von open-iam selbst gegen den Recorder — Sache des Verbrauchers; der Slice belegt die Zusagen am Binary.
- `$expand`, `Edm.DateTimeOffset`, Funktionsimport-Ausführung, Hybrid — später ([welle-odata-v2-iam](../welle-odata-v2-iam.md), [welle-odata-v2-schreiben](../welle-odata-v2-schreiben.md), `welle-odata-v2-hybrid-funktionen`).
- Beleg-Stand der Abnahme — folgt dem Rundlauf von M8.

## 2. Definition of Done

- [ ] Test am Binary (Stufe von `make test-integration`) mit dem Ablauf oben, je Schritt das Orakel; Zeitbudget nach `SPEC-211` Nr. 4 gehalten.
- [ ] Handbuch: Kapitel *Emulation von SAP SuccessFactors* (Ablauf, Einstellungen, Grenzen: nicht durchgesetzte Annotationen, keine Signaturprüfung).
- [ ] `make gates` grün; Review, Closure-Notiz mit Beleg-Zeile je Zusage (Grundlage von M8a), Register.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `tests/integration` (Rundlauf), Referenzdienst V2 | add/update | Beleg |
| `docs/user/benutzerhandbuch.md` | update | Kapitel |

**Zusage · Fänger:** je Schritt des Ablaufs ein Fall; der Rundlauf ist selbst der Fänger der Zusammenarbeit der Slices. Eine Mutation je Zusage fährt der Slice des Vertrags (nicht dieser); dieser Slice nennt je Zusage den Test und die Stelle (Tabelle in §7).

## 4. Trigger

**Start:** `slice-v2-filter-in`, `slice-v2-paging-modi`, `slice-v2-zeitscheiben`, `slice-v2-fremdoptionen`, `slice-v2-mutationen`, `slice-v2-upsert`, `slice-v2-sichtbarkeitsfenster`, `slice-v2-sap-annotationen`, `slice-v2-token-endpunkt`, `slice-v2-journal` und `slice-v2-fehlerinjektion` liegen in `done/`. **Marke:** setzt der Planner nach `SPEC-128` Nr. 1.

## 5. Closure-Trigger

DoD vollständig, Review und Verifikation ohne offenes HIGH oder MEDIUM, `make gates` grün, Closure-Notiz mit der Beleg-Tabelle in §7.

## 6. Risiken und offene Punkte

- Zeitbudget (der Ablauf wartet auf Fristen): mit Fake-Uhr oder Fristen unter 1 s — **Ausgang:** offen.
- Eine Randform, die ein Slice offen ließ, kehrt hier zurück — **Ausgang:** offen; Rückgabe an den Planner.

## 7. Closure-Notiz

*Wird bei der Closure gefüllt.*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** Berührt ist allein der Default `*`. **Vorgelagert — offene Beobachtungen sichten:** der Planner beim Start. Alle berührten Sub-Areas GF.
