# Verifikationsbericht: Nachprüfung der Auflage V-1 (slice-redaction-restformen) — 2026-12-01

**Frage:** Bauen wir es richtig? Geprüft ist die Auflage V-1 gegen `SPEC-115` Nr. 2 (*Kopfzeilen zum Lesen des Bodys mit Leerzeichen am Ende*) und `SPEC-121` Nr. 5, mit Blick auf `LH-QA-04` und `LH-FA-14`.

**Anlass:** Die Auflage (Architect `2b7b621a`, Implementer `28e22dc3`) hatte weder Review noch Verifikation. Die Prüfung liegt vor `Accepted` des Lastenhefts.

**Gegenstand:** `main` bei `72b967d0`. Die Quellen der Auflage (`services/record`, `httpupstream`, `httpodata`, `tests/integration/kopfname_test.go`) sind seit `28e22dc3` unverändert.

**Modell:** claude-sonnet-5-5 · **Datum:** 2026-12-01

## Verdikt

**Die Auflage V-1 ist bestätigt.** In keinem gefahrenen Fall wird der Body einer Antwort mit `Content-Encoding` oder `Transfer-Encoding` unter einem Namen mit Leerzeichen am Ende gespeichert, und die Weiterleitung an den Client ist byte-gleich zum Stand ohne die Regel.

**Ein Befund neben der Auflage (V1-1, MEDIUM):** Eine Antwort `HTTP/1.0` mit `Transfer-Encoding: chunked`, ohne Leerzeichen, wird mit Chunk-Rahmen gespeichert; ein gelisteter Wert darin bleibt unerkannt. Das ist nicht der Gegenstand von V-1 und keine bestätigte Grenze. `LH-QA-04` und `LH-FA-14` sind damit für die Klasse von V-1 belegt, für diese Nachbarform nicht erfüllt.

## Sensoren und Aufbau

Alle Läufe unter der Sperre der schweren Läufe, in eigenen Containern aus dem vorhandenen Image `odata-recorder:deps` (Go 1.27.1, `go mod verify` ok), `--network none`, 4 GiB ohne Swap, 4 CPU, ohne Mount (`docker cp`). Das Binary ist darin mit `go build -trimpath` aus `src/bootstrap/main` gebaut, nicht über `make build`.

| Lauf | Ergebnis |
|---|---|
| `go test -count=1 ./src/hexagon/services/record/...` | grün |
| `go test -count=1 -run 'Kopfname\|Rahmung\|Inhaltstyp' ./tests/integration/` | grün; `TestKopfnameMitLeerzeichenAmEnde`, `TestKopfnameMitLeerzeichenBeimClient`, `TestRahmungMitLeerzeichenAmEnde` |
| Probe am Binary: eigener roher TCP-Upstream und TCP-Client; `record`, Import, `replay`, `mock`, `hybrid` | siehe unten |
| Dieselbe Probe (`record`, `replay`, `mock`, `hybrid`) an einem Binary ohne die Regel (Mutation M00) | Vergleichsstand |
| `make docs-check` | nach dem Schreiben des Reports gefahren |
| `make gates`, `make test`, `make test-race`, `make test-security`, `make gegenproben` | **nicht gefahren** |

## Probe am Binary: `record`

40 Varianten der Antwort-Kopfzeilen, 166 Fälle über JSON, `$value`, `$metadata`, `$count`, dazu Status 500 und 204. Gesucht ist in jeder Datei unter `DATA_DIR` nach dem Canary, nach den Draht-Bytes bei gepacktem und gerahmtem Body und nach einem halben Canary beim zerteilten Rahmen, auch nach Entpacken der Datei.

