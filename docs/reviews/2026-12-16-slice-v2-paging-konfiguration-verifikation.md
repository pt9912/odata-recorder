# Verifikation – slice-v2-paging-konfiguration – 2026-12-16

**Gegenstand:** `slice-v2-paging-konfiguration` · Größenbasis `954bc82f` · integrierter Basisstand `1d0b70ec` · Fix-HEAD `3a0bf57e5c6e1ede6efaef759ae8735c4d769f36`.

**Rolle:** Verifier · **Modell:** GPT-6 · **Rollenbeschreibung:** `.claude/agents/verifier.md`.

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

- Slice-Plan §1 bis §6 und Review `2026-12-16-slice-v2-paging-konfiguration` für `8c20be3e`.
- `LH-FA-17` d, `LH-FA-12`, `SPEC-110` Nr. 1, 8, 9, 12, 17, 18 und 20, `SPEC-139` Nr. 2, `SPEC-175` Nr. 8, `SPEC-177` Nr. 10, `SPEC-179` und `SPEC-201`. [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)
- `AGENTS.md` §3.10, §3.15 bis §3.18 und §6 sowie `v6.18.1` · `regelwerk/modul-11-verification.md` §Bewusstes Brechen für DoD-Testbehauptungen.

## Verdikt

**Die Review-Befunde F-1 und F-2 sind in ihren ursprünglichen Klassen behoben.** Die unveränderte Konfiguration, Startprüfung und Liefergrenze wurden bestätigt. Der zusätzliche Befund V-1 zur Prüfung späterer Dateieinträge ist MEDIUM und blockiert die Closure.

## DoD und Entscheidungen

| DoD | Urteil und Beleg |
|---|---|
| Beide Einstellwege, wirksamer Wert, Startfehler und Rangfolge | Der Loader hält je Dienst einen typisierten Wert. Der Konstruktor prüft auch direkt gebaute Dienste vor Ablage und Verdrahtung. Die Bootstrap-Matrix und die Prozessstufe belegen die Begrenzung auf 1 bis 1000, die Vorgaben, die Fehlergründe und getrennte Werte. Die neue Gegenprobe V5 belegt eine verbleibende Fängerlücke bei ungültigen Werten ab dem zweiten Dateieintrag. |
| Katalog und Handbuch | `SPEC-110` Nr. 2 und 9, `SPEC-179` und die Zeilen `SERVICE_PAGE_SIZE` und `SERVICES_FILE` im Handbuch führen Schlüssel, Zeichenkettenfeld, Grenzen und Vorgabe. Die Wirkung auf Collection-Antworten beginnt mit der Offset-Verdrahtung nach `SPEC-177` Nr. 10. |
| Repo-weites Gate | Der Handoff enthält den vollständigen Exit-0-Lauf für den Fix-HEAD unter `/tmp/paging-config-fix/gates-final.log`. Die zehn fokussierten Handoff-Mutationen sind mit benanntem roten Fänger und 5,87 bis 6,32 Hostlast bei vier Container-CPUs in `/tmp/paging-config-fix/proben-final.log` belegt. HEAD-Stempel und der mit `tools/harness/working-tree-hash.sh` nachgerechnete Diff-Stempel stimmen am sauberen Arbeitsbaum überein. |
| Unabhängiges Review | Report als `2026-12-16-slice-v2-paging-konfiguration` vorhanden. Die Befundklassen F-1 und F-2 wurden am Fix-HEAD eigenständig geprüft. |
| Closure | §7, DoD-Häkchen, Beobachtungs-Register, die als Closure-Ausgänge zu kennzeichnenden §6-Risiken und die Paarungen an der Wellen-Closure verbleiben beim Planner. |

## Zusagen und Plan-vs-Code-Diff

