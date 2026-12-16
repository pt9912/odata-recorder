# Review-Report: slice-v2-paging-bausteine — 2026-12-16

**Review-Art:** Code gegen Slice-Plan, Verträge und Hard Rules.

**Gegenstand:** `d91cc5d1..b9a115e415839d4c6be1676b38a812f22f0c105f`. Die übernommene Gates-Evidenz zum geprüften Stand liegt im lokalen Lauf `odata-paging-gates-nach-lint.log` und im [GitHub-Lauf 49735547129](https://github.com/pt9912/odata-recorder/actions/runs/49735547129).

**Skill:** `.harness/skills/reviewer.md` @ `c3741274` · **Modell:** GPT-6 · **Datum:** 2026-12-16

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

- Plan `slice-v2-paging-bausteine` §1, §3 und §6, Anschlusspläne `slice-v2-filter-in`, `slice-v2-paging` und `slice-v2-paging-modi`
- `spec/lastenheft.md` mit `LH-FA-17` d und e, `LH-QA-02`, `LH-RB-01`
- `spec/spezifikation.md` mit `SPEC-160` Nr. 5–7, `SPEC-168` Nr. 1, 6 und 9, `SPEC-172` Nr. 2, 6 und 7, `SPEC-173` Nr. 4, 6, 8, 10 e und 11 sowie `SPEC-177` Nr. 1–3 und 7
- `spec/architecture.md` mit `ARC-004` und `ARC-011`, [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) und `AGENTS.md` §3
- Vorherige Findings derselben Adapter aus `2026-12-03-slice-v2-filter-funktionen-review`, `2026-12-02-slice-v2-query-plus-review`, `2026-12-02-slice-v2-schreib-eingabe-review`, `2026-12-01-slice-v2-rundlauf-review` und `2026-12-01-slice-v2-adresse-schluessel-review`

---

## Findings

Die Spalten folgen `v6.18.1` · `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill und dem repo-lokalen Reviewer-Skill.

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Die Zusatztabelle verspricht den Vorrang für jede unverträgliche Kombination. `TestBlaetternRang` kombiniert je drei Tokenfehler mit zwei der fünf Paare und je einer Paarreihenfolge. M-B06 lässt den Leser nach `paging=cursor&$orderby=Name` vorzeitig anhalten. Der Fänger bleibt grün, obwohl danach `customPageSize=0` als `wert` an `query/3` Vorrang haben muss. | `SPEC-173` Nr. 6, `SPEC-177` Nr. 1 e, `AGENTS.md` §3.15–3.16 | `src/adapters/driven/odata/urlparserv2/blaettern_test.go` · `verbindungen := [][]string{` | ja, M-B06 und die genannte Abfrage über `ParseURL` | Fänger führt nur eine Form der Eingabe |
| F-2 | MEDIUM | Die öffentliche Grenzprobe lässt sowohl bei 16384 als auch bei 16385 Tokenzeichen `zu_lang` an `query` gelten. Daher bleibt sie auch mit einer Gesamtschwelle von 32768 Byte grün, falls der Parser allein bei aktiver Paging-Einhängestelle beide Abfragen schon an `query` abweist. Der allgemeine Grenztest des Nachbarslices kann einen Fehler allein auf diesem Einhängungsweg übersehen. Die geltende Gesamtschwelle im geprüften Paging-Zweig beträgt 8192 Bytes und ist im Plan als absichtliche Abhängigkeit benannt. | `SPEC-173` Nr. 10 e, `SPEC-177` Nr. 1 a, `AGENTS.md` §3.15 | `src/adapters/driven/odata/urlparserv2/blaettern_test.go` · `erwartet das Token oder zu_lang an query` | ja, Probe nach Zusammenschluss der beiden Slices mit abgesenkter Grenze | Fänger lässt beide Ergebnisse an der Grenze zu |
| F-3 | MEDIUM | Die Werttests für Modus und Seitengröße bleiben grün, wenn der Leser CR oder LF am Wertende entfernt oder einen vierten Modus namens `auto` annimmt. Dann würden `paging=offset%0A`, `customPageSize=1%0D` und `paging=auto` angenommen. Der Vertrag verlangt jeweils `wert`. | `SPEC-177` Nr. 1 b und c, `AGENTS.md` §3.15 | `src/adapters/driven/odata/urlparserv2/blaettern_test.go` · `func TestBlaetternPaging(` und `func TestBlaetternGroesse(` | ja, M-B02b, M-B02c und M-B03b sowie die drei Abfragen über `ParseURL` | Fänger führt nur eine Form der Eingabe |
| F-4 | MEDIUM | Die Rasterzeile ordnet ein Token hinter dem Ende im Mock pauschal `wert` zu. Bei einem gültigen Offset-Token, dessen Position infolge eines kleineren Bestands hinter dem Fenster liegt, fordert `slice-v2-paging` §6 in der Zeile `Folgeseite lesen` eine leere Seite ohne Link. Der genannte `SPEC-177` Nr. 7 c entscheidet die Form nicht. | `SPEC-177` Nr. 4 und 7 c, `AGENTS.md` §3.12–3.13, §3.16 | `docs/plan/planning/in-progress/slice-v2-paging-bausteine.md` · `Token fremd, abgeschnitten, hinter dem Ende, verfallen` | nein, widersprüchliche Vorgabe der Pläne | Rasterzelle nennt einen Ort ohne diese Entscheidung |
| F-5 | LOW | Der erste Code-Commit `01d88dc8` prüft bereits Länge vor Alphabet. Die kanonische Fassung legt den Vorrang bei zwei gleichzeitigen Verstößen und die Einheit Unicode-Codepunkte erst in `a0264955` fest. | `AGENTS.md` §3.12 | `spec/spezifikation.md` · `Mehr als 16384 ergibt` | nein, Git-Reihenfolge | Randform erst nach dem Code entschieden |
| F-6 | LOW | Die Signaturübersicht des Schreibports führt `model.CollectionAntwort` ohne `FolgeLink`. Der Modelltyp und `SPEC-177` Nr. 3 führen das Feld. | `AGENTS.md` §3.9, `SPEC-168`, `SPEC-177` Nr. 3 | `spec/spezifikation.md` · `model.CollectionAntwort{Wurzel, Set string; Entities []Entity; Anzahl Anzahl; Auswahl, Accept []string}` | nein, Doku-Angleichung | Berichtigung erreicht nicht jede Stelle |
| F-7 | LOW | Die Risikozeile wartet auf die Wiederholung der Gates nach der Lint-Korrektur. Der lokale Lauf am geprüften Stand und der GitHub-Lauf `49735547129` sind laut Übergabe grün. | `AGENTS.md` §3.9 | `docs/plan/planning/in-progress/slice-v2-paging-bausteine.md` · `weiter offen bis zur Wiederholung nach den zwei Lint-Korrekturen` | nein, Stand des Plans | Berichtigung erreicht nicht jede Stelle |
| F-8 | INFO | Für den Architect des Anschlusses: Eine erste Abfrage mit 32768 rohen Query-Bytes kann gültig sein und weitere Treffer haben. Nr. 2 übernimmt jedes ihrer Segmente und fügt das Token an. Der unverändert gefolgte Link überschreitet dadurch die Grenze und ergibt nach Nr. 1 a `zu_lang`, bevor die nächste Seite entsteht. | `SPEC-177` Nr. 1 a, 2 und 4, `SPEC-173` Nr. 10 e | `spec/spezifikation.md` · `ein Client, der ihm unverändert folgt, erhält die nächste Seite` | ja, am Mock mit eingebundener Seitengenerierung | Folge-Link überschreitet die Grenze der ersten Abfrage |

## Eigene Mutationsprobe

`SPEC-210` auf einer Wegwerfkopie von `b9a115e4`, netzlos, 4 CPUs und 2 GiB ohne zusätzlichen Swap. Messender Reviewer, Last des Hosts pro Mutation 11,56 bis 13,44 bei 4 Container-CPUs. Je Mutation ein Prozess für den benannten Test. Bei einem grünen Fänger lief ein weiterer Prozess für das ganze Paket.

| Nummer | Mutation | Fänger | Ergebnis |
|---|---|---|---|
| M-B01a | Grenze auf 16385 | `TestPruefeTokenGrenze` | rot |
| M-B01b | Bytes statt Codepunkte zählen | `TestPruefeTokenGrenze` | rot |
| M-B01c | `zu_lang` im Adapter zu `wert` umsetzen | `TestBlaetternTokenLaenge` | grün im Paket |
| M-B02c | `auto` als vierten Modus akzeptieren | `TestBlaetternPaging` | grün im Paket |
| M-B02b | CR und LF am Wertende entfernen | `TestBlaetternPaging` | grün im Paket |
| M-B03a | Seitengröße 1001 akzeptieren | `TestBlaetternGroesse` | rot |
| M-B03b | CR und LF am Wertende entfernen | `TestBlaetternGroesse` | grün im Paket |
| M-B04 | Zweiter `customPageSize`-Wert gilt still | `TestBlaetternDoppelt` | rot |
| M-B05 | `cursor` vor `$orderby` ohne Kompatibilitätsfehler | `TestBlaetternVertraeglichkeit` | rot |
| M-B06 | Lesen nach dem Kompatibilitätsfehler `cursor` vor `$orderby` beenden | `TestBlaetternRang` | grün im Paket |
| M-B07 | Token mit Text `offset` setzt auch `Modus` | `TestBlaetternDeutetNichtToken` | rot |
| M-B09 | Präfix prüft nur die Wurzel | `TestFolgeLinkSetUndWurzel` | rot |
| M-B10 | Zusätzliches `__next` vor `results` schreiben | `TestFolgeLinkAusgabe` | rot |
| M-B11 | Leser schneidet alles ab dem ersten `?` ab | `TestRundlaufFolgeLink` | rot |
| M-B12 | V4-Schreiber ignoriert den Link | `TestFolgeLinkAbgelehnt` | rot |
| M-B13 | Leeres Token gilt als gültiger Wert | `TestBlaetternTokenFehlt` | rot |
| M-B14 | Token mit Größenangabe abweisen | `TestBlaetternVerbindung` | rot |
| M-B15 | Einhängestelle immer aktivieren | `TestEinhaengungBlaettern` | rot |
| M-B16 | Schreiben mit Link verwendet einen frischen Kontext | `TestFolgeLinkVertrag` | rot |
| M-B17 | Ausgegebenen Link bei wiederholtem Aufruf abwechselnd ändern | `TestFolgeLinkWiederholung` | rot |

Die 20 Mutationen am geprüften Stand ergaben 15 rote Fänger und 5 grüne Pakete. M-B01c bleibt am Stand mit 8192 Byte Gesamtgrenze aus dem im Plan benannten Grund grün.

Der V4-URL-Fänger B8 und der Lauf am gestarteten Binary für B15 sind im Diff und in der übernommenen Evidenz geprüft. Die 20 eigenen Mutationen umfassen für B15 den Adapter. Die zusätzliche Grenzprobe für die Konstellation nach dem Zusammenschluss mit `slice-v2-filter-in` wartete an der gemeinsamen Rechnersperre und wurde dort beendet. F-2 folgt aus den erlaubten Ausgängen des bestehenden Tests.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/hexagon/model` | geprüft, ohne Befund |
| `src/adapters/driven/odata/urlparserv2` | Verträglichkeit im unveränderten Stand und Fehlerorte der geprüften Paare geprüft. Weitere Befunde F-1 bis F-3. |
| `src/adapters/driven/odata/urlparser` | geprüft, ohne Befund |
| `src/adapters/driven/odata/jsoncodecv2` | geprüft, ohne Befund |
| `src/adapters/driven/odata/jsoncodec` | geprüft, ohne Befund |
| `tests/e2e` | Differentialprobe für die Einhängestelle und V2-Fehlerkopf im Diff geprüft, ohne Befund |
| `docs/plan/planning` und `spec` | geprüfte Vertrags- und Handoff-Stellen, Befunde F-4 bis F-8 |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 4 |
| LOW | 3 |
| INFO | 1 |

**Finding-Klassen dieses Laufs** · Fänger führt nur eine Form der Eingabe · Fänger lässt beide Ergebnisse an der Grenze zu · Rasterzelle nennt einen Ort ohne diese Entscheidung · Randform erst nach dem Code entschieden · Berichtigung erreicht nicht jede Stelle · Folge-Link überschreitet die Grenze der ersten Abfrage

## Verdikt

**Merge-blockierend:** ja, F-1 bis F-4.

**Übergabe:** F-1 bis F-3 gehen an den Implementer. F-4 und F-8 gehen über den Plan an den Architect. Der Implementer erhält die Berichtigungen F-5 bis F-7 für den Handoff. Die Finding-Klassen gehören in §7 der Slice-Closure und den Steering-Loop. Die DoD-Verifikation hat ihren eigenen Lauf.
