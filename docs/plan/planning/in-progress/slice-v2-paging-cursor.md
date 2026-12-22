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

Mit dieser Lieferung bedient der Mock Cursor zusätzlich zu Offset, allein an der bereits gelieferten Blätterfähigkeit `Dienst.PageSize` und `WithBlaettern()` nach `SPEC-195` Nr. 1 und `SPEC-177` Nr. 4 a. Snapshot bleibt dort bis zum Nachfolger abgewiesen, auch bei syntaktisch lesbarem Folgetoken. Beide zustandslosen Modi prüfen Form, Prüfsumme, Dienst-/Query-/Modusbindung und gültige Position nach Nr. 7 c; der Cursor prüft die tatsächliche typisierte Key-Position nach Nr. 5/7. Die Prüfung benötigt keine frühere Token-Ausgabe, keine vorhandene Positions-Entity und keinen neuen Zustand oder Port. Die Position wird aus dem ungeprojizierten Grenzwert gewonnen und führt die vollständige typisierte Vergleichsposition in kanonischer Form. Die zustandslosen Tokens sind undurchsichtige Folgeverweise ohne Authentizitätszusage nach Nr. 7 und *Ungeprüft* (a). F1 (Owner, 2026-12-22): ein benötigtes Cursor-Folgetoken oberhalb von 16384 ASCII-Bytes ist `ODR-E6006`, Ursache `option`, Ort des Paging-Segments, vor dem Schreiber; eine letzte Seite ohne Token bleibt nutzbar. Das Handbuch benennt die zustandslose Tokenprüfung, die schlüssellose Prüfsumme und beide Nachweisgrenzen.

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
| C1 | Mock mit wirksamer Seitengröße bedient Cursor und Offset; Snapshot bleibt bis zum Nachfolger abgewiesen. | `TestCursorFenster`, `TestCursorSeitengroesse`, `TestOffsetWeitereModi`, `TestWahlPaging`, Binary-Cursor und Ressourcen-Rundlauf. Gemischter Prozess V2/V4, alle Ressourcen, GET/HEAD und andere Methode; Cursor und syntaktisch lesbares Snapshot-Token, Fehler vor Token/Coverage/Entities, kein späterer Port; §6. | Snapshot zu früh aktivieren, Cursor weiter abweisen, Seitengrößenwirksamkeit ignorieren. | andere |
| C2 | Cursor ordnet nach den typisierten Schlüsselwerten in Modellreihenfolge und setzt strikt hinter der Position fort (`SPEC-177` Nr. 5, `SPEC-191` Nr. 3 d/e). | `TestCursorOrdnung`, `TestCursorVerbundVorrang`, `TestSchluesselRest` mit Cursor, `TestCursorGeerbterKey` und `TestV2CursorRundlauf`. Die Zeitwertpaare führen zwei konkrete gültige Versätze zum gleichen Instant. Das Orakel gewinnt die Vergleichsposition in Key-Reihenfolge bei vier unabhängigen Formen der Modell- und Entity-Property-Reihenfolge, beide Wertfamilientabellen sind an die acht unterstützten EDM-Typen gebunden. Alle unterstützten Schlüsselarten, Einzel-/Verbundschlüssel, Abweichung und Gleichheit an jeder Schlüsselposition, geerbte Keys, leere Stringwerte, große und negative ganze und exakte Dezimalwerte, kanonische Guid-Byteordnung und Zeitpunkte mit verschiedenen konkreten Versätzen desselben Instants. Vergleich in beiden Richtungen, mehrere Schlüsselbestandteile und Projektion ohne Schlüssel; direkte Modellprobe bei gleichen typisierten Werten und unterschiedlichem Schlüsseltext sowie ohne Keys nach Nr. 3 e. Unabhängiges Vergleichsorakel, auch endliche Cursor-Fortsetzung. | Schlüsseltext statt Werte vergleichen, Feldreihenfolge ändern, Versatz zur Position addieren, Gleichheit zulassen oder letzte Textvergleichsstufe auslassen. | andere |
| C3 | Zwischen Seiten wird der Bestand neu gelesen; neuer Treffer vor/an/hinter der Position und Löschen der Positionsentity wirken nach Nr. 5. | `TestCursorBestandswechsel` (Bestandswechsel im vorhandenen Fake, je vor/an/hinter der Position fehlend/Filtertreffer/Nichttreffer × Filter an/aus × Count fehlt/allpages/none × GET/HEAD, Aufruf mit neuer Instanz). Direkter Dienst-Fake verändert Bestand zwischen Seiten. Achsen vorher/an/danach, Filtertreffer ja/nein, Position gelöscht/erhalten; kein Tokenzustand. | Offset-Zahl verwenden oder Position erneut im Bestand suchen. | andere |
| C4 | Seite umfasst höchstens G Treffer; Ende und exakte volle Seite ohne Folgeverweis. | `TestCursorFenster`, `TestCursorSeitengroesse`, `TestCursorBestandswechsel`. G 1 und 1000, wirksame Vorgabe/Override, W 0, G-1, G, G+1, mehrere Seiten, leere Restseite und vollständige unveränderte Folge. | Folgeverweis bei voller letzter Seite, Seitenlänge ändern oder Treffer übergehen. | andere |
| C5 | __count ist die Zahl aller aktuellen Filtertreffer vor Positionsschnitt. | `TestCursorFenster`, `TestCursorBestandswechsel`. allpages/none/fehlend, Filter ja/nein, neue und entfernte Treffer vor/hinter Position, Folge- und Einzelseite. | Nur restliche Positionen zählen oder eingefrorenen Count benutzen. | andere |
| C6 | Token trägt die vollständige typisierte Cursor-Vergleichsposition und ist für gleiche Angaben gleich; `SPEC-177` Nr. 5/7 a/b. | `TestCursorTokenBindung`, `TestCursorOrdnung`, `TestOffsetTokenPruefsumme`, `TestKeineVergabe` und Binary-Folgelauf. Wiederholung mit identischen und je Dienst/Query/Modus/Positionsabweichung; Einzel-/Verbundschlüssel, Wertfamilien, vollständiger Vergleichstext und Projektion. Zweiter frisch gebauter Dienst mit gleicher Satzfähigkeit, Kennung, Modell und Query nimmt gültiges vorheriges Token an; keine gehaltene Ausgabe, kein Zufall oder Uhr-Port. Regression der bereits gelieferten Offset-Tokenform mit bestehendem Orakel; unabhängige Prüfsummen-/Bindungsprobe und aktualisierter bestehender `TestKeineVergabe` begrenzen reine SHA-Berechnung und Verweise auf Token-/Seitenfunktionen beider Modi an den tatsächlichen lesenden Collection-Pfad (`SPEC-193` Nr. 1). | Position aus Projektion bilden, Zähler/Zufall/alten Ausgabenachweis einführen, ein Feld weglassen oder alte Offset-Form ändern; SHA-/Token-/Seiten-Aufruf oder Referenz in Schreibpfad bzw. außerhalb des lesenden Paging-Pfades einfügen. | andere |
| C7 | Tokenannahme prüft kanonische Form, Prüfsumme, Dienst, Modus, Fingerabdruck und modustaugliche Position nach `SPEC-177` Nr. 7 c. | `TestCursorTokenBindung`, `TestCursorTokenTypForm`, `TestCursorTokenOrte`, `TestCursorPositionForm`, `TestCursorNurNoetigePosition`. Die Token-Orte führen alle zulässigen Segmentzahlen und Positionen mit der kanonischen 65-Endform. Eingangsmutanten isolieren Dienst, Modus und rohen Query-Fingerabdruck mit passender Prüfsumme; die Query-Alternativen enthalten gleich dekodierte Rohformen. Form-/Prüfsummen-/Bindungsfehler × Modus, Dienst und Query-Segmentänderung, Reihenfolge, leere Segmente, kodierter Tokenname, gültige und nichtkanonische Base64url-Form. Cursor-Position × tatsächlicher Set-Key: je unterstützte Wertart konkrete kanonische Grenze und ungültiger Nachbar (`Int32`/`Int64` Bereich und ganzzahlig, `Decimal` 1024/1025, Kalendertag/UTC-Form, Guid, UTF-8, leere String-Key-Property, U+0000, String mit Markertext vs. Art redigiert), null/fehlend/zusätzlich/falsche Art einschließlich anderer numerischer Art je Komponentenposition, unbrauchbarer Vergleichstext, unlesbare zusätzliche Form. Gültige Kontrolle bei abweichendem Workspace/Set mit passender Key-Form, abweichender Key-Form sowie Positions-Entity nicht mehr im Bestand; keine Prüfung früherer Ausgabe. Kein Coverage-/Entity-Port bei Tokenverstoß. | Je Bindung oder kanonische Form/Prüfsumme auslassen, Typ oder Positionsform ungeprüft verwenden, vorhandene Positions-Entity oder Ausgabenachweis verlangen, unbekannten Wert als leer nehmen. | andere |
| C8 | Benötigtes Folgetoken höchstens 16384 ASCII-Bytes; darüber E6006/option am Paging-Segment vor Schreiber (F1, SPEC-177 Nr. 5). | `TestCursorTokenBudget`, `TestCursorBudgetNurGrenze`, `TestCursorBudgetOrt`, `TestCursorNichtDarstellbarePosition`, `TestCursorRang`, Binary-Cursor. F1-Ort an allen 64 Positionen je Paging-Namensform, GET/HEAD und erster bzw. folgender Seite. Ausgabelängen 16383/16384/16386 (16385 ist ungepaddete Base64url-Ausgabe unmöglich); Eingabe 16385: Parser zu_lang. Einzel-/Verbundschlüssel, Position überlang bei weiterer/letzter Seite sowie überlanger Nicht-Grenzschlüssel, Projektion ohne Key, erste und folgende Seite je GET/HEAD. Fehler kein Link/Kopf und kein Schreiber; vorherige Fehler je Rangpaar, einschließlich eines entgegen dem Bestands-/Key-Vertrag nicht darstellbaren benötigten Positionswerts nach Nr. 7 c (E9001 vor Ausgabegrenze). | Grenze verschieben, auf Nicht-Grenzschlüssel oder letzte Seite anwenden, Schreiber vor Abweisung rufen oder Programmfehler als F1/Tokenfehler abbilden. | andere |
| C9 | Absoluter Folge-Link bewahrt alle übrigen Query-Segmente bytegleich; Nr. 2. | `TestCursorTokenBindung`, beide Modi in `v2PagingGrenzen`, `TestOffsetFolgeSegmente`. Alle Segmentpositionen, leere Segmente, Prozentform, Filter, Größe, Modus, Query-Budget; vorhandenen Offset-Fänger je Modus nachführen. | Token falsch entfernen, übrige Segmente normalisieren, Host oder relativen Link verwenden. | andere |
| C10 | Genau ein X-SF-Paging-Kopf je erfolgreiche Collection und Modus, die weiteren Ressourcen und Fehler ohne Kopf; Nr. 8/9. | `TestCursorFenster`, `TestPagingRessourcen`, `TestPagingFehlerKopf`, Binary-Ressourcen. Ressource × GET/HEAD × Modus × erste/folgende/leere/Fehlerseite; Anzahl ignoriert paging/size, Token-Abweisung und Einzel-/Metadaten-Rang. | Kopf weglassen/verdoppeln, unzulässigen Ressourcenkopf setzen. | andere |
| C11 | Leser-Rang und Verträglichkeit gelten vor der Ausführung; Nr. 1 e, 4 a, 9; SPEC-173 Nr. 6. | `TestCursorRang`, `TestBlaetternVertraeglichkeit`, `TestBlaetternRang`, `TestV2CursorUrsache`. Alle Paarverstöße/Optionspaare, Textreihenfolgen, Moduswerte, Tokenformen, Workspace-Header, URL-/Methoden-/Modell-/Setfehler. | Je Vorrang vertauschen, abgewiesenes Optionspaar akzeptieren. | andere |
| C12 | Aufrufstellen und Kontext bleiben nach `SPEC-195`/`SPEC-196` geordnet; beide Modi verwenden die vorhandene Blätterfähigkeit ohne zusätzliche Konfig-/Zustandsbindung. | `TestCursorPortstellen`, `TestCursorPortArgumente`, `TestCursorSeitengroesse`, `TestWahlPaging`, `TestKeineVergabe`, `TestPaketOhneZustand`, `TestMockerFelder`, gemeinsamer V2/V4/Record/Replay-Rundlauf. Alle erreichbaren Portstellen × Fehlerklassen/ctx und Nicht-Aufruf, direktes `New` mit PageSize 0/1/1000 und negativen/größeren Randwerten, vorhandene Satzwahl je Version und Modus, getrennte Builds und V4/Record/Replay/Import-Regression. Kein Aufruf eines Paging-ID-/Koordinationsports oder einer Uhr im Cursor. Vorhandenes Port-Protokoll führt Argumente, Gegenstände und Zähler aller Operationen je erreichbarer Stelle, auch nie erlaubte schreibende Operationen. Die bestehenden `TestKeineVergabe`, `TestPaketOhneZustand` und `TestMockerFelder` fangen den reinen Leseweg und die unveränderte Konfig-Feldmenge. | ctx oder Fehlergegenstand ändern, nach Fehler fortsetzen, vor Modus-/Tokenentscheidung weitere Ports rufen, PageSize 0 aktivieren oder zusätzliche Cursor-Konfig voraussetzen. | andere |
| C13 | Gleichzeitige aktive Cursor- und Offset-Aufrufe am selben Mocker halten allein aufruflokale Seiten-/Positionswerte; keine Änderung der Konfiguration, keine eigene Sperre oder Zustand, keine schreibende Portoperation; `SPEC-195` Nr. 12, `SPEC-177` Nr. 4 a/5 und `SPEC-193` Nr. 1. | `TestPagingGleichzeitig` mit 20 Klassen je Methode (aktive Größen 1, 2 und 3), 16 Goroutinen und vier Runden (2560 Aufrufe, 64 je Methodenklasse). `pruefePagingPortfolge` erfasst je ctx sämtliche Leseports und lässt keine weiteren Operationen zu. Bestehendes `TestPagingGleichzeitig` um aktive Cursor-Erst-/Mittel-/End-/leere Restseite, syntaktisch lesbaren ungültigen Cursor-Token, überlanges benötigtes Token und abgewiesenen Snapshot ergänzen; GET und HEAD, gemischte parallele Cursor-/Offset- und Fehleraufrufe je gemeinsamer Mocker-Instanz, sequenzielles unabhängiges Soll je Aufruf. Port-Protokoll per ctx-Identität: Antwortstatus/-Kopf/-Bytes, Collection-Schreiberargumente, `Coverage`/`Entities`/Schreiber und alle schreibenden Operationen (erwartet 0), auch bei Token- und F1-Fehler. Bestehende Struktur-Fänger für fehlenden Zustand/Sperre und keine Vergabe bleiben wirksam. Race-Mutation je eigener `-race -count=1`-Testprozess mit Last, in jedem Prozess rot; bei geordnetem Zugriff Wirkungs-Fänger `-count=20` mit pro Aufruf gezählter falscher Wirkung. Gültige Nullproben und tatsächliche Zahl der gestarteten Aufrufe je Klasse im Handoff dokumentieren. | Im aktiven Cursor-Pfad auf gemeinsam gehaltenen Positions-/Größenwert schreiben, Modus/Position aus anderem Aufruf verwenden oder nach Token-Fehler bzw. Cursor-Folgeseite eine zusätzliche Port-/Schreiboperation ausführen. | nebenläufig |

