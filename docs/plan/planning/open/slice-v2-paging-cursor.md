# Slice slice-v2-paging-cursor: V2-Cursor-Paging nach typisiertem Schlüssel

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-odata-v2-iam](../welle-odata-v2-iam.md), Bedarf-Schritt 2, Lieferstufe Cursor.

**Bezug:** `LH-FA-17` d, `LH-FA-09`, `LH-FA-10`, `LH-QA-02`, `LH-QA-05`, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-177` Nr. 1 e, 2, 4 a, 5, 7 bis 9 · `SPEC-191` Nr. 3 d/e · `SPEC-195` Nr. 1, 3, 11/12 · `SPEC-196` Nr. 2, 5, 10 · `SPEC-139` Nr. 11 · `SPEC-175` Nr. 3/8 · `SPEC-173` Nr. 11/12 · `SPEC-198` Nr. 5.
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie
(Baseline-Regelwerk `grundlagen-referenz-richtung.md`
§Referenz-Richtung (SDP), `grundlagen-source-precedence.md` §ID-Schema als Klammer).

**Verantwortlich:** —
**Autor:** Codex (Planner). **Datum:** 2026-12-22.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Der V2-Mock liefert nach bildbarer typisierter Schlüsselposition die erste und jede folgende Collection-Seite in `paging=cursor`, mit `X-SF-Paging: cursor` und dem absoluten Folgeverweis. Bei unverändertem Bestand liefert die vollständige Folge alle Treffer einmal in Schlüsselordnung.

**Übernimmt** von [slice-v2-paging](../in-progress/slice-v2-paging.md) den gelesenen Modus, das Token- und Folgequery-Gerüst, die wirksame Seitengröße und die Abweisung der unbedienten Modi; von [slice-v2-paging-modi](slice-v2-paging-modi.md) den Cursor-Lieferwert aus `SPEC-177` Nr. 5/7. Die gemeinsame Satzwahl und die Fänger für Offset/Cursor gehen an den nachfolgenden Snapshot-Slice.

Mit dieser Lieferung bedient der Mock Cursor zusätzlich zu Offset. Snapshot bleibt nach `SPEC-177` Nr. 4 a abgewiesen, auch bei syntaktisch lesbarem Folgetoken. Die Zustandswege bleiben unverändert. F1 (Owner, 2026-12-22): ein benötigtes Cursor-Folgetoken oberhalb von 16384 ASCII-Bytes ist `ODR-E6006`, Ursache `option`, Ort des Paging-Segments, vor dem Schreiber; eine letzte Seite ohne Token bleibt nutzbar.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- `paging=snapshot`, gehaltene Folgen, Zufallskennung, prozesslokale Koordination und Verfall übernimmt [slice-v2-paging-modi](slice-v2-paging-modi.md) als vollständigen Lieferwert. Die Workspace-Verwaltung bleibt beim vorhandenen Vertrag.
- Fehlende/doppelte/fremde Folgeseite und falscher Paging-Kopf gehören zu [slice-v2-fehlerinjektion](slice-v2-fehlerinjektion.md).
- Zeitfenster und unbekannte Namen ohne Dollarzeichen folgen in B3; der Reader behält deren vorläufigen Umfang.
- Öffentliche V2-Schreibwege folgen in B4; Zustandsänderungen für den Cursor-Fänger erfolgen am vorhandenen Dienst-Fake. V4, Record, Replay und Import behalten den vorhandenen Vertrag.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst — die
Gate-Läufe und die fünf Closure-Pflichten darunter zählen nicht mit.

- [ ] Cursor mit Schlüsselposition, Zählung, Tokenbudget, Kopf und den Fehlern nach `SPEC-177` Nr. 5/7 bis 9 am Binary einschließlich Boundary d; Snapshot bleibt in der Zwischenstufe abgewiesen.
- [ ] Typisierte Ordnung und Veränderung des Bestands vor/an/hinter der Position sowie Rang und Aufrufstellen sind nach §3/6 gefangen. Offset und V4/Record/Replay bleiben wirksam.
- [ ] Handbuch nennt den gelieferten Umfang, die Fortsetzung nach Schlüssel und die Folge eines überlangen benötigten Tokens.
- [ ] `make gates` grün.
- [ ] Review durchgeführt, Report unter `docs/reviews/` liegt vor (`.harness/skills/reviewer.md`), unabhängige Verifikation.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register (`../observations/`) fortgeschrieben oder kein Befund in §7 vermerkt.
- [ ] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [ ] Die drei Paarungen (Anker · Folge-Slice · Register) werden bei der nächsten Welle-Closure geprüft.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/hexagon/model/abfrage_ordnung.go`, typisierte Schlüsselposition | update / neu | bestehende Schlüsselordnung für Fortsetzung nutzen |
| `src/hexagon/services/mock/blaettern.go`, `lesen.go` und eigene Cursor-Fänger | update / neu | Position, Token, Grenzen und Count |
| Satzwahl- und Binary-Fänger | update | wirksame Seitengröße je V2-Dienst und enger Zwischenstand |
| V2-Rundlauf und Handbuch | update | Happy/Boundary/Negative d, Betriebsfolge |

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| C1 | Mock mit wirksamer Seitengröße bedient Cursor und Offset; Snapshot bleibt bis zum Nachfolger abgewiesen. | Gemischter Prozess V2/V4, alle Ressourcen, GET/HEAD und andere Methode; Cursor und syntaktisch lesbares Snapshot-Token, Fehler vor Token/Coverage/Entities, kein späterer Port; §6. | Snapshot zu früh aktivieren, Cursor weiter abweisen, Seitengrößenwirksamkeit ignorieren. | andere |
| C2 | Cursor ordnet nach den typisierten Schlüsselwerten in Modellreihenfolge und setzt strikt hinter der Position fort (SPEC-177 Nr. 5, SPEC-191 Nr. 3 d/e). | Alle unterstützten Schlüsselarten, Einzel-/Verbundschlüssel, Abweichung und Gleichheit an jeder Schlüsselposition; Projektion ohne Schlüssel; unabhängiges Vergleichsorakel. | Schlüsseltext statt Werte vergleichen, Feldreihenfolge ändern, Gleichheit zulassen. | andere |
| C3 | Zwischen Seiten wird der Bestand neu gelesen; neuer Treffer vor/an/hinter der Position und Löschen der Positionsentity wirken nach Nr. 5. | Direkter Dienst-Fake verändert Bestand zwischen Seiten. Achsen vorher/an/danach, Filtertreffer ja/nein, Position gelöscht/erhalten; kein Tokenzustand. | Offset-Zahl verwenden oder Position erneut im Bestand suchen. | andere |
| C4 | Seite umfasst höchstens G Treffer; Ende und exakte volle Seite ohne Folgeverweis. | G 1 und 1000, wirksame Vorgabe/Override, W 0, G-1, G, G+1, mehrere Seiten, leere Restseite und vollständige unveränderte Folge. | Folgeverweis bei voller letzter Seite, Seitenlänge ändern oder Treffer übergehen. | andere |
| C5 | __count ist die Zahl aller aktuellen Filtertreffer vor Positionsschnitt. | allpages/none/fehlend, Filter ja/nein, neue und entfernte Treffer vor/hinter Position, Folge- und Einzelseite. | Nur restliche Positionen zählen oder eingefrorenen Count benutzen. | andere |
| C6 | Token trägt die Cursor-Position und ist für gleiche Angaben gleich; Nr. 7 a/b. | Wiederholung mit identischen und je Dienst/Query/Modus/Positionsabweichung; Einzel-/Verbundschlüssel, Wertfamilien und Projektion; kein Zufall. | Position aus Projektion bilden, Zähler/Zufall einführen oder ein Feld weglassen. | andere |
| C7 | Tokenannahme bindet Ursprung, Dienst, Modus und Fingerabdruck der tokenfreien Abfrage; Nr. 7 c. | Ursache × Modus × Dienst × Query-Segmentänderung, Reihenfolge, leere Segmente, kodierter Tokenname; gültige Kontrolle, kein Coverage-/Entity-Port bei Fehler. | Je Bindung auslassen, Typ oder Positionsform ungeprüft verwenden. | andere |
| C8 | Benötigtes Folgetoken höchstens 16384 ASCII-Bytes; darüber E6006/option am Paging-Segment vor Schreiber (F1, SPEC-177 Nr. 5). | Ausgabelängen 16383/16384/16386 (16385 ist ungepaddete Base64url-Ausgabe unmöglich); Eingabe 16385: Parser zu_lang. Einzel-/Verbundschlüssel, Position überlang bei weiterer/letzter Seite sowie überlanger Nicht-Grenzschlüssel, Projektion ohne Key, erste und folgende Seite je GET/HEAD. Fehler kein Link/Kopf und kein Schreiber; vorherige Fehler je Rangpaar. | Grenze verschieben, auf Nicht-Grenzschlüssel oder letzte Seite anwenden, Schreiber vor Abweisung rufen. | andere |
| C9 | Absoluter Folge-Link bewahrt alle übrigen Query-Segmente bytegleich; Nr. 2. | Alle Segmentpositionen, leere Segmente, Prozentform, Filter, Größe, Modus, Query-Budget; vorhandenen Offset-Fänger je Modus nachführen. | Token falsch entfernen, übrige Segmente normalisieren, Host oder relativen Link verwenden. | andere |
| C10 | Genau ein X-SF-Paging-Kopf je erfolgreiche Collection und Modus, die weiteren Ressourcen und Fehler ohne Kopf; Nr. 8/9. | Ressource × GET/HEAD × Modus × erste/folgende/leere/Fehlerseite; Anzahl ignoriert paging/size, Token-Abweisung und Einzel-/Metadaten-Rang. | Kopf weglassen/verdoppeln, unzulässigen Ressourcenkopf setzen. | andere |
| C11 | Leser-Rang und Verträglichkeit gelten vor der Ausführung; Nr. 1 e, 4 a, 9; SPEC-173 Nr. 6. | Alle Paarverstöße/Optionspaare, Textreihenfolgen, Moduswerte, Tokenformen, Workspace-Header, URL-/Methoden-/Modell-/Setfehler. | Je Vorrang vertauschen, abgewiesenes Optionspaar akzeptieren. | andere |
| C12 | Aufrufstellen und Kontext bleiben nach SPEC-195/196 geordnet; keine neuen Verwaltungszustände. | Alle erreichbaren Portstellen × Fehlerklassen/ctx und Nicht-Aufruf, direkte Konfig/Satzwahl, V4/Record/Replay/Import-Regression. | ctx oder Fehlergegenstand ändern, nach Fehler fortsetzen oder Workspace-Verwaltung berühren. | andere |

