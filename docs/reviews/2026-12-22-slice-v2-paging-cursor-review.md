# Review-Report: slice-v2-paging-cursor — 2026-12-22

**Review-Art:** Code — gegen Planung, technische Spezifikation und Hard Rules.

**Gegenstand:** `slice-v2-paging-cursor` · `fb62a06405f9976e09dc5bc6fce1c97e5b4bf3fd..fafaf7c20eda0c1180c23090293366efc6dde7d9` · Tree `0445a157155770e7e431c302c16b2edd3770ad83`

**Skill:** `.harness/skills/reviewer.md` @ c374127428337373b2201417807b612b290aa4dd · <!-- d-check:ignore (Adopter-spezifischer Skill-Pfad, existiert im Ziel-Repo ggf. nicht) -->
**Modell:** GPT-6 · **Datum:** 2026-12-22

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

**Eingangs-Kontext** (die Verträge, gegen die geprüft wurde — ohne
diese Liste ist der Lauf nicht reproduzierbar):

- `slice-v2-paging-cursor` (§1, §3 C1–C13, §4, §6), angenommene Sendung an `slice-v2-paging-modi`.
- [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) und `ARC-004`, `ARC-011`.
- `LH-FA-17` d, `LH-FA-09`, `LH-FA-10`, `LH-QA-02`, `LH-QA-05`, `LH-RB-01`. `SPEC-177` Nr. 1/2/4a/5/7–10, `SPEC-191` Nr. 3, `SPEC-126` Nr. 10/11, `SPEC-190`, `SPEC-195` Nr. 1/2/3/11/12, `SPEC-196` Nr. 2/5/10 sowie die im Plankopf benannten Root-, Leser- und Antwortverträge.
- `harness/README.md` und die vendorte Baseline `v6.18.1` · `regelwerk/modul-08-agentenrollen.md` §Rollen-Sequenz für einen Slice und §Rollen-Regeln, `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill, `regelwerk/modul-05-planning-harness.md` §Ziel-Form: Slice.
- Vorbefunde der Reviews `2026-12-16-slice-v2-paging-konfiguration`, `2026-12-16-slice-v2-paging-bausteine-review`, `2026-12-22-slice-v2-paging-review`, `2026-12-22-slice-v2-datetimeoffset`, der Paging-Nachprüfung und zugehörigen Pläne.
- `AGENTS.md` (Hard Rules)

---

## Findings

Jedes Finding folgt dem **§Output-Schema des Reviewer-Skills** — der
verbindlichen Single Source of Truth. Die Spalten unten sind nur
**gespiegelt** (Bequemlichkeit beim Ausfüllen), nicht neu definiert; bei
Abweichung gilt der Skill bzw. dessen Quelle
`v6.18.1` · `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill
— die Quelle des vorstehenden Schemas.

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | C2 und C7 versprechen alle Key-Positionen ohne Stelligkeitsgrenze, die Raster führen für nichtleere Keyfolgen allein ein bis drei Keys. R01 lässt den Vergleich und R02 die Formprüfung ab dem vierten Key entfallen, wobei das vorhandene Modellpaket jeweils grün bleibt und die unabhängige Vier-Key-Probe eine fehlende Folgeseite bzw. die Annahme der falschen Wertart meldet, während §6 für die übrige Stelligkeit keine Prüfgrenze nennt. | `SPEC-177` Nr. 5/7 c, `SPEC-191` Nr. 3 d/e, `AGENTS.md` §3.10, §3.15 | `src/hexagon/model/paging_cursor_test.go` · `for n := 1; n <= 3; n++` in `TestCursorOrdnung` und `TestCursorPositionForm`; `src/hexagon/services/mock/paging_cursor_test.go` · `for n := 1; n <= 3; n++` in `TestCursorTokenTypForm` | ja, R01/R02 und `TestReviewerCursorVierterKey` | Fänger schmaler als Zusage, Menge unbeschränkt oder ohne Achsenliste |
| F-2 | MEDIUM | C6 sagt die vollständige Positionsausgabe je Wertfamilie zu, die Dienst-Fänger erzeugen Folgetokens für zwei der acht Arten (int32 und string), während die Token-Typformprobe alle Formen allein am leeren Ergebnis deutet. R03 verändert bei der Ausgabe den UTC-Text eines Zeit-Keys und lässt das vorhandene Mock-Paket grün, während die unabhängige Zeit-Key-Seitenfolge den 3. statt des 2. Juni als ersten Folgetreffer liefert. | `SPEC-177` Nr. 5/7 a–c, `SPEC-166` Nr. 3 e, `AGENTS.md` §3.15 | `src/hexagon/services/mock/paging_cursor_test.go` · `func TestCursorTokenTypForm` und `u.en.setze(setProducts)`; `src/hexagon/services/mock/blaettern.go` · `token, err := cursorToken(l.d.ID, seite.segmente, folge)` | ja, R03 und `TestReviewerCursorZeitAusgabe` | Fänger führt nur eine Form der Eingabe |
| F-3 | MEDIUM | C9 und C7 versprechen den Link bzw. die Bindung an jedes Segment mit genau einmal dekodiertem Tokennamen, die Cursor-Diensttests führen innerhalb des gewöhnlichen Querybudgets zwei von 5184 Namensformen, deren vollständige Menge `pagingTokenNamen` bereits für Offset bildet. R04 behandelt die übrigen zulässigen Namensformen im Cursor-Pfad fälschlich als gewöhnliche Segmente und das Mock-Paket bleibt grün, während die Zusatzprobe mit zwei einzeln prozentkodierten Namenszeichen ODR-E6005 statt der zweiten Seite erhält. | `SPEC-177` Nr. 2/7 a und c, `AGENTS.md` §3.15, §3.17 | `src/hexagon/services/mock/paging_cursor_test.go` · `for _, name := range []string{"$skiptoken", "%24skiptoken"}` in `TestCursorTokenBindung` und `namen := []string{"$skiptoken"}` in `TestCursorTokenOrte`; `src/hexagon/services/mock/blaettern_test.go` · `func pagingTokenNamen` | ja, R04 und `TestReviewerCursorTokenNamen` | Fänger führt nur eine Form der Eingabe |
| F-4 | MEDIUM | C13 führt den F1-Ausgabefehler im bestehenden Parallelfänger allein auf der Erstseite, sodass der vertraglich ebenso aktive F1-Pfad einer Folgeseite ohne parallele Aufrufe bleibt. R05 schreibt ausschließlich dort die Dienstgröße zurück, wobei die beiden vorhandenen Paralleltests in 5/5 Race-Prozessen grün bleiben und die ergänzte Folgeseitenklasse mit 128 parallelen F1-Aufrufen pro Lauf das Datenrennen in 5/5 Prozessen meldet. | `SPEC-177` Nr. 5, `SPEC-195` Nr. 12, `AGENTS.md` §3.10, §3.15 | `src/hexagon/services/mock/zustand_test.go` · `{query: "paging=cursor&customPageSize=1", set: "Sks", code: model.CodeE6006}`; `src/hexagon/services/mock/blaettern.go` · `if len(token) > maxCursorToken {` | ja, R05 und `TestReviewerPagingGleichzeitigFolgeF1` | Zweig ohne Lauf unter dem Detektor |

