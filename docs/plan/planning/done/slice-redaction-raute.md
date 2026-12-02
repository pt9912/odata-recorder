# Slice slice-redaction-raute: Ein rohes `#` im Request-Target wird abgewiesen

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** ohne Welle, wie [slice-redaction-restformen](../done/slice-redaction-restformen.md), aus dem er geschnitten ist: keine Closure-Bedingung, die von der DoD verschieden ist.

**Bezug:** `LH-QA-04` (Datensicherheit), `LH-FA-14` (Schutz sensibler Aufzeichnungsdaten), `LH-RB-04` (Schutz von Daten und Zugangsdaten). Keine ADR.

**Berührte Spec-Stellen:** `SPEC-136` Nr. 2, 3, 4 b, c, i, j, Nr. 8 und *Ungeprüft* · `SPEC-067` (`ODR-E5006`) · `SPEC-120` Nr. 2 · `SPEC-121` Nr. 2c und `SPEC-135` Nr. 7d (rohes `#` im Pfad) · `SPEC-294` Nr. 2, 5 und 7 a (Span, Zähler).
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie.

**Verantwortlich:** pt9912 (Zweig slice-redaction-raute)

**Autor:** pt9912. **Datum:** 2026-11-30.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Ein Geheimnis hinter einem rohen `#` im Request-Target steht bei neuen Anfragen nicht mehr im Datenverzeichnis, weil die Anfrage abgewiesen wird; der 500 `ODR-E9001` dafür entfällt.

**Übernimmt:** aus [slice-redaction-restformen](../done/slice-redaction-restformen.md) den Teil *`#` im Request-Target* (dort bisher Liefer-Punkt 2 und die Zeilen 14 bis 18 der Tabelle).

**Warum ein eigener Slice** (Planner, 2026-11-30; Wunsch des Users nach mehr Parallelität): Der Teil liegt im Adapter `httpodata` und teilt mit den zwei anderen Formen keinen Mechanismus (weder die URL-Regel noch den Namensvergleich der Domain) und mit [slice-redaction-body-links](../done/slice-redaction-body-links.md) keine Quelldatei. Er läuft deshalb jetzt, neben jenem; die zwei anderen Formen warten darauf.

**Entscheidung des fachlichen Owners** (User, 2026-11-30, „wie empfohlen“; [offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen), Eintrag Nr. 25, 26, 27): härten, in einem eigenen kleinen Slice nach `slice-redaction-body-links`. Die Reihenfolge *nach* gilt für diesen Teil nicht mehr: der Planner stellt ihn daneben, weil er von der Lieferung jenes Slice nicht abhängt (§4). Der Vertrag steht in `SPEC-136` Nr. 4 j (Architect, `6dade431`), *Stand:* nicht geliefert.

**Liefert** (die Regel im Einzelnen steht dort): Eine Anfrage mit rohem `#` im Request-Target wird in jedem Modus mit 400 `ODR-E5006` abgewiesen, ohne Weiterleitung, Aufzeichnung, Zuordnung und Cursor-Bewegung (`SPEC-136` Nr. 4 j).

**Folgen im Betrieb:** Ein Client, der `#` unkodiert sendet, erhält 400, auch in `replay` und `mock` und auch bei `#` in einem Literal von `$filter`; er sendet `%23`. Bestehende Datenverzeichnisse behalten den Klartext.

**Sendungen an diesen Slice** (Planner, 2026-11-30, `AGENTS.md` §3.13):

