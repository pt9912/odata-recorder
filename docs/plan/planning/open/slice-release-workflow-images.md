# Slice slice-release-workflow-images: Der Workflow `release` prüft einen Tag und veröffentlicht das Image als Index auf ghcr.io und Docker Hub und ein GitHub-Release mit Notiz

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** ohne Welle — eine Closure-Bedingung, die mehr beobachtete als die DoD, gibt es nicht: der erste Lauf gegen die echten Dienste setzt den Push eines Tags voraus, den nur der User anweist, und ist das akzeptierte Negativ `SPEC-218` Nr. 11 a, kein Kriterium der Closure (Baseline-Regelwerk `modul-06-roadmap.md` §Wann Arbeit eine Welle braucht). **Kettenslice** (Linie C): er ändert `harness/mk/`, das `Dockerfile` und `harness/README.md` (Nr. 7 der [Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln)).

**Bezug:** `LH-RB-03` (Image und Binary aus dem Bau, Version im Binary), `LH-QA-06` (Reproduzierbarkeit: byte-gleiches Binary, Neustarttest je Plattform), [ADR-0034](../../adr/0034-release-bei-tag-push-image-binaries-homebrew.md) (Entscheidung; Folgepflicht: Lieferung in zwei Arbeitspaketen, dies ist das erste).

