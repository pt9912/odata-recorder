# Slice slice-v2-rundlauf: Rundlauf gegen einen Referenzdienst V2, Referenzdienst V2 als Test-Server und Kapitel zu V2 im Handbuch (Teil B der Schlussverdrahtung von OData V2)

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-odata-v2](../welle-odata-v2.md).

**Bezug:** `LH-FA-17`, `LH-FA-12`, `LH-FA-14`, [ADR-0001](../../adr/0001-implementierungssprache-go.md), [ADR-0011](../../adr/0011-versionierter-adapter-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-170` Nr. 2, 3, 4, 6 · `SPEC-171` Nr. 2, 4 · `SPEC-172` Nr. 3, 5, 6, 7 · `SPEC-173` Nr. 3, 7 · `SPEC-174` Nr. 1 bis 8 · `LH-RB-01.a` · `SPEC-175` Nr. 4 bis 7 · `SPEC-127` Nr. 2, 5, 8, 12, 14 · `SPEC-195` Nr. 2, 3, 7 · `SPEC-192` Nr. 3, 7 · `SPEC-198` Nr. 4 · `SPEC-168` Nr. 5 · `SPEC-125` Nr. 14 · `SPEC-118` Nr. 3, `SPEC-119`, `SPEC-045` und `SPEC-121` Nr. 13 (Typ eines Bodys, Ausgang der Aufnahme, Replay und Status der Session bei Atom, §6) · `SPEC-170` Nr. 7 · `SPEC-006` und `SPEC-136` Nr. 8 (Fehlerobjekt, §6 *Fehlerform*) · `SPEC-177` (Wortlaut der Zeile zu `ODR-E6006`, §6) · `SPEC-197` Nr. 3 · `SPEC-196` Nr. 1, 7 b, 8 (`ODR-E6001` an einem V2-Dienst, §6) · `SPEC-200` Nr. 1, 6 a, 6 d, 7 b (das Kapitel zu V2 und sein Beispiel mit Umgebung; Zeile *Stand* mit der Zahl der Beispiele) · `SPEC-128` Nr. 3 m (das Handbuch zählt nicht) · `LH-FA-17.a` (versionierter Adapter, keine Vermischung von V2 und V4) · `LH-FA-12.a` (Betriebsarten) · `ARC-005`, `ARC-012` · `architecture.md` §2.5 (Modus-Routing), §7 (Erweiterungspunkt OData V2).
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie
(Baseline-Regelwerk `grundlagen-referenz-richtung.md`
§Referenz-Richtung (SDP), `grundlagen-source-precedence.md` §ID-Schema als Klammer).

**Verantwortlich:** pt9912 (Zweig slice-v2-rundlauf)

**Autor:** pt9912 (Planner; Plan aus dem Abschnitt *Zuschnitt Teil B* von [slice-v2-bootstrap](../done/slice-v2-bootstrap.md) angelegt, Vertrag und Zuschnitt vom Architect am 2026-11-22). **Datum:** 2026-11-22.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Zuschnitt (Architect, 2026-11-22, vor dem Code, `AGENTS.md` §3.14):** Die Tabelle *Zusage · Fänger* des ganzen Gegenstands ergab *S* = 4125 (Teil A 2120, Teil B 2005, beide aus der Tabelle nach `SPEC-128` Nr. 1 gerechnet); *S* ≥ 2223 ist die Schnittfrage, und die zwei Teile teilen keinen Code: Teil A ([slice-v2-bootstrap](../done/slice-v2-bootstrap.md)) ist Produktcode im Composition Root mit Tests am Root, **dieser Slice ist Teil B**: ein Test mit Prozessen, ein Referenzdienst als Test-Server und das Kapitel zu V2; er ändert keine Zeile Produktcode. Er startet, wenn Teil A in `done/` liegt (§4).

**Ziel:** Der Rundlauf der Welle (Closure-Trigger von [welle-odata-v2](../welle-odata-v2.md)): ein Test zeichnet einen Referenzdienst V2 auf, importiert die Session, legt einen Workspace an und beantwortet im Modus `mock` die Metadaten und eine Standardabfrage nach dem dokumentierten V2-Umfang; ein leeres Ergebnis bleibt im V2-Format, eine nicht unterstützte Eigenschaft ergibt einen expliziten Kompatibilitätsfehler (`ODR-E6006`; was der Mock erst gegen das Modell entscheidet, `ODR-E6001`, `SPEC-174` Nr. 8), ein V4-Dienst verhält sich wie vorher, und das Handbuch führt V2 als Kapitel. Die Zusagen stehen als Zeilen B01 bis B20 in §3; der Vertrag steht in `SPEC-170` bis `SPEC-175` (vom Architect, auf `main`).

**Übernimmt (Rundlauf, Referenzdienst und Kapitel):** der Rundlauf Aufzeichnen, Importieren, Workspace, Abfragen im Modus `mock` gegen einen Referenzdienst V2, der Referenzdienst V2 als Test-Server (Auftrag 6 des Architect an [slice-v2-bootstrap](../done/slice-v2-bootstrap.md), dort entschieden) und das Kapitel zu V2 im Handbuch. Der Gegenstand stand im ungeschnittenen Plan von [slice-v2-bootstrap](../done/slice-v2-bootstrap.md); der Architect hat ihn dort vor dem Code als Teil B abgetrennt (Geber: `slice-v2-bootstrap`, Teil A).

**Übernimmt (Sendungen, `AGENTS.md` §3.13; Eintrag des Planners vom 2026-11-22 beim Anlegen, die Umadressierung von Teil A auf diesen Teil):** die Pläne in `done/` nennen als Nehmer `slice-v2-bootstrap`; sie sind Zeitdokumente und bleiben stehen. Was zum Rundlauf, zum Referenzdienst oder zum Kapitel gehört, geht an diesen Slice, Verdrahtung, Konfiguration, Anlage und Kataloge bleiben bei Teil A (dessen §1). Dieser Plan ist der Nehmer; sein §1 *Ausdrücklich NICHT* und seine DoD sind vorher geschrieben und gelesen, kein Ausschluss trifft eine Sendung.

1. **Geber [slice-v2-query](../done/slice-v2-query.md) und [slice-v2-query-filter](../done/slice-v2-query-filter.md):** der Rundlauf-Fänger „Versions-Kopfzeilen ändern nichts“ (`SPEC-174` Nr. 6, `SPEC-173` Nr. 7; B12; im Plan des Gebers Zeile 22 und Sendung (c)); der Test über beide Seiten, Parser plus Interpreter (B06, B14); die Kopie der Grammatik gegen V4, gefangen von B06 und B14 gegen Literale in der Form von `SPEC-173` Nr. 3 (im Plan von `slice-v2-query-filter` §6 *Die Kopie der Grammatik … laufen auseinander*). Der Handbuch-Eintrag von `ODR-E6006` ist nicht hier: er steht in Teil A (A22).
2. **Geber [slice-v2-payload-lesen](../done/slice-v2-payload-lesen.md) (Sendung S1):** das Schlüsselliteral des V2-Payload-Lesers (`SPEC-172` Nr. 5) gleicht dem Literal, das der V2-URL-Leser (`SPEC-173` Nr. 3) für denselben Schlüssel bildet, Schleife über die sieben Typen (B14).
3. **Geber [slice-v2-payload-schreiben](../done/slice-v2-payload-schreiben.md) und [slice-v2-import-codecs](../done/slice-v2-import-codecs.md), dazu `slice-mock-zuordnung`:** der Darstellungskopf der Antwort des Mock und die Wirkung von `NurLesend` sind am Binary belegt (B04, B09). Der Mock liest beides seit `slice-mock-zuordnung` und `slice-mock-schreiben` (`SPEC-195` Nr. 7, `SPEC-192` Nr. 3, `SPEC-198` Nr. 8); Teil A ändert den Mock nicht und prüft, dass der Satz je Dienst `NurLesend` trägt (A16). Der Architect nennt im Zuschnitt `slice-v2-payload-schreiben` und `slice-mock-zuordnung` als Geber; `slice-v2-import-codecs` führt denselben Fänger der Wirkung als akzeptiertes Negativ „liegt dort“ (sein §3, *Akzeptiertes Negativ*, Nehmer dort `slice-v2-bootstrap`) und ist vom Planner als Geber ergänzt.
4. **Geber [slice-v2-payload-lesen](../done/slice-v2-payload-lesen.md), [slice-v2-metadaten](../done/slice-v2-metadaten.md), [slice-v2-query](../done/slice-v2-query.md) und [slice-v2-payload-schreiben](../done/slice-v2-payload-schreiben.md):** das Kapitel zu V2 im Handbuch mit Aufgabe, Voraussetzung, Konfiguration (`SERVICE_ODATA_VERSION`, `odata_version`), Umfang (Tabelle der Bereiche und ihrer Folge `ODR-E6006`), Betriebsarten (`hybrid` startet nicht), Aufzeichnen mit JSON, Antwortformat und Kennzeichen, `Edm.DateTime` als UTC, `Accept` und die Versions-Kopfzeilen ohne Wirkung, Funktionsimport wie ein unbekanntes Set, Fehlerantworten; ohne Kennung der Planung (`SPEC-200` Nr. 1); die Aussagen belegt der Rundlauf (B20). Die Zeilen von `SERVICE_ODATA_VERSION` und `ODR-E6006` in den Tabellen trägt Teil A (A22). **Aussagen zum Aufzeichnen und zu Fehlern** (Architect, 2026-12-01, `SPEC-170` Nr. 6, `SPEC-006` *Stand*): (a) Fordere beim Aufzeichnen JSON an, mit dem Header `Accept: application/json` oder mit `$format=json`. (b) Eine Antwort im Format Atom (`application/atom+xml`) erhält der Client unverändert, der Dienst speichert ihren Body aber nicht: auf der Fehlerausgabe steht eine Meldung mit `ODR-E2401`, die Session endet mit `incomplete`, beim Abspielen ist die Antwort `ODR-E5008`, und der Import überspringt den Austausch mit dem Grund `capture` (B01, B02, B16). (c) Eine Fehlerantwort trägt auch bei einem Service der Version `2.0` das Objekt mit `code`, `message` und `target`, nicht die Fehlerform von OData V2, und kein `DataServiceVersion` (B08, B11).
5. **Das gebundene Beispiel zu V2 im Handbuch** (Geber [slice-v2-bootstrap](../done/slice-v2-bootstrap.md), Teil A, im Zuschnitt des Architect; bedingt an [slice-handbuch-mock](../done/slice-handbuch-mock.md) in `done/`). **Entschieden beim Start** (Planner, 2026-12-01): die Bedingung ist erfüllt, die Umgebung im Beispiel-Format ist in `main` (`SPEC-200` Nr. 6 a, 7 b), **dieser Slice trägt das Beispiel.** Es braucht allein das Format auf `main` und nichts aus `slice-handbuch-telemetrie` (kein Abschnitt `--- Ablauf`, kein Signal, keine Anfrage, keine Maske): der Start endet an der Prüfung der Konfiguration, bevor ein Listener offen ist, und die Zeile trägt keine Zeit. Wortlaut (aus `src/bootstrap/konfig_version.go` und `konfig_version_test.go`; am gebauten Binary prüft ihn `make handbuch-check`): Kopfzeile `$ docker run --rm -e MODE=hybrid -e SERVICE_ODATA_VERSION=2.0 odata-recorder:build /out/odata-recorder start`, Standardausgabe leer, Fehlerausgabe genau die Zeile `ODR-E2001 MODE: Modus hybrid für Version 2.0 nicht unterstützt`, Ausgangswert 1. Die Zeile trägt ein Zeichen jenseits von ASCII (`AGENTS.md` §3.18).

**Mock-Ergänzungen:** entfallen, schon geliefert (§1 von Teil A, Beleg dort); der Rundlauf belegt ihre Wirkung am Binary (B04, B09).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Konfiguration (`SERVICE_ODATA_VERSION`, `odata_version`), Anlage des Service mit der Version, Wahl des Satzes im Root, die Zeilen der Kataloge — [slice-v2-bootstrap](../done/slice-v2-bootstrap.md) (Teil A), den dieser Slice in `done/` voraussetzt. Dieser Slice ändert keine Zeile Produktcode (`produktcode: 0` im Block); findet der Rundlauf einen Fehler im Produktcode, behebt ihn dieser Slice nicht (§6, Rückgabe).
- Metadaten-Leser, Payload-Codec, URL-Parser samt Leser von `$filter`, Schreiber und Mock-Kern — `slice-v2-metadaten`, `slice-v2-payload-lesen`, `slice-v2-payload-schreiben`, `slice-v2-query`, `slice-v2-query-filter` und `welle-mock` (alle in `done/`); der Rundlauf prüft sie am Binary und ändert keinen.
- Aufzeichnen im Modus `record` als Änderung: die Aufzeichnung ist von der Version unabhängig (`welle-odata-v2` §1); B01 belegt das, kein Teil des Record-Pfads ändert sich.
- V2-Mutationen und der Modus `hybrid` für einen V2-Dienst — `welle-odata-v2` §6 bzw. `welle-hybrid`; die Mutationen sind außerhalb des Umfangs und ergeben `ODR-E6006` mit der Ursache `methode` (B09), `hybrid` mit `2.0` verhindert den Start (A07, Teil A; das gebundene Beispiel dazu ist Sendung 5).
- Änderungen am V4-Pfad (Mock, Replay, Record) über die Ports hinaus, hinter denen der Adapter steht — `welle-odata-v2` §6; B11 und B17 belegen, dass er sich nicht ändert.
- Der Nachzug der schmaleren Fänger der V2-Slices — [slice-v2-faenger](../done/slice-v2-faenger.md) nimmt ihn an (§1 dort); der Rundlauf prüft die Klassen am Binary (B06, B14), er schließt die Prüfgrenzen der Fänger der Leser nicht.
- Eine Änderung am Beispiel-Format oder am Lauf von `SPEC-200` (Ablauf, Signal, Anfragen, Maske) — `slice-handbuch-telemetrie` und [slice-handbuch-telemetrie-anfragen](../open/slice-handbuch-telemetrie-anfragen.md); die Umgebung ist mit [slice-handbuch-mock](../done/slice-handbuch-mock.md) geliefert. Dieser Slice sollte allein die Zahl der Beispiele in der Zeile *Stand* ändern (nicht ausgeführt, §6) und berührt die Gate-Kette nicht (§3).
- Vollständige Kompatibilität zu herstellerspezifischen (SAP-)Erweiterungen — Out-of-Scope von `LH-FA-17`.
- Die Fehlerform von OData V2 in den Antworten — [slice-v2-fehlerobjekt](../in-progress/slice-v2-fehlerobjekt.md) (Antwort des Users zu Nr. 43 der [offenen Entscheidungen](../offene-entscheidungen.md): nachliefern); der Slice belegt und beschreibt, was das Binary liefert (§6, *Fehlerform*).
- Atom aufzeichnen oder lesen — außerhalb des Umfangs (`SPEC-170` Nr. 6, *Atom*; `LH-FA-14`: kein Redaktor liest Atom).
- Die Literalform mit Präfix in `__metadata.uri` (`SPEC-172` Nr. 6 h, *Stand*) — Produktfehler, eigener Fix-Slice [slice-v2-adresse-schluessel](../done/slice-v2-adresse-schluessel.md) (§6).
- Der Kompatibilitätsfehler am Funktionsimport eines V2-Service (`SPEC-174` Nr. 7, *Stand*) — eigener Slice [slice-v2-funktionsimport](../in-progress/slice-v2-funktionsimport.md) (§6).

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

- [x] Der Rundlauf in `make test` (`LH-FA-17`): der Referenzdienst V2 (13 Austausche E1 bis E13) und die Tests B01 bis B19 aus §3, je Zeile ein Fänger mit einer roten Mutation, die der Implementer selbst gesehen hat; B17 ist die Suite des Bestands ohne Änderung (die Tests von `welle-mock` laufen unverändert grün). Der Bericht nennt je Zusage Zusage · Mutation · roter Test und die Laufzeit des Rundlaufs gemessen, mit der Last des Hosts vor und nach jedem Lauf (`AGENTS.md` §3.10, Risiko *Laufzeit* in §6). Der Implementer trägt die Tabelle der Mutationen und die Raten (B18) mit Zahl der Prozesse und Messendem in einen Absatz von §3 ein.
- [x] Das Kapitel zu V2 im Handbuch (B20, Sendungen 4 und 5): Ist-Zustand, ohne Kennung der Planung (`SPEC-200` Nr. 1), die Aussagen belegt der Rundlauf, außer den in §3 benannten Negativen; das gebundene Beispiel zu `hybrid` mit `2.0` als Datei (Sendung 5); `make handbuch-check` und `make katalog-check` grün.
- [x] Die Sendungen 1 bis 3 sind getragen: der Fänger der Versions-Kopfzeilen (B12), der Test über beide Seiten und die Kopie der Grammatik (B06, B14), das Schlüsselliteral-Paar (B14), Darstellungskopf und `NurLesend` am Binary (B04, B09); jede mit der Kennung des Gebers im Bericht.
- [x] `make gates` grün: Lauf des Verifiers auf `c745de5d`, die Stufen `test`, `race`, `handbuch` und `katalog` frisch mit `--no-cache-filter` (`2026-12-01-slice-v2-rundlauf-verifikation`); der mit `main` vereinigte Stand wird im Integrationsschritt gefahren (§7).
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Doku-Update, falls ein öffentlicher Vertrag berührt ist: Spezifikation (Berichtigungen des Architect, §6) und Handbuch; die Zeile *Stand* von `SPEC-200` zieht der Integrationsschritt nach (§6).
- [x] Handbuch-Kapitel im selben Slice nachgezogen: hier der zweite Liefer-Punkt (das Kapitel zu V2 ist der Gegenstand dieses Teils; die Zeilen der Tabellen trägt Teil A); das Kataloge-Gate ist grün.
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
| `tests/integration/v2_referenzdienst_test.go` | neu | der Referenzdienst V2: ein `httptest`-Server mit festen Bytes für die 13 Austausche E1 bis E13, ohne Import der Pakete `csdlv2`, `jsoncodecv2`, `urlparserv2`; Port-Fake im Sinne von `SPEC-128` (B19) |
| `tests/integration/v2_rundlauf_test.go` | neu | Aufzeichnen, Import, Coverage, Antworten und Abfragen im Modus `mock`, Kompatibilitätsfehler, Methoden, Kopfzeilen, `Accept`, Schlüsselliteral, Dokument anderer Version, Replay (B01 bis B09, B12 bis B16) |
| `tests/integration/v2_mehrere_test.go` | neu | ein Prozess mit einem V4- und einem V2-Dienst: Vergleich mit den Einzelläufen (B11) und gleichzeitige Anfragen (B18) |
| `src/bootstrap/v2_ursache_test.go` | neu | Ursache und Ort des Fehlers und Rangfolge der Paare am Port des Mock im Root: der Haken `NeuerMock` umhüllt `mock.New` (B10); der Wächter um den Port ist der zweite Fake dieses Slice |
| `docs/user/benutzerhandbuch.md`, `docs/user/beispiele/` | update, neu | das Kapitel zu V2 (B20) mit der Beispiel-Datei zu `hybrid` mit `2.0` (Sendung 5); Platz des Kapitels zwischen *Modus hybrid* und *Admin-Schnittstelle*, getrennt von der Einfügestelle von `slice-handbuch-telemetrie`; das Handbuch zählt nicht in die Größenmarke (`SPEC-128` Nr. 3 m) |
| `harness/vertraege/SPEC-200-handbuch.md` | update, allein Zeile *Stand*; **nicht ausgeführt** (§6, *Zeile Stand von `SPEC-200`*) | die Zahl der Beispiel-Dateien (beim Anlegen sieben, mit dem aufgenommenen `main` und diesem Slice elf; §6, *Zeile Stand von `SPEC-200`*); keine Änderung an einer Zusage |
| `src/` außer `src/bootstrap/v2_ursache_test.go`, `Makefile`, `Dockerfile`, `harness/README.md`, `harness/mk/`, `tools/` | keine Änderung | kein Produktcode (`produktcode: 0`); die Gate-Kette (Nr. 7 der Übergangsregeln) berührt der Slice nicht: kein Pfad von `Makefile`, `harness/mk/`, `Dockerfile`, `harness/README.md`, `tools/gegenproben/` |

Die Zuordnung der Zeilen zu den Dateien ist der Vorschlag des Planners nach den vier Pfaden des Blocks (§4); B17 ist die Suite des Bestands ohne Änderung, B19 prüft die Testdateien von Teil B und liegt bei dem Referenzdienst, B20 ist das Handbuch. Eine weitere neue Datei nennt der Implementer dem Planner vor dem Anlegen (§6, Ausgang *offen*), damit der Block sie führt.

Die Tabelle *Zusage · Fänger* (`AGENTS.md` §3.15) und das Raster *Operation × Argumentart* in §6 (`AGENTS.md` §3.16) stehen mit dem Vertrag in der Spezifikation (`SPEC-170` bis `SPEC-175`) **vor** dem Übergang `next` → `in-progress` und vor dem ersten Code-Commit (`AGENTS.md` §3.12); die Randformen sind vom Architect entschieden (Zuschnitt vom 2026-11-22), nicht vom Implementer. Die Zeilen B01 bis B20 und die Mengen sind die des Architect im Wortlaut; Teil A trägt A01 bis A22 ([slice-v2-bootstrap](../done/slice-v2-bootstrap.md)).

**Der Referenzdienst V2** (Test-Server, Auftrag 6 des Architect an Teil A; Port-Fake im Sinne von `SPEC-128`; eine Datei `tests/integration/v2_referenzdienst_test.go`). Er ist ein `httptest`-Server mit festen Bytes und **importiert keines der Pakete `csdlv2`, `jsoncodecv2`, `urlparserv2`**: das Orakel ist nicht der Code (B19; `AGENTS.md` §3.15 „Eine Fixture gleicht nie dem Wert der Mutation“). Der Dienst liegt unter `/odata`; er zählt Verbindungen und Requests wie der Referenzdienst von V4 und liefert JSON nur, wenn `Accept` `application/json` nennt oder `$format=json` in der Query steht, sonst Atom.

| Nr. | Anfrage an den Referenzdienst (Aufnahme-Folge) | Antwort | Ausgang beim Import (`SPEC-127` Nr. 8) |
|---|---|---|---|
| E1 | `GET /odata/$metadata` | EDMX 1.0 (CSDL 2008/09), `Content-Type: application/xml;charset=utf-8`: Entity-Typ `Product` mit `Id` (Int32, Schlüssel), `Name` (String, nullbar), `Active` (Boolean), `Qty` (Int64), `Price` (Decimal), `Created` (DateTime), `Ref` (Guid), `Stock` (Int32, nullbar; für B05, weil der Schlüssel `Id` nie `null` ist) und `Weight` (**`Edm.Double`**, nicht unterstützt), Sets `Products` und `Archive` (beide `Product`), dazu sieben Typen `KString`, `KBoolean`, `KInt32`, `KInt64`, `KDecimal`, `KGuid`, `KDateTime` mit je einem Schlüssel des Typs im Namen und `Name`, je ein Set gleichen Namens | gelesen (Metadaten) |
| E2 | `GET /odata/Products`, `Accept: application/json` | `{"d":{"results":[<drei Entities mit __metadata, alle Properties inklusive Weight>]}}`, `application/json;charset=utf-8`, `DataServiceVersion: 2.0` | gelesen (Collection) |
| E3 | `GET /odata/Products(1)`, `Accept: application/json` | `{"d":{…}}` | gelesen (Entity) |
| E4 | `GET /odata/Products` ohne `Accept` | Atom-Feed, `application/atom+xml;charset=utf-8` | übersprungen: `capture` (der Body ist nicht gespeichert, `SPEC-170` Nr. 6) |
| E5 | `GET /odata/Products?$inlinecount=allpages`, `Accept: application/json` | `{"d":{"__count":"3","results":[…]}}` | übersprungen: `query` |
| E6 | `GET /odata/Archive`, `Accept: application/json` | `{"d":{"results":[]}}` | gelesen (Collection, leer) |
| E7 bis E13 | je `GET /odata/K<Typ>(<Literal der URL>)`, `Accept: application/json` | `{"d":{…}}` mit dem Schlüssel des Typs | gelesen (Entity) ×7 |

Zählprüfung gegen die Quelle: 13 Austausche; gelesen 11 (Metadaten 1, Collection 2, Entity 8), übersprungen 2 (`capture` 1, `query` 1), Summe 13 (`SPEC-127` Nr. 14). Die drei Entities von `Products` tragen die sieben Typen in der Schreibweise von V2 (`Edm.Int64` und `Edm.Decimal` als Zeichenkette, `Edm.DateTime` als `\/Date(<ms>)\/`, eine nullbare Property mit `null` in einer Entity); die URL-Literale der Schlüssel (E7 bis E13) sind je Typ mindestens eines der Formen aus `SPEC-173` Nr. 3 (Menge 11 Formen: String `'a''b'`, Boolean `true`, Int32 `1`, Int64 `7` und `7L`, Decimal `1.5` und `1.5M`, Guid `guid'<36 Zeichen>'`, DateTime `datetime'2020-01-02T03:04:05'`, dazu `l`- und `m`-Suffix klein: `7l`, `1.5m`; Zählprüfung 11).

**Tabelle *Zusage · Fänger*** (`AGENTS.md` §3.15, Teil B). Mengen als Generatoren aus dem Wortlaut der Zusage, nie eine Liste der Fälle, die einfielen; **Ursachen** = {`format`, `methode`, `pfad`, `option`, `filter`, `literal_typ`} (6, `SPEC-174` Nr. 2); **Antwortarten** = {`$metadata`, Collection, Entity, Anzahl (`/$count`), Fehler `ODR-E6006`} (5). Vergleiche der Header (B11, B12, B13, B16, B18) lassen `Date` und `X-Correlation-Id` aus: beide setzt der Prozess je Antwort. Eine Fehlerantwort ist in jeder Version das Objekt von `SPEC-136` Nr. 8 ohne Versionskennzeichen (§6, *Fehlerform*).

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| B01 | Aufzeichnen gegen den Referenzdienst V2 hängt jeden der 13 Austausche an, und der Client erhält jede Antwort byte-gleich. Bei 12 gleicht der Antwort-Blob der Konstante der Fixture (die Anfragen haben keinen Body); E4 (Atom) ist `capture_status=failed` ohne Antwort-Blob (`SPEC-170` Nr. 6, `SPEC-118` Nr. 3) | `TestV2Aufzeichnung`: Schleife über E1 bis E13, Zählprüfung 13, 12 und 1; Bytes aus den Konstanten | Root lässt den V2-Dienst aus `record.Dienste` (13 rot); Aufnahme verwirft Antworten mit `application/json;charset=utf-8` (11 rot: E2, E3, E5, E6, E7 bis E13); der Redaktor reicht Atom byte-gleich durch (E4 rot) | andere |
| B02 | Beenden: die Session ist `incomplete` (E4, `SPEC-121` Nr. 13). Import: `Neu`; der Report zählt 11 gelesen (Metadaten 1, Collection 2, Entity 8) und 2 übersprungen (`capture` 1, `query` 1), Summe 13 (`SPEC-127` Nr. 8 und 14, `SPEC-175` Nr. 4 b und c) | `TestV2Import`: Status der Session und Zahlen aus der Fixture (Zählprüfung 13, 11, 2) | Import mit dem Satz `4.0` (`ODR-E6004`, alle rot); der Import prüft `capture_status` nicht (E4 zählt unter `body`); `$inlinecount` gelesen | andere |
| B03 | Coverage nach dem Import: `Products` ist `complete` (ungefilterte Abfrage ohne Folgelink), `Archive` ist `complete` (leere Kette), jeder der sieben Sätze `K<Typ>` ist `partial` (nur Einzelabfrage), je Set aus `SPEC-127` Nr. 12 abgeleitet und gegen den Report gelesen, nicht gegen den Code | `TestV2Coverage`: Schleife über 9 Sets, Zählprüfung 9 | der V2-Leser meldet für jede Seite einen Folgelink (`Products` und `Archive` `partial`; die Fixture trägt kein `__next`); Status für ein leeres Set `partial` | andere |
| B04 | Der Mock beantwortet im Modus `mock` nach Workspace `$metadata`, Collection, Entity und Anzahl mit Body, `Content-Type` und Kennzeichen der Version; Body, Typ und Kopfzeile gleichen den Konstanten (`SPEC-172` Nr. 6, `SPEC-198` Nr. 4, `SPEC-175` Nr. 7): `application/json;charset=utf-8` mit `DataServiceVersion: 2.0`, bei der Anzahl `text/plain;charset=utf-8` mit denselben Ziffern, bei `$metadata` das aufgezeichnete Dokument mit `Content-Type: application/xml` ohne `charset` (`SPEC-198` Nr. 4) und `DataServiceVersion: 2.0`. Menge 12 Zellen: 4 Arten × {Body, `Content-Type`, Kennzeichen} | `TestV2Antwortarten`: Tabelle 4 × 3, Zählprüfung 4 und 3; Orakel Konstanten | Kennzeichen `OData-Version: 4.0` (4 rot); Typ `application/json;odata.metadata=minimal` (3 rot); Body in der Form von V4 (3 rot) | andere |
| B05 | Die sieben Typen stehen in Collection und Entity in der Schreibweise von V2; die nicht unterstützte Eigenschaft `Weight` erscheint nie (`SPEC-170` Nr. 4, `SPEC-172` Nr. 3 und 6 f). Menge 14: 7 Typen × {Wert, `null` bei nullbarer Property}, dazu `Weight` in beiden Antwortarten | `TestV2Typen`: Schleife über 7 und 2, Zählprüfung 14; Orakel Konstanten | `Edm.Int64` als Zahl (2 rot); `Edm.DateTime` ohne Hülle `Date` (2 rot); `Weight` geschrieben (2 rot) | andere |
| B06 | Standardabfrage nach dem Umfang: `$filter`, `$orderby`, `$top`, `$skip`, `$select`, `$inlinecount` (`allpages` mit `__count` als Zeichenkette, `none`) ergeben die erwartete Menge in der erwarteten Reihenfolge; `$filter` mit `eq`, `ne`, `gt`, `ge`, `lt`, `le`, `and`, `or`, `not`, Klammern (`SPEC-170` Nr. 2). Menge 16 Anfragen: 6 Optionen und 10 Filterformen | `TestV2Abfragen`: Schleife, Zählprüfung 6 und 10; Orakel aus der Fixture | `$skip` ignoriert (1 rot); `__count` als Zahl (1 rot); `lt` und `le` vertauscht (2 rot); `not` ohne Wirkung (1 rot) | andere |
| B07 | Ein leeres Ergebnis bleibt im V2-Format: `{"d":{"results":[]}}`, mit `$inlinecount=allpages` `{"d":{"__count":"<n>","results":[]}}` mit der Gesamtzahl ohne `$top` und `$skip`, nie `null`, nie ein fehlendes `results` (`SPEC-172` Nr. 6 c und l). Menge 8: Wege {Filter ohne Treffer (n = 0), `$skip` über das Ende (n = 3), `$top=0` (n = 3), leeres Set `Archive` (n = 0)} × {ohne, mit `$inlinecount`} | `TestV2Leer`: Schleife, Zählprüfung 4 und 2 | `results` fehlt (8 rot); `__count` zählt die Entities der Seite (2 rot: `$skip`, `$top=0`); `null` statt `[]` (8 rot) | andere |
| B08 | Eine Anfrage außerhalb des Umfangs ist `501` mit `ODR-E6006`, ohne einen Wert der Anfrage im Body, mit `X-Correlation-Id`; der Zustand des Workspace (Entities, Revisionen, Coverage) bleibt (`SPEC-174` Nr. 1 und 2, `SPEC-170` Nr. 3). Menge 12: 6 Ursachen × 2 Repräsentanten (`$format=atom`, `$format=xml`; `POST`, `MERGE`; `/` und `/Products(1)/Category`; `$expand=Category`, `$skiptoken=x`; `substringof('a',Name)`, `Price add 1 gt 2`; `Price gt 1.5f`, `Id eq X'AA'`) | `TestV2Kompat`: Schleife, Zählprüfung 6 und 2; Status, Code, Body (das Objekt `error` mit den Zeichenketten `code`, `message`, `target`, `SPEC-136` Nr. 8), kein `DataServiceVersion`, Zustand vor und nach | V2-Dienst mit dem Satz `4.0` (`ODR-E6001`/`ODR-E6005`, alle rot); Antwort `404` statt `501` (12 rot); Zustand durch `POST` geändert (2 rot) | andere |
| B09 | Jede Methode außer `GET` und `HEAD` ist an einem V2-Dienst `ODR-E6006` mit der Ursache `methode`, der Body wird nicht gelesen, nichts wird geschrieben; `HEAD` ist `GET` ohne Body (`SPEC-174` Nr. 3, `SPEC-195` Nr. 7, `SPEC-192` Nr. 3). Menge 24: {`POST`, `PUT`, `PATCH`, `MERGE`, `DELETE`, `OPTIONS`} × {Collection, Entity, `/$count`, `$metadata`}; dazu `HEAD` an den vier | `TestV2Methoden`: Schleife, Zählprüfung 6, 4 und 4; Status, Code, Zustand | `NurLesend` falsch im Satz (`ODR-E6002` oder eine Ausführung, 24 rot); `HEAD` mit Body (4 rot) | andere |
| B10 | Ursache und Ort des Fehlers je Fall und die Rangfolge der Paare am Port des Mock im Root: `errors.As` auf `*model.KompatFehler`; Menge 12 Fälle aus B08 und 4 Paare: `ODR-E5003` vor Kompatibilitätsfehler, `ODR-E6005` vor Kompatibilitätsfehler, Kompatibilitätsfehler des URL-Lesers vor `methode`, `methode` vor `ODR-E7001` (`SPEC-174` Nr. 4, `SPEC-195` Nr. 3) | `TestV2Ursache` in `src/bootstrap`: der Haken `NeuerMock` umhüllt `mock.New`, hält jeden Fehler fest (Port-Fake, zählt jeden Aufruf), Schleife, Zählprüfung 12 und 4 | `option` und `filter` vertauscht (4 rot); `methode` hinter dem Lesen des Workspace (1 Paar rot); `ODR-E6005` hinter `ODR-E6006` (1 Paar rot) | andere |
| B11 | Der V4-Pfad ist byte-gleich: ein V4-Dienst neben einem V2-Dienst im selben Prozess antwortet wie ein V4-Dienst allein, ein V2-Dienst wie ein V2-Dienst allein; die fünf erfolgreichen Antwortarten tragen die Kopfzeile ihrer Version (`OData-Version: 4.0` bzw. `DataServiceVersion: 2.0`), der Fehler trägt in beiden keine; mit `ETAG_ENABLED=true` trägt die V4-Entity einen `ETag`, die V2-Entity keinen; kein Service beeinflusst den anderen (`SPEC-175` Nr. 6, `SPEC-280` Nr. 2, `LH-FA-17.a`). Menge 12: 6 Antwortarten (`$metadata`, Collection, Entity, Anzahl, `$filter`, Fehler `ODR-E6008`) × 2 Dienste | `TestV2NebenV4`: ein Prozess mit `SERVICES_FILE` und zwei Upstreams, Import beider, zwei Vergleichsläufe mit je einem Dienst; Zählprüfung 6 und 2 | ein Satz für beide Dienste, der letzte gewinnt (12 rot); `ETAG_ENABLED` für den V2-Dienst wirksam (1 rot); Metadaten-Cache je Prozess | andere |
| B12 | Die Versions-Kopfzeilen der Anfrage ändern nichts: dieselbe Antwort (Status, Header außer `X-Correlation-Id`, Body) mit und ohne Kopfzeile (`SPEC-174` Nr. 6, `SPEC-173` Nr. 7). Menge 85: {`DataServiceVersion`, `MaxDataServiceVersion`, `MinDataServiceVersion`, `OData-Version`} × {`2.0`, `4.0`, `1.0`, `3.0`} und alle vier zugleich (17 Formen) × 5 Antwortarten | `TestV2Kopfzeilen`: Schleife, Zählprüfung 4, 4, 17 und 5 | `MaxDataServiceVersion: 1.0` ändert im Mock die Form (die 4 erfolgreichen Antwortarten rot); die Antwort trägt die Version der Anfrage (4 rot, der Fehler trägt keine); je Name eine Mutation | andere |
| B13 | `Accept` ändert nichts: auch `application/atom+xml` ergibt JSON (`SPEC-174` Nr. 5). Menge 15: {fehlt, `application/json`, `application/atom+xml`, `application/xml`, `*/*`} × {Collection, Entity, Anzahl} | `TestV2Accept`: Schleife, Zählprüfung 5 und 3 | Atom bei `Accept: application/atom+xml` (3 rot) | andere |
| B14 | Das Schlüsselliteral des V2-Payload-Lesers gleicht dem des V2-URL-Lesers: der Mock findet jede importierte Entity über `GET /<Set>(<Literal>)` für jeden der sieben Typen (`SPEC-172` Nr. 5, `SPEC-173` Nr. 3). Menge 11 Formen der Literale über 7 Typen | `TestV2SchluesselLiteral`: Schleife über die 11 Formen, Zählprüfung 7 und 11; Status 200 und die Entity | Leser schreibt die Guid in Großbuchstaben (`422` `ODR-E6003`, weil der Satz `partial` ist, `SPEC-197` Nr. 3; die Form `guid'…'` rot); Zeitpunkt ohne Normalisierung auf UTC (die Form `datetime'…'` rot); Suffix `L` nicht gelesen (`7L` rot) | andere |
| B15 | Ein Dokument anderer Version als der deklarierten ist `ODR-E6004`, nichts ist geschrieben: ein V2-Dokument unter einem Service `4.0` und ein V4-Dokument unter einem Service `2.0` (`SPEC-175` Nr. 4 d, `SPEC-171` Nr. 2). Menge 2 Richtungen | `TestV2Kreuzdokument`: Schleife über 2; Zustand vor und nach (kein Import, keine Baseline, `metadata_blob` leer) | Prüfung der Version am Leser entfernt (2 rot); der Importer nimmt den Satz eines anderen Dienstes | andere |
| B16 | Replay: ein V2-Service im Modus `replay` beantwortet die 12 vollständig aufgezeichneten Austausche mit Status und Body byte-gleich; die Anfrage von E4 (Atom) ist `422` `ODR-E5008` (`SPEC-170` Nr. 6, `SPEC-175` Nr. 5, `SPEC-045`; Strategie `sequential`). Menge 13 | `TestV2Replay`: Schleife über E1 bis E13, Zählprüfung 13, 12 und 1 | Root verdrahtet `replay` für `2.0` nicht (13 rot); der Redaktor reicht Atom byte-gleich durch (E4 rot) | andere |
| B17 | Eine Antwort des Mock für einen Dienst `4.0` bleibt, wie sie war: die Tests von `welle-mock` laufen unverändert grün (`LH-FA-17.a`, Risiko des Plans) | die Suite des Bestands ohne Änderung, `make test` | Satz `2.0` für einen V4-Dienst (die Suite rot) | andere |
| B18 | Gleichzeitige Anfragen an einen V2- und einen V4-Dienst desselben Prozesses beeinflussen sich nicht: jede Antwort gleicht der Einzelantwort, kein Datenrennen (`SPEC-175` Nr. 6; die Implementierungen haben keinen Zustand, `SPEC-125` Nr. 14). Menge: 16 Goroutinen (je 8 je Dienst) × 5 Antwortarten, Start an einer Schranke | `TestV2Gleichzeitig`: Wirkungs-Fänger (jede Antwort gegen die Einzelantwort, Zählprüfung 16 und 5) und `make test-race` je Prozess (`-test.count=1`) | der Root hält den zuletzt gewählten Satz in einem Feld des Handle und nutzt ihn je Anfrage (Wirkung rot in jedem Lauf; der Detektor meldet das Rennen mit einer Rate, die der Bericht je Prozesslauf nennt); Tabelle der Sätze beim ersten Zugriff gefüllt | nebenläufig |
| B19 | Das Orakel ist nicht der Code: die Dateien des Referenzdienstes und der Erwartungen importieren keines der Pakete `csdlv2`, `jsoncodecv2`, `urlparserv2` (`AGENTS.md` §3.15, Fixture gleicht nie dem Wert der Mutation) | `TestV2OrakelOhneCode`: AST über die Testdateien von Teil B | ein Test baut eine Erwartung mit `jsoncodecv2.NewSchreiber()` (rot) | andere |
| B20 | Das Handbuch führt V2 als Kapitel (Inhalt oben, Sendung 4): Ist-Zustand, ohne Kennung der Planung, die Aussagen belegt der Rundlauf; das gebundene Beispiel nach Sendung 5; die Kataloge bleiben grün | `make handbuch-check` und `make katalog-check`, Ausgabe `ok` (benannte Ausgabe) | Kapitel nennt `SPEC-175` (Befund der Menge von Kennungen); Aussage über Geplantes (Befund) | andere |

Der Implementer trägt die Mutationen und Raten mit Zahl der Prozesse und Messendem in einen Absatz darunter ein (`AGENTS.md` §3.10); die Laufzeit des Rundlaufs steht dort gemessen, mit der Last des Hosts vor und nach jedem Lauf. Die Zeile B18 ist die nebenläufige: jede Wirkung wird in jedem Lauf rot, ein Datenrennen zählt der Detektor von `make test-race` je Prozess (`-test.count=1`).

**Umsetzung (Implementer).** Die vier Pfade des Blocks tragen die Zeilen B01 bis B19; B17 ist die Suite des Bestands ohne Änderung. Abweichungen von der Tabelle, jede ohne Änderung einer Zusage:

- B09: `HEAD` ohne Body ist über HTTP nicht beobachtbar (der Server schneidet bei `HEAD` jeden Body ab). Den Body fängt `TestV2KopfOhneBody` in `src/bootstrap/v2_ursache_test.go` am Port (4 Ressourcen); `TestV2Methoden` vergleicht Status und Header von `HEAD` und `GET`. *Der Body wird nicht gelesen* fängt `TestV2Methoden` mit `Expect: 100-continue`: ein Dienst, der liest, antwortet zuerst `100`.
- B18: die Einzelantworten kommen von einem eigenen Prozess, die gleichzeitigen Anfragen treffen einen frischen Prozess, damit eine beim ersten Zugriff gefüllte Tabelle im gleichzeitigen Lauf entsteht; je Goroutine 10 Runden. Die Mutationen sitzen im Mock, nicht im Root: der Root wählt den Satz einmal beim Bau, dort gibt es keinen Zugriff je Anfrage.
- Weitere Fänger für Aussagen des Kapitels (B20), die keine Zeile B01 bis B19 belegt: `TestV2FormatJSON` (Aufnahme mit `$format=json`), `TestV2AtomProtokoll` (Meldung mit `ODR-E2401`, im Root), `TestV2UnbekanntesSet` (Name, der kein Set ist), `TestV2WeitereFolgen` (weitere Ressourcen, Optionen und Pfade mit `ODR-E6006`; die Antworten mit `ODR-E6001` aus §6; `ODR-E6003` an einem Satz `partial`), `TestV2AdresseOhnePraefix` (`__metadata.uri` bei `Edm.Guid` und `Edm.DateTime` ohne Präfix, die Anfrage darauf `400` mit `ODR-E6005`), `TestV2LiteralFormen` (Literale in `$filter` und im Schlüssel, B06, B14) und `TestV2Abdeckung` (`STRICT_COVERAGE`).

**Literale (Review F-1; B06, B14, Sendung 1).** `TestV2LiteralFormen` filtert über URL-Leser und Interpreter mit jeder Form der Literale im Umfang (`SPEC-170` Nr. 3, `SPEC-173` Nr. 3 und 5) und adressiert mit den Schreibweisen des Schlüssels, die über die elf von B14 hinausgehen; jede Menge hat eine Zählprüfung, die Ids folgen aus der Fixture.

| Menge | Achsen | Elemente |
|---|---|---|
| Zeichenkette | gefüllt und leer, `eq` und `ne`; dazu das verdoppelte Anführungszeichen an `KString` | 3 + 2 |
| Wahrheitswert | {`true`, `false`} × {klein, groß, gemischt} | 6 |
| ganze Zahl | Suffix {keines, `L`, `l`, `M`, `m`} × Vorzeichen {positiv, negativ} | 10 |
| Dezimalzahl | Suffix {keines, `M`, `m`} × Vorzeichen | 6 |
| Int64 jenseits der Genauigkeit eines `float64` | Suffix {keines, `L`, `l`} × {Wert, Nachbarzahl} | 6 |
| Nullen | führend (ganz, negativ, Dezimal), am Ende des Bruchteils | 4 |
| `guid` | Präfix {klein, groß, gemischt} × Hex {klein, groß} | 6 |
| `datetime` | Präfix {klein, groß, gemischt} × {ohne Sekunden, mit Sekunden, Bruchteil mit 1 bis 7 Ziffern; `.1230000` und `.1230001`} | 30 |
| `null` | {sieben Typen} × {`eq`, `ne`} | 14 |
| Schreibweisen des Schlüssels über B14 hinaus | `true` groß und gemischt, führende und nachlaufende Nullen, Präfix und Hex in anderer Schreibweise, Bruchteil aus Nullen | 11 |
| Literale außerhalb (`501`, `ODR-E6006`) | Suffix `d` `D` `f` `F`, Exponent, `INF` `-INF` `NaN`, sechs Präfixe | 15 |
| ungültige Literale (`400`, `ODR-E6005`) | die vier Formen von V4 ohne Präfix, Zeitpunkt mit `Z` und ohne Uhrzeit, acht Ziffern Bruchteil, kurze Guid, `7.5L` | 9 |

`TestV2Abdeckung` (Review F-6): `STRICT_COVERAGE` {ohne Angabe, `false`} × {Collection und `$count` eines Sets `partial`, Collection und `$count` eines Sets `complete`}, Zählprüfung 8.

Mutationen (Messender: Implementer, Container ohne Netz aus `odata-recorder:race`, 4 GiB, 4 CPU, eine Ersetzung je Mutation in der Wegwerfkopie, `go test -count=1`); jede macht den genannten Test rot:

| Form | Mutation | Roter Test |
|---|---|---|
| Zeichenkette · verdoppeltes Anführungszeichen | Zeichenkette abgewiesen · Verdopplung nicht gelesen | `TestV2LiteralFormen` |
| Wahrheitswert | Schreibweise zählt · `false` ist ein Name | `TestV2LiteralFormen` |
| `null` | `null` ist ein Name | `TestV2LiteralFormen` |
| ganze Zahl, Dezimalzahl | Suffix `L`, `l`, `M`, `m` je allein nicht gelesen · Vorzeichen verloren · Dezimalpunkt abgewiesen · führende Null bleibt · nachlaufende Null bleibt | `TestV2LiteralFormen` (je) |
| Int64 | Zahlen als `float64` verglichen | `TestV2LiteralFormen` |
| `guid` | Präfix nur klein · Hex nicht klein geschrieben | `TestV2LiteralFormen` |
| `datetime` | Präfix nur klein · ohne Sekunden abgewiesen · Bruchteil mit 1, 2, 3, 4, 5, 6 Ziffern je allein abgewiesen · 7 abgewiesen · auf 3 gekürzt · verworfen · Nullen am Ende bleiben · Interpreter vergleicht ohne Bruchteil | `TestV2LiteralFormen` (je) |
| außerhalb | `X'…'`, Suffix `d` und `NaN` je allein ungültig · jedes `literal_typ` des Lesers ungültig (zusammen mit B08 15 Fehlerzeilen) | `TestV2LiteralFormen` |
| ungültig | Guid und Zeitpunkt der Form von V4 angenommen · `datetime` mit `Z` · ohne Uhrzeit · 8 Ziffern · kurze Guid · `L` mit Dezimalpunkt | `TestV2LiteralFormen` (je) |
| `STRICT_COVERAGE` | immer strikt · nie strikt · Header unter anderem Namen | `TestV2Abdeckung` |

Akzeptiertes Negativ: die Klasse der Literale ist unbeschränkt (Ziffern, Länge, Inhalt der Zeichenkette). Der Rundlauf führt je Achse die Elemente der Tabelle oben; die Länge 512, die Bereiche von Datum und Zeit und die Schreibweise je Zeichen gemischt fangen allein die Tests von `urlparserv2`. Ein angenommenes Datum oder eine angenommene Uhrzeit der Form von V4 (2 der 9 ungültigen Fälle) ergäbe am Binary denselben `ODR-E6005`, weil V2 keinen Typ dafür hat. Folge: eine Abweichung an diesen Stellen bleibt im Rundlauf ungefangen.

**Zuordnung Kapitel → Fänger (B20).** Aufgabe und Betriebsarten: B01, B04, B16, `make handbuch-check` (Beispiel `hybrid-start-mit-version-2.txt`). Version einstellen: B11, B15. Aufzeichnen und Import: B01, B02, B16, `TestV2FormatJSON`, `TestV2AtomProtokoll`. Antworten: B04, B05, B06, B07, B11 (`ETag`), B14, `TestV2WeitereFolgen` und `TestV2Abdeckung` (Abdeckung, `STRICT_COVERAGE`), `TestV2AdresseOhnePraefix` (`__metadata.uri`), B12, B13. Umfang: B06, `TestV2LiteralFormen` (Literale in `$filter`), B08, B09, `TestV2WeitereFolgen`, `TestV2UnbekanntesSet`. Fehlerantworten: B08, B11. Ohne eigenen Fänger bleiben zwei Sätze: ein Funktionsimport antworte wie ein unbekanntes Set (gefangen ist der Name, der kein Set ist; der Referenzdienst führt keinen Funktionsimport, Zusatztabelle in §6) und der Satz zur Navigation (nächster Absatz).

**Akzeptiertes Negativ: Navigation am Rundlauf** (Verifikation V-1). Das Kapitel sagt, `$filter`, `$orderby` und `$select` mit dem Namen einer Navigation seien `ODR-E6001`; kein Test des Rundlaufs führt diesen Fall. Grund: der Referenzdienst führt keine Navigation, und die Regel hängt nicht an der Version (`SPEC-174` Nr. 8); die Tests des Modells halten sie (`TestNavigationUndOffen` für `$filter`, `TestNamen` für `$orderby` und `$select`), und am gebauten Binary hat die Probe des Verifiers sie beobachtet. Folge: ungefangen ist der Weg vom V2-Leser der Metadaten bis zum Code; liest der Leser eine Navigation nicht als solche, antwortet das Binary anders als das Kapitel sagt, ohne dass ein Test rot wird. Maß: 0 von 3 Stellen am Binary gefangen; die Mutation an der Stelle der Navigation im Filter lässt `tests/integration` grün (Verifikation, eigene Mutationen).

**Mutationen (Implementer, Container ohne Netz aus `odata-recorder:race`, 4 GiB, 4 CPU, Wegwerfkopie je Mutation; die Zahl nennt die Fehlerzeilen des roten Tests).**

| Zusage | Mutation | Roter Test |
|---|---|---|
| B01 | `Root` des V2-Dienstes in `record.Dienste` verstellt | `TestV2Aufzeichnung` (Client `ODR-E5005`, alle Austausche) |
| B01 | JSON mit `charset=utf-8` verworfen | `TestV2Aufzeichnung` (12) |
| B01 | Redaktor reicht Atom byte-gleich durch | `TestV2Aufzeichnung` (E4) |
| B02 | Import mit dem Satz `4.0` | `TestV2Import` (`ODR-E6004` im Aufbau) |
| B02 | `capture_status` nicht geprüft | `TestV2Import` (`body` statt `capture`) |
| B02 | `$inlinecount` gelesen | `TestV2Import` (3) |
| B03 | V2-Leser meldet je Collection einen Folgelink | `TestV2Coverage` |
| B03 | leeres Set `partial` | `TestV2Coverage` |
| B04 | Kennzeichen `OData-Version: 4.0` | `TestV2Antwortarten` (4) |
| B04 | `Content-Type` `application/json;odata.metadata=minimal` | `TestV2Antwortarten` (2: Collection, Entity) |
| B04 | Body in der Form von V4 | `TestV2Antwortarten` (2: Collection, Entity) |
| B05 | `Edm.Int64` als Zahl · `Edm.DateTime` ohne Hülle `Date` · `Weight` geschrieben | `TestV2Typen` (je 2) |
| B06 | `$skip` ignoriert (1) · `__count` als Zahl (1) · `lt` und `le` vertauscht (2) · `not` ohne Wirkung (1) | `TestV2Abfragen` |
| B07 | `results` fehlt (8) · `__count` zählt die Seite (2) · `null` statt `[]` (8) | `TestV2Leer` |
| B08 | Mock mit dem Satz `4.0` (12) · `404` statt `501` (12) · `POST` löscht den Zustand (1) | `TestV2Kompat` |
| B09 | `NurLesend` falsch (26) · Body gelesen (24, `100`) | `TestV2Methoden` |
| B09 | `HEAD` mit Body: Collection, Entity, Anzahl (3) · `$metadata` (1) | `TestV2KopfOhneBody` |
| B10 | `option` und `filter` vertauscht (5) · `methode` hinter dem Lesen des Workspace (1) · Kompatibilitätsfehler vor `ODR-E6005` (1) | `TestV2Ursache` |
| B11 | ein Satz für beide Dienste, der letzte gewinnt (nur die Seite V4 ändert sich) · `ETAG_ENABLED` für V2 (1) · ein Metadaten-Modell je Prozess (4) | `TestV2NebenV4` |
| B12 | `MaxDataServiceVersion: 1.0` ändert die Form (8) · `DataServiceVersion` der Anfrage in der Antwort (16) · `MinDataServiceVersion` wirkt (20) · `OData-Version` wirkt (20) | `TestV2Kopfzeilen` |
| B13 | Atom-Typ bei `Accept: application/atom+xml` (3) | `TestV2Accept` |
| B14 | Guid groß (`422`) · Zeitpunkt ohne `Z` (`422`) · Suffix `L` nicht gelesen · Suffix `m` nicht gelesen | `TestV2SchluesselLiteral` |
| B15 | Fehler des Metadaten-Lesers ignoriert (beide Richtungen) · Importer nimmt den Leser der Konfig (Richtung V4 unter `2.0`) | `TestV2Kreuzdokument` |
| B16 | `Root` des V2-Dienstes in `replay.Dienste` verstellt (13) · Atom durchgereicht (E4) | `TestV2Replay` |
| B17 | Satz `2.0` für jeden Dienst | `TestM3` |
| B18 | Satz im Feld des Mock statt je Anfrage | `TestV2Gleichzeitig` (Raten unten) |
| B18 | Tabelle der Sätze beim ersten Zugriff gefüllt, ohne Sperre | `TestV2Gleichzeitig` unter `-race` (Raten unten) |
| B19 | Import von `jsoncodecv2` in `v2_rundlauf_test.go` | `TestV2OrakelOhneCode` |
| B20 | Kapitel nennt eine Kennung der Spezifikation · Aussage über Geplantes · Meldung des Beispiels im Binary geändert | `make handbuch-check` |
| B20 | `$format` gilt nicht als ungefiltert | `TestV2FormatJSON` |
| B20 | Name, der kein Set ist, ist `ODR-E6001` · `$filter` an der Entity ist `ODR-E6006` · Meldung der Aufnahme mit anderem Code | `TestV2UnbekanntesSet` · `TestV2WeitereFolgen` · `TestV2AtomProtokoll` |
| B20 | `__metadata.uri` mit Präfix `guid'…'` · mit Präfix `datetime'…'` · URL-Leser liest den Schlüssel `Guid` ohne Präfix · den Zeitpunkt ohne Präfix mit `Z` (je Typ allein rot) | `TestV2AdresseOhnePraefix` |

**Raten B18** (Messender: Implementer; je 20 Prozesse mit `-test.count=1`, 4 CPU; Last des Hosts, `/proc/loadavg` erster Wert, je Lauf des Containers vor und nach 4,3 bis 6,4): ohne Mutation 0 von 20 rot, ohne und mit Detektor. *Satz im Feld:* ohne Detektor 20 von 20 rot, mit Detektor 20 von 20 rot (je 20 mit gemeldetem Datenrennen). *Tabelle beim ersten Zugriff:* ohne Detektor 0 von 20 rot (kein Wirkungs-Fänger, reines Datenrennen), mit Detektor 20 von 20 rot.

**Laufzeit des Rundlaufs** (Messender: Implementer; die Tests `TestV2…` aus vorher gebauten Test-Binaries ohne Detektor, ein Container mit 4 CPU und 4 GiB; Summe der Testzeiten, nicht die Zeit von `make test`): Lauf 1: 20 Tests in `tests/integration` 10,03 s, 3 in `src/bootstrap` 0,75 s (Last des Hosts vorher 4,23, nachher 4,43); Lauf 2: 10,12 s und 0,76 s (4,43 und 4,44); Lauf 3: 9,92 s und 0,73 s (4,44 und 4,67). `TestV2AdresseOhnePraefix` kam nach dieser Messung hinzu und steckt in keiner der Summen. Mit ihm, `TestV2LiteralFormen` und `TestV2Abdeckung` (gleiche Art der Messung): Lauf 1: 23 Tests in `tests/integration` 10,70 s, 3 in `src/bootstrap` 0,62 s (Last des Hosts vorher 5,13, nachher 5,26); Lauf 2: 10,74 s und 0,62 s (5,26 und 5,22); Lauf 3: 10,63 s und 0,63 s (5,22 und 5,20).

**Betriebsregeln** (gelten für jede Rolle dieses Slice):

- Auf Repo-Dateien kein `sed -i`, kein Heredoc, kein `>>`, kein `awk` und kein Python, nur `Edit`/`Write`; keine Hilfsdateien im Repo-Wurzelverzeichnis (`BEO-REPO/betriebsregel-fuer-repo-dateien-verletzt`).
- Werte mit Escape-Folge, BOM oder Zeichen jenseits von ASCII (hier: die Bytes des Referenzdienstes, etwa `\/Date(<ms>)\/`, und jede Folge aus Backslash und Hex-Ziffern) entstehen aus Bytewerten und werden auf Rohbytes gegengelesen (`AGENTS.md` §3.18); der Bericht nennt die gegengelesene Datei.
- Jeder eigene `docker run` mit `--memory=4g --cpus=4` unter `flock /tmp/odata-recorder-heavy.lock`; Docker sonst nur über `make` (`AGENTS.md` §3.1).
- Mengen sind Generatoren oder Schleifen aus dem Wortlaut der Zusage (Generator-Pflicht, `.claude/commands/implement-slice.md` Schritt 14; Stellen-Regel, Schritt 19; `AGENTS.md` §3.17), nie eine Liste der Fälle, die einfielen; der Bericht nennt je Menge die Zählprüfung.
- Eine Abweichung vom Plan oder eine Rückgabe an eine andere Rolle steht im selben Commit in §6 mit Ausgang *offen* und der Adresse (`AGENTS.md` §3.13). Der Handoff ist **ein Commit für Code und Plan** (`AGENTS.md` §3.9); der Stempel `harness/gegenproben.stempel` entsteht nur im Integrationsschritt, nach dem letzten Commit unter den Eingabepfaden (`BEO-REPO/stempel-gehoert-zu-keinem-committeten-stand`).

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`open` → `next` → `in-progress`): [slice-v2-bootstrap](../done/slice-v2-bootstrap.md) (Teil A) liegt in `done/`, dazu die Trigger des Gebers: [slice-v2-import-codecs](../done/slice-v2-import-codecs.md), [slice-v2-metadaten](../done/slice-v2-metadaten.md), [slice-v2-payload-lesen](../done/slice-v2-payload-lesen.md), [slice-v2-payload-schreiben](../done/slice-v2-payload-schreiben.md), [slice-v2-query](../done/slice-v2-query.md), [slice-v2-query-filter](../done/slice-v2-query-filter.md), [welle-mock](../done/welle-mock/welle-mock.md), [slice-bootstrap-m3](../done/welle-mock/slice-bootstrap-m3.md) und [slice-handbuch-meldungskatalog](../done/slice-handbuch-meldungskatalog.md) liegen in `done/`. Die Spezifikation trägt den Vertrag samt Randformen (`SPEC-170` bis `SPEC-175`), die Tabelle *Zusage · Fänger* und das Raster stehen in §3 und §6 (`AGENTS.md` §3.12).

- **Code-Abhängigkeit, mit Grund:** Teil A (ohne die Wahl des Satzes je Version im Root bliebe jeder Dienst ein V4-Dienst, und der Rundlauf liefe nicht); die V2-Slices davor (die Adapter und der Import, die der Root verdrahtet); `welle-mock` und `slice-bootstrap-m3` (der Modus `mock` im Root, Workspace und Mock-Kern, `Dienst.Etag`); `slice-handbuch-meldungskatalog` (das Kataloge-Gate, das B20 hält). Der Referenzdienst V4 und der Rundlauf von V4 (`slice-m2-referenzdienst`, `slice-bootstrap-m3`) liegen in `done/` und sind das Muster.
- **Bedingung des Beispiels:** [slice-handbuch-mock](../done/slice-handbuch-mock.md) liegt in `done/`, dieser Slice trägt das gebundene Beispiel (Sendung 5). `slice-handbuch-telemetrie` ist keine Bedingung.
- **Was der Slice nicht braucht:** `welle-etag`, `welle-expand-batch`, `welle-hybrid`, `welle-betrieb`, `welle-admin-api`; die Reihenfolge nach den Muss-Wellen ist Priorisierung.

**Stand der Bedingungen bei der Anlage** (Planner, 2026-11-22, `main` = `9e9819c5`): Teil A liegt in `open/` und startet am selben Tag; die V2-Slices, `welle-mock`, `slice-bootstrap-m3` und `slice-handbuch-meldungskatalog` liegen in `done/` (geprüft an den Dateien); `slice-handbuch-mock` liegt in `open/`. Den Stand beim Start nennt der Planner im Commit des Starts.

**Beim Start geprüft** (Planner, 2026-12-01, `main` `72b050c0`, auf den Auftrag des Users zur Welle):

- Erfüllt: [slice-v2-bootstrap](../done/slice-v2-bootstrap.md) und die übrigen Geber des Start-Triggers liegen in `done/`. In `in-progress/` liegt `slice-handbuch-telemetrie` (Zweig, Kettenslice); dieser Slice ist keiner (Nr. 7: kein Pfad der Kette; die Tests liegen in bestehenden Paketen, das Beispiel unter `docs/user/`, das die Stufe `handbuch` schon kopiert) und läuft in eigenem Worktree daneben.
- `AGENTS.md` §3.13: Die Sendungen 1 bis 5 stehen; kein Punkt unter *Ausdrücklich NICHT* und keine DoD-Zeile trifft eine. [slice-handbuch-mock](../done/slice-handbuch-mock.md) hat die Bedingung der Sendung 5 erfüllt gemeldet (§7 dort).
- Stand seit dem Anlegen: die Tests des Root sind auf `src/bootstrap` und Unterverzeichnisse verteilt, `v2_ursache_test.go` bleibt im Paket-Verzeichnis `src/bootstrap` (dort liegt der Haken `NeuerMock` an `Bauteile`); das Handbuch führt *Modus mock*, *Modus hybrid* und die Zeilen zu `SERVICE_ODATA_VERSION` und `ODR-E6006`, ein Kapitel zu V2 fehlt. Die Härtung der Redaction ist gemergt: die Fixture trägt in Adressen (`__metadata.uri`) und Querys keine Benutzerangabe, keinen gelisteten Namen, kein rohes `#`, sonst ersetzt die Aufnahme Bytes und B01 und B16 werden rot. Ein Treffer je Property-Name der Fixture in den eingebauten JSON-Pfaden ändert dieselben Zeilen.
- Gefunden: ein Widerspruch zum Atom-Austausch E4 (§6, *Atom-Austausch*). **Vor dem ersten Code-Commit braucht der Slice den Architect** (im Zweig, Übergangsregeln Nr. 3).
- Architect (2026-12-01, vor dem ersten Code-Commit): Vertrag und Zeilen sind berichtigt, die Zahl der Zeilen und damit `schaetzung` und `marke` sind unverändert (§6).

**Reihenfolge und Konflikte** (Planner, 2026-11-22): Dieser Teil legt in `src/bootstrap/` eine neue Testdatei an und ändert sonst keine Datei dort; mit `tests/integration/` teilt er das Verzeichnis, aber keine Datei (der Block nennt die Dateien einzeln, `SPEC-128` Nr. 10 g). `docs/user/benutzerhandbuch.md` ändern auch die Handbuch-Slices (`slice-handbuch-telemetrie`, `slice-handbuch-telemetrie-anfragen`, `slice-handbuch-abnahme`); welcher zuerst nach `done/` geht, ist Priorisierung, und der später gemergte nimmt `main` auf (Nr. 5 der Übergangsregeln; Kollisionen im Einzelnen §6). Die Gate-Kette (Nr. 7) berührt der Slice nicht. **Neue Ablage der Tests** (Planner, 2026-11-29, [slice-race-laufzeit](../done/welle-betrieb/slice-race-laufzeit.md)): die Tests des Composition Root liegen in `src/bootstrap` und drei Verzeichnissen darunter, gemeinsame Hilfen in `src/bootstrap/bootstraptest/`; beim Start liest der Planner den Ort von `v2_ursache_test.go` dagegen. Ein neuer Test zählt in die Laufzeit seines Pakets ([SPEC-122](../../../../harness/vertraege/SPEC-122-test-race.md) Nr. 5).

**Größenmarke** (`SPEC-128` Nr. 1; Teil des Architect 2026-11-22): die Tabelle in §3 trägt 20 Zeilen (B01 bis B20), *a* = 1 (B18, nebenläufig), *b* = 19 (B17 und B20 sind Zeilen mit Fänger aus dem Bestand bzw. einer Ausgabe des Gates und zählen als `andere`), *f* = 2 (der Referenzdienst V2 und der Wächter um den Mock-Port in B10), *p* = 0 (kein Produktcode): *S* = 85·1 + 80·19 + 200·2 + 0 = 2005; 135·2005 = 270675, *M* = 100 · ⌈27,0675⌉ = 2800; keine Schnittfrage (135·*S* = 270675 ≤ 300000, *S* < 2223, 218 darunter). Metrik: Summe aus Einfügungen und Löschungen von `git diff --numstat <Basis>..<letzter Commit des Slice>` über die Pfade des Blocks, Tests eingeschlossen; das Handbuch zählt nicht (`SPEC-128` Nr. 3 m). Die Pfade nennen Dateien einzeln, kein Verzeichnis: jede weitere Datei meldet der Implementer dem Planner vor dem Anlegen (§6). `basis`, `schaetzung` und `marke` setzt der Planner beim Start dieses Teils vor dem ersten Code-Commit (`AGENTS.md` §3.14, `SPEC-128` Nr. 3 k): gesetzt am 2026-12-01 (*S* = 2005 neu aus der Tabelle gerechnet, *M* = 2800; die Beispiel-Datei und das Kapitel zählen nicht). Ändert der Architect vor dem Code Zeilen der Tabelle, rechnet der Planner `schaetzung` und `marke` neu und trägt die ältere Marke unter `ersetzt` mit Grund ein. Die Fänger sind überwiegend Go-Tests mit Prozessen und einem Test-Server (Geltungsgrenze von `SPEC-128` Nr. 2 erfüllt: der Slice führt einen Block).

```groessenmarke
pfad: tests/integration/v2_referenzdienst_test.go
pfad: tests/integration/v2_rundlauf_test.go
pfad: tests/integration/v2_mehrere_test.go
pfad: src/bootstrap/v2_ursache_test.go
produktcode: 0
fakes: 2
basis: 72b050c0
schaetzung: 2005
marke: 2800
```

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): nur vor dem Code und nur über der Schnittgrenze (`SPEC-128` Nr. 1); die Schätzung liegt darunter, ein weiterer Schnitt ist nicht vorgesehen: Referenzdienst, Rundlauf und Kapitel teilen die Bytes der Austausche E1 bis E13, auf die B20 die Aussagen des Kapitels stützt. Eine Messung über der Marke nach dem Code führt nicht zurück (`AGENTS.md` §3.14): der Slice schließt mit der Messung und dem Grund im Eintrag `ueberschreitung`.
- `in-progress` → `open` (blockiert — Carveout?): [ADR-0011](../../adr/0011-versionierter-adapter-fuer-odata-v2.md) verliert den Status `Accepted`, oder [slice-v2-bootstrap](../done/slice-v2-bootstrap.md) liegt nicht in `done/`, oder der Rundlauf findet einen Fehler im Produktcode, den kein Slice annimmt (§6, Rückgabe).

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Die DoD ist vollständig, `make gates` ist grün, und je Zusage ist eine Mutation rot gesehen (`AGENTS.md` §3.10); die Closure-Notiz mit Lerneintrag liegt vor. Der Rundlauf ist ein Closure-Kriterium von [welle-odata-v2](../welle-odata-v2.md) (§3); mit diesem Slice in `done/` ist es erfüllt, die Closure der Welle bleibt Sache von `close-welle`.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- Die Tests von `welle-mock` müssen unverändert grün laufen (`welle-odata-v2` §3); ein V4-Dienst neben einem V2-Dienst im selben Prozess antwortet wie allein — **Ausgang:** entfallen: B17 (Suite des Bestands unverändert, `make test` frisch grün in der Verifikation) und B11 (byte-gleich neben V2); die 37 Stellen, die einen `Dienst` ohne Version bilden, fängt A11 in Teil A.
- Mehrere Services verschiedener Versionen im selben Prozess dürfen sich nicht beeinflussen (Roots, Metadaten, Caches, Sätze) — **Ausgang:** entfallen: die Wahl je Dienst fängt Teil A (A13, A16, A19, A20, A21), im Prozess hier B11 und B18, beide mit roten Mutationen (§3).
- Der Rundlauf ist ein Test mit Prozessen, Fristen und einem Referenzdienst; er erbt die Zeitgrenzen von `make test` und `make gegenproben` — **Ausgang:** weiter offen → `BEO-REPO/gegenprobe-haengt-an-der-laufzeit-des-produkts` im Register (7×, Stand: geplant in `slice-coverage-gate`); der Bericht nennt die Laufzeit des Rundlaufs gemessen, mit der Last des Hosts vor und nach jedem Lauf (`AGENTS.md` §3.10).
- Der Referenzdienst V2 und der Wächter um den Mock-Port sind Fakes: sie halten jedes Argument fest und zählen jede Operation, auch die, die der Dienst nie rufen darf (`BEO-REPO/hilfe-ersetzt-argument-verdeckt-eigenschaften`, 4×, verkörpert) — **Ausgang:** entfallen: B10 und B19 liegen, ihre Mutationen sind rot (§3); Review und Verifikation ohne Befund an den Fakes.
- Das Orakel ist nicht der Code: eine Fixture gleicht nie dem Wert der Mutation (`BEO-REPO/fixture-gleicht-dem-wert-der-mutation`, 9×, verkörpert) — **Ausgang:** entfallen: B19 (AST über die Testdateien von Teil B) ist rot bei einem Import von `jsoncodecv2`; der Review hat das Orakel ohne Befund gelesen.
- Die Zeile B18 ist nebenläufig: ihre Wirkung muss in jedem Lauf rot werden, das Datenrennen zählt der Detektor je Prozess (`BEO-REPO/nebenlaeufiger-lauf-nur-im-glueck-gruen`, 17×, verkörpert; `BEO-REPO/rate-ohne-detektor-schwankt-mit-der-last`, 9×, verkörpert) — **Ausgang:** entfallen: Raten mit Last und Messendem bei Implementer (§3), Reviewer und Verifier; die Wirkung über die zwei Dienste ist in jedem Lauf rot. Was allein der Detektor meldet, steht in §7.
- Das Kapitel zu V2 sagt mehr zu, als ein Test prüft (`BEO-REPO/vertrag-sagt-mehr-zu-als-ein-gate-prueft`, 69×, verkörpert in `AGENTS.md` §3.15) — **Ausgang:** eingetreten, ohne Folge-Slice: Review F-1 (Literale in `$filter` ohne Fänger) und F-6 (`STRICT_COVERAGE`) im Slice behoben (`TestV2LiteralFormen`, `TestV2Abdeckung`); Verifikation V-1 (Navigation) als akzeptiertes Negativ in §3. Beleg im Register.
- **Atom-Austausch** (Planner beim Start, 2026-12-01; an Vertrag und Code gelesen, nicht am Binary gemessen): `SPEC-118` Nr. 3 führt jeden nicht genannten Typ als unbekannt, also auch `application/atom+xml` (`klassifiziereBody` in `src/hexagon/model/redaktor.go`); der Body der Antwort wird verworfen, die Aufnahme ist `failed` (`SPEC-119`, Zustand der Aufnahme), und der Import überspringt sie mit dem Grund `capture` vor `kein_json` (`SPEC-127` Nr. 8). Dagegen sagen `SPEC-170` (*Ungeprüft*: eine Aufzeichnung in Atom bleibt Replay-fähig), `SPEC-175` Nr. 4 b, B01 (Bytes aller 13 Austausche in den Blobs), B02 (`kein_json` 1), B16 (13 byte-gleich, auch Atom), die Zeile E4 mit ihrer Zählprüfung und Sendung 4, ein Atom-Austausch bleibe aufgezeichnet — **Ausgang:** entfallen: vom Architect entschieden (2026-12-01) und vor dem Code berichtigt; das Verhalten gilt, Vertrag und Plan haben falsch behauptet. Das Lastenheft verlangt keine Aufzeichnung von Atom: `LH-FA-17` verlangt den dokumentierten V2-Umfang, und Atom liegt außerhalb ([ADR-0011](../../adr/0011-versionierter-adapter-fuer-odata-v2.md), *Konsequenzen*); `LH-FA-01` ist erfüllt (die Antwort geht unverändert durch); `LH-FA-02` nennt den Response-Body, `LH-FA-14` verbietet aber, ungeschützte Bytes abzulegen, und markiert den Austausch als unvollständig, wie bei jedem unbekannten Typ (`SPEC-046` Nr. 3). Berichtigt: `SPEC-170` Nr. 6, 7 und *Ungeprüft*, `SPEC-175` Nr. 4 b, E4 mit Zählprüfung, B01, B02, B16, Sendung 4. Kein Code, keine ADR, Lastenheft und Redaction unverändert. Akzeptiertes Negativ: ein V2-Client, der JSON nicht anfordert, erhält eine nicht abspielbare Aufnahme (Handbuch, Sendung 4 b).
- **Fehlerform** (Architect, 2026-12-01; an Vertrag und Code gelesen, nicht am Binary gemessen): `SPEC-006` und `SPEC-170` Nr. 2 sagen für Version `2.0` das Fehlerobjekt von `SPEC-172` Nr. 6 e zu; der HTTP-Adapter schreibt in jeder Version das Objekt von `SPEC-136` Nr. 8, und `SchreibeFehler` ruft kein Dienst. Sendung 4 („im Format des Dienstes“) und B11 (Fehler mit Kopfzeile der Version) behaupteten die Zusage. Das Lastenheft nennt keine Fehlerform. Der Slice liefert, was das Binary tut (B08, B11, B12, Sendung 4 c), `SPEC-006` und `SPEC-170` führen den *Stand* — **Ausgang:** eingetreten → [slice-v2-fehlerobjekt](../in-progress/slice-v2-fehlerobjekt.md) (User, 2026-12-01, Nr. 43 der [offenen Entscheidungen](../offene-entscheidungen.md): nachliefern); er ändert B08, B11, B12 und den Handbuch-Satz.
- **Weitere Berichtigungen** der Zeilen (Architect, 2026-12-01, an Vertrag und Code gelesen): B01 (Mutation ohne `ODR-E5009`), B03 (die Mutation mit `__next` wäre grün geblieben: die Fixture hat keine Folgeseite), B04 (`Content-Type` von `$metadata`), B12 (der Fehler trägt kein Versionskennzeichen), B14 (`ODR-E6003` statt `404`), B16 und die Headervergleiche (`Date`). Zeilen, Pfade, `fakes` und `produktcode` des Blocks sind unverändert — **Ausgang:** entfallen: die berichtigten Mutationen sind rot gesehen (§3, Tabelle der Mutationen).
- Das gebundene Beispiel zu `hybrid` mit `2.0` hing an `slice-handbuch-mock` (Format ohne Umgebung) — **Ausgang:** entfallen: die Umgebung ist in `main` (§1, Sendung 5).
- **Kollisionen mit `slice-handbuch-telemetrie`** (Zweig, in Arbeit) und seinem zweiten Teil: beide ändern `docs/user/benutzerhandbuch.md` (dort ein Kapitel *Logzeilen* vor *Schutz der Daten*, hier das Kapitel zu V2 vor *Admin-Schnittstelle*; die Kopfzeile *Stand* kann beide treffen), `docs/user/beispiele/` (verschiedene Dateien) und die Zeile *Stand* von `SPEC-200` (Zahl der Beispiele, eine lange Zeile). Wer als Zweiter mergt, nimmt `main` auf (Übergangsregeln Nr. 5), trägt die Summe der Beispiele ein (Bestand sieben, dort drei, hier eine) und fährt `make handbuch-check` mit dem neuen Lauf — **Ausgang:** entfallen: der Zweig hat `main` mit `slice-handbuch-telemetrie` ohne Konflikt aufgenommen, und `make handbuch-check` ist auf dem vereinigten Stand grün (§7). Die Zahl in der Zeile *Stand* trägt die Zeile *Zeile Stand von `SPEC-200`* unten.
- Der Rundlauf findet einen Fehler im Produktcode von Teil A oder der V2-Slices, und dieser Slice ändert keinen Produktcode (`produktcode: 0`) — **Ausgang:** eingetreten → [slice-v2-adresse-schluessel](../done/slice-v2-adresse-schluessel.md), [slice-v2-funktionsimport](../in-progress/slice-v2-funktionsimport.md) und [slice-v2-fehlerobjekt](../in-progress/slice-v2-fehlerobjekt.md) (Zeilen unten und *Fehlerform*); kein Produktcode in diesem Slice geändert.
- Marke und Block sind gesetzt (§4); eine weitere Datei nennt der Implementer dem Planner vor dem Anlegen — **Ausgang:** entfallen: unter den Testdateien liegen allein die vier Pfade des Blocks.
- Randformen (`AGENTS.md` §3.12, §3.16): das Raster steht vor dem ersten Code-Commit; jede Zelle nennt ihren Ort in der Spezifikation oder „gilt nicht“ mit Grund, und eine Zelle ohne Ort geht an den Architect — **Ausgang:** eingetreten, ohne Folge-Slice: alle Zellen waren vor dem Code gefüllt (Architect, 2026-11-22); der Implementer fand ein ungenanntes Verhalten (Zeile *`ODR-E6001` statt `ODR-E6006`* unten), und der Architect hat es im Slice entschieden.
- Der Funktionsimport eines V2-Dienstes im Mock ist ein unbekanntes Set statt `ODR-E6006` (`SPEC-174` Nr. 7) — **Ausgang:** eingetreten → [slice-v2-funktionsimport](../in-progress/slice-v2-funktionsimport.md) (§1 Punkt 2 dort). Bis zu seiner Lieferung gilt das Negativ der Zusatztabelle unten: Grund: der Referenzdienst führt keinen Funktionsimport; Folge: der Client sieht den Fehler eines unbekannten Sets; Maß: 1 von 6 Ursachenklassen des Rasters.
- **Begriff *Kompatibilitätsfehler*** (Review F-2, 2026-12-01): `SPEC-174` nannte allein `ODR-E6006` so, `LH-FA-17` Negative und `welle-odata-v2` §3 verlangen den Kompatibilitätsfehler auch für die Fälle mit `ODR-E6001` — **Ausgang:** entfallen: vom Architect entschieden (2026-12-01), der Begriff des Lastenhefts umfasst beide Codes (`SPEC-174` *Begriff*); Lastenheft, Wellen-Kriterium (es nimmt den Begriff von `LH-FA-17`), Code und ADR unverändert.
- **Funktionsimport gegen `LH-FA-17` Negative** (Architect, 2026-12-01): ein Aufruf mit `GET` oder `HEAD` ist `404` mit `ODR-E6008` und kein Kompatibilitätsfehler; das akzeptierte Negativ der Zeile darüber ändert das Lastenheft nicht, das Kriterium ist für diesen Fall nicht erfüllt (`SPEC-174` Nr. 7, *Stand*) — **Ausgang:** eingetreten → [slice-v2-funktionsimport](../in-progress/slice-v2-funktionsimport.md) (2026-12-01, Nr. 51 der [offenen Entscheidungen](../offene-entscheidungen.md): beheben, nicht als Grenze führen); den Weg der Namen bis zum Mock entscheidet dort der Architect.
- **`ODR-E6001` statt `ODR-E6006` an einem V2-Dienst** (Implementer, am Mock gemessen; Fänger `TestV2WeitereFolgen`): `$filter` an einer einzelnen Entity; `$filter`, `$orderby` und `$select` mit einer Eigenschaft eines Typs außerhalb (hier `Edm.Double`, `SPEC-170` Nr. 3 *Typen außerhalb*); `gt`, `ge`, `lt`, `le` und `$orderby` auf `Edm.Guid`. Das folgt `SPEC-196` Nr. 1, 7 b und 8 (der Mock verzweigt nicht nach der Version); dagegen sagen `LH-RB-01.a` (alles außerhalb ist für einen V2-Service `ODR-E6006`), der Kopf von `SPEC-174` und die Zeile *Ziel* in §1 (eine nicht unterstützte Eigenschaft ergibt `ODR-E6006`); `SPEC-174` Nr. 2 und 3 nennen keine Ursache und keinen Erzeuger dafür. Keine Zeile B01 bis B20 ist betroffen, kein Code ist geändert; das Handbuch nennt das gelieferte Verhalten — **Ausgang:** entfallen: vom Architect entschieden (2026-12-01) und berichtigt; das Verhalten gilt, Vertrag und §1 haben zu weit behauptet. `LH-FA-17` (Negative) verlangt einen expliziten Kompatibilitätsfehler und nennt keinen Code (`SPEC-174` *Begriff*); was erst gegen das Modell entscheidbar ist, ist in beiden Versionen `ODR-E6001`, passend zu [ADR-0011](../../adr/0011-versionierter-adapter-fuer-odata-v2.md) (*Konsequenzen*: ein V2-Service nutzt den Interpreter des Kerns; kein Dienst verzweigt nach der Version). Berichtigt: `LH-RB-01.a`, `SPEC-170` Nr. 3, `SPEC-174` (Kopf, Nr. 8), §1, das Handbuch (dazu der verschwiegene Fall *Name einer Navigation*). Kein Code, keine ADR, kein Fix-Slice; `TestV2WeitereFolgen` bleibt. **Akzeptiertes Negativ:** der Fall *Name einer Navigation* hat am Binary keinen Fänger, weil der Referenzdienst keine Navigation führt; Grund: die Prüfung ist unabhängig von der Version und in den Tests des Modells gefangen (`filter_typ_test.go`, `abfrage_ordnung_test.go`; §3, *Akzeptiertes Negativ: Navigation am Rundlauf*); Folge: eine Abweichung allein am V2-Pfad bliebe ungefangen; Maß: einer von vier Fällen aus `SPEC-174` Nr. 8 (a), (b) Typ, (b) Navigation, (c).
- **`__metadata.uri` bei Schlüsseln vom Typ `Edm.Guid` und `Edm.DateTime`** (Implementer, an der Scratch-Kopie gemessen; Fänger im Repo: `TestV2AdresseOhnePraefix`, nächste Zeile): der Mock schreibt die Literalform ohne Präfix (`KGuid(0a1b…)`, `KDateTime(2020-01-02T03%3A04%3A05Z)`, `SPEC-172` Nr. 5 und 6 a), und ein `GET` auf diese Adresse antwortet `400` mit `ODR-E6005`, weil `SPEC-173` Nr. 3 `guid'…'` und `datetime'…'` verlangt; für `Edm.String` und `Edm.Int64` ist die Adresse lesbar. `SPEC-172` führt die Gleichheit unter *Ungeprüft*. Folge: ein Client, der der Adresse folgt, findet die Entity nicht. Das Handbuch sagte über das Folgen der Adresse nichts und nannte allein die Form mit Präfix — **Ausgang:** eingetreten → [slice-v2-adresse-schluessel](../done/slice-v2-adresse-schluessel.md). Entschieden vom Architect (2026-12-01): Produktfehler. Der Code folgt dem bisherigen Wortlaut von `SPEC-172` Nr. 6 h, der Wortlaut war falsch: ein V2-Client folgt `__metadata.uri`, und der Mock weist seine eigene Adresse ab (`LH-FA-17`, Happy Path). `SPEC-172` Nr. 6 a und h sind vor dem Code berichtigt, mit *Stand* nicht geliefert; das Handbuch nennt das gelieferte Verhalten. Keine ADR. Die Umsetzung trägt der Fix-Slice in [welle-odata-v2](../welle-odata-v2.md). Umfang: `src/adapters/driven/odata/jsoncodecv2/` (`__metadata.uri` und `Adresse`, Zerlegung eines zusammengesetzten Schlüssels mit `,` in Zeichenketten, `ErrUngueltig` nach Nr. 6 h) mit Tests je Typ und für zusammengesetzte Schlüssel; in `tests/integration/` ein Fall je Schlüsseltyp, der der Adresse folgt (200, dieselbe Entity), und die Umkehr des Falls der nächsten Zeile; Handbuch-Absatz zu `__metadata.uri`; *Stand* in `SPEC-172` entfällt. Kein anderes Paket (`Entity.Schluessel`, Mock, URL-Leser unverändert). **Akzeptiertes Negativ:** `Edm.Int64` und `Edm.Decimal` bleiben ohne Suffix; Grund: `SPEC-173` Nr. 3 liest sie so; Folge: ein Client, der das Suffix verlangt, ist nicht belegt.
- **Fänger für den Handbuch-Satz zu `__metadata.uri`** (Architect, 2026-12-01; der Satz ruht auf der Messung des Implementers und `SPEC-173` Nr. 3): ein Fall in `tests/integration/v2_rundlauf_test.go` liest `__metadata.uri` einer Entity von `KGuid` und `KDateTime`, vergleicht die Form ohne Präfix und erwartet beim `GET` darauf `400` mit `ODR-E6005` (`AGENTS.md` §3.15) — **Ausgang:** entfallen: der Fänger liegt (Implementer, 2026-12-01), `TestV2AdresseOhnePraefix`; je Typ eine Mutation an der Form der Adresse und eine am URL-Leser allein rot (Tabelle in §3). Der Fix-Slice kehrt den Fall um.
- **Fixture über die Zeile E1 hinaus:** `Product` führt zusätzlich `Stock` (`Edm.Int32`, nullbar). Grund: B05 verlangt je Typ Wert und `null`, und der einzige `Edm.Int32` der Zeile E1 ist der Schlüssel `Id`, der nie `null` ist — **Ausgang:** entfallen: die Zeile E1 in §3 nennt `Stock` (Planner, Closure).
- **Zeile *Stand* von `SPEC-200`** (Zahl der Beispiel-Dateien; mit dem aufgenommenen `main` elf, die Zeile nennt zehn): der Berechtigungs-Klassifikator hat den `Edit` an `harness/vertraege/SPEC-200-handbuch.md` abgelehnt; die Datei ist in diesem Slice unverändert, die Beispiel-Datei liegt, `make handbuch-check` ist grün — **Ausgang:** weiter offen → `BEO-REPO/berichtigung-erreicht-nicht-jede-stelle`; Adresse: der Orchestrator zieht die Zeile nach der Zusage des Users beim Zusammenführen nach.

**Raster *Operation × Argumentart* (Teil B).** Der Dienst `Mock` an einem V2-Dienst; jede Zelle nennt ihren Ort oder „gilt nicht“ mit Grund.

| Operation | Methode außerhalb | Kopfzeile der Version | `Accept` | Ressource, Option, Filter, Literal, Format außerhalb | leeres Ergebnis | Funktionsimport | Abbruch, Wiederholung |
|---|---|---|---|---|---|---|---|
| Anfrage lesen (URL, Methode) | `ODR-E6006` `methode`, nach dem URL-Leser, vor Workspace (`SPEC-174` Nr. 3, `SPEC-195` Nr. 7) | ohne Wirkung (`SPEC-174` Nr. 6) | ohne Wirkung (`SPEC-174` Nr. 5) | `ODR-E6006` mit Ursache (`SPEC-174` Nr. 2, `SPEC-170` Nr. 3) | gilt nicht: die Antwort kennt keinen Fehler | wie ein unbekanntes Set, akzeptiertes Negativ (`SPEC-174` Nr. 7) | Abbruch: `SPEC-195` Nr. 2 (Kontextfehler ohne Code); Wiederholung: die Anfrage hat keinen Zustand (`SPEC-195`, `SPEC-192` Nr. 7 für Mutationen, hier nie ausgeführt) |
| Antwort schreiben (Schreiber des Satzes) | gilt nicht: nichts wird geschrieben | gilt nicht: der Schreiber sieht keine Kopfzeile (`SPEC-172` Nr. 6 g) | gilt nicht (`SPEC-172` Nr. 6 m) | gilt nicht: der Fehler entsteht vorher | `{"d":{"results":[]}}` (`SPEC-172` Nr. 6 c) | gilt nicht: kein Set | Abbruch: `SPEC-168` Nr. 5; Wiederholung: gleiche Bytes (`SPEC-172` Nr. 6) |
| Import, Aufzeichnung lesen | gilt nicht: der Import liest nur `GET` (`SPEC-127` Nr. 8 a) | gilt nicht: der Import liest keine Anfrage-Kopfzeile außer `Accept` im Key | Atom: nicht gespeichert, Grund `capture` (`SPEC-127` Nr. 8 c, `SPEC-170` Nr. 6, `SPEC-175` Nr. 4 b) | `$inlinecount`: `query` (`SPEC-175` Nr. 4 c); Property außerhalb: übersprungen mit Grund `typ` (`SPEC-172` Nr. 3) | leere Collection: gelesen (`SPEC-172` Nr. 2 a, `SPEC-127` Nr. 12) | gilt nicht: der Pfad ist kein Set (`SPEC-127` Nr. 8 b) | Abbruch: `SPEC-127` Nr. 2; Wiederholung: `SPEC-127` Nr. 5 |

**Zusatztabelle (Teil B).**

| Paar oder Modus | Entscheidung (Ort) | Fänger |
|---|---|---|
| V2-Service in `record` | wie V4, von der Version unabhängig (`SPEC-170` Nr. 6) | B01 |
| V2-Service in `replay` | wie V4 (`SPEC-170` Nr. 6) | B16 |
| V2-Service in `mock` | `SPEC-170` bis `SPEC-174`; Methode außer `GET` und `HEAD`: `ODR-E6006` `methode` (`SPEC-174` Nr. 3) | B04 bis B10 |
| V4-Service neben einem V2-Service | unverändert (`SPEC-175` Nr. 6) | B11, B18 |
| Kopfzeilen und `Accept` | ohne Wirkung (`SPEC-174` Nr. 5 und 6) | B12, B13 |
| Funktionsimport eines V2-Dienstes im Mock | unbekanntes Set statt `ODR-E6006` (`SPEC-174` Nr. 7, akzeptiertes Negativ) | benannt, kein Fänger: der Referenzdienst führt keinen Funktionsimport (`csdlv2` meldet ihn als Fund `konstrukt`, `SPEC-171` Nr. 4); Folge: der Client sieht den Fehler eines unbekannten Sets; Maß: 1 von 6 Ursachenklassen des Rasters |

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

**Stand der Closure** (Planner, 2026-12-01, im Zweig `slice-v2-rundlauf`, nach `git merge main` bei `69f15963` ohne Konflikt, darin `slice-v2-faenger` und `slice-handbuch-telemetrie`). Belege: Review-Report `2026-12-01-slice-v2-rundlauf-review` (0 HIGH, 2 MEDIUM, 2 LOW, 2 INFO), Verifikations-Report `2026-12-01-slice-v2-rundlauf-verifikation` auf `c745de5d` (die drei Liefer-Punkte erfüllt, Rundlauf-Kriterium der [Welle](../welle-odata-v2.md) belegt, F-1 bis F-4 und F-6 geschlossen; 0 HIGH und MEDIUM, 1 LOW, 3 INFO). Auf dem vereinigten Stand fuhr der Planner `make handbuch-check` und `make katalog-check` (beide `ok`), `make docs-check`, `make zeichen-check` und `make groessenmarke`. Nicht gefahren: `make gates` auf dem vereinigten Stand (Integrationsschritt, Übergangsregeln Nr. 5) und `make gegenproben` (Nr. 2; Closure-Trigger der Welle).

**Gegenstand:** geliefert. Der Rundlauf V2 (B01 bis B19), der Referenzdienst V2, das Kapitel zu V2 mit dem gebundenen Beispiel (B20) und die Sendungen 1 bis 5. Kein Produktcode geändert. Abweichungen von der Tabelle stehen in §3 (*Umsetzung*). Ein Bericht des Implementers liegt nicht im Repo; seine Belege sind die Tabellen in §3.

**Nicht erfüllt, mit eigenem Slice:** am Funktionsimport eines V2-Service ist `LH-FA-17` Negative nicht erfüllt ([slice-v2-funktionsimport](../in-progress/slice-v2-funktionsimport.md)); die Adresse in `__metadata.uri` bei `Edm.Guid` und `Edm.DateTime` ist nicht lesbar ([slice-v2-adresse-schluessel](../done/slice-v2-adresse-schluessel.md)); die Fehlerform von OData V2 ist nicht geliefert ([slice-v2-fehlerobjekt](../in-progress/slice-v2-fehlerobjekt.md)).

**Hinweise der Verifikation:** V-1 (Navigation ohne Fänger am Rundlauf) als akzeptiertes Negativ in §3. V-2 (`SPEC-177` fehlt im Kopf) nachgetragen. V-3 (Häkchen, §7, Ausgänge) mit dieser Closure erfüllt. V-4 (vereinigter Stand ungeprüft): Handbuch- und Kataloge-Gate hier gefahren, `make gates` bleibt beim Integrationsschritt.

**Größen** (`SPEC-128` Nr. 9), Messpunkt *Ende*: `zeilen=20 nebenlaeufig=1 fakes=2 produktcode=0 schaetzung=2005 marke=2800 messung=2042`, Produktcode von Hand 0. Auslastung 0,73, Ende ÷ *S* = 1,02; keine Meldung an den Architect. Marke nicht verändert.

**Was nicht gedeckt ist:** das akzeptierte Negativ der Literale und das der Navigation (§3); ein Zustand, den allein der Schreiber von V2 zwischen gleichen Anfragen teilt, hat am Binary keine sichtbare Wirkung und fällt allein dem Detektor auf (Review F-5: 17 von 20 Prozessen); die Stufen `build`, `lint`, `groessenmarke` und `zeichen` kamen im Lauf des Verifiers aus dem Cache.

**Risiko-Ausgänge (§6):** je Zeile im Plan selbst. Eingetreten sind die Befunde am Produkt (drei Folge-Slices, oben) und zwei Zeilen ohne Folge-Slice (Kapitel gegen Test, ungenanntes Verhalten); weiter offen sind zwei (Laufzeit gegen die Fristen; Zeile *Stand* von `SPEC-200`, Adresse: der Orchestrator beim Zusammenführen); die übrigen sind entfallen.

**Steering-Loop-Einträge:**

- Lerneintrag, neuer Sensor (Tests in `make test`, keine Regel, kein `liegt in`): der Rundlauf V2 am gebauten Dienst mit einem Referenzdienst aus festen Bytes (B01 bis B19, `TestV2LiteralFormen`, `TestV2Abdeckung`, `TestV2AdresseOhnePraefix`, `TestV2OrakelOhneCode`).
- Lerneintrag, gezählt: Erst der Durchgang vom Aufzeichnen bis zur Antwort, zusammen mit dem Aufschreiben für den Anwender, zeigte drei nicht erfüllte Zusagen (Adresse, Funktionsimport, Fehlerform) und zwei zu weite Vertragssätze (Atom, `ODR-E6006`). Die Tests je Paket der Geber waren grün: sie führten die Adresse nicht gegen den URL-Leser, und keine Fixture trug einen Funktionsimport oder eine Antwort in Atom. Evidenz im Register; keine neue Regel mit diesem Slice.
- Lerneintrag, Spec-Lücke geschlossen: `LH-FA-17` Negative nennt keinen Code für den Kompatibilitätsfehler; die Spezifikation verengte ihn auf `ODR-E6006`, `SPEC-174` *Begriff* und Nr. 8 führen jetzt beide Codes (Review F-2).

**Finding-Klassen des Reviews:** Fänger führt nur eine Form der Eingabe · Begriff des höheren Stratums im niedrigeren verengt · Berichtigung erreicht nicht jede Stelle · Kommentar nennt mehr als der Test · Wirkungs-Fänger blind bei gleichen Antworten · Modus der Option nicht an der Version geführt.

**Register:** je eine Datei `evidence/slice-v2-rundlauf.md` zu `BEO-REPO/vertrag-sagt-mehr-zu-als-ein-gate-prueft` (F-1, F-6, V-1), `BEO-REPO/berichtigung-erreicht-nicht-jede-stelle` (F-3, Zeile *Stand*), `BEO-REPO/kommentar-nennt-mehr-elemente-als-der-test-prueft` (F-4), `BEO-REPO/gegenprobe-haengt-an-der-laufzeit-des-produkts` (Risiko weiter offen), `BEO-REPO/schreiber-und-leser-nicht-als-paar-geprueft` (Adresse), `BEO-REPO/luecke-gegen-die-anforderung-erst-beim-beschreiben-gefunden` (Funktionsimport; 2×), `BEO-REPO/spezifikation-verbietet-den-antworttyp-die-sie-selbst-nennt` (Atom; 3×) und neu `BEO-REPO/begriff-des-hoeheren-stratums-im-niedrigeren-verengt` (F-2; 1×). `BEO-REPO/spezifikation-verbietet-den-antworttyp-die-sie-selbst-nennt` erreicht damit die Schwelle ohne zugewiesenen Ausgang; Adresse: Lese-Schritt der nächsten Welle-Closure (die Frage der Verkörperung geht dort an den User).

**Drei Paarungen:** Anker (kein Feld `liegt in`, nichts verkörpert) · Folge-Slice (`slice-v2-adresse-schluessel`, `slice-v2-funktionsimport` und `slice-v2-fehlerobjekt` liegen in `open/`, jeder führt seine Sendung in §1) · Register (jede in §7 genannte Kennung `BEO-REPO/<slug>` existiert als Verzeichnis mit nicht leerem `evidence/`) — die nächste Welle-Closure prüft die Paarungen erneut.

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

**Vorgelagert — offene Beobachtungen sichten:** Register beim Start gesichtet (2026-12-01; die Zähler in §6 sind die der Anlage). Einschlägig (Zähler: die Dateien unter `evidence/`): `BEO-REPO/gegenprobe-haengt-an-der-laufzeit-des-produkts` (7×, geplant in `slice-coverage-gate`) für den Rundlauf; `BEO-REPO/hilfe-ersetzt-argument-verdeckt-eigenschaften` (4×, verkörpert) für die Fakes; `BEO-REPO/fixture-gleicht-dem-wert-der-mutation` (18×, verkörpert) für das Orakel; `BEO-REPO/nebenlaeufiger-lauf-nur-im-glueck-gruen` (27×) und `BEO-REPO/rate-ohne-detektor-schwankt-mit-der-last` (15×, beide verkörpert) für B18; `BEO-REPO/vertrag-sagt-mehr-zu-als-ein-gate-prueft` (99×, verkörpert) für das Kapitel und den Widerspruch zum Atom-Austausch; `BEO-REPO/berichtigung-erreicht-nicht-jede-stelle` (69×) für dessen Berichtigung; `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (7×, offen, Schwelle erreicht, Ausgang beim Lese-Schritt der nächsten Welle-Closure) für das Kapitel; `BEO-REPO/werkzeug-eingabe-setzt-escape-in-zeichen-um` (5×) für die Bytes der Fixture und die Beispiel-Datei; `BEO-REPO/betriebsregel-fuer-repo-dateien-verletzt` (25×, verkörpert) für die Betriebsregel; `BEO-REPO/quelltext-suche-erkennt-nur-den-ueblichen-importnamen` (1×, offen) für B19; `BEO-REPO/bedingter-blockpfad-zaehlt-fremde-zeilen` (7×, geplant in `slice-groessenmarke-blockpfad`) für den Block (Dateien einzeln, keine fremden Zeilen). Die offenen Einträge ab 3× sind benannt; keiner braucht einen eigenen Slice dieser Welle.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
