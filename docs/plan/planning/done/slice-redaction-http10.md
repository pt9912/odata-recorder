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

**Berührte Spec-Stellen:** `SPEC-121` Kopf und Nr. 5 (die Regel, *Protokollversion unter 1.1*) · `SPEC-120` Port und Nr. 5 · `SPEC-135` Signatur · `SPEC-136` Signatur, Nr. 4 i und k, *Ungeprüft* · `SPEC-115` Nr. 2 (Wortlaut zum Tabulator, Verweis auf die Regel). Keine ADR: die Entscheidung steht an der Regel in `SPEC-121`; die Ports bekommen je ein `bool` ohne Typ einer HTTP-Bibliothek, die Schichten bleiben.
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie.

**Verantwortlich:** pt9912 (Zweig slice-redaction-http10).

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

**Ursache** (der Bericht schließt sie aus dem Verhalten; der Planner hat danach den Quelltext der Standardbibliothek im gepinnten Image gelesen, nicht gemessen): `parseTransferEncoding` in `net/http/transfer.go` entfernt die Kopfzeile `Transfer-Encoding` und wertet sie bei einer Version unter 1.1 nicht aus. Aus dem Quelltext folgt, beim Schreiben ebenfalls nicht gemessen (`HTTP/0.0` ist ausgenommen: dort behandelt die Bibliothek die Kopfzeile wie ab 1.1, §6 Zeile 9): (a) das gilt für Antwort und Anfrage; (b) es gilt für jeden Wert, nicht allein `chunked`, also bliebe auch ein allein so angekündigtes `gzip` gepackt; (c) bei einer Anfrage mit `Content-Length` stehen die Rahmen im gelesenen Body; (d) Aufnahme und Dienst sehen danach keine Spur der Kopfzeile, allein die Version.

**Entscheidung:** härten (fail-closed), nicht als Grenze führen. **Herkunft:** Entscheidung des Orchestrators nach seiner Empfehlung, in Anwendung der Genehmigung des Users („deine Empfehlungen sind genehmigt“), dem User gemeldet; eine Antwort des Users zu genau diesem Punkt liegt nicht vor ([offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen), Eintrag Nr. 52). Das Lastenheft ändert sich nicht.

**Liefert** (Architect, 2026-12-01): `record` speichert den Body keiner Richtung, deren Protokollversion unter 1.1 liegt, mit oder ohne `Transfer-Encoding`; weitergeleitet wird unverändert. Die Regel steht in `SPEC-121` Nr. 5 und wird hier nicht wiederholt. `hybrid` speichert keine Nachricht des Upstreams und braucht keinen Code; die Formulierungen des Entwurfs zu `hybrid` sind berichtigt.

**Folgen im Betrieb** (im Einzelnen `SPEC-121` Nr. 5, *Folge im Betrieb*; sie gehen ins Handbuch und an den User, §6 Zeile 8): Die Regel verwirft mehr als die gemeldete Form. Ein Upstream, der auch protokollgerecht mit `HTTP/1.0` antwortet, liefert keine wiedergebbaren Bodies und keine Baseline. Ein Client oder Reverse-Proxy, der mit `HTTP/1.0` an den Daten-Listener sendet, bekommt für Anfragen mit Body keinen wiedergebbaren Austausch. Anfragen ohne Body und Antworten ohne Body nach HTTP sind nicht berührt. Bestehende Datenverzeichnisse behalten den Klartext.

**Sendungen an diesen Slice** (Planner, 2026-12-01, `AGENTS.md` §3.13), beide aus `2026-12-01-redaction-v1-nachpruefung-verifikation`:

