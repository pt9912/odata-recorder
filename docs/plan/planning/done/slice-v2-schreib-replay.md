# Slice slice-v2-schreib-replay: schreibende Anfragen mit Methoden-Header aufzeichnen und abspielen

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-odata-v2-schreiben](../welle-odata-v2-schreiben.md), Position 1.

**Bezug:** `LH-FA-02`, `LH-FA-04`, `LH-FA-05`, `LH-FA-14`, `LH-FA-17`, `LH-QA-02`, `LH-QA-04`

**Berührte Spec-Stellen:** `SPEC-061` (Vorgabe von `MATCH_VARY_HEADERS`) · `LH-FA-05.a` (Vorgabe, Spezifikation) · `SPEC-116` Nr. 5 (Vary-Header im Match-Key, Header zum Überschreiben der Methode), Nr. 8 · `SPEC-110` Nr. 1, 6 (eigene Liste, `none`) · `SPEC-120` Nr. 3, `SPEC-121` Nr. 4 (Header zum Upstream) · `SPEC-117`, `SPEC-118`, `LH-FA-14.a` (Redaction und Abspielen) · `SPEC-284` Nr. 8 c (nur gelesen).
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie.

**Verantwortlich:** pt9912 (Zweig slice-v2-schreib-replay).

**Autor:** pt9912. **Datum:** 2026-12-01.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Wer die Schreibzugriffe eines Connectors aufzeichnet (Insert, `MERGE` über `x-http-method`, `PUT`, `DELETE`, Upsert), erhält beim Abspielen zu jeder Anfrage die zu ihr aufgezeichnete Antwort, auch wenn sich zwei Anfragen nur im Header der Methode unterscheiden.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Ausführen einer Schreiboperation im Mock — [`slice-v2-mutationen`](../open/slice-v2-mutationen.md).
- Speichern und Abspielen von `multipart/mixed` (`$batch`) und von Atom/XML-Bodies — ein Body, den der Redaktor nicht lesen kann, wird nicht abgelegt (`LH-FA-14`); offene Frage S7 der Welle.
- Modus `hybrid` — für Version `2.0` gibt es ihn nicht, und das Entfernen des Headers im Upstream-Fallback ist eine entschiedene Regel (`SPEC-284` Nr. 8 c).
- Der V2-Adapter — Aufzeichnen und Abspielen hängen nicht an der Version.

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

- [x] Der Upstream erhält `x-http-method` und seine Schreibweisen mit unveränderten Werten, den Namen in kanonischer Schreibweise (`SPEC-121` Nr. 4); belegt am Handle aus `bootstrap.Build` über HTTP (Test, Entscheidung in §6), auch bei einem `POST` an eine Entity mit leerem Body.
- [x] Ein Test am Handle aus `bootstrap.Build` über HTTP (Entscheidung in §6) zeichnet Insert, getunneltes `MERGE`, `PUT`, `DELETE` und Upsert auf und spielt sie ohne Upstream ab, jede mit ihrer Antwort; nach dem Vertrag zu S9 (`SPEC-116` Nr. 5) unterscheidet das Abspielen zwei Anfragen, die sich nur in diesem Header unterscheiden (getunneltes `MERGE` und getunneltes `PUT`, beide `POST` mit gleicher Adresse und gleichem Body) (`LH-FA-04`, `LH-QA-02`); was mit vorhandenen Aufzeichnungen und eigenen Listen gilt, hat einen Test.
- [x] Handbuch zum Aufzeichnen und Abspielen von Schreibzugriffen: welche Bodies geschwärzt werden, dass eine Antwort mit geschwärztem Body nur mit `REPLAY_REDACTED_BODIES` abgespielt wird, dass `$batch` nicht abspielbar ist, wie die Vary-Liste den Header nennt, und die Folge aus `SPEC-116` Nr. 5 (eine ältere Aufzeichnung einer getunnelten Anfrage findet unter der neuen Vorgabe nicht; eine eigene Liste ohne die drei Namen unterscheidet getunnelte Anfragen nicht); ein Test belegt die Schwärzung eines Kennworts in Insert und Upsert.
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
| `src/bootstrap/konfig_werte.go` | update | Vorgabe der Vary-Liste mit den drei Headern (`SPEC-061`, `SPEC-116` Nr. 5) |
| `src/bootstrap/konfig_test.go`, `admin_inspektion_test.go`, neu `vary_methode_test.go` | update / neu | Zeilen R1 bis R5 |
| neu `tests/integration/schreib_replay_test.go` | neu | Zeilen R6 bis R9 mit eigenem Upstream-Fake im Paket `tests/integration`; `v2_referenzdienst_test.go` bleibt unverändert (ihn ändert der Zweig `slice-v2-funktionsimport`) |
| `docs/user/benutzerhandbuch.md` | update | Kapitel zum Aufzeichnen und Abspielen von Schreibzugriffen, Vorgabe in der Tabelle der Konfiguration |
| `spec/spezifikation.md` | update | der Vertrag steht (Architect); die *Stand*-Sätze in `SPEC-116` Nr. 5, `SPEC-061` und `LH-FA-05.a` entfernt der Implementer |

**Leser des geänderten Verhaltens** (am Stand der Anlage; der Planner sucht beim Start neu nach `MATCH_VARY_HEADERS` und `If-Match, Prefer`): `src/bootstrap/konfig_werte.go`, `konfig_test.go`, `admin_inspektion_test.go` (nennen die Vorgabe), die Konfigurationstabelle des Handbuchs. Gesucht vom Architect am 2026-12-01 auf `main` `e48f8583` nach `If-Match", "Prefer` und `If-Match, Prefer`: dieselben Stellen; `src/bootstrap/abnahme/if_match_ende_zu_ende_test.go` und `tests/integration/m4_test.go` nennen `If-Match` als Header einer Anfrage, nicht die Vorgabe.