- aus [slice-redaction-restformen](../done/slice-redaction-restformen.md): der Teil oben samt Randformen, Zusatztabelle und Lesern;
- aus [slice-redaction-body-links](../done/slice-redaction-body-links.md) §1, bedingte Sendung (c): `?x=1#password=WERT` in der Anfragezeile speichert den Wert nicht und endet nicht mit 500; die Bedingung „Ja des Users“ ist eingetreten;
- aus [slice-redaction-header-query](../done/slice-redaction-header-query.md) §6 Nr. 9 und aus [offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 27: Herkunft derselben Form.

**Bedingung von M7** (Setzung des Planners, 2026-11-30): Der Slice liegt vor `Accepted` des Lastenhefts in `done/`, weil `LH-QA-04` für diese Form sonst nicht erfüllt ist.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Kopfzeilenname mit Leerzeichen am Ende und Fragment-Routing — [slice-redaction-restformen](../done/slice-redaction-restformen.md); sie bauen auf dem Leser nach `slice-redaction-body-links` auf.
- Die URLs in Strings eines Bodys und der Name hinter `;` — [slice-redaction-body-links](../done/slice-redaction-body-links.md), läuft zur selben Zeit; dieser Slice ändert keine Datei unter `src/hexagon/`, `src/bootstrap/` und `tests/e2e/`.
- Neue Zellen der Matrix von `make test-security`, neue Stufen der Prozess-Tests und jede andere Änderung der Gate-Kette (`Makefile`, `harness/mk/`, `Dockerfile`, `harness/README.md`, `tools/gegenproben/`, Stempel) — die Kette hält `slice-redaction-body-links` ([Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln) Nr. 7); müsste der Slice sie ändern, hält er an und meldet es dem Planner.
- Eine neue Regel für `raw_query`, eine Änderung der Weiterleitung und ein eigener Fehlercode — in `SPEC-136` Nr. 4 j als Alternativen verworfen.
- Umschreiben bestehender Datenverzeichnisse — der Slice wirkt allein auf neue Anfragen.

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

- [x] **`#` im Request-Target** (`LH-QA-04`, `LH-FA-14`): Abweisung nach `SPEC-136` Nr. 4 j, am Adapter und am laufenden Prozess belegt (nichts weitergeleitet, nichts gespeichert, kein Cursor bewegt); je Zusage der Tabelle ein Test mit gesehener Mutation, bei der unbeschränkten Menge nach `AGENTS.md` §3.17.
- [x] **Handbuch und Stand** (`LH-RB-04`), `make handbuch-check` und `make katalog-check` grün: Die zwei Zeilen zu `ODR-E5006` nennen das rohe `#` und die Abhilfe `%23`; die Sätze zum alten Verhalten sind nachgezogen: `SPEC-136` (Nr. 2 *Stand*, Nr. 4 i letzter Satz, Nr. 4 j *Stand*, *Ungeprüft*), `SPEC-294` (Nr. 5 und 7 a *Stand*), die Zeile zu `SPEC-067` und die zwei Sätze „den `net/http` liefert“ in `SPEC-121` und `SPEC-135` (der Adapter reicht `#` nicht mehr weiter; der Vertrag der Dienste bleibt).

Ohne Zählung:

- [x] Vertrag in der Spezifikation (Architect, `6dade431`).
- [x] Vor dem ersten Code-Commit: Der Architect hat Tabelle, Raster und seinen Teil des Blocks der Größenmarke (`pfad`, `produktcode`, `fakes`) geprüft; weicht er ab, rechnet der Planner `schaetzung` und `marke` neu (§6, offene Entscheidung 1).
- [x] `make gates` grün (Verifikation am Stand `fe690f64`; Grenze in §7, *Gates*).
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beleg-Stand zur Erstabnahme ([beleg-erstabnahme](../beleg-erstabnahme.md)) und Roadmap Zeile M7 nachgezogen (Planner, Closure).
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
| `src/adapters/driving/httpodata/server.go` | update | Abweisung nach `SPEC-136` Nr. 4 j, hinter der Prüfung auf angehalten und vor dem Bilden der `Anfrage`; `anfrage.go` bleibt unverändert |
| `src/adapters/driving/httpodata/raute_test.go` | neu | Zeilen 14 bis 17 (`LH-QA-04`) |
| `src/adapters/driving/httpodata/anfrage_test.go`, `klassen_test.go` | update | Bestehende Tests, die `#` bis zum Dienst führen (Leser unten) |
| `tests/integration/raute_test.go` | neu | Zeile 18 am Prozess: `record` mit zählendem Upstream, `replay` mit gültiger Anfrage danach (`LH-QA-04`) |
| `docs/user/benutzerhandbuch.md` | update | DoD, Punkt 2 |
| `spec/spezifikation.md` | update | `*Stand:*`-Sätze (DoD, Punkt 2) |

**Leser des geänderten Verhaltens** (`grep` unter `src/`, `tests/`, `tools/`, `harness/vertraege/`, `docs/user/`; Planner, 2026-11-30, `main` `c13041c5`):

- `src/adapters/driving/httpodata/anfrage_test.go`, `TestAnfragePfad`, führt `/a#b` unter den Pfaden, die den Dienst erreichen, samt der Zahl der Formen.
- `src/adapters/driving/httpodata/klassen_test.go`: `TestAnfragePfadKlassen` und `TestAnfrageQueryKlassen` bilden ihre Formen aus `rohBytes`, das `#` enthält; beide sichern zu, dass jede Form den Dienst erreicht, und zählen die Formen. `#` wechselt auf die Gegenseite, die übrigen Bytes bleiben geprüft: allein `#` kommt in die Ausnahmen von `rohBytes`, und die Zahlen sinken um genau ein Byte (Pfad 219 × 3 + 512 = 1169, Query 221 × 3 + 512 + 4 = 1179; Architect).
- `telemetrie_test.go` und `telemetrie_hilfen_test.go` (vierzehn Wege) bleiben unverändert (`SPEC-294` Nr. 7 a).
- `src/hexagon/services/record/telemetrie_test.go` ruft den Dienst direkt mit `/a#b` und erwartet `ODR-E9001`: der Vertrag des Dienstes ändert sich nicht, der Fall bleibt.
- Handbuch: die zwei Zeilen zu `ODR-E5006` nennen allein die ungültige Kodierung.
- Unter `tests/`, `tools/gegenproben/` und `harness/vertraege/` kein Treffer für ein rohes `#` im Request-Target.

**Überschneidung mit [slice-redaction-body-links](../done/slice-redaction-body-links.md)** (Zweig, Stand `2fc932a9`): keine gemeinsame Quell- oder Testdatei. Gemeinsam sind `docs/user/benutzerhandbuch.md` (andere Stellen; die Zeile `Stand:` im Kopf) und `spec/spezifikation.md` (andere Stellen; die Tabelle der Änderungen, wenn der Slice dort eine Zeile einfügt): Textkonflikte beim Merge, kein geteilter Mechanismus. Die Messung beider ist in §6, offene Entscheidung 3, genannt.

**Tabelle *Zusage · Fänger*** (`AGENTS.md` §3.15; Entwurf des Planners aus dem Vertrag, aus `slice-redaction-restformen` übernommen, Nummern beibehalten; vom Architect geprüft und ergänzt, 2026-11-30; Testnamen sind Vorgaben):

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| 14 | Rohes `#` im Request-Target: 400 `ODR-E5006` mit Fehlerobjekt und `X-Correlation-Id`; `Verarbeiten` nicht gerufen, Body nicht gelesen (`SPEC-136` Nr. 4 j, 8) | `TestAnfrageRaute` (rohe Request-Zeile; Schleife: Pfad, Query, Pfad vor `?`, am Ende ohne Text, mehrfach, `/p?x=1#password=WERT`, ungültige Kodierung der Query dazu, Methoden samt `HEAD`; Formen, die den Handler erreichen: origin-form, absolute-form mit `#` hinter dem Host in Pfad und Query, `CONNECT` mit Pfad, opaque `a:b#c`; Body mit `Expect: 100-continue`, kein `100`; der Fake zählt jeden Aufruf) | nur die Query geprüft; nur der Pfad geprüft; `#` am Ende übersehen; nur Targets mit führendem `/` geprüft; Body vor der Abweisung gelesen | andere |
| 15 | 503 beim angehaltenen Server geht vor (Nr. 3 b, 4 j) | `TestAnfrageRauteAngehalten` | Reihenfolge vertauscht | andere |
| 16 | Ein Span mit Status 400, ein `End`, `CountError(ODR-E5006)` einmal; Antwort (Header und Body), Span und Zähler nennen nichts aus dem Target (Nr. 4 j; `SPEC-294` Nr. 5, 7 a). Ein Log schreibt der Adapter nicht (`SPEC-136` Nr. 16) | `TestAnfrageRauteTelemetrie` (Wert im Pfad und in der Query, gesucht in Antwort und jedem festgehaltenen Argument) | Zähler fehlt; Target in einem Attribut; Target in einem Header oder im Body der Antwort | andere |
| 17 | `%23` ist kein `#` und geht unverändert weiter; `#` in einem Header-Wert oder im Body ist nicht berührt (Nr. 4 j). Admin-Listener: §6, Zusatztabelle | `TestAnfrageRauteNichtBetroffen` | Prüfung am dekodierten Pfad; Header mitgeprüft | andere |
| 18 | Am Prozess: nichts an den Upstream, kein Exchange, der Wert in keiner Datei unter `DATA_DIR` und nicht in der Ausgabe des Prozesses, der Replay-Cursor steht, eine Wiederholung gibt dieselbe Antwort bis auf die Korrelations-ID; 400 auch ohne passenden Service (Nr. 4 j) | `TestRauteAmProzess` (`tests/integration`; `record` mit zählendem Upstream, `replay` mit gültiger Anfrage danach) | Abweisung erst im Record-Dienst; Prüfung hinter der Zuordnung; Target im Zweig der Abweisung auf einen Standardstrom geschrieben | andere |

**Umsetzung** (Implementer, 2026-11-30): Die Prüfung ist `strings.Contains(r.RequestURI, "#")` in `bearbeite`, hinter den zwei `defer` der Zulassung, über `schreibeFehlerobjekt`. Die Menge von Zeile 14 ist unbeschränkt; `TestAnfrageRaute` erzeugt sie: jede Folge aus 0 bis 4 Symbolen `#`, `?`, `/`, `a`, `%23` hinter `/` (781 Targets, davon 440 abzuweisen, je Bindung; das Orakel merkt sich beim Erzeugen, ob `#` gewählt wurde), jedes Rohbyte neben `#` (886 Targets), 21 Formen (davon zwei mit 60000 Bytes), 14 Methoden mal 2, 4 Body-Formen. Prüfgrenze (akzeptiertes Negativ): mehr als 4 Symbole sind allein an den zwei langen Targets geführt; Folge: eine Weiche nach Länge oder Folge jenseits davon bliebe unbemerkt. „Am Prozess“ (Zeile 18) heißt `bootstrap.Start` in einem eigenen Prozess, dem erneut gestarteten Test-Binary, mit der Umgebung eines Betriebs; durchsucht wird, was dieser auf Standardausgabe und Fehlerausgabe schreibt (Log und Spans von `Start`, Standard-Log, `slog`, direktes Schreiben), und je ein Beleg zeigt, dass Standardausgabe, Standard-Log und Spans in der durchsuchten Ausgabe ankommen. Akzeptierte Negative: der Test fährt nicht das gebaute Binary (die Stufe `e2e`, die es fährt, ändert dieser Slice nicht; Folge: ein Fehler, den allein der Bau des Binary trägt, fiele erst der Probe auf); ein Ziel, das der Prozess selbst öffnet (Datei außerhalb von `DATA_DIR`, Socket, Syslog), und ein umkodierter Wert werden nicht gesehen (Grund: kein gemeinsamer Ort aller Ziele; Folge: allein die zwei Standardströme und `DATA_DIR` sind belegt); HTTP/1.0, TLS und Requests mit `Upgrade` haben keinen eigenen Fall (Grund: die Prüfung unterscheidet sie nicht; Folge: eine Ausnahme für einen dieser Wege bliebe grün, 3 von 3). In `TestAnfragePfad` steht `/a%23b` an der Stelle von `/a#b`; `TestAnfragePfadKlassen` und `TestAnfrageQueryKlassen` nehmen allein `#` aus (1169 und 1179 Formen).

**Zusage · Mutation · roter Test** (Implementer; Mutationen an `server.go`, bei M25 auch an `anfrage.go`, in einem Container ohne Netz mit 4 GiB und 4 CPU, je Lauf unter der Sperre des Hosts, neben einem Verifier-Lauf; Nullprobe grün; alle Klasse `andere`: kein gemeinsamer Zustand, keine Zusage über Nebenläufigkeit und keine Rate). 26 von 26 rot am Adapter-Paket; *A* = `TestAnfrageRaute`, *H* = `TestAnfrageRauteAngehalten`, *T* = `TestAnfrageRauteTelemetrie`, *N* = `TestAnfrageRauteNichtBetroffen`, *P* = `TestRauteAmProzess`.

| Nr. | Zusage | Mutation | rot |
|---|---|---|---|
| 14 | Pfad und Query | M01 allein die Query geprüft; M02 allein der Pfad | *A*, *T*, *P* |
| 14 | `#` am Ende, an jeder Stelle | M03 `#` am Ende übersehen; M08 allein genau ein `#` hinter dem ersten Byte; M07 allein die ersten 1000 Bytes | *A* |
| 14 | jede Form, jede Methode, jeder Service | M04 allein Targets mit führendem `/`; M06 eine Methode ausgenommen; M13 allein unter `/odata` | *A*; M13 auch *P* |
| 14 | die Prüfung gilt dem Target, wie gesandt | M09 `r.URL.Fragment`; M12 keine Prüfung; M25 am `#` abschneiden | *A*, *T*, *P* |
| 14 | Body ungelesen, Dienst ungerufen | M05 Body gelesen; M20 Dienst doch gerufen | *A*; M20 auch *P* |
| 14 | 400, `ODR-E5006`, Fehlerobjekt, Korrelations-ID | M21 `ODR-E9001`; M22 404; M23 ohne ID | *A*, *T*, *P* |
| 15 | 503 geht vor | M14 Prüfung vor der Zulassung | *H* |
| 16 | `CountError` einmal | M15 Zähler fehlt; M16 doppelt | *A*, *T* |
| 16 | nichts aus dem Target in Span, Antwort, Log | M17 Attribut; M18 Header; M19 Body; M26 Eintrag im Log | *T*; M19 auch *A*, *P*; M26 auch *P* (Ausgabe des Prozesses) |
| 17 | `%23` bleibt, Header unberührt | M10 Prüfung auch am dekodierten Pfad (*N* allein gefahren und rot); M11 Header mitgeprüft | `TestAnfragePfad`, *N* |
| 18 | nichts weitergeleitet, gespeichert, bewegt | M24 Prüfung hinter dem Dienst (Exchange und Wert in der Ablage); M25 (Anfragen am Upstream, Cursor bewegt) | *P* |

**Nach dem Review: die Ausgabe des Prozesses** (Implementer, 2026-11-30; Mutationen im Zweig der Abweisung von `server.go`, ein Container ohne Netz und Mount mit 4 GiB und 4 CPU unter der Sperre des Hosts; Nullprobe grün, *P* fünfmal; Klasse `andere`). Menge: Wege eines Schreibens in die Standardströme × Teil des Targets. 10 von 10 rot an *P* allein mit der Meldung „die Ausgabe des Prozesses nennt den Wert“: `os.Stderr`, `log.Default()`, `fmt.Println`, `slog.Info`, `println`, `os.Stdout`, `syscall.Write` auf 1 und auf 2, `log.Print` allein der Query, allein des Pfads. Dazu rot: Standardausgabe nicht durchsucht (Beleg `=== RUN` fehlt), Standard-Log erreicht die Fehlerausgabe nicht (Beleg der Probe-Zeile fehlt).

**Nach der Verifikation: Achse Methode am Prozess** (Planner, Closure; `2026-11-30-slice-redaction-raute-verifikation` V-1; kein Code geändert). Akzeptiertes Negativ: `TestRauteAmProzess` sendet am Prozess allein `GET` und `POST`, 2 der 14 Methoden, die `TestAnfrageRaute` am Adapter führt. Grund: die Prüfung und der Zweig der Abweisung unterscheiden keine Methode, und die Probe der Verifikation fand mit `HEAD`, `DELETE` und `OPTIONS` nichts in den Ausgaben der Prozesse. Ungefangene Klasse: ein Schreiben in die Standardströme, das an einer der 12 übrigen Methoden hängt (gesehen an `HEAD` ins Standard-Log: Adapter-Paket und Prozess-Test grün, 1 von 1 gefahren). Folge: ein solches Schreiben brächte das Request-Target unbemerkt in die Ausgabe des Prozesses.

**Probe am gebauten Binary** (Implementer, Stufe `build`, ohne Netz, Upstream im selben Container): `record` mit `?x=1#password=CANARY-RAUTE`, `#` im Pfad, `?#`, `?a=%zz#`, unbekanntem Pfad, absolute-form, opaque, `CONNECT` und `HEAD`: je 400 (`ODR-E5006`; `HEAD` ohne Body), der Upstream erhält nichts, die Session führt allein die 6 gültigen Austausche; `*#…`, `#` im Host oder Port und in der authority-form beantwortet `net/http` mit Klartext-400. `%23` und `#` in einem Header-Wert gehen weiter. `replay` nach Import und Workspace: 400 für `#`, die zwei gültigen Anfragen dazwischen liefern `7` und `8`, keine Anfrage am Upstream. `CANARY` in keiner Datei unter `DATA_DIR` (Suche auf dem Host in der Kopie; Positivkontrolle `OFFEN` gefunden) und in keiner Zeile der Prozesse.

**Größenmarke** (Teil des Architect: `pfad`, `produktcode`, `fakes`, geprüft und unverändert, 2026-11-30; Teil des Planner: `basis`, `schaetzung`, `marke`):

```groessenmarke
pfad: src/adapters/driving/httpodata/server.go
pfad: src/adapters/driving/httpodata/anfrage.go
pfad: src/adapters/driving/httpodata/raute_test.go
pfad: src/adapters/driving/httpodata/anfrage_test.go
pfad: src/adapters/driving/httpodata/klassen_test.go
pfad: tests/integration/raute_test.go
produktcode: 40
fakes: 0
basis: c13041c5
schaetzung: 440
marke: 600
ueberschreitung: 800 | Allein Testcode über der Marke: der Test am Prozess braucht den Start-Befehl samt Aufzeichnung und Import für den Replay, und die unbeschränkte Menge der Targets steht als Generator mit Formen, Nachbarbytes und Methoden (AGENTS.md §3.17); der Produktcode liegt unter der Erwartung des Architect.
```

**Messung** (Implementer, 2026-11-30): 744 Zeilen (Summe aus `git diff --numstat c13041c5` über die Pfade des Blocks) bei Marke 600, im Rahmen des Eintrags bis 800; davon 22 Produktcode.

Marke beim Start gesetzt (Planner, 2026-11-30, `SPEC-128` Nr. 1): 5 Zeilen `andere`, `produktcode` 40, `fakes` 0 ergeben *S* = 440 und *M* = 600; keine Schnittfrage. Der Block nennt Dateien und kein Verzeichnis, damit die Messung keine Zeilen eines anderen Slice zählt. Wer eine weitere Datei unter `src/`, `tests/` oder `tools/` anlegt oder ändert, ergänzt sie im Block (`AGENTS.md` §3.9).

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): Der Vertrag steht (`SPEC-136` Nr. 4 j). [slice-redaction-body-links](../done/slice-redaction-body-links.md) ist **keine** Start-Bedingung: der Slice ändert keine Quelldatei jenes Slice und die Gate-Kette nicht; Handbuch und Spezifikation überschneiden sich allein textuell (§3). Er läuft in einem eigenen Worktree auf dem Zweig `slice-redaction-raute` (WIP-Limit 1 je Lauf, [Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln) Nr. 3). Vor dem ersten Code-Commit prüft der Architect Tabelle, Raster und seinen Teil des Blocks.

