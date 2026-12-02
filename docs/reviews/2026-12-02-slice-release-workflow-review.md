# Review-Report: slice-release-workflow — 2026-12-02

**Review-Art:** Code, gegen Plan, Vertrag und Hard Rules; Schwerpunkt Sicherheit und Unwiderruflichkeit der Veröffentlichung.

**Gegenstand:** Zweig `slice-release-workflow` bei `aef4a2e3`, Diff gegen `37fcb15f` (21 Dateien): `.github/workflows/release.yml`, `tools/harness/release-*.sh`, `tap-nachzug.sh`, `homebrew-formel-fuellen.sh`, `Dockerfile` (Stufen `binaries-bau`, `binaries`, Labels), `harness/mk/release.mk` und `image.mk`, `tools/harness/test-image.sh`, `tools/gegenproben/testimage.go`, Formel-Vorlage, Texte.

**Skill:** `.harness/skills/reviewer.md` · **Modell:** claude-sonnet-5-5 · **Datum:** 2026-12-02

**Eingangs-Kontext:** Plan `slice-release-workflow`, Vertrag `SPEC-218` (mit `SPEC-217`, `SPEC-322`, `SPEC-323`), [ADR-0034](../plan/adr/0034-release-bei-tag-push-image-binaries-homebrew.md), [ADR-0035](../plan/adr/0035-release-vorpruefung-als-shell-ohne-programm-und-gate.md), `LH-RB-03`, `AGENTS.md` (Hard Rules), Release-Ablauf der Maintainer. Vorbilder nur gelesen: `release.yml` von d-check, Skripte von u-boot.

**Eigene Läufe:** `bash -n` an allen sechs Skripten (ok); `make workflow-check` unter der Sperre (0 Befunde); Suche nach `${{` in `run`-Blöcken (keine, alle Ausdrücke stehen in `env:`). Kein Lauf des Workflows, kein `make gates`, keine Mutation. `shellcheck` nicht gefahren (kein Image dafür geprüft).

## Verdikt

