# Review-Report: release-arm64-nativ — 2026-12-02

**Review-Art:** Code — Diff gegen Entscheidung, Vertrag und Hard Rules; nicht gegen die DoD.

**Gegenstand:** `9fadcb06..4d7e1fa7` (Zweig `release-arm64-nativ`, ein Commit).

**Skill:** `.harness/skills/reviewer.md` · **Modell:** claude-sonnet-5-5 · **Datum:** 2026-12-02

**Eingangs-Kontext:**

- [ADR-0036](../plan/adr/0036-release-baut-jede-plattform-nativ-ohne-qemu.md), `SPEC-218` Nr. 3, 5, 6, 7, 9, 11, `SPEC-217` Nr. 2 d
- `LH-RB-03`, `LH-QA-06`
- `AGENTS.md` (Hard Rules, besonders §3.7, §3.9, §3.10, §3.11)
- gelesen: `.github/workflows/release.yml`, `tools/harness/release-*.sh`, `Dockerfile` (Stufen `build`, `binaries-bau`, `image`), `docs/maintainer/releasing.md`; Läufe: `bash -n` auf alle `release-*.sh` (grün), `make workflow-check` (0 Befunde), `grep` auf QEMU, `binfmt`, `--privileged`, Runner-Label.

Kein Blocker vor dem Probelauf. Kein Lauf von `release` ist gesehen; die Shell hat keinen Test in `make gates` (`SPEC-218` Nr. 11 a, h), die Befunde sind aus dem Lesen.

## Antworten auf die Schwerpunkte