**Beim Start geprüft** (Planner, 2026-11-30, `main` `c13041c5` und Zweig `slice-redaction-body-links` `2fc932a9`): der Vertrag steht; die Dateien des Blocks ändert jener Zweig nicht; in `in-progress/` liegt allein jener Slice, er hält die Gate-Kette.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß oder falsch geschnitten): Die Abweisung verlangt eine Änderung an einem Port, einem Dienst, einer Quelldatei von `slice-redaction-body-links` oder an der Gate-Kette (auch an `harness/README.md` oder am Canary).
- `in-progress` → `open` (blockiert — Carveout?): `net/http` liefert das Request-Target nicht so, wie der Vertrag annimmt; die Frage geht an den Architect.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Die DoD ist vollständig, `make gates` ist grün, Review und Verifikation liegen vor, der Zweig ist gemergt und die Closure-Notiz trägt den Lerneintrag. Der Verifier misst die Form am gebauten Binary, ausgehend von `2026-11-30-slice-redaction-header-query-verifikation` und `2026-11-30-slice-redaction-header-query-review`, in `record` und `replay`. Danach, außerhalb der DoD: im Integrationsschritt `make gegenproben` mit neuem Stempel; der Lasttest `abnahme` (`LH-QA-01`, Bedingung von M7) folgt auf den letzten der Härtungs-Slices.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

