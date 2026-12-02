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

**Bezug:** `LH-RB-03` (Image und Binary aus dem Bau, Version im Binary), `LH-QA-06` (Reproduzierbarkeit: byte-gleiches Binary, Neustarttest je Plattform), [ADR-0034](../../adr/0034-release-bei-tag-push-image-binaries-homebrew.md) (Entscheidung; Folgepflicht: Lieferung; nach dem Schnitt vor dem Code der dritte von vier Teilen, nach [slice-release-pruefprogramm](slice-release-pruefprogramm.md) und [slice-release-image-plattform](slice-release-image-plattform.md)).

**Berührte Spec-Stellen:** [SPEC-218](../../../../harness/vertraege/SPEC-218-release.md) Nr. 2 a, 3, 4, 5 a, b, g, 6 a bis c, 7 bis 11, 14 (Treiber) und 15 (Satz zum Image) (Vertrag liegt, Architect, 2026-12-02; *Stand:* nicht geliefert) · [SPEC-102](../../../../harness/vertraege/SPEC-102-gegenproben.md) (Fälle zum Treiber) · [SPEC-217](../../../../harness/vertraege/SPEC-217-ci.md) Nr. 8 (Pins von `release.yml`; kein neuer Text erwartet).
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

- Das Programm `release` und das Gate `release-check` (`SPEC-218` Nr. 13 a bis e, 14) — [slice-release-pruefprogramm](slice-release-pruefprogramm.md) (Schnitt des Architect vor dem Code, §4); dieser Slice ruft es nur.
- Parameter der Plattform im Neustarttest und die Labels (Nr. 5 c, f) — [slice-release-image-plattform](slice-release-image-plattform.md) (derselbe Schnitt); dieser Slice ruft `make test-image TEST_IMAGE_PLATTFORM=linux/arm64`.
- Die vier Binaries, `SHA256SUMS` und ihr Anhang am Release (`SPEC-218` Nr. 5 d und e, 6 c Assets) — Folge-Slice [slice-release-homebrew](slice-release-homebrew.md), der den Punkt in §1 führt: die Binaries dienen der Formel, das Release dieses Slice ist ohne sie vollständig (Image, Digest, Notiz); die Gleichheit der Linux-Binaries mit dem Binary im Index prüft der Folge-Slice gegen den hier gebauten Index.
- Die Formel, ihre Vorlage, die Jobs `tap` und `rauchprobe` (`SPEC-218` Nr. 5 e, 6 d, 6 e) und die README des Tap-Repos — derselbe Folge-Slice. Die Vorprüfung dieses Slice prüft das Geheimnis und das Schreibrecht des Tap schon (Nr. 4 c, Antwort des Architect in §6).
- Der Text der Docker-Hub-Seite — der Lauf setzt ihn nicht (`SPEC-218` Nr. 11 d); die Quelle unter `packaging/dockerhub/` bleibt, die Wahl der Kurzbeschreibung ist beim User.
- Die Notiz-Datei für `v1.0.0-rc.1` und `v1.0.0` — sie schreibt der Release-Commit des Maintainers (Schritt 2 im [Release-Ablauf](../../../maintainer/releasing.md)); kein Slice schreibt sie.
- Der erste Lauf gegen die echten Dienste, der Probelauf auf GitHub, die Sichtbarkeit des Pakets auf `ghcr.io` und jeder Push eines Tags — Handlungen des Maintainers und des Users (Checkliste im Release-Ablauf); lokal läuft kein Workflow (`SPEC-218` Nr. 11 a).
- Eine Änderung am Workflow `gates`, am Lastenheft oder an `make gates` außer der Zeile für das Programm der Prüfung — der Vertrag lässt `make gates` unverändert (`SPEC-218`, Festlegung).

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**.

- [ ] **Treiber und Bau:** der Treiber `release.sh` sammelt die Tatsachen, ruft das Programm im Container und führt Vorprüfung (Nr. 4), `make gates`, Bau des Index mit QEMU und BuildKit (per Digest), den zweiten Neustarttest für `linux/arm64` und die Veröffentlichung in der Reihenfolge von Nr. 6 a bis c aus, mit Abbruch und Wiederholung nach Nr. 7; die Fälle der Gegenproben nach Nr. 14 laufen; jede Zeile der Tabelle *Zusage · Fänger* (§3) hat eine vom Implementer rot gesehene Mutation (`AGENTS.md` §3.10, §3.15).
- [ ] **Workflow:** `release.yml` mit Job `release` (Rechte, Pins, Auslöser, Probelauf über `RELEASE_PROBELAUF`, Geheimnisse allein über `env:`, Nr. 2 a, 3, 9) liegt, `make workflow-check` ist grün.
- [ ] **Nachzug:** *Stand* in `SPEC-218`, die Werkzeuge-Tabelle und *Nicht behauptet* in `harness/README.md`, `SPEC-102`, der [Release-Ablauf](../../../maintainer/releasing.md) und der Absatz zum Bezug des Image im Benutzerhandbuch nach Nr. 15.
- [ ] `make gates` grün.
- [ ] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register (`../observations/`) fortgeschrieben; keine Beobachtung angefallen ist ebenfalls eine Antwort und wird in §7 notiert.
- [x] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [x] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen.

