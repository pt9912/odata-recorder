# Slice slice-release-workflow: Ein Tag `v*` prüft den Stand und veröffentlicht Image, Binaries, GitHub-Release und Homebrew-Formel

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** ohne Welle — keine Closure-Bedingung beobachtet mehr als die DoD; der erste Lauf gegen die echten Dienste setzt einen Push des Tags voraus, den nur der User anweist (`SPEC-218` Nr. 11 a). Der User am 2026-12-02: für ein Release keine Welle, der Ablauf steht im [Release-Ablauf](../../../maintainer/releasing.md). **Kettenslice** (Linie C): er ändert `Dockerfile`, `harness/mk/`, `tools/harness/test-image.sh` und `harness/README.md` (Nr. 7 der [Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln)).

**Bezug:** `LH-RB-03`, `LH-QA-06`, [ADR-0034](../../adr/0034-release-bei-tag-push-image-binaries-homebrew.md) (Kanäle, Ablauf), [ADR-0035](../../adr/0035-release-vorpruefung-als-shell-ohne-programm-und-gate.md) (Shell statt Programm, kein eigenes Gate).

**Berührte Spec-Stellen:** [SPEC-218](../../../../harness/vertraege/SPEC-218-release.md) ganz (Vertrag liegt, Architect, 2026-12-02; *Stand:* nicht geliefert) · [SPEC-322](../../../../spec/spezifikation.md#spec-322--laufzeit-image-inhalt-nutzer-datenverzeichnis-start-und-stopp) (Labels, Plattformen) · [SPEC-323](../../../../harness/vertraege/SPEC-323-test-image.md) (Parameter der Plattform, Prüfung der Labels) · [SPEC-217](../../../../harness/vertraege/SPEC-217-ci.md) Nr. 8 (Pins, kein neuer Text).
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie
(Baseline-Regelwerk `grundlagen-referenz-richtung.md`
§Referenz-Richtung (SDP), `grundlagen-source-precedence.md` §ID-Schema als Klammer).

**Verantwortlich:** —

**Autor:** pt9912 (Architect, Zusammenfassung der vier früheren Release-Pläne nach dem Auftrag des Users vom 2026-12-02). **Datum:** 2026-12-02.

---

## 1. Ziel und Abgrenzung

**Ziel:** Ein Push eines Tags `v*` startet den Workflow `release`, der nach `SPEC-218` den Tag prüft, `make gates` fährt, das Image als Index für `linux/amd64` und `linux/arm64` baut und je Plattform den Neustarttest besteht, es auf `ghcr.io` und Docker Hub veröffentlicht, ein GitHub-Release mit Notiz, vier Binaries und `SHA256SUMS` anlegt und bei stabilem Tag die Formel in den Tap schreibt und auf macOS installiert; ein Probelauf prüft die Einrichtung, ohne zu veröffentlichen.

**Übernimmt:** `slice-release-workflow-images`, `slice-release-homebrew`, `slice-release-pruefprogramm` und `slice-release-image-plattform` (alle ohne Lieferung nach [`done/`](../done/), Gegenstand übernommen); das Programm `release` und das Gate `release-check` daraus entfallen ([ADR-0035](../../adr/0035-release-vorpruefung-als-shell-ohne-programm-und-gate.md)).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Ein Programm, ein Gate oder Gegenproben für die Shell des Laufs — [ADR-0035](../../adr/0035-release-vorpruefung-als-shell-ohne-programm-und-gate.md); den Beleg tragen Probelauf und Vorab-Tag.
- Die Notiz-Datei eines Tags, der Push eines Tags, der Probelauf auf GitHub und die Sichtbarkeit des Pakets auf `ghcr.io` — Handlungen des Maintainers und des Users nach dem [Release-Ablauf](../../../maintainer/releasing.md).
- Der Text der Docker-Hub-Seite — von Hand (`SPEC-218` Nr. 11 d).
- Windows, Pakete `.deb` und `.rpm`, Homebrew-Core, ein Prüflauf nach Schwachstellen — [ADR-0034](../../adr/0034-release-bei-tag-push-image-binaries-homebrew.md) Nr. 8.

## 2. Definition of Done

Checkliste (keine Mutationstabelle für die Shell des Laufs, siehe *Bezug*):

- [x] **Image** (Ausnahme, benannt: der Handlauf `linux/arm64` lief nicht grün, Host ohne QEMU; er bleibt offen, §6, Adresse Maintainer; der unbekannte Wert ist von Hand gesehen)**:** Stufe `image` trägt die drei Labels (`SPEC-218` Nr. 5 f); `test-image.sh` nimmt `PLATTFORM` (Nr. 5 c) und prüft die Labels; `make test-image` grün ohne Wert; Handlauf `make test-image TEST_IMAGE_PLATTFORM=linux/arm64` mit Emulation auf dem Entwicklungs-Host grün (Beleg in §3), und ein unbekannter Wert endet mit Exit 2 ohne Aufruf von `docker` (Handlauf, Ausgabe in §3).
- [x] **Workflow:** `release.yml` mit den Jobs `release`, `tap`, `rauchprobe` nach `SPEC-218` Nr. 2 bis 9 (Rechte, Pins, Auslöser, Geheimnisse allein über `env:`, Vorprüfung als Shell vor jedem Push, Reihenfolge, Wiederholung, Vorabversion, Probelauf); die Binaries netzlos über das `Dockerfile`, `SHA256SUMS`, die Skripte für Formel und Nachzug nach dem Muster `u-boot`; die Vorlagen der Formel und der README des Tap-Repos unter `packaging/homebrew-tap/`; `make workflow-check` grün.
- [x] **Nachzug:** `SPEC-218` *Stand*, `SPEC-322`, `SPEC-323`, `harness/README.md` (Werkzeuge-Tabelle, *Nicht behauptet*), der Release-Ablauf und das Benutzerhandbuch nach `SPEC-218` Nr. 12 (`make handbuch-check` grün).
- [x] `make gates` grün (Implementer, auf `4a206e03`, vor dem Merge von `main` `e6ff0fe2`; im Hauptbaum nach dem Merge fährt es der Aufrufer, §5).
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register (`../observations/`) fortgeschrieben; keine Beobachtung angefallen ist ebenfalls eine Antwort und wird in §7 notiert.
- [x] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [x] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `.github/workflows/release.yml` | neu | Workflow nach `SPEC-218` Nr. 2 bis 9 |
| Fragment `release.mk` unter `harness/mk/` | neu, soweit nötig | Ziele mit gepinnten Images (QEMU, BuildKit), Bau der Binaries; keine Zeile an `GATE_CHECKS` |
| `tools/harness/` (Vorprüfung, Formel füllen, Nachzug in den Tap) | neu | Shell nach dem Muster `u-boot` (`homebrew-formula-fill.sh`, `tap-nachzug.sh`, Prüfung der vier URLs) |
| `packaging/homebrew-tap/` | neu | Vorlage der Formel, README des Tap-Repos |
| `Dockerfile` | update | Labels der Stufe `image`; Stufe für die vier Binaries (`GOOS`, `GOARCH`, `CGO_ENABLED=0`, Flags der Stufe `build`, ohne Netz) |
| `tools/harness/test-image.sh`, `harness/mk/image.mk` | update | Parameter der Plattform, Prüfung der Labels (`SPEC-323`) |
| `tools/gegenproben/testimage.go` | update, soweit nötig | die Fälle 226 bis 236 vergleichen die Aufrufliste; ohne Wert bleibt sie gleich, eine neue Prüfung der Labels ändert sie |
| `spec/spezifikation.md` (`SPEC-322`), `harness/vertraege/`, `harness/README.md`, `docs/maintainer/releasing.md`, `docs/user/benutzerhandbuch.md` | update | Nachzug (`SPEC-218` Nr. 14) |

**Tabelle *Zusage · Fänger*** (`AGENTS.md` §3.15; nur, wo ein Fänger billig ist, siehe *Bezug*):

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| F1 | Labels der Stufe `image` mit genau diesen Werten (`SPEC-218` Nr. 5 f) | `make test-image` (Prüfung nach `SPEC-323` Nr. 3) | `LABEL` mit fester Version `dev` | andere |
| F2 | Ohne `PLATTFORM` kein `--platform`, Verhalten wie heute (Nr. 5 c) | `make gates` mit `make test-image` und die Fälle 226 bis 236 der Gegenproben unverändert | `--platform` immer gesetzt | andere |
| F3 | `linux/arm64` läuft, unbekannter Wert endet mit Exit 2 vor `docker` (Nr. 5 c) | Handlauf des Implementers mit Ausgabe in diesem Abschnitt | — | andere |
| F4 | Pins von `release.yml` (Nr. 3 b) | `make workflow-check` | ungepinntes `uses:` | andere |
| F5 | Vorprüfung, Reihenfolge, Wiederholung, Geheimnisse, Tap, Rauchprobe (Nr. 3 bis 9) | akzeptiertes Negativ nach `SPEC-218` Nr. 11 a: Probelauf und Vorab-Tag `v1.0.0-rc.1` belegen es, kein Test in `make gates` (alle Zusagen der Shell ungefangen) | — | andere |
| F6 | Darwin-Binaries, `arm64` auf echter Hardware | akzeptiertes Negativ `SPEC-218` Nr. 11 b, c (2 von 4 Binaries ohne Lauf vor der Veröffentlichung) | — | andere |

**Stand der Lieferung (Implementer, 2026-12-02):** geliefert sind `release.yml` (Jobs `release`, `tap`, `rauchprobe`; Probelauf über `workflow_dispatch`), `release.mk` (Ziel `release-binaries`, keine Zeile an `GATE_CHECKS`), die Stufen `binaries-bau` und `binaries` und die Labels der Stufe `image` im `Dockerfile`, `TEST_IMAGE_PLATTFORM` und die Prüfung der Labels in `test-image.sh` samt Anpassung des Ersatzes in `tools/gegenproben/testimage.go` (kein neuer Fall), die Skripte `release-lib.sh`, `release-vorpruefung.sh`, `release-veroeffentlichen.sh`, `release-github.sh`, `homebrew-formel-fuellen.sh` und `tap-nachzug.sh`, Formel-Vorlage und README unter `packaging/homebrew-tap/` und der Nachzug der Texte nach `SPEC-218` Nr. 14. Die Vorlage der Notiz ist der Pfad und die erste Zeile nach `SPEC-218` Nr. 2 d; die Datei für `v1.0.0-rc.1` schreibt der Release-Commit. Abweichung von der Reihenfolge in `SPEC-218` Nr. 5 d: der Vergleich der zwei Linux-Binaries mit dem Binary im Image läuft über einen Export des Baus (`--output type=local`) vor dem Push, die Gegenprobe am gepushten Index (Nr. 6 a) wiederholt ihn. Nicht umgesetzt: die Freigabe des Tap in der Rauchprobe (Nr. 6 e; nicht bekannt, welche Homebrew-Version sie verlangt). Fänger: F1 und F2 `make test-image`, F4 `make workflow-check`; F3, F5, F6 wie in der Tabelle. **Belege (2026-12-02):** `make gates` grün (frisch, einschließlich `test-race`, `test-image` ohne Wert, `workflow-check` mit 0 Befunden); `make test-image VERSION=1.2.3` grün (Labels mit Wert `1.2.3`); `make release-binaries` baut die vier Dateien und `SHA256SUMS`; `TEST_IMAGE_PLATTFORM=linux/s390x` endet mit `test-image: PLATTFORM linux/s390x unbekannt` und Exit 2 ohne Aufruf von `docker`. **Handlauf F3 `linux/arm64` nicht grün:** der Host hat kein QEMU für `arm64` registriert (`/proc/sys/fs/binfmt_misc` ohne `qemu-aarch64`, kein `binfmt`-Image); der Lauf erreichte den Bau mit `--platform linux/arm64`, `pruefung build` scheiterte mit `exec format error`. Die Registrierung ändert den Kernel des gemeinsamen Hosts und wurde nicht vorgenommen; der Handlauf bleibt offen (Adresse Maintainer, mit `docker run --privileged --rm tonistiigi/binfmt --install arm64`), und die Rückführung nach §4 ist nicht eingetreten, weil der Lauf den Server nie erreichte. **Mutationen von Hand (Fix-Runde, 2026-12-02), je am `Dockerfile` und `make test-image` rot:** Label `licenses` entfernt: `test-image: rot: Label licenses`; Label `version` fest `9.9.9` (Lauf mit `VERSION=dev`): `rot: Label version`; ein viertes Label `title`: `rot: Label weitere`; Plattform `linux/s390x`: `PLATTFORM linux/s390x unbekannt`, Exit 2 ohne `docker`. Die Mutation des Labels `source` und die Gegenprobe zum Parameter ohne Wert (F2, `--platform` immer gesetzt) sind nicht gefahren. Akzeptiertes Negativ: Labels und Parameter stehen nicht in `make gegenproben` (Fälle 226 bis 236 unverändert); eine Änderung des Treibers, die sie entfernt, fängt allein ein Lauf von `make test-image` mit dieser Mutation von Hand. Folge: kein Gate fängt den Verlust der Prüfung selbst.

**Reihenfolge der Rollen nach dem Start**, jede in frischem Kontext: Implementer → Reviewer → Fixes → Verifier → Planner (Closure).

**Betriebsregeln für alle Rollen:** `Edit` und `Write` auf Repo-Dateien; Commit-Messages per `git commit -F <datei>`; schwere Läufe unter `flock /tmp/odata-recorder-heavy.lock`; jeder eigene `docker run` mit `--memory=4g --memory-swap=4g --cpus=4`; Zeichen jenseits von ASCII aus Bytewerten (`AGENTS.md` §3.18). Kein Lauf des Workflows lokal, kein Push, kein Tag.

## 4. Trigger

**Start** (`open` → `in-progress`): [ADR-0034](../../adr/0034-release-bei-tag-push-image-binaries-homebrew.md) und [ADR-0035](../../adr/0035-release-vorpruefung-als-shell-ohne-programm-und-gate.md) `Accepted`, `SPEC-218` liegt (erfüllt, 2026-12-02); kein anderer Slice der Gate-Kette in `in-progress/` ([Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln) Nr. 7). Der Start-Commit ist ein reiner `git mv`.

**Größe:** kein Block `groessenmarke`. Grund (`SPEC-128` Nr. 1, *Geltungsgrenze*): die Zusagen tragen überwiegend Handläufe, Ausgaben von Gates und benannte Negative als Fänger, nicht Tests mit Code; die Formel gilt dafür nicht. Die Schnittfrage entfällt damit; die Naht, an der zuvor geschnitten wurde (das Programm), gibt es nicht mehr. Der Implementer misst nach dem Code `git diff --numstat` über die Pfade aus §3 und nennt die Zahl in §7, ohne Marke.

**Rückführungen — vorab benennen:**

- `in-progress` → `open` (blockiert): der Handlauf `arm64` zeigt, dass der Client auf dem Host den Server unter Emulation nicht über `--network container:` erreicht; die Form von `SPEC-218` Nr. 5 c geht an den Architect.

## 5. Closure-Trigger

DoD vollständig, Review und Verifikation bestanden, `make gates` grün im Hauptbaum nach dem Merge (frisch gefahren), Closure-Notiz in §7 mit Lerneintrag. **Nicht Teil:** Probelauf und Vorab-Tag auf GitHub; sie setzen einen Push voraus, den nur der User anweist, und stehen im Release-Ablauf.

## 6. Risiken und offene Punkte

- **Ein Fehler der Shell** zeigt sich erst im Probelauf oder im Vorab-Tag. **Ausgang:** weiter offen: Adresse Maintainer, Probelauf vor dem ersten Tag, dann `v1.0.0-rc.1`; alle Schritte gegen echte Dienste bleiben bis dahin ungeprüft.
- **Laufzeit von `release` über 100 Minuten** (`make gates` und `arm64` unter Emulation; Zeitgrenze 150). **Ausgang:** weiter offen: erst der erste Lauf misst sie.
- **Emulation auf dem Entwicklungs-Host** fehlt oder reißt eine Frist von `SPEC-323`. **Ausgang:** weiter offen (Handlauf F3 `arm64` nicht gefahren, Adresse Maintainer); reißt eine Frist, geht die Frage an den Architect, keine Frist wird angehoben (`AGENTS.md` §3.6).
- **Nr. 7 der Übergangsregeln** (`BEO-REPO/kettenslice-neben-belegter-gate-kette-gestartet`, 1×). **Ausgang:** entfallen: die Prüfung beim Start fand keinen anderen Kettenslice in `in-progress/` (§7).
- **`arm64` nie grün gelaufen** (Review F-4): der erste Lauf des Neustarttests `linux/arm64`, von QEMU und Builder ist der Tag `v1.0.0-rc.1`; ein Fehler dort ist rot vor jeder Veröffentlichung und kostet `rc.2`. **Ausgang:** weiter offen (Adresse Maintainer; der erste Tag-Lauf `rc.1` ist der Test); akzeptiertes Negativ `SPEC-218` Nr. 11 g.
- **Wiederholung, Docker-Hub-Recht, Probelauf-Rechte** (Review F-1, F-2, F-5, F-6, F-9): F-1, F-2, F-5 und F-7 sind im Code und im Vertrag behoben (`SPEC-218` Nr. 7 c, d, Nr. 6 d); F-6 und F-9 sind akzeptierte Negative `SPEC-218` Nr. 11 f. **Ausgang:** F-1, F-2, F-5, F-7 entfallen; F-6, F-9 weiter offen. Die Behebung der Abfrage (`index_digest`, drei Antworten) und die Meldung der Wiederholung sind wie die übrige Shell ungefangen (Nr. 11 a).
- **Ein roter oder ausbleibender Lauf von `release` liest kein Wächter** (`BEO-REPO/ci-ergebnis-liest-kein-waechter`, 1×). **Ausgang:** weiter offen: der Release-Ablauf nennt das Lesen als Schritt; Beleg im Register ergänzt.

## 7. Closure-Notiz

Beim Anlegen entstanden aus der Zusammenfassung der vier früheren Release-Pläne (Architect, 2026-12-02; Grund im Drift-Log der [Roadmap](../in-progress/roadmap.md)); Start 2026-12-02 (Planner): Nr. 7 der Übergangsregeln geprüft, kein anderer Kettenslice in `in-progress/`; [slice-csdlv2-speicher-a4](../done/slice-csdlv2-speicher-a4.md) ändert gegen `main` allein `SPEC-122` und eine Datei unter `src/` (weder `Dockerfile` noch `harness/mk/` noch `test-image.sh`). Zweig `slice-release-workflow`, Arbeitsbaum `/Development/odata-recorder-wt-release`.

**Abweichung vom Ablauf (bewusst, wegen des Release-Zeitrahmens):** keine Verifikation. Das Review lief einmal ([Report](../../../reviews/2026-12-02-slice-release-workflow-review.md), Spitze `aef4a2e3`: 0 HIGH, 4 MEDIUM, 3 LOW, 3 INFO); die Fix-Runde `4a206e03` hat keine zweite Prüfrunde. `make gates` ist grün laut Implementer auf `4a206e03`; `main` (`e6ff0fe2`) ist danach gemergt, das Gate im Hauptbaum fährt der Aufrufer (§5). Ohne Block `groessenmarke` (§4); die Zahl von `git diff --numstat` steht nicht in dieser Notiz.

- **Geliefert:** Workflow `release` (Jobs `release`, `tap`, `rauchprobe`, Probelauf über `workflow_dispatch`), Skripte für Vorprüfung, Veröffentlichung, GitHub-Release, Formel und Nachzug in den Tap, Stufen `binaries-bau` und `binaries`, Labels der Stufe `image`, `TEST_IMAGE_PLATTFORM` samt Prüfung der Labels in `test-image.sh`, Vorlagen unter `packaging/homebrew-tap/`, Nachzug der Texte (§3 *Stand der Lieferung*).
- **Befunde des Review:** F-1, F-2, F-5, F-7 behoben; F-3 von Hand rot gesehen (Mutationen in §3); F-4, F-6, F-9 akzeptierte Negative `SPEC-218` Nr. 11; F-8 und F-10 vermerkt (Behandlung im Report).
- **Was ging anders als geplant:** der Handlauf `linux/arm64` lief nicht grün (Host ohne QEMU; die Registrierung ändert den Kernel des gemeinsamen Hosts); die Freigabe des Tap in der Rauchprobe (`SPEC-218` Nr. 6 e) ist nicht umgesetzt; der Vergleich der Binaries läuft vor dem Push über einen Export des Baus.
- **Steering-Loop-Eintrag:** Lerneintrag: Eine Zusage, deren Fänger nur „Gate grün" nennt, braucht vor der Übergabe die von Hand gefahrene Mutation; erst das Review fand die Lücke (F-3). Ein Fehler einer Existenzprüfung ist nicht die Abwesenheit des Geprüften (F-1). Gezählt, nicht verkörpert; Auslöser `BEO-REPO/akzeptiertes-negativ-ohne-folge` (dort schon in `AGENTS.md` §3.15 verkörpert). Benannte Spec-Lücke: keine (`SPEC-218` Nr. 11 trägt die akzeptierten Negative).
- **Beobachtungs-Register (`../observations/`):** `evidence/slice-release-workflow.md` in `BEO-REPO/akzeptiertes-negativ-ohne-folge/` (F-3) und in `BEO-REPO/ci-ergebnis-liest-kein-waechter/` (Lesen des Laufs als Schritt des Release-Ablaufs); kein neuer Eintrag.
- **Folge-Slices:** keine. Offen für den Maintainer: Probelauf, Handlauf `arm64` mit registriertem QEMU, `v1.0.0-rc.1`.
- **Risiken aus §6:** Shell-Fehler weiter offen · Laufzeit weiter offen · Emulation weiter offen · Nr. 7 entfallen · `arm64` weiter offen · F-1, F-2, F-5, F-7 entfallen, F-6, F-9 weiter offen · Lesen des Laufs weiter offen. Alle Schritte gegen echte Dienste sind bis zum Probelauf ungeprüft.
- **Drei Paarungen:** Anker: kein Feld `liegt in`, nichts zu prüfen · Folge-Slice: keiner genannt · Register: die zwei Belege liegen unter `evidence/`, die `state.md` zählen sie.

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** eine Sub-Area, `*` (Kürzel `REPO`); GF.

**Vorgelagert — offene Beobachtungen sichten** (`docs/plan/planning/observations/BEO-REPO/`): `kettenslice-neben-belegter-gate-kette-gestartet` (1×), `ci-ergebnis-liest-kein-waechter` (1×), `image-tag-race-von-allen-worktrees-geteilt` (2×; der Treiber `test-image.sh` trägt die Lauf-Kennung schon), `gate-lauf-stufen-aus-dem-schicht-cache` (verkörpert). Keiner erreicht mit diesem Slice allein 3×.