**Offene Entscheidungen** (`AGENTS.md` §3.13):

1. **Tabelle, Raster, Zusatztabelle und der Architect-Teil des Blocks.** — **Ausgang:** entschieden (Architect, 2026-11-30): bestätigt, der Code kann beginnen. Keine ADR (eine Eingaberegel eines Adapters, getragen von `SPEC-136` Nr. 4 j). Block und Zahl der Zeilen unverändert, der Planner rechnet nicht neu. Geschärft: `SPEC-136` Nr. 2 (Ausnahme zu „jeder Request geht an `Verarbeiten`“) und Nr. 4 j (welche Formen den Handler erreichen; gelesen in `net/url` und `net/http` des gepinnten Go-Image, nicht gemessen: Zeile 14 belegt es), `SPEC-294` Nr. 5 und 7 a (die Abweisung als Weg mit Fehlerobjekt neben den vierzehn), Zeilen 14, 16 und 18. Die Prüfung liegt in `bearbeite` hinter den zwei `defer` der Zulassung und schreibt über `schreibeFehlerobjekt`; der Adapter ist in `src/bootstrap/wurzel.go` an einer Stelle für alle Modi gebaut.
2. **Zellen der Matrix** (`SPEC-041` Nr. 11). — **Ausgang:** entschieden (Planner, 2026-11-30): keine neuen Zellen, weil bei `#` im Request-Target kein Artefakt entsteht (Zeile 18). Der Architect verlangt keine (2026-11-30).
3. **Messung der Größenmarke von [slice-redaction-body-links](../done/slice-redaction-body-links.md):** sein Block nennt das Verzeichnis `tests/integration`; eine Messung nach dem Merge dieses Slice hätte `tests/integration/raute_test.go` mitgezählt. — **Ausgang:** entfallen: jene Messung liegt vor dem Merge dieses Slice (dort §7 *Größe*). Bei der Closure bestätigt (Planner): sie misst bis `2c99d1ae`, und weder dieser Stand noch der Merge `38f297d0` trägt `tests/integration/raute_test.go`.
4. **Adresse der Sendung (c) beim Geber:** (c) liegt hier und nicht bei [slice-redaction-restformen](../done/slice-redaction-restformen.md), das sie ausschließt (`AGENTS.md` §3.13). — **Ausgang:** erledigt (Planner, Closure von [slice-redaction-body-links](../done/slice-redaction-body-links.md), dort §6 Nr. 14). Bei der Closure dieses Slice bestätigt (Planner).

