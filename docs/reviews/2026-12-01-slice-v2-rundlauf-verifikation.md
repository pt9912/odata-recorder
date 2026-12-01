# Verifikationsbericht: slice-v2-rundlauf — 2026-12-01

**Art:** DoD- und Entscheidungs-Konformität, Plan-gegen-Code-Diff, Kriterium der Welle `welle-odata-v2`.

**Gegenstand:** `c745de5d` (Zweig `slice-v2-rundlauf`, enthält `main` bis `71add0e7`). **Modell:** claude-sonnet-5-5.

**Eingang:** Plan `slice-v2-rundlauf`, `2026-12-01-slice-v2-rundlauf-review` (F-1 bis F-6), Commits des Zweigs. Ein eigener Bericht des Implementers lag nicht vor; seine Belege sind allein die Tabellen in §3 des Plans.

**Entscheidungen:** [ADR-0011](../plan/adr/0011-versionierter-adapter-fuer-odata-v2.md) und [ADR-0001](../plan/adr/0001-implementierungssprache-go.md): kein Produktcode im Diff, `make a-check` in `make gates` grün; ohne Befund.

## Verdikt

- Die drei Liefer-Punkte der DoD sind erfüllt, mit einer Lücke geringer Schwere (V-1).
- `make gates` ist grün; `test`, `race`, `handbuch` und `katalog` liefen dazu frisch.
- Das Kriterium der Welle zum Rundlauf ist belegt.
- F-1 und F-2 des Reviews sind geschlossen, ebenso F-3, F-4 und F-6; F-5 bleibt als Information.
- Die Closure-Pflichten sind offen (V-3). Der Slice ist verifiziert, aber noch nicht reif für `done/`.

## Sensoren (eigene Läufe)

Unter der gemeinsamen Sperre; Host mit zweiter Linie, Last (erster Wert) zwischen 3,8 und 39.

| Lauf | Ergebnis |
|---|---|
| `make test` mit `--no-cache-filter test` | grün, `pruefung test: ok` (293,8 s) |
| `make test-race` mit `--no-cache-filter race` | grün; `tests/integration` 107,7 s, `src/bootstrap` 326,0 s |
| `make gates` | grün (Exit 0) |
| `make handbuch-check`, `make katalog-check` mit `--no-cache-filter handbuch,katalog` | `pruefung handbuch: ok`, `katalog: ok` |
| Größenmarke (in `make gates`) | `ok, Messung 2042 von Marke 2800` |

**Aus dem Cache in `make gates` (`CACHED`):** die Läufe der Stufen `build`, `test`, `race`, `groessenmarke`, `handbuch`, `katalog`, `lint` und `zeichen`. `test`, `race`, `handbuch` und `katalog` sind durch die frischen Läufe oben gedeckt. `build`, `lint`, `groessenmarke` und `zeichen` sind nicht eigens neu gefahren.

`make gegenproben` ist nach Auftrag nicht gefahren.

## DoD

| Punkt | Stand | Beleg |
|---|---|---|
| Rundlauf in `make test` (E1 bis E13, B01 bis B19, Mutationen, Raten, Laufzeit) | erfüllt | `make test` grün; 23 Tests `TestV2…` in `tests/integration`, 3 in `src/bootstrap`; Zählprüfungen der Tests gleichen den Mengen der Tabelle; §3 führt Mutationen je Zeile, Raten B18 mit Prozessen und Messendem, Laufzeit mit Last; Stichproben unten. B17: im Diff ist kein Test von `welle-mock` geändert |
| Kapitel OData V2, Beispiel, `make handbuch-check`, `make katalog-check` | erfüllt, V-1 | beide frisch grün; Sätze am gebauten Binary beobachtet (unten); keine Kennung der Planung im Kapitel |
| Sendungen 1 bis 3 | erfüllt | `TestV2Kopfzeilen`, `TestV2LiteralFormen`, `TestV2SchluesselLiteral`, `TestV2Antwortarten`, `TestV2Methoden`; Kennungen der Geber stehen in §1. Ob der Bericht des Implementers sie je Sendung nennt, ist nicht prüfbar |
| `make gates` | erfüllt | oben |
| Review | erfüllt | Report liegt; seine blockierenden Befunde sind hier nachgeprüft |
| Doku-Update, Handbuch-Kapitel | erfüllt | Spezifikation und Handbuch im Zweig |
| Closure-Notiz, Register, Ausgang je Risiko, Paarungen | offen | V-3 |

## Befunde des Reviews

