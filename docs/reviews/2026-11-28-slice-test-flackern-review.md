# Review-Report: slice-test-flackern (drei unter Last flackernde Tests) — 2026-11-28

**Review-Art:** Code gegen Plan, Entscheidungen und Hard Rules. Kein Review gegen die DoD (Aufgabe des Verifiers). Genau ein Lauf.

**Gegenstand:** der eigene Anteil in `b13d85e9..fc143f2d` ohne die Merges von `main` (Commit `c0b57825`): `telemetrie_gleichzeitig_test.go` (Paket `hybrid`), `grenzen_test.go` (Paket `urlparser`), `anfrage_test.go` (Paket `httpodata`) und der Plan.

**Skill:** `.harness/skills/reviewer.md` @ Stand des Zweigs (`fc143f2d`) · **Modell:** Sonnet 5.5 · **Datum:** 2026-11-28

**Eingangs-Kontext:** Plan `slice-test-flackern`; `LH-QA-06`; [ADR-0007](../plan/adr/0007-race-detektor-im-gate.md); `SPEC-321` Nr. 9, `SPEC-160` Nr. 6, `SPEC-136` Nr. 4 e; Plan und D16 von `slice-telemetry-einbau-hybrid`; `AGENTS.md` §3.

**Urteil: nicht ohne Nacharbeit.** Kein HIGH, 3 MEDIUM, 1 LOW, 1 INFO. Die drei Störungen sind nicht mehr maßgeblich. Alle drei Behebungen nehmen aber auch einen Fang oder eine Schranke weg, und der Plan nennt das nicht oder nur zum Teil.

**Vorgehen.** Ein Container (Image `odata-recorder:race`, `--network none --memory=4g --memory-swap=4g --cpus=4`) unter `flock /tmp/odata-recorder-heavy.lock`, Mutationen in Wegwerfkopien von `git archive HEAD`; „alt“ sind die drei Testdateien von `b13d85e9`, „neu“ die von `fc143f2d`, der Produktcode ist beide Male derselbe. Je Prozess `-test.count=1`. „P“ ist `GOMAXPROCS`. Messend: Reviewer, Host mit 20 Prozessoren, Last (1-Minuten-Mittel) 2,0 bis 4,5, in den natürlichen Läufen 2,3 bis 8,9. Der Container ist entfernt. `make gegenproben` nicht gefahren.

| Lauf | alt | neu |
|---|---|---|
| Nullprobe `TestGleichzeitigeSpans`, P 1 und 4, mit und ohne Detektor | je 0 von 20 | je 0 von 20 |
| M1 (F-1): Zweig Abbruch schreibt unter Sperre, Ende einer Upstream-Stufe ohne Abbruch liest ohne Sperre; mit Detektor, P 1 und 4 | je **20 von 20** rot (`DATA RACE`) | je **0 von 20** |
| M2 (F-1): solange ein Abbruch seinen Span endet, wertet eine endende Upstream-Stufe sich als abgebrochen; P 1 und 4, mit und ohne Detektor | je **20 von 20** rot | je **0 von 20** |
| M3 (F-2): `ParseURL` teilt einmal je Prozess `64 · n + 70000` Bytes zu; `TestWaechterGemischt` | 10 von 10 rot | **0 von 10** |
| M5 (F-3): der Adapter liefert den Body je Read ein Byte nach 200 ms; `TestAnfrageBodyBytes`, `-test.timeout=60s` | `--- FAIL` nach 11 s | `panic: test timed out after 1m0s` |
| FK1: 200 ms zwischen Ankunft und `select` | 5 von 5 rot | 0 von 5 |
| FK3: Fake des Upstream beachtet `ctx` nicht | — | eigene Meldung nach 20 s, kein `panic` |
| natürlich `TestGleichzeitigeSpans`, P 4, 8 Rechenschleifen, ohne Detektor | 1 von 1000 rot (Meldung des Registers) | 0 von 1000 |
| natürlich `TestUeberlangeEingabe`, P 4, 4 Rechenschleifen, ohne Detektor | 0 von 2000 (nicht nachgestellt) | 0 von 2000 |

M1 und M2 legen ihren Zustand ins Unterpaket `policy`. Mit M1 und M2 war das Wurzelpaket `hybrid` unter `-race` mit den neuen Tests in je 5 von 5 Läufen grün; rot war allein die Quelltext-Prüfung von `policy`, die den Ablageort der Mutation meldet, nicht ihre Wirkung. Pakete außerhalb von `hybrid` liefen mit den Mutationen nicht.

## Findings

