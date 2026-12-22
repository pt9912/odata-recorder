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

**Bezug:** `LH-FA-17.g`, `LH-FA-17.f`, `LH-FA-18`, `LH-FA-11`, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md).

**Berührte Spec-Stellen:** `SPEC-127` Nr. 19 j und k · `SPEC-171` Nr. 3 und 6 · `SPEC-172` Nr. 1–5 und 9 c/e. **Wiederverwendete Spec-Stellen:** `SPEC-126` Nr. 1–5, 11–14 · `SPEC-127` Nr. 19 c/d · `SPEC-175` Nr. 4 · `SPEC-264` Nr. 3 a.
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

**Ziel:** V2-Metadaten halten deklarierte Referenzbedingungen je Assoziation fest. Der optionale V2-Codec liest eine aufgezeichnete Linkseite und liefert kanonische Quell- und Zielschlüssel, Teilbefunde mit verwendbaren Zielen, die unveränderte Quellenposition auch bei nicht lesbarer Identität, den gelesenen Kenntnisstand sowie die unabhängigen obersten Anzahl- und Fortsetzungsbefunde. Die strikte oberste Hülle und die konkreten vorläufigen Navigationsformen sind in `SPEC-127` Nr. 19 j/k entschieden. Die kanonische Identität der V2-Zeit-Schlüssel folgt `SPEC-172` Nr. 9 c und e. Zwei Schreibweisen mit demselben UTC-Zeitpunkt bezeichnen denselben Schlüssel. Die Übergabe erfolgt über `CodecSatz.Linkseiten`, `LinkseitenCodec.ParseLinkseite` und `model.Linkseite`. `Linkquelle` hält den kanonischen Quellschlüssel und die geordneten `Linkteilbefund`-Werte; `Linkziel.Typ` trägt nur ausdrücklich genannte gültige Typen. `Linkfortsetzung.Art` unterscheidet `LinkEnde`, `LinkURL` und `LinkUnbrauchbar`. Der gewöhnliche V2-Leser und der Linkseitenleser verwenden denselben Strom-, Typ- und Schlüsselmechanismus. Der bestehende Fund zur deklarierten Referenzbedingung bleibt erhalten; genau der Marker der zugeordneten Navigation wird im Modell wirksam (`SPEC-171` Nr. 6). Die Abnahmeproben führen die Positionsklasse wiederholter Descriptor-Namen, mehrere Ziel-Decoder im selben Aufruf, die isolierte Form von `results` sowie kanonisch gleiche und verschieden typisierte Zielschlüssel beim Anzahlabgleich. Bei Verbundschlüsseln führen die Abnahmeproben jede veränderte Teilmenge und jede Komponentenposition innerhalb der benannten Prüfgrenze. Die Prüfgrenzen dieser Fänger stehen in §6.

**Übernimmt** von [`slice-v2-linknachweis-baseline`](../in-progress/slice-v2-linknachweis-baseline.md) den Metadatenmarker, den Codec-Port und den V2-Linkseitenleser aus `SPEC-171` Nr. 6 und `SPEC-127` Nr. 19 j/k. Der Nehmer übernimmt den leeren Quellschlüssel und den unabhängigen unbrauchbaren Anzahlbefund. Aus einer unlesbaren Quellidentität entsteht kein Linknachweis; verwendbare Nachbarquellen derselben Seite und bei unbrauchbarer Anzahl sonst folgbare Fortsetzungen bleiben nach Nr. 19 c/k erhalten. Die Annahme des Nehmers umfasst in §1 und DoD außerdem den Abgleich expliziter Zieltypen mit dem tatsächlichen gewöhnlich importierten Typ und die getrennte Kettenauswertung gemeinsam gelesener Exchange-/Bindungsseiten in ihrer jeweiligen Prüffolge (`SPEC-127` Nr. 19 d/g/j, Vertragspräzisierung `258511ad`). Der Nehmer trägt dafür Importbindung, Aufrufstellen, Cache-/Kontextgrenze und Veröffentlichung. Diese Auswertung bleibt Gegenstand von `slice-v2-linknachweis-baseline`.

**Ausdrücklich NICHT in diesem Slice** — die Auswahl der aufgezeichneten Antworten, Kettenauswertung, Bindung des Codecs im Importsatz, Schlüsselabgleich und Veröffentlichung liegen bei [`slice-v2-linknachweis-baseline`](../in-progress/slice-v2-linknachweis-baseline.md). Das Zusammenführen der normalisierten Beobachtungen trägt [`slice-v2-linknachweis-modell`](../done/slice-v2-linknachweis-modell.md).

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst — die
Gate-Läufe und die fünf Closure-Pflichten darunter zählen nicht mit.

