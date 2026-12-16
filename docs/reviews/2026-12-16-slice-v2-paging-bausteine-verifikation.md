# Verifikation – slice-v2-paging-bausteine – 2026-12-16

**Gegenstand:** `slice-v2-paging-bausteine` · Größenbasis `d91cc5d1` · Review-Stand `b9a115e4` · Fix nach Review `79c5001a` · integrierter Prüfstand `47b12f358bce4e00373c2ae30125eabacaf8c0ef` · nachverifizierter Stand `e8a40d8131ed6f23f6c9e6972be1024a1a89f5f0`.

**Rolle:** Verifier, ein Lauf · **Modell:** GPT-6 · **Rollenbeschreibung:** `.claude/agents/verifier.md`.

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

- Slice-Plan §1 bis §6, Review `2026-12-16-slice-v2-paging-bausteine-review` und der Empfänger `slice-v2-paging`.
- `LH-FA-17` d und e, `LH-QA-02`, `LH-RB-01`, `SPEC-160`, `SPEC-168`, `SPEC-169`, `SPEC-172`, `SPEC-173` und `SPEC-177`.
- `ARC-004`, `ARC-011` und die Entscheidung für versionsneutrale Begriffe im Modell. [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)
- `AGENTS.md` §3.10, §3.12 bis §3.18 und §6 sowie `v6.18.1` · `regelwerk/modul-11-verification.md` §Bewusstes Brechen für DoD-Testbehauptungen.

## Verdikt

**Die Befunde aus dem Verifier-Lauf sind behoben.** Die unveränderten Fänger und Zusatzproben sind auf `e8a40d81` grün. Die fünf ursprünglichen Fängerlücken werden im gezielten Nachlauf jeweils aus dem vorgesehenen Grund rot. Es bleibt kein offener HIGH- oder MEDIUM-Befund. Das vollständige Gate ist für `47b12f35` belegt. Der Planner übernimmt die Gate-Bestätigung für den Stand nach dem Fix und die Closure.

## DoD und Entscheidungen

| DoD | Urteil und Beleg |
|---|---|
| URL-Leser | `WithBlaettern` aktiviert die drei Optionsnamen ausschließlich im V2-Adapter. Der unveränderte Parser erfüllt die geprüften Verträge über Optionswerte, Grenzen, unveränderte Token-Weitergabe und Fehlerrang. Die Lücken zwischen Zusagen und Fängern auf dem Ausgangsstand stehen unter den Befunden. |
| Schreiber und Rücklesen | Der V2-Adapter prüft den Link, schreibt ihn als letztes Mitglied hinter `results` und verwendet den vorhandenen Ausgabeweg des Ports. Der Rundlauf prüft den Response-Codec. Der V4-Schreiber weist einen gesetzten Link ab, der V4-URL-Adapter führt eigene Proben. |
| Repo-weites Gate | Der vollständige serielle Gate-Lauf und beide inhaltsbezogenen Stempel sind für `47b12f35` bestätigt. |
| Unabhängiges Review | Bericht liegt für `b9a115e4` vor. Die folgenden Zeilen prüfen die Befundklassen am integrierten Stand und die Nachläufe. |
| Risikostand und Closure | Die dokumentierten Ausgänge, der offene Anschlussfall F-8 und dessen Aufnahme beim Nehmer sind geprüft. Die Closure-Notiz, DoD-Häkchen, Beobachtungen und die abschließende Gate-Bestätigung verbleiben beim Planner. |

## Abgleich mit den Review-Befunden