## 3. Plan (vor Code)

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8,
nicht die Antwort: Pfad-Berührung ist nicht hinreichend, und eine
Aussagen-Berührung steht hier gar nicht.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `.github/workflows/release.yml` | neu | Workflow `release` (`SPEC-218` Nr. 3, 4, 6, 7, 9): Rechte, Auslöser, Job `release`; die Jobs `tap` und `rauchprobe` kommen mit dem Folge-Slice |
| Fragment `release.mk` unter `harness/mk/` (aus [slice-release-pruefprogramm](slice-release-pruefprogramm.md)) | update | die Ziele, die der Workflow ruft (Vorprüfung, Bau des Index, Veröffentlichung, Probelauf); QEMU, BuildKit und jedes weitere Image per Digest (`SPEC-218` Nr. 3 b, 5 b); keine weitere Zeile an `GATE_CHECKS` (Nr. 14) |
| `tools/harness/release.sh` | neu | Treiber (Nr. 14): Tatsachen sammeln, Programm im Container rufen, ausführen |
| `tools/gegenproben/` (neue Dateien `release_treiber.go` mit Test, Eintrag der Fälle), `tools/harness/gegenproben-eingabe.sh`, `harness/mk/gegenproben.mk` | update | Fälle zum Treiber mit Ersatz für `docker`, `git`, `gh` (Nr. 14); der Stempel gehört dem Integrationsschritt, nicht dem Zweig (Übergangsregeln Nr. 2) |
| `.dockerignore` | update, soweit nötig | Treiber in der Eingabe der Gegenproben |
| `harness/vertraege/SPEC-218-release.md`, `harness/vertraege/README.md`, `SPEC-102` | update (*Stand*) | Nachzug mit der Lieferung (`SPEC-218` Nr. 12, `AGENTS.md` §3.9) |
| `harness/README.md`, `docs/maintainer/releasing.md`, `docs/user/benutzerhandbuch.md` | update | Werkzeuge-Tabelle, *Nicht behauptet*; *Stand* des Release-Ablaufs; Absatz zum Bezug des Image nach Nr. 15 (Inline-Code, kein Zaun, `SPEC-200`) |

**Ansatz:**

- Jede Entscheidung trifft das Programm aus [slice-release-pruefprogramm](slice-release-pruefprogramm.md); der Treiber sammelt Tatsachen (`git cat-file -t`, `git merge-base --is-ancestor`, die Namen der nicht leeren Geheimnisse, die Digests aus `imagetools inspect` und den gezogenen Binaries), gibt sie dem Programm über die Standardeingabe und folgt dessen Exit. Der Workflow ruft nur Ziele und trägt die Geheimnisse über `env:` je Schritt (Nr. 3 d).
- Der Probelauf (Nr. 9) ist derselbe Job; `RELEASE_PROBELAUF=ja` lässt den Treiber nach der Vorprüfung grün enden.
- Die Fälle der Gegenproben zum Treiber sind der Fänger der Reihenfolge; das Ersatz-`docker` beantwortet auch die Aufrufe des Programms mit vorgegebenen Antworten, die Entscheidungen selbst prüft der Slice davor.

