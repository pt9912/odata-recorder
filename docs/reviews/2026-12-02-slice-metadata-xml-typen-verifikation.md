# Verifikation: slice-metadata-xml-typen — 2026-12-02

**Frage:** Bauen wir es richtig? Geprüft gegen den Plan (DoD, Tabelle X1 bis X13 und N1, Fix-Runde, Raster und Zusatztabelle in §6) und die Spezifikation, nicht gegen den Bedarf.

**Gegenstand:** Zweig `slice-metadata-xml-typen` bei `815cd1b6` (enthält `main` `84c07beb`); Produktcode `src/hexagon/model/xmltyp.go`, `src/hexagon/model/redaktor.go` (Automat des EDMX), `src/hexagon/services/baselineimport/auswahl.go` (`medientypPasst`, `inhaltstypOK`).
**Rolle:** Verifier, ein Lauf · **Modell:** claude-opus-5-5.

**Eingang:** Plan `slice-metadata-xml-typen` (§1 bis §6 samt Mutations-Tabellen des Implementers und Fix-Runde in §3, Messung in §4), Review `2026-12-02-slice-metadata-xml-typen-review` (F-1 bis F-7), `SPEC-118` Nr. 2, Nr. 3 (Typ, EDMX, a bis d), Nr. 6, 7, 9, 10, `SPEC-127` Nr. 7 a und 8 g, `SPEC-046` Nr. 3, `SPEC-170` Nr. 6, `SPEC-175` Nr. 4 b, `SPEC-198` Nr. 4, `LH-QA-04` und `LH-FA-14` (der ungeschwärzte Durchgang darf nur enger werden), im Handbuch Schritt 3 des Rundlaufs, die Zeile `Bodies` unter *Was unterstützt ist*, der Absatz zu Atom im Kapitel zu V2 und die Zeile `ODR-E6004`; das Log `make gates` des Implementers nach `815cd1b6`.

## Verdikt

**Nicht konform in einem Punkt: ein MEDIUM (V-1).** Das Verhalten entspricht dem Vertrag: am gebauten Binary werden `$metadata` mit Wurzel `Edmx` unter `text/xml` (Version `4.0`), `application/atom+xml` (Version `2.0`, auch gepackt) und `application/xml` aufgezeichnet, importiert und im `mock` byte-gleich als `application/xml` ausgeliefert; Feed, Fehlerseite, `DOCTYPE`, Wurzel hinter der Grenze, `image/svg+xml`, ein Strom, der im Namen endet, und ein EDMX als Atom auf einem Datenpfad werden nicht gespeichert, die Canary steht in keinem Fall im Datenverzeichnis. Die Review-Befunde F-1 bis F-5 sind geschlossen. Offen ist V-1: die Allaussage von `SPEC-118` Nr. 3 a „jedes andere Byte ist das Verstoßbyte“ ist in vier von sechs Zuständen des Automaten, in denen sie gilt, nur mit ein oder zwei festen Bytes geführt; vier eigene Mutationen dort bleiben grün. Das ist dieselbe Klasse wie F-3 des Reviews; die Fix-Runde hat sie an den Stellen zwischen den Bausteinen geschlossen, nicht in den Zuständen innerhalb eines Bausteins. Der Closure-Trigger (§5: Verifikation ohne offenes MEDIUM) ist damit nicht erfüllt.

## Eigene Läufe

Je Lauf ein Container ohne Netz und ohne Mount aus dem Image `odata-recorder:test`, `--memory=4g --memory-swap=4g --cpus=4`, Wegwerfkopie aus `git archive 815cd1b6` im Scratchpad, jeder Lauf in einem eigenen Abschnitt unter der Sperre des Hosts. Mutationen über `tools/harness/mutationslauf.sh` (Klasse `andere`, ein Prozess je Stufe, Nullprobe je Paket grün, Last des Hosts 3,6 bis 5,2 bei 4 CPU des Containers, Messender: Verifier). Auf dem Host lief keine Toolchain; `make gates` und `make gegenproben` sind nicht gefahren (Auftrag).

