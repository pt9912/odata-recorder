# Review-Report: slice-gegenproben-ohne-export — 2026-12-01

**Review-Art:** Code — gegen Plan, Entscheidungen und Hard Rules.

**Gegenstand:** `slice-gegenproben-ohne-export`, `git diff c0e76ec0..325d655d` (Commits `8476fb54`, `325d655d`).

**Skill:** `.harness/skills/reviewer.md` @ `325d655d`
**Modell:** claude-sonnet-5-5 · **Datum:** 2026-12-01

> **Zitier-Form** *(dieser Block bleibt stehen — er ist Norm, kein
> Ausfüll-Hinweis; die `<Platzhalter>` darin sind Formbeispiele)*. Dieser
> Report friert ein; was er zitiert, bewegt sich
> weiter. Deshalb: **Kennung, nicht Adresse** — `slice-<Kennung>` statt seines
> Lifecycle-Pfads, `make <target>` statt eines Links auf die Sensor-Datei, eine
> Baseline-Stelle als **Tag + Pfad in Inline-Code** statt als Link
> (`v<X.Y.Z>` · `regelwerk/<datei>.md` §<Abschnitt>). Der vendored Baum trägt
> genau einen Tag; der Sprung löscht den alten, und ein Link darauf färbt beim
> nächsten Bump ein Artefakt rot, das niemand mehr anfassen darf. Ein `pfad`-Feld
> auf den **geprüften Gegenstand** ist davon nicht betroffen — es zitiert den
> Stand des Laufs und darf ihn festhalten (`v<X.Y.Z>` ·
> `regelwerk/grundlagen-harness-dateien.md` §harness/README.md als
> Einstiegspunkt — diese Zeile ist selbst ein Beispiel der Form).

**Eingangs-Kontext:**

- Plan von `slice-gegenproben-ohne-export`
- [ADR-0033](../plan/adr/0033-gegenproben-ohne-image-export-soll-bleibt.md)
- `SPEC-102` (Vertrag der Gegenproben)
- `LH-QA-06`
- `AGENTS.md` (Hard Rules)

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | LOW | Die Grenze zwischen Messungen mit und ohne Export steht als Datum, und die Änderung am Ziel trägt dasselbe Datum. Eine Messung ohne Export vom 2026-12-01 fiele nach dem Wortlaut unter „schließen den Export ein“; Nr. 6 verlangt keine Angabe zum Export mehr, die Zählung des Triggers (Nr. 5 b) hätte dann kein Merkmal im Eintrag. | [ADR-0033](../plan/adr/0033-gegenproben-ohne-image-export-soll-bleibt.md) *Entscheidung* (Zählung ab dem ersten gültigen Lauf ohne Export); `AGENTS.md` §3.9 | `harness/vertraege/SPEC-102-gegenproben.md` · „in den Messungen bis zum 2026-12-01 schließen den Export des Images der Stufe ein“ | nein | Zeitliche Grenze als Datum, das beide Zustände trägt |
| F-2 | LOW | Die an den Integrationsschritt gegebene Berichtigung in `slice-worktree-parallel` nennt allein §1 und §3. Der Kopf desselben Plans (`Berührte Spec-Stellen`) führt ebenfalls „Image-Tag der Stufe `gegenproben`“ und steht in keiner Zuweisung. | `AGENTS.md` §3.9 (Kopf und Folge-Slices), §3.13 | Plan von `slice-gegenproben-ohne-export` §2 · „§1 und §3 nennen den Tag und die Stufe `gegenproben` als Träger eines Tags nicht mehr“ | nein | Nachzug ohne den Kopf des Folge-Slice |
| F-3 | INFO | Die Tag-Liste der Übergangsregeln nennt `:gegenproben` auf diesem Stand weiter; der Plan weist den Nachzug dem Integrationsschritt zu. Zuständig: Planner. | Übergangsregeln Nr. 4 | `docs/plan/planning/README.md` · „`:gegenproben`, `:groessenmarke` in `harness/mk/*.mk`“ | nein | Zugewiesener Nachzug offen |

## Prüfpunkte des Auftrags

