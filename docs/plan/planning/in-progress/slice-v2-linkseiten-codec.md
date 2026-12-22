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

**Ziel:** V2-Metadaten halten deklarierte Referenzbedingungen je Assoziation fest. Der optionale V2-Codec liest eine aufgezeichnete Linkseite und liefert kanonische Quell- und Zielschlüssel, Teilbefunde mit verwendbaren Zielen, die unveränderte Quellenposition auch bei nicht lesbarer Identität, den gelesenen Kenntnisstand sowie die unabhängigen obersten Anzahl- und Fortsetzungsbefunde. Die strikte oberste Hülle und die konkreten vorläufigen Navigationsformen sind in `SPEC-127` Nr. 19 j/k entschieden. Die kanonische Identität der V2-Zeit-Schlüssel folgt `SPEC-172` Nr. 9 c und e. Zwei Schreibweisen mit demselben UTC-Zeitpunkt bezeichnen denselben Schlüssel. Der bestehende Fund zur deklarierten Referenzbedingung bleibt erhalten; genau der Marker der zugeordneten Navigation wird im Modell wirksam (`SPEC-171` Nr. 6).

**Übernimmt** von [`slice-v2-linknachweis-baseline`](../open/slice-v2-linknachweis-baseline.md) den Metadatenmarker, den Codec-Port und den V2-Linkseitenleser aus `SPEC-171` Nr. 6 und `SPEC-127` Nr. 19 j/k. Der Nehmer übernimmt den leeren Quellschlüssel und den unabhängigen unbrauchbaren Anzahlbefund. Aus einer unlesbaren Quellidentität entsteht kein Linknachweis; verwendbare Nachbarquellen derselben Seite und bei unbrauchbarer Anzahl sonst folgbare Fortsetzungen bleiben nach Nr. 19 c/k erhalten.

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
| `src/hexagon/ports/outbound/outboundtest/metadata_codec_v2_funde.go` | update | G5 vergleicht bei `ReferentialConstraint` das vollständige Modell mit dem um den erwarteten Marker an `Ns.T/N` ergänzten Basismodell; der Fund bleibt erhalten. Alle übrigen Konstrukte behalten ihren vollständigen Gleichheitsvergleich. |
| Vertragsproben in CSDL- und JSON-Paket | neu | `LH-FA-17.g`, `LH-FA-18` mit verwendbaren, leeren, vorläufigen und fehlenden Befunden |

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| M1 | Direkte `ReferentialConstraint`-Deklaration in einem der drei EDM-Namensräume setzt den Marker unabhängig vom Inhalt, auch bei verschiedenem Namensraum der Association, `SPEC-171` Nr. 3/6. | Kreuzprodukt aus je drei Association-Namespaces, Kind in jedem der drei EDM-Namensräume, fremdem, leerem, EDMX-, V3- und V4-Namensraum, Inhalt leer/befüllt/mehrfach sowie direkt/alle anderen modellrelevanten Stellen und Verschachtelung. Fehlendes Kind eigenes Ergebnis. Vorhandenen Fund je Variante führen. Die bestehende `TestVertrag/G5_nie_als_unterstützt`-Probe (`doc14`) erwartet genau den Marker an `Ns.T/N` und vergleicht alle übrigen Modellteile sowie den erhaltenen Fund. | Namespace auf Parent beschränken, nur einen EDM-Namensraum zählen, beliebigen Namespace/Nachfahren zählen, nur gültigen Inhalt zählen oder bisherigen Fund streichen. | andere |
| M2 | Aufgelöste Assoziation reicht den Marker an beide Richtungen und geerbte Navigationen, `SPEC-171` Nr. 6. | Richtungs-, Vererbungs- und Aliasachsen kreuzen. Gleiches Rollenpaar in zwei verschiedenen Assoziationen mit verschiedenem Marker. | Einen der Kopierpfade abschalten oder nur Rollenpaar zum Nachschlagen verwenden. | andere |
| R1 | Linkseitenleser übernimmt Argument- und Kontextvertrag, `SPEC-127` Nr. 19 j/k und `SPEC-126` Nr. 1. | Alle gemeinsamen Argumente und je Descriptor-Feld fehlend, leer, doppelt, fremd, falsche Kardinalität oder Bedingung. Prüfrang statisch, Kontext, Quell-Set, Modellbindung. Nullwert der Seite und null `Read`-Aufrufe je Abweisung. | Argumentprüfung oder Kontextpriorität pro Stelle verschieben. | andere |
| R2 | Byte-, Struktur- und Fehlergrenzen folgen dem V2-Collection-Leser, `SPEC-127` Nr. 19 k. | Exakte Byte-/Tiefengrenzen samt Nachbarn. UTF-8, Restbytes, doppelte Namen in beliebigen JSON-Objekten (auch in nicht angeforderten Mitgliedern) nach `SPEC-126` Nr. 4, I/O-Fehler zusammen mit gültigen, unvollständigen oder ungültigen Bytes, Kontext vor `Read` und nach gültigem EOF. | Je Grenze abschwächen, doppelte Namen an einer Objektstelle zulassen oder Lese- und Datenfehler vertauschen. | andere |
| R3 | Strikte Wurzel/`d.results`-Objekthülle, Rang und Fehlerort. Quellenpositionen und Navigationsbefunde stehen in gelesener bzw. angeforderter Folge, `SPEC-127` Nr. 19 j/k. | Wurzeln und `d`/`results` je Typform, fehlend, leer, V1-Array und fremde Mitglieder der Wurzel bzw. von d vor/hinter dem Pflichtmitglied. Alle Paare fataler Hüllenverletzungen mit Rang und Ort aus k. Mehrere Quellen, zwei Navigationen mit verschiedener Objekt- und Aufruffolge, leere Listen nicht nil; Wiederholung nach Änderung des ersten Ergebnisses. | Wrapper weglassen, V1-Hülle annehmen, unbekannte Hüllenmitglieder übergehen, leere Liste verwerfen, Nullwert bei fataler Hülle verfehlen oder Objektfolge statt Aufruffolge liefern. | andere |
| R4 | Schlüssel und Typprüfung folgen dem jeweiligen Set, `SPEC-127` Nr. 19 j/k, `SPEC-172` Nr. 3/5/9. | Quelle und Ziel je mit Einzel-/Verbundschlüssel und Wertfamilien aus Nr. 5, SAP-/ISO-Zeitformen, gleichem UTC-Zeitpunkt bei verschiedenen Versätzen und einem anderen UTC-Zeitpunkt. Metadaten fehlend, leer, falscher Typ, expliziter passender Set-Typ/abgeleiteter Typ/abstrakter oder fremder Typ/Alias/Präfix/falsche Form. Zielleerwert Typ nur ohne explizites Mitglied; gültiger Typ am Ziel exakt erhalten. Störwert URI. | URI als Ersatz nehmen, Metadaten-/Typrang umgehen, Kanonisierung auslassen, Versatz zur Schlüsselidentität hinzunehmen, ungültigen oder nicht genannten Typ liefern. | andere |
| R5 | Fehlendes, rein aufgeschobenes und roh redigiertes Mitglied liefern keinen Teilbefund, `SPEC-127` Nr. 19 k. | Für beide Kardinalitäten: fehlend, reines `__deferred` mit jedem JSON-Wert, roher Redaktionsmarker und escaped Marker. Alle gemischten Formen (deferred mit results/Key/sonstigem Mitglied), zusätzlich fremde konkrete Formen und beide explizite Leerformen. | Fehlendes Mitglied als vollständige Leere, reines deferred als Teilbefund, escaped Marker als redigiert oder gemischtes Objekt als unbekannt behandeln. | andere |
| R6 | Einzelrelation und Sammlung haben ihre jeweiligen V2-Formen, `SPEC-127` Nr. 19 k. | Einzel null und Entity, Sammlung results leer/befüllt je an beiden Kardinalitäten. Alle vier reservierten Namen je allein (außer pure deferred) und mit vorhandenem Key im Einzelobjekt, fremde Zusatzmitglieder im Sammlungswrapper je allein und mit verwendbaren results. Fehlendes/anders geformtes results, nacktes Array; innerhalb ausdrücklich erkannter results Zielobjekte mit irrelevanten Zusatzwerten. Status und genaue Zielmenge/Lesefolge. | Fremde Einzelhülle trotz Key als Ziel lesen, fremde Sammlungsform vollständig machen, fremden Wrapper als unbekannt auslassen oder brauchbare Resultate beim Zusatz verlieren. | andere |
| R7 | Eingebettete Fortsetzung, Anzahl- und Elementfehler mindern die Vollständigkeit und erhalten verwendbare Ziele, `SPEC-127` Nr. 19 c/k. | Jede Form vorhandener Fortsetzung (auch null/leer/Marker/fremd) und Anzahl fehlend, gleich, kleiner, größer, alle ungültigen Typ-/Zahlformen aus SPEC-172 Nr. 2 a. Rohduplikate gegen verschiedene Ziele sowie lesbare und unlesbare Zielobjekte/Nicht-Objekte an jeder Position, einzeln und kombiniert mit anderem Hüllenverstoß. | Eingebetteten Link ignorieren, rohe Zahl vergleichen, fremde Zahlform akzeptieren oder positives Ziel mit Fehler verwerfen. | andere |
| R8 | Oberste Anzahl und Fortsetzung sind unabhängig. Bei fehlerhafter Anzahl oder Fortsetzung bleiben die verwendbaren Seitenbefunde erhalten, `SPEC-127` Nr. 19 k. | Kreuzprodukt leer/fehlend/Marker-roh/Marker-escaped/fremder Typ/nichtleerer Linktext (auch relativ und nicht als URI geprüft) × Anzahl fehlend/gültig-0/gültig-positiv/alle ungültigen Formen aus SPEC-172 Nr. 2 a. Beide Ergebnisfelder und verwendbares Ziel prüfen, Ende und URL getrennt. | Unbrauchbares Ergebnis in Ende ändern, Marker decoded statt roh prüfen, Anzahlfehler als unbrauchbare URL melden, Zählbefund auslassen oder positiven Body verwerfen. | andere |
| R9 | Linkseite liest Schlüssel und Typ. Übrige Payload bleibt außen vor; eine unlesbare Quelle behält ihren Platz mit leerem Key und ihre konkreten Teilbefunde als vorläufig, `SPEC-127` Nr. 19 j/k. | Unbekannte, redigierte oder falsch geformte Nicht-Key-Property an Quelle/Ziel, dann gleiche Störung an jedem Key oder Typ. Nichtobjektive Quelle, Objekt ohne Key, ungültige Quelle mit gültigem/leeren/ungültigen konkreten Mitglied sowie fehlendem/deferred/redigiertem Mitglied. Gültige Nachbarentity vor und nach jedem Fehler, jedes Descriptor-Element und Fortsetzungsbefund prüfen. Ungültige Zone/Präzision je Zeit-Key, lesbare Ziele bleiben bei objektiver unlesbarer Quelle erhalten. | Vollständigen Entity-Decoder auf irrelevante Daten anwenden, ungültige Identität als gültig markieren, Position verlieren, Befund vollständig lassen, unbekannte Navigation materialisieren oder verwendbare Nachbarn verlieren. | andere |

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
pfad: src/hexagon/ports/outbound/outboundtest/metadata_codec_v2_funde.go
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

