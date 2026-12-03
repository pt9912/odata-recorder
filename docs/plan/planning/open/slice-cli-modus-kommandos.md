# Slice slice-cli-modus-kommandos: Die Kommandos `record`, `replay`, `mock` und `hybrid`

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.

**Welle:** ohne Welle — keine Closure-Bedingung außer der DoD dieses Slice (`modul-06-roadmap.md` §Wann Arbeit eine Welle braucht).

**Bezug:** [LH-QA-05](../../../../spec/lastenheft.md#lh-qa-05--bedienbarkeit-und-fehlerdiagnose), [LH-FA-13](../../../../spec/lastenheft.md#lh-fa-13--management-und-diagnose-muss), [ADR-0037](../../adr/0037-einstellungen-und-verwaltung-auch-per-kommandozeile.md) (Proposed; Start erst bei `Accepted`).

**Berührte Spec-Stellen:** `SPEC-325` (Nr. 7, 9, 10, 11) · `SPEC-138` (Nr. 2, 10, 11: Nachzug) · `SPEC-201` Nr. 5 (Konstanten als Kommandos) · `SPEC-200`.

**Verantwortlich:** —

**Autor:** Architect. **Datum:** 2026-12-03.

---

## 1. Ziel und Abgrenzung

**Ziel:** `odata-recorder mock --listen 127.0.0.1:9000` startet den Dienst im Modus `mock`; `record`, `replay` und `hybrid` ebenso; das Kommando setzt `MODE` mit dem Rang einer Option, `--mode` dahinter ist ein Aufrufverstoß.

**Übernimmt aus `slice-cli-optionen` (Geber):** die vier Kommandos und die Regel für Konstanten in `cli.go` (`SPEC-138` Nr. 10: heute sind Betriebsarten dort verboten). Die Adresse ist dieser Slice; sein Geber ist in dessen §1 als ausgeschlossen genannt.

**Ausdrücklich NICHT in diesem Slice:**

- Weitere Kurzformen (`start --mode`, Aliase, `serve`) — `start` bleibt der allgemeine Weg; ein Alias ist ein weiteres Kommando im Katalog und im Handbuch ohne Anlass.
- Ein Kommando je Modus für `config` — `config --mode record` genügt; `config` ändert den Modus nicht aus einem Kommandonamen (`SPEC-325` Nr. 8).
- Änderungen an `SPEC-322` (das Image startet mit `start`; `docker run <Image> mock` wirkt über das ersetzte Standardargument, kein Vertrag).

## 2. Definition of Done

- [ ] **L1** `src/adapters/driving/cli/`: die Konstanten `record`, `replay`, `mock`, `hybrid`, `Aufruf.Modus`, Ablehnung `--mode` (`SPEC-325` Nr. 4 f, 7), Hilfe je Kommando (Nr. 9); Tests nach dem Raster (Zeile *`--mode` hinter einem Modus-Kommando*).
- [ ] **L2** `src/bootstrap`: `Modus` des `Aufruf` schlägt die Umgebung `MODE` und ist der Wert von `MODE` für die Prüfung (`SPEC-325` Nr. 7); Test je Modus.
- [ ] **L3** Nachzug: `SPEC-138` Nr. 2 (Menge), Nr. 10 (Betriebsarten sind Kommandos), Nr. 11 (Raster); *Stand* in `SPEC-325`.
- [ ] **L4** Handbuch: vier Zeilen in `Kommandos`; Abschnitt `Dienst starten und beenden` nennt die Kommandos; Beispiel eines Aufrufs `mock` mit Option (ein Fall, der startet und scheitert vorhersagbar, etwa `mock` ohne `PUBLIC_BASE_URL` bei `--listen 0.0.0.0:8080`, wie die bestehenden Beispiele).
- [ ] **L5** `tests/e2e`: je Modus ein Start über das Kommando statt über `start` mit `MODE` (ein Fall je Modus in einer bestehenden Stufe).
- [ ] `make gates` grün (`make katalog-check`: vier Konstanten, vier Zeilen, im selben Commit).
- [ ] Review durchgeführt, Report unter `docs/reviews/` liegt vor, kein Self-Review.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag; Beobachtungs-Register fortgeschrieben oder „keine Beobachtung angefallen“ in §7; jedes Risiko aus §6 trägt einen Ausgang.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/adapters/driving/cli/cli.go`, Tests | update | vier Konstanten, Wahl des Modus |
| `src/bootstrap/start.go` (und Tests) | update | Rang des Modus vor der Umgebung |
| `spec/spezifikation.md` | update | L3 |
| `docs/user/benutzerhandbuch.md`, `docs/user/beispiele/` | update, neu | L4 |
| `tests/e2e/` | update | L5 |

**Zusage · Fänger:**

| Nr. | Zusage | Fänger | Mutation (vom Implementer zu fahren) | Klasse |
|---|---|---|---|---|
| M1 | `<modus>` ruft `Start` mit `Modus` gleich dem Kommandonamen, je Modus | Schleife über vier Kommandos, Fake von `Start` hält `Aufruf` fest | ein Kommando auf den falschen Modus legen | andere |
| M2 | `--mode` hinter einem Modus-Kommando ist Aufrufverstoß, auch mit gleichem Wert | Schleife 4 Kommandos × (gleich, anders) | gleichen Wert durchlassen | andere |
| M3 | das Kommando schlägt die Umgebung `MODE` | Schleife 4 × Umgebung anders: wirksamer Modus gleich dem Kommando | Umgebung gewinnen lassen | andere |
| M4 | Exit-Codes, Signale und Pflichten wie `start` | Schleife 4 × Fälle des Bestands (Konfigurationsfehler 1, Signal 0, zweites Signal 130) | `Signale` für ein Kommando nicht anmelden | andere |
| M5 | Hilfe je Modus-Kommando: gleiche Optionen wie `start` | Schleife 4 × Hilfe: Zeilen gleich `help start` bis auf die Aufrufzeile | Option fehlt | andere |
| M6 | vier Konstanten, vier Zeilen im Handbuch | `make katalog-check`; Test: `cli.go` führt keine weitere Konstante `^[a-z]+$` | Zeile entfernen; Konstante `serve` | andere |
| M7 | Start im Container über das Kommando je Modus | `tests/e2e` (L5) | `MODE` nicht setzen | andere |

## 4. Trigger

**Start** (`next` → `in-progress`): `slice-cli-optionen` liegt in `done/` (dieselben Dateien, dieselbe Tabelle), [ADR-0037](../../adr/0037-einstellungen-und-verwaltung-auch-per-kommandozeile.md) ist `Accepted`.

**Marke und Schnitt:** setzt der Planner vor dem ersten Code-Commit nach `SPEC-128` Nr. 1 (Metrik `AGENTS.md` §3.14). Hinweis des Architect: kleiner Slice (7 Zeilen `andere`, wenig Produktcode); keine Schnittfrage zu erwarten.

**Rückführungen:** `in-progress` → `open`: ein Konflikt mit einem Slice, der `cli.go` zugleich ändert (`slice-cli-admin-rahmen` ändert dieselbe Datei; die beiden laufen nicht zugleich).

## 5. Closure-Trigger

DoD vollständig, `make gates` grün, Review und Verifier je einmal, Closure-Notiz mit Lerneintrag geschrieben, dann reiner `git mv` nach `done/`.

## 6. Risiken und offene Punkte

Randformen: `SPEC-325` Nr. 7 und das Raster Nr. 11; jede Zeile mit Ort und Fänger. Entscheidet der Implementer eine Form, die dort fehlt, hält er an und gibt sie an den Architect zurück (`AGENTS.md` §3.12, §3.13).

- `SPEC-138` Nr. 10 verbietet heute Konstanten für Betriebsarten (Grund: `make katalog-check`) — **Ausgang:** entfallen: der Nachzug (L3) ersetzt die Regel durch „jede Konstante ist ein Kommando mit Zeile im Handbuch“, und der Katalog fängt beides.
- Ein Skript ruft `start` mit `MODE` (Image, Compose, CI) — **Ausgang:** entfallen: `start` bleibt unverändert gültig, die Kommandos sind additiv.
- Zwei Slices ändern `cli.go` zugleich (`slice-cli-admin-rahmen`) — **Ausgang:** entfallen: Reihenfolge `slice-cli-modus-kommandos` vor `slice-cli-admin-rahmen` im Trigger des zweiten.

## 7. Closure-Notiz

*(bei Closure)*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** Sub-Area `*` (`REPO`, Greenfield), nicht zu grob.

**Vorgelagert — offene Beobachtungen sichten:** das Register `docs/plan/planning/observations/` ist durchgegangen; die Beobachtung `auswahl-statt-menge-der-konfiguration` gilt: die Fänger M1 bis M5 laufen als Schleife über alle vier Kommandos.

Alle berührten Sub-Areas GF.
