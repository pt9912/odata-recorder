# Slice slice-handbuch-telemetrie: Kapitel zu den Logzeilen des Prozesses (Zeilen des Starts), Lauf mit Signal und Maske der Zeit im Beispiel-Format

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-benutzerhandbuch](../welle-benutzerhandbuch.md) (Zuordnung des Planners, 2026-11-21, nach dem Muster von `slice-handbuch-mock`: ein Kettenslice der Gate-Kette würde die Closure von [welle-betrieb](../done/welle-betrieb/welle-betrieb.md) an die Kette hängen, siehe §6).

**Bezug:** `LH-QA-05` (diagnostischer Kontext der Meldungen), `LH-RB-04` (dokumentierte Schutzmaßnahmen: Warnungen beim Start), `LH-RB-01` (Ist-Zustand des Handbuchs), [ADR-0004](../../adr/0004-vertraege-der-harness-werkzeuge-im-ordner-harness.md), [ADR-0005](../../adr/0005-gegenproben-ausserhalb-der-gate-kette.md). `LH-QA-04` (keine Geheimnisse in regulären Logs) liegt mit dem Schnitt bei [slice-handbuch-telemetrie-anfragen](../open/slice-handbuch-telemetrie-anfragen.md).

**Berührte Spec-Stellen:** `SPEC-138` (Signalverhalten des Dauerlaufs) · `SPEC-200` Nr. 1 (K1), 6 b, 6 d, 6 e (`--- Ablauf`, `signal`), 7 a, 7 b, 7 c, 7 d, 7 e, 7 f (ohne Anfragen), 7 h (Regel M1, Platzhalter), 13 c, 14 i bis l, Gegenprobe H12 bis H14 (`harness/vertraege/SPEC-200-handbuch.md`) · `SPEC-102` (Fälle H12 bis H14, Nummern bei der Lieferung) · `SPEC-139` Nr. 8 und 13 d (Zeilen des Starts, sichtbar am Binary), Nr. 9 (Warnung zum Upstream) · `SPEC-231` Nr. 7 (Textzeile, Verdrahtung) · `SPEC-299` Nr. 8 d (Warnung des Admin-Listeners im Weg Klartext) · `SPEC-110` Nr. 7 (Port 0 in der Umgebung ungültig) · `SPEC-201` (Kataloge: kein Eintrag erwartet).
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

**Ziel:** Das Handbuch beschreibt in einem Kapitel *Logzeilen*, was das Binary beim `start` auf die Fehlerausgabe schreibt: die Zeilen des Starts samt den beiden Warnungen und die Senke (Fehlerausgabe, die Standardausgabe bleibt leer). Jede dieser Aussagen steht als gebundenes Beispiel (`SPEC-200` Nr. 1). Dafür erweitert der Slice den Vertrag `SPEC-200` und das Werkzeug `pruefung handbuch` um einen Lauf, der den Dauerlauf mit einem Signal beendet, und um die Maske der Zeit der Textzeile (`SPEC-200` Nr. 6 e, 7 f, 7 h Regel M1). Die Umgebung im Beispiel-Format liefert `slice-handbuch-mock` (`SPEC-200` Nr. 6 a, 7 b).

**Schnitt vor dem Code** (Planner, 2026-12-01, an der vom Architect am Code bestätigten Naht, §4): Die Anfragen an den Listener, die Masken der JSON- und der Span-Zeile, die Fälle H15 und H16 und im Kapitel die Zeile des Gesamtspans samt dem, was sie nicht trägt, sind [slice-handbuch-telemetrie-anfragen](../open/slice-handbuch-telemetrie-anfragen.md) (Teil 2); dort stehen die Sendungen, die Zeilen 16 bis 25 der Tabelle und die zugehörigen Zeilen des Rasters. Dieser Slice ist Teil 1 und für sich lieferbar. Die Absätze *Übernimmt* unten sagen, was bei ihm bleibt.

**Übernimmt (Entscheidung des Users vom 2026-11-21 und Sendung von `slice-telemetry-einbau-mock`, `slice-telemetry-einbau-mock-mutation` und `slice-telemetry-einbau-gateway` (nach dem Schnitt vom 2026-11-22 dessen Teile 1 und 3, `slice-telemetry-einbau-gateway` und `slice-telemetry-einbau-record`; Teil 2, `slice-telemetry-einbau-replay`, schließt es ebenfalls aus), Geber der Reihe nach; `AGENTS.md` §3.13):** das Handbuch-Kapitel zu den Logzeilen des Prozesses (Zeile des Spans je Anfrage, JSON-Zeilen der Einträge der Dienste). Die Geber haben das Kapitel ausgeschlossen, weil ein Verhalten im Handbuch nur als gebundenes Beispiel steht (`SPEC-200` Nr. 1) und das Beispiel-Format keine Anfrage an den Listener kennt (`SPEC-200` Nr. 6 d, 7 b); die Frage stand bei `welle-betrieb` §5, Punkt c, und ist entschieden: eigener Slice, dieser. Gelesen am 2026-11-21, `AGENTS.md` §3.13: kein Ausschluss eines Nachbarn trifft die Sendung. `slice-handbuch-mock` §1 schließt „Telemetrie“ unter den Kapiteln der Folgewellen aus und trägt dort jetzt diesen Slice als Nehmer; `slice-handbuch-abnahme` §1 schließt Kapitel über Hybrid und Admin-API aus, nicht Logzeilen, und sein Probelauf prüft, was das Handbuch bei der Closure sagt; `welle-benutzerhandbuch` §6 führte Telemetrie unter den Folgewellen und nimmt sie seit demselben Commit aus (§4 und §6 dort). Nach dem Schnitt vom 2026-12-01 bleiben hier die Zeilen des Starts; die Zeile des Spans je Anfrage ist an Teil 2 weitergegeben.

**Übernimmt (Geber `slice-handbuch-mock`; Entscheidung zum Schnitt des Orchestrators nach der Empfehlung des Planners, 2026-11-30, `AGENTS.md` §3.13):** (a) den Lauf, der den Dauerlauf mit einem Signal beendet (Sendung von `slice-bootstrap-m3` über den Geber; `SPEC-200` Nr. 6 d, 7 c; `SPEC-138`), und (b) Anfragen an den Listener im Beispiel-Format (`SPEC-200` Nr. 6 d, 7 b). Grund beim Geber: ein gelungener Start schreibt eine Zeile mit Zeitstempel, ein Signal-Lauf ist ohne die Maske dieses Slice nicht ausdrückbar; die Beispiele des Gebers enden von selbst und brauchen beides nicht. Nicht mitgesendet ist das gebundene Beispiel zu `ETAG_ENABLED`: es bräuchte eine importierte Baseline und damit einen Upstream (beim Geber als akzeptiertes Negativ). Gelesen: kein Punkt unter *Ausdrücklich NICHT* trifft die Sendung. Nach dem Schnitt vom 2026-12-01 bleibt (a) hier; (b) ist an [slice-handbuch-telemetrie-anfragen](../open/slice-handbuch-telemetrie-anfragen.md) weitergegeben.

**Übernimmt (Geber `slice-handbuch-mock`, Closure, 2026-12-01, `AGENTS.md` §3.13):** den zeitabhängigen Test `TestHandbuchZeitgrenzeUndWarten` (`tools/pruefung/handbuch_runde6_test.go`). Er verlangt je Zelle eine Dauer in einem Fenster von 0,65 s bei 16 parallelen Fällen; in einem Mutationslauf des Gebers war `B1/K1/version` rot, in der Nullprobe und in den Läufen des Verifiers nicht, die Ursache ist nicht gemessen. Grund beim Geber: er ändert weder die Zeitgrenze noch den Test; dieser Slice ändert im selben Programm den Lauf des Binary und sein Ende (Signal). Pflicht: die Rate des Rot mit Last des Hosts und Messendem messen und den Test so ändern, dass er nicht an der Last hängt, oder ihn mit Maß und Folge als akzeptiertes Negativ in §3 führen (`AGENTS.md` §3.10, §3.15). Gelesen: kein Punkt unter *Ausdrücklich NICHT* trifft die Sendung.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Die Umgebung im Beispiel-Format — `slice-handbuch-mock` (Sendung von `slice-bootstrap-m3`); sie ist Bedingung dieses Slice (§4). Beide Erweiterungen am selben Vertrag in zwei Slices zugleich zu führen, hieße zwei Besitzer der Gate-Kette (Nr. 7 der Übergangsregeln).
- Anfragen an den Listener (`anfrage`, `header`, `body`), die Masken M2 und M3, die Fälle H15 und H16, das Beispiel *Anfrage* und im Kapitel die Form der JSON-Zeile, die Zeile des Gesamtspans und was sie nicht trägt (Query-Literale, Bodies, Header-Werte, Geheimnisse) — [slice-handbuch-telemetrie-anfragen](../open/slice-handbuch-telemetrie-anfragen.md), Schnitt vor dem Code; er fügt nur hinzu und startet erst, wenn dieser Slice in `done/` liegt.
- Gebundene Beispiele und Kapiteltext der Zeilen von `odata.mock.query` und `odata.workspace.mutation` und der Einträge des Dienstes `workspace` — ohne Kapitel, ohne Folge-Slice (Entscheidung in §6, 2026-12-01). Nicht belegbar, solange ein Beispiel keinen Workspace herstellt: Ein Workspace entsteht über die Admin-Schnittstelle aus einer Baseline, und die Baseline entsteht nach dem Handbuch (Kapitel *Aufzeichnen und Wiedergeben*, Abschnitt *Rundlauf*) aus dem Import einer Session, die gegen den Upstream aufgezeichnet ist; das Beispiel-Format kennt weder Upstream noch eine Folge von Starts (`SPEC-200` Nr. 6 d, 7 b). Ein Span des Mock-Dienstes trägt nur eine Anfrage mit gefundenem Workspace (`SPEC-290` Nr. 2 und 3 a), die Einträge des Dienstes `workspace` nur ein Fehler der Bereinigung nach dem Löschen (`SPEC-129` Nr. 13). Das Kapitel sagt diese Zeilen nicht (`SPEC-200` Nr. 1).
- Spans `odata.record.capture` und `odata.replay.match` und die Einträge `capture`, `upstream` und `ablage` des Record-Dienstes als Beispiel — sie brauchen einen Upstream, eine offene Session oder importierte Austausche; das Format kennt weder Netz noch Upstream (`SPEC-200` Nr. 7 b; `slice-handbuch-mock` §1 schließt beides ebenfalls aus). Ohne beides erreichbar ist allein der Gesamtspan `odata.gateway.request` (Teil 2).
- Span und Zähler des Hybrid-Fallbacks — das Binary schreibt sie seit [slice-telemetry-einbau-hybrid](../done/welle-betrieb/slice-telemetry-einbau-hybrid.md) (`welle-betrieb` §5, Punkt b; Entscheidung des Users vom 2026-11-23); die Zeile braucht einen Upstream oder importierte Austausche und ist als gebundenes Beispiel nicht erreichbar (`SPEC-200` Nr. 7 b), das Kapitel sagt sie nicht (`SPEC-200` Nr. 1).
- Metriken, ihr Abruf und der Export von Spans — nicht Teil der Logzeilen: Einen Endpunkt oder ein Format für einen Collector gibt es nicht (`SPEC-230`), und die Zähler je Fehlercode liest allein die Diagnose der Admin-Schnittstelle (`SPEC-236` Nr. 7), die im Kapitel *Admin-Schnittstelle* steht.
- Die Auswertung der Span-Zeile durch den Lasttest — `slice-lasttest`; ein Werkzeug außerhalb des Binary.
- Der Probelauf durch eine Rolle ohne Vorwissen — `slice-handbuch-abnahme`, in der Reihenfolge nach diesem Slice und nach Teil 2 (`welle-benutzerhandbuch` §5).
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

