# Verifikationsbericht: slice-redaction-orte (Redaction in Bodies und Matrix des Canary) — 2026-11-30

**Frage:** Ist gebaut, was Plan und DoD zusagen? Einmaliger Lauf, nichts repariert.

**Gegenstand:** `git diff f65d4bd8..17d5fad6` auf dem Zweig `slice-redaction-orte`. Review `2026-11-30-slice-redaction-orte-review`.

**Modell:** claude-sonnet-5-5 · **Entscheidungs-Bezug:** keine ADR im Slice; Vertrag `LH-FA-14.a`, `SPEC-118` Nr. 3, 12, 14, `SPEC-041` Nr. 11, Lastenheft 0.14.0 `LH-FA-14` und `LH-QA-04`.

**Urteil:** Das Verhalten entspricht dem Vertrag. Am gebauten Binary fand sich kein Weg, der in den Formen 1 und 2 gegen den Vertrag ein Geheimnis speichert, und kein Bruch von Match-Key, Replay oder Import. DoD 2 und 3 sind erfüllt. DoD 1 ist **nicht vollständig** erfüllt: einer Zusage an der Aufrufstelle fehlt der Fänger (V-1, MEDIUM).

## DoD

| DoD-Punkt | Ergebnis | Beleg |
|---|---|---|
| 1 Redaction: Formen 1 und 2, derselbe Match-Key, je Zusage ein Test mit gesehener Mutation | teilweise | Verhalten erfüllt (Abschnitte unten); Fänger lückenhaft: V-1 |
| 2 Canary: Matrix, Zellenzahlen, Stand-Sätze | erfüllt | 591 Zellen mit 99, 41, 451 als Literale, Zeile in `harness/README.md` und *Stand* in `SPEC-041` gleich; `TestSicherheitMatrix` grün; Treiber wertet SKIP und fehlenden PASS-Namen als rot |
| 3 Handbuch, `make handbuch-check` grün | erfüllt | alle im Punkt genannten Absätze und die Zeile *Bodies* im Diff berichtigt, vorhandene Datenverzeichnisse genannt; `handbuch-check` in `make gates` (Stufe aus dem Cache) |
| `make gates` grün | erfüllt | Stempel des Implementers passte vor meinem Lauf zu `17d5fad6` und zum Arbeitsbaum; eigener Lauf rc=0 |
| Review-Report | erfüllt | F-1 bis F-3 bearbeitet; der Fix zu F-1 deckt den Faktor Status, nicht den Textfall (V-1) |
| Vertrag vor dem Code | erfüllt (abgehakt) | — |
| Closure-Notiz, Beleg-Stand und Roadmap, Register, Risiko-Ausgänge, Paarungen | offen | Closure steht aus |

## Sensoren

- `make gates` unter der Sperre auf `17d5fad6`: rc=0. **Alle `RUN`-Schritte der Bau-Stufen kamen aus dem Cache** (`CACHED`): `deps`, `pruefung`, `build`, `test`, `race`, `lint`, `handbuch`, `katalog`, `groessenmarke`, `zeichen`. Frisch liefen die Container-Läufe, darunter `test-security`, `test-integration`, `test-contract`, `test-determinism`, `test-image`, `docs-check` und `a-check`.
- `test` mit `--no-cache-filter test`: rc=0, Stufe 311 s.
- `race` mit `--no-cache-filter race`: rc=0, kein Datenrennen gemeldet. Host-Last 14,7 vorher, 8,0 nachher, dazwischen bis 24 (4 CPUs, fremde Läufe parallel).
- Größenmarke: Messung 1788 von Marke 2100.
- `make gegenproben` nicht gefahren.

**Laufzeit `hexagon/model` unter `-race`:** 230,1 s in meinem Lauf (Implementer 204,5 s), also 51 % der Marke 450 s aus `SPEC-122` Nr. 5. Die neuen Tests des Slice allein brauchen unter dem Detektor 6,4 s, davon `TestRedigiereBodyPfadErzeuger` 4,4 s (ein Lauf, Host-Last 6,8 bis 15,6); die Zeit des Pakets stammt aus dem Bestand. Kein Befund. Längstes Paket desselben Laufs ist `src/bootstrap` mit 351,9 s (vom Slice nicht geändert).

## Adversarial am gebauten Binary

