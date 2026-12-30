# Review-Report: slice-expand-schreiber — 2026-12-30

**Review-Art:** Code

**Gegenstand:** `slice-expand-schreiber` · `f419a07f..bc52d996`

**Skill:** `.harness/skills/reviewer.md` @ `bc52d996` ·
**Modell:** Codex · **Datum:** 2026-12-30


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

- `slice-expand-schreiber` §1, §3 und §6, `LH-FA-16.a`, `LH-RB-01`, [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)
- `SPEC-266` Nr. 1 bis 6, `SPEC-177` Nr. 6 i, `AGENTS.md` §3, Historie der V4-Schreiber und Befunde aus `slice-expand-bausteine`
- `slice-expand-ausfuehrung` C12/C19 nimmt die Belegung nach der Ausführung an. `slice-v2-expand-bausteine` übernimmt B8. `slice-v2-expand` trägt die Kopierpflicht bei verbundener Ausführung.

**Unabhängige Gegenproben.** Drei private Kopien unter Rechnersperre im Race-Image mit vier CPUs und 4 GiB, jeweils ohne Detektor mit `-count=1`. Die Kontrollläufe waren grün. Jede folgende Mutation war im eigenen Testprozess 1/1 kausal rot.

| Zusage | Eingriff | Fänger |
|---|---|---|
| B1 | 0 für fehlenden Partner | TestSchreiberErweiterung |
| B2/B3 | leere Form ans Kind | TestSchreiberErweiterungReihenfolge |
| B4 | Anzahl nur bei unbelegter erster Entity | TestSchreiberErweiterungKontext |
| B5 | zwei Einzelpartner zulassen | TestSchreiberErweiterungUngueltig |
| B6 | leere belegte Liste abweisen | TestSchreiberErweiterung |
| B7 | übersprungenen Namen verlängern | TestSchreiberErweiterungRundlauf |
| B8 | erst ab zwei Erweiterungen ablehnen | TestSchreiberV2Erweiterung |
| B9 | erstes und letztes Listenelement tauschen | TestSchreiberErweiterungUnveraendert |
| B-Paging | erst ab zwei Erweiterungen ablehnen | TestPagingStrukturelleErweiterungen |

Die Leerliste durch die leere Schleife laufen zu lassen blieb 0/1 rot und erzeugt dieselben Bytes. Der allgemeine Wegfall der Zahl blieb beim relativen Vergleich B4 0/1 rot, im ganzen Paket fing ihn `TestAushandlung` 1/1.

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/adapters/driven/odata/jsoncodec` | geprüft, ohne Befund. Die Typnavigation legt die Reihenfolge fest. Die Prüfung verwirft weitere Ebenen vor dem Abstieg. Die Zielsicht schreibt Kinder mit ihrem Set und der Zahlform des Aufrufs. |
| `src/adapters/driven/odata/jsoncodecv2` | geprüft, ohne Befund. Die gemeinsame Entity-Prüfung weist belegte Erweiterungen ab. |
| `src/hexagon/model` | geprüft, ohne Befund. Der Modellwert bleibt aus dem strukturellen JSON ausgeschlossen. Die Prüfung der ganzen Folge liegt vor der Verdrängung, die Kopie löst auch leere Listen mit Restkapazität. |
| `docs/plan/planning/in-progress` | geprüft, ohne Befund. Empfänger und Signaturen stimmen mit §1 überein. |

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

**Übergabe:** An den Verifier zur unabhängigen Prüfung der DoD.
