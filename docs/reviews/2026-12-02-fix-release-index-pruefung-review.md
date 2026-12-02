# Review-Report: fix-release-index-pruefung — 2026-12-02

**Review-Art:** Code — Diff gegen Entscheidung, Vertrag und Hard Rules; Schwerpunkt: jeder Schritt nach der Index-Prüfung, den kein Lauf gegen die echten Dienste gesehen hat. Nicht gegen die DoD.

**Gegenstand:** `86561e61..2855dba0` (Zweig `fix-release-index-pruefung`, ein Commit: `release-veroeffentlichen.sh`, `SPEC-218` Nr. 6 a, 11 g, 11 m, `releasing.md`).

**Skill:** `.harness/skills/reviewer.md` · **Modell:** claude-sonnet-5-5 · **Datum:** 2026-12-02

**Eingangs-Kontext:**

- [ADR-0034](../plan/adr/0034-release-bei-tag-push-image-binaries-homebrew.md), [ADR-0036](../plan/adr/0036-release-baut-jede-plattform-nativ-ohne-qemu.md), `SPEC-218` Nr. 5 bis 7, 11; `LH-RB-03`
- `AGENTS.md` (Hard Rules, besonders §3.7, §3.10, §3.15)
- gelesen: `release-veroeffentlichen.sh`, `release-github.sh`, `release-lib.sh`, `release-bild-push.sh`, `release-vorpruefung.sh`, `homebrew-formel-fuellen.sh`, `tap-nachzug.sh`, `.github/workflows/release.yml`, `packaging/homebrew-tap/`, `docs/maintainer/releasing.md`; der Log des Laufs 46932751971 (`gh run view --log`, 2789 Zeilen); die Vergleichsquellen `d-check/.github/workflows/release.yml`, `d-check/tools/image-verify-published.sh`, `u-boot/.github/workflows/publish.yml`.
- Läufe: `bash -n` auf alle Release-Skripte (grün); die Formatierung der Plattformliste (`grep -c`, `awk`, Regex) unter `set -euo pipefail` ohne Docker nachgespielt. Ein Container-Lauf mit dem buildx der Runner-Zeit wurde von der Berechtigungsschicht abgelehnt und nicht umgangen; Befund F-2 bleibt deshalb Lesebefund.

Kein HIGH. Kein Blocker vor `rc.3`, den das Lesen zeigt. Die Befunde sind aus dem Lesen und dem Log; ein echter Lauf bleibt der einzige Beleg für die Schritte ab Docker Hub.

## Was der Log von rc.2 real belegt (Grundlage der Antworten)