## Gegenproben und Prüfstand

Der Implementer-Vollgate am geprüften HEAD endete mit Exit 0 um 18:13:19 CET. Gate-Log `/tmp/odata-cursor-gates-fafaf7c2.log` (SHA-256 `bf2e980ecac821acaf56a645badf3eb511ff43d90a4a22256b68e83706d35ff4`), Gate-Stempel und kanonischer Hash `6c948cc18c7bb5d01efb42201d1e9b3ed605ff06aeca5fa1052c1b53e342eed8`. Die Blockpfade des Plans ergeben unabhängig gemessen 1781 Einfügungen und Löschungen über 16 Pfade, unter der vor Code gesetzten Marke 1900 (Schätzung 1385). Das erste Code-Commit `17a74dce` folgt auf den Planstand `039cc6e9`. Die übernommene gemeinsame Basis und ihre Codec-Änderungen sind von den 16 Messpfaden disjunkt.

Die Implementer-Laufdateien wurden unabhängig nachgezählt: 104 Manifest-Einträge (99 gewöhnliche Zielprozesse, zwei Race-Mutationen mit je fünf Einzelprozessen, drei Wirkungsarme mit je 20 Wiederholungen), 104 identische ORIGINAL/RESTORE-Paare. Alle 99 normalen Ziel-Logs tragen den benannten FAIL und keinen Build-Fehler bzw. Panic, beide Race-Mutationen 5/5 Detektormeldungen, die drei Wirkungsarme je 20 Ziel-FAILs. Der C8-Nachlauf nach der kleinen Testkorrektur enthält 8/8 Ziel-FAILs sowie Regression und Lint mit Exit 0. Die Produktdateien blieben zwischen dem Implementer-Mutationsstand und Review-HEAD unverändert. Belege: `/tmp/odata-cursor-probes/manifest.tsv`, `/tmp/odata-cursor-mutations-isoliert.log`, `/tmp/odata-cursor-probe-logs-isoliert` und `/tmp/odata-cursor-c8-lint-ecf6dbdb.log`.