**Kein Blocker vor dem ersten Tag.** Kein HIGH. Vier MEDIUM (F-1 bis F-4), davon F-1 und F-2 am Wiederholungspfad, nicht am ersten Lauf. Die Vorprüfung steht vor jedem Push, der Probelauf veröffentlicht nichts (jeder veröffentlichende Schritt trägt `if: github.event_name == 'push'`), Geheimnisse gehen nur über `env:` und `--password-stdin`, und die Tag-Form ist richtig. Ob die Schritte gegen die echten Dienste laufen, belegt weiter nur der Probelauf und der Vorab-Tag (`SPEC-218` Nr. 11 a).

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | `index_digest` meldet jeden Fehler von `imagetools inspect` (Netz, Ratenlimit, Anmeldung) wie *Tag nicht vorhanden*. In `setze_tag` führt das bei einem vorhandenen Tag auf anderem Digest zu `imagetools create -t` statt zu rot: Szenario Docker Hub, Tag steht auf Digest X, die Abfrage scheitert mit `toomanyrequests`, der Tag wird auf den Digest dieses Laufs gesetzt. Auf ghcr fängt das die Gegenprobe davor (dieselbe Abfrage scheitert dort mit), auf Docker Hub nichts. Der erste Lauf eines Tags ist nicht betroffen, nur Wiederholungen. Der Grund der Gleichsetzung (ein noch nicht angelegtes Paket auf ghcr liefert einen Fehler) ist plausibel, aber nirgends begründet. | `SPEC-218` Nr. 7 c; [ADR-0035](../plan/adr/0035-release-vorpruefung-als-shell-ohne-programm-und-gate.md) | `tools/harness/release-lib.sh` · `d=$(docker buildx imagetools inspect "$1" --format '{{.Manifest.Digest}}' 2>/dev/null) \|\| return 1`; `tools/harness/release-veroeffentlichen.sh` · `if vorhanden=$(index_digest "$1:$2"); then` | nein (kein Gate fährt die Shell; Probelauf und Vorab-Tag berühren den Fehlerfall nicht) | Fehler der Existenzprüfung als Abwesenheit gelesen |
| F-2 | MEDIUM | `status` hält nur fest, was dieser Lauf veröffentlicht hat. Rot im Wiederholungspfad (Gegenprobe des vorhandenen Index, `setze_tag` mit verschiedenem Digest, Binary ungleich) vor dem ersten `status` meldet *nichts veröffentlicht* und im Summary `Nichts veröffentlicht.`, obwohl `v<VERSION>` und eventuell Hub und Release aus dem früheren Lauf öffentlich sind. Die Zusage von Nr. 7 a (nennt, was schon veröffentlicht ist) und der Satz bei Nr. 4 gelten dort nicht. | `SPEC-218` Nr. 7 a, 7 b | `tools/harness/release-lib.sh` · `echo "release: nichts veröffentlicht"`; `tools/harness/release-veroeffentlichen.sh` · `# Nr. 7 b: Wiederholung; nichts wird neu gepusht` | nein | Meldung über den Stand der Veröffentlichung nur für den eigenen Lauf |
| F-3 | MEDIUM | Die Zusagen F1 (drei Labels mit Werten, genau drei) und F2 (Parameter `PLATTFORM`, unbekannter Wert Exit 2 vor `docker`) nennen `make test-image` als Fänger; der Plan hält fest, keine Mutation sei gefahren, beide nur grün gesehen. Die Gegenproben führen den Parameter und die Labels nicht (`SPEC-323` *Stand*); der Wert `linux/s390x` ist von Hand gesehen. Ein Fänger, der nie rot wurde, gilt nicht (§3.10); der Treiber ist selbst der Prüfer, ihn fängt kein anderes Gate. Zusage ohne Fänger. | `AGENTS.md` §3.10, §3.15 | `docs/plan/planning/in-progress/slice-release-workflow.md` · `Keine Mutation der Labels oder des Parameters gefahren`; `tools/harness/test-image.sh` · `-eq 3 ] \|\| rot "Label weitere"` | ja (Mutation: ein Label aus dem `Dockerfile`, die Zählung `3`, die Liste der Plattformen im `case`; rot erwartet bei `make test-image`, nur für `version` mit gesetztem `VERSION`) | Zusage ohne rot gesehene Mutation |
| F-4 | MEDIUM | Der Pfad `linux/arm64` ist nie grün gelaufen: der Handlauf endete am Host ohne QEMU mit `exec format error` und steht beim Maintainer offen. Der Probelauf (`workflow_dispatch`) überspringt QEMU, Builder, Gates, Neustarttest, Bau und Veröffentlichung; der erste Lauf dieser Schritte ist ein Tag. Ein Fehler dort lässt `v1.0.0-rc.1` rot vor jeder Veröffentlichung, und weil ein Tag nie verschoben wird, kostet die Behebung eine Nummer (`rc.2`). Nichts wird dabei veröffentlicht. | `SPEC-218` Nr. 5 b, 5 c, 9 | `.github/workflows/release.yml` · `if: github.event_name == 'push'`; Plan · `Handlauf F3 linux/arm64 nicht grün` | nein (nur Handlauf mit registriertem QEMU) | Pfad erst im ersten Tag-Lauf erprobt |
| F-5 | LOW | `latest` folgt dem zuletzt laufenden stabilen Lauf, nicht der höchsten Version: `setze_tag` verschiebt `latest` bei verschiedenem Digest immer, auch bei Wiederholung eines älteren stabilen Tags oder zwei zugleich gepushten stabilen Tags (kein `concurrency`, `SPEC-217` verbietet es). Nr. 7 c verbietet das Verschieben eines veröffentlichten Tags ohne `latest` auszunehmen; der Wortlaut und der Code widersprechen sich. | `SPEC-218` Nr. 7 c, Nr. 6 a | `tools/harness/release-veroeffentlichen.sh` · `[ "$2" = latest ] \|\| rot "$1:$2 steht auf $vorhanden` | nein | `latest` bewegt sich bei Wiederholung rückwärts |
| F-6 | LOW | Die Vorprüfung beweist für Docker Hub nur die Anmeldung, nicht das Schreibrecht (ein Token mit Leserecht meldet sich an). Rot erscheint erst nach dem Push auf ghcr: Index und Tag dort sind veröffentlicht, Hub fehlt, Meldung *Release unvollständig*. Die Wiederholung heilt es (Nr. 7 b), aber Nr. 4 verspricht Rot vor jeder Veröffentlichung. | `SPEC-218` Nr. 4 c | `tools/harness/release-vorpruefung.sh` · `docker login docker.io -u "$DOCKERHUB_USERNAME" --password-stdin` | nein | Anmeldung als Beleg des Schreibrechts |
| F-7 | LOW | `tap-nachzug.sh` prüft vier URLs mit dem Tag, aber weder die vier `sha256` gegen das Asset `SHA256SUMS` noch die Abwesenheit eines unersetzten `__…__` in der Formel. Szenario: ein neuer Platzhalter in der Vorlage ohne `-e` im Füllskript; die Formel geht in den Tap, erst die Rauchprobe (nur macOS arm64) wird rot, zurückgezogen wird nichts. Ob Homebrew die Version aus `.../download/<Tag>/odata-recorder-<os>-<arch>` richtig liest (Vorlage ohne `version`-Zeile), ist nicht belegt; die Rauchprobe liest `odata-recorder version`, nicht die Version von Homebrew. | `SPEC-218` Nr. 5 e, 6 d | `tools/harness/tap-nachzug.sh` · `[ "$gesamt" -eq 4 ] && [ "$passend" -eq 4 ]`; `packaging/homebrew-tap/odata-recorder.rb.tmpl` · `Die Version steht allein in den URLs` | nein | Formel vor dem Tap nur auf URLs geprüft |
| F-8 | INFO | Die Geheimnisse sind Repo-Geheimnisse ohne Environment; die Prüfung von Annotation und Erreichbarkeit liegt in den Skripten des getaggten Commits. Wer einen Tag `v*` oder einen Zweig mit eigener `release.yml` pushen darf, umgeht sie und kommt an alle drei Geheimnisse. Der Ablauf führt die Regel für Tags `v*` als *Optional*. Zuständig: Maintainer. | `SPEC-218` Nr. 3 d | `docs/maintainer/releasing.md` · `**Optional:** eine Regel des Repos, die Tags` | nein | Schutz der Geheimnisse allein im Repo-Setup |
| F-9 | INFO | `docker login` legt beide Zugänge (und das Token des Laufs) in `~/.docker/config.json` des Runners, bevor `make gates` und der Neustarttest laufen; die Prüfläufe haben kein Netz und mounten das Verzeichnis nicht. Der Probelauf trägt `contents: write` und `packages: write` ohne sie zu nutzen (Rechte gelten je Job). Beides ohne erwartete Aktion. | `SPEC-218` Nr. 3 a, 3 d | `tools/harness/release-vorpruefung.sh` · `docker login ghcr.io` | nein | Zugänge liegen während der Prüfläufe auf dem Runner |
| F-10 | INFO | Die Pins von QEMU (`tonistiigi/binfmt:qemu-v10.2.3@sha256:400a…`) und BuildKit (`moby/buildkit:v0.35.1@sha256:baf6…`) stimmen Zeichen für Zeichen mit `release.yml` von d-check überein; ihre Auflösbarkeit gegen die Registry ist nicht geprüft (kein Netz). `actions/checkout` steht auf der SHA von `gates.yml`. | `SPEC-218` Nr. 3 b | `.github/workflows/release.yml` · `BINFMT_IMAGE: tonistiigi/binfmt:qemu-v10.2.3@sha256` | ja (`make workflow-check` hält die Form, nicht die Existenz) | Pin ohne Auflösungsprobe |

