# Verifikation: slice-v2-datetimeoffset — 2026-12-22

**Prüfart** · DoD, Entscheidungs-Konformität und Plan gegen Code.

**Gegenstand** · `b693a206..50a9dcd472f1a63e85793b7339b8803d700cadcd` (52 Dateien), sauberer Prüfstand des Slice-Zweigs. **Rolle** · Verifier, ein Lauf · **Modell** GPT-6.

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

**Eingang**

- `slice-v2-datetimeoffset` §1–§6, insbesondere die Zusagezeilen D1–D19, Randformen und Fehlerpaare. Review `2026-12-22-slice-v2-datetimeoffset` (F-1 bis F-4), dazu der präzisierte Importvertrag in `b92b8dc6` und die Fix-Commits `30babcbb` und `50a9dcd4`.
- `LH-FA-17` f, `LH-FA-18`, `LH-QA-02`, `LH-RB-01`; [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) Bedingungen a bis d.
- `SPEC-110` Nr. 2, 9, 17–19, `SPEC-125` Nr. 11, 14, `SPEC-126` Nr. 9–11, `SPEC-127` Nr. 2, 4, 5, 9–11, 14, 15, 17, `SPEC-129` Nr. 4, 20, `SPEC-139` Nr. 2, `SPEC-166` Nr. 2–6, `SPEC-167` Nr. 3, `SPEC-168` Nr. 1, 4, `SPEC-170` Nr. 2–4, `SPEC-171` Nr. 5, 7, 8, `SPEC-172` Nr. 4–9, `SPEC-173` Nr. 3, 5, 10, `SPEC-175` Nr. 8, `SPEC-193` Nr. 3 und `SPEC-196` Nr. 3, 7. Sicht `ARC-001`, `ARC-011`.
- `AGENTS.md` §3.10, 3.12–3.18, `harness/README.md`, `v6.18.1` · `regelwerk/modul-08-agentenrollen.md` und `regelwerk/modul-11-verification.md`.

## Verdikt

**Closure blockiert.** V-1 (MEDIUM) betrifft die Abdeckung der Ausgabe eines gültigen Versatzes an seiner Bereichsgrenze. Der unveränderte Produktcode besteht das unabhängige Raster aller 2879 kanonischen Minutenversätze. F-1 bis F-4 sind im Rahmen der im Handoff-Plan angegebenen Prüfgrenzen bestätigt. Es gibt keinen HIGH-Befund.

## DoD

| Punkt aus §2 | Urteil | Beleg |
|---|---|---|
| Werte, gemeinsame Typmenge, Ausgabeformat je Dienst, Fehler vor Import-Publikation | Nachweis offen | Metadaten führen das Merkmal der deklarierten Zeit-Property einschließlich geerbter und Schlüssel-Properties. `propertyUnterstuetzt` ist die gemeinsame Prüfung der drei Codec-Einstiegspunkte. Import, Client-Body, Schreiberfehler und Service-Einstellung sind im Code und den Sensoren belegt. V-1 betrifft die Abdeckung gültiger Ausgabeversätze nach `SPEC-172` Nr. 9 d. |
| URL, Schlüssel, Vergleich und Ordnung nach Zeitpunkt | erfüllt | `TestZeitliteralFehler`, `TestZeitpunktOrdnungMitVersatz` und `TestV2ZeitpayloadGleichstand` grün am Original. Die eigenen D8- und D9-Mutationen sind aus dem erwarteten Grund rot. |
| Rundlauf am Binary, Handbuch | erfüllt | Vollgate führt `TestE2EAdmin/V2_DateTimeOffset` in der Admin-Stufe. Der E2E-Fall prüft die Aufnahme- und Replay-Bytes, Import, Mock-Lesen je Zeitformat, beide Zeitdeklarationen, Filter und gelieferte Adresse. Die Betriebsanleitung nennt Ausgabe, Query-Escaping und den Import mit einer neuen Kennung für unbeobachtete Altwerte. |
| `make gates` grün | erfüllt | Vollständiger Implementer-Lauf am Prüfstand mit Exit 0; HEAD- und Working-Tree-Hash-Stempel stimmen. |
| Unabhängiger Review mit Report | erfüllt | Review `2026-12-22-slice-v2-datetimeoffset` liegt vor. Seine vier Befunde und ihre Fänger sind gegen den geänderten Vertrag aufgelöst. |
| Closure-Notiz, Register, Risikoausgänge, Paarungen | offen, Planner | §2 ist vor der Closure unausgefüllt, §7 trägt den Platzhalter. Die Verifikation blockiert die Closure wegen V-1. |

