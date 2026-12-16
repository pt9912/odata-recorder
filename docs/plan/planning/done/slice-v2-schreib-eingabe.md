# Slice slice-v2-schreib-eingabe: Leser der Client-Bodies der Version 2.0

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-odata-v2-schreiben](../welle-odata-v2-schreiben.md), Position 2.

**Bezug:** `LH-FA-17`, `LH-FA-07`, `LH-QA-05`, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-172` Nr. 8 (Vertrag dieses Lesers, geliefert, der *Stand*-Satz entfällt), Nr. 3 bis 5 (Bezug) · `SPEC-180` (Vertrag von `ODataEingabe`, Verweis) · `SPEC-181` (Leser der Version `4.0`, Bezugspunkt, unverändert) · `SPEC-170` Nr. 2 bis 4 · `SPEC-175` Nr. 3 (Satz je Version, unverändert) · `LH-FA-17.a` · `ARC-011`.
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie.

**Verantwortlich:** pt9912 (Zweig slice-v2-schreib-eingabe)

**Autor:** pt9912. **Datum:** 2026-12-01.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Für die Version `2.0` gibt es einen Leser der JSON-Bodies, die ein Client bei Insert, `MERGE` und `PUT` sendet; am Binary bleibt jede Schreiboperation eines V2-Service `ODR-E6006`.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Verdrahten, `NurLesend` und Ausführen — [`slice-v2-mutationen`](../open/slice-v2-mutationen.md) (dessen §1 nimmt sie an).
- Array von Sätzen und der Schlüssel aus `__metadata.uri` eines Upsert — [`slice-v2-upsert`](../open/slice-v2-upsert.md) (dessen §1 nimmt sie an).
- Navigationen im Body (`{"__metadata":{"uri":…}}`) — [`slice-v2-links`](../open/slice-v2-links.md) (dessen §1 nimmt sie an); bis dahin lehnt der Leser sie als nicht unterstützt ab.
- Deep Insert und Atom/XML — Out-of-Scope der Welle.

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

- [x] Der Leser erfüllt den Port `ODataEingabe` für Version `2.0` nach `SPEC-172` Nr. 8 (Werte nach Nr. 4 dort, in der Fassung beim Start); Pflicht-Properties, unbekannte und doppelte Namen und ein Widerspruch der Typen ergeben die Fehlerklassen nach dem Vertrag (`LH-FA-07` Negative, `LH-QA-05`).
- [x] Test über die Klassen fremder Bytes des Rasters, mit Orakel ohne Code des Lesers; alles Nicht-Unterstützte (Navigation, Deep Insert, anderer Medientyp) wird abgewiesen und nie still übergangen (`LH-RB-01`).
- [x] Am Binary unverändert: ein Test belegt, dass `POST`, `MERGE`, `PUT` und `DELETE` eines V2-Service weiter `ODR-E6006` ergeben. Handbuch: kein Satz, weil der Betreiber am Binary keine Folge sieht (der Leser ist nicht verdrahtet, `SPEC-172` Nr. 8 j); die Randformen des Lesers bekommen ihren Satz mit der Verdrahtung in [`slice-v2-mutationen`](../open/slice-v2-mutationen.md).
- [x] `make gates` grün (auf `0f994e47`, Exit 0).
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
| `src/adapters/driven/odata/jsoncodecv2` (neu `eingabe.go`, `eingabe_contenttype.go`, `eingabe_deuten.go`; `leser.go`, `scan.go`, `wert.go` nur, wo Grenze des Aufrufs und Marker es verlangen) | update / neu | Leser der Client-Bodies neben dem Leser der Antworten (`SPEC-172` Nr. 8); eigene Prüfung des `Content-Type`, kein Code aus `jsoncodec`. Geliefert (Implementer): die drei neuen Dateien; der Leser nutzt `lies`, Scanner, `lesWert` und `abgeleitet` des Pakets unverändert, den Marker setzt er je Wert auf gewöhnlich (wie `jsoncodec`); `leser.go` ändert allein den Kopf des Pakets, `scan.go` und `wert.go` bleiben unverändert |
| Tests im selben Paket (`eingabe_*_test.go`) | neu | Zeilen E1 bis E18 unten; E19 und E20 fangen vorhandene Tests, E20 zusätzlich `TestEingabeProgrammfehler` (`MERGE` ist keine `EingabeArt`) |
| `spec/spezifikation.md` | update (Architect, liegt) | `SPEC-172` Nr. 8, Verweis in `SPEC-180`; den *Stand*-Satz entfernt der Implementer, wenn das Gelieferte ihn trägt (nicht im Block, `SPEC-128` Nr. 3 m). Geliefert: beide *Stand*-Sätze entfallen, Zeile der Historie |

**Leser des geänderten Verhaltens:** keine; der Leser ist nicht verdrahtet (`SPEC-172` Nr. 8 j), der Satz der Version `2.0` bleibt ohne `Eingabe` und mit `NurLesend` wahr.
**Beim Start neu gesucht** (Planner, 2026-12-02, `main` `8a4b9941`, nach `jsoncodecv2`, `ODataEingabe`, `EingabeLeser` und `NurLesend` unter `src/`, `tests/`, `tools/`, `harness/vertraege/`): kein Leser des neuen Lesers. Leser der Dateien, die der Block neben den neuen nennt (`leser.go`, `scan.go`, `wert.go`, Leser der Antworten): `jsoncodecv2/leser_test.go` mit der Suite `outboundtest.ODataCodecV2Vertrag` (`src/hexagon/ports/outbound/outboundtest/odata_codec_v2_lesen.go`), der Import über `jsoncodecv2.New()` in `src/bootstrap/version.go` und der Rundlauf unter `tests/integration`; sie laufen unverändert grün und kommen nicht in den Block. Leser des Satzes `2.0` ohne `Eingabe` und mit `NurLesend`: `src/bootstrap/version_wahl_test.go` (Erwartung `"Eingabe": ""`, `"NurLesend": "true"`; fängt eine Verdrahtung neben E19), `src/hexagon/services/mock/schreiben.go` (Abweisung bei `NurLesend`), `urlparserv2/einhaengung_test.go`; unberührt. `tests/integration/v2_referenzdienst_test.go` (`TestV2OrakelOhneCode`) verbietet den Import von `jsoncodecv2` in den Dateien des Orakels; die Tests dieses Slice liegen im Paket selbst und fallen nicht darunter. Kein Pfad kommt in den Block.

**Zusage · Fänger** (`AGENTS.md` §3.15; Architect, 2026-12-02). Mengen und Achsen: Art (`POST`, `PATCH` für `MERGE` und `PATCH`, `PUT`) × Hülle (ohne, mit) × Ort des Mitglieds (vor, hinter `__metadata`); Typ der sieben × Form (Zahl, String, `null`, Marker, Grenze beidseitig); Art des Mitglieds (Property unterstützt, nicht unterstützt, Navigation, anderer Name, `__metadata`). Keine Fixture gleicht dem Wert einer Mutation; die Erwartungen stehen als Tabelle, nicht aus dem Code des Lesers; Werte mit Escape-Folge oder jenseits von ASCII entstehen aus Bytewerten (`AGENTS.md` §3.18).

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| E1 | `NewEingabe` erfüllt `outbound.ODataEingabe`, ohne Feld; das Paket importiert kein Paket der Version 4 (`SPEC-172` Nr. 8) | Zuweisung an den Port in `eingabe_helfer_test.go`, `TestEingabeOhneZustand`; vorhandener Test der Importe `TestKeinPaketImportiertEineAndereVersion` ([ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md), Fitness Function) | Prüfung des `Content-Type` aus `jsoncodec` übernommen | andere |
| E2 | Programmfehler (`SPEC-180` Nr. 1 a, `SPEC-172` Nr. 8 a): `model.ErrUngueltig` ohne Code und ohne `EingabeFehler`, `src` ungelesen, vor dem Kontext | `TestEingabeProgrammfehler` (`eingabe_argumente_test.go`), Schleife über die Verstöße (`ctx` nil, `src` nil, `grenze` 0, -1 und `MinInt64`, Set leer, unbekannt, andere Schreibweise, mit Namensraum, Typ nicht auflösbar, Nullwert des Modells, Version `4.0`, leer und `2.0 `, 25 `art` darunter `post`, `DELETE`, `GET`, `MERGE`, leer), je mit aktivem und beendetem Kontext und zählendem Strom; Gegenfall `grenze` 1 und `MaxInt64` (140 Läufe) | Prüfung der Version fehlt; `src` vorher gelesen; Kontext vor Programmfehler | andere |
| E3 | Kontext (`SPEC-180` Nr. 1 b, c): beendet vor dem Lesen, vor jedem `Read` und nach dem letzten ergibt den Fehler des Kontexts unverändert (`==`), ohne Code; ein Verstoß in schon erhaltenen Bytes geht vor | `TestEingabeKontextBeendet` (abgebrochen, Frist, mit Ursache × Art × gültiger und Atom-`Content-Type`), `TestEingabeKontextLuecken` (Strom, der den Kontext nach dem k-ten `Read` beendet, Schleife über k; Strom mit Verstoß im ersten Teil) | Prüfung nach dem letzten Lesen fehlt; Kontextfehler verpackt | andere |
| E4 | `Content-Type` (`SPEC-172` Nr. 8 b, `SPEC-181` Nr. 1): keine Kopfzeile, `nil`, zwei Kopfzeilen, leeres Element, nur Leerraum, `application/atom+xml`, `application/xml`, `text/plain`, U+017F statt `s`, `charset` anders, in Anführungszeichen, ohne `=`, leer und im zweiten Vorkommen sind `content_type` ohne `Read`; gültig mit anderer ASCII-Schreibweise, `odata=verbose`, fremdem Parameter und `;` am Ende | `TestEingabeMedientyp`, `TestEingabeCharset`, `TestEingabeKopfzeilen`, `TestEingabeContentTypeLiestNicht`, Schleife über beide Mengen, Orakel als Tabelle; Generator `TestEingabeCharsetPositionen` (unten) | Vergleich mit Unicode-Faltung; nur das erste `charset`; `odata=verbose` abgewiesen | andere |
| E5 | Lesen (`SPEC-172` Nr. 8 c): `syntax` (leer, nur Leerraum), `kodierung`, `tiefe` (512 gültig, 513), `zu_gross` (`grenze` gültig, eins mehr), `zahl_zu_lang` (1024, 1025) und `doppelter_name` in jedem Objekt (Wurzel, Hülle, Entity, `__metadata`, `__deferred`, Wert einer Navigation, Wert einer Property nicht unterstützten Typs) mit ihrem Ort | `TestEingabeLeerBody`, `TestEingabeTiefe` (mit und ohne Hülle), `TestEingabeGroesse`, `TestEingabeDoppelterName` (9 Objekte × 4 Formen, `d` doppelt), `TestEingabeLesenUrsachen`, `TestEingabeDezimalLaenge`, Schleife über Ursache × Objekt, Grenzen beidseitig | doppelte Namen nur in der Entity geprüft; Grenze um eins verschoben | andere |
| E6 | Wächter (`SPEC-181` Nr. 2 c i bis iii): höchstens `grenze` + 1 gelieferte Bytes und kein `Read` nach dem Verstoß; Zuteilung höchstens 256 · n + 1 MiB für `[`, `{"a":`, `[0,`, Namen und Escape-Folgen; kein Zahlwert über 1024 Zeichen ausgeschrieben | `TestEingabeGroesse` (zählender Strom), `TestEingabeZuteilung` (`runtime.MemStats`, 9 Formen × 11 Größen von 1 KiB bis 8 MiB − 64 unter `make test`, unter dem Detektor bis 1 MiB), `TestEingabeDezimalLaenge` (`1e9999999` für Dec, I32, I64) | Lesen ohne Grenze; Verkettung in einer Schleife | andere |
| E7 | Wurzel (`SPEC-172` Nr. 8 d): kein Objekt ist `struktur`, Ort leer, für Array, String, Zahl, `true`, `false`, `null` | `TestEingabeWurzel` (`eingabe_deuten_test.go`), Schleife über die sechs JSON-Typen und ein Array mit Satz | Array als Liste von Sätzen gelesen | andere |
| E8 | Hülle (`SPEC-172` Nr. 8 d): genau ein Mitglied `d` mit Objekt an einem Typ ohne Mitglied `d` fällt, die Orte beginnen mit `/d`; neben einem weiteren Mitglied (beide Folgen), mit einem Wert, der kein Objekt ist (fünf JSON-Typen), an einem Typ mit Property `d` und an einem mit Navigation `d` bleibt die Wurzel die Entity; die Hülle fällt höchstens einmal | `TestEingabeHuelle`, Schleife über 16 Formen mit absoluter Erwartung (Ursache, Ort, `Properties`) × Art; die Achse Hülle führen dazu alle Tests mit `eHuellen()` | Hülle auch neben einem Mitglied entfernt; Prüfung des Typs auf `d` fehlt; Hülle wiederholt entfernt; Ort ohne `/d` | andere |
| E9 | `__metadata` (`SPEC-172` Nr. 8 e): kein Objekt ist `struktur`; `type` kein String, leer, mit `#`, Alias, unbekannt, außerhalb der Ableitung, abstrakt, und das abstrakte Set ohne `type` sind `odata_typ` an `…/__metadata/type`; ein abgeleiteter Typ gilt; ein Ring in `BaseType` kehrt zurück; `uri`, `etag`, `id` und ein fremdes Mitglied mit beliebigem Wert sind ohne Wirkung; `__metadata` hinter einem fehlerhaften Mitglied wird zuerst gedeutet | `TestEingabeMetadata` (11 gültige Formen × vor und hinter den Mitgliedern, 5 Nicht-Objekte, 17 ungültige `type` darunter drei Ringe), `TestEingabeAbstrakt`, `TestEingabeAbgeleiteterTypPflicht`, je mit und ohne Hülle | `#` angenommen (Form von V4); abstrakter Typ angenommen; `__metadata` an seiner Stelle gedeutet; `uri` gelesen | andere |
| E10 | Mitglieder (`SPEC-172` Nr. 8 f): unterstützte Property eingetragen in der Folge des Dokuments; jeder Typ außerhalb und `Edm.Date` ist `property_typ` bei jedem Wert, auch `null`; Navigation mit `{"__deferred":{…}}` ohne Eintrag; Navigation mit `null`, Array, Zahl, String, `{"__metadata":{"uri":…}}`, Objekt mit Property, `{"results":[]}`, `__deferred` mit Nicht-Objekt und `__deferred` neben einem Mitglied ist `navigation`; `@odata.type`, `Name@odata.bind`, `@`, `__count`, `__deferred` an der Entity und der leere Name sind `unbekannte_property`, auch an einem Typ mit `Open` wahr | `TestEingabeNavigation` (18 Werte `navigation`, 3 Formen `__deferred` × 2 Navigationen × offen und geschlossen × Hülle), `TestEingabeMitglieder` (7 Typen außerhalb, 19 andere Namen × 7 Werte × offen und geschlossen), `TestEingabeMitgliederAbgeleiteterTyp`, Erwartung als Tabelle | `__deferred` mit weiterem Mitglied angenommen; Annotation still übergangen; `offen` an offenem Typ | andere |
| E11 | Werte (`SPEC-172` Nr. 8 g): je Typ der sieben die Formen und Grenzen von Nr. 4 beidseitig (`Edm.Int64` und `Edm.Decimal` als Zahl und String, `Edm.Int32` als String `typ`, `/Date(…)/` mit und ohne Escape, Zusatz hinter der Zahl); `null` an nullbarer, nicht nullbarer und Schlüssel-Property; `[REDACTED]` je Typ mit der Ursache von Nr. 8 g, nie `redigiert`; `&&NO_OVERWRITE&&` als gewöhnlicher String | `TestEingabeWerte` (103 Formen × Art × Hülle, Orakel als Tabelle ohne Code des Lesers), `TestEingabeWerteWieAntwort` (jede Form wie der Leser der Antworten: keine zweite Stelle der Werte), `TestEingabeMarker` (7 Typen × 4 Schreibweisen), `TestEingabeZustaende`, `TestEingabeSchluesselNul` | Marker als `redigiert` gelesen (Weg des Lesers der Antworten); `null` am nullbaren Schlüssel angenommen | andere |
| E12 | Pflicht (`SPEC-172` Nr. 8 h, `SPEC-181` Nr. 7 a): bei `POST` und `PUT` die erste fehlende erforderliche Property in der Folge des Modells ist `fehlend`, Ort mit und ohne Hülle; `null` statt `fehlend`; leerer String gilt als genannt; nullbare und nicht unterstützte nie erforderlich; bei `PATCH` keine Pflicht, `{}` ergibt leere, nicht `nil` `Properties` | `TestEingabePflicht` (jede fehlende und jedes Paar fehlender der 8 erforderlichen, nullbare, `Edm.Double`, `Edm.Binary`, `Edm.Date`), `TestEingabeAbgeleiteterTypPflicht`, `TestEingabeZustaende`, Schleife über Art × Fall × Hülle | Pflicht auch bei `PATCH`; Folge des Bodys statt des Modells | andere |
| E13 | Schlüssel (`SPEC-172` Nr. 8 h, `SPEC-180` Nr. 2): Literalform in der Folge des Modells, auch für einen Teil aus `Edm.DateTimeOffset` (Nr. 5) und zusammengesetzt; leer, wenn ein Teil fehlt; U+0000 im Schlüssel aus `Edm.String` ist `schluessel` bei jeder Art | `TestEingabeSchluessel` (sieben Schlüsseltypen, KZ2, KZ3 mit Zeitpunkt, `Edm.Date`, ohne Schlüssel, Teile fehlen × Art × Hülle), `TestEingabeSchluesselNul` (U+0000 an 25 Stellen, `null` an vier Schlüsseln, zwei davon im Modell nullbar) | Folge des Bodys; U+0000 nur bei `POST` | andere |
| E14 | Ergebnis und Fehler (`SPEC-180` Nr. 2, 3): vier Zustände je Property; bei jedem Fehler der Nullwert; je erreichbarer Ursache (17, ohne `offen` und `bind`) Klasse, Code und `errors.Is` genau einer Sentinel; Ort mit `~0` und `~1` | `TestEingabeNullwertBeiFehler` (`eingabe_rang_test.go`, Schleife über die Ursachen gegen `model.AlleEingabeUrsachen`, je mit Hülle), `TestEingabeZustaende`, `TestEingabeOrt`, `TestEingabeFehlerEnthaeltKeinenWert` | Teilergebnis bei Fehler; `/` im Namen ungeschützt | andere |
| E15 | Rangfolge (`SPEC-172` Nr. 8 i, `SPEC-181` Nr. 8 a bis e): jedes Paar der Zusatztabelle *Paare* in §6 in beiden Folgen im Dokument | `TestEingabeRangfolge` (81 geordnete Paare aus 9 Verstößen, 79 möglich, × Hülle; Verstoß und `fehlend`), `TestEingabeLesenVorDeuten`, `TestEingabeStellen`, `TestEingabeRangfolgeAmMitglied`, Schleife über Paar × Folge | Mitglieder vor `__metadata`; Vorrang der Klasse `nicht_unterstuetzt`; `fehlend` vor dem Mitglied | andere |
| E16 | Wiederholung (`SPEC-180` Nr. 5): gleiche Ergebnisse und Fehler für jede Zerlegung in `Read`s (ein Byte, jede Teilung bis Länge 64); das Ergebnis gehört dem Aufrufer; von `src` allein `Read`, nie `Close`; Modell unverändert | `TestEingabeZerlegung` (Strom mit wählbarer Zerlegung, 66 Bytes, jede Zweiteilung, mit den sieben Schnittstellen und `Close`), `TestEingabeSrcFehler`, `TestEingabeErgebnisGehoertDemAufrufer`, `TestEingabeModellUnveraendert` | Puffer zwischen Aufrufen geteilt; `Close` gerufen | andere |
| E17 | Nebenläufigkeit (`SPEC-180` Nr. 5): gleichzeitige Aufrufe auf einer und auf mehreren Instanzen gleichen je dem Einzelaufruf | `TestEingabeGleichzeitig` (32 Goroutinen, 26 Zweige mit allen 17 erreichbaren Ursachen, eine geteilte und je Aufruf eine neue Instanz, Vergleich mit dem Einzelaufruf: Wirkungs-Fänger, `-count=20`), `TestEingabeKeinZustand` (zwei Modelle mit demselben Set im Wechsel), `TestEingabeGleichzeitigWege` (je Zweig und Art der Weg, Zählung der Wege); `make test-race` je Prozess; Raten unten | Zustand im `EingabeLeser`; Variable des Pakets beschrieben | nebenläufig |
| E18 | Gegenstück (`SPEC-172` Nr. 8 h): die Ausgabe des Schreibers für eine Entity, gelesen mit `EingabePut`, ergibt Typ, Schlüssel und Properties der Ausgabe, auch mit `[REDACTED]` und abgeleitetem Typ | `TestEingabeGegenstueck`, Schleife über die gültigen Werte der sieben Typen aus `artMengen()`, nullbar und nicht, `null`, `[REDACTED]`, `Ns.Sonder`, `Ns.Sonder2` und die sieben Schlüsseltypen (68 Wert-Zellen) | Hülle nicht entfernt; `type` eines abgeleiteten Typs abgewiesen | andere |
| E19 | Am Binary unverändert (`SPEC-172` Nr. 8 j): `POST`, `PUT`, `PATCH`, `MERGE` und `DELETE` an einem V2-Service sind `ODR-E6006` | `TestV2Methoden` in `tests/integration/v2_rundlauf_test.go`, unverändert | Leser verdrahtet und `NurLesend` falsch | andere |
| E20 | Version `4.0` unverändert: kein Element des Modells kommt hinzu (`MERGE` ist `EingabePatch`), die Tests von `jsoncodec` laufen ohne Änderung | Tests des Pakets `jsoncodec` ([ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md), Fitness Function), unverändert; die Mutationen fängt dieses Paket: `TestEingabeProgrammfehler` (`MERGE`), `TestEingabeNullwertBeiFehler` (neue Ursache) | neue `EingabeArt` oder Ursache im Modell | andere |
| N1 | Akzeptiertes Negativ: der Abbruch des Kontexts während des Deutens hat keinen Fall (`SPEC-180` *Ungeprüft*). Grund: das Deuten ist durch `grenze` begrenzt und hat keine Wartestelle. Folge: ein Aufrufer wartet linear in der Größe des Bodys. Maß: 1 von 3 Abschnitten (vor, im Lesen, im Deuten) ohne Prüfung des Kontexts | keiner | keine | andere |

**Mutationen, rot gesehen** (Implementer, 2026-12-02; `AGENTS.md` §3.10). Je Mutation ein Container aus `odata-recorder:test` ohne Netz, 4 CPU, 4 GiB, `go test -count=1 -run` allein des genannten Tests, der Quellstand dieses Zweigs; jede Zeile rot aus dem genannten Grund (Meldung des Tests, nicht Bau oder Absturz), außer wo vermerkt. Zusage · Mutation · roter Test:

| Nr. | Mutation | roter Test |
|---|---|---|
| E1 | Import von `jsoncodec` in `eingabe_contenttype.go` · Feld im `EingabeLeser` | `TestKeinPaketImportiertEineAndereVersion` · `TestEingabeOhneZustand` |
| E2 | Prüfung der Version entfernt · `src` vor den Argumenten gelesen · Kontext vor dem Programmfehler · Prüfung von `art` nur auf leer · unbekanntes Set als `EingabeFehler` | `TestEingabeProgrammfehler` (alle fünf) |
| E3 | Kontext nach dem letzten Lesen entfernt · Kontextfehler verpackt · Kontext erst nach dem `Content-Type` | `TestEingabeKontextLuecken` · `TestEingabeKontextBeendet` · `TestEingabeKontextBeendet` |
| E4 | Vergleich mit Unicode-Faltung (`EqualFold`) · nur das erste `charset` · `odata=verbose` abgewiesen · Atom angenommen · mehrere Kopfzeilen angenommen · `Content-Type` nach dem Lesen · `charset` ohne `=` angenommen | `TestEingabeMedientyp` · `TestEingabeCharset` · `TestEingabeCharset` · `TestEingabeMedientyp` · `TestEingabeKopfzeilen` · `TestEingabeContentTypeLiestNicht` · `TestEingabeCharset` |
| E5 | doppelte Namen nur in den zwei äußeren Ebenen (`scan.go`) · Grenze um eins verschoben (`>=`, `leser.go`) · Tiefe 513 · Ursache des Lesens immer `syntax` · Fehler von `src` verpackt · Strom ohne Kennzeichnung (ein `DatenFehler` von `src` wird `syntax`) | `TestEingabeDoppelterName` · `TestEingabeGroesse` · `TestEingabeTiefe` · `TestEingabeLesenUrsachen` · `TestEingabeSrcFehler` · `TestEingabeSrcFehler` |
| E6 | Lesen ohne Grenze · Puffer eines Strings je ASCII-Zeichen kopiert · Namen eines Objekts je Name kopiert · Exponent ausgeschrieben bis 2^30 Zeichen · 300 Bytes je Byte Body jenseits von 1 MiB (Auflage V-1) | `TestEingabeGroesse` · `TestEingabeZuteilung` (lange Namen 64 KiB: 2 311 204 488 Bytes gegen erlaubte 17 827 328) · `TestEingabeZuteilung` (Mitglieder 64 KiB: 380 106 408 gegen 17 829 888) · `TestEingabeDezimalLaenge` · `TestEingabeZuteilung` (`[0,` 2 MiB, 5 von 5 Prozessen, unten) |
| E7 | Array als Wurzel angenommen | `TestEingabeWurzel` |
| E8 | Hülle neben einem Mitglied · Property `d` am Typ nicht geprüft · Navigation `d` nicht geprüft · Hülle zweimal · Ort ohne `/d` · Hülle mit einem Wert, der kein Objekt ist | `TestEingabeHuelle` (alle; Ort ohne `/d` dazu `TestEingabeZustaende`) |
| E9 | `#` vor `type` abgeschnitten · abstrakter Typ des Sets angenommen · `__metadata` nur als erstes Mitglied gedeutet · `uri` als String geprüft · `__metadata` außer Array angenommen · abstrakter Typ als `type` (`entity.go`) · Ring ohne Besuchsliste (`entity.go`) | `TestEingabeMetadata` · `TestEingabeAbstrakt` · `TestEingabeMetadata` · `TestEingabeMetadata` · `TestEingabeMetadata` · `TestEingabeMetadata` · `TestEingabeMetadata` (Ring: Zeitgrenze 40 s überschritten, der Test kehrt nicht zurück) |
| E10 | `__deferred` mit weiterem Mitglied · `__deferred` mit Nicht-Objekt · Prüfung `__deferred` entfernt · Namen mit `@` übergangen · `offen` an `Open` · `Edm.Date` unterstützt · `null` an einer Property anderen Typs gelesen | `TestEingabeNavigation` (drei) · `TestEingabeMitglieder` (vier; die letzte dazu `TestEingabeRangfolgeAmMitglied`) |
| E11 | Marker als `redigiert` · `null` am nullbaren Schlüssel angenommen · zweite Stelle der Werte (Zeitpunkt ohne Escape abgewiesen) · Prüfung `null` am Schlüssel entfernt | `TestEingabeMarker` · `TestEingabeSchluesselNul` · `TestEingabeWerteWieAntwort` · `TestEingabeSchluesselNul` |
| E12 | Pflicht auch bei `PATCH` · Folge des Modells umgekehrt · nullbare erforderlich · `fehlend` ohne `/d` · `Properties` `nil` | `TestEingabePflicht` (alle fünf) |
| E13 | Teile des Schlüssels umgekehrt · U+0000 nur am Anfang geprüft · fehlender Teil übergangen · `'` nicht verdoppelt | `TestEingabeSchluessel` · `TestEingabeSchluesselNul` · `TestEingabeSchluessel` · `TestEingabeSchluessel` |
| E14 | Teilergebnis bei Fehler (in `LeseEntity` und im Deuten) · `/` im Namen ungeschützt · `~` ungeschützt | `TestEingabeNullwertBeiFehler` · `TestEingabeOrt` · `TestEingabeOrt` |
| E15 | `fehlend` vor den Mitgliedern · Vorrang der Klasse `nicht_unterstuetzt` · letzter statt erster Verstoß | `TestEingabeRangfolge` (alle drei; der letzte dazu `TestEingabeStellen`) |
| E16 | `Close` am Ende · `ReadRune` vor jedem `Read` · `UnreadByte` am Ende · Puffer der `Properties` als Variable des Pakets | `TestEingabeZerlegung` (drei) · `TestEingabeErgebnisGehoertDemAufrufer` |
| E17 | Puffer der `Properties` als Variable des Pakets (E17b) · Cache der Deuter nach dem Namen des Sets als Variable des Pakets (E17a) | `TestEingabeGleichzeitig` (Raten unten) · `TestEingabeKeinZustand` (deterministisch, rot in 1 von 1) und `TestEingabeGleichzeitig` (Raten unten) |
| E18 | Hülle nie entfernt · abgeleiteter Typ als `type` abgewiesen | `TestEingabeGegenstueck` · `TestEingabeGegenstueck` |
| E19 | Leser im Satz der Version `2.0` verdrahtet und `NurLesend` falsch (`src/bootstrap/version.go`) | `TestV2Methoden` (`tests/integration`) |
| E20 | `MERGE` in `EingabeArt.Gueltig` · eine zwanzigste Ursache in `AlleEingabeUrsachen` | `TestEingabeProgrammfehler` · `TestEingabeNullwertBeiFehler`; die Tests von `jsoncodec` und `src/hexagon/model` bleiben bei `MERGE` grün (gemessen am Paket `model`), Fänger ist dieses Paket |

**Raten von E17** (Implementer, 2026-12-02; je Prozess `-test.count=1 -test.run '^TestEingabeGleichzeitig$'` eines gebauten Testprogramms, 4 CPU im Container, Last des Hosts 1 min vor und nach jeder Reihe zwischen 8,7 und 15,6). Wirkungs-Fänger ohne Detektor: E17b rot in 10 von 10 Prozessen (je 13 bis 46 von 9 984 Aufrufen abweichend) und in 20 von 20 Wiederholungen eines Prozesses mit `-count=20`; E17a rot in 1 von 10 Prozessen (`fatal error: concurrent map read and map write`) und in 0 von 20 Wiederholungen, denn nach dem ersten Lauf ist der Cache gefüllt und wird nur gelesen; der Wirkungs-Fänger von E17a ist `TestEingabeKeinZustand` (zwei Modelle mit demselben Set im Wechsel), rot in jedem Lauf. Detektor (`go test -race`, Image `odata-recorder:race`): ungemutiert 0 Meldungen in 10 von 10 Prozessen; E17b rot in 10 von 10 Prozessen (je 2 Meldungen), E17a rot in 10 von 10 Prozessen (41 bis 43 Meldungen). Die gleichzeitigen Aufrufe laufen im Test vor jedem einzelnen, damit ein Zustand, der erst beim ersten Aufruf entsteht, gleichzeitig entsteht.

**Generator** (Schritt 14 von `implement-slice`): die Klasse „Parameter `charset` an jeder Position mit jedem Rand“ (E4) erzeugt `TestEingabeCharsetPositionen` aus der Grammatik: 4 Positionen × 81 Ränder (Leerzeichen, Tabulator, keiner in vier Lücken) × 4 Werte × 3 Arten = 3 888 Elemente, die der Test zählt; Orakel ist die Konstruktion (gültig genau bei `utf-8`), nie der Leser; dazu 5 Randzeichen außerhalb (CR, LF, FF, VT, NBSP aus Bytewerten) × 6 Stellen × 3 Arten. Die übrigen Mengen sind Tabellen mit Zählprüfung (`Menge %d, erwartet …` in jedem Test).

**Mutationen der Fix-Runde** (Implementer, 2026-12-02, Befund F-1 des Reviews; Menge: die 26 Zweige von `TestEingabeGleichzeitig` × 3 Arten, Achse Weg mit 21 Werten: `ok`, 17 Ursachen, `kontext`, `src`, `programmfehler`; Fänger `TestEingabeGleichzeitigWege`, der je Zweig und Art den Weg prüft und die Wege gegen `model.AlleEingabeUrsachen` zählt). Rot gesehen, je im Container wie oben: Kontext vor dem `Content-Type` ohne `cancel()` (Weg `content_type`, Mutation des Reviews) · Fehler von `src` mit vollständigem Body und `io.EOF` (Weg `ok`, Mutation des Reviews) · Kontext nach dem Lesen endet nie (`ab` 4, Weg `ok`, nicht im Befund genannt) · Programmfehler mit gültigem Set (Weg `fehlend` und `ok`, nicht genannt) · Zweig `navigation` mit `__deferred` (Weg `ok`, nicht genannt). Der Zweig „Kontext vor dem `Content-Type`“ trägt dazu einen ungültigen `Content-Type`, damit sein Weg vom Kontext abhängt und nicht vom Body.

**Zuteilung bis zur Standardgrenze** (Implementer, Auflage V-1 der Verifikation; das frühere Negativ N2 entfällt): `TestEingabeZuteilung` misst unter `make test` 9 Formen × 11 Größen (1 KiB, 64 KiB, 1 bis 7 MiB, 4 278 618 Bytes an der Wachstumsstufe des Slice `kinder`, 8 MiB − 64), unter dem Detektor die drei Größen bis 1 MiB; den Unterschied trägt das Build-Tag in `eingabe_detektor_an_test.go` und `eingabe_detektor_aus_test.go` wie in `jsoncodec`. Grund der Grenze unter dem Detektor: ein Body von 8 MiB aus `1,` braucht dort ein Vielfaches des Speichers, und `make test` fährt dieselben Größen ohne Detektor. Gemessen (Implementer, 5 Prozesse je Seite, Container 4 CPU, 4 GiB, Last des Hosts 49,6 vor und 17,5 nach der Reihe): ungemutiert grün in 5 von 5, Maximum 224,3 Bytes je Byte (bei 4 278 618 Bytes aus `[0,`), 12 % unter der Grenze; die Mutation „300 Bytes Zuteilung je Byte Body jenseits von 1 MiB“ in `lies` (`leser.go`) rot in 5 von 5 Prozessen bei `[0,` mit 2 MiB (706 368 632 Bytes zugeteilt gegen erlaubte 537 925 632), aus dem benannten Grund; dieselbe Mutation läge unter den Größen bis 1 MiB, die der Test vorher führte. Unter dem Detektor grün mit der Zählprüfung 27.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): [welle-odata-v2](../done/welle-odata-v2.md) liegt in `done/`, S1 (§6) ist beantwortet, der Vertrag liegt auf `main`, und [`slice-v2-datetimeoffset`](../in-progress/slice-v2-datetimeoffset.md) ist nicht zugleich in `in-progress/` (beide ändern `jsoncodecv2`). `slice-v2-datetimeoffset` in `done/` ist keine Bedingung (Architect, 2026-12-02, §6): die Werte folgen allein `SPEC-172` Nr. 4, `Edm.DateTimeOffset` kommt mit jenem Slice über dieselbe Stelle.

**Eingetreten** (Planner, 2026-12-02): [welle-odata-v2](../done/welle-odata-v2.md) in `done/`, die Welle ist eröffnet; S1 beantwortet als Annahme A1 (§6, Architect nach der allgemeinen Genehmigung der Empfehlungen durch den User); Vertrag auf `main` seit `8a4b9941`; `slice-v2-datetimeoffset` liegt in `open/`; der Block nennt keine Datei der Gate-Kette (Übergangsregeln Nr. 7). Zweig `slice-v2-schreib-eingabe` im Worktree `/Development/odata-recorder-wt-eingabe`, von `main` nach dem Start-Commit.

**Vertrag:** liegt (Architect, 2026-12-02): `SPEC-172` Nr. 8 und der Verweis in `SPEC-180`; beide *Stand*-Sätze entfallen mit der Lieferung (Implementer); Tabelle in §3, Raster in §6.

**Marke und Schnitt** (Planner, Start 2026-12-02, `SPEC-128` Nr. 1): 20 Zeilen `andere` (E1 bis E16, E18 bis E20, N1), 1 `nebenläufig` (E17), `fakes` 0, `produktcode` 300; Schätzung 1985, Marke 2700; keine Schnittfrage, kein Schnitt. Basis `8a4b9941` (`main` vor dem Start; der Zweig entsteht nach dem Start-Commit, der keinen Pfad des Blocks berührt).

**Größenmarke** (Teil des Architect, 2026-12-02; 20 Zeilen `andere`, eine `nebenläufig`):

```groessenmarke
pfad: src/adapters/driven/odata/jsoncodecv2/eingabe.go
pfad: src/adapters/driven/odata/jsoncodecv2/eingabe_contenttype.go
pfad: src/adapters/driven/odata/jsoncodecv2/eingabe_deuten.go
pfad: src/adapters/driven/odata/jsoncodecv2/leser.go
pfad: src/adapters/driven/odata/jsoncodecv2/scan.go
pfad: src/adapters/driven/odata/jsoncodecv2/wert.go
pfad: src/adapters/driven/odata/jsoncodecv2/eingabe_argumente_test.go
pfad: src/adapters/driven/odata/jsoncodecv2/eingabe_contenttype_test.go
pfad: src/adapters/driven/odata/jsoncodecv2/eingabe_lesen_test.go
pfad: src/adapters/driven/odata/jsoncodecv2/eingabe_deuten_test.go
pfad: src/adapters/driven/odata/jsoncodecv2/eingabe_werte_test.go
pfad: src/adapters/driven/odata/jsoncodecv2/eingabe_rang_test.go
pfad: src/adapters/driven/odata/jsoncodecv2/eingabe_vertrag_test.go
pfad: src/adapters/driven/odata/jsoncodecv2/eingabe_helfer_test.go
pfad: src/adapters/driven/odata/jsoncodecv2/eingabe_detektor_an_test.go
pfad: src/adapters/driven/odata/jsoncodecv2/eingabe_detektor_aus_test.go
produktcode: 300
fakes: 0
basis: 8a4b9941
schaetzung: 1985
marke: 2700
ueberschreitung: 2900 | Implementer, Messung 2755 beim Handoff, 2806 nach der Fix-Runde, 2824 nach der Auflage V-1 (5 % über der Marke; der Befund F-1 des Reviews verlangte den Fänger `TestEingabeGleichzeitigWege`, die Auflage V-1 die Zuteilung bis 8 MiB mit zwei Dateien des Build-Tags): die Achse Hülle (ohne, mit) läuft durch fast jeden Fänger, die Formen von `__metadata`, `__deferred` und Navigation kommen zum Leser der Version 4 hinzu, und die Messung der Raten von E17 verlangte gleichzeitige Aufrufe vor den einzelnen; kein Fänger ist der Marke wegen weggelassen (SPEC-128 Nr. 12)
```

`produktcode` 300: am Leser der Version `4.0` gemessen (`jsoncodec/eingabe.go`, `eingabe_contenttype.go`, `eingabe_deuten.go`: 301 Zeilen); Hülle, `__metadata` und `__deferred` kommen hinzu, Annotationen, `bind` und `offen` fallen weg. Kein Teil ist für einen Schnitt beim Handoff benannt; `eingabe_contenttype.go` mit seinem Test teilt keinen Mechanismus mit dem Rest, ist aber zu klein für einen eigenen Slice.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): die Antwort zu S1 verlangt Atom/XML.
- `in-progress` → `open` (blockiert): eine Randform ohne Ort, oder das Modell trägt eine Form eines Client-Bodys nicht.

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

- **S1, Nutzung:** welche Schreiboperationen die Connectoren nutzen, `MERGE` getunnelt oder als Verb, JSON oder Atom/XML, welche Entitäten, wie sie Verknüpfungen setzen, ob sie `$links` lesen. **Vorschlag** des Planners: ein Lauf eines Connectors gegen eine Testinstanz mit Testdaten wird aufgezeichnet und die Liste daran gebildet; ohne ihn JSON, Insert, `MERGE`, Upsert und Verknüpfung im Body, `PUT` und `DELETE` mit. **Beantwortet als Annahme A1** (Architect, 2026-12-02, nach der Empfehlung der Welle; der User hat die Empfehlungen allgemein genehmigt, eine Antwort zu S1 selbst steht aus): JSON; Insert, `MERGE` (Verb und getunnelt), `PUT`, `DELETE`, Upsert und Verknüpfung im Body; Atom/XML nicht (`content_type`, `SPEC-172` Nr. 8 b). Für diesen Slice trägt A1 allein Format und Arten; die Liste der Entitäten braucht er nicht. Verlangt eine Aufzeichnung des Users Atom/XML, gilt die Rückführung in §4 — **Ausgang:** weiter offen; Adresse: User, S1 in [welle-odata-v2-schreiben](../welle-odata-v2-schreiben.md) §5 (Ort dort auf die Welle gesetzt); A1 gilt bis zur Antwort, und verlangt die Aufzeichnung Atom/XML, schneidet der Planner einen neuen Slice, denn dieser liegt in `done/`.
- **Formen der Client-Bodies:** sie weichen von den aufgezeichneten Antworten ab (Hülle `d` oder nicht, `__metadata.uri` relativ, Zahlen als Zahl oder Zeichenkette, `/Date(…)/` oder ISO, `__deferred` im Echo einer Antwort); die Formen stehen allein in der V2-Spezifikation und im Handbuch des Herstellers. **Entschieden** (Architect, 2026-12-02, `SPEC-172` Nr. 8 d bis g, nach der Entscheidung des Users zur Toleranz, [welle-odata-v2-iam](../welle-odata-v2-iam.md) §5: jede Variante annehmen, die keiner anderen widerspricht): Annahme A2, mit und ohne Hülle (an einem Typ mit Mitglied `d` die Form ohne Hülle); A3, `__metadata.uri`, `etag` und `id` ohne Wirkung; A4, `{"__deferred":{…}}` an einer Navigation ohne Wirkung, jede andere Navigation `navigation`; A5, Werte allein nach `SPEC-172` Nr. 4, sodass die Zeitformen, die [`slice-v2-datetimeoffset`](../in-progress/slice-v2-datetimeoffset.md) dort setzt (W3: jede Form lesen), für diesen Leser ohne zweite Stelle gelten. Eine Einstellung je Dienst braucht keine der Formen, denn keine widerspricht einer anderen — **Ausgang:** weiter offen; Adresse: User, dieselbe Aufzeichnung wie zu S1 (`SPEC-172` Nr. 8 k, dort als *Ungeprüft* geführt); weicht eine Form der Aufzeichnung ab, ändert der Architect den Vertrag und der Planner schneidet den Slice.
- **Abhängigkeit von [`slice-v2-datetimeoffset`](../in-progress/slice-v2-datetimeoffset.md):** der Leser verlangte ihn in `done/`, weil die DoD `Edm.DateTimeOffset` nannte. **Entschieden** (Architect, 2026-12-02): keine Bedingung; der Leser liest die Werte über dieselbe Stelle wie der Leser der Antworten (`SPEC-172` Nr. 8 g), und `Edm.DateTimeOffset` aus V2 bleibt bis dahin `property_typ` (`SPEC-170` Nr. 3). Sendung an den Nehmer in dessen §1 eingetragen (`AGENTS.md` §3.13): liegt dieser Slice bei dessen Start in `done/`, führt er den Fänger der Werte auch an diesem Leser. Beide ändern `jsoncodecv2` und laufen nicht zugleich (§4) — **Ausgang:** entfallen als Bedingung (der Slice schloss ohne `slice-v2-datetimeoffset` in `done/`); die Sendung steht weiter in dessen §1, dazu die Sendung zu F-5 (unten).
- **Prüfung gegen [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)** (Folgepflicht dort, Architect, 2026-12-02): kein neues Element des Modells (`MERGE` ist `EingabePatch`, keine neue Ursache, `offen` und `bind` kommen nur nicht vor), kein Port ändert sich, der Satz der Version `2.0` bleibt ohne `Eingabe`; die Bedingungen (a) bis (d) berührt der Slice nicht, keine Folge-ADR (Fänger E20) — **Ausgang:** entfallen (Verifikation, Tabelle zu [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md): alle drei Bedingungen halten, der Diff berührt `src/hexagon` nicht).
- Randformen (`AGENTS.md` §3.12, §3.16): **Entschieden** (Architect, 2026-12-02): Raster und Zusatztabellen unten; jede Zelle nennt eine Nummer des Vertrags — **Ausgang:** entfallen (der Implementer fand keine Zelle ohne Ort und gab keine Randform zurück; die Verifikation löste jede Zelle gegen eine Nummer auf).
- **Kollision mit [`slice-v2-filter-funktionen-modell`](../done/slice-v2-filter-funktionen-modell.md) und [`slice-v2-query-plus`](../done/slice-v2-query-plus.md)** (Worktrees `-wt-filter` und `-wt-qplus`; Planner beim Start, gelesen am Diff `main...slice-v2-filter-funktionen-modell`, Spitze `9f22a25f`, und am Block von `slice-v2-query-plus`, dessen Zweig noch keinen Commit über `main` trägt): keiner nennt `jsoncodecv2` oder einen Pfad dieses Blocks. Die Spezifikation ändert der erste in `SPEC-165`, `SPEC-167`, `SPEC-191`, `SPEC-196`, der zweite in `SPEC-110`, `SPEC-139`, `SPEC-162`, `SPEC-173`, `SPEC-175`, dieser allein die *Stand*-Sätze in `SPEC-172` Nr. 8 und im Kopf von `SPEC-180` (Zeilen 4883 und 4973 am Stand `8a4b9941`; die nächsten Zeilen des zweiten sind `SPEC-173` Nr. 8 in Zeile 4928 und `SPEC-175` Nr. 8 in Zeile 4964, getrennt durch unveränderte Zeilen, kein Konflikt erwartet; der Merge zeigt es). Gemeinsam ist die Tabelle der Historie am Ende der Spezifikation: jeder hängt eine Zeile an derselben Stelle an, der später gemergte Zweig sieht einen Konflikt, aufzulösen durch alle Zeilen in der Folge der Daten. `slice-v2-query-plus` ändert `src/bootstrap/version_wahl_test.go` und `tests/integration/v2_rundlauf_test.go`, die Fänger der Verdrahtung neben E19 und E19 selbst (`TestV2Methoden`); dieser Slice ändert beide nicht, der Reviewer hält E19 nach dem Merge von `main` gegen die dann geltende Fassung. Wer zuerst nach `main` kommt, entscheidet der erste Verifier-Pass (Übergangsregeln Nr. 5) — **Ausgang:** entfallen: `slice-v2-query-plus` kam zuerst nach `main` (`d3f30e2c`), der Zweig trägt `main` seither (Merges `cadf80a8` und der Merge der Closure), kein Konflikt in Code oder Spezifikation, `make gates` grün auf `0f994e47`; E19 (`TestV2Methoden`) ist gegen die dann geltende Fassung grün.
- **Review `2026-12-02-slice-v2-schreib-eingabe-review`** (Reviewer; Fix-Runde Implementer, 2026-12-02): F-1 (MEDIUM, die Zweige von `TestEingabeGleichzeitig` ohne Prüfung ihres Weges) — **Ausgang:** behoben: `TestEingabeGleichzeitigWege` prüft je Zweig der 26 und je Art den Weg (`ok`, Ursache, `kontext`, `src`, `programmfehler`) und zählt die Wege gegen `model.AlleEingabeUrsachen`; die zwei Fixture-Mutationen des Reviews und eine dritte am Zweig „Kontext nach dem Lesen“ rot (§3, Mutationen der Fix-Runde). F-2 (LOW, `LH-FA-04` in der Commit-Nachricht) — **Ausgang:** behoben ab der Fix-Runde, die Commits nennen `LH-FA-17`, `LH-QA-05`, `LH-RB-01`; der Commit `df0985b2` bleibt, wie er ist. F-3 (LOW, Kopf des Plans mit *Stand*) — **Ausgang:** behoben. F-4 (INFO, `SPEC-128` kennt keine Form für eine Zeile der Tabelle nach dem Code; N2 steht deshalb als Absatz) — **Ausgang:** weiter offen; Adresse: Architect (`SPEC-128` Nr. 1, 5, 12), geführt als `BEO-REPO/groessenmarke-ohne-form-fuer-zeile-nach-dem-code` (Stand *offen*); mit der Auflage V-1 entfällt N2, die Frage der Form bleibt (siehe V-2). F-5 (INFO, die Regel „`Edm.Date` gehört in V2 nicht zu den sieben“ an drei Stellen des Pakets: `entity.go`, `schreiber_bau.go`, `eingabeUnterstuetzt`) — **Ausgang:** eingetreten und weitergegeben: Sendung an [`slice-v2-datetimeoffset`](../in-progress/slice-v2-datetimeoffset.md), dessen §1 sie nach dem Lesen von *Ausdrücklich NICHT* und DoD im selben Commit führt (`AGENTS.md` §3.13); keine Änderung in diesem Slice.
- **Verifikation `2026-12-02-slice-v2-schreib-eingabe-verifikation`** (Verifier; Auflage an den Implementer, 2026-12-02): V-1 (MEDIUM, die Zuteilung E6 ii nur bis 1 MiB gefangen, das Negativ N2 ohne tragenden Grund) — **Ausgang:** behoben: `TestEingabeZuteilung` bis 8 MiB − 64 unter `make test` mit dem Build-Tag wie in `jsoncodec`, Mutation rot in 5 von 5 Prozessen (§3, *Zuteilung bis zur Standardgrenze*), in `0f994e47`; die Verifikation hat den Fix nicht gesehen (ihr Stand ist `94d64f16`), und `make gates` ist auf `0f994e47` grün. V-2 (INFO, eine Zeile der Tabelle nach dem Code, `SPEC-128`; bestätigt F-4) — **Ausgang:** weiter offen; Adresse: Architect, geführt im selben Register-Eintrag wie F-4.
**Raster der Randformen** (Operation `LeseEntity` mit `art` `POST`, `PATCH` für `MERGE` und `PATCH`, `PUT`; dieselbe Zelle gilt für alle drei, wo die Zusatztabelle *Art* nichts anderes nennt; „8 x“ steht für `SPEC-172` Nr. 8 x):

| Argument | fehlend | leer | `null` | unbekannt oder fremd | doppelt | falscher Typ | Grenze |
|---|---|---|---|---|---|---|---|
| `ctx` | nil: `SPEC-180` Nr. 1 a | gilt nicht: ein Kontext ohne Wert ist gültig | wie fehlend | beendet: `SPEC-180` Nr. 1 b, c | gilt nicht: ein Argument | Typed-nil: `SPEC-180` *Ungeprüft* | gilt nicht |
| `src` | nil: `SPEC-180` Nr. 1 a | ohne Byte oder nur Leerraum: `SPEC-181` Nr. 2 a (`syntax`) | JSON `null`: 8 d (`struktur`) | Fehler des Stroms: `SPEC-180` Nr. 3, `SPEC-126` Nr. 2 | gilt nicht: ein Strom | Typed-nil: `SPEC-180` *Ungeprüft* | `grenze`: 8 c, `SPEC-181` Nr. 2 c |
| `contentType` | nil oder ohne Element: 8 b, `SPEC-181` Nr. 1 | leeres Element, nur Leerraum: ebenda | gilt nicht: Zeichenketten | Atom, XML, Text, `charset` anders: 8 b; fremder Parameter, `odata=verbose`: ohne Wirkung, 8 b | zwei Kopfzeilen, zweites `charset`: `SPEC-181` Nr. 1 | gilt nicht: der Typ ist fest | gilt nicht: der Leser setzt keine Grenze und teilt jedes Element einmal |
| `m`, `entitySet`, `art`, `grenze` | `SPEC-180` Nr. 1 a | `SPEC-180` Nr. 1 a | Nullwert des Modells: 8 a | Set unbekannt, `art` fremd, Version nicht `2.0`: `SPEC-180` Nr. 1 a, 8 a | gilt nicht: je ein Argument | gilt nicht: Typen der Signatur | `grenze` kleiner 1: `SPEC-180` Nr. 1 a |
| Wurzel | leerer Body: `SPEC-181` Nr. 2 a | `{}`: 8 h (`POST`, `PUT` `fehlend`; `PATCH` leer) | 8 d (`struktur`) | Array (Sätze), String, Zahl: 8 d | doppelter Name: 8 c | 8 d | Tiefe, Länge: 8 c |
| Hülle `d` | Wurzel ist die Entity: 8 d | `{"d":{}}`: 8 d, 8 h (Ort `/d/<Name>`) | `{"d":null}`: Name nach 8 d, 8 f | weiteres Mitglied neben `d`, Typ mit Mitglied `d`: 8 d | `d` zweimal: 8 c | kein Objekt: Name nach 8 d, 8 f | zählt zur Tiefe: 8 c; fällt höchstens einmal: 8 d |
| `__metadata` | Typ des Sets: 8 e | `{}`: Typ des Sets, 8 e | `struktur`: 8 e | fremdes Mitglied: ohne Wirkung, 8 e | doppelter Name darin: 8 c | `struktur`: 8 e | gilt nicht: keine eigene Grenze |
| `__metadata.type` | Typ des Sets, abstrakt `odata_typ`: 8 e | `odata_typ`: 8 e | `odata_typ`: 8 e | unbekannt, Alias, mit `#`, außerhalb der Ableitung, abstrakt: 8 e | doppelt: 8 c | `odata_typ`: 8 e | Ring in `BaseType`: 8 e, Nr. 3 |
| `__metadata.uri`, `etag`, `id` | ohne Wirkung: 8 e | ohne Wirkung: 8 e | ohne Wirkung: 8 e | fremdes Set, fremder Schlüssel: ohne Wirkung, 8 e, 8 k | doppelt: 8 c | ohne Wirkung: 8 e | gilt nicht |
| Property unterstützten Typs | 8 h (`fehlend` bei `POST`, `PUT`, wenn erforderlich) | `""`: `Edm.String` genannt (`SPEC-180` Nr. 2), sonst Form nach 8 g | 8 g, `SPEC-181` Nr. 6 | Marker, Sonderwert des Dienstes: 8 g | 8 c | `typ`: 8 g, Nr. 4 | Bereiche und Längen: 8 g, Nr. 4, 8 c |
| Property nicht unterstützten Typs | nie erforderlich: 8 h, `SPEC-181` Nr. 7 a | `property_typ`: 8 f | `property_typ`: 8 f | `property_typ`: 8 f | 8 c | `property_typ`: 8 f | Tiefe: 8 c |
| Schlüssel-Property | `fehlend` bei `POST`, `PUT`, `Schluessel` leer bei `PATCH`: 8 h, `SPEC-180` Nr. 2 | `''` als Literal: 8 h, `SPEC-126` Nr. 11 | `null` bei jeder Art: 8 g | U+0000: `schluessel`, 8 h | 8 c | `typ`: 8 g | Literalform: 8 h, Nr. 5 |
| Navigation-Property | kein Eintrag: 8 f | `{}`: `navigation`, 8 f | `navigation`: 8 f | `__deferred` ohne Wirkung, Bindung und Deep Insert `navigation`: 8 f | 8 c | `navigation`: 8 f | Tiefe: 8 c |
| anderer Name | gilt nicht: nur genannte Namen | leerer Name: `unbekannte_property`, 8 f | `unbekannte_property`: 8 f | `@…`, `__…`, `d` neben einem Mitglied: 8 f | 8 c | `unbekannte_property`: 8 f | Länge des Ortes: `SPEC-180` Nr. 3 |
| Abbruch | vor dem Lesen, vor jedem `Read`, nach dem letzten: `SPEC-180` Nr. 1 b, c | gilt nicht | gilt nicht | im Deuten: `SPEC-180` *Ungeprüft* (N1) | gilt nicht | gilt nicht | gilt nicht |
| Wiederholung | gleiche Bytes, gleiches Ergebnis, jede Zerlegung: `SPEC-180` Nr. 5 | ebenda | ebenda | gleichzeitige Aufrufe: `SPEC-180` Nr. 5 | ebenda | ebenda | ebenda |

**Zusatztabelle Art × Hülle** (die Zusage hängt von `art` ab):

| Art | ohne Hülle | mit Hülle | Fänger |
|---|---|---|---|
| `POST` | Pflicht, Schlüssel immer, Ort `/<Name>` (8 h) | dasselbe, Ort `/d/<Name>` | E12, E13 |
| `PATCH` (auch für `MERGE`) | keine Pflicht, `{}` ergibt leere `Properties`, `Schluessel` leer bei fehlendem Teil (8 h, 8 a) | dasselbe mit `{"d":{}}` | E12, E13 |
| `PUT` | wie `POST`; die Ausgabe des Schreibers wird gelesen (8 h) | wie `POST`; das Echo einer Antwort trägt die Hülle | E12, E18 |
| jede | U+0000 und `null` am Schlüssel (8 h, 8 g) | ebenso | E11, E13 |

**Zusatztabelle Paare** (mehrere Verstöße; je Paar beide Folgen im Dokument, wo die Folge eine Rolle spielt):

| Paar | Ergebnis | Ort im Vertrag | Fänger |
|---|---|---|---|
| Programmfehler und beendeter Kontext | Programmfehler | `SPEC-180` Nr. 1 b | E2 |
| beendeter Kontext und `content_type` | Kontext | `SPEC-181` Nr. 8 b, c | E3 |
| `content_type` und `syntax` | `content_type`, kein `Read` | `SPEC-181` Nr. 8 c | E4 |
| Verstoß des Lesens hinten, des Deutens vorn | Lesen | `SPEC-181` Nr. 8 d | E15 |
| Verstoß in erhaltenen Bytes und Abbruch danach | Verstoß | `SPEC-180` Nr. 1 c | E3 |
| fehlerhaftes Mitglied vor `__metadata` mit ungültigem `type` | `odata_typ` | 8 e, 8 i | E15 |
| `__metadata` kein Objekt hinter einem fehlerhaften Mitglied | `struktur` an `__metadata` | 8 e, 8 i | E15 |
| `unbekannte_property` und `navigation` | das erste im Dokument | 8 i | E15 |
| `property_typ` und `typ` | das erste im Dokument | 8 i | E15 |
| Verstoß in einem Mitglied und `fehlend` | das Mitglied | 8 i | E15 |
| zwei fehlende Properties | die erste in der Folge des Modells | 8 h | E12 |
| am selben Namen: doppelter Name und ungültiger Wert | `doppelter_name` | 8 c, `SPEC-181` Nr. 8 d | E15 |
| am selben Mitglied: nicht unterstützter Typ und `null` an nicht nullbarer Property | `property_typ` | 8 f | E10 |
| am selben Mitglied: Navigation und `__deferred` mit Nicht-Objekt | `navigation` | 8 f | E10 |
| Hülle und Verstoß darin | der Verstoß, Ort mit `/d` | 8 d | E8 |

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

**Stand der Closure** (Planner, 2026-12-02, nach dem Merge von `main` im Zweig, Merge-Commit `ce82116e`; das reine `git mv` nach `done/` folgt als eigener Commit, danach der Merge nach `main`, kein Push). Belege: Review `docs/reviews/2026-12-02-slice-v2-schreib-eingabe-review.md` (0 HIGH, 1 MEDIUM, 2 LOW, 2 INFO; Commit `3c1433ec`), Fix-Runde `13bdbb1f`, Verifikation `docs/reviews/2026-12-02-slice-v2-schreib-eingabe-verifikation.md` auf `94d64f16` (nicht konform, 1 MEDIUM V-1, 1 INFO V-2; Commit `ec79a85c`), Auflage V-1 umgesetzt in `0f994e47`. **Die Verifikation hat `0f994e47` nicht gesehen:** V-1 ist vom Implementer behoben und durch `make gates` auf `0f994e47` (Exit 0) und seine Mutation (rot in 5 von 5 Prozessen) belegt, nicht von einem Verifier nachgemessen; Review und Verifikation sind je einmal gelaufen (Entscheidung des Users: Durchstich vor Härtung).

**Gegenstand:** geliefert. `jsoncodecv2.NewEingabe()` (Paket `src/adapters/driven/odata/jsoncodecv2`, `SPEC-172` Nr. 8 a bis j) erfüllt `outbound.ODataEingabe` und `SPEC-180` für die Version `2.0`: Hülle `d`, `__metadata` und `__deferred`, Pflicht und Schlüssel je Art (`POST`, `PATCH` für `MERGE`, `PUT`), 17 erreichbare Ursachen, Werte nur über die Stelle des Lesers der Antworten. Beide *Stand*-Sätze der Spezifikation entfallen. **Das Binary blieb unverändert:** der Leser ist nirgends verdrahtet, ein V2-Service ergibt weiter `ODR-E6006` (`TestV2Methoden`; die Verifikation sah 10 von 10 Sondenanfragen am gebauten Binary); kein Eintrag im Handbuch, kein Fehlercode, Schlüssel oder Kommando kam hinzu. `jsoncodec` und das Modell sind unberührt ([ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) hält).

**Größen:** Messung 2824 von Marke 2700 (`git diff --numstat 8a4b9941..0f994e47` über die 14 Pfade des Blocks, vom Planner nachgerechnet), Auslastung 1,05, Schätzung *S* 1985, Messung ÷ *S* 1,42. **Die Marke ist überschritten und trägt den Eintrag `ueberschreitung: 2900`** (`SPEC-128` Nr. 5 d, 12 a): der Eintrag deckt die Messung, sein Grund nennt Fänger (Achse Hülle durch fast jeden Fänger, Formen von `__metadata` und `__deferred`, Raten von E17, `TestEingabeGleichzeitigWege` aus F-1, `TestEingabeZuteilung` aus V-1), kein Fänger fehlt der Marke wegen; der Verifier hielt ihn bei 2806 für berechtigt und erwartete den Fänger zu V-1 darunter. Die Marke ist nicht ersetzt. Datenpunkt der Formel, die hier unterschätzt: Evidenz in `BEO-REPO/schaetzformel-unterschaetzt-werkzeug-mit-prozessen`.

**Mutationen:** Tabelle *Zusage · Fänger* (E1 bis E20, N1) mit der Mutation je Zusage, Raten von E17, Generator und Mutationen der Fix-Runde in §3. Der Verifier fuhr neun Mutationen an Elementen, die weder Plan noch Review nannten (alle rot), und belegte `make gates` aus dem Log des Implementers (Stufen `test` und `race` frisch, aus dem Cache nur die vorbereitenden Schichten).

**Finding-Klassen** (aus dem Review, `AGENTS.md` §3.17): Zweigmenge des Gleichzeitig-Tests ohne Zählprüfung (F-1, `BEO-REPO/zweig-ohne-lauf-unter-dem-detektor`) · Commit nennt fremde Anforderung (F-2) · Plan-Kopf nicht nachgezogen (F-3, `AGENTS.md` §3.9) · Negativ außerhalb der Tabelle wegen der Formel (F-4, V-2) · Typenmenge an mehreren Stellen im Paket (F-5). Dazu aus der Verifikation: Negativ mit nicht tragendem Grund (V-1, `BEO-REPO/fanger-endet-an-der-speichergrenze-des-containers`).

**Risiko-Ausgänge (§6):** je Punkt im Plan selbst. Entfallen: Abhängigkeit von `slice-v2-datetimeoffset` (als Bedingung), Prüfung gegen [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md), Randformen, Kollision mit den Zweigen von `slice-v2-filter-funktionen-modell` und `slice-v2-query-plus`. Eingetreten und aufgelöst: F-1 bis F-3, V-1; eingetreten und weitergegeben: F-5 (Sendung). Weiter offen, je mit Adresse: S1 und die Formen der Client-Bodies (User, S1 in `welle-odata-v2-schreiben` §5), F-4 und V-2 (Architect, Register).

**Rückgaben:** an den Architect: `SPEC-128` kennt keine Form für eine Zeile der Tabelle nach dem Code (`BEO-REPO/groessenmarke-ohne-form-fuer-zeile-nach-dem-code`, §3.13: als Zeile mit Ausgang *offen* in §6). An den User: die Aufzeichnung eines Connectors, die S1 und `SPEC-172` Nr. 8 k bestätigt; bis dahin gilt A1.

**Steering-Loop-Einträge:**

- Lerneintrag, benannte Spec-Lücke, geschlossen vor dem Code: die Randformen des Lesers der Client-Bodies (Hülle, `__metadata`, `__deferred`, Werte, Pflicht, Rangfolge) standen vor dem ersten Code-Commit in `SPEC-172` Nr. 8; der Implementer fand keine Zelle des Rasters ohne Ort und gab keine Randform zurück. Gegenstück: `LH-FA-17`. Kein `liegt in`: verkörpert in der Spezifikation.
- Lerneintrag, benannte Spec-Lücke, offen: `SPEC-128` Nr. 1, 5 und 12 kennen keine Form für eine Zeile der Tabelle nach dem Code; ein Negativ wandert in einen Absatz, den eine Prüfung „jede Zusage hat eine Zeile“ nicht sieht. Adresse: Architect; `BEO-REPO/groessenmarke-ohne-form-fuer-zeile-nach-dem-code`.
- Lerneintrag, gezählt: F-1 ist das Muster *Zweig ohne Lauf unter dem Detektor* in schwächerer Form (die Zahl der Ursachen stimmt, der Weg der Zweige ohne Ursache nicht); das Mittel der verkörperten Regel (Menge aus dem Modell mit Zählprüfung) hielt hier erst nach dem Review, weil die Zählprüfung nur die Ursachen zählte. Evidenz zu `BEO-REPO/zweig-ohne-lauf-unter-dem-detektor` (20 Belege, verkörpert).
- Lerneintrag, gezählt: V-1 ist ein Negativ, dessen Grund („der Block trägt keine solche Datei“) eine Frage des Plans ist und kein Merkmal der Klasse; das Schwesterpaket hatte die Lösung. Evidenz zu `BEO-REPO/fanger-endet-an-der-speichergrenze-des-containers` (zweiter Beleg) und `BEO-REPO/auflage-nach-der-pruefung-ohne-zweite-pruefrunde` (zweiter Beleg, der Fix liegt hinter der Prüfrunde).
- Lerneintrag, gezählt: die Formel von `SPEC-128` unterschätzt diesen Slice (1,42). Evidenz zu `BEO-REPO/schaetzformel-unterschaetzt-werkzeug-mit-prozessen` (dritter Beleg, erster ohne Prozesse).

**Register:** neu `BEO-REPO/groessenmarke-ohne-form-fuer-zeile-nach-dem-code`; Evidenz `slice-v2-schreib-eingabe` zu `BEO-REPO/fanger-endet-an-der-speichergrenze-des-containers`, `BEO-REPO/zweig-ohne-lauf-unter-dem-detektor`, `BEO-REPO/schaetzformel-unterschaetzt-werkzeug-mit-prozessen` und `BEO-REPO/auflage-nach-der-pruefung-ohne-zweite-pruefrunde`. Neu an der Schwelle von 3 Belegen: `BEO-REPO/schaetzformel-unterschaetzt-werkzeug-mit-prozessen`; sein Ausgang fällt im Lese-Schritt der Closure von `welle-odata-v2-schreiben`, nicht in dieser Slice-Closure.

**Drei Paarungen:** Anker (kein Feld `liegt in` in diesem Slice, nichts verkörpert) · Folge-Slice (`slice-v2-mutationen` in `open/` führt die Verdrahtung und das Handbuch in §1 mit diesem Slice als Geber; `slice-v2-datetimeoffset` in `open/` führt die Sendungen zu den Werten und zur Menge der Typen in §1; `slice-v2-upsert` und `slice-v2-links` nehmen Array von Sätzen und Navigation im Body in ihrem §1) · Register (jede genannte Kennung `BEO-REPO/<slug>` existiert, jedes `evidence/` ist nicht leer) — die nächste Welle-Closure prüft die Paarungen erneut.

**Folge:** der Start-Trigger von [`slice-v2-mutationen`](../open/slice-v2-mutationen.md) (`slice-v2-schreib-eingabe` in `done/`) ist mit dem Move erfüllt, sobald der Zweig auf `main` liegt; dessen weitere Bedingungen (S4, S10 beantwortet) sind unberührt.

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

**Vorgelagert — offene Beobachtungen sichten:** Register beim Start nachgezogen (Planner, 2026-12-02, `main` `8a4b9941`). `BEO-REPO/antwort-des-owners-auf-weniger-faelle-als-der-vertrag-traegt` (3×) ist verkörpert (`seit welle-odata-v2`) und wirkt über S1: die Annahme A1 trägt allein Format und Arten, die Liste der Entitäten bleibt offen. Offen und Risiko dieses Slice: `BEO-REPO/dienst-erfuellt-den-port-ohne-bindung` (2×): der Leser ist nicht verdrahtet, die Bindung an `outbound.ODataEingabe` trägt allein die Zuweisung im Test (E1); `BEO-REPO/regel-in-zwei-adaptern-ohne-sensor` (2×): die Prüfung des `Content-Type` steht als eigene Kopie neben der von `jsoncodec` (E1, E4), gleich hält sie allein die Tabelle der Erwartungen in E4; `BEO-REPO/fehlertext-nennt-ort-und-wert-ohne-faenger` (2×) für Ort und Ursache jedes `EingabeFehler` (E14, Schleife über die Ursachen); `BEO-REPO/tabelle-nennt-test-der-nicht-existiert` (2×): die Spalte *Fänger* nennt Dateien, die der Slice anlegt, und `TestV2Methoden`, das liegt — der Reviewer hält sie gegen den Quelltext; `BEO-REPO/fanger-endet-an-der-speichergrenze-des-containers` (1×) für die Zuteilung in E6; `BEO-REPO/sendeseite-der-marker-ohne-faenger` (1×) für `[REDACTED]` in E11 und E18 (die Fixture trägt den Marker, der Test prüft es). An der Schwelle offen und ohne Sub-Area dieses Slice: `BEO-REPO/schwerer-lauf-ohne-die-sperre` (3×; jeder schwere Lauf unter `flock`, Übergangsregeln Nr. 1). Kein offener Eintrag verlangt vor diesem Slice einen eigenen Slice, keiner erreicht durch ihn 3×.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
