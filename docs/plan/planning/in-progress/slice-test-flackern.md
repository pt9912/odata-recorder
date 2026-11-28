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
- Änderungen an `harness/`, `Makefile`, `Dockerfile` oder `tools/` — [slice-ci-github-actions](../in-progress/slice-ci-github-actions.md) hält die Gate-Kette (Nr. 7 der [Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln)); dieser Slice ist kein Kettenslice. Wer es müsste, gibt an den Planner zurück.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**.

- [ ] `TestGleichzeitigeSpans` wartet an einem Haltepunkt statt auf die Reihenfolge der Goroutinen; die Ursache ist vorher nachgestellt.
- [ ] Für `TestUeberlangeEingabe` und `TestAnfrageBodyBytes` ist die Ursache untersucht; je Test eine Behebung oder ein akzeptiertes Negativ mit Grund, Folge und Maß.
- [ ] `make gates` grün.
- [ ] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register (`../observations/`) fortgeschrieben; keine Beobachtung angefallen ist ebenfalls eine Antwort und wird in §7 notiert.
- [ ] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [ ] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen.

## 3. Plan (vor Code)

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/hexagon/services/hybrid/telemetrie_gleichzeitig_test.go` | update | Haltepunkt: die Abbrüche folgen unmittelbar der Freigabe der Stufe Replay, die Stufe Upstream fällt erst nach der Rückkehr der 16 abgebrochenen Aufrufe |
| `src/adapters/driven/odata/urlparser/grenzen_test.go` | update | `kleinsteZuteilung`: bis zu fünf Messungen, vor jeder Wiederholung zwei Läufe der Speicherbereinigung; sie tragen `TestUeberlangeEingabe`, `TestWaechterZuteilung` und `TestWaechterGemischt` |
| `src/adapters/driving/httpodata/anfrage_test.go` | update | `TestAnfrageBodyBytes`: statt `Client.Timeout` eine Uhr je Request, die jedes Read des Dienstes auf 10 s zurückstellt (`stillstand`); der Klient steht in dieser Datei, `u.client()` bleibt für die übrigen Tests |

**Tabelle *Zusage · Fänger*** (`AGENTS.md` §3.15; Planner beim Start, 2026-11-28; kein Architect-Lauf, weil der Slice keinen neuen Vertrag liefert und keine Entscheidung offen ist: er ändert Tests, ihre Zusagen stehen in den Spec-Stellen im Kopf). Spalten nach `SPEC-128` Nr. 3 a. Zwei Arten von Zeilen: das Urteil hängt nicht mehr an der Störung (Nachstellung), und der Test fängt weiter, was er vorher fing (Mutation). Nachstellung und Mutation laufen nur in einer Wegwerfkopie im Container, nie als Änderung im Zweig.

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| FK1 | (`SPEC-321` Nr. 9 a) Das Urteil von `TestGleichzeitigeSpans` hängt nicht davon ab, welchen bereiten Fall das `select` der Schranke wählt: die Runde gibt die Stufe Upstream erst frei, wenn alle 16 abgebrochenen Aufrufe zurückgekehrt sind | Nachstellung: Verzögerung zwischen Ankunft und `select` in `schranke.warte`; vor der Behebung rot, mit ihr grün | das Warten auf die Rückkehr entfernt, die Verzögerung bleibt | nebenläufig |
| FK2 | (`SPEC-321` Nr. 9 a) Art und Ergebnis je Stufe, darunter `abgebrochen`, je Span ein `Set` und ein `End` und die Summen 48, 48 und 16 prüft der Test unverändert | `TestGleichzeitigeSpans` | im Dienst: Abbruch endet als `antwort`; ein zweites `End`; ein Zähler fehlt | nebenläufig |
| FK3 | Kehrt ein abgebrochener Aufruf nicht zurück, endet der Test mit eigenem Fehler innerhalb von `frist`, nicht mit der Zeitgrenze des Pakets | `TestGleichzeitigeSpans` in der Wegwerfkopie | der Fake des Upstream beachtet `ctx` nicht | nebenläufig |
| FK4 | Eine einmalige fremde Zuteilung während einer Messung macht `TestUeberlangeEingabe` nicht rot | Nachstellung: eine fremde Zuteilung über 4096 Bytes in einer Messung; vor der Behebung rot, mit ihr grün | die Behebung entfernt, die Zuteilung bleibt | andere |
| FK5 | (`SPEC-160` Nr. 6) Liest der Parser eine überlange Eingabe, wird der Test in jeder der vier Formen rot; die Grenze bleibt 4096 Bytes | `TestUeberlangeEingabe` | je Form: Dekodieren oder Zerlegen vor der Prüfung der Länge | andere |
| FK6 | Das Urteil von `TestAnfrageBodyBytes` hängt nicht an der Gesamtdauer der Übertragung (oder akzeptiertes Negativ nach DoD Punkt 2) | Nachstellung: der Dienst liest den größten Body über mehr als 10 s verteilt; vor der Behebung rot, mit ihr grün | die Behebung entfernt, die Verzögerung bleibt | nebenläufig |
| FK7 | Ein Request ohne Antwort endet als Fehler dieses Tests, nicht mit der Zeitgrenze des Pakets | `TestAnfrageBodyBytes` in der Wegwerfkopie | der Dienst kehrt nicht zurück, die Schutzfrist entfernt | nebenläufig |
| FK8 | (`SPEC-136` Nr. 4 e) Alle acht Größen an beiden Bindungen kommen unverändert und ohne Grenze beim Dienst an | `TestAnfrageBodyBytes` | der Adapter kürzt bei 8 MiB; er ändert ein Byte | andere |

Der Bericht nennt je Zeile Mutation und roten Lauf; wird eine nur mit Wahrscheinlichkeit rot, steht die Rate mit Zahl der Prozesse, Last und Messendem (`AGENTS.md` §3.10), und der Absatz steht auch hier in §3. Für die unveränderten drei Tests mit Behebung nennt er die Läufe ohne und mit Detektor (Zahl, Last, Messender).

**Befund der Ursachen** (Implementer, 2026-11-28; Wegwerfkopien in einem eigenen Container mit `--network none --memory=4g --memory-swap=4g --cpus=4`, Image `race`, Go 1.27.1; Last sind Rechenschleifen im selben Container; Host mit 20 Prozessoren, geteilt; Läufe unter `flock /tmp/odata-recorder-heavy.lock`; je Prozess `-test.count=1`; „P“ ist `GOMAXPROCS`, „Detektor“ ist `-race`):

- `TestGleichzeitigeSpans`, natürlich nachgestellt: vor der Behebung ohne Detektor, P 4, 8 Schleifen 4 von 1000 Prozessen rot mit der Meldung des Registers („Szenario 5: Spans [upstream=antwort], erwartet [upstream=abgebrochen]“); P 1 ohne und mit Detektor je 0 von 1000; Last des Hosts 2,2 bis 5,4. Nach der Behebung P 4 ohne Detektor 0 von 2000, mit Detektor 0 von 200, P 1 ohne 0 von 1000; Last 2,5 bis 7,5.
- `TestUeberlangeEingabe`, natürlich nachgestellt: vor der Behebung ohne Detektor 2 von 2000 und 6 von 6000 Prozessen rot („pfad: Zuteilung 5352“), mit Detektor 2 von 400 und 1 von 600 (5608); 4 Schleifen, Last 3,4 bis 10,8. Ursache, an einem Heap-Profil (`MemProfileRate=1`, 12 000 Messungen) gelesen: die Laufzeit startet nach `ReadMemStats` einen neuen Thread (`wakep`, `startm`, `newm`, `allocm`: 2048 + 480 + 480 + 1152 + 1152 + 8 = 5320 Bytes); dazu 224 Bytes eines `sudog` der Speicherbereinigung. 5320 und die 32 Bytes der Abweisung sind die 5352, mit dem `sudog` die im Register beobachteten 5576. Nach der Behebung ohne Detektor 0 von 6000, mit Detektor 0 von 600.
- `TestAnfrageBodyBytes`, natürlich **nicht** nachgestellt: der Request von 8 MiB dauerte mit Detektor 52 bis 63 ms ohne Last, 0,3 bis 0,9 s mit 16 und 0,05 bis 2,3 s mit 64 Schleifen (je 5 Läufe, 0 von 15 rot; Last 2,4 bis 5,5); mit 32 Schleifen vor und nach der Behebung je 0 von 8 mit und 0 von 8 ohne Detektor rot (längster Lauf des Tests mit Detektor 29 s vorher und 21 s nachher, Last 9 bis 18). Nachgestellt allein deterministisch (FK6), mit der Meldung des Registers (`Client.Timeout exceeded while awaiting headers`).

**Ergebnis je Zeile** (Messender: Implementer). Jede Mutation lief nur in der Wegwerfkopie.

| Nr. | Nachstellung oder Mutation | Ergebnis |
|---|---|---|
| FK1 | 200 ms zwischen Ankunft und `select`, nur Szenario Abbruch: Stand vor der Behebung · mit ihr · ohne `warteAufEnde(t, &abgebrochene)` | rot · grün · rot („Szenario 5: Spans [upstream=antwort]“) |
| FK2 | Abbruch endet als `antwort`; zweites `End`; Zählung für `ODR-E5001` fehlt | je 20 von 20 Prozessen rot bei P 1 und P 4, ohne und mit Detektor, vorher wie nachher |
| FK3 | der Fake des Upstream ruft `warte` mit `context.WithoutCancel(ctx)`; zusätzlich: abgebrochene Aufrufe hängen ohne eigene Frist an `sU.frei` | beide rot nach 20 bis 21 s mit „die abgebrochenen Aufrufe endeten nicht innerhalb der Frist“, die Runde gibt vorher frei und wartet auf alle Aufrufe |
| FK4 | fremde Zuteilung von 5576 Bytes in der Messung Nr. 0, 1, 2 oder 3 (je eine der vier Formen); in 4 und in 5 Messungen in Folge; Behebung entfernt (`gesamtZuteilung` statt `kleinsteZuteilung`) | vorher je Form rot, nachher je Form grün; 4 in Folge grün, 5 rot; ohne Behebung rot |
| FK5 | vor der Prüfung der Länge: `dekodiere(pfad)`, `strings.Split(pfad, "/")`, `dekodiere(rawQuery)`, `model.QuerySegmente(rawQuery)`; ein Puffer aus `sync.Pool`; derselbe ohne `runtime.GC()` in `kleinsteZuteilung` | die vier je rot in genau ihrer Form (1,4 bis 16,8 MB); Pool rot; ohne `runtime.GC()` grün |
| FK5 (Wächter) | `ParseURL` teilt `64 · n + 70000` Bytes zusätzlich zu | `TestWaechterZuteilung` und `TestWaechterGemischt` rot |
| FK6 | der Dienst liest den größten Body in Stücken von höchstens 64 KiB mit je 100 ms Pause: vor der Behebung · mit ihr · ohne `uhr.Reset` · mit `Client.Timeout`; eine Pause von 9 s und von 11 s | rot · grün · rot · rot; 9 s grün, 11 s rot („Stillstand“) |
| FK7 | der Dienst liest alles und kehrt nicht zurück; er liest nie; ersteres und die Uhr bricht nicht ab (`-timeout=60s`) | rot nach 11 s mit „Stillstand“ · ebenso · `panic: test timed out` (Zeitgrenze des Pakets) |
| FK8 | `anfrageAus` kürzt bei 8 MiB; kippt ein Byte an der Stelle 0, 4096, 65536, 8388608 | je rot („erwartet gleiche Bytes“) |

**Raten der Klasse *nebenläufig*** (ein Prozess je Lauf, ohne und mit Detektor gleich; 4 oder 10 Prozesse zugleich; Last des Hosts 2,4 bis 6,2; Messender: Implementer): FK1 vor der Behebung und ohne Warten 20 von 20 rot, mit ihr 0 von 20; FK2 siehe unten; FK3 20 von 20 rot mit der eigenen Meldung, 0 von 20 mit `panic`; FK6 vor der Behebung und ohne `uhr.Reset` 20 von 20 rot, mit ihr 0 von 10; FK7 20 von 20 rot. Die Zeilen FK4, FK5 und FK8 liefen je einmal (kein Zufall in der Eingabe).

**Der Fang gegen geteilten Zustand** (D16 des Hybrid-Dienstes, §6): 11 Mutationen an `span.go`, je 20 Prozesse; Spalten P 1 ohne · P 1 mit Detektor · P 4 ohne · P 4 mit; Last des Hosts 1,8 bis 4,4. „Vor“ ist `b13d85e9`, „nach“ dieser Slice (gemessen vor der letzten Änderung am Fehlerweg der Wartestelle; der grüne Weg ist derselbe).

| Mutation | vor | nach |
|---|---|---|
| Abbruch als `antwort`; zweites `End`; Zählung fehlt; Span geteilt; `End` jeder zweite; Zählung jede zweite; Ergebnis „abgebrochen“ bleibt für alle folgenden | je 20 · 20 · 20 · 20 | je 20 · 20 · 20 · 20 |
| Ergebnis aus geteilter Variable ohne Ordnung | 0 · 20 · 0 · 20 | 0 · 20 · 0 · 20 |
| Ergebnis unter einer Sperre geteilt, Schreiben und Lesen getrennt | 0 · 0 · 16 · 20 | 0 · 0 · 20 · 20 |
| Ergebnis über `atomic.Value` | 0 · 0 · 14 · 20 | 0 · 0 · 15 · 20 |
| „der letzte war ein Abbruch“ gilt auch für diese Anfrage (`atomic.Bool`, `Gosched`) | 0 · 4 · 13 · 20 | 20 · 20 · 20 · 20 |

Bleibt der Abbruch, wie zuvor, hinter der Ankunft der Kette und wird allein auf die Rückkehr gewartet, sinken zwei Raten (`atomic.Value` bei P 4 ohne Detektor 7 von 20; die letzte Zeile 0 · 0 · 1 · 0); deshalb folgen die Abbrüche der Freigabe der Stufe Replay.

**Randformen:** Das Raster nach `AGENTS.md` §3.16 entfällt: es gibt keinen neuen Vertrag und keine neue Operation.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): kein Trigger außer der Priorisierung; nicht Teil der Erstabnahme.

**Stand beim Start** (Planner, 2026-11-28, `main` bei `7c9014bb`, durch Lesen und Suchen, ohne Testlauf): Die Bedingung ist erfüllt. Keine Frage an den Architect ist offen. *Kollision:* in `in-progress/` liegt daneben allein [slice-ci-github-actions](../in-progress/slice-ci-github-actions.md); sein Zweig ändert gegen `main` den Workflow, `harness/` und seinen Plan, keinen Pfad unter `src/`. Dieser Slice ändert keinen davon. Er ist keine Voraussetzung der CI und sie keine von ihm; wer später mergt, nimmt `main` vorher auf (Nr. 5 der [Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln)).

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

- Eine Ursache lässt sich nicht nachstellen — **Ausgang:** weiter offen; dann trägt der zweite Liefer-Punkt ein Negativ mit der gemessenen Zahl der Läufe. Stand (Implementer, 2026-11-28): `TestGleichzeitigeSpans` und `TestUeberlangeEingabe` sind natürlich nachgestellt, `TestAnfrageBodyBytes` nicht (§3, *Befund der Ursachen*); die Behebung dort ruht auf der Meldung des Registers und FK6.
- Eine wiederholte Messung verdeckt eine Zuteilung des Parsers, die nicht in jedem Aufruf anfällt — **Ausgang:** offen, Adresse Planner (Closure): akzeptiertes Negativ (N1). *Zusage, die fehlt:* eine Zuteilung, die nicht in jeder von bis zu fünf Messungen anfällt, bleibt ungefangen; Grund: nach Bytes ist sie von einer einmaligen fremden Zuteilung nicht zu unterscheiden, die FK4 dulden muss. Folge: ein Parser, der vor der Prüfung der Länge in einen über die Aufrufe gehaltenen Puffer liest, einmal je Prozess oder nur jedes zweite Mal zuteilt, fällt durch diese Tests nicht auf. Maß: 3 von 3 gefahrenen Formen (gehaltener Puffer, einmal je Prozess, jeder zweite Aufruf) nachher grün, vorher rot. Ein Puffer aus `sync.Pool` ist rot, vorher wie nachher allein in der Form, die ihn als erste kalt füllt (1 von 4); ohne die zwei Läufe der Speicherbereinigung ist er grün. Fremde Zuteilungen in allen fünf Messungen in Folge färben rot (FK4); beobachtet 0 von 6600 Prozessen.
- (N2) `TestAnfrageBodyBytes` bleibt rot, wenn der Dienst 10 s lang kein Byte liest, auch wenn die Ursache allein die Last ist — **Ausgang:** offen, Adresse Planner (Closure): akzeptiertes Negativ. Grund: die Schutzfrist gegen Hängen (FK7) misst den Stillstand und braucht eine Zahl; 10 s ist die Zahl der früheren Gesamtfrist. Folge: ein Prozess ohne Rechenzeit über 10 s färbt den Lauf rot. Maß: eine Pause von 11 s rot, von 9 s grün; 0 von 16 Läufen mit 32 Schleifen rot.
- Für `TestAnfrageBodyBytes` bleibt keine Behebung außer einer höheren Grenze (§1) — **Ausgang:** offen, Adresse Planner (Closure). Stand (Implementer): nicht eingetreten; die Uhr des Stillstands ersetzt die Gesamtfrist (FK6, FK7).
- Dieselbe Form steht in weiteren Tests (Freigabe einer Schranke nach `cancel()` ohne Warten; Zuteilung mit absoluter Grenze; Gesamtfrist je Request über großen Bodies) — **Ausgang:** offen, Adresse Planner: ob die Reste einen Folge-Slice bekommen (`AGENTS.md` §3.17; Implementer, 2026-11-28, durch Suchen und Lesen). (a) `select` mit Freigabe-Kanal und `ctx.Done()` in Test-Fakes: 8 Stellen; Freigabe unmittelbar nach `cancel()`: 1 davon (`schranke.warte` in `hybrid`), behoben; Rest 0. (b) Grenze über `TotalAlloc`: außerhalb der drei Dateien 3 Aufrufe von `gesamtZuteilung` (`dicht_test.go` 2, `expand_vertrag_test.go` 1) und 11 eigene Messstellen (`urlparser/filter_grenzen_test.go`; `urlparserv2` 2; `model` 3; `jsoncodec` 2; `batchcodec` 1; `outboundtest` 1; `tests/lasttest` 1); jede Grenze ist mindestens 64 KiB, nicht geändert, kein Flackern beobachtet. In den drei Dateien: `TestUeberlangeEingabe` (4096 Bytes) und die zwei Aufrufe der Wächter in `grenzen_test.go` (kleinste gemessene Reserve 65 608 Bytes, also über zwölf neue Threads; mitgezogen). (c) Gesamtfrist über Bodies über 1 MiB: `TestAntwortBytes` (`httpodata/antwort_test.go`, Antwort von 8 MiB + 1, `u.client()` 10 s), 1 Test, nicht geändert; mit genau 1 MiB und fester Frist: `TestAngehaltenDreiNullDrei` und `TestLaufenderRequestEndet` in `httpodata` und `admin`, `TestSchliessenFrueh` in `httpodata` (5 Tests).
- `TestGleichzeitigeSpans` wird nach der Behebung seltener rot gegen einen geteilten Zustand, weil die Abbrüche nicht mehr mit den Antworten überlappen — **Ausgang:** offen, Adresse Reviewer: der Kommentar des Tests nennt nur, was er fängt (`AGENTS.md` §3.11). Stand (Implementer): bei Warten allein trat es ein; mit den Abbrüchen unmittelbar nach der Freigabe der Stufe Replay sinkt keine der 11 gemessenen Raten (§3, *Der Fang gegen geteilten Zustand*).

## 7. Closure-Notiz

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Das Beobachtungs-Register · `grundlagen-traceability.md` §Herkunfts-Anker für Steering-Loop-Regeln.

Noch nicht begonnen.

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