**Neu gesucht beim Start** (Planner, 2026-12-01, `main` `cd943c8d`, unter `src/`, `tests/`, `tools/`, `harness/vertraege/` und `docs/user/` nach `MATCH_VARY_HEADERS`, `If-Match, Prefer`, `"Accept", "OData-Version", "Content-Type"` und den drei Namen ohne Rücksicht auf die Schreibweise; gelesen, nicht ausgeführt). Die Vorgabe als Wert nennen allein `src/bootstrap/konfig_werte.go` (Zeile 227), `admin_inspektion_test.go` (Zeile 25, Diagnose ohne Angabe) und die Konfigurationstabelle des Handbuchs (Zeile 110); `konfig_test.go` prüft eigene Listen und `none`, nicht die Vorgabe, die Zeile R1 kommt dort neu hinzu. Den Schlüssel ohne die Vorgabe nennen: `src/bootstrap/wurzel_admin.go` (gibt die Liste aus, Fänger über `admin_inspektion_test.go`), `src/bootstrap/m4_konfig_test.go` und `m4_konfig_klassen_test.go` (eigene Listen), `src/hexagon/services/inspection/`, `src/hexagon/model/schluessel.go` (Kodierung, unverändert), `tools/katalog/schl_test.go` und `tools/pruefung/handbuch_umgebung_test.go` (Name des Schlüssels); das Handbuch nennt ihn in den Zeilen 195, 208, 287, 320 und 849 ohne Wert, die Sätze bleiben wahr. Die drei Namen tragen unter `src/` und `tests/` nur `src/hexagon/services/hybrid/upstream.go` mit seinen Tests (Fallback zum Upstream, `SPEC-284` Nr. 8 c, unverändert; die Tests bilden keinen Key aus der Vorgabe) und `src/adapters/driving/admin/sessions_beenden_test.go` (Header an einer Anfrage an den Admin-Listener, kein Match-Key); kein Test unter `tests/` sendet einen der drei, R3 hält deshalb jeden bestehenden Key. Kein weiterer Leser.

**Zusage · Fänger** (`AGENTS.md` §3.15; Architect, 2026-12-01). Die Menge der Header ist die von `SPEC-116` Nr. 5: `X-HTTP-Method`, `X-HTTP-Method-Override`, `X-Method-Override`; jeder Fänger läuft als Schleife über alle drei.

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| R1 | Ohne `MATCH_VARY_HEADERS` ist die Menge die acht Namen der Vorgabe (`SPEC-061`); die Diagnose zeigt sie | `konfig_test.go`, `admin_inspektion_test.go`, Schleife über die acht | je einer der drei Namen fehlt in der Vorgabe | andere |
| R2 | Unter der Vorgabe haben zwei Anfragen gleicher Methode, Adresse und gleichen Bodys verschiedene Keys, wenn sie sich im Wert eines der drei Header oder in seinem Fehlen unterscheiden; der Wert zählt mit seiner Schreibweise (`MERGE`, `merge`), der Name nicht (`x-http-method`); zwei der Namen zugleich sind zwei Einträge (`SPEC-116` Nr. 5) | `vary_methode_test.go`: Vorgabe aus der Konfiguration, `model.BildeSchluessel`, Schleife drei Namen × Werte (fehlt, leer, `MERGE`, `merge`, `PUT`, `DELETE`, `FOO`) paarweise verschieden; Schreibweisen des Namens gleich | ein Name nicht in der Vorgabe; der Wert vor dem Key großgeschrieben | andere |
| R3 | Eine Anfrage ohne die drei Header hat unter der neuen Vorgabe denselben Key wie unter den fünf früheren Namen (`SPEC-116` Nr. 5) | ebenda, Schleife über `GET`, `HEAD`, `POST`, `PUT`, `PATCH`, `DELETE`, `MERGE` mit und ohne Body | die Kodierung zählt die konfigurierten statt der getragenen Namen | andere |
| R4 | Eine eigene Liste ersetzt die Vorgabe: ohne die drei gehen sie nicht ein, `none` ergibt keinen Vary-Header (`SPEC-110` Nr. 1, `SPEC-116` Nr. 5) | ebenda, Listen `Accept`, `none`, `Accept,X-HTTP-Method` | die drei werden der eigenen Liste zugefügt | andere |
| R5 | Ein Name der drei in `REDACT_HEADERS` oder `VOLATILE_HEADERS` geht nicht ein (`SPEC-116` Nr. 5) | ebenda, Schleife drei Namen × zwei Listen | die Ausnahme nicht von der Vorgabe abgezogen | andere |
| R6 | `record` reicht jeden der drei Header mit unveränderten Werten an den Upstream (Name in kanonischer Schreibweise, ungeprüft, `SPEC-121` Nr. 4), auch an einem `POST` mit leerem Body (`SPEC-121` Nr. 4) | `schreib_replay_test.go`, der Upstream-Fake hält die Header fest | `record` filtert die drei wie `SPEC-284` Nr. 8 c | andere |
| R7 | Am Handle aus `bootstrap.Build` (§6): Insert, getunneltes `MERGE`, getunneltes `PUT`, `PUT`, `DELETE` und Upsert aufgezeichnet, Upstream gestoppt, abgespielt: jede Anfrage erhält Status und Body ihrer Aufnahme, auch die zwei getunnelten mit gleicher Adresse und gleichem Body (`LH-FA-04`, `LH-QA-02`) | ebenda; das Abspielen läuft in umgekehrter Folge der Aufnahme, damit die Strategie `sequential` gleiche Keys nicht in der Folge der Aufnahme verdeckt | die Vorgabe ohne die drei | andere |
| R8 | Eine Aufzeichnung unter den fünf früheren Namen: im Abspielen unter der Vorgabe ist die getunnelte Anfrage `ODR-E5001`, die übrigen finden; mit den fünf Namen als eigener Liste findet auch sie (`SPEC-116` Nr. 5, Folge); gemischter Bestand: unter der Vorgabe aufgezeichnet, mit den fünf Namen abgespielt, ist die getunnelte Anfrage `ODR-E5001`, die übrigen finden, unter der Vorgabe findet jede (Nr. 5, *Folge im Betrieb, gemischter Bestand*) | ebenda, `TestSchreibAeltereAufzeichnung` und `TestSchreibGemischterBestand`, je zwei Abspielläufe derselben Session (`schreibListenLauf`) | die Vorgabe unverändert; die Liste des Abspielens nicht wirksam | andere |
| R9 | `password` im Body von Insert und Upsert ist in der Ablage geschwärzt; eine Antwort mit geschwärztem Body spielt nur mit `REPLAY_REDACTED_BODIES` ab (`LH-FA-14.a`, `SPEC-117`) | ebenda, Rohbytes der Ablage über den Adapter `sqlite` | `password` aus der Vorgabe von `REDACT_JSON_PATHS` | andere |
| N1 | Akzeptiertes Negativ: Bodies in Atom/XML und `multipart/mixed` werden nicht gespeichert, der Austausch ist nicht abspielbar (`SPEC-118`, `SPEC-170` Nr. 6). Grund: kein Redaktor liest sie (`LH-FA-14`). Maß: 2 von 3 Formaten eines Schreib-Bodys | bestehende Tests von `SPEC-118` | keine | andere |

