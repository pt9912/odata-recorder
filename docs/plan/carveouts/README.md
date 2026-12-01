# Carveouts — odata-recorder

Aktive Carveouts mit Auflösungs-Trigger. Aufgelöste Carveouts wandern nach
`done/` (reiner `git mv`). Diese Liste ist abgeleitet; maßgeblich sind die
Carveout-Dateien.

## Aktive Carveouts

| ID | Titel | Gate | Auflösungs-Trigger | Letzte Prüfung | Folge-Slice |
|---|---|---|---|---|---|
| [CO-040](CO-040-race-gate-rot-in-der-ci.md) | `src/hexagon/model` reißt in der CI die Zeitgrenze je Paket | `make test-race` | grüner Lauf der CI mit dem Stand des Slice, die betroffenen Pakete bei höchstens 450 s | 2026-12-01 | [slice-race-laufzeit-modell](../planning/in-progress/slice-race-laufzeit-modell.md) |

## Aufgelöste Carveouts

| ID | Titel | Gate | Aufgelöst durch | Folge-Slice |
|---|---|---|---|---|
| [CO-001](done/CO-001-lasttest-replay-ohne-p95.md) | Replay ohne p95, das Binary endet an der Speichergrenze | `make lasttest` | Aufruf `abnahme` mit `abnahme=ja` auf `9c3f5f10` (2026-11-27) | [slice-replay-speicher-und-suche](../planning/done/welle-betrieb/slice-replay-speicher-und-suche.md) |

## Konventionen

- Jeder aktive Carveout braucht: Trigger, Folge-Slice, letzten Prüf-Termin.
- Bei Welle-Closure: Carveout-Audit zwingend — welche gültig, welche aufgelöst?
- Siehe Baseline-Regelwerk `modul-07-carveouts.md`.
