# Slice slice-handbuch-telemetrie: Kapitel zu den Logzeilen des Prozesses mit gebundenen Beispielen und die Maske unbestimmter Felder im Beispiel-Format

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-benutzerhandbuch](../welle-benutzerhandbuch.md) (Zuordnung des Planners, 2026-11-21, nach dem Muster von `slice-handbuch-mock`: ein Kettenslice der Gate-Kette würde die Closure von [welle-betrieb](../done/welle-betrieb/welle-betrieb.md) an die Kette hängen, siehe §6).

**Bezug:** `LH-QA-05` (diagnostischer Kontext der Meldungen), `LH-QA-04` (keine Geheimnisse in regulären Logs), `LH-RB-04` (dokumentierte Schutzmaßnahmen), `LH-RB-01` (Ist-Zustand des Handbuchs), [ADR-0004](../../adr/0004-vertraege-der-harness-werkzeuge-im-ordner-harness.md), [ADR-0005](../../adr/0005-gegenproben-ausserhalb-der-gate-kette.md)

**Berührte Spec-Stellen:** `SPEC-138` (Signalverhalten des Dauerlaufs) · `SPEC-200` Nr. 1 (K1), 6 b, 6 d, 6 e, 7 c, 7 d, 7 f bis h, 13 c, 14 i bis m, Gegenprobe H12 bis H16 (`harness/vertraege/SPEC-200-handbuch.md`) · `SPEC-102` (Fälle H12 bis H16, Nummern bei der Lieferung) · `SPEC-139` Nr. 9 (Warnung zum Upstream) · `SPEC-231` Nr. 1, 2, 3, 6, 7 (Zeile, Zeit, Span-Zeile, Verdrahtung) · `SPEC-232` Nr. 2 (sensible Inhalte) · `SPEC-026` bis `SPEC-030` und `SPEC-290` (Spans) · `SPEC-139` Nr. 8 und 13 d (Zeilen des Starts, sichtbar am Binary) · `SPEC-129` Nr. 13 (Einträge des Dienstes `workspace`) · `SPEC-294` Nr. 2 (welche Anfrage den Gesamtspan trägt) · `SPEC-299` Nr. 8 d (Warnung des Admin-Listeners im Weg Klartext) · `SPEC-110` Nr. 7 (Port 0 in der Umgebung ungültig) · `SPEC-201` (Kataloge: kein Eintrag erwartet).
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie.

**Verantwortlich:** pt9912 (Zweig `slice-handbuch-telemetrie`)

**Autor:** pt9912 (Planner). **Datum:** 2026-11-21.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Das Handbuch beschreibt in einem Kapitel *Logzeilen*, was das Binary während `start` auf die Fehlerausgabe schreibt: die Form der JSON-Zeile (Felder und ihre Reihenfolge), die Zeile eines Spans je Anfrage, die Zeilen des Starts, die Senke (Fehlerausgabe, die Standardausgabe bleibt leer) und was nie in eine Zeile gelangt (Query-Literale, Bodies, Header-Werte, Geheimnisse). Jede dieser Aussagen steht als gebundenes Beispiel (`SPEC-200` Nr. 1). Dafür erweitert der Slice den Vertrag `SPEC-200` und das Werkzeug `pruefung handbuch` um einen Lauf, der den Dauerlauf mit einem Signal beendet, um Anfragen an den Listener im Beispiel-Format und um die Maske der Felder, die kein Lauf gleich schreibt (Zeitstempel und Dauer; die Kennung des Spans ist je Prozess ein Zähler und bleibt bytegleich, `SPEC-200` Nr. 7 h). Form der JSON-Zeile, Felder und Reihenfolge sagt das Kapitel nur an der Zeile, die ein Beispiel zeigt (Span-Zeile). Die Umgebung im Beispiel-Format liefert `slice-handbuch-mock` (`SPEC-200` Nr. 6 a, 7 b).

**Übernimmt (Entscheidung des Users vom 2026-11-21 und Sendung von `slice-telemetry-einbau-mock`, `slice-telemetry-einbau-mock-mutation` und `slice-telemetry-einbau-gateway` (nach dem Schnitt vom 2026-11-22 dessen Teile 1 und 3, `slice-telemetry-einbau-gateway` und `slice-telemetry-einbau-record`; Teil 2, `slice-telemetry-einbau-replay`, schließt es ebenfalls aus), Geber der Reihe nach; `AGENTS.md` §3.13):** das Handbuch-Kapitel zu den Logzeilen des Prozesses (Zeile des Spans je Anfrage, JSON-Zeilen der Einträge der Dienste). Die Geber haben das Kapitel ausgeschlossen, weil ein Verhalten im Handbuch nur als gebundenes Beispiel steht (`SPEC-200` Nr. 1) und das Beispiel-Format keine Anfrage an den Listener kennt (`SPEC-200` Nr. 6 d, 7 b); die Frage stand bei `welle-betrieb` §5, Punkt c, und ist entschieden: eigener Slice, dieser. Gelesen am 2026-11-21, `AGENTS.md` §3.13: kein Ausschluss eines Nachbarn trifft die Sendung. `slice-handbuch-mock` §1 schließt „Telemetrie“ unter den Kapiteln der Folgewellen aus und trägt dort jetzt diesen Slice als Nehmer; `slice-handbuch-abnahme` §1 schließt Kapitel über Hybrid und Admin-API aus, nicht Logzeilen, und sein Probelauf prüft, was das Handbuch bei der Closure sagt; `welle-benutzerhandbuch` §6 führte Telemetrie unter den Folgewellen und nimmt sie seit demselben Commit aus (§4 und §6 dort).

**Übernimmt (Geber `slice-handbuch-mock`; Entscheidung zum Schnitt des Orchestrators nach der Empfehlung des Planners, 2026-11-30, `AGENTS.md` §3.13):** (a) den Lauf, der den Dauerlauf mit einem Signal beendet (Sendung von `slice-bootstrap-m3` über den Geber; `SPEC-200` Nr. 6 d, 7 c; `SPEC-138`), und (b) Anfragen an den Listener im Beispiel-Format (`SPEC-200` Nr. 6 d, 7 b). Grund beim Geber: ein gelungener Start schreibt eine Zeile mit Zeitstempel, ein Signal-Lauf ist ohne die Maske dieses Slice nicht ausdrückbar; die Beispiele des Gebers enden von selbst und brauchen beides nicht. Nicht mitgesendet ist das gebundene Beispiel zu `ETAG_ENABLED`: es bräuchte eine importierte Baseline und damit einen Upstream (beim Geber als akzeptiertes Negativ). Gelesen: kein Punkt unter *Ausdrücklich NICHT* trifft die Sendung.