| Befund | Abgleich mit Zusage und Fänger |
|---|---|
| F-1, B5/B6 | Die Fixrunde führt die fünf unverträglichen Paare, je beide Reihenfolgen und drei Positionen eines weiteren Fehlers. Der passende Test deckt die ausgewählten ungültigen Werte sowie die Kompatibilitäts- und Duplikatfälle. M1 zeigt am Ausgangsstand die Lücke für die Wertgrammatik weiterer Optionen. |
| F-2, B1 | Der direkte Token-Fänger führt Längenpriorität und Codepunkte getrennt von den Bytes der rohen Query, jeweils auf und über der Token-Grenze. Der integrierte Parser liefert für das erste überlange Token `zu_lang` an `query/1`. M2 zeigt die Lücke bei exakt 32768 rohen Query-Bytes im ursprünglichen öffentlichen Fänger. |
| F-3, B2/B3 | Der Fix führt 25 Leerraumzeichen an allen Stellen der drei gültigen Moduswörter und bei sieben Zahlen der Seitengröße. Die Mutationen M3 und M4 wählen einen anderen unbekannten Modus sowie eine Position innerhalb einer gültigen Zahl, die der vorhandene Fänger auslässt. |
| F-4, B7 | Das Raster führt die Übergabe formgültiger Tokens getrennt von der Interpretation im Mock. `SPEC-177` Nr. 4 und 7 c tragen die Entscheidung: Ein gültiges Offset-Token hinter dem aktuellen Fenster ergibt im Mock eine leere Seite ohne Link. Der Basisleser übernimmt es unverändert. |
| F-5 | `01d88dc8` implementierte die Reihenfolge, `a0264955` legte Codepunkte und den Vorrang der Länge ausdrücklich fest. Die Abweichung vom Vor-Code-Vertrag ist in §6 als eingetreten belegt. Der geltende Wortlaut ist in `pruefeToken` und `TestPruefeTokenGrenze` umgesetzt. |
| F-6 | `FolgeLink string` steht in der Übersicht des Schreibports in `SPEC-168` und in der Definition des Modelltyps. |
| F-7 | Die Gates des Review-Stands werden in §6 als grün geführt. Der Stempel und das serielle Laufprotokoll belegen zusätzlich den integrierten Stand. |
| F-8 | Der Grenzfall betrifft das Bilden des Links durch den Mock. Der Nehmer `slice-v2-paging` führt ihn in §1, der DoD und §6. Das Bilden und unveränderte Folgen des Links sind dort Gegenstand der Abnahme. |

## Übrige Zusagen und Raster

| Zusagen | Abgleich mit Vertrag und Beobachtungspunkt |
|---|---|
| B4, B7, B13 und B14 | `SPEC-177` Nr. 1 a, d und e. Doppelte Namen werden je Optionsname einschließlich prozentkodierter Form geprüft. `TestBlaetternDeutetNichtToken` führt rohe und kodierte Tokens einschließlich modusscheinender Texte, `TestBlaetternTokenFehlt` prüft leere und fehlende Werte und `TestBlaetternVerbindung` die drei Modi und alle Reihenfolgen mit den beiden anderen Optionen. |
| B8 und B12 | Beide V4-Adapter führen eigene Fänger. `TestBlaetternNichtGelesen` prüft die V4-URL, `TestFolgeLinkAbgelehnt` den V4-Ausgabeweg. |
| B9, B10 und B11 | `SPEC-177` Nr. 3 und `SPEC-172` Nr. 6 b und 7. Die Writer-Fänger prüfen leeren Link, Wurzel und Set, UTF-8 und Steuerzeichen sowie exakte JSON-Ausgabe mit variierender Anzahl und Ergebnismenge. `TestRundlaufFolgeLink` prüft den zurückgelesenen Link an mehreren Positionen und mit und ohne Anzahl. |
| B16 und B17 | `SPEC-168` Nr. 1, 6 und 9. Der Writer baut den Body vor der einmaligen Abfrage von `ctx.Err()` und ruft auf Erfolg einmal `Write`. `TestFolgeLinkVertrag` beobachtet Reihenfolge und unveränderte Fehlerwerte für Abbruch, Writer-Fehler und Kurzschreiben. Die Rasterzeile zur Wiederholung umfasst gleichen Body und gleiche Darstellung bei direkt wiederholtem Aufruf, nach anderem Link und auf zweiter Instanz. |
| Anwendungsgrenzen des Rasters | `ParseURL` hat keinen Kontextparameter und gibt keinen Link aus. Am Writer kommen fehlender Link, fremde Wurzel und Set, ungültige Zeichen, Abbruch, Schreibfehler und Wiederholung vor. Die neue Bedeutung eines Tokens im Bestand gehört dem angesprochenen Mock-Dienst. |

## Eigene Mutationsproben

Die Proben liefen in netzlosen Docker-Containern mit vier CPUs und 4 GiB ohne zusätzlichen Swap, ohne schreibbaren Host-Mount, unter der gemeinsamen Rechnersperre und im begrenzten Systemd-Scope. Die Quellen stammten aus einem Git-Archiv des jeweiligen Stands. Die Test- und Paketläufe nutzten je einen Prozess ohne Detektor und mit `-count=1`. Der Verifier prüfte die ursprünglichen Fänger und gleich aufgebaute Zusatzproben mit einem Orakel aus dem Vertrag. Die Zusatzproben waren am unveränderten Stand grün.