- [x] `SPEC-200` und `pruefung handbuch` kennen einen Lauf, der den Dauerlauf mit einem Signal beendet, und die Maske der Zeit der Textzeile, und vergleichen die Fehlerausgabe damit (Vertrag vom Architect vor dem Code; Tabelle *Zusage · Fänger* in §3, Raster in §6); die Fälle H12 bis H14 der Gegenprobe fangen die Verdrahtung von Signal-Lauf und Maske, jede weitere Zusage der Zeilen 1 bis 12 und 26 bis 29 fangen die Tests von `pruefung` (die Zeilen 13 bis 15 sind akzeptierte Negative); `TestHandbuchZeitgrenzeUndWarten` ist nach der Pflicht aus §1 behandelt; die Zeile **Stand** des Vertrags nennt, was geliefert ist (`LH-QA-05`).
- [x] Kapitel *Logzeilen* im Handbuch mit gebundenen Beispielen (Ist-Zustand, je Beispiel eine Datei gegen das gebaute Binary in der Stufe `handbuch`): die Zeile `start: bereit`, die Warnung zum Upstream, die Warnung des Admin-Listeners und die Senke (Standardausgabe leer); Aussagen ohne Beispiel stehen nicht im Kapitel (`LH-QA-05`, `LH-RB-04`). Das Kapitel führt keinen Fehlercode, Schlüssel oder Kommando ein, `make katalog-check` bleibt grün.
- [ ] `make gates` grün, `make gegenproben` grün. (`gates` grün; `gegenproben` ist nicht gefahren und liegt beim Integrationsschritt nach dem Merge, §7.)
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Doku-Update: Handbuch ist das Update; Kopf (Stand, Software-Version) nachgezogen; es entsteht kein Änderungsverlauf (`welle-benutzerhandbuch` §1).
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
| `harness/vertraege/SPEC-200-handbuch.md` | update (Architect, geschrieben) | Abschnitt `--- Ablauf` (Nr. 6 e), Lauf, Anfragen, Maske (Nr. 7 f bis h), Negative (Nr. 14 j bis m), Fälle H12 bis H16; der Vertrag deckt beide Teile; mit der Lieferung zieht der Implementer die Zeile **Stand** für Teil 1 nach |
| `tools/pruefung/` (`handbuch_beispiel.go`, `handbuch_ablauf.go` neu, `main.go`, samt Tests) | update, neu | Format lesen, Lauf mit Signal, Maske M1 und Platzhalter vor dem Vergleich; ohne Abschnitt `--- Ablauf` bleiben Lesen, Lauf und Vergleich unverändert (die Zeile `--- Ablauf` an anderer Stelle ist ein Verstoß, `SPEC-200` Nr. 6 e); eine Zeile `anfrage` ist in diesem Teil ein Verstoß; `main.go` trägt das Senden des Signals als Argument |
| `tools/pruefung/handbuch_runde6_test.go` (`TestHandbuchZeitgrenzeUndWarten`) | update | `t.Parallel()` im Test entfällt; Zellen, Fenster und Schranken bleiben (Absatz *Zeittest* unten) |
| `tools/gegenproben/` (`handbuch.go`, `handbuch_test.go`, `strom_test.go`), `harness/vertraege/SPEC-102-gegenproben.md`, `harness/gegenproben.stempel` | update | Fälle H12 bis H14 als 238 bis 240 (Nr. 7 der Übergangsregeln: Kettenpfade); die Tests der Fallnamen und der Hüllen zählen die drei Fälle mit; der Stempel wird im Zweig nicht committet (Übergangsregeln Nr. 2) |
| `docs/user/benutzerhandbuch.md`, `docs/user/beispiele/` (`logzeilen-start.txt`, `logzeilen-warnung-upstream.txt`, `logzeilen-warnung-admin.txt`) | update, neu | Kapitel *Logzeilen* mit den drei Beispielen unten |

`Dockerfile`, `Makefile`, `harness/mk` und `.dockerignore` bleiben unverändert: Die Stufe `handbuch` läuft mit `--network=none` und hat die Schleife. Belegt am 2026-12-01: in einem `RUN --network=none` über dem Image der Stufe `build` ist `lo` oben, das Binary bindet `127.0.0.1:8080` und `0.0.0.0:8081`, endet nach `SIGTERM` mit 0, und `SIGINT` ist nicht ignoriert; die Beispiele laufen in `make handbuch-check`.

Die Tabelle *Zusage · Fänger* (`AGENTS.md` §3.15) und das Raster *Operation × Argumentart* in §6 (`AGENTS.md` §3.16) entstehen mit der Erweiterung von `SPEC-200` **vor** dem ersten Code-Commit (`AGENTS.md` §3.12), im Zweig des Slice nach dem Start (§4); die Randformen entscheidet der Architect, nicht der Implementer.

**Aufträge an den Architect:**

1. **Maske.** Welche Felder die Prüfung maskiert und wie das Beispiel sie schreibt (Menge aus dem Wortlaut von `SPEC-231` Nr. 1, 2, 3 und 6: `timestamp` und `duration_ms` der JSON-Zeile, `span_id` und `parent_id` der Span-Zeile, `time` der Textzeile des Starts, der Port in `listen`); welche Felder bleiben bytegleich (Name des Spans, `level`, `msg`, `http.request.method`, `http.response.status_code`, `recorder.mode`, `error_code`), damit die Maske das Beispiel nicht wertlos macht; Verhalten bei fehlendem, doppeltem, leerem und fremdem Feld und bei einer Zeile, die kein JSON-Objekt ist. Die Zeilen eines Aufrufers stehen in der Reihenfolge der Aufrufe, die gleichzeitiger Aufrufe nicht (`SPEC-232` Nr. 5 d): das Beispiel stellt seine Anfragen nacheinander, und der Vertrag sagt, was ein Beispiel mit gleichzeitigen Anfragen ist.
2. **Signal und Anfragen an den Listener** (Sendung von `slice-handbuch-mock`, §1). Signal: welches, wann, welche Zeilen und welcher Ausgangswert danach erwartet werden (`SPEC-138` Nr. 5 und 7), Verhalten, wenn der Prozess vorher endet oder nach dem Signal nicht endet. Anfragen: Form im Beispiel (Methode, Pfad mit Query, Header, Body), Zeitpunkt (nach der Zeile `start: bereit`, nie davor), Vergleich der Antwort (gehört die Antwort zum Beispiel oder nur die Fehlerausgabe), Loopback in der Stufe `handbuch` (kein Netz nach außen, kein Mehrprozess-Lauf). Adressen: `start` bindet in jedem Modus neben `LISTEN` den Admin-Listener an `ADMIN_LISTEN` und legt die Token-Datei in `DATA_DIR` an (`SPEC-300`); Port 0 ist in der Umgebung für beide Schlüssel ungültig (`SPEC-110` Nr. 7). Der Vertrag sagt, wer die Ports wählt, wie das Beispiel sie schreibt, was ein belegter Port ist und ob Beispiele nacheinander laufen.
3. **Erreichbarkeit.** Welche Zeilen ein leeres `DATA_DIR` ohne Upstream erzeugt: der Gesamtspan einer Anfrage ohne Workspace-Header (`ODR-E5003`) und einer mit unbekanntem Workspace (`ODR-E7001`) in `mock` und `hybrid`, die Zeilen des Starts; ob `slice-telemetry-einbau-gateway` den Gesamtspan auch für abgewiesene Anfragen schreibt (sein Ziel nennt „jeden Request“); welche Zeile in `replay` und `record` ohne Session oder Upstream entsteht. Nur die Zeilen, die ein Beispiel erreicht, stehen im Kapitel. Nach dem Wortlaut von `SPEC-294` Nr. 2 trägt jede Anfrage, die den Handler erreicht, den Gesamtspan, auch mit Fehlerobjekt; am Binary ist das beim Start nicht gemessen.
4. **Aussagen ohne Beispiel.** Welche Aussagen des Kapitels der Klasse K1 angehören (Beispiel nötig) und welche K6 (Aufbau, kein Lauf); für „keine Einstellung für Stufe, Format und Senke“ und „unterhalb von INFO nichts“ (`SPEC-231` Nr. 2, 7) die Entscheidung, ob sie als akzeptiertes Negativ in `SPEC-200` Nr. 14 b stehen oder im Kapitel entfallen.
5. **Zeilen des Starts.** Ob die Textzeilen `start: bereit` und die Warnung zur abgeschalteten Prüfung des Zertifikats (`SPEC-139` Nr. 8) zum Kapitel gehören (sie stehen auf demselben Strom in einer anderen Form als die JSON-Zeile) und ob das Beispiel des Modus `hybrid` den Satz zur Warnung im Abschnitt *Modus hybrid* belegt oder dieser Satz unberührt bleibt. Ebenso die Warnung des Admin-Listeners im Weg Klartext (`SPEC-299` Nr. 8 d). Der Text der Zeile `start: bereit` ist nach `SPEC-139` Nr. 8 kein Vertrag: Der Architect entscheidet, ob ein gebundenes Beispiel ihn trägt und was das für die Zusage heißt.
6. **Tabelle, Raster, Gegenproben, erwartete Größe** (Code samt Tests, auch die Änderung an `TestHandbuchZeitgrenzeUndWarten`) für die Marke des Planners (`SPEC-128` Nr. 1; Handbuch und Vertrag zählen nicht, `SPEC-128` Nr. 3 m), je Teil der Naht aus §4 getrennt, damit der Planner den Schnitt vor dem Code entscheiden kann.

