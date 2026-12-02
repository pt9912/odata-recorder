# Slice slice-release-homebrew: Das Release trägt vier Binaries und Prüfsummen, und ein stabiler Tag schreibt die Formel in den Tap und besteht die Rauchprobe

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** ohne Welle — wie [slice-release-workflow-images](slice-release-workflow-images.md): der erste Lauf mit einem stabilen Tag gegen Tap und Homebrew setzt einen Push voraus, den nur der User anweist (`SPEC-218` Nr. 11 a), und ist kein Kriterium der Closure. **Kettenslice** (Linie C): er ändert `harness/mk/`, `Dockerfile` und `harness/README.md` (Nr. 7 der [Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln)).

**Bezug:** `LH-RB-03` (Binary aus dem Bau, Version im Binary, Linux-Binary gleich dem im Image), `LH-QA-06` (Reproduzierbarkeit: byte-gleiche Binaries), [ADR-0034](../../adr/0034-release-bei-tag-push-image-binaries-homebrew.md) (Entscheidung; Folgepflicht: Lieferung in zwei Arbeitspaketen, dies ist das zweite).

**Berührte Spec-Stellen:** [SPEC-218](../../../../harness/vertraege/SPEC-218-release.md) Nr. 3 a (Rechte der Jobs `tap` und `rauchprobe`), 5 d und e, 6 c (Assets), 6 d und e, 7 bis 8, 11 b und c, 12, 13 f, 15 (Homebrew) und 16 (Vertrag liegt, Architect, 2026-12-02; *Stand:* nicht geliefert).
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

**Ziel:** Das GitHub-Release trägt vier Binaries (`linux` und `darwin`, je `amd64` und `arm64`) und `SHA256SUMS`, die zwei Linux-Binaries sind byte-gleich dem Binary der Plattform im Index; bei stabilem Tag füllt das Programm die Formel aus Tag und Digests, der Job `tap` schreibt sie in `pt9912/homebrew-odata-recorder`, und die Rauchprobe auf macOS installiert sie und liest die Version (`SPEC-218` Nr. 5 d und e, 6 c bis e, 8).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Prüfen, Bau und Veröffentlichung des Index, Vorprüfung, Probelauf, Wiederholung, GitHub-Release mit Notiz — Bestand von [slice-release-workflow-images](slice-release-workflow-images.md) (Start-Bedingung dieses Slice); dieser Slice erweitert den Job `release` und das Programm, er ändert Reihenfolge und Regeln nicht.
- Ein Eintrag im Tap außer `Formula/odata-recorder.rb` und der README des Tap-Repos, eine Einreichung bei Homebrew-Core, Windows, Pakete `.deb` und `.rpm` — [ADR-0034](../../adr/0034-release-bei-tag-push-image-binaries-homebrew.md) Nr. 8 und Nr. 4.
- Ein Lauf der Darwin-Binaries vor der Veröffentlichung und eine Prüfung auf echter ARM-Hardware — akzeptierte Negative `SPEC-218` Nr. 11 b und c; das Lastenheft sagt macOS nicht zu.
- Der erste Lauf gegen Tap und Homebrew und jeder Push eines Tags — Handlungen des Maintainers und des Users; die Rauchprobe belegt ein Release erst nach der Veröffentlichung und zieht nichts zurück (`SPEC-218` Nr. 6 e).
- Der Text der Docker-Hub-Seite und die Notiz-Datei für einen Tag — wie im Slice davor.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**.