| Lauf | Ergebnis |
|---|---|
| Probe am gebauten Binary (`go build -trimpath ./src/bootstrap/main`, `start` über Umgebungsvariablen, eigene Upstream-Attrappe auf der Schleife, Admin-Schnittstelle mit Token): je Fall `record`, `GET /odata/$metadata`, Session schließen, Import, bei 201 Workspace und `mock` auf demselben Datenverzeichnis, `grep -r` nach der Canary im Datenverzeichnis | 13 Fälle, jeder wie im Vertrag (Abschnitt unten) |
| Zehn eigene Mutationen an Elementen, die Plan, Fix-Runde und Review nicht nennen, in zwölf Läufen (VG in drei Paketen) | 6 rot, 4 grün (Abschnitt *Zusage · Fänger*) |

**Beleg `make gates`** (Log des Implementers `gates-fix2.txt`, geschrieben 02:58 nach dem Commit `815cd1b6` von 02:28; der Stempel `.harness/state/gates-passed.head` nennt `815cd1b6`, `gates-passed.diffsha` gleicht dem Hash des Arbeitsbaums zum Zeitpunkt dieser Verifikation, der Arbeitsbaum ist sauber): frisch gelaufen sind die Stufe `test` (`pruefung test: ok` nach 291,7 s) und die Stufe `race` (`pruefung race: ok` nach 374,5 s; `src/hexagon/model` 247,2 s, `src/hexagon/services/baselineimport` 45,5 s, `src/hexagon/services/record` 7,9 s, `tests/integration` 122,9 s), dazu `build`, `handbuch` (`pruefung handbuch: ok`), `katalog`, `lint`, die elf Stufen von `test-integration`, `test-determinism`, `test-contract`, `test-security`, `test-image`, `migration-check`, `docs-check` (0 Befunde), `baseline-verify`, `groessenmarke` (Messung 1056 von Marke 2100) und `zeichen`. Aus dem Cache (`CACHED`) kamen `deps`, die Kopien der Stufe `source` und die Bauschritte der Prüfwerkzeuge. Der Slice ändert Code und Tests; `test` und `race` liefen frisch, ein Lauf mit `--no-cache-filter` ist nicht nötig. Die Größenmarke ist nachgerechnet: `git diff --numstat 5681916a..815cd1b6` über die 14 Pfade des Blocks ergibt 1056.

## DoD

| Punkt | Urteil | Beleg |
|---|---|---|
| 1. Aufzeichnung: `$metadata` in jedem XML-Typ gespeichert genau bei Wurzel `Edmx`, sonst `unsafe`; Vorlauf und Grenze nach dem Vertrag | im Verhalten erfüllt, im Fänger nicht vollständig (V-1) | `TestEdmxTypen`, `TestEdmxWurzel`, `TestEdmxVorlauf`, `TestEdmxVerstoss`, `TestEdmxGrenze`, `TestEdmxAusgabe`, `TestEdmxZerlegung`, `TestEdmxLeer`, `TestEdmxEnde`, `TestEdmxPraefixAlphabet`, `TestEdmxVorlaufAlphabet`, `TestEdmxBausteinEnde`, `TestMetadataXMLTypen`, `TestEdmxGepackt`; am Binary 13 Fälle; V-1 |
| 2. Import für beide Versionen; die Menge der Typen an einer Stelle mit Fänger über jedes Element in beiden Wegen | erfüllt | `model.XMLTyp` ist die einzige Liste im Produktcode (`git grep` nach XML-Typen unter `src/` außer Tests: allein der Typ der Auslieferung im Mock); Redaktor (`klassifiziereBody`) und Import (`medientypPasst`) rufen sie; `TestXMLTyp` und `TestXMLTypImport` laufen über dieselben 5 positiven und 11 negativen Elemente; am Binary Import 201 für `text/xml` (4.0), `application/atom+xml` (2.0, auch gepackt), `TEXT/XML` mit BOM, Kommentar und Anweisung im Vorlauf, 422 für `charset=iso-8859-1` |
| 3. Am Binary belegt; Handbuch nennt Verhalten und Folge für Version `4.0` | erfüllt | Probe unten (dieser Lauf, nicht der Test X13, der im Prozess über `bootstrap.Build` läuft); Handbuch gegen Verhalten unten |
| 4. `make gates` grün | erfüllt | Log und Stempel des Implementers, siehe oben |
| 5. Review mit Report | erfüllt | `2026-12-02-slice-metadata-xml-typen-review`; Befunde unten |
| 6 bis 9. Closure-Notiz, Register, Ausgänge der Risiken, Paarungen | offen | Closure des Planners; §7 ist leer, die Häkchen in §2 fehlen, sechs Einträge in §6 tragen den Ausgang *offen* |

## Review-Befunde

