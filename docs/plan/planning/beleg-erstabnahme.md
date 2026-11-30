# Beleg-Stand zur Erstabnahme (M7)

**Art dieses Dokuments:** ein **Auslesestand** vom 2026-11-29 am Stand `main` `94e536f4`, nachgezogen bei der Closure von welle-admin-api und berichtigt nach dem Redaction-Audit `2026-11-29-redaction-audit` (Stand `cec49799`; `src/` und `tests/` gleichen `94e536f4`), nachgezogen bei der Closure von slice-handbuch-record-replay (Handbuch nach `94e536f4` geändert, Code nicht) mit der Entscheidung des Users vom 2026-11-30 zur Redaction und bei der Closure von slice-redaction-orte (Produktcode, Tests und Handbuch nach `94e536f4` geändert) sowie mit den Antworten des Users zu den offenen Entscheidungen Nr. 21 und 22 (Lastenheft 0.15.0, 2026-11-30), nachgezogen bei der Closure von slice-redaction-header-query (Produktcode, Tests und Handbuch erneut geändert); kein Gate und kein zweites Verzeichnis von Beziehungen. **`LH-QA-04` und `LH-FA-14` sind weiter nicht erfüllt: Teil I und II der Härtung sind geliefert, B steht aus, und für die zu den offenen Entscheidungen Nr. 25 bis 27 entschiedene Härtung ist noch kein Slice geschnitten** (Antworten zu Nr. 24 bis 32 vom 2026-11-30, Lastenheft 0.16.0; Abschnitt *Redaction*). Der Abschnitt *Vor einer Entscheidung über `Accepted`* fasst zusammen, was der fachliche Owner vorher wissen sollte. Das Dokument nennt je abnahmebindender Anforderung des [Lastenhefts](../../../spec/lastenheft.md) (jedes **Muss**; alle `LH-QA-*` und `LH-RB-*` gelten wie Muss) den Beleg und seine Grenze. Er ersetzt keine Quelle; widerspricht er einer, gewinnt die Quelle. Er driftet mit jedem Commit. Die Zuordnung Anforderung → Plan führt die [Rückverfolgung](rueckverfolgung.md) (älterer Stand); `LH-FA-15` und `LH-FA-16` (Soll) und `LH-FA-17` (Kann) sind nicht Teil der Erstabnahme.

