# Review-Report: slice-gegenproben-eichung (nur DoD-Punkt 1, Begrenzung) — 2026-11-29

**Review-Art:** Code gegen Plan, Entscheidungen und Hard Rules. Kein Review gegen die DoD (Aufgabe des Verifiers). Genau ein Lauf. Gegenstand ist allein die Begrenzung der gleichzeitigen speicherschweren Gegenproben; Lauf, Eichung und Stempel sind nicht Gegenstand.

**Gegenstand:** `63460a8b..355dea48` (Commits `15ba4862`, `1fad62df`, `355dea48`): `tools/gegenproben/main.go`, `tools/gegenproben/begrenzung_test.go`, `SPEC-102`, Plan, Roadmap.

**Skill:** `.harness/skills/reviewer.md` @ Stand des Zweigs (`355dea48`) · **Modell:** Sonnet 5.5 · **Datum:** 2026-11-29

**Eingangs-Kontext:** Plan `slice-gegenproben-eichung` (Z1 bis Z8, §3, §6); `SPEC-102` Abschnitt *Begrenzung*, Randform 6, *Zeitbudget*; `LH-QA-06`; [ADR-0005](../plan/adr/0005-gegenproben-ausserhalb-der-gate-kette.md), [ADR-0013](../plan/adr/0013-zeitbudget-der-gegenproben-als-soll-mit-messvorschrift.md); `AGENTS.md` §3.

**Urteil:** Kein HIGH, 2 MEDIUM, 1 LOW, 1 INFO. Die Begrenzung selbst (Klasse, Zahl, Reihenfolge, Freigabe) ist ohne Befund. Die zwei MEDIUM betreffen die Breite zweier Fänger gegen das, was Kommentar und Plan ihnen zuschreiben.

**Vorgehen.** Container des golangci-lint-Images am Pin des Repos, `--network none --memory=4g --memory-swap=4g --cpus=4`, Zeitgrenze im Container, Wegwerfkopien aus `git archive HEAD`. Die Stufe `gegenproben` wurde nicht gebaut und `make gegenproben` nicht gefahren. Messend: Reviewer, Host mit 20 Prozessoren, Last (1-Minuten-Mittel) 2,3 bis 6,1.

Unveränderter Code: `gofmt`, `go vet`, `go test` des Moduls und `golangci-lint` auf dem Modul grün; die Tests der Begrenzung mit `-test.count=20 -test.cpu=1,4,20` grün (ein Prozess, 473 s).

| Mutation an `main.go` (eigene) | Ergebnis |
|---|---|
| N1: in `starteStroeme` eine zweite Frist `context.WithTimeout(ctx, 60*time.Second)` | **grün** (F-1) |
| N2: Kanal der speicherschweren mit `max(schwerePlaetze, plaetze/10)` | **grün** (F-2) |
| N3: allein `lint` belegt den Gesamtplatz vor dem Platz der Klasse, `-test.cpu=4` | rot in jedem beendeten Lauf (6 von 6, im zweiten Anlauf 3 von 3), danach Zeitgrenze (die Mutation verklemmt) |
| N4: dasselbe allein für den Bau, `-test.cpu=4` | rot, 6 von 6 beendeten Läufen, danach Zeitgrenze |
| N5: kein Warten auf den Platz der Klasse (`select` mit `default`) | rot (Z2, Z3, Z5, Z6) |
| N6: Gesamtplatz vor dem Platz der Klasse, `-test.cpu=1` und `20` | rot, 12 von 12 beendeten Läufen (dann Zeitgrenze) und 4 von 4 |
| N7: Platz der Klasse bei rotem Fall nicht frei | rot (`TestPlatzWirdBeiJedemAusgangFrei`) |
| N8: Nachprüfung eines Falls mit Bau läuft nicht | rot (`TestPlatzGiltBisZumEndeDerNachpruefung/bau`) |

