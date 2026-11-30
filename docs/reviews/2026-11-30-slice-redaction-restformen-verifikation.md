# Verifikationsbericht: slice-redaction-restformen — 2026-11-30

**Rolle:** Verifier (DoD, Vertrag, Plan gegen Code; kein zweiter Review-Durchgang).

**Gegenstand:** Zweig `slice-redaction-restformen`, Stand `1592a129`, gegen `main` `d7924580`. **Modell:** claude-sonnet-5-5.

**Eingang:** Plan `slice-redaction-restformen` (§2, §3, §5, §6), Review `2026-11-30-slice-redaction-restformen-review`, `SPEC-115` Nr. 2, 8 a und *Ungeprüft*, `SPEC-118` Nr. 3, 11, 13, `LH-QA-04`, `LH-FA-14`.

## Verdikt

**Bestätigt, mit einem Befund (V-1, MEDIUM).** Beide Liefer-Punkte der DoD sind am Stand `1592a129` erfüllt, F-1 bis F-4 sind geschlossen. Die Formen zu Nr. 25 und 26 der offenen Entscheidungen sind am gebauten Binary belegt: kein Canary im Datenverzeichnis. V-1 betrifft §6 Nr. 7: Ein genannter Wert kann unredigiert, `deflate`-gepackt, gespeichert werden. **Release-Bedingung: ja, vor `Accepted` des Lastenhefts, nicht vor dem Merge dieses Slice.** Das Verhalten stammt nicht aus diesem Slice (`header.go` ist im Diff unberührt).

Die Closure-Punkte der DoD (Notiz, Beleg-Stand, Register, Risiko-Ausgänge, Paarungen) sind offen und nicht Gegenstand dieser Prüfung. Nr. 36 und Nr. 40 sind offene Fragen an den User und hier kein Befund.

## Sensoren (selbst gefahren, unter der Sperre des Hosts)

| Lauf | Ergebnis | Frisch oder Cache |
|---|---|---|
| `make gates` | Exit 0 | Die Stufen `build`, `test`, `race`, `lint`, `handbuch` und `katalog` kamen aus dem Cache (`CACHED`). `docs-check` (0 Befunde), `groessenmarke` (Messung 838 von Marke 1900), `a-check`, `zeichen-check`, `test-image`, `test-contract`, `test-determinism`, `test-integration` und `test-security` liefen ihre Prüfung. |
| Stufe `test` mit `--no-cache-filter test` | Exit 0, `pruefung test: ok` | frisch (285 s) |
| Stufe `race` mit `--no-cache-filter race` | Exit 0, `pruefung race: ok` (`hexagon/model` 238,6 s) | frisch |
| `make docs-check` nach dem Schreiben dieses Berichts | Bedingung des Commits | frisch |

`make gegenproben` ist nicht gefahren (Integrationsschritt, außerhalb der DoD). Die Gates liefen vor dem Schreiben dieses Berichts.

## DoD

| Punkt | Ergebnis | Beleg |
|---|---|---|
| Liefer-Punkt 1: Redaction | erfüllt | `RedigiereHeader` vergleicht ohne Leerzeichen und Tabulatoren am Ende, `trifftFragment` im Leser der URL-Regel; Probe am Binary in Aufnahme, Import und Wiedergabe; die Wiedergabe trifft mit anderem Wert im `Referer` und im Request-Body (200); Mutationen unten |
| Liefer-Punkt 2: Handbuch und Stand | erfüllt | Absatz *Header-Name mit Leerzeichen am Ende*, Sätze zum Fragment, Reste als Zeile der Liste, Folge für ältere Aufzeichnungen; *Stand* in `SPEC-115` Nr. 2 und 8 a, Änderungs-Tabelle; die zwei Sätze zum Stand davor sind weg. `handbuch-check` aus dem Cache (gleiche Eingaben) |
| Vertrag und Marke vor dem Code | erfüllt | `6dade431`; Block der Größenmarke in §3 |
| `make gates` grün | erfüllt | oben |
| Review liegt vor | erfüllt | Review-Report |

## Tabelle Zusage · Fänger

Die in den Zeilen 1 bis 13 und 20 bis 22 genannten Tests bestehen im Baum und sind frisch grün; Zeile 19 ist ein benanntes Negativ. Die Mutations-Tabellen in §3 und die Läufe des Reviews habe ich nicht wiederholt, sondern mit eigenen Mutationen stichprobenweise gegengehalten.

Eigene Mutationen (frische Kopie je Mutation, Nullprobe grün; Auswahl `go test -run` über `hexagon/model`, `services/record`, `tests/integration`, V6 allein `tests/integration`):

