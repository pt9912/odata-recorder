# Redaction-Audit vor der Erstabnahme — 2026-11-29

**Rolle:** Architect · **Gegenstand:** `main`, Stand `cec49799` · **Anforderungen:** `LH-QA-04`, `LH-FA-14` · **Art:** Messung am gebauten Binary, nur lesend; kein Code, kein Vertrag und kein Plan geändert.

## 1. Anlass und Ergebnis

Drei Lücken der Redaction wurden nacheinander und jeweils durch Zufall gefunden: Geheimnisse in Links im Body, die Einzel-Property `/Users(1)/password` und `$batch` als JSON. Das Audit prüft die ganze Klasse: *Geheimnisart* mal *Ort* mal *Modus*.

- Logs, Spans, `audit.jsonl`, Diagnose, Coverage und Import-Report trugen in keinem Modus einen Canary-Wert.
- Die Admin-API zeigt allein den Pfad (Liste der Exchanges).
- Datenbank, Blobs und Snapshots tragen Klartext. Neben den drei bekannten Lücken trifft das komplexe Properties, weitere Header mit URLs und URLs in beliebigen Strings eines Bodys. Der Import trägt die Werte in Entities, Baseline-Snapshot und Workspace-Snapshot weiter.

Die Entscheidungslage unter `docs/plan/adr/` regelt die Redaction nicht. Die Vorschläge in Abschnitt 5 sind deshalb Änderungen der Spezifikation, keine Folge-Entscheidung.

## 2. Methode

- Das Binary aus dem genannten Stand lief in einem Container ohne Netz gegen einen eigenen Upstream auf der Loopback.
- Je Zelle ein eigener Canary-Wert (243 Werte).
- Folge: `record`, Import, Workspace, Snapshot, `replay` (mit und ohne `REPLAY_REDACTED_BODIES`), `mock`, `hybrid`, `record` bei totem Upstream.
- Gesucht wurde in allen Spalten der Datenbank, in allen Dateien unter `DATA_DIR` (Blobs ihrem Besitzer zugeordnet), in den Logs, den Antworten der Admin-Schnittstelle und den Antworten an den Client.
- Namenslisten in den Ausgangswerten, ohne eigene Einträge in `REDACT_*`.
- Die Probe ist ein Wegwerfprogramm außerhalb des Repos; sie ist kein Gate und nicht eingecheckt. Die Fall-Kennungen in Abschnitt 3 (etwa B8) bezeichnen ihre Fälle.

## 3. Matrix

G = geschwärzt, K = Klartext gespeichert, V = Body verworfen (`capture_status=failed`), N = nicht erreichbar oder nichts gespeichert.

### 3.1 Die Namenslisten sind je Art verschieden

| Name steht als | Query | JSON-Mitglied |
|---|---|---|
| `password`, `passwd`, `secret`, `refresh_token` | **K** (Q1) | G (B2) |
| `client_secret`, `access_token`, `api_key` | G | G |
| `token`, `apikey`, `key`, `sig`, `signature`, `code` | G | **K** (B2, R1) |
| Header-Namen (`authorization`, `cookie`, `set-cookie`, `x-api-key` und die übrigen der Liste) | **K** (Q1) | **K** (B2) |

### 3.2 Anfrage und Antwort außerhalb des Bodys

| Ort | Ergebnis |
|---|---|
| die 7 gelisteten Header in Anfrage und Antwort | G (H1) |
| andere Header: `Authentication`, `X-Authorization`, `X-Forwarded-Access-Token`, `SAP-Passport`, `WWW-Authenticate` und weitere | K (H2) |
| gelisteter Query-Name in `Referer`, `X-Original-URL`, `Link`, `Refresh`, `OData-EntityId`, `OData-Location` | **K** (H2) |
| `Location`, `Content-Location`: gelisteter Query-Parameter | G (H3) |
| `Location`, `Content-Location`: Benutzerangabe, Fragment `#access_token=`, Pfad und Schlüssel | **K** (H3) |
| `Location`: `?password=` und `;token=` | K (H4) |
| Query: gelisteter Name, auch mit `%5F` im Namen und in Großschreibung | G (Q2) |
| `$filter`, `$search`, Alias `@p`, `$apply`, `$filter` in `$expand`, `$skiptoken`, `pwd`, `sap-password`, Segment ohne `=`, `;token=` | K in `raw_query` (Q2) |
| Funktionsimport der Version 2 mit `?Password=` | K (Q3) |
| Pfad: Schlüssel, Funktionsparameter, Segment, Matrix-Parameter | K in `exchanges.path` und in der Admin-API (P1 bis P4) |

