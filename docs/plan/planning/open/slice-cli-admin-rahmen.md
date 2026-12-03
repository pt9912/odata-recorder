# Slice slice-cli-admin-rahmen: Admin-Client, Rahmen und die Kommandos `health`, `diagnostics`, `coverage` und `session`

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.

**Welle:** ohne Welle — keine Closure-Bedingung außer der DoD dieses Slice (`modul-06-roadmap.md` §Wann Arbeit eine Welle braucht).

**Bezug:** [LH-FA-13](../../../../spec/lastenheft.md#lh-fa-13--management-und-diagnose-muss) (Verwaltung), [LH-QA-04](../../../../spec/lastenheft.md#lh-qa-04--datensicherheit) (Token nie in der Kommandozeile), [LH-RB-02](../../../../spec/lastenheft.md#lh-rb-02--http-schnittstelle) (Zertifikatsprüfung nicht abschaltbar), [LH-QA-05](../../../../spec/lastenheft.md#lh-qa-05--bedienbarkeit-und-fehlerdiagnose), [ADR-0037](../../adr/0037-einstellungen-und-verwaltung-auch-per-kommandozeile.md) (Proposed; Start erst bei `Accepted`). Der Lastenheft-Vorschlag `LH-FA-19` steht in der ADR und wartet auf den Owner (§4, §6).

**Berührte Spec-Stellen:** `SPEC-326` (Nr. 1 bis 12) · `SPEC-327` (Nr. 1, 2 für `health`, `diagnostics`, `coverage`, `session`; Nr. 4 bis 6) · `SPEC-005` · `SPEC-138` (Nr. 2, Kopf: Nachzug) · `SPEC-037` (eine Stufe, Nachzug) · `SPEC-201` (Konstanten) · `ARC-006`.

**Verantwortlich:** —

**Autor:** Architect. **Datum:** 2026-12-03.

---

## 1. Ziel und Abgrenzung

**Ziel:** Wer das Binary hat, fragt und steuert Sessions ohne fremden HTTP-Client: `odata-recorder session list`, `session create --service-id s`, `session close <id>`, `session exchanges <id>`, `session delete <id> --yes`, dazu `health`, `diagnostics` und `coverage --baseline-id`; Token aus Datei oder stdin, TLS wie der Server, Exit-Code je Fehlerklasse.

**Übernimmt aus `slice-cli-optionen` (Geber):** den Admin-Client und die Kommandos der Verwaltung (dort in §1 ausgeschlossen). Die Gruppen `import`, `workspace`, `snapshot` und den Vergleich der Mengen von Endpunkten und Kommandos nimmt `slice-cli-admin-gruppen` (führt sie in §1).

**Ausdrücklich NICHT in diesem Slice:**

- Die Kommandos `import`, `workspace`, `snapshot` — `slice-cli-admin-gruppen`; sie nutzen den Rahmen dieses Slice und ändern ihn nicht.
- Der Test „Menge der Routen gleich Menge der Kommandos“ in beide Richtungen (`SPEC-327` Nr. 3) — erst mit der letzten Gruppe vollständig (`slice-cli-admin-gruppen`); dieser Slice liefert die Richtung „jedes Kommando hat eine Route“.
- Eine Option, die die Zertifikatsprüfung abschaltet; ein Proxy; eine Weiterleitung; Wiederholung bei Fehler — verworfen (`SPEC-326` Nr. 3, 5): jede wäre ein Weg für das Token an eine falsche Stelle.
- Eine Rückfrage am Terminal — `--yes` oder Abbruch (`SPEC-326` Nr. 8); stdin gehört dem Token.
- Mehrere Seiten von `session exchanges` — der Client zeigt eine Seite (`SPEC-327` Nr. 7 c).

## 2. Definition of Done

- [ ] **L1** `src/adapters/driving/cli/` (neue Dateien für Client, Tabelle `AdminBefehle`, Renderer): Adresse, Token, Anfrage, Ausgabe, Exit-Klassen, `--yes`, Signal (`SPEC-326` Nr. 2 bis 10), die vier Gruppen dieses Slice nach `SPEC-327`; Tests nach den Rastern von `SPEC-326` Nr. 12 und `SPEC-327` Nr. 6, mit Fake für `Transport`, `Dateien`, `Stdin`, `Signale`.
- [ ] **L2** `src/bootstrap`: `Voreinstellung` aus `ADMIN_LISTEN`, TLS-Paar, `ADMIN_TOKEN_FILE`, `DATA_DIR` (`SPEC-326` Nr. 2); keine neue Variable; Test nach Nr. 12.
- [ ] **L3** Test „jedes Kommando hat eine Route“ in `src/bootstrap` (Hälfte von `SPEC-327` Nr. 3) und: die Namen der obersten Ebene sind die Konstanten von `cli.go`.
- [ ] **L4** `tests/e2e`: **eine neue Stufe** `TestE2EVerwaltung` von `make test-integration`: das Binary als Client gegen das Binary als Server im Container, ohne Netz, mit Token-Datei, Fälle `health`, `diagnostics`, `session list/create/close/exchanges/delete`, ein Fehlerfall je Klasse 4, 5, 6, ein Fall `--token`-Wert abgewiesen; Nachzug `SPEC-037` (Nummer der Stufe, Zeitbudget `SPEC-211` Nr. 4 gemessen) und der Zeile `make test-integration` in `harness/README.md` („elf Stufen“).
- [ ] **L5** Nachzug der Spezifikation im selben Commit: `SPEC-138` Kopf (der Client liest Dateien und stdin über `Konfig`, nie die Umgebung) und Nr. 2 (Menge), `SPEC-201` Nr. 5 b, *Stand* von `SPEC-326` und `SPEC-327`, `ARC-006` in `spec/architecture.md`.
- [ ] **L6** Handbuch: vier Zeilen in `Kommandos` (`health`, `diagnostics`, `coverage`, `session`; `import`, `workspace`, `snapshot` kommen mit ihren Konstanten im Folge-Slice), neuer Abschnitt `Verwaltung auf der Kommandozeile` (Aufruf, Adresse, Token aus Datei oder stdin, Klartext, Exit-Codes, die Gruppen dieses Slice als Tabelle Kommando und Verb), Beispiele gegen das Binary für die Fälle, die ohne Server laufen (Aufrufverstoß, `Bestätigung fehlt`, Verbindung fehlgeschlagen); der Abschnitt `Admin-Schnittstelle` nennt die Kommandos als Weg neben `curl`.
- [ ] `make gates` grün (`make a-check`: das Paket `cli` importiert nur die Standardbibliothek; `make test-security`; `make katalog-check`: Konstanten ohne Zeile sind rot).
- [ ] Review durchgeführt, Report unter `docs/reviews/` liegt vor, kein Self-Review.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag; Beobachtungs-Register fortgeschrieben oder „keine Beobachtung angefallen“ in §7; jedes Risiko aus §6 trägt einen Ausgang.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/adapters/driving/cli/` (Client, Befehlstabelle, Renderer), Tests | neu | `SPEC-326`, `SPEC-327` |
| `src/bootstrap/` (Voreinstellung, Verdrahtung in `Konfig`), Tests | update | `SPEC-326` Nr. 2 |
| `tests/e2e/` | update | L4, neue Stufe |
| `spec/spezifikation.md`, `spec/architecture.md`, `harness/vertraege/SPEC-037-test-integration.md`, `harness/vertraege/SPEC-201-handbuch-katalog.md`, `harness/README.md` | update | L4, L5 |
| `docs/user/benutzerhandbuch.md`, `docs/user/beispiele/` | update, neu | L6 |

Nicht anzufassen, aber zu prüfen: `.a-check.yml` (das Paket `cli` braucht keine Kante: es importiert nur die Standardbibliothek; ein neuer Import eines Driving Adapters wäre ein Befund), `make test-security` (das Token erscheint in keinem Log; der Client schreibt keinen), `SPEC-299` (Loopback-Namen sind dieselben).

**Zusage · Fänger** (Tabelle `SPEC-326` Nr. 12 und Raster `SPEC-327` Nr. 6 sind die Zusagen; der Implementer trägt Mutation und roten Test nach dem Lauf ein, `AGENTS.md` §3.10; der Fake-Transport hält jedes Argument fest und zählt jede Operation):

| Nr. | Zusage | Fänger | Mutation (vom Implementer zu fahren) | Klasse |
|---|---|---|---|---|
| A1 | Voreinstellung aus `ADMIN_LISTEN`, TLS-Paar, Token-Pfad; keine neue Variable | Schleife 4 Hosts × 3 TLS-Fälle × 2 Token-Fälle in `src/bootstrap` | `0.0.0.0` nicht ersetzen; nur `ADMIN_TLS_CERT` prüfen | andere |
| A2 | Adresse: Form; Klartext nur an Loopback; kein Abschalten; keine Weiterleitung; kein Proxy | Schleife über 8 Formen × Hosts; Fake mit 302; Proxy-Variable | Loopback-Prüfung auf Präfix; Weiterleitung folgen; Proxy zulassen | andere |
| A3 | Token: eine Quelle, Wert als Option abgewiesen, Randformen der Datei, nie in einer Ausgabe | Schleife 8 Randformen × Datei, stdin; `--token x`; Schleife über alle Ausgänge | zwei Quellen zulassen; Token in die Meldung; `health` sendet `Authorization` | andere |
| A4 | genau eine Anfrage, Form nach Tabelle, Zeitgrenze, Grenze der Antwort | Schleife alle Befehle: ein Aufruf, Methode, Pfad, Query, Body; hängender Fake; 64 MiB + 1 | Retry; Query-Reihenfolge; Grenze streichen | andere |
| A5 | Ausgabe `json` byte-gleich, `text` nach Nr. 6 | Fälle Objekt, Array von Objekten, Array von Skalaren, leer, kein JSON, `health` | Bytes verändern; Anführungszeichen im Text | andere |
| A6 | Klasse je Status und Code | Schleife 17 Status/Code × Klasse; 4 Verbindungsfälle | 409 als 5; 400 als 1; 404 mit `E2102` als 5 | andere |
| A7 | `--yes` nur bei vier Vorgängen, vor Token und Anfrage | Schleife über Befehle; `Dateien` und `Transport` null Aufrufe ohne `--yes` | Prüfung nach dem Token; `--yes` an jedem Kommando erlauben | andere |
| A8 | Signal bricht ab (130, 143); ohne Verwaltung kein Signal | Fake hängt, `Signale` liefert; Zähler | Exit-Code vertauschen; Signal für `help` anmelden | nebenläufig |
| A9 | Randformen der Verben, Argumente, Optionen (Raster `SPEC-327` Nr. 6) | Schleifen je Zeile des Rasters | Verb ohne Fehler durchlassen; Argument nicht escapen | andere |
| A10 | Hilfe je Kommando und Verb | Schleife Befehle × vier Formen | Verb in der Hilfe fehlt | andere |
| A11 | jedes Kommando hat eine Route des Servers (Hälfte von Nr. 3) | Test in `src/bootstrap` gegen die Routen des Root | Muster in der Tabelle ändern | andere |
| A12 | Weg gegen den echten Listener | `TestE2EVerwaltung` (L4) | `Authorization` nicht senden | andere |

A8 ist `nebenläufig` (Abbruch im laufenden Aufruf): sein Fänger zählt die Wirkung (Exit-Code, leeres stdout) und wartet nicht auf ein Datenrennen; `make test-race` fängt das Fehlen einer Ordnung zwischen Signal und Rückkehr je Prozess, der Planner setzt die Klasse für die Marke.

## 4. Trigger

**Start** (`next` → `in-progress`): (1) `slice-cli-optionen` und `slice-cli-modus-kommandos` liegen in `done/` (dieselbe Datei `cli.go`, dieselbe Quelle der Optionen); (2) [ADR-0037](../../adr/0037-einstellungen-und-verwaltung-auch-per-kommandozeile.md) ist `Accepted`; (3) der Owner hat den Change Request `LH-FA-19` freigegeben und das Lastenheft ist auf 1.3.0 (1.1.0 und 1.2.0 tragen die Change Requests zu `LH-FA-17`; der Umfang der Verwaltung und `--yes` sind entschieden); lehnt er den Change Request ab, entfällt dieser Slice mit seinem Folger (Übergang nach `done/` mit dem Grund in §7).

**Marke und Schnitt:** setzt der Planner vor dem ersten Code-Commit nach `SPEC-128` Nr. 1 (Metrik `AGENTS.md` §3.14). Hinweis des Architect: A8 ist `nebenläufig`, der Fake-Transport zählt als `fakes`; der Slice ist der größte der vier. **Vorab benannter Schnitt-Kandidat:** die Gruppe `session` (nur Tabellenzeilen und ihre Fänger, kein eigener Mechanismus) als letzter Teil in eigenem Commit; der Rahmen mit `health`, `diagnostics`, `coverage` bleibt.

**Rückführungen:** `in-progress` → `next`: die Marke ist überschritten, der benannte Schnitt ist die Gruppe `session`. `in-progress` → `open`: eine Änderung der Admin-API (`SPEC-005`), die Routen verschiebt.

## 5. Closure-Trigger

DoD vollständig, `make gates` grün, Review und Verifier je einmal, Closure-Notiz mit Lerneintrag geschrieben, dann reiner `git mv` nach `done/`.

## 6. Risiken und offene Punkte

Randformen: `SPEC-326` Nr. 3 bis 10 und das Raster `SPEC-327` Nr. 6, je Zeile Ort und Fänger. Entscheidet der Implementer eine Form, die dort fehlt, hält er an und gibt sie an den Architect zurück (`AGENTS.md` §3.12, §3.13).

- **Freigabe des Change Requests `LH-FA-19`** durch den Owner (das Lastenheft ist `Accepted` 1.0.0, die Änderung ist ein Change Request auf 1.3.0, da 1.1.0 und 1.2.0 die Change Requests zu `LH-FA-17` tragen: Muss, Soll oder kein Change Request) — **Ausgang:** offen — Adresse: User (Owner), über den Orchestrator; der Start (§4, Nr. 3) wartet darauf. Entschieden vom Owner (2026-12-03, „alles muss auch mit commands und optionen gehen“): Umfang alle 17 Endpunkte und `GET /healthz`, die vier zerstörenden Vorgänge nur mit `--yes`.
- Das Paket `cli` liest nach der Entscheidung Dateien und stdin — **Ausgang:** entfallen: über austauschbare Quellen, nie die Umgebung (`SPEC-326` Nr. 1); `make a-check` hält die Importe, die Tests laufen ohne Platte.
- Der Client prüft keine Rechte der Token-Datei — **Ausgang:** akzeptiertes Negativ: einmaliger, harmloser Blindfleck; der Server prüft sie beim Erzeugen und Laden (`SPEC-239` Nr. 1 d). Folge: ein weltlesbares Token fällt dem Client nicht auf.
- Ein abgebrochener schreibender Aufruf kann ausgeführt sein (`SPEC-326` Nr. 9) — **Ausgang:** akzeptiertes Negativ; der Zustand ist mit `list` oder `show` lesbar.
- Fake und Server weichen in einer Randform ab — **Ausgang:** entfallen für die Gruppen dieses Slice: `TestE2EVerwaltung` (L4) fährt sie gegen den echten Listener; für `import`, `workspace`, `snapshot` trägt es der Folge-Slice.
- Die neue Stufe verlängert `make test-integration` — **Ausgang:** entfallen: das Zeitbudget (`SPEC-211` Nr. 4) wird mit der Lieferung gemessen und nachgetragen; sprengt es die Frist, geht der Fall an den Planner.
- Zwei Slices ändern `cli.go` zugleich — **Ausgang:** entfallen: Reihenfolge im Trigger (§4, Nr. 1).

## 7. Closure-Notiz

*(bei Closure)*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** Sub-Area `*` (`REPO`, Greenfield), nicht zu grob (ein Paket, ein Root, ein Handbuch-Abschnitt).

**Vorgelagert — offene Beobachtungen sichten:** das Register `docs/plan/planning/observations/` ist durchgegangen; `auswahl-statt-menge-der-konfiguration` gilt: A2, A3, A6, A9 und A10 sind Schleifen über die ganze Menge (Formen, Status, Befehle), A11 über beide Mengen.

Alle berührten Sub-Areas GF.
