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

**Berührte Spec-Stellen:** [SPEC-218](../../../../harness/vertraege/SPEC-218-release.md) Nr. 3 a (Rechte der Jobs `tap` und `rauchprobe`), 5 d und e, 6 c (Assets), 6 d und e, 7 bis 8, 11 b und c, 12 (Vertrag liegt, Architect, 2026-12-02; *Stand:* nicht geliefert).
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
- [ ] **Formel und Tap:** die Vorlage der Formel unter `packaging/` und das Füllen im Programm (vier URLs unter `/releases/download/<Tag>/`, `license "MIT"`, Test auf `odata-recorder version`; Abbruch vor dem Schreiben bei fehlendem oder falschem Digest) liegen mit ihren Tests in `make gates`; die Jobs `tap` und `rauchprobe` stehen in `release.yml` (Rechte, Runner, Zeitgrenze, `HOMEBREW_TAP_GITHUB_TOKEN` allein über `env:`), `make workflow-check` ist grün; die Vorlage der README für das Tap-Repo liegt unter `packaging/` (`SPEC-218` Nr. 3 a, c, d, 5 e, 6 d und e).
- [ ] **Nachzug:** *Stand* in `SPEC-218`, die Werkzeuge-Tabelle und *Nicht behauptet* in `harness/README.md`, der [Release-Ablauf](../../../maintainer/releasing.md) und der Satz zu Homebrew im Benutzerhandbuch (`SPEC-218` Nr. 12), die Gegenproben, soweit eine neue Zeile in `GATE_CHECKS` oder ein neuer Fall entsteht (`SPEC-102`).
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
| `harness/mk/release.mk` | update | Ziele für die vier Binaries (`GOOS`, `GOARCH`, netzlos, `CGO_ENABLED=0`, Flags der Stufe `build`) und für `SHA256SUMS`; Image und Digest per Pin (`SPEC-218` Nr. 5 d) | <!-- d-check:ignore (geplante Datei, entsteht mit dem Code) -->
| `Dockerfile` | update | Stufe für die Binaries je Ziel, soweit das Fragment sie nicht aus der Stufe `build` über `GOOS` und `GOARCH` fährt |
| `tools/release/` (Modul aus dem Slice davor) | update | Build-Information je Binary, Vergleich mit dem Binary im Index, `SHA256SUMS` (Format von `sha256sum`), Füllen der Formel aus Tag und Digests, Abbruch vor dem Schreiben (`SPEC-218` Nr. 5 d und e) |
| `tools/release/*_test.go` | update | Fänger je Zeile der Tabelle (§3) und je Zelle des Rasters (§6): Digest fehlt, kein Hex, falsche Länge, doppelt, vier URLs mit diesem Tag |
| `packaging/` (Name Vorschlag des Architect) | neu | Vorlage der Formel `odata-recorder.rb` und Vorlage der README des Tap-Repos; neben `packaging/dockerhub/` |
| `.github/workflows/release.yml` | update | Jobs `tap` (nur stabiler Tag, nach `release`) und `rauchprobe` (`macos-15`, nach `tap`), Assets am Release (`SPEC-218` Nr. 3, 6 c bis e) |
| `tools/gegenproben/`, `tools/harness/gegenproben-eingabe.sh`, `harness/mk/gegenproben.mk`, `harness/gegenproben.stempel` | update, soweit neue Fälle | Gegenproben zu geänderten Gates; der Stempel gehört dem Integrationsschritt |
| `.dockerignore` | update, soweit nötig | `packaging/` in der Eingabe der Stufe des Programms, falls dessen Tests die Vorlage lesen |
| `harness/vertraege/SPEC-218-release.md`, `harness/vertraege/README.md` | update (*Stand*) | Nachzug mit der Lieferung (`SPEC-218` Nr. 12, `AGENTS.md` §3.9) |
| `harness/README.md`, `docs/maintainer/releasing.md`, `docs/user/benutzerhandbuch.md` | update | Werkzeuge-Tabelle und *Nicht behauptet*; *Stand* und Checkliste des Release-Ablaufs (README des Tap-Repos); Satz zu Homebrew (`make handbuch-check`, `SPEC-200`) |

**Ansatz:**

