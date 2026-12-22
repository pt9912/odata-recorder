# Review-Report: slice-v2-paging — 2026-12-22

**Review-Art:** Code

**Gegenstand:** `slice-v2-paging`, `537f4f1d..ee94e887b23f456ce4f6d29095eb31ca81347f95`; Planbasis `694aa304f79fa990b39ab9092ba46b18d31f864a`.

**Skill:** `.harness/skills/reviewer.md` @ `c374127428337373b2201417807b612b290aa4dd` · <!-- d-check:ignore (Adopter-spezifischer Skill-Pfad, existiert im Ziel-Repo ggf. nicht) -->
**Modell:** GPT-6 (Codex) · **Datum:** 2026-12-22

> **Zitier-Form** *(dieser Block bleibt stehen — er ist Norm, kein
> Ausfüll-Hinweis; die `<Platzhalter>` darin sind Formbeispiele)*. Dieser
> Report friert ein; was er zitiert, bewegt sich
> weiter. Deshalb: **Kennung, nicht Adresse** — `slice-<Kennung>` statt seines
> Lifecycle-Pfads, `make <target>` statt eines Links auf die Sensor-Datei, eine
> Baseline-Stelle als **Tag + Pfad in Inline-Code** statt als Link
> (`v<X.Y.Z>` · `regelwerk/<datei>.md` §<Abschnitt>). Der vendored Baum trägt
> genau einen Tag; der Sprung löscht den alten, und ein Link darauf färbt beim
> nächsten Bump ein Artefakt rot, das niemand mehr anfassen darf. Ein `pfad`-Feld
> auf den **geprüften Gegenstand** ist davon nicht betroffen — es zitiert den
> Stand des Laufs und darf ihn festhalten (`v<X.Y.Z>` ·
> `regelwerk/grundlagen-harness-dateien.md` §harness/README.md als
> Einstiegspunkt — diese Zeile ist selbst ein Beispiel der Form).

**Eingangs-Kontext**