| Gruppe | Verhalten mit der Regel |
|---|---|
| Name mit Leerzeichen am Ende (86 Fälle ohne die 204): ein bis drei Leerzeichen; vier Schreibweisen; Werte `identity`, `gzip`, `chunked`, unbekannt, leer; beide Namen; neben der Zeile ohne Leerzeichen; doppelt; `Connection` nennt den Namen; nacktes LF; `HTTP/1.0`; echtes `chunked` daneben; gepackter und zerteilt gerahmter Body; leerer Body; Wert mit Fortsetzungszeile | alle `failed`, Antwort-Body `discarded`, **kein Fund** in `DATA_DIR` |
| 204 mit der Kopfzeile | `complete`, `absent` |
| Tabulator am Ende (fünf Formen), VT, U+00A0, CR, NUL, FF im Namen, Name und Doppelpunkt auf zwei Zeilen | Client 502 `ODR-E4001`, Austausch `incomplete`, kein Fund |
| Kontrollen: ohne Zeile, `Content-Encoding: identity`, `X-Frei : x`, `Content Encoding`, `Content-Encodings :` | `complete`, Canary gespeichert (die Suche findet) |
| Zeile an die vorige angehängt (Fortsetzung) | gespeichert; bekannte Grenze (`LH-FA-14`, Out-of-Scope) |
| Die Zeile nur im Trailer oder in einer Zwischenantwort 102 | gespeichert; keine Kopfzeile der Antwort, der Body ist weder gepackt noch gerahmt |

- **Gegenstand der Suche:** Ohne die Regel (M00) speichert dieselbe Probe 73 von 82 Fällen mit Leerzeichen (ohne die vier mit Fortsetzungszeile); die übrigen neun sind leer oder bestehen die Prüfung ihres Typs nicht.
- **Weiterleitung:** Die Antworten an den Client (Status, Kopfzeilen ohne `Date` und `X-Correlation-Id`, Body) sind in allen 166 Fällen byte-gleich zwischen beiden Binaries. Wo der Client keine 502 erhält, ist der Body gleich dem des Upstreams nach der Rahmung, die der Upstream-Client liest. Die Kopfzeile mit Leerzeichen erreicht den Client nicht (Bestand, `SPEC-136`).
- **Anfrage-Richtung:** Sechs Formen (`Content-Encoding` und `Transfer-Encoding` mit Leerzeichen und Tabulator) beantwortet der Dienst mit 400, ohne Upstream-Anfrage und ohne Fund. Die Kontrolle ohne Zeile wird gespeichert. Die Anfrage-Richtung der Regel ist damit allein durch Unit-Tests belegt.
- **Fehlerausgabe:** 547 Zeilen aller Prozesse des ersten Laufs, kein Text `CANARY`, 88 Meldungen `ODR-E2401` (86 verworfene Fälle dieser Probe, 2 aus den Läufen zu `mock`). Die Ziffern-Canaries von `$count` sind in der Ausgabe nicht gesucht.

## `replay`, `mock`, `hybrid`

- **`replay`**, alle 166 Austausche, je mit `REPLAY_REDACTED_BODIES` `false` und `true`: Jeder verworfene Austausch ist 422 `ODR-E5008` ohne Inhalt. Ohne die Regel liefert derselbe Lauf 200 mit dem Canary.
- **`mock`:** Aufzeichnung von `$metadata` und `GET /Items` mit `Content-Encoding : identity` oder `Transfer-Encoding : chunked`, Import, Workspace: kein Canary in `DATA_DIR`, der Mock antwortet `ODR-E6003`. Ohne die Zeile steht der Canary in Blobs und Datenbank, und der Mock antwortet 200.
- **`hybrid`:** Replay-Fallback auf den verworfenen Austausch ist `ODR-E5008`. Der Upstream-Fallback reicht Antworten mit der Zeile (JSON und `$count`) an den Client durch; ihr Canary steht danach nicht in `DATA_DIR`.

## Eigene Mutationen

Je Mutation eine Änderung an `header.go` oder `ende.go` in einer Wegwerfkopie, dann Unit-Tests von `services/record` und die Prozess-Tests. **19 von 19 machen `TestInhaltstypMitLeerzeichenAmEnde` rot.** Die Prozess-Tests werden bei 9 rot.

| Mutation | Unit | Prozess |
|---|---|---|
| M00 Regel ohne Wirkung | rot | rot |
| M01 nur Leerzeichen gekürzt, M06 auch führend, M07 weiterer Leerraum | rot | grün |
| M02 nur Tabulator, M03 ohne `Transfer-Encoding`, M04 ohne `Content-Encoding`, M05 ohne Bedingung „endet auf“, M08 Schreibweise beachtet, M09 `nil` statt leerem Glied, M18 `identity` angehängt | rot | rot |
| M10 `identity`, M11 leere Liste, M12 leerer Wert ausgenommen, M13 nicht neben der Zeile ohne Leerzeichen, M14 nur ein Zeichen am Ende | rot | grün |
| M15 Antwort ohne die Regel | rot | rot |
| M16 Anfrage ohne die Regel, M17 `$metadata` ohne die Regel | rot | grün |