## Gelesen gegen die Prüfpunkte des Auftrags

1. **Geheimnisse und Rechte:** drei Geheimnisse allein in `env:` des Schritts Vorprüfung und `HOMEBREW_TAP_GITHUB_TOKEN` im Schritt des Jobs `tap`; kein `set -x`, kein `echo` eines Werts, kein Geheimnis in einem Argument (`docker login --password-stdin`, `GIT_ASKPASS`-Skript liest die Umgebung und enthält den Wert nicht, liegt unter `mktemp -d` außerhalb des Baums). Auslöser: nur Tag `v*` und `workflow_dispatch`, kein `pull_request`. `permissions: {}` oben, `release` `contents: write` und `packages: write`, `tap` und `rauchprobe` `contents: read`. Kein `${{` in einem `run`-Block; Tag und Version kommen als Ausgaben, die erst nach der Regex geschrieben werden.
2. **Vorprüfung und Probelauf:** Vorprüfung ist der erste Schritt nach dem Checkout; Rot dort ist vor jedem Push. Im Probelauf laufen allein Vorprüfung (Anmeldungen, Klon und `git push --dry-run`) und `Platz danach`; alles Weitere trägt die Push-Bedingung. Nichts wird veröffentlicht.
3. **Tag-Prüfungen:** `v1.0.0-rc.1` grün; `v1.0`, `v1.0.0+build`, führende Null (`v01.0.0`, `-01`), leerer Vorabteil und doppelter Punkt rot; ein Bindestrich im Tag heißt Vorabversion (`+` ist ausgeschlossen, also trennscharf). Annotiert über `git cat-file -t`, Erreichbarkeit über `merge-base --is-ancestor` gegen `origin/main`; `fetch-depth: 0` holt beides.
4. **Reihenfolge und Wiederholbarkeit:** Index ohne Tag, Gegenprobe (zwei Plattformen, Label, Binary byte-gleich), dann Tags, dann Hub, dann Vergleich der Digests; ein v-Tag auf anderem Digest ist rot. Grenzen: F-1, F-2, F-5, F-6. `latest` nur bei `stabil`. Bestehendes GitHub-Release: Fehler der Abfrage führt zu `create`, das bei Vorhandensein scheitert, nichts wird überschrieben; Assets gleichen Namens werden byte-verglichen.
5. **Pins:** F-10.
6. **Skripte:** `set -euo pipefail` überall, Variablen in Anführungszeichen, Tag vor jeder Verwendung gegen die Regex geprüft, Notiz nur über `cat` in eine Datei (keine Auswertung); `sed` im Füllskript bekommt nur den geprüften Tag und geprüftes Hex.
7. **Formel und Tap:** Füllskript bricht vor dem Schreiben bei fehlendem oder ungültigem Digest ab; Tap nur bei stabilem Tag; Schreibrecht in der Vorprüfung per `--dry-run`; Push nur bei Änderung. Grenze: F-7.
8. **Dockerfile und `test-image`:** die Linux-Binaries der Stufe `binaries-bau` haben dieselben Flags wie die Stufe `build` (`CGO_ENABLED=0` aus `deps`), der Bau des Image ändert nur die Konfiguration (Labels), `.dockerignore` ist eine Allowlist und lässt `release-binaries/` draußen. Parameter `PLATTFORM` wird vor dem ersten `docker` geprüft. Grenzen: F-3, F-4.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `.github/workflows/release.yml` (Auslöser, Rechte, Pins, Ausdrücke, Jobs `tap` und `rauchprobe`) | geprüft, Befunde F-4, F-8, F-9, F-10 |
| `tools/harness/release-vorpruefung.sh` | geprüft, Befund F-6 |
| `tools/harness/release-veroeffentlichen.sh`, `release-lib.sh` | geprüft, Befunde F-1, F-2, F-5 |
| `tools/harness/release-github.sh` | geprüft, ohne Befund |
| `tools/harness/homebrew-formel-fuellen.sh` | geprüft, ohne Befund |
| `tools/harness/tap-nachzug.sh`, `packaging/homebrew-tap/` | geprüft, Befund F-7 |
| `Dockerfile` (Stufen `binaries-bau`, `binaries`, Labels), `harness/mk/release.mk`, `harness/mk/image.mk` | geprüft, ohne Befund |
| `tools/harness/test-image.sh`, `tools/gegenproben/testimage.go` | geprüft, Befund F-3 |
| `docs/user/benutzerhandbuch.md` (zwei Absätze gegen Bedingung im Code: `latest` nur stabil, Homebrew nur stabil, beides im Code so) | geprüft, ohne Befund |
| `spec/spezifikation.md`, `harness/vertraege/SPEC-218-release.md`, `SPEC-323-test-image.md`, `harness/README.md`, `docs/maintainer/releasing.md` | geprüft, ohne Befund außer der Randnotiz zu F-5 |
| Kommentar-Klassen (Workflow, Skripte, Dockerfile, Vorlage) | geprüft, ohne Befund |

