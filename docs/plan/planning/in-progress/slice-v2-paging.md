# Slice slice-v2-paging: serverseitiges Blättern im Mock der Version 2.0

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-odata-v2-iam](../welle-odata-v2-iam.md), Punkt 3 des Auftrags, Teil 2.

**Bezug:** `LH-FA-17`, `LH-FA-12`, `LH-QA-02`, `LH-QA-05`, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-177` Nr. 2, 4, 7 (soweit `offset`), 8 bis 10 (Folge-Link, Modus `offset`, Token, Antwortkopf, Ressourcen, Seitengröße) · `SPEC-160` Nr. 1 und 4, `SPEC-172` Nr. 6 b, `SPEC-173` Nr. 4, 8, 10 e, 11 und 12 (Systemoptionen, rohe Query und letzter `$skiptoken`) · `SPEC-136` Nr. 4 b, i und j (Request-Target) · `SPEC-179` (Schlüssel `SERVICE_PAGE_SIZE`, Tabelle der Defaults) · `SPEC-110` Nr. 20 und `SPEC-139` Nr. 2 und 11 a (Seitengröße je Service) · `SPEC-174` Nr. 1 bis 4 (Kompatibilitätsfehler) · `SPEC-170` Nr. 2, 3 · `SPEC-175` (Satz je Dienst) · `SPEC-195` Nr. 1, 3 und 12 (wirksame Dienstgröße, Fehlerfolge, Zustand), `SPEC-196` (Collection im Mock) · `SPEC-193` Nr. 1 (Schlüsselbildung beim Schreiben) · `SPEC-122` Nr. 8 und 9 (Race-Prüfung) · `SPEC-201` (Kataloge) · `LH-FA-17.a`.
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie.

**Verantwortlich:** pt9912 (Zweig slice-v2-paging)

**Autor:** pt9912. **Datum:** 2026-12-01.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Ein V2-Dienst liefert eine Collection im Modus `mock` mit `X-SF-Paging: offset` und, wenn eine weitere Seite vorhanden ist, mit `__next`. Wer dem Link folgt, bis er fehlt, erhält bei gleichem Bestand jede Entity genau einmal. Die Seitengröße kommt aus `customPageSize` oder der Einstellung des Dienstes mit Vorgabe 1000. `customPageSize` liegt zwischen 1 und 1000 einschließlich (`LH-FA-17` d, Bedarfsschritt 2 von open-iam). Die Collection-Antwort entspricht `SPEC-177` Nr. 4 a: `snapshot` und `cursor` sind im Leser gültig und führen bis zu ihrer Lieferung im Mock zu `ODR-E6006`. Andere Ressourcen folgen `SPEC-177` Nr. 9. Die Größenprüfung gilt auch für direkt gebaute Dienste (`SPEC-139` Nr. 2). `mock.Dienst.PageSize` trägt die wirksame Größe je Dienst, bei `0` bleibt das Blättern aus. Der Konstruktor `mock.New` weist Werte außerhalb `0` bis `1000` ab (`SPEC-195` Nr. 1). Der Kompatibilitätsnachweis B08 und B10 aus [`slice-v2-rundlauf`](../done/slice-v2-rundlauf.md) führt `$count=true` als weiterhin nicht unterstützte V2-Systemoption (`SPEC-173` Nr. 4). Ein syntaktisch zulässiger, ursprungsloser `$skiptoken=x` ergibt bei gültiger Collection-Anfrage mit aktivem Offset `ODR-E6005` (`SPEC-177` Nr. 7 c). Fingerabdruck und Prüfsumme des Tokens sind reine SHA-256-Berechnungen ausschließlich im lesenden Paging-Pfad (`SPEC-177` Nr. 7). Die Schlüssel-/Wertbildung der Mutationen bleibt nach `SPEC-193` Nr. 1 ohne Uhr, Zufall, Kennung oder Blättertoken. `Mocker` und seine Konfig bleiben ohne neuen Zustand (`SPEC-195` Nr. 12); `Dienst.PageSize int` ist die fünfte Dienstangabe. `Build` setzt den V2-Leser mit `WithBlaettern()` ein und gibt `PageSize` an `mock.New` weiter. Der Binary-Rundlauf belegt die Größenwirkung an zwei getrennt konfigurierten V2-Diensten und einem V2-Dienst mit Vorgabe sowie die unveränderte Verarbeitung von V4, Record und Replay. Die beiden konfigurierten V2-Dienste liefern die Folge an beiden Query-Grenzen mit den Plus-Lesarten `space` und `literal`. Der Mock übernimmt jeden wirksamen Dienstwert von `0` bis `1000` unverändert, auch bei mehreren Diensten. Das explizite `$inlinecount=none` lässt das Zählglied auf jeder Seite aus. Erfolgreiche Einzel-Entity-Antworten tragen auch bei aktiver Dienstgröße keinen Paging-Kopf. Gleichzeitige Offset-Aufrufe beziehen Daten und Token nur aus ihrem Aufruf (SPEC-195 Nr. 12).

**Ausführung der Collection.** Der Dienst führt den Abfrage-Interpreter mit Filter, Ordnung, `$skip`, `$top` und `$select` aus. Die Offset-Seite schneidet seine Ergebnisfolge, die Anzahl der Filtertreffer bleibt erhalten. Die `PageSize` des konfigurierten Dienstes schaltet die Fähigkeit ein. Rohquery, Position und Seitengröße leben im einzelnen Aufruf; die reine Tokenbildung und -prüfung bindet den Service und die übrigen Segmente nach `SPEC-177` Nr. 7.

**Übernimmt** (Geber [`slice-v2-paging-bausteine`](../done/slice-v2-paging-bausteine.md), `AGENTS.md` §3.13): Einhängen von `$skiptoken`, Setzen des Folge-Links, Seitengröße, Handbuch. Die Pflichten, die der Vertrag des Gebers dem Aufrufer stellt, führt der Architect vor dem Code hier mit ihren Nummern. Übernimmt auch F-8 aus dem Review des Gebers: Der Vertrag und der Rundlauf belegen, wie ein Folgeverweis an der maximalen V2-Query-Länge unverändert aufrufbar bleibt.

**Folge-Link an der Query-Grenze** (F-8, Review zu `slice-v2-paging-bausteine`). Der V2-Mock liefert einen direkt aufrufbaren `__next` auch nach einer Abfrage mit 32768 rohen Query-Bytes und 64 nichtleeren Segmenten. `SPEC-173` Nr. 12 bindet das Zusatzbudget an das letzte `$skiptoken` in der vom Mock ausgegebenen Form. `SPEC-177` Nr. 2 bindet den Schreiber an diese Form. Der HTTP-Rundlauf setzt eine URI-Query voraus. `%23` bleibt im Link bytegleich, ein rohes `#` weist schon der HTTP-Adapter ab (`SPEC-136` Nr. 4 j). Die Bildung übernimmt auch erfolgreich gelesene direkte Rohquery-Texte bytegleich.

**Übernimmt** von [`slice-v2-paging-konfiguration`](../done/slice-v2-paging-konfiguration.md) die Übergabe des typisierten Dienstwerts an den Mock, seine Wirkung auf Collection-Antworten und den Nachweis am Binary (`SPEC-177` Nr. 10).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Lesen und Validieren von `SERVICE_PAGE_SIZE` und `page_size` mit Vorgabe und Startfehlern liefert [`slice-v2-paging-konfiguration`](../done/slice-v2-paging-konfiguration.md).

- Grammatik der drei Blätteroptionen und Ausgabe des JSON-Felds `__next` — [`slice-v2-paging-bausteine`](../done/slice-v2-paging-bausteine.md). Die Prüfung des zusätzlichen Budgets der Folgeseite gehört hierher.
- `@odata.nextLink` für Version `4.0` — Out-of-Scope der Welle.
- `paging=cursor` und `paging=snapshot` samt ihren Werten in `X-SF-Paging` — [`slice-v2-paging-modi`](../open/slice-v2-paging-modi.md) übernimmt diese Modi (Zusage d, W7 in §6).
- Blättern innerhalb eingebetteter Collections — Out-of-Scope der Welle.

**Keine Mindestzahl.** Ein Slice mit *einem* echten Ausschluss ist besser als
einer mit vier erfundenen; die vier Klassen sind ein Suchraster, keine
Ausfüll-Liste. Suchreihenfolge: Was übernimmt ein **Folge-Slice** (mit
Kennung — und die Kennung muss den Punkt auch annehmen)? Was bleibt als
**Bestand** bewusst stehen (mit Begründung)? Was wäre ein **anderer Vorgang**?
Welche **Schicht** rührt der Slice nicht an?

Was hier steht, ist die Grenze, an der ein wachsender Slice sich messen lässt:
Wer später etwas mitnimmt, das hier ausgeschlossen war, hat den Plan
**geändert**, nicht nur ergänzt.

Die Gleichzeitigkeit der aktiven lesenden Offset-Pfade folgt dem unveränderten Vertrag `SPEC-195` Nr. 12. Der jeweilige Aufruf behält seinen eigenen Seitenzustand.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst — die
Gate-Läufe und die fünf Closure-Pflichten darunter zählen nicht mit.

- [ ] Offset verwendet die bereitgestellte Dienstgröße einschließlich der Vorgabe 1000. `customPageSize` ersetzt sie in beide Richtungen. Der Prozess belegt die Wirkung an getrennt konfigurierten V2-Diensten.
- [ ] Mock: Seiten zusammen mit `$filter`, `$orderby`, `$top`, `$skip`, `$select` und `$inlinecount`; `__next` absolut aus der öffentlichen Basis-URL; vollständig, ohne Doppel und wiederholbar (`LH-QA-02`), am Binary belegt. Der unverändert aufgerufene Folge-Link funktioniert auch an der Byte- und Segmentgrenze der Ausgangsabfrage (`SPEC-173` Nr. 12). Der Rundlauf belegt die Abweisung beider weiteren Modi an der Collection und das Ausbleiben des Paging-Kopfs am Fehler nach `SPEC-177` Nr. 4 a und 8.
- [ ] Kapitel zu V2 im Handbuch und Kataloge nachgezogen (Schlüssel, Verhalten, Folge nach Reset).
- [ ] `make gates` grün.
- [ ] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register (`../observations/`) fortgeschrieben — neues Verzeichnis `BEO-<KUERZEL>/<slug>/` oder eine weitere Datei in dessen `evidence/`; **kein Zaehler wird gesetzt**, er folgt aus den Dateien. Keine Beobachtung angefallen ist ebenfalls eine Antwort und wird in §7 notiert.
- [ ] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [ ] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen — im Repo **ohne** Wellen-Betrieb hier geprüft, im Repo **mit** Wellen von der nächsten Welle-Closure (auch für Slices ohne Wellen-Zugehörigkeit).