**Übernimmt (Geber `slice-handbuch-mock`, Closure, 2026-12-01, `AGENTS.md` §3.13):** den zeitabhängigen Test `TestHandbuchZeitgrenzeUndWarten` (`tools/pruefung/handbuch_runde6_test.go`). Er verlangt je Zelle eine Dauer in einem Fenster von 0,65 s bei 16 parallelen Fällen; in einem Mutationslauf des Gebers war `B1/K1/version` rot, in der Nullprobe und in den Läufen des Verifiers nicht, die Ursache ist nicht gemessen. Grund beim Geber: er ändert weder die Zeitgrenze noch den Test; dieser Slice ändert im selben Programm den Lauf des Binary und sein Ende (Signal). Pflicht: die Rate des Rot mit Last des Hosts und Messendem messen und den Test so ändern, dass er nicht an der Last hängt, oder ihn mit Maß und Folge als akzeptiertes Negativ in §3 führen (`AGENTS.md` §3.10, §3.15). Gelesen: kein Punkt unter *Ausdrücklich NICHT* trifft die Sendung.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Die Umgebung im Beispiel-Format — `slice-handbuch-mock` (Sendung von `slice-bootstrap-m3`); sie ist Bedingung dieses Slice (§4), er ändert ihre Form nur, soweit eine Anfrage sie braucht (Architect). Beide Erweiterungen am selben Vertrag in zwei Slices zugleich zu führen, hieße zwei Besitzer der Gate-Kette (Nr. 7 der Übergangsregeln).
- Gebundene Beispiele der Zeile von `odata.mock.query` und `odata.workspace.mutation` und der Einträge des Dienstes `workspace` — nicht belegbar, solange ein Beispiel keinen Workspace herstellt: Ein Workspace entsteht über die Admin-Schnittstelle aus einer Baseline, und die Baseline entsteht nach dem Handbuch (Kapitel *Aufzeichnen und Wiedergeben*, Abschnitt *Rundlauf*) aus dem Import einer Session, die gegen den Upstream aufgezeichnet ist; das Beispiel-Format kennt weder Upstream noch eine Folge von Starts (`SPEC-200` Nr. 6 d, 7 b). Ein Span des Mock-Dienstes trägt nur eine Anfrage mit gefundenem Workspace (`SPEC-290` Nr. 2 und 3 a), die Einträge des Dienstes `workspace` nur ein Fehler der Bereinigung nach dem Löschen (`SPEC-129` Nr. 13). Das Kapitel sagt diese Zeilen nicht (`SPEC-200` Nr. 1); die Frage, wie sie später belegt werden, steht in §6 mit Adresse User.
- Spans `odata.record.capture` und `odata.replay.match` und die Einträge `capture`, `upstream` und `ablage` des Record-Dienstes als Beispiel — sie brauchen einen Upstream, eine offene Session oder importierte Austausche; das Format kennt weder Netz noch Upstream (`SPEC-200` Nr. 7 b; `slice-handbuch-mock` §1 schließt beides ebenfalls aus). Der Gesamtspan `odata.gateway.request` trägt jeden Modus und braucht keines von beiden.
- Span und Zähler des Hybrid-Fallbacks — das Binary schreibt sie seit [slice-telemetry-einbau-hybrid](../done/welle-betrieb/slice-telemetry-einbau-hybrid.md) (`welle-betrieb` §5, Punkt b; Entscheidung des Users vom 2026-11-23); die Zeile braucht einen Upstream oder importierte Austausche und ist als gebundenes Beispiel nicht erreichbar (`SPEC-200` Nr. 7 b), das Kapitel sagt sie nicht (`SPEC-200` Nr. 1).
- Metriken, ihr Abruf und der Export von Spans — nicht Teil der Logzeilen: Einen Endpunkt oder ein Format für einen Collector gibt es nicht (`SPEC-230`), und die Zähler je Fehlercode liest allein die Diagnose der Admin-Schnittstelle (`SPEC-236` Nr. 7), die im Kapitel *Admin-Schnittstelle* steht.
- Die Auswertung der Span-Zeile durch den Lasttest — `slice-lasttest`; ein Werkzeug außerhalb des Binary.
- Der Probelauf durch eine Rolle ohne Vorwissen — `slice-handbuch-abnahme`, in der Reihenfolge nach diesem Slice (`welle-benutzerhandbuch` §5).
- Eine Einstellung für Stufe, Format oder Senke der Zeile — es gibt keine (`SPEC-231` Nr. 7); das Kapitel sagt, was die Beispiele zeigen, und führt keinen Schlüssel ein.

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

- [ ] `SPEC-200` und `pruefung handbuch` kennen einen Lauf, der den Dauerlauf mit einem Signal beendet, Anfragen an den Listener im Beispiel-Format und eine Maske für die Felder der Zeile, die kein Lauf gleich schreibt, und vergleichen die Fehlerausgabe damit (Vertrag vom Architect vor dem Code; Tabelle *Zusage · Fänger* in §3, Raster in §6); die Gegenproben zu `pruefung` fangen je Zusage eine Mutation; `TestHandbuchZeitgrenzeUndWarten` ist nach der Pflicht aus §1 behandelt (`LH-QA-05`).
- [ ] Kapitel *Logzeilen* im Handbuch mit gebundenen Beispielen (Ist-Zustand, je Beispiel eine Datei gegen das gebaute Binary in der Stufe `handbuch`): Form der Zeile, die Zeile des Gesamtspans einer Anfrage, die Zeilen des Starts, die Senke (Standardausgabe leer) und ein Beispiel, dessen Anfrage ein Query-Literal und einen Header-Wert trägt, die in der Zeile fehlen; Aussagen ohne Beispiel stehen nicht im Kapitel (`LH-QA-05`, `LH-QA-04`, `LH-RB-04`). Das Kapitel führt keinen Fehlercode, Schlüssel oder Kommando ein, `make katalog-check` bleibt grün.
- [ ] `make gates` grün, `make gegenproben` grün.
- [ ] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [ ] Doku-Update: Handbuch ist das Update; Kopf (Stand, Software-Version) nachgezogen; es entsteht kein Änderungsverlauf (`welle-benutzerhandbuch` §1).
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
| `harness/vertraege/SPEC-200-handbuch.md` | update (Architect, geschrieben) | Abschnitt `--- Ablauf` (Nr. 6 e), Lauf, Anfragen, Maske (Nr. 7 f bis h), Negative (Nr. 14 j bis m), Fälle H12 bis H16; mit der Lieferung zieht der Implementer die Zeile **Stand** nach |
| `tools/pruefung/` (`handbuch_beispiel.go` und eine neue Datei für Ablauf und Maske, samt Tests) | update, neu | Format lesen, Lauf mit Signal und Anfragen, Maske vor dem Vergleich; ohne Abschnitt `--- Ablauf` bleiben Lesen, Lauf und Vergleich unverändert |
| `tools/pruefung/handbuch_runde6_test.go` (`TestHandbuchZeitgrenzeUndWarten`) | update | `t.Parallel()` im Test entfällt; Zellen, Fenster und Schranken bleiben (Absatz *Zeittest* unten) |
| `tools/gegenproben/` (`handbuch.go`; Ersatz-Binary mit Listener für H15, H16), `harness/vertraege/SPEC-102-gegenproben.md`, `harness/gegenproben.stempel` | update | Fälle H12 bis H16 (Nr. 7 der Übergangsregeln: Kettenpfade); der Stempel wird im Zweig nicht committet (Übergangsregeln Nr. 2) |
| `docs/user/benutzerhandbuch.md`, `docs/user/beispiele/` | update, neu | Kapitel *Logzeilen* mit den vier Beispielen unten |

`Dockerfile`, `Makefile`, `harness/mk` und `.dockerignore` bleiben unverändert: Die Stufe `handbuch` läuft mit `--network=none` und hat die Schleife (Annahme aus den Tests des Root, die dort in der Stufe `test` auf `127.0.0.1` lauschen; der Implementer belegt es mit dem ersten Lauf).

