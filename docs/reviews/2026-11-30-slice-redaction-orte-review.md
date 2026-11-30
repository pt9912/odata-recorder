# Review-Report: slice-redaction-orte (Redaction in Bodies und Matrix des Canary) — 2026-11-30

**Review-Art:** Code gegen Plan, Spezifikation, Entscheidungen und Hard Rules. Kein Review gegen die DoD (Aufgabe des Verifiers). Genau ein Lauf.

**Gegenstand:** `git diff e60987ef...9e85e528`.

**Skill:** `.harness/skills/reviewer.md` @ Stand des Zweigs (`9e85e528`) · **Modell:** claude-sonnet-5-5 · **Datum:** 2026-11-30

**Eingangs-Kontext:** Plan `slice-redaction-orte` (§1, §3, §6); `LH-QA-04`, `LH-FA-14` (Lastenheft 0.13.0, Out-of-Scope); `LH-FA-14.a`, `SPEC-118`, `SPEC-119`, `SPEC-121`, `SPEC-127`, `SPEC-135`; `SPEC-041` Nr. 11; Audit `2026-11-29-redaction-audit`; `AGENTS.md` §3. Der Diff berührt keine ADR.

**Urteil:** Am gebauten Binary ließ sich kein Weg finden, der gegen den Vertrag ein Geheimnis speichert. Record, Replay und der Replay-Fallback in `hybrid` bilden für die neuen Fälle denselben Match-Key. Eine Zusage an der Aufrufstelle (jeder Status) hat keinen Fänger (F-1).

**Vorgehen.** Je Lauf ein Wegwerf-Container ohne Netz und ohne Mount (`--memory=4g`, `--cpus=4`), einer zur Zeit, unter `flock /tmp/odata-recorder-heavy.lock`; Mutationen nur auf Kopien.