| Befund | Stand | Beleg |
|---|---|---|
| F-1 (MEDIUM, Ende des Stroms vor dem Entscheidungsbyte) | geschlossen | `TestEdmxEnde`: 12 Zustände nach dem ersten Byte mit 44 Enden, dazu jedes nichtleere Präfix vor dem Entscheidungsbyte von 124 Dokumenten; m1, m8, m9, m10 des Reviews und zwei weitere beim Implementer rot (§3, Fix-Runde) |
| F-2 (MEDIUM, Zeichenmenge des Präfixes) | geschlossen | `TestEdmxPraefixAlphabet`, 256 Bytes × erste, innere, letzte Stelle; eigene Mutation VC (`0x7F` erlaubt) rot |
| F-3 (MEDIUM, „jedes andere Byte“ im Vorlauf, Ende am ersten `-->` und `?>`) | an den Stellen zwischen den Bausteinen geschlossen, in den Zuständen innerhalb eines Bausteins nicht (V-1) | `TestEdmxVorlaufAlphabet` (256 Bytes × Anfang, nach BOM, Leerraum, Deklaration, Anweisung, Kommentar), `TestEdmxBausteinEnde`; eigene Mutationen VA und VB rot, VG, VG2, VH, VI grün |
| F-4 (LOW, `redaktor_pfad_test.go` im Plan) | geschlossen | §3 nennt die Datei unverändert, der Block führt sie nicht |
| F-5 (LOW, X13 „Am Binary“) | geschlossen | X13 heißt jetzt „im Prozess über die Komposition des Binary (`bootstrap.Build`, nicht das gebaute Binary)“; den Beleg am Binary trägt diese Probe |
| F-6 (INFO, Zelle „`src` ungelesen (Nr. 3)“) | offen beim Architect, bewertet | Gelesen wie das Review: `SPEC-118` Nr. 3 sagt für `typ` „ohne Ausgabe“, nicht „ungelesen“, und Nr. 2 verlangt einen Read vor dem Urteil über den Typ; der Code liest genau einen und schreibt nichts, `TestEdmxTypen` prüft „ohne Ausgabe, höchstens ein Read“. Der Code folgt dem Vertrag, die Zelle nennt einen Ort, dessen Wortlaut sie nicht trägt. Kein Verhalten hängt daran; nicht blockierend |
| F-7 (INFO, Heredoc) | vermerkt | `TestEdmxGepackt` kam in Runde 1 per Heredoc in `capture/faelle_test.go`; die Rohbytes hat das Review gegengelesen (ASCII und Umlaute, kein BOM, NBSP, CR oder Steuerzeichen), `make zeichen-check` ist im Log grün; Punkt der Closure (§6, Adresse Planner) |

## Zusage · Fänger gegen den Vertrag

Die Tabelle X1 bis X13 deckt jeden Satz von `SPEC-118` Nr. 3 (Typ, EDMX, a bis d), Nr. 2, 6, 7, 9 und 10, `SPEC-127` Nr. 7 a und 8 g und `SPEC-198` Nr. 4; jede Zelle des Rasters und jede Zeile der Zusatztabelle in §6 nennt einen Ort und einen Fänger. N1 nennt Grund, Folge und Maß (eines von zwei Merkmalen der Wurzel). Die Lücke steht in X5 (V-1).

Eigene Mutationen, je eine an einem Element, das Plan, Fix-Runde und Review nicht nennen (`AGENTS.md` §3.17; je ein Prozess, Klasse `andere`):

| Nr. | Zeile | Element | Mutation | Ergebnis |
|---|---|---|---|---|
| VA | X4 | Ende der Anweisung: `?`, ein anderes Byte, dann `>` | nach `?` bleibt jedes Byte im Zustand *nach `?`* (`?x>` schließt) | rot: `TestEdmxBausteinEnde` |
| VB | X4 | Ende des Kommentars: `-`, ein anderes Byte, dann `->` | nach `-` bleibt jedes Byte im Zustand *nach `-`* (`-x->` schließt) | rot: `TestEdmxBausteinEnde` |
| VC | X3 | Präfix: Byte `0x7F` | Grenze der verbotenen Bytes `< 0x7F` statt `< 0x80` | rot: `TestEdmxPraefixAlphabet` |
| VD | X3 | Entscheidungsbyte CR | CR aus der Menge der Entscheidungsbytes entfernt | rot: `TestEdmxWurzel` |
| VE | X1 | positiver Typ unter `text/` auf `+xml` | `text/<x>+xml` kein XML-Typ | rot: `TestXMLTyp` |
| VF | X1 | Tabulator am Rand des Typs | `medienTyp` entfernt nur Leerzeichen | rot: `TestXMLTyp` |
| VG | X5 | drittes Byte des BOM | `0xEF 0xBB 0xBE` gilt als BOM | grün: Paket `model`, `record`, `record/capture` |
| VG2 | X5 | zweites Byte des BOM | `0xEF 0xBA` gilt als Anfang des BOM | grün: Paket `model` |
| VH | X5 | Byte nach `<!` | `<!e` gilt wie `<!-` | grün: Paket `model` |
| VI | X5 | Byte nach `<!-` | `<!-e` öffnet den Kommentar wie `<!--` | grün: Paket `model` |