Die Tabelle *Zusage · Fänger* (`AGENTS.md` §3.15) und das Raster *Operation × Argumentart* in §6 (`AGENTS.md` §3.16) entstehen mit der Erweiterung von `SPEC-200` **vor** dem ersten Code-Commit (`AGENTS.md` §3.12), im Zweig des Slice nach dem Start (§4); die Randformen entscheidet der Architect, nicht der Implementer.

**Aufträge an den Architect:**

1. **Maske.** Welche Felder die Prüfung maskiert und wie das Beispiel sie schreibt (Menge aus dem Wortlaut von `SPEC-231` Nr. 1, 2, 3 und 6: `timestamp` und `duration_ms` der JSON-Zeile, `span_id` und `parent_id` der Span-Zeile, `time` der Textzeile des Starts, der Port in `listen`); welche Felder bleiben bytegleich (Name des Spans, `level`, `msg`, `http.request.method`, `http.response.status_code`, `recorder.mode`, `error_code`), damit die Maske das Beispiel nicht wertlos macht; Verhalten bei fehlendem, doppeltem, leerem und fremdem Feld und bei einer Zeile, die kein JSON-Objekt ist. Die Zeilen eines Aufrufers stehen in der Reihenfolge der Aufrufe, die gleichzeitiger Aufrufe nicht (`SPEC-232` Nr. 5 d): das Beispiel stellt seine Anfragen nacheinander, und der Vertrag sagt, was ein Beispiel mit gleichzeitigen Anfragen ist.
2. **Signal und Anfragen an den Listener** (Sendung von `slice-handbuch-mock`, §1). Signal: welches, wann, welche Zeilen und welcher Ausgangswert danach erwartet werden (`SPEC-138` Nr. 5 und 7), Verhalten, wenn der Prozess vorher endet oder nach dem Signal nicht endet. Anfragen: Form im Beispiel (Methode, Pfad mit Query, Header, Body), Zeitpunkt (nach der Zeile `start: bereit`, nie davor), Vergleich der Antwort (gehört die Antwort zum Beispiel oder nur die Fehlerausgabe), Loopback in der Stufe `handbuch` (kein Netz nach außen, kein Mehrprozess-Lauf). Adressen: `start` bindet in jedem Modus neben `LISTEN` den Admin-Listener an `ADMIN_LISTEN` und legt die Token-Datei in `DATA_DIR` an (`SPEC-300`); Port 0 ist in der Umgebung für beide Schlüssel ungültig (`SPEC-110` Nr. 7). Der Vertrag sagt, wer die Ports wählt, wie das Beispiel sie schreibt, was ein belegter Port ist und ob Beispiele nacheinander laufen.
3. **Erreichbarkeit.** Welche Zeilen ein leeres `DATA_DIR` ohne Upstream erzeugt: der Gesamtspan einer Anfrage ohne Workspace-Header (`ODR-E5003`) und einer mit unbekanntem Workspace (`ODR-E7001`) in `mock` und `hybrid`, die Zeilen des Starts; ob `slice-telemetry-einbau-gateway` den Gesamtspan auch für abgewiesene Anfragen schreibt (sein Ziel nennt „jeden Request“); welche Zeile in `replay` und `record` ohne Session oder Upstream entsteht. Nur die Zeilen, die ein Beispiel erreicht, stehen im Kapitel. Nach dem Wortlaut von `SPEC-294` Nr. 2 trägt jede Anfrage, die den Handler erreicht, den Gesamtspan, auch mit Fehlerobjekt; am Binary ist das beim Start nicht gemessen.
4. **Aussagen ohne Beispiel.** Welche Aussagen des Kapitels der Klasse K1 angehören (Beispiel nötig) und welche K6 (Aufbau, kein Lauf); für „keine Einstellung für Stufe, Format und Senke“ und „unterhalb von INFO nichts“ (`SPEC-231` Nr. 2, 7) die Entscheidung, ob sie als akzeptiertes Negativ in `SPEC-200` Nr. 14 b stehen oder im Kapitel entfallen.
5. **Zeilen des Starts.** Ob die Textzeilen `start: bereit` und die Warnung zur abgeschalteten Prüfung des Zertifikats (`SPEC-139` Nr. 8) zum Kapitel gehören (sie stehen auf demselben Strom in einer anderen Form als die JSON-Zeile) und ob das Beispiel des Modus `hybrid` den Satz zur Warnung im Abschnitt *Modus hybrid* belegt oder dieser Satz unberührt bleibt. Ebenso die Warnung des Admin-Listeners im Weg Klartext (`SPEC-299` Nr. 8 d). Der Text der Zeile `start: bereit` ist nach `SPEC-139` Nr. 8 kein Vertrag: Der Architect entscheidet, ob ein gebundenes Beispiel ihn trägt und was das für die Zusage heißt.
6. **Tabelle, Raster, Gegenproben, erwartete Größe** (Code samt Tests, auch die Änderung an `TestHandbuchZeitgrenzeUndWarten`) für die Marke des Planners (`SPEC-128` Nr. 1; Handbuch und Vertrag zählen nicht, `SPEC-128` Nr. 3 m), je Teil der Naht aus §4 getrennt, damit der Planner den Schnitt vor dem Code entscheiden kann.

**Entscheidungen des Architect** (2026-12-01, zu den Aufträgen; die Regeln stehen in `SPEC-200`, nicht hier). Entscheidungs-Bezug bestätigt: [ADR-0004](../../adr/0004-vertraege-der-harness-werkzeuge-im-ordner-harness.md) und [ADR-0005](../../adr/0005-gegenproben-ausserhalb-der-gate-kette.md) tragen den Plan; keine Folge-ADR. Kein Gate wird gelockert: Dateien ohne `--- Ablauf` bleiben bytegleich verglichen; die Maske gilt allein für die neue Klasse von Beispielen, die bisher nicht ausdrückbar war, auf zwei Werten der Uhr mit Formprüfung (`AGENTS.md` §3.6). Keine Änderung an `spec/`.

1. **Maske** (Nr. 7 h): allein `time` der Textzeile, `timestamp` und `duration_ms` der Span-Zeile. `span_id`, `parent_id` und der Port bleiben bytegleich (Zähler je Prozess; Port steht in der Datei). Anfragen nur nacheinander (Nr. 7 g).
2. **Signal, Anfragen, Ports** (Nr. 6 e, 7 f, 7 g): `signal SIGTERM|SIGINT` als Pflicht; die Anfrage nennt die volle URL auf `127.0.0.1`, die Ports sind die Vorgaben des Binary oder stehen als `-e` in der Kopfzeile, nie Port 0; die Beispiele laufen nacheinander. Die Antwort wird nicht verglichen.
3. **Erreichbarkeit:** Der Gesamtspan entsteht für jede Anfrage, auch die abgewiesene (`SPEC-294` Nr. 2; im Code beginnt der Span in `httpodata` vor jeder Prüfung); am gebauten Binary ist das noch nicht gelaufen, den Beleg liefert das erste Beispiel. Die Menge A bis C trifft keine der erwarteten Zeilen (Augenschein; `make handbuch-check` urteilt).
4. **Aussagen ohne Beispiel:** „keine Einstellung für Stufe, Format und Senke“ und „unterhalb von INFO nichts“ stehen nicht im Kapitel; kein eigenes Negativ, `SPEC-200` Nr. 14 b trägt Prosa schon. K6 sind allein die Erklärung der Platzhalter, des Abschnitts `--- Ablauf` und der Hinweise auf andere Kapitel. Das Kapitel verallgemeinert nicht über die gezeigten Zeilen hinaus („die Zeile dieser Anfrage trägt nicht …“).
5. **Zeilen des Starts:** `start: bereit` und beide Warnungen gehören ins Kapitel; der Text ohne Zusage darf gebunden werden (Nr. 7 h, *Text ohne Zusage des Produkts*). Der Satz zur Warnung im Abschnitt *Modus hybrid* und der Absatz *Warnung ohne TLS* bleiben unverändert.