**Implementierung:** `fuehreGeordnetAus` hält die bestehende Prüf-, Filter- und Ordnungsstufe gemeinsam mit `FuehreCursorAus`; der Cursor schneidet strikt nach typisierter Position und gewinnt die nächste Position aus dem unprojizierten Grenzwert. `CursorPosition.GueltigFuer` prüft die exakte Art, Form, den Wertebereich und die vollständige Stellung im effektiven Set-Key. Die Cursor-Position wird als kanonisches JSON im gebundenen Token getragen. Beide Modi teilen Präfix, Kodierung und den absoluten Folgelink. `leseBlaetterSeite` entscheidet den Modus und die Tokenannahme vor Coverage und Datenports. `cursorErgebnis` entscheidet die Ausgabegrenze vor dem Schreiber. Die Port-, Modell- und Prozessproben verwenden die vorhandenen Fakes und die gemeinsame E2E-Phase.

**Enge Nullproben (Implementer):** Der zuvor gebaute Race-Image-Inhalt `sha256:b91ca38f3a970e27862b6c324cb1b756ed417407a98e493f865d933f3016393c` führte den aktuellen Quelltext als Tar-Kopie im netzlosen read-only Container aus (systemd 4 CPU/4 GiB, Docker 4 CPU/4 GiB, Rechnersperre). 15:43:46 bis 15:44:02 CET: Modell und Mock, `TestCursor|TestPagingGleichzeitig|TestKeineVergabe|TestPaketOhneZustand`, Exit 0, Paketzeiten 0.085/0.567 s, Hostlast vor 6.89/9.97/12.94, nach 8.12/10.09/12.93 (Messender Implementer). 15:50:48 bis 15:51:19 CET: zusätzlich Bootstrap `TestWahlPaging|TestV2CursorUrsache` und ergänzte Fänger, Exit 0, Paketzeiten 0.206/1.344/0.065 s, Hostlast vor 19.88/12.07/12.30, nach 15.02/11.64/12.14 (Messender Implementer). Der erste Aufbauabbruch traf den Cache-Schlüssel des netzlos verlangten Dependency-Downloads. Der zweite Aufbauabbruch traf das von Go ignorierte Modul im System-Temp-Wurzelpfad; das Unterverzeichnis `/tmp/cursor` ermöglichte die Nutztests. Beide Abbrüche enthielten keine Testausführung. Die verschobene Klassenfolge der Parallelprobe, verschieden große Seiten und die Verbreiterung der Bestands-, Token-/F1-Orts- und Argumentproben kamen danach hinzu. Der vollständige Gate- und Mutationsnachweis folgt. Die Fixture-Dateien `src/hexagon/model/abfrage_ordnung_test.go`, `src/hexagon/model/paging_cursor_test.go`, `src/hexagon/services/mock/paging_cursor_test.go` und `tests/e2e/stufe_v2_paging_cursor_test.go` wurden auf Rohbytes gegengelesen; U+0000 und das ungültige UTF-8-Byte sind aus Bytewerten gebildet.

