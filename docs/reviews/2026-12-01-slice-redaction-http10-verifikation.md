# Verifikation: slice-redaction-http10 — 2026-12-01

**Art:** Verifikation gegen DoD und Plan (Modul 8 und 11), einmalig; Release-Bedingung vor `Accepted`. Kein Code-Review.

**Gegenstand:** Zweig `slice-redaction-http10` @ `c883d27e` (enthält `main` `8be23490`); Vergleichsstand `8be23490`. Die Quellbäume beider Stände unter `src/` und `tests/` unterscheiden sich allein um die 11 Dateien des Slice.

**Modell:** claude-sonnet-5-5 · **Datum:** 2026-12-01

---

## Verdikt

**Das Produktverhalten erfüllt die Zusage.** In keinem gefahrenen Fall von `record` und `hybrid` steht ein Body unter HTTP/1.1 aus einer Aufzeichnung oder aus einer Upstream-Antwort unter `DATA_DIR` oder in der Ausgabe; die Weiterleitung ist gegenüber dem Vergleichsstand byte-gleich. **Ein Weg, auf dem ein Body unter 1.1 gespeichert wird, besteht und ist gewollt:** was ein Client im Mock schreibt, auch über `hybrid` (V-4). V1-1 ist geschlossen.

Offen sind Lücken in Fängern (V-1 LOW, V-2 und V-3 INFO) und die Closure-Punkte des Planners. Kein HIGH, kein MEDIUM.

## DoD

| Punkt | Ergebnis |
|---|---|
| Redaction (`LH-FA-14`, `LH-QA-04`) | **erfüllt**, am Binary gemessen; Fänger je Zeile vorhanden, Lücke V-1 an der Weiterleitung der Kopfzeilen |
| Handbuch und Stand (`LH-RB-04`) | **erfüllt**: Absatz `HTTP unter 1.1` mit den Folgen, Verweis aus `Gepackt ohne Kopfzeile`, Tabellenzeile *Protokollversion*; *Stand*-Sätze in `SPEC-120` Nr. 5, `SPEC-121` Kopf und Nr. 5, `SPEC-136` Nr. 4 k und die Änderungs-Tabelle nachgezogen; `make handbuch-check` grün (*Sensoren*) |
| Vertrag vor dem ersten Code-Commit | **erfüllt**: `71add0e7` vor `d90603f8`; die offenen Entscheidungen 1 bis 6 tragen einen Ausgang |
| Größenmarke vor dem Code | **erfüllt**: Block ab `69f15963`, vor `d90603f8`; gemessen 1229 Zeilen (`git diff --numstat 71add0e7..c883d27e` über die Pfade des Blocks) unter der Marke 1900 |
| `make gates` | **grün**, selbst gefahren (*Sensoren*); das Häkchen im Plan ist noch nicht gesetzt |
| Review | liegt vor (`2026-12-01-slice-redaction-http10-review`); F-1 bis F-7 unten |
| Verifikation am gebauten Binary | dieser Report |
| Closure-Notiz, Beleg-Stand, Register, Risiken-Ausgänge, Paarungen | **offen** (Planner); die vier Risiken in §6 des Plans tragen noch keinen Ausgang |

## Tabelle Zusage · Fänger gegen `SPEC-121` Nr. 5 und Verhalten

*Fänger*: der Test steht im Code, führt, was die Zeile nennt (gelesen), und läuft grün. *Verhalten*: Messung am Binary (*Probe*).

| Zeile | Fänger | Verhalten | Eigene Mutation |
|---|---|---|---|
| 1 | `TestProtokollversionAntwort` (Prozess, Kontrolle als `1.1`); sucht roh, ohne Entpacken (in §3 benannt) | bestätigt | keine eigene an dieser Zeile allein |
| 2 | 14 Antworten im Prozess, 74 Sätze im Dienst, Schleifen beider Adapter; Prüfgrenze benannt | bestätigt, auch `0.0` | V1, R2, R3, Kette `deflate,gzip` rot |
| 3 | `versionJederBody` | bestätigt | V7, V8, V9 rot |
| 4 | `TestProtokollversionDerAntwort`, `…DerAntwortMitKopfzeilen` | bestätigt | V1, V3, V4, R5 rot; V2 grün |
| 5 | `TestProtokollversionDerAnfrage`, `…MitKopfzeilen` | bestätigt | R1, V6 rot; V5 grün |
| 6 | Kontrollen in Prozess und Dienst | bestätigt (36 von 36) | V4, V6 rot |
| 7 | `versionOhneAufnahme` | nicht eigens gemessen | keine |
| 8 | `TestProtokollversionAnfrage`, `versionAnfrageMitBody` | bestätigt | R1, R4, „nicht bei `PUT`“ rot |
| 9 | `versionRichtungen` | bestätigt (je Richtung ein Eintrag) | keine |
| 10 | `versionWeiterleitung`, Vergleiche im Prozess | bestätigt, byte-gleich | V12, V14 rot; V11, V13 grün (V-1) |
| 11 | `TestProtokollversionAntwort`, `…Anfrage`, `…Import` | `ODR-E5008` im Replay-Fallback gemessen; `ODR-E5001` und `ODR-E6004` allein durch die Tests | V3 rot (`…Import`) |
| 12 | `versionProtokoll`, `TestProtokollversionAusgabe` | bestätigt: `encoding`, keine Marke in der Ausgabe | keine |
| 13 | akzeptiertes Negativ mit Grund, Folge und Maß | bestätigt: kein Body gespeichert | gilt nicht |
| 14 | akzeptiertes Negativ; Messung nach §5 | `hybrid` gemessen | gilt nicht |

