# Review-Report: slice-race-laufzeit-modell — 2026-12-01

**Review-Art:** Code — geprüft gegen Plan, Vertrag, Entscheidungen und Hard Rules, nicht gegen die DoD.

**Gegenstand:** `git diff e48f8583..6cd710a6` (Zweig `slice-race-laufzeit-modell`; Vertrag `3d69de7a`, Teile `e5fb6106`, `7cc41fe4`, `0cee1202`, Plan `6cd710a6`).

**Skill:** `.harness/skills/reviewer.md` @ `c3741274` ·
**Modell:** claude-opus-5-5 · **Datum:** 2026-12-01

> **Zitier-Form** *(dieser Block bleibt stehen — er ist Norm, kein
> Ausfüll-Hinweis)*. Dieser Report friert ein; was er zitiert, bewegt sich
> weiter. Deshalb: **Kennung, nicht Adresse** — `slice-<Kennung>` statt seines
> Lifecycle-Pfads, `make <target>` statt eines Links auf die Sensor-Datei, eine
> Baseline-Stelle als Tag und Pfad in Inline-Code statt als Link. Ein `pfad`-Feld
> auf den geprüften Gegenstand ist davon nicht betroffen.

**Eingangs-Kontext:**

- Plan `slice-race-laufzeit-modell` (§1, §3 mit Z1 bis Z5 und der Messung, §4, §6)
- `SPEC-122` Nr. 5 und Nr. 11 (c, d, h, j), `SPEC-217` Nr. 5 c, `SPEC-285` Nr. 1 bis 3 (Fänger Z6d und Z9a)
- [ADR-0007](../plan/adr/0007-race-detektor-im-gate.md), `CO-040`
- `LH-QA-06`, `LH-RB-03`
- `AGENTS.md` (Hard Rules, besonders §3.9, §3.10, §3.12, §3.13, §3.15, §3.16)
- Messdaten des Implementers (`json-vorher-model`, `json-nachc-1`, `voll-nachc-2`), selbst gelesen; die Zeiten unten aus diesen Dateien sind von mir ausgewertet