**Mutationen, vom Implementer rot gesehen** (`AGENTS.md` §3.10; Implementer, 2026-12-01, Basis `1534f880` mit dem Diff dieses Slice). Je Mutation ein eigener Lauf von `go test -count=1` in einem Container ohne Netz (`--memory=4g`, `--cpus=4`) aus dem Image der Stufe `test`, der Baum per `docker cp`; jede Mutation in einer eigenen Kopie des Baums, nicht im Zweig. Alle Fänger sind deterministisch (keine Nebenläufigkeit, keine Rate): rot in 1 von 1 Lauf je Mutation, ohne Mutation grün. Die Tests: `TestKonfigDefaults`, `TestKonfigVaryVorgabe` (`konfig_test.go`), `TestAdminInspektionVerdrahtet` (`admin_inspektion_test.go`), `TestVaryMethodeVorgabe`, `TestVaryMethodeOhneHeader`, `TestVaryMethodeEigeneListe`, `TestVaryMethodeAusgenommen` (`vary_methode_test.go`), `TestSchreibWeiterleitung`, `TestSchreibRundlauf`, `TestSchreibAeltereAufzeichnung`, `TestSchreibGemischterBestand` (Fix-Runde, nur unter m8b gefahren), `TestSchreibKennwort` (`schreib_replay_test.go`).

| Zeile | Mutation (Ort) | rot | grün bleibt (Teil-Trennung) |
|---|---|---|---|
| R1, R7, R8 | m1a/m1b/m1c: je einer der drei Namen fehlt in der Vorgabe (`konfig_werte.go`) | je Mutation `TestKonfigDefaults`, `TestKonfigVaryVorgabe` (der Name fehlt, 7 statt 8, ohne Angabe, leer und Leerraum), `TestAdminInspektionVerdrahtet` (Diagnose ohne den Namen, vier Modi); `TestVaryMethodeVorgabe` (die Werte dieses Namens fallen mit „fehlt“ zusammen, 18 statt 29 Keys; `GET` mit dem Header gleich `GET` ohne); `TestVaryMethodeAusgenommen` (der Name geht ohne Ausnahme nicht ein); `TestSchreibRundlauf` allein das Paar `MERGE`/`PUT` dieses Namens (abgespielt in umgekehrter Folge: das getunnelte `PUT` erhält die Antwort des `MERGE`); `TestSchreibAeltereAufzeichnung` allein die sechs Fälle dieses Namens (200 statt `ODR-E5001`) | die Paare und Fälle der zwei anderen Namen |
| R2 | m2: der Wert vor dem Key großgeschrieben (`schluessel.go`, `vary`) | `TestVaryMethodeVorgabe`: `merge` gleich `MERGE` je Name, 26 statt 29 Keys | übrige Tests |
| R3 | m3: die Kodierung zählt die konfigurierten statt der getragenen Namen (`t.zahl(len(namen))`) | `TestVaryMethodeOhneHeader` (alle 28 Fälle), dazu `TestSchreibAeltereAufzeichnung` (Insert und DELETE `ODR-E5001`) | — |
| R4 | m4: die drei werden einer gesetzten Liste zugefügt (`ersetzendeHeaderListe`) | `TestVaryMethodeEigeneListe` (sieben Zellen), dazu `TestSchreibAeltereAufzeichnung` | — |
| R5 | m5: die Ausnahme nicht von der Liste abgezogen (`vary`, ohne `ausgenommen`) | `TestVaryMethodeAusgenommen`: alle sechs Fälle (drei Namen × zwei Listen) | Tests am Handle |
| R6 | m6a/m6b/m6c: `record` entfernt je einen der drei Namen vor der Weiterleitung (`record/header.go`, `weiterzuleiten`) | `TestSchreibWeiterleitung` allein die vier Fälle dieses Namens (POST mit einem Wert, zwei Wertzeilen, leerem Wert, GET); `TestSchreibRundlauf` allein das Paar dieses Namens (der Fake sieht ein Insert) | die Fälle der zwei anderen Namen; die Bootstrap-Tests |
| R8 | m8a: die Vorgabe wie an der Basis, ohne die drei (`konfig_werte.go`) | `TestSchreibAeltereAufzeichnung`: die Fälle mit den drei finden unter der Vorgabe (200 statt `ODR-E5001`); dazu `TestSchreibRundlauf` (alle drei Paare) und `TestAdminInspektionVerdrahtet` | — |
| R8 | m8b: das Abspielen nimmt immer die acht Namen der Vorgabe, nicht die gesetzte Liste (`wurzel.go`, `replay.Konfig.Regeln`) | `TestSchreibAeltereAufzeichnung`, zweiter Abspiellauf: die Fälle mit den drei `ODR-E5001` statt ihrer Antwort; `TestSchreibGemischterBestand`, erster Abspiellauf (mit den fünf Namen): die Fälle mit den drei finden statt `ODR-E5001` (Fix-Runde) | der erste Abspiellauf von `TestSchreibAeltereAufzeichnung`, der zweite von `TestSchreibGemischterBestand`; die Bootstrap-Tests |
| R9 | m9: `$..password` fehlt in der Vorgabe von `REDACT_JSON_PATHS` (`konfig_werte.go`) | `TestSchreibKennwort`: beide Kennwörter in Blobs des Datenverzeichnisses; Insert ohne den Schalter abgespielt (201 statt `ODR-E5008`); Upsert und Insert mit anderem Kennwort `ODR-E5001`; dazu `TestAdminInspektionVerdrahtet` | — |

