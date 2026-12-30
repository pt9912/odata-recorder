# Slice slice-v2-datetimeoffset: `Edm.DateTimeOffset` im V2-Umfang

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-odata-v2-iam](../welle-odata-v2-iam.md), Punkt 1 des Auftrags.

**Bezug:** `LH-FA-17`, `LH-FA-18`, `LH-QA-02`, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-110` Nr. 2, 9, 17 bis 19 · `SPEC-125` Nr. 11 und 14 · `SPEC-126` Nr. 9 bis 11 · `SPEC-127` Nr. 2, 4, 5, 9 bis 11, 14, 15, 17 · `SPEC-129` Nr. 4 und 20 · `SPEC-139` Nr. 2 · `SPEC-166` Nr. 2 bis 6 · `SPEC-167` Nr. 3 · `SPEC-170` Nr. 2 bis 4 · `SPEC-171` Nr. 5, 7, 8 · `SPEC-168` Nr. 1 und 4 · `SPEC-172` Nr. 4 bis 9 · `SPEC-173` Nr. 3, 5, 10 · `SPEC-175` Nr. 8 · `SPEC-193` Nr. 3 · `SPEC-196` Nr. 3, 7 · `LH-FA-17.a` · `ARC-001`, `ARC-011`.
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie.

**Verantwortlich:** pt9912 (Zweig slice-v2-datetimeoffset)

**Autor:** pt9912. **Datum:** 2026-12-01.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Eine V2-Property vom Typ `Edm.DateTimeOffset` behält Zeitpunkt und Versatz in Aufzeichnung, Import, Mock-Lesen und Schreiben. Schlüssel, Filter verwenden den UTC-Zeitpunkt in allen sechs Vergleichen, die Sortierung in beiden Richtungen. Im V2-Filter gilt die ISO-Zeitform auch ohne Präfix (`SPEC-173` Nr. 5). Der Mock schreibt standardmäßig die SAP-Form mit ISO 8601 für Submillisekunden. `iso8601` ist je V2-Dienst einstellbar (`SPEC-110` Nr. 19, `SPEC-172` Nr. 9). Direkt gebaute Dienste folgen derselben V2-Vorgabe und der typisierten Startprüfung (`SPEC-139` Nr. 2). Das Handbuch beschreibt unbeobachtete Zeitwerte im Workspace und den Import mit einer neuen `import_id` als Weg zu einer Baseline mit diesen Beobachtungen.

Der Metadaten-Leser unterscheidet die beiden Zeitdeklarationen beim Aufbau der wirksamen Properties. Dieselbe Unterscheidung gilt für direkt deklarierte und geerbte Schlüssel. Der Leser für Antworten und Client-Bodies übernimmt den exakten UTC-Zeitpunkt und den kanonischen Versatz aus SAP- und ISO-JSON-Zeitwerten. Der URL-Leser bildet Zeitliterale mit oder ohne Präfix auf dieselbe UTC-Schlüsselidentität und denselben Filteroperand ab. Der V2-Antwortschreiber hält das bei seiner Konstruktion gesetzte Zeitformat unveränderlich. Er schreibt versetzte Zeitwerte in SAP-Form oder ISO 8601 mit jedem der 2879 kanonischen Minutenversätze und verwendet in der Adresse das Präfix des deklarierten Typs. Bei zugleich gesetzter Einzelvariable bleiben die Verstöße der Datei je Dienst in jedem Modus erhalten. Baseline, Beitrags-Hash, Workspace und Snapshot führen die lokale ISO-Zeit mit explizitem Versatz. Beim Zusammenführen beobachteter Werte entscheidet das Paar aus Zeitpunkt und Versatz. Der Import prüft den Versatzvertrag an jeder zurückgegebenen Entity auf der Grundlage ihrer wirksamen Properties am Beginn des gemeinsamen Zusammenführungsaufrufs. Eine Verletzung ergibt vor Veröffentlichung `ODR-E9001` (`SPEC-127` Nr. 9, 17). Der gemeinsame Workspace-Schreibpfad übernimmt dieselbe Payload-Form. Die Abnahme über schreibende V2-HTTP-Anfragen ist im Abnahmeabschnitt von §6 verortet. Der Composition Root leitet das geprüfte Zeitformat an den Schreiber des jeweiligen V2-Services weiter. Aufnahme und Replay erhalten die Antwort-Bytes. Der Import erzeugt für beide Einstellungen die kanonische lokale Payload.

**Übernimmt** (Geber [`slice-v2-adresse-schluessel`](../done/slice-v2-adresse-schluessel.md), `AGENTS.md` §3.13): die Adresse in `__metadata.uri` und `Adresse` für einen Schlüsselteil des neuen Typs trägt das Literal dieses Typs, unterschieden vom `datetime'…'` einer Property aus `Edm.DateTime` (W1, §6); die Form entscheidet der Architect an `SPEC-172` Nr. 6 h.

**Übernimmt** (Geber [`slice-v2-schreib-eingabe`](../done/slice-v2-schreib-eingabe.md), `AGENTS.md` §3.13; Architect, 2026-12-02): der Leser der Client-Bodies liest die Werte allein nach `SPEC-172` Nr. 4 (`SPEC-172` Nr. 8 g). Liegt jener Slice beim Start in `done/`, gilt jede Änderung an Nr. 4 und an der Menge der Typen (`SPEC-170` Nr. 3, 4) auch für ihn: der Fänger der Werte führt diese Aufrufstelle mit, und eine Property aus V2-`Edm.DateTimeOffset` im Body ist danach kein `property_typ` mehr. Beide ändern `jsoncodecv2` und laufen nicht zugleich.

**Übernimmt** (Geber [`slice-v2-schreib-eingabe`](../done/slice-v2-schreib-eingabe.md), Review F-5, `AGENTS.md` §3.13; Planner, 2026-12-02): die Regel „`Edm.Date` gehört in V2 nicht zu den sieben Typen“ steht im Paket `jsoncodecv2` an drei Stellen (`entity.go`, `schreiber_bau.go` und `eingabeUnterstuetzt` in `eingabe_deuten.go`), und `TestEingabeWerteWieAntwort` vergleicht nur Typen der sieben, sodass eine Abweichung der Menge zwischen Leser der Antworten, Schreiber und Leser der Client-Bodies nur die eigene Tabelle der jeweiligen Stelle fängt. Wer die Menge der Typen ändert, zieht alle drei Stellen nach; der Fänger führt jede Stelle (ein Fall je Stelle) oder die Stellen sind eine. Die Aufteilung entscheidet der Architect vor dem Code; `Edm.Date` bleibt in V2 `property_typ`.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Die übrigen Typen außerhalb (`Edm.Time`, `Edm.Double` und die anderen der Menge) — nicht im Auftrag.
- Delta-Verhalten um `lastModifiedDateTime` und Stichtagsparameter — SAP-Erweiterung, Out-of-Scope der Welle (§6 dort); eine solche Property ist hier eine gewöhnliche Property.
- Funktionen in `$filter` — [`slice-v2-filter-funktionen-modell`](../done/slice-v2-filter-funktionen-modell.md), [`slice-v2-filter-funktionen`](../done/slice-v2-filter-funktionen.md).
- Dienste der Version `4.0` — die V4-Proben prüfen das Merkmal im Nullwert und den Versatzvertrag am gemeinsamen Import-Port.

**Keine Mindestzahl.** Ein Slice mit *einem* echten Ausschluss ist besser als
einer mit vier erfundenen; die vier Klassen sind ein Suchraster, keine
Ausfüll-Liste. Suchreihenfolge: Was übernimmt ein **Folge-Slice** (mit
Kennung — und die Kennung muss den Punkt auch annehmen)? Was bleibt als
**Bestand** bewusst stehen (mit Begründung)? Was wäre ein **anderer Vorgang**?
Welche **Schicht** rührt der Slice nicht an?

Was hier steht, ist die Grenze, an der ein wachsender Slice sich messen lässt:
Wer später etwas mitnimmt, das hier ausgeschlossen war, hat den Plan
**geändert**, nicht nur ergänzt.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst — die
Gate-Läufe und die fünf Closure-Pflichten darunter zählen nicht mit.

- [x] Werte (`LH-FA-17`, `LH-RB-01`): die Metadaten führen den Typ als unterstützt, der Leser der Antworten liest jede entschiedene Form, der Schreiber schreibt die Form nach der Einstellung je Dienst (Schlüssel und Feld nach dem Vertrag, Vorgabe die Form des Handbuchs von SAP; ein anderer Wert und die Einstellung an einem Dienst der Version `4.0` `ODR-E2001`) mit Rundlauf, `Edm.DateTime` bleibt unverändert; der Import weist eine Verletzung des Versatzvertrags am Codec-Erfolgswert vor der Veröffentlichung ab; die Menge der Typen gilt an allen drei Stellen des Pakets gleich, je Stelle ein Fänger, oder die Stellen sind eine (Sendung von [`slice-v2-schreib-eingabe`](../done/slice-v2-schreib-eingabe.md), §1).
- [x] URL: `datetimeoffset'…'` im Schlüssel und in `$filter` mit Vergleich und Ordnung nach dem Zeitpunkt (`LH-QA-02`); jede Fehlform nach dem Vertrag.
- [x] Am Binary belegt (Rundlauf V2: importieren, filtern, ausgeben) und Kapitel zu V2 im Handbuch nachgezogen (Typen, Literale, Folge im Betrieb).
- [x] `make gates` grün.
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register (`../observations/`) fortgeschrieben — neues Verzeichnis `BEO-<KUERZEL>/<slug>/` oder eine weitere Datei in dessen `evidence/`; **kein Zaehler wird gesetzt**, er folgt aus den Dateien. Keine Beobachtung angefallen ist ebenfalls eine Antwort und wird in §7 notiert.
- [x] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [x] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen — im Repo **ohne** Wellen-Betrieb hier geprüft, im Repo **mit** Wellen von der nächsten Welle-Closure (auch für Slices ohne Wellen-Zugehörigkeit).

## 3. Plan (vor Code)

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8,
nicht die Antwort: Pfad-Berührung ist nicht hinreichend, und eine
Aussagen-Berührung steht hier gar nicht.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/adapters/driven/odata/csdlv2` | update | Unterstützte Zeitdeklaration und Versatzmerkmal aus dem deklarierten Typ. Vertragsproben für Funde, direkte und geerbte Schlüssel und Properties. |
| `src/adapters/driven/odata/jsoncodecv2` | update | Wert mit Versatz aus SAP- und ISO-JSON lesen. Ausgabeform je Schreiber, Vertragsprobe je Einstiegspunkt. Eine Typprüfung für Antwortleser, Client-Body und Antwortschreiber. |
| `src/adapters/driven/odata/urlparserv2` | update | Zeitliteral im Einzel- und zusammengesetzten Schlüssel, auf beiden Vergleichsseiten und in beiden Listenformen mit gemeinsamen Zeitregeln und getrenntem Fehlerort. |
| `src/hexagon/model` | update | Merkmal der Property, Versatz am Wert, Umrechnung von ISO und Millisekunden. Sekundenbruchteile bleiben bei der Umrechnung als Ziffern erhalten. Kanonform für lokale Zeit mit expliziter Zone und Prüfung des UTC-Textes für die Ausgabe. Payload in lokaler Zeit, Identität und Vergleich nach UTC. |
| `src/hexagon/services/baselineimport`, `src/hexagon/services/mock` | update | Importgleichheit nach Zeitpunkt und Versatz, Prüfung des Versatzvertrags je Codec-Erfolgswert als erste Operation von `zusammen.beobachte` vor dem Zusammenführen, kanonischer Payload samt Beitrags-Hash, gemeinsame Workspace-Schreiblogik und Rücklesen aus Baseline und Snapshot. |
| `src/hexagon/ports/inbound/import.go` | update | Der Fehlerkommentar folgt dem Rang und der Ursache der Importprüfung nach `SPEC-127` Nr. 1 bis 3, 9 und 17. |
| `src/bootstrap` | update | `SERVICE_DATETIME_FORMAT` und `datetime_format` lesen. Direkten `Build` vor Ablage und Verdrahtung prüfen. Das wirksame Format je V2-Dienst an seinen Schreiber geben (`SPEC-110` Nr. 19, `SPEC-139` Nr. 2, `SPEC-175` Nr. 8). |
| `tests/integration/v2_datetimeoffset_test.go`, `tests/e2e/stufe_v2_datetimeoffset_test.go`, `tests/e2e/stufe_admin_test.go` | update | V2-HTTP-Rundlauf in der Integration. Rundlauf für beide Zeitformate am Binary innerhalb der vorhandenen Admin-Stufe. |
| `docs/user/benutzerhandbuch.md`, Kataloge der Spezifikation | update | V2-Ausgabe und Konfiguration sowie unbeobachtete Workspace-Werte und der Weg über Import und Workspace-Anlage. `make handbuch-check` prüft die Betriebsanleitung als Ist-Beschreibung. |

