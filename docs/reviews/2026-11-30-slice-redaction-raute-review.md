# Review-Report: slice-redaction-raute — 2026-11-30

**Review-Art:** Code — geprüft gegen Plan, Spezifikation und Hard Rules, nicht gegen die DoD.

**Gegenstand:** `git diff 9d3985f9..f6e539eb` (zwei Commits, Zweig `slice-redaction-raute`).

**Skill:** `.harness/skills/reviewer.md` @ `f6e539eb` ·
**Modell:** claude-sonnet-5-5 · **Datum:** 2026-11-30

> **Zitier-Form** *(dieser Block bleibt stehen — er ist Norm, kein
> Ausfüll-Hinweis)*. Dieser Report friert ein; was er zitiert, bewegt sich
> weiter. Deshalb: **Kennung, nicht Adresse** — `slice-<Kennung>` statt seines
> Lifecycle-Pfads, `make <target>` statt eines Links auf die Sensor-Datei, eine
> Baseline-Stelle als Tag und Pfad in Inline-Code statt als Link. Ein `pfad`-Feld
> auf den geprüften Gegenstand ist davon nicht betroffen.

**Eingangs-Kontext:**

- Plan `slice-redaction-raute` (§1, §3 mit Tabelle, Mutationen und Negativen, §6)
- `SPEC-136` Nr. 2, 3, 4 h bis j, 11, *Ungeprüft*; `SPEC-294` Nr. 5 und 7 a; `SPEC-128`
- `LH-QA-04`, `LH-FA-14`; keine ADR
- `AGENTS.md` (Hard Rules)

**Läufe dieses Reviews:** je Lauf ein Container aus der Stufe `source` des Stands `f6e539eb`, ohne Netz, 4 GiB, 4 CPU, unter der Sperre des Hosts; Mutationen allein in Wegwerfkopien im Container. Nullprobe grün (`httpodata`, `tests/integration`). `make gates` und `make lint` sind nicht gefahren.

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Schreibt der Zweig der Abweisung das Request-Target mit `log.Default().Println` aus, bleiben das Paket `httpodata` und `TestRauteAmProzess` grün (Mutation X2); dasselbe mit `os.Stderr` (X1), das nach der Konfiguration allein `forbidigo` meldet (gelesen, nicht gefahren). Der Test am Prozess durchsucht nur den Strom, den `bootstrap.Start` erhält, nennt ihn aber die Ausgabe des Prozesses samt Log; die Zusage „nicht in der Ausgabe des Prozesses“ hat für diesen Weg weder Fänger noch benanntes Negativ. Der geprüfte Code selbst schreibt nichts (Probe am Binary). | `AGENTS.md` §3.15, §3.11; `LH-QA-04` | `tests/integration/raute_test.go` · „sein Fehlerstrom ist die Ausgabe des Prozesses samt Log und Spans“; Plan §3 · „weil nur dessen Fehlerstrom die Ausgabe des Prozesses trägt“ | nein — kein Gate; die Mutation zeigt es | Zusage über eine Senke ohne Fänger für einen Schreibweg |
| F-2 | LOW | Der offene Punkt 5 nennt eine Messung, die allein für einen Client gilt, der selbst `Connection: close` sendet. Ohne diesen Header bleibt die Verbindung auch bei `Content-Length: 5` mit und ohne `Expect` und bei chunked ohne `Expect` offen (alle vier Formen), und die 404 `ODR-E5005` verhält sich in allen acht Zellen gleich. | `AGENTS.md` §3.13 (der Eintrag ist die Übergabe an den Architect) | Plan §6 · „bei `Content-Length` mit `Expect` schließt sie sofort“ | nein — Sonde am Binary | Messung in der Übergabe gilt nur unter der Hilfe des Tests |
| F-3 | INFO | *Ungeprüft* von `SPEC-136` nennt für absolute-form, authority-form und `*` weiter die Folge 404 `ODR-E5005`; mit `#` ist die Antwort 400. Die Ausnahme steht allein in Nr. 4 j. | `AGENTS.md` §3.9 | `spec/spezifikation.md` · „Absolute-form, authority-form und `*` (Nr. 4c). Folge: 404 `ODR-E5005`.“ | nein | Zusammenfassung ohne Hinweis auf die neue Ausnahme |
| F-4 | INFO | Eine Ausnahme der Prüfung für HTTP/1.0 (X3), für TLS (X4) oder für Requests mit `Upgrade` (X8) bleibt grün; der Code behandelt diese Wege nicht verschieden, und am Binary ist jeder 400. Eine Ausnahme für `mock` und `hybrid` (X5) bleibt grün, wie das akzeptierte Negativ der Zusatztabelle sagt; am Binary sind beide 400. | `AGENTS.md` §3.15 (Achsen) | Plan §3, Zeile 14 · „jede Form, jede Methode, jeder Service“ | nein | Achse ohne Fänger, vom Code nicht unterschieden |
| F-5 | INFO | Gemessen sind 705 Zeilen (Summe aus `git diff --numstat c13041c5..f6e539eb` über die sechs Pfade des Blocks) bei Marke 600; der Plan nennt die aufgerundete Obergrenze 800 und den Grund, die Messung selbst nicht. Der Grund trifft zu: Testcode allein sind 683 Zeilen, Produktcode 22 bei erwarteten 40. | `AGENTS.md` §3.14; `SPEC-128` Nr. 5 d | Plan §3 · „ueberschreitung: 800“ | ja — `make groessenmarke` (nicht gefahren) | Messwert allein als Obergrenze genannt |