1. **Job-Graph.** `push-amd64` und `push-arm64` brauchen `[vorpruefung, bau-amd64, bau-arm64]`, `veroeffentlichen` braucht `[vorpruefung, push-amd64, push-arm64]`, `tap` den `veroeffentlichen`, `rauchprobe` den `tap`; jeder dieser Jobs trägt `if: github.event_name == 'push'` (ohne Statusfunktion, also mit implizitem `success()`). Ein Rot in `vorpruefung`, `bau-amd64` oder `bau-arm64` lässt alle Folgejobs aus; `ghcr.io` bleibt unberührt. Im Probelauf laufen nur `vorpruefung` und `bau-arm64`; kein Schreibrecht auf eine Registry in diesen Jobs. Teil-Veröffentlichung nur wie dokumentiert (Index vor Docker Hub vor Release) und, nicht dokumentiert, F-3.
2. **Geheimnisse.** Alle nur über `env:` des Schritts; keine `${{ }}` in einem `run:`-Text (grep); Passwörter allein über `--password-stdin`; `DOCKERHUB_*` nur in `vorpruefung` und im Schritt „Index und Image veröffentlichen“, `HOMEBREW_TAP_GITHUB_TOKEN` nur in `vorpruefung` und `tap`. Der Schritt „Binaries“ (Bau des Repo-Codes) läuft vor der ersten Anmeldung des Jobs `veroeffentlichen`. Auslöser nur Tag `v*` und `workflow_dispatch`, kein `pull_request`. Rechte je Job wie `SPEC-218` Nr. 3 a, `permissions: {}` am Workflow.
3. **Index und Tags.** Index aus zwei Digests per `imagetools create`; vorher `docker create`/`docker cp` je Plattform (Label, Binary) und Trockenlauf; Tag erst danach. Existenzabfrage dreiwertig (`index_digest`: 0, 1, 2), 2 ist rot, nie „nicht vorhanden“; ein v-Tag auf anderem Digest ist rot (`setze_tag`); `latest` rückt nur bei `art=stabil`. Ohne Befund bis auf F-6 (Fenster zwischen Abfrage und Anlegen).
4. **arm64.** `uname -m` in `bau-arm64` und im Skript `release-bild-push.sh`; `ubuntu-24.04-arm` nur in `bau-arm64` und `push-arm64`; kein QEMU, `binfmt` oder `--privileged` in Workflow, Skripten, Makefile-Fragmenten (die Treffer sind Verbotslisten der Gegenproben, die Negation in `SPEC-218` Nr. 3 b und der Verlauf in [ADR-0034](../plan/adr/0034-release-bei-tag-push-image-binaries-homebrew.md)).
5. **Binary-Gleichheit.** Die Stufe `build` (Image) und die Stufe `binaries-bau` setzen `CGO_ENABLED=0` (ENV aus `deps`, im Loop ausdrücklich), `-trimpath`, `-buildvcs=false` und dieselben `-ldflags`; die Gleichheit eines nativ auf arm64 und eines quer auf amd64 übersetzten Binary ist für reines Go mit gleicher Toolchain (Digest-gepinntes `golang:1.27-alpine`, Index enthält `linux/arm64`) plausibel; belegt ist sie nicht. Die Prüfung ist fail-closed: `cmp -s` je Plattform in `pruefe_plattform`, vor dem Tag. Ein legitimer Lauf wird nur bei echter Abweichung rot. Der Probelauf belegt die Gleichheit nicht (F-4).
6. **Shell.** `set -euo pipefail`, Argumente zitiert, Plattform per `case` begrenzt, Tag per Regex aus der Vorprüfung, `version` nur als Wert eines Arguments; keine Injektion über Tag oder Notiz gefunden. `bash -n` grün. Randbefund INFO F-7.
7. **Doku.** QEMU ist aus Workflow, Skripten, `SPEC-218`, `SPEC-217`, `spec/spezifikation.md` und Release-Ablauf entfernt; [ADR-0034](../plan/adr/0034-release-bei-tag-push-image-binaries-homebrew.md) trägt als `Accepted` seinen Wortlaut und im Index die Ersetzung. Rest: F-1, F-2, F-5.

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Der Satz „Jeder Job, der Image oder Binary für eine Plattform baut oder ausführt, läuft auf einem Runner dieser Architektur; die Jobs prüfen `uname -m`“ ist breiter als der Code: `veroeffentlichen` baut `odata-recorder-linux-arm64` und die Darwin-Binaries quer auf `ubuntu-24.04` und prüft `uname -m` nicht (Nr. 11 c sagt das Gegenteil). | `SPEC-218` Nr. 3 c; [ADR-0036](../plan/adr/0036-release-baut-jede-plattform-nativ-ohne-qemu.md) | `harness/vertraege/SPEC-218-release.md` · „Jeder Job, der Image oder Binary für eine Plattform baut oder ausführt“ | nein (Nr. 11 h: allein Review) | Satz des Vertrags breiter als der Code |
| F-2 | LOW | Zwei Sätze beschreiben nicht mehr, was da ist: Nr. 6 d nennt den Job `tap` „nach `release`“ (kein Job heißt so); Nr. 11 f sagt, der Probelauf trage `contents: write` und `packages: write` „des Jobs“, im Probelauf laufen nur Jobs mit `contents: read`. | `AGENTS.md` §3.7, §3.9 | `harness/vertraege/SPEC-218-release.md` · „nach `release`)“ und „Der Probelauf trägt die Rechte“ | ja (Lesen; `make docs-check` meldet es nicht) | Zustandsbeschreibung nach Umbau nicht nachgezogen |
| F-3 | LOW | Ein Rot in `push-arm64` nach grünem `push-amd64` (oder umgekehrt) lässt ein Image ohne Tag auf `ghcr.io`; die Entscheidung [ADR-0036](../plan/adr/0036-release-baut-jede-plattform-nativ-ohne-qemu.md) nennt den Fall ohne Rückstand für das Rot eines Bau-Jobs, Nr. 11 führt diesen Rest nicht als akzeptiertes Negativ mit Grund und Folge. Das Schreibrecht auf `ghcr.io` belegt weder Vorprüfung noch Probelauf (`vorpruefung` hat nur `contents: read`, der Login gelingt auch so); das erste Schreiben ist der Push im Lauf des Tags. | `AGENTS.md` §3.15 | `harness/vertraege/SPEC-218-release.md` · Nr. 11 (kein Eintrag zu `push-*`) | nein | Akzeptiertes Negativ ohne Grund und Folge |
| F-4 | LOW | Der Probelauf deckt die Gleichheit des arm64-Binary zwischen nativem Bau und Quer-Übersetzung nicht ab; `releasing.md` sagt „belegt beides vor dem Tag“ (Runner und nativer Test), die Gleichheit zeigt sich erst im Lauf des Tags, nach beiden Push-Jobs, und kostet dann `rc.3`. Nr. 11 c nennt die Folge „rot vor dem Tag“, nicht den Verbrauch einer Versionsnummer. | `SPEC-218` Nr. 11 c, g | `docs/maintainer/releasing.md` · „belegt beides vor dem Tag“ | nein | Beleg im Probelauf schmaler als der Satz |
| F-5 | LOW | Nr. 11 g und `releasing.md` sagen, ein Job ohne Runner-Zuteilung „wartet bis zur Zeitgrenze“; `timeout-minutes` gilt erst nach Start, ein nicht zugeteilter Job bleibt in der Warteschlange (der Probelauf bleibt dann ohne Ergebnis, nichts wird veröffentlicht). | `AGENTS.md` §3.11 | `harness/vertraege/SPEC-218-release.md` · „wartet der Job bis zur Zeitgrenze“ | nein | Zusage ohne Mechanismus |
| F-6 | INFO | Zwischen der Abfrage `index_digest "$GHCR_IMAGE:$tag"` und `imagetools create -t` liegen Pull, Prüfung und Trockenlauf, und der Workflow führt kein `concurrency`; ein zweiter Lauf desselben Tags in diesem Fenster könnte den Tag setzen. Praktisch nur bei gleichzeitigem Neustart. | `SPEC-218` Nr. 7 c | `tools/harness/release-veroeffentlichen.sh` · „docker buildx imagetools create -t "$GHCR_IMAGE:$tag"“ | nein | Prüfen und Handeln getrennt |
| F-7 | INFO | `BUILDKIT_IMAGE` steht dreimal wörtlich im Workflow (`bau-arm64`, `push-amd64`, `push-arm64`), und `make workflow-check` liest `env:` nicht; ein Pin-Wechsel an einer Stelle bleibt grün. Ebenso die Kette aus `printf`, `tr` und `grep -q` unter `pipefail` in `pruefe_index`: SIGPIPE bei früh schließendem `grep -q` wäre ein falsches Rot, bei dieser Größe praktisch nicht auftretend. | Maintainability | `.github/workflows/release.yml` · „BUILDKIT_IMAGE: moby/buildkit:v0.35.1@sha256“ | nein | Pin an mehreren Stellen |
| F-8 | INFO | Erste Veröffentlichung: `index_digest` wertet jede Antwort außer `manifest unknown`, `not found`, `404`, `name unknown` als Rot; ob `ghcr.io` für ein noch nicht angelegtes Paket eines dieser Wörter liefert, zeigt nur ein Lauf (der Probelauf ruft `index_digest` nicht). Ausgang wäre ein Rot vor jedem Schreiben. | `SPEC-218` Nr. 7 d | `tools/harness/release-lib.sh` · „manifest unknown“ | nein | Wortlaut der Registry ungeprüft |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `.github/workflows/release.yml` (Auslöser, `needs`, `if`, `permissions`, Secrets, Runner-Label, QEMU) | geprüft, Befund nur F-7 |
| `tools/harness/release-bild-push.sh` | geprüft, ohne Befund (Plattform-Begrenzung, Wiederholung, Digest-Auslese) |
| `tools/harness/release-veroeffentlichen.sh`, `release-lib.sh` | geprüft, Befunde F-6, F-7, F-8 |
| `tools/harness/release-vorpruefung.sh` | geprüft, ohne Befund (Aufruf von `anmelden beide`) |
| `Dockerfile` (Stufen `build`, `binaries-bau`, `image`) | geprüft, ohne Befund (gleiche Flags; `deps` auf `BUILDPLATFORM`) |
| `spec/spezifikation.md`, `harness/vertraege/SPEC-217-ci.md` | geprüft, ohne Befund |
| `docs/plan/adr/` (Index, ältere Entscheidung unverändert) | geprüft, ohne Befund |
| `harness/vertraege/SPEC-218-release.md`, `docs/maintainer/releasing.md` | Befunde F-1 bis F-5 |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 1 |
| LOW | 4 |
| INFO | 3 |

**Finding-Klassen dieses Laufs:** Satz des Vertrags breiter als der Code · Zustandsbeschreibung nach Umbau nicht nachgezogen · Akzeptiertes Negativ ohne Grund und Folge · Beleg im Probelauf schmaler als der Satz · Zusage ohne Mechanismus · Prüfen und Handeln getrennt · Pin an mehreren Stellen · Wortlaut der Registry ungeprüft

## Verdikt

**Merge-blockierend:** nein für den Probelauf (kein HIGH); F-1 ist vor dem Merge nachzuziehen (MEDIUM, Vertragstext), F-2 bis F-5 sind Textkorrekturen.

**Übergabe:** Findings gehen an den Implementer; die Finding-Klassen gehen in die Closure. Der Report ersetzt keine Verifikation.
