# Verifikation: slice-v2-schreib-eingabe — 2026-12-02

**Frage:** Bauen wir es richtig? Geprüft gegen den Plan (DoD, Tabelle E1 bis E20 mit N1, Absatz N2, Raster und Zusatztabellen in §6) und den Vertrag, nicht gegen den Bedarf.

**Gegenstand:** Zweig `slice-v2-schreib-eingabe` bei `94d64f16` (enthält `main` `733822cb`); Produktcode `src/adapters/driven/odata/jsoncodecv2/` (`eingabe.go`, `eingabe_contenttype.go`, `eingabe_deuten.go`, Kopf von `leser.go`), Spezifikation (zwei *Stand*-Sätze, Historie).
**Rolle:** Verifier, ein Lauf · **Modell:** claude-opus-5-5.

**Eingang:** Plan `slice-v2-schreib-eingabe` (§1 bis §6 mit Mutationstabelle, Raten von E17, Generator, Mutationen der Fix-Runde, N2), Review `2026-12-02-slice-v2-schreib-eingabe-review` (F-1 bis F-5), Fix-Commit `13bdbb1f`, `SPEC-172` Nr. 3 bis 5 und Nr. 8 (a) bis (k), `SPEC-180` (Kopf, Nr. 1 bis 6, *Ungeprüft*), `SPEC-181` Nr. 1, 2 (Wächter i bis iii), 6 bis 8, `harness/vertraege/SPEC-128-groessenmarke.md` Nr. 5 d, 12, [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md), Log `gates3.out` des Implementers.

## Verdikt

**Nicht konform, ein MEDIUM (V-1).** Die Tabelle E1 bis E20 deckt jeden Satz von `SPEC-172` Nr. 8 (a) bis (j) und die Zusagen von `SPEC-180`, die der nicht verdrahtete Leser trägt; F-1 bis F-3 sind geschlossen, F-1 auch gegen die Klasse; neun eigene Mutationen an Elementen, die Plan und Review nicht nennen, sind rot. Offen ist N2: der Wächter (ii) von `SPEC-181` Nr. 2 c gilt „für jeden Body bis zur Grenze“, der Fänger endet bei 1 MiB, und der Grund des Negativs trägt nicht, denn das Schwesterpaket `jsoncodec` fängt dieselbe Zusage bis 8 MiB mit zwei Dateien von je sechs Zeilen. Die Überschreitung der Größenmarke (2806 gegen 2700, Eintrag 2900) ist nach `SPEC-128` Nr. 12 a berechtigt. Am gebauten Binary ist jede Schreibanfrage mit gültigem V2-Body `501` `ODR-E6006`.

## Eigene Läufe

Je Lauf ein Container aus `odata-recorder:test` (Go 1.27.1, Module im Image) ohne Netz und ohne Mount, `--memory=4g --memory-swap=4g --cpus=4`, Quellstand `git archive 94d64f16` (`go.mod`, `go.sum`, `src`, `tests`) per `docker cp`, jede Mutation allein in der Kopie im Container, jeder Lauf unter der Sperre des Hosts.

| Lauf | Ergebnis |
|---|---|
| A. `go test -count=1` des Pakets `jsoncodecv2`, dann je Mutation M1 bis M8 `go test -count=1 -run '^TestEingabe' -skip '^TestEingabeGleichzeitig$'` | ungemutiert `ok` in 43,4 s; M1 bis M8 je rot (Tabelle unten); Last (1 min) 6,63 vor, 6,78 nach dem Lauf |
| B. `TestV2Methoden` (`tests/integration`) und `TestKeinPaketImportiertEineAndereVersion` (`src/adapters/driven/odata`), je `-count=1` | beide `ok`; Last 10,16 vor, 10,37 nach dem Lauf |
| C. Fixture-Mutation M9, `-run '^TestEingabeGleichzeitig(Wege)?$'` | rot (Tabelle unten); Last 11,22 vor, 11,36 nach dem Lauf |
| D. Binary des Zweigs und von `main` `733822cb` mit den Flags der Stufe `build` (dazu leere Build-ID), Vergleich; Sonde am Binary des Zweigs | Sonde wie unten §Binary; Last 11,16 vor, 10,51 nach dem Lauf |