VG wurde in drei Paketen gefahren (`model`, `services/record`, `services/record/capture`), VG2, VH und VI in `model`, dem Paket der Fänger X2 bis X9.

## Probe am gebauten Binary

Modus `record` mit `SERVICE_ROOT_PATH=/odata`, je Fall ein eigenes Datenverzeichnis; Version `2.0` über `SERVICE_ODATA_VERSION=2.0`. „Canary nicht gespeichert“ heißt: `grep -r` über das Datenverzeichnis samt Datenbank fand den Text nicht.

| Fall (Upstream auf `/$metadata`) | Client | Session | stderr | Import | `mock` |
|---|---|---|---|---|---|
| 4.0, `text/xml`, Wurzel `edmx:Edmx` | 200 `text/xml` | `complete` | — | 201 | 200 `application/xml`, byte-gleich |
| 2.0, `application/atom+xml`, Wurzel `edmx:Edmx` | 200 | `complete` | — | 201 | 200 `application/xml`, byte-gleich |
| 4.0, `application/xml` (Bestand) | 200 | `complete` | — | 201 | 200 `application/xml`, byte-gleich |
| 4.0, `TEXT/XML`, BOM, Deklaration, CRLF, Kommentar mit `->`, Anweisung mit `>` im Inhalt, Tabulator vor der Wurzel | 200 | `complete` | — | 201 | 200 `application/xml`, byte-gleich |
| 2.0, `application/atom+xml` mit `Content-Encoding: gzip` | 200 gepackt | `complete` | — | 201 | 200 `application/xml`, byte-gleich zum ungepackten Dokument |
| 4.0, `application/xml; charset=iso-8859-1` | 200 | `complete` | — | 422 | — |
| Atom-Feed mit Canary, `application/atom+xml` | 200, Feed | `incomplete` | `ODR-E2401` | 422 | Canary nicht gespeichert |
| HTML-Fehlerseite mit `DOCTYPE` und Canary, Status 500, `application/xml` | 500 | `incomplete` | `ODR-E2401` | 422 | Canary nicht gespeichert |
| `DOCTYPE` mit internem Teil und Canary vor `edmx:Edmx`, `application/xml` | 200 | `incomplete` | `ODR-E2401` | 422 | Canary nicht gespeichert |
| Kommentar von 17 000 Bytes mit Canary vor `edmx:Edmx` (Entscheidungsbyte hinter Byte 16 384) | 200 | `incomplete` | `ODR-E2401` | 422 | Canary nicht gespeichert |
| `image/svg+xml` mit Wurzel `edmx:Edmx` und Canary | 200 | `incomplete` | `ODR-E2401` | 422 | Canary nicht gespeichert |
| `text/xml`, Body endet im Namen (`<!-- Canary --><edmx:Edmx`) | 200 | `incomplete` | `ODR-E2401` | 422 | Canary nicht gespeichert |
| 4.0, `$metadata` als `text/xml`, dazu `/Products` als `application/atom+xml` mit Wurzel `edmx:Edmx` und Canary | 200, 200 | `incomplete` | `ODR-E2401` (einmal) | 201 | 200 `application/xml`, byte-gleich; Canary nicht gespeichert |

## Handbuch gegen Verhalten