Wegwerfkopie, eigener Upstream auf der Loopback, Anfragezeile byte-gleich über eine eigene TCP-Verbindung, Container ohne Netz. 58 Fälle mit eigenem Kennwert je Richtung, gesucht in jeder Datei unter der Arbeitswurzel, in `stdout`, `stderr` und beim Abspielen in jeder Antwort (die Antworten der Verwaltungsschnittstelle deckt allein die Matrix). Modi `record`, dann Import (`entity_count` 1), Workspace, `replay` (anderer Wert, gleicher Wert, ohne `REPLAY_REDACTED_BODIES`) und `hybrid` mit Replay-Fallback.

**50 Fälle mit Soll weg: kein Kennwert gespeichert oder ausgegeben.** Formen, darunter solche, die weder Plan noch Review nennen: gemischte Kodierung und Schreibweise (`Pa%53sWORD`), ganz und doppelt kodierter Name, `%09`, `%0D%0A`, `%2E%20%2E`, kodiertes `;` und `(`, rohes `\`, `p%61ssword;x=%25zz`, `password%00%00;a`; Request mit `Transfer-Encoding: chunked`, Anfrage und Antwort in `gzip`, `DELETE` mit Body, Wurzel-String, `+json` in Großschreibung, `application/atom+xml`, fehlender `Content-Type`, `$value` zwei Segmente unter dem Namen, `%24value`, `$value` hinter `%5C`; `$batch` als `$ba%54ch`, `$batch%3Bx`, `$BATCH/`, `%24batch%0D%0A`, `%2524%2562atch`, `//$batch`, mit Query, als 202.

**Grenzen laut Vertrag (Kontrolle, gespeichert):** `password%7F`, `password%C2%A0`, `NS.password`, `/password`, `%2570assword;q=50%25` (zweiter Durchgang ungültig, `SPEC-118` Nr. 14 b), `password%3Fx`. Der erste Teil des Pfads zählt nach Vertrag nie; die übrigen fallen unter *Out-of-Scope* von `LH-FA-14`.

**Match-Key und Rundlauf mit neuen Pfadformen** (das Negativ des Plans führt dafür keinen Fall; hier am Binary gefahren):

| Modus | Ergebnis |
|---|---|
| `replay`, anderer Wert | 22 Anfragen mit geschwärztem Body treffen mit `X-Recorder-Match-Redacted: true`; 30 Antworten 200 und eine 500, alle mit Marker; 2 `ODR-E5008` (`%24value`, `%5C$value`: Antwort verworfen); 17 `ODR-E5001` (13 `$batch`, dazu Atom, fehlender Typ, `gzip`-Anfrage, `$value`-PUT als Text) |
| `replay`, gleicher Wert | dieselbe Verteilung |
| `replay` ohne `REPLAY_REDACTED_BODIES` | 33 `ODR-E5008`, 17 `ODR-E5001`, keine 200 |
| `hybrid`, Replay-Fallback `unsupported` | 11 Treffer mit `X-Recorder-Match-Redacted`, 16 Antworten 200; 25 `ODR-E6005` aus dem Mock vor jedem Fallback |

Kein Aufruf des Upstreams in `replay` und `hybrid`.

**Überschwärzung:** Import und Replay blieben heil. Gesehen: unter einem Geheimnis-Pfad wird auch `value@odata.type` zum Marker (vertragsgemäß, `@` zählt allein am Anfang des Namens); ein typisierter Client kann daran scheitern, sichtbar allein mit `REPLAY_REDACTED_BODIES=true`.

**Pfadregel in JSON, Differenzprobe:** 300 000 zufällige Bäume (Annotationen auch escaped, Zahlen, leere Container, doppelte Namen, teils byteweises Lesen) gegen ein Orakel ohne Code des Redaktors: 222 615 geschwärzt, 77 385 verworfen, keine Abweichung.

## Matrix: nicht still grün

| Mutation (eigene Wegwerfkopie) | Ergebnis |
|---|---|
| Import übernimmt die Entity der Collection nicht | rot: `entity_count nicht 1` |
| Replay findet nie etwas | rot: `keine Antwort des Replay ist 200` und Kontrolle der Antworten |

Offen bleibt das in `SPEC-041` Nr. 10 n benannte Negativ (geschwärzt gegen verworfen und Ankunft je Zelle).

## Zusage und Fänger, eigene Mutationen

Je Mutation eine Wegwerfkopie; gefahren die Pakete `model`, `services/record`, `services/replay`, `services/hybrid` und `tests/integration` sowie `TestSicherheitMatrix` am mutierten Binary; ein Lauf, ohne Nebenläufigkeit.