- [ ] **Binaries und Prüfsummen:** das Fragment baut die vier Binaries netzlos, `CGO_ENABLED=0`, mit den Flags der Stufe `build`; das Programm prüft je Binary die Build-Information (`-trimpath`, Ziel-OS und -Architektur, Version im Flag), die Linux-Binaries gegen das Binary im Index, schreibt `SHA256SUMS` und hängt beide ans Release (`SPEC-218` Nr. 5 d, 6 c, 7 b); jede Zeile der Tabelle *Zusage · Fänger* (§3) hat eine vom Implementer rot gesehene Mutation (`AGENTS.md` §3.10, §3.15).
- [ ] **Formel und Tap:** die Vorlage der Formel, eingebettet im Programm unter `tools/release/` (`SPEC-218` Nr. 13 f), und das Füllen im Programm (vier URLs unter `/releases/download/<Tag>/`, `license "MIT"`, Test auf `odata-recorder version`; Abbruch vor dem Schreiben bei fehlendem oder falschem Digest) liegen mit ihren Tests in `make gates`; die Jobs `tap` und `rauchprobe` stehen in `release.yml` (Rechte, Runner, Zeitgrenze, `HOMEBREW_TAP_GITHUB_TOKEN` allein über `env:`), `make workflow-check` ist grün; die Vorlage der README für das Tap-Repo liegt unter `packaging/` (`SPEC-218` Nr. 3 a, c, d, 5 e, 6 d und e).
- [ ] **Nachzug:** *Stand* in `SPEC-218`, die Werkzeuge-Tabelle und *Nicht behauptet* in `harness/README.md`, der [Release-Ablauf](../../../maintainer/releasing.md) und der Satz zu Homebrew im Benutzerhandbuch (`SPEC-218` Nr. 12), die Gegenproben, soweit eine neue Zeile in `GATE_CHECKS` oder ein neuer Fall entsteht (`SPEC-102`).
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
| Fragment `release.mk` unter `harness/mk/` | update | Ziel für die vier Binaries (Stufe des `Dockerfile`, netzlos, `CGO_ENABLED=0`, Flags der Stufe `build`), Prüfung und `SHA256SUMS` im selben Bau (`SPEC-218` Nr. 5 d, e) |
| `Dockerfile` | update | Stufe `release-binaries`: baut die vier Ziele und fährt darin `release buildinfo`, `pruefsummen` und bei stabilem Tag `formel` (Nr. 13 f); Ausgabe als Tar-Strom, kein Mount |
| `tools/release/` (Modul aus [slice-release-pruefprogramm](slice-release-pruefprogramm.md)) | update | Kommandos `buildinfo`, `pruefsummen`, `formel`, `formel-pruefen`, `asset` (Nr. 13 f); die Vorlage der Formel als eingebettete Datei im Modul, die Tests lesen sie über die Einbettung |
| `tools/harness/release.sh` (aus [slice-release-workflow-images](slice-release-workflow-images.md)) | update | Linux-Digests als `erwartet` an `index`, Assets nach `asset`, Kommando für den Job `tap` (laden, `formel-pruefen`, schreiben nur bei Änderung) |
| `packaging/homebrew-tap/` | neu | Vorlage der README des Tap-Repos; der Maintainer überträgt sie von Hand (Nr. 16) |
| `.github/workflows/release.yml` | update | Jobs `tap` (nur stabiler Tag, nach `release`) und `rauchprobe` (`macos-15`, nach `tap`), Assets am Release (`SPEC-218` Nr. 3, 6 c bis e) |
| `tools/gegenproben/` (Fälle zum Treiber, Datei aus dem Slice davor) | update | Fälle für Assets und Job `tap` mit den bestehenden Ersatzprogrammen; der Stempel gehört dem Integrationsschritt |
| `harness/vertraege/SPEC-218-release.md`, `harness/vertraege/README.md` | update (*Stand*) | Nachzug mit der Lieferung (`SPEC-218` Nr. 12, `AGENTS.md` §3.9) |
| `harness/README.md`, `docs/maintainer/releasing.md`, `docs/user/benutzerhandbuch.md` | update | Werkzeuge-Tabelle und *Nicht behauptet*; *Stand* und Checkliste des Release-Ablaufs (README des Tap-Repos); Satz zu Homebrew (`make handbuch-check`, `SPEC-200`) |

**Ansatz:**