## 3. Plan (vor Code)

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8,
nicht die Antwort: Pfad-Berührung ist nicht hinreichend, und eine
Aussagen-Berührung steht hier gar nicht.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/hexagon/services/mock` | update | Offset-Seiten, Token und Folge-Link. Wirksame Dienstgröße und ihre Konstruktorprüfung nach `SPEC-195` Nr. 1. Die Ressourcenregeln und die Abweisung von `snapshot` und `cursor` folgen `SPEC-177` Nr. 4 a und 9. |
| `src/hexagon/services/mock/zustand_test.go` | update | Gleichzeitige aktive Paging-Pfade gemäß `SPEC-195` Nr. 12 prüfen und die Zusage des vorhandenen Testkopfs auf dessen tatsächliche Aufrufklassen beziehen (Review F-6). |
| `src/hexagon/services/mock/kein_zustand_test.go`, `schreiben_weitere_test.go` | update | `TestMockerFelder` führt exakt die fünf Dienstfelder einschließlich `PageSize int`, `TestKeineVergabe` erlaubt die reine SHA-256-Verwendung ausschließlich im Tokenbau und in der Tokenprüfung des lesenden Paging-Pfads. Die übrigen Struktur- und Schreibpfadgrenzen bleiben nach `SPEC-195` Nr. 12 und `SPEC-193` Nr. 1 gebunden. |
| `src/adapters/driven/odata/urlparserv2` | update | Gesamtform der Anfrage für Folgeseiten prüfen (`SPEC-173` Nr. 12) |
| `src/bootstrap/version.go` und Verdrahtung des Mock-Dienstes | update | Übergabe der typisierten Größe und der Blätter-Einhängung an den V2-Mock |
| `src/bootstrap/v2_ursache_test.go`, `tests/integration/v2_rundlauf_test.go` | update | Die Kompatibilitätsproben `TestV2Ursache` und `TestV2Kompat` führen `$count=true` als zweiten Fall der Ursache `option` neben `$expand`. P13 führt den gelesenen, ursprungslosen Token als `ODR-E6005` nach `SPEC-177` Nr. 7 c. |
| `tests/e2e/stufe_mock_test.go` und `tests/e2e/stufe_v2_paging_test.go` | update / neu | Beleg am Binary mit der Aufnahme- und Importhilfe des V2-Rundlaufs |
| `docs/user/benutzerhandbuch.md` und Kataloge der Spezifikation | update | Schlüssel und Kapitel |

**Leser des geänderten Verhaltens:** `src/hexagon/services/mock/mock.go` verarbeitet Methode, URL und Ressourcenweg. `lesen.go` bildet Fenster und Antwort. `src/bootstrap/wurzel.go` baut den Dienst mit dem Versionssatz aus `version.go`. Die Rundlaufhilfe für das Binary steht in `tests/e2e/stufe_v2_filter_test.go`; die Offset-Fälle bekommen eine eigene Testdatei, die `TestE2EMock` aufruft. Die Suche nach `$skiptoken=x` am Stand `a6614ac4` findet beide Kompatibilitätsproben des Root und seines HTTP-Rundlaufs. Das Raster bleibt bei je zwei Fällen pro Kompatibilitätsursache (zwölf Fälle) und vier Fehlerpaaren in `TestV2Ursache`.

**Fänger für die Lieferstufe.** Der direkte Diensttest führt beide weiteren Modi mit und ohne syntaktisch gültiges Token, bei unbekanntem Set und bei fehlerhafter URL. Er prüft Status, Ursache, Ort und das Ausbleiben von Token-Deutung, Coverage und Entity-Lesen. Der Binary-Lauf prüft die V2-Fehlerform, fehlenden `X-SF-Paging`-Kopf und fehlenden Folge-Link (`pagingFehlerV2`). Offset-Folgelinks führen wörtliche und kodierte Token-Namen und erhalten alle übrigen Segmente einschließlich ihrer Escapes und Leersegmente. Die Einstellwege und die Startfehlerränge stehen im Konfigurationsslice. P05 prüft hier die Ausgabe mit zwei getrennt konfigurierten V2-Diensten und mit der Vorgabe. Der direkte Konstruktor-Test prüft die wirksamen Größen und die Fehlergrenzen je Dienst ohne Portaufruf. Die Vorgabe und die Prüfung gegen die Version liegen beim `Build`.

**Zusage · Fänger** (vor Code).

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| P01 | Der V2-Mock nutzt die Blätter-Einhängung. V4, Record und Replay behalten ihre Verarbeitung (`SPEC-173` Nr. 11, `SPEC-177`). | `TestWahlPaging` prüft die Leser-Einhängung je Satz und die Weitergabe der wirksamen Größe. `TestWahlQueryPlus` prüft den V2-Leser mit `space` und `literal` an beiden Query-Grenzen in allen sechs Folgen der drei Dienste. `v2OffsetAmBinary` führt V2 und V4 in einem Prozess sowie Record und Replay derselben Blätterquery. `TestV2Ursache` und `TestV2Kompat` führen die weiterhin nicht unterstützte Option `$count=true` (HTTP 501, `ODR-E6006`, am Port `option` an `query/1`). | Die Einhängung fortlassen oder an einem anderen Modus- oder Versionspfad aktivieren. | andere |
| P02 | Auf Collections weisen die Offset-Zwischenstufe und ihre Fehlerpriorität `snapshot` und `cursor` nach dem Leser ab (`SPEC-177` Nr. 4 a). | `TestOffsetWeitereModi`. Raster für GET und HEAD, beide Modi, alle 64 nichtleeren Segmentpositionen der Modusoption; fehlendes und je zwei syntaktisch gültige Tokenwerte sowie ungültiger Tokenwert vor und hinter dem Modus, soweit ein Platz frei ist. Leersegmente zwischen den Optionen, Workspace-, Metadaten-, Modell-, Set-, Coverage- und URL-Fehlerrang. Ort und Aufrufgrenzen prüfen. | Einen der Modi als Offset deuten oder Coverage beziehungsweise Tokendeutung vorziehen. | andere |
| P03 | Die Seiten bestehen aus der gefilterten und total geordneten Folge (`SPEC-177` Nr. 4). | `TestOffsetFenster`. Ungeordnete Eingabe mit gemischten Filtertreffern, je Schlüsselordnung und `$orderby` inklusive Gleichstand. | Vor Filter oder Ordnung schneiden bzw. den Schlüssel als Zusatzordnung auslassen. | andere |
| P04 | `$skip` und `$top` begrenzen einmal das Fenster vor dem Seitenschnitt (`SPEC-177` Nr. 4). | `TestOffsetFenster`. Je `$top` zu G und `$skip` zur Trefferzahl unter, an und über der Grenze; Fenster über mehrere Seiten. | Die Fenstergrenze ignorieren oder das Fenster auf einer Folgeseite erneut anwenden. | andere |
| P05 | Ohne `customPageSize` gilt der wirksame Dienstwert, ohne Einstellung 1000. Ein Link steht genau vor einer weiteren Seite (`SPEC-177` Nr. 4 und 10). `mock.New` übernimmt `PageSize` von `0` bis `1000` je Dienst; außerhalb ist es `model.ErrUngueltig` ohne Port (`SPEC-195` Nr. 1). | `TestPagingNew`, `TestMockerFelder`, `TestOffsetSeitengroessen`, `TestPagingFehlerKopf`. `TestWahlPaging` prüft die wirksamen Dienstwerte. `v2OffsetAmBinary` führt die Prozessgrößen 2 und 3 sowie die Vorgabe an 999, 1000 und 1001 Entities. `TestPagingNew` prüft alle 1001 gültigen Werte und beide ungültigen Nachbarn an allen sechs Dienstpositionen (ein bis drei Dienste), Seite und Folgelink aus einem Bestand mit einem weiteren Treffer sowie den fehlenden Paging-Kopf und Link bei `0`. `TestMockerFelder` prüft die exakte Feldmenge und Typen samt `PageSize int`. | Feste Größe für alle Dienste oder Link schon bei genau G; eine Grenze der Prüfung in `New` auslassen, `0` vorbelegen oder nur den ersten Dienst prüfen; zusätzliches Dienst-/Konfigfeld oder falscher Typ eines Dienstfelds. | andere |
| P06 | `customPageSize` ersetzt den Dienstwert je Anfrage (`SPEC-177` Nr. 10). | `TestOffsetSeitengroessen`. Größen unter, an und über dem Dienstwert, einschließlich der erlaubten Endpunkte. | Den kleineren oder den größeren Wert wählen. | andere |
| P07 | `$select` projiziert jede Seite, ohne deren Elemente oder Ordnung zu ändern (`SPEC-177` Nr. 2 und 4, `SPEC-191`). | `TestOffsetFenster`. Kette mit Projektion auf der ersten, mittleren und letzten Seite, Vergleich der erwarteten Entity-Felder und Schlüsselordnung. | Die Projektion auf Folgeseiten auslassen oder vor der Ordnung den Sortierwert entfernen. | andere |
| P08 | `$inlinecount=allpages` zählt Filtertreffer vor dem Fenster und auf jeder Seite (`SPEC-177` Nr. 4); bei `none` fehlt das Zählglied (`SPEC-172` Nr. 6 b). | `TestOffsetFenster`. Seite 1 und 2 nach Filter, `$skip` und `$top`, jeweils mit eigener erwarteter Trefferzahl. `TestOffsetOhneCount` führt alle drei Seiten und das leere Fenster je GET und HEAD, fehlendes `paging` und `paging=offset`; Binary-Rundlauf verfolgt `none` mit beiden Plus-Lesarten. | Seiten- oder Fensterlänge zählen, `__count` auf Folgeseiten auslassen oder bei `none` auf einer Folge-/Endseite ausgeben. | andere |
| P09 | Ohne `paging` und bei `paging=offset` wiederholt ein unveränderter Bestand die Seiten einschließlich Ende (`SPEC-177` Nr. 4 und 7). | `TestOffsetFenster`. Je Modus jede Seite bis zum fehlenden Link verfolgen und dieselbe URL zweimal abrufen. | Position um eins versetzen oder Wiederholung an einen internen Zähler binden. | andere |
| P10 | Offset liest nach einer Bestandsänderung das neue Fenster (`SPEC-177` Nr. 4). | `TestOffsetBestandswechsel`. Zwischen erster und zweiter Seite den Bestand ändern, erwartete Folge aus neuer Ordnung und alter Position prüfen. | Die Ausgabefolge beim ersten Aufruf speichern und wiederverwenden. | andere |
| P11 | Der Link enthält die öffentliche Basis, Service-Root und Modell-Schreibweise des Sets (`SPEC-177` Nr. 2). | `TestOffsetFolgeSegmente`, `TestOffsetFenster`. Wurzel mit Basispfad und eigenem Service-Root, fremder Host-Header, Modellname. `v2OffsetAmBinary` ruft den codierten Set-Pfad bei fremdem Host auf und folgt dem Link mit Modell-Schreibweise. | Aus dem Header `Host` bilden oder einen Pfadbestandteil auslassen. | andere |
| P12 | Der Link erhält rohe Segmente und deren Folge, ersetzt genau den dekodierten alten Token-Namen und endet mit dem kanonischen Token (`SPEC-177` Nr. 2). | Je Optionsart und alle 5184 einmal dekodierbaren Token-Namensformen an den 19 Positionen der Rohsegment-Fixture; dieselbe zweite Collection und derselbe Folgelink wie beim kanonischen Token. `TestOffsetFolgeSegmente` führt auch ein direkt übergebenes rohes `#` als Text und `%23` als Escape; der Binary-Rundlauf `v2PagingGrenzen` folgt dem Link mit `%23` und versetzt die wörtliche und die `%24`-Form des alten Token-Namens. Der bestehende Adapter-Fänger `TestAnfrageRaute` belegt die Abweisung des rohen `#` vor dem Dienst. | Query dekodieren und neu sortieren, den kodierten Token-Namen behalten oder den Folgetoken nicht zuletzt setzen; `%23` umschreiben. | andere |
| P13 | Der Token ist deterministisch und an Modus, Service und den Fingerabdruck der übrigen rohen Query gebunden (`SPEC-177` Nr. 7). | Gleichheit bei gleicher Eingabe. `ODR-E6005` an `query/<n>` je Bindungsachse, bei abgeschnittenem, geändertem oder ursprungslosem Token (`$skiptoken=x`, Syntax gültig) sowie negativen, nicht ganzzahligen und nicht darstellbaren Positionen. Fehlerfolge mit `$count=true` in beiden Query-Reihenfolgen und mit unbekanntem Workspace nach §6. `TestOffsetToken` und `TestOffsetTokenRang` prüfen Bindungen und Fehlerfolge. `TestOffsetTokenPruefsumme` prüft beide SHA-256-Werte mit eigenem Orakel, `TestKeineVergabe` und `TestPaketOhneZustand` halten die eng begrenzte Verwendung und den übrigen Zustand nach §6. `TestPagingGleichzeitig` prüft die schon zugesagte Zustandsfreiheit mit dem Detektor und kontextbezogenen Wirkungs-Fängern an den aktiven Paging-Zweigen. | Eine Bindungsachse weglassen, eine ungültige Position übernehmen oder den Token-Ort durch einen allgemeinen Ort ersetzen; Fingerabdruck oder Prüfsumme durch falschen Digest ersetzen, SHA-/Token-Verwendung auf einen Schreibpfad ausdehnen oder verbotenen Import zulassen. | andere |
| P14 | Eine gültige Position am oder hinter dem Ende liefert eine leere Seite ohne Link (`SPEC-177` Nr. 4 und 7). | `TestOffsetBestandswechsel`. Gültigen Folgelink nach Verkleinerung des Bestands an und hinter das Fensterende führen. | Einen Positionierungsfehler melden oder am Ende einen Link ausgeben. | andere |
| P15 | Genau ein `X-SF-Paging: offset` steht auf jedem V2-Mock-Collection-Erfolg (`SPEC-177` Nr. 8). | `TestPagingFehlerKopf`, `TestOffsetFenster`, `TestOffsetSeitengroessen`, `TestPagingRessourcen`. Header je Erfolgs- und Fehlerart, Collection-Seite und Ressource zählen, auch bei leerer Seite. `v2OffsetAmBinary` prüft zusätzlich HEAD und das leere Ergebnis am Prozess. `TestPagingRessourcen` und der Binary-Ressourcenlauf prüfen erfolgreiche Einzel-Entities ohne Blätteroptionen bei aktivem Paging je GET und HEAD ohne Paging-Kopf. | Kopf auf einer Seite auslassen oder im Fehler- und Ressourcenpfad setzen. | andere |
| P16 | Einzel-Entity, `/$count` und `$metadata` behandeln die drei Optionen ressourcengerecht (`SPEC-177` Nr. 9). | `TestPagingRessourcen`. Kreuzprodukt aus Ressourcen, Methoden, Optionsarten und Reihenfolge der konkurrierenden Optionen aus §6. Status und Optionsort, fehlender Kopf und Link sowie ausbleibende Coverage-/Entity-Zugriffe bei Abweisung prüfen. | Eine Option auf Einzel-Entities nutzen, beim `/$count` den Token akzeptieren, eine erlaubte Option dort ablehnen oder die spätere Option melden. | andere |
| P17 | Die übrige Query hält das eigene Budget von 32768 Byte mit und ohne Token (`SPEC-173` Nr. 12 b). | `TestFolgerahmenGrenzen`. Grenztripel der rohen Bytes bei konstanter Segmentzahl je Token-Anwesenheit. | Tokenlänge auf das Budget der übrigen Query addieren oder ein Byte mehr annehmen. | andere |
| P18 | Die übrige Query hält das eigene Budget von 64 nichtleeren Segmenten mit und ohne Token (`SPEC-173` Nr. 12 b). | `TestFolgerahmenGrenzen`. Grenztripel der Segmentzahl bei konstanter Bytezahl je Token-Anwesenheit. | Token als 65. übriges Segment zählen oder das Segmentlimit erhöhen. | andere |
| P19 | Das zusätzliche Tokenbudget gilt von 1 bis 16384 Bytes (`SPEC-173` Nr. 12 a). | `TestFolgerahmenTokenGrenzen`, `TestFolgerahmenOhneZusatz`. Leere Eingabe und Grenzwerte 1, 16383, 16384, 16385 bei gefülltem übrigem Budget. | Die Obergrenze inklusiv falsch anwenden oder Leerstring freistellen. | andere |
| P20 | Das Zusatzbudget gilt ausschließlich für die kanonische rohe Endform bei aktiver Einhängung (`SPEC-173` Nr. 12 a). | `TestFolgerahmenOhneZusatz`, `TestFolgerahmenAlphabet` und `TestFolgerahmenKodierteNamen`. Alle 5183 kodierten Endnamen direkt an und über beiden Grenzen getrennt, außerdem die übrigen ausgeschlossenen Rohformen im Grenztripel einschließlich fehlender Einhängung. | Je Rohform das Budget gewähren oder den Schalter weglassen. | andere |
| P21 | Der Parser hält Rangfolge der Gesamtform, Pfadsyntax und Optionsprüfung ein (`SPEC-160` Nr. 5, `SPEC-173` Nr. 12 b, `SPEC-177` Nr. 1 d). | `TestFolgerahmenRang`. Fehlerpaare in beiden Budgetlagen mit und ohne Token sowie beide Namensformen des doppelten Tokens. | Eine frühere und spätere Prüfung vertauschen. | andere |
| P22 | Der reale Prozess liefert einen unverändert aufrufbaren Link aus einer Query an beiden Grenzen (`SPEC-173` Nr. 12, `SPEC-177` Nr. 2). | `v2PagingGrenzen` im Binary-Rundlauf bei beiden Plus-Lesarten mit 32768 Bytes und 64 nichtleeren Segmenten bis zur letzten Seite; Wiederholung jeder Seite, Abweisung einer weiteren Byte- oder Segmentzahl, `%23` und rohes `+` bytegleich im Link. | Folgequery ohne Zusatzbudget lesen oder alten Token beim Schreiben behalten. | andere |
| P23 | Handbuch nennt die Anwendung der Dienstgröße, Vorrang der Anfrage und die Folge bei Bestandswechsel (`SPEC-177` Nr. 4 und 10). | Handbuchabschnitt `Blättern in Collections` bei der Übergabe gegen den Vertragsort und `TestOffsetBestandswechsel` lesen; `make handbuch-check` und `make katalog-check` prüfen die Betriebsschlüssel. | Einen stabilen Offset-Verlauf trotz Bestandswechsel zusagen. | andere |

