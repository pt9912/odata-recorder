# Review-Report: slice-v2-fremdoptionen — 2027-01-01

**Review-Art:** Code gegen Plan und Konventionen

**Gegenstand:** `5486385c..b5d55354`

**Skill:** `.harness/skills/reviewer.md` @ b5d55354
**Modell:** GPT-6 · **Datum:** 2027-01-01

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

- `slice-v2-fremdoptionen` §§1, 3 und 6, W5 der Welle, `SPEC-162`, `SPEC-173` Nr. 11, `SPEC-174`, `SPEC-175`, `SPEC-177`, `SPEC-178`
- [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md), `ARC-011`
- `LH-FA-17`, `LH-QA-05`, `LH-RB-01`
- `AGENTS.md` §§3 und 5, Vorberichte zu Zeitscheiben, Paging-Modi, Paging-Cursor, Paging und Paging-Bausteinen
- `v6.18.1` · `regelwerk/modul-10-review-harness.md`

## Gegenproben

Der unveränderte Review-Stand b5d55354 bestand alle elf Stufen von `make test-integration` (Exit 0, Stufe 8 grün). Die absichtlich beschädigte Kopie entfernt in `src/bootstrap/version.go` den Aufruf `urlparserv2.WithFremdoptionen()`. In dieser Kopie schlug `make test-integration` in Stufe 8 fehl (Exit 1). Beide V2-Dienste lieferten HTTP 200 für Fremdnamen, der Test erwartete 501 mit ODR-E6006. Dieser Fehler belegt die Wirkung der Gegenprobe W7.

Eigener Docker-Lauf der Mutationen aus §3, je Mutation ein Prozess ohne Race-Detektor. Alle 13 Parsermutationen wurden im benannten Test rot.

| Zusage | Eingriff | Roter Test |
|---|---|---|
| W1 | Fremdschalter aus, Zeit und Blättern einzeln invertiert | `TestFremdSchalter` |
| W2 | fromdate zulassen, Präfix kleinschreiben | `TestFremdNamen` |
| W3 | versionId ausnehmen, leeren Wert übergehen | `TestFremdNamen` |
| W4 | sap- und Alias einzeln abweisen | `TestFremdAusnahmen` |
| W5 | aktive Namen ohne Einhängung abweisen, Duplikatprüfung auslassen | `TestFremdSchalter`, `TestFremdRang` |
| W6 | Abbruch beim ersten Fremdnamen, Ort auf query/1 fixiert | `TestFremdRang` |
| W7 | Mock ohne Fremdschalter, Import mit Mock-Satz, Mock ohne Fremdschalter im Binary | `TestWahlSatz`, `TestWahlImport`, `TestE2EMock/V2_Fremdoptionen` |
| W8 | Mock ohne Fremdschalter bei GET und HEAD | `TestV2FremdAmPort` |

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/adapters/driven/odata/urlparserv2` | geprüft, ohne Befund |
| `src/bootstrap` | geprüft, ohne Befund |
| `tests/integration` | geprüft, ohne Befund |
| `tests/e2e` | geprüft, ohne Befund |
| `docs/user` | geprüft, ohne Befund |
| `docs/plan/planning` | geprüft, ohne Befund |
| `docs/plan/planning/done` | geprüft, ohne Befund |
| `docs/plan/planning/in-progress` | geprüft, ohne Befund |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 0 |
| LOW | 0 |
| INFO | 0 |

**Finding-Klassen dieses Laufs:** keine

## Verdikt

**Merge-blockierend:** nein

**Übergabe:** Verifier für `slice-v2-fremdoptionen`.
