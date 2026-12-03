# Slice slice-cli-admin-gruppen: Die Kommandos `import`, `workspace` und `snapshot` und der Vergleich der Endpunkte mit den Kommandos

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.

**Welle:** ohne Welle — keine Closure-Bedingung außer der DoD dieses Slice (`modul-06-roadmap.md` §Wann Arbeit eine Welle braucht).

**Bezug:** [LH-FA-13](../../../../spec/lastenheft.md#lh-fa-13--management-und-diagnose-muss), [LH-FA-18](../../../../spec/lastenheft.md#lh-fa-18--recording-daten-in-mock-baseline-importieren-muss) (Import), [LH-FA-09](../../../../spec/lastenheft.md#lh-fa-09--isolierte-workspaces-und-reset-muss) und [LH-FA-10](../../../../spec/lastenheft.md#lh-fa-10--snapshot-verwaltung-muss) (Workspaces, Snapshots), [ADR-0037](../../adr/0037-einstellungen-und-verwaltung-auch-per-kommandozeile.md) (Proposed; Start erst bei `Accepted`).

**Berührte Spec-Stellen:** `SPEC-327` (Nr. 2 für `import`, `workspace`, `snapshot`; Nr. 3, 6) · `SPEC-326` (unverändert, Nutzung) · `SPEC-047`, `SPEC-297`, `SPEC-298` (Bodies, Antworten) · `SPEC-037` (Fälle der Stufe) · `SPEC-138` (Nr. 2: Nachzug) · `SPEC-201` (Konstanten).

**Verantwortlich:** —

**Autor:** Architect. **Datum:** 2026-12-03.

---

## 1. Ziel und Abgrenzung

**Ziel:** Jeder Endpunkt der Admin-API hat ein Kommando: dieser Slice liefert die letzten zehn (`import create/show`, `workspace list/create/show/delete/reset`, `snapshot list/create/restore`) und den Test, der die Menge der Routen des Servers mit der Menge der Kommandos in beide Richtungen vergleicht.

**Übernimmt aus `slice-cli-admin-rahmen` (Geber):** die Gruppen `import`, `workspace`, `snapshot` und die zweite Hälfte des Vergleichs (`SPEC-327` Nr. 3); dort in §1 als ausgeschlossen genannt.

**Ausdrücklich NICHT in diesem Slice:**

- Eine Änderung am Rahmen (`SPEC-326`): Adresse, Token, Anfrage, Ausgabe, Exit-Codes — er ist geliefert; ein Bedarf geht an den Architect (`AGENTS.md` §3.13).
- Die Optionen `--conflict-policy` und `--target` für `import create` — die Spezifikation lässt je einen Wert zu (`SPEC-327` Nr. 2, *Entscheidung*).
- Ein Kommando zum Auflisten oder Löschen eines Imports — die Admin-API führt keinen Endpunkt dafür (`SPEC-297` Nr. 1); die Menge der Kommandos folgt der der Endpunkte.
- Ein Kommando je Endpunkt, den die Admin-API später bekommt — das macht der Slice des Endpunkts; der Vergleich macht ihn rot, bis das Kommando da ist.

## 2. Definition of Done

- [ ] **L1** `src/adapters/driving/cli/`: die Zeilen von `import`, `workspace`, `snapshot` in `AdminBefehle` (Optionen, Argumente, Body, `--yes` bei `workspace delete`, `workspace reset`, `snapshot restore`); die drei Konstanten; Tests nach dem Raster `SPEC-327` Nr. 6 für die neuen Zeilen.
- [ ] **L2** Test in `src/bootstrap`: Menge der (Methode, Muster) der Routen, die der Root dem Admin-Adapter übergibt (vier Modi), vereinigt mit `GET /healthz`, gleich der Menge in `AdminBefehle()`, beide Richtungen; die Namen der obersten Ebene gleich den Konstanten; jedes Paar Kommando und Verb im Handbuch (`SPEC-327` Nr. 3).
- [ ] **L3** `tests/e2e`: die Stufe `TestE2EVerwaltung` (aus `slice-cli-admin-rahmen`) um je einen Fall für `import create/show`, `workspace create/list/show/reset/delete` und `snapshot create/list/restore` gegen den echten Listener erweitert; Fehlerfälle `ODR-E7008` (Restore einer Baseline), `ODR-E6102` (gleiche `import_id`, anderer Inhalt) mit Exit 6; Nachzug `SPEC-037`.
- [ ] **L4** Handbuch: drei Zeilen in `Kommandos`; Tabelle der Verben im Abschnitt `Verwaltung auf der Kommandozeile` vollständig (18 Zeilen); ein durchgehendes Beispiel (Aufnahme importieren, Workspace anlegen, Snapshot, Reset) als Ablauf in Prosa mit den Kommandos, soweit es ohne laufenden Dienst belegbar ist.
- [ ] **L5** Nachzug: *Stand* von `SPEC-327` Nr. 3, `SPEC-138` Nr. 2 (Menge der Kommandos).
- [ ] `make gates` grün.
- [ ] Review durchgeführt, Report unter `docs/reviews/` liegt vor, kein Self-Review.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag; Beobachtungs-Register fortgeschrieben oder „keine Beobachtung angefallen“ in §7; jedes Risiko aus §6 trägt einen Ausgang.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/adapters/driving/cli/` (Tabelle, Konstanten, Tests) | update | zehn Zeilen, drei Konstanten |
| `src/bootstrap/` (Vergleichstest) | neu | `SPEC-327` Nr. 3 |
| `tests/e2e/` | update | L3 |
| `docs/user/benutzerhandbuch.md`, `docs/user/beispiele/` | update | L4 |
| `spec/spezifikation.md`, `harness/vertraege/SPEC-037-test-integration.md` | update | L3, L5 |

**Zusage · Fänger:**

| Nr. | Zusage | Fänger | Mutation (vom Implementer zu fahren) | Klasse |
|---|---|---|---|---|
| G1 | Menge der Endpunkte gleich Menge der Kommandos, beide Richtungen | Test L2 mit je einer Mutation je Richtung | Zeile entfernen; synthetische Route ohne Kommando anfügen; Muster ändern; Kommando ohne Route anfügen | andere |
| G2 | Namen der obersten Ebene = Konstanten von `cli.go`; Verben im Handbuch | Test L2 | Konstante entfernen; Verb im Handbuch umbenennen | andere |
| G3 | Form von Anfrage und Body je neuer Zeile (Schlüssel, Reihenfolge, optionale Felder fehlen) | Schleife über die zehn Zeilen im Fake | `source_session_ids` als Zeichenkette; optionales Feld als `null` | andere |
| G4 | `--yes` bei `workspace delete`, `workspace reset`, `snapshot restore`; `snapshot create` und `workspace create` ohne | Schleife über die zehn: `--yes` nur bei den drei | `--yes` bei `snapshot create` verlangen | andere |
| G5 | Pfadwerte werden escaped, Argumente nicht leer (`workspace-id`) | Schleife 8 Sonderwerte × Befehle mit Argument | `url.PathEscape` weglassen | andere |
| G6 | Klasse je Code des Endpunkts (`E7001`, `E7002`, `E7006`, `E7007`, `E7008`, `E5005`, `E6004`, `E6101`, `E6102`, `E7005`) | ein Fall je Code gegen den Fake | 422 als 5 | andere |
| G7 | Weg gegen den echten Listener, je Gruppe | `TestE2EVerwaltung` (L3) | Body nicht senden | andere |
| G8 | Handbuch: Zeilen, Tabelle der Verben | `make katalog-check`, `make handbuch-check`, Test L2 | Zeile entfernen | andere |

## 4. Trigger

**Start** (`next` → `in-progress`): `slice-cli-admin-rahmen` liegt in `done/` (Rahmen, Tabelle, Stufe). Die Antwort des Owners ist dort schon Bedingung.

**Marke und Schnitt:** setzt der Planner vor dem ersten Code-Commit nach `SPEC-128` Nr. 1 (Metrik `AGENTS.md` §3.14). Hinweis des Architect: zehn Tabellenzeilen ohne neuen Mechanismus, ein Vergleichstest, eine erweiterte Stufe; kleiner als der Vorgänger; keine Schnittfrage zu erwarten.

**Rückführungen:** `in-progress` → `open`: eine Änderung der Admin-API, die Routen verschiebt.

## 5. Closure-Trigger

DoD vollständig, `make gates` grün, Review und Verifier je einmal, Closure-Notiz mit Lerneintrag geschrieben, dann reiner `git mv` nach `done/`.

## 6. Risiken und offene Punkte

Randformen: das Raster `SPEC-327` Nr. 6 und `SPEC-326` Nr. 7; je Zeile Ort und Fänger. Entscheidet der Implementer eine Form, die dort fehlt, hält er an und gibt sie an den Architect zurück (`AGENTS.md` §3.12, §3.13).

- Eine Route kommt zwischen Planung und Start hinzu (andere Welle) — **Ausgang:** entfallen: der Vergleich (L2) wird rot und führt das Kommando als Bedarf in diesen Slice oder an den Slice der Route.
- `import create` braucht `--import-id` als Pflicht (`SPEC-327` Nr. 2); ein Aufrufer ohne stabile ID — **Ausgang:** entschieden mit Grund im Vertrag (Idempotenz); das Handbuch zeigt ein Beispiel mit der ID.
- Der Vergleich liest die Routen des Root, nicht die Tabelle `SPEC-005` — **Ausgang:** akzeptiertes Negativ: eine Route, die der Root nie registriert, fehlt in beiden Mengen; Folge: ein Endpunkt, den die Spezifikation führt und der Code nie baut, bekommt kein Kommando; die Prüfung der Spezifikation gegen den Code ist Sache der Verträge der Endpunkte.
- Die Stufe verlängert `make test-integration` weiter — **Ausgang:** entfallen: Messung im Rahmen von `SPEC-211` Nr. 4 beim Lieferung.

## 7. Closure-Notiz

*(bei Closure)*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** Sub-Area `*` (`REPO`, Greenfield), nicht zu grob.

**Vorgelagert — offene Beobachtungen sichten:** das Register `docs/plan/planning/observations/` ist durchgegangen; `auswahl-statt-menge-der-konfiguration` gilt: G1 vergleicht die Mengen, G3 bis G6 laufen als Schleife über alle zehn Zeilen und alle Codes.

Alle berührten Sub-Areas GF.
