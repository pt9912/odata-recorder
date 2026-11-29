# Welle welle-betrieb — Telemetrie, Audit-Log, Listener-TLS, Container-Image und Lasttest — Closure-Notiz

> **Zitier-Form** *(bleibt stehen — Norm, kein Ausfüll-Hinweis).* Dieses
> Artefakt friert ein; was es zitiert, bewegt sich weiter. Deshalb: **Kennung,
> nicht Adresse** — `slice-<Kennung>` statt seines Lifecycle-Pfads, `make <target>`
> statt eines Links auf die Sensor-Datei, eine Baseline-Stelle als
> `v<X.Y.Z>` · `regelwerk/<datei>.md` §<Abschnitt> statt als Link
> (Baseline-Regelwerk `grundlagen-harness-dateien.md` §harness/README.md als
> Einstiegspunkt). Adoptierter Tag: `v6.18.1`.

**Welle:** welle-betrieb
**Abschluss:** 2026-11-29
**Verantwortlich:** pt9912

## Was wurde geliefert?

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Schritt 3 — *was gelernt wurde*: geliefert · was
funktionierte · was anders lief. Mit ID-Bezug, wo es einen gibt.

22 Slices der Welle, alle in `done/`: `slice-telemetry-port`, `slice-telemetry-log`, `slice-telemetry-handler`, `slice-telemetry-spans`, `slice-telemetry-einbau-gateway`, `slice-telemetry-einbau-replay`, `slice-telemetry-einbau-record`, `slice-telemetry-einbau-hybrid-port`, `slice-telemetry-einbau-hybrid`, `slice-telemetry-einbau-mock`, `slice-telemetry-einbau-mock-mutation`, `slice-audit-log`, `slice-audit-dienste`, `slice-audit-verdrahtung`, `slice-listener-tls`, `slice-listener-tls-verdrahtung`, `slice-container-image`, `slice-lasttest-fixtures`, `slice-lasttest-auswertung`, `slice-lasttest`, `slice-replay-speicher-und-suche`, `slice-betrieb-spans-nachweis`. Die Welle trägt den Meilenstein M5.

- **Telemetrie** (`LH-QA-05`, `LH-QA-04`, `LH-FA-01`; `SPEC-026` bis `SPEC-030`): strukturierte Logs, Metriken, die fünf Spans der Spezifikation und die des Hybrid-Fallbacks, Zähler je Fehlercode; keine Zugangswerte und Bodies als Attribut. Der Abruf der Metriken und ein Export der Spans an einen Collector sind nicht Teil der Welle.
- **Audit-Log** (`LH-RB-04`, `LH-FA-13`): Port `AuditLog`, Datei `audit.jsonl`, Einträge für Löschungen (Session, Aufbewahrung, Workspace) und fehlgeschlagene Importe ohne Geheimnisse.
- **TLS am OData-Listener** (`LH-RB-02`): `LISTEN_TLS_CERT` und `LISTEN_TLS_KEY` samt Handbuch.
- **Container-Image** (`LH-QA-06`, `LH-RB-03`): Laufzeit-Image mit Datenverzeichnis, Neustarttest über Recordings, Workspaces und Snapshots und byte-gleiches Programm aus zwei Übersetzungen als Gate `make test-image`; Handbuch-Kapitel *Container-Image*.
- **Lasttest** (`LH-QA-01`): `make lasttest` mit Messpunkt am Gesamtspan für Replay und Mock (kein Gate); die Replay-Suche läuft über den Match-Key.
- **M5 erreicht:** der Lasttest nach `LH-QA-01.a` läuft reproduzierbar und weist p95 aus dem Gesamtspan für Replay und Mock aus (Zahlen unter *Verifikation*).

**Benannte Grenzen** (Einzelheiten in den Plänen der Slices): das Handbuch beschreibt nicht, welche Vorgänge `audit.jsonl` festhält (User, 2026-11-28); das Kapitel zu den Logzeilen des Prozesses liefert `slice-handbuch-telemetrie`; eine Senke, die nie zurückkehrt, kann Schreiber anhalten (L16 in `slice-telemetry-log`, vom User am 2026-11-21 akzeptiert); der Lasttest ist je Aufruf eine Messung auf einer Maschine; der Neustarttest hängt kein Volume ein (`SPEC-323`).