**Tabelle *Zusage · Fänger*** (Architect, 2026-12-02):

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| W1 | Kein Aufruf, der veröffentlicht (`push`, `imagetools create`, `gh release`), vor dem Ende der Vorprüfung; jedes Rot dort nennt `nichts veröffentlicht` (Nr. 4 b) | Fall je Ort des Rots in der Vorprüfung (Programm, `ghcr.io`, Docker Hub, Tap): Protokoll ohne veröffentlichenden Aufruf, Satz in der Ausgabe | Anmeldung an Docker Hub nach dem ersten Push | andere |
| W2 | Reihenfolge nach der Vorprüfung: `make gates`, Bau des Index, zweiter Neustarttest `linux/arm64`, Push ohne Tag, `index`, Tags, Kopie nach Docker Hub, `digest`, `release-text`, `gh release` (Nr. 5, 6 a bis c) | Fall: Aufrufliste gleich Soll | Tags vor `index`; Kopie vor den Tags | andere |
| W3 | Nach dem ersten Rot ab dem Push kein späterer Aufruf, Meldung aus `stand` mit dem veröffentlichten Stand (Nr. 7 a), als Schleife über jede Stufe als Ort des Rots | Fälle je Stufe | Weiterlaufen nach Rot der Kopie; `stand` mit falschem Teil | andere |
| W4 | Rot der Gegenprobe `index`: kein Tag gesetzt (Nr. 6 a) | Fall | Tag vor der Gegenprobe | andere |
| W5 | Wiederholung: `v<VERSION>` steht auf `ghcr.io`: kein Push, `index` gegen den vorhandenen Index, bei Gleichheit weiter mit der Kopie, sonst rot ohne Änderung; bestehendes Release weiterverwendet (Nr. 7 b) | Fall je Form (gleich, ungleich, Release vorhanden) | erneuter Push; neues Release trotz vorhandenem | andere |
| W6 | Vorab-Tag: kein `latest`, `gh release` als Vorabversion (Nr. 8) | Fall je Art (stabil, Vorab) | `latest` bei Vorab | andere |
| W7 | Probelauf: Vorprüfung mit allen drei Geheimnissen, Anmeldungen, Tap; kein `make gates`, kein Bau, nichts veröffentlicht, grün (Nr. 9) | Fall | `make gates` im Probelauf | andere |
| W8 | Ein Kanarienwert in jedem der drei Geheimnisse steht in keinem Argument, keiner Eingabe des Programms und keiner Ausgabe; das Programm bekommt die Namen (Nr. 4 d) | Prüfung über alle Fälle des Treibers als Schleife über Protokolle und Ausgaben | Token als Argument an `docker login -p`; Wert statt Name an das Programm | andere |
| W9 | Anmeldungen und Tap in der Reihenfolge `ghcr.io`, Docker Hub, Tap; das erste Rot nennt den Schritt (Nr. 4 a) | Fall je Schritt | Tap vor den Anmeldungen | andere |
| W10 | Bau des Index: beide Plattformen, `binfmt` und BuildKit per Digest, Namen mit Lauf-Kennung (Nr. 3 b, 5 b) | Fall: die Aufrufe nennen Images mit `@sha256:` und die Lauf-Kennung | Tag statt Digest; fester Name | andere |
| W11 | Die Gegenprobe vergleicht mit dem Binary der Stufe `build` je Plattform aus demselben Lauf (Nr. 5 g) | Fall: Aufruf von `index` trägt `erwartet` für beide Plattformen aus dem Bau dieses Laufs | `erwartet` nur für `linux/amd64` | andere |
| W12 | Pins von `release.yml` | `make workflow-check` | ungepinntes `uses:` | andere |
| W13 | Rechte, Auslöser, Geheimnisse allein über `env:`, kein `${{ }}` in `run`, Runner, Zeitgrenze (Nr. 2 a, 3) | akzeptiertes Negativ: allein das Review, wie `SPEC-217` Nr. 11 c (7 von 7 Zusagen ungefangen) | — | andere |
| W14 | Verhalten der echten Dienste und Gleichheit der Ersatzprogramme mit den echten | akzeptiertes Negativ `SPEC-218` Nr. 11 a und h (alle Aufrufe gegen echte Dienste ungefangen) | — | andere |

**Reihenfolge der Rollen nach dem Start**, jede in frischem Kontext: Planner (Marke, eigener Commit, vor dem ersten Code-Commit) → Implementer → Reviewer → Fixes (Klasse, `AGENTS.md` §3.17) → Verifier → Planner (Closure).

**Betriebsregeln für alle Rollen:** `Edit` und `Write` auf Repo-Dateien (kein `sed -i`, kein Heredoc, kein `>>`); Commit-Messages per `git commit -F <datei>`; schwere Läufe unter `flock /tmp/odata-recorder-heavy.lock`; jeder eigene `docker run` mit `--memory=4g --memory-swap=4g --cpus=4`; Zeichen jenseits von ASCII aus Bytewerten und auf Rohbytes gegengelesen (`AGENTS.md` §3.18). Kein Lauf des Workflows lokal, kein Push, kein Tag.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`open` → `in-progress`): [slice-release-pruefprogramm](slice-release-pruefprogramm.md) und [slice-release-image-plattform](slice-release-image-plattform.md) liegen in `done/` und sind nach `main` gemergt; kein anderer Slice der Gate-Kette liegt in `in-progress/` ([Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln) Nr. 7); Vertrag, Tabelle, Raster und Teil des Architect im Block liegen (Architect, 2026-12-02); danach setzt der Planner die Marke nach `SPEC-128` Nr. 1 vor dem ersten Code-Commit. Der Start-Commit ist ein reiner `git mv` im Zweig `slice-release-workflow-images` (Worktree `/Development/odata-recorder-wt-release`, von `main` nach dem Start-Commit).

