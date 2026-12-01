# Review-Report: slice-v2-schreib-replay — 2026-12-01

**Review-Art:** Code — Diff gegen Plan, Spezifikation, Entscheidungen und Hard Rules; nicht gegen die DoD.

**Gegenstand:** `1534f880..f150c807`; Slice-Commits `dd0e2d80`, `f150c807`.

**Skill:** `.harness/skills/reviewer.md` @ `c3741274` ·
**Modell:** claude-opus-5-5 · **Datum:** 2026-12-01

> **Zitier-Form** *(dieser Block bleibt stehen — er ist Norm, kein
> Ausfüll-Hinweis; die `<Platzhalter>` darin sind Formbeispiele)*. Dieser
> Report friert ein; was er zitiert, bewegt sich
> weiter. Deshalb: **Kennung, nicht Adresse** — `slice-<Kennung>` statt seines
> Lifecycle-Pfads, `make <target>` statt eines Links auf die Sensor-Datei, eine
> Baseline-Stelle als **Tag + Pfad in Inline-Code** statt als Link
> (`v<X.Y.Z>` · `regelwerk/<datei>.md` §<Abschnitt>). Der vendored Baum trägt
> genau einen Tag; der Sprung löscht den alten, und ein Link darauf färbt beim
> nächsten Bump ein Artefakt rot, das niemand mehr anfassen darf. Ein `pfad`-Feld
> auf den **geprüften Gegenstand** ist davon nicht betroffen — es zitiert den
> Stand des Laufs und darf ihn festhalten (`v<X.Y.Z>` ·
> `regelwerk/grundlagen-harness-dateien.md` §harness/README.md als
> Einstiegspunkt — diese Zeile ist selbst ein Beispiel der Form).

**Eingangs-Kontext:**

- Plan `slice-v2-schreib-replay` (§1 bis §4, §6 mit Raster und Zusatztabelle), Welle `welle-odata-v2-schreiben` (S9, Startausnahme)
- `spec/lastenheft.md`: `LH-FA-04`, `LH-FA-05`, `LH-FA-14`, `LH-FA-17`, `LH-QA-02`, `LH-QA-04`
- `spec/spezifikation.md`: `LH-FA-05.a`, `SPEC-061`, `SPEC-110` Nr. 1 und 6, `SPEC-115` Nr. 2, `SPEC-116` Nr. 5 und 8, `SPEC-117`, `SPEC-121` Nr. 4, `SPEC-284` Nr. 8 c
- Keine ADR im Diff oder in den Commit-Nachrichten genannt; der Plan begründet in §6 (S9), warum keine nötig ist.
- `AGENTS.md` (Hard Rules, besonders §3.9, §3.13, §3.15 bis §3.17)

**Eigene Läufe** (Container aus dem Image der Stufe `test`, per Kennung gepinnt, ohne Netz, 4 GiB ohne Swap, 4 CPU, Wegwerfkopie aus `git archive f150c807`, je Lauf unter der gemeinsamen Sperre; Skripte und Probe im Scratchpad, auf dem Host lief keine Toolchain):

- Ohne Mutation: die elf Tests des Slice grün (`TestKonfigDefaults`, `TestKonfigVaryVorgabe`, `TestAdminInspektionVerdrahtet`, vier `TestVaryMethode…`, vier `TestSchreib…`).
- Probe am gebauten Binary (`go build ./src/bootstrap/main`, Start mit `start` über Umgebungsvariablen, Admin-Schnittstelle mit Token): ein eigener Upstream liest jede Anfrage als Rohbytes. Aufgezeichnet unter der Vorgabe: Insert mit Kennwort, je Name (`x-http-method`, `X-HTTP-Method-Override`, `x-METHOD-override`) ein getunneltes `MERGE` und `PUT` mit gleicher Adresse und gleichem Body, ein `POST` mit leerem Body und zwei Wertzeilen (`merge`, `FOO`), dazu `PUT`, `DELETE` und Upsert mit Kennwort. Danach `close`, Import, Workspace, zwei Abspielläufe in umgekehrter Folge.
- Eigene Mutationen an Elementen, die der Plan nicht nennt (Tabelle unten).

