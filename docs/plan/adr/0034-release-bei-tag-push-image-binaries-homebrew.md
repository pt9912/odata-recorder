# ADR-0034: Release bei Tag-Push: ein eigener Workflow prüft und veröffentlicht Image (ghcr.io, Docker Hub), Binaries und Homebrew-Formel

**Status:** Accepted

**Datum:** 2026-12-02

**Autor:** pt9912

**Bezug:** [`LH-RB-03`](../../../spec/lastenheft.md#lh-rb-03--lokale-entwicklungsumgebung), [`LH-QA-06`](../../../spec/lastenheft.md#lh-qa-06--portabilität-und-reproduzierbarkeit), [ADR-0001](0001-implementierungssprache-go.md), [ADR-0006](0006-sqlite-bibliothek-ohne-native-abhaengigkeit.md)

**Schärft:** [`SPEC-218`](../../../harness/vertraege/SPEC-218-release.md) (neu), [`SPEC-217`](../../../harness/vertraege/SPEC-217-ci.md) Nr. 1, 2 und 10 c, [`SPEC-322`](../../../spec/spezifikation.md#spec-322--laufzeit-image-inhalt-nutzer-datenverzeichnis-start-und-stopp) und [`SPEC-323`](../../../harness/vertraege/SPEC-323-test-image.md) (Plattform des Index)

**Regeln:** Baseline-Regelwerk `modul-04-adrs.md` §Ziel-Form: ADR (MADR).

---

## Kontext

Das Lastenheft ist seit 1.0.0 `Accepted`; ein Release ist nicht erschienen, und kein Ziel lädt etwas hoch ([Release-Ablauf](../../maintainer/releasing.md)).
Am 2026-12-02 hat der User die Fragen zum Release beantwortet ([Offene Entscheidungen](../planning/README.md#frühere-liste-offener-entscheidungen), Nr. 60 bis 63): Semantic Versioning; Tag `vX.Y.Z`, annotiert, `VERSION` ohne `v`; GitHub-Release am Tag mit der Notiz als Text, aus Roadmap und Ergebnis-Notizen der Wellen; das Image auf `ghcr.io` und Docker Hub nach dem Vorbild des Repos `d-check`, dazu Homebrew nach dem Vorbild des Repos `u-boot`.
Die Kanäle sind damit entschieden; diese ADR hält die technische Ausgestaltung fest.

`SPEC-217` Nr. 1 verlangt eine ADR, bevor eine CI Schreibrechte, Geheimnisse oder eine Veröffentlichung bekommt; der Workflow `gates` hat keines davon und behält das.
Annahmen, mit denen die Entscheidung kippt: das Binary bleibt statisch und ohne cgo übersetzbar ([ADR-0006](0006-sqlite-bibliothek-ohne-native-abhaengigkeit.md)), zwei Bauten desselben Standes ergeben ein byte-gleiches Binary (`LH-RB-03`, `SPEC-323` Nr. 3), und das Repo ist öffentlich auf GitHub.

Die Vorbilder unterscheiden sich in drei Punkten, die hier entschieden werden: `d-check` spiegelt nach Docker Hub erst nach dem Push auf `ghcr.io` und bricht dann ab, `u-boot` überspringt den Tap ohne Geheimnis mit einer Warnung; beide setzen den Text auf Docker Hub über eine fremde Aktion, die das Token erhält.

## Entscheidung

Ein **eigener Workflow `release`**, ausgelöst allein durch den Push eines Tags `v*`, prüft den Stand, baut und veröffentlicht in einer festen Reihenfolge; der Workflow `gates` bleibt unverändert ohne Schreibrecht und ohne Geheimnis.

1. **Vorprüfung vor jeder Veröffentlichung.** Der Tag ist SemVer `vX.Y.Z` mit optionalem Vorabteil (`-rc.1`), ohne `+`; er ist annotiert und zeigt auf einen Commit in `main`; die Release-Notiz liegt im getaggten Stand als Datei; jedes Geheimnis, das der Lauf braucht, ist gesetzt und wirkt (Anmeldung an beiden Registries, Schreibrecht auf den Tap). Fehlt eines, endet der Lauf rot, bevor irgendetwas veröffentlicht ist.
2. **Prüfen vor Bauen.** Der Lauf fährt `make gates` mit `VERSION` aus dem Tag; rot heißt kein Release.
3. **Image als Index für `linux/amd64` und `linux/arm64`**, per Cross-Compile gebaut. Für `arm64` registriert der Lauf QEMU (`binfmt`, Image per Digest), damit `pruefung build` das Binary ausführt und der Neustarttest (`SPEC-323`) auch auf `arm64` läuft. Der Grund für den zweiten Lauf: die SQLite-Bibliothek trägt je Plattform eigenen übersetzten Code.
4. **Binaries** für `linux` und `darwin`, je `amd64` und `arm64`, als Assets des GitHub-Release mit einer `SHA256SUMS`; die Linux-Binaries sind byte-gleich denen im Image. Windows gibt es nicht (Homebrew trägt es nicht, das Lastenheft nennt Linux).
5. **Reihenfolge der Veröffentlichung:** `ghcr.io/pt9912/odata-recorder` (Index erst ohne Tag, Gegenprobe der Binaries am gepushten Index, dann `vX.Y.Z` und bei stabilem Tag `latest`) → Docker Hub `pt9912/odata-recorder` (vom User am 2026-12-02 angelegt) als Kopie desselben Index, gleicher Index-Digest aus beiden Registries gelesen → GitHub-Release mit Notiz, Index-Digest und Assets → Homebrew-Formel in das Tap-Repo `pt9912/homebrew-odata-recorder` (vom User am 2026-12-02 angelegt; Tap `pt9912/odata-recorder`, Installation `brew install pt9912/odata-recorder/odata-recorder`; nur stabile Tags) → Rauchprobe der Installation auf einem macOS-Runner. Jeder Abbruch nach dem ersten Push nennt, was schon veröffentlicht ist; ein Lauf darf wiederholt werden und setzt an veröffentlichten Ständen fort, statt sie zu überschreiben.
6. **Geheimnisse** `DOCKERHUB_USERNAME`, `DOCKERHUB_TOKEN` und `HOMEBREW_TAP_GITHUB_TOKEN` in den Einstellungen des Repos; `ghcr.io` nutzt das Token des Laufs. Geheimnisse erreichen einen Schritt allein über seine Umgebung.
7. **Eine fremde Aktion: `actions/checkout`**, gepinnt wie im Workflow `gates`. QEMU, Builder, Anmeldungen, Push und Release laufen als Aufrufe von `docker`, `git` und `gh` über `make`-Ziele und Skripte des Repos; die Images darin sind per Digest gepinnt. `make workflow-check` hält die Pins auch dieser Datei.
8. **Nicht Teil:** der Text der Seite auf Docker Hub (Quelle unter `packaging/dockerhub/`, der Maintainer setzt ihn von Hand), ein Prüflauf nach Schwachstellen der veröffentlichten Images, Pakete `.deb` und `.rpm`, eine Einreichung bei Homebrew-Core.

Die Einzelregeln, Randformen und Meldungen stehen in [`SPEC-218`](../../../harness/vertraege/SPEC-218-release.md).

**Status `Accepted` ohne eigene Antwort des Users auf diese Datei:** Kanäle, Schema, Tag und Ort der Notiz sind seine Antworten vom 2026-12-02; was hier darüber hinaus steht, ist die Ausführung innerhalb dieses Rahmens, ändert keine angenommene ADR und senkt keine Schwelle. Widerspricht der User einer Einzelheit, entsteht eine Folge-ADR.

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — die Vorbilder unverändert übernehmen (Spiegel nach dem Push mit Abbruch, Tap ohne Geheimnis übersprungen, fremde Aktionen für QEMU, Builder, Anmeldung und Text auf Docker Hub) | erprobt in zwei Repos desselben Owners | ein fehlendes Geheimnis fällt erst nach dem ersten Push auf; der Tap fehlt still, obwohl der User ihn als Kanal gewählt hat; vier weitere fremde Aktionen, eine davon mit dem Token von Docker Hub |
| **B — eigener Workflow, Vorprüfung aller Geheimnisse vor dem ersten Push, nur `actions/checkout` als fremde Aktion, Neustarttest je Plattform (gewählt)** | ein unvollständiges Release entsteht nur durch einen Fehler während der Veröffentlichung, nicht durch Einrichtung; kleinste Fläche für fremden Code mit Geheimnissen; jede Plattform des Index ist vor dem Tag ausgeführt | mehr eigene Skripte; der Lauf dauert länger (`make gates` und ein Neustarttest unter Emulation) |
| C — Release als Schritt im Workflow `gates` | eine Datei weniger | der Workflow für jeden Push bekäme Schreibrechte und Geheimnisse; `SPEC-217` Nr. 2 b verbietet beides |
| D — Release von Hand vom Rechner des Maintainers | kein Workflow, kein Geheimnis bei GitHub | Zugangsdaten auf dem Host, Bau außerhalb einer frischen Umgebung, keine Spur im Repo; widerspricht dem Docker-basierten Bau von `LH-RB-03` nicht, aber der Reproduzierbarkeit des Vorgangs |
| E — nur `amd64` | kein QEMU, kürzerer Lauf | Nutzer auf `arm64` (Apple-Rechner unter Docker, Server mit ARM) liefen in Emulation; Homebrew auf `arm64` bekäme ein Binary ohne Image-Gegenstück |
| F — nichts tun | kein Aufwand | die Antworten des Users blieben ohne Träger |

## Konsequenzen

- Positiv: Ein Tag ergibt Image, Binaries, Prüfsummen, Formel und Release in einem Lauf; das veröffentlichte Linux-Binary ist das geprüfte.
- Positiv: Ein Lauf ohne Einrichtung endet, bevor etwas veröffentlicht ist; wiederholt wird ohne Überschreiben.
- Negativ: Die Darwin-Binaries führt vor der Veröffentlichung nichts aus; die Rauchprobe auf macOS läuft danach und kann ein Release nur als fehlerhaft melden, nicht zurückhalten. Akzeptiert: das Lastenheft sagt macOS nicht zu; die Folge steht in der Notiz.
- Negativ: Der Neustarttest unter QEMU ist langsam und hängt an der Emulation; eine Abweichung, die erst auf echter ARM-Hardware erscheint, bleibt ungeprüft.
- Negativ: Zwei Repos (Tap und Docker Hub) und drei Geheimnisse sind von Hand einzurichten (nach Meldung des Users am 2026-12-02 eingerichtet) und laufen mit den Tokens ab; ihre Prüfung vor dem Tag leistet ein Probelauf ohne Veröffentlichung.
- Negativ: Der Text der Docker-Hub-Seite wird nicht mit jedem Release gesetzt; er nennt deshalb keine Version.
- Folgepflicht: Lieferung nach `SPEC-218` in zwei Arbeitspaketen der Gate-Kette (Image und Release; Binaries und Homebrew), der Nachzug von `SPEC-217`, `SPEC-322` und `SPEC-323`, die Einrichtung durch den Maintainer nach dem Release-Ablauf.

## Fitness Function (falls maschinell prüfbar)

| Tooling | Regel | Make-Target |
|---|---|---|
| `d-check` (Modul `workflows`) | jedes fremde `uses:` auch in der Datei `release` auf voller SHA mit Kommentar | `make workflow-check` |
| Tests des Programms für Tag, Formel und Prüfsummen (`SPEC-218`) | Vorprüfung und Formel brechen bei falschem Tag, fehlendem Digest oder fehlender Notiz vor dem Schreiben ab | `make gates` |

Die Reihenfolge der Veröffentlichung und das Verhalten nach einem Abbruch prüft allein ein Lauf gegen die echten Registries.

## Re-Evaluierungs-Trigger

Eine weitere Plattform oder ein weiterer Kanal (Paket, Registry); ein Bau, der cgo braucht; ein Release, das wegen eines Kanals nicht fertig wird, zweimal in Folge; die erste Meldung einer Schwachstelle in einem veröffentlichten Image.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-12-02 | Accepted | Antworten des Users zu Nr. 60 bis 63 der offenen Entscheidungen; Ausgestaltung durch den Architect |

Nach `Accepted` wird diese Datei **nicht mehr inhaltlich überschrieben**.
Spätere Korrekturen oder Schärfungen entstehen als neue ADR mit
`Supersedes ADR-NNNN` (Baseline-Regelwerk `modul-04-adrs.md`
§Hard Rule für Accepted-ADRs).
