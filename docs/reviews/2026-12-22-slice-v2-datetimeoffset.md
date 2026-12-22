# Review-Report: slice-v2-datetimeoffset — 2026-12-22

**Review-Art:** Code

**Gegenstand:** `slice-v2-datetimeoffset`, Diff `67629781..3259c979db95fa86ffa6aa983e5e8c14cf12a517` (47 Dateien).

**Skill:** `.harness/skills/reviewer.md` @ `c374127428337373b2201417807b612b290aa4dd` ·
**Modell:** GPT-6 (Codex) · **Datum:** 2026-12-22

> **Zitier-Form** *(dieser Block bleibt stehen — er ist Norm, kein
> Ausfüll-Hinweis; die `<Platzhalter>` darin sind Formbeispiele)*. Dieser
> Report friert ein; was er zitiert, bewegt sich
> weiter. Deshalb: **Kennung, nicht Adresse** — `slice-<Kennung>` statt seines
> Lifecycle-Pfads, `make <target>` statt eines Links auf die Sensor-Datei, eine
> Baseline-Stelle als **Tag + Pfad in Inline-Code** statt als Link
> (`v<X.Y.Z>` · `regelwerk/<datei>.md` §<Abschnitt>). Der vendored Baum trägt
> genau einen Tag; der Sprung löscht den alten, und ein Link darauf färbt beim
> nächsten Bump ein Artefakt rot, das niemand mehr anfassen darf. Ein `pfad`-Feld
> auf den **geprüften Gegenstand** ist davon nicht betroffen — es zitiert den
> Stand des Laufs und darf ihn festhalten (`v<X.Y.Z>` ·
> `regelwerk/grundlagen-harness-dateien.md` §harness/README.md als
> Einstiegspunkt — diese Zeile ist selbst ein Beispiel der Form).

**Eingangs-Kontext** (die Verträge, gegen die geprüft wurde — ohne
diese Liste ist der Lauf nicht reproduzierbar):

- `slice-v2-datetimeoffset`, §1, §3 D1–D19, §4 und §6 einschließlich Fehlerpaar- und Modusraster, vor dem Diff gelesen.
- [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) und dessen Bedingungen a bis d.
- `LH-FA-17` f, `LH-QA-02`, `LH-RB-01`; `SPEC-110` Nr. 19, `SPEC-139` Nr. 2, `SPEC-125`, `SPEC-126`, `SPEC-127`, `SPEC-129`, `SPEC-166`, `SPEC-167`, `SPEC-168`, `SPEC-170`–`SPEC-173`, `SPEC-175`, `SPEC-193` und `SPEC-196` an den berührten Nummern.
- `AGENTS.md` (Hard Rules), `harness/README.md` (Sensors und Source Precedence), Reviewer-Skill und `v6.18.1` · `regelwerk/modul-08-agentenrollen.md` und `regelwerk/modul-10-review-harness.md`.
- Frühere Reviews `2026-12-02-slice-metadata-xml-typen-review`, `2026-12-02-slice-v2-schreib-eingabe-review`, `2026-12-02-slice-v2-query-plus-review`, `2026-12-16-slice-v2-filter-in` und `2026-12-16-slice-v2-paging-konfiguration` (Klassenachsen, gemeinsame Typprüfung, Rang und Dienstposition).

---

## Findings

