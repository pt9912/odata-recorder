# Welle welle-odata-v2-iam: OData V2 für den lesenden IAM-Zugriff (Muss)

**Lifecycle:** Diese Datei entsteht bei der **Eröffnung** der Welle und liegt
flach unter `docs/plan/planning/`; bei Closure wandert sie per `git mv` nach
`done/` (neben ihre `welle-<Kennung>-results.md`). Der Zustand ist die
Verzeichnis-Position — kein Status-Feld. **Geplante Wellen bekommen noch keine
Datei:** Sie stehen in der Roadmap unter *Nächste Wellen* und nirgends sonst —
zwei Positionen, nicht drei.

**Zielmeilenstein:** M8 (Abnahme von `LH-FA-17`, Muss seit Lastenheft 1.1.0; die Erstabnahme M7 betraf es nicht).

**Verantwortlich:** pt9912. **Datum:** 2026-12-01.

---

## 1. Welle-Ziel

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wann Arbeit eine Welle braucht.

Ein IAM-Client liest einen als V2 deklarierten Dienst im Modus `mock` mit dem Ausschnitt, den sein Abgleich braucht: Werte vom Typ `Edm.DateTimeOffset`, `$filter` mit Zeichenketten-Funktionen, serverseitiges Blättern mit `__next` und `$skiptoken` und `$expand` über eine Navigation. Eine Option ohne `$`, die der Mock nicht auswertet und die das Ergebnis ändern würde, ergibt einen expliziten Kompatibilitätsfehler statt einer still ungefilterten Antwort (`LH-FA-17` Negative, `LH-RB-01`).

**Auftrag:** der User, 2026-12-01 („ja, plane die Welle V2 für IAM“), in der Reihenfolge der Slice-Liste (§4: erst `Edm.DateTimeOffset`, dann Funktionen, Blättern, Optionen ohne `$`, `$expand`).

**Lastenheft seit 2026-12-03 (Version 1.1.0, Entscheidung des Owners):** `LH-FA-17` ist Muss, und der Owner hat zugesagt, was diese Welle bisher als Vorschlag oder Ausschluss führte: `paging=cursor` und `paging=snapshot` werden angenommen und bedient (Zusage d, W7), Optionen ohne `$` werden verarbeitet statt abgewiesen oder ignoriert (Zusage e, W5), `Edm.DateTimeOffset` behält den Versatz (Zusage f, W3), `$expand` für V2 samt Aufnahme (Zusage g, W8 und W9). Wo ein Slice dieser Welle bisher „abweisen“ plante, ist das Lastenheft der höhere Rang; die Slices `slice-v2-paging`, `slice-v2-fremdoptionen`, `slice-v2-datetimeoffset`, `slice-v2-expand-bausteine` und `slice-v2-expand` tragen in §6 die Zeile *Lastenheft 1.1.0* mit Ausgang *offen*; der Planner schneidet sie neu, bevor sie starten. Der Closure-Trigger (§3) gilt weiter und deckt die Zusagen d bis g nicht allein: den Beleg je Zusage trägt der Abnahme-Rundlauf von `welle-odata-v2-hybrid-funktionen` (Roadmap, M8).

**Was der Bestand schon trägt** (aus [welle-odata-v2](done/welle-odata-v2.md), Umfang in `SPEC-170` bis `SPEC-175`): EDMX V2, `d.results`, `__metadata`, `Edm.DateTime`, zusammengesetzte Schlüssel, `$filter` mit Vergleichen und Verknüpfungen, `$select`, `$inlinecount` (vom User unter P1 geführt, bereits im Umfang) und das Folgen von `__next` beim Import (`SPEC-175` Nr. 4).

Eine Welle, weil der Closure-Trigger die Teile zusammen an einem Bestand beobachtet (filtern, blättern, erweitern und abweisen in einem Rundlauf); keine DoD eines einzelnen Slice trägt das.

## 2. Trigger (Welle startet)

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Roadmap-Regeln — ein Trigger ist **beobachtbar** dann, wenn ein *anderer*
Mensch ohne Rückfrage sagen kann, ob er eingetreten ist; ein Datum darf erwähnt
werden, aber nie Trigger sein. Und der **Start**-Trigger ist **kein Ergebnis
dieser Welle**: Steht er in der Slice-Liste unten, ist er falsch platziert.

