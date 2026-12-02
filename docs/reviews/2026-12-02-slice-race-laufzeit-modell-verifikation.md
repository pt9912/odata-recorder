# Verifikationsbericht: slice-race-laufzeit-modell — 2026-12-02

**Frage:** Bauen wir es richtig? Geprüft gegen DoD und Plan, `harness/vertraege/SPEC-122-test-race.md` (Nr. 5, Nr. 11 c, d, h, j), `harness/vertraege/SPEC-217-ci.md` (Nr. 5 c), `CO-040` und [ADR-0007](../plan/adr/0007-race-detektor-im-gate.md).

**Gegenstand:** Zweig `slice-race-laufzeit-modell` bei `02f1e7de` (enthält `main` bei `3f863dea`). Review: `2026-12-01-slice-race-laufzeit-modell-review` (F-1 bis F-8), danach Architect `91515023` und Fix-Runde `15098c25`. Verifikation einmalig.

**Modell:** claude-opus-5-5 · **Datum:** 2026-12-02

## Verdikt

Die Liefer-Punkte 1 bis 3 der DoD sind in der lokalen Messform erfüllt, F-1 bis F-4 des Reviews sind geschlossen, und `make gates` ist laut Protokoll des Implementers grün mit frischen Stufen `test` und `race`.
`TestLiesRueckgabeZeit` ist nicht gelockert: Grenze, Längen, die 20 Formen, `besteZeit` und die Prüfungen stehen unverändert, geändert ist allein die Messung, wie `SPEC-122` Nr. 11 j sie erlaubt; unter fünf Prozessen Last war er in 40 von 40 eigenen Läufen grün, und zwei quadratische Leser an Stellen, die der Implementer nicht nannte, waren in 8 von 8 und 5 von 5 Läufen rot.
Die DoD ist **noch nicht vollständig**: Closure-Notiz, Register, Ausgänge der Risiken und Paarungen stehen aus, und §6 *Abstand auf dem Runner* wartet mit Ausgang *offen* auf den Planner.
Zwei LOW (V-1, V-2) und zwei INFO; kein Befund blockiert.

## Sensoren und Läufe

Jeder Lauf mit Docker lief in einem Container ohne Netz und ohne Mount, `--memory=4g --memory-swap=4g --cpus=4`, in zwei Abschnitten unter der Sperre der schweren Läufe des Hosts (01:16 bis 01:25 und 01:27 bis 01:37); vor jedem Lauf zeigte `free -g` mindestens 8 G verfügbar und `df -h /` mindestens 20 G.
Image: Stufe `source` aus einem Export von `02f1e7de` (`git archive`), darauf `golang:1.27.1-trixie` mit den Test-Binaries `model.test`, `rueckgabezeichen.test` und `rueckgabesymbole.test` unter dem Detektor; jede Mutation im Dateisystem des Containers, `model.test` dort neu gebaut.
Last neben dem Test wie in Z6 des Plans: fünf Prozesse (vier Schleifen der Zeichenmenge, eine der Symbol- und Strukturmenge), alle unter dem Detektor, um vier Kerne.
Je Prozesslauf `-test.run '^TestLiesRueckgabeZeit$' -test.count=1`. Messender: der Verifier. Host mit 20 Kernen; Last des Hosts (Load Average, 1 min) je Block unten.

| Lauf | Gegenstand | Ergebnis |
|---|---|---|
| G0 | keine Mutation | 0 von 40 rot; je Lauf 1 bis 2 s; Last des Hosts 4,6 bis 7,9 |
| G1 | `elementEnde`: je Byte in einem Anführungszeichen-Paar Zusatzarbeit (Abstand zum `"`) ÷ 512, quadratisch in der Länge des Paares | 8 von 8 rot, je Lauf genau die vier Formen mit fremdem Paar (`fremdes Paar ohne Backslash`, `mit Backslash`, `mit Folge von Backslashes`, `offenes fremdes Paar`), Verhältnis rund 4600 bis 6400; Last 1,3 bis 2,1 |
| G2 | `ueberLeerraum` (in `vorbedingung.go`): je Leerzeichen Zusatzarbeit (Abstand zum Beginn) ÷ 512 | 5 von 5 rot, je Lauf genau die vier Formen mit Leerraum, Verhältnis rund 5200 bis 6500; Last 1,7 bis 6,3 |
| G3 | wie G1, Zusatzarbeit ÷ 65536 (schwacher quadratischer Anteil) | 2 von 5 rot (je ein bis zwei Formen mit fremdem Paar, Verhältnis 148 bis 160), 3 von 5 grün; Last 10,7 bis 11,5; V-2 |