- `slice-v2-paging` §1, §3 (P01–P23), §4 und §6, `AGENTS.md` §3.1–3.18, `harness/README.md`, `v6.18.1` · `regelwerk/modul-08-agentenrollen.md` §Rollen-Regeln und `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill.
- [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md), `LH-FA-17` d, `LH-FA-08`, `LH-QA-02`; `SPEC-136` Nr. 4 j, `SPEC-139` Nr. 2 und 11, `SPEC-160` Nr. 1, 4 und 5, `SPEC-170`, `SPEC-172` Nr. 6, `SPEC-173` Nr. 4, 8, 10 e, 11 und 12, `SPEC-174`, `SPEC-175`, `SPEC-177`, `SPEC-191`, `SPEC-193` Nr. 1, `SPEC-195` und `SPEC-196`.
- Vorige Findings am Modul aus `2026-12-16-slice-v2-paging-bausteine-review` (insbesondere F-8), `2026-12-16-slice-v2-paging-konfiguration`, `2026-12-22-slice-v2-datetimeoffset`, `2026-12-16-slice-v2-filter-in` und `2026-12-02-slice-v2-query-plus-review`.
- Handoff: sauberer Worktree und Gate-Stempel für `ee94e887b23f456ce4f6d29095eb31ca81347f95`, Inhalts-Hash `de0a15daf657d7b8c2edafe061783f23e19e8543544fbb9055e8f2cb662b0c77` mit `tools/harness/working-tree-hash.sh` nachgerechnet. Das Protokoll `/tmp/odata-paging-gates-ee94e887.log` endet um 12:33:56 MEZ mit Exit 0. Die Implementer-Protokolle `/tmp/odata-paging-mutation-run.log`, `/tmp/odata-paging-wiring-direct-mutations.log` und `/tmp/odata-paging-direct-and-binary.log` belegen je 92/92, 6/6 und 3/3 Mutationen gezielt rot.
- Die Größenmarkenmessung über 17 Pfade ergibt 1641 von 3000, der direkte Diff gegen `537f4f1d` über dieselben Pfade 1544. Der fremde Diff über die gemeinsamen Bootstrap- und Integrationstestpfade umfasst 99 Änderungen. Der Diff zählt gemeinsame Stellen nicht additiv. Bei `version.go`, `version_wahl_test.go`, `v2_rundlauf_test.go` und Handbuch sind die integrierten DateTimeOffset-Anteile getrennt vom Offset-Diff gelesen. Die Messblöcke von Offset und Linkseiten-Codec sind disjunkt.

---

## Findings

Spalten nach dem §Output-Schema des Reviewer-Skills (`v6.18.1` · `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill).

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | P05 sagt die unveränderte Übernahme der Werte von 0 bis 1000 je Dienst zu. `TestPagingNew` sieht bei den 24 gültigen Grenzwert-/Positionszellen (vier Werte an sechs Dienstpositionen) nur den erfolgreich gebauten Mocker, und R01 rundet 999 auf 1000 in `New`, ohne im gesamten Mock-Paket rot zu werden. Die resultierende erste Seite eines Bestands mit 1000 Entities enthält 1000 statt 999 Entities und keinen Folge-Link. | `SPEC-195` Nr. 1, `SPEC-177` Nr. 4 und 10, `AGENTS.md` §3.15 | `src/hexagon/services/mock/blaettern_test.go` · `else if m == nil \|\| err != nil {` in `TestPagingNew` | ja, R01 und `TestReviewerNewWert` | Fänger führt nur eine Form der Eingabe |
| F-2 | MEDIUM | P15 verlangt die Abwesenheit des Paging-Kopfs am erfolgreichen Einzel-Lookup. `TestPagingRessourcen` führt die Ressource Entity allein mit Optionen und damit stets als Fehler; R02 ergänzt den Kopf an der erfolgreichen Einzel-Entity bei aktiver Dienstgröße und bleibt im gesamten Mock-Paket grün. Die V2-Bestandsproben prüfen dort Status, Darstellung, Body oder Gleichheit beider Antworten, der neue Binary-Rundlauf prüft nur Entity-Optionsfehler. | `SPEC-177` Nr. 8 und 9, `AGENTS.md` §3.10, §3.15 | `src/hexagon/services/mock/blaettern_test.go` · `pagingFehler(t, u, a, err, model.CodeE6006, "query/2")` im Test `TestPagingRessourcen`, `src/hexagon/services/mock/lesen.go` · `return liefere(l, dar, buf.Bytes(), "", erg.Entities[0].Etag)` | ja, R02 und `TestReviewerEntityKopf` | Fänger führt nur eine Form der Eingabe |
| F-3 | MEDIUM | P12 führt 17 von 5184 Schreibweisen eines genau einmal zu `$skiptoken` dekodierten Namens, P20 führt nur 16 kodierte Gegenfälle. R03 lässt teilweise mehrfach kodierte Namen wie `%24%73kiptoken` bei der Tokenentfernung stehen und ergibt bei einem vorher ausgegebenen gültigen Token fälschlich ODR-E6005; R26 privilegiert eben diese Rohform bei vollem Budget. Die ungeführten Kombinationen haben keine benannte Prüfgrenze im Plan. | `SPEC-177` Nr. 2 und 7 a, `SPEC-173` Nr. 12 a, `AGENTS.md` §3.10, §3.15 und §3.17 | `src/hexagon/services/mock/blaettern_test.go` · `func pagingTokenNamen()`; `src/adapters/driven/odata/urlparserv2/folgerahmen_test.go` · `func rahmenKodiertePositionen(` | ja, R03/R26 und die jeweiligen Reviewer-Proben | Fänger führt nur eine Form der Eingabe |
| F-4 | MEDIUM | P01 und P22 gelten auch bei `SERVICE_QUERY_PLUS=literal`; `TestWahlPaging` setzt keine Plus-Lesart explizit und die bestehenden Plus-Lesart-Proben lesen keine Paging-Option. R24 schaltet das Blättern nur bei der Vorgabe der Plus-Lesart ein und die gezielten Root-Tests bleiben grün; eine solche V2-Anfrage mit `customPageSize=1` bliebe wirkungslos und der Zusatzrahmen einer Folgeseite an der Querygrenze ergibt `zu_lang`. | `SPEC-173` Nr. 8 und 11, `SPEC-177` Nr. 1 und 10, `AGENTS.md` §3.15–3.16 | `src/bootstrap/version_wahl_test.go` · `func TestWahlPaging(`; `src/bootstrap/version.go` · `urlparserv2.WithPlusLeerzeichen(d.QueryPlus != plusWoertlich), urlparserv2.WithBlaettern()` | ja, R24 und `TestReviewerPlusPaging` über den Root | Fänger führt nur eine Form der Eingabe |
| F-5 | MEDIUM | P08 und der fortgeführte Zählvertrag führen `$inlinecount=none` über den vorhandenen Integrationstest ausschließlich ohne Folgeseite. R25 ergänzt auf jeder Folgeseite mit explizitem `none` das Zählglied, das Mock-Paket bleibt grün. | `SPEC-172` Nr. 6 b, `SPEC-173` Nr. 4, `SPEC-177` Nr. 4, `AGENTS.md` §3.15 | `src/hexagon/services/mock/lesen.go` · `Vorhanden: o.Count.Gesetzt && o.Count.Wert`; `tests/integration/v2_rundlauf_test.go` · `pruefe("$inlinecount=none&$top=1", "1", "")` | ja, R25 und `TestReviewerInlinecountNone` | Fänger führt nur eine Form der Eingabe |
| F-6 | MEDIUM | Der Kopf von `TestGleichzeitig` sagt jeden Zweig der Mock-Helfer unter dem Detektor zu, aber alle Dienste im Aufbau haben Seitengröße 0 und der Parser-Fake liefert keine Blätteroption. Der aktive lesende Offset-Pfad (erste, mittlere und letzte Seite, Modus- und Tokendeutungsfehler) läuft dort nie. R27 schreibt bei aktiver Seitengröße denselben Seitenwert in die Mocker-Konfig, dieser vorhandene Detektor-Fänger bleibt in 3/3 Einzelprozessen grün, die parallele Zusatzprobe meldet das Datenrennen in 3/3 Einzelprozessen. | `SPEC-195` Nr. 12, `SPEC-177` Nr. 7, `AGENTS.md` §3.10, §3.11 | `src/hexagon/services/mock/zustand_test.go` · ``Jeder Zweig von `Mock` und seiner`` (Kopf von `TestGleichzeitig`); `src/hexagon/services/mock/blaettern.go` · `if l.d.PageSize == 0 {` | ja, R27 und `TestReviewerPagingParallel` | Zweig ohne Lauf unter dem Detektor |
| F-7 | MEDIUM | P02 verspricht den Fehlerort des jeweils gelesenen Modus, `TestOffsetWeitereModi` führt bei beiden Methoden, Modi und Tokenformen allein Position 2 von 64 möglichen nichtleeren Segmentpositionen. R28 ersetzt die Ortsermittlung durch die Konstante `query/2` und lässt das Mock-Paket grün; eine sonst gültige Collection-Anfrage mit `paging=cursor` allein meldet so fälschlich `query/2` statt `query/1`. | `SPEC-160` Nr. 4, `SPEC-177` Nr. 4 a, `AGENTS.md` §3.15 | `src/hexagon/services/mock/blaettern_test.go` · `roh := "sap-x=a&%70aging=" + modus + token` | ja, R28 und `TestReviewerModusOrt` | Fänger führt nur eine Form der Eingabe |