| Probe | Mutation und Aufruf | Befund auf `47b12f35` |
|---|---|---|
| M1, F-1 | Bei vorherigem Kompatibilitätsfehler und leerem `$select` beendet `leseQuery` das Lesen. Eingabe `paging=snapshot&$skip=1&$select=`. | Leserpaket grün. Zusatzprobe rot mit `option` an `query/2` statt `wert` an `query/3`. |
| M2, F-2 | Nur mit aktivem Paging weist der Parser eine 32768 Byte lange rohe Query ab. Eingabe `paging=offset&x=` gefolgt von 32752 ASCII-`a`. | Leserpaket grün. Zusatzprobe rot mit `zu_lang` an `query` bei 32768 Byte. |
| M3, F-3 | Leser nimmt `paging=legacy` zusätzlich als Modus an. | Leserpaket grün. Zusatzprobe erwartet `wert` an `query/1`, der Mutant liefert Erfolg. |
| M4, F-3 | Leser nimmt U+0020 zwischen den Ziffern von `42` an. Eingabe `customPageSize=4%202`. | Leserpaket grün. Zusatzprobe erwartet `wert` an `query/1`, der Mutant liefert Erfolg. |
| M5, B17 | Nur die Darstellung für jeden zweiten Aufruf mit Link meldet Version `4.0`; die Body-Bytes bleiben gleich. | `TestFolgeLinkWiederholung` bleibt grün. Das Schreiberpaket meldet den neu eingefügten Zustand durch `TestSchreiberOhneZustand`. Die Zusatzprobe meldet die unterschiedlichen Kennzeichen `2.0` und `4.0`. |
| M6, B15 | Im Composition Root erhält `satzVersion2` zusätzlich `WithBlaettern()`. Der Verifier baute das Binary aus dem mutierten Quelltext. | `TestE2EMock/V2_ohne_Blättern` ist mit Original-Binary grün und mit Mutant rot. Mit Token kommen HTTP 404 und `ODR-E7001` statt HTTP 501 und `ODR-E6006`. Ohne Token bleibt die Workspace-Prüfung erreichbar. |

B15 hat zwei Beobachtungspunkte. `TestEinhaengungBlaettern` prüft die Adapter-Option für alle drei Namen. Der HTTP-Differenztest prüft die Einhängung des gebauten Binary samt Version der Fehlerdarstellung. Bei B17 liegt der zweite Beobachtungspunkt in der Strukturprüfung des zustandslosen Schreibers. Die Darstellung selbst wird bei der wiederholten Ausgabe beobachtet.

Leser- und Schreiberprobe sind in `/tmp/paging-verifier/mutations.log` belegt. Hostlast beim gemeinsamen Lauf 1/5/15 Minuten vorab 9,18/10,44/12,71 und danach 8,77/10,03/12,37. Die Binary-Probe in `/tmp/paging-verifier/binary.log` verwendete `odata-recorder:integration` mit Digest `sha256:2a61cf119a2d936723df7218dcaba99791f518cd763318672ea70dd30373d4ac`. Hostlast vorab und danach 8,77/10,03/12,37. Die Implementer-Protokolle `2026-12-16-fix-mutationen.log` und `2026-12-16-integrierte-mutationen.log` unter `/tmp/paging-implementer/` zeigen vier und zwei ursachengenau rote Mutationen. Die älteren 63 Mutationen sind im Plan überliefert. Einzelprotokolle dazu waren zur Verifikation nicht verfügbar.

## Nachlauf auf `e8a40d81`

Der Nachlauf ist in `/tmp/paging-verifier/nachlauf.log` belegt. Die SHA-256-Werte der beiden Testdateien im Container stimmen mit dem Git-Archiv überein (`7a1962d2…` für den Leser, `f4894724…` für den Schreiber). Die Nullproben waren grün. Fünf von fünf Mutationen waren im benannten Fänger rot, je ein Prozess ohne Detektor. Die vom Verifier abgelesene Hostlast bei vier Container-CPUs lag vor dem Lauf bei 6,16/8,44/11,37 und danach bei 6,94/8,50/11,34.