5. **Offene Verbindung nach der Abweisung bei ungelesenem Body** (Implementer, 2026-11-30, gemessen am Adapter, Body nicht gesendet): die 400 kommt sofort an. Ohne `Connection: close` des Clients bleibt die Verbindung bei `Content-Length: 5` und bei chunked offen, je mit und ohne `Expect: 100-continue`; sendet der Client `Connection: close`, schließt sie bei `Content-Length` und bleibt bei chunked offen. Das ist Verhalten von `net/http` wie bei der Antwort 503 und, nach dem Review, bei 404 `ODR-E5005`. — **Ausgang:** erledigt (Fix-Runde): *Ungeprüft* von `SPEC-136` nennt die 400 beim Satz zur 503; am Code ändert sich nichts.

6. **`target` des Fehlerobjekts bei `ODR-E5006`** (Nebenbefund des Implementers, von der Closure eingetragen): das Fehlerobjekt nennt als `target` auch im Modus `record` den Wert `replay`, weil `SPEC-109` Nr. 2 das `target` je Code und nicht je Modus festlegt; so antwortet dort schon die ungültige Kodierung bei `MATCH_INVALID_ENCODING=reject`. Der Code folgt dem Vertrag. — **Ausgang:** offen; **Adresse:** Architect ([offene Entscheidungen](../observations/BEO-REPO/target-des-fehlerobjekts-von-odr-e5006-nennt-den-modus-nicht/observation.md) Nr. 38). Keine Bedingung für das Release (Empfehlung des Orchestrators; vom Planner geprüft: das Lastenheft nennt das `target` dieses Fehlerobjekts nicht, und Klasse, Status und Code nach `LH-QA-05` sind davon unberührt).