**Kollisionen:** Die integrierte Basis enthält [`slice-v2-datetimeoffset`](../done/slice-v2-datetimeoffset.md) einschließlich `src/adapters/driven/odata/csdlv2/aufloesen.go`, `src/adapters/driven/odata/jsoncodecv2/entity.go` und `src/hexagon/model/service_model.go`. [`slice-v2-linknachweis-modell`](../done/slice-v2-linknachweis-modell.md) liegt in `done/` und nimmt kanonische Schlüssel als Werte entgegen. Der Codec verwendet dieselbe Schlüsselbildung wie der V2-Entity-Leser. Pfadabgleich am Start, 2026-12-22: die 13 Messpfade am Start und der vor seiner Änderung ergänzte G5-Testpfad (insgesamt 14) haben mit den 17 Offset-Paging-Messpfaden und den neun Produkt-/Testpfaden des Offset-Standes `c191e0b4` keine Schnittmenge. Offset integriert parallel seine noch fehlende Bootstrap-Verdrahtung und den Binary-Rundlauf. Der B2-Modi-Slice nennt auch `jsoncodecv2`, B4 nennt `src/hexagon/ports/outbound/codec_satz.go`; bei deren Start gelten der erneute Pfadabgleich und der Bedarfsvorrang.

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

- **G5-Modellvergleich** — **Ausgang:** entschieden (Planner, 2026-12-22). Der Bestandstest führt sieben Konstrukte. `SPEC-171` Nr. 6 liefert für `ReferentialConstraint` weiterhin den Fund und den Marker an der zugeordneten Navigation. Der Test erwartet in `doc14` ausschließlich die markierte Navigation `Ns.T/N` und vergleicht das restliche Modell vollständig. M1 übernimmt den Fänger und den Testpfad; die Zusagenzeilenzahl und die vor dem Code gesetzte Marke bleiben (11 Zusagen, Marke 1700).
- **Schlüsselgleichheit** — **Ausgang:** entschieden (`SPEC-127` Nr. 19 k und `SPEC-172` Nr. 5). R4 führt Quell- und Zielschlüssel beider Schlüsselformen auf derselben Basis wie der gewöhnliche V2-Leser. Für Zeit-Schlüssel bindet `SPEC-172` Nr. 9 c/e die UTC-Identität, R4 und R9 führen SAP/ISO, Versatzgleichheit des Zeitpunkts, Fehlwerte und verwendbare Nachbarn.
- **Randformen der Linkseite (Implementer-Rückkante, 2026-12-22)** — **Ausgang:** entschieden durch `SPEC-127` Nr. 19 c/j/k und `SPEC-171` Nr. 3/6. Die konkrete Form entscheidet über unbekannt, vorläufig und vollständig. Invalidität des obersten Anzahlbefunds bleibt getrennt vom Fortsetzungsbefund. Positionen unlesbarer Quellen bleiben erhalten, die Baseline nimmt daraus keine Beobachtung an. Die bestehenden Fänger R3–R9 und M1 sind auf diese Klassen erweitert. Die Tabelle und ihre 11 Zeilen, Produktcode-Erwartung, Schätzung und Marke sind unverändert.
- **Startpfade** — **Ausgang:** entfallen (Planner, 2026-12-22). DateTimeOffset liegt in `done/`; der Pfadabgleich in §4 ermöglicht die parallele Lieferung mit Offset-Paging. Der Bedarfspfad hat bei konkurrierender Arbeit Vorrang.

