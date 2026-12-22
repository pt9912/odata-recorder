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

**Berührte Spec-Stellen:** `SPEC-177` Nr. 1 e, 2, 4 a, 5, 7 bis 9 · `SPEC-191` Nr. 3 d/e · `SPEC-195` Nr. 1, 3, 11/12 · `SPEC-196` Nr. 2, 5, 10 · `SPEC-139` Nr. 11 · `SPEC-175` Nr. 3/8 · `SPEC-173` Nr. 11/12 · `SPEC-198` Nr. 5 · `SPEC-126` Nr. 10/11 · `SPEC-166` Nr. 3 e und 7 · `SPEC-190` Nr. 2/5 · `SPEC-193` Nr. 1.
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie
(Baseline-Regelwerk `grundlagen-referenz-richtung.md`
§Referenz-Richtung (SDP), `grundlagen-source-precedence.md` §ID-Schema als Klammer).

**Verantwortlich:** pt9912 (Zweig slice-v2-paging-cursor)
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

**Übernimmt** von [slice-v2-paging](../done/slice-v2-paging.md) den gelesenen Modus, das Token- und Folgequery-Gerüst, die wirksame Seitengröße und die Abweisung der unbedienten Modi; von [slice-v2-paging-modi](../open/slice-v2-paging-modi.md) den Cursor-Lieferwert aus `SPEC-177` Nr. 5/7. Die gemeinsame Satzwahl und die Fänger für Offset/Cursor gehen an den nachfolgenden [Snapshot-Slice](../open/slice-v2-paging-modi.md), der diese Sendung in §1 und DoD annimmt. `SPEC-195` Nr. 12 gilt für aktive Cursor-Aufrufe neben Offset: aufruflokale Werte, unveränderliche Konfiguration und Ports ohne Schreibwirkung; die vorhandenen Struktur-Fänger und der Parallelfänger werden auf die neuen ausgeführten Wege nachgezogen.

Mit dieser Lieferung bedient der Mock Cursor zusätzlich zu Offset, allein an der bereits gelieferten Blätterfähigkeit `Dienst.PageSize` und `WithBlaettern()` nach `SPEC-195` Nr. 1 und `SPEC-177` Nr. 4 a. Snapshot bleibt dort bis zum Nachfolger abgewiesen, auch bei syntaktisch lesbarem Folgetoken. Beide zustandslosen Modi prüfen Form, Prüfsumme, Dienst-/Query-/Modusbindung und gültige Position nach Nr. 7 c; der Cursor prüft die tatsächliche typisierte Key-Position nach Nr. 5/7. Die Prüfung benötigt keine frühere Token-Ausgabe, keine vorhandene Positions-Entity und keinen neuen Zustand oder Port. Die zustandslosen Tokens sind undurchsichtige Folgeverweise ohne Authentizitätszusage nach Nr. 7 und *Ungeprüft* (a). Das Handbuch benennt die zustandslose Tokenprüfung, die schlüssellose Prüfsumme und beide Nachweisgrenzen. F1 (Owner, 2026-12-22): ein benötigtes Cursor-Folgetoken oberhalb von 16384 ASCII-Bytes ist `ODR-E6006`, Ursache `option`, Ort des Paging-Segments, vor dem Schreiber; eine letzte Seite ohne Token bleibt nutzbar.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- `paging=snapshot`, gehaltene Folgen, Zufallskennung, prozesslokale Koordination und Verfall übernimmt [slice-v2-paging-modi](../open/slice-v2-paging-modi.md) als vollständigen Lieferwert. Die Workspace-Verwaltung bleibt beim vorhandenen Vertrag.
- Fehlende/doppelte/fremde Folgeseite und falscher Paging-Kopf gehören zu [slice-v2-fehlerinjektion](../open/slice-v2-fehlerinjektion.md).
- Zeitfenster und unbekannte Namen ohne Dollarzeichen folgen in B3; der Reader behält deren vorläufigen Umfang.
- Öffentliche V2-Schreibwege folgen in B4; Zustandsänderungen für den Cursor-Fänger erfolgen am vorhandenen Dienst-Fake. V4, Record, Replay und Import behalten den vorhandenen Vertrag.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst — die
Gate-Läufe und die fünf Closure-Pflichten darunter zählen nicht mit.

