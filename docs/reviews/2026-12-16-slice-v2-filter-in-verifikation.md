# Verifikation – slice-v2-filter-in – 2026-12-16

**Gegenstand:** `slice-v2-filter-in` · Code- und Gate-Stand `e65fbea02c2e39135a583551a3e8097404a99cb3` · Größenbasis `54e4f963` · erste Fixrunde `f24d553e` und Handbuch `276fd5bd` · nachverifizierter Stand `fa62c00e`.

**Rolle:** Verifier, ein Lauf · **Modell:** GPT-6.

**Eingang:** Slice-Plan §1–§6 und `2026-12-16-slice-v2-filter-in`. Geprüft gegen `LH-FA-17` Zusage i und ihre drei Abnahmeregeln, `LH-FA-08`, `LH-QA-05`, `LH-RB-01`, `SPEC-164` Nr. 2, 4, 6 und 7, `SPEC-165` Nr. 5 und 6, `SPEC-167` Nr. 3 f und 7, `SPEC-170` Nr. 2 und 3, `SPEC-173` Nr. 5, 8, 9 und 10, `SPEC-174`, `SPEC-191` Nr. 2 und `SPEC-196` Nr. 1 und 4. Schichtentrennung nach `ARC-004` und der Entscheidung zum Modell. [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

## Verdikt

**Die Befunde aus dem Verifier-Lauf sind behoben.** Drei Mutationen an Fehlerreihenfolge und Textrand blieben auf `e65fbea0` im Leserpaket grün. Die erweiterten Fänger wurden bei denselben Mutationen nach dem Fix mit der vorgesehenen Ursache rot. Die Fünf-Entitäten-Fixture belegt den Happy Path i am gebauten Binary. Der vollständige Gate-Beleg gilt für `e65fbea0`, der gezielte Nachlauf für `fa62c00e`. Das vollständige Gate für den Stand nach dem Fix läuft beim Planner.

## DoD und Entscheidungen

| DoD | Urteil | Beleg |
|---|---|---|
| Leser, Typprüfung und Auswertung | Verhalten und Fänger im geprüften Umfang konform. | `FilterIn` bleibt ein versionsneutraler Knoten. Nur der V2-Filterleser erzeugt ihn. Das Modell prüft Property und Maske vor den Werten, dann Klasse und Zahlenbereich je Wert. Der Interpreter verwendet Gleichheit und liefert bei einer Property mit Wert `null` falsch. `FilterNamen` führt die Property an ihrer Position im Baum. |
| Aufnahme, Import und V2-Mock am Binary | Erfüllt. | `TestE2EAdmin/V2_in` startet Record und Mock als eigene Prozesse und prüft beide Formen allein und mit `and` und `eq`, exakt 1000 und 1001 Werte. Wahl des letzten Werts der 1000er-Liste unabhängig mutiert, siehe P6. `TestV2In` und `TestV2InFehler` ergänzen Einzelliste, leeres Ergebnis, Duplikat, `null`, Anzahl und Fehlerfälle. |
| Handbuch, Kataloge und konsistenter dokumentierter Umfang | Nachzug konform. Katalog grün am Ausgangsstand. | `katalog: ok` auf dem Gate-Stand. Neue Fehlercodes oder Konfigurationsschlüssel gibt es für den Operator nicht. Die 32768-Byte-Grenze bezieht sich auf die gesamte rohe Query vor dem Dekodieren. |
| Vollständiges Gate und unabhängiges Review | Erfüllt für `e65fbea0`. | Review `2026-12-16-slice-v2-filter-in`. Belege unten. |
| Closure-Notiz, Register, §6-Ausgänge | Offen beim Planner. | Plan §5 und §7. |

**Abnahmebezug.** Der Happy Path i in `LH-FA-17` nennt eine Collection mit fünf Entitäten und die Abfrage `Status in ('a','b') and Typ eq 'x'`. `e65fbea0` belegte die Schnittmenge mit `Name` und `Id` über zwei Entitäten am Binary und über drei in `TestV2In`. `fa62c00e` nimmt fünf Entitäten auf, bestätigt den Bestand und prüft die exakte Abfrage in beiden Listenformen mit den erwarteten IDs `1,2`. Boundary und Negative sind über die Tests von Leser, Modell, Bootstrap und HTTP-Verhalten gemeinsam belegt.

## Zusagen und Fänger

| Zusagen des Plans | Abgleich mit dem Vertrag und seinem Fänger |
|---|---|
| I1–I4 | `SPEC-173` Nr. 10 a, b, d und e. `TestFlInPositionen` prüft erste, mittlere und letzte Position. `TestFlInGrenze` prüft den Wertplatz 1001 einschließlich Strukturzeichen und Ausbleiben des Werts. `TestFlInQueryLaenge` prüft in beiden Formen auf und über 32768 Bytes sowie die Wirkung der Kodierung. `TestFlInSchreibweisen` führt die vier ASCII-Schreibweisen des Operators und beide Listenformen. |
| I5–I9 | `SPEC-165` Nr. 5 und 6, `SPEC-167` Nr. 3 f und 7, `SPEC-191` Nr. 2 e. Modell- und HTTP-Fänger decken Verknüpfungen, Duplikate, null, Typ und Bereich ab. Die HTTP-Probe für die unbeobachtete Property und der Port-Fänger für einen redigierten Modellwert haben verschiedene Beobachtungspunkte. Die behaupteten 18 historischen Modellmutationen liegen ohne Einzelprotokolle vor. Die Protokolle für die übrigen benannten Läufe und die eigene Binary-Mutation sind verfügbar. |
| I10, I11 | `SPEC-173` Nr. 10 a–d und f sowie `SPEC-164` Nr. 2. `TestFlInLinks` prüft Operanden links, `TestFlInWerte` die Werte, `TestFlInAufruf` die Rolle des Kommas und `TestFlInTiefe` die Tiefe. P2, P3 und P5 belegen die Lücken im Ausgangsstand und die Wirkung der erweiterten Fänger. |
| I12–I17 | `SPEC-173` Nr. 10 g, `SPEC-191` Nr. 2 e, `SPEC-196` Nr. 1. `TestWahlFilterLeser` belegt beide Versionen und Listenformen am Leserausgang. `TestFlInPlus` und `TestV2InPlus` belegen die Plus-Einstellung. `TestV2In` prüft leere Antwort, Zählung und Einzel-Entity. `TestV2InAufzeichnung` vergleicht vier rohe Queries an Upstream und Ablage sowie die Replay-Antworten in umgekehrter Reihenfolge. |

## Fixprüfung und eigene Läufe

Die Proben liefen ohne Netz und ohne schreibbaren Host-Mount unter der gemeinsamen Sperre, mit vier CPUs und 4 GiB RAM. Der Verifier erzeugte die Mutanten in Kopien und verwendete das durch den Gate-Log identifizierte Race-Image `sha256:a55da613a084961931d9db87f817010a485ea5aae6d9a0a24c67edaf2266cb6f` als Werkzeugumgebung. Die hier aufgeführten Läufe nutzten je Mutation einen Prozess ohne Detektor. Das unveränderte Leserpaket, die eigene Probe und der Binary-Fall waren grün. Bei der eigenen Leserprobe stammt das erwartete Urteil je Fall aus der Spezifikation. Der erste Anlauf der Zusatzprobe hatte eine abweichende Go-Paketdeklaration und brach beim Übersetzen ab. Die Ergebniszeilen zur Leserprobe stammen aus dem korrigierten Lauf.

| Probe | Klasse und Mutation | Beobachtung |
|---|---|---|
| P1, F-1 | 3608 Schreibweisen von sechs Funktionen und `not`, je erste, mittlere und letzte Position, je zwei Listenformen. Das zuvor ungenannte `eNdSwItH'x'` liefert `filter` statt `literal_typ`. | `TestFlInWerte` rot. Zusatzprobe in beiden Listenformen rot. Die Menge der Schreibweisen ergibt sich aus der Summe der je Namen möglichen Belegungen der ASCII-Buchstaben. |
| P2, F-2 | 25 geordnete Ursachenpaare in beiden Listenformen. Die Tests setzen das Paar hinter einen gültigen Wert. Mutation am ersten Wertplatz: bei `1e3,=` gewinnt das spätere `wert` vor dem früheren `literal_typ`. | Vorhandenes Leserpaket grün. Zusatzprobe in beiden Formen rot mit `wert` statt `literal_typ`. |
| P3, F-2 | Früher Wertfehler plus ungültige Fortsetzung hinter `)`. Der vorhandene Strukturtest enthält drei Varianten hinter `)`, unter anderem einen getrennten Literalrest. Mutation beim direkt angeschlossenen Literalrest `)'b'`: Ein spätes `wert` gewinnt vor der frühen Überlänge. | Vorhandenes Leserpaket grün. Zusatzprobe rot mit `wert` statt `zu_lang`. Kontrolle mit gültigem erstem Wert ergibt `wert` auf Original und Mutant. |
| P4, F-3 | U+0020 am Textrand, alternative Mutation zum globalen Trimmen aus der Fixrunde. Genau ein Leerzeichen unmittelbar hinter dem ungeklammerten Literal verschwindet. | `TestFlInRechterRand` rot. Die Zusatzprobe meldet einen Baum statt `wert`. |
| P5, F-3 | U+0020 am Textrand nach letzter Zeichenkette oder Listenschließklammer, mit drei Leerzeichen. Das vorhandene Raster führt eine und zwei Wiederholungen in beiden Formen. Die Mutation entfernt exakt drei U+0020 am Textrand. | Vorhandenes Leserpaket grün. Zusatzprobe in beiden Formen rot, der Mutant liefert jeweils einen Baum statt `wert`. |
| P6, DoD am Binary | Nur in Listen mit exakt 1000 Werten ignoriert der Interpreter den letzten Wert. | `TestE2EAdmin/V2_in` am neu gebauten Binary rot, in beiden Formen IDs `[]` statt `[2]`. Aufnahme, Import und Start waren im Mutantenlauf erfolgreich. |

F-1 ist für die benannte Menge der 3608 Schreibweisen bestätigt. F-2 und F-3 schließen jeweils die in der Fixrunde geführten Beispiele, mit den verbleibenden Klassenlücken V-2 und V-3. F-4 ist im Handbuch an den Modus `mock` gebunden. F-5 wurde anhand des seriellen Gate-Logs und der beiden Stempel bestätigt.

**Weitere Belege.** `/tmp/filter-verifier/proben-leser.log` und `/tmp/filter-verifier/proben-binary.log` enthalten die eigenen Ausgaben. `/tmp/filter-implementer/2026-12-16-fix-mutationen.log` enthält fünf gezielte rote Implementer-Mutationen. Die Leser-, I3-, Integrations-, I9- und V4-Nachweise sind in den `odata-filter-mutation-*.log` unter `/tmp` belegt. Der frühe Bootstrap-Nullprobenfehler ist im späteren fokussierten V4-Nachlauf durch eine grüne Nullprobe und den ursachengenauen Rotlauf aufgeklärt.

## Nachlauf auf `fa62c00e`

Das Leserpaket und die eigene Probe sind am neuen Teststand grün. Derselbe Mutant aus P2 wurde in `TestFlInReihenfolge` rot, P3 in `TestFlInStrukturReihenfolge`, P5 in `TestFlInRechterRand`. Alle fünf Leser-Mutanten wurden mit der erwarteten Ursache rot. Die Testquellen im Container waren bytegleich zum angegebenen Stand (SHA-256 `6c1726d6…` für den Leser und `6fb270c2…` für das E2E-Paket).

- Fehlerpaare: fünf Ursachen je Seite, sechs Positionspaare über die Längen drei und 1000 und zwei Listenformen ergeben 300 Läufe des Lesers.
- Struktur: elf ursprüngliche Formen und 84 generierte Eingaben nach der Listenschließklammer. Leerraum, Wort, Literal und Strukturzeichen werden variiert. Zu jeder Form gibt es eine Kontrolle mit gültigem erstem Wert, die den späten Strukturfehler sichtbar macht.
- Textrand: 67 Längen je Listenform, mit den Längen 1 bis 64 und drei Werten an der Querygrenze. Zu jeder Länge prüft ein Gegenfall dieselbe Folge aus U+0020 auch vor `and`. Die Prüfgrenzen und die nicht vollständig geführten Mengen stehen im Plan.
- Binary: `TestE2EAdmin/V2_in` ist mit der Fünf-Entitäten-Fixture grün. P7 lässt nur den ersten von zwei Status-Werten weg. Beide Formen wurden am gebauten Mutanten mit IDs `[2]` statt `[1 2]` rot.

Belege: `/tmp/filter-verifier/nachlauf.log` und `/tmp/filter-implementer/2026-12-16-verifier-fix-mutationen.log` (sechs gezielte Implementer-Mutationen rot). `make docs-check` lief auf dem Bericht einschließlich dieses Nachlaufs mit 0 Befunden.

## Gates und Größe

`/tmp/filter-implementer/2026-12-16-filter-e65fbea0-gates.log` belegt den vollständigen Gate-Lauf. Vor dem Nachzug stimmten sowohl `.harness/state/gates-passed.head` mit `e65fbea0` als auch `.harness/state/gates-passed.diffsha` mit der Neuberechnung überein. Das Protokoll zeigt `pruefung test: ok`, `pruefung race: ok`, `pruefung handbuch: ok`, `katalog: ok` und einen frischen Lint-Lauf. CACHED sind im Protokoll unter anderem die Binary-Prüfung in `build`, die Werkzeugbauten `pruefung`, `groessenmarke`, `katalog-bin` und `zeichen` sowie unveränderte Abhängigkeits- und Kopierschritte. Die Größenmessung selbst, der Zeichenscan, die elf Integrationsstufen, Contract, Determinismus, Sicherheit und Image liefen. Der Verifier nutzte die vorliegenden Belege für das vollständige Gate und fuhr gezielt den Reader und den Binary-Fall nach.

Die eigene Summierung der Einfügungen und Löschungen aus `git diff --numstat 54e4f963..e65fbea0` über alle Pfade des Größenblocks ergibt **1725 bei Marke 2200**, wie das Gate. Der vorab benannte Schnitt I3 liegt im eigenen Commit `21bb3024`. Auf `fa62c00e` ergibt dieselbe Summierung 1767 bei Marke 2200. Der Trigger für den Schnitt ist nicht eingetreten. Die Messung 1700 bei `21bb3024` im Plan gehört ausdrücklich zum damaligen Handoff.

## Plan-vs-Code-Diff

Die Produkt- und Testpfade im Vergleich mit dem aufgenommenen `main` `4cdc0eb3` liegen im Größenblock. `filter_token.go` und `tests/integration/v2_referenzdienst_test.go` stehen als mögliche Berührung im Plan, wurden im Slice jedoch nicht geändert. Die Referenz-Fixture für den Binary-Fall steht in `tests/e2e/stufe_v2_filter_test.go`. Der Plan, der Review-Bericht, die Produkt-Spezifikation und das Handbuch sind die weiteren Slice-Pfade. Der Merge von `main` bringt eigene Änderungen außerhalb dieses Diffs ein. Der Produktcode des Slice schreibt weder am Record-Pfad noch am Replay-Matcher oder am V4-Leser um.

## Befunde und Übergabe

| ID | Kategorie | Befund | Adresse |
|---|---|---|---|
| V-1 | MEDIUM am geprüften Ausgangsstand | `SPEC-170` führt `in` im Kopf beim Abstand zur Abnahme, lässt es in der Umfangstabelle Nr. 2 aus und nennt es in Nr. 3 im Umfang nicht. Der speziellere Vertrag `SPEC-173` Nr. 10, der Code und das Handbuch liefern den Operator. Der nachgereichte Doku-Nachzug nimmt `in` aus dem Kopf und in den Umfang, ergänzt den Modellknoten und berichtigt den V4-Bezug in `SPEC-164` sowie die Knotenzahl in `SPEC-165`. | behoben in `fa62c00e` |
| V-2 | MEDIUM | I11 und die Zusatztabelle zu F-2 führen Paare nur an fester Position oder vor exemplarischen Strukturresten. P2 und P3 bleiben im vorhandenen Paket grün. Das Raster braucht die Positionen, beide Listenformen und für den Strukturrest die unterscheidbaren Anschlüsse an die Schließklammer. Für die nicht vollständig aufzählbaren Texte muss der Plan die Prüfgrenze und ihre betriebliche Folge nennen. | behoben in `fa62c00e`, siehe Nachlauf |
| V-3 | MEDIUM | I11 und F-3 versprechen das Urteil für Leerzeichen am rechten Textrand. Der Fänger prüft beide Formen, aber nur eine oder zwei Wiederholungen, P5 bleibt im Leserpaket grün. Der Fall betrifft die HTTP-Entscheidung 400 gegenüber einem durchgelassenen Filter. Die Prüfgrenze für Wiederholungen und die Stellung hinter Literal oder Klammer gehören zum Fänger und zum Plan. | Implementer, Plan §3 und §6 |
| V-4 | LOW | Das Handbuch sagt, die ungeklammerte Liste ende am ersten „Wort“, das kein Komma ist. Der Vertrag nennt auch `)` und Textende. Der Satz zu Resten hinter der Liste sollte in derselben Passage die geklammerte Form benennen. | behoben in `fa62c00e` |
| V-5 | INFO | Für den wörtlichen Happy Path i der Abnahme fehlt der Nachweis über fünf Entitäten. Die zwei vorhandenen Szenarien bestätigen die Verknüpfung über die analoge Schnittmenge. | belegt in `fa62c00e`, siehe P7 |

Der Planner erhält diesen Bericht als `2026-12-16-slice-v2-filter-in-verifikation`. Die Prüfergebnisse des Nachlaufs gelten für `fa62c00e8cc81b7f32160dcb9df7531b7f511a77`. Der Planner übernimmt Gate-Bestätigung, §6-Ausgänge und Closure.