### 3.3 Bodies

| Ort | Ergebnis |
|---|---|
| JSON-Mitglied mit gelistetem Namen: tief, im Array, Name mit Escape, Großschreibung, `gzip`, `$expand`, Hülle `d` der Version 2, `error.innererror` | G (B1, B12, B14, R1, R2, R6b, R8) |
| gelisteter Name mit Zahl oder Objekt | V (B11, R12) |
| `PUT /Users(1)/password` mit `{"value":…}` | **K** (B3) |
| `GET /Users(1)/password` mit `{"value":…}` | **K** (R4) |
| `GET /Users(1)/secret`, komplexe Property (`{"user":…,"pw":…}`) | **K** (R5) |
| Sammlung einer Property und Funktionsergebnis (`{"value":…}`) | K (R6, R6c) |
| `/password/$value`, Antwort | G (R7) |
| `$value` als Anfrage (`PUT`) | V (B4) |
| `/token/$value`, `/Authorization/$value`, `/Products/abc/$value` | K (R7b bis R7d); kein Name der JSON-Liste |
| `/$value/` und `/%24value` | V (R7e, R7f) |
| `$batch` JSON: Header `authorization`, `cookie`, `x-api-key`, `X-CSRF-Token`, `set-cookie` im Body | **K** (B8) |
| `$batch` JSON: gelisteter Query-Name in `url` und `location`, Schlüssel in `url` | **K** (B8) |
| `$batch` JSON: gelisteter Name im inneren `body` | G (B8) |
| `$batch` `multipart/mixed`, urlencoded, XML, Atom, `text/plain`, HTML | V (B5 bis B7, B13, B15, R9, R13) |
| `@odata.context`, `nextLink`, `deltaLink`, `id`, `editLink`, `readLink`, `mediaReadLink`, `navigationLink`, `associationLink`; Version 2 `__next`, `__delta`, `uri`; Benutzerangabe darin | **K** (R2, R3) |
| JSON Patch, Name-Wert-Paare, JSON oder Formular in einem String, `NewPassword`, `pwd`, `apiKey`, `accessToken`, `password@odata.type` | K (B9, B10) |
| Alias aus `$compute`, Freitext in einer Fehlermeldung | K (R11, R8) |
| `$metadata`: Kommentar und `DefaultValue` | K (R10) |

### 3.4 Modi

| Modus | Ergebnis |
|---|---|
| `record` bei totem Upstream | Pfad und nicht gelistete Query K, Body V (D1) |
| Import, Workspace, Snapshot | Klartext der Aufnahme wandert in `entities.payload_json`, `entity_key`, Baseline- und Workspace-Snapshot (I1 bis I3); geschwärzte Felder bleiben maskiert |
| `replay` | liefert den gespeicherten Klartext aus; Antworten mit geschwärztem Body nur mit `REPLAY_REDACTED_BODIES=true` |
| `mock`, `POST` und `PUT` | auch gelistete Namen K in `entities` und Snapshot (W1, W3, W5) |
| `mock`, abgewiesene Anfragen | N; die Fehlerantworten wiederholen keinen Wert |
| `hybrid`, Schreiben im Mock | K (Y1) |
| `hybrid`, lesender Upstream-Fallback | N, nichts gespeichert (Y2) |

## 4. Bewertung

### 4.1 Was `LH-QA-04` und `LH-FA-14` nach dem Wortlaut verletzt