| Mutation | Unit und Integration | Matrix |
|---|---|---|
| M1 `Pfad` der Antwort leer, wenn `Wert` wahr (`record/ende.go`) | grün | grün |
| M2 `Pfad` der Antwort leer bei `Content-Encoding` | grün | grün |
| M3 `Pfad` im Replay leer bei Request ohne Länge | grün | grün |
| M4 `Pfad` des Requests beim Aufzeichnen leer bei Request ohne Länge | grün | grün |
| M5 die `@`-Ausnahme endet auf Tiefe 1 nie | rot (`…Annotation`, `…Baum`, `…Wiederholung`) | nicht gewertet |
| M6 Pfad ab dem neunten Segment ungelesen | grün (akzeptiertes Negativ *Prüfgrenze*) | grün |

## Befunde

| ID | Kategorie | Befund | Quelle | Pfad | Adresse |
|---|---|---|---|---|---|
| V-1 | MEDIUM | Der `Pfad` der **Text**-Antwort hat an der Aufrufstelle keinen Fänger (M1): jeder `$value`-Fall der Aufrufer-Tests und die Matrix (M4) führen den gelisteten Namen unmittelbar vor `$value`, dort schwärzt schon die Namensregel. Mit M1 bleiben alle genannten Tests grün, und am Binary stehen die Kennwerte zu `/Users(7)/password/hash/$value` und `/Users(8)/password%20/$value` im Blob. Der Code verhält sich heute richtig. Verwandt, ohne eigenen Befund: M2 bis M4 (die Aufrufer-Tests führen auf einem Geheimnis-Pfad keine gepackte Antwort und keinen Request ohne Länge) | `SPEC-118` Nr. 12 b; Zeilen I7, I9; `AGENTS.md` §3.15, §3.17 | `src/hexagon/services/record/pfad_test.go` | Implementer |
| V-2 | LOW | `raw_query` trennt allein an `&`: bei `?x=1;access_token=…` und `?$top=1;api_key=…` steht der Wert eines **gelisteten** Namens unter `DATA_DIR`. Bestand, nicht von diesem Slice eingeführt oder zugesagt. Ob *Out-of-Scope* („Namen, die keine Redaktionsregel nennt“) den Fall deckt, ist Lesart: `SPEC-115` Nr. 4 sieht den Namen `x`, *Ungeprüft* in `SPEC-115` nennt `;` allein für die URL-Regel, und [Teil II](../plan/planning/in-progress/slice-redaction-header-query.md) ändert die Zerlegung nicht. Vor dem Urteil über `LH-QA-04` entscheiden | `LH-QA-04`, `LH-FA-14` | `spec/spezifikation.md` (`SPEC-115` Nr. 4) | Planner, Owner |
| V-3 | INFO | Plan §3: die Tabelle hat 17 Zeilen, die Schätzung 1515 stammt von 15; `make groessenmarke` meldet *Tabelle ergibt 1675*. Messung unter der Marke. §6: zwei Risiken (Match-Key und Property-Regel) stehen in einer Zeile, so schon auf `main`; bei der Closure braucht jedes seinen Ausgang | `AGENTS.md` §3.9; `SPEC-128` | `docs/plan/planning/done/slice-redaction-orte.md` | Planner (Closure) |
| V-4 | INFO | Das Handbuch sagt „bis zu zweimal“ für die `%`-Kodierung und nennt nicht, dass ein Durchgang mit ungültiger Kodierung den Text lässt, wie er ist (`%2570assword;q=50%25` bleibt Klartext). Der Satz zu Schreibweisen, die erst der Upstream deutet, trägt den Fall nur allgemein | `SPEC-118` Nr. 14 b; `LH-RB-04` | `docs/user/benutzerhandbuch.md` | Planner |

## Plan gegen Code

- Plan §3 nennt die geänderten Dateien; der Diff enthält darüber hinaus allein den Review-Report.
- Die Zeilen I1 bis I17 nennen Tests, die es gibt, `TestM4/Replay-Fallback` ebenso; I15 ist ein benanntes Negativ.
- Die Mutationen des Plans (*Gesehen*) sind nicht wiederholt, außer der aus A3.
- Die Negative zum Rundlauf neuer Formen und zu `hybrid` bleiben als Aussage über die Tests richtig; das Verhalten ist oben einmal am Binary belegt.

## Nicht geprüft

Version 2.0 am Dienst, TLS, Trailer, mehrere Services, Modus `mock`, ob ein echter OData-Dienst eine der Pfadformen als `$batch` oder Eigenschaft deutet, `make gegenproben`.