## 4. Trigger

**Start** (`next` → `in-progress`): [slice-v2-paging](../in-progress/slice-v2-paging.md) und [slice-v2-datetimeoffset](../in-progress/slice-v2-datetimeoffset.md) liegen auf `main` in `done/`. Der Vertrag zur Cursor-Zwischenstufe und F1 einschließlich Raster liegen auf `main`. Der Planner bestätigt die Pfade und setzt die vollständige Marke vor Code. B2 folgt in der [Roadmap](../in-progress/roadmap.md) vor B3.

~~~groessenmarke
pfad: src/hexagon/model/abfrage_ordnung.go
pfad: src/hexagon/model/abfrage_ordnung_test.go
pfad: src/hexagon/model/abfrage.go
pfad: src/hexagon/model/paging_cursor.go
pfad: src/hexagon/model/paging_cursor_test.go
pfad: src/hexagon/services/mock/blaettern.go
pfad: src/hexagon/services/mock/lesen.go
pfad: src/hexagon/services/mock/mock.go
pfad: src/hexagon/services/mock/blaettern_test.go
pfad: src/hexagon/services/mock/paging_cursor_test.go
pfad: src/bootstrap/version.go
pfad: src/bootstrap/version_wahl_test.go
pfad: src/bootstrap/v2_ursache_test.go
pfad: tests/integration/v2_rundlauf_test.go
pfad: tests/e2e/stufe_v2_paging_test.go
pfad: tests/e2e/stufe_v2_paging_cursor_test.go
produktcode: 260
fakes: 0
~~~