**Entscheidungen des Architect** (2026-12-01, zu den Aufträgen; sie decken beide Teile des Schnitts, was Anfragen, JSON- und Span-Zeile betrifft, liefert Teil 2; die Regeln stehen in `SPEC-200`, nicht hier). Entscheidungs-Bezug bestätigt: [ADR-0004](../../adr/0004-vertraege-der-harness-werkzeuge-im-ordner-harness.md) und [ADR-0005](../../adr/0005-gegenproben-ausserhalb-der-gate-kette.md) tragen den Plan; keine Folge-ADR. Kein Gate wird gelockert: Dateien ohne `--- Ablauf` bleiben bytegleich verglichen; die Maske gilt allein für die neue Klasse von Beispielen, die bisher nicht ausdrückbar war, auf zwei Werten der Uhr mit Formprüfung (`AGENTS.md` §3.6). Keine Änderung an `spec/`.

1. **Maske** (Nr. 7 h): allein `time` der Textzeile, `timestamp` und `duration_ms` der Span-Zeile. `span_id`, `parent_id` und der Port bleiben bytegleich (Zähler je Prozess; Port steht in der Datei). Anfragen nur nacheinander (Nr. 7 g).
2. **Signal, Anfragen, Ports** (Nr. 6 e, 7 f, 7 g): `signal SIGTERM|SIGINT` als Pflicht; die Anfrage nennt die volle URL auf `127.0.0.1`, die Ports sind die Vorgaben des Binary oder stehen als `-e` in der Kopfzeile, nie Port 0; die Beispiele laufen nacheinander. Die Antwort wird nicht verglichen.
3. **Erreichbarkeit:** Der Gesamtspan entsteht für jede Anfrage, auch die abgewiesene (`SPEC-294` Nr. 2; im Code beginnt der Span in `httpodata` vor jeder Prüfung); am gebauten Binary ist das noch nicht gelaufen, den Beleg liefert das erste Beispiel. Die Menge A bis C trifft keine der erwarteten Zeilen (Augenschein; `make handbuch-check` urteilt).
4. **Aussagen ohne Beispiel:** „keine Einstellung für Stufe, Format und Senke“ und „unterhalb von INFO nichts“ stehen nicht im Kapitel; kein eigenes Negativ, `SPEC-200` Nr. 14 b trägt Prosa schon. K6 sind allein die Erklärung der Platzhalter, des Abschnitts `--- Ablauf` und der Hinweise auf andere Kapitel. Das Kapitel verallgemeinert nicht über die gezeigten Zeilen hinaus („die Zeile dieser Anfrage trägt nicht …“).
5. **Zeilen des Starts:** `start: bereit` und beide Warnungen gehören ins Kapitel; der Text ohne Zusage darf gebunden werden (Nr. 7 h, *Text ohne Zusage des Produkts*). Der Satz zur Warnung im Abschnitt *Modus hybrid* und der Absatz *Warnung ohne TLS* bleiben unverändert.

**Beispiele des Kapitels** (Dateinamen wählt der Implementer):

| Beispiel | Kopfzeile (`-e`), Ablauf | zeigt |
|---|---|---|
| Start | `MODE=mock`; `signal SIGTERM` | Textzeile `start: bereit`, Standardausgabe leer, Ausgangswert 0 |
| Warnung zum Upstream | `MODE=hybrid`, `HYBRID_FALLBACK=enabled`, `UPSTREAM_URL=https://upstream.example`, `FALLBACK_ALLOW_HOSTS=upstream.example`, `UPSTREAM_TLS_INSECURE_SKIP_VERIFY=true`; `signal SIGTERM` | Warnung vor `start: bereit` |
| Warnung Admin-Listener | `MODE=mock`, `ADMIN_LISTEN=0.0.0.0:8081`, `ADMIN_ALLOW_PLAINTEXT=true`; `signal SIGTERM` | Warnung vor `start: bereit` |

**Zeittest** (`TestHandbuchZeitgrenzeUndWarten`): Der Test erzeugt mit 16 parallelen Fällen selbst Last, gegen die seine obere Schranke (Erwartung plus 0,6 s) steht. Entscheidung: die Fälle laufen nacheinander (`t.Parallel()` entfällt, rund 28 s statt rund 3 s, nur bei neuem Stand von `pruefung`); die Schranken bleiben, damit kein Fänger verloren geht (eine weitere obere Schranke ließe eine längere Frist auf offene Ströme durch). Der Implementer misst die Rate des Rot vorher und nachher mit Last und Messendem, sucht die Form in weiteren Tests von `pruefung` (`BEO-REPO/form-eines-behobenen-flackerns-steht-in-weiteren-tests`) und führt hier ein verbleibendes Rot als akzeptiertes Negativ: Eine Uhr-Schranke bleibt von fremder Last abhängig; Folge: ein Rot der Stufe `pruefung`, das ein zweiter Lauf nicht zeigt.

**Tabelle *Zusage · Fänger*** (`AGENTS.md` §3.15; Zeilen 1 bis 15 und 26 bis 29, Teil 1; die Zeilen 16 bis 25 führt [slice-handbuch-telemetrie-anfragen](../open/slice-handbuch-telemetrie-anfragen.md) §3. Die Zeilen 26 bis 29 kamen nach dem ersten Code-Commit dazu (Architect, 2026-12-01): Sie tragen Zusagen, für die ein Fänger geliefert war und eine Zeile fehlte; die Marke bleibt (`SPEC-128` Nr. 5 c). „Test“ ist ein Test in `tools/pruefung` mit einem Ersatz-Binary; der Implementer trägt Testnamen, Mutationen und Raten mit Zahl der Prozesse und Messendem in einen Absatz darunter ein, `AGENTS.md` §3.10):

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| 1 | `--- Ablauf` nur unmittelbar nach der Kopfzeile, höchstens einmal; ohne ihn unverändert (`SPEC-200` Nr. 6 b, 6 e) | Test: Stellen vor und in jedem Abschnitt, doppelt; die vorhandenen Tests des Formats | Zeile an jeder Stelle angenommen | andere |
| 2 | genau eine Signalzeile, zuletzt, `SIGTERM` oder `SIGINT` (6 e) | Test: Schleife fehlt, doppelt, nicht zuletzt, ohne Wert, `SIGKILL`, zwei Leerzeichen, leere Zeile, fremdes Schlüsselwort, leerer Abschnitt; `anfrage`, `header`, `body` (Verstoß bis Teil 2) | letzte Zeile nicht geprüft | andere |
| 3 | erwartete Fehlerausgabe beginnt mit einer `time=`-Zeile (6 e) | Test: leer, nur JSON, `time=` erst in Zeile 2 | Bedingung entfernt | andere |
| 4 | keine Aktion vor *k* vollständigen `time=`-Zeilen, gezählt an jeder Stelle der Ausgabe, *k* = 1 und 2 (7 f) | Test: das Ersatz-Binary schreibt die zweite Zeile verzögert und hält fest, ob die zweite beim Signal geschrieben war; eine Zeile ohne `\n` zählt nicht; `Bereitschaft` führt eine Zeile ohne `time=` am Anfang zwischen zwei gezählten. H12 hat *k* = 1: er fängt die Verdrahtung des Laufs mit Signal, nicht die Zahl *k* | wartet auf eine Zeile statt *k*; allein die führenden Zeilen zählen | nebenläufig |
| 5 | genau das genannte Signal, genau einmal, an den Prozess (7 f) | Test: das Ersatz-Binary hält Art und Zahl fest, je Signal ein Fall. H12 führt allein `SIGTERM`: er fängt `Kill`, nicht „immer `SIGTERM`“ | immer `SIGTERM`; `Kill` | nebenläufig |
| 6 | Ende vor der Bereitschaft: allein `Ablauf gescheitert: Bereitschaft`, kein Vergleich (7 f) | Test: Ende ohne Zeile, mit einer von zwei, mit Zeile ohne `time=` | Ende als erfüllte Bereitschaft | nebenläufig |
| 7 | Zeitgrenze über den ganzen Lauf, Befund allein, Prozess beendet (7 f); hat das Binary sich vor der Grenze selbst beendet, ist es nie dieser Befund, auch wenn das Warten auf offene Ströme darüber hinaus dauert (7 c, 7 e) | Test: nie bereit; ignoriert das Signal; Prozess danach nicht mehr da. Test `ZeitgrenzeUndWarten`: Ende nach dem Signal und von selbst vor der Bereitschaft, je vor der Grenze und zwischen Grenze und doppelter Grenze, ohne und mit offenem Strom; Befund und Dauer | Grenze erst ab Signal; kein `Kill`; doppelte Grenze; das Warten zählt zur Grenze | nebenläufig |
| 8 | nach dem Ende Vergleich beider Ströme und des Ausgangswerts (7 d, 7 f), auch Zeilen nach dem Signal | Test: Zeile nach dem Signal zusätzlich, Standardausgabe nicht leer, Exit 1, Tod durch Signal | Vergleich mit dem Stand beim Signal | andere |
| 9 | M1 nur am Zeilenanfang und nur in der Form, auch in einer letzten Zeile ohne `\n` (7 h) | Test: je Stelle der Form eine Abweichung, 2 und 4 Nachkommastellen, Offset statt `Z`, `time=` mitten in der Zeile, leer, fehlt, mehrere Zeilen mit letzter ohne `\n`; H14 | Form `time=\S+`; M1 allein in Zeilen mit `\n` | andere |
| 10 | Platzhalter in der Ausgabe ist ein Befund (7 h) | Test: `<ZEIT>` und `<DAUER>`, auch in sonst gleicher Zeile | Prüfung entfernt | andere |
| 11 | Maske nur in der Fehlerausgabe, nur mit `--- Ablauf` und nur in der Ausgabe des Binary, nie in der Datei (7 h) | Test: Zeit auf der Standardausgabe rot; Datei ohne Ablauf mit Platzhalter und echter Zeit rot; je Strom, mit und ohne Ablauf, Platzhalter, dieselbe und eine andere Zeit in der Datei | Maske für jede Datei; Maske auch auf der erwarteten Ausgabe | andere |
| 12 | alle anderen Bytes bytegleich (7 h) | Test: Stufe, Text, Adresse in `listen`, Attribut abweichend; H13 | ganze Zeile nach der Zeit ignoriert | andere |
| 13 | Negativ: der Wert unter der Maske ist ungeprüft (14 j) | keiner; Grund und Folge dort | — | andere |
| 14 | Negativ: Selbstende vor dem Signal (14 k) | keiner; Grund und Folge dort | — | andere |
| 15 | Negativ: Bereitschaftszeile nicht erkannt (14 l) | keiner; der Reviewer liest die Beispiele | — | andere |
| 26 | an beiden Aufrufstellen: Argumente und Umgebung der Datei, nie die des Prozesses, leeres eigenes Verzeichnis, Standardeingabe leer, Ströme getrennt (7 a, 7 b) | Test `TestHandbuchAufrufStellen` | Umgebung des Prozesses dazu; nur das erste Argument | andere |
| 27 | an beiden Aufrufstellen ist ein offener Strom nach dem Ende weder Befund noch Eingabefehler (7 e) | Test `TestHandbuchAufrufStellenOffenerStrom` | mit Ablauf: das Warten ist ein Fehler des Laufs | nebenläufig |
| 28 | die Dateien laufen nacheinander, nie zugleich (7 f) | Test `TestHandbuchAblaufNacheinander`; sein Ersatz-Binary öffnet keinen Port | Dateien zugleich | nebenläufig |
| 29 | lässt sich das Binary für den Lauf mit Ablauf nicht starten, ist es der Eingabefehler (2 c, 7 a) | Test `TestHandbuchAblaufNichtStartbar` | Fehler des Starts verschluckt | andere |

