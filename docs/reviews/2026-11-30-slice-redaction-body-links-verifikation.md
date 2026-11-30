# Verifikationsbericht: slice-redaction-body-links (URLs in Bodies und Name hinter `;`) — 2026-11-30

**Frage:** Ist gebaut, was Plan und DoD zusagen? Einmaliger Lauf, nichts repariert.

**Gegenstand:** Zweig `slice-redaction-body-links`, Stand `a7b1e7c5` (Basis des Blocks `297a7cf2`). Review `2026-11-30-slice-redaction-body-links-review`; F-1 und F-3 hat der User als „so lassen und im Handbuch sagen“ entschieden, F-2 ist behoben.

**Modell:** claude-sonnet-5-5 · **Entscheidungs-Bezug:** keine ADR im Slice; Vertrag `SPEC-118` Nr. 13, `SPEC-115` Nr. 4 und 8, `SPEC-041` Nr. 11, `LH-FA-14.a`, Lastenheft 0.16.0 `LH-FA-14` (Out-of-Scope) und `LH-QA-04`.

**Urteil:** Gegen den Wortlaut der URL-Regel und der Query-Redaction fand sich am gebauten Binary kein Weg, der einen gelisteten Wert speichert, und die Zellen aus `2026-11-29-redaction-audit` §4.1, Stufe 1 bis 3, stehen nicht im Klartext. Zwei Befunde gehen an den Planner: eine Form im Body bleibt klar, die weder bestätigte Grenze noch offene Frage ist (V-1), und das Weiterblättern bricht auch durch Änderungen am **Pfad** eines Links, was Spezifikation, Handbuch und Plan-Ziel anders sagen (V-2).

## DoD

| DoD-Punkt | Ergebnis | Beleg |
|---|---|---|
| 1 Redaction: URLs in Strings, Name hinter `;`, derselbe Match-Key, Rundlauf, je Zusage ein Test mit gesehener Mutation | erfüllt; die Ausnahmen beim Weiterblättern sind unvollständig benannt (V-2) | Proben am Binary (unten); alle in der Tabelle von §3 genannten Testnamen existieren; sieben eigene Mutationen, alle von einem Test in `make gates` oder den gefahrenen Paketen gefangen |
| 2 Canary und Matrix, Zahlen und Stand-Sätze | erfüllt | `test-security` in meinem `make gates` frisch grün; Literale der Matrix nachgerechnet: 513 geschwärzt, 41 verworfen, 37 Klartext (591), gleich in `harness/README.md` und `SPEC-041` |
| 3 Handbuch, `make handbuch-check` grün | erfüllt bis auf V-1 und V-2 | die im Punkt genannten Absätze und Zeilen sind berichtigt; `handbuch-check` grün (Stufe aus dem Cache) |
| Vertrag vor dem Code | erfüllt (abgehakt) | — |
| `make gates` grün | erfüllt | eigener Lauf rc=0 |
| Review-Report | erfüllt | liegt vor; F-1 und F-3 in §6 Nr. 8 und 9 mit Ausgang |
| Closure-Notiz, Beleg-Stand und Roadmap, Register, Risiko-Ausgänge, Paarungen | offen | Closure steht aus |

Größenmarke: `make groessenmarke` meldet Messung 2229 von Marke 2400, wie im Plan. Die Fix-Runde (`7fff6394..a7b1e7c5` unter `src/` und `tests/`) ändert allein einen Kommentar und eine neue Testdatei, wie §3 sagt.

## Sensoren