Die in `28e22dc3` angepassten Tests sind gegen den Diff gelesen: keine Lockerung gesehen. Die in §3 des Plans genannte Lücke (die Wiedergabe der zwei Namen führt kein Fall mehr) besteht wie beschrieben.

## Befunde

### V1-1 (MEDIUM): `HTTP/1.0` mit `Transfer-Encoding: chunked` wird mit Rahmen gespeichert

- **Gemessen:** Upstream antwortet `HTTP/1.0 200`, `Content-Type: text/plain`, `Transfer-Encoding: chunked`; der `$value` ist `https://h.example/cb?access_token=CANARY-NEBEN`, der Rahmen zerteilt den Namen. Der Client erhält die Rahmen als Inhalt, und der Blob unter `DATA_DIR` trägt sie samt Canary im Klartext.
- **Kontrollen:** Dieselbe Antwort als `HTTP/1.1` ist entrahmt, und der Canary steht nicht in `DATA_DIR`. `HTTP/1.0` mit `Transfer-Encoding : chunked` (Leerzeichen) wird nicht gespeichert (V-1 greift).
- **Ursache (aus dem Verhalten geschlossen):** `net/http` nimmt `Transfer-Encoding` bei `HTTP/1.0` aus den Kopfzeilen, ohne zu entrahmen; die Aufnahme erfährt nichts davon.
- **Einordnung:** Die bekannte Grenze des Lastenhefts setzt voraus, dass keine passende Kopfzeile es sagt (fehlt, anderer Name, Fortsetzung). Hier steht die passende Kopfzeile im Draht. `SPEC-115` *Ungeprüft* führt die Form nicht. Nicht durch `28e22dc3` entstanden: die Regel dort betrifft allein Namen mit Leerzeichen am Ende.
- **Reichweite:** Auslöser ist ein Upstream, der das Protokoll verletzt (RFC 9112 §6.1); an keinem Dienst gemessen. Gezeigt am `$value`; andere Typen sind mit dieser Form nicht gefahren.
- **Adresse:** Architect (Randform entscheiden, `AGENTS.md` §3.12) und der User, ob härten oder bekannte Grenze; Empfehlung: vor `Accepted` entscheiden, wie bei V-1.

### V1-2 (INFO): Der Tabulator-Zweig ist am Binary nicht erreichbar

Ein Name mit Tabulator ist für den Upstream-Client keine HTTP-Antwort (`SPEC-120` Nr. 5), also 502. `SPEC-115` Nr. 2 sagt für diese Form, der Body werde nicht gespeichert und unverändert weitergeleitet: Ersteres gilt, Letzteres kann am Binary nicht eintreten. Kein Sicherheitsmangel; den Zweig halten allein Unit-Tests (Mutation M01).

## Frage nach `LH-QA-04` und `LH-FA-14`

- **Klasse von V-1** (die zwei Namen mit Leerzeichen am Ende): belegt, am Binary in `record`, `replay`, `mock` und `hybrid`.
- **Weg, auf dem ein Body mit solcher Kopfzeile doch gespeichert wird oder die Weiterleitung verändert wird:** in der Probe keiner.
- **Darüber hinaus:** V1-1 ist ein gelisteter Wert im Klartext außerhalb der bestätigten Grenzen. Bis zur Entscheidung ist die Aussage, es blieben nur bekannte Grenzen, nicht vollständig.

## Nicht geprüft

TLS zum Upstream und zum Client, HTTP/2, OData-Version 2.0, `$batch`, Datenverzeichnisse aus Ständen vor der Auflage, Datenrennen, die 46 Mutationen aus dem Beleg des Implementers.

## Nebenbefund zum Lauf

Ein Hook hat zwei meiner Kommandos abgelehnt (`sed -i` auf eine Datei im Scratchpad; eine Prozess-Suche nach Muster). Beide sind nicht umgangen: die Probe bekam eine zweite Datei, gewartet wurde auf die Sperre.
