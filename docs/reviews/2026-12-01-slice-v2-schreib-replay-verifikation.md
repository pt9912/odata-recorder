# Verifikation: slice-v2-schreib-replay — 2026-12-01

**Frage:** Bauen wir es richtig? Geprüft gegen den Plan (DoD, Tabelle R1 bis R9 und N1, Raster und Zusatztabelle in §6) und die Spezifikation, nicht gegen den Bedarf.

**Gegenstand:** `git diff 9fafdb80..e8b8bb00` (Zweig `slice-v2-schreib-replay`, enthält `main` `9fafdb80`; Produktcode allein die Vorgabe in `src/bootstrap/konfig_werte.go`, Commit `dd0e2d80`).
**Rolle:** Verifier, ein Lauf · **Modell:** claude-opus-5-5.

**Eingang:** Plan `slice-v2-schreib-replay` (§1 bis §6, Berichte des Implementers in §3), Review `2026-12-01-slice-v2-schreib-replay-review` (F-1 bis F-5), `SPEC-116` Nr. 5, `SPEC-121` Nr. 4, `SPEC-061`, `LH-FA-05.a`, `SPEC-110` Nr. 1 und 6, `SPEC-117`, `SPEC-118` Nr. 3, der Abschnitt `Schreibzugriffe aufzeichnen und abspielen` und die Tabelle der Konfiguration im Handbuch, das Log `make gates` des Implementers nach der Fix-Runde.

## Verdikt

**Konform.** Kein HIGH, kein MEDIUM. Am gebauten Binary verhält sich der Dienst, wie Spezifikation und Handbuch sagen, auch mit zwei Aufzeichnungen unter verschiedenen Listen in einem Datenverzeichnis (36 von 36 Prüfungen). Die Befunde F-1 bis F-3 des Reviews sind geschlossen; F-4 ist bewertet: der Handle aus `bootstrap.Build` trägt die DoD (unten). `make gates` ist grün mit frischen Stufen `test` und `race`. Offen bleiben ein LOW (V-1, Folge im Betrieb nur im Vertrag) und zwei INFO; keiner hält den Slice auf. Offen sind die Closure-Pflichten des Planners (§2 Punkt 6 bis 9, §7).

## Eigene Läufe

Zwei Container aus einem eigenen Image der Stufe `deps` (`odata-recorder:v2rep-verifier-deps`, aus dem Worktree gebaut), ohne Netz, `--memory=4g --memory-swap=4g --cpus=4`, je Lauf unter der Sperre des Hosts; der Baum aus `git archive e8b8bb00` per `docker cp`, Mutationen allein in Kopien im Container. Auf dem Host lief keine Toolchain; `make gates` und `make gegenproben` sind nicht gefahren (Auftrag). Alle Fänger sind deterministisch, ohne Nebenläufigkeit: je Mutation ein Lauf von `go test -count=1` über `TestKonfigDefaults`, `TestKonfigVaryVorgabe`, `TestAdminInspektionVerdrahtet`, `TestVaryMethode…` und `TestSchreib…`.

| Lauf | Ergebnis |
|---|---|
| ohne Mutation | `src/bootstrap` und `tests/integration` grün |
| Probe am gebauten Binary (`go build ./src/bootstrap/main`, Start mit `start` über Umgebungsvariablen) | 36 von 36 Prüfungen wie erwartet, kein Kennwort im Datenverzeichnis (Abschnitt unten) |
| Eigene Mutationen V2, V7, V8 | je rot im erwarteten Fänger (Abschnitt unten) |

**Beleg `make gates`** (Log des Implementers nach der Fix-Runde, Zweig mit `e8b8bb00`): Exit 0. Frisch gelaufen sind die Stufe `test` (`pruefung test: ok` nach 309,1 s) und die Stufe `race` (`pruefung race: ok` nach 395,3 s; `tests/integration` 121,9 s, `src/bootstrap` 354,5 s), dazu `build`, `handbuch`, die elf Stufen von `test-integration`, `migration-check`, `docs-check`, `groessenmarke` (Messung 680 von Marke 1400) und `zeichen`. Aus dem Cache (`CACHED`) kamen die Basisschichten und die Stufe `pruefung` des Prüfwerkzeugs (Eingaben unverändert gegenüber einem früheren grünen Lauf). Der Slice ändert Code und Tests; `test` und `race` liefen frisch, ein Lauf mit `--no-cache-filter` ist deshalb nicht nötig. Die Größenmarke ist nachgerechnet: `git diff --numstat cd943c8d..e8b8bb00` über die fünf Pfade des Blocks ergibt 676 Einfügungen und 4 Löschungen, 680.

