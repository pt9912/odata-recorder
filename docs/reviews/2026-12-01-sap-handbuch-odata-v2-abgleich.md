# SAP-Handbuch OData V2 gegen Bestand und Pläne

**Datum:** 2026-12-01 · **Rolle:** Planner (Abgleich vom Orchestrator geliefert) · **Gegenstand:** Spezifikation und Pläne zu OData V2.

## Kennzeichnung

**Aus Handbuch und Spezifikation gelesen, nicht gemessen.** Kein Befund ist am Binary oder an einer Instanz von SAP geprüft. Das Verhalten des Recorders stammt aus der Spezifikation und, wo genannt, aus dem Code.

- **Quelle:** SAP, „SAP SuccessFactors API Reference Guide: OData V2“, Stand 2611. Eine Angabe des Herstellers, nicht Teil dieses Repos.
- **„Z. n“** ist eine Zeile in einer Textfassung des Handbuchs, die **nicht eingecheckt** ist. Ohne diese Fassung ist die Stelle nur über den Gegenstand wiederzufinden.
- Verbindlich ist allein, was in die Spezifikation übernommen wird (`LH-FA-17.a`). Dieses Dokument entscheidet nichts.
- Der Planner hat die Textfassung nur stichprobenweise nachgelesen; die übrigen Stellen stehen, wie der Abgleich sie nennt.

## 1. Bestand: trifft einen Dienst von SuccessFactors schon heute

| Nr. | Handbuch | Recorder | Geht an |
|---|---|---|---|
| 1 | `$metadata` wird allein als `application/atom+xml` geliefert (Z. 4855) | Die Aufzeichnung legt allein `application/xml` ab; bei jedem anderen Typ wird der Body verworfen und der Austausch ist `failed` (`SPEC-046`, `SPEC-118`; am Code `model/redaktor.go` gelesen). Ohne abgelegtes `$metadata` scheitert der Import (`SPEC-127` Nr. 7 b) | offene Entscheidung 44 |
| 2 | Beispiele schreiben Leerzeichen in `$filter` als `+`; ein echtes `+` als `%2B` (Z. 5782, 37255, 37295, 37550, ab 37712) | Der Leser der Query lässt `+` stehen (`SPEC-162` Nr. 2); die Anfrage wird abgewiesen (400) | offene Entscheidung 45 |
| 3 | `/` steht im Schlüssel unkodiert (Z. 5786) | Der Pfad wird vor der Dekodierung an rohem `/` zerlegt (`SPEC-161` Nr. 1) | offene Entscheidung 46 |
| 4 | Operator `like` (ab Z. 6590) | `like` ist kein bekanntes Wort des Filter-Lesers: 400 statt des Kompatibilitätsfehlers 501 (am Code `urlparserv2/filter.go` gelesen; `in`, `add`, `sub`, `mul`, `div`, `mod` sind 501) | offene Entscheidung 47 |
| 5 | Mit Schlüssel in der URL werden `$filter`, `$top`, `$skip`, `$orderby` ignoriert (ab Z. 6174) | `$filter` an einer einzelnen Entity ist 501 `ODR-E6001` (`SPEC-196` Nr. 1); `$top`, `$skip`, `$orderby` bleiben dort ohne Wirkung | offene Entscheidung 48 |
| 6 | Ohne `$filter` und ohne Schlüssel liefert `User` nur aktive Benutzer (Status `t`, `T`) (ab Z. 28450) | Der Import wertet eine ungefilterte Aufnahme als vollständig (`LH-FA-11`); eine Anfrage nach inaktiven Benutzern erhielte ein scheinbar vollständiges, leeres Ergebnis | offene Entscheidung 49 |
| 7 | Ohne Datumsparameter gilt `asOfDate` gleich heute, auch bei `$expand` und `/$count` (Z. 11403, 37199) | Eine Baseline mit Historie liefert im Mock alle Zeitscheiben, der Dienst nur die heutige; eine einfache Aufzeichnung enthält nur die Scheibe des Aufnahmetags und gilt als vollständig | offene Entscheidung 50 |

## 2. DateTime und DateTimeOffset

- Der Versatz in `/Date(ms±hhmm)/` ist im Handbuch widersprüchlich: „Minuten“ (Z. 6052), ein Beispiel `+0800` (Z. 6099), ein Beispiel `-0480` (Z. 6123).
- In der URL: `datetimeoffset'…Z'` oder ein Versatz wie `+0800` ohne Doppelpunkt (ab Z. 6085); ohne Zone gilt UTC (Z. 6104).
- Werte vom Typ DateTimeOffset werden auch mit `datetime'…'` verglichen (Z. 7698, 7778, 37657).
- Server mit UTC-Umstellung erwarten im Filter das Literal ohne Präfix (Z. 5985); der Mock sieht darin eine Zeichenkette und weist den Vergleich ab.
- `Edm.DateTime` meint die Zeitzone des Servers (Z. 5916), nach der Umstellung UTC (Z. 5964).

## 3. Filter

- Zeichenketten-Funktionen genau `endswith`, `startswith`, `substringof`, `tolower`, `toupper`, `trim` (ab Z. 6670); verschachtelt als `substringof(…,tolower(…)) eq true` (Z. 6696).
- Außerdem Rechenoperatoren, `in` (Liste, höchstens 1000 Werte, ab Z. 6560) und `like`; kein `ISNULL`.
- Pfade im Ausdruck (`manager/userId`, `hr/username`).

## 4. Blättern