Abweichung von der Tabelle *Zusage · Fänger* (entschieden in §6, Review F-2): R9 liest die Rohbytes jeder Datei unter `DATA_DIR` (Datenbank, `-wal`, Blobs) über die Suche der Integrationstests, nicht über den Adapter `sqlite`; die Gegenprobe (`SCHREIB-OFFEN` und der Marker stehen dort) belegt, dass die Suche die Bodies sieht. R6 bis R9 fahren den Handle aus `bootstrap.Build` über HTTP wie `TestDurchstichM2`, nicht das gebaute Binary im Container; `make test` fährt sie, `make test-integration` nicht. R1 bis R5 laufen über `model.BildeSchluessel` mit den Regeln aus der geladenen Konfiguration, gebildet wie `Handle.regeln`; dass der Handle diese Regeln an Record und Replay gibt, prüft `TestWerteErreichenVerbraucher` (`wurzel_test.go`, Bestand) mit einer eigenen Liste, am Handle unter der Vorgabe zusätzlich R7 und R8.

**Messung der Größenmarke** (`SPEC-128`, Implementer, 2026-12-01): Summe aus `git diff --numstat cd943c8d..<letzter Commit>` über die fünf Pfade des Blocks, Tests eingeschlossen: 680 nach der Fix-Runde (676 Einfügungen, 4 Löschungen; `vary_methode_test.go` 189, `schreib_replay_test.go` 460), unter der Marke 1400.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): S9 (§6) ist beantwortet und der Vertrag liegt auf `main`. Der Trigger der Welle ist nicht nötig (Ausnahme je Slice, §2 der Welle). **Eingetreten:** Vertrag, Raster und Tabelle auf `main` seit `79147b82`. Worktree `/Development/odata-recorder-wt-v2rep`, Zweig `slice-v2-schreib-replay` von `main`.

**Startausnahme bestätigt** (Planner, 2026-12-01): Der Trigger der Welle ist nicht eingetreten ([welle-odata-v2](../welle-odata-v2.md) liegt nicht in `done/`). Die Ausnahme aus §2 der Welle trägt, geprüft an §3: keine Datei des V2-Adapters (`urlparserv2`, `jsoncodecv2`, `csdlv2`), des Mock-Dienstes oder der Fehlerantwort; Produktcode allein die Vorgabe in `src/bootstrap/konfig_werte.go`. Aufzeichnen und Abspielen verzweigen nicht nach der Version (`SPEC-170` Nr. 6), der Bestand der Vorgänger-Welle fehlt dem Slice nicht.

**Gemeinsame Dateien mit den laufenden Zweigen** (beim Start geprüft, 2026-12-01; der Zweig nur gelesen):

- [slice-v2-fehlerobjekt](../in-progress/slice-v2-fehlerobjekt.md) (Zweig `slice-v2-fehlerobjekt`, Stand `e631ede9`, noch ohne Code; Dateien nach §3 und Block seines Plans): kein Pfad des Blocks gemeinsam (dort unter `src/bootstrap/` `fehlerform.go`, `fehlerform_test.go`, `lebenszyklus.go`, unter `tests/integration/` `v2_rundlauf_test.go`, `v2_mehrere_test.go`). Gemeinsam sind `docs/user/benutzerhandbuch.md` (dort der Satz zur Fehlerantwort im Kapitel zu V2, hier die Konfigurationstabelle und das Kapitel zum Aufzeichnen und Abspielen) und `spec/spezifikation.md` (dort `SPEC-006`, `SPEC-136` Nr. 8, `SPEC-170` Nr. 2, `SPEC-172`, hier die *Stand*-Sätze in `SPEC-116` Nr. 5, `SPEC-061` und bei `LH-FA-05.a`), je an verschiedenen Stellen; dazu die Pakete `bootstrap_test` und `tests/integration`, in denen beide neue Hilfen anlegen können. Neue Hilfen dieses Slice in den zwei Paketen tragen ein eigenes Präfix (`schreib…`, `vary…`), damit der Merge nicht an gleichen Namen bricht. Kein Grund, die Zweige nacheinander zu führen.
- [slice-race-laufzeit-modell](../in-progress/slice-race-laufzeit-modell.md) (Zweig `slice-race-laufzeit-modell`, Stand `b9cd586b`, `git diff main...slice-race-laufzeit-modell`): keine Datei mit dem Block oder mit §3 gemeinsam (dort unter `src/bootstrap/` allein `hilfspaket_import_test.go`; ein neuer Test hier, der ein Hilfspaket importiert, ist dort nicht als Pflicht-Treffer geführt und bricht ihn nicht).
- Kein weiterer Slice liegt in `in-progress/`; die übrigen, die `src/bootstrap/` oder `tests/integration/` ändern, liegen in `open/`.

**Marke:** gesetzt beim Start (unten).

**Größenmarke** (Teil des Architect):

```groessenmarke
pfad: src/bootstrap/konfig_werte.go
pfad: src/bootstrap/konfig_test.go
pfad: src/bootstrap/admin_inspektion_test.go
pfad: src/bootstrap/vary_methode_test.go
pfad: tests/integration/schreib_replay_test.go
produktcode: 5
fakes: 1
basis: cd943c8d
schaetzung: 1005
marke: 1400
```