Maßstab ist das [Lastenheft](../../spec/lastenheft.md). Die [Spezifikation](../../spec/spezifikation.md) kann es nicht verengen. `LH-FA-14` sagt allerdings „gemäß definierten Regeln“; das trägt bei den unteren Stufen ein Gegenargument.

1. **Klar verletzt.**
   - `$batch` JSON mit `Authorization`, `Cookie` und `Set-Cookie`. Das trifft den Happy Path von `LH-FA-14` fast wörtlich. Das Gegenargument, es seien Header innerer Anfragen, trägt nach diesem Audit nicht.
   - `password` und `secret` als Einzel-Property oder komplexe Property, in Anfrage und Antwort: ein konfiguriertes Body-Feld.
2. **Verletzt, wenn „konfiguriertes Geheimnis“ den Namen meint und nicht den Ort** (Lesart des Architect).
   - Gelisteter Query-Name in Links im Body, in `url` eines `$batch` und in anderen Headern mit URL.
   - `LH-FA-14.a` sagt außerdem, Link-Annotationen seien über `REDACT_JSON_PATHS` schwärzbar. Die Form `$..name` nimmt `@odata.nextLink` nicht an. Für `__next` ginge es, ersetzte aber den ganzen Link.
3. **Zugangsdaten, nach Wortlaut aber nicht „konfiguriert“.** Benutzerangabe und Fragment in `Location` und `Content-Location`.
4. **Nach Wortlaut keine Verletzung, für den Betreiber aber überraschend.**
   - `?password=`, `?secret=`, `?refresh_token=` (nicht in der Query-Liste).
   - Ungelistete Header und Namen, Freitext, JSON Patch, Name-Wert-Paare. Der Out-of-Scope-Satz von `LH-FA-14` deckt automatische Erkennung ohne Konfiguration.

### 4.2 Was dokumentiert und akzeptiert ist

| Punkt | Stand |
|---|---|
| Vom Client in `mock` und `hybrid` geschriebene Werte | Entscheidung des fachlichen Owners vom 2026-11-27 und 2026-11-28 (`SPEC-053`, Handbuch *Schutz der Daten*) |
| Core-Dumps, Swap, Diagnose-Dumps, Body-Logging in Middleware | Entscheidung des fachlichen Owners, Pflicht des Betreibers |
| Pfad und Schlüssel | in `LH-FA-14.a` dokumentiert; **eine Entscheidung des Owners dazu wurde nicht gefunden** (Abschnitt 4.3) |
| ungelistete Query, Header und Namen, `$filter`; EDMX; `$value` mit Schlüssel als Segment; `null` und Wahrheitswert | allein in der Spezifikation (*Ungeprüft*, `SPEC-115`, `SPEC-118`) |
| Links im Body nur über `REDACT_JSON_PATHS` | dokumentiert, das genannte Mittel taugt nicht |
| `{"value":…}`, komplexe Property, `$batch` JSON, Benutzerangabe und Fragment, andere Header mit URL | weder entschieden noch akzeptiert |

### 4.3 Frage an den fachlichen Owner zum Pfad

`LH-FA-14.a` sagt: Der Pfad wird nicht redigiert, Geheimnisse im Pfad sind nicht unterstützt. Der [Beleg-Stand zur Erstabnahme](../plan/planning/beleg-erstabnahme.md) nennt das als Pflicht des Betreibers und verweist auf das Handbuch-Kapitel *Schutz der Daten*. Dieses Kapitel nennt den Pfad auf dem geprüften Stand nicht.

**Frage:** Erkennt der Owner an, dass ein Wert im Pfad oder in einem Schlüssel im Klartext gespeichert wird und in der Admin-API erscheint?

Daneben: Der Beleg-Stand sagt zu `LH-QA-04` und `LH-FA-14`, der Canary-Lauf decke nur den Modus `record`. Auch im Modus `record` fehlen die Formen aus Abschnitt 3.

## 5. Vorschlag zur Härtung

Beide Größen sind Schätzungen in Zeilen Diff samt Tests, Spezifikation und Canary, keine Marke nach `SPEC-128`.

### 5.1 Slice A, vor der Erstabnahme (empfohlen), grob 700 bis 1000 Zeilen