**Leser des geänderten Verhaltens** (gesucht am Stand der Anlage nach `DateTimeOffset(V2)` und `datetimeoffset`; der Planner sucht beim Start neu): `src/adapters/driven/odata/csdlv2/namen.go`; unter `src/hexagon/ports/outbound/outboundtest` die Dateien `metadata_codec_v2_aufloesen.go`, `metadata_codec_v2_funde.go`, `metadata_codec_v2_modell.go`, `odata_codec_v2_vertrag.go`, `odata_codec_v2_zeit.go`; `jsoncodecv2/schreiber_entity_test.go`, `jsoncodecv2/schreiber_helfer_test.go`; `urlparserv2/helfer_test.go` (führt das Literal als `literal_typ`); für den Schlüssel (am 2026-12-01 nach `odata_version` gesucht) `src/bootstrap/konfig_version.go`, `lebenszyklus.go`, die Tests `konfig_version_test.go`, `version_anlage_test.go`, `wurzel_test.go` und `make katalog-check`. Die Spezifikation bindet den neuen Vertragsstand über die Stellen im Kopf.
**Zusage · Fänger** (Planung vor Code). Die benannten Mutationen sind beim Implementer-Handoff einzeln zu belegen.

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| D1 | `Edm.DateTimeOffset` in V2-Properties und Schlüsseln, auch geerbt, setzt `VersatzErhalten` (`SPEC-171` Nr. 5, 7, 8). | `TestVertrag/D4_Schlüsseltypen` (beide Zeittypen als Property und Schlüssel über Basis und zwei Ableitungen), dazu die Modell- und Fundproben F5, G1 und G5 sowie V4 `TestVertrag/I1_Wiederholung` für das Merkmal im Nullwert. | Merkmal bei geerbter Property verlieren. | andere |
| D2 | Die Menge unterstützter Typen gilt für Antwortleser, Schreiber und Client-Body-Leser (`SPEC-170` Nr. 4, `SPEC-172` Nr. 4, 6 und 8 g). | `TestZeitwertUmfang`: dieselben unterstützten und bekannten fremden Typen an allen drei Einstiegspunkten. Die Prüfung des unterstützten Typs steht in `propertyUnterstuetzt`. | Einen der drei Pfade auf die alte Menge beschränken. | andere |
| D3 | SAP-JSON-Formen `/Date(ms)/` und `/Date(ms±hhmm)/` erhalten denselben UTC-Zeitpunkt und den angegebenen Versatz (`SPEC-172` Nr. 9 a und b). | `TestZeitwertSAP`: Vorzeichen der Millisekunden und der Zone kreuzen, je Randpunkt des lokalen und des UTC-Jahres. | Den Versatz zweimal auf `ms` anwenden. | andere |
| D4 | ISO-JSON-Formen erhalten die genaue Präzision und Zone (`SPEC-172` Nr. 9 a und b). | `TestZeitwertISO`: Minuten, Sekunden, jede Bruchlänge von 1 bis 12 samt nachlaufender Null, ohne Zone, mit `Z` und mit beiden Vorzeichen, einschließlich Nullversatz. | Bei neun Nachkommastellen abschneiden. | andere |
| D5 | Falsche Datenform, falscher JSON-Typ, `null` und Marker folgen der Reihenfolge pro Lesepfad (`SPEC-172` Nr. 1, 4, 8 g und i, 9 a und b). | `TestZeitwertFehler`: Entity, Collection sowie Client-Body je Schreibart mit Property-Ort, Marker und Fehlerpaaren. | Jede leere Zeichenkette als fehlend behandeln. | andere |
| D6 | Zeitangaben an den Grenzen für Datum, Uhrzeit und Versatz sind gültig; außerhalb ist das Urteil `wert` (`SPEC-126` Nr. 10 d, `SPEC-172` Nr. 9 a und b). | `TestZeitwertISO` und `TestZeitwertFehler`: Datum, Uhrzeit, Sekundenbruch und Versatz, Grenzen lokal und UTC. | Nur das lokale Jahr prüfen. | andere |
| D7 | URL-Literale in Schlüssel und Filter liefern den genauen Zeitpunkt (`SPEC-173` Nr. 3, 5 und 10, `SPEC-172` Nr. 9 a und c). | `TestZeitliteralFormen`, `TestZeitliteralSchreibweisen`, `TestZeitliteralPlus` und HTTP `TestV2LiteralFormen`. Achsen: Einzel- und zusammengesetzter Schlüssel, Vergleich links/rechts, beide `in`-Formen, direkter Filterleser und `ParseURL`, Query-Plus je Lesart, `+` und `%2B` im Pfad. | Versatz ohne Doppelpunkt nur im Filter lesen. | andere |
| D8 | Fehler am URL-Schlüssel und im Filter haben den Ort und die Rangfolge aus `SPEC-173` Nr. 1, 3, 5 und 10. | `TestZeitliteralFehler` und `TestZeitliteralRang` prüfen Tokenlänge 512/513, ungültigen ISO-Kandidaten nach `T`, bloßes Datum und kleines `t`, UTC-Grenzen, frühere Verstöße und den 1001. Listenplatz. `TestSchluesselLiteralPaar` prüft Schlüsselpaare. | Den Wert vor der Längengrenze lesen. | andere |
| D9 | Schlüsselidentität, Filter und Sortierung gelten nach UTC, das Ergebnis behält den Versatz (`SPEC-166`, `SPEC-167`, `SPEC-172` Nr. 9 c). | `TestV2ZeitpayloadRundlauf` filtert zwei Entities mit gleichem UTC-Zeitpunkt und prüft je Entity den gespeicherten Versatz. `TestV2ZeitpayloadGleichstand` führt alle sechs Vergleiche bei zwei UTC-Grenzen, Literal auf beiden Seiten, zwei Versatzzuteilungen und beide Sortierrichtungen mit unverändertem Ergebnis-Versatz (48 Filter, 4 Sortierungen). `TestZeitpunktOrdnungMitVersatz` prüft alle 324 geordneten Paare aus drei UTC-Zeitpunkten und sechs Versatzwerten in den sechs Vergleichen und `OrdneWerte`. `TestV2ZeitpayloadSchluessel` löst dieselbe Entity über verschiedene Literal- und Versatzformen und über die gelieferte Adresse auf. | Den Versatz in den Vergleich einbeziehen. | andere |
| D10 | `Adresse` und `__metadata.uri` schreiben das Literal des jeweiligen deklarierten Typs (`SPEC-172` Nr. 6 h und 9 c). | `TestZeitSchluesselAdresse`: Adresse, Entity und Collection, Einzel- und gemischter Schlüssel, beide Reihenfolgen und Rücklesen im eigenen URL-Leser. | Im gemischten Schlüssel `datetime` auch für die Offset-Property schreiben. | andere |
| D11 | Die Ausgabe je Einstellung erhält Zeitpunkt und Versatz, bei Submillisekunden ist die SAP-Alternative ISO (`SPEC-172` Nr. 9 d). | `TestZeitSchreibformen` über Entity und Collection mit `sap`, `iso8601` und dem Nullwert des Schreibers, 150 Werte um den Ursprung (beide Epochenseiten × drei Versatzvorzeichen × 25 Bruchformen: ohne und je 1 bis 12 Ziffern mit kleinstem und größtem Bruch dieser Länge), dazu die sechs Einzelfälle einschließlich `null`. `TestZeitSchreibformenAlleVersaetze` kreuzt alle 2879 kanonischen Minutenversätze mit drei UTC-Zeitlagen, den Einstellungen `sap` und `iso8601` sowie Entity und Collection (34548 Ausgaben samt Rundlauf). | Submillisekunden bei `sap` runden. | andere |
| D12 | Die Schreiberschnittstelle weist ungültigen Zeitpunkt, unzulässigen oder fehlenden Versatz nach Property-Merkmal ab (`SPEC-168` Nr. 1, `SPEC-172` Nr. 9 d). | `TestZeitSchreibfehler`: Entity und Collection mit beiden Schreibformen, ungültiger UTC-Text, Jahresgrenzen, ungültige oder fehlende Zone, Zone an unmarkiertem Wert oder `null` ohne Ausgabe. | Fehlenden Versatz am konkreten Wert als `+00:00` ergänzen. | andere |
| D13 | Importgleichheit prüft Zeitpunkt und Versatz (`SPEC-127` Nr. 10, `SPEC-172` Nr. 9 e). | `TestZeitImportPayload` liest identische Beobachtungen je Zone. `TestZeitImportKonflikt` prüft alle Ungleichheiten des Paars aus Zeitpunkt und Versatz, eigenen Fehlerort und keine Veröffentlichung. | Gleichheit nur nach UTC vergleichen. | andere |
| D14 | Payload speichert Zeit mit lokalem Datum und expliziter Zone und stellt sie über Baseline, Workspace und Snapshot wieder her (`SPEC-172` Nr. 9 e). | `TestZeitImportPayload` prüft Manifest und Beitrags-Hash mit drei Zonen, Legacy- und Nullwert. `TestWorkspaceZeitpayload` schreibt und liest lokale Zeit, Legacy und `null` für POST, PUT und PATCH am gemeinsamen Workspace-Pfad. `TestV2ZeitpayloadRundlauf` prüft die Baseline im Workspace und den Snapshot-Restore mit unverändertem Payload. | UTC-Text ohne Versatz persistieren. | andere |
| D15 | Ein ungültiger Zeitwert im gespeicherten Payload ergibt `ODR-E9001` (`SPEC-196` Nr. 3 d). In der Baseline übersprungene Zeitwerte gelten im Workspace als unbeobachtet (`SPEC-172` Nr. 9 e, `SPEC-129` Nr. 4). Ein Verstoß des Codec-Erfolgswerts gegen den Versatzvertrag ergibt vor dem Zusammenführen der Entity `ODR-E9001` (`SPEC-127` Nr. 9, 17). | `TestWorkspaceZeitpayloadFehler` prüft ungültige gespeicherte Zeit × Entity, Collection, Count. `TestWorkspaceZeitpayloadNichtBeobachtet` und `TestWorkspaceZeitpayloadMarker` unterscheiden fehlenden und redigierten Wert. `TestZeitImportUngueltigerPortwert` führt beide Aufrufstellen mit Property-Merkmal, Art, Text, Versatz, konkretem Typ, Vererbung und Schlüssel. `TestZeitImportUngueltigerPortwertRang` und `TestZeitImportUngueltigerPortwertCodecFehler` prüfen das Fehlerraster in §6 vor Veröffentlichung und Wiederholung. `TestV2ZeitpayloadRundlauf` belegt Leseerfolg nach Import und den Fehler bei defekter Speicherzeit auch über HTTP. | Einen fehlerhaften Payload-String als gewöhnlichen Wert ausgeben. | andere |
| D16 | Konfiguration unterscheidet Abwesenheit, Leerwert, `sap`, `iso8601`, fremden Wert und falschen JSON-Typ (`SPEC-110` Nr. 19 a und c). | `TestDateTimeFormatLesen` prüft 34 Formen × zwei Quellen × vier Versionsklassen. `TestDateTimeFormatFeld` führt elf Feldzustände (fehlend, `null`, leere, gültige und fremde Texte sowie vier falsche JSON-Typen) als Paare in sechs Dateipositionen × vier Versionsklassen. | V4 ohne Schlüssel mit `sap` initialisieren. | andere |
| D17 | Fehlerrang, Doppelsatz, Versionsfehler und `ODR-E2001` vor `DATA_DIR`, dazu `ErrUngueltig` beim direkten `Build` (`SPEC-139` Nr. 2) (`SPEC-110` Nr. 11, 12, 18 b und 19). | `TestDateTimeFormatRang` führt 34 Einzelwerte × elf Dateifeldklassen × elf Formen der Dateiversion, einschließlich gesetztem und defaultmäßigem V4 sowie falschen JSON-Typen (4114 Fälle). `TestDateTimeFormatDoppelsatzDiensteModi` führt 1080 Fehlerpaare (fünf Modusklassen × drei Dateiversionsformen × vier Dateifeldklassen × sechs Dienstpositionen × drei gesetzte Einzelwerte). `TestDateTimeFormatModi` kreuzt Format- und Versionsklasse in beiden Quellen mit je Modus. `TestDateTimeFormatBuild` führt vier Versionen × neun Formate × vier Modi über den typisierten Einstieg. Bei gültigem Format und zulässiger Kombination aus Modus und Version entsteht ein Handle. Bei Ablehnung bleiben Ablage und Dienstliste des Aufrufers unverändert. `TestDateTimeFormatBuildDienste` setzt jedes unzulässige Format je wirksamer Version an jede Position einer Liste mit einem bis drei Diensten (492 Zellen). | Gültige Einstellung an V4 annehmen oder den Wert im Fehler ausgeben. | andere |
| D18 | Der gewählte Schreiber wirkt nur für den jeweiligen V2-Service im Mock (`SPEC-110` Nr. 19 c, `SPEC-175` Nr. 8). | `TestDateTimeFormatJeDienst` führt zwei verschieden eingestellte V2-Services und einen V4-Service in allen sechs Reihenfolgen im selben Build. `TestE2EAdmin/V2_DateTimeOffset` prüft die Antwort-Bytes in Record und Replay und liest nach Import dasselbe Wertepaar in beiden Mock-Schreibformen. | Schreibform des ersten Service auf alle Schreiber übertragen. | andere |
| D19 | V2-Aufnahme, Import und Mock-Lesen erfüllen Happy Path und Boundary f, V4 und V2-`Edm.DateTime` behalten ihre Datenform (`LH-FA-17` f, `SPEC-172` Nr. 9). | `TestE2EAdmin/V2_DateTimeOffset` prüft am Binary Import und Replay je Format, beide Zeittypen in Filtern, Ordnung, Schlüssel und gelieferter Adresse. Dazu kommen unzulässige Zone, gleichzeitige Werte mit verschiedenen Versätzen und die SAP-Ausweichform bei Submillisekunden. | Die vollständige Oberfläche auf UTC ohne Versatz umstellen. | andere |

