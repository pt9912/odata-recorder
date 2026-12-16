# Review-Report: slice-v2-linknachweis-modell — 2026-12-16

**Review-Art** · Code gegen Slice-Plan, Verträge und Hard Rules.

**Gegenstand** · `1d0b70ec5a65443d6e8e9a86c7b2b94eaa5d38a9..2d35adeb570583a840c1890588fa3b78cddaf19d`.

**Skill** · `.harness/skills/reviewer.md` @ `c3741274` · **Modell** GPT-6 · **Datum** 2026-12-16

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

**Eingangs-Kontext**

- `slice-v2-linknachweis-modell` §1, §3 und §6 sowie die Abgrenzung zu `slice-v2-linknachweis-baseline`.
- `spec/lastenheft.md` mit `LH-FA-11`, `LH-FA-17` g und `LH-FA-18`. `spec/spezifikation.md` mit `SPEC-127` Nr. 19 e bis h und l, Nr. 10 h und Nr. 17 sowie `SPEC-105` Nr. 8.
- [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md), `AGENTS.md` §3, `harness/README.md` und `v6.18.1` · `regelwerk/modul-08-agentenrollen.md` und `regelwerk/modul-10-review-harness.md`.
- Frühere Modellbefunde aus `2026-12-16-slice-v2-paging-bausteine-review`, `2026-12-02-slice-v2-filter-funktionen-modell-review`, `2026-12-02-slice-metadata-xml-typen-review`, `2026-12-01-slice-v2-funktionsimport-review` und `2026-12-01-slice-race-laufzeit-modell-review`.

---

## Findings

