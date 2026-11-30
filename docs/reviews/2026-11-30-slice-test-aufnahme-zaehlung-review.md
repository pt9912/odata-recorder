# Review-Report: slice-test-aufnahme-zaehlung — 2026-11-30

**Review-Art:** Code — gegen Plan, Entscheidungen und Hard Rules (Maintainability), nicht gegen die DoD.

**Gegenstand:** `e60987ef..44970a28`. Code darin ist allein `src/hexagon/services/record/capture/ursachen_test.go` (Commit `44970a28`); die übrigen Commits (Plan, Register, Moves, Roadmap) liegen schon auf `main`.

**Skill:** `.harness/skills/reviewer.md` @ `44970a28` · **Modell:** claude-sonnet-5-5 · **Datum:** 2026-11-30

**Eingangs-Kontext:**

- Plan slice-test-aufnahme-zaehlung (AZ1 bis AZ6, Befunde in §3, Risiken in §6)
- [ADR-0007](../plan/adr/0007-race-detektor-im-gate.md)
- `LH-QA-06`
- `AGENTS.md` (Harte Regeln)

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | HIGH | Die Zelle `Stand` der Beobachtung erzählt die Abfolge („neues Auftreten … Zuvor geplant … dort geliefert … Zuvor …“) statt Zustand und Beleg; der Diff hängt ein Glied davor. Wer sie liest, trifft hinter „noch nicht geliefert“ auf „Die Behebung liegt auf `main`“, was zu einem früheren Vorgang gehört. Der ältere Teil der Chronik stand schon vor dem Diff; der Eintrag liegt bereits auf `main` (Commit `3337e475`) und stammt nicht vom Implementer. | `AGENTS.md` §3.7 (Zustandsfelder); Reviewer-Skill, HIGH *Zustandsfeld trägt Chronik* | `docs/plan/planning/observations/BEO-REPO/test-fremden-pakets-flackert-unter-last/state.md` · `Zuvor geplant in [slice-test-fake-uhr]` | nein — Lektüre | Zustandsfeld trägt Chronik |
| F-2 | INFO | Dass die Nummer der Schlüssel ist, hält kein Lauf: schneidet die Kopfzeile am `:` statt an ` [` (der Status gehört dann zum Schlüssel), bleibt die Gegenprobe grün, und zusammen mit einer Goroutine, die nach `Abbrechen` nicht endet, bleibt sie ebenfalls grün, weil der Statuswechsel als Ende gilt. Der geprüfte Stand schneidet richtig; die Beobachtung betrifft eine spätere Änderung an der Hilfe. | Maintainability (`AGENTS.md` §3.10) | `ursachen_test.go` · `strings.Cut(kopf, " [")` | ja — Mutationen R3 und R3+R1 unten | Schlüssel eines Fängers ohne Gegenprobe |
| F-3 | INFO | Zur Frage aus §6 (die Goroutine beim ersten Zählen ist nicht beobachtet): Für die Behebung genügt die erzwungene Nachstellung, Begründung unter der Tabelle. Offen bleibt allein, welcher Test die Goroutine hinterlässt; das trägt keine Aussage des Diffs. Das Urteil über die DoD liegt beim Verifier. | `LH-QA-06`; Plan §6 | Plan §3 · `Welche Goroutine beim ersten Zählen steht` | nein — Lektüre | Nachstellung erzwungen, Auslöser nicht beobachtet |

**Zu F-3.** Die Meldung „1 -> 1“ lässt bei unverändertem Programm nur eine Lesart zu. Die eigene Goroutine entsteht in `Tee` mit `go a.arbeite(fctx)`, ist am Start gehalten (`AnhaltenAmStart`) und kann vor `frei()` nicht enden; sie steht also in der zweiten Zählung. Ist die zweite Zahl 1, zählt dort keine fremde, und eine erste Zahl von 1 war eine fremde, die dazwischen endete. Eine andere Quelle neuer Goroutinen von `Tee` besteht nicht: das Paket hat kein `t.Parallel`, und jeder Aufruf von `Tee` in den Tests läuft in der Goroutine eines Tests, nicht in einer Hintergrund-Goroutine (gelesen). Die neue Gegenprobe hängt nicht davon ab, welche fremde es war.

## Eigene Mutationen

Wegwerfkopie, Image `odata-recorder:race`, ohne Netz, 4 GiB, 4 CPUs, unter der Sperre; je Zelle **ein** Lauf mit `-race -count=1` über die Gegenprobe; Messender der Reviewer, Host mit 20 Kernen, Load Average 4,6 bis 11. *alt* ist die Testdatei von `e60987ef`.

