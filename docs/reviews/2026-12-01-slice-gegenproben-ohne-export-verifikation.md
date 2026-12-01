# Verifikationsbericht: slice-gegenproben-ohne-export — 2026-12-01

**Frage:** Bauen wir es richtig? Geprüft gegen DoD und Plan, `harness/mk/gegenproben.mk`, `SPEC-102` und [ADR-0033](../plan/adr/0033-gegenproben-ohne-image-export-soll-bleibt.md).

**Gegenstand:** Zweig `slice-gegenproben-ohne-export` bei `c898db78` (`main` seit `c0e76ec0` ohne neuen Commit). Review: `2026-12-01-slice-gegenproben-ohne-export-review` (F-1 bis F-3). Verifikation einmalig.

**Modell:** claude-sonnet-5-5 · **Datum:** 2026-12-01

## Verdikt

Die Liefer-Punkte 1 bis 3 der DoD sind erfüllt, F-1 ist geschlossen, `make gates` ist grün.
Die DoD ist **noch nicht vollständig**: Doku-Update im Integrationsschritt und die Closure-Punkte stehen aus.
Kein Befund blockiert.

## Sensoren, selbst gefahren

Die Läufe mit Docker lagen unter der Sperre der schweren Läufe; `free -g` zeigte davor 16 GB verfügbar.
Alle Läufe von `make gegenproben` gingen mit `GEGENPROBEN_STEMPEL` auf eine noch nicht vorhandene Datei im Scratchpad.

| Lauf | Gegenstand | Ergebnis |
|---|---|---|
| A, erzwungen | Worktree | Exit 0, 237 Fälle, 0 rot; Schritt `RUN gegenproben` gelaufen (78,6 s); keine Zeile `exporting`, `naming to`, `writing image`, `unpacking to`; die geschriebene Datei trägt denselben Wert wie der committete Stempel; `harness/gegenproben.stempel` bytegleich; Image-Liste (mit Zwischen-Images) vorher und nachher gleich; Kennung und Zeitpunkte des alten `odata-recorder:gegenproben` gleich |
| B, erzwungen, gleiche Eingaben wie A | unveränderte Kopie (Klon) im Scratchpad | Exit 0, 237 Fälle, 0 rot; der Schritt mit den Fällen lief erneut (rund 68 s, nicht `CACHED`); Datei geschrieben; Image-Liste gleich |
| C, Rot-Probe | Wegwerfkopie mit einer zusätzlichen Datei unter `src/hexagon/model/` samt wirkungsloser `//nolint`-Direktive | `make` Exit 2, 237 Fälle, 3 rot (`lint/basis`, `lint/ausnahme-mit-why`, `lint/zweites-modul-sauber`); die Datei aus `GEGENPROBEN_STEMPEL` entsteht nicht; Stempel der Kopie bytegleich; keine Export-Zeile; Image-Liste gleich |
| `make gates` | Worktree | grün (Exit 0), danach `git status` leer |

Aus dem Cache (`CACHED`) kamen in `make gates` die Stufen `deps`, `build`, `pruefung`, `test`, `race`, `handbuch`, `lint`, `katalog-bin`, `katalog`, `zeichen` und `groessenmarke`.
Der Slice ändert weder Code noch Tests; ein Nachlauf von `test` und `race` ohne Cache ist deshalb nicht gefahren, ihr Grün belegt keinen frischen Testlauf.

**Messung:** keine gültige. Die Lesungen (1 Minute, 20 Kerne) waren in A 4,16 und 43,65, in B 21,43 und 41,56, in C 31,39 und 42,42.
Die Wanduhren (A 93,7 s, B 81,8 s, C 83,5 s) sind nach `SPEC-102` *Zeitbudget* Nr. 3 ungültig, gehen nicht in die Reihe ein und belegen weder Gewinn noch Verlust noch die Einhaltung des Soll.

**Nicht selbst gefahren:**

- Der Aufruf ohne `GEGENPROBEN_STEMPEL` („nichts läuft neu“) und die Zelle „leere Stempel-Datei“ des Rasters. Ein zusammengesetzter Befehl dafür (mit ersetztem Bau-Kommando im Worktree) wurde von der Berechtigungsprüfung der Sitzung abgelehnt und nicht wiederholt. Belegt ist der erste Punkt mittelbar: A schreibt den Wert, den der committete Stempel trägt, `harness/mk/` steht nicht in den Eingaben von `tools/harness/gegenproben-eingabe.sh`, und das Rezept vergleicht genau diese zwei Werte; dazu die Beobachtung des Implementers in §3 des Plans.
- Die Mutationen `-t` statt Ausgabe, entferntes `--no-cache-filter` und `;` statt `&&`: gesehen von Implementer (alle) und Reviewer (Cache-Filter), hier nicht wiederholt.

## DoD

