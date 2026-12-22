# Slice slice-v2-paging-modi: V2-Snapshot-Paging mit gehaltenen Folgen

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese Datei liegt (`open/`, `next/`, `in-progress/`, `done/`); er wechselt nur durch `git mv`, siehe Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.

**Welle:** [welle-odata-v2-iam](../welle-odata-v2-iam.md), Bedarf-Schritt 2, Abschluss (nach [`slice-v2-paging-cursor`](../in-progress/slice-v2-paging-cursor.md)).

**Bezug:** [LH-FA-17](../../../../spec/lastenheft.md#lh-fa-17--weitere-odata-versionen-kann) Zusage d, `LH-FA-09`, `LH-FA-10`, `LH-QA-02`, `LH-QA-05`, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-177` Nr. 1 e, 5 bis 8 (Verträglichkeit, `cursor`, `snapshot`, Token, Kopf) · `SPEC-114` Nr. 11 (Kennungsport) · `SPEC-129` Nr. 9 bis 11, 14 bis 16 und 19 (Ordnung und Aufrufstellen der Workspace-Verwaltung) · `SPEC-139` Nr. 11 h (Root-Koordination) · `SPEC-174` Nr. 3 (`option` vom Mock) · `SPEC-168` (Folge-Link) · `SPEC-170` Nr. 2, 3 · `SPEC-173` Nr. 4, 11 (Optionen) · `SPEC-195` Nr. 1, 3, 5, 8, 11 und 12, `SPEC-196` Nr. 2, 5 und 10 · `SPEC-198` Nr. 5 und 8 · `SPEC-290` Nr. 4 b und 6 (Zuordnung, Rang und Collection im Mock) · `SPEC-201` (Kataloge) · `LH-FA-17.a` · `SPEC-177` Nr. 6 i, `SPEC-266` Nr. 1/2 (Ausgabe-Wert im ersten gemeinsamen Stand).

**Verantwortlich:** —

**Autor:** pt9912 (Architect-Lauf, Bedarf von open-iam). **Datum:** 2026-12-03.

---

## 1. Ziel und Abgrenzung

**Ziel:** Der V2-Mock bedient `paging=snapshot` mit gehaltenen Folgen, Kopf `X-SF-Paging: snapshot`, gebundenem Folgetoken und geordnetem Verfall. Die vollständige B2-Lieferung umfasst damit alle drei Paging-Modi.

**Bedarf** (Beleg, `/Development/open-iam/spec/specification.md`): SPEC-505 Nr. 5 (`paging=snapshot`, bei `User` `paging=cursor`; `__next` unverändert folgen; „außer bei `User` muss jede erste Antwort `X-SF-Paging: snapshot` tragen; fehlt der Kopf oder nennt er `offset`, gilt die Entität als nicht lesbar“; fehlende, doppelte, fremde Folgeseite verwirft das Ergebnis), SF-E2E-003 und SF-E2E-004.

**Entscheidungen des Architect.** W7 steht in `SPEC-177`. `__next` ist absolut und trägt die übrigen Query-Segmente bytegleich. `X-SF-Paging` gibt den Modus auf erfolgreichen V2-Mock-Collections aus. `cursor` setzt hinter dem zuletzt ausgegebenen Schlüssel fort. Die Verträglichkeit der Optionen gilt nach Nr. 1 e.

**Gehaltener Stand.** Jede Snapshot-Folge ist an den aufgelösten Dienst, Workspace und das aufgelöste Set gebunden. Die acht Plätze je V2-Dienst gelten gemeinsam für alle seine Workspaces und Sets. Die neunte Veröffentlichung verdrängt die älteste noch gehaltene Folge. Jede Folgeseite ist wiederholbar, auch die letzte. Ein erfolgreicher Reset oder Restore lässt alle Folgen des Dienstes verfallen. Ein erfolgreiches Löschen lässt die Folgen des betroffenen Workspace verfallen. Nr. 6 regelt die Ordnung gegen laufende Seitenausgaben und die erneute Anlage eines Workspace mit derselben Kennung. Offset und Cursor behalten ihre Token-Regel aus Nr. 7. Der vorgelagerte Cursor-Slice liefert die typisierte Schlüsselposition und seine Token-Randformen; dieser Slice erhält deren Fänger und erweitert die Ausführung um Snapshot.

**Koordination und Lebensdauer.** Mit dieser Lieferung setzt der Root `mock.Dienst.SnapshotBlaettern` je V2-Mock-Dienst mit PageSize > 0 und erzeugt bei mindestens einem aktiven Dienst pro Build eine leere gemeinsam gebundene `PagingKoordination` nach `SPEC-177` Nr. 6 e und `SPEC-139` Nr. 11 h. Mock und Workspace-Verwaltung verwenden dieselbe Instanz, ohne gegenseitigen Import. Der Zustand lebt allein dort. Der `PagingIDGenerator` verwendet dieselbe konkrete Root-Generatorinstanz wie die bestehenden Kennungen (`SPEC-114` Nr. 11). Eine Snapshot-Erstanfrage veröffentlicht erst nach erfolgreicher Darstellung und Kontextprüfung unter der Ordnung, auch bei `HEAD`. Eine Folgeseite übernimmt eigene Daten vor Freigabe der Ordnung. Erfolgreiche Verwaltungsvorgänge verwerfen den Zustand vor Freigabe und, bei `Delete`, vor Audit und Cleanup. Die übrigen Lese- und Mutationswege bleiben bei ihren Portfolgen. Änderungen des Entity-State zwischen Seiten werden mit direkten Dienst-Fakes belegt; die öffentlich wirksamen V2-Mutationen sind Gegenstand der späteren Schreib-Lieferung. Dieser Slice belegt am Binary das Blättern und den Verfall über die vorhandenen Verwaltungsoperationen.

**Übernimmt** (Geber [`slice-v2-paging`](../done/slice-v2-paging.md), §1 und W7 in §6) die dort abgewiesene Snapshot-Ausführung mit Kopf nach `SPEC-177` Nr. 6 bis 8. **Übernimmt** von [`slice-v2-paging-cursor`](../in-progress/slice-v2-paging-cursor.md) die ausführbaren Offset-/Cursor-Collections, die gemeinsame Satzwahl und die Fänger der Token-Verträge. `SPEC-177` Nr. 7 c schärft die gemeinsame kanonische Form-, Prüfsummen- und Bindungsprüfung. Allein Snapshot benötigt zusätzlich die gegenwärtig gehaltene, passende Folge nach Nr. 6 a/b und h. Die bisherigen zustandslosen Tokenformen und Typprüfung werden in den gemeinsamen Fängern übernommen. Der ursprüngliche B2-Plan wird am Lieferwert Cursor vor Code geschnitten (§4); die Snapshot-Ausführung mit vollständigem Verfall und Koordination verbleibt hier. Die bestehende Kennung bleibt Startanker für das Ende von B2.

**Annahme des Ausgabe-Werts** (bedingte Sendung aus [`slice-expand-schreiber`](slice-expand-schreiber.md)): Wenn `model.Entity.Erweiterungen` bereits geliefert ist, veröffentlicht der direkte `PagingFolgen`-Eingang nach `SPEC-177` Nr. 6 i ausschließlich strukturelle W. Nil und leere Listen sind zulässig und unabhängig, jede nichtleere Erweiterung am Eingang ergibt `model.ErrUngueltig` vor Bestandsänderung. Falls [`slice-expand-schreiber`](slice-expand-schreiber.md) später geliefert wird, übernimmt dessen §1 diese Prüfung und Kopierpflicht am dann vorhandenen `PagingFolgen`-Port. Die spätere verbundene W8-Ausführung nimmt die Erweiterung der Kopierpflicht in [`slice-v2-expand`](slice-v2-expand.md) an.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Cursor-Schlüsselposition und dessen Tokenbudget liefert [`slice-v2-paging-cursor`](../in-progress/slice-v2-paging-cursor.md).
- Seitengröße, `customPageSize`, Leser `$skiptoken` — [`slice-v2-paging-bausteine`](../done/slice-v2-paging-bausteine.md) und [`slice-v2-paging`](../done/slice-v2-paging.md) (Voraussetzung).
- Fehlende, doppelte, fremde Folgeseite, Kopf `offset` ohne Anlass — [`slice-v2-fehlerinjektion`](slice-v2-fehlerinjektion.md) (der Mock erzeugt sie nur auf Regel).
- Blättern in eingebetteten Collections — Out-of-Scope von [welle-odata-v2-iam](../welle-odata-v2-iam.md).
- Dienste der Version `4.0` — ihr Lesen und ihre Workspace-Verwaltung folgen den bestehenden Verträgen.
- Einstellbare Zahl gehaltener Folgen — die feste Dienstgrenze steht in `SPEC-177` Nr. 6 a.

## 2. Definition of Done

- [ ] Mock: `paging=snapshot` mit Kopf, Token, gehaltenem Stand und Verfall nach dem Vertrag; vollständig, ohne Doppel, wiederholbar (`LH-QA-02`), am Binary belegt. Offset und Cursor bleiben mit ihren Verträgen wirksam.
- [ ] Acht gehaltene Folgen teilen sich je V2-Dienst alle Workspaces und Sets. Verdrängung, Bindung und dienstweiter Verfall nach erfolgreichem Reset oder Restore sind am Binary belegt. Das Handbuch nennt Grenze, Folge bei Verfall und die Workspace-Zuordnung für jede Seite.
- [ ] Wiederholung, Fehler-Rang und gleichzeitige Anfragen sind über die Fänger in §3 und §6 abgedeckt; wenn B bereits geliefert ist, die strukturelle W-Prüfung und eigenständige Kopie auch für den additiven Ausgabe-Wert (S-Paging).
- [ ] `make gates` grün; unabhängiger Review und Verifikation, Closure-Notiz, Register, Ausgänge in §6.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/hexagon/model`, `src/hexagon/ports/support` | neu / update | gehaltene Folgen, eigenständige Kopie, FIFO, Koordinations- und Kennungsport |
| `src/adapters/driven/clock`, `src/hexagon/ports/support/supporttest` | update | gemeinsame Generatorinstanz, unabhängiger Festzähler |
| `src/hexagon/services/mock` | update / neu | Snapshot-Ausführung ab vorhandener Cursor-Stufe, Kopie, Rang, Kopf und Publikation |
| `src/hexagon/services/workspace` | update | bestätigter Reset/Restore/Delete und Verfall in gemeinsamer Ordnung |
| `src/bootstrap` | update / neu | gemeinsame Koordination je Build, genaue Fähigkeitsbindung, Admin-/Handle-Fänger |
| Fänger Mock, Workspace, Root und V2 am Binary | update / neu | Vertrag, Rang, Wirkung und Verfall, ohne Aufgabe der bestehenden Zustands-Fänger |

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| S1 | Snapshot-Fähigkeit bindet den dritten Modus je V2-Dienst. | Gemischter Prozess V2/V4, Snapshot an/aus, PageSize null/positiv, andere Modi, Cursor-/Offset-Fänger wiederholen. | Fähigkeit global setzen, Snapshot weiter abweisen oder unbeteiligten Modus einschalten. | andere |
| S2 | Seitenform, X-SF-Paging, Folgeverweis, leere/exakt volle/letzte Seite und Ressourcen nach Nr. 2/6/8/9. | W 0,G-1,G,G+1, mehrere Seiten und alle Modi × Ressource × GET/HEAD × Seite/Fehler; rohe Querysegmente und Host. | Link/Kopf an falscher Stelle, doppelte Zeile, Kopf bei Fehler oder falsche Segmentfolge. | andere |
| S3 | Snapshot-Token trägt Kennung und Position. Kanonische Form, Prüfsumme, Dienst, Modus und Query-Fingerabdruck nach `SPEC-177` Nr. 7 c und zusätzliche Bindung der gehaltenen Folge nach Nr. 6 a/b/h. | Alle Form-/Prüfsummen-/Modus-/Dienst-/Query-Abweichungsachsen einschließlich Segmentreihenfolge, gültige und unpassende Folgenposition, nie vorhandene Kennung, gültige Kontrolle, kein Coverage- oder Entity-Port bei Abweisung. Übernommene C6/C7 des Cursor-Plans halten stateless-Form und Position; kein zusätzlicher Nachweis einer früheren Ausgabe eines Tokens zur bereits gehaltenen Folge. | Je Form-/Prüfsummen-/Bindungsprüfung auslassen oder inkompatiblen Modus annehmen. | andere |
| S4 | Dienst, Workspace und Set der Folge stimmen mit dem bestätigten Aufruf überein (Nr. 6 a und b) | Zwei Dienste, zwei Workspaces und zwei Sets, gleiche Query und absichtlich verschiedene Entities. Je eine abweichende Achse und eine vollständig passende Kontrolle. Ablehnungen liefern `wert` am Token, keine Seite. | Je eine Bindung auslassen. | andere |
| S5 | Tokenprüfung folgt der vorhandenen Zuordnung und liegt vor dem Lesen der Collection (Nr. 6 b, Nr. 7 c) | Rangpaare aus §6. Fake zählt Coverage und Entity-Zugriffe bei abgewiesenem Token sowie bei gültiger Folgeseite. Gültige Seite trägt den gehaltenen Coverage-Status. | Prüfung vor Workspace oder Set ziehen, erst nach Coverage ausführen oder Coverage bei gültiger Folgeseite erneut lesen. | andere |
| S6 | Acht Plätze je Dienst, Verdrängung nach Veröffentlichung (Nr. 6 a und d) | Acht Folgen über Workspaces und Sets halten. Älteste und mittlere Folge lesen, neunte veröffentlichen, danach genau die zuletzt veröffentlichten acht im Dienst und die Kontrolle im zweiten Dienst abrufen. Leere und volle Einzelseite sowie abgewiesene Erstanfrage lassen die acht bestehen. | Platz je Workspace zählen, Folge beim Lesen verjüngen, neunte Veröffentlichung abweisen oder vor Erfolg verdrängen. | andere |
| S7 | Erfolg von Reset und Restore verfällt dienstweit, Fehlschlag erhält Folgen (Nr. 6 c) | Operation × Erfolg ohne und mit State-Änderung, Fehlschlag vor Bestätigung, Wiederholung. Vor jedem erfolgreichen Aufruf Folgen aus beiden Workspaces, mehreren Sets und zweitem Dienst. Erst danach jede Seite abrufen und Entity-State, Replay-Cursor und gespeicherte Snapshots gegen ihren Verwaltungsvertrag prüfen. | Nur Folgen des zurückgesetzten Workspace löschen, nach fehlgeschlagenem Restore verfallen lassen oder beim zweiten Reset aktuellen Bestand überspringen. | andere |
| S8 | Löschen schließt auch bei erneuter Anlage mit derselben Kennung die alte Folge (Nr. 6 c) | Löschen, neu anlegen, altes Token am neuen Workspace und Token des benachbarten Workspace erneut abrufen. Bei Fehler des Löschens bleibt die alte Folge abrufbar. | Alten Eintrag samt Bindung weiterverwenden oder Folgen des ganzen Dienstes löschen. | andere |
| S9 | Folgeseite ist auch als letzte wiederholbar und lebt mit gehaltenem Stand (Nr. 6 b) | Erste Seite zur Anlage lesen. Mittlere und letzte Seite je über denselben Token erneut abrufen, auch parallel. Entity schreiben und löschen, Seiten samt `__count`, Coverage und Folge-Link vergleichen. Zwei Erstanfragen mit Folgeseiten erhalten verschiedene Kennungen. Gehaltene Kopie einschließlich Projektion, Count und Coverage bei Änderung der Eingabe. | Folge beim Seitenabruf fortschreiben, letzte Seite freigeben, gehaltene Daten durch einen aktuellen Read ersetzen oder Erstanfrage einer vorhandenen Folge zuordnen. | andere |
| S10 | 300000 Entities in W sind zulässig (Nr. 6 a) | 300000 und 300001 Treffer mit kleinem `G`, jeweils Kontrolle für FIFO und Zeitpunkt der Rangprüfung. | Grenze um eins verschieben oder rohe Entities vor Filter und Projektion zählen. | andere |
| S11 | Root bindet dieselbe Koordination an beide Dienste und dieselbe Generatorinstanz an den Mock, Builds teilen nichts (Nr. 6 e; `SPEC-139` Nr. 11 h) | Konstruktor-Fakes für gemischte Dienste, nur V4, alle Modi, zwei unabhängige Builds; Konfig-/Quelltext-Fänger bleiben für die bisherigen Zusagen wirksam. SnapshotBlaettern nur je V2-Mock mit PageSize>0; gemischte Dienste, false mit positiver Größe. | Eine zweite Instanz binden, Koordination weglassen oder bei einem unbeteiligten Modus binden. | andere |
| S12 | Direkte Konfig und Aufrufstellen der Koordination/IDs (Nr. 6 e bis g) | New: bei aktiver und inaktiver Snapshot-Fähigkeit alle Kombinationen fehlender/vorhandener Ports, keine Aufrufe. `Mit`/ID-Aufrufe je Snapshot-Erst-/Folgeseite, Kopf-/Fehlerweg, `Reset`, `Restore`, `Delete`, andere Operationen; Kontextfehler im Warten unverändert, Callbackfehler unverändert, keine späteren Ports. Zusätzlich SnapshotBlaettern=true mit PageSize=0 abweisen, false mit PageSize>0 und nil Ports annehmen. | Nil-Port bei SnapshotBlaettern=true zulassen, bei inaktivem Pfad verwenden, anderen Kontext übergeben, Callbackfehler umformen oder erneute Operation nach Fehler. | andere |
| S13 | Quelle und Form der neuen Folgenkennung (Nr. 6 g, `SPEC-114` Nr. 11) | Neuer Fänger `PagingID()` bei Zufalls-/Festgenerator, Form und unabhängiger Zähler, keine ID bei kleinen/fehlgeschlagenen/folgenden Seiten. Fake liefert fremde/fehlende Form und doppelte gehaltene Kennung; keine alte Folge geht verloren. | Vor Prüfung der Größe eine ID ziehen, bei Folgeseite ziehen, vorhandene Folge überschreiben oder fremde Form zulassen. | andere |
| S14 | Erfolgreiche Veröffentlichung erst nach Darstellung/Antwortprüfung und Kontext (Nr. 6 g), auch HEAD | Schreiber-Port setzt Fehler/Kontext an jeder Erstseiten-Ausgabe, ungültige Darstellung, Wiederholung; acht zuvor gehaltene Folgen bleiben. Erfolgreiche `GET`/`HEAD` erzeugen je eigene Folge; Kopf und leere HEAD-Ausgabe geprüft. | Frühere Folge vor erfolgreicher Ausgabe verdrängen, Kontextprüfung auslassen oder HEAD bei Publikation auslassen. | andere |
| S15 | Snapshot-Annahme liefert eigenständige Seite mit gehaltenem Coveragestatus, Position in W (Nr. 6 h; `SPEC-290` Nr. 4 b) | Fake hält/ändert Eingabe nach Veröffentlichung und angenommene Ausgabe nach Freigabe; Wiederholung bytegleich, Telemetrie T3 enthält gehaltenen Status genau einmal. Tokenposition an/über Ende und davor prüfen, keine Coverage-/Entity-Lesung. | Slice teilen, Status erneut lesen oder T3 weglassen, Position am Ende annehmen. | andere |
| S16 | Mit gewährt exklusiven Zugriff und gibt bei jedem Rückweg frei; Fehler im Warten ohne Callback, Callbackfehler unverändert; Nr. 6 e. | Nil-Argumente, abgebrochener ctx vor/während Warten; erster Callback hält über übergebenen Fake, zweiter Eintritt vor/nach Freigabe beobachtet; Callbackfehler/Erfolg, Wiederaufruf nach Freigabe; bestätigte Operation bleibt wirksam. Wirkung rot in 20/20 Läufen. | Callback bei Abbruch rufen, Exklusivität/Freigabe lösen, Fehler umformen oder bestätigten Zustand zurückrollen. | nebenläufig |
| S17 | Prozessende verwirft Folgen; der nächste Build startet leer. | Binary neu starten mit denselben persistenten Daten, alle vorherigen Tokens ungültig, neuer Abruf normal; getrennte Builds. | Zustand persistieren/über Builds teilen. | andere |
| S18 | Rang und Optionsverträglichkeit der Modislices bleiben wirksam. | Alle Paare in §6, beide Textreihenfolgen, Modus × Option × Ressource, Duplikat und unbekannter Wert; Offset-/Cursor-Fänger. | Ränge vertauschen oder unzulässigen Optionswert akzeptieren. | andere |
| S-Paging | Wenn B schon geliefert ist, strukturelle W und eigenständige Kopie (`SPEC-177` Nr. 6 i) | Direkte Veröffentlichung und Seitenübernahme: nil/leer mit freier Kapazität, mutierte Eingabe und Ausgabe; je W-Position nichtleere Erweiterung mit gültiger, fremder und zyklisch verschachtelter Kindform; acht vorhandene Folgen und versuchte neunte, danach gültige Veröffentlichung | Nichtleere Liste still annehmen, nur erstes Element prüfen, leeren Slice mit Eingabe teilen, vor vollständiger Prüfung verdrängen | andere |
| N1 | Erste und folgende Seite zwischen Erwerb vor `Workspaces.Get` und Workspace-/Set-Prüfung, parallel zu Delete/Neuanlage: Der gesamte Lesevorgang ordnet sich vor oder nach dem bestätigten Wechsel; keine vorher bestätigte alte Workspace-Instanz liefert eine Folge der neuen Instanz (Nr. 6 f). | Fakes an `Workspaces.Get`, Modell-Port und Delete-Commit, beide Ordnungen, alte und neue Bindung prüfen. Mutation „Sperre erst nach Workspace.Get erwerben“. Je Operation/Seite beide Ordnungen, Wirkung rot in 20/20 Läufen. | Sperre erst nach Workspace.Get erwerben. | nebenläufig |
| N2 | Erste Seite zwischen Lesen des Bestands und Veröffentlichung, parallel zu Reset/Restore/Löschen: Keine Folge aus dem vorigen Bestand überlebt den bestätigten Zustandswechsel. Eine danach veröffentlichte Folge enthält den neuen Stand. | Halt im Entity-Fake vor Herausgabe des alten Stands. `Reset` und `Restore` sowie Löschen mit anschließender Wiederanlage parallel anstoßen. Je nach Ordnung die Veröffentlichung vor dem Commit oder den verworfenen alten Stand nach dem Commit beobachten. Alte und neue Folgeseite getrennt abfragen. Je Operation/Seite beide Ordnungen, Wirkung rot in 20/20 Läufen. | Sperre nach Bestandslesung vor Veröffentlichung freigeben. | nebenläufig |
| N3 | Erste Seite zwischen Darstellung/Antwortprüfung und Veröffentlichung, parallel zum Verfall: Vor erfolgreicher Darstellung keine Veröffentlichung/Verdrängung, danach in derselben Ordnung; Abbruch vor Veröffentlichung erhält alte Folgen (Nr. 6 g). | Schreiber-Fake hält und liefert Fehler, ungültige Darstellung oder Erfolg; Kontext an der Haltestelle beenden. Verfalloperation konkurriert. Mutation „vor Schreiber veröffentlichen“ oder „Sperre vor Veröffentlichung freigeben“. Je Operation/Seite beide Ordnungen, Wirkung rot in 20/20 Läufen. | Vor Schreiber veröffentlichen oder Koordination vor Publikation freigeben. | nebenläufig |
| N4 | Folgeseite zwischen Prüfen der Bindung und Übernehmen der gehaltenen Seite: Eine einmal angenommene Seite enthält Daten und Link aus derselben Folge. Nach Verfall gewinnt der Tokenfehler. | Ausgabe-Fake hält nach Annahme. Bei der Mutation der Bindungs-/Kopiergrenze hält zudem ein übergebener Mit-Fake nach Rückkehr des ersten Callbacks und vor Freigabe des nächsten, so dass eine getrennte zweite Annahme den Verfall beobachten würde. Währenddessen nach Vorgang Reset, Restore, Löschen oder Verdrängung den neuen Abruf abweisen. Danach den gehaltenen Abruf beenden und Inhalt vergleichen. Je Operation/Seite beide Ordnungen, Wirkung rot in 20/20 Läufen. | Bindungsprüfung und Übernahme trennen. | nebenläufig |
| N5 | Reset/Restore/Löschen zwischen Commit und Bekanntgabe des Verfalls: Bestätigter Workspace-Zustandswechsel und Verfall bilden einen geordneten Übergang. Fehler am Commit lässt Folgen bestehen. | Transaktions-Fake hält nach dem dauerhaften Commit vor seiner Rückkehr. Parallel eine erste und eine folgende Seite anstoßen. Die Fortsetzung vor und nach Freigabe an einem Haltepunkt der Koordination beobachten. Eine vor der Invalidierung freigegebene Annahme aus dem alten Bestand darf einem bereits bestätigten Übergang nicht nachfolgen. Ein zweiter Lauf lässt den Commit fehlschlagen und bestätigt die Wiederholung der Folge. Je Operation/Seite beide Ordnungen, Wirkung rot in 20/20 Läufen. | Nach bestätigtem Commit vor Verfall freigeben bzw. Fehler als Erfolg behandeln. | nebenläufig |
| N6 | Bestätigtes Delete zwischen Verfall und Audit/Cleanup, parallel zum erneuten Abruf: Freigabe vor Audit/Cleanup; ein letzterer Fehler nimmt Verfall nicht zurück (Nr. 6 f). | Audit- oder Wartungsfake hält, Abruf der alten Folge liefert bereits `ODR-E6005`; Kontrolle für fehlgeschlagenen Delete-Port; Mutation „Verfall nach Cleanup“ oder „Freigabe nach Cleanup“. Je Operation/Seite beide Ordnungen, Wirkung rot in 20/20 Läufen. | Verfall nach Cleanup verlegen oder Freigabe nach Cleanup. | nebenläufig |
| N7 | Neunte und weitere parallele Veröffentlichungen zwischen Belegen und Verdrängen: Höchstens acht Folgen je Dienst sind gleichzeitig erreichbar, die zuletzt veröffentlichten belegen die Plätze. | Mit Barriere erste Seiten aus mehreren Workspaces gleichzeitig starten; am übergebenen Mit-Fake nach Callback-Rückkehr freigegebene Veröffentlichungen und bei getrennter Belegung den weiteren Eintritt beobachten. Wiederholanfragen ausführen und die Zahl erreichbarer Folgen zum jeweiligen Stand auswerten. Kein Zugriff liest Daten einer fremden Folge. Je Operation/Seite beide Ordnungen, Wirkung rot in 20/20 Läufen. | Slotbelegung und FIFO-Verdrängung nicht unter derselben Ordnung. | nebenläufig |

## 4. Trigger

**Start** (`next` → `in-progress`): [slice-v2-paging-cursor](../in-progress/slice-v2-paging-cursor.md) liegt auf `main` in `done/`; die Cursor-Zwischenstufe und ihre Fänger sind geliefert. Der Vertrag der Snapshot-Fähigkeit einschließlich Koordination, Konfig-/Root-Bindung und Raster liegt auf `main`. Die gemeinsame Bootstrap-, Mock-/Modell- und Workspace-Basis wird beim Start abgeglichen. Der Planner setzt die Marke vor Code.

~~~groessenmarke
pfad: src/hexagon/model/paging_folgen.go
pfad: src/hexagon/model/paging_folgen_test.go
pfad: src/hexagon/ports/support/support.go
pfad: src/hexagon/ports/support/support_test.go
pfad: src/hexagon/ports/support/paging_koordination.go
pfad: src/hexagon/ports/support/supporttest/fest.go
pfad: src/hexagon/ports/support/supporttest/fest_test.go
pfad: src/hexagon/ports/support/supporttest/vertrag.go
pfad: src/adapters/driven/clock/clock.go
pfad: src/adapters/driven/clock/clock_test.go
pfad: src/hexagon/services/mock/mock.go
pfad: src/hexagon/services/mock/lesen.go
pfad: src/hexagon/services/mock/blaettern.go
pfad: src/hexagon/services/mock/paging_snapshot.go
pfad: src/hexagon/services/mock/fakes_test.go
pfad: src/hexagon/services/mock/zustand_test.go
pfad: src/hexagon/services/mock/kein_zustand_test.go
pfad: src/hexagon/services/mock/lesen_pflichten_test.go
pfad: src/hexagon/services/mock/lesen_ablauf_test.go
pfad: src/hexagon/services/mock/paging_snapshot_test.go
pfad: src/hexagon/services/mock/paging_snapshot_fenster_test.go
pfad: src/hexagon/services/workspace/verwaltung.go
pfad: src/hexagon/services/workspace/reset.go
pfad: src/hexagon/services/workspace/wiederherstellen.go
pfad: src/hexagon/services/workspace/loeschen.go
pfad: src/hexagon/services/workspace/fakes_test.go
pfad: src/hexagon/services/workspace/zustand_test.go
pfad: src/hexagon/services/workspace/reset_test.go
pfad: src/hexagon/services/workspace/wiederherstellen_test.go
pfad: src/hexagon/services/workspace/loeschen_test.go
pfad: src/hexagon/services/workspace/paging_fenster_test.go
pfad: src/bootstrap/version.go
pfad: src/bootstrap/wurzel.go
pfad: src/bootstrap/paging_koordination.go
pfad: src/bootstrap/paging_koordination_test.go
pfad: src/bootstrap/wurzel_test.go
pfad: src/bootstrap/version_wahl_test.go
pfad: src/bootstrap/admin_workspaces_test.go
pfad: tests/e2e/stufe_v2_paging_test.go
pfad: tests/e2e/stufe_v2_paging_snapshot_test.go
pfad: tests/integration/v2_rundlauf_test.go
produktcode: 650
fakes: 1
~~~

**Bedingter Umfang S-Paging:** Liegt [`slice-expand-schreiber`](slice-expand-schreiber.md) bereits in `done/`, zählt der direkte Struktur-/Kopie-Fänger hier als zusätzliche andere Zeile und beansprucht erwartete ca. 20 Produktcodezeilen in den genannten PagingFolgen-Pfaden. Liegt B bei der Integration erst danach, entfernt der Planner S-Paging vor der Startmarke aus der Zähltabelle; die ausdrücklich angenommene Sendung an B trägt dort B-Paging. Der tatsächliche erste gemeinsame Stand wird bei gleichzeitig laufenden Slices vor Code geordnet. Die übrigen Größen- und Pfadwerte werden am tatsächlichen Snapshot-Start abgeglichen.

**Größenmarke und Schnitt:** Die Metrik summiert Einfügungen und Löschungen aus `git diff --numstat <Basis>..<letzter Commit des Slice>` über alle Blockpfade, Tests eingeschlossen. Die vorläufige Rechnung nach `SPEC-128` Nr. 1 ergibt 17 Zeilen andere und 8 nebenläufig, 650 Produktcodezeilen (Modell/Koordination/Ports ca. 235, Kennungsadapter 45, Mock 200, Workspace 100, Root 70) und einen neuen Koordinations-Fake. Schätzung 2890, vorläufige Marke 4000. Der gesamte Modi-Umfang überschreitet die Schnittgrenze bereits vor der Produktcode-Schätzung. Cursor ist als separat nutzbare Collection-Lieferung vor Code abgetrennt.

Für den Snapshot-Rest bleibt die Schnittfrage bestehen. Der gehaltene Stand und seine Publikation/Annahme, der dienst- und workspacebezogene Verfall samt Ordnung und die gemeinsame Root-Bindung benutzen denselben Zustand und dieselben Schlüssel-/Sperrgrenzen. Kein Teil davon liefert eine vollständige Snapshot-Collection nach dem Vertrag ohne die übrigen. Ein internes Modell- oder Root-Stück wäre eine Schichtteilung; eine Lieferung ohne Verfall könnte alte Daten nach Reset/Restore/Delete ausgeben, eine ohne die Ordnung könnte dieselbe Zusage unter Nebenläufigkeit brechen. Eine Lieferung bloß eingeschränkter Snapshot-Collections entspräche weder dem Bedarf noch den Randformen. Der Planner prüft Schätzung und den Grund der Unteilbarkeit erneut auf der Startbasis und dokumentiert ihn vor Code; die Überschreitung ist kein Grund für einen fehlenden Fänger (`SPEC-128` Nr. 12).

**Rückführungen:** `in-progress` → `next` bei einer abtrennbaren Lieferung, die vor dem Start noch nicht erkannt war; `in-progress` → `open` bei einer Randform ohne Vertragsort.

## 5. Closure-Trigger

DoD vollständig, Review und Verifikation ohne offenes HIGH oder MEDIUM, `make gates` grün, Closure-Notiz mit Lerneintrag in §7.

## 6. Risiken und offene Punkte

- **Vorgänger:** Der Cursor-Slice trägt F1 und die Cursor-Zwischenstufe. **Ausgang:** offen, Planner. Seine Closure und der auf main präzisierte Snapshot-Fähigkeitsvertrag sind Startbedingungen.

**Vertrag:** `SPEC-177` Nr. 1 e und 5 bis 9. Nr. 6 a bindet die feste Grenze von acht je V2-Dienst, Nr. 6 b und 7 c die Aufnahme eines Folgetokens, Nr. 6 c und d den Verfall und seine Ordnung. Die Workspace-Zuordnung und ihr Fehlerrang kommen aus `SPEC-195` Nr. 3, 5 und 8 sowie `SPEC-196` Nr. 2. `SPEC-129` Nr. 4, 9 bis 11 und 16 bindet Anlage, Löschen, Reset und Restore des Workspace.

**Raster Operation × Argumentart** (`AGENTS.md` §3.16); die Entscheidungen stehen in §1 und im Vertrag, die Zeilen haben je den Fänger der letzten Spalte:

| Operation × Argumentart | Entscheidung | Fänger |
|---|---|---|
| Collection lesen × `paging` fehlend / `snapshot` / `cursor` / `offset` / leer / unbekannt / andere Schreibweise (`Snapshot`) | Vorgabe `offset` / angenommen / angenommen / angenommen / Fehler / Fehler / Fehler (Name und Wert kleingeschrieben) | Test je Wert; S1,S18 |
| Wechsel zur Ausführung × `snapshot` und `cursor` auf einer Collection | Cursor ist geliefert (Nr. 5), Snapshot wird nach Nr. 6 und der Zwischenstufe Nr. 4 a zusätzlich aktiv | Am Binary beide Werte ohne und mit Folgetoken, einschließlich Fehler bei syntaktisch ungültiger Option; S1,S2 |
| Folge lesen × Token fehlt / leer / fremd / verfallen / abgeschnitten | Ohne Token beginnt die erste Seite. Ein leerer Token-Wert ist `wert` nach `SPEC-177` Nr. 1 a. Fremde, verfallene und abgeschnittene Token sind `ODR-E6005` nach Nr. 7 c; die kanonische Form-/Prüfsummen-/Bindungsprüfung aus der Cursor-Lieferung bleibt, zu Snapshot tritt die Prüfung der gehaltenen Folge hinzu | Test je Form und Modus; S3,S4,S5 |
| Folgeseite × Seitengröße geändert in der URL | Token gewinnt nicht: abweichende Option ist ein Fehler | Test; S3 |
| `/$count`, Einzel-Entity × `paging` | `paging` ohne Wirkung auf die Zahl; auf Einzel-Entity Kompatibilitätsfehler | Test; S2,S18 |
| `snapshot` × `$top`/`$skip`; `cursor` × `$orderby`/`$top`/`$skip` | Kompatibilitätsfehler | Test je Paar; S18 |
| Leeres Ergebnis × jeder Modus | gültig leer, Kopf trägt den Modus | Test; S2 |
| Konfig Mock × `Paging` / `PagingIDs` fehlen oder vorhanden, SnapshotBlaettern aktiv oder inaktiv | Beide bei aktiver Snapshot-Fähigkeit Pflicht, sonst optional und unbenutzt; true bei PageSize=0 und fehlende Ports bei aktivem Dienst: `ErrUngueltig` ohne Port (`SPEC-177` Nr. 6 e) | Kreuzprodukt, New- und Root-Fänger; S11,S12 |
| Konfig Workspace × Koordination fehlt oder vorhanden | Ohne Koordination bestehender Ablauf, mit Koordination drei geordnete Operationen (`SPEC-129` Nr. 11 e, `SPEC-177` Nr. 6 f) | Je Operation und Fehlerweg, auch Create/Get/List ohne Koordination; S7,S8,S12 |
| Koordination `Mit` × fehlender/abgebrochener `ctx`, fehlender Callback, Abbruch beim Warten / im Callback / nach Commit | Programmfehler bzw. unveränderter Kontextfehler ohne Callback; im Callback sein Ergebnis, nach bestätigtem Verwaltungs-Commit Verfall vor Freigabe (`SPEC-177` Nr. 6 e und f) | Fake-Halt, Callback- und Portzahl, Fehlerkette, Wiederholung nach Freigabe; S12,S16,N5 |
| Erstanfrage × W leer / G-1 / G / G+1 / 300000 / 300001 und GET/HEAD | Kein Platz bis G, neue Folge darüber bis Grenze, sonst `option`; bei HEAD gleiche Veröffentlichung ohne Body (`SPEC-177` Nr. 6 a, g; `SPEC-198` Nr. 5) | Kreuzprobe, Belegung/FIFO an Grenzen; S2,S6,S10,S14 |
| Erstanfrage × Kennung leer/fremde Form/doppelt gehalten/gültig | `ODR-E9001` bei Fehler, keine Änderung, gültig nach Darstellung veröffentlichen (`SPEC-177` Nr. 6 g, `SPEC-114` Nr. 11) | Fake-Kennung, bekannte Folgen vorher/nachher; S13,S14 |
| Folgeseite Snapshot × Position negativ / gültig / an oder hinter W | `ODR-E6005` / angenommene eigenständige Seite / `ODR-E6005` (`SPEC-177` Nr. 6 h und 7 c) | Je Form, keine erneute Coverage, Entity-Lesung oder ID; S3,S4,S5,S15 |
| Abbruch des Clients nach veröffentlichter Seite | Die Folge bleibt nach `SPEC-177` Nr. 6 a und c bis Verfall. | Nach Abbruch dieselbe Seite erneut abrufen.; S9,S14 |
| Wiederholung der ersten Seite | W erneut bilden und bei mehr als `G` eine eigene Folge nach Nr. 6 a und b veröffentlichen. | Je W mit und ohne Folgeseite.; S6,S9,S13 |
| Record, Replay, Hybrid | Aufzeichnung unverändert (Match-Key trägt die Query); Hybrid mit V2 liegt hinter `welle-odata-v2-hybrid-funktionen` ([Roadmap](../in-progress/roadmap.md)) | vorhandene Tests; S1,S11 |

**Zusatztabelle** (`AGENTS.md` §3.16, Zusagen, die vom Modus abhängen; je Modus und je Paar von Verstößen eine Zeile mit Fänger):

| Zusage (Ort) | `offset` | `snapshot` | `cursor` | Fänger |
|---|---|---|---|---|
| Kopf `X-SF-Paging` auf erster Seite, Folgeseite, leerem Ergebnis (`SPEC-177` Nr. 8) | `offset` | `snapshot` | `cursor` | Test Schleife Modus × Seite; Mutation „Kopf nur auf der ersten Seite“; S2 |
| Folgeseite sieht ein Schreiben zwischen zwei Seiten (Nr. 4 bis 6) | ja (liest neu) | nein (gehaltene Folge) | ja hinter der Position, nein davor | Test je Modus mit Anlegen vor und hinter der Position und Löschen; S9 |
| `$top`, `$skip`, `$orderby` (Nr. 1 e) | gültig | `$top`/`$skip` `option` | `$orderby`/`$top`/`$skip` `option` | Test je Paar; S18 |
| `__count` auf jeder Seite (Nr. 4 bis 6) | Treffer des Filters | Länge von W (gehalten) | Treffer des Filters zur Zeit der Anfrage | Test auf Seite 1 und 2; S9 |
| Token eines anderen Modus (Nr. 7 c) | `ODR-E6005` | `ODR-E6005` | `ODR-E6005` | Schleife über alle Paare (3 mal 2); S3 |

**Raster Snapshot-Operation × Randform** (`AGENTS.md` §3.16). Jede Zelle benennt das geltende Urteil und seinen Ort.

| Operation | Fehlende oder leere Angabe | Unbekannter oder fremder Wert | Abbruch oder Fehler | Wiederholung |
|---|---|---|---|---|
| Erste Seite bilden | Ohne Token erste Seite (Nr. 6 a), leerer Wert siehe Nr. 1 a. Ohne Workspace-Header `ODR-E5003` (`SPEC-195` Nr. 5). | Workspace und Set nach `SPEC-195` Nr. 8 und `SPEC-196` Nr. 2. | Fehlgeschlagene Erstanfrage hält und verdrängt nichts (Nr. 6 a). | W erneut ermitteln, ggf. eigene Folge halten (Nr. 6 b). |
| Folgeseite lesen | Ohne Token Erstanfrage (Nr. 6 a); leerer Wert ist `wert` (Nr. 1 a). | Nach erfolgreicher Zuordnung verfallene, unbekannte oder an anderen Workspace oder anderes Set gebundene Folge: `wert` am Token (Nr. 6 b, 7 c). | Angenommene Seite verbraucht keine Folge; Verfall und Annahme sind geordnet (Nr. 6 b und d). | Mittlere und letzte Seite bleiben bei gültiger Folge identisch (Nr. 6 b). |
| Reset | Workspace-ID nach `SPEC-129` Nr. 10 b. Tokens sind kein Argument dieser Operation. | Unbekannter Workspace nach `SPEC-129` Nr. 10 b; kein Verfall (Nr. 6 c). | Fehler vor Bestätigung lässt Folgen bestehen (Nr. 6 c). | Jeder Erfolg wirkt dienstweit auf die gerade gehaltenen Folgen (Nr. 6 c). |
| Restore | Workspace- und Snapshot-ID nach `SPEC-129` Nr. 16. Tokens sind kein Argument dieser Operation. | Workspace und Snapshot nach `SPEC-129` Nr. 16; ohne bestätigten Restore kein Verfall (Nr. 6 c). | Fehler vor Bestätigung lässt Folgen bestehen (Nr. 6 c). | Jeder Erfolg wirkt dienstweit, Replay-Cursor bleiben nach `SPEC-129` Nr. 16. |
| Löschen | Workspace-ID nach `SPEC-129` Nr. 9 b. Tokens sind kein Argument dieser Operation. | Workspace nach `SPEC-129` Nr. 9 b; ohne erfolgreiches Löschen kein Verfall (Nr. 6 c). | Bestätigung entscheidet; Verfall vor Freigabe, Audit und Blob-Bereinigung, auch bei deren Fehlschlag oder inzwischen beendetem Kontext (Nr. 6 f; `SPEC-129` Nr. 9). | Spätere Neuanlage verwendet keine frühere Folge (Nr. 6 c). |
| Verdrängung oder Prozessende | Gilt nicht: die Zahl der Folgen ist fest, der Prozess hat kein zusätzliches Eingabeargument (Nr. 6 a und c). | Gilt nicht: beide Auslöser werden im Prozess entschieden (Nr. 6 a und c). | Vor einer erfolgreichen Veröffentlichung erfolgt keine Verdrängung (Nr. 6 a); Prozessende lässt alle Folgen des Prozesses verfallen (Nr. 6 c). | Die nächste erfolgreiche Veröffentlichung wählt wieder die älteste noch gehaltene Folge (Nr. 6 a). |

**Zusatztabelle zur Rangfolge am Snapshot-Token.** Die jeweils späteren Prüfungen und Ports werden mitgezählt. Erfolgs-Kontrollen verwenden denselben Service, Workspace und dasselbe Set wie die erste Seite.

| Früherer Verstoß oder Entscheidung | Zugleich späterer Verstoß | Urteil und Ort | Fänger |
|---|---|---|---|
| Route ohne Dienst | Token syntaktisch ungültig oder unbekannt | `ODR-E5005` (`SPEC-195` Nr. 3 b) | Paar je Tokenform; S12,S18 |
| Workspace-Header fehlt, leer oder mehrfach | Ungültige URL oder unbekanntes Token | `ODR-E5003` (`SPEC-195` Nr. 3 c, 5) | Produkt der Header- und Tokenformen; S12,S18 |
| URL mit ungültigem, leerem, zu langem oder doppeltem Token-Segment | Workspace unbekannt oder vom falschen Dienst | Leserfehler nach `SPEC-177` Nr. 1 a und d und `SPEC-195` Nr. 3 d. Ursachen `wert`, `zu_lang`, `option_doppelt`. | Paar je Ursache und je Workspace-Zustand; S12,S18 |
| Methode unzulässig | Token syntaktisch lesbar, Folge unbekannt | Methodenfehler nach `SPEC-195` Nr. 3 e und 7 | Nicht zugelassene Methode und gültiges `GET` als Kontrolle; S12,S18 |
| Workspace fehlt im Repository oder gehört einem anderen Dienst | Token syntaktisch lesbar, Folge unbekannt | `ODR-E7001` oder `ODR-E5004` (`SPEC-195` Nr. 3 f, 8) | Paar je Workspace-Zustand; S5,S18 |
| Metadaten fehlen oder sind ungültig, Set fehlt | Token syntaktisch lesbar, Folge unbekannt | `ODR-E6004` oder `ODR-E6008` (`SPEC-195` Nr. 3 g, 9, `SPEC-196` Nr. 2) | Paar je früherem Verstoß; S5,S18 |
| Workspace und Set existieren und gehören zum gewählten Dienst | Folge ist unbekannt, verfallen oder an anderen Workspace oder an anderes vorhandenes Set gebunden; Coverage unvollständig | `ODR-E6005`, `wert` am Token, kein Coverage- oder Entity-Aufruf (Nr. 6 b, 7 c) | Schleife über die vier Folgefehler; strikte Coverage als spätere Ursache; S3,S4,S5 |
| Snapshot-Erstanfrage hat keinen Token | W über 300000, aber Fehler beim Lesen oder Filtern | Der frühere Workspace-/Coverage-/Entity-/Filterfehler aus `SPEC-195` bis `SPEC-197` bleibt maßgebend (Nr. 6 a) | Test mit zu großem Ausgangsset und Port-/Filterfehler sowie Kontrolle mit gültigem großem W; S10,S18 |

**Nebenläufigkeit der gehaltenen Folgen** (Nr. 6 d, `AGENTS.md` §3.10). Der Fänger hält an einer Station im übergebenen Fake (Lesen des Bestands, Ausgabe der Seite, Bestätigung der Workspace-Transaktion) und gibt die Gegenoperation kontrolliert frei. Bei einem internen Commitfenster ohne direkt erreichbaren Haltepunkt beobachtet ein Zustands-Fänger das vollständige Ergebnis der konkurrierenden Operation. Reine Zeitannahmen zählen nicht als Beleg.

| Fenster und Seite | Erwartung | Wirkungs-Fänger |
|---|---|---|
| Erste und folgende Seite zwischen Erwerb vor `Workspaces.Get` und Workspace-/Set-Prüfung, parallel zu Delete/Neuanlage | Der gesamte Lesevorgang ordnet sich vor oder nach dem bestätigten Wechsel; keine vorher bestätigte alte Workspace-Instanz liefert eine Folge der neuen Instanz (Nr. 6 f). | Fakes an `Workspaces.Get`, Modell-Port und Delete-Commit, beide Ordnungen, alte und neue Bindung prüfen. Mutation „Sperre erst nach Workspace.Get erwerben“.; N1 |
| Erste Seite zwischen Lesen des Bestands und Veröffentlichung, parallel zu Reset/Restore/Löschen | Keine Folge aus dem vorigen Bestand überlebt den bestätigten Zustandswechsel. Eine danach veröffentlichte Folge enthält den neuen Stand. | Halt im Entity-Fake vor Herausgabe des alten Stands. `Reset` und `Restore` sowie Löschen mit anschließender Wiederanlage parallel anstoßen. Je nach Ordnung die Veröffentlichung vor dem Commit oder den verworfenen alten Stand nach dem Commit beobachten. Alte und neue Folgeseite getrennt abfragen.; N2 |
| Erste Seite zwischen Darstellung/Antwortprüfung und Veröffentlichung, parallel zum Verfall | Vor erfolgreicher Darstellung keine Veröffentlichung/Verdrängung, danach in derselben Ordnung; Abbruch vor Veröffentlichung erhält alte Folgen (Nr. 6 g). | Schreiber-Fake hält und liefert Fehler, ungültige Darstellung oder Erfolg; Kontext an der Haltestelle beenden. Verfalloperation konkurriert. Mutation „vor Schreiber veröffentlichen“ oder „Sperre vor Veröffentlichung freigeben“.; N3 |
| Folgeseite zwischen Prüfen der Bindung und Übernehmen der gehaltenen Seite | Eine einmal angenommene Seite enthält Daten und Link aus derselben Folge. Nach Verfall gewinnt der Tokenfehler. | Ausgabe-Fake hält nach Annahme. Bei der Mutation der Bindungs-/Kopiergrenze hält zudem ein übergebener Mit-Fake nach Rückkehr des ersten Callbacks und vor Freigabe des nächsten, so dass eine getrennte zweite Annahme den Verfall beobachten würde. Währenddessen nach Vorgang Reset, Restore, Löschen oder Verdrängung den neuen Abruf abweisen. Danach den gehaltenen Abruf beenden und Inhalt vergleichen.; N4 |
| Reset/Restore/Löschen zwischen Commit und Bekanntgabe des Verfalls | Bestätigter Workspace-Zustandswechsel und Verfall bilden einen geordneten Übergang. Fehler am Commit lässt Folgen bestehen. | Transaktions-Fake hält nach dem dauerhaften Commit vor seiner Rückkehr. Parallel eine erste und eine folgende Seite anstoßen. Die Fortsetzung vor und nach Freigabe an einem Haltepunkt der Koordination beobachten. Eine vor der Invalidierung freigegebene Annahme aus dem alten Bestand darf einem bereits bestätigten Übergang nicht nachfolgen. Ein zweiter Lauf lässt den Commit fehlschlagen und bestätigt die Wiederholung der Folge.; N5 |
| Bestätigtes Delete zwischen Verfall und Audit/Cleanup, parallel zum erneuten Abruf | Freigabe vor Audit/Cleanup; ein letzterer Fehler nimmt Verfall nicht zurück (Nr. 6 f). | Audit- oder Wartungsfake hält, Abruf der alten Folge liefert bereits `ODR-E6005`; Kontrolle für fehlgeschlagenen Delete-Port; Mutation „Verfall nach Cleanup“ oder „Freigabe nach Cleanup“.; N6 |
| Neunte und weitere parallele Veröffentlichungen zwischen Belegen und Verdrängen | Höchstens acht Folgen je Dienst sind gleichzeitig erreichbar, die zuletzt veröffentlichten belegen die Plätze. | Mit Barriere erste Seiten aus mehreren Workspaces gleichzeitig starten; am übergebenen Mit-Fake nach Callback-Rückkehr freigegebene Veröffentlichungen und bei getrennter Belegung den weiteren Eintritt beobachten. Wiederholanfragen ausführen und die Zahl erreichbarer Folgen zum jeweiligen Stand auswerten. Kein Zugriff liest Daten einer fremden Folge.; N7 |

- Feste Dienstgrenze, bindender Workspace und Set, Wiederholung und Verfall — **Ausgang:** entschieden in `SPEC-177` Nr. 6 und 7. Der aufgelöste Workspace und das Set sind Voraussetzung jeder Snapshot-Folgeseite.
- **Fänger und Mutationsklassen:** §3 führt S1–S18 und N1–N7 mit Mutation und Klasse. Die sieben Fenster der Nebenläufigkeits-Tabelle stehen einzeln in N1–N7; je betroffener Operation und Seite beide Ordnungen und ein Wirkungs-Fänger ohne Zeitannahme, Mutation rot in 20/20 Läufen. S16 fängt die Exklusivität und Abbruch beim Warten ebenfalls nebenläufig. Das Fehlen der Sperre zusätzlich je eigenem Race-Prozess.
- Speicher einer großen Folge (300 000 Sätze) — **Ausgang:** entschieden (Architect, 2026-12-03): akzeptiertes Negativ mit Maß in `SPEC-177` *Ungeprüft* (c). Registriert sind höchstens acht Folgen mit je 300000 Entities. Ein größeres Ergebnis ist `option` (Nr. 6 a). Der tatsächliche Speicherverbrauch bleibt ungeprüft.
- Folge im Betrieb im Handbuch — **Ausgang:** offen.

- Direkte W-Veröffentlichung am gemeinsamen B-/Snapshot-Stand — **Ausgang:** entschieden (`SPEC-177` Nr. 6 i). Fehlend/nil oder leer zulässig; jede nichtleere Erweiterung unabhängig von Kindform `ErrUngueltig`, vor Publikation und Verdrängung; Wiederholung und Kopierbesitz auf Eingabe- und Ausgabeseite. Falls [`slice-expand-schreiber`](slice-expand-schreiber.md) vorhanden, S-Paging am tatsächlichen `PagingFolgen`-Pfad in den Planner-Messblock aufnehmen; andernfalls übernimmt dessen §1 den Fänger B-Paging. Spätere verbundene W8-Ausführung übernimmt die gültige eine Ebene mit eigenständigen Kopien, Tiefenabweisung und eigenem Fänger/Rangvertrag.

## 7. Closure-Notiz

*Wird bei der Closure gefüllt.*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** Berührt ist allein der Default `*`. **Vorgelagert — offene Beobachtungen sichten:** Der Planner zählt beim Start erneut. Auf b693a206 relevant: BEO-REPO/nebenlaeufiger-lauf-nur-im-glueck-gruen (27), fanger-endet-an-der-speichergrenze-des-containers (2), bedingter-blockpfad-zaehlt-fremde-zeilen (7), schaetzformel-unterschaetzt-werkzeug-mit-prozessen (3), dienst-erfuellt-den-port-ohne-bindung (2), form-eines-behobenen-flackerns-steht-in-weiteren-tests (3), folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch (9). Alle berührten Sub-Areas GF.