**Produktteile der Verdrahtung.** Der Composition Root setzt `WithBlaettern()` im V2-Satz und übergibt die wirksame `Dienst.PageSize` an `mock.New`. `TestWahlPaging` prüft diese Werte je Version und Dienstposition. Im Prozess belegt der Rundlauf auf vier Services die Größenwirkung, den unveränderten absoluten Folgeverweis, die Ressourcenfehler und die Aufnahme/Replay-Zuordnung derselben Blätterquery. Die beiden Bestandstests der Ursache `option` führen `$count=true`. Der Abschnitt `Blättern in Collections` im Handbuch nennt die Wirkung der Konfigurationsschlüssel und die Folge bei Bestandswechsel.

**Unabhängige Produktteile.** `urlparserv2.gesamtform` verwendet bei aktiver Einhängung die zwei Maße von `queryBudget` (Bytes der übrigen Rohquery und Zusatzsegment) in unveränderter Fehlerfolge; danach erhält der Leser alle Segmente. Der Mock prüft den Modus und die Tokenbindung nach dem aufgelösten Set und vor der Coverage. `ohneToken` erhält die übrigen rohen Segmente einschließlich der leeren, `offsetToken` bildet die Bindung und SHA-256-Prüfsumme, `tokenPosition` vergleicht die kanonische Darstellung. `schneideSeite` schneidet das Ergebnisfenster und bildet `FolgeLink`; `collection` setzt den Paging-Kopf allein auf die erfolgreiche Antwort. Einzel-Entity und Anzahl prüfen ihre Ressourcenoptionen vor dem jeweiligen Datenzugriff. Die vorhandenen Port-Fakes tragen alle Aufrufbelege. Der direkte P12-Fänger führt das kartesische Produkt aller 5184 Token-Namensformen (sechs Zeichen mit zwei Schreibweisen und vier mit drei) an 19 Segmentpositionen, 98496 Paarungen. P13 ändert jede der 11 Optionsarten und vertauscht jedes der 55 Positionspaare. P20 führt 35 ausgeschlossene Rohformen über beide Grenztripel und das rohe druckbare Alphabet außer dem strukturellen Trenner `&` an vier Wertpositionen über beide Budgets. Die 5183 nicht-kanonischen Token-Endnamen durchlaufen zusätzlich je vier Fälle (genau an und über jeder der beiden unabhängigen Grenzen), 20732 Fälle. Die Namensformen sind die vollständige einmal dekodierbare ASCII-Zeichenmenge des Namens. Für die Kombination der übrigen Rohtexte und Segmentreihenfolgen mit diesen Formen gelten die feste 18-Segment-Fixture und das separate Options-, Positionspaar- und Alphabet-Raster (P12, P13, P20). Akzeptiertes Negativ: 0 von unbegrenzt vielen vollständigen Rohquery-Kombinationen außerhalb dieser Prüfgrenze werden exhaustiv geführt. Grund: die Namensform und die Bytegleichheit des verbleibenden Texts sind getrennte Achsen. Folge: ein nur bei einer außerhalb der Fixture liegenden Kombination auftretender Linkfehler könnte eine Folgeseite unaufrufbar machen. Die F-8-Lieferstufe am Binary belegt `TestE2EMock/V2_Offset/Querygrenzen`.

**Mutationsmessung der unabhängigen Produktteile (Implementer, 2026-12-22).**

Der Docker-Lauf von `make docs-check`, `make test` und `make lint` ist grün (0 Doku-Befunde, 0 Lint-Befunde). Die nachgezogenen Positionsachsen führen in die vollständige Paket-Nullprobe des anschließenden `mutationslauf.sh` (Paket `urlparserv2` und `mock`). Ergebnis 92 von 92 Mutationen gezielt `rot`, je ein Testprozess, 0 `rot-paket`, 0 `gruen`, 0 `flatternd`, 0 Übersetzungsfehler, 0 Abbruch. Messender: Implementer, Container vier CPUs, 4 GiB, gemeinsame Sperre. Host-Last (`loadavg`, erster Wert) vor dem Mutationslauf 7,50, nachher 25,14; zu Beginn der einzelnen Mutationen 7,48 bis 25,67. Jede Mutation gehört zur Klasse `andere` und wurde mit ihrem genannten Fänger rot gesehen. Die Verdrahtungs- und Prozessnachweise für P01, P05, P13 und P22 stehen im folgenden Messabschnitt, dazu der Handbuchabgleich P23.