**Reihenfolge der Kette** (Planner, 2026-12-02; Architect nach dem Schnitt, 2026-12-02: davor [slice-release-pruefprogramm](slice-release-pruefprogramm.md), dann [slice-release-image-plattform](slice-release-image-plattform.md)): dieser Slice hält die Gate-Kette vor den weiteren noch nicht gestarteten Kettenslices; [slice-release-homebrew](slice-release-homebrew.md) folgt ihm unmittelbar nach `done/` und vor ihnen; deren Reihenfolge untereinander bleibt. Zwei Slices der Kette laufen nie zugleich.

**Kollisionsprüfung am 2026-12-02** (`main` `a3475913`): in `in-progress/` liegen [slice-csdlv2-speicher-a4](../in-progress/slice-csdlv2-speicher-a4.md) und [slice-v2-schreib-eingabe](../done/slice-v2-schreib-eingabe.md); beide ändern keine Datei der Kette (`git diff --name-only` vom Merge-Base ihrer Zweige: `src/adapters/driven/odata/csdlv2` bzw. `jsoncodecv2`, `spec/spezifikation.md`, ihre Pläne und Reports, kein `Dockerfile`, kein `harness/mk/`, kein `tools/`, kein `harness/README.md`). Offen bleibt eine Überschneidung im Text von `spec/spezifikation.md` und `docs/user/benutzerhandbuch.md`, die beim Merge beherrschbar ist; der Planner prüft sie beim Start neu.

**Leser beim Start** (Planner, 2026-12-02; Suche mit `grep` nach `odata-recorder:image`, `test-image`, `--target image`, `TARGETARCH`, `TARGETOS`, `BUILDPLATFORM`, `SPEC-322`, `SPEC-323`, `GATE_CHECKS`, `image inspect`, `harness/README.md`, `workflows` unter `tests/`, `src/`, `tools/`, `harness/`, `docs/user/`, `.d-check*.yml`): die Ausgaben, die der Slice ändert, sind das Image (Labels), die Plattform des Baus (`TARGETOS`, `TARGETARCH`), der Treiber `test-image.sh` (Parameter), die Menge der Gates und die Menge der Workflow-Dateien. Ihre Leser:

- `tests/e2e/image_test.go` und `tools/harness/test-image.sh`: lesen Nutzer, Eintrittspunkt, Argument, Variablen, Inhalt (18 Namen) und das Binary des Image; Labels erscheinen darin nicht, die Phasen laufen mit dem Client auf der Plattform des Hosts (Änderung von Parameter und Client-Image, Fänger in §3).
- `tools/gegenproben/testimage.go`, `testimage_test.go`, `main.go` und die Fälle 226 bis 236 (`SPEC-102`): lesen den Treiber; ein Parameter ändert die Eingaben der Fälle (`tools/harness/gegenproben-eingabe.sh`, `harness/mk/gegenproben.mk`, Stempel).
- `Dockerfile`, Stufe `build` (`TARGETOS`, `TARGETARCH`, `pruefung build`): liest die Plattform des Baus; `pruefung build` führt das Binary aus und prüft die Version; für `arm64` unter Emulation, `SPEC-218` Nr. 5 b.
- `harness/README.md` (Tabelle der Gates und der Werkzeuge, *Nicht behauptet*): `make docs-check` liest Links und Kennungen; die Datei liegt außerhalb der Größengrenzen (*Nicht behauptet* dort, `SPEC-040` Nr. 10 d); `tools/gegenproben/guide.go` liest `.d-check.yml` und kleine Dateien, nicht diese Tabelle. Dass ein Gate in der Tabelle steht, fängt kein Fall (*Nicht behauptet* für `make test-integration` und seine Nachbarn, `SPEC-211` Nr. 5 b); der Plan nennt die Zeile deshalb in §3 und der Reviewer prüft sie von Hand.
- `.d-check-workflows.yml` (`workflow-check`): liest jede Datei unter `.github/workflows/`; `release.yml` kommt in die Prüfmenge, und `gates.yml` bleibt unverändert.
- `docs/user/benutzerhandbuch.md` (`make handbuch-check`, `make katalog-check`): nennt `make image` und `odata-recorder:image` in Beispielen, die das Binary ausführt; ein neuer Bezug über `ghcr.io` und Docker Hub ist Text ohne Beispiel am Binary und darf keine Planung, Chronik oder Kennung tragen (`SPEC-200`).
- Keine Leser unter `src/`: das Produkt kennt weder Plattform noch Label.

