# Review-Report: slice-v2-linklebenslauf — 2027-01-02

**Review-Art:** Code gegen Plan, Verträge und Konventionen

**Gegenstand:** `dcd6aba7..27bdd1cb`, Produktcode ab `92e1658f`

**Skill:** `.harness/skills/reviewer.md` @ `c37412742`

**Modell:** GPT-6 · **Datum:** 2027-01-02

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

- `slice-v2-linklebenslauf` §1, §3 und §6, W6 und W9, Abgrenzung zu `slice-v2-linkresolver`
- LH-FA-09, LH-FA-10, LH-FA-11, LH-FA-16, LH-FA-17 g, LH-FA-18, LH-QA-02, LH-QA-03 und LH-RB-01
- [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md), SPEC-103, SPEC-108, SPEC-109, SPEC-127 Nr. 19 h/i, SPEC-129 Nr. 4–20, SPEC-139 Nr. 11 c/f, SPEC-260 Nr. 21–26, SPEC-264 Nr. 5 und Architektursicht §2 und §4.5
- `AGENTS.md` §3, `harness/README.md`, `v6.18.1` · `regelwerk/modul-10-review-harness.md`, frühere Befunde zu `slice-v2-datenbasis-ohne-bedingung` und `slice-v2-paging-modi`

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | HIGH | Nach dem Lesen lässt sich der Workspace löschen und unter derselben Kennung aus einer anderen Baseline neu anlegen. Reset und Restore schreiben die alten Links samt Entities in diesen neuen Workspace und bestätigen Revision 1 trotz anderer Baseline und anderem Metadaten-Hash. | LH-FA-09, LH-FA-10, LH-QA-03, SPEC-129 Nr. 11 d und 19 a, SPEC-264 Nr. 5 | `src/hexagon/services/workspace/reset.go` · `s.Links.ReplaceAll(ctx, id, links)` und `src/hexagon/services/workspace/wiederherstellen.go` · `s.Links.ReplaceAll(ctx, workspaceID, links)` | ja, TestReviewWiederanlage/Reset und /Restore je 20 von 20 rot | Zustandsmodell verletzt |
| F-2 | HIGH | Löschen und Wiederanlage der Kennung im selben Service zwischen N6 und N10 lassen den Snapshot des gelöschten Workspace im Nachfolger entstehen. Restore übernimmt daraus den fremden Link trotz anderer Baseline und anderem Metadaten-Hash. | LH-FA-10, LH-QA-03, SPEC-260 Nr. 25 c/f, SPEC-127 Nr. 19 i | `src/hexagon/services/snapshot/dienst.go` · `d.k.Snapshots.CreateWorkspace(ctx, s)` | ja, TestReviewWiederanlage/Snapshot 20 von 20 rot | Zustandsmodell verletzt |
| F-3 | MEDIUM | M6 führt als fremden Hash einen kürzeren Text. Eine Prüfung, die bei gleicher Länge den Vergleich auslässt, akzeptiert einen Hash mit anderer letzter Hexziffer und öffnet bei Create und Reset die Transaktion. | SPEC-129 Nr. 6 e, AGENTS.md §3.15 | `src/hexagon/services/workspace/manifest_links_test.go` · `setze(m, "metadata_hash", v)` | ja, TestReviewLeser mit Hash | Fänger führt nur eine Form der Eingabe |
| F-4 | MEDIUM | M3 lässt die Annahme von `partial` mit nachgestelltem Leerzeichen unentdeckt. Alle drei Schreibwege akzeptieren mit dieser Mutation einen ungültigen Status. | SPEC-129 Nr. 6 f und 20 f, AGENTS.md §3.15 | `src/hexagon/services/workspace/manifest_links_test.go` · `werte := []any{fehlt, nil, true, 123, "", obj{}}` | ja, TestReviewLeser mit Status | Fänger führt nur eine Form der Eingabe |
| F-5 | MEDIUM | M7 sucht den Kanarienwert im Fehler, die Navigation trägt ihn beim fehlenden Ziel nie. Die Mutation gibt in dieser Ursache die Navigation bei allen drei Operationen aus und bleibt grün. | SPEC-129 Nr. 6 f und 20 f, AGENTS.md §3.11 und §3.15 | `src/hexagon/services/workspace/manifest_links_test.go` · `if name != "navigation"` | ja, TestReviewLeser mit Schutz | Fixture verdeckt Prüfgrund |
| F-6 | MEDIUM | Die neue Endpunktkarte unterscheidet ein gelöschtes Paar von einem fehlenden. Wird die Präsenzprüfung auf den booleschen Wert reduziert, akzeptiert Restore hinter einem Tombstone eine zweite Entity desselben Paars und eröffnet die Transaktion. | SPEC-129 Nr. 20 d/e, AGENTS.md §3.15 | `src/hexagon/services/workspace/manifest_snapshot.go` · `if _, vorhanden := lebend[k]` | ja, TestReviewLeser/Tombstone | Fänger führt nur eine Form der Eingabe |
| F-7 | MEDIUM | M7 kombiniert je Indexpaar eine fehlende Quelle mit einem späteren Formfehler. Meldet der Leser doppelte Tripel erst nach dem Durchlauf, verdrängt ein null an Index 2 den früheren Verstoß an Index 1 in allen drei Schreibwegen. | SPEC-129 Nr. 6 f und 20 f, AGENTS.md §3.16 | `src/hexagon/services/workspace/manifest_links_test.go` · `liste[paar[0]].(obj)["source_typed_key"] = kanarienWert` | ja, TestReviewRang | Paar von Ursachen ohne Fänger |
| F-8 | MEDIUM | S5 führt in jedem Durchlauf dieselben Zielschlüssel an allen vier Tripeln. Übernimmt der Schreiber bei mehreren Zielen jeweils die Zielmenge des ersten Tripels, bleibt der Test grün und der Snapshot weist der zweiten Navigation ein falsches Ziel zu. | SPEC-129 Nr. 20, AGENTS.md §3.15 | `src/hexagon/services/snapshot/links_test.go` · `Zielschluessel: slices.Clone(ziele)` | ja, TestReviewZielmengen | Fixture verdeckt Prüfgrund |

