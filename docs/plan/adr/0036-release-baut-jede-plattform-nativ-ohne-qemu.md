# ADR-0036: Das Release baut und prüft jede Plattform nativ auf einem Runner ihrer Architektur, ohne QEMU

**Status:** Accepted

**Datum:** 2026-12-02

**Autor:** pt9912

**Bezug:** [`LH-RB-03`](../../../spec/lastenheft.md#lh-rb-03--lokale-entwicklungsumgebung), [`LH-QA-06`](../../../spec/lastenheft.md#lh-qa-06--portabilität-und-reproduzierbarkeit), [ADR-0034](0034-release-bei-tag-push-image-binaries-homebrew.md)

**Supersedes:** [ADR-0034](0034-release-bei-tag-push-image-binaries-homebrew.md), **allein** in der Wahl der Emulation für `arm64` (dort Entscheidung Nr. 3, Satz über QEMU und `binfmt`, Nr. 7 *QEMU*, die Zeilen *B* und *E* der Alternativen soweit sie QEMU nennen, und die Konsequenz zum Neustarttest unter QEMU). Alles andere aus [ADR-0034](0034-release-bei-tag-push-image-binaries-homebrew.md) und [ADR-0035](0035-release-vorpruefung-als-shell-ohne-programm-und-gate.md) gilt unverändert: Kanäle, Auslöser, Vorprüfung vor dem ersten Push, Reihenfolge der Veröffentlichung, Plattformen, Binaries, Homebrew, Geheimnisse, allein `actions/checkout` als fremde Aktion.

**Schärft:** [`SPEC-218`](../../../harness/vertraege/SPEC-218-release.md), [`SPEC-217`](../../../harness/vertraege/SPEC-217-ci.md) Nr. 2 d

**Regeln:** Baseline-Regelwerk `modul-04-adrs.md` §Ziel-Form: ADR (MADR).

---

## Kontext

[ADR-0034](0034-release-bei-tag-push-image-binaries-homebrew.md) ließ `arm64` per Cross-Compile bauen und unter QEMU (`binfmt`) ausführen, damit `pruefung build` das Binary startet und der Neustarttest (`SPEC-323`) auch auf `arm64` läuft.
Der User hat QEMU abgelehnt: „wozu brauchen wir qemu“ und „brauchen wir in zukunft noch qemu“ (2026-12-02), und der Tag `v1.0.0-rc.2` soll erst nach dem Umbau erscheinen.
GitHub stellt für öffentliche Repos den gehosteten Runner `ubuntu-24.04-arm` (Katalog `actions/runner-images`, Label gelesen); Docker 28 mit `buildx`, `make`, `git` und `gh` bringt sein Abbild mit.
Ob dieses Repo ihn zugeteilt bekommt, zeigt allein ein Lauf.

## Entscheidung

Der Workflow `release` baut und prüft **jede Plattform auf einem Runner ihrer Architektur**; nirgends läuft eine Emulation, weder QEMU noch `binfmt`. Getestet muss auf der passenden Architektur werden; *gebaut* wird nativ je Plattform allein, weil `pruefung build` in der Stufe `build` das Binary startet. Ein Cross-Compile ginge (die Binaries der Release-Assets entstehen so), und ein schlankerer Weg (ein Bau auf `amd64`, der `arm64`-Runner nur zum Testen) wäre möglich, wenn die Ausführung aus `pruefung build` in den nativen Test wandert; das ändert ein Gate-Werkzeug und ist nicht umgesetzt. Folge: zwei Bauten statt einem, ein längerer Lauf.

1. `linux/amd64` auf `ubuntu-24.04` (dort `make gates` ohne `VERSION`), `linux/arm64` auf `ubuntu-24.04-arm` (dort `make test-image` mit der Version des Tags). Das Label `ubuntu-24.04-arm` ist neben `ubuntu-24.04` und `macos-15` zulässig, nie `latest`.
2. Jedes Image wird je Plattform ohne Tag per Digest nach `ghcr.io` geschoben, **erst nachdem beide Bau-Jobs grün sind**. Ein eigener Job setzt aus den zwei Digests den Index und die Tags, prüft Label und Binary je Plattform und kopiert nach Docker Hub; `docker create` und `docker cp` führen kein Binary aus.
3. Der Probelauf (`workflow_dispatch`) fährt den arm64-Bau-Job (Umgebung, Builder, Neustarttest) mit; so sind Runner-Angebot und nativer Test vor dem ersten Tag belegt.
4. Die Pins bleiben (BuildKit per Digest, allein `actions/checkout` als fremde Aktion); `pruefung build` und die Gate-Werkzeuge bleiben unverändert.

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — QEMU behalten (ADR-0034) | ein Runner, ein Job | vom User abgelehnt; langsam; Abweichungen auf echter Hardware bleiben ungeprüft |
| **B — zwei native Runner, Push erst nach beiden Bau-Jobs (gewählt)** | keine Emulation; `arm64` wird auf `arm64` ausgeführt und getestet; ein Fehler eines Bau-Jobs lässt `ghcr.io` unberührt | mehr Jobs; das Image wird in den Push-Jobs ein zweites Mal gebaut (kein Cache über Jobs); abhängig vom Runner-Angebot für `arm64` |
| C — Push in den Bau-Jobs | ein Bau je Plattform | ein roter arm64-Job lässt ein Image des amd64-Jobs ohne Tag auf `ghcr.io` zurück |
| D — nur `amd64` | einfachster Lauf | verworfen in [ADR-0034](0034-release-bei-tag-push-image-binaries-homebrew.md), unverändert |

## Konsequenzen

- Positiv: Der Neustarttest `linux/arm64` läuft auf echter ARM-Hardware; die Emulation und ihr Image entfallen.
- Positiv: Ein Fehler in einem Bau-Job veröffentlicht nichts.
- Negativ: Hängt der Lauf an `ubuntu-24.04-arm` (Angebot, Warteschlange, Kontingent), wartet er oder bleibt rot; der Probelauf zeigt das vor dem Tag.
- Negativ: Das Binary eines Images, das auf `arm64` gebaut wurde, muss byte-gleich dem sein, das der Job `veroeffentlichen` auf `amd64` quer übersetzt; die Gleichheit über Hosts ist nicht zugesagt (`SPEC-323` Nr. 9 g). Ein Unterschied macht die Gegenprobe rot, bevor ein Tag gesetzt ist.
- Negativ: Ein Rot der Gegenprobe am gebildeten Index tritt nach dem Setzen des Tags `vX.Y.Z` auf; die Meldung nennt *Release unvollständig*.

## Fitness Function (falls maschinell prüfbar)

| Tooling | Regel | Make-Target |
|---|---|---|
| `d-check` (Modul `workflows`) | jedes fremde `uses:` in `release` auf voller SHA mit Kommentar | `make workflow-check` |

Das Runner-Label prüft kein Gate (`SPEC-217` Nr. 11 c); den Beleg trägt der Probelauf.

## Re-Evaluierungs-Trigger

`ubuntu-24.04-arm` steht dem Repo nicht zur Verfügung oder wird kostenpflichtig; eine dritte Plattform; ein Bau, der cgo braucht.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-12-02 | Accepted | Entscheidung des Users gegen QEMU (2026-12-02); Ausgestaltung durch den Implementer |

Nach `Accepted` wird diese Datei **nicht mehr inhaltlich überschrieben**.
Spätere Korrekturen oder Schärfungen entstehen als neue ADR mit
`Supersedes ADR-NNNN` (Baseline-Regelwerk `modul-04-adrs.md`
§Hard Rule für Accepted-ADRs).