- Das Programm bleibt das eine Modul unter `tools/`; es bekommt Operationen für Binaries, Prüfsummen und Formel und liest keine Netzquelle. Die Vorlage ist im Modul eingebettet; die Tests lesen sie über die Einbettung und vergleichen die gefüllte Formel byte-genau.
- *Byte-gleich dem Binary im Index* braucht im Test keine Registry: der Treiber gibt die Digests der zwei Linux-Binaries als `erwartet` an `index` (`SPEC-218` Nr. 13 b), und dessen Vergleich prüft der Slice des Programms. Das Ziehen aus der Registry fängt nur ein Lauf gegen die echten Dienste (Nr. 11 a).
- `buildinfo` liest die Build-Information mit der Standardbibliothek; die Tests bauen je Ziel ein kleines Binary mit der Toolchain der Stufe und den Flags des Falls.
- Der Job `tap` lädt die Formel aus dem Release, nicht aus dem Arbeitsbaum (`SPEC-218` Nr. 6 d); die Aufrufe dort fangen die Fälle zum Treiber über die Ersatzprogramme, die Antworten der echten Dienste bleiben unter Nr. 11 a.

**Tabelle *Zusage · Fänger*** (Architect, 2026-12-02):

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| H1 | `buildinfo` ist ein Befund bei fehlendem `-trimpath`, anderem Ziel-OS, anderer Architektur, `CGO_ENABLED` ungleich `0`, fehlendem oder anderem `-X main.version=` (Nr. 13 f), als Schleife über Verstoß × die vier Ziele; der Gutfall je Ziel ist grün | Test baut je Fall ein kleines Binary | Prüfung der Architektur entfernt; Version als Präfix verglichen | andere |
| H2 | `pruefsummen`: Format von `sha256sum`, nach Namen sortiert, genau die vier Namen; fehlender, weiterer oder doppelter Name ist ein Befund (Nr. 13 f) | Schleife über die Formen, bytegleiche Ausgabe | Sortierung entfernt; fünfter Name angenommen | andere |
| H3 | `formel` bricht ohne Ausgabe ab bei fehlendem Namen je Plattform, doppeltem, fremdem Namen, Digest mit 63 oder 65 Zeichen, Großbuchstaben, Nicht-Hex, und bei Tag mit Vorabteil (Nr. 5 e, 13 f) | Schleife über die Formen, stdout leer | Ausgabe vor der Prüfung; Großbuchstaben angenommen | andere |
| H4 | Die gefüllte Formel ist bytegleich der erwarteten: vier URLs mit dem Tag, jeder Digest an seiner Plattform, `license "MIT"`, Test auf `odata-recorder version` (Nr. 5 e); zwei vertauschte Digests sind ungleich | bytegleicher Vergleich, Fall mit vertauschten Digests | Digests von `darwin-arm64` und `darwin-amd64` vertauscht | andere |
| H5 | `formel-pruefen`: genau vier `url`-Zeilen unter `/releases/download/<Tag>/`; drei, fünf, ein fremder Tag und ein Tag als Präfix eines anderen (`v1.0.0` gegen `v1.0.0-rc.1`) sind Befunde (Nr. 13 f) | Schleife | Präfix-Vergleich statt ganzer Pfad | andere |
| H6 | `asset`: ohne vorhandenes Asset `hochladen`, gleicher Digest `bleibt`, anderer Digest Befund (Nr. 7 b, 13 f) | Test je Fall | anderer Digest als `hochladen` | andere |
| H7 | Die Stufe `release-binaries` baut netzlos mit `CGO_ENABLED=0` und den Flags der Stufe `build`, prüft jedes Binary mit `buildinfo` und ist rot bei einem Befund (Nr. 5 d) | Fall der Gegenproben mit einem Binary ohne `-trimpath` | Aufruf von `buildinfo` entfernt | andere |
| H8 | Der Treiber gibt die Digests der Linux-Binaries als `erwartet` an `index` (Nr. 5 d, 13 b) | Fall zum Treiber: Eingabe des Programms trägt beide | allein `linux/amd64` übergeben | andere |
| H9 | Assets nach dem Release-Text; die Formel nur bei stabilem Tag; jedes Asset nach der Entscheidung von `asset` (Nr. 6 c, 7 b, 8) | Fälle zum Treiber je Art des Tags und je Antwort von `asset` | Formel bei Vorab-Tag; Hochladen trotz Befund | andere |
| H10 | Job `tap`: lädt die Formel aus dem Release, `formel-pruefen`, schreibt allein `Formula/odata-recorder.rb`, pusht nur bei Änderung (Nr. 6 d, 16) | Fälle zum Treiber mit Ersatz für `git` und `gh` (gleich, geändert, Prüfung rot) | Push ohne Änderung; Schreiben vor der Prüfung | andere |
| H11 | Pins der neuen Jobs | `make workflow-check` | ungepinntes `uses:` | andere |
| H12 | Rechte, Runner, Zeitgrenze, `HOMEBREW_TAP_GITHUB_TOKEN` allein über `env:` (Nr. 3) | akzeptiertes Negativ: allein das Review (4 von 4 Zusagen ungefangen) | — | andere |
| H13 | Rauchprobe: Installation und Version auf `macos-15` (Nr. 6 e) | akzeptiertes Negativ `SPEC-218` Nr. 11 a (1 von 1 ungefangen, erst im Lauf) | — | andere |
| H14 | Darwin-Binaries vor der Veröffentlichung nicht ausgeführt | akzeptiertes Negativ `SPEC-218` Nr. 11 b (2 von 4 Zielen ohne Lauf) | — | andere |