- `make gates` unter der Sperre auf `a7b1e7c5`: rc=0 (18:13 bis 18:15, Last 3,7 vorher, 7,4 nachher). **Aus dem Cache (`CACHED`):** die `RUN`-Schritte der Stufen `build`, `test`, `race`, `lint`, `handbuch` und `katalog`. Frisch liefen die Container-Läufe (`test-integration` mit 11 Stufen, `test-security`, `test-contract`, `test-determinism`, `test-image`) sowie `docs-check`, `a-check`, `groessenmarke` und `zeichen`.
- `test` mit `--no-cache-filter test`: rc=0, `pruefung test: ok`, Stufe 298 s.
- `race` mit `--no-cache-filter race`: rc=0, `pruefung race: ok`, Stufe 388 s.
- `make gegenproben` nicht gefahren; `handbuch-check` nicht ohne Cache gefahren.

**Laufzeit unter `-race`** (ein Lauf, Messender Verifier, 20 Kerne, Last 3,9 vorher und 8,0 nachher, eine zweite Linie arbeitete auf dem Host): `src/hexagon/model` 261,1 s, 58 % der Marke 450 s aus `SPEC-122` Nr. 5; `src/bootstrap` 338,2 s, 75 %. Der Implementer maß 234,4 s und 321,5 s. Beide Pakete liegen unter der Marke, kein Befund. Einen Zuwachs durch den Slice belegt ein Lauf je Seite nicht; ob die CI unter der Marke bleibt, ist nicht gemessen.

## Proben am gebauten Binary

Binary im Container aus dem Quellstand gebaut, eigener Upstream, Container ohne Netz und ohne Mount, `record`, `close`, `import`, `replay`; gesucht in jeder Datei unter `DATA_DIR` (außer `admin.token`) und in beiden Strömen. Gegenproben mit nicht gelisteten Namen werden gefunden. Dasselbe Programm lief für Weiterblättern und Import gegen das Binary der Basis `297a7cf2`.

**Nicht im Klartext** (Formen jenseits der im Review genannten, die Zeichenformen je in Antwort, Anfrage und `$value`): Benutzerangabe mit `[ ]`, NBSP oder U+2028, schemarelativ und hinter `jdbc:postgresql://`; Name hinter einem Begrenzer und `&` sowie hinter `>`; eigene Namen mit `;`, `/`, `@` und `%24`; BOM vor JSON, zwei Wurzeln, Syntaxfehler hinter der Angabe; `gzip`; Abbruch der Antwort mitten in Benutzerangabe und Wert; Fehlerantwort 500; `charset=utf-16`, `text/json`, `$count` mit URL, `%24value`; `Location` an `304`; in der Query der Anfrage `;` in `$orderby`, `$expand` und `$compute` und das Ende der Ausnahme am `&`.

**Audit §4.1, Stufe 1 bis 3** (102 Zellen):

| Zellen | Ergebnis |
|---|---|
| `$batch` als JSON: `url`, `Authorization`, `Cookie` in der Anfrage, `Set-Cookie` und `location` in der Antwort (5) | nicht im Klartext |
| `password` und `secret` als Einzel-Property und komplexe Property in Anfrage und Antwort, `$value` in der Antwort (7) | nicht im Klartext |
| `@odata.context`, `nextLink`, `deltaLink`, `id`, `readLink`, `editLink`, `navigationLink`, `associationLink`, `mediaReadLink`, `mediaEditLink`, `Orders@odata.nextLink`, `__next`, `__delta`, `uri`, je auch unter `d.__metadata`; je Benutzerangabe, Query, Fragment (42) | nicht im Klartext |
| `Location`, `Content-Location`, `Link`, `Refresh`, `OData-EntityId`, `OData-Location`, `Referer`, `X-Original-URL`; Anfrage und Antwort; je Benutzerangabe, Query, Fragment (48) | nicht im Klartext |