- Das Programm bleibt das eine Modul unter `tools/`; es bekommt Operationen für Binaries, Prüfsummen und Formel und liest keine Netzquelle. Die Formel entsteht aus der Vorlage, die Tests lesen die Vorlage und die Formel byte-genau (Ort in §6, Architect).
- Der Job `tap` lädt die Formel aus dem Release, nicht aus dem Arbeitsbaum (`SPEC-218` Nr. 6 d): der Test des Programms kann dies nicht belegen, die Zeile bleibt unter *Ungeprüft* von `SPEC-218` Nr. 11 a.
- Die Tabelle *Zusage · Fänger* und das Raster (§6) schreibt der Architect vor dem ersten Code-Commit.

**Tabelle *Zusage · Fänger*** (`AGENTS.md` §3.15; Spalten nach `SPEC-128` Nr. 3 a: `Nr.`, `Zusage`, `Fänger`, `Mutation`, `Klasse`; füllt der Architect): folgt.

**Reihenfolge der Rollen nach dem Start**, jede in frischem Kontext: Architect (Tabelle, Raster, Pfade des Blocks, erwarteter Produktcode) → Planner (Marke, eigener Commit, vor dem ersten Code-Commit) → Implementer → Reviewer → Fixes (Klasse, `AGENTS.md` §3.17) → Verifier → Planner (Closure).

**Betriebsregeln für alle Rollen:** wie in [slice-release-workflow-images](slice-release-workflow-images.md) §3.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`open` → `in-progress`): [slice-release-workflow-images](slice-release-workflow-images.md) liegt in `done/` und ist nach `main` gemergt (der Slice erweitert dessen Workflow, Fragment und Programm); kein anderer Slice der Gate-Kette liegt in `in-progress/` ([Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln) Nr. 7); Vertrag samt Tabelle *Zusage · Fänger*, Raster (§6), Pfaden des Blocks, `produktcode` und `fakes` stehen vor dem Start im Plan (Architect, Adresse §6); danach setzt der Planner die Marke nach `SPEC-128` Nr. 1 vor dem ersten Code-Commit. Der Start-Commit ist ein reiner `git mv`; Zweig `slice-release-homebrew` von `main` im Worktree `/Development/odata-recorder-wt-release`.

**Reihenfolge der Kette** (Planner, 2026-12-02): unmittelbar nach `slice-release-workflow-images`, vor den weiteren noch nicht gestarteten Kettenslices; deren Reihenfolge untereinander bleibt.

**Leser beim Start:** der Planner wiederholt die Suche aus §4 von [slice-release-workflow-images](slice-release-workflow-images.md) gegen den Stand von `main` nach dessen Merge und ergänzt hier, was neu entstanden ist (Bau der Binaries: Leser von `Dockerfile`, `release.mk`, `tools/release`, `.d-check-workflows.yml`, `docs/user/benutzerhandbuch.md`); die Formel und das README des Tap-Repos haben keinen Leser im Repo außer dem Programm und seinen Tests.

**Größenmarke:** Prosa, kein Block, bis der Architect seinen Teil geliefert hat; die Marke setzt der Planner vor dem ersten Code-Commit nach `SPEC-128` Nr. 1 und `AGENTS.md` §3.14. Erwartet ist ein mittlerer Slice (Programm mit Tests über Prüfsummen und Formel, Fragment, zwei Jobs); die Schnittfrage entscheidet die Schätzung des Architect.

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

- **Der Teil des Architect für diesen Plan liegt nicht vor:** Tabelle *Zusage · Fänger* (§3), Raster *Operation × Argumentart* (`AGENTS.md` §3.16), Pfade des Blocks, `produktcode` und `fakes`. Die Operationen sind *Binaries bauen*, *Build-Information prüfen*, *Binary mit dem im Index vergleichen*, *`SHA256SUMS` schreiben*, *Formel füllen* (Digest fehlt, kein Hex, falsche Länge, doppelter oder fremder Name, Tag ohne Vorabteil gegen mit), *Tap schreiben* (nur bei Änderung, Abbruch bei Wiederholung), *Rauchprobe* (Version gleich, Homebrew verlangt die Freigabe des Tap). **Ausgang:** offen — Adresse: Architect (frischer Kontext), vor dem Start-Commit.
- **Fragen an den Architect:** (a) Wo gilt die Vorprüfung des Tap-Geheimnisses für stabile Tags, wenn der Slice davor sie ausgelassen hat (Frage (a) in §6 von [slice-release-workflow-images](slice-release-workflow-images.md))? Der Slice führt sie dann ein; die Antwort steht im Vertrag. (b) Form, Ort und Vorlage der README des Tap-Repos (`SPEC-218`, *Stand*: setzt der Lieferer, falls sie fehlt): wer schreibt sie in das Tap-Repo, der Job `tap` oder der Maintainer von Hand? (c) Wie liest ein Test die Vorlage der Formel (Pfad im Modul, Eingabe der Stufe, `.dockerignore`) und wie wird *byte-gleich dem Binary im Index* geprüft, ohne die Registry im Test zu brauchen? (d) Der Satz des Benutzerhandbuchs zu Homebrew mit seiner Bedingung (nur stabiler Tag, Plattform `darwin` und `linux`, Version) oder „kein Satz“ mit Grund. **Ausgang:** offen — Adresse: Architect, vor dem Start.