**Schnitt vor dem Code** (Architect, 2026-12-02, `SPEC-128` Nr. 1, `AGENTS.md` §3.14): der ungeschnittene Umfang ergab 36 Zeilen `andere` (Programm 16, Plattform und Labels 6, Treiber und Workflow 14), `fakes` 3 (Ersatz für `docker`, `git`, `gh`) und `produktcode` rund 915, also *S* = 4395 über der Schnittgrenze 2223. Geschnitten an zwei Nähten ohne geteilten Mechanismus: das Programm (Entscheidungen, Schnittstelle `SPEC-218` Nr. 13) nach [slice-release-pruefprogramm](slice-release-pruefprogramm.md), Parameter der Plattform und Labels (Treiber `test-image.sh`, eigener Ersatz der Fälle 226 bis 236) nach [slice-release-image-plattform](slice-release-image-plattform.md). Ein Schnitt allein am Programm ließ *S* = 2665 und lag weiter darüber.

**Größenmarke** (Teil des Architect, 2026-12-02): 14 Zeilen `andere`; `fakes` 3 (Ersatz für `docker`, `git`, `gh` in den Fällen zum Treiber); `produktcode` 420 (Treiber rund 260, Fragment rund 50, Workflow rund 110). *S* = 2140, keine Schnittfrage (Abstand 83 Zeilen zur Grenze).

```groessenmarke
pfad: tools/harness/release.sh
pfad: harness/mk/release.mk
pfad: .github/workflows/release.yml
pfad: .dockerignore
pfad: tools/gegenproben/release_treiber.go
pfad: tools/gegenproben/release_treiber_test.go
pfad: tools/gegenproben/faelle.go
pfad: tools/gegenproben/main.go
pfad: tools/harness/gegenproben-eingabe.sh
pfad: harness/mk/gegenproben.mk
pfad: harness/README.md
produktcode: 420
fakes: 3
```

**Frühere Größenmarke** (Planner, vor dem Teil des Architect): Prosa, kein Block, **bis der Architect seinen Teil geliefert hat**. Die Marke setzt der Planner vor dem ersten Code-Commit nach `SPEC-128` Nr. 1 und `AGENTS.md` §3.14; ohne Tabelle, `produktcode` und `fakes` ist sie nicht zu rechnen. Der Planner erwartet den Slice über der Schnittgrenze (*S* ≥ 2223, Programm mit Tests, Workflow, Fragment, Parameter der Plattform und drei Vertragsnachzüge; Prozesse und Mengen, `BEO-REPO/schaetzformel-unterschaetzt-werkzeug-mit-prozessen`); liegt die Schätzung darüber, schneidet der Planner **vor dem Code** an der Naht Programm und Fragment (Tag, Notiz, Vorprüfung) gegen Bau, Parameter der Plattform und Veröffentlichung, sofern beide keinen Mechanismus teilen; sonst steht der Grund in diesem Abschnitt. Die Leser der Pfade (oben) gehören in den Block; `harness/vertraege/` zählt nicht und `spec/` und `docs/` darf kein Pfad nennen (`SPEC-128` Nr. 3 m, 4 a); `harness/gegenproben.stempel` steht nicht im Block (Integrationsschritt, Übergangsregeln Nr. 2).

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

