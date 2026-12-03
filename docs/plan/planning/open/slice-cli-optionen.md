# Slice slice-cli-optionen: Jede Einstellung als Option von `start` und `config`, Tabelle, Rangfolge, Hilfe je Kommando

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.

**Welle:** ohne Welle — keine Closure-Bedingung außer der DoD dieses Slice (`modul-06-roadmap.md` §Wann Arbeit eine Welle braucht); er gehört mit `slice-cli-modus-kommandos`, `slice-cli-admin-rahmen` und `slice-cli-admin-gruppen` zu einer Entscheidung, die Slices sind einzeln lieferbar.

**Bezug:** [LH-QA-05](../../../../spec/lastenheft.md#lh-qa-05--bedienbarkeit-und-fehlerdiagnose), [LH-FA-13](../../../../spec/lastenheft.md#lh-fa-13--management-und-diagnose-muss) (Betriebsmodus beim Prozessstart gewählt), [ADR-0037](../../adr/0037-einstellungen-und-verwaltung-auch-per-kommandozeile.md) (Proposed; der Start wartet auf `Accepted`, §4). Das Lastenheft braucht für diesen Slice keine Änderung: es nennt weder Umgebung noch Kommandozeile.

**Berührte Spec-Stellen:** `SPEC-325` (Nr. 1 bis 13) · `SPEC-138` (Nr. 2, 3 b (5), 4, 10, 11: Nachzug) · `SPEC-110` (Kopf: Nachzug) · `SPEC-201` Nr. 5 b (Satz über Optionen: Nachzug) · `SPEC-200` (Beispiele gegen das Binary) · `ARC-006` (Rolle: Optionen).

**Verantwortlich:** —

**Autor:** Architect. **Datum:** 2026-12-03.

---

## 1. Ziel und Abgrenzung

**Ziel:** Wer `odata-recorder start` oder `config` aufruft, kann jede Einstellung der Startkonfiguration als Option geben (`--listen 127.0.0.1:9000`), die Option schlägt die Umgebung, `config` zeigt die wirksame Konfiguration mit der Quelle je Schlüssel, und `help <Kommando>` oder `<Kommando> --help` listet die Optionen aus der einen Tabelle.

Der Vertrag ist vor dem Code in `SPEC-325` entschieden (Tabelle Nr. 2, Form Nr. 3, Ablehnung Nr. 4, Rangfolge Nr. 5, Geheimnisregel Nr. 6, `config` Nr. 8, Hilfe Nr. 9, Raster Nr. 11).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Die Modus-Kommandos `record`, `replay`, `mock`, `hybrid` — eigener Slice `slice-cli-modus-kommandos` (führt sie in §1; sie ändern die Regel für Konstanten in `cli.go`, `SPEC-138` Nr. 10, und brauchen die Optionen dieses Slice).
- Die Kommandos der Verwaltung (`health` bis `snapshot`) und der HTTP-Client — `slice-cli-admin-rahmen` und `slice-cli-admin-gruppen` (führen sie in §1); sie hängen an der Antwort des Owners auf die Lastenheft-Frage der ADR, dieser Slice nicht.
- Eine Zeile mit Geheim `ja` in der Tabelle — kein Schlüssel der Konfiguration trägt ein Geheimnis als Wert ([ADR-0037](../../adr/0037-einstellungen-und-verwaltung-auch-per-kommandozeile.md), Kontext); die Regel `-file`/`-stdin` (`SPEC-325` Nr. 6) ist Teil dieses Slice und wird mit einer synthetischen Tabelle geprüft, die Zeile kommt mit dem ersten Schlüssel, der sie braucht.
- Eine Konfigurationsdatei und das Ende der Umgebung — verworfen und nicht verlangt ([ADR-0037](../../adr/0037-einstellungen-und-verwaltung-auch-per-kommandozeile.md), Alternative D); die Umgebung bleibt gleichberechtigt.
- Option je Eintrag von `SERVICES_FILE` — die Datei bleibt der Weg für mehrere Services (`SPEC-110` Nr. 9); eine Option würde eine zweite Syntax für Services eröffnen.
- Eine dritte Spalte der Handbuch-Tabelle `Einstellungen` — `SPEC-201` Nr. 9 g; das Handbuch trägt die Regel der Namen einmal in Prosa.

## 2. Definition of Done

- [ ] **L1** `src/adapters/driving/cli/` (Parser über der Tabelle, `Aufruf`, Ablehnungen nach `SPEC-325` Nr. 4, Geheimnisregel Nr. 6, Hilfe je Kommando Nr. 9, Kommando `config` als Konstante, Hilfe-Wort gewinnt): Tests nach dem Raster von Nr. 11, Zeile für Zeile; keine Konstante `^[a-z]+$` außer den Kommandos.
- [ ] **L2** `src/bootstrap/optionen.go` (die Tabelle, eine Zeile je Schlüssel von `SPEC-110` Nr. 2), die Abfrage Option vor Umgebung im Laden, `Start(ctx, Aufruf, stdout, stderr)` und `Config` nach `SPEC-325` Nr. 5 und 8 (ohne Anlegen von `DATA_DIR`, ohne Socket, ohne Token-Datei); Fänger von Nr. 12.
- [ ] **L3** Nachzug der Spezifikation im selben Commit wie der Code: `SPEC-138` (Nr. 2 Menge, Nr. 3 b (5) Überschrift und Zeilen der Auswahl, Nr. 4 und Nr. 11 Zusatz hinter einem Kommando und Hilfe-Wort, Nr. 10 Konstanten), `SPEC-110` Kopf, `SPEC-201` Nr. 5 b, die *Stand*-Angabe von `SPEC-325` Nr. 1 für die gelieferten Nummern, `ARC-006` in `spec/architecture.md`.
- [ ] **L4** Handbuch (`docs/user/benutzerhandbuch.md`, Beispiele): Regel der Namen und Rangfolge im Abschnitt `Einstellungen`, Zeile `config` in `Kommandos`, Abschnitt `Aufruf und Version` nennt `help <Kommando>`, Beispiel der Kurzhilfe neu, ein Beispiel für `config --check` und für die Ablehnung einer unbekannten Option, jeder Standard der Tabelle als Text in der Zeile seines Schlüssels (`SPEC-325` Nr. 10, 12).
- [ ] **L5** `tests/e2e`: ein Fall, der das Binary allein mit Optionen startet (leere Umgebung), in einem Modus, und ein Fall, in dem die Option die Umgebung schlägt; keine neue Stufe von `make test-integration`.
- [ ] `make gates` grün (insbesondere `make test`, `make a-check`, `make lint`, `make handbuch-check`, `make katalog-check`, `make test-security`, `make test-integration`).
- [ ] Review durchgeführt, Report unter `docs/reviews/` liegt vor (`.harness/skills/reviewer.md`), kein Self-Review.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register fortgeschrieben oder „keine Beobachtung angefallen“ in §7.
- [ ] Jedes Risiko aus §6 trägt einen Ausgang.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/adapters/driving/cli/cli.go`, neu `option.go`, `hilfe.go` | update, neu | Parser, Aufruf, Ablehnung, Hilfe je Kommando, Konstante `config` (`LH-QA-05`) |
| `src/adapters/driving/cli/*_test.go` | update, neu | Raster `SPEC-325` Nr. 11 |
| `src/bootstrap/optionen.go`, `start.go`, `konfig*.go` (Abfrage) | neu, update | Tabelle, Weg der Optionen in die Konfiguration, `config` |
| `src/bootstrap/optionen_test.go` | neu | Fänger Nr. 12, Rangfolge je Schlüssel |
| `spec/spezifikation.md`, `spec/architecture.md` | update | L3 |
| `harness/vertraege/SPEC-201-handbuch-katalog.md` | update | Nr. 5 b: der Satz „keine Optionen“ ist falsch geworden |
| `docs/user/benutzerhandbuch.md`, `docs/user/beispiele/` | update, neu | L4; dasselbe Commit wie die Konstante `config`, sonst rot (`make katalog-check`) |
| `tests/e2e/` | update | L5 |

Nicht anzufassen, aber zu prüfen: `tools/gegenproben/handbuch.go` (das Ersatz-Binary ist ein Fake), das `Dockerfile` (`start` bleibt das Standardargument des Image, `SPEC-322`), `make test-security` (kein Test übergibt ein Geheimnis als Argument).

**Zusage · Fänger** (Mutation und roter Test trägt der Implementer nach dem Lauf ein, `AGENTS.md` §3.10; Raster und Orte: `SPEC-325` Nr. 11):

| Nr. | Zusage | Fänger | Mutation (vom Implementer zu fahren) | Klasse |
|---|---|---|---|---|
| O1 | Name jeder Option = Schlüssel in Kleinbuchstaben, `_` zu `-`, ohne Ausnahme; Tabelle = Schlüssel der Konfiguration | Schleife über 42 Zeilen (Test in `src/bootstrap`) | Zeile umbenennen; Schlüssel ohne Zeile; Zeile ohne Schlüssel | andere |
| O2 | `--n=v` und `--n v` liefern `v` unter dem Schlüssel; `bool` auch `--n` | Schleife Tabelle × Formen, Fake von `Start` hält `Aufruf` fest | zweite Form streichen; `bool` verbraucht das nächste Argument | andere |
| O3 | Ablehnung: unbekannt, leer, mehrfach, Zusatz; nie ein Wert in der Meldung | Schleifen nach Raster; Test „Wert nie in stderr“ | `Wert fehlt` für `" "` streichen; Wert in die Meldung; Präfix oder Großschreibung annehmen | andere |
| O4 | Option schlägt Umgebung, je Schlüssel; Quellen nie gemischt (Liste ersetzt) | Schleife Tabelle: Umgebung ungültig, Option gültig; Listen: Option allein | Reihenfolge umdrehen; Listen vereinigen | andere |
| O5 | gleicher Prüfer und gleiche Meldung für Option und Umgebung | Schleife Tabelle × ein ungültiger Wert je Typ: Meldung gleich | zweiten Prüfer für Optionen; Name der Option in die Meldung | andere |
| O6 | Zusammenhang über Quellen (`--services-file` + `SERVICE_ID`) | Test | Prüfung nur auf Umgebung | andere |
| O7 | Geheimnisregel: Wert abgewiesen, `-file` und `-stdin` gelesen, `***` in `config` | synthetische Tabelle, 4 Formen, Wert nirgends in der Ausgabe | Wert annehmen; Wert in `config` | andere |
| O8 | `config`: Format, Quelle je Zeile, `--check`, ungültig → Exit 1 ohne stdout | Fälle nach Nr. 8 a bis c | Quelle falsch zuordnen; stdout bei Fehler | andere |
| O9 | `config` hat keine Seiteneffekte: `DATA_DIR`, Socket, Token-Datei | Test: Verzeichnis nicht da, Port belegt, Datei nicht angelegt | `DATA_DIR` anlegen; Token laden | andere |
| O10 | `help <Kommando>`, `--help`, `-h`: gleicher Text, eine Zeile je Tabellenzeile; Hilfe-Wort gewinnt | Schleife Kommandos × 3 Formen; Schleife × 3 Verstöße | Zeile weglassen; Hilfe-Wort verliert gegen Verstoß | andere |
| O11 | Kurzhilfe nennt Option und Schlüssel der Auswahl; Namen und Standards gegen Konfiguration und Handbuch | Test nach `SPEC-138` Nr. 12 a, erweitert | Option der Auswahl umbenennen | andere |
| O12 | neue Konstante `config` hat eine Zeile `Kommandos`; keine Konstante für Optionsnamen | `make katalog-check` (Art 7); Test: `cli.go` führt keine weitere Konstante der Form | Zeile entfernen; Konstante `listen` anlegen | andere |
| O13 | Handbuch: Standards je Zeile, Beispiele gegen das Binary | `make handbuch-check`; Test Nr. 12 a | Standard im Handbuch ändern | andere |
| O14 | Start allein mit Optionen im Container | `tests/e2e`-Fall L5 | Option nach `Start` nicht weiterreichen | andere |

## 4. Trigger

**Start** (`next` → `in-progress`): `slice-cli-hilfe` liegt in `done/` und auf `main` (derselbe Quelltext `cli.go`, dieselben Beispiele des Handbuchs, der Vertrag `SPEC-138`), und [ADR-0037](../../adr/0037-einstellungen-und-verwaltung-auch-per-kommandozeile.md) ist `Accepted`. Die Antwort des Owners auf die Lastenheft-Frage braucht der Start nicht.

**Marke und Schnitt:** setzt der Planner vor dem ersten Code-Commit nach `SPEC-128` Nr. 1 (Metrik `AGENTS.md` §3.14; `git diff --numstat <Basis>..<letzter Commit>` über die Pfade des Plans, Tests eingeschlossen, `docs/` zählt nicht). Hinweis des Architect für die Schätzung: 14 Zeilen `andere`, `fakes` für `Start` und `Config` im Paket `cli`, Produktcode für Parser, Hilfe, Tabelle (42 Zeilen) und `config` — der Slice liegt voraussichtlich über der Schnittgrenze. **Vorab benannter Schnitt-Kandidat:** `config` (O8, O9) als letzter Teil in eigenem Commit; er teilt die Tabelle und die Abfrage mit dem Rest, aber keinen Mechanismus des Parsers; der Planner entscheidet vor dem Code, ob er ein eigener Slice wird (`slice-cli-config`, Adresse dann: §1 dieses Slice und `slice-cli-modus-kommandos`).

**Rückführungen — vorab benannt:**

- `in-progress` → `next`: die Marke ist überschritten; der vorab benannte Schnitt ist `config`.
- `in-progress` → `open`: ein Konflikt mit einem Slice, der `cli.go`, `start.go` oder das Handbuch zugleich ändert (offen heute: `slice-cli-hilfe` in Arbeit).

## 5. Closure-Trigger

DoD vollständig, `make gates` grün, Review und Verifier je einmal, Closure-Notiz mit Lerneintrag geschrieben, dann reiner `git mv` nach `done/`.

## 6. Risiken und offene Punkte

Randformen: sie stehen als Raster in `SPEC-325` Nr. 11 (und Nr. 4), jede Zeile mit Ort und Fänger; eine Zelle ohne Ort gibt es nicht. Entscheidet der Implementer eine Form, die dort fehlt, hält er an und gibt sie an den Architect zurück (`AGENTS.md` §3.12, §3.13).

- Der Slice ändert `SPEC-138` an fünf Stellen, während `slice-cli-hilfe` sie liefert — **Ausgang:** entfallen: der Start wartet auf `done/` von `slice-cli-hilfe` (§4); die Kurzhilfe bleibt bis dahin gültig, `SPEC-325` Nr. 1 nennt die ersetzten Stellen.
- Optionen stehen in Prozessliste und Shell-History — **Ausgang:** akzeptiertes Negativ: kein Schlüssel trägt ein Geheimnis (`SPEC-325` Nr. 2, 6, 13 b); dieselben Werte stehen in `docker inspect` bei der Umgebung. Folge: Pfade und Adressen sind lesbar.
- Ein leerer Optionswert ist ein Fehler, in der Umgebung ungesetzt (`SPEC-325` Nr. 4 c) — **Ausgang:** entschieden, mit Grund im Vertrag; das Handbuch nennt es.
- `config` meldet gültig, `start` scheitert (Port, Token-Datei, gespeicherter Service) — **Ausgang:** akzeptiertes Negativ (`SPEC-325` Nr. 8, 13 c); das Handbuch sagt es.
- Die Konstante `config` ohne Zeile in `Kommandos` macht `make katalog-check` rot — **Ausgang:** entfallen: Konstante und Zeile im selben Commit (O12).
- Das Handbuch-Beispiel für `config` hängt an der Umgebung des Image — **Ausgang:** entfallen: die Beispiele laufen gegen `odata-recorder:build` wie die bestehenden; ein Beispiel für `config --check` hat eine Zeile.

## 7. Closure-Notiz

*(bei Closure)*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** berührt ist die Sub-Area `*` (`REPO`, Greenfield); sie ist nicht zu grob (ein Paket `cli`, ein Composition Root, ein Handbuch).

**Vorgelagert — offene Beobachtungen sichten:** das Register `docs/plan/planning/observations/` ist durchgegangen: eine Beobachtung trifft, `auswahl-statt-menge-der-konfiguration` (ein Fänger führt die Auswahl, die dem Autor einfiel); ihre Antwort steht im Plan: die Fänger O1 bis O5 sind Schleifen über alle 42 Zeilen der Tabelle, nicht über eine Auswahl, und Nr. 12 des Vertrags hält die Menge gegen die Konfiguration.

Alle berührten Sub-Areas GF.
