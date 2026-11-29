# Slice slice-test-flackern: Drei Tests, die unter Last rot werden, hängen nicht mehr an Zeit oder Reihenfolge

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** ohne Welle — keine Closure-Bedingung, die von der DoD verschieden wäre.

**Bezug:** `LH-QA-06` (Reproduzierbarkeit der Prüfläufe), [ADR-0007](../../adr/0007-race-detektor-im-gate.md), Register `BEO-REPO/test-fremden-pakets-flackert-unter-last`.

**Berührte Spec-Stellen:** `SPEC-321` Nr. 9 a (Spans gleichzeitiger Anfragen) · `SPEC-160` Nr. 6 (Längengrenzen der URL) · `SPEC-136` Nr. 4 e (Request-Body an den Dienst). Der Slice ändert keine Stelle.
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie.

**Verantwortlich:** pt9912 (Zweig `slice-test-flackern`, Worktree `/Development/odata-recorder-wt-flackern`; der Zweig entsteht von `main` nach den Start-Commits, der Start liegt auf `main`)

**Autor:** pt9912 (Planner, Lese-Schritt der Closure von `welle-betrieb`). **Datum:** 2026-11-28.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar.

**Ziel:** `TestGleichzeitigeSpans` (`src/hexagon/services/hybrid`), `TestUeberlangeEingabe` (Paket `urlparser`) und `TestAnfrageBodyBytes` (`src/adapters/driving/httpodata`) werden unter Last nicht mehr aus einem Grund rot, den das Produkt nicht hat.

**Übernimmt** (Lese-Schritt, `AGENTS.md` §3.13): die offenen Fälle aus `BEO-REPO/test-fremden-pakets-flackert-unter-last`. Die Belege liegen unter `evidence/` des Eintrags.

**Gelesene Ursachen** (Planner beim Start, 2026-11-28, `main` bei `7c9014bb`; gelesen, nicht nachgestellt, keine davon ist belegt):

- `TestGleichzeitigeSpans`: `gleichzeitigeRunde` ruft `cancel()` für die Anfragen des Szenarios Abbruch und gibt unmittelbar danach die Schranke der Stufe Upstream frei. In `schranke.warte` sind dann für eine Goroutine, die das `select` noch nicht erreicht hat, `frei` und `ctx.Done()` bereit, und die Wahl ist zufällig.
- `TestUeberlangeEingabe`: `gesamtZuteilung` liest `TotalAlloc` und zählt damit die Zuteilungen des ganzen Prozesses; die Grenze ist absolut (4096 Bytes), beobachtet waren 5576. Vermutet ist eine fremde Zuteilung während der Messung; welche, ist nicht bekannt.
- `TestAnfrageBodyBytes`: `u.client()` (`fake_test.go`) setzt `Timeout` 10 s je Request; die beobachtete Meldung (`Client.Timeout exceeded while awaiting headers` bei 8388609 Bytes) passt zu dieser Frist unter dem Detektor bei Last.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- `TestLeserHaeltNieAn` — behoben mit [`slice-lasttest-leser-zeitgrenze`](../done/slice-lasttest-leser-zeitgrenze.md).
- `TestWettlaufNebenlaeufig` — behoben mit [`slice-token-datei-wettlauf`](../done/slice-token-datei-wettlauf.md).
- Eine Änderung am Produktcode — ein Fehler des Produkts geht an den Planner.
- Eine höhere Zeitgrenze als Behebung — sie verschiebt den Bruch nur. Als höhere Grenze zählt jede größere Zahl für dieselbe Messung, auch die bloße Streichung der Frist, nach der allein die Zeitgrenze des Pakets bleibt. Eine Schutzfrist gegen Hängen, die statt der Gesamtdauer den Stillstand misst oder an einem Ereignis hängt, ist keine höhere Grenze.
- Eine höhere Grenze der Zuteilung in `TestUeberlangeEingabe` (4096 Bytes) — dieselbe Verschiebung.
- Kleinere oder weniger Eingaben (Größen und Bindungen in `TestAnfrageBodyBytes`, vier Formen in `TestUeberlangeEingabe`, 16 Goroutinen je Szenario und fünf Runden in `TestGleichzeitigeSpans`) — sie schwächen den Fänger.
- Weitere Tests mit derselben Form außerhalb der drei Dateien in §3 — der Implementer nennt sie in §6 (`AGENTS.md` §3.17), der Planner entscheidet über einen Folge-Slice.
- Änderungen an `harness/`, `Makefile`, `Dockerfile` oder `tools/` — dieser Slice ist kein Kettenslice (Nr. 7 der [Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln)); beim Start hielt [slice-ci-github-actions](../done/slice-ci-github-actions.md) die Gate-Kette. Wer es müsste, gibt an den Planner zurück.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**.

- [x] `TestGleichzeitigeSpans` wartet an einem Haltepunkt statt auf die Reihenfolge der Goroutinen; die Ursache ist vorher nachgestellt.
- [x] Für `TestUeberlangeEingabe` und `TestAnfrageBodyBytes` ist die Ursache untersucht; je Test eine Behebung oder ein akzeptiertes Negativ mit Grund, Folge und Maß.
- [x] `make gates` grün (auf dem Zweig bei `49a4d9d9`, §7; der Lauf im Hauptbaum folgt im Integrationsschritt).
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register (`../observations/`) fortgeschrieben; keine Beobachtung angefallen ist ebenfalls eine Antwort und wird in §7 notiert.
- [x] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [x] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen.