**Mutationsnachweis für D1 (Implementer).** Die Nullprobe `TestVertrag/D4_Schlüsseltypen` ist grün. Die Gegenproben liefen in einem ressourcenbegrenzten Docker-Container. Je Mutation lief ein eigener Testprozess ohne Detektor.

| Zusage | Mutation | Roter Test |
|---|---|---|
| D1: Merkmal an geerbter Property und geerbtem Schlüssel | Beim Modellaufbau das Merkmal nur für direkt deklarierte Properties setzen. | `TestVertrag/D4_Schlüsseltypen`: Beide Ableitungen verlieren das Merkmal an `Seit` und `Ende`. |
| D1: Die Deklaration `Edm.DateTime` hat das Merkmal im Nullwert. | Das Merkmal für beide Zeittypen setzen. | `TestVertrag/D4_Schlüsseltypen`: `Tag` und `Beginn` sowie direkt deklarierte Felder tragen das Merkmal. |
| D1: `Edm.DateTimeOffset` ist als Property und Schlüssel unterstützt. | Die Deklaration wieder auf den fremden Modelltyp abbilden. | `TestVertrag/D4_Schlüsseltypen`: `schluesseltyp` am gültigen Schlüssel und abweichender Modelltyp der Property. |
| D1: V4-Metadaten haben das Merkmal im Nullwert. | Das Merkmal an einer V4-Property aus `Edm.DateTimeOffset` setzen. | `TestVertrag/I1_Wiederholung`: `Zeit` trägt das Merkmal im V4-Modell fälschlich. |

**Mutationsnachweis für D3 bis D6 (Implementer).** Die JSON-Proben sind am Original grün. `TestZeitwertSAP` kreuzt 24 Zeitformen mit neun Lesepfaden und `TestZeitwertISO` 168 Zeitformen mit diesen neun Pfaden. Die fünf Mutationen liefen je einmal in einem Docker-Prozess ohne Detektor.

| Zusage | Mutation | Roter Test |
|---|---|---|
| D3: SAP-Millisekunden sind bereits UTC. | Den separat angegebenen Versatz noch von den Millisekunden abziehen. | `TestZeitwertSAP`: Der Zeitpunkt weicht bei `+05:30` und `-23:45` ab. |
| D4: ISO-Zeit behält alle zulässigen Bruchziffern. | Bruchteil nach neun Ziffern abschneiden. | `TestZeitwertISO`: Die zehnte bis zwölfte Ziffer gehen verloren. |
| D5: Ein leerer Zeit-String ist `wert` und sein Fehlerort bleibt erhalten. | Einen leeren String als gültiges `null` zurückgeben. | `TestZeitwertFehler`: Der Fehler fehlt oder ein späterer Fehler tritt zuerst auf. |
| D6: UTC-Jahr unter 0001 oder über 9999 ist ein Fehler. | Nur das lokale Jahr prüfen. | `TestZeitwertFehler`: ISO-Zeit übertritt die untere und obere UTC-Grenze. |
| D6: Lokales Jahr unter 0001 oder über 9999 ist ein Fehler. | Nur das UTC-Jahr prüfen. | `TestZeitwertFehler`: SAP-Zeit übertritt die untere und obere lokale Grenze. |

**Mutationsnachweis für D7 und D8 (Implementer).** Das V2-URL-Paket und die HTTP-Probe `TestV2LiteralFormen` sind grün. Die URL-Nullprobe umfasst je Zeitliteral beide Schreibweisen und die vier Filterstellen. `TestZeitliteralSchreibweisen` führt 16 384 ASCII-Schreibweisen des Präfixes je Schlüssel und Vergleich. Je Mutation lief ein ressourcenbegrenzter Docker-Testprozess ohne Detektor.

| Zusage | Mutation | Roter Test |
|---|---|---|
| D7: Der kompakte Versatz ist in der URL lesbar. | Nur die Zonenform mit Doppelpunkt zulassen. | `TestZeitliteralFormen`: Der kompakte Versatz liefert `literal` statt des UTC-Zeitpunkts. |
| D8: Ein fehlgeformter ISO-Kandidat im Filter liefert `literal`. | Die verbleibende V4-Formregel auch auf ISO-Kandidaten anwenden. | `TestZeitliteralFehler`: Der Kandidat liefert `wert` statt `literal`. |
| D8: Die Grenze von 512 Bytes geht der Formprüfung voraus. | Die Längenprüfung für unpräfigierte ISO-Kandidaten auslassen. | `TestZeitliteralFehler`: Das 513-Byte-Token liefert `literal` statt `zu_lang`. |

**Mutationsnachweis für D2 und D10 bis D12 (Implementer).** Die DTO-Ausgabe, der Nachweis der gemeinsamen Typmenge und der Adressrundlauf sind am Original grün. Je Mutation lief ein ressourcenbegrenzter Docker-Testprozess ohne Detektor.

| Zusage | Mutation | Roter Test |
|---|---|---|
| D2: Die markierte Zeit-Property ist an allen drei Einstiegspunkten unterstützt. | Die markierte Property von der gemeinsamen Prüfung ausschließen. | `TestZeitwertUmfang`: gelesene Property fehlt oder Eingabe bzw. Ausgabe melden Typfehler. |
| D10: Adresse und Antwortschreiber verwenden `datetimeoffset` für die markierte Zeit-Property. | In den Schlüssel dieser Property `datetime` schreiben. | `TestZeitSchluesselAdresse`: Abweichung an Adresse und beiden Antwort-Schreibwegen. |
| D11: SAP verwendet ISO für Submillisekunden. | Die Entscheidung für ISO auf die ISO-Option begrenzen. | `TestZeitSchreibformen`: Der SAP-Schreiber gibt ein Millisekunden-Literal für einen submillisekundengenauen Zeitpunkt aus. |
| D11: Bei ganzen Millisekunden entscheidet die Option über SAP oder ISO. | Für jeden Zeitwert mit Versatz ISO schreiben. | `TestZeitSchreibformen`: SAP-Vorgabe und Nullwert ergeben ISO statt SAP. |
| D12: Ein konkreter markierter Zeitwert braucht einen gültigen Versatz. | Leeren Versatz bei der Zeit-Property zulassen. | `TestZeitSchreibfehler`: Entity und Collection schreiben eine Antwort ohne den vorausgesetzten Versatz. |
| D12: Der Wert einer unmarkierten Property trägt keinen Versatz. | Die Prüfung des Merkmals auslassen. | `TestZeitSchreibfehler`: Entity und Collection schreiben die alte Zeit-Property mit Versatz. |
| D12: Der Versatz ist kanonisch. | Auch einen normalisierbaren Versatz wie `-00:00` zulassen. | `TestZeitSchreibfehler`: Die nichtkanonische Zone erreicht die Ausgabe. |
| D12: Der Zeitpunkt ist kanonischer UTC-Text. | Vor der Kalenderprüfung nur die Präfixlänge prüfen. | `TestZeitSchreibfehler`: Fremde Zone, nachlaufende Nullen und zu lange Bruchteile erreichen die Ausgabe. |

**Mutationsnachweis für D9 und D13 bis D15 (Implementer).** Import, Mock und V2-HTTP-Rundläufe sind am Original grün. Jede Mutation lief einmal in einem getrennten ressourcenbegrenzten Docker-Testprozess ohne Detektor.

| Zusage | Mutation | Roter Test |
|---|---|---|
| D9: Filter vergleichen den UTC-Zeitpunkt. | Bei gleichem UTC-Zeitpunkt die Versätze vergleichen. | `TestV2ZeitpayloadRundlauf`: Der Filter verliert beide Entities gleichen Zeitpunkts. |
| D9: Der Gleichstand in der Sortierung verwendet den Schlüssel. | Bei gleichem UTC-Zeitpunkt zunächst die Versätze sortieren. | `TestV2ZeitpayloadGleichstand`: Die Vorzeichenzuordnung bestimmt fälschlich die Reihenfolge. |
| D9: Der Schlüssel verwendet den UTC-Text. | Den UTC-Text beim Schlüssel-Lookup in ein eigenes Literal einhüllen. | `TestV2ZeitpayloadSchluessel`: Die URL findet den importierten Schlüssel nicht. |
| D13: Unterschiedliche Versätze am selben Zeitpunkt sind widersprüchliche Beobachtungen. | Beim Import nur Art und UTC-Text vergleichen. | `TestZeitImportKonflikt`: Der erwartete Konflikt fehlt und ein Blob wird veröffentlicht. |
| D14: Baseline und Beitrags-Hash enthalten dieselbe lokale Zeit mit Versatz. | Beim Import nur UTC in die Payload-Form übernehmen. | `TestZeitImportPayload`: Payload und Beitrags-Hash weichen für drei Zonen ab. |
| D14: Workspace schreibt die kanonische lokale Zeit. | Im Workspace-Schreibpfad nur UTC speichern. | `TestWorkspaceZeitpayload`: Die Antwort schlägt beim Rücklesen fehl, der erwartete Payload fehlt und die Entity bleibt unverändert. |
| D14: Der Workspace-Snapshot erhält den Payload bytegleich. | Beim Schreiben des Snapshot-Manifests die Zeit mit geändertem Versatz speichern. | `TestV2ZeitpayloadRundlauf`: Die Antwort nach Restore und der wiederhergestellte Payload tragen den geänderten Versatz. |
| D15: Gespeicherte Zeit ist kanonisch. | Jede normalisierbare ISO-Zeit als Payload lesen. | `TestWorkspaceZeitpayloadFehler`: Eine nichtkanonische Zeit löst keinen `ODR-E9001` aus. |
| D15: Der rohe Marker an einer Zeit-Property bleibt redigiert. | Die Rohmarker-Prüfung für die markierte Zeit-Property auslassen. | `TestWorkspaceZeitpayloadMarker`: Der zulässige Marker führt zu `ODR-E9001`. |
| D15: Fehlende Altwerte bleiben unbeobachtet. | Beim Lesen der Entity eine fehlende beobachtete Property zulassen. | `TestWorkspaceZeitpayloadNichtBeobachtet`: Die volle Entity bleibt ohne `ODR-E6003`. |
| D15: Ein nichtleerer ungültiger Versatz am konkreten Codec-Zeitwert erreicht den Payload nicht. | Die Prüfung des Versatzes an der Port-Grenze auslassen. | `TestZeitImportUngueltigerPortwert`: Der erwartete Fehler fehlt und ein Blob wird veröffentlicht. |

Rohbytes gegengelesen (`AGENTS.md` §3.18): Die Marker-Gegenprobe in `src/hexagon/services/mock/datetimeoffset_test.go` baut ihre Escape-Folge aus den sechs Bytewerten. Die übrigen neuen Testdateien und diese Planänderung wurden auf Escapes, BOM und NBSP gelesen.

**Ausgangsproben für D16 bis D19 (Implementer).** Auf der isolierten Zusammenführung des Materialisierungsstands mit der Seitengrößen-Konfiguration waren `TestDateTimeFormatLesen`, `TestDateTimeFormatFeld`, `TestDateTimeFormatRang`, `TestDateTimeFormatModi`, `TestDateTimeFormatBuild` und `TestDateTimeFormatJeDienst` grün. `TestE2EAdmin/V2_DateTimeOffset` lief zuvor am gebauten V2-Binary in den Unterfällen `sap` und `iso8601`. Beide Proben liefen ohne Netz mit einem CPU-Kern und 1 GiB Speicher. Der bekannte Test `TestVersionLiteraleAnEinerStelle` führt auch die neuen Zugriffe auf `Dienst.Version` und die ausgelagerte Optionsprüfung.

