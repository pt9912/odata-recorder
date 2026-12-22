# Review-Report: slice-v2-paging-konfiguration — 2026-12-16

**Review-Art:** Code und Plan gegen Produktspezifikation, Architekturentscheidung und Hard Rules.

**Gegenstand:** `slice-v2-paging-konfiguration`, `334b5f08..8c20be3e`.

**Skill:** `.harness/skills/reviewer.md` @ c3741274 · <!-- d-check:ignore (Adopter-spezifischer Skill-Pfad, existiert im Ziel-Repo ggf. nicht) -->
**Modell:** GPT-6 · **Datum:** 2026-12-16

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

- Plan `slice-v2-paging-konfiguration`, insbesondere G01 bis G07, Zuständigkeit der Folgeslices und Randformen.
- `LH-FA-17` Zusage d, `LH-FA-12`, `SPEC-110` Nr. 1, 2, 9, 12, 17, 18 und 20, `SPEC-139` Nr. 2, `SPEC-175` Nr. 8, `SPEC-177` Nr. 10, `SPEC-179`, `SPEC-201` Nr. 4 und 11.
- `AGENTS.md` §3 und `2026-12-02-slice-v2-query-plus-review` (Rang bei falschem Typ der Version, Handbuchumfang und Prozessgrenze). [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)
- Handoff für `8c20be3eff2082a228a99ab7b2f20cb81a3fd597`: `gates-passed.head` und der nachgerechnete Inhaltshash stimmten mit den Stempeln überein. Das Protokoll `/tmp/paging-config-implementer/gates.log` enthält frische Stufen für Unit-Tests, Race-Detektor und Handbuch sowie elf grüne Integrationsstufen. Die fokussierte Ausgangsprobe und 24 ursachengenaue Implementer-Mutationen stehen in `gezielt.log`. Die frühere Vollpaket-Nullprobe des Mutationswerkzeugs brach mit Exit 2 ab. Die Mutationen wurden im gezielten Docker-Lauf mit grüner Ausgangsprobe belegt.

## Findings

