# Verifikationsbericht: slice-redaction-raute — 2026-11-30

**Rolle:** Verifier (DoD, Vertrag, Plan gegen Code; kein zweiter Review-Durchgang).

**Gegenstand:** Zweig `slice-redaction-raute`, Stand `fe690f64`, gegen `main` `554a80db`. **Modell:** claude-sonnet-5-5.

**Eingang:** Plan `slice-redaction-raute` (§2, §3, §6), Review `2026-11-30-slice-redaction-raute-review`, `SPEC-136` Nr. 4 j, `SPEC-294` Nr. 5 und 7 a.

## Verdikt

**Bestätigt.** Beide Liefer-Punkte der DoD sind am Stand `fe690f64` erfüllt. F-1, F-2, F-3 und F-5 sind geschlossen. §6 Nr. 3 und 4 sind sachlich zutreffend. Kein Befund über INFO; ein INFO-Punkt (V-1) geht an die Closure. Die Closure-Punkte der DoD (Notiz, Beleg-Stand, Register, Risiko-Ausgänge, Paarungen) sind offen und nicht Gegenstand dieser Prüfung.

## Sensoren (selbst gefahren, unter der Sperre des Hosts)

| Lauf | Ergebnis | Frisch oder Cache |
|---|---|---|
| `make gates` | Exit 0 | Die Stufen `build`, `test`, `race`, `lint`, `handbuch`, `katalog` und die Werkzeug-Stufen kamen aus dem Cache (`CACHED`). `docs-check` (0 Befunde), `groessenmarke`, `test-image`, `test-contract`, `test-determinism`, `test-integration`, `test-security` liefen ihre Prüfung. |
| Stufe `test` mit `--no-cache-filter test` | Exit 0, `pruefung test: ok` | frisch |
| Stufe `race` mit `--no-cache-filter race` | Exit 0, `pruefung race: ok` (darin `httpodata`, `tests/integration`) | frisch |
| `make groessenmarke` (Teil von `make gates`) | Messung 744 von Marke 600, Eintrag bis 800 | frisch |

`make handbuch-check` und `make katalog-check` sind aus dem Cache belegt: unveränderte Eingaben, letztes Ergebnis grün. `make gegenproben` ist nicht gefahren (Integrationsschritt, außerhalb der DoD). Die Gates liefen vor dem Schreiben dieses Berichts am Stand `fe690f64`.

## DoD

| Punkt | Ergebnis | Beleg |
|---|---|---|
| Liefer-Punkt 1: `#` im Request-Target | erfüllt | Code in `bearbeite` hinter der Zulassung und vor `anfrageAus`; Tests der Zeilen 14 bis 18; Probe und Mutationen unten |
| Liefer-Punkt 2: Handbuch und Stand | erfüllt | Zwei Zeilen zu `ODR-E5006` mit `#` und `%23`; `SPEC-136` (Nr. 4 i, 4 j, *Ungeprüft*), `SPEC-294` Nr. 5 und 7 a, `SPEC-067`, die zwei Sätze zu `net/http` in `SPEC-121` und `SPEC-135`. Die Suche nach „nicht geliefert“ zu Nr. 4 j und nach dem alten Satz findet nichts. Alte Datenverzeichnisse: Handbuch-Absatz *Vorhandene Datenverzeichnisse* |
| Vertrag, Architect vor dem Code | erfüllt | `6dade431`, `9d3985f9` |
| `make gates` grün | erfüllt | oben |
| Review liegt vor | erfüllt | Review-Report |

## Tabelle Zusage · Fänger gegen den Vertrag

| Zeile | Fänger vorhanden | Ergebnis |
|---|---|---|
| 14 | `TestAnfrageRaute` (781 Targets mit 440 abzuweisen, 886 Nachbarn, 21 Formen, 14 Methoden, 4 Body-Formen; Zahlen vom Test selbst geprüft) | trägt; Z6 rot |
| 15 | `TestAnfrageRauteAngehalten` | trägt |
| 16 | `TestAnfrageRauteTelemetrie` | trägt für Antwort, Span, Zähler, Log-Port; Z5 rot |
| 17 | `TestAnfrageRauteNichtBetroffen` | trägt |
| 18 | `TestRauteAmProzess` | trägt; Y1, Y3 bis Y5, Z1 bis Z3 allein hier rot |

Jede Zelle des Rasters und jede Zeile der Zusatztabelle nennt einen Fänger oder ein Negativ. Die zwei am Prozess ungeführten Modi (`mock`, `hybrid`) hat die Probe am Binary geführt.

## Review-Findings

| ID | Ergebnis | Beleg |
|---|---|---|
| F-1 (MEDIUM) | geschlossen | `Start` läuft im eigenen Prozess; durchsucht werden Standard- und Fehlerausgabe. Mutationen in weiteren Formen (anderer Aufruf, späterer Zeitpunkt, andere Ebene, allein ein Modus) sind an `TestRauteAmProzess` rot (Y1 bis Y5). Selbst geöffnete Ziele und umkodierte Werte stehen als Negativ in §3. Rest: V-1 |
| F-2 (LOW) | geschlossen | §6 Nr. 5 und *Ungeprüft* nennen alle Formen; eigene Messung am Binary deckt sich: ohne `Connection: close` bleibt die Verbindung in allen vier Formen offen, mit ihm schließt sie bei `Content-Length` und bleibt bei chunked offen; 404 verhält sich in allen acht Zellen gleich |
| F-3 (INFO) | geschlossen | *Ungeprüft* und Nr. 4 c nennen die Ausnahme für ein Target mit `#` |
| F-5 (INFO) | geschlossen | §3 nennt 744; `make groessenmarke` misst 744 |