**Berührte Spec-Stellen:** [SPEC-218](../../../../harness/vertraege/SPEC-218-release.md) Nr. 2 bis 5 (ohne Binaries und Formel), 6 a bis c, 7 bis 10 und 12 (Vertrag liegt, Architect, 2026-12-02; *Stand:* nicht geliefert) · [SPEC-322](../../../../spec/spezifikation.md#spec-322--laufzeit-image-inhalt-nutzer-datenverzeichnis-start-und-stopp) (Labels, Plattformen) · [SPEC-323](../../../../harness/vertraege/SPEC-323-test-image.md) (Parameter der Plattform) · [SPEC-217](../../../../harness/vertraege/SPEC-217-ci.md) Nr. 8 (Pins von `release.yml`; kein neuer Text erwartet).
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie
(Baseline-Regelwerk `grundlagen-referenz-richtung.md`
§Referenz-Richtung (SDP), `grundlagen-source-precedence.md` §ID-Schema als Klammer).

**Verantwortlich:** —

**Autor:** pt9912 (Planner, Schnitt nach dem Bericht des Architect zu [ADR-0034](../../adr/0034-release-bei-tag-push-image-binaries-homebrew.md) und `SPEC-218`). **Datum:** 2026-12-02.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Ein Push eines Tags `v*` startet einen Lauf, der Tag und Notiz prüft, `make gates` mit der Version des Tags fährt, das Laufzeit-Image für `linux/amd64` und `linux/arm64` baut, je Plattform den Neustarttest besteht und den Index auf `ghcr.io` und Docker Hub sowie ein GitHub-Release mit der Notiz veröffentlicht; ein Probelauf (`workflow_dispatch`) prüft die Einrichtung und veröffentlicht nichts (`SPEC-218` Nr. 2 bis 6 c und 9).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Die vier Binaries, `SHA256SUMS` und ihr Anhang am Release (`SPEC-218` Nr. 5 d und e, 6 c Assets) — Folge-Slice [slice-release-homebrew](slice-release-homebrew.md), der den Punkt in §1 führt: die Binaries dienen der Formel, das Release dieses Slice ist ohne sie vollständig (Image, Digest, Notiz); die Gleichheit der Linux-Binaries mit dem Binary im Index prüft der Folge-Slice gegen den hier gebauten Index.
- Die Formel, ihre Vorlage, die Jobs `tap` und `rauchprobe` (`SPEC-218` Nr. 5 e, 6 d, 6 e) und die README des Tap-Repos — derselbe Folge-Slice. Ob die Vorprüfung dieses Slice das Geheimnis des Tap bei stabilem Tag schon fragt, obwohl der Job fehlt, entscheidet der Architect vor dem Code (§6).
- Der Text der Docker-Hub-Seite — der Lauf setzt ihn nicht (`SPEC-218` Nr. 11 d); die Quelle unter `packaging/dockerhub/` bleibt, die Wahl der Kurzbeschreibung ist beim User.
- Die Notiz-Datei für `v1.0.0-rc.1` und `v1.0.0` — sie schreibt der Release-Commit des Maintainers (Schritt 2 im [Release-Ablauf](../../../maintainer/releasing.md)); kein Slice schreibt sie.
- Der erste Lauf gegen die echten Dienste, der Probelauf auf GitHub, die Sichtbarkeit des Pakets auf `ghcr.io` und jeder Push eines Tags — Handlungen des Maintainers und des Users (Checkliste im Release-Ablauf); lokal läuft kein Workflow (`SPEC-218` Nr. 11 a).
- Eine Änderung am Workflow `gates`, am Lastenheft oder an `make gates` außer der Zeile für das Programm der Prüfung — der Vertrag lässt `make gates` unverändert (`SPEC-218`, Festlegung).

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**.

- [ ] **Prüfen und Bauen:** das Programm unter `tools/` prüft Tag-Form, Annotation, Erreichbarkeit von `origin/main` und Notiz (`SPEC-218` Nr. 2 b bis d, 4) und liegt mit seinen Tests in `make gates`; das Fragment `release.mk` baut den Index für `linux/amd64` und `linux/arm64` (QEMU, BuildKit, je per Digest gepinnt), `SPEC-322` trägt die Labels, `SPEC-323` den Parameter der Plattform, und der Neustarttest läuft je Plattform (`SPEC-218` Nr. 5 a bis c, f); jede Zeile der Tabelle *Zusage · Fänger* (§3) hat eine vom Implementer rot gesehene Mutation (`AGENTS.md` §3.10, §3.15).
- [ ] **Veröffentlichen:** `release.yml` (Rechte, Pins, Vorprüfung, Probelauf, Veröffentlichung nach `ghcr.io`, Docker Hub und GitHub-Release mit Notiz und Digest, Abbruch und Wiederholung nach `SPEC-218` Nr. 3, 4, 6 a bis c, 7 bis 9) liegt, `make workflow-check` ist grün; die Gegenproben zum neuen Gate und zum geänderten `test-image` laufen (`SPEC-102`).
- [ ] **Nachzug:** *Stand* in `SPEC-218`, `SPEC-322` und `SPEC-323`, die Werkzeuge-Tabelle und *Nicht behauptet* in `harness/README.md`, die Zeile des Gates in der Sensors-Tabelle, der [Release-Ablauf](../../../maintainer/releasing.md) und die Beschreibung des Bezugs über `ghcr.io` und Docker Hub im Benutzerhandbuch (`SPEC-218` Nr. 12; ohne Homebrew, das liefert der Folge-Slice).
- [ ] `make gates` grün.
- [ ] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register (`../observations/`) fortgeschrieben; keine Beobachtung angefallen ist ebenfalls eine Antwort und wird in §7 notiert.
- [ ] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [ ] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen.

## 3. Plan (vor Code)

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8,
nicht die Antwort: Pfad-Berührung ist nicht hinreichend, und eine
Aussagen-Berührung steht hier gar nicht.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `.github/workflows/release.yml` | neu | Workflow `release` (`SPEC-218` Nr. 3, 4, 6, 7, 9): Rechte, Auslöser, Job `release`; die Jobs `tap` und `rauchprobe` kommen mit dem Folge-Slice |
| `harness/mk/release.mk` | neu | die Ziele, die der Workflow ruft (Vorprüfung, Bau des Index, Gegenprobe am Index, Veröffentlichung); QEMU, BuildKit und jedes weitere Image per Digest (`SPEC-218` Nr. 3 b, 5 b) | <!-- d-check:ignore (geplante Datei, entsteht mit dem Code) -->
| `tools/release/` (Name Vorschlag des Architect) | neu | Go-Programm ohne Abhängigkeiten, eigenes Modul wie `pruefung`: Tag-Form, Annotation, Erreichbarkeit, Notiz, Tag und Notiz für den Lauf (`SPEC-218` Nr. 2 b bis d); Prüfsummen und Formel liefert der Folge-Slice in dasselbe Modul |
| `tools/release/*_test.go` | neu | Fänger je Zeile der Tabelle (§3) und je Zelle des Rasters (§6) |
| `Dockerfile` | update | Stufe `image`: Labels `org.opencontainers.image.source`, `.version`, `.licenses` (`SPEC-218` Nr. 5 f); Stufe für das Programm der Prüfung samt Test in `make gates` (Muster `katalog`, `zeichen`); `ARG`-Reihe für die Plattform, soweit nötig |
| `Makefile`-Fragment, `GATE_CHECKS` | update | das Gate für Programm und Tests (Name beim Architect), Zeile `GATE_CHECKS +=` je Ziel |
| `tools/harness/test-image.sh`, `harness/mk/image.mk` | update | Parameter der Plattform für Bau, Server und Client; ohne ihn gilt die des Hosts wie heute (`SPEC-218` Nr. 5 c, `SPEC-323`) |
| `tests/e2e/image_test.go` | update, soweit nötig | Phasen laufen mit dem Client auf der Plattform des Runners gegen den Server der geprüften Plattform |
| `tools/gegenproben/` (`testimage.go`, `testimage_test.go`, `main.go`), `tools/harness/gegenproben-eingabe.sh`, `harness/mk/gegenproben.mk`, `harness/gegenproben.stempel` | update | Gegenproben zum Parameter der Plattform und zum neuen Gate (`SPEC-102`); der Stempel gehört dem Integrationsschritt, nicht dem Zweig (Übergangsregeln Nr. 2) |
| `.dockerignore` | update, soweit nötig | das neue Modul unter `tools/` und der Workflow in der Eingabe der Stufen |
| `harness/vertraege/SPEC-218-release.md`, `SPEC-322` (`spec/spezifikation.md`), `SPEC-323-test-image.md`, `harness/vertraege/README.md` | update (*Stand*) | Nachzug mit der Lieferung (`SPEC-218` Nr. 12, `AGENTS.md` §3.9) |
| `harness/README.md`, `docs/maintainer/releasing.md`, `docs/user/benutzerhandbuch.md` | update | Gate in der Sensors-Tabelle, Werkzeuge-Tabelle, *Nicht behauptet*; *Stand* des Release-Ablaufs; Bezug des Image von `ghcr.io` und Docker Hub (`make handbuch-check`, `SPEC-200`) |

**Ansatz:**

- Alles, was eine Entscheidung trägt (Tag, Notiz, Reihenfolge, Gegenprobe am Index), liegt im Programm unter `tools/` und in den Zielen von `release.mk`; der Workflow ruft nur diese Ziele und trägt die Geheimnisse über `env:` je Schritt (`SPEC-218` Nr. 3 d). So prüft `make gates` den Teil, den `make gates` prüfen kann, und der Rest bleibt das benannte Negativ `SPEC-218` Nr. 11 a.
- Der Probelauf (Nr. 9) ist derselbe Job mit einem Schalter, der vor der ersten Veröffentlichung endet; er teilt Code mit dem Tag-Lauf und braucht keinen zweiten Pfad.
- Die Tabelle *Zusage · Fänger* und das Raster (§6) schreibt der Architect vor dem ersten Code-Commit; die Schätzung in der Marke (§4) folgt aus ihr.

**Tabelle *Zusage · Fänger*** (`AGENTS.md` §3.15; Spalten nach `SPEC-128` Nr. 3 a: `Nr.`, `Zusage`, `Fänger`, `Mutation`, `Klasse`; füllt der Architect): folgt. Mit der Tabelle liegen auch die Pfade und die Werte `produktcode` und `fakes` des Blocks (§4).

**Reihenfolge der Rollen nach dem Start**, jede in frischem Kontext: Architect (Tabelle, Raster, Pfade des Blocks, erwarteter Produktcode, die Fragen aus §6) → Planner (Marke, eigener Commit, vor dem ersten Code-Commit) → Implementer → Reviewer → Fixes (Klasse, `AGENTS.md` §3.17) → Verifier → Planner (Closure).

**Betriebsregeln für alle Rollen:** `Edit` und `Write` auf Repo-Dateien (kein `sed -i`, kein Heredoc, kein `>>`); Commit-Messages per `git commit -F <datei>`; schwere Läufe unter `flock /tmp/odata-recorder-heavy.lock`; jeder eigene `docker run` mit `--memory=4g --memory-swap=4g --cpus=4`; Zeichen jenseits von ASCII aus Bytewerten und auf Rohbytes gegengelesen (`AGENTS.md` §3.18). Kein Lauf des Workflows lokal, kein Push, kein Tag.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`open` → `in-progress`): [ADR-0034](../../adr/0034-release-bei-tag-push-image-binaries-homebrew.md) hat den Status `Accepted` und `SPEC-218` liegt (beides erfüllt, 2026-12-02); kein anderer Slice der Gate-Kette liegt in `in-progress/` ([Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln) Nr. 7); **Vertrag samt Tabelle *Zusage · Fänger*, Raster (§6), Pfaden des Blocks, `produktcode` und `fakes` stehen vor dem Start im Plan** (Architect; fehlt am 2026-12-02, Adresse in §6); danach setzt der Planner die Marke nach `SPEC-128` Nr. 1 vor dem ersten Code-Commit. Der Start-Commit ist ein reiner `git mv` im Zweig `slice-release-workflow-images` (Worktree `/Development/odata-recorder-wt-release`, von `main` nach dem Start-Commit).