**Beleg `make gates`** (Log `gates3.out` des Implementers, 07:17:57 bis 07:34:12, nach dem letzten Commit `94d64f16` um 07:13:34, der allein den Plan ändert; Exit 0): frisch gelaufen und nicht aus dem Cache sind die Stufe `test` (`pruefung test: ok` nach 317,1 s) und die Stufe `race` (`jsoncodecv2` 121,4 s, alle Pakete `ok`), dazu `build`, `handbuch`, `katalog`, `lint`, `groessenmarke` (`Messung 2806 von Marke 2700`, gedeckt), die Ziele `test-integration` (elf Stufen grün), `test-determinism`, `test-contract`, `test-security`, `docs-check`, `a-check` und `zeichen-check`. Aus dem Cache (`CACHED`) kommen allein die vorbereitenden Schichten (`deps`, `pruefung`, die Werkzeug-Stufen `zeichen`, `groessenmarke`, `katalog-bin`), keine Stufe, die Code oder Tests des Slice prüft. Ein Nachlauf mit `--no-cache-filter` entfällt deshalb; Lauf A bestätigt das Paket frisch.

## DoD

| Punkt | Urteil | Beleg |
|---|---|---|
| 1. Leser erfüllt `ODataEingabe` für `2.0` nach `SPEC-172` Nr. 8; Pflicht, unbekannte und doppelte Namen, Widerspruch der Typen ergeben die Fehlerklassen | erfüllt | E1 bis E16, E18; Lauf A grün; M3, M4, M6 bis M8 rot |
| 2. Test über die Klassen fremder Bytes mit Orakel ohne Code des Lesers; Nicht-Unterstütztes abgewiesen | erfüllt bis auf V-1 | E4 bis E11 mit Tabellen-Orakeln und dem Generator `TestEingabeCharsetPositionen` (3888 Elemente, M2 rot allein dort); Navigation, Atom/XML, `Edm.Date` und die Typen außerhalb sind `navigation`, `content_type`, `property_typ` (E4, E10, M5 rot); der Wächter (ii) ist nur bis 1 MiB gefangen (V-1) |
| 3. Binary unverändert, `POST`, `MERGE`, `PUT`, `DELETE` eines V2-Service `ODR-E6006`; kein Satz im Handbuch | erfüllt | `TestV2Methoden` grün (Lauf B; 6 Methoden × 4 Ressourcen `501` `ODR-E6006`, ohne gesendeten Body); am gebauten Binary 10 Anfragen mit gültigem V2-Body `501` `ODR-E6006` (§Binary); `jsoncodecv2.NewEingabe` hat außerhalb der Tests keinen Aufrufer, `src/bootstrap/version.go` unverändert |
| 4. `make gates` grün | erfüllt | Log oben |
| 5. Review mit Report | erfüllt | `2026-12-02-slice-v2-schreib-eingabe-review` |
| 6 bis 9. Closure-Notiz, Register, Ausgänge der Risiken, Paarungen | offen | Closure des Planners; §7 leer, die Häkchen in §2 fehlen, fünf Risiken in §6 stehen *offen bis zur Closure* |

## Review-Befunde