Eigene Proben (Messender Reviewer) im exakten HEAD-Archiv, SHA-256 `310e16ee669d86578d583c803606297364b41399e1d8b5a6cab46e83e51fa815`. Prüfbild `sha256:b91ca38f3a970e27862b6c324cb1b756ed417407a98e493f865d933f3016393c`, `CGO_ENABLED=1`. Systemd-Scope und Container jeweils vier CPUs und 4 GiB, kein zusätzlicher Swap, Rechnersperre, `--network none` und `--read-only`, temporäres Container-Dateisystem, Archiv per stdin. Die ersten beiden Aufbauten endeten vor Mutationsstart (fehlender Testimport und fehlende CGO-Einstellung). Sie zählen nicht als Gegenproben. Logs `/tmp/cursor-review-fafaf7c2-setup-abbruch.log` und `/tmp/cursor-review-fafaf7c2-setup-cgo-abbruch.log`. Nach beiden Korrekturen liefen die fokussierten Nullproben Modell und Mock sowie die Race-Nullprobe grün. Alle folgenden Änderungen wurden separat in der Container-Kopie vorgenommen und die vier Originalpfade vor und nach jeder Probe per SHA-256 geprüft.

| Probe | Zusage und unabhängige Mutation | Tatsächlicher Ausgang |
|---|---|---|
| R01 | C2 Vergleich ab viertem Key abbrechen | Modellpaket grün. `TestReviewerCursorVierterKey` rot: erwartete zweite Entity fehlt. |
| R02 | C7 Typprüfung ab viertem Key abbrechen | Modellpaket grün. `TestReviewerCursorVierterKey` rot: falsche Art am vierten Key akzeptiert. |
| R03 | C6 UTC-Positionswert allein bei der Token-Ausgabe verändern | Mock-Paket grün. `TestReviewerCursorZeitAusgabe` rot: dritter statt zweiter Datumstreffer. |
| R04 | C7/C9 im Cursor-Pfad nur zwei Namensformen berücksichtigen | Mock-Paket grün. `TestReviewerCursorTokenNamen` rot: E6005 statt Fortsetzung. |
| R05 | C13 gemeinsame Konfiguration allein bei F1 einer Folgeseite überschreiben | Vorhandene Paralleltests 5/5 grün, erweiterte Folgeseitenklasse 5/5 Race-FAIL. |
| R06 | C1 fehlenden Modus als Cursor statt Offset behandeln | `TestOffsetFenster` rot: Kopf cursor statt offset und falsches Fenster. |
| R07 | C3 Position nur bei im aktuellen Bestand vorhandener Positions-Entity anwenden | `TestCursorBestandswechsel` rot: zuvor liegender Schlüssel 1 erscheint in der leeren Restseite. |
| R08 | C4 bei genau einem zusätzlichen Treffer das Seitenfenster ungeschnitten belassen | `TestCursorFenster` rot: bei G=1 sind zwei Entities auf der Erstseite. |
| R09 | C5 auf letzter Folgeseite nur verbleibende Treffer zählen | `TestCursorFenster` rot: Count 1 statt 2 auf Folgeseite. |
| R10 | C8 Ausgabebudget auf die Erstseite beschränken | `TestCursorTokenBudget` rot: 200 und Schreiberaufruf statt ODR-E6006. |
| R11 | C10 Paging-Kopf bei HEAD auslassen | `TestCursorFenster` rot: HEAD-Kopf fehlt. |
| R12 | C11 Kompatibilitätsprüfung bei nachgestelltem OrderBy auslassen | `TestBlaetternVertraeglichkeit` rot: unzulässiges OrderBy wird angenommen, Ort des späteren Verstoßes verdrängt die vorherige Unverträglichkeit. |
| R13 | C12 Collection-Schreiber allein auf Cursor-Folgeseite anderen Kontext übergeben | `TestCursorPortArgumente` rot: Schreiberargumente der folgenden Seiten weichen bei ctx ab. |

