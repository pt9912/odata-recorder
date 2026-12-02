# ADR-0035: Die Vorprüfung des Release ist Shell im Workflow, ohne eigenes Programm und ohne eigenes Gate

**Status:** Accepted

**Datum:** 2026-12-02

**Autor:** pt9912

**Bezug:** [`LH-RB-03`](../../../spec/lastenheft.md#lh-rb-03--lokale-entwicklungsumgebung), [ADR-0034](0034-release-bei-tag-push-image-binaries-homebrew.md)

**Supersedes:** [ADR-0034](0034-release-bei-tag-push-image-binaries-homebrew.md), **allein** in der Prüfung der Entscheidungen des Laufs durch ein Programm mit Tests in `make gates` (dort *Fitness Function*, zweite Zeile, und die Ausführung in [`SPEC-218`](../../../harness/vertraege/SPEC-218-release.md) als Programm `release` mit Gate). Alles andere aus [ADR-0034](0034-release-bei-tag-push-image-binaries-homebrew.md) gilt unverändert: Kanäle, Auslöser, Vorprüfung vor dem ersten Push, Reihenfolge, Plattformen, Binaries, Homebrew, Geheimnisse, allein `actions/checkout` als fremde Aktion.

**Schärft:** [`SPEC-218`](../../../harness/vertraege/SPEC-218-release.md)

**Regeln:** Baseline-Regelwerk `modul-04-adrs.md` §Ziel-Form: ADR (MADR).

---

## Kontext

Nach [ADR-0034](0034-release-bei-tag-push-image-binaries-homebrew.md) legte der Vertrag die Entscheidungen des Laufs (Tag, Notiz, Geheimnisse, Gegenprobe am Index, Digest, Meldung) in ein Go-Programm mit eigenem Gate und Gegenproben über Ersatzprogramme für `docker`, `git` und `gh`. Die Schätzung nach `SPEC-128` lag ungeschnitten bei 4395 Zeilen und verlangte einen Schnitt in vier Arbeitspakete.

Der User am 2026-12-02: „wir wollen in 1 bis 3 Stunden ein Release erstellen; fuer jedes Release eine Welle mit Slices anzulegen ist uebertrieben; dafuer haben wir ja das releasing.md Dokument“ und „brauchen wir dafuer ein Programm? Reichen DoDs nicht aus“.

Ein Release ist ein seltener Vorgang, den ein Mensch anstößt und dessen Lauf er liest. Die Vorprüfung besteht aus wenigen Vergleichen (Form des Tags, Art des Tags, Erreichbarkeit, Datei, gesetzte Variablen, drei Anmeldungen); ihr Fehler zeigt sich vor dem ersten Push, also ohne veröffentlichten Schaden.

## Entscheidung

Die Vorprüfung und die übrigen Entscheidungen des Laufs stehen als Shell im Workflow `release` oder in einem Skript, das er ruft. Es gibt **kein** eigenes Programm, **kein** Gate `release-check` und **keine** Gegenproben dafür. Die Absicherung tragen:

1. der **Probelauf** (`workflow_dispatch`), der Geheimnisse, Anmeldungen und das Schreibrecht auf den Tap prüft und nichts veröffentlicht;
2. der erste Lauf als **Vorab-Tag** (`v1.0.0-rc.1`), der den Weg gegen die echten Dienste ohne `latest` und ohne Tap belegt;
3. `make workflow-check` für die Pins;
4. die **Checkliste** im [Release-Ablauf](../../maintainer/releasing.md) und die DoD des Liefer-Slice.

Die Formel füllen Shell-Skripte nach dem Muster des Repos `u-boot` (Vorlage, Füllen aus `SHA256SUMS` mit Abbruch vor dem Schreiben, Nachzug in den Tap).

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — Programm mit Gate und Gegenproben (Stand nach der vorigen Entscheidung) | jede Entscheidung mit Mutation geprüft | rund 4400 Zeilen, vier Arbeitspakete, Tage statt Stunden; prüft vor allem Fehler, die vor dem ersten Push ohnehin rot werden |
| **B — Shell im Workflow, Probelauf und Vorab-Tag als Beleg (gewählt)** | ein Arbeitspaket; die Prüfung gegen die echten Dienste ist ohnehin nur so möglich (akzeptiertes Negativ der vorigen Entscheidung) | ein Fehler im Skript zeigt sich erst im Lauf; Randformen sind nicht je Mutation gefangen |
| C — Programm ohne Gate | Code wiederverwendbar | Tests ohne Gate laufen nicht; nicht besser als B |
| D — nichts tun (Release ganz von Hand) | kein Code | widerspricht der Entscheidung für ein Release bei Tag-Push |

## Konsequenzen

- Positiv: Ein Arbeitspaket statt vier; das Release ist in Stunden lieferbar.
- Negativ: Die Randformen der Vorprüfung (Form des Tags, Notiz, Geheimnisse) prüft kein Test in `make gates`; ein Fehler darin wird im Probelauf oder im Vorab-Tag sichtbar, vor jedem Push. Akzeptiert: der Schaden einer falschen Vorprüfung ist ein roter Lauf ohne Veröffentlichung, außer sie ließe einen ungültigen Tag durch; dann veröffentlicht der Lauf eine falsch benannte Version, die ein neuer Tag ersetzt.
- Negativ: Die Reihenfolge der Veröffentlichung und die Wiederholung prüft allein ein echter Lauf.
- Folgepflicht: `SPEC-218` ohne Programm und Gate; ein Liefer-Slice ohne Welle.

## Fitness Function (falls maschinell prüfbar)

| Tooling | Regel | Make-Target |
|---|---|---|
| `d-check` (Modul `workflows`) | jedes fremde `uses:` in `release.yml` auf voller SHA mit Kommentar | `make workflow-check` |
| `tools/harness/test-image.sh` | Labels und Plattform des Image (`SPEC-323`) | `make test-image` |

## Re-Evaluierungs-Trigger

Ein Lauf, der wegen eines Fehlers der Vorprüfung etwas Falsches veröffentlicht; oder zwei rote Läufe in Folge, deren Ursache im Skript liegt.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-12-02 | Accepted | Äußerung des Users vom 2026-12-02 (oben); Ausgestaltung durch den Architect |

Nach `Accepted` wird diese Datei **nicht mehr inhaltlich überschrieben**.
Spätere Korrekturen oder Schärfungen entstehen als neue ADR mit
`Supersedes ADR-NNNN` (Baseline-Regelwerk `modul-04-adrs.md`
§Hard Rule für Accepted-ADRs).
