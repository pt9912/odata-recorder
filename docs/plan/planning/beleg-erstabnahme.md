# Beleg-Stand zur Erstabnahme (M7)

**Art dieses Dokuments:** ein **Auslesestand** vom 2026-11-29 am Stand `main` `15ba4862` (die Zeilen zu [slice-race-laufzeit](done/slice-race-laufzeit.md) und zur Closure von welle-betrieb sind für `37a793e0` nachgezogen, die Zeile zu `make gegenproben` für `f2dc1316`, die Entscheidungen des Owners vom 2026-11-29 und das Lastenheft 0.11.0 für `d20e4619`, die Zeilen zu [slice-race-laufzeit](done/slice-race-laufzeit.md) nach dessen Closure; dazu lief kein neuer Test; die Zeilen zu `LH-QA-01` sind mit der Messung auf `0b78c3fe` nachgezogen), kein Gate und kein zweites Verzeichnis von Beziehungen. Er nennt je abnahmebindender Anforderung des [Lastenhefts](../../../spec/lastenheft.md) (jedes **Muss**; alle `LH-QA-*` und `LH-RB-*` gelten wie Muss) den Beleg und seine Grenze. Er ersetzt keine Quelle; widerspricht er einer, gewinnt die Quelle. Er driftet mit jedem Commit. Die Zuordnung Anforderung → Plan führt die [Rückverfolgung](rueckverfolgung.md) (älterer Stand); `LH-FA-15` und `LH-FA-16` (Soll) und `LH-FA-17` (Kann) sind nicht Teil der Erstabnahme.