- Vorgabe und Maximum einer Seite sind 1000, mit `__next` (ab Z. 7462); `$top` höchstens 1000.
- `customPageSize` ändert die Seitengröße (Z. 7956, 7972); der Mock ignoriert den Namen still.
- Für Integrationen empfiehlt der Hersteller `paging=cursor` oder `paging=snapshot` (ab Z. 7586, ab 14773). Der Plan weist `paging` ab: ein Connector, der der Empfehlung folgt, erreicht `__next` nie.
- `__next` trägt ein undurchsichtiges `$skiptoken`, die übrigen Optionen bleiben (Z. 7613, 38358); `snapshot` nicht mit `$top` und `$skip`; `cursor` ohne `$orderby`; Kopfzeile `X-SF-Paging`.

## 5. Effective Dating

- `asOfDate` nicht zusammen mit `fromDate` und `toDate`, Form `YYYY-MM-DD`; Beispiele schreiben die Datumsparameter auch mit `$` (Z. 37550, 37556). Der Mock weist einen unbekannten Namen mit `$` ab.
- Das Ergebnis ändern außerdem `recordStatus` (Z. 11581), `versionId` (Z. 11686), `filterParentDate` (Z. 11541, 12203) und `customPageSize`.

## 6. `$expand` und `$select`

- Eine Referenzbedingung (`ReferentialConstraint`) kommt im Handbuch nicht vor (die Metadaten-Abschnitte nennen Rollen und Multiplizität). Der Plan stützt `$expand` allein auf sie.
- Höchstens zehn Ebenen; mehrere Navigationen (`$expand=a,b`) sind üblich (Z. 6787); eine leere 1:1-Navigation ist `null`, eine nicht erweiterte `__deferred` (Z. 7213, 7291); erweiterte Benutzer nur mit Status `t`, `T`.
- Üblich ist `$select` mit Navigationspfad zum `$expand` (ab Z. 7225). Der Leser weist `/` in `$select` ab (`SPEC-173` Nr. 4); kein Plan ändert das.

## 7. Fehler und Kopfzeilen

- Fehlerobjekt mit `error.code` des Herstellers (`COE…`), `message.lang` `en-US` und `DataServiceVersion` `1.0` (ab Z. 9015). Der Vertrag sieht `lang` `de`, den Code des Recorders und `2.0` vor (`SPEC-172` Nr. 6 e und g).
- Genannte Statuscodes: 200, 201, 400, 401, 403, 404, 412, 429 (mit `Retry-After`), 451, 454, 500, 502, 503, 504.
- Kopfzeilen `x-correlation-id`, `SFODataServerTimeZone`, `Company-Id`, `X-SF-…` (ab Z. 5638).

## 8. Schreiben

- `MERGE` 200, `PUT` 204 (bei einem Ersetzen in MDF 200, Z. 13344), `DELETE` 200.
- Upsert je Satz `INSERTED` mit 201, `UPDATED` mit 204, `UPSERTED` mit 200; der Schlüssel auch zusammengesetzt in Pfadform (ab Z. 38440).
- Teilfehler widersprüchlich (Z. 8254 gegen 8899); Zeitscheiben eines Schlüssels scheitern gemeinsam.
- Der Wert `&&NO_OVERWRITE&&` lässt ein Feld unverändert (ab Z. 38418); kein Plan nennt ihn.
- Parameter `processInactiveEmployees`, `replaceMatrixManager`, `workflowConfirmed`, `suppressUpdateOfIdenticalData`; für `POST`, `MERGE` und `PUT` nennt sie kein Plan, ein Name ohne `$` bleibt dort ohne Wirkung. `purgeType=record`.
- Ein Benutzer ist nicht hart löschbar, nur inaktiv zu setzen (Z. 26260). Sonderregeln zu `$links` (ab Z. 9179). Grenzen: Upsert 1000 Sätze, `$batch` 180.

## 9. In den Plänen nicht geführt

1. Benutzerstatus (oben, 1 Nr. 6).
2. Pfade in `$filter`.
3. `$select` mit Navigationspfad zu `$expand`.
4. Import: eine Aufnahme mit `paging`, `customPageSize`, `fromDate` oder `asOfDate` beginnt keine Kette, eine mit `$inlinecount` wird übersprungen; so entsteht keine Vollständigkeit. Das Handbuch braucht ein Rezept für die Aufnahme.
5. Die Liste abzuweisender Parameter ist zu kurz (Abschnitt 5).
6. Metadaten-Varianten (`/User/$metadata`, `?sap-language`).
7. Navigations- und Property-Pfade als Ressource.
8. Delta über `lastModifiedDateTime` ist im Mock nicht nachbildbar; das gehört ins Handbuch.
9. Drosselung und Wiederholung (429) sind nur über Replay prüfbar.

## 10. Im Handbuch offen

Referenzbedingungen, `EntityContainer` und `Content-Type` eines echten `$metadata`; Form von `__next` ohne `paging`; Einheit des Zeitzonenversatzes; Vergleichsregeln (Groß- und Kleinschreibung, `null`, Standardreihenfolge); unbekannte Parameter; Standardformat; Status einer Upsert-Antwort als Ganzes; Schreibweisen von `x-http-method`; CSRF-Token.

## 11. Wohin die Befunde gingen

| Befund | Adresse |
|---|---|
| Abschnitt 1 | [offene Entscheidungen](../plan/planning/README.md#frühere-liste-offener-entscheidungen) 44 bis 50 |
| Abschnitte 2 bis 6, 9 | [welle-odata-v2-iam](../plan/planning/welle-odata-v2-iam.md) §5, Fragen W2 bis W9, je mit Slice |
| Abschnitt 7 | `slice-v2-fehlerobjekt` §6 |
| Abschnitt 8 | [welle-odata-v2-schreiben](../plan/planning/welle-odata-v2-schreiben.md) §5, Fragen S4, S11, S12, je mit Slice |
| 9.6 bis 9.9, Abschnitt 10 | allein hier; bei der Eröffnung der Slices und bei der Closure der Wellen zu lesen |