- **Der Teil des Architect für diesen Plan liegt nicht vor.** `SPEC-218` und [ADR-0034](../../adr/0034-release-bei-tag-push-image-binaries-homebrew.md) liegen; es fehlen in §3 die Tabelle *Zusage · Fänger* (Spalten nach `SPEC-128` Nr. 3 a, Klasse je Zeile), das Raster *Operation × Argumentart* (`AGENTS.md` §3.16; `SPEC-218` Nr. 10 verweist darauf, der Plan führt es), die Pfade des Blocks, `produktcode` und `fakes` (Fakes: Ersatz von `docker`, `git`, `gh` im Test des Programms und der Ziele?). Ohne sie ist die Marke nach `SPEC-128` Nr. 1 nicht zu rechnen (*S* = 85·*a* + 80·*b* + 200·*f* + *p*), und der Start nach `in-progress/` ist nicht vollzogen. **Ausgang:** eingetreten (Architect, 2026-12-02): Tabelle in §3, Raster unten, Block und Schnitt in §4; die Operationen *Tag prüfen* und *Notiz prüfen* liegen nach dem Schnitt in [slice-release-pruefprogramm](slice-release-pruefprogramm.md), *Plattform wählen* in [slice-release-image-plattform](slice-release-image-plattform.md); gestellt waren Raster und Tabelle gehören zu den Randformen der Operationen *Tag prüfen*, *Notiz prüfen*, *Vorprüfung der Geheimnisse*, *Bau des Index*, *Gegenprobe am Index*, *Veröffentlichen*, *Wiederholen*, *Probelauf* und *Plattform wählen* (fehlender, leerer, unbekannter oder fremder Wert, Abbruch, Wiederholung).
- **Fragen an den Architect, die der Vertrag nicht entscheidet** (jede mit Ort der Antwort vor dem ersten Code-Commit; der Implementer hält an einer Zelle ohne Ort an, `AGENTS.md` §3.12): (a) *Vorprüfung des Tap-Geheimnisses* bei stabilem Tag, solange der Job `tap` fehlt (`SPEC-218` Nr. 4 verlangt es für stabile Tags, der Job kommt erst im Folge-Slice): bleibt es, oder zählt es erst mit dem Folge-Slice? (b) Form des *Parameters der Plattform* in `SPEC-323` (Variable, Argument des Treibers, Mehrfachwert für den Index) und die Plattform des Clients bei `SPEC-218` Nr. 5 c. (c) Name, Bindung und Modul des *Gates für das Programm* (Muster `katalog`, `zeichen`; Spalte *Bindung* der Sensors-Tabelle), und ob `release.mk` selbst ein Ziel an `GATE_CHECKS` hängt (der Vertrag nennt: kein Gate für den Workflow). (d) Der Schalter des Probelaufs und was `make gates` darin mit Version `dev` tut (Nr. 9). (e) Der Satz des Benutzerhandbuchs zum Bezug des Image von `ghcr.io` und Docker Hub mit seiner Bedingung (Index, Digest als Pin, `latest` nur bei stabilem Tag) oder „kein Satz“ mit Grund (`SPEC-200`: keine Planung, Chronik oder Kennung im Text). **Ausgang:** entschieden (Architect, 2026-12-02), je Antwort mit Ort: (a) die Vorprüfung prüft Geheimnis und Schreibrecht des Tap schon in diesem Slice; ein stabiler Tag vor dem Job `tap` veröffentlicht ohne Formel, der Release-Ablauf setzt bis dahin nur Vorab-Tags (`SPEC-218` Nr. 4 c, 11 g). (b) Make-Variable `TEST_IMAGE_PLATTFORM`, an den Treiber als `PLATTFORM`, ein Wert je Lauf, `linux/amd64` oder `linux/arm64`, sonst Exit 2 vor `docker`; der Client läuft ohne `--platform` auf dem Host (Nr. 5 c). (c) Gate `release-check`, Modul `tools/release`, Stufe nach dem Muster `katalog-bin`, Bindung [ADR-0034](../../adr/0034-release-bei-tag-push-image-binaries-homebrew.md); das Fragment hängt allein dieses Ziel an `GATE_CHECKS` (Nr. 14). (d) Schalter `RELEASE_PROBELAUF=ja` aus dem Namen des Ereignisses; der Probelauf fährt weder `make gates` noch einen Bau und kennt keine Version (Nr. 9). (e) ein Absatz nach Nr. 15, Host-Befehle als Inline-Code.

**Raster *Operation × Argumentart*** (`AGENTS.md` §3.16; Architect, 2026-12-02; Ort je Zelle in `SPEC-218`):

| Operation | fehlend | leer | unbekannt oder fremd | Abbruch | Wiederholung |
|---|---|---|---|---|---|
| Vorprüfung: Tatsachen sammeln | Geheimnis fehlt: Name nicht an das Programm, Befund dort (Nr. 4 d, 13 a) | leeres Geheimnis gilt als fehlend (Nr. 4 d) | Tag ohne Notiz-Datei: `notiz fehlt` (Nr. 13 a) | Rot vor jedem Push, `nichts veröffentlicht` (Nr. 4 b) | gleiche Tatsachen, gleiche Entscheidung (Nr. 13) |
| Anmeldungen, Tap | Geheimnis fehlt: schon im Programm rot (Nr. 4 a) | wie fehlend (Nr. 4 d) | abgelehnt: rot mit Namen des Schritts (Nr. 4 a) | wie links, nichts veröffentlicht (Nr. 4 b) | gilt nicht: nichts veröffentlicht |
| `make gates`, Bau, Neustarttest `arm64` | gilt nicht: keine Eingabe außer `VERSION` aus dem Programm | gilt nicht | Emulation fehlt: rot an der Stelle des Aufrufs (Nr. 5 c) | rot, nichts veröffentlicht (Nr. 5 a) | neuer Bau, Lauf-Kennung je Lauf (Nr. 3 b) |
| Push nach `ghcr.io`, Gegenprobe, Tags | Digest nicht lesbar: `index` ohne Zeilen, Befund (Nr. 13 b) | wie fehlend | dritte Plattform, anderes Label oder Binary: Befund, kein Tag (Nr. 6 a) | Meldung nach `stand` (Nr. 7 a) | `v<VERSION>` vorhanden: kein Push, Vergleich (Nr. 7 b) |
| Kopie nach Docker Hub, `digest` | leer gelesen: *ungeprüft*, rot (Nr. 6 b, 13 c) | wie fehlend | verschieden: rot (Nr. 6 b) | Meldung nach `stand` (Nr. 7 a) | gleicher Index, gleiche Tags (Nr. 7 b, c) |
| GitHub-Release | Notiz fehlt: schon in der Vorprüfung rot (Nr. 2 d) | wie fehlend | gilt nicht: Text aus dem Programm (Nr. 13 d) | Meldung nach `stand` (Nr. 7 a) | bestehendes Release weiterverwendet (Nr. 7 b) |
| Probelauf | `RELEASE_PROBELAUF` ungesetzt: Tag-Lauf (Nr. 9) | wie ungesetzt (Nr. 9) | anderer Wert: Tag-Lauf (Nr. 9) | wie Vorprüfung (Nr. 4 b) | gleiche Prüfung, nichts veröffentlicht (Nr. 9) |