**Risiken** (Ausgang bei der Closure):

- Ein Client sendet `#` unkodiert (etwa in einem Literal von `$filter`) und erhält in `replay` oder `mock` 400, wo er bisher eine Antwort bekam. — **Ausgang:** weiter offen. Das Verhalten ist gebaut, vom Owner entschieden und im Handbuch samt Abhilfe `%23` genannt; ob und wie oft ein Client echter Dienste `#` unkodiert sendet, misst kein Lauf. Register: `BEO-REPO/mass-einer-haertungsfolge-ungemessen`.
- Ein vorhandener Test hält das alte Verhalten fest und wird beim Anpassen gelockert (`BEO-REPO/anpassung-eines-bestehenden-tests-lockert-seinen-faenger`; drei Tests in §3). — **Ausgang:** entfallen: in den angepassten Tests wechselt allein `#` die Seite, die Zahlen der Formen sinken um genau ein Byte und werden vom Test selbst geprüft, und eine zu weite Abweisung macht beide Klassen-Tests weiter rot (Review, *Angepasste Bestandstests*, X6; Verifikation, *Hinweise zu den Risiken*).
- Ein Satz zum alten Verhalten bleibt in Spezifikation oder Handbuch stehen (`BEO-REPO/berichtigung-erreicht-nicht-jede-stelle`). — **Ausgang:** eingetreten: *Ungeprüft* von `SPEC-136` nannte für absolute-form, authority-form und `*` weiter die Folge 404 ohne die neue Ausnahme (Review F-3, INFO), in `fe690f64` berichtigt; die Verifikation fand keinen weiteren Satz. Kein Carveout (kein Gate rot), kein Folge-Slice.
- Der Merge mit `slice-redaction-body-links` löst einen Textkonflikt in Handbuch oder Spezifikation falsch auf; wer zuletzt merged, prüft beide Sätze und fährt `make gates`. — **Ausgang:** entfallen: der Zweig hat `main` mit jenem Slice aufgenommen (`06b26f9c`), sein Diff gegen `main` `554a80db` trägt in Spezifikation und Handbuch allein Änderungen dieses Slice, und `make gates` ist nach dem Merge grün (Verifikation).

**Randformen** (`AGENTS.md` §3.16; vom Architect geprüft, offene Entscheidung 1):

| Operation | fehlender Wert | leerer Wert | unbekannter oder fremder Wert | Abbruch | Wiederholung |
|---|---|---|---|---|---|
| Anfrage mit `#` abweisen | ohne `#` wie bisher (`SPEC-136` Nr. 4 b) | `#` ohne Text dahinter: 400 (Nr. 4 j) | `%23`, `#` in Header-Wert oder Body, Admin-Listener: nicht berührt (Nr. 4 j) | keine eigene Regel: nichts gelesen, nichts begonnen (Nr. 4 j) | dieselbe Antwort bis auf die Korrelations-ID (Nr. 4 j) |

**Zusatztabelle** (Paare und Modi):

