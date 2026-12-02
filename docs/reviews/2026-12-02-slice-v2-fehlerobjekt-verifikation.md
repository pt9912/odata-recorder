# Verifikation: slice-v2-fehlerobjekt — 2026-12-02

**Frage:** Bauen wir es richtig? Geprüft gegen den Plan (DoD, Tabelle G1 bis G10 und N1 bis N3, Raster und Zusatztabelle in §6) und die Spezifikation, nicht gegen den Bedarf.

**Gegenstand:** Zweig `slice-v2-fehlerobjekt` bei `897039e4` (enthält `main` `3f863dea`); Produktcode in `src/adapters/driving/httpodata/` (`server.go`, `fehler.go`, `antwort.go`) und `src/bootstrap/` (`fehlerform.go`, `lebenszyklus.go`, `version.go`).
**Rolle:** Verifier, ein Lauf · **Modell:** claude-opus-5-5.

**Eingang:** Plan `slice-v2-fehlerobjekt` (§1 bis §6, Mutations-Tabelle und Raten des Implementers in §3, Messung in §4), Review `2026-12-01-slice-v2-fehlerobjekt-review` (F-1 bis F-7), Architect `27f5b47f` (F-2, F-3, F-4), `SPEC-006`, `SPEC-136` Nr. 8, `SPEC-139` Nr. 11 b und e, `SPEC-170` Nr. 2, `SPEC-172` Nr. 6 e und g, `SPEC-195` Nr. 4, [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md), die Abschnitte `Fehlerantworten` (Kapitel zu V2) und `Fehlerbilder beim Aufzeichnen und Wiedergeben` des Handbuchs, das Log `make gates` des Implementers nach der Fix-Runde.

## Verdikt

**Konform.** Kein HIGH, kein MEDIUM. Am gebauten Binary trägt jede Fehlerantwort unter dem Root des V2-Service im Modus `mock` die Form von V2 mit Kennzeichen, `HEAD` ohne Body, und alles außerhalb der Menge (V4-Service daneben, Pfad ohne Service, `/v2#f`, absolute Form, `replay`, `record`) die gemeinsame Form; der V4-Service antwortet neben dem V2-Service byte-gleich wie allein. Die Review-Befunde F-1 bis F-4 sind geschlossen, F-5 und F-7 im Handbuch nachgezogen. Sechs eigene Mutationen an Elementen, die Plan und Review nicht nennen, sind rot, die nebenläufige in 10 von 10 Prozessen. `make gates` ist grün mit frischen Stufen `test` und `race`. Offen bleiben zwei INFO (V-1, V-2); offen sind die Closure-Pflichten des Planners (§2 Punkt 6 bis 9, §7) und die Ausgänge der Risiken in §6.

## Eigene Läufe

Eigene Images, aus dem Worktree gebaut: `v2err-verifier:source` (Stufe `source` des `Dockerfile`) und `v2err-verifier:race` (das gepinnte `RACE_IMAGE` mit Quellstand und Modulen aus `v2err-verifier:source`, Build-Cache vorgewärmt). Je Lauf ein Container ohne Netz und ohne Mount, `--memory=4g --memory-swap=4g --cpus=4`, Mutation per `docker cp` und `sed` allein in der Kopie im Container, jeder Lauf unter der Sperre des Hosts. Auf dem Host lief keine Toolchain; `make gates` und `make gegenproben` sind nicht gefahren (Auftrag).

| Lauf | Ergebnis |
|---|---|
| Probe am gebauten Binary (`go build ./src/bootstrap/main`, `start` über Umgebungsvariablen, Anfragen roh über `nc`), Modi `mock` mit V2 und V4 nebeneinander, `mock` mit V4 allein, `replay`, `record` | 40 Anfragen: 37 im ersten Lauf wie erwartet, drei ohne Antwort (V-2), diese in der Nachprobe mit offener Schreibseite wie erwartet (Abschnitt unten) |
| Nullprobe ohne Mutation: `TestFehlerform*` in `httpodata` und `bootstrap`, `-count=1` | grün |
| Eigene Mutationen VA bis VF | je rot im erwarteten Fänger (Abschnitt unten) |