**Lieferung (Implementer, 2026-12-01).** Code in `tools/pruefung`: `handbuch_ablauf.go` (neu: Abschnitt, Lauf, Maske), `handbuch_beispiel.go` (Lesen, Vergleich), `main.go` (`Umgebung.Signal`: das Senden als Argument, das der Test übergibt, Haltepunkt nach `AGENTS.md` §3.10; ohne es sendet das Programm an den Prozess). Tests `handbuch_ablauf_test.go`, Namen `TestHandbuchAblauf…` und für beide Aufrufstellen `TestHandbuchAufruf…`. Messender: der Implementer, Container des Basis-Images der Stufe `deps`, `--cpus=4 --memory=4g`, ohne Netz, Host mit 20 Kernen und fremder Last.

| Zeile | Test (`TestHandbuchAblauf…`) | Mutation, rot gesehen | Menge |
|---|---|---|---|
| 1 | `Stellen` | Zeile an anderer Stelle nicht geprüft; mehr Zeilen im Abschnitt geduldet | 26 Stellen |
| 2 | `Signalzeile` | Zeile getrimmt; `SIGKILL` erlaubt; jede Zeile gilt; allein die letzte Zeile geprüft; `SIGINT` als `SIGTERM` | jede Ein-Zeichen-Änderung beider gültigen Zeilen (17 Zeichen, Orakel zwei Zeilen von Hand, Zählprüfung) und 30 Folgen |
| 3 | `BeginntMitZeit` | keine Pflicht; `time=` irgendwo genügt | 17 ungültige Anfänge |
| 4 | `Zeilenzahl`, `Bereitschaft`, `EndetVorBereitschaft`, `WartetAufAlleZeilen`, `UnvollstaendigeZeile`, `ZeitPraefix` | je 20/20: wartet auf eine Zeile (rot in `EndetVorBereitschaft` und `WartetAufAlleZeilen`); Zeile ohne Ende zählt; jede Zeile zählt; `time=` irgendwo in der Zeile (je `Bereitschaft` und `EndetVorBereitschaft`); jede `time=`-Zeile zählt zu *k* (`Zeilenzahl`); Standardausgabe zählt (`EndetVorBereitschaft`, `UnvollstaendigeZeile`). `ZeitPraefix`, je einmal: vor dem Signal zählt `time` statt `time=`; es zählt `?ime=` (erstes Zeichen frei); *k* zählt `time` statt `time=` | Bereitschaft: 3 Werte von *k* mal jede Länge, in zwei Stücken und Byte für Byte. `ZeitPraefix`: jede Ein-Zeichen-Änderung der Zeile `time=a` (9 Zeichen), je beim Zählen vor dem Signal und beim Bilden von *k* an erster und zweiter Zeile |
| 5 | `Signal` | je 20/20: immer `SIGTERM`; zweimal; `Kill`; das Senden ohne Argument sendet `SIGTERM` | je Signal mit und ohne `Umgebung.Signal` |
| 6 | `EndetVorBereitschaft` | je 20/20: nie unbereit; Meldung maskiert; Befund nicht allein; Meldung ungekürzt | 7 Enden und die Kürzung |
| 7 | `Zeitgrenze`, `ZeitgrenzeUndWarten` | `Zeitgrenze`, je 20/20: Grenze erst ab Signal; `gekillt` nicht gewertet; unbereit vor Zeitgrenze. `ZeitgrenzeUndWarten`, je 20/20: doppelte Grenze; halbe Grenze; das Warten auf offene Ströme zählt zur Grenze, auch allein beim Ende vor der Bereitschaft. Je einmal: Grenze mal 1,4; `WaitDelay` 2 s allein im Lauf mit Ablauf | `Zeitgrenze`: 4 Läufe, Prozess danach nicht mehr da. `ZeitgrenzeUndWarten`: 2 Arten des Endes × vor der Grenze und zwischen Grenze und doppelter Grenze × ohne und mit offenem Strom = 8 Zellen, je Befund, Dauer und Zahl der Signale |
| 8 | `VergleichNachEnde` | Vergleich mit dem Stand beim Signal (20/20); Standardausgabe, Ausgangswert, Signaltod nicht verglichen | 8 Läufe |
| 9 | `MaskeForm` | `time=\S+`; beliebig viele Nachkommastellen; nur Anfang der Ausgabe; mitten in der Zeile; ohne Leerzeichen dahinter; Offset erlaubt; Punkt beliebig; `d` ist jede Dezimalziffer, an allen Stellen, allein im Bruch (Vollbreite), allein im Jahr (mathematische Ziffern) | jede Ein-Zeichen-Änderung einer Zeile der Form (14 Zeichen, Orakel von Hand), 12 Formen, mehrere Zeilen; jede der 760 Dezimalziffern außerhalb von ASCII (`unicode.IsDigit` der Go-Version des Images) an jeder der 17 Ziffern-Stellen = 12920 Elemente |
| 10 | `Platzhalter` | keine Prüfung; nur `<ZEIT>`; nur `<DAUER>`; Prüfung nach der Maske (rot in `Signal`, `ByteGleich`); kein Befund bei `SIGINT` | 2 Signale mal 2 Platzhalter mal 3 Stellen, dazu neben anderen Befunden |
| 11 | `MaskeNurHier`, `MaskeSeiten` | Maske für jede Datei; Platzhalterprüfung für jede Datei; Maske auf der Standardausgabe. `MaskeSeiten`: Maske auch auf der erwarteten Fehlerausgabe, immer, allein mit Ablauf (ganze Suite: allein dieser Test rot) oder allein ohne Ablauf, auch schon beim Lesen der Datei; Maske auf der Standardausgabe allein erwartet, allein erhalten oder beidseitig | 5 Läufe; 12 Zellen (2 Ströme × mit und ohne Ablauf × Platzhalter, dieselbe, eine andere Zeit in der Datei), 4 davon grün |
| 12 | `ByteGleich` | Rest hinter der Zeit ignoriert; Meldung unmaskiert | 11 Abweichungen |
| 7 f (nacheinander) | `Nacheinander` | Dateien zugleich (20/20) | 2 Dateien |
| 14 k | `Selbstende` | Fehler des Sendens ist ein Fehler des Laufs (20/20) | 1 Lauf, der Prozess ist beim Senden abgeräumt |
| 2 c, 7 a | `NichtStartbar` | Fehler des Starts verschluckt | 1 Lauf |
| 7 a, b, je Aufrufstelle mit und ohne Ablauf | `TestHandbuchAufrufStellen` | mit Ablauf: Umgebung des Prozesses dazu, keine Umgebung, nur das erste Paar, Paare sortiert; keine Argumente, nur das erste, sortiert ohne Doppelte; anderes Arbeitsverzeichnis; ein Verzeichnis für alle Läufe; Standardeingabe nicht leer; Standardausgabe in die Fehlerausgabe geleitet. Ohne Ablauf: Umgebung des Prozesses dazu, nur das erste Paar, nur das erste Argument, anderes und gemeinsames Verzeichnis, Standardeingabe nicht leer | 3 Inhalte (0, 1, 3 Paare; 0, 1, 7 Argumente) × 4 Folgen zweier Aufrufstellen × 2 Dateien = 24 Läufe. Den Wert der Zeitgrenze fangen je Aufrufstelle `TestHandbuchAblaufZeitgrenzeUndWarten` (mit Ablauf) und `TestHandbuchZeitgrenzeUndWarten` (`version` und Beispiel ohne Ablauf) |
| 7 e, je Aufrufstelle | `TestHandbuchAufrufStellenOffenerStrom` | mit Ablauf: das Warten auf einen offenen Strom ist ein Fehler des Laufs | 2 Aufrufstellen × Ausgangswert 0 und 3; die Dauer misst der Test nicht |
| H12 bis H14 | `TestFaelleDesHandbuchsLaufenGegenPruefung` gegen mutiertes `pruefung` | kein Signal (H12 bis H14 rot); Rest hinter der Zeit ignoriert (H13); `time=\S+` (H14) | 14 Fälle |