**Lesart.** *Beleg* ist ein Test oder ein Ziel, das läuft. Alle genannten `make`-Ziele außer `make lasttest` sind Teil von `make gates`. Der Lauf auf diesem Stand ist der CI-Lauf [46224108333](https://github.com/pt9912/odata-recorder/actions/runs/46224108333) (`main`, `15ba4862`, frischer Runner, `make gates`, grün; gelesen ist das Ergebnis des Jobs, nicht sein Log). *Belegt* heißt: jedes Akzeptanzkriterium hat einen Fänger; die Spalte *Grenze* sagt, was er nicht trägt. Testnamen sind am Stand nachgesehen, ihr Inhalt ist für diesen Stand nicht neu mit Mutationen geprüft.

Abkürzungen der Tabellen: H = Happy Path, B = Boundary, N = Negative. Fundorte: Tests `TestE2E…` in `tests/e2e/` (`make test-integration`, am gebauten Binary ohne Netz), `ODV4-…` in der Abnahmematrix (`TestAbnahmeMatrix`, `TestVertragMatrix`; `make test`, `make test-contract`), `TestDurchstichM2`, `TestM3`, `TestM4`, `TestM6…`, `TestProtokolltreue` und `TestRecordErweiterungen` in `tests/integration/` (`make test`), übrige unter `src/` (`make test`, `make test-race`).

## Gesamtbild

| Klasse | Anzahl | belegt | offene Lücke |
|---|---|---|---|
| `LH-FA-*` Muss (01 bis 14, 18) | 15 | 15, je mit Grenzen | keine Anforderung ohne Beleg |
| `LH-QA-*` | 7 | 7, je mit Grenzen | keine Anforderung ohne Beleg |
| `LH-RB-*` | 4 | 4, je mit Grenzen | keine Anforderung ohne Beleg |

## Funktionale Anforderungen

| Anforderung | Beleg | Grenze (was der Beleg nicht trägt) |
|---|---|---|
| `LH-FA-01` Weiterleitung | H, B, N: `TestE2EWeiterleitung` (jede Antwortart, *leer*, *Upstream gestoppt*); dazu `TestProtokolltreue` | „diagnostizierbar protokolliert“ belegen `TestProtokoll` und `TestBetriebFehlerwegeOhneWerte` im Prozess, nicht am Binary; dass ein Protokolleintrag die Korrelations-ID der Antwort trägt, prüft der Contract-Test nicht ([SPEC-042](../../../harness/vertraege/SPEC-042-test-contract.md) Nr. 9 d) |
| `LH-FA-02` Aufzeichnung | H, B, N: `TestE2EAufzeichnung` (*Rundlauf*, *leere Aufnahme*, *Speicher voll*); Lesen über die Verwaltung: `TestM6Rundlauf` | „abrufbar“ meint Wiedergabe und Angaben, keine Bodies (Lastenheft 0.10.0) |
| `LH-FA-03` Persistenz | H, B, N: `TestE2EPersistenz` (*Neustart*, *leer*, *beschädigt*); Image: `make test-image` | beschädigt ist **eine** Form der Beschädigung am Binary; Stromausfall nicht belegt |
| `LH-FA-04` Replay | H, B, N: `TestE2EReplay` (*Sequenz*, *Fehlerfälle*, ohne Verbindung zum Upstream), `TestDurchstichM2`; zwei Replay-Sessions: `TestZweiReplaySessions`; Reset der Cursor: `TestWorkspaceResetAufDerDatei` | die zusätzliche Abnahmeregel ist am Dienst belegt, nicht über den Admin-Listener am Binary |
| `LH-FA-05` Matching | H, B, N: `TestE2EMatching` (*Abweichungen*, *Filter*, *ungültige Kodierung*) | keine semantische Äquivalenz von Ausdrücken (Out-of-Scope) |
| `LH-FA-06` Metadaten | H: `TestM3`, `ODV4-H-03`; B: `ODV4-GET-03` (Set ohne Instanzen); N: `TestVertragFehlerklassen` (`ODR-E6004`) | `$metadata` mit ungültigem gespeichertem Dokument ist nicht gefahren ([SPEC-042](../../../harness/vertraege/SPEC-042-test-contract.md) Nr. 9 i) |
| `LH-FA-07` CRUD | H: `TestE2EMock` (*CRUD*), `TestHappyPathEndeZuEnde`; B: `ODV4-GET-03` (leere Collection), `TestMaske` (leeres Set `complete`); N: `ODV4-CRUD-04` bis `-06` (Fehlerantwort), Mock-Tests des Schreibens | die Matrix läuft im Prozess, nicht am Binary |
| `LH-FA-08` Abfrageoptionen | H: `ODV4-Q-11` b ([slice-abnahme-belege](done/slice-abnahme-belege.md) §7); B: `ODV4-Q-12` (`$top=0` mit Count); N: `ODV4-E-01`, `-E-03` | Teilumfang nach der Matrix; zusätzliche Funktionen nicht |
| `LH-FA-09` Workspaces | H: `TestWorkspaceZweiAusDerselbenBaseline`; B: `TestWorkspaceResetAufDerDatei`, `TestM6Cursor`; N: `TestWorkspaceResetUnbekannt`; Weg über den Admin-Listener: `TestM6Rundlauf`, `TestE2EAdmin` | H und N sind **nicht** über den Admin-Listener gefahren, sondern an Dienst und Datei ([slice-bootstrap-m6](done/slice-bootstrap-m6.md) §3, Tabelle *Kriterien · Träger*) |
| `LH-FA-10` Snapshots | H: `TestSnapshotRundlauf`, `TestM6Cursor`, `TestM3`; B: `TestSnapshotLeerMitCursor`; N: `TestSnapshotUngueltigeID` | B und N nicht über den Admin-Listener (ebenda). Ein Snapshot eines fremden Service trägt `ODR-E7002` („unbekannt“); das bleibt (User, 2026-11-29; `SPEC-129` Nr. 18) |
| `LH-FA-11` Unvollständige Daten | H, N: `TestE2EMock`, `ODV4-E-04`, `TestM4`; B: `TestZeileH11PartialUnknown` und die Fälle `$top` im Import | B ist am Import-Dienst belegt, nicht am Binary |
| `LH-FA-12` Betriebsarten, Fallback | H, B, N: `TestE2EHybrid` (*disabled*, *POST ohne Eintrag*, *POST mit Eintrag*), `TestM4` (Verbindungszähler des Referenzdienstes) | Zähler eines Referenzdienstes im selben Container; `SIGTERM` bei wartender Upstream-Anfrage nicht gefahren |
| `LH-FA-13` Verwaltung | H, B: `TestE2EAdmin` (*Rundlauf*, *leere Listen*), `TestM6Rundlauf`; N: `TestM6AbweisungOhneAenderung`, `make test-security` | fehlerhafte Anfragen mit gültigem Token nur in drei Formen am Programm (vom Owner anerkannt, [welle-betrieb](welle-betrieb.md) §4, Antwort d); keine Begrenzung der Fehlversuche, nur ihrer Audit-Einträge |
| `LH-FA-14` Schutz der Daten | H: `TestE2ESchutz`, `TestSicherheitCanary` (`make test-security`); B: `TestE2ESchutz` (*Nutzlast*); N: *unredigierbar*, *Speicher voll*, `TestE2EAdmin` (`capture_status`) | Canary nur im Modus `record`; Pfad und Werte, die ein Client in `mock` oder `hybrid` schreibt, werden nicht redigiert (Betreiberpflicht, Handbuch *Schutz der Daten*) |
| `LH-FA-18` Import | H: `TestM6Rundlauf`, `TestM3`; B: `TestZeileH11PartialUnknown`; N: Import-Tests (Konflikt, Key, Metadaten), `TestE2EAdmin`; Zusatzregeln: `TestCoverageBaseline` und `TestM4` (Coverage je Baseline), `TestZeileG2Teilprojektionen`, `TestIM14ImportAutorisierung` | Konflikt- und Key-Fälle am Dienst, nicht am Binary; der Import hält die Beobachtungen einer Session im Speicher, ohne Obergrenze |

## Nichtfunktionale Anforderungen

| Anforderung | Beleg | Grenze |
|---|---|---|
| `LH-QA-01` Latenz p95 | `make lasttest`, Profil `abnahme`, auf `0b78c3fe` (2026-11-29, Messender Verifier, ein Aufruf): `replay` 10,451 ms, `mock` 32,407 ms, 0 Fehler, `abnahme=ja` (Bericht `2026-11-29-lasttest-abnahme-verifikation`); Zielwert vom Owner bestätigt | ein Aufruf, eine Maschine, kein Gate; Host ruhig im Sinne der Schwelle (Proben 1,42 bis 4,13 von 10,00), nicht frei (Entwicklungsumgebung, fremde Container, Swap belegt); gemessen im Prozess, nicht beim Client; ändert sich Produktcode, ist die Messung wieder älter; zur Zahl gleichzeitiger Requests gibt es keine Zusage |
| `LH-QA-02` Determinismus | 100 Läufe nach Reset: `make test-determinism` (Replay, [SPEC-038](../../../harness/vertraege/SPEC-038-test-determinism.md)), `TestAbnahmeDeterminismus` (Mock) | im Prozess des Tests, nicht am Binary; nur die Strategie `sequential`; `hybrid` nicht gemessen |
| `LH-QA-03` Isolation | 20 Workspaces: `TestAbnahmeIsolation`; Neustart: `TestAbnahmeNeustart`, `TestE2EMockNeustart`, `make test-image`; Fehler-Injektion: `TestAbsturz` ([slice-absturztest](done/slice-absturztest.md) §7) | Prozessende an 10 Port-Grenzen, eine Operation je Lauf; nicht: Stromausfall, Ende während fsync oder `COMMIT`, Anhängen, Import, gebautes Binary |
| `LH-QA-04` Datensicherheit | `make test-security`: `TestSicherheitCanary` (94 Stellen), Netzwerkzugriffstest (17 Admin-Endpunkte ohne Token, Listener nur Loopback oder TLS) ([slice-test-security](done/slice-test-security.md) §7) | Modi `replay`, `mock`, `hybrid` ohne Canary-Lauf; kein Zugriff von einem anderen Host; eine von 94 Stellen und Formen ohne das Canary-Präfix ungefangen |
| `LH-QA-05` Fehlerdiagnose | `TestVertragFehlerklassen` (vier Klassen, Status, Code, ohne Geheimnis), `TestBetriebSpansUndZaehler` ([slice-betrieb-spans-nachweis](done/slice-betrieb-spans-nachweis.md) §7) | `ODR-E5002`, `-E5007`, `-E5008` nicht als Klasse am HTTP-Eingang (`ODR-E5002` fängt der Determinismus-Test) |
| `LH-QA-06` Portabilität | Image, frisches Datenverzeichnis, Neustart: `make test-image` ([slice-container-image](done/slice-container-image.md) §7); gleiches Verhalten: `make test-determinism`; CI-Test der Messmethode: Lauf 46224108333 | ein Lauf über `make` ersetzt den CI-Test nicht (Lastenheft 0.11.0). Volume-Betrieb, anderer Container auf altem Bestand, andere Architektur nicht belegt |
| `LH-QA-07` Protokolltreue | `TestProtokolltreue`; unbekannte Erweiterungen: `TestRecordErweiterungen` ([slice-abnahme-belege](done/slice-abnahme-belege.md) §7) | Referenzdienst des Tests, kein fremder Dienst; ein Body unbekannten Medientyps (auch `$batch`) wird weitergeleitet, aber nicht abgelegt; vom abgelegten Austausch liest der Test vier Felder |

## Randbedingungen

| Anforderung | Beleg | Grenze |
|---|---|---|
| `LH-RB-01` OData-Kompatibilität | dokumentierter Teilumfang: `SPEC-049` mit `LH-RB-01.a`; 36 Fixtures `ODV4-…` und Negativfälle: `make test-contract` | Referenzanfragen, keine Konformitätssuite; nicht gegen fremde Implementierungen |
| `LH-RB-02` HTTP(S) | Listener: `TestHTTPSEndeZuEnde`, `TestHTTPSClientFehler`; Upstream samt Zertifikatsfehler: `TestTLS`, `TestTransportTLS`; Abschalten nur ausdrücklich: `TestKonfigTLSWiderspruch`; Admin: `TestAdminRahmenUeberTLS` | im Prozess des Tests mit Test-CA; Vertrauensanker des Systems nicht geprüft |
| `LH-RB-03` Linux, CI | `make test-image` (byte-gleiches Programm aus zwei Bauten), `make test-integration`; CI auf `ubuntu-24.04`: [46224108333](https://github.com/pt9912/odata-recorder/actions/runs/46224108333), [46197078589](https://github.com/pt9912/odata-recorder/actions/runs/46197078589) auf `main` ([slice-ci-github-actions](done/slice-ci-github-actions.md) §7) | die CI-Läufe gelten als Nachweis von „in Docker-basierten CI-Umgebungen möglich“ (User, 2026-11-29), mit der Grenze: ein Runner (`ubuntu-24.04`, von GitHub gestellt), eine Plattform; Runner und Docker nicht gepinnt, nativer Start nicht belegt |
| `LH-RB-04` Schutz von Daten | Zugriff: `make test-security`; Redaktion: `TestSicherheitCanary`, `TestKonfigRedactionTrifftJedesZeichen`; Aufbewahrung: `TestAlterGrenze`, `TestAlterAus`, `TestAlterDelete`; Audit: `TestAuditEintraegeJeFall`, `TestAuditCanary`; Dokumentation: [Benutzerhandbuch](../../user/benutzerhandbuch.md), Kapitel *Einstellungen* und *Schutz der Daten* | Aufbewahrung am Dienst belegt, nicht am Binary; das Handbuch beschreibt nicht, welche Vorgänge `audit.jsonl` festhält (User, 2026-11-28); Betreiberpflichten prüft kein Gate |

## Was zur Erstabnahme außer den Belegen fehlt

Die Bedingungen stehen in der [Roadmap](in-progress/roadmap.md), Zeile M7.

| Punkt | Stand | Wer |
|---|---|---|
| `make gegenproben` grün | erfüllt für `f2dc1316`: 236 Fälle, 0 rot, Stempel `fde0b179` ([SPEC-102](../../../harness/vertraege/SPEC-102-gegenproben.md) *Zeitbudget*); das Soll von 120 s hält nicht (175 s), es ist keine Abnahmebedingung. Ändert sich eine Eingabe der Prüfsumme, braucht der Abnahmestand einen neuen Lauf | Integrationsschritt |
| [slice-race-laufzeit](done/slice-race-laufzeit.md) in `done/` | erfüllt (§7 dort); in `main` mit dem Merge des Zweigs | Integrationsschritt (Merge) |
| Zeit je Paket der Stufe `race` auf dem Runner (keine Bedingung von M7 in der Roadmap) | nicht gelesen; lokal höchstens 402,1 s von 600 s bei 4 CPUs (drei Läufe), auf dem Runner geschätzt rund 530 s (nicht je Paket belegt); über 450 s ist ein Befund an den Planner, kein Rot ([SPEC-122](../../../harness/vertraege/SPEC-122-test-race.md) Nr. 5) | Integrationsschritt nach dem nächsten Push, Vorlage an den User |
| Closure [welle-betrieb](welle-betrieb.md) | offen (§2 dort) | Planner |
| Closure [welle-admin-api](welle-admin-api.md) | offen (§3 dort) | Planner nach welle-betrieb |
| `LH-QA-01` am Abnahmestand | erfüllt für `0b78c3fe` (nach dem Merge von [slice-race-laufzeit](done/slice-race-laufzeit.md) und [slice-test-fake-uhr](done/slice-test-fake-uhr.md); Bericht `2026-11-29-lasttest-abnahme-verifikation`). Ändert sich danach Produktcode, ist die Messung wieder älter. Nachgezogen in der Roadmap (M5, M7) und in [welle-betrieb](welle-betrieb.md) §7 (Punkt L-2 des Berichts). Offen daneben, keine Bedingung von M7 in der Roadmap: die Prüfung der Setzungen des Lasttests (`BEO-REPO/setzungen-des-lasttests-ungemessen`, Adresse Architect) | erledigt |
| Lauf bei Pull Request (keine Bedingung von M7 in der Roadmap) | belegt: [46260521813](https://github.com/pt9912/odata-recorder/actions/runs/46260521813) grün (2026-11-29, [SPEC-217](../../../harness/vertraege/SPEC-217-ci.md) *Stand*); Grenze: kein Pull Request aus einem Fork | erledigt |
| Lastenheft `Accepted` | Status `Draft`, nicht entschieden | fachlicher Owner |