Der gültige Review-Lauf begann um 18:43:38 und endete um 18:50:13 CET mit Exit 0. Die Hostlast (1/5/15 min) betrug davor 26.39/26.90/24.48 und danach 28.58/26.70/25.17. Vor der ersten Mutation liefen die fokussierten Nullproben und die vollständigen Modell- und Mock-Pakete grün. Die Schlussnullprobe führte die Reviewer-Tests (Modell 0.008 s, Mock 0.141 s) und die beiden Paralleltests mit Detektor (2.414 s). Die vier Originaldateien wurden nach jeder Mutation und am Ende bytegleich wiederhergestellt. Es gab 12 gewöhnliche Mutationen mit je eigenem Testprozess und R05 in 10 getrennten Race-Prozessen, je mit Testwiederholungszahl 1. R01–R04 führten ihre vorhandenen und zusätzlichen Suiten jeweils in getrennten Prozessen. Die Zeiten kennzeichnen die Läufe; daraus folgt keine Laufzeitaussage.

R05 führt im erweiterten Raster 42 Methodenklassen in 16 Goroutinen und vier Runden (2688 Aufrufe je Prozess, davon 128 F1-Folgeseiten). Die Detektormeldungen nennen den Schreibzugriff in cursorErgebnis und den konkurrierenden Lesezugriff in dienstFuer. Die Rate wird je Prozess gezählt, selbst wenn der Detektor mehrere Warnungen meldet. Messender Reviewer, Hostlast (1/5/15 min) pro Prozess:

| Prozess | Bestand vorher | Bestand nachher | Erweiterung vorher | Erweiterung nachher |
|---|---|---|---|---|
| 1 | 25.28/26.05/24.92 | 25.39/26.05/24.93 | 25.39/26.05/24.93 | 25.39/26.05/24.93 |
| 2 | 25.39/26.05/24.93 | 24.96/25.95/24.90 | 24.96/25.95/24.90 | 24.96/25.95/24.90 |
| 3 | 24.96/25.95/24.90 | 24.96/25.95/24.90 | 24.96/25.95/24.90 | 25.44/26.03/24.93 |
| 4 | 25.44/26.03/24.93 | 25.44/26.03/24.93 | 25.44/26.03/24.93 | 26.53/26.25/25.01 |
| 5 | 26.53/26.25/25.01 | 26.53/26.25/25.01 | 26.53/26.25/25.01 | 26.53/26.25/25.01 |