- Anmeldung an `ghcr.io` und an Docker Hub (`docker login docker.io`, zwei Warnungen, kein Rot) vor allen anderen Schritten.
- `index_digest` auf einem nicht vorhandenen `ghcr.io`-Tag liefert Exit 1 („nicht gefunden“): die Push-Jobs und `veroeffentlichen` liefen danach weiter, der Tag wurde angelegt.
- Vor dem Tag: `docker pull --platform` je Plattform auf die zwei Einzel-Digests (verschiedene Digests, kein Konflikt), `docker create`/`cp`, Label, `cmp` gegen die Binaries dieses Laufs (beide Plattformen grün), `imagetools create --dry-run`, `pruefe_index` (`grep -q` hinter `tr` unter `pipefail`, bei dieser Größe kein SIGPIPE), `imagetools create -t`, `index_digest` auf dem neuen Tag.
- `make release-binaries` in `veroeffentlichen` (107,7 s) vor der Anmeldung, `SHA256SUMS` im Format von `sha256sum`.
- `bau-arm64` und `push-arm64` auf `ubuntu-24.04-arm` grün, Neustarttest arm64 grün (`test-image: grün`); die Aussage „gemeldet, der Lauf ist hier nicht gelesen“ in `releasing.md` und `SPEC-218` Nr. 11 g ist damit durch den Log belegt.
- Der Index-Digest `59ddc66f…` ist der, den der zweite Pull verweigerte; die Ursache („cannot overwrite digest“ beim zweiten Pull desselben Index-Digests) passt zum Fix: der neue Pfad zieht den Index nie.

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Zwischen dem Setzen des `ghcr.io`-Tags und der Docker-Hub-Kopie liegt kein Beleg, dass das Token auf Docker Hub schreiben darf; die Vorprüfung belegt allein die Anmeldung. Ist das Token ein Lesetoken, steht `ghcr.io` auf `rc.3` und Docker Hub und GitHub-Release fehlen, wie bei `rc.2`. Der Lauf ist dann über „Wiederholung“ fortsetzbar (derselbe Tag, derselbe Skriptstand), `rc.3` ist nur verbraucht, wenn der Fehler im Skript liegt. | `AGENTS.md` §3.15 (akzeptiertes Negativ nennt Grund und Folge); `SPEC-218` Nr. 11 f nennt Grund und Folge, aber nicht das Maß der Klasse (n von m) und nicht, dass der Probelauf nicht schreibt | `harness/vertraege/SPEC-218-release.md` · `Schreibrecht auf Docker Hub:* die Vorprüfung belegt allein die Anmeldung` | nein — erst der Lauf des Tags schreibt auf Docker Hub | Zusage ohne Fänger, Schreibrecht erst im Tag-Lauf |
| F-2 | MEDIUM | Die Änderung selbst (`index_plattformen`: `imagetools inspect --format '{{range .Manifest.Manifests}}…'` gegen `ghcr.io`) ist gegen eine Wegwerf-Registry mit buildx 0.39.1 gesehen, nicht gegen `ghcr.io` und nicht mit dem buildx des Runners; `SPEC-218` Nr. 11 m führt sie nicht unter „nie gegen eine echte Registry gelaufen“. Der Log nennt die buildx-Version des Runners nicht (die `0.19.0` in der Ausgabe von `docker version` ist `docker-init`). Dieselbe Vorlage läuft real in `d-check/tools/image-verify-published.sh`, dort aber nach `setup-buildx-action` mit gepinnter Version; `veroeffentlichen` nutzt das vorinstallierte buildx. Liefert die Vorlage dort etwas anderes (leer, Fehler), ist der Lauf nach dem Setzen des Tags rot, und eine Wiederholung liest dieselbe Stelle noch einmal: `rc.3` verbraucht. Das Risiko ist klein (gleiche Vorlage, lokal und in `d-check` grün), der Beleg fehlt. | `AGENTS.md` §3.10 (Weg ohne Lauf gegen die echte Registry), `SPEC-218` Nr. 11 m | `tools/harness/release-veroeffentlichen.sh` · `index_plattformen() {` und `harness/vertraege/SPEC-218-release.md` · `*Nie gegen eine echte Registry gelaufen* sind weiter` | nein | Geänderter Lesepfad nicht in der Liste der ungesehenen Wege |
| F-3 | LOW | Der Vertrag sagt, `concurrency` (Nr. 3 c) halte einen zweiten Lauf desselben Tags zurück; `release.yml` führt kein `concurrency:`, und Nr. 3 c handelt von Runnern. Zwei gleichzeitige Läufe desselben Tags (Wiederholung während der erste läuft) würden um Tag und Release laufen. Die Stelle steht nicht im Diff (Nr. 11 j), `rc.3` trifft sie nur bei einem Doppelstart. | `AGENTS.md` §3.11 (Text sagt mehr zu, als der Code trägt) | `harness/vertraege/SPEC-218-release.md` · `hält einen zweiten Lauf desselben Tags zurück` | ja — `grep concurrency .github/workflows/release.yml` ist leer | Satz breiter als der Code |
| F-4 | LOW | Die Wiederholung im Job `veroeffentlichen` (Zweig `gegenprobe` ohne `gleich`: je Plattform ein Pull eines eigenen Digests, danach Hub und Release) ist der Weg, den ein Rot auf Docker Hub oder bei GitHub erzwingt; er ist gegen keine echte Registry gelaufen, und die Wegwerf-Registry sah ihn nur in der Hälfte `index_plattformen`. Er teilt Pull-Aufruf und Digests mit dem frischen Weg (real grün), ein eigener Fänger steht nicht in Nr. 11. | `AGENTS.md` §3.15 | `tools/harness/release-veroeffentlichen.sh` · `Sonst (Wiederholung) wird jedes Plattform-Manifest einzeln geprüft` | nein | Wiederholungspfad ohne Beleg |
| F-5 | INFO | Wortlaut von Docker Hub für einen nicht vorhandenen Tag: `index_digest` erkennt `not found`/`manifest unknown`/`404`/`name unknown`. Der Text „<Referenz>: not found“ stammt aus dem Auflöser, den `ghcr.io` im Log von `rc.2` bereits mit Exit 1 bediente; für ein vorhandenes Repository (laut `releasing.md` angelegt) ist derselbe Weg zu erwarten. Fehlte das Repository, käme ein Zugriffsfehler ohne dieses Wort: Exit 2, rot vor dem Schreiben. | `SPEC-218` Nr. 11 k | `tools/harness/release-lib.sh` · `grep -qiE 'manifest unknown\|not found\|404\|name unknown'` | nein | Wortlaut Docker Hub ungesehen |
| F-6 | INFO | Die Kopie nach Docker Hub (`imagetools create -t docker.io/pt9912/odata-recorder:<Tag> ghcr.io/…@<Index>`) gleicht der real laufenden in `d-check` (ein Quell-Index, Tags, danach Digest aus beiden Registries gelesen); `docker login docker.io` landet unter dem Schlüssel von Docker Hub. Unterschied: dort ist die Quelle ein Index aus `docker build`, hier einer aus `imagetools create` zweier Images; beide sind OCI-Indizes ohne Attestierungen (`--provenance=false`), die Kopie behält den Index unverändert. Gleicher Digest ist zu erwarten, bewiesen ist er hier nicht; ein Unterschied wäre ein Rot nach dem Hub-Tag. | `SPEC-218` Nr. 6 b | `tools/harness/release-veroeffentlichen.sh` · `setze_tag "$HUB_IMAGE" "$tag" "$digest"` | nein | Digest-Gleichheit nach Kopie ungesehen |
| F-7 | INFO | `release-github.sh`: `gh release view` mit `GH_REPO`, `gh release create` mit `--verify-tag`, `--notes-file`, `--prerelease` bei Vorabversion, fünf Assets mit den Namen aus `SHA256SUMS`; `contents: write` am Job, `GH_TOKEN` im Schritt; die Notiz `v1.0.0-rc.3.md` liegt in `main` (`5c58bad2`) und fehlt auf dem Zweig, der Merge ist ohne Konflikt (`git merge-tree`). Zwei Randformen ungesehen: ein Teil-Lauf von `gh release create` (Entwurf bleibt) macht `gh release view` beim nächsten Lauf nicht fündig, und eine Einstellung „unveränderliche Releases“ des Repos ändert das Anlegen mit Assets. Beides ist nur im Lauf zu sehen. | `SPEC-218` Nr. 6 c, 7 b | `tools/harness/release-github.sh` · `gh release create "$tag" "${files[@]}" "${flags[@]}"` | nein | Release-Anlage ungesehen |
| F-8 | INFO | Bei `rc` bleiben `tap` und `rauchprobe` übersprungen: beide tragen `if: github.event_name == 'push' && needs.vorpruefung.outputs.stabil == 'true'`, `rauchprobe` braucht `tap`; `release-github.sh` füllt die Formel nur bei `stabil`. Ein `rc` berührt weder Tap noch macOS. Für `v1.0.0` später: Formel (`url`, vier Digests) und `tap-nachzug.sh` (`grep -c` und `grep -cF` lesen alles, kein SIGPIPE; `git status --porcelain` meldet die neue Datei) lesen sich schlüssig, sind aber nie gelaufen. | `SPEC-218` Nr. 6 d | `.github/workflows/release.yml` · `needs.vorpruefung.outputs.stabil == 'true'` | nein | rc berührt Tap nicht |

