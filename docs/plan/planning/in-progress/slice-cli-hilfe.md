# Slice slice-cli-hilfe: Kurzhilfe im Binary (`help`, `--help`, `-h`, Aufruf ohne Argument)

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** ohne Welle — keine Closure-Bedingung außer der DoD dieses Slice (`modul-06-roadmap.md` §Wann Arbeit eine Welle braucht); er ist ein Teil des Pakets `cli` samt Handbuch und hängt an keiner offenen Welle.

**Bezug:** [LH-QA-05](../../../../spec/lastenheft.md#lh-qa-05--bedienbarkeit-und-fehlerdiagnose) (Bedienbarkeit; Lastenheft unverändert, der Vertrag ist eine Frage der Spezifikation). Keine aktive ADR trägt die Kommandos des Binary.

**Berührte Spec-Stellen:** `SPEC-138` (Nr. 2, 3, 4, 5, 10, neu 11 und 12) · `SPEC-201` Nr. 5 b · `SPEC-110` (Eingang) · `SPEC-036` (Randformen des Aufrufs) · `SPEC-200` (Beispiele gegen das Binary, unverändert).

**Verantwortlich:** —

**Autor:** Architect. **Datum:** 2026-12-03.

---

## 1. Ziel und Abgrenzung

**Ziel:** Wer `odata-recorder` ohne Argument oder mit `help`, `--help` oder `-h` aufruft, sieht eine Kurzhilfe (Kommandos, wichtigste Einstellungen, Verweis aufs Handbuch) mit Exit 0, und ein unbekanntes Kommando nennt `help`.

Der Vertrag ist vor dem Code in `SPEC-138` Nr. 2 bis 5 und 10 bis 12 entschieden (Aufruf ohne Argument = Kurzhilfe mit der Versionszeile oben; Ablehnung mit zweiter Zeile `Hilfe: odata-recorder help`; Raster der Randformen in Nr. 11).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Weitere Schalter oder Optionen (`--version`, `-v`, `help <Kommando>`) — der Anlass ist die fehlende Hilfe; jede weitere Option ändert `SPEC-110` und `SPEC-201` Nr. 5 b erneut.
- Vollständige Liste der Einstellungen in der Hilfe (aus dem Katalog erzeugt) — der Adapter liest keine Konfiguration (`SPEC-138` Kopf), rund 50 Schlüssel verfehlten die Kurzhilfe, das Handbuch führt die Liste und `make katalog-check` hält sie; die Auswahl hält der Test von L2.
- Änderung des Standardarguments `start` im Image und des Verhaltens von `start` — die Hilfe berührt `SPEC-322` nicht (der Eintrittspunkt bleibt, `docker run <Image> help` wirkt über das ersetzte Standardargument).
- Eine URL im Binary — Entscheidung des Orchestrators (2026-12-03): der Verweis auf `docs/user/benutzerhandbuch.md` genügt; die Beispielzeile bleibt `LISTEN=127.0.0.1:9000 odata-recorder start`. Beide Fragen sind damit entschieden, keine steht offen.
- Der Hinweis in `README.md` und im Release-Text — Bestand, kein Vertrag; eine Zeile bei Gelegenheit, kein Gate hängt daran.

## 2. Definition of Done

Drei Liefer-Punkte:

- [ ] **L1** `src/adapters/driving/cli/cli.go`: Kommando `help`, Schalter, Kurzhilfe, zweite Zeile der Ablehnung nach `SPEC-138` Nr. 2 bis 5, 10; Tests nach dem Raster von Nr. 11, Zeile für Zeile; kein Wert der Form `^[a-z]+$` außer den drei Kommandos als Konstante.
- [ ] **L2** Test in `src/bootstrap` nach `SPEC-138` Nr. 12 a: jeder Name der Einstellungen der Hilfe ist ein Schlüssel der Konfiguration, jeder `Standard:` gleicht dem Wert der Konfiguration bei leerer Umgebung und dem Text der Handbuch-Zeile des Schlüssels, das Beispiel lädt, der Pfad der Schlusszeile liegt im Repo.
- [ ] **L3** Handbuch nach `SPEC-138` Nr. 12 b: Beispiel `aufruf-ohne-argument.txt` mit der ganzen Kurzhilfe, Abschnitt `Aufruf und Version`, Zeile `help` in `Kommandos`, jeder `Standard:` der Hilfe als Text in der Handbuch-Zeile des Schlüssels (`Einstellungen`), zweite Zeile in den drei Fehler-Beispielen und im Beispiel `start x`, Lösung im Abschnitt `Unbekanntes Kommando`.
- [ ] `make gates` grün (insbesondere `make test`, `make a-check`, `make lint`, `make handbuch-check`, `make katalog-check`, `make test-security` unverändert).
- [ ] Review durchgeführt, Report unter `docs/reviews/` liegt vor (`.harness/skills/reviewer.md`), kein Self-Review.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register fortgeschrieben oder „keine Beobachtung angefallen“ in §7.
- [ ] Jedes Risiko aus §6 trägt einen Ausgang.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/adapters/driving/cli/cli.go` | update | Konstante `help`, Wahl der drei Hilfe-Wörter und des leeren Arguments, Kurzhilfe als eine Konstante mit Zeilenenden, zweite Zeile der Ablehnung (`LH-QA-05`) |
| `src/adapters/driving/cli/kommando_test.go`, neu `hilfe_test.go` | update, neu | Raster `SPEC-138` Nr. 11; Soll-Text Zeile für Zeile (Nr. 12 a); bestehende Fälle um die zweite Zeile erweitert |
| `src/bootstrap/` (neue Testdatei) | neu | Schlüssel der Hilfe gegen die Konfiguration und Pfad der Schlusszeile (Nr. 12 a) |
| `docs/user/benutzerhandbuch.md`, `docs/user/beispiele/aufruf-ohne-argument.txt`, `aufruf-start-mit-zusatz.txt`, `fehler-unbekanntes-kommando.txt`, `fehler-version-mit-zusatz.txt` | update | Nr. 12 b; dasselbe Commit wie die Konstante, sonst rot (`make handbuch-check`, `make katalog-check`) |

Nicht anzufassen, aber zu prüfen: `tools/gegenproben/handbuch.go` (das Ersatz-Binary ist ein Fake und antwortet für sich), `tests/` und `tools/` rufen das Binary nirgends ohne Argument (gesehen: `grep` nach dem Aufruf, nur das Handbuch-Beispiel liest die Ausgabe).

**Zusage · Fänger** (Mutation und roter Test trägt der Implementer nach dem Lauf ein, `AGENTS.md` §3.10; die Randformen stehen in `SPEC-138` Nr. 11, die Zeilen dort sind die Zusagen):

| Nr. | Zusage | Fänger | Mutation (vom Implementer zu fahren) | Klasse |
|---|---|---|---|---|
| H1 | ohne Argument, `help`, `--help`, `-h`: gleiche Kurzhilfe, Exit 0, stderr leer, `Start` und `Signale` nicht gerufen | Schleife über 4 Aufrufe × `Start` gesetzt und `nil` | je Wort aus der Wahl streichen; ohne Argument zurück auf `version` | andere |
| H2 | Text der Hilfe Zeile für Zeile (Nr. 3 b (1) bis (6)) | Soll-Text-Vergleich, eine Zeile je Prüfung | je Zeile ändern oder entfernen | andere |
| H3 | erste Zeile = Zeile von `version`, `Version` unverändert (leer, Leerraum) | zwei Werte, Rest des Textes gleich | `Version` trimmen | andere |
| H4 | Namen der Einstellungen sind Schlüssel; `Standard:` gleich Konfiguration und Handbuch-Zeile; Beispiel lädt; Pfad gültig; kein Token-Wert | Test in `src/bootstrap` (dreiseitiger Vergleich Hilfe · Konfiguration · Handbuch) | `MODE` umbenennen; `Standard:` von `LISTEN` auf `:8080`; Handbuch-Zeile ändern; Beispiel auf `0.0.0.0` | andere |
| H5 | Ablehnung: erste Zeile nennt das erste Argument, zweite `Hilfe: odata-recorder help`, stdout leer, Exit 2, für jede Zelle von Nr. 11 | Schleifen: 12 + 12 + 9 Fälle, die Fälle des Bestands | zweite Zeile entfernen; `--help x` als Hilfe annehmen; Präfix- oder Groß-/Kleinvergleich statt bytegleich | andere |
| H6 | `nil`-Writer und Schreibfehler ändern den Exit-Code nicht | Test der Nr. 11 | Exit-Code vom Schreibfehler abhängig machen | andere |
| H7 | keine Konstante mit Wert `^[a-z]+$` außer `start`, `version`, `help` | `make katalog-check` (neue Konstante ohne Zeile: Art 7) | Konstante `record` anlegen | andere |
| H8 | Handbuch trägt Hilfe, Fehlerzeilen und `help` | `make handbuch-check` am gebauten Binary, `make katalog-check` | Beispiel ändern; Zeile `help` entfernen | andere |

## 4. Trigger

**Start** (`next` → `in-progress`): kein Vorgänger; er läuft neben jedem anderen Slice, der `cli.go` und das Handbuch nicht berührt.

**Marke und Schnitt** (Planner, Start 2026-12-03, [SPEC-128](../../../../harness/vertraege/SPEC-128-groessenmarke.md) Nr. 1): 8 Zeilen `andere` (H1 bis H8), keine `nebenläufig`, `fakes` 0, `produktcode` 100 (Konstante und Wahl der Hilfe-Wörter rund 30, Kurzhilfe als Text rund 50, zweite Zeile der Ablehnung rund 20); Schätzung 740, Marke 1000; keine Schnittfrage, kein Schnitt. Basis `76046ee4` (reiner Move-Commit; der Zweig entsteht nach dem Start-Commit). Metrik: Summe aus Einfügungen und Löschungen von `git diff --numstat 76046ee4..<letzter Commit des Slice>` über die Pfade des Blocks, Tests eingeschlossen; `docs/` (Handbuch, Beispiele) zählt nicht (`SPEC-128` Nr. 3 m).

```groessenmarke
pfad: src/adapters/driving/cli/cli.go
pfad: src/adapters/driving/cli/kommando_test.go
pfad: src/adapters/driving/cli/hilfe_test.go
pfad: src/bootstrap/hilfe_test.go
produktcode: 100
fakes: 0
basis: 76046ee4
schaetzung: 740
marke: 1000
```

**Rückführungen — vorab benannt:**

- `in-progress` → `next`: die Marke ist überschritten; der vorab benannte Schnitt ist L3 (Handbuch), zuletzt in eigenem Commit geschrieben. Er ist kein sauberer Schnitt (L1 und L3 teilen den Text der Hilfe und dürfen nicht getrennt landen, sonst ist `make handbuch-check` rot); bei Überschreitung zählt der Planner neu.
- `in-progress` → `open`: ein Konflikt mit einem Slice, der `cli.go` oder das Handbuch zugleich ändert.

## 5. Closure-Trigger

DoD vollständig, `make gates` grün, Review und Verifier je einmal, Closure-Notiz mit Lerneintrag geschrieben, dann reiner `git mv` nach `done/`.

## 6. Risiken und offene Punkte

Randformen: sie stehen als Raster in `SPEC-138` Nr. 11, jede Zeile mit Ort und Fänger; eine Zelle ohne Ort gibt es nicht. Entscheidet der Implementer eine Form, die dort fehlt, hält er an und gibt sie an den Architect zurück (`AGENTS.md` §3.12, §3.13).

- Die Ausgabe ohne Argument ändert sich für jeden Leser, der die ganze Standardausgabe als Version nahm — **Ausgang:** entfallen: im Repo liest nur das Handbuch-Beispiel sie (gesehen an `tests/`, `tools/`, `Dockerfile`, `harness/`); außerhalb des Repos ist `version` der Weg, die erste Zeile bleibt gleich; Begründung in `SPEC-138` Nr. 2.
- Die Hilfe driftet hinter die Schlüssel der Konfiguration — **Ausgang:** entfallen: der Test von Nr. 12 a prüft die Namen; die Sätze sind benannt *Ungeprüft* (`SPEC-138`), akzeptiertes Negativ mit Grund.
- Eine neue Konstante in `cli.go` mit Wert `^[a-z]+$` (etwa für eine Betriebsart) macht `make katalog-check` rot — **Ausgang:** entfallen: `SPEC-138` Nr. 10 verbietet sie, der Katalog fängt sie.

## 7. Closure-Notiz

*(bei Closure)*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** berührt ist die Sub-Area `*` (`REPO`, Greenfield); sie ist nicht zu grob für diesen Schnitt (ein Paket, ein Test, ein Handbuch-Abschnitt).

**Vorgelagert — offene Beobachtungen sichten:** das Register `docs/plan/planning/observations/` ist durchgegangen: keine Beobachtung zu Kommandozeile oder Hilfe, keine Treffer.

Alle berührten Sub-Areas GF.