**Beleg `make gates`** (Log des Implementers `gates-fix.log`, geschrieben nach `897039e4`; danach kein Commit im Zweig, Arbeitsbaum sauber): Exit 0. Frisch gelaufen sind die Stufe `test` (`pruefung test: ok` nach 288,4 s) und die Stufe `race` (`pruefung race: ok` nach 366,3 s; `src/adapters/driving/httpodata` 49,3 s, `src/bootstrap` 326,3 s, `tests/integration` 121,0 s), dazu `build`, `handbuch` (`pruefung handbuch: ok`), `katalog` (`katalog: ok`), `lint`, die elf Stufen von `test-integration`, `test-determinism` (100 Läufe, 0 abweichend), `test-contract`, `test-security`, `test-image`, `migration-check`, `schema-check`, `docs-check`, `workflow-check`, `baseline-verify`, `groessenmarke` (Messung 740 von Marke 1600) und `zeichen`. Aus dem Cache (`CACHED`) kamen `deps`, die zwei Kopien der Stufe `source` (derselbe Quellstand lag schon gebaut vor), die Bauschritte der Prüfwerkzeuge `pruefung` und `katalog-bin` und beim zweiten Bezug durch `handbuch` die Stufe `build`. Der Slice ändert Code und Tests; `test` und `race` liefen frisch, ein Lauf mit `--no-cache-filter` ist nicht nötig. Die Größenmarke ist nachgerechnet: `git diff --numstat cc803ce0..897039e4` über die neun Pfade des Blocks ergibt 740.

## DoD

| Punkt | Urteil | Beleg |
|---|---|---|
| 1. Jede Fehlerantwort der Menge trägt am V2-Service im Modus `mock` die Form von V2 mit `Content-Type` und Kennzeichen; Status, Code, Korrelations-ID bleiben, `HEAD` ohne Body; Schleife über die Menge, je Zusage eine rote Mutation | erfüllt | `TestFehlerformStellen` (vier Stellen × `GET`, `HEAD` × ohne Funktion, `ok` falsch, `ok` wahr), `TestFehlerformPfad` (17 Formen des Request-Targets), `TestFehlerformJeCode` (Adapter und Root, Schleife über `model.AlleCodes`), `TestFehlerformZuordnung` (25 Fälle), `TestFehlerformJeModus` (10 Läufe von `Build`), `TestFehlerformGleichzeitig`; Mutations-Tabelle des Implementers (36 Zeilen); eigene Mutationen unten; Probe am Binary |
| 2. Nichts anderes ändert sich: V4 (auch neben V2), Admin-Schnittstelle, Betriebsarten außerhalb des Vertrags byte-gleich | erfüllt | Probe: V4 neben V2 byte-gleich wie V4 allein (sechs Anfragen, Kopf und Body bis auf `Date` und Korrelations-ID), `replay` und `record` in der gemeinsamen Form; der Weg mit `ok` falsch ist im Code der vorige (`json.Marshal`, `application/json`), `TestFehlerformStellen` vergleicht ihn mit dem Weg ohne Funktion; der Diff berührt `src/adapters/driving/admin/` nicht; `TestV2NebenV4`, `TestV2Replay`, `TestV2Methoden` mit `v2GemeinsamesObjekt` |
| 3. Doku: Handbuch-Satz mit Form und Folge (`target` entfällt), *Stand*-Sätze entfallen; `make handbuch-check` und `make katalog-check` grün | erfüllt | Handbuch gegen Verhalten (Abschnitt unten); die *Stand*-Sätze in `SPEC-006`, `SPEC-136` Nr. 8 und `SPEC-170` Nr. 2 sind entfernt, `SPEC-139` Nr. 11 e verweist auf Entscheidung und Folge; beide Gates grün im Log |
| 4. `make gates` grün | erfüllt | Log des Implementers, siehe oben |
| 5. Review mit Report | erfüllt | `2026-12-01-slice-v2-fehlerobjekt-review`; Befunde unten |
| 6 bis 9. Closure-Notiz, Register, Ausgänge der Risiken, Paarungen | offen | Closure des Planners; §7 ist leer, die Häkchen in §2 fehlen, jedes Risiko in §6 trägt noch *offen* |