- [x] Der Metadatenadapter reicht den Marker für deklarierte Bedingungen aus dem V2-EDMX an die aufgelösten Navigationen weiter.
- [x] Der V2-Adapter implementiert `LinkseitenCodec`. Vertragsproben belegen Schlüssel, Quellenfolge, Teilbefunde, Fortsetzung und die Grenzen von Eingabe, Kontext und Lesen.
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
| `src/adapters/driven/odata/csdlv2`, `src/hexagon/model/service_model.go` | update | Marker der deklarierten Bedingung, Namensraum, Richtung und Vererbung |
| `src/hexagon/model/linkseite.go` und `src/hexagon/ports/outbound` | neu / update | neutrale Linkseite und optionaler Codec-Port |
| `src/adapters/driven/odata/jsoncodecv2` | neu / update | Linkseite prüfen, Quell- und Zielschlüssel des Sets lesen und Fortsetzungsbefund liefern |
| `src/hexagon/ports/outbound/outboundtest/metadata_codec_v2_funde.go` | update | G5 vergleicht bei `ReferentialConstraint` das vollständige Modell mit dem um den erwarteten Marker an `Ns.T/N` ergänzten Basismodell; der Fund bleibt erhalten. Alle übrigen Konstrukte behalten ihren vollständigen Gleichheitsvergleich. |
| Vertragsproben in CSDL- und JSON-Paket | neu | `LH-FA-17.g`, `LH-FA-18` mit verwendbaren, leeren, vorläufigen und fehlenden Befunden |

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| M1 | Direkte `ReferentialConstraint`-Deklaration in einem der drei EDM-Namensräume setzt den Marker unabhängig vom Inhalt, auch bei verschiedenem Namensraum der Association, `SPEC-171` Nr. 3/6. | Kreuzprodukt aus je drei Association-Namespaces, Kind in jedem der drei EDM-Namensräume, fremdem, leerem, EDMX-, V3- und V4-Namensraum, Inhalt leer/befüllt/mehrfach sowie direkt/alle anderen modellrelevanten Stellen und Verschachtelung. Fehlendes Kind eigenes Ergebnis. Vorhandenen Fund je Variante führen. Die bestehende `TestVertrag/G5_nie_als_unterstützt`-Probe (`doc14`) erwartet genau den Marker an `Ns.T/N` und vergleicht alle übrigen Modellteile sowie den erhaltenen Fund. `TestLinkbedingungDeklaration`, `TestLinkbedingungAndereStellen`, `TestVertrag/G5_nie_als_unterstützt`. | Namespace auf Parent beschränken, nur einen EDM-Namensraum zählen, beliebigen Namespace/Nachfahren zählen, nur gültigen Inhalt zählen oder bisherigen Fund streichen. | andere |
| M2 | Aufgelöste Assoziation reicht den Marker an beide Richtungen und geerbte Navigationen, `SPEC-171` Nr. 6. | Richtungs-, Vererbungs- und Aliasachsen kreuzen. Gleiches Rollenpaar in zwei verschiedenen Assoziationen mit verschiedenem Marker. `TestLinkbedingungNavigationen`. | Einen der Kopierpfade abschalten oder nur Rollenpaar zum Nachschlagen verwenden. | andere |
| R1 | Linkseitenleser übernimmt Argument- und Kontextvertrag, `SPEC-127` Nr. 19 j/k und `SPEC-126` Nr. 1. | Alle gemeinsamen Argumente und je Descriptor-Feld fehlend, leer, doppelt, fremd, falsche Kardinalität oder Bedingung. Prüfrang statisch, Kontext, Quell-Set, Modellbindung. Nullwert der Seite und null `Read`-Aufrufe je Abweisung. `TestLinkseiteSatz`, `TestLinkseiteVorpruefungen`, `TestLinkseiteModellbindung`, `TestLinkseiteTypableitung`. `TestLinkseiteDescriptorPaare` führt alle 680 Positionspaare bei Längen 2–16 mit beiden Ziel-Set- und Kardinalitätsvarianten, Kontext- und Quell-Set-Rang. `TestLinkseiteZielDecoderJeNavigation` führt sämtliche 8×8 Schlüsselartenpaare und ein drittes reales Ziel-Set mit zwei bzw. drei angeforderten Navigationen, alle Reihenfolgen, Kardinalität und direkte/abgeleitete Zielbindung. | Argumentprüfung oder Kontextpriorität pro Stelle verschieben. | andere |
| R2 | Byte-, Struktur- und Fehlergrenzen folgen dem V2-Collection-Leser, `SPEC-127` Nr. 19 k. | Exakte Byte-/Tiefengrenzen samt Nachbarn. UTF-8, Restbytes, doppelte Namen in beliebigen JSON-Objekten (auch in nicht angeforderten Mitgliedern) nach `SPEC-126` Nr. 4, I/O-Fehler zusammen mit gültigen, unvollständigen oder ungültigen Bytes, Kontext vor `Read` und nach gültigem EOF. `TestLinkseiteLesen`, `TestLinkseiteLesekontext`. | Je Grenze abschwächen, doppelte Namen an einer Objektstelle zulassen oder Lese- und Datenfehler vertauschen. | andere |
| R3 | Strikte Wurzel/`d.results`-Objekthülle, Rang und Fehlerort. Quellenpositionen und Navigationsbefunde stehen in gelesener bzw. angeforderter Folge, `SPEC-127` Nr. 19 j/k. | Wurzeln und `d`/`results` je Typform, fehlend, leer, V1-Array und fremde Mitglieder der Wurzel bzw. von d vor/hinter dem Pflichtmitglied. Alle Paare fataler Hüllenverletzungen mit Rang und Ort aus k. Mehrere Quellen, zwei Navigationen mit verschiedener Objekt- und Aufruffolge, leere Listen nicht nil; Wiederholung nach Änderung des ersten Ergebnisses. `TestLinkseiteHuelleUndLesefolge`, `TestLinkseiteQuellpositionUndWiederholung`. | Wrapper weglassen, V1-Hülle annehmen, unbekannte Hüllenmitglieder übergehen, leere Liste verwerfen, Nullwert bei fataler Hülle verfehlen oder Objektfolge statt Aufruffolge liefern. | andere |
| R4 | Schlüssel und Typprüfung folgen dem jeweiligen Set, `SPEC-127` Nr. 19 j/k, `SPEC-172` Nr. 3/5/9. | Quelle und Ziel je mit Einzel-/Verbundschlüssel und Wertfamilien aus Nr. 5, SAP-/ISO-Zeitformen, gleichem UTC-Zeitpunkt bei verschiedenen Versätzen und einem anderen UTC-Zeitpunkt. Metadaten fehlend, leer, falscher Typ, expliziter passender Set-Typ/abgeleiteter Typ/abstrakter oder fremder Typ/Alias/Präfix/falsche Form. Zielleerwert Typ nur ohne explizites Mitglied; gültiger Typ am Ziel exakt erhalten. Störwert URI. `TestLinkseiteKanonischeSchluessel`, `TestLinkseiteTypenUndUebrigeProperties`, `TestLinkseiteTypableitung`, `TestLinkseiteVerbundrandformen`. `TestLinkseiteZielDecoderJeNavigation` unterscheidet die jeweiligen Ziel-Set-Typen und kanonischen Einzel-/Verbundschlüssel in 9216 Aufrufen (F-2), einschließlich fehlender, Set-Typ- und abgeleiteter expliziter Typangaben. | URI als Ersatz nehmen, Metadaten-/Typrang umgehen, Kanonisierung auslassen, Versatz zur Schlüsselidentität hinzunehmen, ungültigen oder nicht genannten Typ liefern. | andere |
| R5 | Fehlendes, rein aufgeschobenes und roh redigiertes Mitglied liefern keinen Teilbefund, `SPEC-127` Nr. 19 k. | Für beide Kardinalitäten: fehlend, reines `__deferred` mit jedem JSON-Wert, roher Redaktionsmarker und escaped Marker. Alle gemischten Formen (deferred mit results/Key/sonstigem Mitglied), zusätzlich fremde konkrete Formen und beide explizite Leerformen. `TestLinkseiteKenntnisstand`, `TestLinkseiteUnlesbareQuelleMitNavigationen`. | Fehlendes Mitglied als vollständige Leere, reines deferred als Teilbefund, escaped Marker als redigiert oder gemischtes Objekt als unbekannt behandeln. | andere |
| R6 | Einzelrelation und Sammlung haben ihre jeweiligen V2-Formen, `SPEC-127` Nr. 19 k. | Einzel null und Entity, Sammlung results leer/befüllt je an beiden Kardinalitäten. Alle vier reservierten Namen je allein (außer pure deferred) und mit vorhandenem Key im Einzelobjekt, fremde Zusatzmitglieder im Sammlungswrapper je allein und mit verwendbaren results. Fehlendes/anders geformtes results, nacktes Array; innerhalb ausdrücklich erkannter results Zielobjekte mit irrelevanten Zusatzwerten. Status und genaue Zielmenge/Lesefolge. `TestLinkseiteKenntnisstand`. `TestLinkseiteReineResultsForm` führt fehlendes `results`, zwölf einzeln fremde `results`-Werte (darunter Objekt mit zwei Entity-Membern) und beide gültigen Array-Nachbarn mit eigenem erwarteten Befund. | Fremde Einzelhülle trotz Key als Ziel lesen, fremde Sammlungsform vollständig machen, fremden Wrapper als unbekannt auslassen oder brauchbare Resultate beim Zusatz verlieren. | andere |
| R7 | Eingebettete Fortsetzung, Anzahl- und Elementfehler mindern die Vollständigkeit und erhalten verwendbare Ziele, `SPEC-127` Nr. 19 c/k. | Jede Form vorhandener Fortsetzung (auch null/leer/Marker/fremd) und Anzahl fehlend, gleich, kleiner, größer, alle ungültigen Typ-/Zahlformen aus SPEC-172 Nr. 2 a. Rohduplikate gegen verschiedene Ziele sowie lesbare und unlesbare Zielobjekte/Nicht-Objekte an jeder Position, einzeln und kombiniert mit anderem Hüllenverstoß. `TestLinkseiteSammlungsbefunde`, `TestLinkseiteSammlungsverstoesse`, `TestLinkseiteUnlesbareSchluessel`. `TestLinkseiteAnzahlKanonischeIdentitaet` kreuzt acht Schlüsselarten, Einzel-/Verbundschlüssel, alle Paare der drei zulässigen Typangaben, alle Paare der zwei Leseformen und alle Positionspaare der Längen 2–4 bei Anzahl n−1/n/n+1. Verwendbare Ziele samt Typ und Lesefolge werden geprüft (F-4). `TestLinkseiteVerbundidentitaetAnzahl` führt die volle Teilmengenklasse der zwei-, drei- und vierteiligen Schlüssel, alle 28 Teilmengenmasken einschließlich der leeren, typisierte Werte an jeder Position, die Modellfolge gegenüber der Objektfolge, alle neun Typangabepaare, beide Zweierordnungen und sechs Dreierpermutationen mit Dublette sowie drei Anzahlnachbarn (V-1). | Eingebetteten Link ignorieren, rohe Zahl vergleichen, fremde Zahlform akzeptieren oder positives Ziel mit Fehler verwerfen. | andere |
| R8 | Oberste Anzahl und Fortsetzung sind unabhängig. Bei fehlerhafter Anzahl oder Fortsetzung bleiben die verwendbaren Seitenbefunde erhalten, `SPEC-127` Nr. 19 k. | Kreuzprodukt leer/fehlend/Marker-roh/Marker-escaped/fremder Typ/nichtleerer Linktext (auch relativ und nicht als URI geprüft) × Anzahl fehlend/gültig-0/gültig-positiv/alle ungültigen Formen aus SPEC-172 Nr. 2 a. Beide Ergebnisfelder und verwendbares Ziel prüfen, Ende und URL getrennt. `TestLinkseiteFortsetzungUndAnzahl`. | Unbrauchbares Ergebnis in Ende ändern, Marker decoded statt roh prüfen, Anzahlfehler als unbrauchbare URL melden, Zählbefund auslassen oder positiven Body verwerfen. | andere |
| R9 | Linkseite liest Schlüssel und Typ. Übrige Payload bleibt außen vor; eine unlesbare Quelle behält ihren Platz mit leerem Key und ihre konkreten Teilbefunde als vorläufig, `SPEC-127` Nr. 19 j/k. | Unbekannte, redigierte oder falsch geformte Nicht-Key-Property an Quelle/Ziel, dann gleiche Störung an jedem Key oder Typ. Nichtobjektive Quelle, Objekt ohne Key, ungültige Quelle mit gültigem/leeren/ungültigen konkreten Mitglied sowie fehlendem/deferred/redigiertem Mitglied. Gültige Nachbarentity vor und nach jedem Fehler, jedes Descriptor-Element und Fortsetzungsbefund prüfen. Ungültige Zone/Präzision je Zeit-Key, lesbare Ziele bleiben bei objektiver unlesbarer Quelle erhalten. `TestLinkseiteTypenUndUebrigeProperties`, `TestLinkseiteUnlesbareSchluessel`, `TestLinkseiteVerbundrandformen`, `TestLinkseiteQuellpositionUndWiederholung`, `TestLinkseiteUnlesbareQuelleMitNavigationen`. | Vollständigen Entity-Decoder auf irrelevante Daten anwenden, ungültige Identität als gültig markieren, Position verlieren, Befund vollständig lassen, unbekannte Navigation materialisieren oder verwendbare Nachbarn verlieren. | andere |