- [welle-odata-v2](done/welle-odata-v2.md) liegt in `done/`: der Rundlauf V2, der Referenzdienst V2, das Kapitel zu V2 im Handbuch und der Nachzug der Fänger sind der Bestand, den diese Welle erweitert.
- [`slice-metadata-xml-typen`](done/slice-metadata-xml-typen.md) (ohne Welle) liegt in `done/`: ohne ihn lässt sich ein Dienst, der `$metadata` als `application/atom+xml` liefert, nicht importieren (Vorbedingung am Bestand, §5).
- Die Reihenfolge der Slices ist Priorisierung des Users; Abhängigkeiten stehen in §5, nicht im Trigger.

**Eingetreten** (Planner, Closure von `slice-metadata-xml-typen`, 2026-12-02): beide Bedingungen liegen in `done/`, auf `main` ab dem Merge des Zweigs `slice-metadata-xml-typen`. **Eröffnet** (Planner, 2026-12-02): die Roadmap führt die Welle unter *Offene Wellen* und nicht mehr unter *Nächste Wellen*; Register gesichtet (§5).

**Trigger je Slice (Code-Abhängigkeit, Zusatz zum Trigger):** Der Trigger der Welle bleibt formal und gilt für den Abschluss. Eine Entscheidung, die ein Slice in §6 als *offen* führt, ist vor seinem ersten Code-Commit beantwortet.

- [`slice-v2-filter-funktionen-modell`](done/slice-v2-filter-funktionen-modell.md) darf **vor** dem Trigger der Welle starten: er ändert `src/hexagon/model` und den Gang über den Filter-Baum in `src/hexagon/services/mock/deuten.go`, keinen V2-Adapter, kein Handbuch und keine Antwort des Binary. Er braucht seine zwei Entscheidungen (§6 dort, beantwortet) und den Vertrag auf `main` (liegt).
- [`slice-v2-query-plus`](done/slice-v2-query-plus.md), [`slice-v2-datetimeoffset`](open/slice-v2-datetimeoffset.md), [`slice-v2-paging-bausteine`](in-progress/slice-v2-paging-bausteine.md) und [`slice-v2-fremdoptionen`](open/slice-v2-fremdoptionen.md) brauchen den Trigger der Welle und ihre Entscheidungen (§6 dort).
- [`slice-v2-datenbasis-ohne-bedingung`](open/slice-v2-datenbasis-ohne-bedingung.md) braucht den Trigger und [`slice-expand-bausteine`](open/slice-expand-bausteine.md) in `done/` ([welle-expand-batch](welle-expand-batch.md)).
- [`slice-v2-filter-funktionen`](done/slice-v2-filter-funktionen.md) braucht den Trigger, `slice-v2-filter-funktionen-modell` in `done/` (erfüllt, auf `main` ab dem Merge des Zweigs `slice-v2-filter-funktionen-modell`) und [`slice-v2-query-plus`](done/slice-v2-query-plus.md) in `done/` (Kollision, F16 braucht `WithPlusLeerzeichen`; erfüllt, auf `main` ab dem Merge des Zweigs `slice-v2-query-plus`); [`slice-v2-paging`](open/slice-v2-paging.md) braucht den Trigger und `slice-v2-paging-bausteine` in `done/`.
- [`slice-v2-expand-bausteine`](open/slice-v2-expand-bausteine.md) braucht zusätzlich [`slice-expand-bausteine`](open/slice-expand-bausteine.md) ([welle-expand-batch](welle-expand-batch.md)) und `slice-v2-datenbasis-ohne-bedingung` in `done/`.
- [`slice-v2-expand`](open/slice-v2-expand.md) braucht [`slice-expand-ausfuehrung`](open/slice-expand-ausfuehrung.md) in `done/` und alle anderen Slices dieser Welle in `done/` (er trägt den Rundlauf der Welle).

## 3. Closure-Trigger (Welle schließt)

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wann Arbeit eine Welle braucht — der Trigger muss das *Mehr* gegenüber den
einzelnen Slice-DoDs benennen; kann er das nicht, liegt keine Welle vor.