## Review-Befunde

| Befund | Stand | Beleg |
|---|---|---|
| F-1 (MEDIUM, Pfad wie `Anfrage.Pfad` nur in Pfadform geprüft) | geschlossen | `TestFehlerformPfad` liest 17 Formen über `http.ReadRequest` wie der Server; M1 des Reviews (`r.URL.EscapedPath()`) und `r.URL.Path` sind beim Implementer rot; eigene Mutation VF an einem weiteren Element rot. Am Binary: absolute Form, `/v2#f`, `/v2#f?x=1`, `//v2/Products`, `/V2/Products`, `/v2%2FProducts`, `/v2x/Products`, `OPTIONS *` in der gemeinsamen Form, `/v2/./Products` und `/v2/a?b#c` in der Form von V2, jeweils mit der Zuordnung des Mock (`ODR-E5005` genau dort, wo die gemeinsame Form gilt) |
| F-2 (LOW, Zuordnung zweimal ohne Fänger der Gleichheit) | geschlossen als akzeptiertes Negativ | §3 *Umsetzung, die der Vertrag offen lässt*: Grund, Folge im Betrieb und Maß (0 von 85 Fällen vergleichen beide Seiten); die Evidenz an `BEO-REPO/regel-in-zwei-adaptern-ohne-sensor` trägt die Closure. Am Code gelesen: `unterFormRoot` und `formDienstFuer` gleichen `unterRoot` und `dienstFuer` des Mock in jeder Bedingung (Root `/`, gleich, Präfix mit `/`, längster Root) |
| F-3 (LOW, `SPEC-139` Nr. 11 b) | geschlossen | Architect `27f5b47f`: die zwei Ableitungen aus dem gewählten Satz zählen zur einen Stelle der Wahl; `TestVersionLiteraleAnEinerStelle` führt `v2FormFuerSatz` mit einem Zugriff |
| F-4 (LOW, Plan nannte die abgelöste ADR) | geschlossen | §6 *Ort der Version* nennt [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md). Gegen sie gelesen: kein Port, kein Modell und kein Dienst unter `src/hexagon/` geändert, die Wahl steht allein im Root (`version.go`, `fehlerform.go`), der Adapter nennt keine Version (er reicht `d.ContentType` und `d.Kennzeichen` durch), der V4-Pfad bleibt byte-gleich (Bedingung b). Den Ausgang in §6 setzt der Planner |
| F-5, F-7 (INFO) | nachgezogen | Das Handbuch nennt `/v2#f` und die absolute Form mit der gemeinsamen Form und `DataServiceVersion` immer `2.0` als Folge (`73333321`); am Binary bestätigt |

## Zusage · Fänger gegen den Vertrag

Die Tabelle G1 bis G10 deckt jeden Satz von `SPEC-136` Nr. 8 (*Fehlerform je Pfad*, *Wer sie setzt*) und jede Zelle des Rasters in §6; die Zusatztabelle führt jeden Modus. Die Negative N1 bis N3 nennen Grund und, wo es eine gibt, die Folge; N1 nennt sein Maß (2 von 3 Betriebsarten). G10 (`nebenläufig`) ist beim Implementer für zwei Mutationen 10 von 10 Prozessen rot; eine dritte Form eines Zustands ohne Sperre ist hier gemessen (VE).