Wortlaut von `SPEC-121` Nr. 5 und Verhalten widersprechen sich in keinem gemessenen Punkt.

## Probe am gebauten Binary

Beide Stände mit `go build -trimpath -buildvcs=false` im Container aus `odata-recorder:deps` (nicht über `make build`), ohne Netz, ohne Mount, 4 GiB, 4 CPU. Eigener roher TCP-Upstream und TCP-Client. Gesucht in jeder Datei unter `DATA_DIR`, roh und nach Entpacken von `gzip`- und `zlib`-Strömen, bei laufendem Dienst und nach dem Stopp. Jede Marke ist in zwei Hälften zerteilt, die bei `chunked` in verschiedenen Rahmen stehen.

### `record`

Antworten: Versionen `1.0`, `0.9`, `0.0` mal 18 Formen (`chunked` mit und ohne Länge, nur Länge, bis Verbindungsende, `Transfer-Encoding` als `gzip`, `identity`, unbekannt, leer, zwei Zeilen, `gzip, chunked`, Kleinschreibung mit `keep-alive`, Name mit Leerzeichen, Trailer, `Content-Encoding` `gzip`, `deflate`, `identity`) mal JSON, `$value`, `$count`, `$metadata`; dazu Status 201, 302, 401, 404, 500, Zwischenantworten der anderen Version, Client selbst unter `1.0`. Anfragen: `1.0` mit sechs Methoden (Länge, `chunked` mit Länge), weitere Typen, `keep-alive`, Packungen, `Expect`, Abbruch, Upstream ohne Antwort, `0.9`, `0.0`, `chunked` ohne Länge, Pipeline `1.0`, `1.1`, `1.0` auf einer Verbindung. Kontrollen ab 1.1 (`1.1`, `1.2`, `2.0` in der Statuszeile).

| Messung | Vergleichsstand `8be23490` | Stand `c883d27e` |
|---|---|---|
| Marken unter 1.1 unter `DATA_DIR` (von 258) | 124 (Antworten 110, Anfragen 12, Pipeline 2) | **0** |
| Kontrollen gefunden (von 36) | 36 | 36 |
| Marken in der Dienstausgabe | 0 | 0 |
| `ODR-E2401` mit `grund` `encoding` | 12 Antworten | 200 Antworten, 30 Anfragen |

Die 200 und 30 sind nach Auszählung jede Antwort und jede Anfrage mit Body unter 1.1, die eine Aufnahme hatte. **Weiterleitung:** 292 Antworten an den Client und 35 Anfragen am Upstream, ganze Bytes (Statuszeile, Kopf, Body), zwischen den Ständen **ohne Abweichung**; entfernt sind vor dem Vergleich allein `Date` und der Wert von `X-Correlation-Id`.

Bei `0.0` sind die Formen mit anderem `Transfer-Encoding` als genau einer Zeile `chunked`, auch der unbekannte Wert, 502, an beiden Ständen (`SPEC-121` Nr. 5, *Reichweite*, damit auch für den unbekannten Wert am Binary gemessen).

### `hybrid` (Plan §5)

Aufnahme mit `$metadata` und `Links` ab 1.1, Import, Workspace, dazu ein unter `1.0` aufgenommener Austausch; dann `hybrid` mit Upstream-Fallback.

| Messung | Ergebnis, beide Stände |
|---|---|
| Upstream-Fallback: `1.0`, `0.9`, `0.0`, `1.1` mal 18 Formen mal Client `1.0` und `1.1`; ändernde Anfragen mit Body | 132 von 156 mit `X-Recorder-Fallback: upstream`, 24 sind 502 (Formen, die die Bibliothek abweist) |
| Marken aus Upstream-Antworten und Fallback-Anfragen unter `DATA_DIR` (von 169) | 0 |
| Weiterleitung zwischen den Ständen | 156 Antworten und 12 Anfragen ohne Abweichung |
| Replay-Fallback auf den unter `1.0` aufgenommenen Austausch | `ODR-E5008`, keine Marke in der Antwort |
| `POST` unter `1.0`, den der Mock selbst beantwortet | 201, der Wert steht unter `DATA_DIR` (V-4); zugleich Kontrolle, dass die Suche in diesem Verzeichnis findet |