In der Tabelle *Zusage · Fänger* tragen die Zeilen 26 (*7 a, b*), 27 (*7 e*), 28 (*7 f nacheinander*) und 29 (*2 c, 7 a*) diese Zusagen.

Drei Mutationen hat der Architect gefahren (2026-12-01, Basis-Image der Stufe `deps`, ohne Netz, `--cpus=4 --memory=4g`, Load Average des Hosts 8,2 vor und 11,2 nach; die drei Tests unmutiert grün): allein die führenden Zeilen zählen (Zeile 4, `Bereitschaft` rot, 1 Lauf; der Test ruft `Write` unmittelbar), M1 allein in Zeilen mit `\n` (Zeile 9, `MaskeForm` rot, 1 Lauf), das Warten auf den offenen Strom als Fehler im Lauf mit Ablauf (Zeile 27, `AufrufStellenOffenerStrom` rot in 20 von 20 Läufen eines Prozesses, `-test.count=20`).

Raten „n/n“: n Läufe des Tests mit `-test.count=n` in einem Prozess, je Mutation ein Prozess. Jede bei der Lieferung in den Zeilen 4 bis 7 genannte Mutation (17), *7 f (nacheinander)* und *14 k*: 20/20 ohne zusätzliche Last (`--memory-swap=4g` dazu; Load Average des Hosts vor und nach den Läufen 2,9 bis 7,6). Alle übrigen Mutationen je einmal gesehen. Die unmutierten Tests `TestHandbuchAblauf…`: 0 rot in 20 Prozessen bei 16 Rechenschleifen (Load Average 3,9 vor, 13,9 nach); `MaskeSeiten`, `MaskeForm`, `Nacheinander` und `TestHandbuchAufruf…`: 0 rot in 10 Prozessen bei 16 Rechenschleifen (Load Average 4,7 vor, 5,1 nach). Der Detektor (`go test -race` über `tools/pruefung` im Image `RACE_IMAGE`, einmal von Hand; `make test-race` fährt das Modul nicht) meldet nichts.

**Auflagen der Verifikation** (`2026-12-01-slice-handbuch-telemetrie-verifikation`, V-1 bis V-5; allein Tests, Kommentar und Plan, kein Produktcode). Messender: der Implementer, Wegwerfkopie von `tools/pruefung` mit je einer Mutation über eine Umgebungsvariable, Basis-Image der Stufe `deps`, ohne Netz, `--cpus=4 --memory=4g --memory-swap=4g`, je Serie unter der Sperre der schweren Läufe; die unmutierte Kopie `TestHandbuchAblauf…|TestHandbuchAufruf…` grün (27 Tests). Je Mutation ein Prozess: doppelte Grenze, halbe Grenze, Warten zählt zur Grenze und dasselbe allein beim Ende vor der Bereitschaft rot in 20 von 20 Läufen (`-test.count=20`, je eine Zelle; Load Average des Hosts 5,5 vor, 3,7 nach); die übrigen in den Zeilen 4, 7, 9 und 10 der Tabelle oben für diese Auflagen genannten Mutationen je einmal. `TestHandbuchAblaufZeitgrenzeUndWarten` unmutiert: 0 rot in 5 Läufen eines Prozesses ohne zusätzliche Last (Load Average 6,4 vor, 3,2 nach) und 0 rot in 10 Läufen eines Prozesses mit 8 Rechenschleifen im Container (Load Average 5,0 vor, 2,7 nach); ein Lauf dauert rund 18 s.

**Ungefangen** (mit Grund und Folge): Der Zweig, in dem das Ende des Binary beim Programm vor der Bereitschaft gewählt wird, obwohl alle *k* Zeilen geschrieben sind, ist nur in einem Wettlauf der Goroutinen erreichbar, und kein Argument des Tests liegt zwischen Start und Wahl; eine Mutation, die ihn als „unbereit“ wertet, überlebt. Maß (Zähler im Zweig einer Wegwerfkopie, `k` = 1, das Ersatz-Binary schreibt die Zeile und endet sofort): 0 von 3000 Läufen ohne zusätzliche Last und 0 von 3000 mit 8 Rechenschleifen im Container (4 CPU, Load Average nach den Läufen 4,6 und 4,4); Gegenprobe des Zählers ohne Zeile: 100 von 100. Das Programm wertet `unbereit` nach der Fehlerausgabe und nicht nach dem gewählten Zweig. Folge der Mutation: ein Beispiel, dessen Binary sich selbst beendet, zeigte in diesem Wettlauf `Ablauf gescheitert`; ein Beispiel mit Dauerlauf trifft es nicht. Dass vor der zweiten Zeile kein Signal geht, belegt `WartetAufAlleZeilen` allein mit einem Abstand von 1 s zwischen den Zeilen; Folge: unter einer Verzögerung über 1 s bliebe ein zu frühes Signal dort grün. Den Fehler „wartet auf eine Zeile“ fängt `EndetVorBereitschaft` ohne Abstand. Den Wert der Zeitgrenze im Lauf mit Ablauf fängt `ZeitgrenzeUndWarten` über Befund und Dauer; in den zwei Zellen ohne Kind jenseits der Grenze liegt die Dauer bei 2 s Grenze zwischen 1,95 s und 2,6 s, und eine Grenze in diesem Fenster (Faktor rund 1,0 bis 1,3) bleibt grün. Grund: Uhr-Schranke wie beim Zeittest. Folge: eine bis rund 30 % zu lange Grenze fiele dort nicht auf; unter fremder Last ein Rot, das ein zweiter Lauf nicht zeigt.

**Zeittest** (Pflicht aus §1). Die Ursache des Rot ist gemessen und ist nicht das Fenster: `Binary nicht startbar: fork/exec …: text file busy`. Gleichzeitige Fälle schreiben ihr Ersatz-Skript, während ein anderer einen Prozess startet; der erbt den Schreib-Deskriptor. Vorher (Stand `f9c2cf29`, je Prozess `-test.count=1`): mit `-test.parallel=4` 0 von 30 ohne und 0 von 30 mit 16 Rechenschleifen; mit `-test.parallel=16` 0 von 20 ohne und 6 von 120 (2/20, 3/40, 1/60) mit 16 Rechenschleifen; jede gelesene Meldung war `Binary nicht startbar` (die Meldungen von 2 roten Prozessen sind nicht gelesen), keine eine Dauer. Die Rechenschleifen laufen im selben Container (`BEO-REPO/raten-messung-mit-zusatzlast-im-selben-container`), Load Average des Hosts dabei 1,6 bis 7,1. Nachher: 0 von 5 Prozessen ohne und 0 von 30 mit 16 Rechenschleifen (Load Average 2,7 bis 7,6); ein Lauf des Tests dauert rund 28 s. `t.Parallel` steht in `tools/pruefung` an keiner weiteren Stelle. Außerhalb: `tools/gegenproben` führt Fälle nebenläufig und schreibt je Fall ausführbare Skripte, dieselbe Form ohne gesehenes Rot (§6). Akzeptiertes Negativ: die obere Schranke der Dauer bleibt eine Uhr-Schranke; Folge: unter fremder Last ein Rot der Stufe `pruefung`, das ein zweiter Lauf nicht zeigt (nicht gesehen). Die Fänger des Zeittests bleiben: `WaitDelay` 2 s und „Warten zählt zur Grenze“ rot.

**Größe:** 1310 Zeilen (Summe aus `git diff --numstat c3407bae..<letzter Commit>` über `tools/pruefung` und `tools/gegenproben`, Tests eingeschlossen; davon `handbuch_ablauf_test.go` 999), Marke 2000.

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

**Schnitt vor dem Code (Planner, 2026-12-01), ersetzt „einmal“ der Entscheidung oben:** Das Kapitel kommt in zwei Lieferungen. Teil 1 (dieser Slice) liefert die Zeilen des Starts und die Senke, Teil 2 ([slice-handbuch-telemetrie-anfragen](../open/slice-handbuch-telemetrie-anfragen.md)) die Zeile des Gesamtspans. Die Gründe (a) und (b) bleiben erfüllt, beide Einbau-Slices liegen in `done/`; Grund (c) gilt nicht mehr, die Gate-Kette ist zweimal nacheinander belegt. Grund des Schnitts: ungeschnitten liegt die Schätzung des Architect über der Schnittgrenze nach `SPEC-128` Nr. 1 (Tabelle unten), und die Naht ist am Code bestätigt.

**Gate-Kette (Nr. 7 der Übergangsregeln):** Linie C, Kettenslice. Er ändert `tools/` (Programm `pruefung`, Stufe `handbuch`), `tools/gegenproben/` und den Stempel `harness/gegenproben.stempel`, also Pfade aus Nr. 7; er läuft nie zugleich mit einem anderen Kettenslice und liegt in der Reihenfolge von `welle-benutzerhandbuch` §5 nach `slice-handbuch-mock` und vor `slice-handbuch-abnahme`. Ändert der Architect das `Dockerfile` oder `Makefile` zusätzlich, steht das in §3.

**Größenmarke** (`AGENTS.md` §3.14; Planner, 2026-12-01, vor dem ersten Code-Commit): Die Marke gilt für Teil 1 und steht im Block unten (Zeilen 1 bis 15 der Tabelle in §3, `produktcode` und `fakes` nach den Angaben des Architect, Basis ist der Commit, der den Vertrag abschließt, `c3407bae`). Die Schnittfrage nach `SPEC-128` Nr. 1 stellt sich für Teil 1 nicht. Metrik: Summe aus Einfügungen und Löschungen von `git diff --numstat <Basis>..<letzter Commit des Slice>` über die Pfade des Blocks, Tests eingeschlossen; Kapitel, Beispiele und Vertrag zählen nicht (`SPEC-128` Nr. 3 m). Nebenläufig zählt der Lauf mit Signal, weil das Werkzeug ein Binary startet und beendet. Mit den Zeilen 26 bis 29 (§3, nach dem ersten Code-Commit) ergibt die Tabelle mehr als `schaetzung`; Block und Marke bleiben, `make groessenmarke` nennt den Unterschied als Hinweis (`SPEC-128` Nr. 5 c).

