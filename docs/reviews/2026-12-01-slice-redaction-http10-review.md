# Review-Report: slice-redaction-http10 — 2026-12-01

**Review-Art:** Code — gegen Plan, `SPEC-121` Nr. 5 und Hard Rules (Maintainability). Nicht gegen die DoD.

**Gegenstand:** `git diff 69f15963..17853f6e` (Zweig `slice-redaction-http10`, 14 Dateien).

**Skill:** `.harness/skills/reviewer.md` @ `17853f6e` · <!-- d-check:ignore (Skill-Pfad dieses Repos, als Stand des Laufs zitiert) -->
**Modell:** claude-sonnet-5-5 · **Datum:** 2026-12-01

**Eingangs-Kontext:**

- Plan `slice-redaction-http10`
- `spec/spezifikation.md`: `SPEC-121` Nr. 5, `SPEC-120` Nr. 5, `SPEC-136` Nr. 4 k und *Ungeprüft*
- Befund V1-1: `2026-12-01-redaction-v1-nachpruefung-verifikation`
- `LH-QA-04`, `LH-FA-14`, `LH-RB-04`; keine ADR
- `AGENTS.md` §3

---

## Verdikt zum Produktverhalten

**In keinem gefahrenen Fall steht der Body einer Nachricht unter HTTP/1.1 im Datenverzeichnis, und eine Änderung der Weiterleitung gegenüber dem Stand `69f15963` ist nicht gesehen** (Umfang des Vergleichs: Abschnitt *Probe*). Die Befunde unten betreffen Fänger, Wortlaut und Handbuch, nicht das Verhalten des Codes.

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Alle Anfragen unter `HTTP/1.0` der Tests tragen `Connection: close`; die Mutation, die `UnterHTTP11` allein bei geschlossener Verbindung setzt (R1), bleibt grün. Eine Anfrage `HTTP/1.0` mit `Connection: keep-alive` stünde dann mit ihrem Body in `DATA_DIR`, und die Zelle *`Connection: keep-alive` × Anfrage* des Rasters hat keinen Fänger. | `AGENTS.md` §3.15, §3.16; `LH-QA-04` | `tests/integration/protokollversion_test.go` · `"Host: h", "Connection: close"}, weitere...)` und `src/adapters/driving/httpodata/protokollversion_test.go` · `"Host: h", "Connection: close"}, f.zeilen...)` | ja — `make test` mit Mutation R1 bleibt grün | Fänger führt nur eine Form der Eingabe |
| F-2 | MEDIUM | Das Paar *Version unter 1.1 und `Content-Encoding`* führt allein `br` (und `gzip` unter einem Namen mit Leerzeichen); beide Werte führen auch ohne die Regel zum Verwerfen. Hebt ein `Content-Encoding: gzip` die Regel im Dienst (R2) oder im Upstream-Client (R3) auf, bleibt alles grün, obwohl `SPEC-121` Nr. 5 sagt, die Version allein entscheide und kein Header ändere daran etwas. | `AGENTS.md` §3.15, §3.16; Skill, *Paar von Ursachen ohne Fänger* | `src/hexagon/services/record/protokollversion_test.go` · `{"mit Content-Encoding br", map[string][]string{` und Plan, Zusatztabelle *Zwei Anlässe* · `§3 Zeile 12` | ja — `make test` mit Mutation R2 oder R3 bleibt grün | Paar von Ursachen ohne Fänger |
| F-3 | LOW | Zu §6 Nr. 9 gemessen: nicht allein `gzip`, auch `identity`, zwei Zeilen und der leere Wert ergeben bei `HTTP/0.0` 502 `ODR-E4001`, an beiden Ständen gleich, ohne gespeicherten Body. Das Raster nennt für diese Zellen *P* samt *unverändert weitergeleitet*, `SPEC-121` Nr. 5 *Reichweite* nennt für `0.0` allein `chunked`; der Wortlaut trägt das Verhalten nicht. Kein Datenschutz-Mangel, kein Code hängt daran; der Punkt steht mit Ausgang *offen* beim Architect. | `AGENTS.md` §3.12, §3.16 | `spec/spezifikation.md` · `(bei `HTTP/0.0` wendet die Bibliothek `chunked` an; verworfen wird auch dort, eine Ausnahme gibt es nicht)` | nein — kein Gate liest den Wortlaut | Raster-Zelle trägt die Entscheidung nicht |
| F-4 | LOW | Der zweite Punkt der Folgen ist nicht auf das Aufzeichnen eingeschränkt: sendet der Client mit `HTTP/1.0`, werde kein Austausch mit Body abgespielt. Replay liest die Version nicht; ein mit `HTTP/1.1` aufgezeichneter Austausch wird auch einem `HTTP/1.0`-Client abgespielt (aus dem Code gelesen, nicht gemessen). | `LH-RB-04`; Maintainability | `docs/user/benutzerhandbuch.md` · `Sendet dein Client oder ein Reverse-Proxy vor dem Dienst mit `HTTP/1.0`, wird kein Austausch abgespielt` | nein — `make handbuch-check` prüft den Satz nicht | Handbuch-Aussage breiter als das Verhalten |
| F-5 | INFO | Die Achsen Methode und Status sind schmal: `UnterHTTP11` der Anfrage allein bei `POST` (R4) und der Antwort allein bei Status 200 (R5) bleiben grün. Der Code unterscheidet beides nicht; Status 500 führt allein der Test mit dem Fake. | `AGENTS.md` §3.15 | `src/hexagon/services/record/protokollversion_test.go` · `a := anfrage("POST", "/a/x")` | ja — `make test` mit R4 oder R5 | Achse im Fänger nicht geführt |
| F-6 | INFO | Zur Suche ohne Entpacken (Abweichung zu Zeile 1): tragfähig. Die eigene Suche mit Entpacken fand mit der Regel nichts; am Vergleichsstand liegen alle 17 Funde in Blob-Dateien, und die Ablage packt sie nicht. Die Folge „eine Ablage, die packt, macht die Kontrollen rot“ gilt für `TestProtokollversionAusgabe` nicht: dessen Kontrollen sind allein Header-Werte, keine Bodies. | Maintainability | `tests/integration/protokollversion_test.go` · `// Kontrolle: die Header beider Richtungen sind gespeichert, die Bodies nicht.` | nein | Kontrolle trifft nicht die gesuchte Ablage |
| F-7 | INFO | `HTTP/1.0` mit `Transfer-Encoding` ohne `Content-Length` und mit `Connection: keep-alive`: der Client erhält nach der Antwort zusätzlich `400 Bad Request`, weil die Rahmen als nächste Anfrage gelesen werden (an beiden Ständen gleich). `SPEC-136` *Ungeprüft* nennt das Weiterlesen, das Handbuch nicht. | `LH-RB-04` | `docs/user/benutzerhandbuch.md` · `Sendet ein Client mit `HTTP/1.0` ein `Transfer-Encoding` ohne `Content-Length`, liest der Dienst keinen Body` | nein | Folge im Betrieb nicht im Handbuch |

