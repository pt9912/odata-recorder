# Slice slice-release-pruefprogramm: Das Programm `release` entscheidet Tag, Notiz, Geheimnisse, Index, Digest, Release-Text und Stand, und das Gate `release-check` prüft es

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** ohne Welle — wie [slice-release-workflow-images](slice-release-workflow-images.md). **Kettenslice** (Linie C): er ändert `Dockerfile`, `harness/mk/`, `harness/README.md` und die Gegenproben (Nr. 7 der [Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln)).

**Bezug:** `LH-RB-03`, `LH-QA-06`, [ADR-0034](../../adr/0034-release-bei-tag-push-image-binaries-homebrew.md) (Folgepflicht: Lieferung; dies ist der erste von vier Teilen nach dem Schnitt vor dem Code).

**Berührte Spec-Stellen:** [SPEC-218](../../../../harness/vertraege/SPEC-218-release.md) Nr. 2 b bis d, 4 a, b und d, 9, 13 a bis e und 14 (Gate, Fall *roter Test*) (Vertrag liegt, Architect, 2026-12-02; *Stand:* nicht geliefert) · [SPEC-102](../../../../harness/vertraege/SPEC-102-gegenproben.md) (Fälle zum Gate).
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie
(Baseline-Regelwerk `grundlagen-referenz-richtung.md`
§Referenz-Richtung (SDP), `grundlagen-source-precedence.md` §ID-Schema als Klammer).

**Verantwortlich:** —

**Autor:** pt9912 (Architect, Schnitt vor dem Code aus [slice-release-workflow-images](slice-release-workflow-images.md), weil dessen Schätzung über der Schnittgrenze lag, §4). **Datum:** 2026-12-02.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung**; die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks.

**Ziel:** Das Programm `release` unter `tools/release/` trifft jede Entscheidung des Laufs `release` ohne Netz und ohne Unterprozess (`SPEC-218` Nr. 13 a bis e), und das Gate `release-check` fährt seine Tests in `make gates` (Nr. 14). Übernommen aus [slice-release-workflow-images](slice-release-workflow-images.md) (Geber): Prüfung von Tag, Annotation, Erreichbarkeit und Notiz und das Gate für das Programm.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Der Treiber, das Fragment außer `release-check`, der Workflow und jeder Aufruf von `docker`, `git` oder `gh` — [slice-release-workflow-images](slice-release-workflow-images.md): das Programm entscheidet über Tatsachen, die dort gesammelt werden; die Schnittstelle ist `SPEC-218` Nr. 13.
- Die Kommandos für Binaries, Prüfsummen, Formel und Assets (Nr. 13 f) — [slice-release-homebrew](slice-release-homebrew.md), im selben Modul.
- Parameter der Plattform und Labels — [slice-release-image-plattform](slice-release-image-plattform.md).

## 2. Definition of Done

- [ ] **Programm:** `tools/release/` mit den Kommandos `vorpruefung`, `index`, `digest`, `release-text`, `stand` nach `SPEC-218` Nr. 13; jede Zeile der Tabelle *Zusage · Fänger* (§3) hat eine vom Implementer rot gesehene Mutation (`AGENTS.md` §3.10, §3.15).
- [ ] **Gate:** `release-check` im Fragment `release.mk`, an `GATE_CHECKS`, eine Stufe des `Dockerfile` nach dem Muster `katalog-bin`, die Fälle der Gegenproben nach Nr. 14 (roter Test, nicht formatiert, `go vet`), Zeile in der Sensors-Tabelle von `harness/README.md` mit Bindung [ADR-0034](../../adr/0034-release-bei-tag-push-image-binaries-homebrew.md).
- [ ] **Nachzug:** *Stand* in `SPEC-218` (Nr. 13 a bis e und 14 geliefert, der Treiber nicht), `SPEC-102` (Fälle), `harness/vertraege/README.md`.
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
| `tools/release/` | neu | Go-Modul ohne Abhängigkeiten: Kommandos nach `SPEC-218` Nr. 13 a bis e, Tests |
| Fragment `release.mk` unter `harness/mk/` | neu | allein das Ziel `release-check` und die Zeile `GATE_CHECKS += release-check` (Nr. 14) |
| `Dockerfile`, `.dockerignore` | update | Stufe `release-bin` nach dem Muster `katalog-bin`; `tools/release` in der Eingabe |
| `tools/gegenproben/` (neue Datei `release.go` mit Test, Eintrag der Fälle), `tools/harness/gegenproben-eingabe.sh`, `harness/mk/gegenproben.mk` | update | Fälle zum Gate (Nr. 14); der Stempel gehört dem Integrationsschritt |
| `harness/README.md`, `harness/vertraege/` | update | Sensors-Tabelle, *Stand* |