**Läufe dieses Reviews:** fünf Container nacheinander, ohne Netz, ohne Mount, `--memory=4g --memory-swap=4g --cpus=4`, unter der Sperre des Hosts; Image aus der Stufe `source` des Stands `6cd710a6` auf `golang:1.27.1-trixie` (`sha256:73378ce08492`); je Mutation eine frische Kopie von `/src` im Container; Host mit 20 Kernen, Load Average (1 min) 5,4 bis 8,4 vor und nach jedem Lauf; Messender: der Reviewer. Kein voller Lauf über `./...`, kein `make gates`, kein `make gegenproben`; `make docs-check` ist über diesen Report gefahren.

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Nr. 11 j ist eine neue Klausel, und ihre Randform „ein Fänger, der Zeit misst, bleibt im Ursprungspaket, die abgeteilten Mengen laufen als eigene Prozesse daneben“ steht weder im Vertrag noch im Raster. Vor dem Umbau liefen die erschöpfenden Mengen im selben Prozess vor `TestLiesRueckgabeZeit`, danach überlappen sie ihn (Lauf 1 des Implementers, `-json`: `TestLiesRueckgabeZeit` beginnt um 17:34:55,56, `TestLiesRueckgabeErschoepfendZeichen` endet um 17:34:57,57); Lauf 2 ist an ihm rot (1 von 3, ohne Fehler im Code, je erstes Symbol eine Goroutine, GOMAXPROCS-Kerne je Prozess besetzt). Damit steigt die Gefahr einer roten CI ohne Fehler im Code, gerade gegen den Auflösungs-Trigger von `CO-040`, und die Zelle ging erst nach dem Code offen an den Architect. | `AGENTS.md` §3.12, §3.16 | `docs/plan/planning/in-progress/slice-race-laufzeit-modell.md` · „Randformen (§3.12, §3.16): kein neuer Vertrag.“ | ja — `make test-race` in der Form von `SPEC-217` Nr. 5 c, wiederholt; die Überlappung zeigt `go test -json` | Randform eines neuen Vertrags erst nach dem Code offen |
| F-2 | MEDIUM | Nach §3 liegt die Projektion für `hexagon/model` (1112 s), `rueckgabesymbole` (616 s) und `rueckgabezeichen` (569 s) bei 450 s oder darüber, und §3 verlangt dafür die Rückgabe an den Planner vor dem Handoff; §6 trägt eine Rückgabe allein für `csdlv2` und `driving/admin`, und zwar in einem Risiko mit Ausgang *eingetreten*, nicht als Zeile mit Ausgang *offen*. Wer §6 liest, sieht für Teil A keine offene Frage, obwohl die eigene Projektion für `model` über der Zeitgrenze von 600 s liegt. | `AGENTS.md` §3.13 | `docs/plan/planning/in-progress/slice-race-laufzeit-modell.md` · „Adresse Planner: die Projektion von `csdlv2` und `driving/admin` liegt bei 450 s oder darüber“ | nein — Planinhalt | Rückgabe nur im Bericht, nicht in §6 |
| F-3 | MEDIUM | Der Fänger von Z1 (drei lokale Läufe unter 450 s) bleibt auf dem Stand ohne jeden Umbau grün (`3d69de7a`: 245,9 s, 176,3 s, 131,8 s; der Plan sagt selbst „in der es schon vorher erfüllt war“). Die Zusage des Slice, Abstand auf dem Runner, hat damit keinen Fänger, der den Umbau von seinem Fehlen trennt, und das Negativ „kein Gate“ nennt dafür weder Grund noch Folge noch Maß; für `csdlv2` (173,1/178,5/160,3 s gegen 176,3 s) und `driving/admin` (131,2/136,1/115,5 s gegen 131,8 s) zeigt die eigene Messung keinen Gewinn über der Streuung. | `AGENTS.md` §3.15 | `docs/plan/planning/in-progress/slice-race-laufzeit-modell.md` · „kein Gate (`SPEC-122` Nr. 9, benanntes Negativ)“ | nein — nur ein Lauf auf dem Runner trennt; lokal trennt kein Lauf | Fänger grün auf dem Stand vor der Änderung |
| F-4 | LOW | Das Maß des akzeptierten Negativs in Nr. 11 d („4 von 4 Verzeichnissen …, deren Name auf `test` endet“) blieb stehen, als dieselbe Nummer die Liste auf sechs Pakete erweiterte; heute enden fünf Verzeichnisse unter `src/` auf `test`, alle in der Liste, und eines der Liste besteht nicht. | `AGENTS.md` §3.9 | `harness/vertraege/SPEC-122-test-race.md` · „Maß: am 2026-11-29 stehen 4 von 4 Verzeichnissen“ | nein | Maß eines Negativs nach Änderung der Menge nicht nachgezogen |
| F-5 | INFO | `TestHilfspaketSucheFormen` führt `admintest` als Ziel (und eines darunter), anders als `rueckgabetest` aber weder unter `ohneFund` noch unter `nachbarn`. Weil Ziel und Ausnahme dieselbe Liste lesen, fängt der Fall der Ziele das Entfernen (MI1 unten); benannt ist allein die fehlende Achse. | Maintainability | `src/bootstrap/hilfspaket_import_test.go` · `"src/adapters/driving/admin/admintest", "src/adapters/driving/admin/admintest/tief",` | ja — `make test` | Element einer Menge nur auf einer Achse geführt |
| F-6 | INFO | `SPEC-122` Nr. 5 adressiert einen Test mit Zeitgrenze, der nur unter dem Detektor und ohne Rennen kippt, an den Planner; §6 adressiert `TestLiesRueckgabeZeit` an den Architect. Die Zuordnung klärt der Planner. | `SPEC-122` Nr. 5 | `docs/plan/planning/in-progress/slice-race-laufzeit-modell.md` · „Adresse Architect: den Fänger nicht lockern“ | nein | — |
| F-7 | INFO | Bewertung des Ziels, Zahlen ohne Urteil über die Abnahme (das ist die Frage des Verifiers). Teil A: im roten Lauf begann `TestLiesRueckgabeErschoepfend` nach rund 257 s (600 − 343), lokal allein nach 83,2 s, und der Rest nach ihm brauchte lokal 10,8 s (`json-vorher-model`); mit demselben Faktor 3,09 läge `model` ohne die Mengen im roten Lauf bei rund 290 s, unter 450 s. Plan-Projektion (1112 s) und diese Schätzung liegen um das 3,8-fache auseinander, keine ist ein Beleg. Für die zwei neuen Pakete gibt der rote Lauf nur eine Untergrenze des Faktors der Mengen (343 ÷ 76,8, mindestens 4,47). Teil B: `TestEntropieDerPositionen` trägt 8,4 % der Testzeit von `admin` (8,87 von 105,5 s allein), gleichmäßig skaliert 470,7 auf rund 431 s, 4 % unter der Marke; `csdlv2` zeigt in der Form 5c keinen Gewinn. Nach diesen Zahlen nimmt der Slice wahrscheinlich den Abbruch von `model` weg; den Abstand unter 450 s auf einem Runner wie im roten Lauf belegt er für `csdlv2` und `driving/admin` nicht. | — | `docs/plan/planning/in-progress/slice-race-laufzeit-modell.md` · „k × höchster Wert (k = 5,07)“ | nein — Lauf auf dem Runner | — |
| F-8 | INFO | Höchster Heap von A4 der V2-Suite ohne Detektor (Speicherwächter alle 20 ms abgetastet, Wegwerfkopie, ein Lauf je Stand): vorher 163 MiB, nachher 305 MiB, die Grenze `speicherLimit` liegt bei 512 MiB; die Dokumente über `a4Probe` laufen jetzt zugleich, der Abstand sinkt vom 3,1- auf das 1,7-fache. §6 begründet *Speicher ohne Befund* mit den 4 GiB des Containers, nicht mit der Grenze des Wächters, die das Risiko nennt. | — | `src/hexagon/ports/outbound/outboundtest/metadata_codec_v2_vertrag.go` · „faelle := append(gross, klein...)“ | ja — `make test-race` (der Wächter bricht mit `Speicherwächter:` ab) | — |