**Handbuch-Sätze, am Binary bestätigt:** `ODR-E5008` ohne und 200 mit `REPLAY_REDACTED_BODIES=true`; die Folgeanfrage trifft mit `[REDACTED]` wie mit `%5BREDACTED%5D` und trägt dann `X-Recorder-Match-Redacted`; ein `POST` mit anderem Geheimnis im Body trifft; die dokumentierten Ausnahmen (gelisteter Name hinter einem zweiten `?`, auch in `$search`; `??token`; Benutzerangabe in der Query; Filter in der Form einer Angabe) sind `ODR-E5001`; steht beides im Wert eines gelisteten Namens, trifft die Anfrage; nach `import` endet die Kette bei den Ausnahmen `seite_fehlt` (`partial`, an der Basis `proven`); verschiedene Werte unter Schlüsseln, die sich nur im Code oder nur in der Benutzerangabe unterscheiden, sind `ODR-E6101`, gleiche Werte eine Entity; eine einzelne Entity, über den Schlüssel gelesen, importiert wie an der Basis; `&amp;token=` hinter `?` wird ersetzt, ohne `?` bleibt es; `#/access_token=`, `#!access_token=`, die Angabe hinter zwei Backslashes oder einem `/` und Leerraum im Namen in `Location` bleiben stehen.

**Weiterblättern, `Location` und `Link`** (offene Angabe in §6 Nr. 8: „gelesen, nicht gemessen“): sie brechen ebenso. `Location` mit `returnUrl=/cb?token=`, mit `cb=//u@host` in der Query und mit `&Code=` im Schlüssel sowie `Link` mit `returnUrl=/cb?token=` und mit `//…@` im Pfad: die Anfrage zum ausgelieferten Wert ist `ODR-E5001`. Das Binary der Basis verhält sich bei diesen Headern gleich; der Slice hat es dort nicht verursacht. Die Kontrolle `?s=3&token=` trifft.

## Eigene Mutationen

Wegwerfkopie im Container ohne Mount; Elemente, die Review und Plan nicht nennen. Gefahren: URL-Tests von `src/hexagon/model`, die Pakete `record/capture`, `replay`, `baselineimport` und die Link-Tests unter `tests/integration`.

| Mutation | Ergebnis |
|---|---|
| Pipeline ohne `Parameter` allein für die Anfrage | rot: `TestAufnahmeParameter` |
| Pipeline ohne `Parameter` allein für `$value` | in diesen Paketen und in `src/bootstrap` grün; rot in `TestSicherheitMatrix` (Zellen M13, `make test-security`) |
| `?` in einem ersetzten Wert erlaubt dem `;` dahinter keinen Namen | rot: `TestRedigiereBodyURLSemikolon`, `TestURLRegelParameter` |
| `#` zählt nicht für den Namen hinter `;` | rot: dieselben |
| `$value`: das Ende schließt den URL-Leser nicht | rot: `TestRedigiereBodyURLText` |
| `$value`: Änderung nie gemeldet | rot: `TestRedigiereBodyURLText`, `TestRedigiereBodyURLZerlegung` |
| JSON: Änderung allein vom letzten String | rot: `TestRedigiereBodyURLStellen`, `TestRedigiereBodyURLWiederholung`, `TestAufnahmenUnabhaengig` |

## Befunde