**Mutationsnachweis (Implementer, Quell- und Fängerstand `f8c0f13012e8741afd772cc2685a625975501b7f`, Tree `73adfc1b5e2903932d9277caf9a6948ee4957310`).** Der erste temporäre Mutations-Treiberlauf wurde vollständig verworfen. Ein globaler Shell-Parameter für den Logpfad hatte den Dateipfad der Rückkopie überschrieben; dadurch waren einzelne nachfolgende Mutationen kumulativ. Der korrigierte Treiber führt die Testfunktion in einer Subshell mit getrennten Variablen aus, prüft alle sechs mutierbaren Quelldateien gegen ihre aus dem Git-Commit gewonnenen SHA-256-Werte vor und nach jeder Probe und vergleicht den Restore mit der Originalkopie bytegleich. Die vollständige Nullprobe läuft auch am wiederhergestellten Gesamtstand. Die korrigierte Serie hat allein den Status der folgenden Tabelle.

Die isolierte Serie lief vom 2026-12-22 16:33:07 bis 16:37:59 CET (Messender Implementer, Hostlast 1/5/15 min vor 4.90/5.90/8.85 und nach 15.20/9.91/9.56), systemd-Scope 4 CPU/4 GiB ohne Swap, Rechnersperre, Docker 4 CPU/4 GiB ohne Swap, netzlos, read-only, tmpfs und PID-Grenze 1024. Das Prüfbild hat die feste ID `sha256:b91ca38f3a970e27862b6c324cb1b756ed417407a98e493f865d933f3016393c`. Der Quellstand stammt aus Git-Archiv; das Proben-Tar mit Manifest und Original-Hashes hat SHA-256 `d48790017e44bc437636238930986d56cfb41d96b6f1413f999bd1169098ca1b`. Exit 0, 104/104 isolierte Gegenproben, 104/104 SHA-/Restore-Paare identisch. 99 gewöhnliche Mutationen mit je einem eigenen `go test -count=1`-Prozess, zwei Race-Mutationen mit je fünf eigenen `go test -race -count=1`-Prozessen und drei Wirkungsarme in je einem `go test -count=20`-Prozess. Die Wiederholungsarme enthalten auch die bereits einmal gefahrene Zusatzport-Mutation; 101 Mutationseinträge, 104 Proben. Die vollständigen Zieltest-Ausgaben wurden auf dem laufenden Prüfcontainer als Tar zurückgelesen; alle 99 gewöhnlichen Zieltests enthalten eine kausale Assertion und keine Panik oder Übersetzungsfehler. Alle 16 Argumentmutanten belegen die Abweichung auch bei `paging=cursor`.

