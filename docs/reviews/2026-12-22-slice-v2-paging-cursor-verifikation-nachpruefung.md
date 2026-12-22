# Gezielte Verifier-Nachprüfung V-F1/V-F2 — slice-v2-paging-cursor — 2026-12-22

**Rolle:** Verifier (GPT-6, unabhängiger Kontext) · **Empfänger:** Planner.

**Prüfgegenstand:** HEAD `7e8188b93edb390e6d730eec337ec6b4b9bc2c2f`, Tree `40341e3eea7e7412db4091b720768898a7dad8a3`, sauberer Arbeitsbaum, kanonischer Hash `ab1d396de7469d898f381009f065a32a64169b4670ef254e5d57c6c8770784f1`. Gezielt die beiden im eingefrorenen Verifier-Bericht zu `b19776a6` ausgewiesenen MEDIUM-Befunde V-F1 und V-F2. Der damalige Verifier-Bericht `2026-12-22-slice-v2-paging-cursor-verifikation.md` ist mit `/tmp/odata-cursor-verifier-bericht.md` bytegleich (SHA-256 `ff412fa8a191edff4ff491344249cffd85296578b7503955bb3db7fcfb7962bc`), der Reviewbericht `2026-12-22-slice-v2-paging-cursor-review.md` behält SHA-256 `f38b76d20ef0e8573f0183baaf2de6516f55fd040c2af6a49eaeea8e6268dc55`.

**Prüfgrundlage:** `LH-FA-17` d, `LH-QA-02`, `LH-QA-05`, `LH-RB-01`, [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md), `SPEC-177` Nr. 5/7 c, `SPEC-162` Nr. 1/2, `SPEC-173` Nr. 4/8/12, `SPEC-195` Nr. 10/11 und `SPEC-196` Nr. 2/5, `AGENTS.md` §3.10, §3.15–3.18, `SPEC-128` Nr. 12, Baseline `v6.18.1` · `regelwerk/modul-08-agentenrollen.md` §Rollen-Sequenz für einen Slice und §Rollen-Regeln. Die gezielte Nachprüfung bestätigt die Fixes der vorangegangenen unabhängigen DoD-/ADR-Verifikation.

## Prüfung der beiden Vertragsklassen

**V-F1 (C8, Fehlerort bei einem benötigten überlangen Cursor-Folgetoken).** `SPEC-177` Nr. 5 fordert E6006/HTTP 501 mit Ursache `option` am Paging-Segment vor dem Antwortschreiber. `SPEC-162` Nr. 1/2 trägt nichtleere Ordinalsegmente und einmalige Dekodierung. Die ursprüngliche Lücke waren 94 von 96 Namensformen. `TestCursorBudgetOrt` in `src/hexagon/services/mock/paging_cursor_test.go` führt nun die volle Namensgrammatik aus `pagingNamen("paging")`, mit eigener Kontrolle der Dekodierung und Eindeutigkeit. Unabhängig nachgerechnet ergeben die sechs Buchstaben 96 Namensformen (fünf Zeichen je zwei Formen und das `n` je drei). Das Raster führt jede Namensform an allen 64 nichtleeren Segmentpositionen sowie GET/HEAD und Erst-/Folgeseite, insgesamt 24576 F1-Fehleraufrufe. Das Orakel setzt den erwarteten Ort aus der vorab gewählten Ordinalposition. `pagingOrtSegmente` nutzt nichtleere Segmente mit Leersegmenten dazwischen. Die Folge nimmt den zusätzlichen kanonischen Token am Ende auf. Das tatsächliche `*inbound.Fehler`-Objekt, Code, HTTP-Status und typisierte `KompatFehler`-Ursache/Ort werden geprüft. Die Portzählung erwartet je genau einen Coverage- und Entity-Aufruf, keinen Collection-Schreiber und die Nullwert-Antwort.