Vollständiger eigener Laufbeleg: `/tmp/cursor-review-fafaf7c2-mutations.log`, SHA-256 `da59f7272f300aa4fd15dcd589e9e02b7a2204a406b16af13ef7c728327ab3d0`. Prüfarchiv, Laufskript und Reviewer-Fixtures liegen unter `/tmp/cursor-review-fafaf7c2.tar`, `/tmp/cursor-review-run-locked.sh` und `/tmp/cursor-review-fafaf7c2/extra/`. Die Vergleichswerte sind ASCII. Der Report und die drei Reviewer-Fixture-Dateien wurden nach dem Schreiben auf Rohbytes gegengelesen.


## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/hexagon/model` | Gemeinsame Filter-/Ordnungs-Pipeline, Vergleich der acht Wertfamilien in geführten Positionen, Gleichstand, Projektion, Typ- und Formgrenzen sowie Ausgabe nur bei nötiger Folge geprüft, ohne weiteren Befund neben F-1. |
| `src/hexagon/services/mock` | C1, C3–C5, C8, C10–C12 sowie die übrigen Prüfungen von C6/C7/C9/C13 geprüft, ohne weiteren Befund neben F-2 bis F-4. Aktuelle Produktproben der vier Finding-Klassen grün. |
| `src/adapters/driven/odata/urlparserv2` | Geerbter Optionsrang, Eingabe- und Querybudget, Kompatibilitäts- und Leserform geprüft, ohne Befund. |
| `src/bootstrap` | Satzwahl je Version und Plus-Lesart, Größe, V2-Fehlerursachen und bisheriger V4-Pfad geprüft, ohne Befund. |
| `tests/integration` und `tests/e2e` | Normaler Cursor-Rundlauf, Kopf-/Ressourcenwege, Offset und V4/Record/Replay, F1-Ausgabefehler und letzte Seite geprüft, ohne Befund innerhalb der verwendeten Fixture-Formen. |
| `docs/user` | Fortsetzung nach Schlüssel, Neu-Lesen, notwendiges Tokenbudget, schlüssellose Prüfung und Nachweisgrenzen sowie Snapshot-Zwischenstufe geprüft, ohne Befund. |
| `docs/plan/planning` und `spec` | Scope, Randformenraster, Folgeannahme, Quellenrang, Plan und Vertragsstand vor Code sowie Größenmarke geprüft, ohne weiteren Befund neben den vier Nachweislücken. |
| `harness` und `.harness` | Unveränderte Gates, Traceability, Reviewer-Skill und Baseline-Rollenfolge geprüft, ohne Befund. |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 4 |
| LOW | 0 |
| INFO | 0 |

**Finding-Klassen dieses Laufs:** Fänger schmaler als Zusage, Menge unbeschränkt oder ohne Achsenliste · Fänger führt nur eine Form der Eingabe (2) · Zweig ohne Lauf unter dem Detektor

## Verdikt

**Merge-blockierend:** ja. Vier MEDIUM-Befunde betreffen die Nachweisdeckung der zugesagten Klassen und gehen zur Klärung an den Implementer bzw. Planner.

**Übergabe:** Findings gehen an den Implementer (Rückkante
Review → Plan bei Plan-Defekt); die **Finding-Klassen** gehen zusätzlich
in die Slice-Closure §7 und von dort in den Zähler. Dieser Report selbst
ist ein **Lauf-Beleg** (Audit: dieser Diff, dieser Skill, dieses Modell,
dieses Verdikt) — er wird über Läufe hinweg nicht wieder gelesen, und
muss es nicht. Der Report ersetzt keine
Verifikation — DoD-/Spec-Konformität prüft der Verifier separat
(Modul 11; anderes Prüf-Artefakt, anderer Eingabe-Kontext).