**Mutationsmessung des Implementers (2026-12-22).** Im netzlosen Docker-Lauf mit 4 CPU, 4 GiB und ohne Mount wurde der unveränderte Quellstand zuerst in beiden betroffenen Paketen geprüft. Je Mutation lief ein eigener `go test -count=1 -run`-Prozess gegen die isolierte Änderung und anschließend wurde die Ausgangsdatei wieder eingesetzt. 93 von 93 Änderungen wurden vom jeweils genannten Test aus dem Vertragsgrund rot gesehen. Messender: Implementer. Die Ein-Minuten-Hostlast lag vor den Mutationsprozessen zwischen 10,43 und 14,89 und danach zwischen 10,43 und 14,89. Die Zahlen sind Prozesszählungen deterministischer Fänger. Der entfernte Ringabbruch liefert nach 10 s den Test-Timeout mit `typAbgeleitet` im Stack. Die G5-Gegenproben melden den falschen Marker bei `Documentation`, den fehlenden Marker bei `ReferentialConstraint` und den fehlenden Fund. Die vollständigen Paket-Nullproben nach G5-Nachzug waren grün (`csdlv2` 54,704 s, `jsoncodecv2` 65,529 s). Das Mutationsprotokoll trägt SHA-256 `a9bb16107e5661babbd3f3568591910f508da95dabc9840f1c2f26f1eebf5346`. Die Fixture-Dateien `linkbedingung_test.go` und `linkseite_test.go` sowie `metadata_codec_v2_funde.go` wurden auf Rohbytes gegengelesen (`LC_ALL=C grep -P`); die JSON-Escapes entstehen aus `esc` oder Bytewerten.

| Zusage | Isolierende Änderungen (je rot) | Roter Test | Prozesse |
|---|---|---|---:|
| M1 | `M1-falsche-stelle` | `TestLinkbedingungAndereStellen` | 1/1 |
| M1 | `M1-inhalt`, `M1-namespace`, `M1-verschachtelt`, `M1-mehrfach`, `M1-fund`, `M1-ein-EDM-namensraum`, `M1-fremder-namensraum`, `M1-opak-nachfahre` | `TestLinkbedingungDeklaration` | 8/8 |
| M1 | `M1-G5-fremdmarker`, `M1-G5-marker-fehlt`, `M1-G5-fund-fehlt` | `TestVertrag/G5_nie_als_unterstützt` | 3/3 |
| M2 | `M2-richtung`, `M2-vererbung`, `M2-alias`, `M2-assoziation` | `TestLinkbedingungNavigationen` | 4/4 |
| R1 | `R1-wirksamer-name`, `R1-eindeutigkeit`, `R1-quellbindung`, `R1-bedingung`, `R1-zieltyp`, `R1-ziel-pfad`, `R1-zieltyp-unaufloesbar` | `TestLinkseiteModellbindung` | 7/7 |
| R1 | `R1-argument-ctx`, `R1-argument-src`, `R1-argument-grenze`, `R1-argument-entitySet`, `R1-argument-version`, `R1-leere-liste`, `R1-leerer-name`, `R1-leeres-ziel`, `R1-doppelt`, `R1-rang-statisch`, `R1-rang-quellset`, `R1-ziel-name`, `R1-kardinalitaet` | `TestLinkseiteVorpruefungen` | 13/13 |
| R2 | `R2-kontext-vorread`, `R2-kontext-nach-EOF` | `TestLinkseiteLesekontext` | 2/2 |
| R2 | `R2-byte-grenze`, `R2-byte-anforderung`, `R2-tiefe`, `R2-doppelte-namen`, `R2-utf8`, `R2-restbytes`, `R2-stromfehler-vorrang`, `R2-stromfehler-verworfen` | `TestLinkseiteLesen` | 8/8 |
| R3 | `R3-d-typ`, `R3-ergebnisse-pflicht`, `R3-ergebnisse-typ`, `R3-fremde-wurzel`, `R3-fremd-in-d`, `R3-leere-liste`, `R3-quellfolge`, `R3-navfolge` | `TestLinkseiteHuelleUndLesefolge` | 8/8 |
| R4 | `R4-ziel-set`, `R4-schluessel-versatz`, `R4-schluessel-string`, `R4-verbund` | `TestLinkseiteKanonischeSchluessel` | 4/4 |
| R4 | `R4-ableitung-grenze`, `R4-ring-ohne-abbruch` | `TestLinkseiteTypableitung` | 2/2 |
| R4 | `R4-typ-standard`, `R4-typ-abstrakt`, `R4-typ-fremd`, `R4-typ-alias`, `R4-typ-explizit-verloren` | `TestLinkseiteTypenUndUebrigeProperties` | 5/5 |
| R5 | `R5-marker`, `R5-deferred`, `R5-gemischt`, `R5-fehlend` | `TestLinkseiteKenntnisstand` | 4/4 |
| R6 | `R6-einzel-sammlung`, `R6-einzel-null`, `R6-einzel-huelle`, `R6-sammlung-fremd` | `TestLinkseiteKenntnisstand` | 4/4 |
| R7 | `R7-next`, `R7-fremde-glieder`, `R7-rohanzahl`, `R7-anzahl-kleiner`, `R7-anzahl-groesser`, `R7-anzahl-form`, `R7-unlesbares-ziel`, `R7-positive-behalten` | `TestLinkseiteSammlungsbefunde` | 8/8 |
| R8 | `R8-count-unbrauchbar`, `R8-count-abbruch`, `R8-next-ende`, `R8-next-marker`, `R8-next-url-text`, `R8-next-abbruch` | `TestLinkseiteFortsetzungUndAnzahl` | 6/6 |
| R9 | `R9-quelle-position` | `TestLinkseiteQuellpositionUndWiederholung` | 1/1 |
| R9 | `R9-nicht-key` | `TestLinkseiteTypenUndUebrigeProperties` | 1/1 |
| R9 | `R9-mehrere-navigationen` | `TestLinkseiteUnlesbareQuelleMitNavigationen` | 1/1 |
| R9 | `R9-unlesbare-quelle`, `R9-uri-ersatz`, `R9-null-key` | `TestLinkseiteUnlesbareSchluessel` | 3/3 |