Die Fixture enthält denselben 6500 Byte langen kanonischen Stringwert im Payload und als schlüsselförmiges Literal im EntityKey. Eigenständige Berechnung im Prüfkontext ergibt für den Grundquery und diesen Schlüssel eine Token-Ausgabelänge von 17555 ASCII-Bytes (einschließlich Bindung und SHA-256). Der kleine Vorseitenlink wird tatsächlich hergestellt, die erwartete Position unabhängig verglichen. GET und HEAD führen als Gutfall die benötigte lange Position als letzte Entity ohne weiteren Link aus. Mit zusätzlicher hinterer Entity brauchen beide Seitenwege das Folgetoken und erhalten den Fehler. Damit deckt der Fänger die ursprüngliche Ausgabefehlerortklasse.

In §6 steht ein quantifiziertes Negativ für zusätzliche Kreuzkombinationen. Aus den 95 kodierten Namensformen und den möglichen nichtleeren Segmentanzahlen und Positionen 1 bis 64 ergeben sich 197600 Kombinationen pro Methoden-/Seitenklasse. 6080 davon führt die volle Namensachse bei Segmentzahl 64, 191520 bleiben in dieser Projektion ungeführt. Der Aufwand wächst durch die mehrfach erforderliche Auswertung der langen Schlüssel. Die Betriebsfolge ist die Möglichkeit eines ungefangenen Defekts allein bei einer anderen Segmentanzahl oder Rohquery-Kombination. Die Namens-, Ordinal-, Methoden- und Seitenachsen, auf denen der Befund beruht, sind vollständig geführt. Die Begrenzung ist unabhängig von der Größenmarke.

**V-F2 (C7, Fehlerort eines syntaktisch lesbaren ungültigen Tokens).** `SPEC-177` Nr. 7 c fordert E6005/HTTP 400 mit Ursache `wert` am tatsächlich benannten Token-Segment vor den Datenports. Der ursprüngliche Nachweis führte zwei Namensformen im Fehlerzweig, obwohl der gültige Folgelink alle Namen führte. `TestCursorTokenFehlerNamen` nutzt nun denselben vollständigen Generator aus `pagingNamen("$skiptoken")` wie die unabhängig geprüften 5184 Namensformen des Offset-Fängers. Der Gültigkeitszweig `TestCursorFolgeSegmente` bleibt geführt. Die Namensmenge wurde unabhängig als kartesisches Produkt aus literalen Zeichen und einmaligen Prozentkodierungen nachgerechnet. Das Fehlerorakel nutzt den lesbaren Tokenwert A, den erst der Dienst ablehnt, und zählt unabhängig die nichtleeren Rohsegmente vor der Einfügeposition. Es führt 5184 Namensformen an 19 Rohpositionen, GET und HEAD, insgesamt 196992 Fehleraufrufe. `pagingFehler` fordert den konkreten Inbound-Fehler mit Status, Cause und Ort samt Nullwert-Antwort und unterbliebenen Daten-/Antwortschreiberaufrufen. Der separate Fänger `TestCursorTokenOrte` führt alle nichtleeren Segmentanzahlen 2 bis 64 und sämtliche Positionen mit zwei Namensformen sowie die kanonische 65-Endform, jeweils den gültigen und den ungültigen Tokenweg.

Das akzeptierte Negativ ist für den Fehlerzweig nun in §6 explizit enthalten. Je Methode gibt es 10777537 Elemente der Projektion Name × nichtleere Segmentzahl × Position. Die feste Rohquery trägt 16 Ordinalklassen je Name, die getrennte Probe alle 2079 Positionen plus die Endform. Damit sind in dieser Projektion 87071 Klassen geführt und 10690466 ungeführt. Die Zahlen wurden unabhängig nachgerechnet. Ein vollständiger Kreuzlauf erfordert über 21 Millionen Dienstaufrufe. Die Betriebsfolge ist ein Defekt, der allein die Kombination einer bestimmten Namenskodierung mit einer anderen Segmentzahl, Position oder Rohquery betrifft. Die ursprüngliche Namensformachse im Fehlerzweig ist vollständig geführt. C7s weitere Tokenform-/Bindungs-/Positionsprüfungen laufen in den vorhandenen eigenen Fängern, die gelesenen Tokens erreichen bei allen Verstößen dieselbe dienstseitige Fehlerortstelle in `leseBlaetterSeite`. Die beiden fehlenden Fehlerort-Namensachsen sind damit im Fixstand hergestellt.

## Plan, Gate und Fixnachweis