**Beispiele des Kapitels** (Dateinamen wählt der Implementer):

| Beispiel | Kopfzeile (`-e`), Ablauf | zeigt | Teil |
|---|---|---|---|
| Start | `MODE=mock`; `signal SIGTERM` | Textzeile `start: bereit`, Standardausgabe leer, Ausgangswert 0 | 1 |
| Warnung zum Upstream | `MODE=hybrid`, `HYBRID_FALLBACK=enabled`, `UPSTREAM_URL=http://upstream.example`, `FALLBACK_ALLOW_HOSTS=upstream.example`, `UPSTREAM_TLS_INSECURE_SKIP_VERIFY=true`; `signal SIGTERM` | Warnung vor `start: bereit` | 1 |
| Warnung Admin-Listener | `MODE=mock`, `ADMIN_LISTEN=0.0.0.0:8081`, `ADMIN_ALLOW_PLAINTEXT=true`; `signal SIGTERM` | Warnung vor `start: bereit` | 1 |
| Anfrage | `MODE=mock`; `anfrage` mit Query-Literal, `header` mit Geheimnis, `body` mit Geheimnis (`POST`), ohne Workspace-Header; `signal SIGTERM` | Span-Zeile des Gesamtspans, ohne Literal, Header-Wert und Body | 2 |

**Zeittest** (`TestHandbuchZeitgrenzeUndWarten`): Der Test erzeugt mit 16 parallelen Fällen selbst Last, gegen die seine obere Schranke (Erwartung plus 0,6 s) steht. Entscheidung: die Fälle laufen nacheinander (`t.Parallel()` entfällt, rund 28 s statt rund 3 s, nur bei neuem Stand von `pruefung`); die Schranken bleiben, damit kein Fänger verloren geht (eine weitere obere Schranke ließe eine längere Frist auf offene Ströme durch). Der Implementer misst die Rate des Rot vorher und nachher mit Last und Messendem, sucht die Form in weiteren Tests von `pruefung` (`BEO-REPO/form-eines-behobenen-flackerns-steht-in-weiteren-tests`) und führt hier ein verbleibendes Rot als akzeptiertes Negativ: Eine Uhr-Schranke bleibt von fremder Last abhängig; Folge: ein Rot der Stufe `pruefung`, das ein zweiter Lauf nicht zeigt.

**Tabelle *Zusage · Fänger*** (`AGENTS.md` §3.15; Teil 1 sind die Zeilen 1 bis 15, Teil 2 die Zeilen 16 bis 25 nach der Naht in §4. „Test“ ist ein Test in `tools/pruefung` mit einem Ersatz-Binary; der Implementer trägt Testnamen, Mutationen und Raten mit Zahl der Prozesse und Messendem in einen Absatz darunter ein, `AGENTS.md` §3.10):

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| 1 | `--- Ablauf` nur unmittelbar nach der Kopfzeile, höchstens einmal; ohne ihn unverändert (`SPEC-200` Nr. 6 b, 6 e) | Test: Stellen vor und in jedem Abschnitt, doppelt; die vorhandenen Tests des Formats | Zeile an jeder Stelle angenommen | andere |
| 2 | genau eine Signalzeile, zuletzt, `SIGTERM` oder `SIGINT` (6 e) | Test: Schleife fehlt, doppelt, nicht zuletzt, ohne Wert, `SIGKILL`, zwei Leerzeichen, leere Zeile, fremdes Schlüsselwort, leerer Abschnitt | letzte Zeile nicht geprüft | andere |
| 3 | erwartete Fehlerausgabe beginnt mit einer `time=`-Zeile (6 e) | Test: leer, nur JSON, `time=` erst in Zeile 2 | Bedingung entfernt | andere |
| 4 | keine Aktion vor *k* vollständigen `time=`-Zeilen, *k* = 1 und 2 (7 f) | Test: das Ersatz-Binary schreibt die zweite Zeile verzögert und hält fest, ob die zweite beim Signal geschrieben war; eine Zeile ohne `\n` zählt nicht; H12 | wartet auf eine Zeile statt *k* | nebenläufig |
| 5 | genau das genannte Signal, genau einmal, an den Prozess (7 f) | Test: das Ersatz-Binary hält Art und Zahl fest, je Signal ein Fall; H12 | immer `SIGTERM`; `Kill` | nebenläufig |
| 6 | Ende vor der Bereitschaft: allein `Ablauf gescheitert: Bereitschaft`, kein Vergleich (7 f) | Test: Ende ohne Zeile, mit einer von zwei, mit Zeile ohne `time=` | Ende als erfüllte Bereitschaft | nebenläufig |
| 7 | Zeitgrenze über den ganzen Lauf, Befund allein, Prozess beendet (7 f) | Test: nie bereit; ignoriert das Signal; Prozess danach nicht mehr da | Grenze erst ab Signal; kein `Kill` | nebenläufig |
| 8 | nach dem Ende Vergleich beider Ströme und des Ausgangswerts (7 d, 7 f), auch Zeilen nach dem Signal | Test: Zeile nach dem Signal zusätzlich, Standardausgabe nicht leer, Exit 1, Tod durch Signal | Vergleich mit dem Stand beim Signal | andere |
| 9 | M1 nur am Zeilenanfang und nur in der Form (7 h) | Test: je Stelle der Form eine Abweichung, 2 und 4 Nachkommastellen, Offset statt `Z`, `time=` mitten in der Zeile, leer, fehlt; H14 | Form `time=\S+` | andere |
| 10 | Platzhalter in der Ausgabe ist ein Befund (7 h) | Test: `<ZEIT>` und `<DAUER>`, auch in sonst gleicher Zeile | Prüfung entfernt | andere |
| 11 | Maske nur in der Fehlerausgabe und nur mit `--- Ablauf` (7 h) | Test: Zeit auf der Standardausgabe rot; Datei ohne Ablauf mit Platzhalter und echter Zeit rot | Maske für jede Datei | andere |
| 12 | alle anderen Bytes bytegleich (7 h) | Test: Stufe, Text, Adresse in `listen`, Attribut abweichend; H13 | ganze Zeile nach der Zeit ignoriert | andere |
| 13 | Negativ: der Wert unter der Maske ist ungeprüft (14 j) | keiner; Grund und Folge dort | — | andere |
| 14 | Negativ: Selbstende vor dem Signal (14 k) | keiner; Grund und Folge dort | — | andere |
| 15 | Negativ: Bereitschaftszeile nicht erkannt (14 l) | keiner; der Reviewer liest die Beispiele | — | andere |
| 16 | `anfrage`: sechs Methoden, URL-Form (6 e) | Test: je Methode; je Teil der URL eine Abweichung, Port 0, 1, 65535, 65536, führende Null, `#`, anderer Host, `https` | Host nicht geprüft | andere |
| 17 | `header`, `body`: Stellung, Zahl, Alphabet, gesperrte Namen (6 e) | Test: Schleife je Regel, die vier Namen in zwei Schreibweisen | gesperrter Name angenommen | andere |
| 18 | Anfrage byte-gleich, Methode, Target, Header in Reihenfolge, Body, sonst keine Header außer den genannten (7 g) | Test: der Ersatz-Dienst hält die rohen Bytes fest; Target mit `%27`, `'`, `%20` | Target neu kodiert; `User-Agent` | andere |
| 19 | nacheinander, nächste erst nach der Antwort, Signal nach der letzten (7 f, 7 g) | Test: der Ersatz-Dienst antwortet verzögert und zählt offene Verbindungen und den Zeitpunkt des Signals; zwei gleiche Anfragen ergeben zwei | Anfragen parallel; Signal vor der Antwort | nebenläufig |
| 20 | Anfrage ohne Antwort: allein `Ablauf gescheitert: Anfrage <n>` (7 f) | Test: kein Listener, Abbruch vor dem Kopf, abgeschnittener Body, an Anfrage 1 und 2 | Fehler verschluckt | nebenläufig |
| 21 | jeder Status zählt, Antwort nicht verglichen, keine Weiterleitung, kein Proxy (7 g) | Test: 200, 400, 500, 302 mit Ziel (Ziel bleibt unberührt) | Status ab 400 als Fehler | andere |
| 22 | M2 nur am Zeilenanfang, nur 9 Nachkommastellen (7 h) | Test: je Abweichung der Form und der Stelle | Form beliebig | andere |
| 23 | M3 nur in der Span-Zeile, mit und ohne `parent_id`, nur in der Form (7 h) | Test: Zeile ohne `ereignis` `span`, `duration_ms` als Attribut an anderer Stelle, 2 Stellen, Exponent, negativ, führende Null | jedes `duration_ms` maskiert | andere |
| 24 | Literal, Header-Wert oder Body in der Zeile, `span_id`, `parent_id`, Attribute sind rot (7 h) | Test: je Abweichung ein Fall; H15, H16 | Rest der Span-Zeile ignoriert | andere |
| 25 | Negativ: Antwort, gleichzeitige Anfragen, Upstream, Bestand nicht ausdrückbar (14 m) | keiner; Grund und Folge dort | — | andere |