Spalten nach dem §Output-Schema des Reviewer-Skills (`v6.18.1` · `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill).

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | G04 sagt Prüfung in jedem Modus zu. `TestPageSizeInJedemModus` führt nur V4, und die übrigen V2-Matrizen prüfen den Einzelschlüssel in `record` sowie das Dateifeld in `replay`. P4 und P5 bleiben in den Repo-Paging-Tests grün, obwohl im Gegentest V2 mit `1001` über den Einzelschlüssel in `replay` oder über die Datei in `record` ohne Fehler bis zur Anlage von `DATA_DIR` kommt und bei `hybrid` in beiden Wegen die Größenmeldung neben der Modusmeldung fehlt. | `SPEC-110` Nr. 17 b und 20, `AGENTS.md` §3.15 und §3.16 | `src/bootstrap/paging_konfig_test.go` · `func TestPageSizeInJedemModus` | ja, Bootstrap-Tests mit P4 und P5 | Fänger führt nur eine Form der Eingabe |
| F-2 | MEDIUM | `TestBuildPageSize` gibt Build einen einzelnen Dienst je ungültigem Wert, während `TestBuildPageSizeDienste` nur gültige Dienstlisten prüft. P7 und P8 beschränken je eine der beiden Prüfungen auf den ersten Dienst und bleiben in den Repo-Paging-Tests grün. Bei ungültigem zweitem oder drittem Dienst liefert der Gegentest ein Handle und beobachtet eine geöffnete Ablage statt `model.ErrUngueltig`. | `SPEC-139` Nr. 2, `SPEC-110` Nr. 20, `AGENTS.md` §3.15 | `src/bootstrap/paging_konfig_test.go` · `func TestBuildPageSizeDienste` | ja, Bootstrap-Tests mit P7 und P8 | Fänger führt nur eine Form der Eingabe |

## Gegenproben

P1 bis P8 liefen in einer Prozesskopie aus dem durch den Gate-Log identifizierten Testimage `sha256:910b1b604084b2adc6c729d769a460eeead321ebb441e91be2046ccc502c8339`, ohne Netz, unter der gemeinsamen Sperre, mit vier CPUs und 4 GiB RAM. Host-Mount und Container-Root waren schreibgeschützt. Der erste Aufbau endete am schreibgeschützten Standardpfad des Go-Caches. Der korrigierte Lauf legte den Cache im Container-Tmpfs an. Das Repo-Raster `^(TestPageSize|TestBuildPageSize)` und die getrennte Zusatzprobe liefen am Ausgangsstand grün. Je Mutation lief ein fokussierter Repo-Go-Testprozess ohne Detektor und bei Grün ein weiterer Prozess mit der unabhängigen Probe.

| Probe | Zusage und Mutation | Ergebnis |
|---|---|---|
| P1 | G01, gesetzte Werte späterer V2-Dateieinträge mit Vorgabe überschreiben | `TestPageSizeDienste` rot, etwa `[7 1000 1000]` statt `[7 1000 42]`. |
| P2 | G02, das Rand-Trimmen nur am Dateifeld auslassen | `TestPageSizeLesen` und `TestPageSizeASCII` rot wegen falscher Ablehnung gültiger Werte. |
| P3 | G03, beim Einzelschlüssel mit `strings.TrimSpace` zusätzlich vertraglich ausgeschlossenen Leerraum entfernen | `TestPageSizeFormUndVersion` rot. Eingaben werden angenommen oder erhalten den falschen Grund. |
| P4 | G04, beim V2-Einzelschlüssel in `replay` bzw. V2-Dateifeld in `record` ohne Wertprüfung die Vorgabe setzen | Repo-Fänger grün. Die Zusatzprobe meldet bei `1001` fehlenden Fehler und angelegtes `DATA_DIR` an beiden Einstellwegen. |
| P5 | G04, die Größenprüfung bei V2 plus `hybrid` auslassen | Repo-Fänger grün. Die Zusatzprobe meldet für beide Einstellwege nur `MODE` statt zusätzlich des Größenfehlers. |
| P6 | G05, bei Konkurrenz zur Datei rohen statt getrimmten Einzelschlüssel als gesetzt werten | `TestPageSizeQuellen` rot wegen falscher Konfliktmeldung bei reinem Leerraum. |
| P7 | G06, die Bereichsprüfung allein für den ersten Dienst ausführen | Repo-Fänger grün. Die Zusatzprobe meldet mit `-1` und `1001` je am zweiten und dritten Dienst ein Handle und einen Zugriff auf die Ablage. |
| P8 | G06, gesetzte Werte von V4 allein beim ersten Dienst abweisen | Repo-Fänger grün. Die Zusatzprobe meldet mit Wert 42 am zweiten und dritten V4-Dienst ein Handle und einen Zugriff auf die Ablage. |
| P9 | G07, Schlüssel aus dem Katalog der Startkonfiguration in `SPEC-110` Nr. 2 entfernen | Unverändertes Katalog-Image grün, Mutation rot mit `SERVICE_PAGE_SIZE in konfig*.go (Zeile 26), nicht in SPEC-110`. |

Das Entfernen allein der Zuordnungszeile `SPEC-179` ließ `katalog` grün. Der Katalog liest seine Spec-Schlüsselmenge aus `SPEC-110` Nr. 2 (`SPEC-201` Nr. 4 b). `SPEC-179` und den Hinweis zur ausstehenden Offset-Verdrahtung habe ich im Diff gelesen. Der separate Implementer-Lauf mit entfernter Handbuchzeile meldet `SERVICE_PAGE_SIZE fehlt im Handbuch`. Protokolle der eigenen Läufe liegen unter `/tmp/paging-config-reviewer/`.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/bootstrap/konfig.go`, `konfig_dienste.go`, `konfig_version.go` | Geprüft. Dienstweise Werte, Feldtyp, letzter JSON-Wert, ASCII-Form, Fehler ohne Wert und Vorrang des Quellenkonflikts sind im Diff nachvollziehbar. F-1 betrifft die Abdeckung der Mode-/Version-Kombinationen. |
| `src/bootstrap/version.go`, `export_test.go`, `version_wahl_test.go` | Geprüft. Der Root normalisiert in einer Kopie und prüft vor der Ablage. Der Testzugang liest nur den gespeicherten Dienstwert und der Zähler führt die hinzugekommenen Versionszugriffe. F-2 betrifft die Mehrdienst-Lücke im Fänger. |
| `tests/e2e` | Geprüft, ohne Befund. Der neue Fall ruft das Binary in der Prozessstufe für beide Einstellwege auf und prüft Exit, stderr und DATA_DIR für ungültige Grenzen. F-1 trägt die zusätzlichen Bootstrap-Modi. |
| `spec/spezifikation.md` | Geprüft, ohne Befund. Schlüssel, Form und Build-Prüfung sind spezifiziert. Die Wirkung bleibt an die kommende Offset-Verdrahtung gebunden. |
| `docs/user` | Geprüft, ohne Befund. Schlüssel, Dateifeld, Typ, V2-Vorgabe, V4-Abweisung und Beginn der Wirkung entsprechen dem Slice-Stand. |
| `docs/plan/planning` | Geprüft. Reiner Move und anschließende Link-Nachzüge stehen in getrennten Commits. Die Übernahme der Offset-Wirkung steht beim Folgeslice. F-1 und F-2 betreffen die Fänger der Zusagen in §3 und §6. |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 2 |
| LOW | 0 |
| INFO | 0 |

**Finding-Klassen dieses Laufs:** Fänger führt nur eine Form der Eingabe

<!--
Die Klassen-Zeile ist der Übergabepunkt in den Steering-Loop-ZÄHLER. Sie
wird bei der Slice-Closure (§7) ins Beobachtungs-Register eingetragen und
dort gezählt; bei 3x wird der Reviewer-Skill geschärft (Modul 10 §Pflege).

DIE KLASSEN-BEZEICHNUNG MUSS ÜBER LÄUFE HINWEG STABIL SEIN. Dieser Report
kennt das Register NICHT (er ist Lauf-Beleg) — die Zuordnung zur Beobachtung
passiert erst bei der Slice-Closure und braucht den wiedererkennbaren Namen.
Ab dann zitiert die Closure die Kennung; dort ist die Bezeichnung nur noch
Label. Niemand muss alte Reports lesen: die Häufung steht im Register, nicht
in einem Archiv-Scan.
-->

## Verdikt

**Merge-blockierend:** ja, F-1 und F-2.

**Übergabe:** F-1 und F-2 gehen an den Implementer und den Planner. Die Finding-Klasse geht in die Closure. Das Doku-Gate wurde auf diesem Bericht gefahren und meldete 0 Befunde.
