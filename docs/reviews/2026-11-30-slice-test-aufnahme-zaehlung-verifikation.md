# Verifikationsbericht: slice-test-aufnahme-zaehlung (Gegenprobe zählt die eigene Goroutine) — 2026-11-30

**Frage:** Ist gebaut, was Plan und DoD zusagen? Einmaliger Lauf, nichts repariert.

**Gegenstand:** `e60987ef..40e1d27e`, Code allein `44970a28`: `src/hexagon/services/record/capture/ursachen_test.go` (46 Einfügungen, 7 Löschungen; Marke 700). Dazu Plan, Register, Roadmap und der Review-Report.

**Modell:** claude-sonnet-5-5 · **Entscheidungs-Bezug:** [ADR-0007](../plan/adr/0007-race-detektor-im-gate.md): eingehalten; Stufe `race`, ihr Fragment und das `Dockerfile` sind unverändert.

**Urteil:** DoD 2, 3 und 4 sind erfüllt, AZ1 bis AZ6 bestätigt. DoD 1 ist **in einem Teilsatz nicht erfüllt** (welche Goroutine beim ersten Zählen steht: erschlossen, nicht beobachtet). Für die Sache genügt die erzwungene Form. Für den Merge sehe ich keine Sperre; vor der Closure braucht es eine Entscheidung des Planners (V-1) und die Bearbeitung von F-1 des Reviews.

## DoD

| DoD-Punkt | Ergebnis | Beleg |
|---|---|---|
| 1 Ursache nachgestellt; natürlicher Versuch; welche Goroutine beim ersten Zählen | teilweise | erzwungene Form selbst nachgebaut (unten); natürliches Rot im Log des Implementers gelesen: 1 von 124 Prozessen auf unverändertem Stand mit `1 -> 1, erwartet +1`; welche Goroutine: nicht beobachtet (V-1) |
| 2 unabhängig von fremden, kein Fänger schwächer, alt gegen neu, keine Zeitgrenze erhöht | erfüllt | Matrix-Log des Implementers Zelle für Zelle gleich der Tabelle in §3; AZ1 und AZ3 selbst gefahren; Diff ohne neue Zeitgrenze, Pause, Wiederholung, `t.Skip` |
| 3 `make gates` grün | erfüllt für `44970a28` | Log des Implementers, rc 0; `.harness/state/gates-passed.head` nennt `44970a28`. Der Lauf im Hauptbaum nach dem Merge (§5) steht aus |
| 4 Review-Report | erfüllt | Report `2026-11-30-slice-test-aufnahme-zaehlung-review` |
| Closure-Notiz, Register, Risiko-Ausgänge, Paarungen | offen | §7 ist leer, die Ausgänge in §6 stehen auf *bei der Closure* oder *offen*; die Kästchen der DoD sind nicht gesetzt |

## V-1: DoD 1, „welche Goroutine beim ersten Zählen steht“

**Nicht erfüllt, wie es dasteht.** Gesehen ist weder die Goroutine noch der Test, der sie hinterlässt. §3 sagt das offen.

**Die erzwungene Form genügt für die Sache**, aus drei Gründen:

- Die eigene Goroutine wartet in `arbeite` als erste Anweisung auf `p.start`. Bis `frei()` kann sie nicht enden, sie steht also in der zweiten Zählung.
- Ist die zweite Zahl 1, ist die 1 der ersten Zählung eine andere Goroutine mit `created by …(*Pipeline).Tee`, die dazwischen endete. Bei unverändertem Programm lässt die Meldung keine zweite Lesart.
- Die neue Gegenprobe hängt nicht davon ab, welche fremde es ist: sie ist in den Lagen früh, spät und bleibend grün.

**Folge und Adresse:** Die Aussage „im CI-Lauf stand eine Goroutine eines früheren Tests“ trägt als Schluss, nicht als Beobachtung. Planner: den Teilsatz mit Grund berichtigen oder die Abweichung in §7 eintragen. Eine weitere Suchreihe empfehle ich nicht; ihr Ergebnis ändert am Code nichts.

## Zusagen AZ1 bis AZ6

| Zusage | Ergebnis | Beleg |
|---|---|---|
| AZ1 | bestätigt | selbst: alt früh rot 10 von 10 mit `ursachen_test.go:423: Goroutinen der Aufnahmen 1 -> 1, erwartet +1`, ohne/spät/bleibend grün; neu in allen vier Lagen grün (10 von 10) |
| AZ2 | bestätigt | Matrix-Log: *suche*, *zweite*, *fremderstart* neu in allen Lagen rot an `:457` |
| AZ3 | bestätigt | selbst: *endet nicht* neu in allen vier Lagen rot an `:463`; alt ohne und bleibend rot an `:428`, früh rot allein mit `1 -> 1`, spät grün |
| AZ4 | bestätigt | Matrix-Log: neu rot allein in der Lage bleibend (`:463`), wie die Zusage es braucht |
| AZ5 | bestätigt, mit Grenze V-2 | Matrix-Log: fünf Mutationen der Zahl und die Schleifen alt wie neu wie in §3 |
| AZ6 | bestätigt | `git diff --stat`: als Code allein `ursachen_test.go`; `test` und `race` im Log frisch und grün |

