# Review-Report: slice-race-laufzeit — 2026-11-29

**Review-Art:** Code gegen Plan, Entscheidungen und Hard Rules. Kein Review gegen die DoD (Aufgabe des Verifiers). Genau ein Lauf.

**Gegenstand:** `986cd0eb...57fe034a` (Zweig `slice-race-laufzeit`): `pruefung race`, Fall 34, Aufteilung der Tests von `src/bootstrap`, Hilfspaket `bootstraptest`, Stufe `contract` mit Treiber, Verträge, Spezifikation, Plan.

**Skill:** `.harness/skills/reviewer.md` @ Stand des Zweigs (`57fe034a`) · **Modell:** Sonnet 5.5 · **Datum:** 2026-11-29

**Eingangs-Kontext:** Plan `slice-race-laufzeit` (§1, §3 mit Z1 bis Z20, §6); `SPEC-122`, `SPEC-102`, `SPEC-042`, `SPEC-041`, `SPEC-049`; [ADR-0007](../plan/adr/0007-race-detektor-im-gate.md); `LH-QA-06`, `LH-RB-03`; `AGENTS.md` §3; Entscheidung des Users zum Zielwert je Paket (Plan §6).

**Urteil:** Kein HIGH, 1 MEDIUM, 1 LOW, 2 INFO. Kein Test ist verloren, umbenannt oder übersprungen, und kein Fänger ist durch den Umzug schwächer geworden. Die Befunde betreffen eine Zusage über das Hilfspaket ohne Fänger und eine missverständliche Zeile.

## Eigene Messungen

Wegwerfkopien aus `git archive` im Scratchpad, je ein Container zur Zeit, `--network none --memory=4g --memory-swap=4g --cpus=4`, schwere Läufe unter der Sperre. Die Messläufe des Plans wurden nicht wiederholt; `make gegenproben` und die Stufe `gegenproben` wurden nicht gefahren. Aus den Läufen dieses Reviews folgt keine Aussage über Laufzeiten.

**Namen und Ergebnisse** (`go test -count=1 -json ./src/bootstrap/...`, ohne Detektor, je ein Lauf):

| | `986cd0eb` | `57fe034a` |
|---|---|---|
| Namen (Tests und Untertests), alle `pass` | 1461 | 1461 |
| davon oberste Ebene | 387 | 387 |
| Testfunktionen im Quelltext | 387 | 387 |
| `skip` oder `fail` eines Tests | 0 | 0 |

Die zwei Listen sind ohne Unterschied und gleich den Listen des Implementers. Je Paket nach dem Umzug: `bootstrap` 1198, `abnahme` 190, `ablage` 22, `codecvertrag` 51.

**Mutationen und Proben:**