Marke beim Start gesetzt (Planner, 2026-12-01, `AGENTS.md` §3.14, `SPEC-128` Nr. 1): 10 Zeilen `andere` (R1 bis R9, N1), keine `nebenläufig`, `produktcode` 5, `fakes` 1 ergeben *S* = 1005 und *M* = 1400; keine Schnittfrage. Metrik: Summe aus Einfügungen und Löschungen von `git diff --numstat cd943c8d..<letzter Commit des Slice>` über die Pfade des Blocks, Tests eingeschlossen. Die Basis ist der Stand von `main` vor dem Start-Commit; der Start-Commit ändert nur `docs/plan/`, die Pfade des Blocks sind an der Basis und am Abzweig des Zweiges gleich. Nimmt der Zweig `main` mit [slice-v2-fehlerobjekt](../in-progress/slice-v2-fehlerobjekt.md) auf, zählt die Messung keine Zeile von dort (kein gemeinsamer Pfad).

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): die Antwort zu S9 verlangt eine Behandlung vorhandener Aufzeichnungen im Code (Umrechnen gespeicherter Keys); dann schneidet der Planner neu.
- `in-progress` → `open` (blockiert): der Architect hält die Änderung für eine neue Version des Aufzeichnungsformats (`SPEC-116`, `SPEC-015`), oder eine Randform hat keinen Ort.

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