### Handbuch-Fälle

`HTTP/1.0` mit `Transfer-Encoding: chunked` ohne `Content-Length`, Stand: mit `keep-alive` und Rahmen folgt auf die Antwort `400 Bad Request` und der Dienst schließt; mit `keep-alive` ohne Rahmen bleibt die Verbindung offen; ohne `Connection` schließt er. Gemessen in `record` und `replay`, deckt sich mit dem Handbuch.

## Review F-1 bis F-7

| Befund | Stand | Beleg |
|---|---|---|
| F-1 (MEDIUM) | **geschlossen** | Mutation R1 rot (`TestProtokollversionAnfrage`, `TestProtokollversionDerAnfrageMitKopfzeilen`) |
| F-2 (MEDIUM) | **geschlossen** | R2 rot (`TestProtokollversion`), R3 rot (`…DerAntwortMitKopfzeilen`), eigene Kette `deflate,gzip` rot |
| F-3 (LOW) | **geschlossen** | `28f5e688`: Wortlaut und Raster nennen den Fehler bei `0.0`; am Binary bestätigt |
| F-4 (LOW) | **geschlossen** | Handbuch schränkt die Folge auf das Aufzeichnen ein; Replay an `1.0` führt `TestProtokollversionAnfrage` |
| F-5 (INFO) | **geschlossen** | R4, R5 rot; eigene Mutation „nicht bei `PUT`“ rot |
| F-6 (INFO) | **geschlossen** | Plan §3, *Abweichungen*, nennt die Grenze der Kontrollen |
| F-7 (INFO) | **geschlossen** | Handbuch nennt das zusätzliche `400`; oben gemessen |

## Eigene Mutationen

Wegwerfkopie im Container, je eine Ersetzung, `go test -count=1` über `services/record` (mit `capture`), `httpupstream`, `httpodata`, `tests/integration`; Nullprobe grün; ein Lauf je Mutation. R1 bis R5 und die zwei weiteren aus der Tabelle darüber liefen mit `-run Protokollversion`.

| Nr. | Mutation | Ergebnis |
|---|---|---|
| V1 | Upstream-Client: Feld allein bei offener Verbindung | rot |
| V2 | Upstream-Client: nicht bei `Content-Length: 0` | grün (V-2) |
| V3 | Upstream-Client: nicht bei `application/xml` | rot |
| V4 | Upstream-Client: auch bei `1.1` mit `close` | rot |
| V5 | Daten-Listener: nicht bei `text/plain` | grün (V-3) |
| V6 | Daten-Listener: auch bei `1.1` mit `close` | rot |
| V7 | Dienst: Antwort nicht bei `$metadata` | rot |
| V8 | Dienst: Antwort nicht bei `$count` | rot |
| V9 | Dienst: Antwort allein unter Status 500 | rot |
| V10 | Dienst: Anfrage nicht bei `application/xml` | grün (V-3) |
| V11 | unter 1.1 `Content-Encoding` zum Upstream entfernt | grün (V-1) |
| V12 | unter 1.1 Länge zum Upstream unbekannt | rot |
| V13 | unter 1.1 `Content-Encoding` zum Client entfernt | grün (V-1) |
| V14 | unter 1.1 ein Header zum Client dazu | rot |

## Befunde

| ID | Kategorie | Befund | Folge |
|---|---|---|---|
| V-1 | LOW | Zeile 10 der Tabelle (*Status, Header und Body zum Client*) und `SPEC-121` Nr. 5 (*unverändert, in beiden Richtungen*): `versionWeiterleitung` führt als Kopfzeilen allein `Content-Type` und im Antwortkopf `X-Frei`. Entfernt der Dienst unter 1.1 `Content-Encoding` zum Client (V13) oder zum Upstream (V11), bleibt alles grün. | Ein späterer Eingriff dieser Art gäbe gepackte Bytes ohne ihre Kopfzeile weiter. Der Stand tut das nicht (Byte-Vergleich oben). Abhilfe: `Content-Encoding` in die Fixture beider Richtungen. |
| V-2 | INFO | Der Wert am Upstream-Client hat keinen Fall mit `Content-Length: 0` (V2). Zeile 3 führt den leeren Body allein im Dienst mit dem Fake. | Der leere Body stünde als `absent` statt `discarded`; kein Byte wird gespeichert. |
| V-3 | INFO | Unter 1.1 führt keine Anfrage der Tests einen anderen Typ als JSON oder `application/octet-stream` (V5, V10). | Allein der Grund im Protokoll wechselte (`typ` statt `encoding`): andere Typen speichert die Anfrage-Richtung auch ohne die Regel nicht (Code gelesen: kein Text- und XML-Weg für Anfragen). |
| V-4 | INFO | Ein Body unter 1.1 wird gespeichert, wenn der Client ihn im Mock schreibt, auch über `hybrid`. Das Handbuch sagt für `mock` und `hybrid`, dass Geschriebenes unverändert gespeichert wird; `SPEC-121` Nr. 5 nennt im Satz zur Reichweite der Regel allein `mock`. Am Vergleichsstand gleich; keine Aufzeichnung. | Bei der Entscheidung über `Accepted` bewusst halten; der Wortlaut könnte `hybrid` mitnennen (Architect). |
| V-5 | INFO | `main` ist seit `8be23490` um Planungs-Commits weiter (`cf0b5859`). | Vor dem Merge `main` erneut hereinholen; geprüft ist `c883d27e`. |