## Probe am gebauten Binary (rohes TCP und TLS)

Upstream im selben Container, jede Anfrage mit eigener Marke, danach Suche in allen Dateien unter `DATA_DIR` und in der Ausgabe des Prozesses.

| Weg | Ergebnis |
|---|---|
| origin-form (Pfad, Query, unbekannter Pfad), absolute-form (Pfad, Query), opaque, `CONNECT` mit Pfad, mit `h:443/#…` und mit Query | 400 `ODR-E5006`, nichts am Upstream |
| `#` im Host oder in der Benutzerangabe der absolute-form und authority-form, `*#…`, Target allein `#…` | Klartext-400 von `net/http`, ohne Echo |
| HTTP/1.0 mit und ohne `Host`, mit `keep-alive`; nur LF als Zeilenende | 400 `ODR-E5006` |
| Leerzeichen, Tab, CR, NUL vor `#`; führendes CRLF; doppelte Request-Line (zwei Formen) | Klartext-400, nichts am Upstream, auch die erste Zeile nicht |
| Pipelining vor und hinter der Abweisung; Body, der selbst wie ein Request aussieht (`Content-Length`, chunked, je klein und 304 KiB) | kein Teil des Bodys als Request gelesen; die folgende gültige Anfrage geht durch oder die Verbindung schließt |
| h2c: `PRI *` | 404 `ODR-E5005`, kein `#` im Spiel; Request-Line mit `HTTP/2.0` und `#`: 505; `Upgrade: h2c` und `websocket` mit `#`: 400 `ODR-E5006` |
| TLS-Listener: dieselbe Menge | gleiche Ergebnisse; ALPN allein `h2` scheitert, `h2` mit `http/1.1` wählt `http/1.1`; Klartext auf dem TLS-Port: 400 |
| Modi `hybrid`, `mock`, `replay` (ohne Zuordnung, unbekannter Pfad) | 400 `ODR-E5006`; ohne `#` 400 `ODR-E5003` |
| Echo und Ablage | keine Marke hinter `#` in Antwort, Datei oder Ausgabe; der Span trägt Methode, Status 400 und Modus |
| Gegenprobe | `%23` geht unverändert an den Upstream; die Marken ohne rohes `#` findet die Suche in der Datenbank |

## Eigene Mutationen

