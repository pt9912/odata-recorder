# Slice slice-v2-sap-annotationen: `$metadata` als Atom mit `sap:`-Annotationen, Teilmenge und `Entity('<Name>')`

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese Datei liegt (`open/`, `next/`, `in-progress/`, `done/`); er wechselt nur durch `git mv`, siehe Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.

**Welle:** `welle-odata-v2-hybrid-funktionen` (geplant, Roadmap *Nächste Wellen*); darf als Ausnahme je Slice vor dem Trigger der Welle starten und steht im Bedarf an Schritt 5.

**Bezug:** [LH-FA-17](../../../../spec/lastenheft.md#lh-fa-17--weitere-odata-versionen-kann) Zusage c, `LH-FA-06`, `LH-QA-05`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-171` Nr. 4, 7 und 8 (Annotationen und Schlüssel) · `SPEC-170` Nr. 4 · `SPEC-175` Nr. 4 (Import) · `SPEC-195` Nr. 3 und 9 (Ressourcenwahl, Metadaten) · `SPEC-198` Nr. 4 (Metadatenantwort) · `SPEC-173` (Pfad vor `$metadata`) · `SPEC-172` Nr. 2 (JSON-Hülle) · `LH-FA-17.a`.

**Verantwortlich:** —

**Autor:** pt9912 (Architect-Lauf, Bedarf von open-iam). **Datum:** 2026-12-03.

---

## 1. Ziel und Abgrenzung

**Ziel:** Der Mock liefert `$metadata` eines V2-Dienstes als `application/atom+xml` mit jeder `sap:`-Annotation unverändert, auch für eine Teilmenge der Entitäten (`GET /<E1>,<E2>/$metadata`), und `GET /Entity('<Name>')?$format=JSON` mit den Geschäftsschlüsseln der Entität.

**Bedarf** (Stand [open-iam, SPEC-505 Nr. 4](https://github.com/pt9912/open-iam/blob/7075c365ed1094e8197c089ca92b600cd272529e/spec/specification.md#L22707-L22709) und [SPEC-507 Nr. 6](https://github.com/pt9912/open-iam/blob/7075c365ed1094e8197c089ca92b600cd272529e/spec/specification.md#L22796-L22802)): SPEC-505 Nr. 4 („`GET /odata/v2/<E1>,<E2>,…/$metadata` (allein `application/atom+xml`) mit den Annotationen `sap:required`, `sap:updatable` und `sap:upsertable` und je Entität `GET /odata/v2/Entity('<Name>')?$format=JSON` für die Geschäftsschlüssel“), SPEC-507 Nr. 6 (Prüfung gegen die Metadaten vor dem Schreiben), SF-E2E-009.

**Entscheidungen des Architect** (H3 entschieden, der Bedarf trägt es): Der Mock **setzt `sap:`-Annotationen nicht durch**: der Connector prüft `sap:updatable`, `sap:upsertable` und `sap:required` selbst vor dem ersten Schreiben (SPEC-507 Nr. 6, „Kein schreibender Aufruf“), der Mock nimmt Schreibzugriffe an, die der echte Dienst abwiese; das Handbuch nennt es (`LH-FA-17` Negative c: die Spezifikation führt die Annotationen als nicht durchgesetzt). Das gespeicherte Dokument bleibt byte-gleich (`SPEC-106` Nr. 5); die Antwort trägt `Content-Type: application/atom+xml` an Diensten der Version `2.0`, `application/xml` an Version `4.0` bleibt. Teilmenge: die Namen im Pfad vor `$metadata` wählen Entitätstypen samt ihrer Sets; das Dokument bleibt gültiges EDMX mit allein diesen und den von ihnen referenzierten Typen; unbekannter Name ist ein V2-Fehlerobjekt `404`. `Entity('<Name>')`: ein synthetisches Set, das aus den Metadaten abgeleitet wird (Schlüssel-Properties je Entitätstyp, JSON im Format von V2; Form des Eintrags legt der Vertrag nach dem Muster der Antwort von SAP fest, soweit der Bedarf sie liest: Liste der Schlüsselnamen). Die fachliche Zuordnung dieser Namen und die konkrete JSON-Form entscheidet §6 vor der Umsetzung.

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
| `src/hexagon/services/mock` (`$metadata`), HTTP-Adapter | update | Medientyp je Version, Teilmenge |
| `src/adapters/driven/odata` (Metadaten V2) | update | Teilmenge, Schlüssel je Typ |
| Referenzdienst V2, Handbuch, Kataloge | update | Beleg, Kapitel |

**Zusage · Fänger** (`AGENTS.md` §3.15):

| Zusage | Fänger |
|---|---|
| Jede `sap:`-Annotation bleibt unverändert (Schleife über Typ-, Property-, Set-Ebene) | Test byte-Vergleich; Mutation „Annotation entfernt“ |
| `Content-Type` Atom an V2, unverändert an V4 | Test beide |
| Teilmenge: nur genannte Typen, Referenzen erhalten, unbekannter Name `404`, ein Name, zwei Namen, leerer Name | Test je Form |
| `Entity('<Name>')`: einfacher, zusammengesetzter und geerbter Schlüssel, unbekannter Name, Schreibweise | je Form ein Test mit explizitem Erwartungswert und Reihenfolge, darunter ein Set mit anderem Namen als der Typ |
| Herkunft der Geschäftsschlüssel nach §6 | Je bestätigter Quelle Vergleich gegen unabhängig vorgegebene Namen. Bei Ableitung aus EDMX vertauscht die Mutation die Reihenfolge eines zusammengesetzten Schlüssels, bei abweichenden Geschäftsschlüsseln ersetzt sie diese durch technische Namen. |
| Typ ohne Annotation bleibt ohne Annotation | Test (Boundary c) |
| Nicht durchgesetzt: Schreiben an nicht `updatable` Property wird angenommen und im Handbuch benannt | Test des Ist-Verhaltens |

## 4. Trigger

**Start:** [welle-odata-v2](../done/welle-odata-v2.md) und [`slice-metadata-xml-typen`](../done/slice-metadata-xml-typen.md) in `done/`, Vertrag auf `main`. **Marke:** setzt der Planner nach `SPEC-128` Nr. 1.

## 5. Closure-Trigger

DoD vollständig, Review und Verifikation ohne offenes HIGH oder MEDIUM, `make gates` grün, Closure-Notiz mit Lerneintrag in §7.

## 6. Risiken und offene Punkte

- **H3 (Durchsetzung):** entschieden mit dem Bedarf (oben); **Ausgang:** entschieden, Architect 2026-12-03, Beleg open-iam SPEC-507 Nr. 6.
- **Geschäftsschlüssel und JSON-Form** — **Ausgang:** offen, Adresse fachlicher Owner, dann Architect. Der Verbraucher fordert die Namen, die er bei der Prüfung der Feldzuordnung verwendet. `SPEC-171` Nr. 7 und 8 liefern technische Schlüssel aus `Key/PropertyRef` einschließlich Vererbung. Der Bedarf legt weder die Gleichsetzung mit den Geschäftsschlüsseln noch Feldname und Datentyp der Liste fest. Frage vor Start: Gilt für den Mock die Ableitung aus den effektiven EDMX-Schlüsseln in Deklarationsreihenfolge und die JSON-Form `{"d":{"businessKeys":["key1","key2"]}}`? Falls der SAP-Dienst davon abweicht, entscheidet eine anonymisierte Antwort mit dem zugehörigen Schlüsselabschnitt, woher der Mock die abweichenden Namen bezieht. Die Beispielhülle ist ein Vorschlag. Der Architect verankert die bestätigte Form vor dem Start in der Spezifikation und zieht §1/3/6 nach.
- **Vertragsabgleich auf `cca26df7`** — **Ausgang:** offen, Adresse Architect, vor dem Start. `SPEC-198` Nr. 4 fordert für das volle Dokument bytegleiche Ausgabe und `application/xml`. Den Medientyp für V2 sowie die Abgrenzung der Teilmenge trägt dieselbe Nummer. `SPEC-171` Nr. 4 meldet die Attribute mit Namensraum als Erweiterungen. Das Original aus dem Blob trägt die Annotationen auch an nicht ausgewerteten Stellen. Der Teilmengenvertrag muss deren Erhalt an allen übernommenen Elementen und den Abschluss über Referenzen einschließlich Zyklen festlegen. `SPEC-195` Nr. 3 und 9 ordnen Modellzugriff, Fehler und Portfolge der beiden zusätzlichen Ressourcen ein. `SPEC-173` grenzt die zusätzlichen Pfade gegen reguläre Sets ab.

**Raster** (Ort: der Architect schreibt den Vertragstext vor dem Start in `SPEC-171` und in den Vertrag des Mock zu `$metadata`):

| Operation × Argumentart | Entscheidung | Fänger |
|---|---|---|
| `$metadata` × fehlende / leere / doppelte / unbekannte Namen im Pfad | alle Typen / Fehler / ein Typ einmal / `404` | Test je Form |
| `$metadata` × Namen eines Typs mit Navigation zu einem nicht genannten Typ | Referenz bleibt, der Typ wird mitgeliefert | Test |
| `Entity('<Name>')` × `$format=JSON` fehlt / `$format=xml` | Fehler (nur JSON zugesagt) | Test |
| Typ mit Basistyp und zwei zyklisch navigierenden Typen | jede benötigte Deklaration einmal, Verweise auflösbar | Teilmenge nochmals als EDMX lesen und alle erhaltenen Annotationen je Element vergleichen |
| Record, Replay | Aufzeichnung des Pfades unverändert; Antwort aus der Aufzeichnung | vorhandene Tests |
| Version `4.0` | unverändert | Test |

## 7. Closure-Notiz

*Wird bei der Closure gefüllt.*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** Berührt ist allein der Default `*`. **Vorgelagert — offene Beobachtungen sichten:** der Planner beim Start (u. a. `BEO-REPO/h3-v2-sap-annotationen-durchsetzung-ohne-entscheidung`). Alle berührten Sub-Areas GF.
