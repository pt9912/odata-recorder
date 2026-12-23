# Slice slice-expand-bausteine: Metadaten und Beziehungen der Navigationen bestimmen

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-expand-batch](../welle-expand-batch.md).

**Bezug:** `LH-FA-16`, `LH-RB-01`, [ADR-0001](../../adr/0001-implementierungssprache-go.md), [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-264` Nr. 1–4 (Angaben, Kopien und Bestimmung) · `SPEC-125` Nr. 5, 7, 11, 14 · `SPEC-171` Nr. 6 (Deklarationsmarker von V2) · `SPEC-262`, `SPEC-263` · `SPEC-002` · `ARC-001`, `ARC-004`.
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie.

**Verantwortlich:** pt9912 (Zweig slice-expand-bausteine)

**Autor:** pt9912. **Datum:** 2026-11-28.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Der Metadatenleser der Version 4.0 hält `Partner` und die Referenzbedingungen des `$metadata` fest. Die reine Funktion `model.Beziehungen` bestimmt daraus je Navigation eines bereits geprüften `$expand`-Knotens die Beziehung nach `SPEC-264`. Sie ist direkt aufrufbar. Je gegebener Knoten werden zuerst die vorhandenen Programmfehlerprüfungen einschließlich aller Navigationsnamen durchgeführt. Der Resolver liefert eigene Paarlisten aus den Referenzbedingungen in deren Dokumentreihenfolge. Der gelieferte Testvertrag führt die Attribut- und Listenpositionen einschließlich der 32er-Grenze, die Modellkopien einschließlich leerer Listen und die Eigenschaftszuordnung vom Navigationstyp unabhängig vom gebundenen Zielset-Typ. Die Binding-Auswahl und der Partner verwenden den unveränderten Namen, geprüft auch in den Positionsrastern für mehrere Bindings. Die Typfixture liefert ihre eigenen acht Literaltypen, die Parallel- und Wirkungsproben verwenden denselben konkreten Reader über zwei Fallfunktionen. Die Mutations- und Wirkungsbelege für die zugesagten Klassen, einschließlich nichtleerem Teilergebnis, stehen in §3. Das Binary weist `$expand` weiterhin mit `501` ab.

**Übernimmt** (Schnitt von [`slice-expand-ausfuehrung`](../open/slice-expand-ausfuehrung.md), `AGENTS.md` §3.13) die Angaben `Partner` und `Bedingungen`, deren Kopien und `model.Beziehungen` nach `SPEC-264` Nr. 1–4, A1–A12 und G1/G2, einschließlich der Bestimmung einer Navigation ohne `NavigationBinding` (Sendung von `slice-expand-validator` an den Geber). Im V2-Leser bleibt der vorhandene Marker `ReferenzbedingungDeklariert` unabhängig erhalten; die neuen Angaben bleiben bis zur W8-Modelllieferung leer.

**Sendung:** [`slice-expand-ausfuehrung`](../open/slice-expand-ausfuehrung.md) nimmt die gelieferte Dreier-Signatur von `model.Beziehungen`, `model.Beziehung`/`model.BeziehungsPaar` und Paar-/Rang-Vertrag in §1 an, dort C3. Die V2-Datenbasis [`slice-v2-datenbasis-ohne-bedingung`](../open/slice-v2-datenbasis-ohne-bedingung.md) nimmt die reine Modellfunktion, V4-Paar-/Binding-/Rang-Fänger und den V2-Deklarationsmarker an, ergänzt später die gebundene zweite Datenbasis nach `SPEC-264` Nr. 5. [`slice-v2-expand-bausteine`](../open/slice-v2-expand-bausteine.md) nimmt die V2-Weiterführung des Lesers und Resolvers samt A5 an. Die V4-Fälle bleiben gültig.

**Schnitt:** [`slice-expand-schreiber`](../open/slice-expand-schreiber.md) nimmt von diesem Plan B1–B9/G3, den Ausgabe-Wert und den Serializer-Contract-Test an. Die Kopierpflicht B-Paging nimmt B vom zuerst gestarteten Snapshot-Slice an. Die beiden direkten Lieferungen sind unabhängig: der Schreiber benötigt Name, Target und Collection der bereits vorhandenen Navigationen, die Beziehungsfunktion verarbeitet allein Modell und geprüften Knoten (§4). Bei späterer V4-/W8-Ausführung werden beide verwendet.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Ausführen im Mock (`SPEC-265`), Root-Einhängung, Fehlerabbildung, Datenprüfung, HTTP-Antwort, Fixtures und Handbuch — [`slice-expand-ausfuehrung`](../open/slice-expand-ausfuehrung.md) (dessen §1 und DoD tragen es).
- Erweiterungswert und Ausgabe eingebetteter Entities (`SPEC-266`, B1–B9/G3) — [`slice-expand-schreiber`](../open/slice-expand-schreiber.md), dessen §1 und DoD nehmen sie an.
- Parser und Validator von `$expand` — `slice-expand-parser`, `slice-expand-validator` liegen in `done/`; dieser Slice liest den geprüften Knoten.
- Import, Entity-State, Schema, Snapshots — die Datenbasis aus Referenzbedingungen ändert keinen davon (`SPEC-264` Nr. 1); zweite V2-Datenbasis beim oben genannten W9-Nehmer.
- Normalisierte V2-Rollenangaben — [`slice-v2-expand-bausteine`](../open/slice-v2-expand-bausteine.md); der V2-Reader erhält bis dahin die bestehende Form.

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

- [ ] Beziehungen (`SPEC-264`, `LH-RB-01`): Angaben `Partner` und `Bedingungen` im Leser der Version 4.0 samt Kopien, der Leser der Version 2.0 setzt sie vor W8 nicht und bewahrt den vorhandenen Marker, `model.Beziehungen` mit Ergebnis und Fehlern (Zeilen A1 bis A12).
- [ ] `make gates` grün.
- [ ] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [ ] Unabhängige Verifikation nach dem Review, Report unter `docs/reviews/`, kein offenes HIGH oder MEDIUM.
- [ ] Doku-Update, falls ein öffentlicher Vertrag berührt ist. Ein Handbuch-Kapitel entsteht nicht (das Binary antwortet unverändert, kein neuer Code, Schlüssel oder Befehl); §7 nennt das, und das Kataloge-Gate ist grün.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register (`../observations/`) fortgeschrieben — neues Verzeichnis `BEO-<KUERZEL>/<slug>/` oder eine weitere Datei in dessen `evidence/`; **kein Zaehler wird gesetzt**, er folgt aus den Dateien. Keine Beobachtung angefallen ist ebenfalls eine Antwort und wird in §7 notiert.
- [ ] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [ ] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen — im Repo **ohne** Wellen-Betrieb hier geprüft, im Repo **mit** Wellen von der nächsten Welle-Closure (auch für Slices ohne Wellen-Zugehörigkeit).

## 3. Plan (vor Code)

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8,
nicht die Antwort: Pfad-Berührung ist nicht hinreichend, und eine
Aussagen-Berührung steht hier gar nicht.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/hexagon/model/service_model.go` und `service_model_test.go` | update | Partner, Bedingungen, Referenzbedingung, Kopien, Marker (A5) |
| `src/hexagon/model/beziehung.go` und `beziehung_test.go` | neu | reiner Resolver mit Typen und Fängern, A6–A12/G1/G2 |
| `src/adapters/driven/odata/csdl/{dokument,elemente,aufloesen}.go` | update | Leser der Version 4.0 hält die Angaben fest, ohne neue Funde (A1–A4) |
| `src/hexagon/ports/outbound/outboundtest/metadata_codec_{expand,vertrag,funde}.go` | neu / update | bestehender Vertrag des MetadataCodec, neue Felder und gemeinsame Leserinstanz (A1–A4/A12) |
| `src/hexagon/ports/outbound/outboundtest/metadata_codec_v2_assoziation.go`, `src/adapters/driven/odata/csdlv2/linkbedingung_test.go` | update | vollständiger V2-Modellvergleich und bestehender Deklarationsmarker (A5) |

**Bestehende Tests, die mitziehen** (auf `aa6800c7` erneut geprüft): `model.NavigationProperty` ist mit dem Listenfeld nicht mehr vergleichbar; `metadata_codec_v2_assoziation.go` vergleicht zwei Listen davon mit `slices.Equal`. Die Anpassung prüft die ganze Form einschließlich Marker und neuer Felder mindestens so streng wie vorher (`BEO-REPO/anpassung-eines-bestehenden-tests-lockert-seinen-faenger`). Bricht eine weitere Testdatei, trägt der Plan sie vor Änderung mit Grund in den Block ein. Die bisherigen I2/I3 des MetadataCodec bleiben erhalten; A12 führt die neuen Werte mit derselben konkreten Leserinstanz und zwei unterschiedlichen Streams.

**Wiederverwendung:** Der bestehende `konstrukt`-Pfad liefert den unveränderten Fund und opaken Inhalt jedes `ReferentialConstraint`; allein der direkte EDM-Kindfall an der Navigation übernimmt zwei Attributwerte. Der bestehende `attr`-Zugriff liefert Werte ohne Namensraum. Der Resolver prüft die ganze Eingabe über `PruefeExpand`, bildet dessen Fehler nach `SPEC-264` Nr. 4 als Programmfehler ab und verwendet die vorhandenen Modellzugriffe und `Property.Unterstuetzt`. Die Paare entstehen in einer eigenen Liste. Die Contract-Helfer erzeugen die Attribut-, Strukturpositions- und Längenfälle je über eine eigene Fallfunktion; alle Achsen und Orakel bleiben vollständig. Die Vertragsgrenze von 32 wird in den CSDL-Fängern an allen Längen bis 65 geführt; die Auflösung verwendet Eigenschaften des deklarierten Typs der Navigation. Alle Ergebniswege lassen die vollständigen Modell- und Knotenargumente unverändert. `kopieTyp` kopiert auch die innere Bedingungsliste unter Erhalt des nil-Nullwertes; der V2-Marker bleibt ein eigenständiges Feld.

**Entscheidungen zum Vertrag:** Datenbasis aus Referenzbedingungen (`SPEC-264` Nr. 1), eigene Bedingungen bei Singular, Partner-Bedingungen bei Collection, eindeutiges Binding und Rang nach Nr. 3/4; Kopien und V2-Marker nach Nr. 2. Kein neuer Fehlercode.

**Tabelle *Zusage · Fänger*** (`AGENTS.md` §3.15; Nummern des ungeschnittenen Plans, A1–A12 und G1/G2; Orakel und Fixture-Modell unabhängig von der Funktion):

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| A1 | `Partner` steht unverändert im Modell, auch mit Pfad oder Leerraum, ohne Attribut `""`, auch an der geerbten Navigation (`SPEC-264` Nr. 2 a, e) | `TestVertrag/NavigationPartner` über den Vertrag des `MetadataCodec`: 9 Attributformen (fehlend, leer, Wert, Leerraum, Pfad, andere Groß-/Kleinschreibung, XML-Entity und Unicode, fremder Namensraum allein/neben eigener Angabe) × deklarierter Typ und zwei geerbte Typen über beide Modellzugriffe. Exakter Nachbar und Fundfolge. | `Partner` wird nicht oder getrimmt gesetzt | andere |
| A2 | Je `ReferentialConstraint` im Namensraum `edm` ein Paar in Dokument-Reihenfolge, fehlendes Attribut `""`; fremder Namensraum, andere Stelle und Inhalt des Elements ungelesen (`SPEC-264` Nr. 2 b) | `TestVertrag/NavigationBedingungen`: 0 bis 32 Elemente, alle 528 Positionen der Listen von 1 bis 32 × beide neun Attributformen unabhängig; 42.769 Dokumente einschließlich leerer Kinderliste. Alle 12 bestehenden Strukturpositionen × vier Namensräume (EDM, EDMX, fremd, leer), drei opake Hüllenformen, Nachbar und Fundfolge. | Nur das erste Element wird übernommen | andere |
| A3 | 32 Elemente stehen, 33 ergeben eine leere Liste (`SPEC-264` Nr. 2 c) | `TestVertrag/NavigationBedingungenGrenze`: 0 bis 65 direkte EDM-Kinder; je Größe Grundfall, fremder/EDMX/leerer Namensraum an jeder Zwischenposition und verschachteltes Kind an jeder vorhandenen Position, 8844 Dokumente. Eindeutige Fundfolge je Kind und Nachbar. | `>` wird `>=` | andere |
| A4 | Die Angaben lehnen kein Dokument ab und ändern den Bericht nicht (`SPEC-264` Nr. 2 d) | `TestVertrag/NavigationBedingungenBericht`: gültige Fundfolge in A1–A3 unabhängig erwartet, 9 × 9 × 9 = 729 Dokumente mit vorheriger nicht auflösbarer Property und allen Attributformen. Nullmodell, Nullbericht, ursprünglicher Fehlerort. | Der Fund `konstrukt` entfällt für gelesene Bedingungen | andere |
| A5 | Konstruktor und Zugriffe liefern Kopien; der Leser der Version 2.0 setzt beide Angaben vor W8 nicht, sein Deklarationsmarker bleibt erhalten (`SPEC-264` Nr. 2 e, f) | `TestModellBedingungenKopie` über Konstruktor, EntityTypes und EntityType, 33 Listengrößen 0–32, jede Position plus Partner/Marker je zwei Typen und Navigationen (6732 Fälle), Modell und frühere Ergebnisse; zusätzlich beide leeren direkten Listenformen nil und nicht-nil an Konstruktor und beiden Zugriffen. `TestLinkbedingungKeineReferenzangaben` und bestehende V2-Markerfälle einschließlich geerbter Navigationen, 120 zusätzliche V2-Dokumente mit neuen Rohangaben. Vollständiger DeepEqual-Modellvergleich in `zeileV2N2`. | `kopieTyp` kopiert `Bedingungen` flach | andere |
| A6 | Navigation auf eine Entity: Paare aus eigenen Bedingungen, `Ziel` genau die Schlüssel des Zieltyps, auch zusammengesetzt und in anderer Reihenfolge, auch Selbstbezug und abgeleitetes Zielset (`SPEC-264` Nr. 3 a, b, 4) | `TestBeziehungenEntity`: G1 über 1–32 Schlüsselteile × Ordnungsachsen × selbst/fremd und Zielsettyp genau/abgeleitet, 44008 Fälle. Erwartete Paare unabhängig gebildet, getrennte Quell-/Ziel-Schlüsselnamen (Q/Z) außer beim Selbstbezug, damit die Wahl der falschen Schlüsselmenge unterscheidbar ist. | `Quelle` und `Ziel` vertauscht | andere |
| A7 | Navigation auf eine Collection: Paare aus den Bedingungen des `Partner`, `Partner.Target` gleich *T* oder Basistyp, Bedingungen an *N* ungelesen (`SPEC-264` Nr. 3 c) | `TestBeziehungenCollection`: dieselben Achsen zusätzlich Partnerziel T/Basistyp, 88016 Fälle; eigene Bedingungen von N absichtlich untauglich und ungelesen. Quell-/Ziel-Schlüsselnamen in getrennten Typen unterscheiden sich. | Die Paare stammen aus *N* statt aus *P* | andere |
| A8 | Zielmenge nur über genau ein Binding auf ein Entity-Set passenden Typs, sonst `501` (`SPEC-264` Nr. 3 a) | `TestBeziehungenBinding`: kein, zwei gleiche, zwei verschiedene, `Singleton`, unbekanntes Set, fremder Typ, Basistyp des Ziels, abgeleiteter Typ, Typkette einschließlich Zyklus/fehlendem Typ, Pfad mit Cast, Ziel ohne Prefix, letzter Slash einschließlich mehrstufiger Pfade, nicht passende Nachbarbindungen. Fünf byteverschiedene Namensformen (Groß-/Kleinschreibung, voran-/nachgestellter ASCII- und NBSP-Leerraum) je Binding-Set/Pfad/Target, Zielset-Typ, N.Target, Gleichheit zweier tatsächlich vorhandener Typnamen und Basistypweg; 70 Namensfälle in beiden Richtungen. `TestBeziehungenBindingPositionen`: Größen 0–32, je Richtung drei nicht passende Selektorformen (nur Set, nur Pfad oder beide verschieden), jeder Einzelplatz und alle Positionspaare bei genau zwei passenden Bindings (gleiches Ziel oder ein abweichendes in beiden Ordnungen), jede weitere passende Anzahl 3–n in aufsteigender Belegung. 104364 Aufrufe, getrenntes Rück-Binding bei Collection | Ohne Binding gilt das einzige Set des Zieltyps | andere |
| A9 | Jede untaugliche Bedingung ist `501`: keine, zu wenige, zu viele, doppelter Schlüssel, unbekannte, nicht unterstützte oder verschieden typisierte Property (`SPEC-264` Nr. 3 b, d) | `TestBeziehungenUntauglich`: Schleife über Anzahllängen 1–32, alle 528 Positionen, 5456 Duplikatpaare je Richtung, sieben Attributwerte beider Seiten (fehlend, fremd und die fünf byteverschiedenen Namensformen aus A8), Nichtschlüssel als Schlüssel. Typgleichheit isoliert auch beim doppelten Schlüssel. Bei maximaler Liste an jeder Position 8×8 unterstützte Typarten aus lokal erzeugter unabhängiger Literalliste einschließlich Gleichheit und unveränderter Nullable-/Versatzunterschiede, alle 30 nicht unterstützten und fremden Typformen je Quelle/Ziel/beide. Zulässige wiederholte Nichtschlüssel-Property, N.Target statt Zielset-Kindtyp (Kind allein trägt die Property; bei Singular der direkte Modellwert mit unauflösbarem Schlüssel, bei Collection die Nichtschlüssel-Property) und V2-Marker mit/ohne taugliche Paare. | Gleichheit der Schlüsselmenge wird Teilmenge | andere |
| A10 | Jeder untaugliche `Partner` ist `501`: leer, mit `/`, unbekannt, Collection, anderes `Target`, ohne Bedingung, widersprechendes Binding; ohne Binding des Partners gültig (`SPEC-264` Nr. 3 c) | `TestBeziehungenPartnerUntauglich`: Bindung von P 0, 1, 2 passend, je widersprechende Form; zusätzlich abgeleitetes Partnerziel als untauglich, zweistufiger Basistyp gültig, Partner allein auf Zielset-Kind unzulässig; fehlender, abweichender und gleicher Rück-Partner von P bei sonst gültiger Beziehung. Fünf Namensformen gemäß A8 an N.Partner, P.Target und Rück-Binding-Target sowie als nicht passende Rück-Binding-Set-/Pfad-Nachbarn (25 Fälle). Rück-Binding-Target ohne Prefix, mehrstufig, leer und endender Slash. `TestBeziehungenPartnerBindingPositionen`: Größen 0–32 passender Rück-Bindings, jede Stelle des Vorwärts-Bindings, jeder einzelne Widerspruch und jeder Zwischenraum je drei nicht passende Selektorformen (51799 Aufrufe) | Die Prüfung des Bindings von *P* entfällt | andere |
| A11 | Das erste nicht auflösbare Element entscheidet mit `ExpandFehler` `navigation_nicht_unterstuetzt`; Programmfehler sind `ErrUngueltig` und gehen jedem nicht auflösbaren Element vor, auch einem früheren; Argumente bleiben unverändert (`SPEC-264` Nr. 4) | `TestBeziehungenFehler`: jede Listengröße 1–32, 528 Einzelpositionen je Verstoßart, alle 5456 möglichen Positionspaare in beiden Ordnungen für zwei nicht auflösbare Elemente, Programmfehler je Art (leer, Stern, unbekannt, strukturelle Property, doppelt) je Paar × vier stellvertretende fachliche Fehlerklassen. Doppelname an zwei weiteren Positionen und fachlicher Verstoß an dritter, jede Positionsdreiermenge und Rangfolge. Gültige Ergebnisordnung je Identität/Transposition/Umkehrung, direkter 33er-Knoten mit Programmfehlerkontrolle; offene/abgeleitete Nav-Namen, Set-/Typfehler einschließlich der fünf Namensformen nach A8 und je zwei byteverschiedene gültige direkte Modellnamen mit unterschiedlichen Paaren in beiden URL-Reihenfolgen (fünf Namensformen). `TestBeziehungenArgumenteUnveraendert` führt zusätzlich je Richtung alle elf Erfolgs-/Fehlerformen und vergleicht den ganzen Modellwert einschließlich eigener Namensräume, Typen, Sets, Bindings und Indizes sowie den Knoten mit getrennt konstruiertem Wert. Der intern zuerst geprüfte der zwei fachlich gleichartigen Verstöße ist am identischen Rückgabewert nicht unterscheidbar (§6). | Das Ergebnis lässt das untaugliche Element aus · Der Programmfehler wird erst beim Erreichen seines Elements festgestellt | andere |
| A12 | Gemeinsamer CSDL-Leser liest unabhängige Eingaben gleichzeitig, eigene Berichte und Modellwerte; Resolver verwendet ausschließlich seine Argumente (`SPEC-125` Nr. 14, `SPEC-264` Nr. 4) | `TestVertrag/NavigationGleichzeitig/Wirkung`: derselbe Leser, erster Strom nach verarbeitetem Constraint vor nächstem Read am vorhandenen Teilreader gehalten, zweite Lesung mit anderen Partner-/Bedingungswerten sowie einem vor dem Haltepunkt unterschiedlichen Attributfund und nachfolgender Annotation; beide Modelle und Berichte unabhängig, die Fallfunktion `navGleichzeitigWirkung` trägt den Haltepunkt. `Parallel` mit 16 × 16 Aufrufen derselben Instanz durch `navGleichzeitigParallel`. Die erwarteten Erweiterungsfunde am einzigen Ort `navOrt` bleiben gleich. `TestBeziehungenEigenstaendig` zurückgehaltenes Paarergebnis bei zweitem Aufruf mit anderem Modell/anderer Richtung, Änderungen an fremder Ausgabe. `TestBeziehungenArgumenteUnveraendert` kontrolliert alle Rückgabewege und alle Modell-/Knotenfelder, auch bei Fehlern. `TestBeziehungenParallel` acht × 16 Aufrufe mit unterschiedlichen Argumenten. Geteilten Bedingungs- und Berichtspuffer des Readers sowie Paarpuffer des Resolvers kausal prüfen. | Geteilte Leseliste oder Paarpuffer; Race-Prozess einzeln und Wirkungs-Fänger ohne Detektor rot in jedem der 20 Läufe | nebenläufig |
| G1 | Prüfgrenze zur unbeschränkten Menge möglicher Modellkonfigurationen und Ordnungen (`SPEC-264` Nr. 3) | A6/A7: 1 bis 32 Teile je Richtung; je Achse Identität, alle Transpositionen, Umkehrung, unabhängige zweite Ordnung identisch; verbleibende Permutationen und Modelle in §6 | Akzeptiertes Negativ: dort benannte ungeführte Klasse | andere |
| G2 | Keine zusätzliche Rückprüfung des Partners von P (`SPEC-264` Nr. 3 c, Ungeprüft) | A10: fehlender und widersprechender Rück-Partner bei ansonsten gültiger Beziehung | Akzeptiertes Negativ: keine Validierung gegenseitiger Partnerangaben; §6 | andere |

**Enge Ausgangsprobe** (Implementer, 2026-12-22): sauberer Commit `271b070e5c05f826cacf520a6639e61444044723`, Tree `f189fe261cde4dab2acd403ae9e900d9e9e19373`, Archiv-SHA256 `23de12acd2316e007b803e87157c7bb223eaa9dc0951c97891b41d5b3638c9a8`. Docker-Testimage `sha256:5781c021f0282006915b256206b20bf24b907ba68916a777682408a6a8490cb3`, archivierte Quellen per `docker cp`, Netzwerk aus, kein Mount, systemd-Scope CPU400%/RAM4 GiB/kein Swap unter Rechner-Sperre. Vier Prozesse: Modell `^(TestBeziehungen|TestModellBedingungenKopie|TestServiceModel)` 23,868 s, CSDL `^TestVertrag$/^(Navigation|G2|I3)` 0,455 s, V2 `^TestLinkbedingung` 0,047 s und `^TestVertrag$/^N2` 0,006 s, alle Exit 0. Hostlast 21.59/16.68/16.67 vor und 25.99/18.45/17.27 nach dem Lauf, Log `/tmp/expand-bausteine-null-271b070e.log`, SHA256 `081a76d680e48d51a64539f4a1dc5937ab78582130e0f07361d0394a694935b2`. Das ist ein Ausgangssensor, keine Laufzeitvergleichsaussage. Das vollständige Attribut-Positionsraster bis 32, Längenraster bis 65 und die Trennung der Eigenschaften des Zielset-Kindtyps werden in der Mutations-Nullphase auf dem tatsächlichen Lieferstand ausgeführt.

**Lint-Ausgangssensor** (Implementer, 2026-12-22): `make lint` auf sauberem `b22e469a714e67dee840364de0aff35a68412c3e` / Tree `fb1167689a74e8c202d2b6c5f5bef4bac65202fa` im Scope CPU400%/RAM4 GiB unter Rechner-Sperre mit begrenztem Builder. Exit 2, drei Befunde: `bezEDM` Testglobal (`gochecknoglobals`), `testNavigationGleichzeitig` 24 bei Grenze 20 (`gocognit`), unveränderlicher Ort-Parameter von `navErweiterung` (`unparam`). Hostlast 17.63/15.28/16.79 vorher, 16.21/15.46/16.74 nachher; Log `/tmp/expand-bausteine-preflight-b22e469a.log`, SHA256 `3dc94d2bb90dd9fce0eaa7281b376a3c6726a435330284f6a222dd8f50f0469b`, Messende 23:30:08. Der Preflight endete nach Lint; die vorbereitete Unit- und Race-Nullprobe lief auf diesem Stand nicht. Der zugehörige Fix erzeugt die gleiche Typ-Literalliste lokal, erhält beide Gleichzeitigkeitsteiltests mit derselben Instanz und denselben Haltepunkt-/Prüfoperationen in eigenen Fallfunktionen und verwendet den konstanten tatsächlichen Fundort. Sämtliche Mutationsvarianten sind für den korrigierten Stand erneut eingefroren und auszuführen.

**Korrigierter enger Sensor und Zeitindikatoren** (Implementer, 2026-12-22): sauberer Commit `4f2e396842c4cca829ee5fe78fedd04573079b10`, Tree `dab58f44a9f6bc8a92dcd2919b925ba51e6ec3e5`, Archiv SHA256 `98f615eb85776fdb7e1de09ffbf3d2b82538f08916fb8e66ba66be72ea3d7649`. `make lint` Exit 0, sämtliche Module 0 Befunde. Vollständige Nullprobe der A-Fänger: Modell 13,064 s, CSDL 6,592 s, V2-Marker 0,034 s, V2-N2 0,004 s (je ein `go test`-Prozess). Mit Race-Detektor Modell 98,360 s und CSDL 56,361 s, je ein Prozess, beide Exit 0. Die Zeitwerte sind einzelne Paketindikatoren bei protokollierter Last, keine Vergleichsaussage. Systemd CPU400%/RAM4 GiB/kein Swap, begrenzter Builder und Container, Netzwerk aus, kein schreibbarer Mount, archivierte Quellen per `docker cp`. Testimage `sha256:1327cfc28c51d52c6047147d2bd543bac6a845e53c8b9b447ac9a6a420709275`, Race-Image `sha256:4dad9e7141225d498792fa3070f14d1ab0c77af6022e9776dc1c6cf452c5d78e`. Hostlast vor Lint 28.84/21.17/18.48, nach Race 11.26/15.54/16.89, Messende 23:41:52. Gesamt Exit 0, Log `/tmp/expand-bausteine-preflight-4f2e3968.log`, SHA256 `6cf4c60efe80403a564ecdb7b9865f39b085e0cf1d4da17d7227b11e4c949847`.

**Kausale Unit- und Wirkungsproben** (Implementer, 2026-12-22, 23:42–23:49): gleicher sauberer Commit, Archiv und Testimage; 131 adressierte Prozesse mit 122 unterschiedlichen Quellvarianten, sechs in der Containerkopie mutierte Quellpfade. Manifest SHA256 `10cc7b80adcfb5063c902ecc7278e8854d02e7e9c082d470d152e2d7338a40e6`; alle Originale einzeln bytegleich zum Archiv. Alle 128 einfach ausgeführten gezielten Tests waren 1/1 rot, alle drei Wirkungsproben jeweils 20/20 rot in je einem Prozess. Keine Aufbau-/Compile-Rotdiagnose. Alle 131 Quellhashpaare und vollständiger Quellbaum vor und nach jedem Prozess geprüft und restauriert, Gesamthash `dba3abc657cd22d6b423f2e92645f0b5f1c069b001d636891d98e694800be0e3` vor und nach der Serie gleich. Vier Nullprozesse vor und vier nach der Serie, jeweils sämtliche grün: Modell 11,693/13,023 s, CSDL 5,351/7,299 s, V2-Marker 0,027/0,042 s, V2-N2 0,003/0,007 s. Hostlast vor 9.10/14.61/16.54, nach 13.29/12.85/14.99; je 131 Prozessstarts und -enden mit Lastbereichen 8.10–13.26/12.47–14.03/14.93–16.29 vollständig protokolliert. Messende 23:48:56, Gesamt Exit 0, Log `/tmp/expand-bausteine-mutationen-unit-4f2e3968.log`, SHA256 `bb57e25e942eee1520eb0c8a5a2221c9c60e8b84e380d568b9e419ccdb85cc38`; Einzeldiagnosen-SHA256 `ebfa3b3e2c24f94dc6710cd3e1a41b5bf4f818557d1ca6103b25d0e0fa3f96be`. Die Tabelle benennt 130 kausal hinreichende adressierte Erstproben; `A11-Teilergebnis` ist gesondert bezeichnet, seine Erstdiagnose war eine leere nicht-nil Liste bei unverändertem E6001. Die zusätzliche isolierte Variante liefert bei `len(out)>0` tatsächlich den gültigen früheren Eintrag aus und schließt genau diese Zusage mit kausaler Rotdiagnose (unten).

| Zusage | Mutationen (jeweils Kennung der Zusage vor dem aufgelisteten Namen) | Roter Fänger, Beschädigung | Rate je Variante |
|---|---|---|---|
| A1 | `Partner-fehlt`, `Partner-Trim`, `Partner-Namespaced`, `Partner-nur-eigene-Nav` | `TestVertrag/NavigationPartner`, fehlende, veränderte oder fremde Partnerangabe bzw. Verlust der geerbten Angabe | 4 × 1/1, je ein Prozess |
| A2 | `nur-erster-Constraint`, `Constraint-Reihenfolge`, `Property-fehlt`, `ReferencedProperty-fehlt`, `Property-Trim`, `ReferencedProperty-Trim`, `leere-Attribute-weg`, `EDMX-Constraint`, `fremder-Constraint`, `opaker-Nachfahre`, `Attribute-fremdes-Namespace` | `TestVertrag/NavigationBedingungen`, falsche Anzahl, Reihenfolge, Attributwerte oder fremde/verschachtelte Liste | 11 × 1/1, je ein Prozess |
| A3 | `Grenze-32-ausgeschlossen`, `Praefix-trotz-Ueberlauf`, `Zaehler-nach-Ueberlauf`, `EDMX-zaehlt-mit` | `TestVertrag/NavigationBedingungenGrenze`, 32er-Liste fehlt oder Liste jenseits der Grenze ist belegt | 4 × 1/1, je ein Prozess |
| A4 | `Constraint-Fund-weg` | `TestVertrag/NavigationBedingungen`, fehlende Konstrukt-Funde | 1 × 1/1, je ein Prozess |
| A4 | `Zusaetzliche-Regel-verdeckt-Fehler` | `TestVertrag/NavigationBedingungenBericht`, statt nicht_aufloesbar am eigentlichen Property-Typ wird struktur an N gemeldet | 1 × 1/1, je ein Prozess |
| A4 | `Fundreihenfolge` | `TestVertrag/NavigationBedingungenGrenze`, Attribut- und Konstrukt-Fund vertauscht | 1 × 1/1, je ein Prozess |
| A4 | `Partner-Fund` | `TestVertrag/NavigationPartner`, zusätzlicher Partner-Fund | 1 × 1/1, je ein Prozess |
| A5 | `V2-Marker-verloren` | `TestLinkbedingungDeklaration`, Deklarationsmarker verloren | 1 × 1/1, je ein Prozess |
| A5 | `V2-Partner-vor-W8`, `V2-Bedingungen-vor-W8` | `TestLinkbedingungKeineReferenzangaben`, unerlaubte neue V2-Angaben | 2 × 1/1, je ein Prozess |
| A5 | `Konstruktor-Innenliste-flach`, `EntityTypes-Innenliste-flach`, `EntityType-Innenliste-flach`, `Marker-in-Kopie-verloren`, `nil-wird-Leerliste`, `Leerliste-wird-nil` | `TestModellBedingungenKopie`, Alias an jeweiligem Zugriff, Marker oder nil-/Leerlistenform verändert | 6 × 1/1, je ein Prozess |
| A5 | `V2-vollstaendige-Equality` | `TestVertrag/N2*`, abweichende vollständige V2-Form | 1 × 1/1, je ein Prozess |
| A6/G1 | `Quelle-Ziel-vertauscht`, `falsche-Schluesselmenge`, `Bedingungsreihenfolge` | `TestBeziehungenEntity`, gültige Beziehung abgewiesen oder Paarfolge umgekehrt | 3 × 1/1, je ein Prozess |
| A7/G1 | `ohne-Umkehrung`, `N-statt-P`, `falsche-Schluesselmenge`, `Bedingungsreihenfolge` | `TestBeziehungenCollection`, gültige Beziehung abgewiesen oder Paarfolge umgekehrt | 4 × 1/1, je ein Prozess |
| A8 | `Binding-Fallback`, `mehrere-Bindings`, `Set-nicht-geprueft`, `Path-nicht-geprueft`, `Set-Casefold`, `Path-Casefold`, `erster-Slash`, `unbekanntes-Zielset`, `nur-exakter-Typ`, `Typ-nicht-geprueft`, `Basistyp-statt-Ableitung`, `Zyklus-akzeptiert`, `Basis-fehlt`, `Set-Trim`, `Path-Trim`, `Target-Trim`, `Typname-Casefold`, `Typname-Trim`, `Zielsettyp-Trim`, `Basistyp-Trim`, `Zielset-Casefold`, `Zielsettyp-Casefold`, `Basistyp-Casefold` | `TestBeziehungenBinding`, falsches Set/Binding/Typ akzeptiert oder gültiges Ziel abgewiesen | 23 × 1/1, je ein Prozess |
| A8 | `nur-erste-zwei-Positionen`, `drei-oder-mehr-erlaubt` | `TestBeziehungenBindingPositionen`, mehrere Bindings akzeptiert | 2 × 1/1, je ein Prozess |
| A9 | `Anzahl-ungueltig-weg`, `doppelter-Schluessel`, `fremder-Schluessel`, `Quelle-fehlt`, `Ziel-fehlt`, `Property-Casefold`, `Property-Trim`, `nicht-unterstuetzte-Typen`, `verschiedene-EDM-Typen`, `Nullable-zusaetzlich`, `Versatz-zusaetzlich`, `Zielsettyp-statt-N-Target`, `V2-Marker-als-Fallback` | `TestBeziehungenUntauglich`, falsche Paar-/Schlüsselmenge oder untaugliche Properties angenommen, zulässige Facetten abgewiesen | 13 × 1/1, je ein Prozess |
| A10 | `nur-erste-drei-Positionen`, `drei-passende-unzulaessig` | `TestBeziehungenPartnerBindingPositionen`, späterer Widerspruch angenommen oder drei passende Rück-Bindings abgewiesen | 2 × 1/1, je ein Prozess |
| A10 | `Partner-Pfad-Aufloesen`, `Partner-Fallback`, `Partner-Casefold`, `Partner-Collection`, `Partner-Target`, `Partner-nur-exakter-Typ`, `Partner-vom-Zielset-Kind`, `Rueckbinding-ignoriert`, `Rueckbinding-nur-erster`, `Rueckbinding-Pflicht`, `Rueckbinding-doppelt-passend`, `Rueckbinding-Set-weg`, `Rueckbinding-Path-weg`, `Partner-Trim`, `Partnerziel-Casefold`, `Partnerziel-Trim`, `Rueckbinding-Set-Casefold`, `Rueckbinding-Set-Trim`, `Rueckbinding-Path-Casefold`, `Rueckbinding-Path-Trim`, `Rueckbinding-Target-Casefold`, `Rueckbinding-Target-Trim`, `Rueckbinding-erster-Slash` | `TestBeziehungenPartnerUntauglich`, untauglicher Partner oder widersprechende Bindung angenommen bzw. gültige Partner-/Rück-Bindungen abgewiesen | 23 × 1/1, je ein Prozess |
| A11 | `Knoten-veraendert-Erfolg`, `Knoten-veraendert-fachlicher-Fehler`, `Knoten-veraendert-Set-Fehler`, `Knoten-veraendert-Typ-Fehler`, `Knoten-veraendert-Knoten-Fehler` | `TestBeziehungenArgumenteUnveraendert`, Knoten oder Modell verändert an Erfolg/fachlichem Fehler/Set-/Typ-/Knoten-Programmfehler | 5 × 1/1, je ein Prozess |
| A11 | `Programmfehler-verspaetet`, `untaugliches-Element-auslassen`, `Falsche-Ursache`, `Ergebnisreihenfolge`, `Navigation-Casefold`, `Set-Programmfehler`, `Typ-Programmfehler`, `Navigation-Trim`, `Set-Trim`, `Typ-Trim`, `Set-Casefold`, `Typ-Casefold` | `TestBeziehungenFehler`, falscher Rang, fehlerfreie Teilannahme, Fehlerwert, Reihenfolge oder falscher Name | 12 × 1/1, je ein Prozess |
| A12 | `Modell-veraendert-Namespaces`, `Modell-veraendert-Typen`, `Modell-veraendert-Typindex`, `Modell-veraendert-Sets`, `Modell-veraendert-Setindex`, `Modell-veraendert-Bindings` | `TestBeziehungenArgumenteUnveraendert`, Modellwert verändert (Namensräume, Typen, Typindex, Sets, Setindex, Bindings) | 6 × 1/1, je ein Prozess |
| A12 | `geteilter-Paarpuffer` | `TestBeziehungenEigenstaendig`, früheres Paarergebnis nach zweitem Resolveraufruf überschrieben | 1 × 20/20, je ein Prozess |
| A12 | `geteilter-Bedingungspuffer`, `geteilter-Berichtspuffer` | `TestVertrag/NavigationGleichzeitig/Wirkung`, erste Lesebefunde nach zweitem Strom überschrieben | 2 × 20/20, je ein Prozess |
| G2 | `Rueckpartner-erzwungen` | `TestBeziehungenPartnerUntauglich`, gültige Beziehung wegen nicht passendem Rück-Partner abgewiesen | 1 × 1/1, je ein Prozess |
| A11 | `Tatsaechliches-Teilergebnis` (separates Supplement) | `TestBeziehungenFehler`, `[{N0 Ziele false [{QF0 ZK0}]}]` bei unverändertem `ODR-E6001`, Ursache `navigation_nicht_unterstuetzt` | 1/1, ein Prozess |

**Ergänzende A11-Probe** (Implementer, 2026-12-22, Messende 23:53): unveränderter Commit/Archiv wie oben, separates Manifest SHA256 `53165282d1c6d47551ced2dd006dc81b3bb19a561df2f6d2bdff344c355ed35b`. Mutation `A11-Tatsaechliches-Teilergebnis` gibt allein bei bereits nichtleerer Ergebnisliste im fachlichen Fehlerzweig diese Liste zurück. Fänger `TestBeziehungenFehler`, tatsächlicher früherer Eintrag in der Fehlerantwort bei unverändertem vollständigen E6001/Fehlerwert, 1/1 rot. Der Originalhash der Quelldatei `2daf0d1ba70d00f9274ab9df26ad4759e70162322101e18f2ce673931dd621b0` und vollständiger Quellbaum vor und nachher gleich, vier Nullprozesse jeweils vor und nach der isolierten Probe alle grün. Hostlast 13.86/15.51/15.81 vor, 11.97/14.72/15.52 nach dem Gesamtversuch; Mutationsprozess 12.07/14.96/15.62 vor und nachher. Exit 0, Log `/tmp/expand-bausteine-supplement-unit-4f2e3968.log`, SHA256 `1659427fe0950e0600534dfc93ab74224ecdcf4abb16a68e955f95d91948442a`. Insgesamt 132 adressierte Unit-/Wirkungsproben, davon 131 für die jeweilige zugesagte Wirkung (122 unterschiedliche kausal hinreichende Quellvarianten, neun Varianten jeweils zwei verschiedenen Zusage-Fängern zugeordnet). Die ursprüngliche leere Form ist als zusätzlich beobachtete Rotdiagnose erhalten.

**Nebenläufige A12-Wirkung und Detektor** (Implementer, 2026-12-22): die drei Wirkungsproben aus der Tabelle belegen je 20/20 tatsächliche Ausführungen in einem `go test`-Prozess (`-count=20`), ohne Detektor. Im ersten gehaltenen Modell wurde `Partner=P1` mit den fremden Bedingungen `Q2/Z2` kombiniert (geteilter Bedingungspuffer), im ersten Bericht stand der Erweiterungsfund `A2` zusammen mit seiner eigenen Annotation `A1` (geteilter Berichtspuffer), beim ersten Resolverergebnis änderte der zweite Aufruf das erste Paar von `QF1/ZK1` zu `QK0/ZF0` (geteilter Paarpuffer). Jede Mutation wurde zusätzlich in 20 einzelnen `go test -race -count=1`-Prozessen ausgeführt, insgesamt 60 Prozesse; in jedem meldete der Detektor einen tatsächlichen Konflikt und der adressierte Test war rot. Kein Build-/Setupbefund. Die Stackspuren zeigen je alle 20 Prozesse die betroffene Speicherstelle:

| Zusage und Mutation | Roter Fänger | Detektorursache | Rate je Prozess |
|---|---|---|---|
| A12 `geteilter-Bedingungspuffer` | `TestVertrag/NavigationGleichzeitig/Parallel` | gleichzeitige Zugriffe in `member.referenzbedingung` | 20/20, 20 Prozesse |
| A12 `geteilter-Berichtspuffer` | `TestVertrag/NavigationGleichzeitig/Parallel` | gleichzeitige Zugriffe auf geteilte slots-Ablage (`lauf.member`, `lauf.fund` oder Berichtbildung) | 20/20, 20 Prozesse |
| A12 `geteilter-Paarpuffer` | `TestBeziehungenParallel` | gleichzeitige Zugriffe in `beziehungsPaare` | 20/20, 20 Prozesse |

Gleicher Commit, Archiv, Manifest und Race-Image wie oben. Jede der 60 Quellmutationen vollständig auf Originalhash und gesamten Quellbaum verifiziert und restauriert, Gesamthash `dba3abc657cd22d6b423f2e92645f0b5f1c069b001d636891d98e694800be0e3` vor und nachher gleich. Nullprobe jeweils in zwei Prozessen vor und nach der Serie grün: Modell 115,168/99,550 s, CSDL 57,835/54,572 s. Hostlast 11.97/14.72/15.52 vorher, 8.08/11.95/14.21 nachher; sämtliche 60 Prozessstarts und -enden mit Lastbereichen 13.20–15.10/14.27–14.65/15.22–15.36 im Log. Messende 23:59:05, Exit 0, Log `/tmp/expand-bausteine-mutationen-race-4f2e3968.log`, SHA256 `322493eb4d9ee9843503f49d6fef81b07c64f1ef899b8d472155ab6ef8e0cea5`; ein Scope für Supplement und Race mit getrennten Logs, Sammellog SHA256 `122deaf5b41c797c6c0b2821a317ee13d15ca9575655a0c12b39b3d61970dec0`. Die Raten bezeichnen beobachtete Prozesse bzw. Wiederholungen mit Last und Messende; keine Aussage über unbeobachtete Zugriffsfenster oder Zeitgewinn.

**Größenmarke, Teil des Architect/Planner-Ansatzes:** konkrete erwartete Dateipfade des A-Anteils. Produktcode ca. 235 Zeilen (Modell/Kopien 15, CSDL 55, Resolver 165). Vorhandene Reader-/Modell-Fixtures, keine neuen Port-Fakes/Testserver. Die zwölf konkreten Pfade (neun Bestand, drei neu) sind an der tatsächlichen Startbasis geprüft.

```groessenmarke
basis: aa6800c773eec69f4539db852b75065984433795
pfad: src/hexagon/model/service_model.go
pfad: src/hexagon/model/service_model_test.go
pfad: src/hexagon/model/beziehung.go
pfad: src/hexagon/model/beziehung_test.go
pfad: src/adapters/driven/odata/csdl/dokument.go
pfad: src/adapters/driven/odata/csdl/elemente.go
pfad: src/adapters/driven/odata/csdl/aufloesen.go
pfad: src/hexagon/ports/outbound/outboundtest/metadata_codec_expand.go
pfad: src/hexagon/ports/outbound/outboundtest/metadata_codec_vertrag.go
pfad: src/hexagon/ports/outbound/outboundtest/metadata_codec_funde.go
pfad: src/hexagon/ports/outbound/outboundtest/metadata_codec_v2_assoziation.go
pfad: src/adapters/driven/odata/csdlv2/linkbedingung_test.go
produktcode: 235
fakes: 0
schaetzung: 1360
marke: 1900
```

**Betriebsregeln** (gelten für jede Rolle dieses Slice):

- Auf Repo-Dateien kein `sed -i`, kein Heredoc, kein `>>`, kein `awk` und kein Python, nur `Edit`/`Write`; keine Hilfsdateien im Repo-Wurzelverzeichnis (`BEO-REPO/betriebsregel-fuer-repo-dateien-verletzt`).
- Werte mit Escape-Folge, BOM oder Zeichen jenseits von ASCII entstehen aus Bytewerten und werden auf Rohbytes gegengelesen (`AGENTS.md` §3.18); der Bericht nennt die gegengelesene Datei.
- Jeder eigene `docker run` mit `--memory=4g --cpus=4` unter `flock /tmp/odata-recorder-heavy.lock`; Docker sonst nur über `make` (`AGENTS.md` §3.1).
- Mengen sind Generatoren oder Schleifen aus dem Wortlaut der Zusage (Generator-Pflicht, `.claude/commands/implement-slice.md` Schritt 14; Stellen-Regel, Schritt 19; `AGENTS.md` §3.17), nie eine Liste der Fälle, die einfielen.
- Eine Abweichung vom Plan oder eine Rückgabe an eine andere Rolle steht im selben Commit in §6 mit Ausgang *offen* und der Adresse (`AGENTS.md` §3.13). Der Handoff ist **ein Commit für Code und Plan** (`AGENTS.md` §3.9); der Stempel `harness/gegenproben.stempel` entsteht nur im Integrationsschritt, nach dem letzten Commit unter den Eingabepfaden (`BEO-REPO/stempel-gehoert-zu-keinem-committeten-stand`).

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`), Planner 2026-12-22: Auf Basis `aa6800c773eec69f4539db852b75065984433795` stehen `SPEC-264` Nr. 1–4 und seine Stufennaht samt V2-Deklarationsmarker auf main. Die [Welle](../welle-expand-batch.md) ist gestartet, [`slice-expand-parser`](../done/slice-expand-parser.md), [`slice-expand-validator`](../done/slice-expand-validator.md) und [`slice-v2-linknachweis-baseline`](../done/slice-v2-linknachweis-baseline.md) liegen in `done/`. Der Rang aus Nr. 4 und Owner-Umfang sind entschieden (§6). Frei gewordene Nebenlinie nach W9-Integration, Bedarf B2/B3 hat bei konkurrierender Arbeit Vorrang. Die direkte A-Lieferung ist von der laufenden Snapshot-Koordination getrennt (§4).

- **Voraussetzungen, geprüft auf `aa6800c7`:** `welle-mock` und beide Parser-/Validator-Geber sind `done/`. Knoten, `PruefeExpand` und `ExpandFehler` sind vorhanden. Die bestätigte W9-Baseline-Closure ermöglichte die Einplanung dieser Nebenlinie. Der Resolver selbst benötigt keinen W9-Code und keinen Workspace. A trägt den direkt aufrufbaren V4-Beziehungswert und die unabhängigen V2-Marker-Fänger. V4- und W8-Ausführung behalten ihre nachgelagerte Aktivierung.
- **Schnitt vor Code** (`SPEC-128` Nr. 1, `AGENTS.md` §3.14): aus dem am 2026-11-28 vor Code abgetrennten gemeinsamen A/B-Plan wird nach der tatsächlichen Zusagen-/Negativzählung am 2026-12-22 A als Metadaten-/Resolver-Vertrag geführt. Die 24 Grundzeilen gemeinsam ergeben zwei nebenläufige und 22 andere, keine Fakes und p350, S2280/M3100; auch p300 ergibt die Schnittfrage. B [`slice-expand-schreiber`](../open/slice-expand-schreiber.md) ist der vollständige zweite direkte Lieferwert. Beide sind direkt prüfbar; B verwendet nur bestehende Navigationen, A den geprüften Knoten, ohne gemeinsamen Mechanismus. W9 braucht A, W8 und V4-Ausführung brauchen beide.
- **Größenmarke** (Planner, 2026-12-22, `SPEC-128` Nr. 1): 14 Zeilen, eine nebenläufige (A12) und 13 andere (A1–A11/G1/G2), keine zusätzlichen Fakes, 235 erwartete Produktcode-Zeilen, Schätzung 1360, Marke 1900. Keine weitere Schnittfrage. Die Metrik summiert Einfügungen und Löschungen aus `git diff --numstat <Basis>..<letzter Commit des Slice>` über die zwölf Blockpfade, Tests eingeschlossen. §3/§4 führen die tatsächliche Basis, Schätzung und Marke vor erstem Code-Commit. Die erste Code-/Testlieferung misst 1248 Einfügungen + 9 Löschungen = 1257 Zeilen über die zwölf Blockpfade (Tests eingeschlossen). Die isolierenden Rollenpräfixe im Beziehungs-Fänger ergeben 1299 Einfügungen + 9 Löschungen = 1308 Zeilen über dieselben Pfade. Das vollständige Attribut-/Längenraster und die Trennung der Zielset-Kind-/Navigationstyp-Eigenschaften messen 1308 Einfügungen + 9 Löschungen = 1317 Zeilen. Der zusätzliche Argument-Fänger misst 1351 Einfügungen + 9 Löschungen = 1360 Zeilen. Das Namens-/Binding-Positionsraster, Modellkopien der leeren Listenformen und die Aufteilung der CSDL-Fallfunktionen messen 1531 Einfügungen + 9 Löschungen = 1540 Zeilen. Die drei Lint-Korrekturen messen 1539 Einfügungen + 9 Löschungen = 1548 Zeilen; der geprüfte Produkt-/Testbaum `4f2e3968` bleibt bei dieser Messung, Marke 1900.
- **Kollisionen:** Abgleich auf `aa6800c7` gegen die laufende [Snapshot-Lieferung](../in-progress/slice-v2-paging-modi.md) (Zweigstand `fd3a1a22`): 12 A-Messpfade und 48 Snapshot-Messpfade ohne Schnittmenge. Abgleich vor Handoff auf Snapshot `335d1912f4f7ee094e2cf0b40f9af97bb2bbe9a2`: die 49 deklarierten Snapshot-Messpfade und der tatsächliche Diff ab `aa6800c7` haben jeweils leere Schnittmenge zu den zwölf A-Messpfaden. Der aktuelle gemeinsame Main-Stand `acf3baec1d02c36a3829c43876fc7caabe76ae9a` trägt nach A-Start ausschließlich Gegenproben-Stempel und Messdatensatz (`harness/gegenproben.stempel`, `harness/vertraege/SPEC-102-gegenproben.md`), ebenfalls ohne Schnittmenge. Auch der direkte Produkt-/Testdiff `fb62a064..aa6800c7` der inzwischen integrierten Cursor- und W9-Baseline-Lieferungen schneidet keinen A-Pfad. A erweitert die Navigations-Metadaten und den reinen Beziehungsresolver, Snapshot hält strukturelle Entity-Werte und benutzt den bestehenden ServiceModel-Zugriff. A fügt `NavigationProperty` eine Liste hinzu; die tatsächlich betroffene `slices.Equal`-Vergleichsstelle im V2-Codec-Contracttest liegt im A-Block und erhält weiterhin das vollständige Orakel (§3). W9-Datenbasis erweitert später den gelieferten Resolver, V4-/W8-Ausführung benötigen A und B, B folgt Snapshot mit B-Paging. Bedarf B2/B3 behält bei Konkurrenz Vorrang. Gemeinsam benutzte Pakete bleiben über die bestehende Form nutzbar, tatsächliche zusätzliche Pfade vor einer Änderung in den Plan aufnehmen.

**Rückführungen:** `in-progress` → `next` bei einem vorab abtrennbaren Lieferwert nach `SPEC-128`; eine gemessene Überschreitung erhält `ueberschreitung` mit Grund. `in-progress` → `open` bei einer Randform ohne Vertragsort.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Die DoD ist vollständig, `make gates` ist grün, unabhängiger Review und Verifikation sind ohne offenes HIGH/MEDIUM, und je zugesagter geprüfter Klasse ist eine Mutation rot gesehen (`AGENTS.md` §3.10); die Closure-Notiz mit Lerneintrag liegt vor.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

Die unabhängige [Review vom 2026-12-23](../../../reviews/2026-12-23-slice-expand-bausteine-review.md) auf `c2dcaddc` ergibt sieben MEDIUM-Findings zur Fangweite. Die Adresse sämtlicher Befunde ist der Implementer dieses Slice, je die vollständige Klasse der Zusage nach AGENTS.md §3.15/3.17.

- Review F-1, A1–A3, Collection-Kreuzachse (R02/R05/R07) — **Ausgang:** offen; Adresse Implementer, Fix und kausale Klassenbelege in §3.
- Review F-2, A6/A7, jeweils ungelesene Partner-/Bedingungsangaben (R16/R19/R20) — **Ausgang:** offen; Adresse Implementer, Fix und kausale Klassenbelege in §3.
- Review F-3, A9, schlüsselloser abstrakter Typ (R24/S14) — **Ausgang:** offen; Adresse Implementer, Fix und kausale Klassenbelege in §3.
- Review F-4, A11, Zielset/Kardinalität je Ergebniselement (R34/S08/S09) — **Ausgang:** offen; Adresse Implementer, Fix und kausale Klassenbelege in §3.
- Review F-5, A11, dynamischer Fehlerwert (R35) — **Ausgang:** offen; Adresse Implementer, Fix und kausale Klassenbelege in §3.
- Review F-6, A12, Eigentum bei gleichen Paarwerten im selben und wiederholten Ergebnis (R38/E28) — **Ausgang:** offen; Adresse Implementer, Fix und kausale Klassenbelege in §3.
- Review F-7, A12, gleichzeitige Aufrufe mit gemeinsamen Argumenten (R41/R42) — **Ausgang:** offen; Adresse Implementer, Fix und kausale Klassenbelege in §3.

- Randform ohne Ort: `model.Beziehungen` bei einem nicht auflösbaren Element und, an späterer Stelle, einem Namen ohne Navigation von *T* — **Ausgang:** entfallen: entschieden (Architect, 2026-11-28, vor dem Start): der Programmfehler wird für den ganzen Knoten zuerst festgestellt und geht jedem nicht auflösbaren Element vor (`SPEC-264` Nr. 4); Zeile `A11` führt den Fall.
- Der unterstützte Umfang ist eng (Datenbasis `SPEC-264` Nr. 1), und dieser Slice baut ihn — **Ausgang:** entfallen: beantwortet am 2026-11-28 vom fachlichen Owner: der Umfang reicht für `LH-FA-16` (Frage und Antwort in [`slice-expand-ausfuehrung`](../open/slice-expand-ausfuehrung.md) §6).
- Lint-Sensor auf `b22e469a` — **Ausgang:** entfallen (Implementer); drei Befunde durch `4f2e3968` behoben (§3). Auf diesem Stand Lint Exit 0 und vier Unit- sowie zwei Race-Nullprozesse grün, die kausalen Fänger A1–A4, A6–A9 und A12 jeweils rot bei gezielt gebrochener Zusage. Unabhängige Prüfung folgt.
- A1/A2, unbeschränkte XML-Attributwerte — **Ausgang:** offen; neun Attributformen je Feld (einschließlich fehlender und fremder Angabe sowie XML-Dekodierung) sind geprüft, bei A2 jede Einzelposition bis 32 und jedes Paar der Attributformen. 0 von unbeschränkt vielen weiteren konkreten Wertfolgen und deren gemeinsamen Kombinationen über mehrere Positionen. Grund: die Attributwerte werden aus XML unverändert übernommen, ohne eigene Inhaltsgrammatik. Betriebsfolge: eine nur an einer ungeführten Wertfolge oder Positionskombination eintretende Verfälschung könnte einen falschen Navigations- oder Property-Namen hinterlegen.
- A3, noch längere Kinderlisten — **Ausgang:** offen; 66 von unbeschränkt vielen Längen (0–65) mit allen geprüften Zwischen-/Einzelpositionen. 0 von den übrigen Längen ab 66 mit ihren jeweiligen Positionen. Grund: unbeschränkte XML-Länge, dieselbe 32er-Grenze ohne weitere Größenstufen. Betriebsfolge: eine nur bei längeren ungeführten Dokumenten fehlerhafte Listenbildung oder Fundfolge könnte fälschlich eine Beziehung auflösbar machen oder ein Dokument falsch berichten.
- A8/A9/A10/A11, bytegleiche Modellnamen — **Ausgang:** offen; fünf byteverschiedene Namensformen an den tatsächlich verglichenen Angaben (A8/A9/A10/A11) sowie fehlender und fremder Wert. 0 von unbeschränkt vielen weiteren konkreten Namen, mehrstufigen Präfixfolgen und deren gemeinsamen Kombinationen. Grund: bytegleiche Vergleiche ohne eigene Namensnormalisierung, der Target-Teil beginnt hinter dem letzten Slash. Betriebsfolge: eine nur an einer ungeführten Namensfolge eintretende Verfälschung könnte ein fremdes Binding, eine fremde Property, einen fremden Typ oder Partner irrtümlich annehmen oder die richtige Beziehung abweisen.
- A5, direkte Listen jenseits der Lesergrenze — **Ausgang:** offen; 33 Längen (0–32), einschließlich nil und nicht-nil leer, an allen drei Zugriffen. 0 von unbeschränkt vielen Längen ab 33 und deren weiteren Positionen. Grund: 32 ist Feldgrenze der CSDL-Lieferung, der direkte Modellwert besitzt darüber keine eigene Grenze. Betriebsfolge: eine nur auf einer längeren Liste fehlerhafte Kopie könnte beim direkten Modellzugriff die gehaltene Liste ändern.
- A8/A10, Binding-Listen — **Ausgang:** offen; je 33 geprüfte Längen (0–32 betrachtete Vorwärts-Kandidaten beziehungsweise passende Rück-Bindings), 0 von unbeschränkt vielen darüber hinausgehenden Längen und Positionskombinationen. A8 bei f≥1 fremden Bindings je drei homogene Selektorfolgen von 3^f, bei f=0 eine; die übrigen gemischten Folgen bleiben ungeführt. Bei k=2 je drei von vier Anordnungen der Zielklassen passend/fremd (beide fremd ungeführt). Bei k≥3 passenden Bindings je eine Positionsbelegung von C(n,k) und genau eine von 2^k Zielklassenfolgen (alle passend), die weiteren Mehrfachbelegungen und Zielkombinationen bleiben ungeführt. Grund: die Listenlänge ist unbeschränkt, die Mehrfachbelegungen und Mischungen wachsen kombinatorisch; A8 führt jede Einzelposition, jedes Doppelpositionspaar, beide Reihenfolgen widersprechender und gleicher Ziele sowie jede Anzahl. Betriebsfolge: eine nur an einer ungeführten gemischten oder längeren Liste eintretende Abweichung könnte eine nicht eindeutige Beziehung auflösen. A10 führt jede Position eines einzelnen Widerspruchs mit Vorwärts-Binding an jeder Stelle und jedes nicht passende Selektorelement einzeln in jedem Zwischenraum; 0 von 2^n−n−1 Mehrfach-Widerspruchsmengen bei n passenden Rück-Bindings sowie je f≥2 fremden Selektorelementen 0 von (n+1)·C(n+f+1,f)·3^f Positions-/Selektorfolgen (bei festem Vorwärts-Binding und n gleichartigen passenden Rück-Bindings). Grund: sämtliche Mehrfach-Widerspruchsmengen haben denselben vollständigen Fehlerwert, die zusätzliche Selektormischung wächst unbeschränkt. Betriebsfolge: interne Auswahl eines identisch fehlerhaften Bindings bleibt unbeobachtet, eine nur an ungeführten fremden Mischungen eintretende Abweichung könnte fälschlich eine Beziehung abweisen oder annehmen.
- G1, Ordnungen und Modellformen — **Ausgang:** offen; Prüfgrenze 1 bis 32 Schlüsselteile je Richtung (32 Bedingungen nach `SPEC-264` Nr. 2 c), je Größe n Identität, alle Transpositionen und ab n=4 zusätzlich Umkehrung (bei n≤3 bereits in der Menge). Je Modell-/Bedingungsreihenfolge bleibt die jeweils andere Ordnung identisch. Pro Richtung sind damit 2P−1 von (n!)² Ordnungspaaren belegt, mit P=1+n(n−1)/2+1 ab n=4, sonst P=1+n(n−1)/2. Die übrigen Ordnungspaare und unbeschränkt viele weitere Modellnamen/Typgraphen bleiben ungeführt; eine Kombination zweier ungeführter Anordnungen könnte eine abweichende Paarliste erzeugen. Ursache der Prüfgrenze ist das Wachstum der Permutationen; A6/A7/G1 prüfen alle Einzelpositionen, Vertauschungen, Selbstbezug und abgeleitete Typen.
- A11, gleichartige fachliche Rangfolge — **Ausgang:** entschieden (Architect, 2026-12-22). Der zuerst geprüfte nicht auflösbare Eintrag ist implementiert. 0 von C(k,2) Paaren gleichartig nicht auflösbarer Elemente sind je gültigem Eingabeknoten mit k≥2 solcher Elemente im vollständigen Rückgabewert unterscheidbar; für genau zwei Verstöße in HTTP-Knoten der Größen 2–32 entspricht das 0 von 5456 Positionspaaren. Grund: `SPEC-264` Nr. 4 und `SPEC-263` Nr. 3 verlangen dieselbe einzige Ursache und Fehlerform ohne Eingabewert, Namen, Position, Teilresultat oder Nebenwirkung. Betriebsfolge: allein interne Prüfungsreihenfolge und Arbeitsmenge sind unbeobachtet, Client sieht dieselbe gescheiterte Anfrage. Globale Programmfehler und die gültige Ergebnis-/Paarfolge sind beobachtbar (A11). Die direkten Modellknoten besitzen keine eigene 32-Grenze (`SPEC-263` Nr. 6); 1–32 sind vollständig als Positionsraster geprüft, 33 ist zusätzlicher gültiger direkter Knoten mit Programmfehlerkontrolle an letzter Stelle. 0 von unbeschränkt vielen weiteren direkten Listenlängen und deren Positionskombinationen; Grund unbeschränkte Länge, mögliche längenspezifische Abweichung könnte eine direkte Anfrage fehlerhaft annehmen, abweisen oder ordnen.
- G2, Rück-Partner des Partners — **Ausgang:** entschieden durch `SPEC-264` Nr. 3 c und *Ungeprüft*. Keine Prüfung der Gegenseitigkeit (0 von unbeschränkt vielen Attributwerten werden auf Rück-Partner-Gleichheit validiert); widersprechende Dokumente können auflösbar sein. A10 führt die gültigen Kontrollen, die verlangte Binding-Prüfung bleibt erhalten.
- `model.NavigationProperty` erhält ein Feld mit Liste und ist damit nicht mehr mit `==` vergleichbar — **Ausgang:** offen; der Compiler meldet jede Stelle (§3 *Bestehende Tests*).
- Naht und Übernahme A — **Ausgang:** offen; Planner für die bestätigte Lieferung an die in §1 benannten W9-/W8-/V4-Nehmer. Die Annahmen der Dreier-Signatur und des V4-Paar-/Rang-/Binding-Vertrags liegen in deren §1; das B-DoD ist beim Schreiber angenommen. Die spätere V2-Satzfähigkeit ersetzt allein beim W9-Geber die Signatur nach `SPEC-264` Nr. 5.
- Pflichten des Aufrufers gehen bei der Übergabe verloren (`BEO-REPO/sendung-nennt-nicht-alle-pflichten-des-vertrags`): sie stehen mit den Nummern des Vertrags in §1 des Nehmers — **Ausgang:** offen; der Reviewer hält die gelieferten Signaturen dagegen.
- Randformen (`AGENTS.md` §3.12, §3.16): Raster und Zusatztabelle unten; eine Zelle ohne Ort geht an den Architect — **Ausgang:** offen.

**Raster *Operation × Argumentart*:**

| Operation | Fehlender, leerer, unbekannter, fremder Wert | Navigation leer | Ziel fehlt oder gelöscht | Ziel nicht nachweislich vollständig | Selbstbezug, Zyklus, Tiefe | Property-Maske, abgeleiteter Typ | Abbruch (Kontext), Wiederholung |
|---|---|---|---|---|---|---|---|
| Angaben des `$metadata` lesen | `SPEC-264` Nr. 2 a bis d | gilt nicht: liest keine Daten | gilt nicht: liest keine Daten | gilt nicht: liest keine Daten | geerbte Navigation `SPEC-264` Nr. 2 e; Tiefe gilt nicht: eine Liste | `SPEC-264` Nr. 2 e | `SPEC-125` Nr. 1, 14 |
| Beziehung bestimmen | `SPEC-264` Nr. 3, 4 | gilt nicht: liest keine Daten | gilt nicht: liest keine Daten | gilt nicht: liest keine Daten | Selbstbezug nach `SPEC-264` Nr. 3 wie jedes Paar; Tiefe `SPEC-262` Nr. 4 | `SPEC-263` Nr. 2 d, `SPEC-264` Nr. 3 a | kein `ctx`; `SPEC-264` Nr. 4 |

**Zusatztabelle** (mehrere Verstöße und Modi):

| Paar oder Modus | Ergebnis | Fänger |
|---|---|---|
| zwei nicht auflösbare Elemente, alle Positionspaare 2–32 | das erste entscheidet, identischer vollständiger Fehlerwert (Negativklasse A11 in §6) (`SPEC-264` Nr. 4) | `A11` |
| nicht auflösbares Element und ein Programmfehler an anderer Stelle, alle Positionspaare 2–32 und Doppelname an zwei weiteren Stellen | `ErrUngueltig`, gleich wo beide stehen (`SPEC-264` Nr. 4) | `A11` |
| Version 2.0 vor W8 | Marker bleibt, Leser setzt die neuen Angaben nicht (`SPEC-264` Nr. 2 f) | A5 |
| genau ein oder mehrere passende Vorwärts-Bindings je Position und widersprechendes Rück-Binding an jeder Stelle | genau eine Zielmenge, Rück-Bindings alle passend, sonst `501` (`SPEC-264` Nr. 3 a, c) | A8/A10 Positionsraster |
| gleicher Reader, verschiedene Dokumente | Je Modell und Fundfolge unabhängig (`SPEC-125` Nr. 14) | A12 |
| Erfolg, nicht auflösbare Beziehung, unbekanntes Set, unbekannter Typ, nil/leer/ungültiger Knoten | vollständige Modell- und Knotenargumente unverändert (`SPEC-264` Nr. 4) | A11/A12, jede Richtung und alle elf Rückgabeformen |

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

*Wird bei der Closure gefüllt.*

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

**Vorgelagert — offene Beobachtungen sichten:** Register auf `aa6800c7` vor dem Start gesichtet (Planner, 2026-12-22; Zähler je Zahl der Dateien unter `evidence/`).

- `BEO-REPO/sendung-nennt-nicht-alle-pflichten-des-vertrags` (5×) für den Übergang an W9/W8/V4 (§1/6); `anpassung-eines-bestehenden-tests-lockert-seinen-faenger` (6×) für vollständigen Modellvergleich; `schnitt-laesst-keinen-gruenen-stand-zwischen-den-slices` (1×), `bedingter-blockpfad-zaehlt-fremde-zeilen` (9×) für getrennte direkte Lieferwerte und Einzelpfade.
- `BEO-REPO/nebenlaeufiger-lauf-nur-im-glueck-gruen` (27×) und `unbeschraenkte-menge-ohne-benannte-pruefgrenze` (47×): A12 und G1 mit konkreten Ordnungen, unabhängigen Reader-Eingaben, kausaler Wirkung. Die Cursor- und W9-Closure ergänzt `BEO-REPO/allaussage-an-jeder-stelle-mit-faenger-an-erster-und-zweiter-stelle` (14×), `BEO-REPO/suite-ohne-generator-fuer-klassen-der-spezifikation` (12×), `BEO-REPO/menge-ohne-ihre-positionen` (39×), `BEO-REPO/menge-im-plan-weicht-vom-orakel-des-tests-ab` (17×) und `BEO-REPO/vertrag-sagt-mehr-zu-als-ein-gate-prueft` (106×). A6/A7 und G1 führen alle Paarstellungen und konkret benannte Ordnungsachsen, A11 die globale Programmfehler-Rangfolge mit tatsächlich unabhängigem Orakel, A1–A5 die vollständigen vorhandenen Vertragsfelder. Kein Registereintrag fordert einen eigenen Vorgänger-Slice.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