| Operation | Fehlend oder leer | Fremd oder unbekannt | Ungültig oder widersprüchlich | Abbruch | Wiederholung | Fänger |
|---|---|---|---|---|---|---|
| Referenzbedingung markieren | Fehlend falsch, direkte leere Bedingung wahr, `SPEC-171` Nr. 6. | Unterstützter anderer EDM-Namensraum nach Nr. 3/6 ist gültig; fremder, EDMX, V3/V4 oder fremde Stelle entfallen nach Nr. 6. | Mehrfach bleibt deklariert, Fund und Auflösung nach Nr. 6. G5: deklarierter Marker am zugeordneten `Ns.T/N`, gesamtes übriges Modell und Fund erhalten. | XML-Kontext und Leserfehler nach `SPEC-171` Nr. 1. | Übertragung je Richtung, Vererbung und Assoziation nach `SPEC-171` Nr. 6. | M1, M2 |
| Argumente und Descriptor prüfen | Statische Fehler, nichtleere Liste nach `SPEC-127` Nr. 19 j. | Quell-Set/Typ unauflösbar, fremde Bindung oder Ziel nach j. | Doppelter Name, falsche Kardinalität, Bedingung oder Version nach j. | `SPEC-126` Nr. 1, Rang j. | Keine Änderung des Modells, j und `SPEC-126` Nr. 12. | R1 |
| Strom/JSON und oberste Hülle lesen | Wurzel/`d`/`results` fehlend oder leer gemäß `SPEC-127` Nr. 19 k Oberste Hülle. | Andere Wurzel-, d- und results-Typen und fremde Hüllenmitglieder nach k. | Byte-/Tiefengrenze, doppelte Namen, UTF-8/Restbytes gemäß k und `SPEC-126` Nr. 1–5. | k, `SPEC-126` Nr. 1–5, 13 a/b. | Ergebnislisten und Nullwert nach j/k. | R2, R3 |
| Quellidentität und Positionsbefund | Objekt ohne Identität oder nichtobjektive Quelle nach j/k Identität, Position/Key leer. | Fremder Typ, irrelevante Property, Marker/escaped Marker nach k Identität und Unbekannte Navigation. | Typ/Key ungültig, alle konkreten Mitglieder vorläufig, andere Quellen bleiben nach j/k. | Gilt nicht, reine Auswertung des gelesenen JSON; äußere Kontextprüfung nach k und `SPEC-126` Nr. 1. | Position und angeforderte Reihenfolge nach j, kein Zusammenführen nach k. | R3–R5, R9 |
| Einzel-Navigation lesen | Fehlend, reines deferred, roher Marker unbekannt; null vollständig, k Einzel-Navigation. | Nacktes Array, scalar, Objekt mit reservierten Hüllennamen oder escaped Marker nach k. | Schlüsselfehler, fremder/abstrakter Typ, gemischte Hüllenform nach k Einzel und Identität. | Gilt nicht, wie Quellidentität. | Gleiche Ergebnisbeobachtung je Aufruf, j/k. | R4–R6, R9 |
| Sammlungs-Navigation lesen | Fehlend/reines deferred/Marker unbekannt; leere gültige results vollständig, null oder results fehlt vorläufig, k Sammlung. | Fremde Form/Zusatzmitglieder, auch gemischt deferred+results, nach k Sammlung. | Nicht-Array-results, jedes eingebettete next, Anzahlform oder Zielidentität fehlerhaft nach k Sammlung. Verwendbare Ziele erhalten. | Gilt nicht, wie Quellidentität. | Ziel-Lesefolge auch bei Duplikaten, Anzahl zählt verschiedene Keys, k. | R5–R7, R9 |
| Oberste Anzahl und Fortsetzung | Fehlende count Nullwert, fehlender next Ende, leere Werte nach k Oberste Fortsetzung und Anzahl. | Fremde Formen, Marker-roh/escaped, nichtleerer Linktext, k. | Jeder unbrauchbare Befund unabhängig vom anderen, verwendbares Material bleibt, k. | Gilt nicht, wie Quellidentität. | Gleicher Befund, keine URL-Auflösung, j/k. | R8 |

