# Slice slice-v2-paging-konfiguration: Seitengröße je V2-Dienst konfigurieren

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-odata-v2-iam](../welle-odata-v2-iam.md), Vorbereitung des Offset-Pagings.

**Bezug:** `LH-FA-17`, `LH-FA-12`, `LH-RB-01`.

**Berührte Spec-Stellen:** `SPEC-110` Nr. 8, 9, 11, 12, 17, 18 und 20 · `SPEC-139` Nr. 2 · `SPEC-175` Nr. 8 · `SPEC-177` Nr. 10 · `SPEC-179` · `SPEC-201`.
Der Verweis zeigt **aufwärts**.

**Verantwortlich:** pt9912 (Zweig slice-v2-paging-konfiguration)

**Autor:** pt9912. **Datum:** 2026-12-16.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Betreiber können eine Seitengröße je V2-Dienst in der Startkonfiguration hinterlegen. Der Prozess meldet eine fehlerhafte Einstellung beim Start, und die geladene Dienstkonfiguration führt den wirksamen Wert. Von Hand gebaute Dienste erhalten ihre jeweilige Vorgabe und werden vor dem Öffnen der Ablage an jeder Listenposition geprüft. Die Fehlermeldungen der Startkonfiguration sind über beide Quellen und alle Betriebsarten belegt. Bei mehreren Dateieinträgen gehören Meldung und wirksamer Wert zum jeweiligen Dienst. Das Datenverzeichnis entsteht nach erfolgreicher Prüfung der gesamten Liste.

**Übernimmt** von [`slice-v2-paging`](../in-progress/slice-v2-paging.md) den Einzelschlüssel, das Dateifeld, deren Startvalidierung, den typisierten Dienstwert sowie die zugehörigen Katalog- und Handbuchzeilen (`SPEC-177` Nr. 10, `SPEC-110` Nr. 20).

**Ausdrücklich NICHT in diesem Slice** — die Übergabe an den V2-Mock, das Anwenden von `customPageSize` und der Folgelink bleiben in [`slice-v2-paging`](../in-progress/slice-v2-paging.md), das die Wirkung auf Antworten am Binary nachweist. Das Handbuch nennt den Zeitpunkt dieser Wirkung.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst — die
Gate-Läufe und die fünf Closure-Pflichten darunter zählen nicht mit.

- [x] `SERVICE_PAGE_SIZE` und `page_size` mit Vorgabe, Typ, Fehlern und Rangfolge nach `SPEC-110` Nr. 20. Die Validierung am Binary und die getrennten Werte mehrerer Dienste sind belegt.
- [x] Der Konfigurationskatalog und das Handbuch nennen die beiden Einstellwege, die Grenzen und die Wirksamkeit mit Offset-Paging.
- [x] `make gates` grün.
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Registerbeleg in §7 benannt. Das Register wird durch den Integrationsschritt nachgezogen (Parallelbetrieb Nr. 4).
- [x] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [x] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen — im Repo **ohne** Wellen-Betrieb hier geprüft, im Repo **mit** Wellen von der nächsten Welle-Closure (auch für Slices ohne Wellen-Zugehörigkeit).