Eigene Mutationen, je eine an einem Element, das Plan und Review nicht nennen (§3.17; je ein Lauf von `go test -count=1`, VE mit `-race`):

| Nr. | Zeile | Element | Mutation | Ergebnis |
|---|---|---|---|---|
| VA | G6 | Pfad gleich dem Root | `unterFormRoot` ohne `pfad == root` | rot: `TestFehlerformZuordnung` (`gleich dem Root`, `V2 gleich`) |
| VB | G1 | Wert des Kennzeichens | `h.Add(d.Kennzeichen.Name, "2.0")` statt des Werts der Darstellung | rot: `TestFehlerformStellen`, alle vier Stellen × `GET`, `HEAD` |
| VC | G5 | Verdrahtung im Root (nicht die Prüfung in `fehlerform`) | `lebenszyklus.go` übergibt `modusMock` statt `h.k.Modus` | rot: `TestFehlerformJeModus` (`record` und `replay` mit V2) |
| VD | G4 | `Content-Length` bei `HEAD` in der Form der Funktion | bei `HEAD` Länge 0 statt der Länge des Body | rot: `TestFehlerformStellen`, vier Stellen × `HEAD` |
| VF | G3 | Request-Target ohne Query (Root `/`) | `/` am Ende des Request-Targets abgeschnitten | rot: `TestFehlerformPfad` (`Root`) |
| VE | G10 | geteilter Zähler ohne Sperre in der gelieferten Funktion | `n++` auf eine Variable des Abschlusses | rot in 10 von 10 Prozessen (`go test -race -count=1 -run '^TestFehlerformGleichzeitig$'`), je Prozess 3 Meldungen `DATA RACE`; Last des Hosts vor dem Lauf 2,7 (Mittel über eine Minute), 4 CPU des Containers, gemessen vom Verifier; die Nullprobe ohne Mutation ist die Stufe `race` des Gate-Laufs (grün) und 0 von 10 beim Implementer |

## Probe am gebauten Binary

Modus `mock`, `SERVICES_FILE` mit `/v2` (Version `2.0`) und `/v4` (Version `4.0`), leeres `DATA_DIR`, Anfragen roh über `nc`; `Date` und Korrelations-ID normiert.

| Anfrage | Antwort |
|---|---|
| `GET` und `HEAD` `/v2/Products`, `/v2`, `/v2/`, `/v2/./Products` ohne Workspace | `400` `ODR-E5003` in der Form von V2, `Content-Type: application/json;charset=utf-8`, Kennzeichen `2.0`, `Content-Length: 116`, `HEAD` ohne Body mit derselben Länge |
| `GET /v2/$metadata`, `GET` und `HEAD` `/v2/Products` mit unbekanntem Workspace | `404` `ODR-E7001` in der Form von V2 (`Content-Length: 82`) |
| `DELETE /v2/Products(1)` | `501` `ODR-E6006` in der Form von V2 |
| `GET` und `HEAD` `/v2/Products#f`, `GET /v2?x=1#f`, `GET /v2/a?b#c` | `400` `ODR-E5006` in der Form von V2 |
| `GET /v2#f`, `GET /v2#f?x=1` | `400` `ODR-E5006`, gemeinsame Form mit `target`, ohne Kennzeichen |
| `GET http://x/v2/Products`, `//v2/Products`, `/V2/Products`, `/v2%2FProducts`, `/v2x/Products`, `/nichts`, `OPTIONS *` | `404` `ODR-E5005`, gemeinsame Form, ohne Kennzeichen |
| zwei Anfragen auf `/v2` auf einer Verbindung | je eine Kopfzeile `Dataserviceversion: 2.0` |
| `/v4`: `GET` und `HEAD` ohne Workspace, `GET` mit unbekanntem Workspace, `GET` mit `#`, `POST` mit unbekanntem Workspace | gemeinsame Form ohne Kennzeichen; byte-gleich derselben Anfrage an einen Prozess mit V4 allein |
| Modus `replay`: `GET`, `HEAD`, `POST` und `#` unter `/v2` | gemeinsame Form ohne Kennzeichen (`ODR-E5003`, `ODR-E5006`) |
| Modus `record`, Upstream fehlt: `GET /v2/Products`, `GET /v2/Products#f` | `502` `ODR-E4001` und `400` `ODR-E5006` in der gemeinsamen Form |

