# Verifikationsbericht: slice-handbuch-telemetrie (Teil 1) — 2026-12-01

**Frage:** Bauen wir es richtig? Geprüft gegen DoD und Plan, den Vertrag `SPEC-200` und das Verhalten des gebauten Binary.

**Gegenstand:** Zweig `slice-handbuch-telemetrie` bei `17e9b1d8`. Review: `2026-12-01-slice-handbuch-telemetrie-review` (F-1 bis F-9). Verifikation einmalig.

**Modell:** claude-sonnet-5-5 · **Datum:** 2026-12-01

## Verdikt

Die Liefer-Punkte der DoD sind geliefert, das Verhalten ist an den geprüften Stellen richtig, und alle 20 Checks aus `GATE_CHECKS` sind grün. F-1 bis F-9 sind geschlossen.

Vor dem Merge gehören zwei Punkte an den Implementer: **V-1** (MEDIUM, die Zeitgrenze an der Aufrufstelle mit Ablauf hat in zwei Richtungen keinen Fänger, und der Plan sagt das Gegenteil) und **V-2** (LOW, veralteter Kommentar, in §6 schon offen). Die DoD ist **nicht vollständig**: `make gegenproben` ist nicht gefahren (Integrationsschritt), die Closure-Punkte stehen aus.

## Sensoren, selbst gefahren

Der Plan und die Commits nennen keinen Lauf von `make gates`; die Checks sind hier gefahren. Jeder Lauf unter der Sperre der schweren Läufe, Load Average des Hosts zwischen 5 und 30.

| Lauf | Ergebnis |
|---|---|
| Die 20 Ziele aus `GATE_CHECKS`, **einzeln** statt als `make gates` (die andere Linie sollte dazwischen an die Sperre kommen) | alle Ausgangswert 0. `record-gates` ist damit **nicht** gelaufen, es gibt keinen Gate-Nachweis aus diesem Lauf |
| `make handbuch-check` mit `--no-cache-filter pruefung,handbuch` | grün; `go test` von `tools/pruefung` und `pruefung handbuch` frisch |
| `make test`, `make test-race` mit `--no-cache-filter test` bzw. `race` | grün, beide Stufen frisch (sie führen `tools/` nicht aus) |
| Stufen aus dem Cache (`CACHED`) | `deps` und `source` in `test` und `race`; `build`, `katalog` und `lint` ganz bzw. weit aus dem Cache. `lint` ist nicht frisch nachgefahren |
| `make groessenmarke` | ok, Messung 1188 von Marke 2000 (selbst nachgerechnet: 1188); Hinweis Tabelle 1750 gegen Schätzung 1420, wie in §4 beschrieben |
| `make docs-check`, `make katalog-check`, `make zeichen-check` | grün |
| Handbuch-, Strom- und Hüllen-Tests von `tools/gegenproben` gegen ein gebautes `pruefung` | H1 bis H14 grün. Das ist nicht `make gegenproben` |
| `make gegenproben` | **nicht gefahren** (nach Auftrag) |

## DoD

| Punkt | Stand | Beleg |
|---|---|---|
| Lauf mit Signal und Maske der Zeit in Vertrag und `pruefung handbuch`; H12 bis H14; Tests je Zusage; Zeittest; Zeile *Stand* | erfüllt bis auf V-1, V-3, V-4 | eigene Mutationen unten; ohne Signal sind H12 bis H14 rot, mit einer Maske `time=\S+` ist H14 rot; `TestHandbuchZeitgrenzeUndWarten` ohne `t.Parallel`, Schranken unverändert; *Stand* nennt Geliefertes und Offenes, zehn Beispiel-Dateien nachgezählt |
| Kapitel *Logzeilen* mit gebundenen Beispielen, kein neuer Code, Schlüssel oder Kommando | erfüllt | drei Beispiele, `make handbuch-check` und `make katalog-check` grün; Stichprobe am Binary unten |
| `make gates` grün, `make gegenproben` grün | **teilweise** | alle Checks grün (oben); `gegenproben` offen |
| Review | erfüllt | Report liegt vor |
| Doku-Update | erfüllt | Kopf: Software-Version `dev`, Stand 2026-12-01; kein Änderungsverlauf |
| Closure-Notiz, Register, Ausgänge der Risiken, Paarungen | offen | Closure; §6 führt mehrere Risiken auf *offen* |