Rohbytes gegengelesen (`AGENTS.md` §3.18): Das Handbuchbeispiel `benutzerhandbuch.md` enthält beide als Backslash plus Schrägstrich geschriebenen SAP-Escapes. Die Leerraum-Fixtures in `datetime_konfig_test.go` verwenden den byteweise aufgebauten Wert aus `konfig_version_test.go`.

**Mutationsnachweis für D16 bis D19 (Implementer).** Die Originale der DateTimeOffset-, QueryPlus-, Paging- und Versionsstellen-Proben waren auf dem gemeinsamen Stand grün. Der Binary-Rundlauf war vor den zwei Binary-Mutationen grün. Vierzehn Konfigurationsmutationen und zwei Binary-Mutationen liefen im gemeinsamen Batch je in einem eigenen Docker-Testprozess ohne Detektor unter der Rechner-Sperre. Zwei zusätzliche Konfigurationsmutationen für spätere Diensteinträge liefen in einem isolierten Docker-Nachlauf. Der Scope begrenzte den Batch auf vier CPU-Kerne und 4 GiB Speicher ohne Swap. Jeder Container lief mit einem CPU-Kern und 1 GiB Speicher ohne Netz und mit nur lesbar eingebundenen Quellen.

| Zusage | Mutation | Roter Test |
|---|---|---|
| D16: Die Einzelvariable liefert die Schreibform. | Unter einem anderen Schlüssel lesen. | `TestDateTimeFormatLesen`: Die konfigurierte Form oder ihr Formverstoß fehlt. |
| D16: Das JSON-Feld liefert die Schreibform. | Das Feld beim Lesen durch ein anderes Feld ersetzen. | `TestDateTimeFormatLesen`: Die konfigurierte Form oder ihr Formverstoß fehlt. |
| D16: Unset ergibt bei V2 `sap`. | Die Vorgabe als leeren Formatwert zurückgeben. | `TestDateTimeFormatLesen`: Die wirksame V2-Form fehlt. |
| D16: Unset bleibt bei V4 ungesetzt. | V4 ohne Einstellung mit `sap` vorbelegen. | `TestDateTimeFormatLesen`: Der V4-Wert ist fälschlich gesetzt. |
| D16: Nur der festgelegte ASCII-Leerraum wird gekürzt. | Die allgemeine Unicode-Leerraumprüfung verwenden. | `TestDateTimeFormatLesen`: NBSP am Rand wird entfernt und die Form fälschlich angenommen. |
| D16: Bei Wiederholung gilt das letzte Feld. | Doppelte Felder mit `sap` überschreiben. | `TestDateTimeFormatFeld`: Der wirksame Wert weicht ab. |
| D17: Eine ungültige Version erzeugt neben einem gültigen Format keinen Formatverstoß. | Eine nicht bestimmbare Version wie V4 prüfen. | `TestDateTimeFormatLesen`: Eine zusätzliche Meldung steht am Format. |
| D17: Ein Feld des falschen JSON-Typs meldet den Typfehler. | Das falsch typisierte Datumsformat als ungesetzt lesen. | `TestDateTimeFormatRang`: Die Meldung über den Typ fehlt. |
| D17: Neben der Datei erzeugt die Einzelvariable allein den Doppelsatz-Verstoß. | Die Einzelvariable neben der Datei als Format prüfen. | `TestDateTimeFormatRang`: Der Doppelsatz-Verstoß fehlt oder sein Grund weicht ab. |
| D17: Direkter Build weist eine Einstellung an V4 ab. | Den V4-Fall der typisierten Formatprüfung auslassen. | `TestDateTimeFormatBuild`: Der Handle entsteht und die Ablage wird berührt. |
| D17: Direkter Build weist fremde Formatwerte bytegleich ab. | Die Aufzählungsprüfung des typisierten Werts auslassen. | `TestDateTimeFormatBuild`: Build nimmt einen fremden Wert an und öffnet die Ablage. |
| D17: Die Dienstliste des Aufrufers behält ihre Werte. | Die Vorgaben direkt in die übergebene Liste eintragen. | `TestDateTimeFormatBuild`: Die übergebene Dienstliste ändert sich. |
| D17: Die Formprüfung gilt auch in `mock`. | Die Konfigurationsprüfung für `mock` auslassen. | `TestDateTimeFormatModi`: Format, Meldung oder Datenverzeichnis weicht vom Soll ab. |
| D17: Direkter Build prüft fremde V2-Formate an jeder Dienstposition. | Fremde Werte späterer V2-Dienste als ungesetzt behandeln. | `TestDateTimeFormatBuildDienste`: Ein Handle entsteht, die Ablage wird berührt. |
| D17: Direkter Build prüft gesetzte V4-Formate an jeder Dienstposition. | Die Einstellung späterer V4-Dienste vor der Prüfung auslassen. | `TestDateTimeFormatBuildDienste`: Ein Handle entsteht, die Ablage wird berührt. |
| D18: Jeder V2-Dienst behält sein Schreibformat. | ISO 8601 an jeden V2-Schreiber übergeben. | `TestDateTimeFormatJeDienst`: Der SAP-Dienst schreibt ISO 8601. |
| D19: SAP-Antworten behalten den Versatz. | Beim SAP-Schreiben den Zonenteil entfernen. | `TestE2EAdmin/V2_DateTimeOffset/sap`: Die Zeitwerte in der Antwort verlieren den Versatz. |
| D19: ISO wirkt allein auf `Edm.DateTimeOffset` mit Versatzmerkmal. | Die ISO-Option auch auf die alten Zeitwerte anwenden. | `TestE2EAdmin/V2_DateTimeOffset/iso8601`: Der Wert von `Edm.DateTime` hat die falsche JSON-Form. |

**Fixrunde F-1 bis F-4** (Implementer, 2026-12-22). Der präzisierte Importvertrag liegt in `b92b8dc6`. Die fokussierte Nullprobe über Modell, JSON-V2, Import, Bootstrap und Integration und der vollständige Paketlauf des Imports sind grün. Die erneute Nullprobe vor den Mutationen ist ebenfalls grün. Die 29 Gegenproben unten liefen je einmal in einem getrennten `go test -count=1`-Prozess ohne Detektor, in einem netzlosen Docker-Container mit nur lesbaren Quellen, vier CPUs, 4 GiB Speicher ohne zusätzlichen Swap, unter dem gleich begrenzten systemd-Scope und der Rechner-Sperre. 29 von 29 Prozessen waren aus dem jeweiligen angegebenen Grund rot.

| Zusage | Mutation | Roter Test |
|---|---|---|
| D9: Jeder Ordnungsvergleich gilt nach UTC. | F-1: Bei UTC-Gleichheit in allen vier Ordnungsoperatoren den Versatz vergleichen. | `TestV2ZeitpayloadGleichstand`: `le` verliert gleiche Zeitpunkte, `gt` nimmt sie auf; beide Operandenpositionen. |
| D9: Auch zwei Werte mit Versatz vergleichen nach UTC. | Bei `ge` und zwei nichtleeren Versätzen bei UTC-Gleichheit den Versatz einbeziehen. | `TestZeitpunktOrdnungMitVersatz`: `+00:00` gegen `+02:00` ergibt fälschlich falsch. |
| D11: Submillisekunden vor dem Ursprung fallen auf ISO zurück. | F-2: Die Ausweichform bei SAP erst ab 1970 anwenden. | `TestZeitSchreibformen`: für negative Submillisekunden erscheint `ms=0` statt der exakten lokalen Zeit. |
| D11: Die Ausweichform gilt bei jedem Versatz. | Bei SAP und `+00:00` den ISO-Rückfall für Submillisekunden auslassen. | `TestZeitSchreibformen`: bei Nullversatz erscheint ein SAP-Literal statt der präzisen ISO-Zeit. |
| D17: Die Datei behält ihre eigene Formatprüfung bei Doppelkonfiguration. | F-4: Bei gleichzeitig gesetztem Einzelschlüssel die Formatprüfung des V4-Dateieintrags auslassen. | `TestDateTimeFormatRang`: bei explizitem und wirksamem V4 fehlt der Formatgrund neben dem Doppelsatz-Grund. |
| D17: Eine ungültige Version lässt den Formverstoß bestehen. | Bei gleichzeitig gesetztem Einzelschlüssel und ungültiger Dateiversion die Formatprüfung auslassen. | `TestDateTimeFormatRang`: bei `v2.0` und `ISO8601` fehlt die Aufzählungsmeldung. |
| D15: Jeder konkrete markierte Zeitwert hat einen Versatz. | F-3: Leeren Versatz am konkreten markierten Wert zulassen. | `TestZeitImportUngueltigerPortwert`: Fehler fehlt, Kennung, Uhr und Veröffentlichung erfolgen. |
| D15: Ein konkreter markierter Wert hat die Zeitwert-Art. | Fremde konkrete Wertarten an markierten Properties zulassen. | `TestZeitImportUngueltigerPortwert`: String an `Zeit` erreicht die Veröffentlichung. |
| D15: UTC-Text, Versatzform und beide Jahresgrenzen gelten. | Die kanonische Darstellung bei nichtleerem Versatz ungeprüft lassen. | `TestZeitImportUngueltigerPortwert`: unter anderem UTC-Text ohne Sekunden und `-00:00` werden angenommen. |
| D15: Nichtleerer Versatz setzt eine aufgelöste markierte Property voraus. | Nichtleeren Versatz jeder Zeitwert-Art erlauben. | `TestZeitImportUngueltigerPortwert`: `Legacy` und die Property am unbekannten Typ erreichen die Veröffentlichung. |
| D15: Nullwert hat keinen Versatz. | Nichtleeren Versatz bei `null` zulassen. | `TestZeitImportUngueltigerPortwert`: Nullwert mit `+00:00` wird importiert. |
| D15: Marker hat keinen Versatz. | Nichtleeren Versatz beim Marker zulassen. | `TestZeitImportUngueltigerPortwert`: Marker mit `+00:00` führt zum Import. |
| D15: Die Versatzprüfung gilt am gemeinsamen Import-Port. | Bei Modellversion 4.0 alle Versatzprüfungen auslassen. | `TestZeitImportUngueltigerPortwert`: nichtleerer Versatz am V4-Zeitwert wird angenommen. |
| D15: Das Merkmal stammt aus dem konkreten Entity-Typ. | Am abgeleiteten Typ nur die Properties des Basistyps lesen. | `TestZeitImportUngueltigerPortwert`: `EigeneZeit` der Ableitung mit fehlendem Versatz wird angenommen. |
| D15: Auch Schlüssel-Properties unterliegen der Versatzprüfung. | Die Prüfung bei jedem Schlüssel auslassen. | `TestZeitImportUngueltigerPortwert`: `ZeitKey` ohne Versatz wird angenommen. |
| D15: Markierter Nullwert ohne Versatz ist zulässig. | Den erlaubten Nullwert wie einen konkreten Zeitwert prüfen. | `TestZeitImportUngueltigerPortwert`: gültiges `null` löst ODR-E9001 aus. |
| D15: Markierter Marker ohne Versatz ist zulässig. | Den erlaubten Marker wie einen konkreten Zeitwert prüfen. | `TestZeitImportUngueltigerPortwert`: gültiger Marker löst ODR-E9001 aus. |
| D15: Einzel-Entity wird geprüft. | Bei `ParseEntity` das Ergebnis der Versatzprüfung verwerfen. | `TestZeitImportUngueltigerPortwert`: nach dem Fehler wird ein weiterer Exchange geöffnet. |
| D15: Collection-Entity wird geprüft. | Bei `ParseCollection` das Ergebnis der Versatzprüfung verwerfen. | `TestZeitImportUngueltigerPortwert`: auf eine fehlerhafte Collection folgt ein unerlaubter `ParseEntity`. |
| D15: Interne Vertragsverletzung ist ODR-E9001/500. | Fehler des Codec-Erfolgswerts auf ODR-E6101 abbilden. | `TestZeitImportUngueltigerPortwert`: Klasse, Status und Audit-Code weichen ab. |
| D15: Erster Verstoß beendet die Verarbeitung ohne Veröffentlichung. | Bei einer fehlerhaften Entity die Verarbeitung fortsetzen. | `TestZeitImportUngueltigerPortwert`: Fehler fehlt und der Import publiziert. |
| D15: Die Prüfung geht dem Konflikt derselben Entity voraus. | Versatzprüfung hinter das Zusammenführen der Entity verschieben. | `TestZeitImportUngueltigerPortwertRang`: ODR-E6101 statt ODR-E9001. |
| D15: Der erste Fehler in der Entity-Folge entscheidet. | Die gesamte Collection vor dem Zusammenführen prüfen. | `TestZeitImportUngueltigerPortwertRang`: späterer Versatzverstoß verdrängt einen früheren Typ- oder Wertkonflikt. |
| D15: Der Codec-Fehler entscheidet vor seinem Rückgabewert. | Bei einem Codec-Fehler zuerst den zurückgegebenen Wert prüfen. | `TestZeitImportUngueltigerPortwertCodecFehler`: ODR-E9001 verdrängt Daten- und Kontextfehler. |
| D15: Kanonischer Versatz gilt bytegenau. | Normalisierbare Versatzform im Modell akzeptieren. | `TestZeitImportUngueltigerPortwert`: `-00:00` und fehlende Zone werden angenommen. |
| D15: Auch das lokale Jahr liegt im zulässigen Intervall. | Lokale Jahresprüfung auslassen. | `TestZeitImportUngueltigerPortwert`: Die Randzeiten 0001 mit `-00:01` und 9999 mit `+00:01` werden trotz unzulässigen lokalen Jahres angenommen. |
| D15: Auch bei einem Codec-Fehler schließt der Dienst den Antwortstrom. | Den Strom nur bei fehlerfreiem Codec-Aufruf schließen. | `TestZeitImportUngueltigerPortwertCodecFehler`: ein Close fehlt. |
| D15: Der Versatzfehler erhält den Fehler-Audit. | ODR-E9001 von der Fehlschlagsprotokollierung ausnehmen. | `TestZeitImportUngueltigerPortwert`: trotz ODR-E9001 fehlt der Audit-Eintrag. |
| D15: Ein gültiger konkreter Zeitwert behält den lokalen Payload mit Zone. | Statt der Ortszeit den UTC-Text speichern. | `TestZeitImportUngueltigerPortwert`: die Payload-Strings verlieren die lokale Form und explizite Zone. |