**Ansatz:** Eingabe zeilenweise lesen, je Kommando eine Funktion, die aus Tatsachen Befunde macht; kein Paket `net`, kein `os/exec`. Die Grammatik des Tags prüft ein eigener Leser; der Test hält ihn gegen ein Orakel, das ohne Code des Lesers entsteht (regulärer Ausdruck der SemVer-Grammatik im Test, `AGENTS.md` §3.17).

**Tabelle *Zusage · Fänger*** (Architect, 2026-12-02):

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| P1 | `vorpruefung` gibt für jeden gültigen Tag `version`, `stabil` und `tags` (Nr. 13 a; Menge: stabil, Vorabteil numerisch, alphanumerisch, mit `-`, mehrere Bezeichner, `v0.0.0`) | Test als Schleife über die Menge, erwartete Ausgabe je Element | `stabil=ja` bei Vorabteil; `latest` bei Vorabteil | andere |
| P2 | Jeder ungültige Tag ist ein Befund (Nr. 2 b): Alphabet `v`, `V`, Ziffern, `.`, `-`, `+`, Buchstabe, Leerzeichen bis Länge 12 als Generator, dazu fehlendes `v`, zwei oder vier Teile, leerer Teil, führende Null je Teil, `+`, leerer oder numerischer Vorab-Bezeichner mit führender Null, leerer Tag | Generator gegen das Orakel des Tests; Fixliste der Formen | führende Null erlaubt; `+` angenommen; leerer Vorab-Bezeichner angenommen | andere |
| P3 | Allein `tag-art tag` gilt; `commit`, leer und jeder andere Text sind ein Befund (Nr. 2 c) | Schleife über die Werte | `commit` angenommen | andere |
| P4 | `auf-main nein` ist ein Befund (Nr. 2 c) | Test | Prüfung entfernt | andere |
| P5 | Notiz: fehlt, leer, erste Zeile ungleich `# odata-recorder <Tag>` (anderer Tag, Tag ohne `v`, `\r` vor `\n`, BOM, Leerraum am Ende) ist je ein Befund; eine Notiz aus genau dieser Zeile ohne `\n` gilt (Nr. 13 a) | Schleife über die Formen, Werte aus Bytewerten (`AGENTS.md` §3.18) | `\r` abgeschnitten; BOM übergangen | andere |
| P6 | Geheimnisse je Art: Vorab zwei, stabil drei, Probelauf drei; jeder fehlende Name ein Befund mit Namen; fremder oder doppelter Name Eingabefehler (Nr. 4, 9, 13 a) | Schleife über Art × jede Teilmenge der drei Namen | Tap verlangt bei Vorabteil; Tap nicht verlangt bei stabil | andere |
| P7 | Alle Befunde der Vorprüfung, jeder einmal, und der Satz `nichts veröffentlicht` bei jedem Rot (Nr. 4 a, b) | Eingabe mit allen Verstößen zugleich; Paare zweier Verstöße | Abbruch nach dem ersten Befund; Satz fehlt | andere |
| P8 | Probelauf: Tag-Zeilen und Notiz sind Eingabefehler, keine Ausgabe `version` und `tags` (Nr. 9, 13 a) | Schleife über die vier Zeilen | Tag im Probelauf geprüft statt abgewiesen | andere |
| P9 | Aufruf und Eingabe: unbekanntes Kommando, falsche Argumentzahl je Kommando, unbekannter Schlüssel, fehlende Pflichtzeile, doppelte Zeile ergeben Exit 2, nie 1 (Nr. 13) | Schleife über Kommandos × Formen | Exit 1 statt 2; doppelte Zeile still überschrieben | andere |
| P10 | `index`: fehlende, weitere oder doppelte Plattform, Label ungleich `VERSION` (auch `v<VERSION>`), Digest ungleich, je Plattform; zwei Verstöße an derselben Plattform beide gemeldet; Gleichheit Exit 0 (Nr. 13 b) | Schleife Verstoß × Plattform, Paare, Gutfall | Vergleich nur für `linux/amd64`; Label-Vergleich ohne `v`-Grenze | andere |
| P11 | `digest`: leeres Argument je Seite ist *ungeprüft*; Länge 63 und 65, Großbuchstaben, ohne Präfix und Ungleichheit sind Befunde; Gleichheit Exit 0 (Nr. 13 c) | Schleife | leer als gleich gewertet | andere |
| P12 | `release-text`: Notiz bytegleich, Leerzeile, zwei Pins (Nr. 13 d), mit und ohne abschließendes `\n` der Notiz | bytegleicher Vergleich | Pin nur für `ghcr.io` | andere |
| P13 | `stand`: je Kombination aus `ghcr`, `hub`, `release`, `tap` (`entfaellt` eingeschlossen) eine Zeile je veröffentlichtem Teil und der Satz; ohne Teil `nichts veröffentlicht` (Nr. 13 e) | Schleife über alle Kombinationen | Teil `hub` ausgelassen | andere |
| P14 | Kein Netz, kein Unterprozess (Nr. 13) | Test liest `go list -deps` des Moduls und ist rot bei `net`, `net/http`, `os/exec` | `os/exec` importiert | andere |
| P15 | `release-check` ist rot bei rotem Test, bei nicht formatiertem Code und bei einem Befund von `go vet` (Nr. 14) | je Form ein Fall der Gegenproben | Stufe ohne `go test` | andere |
| P16 | Die Zeile `GATE_CHECKS += release-check` und die Zeile der Sensors-Tabelle | akzeptiertes Negativ wie `SPEC-211` Nr. 5 a: kein Fall fängt die Verdrahtung, der Reviewer liest sie (1 von 1 ungefangen) | — | andere |