| Zusage | Mutation (Kennung ohne Zusage-Präfix) | Roter Fänger | Rot/Prozesse | Host-Last |
|---|---|---|---|---|
| P02 | `cursor-bedienen`, `snapshot-bedienen`, `coverage-vor-modus`, `tokendeutung-vor-modus` | `TestOffsetWeitereModi` | 4/4 | 7,96–8,40 |
| P03 | `filter-fortlassen`, `ordnung-fortlassen`, `key-zusatzordnung-fehlt` | `TestOffsetFenster` | 3/3 | 8,29–8,43 |
| P04 | `skip-fortlassen`, `top-fortlassen`, `skip-wiederholt` | `TestOffsetFenster` | 3/3 | 8,39–8,39 |
| P05 | `struktur-zusatzfeld`, `struktur-anderer-feldtyp` | `TestMockerFelder` | 2/2 | 9,04–9,04 |
| P05 | `feste-groesse`, `link-bei-genau-G` | `TestOffsetSeitengroessen` | 2/2 | 8,52–8,52 |
| P05 | `new-null-vorgabe` | `TestPagingFehlerKopf` | 1/1 | 8,16–8,16 |
| P05 | `new-negative-erlaubt`, `new-ueber1000-erlaubt`, `new-nur-erster` | `TestPagingNew` | 3/3 | 8,16–8,52 |
| P06 | `min-statt-vorrang`, `max-statt-vorrang` | `TestOffsetSeitengroessen` | 2/2 | 7,91–7,91 |
| P07 | `projektion-folgeseite` | `TestOffsetFenster` | 1/1 | 7,75–7,75 |
| P08 | `seitenlaenge-statt-zahl`, `zahl-nur-erste` | `TestOffsetFenster` | 2/2 | 7,75–7,75 |
| P09 | `position-plus-eins` | `TestOffsetFenster` | 1/1 | 7,85–7,85 |
| P10 | `bestand-einfrieren` | `TestOffsetBestandswechsel` | 1/1 | 7,85–7,85 |
| P11 | `fremde-wurzel`, `set-fehlt` | `TestOffsetFolgeSegmente` | 2/2 | 8,03–8,03 |
| P12 | `kodierten-token-behalten`, `leersegmente-entfernen`, `token-zuerst`, `raute-umkodiert`, `uebriges-segment-fehlt` | `TestOffsetFolgeSegmente` | 5/5 | 7,94–22,32 |
| P13 | `struktur-import-crypto-rand`, `struktur-import-sha512`, `struktur-import-fnv`, `struktur-import-math-rand`, `struktur-import-v2`, `struktur-import-time`, `struktur-import-uuid`, `struktur-sha-alias`, `struktur-sha-andere-datei`, `struktur-sha-new`, `struktur-sha-ausserhalb-token`, `struktur-schreibpfad-aufruf`, `struktur-schreibpfad-referenz`, `struktur-schreibpfad-seitenschnitt`, `struktur-schreibpfad-leseSeite`, `struktur-roher-import` | `TestKeineVergabe` | 16/16 | 8,78–22,32 |
| P13 | `dienstbindung-fehlt`, `querybindung-fehlt`, `pruefsumme-und-bindungen-fehlen`, `tokenort-allgemein`, `fremder-modus-akzeptiert`, `ungueltige-position-angenommen` | `TestOffsetToken` | 6/6 | 7,48–9,58 |
| P13 | `digest-ohne-trennzeichen`, `digest-andere-eingabe`, `digest-pruefsumme-konstant`, `digest-pruefsumme-fehlt` | `TestOffsetTokenPruefsumme` | 4/4 | 13,54–19,21 |
| P13 | `tokendeutung-vor-workspace` | `TestOffsetTokenRang` | 1/1 | 9,61–9,61 |
| P13 | `struktur-methode-an-seite` | `TestPaketOhneZustand` | 1/1 | 10,89–10,89 |
| P14 | `position-am-ende` | `TestOffsetBestandswechsel` | 1/1 | 7,48–7,48 |
| P15 | `kopf-nur-erste-seite` | `TestOffsetFenster` | 1/1 | 7,85–7,85 |
| P15 | `kopf-fehlt-bei-leer` | `TestOffsetSeitengroessen` | 1/1 | 7,85–7,85 |
| P15 | `kopf-auch-v4`, `kopf-am-fehler` | `TestPagingFehlerKopf` | 2/2 | 24,77–24,77 |
| P15 | `kopf-auch-anzahl` | `TestPagingRessourcen` | 1/1 | 7,85–7,85 |
| P16 | `count-token-akzeptiert`, `entity-eine-option-erlaubt`, `spaetere-option`, `entity-token-erlaubt`, `entity-modus-erlaubt`, `count-erlaubte-option-abgewiesen`, `metadaten-option-abgewiesen` | `TestPagingRessourcen` | 7/7 | 7,94–25,67 |
| P17 | `token-in-bytebudget`, `ein-byte-mehr` | `TestFolgerahmenGrenzen` | 2/2 | 8,02–8,02 |
| P18 | `token-in-segmentbudget`, `ein-segment-mehr` | `TestFolgerahmenGrenzen` | 2/2 | 8,02–8,02 |
| P19 | `obergrenze-fehlt` | `TestFolgerahmenOhneZusatz` | 1/1 | 9,61–9,61 |
| P19 | `obergrenze-exklusiv`, `leer-privilegiert` | `TestFolgerahmenTokenGrenzen` | 2/2 | 7,78–7,78 |
| P20 | `einhaengung-fehlt`, `kodierter-name-privilegiert`, `trail-amp-privilegiert`, `alphabet-fremd-privilegiert`, `token-vorne-privilegiert`, `kodierter-wert-privilegiert` | `TestFolgerahmenOhneZusatz` | 6/6 | 7,78–9,61 |
| P21 | `query-segmente-vor-pfad`, `dopplung-token-nach-zusatzbudget`, `querylaenge-vor-pfadlaenge`, `pfadsegmente-vor-querylaenge`, `querysegmente-vor-querylaenge`, `query-syntax-vor-pfad` | `TestFolgerahmenRang` | 6/6 | 7,96–9,56 |

**Mutationsmessung der Verdrahtung und des Prozesses (Implementer, 2026-12-22).**

Gemeinsamer Scratch-Stand aus dem geprüften DateTimeOffset-Produktstand `50a9dcd4` und Offset-Stand `c191e0b4`, mit der Verdrahtung dieses Slice. `make docs-check` (1857 Dateien, 0 Befunde), `make handbuch-check`, `make katalog-check`, `make lint` (0 Befunde) und `make test-integration` (alle elf Stufen) waren grün. Die Anwendung des Verdrahtungsdiffs auf den integrierten main-Stand ist konfliktfrei. Die Nullprobe von `mutationslauf.sh` für das Gesamtpaket `src/bootstrap` erreichte die Werkzeuggrenze von 120 Sekunden. Die Diagnose im kopierten Baum im gepinnten Race-Image unter denselben CPU-/RAM-Grenzen ergab grüne Gesamtpakete `src/bootstrap` (228,512 s) und `tests/integration` (94,092 s) und grüne benannte Testläufe. Die sechs Mutationstests liefen darauf im kopierten Baum mit `go test -trimpath -buildvcs=false -count=1 -timeout=2m -v -run` auf den jeweils benannten Test, ohne Netzwerk und Mount. Der Messende zählt je Mutation einen Prozess und den benannten roten Fänger nach Wiederherstellung der unveränderten Datei. Die Host-Last (`loadavg`, erster Wert) vor dem gezielten Lauf 8,84, nachher 10,79. Alle sechs gezielt rot, jeweils aus dem in der Tabelle benannten Grund.

| Zusage | Mutation (Kennung ohne Zusage-Präfix) | Roter Fänger und Ursache | Rot/Prozesse | Host-Last |
|---|---|---|---|---|
| P01 | `leser-einhaengung-fehlt` | `TestWahlPaging`: V2-Optionen bleiben `Sonstige`, Token ergibt `ODR-E6006` | 1/1 | 8,84 |
| P01 | `v4-mit-v2-leser` | `TestWahlPaging`: V4 liest Blätteroptionen in `Blaettern` und nimmt Token an | 1/1 | 11,68 |
| P05 | `groesse-nicht-uebergeben` | `TestWahlPaging`: V2-Dienstgrößen 0 statt Vorgabe und Einstellung | 1/1 | 11,06 |
| P05 | `default-999` | `TestWahlPaging`: V2-Vorgabe 999 statt 1000 | 1/1 | 10,74 |
| P01/P13 | `kompat-count-wurzel` | `TestV2Ursache`: `$count=true` ergibt `ODR-E6005` statt `ODR-E6006` | 1/1 | 10,60 |
| P01/P13 | `kompat-count-rundlauf` | `TestV2Kompat`: `$count=true` ergibt 400 `ODR-E6005` statt 501 `ODR-E6006` | 1/1 | 10,60 |

Für die drei Prozessmutationen wurde jeweils allein eine Produktstelle im Scratch verändert und das Binary über `make test-integration` gebaut und geprüft. Jeder Lauf liefert Exit 1 genau in der Stufe `TestE2EMock` mit dem genannten Untertest, die nebenstehenden Stufen bleiben grün. Die Produktdatei wurde jeweils wiederhergestellt. Messender: Implementer, je ein Lauf mit vier CPUs und 4 GiB unter der gemeinsamen Sperre. Drei von drei gezielt rot, 0 Übersetzungs- oder Aufbaufehler. Zusammen mit den 92 Paketmutationen und den sechs gezielten Verdrahtungsmutationen sind 101 von 101 Mutationen in ihrem Fänger rot gesehen.

| Zusage | Mutation | Roter Fänger und Ursache | Rot/Prozesse | Host-Last vorher/nachher |
|---|---|---|---|---|
| P01 | Record weist `paging=cursor` mit 501 `ODR-E6006` ab | `TestE2EMock/V2_Offset`: Record mit Blätteroptionen liefert 501 statt 200 | 1/1 | 10,79 / 10,98 |
| P01 | Replay weist `paging=cursor` mit 501 `ODR-E6006` ab | `TestE2EMock/V2_Offset`: Wiedergabe liefert 501 `ODR-E6006` statt Aufnahme 200 | 1/1 | 10,98 / 12,44 |
| P22 | `queryBudget` schließt den aktiven V2-Leser vom Zusatzbudget aus | `TestE2EMock/V2_Offset/Querygrenzen`: unverändert aufgerufene Folge-URL ergibt 400 `ODR-E6005` statt Collection 200 | 1/1 | 12,44 / 12,10 |

P23: Der Handbuchabschnitt „Blättern in Collections“ ist gegen `SPEC-177` Nr. 4 und 10 sowie `TestOffsetBestandswechsel` gelesen. Er nennt die Dienstgröße einschließlich der Vorgabe, den Vorrang von `customPageSize` auch über der Dienstgröße und die mögliche doppelte oder fehlende Entity nach Schreiben, Reset und Restore. Die Prüfschlüssel stehen im Katalog, `make handbuch-check` und `make katalog-check` sind grün. Eine Zusage stabiler Offset-Folgen bei verändertem Bestand widerspricht diesem Abgleich.

**Mutationsmessung der Review-Korrekturen (Implementer, 2026-12-22).**

Der Fix umfasst fünf Testdateien. Der Produktstand trägt weiterhin die ursprünglichen Offset-Mechanismen. Die vollständig aufgeführten Review-Befunde betreffen die Nachweisgrenze. Der korrigierte Scratch-Baum aus `ee94e887` lief im gepinnten Race-Image `sha256:8913e34025c595515cd85b338b5e06d8f003dc6772bf6e481f608887ae0767cf` unter der gemeinsamen Sperre, vier CPUs, 4 GiB ohne zusätzlichen Swap, ohne Netzwerk und Mount. Nullproben vollständig grün in `mock` (17,173 s, gesetzte Laufgrenze 8 min) und `urlparserv2` (1,693 s, 5 min), gezielt `TestWahlPaging|TestWahlQueryPlus` im Root (2,604 s, 2 min) und `TestPagingGleichzeitig` mit Race (1,091 s, 2 min). Der echte Binary-Rundlauf des Fängerstands war in allen elf Stufen grün. Die Zeiten sind Einzelmessungen des laufenden Hosts, keine Laufzeitvergleiche. Last vor der Paketprobe 11,95, danach 10,88 (erster `loadavg`-Wert). Die 17 Produktmutationen sind im kopierten Baum jeweils separat gefahren, 21 von 21 benannten Testprozessen gezielt rot, 0 Übersetzungs- oder Aufbaufehler. Alle Produktdateien wurden wiederhergestellt. Je Klasse folgt auf den Reviewer-Beleg auch eine Mutation an einer weiteren Form der Zusage. Für F6 sind die Race-Prozesse getrennte `go test -race -count=1`-Läufe, die übrigen benannten Läufe `go test -count=1 -timeout=3m`; die Wirkungswiederholung folgt darunter.