| Zusage | Mutation (Kennung und Änderung) | Roter Zieltest und konkrete Wirkung |
|---|---|---|
| C1 | `C1-cursor-abgewiesen`: Cursor bei wirksamer Seitengröße abweisen | `TestCursorFenster` (rot (1/1)): Gültige Cursor-Erstseite ergibt E6006 statt 200. |
| C1 | `C1-snapshot-aktiv`: Snapshot durch die Modusentscheidung lassen | `TestOffsetWeitereModi` (rot (1/1)): Coverage-Entscheidung E6003 tritt vor Snapshot-Abweisung E6006. |
| C1 | `C1-gemeinsame-faehigkeit`: Cursor bei Dienstgröße 0 aktivieren | `TestCursorSeitengroesse` (rot (1/1)): Direkter Aufruf mit abgeschalteter Fähigkeit ergibt E9001. |
| C2 | `C2-typisierte-ordnung`: OrdneWerte durch den Textvergleich ersetzen | `TestCursorOrdnung` (rot (1/1)): Reihenfolge der Zahlenschlüssel weicht vom unabhängigen Orakel ab. |
| C2 | `C2-komponentenrang`: Schlüsselkomponenten beim Cursor-Vergleich rückwärts durchlaufen | `TestCursorVerbundVorrang` (rot (1/1)): Verbundfolge liefert am Übergang den falschen Treffer. |
| C2 | `C2-position-propertyfolge`: Positionswerte in Entity-Property-Reihenfolge gewinnen | `TestCursorVerbundVorrang` (rot (1/1)): Die zwei Werte in `CursorPosition.Werte` erscheinen in falscher Folge. |
| C2 | `C2-vergleich-propertyfolge`: Beim Positionsvergleich die Property-Reihenfolge nutzen | `TestCursorVerbundVorrang` (rot (1/1)): Verbundseite liefert an einer abweichenden Kombination den falschen Treffer. |
| C2 | `C2-textrest-normalisiert`: Den letzten Schlüsseltextvergleich durch TrimSpace normalisieren | `TestSchluesselRest` (rot (1/1)): Fortsetzung über die Texte ohne Keys weicht vom Sortierorakel ab. |
| C2 | `C2-gleichheit`: Gleiche Position in die nächste Seite aufnehmen | `TestCursorOrdnung` (rot (1/1)): Die Positionsentity erscheint erneut. |
| C2 | `C2-schluesseltext`: Die letzte Schlüsseltextstufe auslassen | `TestCursorOrdnung` (rot (1/1)): Ein Treffer mit gleichen typisierten Werten wird übersprungen. |
| C2 | `C2-versatz`: Den lokalen Versatz als Vergleichsstufe hinzufügen | `TestCursorOrdnung` (rot (1/1)): Bei gleichem Instant erscheint die Positionsentity erneut. |
| C2 | `C2-guid`: Guid-Hilfsordnung umkehren | `TestCursorOrdnung` (rot (1/1)): Die erste Guid-Entity steht in umgekehrter Byteordnung. |
| C3 | `C3-position-nachschlagen`: Die Positionsentity im aktuellen Bestand voraussetzen | `TestCursorBestandswechsel` (rot (1/1)): Gültige Fortsetzung nach Entfernen der Positionsentity endet mit E9001. |
| C3 | `C3-offset-ersatz`: Die Position durch einen festen Zeilenindex ersetzen | `TestCursorBestandswechsel` (rot (1/1)): Der aktuelle Bestand liefert eine falsche oder leere Restseite. |
| C4 | `C4-volle-ende`: Bei exakt voller letzter Seite einen Folgeverweis bilden | `TestCursorFenster` (rot (1/1)): Die Vollseite am Ende trägt einen Link. |
| C4 | `C4-groesse-vorgabe`: Die Dienstgröße stets auf 1000 setzen | `TestCursorSeitengroesse` (rot (1/1)): Die gelesene Seite hat bei Dienstgröße 1 die falsche Länge. |
| C4 | `C4-groesse-override`: Override nur übernehmen, wenn er kleiner ist | `TestCursorSeitengroesse` (rot (1/1)): Die größere Anfragegröße wirkt nicht. |
| C4 | `C4-groesse-override-2`: Override nur übernehmen, wenn er größer ist | `TestCursorSeitengroesse` (rot (1/1)): Die kleinere Anfragegröße wirkt nicht. |
| C5 | `C5-count-rest`: Anzahl aus dem ausgeschnittenen Rest statt allen Treffern bilden | `TestCursorFenster` (rot (1/1)): Count weicht bereits auf der Seite mit Folgelink ab. |
| C5 | `C5-count-erste`: Count-Präsenz bei Folgeseiten ausschalten | `TestCursorFenster` (rot (1/1)): `allpages` erscheint auf der Folgeseite nicht. |
| C6 | `C6-position-projektion`: Position aus den projizierten Properties gewinnen | `TestCursorOrdnung` (rot (1/1)): Auswahl ohne Key ergibt E9001 statt einer Seite. |
| C6 | `C6-letzter-schluessel`: Schlüsseltext aus der Position auslassen | `TestCursorOrdnung` (rot (1/1)): Die benötigte Position wird nicht darstellbar. |
| C6 | `C6-falsche-position`: Position aus der ersten statt letzten Seitenentity gewinnen | `TestCursorOrdnung` (rot (1/1)): Positionswert weicht am Seitenende von der unabhängigen Erwartung ab. |
| C6 | `C6-offset-form`: Offset-Position beim Kodieren um eins erhöhen | `TestOffsetTokenPruefsumme` (rot (1/1)): Das unabhängig erwartete Byteformat des Offset-Tokens weicht ab. |
| C6 | `C6-sha-ausserhalb`: Tokenfunktion im Einzel-Lookup referenzieren | `TestKeineVergabe` (rot (1/1)): Der Struktur-Fänger meldet die zusätzliche Referenz außerhalb des Collection-Pfads. |
| C6 | `C6-wiederholung`: Den Schlüsseltext jeder zweiten Cursor-Kodierung verändern | `TestCursorTokenBindung` (rot (1/1)): Bei identischer Wiederholung ändert sich das Token. |
| C7 | `C7-eingang-dienst`: Bei Eingangsdeutung die Dienstkennung aus dem empfangenen Präfix übernehmen | `TestCursorTokenBindung` (rot (1/1)): Gültig checksummiertes Fremddienst-Token wird angenommen. |
| C7 | `C7-eingang-modus`: Bei intakter Eingangsprüfsumme den empfangenen Modus zu Cursor umschreiben | `TestCursorTokenBindung` (rot (1/1)): Token mit fremdem Modus und passender Positionsdarstellung wird angenommen. |
| C7 | `C7-eingang-query`: Bei intakter Eingangsprüfsumme den empfangenen Fingerabdruck durch den aktuellen ersetzen | `TestCursorTokenBindung` (rot (1/1)): Token der fremden rohen Query wird angenommen. |
| C7 | `C7-kanonizitaet`: Nur die Prüfsumme über empfangene Bytes statt der kanonischen Positionsdarstellung vergleichen | `TestCursorTokenBindung` (rot (1/1)): Nichtkanonische Positionsdarstellung wird angenommen. |
| C7 | `C7-pruefsumme`: Die kanonischen Daten ohne ihre Prüfsumme vergleichen | `TestCursorTokenBindung` (rot (1/1)): Veränderte Prüfsumme wird angenommen. |
| C7 | `C7-dienstbindung`: Die Dienstkennung bei der Tokenbildung durch einen festen Text ersetzen | `TestCursorTokenBindung` (rot (1/1)): Ausgabebindung weicht vom unabhängigen Tokenorakel ab. |
| C7 | `C7-fingerabdruck`: SHA-Fingerabdruck stets über eine leere Query bilden | `TestCursorTokenBindung` (rot (1/1)): Ausgabebindung weicht vom unabhängigen Tokenorakel ab. |
| C7 | `C7-key-anzahl`: Zusätzliche Komponenten in der Positionsliste zulassen | `TestCursorPositionForm` (rot (1/1)): Position mit zusätzlichem Key-Wert wird akzeptiert. |
| C7 | `C7-key-text`: Nichtleerheit und UTF-8 des letzten Vergleichstexts auslassen | `TestCursorPositionForm` (rot (1/1)): Ungültiger Schlüsseltext wird akzeptiert. |
| C7 | `C7-art-exakt`: Exakte EDM-Wertart durch eine schwächere Prüfung ersetzen | `TestCursorPositionForm` (rot (1/1)): Abweichende Wertart einer Key-Property wird akzeptiert. |
| C7 | `C7-form`: Formprüfung konkreter Werte umgehen | `TestCursorPositionForm` (rot (1/1)): Nichtkanonische konkrete Wertform wird akzeptiert. |
| C7 | `C7-int32-bereich`: Int32 mit 64 Bit Bereich prüfen | `TestCursorPositionForm` (rot (1/1)): Der Randnachbar außerhalb des Int32-Bereichs wird akzeptiert. |
| C7 | `C7-int64-bereich`: Fehler des Int64-Bereichs bei langen Zahlen übergehen | `TestCursorPositionForm` (rot (1/1)): Int64-Randnachbar wird akzeptiert. |
| C7 | `C7-string-nullzeichen`: U+0000 in String-Key-Properties zulassen | `TestCursorPositionForm` (rot (1/1)): Der unzulässige String-Key wird akzeptiert. |
| C7 | `C7-string-utf8`: UTF-8-Prüfung der String-Key-Property auslassen | `TestCursorPositionForm` (rot (1/1)): Ungültiges Rohbyte wird akzeptiert. |
| C7 | `C7-kalendertag`: Den 29. Februar eines Nichtschaltjahrs zulassen | `TestCursorPositionForm` (rot (1/1)): Der unzulässige Tag wird akzeptiert. |
| C7 | `C7-utc-form`: Zeitpunkt nur auf Zeichenform ohne Kalender-/Wertebereich prüfen | `TestCursorPositionForm` (rot (1/1)): Ungültiges Datum bzw. ungültige UTC-Feldbereiche werden akzeptiert. |
| C7 | `C7-vor-coverage`: Coverage vor der Tokenprüfung lesen | `TestCursorTokenBindung` (rot (1/1)): Coverage-Port wird zusätzlich, auch vor der Abweisung, aufgerufen. |
| C7 | `C7-tokenort`: Den Tokenfehlerort stets als `query/2` ausgeben | `TestCursorTokenOrte` (rot (1/1)): Der konkrete Tokenort, etwa `query/1`, weicht ab. |
| C8 | `C8-ausgabe-zu-eng`: Auch genau 16384 Bytes abweisen | `TestCursorTokenBudget` (rot (1/1)): Gültige Grenzseite ergibt E6006. |
| C8 | `C8-ausgabe-zu-weit`: Die Grenze auf 16386 Bytes erhöhen | `TestCursorTokenBudget` (rot (1/1)): Die überlange benötigte Position liefert eine Seite statt E6006. |
| C8 | `C8-letzte-seite`: Auch bei einer letzten nichtleeren Seite eine Position gewinnen | `TestCursorNurNoetigePosition` (rot (1/1)): Letzte Seite liefert eine zusätzliche Position. |
| C8 | `C8-nicht-grenzwert`: Folgeposition aus der ersten statt letzten ausgegebenen Entity bilden | `TestCursorBudgetNurGrenze` (rot (1/1)): Überlanger Nicht-Grenzschlüssel löst fälschlich E6006 aus. |
| C8 | `C8-nicht-darstellbar`: Die Prüfung der benötigten Position weitgehend umgehen | `TestCursorNichtDarstellbarePosition` (rot (1/1)): Nicht darstellbarer Key ergibt eine Seite statt E9001. |
| C8 | `C8-falsche-fehlerabbildung`: Interne Abfragefehler als Paging-Kompatibilitätsfehler abbilden | `TestCursorNichtDarstellbarePosition` (rot (1/1)): E6006 statt E9001 am nicht darstellbaren Positionswert. |
| C8 | `C8-vor-schreiber`: Bei abgewiesener Cursor-Ausgabe den Collection-Schreiber zusätzlich rufen | `TestCursorTokenBudget` (rot (1/1)): Der Schreiber erscheint bei F1 im Portprotokoll. |
| C8 | `C8-optionort`: Den Paging-Fehlerort stets als `query/2` ausgeben | `TestCursorBudgetOrt` (rot (1/1)): F1-Ort an einer anderen tatsächlichen Segmentposition weicht ab. |
| C9 | `C9-relative-wurzel`: Die Wurzel des absoluten Links weglassen | `TestCursorTokenBindung` (rot (1/1)): Der Folge-Link unterschlägt PublicBaseURL und Service-Root. |
| C9 | `C9-leersegmente`: Beim Entfernen des Tokens auch leere Segmente entfernen | `TestCursorTokenBindung` (rot (1/1)): Rohquery/Fingerabdruck weichen von der Basis ab. |
| C9 | `C9-kodierter-tokenname`: Nur den unkodierten Namen des Tokensegments entfernen | `TestCursorTokenBindung` (rot (1/1)): Ein gültiger kodierter Tokenname kann den ursprünglichen Folgelink nicht fortsetzen. |
| C9 | `C9-linkreihenfolge`: Das neue Token an den Beginn der übrigen Segmente setzen | `TestCursorTokenBindung` (rot (1/1)): Folgequery hat eine andere Bytefolge. |
| C10 | `C10-kopf-modus`: Den erfolgreichen Paging-Kopf immer auf Offset setzen | `TestCursorFenster` (rot (1/1)): Cursor-Antwort meldet den falschen Kopfwert. |
| C10 | `C10-kopf-doppelt`: Den Paging-Kopf mit doppeltem Wert liefern | `TestCursorFenster` (rot (1/1)): Die Zahl der Kopfwerte weicht von eins ab. |
| C10 | `C10-kopf-leere-seite`: Paging-Kopf bei leerer Collection weglassen | `TestCursorFenster` (rot (1/1)): Die leere Cursor-Erfolgsseite trägt keinen Paging-Kopf. |
| C10 | `C10-ressourcenkopf`: Den Paging-Kopf in jede Antwort des gemeinsamen Lieferpfades setzen | `TestPagingRessourcen` (rot (1/1)): Andere Ressourcen tragen einen unzulässigen Paging-Kopf. |
| C11 | `C11-cursor-orderby`: Cursor aus der OrderBy-Kompatibilitätsprüfung entfernen | `TestBlaetternVertraeglichkeit` (rot (1/1)): Der Leser akzeptiert die inkompatible Optionskombination. |
| C11 | `C11-cursor-top-skip`: Cursor aus der Top-/Skip-Kompatibilitätsprüfung entfernen | `TestBlaetternVertraeglichkeit` (rot (1/1)): Der Leser akzeptiert die inkompatible Optionskombination. |
| C11 | `C11-token-vor-modell`: Das ungültige Cursor-Token vor der Set-Auflösung melden | `TestCursorRang` (rot (1/1)): Tokenfehler E6005 verdrängt fehlendes Set E6008. |
| C11 | `C11-filter-vor-position`: Positionsprüfung des Bestands vor der Abfrage ausführen | `TestCursorRang` (rot (1/1)): Interner Positionsfehler verdrängt den früheren Filter-/Ordnungsfehler. |
| C12 | `C12-ctx-workspace`: `ctx` an Workspaces.Get durch Background ersetzen | `TestCursorPortstellen` (rot (1/1)): Workspaces.Get erhält ein abweichendes Kontextobjekt. |
| C12 | `C12-ctx-service`: `ctx` an Metadaten.Get durch Background ersetzen | `TestCursorPortstellen` (rot (1/1)): Metadaten.Get erhält ein abweichendes Kontextobjekt. |
| C12 | `C12-ctx-blob`: `ctx` an Blobs.Open durch Background ersetzen | `TestCursorPortstellen` (rot (1/1)): Blobs.Open erhält ein abweichendes Kontextobjekt. |
| C12 | `C12-ctx-modell`: `ctx` an MetadatenCodec.ParseMetadata durch Background ersetzen | `TestCursorPortstellen` (rot (1/1)): MetadatenCodec.ParseMetadata erhält ein abweichendes Kontextobjekt. |
| C12 | `C12-ctx-coverage`: `ctx` an Coverage.Get durch Background ersetzen | `TestCursorPortstellen` (rot (1/1)): Coverage.Get erhält ein abweichendes Kontextobjekt. |
| C12 | `C12-ctx-entities`: `ctx` an Entities.ListSet durch Background ersetzen | `TestCursorPortstellen` (rot (1/1)): Entities.ListSet erhält ein abweichendes Kontextobjekt. |
| C12 | `C12-ctx-schreiber`: `ctx` an Schreiber.SchreibeCollection durch Background ersetzen | `TestCursorPortstellen` (rot (1/1)): Schreiber.SchreibeCollection erhält ein abweichendes Kontextobjekt. |
| C12 | `C12-gegenstand-workspace`: Fehler von Workspaces.Get auf einen fremden Gegenstand abbilden | `TestCursorPortstellen` (rot (1/1)): Workspaces.Get liefert einen abweichenden Fehlercode für dieselbe Fehlerklasse. |
| C12 | `C12-gegenstand-service`: Fehler von Metadaten.Get auf einen fremden Gegenstand abbilden | `TestCursorPortstellen` (rot (1/1)): Metadaten.Get liefert einen abweichenden Fehlercode für dieselbe Fehlerklasse. |
| C12 | `C12-gegenstand-blob`: Fehler von Blobs.Open auf einen fremden Gegenstand abbilden | `TestCursorPortstellen` (rot (1/1)): Blobs.Open liefert einen abweichenden Fehlercode für dieselbe Fehlerklasse. |
| C12 | `C12-gegenstand-modell`: Fehler von MetadatenCodec.ParseMetadata auf einen fremden Gegenstand abbilden | `TestCursorPortstellen` (rot (1/1)): MetadatenCodec.ParseMetadata liefert einen abweichenden Fehlercode für dieselbe Fehlerklasse. |
| C12 | `C12-gegenstand-coverage`: Fehler von Coverage.Get auf einen fremden Gegenstand abbilden | `TestCursorPortstellen` (rot (1/1)): Coverage.Get liefert einen abweichenden Fehlercode für dieselbe Fehlerklasse. |
| C12 | `C12-gegenstand-schreiber`: Fehler von Schreiber.SchreibeCollection auf einen fremden Gegenstand abbilden | `TestCursorPortstellen` (rot (1/1)): Schreiber.SchreibeCollection liefert einen abweichenden Fehlercode für dieselbe Fehlerklasse. |
| C12 | `C12-gegenstand-entity`: Fehler von Entities.ListSet auf einen fremden Gegenstand abbilden | `TestCursorPortstellen` (rot (1/1)): Entities.ListSet liefert einen abweichenden Fehlercode für dieselbe Fehlerklasse. |
| C12 | `C12-fehler-weiter`: Nach einem Fehler des Datenlesepfads zusätzlich ListSet rufen | `TestCursorPortstellen` (rot (1/1)): Das Portprotokoll enthält den unzulässigen späteren Aufruf. |
| C12 | `C12-argument-workspace`: Workspace-Kennung an Workspaces.Get verändern | `TestCursorPortArgumente` (rot (1/1)): Konkreter Argumentvergleich erkennt die Abweichung. |
| C12 | `C12-argument-service`: Dienstkennung an Metadaten.Get verändern | `TestCursorPortArgumente` (rot (1/1)): Konkreter Argumentvergleich erkennt die Abweichung. |
| C12 | `C12-argument-blob`: Metadaten-Blob-Referenz an Blobs.Open verändern | `TestCursorPortArgumente` (rot (1/1)): Konkreter Argumentvergleich erkennt die Abweichung. |
| C12 | `C12-argument-modell-grenze`: Bytegrenze an MetadatenCodec.ParseMetadata verändern | `TestCursorPortArgumente` (rot (1/1)): Konkreter Argumentvergleich erkennt die Abweichung. |
| C12 | `C12-argument-coverage`: Baseline-Kennung an Coverage.Get verändern | `TestCursorPortArgumente` (rot (1/1)): Konkreter Argumentvergleich erkennt die Abweichung. |
| C12 | `C12-argument-entities`: Workspace-Kennung an Entities.ListSet verändern | `TestCursorPortArgumente` (rot (1/1)): Konkreter Argumentvergleich erkennt die Abweichung. |
| C12 | `C12-argument-url-roh`: Rohquery an URL.ParseURL verändern | `TestCursorPortArgumente` (rot (1/1)): Konkreter Argumentvergleich erkennt die Abweichung. |
| C12 | `C12-argument-url-pfad`: Ressourcenpfad an URL.ParseURL verändern | `TestCursorPortArgumente` (rot (1/1)): Konkreter Argumentvergleich erkennt die Abweichung. |
| C12 | `C12-argument-coverage-set`: Set an Coverage.Get verändern | `TestCursorPortArgumente` (rot (1/1)): Konkreter Argumentvergleich erkennt die Abweichung. |
| C12 | `C12-argument-entities-set`: Set an Entities.ListSet verändern | `TestCursorPortArgumente` (rot (1/1)): Konkreter Argumentvergleich erkennt die Abweichung. |
| C12 | `C12-argument-schreiber-modell`: ServiceModel an Schreiber.SchreibeCollection verändern | `TestCursorPortArgumente` (rot (1/1)): Konkreter Argumentvergleich erkennt die Abweichung. |
| C12 | `C12-argument-schreiber-strom`: Antwortstrom an Schreiber.SchreibeCollection verändern | `TestCursorPortArgumente` (rot (1/1)): Konkreter Argumentvergleich erkennt die Abweichung. |
| C12 | `C12-argument-schreiber-set`: Set in CollectionAntwort verändern | `TestCursorPortArgumente` (rot (1/1)): Konkreter Argumentvergleich erkennt die Abweichung. |
| C12 | `C12-argument-schreiber-wurzel`: Wurzel in CollectionAntwort verändern | `TestCursorPortArgumente` (rot (1/1)): Konkreter Argumentvergleich erkennt die Abweichung. |
| C12 | `C12-argument-schreiber-auswahl`: Auswahl in CollectionAntwort verändern | `TestCursorPortArgumente` (rot (1/1)): Konkreter Argumentvergleich erkennt die Abweichung. |
| C12 | `C12-argument-schreiber-accept`: Accept in CollectionAntwort verändern | `TestCursorPortArgumente` (rot (1/1)): Konkreter Argumentvergleich erkennt die Abweichung. |
| C7 | `C7-fehlende-komponente`: Position mit zu wenigen Komponenten annehmen | `TestCursorPositionForm` (rot (1/1)): Fehlender Key-Wert wird akzeptiert. |
| C7 | `C7-vergleichstext-nul`: U+0000 auch im letzten Schlüsseltext verbieten | `TestCursorPositionForm` (rot (1/1)): Darstellbarer UTF-8-Schlüsseltext wird abgewiesen. |
| C13 | `C13-race-cursor-position`: Die Cursor-Position über eine gemeinsame Paketvariable führen | `TestPagingGleichzeitig` (Race 5/5 rot): Race-Detektor meldet ungeordnete Zugriffe auf die gemeinsame Position. |
| C13 | `C13-race-dienstkonfig`: Den Dienstgrößenwert im aktiven Cursorpfad in die gemeinsame Konfiguration zurückschreiben | `TestPagingGleichzeitig` (Race 5/5 rot): Race-Detektor meldet ungeordnete Zugriffe auf die Dienstkonfiguration. |
| C13 | `C13-wirkung-zusaetzlicher-port`: Nach abgewiesener Cursor-Tokenprüfung zusätzlich Entities.ListSet rufen | `TestPagingGleichzeitig` (rot (1/1)): Portzähler und Portfolge melden den unzulässigen Aufruf. |
| C13 | `C13-wirkung-geteilte-position`: Bei überlappendem Cursor-Aufruf die Position eines anderen Aufrufs unter geordnetem Zugriff übernehmen | `TestPagingGleichzeitig` (Wirkung 20/20 rot): Antwort/Collection-Argumente und Portfolge weichen pro Aufruf ab. |
| C13 | `C13-wirkung-geteilte-groesse`: Bei überlappendem Cursor-Aufruf die Seitengröße eines anderen Aufrufs unter geordnetem Zugriff übernehmen | `TestPagingGleichzeitig` (Wirkung 20/20 rot): Antwort/Collection-Argumente und Portfolge weichen pro Aufruf ab. |
| C13 | `C13-wirkung-zusaetzlicher-port-count20`: Zusätzlichen Entity-Port nach Tokenfehler bei 20 Wiederholungen führen | `TestPagingGleichzeitig` (Wirkung 20/20 rot): Der Wirkungs-Fänger zählt die abweichenden Portaufrufe je Wiederholung. |