**Reihenfolge der Kette** (Planner, 2026-12-02): dieser Slice hält die Gate-Kette vor den weiteren noch nicht gestarteten Kettenslices; [slice-release-homebrew](slice-release-homebrew.md) folgt ihm unmittelbar nach `done/` und vor ihnen; deren Reihenfolge untereinander bleibt. Zwei Slices der Kette laufen nie zugleich.

**Kollisionsprüfung am 2026-12-02** (`main` `a3475913`): in `in-progress/` liegen [slice-csdlv2-speicher-a4](../in-progress/slice-csdlv2-speicher-a4.md) und [slice-v2-schreib-eingabe](../in-progress/slice-v2-schreib-eingabe.md); beide ändern keine Datei der Kette (`git diff --name-only` vom Merge-Base ihrer Zweige: `src/adapters/driven/odata/csdlv2` bzw. `jsoncodecv2`, `spec/spezifikation.md`, ihre Pläne und Reports, kein `Dockerfile`, kein `harness/mk/`, kein `tools/`, kein `harness/README.md`). Offen bleibt eine Überschneidung im Text von `spec/spezifikation.md` und `docs/user/benutzerhandbuch.md`, die beim Merge beherrschbar ist; der Planner prüft sie beim Start neu.

**Leser beim Start** (Planner, 2026-12-02; Suche mit `grep` nach `odata-recorder:image`, `test-image`, `--target image`, `TARGETARCH`, `TARGETOS`, `BUILDPLATFORM`, `SPEC-322`, `SPEC-323`, `GATE_CHECKS`, `image inspect`, `harness/README.md`, `workflows` unter `tests/`, `src/`, `tools/`, `harness/`, `docs/user/`, `.d-check*.yml`): die Ausgaben, die der Slice ändert, sind das Image (Labels), die Plattform des Baus (`TARGETOS`, `TARGETARCH`), der Treiber `test-image.sh` (Parameter), die Menge der Gates und die Menge der Workflow-Dateien. Ihre Leser:

- `tests/e2e/image_test.go` und `tools/harness/test-image.sh`: lesen Nutzer, Eintrittspunkt, Argument, Variablen, Inhalt (18 Namen) und das Binary des Image; Labels erscheinen darin nicht, die Phasen laufen mit dem Client auf der Plattform des Hosts (Änderung von Parameter und Client-Image, Fänger in §3).
- `tools/gegenproben/testimage.go`, `testimage_test.go`, `main.go` und die Fälle 226 bis 236 (`SPEC-102`): lesen den Treiber; ein Parameter ändert die Eingaben der Fälle (`tools/harness/gegenproben-eingabe.sh`, `harness/mk/gegenproben.mk`, Stempel).
- `Dockerfile`, Stufe `build` (`TARGETOS`, `TARGETARCH`, `pruefung build`): liest die Plattform des Baus; `pruefung build` führt das Binary aus und prüft die Version; für `arm64` unter Emulation, `SPEC-218` Nr. 5 b.
- `harness/README.md` (Tabelle der Gates und der Werkzeuge, *Nicht behauptet*): `make docs-check` liest Links und Kennungen; die Datei liegt außerhalb der Größengrenzen (*Nicht behauptet* dort, `SPEC-040` Nr. 10 d); `tools/gegenproben/guide.go` liest `.d-check.yml` und kleine Dateien, nicht diese Tabelle. Dass ein Gate in der Tabelle steht, fängt kein Fall (*Nicht behauptet* für `make test-integration` und seine Nachbarn, `SPEC-211` Nr. 5 b); der Plan nennt die Zeile deshalb in §3 und der Reviewer prüft sie von Hand.
- `.d-check-workflows.yml` (`workflow-check`): liest jede Datei unter `.github/workflows/`; `release.yml` kommt in die Prüfmenge, und `gates.yml` bleibt unverändert.
- `docs/user/benutzerhandbuch.md` (`make handbuch-check`, `make katalog-check`): nennt `make image` und `odata-recorder:image` in Beispielen, die das Binary ausführt; ein neuer Bezug über `ghcr.io` und Docker Hub ist Text ohne Beispiel am Binary und darf keine Planung, Chronik oder Kennung tragen (`SPEC-200`).
- Keine Leser unter `src/`: das Produkt kennt weder Plattform noch Label.