**Reihenfolge der Rollen nach dem Start**, jede in frischem Kontext: Planner (Marke, eigener Commit, vor dem ersten Code-Commit) → Implementer → Reviewer → Fixes (Klasse, `AGENTS.md` §3.17) → Verifier → Planner (Closure).

**Betriebsregeln für alle Rollen:** wie in [slice-release-workflow-images](slice-release-workflow-images.md) §3.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`open` → `in-progress`): [slice-release-workflow-images](slice-release-workflow-images.md) liegt in `done/` (und mit ihm [slice-release-pruefprogramm](slice-release-pruefprogramm.md), dessen Modul dieser Slice erweitert) und ist nach `main` gemergt (der Slice erweitert dessen Workflow, Fragment und Programm); kein anderer Slice der Gate-Kette liegt in `in-progress/` ([Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln) Nr. 7); Vertrag samt Tabelle *Zusage · Fänger*, Raster (§6), Pfaden des Blocks, `produktcode` und `fakes` stehen vor dem Start im Plan (Architect, Adresse §6); danach setzt der Planner die Marke nach `SPEC-128` Nr. 1 vor dem ersten Code-Commit. Der Start-Commit ist ein reiner `git mv`; Zweig `slice-release-homebrew` von `main` im Worktree `/Development/odata-recorder-wt-release`.

**Reihenfolge der Kette** (Planner, 2026-12-02): unmittelbar nach `slice-release-workflow-images`, vor den weiteren noch nicht gestarteten Kettenslices; deren Reihenfolge untereinander bleibt.

**Leser beim Start:** der Planner wiederholt die Suche aus §4 von [slice-release-workflow-images](slice-release-workflow-images.md) gegen den Stand von `main` nach dessen Merge und ergänzt hier, was neu entstanden ist (Bau der Binaries: Leser von `Dockerfile`, `release.mk`, `tools/release`, `.d-check-workflows.yml`, `docs/user/benutzerhandbuch.md`); die Formel und das README des Tap-Repos haben keinen Leser im Repo außer dem Programm und seinen Tests.

**Größenmarke** (Teil des Architect, 2026-12-02): 14 Zeilen `andere`; `fakes` 0 (die Ersatzprogramme für `docker`, `git` und `gh` bringt [slice-release-workflow-images](slice-release-workflow-images.md)); `produktcode` 480 (Programm rund 260, Vorlage 40, Treiber rund 80, Fragment, Stufe und Workflow rund 80, README des Tap 20). *S* = 1600, keine Schnittfrage. Die Marke setzt der Planner vor dem ersten Code-Commit nach `SPEC-128` Nr. 1 und `AGENTS.md` §3.14.

