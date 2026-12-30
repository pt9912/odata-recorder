# Carveouts — odata-recorder

Aktive Carveouts mit Auflösungs-Trigger. Aufgelöste Carveouts wandern nach
`done/` (reiner `git mv`). Diese Liste ist abgeleitet; maßgeblich sind die
Carveout-Dateien.

## Aktive Carveouts

| ID | Titel | Gate | Auflösungs-Trigger | Letzte Prüfung | Folge-Slice |
|---|---|---|---|---|---|
| [CO-041](CO-041-race-gate-rot-in-der-ci.md) | Modellpaket erreicht lokale und CI-Race-Zeitgrenze | `make test-race` | Frisches lokales Vollgate und CI grün nach Folge-Slice-Aufnahme, Modell-Pakete höchstens 450 s | 2026-12-23 | [slice-race-laufzeit-beziehungen](../planning/in-progress/slice-race-laufzeit-beziehungen.md) |

## Aufgelöste Carveouts

| ID | Titel | Gate | Aufgelöst durch | Folge-Slice |
|---|---|---|---|---|
| [CO-040](done/CO-040-race-gate-rot-in-der-ci.md) | `src/hexagon/model` reißt in der CI die Zeitgrenze je Paket | `make test-race` | Lauf der CI [46789442933](https://github.com/pt9912/odata-recorder/actions/runs/46789442933) auf `c7155e2e`, höchste Zeit je Paket 213,653 s (2026-12-02) | [slice-race-laufzeit-modell](../planning/done/slice-race-laufzeit-modell.md) |
| [CO-001](done/CO-001-lasttest-replay-ohne-p95.md) | Replay ohne p95, das Binary endet an der Speichergrenze | `make lasttest` | Aufruf `abnahme` mit `abnahme=ja` auf `9c3f5f10` (2026-11-27) | [slice-replay-speicher-und-suche](../planning/done/welle-betrieb/slice-replay-speicher-und-suche.md) |

## Konventionen

- Jeder aktive Carveout braucht: Trigger, Folge-Slice, letzten Prüf-Termin.
- Bei Welle-Closure: Carveout-Audit zwingend — welche gültig, welche aufgelöst?
- Siehe Baseline-Regelwerk `modul-07-carveouts.md`.