Die schreibende V2-HTTP-Abnahme für `LH-FA-17` f folgt nach §6 dem Kriterium M8 und der Verdrahtung in `slice-v2-mutationen`. Im geprüften Stand ist der V2-Satz gemäß `SPEC-139` Nr. 11 b und `SPEC-192` Nr. 3 lesend. Der Slice prüft den Client-Body-Leser und den gemeinsamen Workspace-Schreibpfad über ihre Einstiegspunkte. Der Nehmer führt in §1 und in seiner DoD die Verdrahtung der V2-Mutationen und den Schreib-Rundlauf am Binary.

## Sensoren und Messung

Der übernommene Gate-Log liegt unter `/tmp/datetimeoffset-gates-50a9dcd4.log`. Der Aufruf wurde um 09:48:11 eingereiht, die Logdatei endet um 10:22:24 (Ortszeit). Der frische Produkt-Testschritt meldet nach 518,7 s `pruefung test: ok`, der Race-Schritt nach 766,7 s `pruefung race: ok`. Der Lint-Schritt meldet 0 Befunde. Der Verifier hat den Stempel `gates-passed.head` mit `50a9dcd472f1a63e85793b7339b8803d700cadcd` und den Stempel `gates-passed.diffsha` mit der Ausgabe von `working-tree-hash.sh` verglichen. Beide Arbeitsbaum-Hashes waren `d43863a9ea384ad637c33fbd3ed0ea4012f9bb07ba8726184b6877a8193fdb28`. Ein-Minuten-, Fünf-Minuten- und Fünfzehn-Minuten-Last bei Einreihung des Gate-Laufs 13,68/12,37/13,04, aufgezeichnet vom Implementer in `/tmp/datetimeoffset-gates-50a9dcd4.start`.

Die Messung nach §4 und `SPEC-128` Nr. 1 über die dort deklarierten Pfade ab `33b163a72555f663977a891a6c253bf23a0e902f` bis zum Prüfstand ergibt 3985 Einfügungen und 190 Löschungen, insgesamt 4175 Zeilen in 51 Dateien bei Marke 2700. Darin liegen laut Plan 1317 Zeilen des Linknachweis-Modell-Slice und 73 Zeilen des Paging-Merge. Die dokumentierte Überschreitung mit Grenze 4200 und das Ergebnis von `make groessenmarke` stimmen mit der Messung überein.

Die übernommene Fixrunde weist 29 rote Varianten aus (`/tmp/datetimeoffset-fix-mutation-logs/`), der Nachlauf nach der Lint-Korrektur sieben (`/tmp/datetimeoffset-lintfix-mutation-logs/`). Alle 36 Logdateien enthalten einen Testfehler; keine enthält einen Übersetzungsfehler oder einen Panic. Die zugehörigen Sammelprotokolle sind `/tmp/datetimeoffset-fix-mutations.log` und `/tmp/datetimeoffset-lintfix-focus.log`. Die §3-Tabelle des Plans nennt die beobachteten Fehler. Für die eigenen elf Prozesse gelten die nachstehenden Belege.

Der eigene Prüfbaum stammt per Git-Archiv aus `50a9dcd4`. Das Testimage der Go-Umgebung ist `sha256:d3f9cc6b87544f701388a209f79ce893b675eb3050b52a7051ef1cebcf16fe24`. Beide Container-Aufrufe verglichen `go.mod` und `go.sum` im Archiv mit der Image-Kopie, bytegleich. GNU `make` lief mit Docker im systemd-Scope unter `/tmp/odata-recorder-heavy.lock`, mit schreibgeschütztem Scratch-Quellmount, ohne Netz, vier CPUs, 4 GiB RAM und ohne zusätzlichen Swap. Die Änderungen an den Testobjekten lagen innerhalb des Containers. Der Hauptlauf wurde um 10:26:34 eingereiht und endete um 10:33:57 mit Exit 0. Die Nullprobe über sechs Pakete war grün (je Paket in Sekunden: Modell 0,003, JSON V2 0,854, URL V2 0,005, Import 0,412, Bootstrap 2,551, Integration 0,582). Neun verschiedene kompilierende Produktcode-Mutanten wurden in zehn Prozessen des Hauptlaufs und in einem gezielten weiteren Prozess derselben Verifikationsrunde geprüft, je `go test -count=1` ohne Detektor. Neun Prozesse wurden rot, zwei blieben grün. Der gezielte Prozess zur D11-Ausgabegrenze endete um 10:37:54 mit Exit 0.