| Punkt | Ergebnis |
|---|---|
| Keine Lockerung | Der Diff berührt drei Dateien: den Plan, `SPEC-102` und `harness/mk/gegenproben.mk`. Am Rezept ändert sich allein `-t odata-recorder:gegenproben` zu `--output type=cacheonly`. `Dockerfile`, `tools/`, Fälle, Frist, *Begrenzung* und Soll sind unverändert; kein Stempel ist committet. |
| Rot bleibt rot ohne Stempel | Gesehen (Lauf C unten). |
| Niemand liest `odata-recorder:gegenproben` | `git grep` über Fragmente, Skripte, `tools/`, `Makefile`, `Dockerfile`: kein Leser. `tools/harness/mutationslauf.sh` nimmt `odata-recorder:race`. Treffer nur in Plänen, der Entscheidung und dem Vertrag (F-2, F-3). |
| Cache-Verhalten | `--no-cache-filter gegenproben` bleibt; der Bau-Cache entsteht auch ohne Ausgabe (Läufe A und B). |
| CI-Pfad | `.github/workflows/gates.yml` ruft allein `make gates`; `gegenproben` hängt nicht an `GATE_CHECKS`. Das Fragment liegt über `harness/mk` im Kontext der Stufe `handbuch`; ihr Lauf mit diesem Stand ist hier nicht gefahren. |
| Wortlaut gegen die Entscheidung | Der Absatz *Bau ohne Ausgabe* und die zwei Sätze unter *Grenze* tragen nicht mehr und nicht weniger als *Entscheidung* und *Konsequenzen* der ADR, bis auf F-1. |

## Eigene Läufe

Host mit 20 Kernen, Docker 29.10.0 (Treiber `docker`, containerd-Snapshotter), unter `flock /tmp/odata-recorder-heavy.lock`, `MemAvailable` vorher 16 GB; je ein Lauf.
Die Mutationen liefen in einer Wegwerfkopie im Scratchpad, die danach entfernt ist.

| Lauf | Eingriff | Gesehen |
|---|---|---|
| A | keiner; `make gegenproben` mit `GEGENPROBEN_STEMPEL` ins Scratchpad, im Worktree | Exit 0, 237 Fälle, 0 rot, Schritt `RUN gegenproben` gelaufen (93,8 s); keine Zeile `exporting`, `naming to`, `writing image` oder `unpacking to`; Kennung und Zeitpunkt des vorhandenen Image `odata-recorder:gegenproben` vorher und nachher gleich; die geschriebene Datei gleicht dem committeten Stempel |
| B | `--no-cache-filter gegenproben` entfernt (Wegwerfkopie), direkt nach A | Exit 0 nach 3,7 s, `RUN gegenproben` steht als `CACHED`: die Option trägt die Zusage, dass die Fälle laufen |
| C | erwarteter Text des Falls `a-check/kern-auf-driven-adapter` geändert (Wegwerfkopie), Standard-Pfad des Stempels | `make` Exit 2, 237 Fälle, 1 rot, genau dieser Fall mit seinem Grund; `harness/gegenproben.stempel` bytegleich |

Die Wanduhren (A: 110 s, C: 106 s) haben am Ende eine Lesung über der Kernzahl, sind nach `SPEC-102` *Zeitbudget* Nr. 3 ungültig und belegen nichts.
`make gates` ist in diesem Lauf nicht gefahren.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `harness/mk/` | geprüft, ohne Befund (Rezept, Kopfkommentar gegen `AGENTS.md` §3.7 und §3.11) |
| `harness/vertraege/` | geprüft, Befund F-1 |
| `docs/plan/planning/` | geprüft, Befunde F-2 und F-3; Tabelle *Zusage · Fänger* und Raster ohne weiteren Befund |
| `tools/`, `Dockerfile`, `.github/workflows/`, `Makefile` | geprüft, ohne Befund (nicht geändert, kein Leser des Image) |
| `src/`, `spec/` | nicht berührt, nicht geprüft |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 0 |
| LOW | 2 |
| INFO | 1 |

**Finding-Klassen dieses Laufs:** Zeitliche Grenze als Datum, das beide Zustände trägt · Nachzug ohne den Kopf des Folge-Slice · Zugewiesener Nachzug offen

## Verdikt

**Merge-blockierend:** nein — kein HIGH, kein MEDIUM.

**Übergabe:** F-1 an den Implementer, F-2 und F-3 an den Planner (Integrationsschritt); die Finding-Klassen gehen in die Closure-Notiz §7. Der Report ersetzt keine Verifikation.