```groessenmarke
pfad: tools/pruefung
pfad: tools/gegenproben
produktcode: 200
fakes: 0
basis: c3407bae
schaetzung: 1420
marke: 2000
```

**Angaben des Architect zur Größenmarke** (2026-12-01; Block und Marke setzt der Planner):

| Teil | Zeilen der Tabelle (nebenläufig / andere) | `fakes` | `produktcode` | *S* | *M* |
|---|---|---|---|---|---|
| 1 (Zeilen 1 bis 15) | 4 / 11 | 0 | 200 | 1420 | 2000 |
| 2 (Zeilen 16 bis 25) | 2 / 8 | 1 (Ersatz-Dienst) | 140 | 1150 | 1600 |
| ungeschnitten | 6 / 19 | 1 | 340 | 2570 | 3500 |

Pfade (`pfad`): `tools/pruefung`, `tools/gegenproben`. Ungeschnitten liegt *S* über der Schnittgrenze von `SPEC-128` Nr. 1. **Naht am Code bestätigt:** Teil 1 (Format `--- Ablauf` mit `signal`, Lauf, M1, Platzhalter, H12 bis H14, Zeittest, Beispiele Start und beide Warnungen) ist für sich lieferbar; Teil 2 (`anfrage`, `header`, `body`, M2, M3, H15, H16, Beispiel Anfrage) fügt nur hinzu, erweitert aber dieselben drei Stellen (Leser, Lauf, Maske) und folgt darum erst nach Teil 1 in `done/`, nie neben ihm. Im Teil 1 ist eine Zeile `anfrage` ein Verstoß der Beispiel-Datei.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): nur vor dem Code über der Schnittgrenze nach `SPEC-128` Nr. 1; der Schnitt ist genommen. Die Naht (Planner, 2026-12-01, vom Architect am Code bestätigt): Teil 1 liefert Maske und Signal-Lauf samt der Behandlung von `TestHandbuchZeitgrenzeUndWarten` und im Kapitel die Zeilen des Starts und die Senke; Teil 2 liefert die Anfragen an den Listener und im Kapitel den Gesamtspan samt dem Beispiel zu Query-Literal und Header-Wert, nach Teil 1 in `done/`. Die Naht vom 2026-11-21 (Signal-Lauf samt Anfragen gegen die Maske) trägt nicht: Ein Signal-Lauf ist ohne die Maske nicht ausdrückbar (§1, Sendung von `slice-handbuch-mock`), der erste Teil wäre allein nicht lieferbar. Vorab benannter Teil nach dem Code: das Kapitel samt Beispiel-Dateien als eigener Commit nach dem Werkzeug (zählt nicht zur Marke).
- `in-progress` → `open` (blockiert): Das Binary kann in der Stufe `handbuch` seine Listener nicht binden (dann ist kein Dauerlauf belegbar), oder die Erweiterung lockert ein Gate oder ändert das `Dockerfile`, während ein anderer Kettenslice die Kette hält.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Die DoD ist vollständig, `make gates` und `make gegenproben` sind grün, `make handbuch-check` fährt die Beispiele des Kapitels gegen das gebaute Binary, und je Zusage der Zeilen 1 bis 12 und 26 bis 29 ist eine Mutation rot gesehen (`AGENTS.md` §3.10); die Closure-Notiz mit Lerneintrag liegt vor. Der Slice gehört zu `welle-benutzerhandbuch` (Kapitel zu den Logzeilen, Closure-Trigger dort §3) und ist kein Kriterium von `welle-betrieb`.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- Die Erweiterung von `SPEC-200` (Signal, Anfragen, Maske) braucht den Architect vor dem Code; sie ändert `pruefung handbuch`, seine Gegenproben und das Format der Beispiel-Datei und ist keine Entscheidung des Implementers (`AGENTS.md` §3.12) — **Ausgang:** entfallen: `SPEC-200` ist vor dem Code erweitert (§3, *Entscheidungen des Architect*).
- Anfragen an den Listener und der Lauf mit Signal: bei `slice-handbuch-mock` entschieden — **Ausgang:** eingetreten als Sendung an diesen Slice (§1, 2026-11-30); der Lauf mit Signal bleibt hier, die Anfragen sind mit dem Schnitt an [slice-handbuch-telemetrie-anfragen](../open/slice-handbuch-telemetrie-anfragen.md) weitergegeben.
- Die Zeilen von `odata.mock.query`, `odata.workspace.mutation` und der Einträge des Dienstes `workspace` bleiben ohne Beispiel, solange kein Beispiel einen Workspace herstellt (§1); das Kapitel sagt sie nicht, obwohl das Binary sie schreibt (`welle-betrieb` §5, Punkt c nannte sie ausdrücklich) — **Ausgang:** entfallen: entschieden ist (c), die Zeilen bleiben ohne Kapitel, es gibt keinen Folge-Slice; die Folge ist ein akzeptiertes Negativ (`SPEC-200` Nr. 14 m). **Herkunft:** Entscheidung des Orchestrators vom 2026-12-01 nach der Empfehlung des Architect, als Anwendung der allgemeinen Genehmigung des Users vom 2026-11-30 („deine Empfehlungen sind genehmigt“); keine Einzelantwort des Users zu dieser Frage, nach Angabe des Orchestrators ihm gemeldet. Verworfen: (a) Aussage ohne gebundenes Beispiel (`SPEC-200` Nr. 1 lässt sie nicht zu, sie änderte die bindende Regel des Users); (b) vorbefüllter Zustand von `DATA_DIR` im Beispiel-Format (Bestand aus Datenbank und Blobs oder eine Folge von Starts samt Upstream und Token, für drei Zeilenarten). Die Frage kommt wieder, wenn ein Betreiber die Zeilen vermisst.
- Der Gesamtspan entsteht nicht für eine abgewiesene Anfrage (ohne Workspace-Header oder mit unbekanntem Workspace), oder `slice-telemetry-einbau-gateway` schreibt ihn anders, als §4 annimmt — **Ausgang:** entfallen für diesen Slice: mit dem Schnitt an [slice-handbuch-telemetrie-anfragen](../open/slice-handbuch-telemetrie-anfragen.md) §6; Teil 1 braucht keine Span-Zeile.
- `anfrage`, `header` und `body` sind in Teil 1 ein Verstoß der Beispiel-Datei (§4, Naht; Zeile 2 in §3), und M2 und M3 wirken noch nicht (Randform ohne Ort im Vertrag, `AGENTS.md` §3.12) — **Ausgang:** entfallen: entschieden und im Vertrag (`SPEC-200` Nr. 6 e, Absatz *Solange die Anfragen nicht geliefert sind*, 2026-12-01, Architect); die Streichung des Absatzes ist an [slice-handbuch-telemetrie-anfragen](../open/slice-handbuch-telemetrie-anfragen.md) §1 gesendet.
- Die Maske macht das Beispiel wertlos (ein maskierter Wert, der die Aussage trägt, oder eine Maske, die jede Zeile gleich macht) — `BEO-REPO/vertrag-sagt-mehr-zu-als-ein-gate-prueft`, `verkörpert` in `AGENTS.md` §3.15 — **Ausgang:** entfallen für Teil 1: maskiert ist allein `time` und allein in der Ausgabe des Binary; die Zeilen 9 bis 12 der Tabelle fangen Form, Platzhalter, Seiten und den Rest der Zeile (die Lücken aus Review F-3 und Verifikation V-3 sind mit Fängern geschlossen). M2 und M3 führt [slice-handbuch-telemetrie-anfragen](../open/slice-handbuch-telemetrie-anfragen.md) §6 als eigenes Risiko.
- Zeilen gleichzeitiger Aufrufe stehen in unbestimmter Reihenfolge (`SPEC-232` Nr. 5 d); ein Beispiel mit mehreren Anfragen zugleich wäre nicht reproduzierbar (`LH-QA-06`) — **Ausgang:** entfallen: entschieden, nicht ausdrückbar (`SPEC-200` Nr. 7 g, 14 m); die Anfragen liegen mit dem Schnitt bei Teil 2.
- Das Handbuch sagt mehr zu, als ein Test prüft: Aussagen über nicht geschriebene Zeilen (Stufen unter INFO, Bodies) lassen sich als Beispiel nicht belegen — **Ausgang:** entfallen: das Kapitel führt keine solche Aussage (§3, Entscheidung 4); Review `2026-12-01-slice-handbuch-telemetrie-review` (Negativbefund zu `docs/user`) und Verifikation (Zeilen des Kapitels am gebauten Binary) fanden keine. Die Aufgabe des Kapitels ist weiter gefasst als seine Zeilen; sie steht unten als eigene Zeile (V-6).
- Zuordnung der Welle: `welle-benutzerhandbuch` statt `welle-betrieb`; `welle-betrieb` §3 verlangt, dass das Handbuch alles abdeckt, was das Binary dieser Welle kann — **Ausgang:** entfallen: entschieden (Planner, 2026-11-21, Muster `slice-handbuch-mock` und `welle-mock`): der Slice ist ein Kettenslice der Linie C und hinge `welle-betrieb` an die Gate-Kette; `welle-betrieb` §3 nennt das Kapitel zu den Logzeilen ausdrücklich nicht als Kriterium (Eintrag im selben Commit); die Zuordnung ändert der User, wenn er sie anders will.
- Die Gate-Kette ist belegt, wenn der Slice startet (`slice-handbuch-mock` davor, weitere Kettenslices in `open/`) — **Ausgang:** entfallen: beim Start liegt kein Slice in `in-progress/`, beide Vorgänger sind gemergt (§4, *Beim Start geprüft*).
- `TestHandbuchZeitgrenzeUndWarten` verlangt je Zelle eine Dauer in einem Fenster von 0,65 s bei 16 parallelen Fällen; ein Rot ist einmal gesehen, die Ursache nicht gemessen (Sendung, §1; `BEO-REPO/test-fremden-pakets-flackert-unter-last`). Der neue Lauf mit Signal ändert dasselbe Programm; ein weiteres Fenster lockert den Fänger (`BEO-REPO/anpassung-eines-bestehenden-tests-lockert-seinen-faenger`) — **Ausgang:** entfallen: die Ursache ist gemessen (`text file busy` bei gleichzeitigen Fällen, nicht das Fenster) und entfernt (`t.Parallel` gestrichen), Zellen, Fenster und Schranken sind unverändert (§3, *Zeittest*). Grenze: Review (F-7) und Verifikation haben das Rot nicht nachgestellt, ein CI-Lauf liegt nicht vor; die obere Schranke bleibt als akzeptiertes Negativ eine Uhr-Schranke.
- `tools/gegenproben` führt Fälle nebenläufig und schreibt je Fall ausführbare Skripte, während andere Fälle Prozesse starten: dieselbe Form wie beim Zeittest (`text file busy`), ohne gesehenes Rot; H12 bis H14 fügen drei Fälle hinzu (`BEO-REPO/form-eines-behobenen-flackerns-steht-in-weiteren-tests`) — **Ausgang:** weiter offen: die Form steht unverändert, ein Rot ist nicht gesehen. Register `BEO-REPO/form-eines-behobenen-flackerns-steht-in-weiteren-tests` (mit diesem Slice 3×, Ausgang beim Lese-Schritt der nächsten Welle-Closure).
- `make gegenproben` ist im Zweig nicht gefahren (Anweisung des Orchestrators); die Fälle H1 bis H14 und die Tests der Fallnamen und Hüllen liefen als `go test` gegen `pruefung`, H12 bis H14 auch gegen mutiertes `pruefung`; der DoD-Punkt `make gegenproben` ist offen — **Ausgang:** weiter offen: der Lauf samt Stempel ist der Integrationsschritt nach dem Merge (Übergangsregeln Nr. 2, Adresse: Orchestrator); kein Sensor ruft ihn. Register `BEO-REPO/pflichtlauf-neben-der-gate-kette-ohne-traeger`.
- Der Lauf mit Signal hängt an Zeit und Ports (Bereitschaft vor dem Signal, Ende nach dem Signal, belegter Port, Last durch parallele Läufe); er wäre dann nur im Glück grün (`BEO-REPO/nebenlaeufiger-lauf-nur-im-glueck-gruen`, `verkörpert` in `AGENTS.md` §3.10) — **Ausgang:** entfallen: entschieden ist die Reihenfolge ohne Schlaf (Warten auf die Zeilen des Starts), Dateien nacheinander, eigene Netz-Namensräume der Stufe (`SPEC-200` Nr. 7 f), Negative 14 k und l; geliefert: Raten in §3 (*Lieferung*), die Tests öffnen keine Ports, das Ersatz-Binary ist ein Skript. Review `2026-12-01-slice-handbuch-telemetrie-review` fand an Reihenfolge, Zeitgrenze, Datenrennen und Selbstende nichts, `make handbuch-check` lief frisch grün; die Uhr-Schranken und der Zweig im Wettlauf stehen als akzeptierte Negative mit Maß in §3 (*Ungefangen*). Ein CI-Lauf liegt nicht vor.
- Die DoD verlangte, dass „die Gegenproben zu `pruefung` je Zusage eine Mutation“ fangen; der Vertrag führt für die Verdrahtung einzelne Fälle, jede weitere Zusage fangen die Tests von `pruefung` (wie bei H1 bis H11). Ein Fall je Zeile der Tabelle verlängerte `make gegenproben` ohne neuen Fänger — **Ausgang:** entfallen: der Wortlaut der DoD ist angeglichen (Planner, 2026-12-01: H12 bis H14 und die Tests; H15 und H16 bei Teil 2).
- Das Kapitel unterliegt den Mengen A bis C von `SPEC-200` (Nr. 10 bis 12; die Menge C gilt auch in Zitaten, Nr. 13 c); eine Zeile des Binary mit einer Kennung der Planung wäre ein Befund am Binary, nicht am Handbuch — **Ausgang:** entfallen: `make handbuch-check` ist mit den drei Beispielen des Kapitels grün (Verifikation, `pruefung` und `handbuch` ohne Cache); keine Zeile des Binary trifft die Mengen.
- Zwei Lesarten standen im Code und in den Tests, nicht im Wortlaut von `SPEC-200` (Review `2026-12-01-slice-handbuch-telemetrie-review`, F-5): welche Zeilen der Ausgabe zu *k* zählen, und ob M1 in einer letzten Zeile ohne `\n` ersetzt — **Ausgang:** entfallen: entschieden wie geliefert und im Vertrag (Architect, 2026-12-01; `SPEC-200` Nr. 7 f: an jeder Stelle; Nr. 7 h: auch in der letzten Zeile ohne `\n`). Keine der Lesarten ändert Grün oder Rot: Eine solche Ausgabe gleicht keiner Datei mit `--- Ablauf`. Code und Verhalten der Tests bleiben.
- Der Kommentar in `tools/pruefung/handbuch_ablauf_test.go` (`TestHandbuchAblaufMaskeForm`) sagt, `SPEC-200` Nr. 7 h nenne die letzte Zeile ohne Zeilenende nicht; Nr. 7 h nennt sie (`AGENTS.md` §3.7, §3.9). Zu ändern ist allein der Kommentar (der Architect schreibt keinen Code) — **Ausgang:** entfallen: der Kommentar nennt Nr. 7 h (Implementer, 2026-12-01, Auflage V-2 aus `2026-12-01-slice-handbuch-telemetrie-verifikation`).
- Das Kapitel nennt als Aufgabe die Zeilen, die der Dienst beim Start auf die Fehlerausgabe schreibt; die Zeile `start: gespeicherter Service weicht von der Konfiguration ab` erreicht ein Beispiel ohne vorbefülltes Datenverzeichnis nicht, das Kapitel sagt sie nicht (`2026-12-01-slice-handbuch-telemetrie-verifikation`, V-6) — **Ausgang:** eingetreten: die Aufgabe liest sich weiter als die gezeigten Zeilen. Folge-Slice [slice-handbuch-abnahme](../open/slice-handbuch-abnahme.md) (dort §1, Sendung dieses Slice).
- Randformen (`AGENTS.md` §3.12, §3.16): Raster unten; alle Nummern in `SPEC-200` — **Ausgang:** entfallen: die zwei Lesarten ohne Ort, die das Review fand (F-5), sind im Slice entschieden und stehen in `SPEC-200` (Zeile oben); die Verifikation nennt keine weitere. Die Randformen der Anfragen führt [slice-handbuch-telemetrie-anfragen](../open/slice-handbuch-telemetrie-anfragen.md) §6 in eigenem Raster.