```groessenmarke
pfad: tools/release/
pfad: tools/harness/release.sh
pfad: harness/mk/release.mk
pfad: .github/workflows/release.yml
pfad: Dockerfile
pfad: packaging/homebrew-tap/
pfad: tools/gegenproben/release_treiber.go
pfad: tools/gegenproben/release_treiber_test.go
pfad: tools/gegenproben/release.go
pfad: tools/gegenproben/release_test.go
produktcode: 480
fakes: 0
teilt: tools/release/ | slice-release-pruefprogramm | derselbe Modul-Ordner, nacheinander in der Kette; dieser Slice startet erst nach jenem in done/
```

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): die Marke liegt nach `SPEC-128` über der Schnittgrenze; Naht wäre Binaries und Prüfsummen gegen Formel, Tap und Rauchprobe, sofern beide keinen Mechanismus teilen (die Formel liest die Digests aus `SHA256SUMS`).
- `in-progress` → `open` (blockiert): der Architect gibt eine Randform zurück, die eine ADR braucht, oder [slice-release-workflow-images](slice-release-workflow-images.md) liegt nicht in `done/`.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

DoD vollständig, Review und Verifikation bestanden, `make gates` grün im Hauptbaum nach dem Merge (frisch gefahren, nicht aus dem Schichten-Cache gelesen, `BEO-REPO/gate-lauf-stufen-aus-dem-schicht-cache`), Closure-Notiz in §7 mit Lerneintrag (geschärfte Regel, neuer Sensor oder benannte Spec-Lücke in `SPEC-218`). **Nicht Teil des Triggers:** ein Lauf mit stabilem Tag gegen Tap und Homebrew; er setzt einen Push voraus, den nur der User anweist (`SPEC-218` Nr. 11 a).

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

**Rückfrage an den Architect** (Planner, 2026-12-02, vor dem Start; `AGENTS.md` §3.13):

- **Der Teil des Architect für diesen Plan liegt nicht vor:** Tabelle *Zusage · Fänger* (§3), Raster *Operation × Argumentart* (`AGENTS.md` §3.16), Pfade des Blocks, `produktcode` und `fakes`. Die Operationen sind *Binaries bauen*, *Build-Information prüfen*, *Binary mit dem im Index vergleichen*, *`SHA256SUMS` schreiben*, *Formel füllen* (Digest fehlt, kein Hex, falsche Länge, doppelter oder fremder Name, Tag ohne Vorabteil gegen mit), *Tap schreiben* (nur bei Änderung, Abbruch bei Wiederholung), *Rauchprobe* (Version gleich, Homebrew verlangt die Freigabe des Tap). **Ausgang:** eingetreten (Architect, 2026-12-02): Tabelle in §3, Raster unten, Block in §4.
- **Fragen an den Architect:** (a) Wo gilt die Vorprüfung des Tap-Geheimnisses für stabile Tags, wenn der Slice davor sie ausgelassen hat (Frage (a) in §6 von [slice-release-workflow-images](slice-release-workflow-images.md))? Der Slice führt sie dann ein; die Antwort steht im Vertrag. (b) Form, Ort und Vorlage der README des Tap-Repos (`SPEC-218`, *Stand*: setzt der Lieferer, falls sie fehlt): wer schreibt sie in das Tap-Repo, der Job `tap` oder der Maintainer von Hand? (c) Wie liest ein Test die Vorlage der Formel (Pfad im Modul, Eingabe der Stufe, `.dockerignore`) und wie wird *byte-gleich dem Binary im Index* geprüft, ohne die Registry im Test zu brauchen? (d) Der Satz des Benutzerhandbuchs zu Homebrew mit seiner Bedingung (nur stabiler Tag, Plattform `darwin` und `linux`, Version) oder „kein Satz“ mit Grund. **Ausgang:** entschieden (Architect, 2026-12-02): (a) die Vorprüfung des Tap liefert schon der Slice davor (`SPEC-218` Nr. 4 c); dieser Slice ändert sie nicht. (b) Die Vorlage liegt unter `packaging/homebrew-tap/README.md`, der Maintainer überträgt sie einmal von Hand; der Job `tap` schreibt allein die Formel (Nr. 16). (c) Die Vorlage der Formel ist im Modul eingebettet, die Tests lesen sie darüber, `.dockerignore` bleibt; der Vergleich mit dem Binary im Index läuft über `index` mit den Digests der Linux-Binaries als `erwartet`, ohne Registry im Test (Nr. 13 b, f; §3 *Ansatz*). (d) ein Absatz nach Nr. 15: `brew install pt9912/odata-recorder/odata-recorder`, Linux und macOS je `amd64` und `arm64`, nur stabile Versionen, macOS nicht geprüft; Inline-Code, keine Versionsnummer.