| ID | Kategorie | Befund | Quelle |
|---|---|---|---|
| V-1 | MEDIUM | **Leerraum am Namen in einer Adresse im Body oder in `$value`: der Wert steht im Klartext.** Am Binary je in Antwort, Anfrage und `$value`: `Links?a=1&password =W`, `Links?a=1& token=W`, `…/p? access_token=W`, Tabulator vor `=`, Zeilenumbruch zwischen `&` und `token=` (umgebrochene URL). Die Regel folgt dem Vertrag (ein Begrenzer verwirft den Namen, `SPEC-115` Nr. 8 c). Out-of-Scope nennt Leerraum im Namen allein für **Kopfzeilen** und für Body-Inhalte allein den **Rest eines Werts**; `SPEC-115` *Ungeprüft*, die bestätigten Grenzen und Matrix M18 führen die Form nicht, und Nr. 25 bis 27 sind es nicht. Das Handbuch nennt „in Headern der Wert hinter einem Parameternamen mit Leerraum“; wer das liest, hält Bodies für geschützt. Lesart dagegen: ein solcher String ist Freitext oder trägt einen nicht genannten Namen; für Kopfzeilen steht trotzdem ein eigener Punkt im Lastenheft. | `LH-FA-14`, `LH-QA-04`, `LH-RB-04`; `SPEC-115` Nr. 8 c |
| V-2 | MEDIUM | **Das Weiterblättern bricht auch durch Änderungen am Pfad eines Links.** (a) Ein `&` mit gelistetem Namen im Pfad: `/odata/Customers('M&Code=5')/Orders?$skiptoken=2` wird als `/odata/Customers('M&Code=[REDACTED]` ausgeliefert, Rest und Query sind weg; ebenso `Sub('v&key=1')`. (b) `//…@` im Pfad: `/odata//Users('a@b.example')/Orders?$skiptoken=2` wird `/odata//b.example')/Orders?$skiptoken=2`. Alle: Folgeanfrage `ODR-E5001`; an der Basis trifft jeder dieser Body-Links mit 200. `SPEC-118` Nr. 13 sagt, die Anfrage treffe, soweit die Regel die **Query** allein wie `SPEC-115` Nr. 4 ändert (bei (b) ist die Query unverändert); das Handbuch sagt „blätterst du wie beim Aufzeichnen weiter“ und nennt als Ausnahme allein Adressen „in der Query des Links“; Plan §1 nennt allein §6 Nr. 8. §4 führt den Verlust des Weiterblätterns als Frage an den User, entschieden ist er nur für die Query. Bei `Location` und `Link` besteht dasselbe schon an der Basis, und weder Handbuch noch `SPEC-115` nennen dort den Verlust. Die Formen sind selten (gelisteter Name hinter `&` im Pfad, doppelter Schrägstrich vor einem `@`); ein neu gespeichertes Geheimnis entsteht nicht. | `LH-FA-14`, `LH-FA-04`, `LH-RB-04`; `SPEC-118` Nr. 13; `SPEC-115` Nr. 8 a und b |
| V-3 | LOW | Nennt die Antwort `@odata.count` und fallen zwei Entities mit gleichen Werten zusammen, ist die Collection nach `import` `partial` (`anzahl_abweichend`); die Basis meldete `complete`. Das Handbuch sagt allein „bleibt nur eine Entity“. §6 Nr. 9 hatte den Fall ohne `@odata.count` gelesen, nicht gemessen; er ist bestätigt (`complete`). | `LH-FA-18`, `LH-FA-11`, `LH-RB-04` |
| V-4 | INFO | Ein **kodierter** Leerraum am Namen (`access_token%20=`; in der Query der Anfrage auch `+token=`) bleibt im Klartext, in Body, `$value` und `raw_query`. Nach dem Wortlaut ein nicht genannter Name; gehört in dieselbe Frage wie V-1. | `LH-FA-14`; `SPEC-115` Nr. 4 |

## Plan gegen Code

- §3 *Plan* und Diff stimmen: Redaktor, Pipeline, Replay, Verdrahtung, Matrix, Handbuch, Spezifikation; unter `baselineimport` allein ein Test.
- Tabelle *Zusage · Fänger*: Testnamen vorhanden. Für die Pfad-Formen aus V-2 gibt es keine Zeile, weil der Vertrag sie nicht nennt.

## Übergabe

- V-1 und V-4 an den Planner: Frage an den fachlichen Owner (bestätigte Grenze mit Handbuch-Satz oder härten), Adresse nach `AGENTS.md` §3.13.
- V-2 an den Planner (Rückkante Plan §4) und den Architect: Sätze in `SPEC-118` Nr. 13 und im Handbuch, auch für `Location` und `Link`, oder Härtung.
- V-3 an den Implementer bei der nächsten Berührung des Handbuch-Absatzes.
- Die Messung, die §5 vom Verifier verlangt, steht oben. Der Lasttest `abnahme` und `make gegenproben` sind nicht Teil dieses Laufs.