## DoD

| Punkt | Urteil | Beleg |
|---|---|---|
| 1. Weiterleitung der drei Header, Werte unverändert, Name kanonisch, auch `POST` mit leerem Body | erfüllt | `TestSchreibWeiterleitung` (12 Fälle, drei Namen × vier Formen, alle ohne Body); eigene Mutation V2 macht genau diese 12 Fälle rot; Probe am Binary: der Upstream sieht `POST MERGE`, `POST PUT`, `POST merge` und `POST DELETE` ohne Body |
| 2. Aufzeichnen und Abspielen am Handle, je Anfrage ihre Antwort; vorhandene Aufzeichnungen und eigene Listen | erfüllt | `TestSchreibRundlauf` (R7), `TestSchreibAeltereAufzeichnung` und `TestSchreibGemischterBestand` (R8), `TestVaryMethodeEigeneListe` (R4); Probe am Binary mit gemischtem Bestand (unten) |
| 3. Handbuch und Test der Schwärzung eines Kennworts in Insert und Upsert | erfüllt bis auf V-1 (LOW) | Abschnitt `Schreibzugriffe aufzeichnen und abspielen` nennt jeden Gegenstand der DoD; `TestSchreibKennwort` (R9); Probe: kein Kennwort im Datenverzeichnis, Insert mit wiederholtem Kennwort `422` `ODR-E5008` |
| 4. `make gates` grün | erfüllt | Log des Implementers, siehe oben |
| 5. Review mit Report | erfüllt | `2026-12-01-slice-v2-schreib-replay-review`; F-1 bis F-3 geschlossen (unten) |
| 6 bis 9. Closure-Notiz, Register, Ausgänge der Risiken, Paarungen | offen | Closure des Planners; §7 ist leer, die Häkchen in §2 fehlen |

## Probe am gebauten Binary

Eigener Upstream im Container: er antwortet je Anfrage mit laufender Nummer, Methode und den Werten der drei Header; ein Insert erhält den Body der Anfrage samt Kennwort zurück. Ein Datenverzeichnis, zwei Aufzeichnungen nacheinander, je mit `$metadata`, Session beenden, Import, Workspace:

- **alt**, aufgezeichnet mit `MATCH_VARY_HEADERS=Accept,OData-Version,Content-Type,If-Match,Prefer`;
- **neu**, aufgezeichnet ohne Angabe (Vorgabe).

Je Aufzeichnung neun Anfragen: Insert mit `password`, getunneltes `MERGE` und getunneltes `PUT` über `X-HTTP-Method` mit gleicher Adresse und gleichem Body, `merge` über `x-method-override` (Name klein), `DELETE` über `X-HTTP-Method-Override` als `POST` ohne Body, ein echtes `MERGE` als Methode, `PUT`, `DELETE`, Upsert (`PATCH`) mit `password`. Danach zwei Abspielläufe, je ein eigener Prozess auf demselben Datenverzeichnis, Anfragen in umgekehrter Folge der Aufnahme, das Kennwort ersetzt:

| Abspielen | alt | neu |
|---|---|---|
| ohne Angabe (Vorgabe) | die vier getunnelten `404` `ODR-E5001`; `MERGE` als Methode, `PUT`, `DELETE`, Upsert finden ihre Antwort | jede Anfrage findet ihre Antwort, auch `MERGE` und `PUT` über denselben Header mit gleicher Adresse und gleichem Body |
| mit den fünf Namen | jede Anfrage findet einen Austausch; das getunnelte `PUT` erhält die Antwort des `MERGE` und umgekehrt (gleicher Key, `sequential` in der Folge der Aufnahme) | die vier getunnelten `404` `ODR-E5001`; die übrigen finden ihre Antwort |