## Was hat funktioniert?

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Schritt 3.

- **Schnitt vor dem Code** nach der Größenformel (`SPEC-128` Nr. 1): aus den geplanten Einheiten Telemetrie-Port, Gateway-Einbau, Mock-Einbau, Hybrid-Einbau, Audit-Log, Listener-TLS und Lasttest wurden Teile, die nacheinander liefen und je einzeln lieferbar waren (Drift-Log der Roadmap).
- **Der Nachweis über alle Modi als eigener Test:** das Closure-Kriterium „ein Test durchläuft Record, Replay und Mock“ trug kein Slice als einen Test; `slice-betrieb-spans-nachweis` lieferte `TestBetriebSpansUndZaehler`.
- **Der Lasttest in der Abnahmegröße** fand einen Ausfall, den das kleine Profil nicht zeigte (siehe unten).

## Was ging anders als geplant?

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Schritt 3 — jede Zeile möglichst mit der Konsequenz,
die daraus schon gezogen wurde (Folge-Slice, Spec-Version).

- **Replay fiel in der Abnahmegröße aus:** der Dienst las je Anfrage die ganze Session, das Programm endete an der Speichergrenze, und für `replay` gab es kein p95 ([CO-001](../../carveouts/done/CO-001-lasttest-replay-ohne-p95.md)). *Konsequenz:* `slice-replay-speicher-und-suche`, Carveout aufgelöst.
- **Start vor dem Welle-Trigger:** mehrere Slices liefen als Ausnahme je Slice, bevor `welle-mock` geschlossen war; der Trigger der Welle blieb formal.
- **Die CI kam während der Welle.** Für die Messmethode von `LH-QA-06` ersetzte zuerst ein Lauf über `make` den CI-Test, solange es keine CI gab (Lastenheft 0.9.0); mit `slice-ci-github-actions` ist der Satz gestrichen (Lastenheft 0.11.0).
- **Die Paketlaufzeit unter dem Detektor** näherte sich der Zeitgrenze (`src/bootstrap`). *Konsequenz:* `slice-race-laufzeit` (ohne Welle). Die dem User genannte Schätzung für den Runner (rund 530 s) traf nicht zu: gelesen sind höchstens 224,8 s je Paket (ein Lauf).
- **`make gegenproben` erzeugte die Last selbst:** der Lauf am 2026-11-28 wurde wegen Speichermangels ohne Fallergebnis abgebrochen. *Konsequenz:* `slice-gegenproben-eichung` (höchstens zwei speicherschwere Fälle zugleich). Das Soll von 120 s hält weiter nicht (175 s im letzten Lauf); es ist kein Kriterium der Welle.
- **Die Regel zur Form eines Report-Verweises hielt nicht:** 84 Evidence-Dateien nannten Reports mit Pfad und Endung, `archive-welle` sperrte mit `[haenger]` (`BEO-REPO/verweis-auf-review-report-sperrt-die-archivierung`).
- **Flackernde Tests unter Last** verlangten eigene Slices (`slice-test-flackern`, `slice-test-fake-uhr`, `slice-lasttest-leser-zeitgrenze`, alle ohne Welle).

## Messpunkte der Größenmarke

Regeln dieser Sektion: `SPEC-128` Nr. 9 — Auslastung gleich Messung am Ende geteilt durch die Marke; über 1,00 oder unter 0,45 meldet der Planner dem Architect. *S* die Schätzung nach `SPEC-128` Nr. 1, *E* die Messung am Ende nach `git diff --numstat`, aus den Plänen der Slices (bei der Closure abgelesen, nicht neu gemessen).

