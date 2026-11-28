# Verifikation slice-ci-github-actions (CI mit GitHub Actions und `make workflow-check`) — 2026-11-28

**Rolle:** Verifier (genau ein Lauf). **Stand:** Zweig `slice-ci-github-actions`, HEAD `4fb1e18f` (nicht gepusht; `origin` bei `19458376`).
**Eingang:** Plan `slice-ci-github-actions` (DoD, §3, §6), [Review](2026-11-28-slice-ci-github-actions-review.md), Entscheidung des Architect `7f951752`, Fix-Runde `19458376`, Plan-Nachtrag `4fb1e18f`.
**Bezug:** `LH-QA-06`, `LH-RB-03`; `SPEC-217`, `SPEC-211`, `SPEC-323`; [ADR-0001](../plan/adr/0001-implementierungssprache-go.md), [ADR-0005](../plan/adr/0005-gegenproben-ausserhalb-der-gate-kette.md), [ADR-0007](../plan/adr/0007-race-detektor-im-gate.md), [ADR-0030](../plan/adr/0030-eingecheckte-gate-staempel-mit-voller-gegenprobe.md) (`Proposed`).
**Messender:** der Verifier. GitHub allein lesend (`gh run list`, `gh run view` mit `--log`, `gh api -X GET`, `git ls-remote`).

## Urteil

**Bestätigt mit Auflagen.** Die Liefer-Punkte DoD 1 bis 3 sind belegt, `make gates` ist am Quellstand grün. Offen sind die Closure-Pflichten. Kein HIGH, kein MEDIUM, drei LOW, drei INFO.

## Auflagen

1. **Architect, vor `done/`:** V-1 — die Zusage „rot bei ungültigem YAML“ begrenzen oder die doppelten Schlüssel als weiteren grünen Weg in `SPEC-217` Nr. 11 h führen.
2. **Implementer oder Planner, vor `done/`:** V-2 und V-3 in §3 des Plans berichtigen.
3. **Planner, Closure:** DoD-Häkchen, §7 (die grünen und die roten Läufe mit Commit und Adresse, §5), Beobachtungs-Register (der Slice trägt noch keinen Beleg), Paarungen; im Integrationsschritt der Satz in `welle-dev-container` §6 (V-6).
4. **Integrationsschritt (Übergangsregeln Nr. 5, Plan §5):** `main` ist seit dem letzten Stand des Zweigs weitergelaufen (`03430518`, allein `.claude/`). Der Zweig nimmt `main` auf und fährt `make gates` neu; nach dem Push auf Anweisung des Users wird der Lauf zum Spitzencommit auf `main` gelesen. Bis dahin liegt der Workflow nicht in `main`, und der CI-Beleg gilt am Stand `19458376` des Zweigs.

## DoD-Konformität