**Betriebsregeln für die Rollen dieses Slice:** Dateien des Repos nur mit `Edit` und `Write`, kein `sed -i`, kein Heredoc auf Repo-Dateien (`BEO-REPO/betriebsregel-fuer-repo-dateien-verletzt`). Werte mit Backslash-u-Folge, BOM, NBSP oder Zeichen jenseits von ASCII entstehen aus Bytewerten, die geschriebene Datei wird auf Rohbytes gegengelesen (`AGENTS.md` §3.18); das gilt für die Beispiel-Dateien, deren Zeilen Escape-Folgen tragen können. Docker-Läufe mit `--memory` und wenige parallel; schwere Läufe unter der Sperre und Dateien im Scratchpad nur unter `handbuch-telemetrie-<rolle>/` (Übergangsregeln Nr. 1 und 8).

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`open` → `in-progress`): `slice-handbuch-mock` liegt in `done/` (Umgebung im Beispiel-Format), `slice-telemetry-einbau-gateway` (Gesamtspan jeder Anfrage) und `slice-telemetry-einbau-record` (Einträge der Dienste `record`, `session` und `maintenance` als JSON-Zeile) liegen in `done/` (Teil 1 und Teil 3 des Schnitts vom 2026-11-22; `slice-telemetry-einbau-replay`, Teil 2, ist keine Bedingung), `slice-gegenproben-ohne-export` liegt in `done/` (Vorgänger in der Gate-Kette, Drift-Log der Roadmap, 2026-12-01), kein anderer Slice der Gate-Kette liegt in `in-progress/` (Nr. 7 der Übergangsregeln), und der Architect hat `SPEC-200` erweitert und die Tabelle in §3 sowie das Raster in §6 gefüllt, bevor der erste Code-Commit entsteht. Beim Start liest der Planner §1 *Ausdrücklich NICHT* und die DoD der Nachbarn neu (`AGENTS.md` §3.13) und gleicht die Zeilen der Tabelle unten gegen `main` ab.

**Beim Start geprüft** (Planner, 2026-12-01, `main` `ba72e8d7`):

- Erfüllt: `slice-handbuch-mock` (Merge `dd5fa2ad`) und [slice-gegenproben-ohne-export](../done/slice-gegenproben-ohne-export.md) (Merge `ba72e8d7`) liegen in `done/` und sind in `main`; [slice-telemetry-einbau-gateway](../done/welle-betrieb/slice-telemetry-einbau-gateway.md) und [slice-telemetry-einbau-record](../done/welle-betrieb/slice-telemetry-einbau-record.md) liegen in `done/`. In `in-progress/` liegt kein Slice, die Gate-Kette ist frei.
- `AGENTS.md` §3.13: Die Sendungen in §1 (Kapitel *Logzeilen*; Signal-Lauf und Anfragen; `TestHandbuchZeitgrenzeUndWarten`) stehen; §1 *Ausdrücklich NICHT* und die DoD von `slice-handbuch-abnahme` sind gelesen, kein Punkt trifft sie, und kein weiterer Plan oder Eintrag sendet an diesen Slice.
- Stand seit dem Schreiben des Plans (2026-11-21), in §1, §3 und §6 nachgezogen: `welle-admin-api` ist geschlossen (Admin-Listener in jedem Modus, Diagnose mit Zählern), der Hybrid-Fallback ist verdrahtet. Die Textzeile des Starts entsteht weiter in `src/bootstrap/start.go` (Text-Handler von `slog`).
- Start vor dem Architect: Der Slice geht nach `in-progress/`, der Architect erweitert `SPEC-200` danach im Zweig und vor dem ersten Code-Commit (Übergangsregeln Nr. 3; Anweisung an den Planner). Der Absatz *Start* oben bindet den Architect an den ersten Code-Commit, nicht an den Move.

**Entscheidung (Planner, 2026-11-21): das Kapitel kommt einmal, nach `slice-telemetry-einbau-gateway` und `slice-telemetry-einbau-record`, nicht gestaffelt nach jedem Einbau-Slice.** Welche Zeile des Binary mit welchem Slice sichtbar wird, und ob ein Beispiel sie ohne Workspace und ohne Upstream erreicht:

| Zeile auf der Fehlerausgabe | sichtbar mit | als gebundenes Beispiel erreichbar |
|---|---|---|
| Textzeilen des Starts: `start: bereit`, Warnung bei abgeschalteter Prüfung des Zertifikats, Warnung des Admin-Listeners im Weg Klartext | dem Binary heute | ja (Maske für `time`) |
| Span `odata.mock.query` (`mock`, `hybrid`), Einträge des Dienstes `workspace` | `slice-telemetry-einbau-mock` (`done/`) | nein: nur mit gefundenem Workspace, den kein Kommando des Binary anlegt |
| Span `odata.workspace.mutation` | `slice-telemetry-einbau-mock-mutation` | nein, derselbe Grund |
| Span `odata.gateway.request` (jeder Modus) | `slice-telemetry-einbau-gateway` | ja: eine Anfrage ohne Workspace-Header genügt (Architect bestätigt, Auftrag 3) |
| Spans `odata.record.capture`, `odata.replay.match`, Einträge `capture`, `upstream`, `ablage` und die der Dienste `session` und `maintenance` | `slice-telemetry-einbau-record` (Capture-Span und Einträge), `slice-telemetry-einbau-replay` (Match-Span) | nein: Upstream, offene Session oder importierte Austausche |
| Span und Zähler des Hybrid-Fallbacks | `slice-telemetry-einbau-hybrid` (`done/`) | nein: Upstream oder importierte Austausche |

Gründe für „einmal, danach“: (a) Der Gesamtspan ist die einzige Span-Zeile, die ein Beispiel ohne Workspace erreicht; vor `slice-telemetry-einbau-gateway` zeigte das Kapitel keine Zeile eines Spans. (b) `slice-telemetry-einbau-record` stellt die Einträge der Dienste `record`, `session` und `maintenance` von der Textzeile auf die JSON-Zeile um (`SPEC-231` Nr. 7); ein Kapitel davor beschriebe dieselbe Ausgabe zweimal. (c) Der Slice ändert `tools/pruefung` und die Gegenproben und belegt die Gate-Kette einmal, nicht je Einbau-Slice. `slice-telemetry-einbau-mock-mutation` ist keine Bedingung: Er führt keine neue Form der Zeile ein, und seine Zeile ist nur mit Workspace sichtbar; er liegt in `done/`, am Kapitel ändert das nichts.

**Gate-Kette (Nr. 7 der Übergangsregeln):** Linie C, Kettenslice. Er ändert `tools/` (Programm `pruefung`, Stufe `handbuch`), `tools/gegenproben/` und den Stempel `harness/gegenproben.stempel`, also Pfade aus Nr. 7; er läuft nie zugleich mit einem anderen Kettenslice und liegt in der Reihenfolge von `welle-benutzerhandbuch` §5 nach `slice-handbuch-mock` und vor `slice-handbuch-abnahme`. Ändert der Architect das `Dockerfile` oder `Makefile` zusätzlich, steht das in §3.

**Größenmarke** (`AGENTS.md` §3.14, vorläufig als Prosa, keine Rechnung des Architect, keine Marke): Die Umgebung liegt bei `slice-handbuch-mock`; Signal, Anfragen und Maske samt Gegenproben liegen hier (Entscheidung zum Schnitt, 2026-11-30), die Mock-Zeilen, Upstream-Zeilen und der Hybrid-Fallback sind ausgeschlossen, das Kapitel und der Vertrag zählen nicht (`SPEC-128` Nr. 3 m: `docs/` und `harness/vertraege/` zählen nicht). Ob der Slice unter der Schnittgrenze von `SPEC-128` Nr. 1 (*S* < 2223) bleibt, ist mit dem Signal-Lauf nicht mehr zugesichert: es zeigt erst die Tabelle des Architect; darüber wird vor dem Code an der Naht unten geschnitten. Der Block `groessenmarke` fehlt bewusst; der Planner setzt `basis`, `schaetzung` und `marke` nach `SPEC-128` Nr. 1 aus der Tabelle des Architect in eigenem Commit vor dem ersten Code-Commit (Metrik: Summe aus Einfügungen und Löschungen von `git diff --numstat <Basis>..<letzter Commit des Slice>` über die Pfade des Plans, Tests eingeschlossen). Nebenläufig zählt der Lauf mit Signal und Anfragen, weil das Werkzeug ein Binary startet, anspricht und beendet.

**Angaben des Architect zur Größenmarke** (2026-12-01; Block und Marke setzt der Planner):

| Teil | Zeilen der Tabelle (nebenläufig / andere) | `fakes` | `produktcode` | *S* | *M* |
|---|---|---|---|---|---|
| 1 (Zeilen 1 bis 15) | 4 / 11 | 0 | 200 | 1420 | 2000 |
| 2 (Zeilen 16 bis 25) | 2 / 8 | 1 (Ersatz-Dienst) | 140 | 1150 | 1600 |
| ungeschnitten | 6 / 19 | 1 | 340 | 2570 | 3500 |

