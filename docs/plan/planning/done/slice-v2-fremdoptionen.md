# Slice slice-v2-fremdoptionen: Optionen ohne `$`, die das Ergebnis ändern würden, abweisen

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-odata-v2-iam](../welle-odata-v2-iam.md), Punkt 4 des Auftrags.

**Bezug:** `LH-FA-17`, `LH-QA-05`, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-173` Nr. 11 (Menge der verarbeiteten Namen, Abweisung jedes anderen Namens ohne `$`, Einhängestelle `WithFremdoptionen()`; der Vertrag entscheidet W5 (a), (b), (c) mit der Menge `asOfDate`, `fromDate`, `toDate`, `customPageSize`, `paging`, dazu Namen mit `sap-` und Aliase ohne Wirkung) · `SPEC-177` Nr. 1, `SPEC-178` Nr. 1 (Werte der fünf Namen) · `SPEC-170` Nr. 2, 3 · `SPEC-173` Nr. 1, 4, 6 und 8 · `SPEC-174` Nr. 1, 2 und 4 · `SPEC-160` Nr. 4 bis 6 · `SPEC-161` Nr. 2 · `SPEC-162` Nr. 1 bis 3 (Name, Wert, Rang und V4-Regel) · `SPEC-139` Nr. 11 und `SPEC-175` Nr. 3, 8 (Verdrahtung) · `LH-FA-17.a` · `ARC-011`.
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie.

**Verantwortlich:** pt9912 (Zweig slice-v2-fremdoptionen)

**Autor:** pt9912. **Datum:** 2026-12-01.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Ein V2-Dienst im Modus `mock` behandelt die fünf dokumentierten Optionen ohne `$` und `$skiptoken` nach `SPEC-173` Nr. 11 mit den bereits gelieferten Einhängungen `WithBlaettern()` und `WithZeit()`. Die zusätzliche Einhängung `WithFremdoptionen()` weist jeden anderen grammatisch zulässigen herstellerspezifischen Namen ohne `$` als `ODR-E6006` (`option`) am Ort seines Query-Segments ab. Namen mit bytegleichem Präfix `sap-` und gültige Parameter-Aliase bleiben in `Sonstige` ohne Wirkung. Kodierung, Namensgrammatik und Werte der verarbeiteten Optionen folgen ihren bestehenden Verträgen. Der Root bindet alle drei Einhängungen am V2-Mock; direkt aufgerufene Leser behalten das Verhalten ihrer jeweiligen Einhängungen nach `SPEC-173` Nr. 11.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Die Wirkung von `asOfDate`, `fromDate`, `toDate` ([`slice-v2-zeitscheiben`](../done/slice-v2-zeitscheiben.md)), von `paging` ([`slice-v2-paging`](../done/slice-v2-paging.md), [`slice-v2-paging-cursor`](../done/slice-v2-paging-cursor.md), [`slice-v2-paging-modi`](../done/slice-v2-paging-modi.md)) und `customPageSize` ([`slice-v2-paging`](../done/slice-v2-paging.md)) — Zusagen `LH-FA-17` d und e, Bedarf von open-iam; dieser Slice weist fremde Namen nach `SPEC-173` Nr. 11 c ab (`recordStatus`, `versionId`, `filterParentDate` und Unbekanntes).
- Dienste der Version `4.0` — ihre Lesart von Optionen ohne `$` bleibt nach W5 bestehen.
- Record, Replay und Import — die Aufzeichnung und der Match-Key führen die Query unverändert, und der Import liest den URL-Leser nie.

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

- [x] Der Leser V2 verarbeitet die sechs behandelten Namen nach `SPEC-173` Nr. 11 a und weist mit `WithFremdoptionen()` jeden anderen gültigen herstellerspezifischen Namen außerhalb der Ausnahmen nach Nr. 11 b als `option` ab (`LH-FA-17` Negative, `LH-RB-01`). Rang, Ort und Einhängung folgen `SPEC-173` Nr. 6 und 11; gültige `sap-`-Namen und Parameter-Aliase bleiben ohne Wirkung.
- [x] Am Binary belegt: jede bereits gelieferte Zeit- und Blätteroption bleibt am V2-Mock wirksam; `recordStatus`, `versionId`, `filterParentDate` und weitere gültige Fremdnamen ergeben `501` mit `ODR-E6006`. Gültige `sap-`-Optionen und Parameter-Aliase sind ohne Wirkung. Dieselben Fremdnamen an Version `4.0` und in Record/Replay folgen der bestehenden Lesart bzw. Aufzeichnung und dem Match-Key.
- [x] Kapitel zu V2 im Handbuch nennt die Namen und die Abweichung zur Version `4.0`.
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
| `src/adapters/driven/odata/urlparserv2` | update | Klasse der abgewiesenen Namen, Ausnahmen für Präfix `sap-` und Aliase, Name bytegleich nach Dekodierung |
| `src/bootstrap/version.go` und Satzwahl-Fänger | update | `WithFremdoptionen()` am vollständigen V2-Mock-Satz; Zeit- und Paging-Capability weiterhin aktiv. |
| Rundlauf V2 und V4 | update | Beleg am Binary, die bisherigen Paging- und Zeit-Fänger bleiben wirksam. |
| `docs/user/benutzerhandbuch.md` | update | Kapitel zu V2 |

**Leser des geänderten Verhaltens** (Startsichtung auf `5486385c` nach `sap-client`, `Sonstige`, `WithZeit` und `WithBlaettern`): `urlparserv2/query.go`, `urlparserv2/query_test.go`, `urlparserv2/orakel_test.go`; das Handbuch führt für Version `4.0` den Satz „Parameter ohne `$`, etwa `sap-client`, bleiben ohne Wirkung“, der für V2 eine Einschränkung braucht; die Tests zu `sap-client` unter `urlparser`, `baselineimport` und `tests/integration` gehören zu Version `4.0` und zum Import und bleiben.

**Zusage · Fänger · Mutation** (vor Code; die Klassen beziehen sich auf die bestehenden Verträge):

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| W1 | `WithFremdoptionen()` bindet die vier Namensklassen nach `SPEC-173` Nr. 11, die bestehenden fünf Optionen und `$skiptoken` bleiben nach ihren Einhängungen aktiv | Schleife über alle drei Einhängungs-Schalter (8 Kombinationen) und sechs behandelte Namen, gültigen Fremdnamen, `sap-` und gültigen Alias; Ergebnisfeld/Sonstige oder Ursache/Ort prüfen | je Schalter den falschen Namen abweisen oder eine behandelte Option verschlucken | andere |
| W2 | Die Dekodierung eines Namens erfolgt genau einmal, Groß-/Kleinschreibung zählt (`SPEC-162` Nr. 2, `SPEC-173` Nr. 11) | Je bearbeiteter Name, `sap-`-Präfix, Alias und Fremdname: literal, jedes einzelne Zeichen prozentkodiert, Hexschreibweisen, doppelte Kodierung und case-Abweichung an jeder wirksamen Stelle | Sondernamen vor Dekodierung klassifizieren oder case-insensitiv vergleichen | andere |
| W3 | Gültige herstellerspezifische Fremdnamen ergeben `option` am eigenen Segment, unabhängig vom Wert (`SPEC-173` Nr. 11 c, `SPEC-162` Nr. 2 und 3 b/e/f) | W5-Beispiele plus unbekannte Namen und Grenzen 1/128/129 Zeichen, zulässige Erst-/Folgezeichen, ohne `=`, leer, gewöhnlicher Wert, fehlerhafter Escape; ohne `WithFremdoptionen` Gegenprobe mit gültiger Wertform | Fremdname ohne Wert ignorieren oder Wert des abgewiesenen Namens lesen | andere |
| W4 | Gültige `sap-`-Namen und Parameter-Aliase bleiben in `Sonstige`, mit Wertdekodierung und Reihenfolge, Wiederholungen zulässig (`SPEC-162` Nr. 2, 3 d/e, `SPEC-173` Nr. 8 und 11 b) | beide Klassen, leerer/fehlender/wiederholter Wert, `%XX`, `%zz`, `+` je `QueryPlus`-Lesart, case-Abweichung und grammatisch fehlerhafter Alias | eine Ausnahmeklasse nicht bewahren, Wiederholung ablehnen oder Wertdekodierung entfernen | andere |
| W5 | Die verarbeiteten sechs Namen bleiben an ihren Fehlerklassen, Wertgrammatiken und Duplikaten gebunden (`SPEC-177` Nr. 1, `SPEC-178` Nr. 1, `SPEC-173` Nr. 11 a) | Vorläufer-Fänger mit voller Einhängung wiederholen, fehlend/leer/ungültig/dupliziert und gültig je Name, einschließlich eines zulässigen und eines unzulässigen Optionspaars | behandelten Namen als fremd oder gewöhnliche `Sonstige` behandeln | andere |
| W6 | Ungültige Form/Kodierung/Name und ungültige behandelte Option gehen vor Kompatibilitätsfehler, unter Kompatibilitätsfehlern entscheidet der erste der Lesefolge (`SPEC-160` Nr. 5, `SPEC-173` Nr. 6 und 11) | Paarprüfung nach §6 über beide Reihenfolgen im Query-Text, mit Leersegment und kodiertem Namen, Gesamtform/Pfad in ihrer festen Reihenfolge | ersten Kompatibilitätsfehler endgültig melden oder spätere Kompatibilität gewinnen lassen | andere |
| W7 | Der Root bindet die vollständigen Einhängungen je V2-Mock; der Dienst der Version 4, Record, Replay und Import behalten ihre Verträge (`SPEC-175` Nr. 3, 5, 8, `SPEC-173` Nr. 11) | Prozess mit gemischten Services, vollständige gültige Zeit-/Paging- und Fremdnamensproben; V4 ignoriert gültigen Fremdnamen, Record/Replay tragen den unveränderten Request, Import behandelt eine aufgezeichnete Beobachtung wie bisher | Fremdoptionen am V4-Satz einschalten oder an einem V2-Dienst nicht einschalten | andere |
| W8 | Der lesbare, abgewiesene Fremdname ergibt an jeder Ressource und Methode den Leserfehler vor der Ressourcenprüfung (`SPEC-195` Nr. 3 d, `SPEC-174` Nr. 4) | Collection, Einzel-Entity, `/$count`, `$metadata`, GET/HEAD und ein Methodenfehler, jeweils Fremdname; Body, Code, Ursache/Ort, keine späteren Workspace/Coverage/Entity-Ports | die Abweisung aus bestimmten Ressourcen oder Methoden herausnehmen | andere |

**Umsetzung W1 bis W8.** Der URL-Leser trennt die sechs Namen unabhängig von der Einhängung und prüft gültige Fremdnamen vor der Wertdekodierung. Ein deaktivierter Zeit- oder Blättername behält die bisherige Lesart. Die vollständige Einhängung sitzt an der V2-Auswahl des Mock. Der Porttest verwendet die bestehende Wache, der Prozesslauf beide V2-Dienste und den V4-Dienst. Import, Record und Replay behalten ihre eigenen Leser. Die Beispieldaten im Handbuch tragen den Unterschied am gleichen Dienst.

Der Rundlauf prüft bei jedem Pfad des Funktionsimports auch den Vorrang des Fremdnamens `anzahl` vor der Ressourcenprüfung (W8). Ohne Query und mit `$top` bleibt der Fehler des Funktionsimports bestehen.

**Gegenproben des Implementers.** Je Änderung ein Prozess ohne Race-Detektor, jeweils 1 von 1 kausal rot. Der Mutationslauf prüfte den Leser. Die feste Meldung `query/1` traf zuerst nur das Paket. Mit einem gültigen Vorgänger und dem Fremdnamen an Position zwei traf die Wiederholung auch `TestFremdRang`. Bei der gemeinsamen Liste meldete das Werkzeug die Nullprobe von `src/bootstrap` rot. Die drei Bootstrap-Tests liefen deshalb in isolierten Docker-Kopien zuerst unverändert grün und dann einzeln mit der jeweiligen Mutation. Die Binärprobe lief über `make test-integration`.

| Zusage | Eingriff | Roter Test |
|---|---|---|
| W1 | Fremdschalter abschalten, Zeit- und Blätterschalter je umkehren (3) | `TestFremdSchalter` |
| W2 | `fromdate` zusätzlich verarbeiten, Präfix vor Vergleich kleinschreiben (2) | `TestFremdNamen` |
| W3 | `versionId` ausnehmen, Abweisung vom Wert abhängig machen (2) | `TestFremdNamen` |
| W4 | Ausnahme für `sap-` bzw. Alias entfernen (2) | `TestFremdAusnahmen` |
| W5 | Behandelte Namen als fremd einstufen, Duplikatprüfung bei Fremdschalter auslassen (2) | `TestFremdSchalter`, `TestFremdRang` |
| W6 | Lesen nach Fremdname beenden, Ort auf `query/1` setzen (2) | `TestFremdRang` |
| W7 | Mock ohne Fremdschalter, Import mit Mock-Satz, Mock ohne Fremdschalter am Binary (3) | `TestWahlSatz`, `TestWahlImport`, `TestE2EMock/V2_Fremdoptionen` (beide V2-Dienste liefern 200 statt 501) |
| W8 | Fremdschalter am Mock entfernen (1) | `TestV2FremdAmPort` |

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): [welle-odata-v2](../done/welle-odata-v2.md) und [`slice-metadata-xml-typen`](../done/slice-metadata-xml-typen.md) (Trigger der [Welle](../welle-odata-v2-iam.md)) liegen in `done/`; [`slice-v2-paging-modi`](../done/slice-v2-paging-modi.md) und [`slice-v2-zeitscheiben`](../done/slice-v2-zeitscheiben.md) liegen in `done/`, die beiden Einhängungen und ihre Mock-Wirkungen sind geliefert. W5 (§6) ist entschieden, der Vertrag liegt auf `main`. Die gemeinsam genutzten URL-Leser-, Bootstrap- und Handbuchpfade werden nach diesen Lieferungen integriert.

**Marke:** Die Startbasis `5486385c` enthält die vier Geber und den Vertrag. Acht Zeilen der Klasse andere, 80 Produktzeilen und keine neuen Fakes ergeben 720 und die Marke 1000. Der Schnitt liegt unter der Schnittgrenze. Die Binärprobe nutzt die bestehende Registrierung in `stufe_mock_test.go`.

~~~groessenmarke
basis: 5486385cc13c499fa76a4099441f798361e529f5
pfad: src/adapters/driven/odata/urlparserv2/parser.go
pfad: src/adapters/driven/odata/urlparserv2/query.go
pfad: src/adapters/driven/odata/urlparserv2/query_test.go
pfad: src/adapters/driven/odata/urlparserv2/orakel_test.go
pfad: src/adapters/driven/odata/urlparserv2/fremdoptionen_test.go
pfad: src/bootstrap/version.go
pfad: src/bootstrap/version_wahl_test.go
pfad: src/bootstrap/v2_ursache_test.go
pfad: tests/integration/v2_rundlauf_test.go
pfad: tests/e2e/stufe_v2_fremdoptionen_test.go
pfad: tests/e2e/stufe_mock_test.go
produktcode: 80
fakes: 0
schaetzung: 720
marke: 1000
~~~

Die Größenmarke misst Einfügungen und Löschungen aus `git diff --numstat <Basis>..<letzter Commit des Slice>` über die Blockpfade, Tests eingeschlossen. Der Planner misst gegen die integrierte Parser- und Satzwahlbasis.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): die Größenmarke nach `SPEC-128` verlangt einen vor Code benannten Schnitt.
- `in-progress` → `open` (blockiert): eine Randform ohne Vertragsort.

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

- **W5 (a), Menge** — **Ausgang:** entschieden (Owner, [`welle-odata-v2-iam`](../welle-odata-v2-iam.md) §5, `SPEC-173` Nr. 11). Die verarbeiteten Optionen ohne `$` sind `asOfDate`, `fromDate`, `toDate`, `customPageSize` und `paging`; `$skiptoken` gehört zur bereits gelieferten Paging-Einhängung. Namen mit bytegleichem Präfix `sap-` und gültige Parameter-Aliase bleiben ohne Wirkung. Andere grammatisch gültige Namen ohne `$` sind Fremdoptionen.
- **W5 (b), Version 4** — **Ausgang:** entschieden (`SPEC-162` Nr. 3 e und `SPEC-173` Nr. 11). Version 4 behält ihre Lesart von Optionen ohne `$`.
- **W5 (c), Verträglichkeit** — **Ausgang:** entschieden (`LH-FA-17` Negative e, `LH-RB-01`, `SPEC-173` Nr. 11 c). Die ausdrückliche Kompatibilitätsantwort trägt `ODR-E6006`, Ursache `option`, Ort des Query-Segments. Die bestehende Entscheidung folgt dem dokumentierten V2-Umfang.
- **Aufgezeichnete Zeitabfragen** — **Ausgang:** Bestand (`SPEC-127` Nr. 8 i, 10 und 12; `LH-FA-18`). Eine aufgezeichnete Abfrage mit `asOfDate` ergibt eine gewöhnliche Beobachtung ohne ungefilterten Vollständigkeitsnachweis. Ein abweichender Wert derselben Entity ergibt den vorhandenen Importkonflikt `ODR-E6101`. Der Import ruft den URL-Leser des Mock nicht und bleibt außerhalb dieser Lieferung.
- **Lastenheft 1.1.0, Übergang** — **Ausgang:** entschieden (Owner, 2026-12-03, `LH-FA-17` Zusagen d/e). Die Ausführung der dokumentierten Optionen ist in [`slice-v2-paging-modi`](../done/slice-v2-paging-modi.md) und [`slice-v2-zeitscheiben`](../done/slice-v2-zeitscheiben.md) verortet. Der Start setzt beide in `done/` voraus. Dieser Slice verbindet die drei Einhängungen und weist die fremden Namen ab.

**Randformen des Vertrags** (`AGENTS.md` §3.12 und 3.16, `SPEC-173` Nr. 11). Die folgende Tabelle gilt je Ressourcenweg nach erfolgreichem Routing; der Leser kennt den Workspace nicht. Die Syntax/Grammatik der Namen folgt `SPEC-162` Nr. 2 und 3.

| Operation × Argumentart | Entscheidung | Ort | Fänger |
|---|---|---|---|
| `ParseURL`: keine Option / fehlender `=`-Teil oder leerer Wert am gültigen fremden Namen | keine Option / `option`, ob mit oder ohne `=` | `SPEC-162` Nr. 1, 3 e; `SPEC-173` Nr. 11 c | alle drei Formen |
| Gültiger neuer fremder Name / falsche Schreibweise eines behandelten Namens | `option` am Segment; auch gültige case-Abweichung am `sap-`-Präfix ist fremd | `SPEC-173` Nr. 11 | je Name und Stelle der Abweichung |
| Dekodierter Name leer, unzulässige Erst-/Folgezeichen, Längengrenze 128/129, unbekannter Name mit `$` | `option_name` für unzulässige Namen, gültige Fremdnamen `option` | `SPEC-162` Nr. 3 e/f; `SPEC-173` Nr. 4, 11 | jede Form, gültige Gegenprobe |
| Name prozentkodiert, doppelt kodiert, ungültiger Escape/UTF-8/NUL | einmal dekodieren, dann klassifizieren; Kodierungsverstoß ist `kodierung` | `SPEC-162` Nr. 2/3, `SPEC-161` Nr. 2 | je Form und Name |
| Fremder Name × Wert fehlt / leer / gültig / ungültige Kodierung | `option`, der nicht unterstützte Name wird vor seinem Wert entschieden | `SPEC-162` Nr. 2, `SPEC-173` Nr. 11 c | je Wertform und Position |
| `sap-` (auch Präfix allein) und gültige Aliase × Wert fehlt / leer / gültig / ungültige Kodierung | `Sonstige` mit leerem oder dekodiertem Wert; ungültige Kodierung `kodierung` | `SPEC-162` Nr. 2 und 3 d/e; `SPEC-173` Nr. 8, 11 b | beide Klassen, jede Wertform, `+` in beiden konfigurierten Lesarten |
| Wiederholung eines behandelten, eines fremden, eines `sap-`-Namens oder eines gültigen Alias | behandelt `option_doppelt`; fremd zuerst `option`; bei Ausnahmen beide in `Sonstige` | `SPEC-162` Nr. 3; `SPEC-173` Nr. 11 a bis c | je Klasse und kodierte Zweitnennung |
| `WithBlaettern` und `WithZeit` je an/aus, `WithFremdoptionen` an/aus × sechs behandelte Namen | Bei eigener Einhängung Wert nach Vertrag; ohne eigene Einhängung dokumentierter Name ohne `$` in `Sonstige`, `$skiptoken` ist `option`, auch mit `WithFremdoptionen` | `SPEC-173` Nr. 11 | Produkt aus 8 Kombinationen und 6 Namen, gültige und ungültige Werte |
| Dieselben Schalter × Fremdname, `sap-`, Alias | Fremdname mit `WithFremdoptionen` `option`, sonst `Sonstige`; die beiden Ausnahmen bleiben in `Sonstige` | `SPEC-173` Nr. 11 b/c | Produkt aus 8 Kombinationen und allen drei Klassen |
| GET/HEAD, Collection/Einzel/Anzahl/Metadaten und weitere Methode × fremder Name | Leserabweisung vor Ressourcen-/Methoden-/Workspaceprüfung | `SPEC-195` Nr. 3 d und e/f; `SPEC-174` Nr. 4 | Status, Ursache, Ort und Aufrufgrenzen, Paar mit unzulässiger Methode |
| Aufruf des Parsers wiederholt / Abbruch | gleiche Eingabe und Einhängung ergeben gleiches Ergebnis; kein Kontextargument, keine Zustandsänderung (`SPEC-160` Nr. 1, 3, 7) | `SPEC-160` Nr. 1, 3, 7 | Wiederholung auf derselben Instanz, bestehende Nebenläufigkeitsprobe |
| Version 4, Record, Replay, Import | bisheriger Vertrag | `SPEC-162` Nr. 3 e, `SPEC-170` Nr. 6, `SPEC-175` Nr. 5, `SPEC-127` Nr. 8 i | vorhandene Rundläufe mit gültigem Fremdnamen |

**Fehlerpaare und Rang** (je betroffener Name, beide Textreihenfolgen, wo beide in der Query liegen):

| Frühere Entscheidung | Konkurrierender Verstoß | Urteil und Ort | Fänger |
|---|---|---|---|
| Gesamtform/Pfad der URL | fremder Name in Query | form-/pfadbasiertes Urteil nach `SPEC-160` Nr. 5 und `SPEC-173` Nr. 6 | je früherer Verstoß, kein Ersetzen durch `option` |
| Ungültige Kodierung eines **gelesenen** Namens/Wertes oder ungültiger Name | fremder Name | `kodierung` bzw. `option_name` am verletzten Segment vor `option` (`SPEC-162` Nr. 2/3, `SPEC-173` Nr. 6) | beide Reihenfolgen, fehlerhafter Wert eines abgewiesenen Namens als eigener Gegenfall |
| Ungültiger Wert oder Wiederholung einer behandelten Paging-/Zeit-/Systemoption | fremder Name | `wert`, `option_doppelt`, ggf. andere gültige Leserursache vor `option` (`SPEC-177` Nr. 1, `SPEC-178` Nr. 1, `SPEC-173` Nr. 6) | je Klasse und behandeltem Namen |
| Fremder Name | weitere Kompatibilität (zweiter Fremdname, `$count`, `$format=atom`, nicht unterstützter Filter) | erster Verstoß der Kompatibilitätsklasse in der Lesefolge entscheidet mit seinem Ort (`SPEC-173` Nr. 6) | beide Reihenfolgen und unterschiedliche Ursachen/Orte |
| Fremder Name | Methoden-/Workspace-/Setfehler | `ODR-E6006` vor späteren Ports, soweit Route und Zuordnungsheader gültig sind (`SPEC-195` Nr. 3) | je späterem Verstoß, Kontrolle ohne Fremdname und mit fehlendem Zuordnungsheader |

Die integrierte Satzwahl bindet die Zeit- und Blätteroptionen in Version 2. Die Größenprüfung vor Code maß 0 von 1000 Zeilen. Die Wache am Port prüft den Ort und den Vorrang gegenüber fehlendem Set und unbekanntem Workspace.

**Rang am Funktionsimport.** Ausgang: eingetreten. Die Erwartung für `anzahl=1` in den drei Formen von `TopProducts` folgt dem Leser nach `SPEC-173` Nr. 11 und `SPEC-174` Nr. 4.

## 7. Closure-Notiz

**Lieferung.** W1 bis W8 belegen die Namensprüfung am V2-Leser und an beiden V2-Diensten des Mock. Handbuch und Binärtest zeigen die Abgrenzung zu V4, Aufzeichnung und Replay. Die Größenmessung am Implementierungsstand ergab 464 von 1000 Zeilen.

**Belege.** [Review](../../../reviews/2027-01-01-slice-v2-fremdoptionen.md) ohne Befund und [Verifikation](../../../reviews/2027-01-01-slice-v2-fremdoptionen-verifikation.md) bestätigen die Lieferung. Die 17 Gegenproben trafen ihre benannten Tests. `make gates` einschließlich Race und aller elf Integrationsstufen war grün. Die Entscheidungen in §6 tragen alle Randformen. Der Vorrang am Funktionsimport ist im Rundlauf belegt. Bei der Registerprüfung fiel keine neue Beobachtung an. Die drei Paarungen prüft die Welle beim Abschluss.

**Lerneintrag.** Beim Prüfen des Fehlerorts einen gültigen Parameter vor den ersten abgewiesenen Namen setzen. Die feste Angabe `query/1` blieb bei zwei konkurrierenden Fehlern in erster Position unentdeckt. `TestFremdRang` prüft deshalb auch `query/2` nach einer gültigen Ausnahme.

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

**Vorgelagert — offene Beobachtungen sichten:** Register am Tag der Anlage gesichtet (2026-12-01); der Planner zieht Treffer und Zähler beim Start nach. `BEO-REPO/antwort-des-owners-auf-weniger-faelle-als-der-vertrag-traegt` (3×) für W5: die Frage nennt Namen, Versionen und Betriebsarten; `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (7×). Kein offener Eintrag verlangt vor diesem Slice einen eigenen Slice.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
