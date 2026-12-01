# Slice slice-redaction-http10: HTTP/1.0 mit Transfer-Encoding nicht mit Chunk-Rahmen speichern

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** ohne Welle, aus demselben Grund wie bei [slice-redaction-restformen](../done/slice-redaction-restformen.md): keine Closure-Bedingung, die von der DoD verschieden ist.

**Bezug:** `LH-QA-04` (Datensicherheit), `LH-FA-14` (Schutz sensibler Aufzeichnungsdaten), `LH-RB-04` (Schutz von Daten und Zugangsdaten). Keine ADR.

**Berührte Spec-Stellen:** `LH-FA-14.a` in der Spezifikation · `SPEC-115` Nr. 2 (*Kopfzeilen zum Lesen des Bodys mit Leerzeichen am Ende*) und *Ungeprüft* · `SPEC-118` *Ungeprüft* · `SPEC-119` Nr. 6 · `SPEC-120` Nr. 5 und 7 · `SPEC-121` Nr. 5 und 7 · `SPEC-136` *Ungeprüft*. Welche Stelle die Regel trägt, bestimmt der Architect (§6); die Liste ist der Kandidatenkreis.
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie.

**Verantwortlich:** — bis zur Priorisierung.

**Autor:** pt9912. **Datum:** 2026-12-01.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Bei neuen Aufzeichnungen steht der Body einer Nachricht mit Protokollversion unter 1.1, die `Transfer-Encoding` trägt, nicht mehr mit Chunk-Rahmen oder gepackt im Datenverzeichnis.

**Befund** (V1-1, MEDIUM, `2026-12-01-redaction-v1-nachpruefung-verifikation`, `main` `cf860a2c`, am Binary gemessen): Eine Upstream-Antwort `HTTP/1.0` mit `Transfer-Encoding: chunked` wird mit den Chunk-Rahmen gespeichert und so an den Client gegeben. Zerteilt der Rahmen einen gelisteten Namen, steht der Wert im Klartext unter `DATA_DIR`. Dieselbe Antwort als `HTTP/1.1` ist entrahmt. Gezeigt am `$value`; andere Typen sind mit dieser Form nicht gefahren. Auslöser ist ein Upstream, der das Protokoll verletzt; an keinem Dienst gemessen. Die bekannte Grenze des Lastenhefts zu gepackten Inhalten und Chunk-Rahmen deckt den Fall nicht: sie setzt voraus, dass keine passende Kopfzeile es sagt, hier steht sie auf dem Draht.

**Ursache** (der Bericht schließt sie aus dem Verhalten; der Planner hat danach den Quelltext der Standardbibliothek im gepinnten Image gelesen, nicht gemessen): `parseTransferEncoding` in `net/http/transfer.go` entfernt die Kopfzeile `Transfer-Encoding` und wertet sie bei einer Version unter 1.1 nicht aus. Aus dem Quelltext folgt, ebenfalls nicht gemessen: (a) das gilt für Antwort und Anfrage; (b) es gilt für jeden Wert, nicht allein `chunked`, also bliebe auch ein allein so angekündigtes `gzip` gepackt; (c) bei einer Anfrage mit `Content-Length` stehen die Rahmen im gelesenen Body; (d) Aufnahme und Dienst sehen danach keine Spur der Kopfzeile, allein die Version.

**Entscheidung:** härten (fail-closed), nicht als Grenze führen. **Herkunft:** Entscheidung des Orchestrators nach seiner Empfehlung, in Anwendung der Genehmigung des Users („deine Empfehlungen sind genehmigt“), dem User gemeldet; eine Antwort des Users zu genau diesem Punkt liegt nicht vor ([offene Entscheidungen](../offene-entscheidungen.md), Eintrag Nr. 52). Das Lastenheft ändert sich nicht.