## Antworten auf die Schwerpunkte

1. **Docker-Hub-Kopie.** Aufbau gleich `d-check` (real): Anmeldung vorher im selben Job, Quelle `ghcr.io/…@<Index>` mit den Zugangsdaten von `ghcr.io`, Ziel mit Docker Hub; danach beide Digests per `inspect --format '{{.Manifest.Digest}}'` gelesen und verglichen (`ghcr`, `hub`; leer ist rot, `index_digest` liefert nie leer mit Exit 0). Offen: F-1, F-6.
2. **Existenzprüfung Docker Hub.** F-5. Eine Zeile der Schleife bleibt richtig, weil jeder andere Fehler Exit 2 und damit rot vor dem Schreiben ist (kein stilles „nicht vorhanden“).
3. **Wiederholungspfad und `rc.2`.** `rc.3` ist ein neuer Tag: `index_digest` auf `ghcr.io:v1.0.0-rc.3` liefert 1, die Push-Jobs und der frische Pfad laufen; die Einzel-Images von `rc.2` tragen andere Digests (Label `version` ist Teil des Images) und stören nicht. `latest` wird bei `rc` nirgends berührt. Der Wiederholungspfad von `rc.3` selbst: F-4.
4. **GitHub-Release.** F-7. Rechte, Token, Notizdatei, `--verify-tag` (Tag steht auf dem Remote, der Lauf ist durch den Tag-Push ausgelöst), `--prerelease` bei `rc`: stimmig; ungesehen.
5. **`tap` und `rauchprobe` bei `rc`.** F-8.
6. **Binary-Gleichheit, Namen, `SHA256SUMS`.** Die Namen `odata-recorder-<os>-<arch>` und `SHA256SUMS` (Format `sha256sum`, `$2` = Name) passen zu `release-github.sh`, `homebrew-formel-fuellen.sh` und `tap-nachzug.sh`; der Bau vor der Anmeldung ist im Log belegt, der `cmp` gegen das native arm64-Image beider Plattformen ebenfalls.
7. **`set -e`/`pipefail`.** `grep -c . || true` (Zahl 0 bei leerer Liste, getestet), `awk` und `[[ =~ ]]` ohne Pipe-Kopf; `printf | tr | grep -q` in `pruefe_index` ist das einzige SIGPIPE-Risiko, im Log bei dieser Größe grün (so auch `SPEC-218` Nr. 11 k). `grep -qxF … <<<` ohne Pipe. `local rc=0` in `setze_tag` verdeckt das globale `rc`, ohne Folge.
8. **Ausgabeformate.** `{{.Manifest.Digest}}` real (`rc.2`); `{{range .Manifest.Manifests}}{{.Platform.OS}}/{{.Platform.Architecture}} {{.Digest}}` real in `d-check`, hier nicht: F-2. Attestierungs-Einträge ohne Plattform entstehen nicht (`--provenance=false --sbom=false`, `n` wäre sonst 3).

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `tools/harness/release-veroeffentlichen.sh` (Diff) | geprüft; Befunde F-2, F-4, F-6 |
| `tools/harness/release-lib.sh` (`index_digest`, `anmelden`, `rot`, `stand`) | geprüft, ohne Befund außer F-5 |
| `tools/harness/release-github.sh` | geprüft; F-7 |
| `tools/harness/release-bild-push.sh`, `release-vorpruefung.sh` | geprüft, ohne Befund |
| `tools/harness/homebrew-formel-fuellen.sh`, `tap-nachzug.sh` | geprüft, ohne Befund (nicht im Weg von `rc`) |
| `.github/workflows/release.yml` (Jobs `veroeffentlichen`, `tap`, `rauchprobe`) | geprüft; F-3, F-8; Rechte je Job, Geheimnisse nur über `env:`, Reihenfolge `needs` ohne Befund |
| `packaging/` | geprüft, ohne Befund |
| `docs/maintainer/releasing.md`, `harness/vertraege/SPEC-218-release.md` (Diff) | geprüft; F-3 (nicht im Diff), sonst Sätze gleich dem Code |

## Summary

Kein HIGH: nach dem Lesen und dem Log von `rc.2` verbraucht kein Schritt vor Docker Hub `rc.3`; die Schritte vor dem Tag sind real belegt, der Index wird nicht mehr gezogen. Zwei MEDIUM nennen, was `rc.3` kosten kann: ein Docker-Hub-Token ohne Schreibrecht (F-1, fortsetzbar durch Wiederholung) und der geänderte Lesepfad des Index auf dem Runner-buildx (F-2, würde nach dem Setzen des Tags rot, in der Wiederholung dasselbe). Alles andere nach der Index-Prüfung (Hub-Kopie, GitHub-Release) läuft zum ersten Mal und ist in F-4 bis F-7 benannt, ohne dass das Lesen einen Fehler zeigt.