| Nr. | Mutation an `server.go` | Ergebnis |
|---|---|---|
| X1 | Target nach `os.Stderr` | grün (F-1) |
| X2 | Target nach `log.Default()` | grün (F-1) |
| X3 | HTTP/1.0 ausgenommen | grün (F-4) |
| X4 | TLS ausgenommen | grün (F-4) |
| X5 | `mock` und `hybrid` ausgenommen | grün (benanntes Negativ) |
| X6 | zusätzlich `\|` abgewiesen | rot: `TestAnfragePfadKlassen`, `TestAnfrageQueryKlassen` |
| X7 | Prüfung allein bei Targets unter 65000 Bytes | grün (innerhalb der benannten Prüfgrenze) |
| X8 | Requests mit `Upgrade` ausgenommen | grün (F-4) |

## Angepasste Bestandstests

Keine Lockerung gefunden. In `klassen_test.go` wechselt allein `#` in die Ausnahmen; die Zahlen sinken um genau ein Byte (219 und 221 je Stellung), und die Gegenseite führt `TestAnfrageRaute` samt jedem Rohbyte neben `#`. In `anfrage_test.go` steht `/a%23b` an der Stelle von `/a#b` bei unveränderter Zahl 13. Beide Klassen-Tests fangen weiter eine zu weite Abweisung (X6).

## Bewertung des offenen Punkts 5 (§6)

- Keine neue Fähigkeit und kein Rückschritt: die 404 `ODR-E5005`, ein Weg, den der Slice nicht ändert, hält dieselben Verbindungen offen; ein `ReadTimeout` gibt es nach `SPEC-136` Nr. 11 nicht.
- Die 400 kommt in jeder gemessenen Zelle sofort an. Bei angekündigten 1000000 Bytes schließt der Server sofort.
- Mit fünf so gehaltenen Verbindungen endet der Prozess auf `SIGTERM` nach 31 ms.
- Der allgemeine Fall steht in `SPEC-136` Nr. 4 h und in *Ungeprüft* („Eine Verbindung, deren Request den Body nicht vollständig gesendet hat …“). Offen ist allein, ob der Satz zur 503 die Abweisung mitnennt; am Code folgt daraus nichts. Die Beschreibung im Plan ist nach F-2 zu eng.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/adapters/driving/httpodata` (Produktcode: Lage der Prüfung, Fehlerobjekt, Span, Zähler, Kommentare, Schichten, keine Unterdrückung) | geprüft, ohne Befund |
| `src/adapters/driving/httpodata` (Tests `raute_test.go`, `klassen_test.go`, `anfrage_test.go`) | geprüft, ohne Befund außer F-4 |
| `tests/integration/raute_test.go` | geprüft, ohne Befund außer F-1 |
| `spec/spezifikation.md` (nachgezogene *Stand*-Sätze, `SPEC-067`, `SPEC-121`, `SPEC-135`, `SPEC-294`; Suche nach „nicht geliefert“ zu Nr. 4 j) | geprüft, ohne Befund außer F-3 |
| `docs/user/benutzerhandbuch.md` (zwei Zeilen zu `ODR-E5006`, Kopf) | geprüft, ohne Befund |
| `docs/plan/planning` (Plan des Slice, Größenmarke, Sendung im Nehmer) | geprüft, ohne Befund außer F-2 und F-5 |
| `src/hexagon`, `src/bootstrap`, `tests/e2e`, Gate-Kette | im Diff unberührt, wie §1 und §4 sagen |
| Commit-Messages (`LH-*`, keine Struktur-Kennung) | geprüft, ohne Befund |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 1 |
| LOW | 1 |
| INFO | 3 |

**Finding-Klassen dieses Laufs:** Zusage über eine Senke ohne Fänger für einen Schreibweg · Messung in der Übergabe gilt nur unter der Hilfe des Tests · Zusammenfassung ohne Hinweis auf die neue Ausnahme · Achse ohne Fänger, vom Code nicht unterschieden · Messwert allein als Obergrenze genannt

## Verdikt

**Merge-blockierend:** ja, allein wegen F-1 (MEDIUM). Das Verhalten des Binary ist ohne Befund: auf keinem geprüften Weg erreicht ein rohes `#` im Request-Target den Dienst, den Upstream, die Ablage oder eine Ausgabe.

**Übergabe:** Findings gehen an den Implementer; die Finding-Klassen gehen in die Closure-Notiz des Slice (§7). Der Report ersetzt keine Verifikation.