- **S9, Match-Key:** `x-http-method` steht nicht in der Vorgabe von `MATCH_VARY_HEADERS`; zwei getunnelte Anfragen mit gleicher Adresse und gleichem Body haben denselben Key, und das Abspielen kann die falsche Antwort geben (an `SPEC-116` Nr. 5 gelesen, nicht gemessen). **Vorschlag** des Planners: den Header (und seine Schreibweisen `X-HTTP-Method-Override`, `X-Method-Override`) in die Vorgabe aufnehmen; nur Anfragen, die ihn tragen, ändern ihren Key, ältere Aufzeichnungen solcher Anfragen finden dann nicht mehr; wer eine eigene Liste setzt, nennt ihn selbst. Heute geht dasselbe ohne Code, indem die Liste die fünf Vorgaben und `X-HTTP-Method` nennt — **Ausgang:** entschieden (Architect, 2026-12-01; der User wird mit dem Bericht informiert): die drei Header gehen in die Vorgabe, mit Entscheidung und Folge in `SPEC-116` Nr. 5, Vorgabe in `SPEC-061` und `LH-FA-05.a`, *Stand:* nicht geliefert. Keine neue Version des Aufzeichnungsformats und keine ADR: die Kodierung des Keys (`SPEC-116` Nr. 1 bis 6) bleibt, geändert ist die Vorgabe einer Regel, die der Betreiber schon setzen konnte; die Rückführung nach `open/` (§4) tritt deshalb nicht ein. Vorhandene Aufzeichnungen werden nicht umgerechnet (R8), die Rückführung nach `next/` tritt nicht ein. **Ausgang bei der Closure:** entfallen (R7 und R8; Probe der Verifikation am Binary: getunneltes `MERGE` und `PUT` mit gleicher Adresse und gleichem Body finden je ihre Antwort).
- **S10, soweit dieser Slice ihn braucht:** nicht. Aufzeichnen und Abspielen verzweigen nicht nach der Version (`SPEC-170` Nr. 6), und `If-Match` steht schon in der Vorgabe; Methode und Status je Version und `If-Match` am Mock der Version `2.0` gehören [slice-v2-mutationen](../open/slice-v2-mutationen.md) — **Ausgang:** entfallen für diesen Slice.
- **Startausnahme der Welle** (`welle-odata-v2-schreiben` §2): sie trägt; der Slice ändert weder den V2-Adapter noch den Mock noch eine Fehlerantwort. Gemeinsam mit [slice-v2-funktionsimport](../done/slice-v2-funktionsimport.md) wäre `tests/integration/v2_referenzdienst_test.go`; §3 meidet ihn mit einem eigenen Upstream-Fake. Das Handbuch ändern auch [slice-v2-fehlerobjekt](../in-progress/slice-v2-fehlerobjekt.md) und der Funktionsimport (Kapitel zu V2, hier Kapitel zum Aufzeichnen und Tabelle der Konfiguration) — **Ausgang:** entschieden (Planner beim Start, 2026-12-01, §4 *Startausnahme bestätigt* und *Gemeinsame Dateien*): die Ausnahme trägt; der Funktionsimport ist in `main` gemergt, mit dem Fehlerobjekt teilt der Slice keinen Pfad des Blocks, Handbuch und Spezifikation ändern beide an verschiedenen Stellen. **Ausgang bei der Closure:** entfallen (Produktcode allein `konfig_werte.go`; Review und Verifikation ohne Befund an Adapter, Mock oder Fehlerantwort).
- **Parallel zum Fehlerobjekt** (§4, *Gemeinsame Dateien*): Handbuch, Spezifikation und die Pakete `bootstrap_test` und `tests/integration` treffen sich erst beim Merge; die Summe beider Zweige belegt erst `make gates` nach dem zweiten Merge (`make handbuch-check`, `make katalog-check` über das gemeinsame Handbuch) — **Ausgang:** weiter offen; Adresse: Planner (Integrationsschritt, `make gates` nach dem Merge des zweiten Zweigs). Bei der Closure liegt [slice-v2-fehlerobjekt](../in-progress/slice-v2-fehlerobjekt.md) in `in-progress/`, ungemergt.
- Dass `record` den Header weiterreicht, ist am Code gelesen (`src/hexagon/services/record`, `src/adapters/driven/httpupstream` filtern ihn nicht), nicht am Binary gemessen — **Ausgang:** entfallen (Verifikation V-2): Fänger R6 am Handle (`TestSchreibWeiterleitung`, je Name rot unter m6a bis m6c, §3); am gebauten Binary zweimal gemessen, in der Probe des Reviews (Rohbytes) und in der der Verifikation (Werte, `POST` ohne Body).
- Abweichung vom Plan (Review F-2): R6 bis R9 fahren den Handle aus `bootstrap.Build` über HTTP statt des gebauten Binary, R9 liest die Rohbytes über die Suche der Integrationstests statt über den Adapter `sqlite` (§3) — **Ausgang:** entschieden (Architect, 2026-12-01): die Lockerung ist legitim und hiermit nachgezogen; DoD-Punkte 1 und 2 und R7 nennen den Handle. Grund: das Binary fügt allein `cli.Run` hinzu, die Tests laden die Konfiguration über `bootstrap.LadeKonfiguration` aus Umgebungszeilen und fahren `bootstrap.Build` mit echtem Listener (Review F-4); die Rohbytes jeder Datei unter `DATA_DIR` sind strenger als der Adapter. Die Probe am Binary im Review zeigte dieselben Ausgänge wie R6 bis R9. Ein Test am Binary unter `make test-integration` bleibt aus: er belegte allein `cli.Run`, das die Stufen dort schon fahren. **Ausgang bei der Closure:** eingetreten (Review F-2), im Slice aufgefangen: DoD und R7 nennen den Handle; die Verifikation bewertet F-4 als tragend. Das Kriterium der Welle, dessen Träger dieser Slice ist, ist im selben Commit auf den Handle nachgezogen ([welle-odata-v2-schreiben](../welle-odata-v2-schreiben.md) §3).
- Gemischter Bestand (Review F-1): der Satz „Es zählt die Liste, mit der der Dienst beim Abspielen läuft, nicht die der Aufnahme“ in `SPEC-116` Nr. 5 und im Handbuch ist breiter als das Verhalten; der Key entsteht mit der Liste der Aufnahme, ein Prozess hat eine Liste — **Ausgang:** entschieden (Architect, 2026-12-01) für den Vertrag: `SPEC-116` Nr. 5 berichtigt, mit *Folge im Betrieb, gemischter Bestand* (nacheinander je mit der Liste der Aufnahme, getrennte Datenverzeichnisse und Instanzen oder Neuaufnahme) und der verworfenen Option „Liste je Session speichern“; Zusatztabelle nachgezogen. Für Handbuch und Fänger: entschieden (Implementer, Fix-Runde, 2026-12-01): der Satz im Handbuch ist nach `SPEC-116` Nr. 5 ersetzt (Key mit der Liste der Aufnahme, eine Liste je Prozess), der neue Absatz *Aufzeichnungen unter verschiedenen Listen* nennt die Folge und die drei Wege; R8 trägt den Abspiellauf als `TestSchreibGemischterBestand` (§3), rot unter m8b. **Ausgang bei der Closure:** eingetreten (Review F-1), im Slice behoben (Verifikation: geschlossen, Probe mit zwei Aufzeichnungen in einem Datenverzeichnis).
- Eine Antwort auf Insert nennt beim fremden Dienst das Kennwort wieder (Beispiel im Handbuch von SAP); sie wird geschwärzt und ist ohne `REPLAY_REDACTED_BODIES` nicht abspielbar; zwei Anfragen, die sich nur im Kennwort unterscheiden, haben denselben Key (`SPEC-116` Nr. 8) — **Ausgang:** weiter offen; bekannte Grenze, im Handbuch genannt (R9; Probe der Verifikation: Insert `422` `ODR-E5008`); ob ein Connector daran scheitert, zeigt erst seine Aufzeichnung (S1, Adresse: der User, [welle-odata-v2-schreiben](../welle-odata-v2-schreiben.md) §5).
- Der Connector sendet Atom/XML oder `$batch`: der Body wird nicht gespeichert, der Austausch ist nicht abspielbar (S1, S7) — **Ausgang:** weiter offen; N1, Handbuch-Absatz *`$batch` und XML*; Adresse: der User (S1, S7, Welle §5).
- `X-CSRF-Token` wird in der Vorgabe geschwärzt; beim Abspielen erhält der Client den Marker als Token. Ob ein Connector das annimmt, ist nicht gemessen (S8) — **Ausgang:** weiter offen; Adresse: der User (S8, Ort [slice-v2-mutationen](../open/slice-v2-mutationen.md) §6).
- Eine Folge im Betrieb fehlt im Handbuch (`BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch`, 8× beim Start, Schwelle erreicht, Ausgang beim Lese-Schritt der nächsten Welle-Closure): hier die Folge aus `SPEC-116` Nr. 5 für vorhandene Aufzeichnungen getunnelter Anfragen (`ODR-E5001` unter der neuen Vorgabe, R8) und für eigene Listen ohne die drei Namen; der Handbuch-Punkt der DoD nennt beides — **Ausgang:** eingetreten (Verifikation V-1, LOW): beide Folgen stehen im Handbuch, die kanonische Schreibweise des Namens auf der Leitung zum Upstream steht allein in `SPEC-121` Nr. 4. Evidence im Register; der Satz im Handbuch geht als Sendung an [slice-handbuch-abnahme](../open/slice-handbuch-abnahme.md) (§1 dort, *Übernimmt außerdem*, Geber dieser Slice).
- Schreibweise des Namens auf der Leitung zum Upstream (Implementer, 2026-12-01): die Zelle *Weiterleiten × andere Schreibweise des Namens* nennt „unverändert (Nr. 4)“. Der HTTP-Server des Recorders liefert den Namen in kanonischer Schreibweise (`x-http-method` vom Client geht als `X-Http-Method` an den Upstream), wie für jeden Header; Werte und ihre Folge bleiben unverändert (R6). R6 liest die Namen am Upstream ohne Beachtung der Schreibweise und fängt die Schreibweise auf der Leitung nicht; der Code ist dafür nicht geändert. Frage: meint „unverändert“ auch die Bytes des Namens, oder genügt der Satz in `SPEC-121` (Namen ohne Beachtung der ASCII-Schreibweise)? — **Ausgang:** entschieden (Architect, 2026-12-01, Review F-3): „unverändert“ gilt für Werte und ihre Folge; der Name geht in kanonischer Schreibweise, wie jeder Header und vor diesem Slice, mit Entscheidung und *Ungeprüft* in `SPEC-121` Nr. 4; Rasterzelle, DoD-Punkt 1 und R6 nachgezogen. Kein Fänger (akzeptiertes Negativ): der Fake liest über denselben HTTP-Server und sieht allein die kanonische Form; ein Fake auf Rohbytes für eine Form ohne Wirkung an einem Upstream nach RFC 9110 trägt nicht. Belegt einmal durch die Probe am Binary im Review (Rohbytes). **Ausgang bei der Closure:** weiter offen; akzeptiertes Negativ mit *Ungeprüft* in `SPEC-121` Nr. 4, ein Upstream mit bytegenauem Vergleich der Namen ist an keiner Instanz gemessen; der Satz im Handbuch geht mit V-1 an [slice-handbuch-abnahme](../open/slice-handbuch-abnahme.md).
- Randformen (`AGENTS.md` §3.12, §3.16): das Raster schreibt der Architect vor dem ersten Code-Commit; Operationen: aufzeichnen, abspielen, konfigurieren; Argumentarten: Header fehlend, leer, doppelt, andere Schreibweise des Namens und des Werts (`merge`), unbekannter Wert, Header an einem `GET`; eigene Liste, `none` — **Ausgang:** entschieden (Raster unten, Architect, 2026-12-01). **Ausgang bei der Closure:** eingetreten (Review F-3: die Zelle *Weiterleiten × andere Schreibweise des Namens* nannte einen Ort ohne tragenden Wortlaut), im Slice behoben (`SPEC-121` Nr. 4, Zelle nachgezogen); keine Prüfrunde fand eine im Code entschiedene Zelle.