## Mutationen dieses Reviews

Je Mutation ein Prozess je Paket, `-count=1`, ohne Detektor außer MZ5; gefahren sind allein die Tests im Muster `Erschoepfend` (Teil A) bzw. `Hilfspaket` (MI1). Die Mutationen MA1, MA2 und MA3b liegen an Elementen, die der Implementer nicht nennt.

| Nr. | Zeile | Mutation (Produktcode, außer MI1) | Ergebnis |
|---|---|---|---|
| N0 | — | keine | alle drei grün (2,69 s; 1,43 s; 1,43 s) |
| MA1 | Z4, Symbolmenge | `liesReturnWert`: Zeile mit Tabulator und Wort `representation` liefert Keine (die Zeichenmenge endet stets auf `minimal`, die Strukturmenge führt keinen Tabulator) | `TestLiesRueckgabeErschoepfendSymbole` rot (etwa Zeile Tabulator, Backslash, `,return=representation`: 0, Orakel 2), die anderen zwei grün; 1 von 1 |
| MA2 | Z4, Zeichenmenge | `liesPreferZeile`: Zeile aus 22 Bytes mit Tabulator an Stelle 3 und `l` am Ende liefert Keine | `TestLiesRueckgabeErschoepfendZeichen` rot (0, Orakel 1), die anderen zwei grün; 1 von 1 |
| MA3 | — | Zeile aus acht Symbolen (Leerzeichen, `return`, Leerzeichen, `=`, Leerzeichen, `minimal`, Leerzeichen, `;`) liefert Keine | alle grün: die Zeile liegt jenseits der benannten Prüfgrenze (6, 7, 7 Symbole); kein Befund, Fehler meiner ersten Fassung |
| MA3b | Z4, Strukturmenge | dieselbe Zeile ohne das Leerzeichen vor `;` (sieben Symbole) liefert Keine | `TestLiesRueckgabeErschoepfendStruktur` rot (0, Orakel 1), Symbole und Zeichen grün; 1 von 1 |
| MZ5 | Z5 | `liesPreferZeile` schreibt die Zeile in eine Variable des Pakets; `-race`, allein `TestLiesRueckgabeErschoepfendSymbole` | `WARNING: DATA RACE` (16 Meldungen), Test rot nach 177,6 s; 1 von 1 Prozess |
| MI1 | Importverbot | `hilfsAdmin` aus der Liste in `imHilfspaket` genommen | `TestHilfspaketSucheFormen` rot (`fehlt: … importiert src/adapters/driving/admin/admintest`); `TestKeinProduktcodeImportiertHilfspaket` grün, denn für ein Paket, das nicht besteht, gibt es keinen Pflicht-Treffer |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/hexagon/model/rueckgabetest/` | geprüft, ohne Befund: `folgenParallel`, `summeHoch`, `erschoepfend`, `orakelZeilen`, `preferOrakel`, `preferOrakelZeile`, `alsRunen` und die vier Ausdrücke sind nach Rückübersetzung der Namen und der Konstanten Zeile für Zeile gleich dem Stand `e48f8583` (selbst verglichen); `AlsRunen` ist verschoben, nicht kopiert (Nr. 11 d) |
| `src/hexagon/model/rueckgabezeichen/`, `src/hexagon/model/rueckgabesymbole/` | geprüft, ohne Befund: die drei Rümpfe sind als Menge der Zeilen gleich dem alten Rumpf (Symbole, Längen 6/7/7, Rahmen, Zählungen `1948717`/`2396745`/`2396745`, Prüfungen der Ergebnisse); Goroutinen je erstes Symbol (11, 8, 8) unverändert; Symbol- und Strukturmenge laufen im selben Prozess nacheinander, kein `t.Parallel`; F-1 |
| `src/hexagon/model/` (`rueckgabe_test.go`, `vorbedingung_test.go`) | geprüft, ohne Befund: nur Namen der Hilfen geändert; der Kopf von `TestLiesRueckgabeBackslashStellen` nennt die neuen Orte |
| `src/adapters/driving/admin/tokenentropie/`, `tokendatei_zusagen_test.go` | geprüft, ohne Befund: Kopf und Rumpf von `TestEntropieDerPositionen` byte-gleich umgezogen (`diff` leer), Build-Bedingung `unix` mitgenommen, kein Name aus `export_test.go`, keine Hilfe; kein anderer Ort im Repo nennt die alte Datei für diesen Test |
| `src/hexagon/ports/outbound/outboundtest/` (`zeileV2A4`) | geprüft, ohne Befund an der Zählung: `a4Fall` liefert für Dokumente über `a4Voll` Bytes 0, die großen zählen wie vorher in keiner der beiden Zahlen; Untergrenze von 300 Dokumenten unverändert; `a4Fall` meldet aus den Arbeitern nur mit `t.Errorf`; F-8 |
| `src/bootstrap/hilfspaket_import_test.go` | geprüft: Pflicht-Treffer für `rueckgabetest`, Menge 15 × 8 × 24 = 2880 nachgerechnet; F-5 |
| `harness/vertraege/SPEC-122-test-race.md` | geprüft: Nr. 11 d und 11 j; die Entscheidung *Teilen* nennt Alternativen, Wahl und Folge; F-4 |
| Produktcode, `Dockerfile`, `harness/mk/`, `tools/` | geprüft, ohne Befund: im Diff unverändert |
| Commits | geprüft, ohne Befund: jede Nachricht nennt `LH-QA-06`; Teil B steht nach Teil A in eigenen Commits (§4) |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 3 |
| LOW | 1 |
| INFO | 4 |

**Finding-Klassen dieses Laufs:** Randform eines neuen Vertrags erst nach dem Code offen · Rückgabe nur im Bericht, nicht in §6 · Fänger grün auf dem Stand vor der Änderung · Maß eines Negativs nach Änderung der Menge nicht nachgezogen · Element einer Menge nur auf einer Achse geführt

## Verdikt

**Merge-blockierend:** ja — drei MEDIUM. F-1 und F-3 betreffen das Ziel des Slice selbst (ein roter Lauf ohne Fehler im Code, kein Fänger für den Abstand auf dem Runner); F-2 ist eine fehlende Adresse nach `AGENTS.md` §3.13. Die Rümpfe der verschobenen und geteilten Tests sind unverändert, und jede Menge fängt eine Mutation an einem eigenen Element.

**Übergabe:** Findings gehen an den Implementer; F-1 und F-3 sind Plan- und Vertragsfragen (Rückkante Review → Plan, Adresse Architect und Planner). Die Finding-Klassen gehen in die Slice-Closure §7. Dieser Report ersetzt keine Verifikation.