Die Mutationstabelle des Plans wurde nicht Zeile für Zeile nachgemessen.

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Testkommentar und Zeile Z7 sagen „die einzige Frist ist die in `starteStroeme` aus seinem Parameter“; in `starteStroeme` sind aber jedes weitere `context.WithTimeout` und `time.Second` erlaubt, und eine zweite Frist von 60 s dort bleibt mit allen Frist-Tests grün (N1), womit lange Fälle nach 60 statt 120 s als `Zeit überschritten` rot würden (`SPEC-102` *Begrenzung* Nr. 6). Nach dem Lesen (nicht gefahren) sieht der Fänger auch ein Warten in `starteStroeme` hinter der Frist nicht, weil er allein Bezeichner aus `context` und `time` liest; beide Formen fehlen unter den genannten ungefangenen. | `AGENTS.md` §3.11, §3.15; Reviewer-Skill (Kommentar nennt mehr als der Test) | `tools/gegenproben/begrenzung_test.go` · `inStarte && (name == "context.WithTimeout" \|\| name == "context.Background")` | ja — die Tests des Moduls bleiben mit N1 grün | Quelltext-Fänger schmaler als seine Zusage |
| F-2 | MEDIUM | „Die Zahl wird weder aus Speicher noch aus Kernen abgeleitet“ hat keinen Fänger gegen eine Ableitung an der Stelle des Kanals: `max(schwerePlaetze, plaetze/10)` bleibt auf diesem Host grün (N2) und ließe ab 30 Kernen drei und mehr Läufe von `lint.sh` zugleich zu. Das akzeptierte Negativ (2) nennt allein ein Lesen, das die Kapazität an anderer Stelle überschreibt, nicht die Ableitung aus Kernen. | `SPEC-102` *Begrenzung* Nr. 2; `AGENTS.md` §3.15 | `docs/plan/planning/in-progress/slice-gegenproben-eichung.md` · `ungefangen ist jedes Lesen, das die Kapazität an anderer Stelle überschreibt` | ja — die Tests des Moduls bleiben mit N2 grün | Negativ benennt die ungefangene Klasse zu eng |
| F-3 | LOW | Die neuen Tests laufen in der Stufe `gegenproben` bei jedem Lauf vor den Fällen (`go test ./...`, `--no-cache-filter gegenproben`) und verlängern ihn: `go test` des Moduls 8,65 / 8,66 / 8,66 s mit `begrenzung_test.go`, 0,80 / 0,82 / 0,83 s ohne (je drei Läufe, 4 CPU, Last 2,8 vor und 2,3 nach der Reihe samt Mutationen). Plan §6 führt als Ursache einer längeren Wanduhr allein die Begrenzung, obwohl die rund 8 s gegen das Soll von 120 s zählen. | `SPEC-102` *Zeitbudget*; [ADR-0013](../plan/adr/0013-zeitbudget-der-gegenproben-als-soll-mit-messvorschrift.md); `AGENTS.md` §3.9 | `tools/gegenproben/begrenzung_test.go` · `ruheLang     = 200 * time.Millisecond` | ja — `go test` des Moduls mit und ohne die Datei | Test eines Werkzeugs verlängert den gemessenen Lauf unbenannt |
| F-4 | INFO | Die Fälle zu `a-check` auf der Kopie lesen den Quellbaum des Produkts und zählen nach der Aufzählung in Nr. 1 nicht zur Klasse, während der Satz danach jeden neuen Fall, der den Baum „auf anderem Weg … analysiert“, in sie stellt; die *Messwerte* führen `a-check` nicht. Ein Versagen ist daraus nicht abgeleitet; zuständig: Architect. | `SPEC-102` *Begrenzung* Nr. 1; Maintainability | `harness/vertraege/SPEC-102-gegenproben.md` · `sie übersetzen oder analysieren den Quellbaum des Produkts` | nein | Klassendefinition und Aufzählung nicht deckungsgleich |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| Verklemmung und Hänger in `fahre`: Reihenfolge der Plätze (Klasse vor Gesamt, kein Halter eines Gesamtplatzes wartet auf die Klasse), Nullwert von `Plaetze` (wird zu `runtime.NumCPU()`), Freigabe per `defer`, `panic` im Fall (nicht abgefangen, beendet den Prozess, hängt nicht), leere Fallliste | geprüft, ohne Befund |
| Vollständigkeit der Klasse: alle Gates und alle Wege von `befehl`, `befehlMit`, `befehlTestImage`, `Bauen`, `Vorbereitung`, `Nachher`; `golangci-lint` ruft allein `gateLint` (12 Fälle), `go build` des Produkts allein die drei Fälle mit Bau; `pruefung test` und `race` übersetzen Wegwerfmodule; `build/binary-fehlt`, `handbuch/*`, `migration/*`, `katalog/*`, `zeichen/*`, `groessenmarke/*` und die Treiber rufen keinen Compiler über den Quellbaum | geprüft, ohne Befund außer F-4 |
| Zeitfenster-Fänger (200 ms, Folgeschritte 20 ms): Falsch-Grün allein bei verzögerter Ankunft, im Plan als Negativ (1) mit Grund und Folge; Falsch-Rot am unveränderten Code erst nach 10 s ohne Ankunft, 60 Wiederholungen grün; Z6 stützt sich auf Ankünfte, nicht auf das Fenster | geprüft, ohne Befund |
| Z1 bis Z6 (Tests, Orakel ohne `speicherschwer` für die Klasse am Namen, Mengen der Ausgänge) | geprüft, ohne Befund außer F-2 |
| Z7: Quelltext-Fänger statt reinem Negativ (Abweichung in §6, offen an Reviewer und Verifier) | kein Einspruch gegen den Fänger; seine Breite: F-1 |
| Kommentare (§3.7) in `main.go` und `begrenzung_test.go`; keine Suppression, `golangci-lint` auf dem Modul 0 Befunde | geprüft, ohne Befund außer F-1 |
| Frist je Fall, Soll, Fälle und Erwartungen unverändert ([ADR-0005](../plan/adr/0005-gegenproben-ausserhalb-der-gate-kette.md), `AGENTS.md` §3.6); `Dockerfile` und `harness/mk/` im Diff nicht geändert | geprüft, ohne Befund |
| `SPEC-102` (Zeile *Nicht geliefert* gestrichen; Absatz *Grenze* ohne die neuen Tests ist in §6 mit Adresse Architect geführt), Plan §3 und §6, Roadmap | geprüft, ohne Befund außer F-2 und F-3 |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 2 |
| LOW | 1 |
| INFO | 1 |

**Finding-Klassen dieses Laufs:** Quelltext-Fänger schmaler als seine Zusage · Negativ benennt die ungefangene Klasse zu eng · Test eines Werkzeugs verlängert den gemessenen Lauf unbenannt · Klassendefinition und Aufzählung nicht deckungsgleich

## Verdikt

**Merge-blockierend:** ja, wegen F-1 und F-2 (Fänger oder Aussage); das Verhalten der Begrenzung ist ohne Befund.

**Übergabe:** Findings an den Implementer, F-4 an den Architect; die Finding-Klassen in die Slice-Closure §7. Der Report ersetzt keine Verifikation.