- **Probe am Binary** (eigener Upstream auf der Loopback, `SERVICE_ODATA_VERSION` 4.0 und 2.0, 96 Austausche mit eigenem Wert je Richtung): Schreibweisen und Stellen von `$batch`, Content-Type-Formen, `gzip`, Fehlerantworten; Geheimnis-Pfade mit Klammern, `%XX`, Schlüssel als Segment, Typ-Cast, `$links`, `$value`; 500 und 600 Ebenen, `@`-Mitglieder, XML, Formular, Text; `record`, `record` bei totem Upstream, danach `replay` und `hybrid` mit anderem Wert. Gesucht in jeder Datei unter `DATA_DIR`, `stdout`, `stderr` und den Antworten der Verwaltungsschnittstelle. Unter 4.0 und 2.0 je 150 Werte weg und 30 im Klartext; alle 30 stammen aus Pfadformen, die der Vertrag nicht erfasst (F-4). Bei totem Upstream stand keiner der Werte, die weg sein sollen, und auch keiner dieser 30 in einer Datei.
- **Match-Key:** unter 4.0 trafen die Fälle eines Geheimnis-Pfads mit speicherbarem Request-Body in `replay` mit anderem Wert (mit `X-Recorder-Match-Redacted`); 31 Austausche liefen in `hybrid` über den Replay-Fallback; ein JSON-`$batch` mit Request-Body ist `ODR-E5001`. Für 2.0 ist allein die Aufzeichnung geprüft (das Dokument der Probe passte nicht zum Dienst, kein Import).
- **Zweite Probe:** rohe Anfragezeile mit ungültigem `%`, `#`, `%FF`, Backslash, `%C5%BF`, Service-Root `/odata` und `/`. Ungültiges `%` weist `net/http` mit 400 ab, `#` endet mit `ODR-E9001` vor dem Upstream; `stderr` trug keinen Wert.
- **Mutationen** (eigene, 15 verschiedene: 14 gegen `src/hexagon/model`, `services/record`, `services/replay`, `tests/integration` und die Matrix; die Mutation zu F-1 zusätzlich und die in `hybrid` gegen alle Pakete): rot sind `$batch` als Suffix, ganzer Pfad vor dem Teilen dekodiert (`$batch` und Geheimnis-Pfad), Name getrimmt, Name am `;` geschnitten, `@`-Ausnahme mit `>=`, Pfadregel nur bis Tiefe 3, Zahl ohne `0` und `-`, verwerfen statt schwärzen (Unit-Tests; Matrix grün, F-6), `Pfad` der Antwort nur bei `GET`, `Pfad` des Requests nur bei `PUT`, `Pfad` im Replay ohne `%`, veränderter Pfad im Replay-Fallback von `hybrid` (`TestM4/Replay-Fallback`). Grün: `@`-Ausnahme mit `<=` (gleichwertig) und F-1.
- **Matrix, Vakuum:** instrumentierte Kopie: alle 591 Werte erreichten den Upstream oder den Client.
- Nicht gefahren: `make gates`, `make test-security`, `make test-race`, `make gegenproben`; die Mutationen des Implementers sind nicht wiederholt. In den Läufen gegen alle Pakete waren Stufen unter `tests/e2e` auch ohne Mutation rot (Container ohne die Aufbauten der Treiber); verglichen sind dort allein `src/` und `tests/integration`.

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Die Zusage „für jeden Status" hat an der Aufrufstelle keinen Fänger: setzt `leite` den `Pfad` der Antwort allein bei Status unter 400, bleiben alle Tests unter `src/` und `tests/integration` und die Matrix grün. Versagen: der Fehler-Body zu `PUT /Users(1)/password` und eine JSON-Fehlerantwort auf `$batch` stünden im Klartext im Blob, ohne rotes Gate. Der Code selbst verhält sich heute richtig. | `SPEC-118` Nr. 3 und 12; `AGENTS.md` §3.15; `LH-QA-04` | `src/hexagon/services/record/pfad_test.go` · „u.upstream.plane(antwort(200, textHeader(\"application/json\"), koerper(antwortWert)))" (Stelle: `src/hexagon/services/record/ende.go`, `capture.Eingang` der Antwort) | ja — die Mutation gegen `make test` und `make test-security` | Allaussage über Status ohne Fall je Aufrufstelle |
| F-2 | LOW | Zeile I10 sagt „auch als Replay-Fallback in `hybrid`" zu und nennt zwei Fänger, die `hybrid` nicht fahren; die Zeile `hybrid` der Zusatztabelle nimmt den Fall mit Grund, ohne Folge, an. Einen veränderten Pfad fängt `TestM4/Replay-Fallback`, den der Plan nicht nennt. | `AGENTS.md` §3.15 | `docs/plan/planning/in-progress/slice-redaction-orte.md` · „am Modus `hybrid` ohne eigenen Fall: akzeptiert, derselbe Dienst" | nein | Akzeptiertes Negativ ohne Folge |
| F-3 | LOW | Die Umsetzung hat den Vertrag ergänzt (`SPEC-041` Nr. 11 c: das `$metadata` nennt den Namen aus J als Property) und `*Stand:*`-Sätze geändert; §3 führt beide Dateien als „erledigt (Architect, vor dem Code)", und weder §3 noch §6 nennt die Ergänzung. Sachlich trifft der Satz zu (`SPEC-126` Nr. 9 d). | `AGENTS.md` §3.9, §3.13 | `docs/plan/planning/in-progress/slice-redaction-orte.md` · „erledigt (Architect, vor dem Code)" | nein | Vertragsänderung nicht im Plan |
| F-4 | INFO | An den Architect: nach dem Wortlaut des Vertrags und am Binary gesehen werden Bodies gespeichert bei `/$batch;jsessionid=1`, `/$batch%2F`, `/x%2F$batch`, `/$batch%20`, `/$batch.`, `/%2524batch` (samt `authorization` einer Teilanfrage) und bei `password;v=1`, `password%20`, `NS.password`, `x%2Fpassword`, `pass%2577ord`. Ob ein Dienst eine dieser Formen als `$batch` oder Property ausführt, ist nicht geprüft; ebenso läge die JSON-Antwort eines asynchronen Batch hinter einer Statusadresse ohne Segment `$batch` außerhalb der Regel (nicht gemessen). *Out-of-Scope* von `LH-FA-14` nennt Werte in Pfad und Schlüssel, nicht Bodies hinter solchen Pfadformen. | `SPEC-118` Nr. 3 und 12; `LH-FA-14` | `spec/spezifikation.md` · „einmal `%XX`-dekodiert, ohne Beachtung der ASCII-Schreibweise) gleich `$batch`" | ja — Probe am Binary | Pfadform außerhalb der Segmentregel |
| F-5 | INFO | An den Architect: die Kontrolle „der Spurwert der Entity steht in einer Antwort oder Datei" kann nicht rot werden, weil die aufgezeichnete Antwort ihn trägt (und die Antwort des Replay ihn wiederholt). Der Plan führt das als akzeptiertes Negativ mit Grund und Folge; die Ursache liegt im Wortlaut des Vertrags. Unabhängig davon erreicht kein Wert einer Zelle den Import (die gelesene Collection trägt keine). | `SPEC-041` Nr. 11 d | `tests/e2e/sicherheit_matrix_test.go` · „!bytes.Contains(replay.b, []byte(sicherheitMatrixSpur)) && !bytes.Contains(dateien, []byte(sicherheitMatrixSpur))" | nein | Kontrolle durch Aufbau erfüllt |
| F-6 | INFO | Die Matrix unterscheidet *geschwärzt* nicht von *verworfen* (verwirft der Redaktor jeden Body eines Geheimnis-Pfads, bleibt sie grün; die Unit-Tests werden rot) und prüft für diese Zellen nicht, dass der Wert Upstream oder Client erreicht hat. Beides folgt dem Wortlaut; heute kommen alle 591 Werte an. | `SPEC-041` Nr. 11 b | `harness/vertraege/SPEC-041-test-security.md` · „*geschwärzt* und *verworfen* (der Wert steht in keinem Artefakt)" | nein | Zwei Soll mit einem Nachweis |
| F-7 | INFO | Die Zeile von `make test-security` ist auf Stichworte gekürzt (Grenze von 200 Zeichen je Zelle): „in keinem Artefakt", „nur" vor Loopback oder TLS und der Zeiger auf Nr. 1 fehlen. | Maintainability | `harness/README.md` · „Canary (94 Stellen), Matrix (591: 99 geschwärzt" | nein | Gate-Zeile ohne Aussage |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/hexagon/model` | geprüft, ohne Befund: Reihenfolge leer, `$batch`, Pfadregel; `@`-Ausnahme samt Rücksetzen; die Lesart „ungültige Kodierung" (`%` ohne zwei Hex-Ziffern wie `SPEC-118` Nr. 11 d; `%FF` wird dekodiert) widerspricht dem Vertrag nicht, ungültiges `%` erreicht den Dienst nicht |
| `src/hexagon/services/record`, `services/replay` | geprüft, bis auf F-1 ohne Befund: derselbe OData-Pfad in beiden Richtungen und im Replay |
| Überschwärzung, Import und Replay | geprüft, ohne Befund: der Import liest allein `/<Set>` und `/<Set>(…)`, das erste Segment zählt nie; ein Fehler-Body und eine Hülle der Version 2 werden gelesen; die Folgen für Navigationen und Zahlen stehen in Plan und Handbuch |
| `tests/integration`, `tests/e2e` | geprüft, bis auf F-5 und F-6 ohne Befund: Zählung je Zeile als Literal, Klartext-Zellen mit Anwesenheit, Abgleich der Namensmengen mit den wirksamen Listen |
| `tools/harness`, `harness/` | geprüft, bis auf F-7 ohne Befund: `TestSicherheitMatrix` steht in der Namensliste des Treibers; fehlt er oder wird er übersprungen, ist das Ziel rot |
| `spec/spezifikation.md`, `harness/vertraege` | geprüft, bis auf F-3 ohne Befund: Zählungen 99, 41, 451 gleich dem Test; `*Stand:*`-Sätze zu Nr. 3, 12 und `Pfad` stimmen; kein Widerspruch zum Lastenheft |
| `docs/user/benutzerhandbuch.md` | geprüft, ohne Befund: Absätze *Eigenschaft im Pfad*, `$batch` als JSON, vorhandene Datenverzeichnisse, Tabelle *Was unterstützt ist*; die Session `incomplete` ist im Rundlauf beschrieben |
| `docs/plan/planning/in-progress` | geprüft, bis auf F-2 und F-3 ohne Befund |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 1 |
| LOW | 2 |
| INFO | 4 |

**Finding-Klassen dieses Laufs:** Allaussage über Status ohne Fall je Aufrufstelle · Akzeptiertes Negativ ohne Folge · Vertragsänderung nicht im Plan · Pfadform außerhalb der Segmentregel · Kontrolle durch Aufbau erfüllt · Zwei Soll mit einem Nachweis · Gate-Zeile ohne Aussage

## Verdikt

**Merge-blockierend:** ja, allein wegen F-1. Es fehlt ein Fänger, kein Verhalten; F-2 und F-3 sind Nachzüge im Plan.

**Übergabe:** F-1 bis F-3 an den Implementer, F-4 und F-5 an den Architect (die Adresse nach `AGENTS.md` §3.13 steht aus), F-6 und F-7 ohne erwartete Aktion. Der Report ersetzt keine Verifikation.
