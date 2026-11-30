# Verifikationsbericht: slice-redaction-header-query (Redaction in Header-Werten mit URL und in den neuen Query-Namen) — 2026-11-30

**Frage:** Ist gebaut, was Plan und DoD zusagen? Einmaliger Lauf, nichts repariert.

**Gegenstand:** `git diff da9e2b6b..0ec906e6` auf dem Zweig `slice-redaction-header-query`. Review `2026-11-30-slice-redaction-header-query-review`.

**Modell:** claude-sonnet-5-5 · **Entscheidungs-Bezug:** keine ADR im Slice; Vertrag `SPEC-115`, `SPEC-084`, `SPEC-110` Nr. 6, `SPEC-041`, Lastenheft 0.15.0 `LH-FA-14` und `LH-QA-04`.

**Urteil:** Das Verhalten entspricht dem Vertrag. Am gebauten Binary fand sich kein Weg, der gegen den Wortlaut der URL-Regel oder der Query-Redaction einen gelisteten Wert speichert, und kein Bruch von Match-Key oder Replay. DoD 2 und 3 sind erfüllt. DoD 1 ist bis auf einen fehlenden Fänger erfüllt (V-1; die ungefangene Richtung schwärzt mehr, nicht weniger). Außerhalb des Wortlauts stehen Formen im Klartext, die weder Out-of-Scope noch die offene Frage Nr. 24 nennen (V-3, V-4).

## DoD

| DoD-Punkt | Ergebnis | Beleg |
|---|---|---|
| 1 Redaction: Formen 3 und 4, derselbe Match-Key, je Zusage ein Test mit gesehener Mutation | erfüllt bis auf V-1 und V-2 | Rundlauf am Binary (unten); eigene Mutationen (unten) |
| 2 Canary: 106 Stellen, 2912 Suchzellen, Matrix, Zahlen und Stand-Sätze | erfüllt | Literale 106, 2912 und 303, 41, 247 (591) in den Tests; Zeile in `harness/README.md` und *Stand* in `SPEC-041` gleich; *Stand* der gelieferten Regeln nachgezogen, nicht Geliefertes (`SPEC-118` Nr. 13, Name hinter `;`) steht als nicht geliefert; `make test-security` im eigenen Gate-Lauf grün |
| 3 Handbuch, `make handbuch-check` grün | erfüllt | die im Punkt genannten Absätze und Zeilen sind im Diff berichtigt, dazu die Liste dessen, was in Headern stehen bleibt; `handbuch-check` in `make gates` (Stufe aus dem Cache) |
| `make gates` grün | erfüllt | eigener Lauf rc=0 |
| Review-Report, Fix-Runde | erfüllt | F-1 bis F-5 und F-8 im Stand: Handbuch-Sätze, Golden der Zeile in Nr. 8 f, feste Textzahl je Bau-Variante; F-6 ohne Auftrag, F-7 als Nr. 25 geführt |
| Vertrag vor dem Code | erfüllt (abgehakt) | — |
| Closure-Notiz, Beleg-Stand und Roadmap, Register, Risiko-Ausgänge, Paarungen | offen | Closure steht aus; offene Entscheidungen 6 und 7 haben ihre Adresse (Nr. 24, 25) |

Größenmarke nachgerechnet (`git diff --numstat a6815fbe..0ec906e6` über die Pfade des Blocks): 1193 von 1800, wie im Plan. Jede Commit-Nachricht des Zweigs nennt eine `LH`-Kennung.

## Sensoren

- `make gates` unter der Sperre auf `0ec906e6`: rc=0. **Alle `RUN`-Schritte der Bau-Stufen kamen aus dem Cache** (`CACHED`): `deps`, `pruefung`, `build`, `test`, `race`, `lint`, `handbuch`, `katalog`, `groessenmarke`, `zeichen`. Frisch liefen die Container-Läufe, darunter `test-security`, `test-integration`, `test-contract`, `test-determinism`, `test-image`, `docs-check` und `a-check`.
- `test` mit `--no-cache-filter test`: rc=0, Stufe 284 s.
- `race` mit `--no-cache-filter race`: rc=0, `pruefung race: ok`, Stufe 359 s. Host mit 20 Kernen, Last 5,0 vorher, 4,3 nachher, während der Stufe bis 28 gesehen (gemessen vom Verifier).
- `make gegenproben` nicht gefahren.

**Laufzeit `hexagon/model` unter `-race`:** 205,0 s in meinem Lauf (Implementer 143 s im Mutations-Aufbau), 46 % der Marke 450 s aus `SPEC-122` Nr. 5. Die neuen URL-Tests allein brauchen unter dem Detektor 5,2 s Paketzeit, davon `TestURLRegelGrenzen` 3,55 s; die Generatoren laufen dort mit Länge 5 (ein Lauf, Host-Last 3 bis 9). Die Zeit des Pakets stammt aus dem Bestand (CI-Lauf vor diesem Slice: 224,8 s laut Beleg-Stand). Längstes Paket desselben Laufs ist `src/bootstrap` mit 319,5 s. Kein Befund. Der Satz im Plan zur Grenze von 2 min betrifft das Mutations-Werkzeug, nicht das Gate.