| Nr. | Mutation | Ergebnis |
|---|---|---|
| V1 | Fragment-Regel nur hinter einem `#` ohne früheres `?` oder `#` | rot: `TestURLRegelFragmentRouting`, `…Grenzen` |
| V2 | `&` beginnt hinter `#` keinen Namen (Element der Klasse aus F-1, das der Befund nicht nannte) | rot: u. a. `TestURLRegelFragmentRoutingUnmittelbar` |
| V3 | ein zweites `#` unmittelbar nach `#` setzt den Merker zurück | rot: `TestURLRegelFragmentRouting`, Body-Test |
| V4 | URL-Header mit Leerzeichen: Ergebnis unter dem gekürzten Namen | rot: `…LeerzeichenURLHeader`, `…ZweiEintraege`, beide Prozess-Tests |
| V5 | Record liest `Content-Encoding` mit Leerzeichen wie ohne | rot: `TestInhaltstypMitLeerzeichenAmEnde`, `TestKopfnameMitLeerzeichenBeimClient` |
| V6 | Adapter kürzt allein Namen mit zwei Leerzeichen am Ende | rot: `TestKopfnameMitLeerzeichenBeimClient` (`X-Zwei` beim Client, `record` und `replay`) |

## Review-Findings

| ID | Ergebnis | Beleg |
|---|---|---|
| F-1 (MEDIUM) | geschlossen | Handbuch und `SPEC-115` *Ungeprüft* nennen die Klasse. Gegen den Code gehalten: 1627232 Prüfungen (jede Folge bis fünf Bausteine aus `#`, `!`, `/`, `//`, `s`, `=`, `?`, `&`, `;`, `%21`, `%2F`, `\`, `@`, `.`, `$filter=` zwischen `#` und Name; `Location` und `Link`). Kein Fall, den der Wortlaut als Klartext führt, wird ersetzt. 2378 Fälle, in denen der Name unmittelbar hinter einem der Zeichen steht, bleiben stehen; alle enthalten `$filter=` (kürzester `#?$filter=;access_token=`), die Ausnahme, auf die das Handbuch mit *Name hinter `;`* verweist. Am Binary: `#//` und `#!/seite/` bleiben, `#!/seite?access_token=` wird ersetzt. Ob die Klasse eine Grenze ist, steht in Nr. 40 offen |
| F-2 (LOW) | geschlossen | Beide Sätze in `SPEC-115` Nr. 2 nennen den Vergleich ohne Leerzeichen und Tabulatoren am Ende. Sie decken sich mit dem Code (`strings.TrimRight(name, " \t")`, danach ASCII-Schreibweise, Name im Ergebnis unverändert) und mit dem Unterpunkt. Nur sprachlich holprig: „wird nicht umgeschrieben“ steht neben dem Weglassen im Vergleich. Kein Architect hat den Wortlaut gelesen; am Verhalten ändert er nichts |
| F-3 (INFO) | geschlossen | `TestKopfnameMitLeerzeichenBeimClient` besteht; V4 und V6; am Binary erhält der Client die Kopfzeilen nicht |
| F-4 (INFO) | geschlossen | Das Handbuch nennt die Folge. Am Binary: gzip-gepackter `$value` nicht gespeichert, Abspielen 422 `ODR-E5008` auch mit `REPLAY_REDACTED_BODIES=true`; der Client erhält beim Aufzeichnen die Bytes ohne `Content-Encoding`; die genannte Ausnahme (`deflate`) trifft zu (V-1) |

## Messung am gebauten Binary (§5; Nr. 25 und 26)

Binary der Stufe `build`, roher TCP-Upstream im selben Container ohne Netz; `record`, Import, Workspace, `replay`; `REDACT_HEADERS=X-Extra`, `MATCH_VARY_HEADERS=Referer`. Durchsucht: alle Dateien unter `DATA_DIR` (auch darin liegende `zlib`- und `gzip`-Ströme), Ausgabe des Prozesses, Antworten der Wiedergabe.

| Form | Orte des Canary | Ergebnis |
|---|---|---|
| Nr. 25, Kopfzeile mit Leerzeichen vor dem `:` | `Location`, `Set-Cookie`, `X-Extra`, `Authorization`, `Content-Location`, `Link` | kein Wert in `DATA_DIR`, nach Aufnahme, Import und Wiedergabe |
| Nr. 26, `#/`, `#!`, `#!/` | `Content-Location`, `Link`, `Refresh`, JSON-Body (roh und mit `\/`, `u0021`, `u002F` aus Bytewerten gebaut), `$value`, `Referer` und POST-Body der Anfrage | kein Wert in `DATA_DIR`; die Wiedergabe liefert `[REDACTED]` und trifft mit anderem Wert |
| Kontrollen | `#//`, `#!/seite/`, nicht gelisteter Kopfname mit Leerzeichen | stehen in `DATA_DIR`, wie genannt |

Damit sind Nr. 25 und 26 am Binary belegt. Nicht gemessen: TLS, HTTP/2, `mock`, `hybrid`.

## §6 Nr. 7: gepackter `$value` (V-1)

**Messung.** `REDACT_QUERY_PARAMS=m`, `GET …/Products(1)/Name/$value`, Antwort `text/plain`, Klartext `?m=!!`, gepackt `78dab3cfb555540400040e012c` (gültiges UTF-8).

| Fall | Blob in `DATA_DIR` | Abspielen |
|---|---|---|
| `Content-Encoding : deflate` | die gepackten Bytes; entpackt `?m=!!` | 200, gepackte Bytes ohne `Content-Encoding` |
| `Content-Encoding: deflate` (Kontrolle) | `?m=[REDACTED]` | `?m=[REDACTED]` |
| mit Leerzeichen, Pfad `/Products(1)/password/$value` | `[REDACTED]` | `[REDACTED]` |
| `Content-Encoding : br`, Body ein beliebiger Text | der Text | 200 |
| `Content-Encoding: br` (Kontrolle) | nichts | 422 `ODR-E5008` |
| `Content-Encoding : gzip` | nichts | 422 `ODR-E5008` |

**Antwort auf die Frage.** Ja, ein gelisteter Wert kann unredigiert gespeichert werden: Die URL-Regel liest die gepackten Bytes und sieht den Namen nicht. Der Wert ist durch Entpacken lesbar und wird so wieder ausgeliefert. Nicht betroffen sind Werte, deren Name im Pfad steht und von `REDACT_JSON_PATHS` oder den Voreinstellungen getroffen wird: dort wird der ganze Inhalt ersetzt.

**`LH-QA-04` und `LH-FA-14`.** `LH-QA-04` verlangt, dass konfigurierte Geheimnisse nicht in persistenten Recordings erscheinen, ausgenommen die unter Out-of-Scope von `LH-FA-14` aufgezählten Stellen. Diese Stelle steht dort nicht. `SPEC-115` Nr. 2 und das Handbuch beschreiben das Verhalten, ersetzen aber keinen Eintrag im Lastenheft (Source Precedence). Dem Wortlaut nach ist die Anforderung für diesen Fall nicht erfüllt.

**Gewicht.** Praktisch sehr klein, es braucht alles zugleich: eine ungültige Kopfzeile des Upstreams, ein Text-Ziel (`$value`), eine sehr kurze Antwort und gepackte Bytes, die zufällig gültiges UTF-8 sind. Für einen Block aus Literalen mit fester Huffman-Tabelle (die Form, die `zlib` üblicherweise für kurzen Text ohne Wiederholungen schreibt; im Probe-Programm selbst gebaut) habe ich geprüft: Keiner der 13 voreingestellten Parameternamen samt `=` kann in irgendeiner Schreibweise der Groß- und Kleinbuchstaben in gültigem UTF-8 stehen, das `//` einer Benutzerangabe auch nicht. Das Beispiel braucht einen selbst eingestellten Namen (Treffer gefunden für `m`, `auth`, `pwm`). Nicht bewiesen: `%XX`-geschriebene Namen (fünf Proben ohne Treffer), dynamische Huffman-Blöcke, Rückverweise, andere Packer, `br`.

**Breiter als der Plan es nennt:** Mit dem Leerzeichen im Namen entfällt auch die Abweisung eines unbekannten Codings (`br` oben). Gespeichert wird jedes Coding, dessen Bytes die Prüfung des Typs bestehen.

**Release-Bedingung: ja, vor `Accepted`.** Entweder wird die Stelle geschlossen, oder der Owner führt sie als Grenze. Empfehlung: schließen, fail-closed (ein `Content-Encoding` mit Leerzeichen am Ende wie ein unbekanntes Coding behandeln, der Body wird nicht gespeichert). Das ändert `SPEC-115` Nr. 2, den Handbuch-Absatz und die Tests aus V5; die Randform entscheidet vor dem Code der Architect (`AGENTS.md` §3.12). Gegen den Merge dieses Slice spricht das nicht: `SPEC-115` Nr. 2 nimmt die zwei Header ausdrücklich aus.

## Befunde

| ID | Kategorie | Befund | An |
|---|---|---|---|
| V-1 | MEDIUM | Gelisteter Wert gepackt gespeichert nach `Content-Encoding` mit Leerzeichen; gegen den Wortlaut von `LH-QA-04`, keine bestätigte Grenze (§6 Nr. 7, offen) | Architect, danach Planner; Bedingung vor `Accepted` |
| V-2 | INFO | Der Beleg-Stand darf `verletzt` nur für Nr. 25 und 26 streichen: offen bleiben V-1, Nr. 36 und Nr. 40 | Planner, Closure |

## Grenzen dieser Prüfung

Mutationen in Auswahl, kein zweiter Review-Durchgang. Die Probe zu Zeile 22 habe ich nicht in voller Breite wiederholt (gepackte JSON-Bodies und `$metadata` stützen sich auf Plan und Review). Probe-Programme und Mutationen lagen allein in Wegwerfkopien; im Zweig ändert sich nur diese Datei.
