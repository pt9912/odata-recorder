# Slice slice-v2-sap-annotationen: `$metadata` als Atom mit `sap:`-Annotationen, Teilmenge und `Entity('<Name>')`

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese Datei liegt (`open/`, `next/`, `in-progress/`, `done/`); er wechselt nur durch `git mv`, siehe Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.

**Welle:** `welle-odata-v2-hybrid-funktionen` (geplant, Roadmap *Nächste Wellen*); darf als Ausnahme je Slice vor dem Trigger der Welle starten und steht im Bedarf an Schritt 5.

**Bezug:** [LH-FA-17](../../../../spec/lastenheft.md#lh-fa-17--weitere-odata-versionen-kann) Zusage c, `LH-FA-06`, `LH-QA-05`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-171` Nr. 4, 7, 8 und 11 (Annotationen und Schlüssel) · `SPEC-170` Nr. 2 und 4 · `SPEC-175` Nr. 3, 4 und 7 (Fähigkeit, Import und Kopf) · `SPEC-195` Nr. 1, 3, 9 und 10 (Ressourcenwahl, Metadaten) · `SPEC-198` Nr. 4 bis 5 (Voll- und Teilantwort, Schlüssel und HEAD) · `SPEC-160` Nr. 2 und 4 und `SPEC-173` Nr. 2, 4 und 13 (Pfad und Format) · `SPEC-172` Nr. 6 (JSON-Hülle) · `LH-FA-17.a`.

**Verantwortlich:** pt9912 (Zweig slice-v2-sap-annotationen)

**Autor:** pt9912 (Architect-Lauf, Bedarf von open-iam). **Datum:** 2026-12-03.

---

## 1. Ziel und Abgrenzung

**Ziel:** Der Mock liefert `$metadata` eines V2-Dienstes als `application/atom+xml` mit jeder `sap:`-Annotation unverändert, auch für eine Teilmenge der Entitäten (`GET /<E1>,<E2>/$metadata`), und `GET /Entity('<Name>')?$format=JSON` mit den Geschäftsschlüsseln der Entität. Für die deklarierten Schlüsselnamen `key1` und `key2` ist die Antwort exakt `{"d":{"businessKeys":["key1","key2"]}}` in der Reihenfolge von `Key/PropertyRef`.

**Bedarf** (Stand [open-iam, SPEC-505 Nr. 4](https://github.com/pt9912/open-iam/blob/7075c365ed1094e8197c089ca92b600cd272529e/spec/specification.md#L22707-L22709) und [SPEC-507 Nr. 6](https://github.com/pt9912/open-iam/blob/7075c365ed1094e8197c089ca92b600cd272529e/spec/specification.md#L22796-L22802)): SPEC-505 Nr. 4 („`GET /odata/v2/<E1>,<E2>,…/$metadata` (allein `application/atom+xml`) mit den Annotationen `sap:required`, `sap:updatable` und `sap:upsertable` und je Entität `GET /odata/v2/Entity('<Name>')?$format=JSON` für die Geschäftsschlüssel“), SPEC-507 Nr. 6 (Prüfung gegen die Metadaten vor dem Schreiben), SF-E2E-009.

**Entscheidungen des Architect** (H3 entschieden, der Bedarf trägt es): Der Mock **setzt `sap:`-Annotationen nicht durch**: der Connector prüft `sap:updatable`, `sap:upsertable` und `sap:required` selbst vor dem ersten Schreiben (SPEC-507 Nr. 6, „Kein schreibender Aufruf“), der Mock nimmt Schreibzugriffe an, die der echte Dienst abwiese; das Handbuch nennt es (`LH-FA-17` Negative c: die Spezifikation führt die Annotationen als nicht durchgesetzt). Das gespeicherte Dokument bleibt byte-gleich (`SPEC-106` Nr. 5); die Antwort trägt `Content-Type: application/atom+xml` an Diensten der Version `2.0`, `application/xml` an Version `4.0` bleibt. Teilmenge: die Namen im Pfad vor `$metadata` wählen Entitätstypen samt ihrer Sets; das Dokument bleibt gültiges EDMX mit allein diesen und den von ihnen referenzierten Typen; unbekannter Name ist ein V2-Fehlerobjekt `404`. `Entity('<Name>')` liest die wirksamen EDMX-Schlüsselnamen des Entity-Typs in Deklarationsreihenfolge aus `EntityType.Keys` und schreibt sie als JSON-Array in `d.businessKeys` (§6).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Durchsetzung von `sap:`-Annotationen — Bedarf nein (oben); bleibt Negative c.
- Atom/XML als Format von Entitäten — nicht zugesagt (`LH-FA-17` Out-of-Scope), allein das Metadaten-Dokument.
- Import von Atom-Metadaten — geliefert ([`slice-metadata-xml-typen`](../done/slice-metadata-xml-typen.md)).
- `$metadata` anderer Version — unverändert.

## 2. Definition of Done

- [ ] `Content-Type`, Teilmenge und `Entity('<Name>')` am Binary belegt; ein Typ ohne `sap:`-Annotation bleibt ohne hinzugefügte Annotation (Boundary c).
- [ ] Handbuch (Kapitel zu V2: nicht durchgesetzte Annotationen) und Kataloge.
- [ ] `make gates` grün; Review, Closure-Notiz, Register, Ausgänge in §6.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/hexagon/services/mock`, ausgehende Ports und Composition Root | update | Metadatenpfad, Version über Fähigkeit im Satz, Portfolge und Fehler, synthetische Antwort |
| `src/adapters/driven/odata` und `src/hexagon/model/url_ast.go` | update | V2-Pfad und Formatmerkmal, EDMX-Teilmenge, JSON-Schlüsselliste |
| `tests/integration/v2_referenzdienst_test.go`, `tests/e2e/stufe_v2_sap_annotationen_test.go`, Handbuch und Kataloge | update/add | Echte V2-Antworten am Dienst und am Binary, Kopf, Teilmenge und Geschäftsschlüssel |

**Zusage · Fänger** (`AGENTS.md` §3.15). Die Mutation pro Zeile ist eine Probe auf die ganze jeweilige Klasse. §6 nennt Randformen und Vorrangfälle.

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| A1 | Vollständiges EDMX bytegleich, `sap:`-Attribute an allen Stellen (`SPEC-171` Nr. 11) | Original mit Typ, Property, Navigation, Set, Import, Erweiterung, XML-Escapes und zweitem Namensraum | Attribut an Navigation entfernt | andere |
| A2 | Version 2 liefert `application/atom+xml`, Version 4 `application/xml`, jeweils mit Versionskopf (`SPEC-198` Nr. 4) | `TestSAPKopf`: aufgezeichneter Typ × Satz × GET/HEAD und zwei gleichzeitig aktive Versionen | gespeicherter Typ bestimmt den Antwortkopf | nebenläufig |
| A3 | Namen im Pfad nach `SPEC-173` Nr. 13 | `TestSAPTeilpfad`: ein, zwei, doppelte, leere, qualifizierte und kodierte Namen, V4-Kontrolle | zweites Listenelement geht verloren | andere |
| A4 | `Entity('<Name>')` ermittelt den Typ nach `SPEC-171` Nr. 11 a | `TestSAPTyp`: unbekannt, leer, abweichende Schreibweise, Set mit anderem Namen, einfacher und qualifizierter Name | Set statt Typ gesucht | andere |
| A5 | Effektive `Key/PropertyRef` in Deklarationsfolge (`SPEC-171` Nr. 11 a) | `TestSAPKeys`: einfacher, geerbter und zusammengesetzter Schlüssel, Deklaration entgegen Property- und alphabetischer Reihenfolge | zwei Namen vertauscht | andere |
| A6 | Fehlende Annotation bleibt fehlend (`LH-FA-17` c, Boundary) | `TestSAPOhneAnnotation`: Typ und je eine Property mit und ohne Nachbarannotation, Volldokument und Projektion | Attribut vom Nachbarn übernommen | andere |
| A7 | Annotationen wirken als Metadaten (`SPEC-171` Nr. 11 c) | `TestSAPHinweise`: bisher erlaubte Schreibwege bei den vier benannten Annotationen | wegen der Anmerkung den Schreibzugriff abgewiesen | andere |
| A8 | Teilmenge mit Referenzabschluss (`SPEC-171` Nr. 11 b) | `TestSAPReferenzen`: Basis, Assoziation, SCC, doppelte Zugänge, fremder Typ ohne Bezug, erneutes Lesen | zweite transitiv benötigte Deklaration fehlt | andere |
| A9 | Originalattribute auf allen übernommenen Elementen (`SPEC-171` Nr. 11 c) | `TestSAPAttribute`: Namensraum, Präfix, Wert und Rohform je Ebene vor/nach Projektion | Escape im Attribut umkodiert | andere |
| A10 | Geschäftsschlüssel-JSON und Header (`SPEC-198` Nr. 4 b) | `TestSAPAntwort`: unabhängig vorgegebene vollständige JSON-Bytes, Schreibweise von Feld und Hülle, leeres Array und HEAD | Namen als eine Zeichenkette geschrieben | andere |
| A11 | Fehlerfolge und Form (`SPEC-195` Nr. 3, `SPEC-173` Nr. 13) | `TestSAPFormat`: §6-Formatklassen gegen fehlenden Typ, fremdes Workspace und falsch gebildeten Pfad | unbekannter Typ verdrängt Formatpflicht | andere |
| A12 | Portfolge und Abbruch (`SPEC-195` Nr. 9/10, `SPEC-198` Nr. 4 a bis c) | `TestSAPPorts`: S3, S4, S5 und beide S12-Stellen je Weg und Fehlerklasse, Kontextidentität, initialer Abbruch, abgebrochener Strom, ungültige Portargumente und Satzpaare, einmaliges Schließen, alle Folgeports gezählt | zweites Öffnen, Coverage-Aufruf oder versäumtes Schließen | andere |
| A13 | Reguläres Set `Entity` behält Vorrang, Record/Replay und V4 behalten ihren Weg | `TestSAPGrenze`: echtes Set, Modus und Version je Pfad, unverändert aufgezeichnete Bytes | Geschäftsschlüsselpfad verdrängt echten Lookup | andere |
| A14 | Projektionen halten eigenen Zustand (`SPEC-175` Nr. 3) | `TestSAPParallel`: GET und HEAD, Typen und Schlüssel mit verschiedenen Namen und Reihenfolgen unter Race, Haltepunkt am Strom | Antwort übernimmt fremde Schlüsselnamen | nebenläufig |

~~~groessenmarke
basis: 90a7c221559dd844931b573ddecb35401e426ad4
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
pfad: src/hexagon/services/mock/sap_test.go
pfad: src/bootstrap/version.go
pfad: src/bootstrap/version_wahl_test.go
pfad: tests/integration/v2_referenzdienst_test.go
pfad: tests/e2e/stufe_v2_sap_annotationen_test.go
produktcode: 850
fakes: 1
schaetzung: 2180
marke: 3000
~~~

Die Marke zählt alle Einfügungen und Löschungen der Blockpfade seit der Basis, Tests eingeschlossen. Zwei nebenläufige und zwölf andere Zeilen mit einem neuen gemeinsamen Port-Fake für das Paar der Zusatzfähigkeiten und bestehenden übrigen Fakes ergeben bei 850 Produktcodezeilen (URL und AST 110, XML-Auswahl 410, JSON und Port 110, Dienst und Verdrahtung 220) nach `SPEC-128` Nr. 1 die Schätzung 2180 und Marke 3000. Die Rechnung liegt unter der Schnittgrenze von 2223. Die Adapter verwenden nur die Modell- und Portverträge. XML-Strom, JSON-Ausgabe und der gemeinsame Port-Fake werden als unterschiedliche Blockpfade gemessen. Die Positions-, Namens-, Reihenfolge- und Fehlerklassen in §6 sind vor Übergabe je mit kausalem Mutationsbeleg fortzuschreiben. Die gemeinsamen Pfade mit den Zeitscheiben (`query.go`, `url_ast.go`, `mock.go`, `lesen.go`, `fakes_test.go`, `version.go`) werden seriell integriert; vor Implementierung prüft der Planner den tatsächlichen Integrationsstand und setzt die dann geltende Basis. Der Expand-Schreiber hat eigene Pfade.

## 4. Trigger

**Start:** [welle-odata-v2](../done/welle-odata-v2.md) und [`slice-metadata-xml-typen`](../done/slice-metadata-xml-typen.md) in `done/`, Vertrag einschließlich Owner-Entscheidung §6 auf `main`. **Marke:** Planner am 2026-12-30 auf `90a7c221` bestätigt: Schätzung 2180, Marke 3000 nach `SPEC-128` Nr. 1. Die sechs gemeinsamen Pfade bleiben bis zur Aufnahme der Zeitscheiben für SAP gesperrt. Die getrennten Metadatenpfade sind frei.

## 5. Closure-Trigger

DoD vollständig, Review und Verifikation ohne offenes HIGH oder MEDIUM, `make gates` grün, Closure-Notiz mit Lerneintrag in §7.

## 6. Risiken und offene Punkte

- **H3 (Durchsetzung):** entschieden mit dem Bedarf (oben); **Ausgang:** entschieden, Architect 2026-12-03, Beleg open-iam SPEC-507 Nr. 6.
- **Geschäftsschlüssel und JSON-Form** — **Ausgang:** entschieden durch den fachlichen Owner am 2026-12-30. Die in EDMX deklarierten Schlüsselnamen in Reihenfolge als `{"d":{"businessKeys":["key1","key2"]}}` verwenden. `SPEC-171` Nr. 11 a und `SPEC-198` Nr. 4 b bestimmen die Ableitung und die Darstellung.
- **Vertragsabgleich** — **Ausgang:** entschieden durch den Architect am 2026-12-30. `SPEC-198` Nr. 4 bis 4 c bestimmt Medientyp und Ablauf, `SPEC-171` Nr. 11 den Verweisschluss und den Erhalt der Attribute, `SPEC-173` Nr. 13 die V2-Pfade. `SPEC-175` Nr. 3 bindet die Fähigkeit im Satz, `SPEC-195` Nr. 3 und 9 die Portfolge. Vier Randformen sind entschieden. Eine echte Menge `Entity` gewinnt, einmalige Dekodierung vor Auswahl, die volle Ressource bleibt bytegleich, synthetische Metadaten gehen an der Coverage vorbei.

**Raster** (`SPEC-171` Nr. 11, `SPEC-173` Nr. 13, `SPEC-198` Nr. 4 bis 4 c):

| Operation × Argumentart | Entscheidung | Fänger |
|---|---|---|
| `$metadata` × fehlende / leere / doppelte / unbekannte Namen im Pfad | alle Typen / `400` / ein Typ einmal / `404` | A1, A3, A4 |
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
| Typname × doppelt in verschiedenen Schemas / voll qualifiziert / realer Setname `Entity` | `404` / genau der Typ / regulärer Lookup | A4/A13 |
| SAP-Pfad × fehlender Teil / fehlerhafte Dekodierung / ungültige Query / Methode außerhalb von GET und HEAD | URL-Fehlerfolge und Methodenvorrang nach `SPEC-173` Nr. 6 und `SPEC-195` Nr. 3, bestehende Mutation für echte Sets nach `SPEC-192` | A3/A11/A13, auch Pfad × Format × Methode |

## 7. Closure-Notiz

*Wird bei der Closure gefüllt.*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** Berührt ist allein der Default `*`. **Vorgelagert — offene Beobachtungen sichten:** der Planner beim Start (u. a. `BEO-REPO/h3-v2-sap-annotationen-durchsetzung-ohne-entscheidung`). Alle berührten Sub-Areas GF.