## Adversarial am gebauten Binary

Wegwerfkopie von `0ec906e6`, Binary dort gebaut, eigener Upstream mit rohen Antwortzeilen, Anfragezeilen über eine eigene TCP-Verbindung, Container ohne Netz. `record` mit `MATCH_VARY_HEADERS=Accept,Referer` und der Ausgangsliste, Session beenden, Import, Workspace, `replay`. Gesucht in jeder Datei unter `DATA_DIR` (vor und nach dem Ende, samt WAL), in der Ausgabe beider Prozesse, in den Antworten der Verwaltungsschnittstelle (Sessions, Exchanges, Import, Workspace) und in den Headern des Replay.

**Kein gelisteter Wert gespeichert oder ausgegeben** bei diesen Formen: Name mit Teil-Kodierung und gemischter Schreibweise (`PASS%57ORD`, `%72efresh_toke%4E`), `&&&`, `a=1?passwd=`, `==`, Werte mit `?`, `/`, Tabulator, Bytes über ASCII; Rand-Leerraum der Kopfzeile; doppelte Zeilen; `lOcAtIoN`, `HTTPS://U:…@HOST`, `ldap://`, IPv6-Autorität, `%40` und `%2F` in der Benutzerangabe, `//` im Pfad; mehrere URLs in `Link`, `Refresh` mit `'` und `"`; `201` mit `Location` und `OData-EntityId`; `Link` als Trailer; `HEAD`, `POST` mit `Content-Location` in der Anfrage, doppelter `Referer`; Anfrageziel in absoluter Form mit Benutzerangabe (404, nichts gespeichert).

**Fehlerwege** ohne Wert in Ablage und Ausgabe: Verbindung ohne Antwort, Steuerzeichen in `Location`, `101`, eine Antwort, die kein HTTP ist, abgeschnittener Body. Eine ungültige `Location` bei `302` ist mit Marker gespeichert. Der Client des Upstreams folgt keiner Weiterleitung und gibt den Text der Bibliothek nicht aus.

**Rundlauf.** Upstream und Client sehen beim Aufzeichnen die Originale. 64 Anfragen, jede mit anderen Werten unter den redigierten Stellen abgespielt: 56 mit demselben Status wie beim Aufzeichnen und unter 400; von den 8 übrigen sind 7 unvollständige oder nicht replayfähige Austausche (`ODR-E5008`) und eine liegt außerhalb des Service-Roots. Die ausgelieferte `Location` mit `password=[REDACTED]` ließ sich roh und `%XX`-kodiert befolgen (200, richtiger Austausch, `X-Recorder-Match-Redacted: true`). Zwei Anfragen, die sich im `Referer` außerhalb der Liste unterscheiden, trafen je ihren Austausch. Kein Bruch durch Überschwärzung.

## Eigene Mutationen

Wegwerfkopie im Container ohne Mount. Elemente, die Review und Plan nicht nennen.

| Mutation | Ergebnis |
|---|---|
| U+001F kein Begrenzer | rot: `TestURLRegelProfile` |
| `Referer` im Profil *eingebettet* | rot: `TestURLRegelProfile` |
| URL-Regel allein auf dem ersten Wert eines Headers | rot: `TestRedigiereHeaderURLHeader` |
| `secret` fehlt in der Ausgangsliste | rot: `TestKonfigDefaults` |
| `//` am Ende eines Namens erlaubt | rot: `TestKonfigQueryNameDoppelschraeg` |
| Vary-Header mit fester Parameterliste | rot: `TestMatchKeyVaryURLHeader` |
| Response-Header beim Aufzeichnen mit fester Liste `password`, `token`, `secret` | `services/record` grün, rot in `TestSicherheitCanary` |
| Name in der URL-Regel zweimal `%XX`-dekodiert | **grün**: ganzes Paket `hexagon/model` (V-1) |
| Replay lässt `Refresh` weg | **grün**: ganzes Paket `services/replay` und `TestSicherheitListen`, `…Canary`, `…Matrix` (V-2) |

## Befunde