| Operation | fehlender Wert | leerer Wert | unbekannter oder fremder Wert | Abbruch | Wiederholung |
|---|---|---|---|---|---|
| Maske im Beispiel-Format lesen | `SPEC-200` Nr. 7 h (ohne Platzhalter bleibt der echte Wert rot) | gilt nicht: der Platzhalter ist ein fester Text ohne Parameter (Nr. 7 h) | Nr. 7 h (anderer Platzhalter ist Text, „Alles andere bleibt byte-gleich“) | gilt nicht: reiner Text, kein Lauf | Nr. 7 h (je Zeile, je Regel höchstens einmal) |
| Zeile der Fehlerausgabe gegen Beispiel und Maske vergleichen (Feld fehlt, doppelt, leer, fremd; Zeile kein JSON-Objekt) | Nr. 7 h („Fehlt der Wert …“) | Nr. 7 h (Form nicht erfüllt) | Nr. 7 h (andere Form, Stelle oder Zeile bleibt unverändert; Platzhalter in der Ausgabe) | Nr. 7 d, 7 f (Vergleich byte-gleich, eine letzte Zeile ohne Zeilenende gleicht nie der Datei; Zeitgrenze); Nr. 7 h (M1 ersetzt auch in ihr) | Nr. 7 h (zweites Vorkommen in der Zeile bleibt stehen) |
| Lauf mit Signal beenden | Nr. 6 e (Signal Pflicht) | Nr. 6 e (`signal` ohne Wert, leerer Abschnitt) | Nr. 6 e (anderes Signal), 7 d (anderer Ausgangswert, `Signal`), 7 f (Zeile ohne `time=` vor einer gezählten) | Nr. 7 f (Ende vor der Bereitschaft; Zeitgrenze), 14 k | Nr. 6 e (zweite Signalzeile), 14 m |
| Beispiel des Kapitels binden (Handbuch gegen Datei) | Nr. 5 b, 5 d, unverändert | Nr. 5 b, 6, unverändert | Nr. 5 d, 13 c (Zeilen des Ablaufs im Zaun) | gilt nicht: reiner Lesevorgang | Nr. 5 d, 7 a (mehrere Blöcke, ein Lauf) |

Die Zeile *Anfrage im Lauf stellen* steht in [slice-handbuch-telemetrie-anfragen](../open/slice-handbuch-telemetrie-anfragen.md) §6; in diesem Teil gilt sie nicht, weil `anfrage` ein Verstoß ist (`SPEC-200` Nr. 6 e).

Zusatztabelle (mehrere Verstöße und Befunde):

| Paar oder Fall | Folge | Fänger (Zeile der Tabelle in §3) |
|---|---|---|
| zwei Verstöße des Formats in einer Datei | ein Befund `Beispiel-Datei ungültig` (Nr. 6 d) | 1, 2 |
| Platzhalter in der Ausgabe und Abweichung der Standardausgabe oder des Ausgangswerts | beide Befunde (Nr. 7 d, 7 h) | 10 |
| zwei Dateien mit demselben Port | nacheinander, beide grün (Nr. 7 f) | 28, Test `Nacheinander`: er fängt die Gleichzeitigkeit zweier Läufe, nicht den Port, sein Ersatz-Binary öffnet keinen. Am Binary nutzen die drei Beispiele des Kapitels die Vorgabe von `LISTEN` und laufen in `make handbuch-check`; gegen Gleichzeitigkeit ist das kein Fänger |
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

**Closure** (Planner, 2026-12-01, Zweig `slice-handbuch-telemetrie`, Stand `b27a6e54`; `main` `71add0e7` ist enthalten). Geliefert (Teil 1 des Schnitts vom 2026-12-01):

