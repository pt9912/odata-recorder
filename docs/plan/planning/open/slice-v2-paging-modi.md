# Slice slice-v2-paging-modi: `paging=snapshot` und `paging=cursor` mit Kopf `X-SF-Paging`

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese Datei liegt (`open/`, `next/`, `in-progress/`, `done/`); er wechselt nur durch `git mv`, siehe Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.

**Welle:** [welle-odata-v2-iam](../welle-odata-v2-iam.md), Bedarf-Schritt 2 (nach [`slice-v2-paging`](../in-progress/slice-v2-paging.md)).

**Bezug:** [LH-FA-17](../../../../spec/lastenheft.md#lh-fa-17--weitere-odata-versionen-kann) Zusage d, `LH-FA-09`, `LH-FA-10`, `LH-QA-02`, `LH-QA-05`, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-177` Nr. 1 e, 5 bis 8 (Verträglichkeit, `cursor`, `snapshot`, Token, Kopf) · `SPEC-129` Nr. 11 e (Ordnung gegen Workspace-Verwaltung) · `SPEC-174` Nr. 3 (`option` vom Mock) · `SPEC-168` (Folge-Link) · `SPEC-170` Nr. 2, 3 · `SPEC-173` Nr. 4, 11 (Optionen) · `SPEC-195` Nr. 3, 5 und 8, `SPEC-196` Nr. 2, 5 und 10 (Zuordnung, Rang und Collection im Mock) · `SPEC-201` (Kataloge) · `LH-FA-17.a`.

**Verantwortlich:** —

**Autor:** pt9912 (Architect-Lauf, Bedarf von open-iam). **Datum:** 2026-12-03.

---

## 1. Ziel und Abgrenzung

**Ziel:** Ein V2-Dienst im Modus `mock` nimmt `paging=snapshot` und `paging=cursor` an und bedient sie; jede Collection-Antwort nennt den Modus im Kopf `X-SF-Paging`; wer `__next` unverändert folgt, erhält jede Entität genau einmal.

**Bedarf** (Beleg, `/Development/open-iam/spec/specification.md`): SPEC-505 Nr. 5 (`paging=snapshot`, bei `User` `paging=cursor`; `__next` unverändert folgen; „außer bei `User` muss jede erste Antwort `X-SF-Paging: snapshot` tragen; fehlt der Kopf oder nennt er `offset`, gilt die Entität als nicht lesbar“; fehlende, doppelte, fremde Folgeseite verwirft das Ergebnis), SF-E2E-003 und SF-E2E-004.

**Entscheidungen des Architect.** W7 steht in `SPEC-177`. `__next` ist absolut und trägt die übrigen Query-Segmente bytegleich. `X-SF-Paging` gibt den Modus auf erfolgreichen V2-Mock-Collections aus. `cursor` setzt hinter dem zuletzt ausgegebenen Schlüssel fort. Die Verträglichkeit der Optionen gilt nach Nr. 1 e.

**Gehaltener Stand.** Jede Snapshot-Folge ist an den aufgelösten Dienst, Workspace und das aufgelöste Set gebunden. Die acht Plätze je V2-Dienst gelten gemeinsam für alle seine Workspaces und Sets. Die neunte Veröffentlichung verdrängt die älteste noch gehaltene Folge. Jede Folgeseite ist wiederholbar, auch die letzte. Ein erfolgreicher Reset oder Restore lässt alle Folgen des Dienstes verfallen. Ein erfolgreiches Löschen lässt die Folgen des betroffenen Workspace verfallen. Nr. 6 regelt die Ordnung gegen laufende Seitenausgaben und die erneute Anlage eines Workspace mit derselben Kennung. Offset und Cursor behalten ihre Token-Regel aus Nr. 7.

**Übernimmt** von [`slice-v2-paging`](../in-progress/slice-v2-paging.md) den Wechsel von der Offset-Lieferstufe zu ausführbaren `snapshot`- und `cursor`-Collections nach `SPEC-177` Nr. 4 a, 5 und 6.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Seitengröße, `customPageSize`, Leser `$skiptoken` — [`slice-v2-paging-bausteine`](../done/slice-v2-paging-bausteine.md) und [`slice-v2-paging`](../in-progress/slice-v2-paging.md) (Voraussetzung).
- Fehlende, doppelte, fremde Folgeseite, Kopf `offset` ohne Anlass — [`slice-v2-fehlerinjektion`](slice-v2-fehlerinjektion.md) (der Mock erzeugt sie nur auf Regel).
- Blättern in eingebetteten Collections — Out-of-Scope von [welle-odata-v2-iam](../welle-odata-v2-iam.md).
- Dienste der Version `4.0` — ihr Lesen und ihre Workspace-Verwaltung folgen den bestehenden Verträgen.
- Einstellbare Zahl gehaltener Folgen — die feste Dienstgrenze steht in `SPEC-177` Nr. 6 a.

## 2. Definition of Done

- [ ] Mock: `paging=snapshot` und `paging=cursor` mit Kopf, Token und Verfall nach dem Vertrag; vollständig, ohne Doppel, wiederholbar (`LH-QA-02`), am Binary belegt.
- [ ] Acht gehaltene Folgen teilen sich je V2-Dienst alle Workspaces und Sets. Verdrängung, Bindung und dienstweiter Verfall nach erfolgreichem Reset oder Restore sind am Binary belegt. Das Handbuch nennt Grenze, Folge bei Verfall und die Workspace-Zuordnung für jede Seite.
- [ ] Wiederholung, Fehler-Rang und gleichzeitige Anfragen sind über die Fänger in §3 und §6 abgedeckt.
- [ ] `make gates` grün; Review, Closure-Notiz, Register, Ausgänge in §6.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/hexagon/services/mock` | update | Modi, Folgen im Speicher, Token. Ersetzt die Abweisung der beiden Modi aus `SPEC-177` Nr. 4 a auf Collections. |
| `src/adapters/driven/odata/urlparserv2`, `jsoncodecv2`, HTTP-Adapter | update | Option `paging`, `__next` mit Optionen, Kopf |
| `src/bootstrap`, Workspace-Verwaltung | update | Gemeinsame Ordnung der gehaltenen Folgen und der bestätigten Zustandswechsel (`SPEC-177` Nr. 6 c und d). |
| Referenzdienst V2, Tests am Binary, Handbuch | update | Belege der Paging-Modi, Fehler und Folgen des Verfalls. |

**Zusage · Fänger** (`AGENTS.md` §3.15):

| Zusage | Fänger |
|---|---|
| Jede Entität genau einmal in der Folge, je Modus (ohne Parameter, `snapshot`, `cursor`) | Schleife über die drei Modi am Binary; Mutation „Seitengrenze doppelt“ |
| `snapshot`: Änderung zwischen zwei Seiten ändert die Folge nicht | Test: Insert zwischen Seite 1 und 2, Folge bleibt |
| `cursor`: Insert hinter der Position erscheint, davor nicht | Test beide Seiten der Position |
| Kopf `X-SF-Paging` je Modus, nicht bei Einzel-Entity und `/$count` | Test je Antwortart und Modus |
| `__next` absolut, trägt alle Optionen | Test: Folge mit `$filter` und `customPageSize` bleibt stabil |
| Token fremder Abfrage, fremden Dienstes, fremden Modus oder ohne gültigen Ursprung führt zu `ODR-E6005` (`SPEC-177` Nr. 7 c) | Bestehende Prüfung je Modus und Ursache; Mutation „Query-Fingerabdruck auslassen“. Für Snapshot-Bindung und Verfall gilt die Tabelle unten. |
| Unbekannter Wert von `paging` | Test; Mutation „unbekannt als `offset`“ |
| Genau eine volle Seite und leere Collection tragen keinen Folgeverweis (Boundary d) | Test beide |

**Zusage · Fänger · Mutation für die gehaltene Folge** (Nr. 6 und 7). Die Wirkungs-Fänger zählen Folgen, Antwortseiten und Portaufrufe. Die Mutationen werden vor dem Handoff mit dem jeweiligen roten Test belegt.

| Zusage | Fänger | Mutation |
|---|---|---|
| Dienst, Workspace und Set der Folge stimmen mit dem bestätigten Aufruf überein (Nr. 6 a und b) | Zwei Dienste, zwei Workspaces und zwei Sets, gleiche Query und absichtlich verschiedene Entities. Je eine abweichende Achse und eine vollständig passende Kontrolle. Ablehnungen liefern `wert` am Token, keine Seite. | Je eine Bindung auslassen. |
| Tokenprüfung folgt der vorhandenen Zuordnung und liegt vor dem Lesen der Collection (Nr. 6 b, Nr. 7 c) | Rangpaare aus §6. Fake zählt Coverage und Entity-Zugriffe bei abgewiesenem Token sowie bei gültiger Folgeseite. Gültige Seite trägt den gehaltenen Coverage-Status. | Prüfung vor Workspace oder Set ziehen, erst nach Coverage ausführen oder Coverage bei gültiger Folgeseite erneut lesen. |
| Acht Plätze je Dienst, Verdrängung nach Veröffentlichung (Nr. 6 a und d) | Acht Folgen über Workspaces und Sets halten. Älteste und mittlere Folge lesen, neunte veröffentlichen, danach genau die zuletzt veröffentlichten acht im Dienst und die Kontrolle im zweiten Dienst abrufen. Leere und volle Einzelseite sowie abgewiesene Erstanfrage lassen die acht bestehen. | Platz je Workspace zählen, Folge beim Lesen verjüngen, neunte Veröffentlichung abweisen oder vor Erfolg verdrängen. |
| Erfolg von Reset und Restore verfällt dienstweit, Fehlschlag erhält Folgen (Nr. 6 c) | Operation × Erfolg ohne und mit State-Änderung, Fehlschlag vor Bestätigung, Wiederholung. Vor jedem erfolgreichen Aufruf Folgen aus beiden Workspaces, mehreren Sets und zweitem Dienst. Erst danach jede Seite abrufen und Entity-State, Replay-Cursor und gespeicherte Snapshots gegen ihren Verwaltungsvertrag prüfen. | Nur Folgen des zurückgesetzten Workspace löschen, nach fehlgeschlagenem Restore verfallen lassen oder beim zweiten Reset aktuellen Bestand überspringen. |
| Löschen schließt auch bei erneuter Anlage mit derselben Kennung die alte Folge (Nr. 6 c) | Löschen, neu anlegen, altes Token am neuen Workspace und Token des benachbarten Workspace erneut abrufen. Bei Fehler des Löschens bleibt die alte Folge abrufbar. | Alten Eintrag samt Bindung weiterverwenden oder Folgen des ganzen Dienstes löschen. |
| Folgeseite ist auch als letzte wiederholbar und lebt mit gehaltenem Stand (Nr. 6 b) | Erste Seite zur Anlage lesen. Mittlere und letzte Seite je über denselben Token erneut abrufen, auch parallel. Entity schreiben und löschen, Seiten samt `__count`, Coverage und Folge-Link vergleichen. Zwei Erstanfragen mit Folgeseiten erhalten verschiedene Kennungen. | Folge beim Seitenabruf fortschreiben, letzte Seite freigeben, gehaltene Daten durch einen aktuellen Read ersetzen oder Erstanfrage einer vorhandenen Folge zuordnen. |
| Annahme, Veröffentlichung und Verfall sind atomar gegeneinander geordnet (Nr. 6 d) | Haltepunkte und Wirkungs-Fänger aus §6. `make test-race` ergänzt sie für ungeordnete Zugriffe (je Prozess `-test.count=1`). Für jede Wirkungs-Mutation läuft der zuständige Test im Docker-Testimage mit `-count=20`. | Je Schrittgrenze aus §6 die Koordination auftrennen und bei parallelen Erstpublikationen die Grenze erst nach der Veröffentlichung prüfen. |
| 300000 Entities in W sind zulässig (Nr. 6 a) | 300000 und 300001 Treffer mit kleinem `G`, jeweils Kontrolle für FIFO und Zeitpunkt der Rangprüfung. | Grenze um eins verschieben oder rohe Entities vor Filter und Projektion zählen. |

## 4. Trigger

**Start:** [`slice-v2-paging`](../in-progress/slice-v2-paging.md) liegt in `done/` und der Vertrag liegt auf `main`. **Marke:** setzt der Planner vor dem ersten Code-Commit nach `SPEC-128` Nr. 1. Rückführung `in-progress` → `open`: eine Randform ohne Ort.

## 5. Closure-Trigger

DoD vollständig, Review und Verifikation ohne offenes HIGH oder MEDIUM, `make gates` grün, Closure-Notiz mit Lerneintrag in §7.

## 6. Risiken und offene Punkte

**Vertrag:** `SPEC-177` Nr. 1 e und 5 bis 9. Nr. 6 a bindet die feste Grenze von acht je V2-Dienst, Nr. 6 b und 7 c die Aufnahme eines Folgetokens, Nr. 6 c und d den Verfall und seine Ordnung. Die Workspace-Zuordnung und ihr Fehlerrang kommen aus `SPEC-195` Nr. 3, 5 und 8 sowie `SPEC-196` Nr. 2. `SPEC-129` Nr. 4, 9 bis 11 und 16 bindet Anlage, Löschen, Reset und Restore des Workspace.

**Raster Operation × Argumentart** (`AGENTS.md` §3.16); die Entscheidungen stehen in §1 und im Vertrag, die Zeilen haben je den Fänger der letzten Spalte:

| Operation × Argumentart | Entscheidung | Fänger |
|---|---|---|
| Collection lesen × `paging` fehlend / `snapshot` / `cursor` / `offset` / leer / unbekannt / andere Schreibweise (`Snapshot`) | Vorgabe `offset` / angenommen / angenommen / angenommen / Fehler / Fehler / Fehler (Name und Wert kleingeschrieben) | Test je Wert |
| Wechsel zur Ausführung × `snapshot` und `cursor` auf einer Collection | Beide Modi liefern Seiten nach `SPEC-177` Nr. 5 und 6, nach der Offset-Abweisung in Nr. 4 a | Am Binary beide Werte ohne und mit Folgetoken, einschließlich Fehler bei syntaktisch ungültiger Option |
| Folge lesen × Token fehlt / leer / fremd / verfallen / abgeschnitten | Ohne Token beginnt die erste Seite. Ein leerer Token-Wert ist `wert` nach `SPEC-177` Nr. 1 a. Fremde, verfallene und abgeschnittene Token sind `ODR-E6005` nach Nr. 7 c | Test je Form und Modus |
| Folgeseite × Seitengröße geändert in der URL | Token gewinnt nicht: abweichende Option ist ein Fehler | Test |
| `/$count`, Einzel-Entity × `paging` | `paging` ohne Wirkung auf die Zahl; auf Einzel-Entity Kompatibilitätsfehler | Test |
| `snapshot` × `$top`/`$skip`; `cursor` × `$orderby`/`$top`/`$skip` | Kompatibilitätsfehler | Test je Paar |
| Leeres Ergebnis × jeder Modus | gültig leer, Kopf trägt den Modus | Test |
| Abbruch des Clients nach veröffentlichter Seite | Die Folge bleibt nach `SPEC-177` Nr. 6 a und c bis Verfall. | Nach Abbruch dieselbe Seite erneut abrufen. |
| Wiederholung der ersten Seite | W erneut bilden und bei mehr als `G` eine eigene Folge nach Nr. 6 a und b veröffentlichen. | Je W mit und ohne Folgeseite. |
| Record, Replay, Hybrid | Aufzeichnung unverändert (Match-Key trägt die Query); Hybrid mit V2 liegt hinter `welle-odata-v2-hybrid-funktionen` ([Roadmap](../in-progress/roadmap.md)) | vorhandene Tests |

**Zusatztabelle** (`AGENTS.md` §3.16, Zusagen, die vom Modus abhängen; je Modus und je Paar von Verstößen eine Zeile mit Fänger):

| Zusage (Ort) | `offset` | `snapshot` | `cursor` | Fänger |
|---|---|---|---|---|
| Kopf `X-SF-Paging` auf erster Seite, Folgeseite, leerem Ergebnis (`SPEC-177` Nr. 8) | `offset` | `snapshot` | `cursor` | Test Schleife Modus × Seite; Mutation „Kopf nur auf der ersten Seite“ |
| Folgeseite sieht ein Schreiben zwischen zwei Seiten (Nr. 4 bis 6) | ja (liest neu) | nein (gehaltene Folge) | ja hinter der Position, nein davor | Test je Modus mit Anlegen vor und hinter der Position und Löschen |
| `$top`, `$skip`, `$orderby` (Nr. 1 e) | gültig | `$top`/`$skip` `option` | `$orderby`/`$top`/`$skip` `option` | Test je Paar |
| `__count` auf jeder Seite (Nr. 4 bis 6) | Treffer des Filters | Länge von W (gehalten) | Treffer des Filters zur Zeit der Anfrage | Test auf Seite 1 und 2 |
| Token eines anderen Modus (Nr. 7 c) | `ODR-E6005` | `ODR-E6005` | `ODR-E6005` | Schleife über alle Paare (3 mal 2) |

**Raster Snapshot-Operation × Randform** (`AGENTS.md` §3.16). Jede Zelle benennt das geltende Urteil und seinen Ort.

| Operation | Fehlende oder leere Angabe | Unbekannter oder fremder Wert | Abbruch oder Fehler | Wiederholung |
|---|---|---|---|---|
| Erste Seite bilden | Ohne Token erste Seite (Nr. 6 a), leerer Wert siehe Nr. 1 a. Ohne Workspace-Header `ODR-E5003` (`SPEC-195` Nr. 5). | Workspace und Set nach `SPEC-195` Nr. 8 und `SPEC-196` Nr. 2. | Fehlgeschlagene Erstanfrage hält und verdrängt nichts (Nr. 6 a). | W erneut ermitteln, ggf. eigene Folge halten (Nr. 6 b). |
| Folgeseite lesen | Ohne Token Erstanfrage (Nr. 6 a); leerer Wert ist `wert` (Nr. 1 a). | Nach erfolgreicher Zuordnung verfallene, unbekannte oder an anderen Workspace oder anderes Set gebundene Folge: `wert` am Token (Nr. 6 b, 7 c). | Angenommene Seite verbraucht keine Folge; Verfall und Annahme sind geordnet (Nr. 6 b und d). | Mittlere und letzte Seite bleiben bei gültiger Folge identisch (Nr. 6 b). |
| Reset | Workspace-ID nach `SPEC-129` Nr. 10 b. Tokens sind kein Argument dieser Operation. | Unbekannter Workspace nach `SPEC-129` Nr. 10 b; kein Verfall (Nr. 6 c). | Fehler vor Bestätigung lässt Folgen bestehen (Nr. 6 c). | Jeder Erfolg wirkt dienstweit auf die gerade gehaltenen Folgen (Nr. 6 c). |
| Restore | Workspace- und Snapshot-ID nach `SPEC-129` Nr. 16. Tokens sind kein Argument dieser Operation. | Workspace und Snapshot nach `SPEC-129` Nr. 16; ohne bestätigten Restore kein Verfall (Nr. 6 c). | Fehler vor Bestätigung lässt Folgen bestehen (Nr. 6 c). | Jeder Erfolg wirkt dienstweit, Replay-Cursor bleiben nach `SPEC-129` Nr. 16. |
| Löschen | Workspace-ID nach `SPEC-129` Nr. 9 b. Tokens sind kein Argument dieser Operation. | Workspace nach `SPEC-129` Nr. 9 b; ohne erfolgreiches Löschen kein Verfall (Nr. 6 c). | Die Bestätigung der Löschung entscheidet. Die nachgelagerte Blob-Bereinigung folgt `SPEC-129` Nr. 9 c und d. | Spätere Neuanlage verwendet keine frühere Folge (Nr. 6 c). |
| Verdrängung oder Prozessende | Gilt nicht: die Zahl der Folgen ist fest, der Prozess hat kein zusätzliches Eingabeargument (Nr. 6 a und c). | Gilt nicht: beide Auslöser werden im Prozess entschieden (Nr. 6 a und c). | Vor einer erfolgreichen Veröffentlichung erfolgt keine Verdrängung (Nr. 6 a); Prozessende lässt alle Folgen des Prozesses verfallen (Nr. 6 c). | Die nächste erfolgreiche Veröffentlichung wählt wieder die älteste noch gehaltene Folge (Nr. 6 a). |

**Zusatztabelle zur Rangfolge am Snapshot-Token.** Die jeweils späteren Prüfungen und Ports werden mitgezählt. Erfolgs-Kontrollen verwenden denselben Service, Workspace und dasselbe Set wie die erste Seite.

| Früherer Verstoß oder Entscheidung | Zugleich späterer Verstoß | Urteil und Ort | Fänger |
|---|---|---|---|
| Route ohne Dienst | Token syntaktisch ungültig oder unbekannt | `ODR-E5005` (`SPEC-195` Nr. 3 b) | Paar je Tokenform |
| Workspace-Header fehlt, leer oder mehrfach | Ungültige URL oder unbekanntes Token | `ODR-E5003` (`SPEC-195` Nr. 3 c, 5) | Produkt der Header- und Tokenformen |
| URL mit ungültigem, leerem, zu langem oder doppeltem Token-Segment | Workspace unbekannt oder vom falschen Dienst | Leserfehler nach `SPEC-177` Nr. 1 a und d und `SPEC-195` Nr. 3 d. Ursachen `wert`, `zu_lang`, `option_doppelt`. | Paar je Ursache und je Workspace-Zustand |
| Methode unzulässig | Token syntaktisch lesbar, Folge unbekannt | Methodenfehler nach `SPEC-195` Nr. 3 e und 7 | Nicht zugelassene Methode und gültiges `GET` als Kontrolle |
| Workspace fehlt im Repository oder gehört einem anderen Dienst | Token syntaktisch lesbar, Folge unbekannt | `ODR-E7001` oder `ODR-E5004` (`SPEC-195` Nr. 3 f, 8) | Paar je Workspace-Zustand |
| Metadaten fehlen oder sind ungültig, Set fehlt | Token syntaktisch lesbar, Folge unbekannt | `ODR-E6004` oder `ODR-E6008` (`SPEC-195` Nr. 3 g, 9, `SPEC-196` Nr. 2) | Paar je früherem Verstoß |
| Workspace und Set existieren und gehören zum gewählten Dienst | Folge ist unbekannt, verfallen oder an anderen Workspace oder an anderes vorhandenes Set gebunden; Coverage unvollständig | `ODR-E6005`, `wert` am Token, kein Coverage- oder Entity-Aufruf (Nr. 6 b, 7 c) | Schleife über die vier Folgefehler; strikte Coverage als spätere Ursache |
| Snapshot-Erstanfrage hat keinen Token | W über 300000, aber Fehler beim Lesen oder Filtern | Der frühere Workspace-/Coverage-/Entity-/Filterfehler aus `SPEC-195` bis `SPEC-197` bleibt maßgebend (Nr. 6 a) | Test mit zu großem Ausgangsset und Port-/Filterfehler sowie Kontrolle mit gültigem großem W |

**Nebenläufigkeit der gehaltenen Folgen** (Nr. 6 d, `AGENTS.md` §3.10). Der Fänger hält an einer Station im übergebenen Fake (Lesen des Bestands, Ausgabe der Seite, Bestätigung der Workspace-Transaktion) und gibt die Gegenoperation kontrolliert frei. Bei einem internen Commitfenster ohne direkt erreichbaren Haltepunkt beobachtet ein Zustands-Fänger das vollständige Ergebnis der konkurrierenden Operation. Reine Zeitannahmen zählen nicht als Beleg.

| Fenster und Seite | Erwartung | Wirkungs-Fänger |
|---|---|---|
| Erste Seite zwischen Lesen des Bestands und Veröffentlichung, parallel zu Reset/Restore/Löschen | Keine Folge aus dem vorigen Bestand überlebt den bestätigten Zustandswechsel. Eine danach veröffentlichte Folge enthält den neuen Stand. | Halt im Entity-Fake vor Herausgabe des alten Stands. `Reset` und `Restore` sowie Löschen mit anschließender Wiederanlage parallel anstoßen. Je nach Ordnung die Veröffentlichung vor dem Commit oder den verworfenen alten Stand nach dem Commit beobachten. Alte und neue Folgeseite getrennt abfragen. |
| Folgeseite zwischen Prüfen der Bindung und Übernehmen der gehaltenen Seite | Eine einmal angenommene Seite enthält Daten und Link aus derselben Folge. Nach Verfall gewinnt der Tokenfehler. | Ausgabe-Fake hält nach Annahme. Währenddessen nach Vorgang Reset, Restore, Löschen oder Verdrängung den neuen Abruf abweisen. Danach den gehaltenen Abruf beenden und Inhalt vergleichen. |
| Reset/Restore/Löschen zwischen Commit und Bekanntgabe des Verfalls | Bestätigter Workspace-Zustandswechsel und Verfall bilden einen geordneten Übergang. Fehler am Commit lässt Folgen bestehen. | Transaktions-Fake hält nach dem dauerhaften Commit vor seiner Rückkehr. Parallel eine erste und eine folgende Seite anstoßen. Die Fortsetzung vor und nach Freigabe an einem Haltepunkt der Koordination beobachten. Eine vor der Invalidierung freigegebene Annahme aus dem alten Bestand darf einem bereits bestätigten Übergang nicht nachfolgen. Ein zweiter Lauf lässt den Commit fehlschlagen und bestätigt die Wiederholung der Folge. |
| Neunte und weitere parallele Veröffentlichungen zwischen Belegen und Verdrängen | Höchstens acht Folgen je Dienst sind gleichzeitig erreichbar, die zuletzt veröffentlichten belegen die Plätze. | Mit Barriere erste Seiten aus mehreren Workspaces gleichzeitig starten. Bei freigegebenen Veröffentlichungen Wiederholanfragen ausführen und die Zahl erreichbarer Folgen zum jeweiligen Stand auswerten. Kein Zugriff liest Daten einer fremden Folge. |

- Feste Dienstgrenze, bindender Workspace und Set, Wiederholung und Verfall — **Ausgang:** entschieden in `SPEC-177` Nr. 6 und 7. Der aufgelöste Workspace und das Set sind Voraussetzung jeder Snapshot-Folgeseite.
- Speicher einer großen Folge (300 000 Sätze) — **Ausgang:** entschieden (Architect, 2026-12-03): akzeptiertes Negativ mit Maß in `SPEC-177` *Ungeprüft* (c). Registriert sind höchstens acht Folgen mit je 300000 Entities. Ein größeres Ergebnis ist `option` (Nr. 6 a). Der tatsächliche Speicherverbrauch bleibt ungeprüft.
- Folge im Betrieb im Handbuch — **Ausgang:** offen.

## 7. Closure-Notiz

*Wird bei der Closure gefüllt.*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** Berührt ist allein der Default `*`. **Vorgelagert — offene Beobachtungen sichten:** der Planner beim Start. Alle berührten Sub-Areas GF.
