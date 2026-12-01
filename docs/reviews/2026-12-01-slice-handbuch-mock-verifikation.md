# Verifikationsbericht: slice-handbuch-mock — 2026-12-01

**Frage:** Bauen wir es richtig? Geprüft gegen DoD und Plan, den Vertrag `SPEC-200`, `SPEC-044` Absatz *Handbuch* und das Verhalten des gebauten Binary.

**Gegenstand:** Zweig `slice-handbuch-mock` bei `1fc19e55` (enthält `main` `8045f419`). Review: `2026-12-01-slice-handbuch-mock-review` (F-1 bis F-11). Verifikation einmalig.

**Modell:** claude-sonnet-5-5 · **Datum:** 2026-12-01

## Verdikt

Die Liefer-Punkte 1 bis 3 der DoD sind erfüllt. Die DoD ist **nicht vollständig**: `make gegenproben` ist nicht gefahren (Integrationsschritt, nach Auftrag hier nicht), und die Closure-Punkte stehen aus. Kein Befund blockiert; V-3 geht als LOW an den Implementer oder den Planner.

## Sensoren, selbst gefahren

Alle Läufe unter der Sperre der schweren Läufe; eigene Container mit `--network none`, 4 GiB, 4 CPU, nur lesbare Mounts aus dem Scratchpad.

| Lauf | Ergebnis |
|---|---|
| `make gates` | grün (Ausgangswert 0); Load Average 3,1 vor und 4,7 nach dem Lauf |
| Stufen aus dem Cache in diesem Lauf (`CACHED`) | `pruefung`, `build`, `test`, `race`, `handbuch`, `lint`, `katalog-bin`, `katalog`, `zeichen`, `groessenmarke` (Image-Bau) |
| `make test test-race handbuch-check` mit `--no-cache-filter pruefung,build,test,race,handbuch` | grün; `pruefung` (`go test` von `tools/pruefung`, 31,8 s), `test`, `race` und `handbuch` frisch; `pruefung handbuch: ok` |
| `lint` | nur aus dem Cache belegt, nicht frisch nachgefahren |
| `go vet` und `go test -count=1 ./...` von `tools/gegenproben` im Basis-Image der Stufe, `pruefung` im PATH | grün (18,6 s). Das ist nicht `make gegenproben` |
| `make groessenmarke` (Teil von `make gates`) | ok, Messung 531 von Marke 1800 |
| `make gegenproben` | **nicht gefahren**; `harness/gegenproben.stempel` ist unverändert, `tools/` ist geändert |

## DoD

| Punkt | Stand | Beleg |
|---|---|---|
| `pruefung handbuch` liest und fährt die Umgebung; Mutation je Zusage; Fall H11; Beispiele ohne Umgebung unverändert grün | erfüllt | Tests und eigene Mutationen unten; H11 läuft im Test von `tools/gegenproben` grün und wird ohne Weitergabe rot; der Diff ändert unter `docs/user/beispiele/` allein zwei neue Dateien; Fall H11 in `make gegenproben` selbst steht aus |
| Kapitel `Modus mock` mit `SPEC-044` *Handbuch* Nr. 1 bis 7, zwei gebundene Beispiele | erfüllt | Nr. 1 bis 7 je im Text gefunden (Nr. 7: Zeile `ODR-E6003` nennt die Fälle und verweist); `make handbuch-check` frisch grün |
| Tabelle *Einstellungen* | erfüllt | Zeilen `STRICT_COVERAGE` und `ETAG_ENABLED` im Wortlaut des Plans, Kapitel und Zeile im Commit `08377e3a`; `PUBLIC_BASE_URL` unverändert; `katalog-check` grün |
| `make gates` grün, `make gegenproben` grün | **teilweise** | `gates` grün; `gegenproben` offen |
| Review | erfüllt | Report liegt vor |
| Doku-Update | erfüllt | Kopf: Software-Version `dev`, Stand 2026-12-01; kein Änderungsverlauf |
| Closure-Notiz, Register, Ausgänge der Risiken, Paarungen | offen | Closure; in §6 stehen mehrere Risiken auf *offen* |

## Tabelle Zusage-Fänger: eigene Mutationen

Je Mutation ein Prozess `go test -count=1 -run Handbuch` auf einer Kopie von `tools/pruefung`; Nullprobe grün; deterministisch.