**C13 — echte Prozess- und Wirkungsraten.** Jede Race-Mutation ist in fünf von fünf einzelnen Go-Test-Prozessen mit Detektor rot (100 %), mit Race-Meldungen am mutierten Zugriff. Für die gemeinsame Position zeigt der Stack die ungeordneten Zugriffe in `cursorErgebnis`, für die Dienstkonfiguration das Lesen in `dienstFuer` und Schreiben in `cursorErgebnis`. Je Prozess gelten 2560 parallel gestartete Requests auf einer Mocker-Instanz, 64 je der 40 GET/HEAD- und Queryklassen (20 je Methode), vier Runden über 16 Goroutinen, mit verschobenen Klassenfolgen. Hier stehen die gemessenen drei Lastwerte vor und nach jedem Prozess, sowie die Zahl der Race-Meldungen als Beleg.

| Mutation | Prozess | Hostlast vor | Hostlast nach | Race-Meldungen | Ergebnis |
|---|---:|---|---|---:|---|
| `C13-race-cursor-position` | 1 | 17.30/9.36/9.37 | 16.64/9.35/9.36 | 645 | rot |
| `C13-race-cursor-position` | 2 | 16.64/9.35/9.36 | 16.64/9.35/9.36 | 674 | rot |
| `C13-race-cursor-position` | 3 | 16.64/9.35/9.36 | 15.79/9.29/9.35 | 677 | rot |
| `C13-race-cursor-position` | 4 | 15.79/9.29/9.35 | 15.79/9.29/9.35 | 662 | rot |
| `C13-race-cursor-position` | 5 | 15.79/9.29/9.35 | 15.79/9.29/9.35 | 681 | rot |
| `C13-race-dienstkonfig` | 1 | 15.79/9.29/9.35 | 15.80/9.41/9.38 | 718 | rot |
| `C13-race-dienstkonfig` | 2 | 15.80/9.41/9.38 | 16.62/9.68/9.47 | 739 | rot |
| `C13-race-dienstkonfig` | 3 | 16.62/9.68/9.47 | 16.62/9.68/9.47 | 756 | rot |
| `C13-race-dienstkonfig` | 4 | 16.62/9.68/9.47 | 16.62/9.68/9.47 | 668 | rot |
| `C13-race-dienstkonfig` | 5 | 16.62/9.68/9.47 | 16.41/9.75/9.50 | 715 | rot |