| Zusage | Vertragsabgleich |
|---|---|
| G01 und G02 | `konfig_dienste.go` verwendet dieselbe Prüfung für Einzelschlüssel und Dateifeld. `konfig_version.go` setzt bei fehlender Größe je V2-Dienst 1000 und an V4 den Nullwert. `TestPageSizeLesen` führt Randwerte und Leerformen und `TestPageSizeDienste` liest die getrennten typisierten Werte mehrerer Dienste. |
| G03 und G04 | Die Syntaxprüfung geht der Versionsprüfung voraus. Das Dateilesen meldet bei einem falschen JSON-Typ nur den Typgrund des Feldes; die Größenform wird auch bei ungültiger Version oder Betriebsart geprüft. `TestPageSizeInJedemModus` vergleicht vollständige sortierte Meldungen oder den wirksamen Wert. `TestE2EProzess/V2-Seitengröße` beobachtet Meldung und Exit am Binary. |
| G05 | `liesDienste` lässt einen nichtleeren Einzelschlüssel neben einer Datei als Doppelkonfiguration melden. Aus einem JSON-Objekt gilt der letzte Feldwert. `TestPageSizeQuellen` und `TestPageSizeLetztesFeld` führen Konkurrenz, leeren Schlüssel und 36 Paare aus sechs Feldformen. |
| G06 | Der Root setzt die Vorgabe in einer Kopie und prüft jeden Dienst in `waehle`. Der `Build`-Fänger liest den gespeicherten Wert im Handle und zählt Öffnungsversuche des Ablage-Adapters. |
| G07 und Liefergrenze | Der Produktsuchlauf zu `PageSize` führt ausschließlich zum Loader, zum Dienstwert und zur Prüfung im Root. Der Aufrufer im Offset-Folgeslice `slice-v2-paging` trägt die Übergabe an den Mock und den Nachweis der Antwortwirkung. `SPEC-177` Nr. 10, Katalog und Handbuch führen denselben Lieferstand. |

## Review-Befundklassen

| Befund | Abgleich mit Klasse und Fänger |
|---|---|
| F-1 | Gezählt sind 2982 Zellen. Für sechs Betriebsformen kreuzt der Fänger beim Einzelschlüssel sechs Versions- mit 26 Größenformen und bei der Datei elf Versions- mit 31 Größenformen. Darunter sind Default-Modus, fremder Modus, V2, explizites und implizites V4, Textfehler und die vier falschen JSON-Typen. V1 und V2 prüfen andere Zellen als das Review. |
| F-2 | Gezählt sind 121 ungültige Kombinationen aus Modus, Version und Wert, je an zehn Positionen der Listenlängen 1 bis 4. Die 1210 Fälle verlangen `model.ErrUngueltig`, einen leeren Handle und keinen Öffnungsversuch. V3 und V4 treffen andere Kombinationen der Bereichs- und V4-Prüfung. Das im Plan begründete Negativ für Listenlängen ab 5 ist auf die gemeinsame Schleife beschränkt. |

## Eigene Proben

Die Quellen stammen aus einem Git-Archiv des Fix-HEAD. Die fokussierten Prüfungen liefen mit einem Go-Testprozess je Aufruf ohne Detektor und mit `-count=1`. Nach zwei technischen Aufbauabbrüchen lieferte das lokal vorhandene Linknachweis-Testimage `sha256:fb204b5b948ba1aac448b3405a559e5573b8675f845235ca35d1a80e66455489` den gepinnten Go-Prüfstand und Modulcache. `go.mod` und `go.sum` glichen den Archivdateien byteweise, `go mod verify` war grün. Der Container lief ohne Pull und ohne Netz, mit schreibgeschütztem Scratch-Mount und Container-Root, unter der gemeinsamen Rechnersperre bei vier CPUs und 4 GiB im Systemd-Scope. Die Hostlast je Probe lag zwischen 7,92 und 9,14 bei vier Container-CPUs. `/tmp/paging-config-verifier/proben.log` enthält den vollständigen Lauf.