| Zusage | Mutation | Ergebnis (roter Test ohne `TestHandbuch`) |
|---|---|---|
| 6 | Kleinbuchstaben ab der zweiten Stelle des Namens | rot, `UmgebungNamen` |
| 7 | Bytes ab `0x80` im Wert | rot, `UmgebungWerte` |
| 7 | `+` im Wert | rot, `UmgebungWerte` |
| 9 | Dublette nur bei gleichem Paar | rot, `UmgebungDublette`, `UmgebungEinBefund` |
| 3 | `PATH` des Prüfprozesses nur bei vorhandenen Paaren | rot, `BeispielUmgebungWeitergabe` und weitere |
| 2 | Paare sortiert weitergeben | rot, `BeispielUmgebungWeitergabe` und weitere |
| 2 | bei mehr als drei Paaren das letzte verlieren | rot, `UmgebungLaengen` und weitere |
| 16 (F-3) | höchstens 100 Paare; Zeile höchstens 4000 Bytes; Name höchstens 33 | rot (je `UmgebungLaengen`) |
| 17 | Zeile höchstens 8192 Bytes | **grün** (V-7) |
| 12 | `pruefung` gibt die Umgebung nicht weiter | rot, `handbuch/h11-umgebung` |
| 13 | Paare allein im Block vertauscht | rot, `Beispiel weicht von … ab` |
| 13 | Loopback statt `0.0.0.0` in Datei und Block | rot, `Zeitgrenze überschritten` |
| 13 | Zeilen der TLS-Meldung in Datei und Block vertauscht | rot, `Fehlerausgabe weicht ab` |
| 13 | Ausgangswert der TLS-Datei | rot |

Die Zeilen 1, 4, 5, 8, 10 und 11 der Tabelle sind nicht erneut mutiert; Review und Implementer führen dazu Mutationen. Zeilen 14, 15 und 17 sind akzeptierte Negative mit Grund und Folge.

## Review F-1 bis F-11

| Befund | Stand | Beleg |
|---|---|---|
| F-1 (Guid) | geschlossen | Binary: `eq`, `ne` 200; `gt`, `le`, `$orderby` `ODR-E6001` |
| F-2 (Weg zu `complete`) | geschlossen | Binary: je Bedingung der Liste ein Entity-Set, Zustände wie beschrieben (Rest: V-5) |
| F-3 (Länge) | geschlossen | Tests mit langen Namen, Werten und Paarzahlen; Mutationen oben rot |
| F-4 (unvollständige Entity) | geschlossen | Satz ist bedingt; bekannte Entity eines `partial`-Sets 200 bei beiden Werten, geschwärzte unvollständige `ODR-E6003` |
| F-5 (Marker schreiben) | geschlossen | `POST` mit fünf Typen, `PATCH`, `PUT` je `ODR-E6007`, nichts gespeichert |
| F-6 (Zeilen der Tabellen) | geschlossen | Binary wie beschrieben (Rest: V-3) |
| F-7 (Lage des TLS-Beispiels) | geschlossen | *Ergebnis* folgt wieder auf *Vorgehen*, das Beispiel steht nach der Tabelle der Gründe |
| F-8 (`null`, `true`, `false`) | geschlossen | siehe unten |
| F-9 (Stempel) | **offen** | Integrationsschritt; der Plan sagt den Zustand richtig |
| F-10 (zeitabhängiger Test) | offen an den Planner | in §6 mit Ausgang *offen*; in meinen Läufen kein roter Test von `tools/pruefung` |
| F-11 (ETag-Zähler, `/$count`) | geschlossen | Binary: `POST` `W/"1"`, Neuanlage nach `DELETE` `W/"3"`, `/$count` `text/plain` |

### F-8: Wortlaut ohne Architect

Gelesen wurden `LH-FA-14.a` *Redaction und Import*, `SPEC-044` *Handbuch* Nr. 6 und der Eintrag der Historie gegen `SPEC-118` Nr. 5, `SPEC-126` Nr. 10 f, die Out-of-Scope-Zeile von `LH-FA-14` zu `null` und Wahrheitswert und den Codec (`istMarker`, `src/adapters/driven/odata/jsoncodec/wert.go`). **Kein Widerspruch:** der Redaktor ersetzt unter einem treffenden Namen allein Strings, lässt `null`, `true`, `false` stehen und verwirft bei Zahl, Objekt und Array; der Import entscheidet am Rohtext des gespeicherten Strings. Am Binary: `secret: false`, `secret: null` und `access_token: null` ausgeliefert, `password` `ODR-E6003`. *Genau der Marker* meint wie in `SPEC-126` Nr. 10 f den Rohtext; bei `Edm.Int32` und `Edm.Boolean` ist ein solcher String dort ein Typfehler, was der Absatz nicht wiederholt. Das ist die Prüfung des Verifiers, keine Entscheidung eines Architect.

## Sätze der Fix-Runde am Binary (kein Review hat sie gesehen)

Binary aus der frisch gebauten Stufe `build`; Ersatz-Upstream, Aufnahme, Import, Workspaces und Modus `mock` in einem Container ohne Netz.