Befunde ohne Lösungsvorschlag nach dem Schema des Skills.

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Die Stufe Upstream fällt erst nach der Rückkehr aller Abbrüche: Abbruch und Ende einer Upstream-Stufe mit `antwort` oder `fehler` sind damit geordnet und laufen in keiner Runde mehr nebeneinander. Ein Datenrennen (M1) und eine Wirkung auf die übrigen Anfragen (M2, `SPEC-321` Nr. 9 b) über dieses Paar waren vorher in jedem Lauf rot und sind jetzt in jedem grün; §6 sagt, keine gemessene Rate sinke, und nennt diese Klasse nicht, und der Testkommentar schreibt den ungeordnet geteilten Zustand weiter dem Detektor zu. | `AGENTS.md` §3.10, §3.11, §3.15; `SPEC-321` Nr. 9 a, 9 b | `src/hexagon/services/hybrid/telemetrie_gleichzeitig_test.go` · `zurueck := endet(&abgebrochene)` | ja, `make test-race` bliebe über dieses Paar grün | Haltepunkt ordnet ein Paar, das der Fänger vorher nebenläufig führte |
| F-2 | MEDIUM | `kleinsteZuteilung` ersetzt die Einzelmessung auch in `TestWaechterZuteilung` und `TestWaechterGemischt`, für die der Plan kein Flackern und eine Reserve von mindestens 65 608 Bytes nennt. Eine Zuteilung beim ersten Aufruf bei Eingaben innerhalb der Grenze war dort vorher rot und ist jetzt grün (M3); die Folge in N1 nennt allein das Lesen vor der Prüfung der Länge. | `AGENTS.md` §3.15; Plan §1 (Ziel), §6 (N1) | `src/adapters/driven/odata/urlparser/grenzen_test.go` · `kleinsteZuteilung(grenze, func() { _, err = parse(pfad, query) })` | ja, `make test` bliebe mit M3 grün (hier nur `TestWaechterGemischt` gefahren) | Fänger ohne Anlass abgeschwächt |
| F-3 | MEDIUM | Die Stillstandsuhr wird nach jedem Read mit Bytes zurückgestellt; liest der Dienst tropfenweise, begrenzt den Test allein die Zeitgrenze des Pakets (M5: `panic` statt `--- FAIL`). FK7 sagt „endet als Fehler dieses Tests, nicht mit der Zeitgrenze des Pakets“ für einen Request ohne Antwort, §1 zählt eine Streichung, nach der allein die Zeitgrenze des Pakets bleibt, als höhere Grenze, und N2 nennt allein die andere Seite (Pause über 10 s). | `AGENTS.md` §3.15; Plan §1, §3 (FK7), §6 (N2) | `src/adapters/driving/httpodata/anfrage_test.go` · `f.uhr.Reset(stillstand)` | ja, `make test` endet mit M5 an der Zeitgrenze (hier mit `-test.timeout=60s` gefahren) | Schutzfrist gegen Stillstand ohne Gesamtschranke, Folge nicht benannt |
| F-4 | LOW | Die Ergebniszeile FK1 nennt die Mutation „ohne `warteAufEnde(t, &abgebrochene)`“; der Code ruft dort `endet(&abgebrochene)`. | `AGENTS.md` §3.9 | `docs/plan/planning/in-progress/slice-test-flackern.md` · `ohne `warteAufEnde(t, &abgebrochene)`` | nein | Aussage nicht an allen Stellen nachgezogen |
| F-5 | INFO | Die Ursache von `TestAnfrageBodyBytes` ist nicht nachgestellt (Plan §3 und §6 sagen das); die Behebung ruht auf der Meldung des Registers und FK6. Zuständig: Planner (Ausgang des Risikos). | Maintainability; `LH-QA-06` | `docs/plan/planning/in-progress/slice-test-flackern.md` · `natürlich **nicht** nachgestellt` | nein | Behebung ohne nachgestellte Ursache |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/hexagon/services/hybrid/` (Haltepunkt gegen die Ursache; Fehlerweg bei ausbleibender Rückkehr: Freigabe, Warten, dann Abbruch, kein `panic`; `frist` unverändert; 16 Goroutinen je Szenario, 5 Runden) | geprüft, ohne Befund außer F-1 |
| `src/adapters/driven/odata/urlparser/` (Grenzen 4096 und `64 · n + 65536` unverändert; Eingaben und Formen unverändert; Kommentar von `kleinsteZuteilung` nennt seine Grenze) | geprüft, ohne Befund außer F-2 |
| `src/adapters/driving/httpodata/` (Größen und Bindungen unverändert; Zugriff auf die Uhr unter Sperre; `Client.Timeout` bleibt für die übrigen Tests) | geprüft, ohne Befund außer F-3 |
| Produktcode, Gates, `harness/`, `Makefile`, `Dockerfile`, `tools/`, `spec/` | im eigenen Anteil nicht geändert |
| Suppression, Kommentar-Klassen (§3.7) in den drei Dateien | geprüft, ohne Befund außer F-1 |
| Plan §3 (Raten, stichprobenweise: FK1, FK3, natürliche Läufe), §4, §6 | geprüft, ohne Befund außer F-1 bis F-5; die elf Mutationen an `span.go` nicht nachgemessen |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 3 |
| LOW | 1 |
| INFO | 1 |

**Finding-Klassen dieses Laufs:** Haltepunkt ordnet ein Paar, das der Fänger vorher nebenläufig führte · Fänger ohne Anlass abgeschwächt · Schutzfrist gegen Stillstand ohne Gesamtschranke, Folge nicht benannt · Aussage nicht an allen Stellen nachgezogen · Behebung ohne nachgestellte Ursache

## Verdikt

**Merge-blockierend:** ja (F-1 bis F-3).

**Übergabe:** Findings gehen an den Implementer; die Finding-Klassen gehen in die Closure §7. Der Report ersetzt keine Verifikation.