**Ergebnis der Probe am Binary:**

| Gegenstand | beobachtet |
|---|---|
| Werte am Upstream | je Name unverändert und in ihrer Folge, zwei Zeilen bleiben zwei Zeilen (`merge`, `FOO`); der `POST` ohne Body kommt mit 0 Bytes an |
| Name am Upstream | in kanonischer Schreibweise: `x-http-method` → `X-Http-Method`, `X-HTTP-Method-Override` → `X-Http-Method-Override`, `x-METHOD-override` → `X-Method-Override` |
| Abspielen unter der Vorgabe | 16 von 16 Anfragen erhalten Status und Body ihrer Aufnahme, auch die drei Paare `MERGE`/`PUT`; Insert und Upsert mit anderem Kennwort finden ihren Austausch |
| Abspielen derselben Aufzeichnung mit den fünf Namen | die 4 Anfragen ohne die drei finden; alle 12 mit einem der drei erhalten `404` `ODR-E5001` |
| Kennwort im Datenverzeichnis | `grep -rl` über `DATA_DIR` nach beiden Kennwörtern: kein Treffer |

| Mutation (eigene) | Ort | rot | grün bleibt |
|---|---|---|---|
| ohne | — | — | alle elf |
| MA: `X-HTTP-Method-Override` fehlt in der Vorgabe (Gegenprobe zu m1b des Plans) | `konfig_werte.go` | `TestKonfigDefaults`, `TestKonfigVaryVorgabe`, `TestAdminInspektionVerdrahtet`, `TestVaryMethodeVorgabe`, `TestVaryMethodeAusgenommen`; `TestSchreibRundlauf` allein das Paar dieses Namens; `TestSchreibAeltereAufzeichnung` allein die sechs Fälle dieses Namens | die Fälle der zwei anderen Namen |
| MB: zwei Wertzeilen eines der drei in umgekehrter Folge weitergeleitet | `record/header.go`, `weiterzuleiten` | `TestSchreibWeiterleitung`, je Name der Fall `merge`, `FOO` | übrige Tests |
| MC: ein leerer Wert eines der drei nicht weitergeleitet | `record/header.go`, `weiterzuleiten` | `TestSchreibWeiterleitung`, je Name der Fall mit leerem Wert | übrige Tests |
| MD: von einem Vary-Header geht allein der erste Wert in den Key | `model/schluessel.go`, `vary` | `TestVaryMethodeVorgabe` | die Tests am Handle |
| ME: allein `REDACT_HEADERS`, nicht `VOLATILE_HEADERS` ausgenommen | `model/schluessel.go`, `vary` | `TestVaryMethodeAusgenommen` | die Tests am Handle |
| MG: ein Header, dessen Werte leer sind, gilt im Key als fehlend | `model/schluessel.go`, `vary` | `TestVaryMethodeVorgabe`; `TestSchreibAeltereAufzeichnung` allein die drei Fälle mit leerem Wert | übrige Tests |