| ID | Kategorie | Befund | Quelle | Beleg | Adresse |
|---|---|---|---|---|---|
| V-1 | MEDIUM | Die Zusage, dass die URL-Regel den Namen **einmal** `%XX`-dekodiert, hat keinen Fänger: mit zweimaligem Dekodieren bleibt `hexagon/model` grün. Das Alphabet des Orakels führt kein `%`, und kein Golden führt einen doppelt kodierten Namen. Die Richtung schwärzt mehr; Folge wäre ein anderer gespeicherter Wert und bei Vary-Headern ein anderer Match-Key. Der Code selbst dekodiert einmal (am Binary gesehen). | `SPEC-115` Nr. 8 a; `AGENTS.md` §3.15 | Mutation oben; das Negativ „`%XX`-Namen führen allein die Goldens“ im Plan nennt diese Klasse nicht | Implementer |
| V-2 | LOW | `TestReplayURLHeader` führt fünf der acht URL-Header; für `Refresh`, `OData-Location` und `Referer` in der Antwort führt er keinen Fall (für `Refresh` an der Mutation gesehen). Der Replay behandelt die Namen nicht verschieden; am Binary kamen `Refresh` und `OData-Location` mit. | `SPEC-135` Nr. 13; Plan II9 | Mutation oben | Implementer |
| V-3 | LOW | Eine Anfragezeile mit `#` (`?x=1#password=WERT`) endet mit 500 `ODR-E9001`, und der Austausch liegt mit dem Wert im Klartext in `raw_query`: die Query wird nur an `&` zerlegt, der Schlüssel heißt `x`. Out-of-Scope von `LH-FA-14` nimmt im Fragment nur Werte aus, die nicht hinter Name und `=` stehen. Bestand, von diesem Slice nicht geändert; ein regelgerechter Client sendet kein `#`. | `LH-QA-04`, `LH-FA-14`; `SPEC-115` Nr. 4 | Probe am Binary | Architect, Planner |
| V-4 | INFO | Weitere Formen, die im Klartext gespeichert werden (in Antwort-Headern auch beim Abspielen ausgeliefert), jede mit dem Wortlaut der Regel vereinbar und weder in Out-of-Scope noch in Nr. 24 wörtlich genannt (Tabelle unten). | `LH-QA-04` | Probe am Binary | Architect |

**Zu V-4.**

| Form | Warum sie stehen bleibt | Einschätzung |
|---|---|---|
| `Location: /cb#/access_token=WERT`, `#!access_token=WERT` (Fragment-Routing von Einseiten-Anwendungen) | der Name heißt `/access_token` bzw. `!access_token` | die wichtigste der Liste: das Handbuch nennt `#access_token=…` als erfasst, ein Leser erwartet diese Formen mit; dem Owner nennen |
| `https:\\name:WERT@host`, `https:/name:WERT@host` in `Location` | eine Benutzerangabe erkennt die Regel allein hinter `//`; Browser lesen beide als Autorität, RFC 3986 nicht | Randform, ungültige Adressen |
| `??password=WERT` in der Anfrage | das zweite `?` gehört nach Nr. 4 zum Schlüssel | Client-Fehler |
| `?redirect_uri=https://h/cb?token=WERT` und `?next=//name:WERT@h` in der Query der Anfrage | der Schlüssel des Segments steht nicht in der Liste; die URL-Regel gilt nicht für `raw_query`. Dieselben Adressen in `Location` werden geschwärzt | vom Handbuch (andere Query-Parameter) gedeckt |
| `?password =WERT`, `? password=WERT` in einem URL-Header, auch durch eine gefaltete Fortsetzungszeile | Leerraum gehört zum Namen | ungültige Adressen |
| Kopfzeile ohne Doppelpunkt hinter dem Namen (`Location https://h/?secret=WERT`) | der Name wird `Location https`, kein URL-Header | verwandt mit Nr. 25, dort mit aufnehmen: das Weglassen von Leerzeichen am Ende des Namens fängt diese Form nicht |

Doppelt kodierte Namen und kodierte Trennzeichen (`%2577`, `%26password=`) fielen ebenfalls an; sie sind von Out-of-Scope bzw. *Ungeprüft* gedeckt.

## Plan gegen Code

- §3 nennt die geänderten Dateien; `src/bootstrap/m4_konfig_klassen_test.go` ist wie vermerkt unverändert. Keine Datei unter `src/` oder `tests/` außerhalb des Plans.
- Der Leser ist der angekündigte Byte-Leser (`urlLeser`), den der Folge-Slice voraussetzt.
- Die Tabelle *Zusage · Fänger* nennt zu II1 bis II14 vorhandene Tests; die Lücken sind V-1 (II2) und V-2 (II9).

## Nicht geprüft

- Die Mutationen des Implementers sind nicht wiederholt; die Mutationen zu F-5 (kürzere Prüflänge) sind am Test gelesen, nicht gefahren.
- Am Binary nicht gefahren: `mock`, `hybrid`, TLS, `REDACT_HEADERS` und eigene Query-Namen (die Tests und der Canary führen sie), Body-Links und `;` (nicht Gegenstand).
- `make gegenproben`.