| DoD | Ergebnis | Beleg (selbst nachgesehen) |
|---|---|---|
| 1 Lauf | erfüllt; `pull_request` benanntes Negativ (Nr. 9 d) | Lauf [46170747049](https://github.com/pt9912/odata-recorder/actions/runs/46170747049): `push`, `19458376`, `run_attempt` 1, grün, Job 20 min 13 s, `make gates` rund 19 min 58 s. [46163874945](https://github.com/pt9912/odata-recorder/actions/runs/46163874945): `62fa14b3`, grün, 31 min 47 s. Beide: `ubuntu-24.04` `20261122.23.1`, Docker 28.0.4, 4 Kerne, 15 GiB, `is-shallow-repository: false`; alle 20 Ziele aus `GATE_CHECKS` im Log (`lint-profil` ohne Echo, am Bezug seines Images); `test-image` mit *zwei Bauten, Binary byte-gleich* und beiden Phasen; `pruefung race: ok` (593,9 s und 954,0 s). Keine Toolchain-Installation (Workflow gelesen: vier Schritte). |
| 2 Rot sichtbar | erfüllt, mit V-2 und V-3 an der Tabelle | [46167050256](https://github.com/pt9912/odata-recorder/actions/runs/46167050256) rot im Schritt `make gates`, `README.md:67`, 1 Befund, `docs-check` Error 1, die zwei Gates davor grün; [46167432658](https://github.com/pt9912/odata-recorder/actions/runs/46167432658) grün trotz desselben Fehlers mit `continue-on-error`; [46167722016](https://github.com/pt9912/odata-recorder/actions/runs/46167722016) rot im Schritt *Umgebung* (`fetch-depth: 1`, `true`), `make gates` übersprungen. Die drei Diffs des Wegwerfzweigs gelesen; `89c53716`, `ca2429c3`, `6dfed522` sind keine Vorfahren von `main` und von `origin/main`; auf `origin` liegen allein `main` und der Slice-Zweig. |
| 3 Pins und Rechte | erfüllt | `actions/checkout` auf `3d3c42e5aac5ba805825da76410c181273ba90b1`, gleich `refs/tags/v7.0.1` (`git ls-remote`); `runs-on: ubuntu-24.04`; Log: `Contents: read`, `Metadata: read`; `persist-credentials: false`, die Datei mit dem Token liegt unter `_temp` und ist vor *Umgebung* entfernt; kein `secrets`, kein `pull_request_target`. |
| `make gates` grün | erfüllt | siehe *Gate-Lauf und Cache* |
| Review | erfüllt | Report liegt vor |
| Doku-Update | erfüllt für die Stellen des liefernden Commits | `harness/README.md`, `SPEC-211` Nr. 5 e, `SPEC-323`, Index; `SPEC-004` bleibt nach `SPEC-217` Nr. 13; die Pflicht, den Lauf auf `main` zu lesen, steht in Nr. 5 der Übergangsregeln. Rest: V-6 |
| Closure-Notiz, Register, Paarungen | offen | Closure |
| Risiken mit Ausgang | jede Zeile in §6 trägt einen Ausgang | mehrere *offen* mit Adresse |

## Gate-Lauf und Cache

- **Runner, 46170747049:** der Daemon ist leer, nichts kommt aus einem früheren Lauf. `CACHED` steht an Testschritten allein für Schichten, die derselbe Lauf kurz davor gebaut hat (der Test des Moduls `pruefung` in den Stufen `test`, `race`, `handbuch`, frisch gelaufen in `build`). Frisch gelaufen sind `pruefung test`, `pruefung race`, die Tests der Module in `groessenmarke`, `katalog-bin`, `zeichen`, dazu `test-image`, `test-contract`, `test-determinism` (100 Läufe, 0 abweichend), `test-integration` (11 Stufen) und `test-security`.
- **Lokal:** der Gate-Lauf der Fix-Runde nahm `build`, `test` und `race` aus dem Cache (Plan §3) und belegt diese Stufen nicht. Der Stempel unter `.harness/state/` (19:02:19) passt zum Inhalt von `4fb1e18f` (Hash selbst gerechnet); die Ausgabe dieses Laufs hat der Verifier nicht gesehen.
- **Kein Nachlauf nötig:** `19458376..4fb1e18f` ändert allein den Plan. Gegen `main` bei `6dec9f0a` ändert der Zweig weder `src/`, `tests/`, `tools/`, `spec/`, `Dockerfile` noch `Makefile`. Der Lauf auf dem Runner ohne früheren Cache hat damit dieselben Eingaben wie HEAD für jede Stufe, die Code liest. Die Gates, die den Plan lesen, deckt der Stempel; `make docs-check` ist mit diesem Report neu gefahren.
- Der Verifier hat `make gates` nicht selbst gefahren (Grenze ein Container; eine andere Linie hielt die Sperre). Selbst gefahren: `make workflow-check` am Baum (Exit 0, 0 Befunde) und `make docs-check`, beide mit `--memory=4g --cpus=4`.

## Plan-Tabelle gegen den Vertrag, Plan gegen Code

- Zeile 4: die Rezepte aus `make -n -k gates` stehen im Log beider grünen Läufe. Zeile 16: Zeile im Gate-Index einer Kopie entfernt, `d-check` mit der Konfiguration von `make docs-check` rot `gate-undocumented`; Zeile `GATE_CHECKS` entfernt, das Rezept verschwindet aus dem Trockenlauf (1 zu 0). Zeile 17: kein Gate, keine Frist geändert. Zeile 18: siehe DoD 2.
- Geliefert wie §3: Workflow, `.d-check-workflows.yml`, Fragment `workflow.mk`, `harness/README.md`, Verträge, [ADR-0030](../plan/adr/0030-eingecheckte-gate-staempel-mit-voller-gegenprobe.md) (Kontext, weiter `Proposed`). Die Datei `gates.yml` entspricht `SPEC-217` Nr. 2 und 3. Keine Abweichung zwischen Plan-Dateiliste und Diff.
- Zahlen in §3 (Dauern, Stufenzeiten, Platz 88 G und 82 G, Abbild, Kerne) stimmen mit den Logs überein.
- Entscheidungen: Gegenproben nicht in der CI ([ADR-0005](../plan/adr/0005-gegenproben-ausserhalb-der-gate-kette.md)); `test-race` lief auf dem Runner ([ADR-0007](../plan/adr/0007-race-detektor-im-gate.md)); Docker-only, keine Lockerung (`AGENTS.md` §3.1, §3.6). `make gegenproben` nicht gefahren.

## Was die CI belegt, und was nicht

**`LH-QA-06`.** *Belegt:* die Messmethode — containerbasierter CI-Test mit frischem Datenverzeichnis und Persistenz-/Neustarttest: `test-image` in beiden grünen Läufen (neuer Container ohne Volume und ohne Netz, Stopp und Start desselben Containers, danach Recordings, Workspaces und Snapshots verglichen). Der Dienst lief als Container auf Linux ohne externe Infrastruktur.
*Nicht belegt:* der Betrieb mit Volume, ein erzwungenes Ende, die Modi `replay` und `mock` am Image nach dem Neustart (`SPEC-323` Nr. 9); „gleiches Testverhalten“ über wiederholte Läufe desselben Standes auf dem Runner — die zwei grünen Läufe stehen auf verschiedenen Ständen, die 100 Läufe von `test-determinism` liegen in einem Lauf.

**`LH-RB-03`.** *Belegt:* Build, Tests und End-to-End-Test laufen in einer Docker-basierten CI-Umgebung unter Linux; zwei Bauten desselben Standes ergeben dort ein byte-gleiches Programm.
*Nicht belegt:* Gleichheit über Hosts (Runner gegen Entwicklungs-Host), eine andere Architektur als die des Runners, ein anderer CI-Dienst, der native Start außerhalb eines Containers.

**Beide.** Nicht gesehen: der Auslöser `pull_request`, ein Lauf auf `main`. Runner-Abbild und Docker sind nicht gepinnt. Kein Lauf sperrt einen Push; ein Rot wirkt nur, wenn der Integrationsschritt ihn liest (`SPEC-217` Nr. 11 e, f). Der Ersatz-Satz von `LH-QA-06` („solange es keine CI gibt“) bleibt Sache des fachlichen Owners (§6, offen).

## Fix-Runde zum Review: deckt die begrenzte Zusage die Klasse?

**Für die Formen von `uses:` ja, für „ungültiges YAML“ nicht ganz** (V-1). Eigene Gegenproben: `d-check` am Pin, je Fall ein Wegwerfverzeichnis im Scratchpad, nacheinander ein Container (`--network none`, `--memory=4g --cpus=4`), je ein Lauf (Textleser).

| Probe | Ergebnis |
|---|---|
| 23 Formen in der Prüfmenge: zweiter Job, wiederverwendeter Workflow, Unterpfad, ohne `@`, leerer und fehlender Wert, Ausdruck als Ref, `docker://` mit `sha256`-Digest (mit und ohne Kommentar), Kommentar in der Zeile davor, `#` ohne Leerzeichen, Flow-Folge, Merge-Key, komplexer Key, Key mit Escape, `!!str`-Tag, Wert in der Folgezeile, gefalteter Block, Datei mit Punkt am Anfang, `.yaml`, CRLF, BOM, `.github/x@v4` | je rot |
| leeres erstes Dokument; nur `.YML`; nur eine lokale Referenz ohne Ziel; fehlende Konfigurationsdatei | rot |
| die vier Wege aus `SPEC-217` Nr. 11 h: lokale Aktion (außerhalb von `.github`, `action.yaml`), zweites Dokument, Endung in Großschreibung (hier `.YAML`), Kommentar `# irgendwas` | je grün, wie zugegeben |
| Konfiguration ohne `modules:`; ohne `workflows.dir` | je grün, wie Nr. 11 d |
| Workflow in einem Unterverzeichnis | grün, außerhalb der Prüfmenge („unmittelbar“) |
| zweites `jobs:`, zweites `steps:`, zweites `uses:` hinter einem gepinnten, je mit ungepinnter Referenz | **grün** (V-1) |
| `docker://alpine@<40 Hex>` mit Kommentar | grün (V-4) |

## Findings

| ID | Kategorie | Befund | Quelle |
|---|---|---|---|
| V-1 | LOW | Doppelte Schlüssel in einem Mapping (nach YAML ungültig) bleiben grün, und die ungepinnte Referenz unter dem zweiten Schlüssel wird nicht gelesen. `SPEC-217` Nr. 8 sagt „rot bei ungültigem YAML“, Nr. 11 h nennt vier grüne Wege, diesen nicht; Hilfetext und Gate-Index sagen „gültiges YAML“. LOW, weil der Dienst eine solche Datei nach Wissensstand des Verifiers abweist und dann nichts ausführt; das ist nicht geprüft. Nähme er sie an, wäre es ein MEDIUM. | `AGENTS.md` §3.15, §3.17; `SPEC-217` Nr. 8, 11 h |
| V-2 | LOW | §3 *Maß der Negative* zählt Zeile 2 (Lauf bei Pull Request) unter „einmal am Beleg gesehen“. Es gibt keinen solchen Lauf; derselbe Abschnitt führt Zeile 2 als benanntes Negativ. | `AGENTS.md` §3.15; Plan §3 |
| V-3 | LOW | „Keine Installation einer Toolchain“ (`SPEC-217` Nr. 2 f, DoD 1) und „kein Wiederholungs-Schritt“ haben keine eigene Zeile in der Tabelle *Zusage · Fänger*. Der Sammelsatz von Nr. 11 c deckt sie als Negativ, seine Aufzählung nennt sie nicht. | `AGENTS.md` §3.15 |
| V-4 | INFO | `docker://…@<40 Hex>` mit Kommentar bleibt grün, obwohl Nr. 8 `docker://` unter den roten Formen nennt. Eine solche Referenz ist kein gültiger Image-Digest; ein Schaden ist nicht zu sehen. | `SPEC-217` Nr. 8 |
| V-5 | INFO | Der Wegwerfzweig `slice-ci-github-actions-rot` besteht lokal weiter (F-5 des Reviews). | `SPEC-217` Nr. 9 b |
| V-6 | INFO | `welle-dev-container` §6 zitiert noch „eine CI gibt es noch nicht“ aus `harness/README.md`; der Plan weist die Stelle dem Integrationsschritt zu. `SPEC-217` (*Stand*, Nr. 2 e, 5 a) und `harness/README.md` nennen allein den ersten grünen Lauf, was §3 so sagt. | `AGENTS.md` §3.9 |

**Findings des Reviews:** F-1 ist durch die begrenzte Zusage geschlossen (Rest V-1); F-2 ist durch `SPEC-217` Nr. 2 f und 11 c geschlossen; F-3 ist durch den Lauf 46170747049 erledigt; F-4 bleibt zur Kenntnis des Users; F-5 ist V-5.