- [ ] Cursor mit Schlüsselposition, Zählung, Tokenbudget, Kopf und den Fehlern nach `SPEC-177` Nr. 5/7 bis 9 am Binary einschließlich Boundary d; Snapshot bleibt in der Zwischenstufe abgewiesen.
- [ ] Typisierte Ordnung und Veränderung des Bestands vor/an/hinter der Position sowie Rang, Aufrufstellen und die nebenläufigen Cursor-/Offset-Aufrufe sind nach §3/6 gefangen. Offset und V4/Record/Replay bleiben wirksam; der reine lesende Tokenpfad hält keinen Zustand und ruft keine schreibenden Ports.
- [ ] Handbuch nennt den gelieferten Umfang, die Fortsetzung nach Schlüssel, die formale Tokenprüfung ohne Authentizitäts-/Ausgabenachweis und die Folge eines überlangen benötigten Tokens nach `SPEC-177` Nr. 5/7.
- [ ] `make gates` grün.
- [ ] Review durchgeführt, Report unter `docs/reviews/` liegt vor (`.harness/skills/reviewer.md`), unabhängige Verifikation.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register (`../observations/`) fortgeschrieben oder kein Befund in §7 vermerkt.
- [ ] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [ ] Die drei Paarungen (Anker · Folge-Slice · Register) werden bei der nächsten Welle-Closure geprüft.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/hexagon/model/abfrage_ordnung.go`, `abfrage.go` und deren bestehende Ordnungsprobe `abfrage_ordnung_test.go` | update | dieselbe Schlüssel-/letzte Textvergleichsordnung und die bestehende Filter-/Rang-/Select-Prüfung; notwendige Cursor-Position vor Projektion, Offset-/gewöhnliche Pipeline und Count erhalten (C2–C5, C8) |
| `src/hexagon/model/paging_cursor.go`, `paging_cursor_test.go` | neu | vollständige typisierte Modellposition, Art/Text je effektivem Key und letzte Textvergleichsstufe, Typ-/Wertebereichs- und kanonische Formprüfung nach Nr. 7 c, reiner Vergleich; keine Änderung allgemeiner Entity-Semantik (C2/C6–C8) |
| `src/hexagon/services/mock/blaettern.go`, `lesen.go`, `blaettern_test.go`, `paging_cursor_test.go` | update / neu | gemeinsame Seitengröße/rohe Linksegmente und unveränderte Offset-Tokenform; reine Cursor-Token-/Positionsdeutung vor Datenports und erforderliches F1-Budget vor Schreiber; Modus- und Kopfentscheidung, Count, aktuelle Seitensicht sowie vollständige Offset- und Cursor-Fänger (C1–C12) |
| `src/hexagon/services/mock/zustand_test.go`, `schreiben_weitere_test.go` | update | aktive Cursor-Zweige im vorhandenen `TestPagingGleichzeitig` führen und dessen Sollzähler/Kopfklassen nachziehen (C13); `TestKeineVergabe` hält den tatsächlichen reinen SHA-/Token-/Seiten-Aufrufgraph beider Modi ausschließlich vom lesenden Collection-Einstieg aus erreichbar (C6/C12). `TestPaketOhneZustand` und `TestMockerFelder` bleiben wirksam und unverändert. |
| `src/bootstrap/version_wahl_test.go`, `src/bootstrap/v2_ursache_test.go`, `tests/integration/v2_rundlauf_test.go` | update | vorhandene Satzwahl-/Rang-/V2-Root-Regressionsproben und echte Cursor-Zwischenstufe im Mock-Rundlauf. `version.go` bindet bereits `WithBlaettern()` und `wurzel.go` reicht `PageSize` weiter; kein Produktdelta an diesen Root-Pfaden oder `mock.go` vorgesehen. |
| `tests/e2e/stufe_v2_paging_test.go`, `tests/e2e/stufe_v2_paging_cursor_test.go` | update / neu | tatsächlicher Cursor-Binary-Lauf im vorhandenen `TestE2EMock`-Prozessrahmen mit erweitertem vorhandenen `pagingReferenz`/Fixture und gemeinsamer Record/Import/Mock-Phase; Offset- und Record-/Replay-/V4-Belege bleiben. Keine neue Testserver-Art. |
| `docs/user/benutzerhandbuch.md` | update | tatsächlicher Cursor-Stand, F1-Ausgabebudget, Fortsetzung hinter dem Schlüssel und formale Tokenprüfung mit Zustandslosigkeit, schlüsselloser Prüfsumme und beiden Nachweisgrenzen; Snapshot bleibt Folgelieferung. |

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| C1 | Mock mit wirksamer Seitengröße bedient Cursor und Offset; Snapshot bleibt bis zum Nachfolger abgewiesen. | Gemischter Prozess V2/V4, alle Ressourcen, GET/HEAD und andere Methode; Cursor und syntaktisch lesbares Snapshot-Token, Fehler vor Token/Coverage/Entities, kein späterer Port; §6. | Snapshot zu früh aktivieren, Cursor weiter abweisen, Seitengrößenwirksamkeit ignorieren. | andere |
| C2 | Cursor ordnet nach den typisierten Schlüsselwerten in Modellreihenfolge und setzt strikt hinter der Position fort (`SPEC-177` Nr. 5, `SPEC-191` Nr. 3 d/e). | Alle unterstützten Schlüsselarten, Einzel-/Verbundschlüssel, Abweichung und Gleichheit an jeder Schlüsselposition, geerbte Keys, leere Stringwerte, große und negative ganze und exakte Dezimalwerte, kanonische Guid-Byteordnung und Zeitpunkte mit verschiedenen konkreten Versätzen desselben Instants. Vergleich in beiden Richtungen, mehrere Schlüsselbestandteile und Projektion ohne Schlüssel; direkte Modellprobe bei gleichen typisierten Werten und unterschiedlichem Schlüsseltext sowie ohne Keys nach Nr. 3 e. Unabhängiges Vergleichsorakel, auch endliche Cursor-Fortsetzung. | Schlüsseltext statt Werte vergleichen, Feldreihenfolge ändern, Versatz zur Position addieren, Gleichheit zulassen oder letzte Textvergleichsstufe auslassen. | andere |
| C3 | Zwischen Seiten wird der Bestand neu gelesen; neuer Treffer vor/an/hinter der Position und Löschen der Positionsentity wirken nach Nr. 5. | Direkter Dienst-Fake verändert Bestand zwischen Seiten. Achsen vorher/an/danach, Filtertreffer ja/nein, Position gelöscht/erhalten; kein Tokenzustand. | Offset-Zahl verwenden oder Position erneut im Bestand suchen. | andere |
| C4 | Seite umfasst höchstens G Treffer; Ende und exakte volle Seite ohne Folgeverweis. | G 1 und 1000, wirksame Vorgabe/Override, W 0, G-1, G, G+1, mehrere Seiten, leere Restseite und vollständige unveränderte Folge. | Folgeverweis bei voller letzter Seite, Seitenlänge ändern oder Treffer übergehen. | andere |
| C5 | __count ist die Zahl aller aktuellen Filtertreffer vor Positionsschnitt. | allpages/none/fehlend, Filter ja/nein, neue und entfernte Treffer vor/hinter Position, Folge- und Einzelseite. | Nur restliche Positionen zählen oder eingefrorenen Count benutzen. | andere |
| C6 | Token trägt die vollständige typisierte Cursor-Vergleichsposition und ist für gleiche Angaben gleich; `SPEC-177` Nr. 5/7 a/b. | Wiederholung mit identischen und je Dienst/Query/Modus/Positionsabweichung; Einzel-/Verbundschlüssel, Wertfamilien, vollständiger Vergleichstext und Projektion. Zweiter frisch gebauter Dienst mit gleicher Satzfähigkeit, Kennung, Modell und Query nimmt gültiges vorheriges Token an; keine gehaltene Ausgabe, kein Zufall oder Uhr-Port. Regression der bereits gelieferten Offset-Tokenform mit bestehendem Orakel; unabhängige Prüfsummen-/Bindungsprobe und aktualisierter bestehender `TestKeineVergabe` begrenzen reine SHA-Berechnung und Verweise auf Token-/Seitenfunktionen beider Modi an den tatsächlichen lesenden Collection-Pfad (`SPEC-193` Nr. 1). | Position aus Projektion bilden, Zähler/Zufall/alten Ausgabenachweis einführen, ein Feld weglassen oder alte Offset-Form ändern; SHA-/Token-/Seiten-Aufruf oder Referenz in Schreibpfad bzw. außerhalb des lesenden Paging-Pfades einfügen. | andere |
| C7 | Tokenannahme prüft kanonische Form, Prüfsumme, Dienst, Modus, Fingerabdruck und modustaugliche Position nach `SPEC-177` Nr. 7 c. | Form-/Prüfsummen-/Bindungsfehler × Modus, Dienst und Query-Segmentänderung, Reihenfolge, leere Segmente, kodierter Tokenname, gültige und nichtkanonische Base64url-Form. Cursor-Position × tatsächlicher Set-Key: je unterstützte Wertart konkrete kanonische Grenze und ungültiger Nachbar (`Int32`/`Int64` Bereich und ganzzahlig, `Decimal` 1024/1025, Kalendertag/UTC-Form, Guid, UTF-8, leere String-Key-Property, U+0000, String mit Markertext vs. Art redigiert), null/fehlend/zusätzlich/falsche Art einschließlich anderer numerischer Art je Komponentenposition, unbrauchbarer Vergleichstext, unlesbare zusätzliche Form. Gültige Kontrolle bei abweichendem Workspace/Set mit passender Key-Form, abweichender Key-Form sowie Positions-Entity nicht mehr im Bestand; keine Prüfung früherer Ausgabe. Kein Coverage-/Entity-Port bei Tokenverstoß. | Je Bindung oder kanonische Form/Prüfsumme auslassen, Typ oder Positionsform ungeprüft verwenden, vorhandene Positions-Entity oder Ausgabenachweis verlangen, unbekannten Wert als leer nehmen. | andere |
| C8 | Benötigtes Folgetoken höchstens 16384 ASCII-Bytes; darüber E6006/option am Paging-Segment vor Schreiber (F1, SPEC-177 Nr. 5). | Ausgabelängen 16383/16384/16386 (16385 ist ungepaddete Base64url-Ausgabe unmöglich); Eingabe 16385: Parser zu_lang. Einzel-/Verbundschlüssel, Position überlang bei weiterer/letzter Seite sowie überlanger Nicht-Grenzschlüssel, Projektion ohne Key, erste und folgende Seite je GET/HEAD. Fehler kein Link/Kopf und kein Schreiber; vorherige Fehler je Rangpaar, einschließlich eines entgegen dem Bestands-/Key-Vertrag nicht darstellbaren benötigten Positionswerts nach Nr. 7 c (E9001 vor Ausgabegrenze). | Grenze verschieben, auf Nicht-Grenzschlüssel oder letzte Seite anwenden, Schreiber vor Abweisung rufen oder Programmfehler als F1/Tokenfehler abbilden. | andere |
| C9 | Absoluter Folge-Link bewahrt alle übrigen Query-Segmente bytegleich; Nr. 2. | Alle Segmentpositionen, leere Segmente, Prozentform, Filter, Größe, Modus, Query-Budget; vorhandenen Offset-Fänger je Modus nachführen. | Token falsch entfernen, übrige Segmente normalisieren, Host oder relativen Link verwenden. | andere |
| C10 | Genau ein X-SF-Paging-Kopf je erfolgreiche Collection und Modus, die weiteren Ressourcen und Fehler ohne Kopf; Nr. 8/9. | Ressource × GET/HEAD × Modus × erste/folgende/leere/Fehlerseite; Anzahl ignoriert paging/size, Token-Abweisung und Einzel-/Metadaten-Rang. | Kopf weglassen/verdoppeln, unzulässigen Ressourcenkopf setzen. | andere |
| C11 | Leser-Rang und Verträglichkeit gelten vor der Ausführung; Nr. 1 e, 4 a, 9; SPEC-173 Nr. 6. | Alle Paarverstöße/Optionspaare, Textreihenfolgen, Moduswerte, Tokenformen, Workspace-Header, URL-/Methoden-/Modell-/Setfehler. | Je Vorrang vertauschen, abgewiesenes Optionspaar akzeptieren. | andere |
| C12 | Aufrufstellen und Kontext bleiben nach `SPEC-195`/`SPEC-196` geordnet; beide Modi verwenden die vorhandene Blätterfähigkeit ohne zusätzliche Konfig-/Zustandsbindung. | Alle erreichbaren Portstellen × Fehlerklassen/ctx und Nicht-Aufruf, direktes `New` mit PageSize 0/1/1000 und negativen/größeren Randwerten, vorhandene Satzwahl je Version und Modus, getrennte Builds und V4/Record/Replay/Import-Regression. Kein Aufruf eines Paging-ID-/Koordinationsports oder einer Uhr im Cursor. Vorhandenes Port-Protokoll führt Argumente, Gegenstände und Zähler aller Operationen je erreichbarer Stelle, auch nie erlaubte schreibende Operationen. Die bestehenden `TestKeineVergabe`, `TestPaketOhneZustand` und `TestMockerFelder` fangen den reinen Leseweg und die unveränderte Konfig-Feldmenge. | ctx oder Fehlergegenstand ändern, nach Fehler fortsetzen, vor Modus-/Tokenentscheidung weitere Ports rufen, PageSize 0 aktivieren oder zusätzliche Cursor-Konfig voraussetzen. | andere |
| C13 | Gleichzeitige aktive Cursor- und Offset-Aufrufe am selben Mocker halten allein aufruflokale Seiten-/Positionswerte; keine Änderung der Konfiguration, keine eigene Sperre oder Zustand, keine schreibende Portoperation; `SPEC-195` Nr. 12, `SPEC-177` Nr. 4 a/5 und `SPEC-193` Nr. 1. | Bestehendes `TestPagingGleichzeitig` um aktive Cursor-Erst-/Mittel-/End-/leere Restseite, syntaktisch lesbaren ungültigen Cursor-Token, überlanges benötigtes Token und abgewiesenen Snapshot ergänzen; GET und HEAD, gemischte parallele Cursor-/Offset- und Fehleraufrufe je gemeinsamer Mocker-Instanz, sequenzielles unabhängiges Soll je Aufruf. Port-Protokoll per ctx-Identität: Antwortstatus/-Kopf/-Bytes, Collection-Schreiberargumente, `Coverage`/`Entities`/Schreiber und alle schreibenden Operationen (erwartet 0), auch bei Token- und F1-Fehler. Bestehende Struktur-Fänger für fehlenden Zustand/Sperre und keine Vergabe bleiben wirksam. Race-Mutation je eigener `-race -count=1`-Testprozess mit Last, in jedem Prozess rot; bei geordnetem Zugriff Wirkungs-Fänger `-count=20` mit pro Aufruf gezählter falscher Wirkung. Gültige Nullproben und tatsächliche Zahl der gestarteten Aufrufe je Klasse im Handoff dokumentieren. | Im aktiven Cursor-Pfad auf gemeinsam gehaltenen Positions-/Größenwert schreiben, Modus/Position aus anderem Aufruf verwenden oder nach Token-Fehler bzw. Cursor-Folgeseite eine zusätzliche Port-/Schreiboperation ausführen. | nebenläufig |

**Wiederverwendung:** Das bereits gelieferte `WithBlaettern()` liest alle drei Moduswerte, die Set-/Query- und bisherige Offset-Tokenbindung sind im bestehenden Leser und in `blaettern.go` vorhanden. Die kanonische Modellordnung (`ordne`, `OrdneWerte`, Textvergleich für Guid und letzte Schlüsseltextstufe) bleibt die Vergleichsgrundlage; die strikt typisierte vollständige Position braucht über die allgemeine Vergleichsklassenprüfung hinaus die in `SPEC-177` Nr. 7 c benannten Wertebereiche und exakten Arten. Die bestehenden Modell-, Dienst-, Port- und Prozess-Fakes werden erweitert bzw. wiederverwendet; `pagingReferenz`/`pagingStart`/`pagingKette` liefern den vorhandenen Binärrahmen. Die bereits in Offset erweiterten Struktur-/Orts-/Ressourcen- und Race-Fänger werden bei den nun gültigen Cursor-Formen nachgezogen und behalten ihre ursprünglichen Offset-Belege.

## 4. Trigger

**Start** (`next` → `in-progress`): Der [Wellentrigger](../welle-odata-v2-iam.md#2-trigger-welle-startet) ist auf der Basis `e00a3ee4984adf7917cd91d5a1ea42db1b942009` erfüllt; `welle-odata-v2` und `slice-metadata-xml-typen` liegen in `done/`. [slice-v2-paging](../done/slice-v2-paging.md) und [slice-v2-datetimeoffset](../done/slice-v2-datetimeoffset.md) liegen auf `main` ebenfalls in `done/`. Der Vertrag zur Cursor-Zwischenstufe einschließlich F1 und präzisierter kanonischer vollständiger Positionsdarstellung, Raster und die angenommene Snapshot-Sendung liegen auf `main`. Der Planner bestätigt heute (2026-12-22) diese Startbedingungen und setzt Basis/Pfade/Marke vor Code. B2 folgt in der [Roadmap](../in-progress/roadmap.md) vor B3.

~~~groessenmarke
basis: e00a3ee4984adf7917cd91d5a1ea42db1b942009
pfad: src/hexagon/model/abfrage_ordnung.go
pfad: src/hexagon/model/abfrage_ordnung_test.go
pfad: src/hexagon/model/abfrage.go
pfad: src/hexagon/model/paging_cursor.go
pfad: src/hexagon/model/paging_cursor_test.go
pfad: src/hexagon/services/mock/blaettern.go
pfad: src/hexagon/services/mock/lesen.go
pfad: src/hexagon/services/mock/blaettern_test.go
pfad: src/hexagon/services/mock/paging_cursor_test.go
pfad: src/hexagon/services/mock/zustand_test.go
pfad: src/hexagon/services/mock/schreiben_weitere_test.go
pfad: src/bootstrap/version_wahl_test.go
pfad: src/bootstrap/v2_ursache_test.go
pfad: tests/integration/v2_rundlauf_test.go
pfad: tests/e2e/stufe_v2_paging_test.go
pfad: tests/e2e/stufe_v2_paging_cursor_test.go
produktcode: 340
fakes: 0
schaetzung: 1385
marke: 1900
~~~

**Größenmarke** (Planner, 2026-12-22, `SPEC-128` Nr. 1). Die Metrik ist die Summe der Einfügungen und Löschungen aus `git diff --numstat <Basis>..<letzter Commit des Slice>` über die Blockpfade, Tests eingeschlossen. Zwölf Zeilen `andere`, eine Zeile `nebenläufig` (C13), keine neuen Fakes/Testserver und 340 erwartete Produktcode-Zeilen ergeben Schätzung 1385, Marke 1900, unter der Schnittgrenze. Gegenüber der vorläufigen Schätzung 1220/Marke 1700 berücksichtigt der tatsächliche Start die unabhängige Nebenläufigkeitsklasse C13 und den präzisierten Typ-/Wertebereichs-/Kanonizitätsvertrag aus `e00a3ee4`: 60 erwartete Zeilen für gemeinsame Ordnung und Auswertung, 125 für vollständige Modellposition und Typprüfung, 125 für Tokenpfad und Seitenschnitt, 30 für Einhängung im Lesedienst. Die bestehenden Fakes, Schlüsselordnung, Query-Segmentverarbeitung, Offset-Tests und Binary-Rahmen werden wiederverwendet. `TestPagingGleichzeitig` und `TestKeineVergabe` liegen als konkrete notwendige gemeinsame Fänger im Block; No-state-/Feldformat-Tests behalten ihre bestehenden Pfade. Kein zusätzlicher Root-/Mock-Konfig-Produktpfad geplant.

**Kollisionen:** Der aktive `slice-v2-linkseiten-codec` auf dieser Basis hat 14 einzelne Messpfade; keiner überschneidet sich mit den 16 Cursor-Messpfaden. Der spätere `slice-v2-linknachweis-baseline` führt `src/bootstrap/version.go`: dort bindet Cursor bereits die vorhandene `URL`-Fähigkeit `WithBlaettern()` und den Satz mit `PageSize` ohne Produktänderung; W9 ergänzt gegebenenfalls das getrennte Feld `Linkseiten` desselben V2-Satzes. Die Cursor-Root-Regressionsproben `version_wahl_test.go`, `v2_ursache_test.go` und `v2_rundlauf_test.go` sind andere Pfade. Beide Mechanismen sind unabhängig; der spätere W9-Start prüft nach seiner Geber-Closure auf tatsächlicher Basis beide geänderten Felder/Pfade, bei Konkurrenz hat Cursor Bedarfsvorrang. `slice-v2-paging-modi` und B3 teilen die Paging-/Auswertungspfade und starten nach dem vorgesehenen gemeinsamen Lieferwert. Die gemeinsamen Offset-/DateTimeOffset-Pfade liegen bereits auf der Basis; fremde Zeilen werden bei Handoff nach `SPEC-128` Nr. 4 g ausgewiesen.

**Rückführungen:** `in-progress` → `next` bei Schnittfrage nach `SPEC-128` Nr. 1 auf dem tatsächlichen Startstand; `in-progress` → `open` bei einer Randform ohne Vertragsort.

## 5. Closure-Trigger

DoD vollständig. `make gates` grün. Unabhängiger Review und Verifikation ohne offene HIGH- und MEDIUM-Befunde. Die Closure-Notiz steht in §7.

## 6. Risiken und offene Punkte

- **F1, Cursor-Tokenbudget** — **Ausgang:** entschieden (Owner, 2026-12-22). Bei erforderlicher Folgeseite und Folgetoken oberhalb von 16384 ASCII-Bytes `ODR-E6006`, Ursache `option`, Ort des Paging-Segments vor dem Schreiber; eine letzte Seite ohne Token bleibt nutzbar (`SPEC-177` Nr. 5). Eingabebudget nach Nr. 1 a und `SPEC-173` Nr. 12 bleibt. C8 führt die tatsächlichen Ausgabelängen 16383, 16384, 16386 sowie den Eingabefall 16385. Die Vertragsergänzung liegt vor dem Start auf `main`.
- **Cursor-Zwischenstufe** — **Ausgang:** entschieden (Architect; `SPEC-177` Nr. 4 a, `SPEC-195` Nr. 1): Cursor zusätzlich zu Offset an derselben vorhandenen Blätterfähigkeit, Snapshot weiter 501 an der vorgesehenen Abweisungsstelle. Die Snapshot-Koordination/ID-Ports kommen erst im Nachfolger. Integration des Zwischenvertrags ist Startbedingung.
- **Tokenform und Herkunft** — **Ausgang:** technisch entschieden (`SPEC-177` Nr. 5/7 c und *Ungeprüft* (a)). Die reine Prüfsumme und kanonische Darstellung tragen die Integritäts-/Bindungsprüfung, es gibt keinen früheren Ausgabenachweis. Die Offset-Ausgabeform bleibt; bei Cursor wird die Position mit §3 C2/C6/C7 bis zum letzten Gleichstandskriterium nach `SPEC-191` Nr. 3 d/e typisiert geprüft. Absichtlich neu gebildete gültige kanonische Tokens bilden die unbeschränkte ungefangene Authentizitätsklasse nach Nr. 7/*Ungeprüft* (a), Folge: ein passender Positionswert kann übernommen werden, ohne dass der Mock dessen frühere Ausgabe beweisen kann. C6/C7 belegen die zugesagte formale Integrität, nicht einen Sicherheitsnachweis. Ein nicht darstellbarer benötigter Ergebnis-Positionswert ist nach Nr. 7 c E9001; die F1-Ausgabebudgetprüfung folgt erst danach (C8).
- **Nebenläufigkeit aktiver Cursor-Folgen** — **Ausgang:** offen, Implementer (§3 C13). `SPEC-195` Nr. 12 und `SPEC-177` Nr. 4 a/5 tragen die unveränderliche Konfiguration und den aufruflokalen Cursor. Der Offset-Fänger `TestPagingGleichzeitig` behandelt Cursor in der Basis noch als 501-Fall. Bei erfolgreicher Aktivierung Erst-, Mittel-, End-, leere Restseite und fehlerhafte Token-/Ausgabebudgetfälle neben Offset und abgewiesenem Snapshot tatsächlich parallel ausführen. Die Strukturprüfung `TestPaketOhneZustand`/`TestMockerFelder` bleibt wirksam; `TestKeineVergabe` aktualisiert die genaue Aufruf-/Referenzmenge des lesenden reinen Hashpfads beider Modi, der Schreibpfad bleibt nach `SPEC-193` Nr. 1 ohne Hash/Token. Kein neues Haltefenster einer Sperre: die Operation hat keinen gemeinsam gehaltenen Folge-Zustand und keinen kritischen Abschnitt. Fänger vergleichen pro Aufruf den isolierten Ergebnissollwert und dessen wirksame Portaufrufe; zeitgleich genutzte Position und Seite dürfen keine andere Anfrage beeinflussen. `AGENTS.md` §3.10 fordert Race- bzw. Wirkungsnachweise je Prozess, §3.15 vollständige Port-Achsen. Der Implementer trägt die Mutationsergebnisse und tatsächliche Hostlast in §3 ein.

| Operation | Fehlend/leer | Fremd/unbekannt/ungültig | Abbruch/Fehler | Wiederholung | Fänger |
|---|---|---|---|---|---|
| URL lesen | paging fehlt: offset; leer: wert, Token leer: wert (SPEC-177 Nr. 1) | Modus/Tokenwerte und alle Optionspaare nach Nr. 1 e, SPEC-173 Nr. 6/11/12 | ParseURL ohne ctx (SPEC-160 Nr. 1), früherer Form-/URL-Fehler | gleiche URL, gleiches Resultat (SPEC-160 Nr. 3) | C1, C7, C11 |
| Cursor-Seite erste/folgende | ohne Token erste Seite; W leer oder bis G ohne Link (`SPEC-177` Nr. 5); leere String-Key-Property ist ein Wert, Nr. 7 c | falsche Bindung/Position/Art/kanonische Form/Prüfsumme/Abfrage Nr. 7 c, Tokenbudget Nr. 5 wie F1 | Port-/Kontextfehler `SPEC-195` Nr. 2/3/11, nicht darstellbare nötige Ergebnisposition E9001 vor F1 Nr. 7 c; keine Seite | bei gleicher Eingabe gleiche Seite/Token, auch nach erneutem Build; keine frühere Ausgabe oder Entity an Position erforderlich, Nr. 5/7 b/c; aktueller Bestand je Aufruf | C2–C9, C12 |
| Ressource, Methode und andere Modi | keine Option gilt alter Umfang (Nr. 4, 9) | Einzel/Anzahl/Metadaten Nr. 9; Snapshot-Zwischenstufe Nr. 4 a | Vorstufen nach SPEC-195 Nr. 3, Fehler ohne Kopf Nr. 8 | GET/HEAD je Ressource, gleiche Anfrage gleicher Bestand | C1, C10–C12 |
| Konfig/Build | bisherige Nullwerte, PageSize 0 keine Blätterwirkung, 1..1000 gemeinsame Fähigkeit, `SPEC-195` Nr. 1, `SPEC-139` Nr. 11/`SPEC-175` Nr. 3 | V4/andere Modi unverändert; ungültige PageSize/andere vorherige Konfig `SPEC-195` Nr. 1 | New ohne Port, Root-Fehler nach `SPEC-139` Nr. 2 | getrennte Builds, kein Cursor-Zustand (Nr. 5/7 b/c) | C1, C6, C12 |
| Gleichzeitige Cursor-/Offset-Aufrufe, lesende Tokenpfade | erste Anfrage ohne Token, leere Restseite mit gültiger Position, PageSize 0 nach `SPEC-177` Nr. 4 a/5/7 | anderer Modus/Token und fremde Bindung nach Nr. 4 a/7 c, fehlerhafte Position oder erforderliches überlanges Token, Nr. 5/7 c | vor/nach tatsächlich erreichbaren Leseports und vor Schreiber nach Nr. 5/7 c, `SPEC-195` Nr. 3/11/12; keine schreibenden Ports nach Nr. 12 und `SPEC-193` Nr. 1 | parallele Anfragen auf derselben Instanz, unabhängig je Position, gleiche Antwort wie sequenzielles Soll bei gleichem Zustand; `SPEC-195` Nr. 12/`SPEC-177` Nr. 5 | C6/C7/C8/C12/C13 |

| Konkurrierende Verstöße oder Modi | Ort | Fänger |
|---|---|---|
| Route / Workspace-Header / URL / Methode / Lookup / Modell / Set / nicht bedienter Snapshot / Token / Coverage / Entity / Filter / Ordnung / nicht darstellbare benötigte Ergebnisposition / F1 | SPEC-195 Nr. 3, SPEC-196 Nr. 2, SPEC-177 Nr. 4 a/5/7/9; jeden früheren gegen jeden späteren Verstoß, gleiche Option doppelt und Paar in beiden Textfolgen | C1, C7, C8, C11, C12 |
| Cursor × orderby/top/skip beziehungsweise Snapshot × top/skip | SPEC-177 Nr. 1 e, alle Paare und Textpositionen | C11 |
| Modus × Query-Form × Token-Position × Antwortart | `SPEC-177` Nr. 2, 4/5/7–9 | C2–C10 |
| Kanonische Tokenform/Prüfsumme × Dienst/Modus/Query × Key-Form des aufgelösten Sets (auch andere Workspace-/Set-Identität bei tatsächlich passender Form), vorhandene/fehlende Positions-Entity und neuer Build | `SPEC-177` Nr. 5/7 c und *Ungeprüft* (a), formaler Verstoß E6005 vor Datenports, keine zusätzliche Herkunftsschranke | C3/C6/C7 |
| Vollständige Position × Typ/Form je Komponentenposition × identische/abweichende Schlüsselwerte, letzter Schlüsseltext, erhaltene Versätze × weitere/letzte/leere Seite | `SPEC-177` Nr. 5/7 c, `SPEC-191` Nr. 3 d/e; F1 erst für tatsächlich vollständig gebildetes Folgetoken | C2/C7/C8 |
| Cursor/Offset × erste/folgende/letzte/leere/Fehlerseite × GET/HEAD, gleichzeitig zugestellter unbedienter Snapshot | `SPEC-195` Nr. 12, `SPEC-177` Nr. 4 a/5/7–9 und `SPEC-193` Nr. 1; keine Sperrfenster oder zustandsübergreifende Wirkung, je Aufruf explizite Erfolg-/Fehler- und Portbelege | C13, C6/C12 für Struktur-/Hashpfad |

- Betriebsfolge im Handbuch — **Ausgang:** offen bis Rundlauf. §3/DoD nennt die Fortsetzung strikt hinter dem Schlüssel, Neu-Lesen, notwendiges Tokenbudget und die formale Integritätszusage ohne Ausgabenachweis aus `SPEC-177` Nr. 5/7. Der Offset-Abschnitt nennt die Zustandslosigkeit der Tokenprüfung, die schlüssellose Prüfsumme und die fehlenden Ausgaben- und Authentizitätsnachweise.

## 7. Closure-Notiz

*Wird bei der Closure gefüllt.*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** Berührt ist der Default `*` aus `harness/conventions.md`: GF.

**Vorgelagert — offene Beobachtungen sichten:** Planner am Start (2026-12-22), Basis `e00a3ee4`: `BEO-REPO/menge-ohne-ihre-positionen` (38), `BEO-REPO/allaussage-an-jeder-stelle-mit-faenger-an-erster-und-zweiter-stelle` (11), `BEO-REPO/probe-am-binary-ohne-erreichbaren-weg` (1), `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (9), `BEO-REPO/schnitt-laesst-keinen-gruenen-stand-zwischen-den-slices` (1), `BEO-REPO/zweig-ohne-lauf-unter-dem-detektor` (21), `BEO-REPO/fix-deckt-die-genannte-mutation-nicht-die-klasse` (92), `BEO-REPO/suite-ohne-generator-fuer-klassen-der-spezifikation` (9), `BEO-REPO/menge-im-plan-weicht-vom-orakel-des-tests-ab` (15), `BEO-REPO/zustand-des-arguments-als-dimension` (13), `BEO-REPO/bedingter-blockpfad-zaehlt-fremde-zeilen` (9). Die Offset-Closure belegt insbesondere Ort je Aufrufstelle/Segmentposition, Auswahlformen, tatsächlich laufende Paging-Zweige unter dem Detektor und Aussageabgleich zwischen §3/§6. C1–C13 und das Raster tragen diese Klassen für die aktive Cursor-Zwischenstufe; die Binary-/Handbuchgrenze und das vollständige spätere Snapshot-DoD bleiben auflösbar angenommen. Kein Registereintrag verlangt vor diesem Slice einen eigenen Slice.

Alle berührten Sub-Areas GF.