| Punkt | Stand | Beleg |
|---|---|---|
| Kein Export | erfüllt | Diff am Rezept: allein `--output type=cacheonly` statt `-t odata-recorder:gegenproben`; Läufe A und B; „ohne die Variable“ mittelbar (oben) |
| Rot bleibt rot | erfüllt | Lauf C, an anderen Fällen als beim Implementer (`migration/gleich`) und beim Reviewer (`a-check/kern-auf-driven-adapter`) |
| Vertrag | erfüllt | `SPEC-102`: Absatz *Bau ohne Ausgabe*; unter *Grenze* beide Negative; Einleitung des *Zeitbudgets* und Nr. 1 ohne Export, Nr. 6 verlangt die Zeit des Exports nicht mehr; die alten Messwerte bleiben als Messungen mit Export; *Stand* ohne „stehen aus“ |
| `make gates` grün | erfüllt | eigener Lauf; §3 des Plans nennt selbst keinen Lauf von `make gates` |
| Review | erfüllt | Report liegt vor |
| Doku-Update im Integrationsschritt | offen | Planner; dazu F-2 und F-3 |
| Closure-Notiz, Register, Ausgänge der Risiken, Paarungen | offen | Closure; die Häkchen in §2 sind noch leer |

## Tabelle *Zusage · Fänger* gegen den Vertrag

| Nr. | Zusage im Vertrag | Stand |
|---|---|---|
| 1 | Der Bau exportiert kein Image und vergibt kein Tag (*Bau ohne Ausgabe*) | gehalten; kein Export-Schritt, Image-Liste und altes Image unverändert (A bis C) |
| 2 | Der Schritt mit den Fällen läuft ohne Cache (*Zeitbudget* Nr. 1) | gehalten; B nach A mit gleichen Eingaben |
| 3 | Grüner Lauf schreibt den Stempel (Absatz zum Stempel) | gehalten; A und B |
| 4 | Roter Schritt: Exit ungleich 0, Stempel unverändert | gehalten; C |
| 5 | Die Rückkehr des Exports fängt kein Fall und kein Gate | als Negativ mit Grund, Folge und Maß in Plan und `SPEC-102` |

Jede Zusage des Absatzes *Bau ohne Ausgabe* und der zwei neuen Sätze unter *Grenze* hat eine Zeile.
Die Sätze zur Trennung der Messungen mit und ohne Export sind Wortlaut ohne Prüfer; der Plan benennt das in der Fix-Runde.

## F-1 gegen die Klasse

Klasse: jede Stelle, an der Messungen mit und ohne Export unterschieden oder gezählt werden.

| Stelle in `SPEC-102` | Merkmal |
|---|---|
| Absatz nach Nr. 7 | Grenze an der Messung am Stand `dd5fa2ad`, nicht an einem Datum; Messung ohne Export am Vermerk erkennbar |
| Nr. 6 | verlangt je Lauf ohne Export den Vermerk **ohne** Export des Images |
| Nr. 5 b, Nr. 7, Trigger-Zeilen der Reihe | zählen „ohne Export“ und haben mit Nr. 6 ein Merkmal im Eintrag |
| *Stand* | „alle mit Export des Images“, zutreffend für die Reihe auf diesem Stand |

Eine Grenze, die allein an einem Datum hängt, steht an keiner dieser Stellen mehr.
Seit `c0e76ec0` ist auf `main` keine Messung mit Export dazugekommen; die Grenze `dd5fa2ad` ist die letzte der Reihe.
Die Übergangsregeln Nr. 5 verweisen für den Eintrag auf Nr. 1 bis 6; der Integrationsschritt erbt den Vermerk also.
**F-1 ist geschlossen.**

## Plan-vs-Code

- Diff `c0e76ec0..c898db78`: `harness/mk/gegenproben.mk`, `SPEC-102`, der Plan und der Review-Report. `Dockerfile`, `tools/`, Fälle, Frist, *Begrenzung*, Soll und Stempel sind unberührt, wie §1 es abgrenzt.
- Der Vertrag steht in eigenem Commit (`8476fb54`) vor der Änderung am Ziel (`325d655d`), wie §3 es verlangt.
- Der Kommentar im Fragment sagt nicht mehr zu, als Lauf und Negativ tragen.
- Die Commit-Nachrichten nennen `LH-QA-06` und die Entscheidung, keine Struktur-Kennung.

## Befunde an den Planner

| ID | Kategorie | Befund |
|---|---|---|
| V-1 | INFO | F-2 und F-3 des Reviews sind offen: der Kopf von `slice-worktree-parallel` führt weiter „Image-Tag der Stufe `gegenproben`“, und der Punkt *Doku-Update* der DoD nennt nur dessen §1 und §3. |
| V-2 | INFO | Der Merge ändert keine Eingabe der Prüfsumme: `make gegenproben` im Integrationsschritt meldet „nichts läuft neu“. Die erste Messung ohne Export entsteht erst mit der nächsten geänderten Eingabe (§5 des Plans sagt das); bis dahin ist die Ersparnis nach [ADR-0033](../plan/adr/0033-gegenproben-ohne-image-export-soll-bleibt.md) gerechnet, nicht gemessen. |