| Fall | Entscheidung | Fänger |
|---|---|---|
| angehaltener Server und `#` | 503 (`SPEC-136` Nr. 4 j) | Zeile 15 |
| `#` und ungültige Kodierung, jede Einstellung von `MATCH_INVALID_ENCODING` | 400 `ODR-E5006` vor dem Dienst (Nr. 4 j) | Zeile 14 (Kombination als Fall) |
| `#` und unbekannter Service oder keine Session (auch fehlender Workspace-Header in `mock` und `hybrid`) | 400 `ODR-E5006`, nicht der Code des Dienstes (Nr. 4 j) | Zeile 14 (der Dienst wird nicht gerufen), Zeile 18 (unbekannter Pfad) |
| `#` in einer Form, die `net/http` abweist (`*` mit Zusatz, `#` im Host oder Port) | Klartext-400 ohne Fehlerobjekt, wie jede Abweisung vor dem Handler (Nr. 4 i, j) | ohne Fänger akzeptiert (Grund: Verhalten der Standardbibliothek, der Adapter sieht die Anfrage nicht; Folge: kein Span, kein Zähler, nichts gespeichert) |
| `#` in der Anfragezeile eines Teils von `$batch` | Body, nicht berührt (Nr. 4 j; `SPEC-118`: `multipart/mixed` und JSON-`$batch` sind unbekannt, nichts davon gespeichert) | ohne eigenen Fall (Zeile 17 führt `#` im Body) |
| Admin-Listener mit `#` | nicht berührt (Nr. 4 j): eigener Adapter (`src/adapters/driving/admin`), er leitet nichts weiter und speichert nichts aus dem Request-Target; seine Audit-Einträge tragen IDs aus dem Ergebnis des Dienstes, Art, Code und Korrelations-ID | ohne eigenen Fall akzeptiert (Grund: der Slice ändert den Adapter nicht, und kein Weg bringt das Target ins Datenverzeichnis; Folge: sein Verhalten bei `#` bleibt, wie es ist) |
| `record` | keine Weiterleitung, keine Aufzeichnung (Nr. 4 j) | Zeile 18 |
| `replay` | keine Cursor-Bewegung (Nr. 4 j) | Zeile 18 |
| `mock`, `hybrid` | die Abweisung liegt vor dem Dienst und hängt nicht am Modus (`SPEC-136` Nr. 4 j) | Zeile 14; ohne eigenen Fall je Modus akzeptiert (Grund: ein Pfad für alle Modi; Folge: eine Weiche je Modus im Adapter bliebe unbemerkt; Maß: 2 von 4 Modi ohne eigenen Fall am Prozess) |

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

**Closure** (Planner, 2026-11-30, Zweig `slice-redaction-raute`, Stand `46314172`; `main` `554a80db` ist enthalten). Geliefert: eine Anfrage mit rohem `#` im Request-Target, die den Handler erreicht, wird in jedem Modus mit 400 `ODR-E5006` abgewiesen, ohne Weiterleitung, Aufzeichnung, Zuordnung und Cursor-Bewegung (`SPEC-136` Nr. 4 j); der 500 `ODR-E9001` dafür entfällt; `%23`, `#` in Header-Wert und Body und der Admin-Listener sind nicht berührt; das Handbuch nennt das rohe `#` und die Abhilfe `%23`. Hingenommen und benannt: die Negative in §3 und in der Zusatztabelle von §6, darunter die Achse Methode am Prozess (V-1).

**Beleg-Stand** (`LH-QA-04`, `LH-FA-14`; geführt in [beleg-erstabnahme](../beleg-erstabnahme.md)):

- **Belegt durch diesen Slice,** nur für neue Anfragen: ein Wert hinter einem rohen `#` im Request-Target steht nicht im Datenverzeichnis, geht nicht an den Upstream und erscheint nicht in Antwort oder Ausgabe des Prozesses. Fänger: die Zeilen 14 bis 18 der Tabelle in §3, darunter `TestAnfrageRaute` und `TestRauteAmProzess`; dazu die Verifikation am gebauten Binary auf `fe690f64`: `record`, `replay`, `mock` und `hybrid`, 154 Marken, 0 Abweichungen.
- **Offen bis restformen:** Kopfzeilenname mit Leerzeichen vor dem Doppelpunkt (`SPEC-115` Nr. 2) und Fragment-Routing `#/name=`, `#!name=` (Nr. 8 a; [slice-redaction-restformen](../done/slice-redaction-restformen.md), in Arbeit).
- `LH-QA-04` und `LH-FA-14` sind damit **weiter nicht erfüllt**; die zwei Formen sind keine Grenzen. Vorhandene Datenverzeichnisse behalten den Klartext.

**Befunde** (je ein Lauf): Review `2026-11-30-slice-redaction-raute-review` (0 HIGH, 1 MEDIUM, 1 LOW, 3 INFO), Verifikation `2026-11-30-slice-redaction-raute-verifikation` (bestätigt, 1 INFO).

- F-1 (MEDIUM): behoben in `fe690f64`, der Test am Prozess durchsucht Standard- und Fehlerausgabe eines eigenen Prozesses. F-2 (LOW), F-3 (INFO), F-5 (INFO): berichtigt. Die Verifikation hat die vier als geschlossen belegt. F-4 (INFO): akzeptiertes Negativ in §3.
- V-1 (INFO): akzeptiertes Negativ in §3 (Achse Methode am Prozess), kein Code geändert.
- Nebenbefund des Implementers (`target` `replay` im Modus `record`): §6 Nr. 6, [offene Entscheidungen](../observations/BEO-REPO/target-des-fehlerobjekts-von-odr-e5006-nennt-den-modus-nicht/observation.md) Nr. 38. Er stand bis zur Closure nicht im Plan.
- §6 Nr. 3 und 4: die Ausgänge, die im Zweig gesetzt wurden (`06b26f9c`), sind bestätigt.

**Gates:** Die Verifikation fuhr `make gates` am Stand `fe690f64` mit Exit 0; die Stufen `build`, `test`, `race`, `lint`, `handbuch`, `katalog` und die Werkzeug-Stufen kamen aus dem Schicht-Cache, `test` und `race` fuhr sie am selben Stand mit `--no-cache-filter` frisch und grün. Der Stempel `.harness/state/gates-passed.head` nennt `fe690f64`. Danach ändern sich allein Berichte und Planungsdokumente; für die Closure sind `make docs-check`, `make zeichen-check` und `make groessenmarke` gefahren. Nicht gefahren: `make gates` auf den Commits der Closure, `make gegenproben`; ein CI-Lauf liegt nicht vor.