Die Stellen von G1 bis G3 nennt der Plan nicht: seine Mutationen liegen in `liesPreferZeile`, `liesAnfuehrung` und `LiesRueckgabe`, `elementEnde` und `ueberLeerraum` kommen in ihnen nicht vor.

**Nicht selbst gefahren** (Auftrag: kein voller `make gates`, keine Serie zu 300, Abschnitte unter der Sperre höchstens rund 10 Minuten):

- `make gates`. Gelesen ist das Protokoll des Implementers (`race-implementer/gates2.log`, 2026-12-02 00:54, nach `02f1e7de` um 00:26; `make groessenmarke` nennt darin `slice-metadata-xml-typen` aus `main`): `gates rc=0`; die Stufe `test` lief frisch (`pruefung test: ok`, 287,3 s), ebenso `race` (`pruefung race: ok`, 372,7 s), `lint` und `build`. Aus dem Cache (`CACHED`) kamen `deps`, die Kopien der Stufe `source`, `pruefung`, `katalog-bin` und `katalog` ganz, die Werkzeugstufen von `groessenmarke` und `zeichen` und die vorbereitenden Schichten von `test`, `race` und `lint`. Ob der Arbeitsbaum dabei sauber war, sagt das Protokoll nicht.
- Ein Lauf in der Form von `SPEC-217` Nr. 5 c auf dem Stand nach der Fix-Runde (rund 12 Minuten, länger als ein Abschnitt der Sperre); V-1.
- Die Raten von Z6 zu 300 Prozessläufen: aus den Protokollen des Implementers nachgezählt (unten), nicht wiederholt.
- Die Namenslisten nach `SPEC-122` Nr. 11 h mit Untertests: nicht neu erzeugt; die Listen der Testfunktionen sind selbst gezählt (Z1a).

## DoD

| Punkt | Stand | Beleg |
|---|---|---|
| Teil A, `src/hexagon/model` | erfüllt in der lokalen Messform; V-1 | §3 *Messung*: drei Läufe der Form 5c, jedes Paket mit Tests des alten `model` unter 450 s (höchstens 219,3 s), mit Last vor und nach, Messendem, Zeit je Test vorher und nachher und Projektion; die drei Läufe liegen auf dem Stand vor der Fix-Runde, Lauf 2 rot an `TestLiesRueckgabeZeit` |
| Teil B, `csdlv2` und `driving/admin` | erfüllt in der lokalen Messform | dieselben drei Läufe: höchstens 178,5 s und 136,1 s, `tokenentropie` höchstens 19,6 s, mit Projektion; kein Gewinn über der Streuung, im Plan so gesagt |
| Fänger fangen unverändert | erfüllt | Rümpfe und Listen selbst verglichen (unten); Mutationen je Menge bei Implementer und Reviewer, je an eigenen Elementen; G0 bis G2 |
| `make gates` grün, `test` und `test-race` frisch | erfüllt laut Protokoll des Implementers | oben; nicht selbst gefahren |
| Review und Verifikation | erfüllt | Review-Report; dieser Bericht |
| Doku-Update | erfüllt | `SPEC-122` Nr. 5, Nr. 11 d (Liste der sechs Hilfspakete, Maß 5 von 5: `find src -type d -name '*test'` nennt fünf Verzeichnisse, alle in der Liste) und Nr. 11 j; `SPEC-217` Nr. 5 c; kein Ort in `spec/` oder `harness/` nennt einen alten Ort eines umgezogenen Tests, der alte Name steht allein als Anlass in Nr. 11 j |
| Closure-Notiz, Register, Ausgänge der Risiken, Paarungen | offen | Closure; die Häkchen in §2 sind leer |

## Review F-1 bis F-4

| Finding | Stand | Beleg |
|---|---|---|
| F-1 (Randform: ein Fänger, der Zeit misst, neben geteilten Mengen) | geschlossen | `SPEC-122` Nr. 11 j *Fänger, die Zeit messen* mit Entscheidung (Architect `91515023`); §6 trägt die Zeile mit Ausgang *entschieden*; Z6 in der Tabelle; Abhilfe in `15098c25`; der Plan nennt jeden Test in `model`, der Zeit misst (einen) |
| F-2 (Rückgabe nur im Bericht) | geschlossen | §6 *Abstand auf dem Runner* mit Ausgang *offen* und Adresse Planner, mit Schätzungen für jedes Paket des Gegenstands |
| F-3 (Fänger grün auf dem Stand vorher) | geschlossen | Z1 geteilt: Z1a mit Trennkraft (Liste je Paket, Mutation), Z1b als Beleg ohne Trennkraft benannt, Z1c als akzeptiertes Negativ mit Grund, Folge und Maß (0 von 6) |
| F-4 (Maß des Negativs in Nr. 11 d) | geschlossen | Maß 5 von 5 und `admintest` benannt; nachgezählt |

