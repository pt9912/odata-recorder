# Review-Report: slice-v2-sap-annotationen — 2026-12-31

**Review-Art:** Code gegen Plan und Spezifikation

**Gegenstand:** `0e86d9fc..f4527b19`

**Skill:** `.harness/skills/reviewer.md` @ f4527b19
**Modell:** GPT-6 · **Datum:** 2026-12-31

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

- `slice-v2-sap-annotationen` §3 A1 bis A14 und §6
- [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)
- LH-FA-17 c, LH-FA-06, LH-QA-05
- `AGENTS.md` §3

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Die Projektion übernimmt den Verweis von Kind auf Adresse, lässt aber bei Adresse mit BaseType A.Ort die benötigte Deklaration Ort weg. Der Client erhält einen Basistypverweis ohne Ziel. | LH-FA-17 c, SPEC-171 Nr. 11 b, A8 | `src/adapters/driven/odata/csdlv2/sap.go` · `case a.art == kEntityType && e.Name.Local == "EntityType":` | ja, TestSAPReferenzen mit Basistyp der Adresse | Referenzabschluss bei komplexem Typ unvollständig |

## Prüf- und Mutationsbeleg

SPEC-171 Nr. 4 und 5 führt ComplexType als gemeldetes Konstrukt und als deklarierten Property-Typ. Nr. 11 b verlangt jeden Basistyp und den Abschluss über alle benötigten Typdeklarationen. Der Projektor liest die Property eines komplexen Typs. Die Kante vom komplexen Typ zum Basistyp fehlt. Geprüfte Verweisstellen sind BaseType, Type an Property und End, Relationship, EntityType, Association und EntitySet.

Isolierte Gegenprobe im gepinnten Testimage ohne Netz unter Rechnersperre mit vier CPUs und 4 GiB. `TestSAPReferenzen` im Original 1/1 grün. In der Containerkopie entfällt die Property Ort der Adresse, Adresse trägt dafür BaseType A.Ort. Bei Auswahl Kind fehlt die Deklaration Ort, der Vergleich in Zeile 79 wird 1/1 rot. Der Lauf endet am blockierenden Befund. Die übrigen Mutationen des Implementers wurden in diesem Lauf nicht wiederholt.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| docs/user und docs/plan | geprüft, ohne weiteren Befund |
| jsoncodecv2 und urlparserv2 | geprüft, ohne Befund |
| src/bootstrap | geprüft, ohne Befund |
| src/hexagon/model und ports/outbound | geprüft, ohne Befund |
| src/hexagon/services/mock | geprüft, ohne Befund |
| tests/e2e und tests/integration | geprüft, ohne Befund |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 1 |
| LOW | 0 |
| INFO | 0 |

**Finding-Klassen dieses Laufs:** Referenzabschluss bei komplexem Typ unvollständig

## Verdikt

**Merge-blockierend:** ja, F-1 geht an den Implementer.

**Übergabe:** Findings gehen an den Implementer (Rückkante
Review → Plan bei Plan-Defekt); die **Finding-Klassen** gehen zusätzlich
in die Slice-Closure §7 und von dort in den Zähler. Dieser Report selbst
ist ein **Lauf-Beleg** (Audit: dieser Diff, dieser Skill, dieses Modell,
dieses Verdikt) — er wird über Läufe hinweg nicht wieder gelesen, und
muss es nicht. Der Report ersetzt keine
Verifikation — DoD-/Spec-Konformität prüft der Verifier separat
(Modul 11; anderes Prüf-Artefakt, anderer Eingabe-Kontext).