Für die eigenen Prozesse wurde die Hostlast nicht vor und nach jedem einzelnen Lauf erhoben. Der Offset-Paging-Lauf zeichnete am selben Rechner um 10:37:44, vor dem anschließenden D11-Prozess, die Hostlast 25,14/14,49/14,00 auf (Messender: Offset-Paging-Implementer, `/tmp/odata-paging-mutation-run.log`). Die Laufzeiten dienen der Identifikation der Einzelprozesse. Es wird keine Laufzeitverbesserung oder Häufigkeit eines Wahrscheinlichkeitsfängers behauptet.

Die Hauptlogdatei ist `/tmp/datetimeoffset-verifier-50a9.log`, die Einzeldiagnosen liegen unter `/tmp/datetimeoffset-verifier-50a9/logs/`, der gezielte D11-Lauf unter `/tmp/datetimeoffset-verifier-50a9-zone.log`. SHA-256 der unabhängigen JSON-Prüfdatei `src/adapters/driven/odata/jsoncodecv2/verifier_datetime_test.go` im Scratch-Archiv: `ff03c7493c0950ce3415740d2ba79a5318f92650c6b9d6988521e238be9c078e`; der Bootstrap-Prüfdatei `src/bootstrap/verifier_datetime_test.go`: `1e2bd785a8e85027ddfec8fe3e1f837ef1d0f30ac1646496fe2081c2bd1595b2`. Die beiden Prozesse zur D11-Bereichsgrenze verwenden dieselbe mutierte Produktdatei (SHA-256 `92d369eafddf5ce9490edc699bd08c0c56a6a8e9d9395f1fe5f28f165bd6b63e`).

## Gegenproben an den Review-Klassen und den DoD-Zusagen

| Probe | Klasse und Fänger | Eigene Mutation | Ergebnis je Prozess |
|---|---|---|---|
| D9 / F-1 | Zeitpunktgleichheit bei den sechs Vergleichsoperatoren. `TestZeitpunktOrdnungMitVersatz` führt 324 geordnete Paare. | Bei `ne`, gleichem UTC-Text, zwei Versätzen und positivem rechtem Versatz den Versatz einbeziehen. | rot · gleicher UTC-Wert mit `+00:00` und `+02:00` ergibt fälschlich wahr. |
| D11 / F-2 | Bruchlängen, Vorzeichen und Epochenseiten. `TestZeitSchreibformen` führt 150 Gutfälle des Rasters und sechs Einzelfälle. | SAP-Ausweichform bei zwölf Bruchziffern und negativem Versatz auslassen. | rot · SAP-Millisekundenliteral statt Ortszeit mit zwölf Bruchziffern, auch vor der Epoche. |
| D15 / F-3 | Wirksame markierte Schlüssel-Properties an beiden Codec-Aufrufstellen. | Die Versatzprüfung allein für `ZeitKey` auslassen. | rot · `TestZeitImportUngueltigerPortwert`, fehlender Versatz erreicht Publikation. |
| D15 / F-3 | Nichtleerer Versatz am Marker eines unmarkierten Werts. | Markern an unmarkierten Properties einen Versatz erlauben. | rot · `TestZeitImportUngueltigerPortwert`, Legacy-Marker mit `+00:00` erreicht Publikation. |
| D15 / F-3 | Rang der aktuellen Entity gegenüber Typ- und Wertkonflikt. | Versatzprüfung allein an der ersten Beobachtung ausführen. | rot · `TestZeitImportUngueltigerPortwertRang`, bei späterer ungültiger Entity `ODR-E6101` statt `ODR-E9001`. |
| D17 / F-4 | Dateieigener Formatverstoß neben Doppelsatz bei wirksamem V4. | Bei implizitem V4 und gesetztem Einzelwert den Formatverstoß für `iso8601` auslassen. | rot · `TestDateTimeFormatRang`, die Zeile am Datei-Eintrag fehlt. |
| D17 / F-4 | Kombination von Doppelsatz und späterer Dienstposition. | Formatprüfung bei gesetztem Einzelschlüssel nur für spätere Dateieinträge auslassen. | grün · `TestDateTimeFormat*`. Dokumentierter Negativbereich in §6. |
| D17 / F-4 | Dieselbe Mutation, unabhängiges 864-Zellen-Raster. | Wie vorherige Zeile. | rot · `TestVerifierDatetimeQuellenPositionModus`, in `record` fehlt bei Dienst 1 einer Zweierliste die Zeile am Datei-Eintrag. |
| D8 | Formfehler und Ursache des unpräfigierten ISO-Literals. | ISO-Kandidaten nach ungültiger Zeitform unter die verbleibenden V4-Formen einordnen. | rot · `TestZeitliteralFehler`, `wert` statt `literal` in beiden Vergleichsrichtungen und beiden Listenformen. |
| D11 / V-1 | Maximaler gültiger positiver Minutenversatz in SAP-Ausgabe, unabhängiges Raster. | Die kompakte Zone `+2359` in `+2300` ändern. | rot · `TestVerifierAlleZonen` liefert für `1969-12-31T23:59:59.999Z` mit `+23:59` den SAP-Text `/Date(-1+2300)/` statt `/Date(-1+2359)/` (0,468 s). |
| D11 / V-1 | Dieselbe Mutation, vorhandener Repo-Fänger der Zeitwerte. | Wie vorherige Zeile. | grün · `go test -count=1 ./src/adapters/driven/odata/jsoncodecv2 -run '^TestZeit'` (0,213 s). Der unabhängige Fänger heißt `TestVerifierAlleZonen` und liegt außerhalb dieses Musters. |