- V1-1 (oben);
- V1-2 (INFO): Ein Kopfzeilenname mit **Tabulator** am Ende ist für den Upstream-Client keine HTTP-Antwort (502). `SPEC-115` Nr. 2 sagt auch für diese Form, der Body werde unverändert weitergeleitet; das kann am Binary nicht eintreten. Der Architect berichtigt den Wortlaut im selben Schritt oder nennt, warum er bleibt (§6, offene Entscheidung 6). Kein Code.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Gepackte Bytes oder Chunk-Rahmen ohne passende Kopfzeile — bekannte Grenze (Lastenheft 0.18.0, [offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 41); keine Kopfzeile meldet den Fall.
- Eine Änderung am Lastenheft — entschieden ist Härten.
- Das Entrahmen oder Entpacken eines solchen Bodys, um ihn doch zu speichern — die Entscheidung ist fail-closed; die Rahmung einer Nachricht zu deuten, die das Protokoll verletzt, wäre ein eigener Leser fremder Bytes.
- Den Kopf der Nachricht an der Verbindung selbst lesen, um allein die Fälle mit `Transfer-Encoding` zu verwerfen — verworfen in `SPEC-121` Nr. 5, *Entscheidung* (b): ein zweiter Leser fremder Bytes hinter TLS, an beiden Seiten.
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

- [x] **Redaction** (`LH-FA-14`, `LH-QA-04`): Nach `SPEC-121` Nr. 5 speichert `record` den Body keiner Richtung unter einer Version unter 1.1; weitergeleitet wird unverändert; je Zeile der Tabelle in §3 mit Mutation ein Test mit gesehener Mutation, die Mengen nach `AGENTS.md` §3.17.
- [x] **Handbuch und Stand** (`LH-RB-04`), `make handbuch-check` grün: Das Handbuch nennt das Verhalten und die Folgen im Betrieb (a) bis (d) aus `SPEC-121` Nr. 5, auch im Zusammenhang mit dem Absatz `Gepackt ohne Kopfzeile`; die `*Stand:*`-Sätze (`SPEC-120` Nr. 5, `SPEC-121` Kopf und Nr. 5, `SPEC-136` Nr. 4 k) und die Änderungs-Tabelle der Spezifikation sind nachgezogen.

Ohne Zählung:

- [x] Vertrag vor dem ersten Code-Commit (Architect): die offenen Entscheidungen 1 bis 6 aus §6 sind beantwortet, Tabelle (§3) und Raster (§6) tragen je Zelle ihren Ort.
- [x] Vor dem ersten Code-Commit: Der Architect nennt `pfad`, `produktcode` und `fakes`, der Planner setzt `basis`, `schaetzung` und `marke` (§4).
- [x] `make gates` grün (Verifier am Stand `c883d27e`, `test` und `race` frisch; Grenze in §7, *Gates*).
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Verifikation am gebauten Binary mit eigenem rohem Upstream und Client, Report unter `docs/reviews/`.
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beleg-Stand zur Erstabnahme ([beleg-erstabnahme](../beleg-erstabnahme.md)) und Roadmap Zeile M7 nachgezogen (Planner, Closure): V1-1 verliert *offen* nur, soweit die Messung aus §5 es trägt.
- [x] Beobachtungs-Register (`../observations/`) fortgeschrieben — neues Verzeichnis `BEO-<KUERZEL>/<slug>/` oder eine weitere Datei in dessen `evidence/`; **kein Zaehler wird gesetzt**, er folgt aus den Dateien. Keine Beobachtung angefallen ist ebenfalls eine Antwort und wird in §7 notiert.
- [x] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [x] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen — im Repo **ohne** Wellen-Betrieb hier geprüft, im Repo **mit** Wellen von der nächsten Welle-Closure (auch für Slices ohne Wellen-Zugehörigkeit).

## 3. Plan (vor Code)

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8,
nicht die Antwort: Pfad-Berührung ist nicht hinreichend, und eine
Aussagen-Berührung steht hier gar nicht.

**Entwurf des Planners** (2026-12-01, `main` `cf860a2c`). Die Pfade sind Kandidaten; sie folgen aus der Entscheidung zur Erkennung. Der Architect berichtigt beide Tabellen vor dem Code.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/hexagon/ports/outbound/upstream_client.go`, `src/adapters/driven/httpupstream/antwort.go` | update | `UpstreamAntwort.UnterHTTP11`, im Adapter `!res.ProtoAtLeast(1, 1)` (`SPEC-120` Nr. 5) |
| `src/hexagon/ports/inbound/record.go`, `src/adapters/driving/httpodata/anfrage.go` | update | `Anfrage.UnterHTTP11`, im Adapter `!r.ProtoAtLeast(1, 1)` (`SPEC-136` Nr. 4 k) |
| `src/hexagon/services/record/header.go`, `ende.go` | update | `codierungVon` liefert bei gesetztem Feld der Richtung das leere Glied wie für die Namen mit Leerzeichen am Ende; kein neuer Grund, kein neuer Code (`SPEC-121` Nr. 5) |
| `protokollversion_test.go` in `httpupstream`, `httpodata`, `services/record` und `tests/integration/` | neu | Fänger der Tabelle; der rohe Upstream `rohUpstream` besteht, neu ist ein roher TCP-Client am Daten-Listener |
| `src/hexagon/services/record/helfer_test.go` | update | der Fake von `UpstreamClient` setzt `UnterHTTP11` je Plan |
| `docs/user/benutzerhandbuch.md` | update | DoD, Punkt 2 |
| `spec/spezifikation.md` | update | Vertrag (Architect, geliefert), *Stand* (Implementer) |

**Leser des Verhaltens** (`grep` nach `HTTP/1.0`, `ProtoMinor`, `ProtoAtLeast` unter `tests/`, `src/`, `tools/`, `harness/`, `docs/user/`; Planner, `main` `cf860a2c`): kein Test und kein Vertrag führt eine Nachricht unter 1.1 am HTTP-Eingang oder am Upstream-Client. Die Treffer im Paket `batchcodec` betreffen Teile eines `$batch`, nicht die Verbindung; `src/adapters/driven/httpupstream/client.go` setzt allein die Version der gesendeten Anfrage.

**Überschneidung mit laufenden Zweigen** (`git diff --name-only main...<Zweig>`, beim Start erneut geprüft, 2026-12-01, `main` `26e7d8a0`): [slice-v2-rundlauf](../done/slice-v2-rundlauf.md) ändert das Handbuch, die Spezifikation und eigene Testdateien unter `tests/integration/` und `src/bootstrap/`; keine gemeinsame Quell- oder Testdatei mit dem Block aus §4. Handbuch und Spezifikation überschneiden sich allein textuell. Die Gate-Kette ändert dieser Slice nicht.

**Zusage · Fänger** (Architect; Testnamen setzt der Implementer, die Datei je Paket ist `protokollversion_test.go`). *Mengen* (`AGENTS.md` §3.17): Versionen {0.0, 0.9, 1.0} gegen {1.1, 1.2, 2.0}; Richtungen {Anfrage, Antwort} je unter und ab 1.1; Formen der Antwort unter 1.1 aus den Zeilen 1 bis 3.

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| 1 | `record`, Antwort `HTTP/1.0` mit `Transfer-Encoding: chunked`, Ende durch Verbindungsende: Body `discarded`, `failed`; unter `DATA_DIR` weder der Canary noch seine Hälfte bei zerteiltem Rahmen | Prozess: roher TCP-Upstream, Suche in allen Dateien, auch nach Entpacken; Kontrolle: dieselbe Antwort als 1.1 ist entrahmt gespeichert, die Suche findet | Regel ohne Wirkung; Feld im Adapter `httpupstream` nicht gesetzt | andere |
| 2 | Die Version allein entscheidet: `Content-Length` daneben; keine Zeile `Transfer-Encoding` (mit Länge und mit Verbindungsende); `gzip`, `identity`, unbekannt, leer; zwei Zeilen; Kleinschreibung; die Formen von `Connection` je Richtung; jede Kette von `Content-Encoding`, die ohne die Regel nicht verwirft. Akzeptiert: `HTTP/0.0` mit `Transfer-Encoding` außer genau einer Zeile `chunked` (Fehler von `Senden`) hat keinen Test (Grund, Folge, Maß: §6 Zeile 9). Akzeptiert: ein anderer Kopfzeilen-Name und das Zusammentreffen von `Connection` und `Content-Encoding` haben keinen Fänger (*Prüfgrenze* unten) | Prozess, Schleife über die Menge; Dienst und beide Adapter, Schleifen der *Fix-Runde* unten | nur ohne `Content-Length`; nur ohne `keep-alive`; Regel zusätzlich an eine Kopfzeile gebunden | andere |
| 3 | Jede Body-Art (JSON, `$value`, `$metadata`, `$count`), Status 500 und ein leerer Body mit `Content-Length: 0`: Antwort `discarded`, Grund `encoding` | Dienst, Schleife über die Menge | allein ein Typ; leerer Body ausgenommen | andere |
| 4 | `httpupstream`: `UnterHTTP11` wahr bei 0.0, 0.9, 1.0, falsch bei 1.1, 1.2, 2.0; die Version einer Zwischenantwort zählt nicht. Weist die Bibliothek eine dieser Statuszeilen ab, geht die Zeile an den Architect | Adapter, roher TCP-Upstream, Schleife | nur genau 1.0; Feld immer falsch; immer wahr | andere |
| 5 | `httpodata`: `UnterHTTP11` wahr bei `HTTP/1.0`, falsch bei `HTTP/1.1`; `Body` und `Laenge` unverändert | Adapter, rohe Anfragen | Feld nicht gesetzt; immer wahr | andere |
| 6 | Kontrolle: ab 1.1 wird `chunked` entrahmt und der Body gespeichert wie bisher, in beiden Richtungen | Prozess; die bestehenden Tests unverändert grün | Regel ohne Bedingung zur Version | andere |
| 7 | Ohne Aufnahme nichts zu verwerfen: Antwort auf `HEAD`, 204, 304 unter 1.0 ist `absent` und `complete`; Anfrage unter 1.0 ohne Body (keine Länge, Länge 0) ist `absent` | Dienst, Fälle | Richtung unter 1.1 stets `discarded` | andere |
| 8 | Anfrage `HTTP/1.0` mit Body (`Content-Length`, mit und ohne `Transfer-Encoding: chunked`): `discarded`, `failed`, kein Match-Key, kein Canary unter `DATA_DIR` | Prozess mit rohem TCP-Client; Dienst | Regel allein auf der Antwort | andere |
| 9 | Richtungen unabhängig, alle vier Kombinationen; je verworfene Richtung ein Eintrag | Dienst, Schleife | ein Feld für beide Richtungen | andere |
| 10 | Weitergeleitet wird unverändert: Status, Header und Body zum Client, Body zum Upstream | Dienst (Fake) und Prozess: Vergleich der Bytes | Strom bei gesetztem Feld verändert oder gekürzt | andere |
| 11 | `replay`: verworfene Antwort ist `ODR-E5008` (beide Werte von `REPLAY_REDACTED_BODIES`), verworfene Anfrage `ODR-E5001`; Import mit `$metadata` allein aus 1.0 ist `ODR-E6004` | Prozess | Aufnahme als `complete` mit leerem Body | andere |
| 12 | Protokoll: `capture`, `ODR-E2401`, `grund` `encoding`, `richtung`; mit weiterem Anlass (`Content-Encoding: br`, unbekannter Typ, Name mit Leerzeichen) ein Eintrag; keine Ausgabe nennt einen Wert der Nachricht | Dienst; Suche in der Ausgabe des Prozesses | Grund `typ`; zwei Einträge | andere |
| 13 | Akzeptiert: Anfrage `HTTP/1.0` mit `Transfer-Encoding` ohne `Content-Length` wird ohne Body aufgezeichnet (`SPEC-136` *Ungeprüft*). Grund: keine Spur der Zeile, kein Byte gespeichert. Folge: der Austausch beschreibt eine Anfrage ohne Body. Maß: 1 von 3 Formen der Rahmung einer Anfrage | — | — | andere |
| 14 | Akzeptiert: kein eigener Fall für `hybrid`, `mock`, Admin und TLS. Grund: keiner dieser Wege liest das Feld oder speichert eine Nachricht des Upstreams (`hybrid` ruft keine Ablage), und das Feld stammt aus der gelesenen Nachricht, die TLS nicht ändert. Folge: ein späterer Weg, der in `hybrid` speichert, braucht die Regel neu. Maß: 4 Modi, davon 2 mit Fänger (`record`; `replay`: ein mit `HTTP/1.1` aufgezeichneter Austausch wird auch an `HTTP/1.0` abgespielt, `TestProtokollversionAnfrage`) | Verifikation misst `hybrid` am Binary (§5) | — | andere |

**Umsetzung** (Implementer, 2026-12-01). Die zwei Adapter setzen `UnterHTTP11` aus `ProtoAtLeast(1, 1)`, `codierungVon` liefert bei gesetztem Wert der Richtung das leere Glied; `hybrid`, `replay`, `mock` und Admin sind unverändert.

*Statuszeilen am Upstream-Client* (Zeile 4; Probe im Container ohne Netz, Go 1.27.1, ein Lauf, vor dem Code): `httpupstream` liest `HTTP/0.0`, `0.9`, `1.0`, `1.1`, `1.2`, `2.0`, `3.0` und `9.9` mit `Content-Length`, bis zum Verbindungsende, mit `chunked` und nach einer Zwischenantwort `HTTP/1.0`; keine dieser Statuszeilen weist die Bibliothek ab, die Zeile geht nicht an den Architect. Mit `Transfer-Encoding: gzip` endet `Senden` ab 1.1 und bei `0.0` mit `ErrUpstreamNichtErreichbar` (§6, Zeile 9). Am Daten-Listener: `0.0`, `0.9` und `2.0` sind 505, `1.0` und `1.2` erreichen den Handler.

*Zusage · Mutation · roter Test* (je Mutation eine Ersetzung in einer Kopie des Baums, ein Lauf, Klasse `andere`, keine Zusage zur Nebenläufigkeit; Messender: Implementer, Host mit Last um 4 bei 4 CPU je Container; jede Mutation rot, die Fehlerzeile nennt den Grund):

| Zeile | Zusage | Mutation | Roter Test |
|---|---|---|---|
| 1 | Antwort 1.0 mit `chunked` nicht unter `DATA_DIR` | Regel ohne Wirkung; Feld in `httpupstream` fehlt; Dienst gibt für die Antwort `false` | `TestProtokollversionAntwort` (Canary und Hälfte stehen im Blob), `TestProtokollversion` |
| 2 | Die Version allein entscheidet | nur ohne `Content-Length`; nur ohne `Connection`; an eine Zeile `Transfer-Encoding` gebunden | `TestProtokollversionAntwort` (je die Marke der Form im Blob) |
| 3 | Jede Body-Art, Status 500, leerer Body | allein `$value`; leerer Body mit `Content-Length: 0` ausgenommen; Status ab 400 ausgenommen | `TestProtokollversion` |
| 4 | Wert am Upstream-Client | nur genau 1.0; immer falsch; immer wahr; allein `ProtoMinor < 1`; allein `ProtoMajor < 1` | `TestProtokollversionDerAntwort` |
| 5 | Wert am Daten-Listener, `Body` und `Laenge` | Feld fehlt; immer wahr; Grenze 1.2; `Body` nur ab 1.1 | `TestProtokollversionDerAnfrage` |
| 6 | Ab 1.1 entrahmt und gespeichert | Regel ohne Bedingung | `TestProtokollversionAntwort`, `TestProtokollversionAnfrage` (die Kontrollen fehlen unter `DATA_DIR`) |
| 7 | Ohne Aufnahme nichts verworfen | Antwort unter 1.1 stets aufgenommen; Anfrage mit Länge 0 unter 1.1 aufgenommen | `TestProtokollversion` |
| 8 | Anfrage 1.0 | Regel allein auf der Antwort; Feld in `httpodata` fehlt | `TestProtokollversionAnfrage`, `TestProtokollversion` |
| 9 | Richtungen unabhängig | Wert der Anfrage für beide; Antwort verodert mit der Anfrage | `TestProtokollversion` |
| 10 | Unverändert weitergeleitet | Antwort gekürzt; Anfrage gekürzt; Header der Antwort entfernt | `TestProtokollversion`, `TestProtokollversionAntwort` (nur die gekürzte Antwort) |
| 11 | `E5008`, `E5001`, `E6004` | verworfene Antwort als `absent` und `complete`; ebenso die Anfrage; Feld in `httpupstream` fehlt | `TestProtokollversionAntwort`, `TestProtokollversionAnfrage`, `TestProtokollversionImport` |
| 12 | Ein Eintrag mit `encoding`, kein Wert in der Ausgabe | Regel über den Typ (Grund `typ`); zwei Einträge; Header in die Ausgabe; Eintrag der Anfrage fehlt | `TestProtokollversion`, `TestProtokollversionAusgabe` |
| Raster, Abbruch | `encoding` auch beim Abbruch | Regel je Richtung ohne Wirkung (Grund dann `abbruch`) | `TestProtokollversion/Abbruch` |

*Mengen* (`AGENTS.md` §3.17): `TestProtokollversionDerAntwort` 6 Versionen, je mit und ohne Zwischenantwort der anderen Seite (12 Fälle, gezählt); `TestProtokollversionDerAnfrage` 3 Versionen mal 5 Formen der Rahmung (15 Fälle, gezählt), je an zwei Bindungen; `TestProtokollversionAntwort` 14 Antworten unter 1.1 (gezählt); 4 Kombinationen der Richtungen (gezählt).

*Abweichungen vom Wortlaut der Tabelle*, je mit Grund und Folge:

- Zeile 1, „auch nach Entpacken“: die Suche der Prozess-Tests liest Rohbytes und entpackt keine Datei; die gepackten Bytes des Upstreams sind selbst Marke. Grund: die Ablage schreibt Blobs ungepackt, die Kontrollen finden Klartext. Folge: eine Ablage, die packt, macht die Body-Kontrollen von `TestProtokollversionAntwort` und `TestProtokollversionAnfrage` rot, nicht still grün; die Kontrollen von `TestProtokollversionAusgabe` sind Header-Werte und fingen das nicht. Die Probe am Binary entpackt `gzip`.
- Raster, *Wiederholung* (zweite Nachricht auf derselben Verbindung): kein eigener Fall. Grund: beide Adapter lesen die Version aus der Nachricht selbst und halten keinen Zustand. Folge: ein Zustand je Verbindung bräuchte den Fall.
- Zeile 14 bleibt: `hybrid` hat keinen Fall und ist vom Implementer auch am Binary nicht gemessen.

*Probe am gebauten Binary* (`record`, eigener roher TCP-Upstream und -Client, `go build -trimpath` im Container ohne Netz, nicht über `make build`; ein Lauf je Stand): am Stand `69f15963` stehen unter `DATA_DIR` die Marken von `chunked` bis Verbindungsende und mit Länge, JSON mit und ohne Länge, `0.9`, `0.0`, `$metadata`, `$count` und einer Anfrage mit `Content-Length`; mit der Regel steht keine davon dort. Die Kontrollen ab 1.1 sind an beiden Ständen gespeichert. Antworten an den Client und Bodies am Upstream sind an beiden Ständen byte-gleich. Das Protokoll führt vorher 2 Einträge (`syntax`, `utf8`), nachher 11 mit `encoding` (9 Antworten, 2 Anfragen).

**Fix-Runde nach Review** (Implementer, 2026-12-01, `2026-12-01-slice-redaction-http10-review`). Kein Produktcode geändert; die neuen Tests sind am unveränderten Code grün.

*Mengen* (je als Schleife mit Zählprüfung; Orakel ist allein die Version, bei Ketten dazu dieselbe Nachricht ab 1.1, die gespeichert sein muss):

| Menge | Elemente | Achsen und Fänger |
|---|---|---|
| Formen von `Connection` (F-1) | 10: ohne Zeile, `close`, `keep-alive` in drei Schreibweisen, Liste mit `keep-alive` vorn und hinten, `keep-alive` neben `close` in zwei Zeilen, anderes Wort, leer | beide Richtungen je unter und ab 1.1: `TestProtokollversion/Kopfzeilen`; Adapter: `TestProtokollversionDerAntwortMitKopfzeilen` (Versionen 0.0, 0.9, 1.0, 1.1), `TestProtokollversionDerAnfrageMitKopfzeilen` (1.0, 1.1); Prozess: `TestProtokollversionAnfrage` (`keep-alive` × Anfrage), `TestProtokollversionAntwort` (besteht) |
| Ketten von `Content-Encoding`, die `Tee` entpackt, `SPEC-119` Nr. 6 (F-2) | Dienst: 63 (12 Folgen aus 1 oder 2 von `gzip`, `deflate`, `identity` in 3 Schreibweisen, bei 2 Gliedern in einem und in zwei Werten), dazu die leere Werteliste; Body je Kette gepackt. Adapter: 24 Zeilensätze (12 Folgen in einer Zeile, 9 Paare in zwei Zeilen, 3 Namen groß) | wie oben; die Adapter-Fälle packen den Body nicht, weil der Adapter ihn nicht entpackt |
| Methode (F-5) | `GET`, `POST`, `PUT`, `PATCH`, `DELETE` | `TestProtokollversion/Anfrage`, `TestProtokollversionDerAnfrageMitKopfzeilen` |
| Status am Upstream-Client (F-5) | 200, 201, 404, 500 je Version | `TestProtokollversionDerAntwortMitKopfzeilen` |

*Zahl der Fälle, im Test gezählt:* Dienst 74 Kopfzeilen-Sätze, je auf zwei Seiten der Grenze und in zwei Richtungen (296); Upstream-Client 4 Versionen × 37 (148); Daten-Listener 2 Versionen × 38 (76), je an zwei Bindungen.

*Zusage · Mutation · roter Test* (`tools/harness/mutationslauf.sh`, Image `odata-recorder:test`, ein Prozess je Mutation, Klasse `andere`, Nullprobe grün, 20 von 20 rot; Messender: Implementer, Host mit Last 3,7 bis 3,9 bei 4 CPU im Container; „nicht genannt“: ein Element, das der Report nicht nennt):

| Zusage | Mutation | Roter Test |
|---|---|---|
| F-1, Anfrage × `Connection` | Wert nur bei geschlossener Verbindung (R1) | `TestProtokollversionDerAnfrageMitKopfzeilen`, `TestProtokollversionAnfrage` |
| F-1, nicht genannt | Daten-Listener: aus bei `x-a,keep-alive`; Upstream-Client: nur bei geschlossener Verbindung; Dienst: aus bei jeder Zeile `Connection` und allein bei `x-a,keep-alive` | `…DerAnfrageMitKopfzeilen`, `…DerAntwortMitKopfzeilen`, `TestProtokollversion` |
| F-2, `gzip` (R2, R3) | Dienst: `gzip` hebt die Regel auf; Upstream-Client: nur ohne `Content-Encoding` | `TestProtokollversion`, `…DerAntwortMitKopfzeilen` |
| F-2, nicht genannt | Dienst: aus bei `DEFLATE,IDENTITY`, bei leerer Werteliste, allein in der Anfrage bei zwei Werten, allein in der Antwort bei jedem Wert; Upstream-Client: aus bei zwei Zeilen; Daten-Listener: nur ohne `Content-Encoding` | `TestProtokollversion`, `…DerAntwortMitKopfzeilen`, `…DerAnfrageMitKopfzeilen` |
| F-5 (R4, R5) und nicht genannt | Dienst: allein `POST`; nicht bei `DELETE`. Daten-Listener: nicht bei `PATCH`. Upstream-Client: allein 200; nicht bei 404 | dieselben drei Tests |
| F-4, Replay liest die Version nicht | `replay` weist eine Anfrage unter 1.1 ab | `TestProtokollversionAnfrage` |

*Prüfgrenze* (akzeptiertes Negativ): geführt sind `Connection` und `Content-Encoding` je allein, dazu `Content-Length` und `Transfer-Encoding` aus den früheren Fällen. Ungefangen sind jeder andere Name einer Kopfzeile und das Zusammentreffen von `Connection` und `Content-Encoding`. Grund: die Namen sind unbeschränkt, und der Wert entsteht in beiden Adaptern allein aus `ProtoAtLeast`. Folge: eine spätere Bedingung an einem anderen Namen hebt die Regel auf, ohne dass ein Test rot wird.

*Handbuch* (F-4, F-7): die Folge für `HTTP/1.0` am Daten-Listener ist auf das Aufzeichnen eingeschränkt; der Absatz nennt das zusätzliche `400 Bad Request`. Gemessen am gestarteten Dienst über TCP im Container ohne Netz (Wegwerf-Test, ein Lauf, `record` und `replay`): `HTTP/1.0` mit `Transfer-Encoding: chunked` ohne `Content-Length`, mit `Connection: keep-alive` und Rahmen dahinter, ergibt nach der Antwort `400 Bad Request` und das Schließen; ohne Rahmen bleibt die Verbindung offen; ohne `Connection` schließt der Dienst nach der Antwort. Kein Test hält diesen Satz; er beschreibt Verhalten der Standardbibliothek (`SPEC-136` *Ungeprüft*).

**Akzeptierte Negative nach der Verifikation** (Planner, Closure, `2026-12-01-slice-redaction-http10-verifikation`; weder Code noch Test geändert). Review und Verifikation liefen je einmal; die Lücken sind Fänger-Lücken, am Binary steht in keiner der drei Formen ein Wert unter `DATA_DIR`.

- **V-1 (LOW), Zeile 10, unverändert weitergeleitet.** Ungefangen: eine Kopfzeile der weitergeleiteten Nachricht außer den in den Fixtures geführten (`Content-Type`, im Antwortkopf dazu `X-Frei`). Maß: 2 von 2 Mutationen, die unter 1.1 `Content-Encoding` entfernen (zum Client, zum Upstream), bleiben grün; die Mutationen an der Länge zum Upstream und an einer zusätzlichen Kopfzeile zum Client sind rot. Grund der Annahme: der Stand verändert keine Kopfzeile (Verifikation: 292 Antworten und 35 Anfragen byte-gleich zum Vergleichsstand). Folge: ein späterer Eingriff gäbe gepackte Bytes ohne ihre Kopfzeile weiter, ohne dass ein Test rot wird. Der Fänger ist eine Fixture mit `Content-Encoding` je Richtung; Adresse: [offene Entscheidungen](../observations/BEO-REPO/content-encoding-ohne-faenger-bei-protokollversion-unter-1-1/observation.md) Nr. 57 (Planner).
- **V-2 (INFO), Zeile 4.** Ungefangen: `Content-Length: 0` am Upstream-Client unter 1.1 (1 von 4 Mutationen der Verifikation am Upstream-Client grün). Grund: den leeren Body führt Zeile 3 allein im Dienst mit dem Fake; gespeichert wird kein Byte. Folge: der leere Body stünde als `absent` statt `discarded`.
- **V-3 (INFO), Zeile 8.** Ungefangen: eine Anfrage unter 1.1 mit einem anderen Typ als JSON oder `application/octet-stream` (2 von 2 Mutationen an `text/plain` und `application/xml` grün). Grund: die Anfrage-Richtung speichert solche Typen auch ohne die Regel nicht (Verifikation: Code gelesen, nicht gemessen). Folge: im Protokoll stünde `typ` statt `encoding`.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): ein Worktree-Platz ist frei. **Eingetreten** (2026-12-01, `main` `2332133c`): [slice-handbuch-telemetrie](../done/slice-handbuch-telemetrie.md) und [slice-v2-faenger](../done/slice-v2-faenger.md) sind gemergt, daneben läuft allein [slice-v2-rundlauf](../done/slice-v2-rundlauf.md). Worktree `/Development/odata-recorder-wt-http10`, Zweig `slice-redaction-http10`.

**Priorität:** vor jedem noch nicht gestarteten Slice der V2-Wellen. Der Slice liegt vor `Accepted` des Lastenhefts in `done/` (Release-Bedingung, [Roadmap](../in-progress/roadmap.md) Zeile M7), weil `LH-QA-04` und `LH-FA-14` für diese Form sonst nicht erfüllt sind. Er ändert die Gate-Kette nicht. Der Architect kann seinen Teil vor dem freien Platz liefern.

**Größe** (Teil des Architect: `pfad`, `produktcode`, `fakes`; Teil des Planner: `basis`, `schaetzung`, `marke`):

```groessenmarke
pfad: src/hexagon/ports/outbound/upstream_client.go
pfad: src/hexagon/ports/inbound/record.go
pfad: src/adapters/driven/httpupstream/antwort.go
pfad: src/adapters/driving/httpodata/anfrage.go
pfad: src/hexagon/services/record/header.go
pfad: src/hexagon/services/record/ende.go
pfad: src/adapters/driven/httpupstream/protokollversion_test.go
pfad: src/adapters/driving/httpodata/protokollversion_test.go
pfad: src/hexagon/services/record/protokollversion_test.go
pfad: tests/integration/protokollversion_test.go
pfad: src/hexagon/services/record/helfer_test.go
produktcode: 40
fakes: 1
basis: 71add0e7
schaetzung: 1360
marke: 1900
```

Marke beim Start gesetzt (Planner, 2026-12-01, `AGENTS.md` §3.14, `SPEC-128` Nr. 1): 14 Zeilen `andere`, keine `nebenläufig`, `produktcode` 40, `fakes` 1 ergeben *S* = 1360 und *M* = 1900; keine Schnittfrage. Metrik: Summe aus Einfügungen und Löschungen von `git diff --numstat 71add0e7..<letzter Commit des Slice>` über die Pfade des Blocks, Tests eingeschlossen. `basis` ist der Commit, der den Vertrag abschließt; über die Pfade des Blocks gibt es seitdem bis `main` `26e7d8a0` keine Änderung. Ein Schnitt der Anfrage-Richtung teilte den Mechanismus (`codierungVon`) mit der Antwort-Richtung und ist deshalb auch beim Handoff kein Kandidat; einen vorab benannten Schnitt gibt es nicht. Der Block nennt Dateien und kein Verzeichnis. Wer eine weitere Datei unter `src/`, `tests/` oder `tools/` anlegt oder ändert, ergänzt sie im Block (`AGENTS.md` §3.9).

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): Die Erkennung verlangt eine Änderung an einem Eingang, einem Port oder einem eigenen Leser, die der Vertrag nicht nennt.
- `in-progress` → `open` (blockiert — Carveout?): Die entschiedene Erkennung lässt sich mit der Standardbibliothek nicht umsetzen; die Frage geht an den Architect, eine Folge für den Betrieb an den User.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Zwei beobachtbare Kriterien und der Lerneintrag:

- DoD vollständig und der Zweig nach `main` gemergt.
- Die Verifikation misst am gebauten Binary mit eigenem rohem Upstream und Client in `record` und `hybrid`: für die Formen der Zeilen 1 bis 4 und 8 steht kein Canary und kein Teil davon unter `DATA_DIR` (in `hybrid` nichts aus einer Nachricht des Upstreams); eine Kontrolle zeigt, dass die Suche findet.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

**Offene Entscheidungen** (vor dem Code, `AGENTS.md` §3.12; Fragen, keine Vorentscheidung des Planners):

1. **Erkennung.** `net/http` entfernt `Transfer-Encoding` bei einer Version unter 1.1, bevor Adapter oder Dienst die Header sehen (§1, *Ursache*). Woran wird der Fall erkannt? Sichtbar bleibt die Version der Nachricht, die Kopfzeile nicht. Wege, die der Planner sieht, ohne Anspruch auf Vollständigkeit: (a) jeden Body einer Nachricht unter 1.1 verwerfen, mit oder ohne die Kopfzeile; breiter als der Befund, und ein Upstream oder ein Client oder Vorschaltproxy, der `HTTP/1.0` spricht, bekäme keinen wiedergebbaren Austausch mehr (nicht gemessen, wie häufig); (b) allein ohne `Content-Length` verwerfen; deckt Zeile 2 nicht und verfehlt damit die Entscheidung; (c) den Kopf der Nachricht vor der Bibliothek selbst lesen, je Richtung an der Verbindung, auch hinter TLS; ein zweiter Leser fremder Bytes mit eigenem Zustand je Verbindung; (d) an den Bytes des Bodys raten; für Nr. 41 der offenen Entscheidungen als Weg nicht gewählt. Verlangt die Wahl eine Folge im Betrieb, die über das Verwerfen der gemeldeten Form hinausgeht, geht sie an den User. **Ausgang:** entschieden (Architect, 2026-12-01): Weg (a), die Version allein verwirft den Body der Richtung (`SPEC-121` Nr. 5, mit Gründen gegen die anderen Wege). Mit `Content-Length` und ohne die Zeile ist der Fall nicht unterscheidbar; enger geht nur Weg (c), und er trägt den Aufwand nicht: zwei Leser an der Verbindung hinter TLS, eigener TLS-Aufbau statt dem des Transports, Kopfgrenzen im Gleichschritt mit `net/http`. Die Folge ist breiter als die gemeldete Form (Zeile 8).
2. **Weiterleitung.** Bleibt die Antwort an den Client unverändert (heute: der Client erhält die Rahmen als Inhalt), wie bei den Kopfzeilen mit Leerzeichen am Ende, oder wird der Austausch abgewiesen? **Ausgang:** entschieden: unverändert, in beiden Richtungen; die Regel betrifft die Ablage (`SPEC-121` Nr. 5).
3. **Anfrage-Richtung.** Gilt die Regel auch für die Anfrage am Daten-Listener, in welchen Modi, und was geht an den Upstream? Aus dem Quelltext (nicht gemessen): mit `Content-Length` stehen die Rahmen im Body; ohne ist der Body leer, und was auf der Verbindung folgt, liest der Server als nächste Anfrage. Gilt die Frage auch für den Admin-Listener, oder ist er nicht berührt, weil er nichts aufzeichnet? **Ausgang:** entschieden: dieselbe Regel in `record` für die Anfrage; der Upstream erhält die Bytes wie bisher; `replay`, `mock`, `hybrid` und Admin sind nicht berührt (`SPEC-121` Nr. 5); die Form ohne `Content-Length` ist akzeptiertes Negativ (`SPEC-136` *Ungeprüft*, §3 Zeile 13).
4. **Ort und Meldung.** Wie erreicht die Angabe den Dienst (heute trägt `UpstreamAntwort` keine Version), mit welchem Grund endet die Aufnahme, welcher Code und welche Diagnose, und was liefert `replay`? **Ausgang:** entschieden: je ein `bool` `UnterHTTP11` an `UpstreamAntwort` (`SPEC-120` Nr. 5) und `Anfrage` (`SPEC-136` Nr. 4 k); Grund `encoding`, `ODR-E2401`, kein neuer Grund und kein neuer Code; `replay` bei verworfener Antwort `ODR-E5008`, bei verworfener Anfrage `ODR-E5001` (kein Match-Key). Ein eigener Grund brächte `capture`, Katalog und Handbuch eine neue Klasse; dass das Protokoll die Version nicht nennt, steht als Folge (c) im Vertrag.
5. **Reichweite der Klasse** (`AGENTS.md` §3.17). Entfernt oder verbraucht `net/http` an anderer Stelle eine Angabe, ohne die ein Body gepackt oder gerahmt gespeichert wird? Dazu der Quelltext-Befund, nicht gemessen: `HTTP/0.0` behandelt die Bibliothek wie 1.1, `HTTP/0.9` wie eine Version darunter. Die Menge und ihre Grenze stehen vor dem Code im Vertrag. **Ausgang:** entschieden: die Klasse ist die Version unter 1.1 (`SPEC-121` Nr. 5, *Reichweite*); `Content-Encoding` entfernt die Bibliothek nicht, ab 1.1 wendet sie `chunked` an und weist andere Werte ab. Gestützt auf den Quelltext im gepinnten Image (`transfer.go`, `server.go`), nicht gemessen.
6. **Wortlaut zu V1-2** (§1, *Sendungen*). **Ausgang:** entschieden: `SPEC-115` Nr. 2 sagt jetzt, dass die Form am Binary allein mit Leerzeichen entsteht und ein Tabulator `ODR-E4001` mit 502 ergibt; kein Code.
7. **Lasttest `abnahme` nach diesem Slice?** Die Bedingung von M7 nennt einen Lauf nach der Härtung; er ist am 2026-12-01 gefahren, vor diesem Befund. Vorschlag des Planners: ein neuer Lauf, wenn der Diff Code im Weg von `replay` oder `mock` ändert (etwa den HTTP-Eingang), sonst keiner. **Ausgang:** entschieden (Orchestrator, 2026-12-01): ja, der Lasttest `abnahme` wird nach diesem Slice neu gefahren, nach dem Merge und vor `Accepted`; er ist eine Bedingung von M7 ([Roadmap](../in-progress/roadmap.md)), keine der DoD dieses Slice. Hinweis des Architect, bei der Entscheidung vorliegend: im Weg von `replay` und `mock` ändert der Diff allein eine Zuweisung in `anfrageAus` (ein Vergleich je Anfrage); ein neuer Lauf trägt dafür nach seiner Einschätzung nichts, gemessen ist das nicht.
8. **Folge im Betrieb an den User.** Die Regel verwirft auch protokollgerechte `HTTP/1.0`-Nachrichten: (a) ein `HTTP/1.0`-Upstream liefert keine wiedergebbaren Bodies, kein `$metadata` für den Import; (b) ein Client oder Reverse-Proxy mit `HTTP/1.0` (etwa nginx ohne `proxy_http_version 1.1`, je nach Version) bekommt für Anfragen mit Body keinen wiedergebbaren Austausch. Wie häufig, ist nicht gemessen. Die Alternative ist Weg (c) aus Zeile 1. Der Vertrag steht nach der Vorgabe fail-closed. **Ausgang:** so umsetzen. **Herkunft:** Die Folge ist dem User am 2026-12-01 mit der Empfehlung „so umsetzen“ gemeldet; umgesetzt wird nach seiner allgemeinen Genehmigung („deine Empfehlungen sind genehmigt“). Eine eigene Antwort des Users zu diesem Punkt liegt nicht vor; widerspricht er, ändert der Architect den Vertrag und der Planner den Slice ([offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 52).

9. **`HTTP/0.0` mit anderem `Transfer-Encoding`** (Implementer, Messung vor dem Code). Eine Antwort `HTTP/0.0` mit `Transfer-Encoding: gzip` ist für den Upstream-Client ein Fehler (`ErrUpstreamNichtErreichbar`), wie ab 1.1; die Bibliothek behandelt `0.0` bei der Rahmung wie 1.1. Das Raster nennt diese Zelle *P* („die Version allein entscheidet“) und für den Fehler allein `HTTP/1.1`; `SPEC-121` Nr. 5, *Reichweite*, nennt für `0.0` allein `chunked`. Kein Body wird gespeichert, kein Code hängt daran; gemessen ist allein `gzip`. **Ausgang:** entschieden (Architect, 2026-12-01, nach Review F-3): der Wortlaut folgt dem Verhalten, kein Code. Bei `HTTP/0.0` ist jedes `Transfer-Encoding` außer genau einer Zeile `chunked` ein Fehler von `Senden`, der Client erhält 502 `ODR-E4001`, und kein Body der Antwort wird gespeichert (`SPEC-121` Nr. 5, *Reichweite*; Raster unten). Gemessen am Binary (Review): `gzip`, `identity`, zwei Zeilen, leer, an beiden Ständen gleich; der unbekannte Wert nach dem Quelltext (`transfer.go` im gepinnten Image). Akzeptiertes Negativ ohne Test: Grund, das Verhalten stammt aus der Standardbibliothek und ist vom Slice nicht berührt; Folge, läse eine spätere Bibliothek eine solche Antwort, griffe die Versionsregel, weil `UnterHTTP11` auch bei `0.0` wahr ist (§3 Zeile 4); Maß, alle Formen von `Transfer-Encoding` bei `0.0` außer der einen Zeile `chunked`. Das Handbuch bleibt dazu unverändert: dieselben Werte sind ab `HTTP/1.1` derselbe Fehler. Am Daten-Listener bleibt es bei `SPEC-136` Nr. 4 i (der Handler wird nicht erreicht); welchen Status eine Anfrage `0.0` mit `Transfer-Encoding` bekommt, ist nicht gemessen und kein Gegenstand.

10. **Reichweite und `hybrid`** (Verifikation V-4, INFO). Der Satz in `SPEC-121` Nr. 5, *Protokollversion unter 1.1*, zu dem, was ein Client schreibt, nennt allein `mock`; geschriebene Werte bleiben auch über `hybrid` unredigiert, wie Handbuch und Entscheidung des Owners es sagen. **Ausgang:** weiter offen; **Adresse:** Architect, [offene Entscheidungen](../observations/BEO-REPO/satz-zur-protokollversion-unter-1-1-nennt-hybrid-nicht/observation.md) Nr. 56. Kein Code, am Vergleichsstand gleich.

**Raster der Randformen** (`AGENTS.md` §3.16; Operation × Argumentart). *P* ist `SPEC-121` Nr. 5, *Protokollversion unter 1.1*; *K* ist `SPEC-115` Nr. 2, *Kopfzeilen zum Lesen des Bodys*. `hybrid` hat keine eigene Spalte mehr: sein Upstream-Fallback speichert nichts (*P*, letzter Satz des ersten Absatzes).

| Argumentart | Antwort aufzeichnen (`record`) | Anfrage am Daten-Listener (`record`) | Weiterleitung |
|---|---|---|---|
| unter 1.1, `Transfer-Encoding: chunked`, ohne `Content-Length` (Ende durch Verbindungsende) | *P* | `SPEC-136` *Ungeprüft* (kein Body, nichts zu verwerfen) | *P* (unverändert) |
| unter 1.1, `Transfer-Encoding` mit `Content-Length` | *P*; `0.0` mit anderem Wert als `chunked`: wie die Zeile darunter | *P* | *P*; `0.0`: wie die Zeile darunter |
| unter 1.1, `Transfer-Encoding` mit anderem Wert (`gzip`, `identity`, unbekannt, leer), zwei Zeilen | *P* (die Version allein entscheidet); `0.0`: Fehler von `Senden`, keine Antwort (*P*, *Reichweite*; `SPEC-120` Nr. 8) | *P*; `0.0` erreicht den Handler nicht (`SPEC-136` Nr. 4 i) | *P*; `0.0`: 502 `ODR-E4001` (*P*, *Reichweite*; `SPEC-121` Nr. 11) |
| unter 1.1, ohne `Transfer-Encoding`, mit `Content-Length` | *P* | *P* | *P* |
| unter 1.1, ohne `Transfer-Encoding`, ohne `Content-Length` | *P* (Ende durch Verbindungsende) | gilt nicht: ohne Länge ist `Body` nil (`SPEC-136` Nr. 4 e) | *P* |
| unter 1.1, `Connection: keep-alive` | *P* | *P* | *P* |
| unter 1.1, nur `Content-Encoding` | *P* | *P* | *P* |
| unter 1.1, Name mit Leerzeichen am Ende | *K* und *P*: eine Verwerfung (*P*) | gilt nicht: `net/http` weist die Anfrage vor dem Handler ab (*K*) | *K* |
| Version `0.9`, `0.0` | *P*, *Reichweite* | *P*, *Reichweite*, und `SPEC-136` Nr. 4 i | *P*; `0.0` mit `Transfer-Encoding`: *Reichweite* von *P* |
| `HTTP/1.1` mit `chunked` (Kontrolle) | `SPEC-120` Nr. 5, entrahmt | `SPEC-136` Nr. 4 d und e | `SPEC-121` Nr. 7 |
| `HTTP/1.1` mit anderem `Transfer-Encoding` | `SPEC-120` Nr. 8 (Fehler von `Senden`, kein Body) | `SPEC-136` Nr. 4 i (vor dem Handler) | folgt dem Fehler (`SPEC-121` Nr. 11) |
| HTTP/2 | gilt nicht: der Client spricht `HTTP/1.1` (`SPEC-120` Nr. 7) | gilt nicht: ab 1.1 ist `UnterHTTP11` falsch (`SPEC-136` Nr. 4 k) | gilt nicht, ebenda |
| ohne Body nach HTTP (`HEAD`, 204, 304) | *P* (ohne Aufnahme nichts zu verwerfen) | gilt nicht (Antwort-Fall) | *P* |
| leerer Body | *P* (mit Aufnahme Grund `encoding`) | gilt nicht: Länge 0 gibt keine Aufnahme (`SPEC-121` Nr. 5) | *P* |
| Abbruch vor dem Ende | `SPEC-119` Nr. 9 (`encoding` geht jeder anderen Ursache vor) | `SPEC-119` Nr. 9 | `SPEC-121` Nr. 7 (Fehler werden durchgereicht) |
| TLS zum Upstream bzw. zum Client | *P* (die Version allein entscheidet) | *P* | *P* |
| Zwischenantwort mit anderer Version | `SPEC-120` Nr. 5 (die Statuszeile der Antwort, die `Senden` liefert) | gilt nicht | `SPEC-120` Nr. 5 |
| Wiederholung: zweite Nachricht auf derselben Verbindung | `SPEC-120` Nr. 5 (je Antwort) | `SPEC-136` Nr. 4 k (je Anfrage) | *P* |

**Modus** (`AGENTS.md` §3.16, Zusatztabelle):

| Modus | Regel | Fänger |
|---|---|---|
| `record` | *P* | §3 Zeilen 1 bis 12 |
| `hybrid` | speichert keine Nachricht des Upstreams; ein Replay-Fallback auf einen verworfenen Austausch ist wie `replay` (*P*, `SPEC-284`) | §3 Zeile 14 (akzeptiertes Negativ) |
| `replay` | liest `UnterHTTP11` nicht; verworfene Austausche nach *P*, *Folge im Betrieb* | §3 Zeilen 11 und 14 |
| `mock` | verworfene Austausche gelangen nicht in den Import (`SPEC-127`); was ein Client in `mock` schreibt, wird nicht redigiert (*P*, `LH-FA-14.a`) | §3 Zeile 11 (Import) |
| Admin-Listener | zeichnet nichts auf (*P*) | §3 Zeile 14 |

**Zwei Anlässe in einer Richtung** (je eine Verwerfung, ein Eintrag mit `encoding`, *P*):

| Paar | Ort | Fänger |
|---|---|---|
| Version unter 1.1 und Name mit Leerzeichen am Ende | *P*, *K* | §3 Zeile 12 |
| Version unter 1.1 und `Content-Encoding` | *P*, `SPEC-119` Nr. 9 | §3 Zeile 12 (verwerfende Kette `br`); §3 *Fix-Runde* (jede Kette, die ohne die Regel nicht verwirft) |
| Version unter 1.1 und unbekannter Typ | *P*, `SPEC-119` Nr. 9 | §3 Zeile 12 |
| Anfrage und Antwort beide unter 1.1 | *P* (jede Richtung für sich) | §3 Zeile 9 |

**Risiken** (Ausgang bei der Closure):

- Der Fix deckt `chunked` und nicht die Klasse der Angaben, die die Bibliothek entfernt (`AGENTS.md` §3.17). — **Ausgang:** entfallen: die Regel hängt an der Version der Nachricht und an keiner Angabe, die die Bibliothek entfernen könnte (`SPEC-121` Nr. 5); eine zweite Stelle, die eine Angabe zum Body ungenutzt entfernt, hat das Review im Quelltext nicht gesehen, und die Verifikation fand unter 1.1 keine Marke mehr (0 von 258, Vergleichsstand 124). Grenze: gelesen ist der Quelltext im gepinnten Image; ein Wechsel der Standardbibliothek ist damit nicht gedeckt.
- Die Erkennung verwirft mehr, als der Befund verlangt, und Aufzeichnungen hinter einem Teilnehmer, der `HTTP/1.0` spricht, werden unbrauchbar. — **Ausgang:** weiter offen: das Verwerfen ist so entschieden und geliefert (offene Entscheidung 8), wie häufig Teilnehmer `HTTP/1.0` sprechen, misst kein Lauf. Register: `BEO-REPO/mass-einer-haertungsfolge-ungemessen`.
- Eine weitere Klartext-Form zeigt sich erst an der Probe am Binary. — **Ausgang:** entfallen für den Gegenstand dieses Slice: die Proben von Review und Verifikation fanden für die Klasse *Protokollversion unter 1.1* keine weitere Form; was im Mock oder Hybrid geschrieben wird, ist der gewollte Weg (offene Entscheidung 10). Das ist kein Audit der übrigen Formen; die Beobachtung führt `BEO-REPO/klartext-form-ausserhalb-des-regelwortlauts-erst-an-der-probe`.
- Textkonflikte im Handbuch und in der Spezifikation mit laufenden Zweigen (§3). — **Ausgang:** entfallen: der Zweig hat `main` ohne Konflikt aufgenommen (`a56b25ab`, `414ede7d`), `make handbuch-check` war in der Verifikation grün. Was später laufende Zweige aufnehmen, ist ihr Merge.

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

**Closure** (Planner, 2026-12-01, Zweig `slice-redaction-http10`; geprüfter Code-Stand `c883d27e`, `main` `cf0b5859` ist enthalten, dazwischen allein Planungsdateien). Geliefert, nur für neue Aufzeichnungen:

- `record` speichert den Body keiner Richtung, deren Protokollversion unter 1.1 liegt; weitergeleitet wird unverändert (`SPEC-121` Nr. 5; `LH-FA-14`, `LH-QA-04`). Der Befund V1-1 ist geschlossen;
- V1-2: `SPEC-115` Nr. 2 sagt zum Tabulator, was am Binary eintritt;
- Handbuch samt Folgen im Betrieb (`LH-RB-04`).

**Prüfrunden und ihre Reichweite** (je einmal):

- Review `2026-12-01-slice-redaction-http10-review` (Stand `17853f6e`): 0 HIGH, 2 MEDIUM (Fänger), 2 LOW, 3 INFO; zum Verhalten kein Befund. F-1 bis F-7 in der Fix-Runde behoben (`28f5e688`, `c883d27e`), ohne Änderung am Produktcode.
- Verifikation `2026-12-01-slice-redaction-http10-verifikation` (Stand `c883d27e`): bestanden, F-1 bis F-7 geschlossen. V-1 bis V-3: akzeptierte Negative (§3); V-4: an den Architect (§6 Nr. 10); V-5: `main` ist vor der Closure aufgenommen.

**Beleg-Stand** (geführt in [beleg-erstabnahme](../beleg-erstabnahme.md)):

- Die Messung aus §5 trägt: am gebauten Binary mit eigenem rohem Upstream und Client in `record` 0 von 258 Marken unter `DATA_DIR` (Vergleichsstand 124), in `hybrid` 0 von 169 aus Upstream-Antworten und Fallback-Anfragen; die Kontrollen finden.
- `LH-QA-04` und `LH-FA-14` sind damit **wieder belegt, mit den bekannten Grenzen**: Out-of-Scope von `LH-FA-14` (Lastenheft 0.18.0), im Mock oder Hybrid Geschriebenes, vorhandene Datenverzeichnisse. Ein neues Audit aller Formen gibt es nicht; geprüft ist die eine Klasse. Nicht am Binary verifiziert: HTTP/2, mehrere Services, OData V2; TLS hat allein das Review gefahren.
- `LH-RB-04` bleibt unverändert unter Vorbehalt.
- Die breite Folge (auch protokollgerechtes `HTTP/1.0` verliert den Body) ist dem User gemeldet; eine eigene Antwort liegt nicht vor (§6 Nr. 8; [offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 52).

**Vor `Accepted` offen** (M7, [Roadmap](../in-progress/roadmap.md)): der Lasttest `abnahme` nach dem Merge und die Entscheidung des Users. Keine Bedingung der Roadmap: ein CI-Lauf auf dem Code dieses Slice (braucht einen Push auf Anweisung) und `make gegenproben` samt Stempel nach dem Merge.

**Gates:** `make gates` grün durch den Verifier am Stand `c883d27e`, `test` und `race` frisch ausgeführt; aus dem Cache kamen `deps`, `pruefung`, `build`, `lint`, `handbuch`, `katalog-bin`, `katalog`, `groessenmarke` und `zeichen`. Für die Closure sind `make docs-check`, `make zeichen-check` und `make groessenmarke` gefahren. Nicht gefahren: `make gates` auf den Commits der Closure, `make gegenproben`; ein CI-Lauf liegt nicht vor.

**Größe** (`SPEC-128` Nr. 9, `make groessenmarke` auf `414ede7d`): Ende `Messpunkt slice-redaction-http10.md: zeilen=14 nebenlaeufig=0 fakes=1 produktcode=40 schaetzung=1360 marke=1900 messung=1229`; von Hand: Produktcode 44 (Summe aus `git diff --numstat 71add0e7..c883d27e` über die sechs Quelldateien; erwartet 40). Eine Messpunkt-Zeile beim Handoff steht nicht im Plan. Ende ÷ *S* 0,90; Auslastung 1229 ÷ 1900 = 0,65: zwischen 0,45 und 1,00, keine Meldung an den Architect.

**Abweichung zu §5:** *der Zweig ist nach `main` gemergt* ist beim Wechsel nach `done/` nicht erfüllt; der Merge gehört dem Integrationsschritt.

**Lerneintrag** (`modul-05-planning-harness.md` §Closure- und Lerneintrag-Regeln; keine Regel ist verkörpert, darum kein Anker):

- Neuer Sensor (`LH-QA-04`): `tests/integration/protokollversion_test.go` (`TestProtokollversionAntwort`, `TestProtokollversionAnfrage`, `TestProtokollversionImport`, `TestProtokollversionAusgabe`) spricht mit rohem TCP als Upstream und als Client Versionen und Rahmungen, die der Go-Server und -Client nicht schreiben, mit zerteilten Marken und Suche in jeder Datei unter dem Datenverzeichnis.
- Benannte Spec-Lücke (`LH-FA-14`, `LH-QA-04`): Die Regeln und Grenzen zum Lesen des Bodys sind über die Kopfzeilen auf dem Draht formuliert (*ohne passende Kopfzeile*), der Dienst sieht aber die Nachricht nach der HTTP-Bibliothek; was sie vorher entfernt oder umdeutet, deckt kein Wortlaut. Für `Transfer-Encoding` unter 1.1 ist die Lücke geschlossen; eine Zusage, dass es die einzige Stelle ist, gibt es nicht (Quelltext gelesen, nicht gemessen).
- Gezählt, nicht verkörpert: Die Zusage *die Version allein entscheidet* hatte zuerst Fälle, deren Kopfzeilen überall gleich waren oder auch ohne die Regel verworfen hätten (F-1, F-2).

**Register:** je eine Datei `evidence/slice-redaction-http10.md` in `BEO-REPO/klartext-form-ausserhalb-des-regelwortlauts-erst-an-der-probe` (V1-1), `mass-einer-haertungsfolge-ungemessen` (Risiko 2), `folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (F-7), `menge-ohne-ihre-positionen` (F-1, F-2, F-5), `vertrag-sagt-mehr-zu-als-ein-gate-prueft` (V-1), `schwerer-lauf-ohne-die-sperre` (Review, *Zum Lauf*) und im neuen `handbuch-satz-breiter-als-das-verhalten` (F-4). Die Schwelle 3x erreichen mit diesem Slice neu `mass-einer-haertungsfolge-ungemessen` und `schwerer-lauf-ohne-die-sperre`; ihr Ausgang gehört dem Lese-Schritt der nächsten Welle-Closure.

**Paarungen:** Anker: kein Feld `liegt in`, nichts zu paaren. Folge-Slice: keiner genannt. Register: jede genannte Kennung besteht als Verzeichnis mit `evidence/`.

**Offen für den Integrationsschritt:** Merge nach `main` (die laufenden Zweige `slice-v2-adresse-schluessel` und `slice-v2-funktionsimport` schreiben dieselbe Spezifikation und dasselbe Handbuch; auch die Nummern 56 und 57 der offenen Entscheidungen sind beim Merge zu prüfen), `make gates` im Hauptbaum mit frisch ausgeführten Stufen `test` und `race`, `make gegenproben` samt Stempel (`src` und `tests` sind Eingabe), danach der Lasttest `abnahme`, CI-Lauf nach einem Push auf Anweisung des Users.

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

**Vorgelagert — offene Beobachtungen sichten** (Zähler = Dateien unter `evidence/`, beim Start neu gezählt, 2026-12-01, `main` `26e7d8a0`):

- `BEO-REPO/klartext-form-ausserhalb-des-regelwortlauts-erst-an-der-probe` (3×): V1-1 ist ein weiterer Fall dieser Art, und den Beleg dazu schreibt die Closure; Gegenmittel hier ist die Messung aus §5 und die Frage nach der Klasse (§6, offene Entscheidung 5).
- `BEO-REPO/antwort-des-owners-auf-weniger-faelle-als-der-vertrag-traegt` (3×): die Entscheidung zu V1-1 stammt nicht vom User selbst (§1, *Herkunft*); die breite Folge im Betrieb ist ihm gemeldet, eine eigene Antwort liegt nicht vor (§6, offene Entscheidung 8).
- `BEO-REPO/mass-einer-haertungsfolge-ungemessen` (2×, offen): wie häufig Teilnehmer `HTTP/1.0` sprechen, misst kein Lauf (§6, offene Entscheidung 8 und das zweite Risiko); fällt der Fall bei der Closure an, ist es der dritte Beleg.
- `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (7×): DoD, Punkt 2.
- Verkörpert und hier einschlägig: `BEO-REPO/vertrag-sagt-mehr-zu-als-ein-gate-prueft` (101), `BEO-REPO/randform-erst-im-review-entschieden` (51), `BEO-REPO/menge-ohne-ihre-positionen` (31).

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
