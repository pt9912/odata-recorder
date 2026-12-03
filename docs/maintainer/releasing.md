# Release — Ablauf für Maintainer

**Art dieses Dokuments:** Betriebs-Dokument für Maintainer (Rang 6 der Source Precedence, [`harness/README.md`](../../harness/README.md)). Es ist der Ablauf eines Release: was einmal eingerichtet ist, was der Release-Commit erfüllt und wie der Lauf geht. Ein Release braucht keine Welle und keinen Slice; diese Checkliste ist seine DoD. Widerspricht das Dokument einer höheren Quelle, gewinnt die Quelle. Die Kanäle hat der User am 2026-12-02 entschieden ([Offene Entscheidungen](../plan/planning/README.md#frühere-liste-offener-entscheidungen), Nr. 60 bis 63); Ausgestaltung in [ADR-0034](../plan/adr/0034-release-bei-tag-push-image-binaries-homebrew.md) und [ADR-0035](../plan/adr/0035-release-vorpruefung-als-shell-ohne-programm-und-gate.md), der Vertrag des Workflows in [`SPEC-218`](../../harness/vertraege/SPEC-218-release.md).

**Stand:** Der Workflow `release` liegt in `.github/workflows/release.yml` (Liefer-Vorgang: [slice-release-workflow](../plan/planning/done/slice-release-workflow.md)). Der Probelauf ist grün ([46917722529](https://github.com/pt9912/odata-recorder/actions/runs/46917722529), 2026-12-02, auf `aa4f7b1a`); er deckt `make gates` nicht ab (`SPEC-218` Nr. 9). Der Tag `v1.0.0-rc.1` ist verbraucht: sein Lauf ([46918101309](https://github.com/pt9912/odata-recorder/actions/runs/46918101309)) war rot in `make gates`, weil die Prüfung des Handbuchs die Version `dev` hält und `VERSION` aus dem Tag eine andere nannte; vor dem ersten Push, nichts ist veröffentlicht. Der Fix steht in `main` (`make gates` läuft im Release ohne `VERSION`, [ADR-0034](../plan/adr/0034-release-bei-tag-push-image-binaries-homebrew.md)). Lehre: ein grüner Probelauf belegt `make gates` nicht, und ein Tag wird nie verschoben. Auch `v1.0.0-rc.2` ist verbraucht ([Lauf 46932751971](https://github.com/pt9912/odata-recorder/actions/runs/46932751971)): Vorprüfung, beide Bau- und beide Push-Jobs grün, `veroeffentlichen` rot nach dem Anlegen des Index. Index und Einzel-Images stehen auf `ghcr.io`, Docker Hub und GitHub-Release fehlen (halb veröffentlicht, `SPEC-218` Nr. 11 m); der Grund war ein zweiter Pull desselben Index-Digests unter einer anderen Plattform. Der Fix steht im Skript `release-veroeffentlichen.sh`; der nächste Tag ist `v1.0.0-rc.3`. Lehre: ein Weg, den kein Lauf gegen die echte Registry gesehen hat, ist ungeprüft, auch wenn die Teile davor grün waren. Ein Release als Ganzes ist nicht erschienen. Die Shell des Laufs hat keinen Test in `make gates` (`SPEC-218` Nr. 11 a). QEMU entfällt ([ADR-0036](../plan/adr/0036-release-baut-jede-plattform-nativ-ohne-qemu.md)): `linux/arm64` wird nativ auf dem Runner `ubuntu-24.04-arm` gebaut und getestet. Dieser Job ist nie gelaufen, ob das Repo den Runner zugeteilt bekommt, ist ungeprüft; der neue Probelauf fährt ihn bis einschließlich Neustarttest mit und belegt vor dem Tag das Runner-Angebot und den nativen Test, nicht die Gleichheit des arm64-Binary mit der quer übersetzten Release-Datei: sie zeigt sich erst im Lauf des Tags, und eine Abweichung kostet dann eine weitere Versionsnummer (`rc.3`; `SPEC-218` Nr. 9, 11 c, 11 g). Ein nicht zugeteilter Runner lässt den Job in der Warteschlange stehen; veröffentlicht wird nichts. `latest` rückt bei jedem stabilen Lauf, auch bei der Wiederholung eines älteren Tags (Nr. 7 c). `v1.0.0-rc.3` ist vollständig durch ([Lauf 47027484269](https://github.com/pt9912/odata-recorder/actions/runs/47027484269)): alle Jobs grün, Index (`linux/amd64`, `linux/arm64`) auf `ghcr.io` und Docker Hub mit gleichem Digest, GitHub-Release als Vorabversion mit vier Binaries und `SHA256SUMS`, anonymer Pull von `ghcr.io`; Tap und Rauchprobe sind bei einer Vorabversion übersprungen und nie gelaufen.

## Kanäle

| Kanal | Adresse | Wann |
|---|---|---|
| Image (Index `linux/amd64`, `linux/arm64`) | `ghcr.io/pt9912/odata-recorder:vX.Y.Z` | jeder Tag; `latest` nur bei stabilem Tag |
| Image, Kopie desselben Index | `docker.io/pt9912/odata-recorder:vX.Y.Z` | wie oben; gleicher Index-Digest |
| GitHub-Release mit Notiz, Binaries (`linux`, `darwin`, je `amd64`, `arm64`) und `SHA256SUMS` | Release am Tag `vX.Y.Z` | jeder Tag; mit Vorabteil als Vorabversion |
| Homebrew | Tap `pt9912/homebrew-odata-recorder`, `brew install pt9912/odata-recorder/odata-recorder` | nur stabiler Tag |

Wer das Image in einer Pipeline nutzt, pinnt den Index-Digest aus dem Text des Release, nicht `latest`.

## Einmalige Einrichtung

Eingerichtet, vom User am 2026-12-02 gemeldet, nicht geprüft:

- [x] **Tap-Repo** [`pt9912/homebrew-odata-recorder`](https://github.com/pt9912/homebrew-odata-recorder); Tap `pt9912/odata-recorder`. Die Formel schreibt der Job `tap`; die README überträgt der Maintainer einmal von Hand aus der Vorlage, die mit dem Workflow kommt (`SPEC-218` Nr. 13).
- [x] **Docker-Hub-Repository** [`pt9912/odata-recorder`](https://hub.docker.com/r/pt9912/odata-recorder).
- [x] **Geheimnisse** im Repo `pt9912/odata-recorder`: `DOCKERHUB_USERNAME`, `DOCKERHUB_TOKEN` (Access-Token, nicht das Passwort), `HOMEBREW_TAP_GITHUB_TOKEN` (Schreibrecht auf das Tap-Repo). Kein Lauf liest oder nennt ihre Werte.

Ob die Rechte der Tokens genügen und ob sie noch gelten, zeigt erst der Probelauf. Läuft ein Token ab, wird die Vorprüfung rot, bevor etwas veröffentlicht ist; dann das Token erneuern und das Geheimnis ersetzen.

Nach der Lieferung des Workflows, einmal:

- [x] **Probelauf mit arm64-Job** (nach dem Umbau, vor `rc.2`): `gh workflow run release` (ohne Tag). Zusätzlich zum Lauf darunter fährt er den Job `bau-arm64` (Runner, Builder, Neustarttest `linux/arm64`). Grün am 2026-12-02, Lauf [46928441785](https://github.com/pt9912/odata-recorder/actions/runs/46928441785); `bau-arm64` und `push-arm64` sind in `rc.2` und `rc.3` real gelaufen.
- [x] **Probelauf** (Stand vor dem Umbau, ohne arm64-Job): `gh workflow run release` (ohne Tag). Er prüft die drei Geheimnisse, beide Anmeldungen und das Schreibrecht auf den Tap und veröffentlicht nichts (`SPEC-218` Nr. 9). Grün am 2026-12-02, Lauf [46917722529](https://github.com/pt9912/odata-recorder/actions/runs/46917722529) auf `aa4f7b1a`; die Adresse steht in der Release-Notiz.
- [x] **`ghcr.io`, Sichtbarkeit:** gesetzt; der anonyme Pull von `v1.0.0-rc.3` geht. Das Paket wird nach dem ersten Push von Hand auf *public* gesetzt (Package settings, *Change visibility*, *Public*; einmal je Paket). Einen Endpunkt der REST-API, der die Sichtbarkeit ändert, kennt dieser Stand nicht (nicht belegt). Prüfung per anonymem `docker pull ghcr.io/pt9912/odata-recorder:<Tag>` prüfen, ohne Anmeldung; sonst gelingt der Pull nur mit Anmeldung. Voraussetzung der Verbindung mit dem Repo ist das Image-Label `org.opencontainers.image.source` (`SPEC-218` Nr. 5 f; die Stufe `image` trägt es, `SPEC-322` nennt es).
- [ ] **Optional:** eine Regel des Repos, die Tags `v*` nur dem Admin erlaubt.

Kurzbeschreibung und Übersicht der Docker-Hub-Seite liegen in [`packaging/dockerhub/`](../../packaging/dockerhub/README.md) (ohne Versionsnummer); der Workflow `hub-description` setzt sie, getrennt vom Lauf `release` und ohne Wirkung auf ihn (`SPEC-218` Nr. 15). Er läuft bei jeder Änderung unter `packaging/dockerhub/` auf `main` und von Hand: *Actions* → *hub-description* → *Run workflow* (Zweig `main`). Er liest dieselben Geheimnisse `DOCKERHUB_USERNAME` und `DOCKERHUB_TOKEN`; das Token braucht Schreibrecht auf die Beschreibung (im Vorbild `d-check` scheiterte der Lauf an einem Token mit Scope *Read, Write* statt *Read, Write, Delete*).

- [ ] **Docker-Hub-Seite:** `hub-description` einmal von Hand fahren (der User gibt den Lauf frei, er schreibt nach außen) und die Seite ansehen. Grün heißt: Anmeldung, `PATCH` mit HTTP 200 und Gegenlesen der öffentlichen Seite gleich den Dateien. Ungeprüft bis dahin: jede Antwort der Hub-API und das Schreibrecht des Tokens (`SPEC-218` Nr. 11 p). Rot wegen des Scopes: Token mit dem Scope neu anlegen und das Geheimnis ersetzen, dann neu starten.

## Checkliste für den Release-Commit

Alle Punkte gelten für **einen** Commit, den Release-Commit. Ein offener Punkt verhindert das Release.

Stand für `v1.0.0` (Basis `main` ab `d0bf26db`; der Lasttest steht auf `d07bc22e`): abgehakt ist, was gelesen oder gefahren ist; ein offener Punkt sagt, was fehlt. Release-Commit ist der Commit der Notiz `v1.0.0` (erste Zeile `# odata-recorder v1.0.0`; die Notizen der `rc` bleiben unberührt). `rc.3` hat den Weg bis zum GitHub-Release gegen die echten Dienste belegt (Lauf 47027484269); Tap und Rauchprobe liefen dabei nicht. Lokal gesehen, nicht im Lauf: die Formel aus `rc.3` gefüllt (vier Digests gleich `SHA256SUMS`, Ruby-Syntax gültig), `brew install` und `brew test` unter Linux in einem lokalen Tap grün, der Nachzug (`tap-nachzug.sh`) gegen ein Bare-Repo. Das Füllen der Formel setzt seitdem `version` (ohne die Zeile läse Homebrew `64` aus dem Dateinamen, `brew test` wäre rot; [`SPEC-218`](../../harness/vertraege/SPEC-218-release.md) Nr. 11 n).

- [x] **Lastenheft `Accepted`:** Statuszeile von [`spec/lastenheft.md`](../../spec/lastenheft.md); ein Change Request seither steht dort in §7. Gelesen: `Accepted`, Version 1.0.0.
- [x] **Beleg je abnahmebindender Anforderung:** [Beleg-Stand zur Erstabnahme](../plan/planning/beleg-erstabnahme.md); seine Grenzen und Vorbehalte stehen in der Notiz. Auslesestand zu `951b1798`, spätere Merges dort genannt, nicht neu ausgelesen; allein der Lasttest ist auf `d07bc22e` nachgetragen. Seither änderten sich nur Release-Skripte und Workflow, kein Pfad einer gemessenen Antwort.
- [x] **Lasttest `abnahme`** (`LH-QA-01`): auf `d07bc22e` gefahren (2026-12-02): `mock` p95 31,213 ms, `replay` p95 10,897 ms, Ziel 100 ms; zwei getrennte Aufrufe, deshalb meldet das Werkzeug `abnahme=nein` (Grund `betriebsart`), kein Wert verfehlt das Ziel; Einzelheiten im Beleg-Stand. Ein Merge, der den Weg einer gemessenen Antwort ändert, macht die Zahl alt.
- [ ] **`make gates` grün** lokal auf dem Release-Commit (der Job `bau-amd64` des Laufs `release` fährt es noch einmal, ohne `VERSION`: das Handbuch hält die Ausgabe der Vorgabeversion `dev` fest). Offen: auf dem Release-Commit nicht gefahren; `rc.1` scheiterte an dieser Stelle.
- [x] **arm64 nativ (kein QEMU):** der Umbau auf den Runner `ubuntu-24.04-arm` ([ADR-0036](../plan/adr/0036-release-baut-jede-plattform-nativ-ohne-qemu.md)) ist in `main`; `bau-arm64` und `push-arm64` sind in `rc.2` und `rc.3` grün gelaufen.
- [x] **Vorabversion `rc.3` vollständig:** Lauf [47027484269](https://github.com/pt9912/odata-recorder/actions/runs/47027484269). Offen für `v1.0.0` bleiben die Wege allein des stabilen Tags: `latest` auf beiden Registries, GitHub-Release ohne Vorabkennzeichnung mit der Formel als Asset, Job `tap`, Rauchprobe auf `macos-15`.
- [ ] **Gegenproben aktuell:** `make gegenproben` meldet „Eingaben unverändert“ oder läuft grün; der Stempel `harness/gegenproben.stempel` gehört zum Release-Commit. Offen: auf dem Release-Commit nicht gefahren; der Stempel steht auf dem Stand davor.
- [ ] **CI grün** auf genau diesem Commit (Workflow `gates`, Push auf `main`, Lauf gelesen). Offen: grün ist der Lauf [46891343599](https://github.com/pt9912/odata-recorder/actions/runs/46891343599) auf `d07bc22e`, nicht auf dem Release-Commit; der Lauf auf `main` ab `9fadcb06` ist hier nicht gelesen.
- [x] **Carveouts:** kein Eintrag unter [`docs/plan/carveouts/`](../plan/carveouts/README.md) außerhalb von `done/` (gelesen: das Verzeichnis führt nur `done/` und die README); die Notiz nennt keinen.
- [x] **Release-Notiz** als Datei `docs/maintainer/release-notizen/vX.Y.Z.md`, erste Zeile genau `# odata-recorder vX.Y.Z`. Inhalt: Meilensteine und abgeschlossene Wellen aus der [Roadmap](../plan/planning/in-progress/roadmap.md), die Ergebnis-Notizen der seit dem letzten Release geschlossenen Wellen, Grenzen des Beleg-Stands, aktive Carveouts, und dass macOS über Homebrew geliefert, aber nicht zugesagt und nicht geprüft ist (`LH-RB-03` nennt Linux). <!-- d-check:ignore (Verzeichnis entsteht mit der ersten Notiz) -->

## Version

Semantic Versioning `X.Y.Z`, optional mit Vorabteil (`X.Y.Z-rc.1`). Der Tag heißt `vX.Y.Z`, ist annotiert und zeigt auf einen Commit in `main`; `VERSION` ist die Version ohne `v`.

Die Version kommt allein über die Make-Variable `VERSION` ins Binary: `make build`, `make image` und `make test-image` reichen sie als `--build-arg VERSION` an das `Dockerfile` (Fragmente [`harness/mk/go-gates.mk`](../../harness/mk/go-gates.mk) und [`harness/mk/image.mk`](../../harness/mk/image.mk)); die Stufe `build` setzt sie per `-ldflags -X main.version` und prüft sie mit `pruefung build`. Ohne Angabe ist sie `dev`. Eine Datei `VERSION` gibt es nicht. Das Binary nennt sie beim Kommando `version`. Im Lauf `release` kommt sie aus dem Tag, aber nur in Bau, Neustarttest `arm64` und Binaries; `make gates` läuft dort ohne sie. Der Probelauf fährt den Neustarttest `arm64` ohne Version.

## Ablauf

1. Checkliste für den Release-Commit abarbeiten; Notiz und Commit auf `main`.
2. Tag setzen: `git tag -a vX.Y.Z -m "odata-recorder vX.Y.Z" <Commit>`.
3. Push von `main` und Tag, nur auf Anweisung des Users. Der Push des Tags startet den Workflow `release`.
4. Lauf lesen: Vorprüfung, `make gates` und Neustarttest je Plattform nativ (`bau-amd64`, `bau-arm64`), Image je Plattform ohne Tag nach `ghcr.io` erst nach beiden (`push-*`), Veröffentlichung in der Reihenfolge `ghcr.io` (Index) → Docker Hub → GitHub-Release → Tap → Rauchprobe auf macOS (`SPEC-218` Nr. 4 bis 6). Das Job-Summary nennt den Index-Digest. Ein roter oder ausbleibender Lauf meldet sich nicht selbst; gelesen wird er hier.
5. Ist der Lauf rot vor dem ersten Push, ist nichts veröffentlicht: Ursache beheben, Lauf neu starten. Ist er danach rot, nennt die Meldung, was schon veröffentlicht ist (*Release unvollständig*); der neu gestartete Lauf setzt fort, ohne Veröffentlichtes zu überschreiben (`SPEC-218` Nr. 7). Ein Tag wird nie verschoben; eine Korrektur ist eine neue Version. Scheitern Docker Hub oder das GitHub-Release an Token oder Rechten (Einstellung, kein Skriptfehler), wird das behoben und **derselbe Tag** wiederholt (Re-run des Laufs); ein neuer Tag ist nur bei einem Fehler im Skript oder im Workflow nötig, weil ein Re-run den Stand des getaggten Commits nutzt.

**Stabiler Tag `v1.0.0`:** Er fährt zusätzlich zu `rc.3` `latest` auf beiden Registries, das GitHub-Release ohne Vorabkennzeichnung samt Formel als Asset, den Job `tap` (Push nach `pt9912/homebrew-odata-recorder`) und die Rauchprobe (`brew tap pt9912/odata-recorder`, `brew trust pt9912/odata-recorder`, `brew install odata-recorder`, `odata-recorder version` gleich `odata-recorder 1.0.0`) auf `macos-15`. `v1.0.0` ist vollständig erschienen (Lauf [47038769912](https://github.com/pt9912/odata-recorder/actions/runs/47038769912)); allein die Rauchprobe war rot, weil der Lauf des Tags den Tap nicht freigab und Homebrew die Formel eines nicht freigegebenen Tap ablehnt. Der Tag bleibt; ein Re-run dieses Laufs nutzt den Workflow des Tags und bliebe rot. Die Freigabe vor dem Install steht erst ab dem nächsten stabilen Tag im Lauf; ob sie auf `macos-15` greift, belegt allein dessen Rauchprobe. Scheitern `tap` oder `rauchprobe` nach der Veröffentlichung von Image und Release, ist das Release erschienen: dann Ursache beheben und denselben Tag wiederholen (Re-run des Laufs; er setzt fort und überschreibt nichts), kein neuer Tag. Ein neuer Tag ist nur bei einem Fehler im Skript oder im Workflow nötig, der im getaggten Stand liegt.

Checkliste vor dem Tag `v1.0.0`:

- [ ] Notiz [`v1.0.0.md`](release-notizen/v1.0.0.md) im Release-Commit, erste Zeile `# odata-recorder v1.0.0`.
- [ ] `make gates` grün auf dem Release-Commit; `make gegenproben` und der Stempel zum Commit; CI auf `main` grün auf genau diesem Commit.
- [ ] `HOMEBREW_TAP_GITHUB_TOKEN` gilt noch (der Probelauf `gh workflow run release` prüft das Schreibrecht und veröffentlicht nichts).
- [ ] Nach dem Lauf: `latest` auf `ghcr.io` und Docker Hub zeigt auf den Digest von `v1.0.0`; im Tap steht `Formula/odata-recorder.rb` mit `version "1.0.0"`; das Release ist nicht als Vorabversion gekennzeichnet; die Rauchprobe ist grün.

## Was ein Release nicht tut

- Kein Push von Commit oder Tag ohne Anweisung des Users.
- Keine Lockerung eines Gates und kein Übergehen einer roten Prüfung ([`AGENTS.md`](../../AGENTS.md) §3.6); ein rotes Gate verhindert das Release.
- Keine Änderung am Lastenheft außer über einen Change Request (dort §7).
- Kein Bau mit Netz außer der Stufe `deps`; Image und Binaries entstehen über `make`, Netz brauchen allein der Bezug der Images und die Veröffentlichung.
- Kein Geheimnis im Repo; die drei Geheimnisse liegen allein in den Einstellungen des Repos auf GitHub.