Der Fixcommit `ca9d06d9b921bb11b0371d22d103ecd1fcef9db6` ändert die zwei vorhandenen Testpfade `src/hexagon/services/mock/blaettern_test.go`, `src/hexagon/services/mock/paging_cursor_test.go` und Plan. Der Proofcommit `7e8188b9` schreibt den isolierten Nachweis fort. Die Produktdateien und ADR sind gegenüber `b19776a6` bytegleich. Die unabhängige Messung über die 16 Blockpfade des Plans gegen `e00a3ee4` ergibt 1961 Einfügungen + 90 Löschungen = 2051 (vor Fix 1982, feste Marke 1900, begründete Überschreitung bis 2100). Die Nachführung der Fänger erfolgt im gleichen Plangegenstand, mit gemessener und begründeter Überschreitung nach `SPEC-128` Nr. 12.

Beim Implementer-Fixnachweis wurden die 9 Einträge des Manifests und ihre einzelnen Zieltestprotokolle unabhängig nachgezählt. Alle ORIGINAL/RESTORE-Paare stimmen byteweise unter SHA-256 und mit dem aktuellen Produktpfad überein. Alle 9 Zieltests rot (je 1/1) mit konkretem kausalem Ergebnis, ohne Buildfehler, Panic oder Timeout. Die Mutationen V08 und V09 führen E6006/option bzw. E6005/wert mit falschem Ort. Vollständig kodierte Namen, HEAD-Folgeseite, letzte Ordinalposition, bestehender C8-Ort und C9-Folgelink sind als weitere isolierte Fänger geführt. Nullphase vor/nach grün, einmaliger Race-Zeitindikator der drei geänderten Fänger grün, Lint grün. Fixlog `/tmp/odata-cursor-verifierfix-probes-ca9d06d9.log` SHA-256 `2c2aad2391994a68913d9a26ff82f2d8ad830ff26b71286358de97aa0025e183`.

Vollgate des Implementers 20:54:38–21:25:18 CET am exakt geprüften HEAD/Tree, Gate-Exit 0. Kanonischer Hash vor/nach sowie Gate-Stempel HEAD/Hash entsprechen dem Prüfgegenstand und der unabhängig ausgeführten Host-Hashprüfung. `/tmp/odata-cursor-verifierfix-gates-7e8188b9.log` SHA-256 `c455b2bae01117cb59e60c12bc377f2c0aa6902ff52ecd42401efe087291d591`. Unit-Stufe 543,8 s, Race-Stufe 1017,4 s, längster Race-Paketlauf Bootstrap 395,425 s, Mock 379,899 s. Binary 11/11 und Lint grün, Größenmarke 2051/1900 mit begründeter Überschreitung. Die Zeiten kennzeichnen die Läufe.

## Eigene gezielte Gegenproben

Exaktes git-Archiv `/tmp/odata-cursor-verifier-nachpruefung-7e8188b9.tar` SHA-256 `ad74df503515341193712426370722fcda62cffcbe7b944c11662599f8b2b775`. Prüfbild `sha256:b91ca38f3a970e27862b6c324cb1b756ed417407a98e493f865d933f3016393c`. Linux systemd-Scope CPUQuota=400%, MemoryMax=4G, MemorySwapMax=0, gemeinsame Rechnersperre, Docker-Wrapper und Container 4 CPU/4 GiB, `--network none`, `--read-only`, temporäres Container-Dateisystem, Archiv per stdin, `GOPROXY=off`, `GOFLAGS=-mod=readonly`. Vier isolierte Normalproben je eigener Testprozess. V08/V09 sind byteidentisch zu den ursprünglich unabhängigen Varianten, V10/V11 führen je eine zusätzliche gültige Namensform und konkret andere Orts-/Methoden-/Seitenkombination. Nach jedem Lauf vollständiger Originalhash des mutierten Pfads, Vor- und Nachnullprobe der beiden Fehlerort-Fänger und der getrennten Token-Ortprobe.