| Konkurrierende Verstöße oder Modi | Vertragsort | Fänger |
|---|---|---|
| Statischer Argumentfehler, Kontext, unbekanntes Quell-Set, fremder oder falsch gebundener Descriptor | Prüfrang nach `SPEC-127` Nr. 19 j, jeder Fehler vor Read. | R1 |
| Byteverletzung und I/O desselben Reads; Kontext vor Read oder nach gültigem EOF; jedes JSON-Grammatikproblem vor Deutung | Rang nach `SPEC-126` Nr. 1–5 und 13 a/b, übernommen in `SPEC-127` Nr. 19 k. | R2 |
| Je zwei Strukturverstöße der Wurzel oder d, darunter fremdes Mitglied vor/hinter d/results; Hüllenfehler neben unbrauchbarer Anzahl/URL/Quelle | `SPEC-127` Nr. 19 k Oberste Hülle, `SPEC-172` Nr. 2 c: Hüllenfehler ist fatal, kein Teilbefund. | R3, R8, R9 |
| Typfehler und sonst verwendbarer Key derselben Identität, Quell-Key unlesbar bei vollständiger konkreter bzw. unbekannter Navigation | `SPEC-127` Nr. 19 j/k Identität, Typ vor Key, alle konkreten Befunde vorläufig, unbekannte bleiben unbekannt. | R4, R5, R9 |
| Anzahl/Schlüssel/Link ungültig und andere Ziele lesbar, alle Paare der eingebetteten konkreten Verstöße | `SPEC-127` Nr. 19 j/k, Sammlung: vorläufig bei mindestens einem Verstoß, lesbare Ziele stehen in Lesefolge. | R7, R9 |
| Oberste Anzahlform × oberster Fortsetzungsbefund, mit verwendbaren und unlesbaren Quellen | `SPEC-127` Nr. 19 k: unabhängige Befunde; bei ungültiger Quelle leerer Schlüssel, keine fatalen Datenfehler aus diesen Befunden. | R8, R9 |
| Zeit-Schlüssel an Quelle und Ziel bei Einzel- und Verbundschlüssel | `SPEC-172` Nr. 9 c/e und `SPEC-127` Nr. 19 j/k: UTC-Identität, ungültiger Zeitwert ohne verwendbaren Schlüssel. | R4, R9 |
| Fremde Struktur bei Einzel- und Sammlungsnavigation einschließlich Zusatz/Hüllennamen × vorhandenem verwendbarem Ziel | `SPEC-127` Nr. 19 k Einzel/Sammlung/Unbekannt: nur rein deferred oder Marker ist unbekannte Beobachtung; fremde Einzelhülle kein Ziel, Sammlungsarray bleibt lesbar. | R5, R6, R7 |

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