Insert ist in jedem Lauf `422` `ODR-E5008` (die Antwort wiederholt das Kennwort und ist geschwärzt); `grep -rl` über das Datenverzeichnis nach beiden Kennwörtern beider Aufzeichnungen: kein Treffer.

Damit tragen die Sätze des Handbuchs, gemessen am Binary: *Methode im Header* (Name ohne, Wert mit Schreibweise; Wert nicht als Methode gedeutet, das echte `MERGE` ist ein anderer Austausch), *Eigene Liste* (ohne die drei unter `sequential` die Antworten in der Folge der Aufzeichnung, gleich welche Methode der Header nennt), *Ältere Aufzeichnungen* (Spalte alt), *Aufzeichnungen unter verschiedenen Listen* (beide Zeilen; der Weg „nacheinander, jede mit der Liste ihrer Aufnahme, auf demselben Datenverzeichnis“ ist genau dieser Ablauf), *Geschwärzte Bodies*. Nicht geprüft am Binary ist der Satz zu `$batch`: die Session mit zwei `$batch`-Anfragen trug kein `$metadata`, ihr Import endete mit `ODR-E6004` (Fehler der Probe, nicht des Dienstes; V-3).

## Zusage · Fänger, gegen den Vertrag geprüft

Jede Zeile R1 bis R9 und N1 hat einen Fänger, und die Menge der Tabelle ist die von `SPEC-116` Nr. 5: jeder Fänger läuft als Schleife über `X-HTTP-Method`, `X-HTTP-Method-Override` und `X-Method-Override`. Die Zellen des Rasters tragen ihren Ort; die zwei nach dem Review berichtigten Stellen stehen jetzt im Vertrag: *Weiterleiten × andere Schreibweise des Namens* zeigt auf die Entscheidung in `SPEC-121` Nr. 4 (kanonische Schreibweise, *Ungeprüft* mit Folge), die Zeile *gemischter Bestand* der Zusatztabelle auf *Folge im Betrieb, gemischter Bestand* in `SPEC-116` Nr. 5 mit Fänger `TestSchreibGemischterBestand`. Die *Stand*-Sätze in `SPEC-116` Nr. 5, `SPEC-061` und bei `LH-FA-05.a` sind entfernt; keine weitere Stelle unter `spec/`, `harness/vertraege/`, `docs/user/`, `src/` oder `tests/` nennt die frühere Vorgabe als geltend (gesucht nach `MATCH_VARY_HEADERS` und `If-Match, Prefer`).

Die Mutationen des Implementers (m1a bis m9) sind nicht nachgefahren; die Reviewer-Mutationen MA bis MG decken weitere Elemente. Eigene Mutationen an Elementen, die Plan und Review nicht nannten:

| Mutation | Ort | Element der Klasse | rot | grün bleibt |
|---|---|---|---|---|
| V2: bei einer Anfrage ohne Body gehen die drei Header nicht an den Upstream | `record/ende.go`, Aufruf von `Senden` | R6, `POST` mit leerem Body (DoD 1) | `TestSchreibWeiterleitung`, alle 12 Fälle (je Name vier) | die Bootstrap-Tests; `TestSchreibRundlauf` (dort tragen die getunnelten Anfragen einen Body) |
| V7: von mehreren der drei Namen zugleich geht nur der erste in den Key | `model/schluessel.go`, `vary` | R2, zwei Namen der Menge zugleich sind zwei Einträge | `TestVaryMethodeVorgabe`: jedes Paar und „alle drei“ fallen mit einem anderen Fall zusammen, 25 statt 29 Keys | die Tests am Handle (sie senden nie zwei Namen zugleich) |
| V8: `MATCH_VARY_HEADERS=none` ergibt die Vorgabe statt der leeren Menge | `bootstrap/konfig_werte.go`, `ersetzendeHeaderListe` | R4, `none` | `TestVaryMethodeEigeneListe`: je Name „geht ein“ und „ein Header geht ein“ | die Tests am Handle |

## Befunde des Reviews: geschlossen?

