# Release — Ablauf für Maintainer

**Art dieses Dokuments:** Betriebs-Dokument für Maintainer (Rang 6 der Source Precedence, [`harness/README.md`](../../harness/README.md)). Es nennt, was ein Release voraussetzt, was der Maintainer einmal einrichtet und wie ein Release abläuft. Widerspricht es einer höheren Quelle, gewinnt die Quelle. Die Kanäle hat der User am 2026-12-02 entschieden ([Offene Entscheidungen](../plan/planning/README.md#frühere-liste-offener-entscheidungen), Nr. 60 bis 63); die Ausgestaltung steht in [ADR-0034](../plan/adr/0034-release-bei-tag-push-image-binaries-homebrew.md), der Vertrag des Workflows in [`SPEC-218`](../../harness/vertraege/SPEC-218-release.md).

**Stand:** Der Workflow `release` ist **nicht geliefert**. Ein Tag-Push löst heute nichts aus (der Workflow `gates` läuft nicht bei Tags); kein Release ist erschienen. Bis zur Lieferung keinen Tag `v*` pushen.

## Kanäle

| Kanal | Adresse | Wann |
|---|---|---|
| Image (Index `linux/amd64`, `linux/arm64`) | `ghcr.io/pt9912/odata-recorder:vX.Y.Z` | jeder Tag; `latest` nur bei stabilem Tag |
| Image, Kopie desselben Index | `docker.io/pt9912/odata-recorder:vX.Y.Z` | wie oben; gleicher Index-Digest |
| GitHub-Release mit Notiz, Binaries (`linux`, `darwin`, je `amd64`, `arm64`) und `SHA256SUMS` | Release am Tag `vX.Y.Z` | jeder Tag; mit Vorabteil als Vorabversion |
| Homebrew | Tap `pt9912/homebrew-odata-recorder`, `brew install pt9912/odata-recorder/odata-recorder` | nur stabiler Tag |

Wer das Image in einer Pipeline nutzt, pinnt den Index-Digest aus dem Text des Release, nicht `latest`.

## Einmalige Einrichtung (Checkliste für den User)

Fehlt einer der Punkte, endet jeder Lauf von `release` in der Vorprüfung, **bevor** etwas veröffentlicht ist (`SPEC-218` Nr. 4).

Eingerichtet, vom User am 2026-12-02 gemeldet, nicht geprüft:

- [x] **Tap-Repo** [`pt9912/homebrew-odata-recorder`](https://github.com/pt9912/homebrew-odata-recorder); Tap `pt9912/odata-recorder`, Installation `brew install pt9912/odata-recorder/odata-recorder`. Die Formel schreibt der Job `tap`, nicht der Mensch.
- [x] **Docker-Hub-Repository** [`pt9912/odata-recorder`](https://hub.docker.com/r/pt9912/odata-recorder) (Image `pt9912/odata-recorder`).
- [x] **Geheimnisse** im Repo `pt9912/odata-recorder`: `DOCKERHUB_USERNAME`, `DOCKERHUB_TOKEN` (Access-Token von Docker Hub, nicht das Passwort) und `HOMEBREW_TAP_GITHUB_TOKEN` (Token mit Schreibrecht auf das Tap-Repo). Kein Lauf liest oder nennt ihre Werte.

**Hinweis:** Ob die Rechte der Tokens genügen (Schreibrecht auf das Docker-Hub-Repository, *Contents: Read and write* auf das Tap-Repo) und ob sie noch gelten, zeigt erst der erste Lauf des Workflows, der Probelauf unten. Läuft ein Token ab, wird die Vorprüfung rot; dann das Token erneuern und das Geheimnis ersetzen.

Nach der Lieferung des Workflows:

- [ ] **Probelauf** nach der Lieferung: `gh workflow run release` (ohne Tag). Er prüft Anmeldungen und Schreibrecht auf den Tap und veröffentlicht nichts (`SPEC-218` Nr. 9). Grün vor dem ersten Tag.
- [ ] **`ghcr.io`, Sichtbarkeit:** Das Paket entsteht beim ersten Push des Workflows. Danach in den Einstellungen des Pakets die Sichtbarkeit auf *public* setzen und prüfen, dass es mit dem Repo verbunden ist; sonst gelingt ein `docker pull` nur mit Anmeldung. Deshalb ist der erste Lauf eine Vorabversion (unten).
- [ ] **Optional:** eine Regel des Repos, die Tags `v*` nur dem Admin erlaubt.

Offen für den User, ohne Wirkung auf den Lauf: die **Bestätigung der Kurzbeschreibung** für Docker Hub. Sie liegt in [`packaging/dockerhub/`](../../packaging/dockerhub/README.md) und ist **vorläufig**, bis der User zwischen zwei Vorschlägen gewählt hat; danach setzt der Maintainer Kurzbeschreibung und Übersicht von Hand, ohne Versionsnummer (der Workflow setzt sie nicht).

## Voraussetzungen

Alle gelten für **einen** Commit, den Release-Commit.

| Voraussetzung | Wie geprüft | Stand |
|---|---|---|
| Lastenheft `Accepted` | Statuszeile von [`spec/lastenheft.md`](../../spec/lastenheft.md); ein Change Request seither steht dort in §7 | `Accepted`, Version 1.0.0 |
| Beleg je abnahmebindender Anforderung | [Beleg-Stand zur Erstabnahme](../plan/planning/beleg-erstabnahme.md); die Release-Notiz nennt seine Grenzen und Vorbehalte | Auslesestand zu `951b1798`; spätere Merges sind dort genannt, nicht neu ausgelesen |
| `make gates` grün | lokal auf dem Release-Commit; der Lauf `release` fährt es noch einmal mit der Version des Tags | je Release neu |
| Gegenproben aktuell | `make gegenproben` meldet „Eingaben unverändert“ oder läuft grün; der Stempel `harness/gegenproben.stempel` gehört zum Release-Commit | je Release neu |
| CI grün auf genau diesem Commit | Workflow `gates` (Push auf `main`), Lauf gelesen; ein Lauf auf einem anderen Commit zählt nicht | setzt einen Push voraus, nur auf Anweisung |
| Lasttest `abnahme` (`LH-QA-01`) | `make lasttest` (Profil `abnahme`, rund 50 Minuten); neu nötig, sobald ein Merge seit dem letzten Lauf den Weg einer gemessenen Antwort (`GET` in `replay` oder `mock`) ändert | letzter Lauf auf `951b1798`; ob die späteren Merges den Weg ändern, ist nicht geprüft, **Vorschlag:** vor dem ersten Release neu fahren |
| Carveouts | kein Eintrag unter [`docs/plan/carveouts/`](../plan/carveouts/README.md) außerhalb von `done/`; ein aktiver steht in der Release-Notiz mit Trigger und Folge-Slice | keiner aktiv |
| Release-Notiz | Datei für den Tag im Release-Commit (unten, Schritt 2) | je Release neu |

## Version

Semantic Versioning `X.Y.Z`, optional mit Vorabteil (`X.Y.Z-rc.1`). Der Tag heißt `vX.Y.Z`, ist annotiert und zeigt auf einen Commit in `main`; `VERSION` ist die Version ohne `v`.

Die Version kommt allein über die Make-Variable `VERSION` ins Binary: `make build`, `make image` und `make test-image` reichen sie als `--build-arg VERSION` an das `Dockerfile` (Fragmente [`harness/mk/go-gates.mk`](../../harness/mk/go-gates.mk) und [`harness/mk/image.mk`](../../harness/mk/image.mk)); die Stufe `build` setzt sie per `-ldflags -X main.version` und prüft sie mit `pruefung build`. Ohne Angabe ist sie `dev`. Eine Datei `VERSION` gibt es nicht. Das Binary nennt sie beim Kommando `version`. Im Lauf `release` kommt sie aus dem Tag.

## Ablauf

1. Release-Commit festlegen; die Voraussetzungen oben auf ihm prüfen.
2. Release-Notiz schreiben, als Datei `docs/maintainer/release-notizen/vX.Y.Z.md` im Release-Commit, erste Zeile `# odata-recorder vX.Y.Z`. Inhalt: aus der [Roadmap](../plan/planning/in-progress/roadmap.md) (Meilensteine, abgeschlossene Wellen) und den Ergebnis-Notizen der seit dem letzten Release geschlossenen Wellen (die Roadmap verlinkt sie unter *Abgeschlossene Wellen*); dazu Grenzen und Vorbehalte des Beleg-Stands, aktive Carveouts und dass macOS über Homebrew geliefert, aber nicht zugesagt ist (`LH-RB-03` nennt Linux). <!-- d-check:ignore (Verzeichnis entsteht mit der ersten Notiz) -->
3. Tag setzen: `git tag -a vX.Y.Z -m "odata-recorder vX.Y.Z" <Commit>`.
4. Push von `main` und Tag, nur auf Anweisung des Users. Der Push des Tags startet den Workflow `release`.
5. Lauf lesen: Vorprüfung, `make gates`, Bau und Neustarttest je Plattform, Veröffentlichung in der Reihenfolge `ghcr.io` → Docker Hub → GitHub-Release → Tap → Rauchprobe auf macOS (`SPEC-218` Nr. 4 bis 6). Das Job-Summary nennt den Index-Digest.
6. Ist der Lauf rot, nennt die Meldung, was schon veröffentlicht ist (*Release unvollständig*). Nach Behebung der Ursache den Lauf neu starten; er setzt fort, ohne Veröffentlichtes zu überschreiben (`SPEC-218` Nr. 7). Ein Tag wird nie verschoben; eine Korrektur ist eine neue Version.

**Kein stabiler Tag vor Homebrew:** Solange der Workflow den Job `tap` nicht trägt, nur Vorab-Tags setzen; ein stabiler Tag veröffentlichte Image und Release ohne Formel (`SPEC-218` Nr. 4 c, 11 g).

**Erster Lauf als Vorabversion:** `v1.0.0-rc.1` zuerst. Sie veröffentlicht Image und Release ohne `latest` und ohne Tap und belegt den Weg gegen die echten Dienste; danach die Sichtbarkeit von `ghcr.io` setzen (Checkliste) und `v1.0.0` taggen, das zusätzlich Tap und Rauchprobe fährt.

## Was ein Release nicht tut

- Kein Push von Commit oder Tag ohne Anweisung des Users.
- Keine Lockerung eines Gates und kein Übergehen einer roten Prüfung ([`AGENTS.md`](../../AGENTS.md) §3.6); ein rotes Gate verhindert das Release.
- Keine Änderung am Lastenheft außer über einen Change Request (dort §7).
- Kein Bau mit Netz außer der Stufe `deps`; Image und Binaries entstehen über `make`, Netz brauchen allein der Bezug der Images und die Veröffentlichung.
- Kein Geheimnis im Repo; die drei Geheimnisse liegen allein in den Einstellungen des Repos auf GitHub.