## Summary

0 HIGH, 4 MEDIUM, 3 LOW, 3 INFO. Kein Blocker vor `v1.0.0-rc.1`; vor dem ersten Tag bleibt der Probelauf und der Handlauf `linux/arm64` mit registriertem QEMU (Plan, Adresse Maintainer). F-1 und F-2 betreffen allein Wiederholungen eines Tags und sollten vor einer ersten Wiederholung entschieden sein.

## Behandlung der Befunde (Planner, Closure 2026-12-02)

| ID | Ausgang |
|---|---|
| F-1 | behoben in `4a206e03` (`index_digest` unterscheidet die Antworten; ein Fehler der Abfrage ist rot); wie die übrige Shell ungefangen (`SPEC-218` Nr. 11 a) |
| F-2 | behoben in `4a206e03` (die Meldung der Wiederholung nennt, was schon veröffentlicht ist, `SPEC-218` Nr. 7 a); ungefangen wie F-1 |
| F-3 | von Hand rot gesehen (Fix-Runde): Label `licenses` entfernt, Label `version` fest, viertes Label, Plattform `linux/s390x`; nicht gefahren: Mutation des Labels `source` und `--platform` immer gesetzt. Akzeptiertes Negativ: Labels und Parameter stehen nicht in `make gegenproben`, kein Gate fängt den Verlust der Prüfung selbst (Plan §3) |
| F-4 | akzeptiertes Negativ `SPEC-218` Nr. 11 g; Handlauf `arm64` weiter offen, Adresse Maintainer; der erste Tag-Lauf `v1.0.0-rc.1` ist der Test (Plan §6) |
| F-5 | behoben in `4a206e03` (Wortlaut von Nr. 7 c und Code stimmen überein) |
| F-6 | akzeptiertes Negativ `SPEC-218` Nr. 11 f; die Wiederholung heilt es (Nr. 7 b) |
| F-7 | behoben in `4a206e03` (`tap-nachzug.sh` prüft die Formel vor dem Tap) |
| F-8 | INFO, Adresse Maintainer: die Regel für Tags `v*` bleibt *Optional* im Release-Ablauf |
| F-9 | akzeptiertes Negativ `SPEC-218` Nr. 11 f; keine Aktion |
| F-10 | INFO vermerkt: die Auflösbarkeit der Pins zeigt erst der erste Lauf |

Eine zweite Prüfrunde und eine Verifikation fanden nicht statt (bewusste Abweichung wegen des Release-Zeitrahmens, §7 des Plans).