Nicht am Binary erreicht: `503` beim Herunterfahren und `500` `ODR-E9001` (beide hält `TestFehlerformStellen`), `404` `ODR-E6008` mit Daten (hält `TestV2NebenV4` und `TestV2Methoden` byte-genau).

## Handbuch gegen Verhalten

| Satz des Handbuchs | am Binary |
|---|---|
| Form von V2 mit `Content-Type: application/json;charset=utf-8` und `DataServiceVersion: 2.0` im Modus `mock` unter dem Root eines V2-Service | ja; der Name steht auf der Leitung als `Dataserviceversion` (V-1) |
| Beispiel `{"error":{"code":"ODR-E6008","message":{"lang":"de","value":"Entity or entity set not found"}}}` | Form und Meldung gleich der des Codes; `ODR-E6008` selbst tragen `TestV2NebenV4` und `TestV2Methoden` |
| `/v2/Products#f` und `/v2?x=1#f` Form von V2, `/v2#f` und `http://host/v2/Products` das Objekt mit `target` | ja |
| `503` beim Herunterfahren in der Form von V2 | am Binary nicht erreicht; `TestFehlerformStellen` (Stelle *Herunterfahren*) |
| Status, Code und `X-Correlation-Id` wie in den anderen Modi, kein `target` | ja |
| `record`, `replay` und Pfad ohne Service: Objekt mit `code`, `message`, `target`, `application/json`, ohne `DataServiceVersion` | ja |
| `HEAD`: kein Body, Status und `X-Correlation-Id` (Abschnitt *Fehlerbilder*) | ja; `Content-Length` gleich der von `GET` |

## Findings

| ID | Kategorie | Befund | Quelle | Pfad |
|---|---|---|---|---|
| V-1 | INFO | Das Kennzeichen steht auf der Leitung als `Dataserviceversion: 2.0` (kanonisierter Name aus `Header.Add`); Handbuch und `SPEC-172` Nr. 6 g schreiben `DataServiceVersion`. Namen von Kopfzeilen gelten ohne Unterschied der Schreibweise (RFC 9110 §5.1), die Erfolgsantworten tragen den Namen ebenso (Review F-6). Ein Client, der den Namen byteweise vergleicht, findet ihn nicht. | `SPEC-172` Nr. 6 g | `src/adapters/driving/httpodata/fehler.go` · `h.Add(d.Kennzeichen.Name, d.Kennzeichen.Wert)` |
| V-2 | INFO | Busybox-`nc` schließt nach dem Senden die Schreibseite. In der ersten Probe blieben drei Anfragen ohne Antwort, die eine Abfrage der Ablage oder des Upstreams brauchen; mit offener Schreibseite antworteten dieselben Anfragen wie erwartet. Das passt zum Abbruch des Clients nach `SPEC-136` Nr. 9 a (kein Fehlerobjekt). Kein Befund am Produkt; genannt, weil die Probe des Reviews dieselbe Form nutzt und ihr Ergebnis vom Zeitpunkt abhängt. | `SPEC-136` Nr. 9 a | — |

## Übergabe

An den Planner: Closure (§2 Punkt 6 bis 9, §7), die Ausgänge der Risiken in §6 (für *Ort der Version* siehe F-4 oben), die Evidenz zu F-2 an `BEO-REPO/regel-in-zwei-adaptern-ohne-sensor`; Nr. 55 der offenen Entscheidungen bleibt beim User und ist nicht blockierend. Nichts an den Implementer.