Das unabhängige Raster zu D11 führt sämtliche 2879 kanonischen Minutenversätze (von minus 23:59 bis plus 23:59, mit genau einem Nullversatz), drei UTC-Zeitpunkte (negative ganze Millisekunde, Submillisekunden nach der Epoche, Ursprung), SAP und ISO sowie Entity und Collection: 34.548 Ausgaben und ihre Rücklese-Ergebnisse. Es verwendet erwartete Ortszeit aus `time.Time`-Arithmetik und den unabhängig konstruierten SAP-Text. Die Präzisionsklasse ist zusätzlich durch das bestehende Bruchraster belegt. Das unabhängige Raster zu D17 führt vier gültige Modi, sechs Paare aus Dienstzahl bis drei und Dienstposition, drei Versionsformen (explizites V4, implizites V4 und fremde Version), vier Dateiformatklassen (sap, iso8601, fremder Wert, falscher JSON-Typ) und drei gesetzte Einzelwerte. Beide Scratch-Fänger waren am unveränderten Prüfstand grün. Die ausgeschlossene fünfte, fremde Modusklasse und lexikalische Randformen des Doppelsatzrasters bleiben Prüfgrenzen dieser Zusatzprobe.

## Offene Nachweise

| ID | Kategorie | Befund | Quelle und Fänger |
|---|---|---|---|
| V-1 | MEDIUM | D11 verlangt, dass SAP-Ausgaben den gültigen Versatz erhalten. Eine Änderung der maximalen gültigen Ausgabezone von `+2359` zu `+2300` bleibt in den vorhandenen Zeitwert-Fängern grün; die unabhängige Probe wird mit dem abweichenden Ausgabeversatz rot. Die Fänger führen drei Repräsentanten der endlichen Klasse von 2879 kanonischen Zonenwerten am Ausgabeweg; ihre dokumentierte Prüfgrenze betrifft die Bruchziffern, während die Versatzgrenze selbst in den vorhandenen Ausgabe-Gutfällen fehlt. | `SPEC-172` Nr. 9 a, d; `AGENTS.md` §3.15, §3.17; `src/adapters/driven/odata/jsoncodecv2/schreiber_bau.go` · `func (a *ausgabe) wert`, `TestZeitSchreibformen`, `TestVerifierAlleZonen`. Klasse „Fänger führt nur eine Form der Eingabe“. |

V-1 betrifft die Testabdeckung. Der Produktcode hat das ganze unabhängige D11-Raster bestanden. Das Repo- und das Scratch-Ergebnis derselben Mutation sind separat protokolliert.

Der D17-Mutant für spätere Datei-Positionen betrifft den **akzeptierten Negativbereich** aus §6. Der Plan nennt ausdrücklich eine von sechs Dienstpositionen und eine von fünf Modusklassen im Doppelsatz-Raster sowie die mögliche entfallende Fehlerzeile im Betrieb. Die unabhängige Gegenprobe macht die beschriebene Folge sichtbar und besteht am Original. Damit wird kein weiterer offener Befund ausgewiesen.

## Plan gegen Code und Entscheidungen