| Nr. | Mutation oder Probe | Ergebnis |
|---|---|---|
| R1 | neue Datei in `src/bootstrap/` mit Blank-Import von `bootstraptest` | **grün**: `go build`, `go vet`, `go test ./src/bootstrap/...`, `a-check` (0 Befunde), `golangci-lint` auf `./src/bootstrap/...` (0 Befunde bei kommentiertem Import); `go list -deps ./src/bootstrap/main` führt dann `bootstraptest` und `supporttest` (F-1) |
| R2 | `go list -deps ./src/bootstrap/main` am unveränderten Stand | weder `bootstraptest` noch `supporttest` |
| R3 | Stand `986cd0eb`: Datei der Abnahme mit `import tt "testing"` und `tt.Short()` | `TestAbnahmeKeinSkip` grün (F-3) |
| R4 | `(testing).Short()` in einer Datei von `bootstraptest` | baut nicht (`use of package testing not in selector`), keine Lücke |
| R5 | neue Datei in `bootstraptest` mit `//go:build probe` und `SkipNow` | `TestAbnahmeKeinSkip` rot (`../bootstraptest/probe_x.go: [SkipNow]`) |
| R6 | `pruefung race` im Image von `RACE_IMAGE` auf einem Wegwerfmodul mit `src/hexagon/sauber` | Exit 0, stdout `ok`, Paketpfad `wegwerf/src/hexagon/sauber`, Zeit, dahinter `pruefung race: ok`; stderr leer; die Form deckt sich mit dem erwarteten Text von Fall 34 |
| R7 | `go test` des Moduls `tools/pruefung` am unveränderten Stand | grün |
| R8 | Rümpfe der Hilfen vor dem Umzug gegen `bootstraptest` nach Rück-Umbenennung | allein Namen, Feldnamen, die Schnittstelle `TB`, `Must` an der Stelle der lokalen Hilfe und `NewFakeTelemetry` an der Stelle von `telemetrieFuerTest` |

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Paketkommentar und `SPEC-122` Nr. 11 d sagen, kein Produktcode importiere das Hilfspaket. Innerhalb des Composition Root fängt das kein Gate (R1): ein Import dort bringt Fixtures und die Fakes von `supporttest` in das Produktbinary, und alle gefahrenen Prüfungen bleiben grün. Plan Z15 nimmt die Hälfte als „Review“ hin, nennt keine Folge, und der gemeinsame Grund unter *Maß der Negative* (Übergang einmal oder Laufzeit) trifft auf diese dauerhafte Eigenschaft nicht zu. | `AGENTS.md` §3.11, §3.15; Reviewer-Skill (akzeptiertes Negativ ohne Grund und Folge) | `src/bootstrap/bootstraptest/hilfen.go` · `Produktcode importiert es (SPEC-122 Nr. 11 d).`; Plan · `innerhalb des Composition Root` bzw. `in \`bootstrap.go\`: Review` | ja — `go list -deps ./src/bootstrap/main` nach R1; kein bestehendes Gate | Zusage ohne Fänger, Negativ ohne Folge |
| F-2 | LOW | Die Zeile des Ziels sagt „grün mit Laufzeit je Paket, nicht aus dem Cache“. Das liest sich auch als „ein grüner Lauf kommt nicht aus dem Cache“, das Gegenteil von `SPEC-122` Nr. 6 (aus dem Cache gilt das Ergebnis des letzten Laufs, nur ohne Zeiten); der Hilfetext des Ziels nennt die Zeit je Paket ohne diese Einschränkung. | `AGENTS.md` §3.11 | `harness/README.md` · `grün mit Laufzeit je Paket, nicht aus dem Cache`; `harness/mk/go-gates.mk` · `nennt die Laufzeit je Paket` | nein | Kurzform eines Vertrags liest sich gegenteilig |
| F-3 | INFO | `abSucheSkip` erkennt `Short` allein am Namen `testing`. Das galt am Stand `986cd0eb` ebenso für die Dateien der Abnahme, in denen der Aufbau damals lag (R3): der Slice verengt den Fänger nicht, und die Lücke steht in Plan §6 mit Ausgang *offen*, Adresse Architect. Bewertung: vorbestehendes Negativ, kein Befund gegen diesen Slice; wird es angenommen, braucht es dort Grund und Folge (`AGENTS.md` §3.15). | `AGENTS.md` §3.15; `SPEC-049` Nr. 9 a | `src/bootstrap/abnahme/abnahme_neustart_test.go` · `ok && id.Name == "testing"` | ja — R3 | Quelltext-Suche am Importnamen |
| F-4 | INFO | `abUmgebung` der Abnahme führt Kopien der Felder von `bootstraptest.Umgebung`, während `ausgangsdaten`, `blob`, `baueMock` und `schliesse` auf den Feldern des Hilfspakets arbeiten; ein Test, der etwa `u.store` ersetzt, träfe diese Hilfen nicht mehr (`wsDatei.teil()` liest dagegen die aktuellen Felder). Heute weist kein Test eines dieser Felder so zu, ein Versagen ist nicht abgeleitet. | Maintainability | `src/bootstrap/abnahme/abnahme_aufbau_test.go` · `uhr: h.Uhr, ids: h.IDs, mock: h.Mock, strikt: h.Strikt, h: h}` | nein | Zustand an zwei Orten |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| Menge der Tests: 15 verschobene Dateien, reiner Move `ce8d0bd6` (0 Einfügungen, 0 Löschungen), Rümpfe der Testfunktionen unverändert außer `TestAbnahmeKeinSkip`; kein `t.Parallel`, keine geänderte Frist, kein `TestMain` oder `init` im alten Paket | geprüft, ohne Befund |
| Fänger, die Dateien, Pfade oder Verzeichnisse lesen: die umgezogenen Tests (allein `TestAbnahmeKeinSkip` liest Quellen; Pflichtliste je Menge) und die gebliebenen mit `Glob`, `ReadDir`, `WalkDir`, `ParseFile` (`m3_wurzel`, `admin_konstruktoren`, `version_wahl`, `audit_betrieb`, `telemetrie_wurzel`: sie lesen Produktdateien oder fremde Verzeichnisse, keine der verschobenen); Tests und Werkzeuge außerhalb von `src/bootstrap`, die dorthin lesen (`tools/katalog`, Stufe `katalog`) | geprüft, ohne Befund |
| Architektur-Gate und Lint: `.a-check.yml` und `.golangci.yml` ohne Diff, keine neue Ausnahme, keine `//nolint`; Produktcode unter `src/` unverändert, kein neuer Export | geprüft, ohne Befund außer F-1 |
| Hilfspaket: Hilfen mit Orakel stehen einmal, Kopie allein `telemetrieFuerTest` und Weiterreicher; Kommentare in `bootstraptest` und den geänderten Hilfen (§3.7, §3.11) | geprüft, ohne Befund außer F-1 und F-4 |
| `Dockerfile` (Stufe `contract`), `tools/harness/test-contract.sh`, `SPEC-042`: alle sechs Namen des Treibers liegen in dem Paket, dessen Binary er ruft, kein `TestVertragMatrix…` bleibt zurück; Stufe `security`, ihr Treiber und `SPEC-041` unverändert, `TestSicherheit…` bleibt in `src/bootstrap` | gelesen und an der Namensliste geprüft, ohne Befund; `make test-contract` und `make test-security` nicht gefahren |
| `tools/pruefung`: Ströme getrennt und unverändert, `ok` dahinter, Befund-Zweig unverändert, keine neuen Argumente an `go`, keine Zeitgrenze; Fall 34 | geprüft, ohne Befund; die Mutationstabelle des Plans wurde nicht Zeile für Zeile nachgemessen |
| [ADR-0007](../plan/adr/0007-race-detektor-im-gate.md), `AGENTS.md` §3.6: Zeitgrenze unverändert, kein Paket ausgenommen, kein Fänger mit kleinerer Menge | geprüft, ohne Befund |
| Texte zur Laufzeit (Plan, Commits, Verträge, `harness/README.md`): kein Text nennt die Änderung einen Gewinn oder Verlust an Laufzeit; 44 Verzeichnisse mit Testdatei wie im Plan genannt | geprüft, ohne Befund außer F-2 |
| `AGENTS.md` §3.3 (Move allein, Rest im Commit danach, `SPEC-122` Nr. 11 g); §3.9 (Pfade in Spezifikation, Verträgen, `Dockerfile`; Zeile der Historie; *Stand*-Zeilen); §3.13 (offene Punkte in Plan §6 mit Adresse) | geprüft, ohne Befund |
| `SPEC-102` *Eingaben* gegen `EINGABEN` in `tools/harness/gegenproben-eingabe.sh` | geprüft, ohne Befund |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 1 |
| LOW | 1 |
| INFO | 2 |

**Finding-Klassen dieses Laufs:** Zusage ohne Fänger, Negativ ohne Folge · Kurzform eines Vertrags liest sich gegenteilig · Quelltext-Suche am Importnamen · Zustand an zwei Orten

## Verdikt

**Merge-blockierend:** ja nach dem Regelfall, wegen F-1. Der geprüfte Stand selbst ist davon nicht betroffen: das Produktbinary zieht das Hilfspaket nicht (R2).

**Übergabe:** Findings gehen an den Implementer; F-3 liegt nach Plan §6 beim Architect. Die Finding-Klassen gehen in die Slice-Closure §7. Der Report ersetzt keine Verifikation.