| Befund | Stand | Beleg |
|---|---|---|
| F-1 (MEDIUM, Zweige von `TestEingabeGleichzeitig` ohne Prüfung des Weges) | geschlossen, auch gegen die Klasse | `TestEingabeGleichzeitigWege` prüft je Zweig der 26 und je Art den Weg und zählt die Wege gegen `model.AlleEingabeUrsachen` (`ok` 5, `kontext` 2, `src` 1, `programmfehler` 1, je Ursache 1 ohne `offen` und `bind`). Eigene Mutation M9 am Zweig `zu_gross`, den weder Befund noch Fix-Runde nennen: rot in beiden Tests |
| F-2 (LOW, `LH-FA-04` in der Commit-Nachricht) | geschlossen | `13bdbb1f` und `94d64f16` nennen `LH-FA-17`, `LH-QA-05`, `LH-RB-01` |
| F-3 (LOW, Kopf des Plans mit *Stand*) | geschlossen | Kopf nennt `SPEC-172` Nr. 8 „geliefert, der *Stand*-Satz entfällt“ |
| F-4 (INFO, keine Form für eine Zeile nach dem Code) | offen beim Planner und Architect, bewertet | Der Hinweis trägt: `SPEC-128` Nr. 1 zählt die Zeilen der Tabelle in die Formel, eine Zeile nach dem Code ändert die Marke, und Nr. 5 kennt dafür nur `ersetzt` mit Grund. Folge hier: N2 steht als Absatz, nicht als Zeile, und eine Prüfung „jede Zusage hat eine Zeile“ findet es nur über den Verweis in E6. Keine Handlung des Implementers; die Entscheidung über eine Form gehört an `SPEC-128` (V-2) |
| F-5 (INFO, Menge der Typen an drei Stellen) | ohne Handlung, Sendung liegt | §1 von `slice-v2-datetimeoffset` übernimmt die Menge der Typen für diesen Leser; im Plan als Hinweis geführt |

## Zusage · Fänger gegen den Vertrag

Gelesen gegen jeden Satz von `SPEC-172` Nr. 8 (a) bis (k) und `SPEC-180` Nr. 1 bis 6:

| Vertrag | Zeile | Urteil |
|---|---|---|
| (a) Version, `MERGE` als `EingabePatch` | E2, E20 | gefangen; M8 rot |
| (b) `Content-Type` wortgleich `SPEC-181` Nr. 1 | E4 | gefangen; M1, M2 rot |
| (c) Lesen, `doppelter_name` in jedem Objekt, Wächter (i) bis (iii) | E5, E6, N2 | (i) und (iii) gefangen; (ii) nur bis 1 MiB (V-1) |
| (d) Wurzel und Hülle | E7, E8 | gefangen (Review: drei Mutationen rot) |
| (e) `__metadata` und `type`, abstrakter Typ | E9 | gefangen; M7 rot |
| (f) Mitglieder, `__deferred` | E10 | gefangen; M5 rot |
| (g) Werte, Marker, `null` am Schlüssel | E11 | gefangen; M4 rot |
| (h) Pflicht, Schlüssel, Gegenstück | E12, E13, E18 | gefangen; M3, M6 rot |
| (i) Rangfolge | E15 | gefangen |
| (j) Satz ohne `Eingabe` | E19 | gefangen (Lauf B, Lauf D) |
| (k) *Ungeprüft* | — | im Vertrag als Negativ mit Folge; kein Fänger geschuldet |
| `SPEC-180` Nr. 1 b, c (Kontext); *Ungeprüft* Abbruch im Deuten | E3, N1 | gefangen; N1 mit Grund, Folge, Maß, deckungsgleich mit `SPEC-180` *Ungeprüft* |
| `SPEC-180` Nr. 2, 3, 4, 5 | E12 bis E17 | gefangen; Raten von E17 mit Last und Messendem im Plan |
| `SPEC-180` Nr. 6 (Aufrufstellen) | — | gilt nicht: der Leser ist nicht verdrahtet (Nr. 8 j); geht mit `slice-v2-mutationen` |

Jede Zelle des Rasters in §6 nennt eine Nummer des Vertrags oder „gilt nicht“ mit Grund; die Zusatztabellen *Art × Hülle* und *Paare* nennen je Zeile ihren Fänger.

Eigene Mutationen, je eine an einem Element, das Plan und Review nicht nennen (`AGENTS.md` §3.17; je ein Lauf, die Mengen sind ohne Zufall):