Pfade (`pfad`): `tools/pruefung`, `tools/gegenproben`. Ungeschnitten liegt *S* über der Schnittgrenze von `SPEC-128` Nr. 1. **Naht am Code bestätigt:** Teil 1 (Format `--- Ablauf` mit `signal`, Lauf, M1, Platzhalter, H12 bis H14, Zeittest, Beispiele Start und beide Warnungen) ist für sich lieferbar; Teil 2 (`anfrage`, `header`, `body`, M2, M3, H15, H16, Beispiel Anfrage) fügt nur hinzu, erweitert aber dieselben drei Stellen (Leser, Lauf, Maske) und folgt darum erst nach Teil 1 in `done/`, nie neben ihm. Im Teil 1 ist eine Zeile `anfrage` ein Verstoß der Beispiel-Datei.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): nur vor dem Code über der Schnittgrenze nach `SPEC-128` Nr. 1. Die Naht (Planner, 2026-12-01, vom Architect am Code zu bestätigen): Teil 1 liefert Maske und Signal-Lauf samt der Behandlung von `TestHandbuchZeitgrenzeUndWarten` und im Kapitel die Zeilen des Starts und die Senke; Teil 2 liefert die Anfragen an den Listener und im Kapitel den Gesamtspan samt dem Beispiel zu Query-Literal und Header-Wert, nach Teil 1 in `done/`. Die Naht vom 2026-11-21 (Signal-Lauf samt Anfragen gegen die Maske) trägt nicht: Ein Signal-Lauf ist ohne die Maske nicht ausdrückbar (§1, Sendung von `slice-handbuch-mock`), der erste Teil wäre allein nicht lieferbar. Vorab benannter Teil nach dem Code: das Kapitel samt Beispiel-Dateien als eigener Commit nach dem Werkzeug (zählt nicht zur Marke).
- `in-progress` → `open` (blockiert): der Architect findet, dass `slice-telemetry-einbau-gateway` den Gesamtspan für eine abgewiesene Anfrage nicht schreibt (dann erreicht kein Beispiel eine Span-Zeile, Rückgabe an den Planner und den User), oder die Erweiterung lockert ein Gate oder ändert das `Dockerfile`, während ein anderer Kettenslice die Kette hält.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Die DoD ist vollständig, `make gates` und `make gegenproben` sind grün, `make handbuch-check` fährt die Beispiele des Kapitels gegen das gebaute Binary, und je Zusage der Erweiterung ist eine Mutation rot gesehen (`AGENTS.md` §3.10); die Closure-Notiz mit Lerneintrag liegt vor. Der Slice gehört zu `welle-benutzerhandbuch` (Kapitel zu den Logzeilen, Closure-Trigger dort §3) und ist kein Kriterium von `welle-betrieb`.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- Die Erweiterung von `SPEC-200` (Signal, Anfragen, Maske) braucht den Architect vor dem Code; sie ändert `pruefung handbuch`, seine Gegenproben und das Format der Beispiel-Datei und ist keine Entscheidung des Implementers (`AGENTS.md` §3.12) — **Ausgang:** entfallen: `SPEC-200` ist vor dem Code erweitert (§3, *Entscheidungen des Architect*).
- Anfragen an den Listener und der Lauf mit Signal: bei `slice-handbuch-mock` entschieden — **Ausgang:** eingetreten als Sendung an diesen Slice (§1, 2026-11-30); die Prosa-Einordnung der Größe in §4 ist neu gefasst, die Marke setzt der Planner aus der Tabelle des Architect.
- Die Zeilen von `odata.mock.query`, `odata.workspace.mutation` und der Einträge des Dienstes `workspace` bleiben ohne Beispiel, solange kein Beispiel einen Workspace herstellt (§1); das Kapitel sagt sie dann nicht, obwohl das Binary sie schreibt (`welle-betrieb` §5, Punkt c nannte sie ausdrücklich) — **Ausgang:** offen; Adresse: User (Entscheidung: (a) das Kapitel nennt diese Zeilen ohne gebundenes Beispiel mit dem Verweis auf den Weg zum Workspace in den Kapiteln des Handbuchs, soweit `SPEC-200` Nr. 1 eine Aussage ohne Beispiel zulässt (Architect); (b) das Beispiel-Format erhält einen vorbefüllten Zustand von `DATA_DIR`, ein größerer Eingriff in `SPEC-200`; (c) die Zeilen bleiben ohne Kapitel) und Planner (legt einen Folge-Slice erst nach der Entscheidung an; kein Register-Eintrag, weil keine Beobachtung eines Vorgangs, sondern eine Entscheidung). Die frühere Möglichkeit, auf das Kapitel zur Admin-API zu warten, ist überholt: Das Kapitel steht, das Beispiel braucht weiter einen Upstream. Empfehlung des Architect (2026-12-01, keine Entscheidung): (c). (a) lässt `SPEC-200` Nr. 1 nicht zu (Prosa nur, wo ein Vertrag des Produkts ein Kapitel verlangt) und änderte die bindende Regel des Users; (b) braucht einen Bestand aus Datenbank und Blobs oder eine Folge von Starts samt Upstream und Token, für drei Zeilenarten; mit (c) liefert dieser Slice ohne Folge-Slice, und die Frage kommt wieder, wenn ein Betreiber die Zeilen vermisst.
- Der Gesamtspan entsteht nicht für eine abgewiesene Anfrage (ohne Workspace-Header oder mit unbekanntem Workspace), oder `slice-telemetry-einbau-gateway` schreibt ihn anders, als §4 annimmt — **Ausgang:** offen; nach `SPEC-294` Nr. 2 und dem Code entsteht er (§3, Entscheidung 3); den Beleg am Binary liefert das Beispiel *Anfrage*; Adresse: Implementer.
- Die Maske macht das Beispiel wertlos (ein maskiertes Feld, dessen Wert die Aussage trägt, oder eine Maske, die jede Zeile gleich macht) — `BEO-REPO/vertrag-sagt-mehr-zu-als-ein-gate-prueft`, `verkörpert` in `AGENTS.md` §3.15 — **Ausgang:** offen; Fänger: Tabelle *Zusage · Fänger* mit je einer Mutation je maskiertem Feld und je Feld, das bytegleich bleibt.
- Zeilen gleichzeitiger Aufrufe stehen in unbestimmter Reihenfolge (`SPEC-232` Nr. 5 d); ein Beispiel mit mehreren Anfragen zugleich wäre nicht reproduzierbar (`LH-QA-06`) — **Ausgang:** offen; Adresse: Architect (Auftrag 1: Beispiele stellen ihre Anfragen nacheinander; der Vertrag nennt die Randform). Entschieden: nicht ausdrückbar (`SPEC-200` Nr. 7 g, 14 m).
- Das Handbuch sagt mehr zu, als ein Test prüft: Aussagen über nicht geschriebene Zeilen (Stufen unter INFO, Bodies) lassen sich als Beispiel nicht belegen — **Ausgang:** offen; entschieden: keine solche Aussage (§3, Entscheidung 4); Adresse: Reviewer (liest das Kapitel).
- Zuordnung der Welle: `welle-benutzerhandbuch` statt `welle-betrieb`; `welle-betrieb` §3 verlangt, dass das Handbuch alles abdeckt, was das Binary dieser Welle kann — **Ausgang:** entfallen: entschieden (Planner, 2026-11-21, Muster `slice-handbuch-mock` und `welle-mock`): der Slice ist ein Kettenslice der Linie C und hinge `welle-betrieb` an die Gate-Kette; `welle-betrieb` §3 nennt das Kapitel zu den Logzeilen ausdrücklich nicht als Kriterium (Eintrag im selben Commit); die Zuordnung ändert der User, wenn er sie anders will.
- Die Gate-Kette ist belegt, wenn der Slice startet (`slice-handbuch-mock` davor, weitere Kettenslices in `open/`) — **Ausgang:** entfallen: beim Start liegt kein Slice in `in-progress/`, beide Vorgänger sind gemergt (§4, *Beim Start geprüft*).
- `TestHandbuchZeitgrenzeUndWarten` verlangt je Zelle eine Dauer in einem Fenster von 0,65 s bei 16 parallelen Fällen; ein Rot ist einmal gesehen, die Ursache nicht gemessen (Sendung, §1; `BEO-REPO/test-fremden-pakets-flackert-unter-last`). Der neue Lauf mit Signal ändert dasselbe Programm; ein weiteres Fenster lockert den Fänger (`BEO-REPO/anpassung-eines-bestehenden-tests-lockert-seinen-faenger`) — **Ausgang:** offen; Adresse: Implementer dieses Slice (§3, Zeile des Tests).
- Der Lauf mit Signal und Anfragen hängt an Zeit und Ports (Bereitschaft vor der ersten Anfrage, Ende nach dem Signal, belegter Port, Last durch parallele Läufe); er wäre dann nur im Glück grün (`BEO-REPO/nebenlaeufiger-lauf-nur-im-glueck-gruen`, `verkörpert` in `AGENTS.md` §3.10) — **Ausgang:** offen; entschieden: Reihenfolge ohne Schlaf (Warten auf die Zeilen des Starts, Anfragen nacheinander, die Span-Zeile steht vor dem Kopf der Antwort, `SPEC-294` Nr. 3 b), eigene Netz-Namensräume der Stufe (`SPEC-200` Nr. 7 f, 7 g), Negative 14 k und l; Adresse: Implementer (Rate mit Last und Messendem; die Tests wählen freie Ports).
- Die DoD verlangt, dass „die Gegenproben zu `pruefung` je Zusage eine Mutation“ fangen; der Vertrag führt fünf Fälle (H12 bis H16) für die Verdrahtung von Signal, Anfrage und Maske, jede weitere Zusage fangen die Tests von `pruefung` (wie bei H1 bis H11). Ein Fall je Zeile der Tabelle verlängerte `make gegenproben` ohne neuen Fänger — **Ausgang:** offen; Adresse: Planner (Wortlaut der DoD vor dem ersten Code-Commit).
- Das Kapitel unterliegt den Mengen A bis C von `SPEC-200` (Nr. 10 bis 12; die Menge C gilt auch in Zitaten, Nr. 13 c); eine Zeile des Binary mit einer Kennung der Planung wäre ein Befund am Binary, nicht am Handbuch — **Ausgang:** offen; kein Treffer nach Augenschein (§3, Entscheidung 3); Adresse: Implementer (`make handbuch-check`).
- Randformen (`AGENTS.md` §3.12, §3.16): Raster unten; alle Nummern in `SPEC-200` — **Ausgang:** offen; Adresse: Implementer (hält an einer Form ohne Ort an), Reviewer.