| Nr. | Mutation | alt | neu |
|---|---|---|---|
| R0 | keine | — | grün |
| R1 | `arbeite` hängt nach dem Ergebnis nur dann, wenn `Abbrechen` die Ursache war (schmaler als die Mutation zu AZ3 im Plan) | rot: `Zeitgrenze beim Warten auf die Goroutine der Aufnahme endet` (`:428`) | rot, dieselbe Meldung (`:463`) |
| R2 | die Goroutine endet 200 ms nach `close(a.fertig)` (Gegenrichtung: darf nicht rot werden) | grün | grün |
| R3 | Testhilfe: Schlüssel samt Status (`strings.Cut(kopf, ":")`) | — | grün (F-2) |
| R3+R1 | beide zusammen | — | grün (F-2) |

## Prüffragen des Auftrags

- **Fängt der Test, was er zusagt?** Ja für R1 aus dem benannten Grund; R2 zeigt, dass ein spätes Ende nicht rot macht.
- **Ist ein Fänger geschwächt?** Kein Befund. Die alte Aussage `vorher+1` ist durch „genau eine neue Nummer“ ersetzt und damit enger; `aufnahmeGoroutinen` wird gegen die Menge davor und danach gehalten. Die Aufrufstellen der Schleifen sind unverändert, und die Zahl der Blöcke mit `created by …(*Pipeline).Tee` ist dieselbe wie vorher die Zahl der Treffer der Zeile. Keine Zeitgrenze, Pause, Wiederholung oder `t.Skip` ist hinzugekommen. Das akzeptierte Negativ in §6 nennt Grund, Folge und Maß.
- **Kann er flackern?** Kein Weg gefunden. `runtime.Stack(…, true)` hält alle Goroutinen an; eine entstandene, noch nicht gelaufene steht darin; `zahlStimmt` setzt allein voraus, dass kein weiteres `Tee` dazwischen läuft (siehe zu F-3). Stichprobe, unverändertes Programm, neue Datei, 0 rot: Gegenprobe 500 Wiederholungen mit Detektor und 2000 ohne; ganzes Paket mit `-shuffle`, 16 Prozesse mit Detektor zu je 4 parallel zu Ende gelaufen (4 weitere habe ich abgebrochen, um die Sperre freizugeben); Load Average 4 bis 13. Die Stichprobe ist klein; die Aussage ruht auf dem Lesen. Nicht geprüft: eine Umgebung mit `GOTRACEBACK=system` (anderes Format der Kopfzeile; kein Gate setzt sie).

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/hexagon/services/record/capture/` | geprüft; ohne Befund außer F-2 (INFO). Kommentare tragen Zusage oder Kopplung, keine verworfene Alternative; keine `//nolint`; kein Produktcode geändert |
| `docs/plan/planning/in-progress/` (Plan, Roadmap) | geprüft, ohne Befund; die Zeilennummern in §3 (`:457`, `:459`, `:463`, `:467`) treffen die Datei; die Abgrenzung in §1 ist eingehalten |
| `docs/plan/planning/observations/` | geprüft; F-1, der Beleg unter `evidence/` ohne Befund |
| `git`-Historie des Diffs | geprüft, ohne Befund: die Moves sind rein (`AGENTS.md` §3.3), Commit-Nachrichten nennen `LH-QA-06` und die ADR |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 1 |
| MEDIUM | 0 |
| LOW | 0 |
| INFO | 2 |

**Finding-Klassen dieses Laufs:** Zustandsfeld trägt Chronik · Schlüssel eines Fängers ohne Gegenprobe · Nachstellung erzwungen, Auslöser nicht beobachtet

## Verdikt

**Merge-blockierend:** für den Test-Fix nein; für den Abschluss des Slice ja, bis F-1 bearbeitet ist. Begründung der Abweichung vom Regelfall: F-1 liegt in einem Registereintrag, der schon auf `main` steht; der Merge des Zweigs ändert daran nichts, und ein Warten ließe das Rot der CI auf `main` bestehen. Die Kategorie bleibt HIGH.

**Übergabe:** F-1 an den Planner (Register); F-2 und F-3 ohne erwartete Aktion, F-3 zur Kenntnis an Verifier und Planner. `make gates` hat dieser Lauf nicht gefahren; `make docs-check` ist nach dem Schreiben dieses Reports gefahren. DoD- und Spec-Konformität prüft der Verifier.