## Eigene Mutationsprobe

Wegwerfkopie aus `git archive ee94e887`, netzlos, 4 CPUs und 4 GiB ohne zusätzlichen Swap, gepinnte Race-Stufe mit Image-ID `sha256:40f1ad5be61f2bb653eb46f89cc915f5576b3d5d7d49f2cd74aa449f2db64efc`. Der Reviewer misst je Mutation einen neuen Testprozess (`-count=1`) mit wiederhergestellter Produktdatei. Vor dem ersten Lauf 10,43, danach 10,95 Host-Last (erster `loadavg`-Wert), pro Mutation 10,69 bis 13,40. Nullproben vollständig grün in `mock` und `urlparserv2`, gezielt `TestWahlPaging|Test.*QueryPlus` im Root. 24 Mutationen: 18 rot, sechs grün. Die konkreten Ergebnisse stehen in `/tmp/odata-paging-review-mutationen.log`; `/tmp/odata-paging-review-prep.py` beschreibt die Quelltextersetzungen. Die Zeilen mit Paketgrün sind als solche ausgewiesen.

| Zusage | Mutation und Prüfung | Ergebnis |
|---|---|---|
| P01 | R24: Einhängung nur bei nichtwörtlichem Plus; Root-Tests für Blättern und Plus-Lesart | Paket-Ausschnitt grün, F-4 |
| P02 | R05: fester Modusfehlerort `query/1`; `TestOffsetWeitereModi` | rot wegen Erwartung `query/2` |
| P03 | R06: aufsteigende Ordnung fortlassen bei aktiver Seitengröße | rot in `TestPagingFehlerKopf` wegen ausbleibender Modellprüfung. Der bestehende P03-Fänger führt die geordnete Folge mit Gleichstand, den Schlüssel und absteigende Ordnung. |
| P04/P05 | R07: Link bei genau G; `TestOffsetFenster`, `TestOffsetSeitengroessen` | rot durch Folge-Link am Fensterende |
| P05 | R01: 999 bei Übernahme in New runden | Paket grün, F-1 |
| P06 | R08: Anfragegröße allein an der ersten Seite | rot `TestOffsetSeitengroessen`, zweite Seite hat Größe zwei anstelle drei |
| P07 | R09: Auswahl nur an erster Seite übernehmen | rot `TestOffsetFenster`, Auswahl auf Folgeseite fehlt |
| P08 | R10: `inlinecount=none` bei aktiver Größe mit Zählglied | Mock-Paket grün. Der vorhandene `TestV2Abfragen` prüft `none` mit `$top=1` auf der ersten Seite. |
| P09 | R11: Position um eine Entity zu klein | rot `TestOffsetFenster`, doppelter Schlüssel im Fenster |
| P10 | R12: Position hinter verkleinertem Bestand auf 0 setzen | rot `TestOffsetBestandswechsel`, Entity statt leerer Seite |
| P11 | R13: Service-Root im Link weglassen | rot `TestOffsetFolgeSegmente`, erwartetes Präfix fehlt |
| P12 | R03: Tokenname mit mehreren, aber nicht allen kodierten Zeichen erhalten; R04: Entfernen mit EqualFold | R03 Paket grün, F-3. R04 Paket grün, unter dem erfolgreich gelesenen Namen äquivalent, da der Parser andere Systemnamensschreibweisen abweist. |
| P13 | R14: leere Segmente aus Digest-Eingabe entfernen; R22: zusätzlicher Tokenfunktionsverweis in `leseOffsetSeite` | rot `TestOffsetToken` / `TestOffsetTokenPruefsumme` und `TestKeineVergabe`, falscher Fingerabdruck bzw. zusätzliche Referenz |
| P14 | R15: Position am Fensterende auf 0 setzen | rot `TestOffsetBestandswechsel`, Seite statt leerem Ergebnis |
| P15 | R02: Kopf auf erfolgreicher Einzel-Entity | Paket grün, F-2 |
| P16 | R16: Anzahl auf Anfragegröße begrenzen | rot `TestPagingRessourcen`, falscher Zählwert |
| P17 | R17: vorausgehendes `&` in Bytebudget zählen | rot `TestFolgerahmenGrenzen`, `zu_lang` an zulässiger Grenze |
| P18 | R18: zwei statt einem privilegierten Segment | rot `TestFolgerahmenGrenzen`, 65 übrige nichtleere Segmente zugelassen |
| P19 | R19: Ein-Zeichen-Token aus Zusatzbudget ausschließen | rot `TestFolgerahmenTokenGrenzen`, `zu_lang` statt Erfolg |
| P20 | R20: Rohsegment vor Präfixprüfung trimmen | rot im Parserpaket, `TestFolgerahmenAlphabet` |
| P21 | R21: erster statt letzter Trenner | rot `TestFolgerahmenGrenzen`, `TestFolgerahmenRang` |
| P22 | R23: Zusatzbudget nur bis Gesamtgröße 32768 | rot `TestFolgerahmenGrenzen`, zulässige Folgeseite ergibt `zu_lang`. Der Implementer-Binary-Nachweis zeigt denselben Ausfall am HTTP-Weg. |
| P23 | Handbuchabschnitt „Blättern in Collections“ gegen Nr. 4/10 und Bestandswechsel-Fänger | geprüft: Dienstvorgabe, Vorrang auch nach oben, doppelte/fehlende Entity durch Schreiben, Reset und Restore und absoluter Link; die Folgen stehen ausdrücklich im Text. |