Die Größenmarke misst die Summe der Einfügungen und Löschungen aus `git diff --numstat <Basis>..<letzter Commit des Slice>` über die Blockpfade, Tests eingeschlossen. Vorläufige Rechnung nach `SPEC-128` Nr. 1: 12 Zeilen andere, 0 nebenläufig, 260 Produktcodezeilen und keine neuen Fakes, Schätzung 1220, vorläufige Marke 1700. Der Planner rechnet auf der tatsächlichen Startbasis neu. Die bestehende Schlüsselordnung, Query-Segmentverarbeitung und Offset-Tests werden wiederverwendet.

**Rückführungen:** `in-progress` → `next` bei Schnittfrage nach `SPEC-128` Nr. 1 auf dem tatsächlichen Startstand; `in-progress` → `open` bei einer Randform ohne Vertragsort.

## 5. Closure-Trigger

DoD vollständig. `make gates` grün. Unabhängiger Review und Verifikation ohne offene HIGH- und MEDIUM-Befunde. Die Closure-Notiz steht in §7.

## 6. Risiken und offene Punkte

- **F1, Cursor-Tokenbudget** — **Ausgang:** entschieden (Owner, 2026-12-22). Bei erforderlicher Folgeseite und Folgetoken oberhalb von 16384 ASCII-Bytes `ODR-E6006`, Ursache `option`, Ort des Paging-Segments vor dem Schreiber; eine letzte Seite ohne Token bleibt nutzbar (`SPEC-177` Nr. 5). Eingabebudget nach Nr. 1 a und `SPEC-173` Nr. 12 bleibt. C8 führt die tatsächlichen Ausgabelängen 16383, 16384, 16386 sowie den Eingabefall 16385. Die Vertragsergänzung liegt vor dem Start auf `main`.
- **Cursor-Zwischenstufe** — **Ausgang:** entschieden (Architect; SPEC-177 Nr. 4 a): Cursor zusätzlich zu Offset, Snapshot weiter 501 an der vorgesehenen Abweisungsstelle. Die Snapshot-Koordination/ID-Ports kommen erst im Nachfolger. Integration des Zwischenvertrags ist Startbedingung.