**Größenmarke:** Prosa, kein Block, **bis der Architect seinen Teil geliefert hat**. Die Marke setzt der Planner vor dem ersten Code-Commit nach `SPEC-128` Nr. 1 und `AGENTS.md` §3.14; ohne Tabelle, `produktcode` und `fakes` ist sie nicht zu rechnen. Der Planner erwartet den Slice über der Schnittgrenze (*S* ≥ 2223, Programm mit Tests, Workflow, Fragment, Parameter der Plattform und drei Vertragsnachzüge; Prozesse und Mengen, `BEO-REPO/schaetzformel-unterschaetzt-werkzeug-mit-prozessen`); liegt die Schätzung darüber, schneidet der Planner **vor dem Code** an der Naht Programm und Fragment (Tag, Notiz, Vorprüfung) gegen Bau, Parameter der Plattform und Veröffentlichung, sofern beide keinen Mechanismus teilen; sonst steht der Grund in diesem Abschnitt. Die Leser der Pfade (oben) gehören in den Block; `harness/vertraege/` zählt nicht und `spec/` und `docs/` darf kein Pfad nennen (`SPEC-128` Nr. 3 m, 4 a); `harness/gegenproben.stempel` steht nicht im Block (Integrationsschritt, Übergangsregeln Nr. 2).

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): die Marke liegt nach `SPEC-128` über der Schnittgrenze und lässt sich nicht an der Naht aus dem Absatz *Größenmarke* schneiden.
- `in-progress` → `open` (blockiert): der Architect gibt eine Randform zurück, die eine ADR braucht (etwa eine Änderung der Kanäle, `SPEC-218` Nr. 1); oder `make gates` im Zweig scheitert an einer Änderung, die diesen Slice nicht verursacht, und die Kette bleibt über Tage belegt.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

DoD vollständig, Review und Verifikation bestanden, `make gates` grün im Hauptbaum nach dem Merge (frisch gefahren, nicht aus dem Schichten-Cache gelesen, `BEO-REPO/gate-lauf-stufen-aus-dem-schicht-cache`), Closure-Notiz in §7 mit Lerneintrag (geschärfte Regel, neuer Sensor oder benannte Spec-Lücke in `SPEC-218`). **Nicht Teil des Triggers:** ein Lauf des Workflows auf GitHub; er setzt einen Push voraus, den nur der User anweist (`SPEC-218` Nr. 11 a), und steht im Release-Ablauf als Handlung des Maintainers.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

**Rückfrage an den Architect** (Planner, 2026-12-02, vor dem Start; `AGENTS.md` §3.13):