---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Der Absatz zu älteren Aufzeichnungen schließt mit „Es zählt die Liste, mit der der Dienst beim Abspielen läuft, nicht die der Aufnahme“; der Key des Austauschs entsteht aber beim Aufzeichnen mit der Liste der Aufnahme, und nur bei gleicher Liste findet das Abspielen. Am Binary: eine unter der Vorgabe aufgezeichnete Session, abgespielt mit den fünf Namen, die der Absatz für ältere Aufzeichnungen empfiehlt, gibt allen 12 getunnelten Anfragen `ODR-E5001`; ein Betreiber, der in einem Datenverzeichnis eine ältere und eine neue Aufzeichnung hält und der Empfehlung folgt, verliert die getunnelten Anfragen der neuen, und das Handbuch nennt nicht, dass ein Prozess nur eine Liste für alle Sessions hat. Adresse: Implementer (Satz), Architect (die Folge in `SPEC-116` Nr. 5 nennt den gemischten Bestand nicht). | `LH-FA-05`; `AGENTS.md` §3.11; Reviewer-Skill „unklare Fehlerbehandlung am Rand des Spec-Bereichs“ | `docs/user/benutzerhandbuch.md` · „Es zählt die Liste, mit der der Dienst beim Abspielen läuft, nicht die der Aufnahme.“ | nein — kein Gate liest den Satz; die Probe zeigt das Verhalten | Handbuch-Satz breiter als das Verhalten |
| F-2 | MEDIUM | Zwei Abweichungen vom Plan stehen allein als Absatz in §3: R6 bis R9 fahren den Handle aus `bootstrap.Build` statt des gebauten Binary, und R9 liest die Rohbytes über die Suche der Integrationstests statt über den Adapter `sqlite`. Die DoD verlangt in Punkt 1 „am Binary belegt (Test)“ und in Punkt 2 „Ein Test am Binary“, die Tabelle *Zusage · Fänger* sagt in R7 „Am Binary“; §6 trägt zur Abweichung keine Zeile mit Ausgang *offen* und Adresse, die Zeile zu R6 nennt „nicht am gebauten Binary“ ohne Adresse. Damit hat niemand entschieden, ob der Handle die DoD trägt, und die Verifikation findet einen Punkt ohne Entscheidung. | `AGENTS.md` §3.13 (Abweichung vom Plan), §3.9 | Plan §3 · „Abweichung von der Tabelle *Zusage · Fänger*“; Plan §6 · „nicht am gebauten Binary im Container.“ | nein | Abweichung vom Plan ohne Adresse in §6 |
| F-3 | LOW | Die Zelle *Weiterleiten × andere Schreibweise des Namens* nennt „unverändert (Nr. 4)“; `SPEC-121` Nr. 4 sagt das für Werte und ihre Folge, nicht für die Bytes des Namens. Am Binary kommt jeder der drei Namen in kanonischer Schreibweise an, auch die Schreibweise der Spezifikation selbst (`X-HTTP-Method` → `X-Http-Method`). Bewertung des offenen Punkts: HTTP vergleicht Namen ohne Schreibweise (RFC 9110 §5.1), das Verhalten gilt für jeden Header und ist älter als der Slice; ein Upstream, der Namen byte-genau vergleicht, sieht den Namen anders als vom Client gesendet. Der Implementer hat den Punkt richtig an den Architect gegeben, der Code ist nicht geändert. Adresse: Architect. | `AGENTS.md` §3.16 (Zelle nennt einen Ort, dessen Wortlaut die Entscheidung nicht trägt) | Plan §6, Raster · „Weiterleiten (`record`)“; Plan §6 · „Schreibweise des Namens auf der Leitung zum Upstream“ | ja — Probe am Binary | Rasterzelle ohne tragenden Wortlaut |
| F-4 | INFO | Ob R6 bis R9 am Handle die DoD tragen, ist die Frage des Verifiers. Für das Verhalten gilt: `konfig` der Integrationstests lädt über `bootstrap.LadeKonfiguration` aus Umgebungszeilen, `hochgefahren` fährt `bootstrap.Build` mit echtem Listener; das Binary fügt allein `cli.Run` hinzu. Die Probe am Binary zeigt dieselben Ausgänge wie R6, R7 und R8 (Tabelle oben) und kein Kennwort im Datenverzeichnis. | `LH-FA-05`, `LH-FA-04` | `tests/integration/schreib_replay_test.go` · „func schreibAufnahme(“ | ja — Probe | — |
| F-5 | INFO | Die Zusatztabelle führt für `hybrid` als Fänger R2; R2 bildet den Key im Modell. Den Weg der Regeln in den Replay von `hybrid` trägt `baueReplay`, das `replay` mit demselben Aufruf baut (gelesen); eine Mutation dort macht R7 und R8 rot. Eigene Mutationen am Pfad von `hybrid` sind nicht gefahren; der Modus startet für Version `2.0` nicht. | `AGENTS.md` §3.16 (Modus) | Plan §6, Zusatztabelle · „R2 (Key); der Fallback bleibt Bestand“ | nein | — |

## Klasse der Zusagen (§3.15, §3.17)

- **Drei Namen:** jeder Fänger von R1 bis R9 läuft als Schleife über `X-HTTP-Method`, `X-HTTP-Method-Override` und `X-Method-Override`; MA trifft allein die Fälle des fehlenden Namens, die beiden anderen bleiben grün. Schreibweisen des Namens: klein, groß, gemischt im Key (R2), klein an der Leitung (R6), zwei Schreibweisen in einer Map (R2).
- **Werte:** fehlend, leer, `MERGE`, `merge`, `PUT`, `DELETE`, `FOO`, zwei Wertzeilen in beiden Folgen, Leerraum am Rand, zwei und drei Namen zugleich (R2, 29 verschiedene Keys); an der Leitung ein Wert, zwei Zeilen, leerer Wert, `GET` (R6).
- **Methoden:** R3 läuft über sieben Methoden mit und ohne Body und mit und ohne die übrigen Header (28 Fälle); R7 führt Insert, je Name getunneltes `MERGE` und `PUT`, `PUT`, `DELETE` und Upsert (`PATCH`). Ein echtes `MERGE` als Methode führt R7 nicht; DoD und Plan nennen es nicht.
- **Modi:** `record` (R2, R6), `replay` (R7, R8, zwei Listen), `hybrid` F-5, `mock` bildet keinen Key aus der Liste (gelesen, ohne Befund). Die Diagnose der Vorgabe läuft in vier Modi (`TestAdminInspektionVerdrahtet`).
- **Kennwort (`LH-QA-04`):** Insert und Upsert, Rohbytes jeder Datei unter `DATA_DIR`, Gegenprobe mit sichtbarem Wert und Marker; die Schwärzung des Request-Bodys hängt nicht an der Methode (`nimmRequestAuf` in `record/ende.go`, gelesen). Das Kennwort in einer Antwort ohne Schalter `ODR-E5008`, mit Schalter der Marker. Ohne Befund.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/bootstrap/` | geprüft, ohne Befund; Produktcode allein die Vorgabe in `konfig_werte.go`, Kommentar trägt eine Zusage mit Rang-Zeiger |
| `tests/integration/` | F-4; sonst geprüft, ohne Befund |
| `docs/user/` | F-1; sonst geprüft, ohne Befund; Tabelle der Konfiguration, Abschnitt zur Methode im Header, eigene Liste, geschwärzte Bodies und `$batch` entsprechen der Probe und den Tests; `make handbuch-check` in diesem Lauf nicht gefahren |
| `spec/` | geprüft, ohne Befund; die drei *Stand*-Sätze (`LH-FA-05.a`, `SPEC-116` Nr. 5, `SPEC-061`) sind entfernt, kein weiterer Satz nennt die Vorgabe als nicht geliefert |
| `docs/plan/planning/` (Plan) | F-2, F-3, F-5; sonst geprüft, ohne Befund; die Messung der Größenmarke (667 unter 1400) ist nicht nachgerechnet |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 2 |
| LOW | 1 |
| INFO | 2 |

**Finding-Klassen dieses Laufs:** Handbuch-Satz breiter als das Verhalten · Abweichung vom Plan ohne Adresse in §6 · Rasterzelle ohne tragenden Wortlaut

## Verdikt

**Merge-blockierend:** ja — F-1 (Implementer, Architect) und F-2 (Implementer). Am Binary kein Produktfehler beobachtet; Weiterleitung, Abspielen unter der Vorgabe, Folge unter den fünf Namen und Schwärzung des Kennworts verhalten sich wie Spezifikation und Tests sagen.

**Übergabe:** F-1 (Satz) und F-2 an den Implementer; F-1 (Folge bei gemischtem Bestand) und F-3 an den Architect; F-4 an den Verifier. Die Finding-Klassen gehen in §7 des Slice. Der Report ersetzt keine Verifikation.
