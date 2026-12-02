# Slice slice-release-image-plattform: Der Neustarttest läuft je Plattform, und das Image trägt drei geprüfte Labels

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** ohne Welle — wie [slice-release-workflow-images](slice-release-workflow-images.md). **Kettenslice** (Linie C): er ändert `Dockerfile`, `harness/mk/`, `tools/harness/test-image.sh` und die Gegenproben (Nr. 7 der [Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln)).

**Bezug:** `LH-QA-06`, `LH-RB-03` (Neustarttest, byte-gleiches Binary je Plattform), [ADR-0034](../../adr/0034-release-bei-tag-push-image-binaries-homebrew.md) Nr. 3 (zweiter von vier Teilen nach dem Schnitt vor dem Code).

**Berührte Spec-Stellen:** [SPEC-218](../../../../harness/vertraege/SPEC-218-release.md) Nr. 5 c, f · [SPEC-323](../../../../harness/vertraege/SPEC-323-test-image.md) Nr. 3 (Prüfung der Labels) und der Parameter der Plattform · [SPEC-322](../../../../spec/spezifikation.md#spec-322--laufzeit-image-inhalt-nutzer-datenverzeichnis-start-und-stopp) (Labels, *Ungeprüft* „andere Plattform“) · [SPEC-102](../../../../harness/vertraege/SPEC-102-gegenproben.md) (Fälle zu `test-image`).
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie
(Baseline-Regelwerk `grundlagen-referenz-richtung.md`
§Referenz-Richtung (SDP), `grundlagen-source-precedence.md` §ID-Schema als Klammer).

**Verantwortlich:** —

**Autor:** pt9912 (Architect, Schnitt vor dem Code aus [slice-release-workflow-images](slice-release-workflow-images.md), §4). **Datum:** 2026-12-02.

---

## 1. Ziel und Abgrenzung

**Ziel:** `make test-image TEST_IMAGE_PLATTFORM=linux/arm64` fährt den Neustarttest mit dem Server auf `arm64` und dem Client auf der Plattform des Hosts, ohne Wert bleibt alles wie heute (`SPEC-218` Nr. 5 c); die Stufe `image` trägt genau drei Labels, und der Neustarttest prüft sie (Nr. 5 f). Übernommen aus [slice-release-workflow-images](slice-release-workflow-images.md) (Geber): Labels, Parameter der Plattform, Nachzug von `SPEC-322` und `SPEC-323`.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Bau des Index mit BuildKit und Veröffentlichung — [slice-release-workflow-images](slice-release-workflow-images.md); dieser Slice baut mit dem Daemon des Hosts wie heute.
- Registrieren der Emulation im Gate — `make gates` fährt `test-image` ohne Wert; die Emulation registriert allein der Workflow (Nr. 5 b).

## 2. Definition of Done

- [ ] **Parameter und Labels:** der Treiber nimmt `PLATTFORM` nach `SPEC-218` Nr. 5 c, die Stufe `image` trägt die Labels nach Nr. 5 f, der Treiber prüft sie (`SPEC-323` Nr. 3); jede Zeile der Tabelle *Zusage · Fänger* (§3) hat eine vom Implementer rot gesehene Mutation.
- [ ] **Handlauf `arm64`** auf dem Entwicklungs-Host nach Nr. 5 c mit Beleg (Zeit, Last, Messender) oder das Negativ L6 mit Grund.
- [ ] **Nachzug:** `SPEC-322`, `SPEC-323` (*Stand*), `SPEC-102` (Fälle), `harness/README.md` (Zeile `make test-image`, *Nicht behauptet*).
- [ ] `make gates` grün.
- [ ] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register (`../observations/`) fortgeschrieben; keine Beobachtung angefallen ist ebenfalls eine Antwort und wird in §7 notiert.
- [x] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [x] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `tools/harness/test-image.sh`, `harness/mk/image.mk` | update | Variable `TEST_IMAGE_PLATTFORM`, Umgebung `PLATTFORM`, `--platform` je Aufruf nach Nr. 5 c; Prüfung der Labels |
| `Dockerfile` | update | Stufe `image`: drei `LABEL`, `org.opencontainers.image.version` aus `ARG VERSION` |
| `tools/gegenproben/testimage.go`, `testimage_test.go` | update | Fälle zu Parameter und Labels; Ersatz-`docker` liefert `Config.Labels` |
| `tests/e2e/image_test.go` | unverändert erwartet | der Client läuft auf dem Host; ändert sich nur, wenn der Handlauf es verlangt |
| `spec/spezifikation.md` (`SPEC-322`), `harness/vertraege/` | update | Nachzug |

**Tabelle *Zusage · Fänger*** (Architect, 2026-12-02):

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| L1 | Ohne Wert oder leer: kein `--platform` in irgendeinem Aufruf, Aufrufliste wie heute (Nr. 5 c) | die bestehenden Fälle 226 bis 236 unverändert grün, dazu ein Fall mit `PLATTFORM=` leer | `--platform linux/amd64` immer gesetzt | andere |
| L2 | `linux/amd64` und `linux/arm64`: `--platform` an beiden Bauten der Stufe `image` und an `create` und `run` der Rollen `server`, `pruefung`, `zweit`, `version`; Bau und Start des Client ohne (Nr. 5 c) | Fall je Wert, Aufrufliste gegen Soll als Schleife über Wert × Aufruf | Client mit `--platform`; zweiter Bau ohne | andere |
| L3 | Jeder andere Wert (`arm64`, `linux/arm64/v8`, `linux/386`, `linux/ARM64`, Leerraum vorn oder hinten) gibt Text, Exit 2 und keinen Aufruf von `docker` (Nr. 5 c) | Fall je Wert, Protokoll leer | Prüfung nach dem ersten Aufruf | andere |
| L4 | Je Label fehlt oder anderer Wert, und ein weiteres Label, ist rot `Label <Name>` (Nr. 5 f) | Fälle mit Ersatz-`docker`, Schleife Label × Verstoß | Prüfung von `version` entfernt | andere |
| L5 | Die echte Stufe `image` trägt die drei Labels mit `VERSION` | `make test-image` (Prüfung L4 am gebauten Image) | `LABEL` mit fester Version `dev` | andere |
| L6 | Der Lauf `arm64` gelingt mit echtem Daemon unter Emulation | Handlauf des Implementers mit Beleg; ohne Emulation auf dem Host akzeptiertes Negativ, Beleg dann erst im Workflow (`SPEC-218` Nr. 11 a) | — | andere |

## 4. Trigger

**Start** (`open` → `in-progress`): [slice-release-pruefprogramm](slice-release-pruefprogramm.md) liegt in `done/` (Kette, nie zugleich); kein anderer Slice der Gate-Kette in `in-progress/` (Übergangsregeln Nr. 7); der Planner setzt die Marke vor dem ersten Code-Commit.

**Größenmarke** (Teil des Architect, 2026-12-02): 6 Zeilen `andere`; `fakes` 0 (das Ersatz-`docker` der Fälle 226 bis 236 besteht); `produktcode` 45. *S* = 525, keine Schnittfrage.

```groessenmarke
pfad: tools/harness/test-image.sh
pfad: harness/mk/image.mk
pfad: Dockerfile
pfad: tools/gegenproben/testimage.go
pfad: tools/gegenproben/testimage_test.go
pfad: tests/e2e/image_test.go
produktcode: 45
fakes: 0
```

**Rückführungen — vorab benennen:**

- `in-progress` → `open` (blockiert): der Handlauf zeigt, dass der Client auf einer anderen Plattform als der Server nicht über `--network container:` erreichbar ist; dann geht die Form von Nr. 5 c an den Architect.

## 5. Closure-Trigger

DoD vollständig, Review und Verifikation bestanden, `make gates` grün im Hauptbaum nach dem Merge (frisch gefahren), Closure-Notiz in §7 mit Lerneintrag.

## 6. Risiken und offene Punkte

**Raster *Operation × Argumentart*** (Architect, 2026-12-02):

| Operation | fehlend | leer | unbekannt oder fremd | Abbruch | Wiederholung |
|---|---|---|---|---|---|
| `PLATTFORM` lesen | wie heute (Nr. 5 c) | wie heute (Nr. 5 c) | Exit 2 vor `docker` (Nr. 5 c) | gilt nicht: noch kein Aufruf | gilt nicht: Lauf-Kennung je Lauf (`SPEC-323` Nr. 2 b) |
| Bau und Start mit Plattform | gilt nicht: Wert steht | gilt nicht | Emulation fehlt: rot an der Stelle, an der `docker` scheitert (Nr. 5 c) | Aufräumen wie heute (`SPEC-323` Nr. 6) | wie heute (`SPEC-323` Nr. 2 b) |
| Labels prüfen | rot `Label <Name>` (Nr. 5 f) | leerer Wert: rot (Nr. 5 f) | weiteres Label: rot (Nr. 5 f) | wie heute (`SPEC-323` Nr. 6) | gleiche Prüfung |

**Risiken des Slice:**

- **Emulation auf dem Entwicklungs-Host** fehlt oder ist langsam; der Neustarttest unter `arm64` reißt eine Frist von `SPEC-323`. **Ausgang:** weiter offen: Handlauf L6 mit Zeit; reißt eine Frist, geht die Frage an den Architect, keine Frist wird angehoben (`AGENTS.md` §3.6).
- **Nr. 7 der Übergangsregeln, Marke** wie in [slice-release-workflow-images](slice-release-workflow-images.md) §6. **Ausgang:** weiter offen: Prüfung beim Start.

**Ausgang jedes Risikos dieses Abschnitts** (Architect, 2026-12-02): entfallen hier — die Emulation auf dem Entwicklungs-Host führt [slice-release-workflow](../in-progress/slice-release-workflow.md) §6 neu, Nr. 7 der Übergangsregeln ebenso.

## 7. Closure-Notiz

Beim Anlegen entstanden aus dem Schnitt vor dem Code (Architect, 2026-12-02); nie gestartet.

**Gegenstand:** übernommen von [slice-release-workflow](../in-progress/slice-release-workflow.md) (Parameter der Plattform und Labels, dort F1 bis F3). Geliefert ist nichts; die Liefer-Punkte der DoD bleiben leer.

**Lerneintrag:** wie in §7 von [slice-release-workflow-images](slice-release-workflow-images.md).

**Register:** keine Beobachtung angefallen. Nehmer von Labels und Parameter der Plattform aus [slice-release-workflow-images](slice-release-workflow-images.md).

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** eine Sub-Area, `*` (Kürzel `REPO`); GF.

**Vorgelagert — offene Beobachtungen sichten:** wie in §8 von [slice-release-workflow-images](slice-release-workflow-images.md); dazu `image-tag-race-von-allen-worktrees-geteilt` (2×): der Treiber trägt die Lauf-Kennung schon (`SPEC-323` Nr. 2 b).
