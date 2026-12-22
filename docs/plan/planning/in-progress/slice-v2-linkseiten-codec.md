# Slice slice-v2-linkseiten-codec: V2-Linkseiten und deklarierte Referenzbedingungen lesen

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-odata-v2-iam](../welle-odata-v2-iam.md), Teil des Baseline-Linknachweises.

**Bezug:** `LH-FA-17.g`, `LH-FA-18`, `LH-FA-11`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md).

**Berührte Spec-Stellen:** `SPEC-127` Nr. 19 j und k · `SPEC-171` Nr. 6 · `SPEC-172` Nr. 1, 2, 5 und 9 c/e. **Wiederverwendete Spec-Stellen:** `SPEC-126` Nr. 1–5 und 13 a/b sowie `SPEC-175` Nr. 4.
Der Verweis zeigt **aufwärts**.

**Verantwortlich:** pt9912 (Zweig slice-v2-linkseiten-codec)

**Autor:** pt9912. **Datum:** 2026-12-16.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** V2-Metadaten halten deklarierte Referenzbedingungen je Assoziation fest. Der optionale V2-Codec liest eine aufgezeichnete Linkseite und liefert kanonische Quell- und Zielschlüssel, Teilbefunde, den gelesenen Kenntnisstand und den obersten Fortsetzungsbefund. Die kanonische Identität der V2-Zeit-Schlüssel folgt `SPEC-172` Nr. 9 c und e. Zwei Schreibweisen mit demselben UTC-Zeitpunkt bezeichnen denselben Schlüssel.

**Übernimmt** von [`slice-v2-linknachweis-baseline`](../open/slice-v2-linknachweis-baseline.md) den Metadatenmarker, den Codec-Port und den V2-Linkseitenleser aus `SPEC-171` Nr. 6 und `SPEC-127` Nr. 19 j/k.

**Ausdrücklich NICHT in diesem Slice** — die Auswahl der aufgezeichneten Antworten, Kettenauswertung, Bindung des Codecs im Importsatz, Schlüsselabgleich und Veröffentlichung liegen bei [`slice-v2-linknachweis-baseline`](../open/slice-v2-linknachweis-baseline.md). Das Zusammenführen der normalisierten Beobachtungen trägt [`slice-v2-linknachweis-modell`](../done/slice-v2-linknachweis-modell.md).

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst — die
Gate-Läufe und die fünf Closure-Pflichten darunter zählen nicht mit.