Die drei Wirkungsarme liefen ohne Detektor mit `go test -count=20`. Alle 20 Einzelwiederholungen jedes Arms enthalten eigene kausale Parallelantwort-, Schreiberargument- oder Portzählbefunde. Der Fänger vergleicht pro Aufruf über dessen Kontextidentität, 2560 parallele Aufrufe je Wiederholung bzw. 51200 je Wirkungsarm, 1280 je Methoden-/Queryklasse. Die Diagnosezahl zählt einzelne Fehlermeldungen der Antwort-, Argument- oder Portvergleichsassertionen, mehrere Meldungen pro Aufruf sind möglich. Die Listen geben die Diagnosezahl in der Reihenfolge der 20 Wiederholungen an.

| Mutation | Hostlast vor → nach | Diagnosen je Wiederholung | Summe | Ergebnis |
|---|---|---|---:|---|
| `C13-wirkung-geteilte-position` | 16.41/9.75/9.50 → 16.30/9.84/9.53 | 360, 289, 294, 291, 376, 385, 330, 263, 268, 245, 343, 415, 313, 367, 382, 290, 293, 360, 331, 313 | 6508 | 20/20 rot |
| `C13-wirkung-geteilte-groesse` | 16.30/9.84/9.53 → 16.30/9.84/9.53 | 416, 345, 349, 355, 355, 399, 379, 413, 362, 366, 343, 333, 432, 362, 365, 344, 360, 383, 314, 323 | 7298 | 20/20 rot |
| `C13-wirkung-zusaetzlicher-port-count20` | 16.30/9.84/9.53 → 16.03/9.89/9.54 | 256, 256, 256, 256, 256, 256, 256, 256, 256, 256, 256, 256, 256, 256, 256, 256, 256, 256, 256, 256 | 5120 | 20/20 rot |