## Tabelle *Zusage · Fänger* gegen den Vertrag

| Nr. | Zusage | Stand |
|---|---|---|
| Z1a | die Mengen laufen nicht mehr im Prozess ihres Pakets | gehalten. Selbst gezählt (Testfunktionen der obersten Ebene je Verzeichnis unter `model`, `driving/admin` und `csdlv2`, `git grep` auf `3d69de7a`, `15098c25` und `02f1e7de`): `model` verliert `TestLiesRueckgabeErschoepfend`, `rueckgabezeichen` führt einen und `rueckgabesymbole` zwei neue Namen, `driving/admin` verliert `TestEntropieDerPositionen`, `tokenentropie` führt ihn; sonst gleich bis auf vier Tests in `csdlv2` aus `main` (`funktionsimport_test.go`, liegt in `3f863dea`); zwischen `15098c25` und `02f1e7de` kein Unterschied. Die Mutation des Implementers (Datei zurück, 1 von 1 je Paket) steht im Plan |
| Z1b | lokal unter 450 s | gehalten als Beleg ohne Trennkraft, so im Plan; V-1 |
| Z1c | Abstand auf dem Runner | akzeptiertes Negativ mit Grund, Folge und Maß; Auflösung über den Trigger von `CO-040` |
| Z2 | Namen und Ergebnisse gleich bis auf die Teilung | gehalten auf der Ebene der Testfunktionen (Z1a) |
| Z3 | dieselben Fälle | gehalten: Längen 6, 7 und 7 und die Zählungen `1948717`, `2396745` und `2396745` stehen unverändert in den Rümpfen |
| Z4 | ein umgezogener Fänger fängt dasselbe | gehalten: Rümpfe gleich (unten), Mutationen je Menge bei Implementer und Reviewer |
| Z5 | `LiesRueckgabe` weiter aus mehreren Goroutinen | gehalten: `rueckgabetest.Erschoepfend` ruft es in `folgenParallel`, je erstes Symbol eine Goroutine (11, 8, 8) |
| Z6 | `TestLiesRueckgabeZeit` neben den Mengen ohne Fehler grün; Grenze, Längen und Formen bleiben | gehalten: G0 0 von 40; Raten des Implementers nachgezählt (unten); quadratische Leser an anderen Stellen rot (G1, G2); die Fassung „ein Leser, der quadratisch liest“ gilt nur über der Grenze (V-2) |

**Rümpfe, selbst verglichen:**

- Die drei neuen Testfunktionen sind nach Rückübersetzung der Namen (`rueckgabetest.Erschoepfend` zu `erschoepfend`, `model.RueckgabeKeine` zu `keine` und so fort) die drei Blöcke des alten `TestLiesRueckgabeErschoepfend` auf `3d69de7a`, Zeile für Zeile.
- `folgenParallel`, `SummeHoch`, `Erschoepfend`, `OrakelZeilen`, `PreferOrakel`, `preferOrakelZeile`, `AlsRunen` und die vier Ausdrücke in `rueckgabetest/` sind nach Rückübersetzung gleich dem alten Stand (`diff` leer; `alsRunen` stand vorher in `vorbedingung_test.go`, und dort steht keine Kopie mehr).
- `TestEntropieDerPositionen`: Rumpf byte-gleich (`diff` leer, 54 Zeilen), Build-Bedingung `unix` mitgenommen.
- `zeileV2A4`: die großen Dokumente laufen auf den Arbeitern, und ihr Rückgabewert geht jetzt in `laeufe` ein; `a4Fall` zählt Zweiteilungen nur bis `a4Voll` Bytes und liefert für die großen Dokumente 0, die Zählung bleibt also gleich.
- `TestLiesRueckgabeZeit`: `zeitFormen` und `besteZeit` sind gleich dem Stand `3d69de7a` (`diff` leer); Grenze `128`, Längen `2000` und `64000`, Prüfung der Wahl und Zählung `n != 20` unverändert. Geändert ist allein die Messung: vorher das Minimum aus 20 kleinen Messungen und bis zu fünf große Versuche gegen die feste Grenze; nachher bis zu 16 Runden aus einer großen und fünf kleinen Messungen, beide je als Minimum über alle Messungen. Die kleine Seite wird dabei strenger (Minimum über bis zu 100 statt 20 Messungen), die große bekommt bis zu 16 statt 5 Versuche; das ist der Weg aus Nr. 11 j.