Lauf 21:28:21–21:29:08 CET, Exit 0 des Probetreibers. Log `/tmp/odata-cursor-verifier-nachpruefung-7e8188b9.log` SHA-256 `36fcf50b24a4ba91e208afeffb1e5cec34089073be671224356ed2fe050c9010`. Vorherige Nullprobe grün (7,447 s), Schlussnullprobe grün (9,315 s). Alle vier mutierten Dateien nach den isolierten Läufen auf Original-SHA-256 `37761c6d2d8d5c09c9edd76e9c279babd5ad1b284ff4898fdc1279472afe660c` zurückgesetzt und gegengeprüft. Die gespeicherten Varianten V08 und V09 stimmen mit den ursprünglich unabhängigen Varianten SHA-256 `6b4f3d7c1f60126371a53baa9c2a4c4f0b776243137d0e92979a16f8bf12bcd6` bzw. `d923ddc7596e2ba01c06ad8800e2102a635b35f9366c92e24e4843f0369e8244` überein.

| Probe | Verletzung | Tatsächliche kausale Rotmeldung |
|---|---|---|
| V08 | F1-Fehlerort bei `p%61ging` als allgemein `query` ausgeben. | `TestCursorBudgetOrt` rot (1/1). 256 Ortsabweichungen, jede der 64 Positionen in vier GET/HEAD × Erst-/Folgeseiten-Subtests dieses Namens. E6006/option am falschen Ort. |
| V09 | Token-Namensform `$sk%69ptoken` bei Fehlerortbestimmung übergehen. | `TestCursorTokenFehlerNamen` rot (1/1). E6005/wert mit `query` statt `query/1`, GET-Rohstelle 0. |
| V10 | Fehlerort allein bei GET-F1-Folgeseite, neuer gültiger Name `%70a%67%69n%67` an `query/64`, auf `query` ändern. | `TestCursorBudgetOrt` rot (1/1). Genau eine Ortsabweichung im GET/Folge_true-Subtest dieses Namens, erwarteter Ort `query/64`. |
| V11 | Fehlerort allein bei HEAD mit ungültigem Cursor-Token und neuem gültigem Namen `%24%73k%69p%74ok%65n` an `query/11` auf `query` ändern. | `TestCursorTokenFehlerNamen` rot (1/1). E6005/wert mit `query` statt `query/11`, HEAD-Rohstelle 11. |

Alle vier normalen Zieltest-Prozesse melden genau den beschriebenen Fehler, ohne Buildfehler, Panic oder Timeout. Die zusätzlichen Namensformen gehören nachweislich zur jeweiligen Grammatik. Die konkreten Fehlorte der beiden neuen Elemente sind in den vollständigen Klassen geführt. Hostlast (1/5/15 min), Messender Verifier:

| Lauf | Vorher | Nachher |
|---|---|---|
| Vor-Null | 10,42/13,20/16,08 | 12,79/13,56/16,15 |
| V08 | 12,79/13,56/16,15 | 12,32/13,45/16,10 |
| V09 | 12,32/13,45/16,10 | 12,14/13,39/16,07 |
| V10 | 12,14/13,39/16,07 | 14,29/13,82/16,19 |
| V11 | 14,29/13,82/16,19 | 15,47/14,07/16,26 |
| Nach-Null | 15,47/14,07/16,26 | 16,22/14,27/16,30 |

## Verdikt

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 0 |
| LOW | 0 |
| INFO | 0 |

**Gezielte Nachprüfung PASS.** Beide früher offenen MEDIUM-Befunde V-F1/V-F2 sind durch den vollständigen Namensachsen-Nachweis und die gezielten unabhängigen Mutationen einschließlich anderer Elemente ihrer Klassen behoben. Die expliziten Negativgrenzen stehen mit Grund, Maß und Betriebsfolge im Plan. Die ursprüngliche unabhängige DoD-/ADR-Verifikation gilt mit diesen beiden behobenen Befunden. Der geprüfte Produktstand ist im ursprünglichen Arbeitsbaum sauber und unverändert. Die Rechnersperre ist seit 21:29:08 CET freigegeben. Die Verifikation übergibt die bestätigten Fixes an den Planner zur Closure.

Rohbytes und genau ein EOF-LF der Datei `/tmp/odata-cursor-verifier-nachpruefung.md` und der vier Gegenproben-Fixtures `probes/V08.go` bis `probes/V11.go` wurden nach dem Schreiben gegengelesen. Keine unbeabsichtigte Escape-Folge, kein BOM oder NBSP.