| Bezug | Befund |
|---|---|
| §1, D1–D6, [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) a, b und d | Beide Zeitdeklarationen werden auf den versionsneutralen Zeitpunkt abgebildet. Nur die deklarierte Offset-Property trägt `VersatzErhalten`. Die Metadaten führen das Merkmal auch an wirksamen geerbten Properties und Schlüsseln. Antwort- und Eingabewege teilen sich die Wertdeutung, die drei Codec-Einstiege die Typprüfung. Die V4-Adapterdateien blieben unverändert und die V4-Wiederholungsprobe führt das Merkmal im Nullwert. |
| D7–D10, `SPEC-166`, `SPEC-167`, `SPEC-172` Nr. 9 c, `SPEC-173` | Der URL-Leser normalisiert im Zeitliteral den Zeitpunkt auf UTC. Vergleiche und Schlüsselidentität verwenden UTC-Text, der Schreiber wählt das Literalpräfix anhand der Schlüssel-Property. Filter- und Sortierraster decken beide Operandenpositionen, Ordnung, Gleichstand und Rückgabeversatz ab. |
| D11–D12, `SPEC-168`, `SPEC-172` Nr. 9 a–e | Der Leser und Schreiber behalten zwölf Bruchziffern ohne Rundung. SAP fällt bei nicht ganzen Millisekunden auf ISO zurück. Ortszeit, Jahresgrenzen, Versatz und Zeitwert-Art werden geprüft. Die fehlende Fängerklasse für die Ausgabeversatzgrenze steht in V-1. |
| D13–D15, `SPEC-127` Nr. 9–11, 17 | `Importer.liesAntwort` schließt den Strom nach dem Codec-Aufruf und reicht dessen Fehler vor der Auswertung des Erfolgswerts zurück. `zusammen.beobachte` prüft als erste Operation je Entity den Versatzvertrag an der anhand von `Entity.Typ` aufgelösten wirksamen Property. Erst danach zählt und vereinigt es Beobachtungen. Die Prüfung umfasst konkrete Zeitwerte sowie die leeren Versätze von Null und Marker, geerbte und Schlüssel-Properties, unmarkierte und nicht aufgelöste Properties. Verletzungen werden über `sonst` zu `ODR-E9001`/500 mit `ErrUngueltig` und beenden die Verarbeitung vor Kennung, Uhr, Blob und Publikation. Die Fehlerpaare werden je aktueller Entity und über die Beobachtungsfolge hinweg korrekt geordnet; die beiden Codec-Aufrufe sowie Fehler, Close, Audit und Wiederholung werden im zugesagten Raster geführt. |
| D14–D15, `SPEC-129` Nr. 20, `SPEC-193` Nr. 3, `SPEC-196` Nr. 3 | Baseline und Beitrags-Hash enthalten die lokale kanonische ISO-Zeit mit explizitem Versatz. Beim Zusammenführen beobachteter Werte entscheidet das Paar aus Zeitpunkt und Versatz. Der gemeinsame Workspace-Schreibpfad bewahrt die Payload-Form, und Rücklesen sowie Snapshot-Restore entsprechen dem Plan. |
| D16–D18, `SPEC-110` Nr. 19, `SPEC-139` Nr. 2, `SPEC-175` Nr. 8 | Einzelvariable und Dateifeld werden nach der festgelegten Form- und Versionsrangfolge gelesen. Der direkte Build prüft den typisierten Wert vor Ablage und Verdrahtung. Pro V2-Dienst entsteht ein Satz mit eigener Schreiberoption. V4 ohne Einstellung behält den Nullwert. Das Doppelsatz-Raster und sein begrenzter Negativbereich sind im Plan deklariert. |
| D19 und [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) c | Die Record- und Replay-Wege behalten die Bytes. Mock und Import nutzen dieselben bestehenden Port-Schnittstellen und den gemeinsamen Kern, ohne Versionsverzweigung in der neuen Versatzlogik. Der Binary-Rundlauf folgt dem vorgesehenen lesenden Slice-Umfang. |
| §4, Abgrenzung und Architektur | Die produktiven Änderungen liegen in den planmäßig benannten Paketen; die zusätzlichen Doku- und Review-Dateien dokumentieren die Liefer- und Prüfnachweise. Die Größenschätzung, Messpfade und Überschreitung sind nach §4 auflösbar. Die bestehende Architektursicht der versionsneutralen Ports und des getrennten Adapters gilt. |

## Übergabe

V-1 geht an den Planner und Implementer zur gezielten Nacharbeit des Fängers. Der dokumentierte D17-Negativbereich ist durch die Zusatzprobe verifiziert und kann in derselben Nacharbeit geschlossen werden. §5 verlangt eine Verifikation ohne offenes MEDIUM. Der Planner übernimmt die Verifikationskennung `2026-12-22-slice-v2-datetimeoffset-verifikation` in den zugehörigen Plan- und Evidence-Eintrag. Dieses Artefakt friert das Verdikt am oben genannten Prüfstand ein.

Die beiden unabhängigen `verifier_datetime_test.go` im Scratch-Baum und dieser Bericht wurden auf Rohbytes (Escape-Folgen, BOM und NBSP) gegengelesen. Prüfbelege und einzelne Diagnosen liegen unter `/tmp/datetimeoffset-verifier-50a9/`.