**Raten von Z6 aus den Protokollen des Implementers nachgezählt** (`race-implementer/log/z6-*.out`, Zeile `ROT`): vorher zwei Prozesse 0 von 10 und 0 von 100; vorher fünf Prozesse 1, 2 und 4 von je 100 (7 von 300); nachher zwei Prozesse 0 von 100; nachher fünf Prozesse 0 von je 100 (0 von 300); Mutationen 25 von 25 (`Name`), 8 und 12 (`liesAnfuehrung`), 8 und 12 (`Zeilen`), 5 von 5 (19 Formen). Die Zahlen im Plan stimmen.

## Befunde

| ID | Kategorie | Befund | Pfad | Adresse |
|---|---|---|---|---|
| V-1 | LOW | `SPEC-122` Nr. 11 j: „Die Teilung gilt erst, wenn jeder solche Test in den Läufen des Belegs grün ist.“ Die drei Läufe der Form 5c, die DoD Punkt 1 und 2 belegen, liegen auf dem Stand vor der Fix-Runde, und Lauf 2 ist dort an `TestLiesRueckgabeZeit` rot. Auf dem Stand nach der Fix-Runde gibt es keinen Lauf der Form 5c; an seiner Stelle stehen die Blöcke von Z6 (0 von 300, hier 0 von 40) und ein grüner Lauf von `make gates` ohne `--cpus=4`. Die Zeiten je Paket berührt die Änderung kaum (ein Test von etwa 1 bis 2 s), das Grün im Sinn von Nr. 11 j belegt allein die Ersatzform. | `docs/plan/planning/in-progress/slice-race-laufzeit-modell.md` · „Lauf 2 ist rot: `TestLiesRueckgabeZeit`“ | Planner: ob ein Lauf der Form 5c auf dem Stand vor dem Merge geschuldet ist oder Z6 als Beleg nach Nr. 11 j gilt |
| V-2 | LOW | Der Kopf von `TestLiesRueckgabeZeit` sagt: „Ein Leser, der quadratisch liest, liegt in jeder Messung über der Grenze.“ Das gilt nur, wenn der quadratische Anteil bei der kleinen Länge mehr als 3/28 (rund 10,7 %) des linearen ausmacht (32·(1+32x)/(1+x) > 128). G3, ein quadratischer Leser an einer der 20 Stellen mit kleinem Anteil, war in 3 von 5 Läufen grün. Dieselbe Fassung trägt Z6 im Plan („ein Leser, der an einer der 20 Stellen quadratisch liest, … in N von N Läufen rot“); die Mutationen des Implementers lagen mit Verhältnissen über 1000 weit über der Grenze. `SPEC-285` *Ungeprüft* nennt den anderen Baustein, nicht den Anteil unter der Grenze. Ob die Fix-Runde die Rate für solche Leser ändert, ist nicht gemessen. | `src/hexagon/model/rueckgabe_test.go` · „Ein Leser, der quadratisch liest, liegt in jeder Messung über der Grenze.“ | Implementer (Kopf und Z6 auf „über der Grenze“), Architect (ob `SPEC-285` *Ungeprüft* den Anteil unter der Grenze nennt) |
| V-3 | INFO | Den Aufruf des Blocks `z6-zvor-3` (1 von 100, im Plan unter fünf Prozessen gezählt) hält kein Skript fest. Die Dauer je Lauf (im Mittel 1,32 s) gleicht der der Blöcke mit fünf Prozessen (1,33 und 1,36 s), nicht der mit zwei (1,13 und 1,16 s); die Zuordnung ist plausibel, nicht belegt. | `docs/plan/planning/in-progress/slice-race-laufzeit-modell.md` · „7 von 300 (1, 2 und 4 in drei Blöcken zu 100)“ | — |
| V-4 | INFO | §6 *Abstand auf dem Runner* fragt den Planner „vor dem Handoff an den Verifier: ob der Slice mit dieser Zusage gemergt wird“; eine Antwort steht nicht im Plan. Der Verifier entscheidet sie nicht. | `docs/plan/planning/in-progress/slice-race-laufzeit-modell.md` · „Ausgang: offen; Adresse Planner“ | Planner |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 0 |
| LOW | 2 |
| INFO | 2 |

**Übergabe:** an den Planner (V-1, V-4; Closure), V-2 an Implementer und Architect. Messdaten des Verifiers: `race-verify/log/` im Scratchpad der Sitzung (`v-ohne`, `v-ee512`, `v-ul512`, `v-ee65536`).