| Slice | *S* | Marke | *E* | *E* ÷ *S* | *E* ÷ Marke |
|---|---|---|---|---|---|
| `slice-telemetry-port` | 2150 | 3000 | 3093 | 1,44 | 1,03 |
| `slice-telemetry-log` | 2085 | 2900 | 1600 | 0,77 | 0,55 |
| `slice-telemetry-handler` | 1415 | 2000 | 1705 | 1,20 | 0,85 |
| `slice-telemetry-spans` | 2230 | 3100 | 2203 | 0,99 | 0,71 |
| `slice-telemetry-einbau-gateway` | 1875 | 2600 | 2696 | 1,44 | 1,04 |
| `slice-telemetry-einbau-replay` | 1290 | 1800 | 1852 | 1,44 | 1,03 |
| `slice-telemetry-einbau-record` | 1440 | 2000 | 1778 | 1,23 | 0,89 |
| `slice-telemetry-einbau-hybrid-port` | 790 | 1100 | 1080 | 1,37 | 0,98 |
| `slice-telemetry-einbau-hybrid` | 1705 | 2400 | 1933 | 1,13 | 0,81 |
| `slice-telemetry-einbau-mock` | 2035 | 2800 | 2013 | 0,99 | 0,72 |
| `slice-telemetry-einbau-mock-mutation` | 835 | 1200 | 1531 | 1,83 | 1,28 |
| `slice-audit-log` | 2185 | 3000 | 1895 | 0,87 | 0,63 |
| `slice-audit-dienste` | 2195 | 3000 | 2184 | 1,00 | 0,73 |
| `slice-audit-verdrahtung` | 1360 | 1900 | 1288 | 0,95 | 0,68 |
| `slice-listener-tls` | 1465 | 2000 | 1511 | 1,03 | 0,76 |
| `slice-listener-tls-verdrahtung` | 2045 | 2800 | 2079 | 1,02 | 0,74 |
| `slice-container-image` | 2020 | 2800 | 2026 | 1,00 | 0,72 |
| `slice-lasttest-fixtures` | 2000 | 2700 | 3277 | 1,64 | 1,21 |
| `slice-lasttest-auswertung` | 1990 | 2700 | 2340 | 1,18 | 0,87 |
| `slice-lasttest` | 2153 | 3000 | 4316 | 2,00 | 1,44 |
| `slice-replay-speicher-und-suche` | 1990 | 2700 | 1075 | 0,54 | 0,40 |
| `slice-betrieb-spans-nachweis` | 880 | 1200 | 842 | 0,96 | 0,70 |

Lesart: sechs Slices über 1,00, einer unter 0,45. Alle sieben stehen in den Neurechnungen von `SPEC-128` Nr. 9; deren Ergebnis ist jeweils, dass Nr. 2 bleibt. Keine neue Meldung aus dieser Closure.

## Steering-Loop-Einträge

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Schritt 3 (hier stehen **nur** Beobachtungen, die im
Register 3× erreicht haben; jeder Eintrag nennt seine `BEO-<KUERZEL>/<slug>`) ·
`grundlagen-traceability.md` §Herkunfts-Anker für Steering-Loop-Regeln.

Lese-Schritt: 49 Beobachtungen haben 3× erreicht (gezählt: Verzeichnisse mit mindestens drei Dateien in `evidence/`; 115 Verzeichnisse mit 913 Belegen am Tag der Closure, bei der Closure von welle-hybrid waren es 80 mit 504 und 34 über der Schwelle). Nach diesem Lese-Schritt tragen 41 den Ausgang `verkörpert`, 6 `geplant` und 2 `gestrichen`; keine steht ohne Ausgang. Die Regeln unten stehen in Rollen- und Command-Dateien; **kein Gate behauptet eine davon**, und eine Rollendatei liest allein ihre Rolle. Eine Grenze eines Gates ist nicht angehoben oder gesenkt.

Verkörpert mit Zustimmung des Users vom 2026-11-28 (Commit `03430518`):

- **Regel** ergänzt: ein grünes `make gates` belegt Tests nur für frisch gelaufene Stufen; der Report nennt die Stufen aus dem Cache.
  — liegt in `.claude/agents/verifier.md`.
  Auslöser: `BEO-REPO/gate-lauf-stufen-aus-dem-schicht-cache` (23×).
- **Command** ergänzt: dieselbe Regel in Schritt 1 der Wellen-Closure.
  — liegt in `.claude/commands/close-welle.md`.
  Auslöser: `BEO-REPO/gate-lauf-stufen-aus-dem-schicht-cache` (23×).
- **Command** ergänzt: der Plan sucht vor dem Block der Größenmarke die Leser einer geänderten Ausgabe.
  — liegt in `.claude/commands/plan-welle.md`.
  Auslöser: `BEO-REPO/ausgabeformat-wechsel-zieht-tests-ausserhalb-des-blocks-mit` (5×).