**Raster *Operation × Argumentart*** (`AGENTS.md` §3.16; Architect, 2026-12-02; Ort je Zelle in `SPEC-218`):

| Operation | fehlend | leer | unbekannt oder fremd | Abbruch | Wiederholung |
|---|---|---|---|---|---|
| Binaries bauen und `buildinfo` | Ziel fehlt: `pruefsummen` meldet den Namen (Nr. 13 f) | leere Datei: keine Build-Information, Befund (Nr. 13 f) | fremdes Ziel: Befund (Nr. 13 f) | Bau rot, nichts veröffentlicht vor dem Push (Nr. 5) | reproduzierbar, gleiche Bytes (Nr. 5 g) |
| `pruefsummen` | Name fehlt: Befund (Nr. 13 f) | ohne Zeilen: Befund je Name (Nr. 13 f) | weiterer oder doppelter Name: Befund; Digest nicht 64 Hex: Eingabefehler (Nr. 13) | gilt nicht: kein Zustand (Nr. 13) | gleiche Ausgabe (Nr. 13) |
| `formel` | Digest fehlt: Befund, keine Ausgabe (Nr. 5 e) | leere `SHA256SUMS`: wie fehlend (Nr. 13 f) | fremder Name, falsche Form, Tag mit Vorabteil: Befund (Nr. 13 f) | gilt nicht (Nr. 13) | gleiche Formel (Nr. 13) |
| `formel-pruefen` | `url`-Zeile fehlt: Befund (Nr. 13 f) | leere Formel: Befund (Nr. 13 f) | fremder Tag: Befund (Nr. 13 f) | gilt nicht (Nr. 13) | gleiche Ausgabe (Nr. 13) |
| `asset` | kein Asset: `hochladen` (Nr. 13 f) | `<neu>` leer: Aufruffehler (Nr. 13) | anderer Digest: Befund (Nr. 7 b) | gilt nicht (Nr. 13) | gleicher Digest: `bleibt` (Nr. 7 b) |
| Job `tap` | Formel im Release fehlt: rot, Meldung nach `stand` (Nr. 7 a) | wie fehlend | Formel eines anderen Tags: `formel-pruefen` rot (Nr. 6 d) | Meldung nach `stand` (Nr. 7 a) | gleiche Formel: kein Push (Nr. 6 d, 7 b) |
| Rauchprobe | gilt nicht: nach `tap` | gilt nicht | andere Version: rot, nichts zurückgezogen (Nr. 6 e) | rot (Nr. 6 e) | neuer Lauf des Jobs, gleiche Prüfung |

**Risiken des Slice:**