## `LH-QA-04` und `LH-FA-14`

**V1-1 ist geschlossen**, am gebauten Binary für `record` und `hybrid` belegt. Für die Klasse *Protokollversion unter 1.1* ist keine weitere Klartext-Form gefunden. Damit steht der Beleg beider Anforderungen wieder, **mit den bekannten Grenzen**: Out-of-Scope-Liste von `LH-FA-14` (Lastenheft 0.18.0), im Mock oder Hybrid Geschriebenes bleibt unverändert, vorhandene Datenverzeichnisse behalten den Klartext. Ein neues Audit aller Formen ist diese Verifikation nicht; geprüft ist die eine Klasse. Der Beleg-Stand zur Erstabnahme führt noch *nicht erfüllt* und ist mit der Closure nachzuziehen (Planner).

**Für den User unverändert:** die Regel verwirft auch protokollgerechte `HTTP/1.0`-Nachrichten; eine eigene Antwort des Users dazu liegt laut Plan (§6, 8) nicht vor. Der Lasttest `abnahme` nach dem Merge ist eine Bedingung von M7 und nicht gefahren.

## Sensoren

`make gates` selbst gefahren am Stand `c883d27e`, mit `DOCKER_BUILD="docker build --progress=plain --no-cache-filter test,race"`: **Exit 0**, Gate-Stempel auf `c883d27e`. Ausgaben von Gate-Läufen des Implementers lagen mir nicht vor.

| Sensor | Ergebnis |
|---|---|
| Stufe `test`, Stufe `race` | frisch gelaufen: `pruefung test: ok`, `pruefung race: ok` |
| aus dem Cache (`CACHED`) | die `RUN`-Schritte von `deps`, `pruefung`, `build`, `lint`, `handbuch`, `katalog-bin`, `katalog`, `groessenmarke`, `zeichen` |
| `test-integration` | Stufen 1 bis 11 grün |
| `test-determinism`, `test-contract`, `test-security`, `test-image` | grün |
| `a-check`, `docs-check`, `baseline-verify`, `migration-check`, `zeichen-check` | ohne Befund |
| `handbuch-check` | grün (Stufe aus dem Cache) |
| `groessenmarke` | dieser Slice: Messung 1229 von Marke 1900 |
| `make gegenproben` | nicht gefahren (kein Gate) |

`make docs-check` und `make zeichen-check` sind nach dem Schreiben dieses Reports erneut gefahren, vor dem Commit.

## Plan gegen Code

Die in §3 und im Block aus §4 genannten Dateien sind die geänderten; keine weitere Datei unter `src/`, `tests/` oder `tools/`. `hybrid`, `replay`, `mock` und Admin sind unverändert. Keine Abweichung über die in §3 benannten hinaus. Zeile 14 (`hybrid` ohne eigenen Fall) ist mit der Messung oben für diesen Stand abgedeckt; ein Fänger entsteht dadurch nicht.

## Nicht geprüft

TLS an beiden Seiten (das Review hat es gefahren), HTTP/2 als Protokoll, mehrere Services, OData V2, `mock` aus einem Import mit verworfenen Antworten am Binary, `make gegenproben`. Die Mutationen des Implementers sind nicht einzeln wiederholt.

## Zum Lauf

Die Probe-, Mutations- und Gate-Läufe liefen unter der gemeinsamen Sperre. Ein erster Probe-Lauf brach in meinem `hybrid`-Aufbau ab (Fixture ohne `@odata.context`, `ODR-E6101`) und ist vollständig wiederholt. Ein Schreiben in den Report per Shell hat der Hook des Repos abgelehnt; es ist nicht umgangen, der Report ist mit dem Schreibwerkzeug neu geschrieben. Der Zeitrahmen ist überschritten, vor allem durch `make gates` und das Warten auf die Sperre.