## Probe am gebauten Binary

Eigener roher TCP-Upstream und TCP-Client, `go build -trimpath` im Container aus `odata-recorder:deps` (ohne Netz, ohne Mount, 4 GiB, 4 CPU), nicht über `make build`; `record`; Stand `17853f6e` und Vergleich `69f15963`. Zwei Konfigurationen: beides Klartext, und TLS zum Upstream samt TLS am Daten-Listener. Gesucht in jeder Datei unter `DATA_DIR`, roh und nach Entpacken von `gzip`- und `zlib`-Strömen.

| Gegenstand | Ergebnis mit der Regel |
|---|---|
| Antworten: `1.0` mit `chunked` (bis Verbindungsende, mit Länge, `keep-alive`), JSON, `$count`, Status 500, gepackt als `Transfer-Encoding: gzip`, `0.9`, `0.0` | kein Fund |
| Mehrere Nachrichten je Upstream-Verbindung (`1.0`, `1.0`, `1.1`, `1.0` auf derselben Verbindung) | je Nachricht richtig: `1.0` verworfen, `1.1` gespeichert |
| Zwischenantworten: `100`, zweimal `100`, `103` in `1.1` vor `1.0`; `100` in `1.0` vor `1.1` | die Version der Endantwort entscheidet |
| Anfragen: `1.0` mit `Content-Length`, mit und ohne `chunked`, `keep-alive`, `Expect: 100-continue`, Folge `1.0`, `1.1`, `1.0` und Pipeline auf einer Verbindung | kein Fund, Upstream erhält die Bytes wie gesendet |
| Kontrollen: `1.1`, `1.2` (Antwort und Anfrage, auch `chunked` mit `Expect`) | entrahmt gespeichert, die Suche findet |
| Vergleich `69f15963` | 17 Funde je Konfiguration, alle in Blob-Dateien. Status und Body an Client und Upstream wie mit der Regel, verglichen in der auf 70 Zeichen gekürzten Anzeige; Header nicht verglichen |
| Fehlerausgabe | 23 Meldungen `ODR-E2401`, alle mit `encoding`; keine Marke in der Ausgabe |