Die Spalten folgen `v6.18.1` · `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill und dem repo-lokalen Reviewer-Skill.

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Die Zielmengen-Fänger führen gleiche und verschiedene Schlüssel. Sie bleiben grün, wenn zwei kanonische Zeichenkettenschlüssel allein aufgrund unterschiedlicher Groß-/Kleinschreibung als identisch gelten. R1 führt dann für `'A'` und `'a'` nur einen Zielschlüssel. | `SPEC-127` Nr. 19 f und l, `AGENTS.md` §3.15 | `src/hexagon/model/linknachweis_test.go` · `func linkTestMenge(bits int) []string` und `func TestLinkBelegfolge(t *testing.T)` | ja, R1 | Fänger schmaler als Zusage |
| F-2 | MEDIUM | Der globale Belegvergleich wird über zwei Beobachtungen nur mit der Mitgliedsseite eines Teilbelegs geprüft. R2 erlaubt daher einer anderen Seite einer geschlossenen Kette, eine bereits gebundene Kennung oder Sequenz umzudeuten. | `SPEC-127` Nr. 19 l, `AGENTS.md` §3.15–3.16 | `src/hexagon/model/linknachweis_test.go` · `b.Provenienz = []model.Linkbelegseite{fremd}` | ja, R2 | Fänger führt nur eine Form der Eingabe |
| F-3 | MEDIUM | Die Folgeproben nach Datenkonflikt und Programmfehler verwenden dieselbe Sequenz mit neuer Kennung. Ändert die Ablehnung nur den Index Kennung → Sequenz, lehnt der Reducer einen späteren gültigen Aufruf mit derselben Kennung und neuer Sequenz ab. R3 und R4 lassen das Modellpaket grün. | `SPEC-127` Nr. 19 l, `AGENTS.md` §3.15 | `src/hexagon/model/linknachweis_test.go` · `wieder.ExchangeID = "spaeter-gueltig"` und `frisch.ExchangeID = "spaeterer-linkbeleg-"` | ja, R3 und R4 | Fänger führt nur eine Form der Eingabe |
| F-4 | MEDIUM | Der Bindungsfänger wechselt nur von Sammlung auf Einzel. R5 lässt den umgekehrten Wechsel für dasselbe Quelltripel zu und bleibt im Modellpaket grün. | `SPEC-127` Nr. 19 l, `AGENTS.md` §3.15–3.16 | `src/hexagon/model/linknachweis_test.go` · `func TestLinkBindung(t *testing.T)` | ja, R5 | Fänger führt nur eine Form der Eingabe |
| F-5 | MEDIUM | Die Eingabe-Eigenständigkeit nach Annahme wird am Vollbeleg beobachtet. R6 sortiert daraufhin die übergebene Zielliste ausschließlich bei einem angenommenen Teilbeleg und bleibt im Modellpaket grün. | `SPEC-127` Nr. 19 l, `AGENTS.md` §3.15 | `src/hexagon/model/linknachweis_test.go` · `func TestLinkEigenstaendigeDaten(t *testing.T)` | ja, R6 | Fänger führt nur eine Form der Eingabe |
| F-6 | MEDIUM | Alle ungültigen UTF-8-Folgen der Fixture beginnen am ersten Byte. R7 prüft nur die erste Rune der vier Set-, Schlüssel- und Navigationsfelder und lässt ein ungültiges Byte nach einem gültigen Präfix durch. Dieselbe Mutation weist das gültig kodierte Ersatzzeichen am Textanfang ab. | `SPEC-127` Nr. 19 l, `AGENTS.md` §3.15 | `src/hexagon/model/linknachweis_test.go` · `func TestLinkUngueltigeZeichenketten(t *testing.T)` | ja, R7 | Fänger schmaler als Zusage |

## Eigene Mutationsprobe

Der geprüfte Handoff hat laut übernommenem Protokoll `make -k -j1 gates` bestanden. Für die eigenen Proben lief dasselbe im Gate-Protokoll ausgewiesene Testimage `sha256:fb204b5b948ba1aac448b3405a559e5573b8675f845235ca35d1a80e66455489` mit per Git-Archiv kopiertem Quellstand `2d35adeb`. Je ein Prozess ohne Detektor unter einer gemeinsamen Rechnersperre, netzlos, mit vier Container-CPUs, 4 GiB RAM und ohne zusätzlichen Swap. Messender Reviewer. Die Ein-Minuten-Last des Hosts lag vor den Proben bei 6,37 bis 9,05 und nach den Proben bei 6,37 bis 9,05. Die Nullprobe des Modellpakets und die Nullprobe der Reviewer-Fänger waren grün.

| Zusage | Änderung | Fänger | Ergebnis |
|---|---|---|---|
| B1 | Quellschlüssel aus der Identität entfernen | `TestLinkIdentitaet` | rot |
| B2 | Leere Zielliste als nil liefern | `TestLinkLeere` | rot |
| B3 | Weitere positive Teilbelege beim Zusammenführen auslassen | `TestLinkMengen` | rot |
| B4 | Einen vollständigen Befund beim Teilbeleg zurücksetzen | `TestLinkMengen` | rot |
| B5 | Positives Paar außerhalb geschlossener Menge beim Teilbeleg annehmen | `TestLinkMengen` | rot |
| B6 | Verschiedene Ziele über Einzelbelege hinweg akzeptieren | `TestLinkMengen` | rot |
| B7 | Belegseiten nach Kennung sortieren | `TestLinkBelegfolge` | rot |
| B8 | Den jüngsten Gegenbeleg auswählen | `TestLinkErsterKonflikt` | rot |
| B9 | Sequenz 0 zulassen | `TestLinkUngueltigeRepraesentation` | rot |
| B10 | Den lokalen Vergleich der Belegidentität auslassen | `TestLinkGlobaleBelegidentitaet` | rot |
| B11 | Die Eingabeziele bei jeder Annahme umordnen | `TestLinkEigenstaendigeDaten` | rot |
| R1 | Zielschlüssel mit einem unterschiedlich geschriebenen ASCII-Buchstaben im einfachen Zeichenkettenliteral zusammenfallen lassen | `TestReviewerByteidentitaet` | Paket grün, Scratch-Fänger rot |
| R2 | Globale Belegidentität allein an der Mitgliedsseite prüfen | `TestReviewerBelegkollision` | Paket grün, Scratch-Fänger rot |
| R3 | Beim Datenkonflikt Kennung → Sequenz reservieren | `TestReviewerKonfliktIndex` | Paket grün, Scratch-Fänger rot |
| R4 | Beim Programmfehler die neue Kennung → Sequenz reservieren | `TestReviewerArgumentIndex` | Paket grün, Scratch-Fänger rot |
| R5 | Bindungswechsel nur von Sammlung auf Einzel abweisen | `TestReviewerKardinalitaet` | Paket grün, Scratch-Fänger rot |
| R6 | Ziele bei Annahme eines Teilbelegs in der Eingabe sortieren | `TestReviewerTeilbelegEingabe` | Paket grün, Scratch-Fänger rot |
| R7 | Bei Set-, Quellschlüssel- und Navigationsfeldern nur die Anfangsrune prüfen und das Ersatzzeichen am Anfang ablehnen | `TestReviewerUTF8` | Paket grün, Scratch-Fänger rot |

Die 18 Varianten ergaben elf rote vorhandene Fänger und sieben grüne Paketläufe. Bei den sieben grünen Varianten wurde je ein Scratch-Fänger im separaten Prozess aus der erwarteten Ursache rot. Die Ausgaben und die Scratch-Proben liegen unter `/tmp/linknachweis-review/`. `reviewer_test.go` und der Bericht wurden auf Rohbytes gegengelesen.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/hexagon/model/linknachweis.go` | Mengenlogik, Rangbildung, Belegvalidierung und Ausgabe im unveränderten Stand geprüft, ohne Produktbefund. |
| `src/hexagon/model/linknachweis_test.go` | Die Leere des Nullwerts, die Zusammenführung der drei Modellzustände, Grundordnung und Vorrang des früheren Belegs geprüft, ohne weiteren Befund neben F-1 bis F-6. |
| `src/hexagon/model/konflikt.go` | Navigationsursache, veröffentlichte Fehlerfelder und beide Sentinel geprüft, ohne Befund. |
| `docs/plan/planning` | Fachliche Abgrenzung, Zusagen und Randformen gegen den Vertrag geprüft. F-1 bis F-6 betreffen die Nachweisbreite von §3 und §6. |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 6 |
| LOW | 0 |
| INFO | 0 |

**Finding-Klassen dieses Laufs** · Fänger schmaler als Zusage · Fänger führt nur eine Form der Eingabe

## Verdikt

**Merge-blockierend** · ja, F-1 bis F-6.

**Übergabe** · Die sechs Befunde gehen an den Implementer. Die Finding-Klassen gehören in §7 der Slice-Closure und den Steering-Loop. Die DoD-Verifikation hat ihren eigenen Lauf.