- Alle Slices der Welle liegen in `done/`.
- `make gates` ist grün; `make gegenproben` ist grün.
- Ein Test am Binary zeichnet einen Referenzdienst V2 auf (Entity-Typ mit `Edm.DateTimeOffset`, eine Navigation mit und eine ohne Referenzbedingung, eine Collection über mehr als eine Seite), importiert die Session, legt einen Workspace an und beantwortet im Modus `mock` (Träger: [slice-v2-expand](open/slice-v2-expand.md)):
  - `$filter` mit einem Vergleich auf `Edm.DateTimeOffset` und mit einer der entschiedenen Funktionen liefert die erwartete Menge;
  - wer `__next` folgt, bis es fehlt, erhält jede Entity genau einmal, bei Wiederholung in derselben Folge (`LH-QA-02`);
  - `$expand` liefert über beide Navigationen die verknüpften Entities, eine leere Navigation ist leer;
  - ein `$filter` in der Schreibweise mit `+` als Leerzeichen liefert dieselbe Menge wie mit `%20` (Vorgabe von [`slice-v2-query-plus`](done/slice-v2-query-plus.md));
  - eine Anfrage mit `asOfDate`, `fromDate` oder `toDate` liefert nach [`slice-v2-zeitscheiben`](open/slice-v2-zeitscheiben.md) den Stand des Tages beziehungsweise des Zeitraums, ein Name ohne `$` außerhalb der Menge ergibt den Kompatibilitätsfehler `ODR-E6006`, `sap-client` bleibt ohne Wirkung (nach der Entscheidung in [`slice-v2-fremdoptionen`](open/slice-v2-fremdoptionen.md) §6);
  - `$filter` mit `in` und mit `paging=snapshot` samt Kopf `X-SF-Paging` (Träger: [`slice-v2-filter-in`](in-progress/slice-v2-filter-in.md), [`slice-v2-paging-modi`](open/slice-v2-paging-modi.md)); den Beleg am Binary für den Bedarf von open-iam trägt [`slice-v2-bedarf-rundlauf`](open/slice-v2-bedarf-rundlauf.md).
- Ein Dienst der Version `4.0` verhält sich wie vorher: die Tests von `welle-mock` und von [welle-expand-batch](welle-expand-batch.md) zur Version `4.0` laufen unverändert grün.
- Das Handbuch deckt ab, was das Binary dieser Welle kann; `make handbuch-check` und `make katalog-check` sind grün.
- Die Closure-Notiz liegt als `welle-odata-v2-iam-results.md` im Ruheort `done/`.

## 4. Slices in dieser Welle

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Lifecycle als State Machine — der Zustand eines Slice ist sein
Lifecycle-Verzeichnis und wird hier **nicht** gespiegelt.

| Slice | Titel | Bezug |
|---|---|---|
| [slice-v2-query-plus](done/slice-v2-query-plus.md) | (Toleranz d) `+` im Query nach einer Einstellung je Dienst, Vorgabe Leerzeichen | `LH-FA-17`, `LH-FA-08`; `SPEC-110`, `SPEC-162`, `SPEC-173`, `SPEC-175` |
| [slice-v2-filter-in](in-progress/slice-v2-filter-in.md) | (B1) Operator `in` in `$filter` (Bedarf von open-iam) | `LH-FA-17` Zusage i; `SPEC-173`, `SPEC-165` bis `SPEC-167` |
| [slice-v2-paging-modi](open/slice-v2-paging-modi.md) | (B2) `paging=snapshot` und `paging=cursor`, Kopf `X-SF-Paging` | `LH-FA-17` Zusage d; `SPEC-168`, `SPEC-173` |
| [slice-v2-zeitscheiben](open/slice-v2-zeitscheiben.md) | (B3) `fromDate`, `toDate`, `asOfDate` an zeitlich gestaffelten Entitäten | `LH-FA-17` Zusage e; `SPEC-173` |
| [slice-v2-datetimeoffset](open/slice-v2-datetimeoffset.md) | (nach B7) `Edm.DateTimeOffset` in V2: Metadaten, Antworten lesen und schreiben, Literale im Schlüssel und in `$filter` | `LH-FA-17`; `SPEC-170` bis `SPEC-173` |
| [slice-v2-filter-funktionen-modell](done/slice-v2-filter-funktionen-modell.md) | (2) Funktionen im Filter-AST: Knoten, Typprüfung und Auswertung im Interpreter | `LH-FA-17`, `LH-QA-02`; `SPEC-165` bis `SPEC-167`, `SPEC-191` |
| [slice-v2-filter-funktionen](done/slice-v2-filter-funktionen.md) | (2) Leser von `$filter` V2 liest die Funktionen; sichtbar am Binary | `LH-FA-17`, `LH-QA-05`; `SPEC-170`, `SPEC-173`, `SPEC-174` |
| [slice-v2-paging-bausteine](in-progress/slice-v2-paging-bausteine.md) | (3) `$skiptoken` lesen (eingehängt, noch nicht verdrahtet) und `__next` schreiben | `LH-FA-17`; `SPEC-168`, `SPEC-172`, `SPEC-173` |
| [slice-v2-paging](open/slice-v2-paging.md) | (3) Seitengröße und serverseitiges Blättern im Mock | `LH-FA-17`, `LH-FA-12`, `LH-QA-02`; `SPEC-170`, `SPEC-175` |
| [slice-v2-fremdoptionen](open/slice-v2-fremdoptionen.md) | (4) Optionen ohne `$`, die der Mock nicht auswertet, klar abweisen statt still ignorieren | `LH-FA-17`, `LH-QA-05`, `LH-RB-01`; `SPEC-173`, `SPEC-174` |
| [slice-v2-datenbasis-ohne-bedingung](open/slice-v2-datenbasis-ohne-bedingung.md) | (Toleranz b) Verknüpfungen ohne Referenzbedingung als Paare aus der Aufzeichnung, im Workspace les- und schreibbar (noch nicht verdrahtet) | `LH-FA-16`, `LH-FA-17`, `LH-FA-11`; `SPEC-127`, `SPEC-172`, `SPEC-264` |
| [slice-v2-expand-bausteine](open/slice-v2-expand-bausteine.md) | (5) Referenzbedingungen aus V2-Metadaten, eingebettete Entities in V2 schreiben, `$expand` lesen (eingehängt, noch nicht verdrahtet) | `LH-FA-16`, `LH-FA-17`; `SPEC-171` bis `SPEC-173`, `SPEC-264`, `SPEC-266` |
| [slice-v2-expand](open/slice-v2-expand.md) | (5) `$expand` im Mock für V2 und der Rundlauf der Welle | `LH-FA-16`, `LH-FA-17`, `LH-FA-11`; `SPEC-170`, `SPEC-175`, `SPEC-265` |