| Befund | Stand | Beleg |
|---|---|---|
| F-1 (MEDIUM) Handbuch-Satz breiter als das Verhalten | geschlossen | `SPEC-116` Nr. 5 nennt den Key mit der Liste der Aufnahme, eine Liste je Prozess und die *Folge im Betrieb, gemischter Bestand* mit drei Wegen; das Handbuch ersetzt den Satz und führt den Absatz *Aufzeichnungen unter verschiedenen Listen*; Fänger `TestSchreibGemischterBestand` (rot unter m8b laut Plan); Probe am Binary mit beiden Aufzeichnungen in einem Datenverzeichnis wie beschrieben |
| F-2 (MEDIUM) Abweichung vom Plan ohne Adresse | geschlossen | §6 trägt die Zeile mit Ausgang *entschieden* (Architect); DoD-Punkte 1 und 2 und R7 nennen den Handle; §3 nennt die Abweichung und den Grund |
| F-3 (LOW) Rasterzelle ohne tragenden Wortlaut | geschlossen | `SPEC-121` Nr. 4 trägt die kanonische Schreibweise mit Entscheidung, *Folge im Betrieb* und *Ungeprüft*; Rasterzelle, DoD-Punkt 1 und R6 nachgezogen |
| F-4 (INFO) Handle statt Binary für die DoD | bewertet: trägt | Die Tests laden die Konfiguration über `bootstrap.LadeKonfiguration` aus Umgebungszeilen und fahren `bootstrap.Build` mit echtem Listener; das Binary fügt `cli.Run` hinzu, das die Stufen von `make test-integration` schon fahren. Der Weg der Liste in den Key hängt nicht an `cli.Run`. Die Probe am Binary zeigt dieselben Ausgänge wie R6 bis R9 und zusätzlich den gemischten Bestand in einem Datenverzeichnis, den kein Test fährt. Die Lockerung der DoD ist vom Architect entschieden und im Plan nachgezogen |
| F-5 (INFO) Fänger für `hybrid` | unverändert, ohne Befund | Version `2.0` startet `hybrid` nicht; der Fallback zum Upstream ist Bestand |

## Befunde

| ID | Kategorie | Befund | Quelle | Adresse |
|---|---|---|---|---|
| V-1 | LOW | Der Absatz *Methode im Header* sagt, der Dienst reiche die drei Header „mit allen Werten unverändert“ weiter; das stimmt für die Werte. Dass der Name in kanonischer Schreibweise ankommt (`x-http-method` und `X-HTTP-Method` als `X-Http-Method`) und ein Upstream, der Namen Byte für Byte vergleicht, einen anderen Namen sieht, steht als *Folge im Betrieb* allein in `SPEC-121` Nr. 4, nicht im Handbuch. Das Verhalten gilt für jeden Header und ist älter als der Slice; die DoD nennt den Punkt nicht. Ein Fall mehr für `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch`. | `SPEC-121` Nr. 4; DoD-Punkt 3 (Handbuch) | Planner (Register bei der Closure); ein Satz im Handbuch, wenn er ihn will |
| V-2 | INFO | Das Risiko „Dass `record` den Header weiterreicht … nicht am gebauten Binary im Container“ steht mit Ausgang *offen*. Gemessen ist es jetzt zweimal am Binary: in der Probe des Reviews (Rohbytes) und in dieser (Werte und leerer Body). | Plan §6 | Planner (Ausgang bei der Closure) |
| V-3 | INFO | Der Satz zu `$batch` und XML im Handbuch ist am Binary nicht geprüft (Probe ohne `$metadata` in der Session, Import `ODR-E6004`). Der Vertrag (`SPEC-118` Nr. 3, `SPEC-046` Nr. 3) nennt `ODR-E5001` für den nicht redigierbaren Request mit *Stand: geliefert* und eigenen Tests; der Slice ändert daran nichts. | Handbuch, Absatz *`$batch` und XML* | — |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 0 |
| LOW | 1 |
| INFO | 2 |

**Übergabe an den Planner:** Der Slice erfüllt die Liefer-Punkte 1 bis 5 der DoD; V-1 und V-2 gehen in die Closure (Register, Ausgang des Risikos). Plan und Code weichen nur dort ab, wo §6 die Abweichung entschieden nachzieht (Handle statt Binary, Suche der Rohbytes statt Adapter `sqlite`).