**Fixrunde F-1–F-4 (2026-12-22).** Der Gegenstand ist die Fängerklasse aus dem eingefrorenen [Review-Report](../../../reviews/2026-12-22-slice-v2-linkseiten-codec-review.md). Die vier Fänger stehen am unveränderten Produktcode; die Fokus-Nullprobe der vier Tests und die gemeinsame Nullprobe `TestLinkseite*` sind grün. Acht isolierte Mutationen (je ein `go test -count=1 -run`-Prozess) wurden ursächlich rot gesehen. Messender: Implementer, netzloser Docker-Scratch mit 4 CPU, 4 GiB und ohne Mount. Ein-Minuten-Hostlast vor den Prozessen 8,45–10,50, danach 9,85–10,50. Das Protokoll trägt SHA-256 `5ead733be1106f440731d0facee819057e512212976063f32935cf4005d0ab5b`. Die erweiterten Fixtures in `linkseite_test.go` wurden auf Rohbytes gegengelesen (`LC_ALL=C grep -P`); Unicode-Escapes und der Slash-Escape entstehen aus `esc` bzw. Bytewerten.

| Befund · Zusage | Klasse und Fänger | Isolierende Änderung | Roter Prozess und Grund | Ein-Minuten-Last vor/nach |
|---|---|---|---|---|
| F-1 · R1 | `TestLinkseiteDescriptorPaare`: 680 Positionspaare (Längen 2–16, Abstände 1–15) × zwei Ziel-Set-Namen × zwei Kardinalitäten × zwei Kontextzustände × drei Quell-Set-Zustände = 16320 Abweisungen. Je Länge ein gültiges Modell mit verschiedenen, auch nur durch Groß-/Kleinschreibung unterscheidbaren Namen. | `F1-adjacent-only`: nur Vorgängername entscheidet. | 1/1 rot: Abstand 2, Positionen 0/2 führen Erfolg und zwei Reads statt `ErrUngueltig`, Nullseite und null Reads. Kontext- und Quell-Set-Rang verfehlt. | 8,45 / 9,85 |
| F-1 · R1 | derselbe Fänger über alle Positionen | `F1-nur-erster-name`: nur Doppelungen des ersten Namens zählen. | 1/1 rot: Positionen 1/2 der Länge 3 führen Erfolg und zwei Reads; die Position war im Review-Beispiel ungeführt. | 9,85 / 9,85 |
| F-2 · R1/R4 | `TestLinkseiteZielDecoderJeNavigation`: 8×8 Schlüsselartenpaare mit drittem Ziel-Set, zwei Kardinalitätszuordnungen, beide Set-Typ-Zuordnungen (direkt mit Einzelschlüssel, abgeleitet mit Verbundschlüssel), drei Typangaben, sechs Permutationen und zwei Aufruflängen (2/3) ergeben 9216 Aufrufe. Je Teilbefund werden der kanonische Schlüssel, explizite Typangabe und Lesefolge verglichen. | `F2-first-target`: erster Ziel-Decoder dient allen folgenden Descriptoren. | 1/1 rot: der zweite Teilbefund verliert den verwendbaren Schlüssel, beispielsweise Einzelziel mit String-Key beim Decoder eines Verbundziels. | 9,85 / 9,85 |
| F-2 · R1/R4 | derselbe Fänger mit drei tatsächlich gebundenen Ziel-Sets | `F2-dritter-deuter`: der dritte Descriptor verwendet den zweiten Ziel-Decoder. | 1/1 rot: der dritte Teilbefund verliert seinen gültigen Schlüssel, wird vorläufig; der dritte Descriptor lag jenseits der zwei im Review genannten. | 9,85 / 10,50 |
| F-3 · R6 | `TestLinkseiteReineResultsForm`: fehlendes `results`, zwölf fremde Formvertreter (null, beide Boolean, drei Zahlen, leerer/nichtleerer String, vier Objektformen), leeres und befülltes Array = 15 Aufrufe, jeweils ohne Zusatzglied. | `F3-results-type`: Array-Typprüfung entfernt. | 1/1 rot: `results:null` wird vollständig mit leerer Zielmenge. | 10,50 / 10,50 |
| F-3 · R6 | derselbe Fänger mit befüllten Objektformen | `F3-results-zwei-member`: allein Objekte mit zwei Member-Werten passieren die Array-Typprüfung. | 1/1 rot: Objekt mit `x:{Id:2}` und `y:{Id:3}` liefert zwei künstliche Ziele statt vorläufiger Leere; der zweite Member war im ursprünglichen Review-Beispiel ungeführt. | 10,50 / 10,50 |
| F-4 · R7 | `TestLinkseiteAnzahlKanonischeIdentitaet`: acht Schlüsselarten × Einzel/Verbund × 3×3 Typangaben × 2×2 Leseformen × alle zehn Positionspaare der Längen 2–4 × drei Anzahlen = 17280 Aufrufe. Gleichwertige SAP-/ISO-, Decimal-, Int-, Guid-, String-, Boolean- und DateTime-Schreibweisen; Boolean hat eine lexikalische Form je Wahrheitswert. Verschiedener Nachbarschlüssel, Anzahlgleichheit und beide Anzahlnachbarn, Status und vollständige Ziel-Lesefolge mit Typ. | `F4-type-in-count`: expliziter Typ wird dem Zählschlüssel hinzugefügt. | 1/1 rot: Decimal 12.5 und 125e−1 sowie SAP/ISO desselben UTC-Zeitpunkts bei unterschiedlichen Typangaben und Anzahl 1 liefern vorläufig statt vollständig; Anzahl 2 erhält umgekehrt den falschen Abschluss. | 10,50 / 10,38 |
| F-4 · R7 | derselbe Fänger für weitere Schlüsselarten | `F4-typ-bei-stringkey`: nur String-Schlüssel zählen zusätzlich den expliziten Typ. | 1/1 rot: gleicher kanonischer Schlüssel `'a''b'` mit und ohne Set-Typ bei Anzahl 1 wird vorläufig, bei Anzahl 2 vollständig; String war im Review-Beispiel ungeführt. | 10,38 / 10,38 |