Rohbytes gegengelesen (`AGENTS.md` §3.18): `zeitausgabe_test.go`, `datetime_konfig_test.go`, `wert_vergleich_test.go`, `zeitpayload_import_test.go`, `v2_datetimeoffset_test.go` und diese Planänderung auf Unicode-Escapes, BOM und NBSP. SAP-Literale enthalten jeweils den wörtlichen Backslash vor dem Schrägstrich, die Leerraum-Fixtures Backslash mit t, n und r.

**Nachlauf zum Lint-Sensor** (Implementer, 2026-12-22). Der gemeinsame Aufruf `zusammen.beobachte` erhält das Modell und prüft den Versatz vor dem Zusammenführen. Der Aufrufer bildet jeden Fehler der Beobachtung mit `sonst` ab. Der Vollgate-Lauf auf `c0f5e58a` meldete allein die kognitive Komplexität 21 von `Importer.verarbeite` (gocognit). Der korrigierte Stand ist im vollständigen Importpaket und in `make lint` grün (0 Befunde). Die sieben Kontrollfluss-Gegenproben liefen in demselben begrenzten Docker-Verfahren wie die Fixrunde, je einem Testprozess ohne Detektor, 7 von 7 rot aus den folgenden Gründen.

| Zusage | Mutation | Roter Test |
|---|---|---|
| D15: Jeder Codec-Erfolgswert wird geprüft. | Die Versatzprüfung in `beobachte` entfernen. | `TestZeitImportUngueltigerPortwert`: in beiden Spuren fehlt ODR-E9001 und ein Import wird veröffentlicht. |
| D15: Die Entity-Spur wird geprüft. | Die Prüfung allein für die Collection-Spur aktivieren. | `TestZeitImportUngueltigerPortwert`: nach ungültiger Einzel-Entity erfolgt ein zusätzlicher Collection-Aufruf. |
| D15: Die Collection-Spur wird geprüft. | Die Prüfung allein für die Entity-Spur aktivieren. | `TestZeitImportUngueltigerPortwert`: nach ungültiger Collection wird ein weiterer Blob geöffnet. |
| D15: Versatzfehler geht dem Konflikt derselben Entity voraus. | Die Prüfung hinter die Typ- und Wertvergleiche in `beobachte` verschieben. | `TestZeitImportUngueltigerPortwertRang`: ODR-E6101 statt ODR-E9001. |
| D15: Der erste Fehler der Entity-Folge entscheidet. | Die ganze Collection vorab prüfen. | `TestZeitImportUngueltigerPortwertRang`: ein späterer Versatzverstoß verdrängt einen früheren Typ- oder Wertkonflikt. |
| D15: Interne Vertragsverletzung ist ODR-E9001/500. | Den Programmfehler aus `beobachte` auf ODR-E6101 abbilden. | `TestZeitImportUngueltigerPortwert`: falscher Code und Status. |
| D15: Der erste Fehler beendet den Import. | Bei einem Fehler von `beobachte` die Verarbeitung fortsetzen. | `TestZeitImportUngueltigerPortwert`: Fehler fehlt, Veröffentlichung erfolgt. |

Rohbytes gegengelesen: `importer.go`, `zusammen.go` und diese Planänderung auf Unicode-Escapes, BOM und NBSP.

**Nachlauf zur Verifikation** (Implementer, 2026-12-22). Der [Verifikationsbericht V-1](../../../reviews/2026-12-22-slice-v2-datetimeoffset-verifikation.md#offene-nachweise) benennt die endliche Klasse der gültigen Ausgabeversätze. `TestZeitSchreibformenAlleVersaetze` führt 2879 von 2879 kanonischen Minutenversätzen × drei Zeitlagen × zwei Ausgabeformen × zwei Schreiberwege (34548 Ausgaben und Rücklesevorgänge). `TestDateTimeFormatDoppelsatzDiensteModi` führt 1080 Zellen, darunter alle fünf Modusklassen und die sechs Dienstpositionen aus der dokumentierten F-4-Prüfgrenze. Beide Fänger laufen in den vorhandenen Testdateien. Die Nullprobe der vollständigen JSON-V2- und Bootstrap-Pakete ist grün, `make lint` meldet 0 Befunde; die vier Gegenproben liefen je einmal in einem getrennten `go test -count=1`-Prozess ohne Detektor unter dem gemeinsamen Rechner-Lock, im netzlosen Docker-Container mit vier CPUs und 4 GiB Speicher ohne zusätzlichen Swap und mit nur lesbaren Quellen. Messender: Implementer, Ein-Minuten-Hostlast aus `/proc/loadavg` vor und nach jedem Prozess, am Beginn der Nullprobe 9,30 und danach 12,40. Alle vier Prozesse waren aus dem angegebenen Grund rot.

| Zusage | Mutation | Roter Test | Hostlast vor → nach |
|---|---|---|---|
| D11 / V-1: Maximaler positiver Versatz bleibt in der SAP-Ausgabe erhalten. | Kompakte Zone `+2359` durch `+2300` ersetzen. | `TestZeitSchreibformenAlleVersaetze`: SAP-Literal mit `+2300` statt `+2359` am UTC-Zeitpunkt vor dem Ursprung. | 12,40 → 12,40 |
| D11 / V-1: Jeder negative Versatz innerhalb des Bereichs bleibt erhalten. | Kompakte Zone `-1234` durch `-1200` ersetzen. | `TestZeitSchreibformenAlleVersaetze`: SAP-Literal mit `-1200` statt `-1234`. | 12,40 → 12,40 |
| D17 / F-4: Dateiverstöße bleiben an allen Dienstpositionen und in jedem Modus erhalten. | Bei gesetztem Einzelschlüssel die Formatprüfung erst ab Index 1 des Dateieintrags auslassen. | `TestDateTimeFormatDoppelsatzDiensteModi`: in jeder der fünf Modusklassen fehlen 63 Formatmeldungen. | 12,40 → 12,21 |
| D17 / F-4: Auch der mittlere Dienst im Modus `mock` behält seinen Dateiverstoß. | Allein bei gesetztem Einzelschlüssel und Index 1 im Modus `mock` die Formatprüfung auslassen. | `TestDateTimeFormatDoppelsatzDiensteModi`: die Formatmeldung am mittleren Dienst einer Dreierliste fehlt. | 12,21 → 12,21 |

Rohbytes gegengelesen (`AGENTS.md` §3.18): `zeitausgabe_test.go`, `datetime_konfig_test.go` und diese Planänderung auf Unicode-Escapes, BOM und NBSP. Das SAP-Literal enthält den wörtlichen Backslash vor dem Schrägstrich.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): der Trigger der [Welle](../welle-odata-v2-iam.md) ist eingetreten (§2 dort: [welle-odata-v2](../done/welle-odata-v2.md) und [`slice-metadata-xml-typen`](../done/slice-metadata-xml-typen.md) in `done/`), W1 und W3 (§6, auch der Verbleib des Versatzes) sind beantwortet, und der Vertrag samt Randformen liegt auf `main`.

**Marke und Schnitt:** Der Planner setzt die Marke vor dem Code nach `SPEC-128` Nr. 1. Die Metrik summiert Einfügungen und Löschungen aus `git diff --numstat` von der Slice-Basis bis zum letzten Slice-Commit für die Pfade in §3, Tests eingeschlossen. Beim Schnitt sind URL-Leser und V2-Adressschreiber gemeinsam zu betrachten, da beide `datetimeoffset` am selben Schlüssel tragen. Die Pfade der neuen Einstellung unter `src/bootstrap` zählen mit.

**Größenmarke** (Planner, 2026-12-16). 19 Zeilen `andere`, keine `nebenläufig`. Referenzdienst und Port-Fakes werden wiederverwendet. Die 450 Zeilen Produktcode verteilen sich auf Zeitform und Konvertierung, Metadaten, Payload, URL und Service-Wahl. Schätzung 1970, Marke 2700 nach `SPEC-128` Nr. 1.

~~~groessenmarke
basis: 33b163a72555f663977a891a6c253bf23a0e902f
pfad: src/adapters/driven/odata/csdlv2
pfad: src/adapters/driven/odata/jsoncodecv2
pfad: src/adapters/driven/odata/urlparserv2
pfad: src/hexagon/model
pfad: src/hexagon/services/baselineimport
pfad: src/hexagon/ports/inbound/import.go
pfad: src/hexagon/services/mock/deuten.go
pfad: src/hexagon/services/mock/schluessel.go
pfad: src/hexagon/services/mock/zustand_schreiben.go
pfad: src/hexagon/services/mock/datetimeoffset_test.go
pfad: src/hexagon/ports/outbound/outboundtest/metadata_codec_v2_aufloesen.go
pfad: src/hexagon/ports/outbound/outboundtest/metadata_codec_v2_funde.go
pfad: src/hexagon/ports/outbound/outboundtest/metadata_codec_v2_modell.go
pfad: src/hexagon/ports/outbound/outboundtest/metadata_codec_funde.go
pfad: src/hexagon/ports/outbound/outboundtest/odata_codec_v2_vertrag.go
pfad: src/hexagon/ports/outbound/outboundtest/odata_codec_v2_zeit.go
pfad: src/bootstrap/konfig.go
pfad: src/bootstrap/konfig_dienste.go
pfad: src/bootstrap/konfig_version.go
pfad: src/bootstrap/version.go
pfad: src/bootstrap/datetime_konfig_test.go
pfad: src/bootstrap/version_wahl_test.go
pfad: tests/integration/v2_referenzdienst_test.go
pfad: tests/integration/v2_rundlauf_test.go
pfad: tests/integration/v2_datetimeoffset_test.go
pfad: tests/e2e/stufe_admin_test.go
pfad: tests/e2e/stufe_v2_datetimeoffset_test.go
produktcode: 450
fakes: 0
schaetzung: 1970
marke: 2700
ueberschreitung: 3800 | Der mitgemessene Pfad src/hexagon/model enthält 1317 Zeilen des geschlossenen Linknachweis-Modell-Slice (getrennte Dateien, siehe Teilungsvereinbarung). Die Messung beträgt 3703 Zeilen.
ueberschreitung: 4200 | Die Versatzvertrag-Prüfung mit Fehler- und Rangraster sowie die erweiterten Vergleichs-, Ausgabe- und Konfigurationsfänger gehören zur Fixrunde. In den Messpfaden liegen weiterhin 1317 fremde Modellzeilen und die Paging-Konfiguration (73 Zeilen beim Merge über die fünf gemeinsamen Bootstrap-Pfade).
ueberschreitung: 4300 | Der Nachlauf zur Verifikation V-1 führt alle kanonischen Minutenversätze am Ausgabeweg sowie das kombinierte Doppelsatz-Raster für Modus und Dienstposition in den vorhandenen Testdateien. Die mitgemessenen Linknachweis- und Paging-Zeilen bleiben in den Messpfaden.
~~~