**Lesart.** *Beleg* ist ein Test oder ein Ziel, das läuft. Alle genannten `make`-Ziele außer `make lasttest` sind Teil von `make gates`. Der Lauf mit frischen Stufen ist der CI-Lauf [46282886195](https://github.com/pt9912/odata-recorder/actions/runs/46282886195) (`main`, `02253f39`, frischer Runner, `make gates`, grün, Log gelesen: `test` und `race` im Lauf ausgeführt); von dort bis `94e536f4` unterscheiden sich Quelltext, Tests, Bau, Gates, Spezifikation und Handbuch nicht. Der lokale `make gates` auf `94e536f4` ist grün, seine Stufen `build`, `test`, `race`, `handbuch`, `katalog` und `lint` kamen aus dem Schicht-Cache. Für den Code nach [slice-redaction-orte](done/slice-redaction-orte.md) und [slice-redaction-header-query](done/slice-redaction-header-query.md) liegt kein CI-Lauf vor (§7 dort, *Gates*). *Belegt* heißt: jedes Akzeptanzkriterium hat einen Fänger; die Spalte *Grenze* sagt, was er nicht trägt. *Verletzt* heißt: das Audit hat am gebauten Binary ein Verhalten gemessen, das der Anforderung widerspricht; ein vorhandener Fänger hebt das nicht auf. Testnamen sind nachgesehen, ihr Inhalt ist für diesen Stand nicht neu mit Mutationen geprüft. Paragraph-Angaben zu Plänen geschlossener Wellen gelten für den Volltext im Archiv der Welle (`archiv.zip`), nicht für den Stub.

Abkürzungen der Tabellen: H = Happy Path, B = Boundary, N = Negative. Fundorte: Tests `TestE2E…` in `tests/e2e/` (`make test-integration`, am gebauten Binary ohne Netz), `ODV4-…` in der Abnahmematrix (`TestAbnahmeMatrix`, `TestVertragMatrix`; `make test`, `make test-contract`), `TestDurchstichM2`, `TestM3`, `TestM4`, `TestM6…`, `TestProtokolltreue` und `TestRecordErweiterungen` in `tests/integration/` (`make test`), übrige unter `src/` (`make test`, `make test-race`).

## Gesamtbild

| Klasse | Anzahl | belegt | offene Lücke |
|---|---|---|---|
| `LH-FA-*` Muss (01 bis 14, 18) | 15 | 14, je mit Grenzen | `LH-FA-14` **verletzt** |
| `LH-QA-*` | 7 | 6, je mit Grenzen | `LH-QA-04` **verletzt** (Zusage zu persistenten Recordings) |
| `LH-RB-*` | 4 | 4 mit Fängern, je mit Grenzen | `LH-RB-04` unter Vorbehalt: das Audit bewertet sie nicht (Abschnitt *Redaction*) |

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
| `LH-FA-08` Abfrageoptionen | H: `ODV4-Q-11` b ([slice-abnahme-belege](done/welle-betrieb/slice-abnahme-belege.md) §7); B: `ODV4-Q-12` (`$top=0` mit Count); N: `ODV4-E-01`, `-E-03` | Teilumfang nach der Matrix; zusätzliche Funktionen nicht |
| `LH-FA-09` Workspaces | H: `TestWorkspaceZweiAusDerselbenBaseline`; B: `TestWorkspaceResetAufDerDatei`, `TestM6Cursor`; N: `TestWorkspaceResetUnbekannt`; Weg über den Admin-Listener: `TestM6Rundlauf`, `TestE2EAdmin` | H und N sind **nicht** über den Admin-Listener gefahren, sondern an Dienst und Datei ([slice-bootstrap-m6](done/welle-admin-api/slice-bootstrap-m6.md) §3, Tabelle *Kriterien · Träger*) |
| `LH-FA-10` Snapshots | H: `TestSnapshotRundlauf`, `TestM6Cursor`, `TestM3`; B: `TestSnapshotLeerMitCursor`; N: `TestSnapshotUngueltigeID` | B und N nicht über den Admin-Listener (ebenda). Ein Snapshot eines fremden Service trägt `ODR-E7002` („unbekannt“); das bleibt (User, 2026-11-29; `SPEC-129` Nr. 18) |
| `LH-FA-11` Unvollständige Daten | H, N: `TestE2EMock`, `ODV4-E-04`, `TestM4`; B: `TestZeileH11PartialUnknown` und die Fälle `$top` im Import | B ist am Import-Dienst belegt, nicht am Binary |
| `LH-FA-12` Betriebsarten, Fallback | H, B, N: `TestE2EHybrid` (*disabled*, *POST ohne Eintrag*, *POST mit Eintrag*), `TestM4` (Verbindungszähler des Referenzdienstes) | Zähler eines Referenzdienstes im selben Container; `SIGTERM` bei wartender Upstream-Anfrage nicht gefahren |
| `LH-FA-13` Verwaltung | H, B: `TestE2EAdmin` (*Rundlauf*, *leere Listen*), `TestM6Rundlauf`; N: `TestM6AbweisungOhneAenderung`, `make test-security` | fehlerhafte Anfragen mit gültigem Token nur in drei Formen am Programm (vom Owner anerkannt, [welle-betrieb](done/welle-betrieb/welle-betrieb.md) §4, Antwort d); keine Begrenzung der Fehlversuche, nur ihrer Audit-Einträge |
| `LH-FA-14` Schutz der Daten | H: `TestE2ESchutz`, `TestSicherheitCanary` (`make test-security`); B: `TestE2ESchutz` (*Nutzlast*); N: *unredigierbar*, *Speicher voll*, `TestE2EAdmin` (`capture_status`) | **Verletzt** (Abschnitt *Redaction*); `TestSicherheitMatrix` führt die offenen Formen mit Soll Klartext. Canary und Matrix zeichnen allein im Modus `record` auf. Werte, die ein Client in `mock` oder `hybrid` schreibt, werden nicht redigiert (Entscheidung des Owners, Handbuch *Schutz der Daten*). Der Pfad wird nicht redigiert (`LH-FA-14.a`); der Owner hat das als Grenze bestätigt (User, 2026-11-30); das Handbuch nennt ihn im Kapitel *Aufzeichnen und Wiedergeben*, das Kapitel *Schutz der Daten* nicht |
| `LH-FA-18` Import | H: `TestM6Rundlauf`, `TestM3`; B: `TestZeileH11PartialUnknown`; N: Import-Tests (Konflikt, Key, Metadaten), `TestE2EAdmin`; Zusatzregeln: `TestCoverageBaseline` und `TestM4` (Coverage je Baseline), `TestZeileG2Teilprojektionen`, `TestIM14ImportAutorisierung` | Konflikt- und Key-Fälle am Dienst, nicht am Binary; der Import hält die Beobachtungen einer Session im Speicher, ohne Obergrenze |

## Nichtfunktionale Anforderungen

| Anforderung | Beleg | Grenze |
|---|---|---|
| `LH-QA-01` Latenz p95 | `make lasttest`, Profil `abnahme`, auf `0b78c3fe` (2026-11-29, Messender Verifier, ein Aufruf): `replay` 10,451 ms, `mock` 32,407 ms, 0 Fehler, `abnahme=ja` (Bericht `2026-11-29-lasttest-abnahme-verifikation`); Zielwert vom Owner bestätigt | ein Aufruf, eine Maschine, kein Gate; Host ruhig im Sinne der Schwelle (Proben 1,42 bis 4,13 von 10,00), nicht frei (Entwicklungsumgebung, fremde Container, Swap belegt); gemessen im Prozess, nicht beim Client; der Produktcode ist seit [slice-redaction-orte](done/slice-redaction-orte.md) und [slice-redaction-header-query](done/slice-redaction-header-query.md) geändert, die Messung ist älter; zur Zahl gleichzeitiger Requests gibt es keine Zusage |
| `LH-QA-02` Determinismus | 100 Läufe nach Reset: `make test-determinism` (Replay, [SPEC-038](../../../harness/vertraege/SPEC-038-test-determinism.md)), `TestAbnahmeDeterminismus` (Mock) | im Prozess des Tests, nicht am Binary; nur die Strategie `sequential`; `hybrid` nicht gemessen |
| `LH-QA-03` Isolation | 20 Workspaces: `TestAbnahmeIsolation`; Neustart: `TestAbnahmeNeustart`, `TestE2EMockNeustart`, `make test-image`; Fehler-Injektion: `TestAbsturz` ([slice-absturztest](done/welle-betrieb/slice-absturztest.md) §7) | Prozessende an 10 Port-Grenzen, eine Operation je Lauf; nicht: Stromausfall, Ende während fsync oder `COMMIT`, Anhängen, Import, gebautes Binary |
| `LH-QA-04` Datensicherheit | `make test-security`: `TestSicherheitCanary` (106 Stellen), `TestSicherheitMatrix` (591 Zellen, [SPEC-041](../../../harness/vertraege/SPEC-041-test-security.md) Nr. 11), Netzwerkzugriffstest (17 Admin-Endpunkte ohne Token, Listener nur Loopback oder TLS) ([slice-test-security](done/welle-admin-api/slice-test-security.md) §7, [slice-redaction-orte](done/slice-redaction-orte.md) §7, [slice-redaction-header-query](done/slice-redaction-header-query.md) §7) | **Verletzt** für persistente Recordings (Abschnitt *Redaction*), auch im Modus `record`: 247 der 591 Zellen erwarten Klartext (Grenze, ungeprüft oder noch nicht geliefert). Die Matrix spielt nach Import, Workspace und Snapshot ab; Aufzeichnen in `mock` und `hybrid` führt kein Canary-Lauf; kein Zugriff von einem anderen Host; eine von 106 Stellen und Formen ohne das Canary-Präfix ungefangen |
| `LH-QA-05` Fehlerdiagnose | `TestVertragFehlerklassen` (vier Klassen, Status, Code, ohne Geheimnis), `TestBetriebSpansUndZaehler` ([slice-betrieb-spans-nachweis](done/welle-betrieb/slice-betrieb-spans-nachweis.md) §7) | `ODR-E5002`, `-E5007`, `-E5008` nicht als Klasse am HTTP-Eingang (`ODR-E5002` fängt der Determinismus-Test) |
| `LH-QA-06` Portabilität | Image, frisches Datenverzeichnis, Neustart: `make test-image` ([slice-container-image](done/welle-betrieb/slice-container-image.md) §7); gleiches Verhalten: `make test-determinism`; CI-Test der Messmethode: Lauf 46224108333 | ein Lauf über `make` ersetzt den CI-Test nicht (Lastenheft 0.11.0). Volume-Betrieb, anderer Container auf altem Bestand, andere Architektur nicht belegt |
| `LH-QA-07` Protokolltreue | `TestProtokolltreue`; unbekannte Erweiterungen: `TestRecordErweiterungen` ([slice-abnahme-belege](done/welle-betrieb/slice-abnahme-belege.md) §7) | Referenzdienst des Tests, kein fremder Dienst; ein Body unbekannten Medientyps (auch `$batch` mit `multipart/mixed`) und ein `$batch` als JSON werden weitergeleitet, aber nicht abgelegt; vom abgelegten Austausch liest der Test vier Felder |

## Randbedingungen

| Anforderung | Beleg | Grenze |
|---|---|---|
| `LH-RB-01` OData-Kompatibilität | dokumentierter Teilumfang: `SPEC-049` mit `LH-RB-01.a`; 36 Fixtures `ODV4-…` und Negativfälle: `make test-contract` | Referenzanfragen, keine Konformitätssuite; nicht gegen fremde Implementierungen |
| `LH-RB-02` HTTP(S) | Listener: `TestHTTPSEndeZuEnde`, `TestHTTPSClientFehler`; Upstream samt Zertifikatsfehler: `TestTLS`, `TestTransportTLS`; Abschalten nur ausdrücklich: `TestKonfigTLSWiderspruch`; Admin: `TestAdminRahmenUeberTLS` | im Prozess des Tests mit Test-CA; Vertrauensanker des Systems nicht geprüft |
| `LH-RB-03` Linux, CI | `make test-image` (byte-gleiches Programm aus zwei Bauten), `make test-integration`; CI auf `ubuntu-24.04`: [46224108333](https://github.com/pt9912/odata-recorder/actions/runs/46224108333), [46197078589](https://github.com/pt9912/odata-recorder/actions/runs/46197078589) auf `main` ([slice-ci-github-actions](done/welle-betrieb/slice-ci-github-actions.md) §7) | die CI-Läufe gelten als Nachweis von „in Docker-basierten CI-Umgebungen möglich“ (User, 2026-11-29), mit der Grenze: ein Runner (`ubuntu-24.04`, von GitHub gestellt), eine Plattform; Runner und Docker nicht gepinnt, nativer Start nicht belegt |
| `LH-RB-04` Schutz von Daten | Zugriff: `make test-security`; Redaktion: `TestSicherheitCanary`, `TestKonfigRedactionTrifftJedesZeichen`; Aufbewahrung: `TestAlterGrenze`, `TestAlterAus`, `TestAlterDelete`; Audit: `TestAuditEintraegeJeFall`, `TestAuditCanary`; Dokumentation: [Benutzerhandbuch](../../user/benutzerhandbuch.md), Kapitel *Einstellungen*, *Aufzeichnen und Wiedergeben* und *Schutz der Daten* | **Unter Vorbehalt** (Abschnitt *Redaction*): die Redaktionsregeln lassen die dort genannten Formen aus, und der Test auf Geheimnisoffenlegung findet sie nicht; das Handbuch nennt sie als Grenze, kein Gate bindet diese Sätze. Aufbewahrung am Dienst belegt, nicht am Binary; das Handbuch beschreibt nicht, welche Vorgänge `audit.jsonl` festhält (User, 2026-11-28); Betreiberpflichten prüft kein Gate |

## Redaction: `LH-QA-04`, `LH-FA-14`, `LH-RB-04`

Quelle ist `2026-11-29-redaction-audit`: eine Messung des Architect am gebauten Binary, je Zelle einmal, ohne Mutation; kein Gate. Maßstab ist der Wortlaut des [Lastenhefts](../../../spec/lastenheft.md); die Spezifikation kann ihn nicht verengen. Gegenargument bei den unteren Stufen: `LH-FA-14` sagt „gemäß definierten Regeln“.

**Belegt**

- Logs, Spans, `audit.jsonl`, Diagnose, Coverage und Import-Report trugen in keinem Modus einen Canary-Wert. Die Admin-API zeigt von den Werten allein den Pfad (Liste der Exchanges).
- Geschwärzt sind die 7 gelisteten Header, gelistete Query-Namen in `raw_query` und in `Location` und `Content-Location` sowie gelistete Namen als JSON-Mitglied (Audit §3, mit den dort genannten Grenzen).
- `LH-FA-14` Boundary und Negative: die Fänger der Tabelle oben; das Audit widerspricht ihnen nicht.
- `LH-QA-04`, Verwaltungsschnittstellen: Netzwerkzugriffstest; nicht Gegenstand des Audits.
- Seit Teil I der Härtung ([slice-redaction-orte](done/slice-redaction-orte.md) §7), nur für neue Aufzeichnungen: ein `$batch` als JSON wird in beiden Richtungen nicht gespeichert; unter einem Pfad, der ab dem zweiten Teil eine gelistete Eigenschaft nennt, werden Strings geschwärzt, und eine Zahl verwirft den Body; Pfadschreibweisen nach `SPEC-118` Nr. 14. Beleg: Unit- und Rundlauf-Tests, `TestSicherheitMatrix`, Review und Verifikation am gebauten Binary. Die Fänger zum Verifikations-Befund V-1 sind nicht erneut geprüft.
- Seit Teil II ([slice-redaction-header-query](done/slice-redaction-header-query.md) §7), nur für neue Aufzeichnungen: in `Location`, `Content-Location`, `Link`, `Refresh`, `OData-EntityId`, `OData-Location`, `Referer` und `X-Original-URL`, in Anfrage und Antwort, werden die Werte gelisteter Parameter (auch hinter `#name=`) geschwärzt und die Benutzerangabe entfernt; die Query-Namen `password`, `passwd`, `secret`, `refresh_token` sind gelistet; Record und Replay bilden denselben Match-Key. Beleg: Unit-Tests mit eigenem Orakel, `TestSicherheitCanary` (106 Stellen), `TestSicherheitMatrix`, je ein Lauf am gebauten Binary in Review und Verifikation. Die Tests zu den Verifikations-Befunden V-1 und V-2 sind nicht erneut geprüft.

**Verletzt** (Einordnung nach Audit §4.1, ohne die mit Teil I und II behobenen Fälle)

1. **Verletzt nach Lesart des Architect** („konfiguriertes Geheimnis“ meint den Namen, nicht den Ort): gelisteter Query-Name in Links im Body, dort auch die Benutzerangabe. `LH-FA-14.a` nennt für Link-Annotationen `REDACT_JSON_PATHS`; dessen Form nimmt `@odata.nextLink` nicht an.
2. **Zu härten, noch nicht geliefert:** ein gelisteter Query-Name hinter `;` in der Query (`?x=1;access_token=…`) steht im Klartext (`2026-11-30-slice-redaction-orte-verifikation` V-2; Entscheidung: User, 2026-11-30; Vertrag `SPEC-115` Nr. 4).

**Zu härten in einem eigenen Slice nach B, noch nicht geschnitten und nicht geliefert** (User, 2026-11-30; [Offene Entscheidungen](offene-entscheidungen.md) Nr. 25 bis 27; Formen am gebauten Binary in `2026-11-30-slice-redaction-header-query-verifikation` V-3, V-4 und im Review F-1, F-7)

- Kopfzeile `Location : …` mit Leerzeichen vor dem Doppelpunkt (Vertrag `SPEC-115` Nr. 2).
- Fragment-Routing `#/access_token=` und `#!access_token=` (Vertrag `SPEC-115` Nr. 8 a, auch in Bodies).
- `#` in der Anfragezeile, `?x=1#password=…`, mit 500 `ODR-E9001` und dem Wert in `raw_query` (Vertrag `SPEC-136` Nr. 4 j).
- Das [Benutzerhandbuch](../../user/benutzerhandbuch.md) nennt „auch im Fragment wie `#access_token=…`“ als erfasst; für `#/access_token=` und `#!access_token=` gilt das noch nicht, und es sagt das auf `main` nicht (Berichtigung: Lieferung von B).

Die Formen 1 und 2 und die drei darüber sind nicht als Grenze anerkannt; sie werden behoben (nächster Absatz). Folge bis dahin und für vorhandene Datenverzeichnisse: Datenbank, Blobs und Snapshots tragen den Klartext, der Import trägt ihn in Entities, Baseline-Snapshot und Workspace-Snapshot weiter, und `replay` liefert ihn aus.

**Härtung** (User, 2026-11-30, vor `Accepted`; Zustand je Slice: sein Verzeichnis)

- [slice-redaction-orte](done/slice-redaction-orte.md) (A, Teil I, geliefert): `$batch` als JSON nicht speichern, Eigenschaft mit gelistetem Namen im Pfad, Canary als Matrix der Orte. Behoben sind die zwei klar verletzten Fälle des Audits (`Authorization`, `Cookie`, `Set-Cookie` und `url` in einem JSON-`$batch`; Einzel- und komplexe Property `password` und `secret`).
- [slice-redaction-header-query](done/slice-redaction-header-query.md) (A, Teil II, geliefert): Header mit URL samt Benutzerangabe, Query-Namen `password`, `passwd`, `secret`, `refresh_token`. Damit sind die Header-Fälle und die Fälle in `Location` und `Content-Location` aus dem Audit behoben, soweit sie die Form aus `SPEC-115` Nr. 8 haben.
- [slice-redaction-body-links](in-progress/slice-redaction-body-links.md) (B, offen): Geheimnisse in URLs innerhalb eines Bodys schwärzen, samt Benutzerangabe; das deckt 1 und 2. Betroffene Antworten brauchen beim Abspielen `REPLAY_REDACTED_BODIES=true`.
- Ein weiterer kleiner Slice nach B für Nr. 25 bis 27 (User, 2026-11-30); der Planner hat ihn noch nicht geschnitten. Die Entscheidung nennt nicht, ob er wie A und B vor `Accepted` liegen muss; bis zu seiner Lieferung ist `LH-QA-04` für diese Formen nicht erfüllt.
- Bestehende Datenverzeichnisse behalten den Klartext und sind neu aufzuzeichnen. Nach den Härtungs-Slices ist der Lasttest neu zu fahren und `make gegenproben` neu zu stempeln.

**Akzeptiert** (Entscheidungen des fachlichen Owners)

- Werte, die ein Client in `mock` oder `hybrid` schreibt, auch unter gelisteten Namen (2026-11-27 und 2026-11-28).
- Core-Dumps, Swap, Diagnose-Dumps und Body-Logging in Middleware als Pflicht des Betreibers (2026-11-27 und 2026-11-28).
- Als dokumentierte Grenze bewusst Klartext (2026-11-30): **Pfad und Schlüssel** (Datenbank und Admin-API), **`$filter`**, **Freitext**, **nicht gelistete Namen**, dazu aus der URL-Regel eine **URL kodiert in einer anderen URL**, eine **URL in einem Mitgliedsnamen** und eine **Benutzerangabe mit unkodiertem `/`, `?`, `#` oder über 4096 Bytes**. Der Eintrag steht in `LH-FA-14.a` (Architect) und seit Lastenheft 0.12.0 unter Out-of-Scope von `LH-FA-14`, mit Bezugnahme bei `LH-QA-04`. Das Handbuch nennt den Pfad im Kapitel *Aufzeichnen und Wiedergeben*, das Kapitel *Schutz der Daten* nicht.
- Ebenso bewusst Klartext (2026-11-30, seit Lastenheft 0.13.0): `$search`, `$apply`, Parameter-Alias, Alias aus `$compute`, JSON Patch, Name-Wert-Paare, kodierte Strings, EDMX, `$value` mit Schlüssel als Segment ([Offene Entscheidungen](offene-entscheidungen.md) Nr. 14); keiner der Härtungs-Slices ändert an ihnen etwas.
- Ebenso bewusst Klartext (2026-11-30, seit Lastenheft 0.14.0): Feldname mit Namensraum in der Adresse, Antwort eines asynchronen `$batch`, Schreibweisen, die erst der Zieldienst deutet; in den `$batch`-Fällen samt Anmelde-Kopfzeilen und Sitzungs-Cookies der Teile ([Offene Entscheidungen](offene-entscheidungen.md) Nr. 20).
- Ebenso bewusst Klartext (2026-11-30, seit Lastenheft 0.15.0): `null` und Wahrheitswert unter einem treffenden Namen; ein Fragment ohne `name=`; ein selbst eingestellter Parametername mit `?`, `"`, `<` oder `>`; Namen, die sich allein in der Schreibweise jenseits von ASCII unterscheiden; eine URL mit kodierten Trennzeichen auch außerhalb einer anderen URL ([Offene Entscheidungen](offene-entscheidungen.md) Nr. 22).
- Ebenso bewusst Klartext (2026-11-30, seit Lastenheft 0.16.0): `Link`, `Refresh` und Adressen in Bodies mit unkodierten Leerzeichen und Sonderzeichen; Benutzerangabe hinter `\\` oder einem einfachen `/`; `??password=`; unkodierte Adresse in einem nicht gelisteten Query-Parameter, auch beim Weiterblättern vom Client selbst zurückgesendet; Leerraum im Parameternamen in Headern, auch durch eine gefaltete Zeile; Kopfzeile ohne Doppelpunkt ([Offene Entscheidungen](offene-entscheidungen.md) Nr. 24 und 28 bis 32).

**`LH-RB-04`.** Das Audit bewertet diese Anforderung nicht. Zugriffskontrolle, Aufbewahrung und Audit sind davon nicht berührt. Offen bleibt, ob Redaktionsregeln mit den Lücken oben und ein Test auf Geheimnisoffenlegung, der sie nicht findet, „abgesichert“ erfüllen. Das [Benutzerhandbuch](../../user/benutzerhandbuch.md), Kapitel *Aufzeichnen und Wiedergeben*, beschreibt die Lücken ([slice-handbuch-record-replay](done/slice-handbuch-record-replay.md)) seit [slice-redaction-orte](done/slice-redaction-orte.md) die Regeln zu `$batch` als JSON und zur Eigenschaft im Pfad und seit [slice-redaction-header-query](done/slice-redaction-header-query.md) die acht Header mit Adresse samt dem, was darin stehen bleibt; die Formen zu Nr. 25 bis 32 nennt es auf `main` nicht alle. Die Sätze sind nach den letzten Auflagen der Verifikationen nicht erneut geprüft, und kein Gate bindet ihre Aussagen.

**Nicht geprüft** (Audit §7, soweit seither nicht gemessen): unter anderem das Abspielen mit einem Dienst der Version `2.0`, der schreibende Upstream-Fallback, Trailer, TLS, mehrere Services, freie Seiten der Datenbank. Die Verifikation von Teil I maß den Replay-Fallback in `hybrid` für die Formen dieses Teils. Die Verifikation von Teil II fuhr am Binary weder `mock` noch `hybrid`, TLS, `REDACT_HEADERS` noch eigene Query-Namen; Trailer führte sie mit.

## Was zur Erstabnahme außer den Belegen fehlt

Die Bedingungen stehen in der [Roadmap](in-progress/roadmap.md), Zeile M7.

| Punkt | Stand | Wer |
|---|---|---|
| `make gegenproben` grün (keine Bedingung von M7 in der Roadmap) | grün für `cdee6350` (nach dem Merge von [slice-redaction-orte](done/slice-redaction-orte.md)): 236 Fälle, 0 rot, Stempel `4b4ab274` ([SPEC-102](../../../harness/vertraege/SPEC-102-gegenproben.md) *Zeitbudget*); die Prüfsumme der Eingaben auf `4b4ab274` gleicht dem Stempel. Das Soll von 120 s hält nicht (144,7 s, dritter gültiger Lauf darüber; entschieden mit [ADR-0033](../adr/0033-gegenproben-ohne-image-export-soll-bleibt.md), Umsetzung in [slice-gegenproben-ohne-export](open/slice-gegenproben-ohne-export.md)). [slice-redaction-header-query](done/slice-redaction-header-query.md) ändert danach Eingaben (`src`); nach seinem Merge neu zu stempeln | Integrationsschritt |
| [slice-race-laufzeit](done/welle-betrieb/slice-race-laufzeit.md) in `done/` | erfüllt (§7 dort), in `main` | erledigt |
| Zeit je Paket der Stufe `race` auf dem Runner (keine Bedingung von M7 in der Roadmap) | gelesen: CI-Lauf [46276969411](https://github.com/pt9912/odata-recorder/actions/runs/46276969411) auf `0b78c3fe` (`success`, Stufe `race` gesamt 605,5 s); höchste Zeit je Paket 224,8 s (`src/hexagon/model`) von 600 s, `src/bootstrap` 157,8 s, jedes Paket unter 450 s ([SPEC-122](../../../harness/vertraege/SPEC-122-test-race.md) Nr. 5). Die dem User genannte Schätzung von rund 530 s traf nicht zu. Ein Lauf, Messender Orchestrator; keine Aussage zur Ursache des Abstands zur lokalen Messform (höchstens 402,1 s bei 4 CPUs, drei Läufe) und keine zu einem Laufzeit-Gewinn. Weitere Werte im Register `BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze` | erledigt; die Zahlen sind dem User am 2026-11-29 vorgelegt (Antwort „ok“, Kenntnisnahme) |
| Closure welle-betrieb | erfüllt (2026-11-29, [Ergebnisnotiz](done/welle-betrieb-results.md)); der Gate-Lauf auf den Commits der Closure ist Sache des Integrationsschritts | erledigt |
| Closure welle-admin-api | erfüllt (2026-11-29, [Ergebnisnotiz](done/welle-admin-api-results.md)); der Gate-Lauf auf den Commits der Closure ist Sache des Integrationsschritts | erledigt |
| `LH-QA-01` am Abnahmestand | erfüllt für `0b78c3fe` (nach dem Merge von [slice-race-laufzeit](done/welle-betrieb/slice-race-laufzeit.md) und [slice-test-fake-uhr](done/welle-betrieb/slice-test-fake-uhr.md); Bericht `2026-11-29-lasttest-abnahme-verifikation`); `src/` und `tests/` sind bis `94e536f4` unverändert; [slice-redaction-orte](done/slice-redaction-orte.md) und [slice-redaction-header-query](done/slice-redaction-header-query.md) ändern danach Produktcode, die Messung ist damit älter. Nachgezogen in der Roadmap (M5, M7); die Zahlen stehen in der [Ergebnisnotiz](done/welle-betrieb-results.md) (Punkt L-2 des Berichts). Offen daneben, keine Bedingung von M7 in der Roadmap: die Prüfung der Setzungen des Lasttests (`BEO-REPO/setzungen-des-lasttests-ungemessen`, Adresse Architect) | erledigt |
| Lauf bei Pull Request (keine Bedingung von M7 in der Roadmap) | belegt: [46260521813](https://github.com/pt9912/odata-recorder/actions/runs/46260521813) grün (2026-11-29, [SPEC-217](../../../harness/vertraege/SPEC-217-ci.md) *Stand*); Grenze: kein Pull Request aus einem Fork | erledigt |
| Beleg für `LH-QA-04` und `LH-FA-14` | **offene Bedingung von M7:** beide verletzt (Abschnitt *Redaction*). Härtung entschieden (User, 2026-11-30): [slice-redaction-orte](done/slice-redaction-orte.md) (geliefert), [slice-redaction-header-query](done/slice-redaction-header-query.md) (geliefert), [slice-redaction-body-links](in-progress/slice-redaction-body-links.md); Zustand je Slice: sein Verzeichnis. Dazu der noch nicht geschnittene Slice für [Offene Entscheidungen](offene-entscheidungen.md) Nr. 25 bis 27 (Abschnitt *Redaction*) | Planner; Implementer |
| `LH-QA-01` nach der Härtung | **offene Bedingung von M7:** die Slices ändern Produktcode; Lasttest `abnahme` nach ihrem Merge neu | Verifier |
| Lastenheft `Accepted` | **offene Bedingung von M7.** Status `Draft`; er bleibt so (Entscheidung des Users, 2026-11-29), die Härtung geht `Accepted` voraus (2026-11-30) | fachlicher Owner |

## Vor einer Entscheidung über `Accepted`

**Zuerst: die Redaction**

- `LH-QA-04` und `LH-FA-14` sind verletzt (Abschnitt *Redaction*). Der Owner hat entschieden, die Härtung (A und B) vor `Accepted` zu liefern (User, 2026-11-30); bis dahin steht `Accepted` nicht an.
- Die ihm genannten Klartext-Grenzen hat er anerkannt; sie stehen seit Lastenheft 0.16.0 unter Out-of-Scope von `LH-FA-14`. Den gelisteten Namen hinter `;` hat er zum Härten bestimmt (nicht geliefert).
- Von den neun Formen aus [Offene Entscheidungen](offene-entscheidungen.md) Nr. 24 bis 32 hat er sechs als Grenze anerkannt und drei (Nr. 25 bis 27) zum Härten bestimmt; die drei sind nicht geliefert (Abschnitt *Redaction*).

**Was die Entscheidung bewirkt**

- Ab `Accepted` sind inhaltliche Änderungen am [Lastenheft](../../../spec/lastenheft.md) nur noch über einen dokumentierten Change Request möglich (dort §7).

**Offene Fragen mit Bezug zum Lastenheft**

- `LH-FA-18` sagt „nicht autorisierter Admin-Client“; umgesetzt ist „ohne gültiges Token“, Rollen gibt es nicht ([Offene Entscheidungen](offene-entscheidungen.md) Nr. 12).
- Die Fehlversuche an der Verwaltungsschnittstelle sind nicht begrenzt, nur ihre Audit-Einträge (`SPEC-301`); ein selbst gewähltes, kurzes Token kann geraten werden.
- Der Audit-Eintrag eines `restore` nennt den Snapshot nicht (Offene Entscheidungen Nr. 11).
- Der Ersatzsatz zu `make schema-check` bei `SPEC-004` steht noch, und eine Migrationskette des Schemas gibt es erst mit einer zweiten Schemaversion (Offene Entscheidungen Nr. 8).

**Grenzen der Belege**

- `LH-QA-01`: ein Aufruf auf einer Maschine, kein Gate, im Prozess gemessen und ohne Zusage zur Zahl gleichzeitiger Requests.
- `LH-QA-01`: die Setzungen des Lasttests sind ungeprüft, obwohl der Anlass zur Prüfung erreicht ist (Adresse Architect, `SPEC-216` Nr. 16 g).
- `LH-QA-02`: 100 Läufe im Prozess, nur die Strategie `sequential`, `hybrid` nicht gemessen.
- `LH-QA-03`: der Absturz ist an Port-Grenzen injiziert, nicht als Stromausfall oder Ende während eines Schreibvorgangs der Datenbank.
- `LH-QA-04` und `LH-FA-14`: nicht allein eine Grenze des Belegs, sondern verletzt (Abschnitt *Redaction*). Daneben zeichnen Canary und Matrix allein im Modus `record` auf, und die Matrix führt die Orte ihrer Zeilen, nicht jede Pfadschreibweise; was ein Client in `mock` oder `hybrid` schreibt, wird unredigiert gespeichert; kein Zugriff von einem anderen Host ist geprüft.
- `LH-QA-06` und `LH-RB-03`: eine Plattform und ein von GitHub gestellter Runner, Runner und Docker nicht gepinnt.
- `LH-QA-07`, `LH-RB-01`, `LH-RB-02`: geprüft gegen den eigenen Referenzdienst und eine Test-CA, nicht gegen fremde Implementierungen oder die Vertrauensanker des Systems.
- `LH-FA-09`, `LH-FA-10`: nicht jedes Akzeptanzkriterium läuft über den Admin-Listener; Teile sind am Dienst und an der Datei belegt.
- `LH-FA-13`: fehlerhafte Anfragen mit gültigem Token laufen am Programm nur in drei Formen (vom Owner anerkannt).
- Die Tabellen oben prüfen je Anforderung, dass ein Fänger besteht; sie sind kein erneuter Mutationslauf über den Abnahmestand.

**Nicht Teil der Erstabnahme, aber offen**

- `LH-FA-15`, `LH-FA-16` (Soll) und `LH-FA-17` (Kann) gehören nicht dazu; ihre Wellen laufen teils noch.
- Das Handbuch hat noch keine Kapitel zum Modus `mock` und zu den Logzeilen, der Durchlauf eines Lesers ohne Vorwissen steht aus (`welle-benutzerhandbuch`), und es beschreibt nicht, welche Vorgänge `audit.jsonl` festhält; keine Bedingung von M7.
- Weitere Fragen ohne Bezug zum Lastenheft stehen in den [Offenen Entscheidungen](offene-entscheidungen.md), Punkte an den Architect in der [Ergebnisnotiz von welle-admin-api](done/welle-admin-api-results.md).