**Raster** (`AGENTS.md` §3.16; Architect, 2026-12-01). Spalten je Header der Menge; Abbruch gilt in keiner Zeile außer der Weiterleitung: der Key ist eine reine Funktion ohne `ctx` (`SPEC-116`).

| Operation | fehlend | leerer Wert | zwei Wertzeilen; zwei Namen der Menge zugleich | andere Schreibweise des Namens | andere Schreibweise des Werts (`merge`) | unbekannter Wert (`FOO`) | an `GET` | Abbruch | Wiederholung |
|---|---|---|---|---|---|---|---|---|---|
| Konfigurieren (`MATCH_VARY_HEADERS`) | Vorgabe der acht (`SPEC-061`, `SPEC-110` Nr. 1) | wie fehlend (`SPEC-110` Nr. 1) | Menge, Doppelte ohne Wirkung (`SPEC-110` Nr. 6) | ohne Wirkung (`SPEC-110` Nr. 6) | gilt nicht: die Liste nennt Namen | ein Token gilt, `none` ist die leere Menge (`SPEC-110` Nr. 1, 6) | gilt nicht | gilt nicht: beim Start | gleiche Menge |
| Key bilden (Record, Replay, Fallback von `hybrid`, Import) | nicht im Tupel, Key wie unter der früheren Vorgabe (`SPEC-116` Nr. 5) | im Tupel, verschieden von fehlend (Nr. 5) | beide Zeilen in ihrer Folge; je Name ein Eintrag (Nr. 5) | zusammengeführt (Nr. 5, `SPEC-115` Nr. 2) | verschieden; nur Leerraum am Rand entfällt (Nr. 5) | geht unverändert ein, keine Deutung (Nr. 5) | geht ein, die Methode des Keys bleibt `GET` (Nr. 2, 5) | gilt nicht: reine Funktion | gleicher Key (Nr. 10) |
| Weiterleiten (`record`) | nichts gesendet | unverändert (`SPEC-121` Nr. 4) | unverändert, alle Werte in ihrer Folge (Nr. 4) | Name in kanonischer Schreibweise, wie jeder Header (Nr. 4, Entscheidung) | unverändert (Nr. 4) | unverändert (Nr. 4) | unverändert; der Upstream entscheidet | wie jede Weiterleitung (`SPEC-121`), kein neuer Fall | je Anfrage eine Weiterleitung |
| Abspielen einer früheren Aufzeichnung | Key unverändert, findet (Nr. 5, Folge) | Key unter der Vorgabe neu: `ODR-E5001` (Nr. 5, Folge) | wie leer | wie leer | wie leer | wie leer | wie leer | gilt nicht | gleiches Ergebnis |

| Zusatz | Entscheidung | Fänger |
|---|---|---|
| Modus `record` | Key nach Vorgabe oder eigener Liste; Weiterleitung unverändert | R2, R6 |
| Modus `replay` | Key der Anfrage nach der Liste des Abspielens; der gespeicherte Key bleibt der der Aufnahme, gefunden wird nur bei gleicher Liste für die getragenen Namen (Nr. 5) | R7, R8 |
| gemischter Bestand (Aufzeichnungen unter zwei Listen, ein Prozess) | eine Liste je Prozess; unter der Vorgabe aufgezeichnet, mit den fünf Namen abgespielt: die getunnelten `ODR-E5001`, die übrigen finden (Nr. 5, *Folge im Betrieb, gemischter Bestand*) | R8, `TestSchreibGemischterBestand` |
| Modus `hybrid` | Fallback zum Upstream ohne die drei (`SPEC-284` Nr. 8 c, unverändert); Fallback auf den Replay mit dem Key nach Nr. 5; Version `2.0` startet nicht (`SPEC-175` Nr. 5) | R2 (Key); der Fallback bleibt Bestand |
| eigene Liste, `none` | ersetzt die Vorgabe (`SPEC-110` Nr. 1) | R4 |
| Name in `REDACT_HEADERS` oder `VOLATILE_HEADERS` | geht nicht ein (Nr. 5) | R5 |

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

**Closure** (Planner, 2026-12-01, Zweig `slice-v2-schreib-replay`; geprüfter Code-Stand `e8b8bb00`, danach allein der Report der Verifikation in `39634f4e`; `main` `9fafdb80` ist enthalten, `main` stand bei der Closure nicht weiter). Geliefert (`LH-FA-05`, `LH-FA-04`, `LH-FA-17`, `LH-QA-04`):

- `X-HTTP-Method`, `X-HTTP-Method-Override` und `X-Method-Override` stehen in der Vorgabe von `MATCH_VARY_HEADERS`; Anfragen ohne sie behalten ihren Key (R3), eine eigene Liste ersetzt die Vorgabe;
- am Handle aus `bootstrap.Build` über HTTP aufgezeichnet und abgespielt: Insert, getunneltes `MERGE` und `PUT`, `PUT`, `DELETE`, Upsert, je mit ihrer Antwort; ältere Aufzeichnungen und gemischter Bestand mit Test (R8); Kennwort in Insert und Upsert geschwärzt (R9);
- Handbuch-Abschnitt *Schreibzugriffe aufzeichnen und abspielen* mit den Folgen aus `SPEC-116` Nr. 5.