**Ergänzende Gegenproben derselben Review-Runde.** Die zweite Scratch-Ausführung auf demselben Commit benutzt die aus der zwischenzeitlichen W9-Prüfung bereitgestellte gepinnte Race-Stufe mit Image-ID `sha256:8913e34025c595515cd85b338b5e06d8f003dc6772bf6e481f608887ae0767cf`. Der Quellbaum stammt erneut allein aus dem Archiv von `ee94e887`. Last vor dem Lauf 8,98, danach 8,32, pro Einzelprozess 7,08 bis 8,98. Verwendet wurden je nach Probe das unveränderte vollständige Testpaket oder einzelne eigene Testfälle (`-count=1`), für die Race-Wirkungsprobe `-race -count=1` je Prozess. Die unabhängigen Probe-Dateien und Varianten liegen unter `/tmp/odata-paging-review-rest/`; das Messprotokoll ist `/tmp/odata-paging-review-rest.log`. Alle eigenen Ausgangsproben waren grün, anschließend wurde je eine Produktstelle mutiert. Die beiden Reviewer-Logs haben SHA-256 `5a093e34f99312091658696395bd29515f69ac809b83981c06f94f2c5608b711` (erste Probe) und `08d81b178a4170802b8bf9b8ffc21461787eec65ca1590f47c108b86fa54b56e` (ergänzende Probe).