Der Zustand eines Slice ist das Verzeichnis, in dem seine Datei liegt; die Links der Tabelle nennen es. Marken und Betriebsregeln setzt der Planner beim Start (`SPEC-128`). Die Zahl in Klammern ist der Punkt des Auftrags, „Toleranz“ mit Buchstabe der Punkt der Entscheidung zur Toleranz (§5). Vor dem ersten Slice mit Wirkung am Binary liegt [`slice-metadata-xml-typen`](done/slice-metadata-xml-typen.md) (ohne Welle, Punkt (a); §2).

**Pflicht Handbuch:** Jeder Slice, dessen Ergebnis ein Anwender am Binary sieht, trägt in seiner DoD den Punkt zum Kapitel zu V2 (Ist-Zustand, wo die Beispiel-Datei das Verhalten ausdrückt als gebundenes Beispiel, sonst Prosa und Tabelle unter der Ausnahme von `SPEC-200` Nr. 1); die Bausteine ohne Verhalten am Binary nicht.

## 5. Abhängigkeiten

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Roadmap-Struktur: fünf Abschnitte.

- **Reihenfolge nach Bedarf** (Architect, 2026-12-03, nach dem Bedarf des Verbrauchers open-iam; Beleg `/Development/open-iam/spec/specification.md` SPEC-505 bis SPEC-508): B1 `slice-v2-filter-in` (nach `slice-v2-filter-funktionen` in `done/`), B2 `slice-v2-paging-bausteine`, `slice-v2-paging`, `slice-v2-paging-modi`, B3 `slice-v2-zeitscheiben`, dann `slice-v2-fremdoptionen`; B4 bis B7 (Schreiben, Metadaten, Anmeldung, Fehler und Journal) stehen in [welle-odata-v2-schreiben](welle-odata-v2-schreiben.md) und der Roadmap; **erst danach** `slice-v2-datetimeoffset`, `slice-v2-datenbasis-ohne-bedingung`, `slice-v2-expand-bausteine`, `slice-v2-expand`. W2, W3, W6, W8 und W9 verlieren damit Dringlichkeit (der Bedarf nutzt keine Funktionen, kein `DateTimeOffset`, keine Navigation); W4, W5 und W7 sind durch den Bedarf entschieden (§6 der Slices). Die Tabelle *Offene Entscheidungen* bleibt, ohne Frist für die zurückgestellten.
- Blockiert: [welle-odata-v2-schreiben](welle-odata-v2-schreiben.md) je Slice, nicht als Welle (`slice-v2-expand-bausteine` für die Verknüpfungen); `slice-v2-datetimeoffset` und `slice-v2-schreib-eingabe` laufen nicht zugleich (beide ändern `jsoncodecv2`), keiner wartet auf den anderen.
- Wird blockiert von: [welle-odata-v2](done/welle-odata-v2.md) (Trigger) und, allein für die zwei Slices zu `$expand`, [welle-expand-batch](welle-expand-batch.md) ([`slice-expand-bausteine`](open/slice-expand-bausteine.md), [`slice-expand-ausfuehrung`](open/slice-expand-ausfuehrung.md)).
- Reihenfolge der Slices (Pfeil heißt: braucht): jeder Slice mit Wirkung am Binary → `slice-metadata-xml-typen` (ohne Welle; über den Trigger); `slice-v2-filter-funktionen` → `slice-v2-filter-funktionen-modell`; `slice-v2-paging` → `slice-v2-paging-bausteine`; `slice-v2-expand-bausteine` → `slice-v2-datenbasis-ohne-bedingung`; `slice-v2-expand` → `slice-v2-expand-bausteine` und alle übrigen.
- **Einstellung je Dienst** (Punkte (c) bis (e) der Entscheidung zur Toleranz): `slice-v2-query-plus`, `slice-v2-datetimeoffset` und `slice-v2-paging` legen je einen Schlüssel an, der nur an einem Dienst der Version `2.0` gilt. Wer zuerst startet, legt den Mechanismus an (Prüfung je Version, Weitergabe je Dienst; für die zwei Codecs ein Satz je Dienst oder ein Argument je Aufruf, `SPEC-175` Nr. 3), die anderen nutzen ihn; die drei laufen nicht zugleich. Angelegt hat ihn [`slice-v2-query-plus`](done/slice-v2-query-plus.md) (in `done/`): die Einstellung als Option des Konstruktors des Lesers (`urlparserv2.WithPlusLeerzeichen`), der Satz je Service aus Version und Einstellungen des Dienstes in `src/bootstrap/version.go`, die Prüfung je Version in `konfig_version.go` und in `Build` (`SPEC-139` Nr. 2); `slice-v2-datetimeoffset` und `slice-v2-paging` nutzen ihn.
- Gemeinsame Dateien: `urlparserv2` (Query, Filter), `jsoncodecv2` (Schreiber), die Konfiguration unter `src/bootstrap`, Referenzdienst V2 und Kapitel zu V2 werden von mehreren Slices geändert; zwei davon laufen nicht zugleich in getrennten Zweigen, ohne dass der Planner die Kollision beim Start prüft. `slice-v2-filter-funktionen-modell` und `slice-v2-datenbasis-ohne-bedingung` fügen Tests in `src/hexagon/model` hinzu, das Paket, dessen Laufzeit unter dem Detektor in der CI über der Grenze lag ([CO-040](../carveouts/done/CO-040-race-gate-rot-in-der-ci.md), aufgelöst am 2026-12-02 mit 168,521 s für `model`, [slice-race-laufzeit-modell](done/slice-race-laufzeit-modell.md)); der Planner prüft beim Start die Lage zu diesem Slice.
- **Spec-Kennungen:** der Architect ändert die vorhandenen Verträge (`SPEC-165` bis `SPEC-175`, `SPEC-191`, `SPEC-264` bis `SPEC-266`). Braucht er eine neue Kennung, vergibt der Planner vorher den Bereich ([Übergangsregeln](README.md#parallelbetrieb-in-worktrees-übergangsregeln) Nr. 6).
- **Lastenheft:** geändert am 2026-12-03 (Version 1.1.0, `LH-FA-17` Muss, Zusagen a bis h), die Welle zieht nach (§1, §6, Tabelle unten); der folgende Wortlaut gilt vor dieser Änderung und ist nur noch für `LH-FA-16`, `LH-FA-08`, `LH-RB-01`, `LH-QA-02` und `LH-QA-05` Lesart. Gelesen: `LH-FA-17` (dokumentierter V2-Umfang, Negative; Out-of-Scope allein die Zusicherung vollständiger Kompatibilität zu allen SAP-spezifischen Erweiterungen), `LH-FA-16` (`$expand` im definierten Umfang), `LH-FA-08` (V4-Optionen, Funktionsbibliothek außerhalb der ersten Version; V4 bleibt), `LH-RB-01`, `LH-QA-02`, `LH-QA-05`. Der dokumentierte Umfang wächst in der Spezifikation (`LH-FA-17.a`).
- **Offene Entscheidungen** (Ausgang und Adresse in §6 des genannten Slice; Schweigen gilt nicht als Zustimmung):

  | Nr. | Frage in Kürze | Adresse | Ort |
  |---|---|---|---|
  | W1 | Trägt die Annahme 1 von [ADR-0011](../adr/README.md) noch, wenn V2 neue Elemente des Modells braucht, oder braucht es eine neue ADR? | entschieden: [ADR-0014](../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) `Accepted` (User, 2026-12-01) | [`slice-v2-filter-funktionen-modell`](done/slice-v2-filter-funktionen-modell.md) §6 |
  | W2 | Welche Funktionen von `$filter`? | User | ebenda |
  | W3 | Form von `Edm.DateTimeOffset` in JSON und URL, Verbleib des Versatzes | teils entschieden (User, 2026-12-01): jede Form lesen, Schreibform je Dienst; der Versatz bleibt erhalten (Owner, 2026-12-03, `LH-FA-17` Zusage f); offen allein der Vertrag über den Speicher des Versatzes (das Modell trägt einen Zeitpunkt, `SPEC-170` Nr. 4), Architect. **Empfehlung:** der Versatz wird je Wert als Angabe neben dem Zeitpunkt geführt, der Vergleich bleibt der Zeitpunkt; ein neuer Typ im Modell braucht eine Entscheidung nach [ADR-0014](../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) | [`slice-v2-datetimeoffset`](open/slice-v2-datetimeoffset.md) §6 |
  | W4 | Woher die Seitengröße, wie heißt der Schlüssel, was ist die Vorgabe? | entschieden (User, 2026-12-01): je Dienst, Vorgabe 1000; Grenzen im Vertrag, Architect | [`slice-v2-paging`](open/slice-v2-paging.md) §6 |
  | W5 | Welche Namen ohne `$` werden abgewiesen, gilt das auch für V4, und ist das mit dem Lastenheft vereinbar? | entschieden in der Richtung (Owner, 2026-12-03, `LH-FA-17` Zusage e): Optionen ohne `$` des dokumentierten Umfangs werden verarbeitet, andere abgewiesen; offen die Menge und die Wirkung je Name (`asOfDate`, `fromDate`, `toDate`, `recordStatus`, `versionId`, `filterParentDate`, `customPageSize`; Durchgereichtes wie `sap-client`), User und Architect. **Empfehlung:** Wirkung nach dem Handbuch von SAP, je Name ein Vertrag; Version `4.0` unverändert | [`slice-v2-fremdoptionen`](open/slice-v2-fremdoptionen.md) §6 |
  | W6 | Reichen die Referenzbedingungen des `$metadata` als Datenbasis von `$expand` in V2? | entschieden (User, 2026-12-01): mit und ohne Referenzbedingung; die zweite Datenbasis ist [`slice-v2-datenbasis-ohne-bedingung`](open/slice-v2-datenbasis-ohne-bedingung.md), ihren Vertrag schreibt der Architect | [`slice-v2-expand-bausteine`](open/slice-v2-expand-bausteine.md) §6 |
  | W7 | `paging=cursor` und `paging=snapshot`: abweisen oder als Anforderung des Blätterns annehmen? | entschieden (Owner, 2026-12-03, `LH-FA-17` Zusage d): annehmen und bedienen; offen die Form des Folgeverweises und seine Gültigkeit (Token), Architect. **Empfehlung:** `__next` trägt `$skiptoken` mit einem undurchsichtigen Token aus Position und Sortierung der Abfrage; `snapshot` bedient der Mock aus dem Zustand des Workspace zum Zeitpunkt der ersten Seite, `cursor` aus der Position; ein Token, der zu einer anderen Abfrage gehört, ist ein Fehler | [`slice-v2-paging`](open/slice-v2-paging.md) §6 |
  | W8 | `$select` mit Navigationspfad und `$expand` mit mehreren Navigationen: im Umfang? | `$expand` ist Zusage (Owner, 2026-12-03, `LH-FA-17` Zusage g); offen der Umfang (mehrere Navigationen, Tiefe, `$select` mit Pfad), User, Architect. **Empfehlung:** mehrere Navigationen einer Ebene und `$select` mit Navigationspfad als Teil der Zusage, mehr als eine Ebene (`A/B`) erst nach einer Antwort des Users | [`slice-v2-expand-bausteine`](open/slice-v2-expand-bausteine.md) §6 |
  | W9 | Wie nimmt ein Anwender auf, damit der Import Vollständigkeit belegt? | Architect, Planner; die Aufnahme von `$expand` ist Zusage (Owner, 2026-12-03, `LH-FA-17` Zusage g), das Rezept ist die Entwurfsentscheidung. **Empfehlung:** das Rezept steht im Handbuch: Navigation je Entity-Set mit `$expand` und `$inlinecount=allpages` abrufen, bis die letzte Seite erreicht ist; ohne diese Belege bleibt die Coverage `partial` (`LH-FA-11`) | [`slice-v2-expand`](open/slice-v2-expand.md) §6 |

- **Aus dem Handbuch von SAP** (2026-12-01, `2026-12-01-sap-handbuch-odata-v2-abgleich`; **gelesen, nicht gemessen**): vier Annahmen dieser Planung stehen in Frage. (a) Der Hersteller empfiehlt Integrationen `paging=cursor` und `paging=snapshot`; mit der vorgeschlagenen Abweisung erreichte ein Connector, der dem folgt, `__next` nie (W7). (b) Die Vorgabe des Dienstes ist eine Seite von 1000, der Vorschlag war „kein Blättern“ (W4). (c) Die Menge der Funktionen führt `trim`, der Vorschlag nicht (W2). (d) Referenzbedingungen kommen im Handbuch nicht vor; die Datenbasis von `$expand` ist damit weniger sicher als angenommen (W6). Die Vorschläge zu W3 und W5 sind um Formen und Namen ergänzt, W7 bis W9 sind neu. W3, W4 und W6 sind seit 2026-12-01 entschieden (unten); §1, §3 und §6 ändern sich mit den Antworten.
- **Entscheidung des Users zur Toleranz** (2026-12-01: „es muss für die Benutzer/Mandanten funktionieren“, „man könnte es auch konfigurierbar machen“): keine Ausrichtung auf das Beispiel eines Mandanten. Wo sich Varianten nicht widersprechen, nimmt der Recorder jede an; wo sie sich widersprechen, gibt es eine Einstellung je Dienst mit dem Verhalten nach dem Handbuch von SAP als Vorgabe. Daraus: (a) `$metadata` in jedem XML-Typ, erkannt am Inhalt (Nr. 44 und 16 der [offenen Entscheidungen](README.md#frühere-liste-offener-entscheidungen)); (b) `$expand` und Verknüpfungen mit und ohne Referenzbedingung (W6, S6 von [welle-odata-v2-schreiben](welle-odata-v2-schreiben.md)); (c) Zeitwerte in jeder Form lesen, die Schreibform des Mock je Dienst (W3); (d) `+` im Query je Dienst, Vorgabe Leerzeichen (Nr. 45); (e) Seitengröße je Dienst, Vorgabe 1000 (W4). Neue Einstellungen gelten nur an einem Dienst der Version `2.0`; an einem der Version `4.0` sind sie `ODR-E2001`, und Version `4.0` verhält sich wie vorher. **Schnitt** (Planner, 2026-12-01): (a) [`slice-metadata-xml-typen`](done/slice-metadata-xml-typen.md), ohne Welle, weil er auch Version `4.0` ändert; (b) [`slice-v2-datenbasis-ohne-bedingung`](open/slice-v2-datenbasis-ohne-bedingung.md) vor `slice-v2-expand-bausteine` und vor [`slice-v2-links`](open/slice-v2-links.md), §1 von [`slice-v2-expand`](open/slice-v2-expand.md) und `slice-v2-links` und der Closure-Trigger (§3) nennen beide Navigationen; (c) bleibt in [`slice-v2-datetimeoffset`](open/slice-v2-datetimeoffset.md), (e) in [`slice-v2-paging`](open/slice-v2-paging.md), die Marken setzt der Planner beim Start mit den Pfaden des Schlüssels; (d) [`slice-v2-query-plus`](done/slice-v2-query-plus.md).
- **Vorbedingung am Bestand:** `$metadata` als `application/atom+xml` ist entschieden (oben, (a)); bis zu seinem Slice lässt sich ein Dienst, der so liefert, nicht importieren, und diese Welle erreichte ihn nicht. Deshalb steht [`slice-metadata-xml-typen`](done/slice-metadata-xml-typen.md) im Trigger (§2); allein `slice-v2-filter-funktionen-modell` (ohne Wirkung am Binary) darf vor ihm starten.

- **Nachbar-Entscheidung, nicht Teil dieser Welle:** die Form des Fehlerobjekts eines V2-Service ist beantwortet (Nr. 43 der offenen Entscheidungen; User, 2026-12-01: nachliefern). Der Träger ist [slice-v2-fehlerobjekt](done/slice-v2-fehlerobjekt.md) in [welle-odata-v2](done/welle-odata-v2.md) und liegt damit vor dem Trigger dieser Welle.
- **Register-Sichtung (Eröffnung Schritt 2, 2026-12-02, `main` nach dem Merge von `slice-metadata-xml-typen`):** `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (9×) und `BEO-REPO/antwort-des-owners-auf-weniger-faelle-als-der-vertrag-traegt` (3×) sind verkörpert (`seit welle-odata-v2`: Schritt 6 von `plan-welle`, Absatz *Eine Frage an den Owner nennt jeden Fall*); sie wirken über die DoD der Slices, nicht als Risiko. Offen an der Schwelle: `BEO-REPO/schwerer-lauf-ohne-die-sperre` (3×) und `BEO-REPO/form-eines-behobenen-flackerns-steht-in-weiteren-tests` (3×), beide im Lese-Schritt von [welle-odata-v2](done/welle-odata-v2-results.md) ohne Ausgang gelassen; sie hängen an keiner Sub-Area dieser Welle, ihr Ausgang fällt im Lese-Schritt der nächsten Welle-Closure, kein eigener Slice durch diese Welle. Darunter, beim Start in §8 der Slices mit dem dann aktuellen Zähler: `BEO-REPO/dienst-erfuellt-den-port-ohne-bindung` (2×), `BEO-REPO/fehlertext-nennt-ort-und-wert-ohne-faenger` (2×), `BEO-REPO/regel-in-zwei-adaptern-ohne-sensor` (2×), `BEO-REPO/tabelle-nennt-test-der-nicht-existiert` (2×), `BEO-REPO/auswahl-statt-menge-der-konfiguration` (1×), `BEO-REPO/fehlerzweig-eines-konstruktors-im-root-ohne-lauf` (1×). Die Eröffnung legt keine Evidenz ab; kein Eintrag erreicht durch sie 3×.

## 6. Out-of-Scope für diese Welle

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Eröffnung Schritt 1 — Out-of-Scope gehört zur
Zielsetzung: Was nicht ausdrücklich ausgeschlossen ist, dehnt die Welle, bis
der Closure-Trigger unerreichbar wird.

- **Stand vor Lastenheft 1.1.0, durch den Owner am 2026-12-03 überholt:** der folgende Punkt (Funktionen von SAP) gilt seither nur noch für Benutzerstatus, `/oauth/token` und Delta-Verhalten um `lastModifiedDateTime`; `asOfDate`, `fromDate`, `toDate` und `paging=cursor` und `paging=snapshot` sind Zusage (`LH-FA-17` Zusagen d und e) und stehen in den Slices `slice-v2-paging` und `slice-v2-fremdoptionen` als *offen* (Planner schneidet neu). Die Funktionen von SAP, die die Welle bisher ausschloss, weil der Auftrag sie nicht nennt:
- **Funktionen von SAP:** die Wirkung von `asOfDate`, `fromDate`, `toDate` (Stichtag), `paging=cursor` und `paging=snapshot`, Benutzerstatus, `/oauth/token`, Delta-Verhalten um `lastModifiedDateTime`. Ausgeschlossen sind sie für diese Welle, weil der Auftrag sie nicht nennt, nicht durch das Lastenheft: `LH-FA-17` Out-of-Scope nennt allein die Zusicherung vollständiger Kompatibilität zu allen SAP-spezifischen Erweiterungen; eine einzelne Funktion kann als dokumentierter V2-Umfang geplant werden. Diese Welle weist die Optionen nur ab; eine Property namens `lastModifiedDateTime` ist eine gewöhnliche Property.
- **Schreibzugriff** (`POST`, `MERGE`, `PUT`, `PATCH`, `DELETE`, `/upsert`, `$links`): Teil von [welle-odata-v2-schreiben](welle-odata-v2-schreiben.md); in dieser Welle bleiben V2-Mutationen `ODR-E6006`.
- **P1 des Users, soweit nicht in §4:** `__deferred` (nicht erweiterte Navigationen erscheinen weiter nicht), Format Atom/XML.
- **P2 des Users:** `$batch` für V2 (offene Frage S7 von [welle-odata-v2-schreiben](welle-odata-v2-schreiben.md)).
- `$expand` über mehr als eine Ebene (`A/B`), Optionen innerhalb der Erweiterung, Blättern innerhalb einer eingebetteten Collection; `$value`, Navigation im Pfad, Funktionsimporte.
- Funktionen außerhalb der entschiedenen Menge, Rechenoperatoren, Funktionen in `$orderby`.
- Änderungen am Verhalten eines Dienstes der Version `4.0` (keine Funktionen, kein serverseitiges Blättern, keine Abweisung von Optionen ohne `$`) und am Modus `hybrid` für V2.

## 7. Closure-Notiz

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-traceability.md`
§Herkunfts-Anker für Steering-Loop-Regeln — dort die **Ruheort-Regel**: Die
beiden Zeiger unten sind so zu schreiben, wie sie vom Ruheort `done/` auflösen,
nicht vom Schreibort.

Ergebnis: `welle-odata-v2-iam-results.md` (Geschwister im Ruheort `done/`).
Zähler: das Beobachtungs-Register eine Ebene über dem Ruheort (das Verzeichnis observations/).