**Prüfrunden** (je einmal): Review `2026-12-01-slice-v2-schreib-replay-review` (2 MEDIUM, 1 LOW, 2 INFO; F-1 bis F-3 in `9b8c3089` und `e8b8bb00` geschlossen). Verifikation `2026-12-01-slice-v2-schreib-replay-verifikation`: konform, V-1 (LOW) und V-2, V-3 (INFO); V-1 und V-2 tragen ihren Ausgang in §6, V-3 bleibt ohne Adresse (Fehler der Probe, nicht des Dienstes).

**Gates:** `make gates` grün auf `e8b8bb00` mit frischen Stufen `test` und `race` (Log des Implementers, von der Verifikation gelesen). Für die Closure gefahren: `make docs-check`, `make zeichen-check`. Nicht gefahren: `make gates` auf den Commits der Closure (allein `docs/plan/`), `make gegenproben`; ein CI-Lauf liegt nicht vor.

**Größe** (`SPEC-128` Nr. 9; von Hand, `make groessenmarke` hier nicht gefahren): `Messpunkt slice-v2-schreib-replay: zeilen=10 nebenlaeufig=0 fakes=1 produktcode=5 schaetzung=1005 marke=1400 messung=680` (Stand `Ende`, `git diff --numstat cd943c8d..39634f4e` über die fünf Pfade des Blocks); Produktcode von Hand 4 (erwartet 5). Ende ÷ *S* = 0,68; Auslastung 680 ÷ 1400 = 0,49: zwischen 0,45 und 1,00, keine Meldung an den Architect.

**Lerneintrag** (`modul-05-planning-harness.md` §Closure- und Lerneintrag-Regeln; keine Regel ist verkörpert, darum kein Anker):

- Benannte Spec-Lücke (`LH-FA-05`): `SPEC-121` Nr. 4 *Ungeprüft* — der Name eines weitergereichten Headers geht in kanonischer Schreibweise, ohne Fänger; `SPEC-116` Nr. 5 *Folge im Betrieb, gemischter Bestand* — ein Prozess hat eine Liste, Aufzeichnungen unter zwei Listen spielt er nicht zugleich ab; die Liste je Session ist verworfen.
- Gezählt, nicht verkörpert: Die Folge einer geänderten Vorgabe hängt am Zeitpunkt (Liste der Aufnahme gegen Liste des Abspielens); der Test je Session fand sie nicht, erst die Probe mit zwei Aufzeichnungen in einem Datenverzeichnis (F-1).

**Register:** je eine Datei `evidence/slice-v2-schreib-replay.md` in `BEO-REPO/handbuch-satz-breiter-als-das-verhalten` (F-1), `befund-an-rolle-ohne-artefakt` (F-2, Abweichung vom Plan ohne Adresse in §6), `randform-erst-im-review-entschieden` (F-3) und `folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (V-1). Neu an der Schwelle 3x: `handbuch-satz-breiter-als-das-verhalten` (Ausgang beim Lese-Schritt der nächsten Welle-Closure); die übrigen lagen darüber.

**Paarungen:** Anker: kein Feld `liegt in`, nichts zu paaren. Folge-Slice: [slice-handbuch-abnahme](../open/slice-handbuch-abnahme.md) führt die Sendung zu V-1 in §1 (§1 *Ausdrücklich NICHT* und DoD vorher gelesen, kein Ausschluss trifft sie). Register: jede genannte Kennung besteht als Verzeichnis mit nicht leerem `evidence/`.

**Offen für den Integrationsschritt:** Merge nach `main`, danach `make gates` mit frischen Stufen `test` und `race`, `make groessenmarke`, `make gegenproben` samt Stempel; die Summe mit [slice-v2-fehlerobjekt](../in-progress/slice-v2-fehlerobjekt.md) (§6). Die Vorgabe von `MATCH_VARY_HEADERS` gilt auch im Replay-Pfad des Lasttests `abnahme`; kein Quelltext unter `tests/` und `tools/` außer `schreib_replay_test.go` nennt einen der drei (gelesen), der Key bleibt also (R3); die Laufzeit ist nicht gemessen.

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

**Vorgelagert — offene Beobachtungen sichten:** Register beim Start gesichtet (2026-12-01, `main` `cd943c8d`; Zähler: die Dateien unter `evidence/`). Offen und einschlägig: `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (8×, Schwelle erreicht, Ausgang bei der nächsten Welle-Closure) als Risiko in §6 und im Handbuch-Punkt der DoD; `BEO-REPO/handbuch-satz-breiter-als-das-verhalten` (2×) für das neue Kapitel (die Folge gilt für getunnelte Anfragen, nicht für jede Aufzeichnung); `BEO-REPO/auswahl-statt-menge-der-konfiguration` (1×) für die Vorgabe der Liste (R1 bis R5 laufen als Schleife über die drei Namen und die acht der Vorgabe). `BEO-REPO/antwort-des-owners-auf-weniger-faelle-als-der-vertrag-traegt` (3×) trifft den Slice nicht: S9 hat der Architect entschieden, keine Antwort des Owners steht unter dem Vertrag. `BEO-REPO/zustand-unveraendert-nach-fehler-ohne-ruecklesen`, das die Welle nennt, gilt dem Mock und nicht diesem Slice. Verkörpert und hier zu beachten: `BEO-REPO/berichtigung-erreicht-nicht-jede-stelle` (71×) für die *Stand*-Sätze in Spezifikation und Handbuch, `BEO-REPO/ausgabeformat-wechsel-zieht-tests-ausserhalb-des-blocks-mit` (5×) für die Leser in §3, `BEO-REPO/fix-deckt-die-genannte-mutation-nicht-die-klasse` (89×) und `BEO-REPO/fixture-gleicht-dem-wert-der-mutation` (18×) für die Schleifen über die drei Namen. Kein offener Eintrag erreicht durch diesen Start 3× oder verlangt einen eigenen Slice.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