| Befund · Zusage | Mutation | Roter Fänger und Ursache | Rot/Prozesse | Host-Last zuvor |
|---|---|---|---|---|
| F-1 · P05 | R01: 999 auf 1000 runden | `TestPagingNew/1_0_999`: 1000 Entities und kein Link statt 999 und Link | 1/1 | 11,49 |
| F-1 · P05 | zusätzlich: 411 am dritten Dienst auf 412 runden | `TestPagingNew/3_2_411`: 412 Entities statt 411, Link fehlt | 1/1 | 11,45 |
| F-2 · P15 | R02: Kopf auf erfolgreicher Einzel-Entity | `TestPagingRessourcen`: `[offset]` bei GET und HEAD | 1/1 | 11,45 |
| F-2 · P15 | zusätzlich: Kopf allein auf HEAD-Einzel-Entity | `TestPagingRessourcen`: `[offset]` bei HEAD | 1/1 | 11,45 |
| F-3 · P12 | R03: gemischt kodierten Token-Namen erhalten | `TestOffsetFolgeSegmente/0`: `$skiptok%65%6E` ergibt `ODR-E6005` auf gültigem Token | 1/1 | 11,41 |
| F-3 · P12 | zusätzlich: `$s%6bi%70token` erhalten | `TestOffsetFolgeSegmente/11`: dieselbe gültige zweite Seite ergibt `ODR-E6005` | 1/1 | 11,41 |
| F-3 · P20 | R26: `%24%73kiptoken` im Endsegment privilegieren | `TestFolgerahmenKodierteNamen/%24%73kiptoken`: bei Byte- bzw. Segmentüberschreitung Erfolg statt `zu_lang`/`zu_viele` | 1/1 | 11,70 |
| F-3 · P20 | zusätzlich: `$s%6bi%70token` im Endsegment privilegieren | `TestFolgerahmenKodierteNamen/$s%6bi%70token`: beide Überschreitungen fälschlich gültig | 1/1 | 11,70 |
| F-4 · P01/P22 | R24: Einhängung nur bei nichtwörtlichem Plus | `TestWahlQueryPlus`: Lesart `literal` an beiden Grenzen `zu_lang`/`ODR-E6005` | 1/1 | 11,70 |
| F-4 · P01/P22 | zusätzlich: Einhängung nur bei wörtlichem Plus | `TestWahlQueryPlus`: Lesart `space` an beiden Grenzen `zu_lang`/`ODR-E6005` | 1/1 | 11,80 |
| F-5 · P08 | R25: `none` zählt auf Folgeseiten | `TestOffsetOhneCount`: zweite GET-Seite mit `Anzahl.Vorhanden=true` | 1/1 | 11,80 |
| F-5 · P08 | zusätzlich: `none` zählt nur auf letzter HEAD-Folgeseite | `TestOffsetOhneCount`: dritte HEAD-Seite mit Zählglied | 1/1 | 11,50 |
| F-6 · SPEC-195 Nr. 12 | R27: aktiven Dienstwert in Mocker-Konfig schreiben | `TestPagingGleichzeitig`: Datenrennen `collection` ↔ `dienstFuer` in jedem Einzelprozess | 3/3 | 11,46–11,50 |
| F-6 · SPEC-195 Nr. 12 | zusätzlich: selben Dienstwert nur bei Folgeseite schreiben | `TestPagingGleichzeitig`: Datenrennen `collection` ↔ `dienstFuer` in jedem Einzelprozess | 3/3 | 11,30–11,50 |
| F-6 · P13/P15 | zusätzlich: Coverage auf HEAD-Folgeseiten zweimal lesen | `TestPagingGleichzeitig`: `Coverage.Get` je betroffener Aufruf-ID 2 statt 1 | 1/1 | 11,30 |
| F-7 · P02 | R28: stets `query/2` | `TestOffsetWeitereModi/GET_cursor_1`: `option` an `query/2` statt `query/1` | 1/1 | 11,30 |
| F-7 · P02 | zusätzlich: 37. Segment als 36. melden | `TestOffsetWeitereModi/HEAD_snapshot_37`: `option` an `query/36` statt `query/37` | 1/1 | 11,30 |

**F-6, Wirkungswiederholung.** Die wiederholte Nullprobe `go test -count=20 -timeout=3m -run '^TestPagingGleichzeitig$'` im kopierten Baum ist 20/20 grün in einem Prozess. Die zusätzliche Mutation der Coverage-Abfrage allein bei HEAD-Folgeseiten ist 20/20 rot in einem Prozess, genau 2560 von 2560 erwarteten Doppelaufrufen (128 pro Wiederholung). Last vor dem Lauf 8,14, danach 7,43. Messender: Implementer. Je Wiederholung der Ausgangsprobe umfasst die Wirkungsmatrix 1280 Aufrufe (16 × 4 × 20). Die Kontext-ID verknüpft jeden der 640 erfolgreichen Aufrufe mit genau einem Coverage-, Entity- und Collection-Schreiber-Aufruf, die 640 Fehleraufrufe mit keinem dieser drei. Die geschriebenen Collection-Modelle einschließlich Link stimmen je Aufruf mit dem Modell seines Einzelaufrufs überein. Das Race-Ergebnis ist je Mutation 3 von 3 getrennten Prozessen, die Wirkungsprobe 20 von 20 Wiederholungen desselben Prozesses. Die Schreibmutationen und die doppelte Coverage sind von der Strukturprüfung getrennte Nachweise für den bestehenden unveränderlichen Zustandsvertrag.

**F-4, zusätzliche Binary-Mutation.** `make test-integration` baut mit R24 allein in `version.go` das Binary und liefert Exit 1. `TestE2EMock/V2_Offset` scheitert mit `501 ODR-E6006` beim Aufruf des regulären, zuvor ausgegebenen Folgetokens des Dienstes mit `literal`. Alle übrigen zehn Stufen sind grün. Die zunächst im Scratch-Treiber erwartete Abweichung bereits auf der Erstseite trifft nicht zu; die korrigierte Ursachenprüfung des aufgezeichneten Laufs bestätigt den benannten roten Fänger und den 501-Fehler. Die Mutation wurde wiederhergestellt, der Produkttext bytegleich zum Worktree gegengelesen. Last vor dem Binary-Mutanten 11,66, nach dem anschließend wieder freigegebenen Lock 8,14. Messender: Implementer, ein Testprozess in der genannten Binary-Stufe. Der unveränderte Prozess liefert beide Plus-Lesarten auch an der Querygrenze, der gezielte Root-Lauf zeigt den Zusatzbudget-Ausfall derselben Mutation (`zu_lang` an `query`).

Die Prüfgrenzen der Review-Korrektur sind je Klasse in §3 und §6 angegeben. Für F-7 umfasst das Raster die 256 Modus-/Methoden-/Positionszellen; ein vorhandener Token steht jeweils am ersten oder letzten nichtleeren Segment, sofern dieses nicht das Modussegment ist. Insgesamt 7680 lesbare Rangfälle einschließlich der weitergeführten kurzen Anfragen und 508 Syntaxrangfälle. Für F-5 ergeben die beiden Methoden und die zwei Modusformen je drei Seiten und eine leere Seite, im Binary zwei vollständige Folgen mit `none`. Für F-3 bildet der Generator sechs Zeichen mit je zwei und vier Zeichen mit je drei Schreibweisen, prüft die Eindeutigkeit aller Formen und löst die Namen unabhängig als einmal dekodierten Text auf. Beide Testpakete führen diese Menge; die kanonische Endform steht in den bestehenden Folgerahmenproben.

Rohbytes gegengelesen mit `LC_ALL=C grep -P`: `src/adapters/driven/odata/urlparserv2/folgerahmen_test.go` (nicht-ASCII-Zeichen als `zeichen(0xe9)`) und `src/hexagon/services/mock/blaettern_test.go` (rohes `#`, `%23`, Escape-Schreibweisen und SHA-Byte-Orakel) sowie `tests/e2e/stufe_v2_paging_test.go` (`%23` und rohes `+` im Folgelink, `%50` im Ressourcennamen, `%44` im Query-Wert) und `docs/user/benutzerhandbuch.md` (Betriebsschlüssel und Folge bei Bestandswechsel).

Die Prozessfälle nutzen die vorhandenen V2-Metadaten und Entity-Fixtures sowie den vorhandenen Admin- und Prozess-Client. Ein gemeinsamer Referenzserver liefert die vier Service-Roots (zwei V2-Dienste mit fünf Entities und unterschiedlichen Größen, V2 mit 1001 Entities und Vorgabe, V4 mit zwei Entities aus dem vorhandenen CSDL). Die Dienstfälle nutzen die vorhandenen Port-Fakes.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): [welle-odata-v2](../done/welle-odata-v2.md), [`slice-metadata-xml-typen`](../done/slice-metadata-xml-typen.md) (Trigger der [Welle](../welle-odata-v2-iam.md)), `slice-v2-paging-bausteine` und [`slice-v2-paging-konfiguration`](../done/slice-v2-paging-konfiguration.md) liegen in `done/`, W4 (§6) ist beantwortet und der Vertrag liegt auf `main`.

**Marke und Schnitt** (Planner, 2026-12-16, `SPEC-128` Nr. 1). Mit Konfiguration ergibt die Schätzung 2850 (30 Zeilen `andere`, 450 Zeilen Produktcode, keine zusätzlichen Fakes), Marke 3900. Der Schnitt liegt vor dem Code bei [`slice-v2-paging-konfiguration`](../done/slice-v2-paging-konfiguration.md), dessen validierter Dienstwert separat lieferbar ist. Für das Offset-Paging bleiben 23 Zeilen `andere`, 310 Zeilen Produktcode, keine zusätzlichen Fakes. Schätzung 2150, Marke 3000. Der Planner bestätigt am 2026-12-22 Basis und Pfade des Offset-Slice. Die Metrik ist die Summe aus Einfügungen und Löschungen von `git diff --numstat <Basis>..<letzter Commit des Slice>` über seine Pfade, Tests eingeschlossen.

~~~groessenmarke
basis: 694aa304f79fa990b39ab9092ba46b18d31f864a
pfad: src/adapters/driven/odata/urlparserv2/parser.go
pfad: src/adapters/driven/odata/urlparserv2/blaettern.go
pfad: src/adapters/driven/odata/urlparserv2/folgerahmen_test.go
pfad: src/hexagon/model/query_segmente.go
pfad: src/hexagon/services/mock/mock.go
pfad: src/hexagon/services/mock/lesen.go
pfad: src/hexagon/services/mock/blaettern.go
pfad: src/hexagon/services/mock/blaettern_test.go
pfad: src/hexagon/services/mock/zustand_test.go
pfad: src/hexagon/services/mock/kein_zustand_test.go
pfad: src/hexagon/services/mock/schreiben_weitere_test.go
pfad: src/bootstrap/version.go
pfad: src/bootstrap/wurzel.go
pfad: src/bootstrap/version_wahl_test.go
pfad: src/bootstrap/v2_ursache_test.go
pfad: tests/integration/v2_rundlauf_test.go
pfad: tests/e2e/stufe_mock_test.go
pfad: tests/e2e/stufe_v2_paging_test.go
produktcode: 310
fakes: 0
schaetzung: 2150
marke: 3000
~~~