**Messung:** `git diff --numstat` von der Slice-Basis über alle Messpfade ergibt 4082 Einfügungen und 190 Löschungen, zusammen 4272 Zeilen über 51 Dateien bei Marke 2700. Darin liegen 1317 Zeilen des abgeschlossenen Linknachweis-Modell-Slice (1310 Einfügungen, 7 Löschungen in drei getrennten Modell-Dateien). Der Paging-Merge `f5bffbe9^1..f5bffbe9` brachte über die Messpfade 63 Einfügungen und 10 Löschungen (73 Zeilen in fünf Bootstrap-Dateien). Die Messung zählt die gemeinsamen Paging-Pfade samt den Änderungen des Slice.

**Geteilte Verzeichnisse:** Der Planner verwendet die folgenden Vereinbarungen beim Abgleich der Messpfade. [slice-groessenmarke-blockpfad](../open/slice-groessenmarke-blockpfad.md) liefert die maschinelle Prüfung dieser Einträge nach `SPEC-128` Nr. 11.

```text
teilt: src/adapters/driven/odata/jsoncodecv2 | slice-expand-bausteine | Der Expand-Plan bleibt offen, solange dieser Slice den V2-Codec ändert.
teilt: src/hexagon/model | slice-expand-bausteine | Der Expand-Plan bleibt offen, solange dieser Slice das Modell ändert.
teilt: src/hexagon/model | slice-v2-linknachweis-modell | Getrennte Produktdateien. Der Planner ordnet die Integration und die im Verzeichnisblock mitgemessenen Modellzeilen zu.
teilt: src/adapters/driven/odata/urlparserv2 | slice-v2-paging | Der Folgerahmen ändert parser.go und blaettern.go; DateTimeOffset ändert die Zeitliterale und ihren Filterpfad.
teilt: src/hexagon/model | slice-v2-paging | Getrennte Dateien für Query-Segmente und Zeitwerte; der Planner weist fremde Zeilen in der gemeinsamen Verzeichnismessung aus.
```

**Kollisionen beim Start:** Die beiden abgeschlossenen V2-Slices und der Client-Body-Leser liegen im Basisstand. Die Arbeiten an Metadaten, Zeitwert, JSON und URL sind vom getrennten Konfigurationsschnitt für Paging unabhängig. Die gemeinsamen Bootstrap-Dateien und das Handbuch übernehmen die [verifizierte Paging-Konfiguration](../done/slice-v2-paging-konfiguration.md) als Basis. Der Planner ordnet den Offset-Mock mit F-8 und den Mutationen-Slice vor der Arbeit an deren gemeinsam benutzten Dateien ein.

**Abgleich mit Offset-Paging (Planner, 2026-12-22):** [`slice-v2-paging`](../done/slice-v2-paging.md) bearbeitet den Folgerahmen im URL-Leser und die Mock-Ausführung in getrennten Dateien. Sein Bootstrap-Versionssatz samt Test und das Handbuch folgen nach der DateTimeOffset-Integration. Die Messpfade bleiben in den jeweiligen Blöcken erhalten.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): die Marke ist überschritten, bevor der benannte Teil geschrieben ist.
- `in-progress` → `open` (blockiert): eine Randform ohne Ort, die der Architect nicht im laufenden Slice entscheiden kann.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