- **Command** ergänzt: eine Sendung nennt jede Pflicht, die der Vertrag dem Aufrufer auferlegt.
  — liegt in `.claude/commands/plan-welle.md`.
  Auslöser: `BEO-REPO/sendung-nennt-nicht-alle-pflichten-des-vertrags` (4×).
- **Regel** ergänzt: je Teil einer Zusage eine Fixture und eine Mutation.
  — liegt in `.claude/agents/implementer.md`.
  Auslöser: `BEO-REPO/teil-zusage-ohne-isolierende-mutation` (3×).

Vom User am 2026-11-29 angenommen und, nach seiner Entscheidung zum Ablageort (Rollendateien, weil `AGENTS.md` an der Größengrenze steht), verkörpert (Commit `24e892fb`):

- **Regel** ergänzt: eine Testanpassung schwächt keinen Fänger; was vorher rot war, bleibt rot, sonst steht ein Negativ im Plan.
  — liegt in `.claude/agents/implementer.md`.
  Auslöser: `BEO-REPO/anpassung-eines-bestehenden-tests-lockert-seinen-faenger` (5×: `slice-telemetry-einbau-record`, `slice-lasttest-leser-zeitgrenze`, `slice-test-flackern`, `slice-test-fake-uhr`, `slice-race-laufzeit`).
- **Regel** ergänzt: Schreiber und Leser prüft zudem ein Rundlauf über die Klasse ihrer Werte.
  — liegt in `.claude/agents/implementer.md`.
  Auslöser: `BEO-REPO/schreiber-und-leser-nicht-als-paar-geprueft` (3×: `slice-v2-payload-schreiben`, `slice-v4-schreiber-marker-text`, `slice-batch-validator`).
- **Regel** ergänzt: ein Risiko aus §6 trägt bei der Closure genau einen der drei Werte *eingetreten*, *entfallen* oder *weiter offen*.
  — liegt in `.claude/agents/planner.md`.
  Auslöser: `BEO-REPO/risiko-ausgang-ausserhalb-der-drei-werte` (3×: `slice-abnahme-belege`, `slice-ci-github-actions`, `slice-gegenproben-eichung`).

Zurückgebaut: der Absatz *Pflichtlauf neben der Gate-Kette* in `.claude/commands/close-welle.md` ist gestrichen, weil die drei Läufe an `GATE_CHECKS` hängen (User, 2026-11-28; Retirement-Check bei `BEO-REPO/pflichtlauf-neben-der-gate-kette-ohne-traeger`). Keine weitere Regel ist entfernt oder gelockert.

Übrige Ausgänge dieses Lese-Schritts, ohne neue Regel:

| Beobachtung | Belege | Ausgang |
|---|---|---|
| `nullprobe-grenze-unter-der-paketlaufzeit` | 17 | geplant: `slice-mutationslauf-modulwurzel` |
| `test-fremden-pakets-flackert-unter-last` | 5 | geplant: `slice-test-flackern` und `slice-test-fake-uhr`, geliefert |
| `paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze` | 6 | geplant: `slice-race-laufzeit`, geliefert |
| `allaussage-an-jeder-stelle-mit-faenger-an-erster-und-zweiter-stelle` | 5 | verkörpert: `AGENTS.md` §3.15 |
| `sperrfenster-zwischen-sammlungen-ohne-faenger` | 3 | verkörpert: `AGENTS.md` §3.10 |
| `zusage-ueber-verzweigungen-reicher-als-die-funktionsliste` | 3 | verkörpert: Reviewer-Skill (`AGENTS.md` §3.11) |
| `sqlite-transaktionsvertrag-rot-unter-last` | 7 | gestrichen: Ursache behoben, Rückfall gefangen |
| `token-datei-wettlauf-fehlt-gegen-symlink-ohne-ziel` | 5 | gestrichen: Ursache behoben, Rückfall gefangen |
| `verweis-auf-review-report-sperrt-die-archivierung` | 4 | verkörpert seit welle-hybrid; hat in dieser Welle nicht gehalten, die Regel bleibt. Ein Sensor liegt beim User (Offene Entscheidungen Nr. 9) |