| Befund | Stand | Beleg |
|---|---|---|
| F-1 (Filter-Literale ohne Fänger) | geschlossen | Mutationen des Reviews und sieben eigene rot (unten) |
| F-2 (Begriff Kompatibilitätsfehler) | geschlossen | `SPEC-174` *Begriff* und Nr. 8 umfassen `ODR-E6006` und `ODR-E6001`; das Kriterium der Welle nimmt den Begriff von `LH-FA-17` |
| F-3 (überholte Sätze) | geschlossen | Spezifikation (Änderungszeile, `SPEC-172` *Ungeprüft*) und §6 des Plans berichtigt |
| F-4 (Kommentar `TestV2UnbekanntesSet`) | geschlossen | Kommentar nennt keinen Funktionsimport |
| F-5 (INFO, nur der Detektor) | unverändert | Information |
| F-6 (`STRICT_COVERAGE` in V2) | geschlossen | `TestV2Abdeckung`, 2 Werte × 4 Anfragen |

## Eigene Mutationen

Wegwerfkopie aus `git archive c745de5d`, Container ohne Netz, 4 GiB, 4 CPU; Läufe `go test -count=1`. Ohne Mutation: `TestV2…` grün.

| Mutation | Ausgang |
|---|---|
| Review M1 (`datetime'…'` abgewiesen), M2 (`guid'…'`), M3 (Suffix `L`; Suffix `M`) | je rot in `TestV2LiteralFormen` |
| `-INF` ist ungültig statt `literal_typ` | rot |
| `INF` ist ein Name | rot |
| Präfix `datetimeoffset` ungültig | rot |
| Präfix `geometry` ungültig | rot |
| Exponent mit `-` ungültig | rot |
| großes `E` im Exponenten ungültig | rot (am Fall `1.5E-3`) |
| Suffix `D` ungültig | rot |
| leere Collection ohne `$inlinecount` mit `results` `null` | rot in `TestV2Leer` (vier Wege) |
| allein das leere Set ohne `results` | rot in `TestV2Leer` |
| nicht unterstützter Typ im Filter ist `typ_unvertraeglich` | rot in `TestV2WeitereFolgen` |
| Navigation im Filter ist `eigenschaft_unbekannt` | `tests/integration` **grün**; rot allein in den Tests von `src/hexagon/model` (V-1) |
| B18: der Schreiber der Anzahl in einer Paketvariable des Mock, mit `runtime.Gosched()` | siehe Raten |

Zwei weitere Versuche waren gleichwertig zum Bestand und zählen nicht (Uhrzeit als `null` an einer Stelle, die der Lauf nicht erreicht; eine gelockerte Versionsprüfung des V2-Lesers, hinter der die übrigen Prüfungen das V4-Dokument weiter abweisen).

**Raten B18** (Messender: Verifier; je 20 Prozesse mit `-test.count=1`; Last nach jeder Reihe 4,7 bis 6,7):

| Binary | ohne Detektor | mit Detektor |
|---|---|---|
| ohne Mutation | 0 von 20 rot | 0 von 20 rot |
| mit Mutation | 20 von 20 rot (Wirkung 20) | 20 von 20 rot (Datenrennen 20, Wirkung 14) |

## Handbuch am gebauten Binary

Eigene Probe gegen einen eigenen Upstream (andere Namen und Folge, Navigation, Funktionsimport, `Edm.Binary`): Aufzeichnen, Beenden, Import, Replay, Mock, Start `hybrid`, Import eines V4-Dokuments unter `2.0`.

Ohne Abweichung beobachtet: `ODR-E2001` bei `hybrid`; `ODR-E6004` beim fremden Dokument ohne Import-Eintrag; Atom erreicht den Client, Meldung mit `ODR-E2401`, Session `incomplete`, Replay `ODR-E5008`; die Formen der Antworten mit `__count` als Text und die Kopfzeilen; `ETAG_ENABLED` ohne `ETag`; `Edm.Binary` fehlt; `Accept` und die vier Versions-Kopfzeilen ohne Wirkung; die Tabelle zum Umfang an Stichproben je Zeile (`ODR-E6006`); die Liste mit `ODR-E6001` einschließlich der Navigation in `$filter`, `$orderby` und `$select`; Funktionsimport und unbekannter Name `ODR-E6008`; Fehlerobjekt als `application/json` ohne `DataServiceVersion`; Adresse eines Guid-Schlüssels ohne Präfix, die Anfrage darauf `ODR-E6005`.