- **Der Teil des Architect für diesen Plan liegt nicht vor.** `SPEC-218` und [ADR-0034](../../adr/0034-release-bei-tag-push-image-binaries-homebrew.md) liegen; es fehlen in §3 die Tabelle *Zusage · Fänger* (Spalten nach `SPEC-128` Nr. 3 a, Klasse je Zeile), das Raster *Operation × Argumentart* (`AGENTS.md` §3.16; `SPEC-218` Nr. 10 verweist darauf, der Plan führt es), die Pfade des Blocks, `produktcode` und `fakes` (Fakes: Ersatz von `docker`, `git`, `gh` im Test des Programms und der Ziele?). Ohne sie ist die Marke nach `SPEC-128` Nr. 1 nicht zu rechnen (*S* = 85·*a* + 80·*b* + 200·*f* + *p*), und der Start nach `in-progress/` ist nicht vollzogen. **Ausgang:** offen — Adresse: Architect (frischer Kontext), vor dem Start-Commit; Raster und Tabelle gehören zu den Randformen der Operationen *Tag prüfen*, *Notiz prüfen*, *Vorprüfung der Geheimnisse*, *Bau des Index*, *Gegenprobe am Index*, *Veröffentlichen*, *Wiederholen*, *Probelauf* und *Plattform wählen* (fehlender, leerer, unbekannter oder fremder Wert, Abbruch, Wiederholung).
- **Fragen an den Architect, die der Vertrag nicht entscheidet** (jede mit Ort der Antwort vor dem ersten Code-Commit; der Implementer hält an einer Zelle ohne Ort an, `AGENTS.md` §3.12): (a) *Vorprüfung des Tap-Geheimnisses* bei stabilem Tag, solange der Job `tap` fehlt (`SPEC-218` Nr. 4 verlangt es für stabile Tags, der Job kommt erst im Folge-Slice): bleibt es, oder zählt es erst mit dem Folge-Slice? (b) Form des *Parameters der Plattform* in `SPEC-323` (Variable, Argument des Treibers, Mehrfachwert für den Index) und die Plattform des Clients bei `SPEC-218` Nr. 5 c. (c) Name, Bindung und Modul des *Gates für das Programm* (Muster `katalog`, `zeichen`; Spalte *Bindung* der Sensors-Tabelle), und ob `release.mk` selbst ein Ziel an `GATE_CHECKS` hängt (der Vertrag nennt: kein Gate für den Workflow). (d) Der Schalter des Probelaufs und was `make gates` darin mit Version `dev` tut (Nr. 9). (e) Der Satz des Benutzerhandbuchs zum Bezug des Image von `ghcr.io` und Docker Hub mit seiner Bedingung (Index, Digest als Pin, `latest` nur bei stabilem Tag) oder „kein Satz“ mit Grund (`SPEC-200`: keine Planung, Chronik oder Kennung im Text). **Ausgang:** offen — Adresse: Architect, vor dem Start.

**Risiken des Slice:**