Die übrigen Beobachtungen über der Schwelle tragen ihren Ausgang unverändert in der `state.md` je Verzeichnis.

## Beobachtungs-Register (Zeiger)

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Das Beobachtungs-Register — der Zähler wird **nicht** hier gepflegt; diese
Sektion ist ein Zeiger und trägt keine Daten.

Der Zähler steht in [`../observations/`](../observations/).
Was in dieser Welle **3×** erreicht hat, steht oben unter
*Steering-Loop-Einträge*.

## Folge-Slices

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Schritt 3 — **derivativ**: Diese Liste zeigt nur,
das Original ist die Slice-Datei. Jeder genannte Folge-Slice muss als Datei im
Planning-Lifecycle existieren; genannt ohne angelegt ist dieselbe Klasse wie
ein halluziniertes Gate.

- `slice-handbuch-telemetrie` (`open/`, `welle-benutzerhandbuch`): das Kapitel zu den Logzeilen des Prozesses.
- `slice-mutationslauf-modulwurzel` (`open/`): Träger der Zeitgrenze der Nullprobe.
- `slice-groessenmarke-blockpfad` (`open/`, `welle-sensoren`): Träger von `BEO-REPO/bedingter-blockpfad-zaehlt-fremde-zeilen`.
- `slice-coverage-gate` (`open/`, `welle-sensoren`): Träger von `BEO-REPO/gegenprobe-haengt-an-der-laufzeit-des-produkts`.
- **Bestand in `open/`**, der die Closure von welle-hybrid unverändert überstanden hat, bestätigt: `slice-coverage-gate` (Träger eines Register-Ausgangs), `slice-dev-container-dokument` und `slice-dev-container-einlieferung` (die Werkzeug-Welle bleibt, User), `slice-handbuch-etag-zeile` (die Zeile weicht weiter ab); `slice-mutationslauf-modulwurzel` trägt seither zusätzlich die Zeitgrenze. Keiner konsolidiert, keiner entfallen.
- Kein Slice, ein Auftrag an den Architect: die Prüfung der Setzungen des Lasttests (`SPEC-216` Nr. 16 g, `BEO-REPO/setzungen-des-lasttests-ungemessen`); ihr Trigger ist erreicht, sie ist kein Kriterium der Welle.
- `welle-admin-api`: ihr Start-Trigger (`welle-betrieb` in `done/`, M5) ist mit dieser Closure eingetreten; ihre eigene Closure steht aus.

## Verifikation

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Schritt 1 — keine Behauptung ohne nachprüfbaren
Anker (Hash, Lauf, Zahl).

Stand: `main` auf `24e892fb`. Gegen den Commit `02253f39` des CI-Laufs unten unterscheidet er sich in zwei Rollendateien unter `.claude/agents/`; `src/` und `tests/` sind gegen `0b78c3fe` (Lasttest) unverändert. Der Planner hat in dieser Closure weder `make gates` noch `make gegenproben` noch einen Test gefahren.