| Nr. | Zeile | Element | Mutation | Ergebnis |
|---|---|---|---|---|
| M1 | E4 | Faltung nur der ASCII-Buchstaben | `eingabeGleichASCII` faltet jedes Byte bis `Z` | rot: `TestEingabeMedientyp`, `TestEingabeCharset`, `TestEingabeCharsetPositionen`, `TestEingabeKopfzeilen` und alle Tests mit gültigem Medientyp (`/` wird gefaltet) |
| M2 | E4 | Rand am Namen des Parameters | Name `charset` ohne Entfernen von Leerzeichen und Tabulator | rot allein im Generator: `TestEingabeCharsetPositionen` (`charset =iso-8859-1` angenommen, `Read` vor dem `Content-Type`) |
| M3 | E13 | einteiliger Schlüssel ohne Namen | `Name=` auch bei einem Teil | rot: `TestEingabeKontextLuecken`, `TestEingabeHuelle`, `TestEingabeMetadata`, `TestEingabeNavigation` u. a. (`Schluessel:Id=1` statt `1`) |
| M4 | E13 | U+0000 in einem String, der kein Schlüssel ist | Prüfung auf U+0000 an jeder String-Property | rot: `TestEingabeSchluesselNul` (`andere Property`), `TestEingabeWerte`, `TestEingabeWerteWieAntwort`, `TestEingabeGegenstueck` |
| M5 | E10 | Name `__deferred` im Wert der Navigation | jedes Objekt mit genau einem Mitglied, dessen Wert ein Objekt ist, angenommen | rot: `TestEingabeNavigation` (`{"__metadata":{"uri":…}}` und `{"__Deferred":{}}` angenommen) |
| M6 | E12 | Pflicht bei `PUT` | Pflicht nur bei `POST` | rot: `TestEingabePflicht`, `TestEingabeHuelle`, `TestEingabeZustaende`, `TestEingabeWurzel` u. a. (`PUT` ohne `fehlend`) |
| M7 | E9 | `__metadata` ohne `type` am abstrakten Set | dann der Typ des Sets angenommen | rot: `TestEingabeAbstrakt` (`{"__metadata":{"uri":"x"},"Id":1}`) |
| M8 | E2 | jede Version außer `2.0` | nur `4.0` abgewiesen | rot: `TestEingabeProgrammfehler` (Version leer: kein `ErrUngueltig`, 2 `Read`) |
| M9 | E17, F-1 | Zweig `zu_gross` der Gleichzeitigkeit | Fixture mit `grenze` 500 statt 5 | rot: `TestEingabeGleichzeitigWege` (`Zweig "zu_gross"` je Art Weg `ok`) und `TestEingabeGleichzeitig` (`Ursachen der Zweige 16, erwartet 17`) |

## [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) am Code

| Bedingung | Urteil | Beleg |
|---|---|---|
| kein neues Element des Modells | hält | der Diff `733822cb..94d64f16` berührt `src/hexagon` nicht; `MERGE` kommt als `EingabePatch`, `offen` und `bind` kommen nur nicht vor |
| kein Paket einer Version importiert die andere | hält | `TestKeinPaketImportiertEineAndereVersion` grün (Lauf B); Imports von `eingabe*.go`: Standardbibliothek und `model` |
| Satz der Version `2.0` ohne `Eingabe`, `NurLesend` wahr | hält | `src/bootstrap/version.go` unverändert; `NewEingabe` ohne Aufrufer außerhalb der Tests |

## Größenmarke

Selbst gemessen: `git diff --numstat 8a4b9941..94d64f16` über die 14 Pfade des Blocks ergibt 2806 (beim Handoff `..df0985b2` 2755), gleich der Ausgabe von `make groessenmarke` im Log. Die Marke 2700 folgt der Formel (21 Zeilen, eine `nebenläufig`, `produktcode` 300, Schätzung 1985). Der Eintrag `ueberschreitung: 2900` deckt die Messung (`SPEC-128` Nr. 5 d), sein Grund nennt Fänger (Achse Hülle, Formen von `__metadata` und `__deferred`, Raten von E17, der Fänger `TestEingabeGleichzeitigWege` aus F-1) und kein weggelassenes Element: **berechtigt** nach Nr. 12 a. Bis zum Eintrag bleiben 94 Zeilen; ein Fänger von V-1 nach dem Muster von `jsoncodec` bleibt voraussichtlich darunter, sonst trägt er nach Nr. 12 a einen neuen Eintrag.