- [ ] Der Metadatenadapter reicht den Marker für deklarierte Bedingungen aus dem V2-EDMX an die aufgelösten Navigationen weiter.
- [ ] Der V2-Adapter implementiert `LinkseitenCodec`. Vertragsproben belegen Schlüssel, Quellenfolge, Teilbefunde, Fortsetzung und die Grenzen von Eingabe, Kontext und Lesen.
- [ ] `make gates` grün.
- [ ] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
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
| `src/adapters/driven/odata/csdlv2`, `src/hexagon/model/service_model.go` | update | Marker der deklarierten Bedingung, Namensraum, Richtung und Vererbung |
| `src/hexagon/model/linkseite.go` und `src/hexagon/ports/outbound` | neu / update | neutrale Linkseite und optionaler Codec-Port |
| `src/adapters/driven/odata/jsoncodecv2` | neu / update | Linkseite prüfen, Quell- und Zielschlüssel des Sets lesen und Fortsetzungsbefund liefern |
| Vertragsproben in CSDL- und JSON-Paket | neu | `LH-FA-17.g`, `LH-FA-18` mit verwendbaren, leeren, vorläufigen und fehlenden Befunden |

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| M1 | Direkte `ReferentialConstraint`-Deklaration im EDM-Namensraum setzt den Marker unabhängig vom Inhalt, `SPEC-171` Nr. 6. | Leer, befüllt, mehrfach, fehlend, fremde Namespaces und falsche Verschachtelung. Vorhandenen Fund je Variante führen. | Nur gültigen Inhalt zählen, beliebigen Namespace/Nachfahren zählen, bisherigen Fund streichen. | andere |
| M2 | Aufgelöste Assoziation reicht den Marker an beide Richtungen und geerbte Navigationen, `SPEC-171` Nr. 6. | Richtungs-, Vererbungs- und Aliasachsen kreuzen. Gleiches Rollenpaar in zwei verschiedenen Assoziationen mit verschiedenem Marker. | Einen der Kopierpfade abschalten oder nur Rollenpaar zum Nachschlagen verwenden. | andere |
| R1 | Linkseitenleser übernimmt Argument- und Kontextvertrag, `SPEC-127` Nr. 19 j/k und `SPEC-126` Nr. 1. | Alle gemeinsamen Argumente und je Descriptor-Feld fehlend, leer, doppelt, fremd, falsche Kardinalität oder Bedingung. Prüfrang statisch, Kontext, Quell-Set, Modellbindung. Nullwert der Seite und null `Read`-Aufrufe je Abweisung. | Argumentprüfung oder Kontextpriorität pro Stelle verschieben. | andere |
| R2 | Byte-, Struktur- und Fehlergrenzen folgen dem V2-Collection-Leser, `SPEC-127` Nr. 19 k. | Exakte Byte-/Tiefengrenzen samt Nachbarn. UTF-8, Restbytes, doppelte Namen in beliebigen JSON-Objekten (auch in nicht angeforderten Mitgliedern) nach `SPEC-126` Nr. 4, I/O-Fehler zusammen mit gültigen, unvollständigen oder ungültigen Bytes, Kontext vor `Read` und nach gültigem EOF. | Je Grenze abschwächen, doppelte Namen an einer Objektstelle zulassen oder Lese- und Datenfehler vertauschen. | andere |
| R3 | `d.results` ist Array, auch leer. Quellen und Navigationsbefunde stehen in gelesener bzw. angeforderter Folge, `SPEC-127` Nr. 19 j/k. | Wurzeln `d`/`results` jeweils fehlend, null, falscher Typ und leer. Mehrere Quellen und zwei Navigationen mit verschiedener Objekt- und Aufruffolge. | Wrapper weglassen, leere Liste verwerfen oder Objektfolge statt Aufruffolge liefern. | andere |
| R4 | Schlüssel sind kanonische Schlüssel des Sets. Expliziter Typ ist qualifiziert, `SPEC-127` Nr. 19 j/k. | Quelle und Ziel je mit Einzel-/Verbundschlüssel, alternativer Darstellung und Wertfamilien aus `SPEC-172` Nr. 5. Zeit-Schlüssel je mit SAP-/ISO-Leseform, gleichem UTC-Zeitpunkt bei verschiedenen Versätzen und einem anderen UTC-Zeitpunkt, gemischte `Edm.DateTime`-Vergleichsfälle nach Nr. 9 c/e. Ausgelassener Typ, expliziter Alias und verschiedene unpassende Formen. Falsche URI als Störwert. | URI als Ersatz nehmen, Kanonisierung auslassen, Versatz zur Schlüsselidentität hinzunehmen oder nicht genannten Typ ergänzen. | andere |
| R5 | Fehlendes, aufgeschobenes und redigiertes Mitglied liefern keinen Teilbefund, `SPEC-127` Nr. 19 k. | Fehlend, reines `__deferred` und Redaktionsmarker gegenüber allen vorläufigen konkreten Formen und beiden expliziten Leerformen. | Fehlendes Mitglied als vollständige Leere oder aufgeschobenes Mitglied als vorläufiges Ziel behandeln. | andere |
| R6 | Einzelrelation und Sammlung haben ihre jeweiligen V2-Formen, `SPEC-127` Nr. 19 k. | Einzel null und Entity, Sammlung `results:[]` und `results:[…]`. Jede Form auch an der jeweils anderen Kardinalität und mit abweichender Form. | Sammlung und Einzel vertauschen oder fremde Form zu vollständiger Leere machen. | andere |
| R7 | Eingebetteter `__next` und Anzahlfehler mindern Vollständigkeit mit Erhalt verwendbarer Ziele, `SPEC-127` Nr. 19 c/k. | Alle Formen vorhandener Fortsetzung sowie Anzahl fehlend, gleich, kleiner, größer, ungültig. Rohduplikate versus verschiedene Ziele. Lesbare und fehlerhafte Elemente an jeder Position. | Eingebetteten Link ignorieren, rohe Zahl vergleichen oder positives Ziel mit Fehler verwerfen. | andere |
| R8 | Oberster Fortsetzungsbefund unterscheidet Ende, URL und unbrauchbar. Fehlerhafte Anzahl oder Fortsetzung erhält positives Material, `SPEC-127` Nr. 19 k. | Abwesend, leere, redigierte, fremd typisierte und verwendbare URL-Werte mit/ohne ungültige Anzahl und verwertbarem Ziel. | Unbrauchbares Ergebnis in Ende ändern oder den bereits lesbaren Body verwerfen. | andere |
| R9 | Linkseite liest Schlüssel und Typ. Übrige Payload bleibt außen vor. Eine unlesbare Quelle entwertet den Abschluss, `SPEC-127` Nr. 19 j/k. | Unbekannte, redigierte oder falsch geformte Nicht-Key-Property an Quelle und Ziel, dann dieselbe Störung am Key oder Typ. Ungültige Zone oder Präzision je Zeit-Key an Quelle und Ziel, gültige Nachbarentity vor und nach Fehler mit Fortsetzungsbefund. | Vollständigen Entity-Decoder auf irrelevante Daten anwenden, ungültigen Zeit-Key an Quelle oder Ziel als verwendbar markieren oder unbekannten Quell-Key als verwendbar markieren. | andere |

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): Der [Wellentrigger](../welle-odata-v2-iam.md#2-trigger-welle-startet) ist eingetreten. Vertrag, Raster und die Annahme durch den Baseline-Slice liegen auf `main`. Die gemeinsame Basis enthält den integrierten [`slice-v2-datetimeoffset`](../done/slice-v2-datetimeoffset.md) mit den kanonischen Schlüsseln für Zeitwerte. Der Planner prüft die gemeinsamen Pfade auf dieser Basis und setzt die Marke vor dem ersten Code-Commit. Bei konkurrierender Arbeit gilt der Bedarfsvorrang der [Roadmap](../in-progress/roadmap.md).

**Größenmarke** (Planner, 2026-12-22, `SPEC-128` Nr. 1): 11 Zusagen der Klasse `andere`, keine `nebenläufig`, keine neuen Fakes, 350 erwartete Produktcode-Zeilen. Schätzung 1230, Marke 1700. Die Metrik ist die Summe aus Einfügungen und Löschungen von `git diff --numstat <Basis>..<letzter Commit des Slice>` über seine Pfade, Tests eingeschlossen.

~~~groessenmarke
basis: 596a43281cd6d11647c3db449d289bfba6846a55
pfad: src/hexagon/model/service_model.go
pfad: src/hexagon/model/linkseite.go
pfad: src/hexagon/ports/outbound/codec_satz.go
pfad: src/hexagon/ports/outbound/linkseiten_codec.go
pfad: src/adapters/driven/odata/csdlv2/dokument.go
pfad: src/adapters/driven/odata/csdlv2/elemente.go
pfad: src/adapters/driven/odata/csdlv2/aufloesen.go
pfad: src/adapters/driven/odata/csdlv2/linkbedingung_test.go
pfad: src/adapters/driven/odata/jsoncodecv2/entity.go
pfad: src/adapters/driven/odata/jsoncodecv2/deuten.go
pfad: src/adapters/driven/odata/jsoncodecv2/leser.go
pfad: src/adapters/driven/odata/jsoncodecv2/linkseite.go
pfad: src/adapters/driven/odata/jsoncodecv2/linkseite_test.go
produktcode: 350
fakes: 0
schaetzung: 1230
marke: 1700
~~~

**Kollisionen:** Die integrierte Basis enthält [`slice-v2-datetimeoffset`](../done/slice-v2-datetimeoffset.md) einschließlich `src/adapters/driven/odata/csdlv2/aufloesen.go`, `src/adapters/driven/odata/jsoncodecv2/entity.go` und `src/hexagon/model/service_model.go`. [`slice-v2-linknachweis-modell`](../done/slice-v2-linknachweis-modell.md) liegt in `done/` und nimmt kanonische Schlüssel als Werte entgegen. Der Codec verwendet dieselbe Schlüsselbildung wie der V2-Entity-Leser. Pfadabgleich am Start, 2026-12-22: die 13 Messpfade dieses Slice haben mit den 17 Offset-Paging-Messpfaden und den neun Produkt-/Testpfaden des Offset-Standes `c191e0b4` keine Schnittmenge. Offset integriert parallel seine noch fehlende Bootstrap-Verdrahtung und den Binary-Rundlauf. Der B2-Modi-Slice nennt auch `jsoncodecv2`, B4 nennt `src/hexagon/ports/outbound/codec_satz.go`; bei deren Start gelten der erneute Pfadabgleich und der Bedarfsvorrang.

**Rückführungen**

- `in-progress` → `next` bei zu großem Umfang.
- `in-progress` → `open` bei einer Randform ohne Vertragsort.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Die Fänger sind belegt, `make gates` ist grün, Review und Verifikation haben kein offenes HIGH oder MEDIUM, und §7 trägt den Lerneintrag.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- **Schlüsselgleichheit** — **Ausgang:** entschieden (`SPEC-127` Nr. 19 k und `SPEC-172` Nr. 5). R4 führt Quell- und Zielschlüssel beider Schlüsselformen auf derselben Basis wie der gewöhnliche V2-Leser. Für Zeit-Schlüssel bindet `SPEC-172` Nr. 9 c/e die UTC-Identität, R4 und R9 führen SAP/ISO, Versatzgleichheit des Zeitpunkts, Fehlwerte und verwendbare Nachbarn.
- **Startpfade** — **Ausgang:** entfallen (Planner, 2026-12-22). DateTimeOffset liegt in `done/`; der Pfadabgleich in §4 ermöglicht die parallele Lieferung mit Offset-Paging. Der Bedarfspfad hat bei konkurrierender Arbeit Vorrang.

| Operation | Fehlend oder leer | Fremd oder unbekannt | Ungültig oder widersprüchlich | Abbruch | Wiederholung | Fänger |
|---|---|---|---|---|---|---|
| Referenzbedingung markieren | Fehlend falsch, direkte leere Bedingung wahr, `SPEC-171` Nr. 6. | Fremder Namensraum oder Stelle nach Nr. 6. | Mehrfach bleibt deklariert, Fund und Auflösung nach Nr. 6. | XML-Kontext und Leserfehler nach `SPEC-171` Nr. 1. | Übertragung je Richtung, Vererbung und Assoziation nach `SPEC-171` Nr. 6. | M1, M2 |
| Linkseite lesen | Leeres Array, fehlendes Mitglied, deferred, Marker, null und leeres Zielarray nach `SPEC-127` Nr. 19 k. | Fremde JSON- und Typformen nach k, irrelevante Properties nach j. | Ungültiger Schlüssel, Anzahl, Folgeform, Tiefe oder Bytezahl nach k. | Kontext und Stromfehler nach j/k und (g), `SPEC-126` Nr. 1. | Derselbe Befund und dieselbe Lesefolge gemäß `SPEC-126` Nr. 1 und `SPEC-127` Nr. 19 j/k. | R1–R9 |

| Konkurrierende Verstöße oder Modi | Vertragsort | Fänger |
|---|---|---|
| Statischer Argumentfehler, Kontext, unbekanntes Quell-Set, fremder oder falsch gebundener Descriptor | Prüfrang nach `SPEC-127` Nr. 19 j, jeder Fehler vor `Read`. | R1 |
| Byteverletzung und I/O desselben Reads; Kontext vor `Read` oder nach gültigem EOF | Rang nach `SPEC-126` Nr. 1–5 und 13 a/b, übernommen in `SPEC-127` Nr. 19 k. | R2 |
| Anzahl/Schlüssel/Link ungültig und andere Ziele lesbar | `SPEC-127` Nr. 19 j/k | R7, R8, R9 |
| Zeit-Schlüssel an Quelle und Ziel bei Einzel- und Verbundschlüssel | `SPEC-172` Nr. 9 c/e und `SPEC-127` Nr. 19 j/k: UTC-Identität, ungültiger Zeitwert ohne verwendbaren Schlüssel | R4, R9 |
| Fremde Struktur bei Einzel- und Sammlungsnavigation | `SPEC-127` Nr. 19 j/k | R5, R6, R7 |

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

**Vorgelagert — Sub-Area-Wahl prüfen:** Berührt ist der Default `*` der Modus-Deklaration in `harness/conventions.md`.

**Vorgelagert — offene Beobachtungen sichten:** Am Start (2026-12-22) geprüft: `BEO-REPO/randform-erst-im-review-entschieden` (55 Belege), `BEO-REPO/suite-ohne-generator-fuer-klassen-der-spezifikation` (8), `BEO-REPO/menge-ohne-ihre-positionen` (37), `BEO-REPO/teil-zusage-ohne-isolierende-mutation` (6) und `BEO-REPO/bedingter-blockpfad-zaehlt-fremde-zeilen` (8). §3 und §6 führen die Schlüssel-, Positions- und Fehlerklassen vor dem Code; §4 nennt einzelne Messpfade. Kein Registereintrag verlangt vor diesem Slice einen eigenen Slice.

Alle berührten Sub-Areas GF.