## 3. Plan (vor Code)

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8,
nicht die Antwort: Pfad-Berührung ist nicht hinreichend, und eine
Aussagen-Berührung steht hier gar nicht.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/bootstrap/konfig.go`, `src/bootstrap/konfig_dienste.go` | update | Typisierter Wert je Dienst, Einzelschlüssel und SERVICES_FILE |
| `src/bootstrap/konfig_version.go`, `src/bootstrap/version.go` | update | Grenzen, V2-Vorgabe und Prüfung der direkt gebauten Konfiguration |
| `src/bootstrap/paging_konfig_test.go`, `src/bootstrap/export_test.go`, `src/bootstrap/version_wahl_test.go` | neu / update | Startkonfiguration und Build belegen. Der Testzugang liest nur den wirksamen Wert im Handle. Die Zähltabelle führt die zusätzlichen Zugriffe auf `Dienst.Version`. |
| `tests/e2e/paging_konfig_test.go`, `tests/e2e/stufe_prozess_test.go` | neu / update | Die bestehende Prozessstufe von `make test-integration` startet das Binary für beide Einstellwege. |
| `spec/spezifikation.md`, `docs/user/benutzerhandbuch.md` | update | Schlüssel- und Feldkataloge, typisierter Dienstwert und Zeitpunkt der Wirkung |

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| G01 | Beide Einstellwege akzeptieren die Unter- und Obergrenze und speichern je Service den wirksamen Wert (`SPEC-110` Nr. 20). | Bootstrap-Fälle je Einstellweg mit 1, 1000 und zwei unterschiedlichen Werten in einer V2-Dienstliste. | Einen der Einstellwege überspringen, die untere oder obere Grenze exklusiv behandeln oder den Wert für alle Dienste teilen. | andere |
| G02 | Fehlender, leerer oder nur aus Rand-Leerraum bestehender Wert und `null` in der Datei liefern die Vorgabe je Version (`SPEC-110` Nr. 20). | Bootstrap-Fälle je Form und Version; ungesetzten V4-Dienst mit impliziter Version zusätzlich prüfen. | Leeren Wert als gesetzte 0 behandeln oder die Vorgabe nach V4 anwenden. | andere |
| G03 | Eine ungültige Form oder ein Bereichsverstoß stoppt den Start mit `ODR-E2001` (`SPEC-110` Nr. 20). | Bootstrap-Matrix je Einstellweg über Grenztripel, Vorzeichen, Nichtziffern, Dezimal-/Exponentform und Überlauf; Binary-Start je Quelle mit Randverstoß. | Eine nicht vereinbarte Form akzeptieren, Fehler verwerfen oder den Start trotz Fehler fortsetzen. | andere |
| G04 | Einstellung an V4, unbekannte Version, falscher JSON-Typ und Fehlerpaare halten den vereinbarten Rang ein (`SPEC-110` Nr. 9 und 20). | `TestPageSizeInJedemModus` kreuzt Modus, Version und Wert je Quelle. `TestPageSizeDateiDienstposition` prüft dieselben Formen an jeder geführten Dateiposition mit sortierten Fehlerzeilen und Ladeeffekt. `TestPageSizeDateiFehlerMehrererDienste` prüft die vollständige Meldung über mehrere Einträge. | Rangstufe vertauschen, späteren Eintrag auslassen oder seinen Fehler zum falschen Index melden. | andere |
| G05 | SERVICES_FILE regelt Konflikt und Wiederholung wie der bestehende Dienstmechanismus (`SPEC-110` Nr. 9 und 20). | Bootstrap-Fälle mit gesetztem beziehungsweise leerem Einzelschlüssel und wiederholtem Feld je relevanter Wertefolge. | Beide Einstellwege für einen Dienst annehmen oder den ersten Feldwert verwenden. | andere |
| G06 | Direkt gebaute Konfiguration unterliegt derselben Dienst- und Bereichsprüfung (`SPEC-139` Nr. 2). | Build-Tests für `Dienst.PageSize=0`, Grenzen, negative und zu große Werte je Version einschließlich leerer Version. `TestBuildPageSizeUngueltigerDienst` führt jede ungültige Kombination an jeder Position der Listenlängen 1 bis 4. Bei einem Fehler bleiben Handle und Ablage unberührt. `TestBuildPageSizeDienste` prüft die getrennten Werte im Handle. | Build akzeptiert einen unzulässigen Wert oder verwirft einen gültigen Dienst. | andere |
| G07 | Katalog und Handbuch nennen Einstellung, Vorgabe und den Beginn der Wirkung (`SPEC-177` Nr. 10, `SPEC-179`, `SPEC-201`). | `make katalog-check`; Handbuchabschnitt bei der Übergabe mit beiden Einstellwegen und dem Zwischenstand lesen. | Katalogzuordnung entfernen oder Wirkung vor der Offset-Verdrahtung zusagen. | andere |

Die Fänger verwenden die vorhandenen Bootstrap- und Prozesshilfen. `TestPageSizeASCII` durchläuft je Quelle alle 128 ASCII-Zeichen an drei Stellen eines dreistelligen Wertes (768 Fälle). `TestPageSizeLetztesFeld` bildet für zwei Vorkommen das Kreuzprodukt der sechs Formen (36 Fälle). Der Slice braucht keinen weiteren Port-Fake oder Testserver.

**Mutationsnachweis des Implementers, 2026-12-16.** Die Paket-Nullprobe des Werkzeugs nach `SPEC-210` brach mit `Ausgangsstand rot: src/bootstrap` ab. Der Repo-Unit-Testlauf war grün. Die gezielte Ausgangsprobe führte die Paging-Tests des Bootstrap-Pakets im netzlosen Docker-Container aus. Im Anschluss wurden 24 benannte Tests in 24 Einzelprozessen ohne Detektor rot. Der Mutationslauf maß je Probe eine Hostlast von 11,58 bis 17,33 bei 4 Container-CPUs. Jede Zeile beruht auf `--- FAIL` des benannten Tests. Die Katalogmutation lief separat mit `make katalog-check` in einer Wegwerfkopie.

| Zusage | Mutation | Roter Fänger |
|---|---|---|
| G01 | Feld der Datei ignorieren | `TestPageSizeLesen` |
| G01 | Wert aus der Umgebung ignorieren | `TestPageSizeLesen` |
| G01 | Seitengröße vom vorherigen Dienst übernehmen | `TestPageSizeDienste` |
| G01 | Obere Grenze ausschließen | `TestPageSizeLesen` |
| G01 | Untere Grenze ausschließen | `TestPageSizeLesen` |
| G02 | V2-Vorgabe entfernen | `TestPageSizeLesen` |
| G02 | Vorgabe auch an V4 setzen | `TestPageSizeLesen` |
| G02 | `null` mit einem gesetzten Textwert gleichsetzen | `TestPageSizeDienste` |
| G03 | Formfehler verwerfen | `TestPageSizeFormUndVersion` |
| G03 | Ziffernprüfung übergehen und Pluszeichen annehmen | `TestPageSizeASCII` |
| G03 | 1001 als Seitengröße akzeptieren | `TestPageSizeFormUndVersion` |
| G03 | Führende Null akzeptieren | `TestPageSizeASCII` |
| G04 | Falschen JSON-Typ still übergehen | `TestPageSizeDateityp` |
| G04 | Konfigurationsprüfung im Modus `hybrid` überspringen | `TestPageSizeInJedemModus` |
| G04 | V4-Abweisung vor Formprüfung ziehen | `TestPageSizeFormUndVersion` |
| G04 | Bei ungültiger Version auch einen Versionsgrund zur Seitengröße melden | `TestPageSizeFormUndVersion` |
| G05 | Einzelschlüssel neben Datei erlauben | `TestPageSizeQuellen` |
| G05 | Erstes Vorkommen des Feldes übernehmen | `TestPageSizeLetztesFeld` |
| G06 | 1001 bei Build zulassen | `TestBuildPageSize` |
| G06 | Gesetzten Wert bei Build eines V4-Dienstes zulassen | `TestBuildPageSize` |
| G06 | Negative Größe bei Build zulassen | `TestBuildPageSize` |
| G06 | Vorgabe direkt in das Dienstslice des Aufrufers schreiben | `TestBuildPageSize` |
| G06 | Wirksame Seitengröße eines anderen Dienstes übernehmen | `TestBuildPageSizeDienste` |
| G06 | Vorgabe für direkt gebaute V2-Dienste entfernen | `TestBuildPageSize` |
| G07 | Tabellenzeile für `SERVICE_PAGE_SIZE` im Handbuch löschen | `make katalog-check` meldet die fehlende Handbuchzeile. |

`make test-integration` fuhr alle elf Stufen grün. `TestE2EProzess` prüft je Einstellweg die Startgrenzen 1 und 1000 sowie die Ablehnung von 0 und 1001 mit Exit 1, genauer Meldung und ohne neu angelegtes Datenverzeichnis.

Die Phase im Handbuch ist manuell gegen `SPEC-177` Nr. 10 gegengelesen. Die Rohbyte-Prüfung umfasst die geänderten Zeilen des Plans, der Spezifikation, des Handbuchs und der Go-Dateien.

**Fixrunde zu `2026-12-16-slice-v2-paging-konfiguration`.** Für F-1 prüft G04 2982 Zellen. Die Modusachse enthält vier Namen, die Vorgabe und einen fremden Wert. Der Einzelschlüssel hat sechs Versions- und 26 Größenformen. Das Dateifeld hat elf Versions- und 31 Größenformen einschließlich `null` und der vier falschen JSON-Typen. Jede Zelle prüft die vollständige Meldung mit Ort, Grund und unberührtem Datenverzeichnis oder den wirksamen Wert.

Für F-2 prüft G06 121 ungültige Modus-/Versions-/Werteformen an zehn Kombinationen aus Listenlänge und Position (1210 Fälle). Die Achsen sind vier Modi, vier Versionsformen und neun Werte um Null und die Bereichsgrenzen. Die übrigen 23 gültigen Formen fallen in die Erfolgsklasse. Jeder Negativfall prüft `model.ErrUngueltig`, einen leeren Handle und null Öffnungsversuche.

Die Ausgangsprobe der fokussierten Bootstrap-Tests lief grün. Der Implementer beobachtete zehn rote Fänger in zehn Docker-Testprozessen ohne Detektor. Die Hostlast je Prozess lag bei 7,43 bis 8,66 bei vier Container-CPUs. P4, P5, P7 und P8 sind die Review-Proben. M1 bis M6 führen weitere Elemente der Modus-, Versions-, Quellen-, Werte- und Positionsachsen.

| Befund | Mutation | Roter Fänger |
|---|---|---|
| F-1 | P4 · V2-Einzelschlüssel in `replay` und V2-Dateifeld in `record` ohne Formprüfung auf die Vorgabe setzen | `TestPageSizeInJedemModus` |
| F-1 | P5 · Bei V2 in `hybrid` die Größenprüfung überspringen | `TestPageSizeInJedemModus` |
| F-2 | P7 · Untere und obere Bereichsprüfung auf den ersten Dienst begrenzen | `TestBuildPageSizeUngueltigerDienst` |
| F-2 | P8 · V4-Abweisung auf den ersten Dienst begrenzen | `TestBuildPageSizeUngueltigerDienst` |
| F-1 | M1 · In `mock` eine gültige V2-Größe aus dem Dateifeld durch die Vorgabe ersetzen | `TestPageSizeInJedemModus` |
| F-1 | M2 · In `hybrid` den falschen Typ der Dateigröße bei einer Version vom JSON-Typ Array verschlucken | `TestPageSizeInJedemModus` |
| F-1 | M3 · In `mock` die V4-Abweisung einer gültigen Einzelgröße bei fehlender oder leerer Version auslassen | `TestPageSizeInJedemModus` |
| F-2 | M4 · 1002 allein beim vierten V2-Dienst passieren lassen | `TestBuildPageSizeUngueltigerDienst` |
| F-2 | M5 · Gesetzte Größe 2 beim dritten Dienst mit leerer Version beim Normalisieren löschen | `TestBuildPageSizeUngueltigerDienst` |
| F-2 | M6 · In `replay` beim vierten Dienst die fremde Version `3.0` mit Nullwert durch einen V4-Satz ersetzen | `TestBuildPageSizeUngueltigerDienst` |

Die Rohbytes der geänderten Go-Testdatei und dieses Plans sind gegengelesen.

**Fixrunde zu V-1 aus `2026-12-16-slice-v2-paging-konfiguration-verifikation`.** `TestPageSizeDateiDienstposition` führt 20.460 Ladungen (6 Modusformen × 11 Versionsformen × 31 Größenformen × 10 Länge-/Positionspaare). Die Größenformen umfassen fehlende, leere, gültige und ungültige Textwerte, `null` und alle vier falschen JSON-Typen. Erwartung ist die jeweilige vollständige sortierte Meldung mit Feldindex oder eine erfolgreiche Ladung mit korrekter Zuordnung von ID, Root, Version und Größe. Negative Fälle prüfen ein fehlendes `DATA_DIR`, positive dessen Anlage. `TestPageSizeDateiFehlerMehrererDienste` führt zusätzlich 120 geordnete Paarfälle aus sechs Modi und 20 Positionspaaren für Listenlängen 2 bis 4.

Der Implementer beobachtete die grüne fokussierte Ausgangsprobe der Paging-Tests in 1,441 s Paketzeit und sechs rote Gegenproben in sechs Docker-Testprozessen ohne Detektor. Die Hostlast je Gegenprobe lag bei 8,19 bis 8,55 bei vier Container-CPUs. Die Ausgangsprobe ist eine Einzelmessung mit Hostlast 8,53 vor und 8,46 nach dem Lauf. Datei und Datenpfad werden je Gruppe wiederverwendet, der Datenpfad wird nach jedem Fall zurückgesetzt.

| Befund | Mutation | Roter Fänger |
|---|---|---|
| V-1 | V5 · Obergrenze in späteren Dateieinträgen auslassen | `TestPageSizeDateiDienstposition` |
| V-1 | M1 · In `replay` `page_size: []` am dritten Dienst ohne Typfehler übergehen | `TestPageSizeDateiDienstposition` |
| V-1 | M2 · In `record` gültige V2-Größe 999 am vierten Dienst durch die Vorgabe ersetzen | `TestPageSizeDateiDienstposition` |
| V-1 | M3 · In `mock` die Größenmeldung des vierten V4-Dienstes dem dritten zuordnen | `TestPageSizeDateiDienstposition` |
| V-1 | M4 · Nach einem Fehler am zweiten Eintrag die verbleibenden Dienste einer längeren Liste überspringen | `TestPageSizeDateiFehlerMehrererDienste` |
| V-1 | M5 · `DATA_DIR` trotz eines Größenfehlers am vierten Dienst anlegen | `TestPageSizeDateiDienstposition` |

Die Rohbytes der ergänzten Go-Testdatei und dieses Plans sind gegengelesen.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): [`slice-v2-query-plus`](../done/slice-v2-query-plus.md) liegt in `done/`, W4 ist beantwortet und `SPEC-110` Nr. 20 liegt auf `main`.

**Größenmarke** (Planner, 2026-12-16, `SPEC-128` Nr. 1). Schätzung 700, Marke 1000. Die Metrik ist die Summe aus Einfügungen und Löschungen von `git diff --numstat <Basis>..<letzter Commit des Slice>` über die Pfade des Blocks, Tests eingeschlossen.

~~~groessenmarke
basis: 954bc82fcf8d5b8e3aa40abc6e7e570ae7803679
pfad: src/bootstrap/konfig.go
pfad: src/bootstrap/konfig_dienste.go
pfad: src/bootstrap/konfig_version.go
pfad: src/bootstrap/version.go
pfad: src/bootstrap/paging_konfig_test.go
pfad: src/bootstrap/export_test.go
pfad: src/bootstrap/version_wahl_test.go
pfad: tests/e2e/paging_konfig_test.go
pfad: tests/e2e/stufe_prozess_test.go
produktcode: 140
fakes: 0
schaetzung: 700
marke: 1000
~~~

**Messung:** 753 Zeilen von Marke 1000 nach der Metrik des Blocks.

**Kollisionen:** `src/bootstrap/konfig.go`, `konfig_dienste.go`, `konfig_version.go` und `version.go` sowie das Handbuch berühren auch die Datumsdarstellung. DateTimeOffset startet parallel mit Metadaten, Modell und Codecs. Sein Bootstrap- und Handbuchteil folgt auf die Übernahme dieses Konfigurationsschnitts. [`slice-v2-paging`](../in-progress/slice-v2-paging.md) startet nach dieser Closure.

**Rückführungen**

- `in-progress` → `next` bei zu großem Umfang.
- `in-progress` → `open` bei einer Randform ohne Vertragsort.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Die Lieferpunkte sind mit Fängern belegt, `make gates` ist grün, Review und Verifikation haben kein offenes HIGH oder MEDIUM, und §7 trägt den Lerneintrag.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- Zeitpunkt der Wirkung. **Ausgang** entschieden durch `SPEC-177` Nr. 10 und die Schlüsselzeile im Handbuch. Die Seitengröße wird beim Start gelesen und wirkt auf Collection-Antworten mit der Offset-Verdrahtung.
- Dieselbe Dienstkonfiguration erreicht mehrere Services oder übernimmt einen Wert aus einer anderen Quelle. **Ausgang** entschieden durch `SPEC-110` Nr. 9 und 20 sowie G01 und G05.

**Randformen**

| Operation | Fehlend oder leer | Unbekannt oder fremd | Abbruch | Wiederholung |
|---|---|---|---|---|
| Einzelschlüssel lesen | Vorgabe je Version nach `SPEC-110` Nr. 20 | Wertfehler, V4 und Konflikt mit SERVICES_FILE nach `SPEC-110` Nr. 9 und 20 | Gilt nicht, Startkonfiguration hat keinen Anfragekontext. | Derselbe Dienst erhält denselben Wert, Auswahl der Umgebung nach `SPEC-110` Nr. 1 und 20. |
| Dateifeld lesen | Vorgabe je Version einschließlich `null`, `SPEC-110` Nr. 20 | Fremdes Feld, Dateifehler, falscher Typ oder Wert nach `SPEC-110` Nr. 9 und 20, mit indiziertem Ort nach Nr. 12 | Dateilesefehler nach `SPEC-110` Nr. 9, Anfrageabbruch gilt beim Start nicht. | Feldwiederholung nach `SPEC-110` Nr. 9 und 20. |
| Typisierten Wert bei Build prüfen | Nullwert gemäß `SPEC-139` Nr. 2 | Ungültiger Wert oder andere Version nach `SPEC-139` Nr. 2 | Gilt nicht für die Dienstwertprüfung, die vor Ablage und Listener liegt (`SPEC-139` Nr. 2). | Getrennte Werte je Dienst gemäß `SPEC-139` Nr. 2. Ungültige Eingaben an jeder Listenposition gemäß G06. |

| Fehlerpaar am selben Schlüssel | Vertragsort | Fänger |
|---|---|---|
| Formatfehler und Dienstversion 4.0 | `SPEC-110` Nr. 20 | `TestPageSizeInJedemModus` je Quelle und Modus |
| Falscher Dateityp und Dienstversion 4.0 | `SPEC-110` Nr. 9 und 20 | `TestPageSizeInJedemModus` je JSON-Typ und Modus |
| Ungültige Dienstversion und ungültiger oder gültiger Größenwert | `SPEC-110` Nr. 20 | `TestPageSizeInJedemModus` je Version, Form, Quelle und Modus |
| Modus `hybrid` und V2 mit ungültiger Größe oder falschem Typ der Größe | `SPEC-110` Nr. 17 b und 20 | `TestPageSizeInJedemModus` verlangt die Größen- und die Modusmeldung für die jeweilige Quelle |
| Ungültiger Modus und Versions- oder Größenfehler | `SPEC-110` Nr. 8, 17 und 20 | `TestPageSizeInJedemModus` prüft den vollständigen Fehlertext |
| Fehler an mehreren Dateieinträgen | `SPEC-110` Nr. 9, 11, 12 und 20 | `TestPageSizeDateiFehlerMehrererDienste` vergleicht alle Meldungszeilen mit ihren Indizes und prüft das Datenverzeichnis |
| Ungültiger Einzelschlüssel gleichzeitig mit SERVICES_FILE | `SPEC-110` Nr. 9 und 20 | G05 je Wertegruppe |

**Prüfgrenze G04 für Dateilisten:** 10 von 10 Kombinationen aus Länge und Position für Listen der Länge 1 bis 4. Für jede größere Länge `n` werden 0 von `n` Positionen separat geführt. Grund: `dateiDienste` ruft für jeden Eintrag denselben Leser mit seinem Index auf. Folge: Ein späterer Sonderzweig nur für Position 5 oder höher kann sich der Probe entziehen. Die Positionsmatrix variiert einen Eintrag gegen gültige Kontrollen. Die 120 Paarfälle prüfen das Weiterlesen nach dem ersten Fehler mit zwei verschiedenen Verstoßformen an jeder geordneten Paarposition der geführten Listenlängen.

**Prüfgrenze G06:** Die Fänger führen 10 von 10 Kombinationen aus Länge und Position für Listen der Länge 1 bis 4. Für jede größere Länge `n` werden 0 von `n` Positionen separat geführt. Grund: `waehle` prüft einen Dienst innerhalb derselben Schleife unabhängig von Länge und Position. Folge: Ein späterer Sonderzweig nur für Position 5 oder höher kann sich der Probe entziehen.

## 7. Closure-Notiz

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Das Beobachtungs-Register (vorhandene `BEO-<KUERZEL>/<slug>` **zitieren** statt neu
formulieren — sonst zählt das Register zwei Namen getrennt) ·
`grundlagen-traceability.md` §Herkunfts-Anker für Steering-Loop-Regeln (das
Feld `liegt in` steht **nur**, wenn mit diesem Slice wirklich etwas verkörpert
wurde; Feld und Zielort auf **einer** Zeile, Sektionsangabe innerhalb der
Backticks). Ging der Gegenstand an einen anderen Slice oder entfiel er, trägt
diese Sektion die Zeile `Gegenstand:` mit Kennung oder Grund und jedes Risiko
aus §6 seinen Ausgang; die Liefer-Punkte der DoD bleiben leer
(`modul-05-planning-harness.md` §Ein Slice, dessen Gegenstand ein anderer
übernimmt).

**Closure** (Planner, 2026-12-16, `9f045334`). V2-Dienste übernehmen die Seitengröße aus `SERVICE_PAGE_SIZE` oder `page_size` mit Vorgabe 1000 und Grenzen 1 bis 1000. Start und direkter Build prüfen die Konfiguration. Acht Binary-Fälle belegen die Grenzen und die Fehlermeldungen an beiden Einstellwegen. [`slice-v2-paging`](../in-progress/slice-v2-paging.md) übernimmt die Weitergabe an den Mock und den Nachweis der Wirkung auf Collection-Antworten.

**Prüfrunden.** Review `2026-12-16-slice-v2-paging-konfiguration` und Verifikation `2026-12-16-slice-v2-paging-konfiguration-verifikation`. Die Verifikation bestätigte die Fixes zu F-1 und F-2. Der gezielte Nachweis zu V-1 bestätigt den Fänger für spätere Dateieinträge mit dem bytegleichen V5 aus der Verifikation und fünf weiteren ursachengenauen Gegenproben. Die Prüfgrenzen für Dienstlisten ab fünf Einträgen stehen in §6.

**Gates und Größe.** Serielles `make -k gates` auf `9f045334` unter der Rechner-Sperre mit vier CPUs und 4 GiB, einschließlich frischem Test und Race. Messpunkt `zeilen=7 nebenlaeufig=0 fakes=0 produktcode=140 schaetzung=700 marke=1000 messung=753`. Stand `Ende`, Produktcode von Hand nicht gemessen.

**Lerneintrag.** Beim Laden einer Liste führt der Fänger die Eingabeform und die Position gemeinsam. Er prüft für späte Fehler den indizierten Feldort, die vollständige Meldung und das fehlende Datenverzeichnis. Mehrfachfehler beobachten, ob der Leser nach einem ersten Fehler weiterprüft. Der Registerbeleg gehört zu `BEO-REPO/menge-ohne-ihre-positionen`.

**Paarungen.** Der Folgeslice führt die Übernahme in §1. Der Registerbeleg gehört zu einer vorhandenen Beobachtung. Die Risiko-Ausgänge stehen in §6.

## 8. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung — dort die **zwei vorgelagerten
Schritte** (sie stehen in jedem Slice-Plan, unabhängig von Modus und
Slice-Typ) und die **vier Pflichtkriterien** (Konventionen-Dichte ·
Phase-Reife · Evidenz-/Diskrepanz-Risiko · Reconciliation-Aufwand), vier und
nicht mehr.

**Der Abschnitt selbst entfällt nie.** Die zwei vorgelagerten Prüfungen laufen
in **jedem** Slice-Plan — sie hängen weder am Modus noch am Slice-Typ. Bedingt
ist allein der Modus-Begründungsblock am Ende; deshalb nennt der Titel beide
Hälften.

**Vorgelagert — Sub-Area-Wahl prüfen:** Berührt ist der Default `*` der Modus-Deklaration in `harness/conventions.md`.

**Vorgelagert — offene Beobachtungen sichten:** Am 2026-12-16 liegen im Register `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (9×), `BEO-REPO/auswahl-statt-menge-der-konfiguration` (1×) und `BEO-REPO/antwort-des-owners-auf-weniger-faelle-als-der-vertrag-traegt` (3×). §3 und §6 führen Wirkung, Quellenauswahl und W4.

Alle berührten Sub-Areas GF.