**Verifikationsnachzug V-1 (2026-12-22).** Der Fänger `TestLinkseiteVerbundidentitaetAnzahl` erweitert die Klasse verschiedener kanonischer Schlüssel gemäß `SPEC-127` Nr. 19 k und `SPEC-126` Nr. 11. Zwei Komponenten werden mit allen 64 Paaren der acht Schlüsselarten geführt. Jeweils 16 Modelle für drei und vier Komponenten führen die acht zyklischen Mischungen der Schlüsselarten und acht gleichartige Schlüssel. Jede der acht Schlüsselarten steht damit in jeder Komponentenposition. Je Modell werden alle Teilmengen der veränderten Werte ausgeführt (einschließlich der leeren Teilmenge); dies ergibt 64×4 + 16×8 + 16×16 = 640 Modell-Teilmenge-Kombinationen. Alle neun Typangabepaare (fehlend, Set-Typ, abgeleiteter Typ), sechs Anordnungen der drei Ziele inklusive Dublette und beide Zweierordnungen, je mit Anzahl n−1/n/n+1, führen 138240 Aufrufe. Die Erwartung entsteht aus kanonischen Literalen der Fixture; unveränderte Komponenten sind jeweils in ihren gleichwertigen Leseschreibweisen enthalten. Die Schlüsselteile werden im Objekt entgegen der Modellfolge geschrieben. Die beiden Nullproben waren grün (isolierter Fänger 2,719 s, gemeinsames `TestLinkseite*` 3,496 s), ebenso das gemeinsame Raster unter Race (17,404 s). Dies sind Paketzeiten der selektierten Läufe. Drei getrennte `go test -count=1 -run`-Prozesse wurden ursächlich rot gesehen. Messender: Implementer, Scratch ohne Netz und Mount, 4 CPU, 4 GiB. Das Protokoll trägt SHA-256 `e4fe2e31951518a4a5a70a7a98aff8096f6ef1f83329ab783f4170ed0556e5fa`. Die erweiterte Datei `linkseite_test.go` wurde auf Rohbytes gegengelesen (`LC_ALL=C grep -P`); Unicode-Escapes entstehen weiterhin aus `esc`.

| Zusage | Änderung | Roter Prozess und Grund | Ein-Minuten-Last vor/nach |
|---|---|---|---|
| V-1 · R7/F-4 | `R7-F4-composite-tail`: bytegleicher Verifier-Mutant (SHA-256 `0dffc63c08e0af9a24d05e2c210692a8fd084c7883eb8270d62ae1aa8fe77c3f`), Zähler zählt bei `Teil=` nur den Rest hinter dem letzten Komma. | 1/1 rot, `TestLinkseiteVerbundidentitaetAnzahl`: variierender String-Teil bei konstantem Id, zwei verschiedene Schlüssel trotz Dublette und Anzahl 1 falsch vollständig. | 7,91 / 7,91 |
| V-1 · R7/F-4 | `V1-verbund-ohne-M1`: Zählschlüssel ohne mittleren Teil `M1` bei mindestens drei Komponenten. | 1/1 rot, derselbe Fänger: allein der boolesche Mittelteil wechselt true/false, die Randteile bleiben gleich, Anzahl 1 falsch vollständig. Diese Komponentenposition liegt außerhalb des Zweierbeispiels im Befund. | 7,91 / 7,91 |
| V-1 · R7/F-4 | `V1-verbund-ohne-M2`: Zählschlüssel ohne zweiten Mittelteil `M2` bei vier Komponenten. | 1/1 rot, derselbe Fänger: allein der Int32-Mittelteil wechselt 12/13; die drei übrigen Teile sind gleich, Anzahl 1 falsch vollständig. Diese Komponentenposition liegt außerhalb des Zweierbeispiels im Befund. | 7,91 / 8,16 |


**Unabhängige V-1-Nachprüfung (Verifier, 2026-12-22).** [Nachprüfbericht](../../../reviews/2026-12-22-slice-v2-linkseiten-codec-verifikation-nachpruefung.md) auf exakt `28cb7e39`, Tree `31959c1ddd393fe42e8ae4aa69742e1304244632`. Der Verifier hat aus dem Vertragswortlaut alle 28 Teilmengenmasken der Komponentenzahlen 2–4, 640 Modell-Teilmenge-Kombinationen sowie 138240 tatsächliche Aufrufe im benannten Fänger unabhängig nachgerechnet. Nullprobe `TestLinkseiteVerbundidentitaetAnzahl` grün (2,655 s). Drei isolierte Mutationsprozesse ohne Detektor je einmal kausal rot, keine Übersetzungs-, Aufbau- oder Zeitgrenzenfehler. Messender: Verifier, 4 CPU/4 GiB, Lock 15:41:56–15:42:26 MEZ. Protokoll SHA-256 `cded7bb7ab0775f2266dcad2156571133d9668a2a1495362793185dbc20469d7`.

| Zusage | Unabhängige Mutation | Roter Fänger und Ursache | Rot/Prozesse | Ein-Minuten-Last vor/nach |
|---|---|---|---|---|
| V-1 · R7/F-4 | `original-tail`: unverändert die ursprüngliche V-1-Mutation `R7-F4-composite-tail` | `TestLinkseiteVerbundidentitaetAnzahl`: zwei verschiedene String-Verbundschlüssel bei konstantem Id, eine Dublette und count=1 ergeben fälschlich complete statt partial; alle Zielwerte erhalten. | 1/1 | 7,91 / 7,91 |
| V-1 · R7/F-4 | `boolean-middle`: selektiv nur booleschen zweiten Mittelteil M2 bei vier Komponenten ignorieren | Derselbe Fänger: M2 wechselt true/false, die drei übrigen Teile und alle Zielwerte bleiben gleich; eine Dublette und count=1 ergeben fälschlich complete statt partial. | 1/1 | 7,91 / 7,91 |
| V-1 · R7/F-4 | `both-middle`: Vierfachschlüssel auf seine beiden Randteile projizieren | Derselbe Fänger: im gemischten String/Boolean/Int32/Int64-Schlüssel wechselt allein M1 true/false, M2 und Randteile sind kanonisch gleich; count=1 fälschlich complete statt partial, alle Zielwerte bleiben erhalten. | 1/1 | 7,91 / 7,68 |

Die unabhängige Nullprobe begann bei Hostlast 7,42 und endete bei 7,91. Zeitangaben sind Einzelwerte des Hosts. Die Verifikation schließt die V-1-Klasse innerhalb der in §6 angegebenen Prüfgrenzen. Die übrigen Fänger und ihre unabhängigen Nachproben bleiben im eingefrorenen ursprünglichen Prüfbericht belegt.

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
ueberschreitung: 1800 | Die Review-Fänger F-1–F-4 ergänzen 192 Testzeilen für alle Positions-/Abstandspaare der Prüfgrenze, getrennte Ziel-Decoder, isolierte Hüllenformen und kanonische Zählidentität. Die Messung beträgt 1777 Zeilen; die Marke bleibt 1700.
ueberschreitung: 1900 | Verifier-Nachzug V-1 ergänzt 99 Testzeilen für jede Komponentenposition und Teilmengenkombination der Prüfgrenze, typisierte Verbundschlüssel, Zielreihenfolge und vollständige Zählidentität. Die tatsächliche Messung nach beiden Fänger-Nachzügen beträgt 1876 Zeilen; die Marke bleibt 1700.
~~~