## Tabelle Zusage-Fänger

Gegen den Vertrag gelesen: Die Zusagen von Teil 1 aus `SPEC-200` Nr. 2 c, 6 b, 6 e, 7 a, 7 b, 7 e, 7 f und 7 h haben je eine Zeile (1 bis 12, 26 bis 29; 13 bis 15 als Negative). Ohne Zeile und ohne Fänger ist Nr. 7 c, Satz *Hat das Binary sich vor Ablauf der Grenze selbst beendet, ist es nie dieser Befund*, für den Lauf mit Ablauf (V-1).

Eigene Mutationen in einer Wegwerfkopie von `tools/pruefung` (eine Datei, je Mutation per Umgebungsvariable geschaltet; Basis-Image der Stufe `deps`, `--network none`, 4 GiB, 4 CPU). Die unmutierte Kopie ist grün.

| Nr. | Mutation | Zeile | Ergebnis |
|---|---|---|---|
| m1 | Lauf mit Ablauf: Umgebung des Prozesses dazu | 26 | rot: `AufrufStellen` |
| m2 | erwartete Seite der Datei mit maskiert | 11 | rot: `MaskeSeiten` |
| m3 | `d` der Maske ist jede Dezimalziffer (`\p{Nd}`) statt ASCII | 9 | **überlebt**, ganze Suite (V-3) |
| m4 | vor dem Signal zählt `time` statt `time=` | 4 | **überlebt**, ganze Suite (V-4) |
| m5 | Lauf mit Ablauf: Zeitgrenze doppelt | 7, 26 | **überlebt** (V-1) |
| m6 | Lauf mit Ablauf: das Warten auf offene Ströme zählt zur Grenze | 7, 27 | **überlebt** (V-1) |
| m7 | Befund zum Platzhalter entfällt bei `SIGINT` | 10 | **überlebt** (V-5) |
| m8 | immer `SIGTERM` | 5 | rot: `Signal` |
| m9 | Maske ersetzt nur die erste Zeile der Form | 9 | rot: `MaskeForm`, `WartetAufAlleZeilen` |
| m10 | kein Signal (gegen die Fälle der Gegenprobe) | H12 bis H14 | rot: h12, h13, h14 |
| m11 | Maske `time=\S+` (gegen die Fälle der Gegenprobe) | H14 | rot: h14 |

m5 bis m7 liefen gegen die Tests `TestHandbuchAblauf…` und `TestHandbuchAufruf…`; eine Datei mit `--- Ablauf` führt allein `handbuch_ablauf_test.go`. Die Raten des Plans (20/20, 0 von 3000) sind nicht nachgemessen.

## Review F-1 bis F-9

| Befund | Stand | Beleg |
|---|---|---|
| F-1 Kommentar am Zeittest | geschlossen | nennt die gemessene Ursache (`text file busy`) im Indikativ |
| F-2 zweite Aufrufstelle | geschlossen | `TestHandbuchAufrufStellen`; m1 rot |
| F-3 Maske auf der Datei | geschlossen | `TestHandbuchAblaufMaskeSeiten`; m2 rot |
| F-4 Kommentar und Plan nennen mehr | geschlossen | Test und Zusatztabelle nennen *keinen Port*; Zeile 4 sagt, was H12 nicht fängt. Eine neue Aussage dieser Art steht in §3 (V-1) |
| F-5 zwei Lesarten | geschlossen | `SPEC-200` Nr. 7 f und 7 h; der Kommentar folgt noch nicht (V-2) |
| F-6 Raten und Maß | geschlossen | §3 nennt 20/20 und das Maß 0 von 3000 |
| F-7, F-8 (INFO) | erledigt | Ursache und Maß stehen in §3 |
| F-9 Beispiel mit `http` | geschlossen | Datei und Kapitel nennen `https`; am Binary bestätigt |

## Kapitel am gebauten Binary

Stufe `build` des Zweigs, `start` im Container ohne Netz, je mit `TERM` und mit `INT`:

| Umgebung | Fehlerausgabe | Standardausgabe, Ausgangswert |
|---|---|---|
| `MODE=mock` | `start: bereit mode=mock listen=127.0.0.1:8080` | leer, 0 |
| Beispiel *Upstream* | Warnung `tls_pruefung_aus`, danach `start: bereit mode=hybrid` | leer, 0 |
| Beispiel *Admin* | Warnung `admin_klartext`, danach `start: bereit mode=mock` | leer, 0 |
| ohne Umgebung (nur `TERM`) | `start: bereit mode=mock` | leer, 0 |

Die Zeilen gleichen den drei Beispiel-Dateien bis auf die Zeit. Die im Kapitel genannten Abschnitte (*Dienst starten und beenden*, *Modus hybrid*, *TLS der Admin-Schnittstelle*) gibt es.

## Befunde

| ID | Kategorie | Befund | Adresse |
|---|---|---|---|
| V-1 | MEDIUM | **Zeitgrenze an der Aufrufstelle mit Ablauf ohne Fänger.** Eine doppelte Grenze (m5) und das Mitzählen des Wartens auf offene Ströme (m6) überstehen die Tests. §3 (*Lieferung*, Zeile zu 7 a, b) sagt: *Die Zeitgrenze als Argument des Aufrufs fangen Zeile 7 (mit Ablauf)*; das trifft für den Wert der Grenze nicht zu: Die Fälle in `TestHandbuchAblaufZeitgrenze` enden bei 2 s wie bei 4 s in der Grenze. `TestHandbuchZeitgrenzeUndWarten` führt allein `version` und das Beispiel ohne Ablauf; der Lauf mit Ablauf ist die dritte Aufrufstelle. Das Programm hält beides ein (gemeinsamer Code in `neuerProzess` und `werte`, gelesen). `AGENTS.md` §3.15 | Implementer: Fall mit Ablauf (Ende des Binary vor der Grenze, offener Strom darüber hinaus; Ende zwischen Grenze und doppelter Grenze), Satz in §3 berichtigen, oder als Negativ mit Grund führen |
| V-2 | LOW | **Veralteter Kommentar.** `TestHandbuchAblaufMaskeForm` sagt, `SPEC-200` Nr. 7 h nenne die letzte Zeile ohne Zeilenende nicht; Nr. 7 h nennt sie. In §6 mit Ausgang *offen* geführt (`AGENTS.md` §3.7, §3.9) | Implementer, vor dem Merge |
| V-3 | LOW | **ASCII-Ziffer ungefangen.** Nr. 7 h verlangt für `d` eine ASCII-Ziffer; das Alphabet des Generators führt keine andere Dezimalziffer (m3). Folge im Betrieb: allein ein Binary, das solche Ziffern in die Zeit schriebe, bliebe grün. `AGENTS.md` §3.17 | Implementer (Zeichen aus Bytewerten ins Alphabet, `AGENTS.md` §3.18) oder Negativ |
| V-4 | LOW | **`time=` vor dem Signal ohne Gegenprobe zum `=`.** Zählt die Bereitschaft jede Zeile mit `time` am Anfang, bleibt die Suite grün (m4); die Teile in `TestHandbuchAblaufBereitschaft` führen keine solche Zeile | Implementer oder Negativ |
| V-5 | INFO | Die Fälle zum Platzhalter führen allein `SIGTERM` (m7). Der Code unterscheidet das Signal dort nicht | keine Pflicht |
| V-6 | INFO | Das Kapitel nennt als Aufgabe *die Zeilen …, die der Dienst beim Start auf die Fehlerausgabe schreibt*. Das Binary hat eine weitere Zeile des Starts (`start: gespeicherter Service weicht von der Konfiguration ab`, `src/bootstrap/lebenszyklus.go`), die ein Beispiel ohne vorbefülltes Datenverzeichnis nicht erreicht; das Kapitel sagt sie nach Nr. 1 nicht. Ob die Aufgabe so reicht, ist eine Frage an die Abnahme | Validator bzw. Planner |

## Plan gegen Code

Die geänderten Dateien entsprechen der Liste in §3; `Dockerfile`, `Makefile`, `harness/mk`, `.dockerignore`, `src/` und `spec/` sind unverändert, wie §3 sagt. `harness/gegenproben.stempel` ist nach den Übergangsregeln nicht committet. Die Größe von 1188 Zeilen stimmt. Außer V-1 fand sich keine Abweichung.