Die unveränderte Nullprobe vor der Serie und die Nullprobe nach dem vollständigen Restore führen jeweils die Zieltests der drei Pakete URL-Parser, Modell und Mock, mit je einem Go-Test-Prozess, den Wirkungsfänger mit einem `-count=20`-Prozess und fünf getrennte Race-Prozesse. Alle Nullproben sind grün. Die Race-Nullprozesse vor der Serie liefen zwischen Hostlast 5.14/5.89/8.78 beim Beginn des ersten und 4.71/5.75/8.67 nach dem fünften, nach der Serie zwischen 16.03/9.89/9.54 und 15.20/9.91/9.56 (Messender Implementer). Jeder der beiden Race-Nullarme hat 0/5 rote Prozesse, jeder der beiden normalen Nullarme 0/20 rote Wiederholungen. Die Raten beziehen sich auf die tatsächlich ausgeführten Prozesse und Wiederholungen dieser Messung.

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

**Messung des Implementer-Deltas am Quell- und Fängerstand `f8c0f130`:** 1778 Einfügungen und Löschungen gegenüber der Blockbasis über sämtliche 16 Messpfade (Index-vorgemessen, danach am Commit wiederholt). Die Marke 1900 bleibt unverändert. Die Fänger führen die vollständigen Zustandsachsen, Token- und F1-Orte, konkreten Portargumente, isolierten Bindungsprüfungen und parallelen Positions-/Größenklassen.

**Kollisionen:** Die gemeinsame Basis `fb62a06405f9976e09dc5bc6fce1c97e5b4bf3fd` enthält die abgeschlossene [Linkseiten-Codec-Lieferung](../done/slice-v2-linkseiten-codec.md) und den gestarteten [W9-Baseline-Slice](slice-v2-linknachweis-baseline.md). Kein übernommener Produkt-/Testpfad der Codec-Lieferung überschneidet sich mit den 16 Cursor-Messpfaden, diese sind zum Implementer-Stand unverändert. Auch die Schnittmenge zu den 14 Messpfaden des laufenden W9-Baseline-Slice ist leer. `src/bootstrap/version.go` enthält bereits die vom Cursor verwendete URL-Bindung `WithBlaettern()` und den Satz mit `PageSize`; Cursor ändert diese Root-Bindung nicht. W9 setzt das davon getrennte Feld `Linkseiten` desselben V2-Satzes. Die Cursor-Root-Regressionsproben `version_wahl_test.go`, `v2_ursache_test.go` und `v2_rundlauf_test.go` liegen in anderen Pfaden. Bei Konkurrenz hat Cursor Bedarfsvorrang. `slice-v2-paging-modi` und B3 teilen die Paging-/Auswertungspfade und starten nach dem vorgesehenen gemeinsamen Lieferwert. Die gemeinsamen Offset-/DateTimeOffset-Pfade liegen bereits auf der Blockbasis; fremde Zeilen werden bei Handoff nach `SPEC-128` Nr. 4 g ausgewiesen.