| Satz des Handbuchs | am Binary |
|---|---|
| Schritt 3: XML-Typ als Content-Type, ohne `charset` oder mit `charset=utf-8`; `application/xml`, `text/xml`, Typen auf `+xml` unter `application/` und `text/` | ja: `text/xml`, `application/atom+xml`, `application/xml`, `TEXT/XML` importiert; `charset=iso-8859-1` 422; `image/svg+xml` nicht gespeichert |
| Schritt 3: Wurzel `Edmx` mit oder ohne Präfix; davor BOM, Leerraum, Deklaration, Anweisungen, Kommentare; Entscheidungszeichen in den ersten 16 384 Bytes | ja (Vorlauf-Fall, Grenzen-Fall, Ende im Namen) |
| Schritt 3: jede andere Antwort nicht gespeichert, auch Fehlerseite und `DOCTYPE`; `ODR-E2401`, Session `incomplete` | ja |
| Schritt 3 und Kapitel zu V2: im `mock` als `application/xml`, gleich unter welchem Typ aufgezeichnet | ja |
| Zeile `Bodies`: Atom oder anderes XML auf jedem anderen Pfad als `$metadata` nicht unterstützt | ja (`/Products` als Atom mit Wurzel `Edmx`: `ODR-E2401`, nicht gespeichert) |
| Kapitel zu V2: `$metadata` unter `application/atom+xml` gespeichert und importiert | ja, auch gepackt |
| Zeile `ODR-E6004`: kein XML-Typ, `charset` außer `utf-8`, nicht vollständig aufgezeichnet (Wurzel nicht `Edmx`) | Status 422 gesehen; den Code hat die Probe nicht ausgelesen |
| Folge für Version `4.0` (DoD Punkt 3): `text/xml` importierbar, `$metadata` ohne Wurzel `Edmx` nicht mehr gespeichert | beide Sätze stehen in Schritt 3 und der Zeile `Bodies`; am Binary bestätigt |

## Findings

| ID | Kategorie | Befund | Quelle | Pfad |
|---|---|---|---|---|
| V-1 | MEDIUM | `SPEC-118` Nr. 3 a sagt für den Vorlauf zu: das BOM sind genau die drei Bytes `EF BB BF`, ein `<!` ohne `--` dahinter ist ein Verstoß, „jedes andere Byte ist das Verstoßbyte“. Der Automat hat sechs Zustände, in denen diese Allaussage ein Byte verwirft: am Anfang, nach `EF`, nach `EF BB`, zwischen den Bausteinen, nach `<!`, nach `<!-`. `TestEdmxVorlaufAlphabet` führt das Alphabet in zwei davon (Anfang und zwischen den Bausteinen); in den vier anderen führt der Fänger ein oder zwei feste Bytes (`0x41` und `<` im BOM, `D`, `d`, `[`, `x` nach `<!`, `x` nach `<!-`). Je Zustand bleibt eine Mutation grün (VG, VG2, VH, VI). Maß: 4 von 6 Zuständen ohne Alphabet. Folge, wäre eine davon im Code: ein Body mit drei falschen Bytes vorn oder mit `<!e- … -->` vor der Wurzel ginge ungeschwärzt durch; die Wurzel `Edmx` bliebe Bedingung und ein echter Kommentar geht nach dem Vertrag ebenso ungeprüft durch, ein neuer Inhalt ginge also nicht in die Ablage, die Zusage `mismatch` stünde aber ohne Fänger. Dieselbe Klasse wie F-3 des Reviews; die Menge der Fix-Runde führt als Achse die Stellen zwischen den Bausteinen, nicht die Zustände, die `TestEdmxEnde` für F-1 schon aufzählt. | `AGENTS.md` §3.15, §3.17; `SPEC-118` Nr. 3 a | `src/hexagon/model/redaktor_edmx_test.go` · `func TestEdmxVorlaufAlphabet(t *testing.T) {`; `src/hexagon/model/redaktor.go` · `case edmxBom1:` bis `case edmxAusruf1:` |

## Übergabe

An den Implementer: V-1, als Klasse — das Alphabet (256 Bytes, Orakel aus der Grammatik von Nr. 3 a) in jedem Zustand, in dem Nr. 3 a ein Byte verwirft, also zusätzlich nach `EF`, nach `EF BB`, nach `<!` und nach `<!-`; der Bericht nennt die Menge mit ihren sechs Zuständen und eine Mutation an einem Element, das weder V-1 noch dieser Report nennt. An den Planner: Closure (§2 Punkt 6 bis 9, §7), die Ausgänge der Risiken in §6 (darunter die Zeile der Stufe `race` vor dem Slice und der Schreibweg F-7). An den Architect: F-6 (Wortlaut der Zelle), unverändert offen und nicht blockierend.
