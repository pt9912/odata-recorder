# Slice slice-v2-zeitscheiben: `fromDate`, `toDate` und `asOfDate` an zeitlich gestaffelten Entitäten der Version 2.0

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese Datei liegt (`open/`, `next/`, `in-progress/`, `done/`); er wechselt nur durch `git mv`, siehe Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.

**Welle:** [welle-odata-v2-iam](../welle-odata-v2-iam.md), Bedarf-Schritt 3 (Lösung zu W5 für diese drei Namen).

**Bezug:** [LH-FA-17](../../../../spec/lastenheft.md#lh-fa-17--weitere-odata-versionen-kann) Zusage e, `LH-QA-02`, `LH-QA-05`, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-178` (Zeitscheiben: Leser, gestaffelt, Wirkung, heute) · `SPEC-173` Nr. 11 (Namen, Einhängestelle `WithZeit()`) · `SPEC-174` Nr. 3 (`option` vom Mock) · `SPEC-170` Nr. 2, 3 · `SPEC-114` Nr. 1 bis 5 (Clock) · `SPEC-139` Nr. 2 und 3 (Zeitzone, Root-Uhr) · `SPEC-195` Nr. 1, 3, 11 und 12, `SPEC-196` Nr. 2 bis 7 · `SPEC-191` Nr. 1 und 2 (Filterstufe) · `SPEC-177` Nr. 4 bis 6 (Seitenausführung) · `LH-FA-17.a`.

**Verantwortlich:** pt9912 (Zweig slice-v2-zeitscheiben)

**Autor:** pt9912 (Architect-Lauf, Bedarf von open-iam). **Datum:** 2026-12-03.

---

## 1. Ziel und Abgrenzung

**Ziel:** Eine Abfrage an eine zeitlich gestaffelte Entität eines V2-Dienstes im Modus `mock` liefert ohne Angabe allein den heute geltenden Stand, mit `fromDate` und `toDate` jede Zeitscheibe, die den Zeitraum schneidet, mit `asOfDate` den Stand des Tages (`LH-FA-17` Zusage e). Die wirksamen, auch geerbten Properties `startDate` und `endDate` sind `Edm.Date` oder `Edm.DateTimeOffset` mit `VersatzErhalten` falsch (`SPEC-178` Nr. 2). Der Kalendertag eines gespeicherten Zeitpunkts ist sein UTC-Tag. Die gemeinsame Root-Uhr und der einmal gebundene Prozessort bestimmen *heute* nur für eine frisch gebildete Collection oder Anzahl ohne Zeitoption. Offset und Cursor ermitteln das Fenster je Seite, eine gehaltene Snapshot-Folge behält ihr bereits gewähltes Fenster.

**Feldbestand Z12.** Der Dienst führt die Fähigkeit `Zeitfenster`. Die Konfig bindet `Uhr` und `Zeitzone` mit den Vertragstypen. Der Mocker trägt allein die Konfig.

**Nimmt an** von [`slice-v2-paging-modi`](../done/slice-v2-paging-modi.md) (§6 dort): Die zulässig angenommene gehaltene Folgeseite bewahrt nach `SPEC-177` Nr. 6 und `SPEC-178` Nr. 4 ihr bereits gewähltes Zeitfenster; ihre Annahme und die vorhandene Portreihenfolge bleiben wirksam. Z13/Z20/Z21 prüfen die frischen Offset-/Cursor-Wege und die gehaltene Snapshot-Seite einschließlich der ausbleibenden S31-/Coverage-/Entity-Aufrufe auf der Folgeseite.

**Nimmt an** von [`slice-v2-paging-cursor`](../done/slice-v2-paging-cursor.md) (§6 dort): Auf frischen Cursor-Seiten wird das Zeitfenster vor der Schlüsselposition gebildet. Z13/Z20/Z21 führen die gelieferte Position, Tokenbindung und den F1-Fehlerpfad weiter (`SPEC-177` Nr. 5/7, `SPEC-178` Nr. 3–5).

**Bedarf** (Beleg, `/Development/open-iam/spec/specification.md`): SPEC-505 Nr. 6 („jede Abfrage zeitlich gestaffelter Entitäten nennt `fromDate` (heute in der Zeitzone der Installation) und `toDate=9999-12-31`; ohne Angabe lieferte die Schnittstelle allein den heutigen Stand“; zweite Abfrage allein mit `toDate`; „bei mehreren Änderungen an einem Tag der mit der höchsten `seqNumber`“), SF-E2E-001, SF-E2E-003 („Zukunfts- und Vergangenheitssätze“).

**Entscheidungen des Architect** (vom Bedarf getragen): *Zeitlich gestaffelt* heißt: die Metadaten der Entität führen die Properties `startDate` und `endDate` (SF-Konvention; andere Entitäten ignorieren die drei Optionen nicht, sie weisen sie als Kompatibilitätsfehler ab). Gültig an einem Tag D ist eine Zeitscheibe mit `startDate` ≤ D ≤ `endDate`, beide Grenzen eingeschlossen. `startDate=null` bedeutet von jeher, `endDate=null` offen; `9999-12-31` ist der gewöhnliche obere Kalendertag. Ohne Option gilt D = heute nach der Uhr des Mock und der gebundenen Prozesszone; `asOfDate=D` ersetzt D; `fromDate=F` und `toDate=T` liefern jede Zeitscheibe, die [F, T] schneidet; `fromDate` allein: T = F; `toDate=T` allein umfasst jede Scheibe mit Starttag ≤ T unabhängig vom Ende (F1, Entscheidung des Owners, `SPEC-178` Nr. 3). Beide Zeitwerte müssen auch ohne Zeitoption in jeder nicht gelöschten Entity beobachtet sein, bevor das Fenster eine Entity aussondert. Die übrige Query und die Zählung verwenden das danach gebildete Fenster. Format der Werte: `YYYY-MM-DD`; andere Form ist ein Fehler. Die Reihenfolge bestimmt der Client mit `$orderby` (`startDate`, `seqNumber`) oder, wie der Bedarf, selbst.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- `recordStatus`, `versionId`, `filterParentDate` — der Bedarf nennt sie nicht; bleiben Kompatibilitätsfehler ([`slice-v2-fremdoptionen`](../in-progress/slice-v2-fremdoptionen.md)).
- Schreiben von Zeitscheiben (Nachbarscheiben, Enddaten berechnen) — Out-of-Scope von [welle-odata-v2-schreiben](../welle-odata-v2-schreiben.md) (S2).
- `$expand` mit Zeitoptionen — Folge von `$expand` für V2.
- Dienste der Version `4.0` — unverändert.

## 2. Definition of Done

- [x] Leser und Mock werten die drei Optionen nach dem Vertrag aus; ungültige Werte und Optionen an einer nicht gestaffelten Entität sind Fehler (§6).
- [x] Am Binary belegt (Referenzdienst V2 mit vergangener, heutiger, künftiger Zeitscheibe und zwei Änderungen an einem Tag); Kapitel zu V2 im Handbuch, Kataloge.
- [x] `make gates` grün; Review, Closure-Notiz, Register, Ausgänge in §6.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/adapters/driven/odata/urlparserv2` | update | Optionen lesen, Datumsform prüfen |
| `src/hexagon/model` | update | Datum, Zeitoptionen und Auswertung des zeitlichen Fensters. |
| `src/hexagon/services/mock` | update | Auswahl nach Gültigkeit, Maske, Fehlerfolge, Uhr und Paging-Zusammenspiel. |
| `src/bootstrap` | update | Fähigkeit und `WithZeit()` für V2-Mock, eine bestehende Root-Uhr, einmal gebundene Zeitzone aus `SPEC-139` Nr. 2 und 3. Direkte Konstruktor-/Build-Fänger und Quelltext-Fänger für die enge Ausnahme nachziehen. |
| Referenzdienst V2, Handbuch, Kataloge | update | Beleg, Kapitel |

**Zusage · Fänger** (`AGENTS.md` §3.15):

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| Z1 | Ohne Option nur heutige Scheibe | Test mit drei Scheiben; Mutation „alle Scheiben“ | Alle Scheiben oder den Tag ohne Option auslassen. | andere |
| Z2 | `fromDate`/`toDate`: Schnitt, beide Grenzen eingeschlossen (Tag = `startDate`, Tag = `endDate`, einen Tag davor/danach) | Test je Grenze und Seite | Eine der Schnittgrenzen strikt machen. | andere |
| Z3 | `asOfDate` unterscheidet sich vom Ergebnis ohne Option (Happy e) | Test mit vergangenem Datum | asOfDate wie fehlende Option behandeln. | andere |
| Z4 | Zwei Änderungen an einem Tag erscheinen beide mit `seqNumber` | Test, Reihenfolge nach `$orderby` | Nur höchste seqNumber behalten oder Reihenfolge ändern. | andere |
| Z5 | Option an nicht gestaffelter Entität, ungültiges Datum oder leerer Wert: Fehler (`SPEC-178` Nr. 1 und 3). Andere gültige Schreibweise ohne `$` bleibt mit allein `WithZeit()` in `Sonstige` (`SPEC-173` Nr. 11); unbekannter Name mit `$` ist `option_name`. | Je Form und Name, beide Einhängungszustände; für beide Metadaten-Properties direkte/geerbte, fehlende und fremde Typen, `VersatzErhalten`. Mutation „Property-Typ oder Leser-Schalter ignorieren“. | WithZeit-Schalter, Wertgrammatik oder eine Typprüfung auslassen. | andere |
| Z6 | Version `4.0` unverändert | Test an V4 | Zeitfenster an V4 oder anderem Modus einschalten. | andere |
| Z7 | `toDate` allein liefert jede Scheibe mit Starttag ≤ T unabhängig vom Ende (`SPEC-178` Nr. 3, F1) | Test: Start vor/an/nach T, vergangene, heutige, künftige Scheiben und `startDate=null`; Mutation „`toDate` allein wie `fromDate`=T“ | toDate allein wie fromDate=T behandeln oder Endtag berücksichtigen. | andere |
| Z8 | Gültigkeit je Grenze: Tag gleich `startDate` und gleich `endDate` ist gültig, davor und danach nicht, `null` ist offen (`SPEC-178` Nr. 2) | Test Schleife über Grenzen und beide Seiten; Mutation „`<` statt `<=` bei `endDate`“ | Eine inklusive oder Nullgrenze falsch auslegen. | andere |
| Z9 | Der Tag eines Zeitpunkts ist der in UTC (`2026-12-03T23:30:00Z` und `…T00:30:00Z`) (`SPEC-178` Nr. 2) | Test beider Zeitpunkte um Mitternacht; Mutation „Tag in Ortszeit“ | Gespeicherten Tag in Ortszeit bilden. | andere |
| Z10 | *heute* nach der Uhr und der Zone des Mock (`SPEC-178` Nr. 4) | Fake-Uhr und zwei definierte Orte auf beiden Seiten des UTC-/Orts-Tageswechsels; mehrere Entities in einem Aufruf, genau eine Uhrablesung. Mutation „UTC als heute“, „Uhr je Entity“. | UTC als heute oder Uhr je Entity verwenden. | andere |
| Z11 | Root-Zeitzone und Uhrbindung (`SPEC-139` Nr. 2 und 3; `SPEC-178` Nr. 4) | Direkter Build mit nil/gesetztem Ort, gemischte Dienste und alle Modi, dieselbe Uhrinstanz am Mock; Prozessläufe mit fehlendem/leeren `TZ`, UTC, gültiger abweichender Zone und nicht auflösbarer Zone. Mutation „Prozesszone bei ungesetztem TZ“, „Uhr aus zweiter Instanz“, „Version 4 aktiviert“. | Falsche Root-Uhr/Zone, andere Modi aktivieren. | andere |
| Z12 | Direkte Mock-Konfig und Uhr-Randformen (`SPEC-178` Nr. 4) | New mit aktiver/inaktiver Fähigkeit und nil/vorhandener Uhr, nil/gesetztem Ort. S31 nur nach erfolgreichen Vorstufen, keine Uhr bei jeder expliziten Zeitoption und ausgenommenen Ressource; fehlerhafte Nullzeit und UTC-/Lokaljahresgrenzen liefern `ODR-E9001`. Mutation je Aufrufbedingung, fehlende Nil-Prüfung, ungültigen Tag ersetzen. | Eine Aufrufbedingung/Nil-Prüfung auslassen oder ungültigen Tag ersetzen. | andere |
| Z13 | Paging × gewähltes Zeitfenster (`SPEC-177` Nr. 4 bis 6; `SPEC-178` Nr. 4) | Je Modus und expliziter/nicht expliziter Zeitoption erste und Folgeseite, Fake-Uhr über Tageswechsel. Offset/Cursor ermitteln ohne Option neu, Snapshot übernimmt gehaltene Seite, Uhr und Coverage/Entity-Aufrufzähler bleiben bei Folgesnapshot unverändert. Mutationen „Snapshot neu filtern“, „Offset/Cursor altes Heute“. | Snapshot neu filtern oder Offset/Cursor altes Heute geben. | andere |
| Z14 | Die Verträglichkeitsregeln des Lesers (Nr. 1: `asOfDate` mit den anderen, `fromDate` nach `toDate`) lösen je Paar aus | Test je Paar, in beiden Reihenfolgen im Text | Je Paar eine Textfolge akzeptieren oder falschen Fehlerort setzen. | andere |
| Z15 | Eine Option an Set ohne Staffelung, an Einzel-Entity, mit `$expand` ist `ODR-E6006`, ohne dass Entities gelesen werden (`SPEC-178` Nr. 3) | Test mit Fake-Port, der jede Operation zählt (keine Lesung) | Eine Zeitoption/Ressource akzeptieren oder nach Coverage prüfen. | andere |
| Z16 | Fenster und `$filter` gelten zugleich; `__count` und `/$count` zählen dasselbe (`SPEC-178` Nr. 3) | Test: gleiche Menge je Weg | Eine Filterstufe bei einem der beiden Count-Wege auslassen. | andere |
| Z17 | Maske: nicht beobachtetes `startDate` oder `endDate` ist `ODR-E6003`, auch ohne Option (`SPEC-178` Nr. 3) | Test je Property, jeder Zustand (nicht in Maske, nicht im Eintrag, Marker, null, konkreter Wert) und Position im Set, auch bei außerhalb des Fensters/Filters liegender Entity; leere Menge und Tombstones je Coverage. Mutation „erst nach zeitlichem Aussortieren prüfen“. | Maske erst nach Aussortieren prüfen oder eine Property auslassen. | andere |
| Z18 | Kanonische Zeitwerte, gültige Nullgrenzen und Fehlerfolge (`SPEC-178` Nr. 2, 3, 5) | Je erlaubtem Typ, Property und Grenze, gespeicherte fehlerhafte Zeit ergibt `ODR-E9001` vor S31; andere Fehlerpaare aus §6. Mutation „ungültige gespeicherte Zeit als offen deuten“. | Ungültige gespeicherte Zeit als offen deuten. | andere |
| Z19 | Die drei Zeitnamen haben die Datum-/Dekodier-/Duplikatregeln nach SPEC-178 Nr. 1 und SPEC-173 Nr. 11; AST/Sonstige je Einhängung. | Name × Wertklasse (fehlend, leer, ohne Gleichheitszeichen, Prozentform, Grenzjahr/-monat/-tag, Schaltjahr, Zeit/Zone, Leerraum), gültig/ungültig; beide Einhängungen. | Eine Grammatik-/Dekodierregel lösen oder Gutfall als Sonstige liefern. | andere |
| Z20 | Rangfolge, Kontext und Aufrufstellen bleiben je Ressource und Fehlerklasse nach SPEC-178 Nr. 3–5 und SPEC-195/196. | Jedes §6-Rangpaar und Portstelle × Fehlerklasse/ctx; Count/Collection/Einzel/Metadaten und GET/HEAD; S31 und Nicht-Aufrufe zählen. | Je Paar späteren Fehler zuerst liefern, Kontext ersetzen, späteren Port rufen. | andere |
| Z21 | Wiederholung bei gleichem Tag/Bestand, Snapshot hält den gewählten Tag; SPEC-178 Nr. 6. | Alle Fensterformen, explizit/implizit, Fake-Uhr gleicher Tag bzw. Tageswechsel, beide frischen Modi und gehaltene Folge; Vergleich Entity-Folge/Count/Kopf. | Datum/Ergebnis global merken, gehaltenen Snapshot neu lesen oder Uhr außerhalb des Fensters lesen. | andere |

**Teilnachweis 2026-12-30 (Z1–Z3, Z5, Z7, Z10, Z12, Z14, Z19).** Der Leser und das Zeitfenster sind im Arbeitsbaum verdrahtet. Die fokussierten Prüfungen `TestZeitoptionen`, `TestZeitoptionenRang`, `TestKalendertag`, `TestZeitfensterSchnitt`, `TestZeitfensterUhrUndGrenzen` und `TestZeitfensterFehlendeUhr` liefen mit Detektor grün. Die 180 Schnittfälle kreuzen fünf Optionsformen und sechs Tagesformen je Grenze. Der Konstruktor-Fänger greift auf den vorhandenen ersten Dienst zu. Die erste Probe mit Index 1 auf einem Dienst brach im Aufbau ab und zählt als Aufbaufehler. Der Snapshot-Fokus `^TestSnapshot` lief mit Detektor grün. Der vollständige Handoff mit Mutationen steht aus.

**Mutationsprobe Z7 am 2026-12-30.** Messender Implementer, isolierte Containerkopie der Arbeitsdateien, 4 CPUs und 4 GiB, Hostlast vorher und nachher 13,13/11,33/10,80 → 14,22/11,75/10,96, Protokoll `/tmp/odata-mutationsproben.9nRrri/lauf.log`, SHA256 `309ce67ce4da5a08ac7b9d55f298490d5a5682b4f90091188be726927bf7bbc6`.

| Zusage | Mutation | Roter Fänger | Rate |
|---|---|---|---|
| Die einzelne toDate-Grenze umfasst den Starttag. | Vergleich start <= z.ToDate.Text auf strikt < setzen | `TestZeitfensterSchnitt` | 1/1 kausal rot mit Detektor, je ein separater grüner Prozess vor und nach Wiederherstellung, jeweils `-count=1` |

**Ergänzung Z11, Z12 und Z17.** `TestZeitfensterUhrFehlerfolge` prüft Nullzeit, UTC-Jahr 0, Ortsjahr 10000 und UTC-Jahr 10000 sowie die fehlende Beobachtung vor dem ersten Uhrzugriff. Das fokussierte Detektorraster für Root-Wahl, Prozessstart, Mock, Modell und Leser auf dem formatierten Stand lief am 2026-12-30 in vier Paketen grün. Für die Vollständigkeit des Rasters gelten die noch ausstehenden Zellen der Tabelle.

**Randmutation Z19 am 2026-12-30.** Messender Implementer, private Docker-Kopie bei vier CPUs und 4 GiB, Hostlast vor und nach der Probe 13,79/15,29/14,42 → 13,78/15,21/14,41. Log `/tmp/odata-randmutationen.pLxROe/lauf.log`, SHA256 `c0d9901aafa3463e5b9349dccde83fb6aff5b76d87ec3d5098aa00783d8133d3`.

| Zusage | Mutation | Roter Fänger | Rate |
|---|---|---|---|
| Das Jahr 0000 ist unzulässig. | Jahresprüfung von == 0 auf < 0 verschieben | `TestZeitoptionen` | 1/1 kausal rot mit Detektor und je 1/1 grün vorher und nachher in getrennten Prozessen mit `-count=1` |

**Ergänzung Z4, Z5, Z10, Z11, Z13, Z16, Z17, Z21 am 2026-12-30.** Der Binärfall `TestE2EAdmin/V2_Zeitscheiben` lief im Docker-Fokus grün. Der Fall nimmt fünf Sätze auf, importiert sie, beendet den Referenzdienst und fragt den Mock ab. Zwei Sätze beginnen am selben Tag, die Gegenprobe für `toDate` allein enthält eine bereits beendete Scheibe. Die Zählung verbindet Tag und Filter. Die Abweisung belegt einen ungültigen Kalendertag, ein umgekehrtes Intervall und eine Zeitoption am Einzelzugriff. Hostlast 21,98/25,98/23,35 → 18,91/24,87/23,07. Das Handbuch führt die Beispiele im Abschnitt [Zeitscheiben](../../../user/benutzerhandbuch.md#zeitscheiben).

Der fokussierte Lauf mit Detektor unter 4 CPUs und 4 GiB war in Bootstrap, Modell, Mock und URL-Leser grün. Die Hostlast dieses Laufs ist nicht erhalten. Ein neuer Fokuslauf mit Lastprotokoll gehört zum Handoff. Die typisierten Grenzen in `TestGestaffelt` prüfen für Start und Ende je fehlend, String, Zeitstempel mit erhaltenem Versatz, Zeitstempel in UTC und Datum (25 Kombinationen). `TestZeitfensterSeiten` kreuzt drei Modi mit allen fünf Fensterformen auf je drei Seiten, beim Sprung über die lokale Tagesgrenze mit geänderter Folgemenge. `TestZeitfensterBeobachtung` prüft Collection und Anzahl über zwei Eigenschaften, sechs Formen und drei Positionen vor dem Filter. `TestStartZeitzone` startet je Prozess mit fehlendem, leerem, UTC-, Tokio- und unbekanntem Ort.

**Raster der weiteren Fänger (siehe Verifikation).** `TestZeitfensterRessourcen` kreuzt GET und HEAD, fünf Queryformen, drei Ressourcen und zwei Modellzustände (60 Fälle). `TestZeitfensterAnzahl` prüft vier Filtergrenzen an Collection und Anzahl. `TestZeitfensterKontext` verwendet das vollständige Portprotokoll des Lesers mit der Fehlergruppe aus `kontextFormen` bei S5, S6, S7 und dem jeweiligen Schreiber S10 oder S11, für GET und HEAD (64 Fälle). `TestZeitfensterRang` führt GET und HEAD an drei Ressourcen bei fehlendem Workspace, ungültigen Metadaten, unbekanntem Set und unvollständiger Coverage (24 Fälle). `TestZeitfensterOrtUndFaehigkeit` setzt beide Seiten des lokalen Tageswechsels und UTC in zehn Fällen mit aktiver und inaktiver Fähigkeit.

**Mutationen Z5, Z8, Z10, Z13, Z15, Z17, Z21 am 2026-12-30.** Messender Implementer, private Docker-Kopie unter der Rechnersperre im Systemd-Scope mit vier CPUs und 4 GiB. Last vor und nach dem Block 13,93/17,72/19,37 → 24,59/20,07/20,10. Je Zeile ein eigener Prozess ohne Detektor mit `-count=1`. Nullprobe aller `TestZeitfenster` im Mock vor und nach dem Block grün. Die Eingabe des Messblocks stammt vom Arbeitsbaum vor dem späteren Handoff.

| Zusage | Mutation | Kausal roter Test | Rate |
|---|---|---|---|
| Z5 Zeitstempel mit erhaltenem Versatz zählt als fremde Grenze. | Prüfung von `VersatzErhalten` bei `Edm.DateTimeOffset` entfernen. | `TestGestaffelt` erkennt die fälschlich angenommene Staffelung. | 1/1 |
| Z8 Der Endtag zählt zur Scheibe. | Den Vergleich Ende ≥ von auf > setzen. | `TestZeitfensterSchnitt` verliert den gültigen Endtag. | 1/1 |
| Z10/Z13/Z21 Der lokale Tageswechsel betrifft frische Seiten. | UTC-Tag statt Ortstag verwenden. | `TestZeitfensterSeiten` erhält auf Offset-Seite 2 den Schlüssel 2 bei drei Treffern statt 3 bei vier Treffern. | 1/1 |
| Z17 Bei leerem Bestand gilt die Coverage-Maske. | Maske nur bei mindestens einer Entity prüfen. | `TestZeitfensterLeereMenge` akzeptiert partial und unknown mit Uhrzugriff. | 1/1 |
| Z17 Eine fehlende Beobachtung sperrt jede Position. | Beobachtungsfehler nur an Position 0 prüfen. | `TestZeitfensterBeobachtung` erhält an Positionen 1 und 2 `ODR-E9001` vor `ODR-E6003`. | 1/1 |
| Z15 Eine Zeitangabe mit Expand an einem gestaffelten Set ist unverträglich. | Die Expand-Prüfung entfernen. | `TestZeitfensterRessourcen` erhält Erfolg an der verbotenen Kombination. | 1/1 |

**Erweiterung Z11, Z12, Z15, Z17, Z18 und Z20 (siehe Verifikation).** `TestZeitfensterFehlendeUhr` kreuzt alle acht Belegungen von drei Diensten mit Uhr/nil und verlangt vor dem ersten operationellen Port einen gültigen Dienst oder den Konfigurationsfehler. `TestWahlImport` lässt am Recorder das ungültige Datum in der Liste der sonstigen Optionen. `TestWahlZeitzone` prüft einen typisierten Ort an zwei gemischten Diensten. `TestZeitfensterMetadaten` beobachtet GET und HEAD bei fünf Optionsformen. `TestZeitfensterDatenrang` kreuzt Collection und Anzahl, beide Grenzen, alle drei Positionen eines ungültigen Werts, die zwei anderen Positionen und die beiden Beobachtungsfehler (48). `TestZeitfensterBestandsfehler` verbindet beide Ressourcen mit implizitem und explizitem Tag, leerem oder doppeltem Schlüssel, fehlender Schlüssel-Property oder fehlerhaftem Datum und drei Positionen (48). Die Prüfung des Bestands gilt auch vor einem leeren fachlichen Ergebnis. Die Zeitablesung folgt der vollständigen Beobachtungs- und Datenprüfung in einer eigenen Funktion.

**Fokus B am 2026-12-30.** Der Implementer fuhr in der abgeschlossenen Docker-Kopie unter der Rechnersperre, im Systemd-Scope mit vier CPUs und 4 GiB, die Nullprobe in Bootstrap, Modell, Mock und URL-Leser mit `-count=1`. Alle vier Pakete waren im Fokus grün. Hostlast 16,00/18,79/20,72 → 14,03/17,83/20,26. Je Fänger galt ein frischer Prozess ohne Detektor. Nach Rückstellung waren Mock und Modell im Fokus grün. Zwei ungeänderte Ersetzungen blieben ganz aus der Wertung. Die Fehlergrenze am ungültigen Tag und die Beobachtungen laufen vor der Uhr.

| Zelle | Änderung in der isolierten Kopie | Fänger und tatsächlich beobachteter Fehler | Prozesse |
|---|---|---|---|
| Z12 | Ortsjahr 10000 zulassen. | `TestZeitfensterUhrFehlerfolge` erhielt Erfolg nach einem Uhrzugriff. | 1/1 rot |
| Z10 | Ortsumrechnung durch UTC ersetzen. | `TestZeitfensterOrtUndFaehigkeit` lieferte vor Mitternacht im Westen ID 2 statt 1 und im Osten 1 statt 2. | 1/1 rot |
| Z18 | Nichtkanonisches Datum als Abdeckung abweisen. | `TestZeitfensterBeobachtung` erhielt bei beiden Eigenschaften `ODR-E6003` anstelle von `ODR-E9001`. | 1/1 rot |
| Z17/Z18 | Den Marker als beobachtet ansehen. | `TestZeitfensterDatenrang` erhielt `ODR-E9001` vor der Abweisung des Markers. | 1/1 rot |
| Z16 | Zeitfenster für die Anzahl überspringen. | `TestZeitfensterAnzahl` sah drei statt eines Treffers und null Uhrzugriffe. | 1/1 rot |
| Z15 | Die Staffelung als Bedingung streichen. | `TestZeitfensterRessourcen` sah eine erfolgreiche Collection am ungestaffelten Modell. | 1/1 rot |
| Z15 | Die Kompatibilitätsprüfung beim Einzelzugriff auslassen. | `TestZeitfensterRessourcen` beobachtete Entities.Get und eine Einzelantwort. | 1/1 rot |
| Z3 | Den angefragten Stichtag durch heute ersetzen. | `TestZeitfensterSchnitt` ließ ein am Vortag abgelaufenes Fenster zu. | 1/1 rot |
| Z2/Z8 | Die obere Schnittgrenze strikt setzen. | `TestZeitfensterSchnitt` verlor einen Treffer am Fensterrand. | 1/1 rot |
| Z2 | Bei alleinigem `fromDate` das Ende auf heute setzen. | `TestZeitfensterSchnitt` nahm einen Start am Folgetag an. | 1/1 rot |

Die Tabelle umfasst zehn Wertungen. Die Vorrangformen von Z20 und die Typform aus Z9 werden im nächsten Block eigens geführt.

**Ausgang C (2026-12-30).** Messender Implementer, Prüfung mit `mutationslauf.sh` nach `SPEC-210`, Nullprobe der Liste mit 27 Eingriffen (`798c1b502883d262ca4a58d966708d6513e6c95f0f026250e74a6f76bb81346d`), Hostlast 12,50/11,95/14,79 → 5,51/8,18/12,45. Nullprobe in Bootstrap und Mock rot, Exit 2. Gewertet sind 0 von 27 Mutationen. `TestWerteErreichenVerbraucher` gibt dem Ort einen eigenen Wert und hält den Identitätsvergleich im Root an der vollständigen Tabelle. `TestPaketOhneZustand` und `TestKeineVergabe` verlangen die genaue Tabelle aller Zeitverwendungen. `TestZeitstellenRang` führt 10 Gegenfälle an beiden betroffenen Dateien und an einem weiteren Dateinamen (30 Fälle). Wirkung, Rang und S31 bleiben zusätzlich am Dienst beobachtbar.

**S31 und Invarianten.** Der Dienst akzeptiert allein die Konfiguration `*time.Location`, ihre UTC-Vorgabe im Konstruktor, die Tagesformatkonstante und die eine Zuweisung aus dem Clock-Port. Die Aufrufstelle liegt in `heutigerTag`. Die Registrierung B7 hält einen eigenen Ort und die Versionstabelle die Fähigkeit jedes Dienstes nach `SPEC-139` Nr. 2 und 3. Die drei Pfade der Quelltextprüfung sind im Messblock. Gegenfälle von `TestZeitstellenRang` sind Alias-, Punkt- und Leerimport, Direktaufruf und Funktionswert der Prozessuhr, Prozessort und Nachladen eines Ortes, zusätzlicher Zugriff, Funktionswert des Ports und Zugriff eines fremden Empfängers. Alle 10 Varianten stehen am Konstruktor, im Fenster und in einer weiteren Datei.

**Ausgang C, Paketdiagnose.** Hostlast 6,31/6,48/8,28 → 3,87/5,38/7,51. Die Diagnose mit einer separaten Dreiminutengrenze im limitierten Container endete im Paket `bootstrap` an dieser Grenze bei `TestDiensteAnlegen`. Der Ausgang liefert keinen Zähler für Rotmutationen. Die AST-Prüfung in Mock verlangte beim Übersetzen die Callback-Form von `ast.PreorderStack`. Der Verfahrensweg aus `SPEC-210` Nr. 5 bleibt bei zwei Minuten je Testprozess. Die Einzelproben fahren die zugeordnete Menge separat vor, während und nach den Eingriffen.

**Fokus D am 2026-12-30.** Der messende Implementer fuhr aus dem Slice-Stand die Fälle je Eingriff einmal in einem getrennten Prozess ohne Detektor mit `-count=1`. Sperre, Scope und Docker setzten vier CPUs und 4 GiB mit ausgeschaltetem Swap. Alle vier fokussierten Paket-Nullproben liefen vor und nach Wiederherstellung grün. Hostlast 4,94/5,68/7,06 → 4,75/5,44/6,85. Die Rate gilt je Änderung und Testprozess, die zugeordnete Spalte führt die Ein-Minuten-Hostlast direkt am Prozess. 36 von 42 Einträgen liefen im Fänger kausal rot. Fünf Ersetzungen trafen den Text in dieser Schreibweise gar nicht. Eine sechste blieb in der Übersetzung stecken. Diese sechs Stellen erhalten in Block D2 eine unabhängige Ausführung. Das Paketlimit der Nullprobe aus C bleibt in Kraft.

| Zusage und Eingriff | Mutation der Zusage | Kausal roter Test | Last vorher → nachher | Rotrate |
|---|---|---|---|---|
| Z19-Format | `time.Parse(time.DateOnly, wert)` → `time.Parse(time.RFC3339, wert)` | `TestZeitoptionen` | 5.13 → 5.13 | 1/1 |
| Z19-Jahr | `tag.Year() == 0` → `tag.Year() < 0` | `TestZeitoptionen` | 5.13 → 5.13 | 1/1 |
| Z14-AsOf | `z.FromDate.Gesetzt \|\| z.ToDate.Gesetzt` → `z.FromDate.Gesetzt` | `TestZeitoptionen` | 5.13 → 5.13 | 1/1 |
| Z14-FromDate | `z.AsOfDate.Gesetzt \|\| z.ToDate.Gesetzt &&` → `z.ToDate.Gesetzt &&` | `TestZeitoptionen` | 5.13 → 5.13 | 1/1 |
| Z14-ToDate | `z.AsOfDate.Gesetzt \|\| z.FromDate.Gesetzt &&` → `z.FromDate.Gesetzt &&` | `TestZeitoptionen` | 5.13 → 5.13 | 1/1 |
| Z14-FromGrenze | `wert > z.ToDate.Text` → `wert >= z.ToDate.Text` | `TestZeitoptionen` | 5.13 → 4.88 | 1/1 |
| Z14-ToGrenze | `wert < z.FromDate.Text` → `wert <= z.FromDate.Text` | `TestZeitoptionen` | 4.88 → 4.88 | 1/1 |
| Z19-Schalter | `if p.zeit {` → `if true {` | `TestZeitoptionen` | 4.88 → 4.88 | 1/1 |
| Z19-Ast | `leseZeitoption(idx, wert, ort, z)` → `leseZeitoption(idx, wert, ort, &model.ZeitOptionen{})` | `TestZeitoptionenRang` | 4.88 → 4.88 | 1/1 |
| Z11-Wahl | `if k.Modus == modusMock {` → `if k.Modus == modusRecord {` | `TestWahlSatz` | 4.88 → 5.05 | 1/1 |
| Z11-V4 | `return modus == modusMock && satz.Version == version2` → `return modus == modusMock` | `TestWahlSatz` | 5.05 → 5.05 | 1/1 |
| Z11-Ort | `k.Zeitzone = prozessZeitzone(environ)` → `k.Zeitzone = time.UTC` | `TestStartZeitzone` | 5.05 → 4.80 | 1/1 |
| Z11-Leer | `ok && tz != ""` → `ok && tz == ""` | `TestStartZeitzone` | 4.80 → 4.74 | 1/1 |
| Z11-Zeitzone | `Zeitzone: k.Zeitzone` → `Zeitzone: nil` | `TestWahlZeitzone` | 4.74 → Z11-Uhr | 1/1 |
| Z11-Uhr | `Uhr: h.uhr, Zeitzone: k.Zeitzone` → `Uhr: nil, Zeitzone: k.Zeitzone` | `TestWahlZeitzone` | 4.74 → 4.52 | 1/1 |
| Z12-Konfig | `case k.Uhr == nil &&` → `case false &&` | `TestZeitfensterFehlendeUhr` | 4.52 → 4.52 | 1/1 |
| Z20-Kontext | `if !l.u.Zeit.Angegeben() {` → `if false {` | `TestZeitfensterKontext` | 4.52 → 4.52 | 1/1 |
| Z7-ToDate | `start <= z.ToDate.Text` → `start < z.ToDate.Text` | `TestZeitfensterSchnitt` | 4.52 → 4.64 | 1/1 |
| Z8-Offen | `ende == "" \|\| ende >= von` → `ende == "" && ende >= von` | `TestZeitfensterSchnitt` | 4.64 → 4.64 | 1/1 |
| Z8-Von | `start <= bis` → `start < bis` | `TestZeitfensterSchnitt` | 4.64 → 4.91 | 1/1 |
| Z3-Stichtag | `von, bis = z.AsOfDate.Text, z.AsOfDate.Text` → `von, bis = heute, heute` | `TestZeitfensterSchnitt` | 4.91 → 4.91 | 1/1 |
| Z2-FromDate | `von, bis = z.FromDate.Text, z.FromDate.Text` → `von, bis = z.FromDate.Text, heute` | `TestZeitfensterSchnitt` | 4.91 → 4.75 | 1/1 |
| Z1-Aktuell | `von, bis := heute, heute` → `von, bis := "", "9999-12-31"` | `TestZeitfensterSchnitt` | 4.75 → 4.75 | 1/1 |
| Z12-Ort | `k.Zeitzone = time.UTC` → `k.Zeitzone = time.Local` | `TestPaketOhneZustand` | 4.75 → Z20-Host | 1/1 |
| Z20-Host | `m.k.Uhr.Now().UTC()` → `time.Now().UTC()` | `TestKeineVergabe` | 4.75 → Z20-Funktionswert | 1/1 |
| Z20-Funktionswert | `jetzt := m.k.Uhr.Now().UTC()` → `lies := m.k.Uhr.Now  jetzt := lies().UTC()` | `TestPaketOhneZustand` | 4.93 → Z20-Zweitaufruf | 1/1 |
| Z20-Zweitaufruf | `jetzt := m.k.Uhr.Now().UTC()` → `_ = m.k.Uhr.Now()  jetzt := m.k.Uhr.Now().UTC()` | `TestPaketOhneZustand` | 4.93 → Z18-Integritaet | 1/1 |
| Z18-Integritaet | `model.Optionen{}, bekannt); err != nil` → `model.Optionen{}, bekannt); err != nil && false` | `TestZeitfensterBestandsfehler` | 4.93 → 4.70 | 1/1 |
| Z20-Port | `if !l.u.Zeit.Angegeben() {` → `if false {` | `TestZeitfensterKontext` | 4.70 → 4.70 | 1/1 |
| Z11-B7 | `Zeitzone: k.Zeitzone` → `Zeitzone: nil` | `TestWerteErreichenVerbraucher` | 4.70 → Z04-Auswahl | 1/1 |
| Z16-Weg | `if l.d.Zeitfenster && l.typ.Gestaffelt() {` → `if l.d.Zeitfenster && l.typ.Gestaffelt() && l.u.Ressource.Art != model.RessourceMenge {` | `TestZeitfensterAnzahl` | 4.70 → 4.70 | 1/1 |
| Z15-Unbekannt | `!typ.Gestaffelt() \|\| ` → `false \|\| ` | `TestZeitfensterRessourcen` | 4.70 → 4.72 | 1/1 |
| Z17-Position | `if !ok {` → `if !ok && i == 0 {` | `TestZeitfensterBeobachtung` | 4.72 → 4.72 | 1/1 |
| Z20-Uhr | `jetzt.IsZero() \|\| ` → `entfällt` | `TestZeitfensterUhrFehlerfolge` | 4.72 → Z20-S31 | 1/1 |
| Z20-S31 | `jetzt := m.k.Uhr.Now().UTC()` → `_ = m.k.Uhr.Now()  jetzt := m.k.Uhr.Now().UTC()` | `TestZeitfensterSeiten` | 4.72 → 4.72 | 1/1 |
| Z20-Alias | `pfad == "time"` → `pfad == "time" && imp.Name == nil` | `TestZeitstellenRang` | 4.72 → 4.75 | 1/1 |

**Fokus D2 am 2026-12-30.** Dieselbe Belegung von Scope, Container und Rechnersperre wie D, je Einsatz ein eigener Prozess ohne Detektor mit `-count=1`. Implementer, Hostlast 2,98/4,85/6,56 → 4,26/4,90/6,47. Der Treiber ersetzt die markierte Stelle auf Bytebasis vor der Ausführung und stellt jede Datei zurück. Die Nullprobe aller beteiligten Tests vor und nach dem Block ist grün. Zwölf von dreizehn Messpunkten führten kausal zum erwarteten roten Fänger. Ein konstant gesetzter Stichtag machte die Variable `heute` unbenutzt. Dieser Übersetzungsfehler bleibt außerhalb der Wertung.

| Zusage und Eingriff | Mutation der Zusage | Kausal roter Test | Last vorher → nachher | Rotrate |
|---|---|---|---|---|
| Z19-Doppelt | `gesehen[idx] = true    continue` → `gesehen[idx] = false    continue` | `TestZeitoptionen` | 3.92 → 4.00 | 1/1 |
| Z18-Kalendertag | `tag, err := model.Kalendertag(w, typen[j])` → `tag, err := model.Kalendertag(w, "Edm.DateTimeOffset")` | `TestZeitfensterBeobachtung` | 4.00 → Z9-Kalendertag | 1/1 |
| Z9-Kalendertag | `w.Text[:len(time.DateOnly)]` → `w.Text[:len(time.DateOnly)-1]` | `TestKalendertag` | 4.00 → Z04-Auswahl | 1/1 |
| Z04-Auswahl | `fenster = append(fenster, entities[i])` → `if len(fenster) == 0 { fenster = append(fenster, entities[i]) }` | `TestZeitfensterSeiten` | 4.00 → 3.84 | 1/1 |
| Z04-Aenderung | `fenster = append(fenster, entities[i])` → `if i != 3 { fenster = append(fenster, entities[i]) }` | `TestZeitfensterSeiten` | 3.84 → 3.84 | 1/1 |
| Z6-Abgrenzung | `return v2Satz(d, false)` → `return v2Satz(d, true)` | `TestWahlImport` | 3.84 → 3.93 | 1/1 |
| Z5-Schalter | ` \|\| p.VersatzErhalten` → `entfällt` | `TestGestaffelt` | 3.93 → 4.02 | 1/1 |
| Z12-S31 | `if l.d.Zeitfenster && l.typ.Gestaffelt() {` → `if l.typ.Gestaffelt() {` | `TestZeitfensterOrtUndFaehigkeit` | 4.02 → 4.02 | 1/1 |
| Z20-S31-Zweitruf | `jetzt := m.k.Uhr.Now().UTC()` → `jetzt := m.k.Uhr.Now().UTC()  _ = m.k.Uhr.Now()` | `TestZeitfensterKontext` | 4.02 → 4.02 | 1/1 |
| Z5-Mehrfach | `if p.zeit {` → `if false {` | `TestZeitoptionenRang` | 4.02 → 4.02 | 1/1 |
| Z17-LeereMenge | `bekannt != nil && !bekannt(name)` → `bekannt != nil && !bekannt(name) && len(entities)>0` | `TestZeitfensterLeereMenge` | 4.02 → 3.94 | 1/1 |
| Z20-Rang | `if d.Zeitfenster && u.Zeit.Angegeben()` → `if false && d.Zeitfenster && u.Zeit.Angegeben()` | `TestZeitfensterRang` | 3.94 → 3.94 | 1/1 |

**Fokus D3 am 2026-12-30.** Dieselbe Belegung von Scope, Container und Rechnersperre wie D, je Einsatz ein eigener Prozess ohne Detektor mit `-count=1`. Implementer, Hostlast gemäß Tabelle. Alle drei berührten Paket-Nullproben grün vor und nach dem Block. Die Seitentests prüfen alle fünf Fensterformen mit drei Blättermodi und drei Seiten über den Tageswechsel (45 Fälle). Die Konstante anstelle des heutigen Tags nimmt die Variable im Ausdruck auf und übersetzt dadurch. Sechs Stellen kausal rot. Der Austausch des direkten nil-Ortes UTC gegen einen West-Versatz um sechs Stunden ließ den bisherigen UTC-Fall um 23:30 grün. Die erweiterte Standorttabelle nimmt deshalb Mitternacht, eine Sekunde danach und 23:59:59 am Folgetag sowohl mit als auch ohne aktivierte Fähigkeit auf. Zeitprobe D4 fragt dieselbe Verschiebung und ihren östlichen Gegenfall.

| Zusage und Eingriff | Mutation der Zusage | Kausal roter Test | Last vorher → nachher | Rotrate |
|---|---|---|---|---|
| Z21-Wiederholung | `paar[0], paar[1], heute` → `paar[0], paar[1], heute[:0]+"2026-03-01"` | `TestZeitfensterSeiten` | 5.32 → 5.32 | 1/1 |
| Z09-Offset | `edm == "Edm.DateTimeOffset" && w.Art == ArtDateTimeOffset && KanonischerZeitpunkt(w.Text)` → `edm == "Edm.DateTimeOffset" && w.Art == ArtDateTimeOffset` | `TestKalendertag` | 5.32 → Z12-Zeitwert | 1/1 |
| Z13-Snapshot | `gehalten, ok, err := p.NehmeAn(` → `_ = m.k.Uhr.Now()  gehalten, ok, err := p.NehmeAn(` | `TestZeitfensterSeiten` | 5.29 → 5.29 | 1/1 |
| Z19-Leser | `return fehler(model.URLWert, ort)  }` → `return fehler(model.URLWert, "query/1")  }` | `TestZeitoptionenRang` | 5.29 → Z20-Verlust | 1/1 |
| Z20-Verlust | `jetzt := m.k.Uhr.Now().UTC()` → `jetzt := m.k.Uhr.Now().UTC()  _ = m.k.Uhr.Now()` | `TestZeitfensterKontext` | 5.03 → 5.03 | 1/1 |
| Z20-Frueh | `tage, err := beobachteteGrenzen(` → `_ = m.k.Uhr.Now()  tage, err := beobachteteGrenzen(` | `TestZeitfensterDatenrang` | 5.03 → 5.03 | 1/1 |

**Fokus D4 am 2026-12-30.** Der Implementer fuhr je Fall einen Testprozess ohne Detektor unter derselben Sperre, den 4-CPU- und 4-GiB-Grenzen, Last 3,20/4,62/6,10 → 3,89/4,71/6,12. Die Probe im Mock vor und nach den beiden Eingriffen ist grün. Bei sechs Stunden westlichem Versatz wird an der UTC-Grenze der falsche Schlüssel 1 geliefert. Bei sechs Stunden östlichem Versatz trifft es Schlüssel 2 am vorherigen Abend und 3 am Abend desselben Tags. Beide statisch fehlerfreien Eingriffe werden am Aufrufer rot.

| Zusage und Eingriff | Mutation der Zusage | Kausal roter Test | Last vorher → nachher | Rotrate |
|---|---|---|---|---|
| Z12-Zeitwert | `k.Zeitzone = time.UTC` → `k.Zeitzone = time.FixedZone("West", -6*60*60)` | `TestZeitfensterOrtUndFaehigkeit` | 3.89 → 3.89 | 1/1 |
| Z12-Zonenort | `k.Zeitzone = time.UTC` → `k.Zeitzone = time.FixedZone("Ost", 6*60*60)` | `TestZeitfensterOrtUndFaehigkeit` | 3.89 → 3.89 | 1/1 |

**Werkstand zur Integration.** Der direkte Einsatz des UTC-Orts hat die 30 Gegenfälle und die typisierten Zeilen von B7 im fokussierten Paketlauf am 2026-12-30 erreicht (Bootstrap, Modell, Mock, Leser grün, Hostlast 5,54/5,89/7,21 → 5,57/5,86/7,16). Der Erstlauf von Lint fand drei zu hohe Komplexitätswerte an der Optionswahl, der Portpflicht für die Uhr und der Beobachtung der Zeitgrenzen. Die Wahl der drei Namen, die bedingte Uhrpflicht und die Umwandlung der beobachteten Paare sind eigenständig gefasst. Das Handbuch zeigt die obere Grenze als konkretes Datum. Die erste Wortwahl traf den Planungssensor. Abschluss und Review bleiben bis zum integrierten Gate offen.

**Handbuch Z10.** Der Tabellenfall für `toDate` allein nennt die inklusive obere Grenze für den Beginn der Scheiben.

**Feldprüfung Z12.** Das erste integrierte Gate auf `46ff2f07` meldete bei `TestMockerFelder` 19 Felder statt der erwarteten 17. Der Test prüft Anzahl, Namen und Arten aller 19 Konfig-Felder sowie die exakten Typen von Uhr und Zeitzone. Beim Dienst prüft er alle sieben Namen und Typen einschließlich des Wahrheitswerts der Fähigkeit.

**Feldbestand Z12, Ergänzung am 2026-12-30.** Im begrenzten Docker-Lauf der Klasse andere lief `TestMockerFelder` vor und nach den drei Eingriffen grün. Jeder Eingriff lief in einem eigenen Prozess mit `-count=1`. Messende ist der jeweilige Prozessausgang. Die Last nennt den Einminutenwert des Rechners.

| Zusage | Mutation | Kausal roter Test | Last vorher → nachher | Rotrate |
|---|---|---|---|---|
| Z12 Uhrtyp | Strukturgleiche anonyme Schnittstelle statt support.Clock | `TestMockerFelder` | 13.52 → 13.24 | 1/1 |
| Z12 Konfig-Felder | Ein Feld Extra in Konfig ergänzen | `TestMockerFelder` | 13.24 → 13.24 | 1/1 |
| Z12 Dienst-Felder | Ein Feld Extra im Dienst ergänzen | `TestMockerFelder` | 13.24 → 12.90 | 1/1 |

## 4. Trigger

**Start:** [welle-odata-v2](../done/welle-odata-v2.md) und [`slice-metadata-xml-typen`](../done/slice-metadata-xml-typen.md) in `done/`, [`slice-v2-paging-modi`](../done/slice-v2-paging-modi.md) und [`slice-v2-datetimeoffset`](../done/slice-v2-datetimeoffset.md) liegen auf `main` in `done/`; Vertrag entschieden. Die gemeinsamen Parser-, Mock-Ausführungs- und Bootstrap-Dateien werden nach den Paging-Modi integriert. Läuft nicht zugleich mit [`slice-v2-fremdoptionen`](../in-progress/slice-v2-fremdoptionen.md) (derselbe Leser). **Marke:** setzt der Planner nach `SPEC-128` Nr. 1 vor Code auf der tatsächlichen Startbasis. Der vollständige B2-Anker trägt die Cursor- und Snapshot-Lieferung.

~~~groessenmarke
basis: caeaa3f861a80dd9a439b235a015d3fafb18c6b7
pfad: src/adapters/driven/odata/urlparserv2/parser.go
pfad: src/adapters/driven/odata/urlparserv2/query.go
pfad: src/adapters/driven/odata/urlparserv2/zeitoptionen.go
pfad: src/adapters/driven/odata/urlparserv2/zeitoptionen_test.go
pfad: src/adapters/driven/odata/urlparserv2/query_test.go
pfad: src/hexagon/model/url_ast.go
pfad: src/hexagon/model/abfrage.go
pfad: src/hexagon/model/zeitfenster.go
pfad: src/hexagon/model/zeitfenster_test.go
pfad: src/hexagon/ports/outbound/codec_satz.go
pfad: src/hexagon/services/mock/mock.go
pfad: src/hexagon/services/mock/lesen.go
pfad: src/hexagon/services/mock/blaettern.go
pfad: src/hexagon/services/mock/zeitfenster.go
pfad: src/hexagon/services/mock/zeitfenster_test.go
pfad: src/hexagon/services/mock/fakes_test.go
pfad: src/hexagon/services/mock/konfig_test.go
pfad: src/hexagon/services/mock/schreiben_weitere_test.go
pfad: src/hexagon/services/mock/kein_zustand_test.go
pfad: src/hexagon/services/mock/zustand_test.go
pfad: src/hexagon/services/mock/lesen_pflichten_test.go
pfad: src/bootstrap/konfig.go
pfad: src/bootstrap/start.go
pfad: src/bootstrap/wurzel.go
pfad: src/bootstrap/version.go
pfad: src/bootstrap/start_test.go
pfad: src/bootstrap/wurzel_test.go
pfad: src/bootstrap/version_wahl_test.go
pfad: src/bootstrap/v2_ursache_test.go
pfad: tests/integration/v2_rundlauf_test.go
pfad: tests/e2e/stufe_v2_zeitscheiben_test.go
pfad: tests/e2e/stufe_admin_test.go
produktcode: 400
fakes: 0
schaetzung: 2080
marke: 2900
~~~

Die Größenmarke misst Einfügungen und Löschungen aus `git diff --numstat <Basis>..<letzter Commit des Slice>` über die Blockpfade, Tests eingeschlossen. Vorab gerechnet: 21 Zeilen andere, 0 nebenläufig, 400 Produktcodezeilen (Parser/AST 100, Zeitfenster/Modell 130, Mock 100, Root 70), bestehende Clock-/Port-Fakes. Schätzung 2080, Marke 2900. Die Typisierung, Zeitfenster-Ausführung und Uhrbindung bilden einen gemeinsamen Lieferwert. Startbasis nach B2, gemeinsame Parser- und Mock-Pfade seriell.

**Rückführungen:** `in-progress` → `next` bei einer Schnittfrage nach `SPEC-128` Nr. 1 auf der Startbasis; `in-progress` → `open` bei einer Randform ohne Vertragsort.

**Messpfad Z4.** Die Admin-Stufe bindet den Binärfall neben dem V2-Zeitformat über einen weiteren Untertest ein. Die Registrierungszeile in `tests/e2e/stufe_admin_test.go` zählt zum Messblock nach `SPEC-128` Nr. 4. Fall und Registrierung sind Teil des geplanten Binärbelegs. Die Marke bleibt bei 2900.

**Messpfad Z12/Z20.** Die bestehende Sperre für den Import einer Host-Uhr umfasst auch das Schreiben. Der Quelltextfänger `TestKeineVergabe` in `src/hexagon/services/mock/schreiben_weitere_test.go` bindet die vollständige Zugriffstabelle der Zeitzone zusammen mit `TestPaketOhneZustand` ein. Die weitere Testdatei zählt mit. Die Vertragsgrundlage sind `SPEC-195` Nr. 11 und 12, `SPEC-178` Nr. 4 und `SPEC-139` Nr. 2 und 3. Die Marke bleibt bei 2900.

**Messpfad Z12.** Die Reflexionsprüfung in `src/hexagon/services/mock/kein_zustand_test.go` bindet die Felder aus `SPEC-178` Nr. 4 und prüft die Zustandsgrenze aus `SPEC-195` Nr. 12. Der bestehende Test zählt nach `SPEC-128` Nr. 4 zum Messblock. Die Marke bleibt bei 2900.

## 5. Closure-Trigger

DoD vollständig, Review und Verifikation ohne offenes HIGH oder MEDIUM, `make gates` grün, Closure-Notiz mit Lerneintrag in §7.

## 6. Risiken und offene Punkte

**Feldbestand Z12.** Ein zusätzliches Feld kann unzulässigen Zustand tragen. **Ausgang:** eingetreten und im Slice behoben für den Abgleich der Konfig mit den neuen Feldern. `TestMockerFelder` prüft die zulässige Feldmenge von Mocker, Konfig und Dienst und die Typen der zeitbezogenen Felder gemäß `SPEC-195` Nr. 1 und 12 und `SPEC-178` Nr. 4.

**Nullprobe Z11/Z12/Z20.** Die Nullprobe der 27 Mutationseinträge meldete Bootstrap und Mock rot. Die zwei Quelltextfänger im Mock behandeln bisher auch die typisierte Zeitzone und Formatkonstanten wie einen Zugriff auf die Host-Uhr. Der Fänger über die Produktionsdateien prüft jede Importart und jede Stelle des Zeitpakets auf den genauen erlaubten Gebrauch. Die einzige Quelle der Uhr ist S31. Eine Mutation mit einer zusätzlichen Uhrstelle und eine indirekte Bindung an einen Funktionswert müssen rot werden. **Ausgang:** eingetreten und im Slice behoben. Die fokussierte Nullprobe mit den Strukturhängern trägt die Änderungen im Arbeitsbaum.


**Betriebsfolge Z10/Z11.** Der [Abschnitt Zeitscheiben](../../../user/benutzerhandbuch.md#zeitscheiben) beschreibt den Prozessort, den UTC-Tag der Daten, den Stichtag auf Folgeseiten, die zwei Änderungen an einem Tag und die Beobachtung beider Grenzen. Die Handbuchprüfung A7 meldete eine Planungsformulierung. Die Tabelle nennt die inklusive Obergrenze von `toDate` und schließt bereits beendete Scheiben ein.


**Pfadprüfung Z12.** Der vorhandene Reflexionsfänger `TestNewKonfig` zählt alle Schnittstellenfelder. Der zusätzliche Uhr-Port erfordert seinen Nachzug in `src/hexagon/services/mock/konfig_test.go`. Der Pfad gehört zum Messblock, die Marke bleibt bei 2900. **Ausgang:** entfallen, der fokussierte Lauf bestätigt 14 Felder und die bedingte Uhrpflicht.

- **F1, `toDate` allein** — **Ausgang:** entfallen, entschieden (Owner, 2026-12-03, `SPEC-178` Nr. 3): jede Zeitscheibe mit Starttag ≤ T unabhängig vom Ende. Das umfasst auch vergangene Scheiben und trägt die zweite Abfrage mit `toDate=9999-12-31`.
- Zeitzone — **Ausgang:** entfallen, entschieden (`SPEC-178` Nr. 4, `SPEC-139` Nr. 2/3). *Heute* folgt der einmal bei Start gebundenen Prozesszone bzw. UTC, der gespeicherte Zeitwert dem UTC-Kalendertag. Direktes Build erhält den typisierten Ort. Der Uhr-Port ist die vorhandene eine Root-Uhr; neue Fähigkeit pro Dienst und Aufrufstelle S31 nach Datenprüfung. Keine Uhrablesung bei gehaltenen Folgeseiten, ausdrücklichen Zeitoptionen oder sonst ausgeschlossener Ressource.

**Vertrag:** `SPEC-178` (Leser Nr. 1, gestaffelt Nr. 2, Wirkung Nr. 3, heute Nr. 4) und `SPEC-173` Nr. 11 (Namen, Einhängestelle `WithZeit()`), der Architect hat ihn vor dem Start geschrieben. **Ressourcen- und Fehlerentscheidungen** (Architect, `SPEC-178` Nr. 3 bis 5): (1) die Einzel-Entity weist jede der drei Optionen als `option` ab, statt „wie Collection“ zu filtern: der Schlüssel einer Zeitscheibe nennt `startDate`, ein Fenster darüber ist ohne Sinn und ein Filter machte `GET Entity(...)` einer vergangenen Zeitscheibe zu `404`; ohne Option liest sie die genannte Zeitscheibe; (2) Typ der Properties: `Edm.DateTimeOffset` (in V2 `Edm.DateTime`) oder `Edm.Date`, Tag in UTC; `null` ist offen; (3) `fromDate` nach `toDate` und `asOfDate` mit einer der beiden sind `wert` (`400`), nicht `option`.

**Raster Operation × Argumentart** (`AGENTS.md` §3.16; Ort je Zeile in der Spalte *Ort*, Entscheidung in §1 und im Vertrag; Fänger: ein Test je Zelle, Mutation je Zeile):

| Argumentart | `fromDate` | `toDate` | `asOfDate` | Ort | Fänger |
|---|---|---|---|---|---|
| Alle drei Zeitoptionen fehlen (gestaffelte Collection/Anzahl) | heute | heute | heute | `SPEC-178` Nr. 3 und 4 | Z1,Z10,Z19 |
| Nur jeweils diese Option gesetzt | [F,F] | Starttag ≤ T unabhängig vom Ende | gültig an D | `SPEC-178` Nr. 3 | Z2,Z3,Z7 |
| `fromDate` und `toDate` gesetzt | Schnitt [F,T] | Schnitt [F,T] | gilt nicht, kein `asOfDate` | `SPEC-178` Nr. 3 | Z2,Z14 |
| leer (`fromDate=`) | `wert` (`400`) | `wert` | `wert` | `SPEC-178` Nr. 1 | Z19 |
| `9999-12-31` | gültig, Zukunft | gültig, offen | gültig | `SPEC-178` Nr. 1, 2 | Z19,Z8 |
| `0001-01-01` und `0000-01-01`, `10000-01-01` | gültig / `wert` / `wert` | dito | dito | `SPEC-178` Nr. 1 | Z19 |
| Datum vor `startDate` aller Scheiben | leeres Ergebnis, gültig | leeres Ergebnis | leeres Ergebnis | `SPEC-178` Nr. 3 | Z2,Z7,Z8 |
| Tag F gleich `endDate` einer Scheibe / einen Tag danach; Tag T gleich `startDate` / einen Tag davor; Tag D gleich `startDate`, gleich `endDate`, einen Tag davor, einen Tag danach | F: schneidet / schneidet nicht | T: trifft / trifft nicht | D: gültig / gültig / nicht / nicht | `SPEC-178` Nr. 2 | Z2,Z8 |
| `endDate=null` / `startDate=null` | Ende offen / Start von jeher | Ende offen / Start von jeher | Ende offen / Start von jeher | `SPEC-178` Nr. 2 | Z8,Z18 |
| ungültige Form / unmögliches Datum (`2026-02-30`, `2025-02-29`, `2026-1-1`, mit Uhrzeit) | `wert` | `wert` | `wert` | `SPEC-178` Nr. 1 | Z19 |
| `fromDate` > `toDate` (gleiche Tage sind gültig) | `wert` | `wert` | – | `SPEC-178` Nr. 1 | Z14,Z19 |
| `asOfDate` zugleich mit `fromDate` oder `toDate` | `wert` | `wert` | `wert` | `SPEC-178` Nr. 1 | Z14,Z19 |
| jede Option zweimal | `option_doppelt` | dito | dito | `SPEC-178` Nr. 1 | Z14,Z19 |
| Set ohne `startDate` oder `endDate` oder mit abweichendem Zeittyp (in V2 auch mit `VersatzErhalten` wahr) | `ODR-E6006` (`option`) | dito | dito | `SPEC-178` Nr. 3, `SPEC-174` Nr. 3 | Z5,Z15 |
| Properties nicht beobachtet (Teilprojektion), fehlend oder Marker in beliebiger Entity des Sets | `ODR-E6003`, auch ohne Option und wenn Entity später aus dem Fenster fiele | dito | dito | `SPEC-178` Nr. 3 | Z17 |
| Ungültige gespeicherte kanonische Zeit nach erfolgreicher Beobachtungsprüfung | `ODR-E9001` | dito | dito | `SPEC-178` Nr. 3, `SPEC-196` Nr. 3 d | Z18 |
| `/$count` | zählt Zeitfenster und Filter, gleich `__count` der Collection vor Seitenschnitt | dito | dito | `SPEC-178` Nr. 3 | Z16 |
| Einzel-Entity | `ODR-E6006` (`option`); ohne Option die genannte Scheibe | dito | dito | `SPEC-178` Nr. 3 | Z15,Z20 |
| `$expand` zugleich | `ODR-E6006` (`option`) | dito | dito | `SPEC-178` Nr. 3 | Z15 |
| Andere gültige Schreibweise (`fromdate`, `FROMDATE`) / unbekannter Name mit `$` | `Sonstige` ohne `WithFremdoptionen()`; mit jener Einhängung `option`; `$fromDate`: `option_name` | entsprechend `toDate` | entsprechend `asOfDate` | `SPEC-173` Nr. 4 und 11, `SPEC-178` Nr. 1 | Z5,Z19 |
| `WithZeit()` fehlt / gesetzt | gültiger Name in `Sonstige` / verarbeitet | dito | dito | `SPEC-173` Nr. 11, `SPEC-178` Nr. 1 | Z5,Z19 |
| Zusammen mit `$filter`, `$orderby=startDate,seqNumber`, `$top` | Fenster und Filter gelten zugleich, Ordnung nach `$orderby` | dito | dito | `SPEC-178` Nr. 3, `SPEC-191` Nr. 2 | Z16,Z13 |
| Zwei Scheiben mit demselben `startDate` | beide, Ordnung nach `seqNumber` bei `$orderby`, sonst Schlüssel | dito | dito | `SPEC-178` Nr. 3 | Z4 |
| Keine Zeitoption, Tageswechsel der UTC-/Ortszone | *heute* einmal aus Root-Uhr und gebundener Zone | dasselbe | dasselbe | `SPEC-178` Nr. 4 | Z10,Z21 |
| Uhr fehlt bei aktiver bzw. inaktiver Fähigkeit | `New`: `ErrUngueltig` ohne Port / angenommen | dito | dito | `SPEC-178` Nr. 4 | Z12 |
| Heute: Nullzeit, UTC-Jahr oder Ortsjahr außerhalb 0001..9999 | `ODR-E9001` ohne Wert, nur wenn Uhr gebraucht wird | dito | dito | `SPEC-178` Nr. 4, `SPEC-114` Nr. 3 | Z12 |
| `TZ` fehlt/leer/UTC/gültig abweichend/nicht auflösbar; direktes Build nil/Ort | UTC / UTC / UTC / Prozesszone / UTC; typisierter Ort im direkten Build | dito | dito | `SPEC-139` Nr. 2 | Z11 |
| `$metadata` nach erfolgreichem URL-Lesen | ohne Wirkung | dito | dito | `SPEC-178` Nr. 3 | Z15 |
| Record, Replay, Import | unverändert, Beobachtung | dito | dito | `SPEC-178` (Kopf) | Z6 |

**Operation × Abbruch und Wiederholung** (Ort jeder Zelle, Fänger in §3):

| Operation | Fehlend/leer | Fremd/ungültig | Abbruch oder Fehler | Wiederholung | Fänger |
|---|---|---|---|---|---|
| `ParseURL`: drei Zeitnamen | fehlend kein AST-Wert, leer `wert` (`SPEC-178` Nr. 1) | Datum/Wert/Name nach Nr. 1 und `SPEC-173` Nr. 11, Duplikat und Paare | kein ctx, reine Funktion (`SPEC-160` Nr. 1); Lese- und Optionsfehler vor Mock | gleiche Texte, gleiches Resultat (`SPEC-160` Nr. 3) | Z19,Z20 |
| Collection, `/$count` mit/ohne Zeitoption | Raster oben, Zeitfenster nach `SPEC-178` Nr. 3 | Zeitoption an nicht gestaffeltem Set `option`, Set unbekannt zuvor nach `SPEC-196` Nr. 2 | Fehler vorheriger Ports und Kontext nach `SPEC-195` Nr. 2 und 3; Uhr ohne ctx (`SPEC-178` Nr. 4, 5), Abbruch an nächster Kontextprüfung | gleiches Datum und Bestand gleiche Auswahl, geänderter Tag bei neu gelesener Anfrage (`SPEC-178` Nr. 4, 6) | Z1–Z20 |
| Snapshot-Folgeseite | kein Token neue Erstanfrage (`SPEC-177` Nr. 6 a) | Tokenprüfung nach `SPEC-177` Nr. 6 b und 7 c nach Ressourcenprüfung (`SPEC-178` Nr. 5) | Kontextfehler nach `SPEC-177` Nr. 6 e/f; keine S31 oder S6/S7 für angenommene gehaltene Seite | gehaltenes Fenster auch nach Tageswechsel (`SPEC-178` Nr. 4, `SPEC-177` Nr. 6 b) | Z13,Z20,Z21 |
| Einzel-Entity / `$metadata` | bestehende Ressource ohne Fenster (`SPEC-178` Nr. 3) | Einzel-Entity weist jede gültige Zeitoption nach Schlüssel-/Filterregel ab, `$metadata` ignoriert sie (`SPEC-178` Nr. 3) | URL- und Portfehler nach `SPEC-195` Nr. 2, 3 und 9, keine S31 | gleiches Resultat bei gleichem Zustand (`SPEC-195` Nr. 12) | Z15,Z20 |

**Rangpaare** (je Fänger aus §3, Schleife über betroffene Zeitnamen/Positionen, beide Query-Reihenfolgen, wenn zutreffend):

| Früherer Verstoß | Späterer Verstoß | Urteil und Ort | Fänger |
|---|---|---|---|
| ungültiges Datum, leerer Wert, Duplikat, unverträgliches Datumspaar | Kompatibilitätsfehler (Paging/Filter/`$expand`) | URL-Fehler der Klasse `ungueltig` vor `option` etc.; unter ungültigen Optionsfehlern Leserfolge (`SPEC-173` Nr. 6, `SPEC-178` Nr. 1, 5) | Z14,Z19,Z20 |
| Workspace/Metadaten/Set unbekannt oder Portfehler | Zeitoption an unpassender Ressource/Set, ungültiges gelesene Token | früherer Fehler vor Coverage (`SPEC-195` Nr. 3, `SPEC-196` Nr. 2, `SPEC-178` Nr. 5) | Z15,Z20 |
| Set-/Ressourcen-Zeitkompatibilität | syntaktisch zulässiges, ursprungsloses/verfallenes Snapshot-Token, strikte Coverage | `ODR-E6006` an erster betroffener Zeitoption, keine Token-Deutung, Coverage-/Entity-Lesung (`SPEC-178` Nr. 3 und 5) | Z15,Z20 |
| Ungültiger Schlüssel oder `$filter` an Einzel-Entity | Zeitoption | Schlüssel-/Filterfehler vor `option` (`SPEC-196` Nr. 7 a/b, `SPEC-178` Nr. 3) | Z15,Z20 |
| Strikte Coverage, Entity-Port oder Deuten scheitert | unbeobachtete/ungültige Zeit-Property oder Uhr | früherer Fehler, keine S31 (`SPEC-178` Nr. 5) | Z17,Z18,Z20 |
| Fehlende Beobachtung einer Zeit-Property | ungültiger konkreter Zeitwert oder fehlerhafte Uhr | `ODR-E6003`, vor Zeitprüfung/Uhr (`SPEC-178` Nr. 3 und 5) | Z17,Z18,Z20 |
| Ungültiger konkreter gespeicherter Zeitwert | fehlerhafte Uhr | `ODR-E9001` vom Payload, keine S31 (`SPEC-178` Nr. 3 und 5) | Z18,Z20 |

Der Fänger je Ressourcenweg führt GET/HEAD und die drei Optionen einzeln, die zulässigen und unzulässigen Paare mit der Lage im Text. Die Port-Fakes zählen jede Operation; die Uhr-Fake zählt S31 einzeln, über alle Wege und bei mehreren Entities. §3 führt Z1–Z21 mit Mutation und Klasse. Der Planner rechnet die Marke vor Code anhand der tatsächlichen Startbasis neu.

- Folge im Betrieb im Handbuch — **Ausgang:** entfallen, siehe Betriebsfolge Z10/Z11 und Katalogprüfung der Verifikation.

## 7. Closure-Notiz

Code-Review `2026-12-30-slice-v2-zeitscheiben` zu `003e49e5`.
Verifikation `2026-12-30-slice-v2-zeitscheiben-verifikation` zu `3b47d446`.

**Lieferung.** Z1 bis Z21 belegen die Tagesauswahl und Fehlerfolge. Am Binary liegen Vergangenheit, Gegenwart und Zukunft im selben Bestand. Das Handbuch beschreibt die Abfrage ohne Parameter und die Abfrage der Historie. BEO-REPO/zeitscheiben-ohne-datumsparameter-liefern-nur-die-heutige-scheibe ist für den Mock entschieden.

**Belege.** Review und Verifikation oben schließen ohne Befund. Das Vollgate aus §3 lief grün mit frischen Stufen test und race und Cache für Build, Werkzeuge, Abhängigkeiten und Katalog. Die Messung ergibt 1325 von 2900 Zeilen.

**Lerneintrag.** Beim Prüfen einer einzigen Uhrquelle die typisierte Zone und Formatkonstanten in der Nullprobe zulassen. Einen weiteren Uhrzugriff auch über die Bindung eines Funktionswerts prüfen. Der Sensor liegt in `src/hexagon/services/mock/zustand_test.go TestZeitstellenRang`.

**Integration.** Die sechs gemeinsamen Pfade aus §4 des SAP-Plans werden mit der Aufnahme in main frei.

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** Berührt ist allein der Default `*`. **Vorgelagert — offene Beobachtungen sichten:** Der Planner zählt beim Start erneut. Auf b693a206 relevant: BEO-REPO/zeitscheiben-ohne-datumsparameter-liefern-nur-die-heutige-scheibe (1), zwei-zeitregeln-ueberlagern-sich-an-der-grenze (1), randform-erst-im-review-entschieden (54), menge-ohne-ihre-positionen (36), folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch (9). Alle berührten Sub-Areas GF.