F-4 steht als akzeptiertes Negativ in §3 (HTTP/1.0, TLS, `Upgrade`); HTTP/1.0 ist am Binary 400.

## Abweichung des Implementers: §6 Nr. 3 und 4

Auf `main` standen beide auf *offen* mit Adresse Planner; die Ausgänge hat der Merge-Commit `06b26f9c` im Zweig gesetzt. Beide sind sachlich zutreffend und vom Planner auf `main` belegt:

- **Nr. 3 *entfallen*:** `slice-redaction-body-links` §7 *Größe* misst `297a7cf2..2c99d1ae`; dieser Stand trägt `tests/integration/raute_test.go` nicht, auch der Merge `38f297d0` nicht. Jene Messung konnte den Test nicht zählen.
- **Nr. 4 *erledigt*:** `slice-redaction-body-links` §6 Nr. 14 steht auf *erledigt (Planner, Closure)*, sein §1 nennt `slice-redaction-raute` als Nehmer von (c), und `slice-redaction-restformen` verweist für das `#` hierher.

Die Ausgänge übernehmen die Entscheidung des Planners, sie treffen keine eigene.

## Probe am gebauten Binary

Binary aus dem Stand `fe690f64`, ein Container ohne Netz, Upstream im selben Container, 154 Marken, 0 Abweichungen.

| Prüfung | Ergebnis |
|---|---|
| `record`, `replay` (mit und ohne Zuordnung), `mock`, `hybrid` (mit und ohne Workspace-Header): Pfad, Query, Wert vor `#`, `?#`, `%zz#`, unbekannter Pfad, absolute-form, opaque, `CONNECT`, `HEAD`, `DELETE`, `OPTIONS`, Literal in `$filter`, `#` am Ende, 60000 Bytes, HTTP/1.0 | 400 `ODR-E5006` mit `X-Correlation-Id` (`HEAD` ohne Body), kein Echo |
| `*#…`, `#` im Host | Klartext-400 von `net/http` |
| Upstream während der Abweisungen | je Modus 0 Anfragen |
| `record`: Fehlerzähler | `ODR-E5006` steht auf 17, der Zahl der Abweisungen mit Fehlerobjekt |
| `replay`: Cursor | zwischen den Abweisungen liefert `$count` `7`, dann `11` |
| Suche nach der Marke | in keiner Datei unter `DATA_DIR`, in keiner Ausgabe der Prozesse, nicht am Upstream, nicht in der Austauschliste der Session |
| Gegenprobe | `%23` geht unverändert an den Upstream; `%23`-Wert und `#`-Header-Wert findet die Suche in `odata-recorder.db` |

## Eigene Mutationen

Wegwerf-Kopie von `server.go` im Container; Nullprobe vorher und nachher grün; kein gemeinsamer Zustand, keine Rate. *A* = Paket `httpodata`, *P* = `TestRauteAmProzess`.

| Nr. | Mutation | A | P |
|---|---|---|---|
| Y1 | Pfad und Query nach `os.Stdout` | grün | rot |
| Y2 | Target in den Writer des Standard-Logs | rot (`TestSchreibstellenDesAdapters`) | rot |
| Y3 | `print` erst beim Verlassen des Handlers | grün | rot |
| Y4 | `slog.Default().Warn` mit Query und Pfad | grün | rot |
| Y5 | allein im Modus `replay` nach `os.Stderr` | grün | rot |
| Y6 | allein bei `HEAD` ins Standard-Log | grün | **grün** (V-1) |
| Z1 | Ausnahme bei Workspace-Header | grün | rot |
| Z2 | Ausnahme bei `Authorization` | grün | rot |
| Z3 | Ausnahme im Modus `replay` | grün | rot |
| Z4 | Abweisung setzt `Connection: close` | grün | grün (erwartet: Beschreibung unter *Ungeprüft*, keine Zeile der Tabelle) |
| Z5 | Query in einen Antwort-Header | rot | grün |
| Z6 | ein Byte des Bodys gelesen | rot | grün |

## Entscheidungs-Konformität und Plan gegen Code

- `SPEC-136` Nr. 4 j ist wie beschrieben gebaut; kein eigener Fehlercode, keine Regel für `raw_query`, keine Änderung der Weiterleitung. Der Plan nennt keine Architekturentscheidung; keine ist berührt.
- Ausschlüsse aus §1 gehalten: `git diff --name-only` zeigt nichts unter `src/hexagon`, `src/bootstrap`, `tests/e2e`, nichts an der Gate-Kette.
- Die Dateien des Diffs entsprechen der Tabelle in §3 (dazu Plan und Review); `anfrage.go` ist wie angekündigt unverändert.
- Keine Rückführung aus §4 ist eingetreten.
- Die Commit-Messages des Zweigs nennen `LH-*` und keine Struktur-Kennung.

## Befunde an den Planner

| ID | Kategorie | Befund | Folge |
|---|---|---|---|
| V-1 | INFO | `TestRauteAmProzess` sendet am Prozess allein `GET` und `POST`. Ein Schreiben in die Standardströme, das an einer anderen Methode hängt, bleibt grün (Y6, 1 von 1 gefahren); die Negative in §3 nennen die Achse Methode nicht. Der Code unterscheidet im Zweig der Abweisung keine Methode, und die Probe findet in den Ausgaben nichts | bei der Closure als akzeptiertes Negativ benennen; keine Code-Änderung nötig |

**Hinweise zu den Risiken in §6** (Ausgang setzt der Planner): Die angepassten Bestandstests prüfen weiter jedes Byte außer `#` (Zahlen vom Test selbst gehalten); ein stehengebliebener Satz zum alten Verhalten fand sich nicht; der Diff gegen `main` trägt in Spezifikation und Handbuch allein Änderungen dieses Slice, und `make gates` ist nach dem Merge grün.