- **Nr. 7 der Übergangsregeln wird beim Start nicht gelesen** (`BEO-REPO/kettenslice-neben-belegter-gate-kette-gestartet`, 1×): ein Kettenslice startet neben einem anderen. Am 2026-12-02 sind beide Slices in `in-progress/` ohne Datei der Kette (§4); der Planner liest die Belegung beim Start neu. **Ausgang:** weiter offen: die Prüfung steht in §4 *Start*, kein Gate liest sie.
- **Die Marke wird beim Start nicht gesetzt** (`BEO-REPO/marke-beim-start-nicht-gesetzt`, 1×) und die Schätzung liegt unter der Messung bei Slices mit Prozessen (`BEO-REPO/schaetzformel-unterschaetzt-werkzeug-mit-prozessen`, 2×; ein dritter Beleg erreichte die Schwelle). **Ausgang:** weiter offen: Marke und Schnittfrage in §4 nach der Tabelle des Architect; ein Eintrag `ueberschreitung` trägt eine Differenz mit Grund (`SPEC-128` Nr. 5 d).
- **Der Lauf `release` überschreitet 100 Minuten** (`make gates` plus Bau und Neustarttest je Plattform unter QEMU, Zeitgrenze 150 Minuten, `SPEC-218` Nr. 3 c): kein lokaler Lauf misst `arm64` unter Emulation auf dem Runner; das Maß liefert erst der erste Lauf. **Ausgang:** weiter offen: der Implementer meldet einen grünen Lauf über 100 Minuten dem Planner (Vertrag); bis dahin akzeptiertes Negativ mit Grund *keine Messung vor dem ersten Lauf*.
- **Rechte der Tokens, Reihenfolge der Veröffentlichung, Wiederholung, Sichtbarkeit von `ghcr.io`** zeigt allein ein Lauf gegen die echten Dienste (`SPEC-218` Nr. 11 a); kein Test in `make gates` fängt sie. **Ausgang:** weiter offen: Adresse Maintainer (Probelauf, dann `v1.0.0-rc.1`, [Release-Ablauf](../../../maintainer/releasing.md)); der Closure-Eintrag nennt, dass der Slice ohne einen solchen Lauf schließt.
- **Der neue Workflow `release` liegt außerhalb von `gates`:** ein roter oder ausbleibender Lauf liest kein Wächter (`BEO-REPO/ci-ergebnis-liest-kein-waechter`, 1×); der Release-Ablauf nennt das Lesen als Schritt 5. **Ausgang:** weiter offen: der Closure-Eintrag fügt, falls es eintritt, einen Beleg zu `ci-ergebnis-liest-kein-waechter` hinzu.
- **Ein Gate mehr verlängert `make gates`** (`BEO-REPO/zeitbudget-der-kette-ohne-messung-nach-neuem-ziel`, 1×): der Plan führt die Zeit des neuen Ziels allein; der Neustarttest fährt, wenn der Parameter der Plattform ihn nicht ändert, unverändert auf dem Host. **Ausgang:** weiter offen: Messung des Implementers in §3 nach `SPEC-211` Nr. 4 (mehrere Läufe, Last vor und nach jedem Lauf, `AGENTS.md` §3.10).
- **Eigene Image-Tags des Fragments** teilen sich mit anderen Läufen den Daemon (`BEO-REPO/image-tag-race-von-allen-worktrees-geteilt`, 2×): `release.mk` trägt eine Lauf-Kennung in Tags und Namen oder baut ohne lokalen Tag. **Ausgang:** weiter offen: Randform des Rasters (Zeile *Bau des Index*, Architect).
- **Punkte, die dieser Slice ausschließt und dem Folge-Slice gibt** (§1): Binaries, `SHA256SUMS`, Formel, Jobs `tap` und `rauchprobe`, README des Tap-Repos, Homebrew im Handbuch. **Ausgang:** eingetreten: [slice-release-homebrew](slice-release-homebrew.md) (führt jeden Punkt in §1 und seiner DoD mit der Kennung dieses Slice).
- **Die Texte, die die Lieferung nachzieht** (`SPEC-218` Nr. 12) betreffen mehrere Dateien (§3, letzte Zeile der Tabelle und die Verträge); ein Nachzug kann eine Stelle verfehlen (`AGENTS.md` §3.9, `BEO-REPO/berichtigung-erreicht-nicht-jede-stelle`). **Ausgang:** weiter offen: der Reviewer sucht jede Stelle, die *Stand* oder die Plattform nennt (`grep` nach `nicht geliefert`, `SPEC-218`, `odata-recorder:image`).

## 7. Closure-Notiz

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Das Beobachtungs-Register · `grundlagen-traceability.md` §Herkunfts-Anker für Steering-Loop-Regeln.

Beim Anlegen entstanden aus dem Schnitt der Release-Slices nach [ADR-0034](../../adr/0034-release-bei-tag-push-image-binaries-homebrew.md) (Planner, 2026-12-02); noch nicht begonnen.

## 8. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung.

**Vorgelagert — Sub-Area-Wahl prüfen:** eine Sub-Area, `*` (Kürzel `REPO`); alle berührten Sub-Areas GF (`harness/conventions.md`, Modus-Deklaration).

**Vorgelagert — offene Beobachtungen sichten** (Planner, 2026-12-02, `docs/plan/planning/observations/BEO-REPO/`): Treffer, die diesen Slice berühren, stehen als Risiko in §6 mit Zähler-Stand der Dateien unter `evidence/`: `kettenslice-neben-belegter-gate-kette-gestartet` (1×), `marke-beim-start-nicht-gesetzt` (1×), `schaetzformel-unterschaetzt-werkzeug-mit-prozessen` (2×), `ci-ergebnis-liest-kein-waechter` (1×), `zeitbudget-der-kette-ohne-messung-nach-neuem-ziel` (1×), `image-tag-race-von-allen-worktrees-geteilt` (2×), `gate-lauf-stufen-aus-dem-schicht-cache` (verkörpert, Schritt 1 der Closure). Keiner erreicht mit diesem Slice allein 3×; ein weiterer Beleg zu einem der drei mit 2× erreichte die Schwelle und gehört dann in den Lese-Schritt der Closure.