| Zusage | Mutation und vorhandener Fänger | Eigener roter Fänger und kausale Ausgabe |
|---|---|---|
| P05 | R01, 999 auf 1000 runden in `New`, Mock-Paket grün | `TestReviewerNewWert`: Dienstwert 999, 1000 Entities, Link vorhanden false |
| P15 | R02, Kopf auf erfolgreich beantworteter Entity, Mock-Paket grün | `TestReviewerEntityKopf`: Kopf [offset], erwartet offset=false, je GET und HEAD |
| P12 | R03, ein kombiniert kodierter Name bleibt in den übrigen Segmenten, Mock-Paket grün | `TestReviewerKombinierterName`: auf zuvor gültigen Folgetoken mit `%24%73kiptoken` folgt ODR-E6005 statt der zweiten Seite |
| P01/P22 | R24, nur bei Plus-Lesart ungleich literal Paging einhängen, gezielter Root-Lauf grün | `TestReviewerPlusPaging`: 32768 Byte übrige Query mit 64 Segmenten und letztem kanonischem Token, allein Lesart literal ergibt ODR-E6005, `zu_lang` an `query` |
| P08 | R25, explizites none erhält nur auf der Folgeseite den Count, ganzes Mock-Paket grün | `TestReviewerInlinecountNone`: Folgeseite hat __count |
| P20 | R26, Rohname `%24%73kiptoken` im letzten Segment für das Zusatzbudget privilegieren, ganzes Parserpaket grün | `TestReviewerMischkodiertesZusatzbudget`: Erfolg bei 32786 Byte bzw. 65 nichtleeren Segmenten statt `zu_lang` bzw. `zu_viele` an `query` |
| P13/P09 | R27, bei aktiver Größe in `collection` denselben Wert in `m.k.Dienste[0].PageSize` schreiben, `TestGleichzeitig` rot 0/3 Einzelprozesse | `TestReviewerPagingParallel` rot 3/3 Einzelprozesse mit `WARNING: DATA RACE`, lesend in `dienstFuer` (dienst.go), schreibend in `collection` (lesen.go) |
| P02 | R28, Modusfehlerort fest `query/2`, ganzes Mock-Paket grün | `TestReviewerModusOrt`: acht Fälle, beide Modi × beide Methoden × Positionen 1 und 3, erwarteter Ort jeweils abweichend |

Die Race-Probe führt 16 Goroutinen mit vier Runden über je 20 Kombinationen aus GET/HEAD und zehn Query-Klassen (erste, mittlere, letzte Seite, explizites Offset, Cursor, Snapshot, zwei syntaktisch lesbare ungültige Tokenwerte, leeres Fenster, Syntaxfehler), 1280 parallele Aufrufe je Prozess gegen denselben Mocker und denselben Bestand. Der Ausgangsprozess liefert dieselben Antworten wie die sequenziellen Vergleichsaufrufe und ist unter dem Detektor grün. Die frühere Abdeckung ist auf die unveränderten nichtblätternden Dienstwege begrenzt; `TestPaketOhneZustand` und `TestMockerFelder` bleiben wirksam für Struktur, R27 zeigt die ungefangene verändernde Zuweisung trotz unveränderter Feldmenge. Keine Laufzeitbehauptung aus diesen Messungen.