## Binary

Gebaut im Container mit den Flags der Stufe `build` (`-trimpath -buildvcs=false -ldflags="-s -w -X main.version=dev"`), einmal aus dem Zweig und einmal aus `main` `733822cb`, dem einzigen Unterschied im Code das Paket `jsoncodecv2`. Die beiden Binaries sind nicht byte-gleich, auch mit leerer Build-ID nicht (`cmp`: erster Unterschied bei Byte 209); der Linker behält Spuren des nicht erreichbaren Lesers, die Unterschiede sind nicht weiter untersucht. Das Verhalten belegt deshalb die Sonde, nicht der Vergleich.

Sonde: das Binary des Zweigs mit `start`, `MODE=mock`, `SERVICE_ODATA_VERSION=2.0`, leerem `DATA_DIR`, Log `start: bereit`. Je `POST`, `PUT`, `PATCH`, `MERGE` und `DELETE` an `/odata/Products` und `/odata/Products(1)` mit dem Body `{"d":{"__metadata":{"type":"Ref.Product"},"Id":9,"Name":"Neu"}}` und `Content-Type: application/json`:

- mit der Kopfzeile des Workspace: 10 von 10 Antworten `501` mit `ODR-E6006` (`Unsupported OData V2 feature`), vor jedem Zugriff auf den Workspace (der genannte Workspace existiert nicht);
- ohne die Kopfzeile: 10 von 10 Antworten `400` mit `ODR-E5003`, wie ohne den Slice (die Prüfung des Workspace-Kopfes liegt vor der Methode).

`TERM` beendet den Prozess mit Exit 0.

## Findings

| ID | Kategorie | Befund | Adresse |
|---|---|---|---|
| V-1 | MEDIUM | N2 lässt den Wächter (ii) von `SPEC-181` Nr. 2 c (über `SPEC-172` Nr. 8 c wortgleich: Zuteilung höchstens 256 · n + 1 MiB „für jeden Body bis zur Grenze“) zwischen 1 MiB und der Standardgrenze von 8 MiB ohne Fänger. Der Grund trägt nicht (`SPEC-128` Nr. 12 b, d; `AGENTS.md` §3.15): „der Block trägt keine solche Datei“ ist eine Frage des Plans, und den Speicher unter dem Detektor löst `jsoncodec` mit `eingabe_detektor_an_test.go` und `eingabe_detektor_aus_test.go` (je `//go:build race` bzw. `!race`, eine Konstante), sodass `TestEingabeZuteilung` der Version 4 die `1,`-Folge unter `make test` über 11 Größen bis 8 MiB − 16 führt, darunter 4 278 618 Bytes. Die Handmessung in N2 selbst zeigt die Lage: 224,3 Bytes je Byte bei genau dieser Größe, 12 % unter der Grenze, ohne Sensor. Folge: eine Wachstumsstufe des Scanners von `jsoncodecv2`, die erst über 1 MiB greift, bleibt bei grünen Gates unbemerkt. | Implementer (Fänger nach dem Muster von `jsoncodec`, Pfade in §3 und im Block, `AGENTS.md` §3.9) oder Planner (Negativ mit tragendem Grund) |
| V-2 | INFO | F-4 bestätigt: `SPEC-128` kennt keine Form für eine Zeile der Tabelle, die nach dem Code hinzukommt, ohne die Marke zu ändern; Negative wandern dadurch aus der Tabelle in Absätze. | Planner und Architect (`SPEC-128` Nr. 1, 5, 12) |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 1 |
| LOW | 0 |
| INFO | 1 |

**Übergabe:** an den Planner (V-1, V-2, Closure). Nach §5 des Plans schließt der Slice nicht mit offenem MEDIUM. Die Verifikation ersetzt kein Review.