**Risiken des Slice:**

- **Nr. 7 der Übergangsregeln, Marke und Schätzung, Beobachtungen zum Lesen des Laufs und zum Zeitbudget:** wie in §6 von [slice-release-workflow-images](slice-release-workflow-images.md) (`BEO-REPO/kettenslice-neben-belegter-gate-kette-gestartet`, `BEO-REPO/marke-beim-start-nicht-gesetzt`, `BEO-REPO/schaetzformel-unterschaetzt-werkzeug-mit-prozessen`, `BEO-REPO/ci-ergebnis-liest-kein-waechter`). **Ausgang:** weiter offen: Prüfung beim Start (§4), Marke nach der Tabelle des Architect.
- **Darwin-Binaries laufen vor der Veröffentlichung nirgends** (`SPEC-218` Nr. 11 b): ein Fehler auf `darwin-amd64` zeigt sich beim Nutzer; die Rauchprobe sieht nur `arm64`. **Ausgang:** weiter offen: akzeptiertes Negativ mit Grund und Folge im Betrieb (die Notiz des Release nennt es), ohne lokalen Fänger; der Closure-Eintrag prüft, dass der Vertrag Grund und Maß nennt.
- **Die Formel ändert sich zwischen zwei Läufen desselben Tags nicht** (Wiederholung, `SPEC-218` Nr. 7 b): das Programm ist deterministisch, der Job `tap` pusht nur bei Änderung; ein Test des Programms fängt das Füllen, nicht das Verhalten des Jobs. **Ausgang:** weiter offen: Zeile des Rasters (Architect), der Job bleibt unter *Ungeprüft* `SPEC-218` Nr. 11 a.
- **Der Test der Formel liest `odata-recorder version` und hängt am Ausgabeformat des Binary** (`odata-recorder <VERSION>`): ändert ein Slice das Format, bricht die Formel erst in der Rauchprobe. **Ausgang:** weiter offen: der Fänger ist der Test des Programms gegen das Format, das `SPEC-323` Nr. 3 für das Image bereits prüft (`run … version`); der Reviewer sucht weitere Leser des Formats (`grep` nach `odata-recorder version`).
- **Die Texte, die die Lieferung nachzieht** (`SPEC-218` Nr. 12, `AGENTS.md` §3.9). **Ausgang:** weiter offen: der Reviewer sucht jede Stelle, die *Stand* oder `nicht geliefert` nennt.

## 7. Closure-Notiz

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Das Beobachtungs-Register · `grundlagen-traceability.md` §Herkunfts-Anker für Steering-Loop-Regeln.

Beim Anlegen entstanden aus dem Schnitt der Release-Slices nach [ADR-0034](../../adr/0034-release-bei-tag-push-image-binaries-homebrew.md) (Planner, 2026-12-02); noch nicht begonnen. Nehmer der Punkte, die [slice-release-workflow-images](slice-release-workflow-images.md) in §1 ausschließt.

## 8. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung.

**Vorgelagert — Sub-Area-Wahl prüfen:** eine Sub-Area, `*` (Kürzel `REPO`); alle berührten Sub-Areas GF (`harness/conventions.md`, Modus-Deklaration).

**Vorgelagert — offene Beobachtungen sichten** (Planner, 2026-12-02, `docs/plan/planning/observations/BEO-REPO/`): Treffer wie in §8 von [slice-release-workflow-images](slice-release-workflow-images.md): `kettenslice-neben-belegter-gate-kette-gestartet` (1×), `marke-beim-start-nicht-gesetzt` (1×), `schaetzformel-unterschaetzt-werkzeug-mit-prozessen` (2×), `ci-ergebnis-liest-kein-waechter` (1×), `gate-lauf-stufen-aus-dem-schicht-cache` (verkörpert). Keiner erreicht mit diesem Slice allein 3×; ein weiterer Beleg zu `schaetzformel-unterschaetzt-werkzeug-mit-prozessen` erreichte die Schwelle.
