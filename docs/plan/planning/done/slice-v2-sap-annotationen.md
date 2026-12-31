# Slice slice-v2-sap-annotationen: `$metadata` als Atom mit `sap:`-Annotationen, Teilmenge und `Entity('<Name>')`

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese Datei liegt (`open/`, `next/`, `in-progress/`, `done/`); er wechselt nur durch `git mv`, siehe Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.

**Welle:** `welle-odata-v2-hybrid-funktionen` (geplant, Roadmap *Nächste Wellen*); darf als Ausnahme je Slice vor dem Trigger der Welle starten und steht im Bedarf an Schritt 5.

**Bezug:** [LH-FA-17](../../../../spec/lastenheft.md#lh-fa-17--weitere-odata-versionen-kann) Zusage c, `LH-FA-06`, `LH-QA-05`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-171` Nr. 4, 7, 8 und 11 (Annotationen und Schlüssel) · `SPEC-170` Nr. 2 und 4 · `SPEC-175` Nr. 3, 4 und 7 (Fähigkeit, Import und Kopf) · `SPEC-195` Nr. 1, 3, 9 und 10 (Ressourcenwahl, Metadaten) · `SPEC-198` Nr. 4 bis 5 (Voll- und Teilantwort, Schlüssel und HEAD) · `SPEC-160` Nr. 2 und 4 und `SPEC-173` Nr. 2, 4 und 13 (Pfad und Format) · `SPEC-172` Nr. 6 (JSON-Hülle) · `LH-FA-17.a`.

**Verantwortlich:** pt9912 (Zweig slice-v2-sap-annotationen)

**Autor:** pt9912 (Architect-Lauf, Bedarf von open-iam). **Datum:** 2026-12-03.

---

## 1. Ziel und Abgrenzung

**Ziel:** Der V2-Satz verbindet Metadatenprojektion und Geschäftsschlüssel mit der Schreibfähigkeit des Dienstes. Die Auswahl des Dokuments liegt beim Metadatenabruf. Der Mock prüft den vollständigen Codec-Satz je Dienst. Der XML-Rundlauf prüft den Medientyp je Version. Die Quelltextprüfung erfasst das neue Öffnen sowie beide SAP-Zusatzports. Der V2-Mock verbindet die SAP-Abrufe mit dem gemeinsamen Lesepfad der Zeitscheiben. Das Handbuch nennt die Rolle der Annotationen im Client und die drei Abrufwege. Der Dienst wählt den Typ über die gemeinsame Bereitstellung der Ports. Der Mock liefert `$metadata` eines V2-Dienstes als `application/atom+xml` mit jeder `sap:`-Annotation unverändert, auch für eine Teilmenge der Entitäten (`GET /<E1>,<E2>/$metadata`), und `GET /Entity('<Name>')?$format=JSON` mit den Geschäftsschlüsseln der Entität. Für die deklarierten Schlüsselnamen `key1` und `key2` ist die Antwort exakt `{"d":{"businessKeys":["key1","key2"]}}` in der Reihenfolge von `Key/PropertyRef`.

**Bedarf** (Stand [open-iam, SPEC-505 Nr. 4](https://github.com/pt9912/open-iam/blob/7075c365ed1094e8197c089ca92b600cd272529e/spec/specification.md#L22707-L22709) und [SPEC-507 Nr. 6](https://github.com/pt9912/open-iam/blob/7075c365ed1094e8197c089ca92b600cd272529e/spec/specification.md#L22796-L22802)): SPEC-505 Nr. 4 („`GET /odata/v2/<E1>,<E2>,…/$metadata` (allein `application/atom+xml`) mit den Annotationen `sap:required`, `sap:updatable` und `sap:upsertable` und je Entität `GET /odata/v2/Entity('<Name>')?$format=JSON` für die Geschäftsschlüssel“), SPEC-507 Nr. 6 (Prüfung gegen die Metadaten vor dem Schreiben), SF-E2E-009.

**Entscheidungen des Architect** (H3 entschieden, der Bedarf trägt es): Der Mock **setzt `sap:`-Annotationen nicht durch**: der Connector prüft `sap:updatable`, `sap:upsertable` und `sap:required` selbst vor dem ersten Schreiben (SPEC-507 Nr. 6, „Kein schreibender Aufruf“), der Satz der Version 2 bleibt nach `SPEC-195` Nr. 7 und `SPEC-192` Nr. 3 nur lesend; das Handbuch nennt es (`LH-FA-17` Negative c: die Spezifikation führt die Annotationen als nicht durchgesetzt). Das gespeicherte Dokument bleibt byte-gleich (`SPEC-106` Nr. 5); die Antwort trägt `Content-Type: application/atom+xml` an Diensten der Version `2.0`, `application/xml` an Version `4.0` bleibt. Teilmenge: die Namen im Pfad vor `$metadata` wählen Entitätstypen samt ihrer Sets; das Dokument bleibt gültiges EDMX mit allein diesen und den von ihnen referenzierten Typen; unbekannter Name ist ein V2-Fehlerobjekt `404`. `Entity('<Name>')` liest die wirksamen EDMX-Schlüsselnamen des Entity-Typs in Deklarationsreihenfolge aus `EntityType.Keys` und schreibt sie als JSON-Array in `d.businessKeys` (§6).

Die URL-Auswahl trägt die einmal dekodierte Typenliste im Feld `Ressource.EntitySet`. Bei der Projektion umfasst die Auswahl die benötigten Deklarationen bis zum Referenzabschluss einschließlich ihrer originalen SAP-Attribute. Ein unbekannter oder mehrdeutiger Typ führt zum Fehler des Zusatzports (§6).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Durchsetzung von `sap:`-Annotationen — Bedarf nein (oben); bleibt Negative c.
- Atom/XML als Format von Entitäten — nicht zugesagt (`LH-FA-17` Out-of-Scope), allein das Metadaten-Dokument.
- Import von Atom-Metadaten — geliefert ([`slice-metadata-xml-typen`](../done/slice-metadata-xml-typen.md)).
- `$metadata` anderer Version — unverändert.

## 2. Definition of Done

- [x] `Content-Type`, Teilmenge und `Entity('<Name>')` am Binary belegt; ein Typ ohne `sap:`-Annotation bleibt ohne hinzugefügte Annotation (Boundary c).
- [x] Handbuch (Kapitel zu V2: nicht durchgesetzte Annotationen) und Kataloge.
- [x] `make gates` grün; Review, Closure-Notiz, Register, Ausgänge in §6.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/hexagon/services/mock`, ausgehende Ports und Composition Root | update | Metadatenpfad, Version über Fähigkeit im Satz, Portfolge und Fehler, synthetische Antwort |
| `src/adapters/driven/odata` und `src/hexagon/model/url_ast.go` | update | V2-Pfad und Formatmerkmal, EDMX-Teilmenge, JSON-Schlüsselliste |
| `tests/integration/v2_referenzdienst_test.go`, `tests/e2e/stufe_v2_sap_annotationen_test.go`, Handbuch und Kataloge | update/add | Echte V2-Antworten am Dienst und am Binary, Kopf, Teilmenge und Geschäftsschlüssel |

**Zusage · Fänger** (`AGENTS.md` §3.15). Die Mutation pro Zeile ist eine Probe auf die ganze jeweilige Klasse. §6 nennt Randformen und Vorrangfälle.

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| A1 | Vollständiges EDMX bytegleich, `sap:`-Attribute an allen Stellen (`SPEC-171` Nr. 11) | `TestV2SAPAuswahl` vergleicht den vollständigen Body, `TestSAPAttribute` prüft Navigation, Erweiterung und zweiten Namensraum in der Projektion | Vollantwort gekürzt | andere |
| A2 | Version 2 liefert `application/atom+xml`, Version 4 `application/xml`, jeweils mit Versionskopf (`SPEC-198` Nr. 4) | `TestSAPKopf`: aufgezeichneter Typ × Satz × GET/HEAD und zwei gleichzeitig aktive Versionen | gespeicherter Typ bestimmt den Antwortkopf | nebenläufig |
| A3 | Namen im Pfad nach `SPEC-173` Nr. 13 | `TestSAPTeilpfad`: ein, zwei, doppelte, leere, qualifizierte und kodierte Namen, V4-Kontrolle | zweites Listenelement geht verloren | andere |
| A4 | `Entity('<Name>')` ermittelt den Typ nach `SPEC-171` Nr. 11 a | `TestSAPTyp`: unbekannt, leer, abweichende Schreibweise, Set mit anderem Namen, einfacher und qualifizierter Name | Set statt Typ gesucht | andere |
| A5 | Effektive `Key/PropertyRef` in Deklarationsfolge (`SPEC-171` Nr. 11 a) | `TestSAPTyp` und `TestGeschaeftsschluessel`: einfacher, geerbter und zusammengesetzter Schlüssel, Deklaration entgegen Property- und alphabetischer Reihenfolge | zwei Namen vertauscht | andere |
| A6 | Fehlende Annotation bleibt fehlend (`LH-FA-17` c, Boundary) | `TestSAPAttribute` vergleicht die Projektion einschließlich der Property Ohne, `TestV2SAPAuswahl` das vollständige EDMX | Attribut vom Nachbarn übernommen | andere |
| A7 | Annotationen wirken als Metadaten (`SPEC-171` Nr. 11 c) | `TestV2SAPAuswahl`: Import, Auswahl und Geschäftsschlüssel mit required, updatable und upsertable, sechs erfolgreiche Schreibwege samt MERGE-Tunnel | wegen required den Import abweisen | andere |
| A8 | Teilmenge mit Referenzabschluss (`SPEC-171` Nr. 11 b) | `TestSAPReferenzen`: Basis, Assoziation, SCC, doppelte Zugänge, fremder Typ ohne Bezug, erneutes Lesen | zweite transitiv benötigte Deklaration fehlt | andere |
| A8 F-1 | Basis und Property jedes benötigten komplexen Typs bis zum Referenzabschluss | `TestSAPKomplexeBasen`: zwei Stellen mit jeweils BaseType oder Property, Namespace und Alias, Ziel im selben oder einem weiteren Schema, beide Dokumentfolgen | Basiskante bei komplexem Typ fehlt | andere |
| A9 | Originalattribute auf allen übernommenen Elementen (`SPEC-171` Nr. 11 c) | `TestSAPAttribute`: Namensraum, Präfix, Wert und Rohform je Ebene vor/nach Projektion | Escape im Attribut umkodiert | andere |
| A10 | Geschäftsschlüssel-JSON und Header (`SPEC-198` Nr. 4 b) | `TestGeschaeftsschluessel`, `TestSAPTyp` und `TestV2SAPAuswahl`: unabhängig vorgegebene vollständige JSON-Bytes, Schreibweise von Feld und Hülle, leeres Array und HEAD | Namen als eine Zeichenkette geschrieben | andere |
| A11 | Fehlerfolge und Form (`SPEC-195` Nr. 3, `SPEC-173` Nr. 13) | `TestSAPFormatMerkmal`, `TestSAPTyp` und `TestV2SAPAuswahl`: §6-Formatklassen gegen fehlenden Typ, fremdes Workspace und falsch gebildeten Pfad | unbekannter Typ verdrängt Formatpflicht | andere |
| A12 | Portfolge und Abbruch (`SPEC-195` Nr. 9/10, `SPEC-198` Nr. 4 a bis c) | `TestSAPPorts`: S3, S4, S5 und beide S12-Stellen je Weg und Fehlerklasse, Kontextidentität, initialer Abbruch, abgebrochener Strom, ungültige Portargumente und Satzpaare, einmaliges Schließen, alle Folgeports gezählt | zweites Öffnen, Coverage-Aufruf oder versäumtes Schließen | andere |
| A13 | Reguläres Set `Entity` behält Vorrang, Record/Replay und V4 behalten ihren Weg | `TestSAPGrenze`: echtes Set, Modus und Version je Pfad, unverändert aufgezeichnete Bytes | Geschäftsschlüsselpfad verdrängt echten Lookup | andere |
| A14 | Projektionen halten eigenen Zustand (`SPEC-175` Nr. 3) | `TestSAPParallel`: GET und HEAD, Typen und Schlüssel mit verschiedenen Namen und Reihenfolgen unter Race, Haltepunkt am Strom | Antwort übernimmt fremde Schlüsselnamen | nebenläufig |

~~~groessenmarke
basis: 90a7c221559dd844931b573ddecb35401e426ad4
pfad: src/adapters/driven/odata/urlparserv2/parser.go
pfad: src/adapters/driven/odata/urlparserv2/pfad.go
pfad: src/adapters/driven/odata/urlparserv2/pfad_test.go
pfad: src/adapters/driven/odata/urlparserv2/query.go
pfad: src/adapters/driven/odata/urlparserv2/sap.go
pfad: src/adapters/driven/odata/urlparserv2/sap_test.go
pfad: src/adapters/driven/odata/csdlv2/sap.go
pfad: src/adapters/driven/odata/csdlv2/sap_test.go
pfad: src/adapters/driven/odata/jsoncodecv2/geschaeftsschluessel.go
pfad: src/adapters/driven/odata/jsoncodecv2/geschaeftsschluessel_test.go
pfad: src/hexagon/model/url_ast.go
pfad: src/hexagon/ports/outbound/codec_satz.go
pfad: src/hexagon/ports/outbound/sap_metadaten.go
pfad: src/hexagon/services/mock/mock.go
pfad: src/hexagon/services/mock/lesen.go
pfad: src/hexagon/services/mock/metadaten.go
pfad: src/hexagon/services/mock/metadaten_test.go
pfad: src/hexagon/services/mock/sap.go
pfad: src/hexagon/services/mock/fakes_test.go
pfad: src/hexagon/services/mock/schreiben_weitere_test.go
pfad: src/hexagon/services/mock/konfig_test.go
pfad: src/bootstrap/wurzel.go
pfad: src/bootstrap/version.go
pfad: src/bootstrap/version_wahl_test.go
pfad: tests/integration/metadata_xml_test.go
pfad: tests/integration/v2_rundlauf_test.go
pfad: tests/integration/v2_referenzdienst_test.go
pfad: tests/e2e/stufe_admin_test.go
pfad: tests/e2e/stufe_v2_sap_annotationen_test.go
produktcode: 850
fakes: 1
schaetzung: 2180
marke: 3000
~~~

Die Marke zählt alle Einfügungen und Löschungen der Blockpfade seit der Basis, Tests eingeschlossen. Zwei nebenläufige und zwölf andere Zeilen mit einem neuen gemeinsamen Port-Fake für das Paar der Zusatzfähigkeiten und bestehenden übrigen Fakes ergeben bei 850 Produktcodezeilen (URL und AST 110, XML-Auswahl 410, JSON und Port 110, Dienst und Verdrahtung 220) nach `SPEC-128` Nr. 1 die Schätzung 2180 und Marke 3000. Die Rechnung liegt unter der Schnittgrenze von 2223. Die Adapter verwenden nur die Modell- und Portverträge. XML-Strom, JSON-Ausgabe und der gemeinsame Port-Fake werden als unterschiedliche Blockpfade gemessen. Die Positions-, Namens-, Reihenfolge- und Fehlerklassen in §6 sind vor Übergabe je mit kausalem Mutationsbeleg fortzuschreiben. Die gemeinsamen Pfade mit den Zeitscheiben (`query.go`, `url_ast.go`, `mock.go`, `lesen.go`, `fakes_test.go`, `version.go`) werden seriell integriert; vor Implementierung prüft der Planner den tatsächlichen Integrationsstand und setzt die dann geltende Basis. Der Expand-Schreiber hat eigene Pfade.

**Erster Implementierungsschnitt.** Das Portpaar, der Auswahladapter und der JSON-Schreiber bilden den eigenständig geprüften Teil. Pfad, HTTP-Antworten, Typauflösung und Verdrahtung greifen im gemeinsamen Mock auf den Satz des jeweiligen Dienstes zu.

**Typauflösung A4/A5/A10.** Der Dienst wertet das bereits gelesene Modell aus. Der einfache Name muss unter den Entity-Typen eindeutig sein. Ein Punkt wählt die exakte qualifizierte Suche. Die Keys des aufgelösten Modells gehen nach der Kennzeichenprobe in ihrer wirksamen Reihenfolge an den V2-Schreiber, auch bei HEAD. Der Aufrufer prüft vorab Set-Vorrang und Formatpflicht. Der gemeinsame Lesepfad prüft das echte Set vor dem Geschäftsschlüsselabruf.

**Metadatenkopf A2/A12.** Der Zusatzport im Satz wählt die Atom-Darstellung pro Dienst. Die Kennzeichenprobe ist für das volle und das gefilterte Dokument dieselbe. Die Projektion schließt den geliehenen Strom im Dienst vor dem Schreiberaufruf. Der Mock übergibt die Namen aus dem URL-Leser in Pfadreihenfolge an den Auswahlport.

**Eigenständiger Teilpfad A3.** Der V2-Leser unterscheidet den einmal dekodierten zweiten Bestandteil `$metadata` bei genau zwei Segmenten. Die Reihenfolge und die Mehrfachnennungen bleiben in `Ressource.EntitySet`. Die Tests prüfen je Trennzeichen die erste, mittlere und letzte Stelle gegen die Namensgrammatik, 128 und 129 Zeichen, die Dekodierung beider Segmente und die Pfadform mit weiterem Segment.

**Projektion A8/A9/A12/A14.** Nach vollständiger Prüfung des Quelldokuments löst der Leser einfache Namen gegen alle Typen und qualifizierte Namen gegen den Namespace auf. Der Abschluss verfolgt Basen, Property-Typen, Navigationen, Assoziationen und die zugehörigen Set-Verweise mit einer Besuchsmarke je Deklaration. Die Ausgabe verwendet die ursprünglichen XML-Bytebereiche in Dokumentfolge. Der Test liest die Projektion erneut und vergleicht bei zyklischen und mehrfach erreichten Referenzen jede deklarierte Stelle samt den originalen Attributen. Die Fehlermatrix in §6 umfasst zusätzlich unbekannte und mehrdeutige Einträge vor und hinter einem gültigen Namen sowie fehlerhafte EDMX vor der Namensprüfung.

**Teilnachweis A10/A12, 2026-12-30.** Der direkte V2-Schreibertest `TestGeschaeftsschluessel` prüft die freigegebene Antwortform, die Reihenfolge, leere Listen, unabhängige Rückgabebytes, ungültige Namen an beiden Positionen und Kontextabbruch vor der Namensprüfung. Nach einem fehlenden Port-Import beim Aufbau prüft die externe Testsuite die Port-Zusage direkt. Der erneute Lauf mit Detektor ist grün. Die Namensgrenzen (128 und 129 Zeichen, Unicode) und zwei parallele Aufrufe mit unterschiedlichen Schlüsselwerten laufen zusammen mit dem JSON-Fänger in 20 Wiederholungen grün. HTTP-Kopf, HEAD, Modellauflösung und Mutationen bleiben für den Handoff offen.

**Mutationsprobe A10 am 2026-12-30.** Messender Implementer, isolierte Containerkopie der Arbeitsdateien, 4 CPUs und 4 GiB, Hostlast vorher und nachher 9,48/10,55/10,54 → 11,73/11,00/10,69, Protokoll `/tmp/odata-mutationsproben.9nRrri/lauf.log`, SHA256 `309ce67ce4da5a08ac7b9d55f298490d5a5682b4f90091188be726927bf7bbc6`.

| Zusage | Mutation | Roter Fänger | Rate |
|---|---|---|---|
| Der Feldname lautet businessKeys. | Feldname zu BusinessKeys ändern | `TestGeschaeftsschluessel` | 1/1 kausal rot mit Detektor, je ein separater grüner Prozess vor und nach Wiederherstellung, jeweils `-count=1` |

**Randmutation A10 am 2026-12-30.** Messender Implementer, private Docker-Kopie bei vier CPUs und 4 GiB, Hostlast vor und nach der Probe 12,50/15,21/14,37 → 13,28/15,25/14,40. Log `/tmp/odata-randmutationen.pLxROe/lauf.log`, SHA256 `c0d9901aafa3463e5b9349dccde83fb6aff5b76d87ec3d5098aa00783d8133d3`.

| Zusage | Mutation | Roter Fänger | Rate |
|---|---|---|---|
| 128 Unicode-Buchstaben sind ein zulässiger Name. | Längengrenze von > 128 auf >= 128 verschieben | `TestSchluesselNamenGrenzen` | 1/1 kausal rot mit Detektor und je 1/1 grün vorher und nachher in getrennten Prozessen mit `-count=1` |

**EDMX-Projektion, 2026-12-30.** Der Implementer prüfte in einer privaten Kopie unter der Rechnersperre mit vier CPUs und 4 GiB, jeweils mit Detektor. Alle sieben Projektionstests waren vorab in einem Prozess mit 20 Wiederholungen grün und nach Wiederherstellung in einem frischen Prozess mit einer Wiederholung grün. Die Hostlast des Blocks war 13,83/18,62/19,77 vor und 13,41/18,22/19,61 nach dem Lauf. Protokoll `/tmp/sap-mutation.3Efug5/lauf.log`, SHA256 `9e1711789a228d1d2945674c91fd46d7a3b904c93bd1b3bd52aea9911682d334`.

| Zusage | Mutation | Roter Fänger | Rate mit Detektor, rote Wiederholungen je Prozess und verursachende Prozesse je Lauf |
|---|---|---|---|
| A8 Navigation und Assoziation | Attribut Relationship bei Navigation übergehen | `TestSAPReferenzen` | 1/1 rot, 1/1 Prozesse, Last 13.76/18.45/19.70 → 13.76/18.45/19.70 |
| A9 Originalpräfix im Antworttext | sap: durch das ebenfalls gebundene s: ersetzen | `TestSAPAttribute` | 1/1 rot, 1/1 Prozesse, Last 13.76/18.45/19.70 → 13.76/18.45/19.70 |
| A8 Mehrdeutigkeit | letzten einfachen Treffer verwenden | `TestSAPTypenAuswahl` | 1/1 rot, 1/1 Prozesse, Last 13.76/18.45/19.70 → 13.62/18.35/19.66 |
| A12 Leere Liste | Prüfung der leeren Auswahl auslassen | `TestSAPProjektionsgrenzen` | 1/1 rot, 1/1 Prozesse, Last 13.62/18.35/19.66 → 13.62/18.35/19.66 |
| A12 Auflösungsrang | semantische Prüfung der Quelle streichen | `TestSAPProjektionsrang` | 1/1 rot, 1/1 Prozesse, Last 13.62/18.35/19.66 → 13.62/18.35/19.66 |
| A12 Abbruch im letzten Read | Kontextprüfung nach dem Lesen auslassen | `TestSAPStrom` | 1/1 rot, 1/1 Prozesse, Last 13.62/18.35/19.66 → 13.62/18.35/19.66 |
| A14 Eigene Auswahl pro Aufruf | Namensargument in einen gemeinsam verwendeten Speicher schreiben, vor dem Schließen des Haltepunkts mit der zweiten Anforderung überschreiben | `TestSAPParallel` | 20/20 rot, 1/1 Prozesse, Last 13.62/18.35/19.66 → 13.62/18.35/19.66 |

Der Lauf prüfte nach jeder Mutation die Zahl der Fehlschläge des genau benannten Tests. Bei A14 hält der Test den ersten Aufruf im letzten Read an, bis die zweite Antwort vorliegt. Die zwanzig Wiederholungen zählen den falschen Antwortinhalt in einem Prozess. Die verschlechterte Ausgabe ist deterministisch über den Kanal geordnet.

**Getrennte Integrationsprobe vom 30.12.2026.** Der Implementer prüfte in einer eigenen Kopie die Projektion, die URL-Matrix und den Mock einschließlich der ergänzten Verknüpfungen mit `-race -count=1 -run SAP` unter systemd-Scope und Rechnersperre mit vier CPUs und 4 GiB RAM. Der erste Treiber brach vor dem Dockerstart mit einem Fehler der Shell-Quotierung ab. Nach Korrektur waren je 1/1 Prozesse in den drei Paketen grün. Der Bootstrap übersetzte, der Filter wählte dort keinen Test. Der Beleg `/tmp/sap-fokus.7goyP6/lauf.log` trägt SHA256 `738a1df5696fc2912d3dba62bca80e6aa4db9aa2d50d18a5e2420951e28c7fdb`, die Last war 14,03/17,83/20,26 und 13,68/17,46/20,08. Dieser Prüfstand enthält den privaten Entwurf zur seriellen Verknüpfung. Die gemeinsamen Pfade bleiben bis zur Aufnahme der Zeitscheiben gesperrt. Die Prüfschritte am anschließenden Zweig, die Mutationen von Pfad und Dienst und die E2E-Fälle sind offen.

**Pfad und Verknüpfungen, 30.12.2026.** Messender Implementer, private Docker-Kopie des isolierten Verknüpfungsentwurfs mit vier CPUs und 4 GiB, Sperre und CPU-/RAM-Scope. Die Pakete V2-URL, Mock und Bootstrap sind vor der ersten und nach der letzten Mutation je 1/1 Prozesse mit Detektor grün, `-count=1` und Testwahl `SAP|^TestWahl(Satz|Import)$`. Last 5,51/8,18/12,45 → 6,25/8,15/12,33 und 5,77/7,81/12,06 → 5,42/7,67/11,97. Der Beleg `/tmp/sap-drehprobe.dwLVvh/lauf.log` trägt SHA256 `18a48dcae2e2235cbe336643b4d43b33a0f5be95e5438985b7b64c16d4b1fa5a`. Der Zweig enthält hier den geprüften Teilpfad. Die übrigen Zusagen sind für die spätere serielle Aufnahme erneut nachzuweisen.

| Zusage | Mutation | Roter Fänger | Rate mit Detektor und Hostlast davor und danach |
|---|---|---|---|
| A3 Typnamenliste | auf das erste Element kürzen | `TestSAPTeilpfad` | 1/1 kausal rot in 1/1 Prozessen, Last 6.25/8.15/12.33 → 6.25/8.15/12.33 |
| A11 explizite Formatwahl | akzeptiertes Format verwerfen | `TestSAPFormatMerkmal` | 1/1 kausal rot in 1/1 Prozessen, Last 6.25/8.15/12.33 → 6.25/8.15/12.33 |
| A2 XML-Typ am Portpaar | Typwahl durch vertauschte Anwesenheit umkehren | `TestSAPKopf` | 1/1 kausal rot in 1/1 Prozessen, Last 6.25/8.15/12.33 → 6.47/8.16/12.31 |
| A12 Übergabe der Auswahl | gesamte Auswahl als einen Namen übergeben | `TestSAPTeilantwort` | 1/1 kausal rot in 1/1 Prozessen, Last 6.47/8.16/12.31 → 6.11/8.06/12.25 |
| A4/A5 wirksame Schlüssel | Typname als einzigen Schlüssel übergeben | `TestSAPTyp` | 1/1 kausal rot in 1/1 Prozessen, Last 6.11/8.06/12.25 → 5.94/7.99/12.21 |
| A12 verpackter Portfehler | nur direkte Identität beim 404 prüfen | `TestSAPPorts` | 1/1 kausal rot in 1/1 Prozessen, Last 5.94/7.99/12.21 → 5.94/7.99/12.21 |
| A12 gemeinsames Portpaar | Paarprüfung der Konfiguration auslassen | `TestSAPPortpaar` | 1/1 kausal rot in 1/1 Prozessen, Last 5.94/7.99/12.21 → 5.71/7.91/12.16 |
| A13 Importweg | beide SAP-Ports im Import lassen | `TestWahlImport` | 1/1 kausal rot in 1/1 Prozessen, Last 5.71/7.91/12.16 → 5.75/7.85/12.09 |
| A2/A12 V2 am Mock | beide Fähigkeiten im V2-Satz weglassen | `TestWahlSatz` | 1/1 kausal rot in 1/1 Prozessen, Last 5.75/7.85/12.09 → 5.77/7.81/12.06 |

**Kopf des vollständigen Dokuments, 30.12.2026.** Der eigene Schnitt auf `ff0d50d198943c37c69b42ea10c8631428ae445d` mit den beiden Dateien `metadaten.go` und `metadaten_test.go` nutzt die Verfügbarkeit des SAP-Lesers im Dienstsatz. Der Blob bleibt im GET bis zum Schließen im Antwortkörper, HEAD und der Schreiberfehler schließen ihn im Dienst. Die Integration hält denselben Prüfweg für die Teilmenge. Prüfsumme über die nach Verzeichnis und Pfad geordneten Namen und SHA256 der 1180 Eingaben unter `src`, `tests`, `go.mod` und `go.sum`: `6403d4e7776276321d724ad0b095564aa54ccdf93e72d735c0b799910a1f650f`. Beim Sensor maß der Implementer mit vier CPU und 4 GiB, Rechnersperre, Docker ohne Außennetz und `go test -race -count=20`. Datei und Test meldeten bei `gofmt -d` keine Abweichung. Protokoll `/tmp/sap-kopf-test.U4ZQwc/lauf.log`, SHA256 `90ffa37b1fa2976f0ebf0c193e09597541d71cd0dd9f58c007f8093315a1fcbf`.

| Zusage | Mutation | Roter Fänger | Rate |
|---|---|---|---|
| A2 HTTP-Typ je Satz, auch bei überlappenden Anfragen | Typentscheidung in ein gemeinsames Feld vor dem Öffnen des Blobs verschieben | `TestSAPKopfParallel`, zweite Version überschreibt erste an der Warteposition | Vor und nach der Mutation je 20/20 grün in je 1/1 Prozessen, Mutation 20/20 kausal rot in 1/1 Prozessen. Last vorher 6,72/6,16/7,47 → 6,50/6,13/7,45, Mutation 6,50/6,13/7,45 → 6,14/6,06/7,42, Wiederherstellung 6,14/6,06/7,42 → 6,14/6,06/7,42. |

Der Haltepunkt an `Blobs.Open` ordnet die Prüfung so, dass jeweils eine Antwort der zweiten Darstellungsform vor der ersten vorliegt. Die zwanzig Wiederholungen messen das beobachtbare Ergebnis unter dem Detektor. Die Zusage des Ports betrifft den Antwortwert. Die Mutation ordnet Schreiben und Lesen über den Kanal, die Rate gilt der Wirkung.

**Vorprüfung vor der Aufnahme gemeinsamer Pfade, 30.12.2026.** Der Implementer prüfte in zwei isolierten Verzeichnissen auf `ff0d50d198943c37c69b42ea10c8631428ae445d` mit Entwurf der Verknüpfungen. Das übergeordnete Race-Gate auf seinem eigenen Zweig hat andere Quellen. Basis und Eingabestand der hier gemessenen Prozesse sind separat belegt. Beide Läufe verwendeten den Systemd-Scope mit vier CPUs und 4 GiB, die gemeinsame Sperre und Docker mit Grenzen und ohne Außennetz. Die SHA256 der Eingabe zählt je Dateinamen mit anschließendem Nullbyte und roher SHA256 des Inhalts. Die Reihenfolge ist `src`, `tests`, `go.mod`, `go.sum`, darin je Pfad aufsteigend.

| Prüfstand | Eingabe | Sensor und Aussage | Hostlast vor → nach | Protokoll und SHA256 |
|---|---|---|---|---|
| Paket und Programm | 1182 Dateien, `65b561b630ef6c6e03a370af96f7ddff94d853e6676b330adb8765447a9ad2fb` | `make test-integration` für alle 11 Stufen grün, darunter `TestE2EAdmin/V2 SAP` am gebauten Programm mit Aufnahme, Import, Mock und GET/HEAD für die drei Metadatenwege | 5,74/5,83/7,47 → 6,72/6,16/7,47 | `/tmp/sap-e2e.cldRZw/lauf.log`, `e3a7773dbfb5252ce689a7104da95a712fee2eef1cef13691801e479df47d549` |
| Referenzdienst | 1182 Dateien, `c9b4545db1ff1a444b7f64c153ce5d33807f999b967f74885aab9025906396f4` | `TestV2SAPAuswahl` und `TestV2Antwortarten` je 1/1 grün in je einem Prozess mit `-count=1`. Das erste `gofmt -d` beanstandete eine Spaltenausrichtung, die vor dem Test korrigiert wurde. | 5,57/5,86/7,16 → 4,94/5,68/7,06 | `/tmp/sap-referenz-log.NOvkpz/lauf.log`, `454adb36711c13879f6fb8c33e652ac97b13609fb3b3541fd9aceb3854e42fa8` |

Die Prüfung ist vorgezogen. Der Binärlauf und der HTTP-Lauf sind nach der seriellen Integration auf dem Abgabe-Commit erneut zu fahren. Das gemeinsame Gate, die übrigen Gegenproben und der Handoff stehen aus.

**Handbuch und Kataloge.** Der V2-Abschnitt enthält die Vollantwort, Auswahl und Geschäftsschlüssel samt SAP-Attributen, Pflichtformat und Vorrang echter Sets. E6008 deckt den unbekannten und den mehrdeutigen Typ ab. Die Prüfung umfasst die drei Kataloge nach `SPEC-201`. Die Änderung betrifft die Erläuterung der bestehenden Fehlerzeile. Schlüssel und Kommandos bleiben im bisherigen Umfang. Der Drei-Wege-Vergleich des Handbuchs gegen Zeitscheiben auf `46ff2f0750d9e89d71f18e3152484aa311f6882b` mit der SAP-Basis `4a0a6c616deefbd7c6efb2e31aea14feeb391982` übernahm beide Abschnitte konfliktfrei. Die geordnete Integration prüft beide Passagen im aufgenommenen Dokument erneut. SHA256 des zusammengeführten Handbuchs: `0de5032ebb53fe37e76268906ba54083cce2abd285dfcce66927ea5983c478c4`.

**Katalog und Kompatibilitätsprobe, 30.12.2026.** Auf `0986a61efe6b365f814989bde134f785ce7aa5aa` mit den freien Mock-Entwürfen im Arbeitsbaum lieferte `make -j1 katalog-check` den Befund `katalog: ok` und Exit 0. Der Katalogabgleich nach Integration bleibt Bestandteil der Gates.

Eine gesonderte Kopie des Zeitstands `46ff2f0750d9e89d71f18e3152484aa311f6882b` trägt den Entwurf der SAP-Zusätze. Die gemeinsame Basis ist `943ecd54d408c9d911a80c94bd9bbe1aa2ef9518`. Beim Vergleich der 27 berührten Pfade lagen 13 auf beiden Seiten. Fünf Dateien hatten zusammen sechs Textkonflikte. Die Zusammenführung im Entwurf bewahrt in der V2-Wahl die Zeitoptionen und das SAP-Portpaar. Die Wahltabelle prüft beide Merkmale je Dienst in Mock und Import. Die Konfigurationsprobe behält ihre Uhr- und Portmatrix, die Binärstufe beide Aufrufe, der Plan die SAP-Randformen. Das Handbuch läuft ohne Textkonflikt zusammen.

Der Implementer prüfte in `/tmp/sap-zeitprognose-5tzodu8g` mit vier CPUs, 4 GiB, systemd-Scope, Sperre und Docker ohne Netz. Unter `-race -count=1` liefen URL V2 und Mock mit dem Muster `SAP` und die Wahltests für den Mock und den Import in eigenen Aufrufen grün. In der separaten Probe ohne Detektor ist `TestV2SAPAuswahl` 1/1 grün. Hostlast 12,29/16,38/16,14 → 16,47/16,73/16,27. SHA256 des Protokolls `fokus.log`: `ac142fc2d9d1348143d49e87222c9d4eb86d2f29fbb83be5d2a29b2f3c4784ce`. Die Aufnahme der gemeinsamen Dateien bleibt an die freigegebene Reihenfolge gebunden.

**Serieller Übergang auf den nachgezogenen Zeitstand.** SAP `0dbade9c30705849440a48f49f4c393b3d77a677` mit den zwei Mock-Dateien und der vorbereiteten Verdrahtung gegen Zeit `003e49e530d014c151b1f4c1a95ab9b3ee81c262`, gemeinsame Basis `943ecd54d408c9d911a80c94bd9bbe1aa2ef9518`. Beim erneuten Vergleich blieben sechs Konflikte im SAP-Plan, in `version.go`, zweimal in `version_wahl_test.go`, in `konfig_test.go` und in `stufe_admin_test.go`. Handbuch und SAP-Abschnitt blieben gemeinsam erhalten. Die einzige Änderung unter `src` gegenüber der vorherigen Prognose ist die übernommene Zeitprüfung `kein_zustand_test.go`. Der Übergabeentwurf `/tmp/sap-zeitprognose-v49nylt0.patch` mit SHA256 `379369566de138912dd9cd728a754cdafe10b87aa8defa6da10763303c2d85b9` ließ sich separat gegen den Zeitstand prüfen und einspielen. Der Vergleich der 26 wirksamen Pfade war bytegleich. Die ergänzte Portfehlerregel liegt schon im Zeitstand.

Am 30.12.2026 prüfte der Implementer die aktualisierte Kopie unter der Sperre und denselben Ressourcenlimits. `TestMockerFelder`, die SAP-Fälle des URL-Lesers und Mock sowie die Auswahltests von Mock und Import liefen mit Detektor und je einem Aufruf mit `-count=1` grün. Auch der HTTP-Lauf ohne Detektor ist 1/1 grün. Hostlast 14,15/15,49/19,93 → 19,89/16,63/20,01. Protokoll `/tmp/sap-zeitprognose-v49nylt0/fokus.log`, SHA256 `d1f98068159cafd4dc60b528bc6395f25d852d6723ca03b7c616d3ac61142953`. Auf dem Merge `17e4c312` stimmen die 17 Arbeitsdateien unter `src` und `tests` beim Einspielen byteweise mit der Prüfkopie überein. Der HTTP-Fall prüft zusätzlich fünf Schreibmethoden am annotierten Dienst. Das Handbuch nennt dazu Status und Fehlercode. Der Plan enthält die Randformen des SAP-Zweigs.

**Integration auf den Zeitstand.** Die gemeinsame Formatwahl in `lauf` und `ODataURL` richtet die Felder auf `formatJSON` beziehungsweise `FormatJSON` aus. Der erste Lauf von `make test` auf `e68ce170` meldete die Einrückung beider Blöcke. Der E2E-Fall `TestE2EAdmin/V2 SAP` prüft den vollständigen Body und die beiden SAP-Attribute an den Properties Id und Zeit in der Auswahl. Die HTTP-Probe `TestV2SAPAuswahl` prüft die Schreibantworten bei annotierten Metadaten.

**Nachmutationen auf dem gemeinsamen Stand, 31.12.2026.** Messender Implementer, private Docker-Kopie des korrigierten Codes unter der gemeinsamen Sperre im Systemd-Scope mit vier CPUs und 4 GiB. `gofmt -d` für die beiden Feldblöcke blieb leer. Nullprobe in drei Paketen mit Race-Detektor grün. Je Zeile ein eigener Prozess mit Detektor und `-count=1`, jeweils ein kausaler Fehlschlag des genannten Tests in einem Lauf. Der erste A6-Entwurf mit einem Syntaxfehler ist ausgeschlossen. Die Daten stammen aus `/tmp/sap-aktiv-rot18.log`.

| Zusage | Mutation | Roter Fänger | Rate, Hostlast vor und nach dem Aufruf |
|---|---|---|---|
| A1 Gesamtdokument | Body bei 100 Bytes abschneiden | `TestV2SAPAuswahl`, Vergleich des gesamten EDMX | 1/1, 12.39/10.45/10.68 → 12.28/10.46/10.68 |
| A6 Keine hinzugefügte Annotation | Der Property Ohne das Attribut updatable mit Wert false hinzufügen | `TestSAPAttribute`, byteweiser Vergleich | 1/1, 12.28/10.46/10.68 → 12.28/10.46/10.68 |
| A7 Attribute im Import | Import bei required ablehnen | `TestV2SAPAuswahl`, Importfehler | 1/1, 12.28/10.46/10.68 → 11.94/10.42/10.67 |
| A13 Set vor synthetischem Abruf | Geschäftsschlüssel auch bei einem echten Set lesen | `TestSAPGrenze`, Zugriff auf das Set fehlt | 1/1, 11.94/10.42/10.67 → 11.70/10.40/10.66 |
| A11 Pflichtformat | fehlende Formatwahl erlauben | `TestSAPTyp`, fehlender Fehler und zusätzlicher Portaufruf | 1/1, 11.70/10.40/10.66 → 11.97/10.47/10.68 |

**Portstellen und XML-Rundlauf, 31.12.2026.** Auf `69088d6f` meldete `make gates` in der Stufe test zwei ältere Erwartungen. Der Implementer prüfte die berichtigte Fassung wie die Nachmutationen mit Detektor unter derselben Sperre, Docker- und Scope-Grenze. `gofmt -d` für die vier Go-Dateien blieb leer. Nullprobe in Mock und Integration grün. Pro Zeile ein Prozess mit `-count=1`, gemessen in `/tmp/sap-aktiv-rot19.log`.

| Zusage | Mutation | Roter Fänger | Rate, Hostlast vor und nach dem Aufruf |
|---|---|---|---|
| A1/A2 Version 2 im XML-Rundlauf | Vollantwort für V2 als application/xml schreiben | `TestMetadataXMLTypRundlauf` bei 2.0 mit bytegleichem Body | 1/1, 10.83/16.36/15.75 → 10.83/16.36/15.75 |
| A12 S5 Projektion | zweiten Teilmengenaufruf einfügen | `TestStellenImQuelltext` zählt 28/25 | 1/1, 10.83/16.36/15.75 → 10.85/16.27/15.73 |
| A12 S12 Liste | zweiten Listenaufruf einfügen | `TestStellenImQuelltext` zählt 28/25 | 1/1, 10.85/16.27/15.73 → 10.62/16.13/15.69 |
| A12 S4 Strom | beim Öffnen für die Auswahl den Aufrufkontext ersetzen | `TestStellenImQuelltext` zählt 27/23 | 1/1, 10.62/16.13/15.69 → 10.17/15.94/15.63 |

**Prüfprofil, 31.12.2026.** Auf `39b1e229` waren die Tests inklusive Race, Contract und Integrationslauf grün. Die elf Meldungen von `make lint` betreffen drei Zweigzahlen in Projektion, Konfigurationsprüfung und Hauptmethode, drei ungeprüfte Fehlerobjekte im Test und die Negation zweier Bedingungen. Die Prüfung des Codec-Satzes steht als Prädikat in der Konfigurationsprüfung, die Auswahl vor dem Öffnen des Streams im Metadatenweg und die Set-Verweise in der Auflösung der Assoziationsmenge. `TestSAPTyp` und `TestSAPPorts` beenden den Lauf beim fehlenden Fehlerobjekt. Der Namensleser und die Parallelprobe des Schreibers prüfen die Einzelbedingungen direkt.

**Format des Fehlerzweigs.** `make lint` meldete auf `3ba2afef` null Befunde, `make test` drei Einrückungen im Mock-Test. Der Fehlerfall aus A12 rückt den Rücksprung in den Block der Objektprüfung.

**Review** `2026-12-31-slice-v2-sap-annotationen` zu `f4527b19`. A8 erfasst in der Vorlage die Property eines komplexen Typs. TestSAPReferenzen wird beim Ersatz der Property Ort durch BaseType A.Ort 1/1 rot. Der Basistyp desselben Typs fehlt in der Teilantwort (F-1).
**Verifikation** `2026-12-31-slice-v2-sap-annotationen-verifikation` bestätigt A1 bis A14 und den Abschluss von F-1 auf `6fd3446f`.

**F-1, 31.12.2026.** Der Projektor vermerkt `BaseType` bei der Deklaration unter Schema für EntityType und ComplexType. Die Auflösung aller Kanten folgt auf den vollständigen Index. Die Prüfung umfasst 64 Fälle aus zwei Schreibweisen des ersten Verweises, vier Bindungen des zweiten, zweimal zwei Kantenarten und zwei Stellungen der Zieldeklaration im Dokument. Jede Vorlage ruft die Auswahl einfach und qualifiziert in derselben Anfrage ab. Das Orakel vergleicht die vollständigen XML-Bytes einschließlich des Escapes am letzten Typ, verwirft den fremden abgeleiteten Typ und liest das Ergebnis erneut. Die Grenze sind zwei weitere Verweise nach der ersten Property. An jeder weiteren Tiefe arbeiten dieselbe Registrierung und dieselbe Warteschlange. Die 64 Fälle belegen die Kanten und die Wiederholung, die Tiefe ab drei trägt keinen eigenen Längenbeleg.

Messender Implementer, je Prozess `-race -count=1`, Scope und Docker mit vier CPUs, 4 GiB, Sperre und ohne Netz. Der Fänger ist jeweils `TestSAPKomplexeBasen`. Vor der Korrektur fehlt Gebiet hinter Adresse. Im korrigierten Stand waren beide Nullproben über die SAP-Tests des V2-Lesers grün, Hostlast 12.56/13.59/14.82 → 12.12/13.45/14.75 in der ersten Nullprobe. Die vier Mutationen liefen in der privaten Containerkopie. Belege in `/tmp/sap-f1.OiMdRc/rot.log` und `/tmp/sap-f1.OiMdRc/klasse.log`.

| Zusage | Eingriff | Ergebnis im Fänger | Rote Aufrufe je Prozess, Prozesse je Lauf und Last davor und danach |
|---|---|---|---|
| A8 komplexe Basis | Eingangsstand `5eaf5a92` | Gebiet und Ort fehlen | 1/1, 1/1, 12.66/13.64/14.85 → 12.56/13.59/14.82 |
| A8 zweiter Zugangsweg | Bei ComplexType nur den Namen indexieren | Gebiet und Ort fehlen | 1/1, 1/1, 12.12/13.45/14.75 → 12.12/13.45/14.75 |
| A8 Bindung | Fremden Alias Fern an BaseType übergehen | Ort und das zweite Schema fehlen | 1/1, 1/1, 12.12/13.45/14.75 → 12.12/13.45/14.75 |
| A8 Transitivität | Von Gebiet aus keine Kanten weiterverfolgen | Ort fehlt | 1/1, 1/1, 12.12/13.45/14.75 → 12.12/13.45/14.75 |
| A8 Auswahlgrenze | Beim Schema den fremden abgeleiteten Typ mit markieren | Fremd erscheint zusätzlich | 1/1, 1/1, 12.12/13.45/14.75 → 12.12/13.45/14.75 |

**Abgleich mit dem V2-Schreibweg, 31.12.2026.** Auf der Basis `7b2ecf00` verwendet der Satz dieselben Leser und Schreiber für die SAP-Ports, die dienstbezogenen URL-Optionen samt Zeitscheiben und den V2-Eingabeleser mit MutationMerge. `TestV2SAPAuswahl` durchläuft die sechs Schreibwege aus `v2Wege` am annotierten Dokument, setzt den Workspace jeweils zurück und prüft anschließend die drei SAP-Abrufarten. `TestTunnel` und `TestSchreibsatzJeDienst` prüfen M1 und M10 des Schreibwegs.

**M1, M10 und SAP am gemeinsamen Quellstand.** Nullprobe in vier Paketen mit Race-Detektor und `-count=1` grün. Neben M1 und M10 prüfen die Auswahltests die SAP-Ports, die Zeitoptionen und den Satz pro Dienst. Die HTTP-Probe umfasst auch den V4-Nachbarn, die V2-Methoden und das Schreiben mit Zeitwerten. Messender Integrator, private Docker-Kopie unter gemeinsamer Sperre, Scope mit vier CPUs und 4 GiB, kein Netz. Je Mutation ein Prozess und ein Aufruf mit Detektor. Protokoll `/tmp/sap-merge-abgleich2.log`. Das erste `gofmt -d` zeigte die Spalte von Mutation. Der Nachlauf blieb für beide geänderten Go-Dateien leer.

| Zusage | Eingriff | Roter Fänger | Rote Aufrufe, rote Prozesse und Last vor und nach dem Aufruf |
|---|---|---|---|
| M1 Methodentunnel | PATCH statt MERGE annehmen | `TestTunnel` erreicht unerlaubt den Workspace | 1/1, 1/1, 9.00/10.43/11.86 → 8.76/10.36/11.83 |
| M10 Standardsatz | V2-Tunnel auch im Standardsatz aktivieren | `TestSchreibsatzJeDienst` lässt MERGE im fremden Dienst durch | 1/1, 1/1, 8.76/10.36/11.83 → 8.46/10.27/11.80 |
| A2/A13 SAP-Portpaar | beide Zusatzports im V2-Satz weglassen | `TestV2SAPAuswahl` meldet application/xml bei vollständigen Metadaten | 1/1, 1/1, 8.46/10.27/11.80 → 8.46/10.27/11.80 |
| A7 Schreibfähigkeit | NurLesend für V2 setzen | `TestV2SAPAuswahl` erhält beim Anlegen 501 statt 201 | 1/1, 1/1, 8.46/10.27/11.80 → 8.42/10.23/11.78 |

## 4. Trigger

**Start:** [welle-odata-v2](../done/welle-odata-v2.md) und [`slice-metadata-xml-typen`](../done/slice-metadata-xml-typen.md) in `done/`, Vertrag einschließlich Owner-Entscheidung §6 auf `main`. **Marke:** Planner am 2026-12-30 auf `90a7c221` bestätigt: Schätzung 2180, Marke 3000 nach `SPEC-128` Nr. 1. Die sechs gemeinsamen Pfade bleiben bis zur Aufnahme der Zeitscheiben für SAP gesperrt. Die getrennten Metadatenpfade sind frei.

## 5. Closure-Trigger

DoD vollständig, Review und Verifikation ohne offenes HIGH oder MEDIUM, `make gates` grün, Closure-Notiz mit Lerneintrag in §7.

## 6. Risiken und offene Punkte

- **Kollision mit `slice-v2-mutationen`** — **Ausgang:** eingetreten. Der Planner als Integrator übernimmt nach den Mutationen die Zusammenführung von `src/bootstrap/version.go` und `docs/user/benutzerhandbuch.md`. Er prüft beide Portbindungen und beide Handbuchabschnitte im gemeinsamen Stand mit dem Integrationsgate.

- **F-1, Referenzabschluss komplexer Typen** — **Ausgang:** eingetreten. Verifikation bestätigt die Korrektur, `SPEC-171` Nr. 11 b, A8. `TestSAPKomplexeBasen` prüft pro Deklaration den Verweis über BaseType und über die Property, lokal und schemaübergreifend.

- **Abweichung im Fehlerobjekt** — **Ausgang:** entfallen. `SPEC-195` Nr. 10. Der Testhelfer meldet einen abweichenden Typ oder fehlenden Code vor dem Rücksprung.

- **Auswahl beim Öffnen, Zuordnung der Assoziation** — **Ausgang:** entfallen. `SPEC-198` Nr. 4 und `SPEC-171` Nr. 11 b. `TestSAPTeilantwort` zählt den Strom je Projektion und `TestSAPReferenzen` prüft die zugehörigen Mengen.

- **Portstellen und versionsabhängiger Medientyp** — **Ausgang:** entfallen. `SPEC-175` Nr. 3 und `SPEC-195` Nr. 11, `TestStellenImQuelltext` erfasst 27 Stellen, davon 24 mit ctx. `SPEC-198` Nr. 4, `TestMetadataXMLTypRundlauf` prüft V2 Atom und V4 XML gegen identische Bytes je Aufzeichnung.

- **Schreibmethoden bei Annotationen** — **Ausgang:** `SPEC-171` Nr. 11 c lässt die Attribute ohne Wirkung. `TestV2SAPAuswahl` prüft die Schreibwege nach `SPEC-192` Nr. 10 am annotierten Dienst einschließlich des MERGE-Tunnels.

- **Überlappung mit den Zeitscheiben** — **Ausgang:** eingetreten. Die integrierten Aufrufstellen auf `17e4c312` enthalten die Zeitprüfung und das SAP-Portpaar. Die Wahltests prüfen die Verdrahtung von Import und Mock, `TestSAPGrenze` prüft den Vorrang eines echten Sets.

- **Fehlerwert an der Projektion** — **Ausgang:** entfallen. Architect am 30.12.2026, `SPEC-175` Nr. 3 ordnet unbekannten und mehrdeutigen Namen `outbound.ErrNichtGefunden` zu.

- **H3 (Durchsetzung):** entschieden mit dem Bedarf (oben); **Ausgang:** entfallen. entschieden, Architect 2026-12-03, Beleg open-iam SPEC-507 Nr. 6.
- **Geschäftsschlüssel und JSON-Form** — **Ausgang:** entfallen. entschieden durch den fachlichen Owner am 2026-12-30. Die in EDMX deklarierten Schlüsselnamen in Reihenfolge als `{"d":{"businessKeys":["key1","key2"]}}` verwenden. `SPEC-171` Nr. 11 a und `SPEC-198` Nr. 4 b bestimmen die Ableitung und die Darstellung.
- **Vertragsabgleich** — **Ausgang:** entfallen. entschieden durch den Architect am 2026-12-30. `SPEC-198` Nr. 4 bis 4 c bestimmt Medientyp und Ablauf, `SPEC-171` Nr. 11 den Verweisschluss und den Erhalt der Attribute, `SPEC-173` Nr. 13 die V2-Pfade. `SPEC-175` Nr. 3 bindet die Fähigkeit im Satz, `SPEC-195` Nr. 3 und 9 die Portfolge. Vier Randformen sind entschieden. Eine echte Menge `Entity` gewinnt, einmalige Dekodierung vor Auswahl, die volle Ressource bleibt bytegleich, synthetische Metadaten gehen an der Coverage vorbei.

**Raster** (`SPEC-171` Nr. 11, `SPEC-173` Nr. 13, `SPEC-198` Nr. 4 bis 4 c):

| Operation × Argumentart | Entscheidung | Fänger |
|---|---|---|
| `$metadata` × fehlende / leere / doppelte / unbekannte Namen im Pfad | alle Typen / `400` / ein Typ einmal / `404` | A1, A3, A4 |
| `$metadata` × komplexer Typ mit einfacher oder transitiver Basis, Verweis über Property oder BaseType, Namespace oder Alias | `SPEC-171` Nr. 11 b, nur die erreichbaren Deklarationen in Eingabefolge | A8, `TestSAPKomplexeBasen` |
| `$metadata` × Namen eines Typs mit Navigation zu einem nicht genannten Typ | Referenz bleibt, der Typ wird mitgeliefert | A8 |
| `Entity('<Name>')` × `$format` fehlt / leer / XML / JSON / doppelt | synthetisch 400 / 400 / 501 / Erfolg / 400 | A10/A11 je Variante, auch mit unbekanntem Typ |
| Geschäftsschlüssel × einfach / zusammengesetzt / geerbt / leer bei gültigem Modell | wirksame Namen in EDMX-Folge, ohne Schlüssel leeres Array | A5/A10 |
| Dienstzugriff × unbekanntes Workspace / fehlender Blob / ungültiges EDMX / Abbruch | `SPEC-195` Nr. 3 und 9/10 vor der fachlichen Auflösung, je erfolgreichem Öffnen eine Schließung | A12 je Port und Rangpaar, bei S12 Kopf vor Schlüsselantwort |
| Metadatenabruf × HEAD / Wiederholung / paralleler Aufruf | gleicher Status und Kopf mit leerem HEAD-Body, deterministische und unabhängige Antworten | A2/A14 |
| Typ mit Basistyp und zwei zyklisch navigierenden Typen | jede benötigte Deklaration einmal, Verweise auflösbar | Teilmenge nochmals als EDMX lesen und alle erhaltenen Annotationen je Element vergleichen |
| Record, Replay | Aufzeichnung des Pfades unverändert; Antwort aus der Aufzeichnung | A13 mit gespeicherter Gegenantwort und anwendungsfremdem Body |
| Version `4.0` | unverändert | A2/A13 |
| Portpaar × beide / keine / nur Projektion / nur Liste | V2 / Standardpfad / Konfigurationsfehler / Konfigurationsfehler | A12 je Form |
| Projektion und Schlüsselliste × fehlender oder beendeter Kontext, ungültiger Name, geänderter Rückgabepuffer, Wiederholung | `SPEC-175` Nr. 3, eigener Speicher je Aufruf | A12/A14, Port-Proben mit schreibbarer Eingabe und Ausgabe |
| Projektion × fehlender Strom / Grenze 0 oder negativ / leere Namensliste / unbekannter oder mehrdeutiger Name / Streamfehler | ungültiger Aufruf / ungültiger Aufruf / ungültiger Aufruf / `outbound.ErrNichtGefunden` → `ODR-E6008` (404) / S5 | A12 je Ursache und je Namensfehler direkt, verpackt und mit Abbruch in beiden Join-Reihenfolgen (Kontext geht vor), gleichlautender Fremdfehler bleibt `ODR-E9001`, S4 vor S5 und erster Fehler vor S12 |
| Vollständige Metadaten × parallele Aufrufe in beiden Reihenfolgen mit verschiedenen Sätzen | Kennzeichen und Medientyp des jeweiligen Satzes nach `SPEC-198` Nr. 4 | A2 mit Haltepunkt am Öffnen des ersten Blobs |
| Metadaten × voller oder gefilterter Strom / Fehler nach Öffnen / HEAD | Bytefolge im GET, leer bei HEAD, pro Öffnung ein Schließen nach `SPEC-198` Nr. 4–5 | A2/A12 mit Zähler an Strom und Kopfprobe |
| Metadatenpfad × ein oder mehrere Typen / Wiederholung / weiteres Segment | Eintrag im Pfadfeld nach `SPEC-173` Nr. 13 bei genau zwei Segmenten, sonst Prüfung des gewöhnlichen ersten Segments | A3 paarweise, bei doppelter Kodierung auch am Ende |
| Namensliste × kodiertes Trennzeichen / doppelte Kodierung / fehlerhafte Dekodierung / 128 oder 129 Zeichen im Glied | Trennzeichen / Pfadform / Kodierung / erlaubt oder Pfadform nach `SPEC-173` Nr. 13 | A3 je Form |
| Namensauflösung × einfache oder qualifizierte Namen / Alias / gleiche Endung / Setname | eindeutiger Typ oder `ODR-E6008` nach `SPEC-171` Nr. 11 a | A4 je Namensklasse |
| Typname × doppelt in verschiedenen Schemas / voll qualifiziert / realer Setname `Entity` | `404` / genau der Typ / regulärer Lookup | A4/A13 |
| Handbuch × Auswahl / Schlüssel / mehrdeutiger Name / paralleler Zeitabschnitt | `SPEC-171` Nr. 11, `SPEC-198` Nr. 4 und `SPEC-201` | Drei-Wege-Vergleich und Katalogabgleich nach Integration |
| SAP-Pfad × fehlender Teil / fehlerhafte Dekodierung / ungültige Query / Methode außerhalb von GET und HEAD | URL-Fehlerfolge und Methodenvorrang nach `SPEC-173` Nr. 6 und `SPEC-195` Nr. 3, bestehende Mutation für echte Sets nach `SPEC-192` | A3/A11/A13, auch Pfad × Format × Methode |

## 7. Closure-Notiz

**Lieferung.** A1 bis A14 belegen die V2-Auswahl, den Atom-Medientyp und die JSON-Schlüsselliste. `TestE2EAdmin` führt `v2SAPAmBinary` über Record, Import und Mock. `TestSAPAttribute` vergleicht auch die Property Ohne bytegenau.

**Belege.** [Review](../../../reviews/2026-12-31-slice-v2-sap-annotationen.md) und [Verifikation](../../../reviews/2026-12-31-slice-v2-sap-annotationen-verifikation.md) belegen F-1 und die Korrektur auf `6fd3446f`. `make gates` ist mit frischen Stufen test und race grün. 1457 Einfügungen und 43 Löschungen ergeben 1500 von 3000 Zeilen. Die Entscheidung zu `BEO-REPO/h3-v2-sap-annotationen-durchsetzung-ohne-entscheidung` trägt §6. Keine neue Beobachtung für das Register.

**Lerneintrag.** Beim Verweisschluss auch den Basistyp eines über eine Property erreichten komplexen Typs verfolgen. Die Projektion ließ seine Basis aus. Der Sensor `TestSAPKomplexeBasen` prüft 64 Varianten mit zwei Folgekanten über lokale und fremde Schemas.

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** Berührt ist allein der Default `*`. **Vorgelagert — offene Beobachtungen sichten:** der Planner beim Start (u. a. `BEO-REPO/h3-v2-sap-annotationen-durchsetzung-ohne-entscheidung`). Alle berührten Sub-Areas GF.