**Risiken des Slice:**

- **Nr. 7 der Übergangsregeln wird beim Start nicht gelesen** (`BEO-REPO/kettenslice-neben-belegter-gate-kette-gestartet`, 1×): ein Kettenslice startet neben einem anderen. Am 2026-12-02 sind beide Slices in `in-progress/` ohne Datei der Kette (§4); der Planner liest die Belegung beim Start neu. **Ausgang:** weiter offen: die Prüfung steht in §4 *Start*, kein Gate liest sie.
- **Die Marke wird beim Start nicht gesetzt** (`BEO-REPO/marke-beim-start-nicht-gesetzt`, 1×) und die Schätzung liegt unter der Messung bei Slices mit Prozessen (`BEO-REPO/schaetzformel-unterschaetzt-werkzeug-mit-prozessen`, 2×; ein dritter Beleg erreichte die Schwelle). **Ausgang:** weiter offen: Marke und Schnittfrage in §4 nach der Tabelle des Architect; ein Eintrag `ueberschreitung` trägt eine Differenz mit Grund (`SPEC-128` Nr. 5 d).
- **Der Lauf `release` überschreitet 100 Minuten** (`make gates` plus Bau und Neustarttest je Plattform unter QEMU, Zeitgrenze 150 Minuten, `SPEC-218` Nr. 3 c): kein lokaler Lauf misst `arm64` unter Emulation auf dem Runner; das Maß liefert erst der erste Lauf. **Ausgang:** weiter offen: der Implementer meldet einen grünen Lauf über 100 Minuten dem Planner (Vertrag); bis dahin akzeptiertes Negativ mit Grund *keine Messung vor dem ersten Lauf*.
- **Rechte der Tokens, Reihenfolge der Veröffentlichung, Wiederholung, Sichtbarkeit von `ghcr.io`** zeigt allein ein Lauf gegen die echten Dienste (`SPEC-218` Nr. 11 a); kein Test in `make gates` fängt sie. **Ausgang:** weiter offen: Adresse Maintainer (Probelauf, dann `v1.0.0-rc.1`, [Release-Ablauf](../../../maintainer/releasing.md)); der Closure-Eintrag nennt, dass der Slice ohne einen solchen Lauf schließt.
- **Der neue Workflow `release` liegt außerhalb von `gates`:** ein roter oder ausbleibender Lauf liest kein Wächter (`BEO-REPO/ci-ergebnis-liest-kein-waechter`, 1×); der Release-Ablauf nennt das Lesen als Schritt 5. **Ausgang:** weiter offen: der Closure-Eintrag fügt, falls es eintritt, einen Beleg zu `ci-ergebnis-liest-kein-waechter` hinzu.
- **Ein Gate mehr verlängert `make gates`** (`BEO-REPO/zeitbudget-der-kette-ohne-messung-nach-neuem-ziel`, 1×): der Plan führt die Zeit des neuen Ziels allein; der Neustarttest fährt, wenn der Parameter der Plattform ihn nicht ändert, unverändert auf dem Host. **Ausgang:** weiter offen: Messung des Implementers in §3 nach `SPEC-211` Nr. 4 (mehrere Läufe, Last vor und nach jedem Lauf, `AGENTS.md` §3.10).
- **Eigene Image-Tags des Fragments** teilen sich mit anderen Läufen den Daemon (`BEO-REPO/image-tag-race-von-allen-worktrees-geteilt`, 2×): `release.mk` trägt eine Lauf-Kennung in Tags und Namen oder baut ohne lokalen Tag. **Ausgang:** weiter offen: Fänger W10 (Lauf-Kennung in den Namen) und Raster, Zeile *`make gates`, Bau, Neustarttest `arm64`*.
- **Punkte, die dieser Slice ausschließt und dem Folge-Slice gibt** (§1): Binaries, `SHA256SUMS`, Formel, Jobs `tap` und `rauchprobe`, README des Tap-Repos, Homebrew im Handbuch. **Ausgang:** eingetreten: [slice-release-homebrew](slice-release-homebrew.md) (führt jeden Punkt in §1 und seiner DoD mit der Kennung dieses Slice).
- **Punkte aus dem Schnitt vor dem Code** (§4): Programm und Gate, Parameter der Plattform und Labels. **Ausgang:** eingetreten: [slice-release-pruefprogramm](slice-release-pruefprogramm.md) und [slice-release-image-plattform](slice-release-image-plattform.md) (führen ihre Punkte in §1 mit der Kennung dieses Slice als Geber, angelegt im selben Commit).
- **Die Texte, die die Lieferung nachzieht** (`SPEC-218` Nr. 12) betreffen mehrere Dateien (§3, letzte Zeile der Tabelle und die Verträge); ein Nachzug kann eine Stelle verfehlen (`AGENTS.md` §3.9, `BEO-REPO/berichtigung-erreicht-nicht-jede-stelle`). **Ausgang:** weiter offen: der Reviewer sucht jede Stelle, die *Stand* oder die Plattform nennt (`grep` nach `nicht geliefert`, `SPEC-218`, `odata-recorder:image`).