- **Nr. 7 der Übergangsregeln, Marke und Schätzung, Beobachtungen zum Lesen des Laufs und zum Zeitbudget:** wie in §6 von [slice-release-workflow-images](slice-release-workflow-images.md) (`BEO-REPO/kettenslice-neben-belegter-gate-kette-gestartet`, `BEO-REPO/marke-beim-start-nicht-gesetzt`, `BEO-REPO/schaetzformel-unterschaetzt-werkzeug-mit-prozessen`, `BEO-REPO/ci-ergebnis-liest-kein-waechter`). **Ausgang:** weiter offen: Prüfung beim Start (§4), Marke nach der Tabelle des Architect.
- **Darwin-Binaries laufen vor der Veröffentlichung nirgends** (`SPEC-218` Nr. 11 b): ein Fehler auf `darwin-amd64` zeigt sich beim Nutzer; die Rauchprobe sieht nur `arm64`. **Ausgang:** weiter offen: akzeptiertes Negativ mit Grund und Folge im Betrieb (die Notiz des Release nennt es), ohne lokalen Fänger; der Closure-Eintrag prüft, dass der Vertrag Grund und Maß nennt.
- **Die Formel ändert sich zwischen zwei Läufen desselben Tags nicht** (Wiederholung, `SPEC-218` Nr. 7 b): das Programm ist deterministisch, der Job `tap` pusht nur bei Änderung; ein Test des Programms fängt das Füllen, nicht das Verhalten des Jobs. **Ausgang:** weiter offen: Zeile des Rasters (Architect), der Job bleibt unter *Ungeprüft* `SPEC-218` Nr. 11 a.
- **Der Test der Formel liest `odata-recorder version` und hängt am Ausgabeformat des Binary** (`odata-recorder <VERSION>`): ändert ein Slice das Format, bricht die Formel erst in der Rauchprobe. **Ausgang:** weiter offen: der Fänger ist der Test des Programms gegen das Format, das `SPEC-323` Nr. 3 für das Image bereits prüft (`run … version`); der Reviewer sucht weitere Leser des Formats (`grep` nach `odata-recorder version`).
- **Die Texte, die die Lieferung nachzieht** (`SPEC-218` Nr. 12, `AGENTS.md` §3.9). **Ausgang:** weiter offen: der Reviewer sucht jede Stelle, die *Stand* oder `nicht geliefert` nennt.

**Ausgang jedes Risikos dieses Abschnitts** (Architect, 2026-12-02): entfallen — der Gegenstand geht ohne Lieferung an [slice-release-workflow](../in-progress/slice-release-workflow.md) (§7); was dort weiter gilt (Darwin ungeprüft, Fehler der Shell, Nr. 7 der Übergangsregeln), führen dessen §3 und §6 neu. Die Fragen an den Architect hier sind beantwortet oder mit dem Programm entfallen ([ADR-0035](../../adr/0035-release-vorpruefung-als-shell-ohne-programm-und-gate.md)).

## 7. Closure-Notiz

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Das Beobachtungs-Register · `grundlagen-traceability.md` §Herkunfts-Anker für Steering-Loop-Regeln.

Beim Anlegen entstanden aus dem Schnitt der Release-Slices nach [ADR-0034](../../adr/0034-release-bei-tag-push-image-binaries-homebrew.md) (Planner, 2026-12-02); nie gestartet. Nehmer der Punkte, die [slice-release-workflow-images](slice-release-workflow-images.md) in §1 ausschließt.

**Gegenstand:** übernommen von [slice-release-workflow](../in-progress/slice-release-workflow.md) (Architect, 2026-12-02, Auftrag des Users: ein Slice, keine Welle, kein Programm; [ADR-0035](../../adr/0035-release-vorpruefung-als-shell-ohne-programm-und-gate.md)). Geliefert ist nichts; die Liefer-Punkte der DoD bleiben leer.

**Lerneintrag:** wie in §7 von [slice-release-workflow-images](slice-release-workflow-images.md).

**Register:** keine Beobachtung angefallen.

## 8. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung.

**Vorgelagert — Sub-Area-Wahl prüfen:** eine Sub-Area, `*` (Kürzel `REPO`); alle berührten Sub-Areas GF (`harness/conventions.md`, Modus-Deklaration).

**Vorgelagert — offene Beobachtungen sichten** (Planner, 2026-12-02, `docs/plan/planning/observations/BEO-REPO/`): Treffer wie in §8 von [slice-release-workflow-images](slice-release-workflow-images.md): `kettenslice-neben-belegter-gate-kette-gestartet` (1×), `marke-beim-start-nicht-gesetzt` (1×), `schaetzformel-unterschaetzt-werkzeug-mit-prozessen` (2×), `ci-ergebnis-liest-kein-waechter` (1×), `gate-lauf-stufen-aus-dem-schicht-cache` (verkörpert). Keiner erreicht mit diesem Slice allein 3×; ein weiterer Beleg zu `schaetzformel-unterschaetzt-werkzeug-mit-prozessen` erreichte die Schwelle.