- **Alle Slices der Welle in `done/`:** 22 von 22 der Slice-Liste.
- **`make gates`:** grün im CI-Lauf [46282886195](https://github.com/pt9912/odata-recorder/actions/runs/46282886195) (Push, `02253f39`, `success`, von GitHub gestellter Runner `ubuntu-24.04`, Abbild `20261122.23.1`, Workflow ohne Cache nach `SPEC-217`). Aus dem Log gelesen: `a-check` 0 Befunde, `docs-check` 1576 Dateien ohne Befund, `pruefung test` ok (269,2 s) und `pruefung race` ok (565,2 s), beide im Lauf ausgeführt, `migration-check` ok, `zeichen` ok, `katalog` ok, `pruefung handbuch` ok, `test-contract`, `test-security` und `test-image` grün, `test-determinism` 100 Läufe mit 0 Abweichungen, `groessenmarke` ohne Slice in Arbeit. Ein Lauf am Stand der Commits dieser Closure ist nicht Teil dieser Notiz; ihn fährt der Integrationsschritt.
- **`make gegenproben`:** grün für den Stand `f2dc1316` (236 Fälle, 0 rot, Stempel `fde0b179`). Die Prüfsumme der Eingaben am Stand `24e892fb` gleicht dem Stempel (`b011d684…`); kein neuer Lauf.
- **Spans und Zähler:** `TestBetriebSpansUndZaehler` (`src/bootstrap/telemetrie_betrieb_test.go`).
- **Audit-Einträge ohne Geheimnisse** (`LH-RB-04.a`): `TestAuditEintraegeJeFall` und `TestAuditCanary` (`src/bootstrap/audit_betrieb_test.go`).
- **HTTPS am OData-Listener:** `TestHTTPSEndeZuEnde`, `TestHTTPSClientFehler`, `TestKonfigListenTLSVerstoesse`, `TestBuildTLSNurEinPfad`. Die Namen sind am Stand nachgesehen; gelaufen sind die Tests im `make gates` der CI.
- **Neustarttest in der Gate-Kette** (`SPEC-323`): `make test-image` im CI-Lauf oben (Image geprüft, zwei Bauten mit byte-gleichem Binary, Phasen *aufnehmen* und *pruefen* grün). Ob die Closure einen CI-Lauf verlangt, hat der User nicht beantwortet; das Kriterium blieb im Wortlaut, und ein Lauf über `make` in der CI mit Commit und Ausgabe liegt vor.
- **Handbuch:** TLS-Schlüssel, Kapitel *Container-Image* und Fehlercodes stehen im Benutzerhandbuch; `katalog` und `pruefung handbuch` sind im Lauf oben grün.
- **Lasttest** (`LH-QA-01.a`, 2 vCPU und 4 GiB), zwei Aufrufe `abnahme`, Messender jeweils der Verifier, Host mit 20 Kernen, Ziel p95 höchstens 100 ms:

| Stand | Betriebsart | p95 des Gesamtspans, Läufe 1 und 2 | Urteilswert | Fehler | Last vor und nach dem Lauf |
|---|---|---|---|---|---|
| `9c3f5f10`, 2026-11-27 | `replay` | 10,613 ms und 10,399 ms | 10,613 ms | 0 und 0 von je 13200 | 3,39 und 3,89 |
| `9c3f5f10`, 2026-11-27 | `mock` | 31,509 ms und 32,648 ms | 32,648 ms | 0 und 0 von je 13200 | 3,39 und 3,89 |
| `0b78c3fe`, 2026-11-29 | `replay` | 10,413 ms und 10,451 ms | 10,451 ms | 0 und 0 von je 13200 | 1,96 und 2,20 |
| `0b78c3fe`, 2026-11-29 | `mock` | 32,407 ms und 32,024 ms | 32,407 ms | 0 und 0 von je 13200 | 1,96 und 2,20 |

  Bericht der zweiten Messung: `2026-11-29-lasttest-abnahme-verifikation` (`abnahme=ja grund=ok`). Ändert sich Produktcode, sind die Zahlen älter; aus dem Abstand der beiden Messungen folgt keine Aussage über eine Änderung der Laufzeit.
- **Trigger-Audit, Carveouts:** 0 offen; der einzige ([CO-001](../../carveouts/done/CO-001-lasttest-replay-ohne-p95.md)) ist aufgelöst. Kein Gate ist rot.
- **Trigger-Audit, bootstrap-aware Gates:** kein Gate trägt eine Reifestufe; 0 offen.
- **Trigger-Audit, Hard Rules:** keine trägt einen Auflösungs-Trigger; 0 offen.
- **Trigger-Audit, Entscheidungen** (Re-Evaluierungs-Trigger je ADR; Stand der Prüfung 2026-11-28, für diese Closure um die Änderungen seither ergänzt):
  - [ADR-0001](../../adr/0001-implementierungssprache-go.md), [ADR-0002](../../adr/0002-architektur-gate-a-check.md), [ADR-0003](../../adr/0003-lint-profil-golangci.md), [ADR-0004](../../adr/0004-vertraege-der-harness-werkzeuge-im-ordner-harness.md): nicht eingetreten; ob ein Schwesterprojekt Sprache oder Profil wechselte, ist von hier nicht geprüft.
  - [ADR-0005](../../adr/0005-gegenproben-ausserhalb-der-gate-kette.md): der Trigger ist früher eingetreten und mit [ADR-0013](../../adr/0013-zeitbudget-der-gegenproben-als-soll-mit-messvorschrift.md) beantwortet; die Gegenproben bleiben außerhalb von `make gates` (User, 2026-11-28).
  - [ADR-0006](../../adr/0006-sqlite-bibliothek-ohne-native-abhaengigkeit.md): nicht eingetreten; der Ausfall im Lasttest lag im Dienst, nicht in der Bibliothek.
  - [ADR-0007](../../adr/0007-race-detektor-im-gate.md): nicht eingetreten; auf dem Runner jedes Paket unter 450 s von 600 s ([Lauf 46276969411](https://github.com/pt9912/odata-recorder/actions/runs/46276969411), ein Lauf).
  - [ADR-0008](../../adr/0008-blob-bereinigung-im-betrieb-waechter-und-zurueckstellen.md), [ADR-0010](../../adr/0010-groesse-der-guide-dateien-als-gate.md), [ADR-0011](../../adr/0011-versionierter-adapter-fuer-odata-v2.md), [ADR-0012](../../adr/0012-pruefpakete-unter-tests-als-eigene-schicht-des-architektur-gates.md): nicht eingetreten.
  - [ADR-0009](../../adr/0009-groessenmarke-als-gate-mit-messung-durch-den-host.md): `Accepted` (User, 2026-11-28); nicht eingetreten.
  - [ADR-0013](../../adr/0013-zeitbudget-der-gegenproben-als-soll-mit-messvorschrift.md): nicht eingetreten; zwei gültige Läufe liegen über 120 s (215 s und 175 s), drei sind nötig (`BEO-REPO/soll-der-gegenproben-nicht-gehalten`).
  - [ADR-0030](../../adr/0030-eingecheckte-gate-staempel-mit-voller-gegenprobe.md): `Proposed`, nicht in Kraft. [ADR-0031](../../adr/0031-arbeitscontainer-mit-eigenem-daemon-privilegiert-unter-festen-limits.md), [ADR-0032](../../adr/0032-schluesselverwaltung-des-arbeitscontainers.md): der Container ist nicht gebaut, nichts zu bewerten.

- **Archivierung:** `make archive-welle WELLE=welle-betrieb KENNUNG=LH-QA-06`, als Werkzeug, kein Handlauf; die Vorschau davor meldete keine Sperre. Zwei Commits: der reine Move (`52bdfa0b`) und der Inhalt (`6fc4427d`: `archiv.zip` mit 105 Dateien, 34 Stubs, 71 Review-Reports entfernt, Verweis-Nachzug). Eingesammelt sind 33 Slices und der Welle-Plan: die 22 der Slice-Liste, `slice-abnahme-belege`, `slice-absturztest` und `slice-race-laufzeit` (ihr Feld *Welle* nennt die Welle in der Begründung, warum sie ohne Welle laufen, und das Werkzeug zählt sie als Mitglied) und acht wellenlose seit der letzten Closure. Flach liegen bleiben nach der Grenze des Werkzeugs `slice-gate-integration-determinism` und `slice-gates-ohne-worktrees`. `make docs-check` danach ohne Befund (1507 Dateien).
- **Drei Paarungen** (nach der Archivierung): *Anker*: die fünf Zielorte der Einträge mit `liegt in` existieren und tragen `seit welle-betrieb` (in der Rollendatei des Implementers trägt eine Zeile die drei Regeln mit einem Anker). *Folge-Slice*: jede in dieser Notiz genannte Slice-Kennung liegt als Datei im Lifecycle (39 von 39). *Register*: jede genannte Kennung `BEO-REPO/…` existiert als Verzeichnis, und alle 115 Verzeichnisse tragen ein nicht leeres `evidence/`.

## Offen nach der Closure

- **User:** der Ersatzsatz zu `make schema-check` bei `SPEC-004` (Offene Entscheidungen Nr. 8); ein Sensor für die Form des Report-Verweises (Nr. 9); ob die Closure für den Neustarttest einen CI-Lauf verlangte (Nr. 10).
- **Fachlicher Owner:** der Status `Accepted` des Lastenhefts (Bedingung von M7, Roadmap).
- **Architect:** die Setzungen des Lasttests (siehe *Folge-Slices*).