**Ausgang jedes Risikos dieses Abschnitts** (Architect, 2026-12-02): entfallen — der Gegenstand geht ohne Lieferung an [slice-release-workflow](../in-progress/slice-release-workflow.md) (§7); was dort weiter gilt (Fehler der Shell, Laufzeit, Emulation, Nr. 7 der Übergangsregeln, Lesen des Laufs), führt dessen §6 neu. Jede offene Frage an den Architect hier ist beantwortet oder mit dem Programm entfallen ([ADR-0035](../../adr/0035-release-vorpruefung-als-shell-ohne-programm-und-gate.md)).

## 7. Closure-Notiz

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Das Beobachtungs-Register · `grundlagen-traceability.md` §Herkunfts-Anker für Steering-Loop-Regeln.

Beim Anlegen entstanden aus dem Schnitt der Release-Slices nach [ADR-0034](../../adr/0034-release-bei-tag-push-image-binaries-homebrew.md) (Planner, 2026-12-02); nie gestartet.

**Gegenstand:** übernommen von [slice-release-workflow](../in-progress/slice-release-workflow.md) (Architect, 2026-12-02, Auftrag des Users: ein Slice, keine Welle, kein Programm; [ADR-0035](../../adr/0035-release-vorpruefung-als-shell-ohne-programm-und-gate.md)). Geliefert ist nichts; die Liefer-Punkte der DoD bleiben leer.

**Lerneintrag:** Für einen seltenen Vorgang, den ein Mensch anstößt und liest, kam die Schätzung nach `SPEC-128` vor der Frage, ob er ein Programm mit Gate braucht; der Schnitt in vier Pläne folgte aus dem Programm, nicht aus dem Bedarf. Benannte Spec-Lücke: keine; die Antwort steht in [ADR-0035](../../adr/0035-release-vorpruefung-als-shell-ohne-programm-und-gate.md).

**Register:** keine Beobachtung angefallen.

## 8. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung.

**Vorgelagert — Sub-Area-Wahl prüfen:** eine Sub-Area, `*` (Kürzel `REPO`); alle berührten Sub-Areas GF (`harness/conventions.md`, Modus-Deklaration).

**Vorgelagert — offene Beobachtungen sichten** (Planner, 2026-12-02, `docs/plan/planning/observations/BEO-REPO/`): Treffer, die diesen Slice berühren, stehen als Risiko in §6 mit Zähler-Stand der Dateien unter `evidence/`: `kettenslice-neben-belegter-gate-kette-gestartet` (1×), `marke-beim-start-nicht-gesetzt` (1×), `schaetzformel-unterschaetzt-werkzeug-mit-prozessen` (2×), `ci-ergebnis-liest-kein-waechter` (1×), `zeitbudget-der-kette-ohne-messung-nach-neuem-ziel` (1×), `image-tag-race-von-allen-worktrees-geteilt` (2×), `gate-lauf-stufen-aus-dem-schicht-cache` (verkörpert, Schritt 1 der Closure). Keiner erreicht mit diesem Slice allein 3×; ein weiterer Beleg zu einem der drei mit 2× erreichte die Schwelle und gehört dann in den Lese-Schritt der Closure.