**Messung:** `git diff --numstat` von der Slice-Basis über die 14 Messpfade ergibt 1817 Einfügungen und 59 Löschungen, zusammen 1876 Zeilen bei Marke 1700 (Auslastung 1,104). Davon 456 Produktcode-Zeilen und 1420 Testzeilen; kein neuer Fake. Die Fixrunde F-1–F-4 ergänzt 192 Testzeilen, der Verifier-Nachzug V-1 weitere 99 in `linkseite_test.go`; die Überschreitungen sind im Block bis 1800 bzw. 1900 begründet. Die im Plan gesetzte Metrik zählt beide. Es sind ausschließlich zusätzliche Testzeilen im bestehenden `linkseite_test.go`. Die 14 Blockpfade sind von den 18 Offset-Blockpfaden und den aktuellen Cursor-Blockpfaden getrennt; die Messung zählt keine fremden Produkt-/Testzeilen. Der Meldetrigger nach `SPEC-128` Nr. 9 ist bei 1,104 eingetreten; die tatsächliche Neurechnung des Architect und ihr unverändertes Formelergebnis sind in §7 dokumentiert. Die vor dem Code gesetzte Marke und die begründeten Überschreitungseinträge bleiben.

**Kollisionen:** Die integrierte Basis enthält [`slice-v2-datetimeoffset`](../done/slice-v2-datetimeoffset.md) einschließlich `src/adapters/driven/odata/csdlv2/aufloesen.go`, `src/adapters/driven/odata/jsoncodecv2/entity.go` und `src/hexagon/model/service_model.go`. [`slice-v2-linknachweis-modell`](../done/slice-v2-linknachweis-modell.md) liegt in `done/` und nimmt kanonische Schlüssel als Werte entgegen. Der Codec verwendet dieselbe Schlüsselbildung wie der V2-Entity-Leser. Pfadabgleich am Start, 2026-12-22: die 13 Messpfade am Start und der vor seiner Änderung ergänzte G5-Testpfad (insgesamt 14) haben mit den 17 Offset-Paging-Messpfaden und den neun Produkt-/Testpfaden des Offset-Standes `c191e0b4` keine Schnittmenge. Die parallel entstandene Offset-Lieferung hat am verifizierten Fixstand 18 Messpfade; diese bleiben disjunkt zu den 14 Codec-Pfaden. Die nach ihrer Integration gestartete Cursor-Lieferung ändert dessen unabhängige Modell- und Mock-Pfade. Der nachfolgende Snapshot-/B2-Abschluss-Slice nennt ebenfalls `jsoncodecv2`; B4 nennt `src/hexagon/ports/outbound/codec_satz.go`. Bei deren Start gelten der erneute Pfadabgleich und Bedarfsvorrang.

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

- **G5-Modellvergleich** — **Ausgang:** entfallen (Planner, 2026-12-22). Der Bestandstest führt sieben Konstrukte. `SPEC-171` Nr. 6 liefert für `ReferentialConstraint` weiterhin den Fund und den Marker an der zugeordneten Navigation. Der Test erwartet in `doc14` ausschließlich die markierte Navigation `Ns.T/N` und vergleicht das restliche Modell vollständig. M1 übernimmt den Fänger und den Testpfad; die Zusagenzeilenzahl und die vor dem Code gesetzte Marke bleiben (11 Zusagen, Marke 1700).
- **F-1 (R1)** — **Ausgang:** entfallen (Fänger-Nachzug §3). Der Fänger `TestLinkseiteDescriptorPaare` belegt jede der 680 Positionen/Abstandskombinationen bis Länge 16 und den statischen Prüfrang. Beide Gegenproben aus §3 rot.
- **F-2 (R1/R4)** — **Ausgang:** entfallen (Fänger-Nachzug §3). Der Fänger `TestLinkseiteZielDecoderJeNavigation` belegt die je Descriptor gebundene Zielidentität in zwei- und dreigliedrigen Aufrufen. Beide Gegenproben aus §3 rot.
- **F-3 (R6)** — **Ausgang:** entfallen (Fänger-Nachzug §3). Der Fänger `TestLinkseiteReineResultsForm` belegt die einzeln fremden Typformen ohne Zusatzglied und die gültigen Nachbarn. Beide Gegenproben aus §3 rot.
- **F-4 (R7)** — **Ausgang:** entfallen (Fänger-Nachzug §3). Der Fänger `TestLinkseiteAnzahlKanonischeIdentitaet` belegt die kanonische Zählidentität bei verschiedenen expliziten Typangaben und Schlüsselarten. Beide Gegenproben aus §3 rot.
- **V-1 (R7/F-4)** — **Ausgang:** entfallen (Fänger-Nachzug §3 und unabhängige Nachprüfung §7). `TestLinkseiteVerbundidentitaetAnzahl` führt jede Schlüsselteilmenge der Prüflängen 2–4 unabhängig, kanonische Werte, explizite Typen, Zielreihenfolge und Anzahlnachbarn. Drei isolierte Mutationen ursächlich rot, einschließlich der beiden mittleren Komponenten. Die [gezielte Verifier-Nachprüfung](../../../reviews/2026-12-22-slice-v2-linkseiten-codec-verifikation-nachpruefung.md) auf `28cb7e39` bestätigte die vollständige Klasse der deklarierten Grenze mit den drei unabhängigen Mutationen (Original, selektiver boolescher M2-Verlust, Projektion auf beide Randteile), je 1/1 kausal rot.