Nicht aus der Probe belegt (dafür stehen die Tests): die Gründe der übersprungenen Austausche im Import (`TestV2Import`), `STRICT_COVERAGE=false` (`TestV2Abdeckung`).

## Kriterium der Welle (`welle-odata-v2` §3, Rundlauf)

| Teil | Beleg |
|---|---|
| Aufzeichnen, Import, Workspace, `mock` mit Metadaten und Standardabfrage | `TestV2Aufzeichnung`, `TestV2Import`, `TestV2Coverage`, `TestV2Antwortarten`, `TestV2Typen`, `TestV2Abfragen`, `TestV2LiteralFormen` |
| leeres Ergebnis im V2-Format | `TestV2Leer`, zwei eigene Mutationen rot |
| nicht unterstützte Eigenschaft ergibt Kompatibilitätsfehler | `TestV2Kompat`, `TestV2Methoden` (`ODR-E6006`), `TestV2WeitereFolgen` (`ODR-E6001`), eine eigene Mutation rot |
| V4 wie vorher | `TestV2NebenV4`, `TestV2Gleichzeitig`, Suite des Bestands |

Die übrigen Punkte der Welle (alle Slices in `done/`, `make gegenproben`, Closure-Notiz) sind nicht Gegenstand dieses Berichts. Der Funktionsimport ist nach dem Plan kein Kompatibilitätsfehler und hat einen eigenen Slice.

## Plan gegen Code

- Wie geplant: vier neue Testdateien, Handbuch, eine Beispiel-Datei; keine Datei unter `src/` außer dem Test im Root.
- Nicht ausgeführt und benannt: Zeile *Stand* von `SPEC-200` (§6; Berechtigungsschicht).
- Über die Dateitabelle in §3 hinaus: die Spezifikation (Berichtigungen des Architect, in §6 geführt), die offenen Entscheidungen, der Review-Report.
- Über die Zeilen B01 bis B20 hinaus: sieben weitere Fänger, in §3 benannt.
- Fixture mit `Stock` über die Zeile E1 hinaus: §6, offen, Adresse Planner.

## Befunde

| ID | Kategorie | Befund | Quelle | Adresse |
|---|---|---|---|---|
| V-1 | LOW | Das Kapitel sagt, `$filter`, `$orderby` und `$select` mit dem Namen einer Navigation seien `ODR-E6001`. Der Rundlauf hat dafür keinen Fänger: der Referenzdienst führt keine Navigation, und die Mutation an der Stelle der Navigation im Filter lässt `tests/integration` grün. §3 (*Zuordnung Kapitel → Fänger*) nennt allein den Funktionsimport als ohne Fänger. LOW, weil die Regel von der Version unabhängig ist, die Tests des Modells sie fangen und das Binary sich in der Probe so verhält; ungefangen ist die Verbindung vom V2-Leser der Metadaten bis zum Code. | DoD zweiter Punkt, B20; `AGENTS.md` §3.15; `SPEC-174` Nr. 8 b | Implementer (Fall mit Navigation) oder Planner (benanntes Negativ in §3) |
| V-2 | INFO | Der Zweig ändert die Zeile `SPEC-177` der Spezifikation; der Kopf des Plans (*Berührte Spec-Stellen*) nennt sie nicht. | `AGENTS.md` §3.9 | Planner, mit der Closure |
| V-3 | INFO | Offen vor `done/`: §7 ist leer, die Haken der DoD sind nicht gesetzt, in §6 stehen Risiken mit Ausgang *offen*. Für Suite des Bestands, mehrere Services, Orakel und B18 liegen die Belege vor; offen mit Adresse bleiben Fixture `Stock`, Zeile *Stand* von `SPEC-200` und Kollisionen. | DoD; Baseline Modul 5 | Planner |
| V-4 | INFO | `main` ist seit dem Auftrag weitergelaufen (Spitze beim Lauf `69f15963`, darin die Merges von `slice-v2-faenger` und `slice-handbuch-telemetrie`). `git merge-tree` meldet keinen Konflikt. Der vereinigte Stand ist nicht geprüft: `make gates` und `make handbuch-check` (anderer Lauf der Beispiele, Summe der Beispiel-Dateien) gehören in den Integrationsschritt. | §6 *Kollisionen* | Integrationsschritt |

Als bekannt offen nicht als Befund geführt: Funktionsimport, `__metadata.uri` bei `Edm.Guid` und `Edm.DateTime`, Fehlerobjekt in der Form von V2, Zeile *Stand* von `SPEC-200`.