| Operation | fehlender Wert | leerer Wert | unbekannter oder fremder Wert | Abbruch | Wiederholung |
|---|---|---|---|---|---|
| Maske im Beispiel-Format lesen | `SPEC-200` Nr. 7 h (ohne Platzhalter bleibt der echte Wert rot) | gilt nicht: der Platzhalter ist ein fester Text ohne Parameter (Nr. 7 h) | Nr. 7 h (anderer Platzhalter ist Text, „Alles andere bleibt byte-gleich“) | gilt nicht: reiner Text, kein Lauf | Nr. 7 h (je Zeile, je Regel höchstens einmal) |
| Zeile der Fehlerausgabe gegen Beispiel und Maske vergleichen (Feld fehlt, doppelt, leer, fremd; Zeile kein JSON-Objekt) | Nr. 7 h („Fehlt der Wert …“) | Nr. 7 h (Form nicht erfüllt) | Nr. 7 h (andere Form, Stelle oder Zeile bleibt unverändert; Platzhalter in der Ausgabe) | Nr. 7 d, 7 f (Zeile ohne Zeilenende wird byte-gleich verglichen; Zeitgrenze) | Nr. 7 h (zweites Vorkommen in der Zeile bleibt stehen) |
| Anfrage im Lauf stellen | Nr. 6 e (ohne `anfrage` nur das Signal) | Nr. 6 e (leerer Wert, Text, Rest hinter `/` erlaubt) | Nr. 6 e (Methode, URL, Name), 7 g (jeder Status) | Nr. 7 f (`Ablauf gescheitert`, Zeitgrenze), 7 g | Nr. 7 g (gleiche Anfragen einzeln, nacheinander), 6 e (Header-Name je Anfrage einmal) |
| Lauf mit Signal beenden | Nr. 6 e (Signal Pflicht) | Nr. 6 e (`signal` ohne Wert, leerer Abschnitt) | Nr. 6 e (anderes Signal), 7 d (anderer Ausgangswert, `Signal`) | Nr. 7 f (Ende vor der Bereitschaft; Zeitgrenze), 14 k | Nr. 6 e (zweite Signalzeile), 14 m |
| Beispiel des Kapitels binden (Handbuch gegen Datei) | Nr. 5 b, 5 d, unverändert | Nr. 5 b, 6, unverändert | Nr. 5 d, 13 c (Zeilen des Ablaufs im Zaun) | gilt nicht: reiner Lesevorgang | Nr. 5 d, 7 a (mehrere Blöcke, ein Lauf) |

Zusatztabelle (mehrere Verstöße und Befunde):

| Paar oder Fall | Folge | Fänger (Zeile der Tabelle in §3) |
|---|---|---|
| zwei Verstöße des Formats in einer Datei | ein Befund `Beispiel-Datei ungültig` (Nr. 6 d) | 1, 2 |
| Zeitgrenze und Anfrage ohne Antwort | allein `Zeitgrenze überschritten` (Nr. 7 f) | 7 |
| Platzhalter in der Ausgabe und Abweichung der Standardausgabe oder des Ausgangswerts | beide Befunde (Nr. 7 d, 7 h) | 10 |
| zwei Dateien mit demselben Port | nacheinander, beide grün (Nr. 7 f) | 8 |
| Modus | gilt nicht: die Prüfung kennt keinen Modus; die Modi der Beispiele stehen in §3 | — |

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

**Vorgelagert — offene Beobachtungen sichten** (`../observations/`; Zähler = Dateien unter `evidence/`, Stand beim Start am 2026-12-01, `main` `ba72e8d7`):

- Vertrag und Fänger: `BEO-REPO/vertrag-sagt-mehr-zu-als-ein-gate-prueft` (99×, `AGENTS.md` §3.15), `BEO-REPO/fix-deckt-die-genannte-mutation-nicht-die-klasse` (86×, §3.17; die Maske ist eine Klasse über die Felder), `BEO-REPO/randform-erst-im-review-entschieden` (50×, §3.16), `BEO-REPO/unbeschraenkte-menge-ohne-benannte-pruefgrenze` (44×), `BEO-REPO/menge-ohne-ihre-positionen` (31×; Stelle eines maskierten Feldes in der Zeile), `BEO-REPO/fixture-gleicht-dem-wert-der-mutation` (18×; Maske und Wert des Ersatz-Binary).
- Lauf und Zeit: `BEO-REPO/nebenlaeufiger-lauf-nur-im-glueck-gruen` (27×, §3.10), `BEO-REPO/rate-ohne-detektor-schwankt-mit-der-last` (15×, §3.10), `BEO-REPO/test-fremden-pakets-flackert-unter-last` (7×, geplant, dort geliefert), `BEO-REPO/anpassung-eines-bestehenden-tests-lockert-seinen-faenger` (6×, Rollen-Typ des Implementers), `BEO-REPO/form-eines-behobenen-flackerns-steht-in-weiteren-tests` (2×, offen: bei einer Behebung nach derselben Form in weiteren Tests suchen), `BEO-REPO/zeitgrenze-eines-tests-reisst-unter-selbst-erzeugter-ueberlast` (1×, offen).
- Handbuch und Gate-Kette: `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (7×, offen, Schwelle erreicht, Ausgang beim Lese-Schritt der nächsten Welle-Closure; hier: eine Folge aus `SPEC-231` oder `SPEC-232`, die ein Beispiel belegt, gehört ins Kapitel), `BEO-REPO/gegenprobe-haengt-an-der-laufzeit-des-produkts` (7×, geplant in `slice-coverage-gate`; die neuen Fälle starten ein Ersatz-Binary), `BEO-REPO/soll-der-gegenproben-nicht-gehalten` (3×; neue Fälle verlängern den Lauf, die erste Messung ohne Export steht aus), `BEO-REPO/gate-lauf-stufen-aus-dem-schicht-cache` (23×).
- Betrieb und Größe: `BEO-REPO/berichtigung-erreicht-nicht-jede-stelle` (69×, §3.9), `BEO-REPO/betriebsregel-fuer-repo-dateien-verletzt` (25×), `BEO-REPO/werkzeug-eingabe-setzt-escape-in-zeichen-um` (5×, §3.18; Beispiel-Dateien mit JSON-Zeilen), `BEO-REPO/schaetzformel-unterschaetzt-werkzeug-mit-prozessen` (2×, offen; trifft die Marke dieses Slice), `BEO-REPO/marke-beim-start-nicht-gesetzt` und `BEO-REPO/marke-nach-dem-ersten-code-commit-ersetzt` (je 1×; die Marke folgt dem Architect in eigenem Commit vor dem ersten Code-Commit).

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