Die [Review-Befunde](../../../reviews/2026-12-22-slice-v2-linkseiten-codec-review.md#findings) am Stand `2ebca3b1` betreffen die Nachweisgrenze bestehender Zusagen. Die Fixrunde ändert deren Fänger im gemessenen Testpfad.

- **Schlüsselgleichheit** — **Ausgang:** entfallen (`SPEC-127` Nr. 19 k und `SPEC-172` Nr. 5). R4 führt Quell- und Zielschlüssel beider Schlüsselformen auf derselben Basis wie der gewöhnliche V2-Leser. Für Zeit-Schlüssel bindet `SPEC-172` Nr. 9 c/e die UTC-Identität, R4 und R9 führen SAP/ISO, Versatzgleichheit des Zeitpunkts, Fehlwerte und verwendbare Nachbarn.
- **Randformen der Linkseite (Implementer-Rückkante, 2026-12-22)** — **Ausgang:** eingetreten. Die verbleibende Auswertung übernimmt [`slice-v2-linknachweis-baseline`](../in-progress/slice-v2-linknachweis-baseline.md) in §1/DoD. Entschieden durch `SPEC-127` Nr. 19 c/j/k und `SPEC-171` Nr. 3/6. Die konkrete Form entscheidet über unbekannt, vorläufig und vollständig. Invalidität des obersten Anzahlbefunds bleibt getrennt vom Fortsetzungsbefund. Positionen unlesbarer Quellen bleiben erhalten, die Baseline nimmt daraus keine Beobachtung an. Die konkreten Fänger und ihre Mutationsmessung stehen in §3; die Ergebnislisten sind eigene Werte, der Linkleser nutzt den gemeinsamen Typcache je Aufruf. Der Empfänger führt die konkret benannten Modellwerte in §1 und DoD sowie in I7/I8/I10 und nimmt die in `258511ad` präzisierte Typgleichheit und gemeinsame importlokale Exchange-Lesung mit getrenntem Kettenbefund, Kontextvorrang und Provenienz in I6/I7/I9/I10/P4 und §6 an. Die Sendung umfasst nur diese Auswertung und die bestehende Codec-Integration im Import.
- **Prüfgrenzen** — **Ausgang:** entfallen (Prüfgrenze entschieden und in der Verifikation bestätigt; die folgenden akzeptierten Negative zur unbeschränkten Menge bleiben mit Grund und Betriebsfolge). `TestLinkseiteTypableitung` führt jede Ring- und Kettenlänge von 1 bis 128 an der Quelle, am Ziel und bei der Zielbindung. Der Grund der Längengrenze ist die endliche Größe des generierten Handmodell-Rasters; die über 128 hinaus reichende Menge von Ketten- und Ringlängen ist unbeschränkt. Folge im Betrieb: der Besuchsalgorithmus entscheidet auch größere Handmodelle, der empirische Laufzeitbeleg reicht bis Länge 128. Das Lese-Gerüst prüft in `TestLinkseiteLesen` die Tiefengrenze 512 auf beiden Strukturarten, alle Zweiteilungen eines Referenzbodys und die Duplikatstellen der Linkseitenform; die vollständigen Bestandsproben des gemeinsamen Scanners laufen im Paket. Die Menge aller möglichen JSON-Objektbäume ist unbeschränkt. Grund der Prüfgrenze ist das gemeinsam verwendete Lese-Gerüst; der Linkseiten-Einstieg wird mit neun Objektpositionen und zwei Namenskodierungen geprüft. Folge im Betrieb: der direkte Pfadbeleg für Duplikate reicht bis zu diesen Formen; die Bestandsproben des generischen Scanners tragen seine Grammatik.
- **Prüfgrenzen F-1–F-4** — **Ausgang:** entfallen (Prüfgrenze entschieden und in der Verifikation bestätigt; die folgenden akzeptierten Negative zur unbeschränkten Menge bleiben mit Grund und Betriebsfolge). F-1: Alle 680 Positionspaare der Listenlängen 2–16 und Abstände 1–15 werden bei 16320 Abweisungen geführt. Die Liste hat im Port keine Längengrenze. Grund der Prüfgrenze ist das endliche Paar-Raster bei mehreren konkurrierenden Argumentzuständen. Folge im Betrieb: Ein positionsabhängiger Defekt jenseits dieser Grenze kann eine doppelt angeforderte Navigation bis zur Modellprüfung oder zum Lesen durchlassen; die Produktprüfung verwendet die Menge bytegleich gesehener Namen für jede Länge. F-2: Die 9216 Aufrufe führen zwei und drei angeforderte Descriptoren über alle sechs Permutationen von drei realen Ziel-Sets, 64 Schlüsselartenpaare und die deklarierten Typformen. Beliebig lange Descriptor-Listen mit jeweils eigenen Ziel-Sets bilden eine unbeschränkte Menge. Grund: die generierten Aufrufe prüfen jeden Decoderplatz bis Position 3 mit unterschiedlich gebundenem Typ; Folge im Betrieb: ein Defekt erst ab dem vierten Decoder könnte außerhalb des empirischen Belegs ein Ziel verlieren. F-3: Die Typklasse von `results` wird mit zwölf fremden Vertretern geführt; die Menge beliebiger Objektbäume ist unbeschränkt. Grund: für die Formverletzung entscheidet der JSON-Knotentyp, die Gegenprobe führt ein Objekt mit bis zu zwei verwendbaren Entity-Membern. Folge im Betrieb: der direkte Formbeleg deckt diese Objektformen, die gemeinsame Scannerprobe trägt die Grammatik. F-4: Die 17280 Aufrufe führen alle zehn Positionspaare bis Listenlänge 4, alle acht Schlüsselarten mit je zwei gleichwertigen Schreibweisen und einem verschiedenen Schlüssel (Boolean je eine Schreibweise), sowie beide Schlüsselformen und alle neun Typangabepaare. Werte, Schreibweisen und Listenlängen jenseits dieser Grenze bilden eine unbeschränkte Menge. Grund: das endliche Raster kreuzt die Wertfamilien und die Gleichheits-, Typ-, Positions- und Anzahlachsen; die Bestandsproben des gemeinsamen Schlüsselmechanismus tragen die weitere Grammatik. Folge im Betrieb: ein positions- oder wertabhängiger Defekt jenseits des Rasters könnte einen Anzahlbefund fälschlich vorläufig oder vollständig machen.
- **Prüfgrenze V-1** — **Ausgang:** entfallen (Prüfgrenze entschieden und in der Verifikation bestätigt; die folgenden akzeptierten Negative zur unbeschränkten Menge bleiben mit Grund und Betriebsfolge). Vollständig geführt sind die 28 Teilmengenmasken der Komponentenzahlen 2, 3 und 4 (4/4, 8/8, 16/16, einschließlich der leeren Teilmenge) und alle acht Schlüsselarten an jeder Komponentenposition. Die Typkombinationen bei zwei Komponenten sind vollständig (64/64), bei drei Komponenten 16/512 und bei vier Komponenten 16/4096 (gleichartige und zyklisch gemischte Typen). Grund der Begrenzung ist das endliche Kreuzprodukt der Komponenten- und Wertklassen; beliebig viele Komponenten und darüber hinausgehende Typkombinationen bzw. konkrete Werte bilden die ungeführte Menge. Die direkten Aufrufe führen Zielarrays mit zwei oder drei Elementen, beide Zweierordnungen und alle sechs Dreierordnungen mit einem duplizierten Schlüssel; jede der neun Typangabepaarungen ist enthalten, die Dublette trägt die Typangabe des zweiten Ziels. Unabhängige dritte Typangaben, größere Zielarrays und weitere Schlüssel-Wertformen bleiben außerhalb dieses endlichen Verbundrasters; die F-4- und Bestandsproben des gemeinsamen Schlüsselmechanismus führen ihre jeweils genannten Formen. Folge im Betrieb: Ein nur bei größeren Komponentenzahlen, anderen Typkombinationen, längeren Ziellisten oder speziellen Werten wirkender Verlust eines Schlüsselteils könnte zu einem falschen Vollständigkeitsbefund führen. Die drei Mutationen belegen die Identitätsklasse bis zu den benannten Grenzen, darunter die mittleren Komponenten eines Drei- und Vierfachschlüssels.
- **Startpfade** — **Ausgang:** entfallen (Planner, 2026-12-22). DateTimeOffset liegt in `done/`; der Pfadabgleich in §4 trägt auch die abschließend disjunkten 14 Codec- und 18 Offset-Messpfade. Der Bedarfspfad hat bei konkurrierender Arbeit Vorrang.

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

**Closure** (Planner, 2026-12-22, verifizierter Lieferstand `28cb7e39`). Der V2-CSDL-Adapter erhält den konkreten Marker für deklarierte Referenzbedingungen am jeweiligen Modell und den vorhandenen Fund. Der optionale V2-`LinkseitenCodec` liest die aufgezeichnete Linkseitenform gemäß `SPEC-127` Nr. 19 j/k und liefert kanonische Quell-/Zielschlüssel, geordnete konkrete Teilbefunde und vorläufige/leere/unbekannte Befunde, unveränderte Quellpositionen bei fehlender Identität, ausdrücklich gelesene Zieltypen, sowie unabhängige Anzahl-/Fortsetzungsbefunde. Der gewöhnliche V2-Leser behält das gemeinsame Strom-/Typ-/Schlüsselverhalten, einschließlich UTC-Zeit-Identität. Die Anwendung des Ports im Baseline-Import geht an den offenen und annehmenden `slice-v2-linknachweis-baseline` (§1/§6, konkretisierte Auswertungsregeln in `258511ad`).

**Prüfrunden.** [Review](../../../reviews/2026-12-22-slice-v2-linkseiten-codec-review.md#findings) am `2ebca3b1` (F-1–F-4, SHA-256 `041fda8049cd4fa5ba7b40a22dd560f25d93b96941b93d42e73427a483271efe`), Fix `34796858`. Die [vollständige Verifikation](../../../reviews/2026-12-22-slice-v2-linkseiten-codec-verifikation.md) am `34796858` bestätigte die vier Fixe und fand in F-4 die noch ungeführte Komponenten-Ungleichheitsachse V-1 (Originalbericht bytegleich, SHA-256 `fe862d3c5d3f80b526c8b919bc0be9ab2c2e7fbc037379897c27ddb8bc4c9109`). Der Fänger-Nachzug `28cb7e39` erhielt die unabhängige [gezielte Nachprüfung](../../../reviews/2026-12-22-slice-v2-linkseiten-codec-verifikation-nachpruefung.md) mit PASS, HIGH 0/MEDIUM 0 offen (Bericht SHA-256 `3450e6390cd93ad14937a4b39a7a7f4369d3cfae8b92e0d9a75e7543aa7711a5`). Die 28 Teilmengenmasken, 640 Modell-Teilmenge-Kombinationen und 138240 Aufrufe sind unabhängig ausgerechnet. Eine gezielte Nullprobe des vorhandenen Fängers war grün (2,655 s, Hostlast 7,42 → 7,91); drei Mutationsprozesse ohne Detektor je einmal kausal rot: ursprünglicher Tail-Verlust, selektiver boolescher M2-Verlust, Weglassen beider mittleren Teile eines Vierfachschlüssels. Hostlast 7,91 → 7,91 (zweimal) und 7,91 → 7,68. Messender: Verifier, Lock 15:41:56–15:42:26 MEZ, 4 CPUs/4 GiB, Log SHA-256 `cded7bb7ab0775f2266dcad2156571133d9668a2a1495362793185dbc20469d7`. §3 trägt die drei unabhängigen Gegenproben und ihre kausalen Fänger; §6 erhält sämtliche akzeptierten Negative zu Modell-/Listenlängen, Objektbäumen, Typkombinationen, Schlüsselwerten und Zielarray-Achsen mit Grund und Betriebsfolge.

**Gates und Größe.** Vollgates am `2ebca3b1`, `34796858` und exakt `28cb7e39` grün; letzter Lauf 15:12:38–15:40:52 MEZ, Exit 0, Gate-Stempel `439a9c826de45fbed379ad1ec960faae1a0b9acc060db9b94b729720282be763` (Inhalts-Hash), Gate-Log SHA-256 `6573c88a53c510afe7ae2e99d59e953af94a7e421727aa7246b1bde01c3bde8b`. SHA-256 des Diffs `537f4f1d..28cb7e39` `798135571caaedbe4f3c6767c16254c38abdb9afbcec2361f6f4f6384be2c21f`, vom Verifier abgeglichen. Unit 531,8 s, Race 786,5 s (`jsoncodecv2` 153,188 s), 11/11 Binary-Stufen, Determinismus 100/100. Zeiten sind Einzelwerte. Die tatsächlichen Gate-Messpunkt-Zeilen und der von Hand gemessene Produktcode über die 14 Blockpfade in `src/`, ohne Tests und `outboundtest`:

~~~text
Handoff (2ebca3b1):
Messpunkt slice-v2-linkseiten-codec.md: zeilen=11 nebenlaeufig=0 fakes=0 produktcode=350 schaetzung=1230 marke=1700 messung=1585
Produktcode von Hand: 456
Review-Fix (34796858):
Messpunkt slice-v2-linkseiten-codec.md: zeilen=11 nebenlaeufig=0 fakes=0 produktcode=350 schaetzung=1230 marke=1700 messung=1777
Produktcode von Hand: 456
Ende (28cb7e39):
Messpunkt slice-v2-linkseiten-codec.md: zeilen=11 nebenlaeufig=0 fakes=0 produktcode=350 schaetzung=1230 marke=1700 messung=1876
Produktcode von Hand: 456
~~~

Auslastung nach `SPEC-128` Nr. 9: 1876 / 1700 = 1,104. Der Handoff 1585 liegt unter der Marke; 192 und 99 nachgezogene Fänger-Testzeilen nach Review und Verifikation führen zur gemessenen Überschreitung. §4 enthält die begründeten Einträge bis 1800 und 1900 nach Nr. 5 d. Endmessung 1817 Einfügungen + 59 Löschungen, 456 Produktcode- und 1420 Testzeilen; keine fremden Pfadzeilen und keine neuen Fakes. Meldung an den Architect erteilt. Der vorbereitete Vertragsnachtrag `c085c4a36c9cb434b5ea5a01faa194747de95cbd` zu `SPEC-128` Nr. 9 dokumentiert die unabhängige Neurechnung an allen 137 zulässigen Endmessungen: Median Ende/Marke 0,655, 121 gehaltene Marken, 16 darüber, 16 unter 0,45; Regressionsvorschlag streut stärker (2,64 gegenüber 2,48). Beide DateTimeOffset-Sensitivitäten ändern Quantile und Treffer nicht. Der Architect hält Nr. 1/2, Faktoren, Zuschlag und Schwellen unverändert. Der Nachtrag folgt als gesonderte Vertragsintegration nach dem Merge; die vor Code gesetzte Marke und der begründete Überschreitungseintrag dieses Slice gelten. `258511ad` übernimmt die Empfänger-Vertragspräzisierung ohne Änderung der geprüften Produkt-/Testdateien.

**Lerneintrag.** Descriptor-Duplikate brauchen alle Paare/Abstände innerhalb der benannten Prüfgrenze; mehrere gültige Descriptoren führen tatsächlich unterschiedliche Ziel-Modelle, Decoderplätze und Schlüsselarten. Bei unterschiedlich falschen Hüllenformen isoliert die Fixture den jeweiligen Verstoß, damit ein ebenfalls vorläufiger Nachbar den falschen Fänger nicht verdeckt. Zählidentität muss kanonisch gleiche und verschiedene Schlüssel unabhängig von explizitem Typ und Leseschreibweise unterscheiden, bei Verbundschlüsseln jede Komponentenposition und Teilmenge innerhalb der deklarierten Grenze. Ungeführte Modell-, Listen- und Wertklassen sowie ihre Betriebsfolge stehen in §6. Die Prüfgrenzen sind aus den Zusagen und der tatsächlichen Fängermenge begründet. Die Überschreitung trägt die überprüfte Testnacharbeit und ihren tatsächlichen Messpunkt (§4).

**Beobachtungs-Register.** Belege zu `BEO-REPO/allaussage-an-jeder-stelle-mit-faenger-an-erster-und-zweiter-stelle` (F-1), `BEO-REPO/suite-ohne-generator-fuer-klassen-der-spezifikation` (F-2), `BEO-REPO/teil-zusage-ohne-isolierende-mutation` (F-3), `BEO-REPO/zustand-des-arguments-als-dimension` (F-4), `BEO-REPO/fix-deckt-die-genannte-mutation-nicht-die-klasse` (V-1), `BEO-REPO/unbeschraenkte-menge-ohne-benannte-pruefgrenze` (F-1 und V-1, nun klar benannte Grenzen) und `BEO-REPO/groessenmarke-ueberschritten-ohne-rueckfuehrung` (§4). In jedem bestehenden Verzeichnis ergänzt `evidence/slice-v2-linkseiten-codec.md` den tatsächlichen Beleg.

**Paarungen.** Der offene Nehmer `slice-v2-linknachweis-baseline` nimmt die konkrete Sendung mit §1/DoD, I7/I8/I10 und der präzisierten gemeinsamen Exchange-Lesung und Typgleichheit in I6/I7/I9/I10/P4 sowie §6 an. Risikoausgänge stehen in §6; die Registerbelege gehören zu bestehenden Beobachtungen. Die nächste Welle-Closure prüft die drei Paarungen. Die Welle, Datenbasis und spätere Runtime-Lieferung sind weiter offen.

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