1. **`$batch` als JSON verwerfen.** Ein Pfad mit dem dekodierten Segment `$batch` und JSON-Typ gilt als unbekannter Typ, in beiden Richtungen.
   - Grund: `SPEC-183` führt den JSON-Batch als nicht unterstützt (der Mock antwortet 501). Ein Schritt deckt Header, `url` und Schlüssel.
   - Folge beim Abspielen: `ODR-E5001` wie bei `multipart/mixed`. Die Weiterleitung bleibt unverändert.
   - Alternative: strukturell schwärzen. Mehr Code für ein Format eines Soll-Merkmals, das nicht zur ersten Abnahme gehört.
2. **Property-Regel.** Ist ein Pfadsegment ab dem zweiten (ohne Klammer) ein gelisteter JSON-Name, gilt jedes Wurzel-Mitglied, dessen Name nicht mit `@` beginnt, als Treffer. Strings werden zum Marker; Zahl, Objekt und Array verwerfen den Body.
   - Sie muss für Record und Replay gleich gelten: `SPEC-118` verbietet heute Ziele für Request-Bodies, und `src/hexagon/services/replay/key.go` muss dasselbe Ziel übergeben, sonst laufen die Match-Keys auseinander.
   - Folge: solche Antworten brauchen `REPLAY_REDACTED_BODIES=true`, wie heute schon `$value`.
   - Die Untergrenze beim zweiten Segment verhindert, dass ein Entity-Set mit dem Namen `secret` ganz verworfen wird.
3. **Header mit URL.** Die Benutzerangabe durch den Marker ersetzen, das Fragment wie die Query behandeln, und die Menge um `Link`, `Refresh`, `OData-EntityId`, `OData-Location` und `Referer` erweitern.
   - Der Wert muss vor `>`, `"`, `;` und Leerraum enden; die heutige Regel schnitte bei `Link` das `rel=` mit ab.
   - Keine Wirkung auf die Replayfähigkeit.
4. **Query-Ausgangsliste** um `password`, `passwd`, `secret`, `refresh_token` ergänzen.
   - Folge: Anfragen, die sich allein darin unterscheiden, teilen den Match-Key (`X-Recorder-Match-Redacted`).

**Nicht empfohlen:** `token`, `code`, `key`, `sig`, `authorization` oder `cookie` in die JSON-Ausgangsliste. Das sind oft Fachfelder; ein Objekt darunter verwirft den Body, und ein geschwärzter Schlüssel bricht den Import (`ODR-E6101`). Der Betreiber ergänzt sie selbst.

### 5.2 Slice B, URLs in Strings eines Bodys, grob 700 bis 1000 Zeilen

- In jedem JSON-String den Wert hinter `?`, `&` oder `#` mit gelistetem Query-Namen und `=` ersetzen, auch bei maskierten Schrägstrichen und Zeichen in der Escape-Schreibweise, streamend mit festem Speicher. Slice A kann denselben Leser für die Header nutzen. Der falsche Satz in `LH-FA-14.a` wird berichtigt.
- Deckt `nextLink`, `deltaLink`, `id`, `__next`, `uri` und künftige Annotationen ohne Namensliste.
- Folge: Das Blättern trifft beim Abspielen, weil der Folge-Request denselben redigierten Match-Key bildet. Die Seite gilt aber als `applied` und liefert ohne `REPLAY_REDACTED_BODIES=true` `ODR-E5008`. Das ist der eigentliche Preis.
- Die Coverage solcher Ketten ist heute schon `partial` (`link_redigiert`).
- Falschtreffer in Freitext mit `?code=` sind möglich.
- Alternative: allein dokumentieren und die Grenze vom Owner anerkennen lassen. Vertretbar, wenn keiner der Zieldienste Token in Links setzt.

### 5.3 Alternative „alles nur dokumentieren“ und Empfehlung

Für Stufe 1 aus Abschnitt 4.1 nicht empfohlen: Ein Handbuchsatz heilt keine verletzte Muss-Anforderung, der Owner müsste das Lastenheft ändern.