| Operation | Fehlend/leer | Fremd/unbekannt/ungültig | Abbruch/Fehler | Wiederholung | Fänger |
|---|---|---|---|---|---|
| URL lesen | paging fehlt: offset; leer: wert, Token leer: wert (SPEC-177 Nr. 1) | Modus/Tokenwerte und alle Optionspaare nach Nr. 1 e, SPEC-173 Nr. 6/11/12 | ParseURL ohne ctx (SPEC-160 Nr. 1), früherer Form-/URL-Fehler | gleiche URL, gleiches Resultat (SPEC-160 Nr. 3) | C1, C7, C11 |
| Cursor-Seite erste/folgende | ohne Token erste Seite; W leer oder bis G ohne Link (SPEC-177 Nr. 5) | falsche Bindung/Position/Abfrage Nr. 7 c, Tokenbudget Nr. 5 wie F1 | Port-/Kontextfehler SPEC-195 Nr. 2/3/11, keine Seite | bei gleicher Eingabe gleiche Seite/Token Nr. 5/7 b; aktueller Bestand je Aufruf | C2–C9, C12 |
| Ressource, Methode und andere Modi | keine Option gilt alter Umfang (Nr. 4, 9) | Einzel/Anzahl/Metadaten Nr. 9; Snapshot-Zwischenstufe Nr. 4 a | Vorstufen nach SPEC-195 Nr. 3, Fehler ohne Kopf Nr. 8 | GET/HEAD je Ressource, gleiche Anfrage gleicher Bestand | C1, C10–C12 |
| Konfig/Build | bisherige Nullwerte, Satzfähigkeit nach SPEC-139 Nr. 11/175 Nr. 3 | V4/andere Modi unverändert; ungültige vorherige Konfig SPEC-195 Nr. 1 | New ohne Port, Root-Fehler nach SPEC-139 Nr. 2 | getrennte Builds, kein Cursor-Zustand (Nr. 5/7 b) | C1, C6, C12 |

| Konkurrierende Verstöße oder Modi | Ort | Fänger |
|---|---|---|
| Route / Workspace-Header / URL / Methode / Lookup / Modell / Set / nicht bedienter Snapshot / Token / Coverage / Entity / Filter / Ordnung / F1 | SPEC-195 Nr. 3, SPEC-196 Nr. 2, SPEC-177 Nr. 4 a/5/7/9; jeden früheren gegen jeden späteren Verstoß, gleiche Option doppelt und Paar in beiden Textfolgen | C1, C7, C8, C11, C12 |
| Cursor × orderby/top/skip beziehungsweise Snapshot × top/skip | SPEC-177 Nr. 1 e, alle Paare und Textpositionen | C11 |
| Modus × Query-Form × Token-Position × Antwortart | SPEC-177 Nr. 2, 4/5/7–9 | C2–C10 |

- Betriebsfolge im Handbuch — **Ausgang:** offen bis Rundlauf.

## 7. Closure-Notiz

*Wird bei der Closure gefüllt.*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** Berührt ist der Default `*` aus `harness/conventions.md`: GF.

**Vorgelagert — offene Beobachtungen sichten:** Der Planner sichtet erneut beim Start. Auf b693a206 relevant: BEO-REPO/menge-ohne-ihre-positionen (36), allaussage-an-jeder-stelle-mit-faenger-an-erster-und-zweiter-stelle (11), probe-am-binary-ohne-erreichbaren-weg (1), folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch (9), schnitt-laesst-keinen-gruenen-stand-zwischen-den-slices (1).

Alle berührten Sub-Areas GF.