| Satzgruppe | Ergebnis |
|---|---|
| `$format=application/json` und `json`; andere Werte `ODR-E6001`; `$format` wählt keine Stufe | wie beschrieben (V-4) |
| `$deltatoken`, `$levels`, `$schemaversion`, `$index`, `$id`, `has`, `all`, Alias, Literale anderer Typen, Navigationen und Pfade in `$filter`, `$orderby`, `$select` | `ODR-E6001` wie beschrieben |
| Wirkungslose Optionen an Entity und `/$count`; `$filter` an `/$count` wirkt | wie beschrieben |
| Wirkungslose Optionen bei `POST`, `PATCH`, `PUT`, `DELETE`; `DELETE` mit `$select` löscht (danach 404); `$filter` `ODR-E6002`; übrige `ODR-E6001` | wie beschrieben |
| `+` statt `%20` in `$filter` und `$orderby` `ODR-E6005`; `+` in einer Zeichenkette ist ein Zeichen | wie beschrieben |
| Grenzen: Query 8192/8193, Zeichenkette 512/513, 32/33 Ebenen aus Klammern, `not` und gemischt | wie beschrieben, beide Seiten |
| Nicht unterstützte Typen (`Edm.Int16`, `Edm.Double`, Sammlung, komplex, Aufzählung, Name im offenen Typ): nicht ausgeliefert, URL `ODR-E6001`, Body `ODR-E6002`; erforderliche nicht geprüft; im Schlüssel Import `ODR-E6004` | wie beschrieben |
| Ausdrücke der Zeile *Syntax* (`ID mul 2`, `NS.*`, Funktion in `$select`, `/$count` hinter Navigation und Sammlung, Pfad mit Typnamen) | `ODR-E6005` wie beschrieben |
| Navigation im Body auch mit `null`, Deep Insert, `@odata.bind`; Änderungen auf `/$count` und `$metadata`; Änderungen in Pfaden; fremder und fehlender `Content-Type` | wie beschrieben |
| Coverage-Gründe, `evidence.reason`, Einzel-Lookup und Collection bei beiden Werten von `STRICT_COVERAGE` | wie beschrieben |

Nicht gemessen: Version `2.0`, `ODR-E6101`, die Sätze zum Modus `hybrid`, Neustart und Snapshot, `$batch` außer `GET`.

## Befunde

| ID | Kategorie | Befund | Adresse |
|---|---|---|---|
| V-1 | offen (DoD) | `make gegenproben` ist weder beim Implementer noch hier gefahren; Stempel unverändert. Der Lauf gehört vor die Closure. | Integration |
| V-2 | offen (DoD) | Closure-Notiz, Register, Ausgänge der Risiken in §6 und Paarungen stehen aus. Zur Zeile `ETAG_ENABLED`: Review fand jede Aussage im Kapitel. | Planner |
| V-3 | LOW | Die Zeile der Tabelle *Ungültige Anfrage* nennt eine unbekannte Eigenschaft in `$filter`, `$orderby` oder `$select` ohne Einschränkung als `ODR-E6005`. Wo die Option wirkungslos ist, wird der Name nicht geprüft: `PATCH /Things(10)?$select=Nix` und `?$orderby=Nix` sind `204` **und ändern**, `GET /Things(1)?$orderby=Nix` und `/Things/$count?$select=Nix&$orderby=Nix` sind `200`. Der Absatz *Dazu gilt* sagt „ohne Wirkung“, aber nicht, dass die Namen ungeprüft bleiben. | Implementer oder Planner |
| V-4 | INFO | `$format=application/json;odata.metadata=none` ist `200` (Stufe bleibt `minimal`), `$format=json;odata.metadata=none` ist `ODR-E6001`. Die Tabelle nennt Werte mit Parametern nicht. | Planner |
| V-5 | INFO | Die Liste zu `complete` nennt nicht, dass die Antwort als `application/json` in UTF-8 kommen und vollständig aufgezeichnet sein muss (`SPEC-127` Nr. 8 c, e, g; aus dem Vertrag gelesen, nicht gemessen). `evidence.reason` und der Bericht des Imports helfen beim Finden. | Planner |
| V-6 | INFO | Plan-vs-Code: §4 nennt für die Marke 15 Zeilen, die Tabelle in §3 führt seit der Fix-Runde 17 (Hinweis des Gates: Tabelle ergibt 1420, Schätzung 1260); die Zeile zu `tools/pruefung` in §3 nennt `handbuch.go` nicht als Datei. Übriger Diff passt zum Plan; kein `Dockerfile`, `Makefile` oder `harness/mk/` geändert. | Planner |
| V-7 | INFO | Eine Grenze der Länge der ganzen Kopfzeile bei 8192 Bytes bleibt grün. Nr. 17 der Tabelle nennt Prüfgrenzen für Name, Wert und Paarzahl, nicht für die Zeile. Folge wie dort: rotes Gate bei einem späteren Beispiel, kein falsches Grün. | Planner |

## Kurz zum Plan-vs-Code

Alle Dateien des Diff gegen `main` gehören zu den Zeilen in §3, zur Sendung an `slice-handbuch-telemetrie` (§1) oder sind der Review-Report. Produktcode unter `src/` ändert der Slice nicht.