## 3. Plan (vor Code)

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/hexagon/services/hybrid/telemetrie_gleichzeitig_test.go` | update | Haltepunkt: die 16 Aufrufe des Szenarios Abbruch warten am Upstream an einer eigenen Schranke, die der Ablauf nicht freigibt. Zehn Runden je Prozess, abwechselnd mit Abbruch neben dem Ende der Replay-Stufen (die Stufe Upstream fällt nach der Rückkehr der abgebrochenen Aufrufe) und neben dem Ende der Upstream-Stufen (Zeitpunkt wie vor dem Slice, ohne Warten); die erste gescheiterte Runde ist die letzte |
| `src/adapters/driven/odata/urlparser/grenzen_test.go` | update | `ruhigeZuteilung`: eine Messung bei `GOMAXPROCS(1)` und `debug.SetGCPercent(-1)`, beides danach zurückgesetzt; sie trägt allein `TestUeberlangeEingabe`. Beide Einstellungen gelten für den Prozess; kein Test des Pakets ruft `t.Parallel`. `TestWaechterZuteilung` und `TestWaechterGemischt` messen mit `gesamtZuteilung`, ihr Text ist der von `b13d85e9` |
| `src/adapters/driving/httpodata/anfrage_test.go` | update | `TestAnfrageBodyBytes`: statt `Client.Timeout` eine Uhr je Request von 10 s (`stillstand`), die der Dienst je 64 KiB gelesener Bytes (`stillstandBytes`) zurückstellt; der Klient steht in dieser Datei, `u.client()` bleibt für die übrigen Tests |

**Tabelle *Zusage · Fänger*** (`AGENTS.md` §3.15; Planner beim Start, 2026-11-28; kein Architect-Lauf, weil der Slice keinen neuen Vertrag liefert und keine Entscheidung offen ist: er ändert Tests, ihre Zusagen stehen in den Spec-Stellen im Kopf). Spalten nach `SPEC-128` Nr. 3 a. Zwei Arten von Zeilen: das Urteil hängt nicht mehr an der Störung (Nachstellung), und der Test fängt weiter, was er vorher fing (Mutation). Nachstellung und Mutation laufen nur in einer Wegwerfkopie im Container, nie als Änderung im Zweig.

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| FK1 | (`SPEC-321` Nr. 9 a) Das Urteil von `TestGleichzeitigeSpans` hängt nicht davon ab, welchen bereiten Fall das `select` der Schranke wählt: die abgebrochenen Aufrufe warten an einer Schranke, die der Ablauf nicht freigibt | Nachstellung: Verzögerung zwischen Ankunft und `select` in `schranke.warte`; vor der Behebung rot, mit ihr grün | die abgebrochenen Aufrufe warten wieder an der Schranke der übrigen Upstream-Aufrufe, die Verzögerung bleibt | nebenläufig |
| FK2 | (`SPEC-321` Nr. 9 a, 9 b) Art und Ergebnis je Stufe, darunter `abgebrochen`, je Span ein `Set` und ein `End` und die Summen 48, 48 und 16 prüft der Test unverändert; ein Abbruch läuft neben dem Ende jeder Stufenart (`replay` und `upstream`, je `antwort` und `fehler`) | `TestGleichzeitigeSpans`, ohne Detektor und unter `make test-race` | im Dienst: Abbruch endet als `antwort`; ein zweites `End`; ein Zähler fehlt; je Stufenart: der Abbruch schreibt unter einer Sperre, ihr Ende liest ohne sie; ihr Ende sieht den laufenden Abbruch; der Abbruch sieht ihr laufendes Ende | nebenläufig |
| FK3 | Kehrt ein abgebrochener Aufruf nicht zurück, endet der Test mit eigenem Fehler innerhalb von `frist`, nicht mit der Zeitgrenze des Pakets | `TestGleichzeitigeSpans` in der Wegwerfkopie | der Fake des Upstream beachtet `ctx` nicht | nebenläufig |
| FK4 | Die gelesene Quelle der fremden Zuteilung (die Laufzeit startet nach dem ersten Lesen des Zählers einen Thread) fällt in der Messung von `TestUeberlangeEingabe` nicht an | Nachstellung: vor jeder Messung binden acht Goroutinen je einen Thread und enden mit ihm; mit der einfachen Messung rot, mit `ruhigeZuteilung` grün | `GOMAXPROCS(1)` entfernt, die Bindung bleibt; der Teil `SetGCPercent(-1)` hat keinen Fänger (N4, §6) | andere |
| FK5 | (`SPEC-160` Nr. 6) Liest der Parser eine überlange Eingabe in jedem Aufruf, wird der Test in jeder der vier Formen rot (seltener als in jedem Aufruf: N1, §6); die Grenze bleibt 4096 Bytes | `TestUeberlangeEingabe` | je Form: Dekodieren oder Zerlegen vor der Prüfung der Länge | andere |
| FK6 | Das Urteil von `TestAnfrageBodyBytes` hängt nicht an der Gesamtdauer der Übertragung, solange der Dienst in je 10 s mindestens 64 KiB liest (oder akzeptiertes Negativ nach DoD Punkt 2) | Nachstellung: der Dienst liest den größten Body über mehr als 10 s verteilt; vor der Behebung rot, mit ihr grün | die Behebung entfernt, die Verzögerung bleibt | nebenläufig |
| FK7 | Ein Request ohne Antwort und einer, dessen Body der Dienst mit weniger als 64 KiB je 10 s liest, enden als Fehler dieses Tests, nicht mit der Zeitgrenze des Pakets | `TestAnfrageBodyBytes` in der Wegwerfkopie | der Dienst kehrt nicht zurück; der Adapter liefert den Body tropfenweise (ab dem ersten Byte, ab 4 MiB); die Schutzfrist entfernt | nebenläufig |
| FK8 | (`SPEC-136` Nr. 4 e) Alle acht Größen an beiden Bindungen kommen unverändert und ohne Grenze beim Dienst an | `TestAnfrageBodyBytes` | der Adapter kürzt bei 8 MiB; er ändert ein Byte | andere |

Der Bericht nennt je Zeile Mutation und roten Lauf; wird eine nur mit Wahrscheinlichkeit rot, steht die Rate mit Zahl der Prozesse, Last und Messendem (`AGENTS.md` §3.10), und der Absatz steht auch hier in §3. Für die unveränderten drei Tests mit Behebung nennt er die Läufe ohne und mit Detektor (Zahl, Last, Messender).

**Befund der Ursachen** (Implementer, 2026-11-28; Wegwerfkopien in einem eigenen Container mit `--network none --memory=4g --memory-swap=4g --cpus=4`, Image `race`, Go 1.27.1; Last sind Rechenschleifen im selben Container; Host mit 20 Prozessoren, geteilt; Läufe unter `flock /tmp/odata-recorder-heavy.lock`; je Prozess `-test.count=1`; „P“ ist `GOMAXPROCS`, „Detektor“ ist `-race`):

- `TestGleichzeitigeSpans`, natürlich nachgestellt: vor der Behebung ohne Detektor, P 4, 8 Schleifen 4 von 1000 Prozessen rot mit der Meldung des Registers („Szenario 5: Spans [upstream=antwort], erwartet [upstream=abgebrochen]“); P 1 ohne und mit Detektor je 0 von 1000; Last des Hosts 2,2 bis 5,4. Nach der Behebung (Fix-Runde, 8 Schleifen, P 4) ohne Detektor 0 von 2000, mit Detektor 0 von 200, Last 7,8 bis 10,9; daneben der Stand vor der Behebung ohne Detektor 1 von 2000, Last 3,4.
- `TestUeberlangeEingabe`, natürlich nachgestellt: vor der Behebung ohne Detektor 2 von 2000 und 6 von 6000 Prozessen rot („pfad: Zuteilung 5352“), mit Detektor 2 von 400 und 1 von 600 (5608); 4 Schleifen, Last 3,4 bis 10,8. Ursache, an einem Heap-Profil (`MemProfileRate=1`, 12 000 Messungen) gelesen: die Laufzeit startet nach `ReadMemStats` einen neuen Thread (`wakep`, `startm`, `newm`, `allocm`: 2048 + 480 + 480 + 1152 + 1152 + 8 = 5320 Bytes); dazu 224 Bytes eines `sudog` der Speicherbereinigung. 5320 und die 32 Bytes der Abweisung sind die 5352, mit dem `sudog` die im Register beobachteten 5576. Die Behebung ist die Messung `ruhigeZuteilung` (Auflage A1 der Verifikation); mit ihr, ohne Bindung und ohne Zusatzlast, ohne Detektor 0 von 1000, mit Detektor 0 von 100 Prozessen rot (Implementer, Last 2,2 bis 4,5). Natürlich trennt dieser Lauf alt und neu nicht; die Aussage ruht auf der erzwungenen Form (FK4).
- `TestAnfrageBodyBytes`, natürlich **nicht** nachgestellt: der Request von 8 MiB dauerte mit Detektor 52 bis 63 ms ohne Last, 0,3 bis 0,9 s mit 16 und 0,05 bis 2,3 s mit 64 Schleifen (je 5 Läufe, 0 von 15 rot; Last 2,4 bis 5,5); mit 32 Schleifen vor und nach der Behebung je 0 von 8 mit und 0 von 8 ohne Detektor rot (längster Lauf des Tests mit Detektor 29 s vorher und 21 s nachher, Last 9 bis 18). Mit der Uhr je 64 KiB (Fix-Runde): mit 32 und mit 64 Schleifen je 0 von 8 ohne und 0 von 8 mit Detektor rot (mit Detektor im Mittel 19 s und 32 s je Prozess; Last 1,4 bis 9,3). Nachgestellt allein deterministisch (FK6), mit der Meldung des Registers (`Client.Timeout exceeded while awaiting headers`).

**Ergebnis je Zeile** (Messender: Implementer). Jede Mutation lief nur in der Wegwerfkopie.

| Nr. | Nachstellung oder Mutation | Ergebnis |
|---|---|---|
| FK1 | 200 ms zwischen Ankunft und `select`, nur Szenario Abbruch: Stand vor der Behebung · mit ihr · die abgebrochenen Aufrufe warten auf `sU.frei` statt auf `sA.frei` | rot · grün · rot („Szenario 5: Spans [upstream=antwort]“, in der Runde mit Abbruch neben dem Upstream) |
| FK2 | Abbruch endet als `antwort`; zweites `End`; Zählung für `ODR-E5001` fehlt; die Paare Abbruch × Ende je Stufenart (Tabellen unten) | je rot, Raten unten |
| FK3 | der Fake des Upstream ruft `warte` mit `context.WithoutCancel(ctx)`; zusätzlich: abgebrochene Aufrufe hängen ohne eigene Frist an `sA.frei` | beide rot nach 20 s mit „die abgebrochenen Aufrufe endeten nicht innerhalb der Frist“, ohne `panic` |
| FK4 | Acht Goroutinen binden vor jeder Messung je einen Thread und enden mit ihm. Zählung über eine abgewiesene Eingabe, 10 Prozesse zu 200 Messungen je Messart, ohne · mit Detektor: einfache Messung · `ruhigeZuteilung` · allein `GOMAXPROCS(1)` · allein `SetGCPercent(-1)`; `TestUeberlangeEingabe` selbst mit Bindung, 500 · 100 Prozesse | über 4096 Bytes: einfach 86 · 35 von 2000 (Werte ab 5352 ohne und ab 5608 mit Detektor); `ruhigeZuteilung` 0 · 0; allein `GOMAXPROCS(1)` 0 · 0; allein `SetGCPercent(-1)`, also ohne `GOMAXPROCS(1)`: 62 · 24 von 2000 rot. `TestUeberlangeEingabe`: mit der einfachen Messung 18 von 500 · 6 von 100 Prozessen rot, mit `ruhigeZuteilung` 0 von 500 · 0 von 100 |
| FK5 | vor der Prüfung der Länge: `dekodiere(pfad)`, `strings.Split(pfad, "/")`, `dekodiere(rawQuery)`, `model.QuerySegmente(rawQuery)`; Stand `b13d85e9` und dieser Slice | die vier je rot in genau ihrer Form (1,4 bis 16,8 MB), in beiden Ständen |
| FK5 (Arten des Lesens) | die überlange Eingabe wird vor der Prüfung der Länge kopiert: in jedem Aufruf · einmal je Prozess · in jedem zweiten Aufruf · in einen gehaltenen Puffer · in einen Puffer aus `sync.Pool` · in einen Puffer je Parser · bei anderer Eingabe als der letzten; je Stand `b13d85e9` und dieser Slice, der Test allein (je 3 Prozesse) und im ganzen Paket (je 1 Lauf), ohne Detektor | jede Zelle gleich in beiden Ständen: allein alle sieben rot; im Paket „einmal je Prozess“ und „jeder zweite Aufruf“ grün, die fünf übrigen rot (N1, §6) |
| FK5 (Wächter) | `ParseURL` teilt `64 · n + 70000` Bytes zu: in jedem Aufruf · einmal je Prozess · in jedem zweiten Aufruf · in einen gehaltenen Puffer, wenn er zu klein ist | `TestWaechterZuteilung` und `TestWaechterGemischt` je 10 von 10 rot, wie bei `b13d85e9`; mit der Wiederholung in den Wächtern (Stand beim Review) blieb `TestWaechterGemischt` bei den letzten drei Formen grün |
| FK6 | der Adapter gibt den Body mit 100 ms Pause je 64 KiB: vor der Behebung · mit ihr · ohne `uhr.Reset` · mit `Client.Timeout`; eine Pause von 9 s und von 11 s | rot · grün · rot · rot; 9 s grün, 11 s rot („Stillstand“) |
| FK7 | der Dienst liest alles und kehrt nicht zurück; er liest nie; der Adapter liefert je 200 ms: 1 Byte ab dem Anfang · 1 Byte ab 4 MiB · 1 KiB ab 4 MiB · 4 KiB ab 4 MiB (`-test.timeout=60s`) | die ersten fünf rot nach 10 s mit „Stillstand“ (vor dem Slice rot an der Gesamtfrist, beim Stand des Reviews `panic` an der Zeitgrenze); 4 KiB ab 4 MiB liegt über der Schwelle und endet an der Zeitgrenze des Pakets (N3, §6) |
| FK8 | der Adapter kürzt bei 8 MiB; er kippt ein Byte an der Stelle 0, 4096, 65536, 8388608 | je rot („erwartet gleiche Bytes“) |

**Raten der Klasse *nebenläufig*** (Messender: Implementer; je Prozess `-test.count=1`; Last des Hosts 2,9 bis 6,0): FK1 vor der Behebung und ohne eigene Schranke 5 von 5 rot, mit ihr 0 von 5; FK3 beide Formen 10 von 10 rot, 0 mit `panic`; FK6 vor der Behebung und ohne `uhr.Reset` 10 von 10 rot, mit ihr 0 von 10; FK7 „kehrt nicht zurück“, „liest nie“ und die drei Formen unter der Schwelle 10 von 10 rot (je 10 Prozesse zugleich); FK2 siehe unten. Die Zeile FK8 lief je einmal (kein Zufall in der Eingabe). FK4 (Image `race`, ein Container wie oben, keine Zusatzlast, Last des Hosts 2,2 bis 4,5) wird allein in der erzwungenen Form rot, und auch dort nur mit Wahrscheinlichkeit (Zahlen in der Zeile FK4); in `make test` und `make test-race` hat keiner der beiden Teile von `ruhigeZuteilung` einen Fänger, weil der Zweig die Bindung nicht trägt.

**Der Fang gegen geteilten Zustand** (D16 des Hybrid-Dienstes, §6): Mutationen an `span.go` in Wegwerfkopien, je 20 Prozesse; Spalten P 1 ohne · P 1 mit Detektor · P 4 ohne · P 4 mit; Last des Hosts 3,8 bis 5,7. „Vor“ ist `b13d85e9`, „Review“ der Stand beim Review (`61f3d615`, die Stufe Upstream erst nach der Rückkehr der Abbrüche), „jetzt“ dieser Slice. Die elf Mutationen sind aus ihrer Beschreibung neu gebaut; die letzte tauscht den Merker per `Swap` und ist nicht die Form, die vor dem Review gemessen wurde.

| Mutation | vor | Review | jetzt |
|---|---|---|---|
| Abbruch als `antwort`; zweites `End`; Zählung fehlt; Span geteilt; `End` jeder zweite; Zählung jede zweite; Ergebnis „abgebrochen“ bleibt für alle folgenden; „der letzte war ein Abbruch“ (`Swap`, `Gosched`) | je 20 · 20 · 20 · 20 | je 20 · 20 · 20 · 20 | je 20 · 20 · 20 · 20 |
| Ergebnis aus geteilter Variable ohne Ordnung | 0 · 20 · 0 · 20 | 0 · 20 · 0 · 20 | 0 · 20 · 0 · 20 |
| Ergebnis unter einer Sperre geteilt, Schreiben und Lesen getrennt | 0 · 0 · 16 · 20 | 0 · 0 · 18 · 20 | 0 · 0 · 20 · 20 |
| Ergebnis über `atomic.Value` | 0 · 0 · 13 · 20 | 0 · 0 · 16 · 20 | 0 · 0 · 20 · 20 |

**Paare Abbruch × Ende einer Stufe** (Klasse: Art `replay` und `upstream` × Ergebnis `antwort` und `fehler` × drei Wirkungen; zwölf Elemente). *Datenrennen:* der Abbruch schreibt unter einer Sperre, das Ende dieser Art liest ohne sie (nur mit Detektor, P 1 · P 4). *Ende sieht Abbruch:* solange ein Abbruch seinen Span endet, wertet ein endendes sich als abgebrochen. *Abbruch sieht Ende:* solange ein Ende dieser Art läuft, wertet ein Abbruch sich als `fehler`.

| Wirkung · Stufenart | vor | Review | jetzt |
|---|---|---|---|
| Datenrennen · `replay` `antwort`, `replay` `fehler` | je 20 · 20 | je 20 · 20 | je 20 · 20 |
| Datenrennen · `upstream` `antwort`, `upstream` `fehler` | je 20 · 20 | **0 · 0** | je 20 · 20 |
| Ende sieht Abbruch · `replay` `antwort` | 0 · 0 · 2 · 0 | 20 · 20 · 20 · 20 | 20 · 20 · 20 · 20 |
| Ende sieht Abbruch · `replay` `fehler` | 0 · 0 · 0 · 0 | 20 · 20 · 20 · 20 | 20 · 20 · 20 · 20 |
| Ende sieht Abbruch · `upstream` `antwort`, `upstream` `fehler` | je 20 · 20 · 20 · 20 | **je 0** | je 20 · 20 · 20 · 20 |
| Abbruch sieht Ende · `replay` `antwort` | 20 · 20 · 2 · 4 | 20 · 20 · 20 · 20 | 20 · 20 · 20 · 20 |
| Abbruch sieht Ende · `replay` `fehler` | 0 · 0 · 0 · 7 | 20 · 20 · 20 · 20 | 20 · 20 · 20 · 20 |
| Abbruch sieht Ende · `upstream` `antwort` | 0 · 20 · 19 · 20 | **je 0** | 0 · 20 · 19 · 20 |
| Abbruch sieht Ende · `upstream` `fehler` | 0 · 13 · 20 · 20 | **je 0** | 0 · 15 · 19 · 20 |

Nachgemessen mit je 300 Prozessen, P 4 ohne Detektor (Last 7,8 bis 8,4): „Abbruch sieht Ende“ `upstream` `antwort` vor 292, jetzt 288; `upstream` `fehler` vor 288, jetzt 283; der Unterschied liegt in der Streuung. Die Runden mit Abbruch neben dem Upstream haben den Zeitpunkt von `b13d85e9` (Abbruch nach der Ankunft der Kette, Freigabe ohne Warten) und sind fünf wie dort; die Runden neben dem Replay tragen die Fänge, die der Stand beim Review hinzugewann.

**Randformen:** Das Raster nach `AGENTS.md` §3.16 entfällt: es gibt keinen neuen Vertrag und keine neue Operation.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): kein Trigger außer der Priorisierung; nicht Teil der Erstabnahme.

**Stand beim Start** (Planner, 2026-11-28, `main` bei `7c9014bb`, durch Lesen und Suchen, ohne Testlauf): Die Bedingung ist erfüllt. Keine Frage an den Architect ist offen. *Kollision:* in `in-progress/` liegt daneben allein [slice-ci-github-actions](../done/slice-ci-github-actions.md); sein Zweig ändert gegen `main` den Workflow, `harness/` und seinen Plan, keinen Pfad unter `src/`. Dieser Slice ändert keinen davon. Er ist keine Voraussetzung der CI und sie keine von ihm; wer später mergt, nimmt `main` vorher auf (Nr. 5 der [Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln)).

**Größenmarke** (`SPEC-128` Nr. 1, `AGENTS.md` §3.14; Planner beim Start, vor dem ersten Code-Commit): acht Zeilen der Tabelle (FK1 bis FK8), *a* = 5 (FK1, FK2, FK3, FK6, FK7), *b* = 3, *f* = 0, *p* = 0 (nur Test-Code): *S* = 665, Marke **900**, keine Schnittfrage. Den Teil des Blocks, den sonst der Architect setzt (`pfad`, `produktcode`, `fakes`), hat der Planner gesetzt. `basis` ist `b13d85e9` (letzter Commit von `main` vor dem Commit des Blocks); die drei Dateien ändert beim Start kein anderer Zweig, Fremdzeilen 0. Metrik: Summe aus Einfügungen und Löschungen von `git diff --numstat <Basis>..<letzter Commit des Slice>` über die Pfade des Blocks, Tests eingeschlossen. Ändert der Implementer eine weitere Datei (etwa `fake_test.go`), nennt er sie im selben Commit in §3 und im Block. Für einen Schnitt beim Handoff ist kein Teil vorab benannt; eine Überschreitung steht mit Grund im Block.

```groessenmarke
pfad: src/hexagon/services/hybrid/telemetrie_gleichzeitig_test.go
pfad: src/adapters/driven/odata/urlparser/grenzen_test.go
pfad: src/adapters/driving/httpodata/anfrage_test.go
produktcode: 0
fakes: 0
basis: b13d85e9
schaetzung: 665
marke: 900
```

**Rückführungen — vorab benannt:**

- `in-progress` → `next` (zu groß): über 900 Zeilen (Metrik wie oben). Eine Überschreitung schneidet nicht (`SPEC-128` Nr. 10 c); sie bekommt einen Eintrag `ueberschreitung` mit Grund im Block.
- `in-progress` → `open` (blockiert): eine Ursache liegt im Produkt, oder eine Behebung verlangt eine Änderung an Produktcode, Gate oder Spezifikation; Rückgabe an den Planner.

## 5. Closure-Trigger

DoD vollständig, Review und Verifikation bestanden, `make gates` grün im Hauptbaum, Closure-Notiz in §7 mit Lerneintrag.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst.

- Eine Ursache lässt sich nicht nachstellen — **Ausgang:** weiter offen; Register `BEO-REPO/test-fremden-pakets-flackert-unter-last` (`state.md`). Stand (Implementer, 2026-11-28): `TestGleichzeitigeSpans` und `TestUeberlangeEingabe` sind natürlich nachgestellt, `TestAnfrageBodyBytes` nicht (§3, *Befund der Ursachen*; Review F-5); die Behebung dort ruht auf der Meldung des Registers und FK6.
- Eine wiederholte Messung verdeckt eine Zuteilung des Parsers, die nicht in jedem Aufruf anfällt — **Ausgang:** entfallen; die Wiederholung ist entfernt (Auflage A1 der Verifikation, `49a4d9d9`), `TestUeberlangeEingabe` misst einmal (`ruhigeZuteilung`) und färbt die sieben Arten des Lesens wie `b13d85e9` (§3, Zeile *FK5 (Arten des Lesens)*).
- (N1) Eine Zuteilung vor der Prüfung der Länge, die nicht in jedem Aufruf anfällt, hängt im Lauf des ganzen Pakets an den früheren Aufrufen im Prozess — **Ausgang:** weiter offen als akzeptiertes Negativ (Planner, Closure), gleich dem Stand `b13d85e9`; Register `BEO-REPO/test-fremden-pakets-flackert-unter-last` (`state.md`). Grund: der Test misst je Form einmal, und andere Tests des Pakets geben vorher überlange Eingaben an den Parser. Folge: liest der Parser eine überlange Eingabe nur beim ersten Mal im Prozess oder nur jedes zweite Mal, bleibt `make test` grün; der Test allein (`-test.run`) färbt beide rot. Maß: im Paket 2 von 7 gefahrenen Arten grün („einmal je Prozess“, „jeder zweite Aufruf“), allein 0 von 7; die Klasse umfasst auch den Puffer je Parser und den Merker der letzten Eingabe, die in beiden Läufen rot sind.
- (N2) `TestAnfrageBodyBytes` bleibt rot, wenn der Dienst in 10 s keine 64 KiB liest, auch wenn die Ursache allein die Last ist — **Ausgang:** weiter offen als akzeptiertes Negativ (Planner, Closure); Register wie N1. Grund: die Schutzfrist gegen Hängen und tropfendes Lesen (FK7) misst den Fortschritt und braucht zwei Zahlen; 10 s ist die Zahl der früheren Gesamtfrist, 64 KiB je 10 s ist 1/128 dessen, was die frühere Frist für den größten Body verlangte (8 MiB in 10 s). Ein Body unter 64 KiB hat wie früher 10 s je Request. Folge: ein Prozess ohne diesen Fortschritt färbt den Lauf rot. Maß: eine Pause von 11 s rot, von 9 s grün; 0 von 32 Läufen mit 32 und 64 Schleifen rot.
- (N3) Ein Dienst, der in je 10 s mindestens 64 KiB liest und insgesamt länger als 10 s braucht, fällt durch `TestAnfrageBodyBytes` nicht auf; vor dem Slice war er rot — **Ausgang:** weiter offen als akzeptiertes Negativ (Planner, Closure; die engere Schwelle von 1 MiB, die die Verifikation wahlweise nennt, ist nicht übernommen und unter Last nicht gemessen); Register wie N1. Grund: jede zweite Schranke über die Gesamtdauer von höchstens 10 s bringt das Flackern zurück (FK6 mit `Client.Timeout`: rot, in der Meldung des Registers), eine größere ist nach §1 verboten. Folge: langsames, stetiges Lesen ab rund 6,4 KiB/s ist grün, solange die Zeitgrenze des Pakets reicht, und endet sonst an ihr statt an diesem Test. Maß: von fünf gefahrenen Formen des tropfenden Lesens enden vier am Stillstand und eine nicht (4 KiB je 200 ms ab 4 MiB, 20 KiB/s: vor dem Slice rot nach 10 s, jetzt `panic` bei `-test.timeout=60s`); dazu FK6 (rund 640 KiB/s, 13 s): vorher rot, jetzt grün, gewollt.
- (N4) `ruhigeZuteilung` nimmt allein die gelesene Quelle der fremden Zuteilung weg, und zwei ihrer Teile haben keinen Fänger — **Ausgang:** weiter offen als akzeptiertes Negativ (Planner, Closure; N4 ist nach der Verifikation entstanden und von keiner Prüfrunde gelesen); Register wie N1. (a) `debug.SetGCPercent(-1)`: Grund: eine Zuteilung der Speicherbereinigung über 4096 Bytes ist nicht erzwungen (gelesen sind 224 Bytes eines `sudog`); Folge: ohne den Teil wird nichts rot; Maß: allein `GOMAXPROCS(1)` 0 von 2000 erzwungenen Messungen, ohne und mit Detektor. (b) Das Zurücksetzen beider Einstellungen: Grund: kein Test des Zweigs liest sie danach; Folge: ohne es liefen die folgenden Tests des Prozesses auf einem Prozessor und ohne Speicherbereinigung; in der Wegwerfkopie geprüft (vorher 4/100 und 3/57, während der Messung 1/-1, danach wie vorher). (c) Eine zweite Quelle fremder Zuteilung ist nicht ausgeschlossen; sie fiele als Rot mit Zahl auf.
- Für `TestAnfrageBodyBytes` bleibt keine Behebung außer einer höheren Grenze (§1) — **Ausgang:** entfallen; nicht eingetreten: die Uhr des Stillstands ersetzt die Gesamtfrist (FK6, FK7), was sie dafür nicht mehr fängt, steht in N3.
- Dieselbe Form steht in weiteren Tests (Freigabe einer Schranke nach `cancel()` ohne Warten; Zuteilung mit absoluter Grenze; Gesamtfrist je Request über großen Bodies) — **Ausgang:** weiter offen; Register `BEO-REPO/form-eines-behobenen-flackerns-steht-in-weiteren-tests`; kein Folge-Slice (Entscheidung des Planners, §7, mit Auslöser). Bestand (`AGENTS.md` §3.17; Implementer, 2026-11-28, durch Suchen und Lesen): (a) `select` mit Freigabe-Kanal und `ctx.Done()` in Test-Fakes: 8 Stellen; Freigabe unmittelbar nach `cancel()`: 1 davon (`schranke.warte` in `hybrid`), behoben; Rest 0. (b) Grenze über `TotalAlloc`: außerhalb der drei Dateien 3 Aufrufe von `gesamtZuteilung` (`dicht_test.go` 2, `expand_vertrag_test.go` 1) und 11 eigene Messstellen (`urlparser/filter_grenzen_test.go`; `urlparserv2` 2; `model` 3; `jsoncodec` 2; `batchcodec` 1; `outboundtest` 1; `tests/lasttest` 1); jede Grenze ist mindestens 64 KiB, nicht geändert, kein Flackern beobachtet. In den drei Dateien: `TestUeberlangeEingabe` (4096 Bytes) und die zwei Aufrufe der Wächter in `grenzen_test.go` (kleinste gemessene Reserve 65 608 Bytes, also über zwölf neue Threads; nicht geändert, wie die übrigen). (c) Gesamtfrist über Bodies über 1 MiB: `TestAntwortBytes` (`httpodata/antwort_test.go`, Antwort von 8 MiB + 1, `u.client()` 10 s), 1 Test, nicht geändert; mit genau 1 MiB und fester Frist: `TestAngehaltenDreiNullDrei` und `TestLaufenderRequestEndet` in `httpodata` und `admin`, `TestSchliessenFrueh` in `httpodata` (5 Tests).
- `TestGleichzeitigeSpans` wird nach der Behebung seltener rot gegen einen geteilten Zustand, weil die Abbrüche nicht mehr mit den Antworten überlappen — **Ausgang:** entfallen; im Stand beim Review für ein Paar eingetreten (F-1) und in der Fix-Runde desselben Slice zurückgenommen (Verifikation: F-1 gedeckt). Stand (Implementer, Fix-Runde): beim Stand des Reviews trat es für das Paar Abbruch × Ende einer Upstream-Stufe ein; mit den Runden an beiden Zeitpunkten liegt keine gemessene Rate unter der von `b13d85e9` außerhalb der Streuung (§3, *Der Fang gegen geteilten Zustand*, *Paare Abbruch × Ende einer Stufe*).

## 7. Closure-Notiz

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Das Beobachtungs-Register · `grundlagen-traceability.md` §Herkunfts-Anker für Steering-Loop-Regeln.

**Closure** (Planner, 2026-11-28; Zweig `slice-test-flackern`, Stand vor der Closure `49a4d9d9`; `main` bei `89bc3783` ist darin enthalten, ein weiterer Merge entfiel; `make docs-check` vor der ersten Änderung: 1524 Dateien, 0 Befunde). Roadmap, Welle-Plan, der Plan [slice-race-laufzeit](../in-progress/slice-race-laufzeit.md) und das Register sind abweichend von Nr. 4 der [Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln) mit dieser Closure im Zweig geschrieben (Auftrag an den Planner über den Orchestrator). Review (`2026-11-28-slice-test-flackern-review`: 0 HIGH, 3 MEDIUM, 1 LOW, 1 INFO) und Verifikation (`2026-11-28-slice-test-flackern-verifikation`: bestanden mit Auflagen) liefen je einmal. **Die Auflagen A1 (MEDIUM) und A2 (LOW) hat der Implementer mit `49a4d9d9` erledigt; erneut geprüft hat das niemand, weder eine Prüfrunde noch der Planner.** Damit sind die neue Messung `ruhigeZuteilung`, N4 und die berichtigten Texte von N1 und N2 ungeprüft; die Verifikation hatte die Form der Messung vorher selbst gemessen. A3 ist diese Closure.

**Was geliefert ist:** drei Testdateien, kein Produktcode, kein Gate, keine Spezifikation, keine Schwelle ([ADR-0007](../../adr/0007-race-detektor-im-gate.md) unberührt). `TestGleichzeitigeSpans` wartet an einer eigenen Schranke und führt den Abbruch neben dem Ende beider Stufenarten; `TestUeberlangeEingabe` misst einmal ohne die gelesene Quelle fremder Zuteilung, die Grenze 4096 Bytes bleibt; `TestAnfrageBodyBytes` hat statt der Gesamtfrist je Request eine Uhr des Stillstands.

**Was funktioniert hat:** `TestGleichzeitigeSpans` und `TestUeberlangeEingabe` waren natürlich nachzustellen, die Ursachen sind gelesen (zufällige Wahl im `select`; neuer Thread der Laufzeit nach `ReadMemStats`). **Was anders lief:** `TestAnfrageBodyBytes` war natürlich nicht nachzustellen; die Behebung ruht auf der Meldung des Registers und einer erzwungenen Form. Die erste Fassung jeder der drei Behebungen nahm einen Fang oder eine Schranke weg, die zweite Fassung von `TestUeberlangeEingabe` wieder (Steering-Loop 1).

**Gate:** `make gates` grün am Stand `49a4d9d9` (Lauf des Implementers; `gates-passed.head` gleich `49a4d9d9`, `gates-passed.diffsha` gleich dem Hash des Arbeitsbaums vor der Closure, vom Planner gelesen und nachgerechnet). `test` und `race` liefen darin frisch (443,0 s und 505,7 s je `pruefung`), ebenso der Bau und `handbuch`; `lint` kam dort aus dem Schicht-Cache und war unmittelbar davor in einem eigenen Lauf des Implementers gebaut. Der Planner hat kein `make gates` gefahren, allein `make docs-check`, `make zeichen-check` und `make groessenmarke`. Der Lauf im Hauptbaum nach dem Merge (§5) und die CI folgen im Integrationsschritt. `make gegenproben` ist nicht gefahren.

**Größe:** 161 Zeilen (`git diff --numstat b13d85e9..49a4d9d9` über die drei Pfade des Blocks) bei Schätzung 665 und Marke 900; kein Eintrag `ueberschreitung`.

**Finding-Klassen:** Haltepunkt ordnet ein Paar, das der Fänger vorher nebenläufig führte · Fänger ohne Anlass abgeschwächt · Schutzfrist gegen Stillstand ohne Gesamtschranke, Folge nicht benannt · Aussage nicht an allen Stellen nachgezogen · Behebung ohne nachgestellte Ursache (Review); in der Verifikation dazu eine Wiederholung der Messung, die eine Zusage der Spezifikation seltener fängt, und ein Maß, das nur für den Test allein galt.

**Steering-Loop-Einträge** (Lerneintrag):

1. **Eine Flacker-Behebung schwächte drei Fänger.** Der Haltepunkt in `TestGleichzeitigeSpans` ordnete ein Paar, das vorher nebenläufig lief (F-1: zwei Mutationen von 20 von 20 rot auf 0 von 20). Die Wiederholung der Messung griff auch auf zwei Wächter über, die nie geflackert hatten (F-2). Die Uhr des Stillstands ließ tropfendes Lesen an der Zeitgrenze des Pakets enden (F-3). Die Fix-Runde deckte das und verlor mit der Wiederholung in `TestUeberlangeEingabe` drei von sieben Arten des Lesens (A1). Alle Läufe waren dabei grün; gefunden hat es jeweils der Vergleich **alt gegen neu mit derselben Mutation**. Was daraus für eine Flacker-Behebung folgt: die Rolle fährt die Mutationen am Stand vorher und nachher, und jede Zelle, die vorher rot und nachher grün ist, ist Befund oder Negativ mit Grund, Folge und Maß; die Quelle der Störung wird weggenommen, statt sie durch Wiederholen oder eine weitere Frist zu dulden. **Gezählt, nicht verkörpert:** `BEO-REPO/anpassung-eines-bestehenden-tests-lockert-seinen-faenger` erreicht mit diesem Slice 3×; den Ausgang weist die nächste Welle-Closure zu (Lese-Schritt).
2. **Geschärfter Sensor** (ohne neues Ziel von `make`): `TestAnfrageBodyBytes` endet bei fehlendem Fortschritt nach 10 s mit eigener Meldung „Stillstand“ (FK7); `TestGleichzeitigeSpans` fängt Wirkungen zwischen Abbruch und Ende einer Replay-Stufe, die vorher in keinem Lauf oder nur selten rot waren (§3, *Paare Abbruch × Ende einer Stufe*). Grenzen: N1 bis N4.

**Keine benannte Spec-Lücke:** dass `SPEC-136` Nr. 4 e keinen Durchsatz zusagt (N3), nennt die Verifikation als Grund, das Negativ anzunehmen, nicht als Lücke.

**Kein Zielort-Feld in diesem Slice:** nichts wurde in einer Regel verkörpert; eine Pflicht zur Anker-Paarung entsteht nicht.

**Entscheidung zu `TestAntwortBytes`** (Planner, Auflage A3): **Register, kein Folge-Slice.** Der Test (`src/adapters/driving/httpodata/antwort_test.go`) überträgt eine Antwort von 8 MiB + 1 unter der Gesamtfrist von 10 s aus `u.client()`, im selben Paket und unter demselben Detektor wie das behobene Flackern. Grund: er ist in keinem Lauf als rot festgehalten, seine Laufzeit unter Last ist nicht gemessen, und er ist nicht Teil der Erstabnahme. Folge: ein Rot unter Last ist möglich und träfe den Slice, der gerade fährt. Auslöser für einen Folge-Slice: das erste Rot an dieser Frist in `TestAntwortBytes` oder in einem der fünf Tests mit 1 MiB und fester Frist (§6); er nimmt dann die ganze Menge, und die Uhr des Stillstands in `anfrage_test.go` ist die vorhandene Bauart.

**Register** (je eine Datei `evidence/slice-test-flackern.md`, kein Zähler gesetzt): `BEO-REPO/anpassung-eines-bestehenden-tests-lockert-seinen-faenger` (3×, Schwelle neu erreicht), `BEO-REPO/ein-negativ-benennt-die-ungefangene-klasse-zu-eng`, `BEO-REPO/kommentar-nennt-mehr-elemente-als-der-test-prueft`, `BEO-REPO/berichtigung-erreicht-nicht-jede-stelle`, `BEO-REPO/schaetzformel-ueberschaetzt-den-slice`, `BEO-REPO/raten-messung-mit-zusatzlast-im-selben-container`; neu `BEO-REPO/form-eines-behobenen-flackerns-steht-in-weiteren-tests` (ein Beleg, offen). `BEO-REPO/test-fremden-pakets-flackert-unter-last` bekommt keinen Beleg (die natürlichen Nachstellungen sind Messungen, kein neues Auftreten in einem fremden Slice); sein Stand ist in `state.md` nachgezogen.

**Folge-Slices:** keine.

**Risiken aus §6:** jedes trägt genau einen Ausgang; entfallen sind die wiederholte Messung, die fehlende Behebung ohne höhere Grenze und das seltenere Rot von `TestGleichzeitigeSpans`; die übrigen sind weiter offen und stehen im Register; keines ist eingetreten im Sinn eines Carveouts oder Folge-Slice.

**Drei Paarungen:** Anker (kein Eintrag trägt ein Zielort-Feld) · Folge-Slice (keiner genannt; [slice-race-laufzeit](../in-progress/slice-race-laufzeit.md) ist nur nachgezogen und liegt in `open/`) · Register (die acht unter *Register* und die in §8 genannten Verzeichnisse existieren und tragen ein nicht leeres `evidence/`; die sieben mit Beleg tragen `evidence/slice-test-flackern.md`). Der Slice ist wellenlos; die nächste Welle-Closure prüft die Paarungen erneut.

**Offen für den Integrationsschritt:**

1. Merge nach `main`, danach `make gates` im Hauptbaum unter der Sperre, mit `test` und `race` frisch (Code und Tests geändert).
2. `make gegenproben` auf ruhigem Host und der Stempel (Nr. 2 der Übergangsregeln; `src` ist Eingabe). Es kann der Lauf aus Start-Bedingung 3 von [slice-race-laufzeit](../in-progress/slice-race-laufzeit.md) sein.
3. Push nur auf Anweisung des Users; danach den Lauf der CI zum Spitzencommit lesen.

**Gegenlesen** (`AGENTS.md` §3.18): dieser Plan, die Roadmap, der Welle-Plan, der Plan `slice-race-laufzeit` und die Register-Dateien sind mit dem Edit- und Write-Werkzeug geschrieben; Rohbytes deckt `make zeichen-check`.

## 8. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung.

**Vorgelagert — Sub-Area-Wahl prüfen:** eine Sub-Area, `*` (Kürzel `REPO`); alle berührten Sub-Areas GF.

**Vorgelagert — offene Beobachtungen sichten** (Planner beim Start, 2026-11-28; Zähler gleich der Zahl der Dateien unter `evidence/`, alle im Kürzel `BEO-REPO`):

- **Gegenstand:** `test-fremden-pakets-flackert-unter-last` (4×, geplant in diesem Slice). `sqlite-transaktionsvertrag-rot-unter-last` ist gestrichen (Ursache belegt und behoben) und nicht Teil des Slice.
- **Zu beachten:** `rate-ohne-detektor-schwankt-mit-der-last` (15×, verkörpert in `AGENTS.md` §3.10; jede Rate mit Last und Messendem), `raten-messung-mit-zusatzlast-im-selben-container` (1×; die Zusatzlast einer Messung benennen), `paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze` (4×, offen; `httpodata`, `hybrid` und `urlparser` bekommen keine teuren Wiederholungen), `fixture-gleicht-dem-wert-der-mutation` (17×), `gate-lauf-stufen-aus-dem-schicht-cache` (21×; die Läufe der drei Tests frisch), `betriebsregel-fuer-repo-dateien-verletzt` (25×; Übergangsregeln Nr. 8).
- **Planung:** `marke-beim-start-nicht-gesetzt` (1×; Marke mit diesem Start gesetzt), `schaetzformel-ueberschaetzt-den-slice` (34×; bei einem reinen Test-Slice liegt das Ende eher weit unter der Marke).

Kein Eintrag verlangt vor diesem Slice einen eigenen Slice.

**Modus-Begründungsblock:** entfällt, alle berührten Sub-Areas GF.