Jedes Finding folgt dem **§Output-Schema des Reviewer-Skills** — der
verbindlichen Single Source of Truth. Die Spalten unten sind nur
**gespiegelt** (Bequemlichkeit beim Ausfüllen), nicht neu definiert; bei
Abweichung gilt der Skill bzw. dessen Quelle
`v6.18.1` · `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill.

<!-- Kein Fließtext, kein Lösungsvorschlag im Befund — je ein Finding pro
     Zeile, 1-2 Sätze. Absichtlich (noch) nicht gate-geprüft: d-check
     `structure` (`table.column[].cell-max-chars`) könnte die Spalten
     `Befund`/`Klasse` zellenlängen-prüfen, sobald genug reale Reports
     zeigen, welche Grenze die gelebte Praxis trägt — verfrüht gesetzt,
     bricht sie am ersten gründlichen Befund. -->

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | D9 sagt Vergleiche nach UTC zu. Die Mutation M9b berücksichtigt bei gleichem Zeitpunkt allein im Ordnungsvergleich den Versatz und lässt `TestV2Zeitpayload*` grün; die unabhängige Probe an denselben drei Entities beobachtet bei `le` nur ID 3 statt 1,2,3 und bei `gt` die IDs 1,2 statt keiner. | `SPEC-166` Nr. 3–4, `SPEC-172` Nr. 9 c, `AGENTS.md` §3.15 | `tests/integration/v2_datetimeoffset_test.go` · `func TestV2ZeitpayloadRundlauf` | ja, M9b und `TestReviewerZeitOrdnungsvergleich` | Fänger führt nur eine Form der Eingabe |
| F-2 | MEDIUM | D11 nennt ganze und gebrochene Millisekunden beiderseits des Ursprungs, die Submillisekunden-Fixtures liegen beide im Jahr 2000. M11b bleibt im JSON-Zeitwert-Raster grün; die Zusatzprobe für `1969-12-31T23:59:59.9999Z` mit `+05:30` sieht in Entity und Collection fälschlich das SAP-Literal mit `ms=0` statt der lokalen ISO-Zeit mit unverändertem Bruchteil. | `SPEC-172` Nr. 9 d, `AGENTS.md` §3.11 und §3.15 | `src/adapters/driven/odata/jsoncodecv2/zeitausgabe_test.go` · `func TestZeitSchreibformen` | ja, M11b und `TestReviewerNegativeSubmillisekunde` | Fänger führt nur eine Form der Eingabe |
| F-3 | MEDIUM | D15 sagt in seinem Mutationsnachweis die Abweisung ungültiger konkreter Codec-Zeitwerte vor Veröffentlichung zu; die Prüfung in `zusammen.beobachte` gilt allein für nichtleeren Versatz. Beim bereits im Testmodell markierten `Zeit`-Feld mit gültigem UTC-Text und leerem Versatz ergibt die unabhängige Fixture-Probe am unveränderten Produktcode Erfolg und einen Blob-Schreiber; der resultierende UTC-Payload verletzt die explizite Zone und wäre im Mock `ODR-E9001`. | `SPEC-172` Nr. 9 b und e, `SPEC-127` Nr. 11 a, `AGENTS.md` §3.15 und §3.16 | `src/hexagon/services/baselineimport/zusammen.go` · `if p.Wert.Versatz != ""` | ja, P15 (unverändertes Produkt, erweiterte Port-Fixture) | Unklare Fehlerbehandlung am Rand des Spec-Bereichs |
| F-4 | MEDIUM | §6 sagt beim Konflikt aus Einzelschlüssel und Datei die eigenständigen Verstöße der Datei zu, `TestDateTimeFormatRang` kreuzt den Einzelschlüssel dabei allein mit Version `2.0`. M17b unterdrückt die Formatprüfung eines V4-Dateieintrags nur bei zugleich gesetztem Einzelschlüssel und lässt sämtliche `TestDateTimeFormat*` grün; dem Start fehlt dann bei `sap` oder `iso8601` im V4-Eintrag der Grund `nur für Version 2.0` und bei fremdem Wert dessen Aufzählungsfehler. | `SPEC-110` Nr. 9, 18 b und 19, `AGENTS.md` §3.15 und §3.16 | `src/bootstrap/datetime_konfig_test.go` · `func TestDateTimeFormatRang` | ja, M17b grün, Probe `TestReviewerFormatQuellenV4` vorbereitet | Paar von Ursachen ohne Fänger |

## Gegenproben

Exaktes Git-Archiv des Handoffs, mit den Moduldateien des lokal vorhandenen Testimages `sha256:d3f9cc6b87544f701388a209f79ce893b675eb3050b52a7051ef1cebcf16fe24` vor jedem Container-Lauf verglichen (`cmp` beider Dateien, bytegleich). Das Image diente als Go-Umgebung; die Testquellen stammten ausschließlich aus dem Archiv. Scope und Container jeweils vier CPUs und 4 GiB RAM, kein zusätzlicher Swap, `flock /tmp/odata-recorder-heavy.lock`, `--network none`, nur lesbar eingebundenes Archiv; die Mutationen liefen in einer Prozesskopie im Container. Je Tabellenmutation ein separater Go-Testprozess ohne Detektor und mit `-count=1`. Die Mutation M19 baute das Binary neu und fuhr den zugehörigen E2E-Test. Die ursprüngliche Fassung von M11 erreichte den Test wegen einer unbenutzten lokalen Variable nicht; M11c ist die korrigierte, kompilierende Gegenprobe. Die gemessenen Laufzeiten sind Einzelwerte zur Identifikation der Läufe.

Die fokussierte Nullprobe (`TestVertrag`, `TestZeit`, `TestWorkspaceZeit`, `TestDateTimeFormat`, `TestV2Zeit`, `TestV2LiteralFormen`, `TestZeitImport`) war über acht Pakete grün: CSDL V2 116,611 s, JSON V2 108,526 s, URL V2 0,458 s, Bootstrap 5,263 s, Modell 0,014 s, Import 0,060 s, Mock 0,078 s, Integration 5,088 s. Der Binary-Lauf `TestE2EAdmin/V2_DateTimeOffset` war mit `sap` und `iso8601` grün (0,883 s).

| Probe | Zusage und Mutation | Tatsächlicher Ausgang |
|---|---|---|
| M1 | D1, Merkmal am jeweils anderen deklarierten Zeittyp setzen. | `TestVertrag/D4_Schlüsseltypen` rot: Einzel-Properties und Schlüssel, Basis sowie Mitte und Blatt haben falsche Merkmale. |
| M2 | D2, die markierte Property am Client-Body-Leser verbieten. | `TestZeitwertUmfang` rot: `property_typ` bei gültigem Eingabewert. |
| M3 | D3, SAP-Millisekunden vom UTC-Zeitpunkt aus erneut um den Versatz verschieben. | `TestZeitwertSAP` rot: UTC-Text bei den Vorzeichenfällen weicht ab. |
| M4 | D4, ISO-Bruch auf elf Ziffern abschneiden. | `TestZeitwertISO` rot: zwölfte Ziffer fehlt. |
| M5 | D5, den Rohmarker der markierten Property als `wert` abweisen. | `TestZeitwertFehler` rot: in allen drei Antwortwegen fehlt der redigierte Wert. |
| M6 | D6, lokales Kalenderjahr nach Umrechnung nicht mehr prüfen. | `TestZeitwertFehler` rot: SAP an beiden Jahresgrenzen wird angenommen. |
| M7 | D7, kompakten URL-Versatz nicht zulassen. | `TestZeitliteralFormen` rot: `literal` an Schlüssel und Filter. |
| M8 | D8, Längenprüfung für unpräfigierte ISO-Kandidaten auslassen. | `TestZeitliteralFehler` rot: `literal` statt `zu_lang` für 513 Bytes. |
| M9 | D9, Versatz bei UTC-Gleichheit in jeden Vergleich einbeziehen. | `TestV2ZeitpayloadRundlauf` rot: Gleichheitsfilter liefert nichts statt IDs 1,2. |
| M9b | D9, Versatz bei UTC-Gleichheit nur für die vier Ordnungsoperatoren in den Vergleich einbeziehen. | Repo-Fänger `TestV2Zeitpayload*` grün (0,715 s); unabhängiger Test `TestReviewerZeitOrdnungsvergleich` original grün (0,220 s), mutiert rot (0,243 s), falsche `le`- und `gt`-Treffer. F-1. |
| M10 | D10, markiertes Schlüsselliteral mit `datetime` schreiben. | `TestZeitSchluesselAdresse` rot: falsches Präfix. |
| M11c | D11, ISO-Ausweichform allein bei ISO-Option verwenden. | `TestZeitSchreibformen` rot: SAP und der Schreiber-Nullwert liefern `ms=0` für gebrochene Millisekunden. |
| M11b | D11, SAP-Ausweichform nur ab dem Jahr 1970 anwenden. | Repo-Zeitwertprobe `TestZeit*` grün (0,111 s); `TestReviewerNegativeSubmillisekunde` original grün, mutiert rot (je 0,002 s), `ms=0` statt präziser lokaler Zeit. F-2. |
| M12 | D12, Versatz am `null` einer markierten Property zulassen. | `TestZeitSchreibfehler` rot: unzulässiger Wert erreicht die Ausgabe. |
| M13 | D13, beim Zusammenführen nur Art und UTC-Text vergleichen. | `TestZeitImportKonflikt` rot: fehlender Konflikt und Veröffentlichung. |
| M14 | D14, Workspace UTC-Text statt lokalem Text speichern. | `TestWorkspaceZeitpayload` rot: POST ergibt `ODR-E9001`, Payload fehlt. |
| M14b | D14, Import UTC-Text statt lokalem Text speichern. | `TestZeitImportPayload` rot: Nutzdaten und Beitrags-Hash weichen ab. |
| M15 | D15, jede normalisierbare gespeicherte Zeit zulassen. | `TestWorkspaceZeitpayloadFehler` rot: HTTP-Antwort mit Status 200 statt `ODR-E9001`. |
| P15 | D15, Port-Fixture `+24:00` durch fehlenden Versatz ersetzen, Produktcode unverändert. | `TestZeitImportUngueltigerPortwert` rot (0,002 s): Fehler nil, ein Blob-Schreiber. F-3. |
| M16 | D16, Vorgabe für V2 auf `iso8601` setzen. | `TestDateTimeFormatLesen` und `TestDateTimeFormatFeld` rot: ungesetzter Wert ergibt ISO statt SAP an Einzelwert und Datei. |
| M17 | D17, `sap` im typisierten Build an V4 zulassen. | `TestDateTimeFormatBuild` rot: Handle und Ablage statt `ErrUngueltig`, bei explizitem und implizitem V4 in allen vier Modi. |
| M17b | D17, Formatprüfung im V4-Dateieintrag bei gleichzeitig gesetztem Einzelschlüssel auslassen. | Repo-Fänger `TestDateTimeFormat*` grün (1,850 s). Der Verlust der genannten Verstoßzeilen folgt direkt aus dem mutierten Zweig; eine zusätzliche V4-Probe (`TestReviewerFormatQuellenV4`) wurde vorbereitet, ihr eigener Lauf aber vor Erhalt der gemeinsamen Sperre beendet. Die Probe wurde in dieser Review-Runde nicht ausgeführt. F-4. |
| M18 | D18, SAP- und ISO-Option beim Bau vertauschen. | `TestDateTimeFormatJeDienst` rot: SAP-Dienste liefern ISO, ISO-Dienste SAP. |
| M19 | D19, ISO-Schreibform auch auf unmarkiertes `Edm.DateTime` anwenden. | `TestE2EAdmin/V2_DateTimeOffset/iso8601` rot: `Alt` hat ISO-Text statt SAP-Form. |

Die Prüflinie enthält 23 kompilierende Produktmutationen, davon 20 rot und drei grün in den jeweiligen Repo-Fängern, dazu P15 am Original. Die unabhängigen ausgeführten Zusatzproben verwenden weitere Elemente der Klassen aus D9 und D11. Die vorbereitete D17-Zusatzprobe bleibt dem Fix-Lauf vorbehalten. Für den übergebenen Gate-Stand hat der Auftraggeber zwei zum Handoff-HEAD und Working-Tree-Hash passende Stempel geprüft; die damaligen Laufprotokolle sind nicht mehr vorhanden. Die gezielten Läufe dieses Reviews prüfen die Mutationstabelle; ein kompletter Gate-Neulauf ist Sache des nächsten Implementer-Handoffs. Das temporäre Prüfprotokoll liegt unter `/tmp/datetimeoffset-review-3259-run.log`. Die vorbereiteten Zusatzproben liegen unter `/tmp/datetimeoffset-review-3259/mutations/`.

## Negativbefunde

<!--
Eine Zeile pro betrachtetem Bereich. Ohne diesen Block ist "keine
Findings" nicht von "nicht geprüft" unterscheidbar (Modul 10
§Reviewer berichtet auch, was er nicht gefunden hat).
-->

| Bereich | Ergebnis |
|---|---|
| `src/adapters/driven/odata/csdlv2`, `src/hexagon/ports/outbound/outboundtest` | Geprüft, ohne Befund. Typbindung, geerbte Properties und Schlüssel, gemeinsame Typmenge und V4-Nullwertprobe sind im Diff nachvollziehbar. |
| `src/adapters/driven/odata/jsoncodecv2` | Geprüft. Drei Lesewege der Antwort, sechs Client-Body-Wege, Marker, Zeit- und Offsetgrenzen, Schlüsselpräfix, Schreibfehler und UTC-Rundlauf geprüft. F-2 betrifft die Grenze des Ausgaberasters. |
| `src/adapters/driven/odata/urlparserv2` | Geprüft, ohne Befund. Beide Literalformen, ASCII-Präfix, Plus-Lesart, Einzel- und zusammengesetzte Schlüssel, Filtervergleich, beide Listenformen sowie 512-/513-Byte- und 1001-Werte-Rang. |
| `src/hexagon/model` | Geprüft. Neue Angaben sind versionsneutrale Teile des Modells, kanonische Ortszeit und die Umrechnung sind gemeinsam; F-1 betrifft das Ordnungsvergleichsraster. |
| `src/hexagon/services/baselineimport` | Geprüft. Vergleich nach Zeitpunkt und Zone sowie Payload und Beitrags-Hash sind in den Fängern belegt; F-3 betrifft den Rand des Codec-Ports. |
| `src/hexagon/services/mock` | Geprüft. Fehlende, redigierte und ungültige Speicherwerte sowie gemeinsamer Workspace-Payload und Rücklesen geprüft. F-1 betrifft den beobachteten Vergleichseffekt im Mock. |
| `src/bootstrap` | Geprüft. Auswertung der Einstellung, Vorgabe, typisierter Build vor Ablage und sechs Dienstanordnungen nachvollzogen; F-4 betrifft das Paar aus Version und konkurrierender Einzel-/Datei-Konfiguration. |
| `tests/integration`, `tests/e2e` | Geprüft. Nullprobe und Binary-Rundlauf mit beiden Formen grün. F-1 und F-2 betreffen nicht geführte Klassenachsen. |
| `spec/spezifikation.md` | Geprüft, ohne Befund bei Urteilen und Rang zu Zeitformat, Literal, Versatz, Konfiguration, Build und Payload. |
| `docs/user` | Geprüft, ohne Befund. Die Betriebsanleitung enthält Schreibform, UTC-Vergleiche, Query-Plus und importierten Altbestand. |
| `docs/plan/planning` | Geprüft. D1–D19 und Randformen aus §6 gelesen, F-1 bis F-4 betreffen Umfang der Fänger und behauptete Port-Validierung. |

Rohbytes gegengelesen: `zeitversatz_test.go`, `datetimeoffset_test.go` unter Mock, `datetime_konfig_test.go` unter Bootstrap und `benutzerhandbuch.md` mit `LC_ALL=C grep -P` auf Escape-Folgen, BOM und NBSP. Die Marker-Fixtures bauen die Escape-Folge aus Bytewerten, der Konfigurationstest nutzt die gemeinsame NBSP-Hilfe.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 4 |
| LOW | 0 |
| INFO | 0 |

**Finding-Klassen dieses Laufs:** Fänger führt nur eine Form der Eingabe · Unklare Fehlerbehandlung am Rand des Spec-Bereichs · Paar von Ursachen ohne Fänger

<!--
Die Klassen-Zeile ist der Übergabepunkt in den Steering-Loop-ZÄHLER. Sie
wird bei der Slice-Closure (§7) ins Beobachtungs-Register eingetragen und
dort gezählt; bei 3x wird der Reviewer-Skill geschärft (Modul 10 §Pflege).

DIE KLASSEN-BEZEICHNUNG MUSS ÜBER LÄUFE HINWEG STABIL SEIN. Dieser Report
kennt das Register NICHT (er ist Lauf-Beleg) — die Zuordnung zur Beobachtung
passiert erst bei der Slice-Closure und braucht den wiedererkennbaren Namen.
Ab dann zitiert die Closure die Kennung; dort ist die Bezeichnung nur noch
Label. Niemand muss alte Reports lesen: die Häufung steht im Register, nicht
in einem Archiv-Scan.
-->

## Verdikt

**Merge-blockierend:** ja, F-1 bis F-4.

**Übergabe:** F-1 bis F-4 gehen an den Implementer, der Plan- und Vertragsrand von F-3 zusätzlich an Planner und Architect. Die **Finding-Klassen** gehen zusätzlich
in die Slice-Closure §7 und von dort in den Zähler. Dieser Report selbst
ist ein **Lauf-Beleg** (Audit: dieser Diff, dieser Skill, dieses Modell,
dieses Verdikt) — er wird über Läufe hinweg nicht wieder gelesen, und
muss es nicht. Der Report ersetzt keine
Verifikation — DoD-/Spec-Konformität prüft der Verifier separat
(Modul 11; anderes Prüf-Artefakt, anderer Eingabe-Kontext).