**Liefert:** Der Body einer solchen Richtung wird nicht gespeichert. Wie der Fall erkannt wird, wie weit die Regel reicht und was an den Client geht, entscheidet der Architect vor dem Code (§6, offene Entscheidungen 1 bis 5); die Regel steht danach in der Spezifikation und wird hier nicht wiederholt.

**Folgen im Betrieb:** hängen an der Entscheidung zur Erkennung (§6, offene Entscheidung 1) und stehen nach ihr hier und im Handbuch. Bestehende Datenverzeichnisse behalten den Klartext.

**Sendungen an diesen Slice** (Planner, 2026-12-01, `AGENTS.md` §3.13), beide aus `2026-12-01-redaction-v1-nachpruefung-verifikation`:

- V1-1 (oben);
- V1-2 (INFO): Ein Kopfzeilenname mit **Tabulator** am Ende ist für den Upstream-Client keine HTTP-Antwort (502). `SPEC-115` Nr. 2 sagt auch für diese Form, der Body werde unverändert weitergeleitet; das kann am Binary nicht eintreten. Der Architect berichtigt den Wortlaut im selben Schritt oder nennt, warum er bleibt (§6, offene Entscheidung 6). Kein Code.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Gepackte Bytes oder Chunk-Rahmen ohne passende Kopfzeile — bekannte Grenze (Lastenheft 0.18.0, [offene Entscheidungen](../offene-entscheidungen.md) Nr. 41); keine Kopfzeile meldet den Fall.
- Eine Änderung am Lastenheft — entschieden ist Härten.
- Das Entrahmen oder Entpacken eines solchen Bodys, um ihn doch zu speichern — die Entscheidung ist fail-closed; die Rahmung einer Nachricht zu deuten, die das Protokoll verletzt, wäre ein eigener Leser fremder Bytes.
- Neue Zellen der Matrix von `make test-security` und neue Stufen der Prozess-Ziele — damit ändert der Slice die Gate-Kette nicht; die Fänger liegen unter `make test` und `make test-race`.
- Umschreiben bestehender Datenverzeichnisse — der Slice wirkt allein auf neue Aufzeichnungen.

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

Liefer-Punkte:

- [ ] **Redaction** (`LH-FA-14`, `LH-QA-04`): Nach dem Vertrag aus §6 wird der Body einer Richtung unter einer Version unter 1.1 mit `Transfer-Encoding` in `record` und `hybrid` nicht gespeichert; die Weiterleitung folgt dem Vertrag; je Zeile der Tabelle in §3 ein Test mit gesehener Mutation, die Mengen nach `AGENTS.md` §3.17.
- [ ] **Handbuch und Stand** (`LH-RB-04`), `make handbuch-check` grün: Das Handbuch nennt das Verhalten und die Folgen im Betrieb; die `*Stand:*`-Sätze und die Änderungs-Tabelle der Spezifikation sind nachgezogen.

Ohne Zählung:

- [ ] Vertrag vor dem ersten Code-Commit (Architect): die offenen Entscheidungen 1 bis 6 aus §6 sind beantwortet, Tabelle (§3) und Raster (§6) tragen je Zelle ihren Ort.
- [ ] Vor dem ersten Code-Commit: Der Architect nennt `pfad`, `produktcode` und `fakes`, der Planner setzt `basis`, `schaetzung` und `marke` (§4).
- [ ] `make gates` grün.
- [ ] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [ ] Verifikation am gebauten Binary mit eigenem rohem Upstream und Client, Report unter `docs/reviews/`.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beleg-Stand zur Erstabnahme ([beleg-erstabnahme](../beleg-erstabnahme.md)) und Roadmap Zeile M7 nachgezogen (Planner, Closure): V1-1 verliert *offen* nur, soweit die Messung aus §5 es trägt.
- [ ] Beobachtungs-Register (`../observations/`) fortgeschrieben — neues Verzeichnis `BEO-<KUERZEL>/<slug>/` oder eine weitere Datei in dessen `evidence/`; **kein Zaehler wird gesetzt**, er folgt aus den Dateien. Keine Beobachtung angefallen ist ebenfalls eine Antwort und wird in §7 notiert.
- [ ] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [ ] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen — im Repo **ohne** Wellen-Betrieb hier geprüft, im Repo **mit** Wellen von der nächsten Welle-Closure (auch für Slices ohne Wellen-Zugehörigkeit).