| Probe | Mutation am Fix-HEAD | Ergebnis |
|---|---|---|
| V1 | Mit Default-Modus wird `SERVICE_PAGE_SIZE=1,0` eines V2-Dienstes als ungesetzt behandelt. | `TestPageSizeInJedemModus/Datei=false/Modus=""` rot. Statt der erwarteten Größenmeldung kommt Erfolg und `DATA_DIR` wird angelegt. |
| V2 | In `record` fehlt bei explizitem V4 die Typmeldung für `page_size: true`. | `TestPageSizeInJedemModus/Datei=true/Modus="record"` rot. Statt der erwarteten Typmeldung kommt Erfolg und `DATA_DIR` wird angelegt. |
| V3 | `Build` in `mock` lässt Größe −2 beim zweiten V2-Dienst passieren. | `TestBuildPageSizeUngueltigerDienst` rot. Bei V2, Größe −2 und Position 2 liefert `Build` ein Handle und öffnet die Ablage einmal. |
| V4 | `Build` in `replay` lässt Größe 1000 beim ersten V4-Dienst einer Dreierliste passieren. | `TestBuildPageSizeUngueltigerDienst` rot. Beim expliziten V4-Dienst mit Größe 1000 an Position 1 von 3 liefert `Build` ein Handle und öffnet die Ablage einmal. |
| V5 | Die Dateigrößen-Obergrenze gilt nur im ersten Eintrag. | Alle Repo-Paging-Fänger bleiben grün. `TestVerifierDateiMehrdienst` ist am Original grün und am Mutanten rot. Ab Index 1 fehlt die erwartete Bereichsmeldung für 1001, und `DATA_DIR` wird angelegt. |
| V6 | Der Einzelschlüssel rundet 1001 auf die zulässige Obergrenze ab. | `TestE2EProzess/V2-Seitengröße/Einzelschlüssel/1001` rot. Der Prozess meldet `start: bereit` und bleibt über die Wartefrist aktiv. |
| V7 | Das Binary meldet für `page_size: "0"` den Versions- statt des Formgrunds. | `TestE2EProzess/V2-Seitengröße/Datei/0` rot. Bei Exit 1 meldet stderr `nur für Version 2.0` statt `Ganzzahl von 1 bis 1000 erwartet`. |

Am unveränderten Binary waren alle acht Zeilen von `TestE2EProzess/V2-Seitengröße` grün. Für beide Eingabewege erreichten 1 und 1000 den Listener und endeten nach SIGTERM mit Exit 0. Für 0 und 1001 bestätigte der Test Exit 1, leeres stdout, die einzelne meldungsspezifische stderr-Zeile und ein unberührtes `DATA_DIR`. Die Zusatzprobe `TestVerifierPagingLiefergrenze` bestätigte bei leeren und gesetzten `SERVICE_PAGE_SIZE` die Abweisung von `$skiptoken` mit HTTP 501 und `ODR-E6006`, Versionskopf `2.0` sowie fehlendem Paging-Kopf und Folgeverweis.

## Findings

| ID | Schwere | Beobachtung | Vertrag und Pfad |
|---|---|---|---|
| V-1 | MEDIUM | Die Seitengröße muss je Dateieintrag geprüft werden. Der Repo-Fänger führt ungültige Größen nur in Einzeldateien und im ersten Eintrag. Der Mutant V5 lässt den Repo-Fänger grün, obwohl `1001` ab Eintrag 2 Erfolg liefert und der Loader `DATA_DIR` anlegt. Die Zusatzprobe führt Form-, Typ-, Bereichs- und Versionsverstöße an allen zehn Kombinationen aus Länge und Position bis vier Einträge. | `SPEC-110` Nr. 9, 12 und 20 · `AGENTS.md` §3.15 · `src/bootstrap/paging_konfig_test.go`, `TestPageSizeDienste` und `TestPageSizeInJedemModus`. |

## Ausgeführte Sensoren

- Fix-HEAD, Implementer-Protokoll. `make test` und `make test-race` führten ihre Prüfschritte frisch aus. `make katalog-check`, `make lint` und das Werkzeug in der Stufe `zeichen` verwendeten gecachte Prüfschritte. `make build` und `make handbuch-check` waren frisch. Der Integrations-Treiber führte alle elf Stufen aus. Der erfolgreiche Aufbau der Stufe `integration` liegt dort ohne BuildKit-Zwischenprotokoll vor.
- Größenblock. Der Sensor meldete 611 von 1000 für den Slice. Die Summe der neun im Block genannten Pfade ergibt 611 Einfügungen und Löschungen einschließlich Tests.
- Bericht und eigene Gegenproben. Der Bericht und die zwei temporären Probe-Dateien wurden auf Rohbytes gegengelesen. `make docs-check` prüft die Report-Datei im Slice-Worktree. Ausgaben stehen in `/tmp/paging-config-verifier/docs-check.log`.

**Übergabe:** V-1 geht an den Implementer und den Planner. Der Größenblock, die bestätigten F-1- und F-2-Klassen und das vollständige Gate für den Fix-HEAD sind Übergabebelege.