**Mengen und Betriebsgrenzen.** Der akzeptierte negative HTTP-Rundlauf außerhalb der URI-Query-Grammatik in §6 ist tragfähig. `%23` bleibt innerhalb der URL-Grammatik; der rohe Text mit `#` wird bytegleich an der direkten Schnittstelle übernommen und der HTTP-Adapter weist ihn vor dem Dienst ab. Der Fingerabdruck und die Prüfsumme sind reine deterministische SHA-256-Werte, keine Sicherheitszusage. Der Tokenname hat sechs Zeichen mit je zwei Schreibweisen (wörtlich oder Prozent-Escape ohne Hex-Buchstaben) und vier Zeichen mit je drei Schreibweisen (wörtlich, Prozent-Escape mit großem oder kleinem Hex-Buchstaben). Die 5184 endlichen Namensformen sind von der Menge möglicher Rohwerte und Optionenfolgen zu unterscheiden, die vor Anwendung der Query-Grenze unbeschränkt und innerhalb des Vertrags durch Byte- und Segmentbudgets begrenzt ist. Die 17 Namensformen des Fängers ergeben bei 19 Positionen 323 von 98496 Paarungen; 5167 Namensformen fehlen an allen Positionen. Bei den ausgeschlossenen privilegierten Namen führt P20 16 von 5183 kodierten Formen. Die Reichweite bei Rohwerten nennt der Plan teilweise als ausgewählte ASCII-Positionen, die Unterrichtungsgrenze und deren ungeführte Menge stehen für die kombinierte Namenskodierung noch aus.

**Voriger F-8.** Das ursprüngliche Versagen an 32768 Byte ist durch `SPEC-173` Nr. 12 und `SPEC-177` Nr. 2 normativ entschieden und im aktiven Mock durch den unveränderten Binary-Folgelink bei zugleich 64 nichtleeren Segmenten belegt. R17, R18 und R23 sind unabhängige rote Gegenproben. Im geänderten Produktcode stimmen die Fehlerfolge Pfadlänge, Querylänge, Pfadsegmentzahl, Querysegmentzahl, Pfadsyntax, Optionslesen und Prüfung des Tokens nach dem Modell. Die P01-Fängerlücke betrifft die zusätzliche Plus-Lesart.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/adapters/driven/odata/urlparserv2` | Produktpfad geprüft, ohne Befund; Fänger-Lücke F-3. Byte-/Segmentbudget, kanonisches Zusatzsegment, Fehler-Rangfolge, vollständige Segmentweitergabe. |
| `src/hexagon/services/mock` | Produktpfad geprüft, ohne Befund; Fänger-Lücken F-1, F-2, F-3, F-5, F-6 und F-7. Interpreter vor Seitenschnitt, Rohsegmente, Servicebindung/Position und Prüfsumme, Ressourcenrang, Header, Folgen und unveränderte Schreibregeln. |
| `src/bootstrap` | Produktpfad geprüft, ohne Befund; Fänger-Lücke F-4. Codecs je Dienst, wirksamer Größenwert, V4-Wege, Default und freie Codec-Version im Mock-Port, `ParseURL` allein im Mock-UseCase verwendet. |
| `src/hexagon/model`, Codec-Schreiber, HTTP-Adapter | geprüft, ohne Befund. Bestehende gemeinsame Pipeline, Sonderform der Rohquery, Modell-Schreibweise und Folgeverweis. |
| `tests/e2e`, `tests/integration` | geprüft; Fänger-Achsen F-2/F-4 sowie F-5; F-8 tatsächlich am Binary einschließlich öffentlicher Basis, fremdem Host, Prozent-Escapes und Querygrenzen, V4 sowie Record und Replay. |
| `spec` und `docs/user` | geprüft, ohne Befund; keine widersprechenden Straten und keine Code-/Meilensteinreferenzen der Architektur hinzugefügt. Vertragsumfang der übrigen Paging-Modi liegt beim benannten Folgeslice. |
| Plan, Größenmarke, `AGENTS.md` und Gate-Stempel | geprüft; Fänger-/Rasterbefunde F-1 bis F-7. Messung und Stempel stimmen, keine Gate-Lockerung, Suppression oder ADR-Inhaltsänderung. |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 7 |
| LOW | 0 |
| INFO | 0 |

**Finding-Klassen dieses Laufs:** Fänger führt nur eine Form der Eingabe · Zweig ohne Lauf unter dem Detektor

## Verdikt

**Merge-blockierend:** ja — die MEDIUM-Befunde betreffen zusagebezogene Fängerlücken. Der geprüfte Produktpfad selbst besteht die vorhandenen und die unabhängigen Ausgangsproben.

**Übergabe:** Findings an den Implementer; die Finding-Klassen gehören in die Slice-Closure §7. Die DoD-Verifikation hat ihren eigenen Lauf. Der Report ist außerhalb des Worktrees geschrieben; der Implementer übernimmt ihn bytegleich und fährt `make docs-check` mit dem übernommenen Report.