**Größe** (`SPEC-128` Nr. 9): Ende `Messpunkt slice-redaction-raute.md: zeilen=5 nebenlaeufig=0 fakes=0 produktcode=40 schaetzung=440 marke=600 messung=744`; von Hand: Produktcode 22 (erwartet 40), Tests 722. Die Messung liegt über der Marke und ist durch den Eintrag `ueberschreitung` bis 800 gedeckt; den Eintrag hat der Implementer gesetzt (`f6e539eb`). Handoff 705 (Review F-5), Ende ÷ Handoff 1,06, Ende ÷ *S* = 1,69. Auslastung 744 ÷ 600 = 1,24, über 1,00: **Meldung an den Architect** ([offene Entscheidungen](../observations/BEO-REPO/auslastung-1-24-nach-spec-128-nr-9-faktoren-nicht-neu-gerechnet/observation.md) Nr. 39).

**Abweichung zu §5:** *der Zweig ist gemergt* ist beim Wechsel nach `done/` noch nicht erfüllt; der Merge gehört dem Integrationsschritt.

**Lerneintrag** (`modul-05-planning-harness.md` §Closure- und Lerneintrag-Regeln; keine Regel ist verkörpert, darum kein Anker):

- Neuer Sensor (`LH-QA-04`): `TestRauteAmProzess` (`tests/integration/raute_test.go`) startet den Dienst in einem eigenen Prozess und durchsucht dessen Standard- und Fehlerausgabe, mit je einem Beleg, dass Standardausgabe, Standard-Log und Spans dort ankommen. Ein Test, der allein den Strom liest, den er dem Start übergibt, belegt „nicht in der Ausgabe des Prozesses“ nicht: das Review sah zwei Schreibwege daneben grün (F-1).
- Gezählt, nicht verkörpert: eine Messung in einer Übergabe galt nur unter der Kopfzeile, die die Testhilfe selbst sendet (F-2).

**Register:** je eine Datei `evidence/slice-redaction-raute.md` in `BEO-REPO/berichtigung-erreicht-nicht-jede-stelle` (F-3), `kommentar-nennt-mehr-elemente-als-der-test-prueft` (F-1), `ein-negativ-benennt-die-ungefangene-klasse-zu-eng` (V-1, F-4), `mass-einer-haertungsfolge-ungemessen` (Risiko 1), `groessenmarke-ueberschritten-ohne-rueckfuehrung` (*Größe*), `ueberschreitung-vom-implementer-gesetzt` (*Größe*) und den neuen `messung-gilt-nur-unter-der-testhilfe` (F-2). Keine Beobachtung erreicht mit diesem Slice neu die Schwelle.

**Paarungen:** Anker: kein Feld `liegt in`, nichts zu paaren. Folge-Slice: [slice-redaction-restformen](../done/slice-redaction-restformen.md) besteht als Datei und führt die zwei offenen Formen in seiner DoD. Register: jede genannte Kennung besteht als Verzeichnis mit `evidence/`.

**Offen für den Integrationsschritt:** Merge nach `main`, danach `make gates` im Hauptbaum mit frisch ausgeführten Stufen `test` und `race`, `make gegenproben` samt Stempel (`src` und `tests` sind Eingabe), CI-Lauf nach einem Push auf Anweisung des Users. [slice-redaction-restformen](../done/slice-redaction-restformen.md) nimmt danach `main` auf (gemeinsam: Handbuch, Spezifikation, [offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen); Namen im Paket `tests/integration`, dort §3). Der Architect zu Nr. 38 und 39. Der Lasttest `abnahme` folgt auf den letzten Härtungs-Slice (Roadmap, M7).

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

**Vorgelagert — offene Beobachtungen sichten** (Zähler = Dateien unter `evidence/`, Stand beim Start am 2026-11-30):

- `BEO-REPO/klartext-form-ausserhalb-des-regelwortlauts-erst-an-der-probe` (1×, offen): die Form fand erst die Probe am gebauten Binary; hier die Messung aus §5.
- `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (4×, offen): Schwelle erreicht, Ausgang beim Lese-Schritt der nächsten Welle-Closure; `%23` statt `#` gehört ins Handbuch.
- `BEO-REPO/roadmap-links-brechen-im-zweig-nach-dem-start-move` (2×, offen) und `BEO-REPO/verweis-aus-dem-slice-zweig-ueberlebt-den-slice-mv-von-main` (1×, offen): der Start-Move liegt auf `main` vor dem Zweig; Zustandswechsel eines anderen Slice während der Laufzeit prüft `make docs-check` nach dem Merge von `main`.
- `BEO-REPO/image-tag-race-von-allen-worktrees-geteilt` (2×, offen): zwei Linien laufen zugleich; schwere Läufe unter der Sperre ([Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln) Nr. 1).
- Verkörpert und hier einschlägig: `BEO-REPO/vertrag-sagt-mehr-zu-als-ein-gate-prueft` (98), `BEO-REPO/berichtigung-erreicht-nicht-jede-stelle` (64), `BEO-REPO/randform-erst-im-review-entschieden` (49), `BEO-REPO/menge-ohne-ihre-positionen` (31), `BEO-REPO/bedingter-blockpfad-zaehlt-fremde-zeilen` (7; §6, offene Entscheidung 3), `BEO-REPO/ausgabeformat-wechsel-zieht-tests-ausserhalb-des-blocks-mit` (5; die Leser stehen in §3), `BEO-REPO/anpassung-eines-bestehenden-tests-lockert-seinen-faenger` (5).

Alle berührten Sub-Areas GF.