**Rückführungen:** `in-progress` → `next` bei Schnittfrage nach `SPEC-128` Nr. 1 auf dem tatsächlichen Startstand; `in-progress` → `open` bei einer Randform ohne Vertragsort.

## 5. Closure-Trigger

DoD vollständig. `make gates` grün. Unabhängiger Review und Verifikation ohne offene HIGH- und MEDIUM-Befunde. Die Closure-Notiz steht in §7.

## 6. Risiken und offene Punkte

- **F1, Cursor-Tokenbudget** — **Ausgang:** entschieden (Owner, 2026-12-22). Bei erforderlicher Folgeseite und Folgetoken oberhalb von 16384 ASCII-Bytes `ODR-E6006`, Ursache `option`, Ort des Paging-Segments vor dem Schreiber; eine letzte Seite ohne Token bleibt nutzbar (`SPEC-177` Nr. 5). Eingabebudget nach Nr. 1 a und `SPEC-173` Nr. 12 bleibt. C8 führt die tatsächlichen Ausgabelängen 16383, 16384, 16386, den Eingabefall 16385 und den aktiven F1-Ort an jeder zulässigen Position des Paging-Segments. Die isolierten Mutationen zu Grenze, Positionsdarstellbarkeit, Ort und Schreiberreihenfolge sind in §3 rot belegt. Die Vertragsergänzung liegt vor dem Start auf `main`.
- **Cursor-Zwischenstufe** — **Ausgang:** entschieden (Architect; `SPEC-177` Nr. 4 a, `SPEC-195` Nr. 1): Cursor zusätzlich zu Offset an derselben vorhandenen Blätterfähigkeit, Snapshot weiter 501 an der vorgesehenen Abweisungsstelle. Die Snapshot-Koordination/ID-Ports kommen erst im Nachfolger. Integration des Zwischenvertrags ist Startbedingung.
- **Tokenform und Herkunft** — **Ausgang:** technisch entschieden (`SPEC-177` Nr. 5/7 c und *Ungeprüft* (a)). Die reine Prüfsumme und kanonische Darstellung tragen die Integritäts-/Bindungsprüfung, es gibt keinen früheren Ausgabenachweis. Die Offset-Ausgabeform bleibt; bei Cursor wird die Position mit §3 C2/C6/C7 bis zum letzten Gleichstandskriterium nach `SPEC-191` Nr. 3 d/e typisiert geprüft. Absichtlich neu gebildete gültige kanonische Tokens bilden die unbeschränkte ungefangene Authentizitätsklasse nach Nr. 7/*Ungeprüft* (a), Folge: ein passender Positionswert kann übernommen werden, ohne dass der Mock dessen frühere Ausgabe beweisen kann. C6/C7 belegen die zugesagte formale Integrität und jeden Token-Ort bis zur kanonischen 65-Endform. Ein nicht darstellbarer benötigter Ergebnis-Positionswert ist nach Nr. 7 c E9001; die F1-Ausgabebudgetprüfung folgt erst danach (C8).
- **Nebenläufigkeit aktiver Cursor-Folgen** — **Ausgang:** entfallen (Mutations- und Wirkungsnachweis §3 C13). `SPEC-195` Nr. 12 und `SPEC-177` Nr. 4 a/5 tragen die unveränderliche Konfiguration und den aufruflokalen Cursor. `TestPagingGleichzeitig` führt aktive Erst-, Mittel-, End-, leere Restseite und fehlerhafte Token-/Ausgabebudgetfälle neben Offset und abgewiesenem Snapshot tatsächlich parallel. Die Strukturprüfung `TestPaketOhneZustand`/`TestMockerFelder` bleibt wirksam; `TestKeineVergabe` aktualisiert die genaue Aufruf-/Referenzmenge des lesenden reinen Hashpfads beider Modi, der Schreibpfad bleibt nach `SPEC-193` Nr. 1 ohne Hash/Token. Kein neues Haltefenster einer Sperre: die Operation hat keinen gemeinsam gehaltenen Folge-Zustand und keinen kritischen Abschnitt. Fänger vergleichen pro Aufruf den isolierten Ergebnissollwert und dessen wirksame Portaufrufe; zeitgleich genutzte Position und Seite dürfen keine andere Anfrage beeinflussen. `AGENTS.md` §3.10 fordert Race- bzw. Wirkungsnachweise je Prozess, §3.15 vollständige Port-Achsen. Die aktuelle Wirkungsprobe führt 2560 parallele Aufrufe mit je Goroutine und Runde verschobener Klassenfolge, 64 je GET/HEAD- und Queryklasse, und vergleicht die Portfolge pro ctx sowie die Gesamtzahl des kontextlosen Parsers. Drei Wirkungsarme verändern je die Position, Seitengröße oder zusätzliche Portoperation bei sonst geordnetem Zugriff; zwei Race-Arme schreiben die gemeinsame Position bzw. die Dienstkonfiguration. Die vollständigen Nullproben, pro Prozess wirkenden Race-Mutationen sowie die drei Wirkungsarme sind mit Hostlast und Raten in §3 belegt.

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

- Betriebsfolge im Handbuch — **Ausgang:** offen bis Rundlauf und vollständigem Gate. §3/DoD nennt die Fortsetzung strikt hinter dem Schlüssel, Neu-Lesen, notwendiges Tokenbudget und die formale Integritätszusage ohne Ausgabenachweis aus `SPEC-177` Nr. 5/7. Der Paging-Abschnitt nennt die Zustandslosigkeit der Tokenprüfung, die schlüssellose Prüfsumme und die fehlenden Ausgaben- und Authentizitätsnachweise.

## 7. Closure-Notiz

*Wird bei der Closure gefüllt.*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** Berührt ist der Default `*` aus `harness/conventions.md`: GF.

**Vorgelagert — offene Beobachtungen sichten:** Planner am Start (2026-12-22), Basis `e00a3ee4`: `BEO-REPO/menge-ohne-ihre-positionen` (38), `BEO-REPO/allaussage-an-jeder-stelle-mit-faenger-an-erster-und-zweiter-stelle` (11), `BEO-REPO/probe-am-binary-ohne-erreichbaren-weg` (1), `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (9), `BEO-REPO/schnitt-laesst-keinen-gruenen-stand-zwischen-den-slices` (1), `BEO-REPO/zweig-ohne-lauf-unter-dem-detektor` (21), `BEO-REPO/fix-deckt-die-genannte-mutation-nicht-die-klasse` (92), `BEO-REPO/suite-ohne-generator-fuer-klassen-der-spezifikation` (9), `BEO-REPO/menge-im-plan-weicht-vom-orakel-des-tests-ab` (15), `BEO-REPO/zustand-des-arguments-als-dimension` (13), `BEO-REPO/bedingter-blockpfad-zaehlt-fremde-zeilen` (9). Die Offset-Closure belegt insbesondere Ort je Aufrufstelle/Segmentposition, Auswahlformen, tatsächlich laufende Paging-Zweige unter dem Detektor und Aussageabgleich zwischen §3/§6. C1–C13 und das Raster tragen diese Klassen für die aktive Cursor-Zwischenstufe; die Binary-/Handbuchgrenze und das vollständige spätere Snapshot-DoD bleiben auflösbar angenommen. Kein Registereintrag verlangt vor diesem Slice einen eigenen Slice.

Alle berührten Sub-Areas GF.