**Reihenfolge der Rollen nach dem Start**, jede in frischem Kontext: Planner (Marke, eigener Commit, vor dem ersten Code-Commit) → Implementer → Reviewer → Fixes (Klasse, `AGENTS.md` §3.17) → Verifier → Planner (Closure).

**Betriebsregeln für alle Rollen:** wie in [slice-release-workflow-images](slice-release-workflow-images.md) §3.

## 4. Trigger

**Start** (`open` → `in-progress`): kein anderer Slice der Gate-Kette in `in-progress/` ([Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln) Nr. 7); Vertrag, Tabelle, Raster und Teil des Architect im Block liegen (2026-12-02); der Planner setzt die Marke vor dem ersten Code-Commit. Erster der vier Release-Slices in der Kette, vor [slice-release-image-plattform](slice-release-image-plattform.md).

**Größenmarke** (Teil des Architect, 2026-12-02): 16 Zeilen `andere`, keine `nebenläufig`; `fakes` 0 (das Programm hat keinen Port, die Gegenproben nutzen das Muster von `katalog`); `produktcode` 450 (Programm rund 420, Stufe und Fragment rund 30). Nach `SPEC-128` Nr. 1 ergibt das *S* = 1730, keine Schnittfrage.

```groessenmarke
pfad: tools/release/
pfad: harness/mk/release.mk
pfad: Dockerfile
pfad: .dockerignore
pfad: tools/gegenproben/release.go
pfad: tools/gegenproben/release_test.go
pfad: tools/gegenproben/faelle.go
pfad: tools/gegenproben/main.go
pfad: tools/harness/gegenproben-eingabe.sh
pfad: harness/mk/gegenproben.mk
pfad: harness/README.md
produktcode: 450
fakes: 0
teilt: tools/release/ | slice-release-homebrew | derselbe Modul-Ordner, nacheinander in der Kette; der Folge-Slice startet erst nach diesem in done/
```

**Rückführungen — vorab benennen:**

- `in-progress` → `open` (blockiert): eine Entscheidung, die der Vertrag nicht trägt, braucht eine ADR.

## 5. Closure-Trigger

DoD vollständig, Review und Verifikation bestanden, `make gates` grün im Hauptbaum nach dem Merge (frisch gefahren), Closure-Notiz in §7 mit Lerneintrag.

## 6. Risiken und offene Punkte

**Raster *Operation × Argumentart*** (`AGENTS.md` §3.16; Architect, 2026-12-02; jede Zelle nennt ihren Ort in `SPEC-218`):