DoD vollständig, Review und Verifikation ohne offenes HIGH oder MEDIUM, `make gates` grün, und die Closure-Notiz mit Lerneintrag liegt in §7.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- **W1 und W3 — Ausgang: entfallen.** Entschieden (Architect und Owner, 2026-12-16). Modell und Zeitform stehen in `SPEC-170` Nr. 4 und `SPEC-172` Nr. 9, Konfiguration in `SPEC-110` Nr. 19. Ausgabevorgabe `sap` mit ISO 8601 für Submillisekunden, alternativ `iso8601` je Dienst. Der W3-Vergleich folgt `LH-FA-17` Boundary f und ordnet nach UTC.
- **Handbuch und Katalog — Ausgang: entfallen** (`BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch`): [Zeitwerte mit Versatz](../../../user/benutzerhandbuch.md#zeitwerte-mit-versatz) beschreibt die Ausgabeformen, `%2B` in der Query und den Zustand eines Workspace aus einer Baseline mit übersprungenen Werten. Der Weg zu den Beobachtungen führt über eine neue `import_id` und die Anlage aus der daraus entstandenen Baseline (`SPEC-127` Nr. 5, `SPEC-129` Nr. 4). `SPEC-110` Nr. 2 und 9 führen den neuen Schlüssel und das neue Feld.
- **Einplanung — Ausgang: entfallen** ([Roadmap](../in-progress/roadmap.md)): Vertrag, Startbasis und Größenmarke wurden vor dem Code festgelegt (§4).

- **Unpräfigiertes ISO-Literal im Filter (D7, D8) — Ausgang: entfallen.** Der Architect hat die Randform entschieden. `SPEC-173` Nr. 5 bindet die ASCII-Erkennung und ihre Fehlerfolge. Nach der Längenprüfung liefert ein gültiger ISO-Kandidat mit `T` `LiteralZeitpunkt`, ein ungültiger `literal`. Die bloße Datumsform fällt unter `wert`. Für `in` gilt dieselbe Literalregel nach Nr. 10 c, mit der Grenze beim 1001. Wert und dem Vorrang eines früheren Fehlers nach Nr. 10.
- **Metadaten und Modell (D1) — Ausgang: entfallen.** Das Merkmal wird aus der deklarierten Zeit-Property abgeleitet und bleibt beim Aufbau jedes abgeleiteten Typs erhalten. Die Vertragsproben unterscheiden die Zeittypen im selben Modell und halten die übrigen Typ- und Fundurteile fest.

- **Adress- und Darstellungsschreiber (D2, D10–D12) — Ausgang: entfallen.** Die gezielte unabhängige Verifikation hat V-1 geschlossen (§7); die dokumentierte Prüfgrenze für Bruchformen bleibt bestehen. `SPEC-172` Nr. 6 h beschreibt die Ausgabepräfixe. Die Eingabeformen bleiben in `SPEC-173` Nr. 3. Der Schreiber übernimmt die ISO-Ausgabe als unveränderliche Option. Die Nullwert- und SAP-Ausgabe fallen bei Submillisekunden auf ISO 8601 zurück, vor und nach 1970 sowie bei Nullversatz und beiden Vorzeichen. Der Fänger führt jede kanonische Bruchlänge von null bis zwölf; seine Prüfgrenze sind 25 von 10¹² kanonischen Bruchformen je Epochenseite und drei repräsentativen Versätzen (kein Bruch oder je Länge zwei, der kleinste und größte kanonische Bruch), dazu die vorhandenen Einzelfälle. Der [Verifikationsbefund V-1](../../../reviews/2026-12-22-slice-v2-datetimeoffset-verifikation.md#offene-nachweise) hat die Versatzklasse als Nachweisgrenze benannt. Alle 2879 kanonischen Minutenversätze von -23:59 bis +23:59 einschließlich +00:00 werden in drei Zeitlagen (UTC negativ mit ganzen Millisekunden, Submillisekunden und Ursprung) mit jeder Ausgabeform und beiden Schreiberwegen geprüft (34548 Ausgaben mit Rücklesen). Die übrigen Bruchformen und UTC-Zeitpunkte sind von dieser vollständigen Versatzkreuzung ausgenommen. Die Entscheidung über SAP oder ISO hängt an der Bruchlänge. Die übrigen Ziffernfolgen bleiben zwischen diesen Fällen; eine nur für einzelne Ziffernkombinationen fehlerhafte Darstellung könnte im Betrieb die Genauigkeit ändern.
- **JSON-Zeitwert (D3–D6) — Ausgang: entfallen.** Antwort und Client-Body lesen über denselben Wertleser. Die Unterscheidung zwischen Marker und gewöhnlichem String bleibt vor der Zeitdeutung. Die Zeitform wird über die tatsächlichen Einstiegspunkte geprüft.

- **Import und Zustand (D9, D13–D15) — Ausgang: entfallen.** `SPEC-172` Nr. 9 e bindet die lokale Schreibweise mit Sekunden und expliziter Zone. Nullzone steht als `+00:00`, die Zeitumrechnung verwendet den gespeicherten Versatz. Ein ungültiger Payload ergibt `ODR-E9001` nach `SPEC-196` Nr. 3 d. Der Marker folgt der Rohform nach Nr. 3 b. In der Baseline übersprungene Zeitwerte gelten im daraus angelegten Workspace als unbeobachtet. Der Workspace-Snapshot führt den Payload bytegleich nach `SPEC-129` Nr. 20. Der Import prüft den Versatzvertrag an Codec-Erfolgswerten nach `SPEC-127` Nr. 9. Der gemeinsame Aufruf `zusammen.beobachte` prüft ihn als erste Operation, vor dem Zählen und Zusammenführen der Beobachtung. Entschieden durch den Architect (2026-12-22). Der Fehler `ODR-E9001` stammt aus einer internen Vertragsverletzung nach Nr. 17. Die Randformen und der Rang stehen im folgenden Raster; die Fänger und Mutationsnachweise stehen in §3.

- **Fänger für das V4-Modell (D1) — Ausgang: entfallen.** Die V4-Wiederholungsprobe vergleicht Properties typisiert, einschließlich `Edm.DateTimeOffset` mit Versatzmerkmal im Nullwert.

- **HTTP-Schreibnachweis (`LH-FA-17` f) — Ausgang: eingetreten.** [`slice-v2-mutationen`](../in-progress/slice-v2-mutationen.md) nimmt die verbleibende Abnahme am Binary in §1 und DoD an (T6 in §3 und §6): Insert, PATCH, direktes und getunneltes MERGE, PUT, DELETE mit Zeit-Schlüssel, Rücklesen, Snapshot/Restore und unveränderter Zustand nach abgewiesenen Zeitwerten.

### Randformen des Vertrags

| Operation | Fehlend oder leer | Unbekannt oder ungültig | Grenze und Sonderwert | Abbruch und Wiederholung |
|---|---|---|---|---|
| CSDL: deklarierte und geerbte Property und Schlüssel | `SPEC-171` Nr. 10 a (`Type`) | `SPEC-171` Nr. 5 und 7 (bekannt, fremd, Schlüssel) | `SPEC-171` Nr. 8 (geerbtes Merkmal) | `SPEC-171` Nr. 1 |
| JSON-Antwort: Entity und Collection | `SPEC-172` Nr. 3 und 5 (nicht beobachtet, Pflicht beim Schlüssel) | `SPEC-172` Nr. 9 a und b (`typ` oder `wert`) | `SPEC-172` Nr. 4 und 9 a und b (Jahre, Präzision, Zone, `null`, Marker) | `SPEC-172` Nr. 1 |
| Client-Body: Insert, Replace, Patch | `SPEC-172` Nr. 8 h; `SPEC-180` Nr. 2 (nicht genannt je Art) | `SPEC-172` Nr. 8 f und g und Nr. 9 b | `SPEC-172` Nr. 8 g und Nr. 9 a und b (Grenzen, `null`, Marker als Text) | `SPEC-172` Nr. 8 a, c und i; `SPEC-180` Nr. 1 |
| URL: Schlüssel, Vergleich und Liste | `SPEC-173` Nr. 2, 3, 5 und 10 (Struktur, fehlender Operand) | `SPEC-173` Nr. 3 und 5 (`literal`, `literal_typ`); `SPEC-167` Nr. 3 (Klassen) | `SPEC-173` Nr. 1, 5, 8 und 10 (Länge und Plus); `SPEC-172` Nr. 9 a und c | `SPEC-173` Nr. 1 (Wiederholung, kein `ctx` im Parser) |
| Entity, Collection und Adresse schreiben | `SPEC-172` Nr. 6 und 7 (Property, Schlüssel, leere Collection) | `SPEC-172` Nr. 6 und 9 d (ungültige Übergabe) | `SPEC-172` Nr. 9 c und d (Schlüssel, `null`, SAP, ISO, Submillisekunden) | `SPEC-168` Nr. 1, 8 und 9; `SPEC-172` Nr. 6 |
| Startkonfiguration und zwei V2-Dienste | `SPEC-110` Nr. 19 a und c (Vorgabe) | `SPEC-110` Nr. 19 a, b und d (Form, Version, Doppelsatz) | `SPEC-110` Nr. 19 a und b (Rand-Leerraum, JSON-Typ, fehlende oder ungültige Version); `SPEC-175` Nr. 8 (Dienst) | `SPEC-110` Nr. 11, 12 und 19 d (Fehler vor Anlage); Abbruch gilt am Aufruf ohne `ctx` nicht |
| Direkter `Build` | Leeres Format gilt bei V2 als `sap` und bleibt bei V4 ungesetzt (`SPEC-139` Nr. 2) | V4 umfasst leere Version; fremder Formatwert oder gesetzte V4-Zeitform sind `ErrUngueltig` (`SPEC-139` Nr. 2) | `sap`, `iso8601` bytegleich, Leerraum als Teil eines fremden Werts (`SPEC-139` Nr. 2) | Prüfung vor Ablage und Verdrahtung, Dienstliste des Aufrufers bleibt erhalten (`SPEC-139` Nr. 2) |
| Import: `ParseEntity`-Erfolgswert | `SPEC-127` Nr. 9 a und b (fehlender Versatz am konkreten markierten Wert, nicht genannte Property) | `SPEC-127` Nr. 9 a und b, 17 (unzulässige Art, fremder oder unmarkierter Property-Träger, nichtkanonischer Zeitpunkt oder Versatz) | `SPEC-127` Nr. 9 a und b (`null`, Marker, wirksames Merkmal auch an geerbten Properties und Schlüsseln); `SPEC-172` Nr. 9 a und b (UTC/Lokaljahr, Präzision, Nullversatz) | `SPEC-127` Nr. 2, 4, 5 und 9 (Codec-Fehler, Close, Verarbeitung, Wiederholung) |
| Import: `ParseCollection`-Erfolgswert | `SPEC-127` Nr. 9 a und b (fehlender Versatz am konkreten markierten Wert, nicht genannte Property) | `SPEC-127` Nr. 9 a und b, 17 (unzulässige Art, fremder oder unmarkierter Property-Träger, nichtkanonischer Zeitpunkt oder Versatz) | `SPEC-127` Nr. 9 a und b (`null`, Marker, wirksames Merkmal auch an geerbten Properties und Schlüsseln); `SPEC-172` Nr. 9 a und b (UTC/Lokaljahr, Präzision, Nullversatz) | `SPEC-127` Nr. 2, 4, 5, 9 und 10 (Codec-Fehler, Close, Reihenfolge der Entities, Wiederholung) |
| Import und Workspace-Payload | `SPEC-127` Nr. 10 c und d; `SPEC-193` Nr. 3 c und d (fehlende Property) | `SPEC-172` Nr. 9 d und e; `SPEC-196` Nr. 3 d (`wert`-Konflikt oder `ODR-E9001` bei defektem Payload) | `SPEC-172` Nr. 9 e (gleicher Zeitpunkt mit anderem Versatz, Altbestand); `SPEC-193` Nr. 3 b bis d (`null`, Marker) | `SPEC-127` Nr. 5, 9 und 15; `SPEC-129` Nr. 16 und 20; `SPEC-192` Nr. 2 und 3 |
| Filter und Sortierung | `SPEC-166` Nr. 5 und 6 (unbekannt, `null`); `SPEC-196` Nr. 4 e (unbeobachtet) | `SPEC-166` Nr. 7; `SPEC-167` Nr. 3 und 7 | `SPEC-166` Nr. 2, 3 und 6; `SPEC-172` Nr. 9 c (Zeitpunktgleichheit, Versatz bleibt) | `SPEC-166` Nr. 8; `SPEC-196` Nr. 1 für den Dienst |

| Fehlerpaar der Zeit-Property oder ihrer Nachbarn | Entscheidung | Fänger |
|---|---|---|
| `typ` oder `wert` an `Zeit` × `typ` oder `wert` an `Weitere` | Erstes fehlerhaftes Mitglied im Dokument (`SPEC-172` Nr. 2 c und 8 i) | `TestZeitwertFehler`, beide Mitgliedsreihenfolgen |
| `null` an pflichtiger `Zeit` × `typ` oder `wert` an `Weitere` | Erstes fehlerhaftes Mitglied im Dokument (ebenda) | `TestZeitwertFehler`, beide Mitgliedsreihenfolgen |
| Marker vor der Zeitdeutung | Rohmarker der Antwort wird redigiert, der Client-Body und ein String mit Escape laufen als Datenwert (`SPEC-172` Nr. 4, 8 g und 9 b) | `TestZeitwertFehler`, je Antwort- und Eingabeform |
| 513-Byte-ISO-Token × ungültige Zeitform | Länge ergibt `zu_lang`, bei 512 Bytes entscheidet die Form (`SPEC-173` Nr. 3 und 5) | `TestZeitliteralFehler` je Literalschreibweise, Filterstelle und Schlüsselposition |
| Ungültige ISO-Form × nicht unterstützter Ausdruck im selben Filter | Der erste Verstoß im Ausdruck entscheidet (`SPEC-173` Nr. 5) | `TestZeitliteralRang` beide Reihenfolgen |
| Ungültige ISO-Form × nicht unterstützte Query-Option | `literal` geht `option` vor (`SPEC-173` Nr. 5 und 6) | `TestZeitliteralRang` beide Reihenfolgen |
| Ungültige ISO-Form × 1001. Listenplatz | Frühere Formfehler bleiben `literal`, ein ISO-Lauf an Wertplatz 1001 ist `zu_viele` (`SPEC-173` Nr. 10 d und f) | `TestZeitliteralRang` für geklammerte und offene Liste |
| Fehlerhafter Codec-Erfolgswert der aktuellen Entity × Typ- oder Wertkonflikt derselben Entity | Versatzprüfung vor beiden Konflikten (`SPEC-127` Nr. 9) | `TestZeitImportUngueltigerPortwertRang`, beide Arten und Reihenfolgen der Property-Einträge |
| Typ- oder Wertkonflikt einer früheren Entity × fehlerhafter Codec-Erfolgswert einer späteren Entity | Der erste Fehler in der Verarbeitungsfolge entscheidet (`SPEC-127` Nr. 9, 10 h); in umgekehrter Folge der Versatzfehler | `TestZeitImportUngueltigerPortwertRang`, beide Arten und Reihenfolgen, innerhalb derselben Collection und über Exchange-Grenzen |
| Fehlerhafter Codec-Erfolgswert × Fehler des Codec-Aufrufs | Codec-Fehler nach `SPEC-127` Nr. 9 und Kontextfehler nach Nr. 2 gehen der Erfolgsprüfung voraus | `TestZeitImportUngueltigerPortwertCodecFehler`, je `ParseEntity` und `ParseCollection`, mit Daten-, Programm-, Strom- und Kontextfehler; `Close` genau einmal |
| Konfigurationsform × wirksame Version | Fremde Schreibform entscheidet am Formatschlüssel. Gültige gesetzte Formate an V4 sind `nur für Version 2.0` (`SPEC-110` Nr. 19 b) | `TestDateTimeFormatLesen` |
| Falscher JSON-Typ × ungültige oder falsch typisierte Version | Der JSON-Typ meldet allein den Typgrund am betroffenen Feld. Eine ungültige Version löst keinen Versionsgrund am gültigen Format aus (`SPEC-110` Nr. 9, 18 b und 19 b) | `TestDateTimeFormatFeld`, `TestDateTimeFormatRang` |
| Wiederholtes Feld × Form- und Typverletzung | Der letzte Wert des Feldes bestimmt den wirksamen Wert und seine Verstöße (`SPEC-110` Nr. 9 und 19 a) | `TestDateTimeFormatFeld` |
| Einzelvariable × `SERVICES_FILE` | Doppelkonfiguration ist der einzige Grund am Einzelschlüssel, das Feld der Datei behält seine eigenen Verstöße (`SPEC-110` Nr. 9 und 19 a) | `TestDateTimeFormatRang`, `TestDateTimeFormatDoppelsatzDiensteModi` |
| `record` × Version × Format | Formatprüfung und Versionsrang nach `SPEC-110` Nr. 8, 17 b und 19 | `TestDateTimeFormatModi` |
| `replay` × Version × Format | Formatprüfung und Versionsrang nach `SPEC-110` Nr. 8, 17 b und 19 | `TestDateTimeFormatModi` |
| `mock` × Version × Format | Formatprüfung und Versionsrang nach `SPEC-110` Nr. 8, 17 b und 19 | `TestDateTimeFormatModi` |
| `hybrid` × Version × Format | Formatprüfung und Versionsrang, zusätzlich ein Modusfehler bei V2 (`SPEC-110` Nr. 8, 17 b und 19) | `TestDateTimeFormatModi` |
| Fremder Modus × Version × Format | Modusfehler und Prüfung beider Werte, die V2-Prüfung für `hybrid` entfällt (`SPEC-110` Nr. 8, 17 b und 19) | `TestDateTimeFormatModi` |
| Wirksame Version × typisierter Build-Wert je Modus | Bytegleiches Format wird vor Ablage und Verdrahtung geprüft (`SPEC-139` Nr. 2) | `TestDateTimeFormatBuild`, `TestDateTimeFormatBuildDienste` |

**Klasse der Versatzprüfung (D15).** `TestZeitImportUngueltigerPortwert` führt die Aufrufstellen `ParseEntity` und `ParseCollection`, Properties des konkreten Entity-Typs einschließlich direkt deklarierter und geerbter Properties sowie Schlüssel-Properties, die Art des Wertes, das Property-Merkmal und den Inhalt des Versatzes. Für markierte konkrete Werte führt er den fehlenden Versatz, die kanonischen positiven und negativen Randzonen einschließlich `+00:00`, nichtkanonische Form und Bereichsüberschreitungen, ungültigen oder nichtkanonischen UTC-Text und beide Grenzen des lokalen Jahres. Bei markierter Property führt er jede andere konkrete Wertart mit leerem und nichtleerem Versatz. Bei unmarkierter oder nicht aufgelöster Property führt er die unzulässigen nichtleeren Versatzangaben, dazu Nullwert, Marker und jede fremde Wertart mit Versatz. Gültige markierte Zeitwerte, Legacy-Werte, `null`, Marker und die nicht genannte Property belegen die erlaubten Fälle. Die Prüfung umfasst weder das erneute Ableiten des Schlüsselliterals noch die allgemeine Prüfung der kanonischen Texte anderer Property-Werte. Die Aufzeichnung eines fehlenden Schlüssels und einer unzulässigen `null`- oder Marker-Form urteilt der Codec nach `SPEC-126` Nr. 10 und 11. Die Fänger unterscheiden die Fehlerklasse `ODR-E9001`/500 mit `model.ErrUngueltig` von Daten- und Konfliktfehlern und zählen `Close`, weitere Codec-Aufrufe, Uhr, Kennung, Blob-Schreiber, `Publish`, `SetMetadata` und den Fehler-Audit auf den Fehlerwegen nach `SPEC-127` Nr. 2, 4, 9 und 17. Der neue Import nach Ablehnung folgt Nr. 5. Das Raster umfasst 13 Property-Orte in V2 und V4 × 77 Werteformen × zwei Codec-Wege (2002 Fälle), dazu 24 Fälle der Konfliktrangfolge und 20 Fälle der Codec-Fehler und Wiederholung. Die Port-Fixtures dürfen an einem nicht aufgelösten Namen oder an einem fehlenden Schlüssel einen ansonsten unzulässigen Erfolgswert liefern, damit die Probe die Versatzprüfung selbst auflöst. Die allgemeine Schlüssel-, Typ- und Datenprüfung ist die Zusage des Codecs. Die Fänger unterscheiden eine intern wirkungslose Coverage-Rechnung vor dem Fehler oder eine Versatzprüfung noch im Stromabschluss nicht, soweit die beobachtbare Folge aus `Open`, `Close`, Fehler, weiteren Port-Aufrufen und Audit gleich bleibt. Die beiden reinen Rechenschritte haben keine eigenständige Wirkung im Betrieb.

**Prüfgrenze für die Dienstpositionen (D17).** Die Build- und Doppelsatz-Proben führen je 6 von unbegrenzt vielen Paaren aus Dienstzahl und Position. Listen mit einem bis drei Diensten belegen Einzelposition, Anfang, Mitte, Ende und wiederholte Prüfungen desselben Schleifenrumpfs. Eine erst bei längeren Listen einsetzende positionsabhängige Abweichung wäre außerhalb dieses Rasters im Betrieb sichtbar.

**Vergleichs- und Konfigurationsklassen (D9, D17).** D9 prüft am Modell alle geordneten Paare von sechs Versatzrepräsentanten (leer, Nullversatz und je zwei verschiedene positive und negative Angaben) mit drei UTC-Zeitpunkten, die sich in der letzten Bruchziffer unterscheiden. Der HTTP-Fänger führt zwei Zeitpunkte mit entgegengesetztem Versatz, dieselben Zeitpunkte mit vertauschten Angaben und den dritten Zeitpunkt für die Ordnungsgrenzen. Auf diese Ausdrücke entfallen 48 Filterabfragen und vier Sortierabfragen. D17 prüft die Formen der Dateiversion im Doppelsatz-Fall einschließlich Fehlens, `null`, Leertext, Leerraum, V2, V4, fremder Schreibweise und der vier fremden JSON-Formen. Die Zusatzprobe zu F-4 des [Verifikationsberichts](../../../reviews/2026-12-22-slice-v2-datetimeoffset-verifikation.md#gegenproben-an-den-review-klassen-und-den-dod-zusagen) wird durch `TestDateTimeFormatDoppelsatzDiensteModi` im Repo getragen. Das Doppelsatz-Raster führt alle fünf Modusklassen und die sechs Positionen in Listen mit einem bis drei Diensten (1080 Fälle). Es kreuzt wirksames V4 explizit und ungesetzt sowie eine ungültige Version mit `sap`, `iso8601`, einem fremden Text und einem Wert falschen JSON-Typs, je mit gesetztem Einzelwert `sap`, `iso8601` oder fremdem Text. Die übrigen Rohformen der Versions- und Formatfelder führt `TestDateTimeFormatRang` am einzelnen Dienst im Modus replay. Eine nur für eine dieser weiteren Rohformen und zugleich eine andere Position oder einen anderen Modus auftretende Abweichung könnte eine Fehlerzeile der Datei im Betrieb entfallen lassen. Die Prüfgrenze für längere Listen steht oben.

**Rangfolgen für den Plan.** D5, D8, D15 und D17 binden die Paarprüfung je Einstiegspunkt. Für JSON entscheidet die Rangfolge aus `SPEC-172` Nr. 1 bzw. Nr. 8 i. Für die URL gilt `SPEC-173` Nr. 1, 3, 5 und 10. Für die Konfiguration gilt `SPEC-110` Nr. 18 b und 19. Die Konfigurationsproben prüfen die Meldungszeilen in der festgelegten Reihenfolge und die Abwesenheit des Datenverzeichnisses bei jedem Konfigurationsverstoß.

**Prüfung gegen [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) und Entscheidung vom 2026-12-16.** (a) `VersatzErhalten` und `Versatz` sind Eigenschaften von Zeitwerten. (b) Der V4-Leser setzt beide Angaben im Nullwert. Der V4-Schreiber gibt seinen UTC-Zeitpunkt wie bisher aus. (c) Vergleich, Schlüsselidentität und Payload gehören zum gemeinsamen Kern. (d) Der Vertrag führt die Gänge über Metadaten, Properties, Schlüssel, Import, Mock-Lesen und Workspace-Schreiben. Der Fänger prüft zudem das Wiederherstellen aus dem Snapshot. Das V2-Muss aus `LH-FA-17` erfordert die Erweiterung nach diesen Bedingungen.

**Abnahmefälle** (`LH-FA-17` f):

Der Aufnahme- und Lesepfad läuft in `TestE2EAdmin/V2_DateTimeOffset` am Binary. Die beiden Formate führen jeweils denselben Upstream über Record, Import und Replay und unterscheiden sich bei der Ausgabe des Mock. Die Fälle mit schreibenden HTTP-Anfragen übernimmt [`slice-v2-mutationen`](../in-progress/slice-v2-mutationen.md) in §1, DoD und T6. Dieser Slice belegt den Client-Body-Leser und den Workspace-Payload über ihre jeweiligen Einstiegspunkte. Die vollständige Abnahme am Binary folgt dem Kriterium M8 aus der [Roadmap](../in-progress/roadmap.md).

- **Happy Path:** Der V2-Referenzdienst liefert einen Zeitpunkt mit `+02:00`. Aufnahme, Import und Mock-Lesen ergeben denselben Zeitpunkt und Versatz. Beim Schreiben im Mock wird ein zweiter Versatz eingetragen und über Lesen, Snapshot und Restore beibehalten.
- **Boundary:** Zwei Entities tragen denselben UTC-Zeitpunkt mit unterschiedlichem Versatz, eine dritte einen anderen Zeitpunkt. Filter und Sortierung prüfen Gleichheit und Ordnung. Nach dem Filtern und Sortieren behält jede Entity ihren Versatz. Beide URL-Literalformen und der Aufruf über die vom Mock gelieferte Adresse führen zum erwarteten Ergebnis.
- **Negative:** Ein ungültiger Zeitwert oder Versatz ergibt bei URL und Client-Body je einen expliziten Fehler. Ein Lesezugriff nach dem abgewiesenen Schreiben weist denselben Zustand nach. Die JSON-Formen und der Ausgabepfad für `Edm.DateTime` sowie die vorhandenen V4-Fälle dienen als Vergleichsfälle.

## 7. Closure-Notiz

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Das Beobachtungs-Register (vorhandene `BEO-<KUERZEL>/<slug>` **zitieren** statt neu
formulieren — sonst zählt das Register zwei Namen getrennt) ·
`grundlagen-traceability.md` §Herkunfts-Anker für Steering-Loop-Regeln (das
Feld `liegt in` steht **nur**, wenn mit diesem Slice wirklich etwas verkörpert
wurde; Feld und Zielort auf **einer** Zeile, Sektionsangabe innerhalb der
Backticks). Ging der Gegenstand an einen anderen Slice oder entfiel er, trägt
diese Sektion die Zeile `Gegenstand:` mit Kennung oder Grund und jedes Risiko
aus §6 seinen Ausgang; die Liefer-Punkte der DoD bleiben leer
(`modul-05-planning-harness.md` §Ein Slice, dessen Gegenstand ein anderer
übernimmt).

**Closure** (Planner, 2026-12-22, `483564a5`). V2-Zeitwerte behalten Zeitpunkt und Versatz in Aufzeichnung, Import, Mock-Lesen und Workspace-Payload. Schlüssel, Vergleich und Sortierung folgen UTC. Metadaten, JSON-Leser und -Schreiber, URL-Literale, Zeitformat je Dienst und Handbuch sind geliefert. `TestE2EAdmin/V2_DateTimeOffset` belegt Aufnahme, Import und Mock-Lesen am Binary in beiden Ausgabeformen. Der verbleibende Nachweis der HTTP-Schreibwege geht an `slice-v2-mutationen` (§6).

**Prüfrunden.** Review `2026-12-22-slice-v2-datetimeoffset` (F-1 bis F-4), Vertragsschärfung `b92b8dc6` und Fixes `30babcbb`, `50a9dcd4`, `483564a5`. Die Verifikation `2026-12-22-slice-v2-datetimeoffset-verifikation` bestätigte die Fixes und prüfte V-1 und F-4 gezielt auf `483564a5` nach (PASS, kein HIGH oder MEDIUM offen). Zwei getrennte Nullprozesse waren grün, vier unabhängige Mutationsprozesse ohne Detektor je einmal kausal rot: D11 Ausgabezone +2359 zu +2300 und neue Innenzone +1234 zu +1200 (`TestZeitSchreibformenAlleVersaetze`); D17 bei Doppelsatz spätere Datei-Position und neu ausschließlich Modus `anderer`, Index 2, Format `iso8601` (`TestDateTimeFormatDoppelsatzDiensteModi`). Messender: Verifier, 11:15:28–11:16:17, vier CPUs/4 GiB. Ein-Minuten-Hostlast Nullprozesse 21,83 → 23,38 und 23,38 → 23,60; Mutationen 23,60 → 23,60 (zweimal), 23,60 → 22,59, 22,59 → 22,59. Log SHA-256 `02323216a7daf0cc1564d6112139c52a0193bfc72ee20546977f28042870e25f`. Die Prüfgrenzen zu Bruchziffern, Rohformen, längeren Dienstlisten und Port-Rechenschritten bleiben als akzeptierte Negative mit Betriebsfolge in §6 beschrieben.

**Gates und Größe.** Der Vollgate-Lauf auf `c0f5e58a` meldete `gocognit` für `Importer.verarbeite` (21 > 20); Bündelung der Versatzprüfung in `zusammen.beobachte` mit sieben kausal roten Kontrollfluss-Gegenproben (§3). Vollgates auf `50a9dcd4` und `483564a5` grün, letzter Stand 11:12 Uhr, Gate-Stempel `69af0e030c602e9039e795c546531ff2774294f1c6914d2e73e48709d2a3ee68`. Die Gate-Messpunkt-Zeilen und der von Hand gemessene Produktcode (Differenz gegen `b693a206` in `src`, ohne Tests und `outboundtest`):

~~~text
Handoff-Versuch (c0f5e58a, Lint rot):
Messpunkt slice-v2-datetimeoffset.md: zeilen=19 nebenlaeufig=0 fakes=0 produktcode=450 schaetzung=1970 marke=2700 messung=4167
Produktcode von Hand: 594
Handoff (50a9dcd4):
Messpunkt slice-v2-datetimeoffset.md: zeilen=19 nebenlaeufig=0 fakes=0 produktcode=450 schaetzung=1970 marke=2700 messung=4175
Produktcode von Hand: 602
Ende (483564a5):
Messpunkt slice-v2-datetimeoffset.md: zeilen=19 nebenlaeufig=0 fakes=0 produktcode=450 schaetzung=1970 marke=2700 messung=4272
Produktcode von Hand: 602
~~~

Auslastung nach `SPEC-128` Nr. 9: 4272 / 2700 = 1,582. Darin 1317 fremde Modellzeilen und 73 Zeilen der Paging-Konfiguration; rechnerisch bereinigte Sensitivität 2882 Zeilen (§4). Der direkte Diff `b693a206..483564a5` über die 27 Blockpfade ergibt 2908 Zeilen (1,077); bei gemeinsamen Pfaden ist die Diff-Metrik nicht additiv. Meldung an den Architect erteilt. Seine Neurechnung (136 zulässige Endmessungen) ergibt Median Ende/Marke 0,651, 121 gehaltene Marken, 15 darüber, 16 unter 0,45; der Regressionsvorschlag streut stärker (2,61 gegen 2,46). Die Sensitivitätsrechnung mit der bereinigten Messung ergibt dieselben Quantile und Treffer. Empfehlung des Architects: Nr. 1 und 2 unverändert; der Vertragsnachtrag folgt getrennt.

**Lerneintrag.** Beim Zeitpunktvergleich gehören Gleichstand bei verschiedenen Versätzen und beide Operandenpositionen ins Raster; Ausgabezeitlagen, Versatz und Ausgabeweg gemeinsam prüfen. Die endliche Versatzklasse ist generierbar (2879 × 3 × 2 × 2). Bei einem Doppelsatz der Dienstkonfiguration muss die dateieigene Fehlerprüfung in jeder Modusklasse an jeder Dienstposition beobachtet werden. Der Lint-Nachlauf zeigt die Grenze der kognitiven Komplexität am gemeinsamen Importpfad. Die gemeinsame Prüfung vor der Beobachtung trägt beide Codec-Wege und den Rang, ihre Gegenproben bleiben erhalten. Die Größenmessung enthält fremde Zeilen bei gemeinsam gemessenen Pfaden; die Zuordnung steht in §4.

**Beobachtungs-Register.** Belege zu `BEO-REPO/zustand-des-arguments-als-dimension` (F-1), `BEO-REPO/suite-ohne-generator-fuer-klassen-der-spezifikation` (F-2 und V-1), `BEO-REPO/randform-erst-im-review-entschieden` (F-3), `BEO-REPO/menge-ohne-ihre-positionen` (F-4) und `BEO-REPO/bedingter-blockpfad-zaehlt-fremde-zeilen` (§4). Der konkrete Lint-Befund ist in §3 und oben belegt.

**Paarungen.** Der Empfänger `slice-v2-mutationen` nimmt die Sendung mit §1/DoD und T6 an. Die Registerbelege gehören zu bestehenden Beobachtungen. Die Risikoausgänge stehen in §6; die nächste Welle-Closure prüft die drei Paarungen.

## 8. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung — dort die **zwei vorgelagerten
Schritte** (sie stehen in jedem Slice-Plan, unabhängig von Modus und
Slice-Typ) und die **vier Pflichtkriterien** (Konventionen-Dichte ·
Phase-Reife · Evidenz-/Diskrepanz-Risiko · Reconciliation-Aufwand), vier und
nicht mehr.

**Der Abschnitt selbst entfällt nie.** Die zwei vorgelagerten Prüfungen laufen
in **jedem** Slice-Plan — sie hängen weder am Modus noch am Slice-Typ. Bedingt
ist allein der Modus-Begründungsblock am Ende; deshalb nennt der Titel beide
Hälften.

**Vorgelagert — Sub-Area-Wahl prüfen:** Berührt ist allein der Default `*` aus der Modus-Deklaration in `harness/conventions.md`; es gibt keine feinere Sub-Area, die zu prüfen wäre.

**Vorgelagert — offene Beobachtungen sichten:** Register am Tag der Anlage gesichtet (2026-12-01); der Planner zieht Treffer und Zähler beim Start nach. `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (7×) für das Kapitel; `BEO-REPO/regel-in-zwei-adaptern-ohne-sensor` (1×) für die Zeitform in V2 und `4.0`; `BEO-REPO/fehlertext-nennt-ort-und-wert-ohne-faenger` (2×) für die Fehlformen der Literale. Kein offener Eintrag verlangt vor diesem Slice einen eigenen Slice.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