**Empfehlung:** Slice A vor der Abnahme. Slice B ebenfalls, wenn der Zeitplan ihn trägt, sonst eine ausdrückliche Antwort des Owners mit Eintrag im Beleg-Stand.

**Für beide:** Bestehende Datenverzeichnisse behalten den Klartext (neu aufzeichnen). Anfragen mit betroffenen Werten finden alte Aufzeichnungen nicht mehr.

### 5.4 Akzeptierte Negative (Vorschlag, in `LH-FA-14.a` festzuhalten)

| Negativ | Grund |
|---|---|
| Pfad und Schlüssel | eine Schwärzung bricht Adressierung und Matching; Owner-Frage in Abschnitt 4.3 |
| `$filter`, `$search`, Alias, `$apply` | braucht Ausdrucksanalyse; `raw_query` wird auf dem Record-Pfad nicht als OData gelesen |
| JSON Patch, Name-Wert-Paare, kodierte Strings, Alias aus `$compute`, Freitext | ohne Fachwissen nicht erkennbar |
| ungelistete Header und Namen | `REDACT_*` ist das Mittel |
| EDMX | bleibt byte-gleich für Metadaten-Hash und Import |
| Schreiben in `mock` und `hybrid` | bereits entschieden |
| `$value` mit Schlüssel als Segment | steht bereits unter *Ungeprüft* |

## 6. Erweiterung des Canary-Tests

Der heutige Test (`SPEC-041`, `tests/e2e/sicherheit_canary_test.go`) prüft Namen an drei Stellen: Header, Query und JSON-Mitglied. Allen Lücken fehlte die Achse *Form und Träger*.

1. **Matrix als Daten:** gelisteter Name mal Ort, mit literaler Liste der Orte:
   - Einzel-Property, komplexe Property und `$value`, je als Anfrage und Antwort
   - `$batch` als JSON und als `multipart/mixed`
   - jede Annotation mit URL samt `__next` und `uri` der Version 2
   - jeder Header mit URL, mit Query, Benutzerangabe und Fragment
   - Hülle der Version 2, `$expand`, `gzip`, Fehler-Body
2. **Jede Zelle hat ein Soll:** *geschwärzt*, *verworfen* oder *akzeptiert Klartext* mit Grund. Auch die akzeptierten Zellen werden auf Vorhandensein geprüft, damit sich eine Grenze nicht unbemerkt ändert.
3. **Über die Listen kreuzen:** Query-Namen auch als JSON-Mitglied, Header-Namen auch als Query.
4. **Folgephasen:** nach `record` Import, Workspace und Snapshot, dann `replay`; erst danach `DATA_DIR`, Logs und Admin-Antworten durchsuchen.
5. **Regel für Neues:** Wer einen Body-Typ, ein Pfadziel oder einen Header mit URL einführt, ergänzt eine Zeile (bei `SPEC-041` Nr. 4). Die Literalzahlen der Zellen ändern sich mit.

## 7. Nicht geprüft

- Dienst mit `SERVICE_ODATA_VERSION=2.0` samt Import der Version 2; die Formen der Version 2 liefen allein über einen Dienst der Version 4.0 durch denselben Redaktor.
- Schreibender Upstream-Fallback (die Anfrage der Probe endete im Mock mit `ODR-E6008`) und Replay-Fallback in `hybrid`.
- Antwort-Trailer, TLS, mehrere Services.
- Reste gelöschter oder überschriebener Zeilen in freien Seiten der Datenbank.
- Werte in `X-Recorder-*`-Headern.
- Jede Zelle ist einmal gemessen, ohne Mutation und ohne Nebenläufigkeit.

## 8. Übergabe

Die Punkte aus Abschnitt 4.1, Stufe 1 bis 3, und die Frage aus Abschnitt 4.3 sind offen und brauchen nach `AGENTS.md` §3.13 eine Adresse in §6 eines Slice-Plans oder in den [offenen Entscheidungen](../plan/planning/README.md#frühere-liste-offener-entscheidungen). Dieses Audit trägt dort nichts ein; Adresse ist der Planner.