Ein ALPN-Angebot `h2` hat der Daten-Listener mit `HTTP/1.1` beantwortet; HTTP/2 ist damit nicht gefahren.

## Eigene Mutationen

Je Mutation eine Ersetzung in einer Kopie, dann `go test -count=1` über `services/record` (mit `capture`), `httpupstream`, `httpodata` und `tests/integration`; Nullprobe grün. Ein Lauf je Mutation.

| Mutation | Ergebnis |
|---|---|
| R1 `httpodata`: `UnterHTTP11` zusätzlich an `r.Close` | grün (F-1) |
| R2 Dienst: `Content-Encoding` mit dem Wert `gzip` hebt die Regel auf | grün (F-2) |
| R3 `httpupstream`: `UnterHTTP11` allein ohne `Content-Encoding` | grün (F-2) |
| R4 Dienst: Anfrage-Regel allein bei `POST` | grün (F-5) |
| R5 `httpupstream`: allein bei Status 200 | grün (F-5) |

Alle fünf sind Lücken. Die Mutationen aus dem Beleg des Implementers sind nicht wiederholt, die Zeilen der Tabelle in §3 also nicht je mit eigener Mutation aufgelöst.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/hexagon/services/record` (Produktcode) | geprüft, ohne Befund: beide Aufrufe von `Tee` gehen über `codierungVon`, ein weiterer Weg zur Ablage eines Bodys aus dem Netz ist in `record` nicht gesehen |
| `src/adapters/driven/httpupstream`, `src/adapters/driving/httpodata` (Produktcode) | geprüft, ohne Befund |
| `src/hexagon/services/hybrid` (gelesen, nicht geändert) | geprüft, ohne Befund: der Upstream-Fallback reicht die Antwort durch und ruft keine Ablage; am Binary nicht gemessen |
| `src/hexagon/ports` | geprüft, ohne Befund: je ein `bool`, kein Typ einer HTTP-Bibliothek |
| Quelltext `net/http/transfer.go` im gepinnten Image | geprüft, ohne Befund: ab 1.1 (und bei `0.0`) wird `chunked` angewandt oder ein anderer Wert abgewiesen; eine zweite Stelle, die eine Angabe zum Body ungenutzt entfernt, ist nicht gesehen |
| Kommentare im Diff | geprüft, ohne Befund |
| `docs/user/benutzerhandbuch.md` | F-4, F-7; an den übrigen Aussagen zu den Folgen ist kein Widerspruch zu Vertrag, Probe und Prozess-Tests gesehen |
| `spec/spezifikation.md` | F-3; Widerspruch zum Lastenheft nicht gesehen |
| Plan | F-2, F-3; die Abweichungen *Wiederholung* (durch die Probe gedeckt) und *Entpacken* (F-6) sind benannt |

## Nicht geprüft

`replay`, `mock`, `hybrid` und der Import am Binary (Prozess-Tests gelesen, grün in der Nullprobe), HTTP/2, `make gates`, `make test-race`, `make test-security`, `make gegenproben`.

## Zum Lauf

- Die schweren Läufe warteten rund 20 Minuten auf die Sperre, die ein anderer Lauf hielt; der Zeitrahmen ist überschritten.
- Ein erster Mutationslauf ist verworfen: eine Zeitgrenze beendete den Halter der Sperre, mein eigener Container lief danach wenige Minuten ohne Sperre weiter, bis ich ihn entfernt habe. Die Ergebnisse oben stammen aus dem Wiederholungslauf unter der Sperre.
- Die Berechtigungsschicht hat zwei meiner Kommandos abgelehnt (`sed -i` auf ein Skript im Scratchpad, eine Prozess-Suche nach Muster). Beide sind nicht umgangen: das Skript ist mit dem Schreibwerkzeug neu angelegt, gewartet wurde auf den eigenen Container.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 2 |
| LOW | 2 |
| INFO | 3 |

**Finding-Klassen dieses Laufs:** Fänger führt nur eine Form der Eingabe · Paar von Ursachen ohne Fänger · Raster-Zelle trägt die Entscheidung nicht · Handbuch-Aussage breiter als das Verhalten · Achse im Fänger nicht geführt · Kontrolle trifft nicht die gesuchte Ablage · Folge im Betrieb nicht im Handbuch

## Verdikt

**Merge-blockierend:** ja, wegen F-1 und F-2 (MEDIUM, Fänger-Lücken). Das Verhalten des Codes selbst ist ohne Befund; die Härtung wirkt an jedem gefahrenen Weg.

**Übergabe:** F-1, F-2 und F-4 bis F-7 an den Implementer, F-3 an den Architect. Der Report ersetzt keine Verifikation.