**Kollisionen:** Die Konfiguration und [`slice-v2-datetimeoffset`](../done/slice-v2-datetimeoffset.md) liegen in `done/`. Der integrierte DateTimeOffset-Stand enthält den gemeinsamen Bootstrap-Versionssatz `src/bootstrap/version.go`, dessen Test `version_wahl_test.go`, Änderungen an `tests/integration/v2_rundlauf_test.go` und das Handbuch. Die unabhängigen Offset-Produktteile und ihre Dienst- und Parser-Fänger liegen vor; `parser.go`, `blaettern.go`, `mock.go` und `lesen.go` sind gegen den DateTimeOffset-Stand abgeglichen. Der integrierte Stand trägt die gemeinsame Verdrahtung, die Ersetzung der Kompatibilitätsprobe in der Rundlauf-Testdatei, den Binary-Nachweis und das Handbuch. Die DateTimeOffset-Messblöcke für den gesamten URL-Leser, das Modellpaket und die gemeinsame Rundlauf-Testdatei erfassen auch Pfade dieses Slice; der Planner belegt die Zuordnung fremder Zeilen bei jedem Handoff nach `SPEC-128` Nr. 4 g. Die beiden Kompatibilitäts-Testpfade und die beiden Struktur-Fänger sind vor ihrer Änderung in den Block aufgenommen. Die Struktur-Fänger tragen den reinen Token-Mechanismus und das typisierte Dienstfeld. Die 13 Messpfade von [`slice-v2-linkseiten-codec`](slice-v2-linkseiten-codec.md) sind disjunkt zu den 18 Offset-Paging-Messpfaden. Schätzung und Marke gelten über die genannten Pfade.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): die vor Code festgesetzte Schätzung verlangt einen Schnitt nach `SPEC-128` Nr. 1. Nach Code trägt eine Überschreitung ihre gemessene Zahl und ihren Grund nach Nr. 5 d.
- `in-progress` → `open` (blockiert): eine Randform ohne Ort.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

DoD vollständig, Review und Verifikation ohne offenes HIGH oder MEDIUM, `make gates` grün, und die Closure-Notiz mit Lerneintrag liegt in §7.

## 6. Risiken und offene Punkte