| Operation | fehlend | leer | unbekannt oder fremd | Abbruch | Wiederholung |
|---|---|---|---|---|---|
| `vorpruefung`, Zeile `tag` | Pflichtzeile fehlt: Eingabefehler (Nr. 13) | Befund ungültig (Nr. 2 b, 13 a) | Befund ungültig (Nr. 2 b) | gilt nicht: kein Zustand, nur stdout und stderr (Nr. 13) | gleiche Ausgabe (Nr. 13) |
| `vorpruefung`, `tag-art`, `auf-main` | Eingabefehler (Nr. 13) | Befund (Nr. 2 c) | `tag-art`: Befund (Nr. 2 c); `auf-main` anders als `ja`/`nein`: Eingabefehler (Nr. 13) | gilt nicht (Nr. 13) | gleiche Ausgabe (Nr. 13) |
| `vorpruefung`, Notiz | `notiz fehlt`: Befund (Nr. 2 d) | null Bytes: Befund (Nr. 13 a) | erste Zeile ungleich: Befund (Nr. 13 a) | gilt nicht (Nr. 13) | gleiche Ausgabe (Nr. 13) |
| `vorpruefung`, `geheimnis` | Befund mit Namen (Nr. 4, 13 a) | `geheimnis ` ohne Namen: Eingabefehler (Nr. 13 a, fremder Name) | Eingabefehler (Nr. 13 a) | gilt nicht (Nr. 13) | doppelt: Eingabefehler (Nr. 13 a) |
| `vorpruefung`, `probelauf` | Eingabefehler (Nr. 13) | Eingabefehler (Nr. 13) | Wert außer `ja`/`nein`: Eingabefehler (Nr. 13) | gilt nicht (Nr. 13) | gleiche Ausgabe (Nr. 13) |
| `index` | Plattform fehlt: Befund (Nr. 13 b) | ohne Zeilen: Befund je erwarteter Plattform (Nr. 13 b) | weitere Plattform: Befund; Digest nicht 64 Hex: Eingabefehler (Nr. 13) | gilt nicht (Nr. 13) | dieselbe Prüfung dient der Wiederholung (Nr. 7 b, 13 b) |
| `digest` | Argument fehlt: Aufruffehler (Nr. 13) | *ungeprüft* (Nr. 13 c) | andere Form: Befund (Nr. 13 c) | gilt nicht (Nr. 13) | gleiche Ausgabe (Nr. 13) |
| `release-text` | Argument fehlt: Aufruffehler (Nr. 13) | leere Notiz: gilt nicht, die Vorprüfung hat sie abgewiesen (Nr. 2 d); das Kommando gibt sie unverändert aus (Nr. 13 d) | Digest anderer Form: Eingabefehler, wie `digest` (Nr. 13 c) | gilt nicht (Nr. 13) | gleiche Ausgabe (Nr. 13) |
| `stand` | Pflichtzeile fehlt: Eingabefehler (Nr. 13) | `ghcr -`: kein Teil (Nr. 13 e) | Wert außerhalb der Menge: Eingabefehler (Nr. 13) | gilt nicht (Nr. 13) | gleiche Ausgabe (Nr. 13) |
| Aufruf | kein Kommando: Aufruffehler (Nr. 13) | leeres Argument: Aufruffehler (Nr. 13) | unbekanntes Kommando: Aufruffehler (Nr. 13) | gilt nicht (Nr. 13) | gleiche Ausgabe (Nr. 13) |

**Risiken des Slice:**

- **Die Schnittstelle zum Treiber** (Eingabeformen von Nr. 13) fängt in diesem Slice kein Aufrufer; ein Fehler der Form zeigt sich erst in [slice-release-workflow-images](slice-release-workflow-images.md). **Ausgang:** weiter offen: die Fälle zum Treiber dort führen das echte Format über das Ersatz-`docker`, das die Antwort des Programms liefert; der Vertrag ist der einzige Ort der Form.
- **Nr. 7 der Übergangsregeln, Marke und Schätzung** wie in §6 von [slice-release-workflow-images](slice-release-workflow-images.md). **Ausgang:** weiter offen: Prüfung beim Start.

**Ausgang jedes Risikos dieses Abschnitts** (Architect, 2026-12-02): entfallen — das Programm entfällt ([ADR-0035](../../adr/0035-release-vorpruefung-als-shell-ohne-programm-und-gate.md)); damit gibt es keine Schnittstelle zum Treiber mehr.

## 7. Closure-Notiz

Beim Anlegen entstanden aus dem Schnitt vor dem Code (Architect, 2026-12-02); nie gestartet.

**Gegenstand:** entfallen: das Programm `release` und das Gate `release-check` gibt es nach [ADR-0035](../../adr/0035-release-vorpruefung-als-shell-ohne-programm-und-gate.md) nicht; die Prüfung von Tag und Notiz übernimmt als Shell [slice-release-workflow](../in-progress/slice-release-workflow.md). Geliefert ist nichts; die Liefer-Punkte der DoD bleiben leer.

**Lerneintrag:** wie in §7 von [slice-release-workflow-images](slice-release-workflow-images.md).

**Register:** keine Beobachtung angefallen. Nehmer der Prüfung von Tag und Notiz und des Gates für das Programm aus [slice-release-workflow-images](slice-release-workflow-images.md).

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** eine Sub-Area, `*` (Kürzel `REPO`); GF.

**Vorgelagert — offene Beobachtungen sichten:** wie in §8 von [slice-release-workflow-images](slice-release-workflow-images.md).