| Befund | Abdeckung und Nachweis |
|---|---|
| F-1, M1 | `TestBlaetternRang` führt pro fünf Paaren und beiden Reihenfolgen 22 ungültige dritte Optionen, zwei Kompatibilitätsfehler und zwei Duplikate an drei Positionen. 60 weitere Fälle setzen einen leeren, ungültig kodierten oder grammatisch ungültigen Wert an ein Ende des Paars. M1 meldet in allen zehn Paarreihenfolgen `option` statt `wert`. |
| F-2, M2 | `TestBlaetternQueryGrenze` prüft 45 Fälle aus drei Längen, fünf Formen mit und ohne Token und drei Füllwerten. M2 wird in den 15 Fällen bei genau 32768 Byte rot. Der direkte Token-Fänger und der öffentliche Test der Token-Grenze bleiben als eigenständige Beobachtungspunkte erhalten. |
| F-3, M3 und M4 | `TestBlaetternFremdeModi` führt alle Wörter bis Länge zwei aus 64 ASCII-Symbolen und alle ASCII-Schreibweisen von `auto` und `legacy`. Die Prüfgrenze für sonstige längere Wörter und die Folge für Clients stehen in §6. `TestBlaetternGroesse` führt alle 25 Leerraumzeichen an jeder Stelle aller 1000 gültigen Größen, zusammen 97325 Fälle. M3 und M4 werden jeweils mit Erfolg statt der erwarteten Ursache `wert` rot. |
| B17, M5 | `TestFolgeLinkWiederholung` erfasst die vollständige Darstellung neben den Body-Bytes. Bei direkter Wiederholung und nach einem anderen Link meldet der Fänger `4.0` statt `2.0` bei identischem Body. Ein separater Implementer-Mutant prüft den Content-Type. |

Die ergänzenden zehn roten Implementer-Proben stehen in `/tmp/paging-implementer/2026-12-16-verifier-fix-mutationen.log`. Sie führen unter anderem einen ungültigen Paarwert, einen zweistelligen fremden Modus und NBSP innerhalb einer anderen Seitengröße.

## Gates, Größe und Plan-vs-Code-Diff

`/tmp/paging-implementer/2026-12-16-paging-47b12f35-gates.log` belegt den seriellen vollständigen Gate-Lauf. Vor dem Schreiben dieses Berichts stimmten `.harness/state/gates-passed.head` mit `47b12f35` und `.harness/state/gates-passed.diffsha` mit dem neu berechneten Hash überein. Das Protokoll zeigt frische Läufe von `pruefung test` und `pruefung race` sowie frisches Lint, elf Integrationsstufen, Contract, Determinismus, Sicherheit und Image. Als `CACHED` markiert sind Abhängigkeits- und Kopierschritte sowie die Werkzeugbauten `pruefung`, `groessenmarke`, `katalog-bin` und `zeichen`. Die eigentlichen Größen- und Zeichenprüfungen liefen.

Die Summierung aus `git diff --numstat d91cc5d1..47b12f35` über die Dateien des Größenblocks ergibt **1139 Zeilen bei Marke 2300**. Dieselbe Messung für `e8a40d81` ergibt **1230 Zeilen bei Marke 2300**. Die übernommenen Filteränderungen an `parser.go` zählen gemäß der geplanten Metrik mit. Die Produkt- und Testpfade im Vergleich mit dem aufgenommenen `main` liegen im Größenblock. Der Versionssatz und die Wahl im Composition Root folgen dem Beschluss zum gemeinsamen Modell und den getrennten Adaptern. Der Slice ändert im Kern die Modelle `Blaettern` und `CollectionAntwort` und bleibt in den vorgesehenen Reader- und Writer-Adaptern. Die Abweichung im historischen Vertragszeitpunkt ist unter F-5 genannt.

## Befunde und Übergabe

| ID | Kategorie am Ausgangsstand | Befund | Stand |
|---|---|---|---|
| V-1 | MEDIUM | Fehlerrang nach einem unverträglichen Paar blieb für weitere ungültige Optionswerte ungefangen. | Behoben in `e8a40d81`, M1. |
| V-2 | MEDIUM | Der öffentliche Fänger unterschied an der Rohquery-Grenze die letzte gültige Länge von einer um ein Byte niedrigeren Grenze nicht. | Behoben in `e8a40d81`, M2. |
| V-3 | MEDIUM | Fänger und Plan ließen die Prüfgrenze fremder Modi und Leerraum innerhalb gültiger Seitengrößen offen. | Behoben in `e8a40d81`, M3 und M4. |
| V-4 | MEDIUM | Die Wiederholungsprobe verglich den Body ohne die Darstellung. | Behoben in `e8a40d81`, M5. |
| V-5 | INFO | F-8 betrifft das Bilden eines aufrufbaren Links durch den Mock bei maximaler Query-Länge. | Beim Nehmer `slice-v2-paging` in §1, §2 und §6 aufgenommen. |

Der Planner erhält den Bericht als `2026-12-16-slice-v2-paging-bausteine-verifikation`. Der Bericht ist auf Rohbytes gegengelesen.