Die [Review-Befunde](../../../reviews/2026-12-22-slice-v2-paging-review.md#findings) am Stand `ee94e887` betreffen die Nachweisgrenze bestehender Zusagen. Die Größe wurde vor dem Code gesetzt; der zusätzlich gezählte Pfad des vorhandenen Gleichzeitigkeitstests gehört zum Nachweis des aktiven Paging-Mechanismus. Die Marke bleibt 3000.

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- **F-1 (P05)** — **Ausgang:** entfallen (Implementer). `TestPagingNew` führt die 6006 gültigen und 12 ungültigen Größen-/Positionszellen mit wirksamer Collection-Größe, Kopf und Link. R01 und eine Rundung von 411 auf 412 am dritten Dienst sind rot (§3).
- **F-2 (P15)** — **Ausgang:** entfallen (Implementer). Erfolgreiche Einzel-Entity bei aktiver Dienstgröße ohne Blätteroption je GET und HEAD am Dienst und am Binary. R02 und der nur bei HEAD ergänzte Kopf sind rot (§3).
- **F-3 (P12, P20)** — **Ausgang:** entfallen (Implementer). Die 98496 Token-Namens-/Positionspaarungen und 20732 Budgetfälle der kodierten Endnamen sind geführt. R03/R26 und die zusätzliche gemischt kodierte Namensform in beiden Prüfwegen sind rot (§3).
- **F-4 (P01, P22)** — **Ausgang:** entfallen (Implementer). Beide Plus-Lesarten stehen im Root-Raster und im Binary-Rundlauf an der gleichzeitigen Byte-/Segmentgrenze. R24 und die Gegenlesart sind am Root rot, R24 zusätzlich am Binary (§3).
- **F-5 (P08)** — **Ausgang:** entfallen (Implementer). `TestOffsetOhneCount` prüft 16 Seiten aus acht Folgen einschließlich leerem Fenster, je GET/HEAD und explizitem bzw. fehlendem Offset. R25 und ein Zählglied nur auf der letzten HEAD-Seite sind rot. Der Binary-Lauf folgt `none` in beiden Plus-Lesarten (§3).
- **F-6 (P13, P15)** — **Ausgang:** entfallen (Implementer). `TestPagingGleichzeitig` führt 1280 parallele Aufrufe je Prozess, 640 erfolgreiche und 640 Fehleraufrufe, und vergleicht pro Aufruf Antwort, Collection-Schreiberargumente und drei Datenport-Zähler. R27 und der nur bei Folgeseiten gesetzte Dienstwert werden in je drei von drei Race-Einzelprozessen erkannt; die zusätzliche doppelte Coverage bei HEAD-Folgeseiten ist in 20/20 Wiederholungen rot (2560/2560 Wirkungen). Der vorhandene Kopf von `TestGleichzeitig` benennt dessen nichtblätternde Aufrufklassen. Zusätzlicher Messpfad `src/hexagon/services/mock/zustand_test.go` steht in §4.
- **F-7 (P02)** — **Ausgang:** entfallen (Implementer). Je Methode und Modus führen 64 Moduspositionen mit Leersegmenten, zwei lesbare Tokenwerte und Syntaxfehler, jeweils am ersten/letzten Platz soweit möglich, und die bestehende kurze Query. Die Rangmatrix bleibt je lesbarem Fall erhalten. R28 und ein falscher Ort bei Position 37 sind rot (§3).

Die [Verifikation](../../../reviews/2026-12-22-slice-v2-paging-verifikation.md#findings-der-verifikation) am Stand `d8ff24d0` hat alle sieben Review-Klassen mit eigenen Mutationen erfasst. Vier MEDIUM-Befunde gehen zur gezielten Fixrunde an den Implementer; der Verifier kontrolliert die korrigierten Klassen.

- **VF-1 (P16)** — **Ausgang:** offen, Implementer. Fehlerort der Blätteroption an Einzel-Entity und Token an `/$count` je Methode und an jeder zulässigen Segmentposition; beide Aufrufstellen des Vertrags (`SPEC-177` Nr. 9, `SPEC-160` Nr. 4). Belege V8/V11.
- **VF-2 (P13)** — **Ausgang:** offen, Implementer. Fehlerort des lesbaren, ungültigen Offset-Tokens je Methode, Position, Query-Form und Tokenfehlerklasse (`SPEC-177` Nr. 7 c, `SPEC-160` Nr. 4). Beleg V9.
- **VF-3 (P15)** — **Ausgang:** offen, Implementer. Kein Paging-Kopf an der erfolgreichen Einzel-Entity je Methode und Auswahlform, einschließlich expliziter Projektion und `Select.Alle` (`SPEC-177` Nr. 8/9). Beleg V10.
- **VF-4 (P12)** — **Ausgang:** offen, Implementer. Die §6-Zeile zur Namens-/Positionsklasse samt Fänger nennt die nachgeprüften 5184 Namensformen an 19 Positionen (98496), wie §3 und F-3.

- **W4, Seitengröße** — **Ausgang:** entschieden (Owner, [`welle-odata-v2-iam`](../welle-odata-v2-iam.md) §5). `SERVICE_PAGE_SIZE` und `page_size` setzen die Größe je V2-Dienst auf eine ganze Zahl von 1 bis 1000. Mit Vorgabe 1000 erhält eine ungefilterte Collection ab 1001 Entities einen Folgeverweis. `customPageSize` hat für die einzelne Anfrage Vorrang (`SPEC-177` Nr. 10, `SPEC-179`). Die wirksame Dienstgröße ist nach `SPEC-195` Nr. 1 die Fähigkeit des Mock. Der Nullwert lässt Blättern aus, die Größe bei aktivem Blättern liegt zwischen 1 und 1000. `Build` setzt die Vorgabe und prüft die Version nach `SPEC-139` Nr. 2. Die Größeninvariante des direkten Mock-Konstruktors ist entschieden (Architect, 2026-12-22).
- **W4, Änderung des Vorschlags** (`2026-12-01-sap-handbuch-odata-v2-abgleich`; gelesen, nicht gemessen): Vorgabe und Maximum des Dienstes sind 1000 mit `__next`, `$top` höchstens 1000, `customPageSize` ändert die Seite. Der Vorschlag „Vorgabe aus“ weicht davon ab: ein Client sähe am Mock keinen Folge-Link, wo der Dienst einen liefert. Zur Wahl stehen (a) Vorgabe aus, wie vorgeschlagen, mit dem Wert 1000 als Rat im Handbuch, (b) Vorgabe 1000 für Version `2.0` ohne Konfiguration, eine Änderung des Verhaltens vorhandener Aufbauten — **Ausgang:** beantwortet mit W4 oben (Vorgabe 1000, je Dienst einstellbar); `customPageSize` gehört nicht zur Entscheidung und bleibt beim Vertrag (Architect).
- **W7, weitere Modi** — **Ausgang:** entschieden (`LH-FA-17.d` und `SPEC-177` Nr. 4 a bis 6). Der Offset-Stand weist `snapshot` und `cursor` auf Collections ausdrücklich ab. Die vollständige Zusage liefern beide Modi in [`slice-v2-paging-modi`](../open/slice-v2-paging-modi.md).
- Eine Reihenfolge ohne `$orderby`, die zwischen zwei Seiten wechselt, verlöre oder verdoppelte Entities — **Ausgang:** entfallen: die Ordnung ist total und nach dem Schlüssel (`SPEC-191` Nr. 3 d, `SPEC-177` Nr. 4); der Fänger ist der Test mit gemischter Reihenfolge der Eingabe.
- Eine Änderung des Bestands zwischen zwei Seiten (Reset, Restore, Schreiben) — **Ausgang:** entschieden (Architect, 2026-12-03): `offset` liest je Seite neu und kann eine Entity doppelt oder gar nicht liefern; das ist eine *Folge im Betrieb* des Modus ohne Zustand (`SPEC-177` Nr. 4), `snapshot` und `cursor` sind der Weg dagegen ([`slice-v2-paging-modi`](../open/slice-v2-paging-modi.md)); das Handbuch nennt es.
- Eine Folge im Betrieb fehlt im Handbuch (`BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch`) — **Ausgang:** entfallen. Der Abschnitt „Blättern in Collections“ nennt die Dienstgröße, den Vorrang der Anfrage und doppelte oder fehlende Entities bei Änderungen des Bestands. P23 trägt den Abgleich mit `SPEC-177` Nr. 4 und 10 sowie `TestOffsetBestandswechsel`.
- **F-8, Query-Grenze beim Folge-Link** — **Ausgang:** entschieden (Architect, `SPEC-173` Nr. 12 und `SPEC-177` Nr. 2). Eine Erhöhung des gemeinsamen Budgets würde auch Erstabfragen betreffen und ein Kunde könnte erneut eine Query ohne Platz für den Folgeverweis senden. Das separate Budget gilt für das letzte rohe `$skiptoken` in Ausgabeform. Das Raster führt die beiden unabhängigen Grenzen sowie die Rangfolge.
- **Rohquery außerhalb der URI-Form** — **Ausgang:** entschieden (Architect, 2026-12-22). Der Textvertrag des direkten URL-Lesers bleibt `SPEC-160` Nr. 1. Die Abweisung des rohen `#` geschieht am HTTP-Adapter nach `SPEC-136` Nr. 4 j; der Dienst behält die übrigen Segmente nach `SPEC-177` Nr. 2 bytegleich. Die Prüfgrenze des unveränderten HTTP-Rundlaufs ist die URI-Query-Grammatik (RFC 3986 §3.4). Akzeptiertes Negativ: 0 von unbegrenzt vielen HTTP-URL-Interpretationen der vom Leser akzeptierten Texte außerhalb dieser Grammatik sind als unverändert transportierbar geprüft. Grund: die direkte Schnittstelle nimmt Text entgegen; ein URL-Client kann bei Text außerhalb der URI-Grammatik weitere Zeichen kodieren oder als URL-Trenner deuten. Folge: die Bytegleichheit des ausgegebenen Textes bleibt prüfbar, seine Verwendung als URL kann Zeichen ändern oder verlieren und das Token ungültig machen. Ein rohes `#` erreicht den Mock über den HTTP-Listener nicht; `%23` bleibt bei der Bildung und im Rundlauf erhalten.
- **Reine Token-Hashes und Struktur-Fänger** — **Ausgang:** entschieden (Architect, 2026-12-22). Der bestehende Match-Key (`model.BildeSchluessel`, `SPEC-116`) redigiert und sortiert Query-Paare und eignet sich wegen der Bindung an rohe Segmente samt Reihenfolge und Leersegmenten nach `SPEC-177` Nr. 2 und 7 nicht als Paging-Fingerabdruck. SHA-256 für Fingerabdruck und Prüfsumme bleibt beim Token im lesenden Paging-Pfad. `TestKeineVergabe` aus dem Schreibvertrag (`SPEC-193` Nr. 1) prüft weiterhin alle Produktdateien von `mock`: `time`, `math/rand` samt Unterpaketen, `crypto/`- und `hash/`-Pakete sowie UUID-Pakete sind untersagt, mit genau einer auf die Tokenbildung begrenzten Ausnahme: der gewöhnliche Import `crypto/sha256` in `blaettern.go` mit allein den Verwendungen `sha256.Sum256` und `sha256.Size` in `offsetToken` und `tokenPosition`. Der Fänger prüft auch die Aufruf-/Referenzpfade zu diesen Funktionen: `tokenPosition` und die Seitenausgabe verwenden `offsetToken`, `leseOffsetSeite` verwendet `tokenPosition`; die beiden Paging-Helfer zum Lesen und Ausgeben sind allein im Collection-Pfad erreichbar. Aliase, Blank-/Dot-Importe, ein anderer SHA-Aufruf oder eine Referenz aus dem Schreibpfad sind Befunde. Die bestehenden `TestPaketOhneZustand`-Grenzen (keine neue Paketvariable, Sperre, Goroutine, Zustand oder Methode eines anderen Typs) bleiben wirksam. Die Quelle und die beiden SHA-Werte werden unabhängig geprüft; Prüfsumme und Fingerabdruck sind keine Kennungs- oder Zufallsvergabe. `TestMockerFelder` bewahrt genau das eine Konfigfeld am `Mocker` und die bestehende Konfig-Feldmenge; `Dienst` besteht aus `ID`, `Root` (string), `Codecs` (*outbound.CodecSatz), `Etag` (bool), `PageSize` (int).
- **Kompatibilitätsnachweis des V2-Rundlaufs** — **Ausgang:** entschieden (Architect, 2026-12-22). `TestV2Ursache` und `TestV2Kompat` führen weiterhin zwei Fälle je Kompatibilitätsursache. Für `option` stehen `$expand=Category` und `$count=true` (`SPEC-173` Nr. 4 und `SPEC-174` Nr. 1 bis 4). Die zweite Option hat keine V2-Entsprechung; die Zähloption von V2 ist `$inlinecount`. `$skiptoken=x` ist syntaktisch lesbar, sein fehlender Ursprung ergibt bei gültiger Offset-Collection-Anfrage den Tokenfehler `ODR-E6005`, Ursache `wert`, Ort `query/1` (`SPEC-177` Nr. 7 c). Die Prüfung des URL-Lesers geht der Prüfung von Workspace, Metadaten, Set und der Token-Deutung voraus (`SPEC-195` Nr. 3, `SPEC-177` Nr. 4 a und 7). P01 hält die Kompatibilitätsproben, P13 die Abweisung des ungültigen Tokens.
- **Folgeverweis und Token** — **Ausgang:** entschieden (`LH-FA-17.d`, `SPEC-177` Nr. 2, 4 und 7). Der Link ist absolut und enthält die verbleibenden Query-Segmente in ihrer ursprünglichen Form, gefolgt von `$skiptoken`. `ODR-E6005` bezeichnet ein fremdes oder ungültiges Token im unterstützten Modus. Die Abweisung der beiden Modi im Offset-Stand steht in Nr. 4 a.
- **Randformen** (`AGENTS.md` §3.12, §3.16) — **Ausgang:** entschieden (Architect, 2026-12-03), Raster:

| Operation × Argumentart | Entscheidung | Ort | Fänger |
|---|---|---|---|
| `mock.New` × `Dienst.PageSize` negativ / `0` / sämtliche `1` bis `1000` / `1001` | `0` ohne Blättern, `1` bis `1000` mit unveränderter Größe; außerhalb `0` bis `1000` kein Dienst und `model.ErrUngueltig` ohne Fehlerobjekt, Code oder Konfigurationswert im Text; kein Portaufruf. Die Versionswerte des Satzes bleiben frei | `SPEC-195` Nr. 1; `SPEC-139` Nr. 2 und 11 (Vorgabe und Version im Root) | P05: `TestPagingNew` mit 6006 gültigen Größen-/Positionszellen und 12 ungültigen (ein bis drei Dienste), gültigen gemischten Größen und freier `Codecs.Version`; Größe und Link aus der echten Collection, bei `0` weder Paging-Kopf noch Folgeverweis. Kein Abbruchargument an `New`; Wiederholung mit gleicher Konfig liefert denselben Größenentscheid. |
| Struktur-Fänger × `Dienst`-Feldmenge, Typen der fünf Felder, `Mocker`/Konfig | Genau die vereinbarten fünf Dienstfelder und die vorhandene unveränderliche Konfig-Struktur (`SPEC-195` Nr. 1 und 12, `SPEC-280` Nr. 2) | `SPEC-195` Nr. 1 und 12, `SPEC-280` Nr. 2 | P05: `TestMockerFelder`, Mutation zusätzliches Feld, geänderter Feldtyp |
| Tokenbau/-prüfung × rohe Segmentfolge (keine, ein leeres Segment, geänderte Bytes, andere Folge) und Bindungsdaten/Prüfsumme | SHA-256 je roher Segmentfolge nach `SPEC-177` Nr. 7 und über die vollständigen Bindungsdaten, kein Zustand, keine Uhr/Zufall/Kennung. Fehler am Token nach Nr. 7 c | `SPEC-177` Nr. 7 | P13, `TestOffsetTokenPruefsumme`: eigenständige SHA-Orakel je Digest, Mutation konstante/falsche Digest-Eingabe und fehlende Prüfsumme |
| Struktur-Fänger × importiertes Paket, Datei, SHA-Verwendung und Aufrufpfad | Alle verbotenen Klassen wie im Schreibvertrag; einzig reine SHA-256-Bildung im vereinbarten lesenden Tokenpfad zulässig | `SPEC-193` Nr. 1, `SPEC-195` Nr. 12, `SPEC-177` Nr. 7 | P13: `TestKeineVergabe` und bestehender `TestPaketOhneZustand`; Mutationen anderer `crypto/`, `hash/`, `rand`, `time`, UUID-Import, SHA-Import an fremder Stelle, unerlaubte SHA-Funktion und Aufruf/Referenz aus Schreibpfad |
| Collection lesen × Dienstgröße fehlt / 1 / 1000 / zwei unterschiedliche Einstellungen | Der typisierte Wert pro Dienst gilt, default 1000. Eingabe- und Startmatrix führt der Konfigurationsplan | `SPEC-139` Nr. 2, `SPEC-177` Nr. 10 | P05 |
| `Build` × `Dienst.PageSize` negativ / `0` / `1` / `1000` / `1001` bei `2.0`, `4.0` und leerer Version | `0` liefert bei V2 `1000`, bei V4 ungesetzt. Grenzen gelten bei V2. Andere Werte bzw. explizite Größe bei V4 ergeben `model.ErrUngueltig` vor Ablage und Verdrahtung | `SPEC-139` Nr. 2 | Direkter `Build`-Test mit Konfigurationsliteral und Ablage-/Verdrahtungsprüfung |
| Collection lesen × Menge 0 / `G` / `G`+1 / 2`G` Entities | leer, kein Link / eine Seite, kein Link / zwei Seiten, Link / zwei Seiten, kein Link auf der zweiten | `SPEC-177` Nr. 4 | Test je Zahl, beide Seiten der Grenze |
| Collection lesen × `$top` kleiner / gleich / größer als `G` | eine Seite ohne Link (`$top` ≤ `G`); mit `$top` > `G` Seiten im Fenster, der Link trägt `$top` | `SPEC-177` Nr. 4 | Test je Fall |
| Collection lesen × `$skip` ab der Zahl der Treffer | leer, kein Link | `SPEC-177` Nr. 4 | Test |
| Collection lesen × `$inlinecount=allpages` / `none` | `__count` ist bei `allpages` die Zahl der Treffer vor `$skip` und `$top` auf jeder Seite; bei `none` fehlt es | `SPEC-177` Nr. 4, `SPEC-172` Nr. 6 b | `TestOffsetFenster` und `TestOffsetOhneCount`, beide Methoden je Seite und leeres Fenster |
| Collection lesen × `customPageSize` fehlend / `1` / `1000` / `1001` / `0` / zweimal | Einstellung / gültig / gültig / `wert` / `wert` / `option_doppelt` | `SPEC-177` Nr. 1 c, 10 | Test je Wert (der Leser: `slice-v2-paging-bausteine`) |
| Collection lesen × `customPageSize` über der Einstellung des Service | gilt (ersetzt in beide Richtungen) | `SPEC-177` Nr. 10 | Test mit Einstellung 5 und `customPageSize=7` |
| Collection lesen × `$count=true` / `$skiptoken=x` / beide in beiden Reihenfolgen | `$count=true` allein ist `ODR-E6006`/501, `option` an `query/1`; `$skiptoken=x` allein ergibt nach erfolgreicher Workspace-, Metadaten- und Set-Prüfung `ODR-E6005`/400, `wert` an `query/1`. Zusammen entscheidet der URL-Leser mit `ODR-E6006`, `option` am Segment von `$count`, vor Token-Deutung | `SPEC-173` Nr. 4, `SPEC-174` Nr. 1, `SPEC-195` Nr. 3, `SPEC-177` Nr. 1 a und 7 c | P01: `TestV2Ursache` am Port und `TestV2Kompat` über HTTP mit `$count=true`; P13: ursprungsloses Token und Paarprüfung in beiden Reihenfolgen |
| Collection lesen × `$count=true` oder `$skiptoken=x` bei unbekanntem Workspace | `$count=true` ergibt `ODR-E6006` vor dem Workspace-Lesen; bei `$skiptoken=x` entscheidet der Workspace-Fehler `ODR-E7001` vor der Token-Deutung | `SPEC-195` Nr. 3 d und f, `SPEC-177` Nr. 4 a und 7 c | P13, bestehende Error-Rang-Proben am Root und am Mock |
| Folgeseite lesen × Token gültig / abgeschnitten / fremd (anderer Service, andere Option, andere Reihenfolge) / Position negativ, nicht ganzzahlig oder nicht darstellbar / gültige Position an oder hinter dem Ende | Seite / `ODR-E6005` / `ODR-E6005` / `ODR-E6005` / leere Seite ohne Link | `SPEC-177` Nr. 7 c und 4 | Test je Form. Ende und dahinter über zuvor ausgegebene Tokens und verkleinerten Bestand prüfen. |
| Folgeseite lesen × Token des Modus `snapshot` oder `cursor` an einer Anfrage `offset` | `ODR-E6005` | `SPEC-177` Nr. 7 c | Test |
| Collection `GET`/`HEAD` × `snapshot` oder `cursor`, ohne Token / mit syntaktisch gültigem Token / mit syntaktisch ungültigem Token / unbekanntem Set | `ODR-E6006` `option` vor Token-Deutung bei gültiger Anfrage. Syntax- und Setfehler behalten ihren Rang | `SPEC-177` Nr. 1, 4 a, `SPEC-196` Nr. 2 | `TestOffsetWeitereModi`: beide Modi und Methoden, 64 nichtleere Moduspositionen mit Leersegmenten; Token fehlt, zwei gültige Formen oder Syntaxfehler, vor/hinter dem Modus soweit möglich. Ort und weder Coverage noch Entity-Lesen bei Abweisung |
| Einzel-Entity `GET`/`HEAD` × keine Blätteroption bei aktiver Dienstgröße | erfolgreich ohne `X-SF-Paging` und ohne Folgeverweis | `SPEC-177` Nr. 8 und 9 | `TestPagingRessourcen` und `v2PagingRessourcen` am Binary |
| V2-URL-Leser × Plus-Lesart `space` / `literal`, kanonischer Folgetoken an beiden Query-Grenzen | Plus ergibt Leerzeichen bzw. Plus; Blätteroptionen und Zusatzbudget gelten in beiden Lesarten | `SPEC-173` Nr. 8, 11 und 12 | `TestWahlQueryPlus`, `v2PagingGrenzen` am Binary für beide Dienste |
| Gleichzeitiges Collection-Lesen × GET/HEAD, erste / mittlere / letzte Seite, expliziter Offset, leeres Fenster, Cursor / Snapshot, zwei fremde Token und URL-Syntaxfehler | Der Mocker ändert seine Konfig nicht; Reproduktion der einzelnen Antwort, Portaufrufe und Collection-Schreiberargumente je Aufruf | `SPEC-195` Nr. 12, `SPEC-177` Nr. 4 a und 7 | `TestPagingGleichzeitig` unter `make test-race`, 16 Goroutinen × 4 Runden × 20 Anfragen, `TestGleichzeitig` hält die vorhandenen nichtblätternden Aufrufwege |
| Query bei aktivem Blättern × Länge der übrigen rohen Query unter / an / über 32768 Byte | normal lesen / normal lesen / `zu_lang` an `query`, mit und ohne Token | `SPEC-173` Nr. 10 e und 12 b | Parser-Test über Grenztripel; am Binary genau 32768 und über 32768 |
| Query bei aktivem Blättern × nichtleere übrige Segmente 63 / 64 / 65 | normal lesen / normal lesen / `zu_viele` an `query`, mit und ohne Token | `SPEC-173` Nr. 1 und 12 b | Parser-Test über Grenztripel; am Binary genau 64 und über 64 |
| Zusatzbudget × letzter Tokenwert 1 / 16384 / 16385 Bytes | eigenes Budget / eigenes Budget / allgemeine Grenze | `SPEC-173` Nr. 12 und Nr. 12 a | Parser-Test bei 32768 übrigen Bytes, je Wert mit reinem Alphabet und an beiden Rändern |
| Zusatzbudget × Name oder Wert prozentkodiert, Token fehlt / leer / alphabetfremd / nicht letztes Segment, ein `&` hinter dem Token, Einhängestelle aus | allgemeines Budget der Query; Fehler nach dem bisherigen Leser innerhalb der allgemeinen Grenze | `SPEC-173` Nr. 12 a, Nr. 11, `SPEC-177` Nr. 1 | Parser-Test je Form innerhalb und jenseits der Byte- und der Segmentgrenze |
| Zusatzbudget × Fehlerpaare der Gesamtform, Pfadsyntaxfehler und doppeltes Token | Reihenfolge Pfadlänge, Query-Länge, Pfadsegmentzahl, Query-Segmentzahl, Pfadsyntax, Optionsprüfung | `SPEC-160` Nr. 5, `SPEC-173` Nr. 12 b, `SPEC-177` Nr. 1 d | Parser-Test über geordnete Fehlerpaare mit und ohne Zusatzbudget; doppelte Option in beiden Namensformen bei gültigem Pfad |
| Tatsächlichen Folge-Link wiederholen × Maximalgrenze der ersten Seite / erste Seite mit gültigem nicht-terminalem Token | weiterblättern / alter Token entfällt und neuer Token steht zuletzt | `SPEC-177` Nr. 2, Nr. 4 und 7; `SPEC-173` Nr. 12 | Binary-Rundlauf am Limit in Bytes und Segmenten zugleich; unveränderte Folge-URL und Wiederholung prüfen |
| Folge-Link × 17 wörtliche oder kodierte Token-Namensformen an 19 Segmentpositionen und übrige Segmente mit Escapes, leeren Segmenten oder ohne `=` | Ein Token zuletzt, übrige Segmente bytegleich in ihrer Folge. Der Fingerabdruck schließt das erkannte Token-Segment aus | `SPEC-177` Nr. 2 und 7 a | `TestOffsetFolgeSegmente` führt 17 Namensformen an 19 Segmentpositionen. Der Binary-Rundlauf prüft die wörtliche und die mit `%24` kodierte Form an jeder Position seiner Query und folgt der realen URL. |
| Folge-Link × rohes `#` in `RawQuery` als Text am direkten URL-Leser und Mock | Der Leser behandelt `#` als Text. Bei erfolgreichem Lesen übernimmt der Mock das Segment bytegleich; die Interpretation als HTTP-URL liegt außerhalb der Prüfgrenze | `SPEC-160` Nr. 1 und `SPEC-177` Nr. 2 | `TestArgumente` (V2), `TestOffsetFolgeSegmente` mit `sap-raute=a#b`, Folgelink als Text prüfen |
| HTTP-Request-Target × rohes `#` / `%23` im Query-Wert | Rohes `#` ergibt vor dem Dienst `400` `ODR-E5006`; bei `%23` bleibt das Segment bytegleich und der Folgelink ist unverändert aufrufbar | `SPEC-136` Nr. 4 b, i und j, `SPEC-177` Nr. 2 | Bestehende `TestAnfrageRaute` und `TestAnfrageRauteNichtBetroffen`; Binary-Rundlauf mit `sap-client=a%23b` über mehrere Seiten |
| `/$count` × `customPageSize`, alle drei `paging`-Werte, `$skiptoken` | Größe und Modus nach erfolgreichem URL-Lesen ohne Wirkung, Token `option` vor Coverage, ohne Paging-Kopf | `SPEC-177` Nr. 9 | Je Option, auch gültiger weiterer Modus mit inkompatibler Parserkombination als Gegenfall |
| Einzel-Entity × jede der drei Optionen, zugleich / falscher Schlüssel; `/$metadata` × jede der drei Optionen | Einzel-Entity `option` am ersten betroffenen Segment nach Schlüsselprüfung. Metadaten ignorieren sie nach dem URL-Lesen. Beide ohne Kopf und Link | `SPEC-177` Nr. 9, `SPEC-196` Nr. 7 a und b | Je Option, Fehlerpaar und Ressource |
| Kopf `X-SF-Paging` × Collection erste Seite / Folgeseite / leer | `offset` je Antwort | `SPEC-177` Nr. 8 (Modus `offset`; die Modi `snapshot` und `cursor` liefert `slice-v2-paging-modi`) | Test je Seite |
| Abbruch des Clients, Wiederholung einer Seite | gleiche Bytes bei gleichem Bestand (kein Zustand) | `SPEC-177` Nr. 4 | Test: zweimal dieselbe Seite |
| Record, Replay | unverändert (Match-Key trägt die Query mit dem Token) | `SPEC-170` Nr. 6 | vorhandener Test, ein Fall |
| Modus `hybrid` | nicht zulässig für V2 | `SPEC-175` Nr. 5 | — (gilt nicht, Grund dort) |
| Version `4.0` | unverändert, kein `__next`, kein Kopf | `SPEC-177` Nr. 9 | vorhandener Test, ein Fall |
| Schreiben zwischen zwei Seiten | `offset` kann doppelt oder gar nicht liefern | `SPEC-177` Nr. 4 | Test, der das Verhalten nennt (kein Fehler) |

**Zusage · Fänger** (Ergänzung zu §3, `AGENTS.md` §3.15): je Zeile des Rasters der Fänger der letzten Spalte; dazu: der Link trägt alle Optionen unverändert, jedes Segment bytegleich, `$skiptoken` zuletzt (`SPEC-177` Nr. 2; Test Schleife über Optionen, Mutation „Option fehlt im Link“ und „`$skiptoken` zweimal“); der Link nennt `PUBLIC_BASE_URL`, nie den `Host` (Test mit fremdem `Host`-Header); jede Entity erscheint auf der Kette genau einmal in der Folge der Ordnung (Test Schleife über Mengen und Größen, Mutation „erste Seite überlappt“).

- **Bedarf von open-iam (Architect, 2026-12-03; Beleg `/Development/open-iam/spec/specification.md` SPEC-505 Nr. 5, SF-E2E-003):** der Slice rückt in der Reihenfolge nach Bedarf auf Schritt 2 (nach `slice-v2-filter-in`). **Entschieden:** W4, `customPageSize` bis 1000 (Option ohne `$`, Teil von `slice-v2-paging`, ungültiger Wert ist ein Fehler); `__next` ist absolut aus der öffentlichen Basis-URL und trägt alle Optionen der Anfrage (der Connector folgt ihm „unverändert“, ein Verweis außerhalb des eigenen Hosts verwirft das Ergebnis); `$top` und `$skip` bleiben unterstützt (der Bedarf verbietet dem Connector sie, nicht dem Mock). **Zurückgestellt:** die Sonderfälle zu `$top` kleiner als die Seite im Raster bleiben Architect; die Zeile *Lastenheft 1.1.0* oben ist mit W7 beantwortet (annehmen und bedienen: [`slice-v2-paging-modi`](../open/slice-v2-paging-modi.md)) — **Ausgang:** entschieden (Architect), der Planner zieht §1 bis §3 beim Start nach.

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

*Wird bei der Closure gefüllt.*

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

**Vorgelagert — Sub-Area-Wahl prüfen:** Berührt ist allein der Default `*` aus der Modus-Deklaration in `harness/conventions.md`; es gibt keine feinere Sub-Area, die zu prüfen wäre.

**Vorgelagert — offene Beobachtungen sichten:** Register am Start (2026-12-22) gesichtet. `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (9 Dateien), `BEO-REPO/auswahl-statt-menge-der-konfiguration` (1 Datei), `BEO-REPO/antwort-des-owners-auf-weniger-faelle-als-der-vertrag-traegt` (3 Dateien, W4), `BEO-REPO/menge-ohne-ihre-positionen` (36 Dateien, Position alter Token und anderer Optionen) und `BEO-REPO/bedingter-blockpfad-zaehlt-fremde-zeilen` (7 Dateien, gemeinsame Messpfade). Kein offener Eintrag verlangt vor diesem Slice einen eigenen Slice.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