Plan gegen Code: die Beschreibung unter *Umsetzung* trifft den Diff, die Zeilennummern `:457`, `:459`, `:463`, `:467` treffen die Datei, `aufnahmeGoroutinen` behält ihre Aufrufstellen. Eine Abweichung zwischen Plan und Code habe ich nicht gefunden.

## Eigene Mutationen und Nachbau

Wegwerfkopie von `40e1d27e` (alt: Testdatei von `e60987ef`), Image der Stufe `race` aus dem Gate-Lauf des Slice, `--network none`, 4 GiB, 4 CPUs, unter der Sperre; Messender der Verifier, Host mit 20 Kernen, Load Average 5 bis 18. Eigene Hilfsdateien für die Lagen, nicht die des Implementers. 10 Prozesse je Zelle, 4 parallel, mit Detektor. Ein erster Anlauf hing an einem Fehler meiner Hilfsdatei (fremde Aufnahme ohne Abbruch) und zählt nicht.

Neu gegenüber Plan und Review: **die Zahl ist nie größer als 1** (`min(1, …)` in `aufnahmeGoroutinen`, alt am selben Ausdruck) und **die gemeinsame Suche hört nach dem ersten Treffer auf** (`break`, nur neu).

| Mutation | Stand | ohne | früh | spät | bleibend |
|---|---|---|---|---|---|
| Zahl nie größer als 1 | alt | grün | rot (`1 -> 1`, wie ohne Mutation) | rot | rot |
| Zahl nie größer als 1 | neu | **grün** | **grün** | rot (`:459`, erwartet 2) | rot (`:459`, erwartet 2) |
| Suche endet nach dem ersten Treffer | neu | **grün** | **grün** | rot (`neue Goroutinen … []`) | rot (`neue Goroutinen … []`) |

`TestSrcNieGeschlossen` bleibt mit der gedeckelten Zahl alt wie neu grün (3 von 3, ohne Lage).

**V-2 (LOW):** Beide Mutationen überleben in der Lage *ohne fremde*, also in der, die ein Gate-Lauf in der Regel hat. Kein Fänger ist dadurch schwächer als vorher (alt ist ohne fremde ebenfalls grün). Das akzeptierte Negativ in §6 misst aber nur die fünf Mutationen aus §3 und sagt „ohne fremde keine“; die ungefangene Klasse „Zählung, die erst ab zwei laufenden Goroutinen falsch ist“ fehlt darin (`AGENTS.md` §3.15). Folge: eine so falsche Zählung ließe die beiden Schleifen ein Leck übersehen, sobald eine fremde läuft. Adresse: Planner (Satz im Negativ); eine Code-Änderung verlangt die DoD dafür nicht.

## Sensoren

**Gate-Lauf des Implementers** (Log gelesen, 09:57 bis 10:12, nach dem Code-Commit, rc 0).

- Aus dem Cache (`CACHED`): die `deps`-Schritte, die Bau- und Prüfschritte der Werkzeug-Stufen `pruefung`, `groessenmarke`, `katalog-bin` und `zeichen`, der Versionsvergleich in `race`; in der Stufe `handbuch` die zwei `build`-Schritte, die derselbe Lauf kurz davor frisch gefahren hatte.
- Frisch: `build`, `test` (`pruefung test: ok`, 298,8 s), `race` (`pruefung race: ok`, 414,2 s, `capture` 22,028 s), `lint` (0 issues), die Prüfschritte von `handbuch` und `katalog`, `test-integration`, `test-determinism`, `test-contract`, `test-security`, `test-image`.

`test` und `race` liefen damit auf dem geänderten Code ohne Cache. Die vollen Stufen habe ich nicht erneut mit `--no-cache-filter` gebaut, sondern nach Auftrag das Paket frisch gefahren.

**Selbst gefahren,** unverändertes Programm, Paket `capture` (Quelle byte-gleich in der geänderten Datei mit der im Image des Gate-Laufs): `gofmt`, `go vet` ohne Befund; `go test -count=1` grün (2,6 s); `-race -count=1` grün (10,5 s); `-race -count=50` und `-count=200` ohne Detektor von `TestGoroutineEndetImmer` grün; `-race -count=3 -shuffle=on` über das Paket grün.

`make docs-check` ist nach dem Schreiben dieses Berichts gefahren. `make gegenproben` ist nicht gefahren; den Stempel führt nach dem Kopf des Plans der Integrationsschritt.

## An den Planner

1. V-1: Urteil zu DoD 1 eintragen (Teilsatz berichtigen oder Abweichung in §7).
2. V-2: das Negativ in §6 um die Klasse ergänzen.
3. F-1 des Reviews (HIGH, Chronik in der Zelle `Stand` eines Registereintrags auf `main`): nur vermerkt, Adresse ist die Closure; das Review bindet den Abschluss des Slice daran.
4. §5: Gate-Lauf im Hauptbaum nach dem Merge und der Lauf der CI nach dem nächsten Push, oder das benannte Negativ in §6.