## 3. Plan (vor Code)

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8,
nicht die Antwort: Pfad-Berührung ist nicht hinreichend, und eine
Aussagen-Berührung steht hier gar nicht.

**Entwurf des Planners** (2026-12-01, `main` `cf860a2c`). Die Pfade sind Kandidaten; sie folgen aus der Entscheidung zur Erkennung. Der Architect berichtigt beide Tabellen vor dem Code.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/adapters/driven/httpupstream/`, `src/hexagon/ports/outbound/upstream_client.go` | update | Antwort-Richtung: die Angabe zum Fall muss den Dienst erreichen; der Port trägt heute Status, Header und Body (§6, offene Entscheidungen 1 und 4) |
| `src/adapters/driving/httpodata/`, `src/hexagon/ports/inbound/record.go`, `hybrid.go` | update | Anfrage-Richtung, falls der Vertrag sie fasst (§6, offene Entscheidung 3) |
| `src/hexagon/services/record/` | update | Aufnahme der Richtung endet ohne gelesenes Byte (`LH-FA-14`) |
| Unit-Tests der genannten Pakete, `tests/integration/` mit rohem TCP-Upstream und rohem TCP-Client | neu / update | Happy, Boundary, Negative je Zusage (`LH-QA-04`) |
| `docs/user/benutzerhandbuch.md` | update | DoD, Punkt 2 |
| `spec/spezifikation.md` | update | Vertrag (Architect), *Stand* (Implementer), Wortlaut zu V1-2 |

**Leser des Verhaltens** (`grep` nach `HTTP/1.0`, `ProtoMinor`, `ProtoAtLeast` unter `tests/`, `src/`, `tools/`, `harness/`, `docs/user/`; Planner, `main` `cf860a2c`): kein Test und kein Vertrag führt eine Nachricht unter 1.1 am HTTP-Eingang oder am Upstream-Client. Die Treffer im Paket `batchcodec` betreffen Teile eines `$batch`, nicht die Verbindung; `src/adapters/driven/httpupstream/client.go` setzt allein die Version der gesendeten Anfrage.

**Überschneidung mit laufenden Zweigen** (`git diff --name-only main...<Zweig>`, 2026-12-01): [slice-handbuch-telemetrie](../in-progress/slice-handbuch-telemetrie.md) und [slice-v2-rundlauf](../in-progress/slice-v2-rundlauf.md) ändern das Handbuch, [slice-v2-rundlauf](../in-progress/slice-v2-rundlauf.md) und [slice-v2-faenger](../in-progress/slice-v2-faenger.md) die Spezifikation; keine gemeinsame Quell- oder Testdatei mit den Kandidaten oben. Beim Start erneut prüfen.

**Zusage · Fänger** (Entwurf; Fänger sind Vorschläge, die Zeilen 7, 9 und 10 hängen an offenen Entscheidungen):

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| 1 | `record`, Antwort `HTTP/1.0` mit `Transfer-Encoding: chunked`, Ende durch Verbindungsende: Body nicht gespeichert, Austausch `failed`; unter `DATA_DIR` weder der Canary noch ein Teil davon bei zerteiltem Rahmen | Prozess-Test mit rohem TCP-Upstream; Suche in allen Dateien unter `DATA_DIR`, auch nach Entpacken | Regel ohne Wirkung | andere |
| 2 | dasselbe mit `Content-Length` daneben | Fall im selben Test | allein ohne `Content-Length` erkannt | andere |
| 3 | jeder Wert (`chunked`, `gzip`, `identity`, unbekannt, leer), eine und zwei Zeilen, jede Schreibweise des Namens | Schleife über die Menge | allein `chunked` erkannt; Schreibweise beachtet | andere |
| 4 | jede Body-Art (JSON, `$value`, `$metadata`, `$count`) und ein Fehlerstatus | Schleife über die Menge | allein ein Typ | andere |
| 5 | jede Version unter 1.1, die der Weg annimmt, nicht allein 1.0 | Fall je Version nach der Entscheidung | allein `HTTP/1.0` | andere |
| 6 | Kontrolle: `HTTP/1.1` mit `chunked` wird entrahmt und gespeichert wie bisher, in beiden Richtungen | Fall; die bestehenden Tests unverändert grün | Regel ohne Bedingung zur Version | andere |
| 7 | Kontrolle: Version unter 1.1 ohne `Transfer-Encoding`, mit `Content-Length` und mit Verbindungsende: Verhalten nach der Entscheidung 1 | zwei Fälle | Regel nach der jeweils anderen Wahl | andere |
| 8 | Antwort ohne Body (`HEAD`, 204, 304) bleibt `absent` | Fälle | Regel verwirft auch ohne Body | andere |
| 9 | Weiterleitung an den Client nach der Entscheidung 2 | Vergleich mit dem Stand ohne die Regel, Status, Header und Body | Bytes an den Client verändert | andere |
| 10 | Anfrage unter 1.1 mit `Transfer-Encoding`: Verhalten nach der Entscheidung 3 | roher TCP-Client am Daten-Listener | Regel allein auf der Antwort | andere |
| 11 | `hybrid`: der Upstream-Fallback speichert davon nichts und gibt weiter wie `record` | Fall im Modus `hybrid` | Regel allein in `record` | andere |
| 12 | Der Austausch ist im `replay` ohne Inhalt abgewiesen und kommt mit keinem Wert in Import und `mock` | Fall `replay` (beide Werte von `REPLAY_REDACTED_BODIES`), Fall Import | Aufnahme als `complete` mit leerem Body | andere |
| 13 | Fehlerausgabe, Logs und Spans nennen keinen Wert der Nachricht | Suche in der Ausgabe des Prozesses | Meldung nennt Body oder Kopfzeile | andere |

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): ein Worktree-Platz ist frei. Beim Schnitt (2026-12-01) sind alle drei belegt ([slice-handbuch-telemetrie](../in-progress/slice-handbuch-telemetrie.md), [slice-v2-rundlauf](../in-progress/slice-v2-rundlauf.md), [slice-v2-faenger](../in-progress/slice-v2-faenger.md)); der Slice nimmt den Platz, den der nächste Merge frei macht.

**Priorität:** vor jedem noch nicht gestarteten Slice der V2-Wellen. Der Slice liegt vor `Accepted` des Lastenhefts in `done/` (Release-Bedingung, [Roadmap](../in-progress/roadmap.md) Zeile M7), weil `LH-QA-04` und `LH-FA-14` für diese Form sonst nicht erfüllt sind. Er ändert die Gate-Kette nicht. Der Architect kann seinen Teil vor dem freien Platz liefern.

**Größe:** Die Marke gibt es noch nicht. Der Architect nennt vor dem Code `pfad`, `produktcode` und `fakes` und berichtigt die Tabelle; der Planner setzt danach den Block (`AGENTS.md` §3.14, `SPEC-128` Nr. 1) und prüft die Schnittfrage. Kandidat eines Schnitts, falls sie sich stellt: die Anfrage-Richtung (Zeile 10), soweit sie keinen Mechanismus mit der Antwort-Richtung teilt.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): Die Erkennung verlangt eine Änderung an einem Eingang, einem Port oder einem eigenen Leser, die der Vertrag nicht nennt.
- `in-progress` → `open` (blockiert — Carveout?): Die entschiedene Erkennung lässt sich mit der Standardbibliothek nicht umsetzen; die Frage geht an den Architect, eine Folge für den Betrieb an den User.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Zwei beobachtbare Kriterien und der Lerneintrag:

- DoD vollständig und der Zweig nach `main` gemergt.
- Die Verifikation misst am gebauten Binary mit eigenem rohem Upstream und Client in `record` und `hybrid`: für die Formen der Zeilen 1 bis 5 und, soweit der Vertrag sie fasst, 10 steht kein Canary und kein Teil davon unter `DATA_DIR`; eine Kontrolle zeigt, dass die Suche findet.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

**Offene Entscheidungen** (vor dem Code, `AGENTS.md` §3.12; Fragen, keine Vorentscheidung des Planners):

1. **Erkennung.** `net/http` entfernt `Transfer-Encoding` bei einer Version unter 1.1, bevor Adapter oder Dienst die Header sehen (§1, *Ursache*). Woran wird der Fall erkannt? Sichtbar bleibt die Version der Nachricht, die Kopfzeile nicht. Wege, die der Planner sieht, ohne Anspruch auf Vollständigkeit: (a) jeden Body einer Nachricht unter 1.1 verwerfen, mit oder ohne die Kopfzeile; breiter als der Befund, und ein Upstream oder ein Client oder Vorschaltproxy, der `HTTP/1.0` spricht, bekäme keinen wiedergebbaren Austausch mehr (nicht gemessen, wie häufig); (b) allein ohne `Content-Length` verwerfen; deckt Zeile 2 nicht und verfehlt damit die Entscheidung; (c) den Kopf der Nachricht vor der Bibliothek selbst lesen, je Richtung an der Verbindung, auch hinter TLS; ein zweiter Leser fremder Bytes mit eigenem Zustand je Verbindung; (d) an den Bytes des Bodys raten; für Nr. 41 der offenen Entscheidungen als Weg nicht gewählt. **Ausgang:** offen; **Adresse:** Architect. Verlangt die Wahl eine Folge im Betrieb, die über das Verwerfen der gemeldeten Form hinausgeht, geht sie an den User.
2. **Weiterleitung.** Bleibt die Antwort an den Client unverändert (heute: der Client erhält die Rahmen als Inhalt), wie bei den Kopfzeilen mit Leerzeichen am Ende, oder wird der Austausch abgewiesen? **Ausgang:** offen; **Adresse:** Architect.
3. **Anfrage-Richtung.** Gilt die Regel auch für die Anfrage am Daten-Listener, in welchen Modi, und was geht an den Upstream? Aus dem Quelltext (nicht gemessen): mit `Content-Length` stehen die Rahmen im Body; ohne ist der Body leer, und was auf der Verbindung folgt, liest der Server als nächste Anfrage. Gilt die Frage auch für den Admin-Listener, oder ist er nicht berührt, weil er nichts aufzeichnet? **Ausgang:** offen; **Adresse:** Architect.
4. **Ort und Meldung.** Wie erreicht die Angabe den Dienst (heute trägt `UpstreamAntwort` keine Version), mit welchem Grund endet die Aufnahme, welcher Code und welche Diagnose, und was liefert `replay`? **Ausgang:** offen; **Adresse:** Architect.
5. **Reichweite der Klasse** (`AGENTS.md` §3.17). Entfernt oder verbraucht `net/http` an anderer Stelle eine Angabe, ohne die ein Body gepackt oder gerahmt gespeichert wird? Dazu der Quelltext-Befund, nicht gemessen: `HTTP/0.0` behandelt die Bibliothek wie 1.1, `HTTP/0.9` wie eine Version darunter. Die Menge und ihre Grenze stehen vor dem Code im Vertrag. **Ausgang:** offen; **Adresse:** Architect.
6. **Wortlaut zu V1-2** (§1, *Sendungen*). **Ausgang:** offen; **Adresse:** Architect.
7. **Lasttest `abnahme` nach diesem Slice?** Die Bedingung von M7 nennt einen Lauf nach der Härtung; er ist am 2026-12-01 gefahren, vor diesem Befund. Vorschlag des Planners: ein neuer Lauf, wenn der Diff Code im Weg von `replay` oder `mock` ändert (etwa den HTTP-Eingang), sonst keiner. **Ausgang:** offen; **Adresse:** Orchestrator, nach der Entscheidung 1 und vor der Closure.

**Raster der Randformen** (`AGENTS.md` §3.16; Operation × Argumentart). *E1* bis *E5* verweisen auf die offenen Entscheidungen oben; der Architect ersetzt jeden solchen Verweis vor dem Code durch die Nummer des Vertrags. *Bestand* nennt den Ort, der heute gilt.

| Argumentart | Antwort aufzeichnen (`record`) | Antwort im Upstream-Fallback (`hybrid`) | Anfrage am Daten-Listener | Weiterleitung |
|---|---|---|---|---|
| unter 1.1, `Transfer-Encoding: chunked`, ohne `Content-Length` (Ende durch Verbindungsende) | E1 | E1 | E3 | E2 |
| unter 1.1, `Transfer-Encoding` mit `Content-Length` | E1 | E1 | E3 | E2 |
| unter 1.1, `Transfer-Encoding` mit anderem Wert (`gzip`, `identity`, unbekannt, leer), zwei Zeilen | E1 | E1 | E3 | E2 |
| unter 1.1, ohne `Transfer-Encoding`, mit `Content-Length` | E1 | E1 | E3 | E2 |
| unter 1.1, ohne `Transfer-Encoding`, Ende durch Verbindungsende | E1 | E1 | E3: eine Anfrage ohne `Content-Length` hat keinen Body | E2 |
| unter 1.1, `Connection: keep-alive` | E1 | E1 | E3 | E2 |
| unter 1.1, nur `Content-Encoding` | Bestand `SPEC-121` Nr. 5 (die Bibliothek entfernt die Kopfzeile nicht); mit der Wahl (a) aus E1 zusätzlich E1 | wie links | wie links | Bestand `SPEC-121` Nr. 7 |
| unter 1.1, `Transfer-Encoding` unter einem Namen mit Leerzeichen am Ende | Bestand `SPEC-115` Nr. 2 (am Binary verifiziert) | Bestand `SPEC-115` Nr. 2 | E3 (die Verifikation maß 400 vor der Aufnahme; sie nennt dort keine Version) | Bestand `SPEC-115` Nr. 2 |
| Version `0.9`, `0.0` | E5 | E5 | E3: welche Versionen der Server annimmt | E2 |
| `HTTP/1.1` mit `chunked` (Kontrolle) | Bestand `SPEC-120` Nr. 5, entrahmt | Bestand `SPEC-120` Nr. 5 | Bestand: entrahmt gelesen; Ort nennt der Architect | Bestand `SPEC-121` Nr. 7 |
| `HTTP/1.1` mit anderem `Transfer-Encoding` | E5: nach dem Quelltext ein Fehler der Bibliothek, Ort `SPEC-120` Nr. 8 zu bestätigen | wie links | E3 | folgt dem Fehler |
| HTTP/2 | gilt nicht: der Client spricht `HTTP/1.1` (`SPEC-120` Nr. 7) | gilt nicht, ebenda | E3: ob der Daten-Listener es anbietet | gilt nicht auf der Upstream-Seite |
| ohne Body (`HEAD`, 204, 304) mit der Kopfzeile | Bestand `SPEC-121` Nr. 5 (`absent`) | Bestand `SPEC-121` Nr. 5 | gilt nicht (Antwort-Fall) | E2 |
| leerer Body | E1 | E1 | E3 | E2 |
| Abbruch vor dem Ende | mit `Content-Length` Bestand `SPEC-120` Nr. 5 (Fehler beim Lesen); ohne ist er vom Ende nicht zu unterscheiden (ebenda); Capture-Status der verworfenen Richtung: E4 | wie links | E3 | Bestand `SPEC-121` Nr. 7 (Fehler werden durchgereicht) |
| TLS zum Upstream bzw. zum Client | E1: die Wahl (c) muss hinter TLS greifen | E1 | E3 | E2 |
| Wiederholung auf derselben Verbindung (zweite Nachricht, anderes Protokoll) | E1: Zustand je Nachricht, nicht je Verbindung | E1 | E3 | E2 |

**Modus** (`AGENTS.md` §3.16, Zusatztabelle):

| Modus | Regel | Fänger |
|---|---|---|
| `record` | Body nicht gespeichert (E1 bis E4) | §3 Zeilen 1 bis 5, 10 |
| `hybrid` | Upstream-Fallback wie `record`; Replay-Fallback auf einen verworfenen Austausch nach E4 | §3 Zeilen 11, 12 |
| `replay` | zeichnet nichts auf; ob eine Anfrage unter 1.1 mit der Kopfzeile ihren Austausch findet oder abgewiesen wird: E3 | §3 Zeilen 10, 12 |
| `mock` | verworfene Austausche gelangen nicht in den Import (`SPEC-127`); was ein Client in `mock` schreibt, wird nach der Entscheidung des Users nicht redigiert (`LH-FA-14.a`); ob eine so gerahmte Schreib-Anfrage dort gilt: E3 | §3 Zeile 12 |

Zwei Verstöße am selben Schlüssel: `Transfer-Encoding` unter 1.1 **und** ein Name mit Leerzeichen am Ende (Bestand greift, ein Grund); `Transfer-Encoding` **und** `Content-Encoding` (E4: ein Grund, eine Meldung). Fänger: Fälle in §3 Zeile 3.

**Risiken** (Ausgang bei der Closure):

- Der Fix deckt `chunked` und nicht die Klasse der Angaben, die die Bibliothek entfernt (`AGENTS.md` §3.17). — **Ausgang:** — (bei der Closure)
- Die Erkennung verwirft mehr, als der Befund verlangt, und Aufzeichnungen hinter einem Teilnehmer, der `HTTP/1.0` spricht, werden unbrauchbar. — **Ausgang:** — (bei der Closure)
- Eine weitere Klartext-Form zeigt sich erst an der Probe am Binary. — **Ausgang:** — (bei der Closure)
- Textkonflikte im Handbuch und in der Spezifikation mit laufenden Zweigen (§3). — **Ausgang:** — (bei der Closure)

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

Noch nicht geschlossen.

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

**Vorgelagert — Sub-Area-Wahl prüfen:** Berührt ist allein die deklarierte Sub-Area `*` (Kürzel `REPO`, `harness/conventions.md`).

**Vorgelagert — offene Beobachtungen sichten** (Zähler = Dateien unter `evidence/`, Stand 2026-12-01, `main` `cf860a2c`):

- `BEO-REPO/klartext-form-ausserhalb-des-regelwortlauts-erst-an-der-probe` (3×): V1-1 ist ein weiterer Fall dieser Art, und den Beleg dazu schreibt die Closure; Gegenmittel hier ist die Messung aus §5 und die Frage nach der Klasse (§6, offene Entscheidung 5).
- `BEO-REPO/antwort-des-owners-auf-weniger-faelle-als-der-vertrag-traegt` (3×): die Entscheidung zu V1-1 stammt nicht vom User selbst (§1, *Herkunft*); eine Folge im Betrieb geht an ihn (§6, offene Entscheidung 1).
- `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (7×): DoD, Punkt 2.
- Verkörpert und hier einschlägig: `BEO-REPO/vertrag-sagt-mehr-zu-als-ein-gate-prueft` (99), `BEO-REPO/randform-erst-im-review-entschieden` (50), `BEO-REPO/menge-ohne-ihre-positionen` (31).

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