## Gegenproben

Alle Proben liefen in isolierten Kopien im netzlosen Docker-Image `odata-recorder:race` mit vier CPUs und 4 GiB unter der Rechnersperre. Der Reviewer hat Wirkungen ohne Detektor geprüft. Das vorgelegte Protokoll von `make gates` zeigt die grünen Pakete Workspace, Snapshot und Ablage.

**F-1 und F-2.** Der SQLite-Lauf verwendete den Produktcode von `27bdd1cb` ohne Mutation und zwei Baselines desselben Service mit verschiedenen Hashes. Die erste enthielt ein teilweises Tripel, die zweite keines. Vor dem Eintritt in die Schreibtransaktion bzw. nach Commit des Blobs löste ein übergebener Port synchron Delete und Create derselben ID aus. Nach Create war die Menge leer. Beim Snapshot folgte nach der erfolgreichen Veröffentlichung ein Restore. Das abschließende `ListMitLinks` zeigte in allen drei Fällen den alten Link. Ein Prozess mit `-count=20` meldete alle 60 Teilfälle rot. Zwei Vorläufe mit einer Kollision der Importkennwerte zählen nicht.

**F-3 bis F-8.** Je Mutation blieben die betroffenen Bestandsfänger grün. Die privaten Tests waren am Original grün und mit der jeweiligen Abweichung rot. F-3 bis F-6 und F-8 liefen zusätzlich zusammen mit den vollständigen Paketen Workspace, Snapshot und Bootstrap/Ablage grün. Die privaten Fälle fanden die Abweichungen im gemeinsamen Lauf. F-7 lief separat gegen das vollständige Workspace-Paket. Die Probe zu F-8 verwendete zwei teils überlappende Mengen aus je zwei Schlüsseln.

**Weitere Mutationen.** Je ein Aufruf mit `-count=1` erkannte bei M1 ein leeres Array, bei M2 einen ersetzten leeren Navigationsnamen, bei M4 ein übergangenes doppeltes Tripel und bei M5 die fehlende Zielprüfung. W1, W2 und W4 erkannten je Schreibweg die geleerte Menge, den fremden Kontext und den verschluckten Fehler. S1, S2 und S4 erkannten die fehlende Pflichtprüfung, den fremden Kontext und einen konstanten Status. B1 erkannte den zweiten Datenbankgriff in allen vier Modi, B2 die leere Linkmenge je Schreibweg. W3 erkannte jede der neun Transaktionstrennungen in einem eigenen Prozess je 20 von 20 Mal, Hostlast der Reihe 11,61 und 11,08. S3 erkannte die zweite Lesung in einem Prozess 20 von 20 Mal. Die Zählungen der synchronen Proben beschreiben allein diese Läufe.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/hexagon/services/workspace` | S9a, Aufrufreihenfolge, Kontext und Rollback innerhalb der Transaktion geprüft, ohne Befund |
| `src/hexagon/services/snapshot` | N3, gemeinsame Sicht, Fehlerabbildung und Bytefolge ohne Links geprüft, ohne Befund |
| `src/bootstrap` | Wahl der Ablage je Modus geprüft, ohne Befund |
| `src/bootstrap/ablage` | Regulärer SQLite-Rundlauf von Anlage bis Löschen geprüft, ohne Befund |
| `src/bootstrap/abnahme` und `src/bootstrap/bootstraptest` | Umstellung der Konstruktoren geprüft, ohne Befund |
| `spec` und `docs/user` | Manifestform, Altbestand, Cursorwirkung und Beschreibung der gerichteten Links geprüft, ohne Befund |
| `docs/plan/planning` | Schnitt zum Resolver und Übernahmen in den Folgeplänen geprüft, ohne Befund |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 2 |
| MEDIUM | 6 |
| LOW | 0 |
| INFO | 0 |

**Finding-Klassen dieses Laufs:** Zustandsmodell verletzt · Fänger führt nur eine Form der Eingabe · Fixture verdeckt Prüfgrund · Paar von Ursachen ohne Fänger

## Verdikt

**Merge-blockierend:** ja, F-1 bis F-8.

**Übergabe:** Der Implementer erhält die Befunde. Die Fenster um das Löschen mit Wiederanlage betreffen auch den Vertrag und das Raster in §6. Die Klassen gehen in die Slice-Closure §7. Die Verifikation bleibt der eigenen Rolle vorbehalten.