- in `SPEC-200` und `pruefung handbuch` der Abschnitt `--- Ablauf` mit `signal`, der Lauf, der den Dauerlauf mit dem Signal beendet, die Maske M1 der Textzeile und der Befund zum Platzhalter (`LH-QA-05`), mit den Gegenproben H12 bis H14 ([ADR-0005](../../adr/0005-gegenproben-ausserhalb-der-gate-kette.md));
- das Kapitel *Logzeilen* mit drei gebundenen Beispielen: `start: bereit`, die Warnung zum Upstream, die Warnung des Admin-Listeners, jeweils mit leerer Standardausgabe (`LH-QA-05`, `LH-RB-04`, `LH-RB-01`);
- `TestHandbuchZeitgrenzeUndWarten` ohne gleichzeitige Fälle, Schranken unverändert (§3, *Zeittest*).

Produktcode unter `src/` und `spec/` ändert der Slice nicht. Anfragen an den Listener, M2, M3, H15, H16 und die Zeile des Gesamtspans liegen bei [slice-handbuch-telemetrie-anfragen](../open/slice-handbuch-telemetrie-anfragen.md).

**Prüfrunden und ihre Reichweite** (je einmal):

- Review `2026-12-01-slice-handbuch-telemetrie-review` (Stand `bfb2e427`): 1 HIGH, 3 MEDIUM, 2 LOW, 3 INFO. F-1 bis F-9 von der Verifikation als geschlossen oder erledigt bestätigt.
- Verifikation `2026-12-01-slice-handbuch-telemetrie-verifikation` (Stand `17e9b1d8`): Liefer-Punkte geliefert, kein falsches Grün; Auflagen V-1 (MEDIUM) und V-2 (LOW) vor dem Merge, dazu V-3 und V-4 (LOW), V-5 und V-6 (INFO). V-1 bis V-5 sind in `b27a6e54` geliefert (allein Tests, ein Kommentar und der Plan), V-6 geht an die Abnahme (§6).
- **Nicht erneut geprüft:** `b27a6e54` haben weder Review noch Verifikation gesehen; die neuen Fänger und ihre Mutationen sind allein vom Implementer belegt (§3, *Auflagen der Verifikation*). Die Raten in §3 hat die Verifikation nicht nachgemessen. Der Planner hat die Berichte und den Diff der Auflagen gelesen und keine Mutation und keine Probe am Binary gefahren.

**Gates:** Der Stempel `.harness/state/gates-passed.head` im Worktree nennt `b27a6e54`; welche Stufen dabei aus dem Cache kamen, liegt dem Planner nicht vor. Die Verifikation hat an `17e9b1d8` die 20 Ziele aus `GATE_CHECKS` einzeln grün gefahren, `handbuch`, `test` und `race` ohne Cache, `lint` aus dem Cache. Für die Closure sind `make docs-check`, `make zeichen-check` und `make groessenmarke` gefahren, `make gates` auf den Commits der Closure nicht. `make gegenproben` ist nicht gefahren; H1 bis H14 liefen allein als `go test` gegen `pruefung`. Ein CI-Lauf liegt nicht vor.

**Größe:** Messung **1310** gegen Marke 2000 (`make groessenmarke`: ok; Basis `c3407bae`), Schätzung vor dem Code 1420; mit den nachgetragenen Zeilen 26 bis 29 ergibt die Tabelle 1750 (Hinweis, `SPEC-128` Nr. 5 c). Messung durch Schätzung 0,92.

**Was funktioniert hat:** Die Rate des Zeittests wurde gemessen, bevor etwas geändert wurde: Jede gelesene Meldung war `text file busy` und keine Dauer. Ein weiteres Fenster, die naheliegende Änderung, hätte den Fänger gelockert und das Rot gelassen. Der Schnitt vor dem Code hielt: Teil 1 ist für sich lieferbar, und die Rückführung wurde nicht gebraucht.

**Was anders ging als geplant:**

- Vier Zeilen der Tabelle *Zusage · Fänger* (26 bis 29) kamen nach dem ersten Code-Commit dazu: Für die zweite Aufrufstelle des Binary gab es Fänger ohne Zeile und Zusagen ohne beides.
- Nr. 4 der [Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln) weist Roadmap und Register dem Integrationsschritt zu; die Closure schreibt sie im Slice-Zweig vor dem Merge (Anweisung an den Planner). Eine parallele Closure kann sich damit in der Zeile *In Arbeit* der Roadmap überschneiden.

**Lerneintrag** (`modul-05-planning-harness.md` §Closure- und Lerneintrag-Regeln; keine Regel ist verkörpert, darum kein Anker):

- Neuer Sensor (`LH-QA-05`, `LH-RB-04`): `make handbuch-check` bindet auch Dauerläufe (`SPEC-200` Nr. 6 e, 7 f, 7 h): Ein Start, der einen Listener öffnet, steht als geprüftes Beispiel im Handbuch, mit der Zeit als einzigem maskierten Wert. Fälle H12 bis H14 in `tools/gegenproben`.
- Benannte Spec-Lücke (`LH-QA-05`): Die Zeile `start: gespeicherter Service weicht von der Konfiguration ab` ist als Beispiel nicht ausdrückbar, weil das Format kein vorbefülltes Datenverzeichnis und keine Folge von Starts kennt (`SPEC-200` Nr. 6 d, 14 m); das Handbuch kann sie nach Nr. 1 nicht nennen.
- Gezählt, nicht verkörpert: Eine neue Aufrufstelle erbt jede Zusage der alten (Argumente, Umgebung, Verzeichnis, Standardeingabe, Zeitgrenze, offene Ströme). Die Fix-Runde zu F-2 deckte die genannten Elemente; die Zeitgrenze an derselben Stelle blieb ohne Fänger, und der Plan sagte das Gegenteil (V-1; `AGENTS.md` §3.15, §3.17).
- Gezählt, nicht verkörpert: Tests, die gleichzeitig ausführbare Skripte schreiben und Prozesse starten, scheitern unter Last an `text file busy`; das Rot sieht wie ein Zeitfehler aus, solange die Meldung nicht gelesen ist.

**Register:** je eine Datei `evidence/slice-handbuch-telemetrie.md` in `BEO-REPO/kommentar-beschreibt-die-verworfene-alternative` (F-1, 2×), `vertrag-sagt-mehr-zu-als-ein-gate-prueft` (F-2, F-3, V-1), `kommentar-nennt-mehr-elemente-als-der-test-prueft` (F-4, V-1), `fix-deckt-die-genannte-mutation-nicht-die-klasse` (V-1, V-3, V-4), `randform-erst-im-review-entschieden` (F-5), `form-eines-behobenen-flackerns-steht-in-weiteren-tests` (§6) und `pflichtlauf-neben-der-gate-kette-ohne-traeger` (§6). `test-fremden-pakets-flackert-unter-last`: kein neuer Beleg, `state.md` nennt die Lieferung zum Zeittest. **Schwelle neu erreicht:** `form-eines-behobenen-flackerns-steht-in-weiteren-tests` (3×); den Ausgang setzt der Lese-Schritt der nächsten Welle-Closure.

**Finding-Klassen des Reviews:** Kommentar über die verworfene Alternative · Zusage ohne Fänger an der zweiten Aufrufstelle · Lockerung der Maske ohne Fänger · Kommentar oder Plan nennt mehr als der Test · Randform ohne Ort im Vertrag · Rate unter der verlangten Wiederholung.

**Folge-Slices:** keiner neu angelegt. Sendungen: an [slice-handbuch-abnahme](../open/slice-handbuch-abnahme.md) die Aufgabe des Kapitels *Logzeilen* (V-6, dort §1); an [slice-handbuch-telemetrie-anfragen](../open/slice-handbuch-telemetrie-anfragen.md) zusätzlich zu den Sendungen des Schnitts die Prosa des Kapitels und der Fänger mit Namen (dort §1 f und g). Beide Ausschlussabschnitte sind vorher gelesen, keiner trifft die Sendung.

**Risiken aus §6:** jede Zeile trägt *eingetreten*, *entfallen* oder *weiter offen*; die Zeile zu V-6 (*eingetreten*) zeigt auf [slice-handbuch-abnahme](../open/slice-handbuch-abnahme.md), die zwei Zeilen *weiter offen* auf das Register.

**Drei Paarungen:** Anker (kein Feld `liegt in`, nichts zu prüfen) · Folge-Slice (jeder genannte besteht als Datei im Planungs-Baum) · Register (jede in dieser Notiz genannte Kennung besteht als Verzeichnis mit nicht leerem `evidence/`). Die Welle-Closure prüft erneut.

**Stand der Welle:** [welle-benutzerhandbuch](../welle-benutzerhandbuch.md) bleibt offen; `slice-handbuch-telemetrie-anfragen` und `slice-handbuch-abnahme` liegen in `open/`.

**Offen für den Integrationsschritt:** Merge nach `main`; `make gates` im Hauptbaum mit frisch ausgeführten Stufen `test`, `race` und `handbuch`; `make gegenproben` samt Stempel (`tools/` ist geändert; zugleich der erste absehbare Anlass einer Messung ohne Export); CI-Lauf nach einem Push auf Anweisung des Users.

**Nach dem Merge startbar:** [slice-handbuch-telemetrie-anfragen](../open/slice-handbuch-telemetrie-anfragen.md): Bedingung erfüllt, sobald dieser Slice in `main` liegt und kein anderer Kettenslice in Arbeit ist; vor dem Code gleicht der Architect Tabelle, Raster und `SPEC-200` gegen Teil 1 ab, und der Planner setzt die Marke. [slice-handbuch-abnahme](../open/slice-handbuch-abnahme.md) folgt nach der Reihenfolge der Welle (§5) erst nach Teil 2.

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
- Betrieb und Größe: `BEO-REPO/berichtigung-erreicht-nicht-jede-stelle` (69×, §3.9), `BEO-REPO/betriebsregel-fuer-repo-dateien-verletzt` (25×), `BEO-REPO/werkzeug-eingabe-setzt-escape-in-zeichen-um` (5×, §3.18; Beispiel-Dateien), `BEO-REPO/schaetzformel-unterschaetzt-werkzeug-mit-prozessen` (2×, offen; trifft die Marke dieses Slice), `BEO-REPO/marke-beim-start-nicht-gesetzt` und `BEO-REPO/marke-nach-dem-ersten-code-commit-ersetzt` (je 1×; die Marke folgt dem Architect in eigenem Commit vor dem ersten Code-Commit).

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
