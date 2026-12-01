# Review-Report: slice-v2-funktionsimport — 2026-12-01

**Review-Art:** Code — Diff gegen Plan, Spezifikation, Entscheidungen und Hard Rules; nicht gegen die DoD.

**Gegenstand:** `cf0b5859..dcd88e14` (Slice-Commits `b89d2c1f`, `dcd88e14`).

**Skill:** `.harness/skills/reviewer.md` im Stand von `dcd88e14` ·
**Modell:** claude-sonnet-5-5 · **Datum:** 2026-12-01

**Eingangs-Kontext:**

- Plan `slice-v2-funktionsimport` (§1, §3, §4, §6)
- `spec/lastenheft.md`: `LH-FA-17`, `LH-RB-01`
- `spec/spezifikation.md`: `LH-RB-01.a`, `SPEC-125`, `SPEC-170`, `SPEC-171` Nr. 9, `SPEC-174`, `SPEC-196` Nr. 2
- [ADR-0011](../plan/adr/0011-versionierter-adapter-fuer-odata-v2.md)
- `AGENTS.md` (Hard Rules), `docs/user/benutzerhandbuch.md`

**Eigene Läufe** (Wegwerfcontainer aus der Stufe `deps` mit eigenem Tag, ohne Netz, 4 GiB, 4 CPU, Wegwerfkopien aus `git archive` beider Stände, unter der gemeinsamen Sperre; auf dem Host lief keine Toolchain; die Stufe `deps` ist wie bei `make` gebaut, mit zugelassenem Netz für die Module):

- Probe am gebauten Binary, Stand vorher und nachher, je Version `2.0` und `4.0`, gegen einen eigenen Upstream mit eigenem Dokument (Funktionsimporte `Top`, `Poster`, `upsert` und einer mit dem Namen des Sets): Aufzeichnen, Beenden, Import, Workspace, Mock mit `STRICT_COVERAGE=true`; 37 Pfade je `GET` und `HEAD`, dazu sechs weitere Methoden an vier Namen, ohne und mit fremdem Workspace.
- `2.0` nachher: `Top`, `Top(1)`, `Top/$count`, `Top?n=1`, `Top?n=1&$top=1`, `Top(n=1)`, `%54op`, `Poster`, `upsert` sind `501` `ODR-E6001` (vorher `404` `ODR-E6008`); `Top()` ist `501` `ODR-E6006`, `top` und `Unknown` bleiben `404`; das Set `Products` antwortet trotz gleichnamigem Funktionsimport; andere Methoden sind `ODR-E6006`; `HEAD` hat den Status von `GET`; Import-Bericht und `metadata_hash` sind vorher und nachher gleich bis auf die Kennungen.
- `4.0`: Die Ausgaben vorher und nachher unterscheiden sich allein in den Kennungen von Session und Austausch der Import-Antwort; kein Status und kein Body ändert sich.
- Eigene Mutationen (je ein Lauf, `-count=1`, ohne Netz; Basis grün für `csdl`, `csdlv2`, `services/mock`, `tests/integration`):

| Mutation (eigene) | Ergebnis |
|---|---|
| M1: im Mock genügt, dass der Name auf einen Funktionsimport endet | rot, `TestFunktionsimportAndererName` |
| M2: der Leser V2 gibt bei einem Fehler des Auflösens den Bericht mit `Funktionsimporte` zurück | grün in `csdlv2`, `services/mock`, `tests/integration` |
| M3: `merke` erklärt einen `ComplexType` an jeder Stelle, nicht allein unter `Schema` | grün in `csdlv2` |
| M4: `merke` führt auch `FunctionImport` unter `EntitySet` | rot, `csdlv2` |
| M5: der Leser verdichtet benachbarte gleiche Namen | rot, `TestFunktionsimportWirkungslos` |

Nicht gefahren: `make gates`, `make test-race`, `make handbuch-check`, `make katalog-check`. Die Mutations-Tabelle des Implementers ist nicht nachgefahren.

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Die Zusage „bei jedem Fehler sind Modell und Bericht Nullwerte“ gilt auch für das neue Feld und hat dafür keinen Fänger: die Vertragshilfe prüft am Bericht allein `Funde`, und keine Zeile Z1 bis Z9 nennt den Fall. M2 bleibt grün; ein abgelehntes Dokument könnte so einen Teilbericht liefern, ohne dass ein Test rot wird (heute wertet weder Mock noch Import den Bericht eines Fehlers aus). | `AGENTS.md` §3.15; `SPEC-171` Nr. 9 | `src/hexagon/ports/outbound/outboundtest/metadata_codec_vertrag.go` · `func nullwerte(`; `spec/spezifikation.md` · „bei jedem Fehler sind Modell und Bericht Nullwerte. **Funktionsimporte:**“ | ja — `make test` mit M2 (bleibt grün) | Zusage ohne Fänger |
| F-2 | LOW | Das Handbuch sagt für den Namen eines Funktionsimports „auch in der Form `/<Name>(…)`“ zu `501` `ODR-E6001`. Am Binary gilt das für eine lesbare Schlüsselform; `/Top(abc)` ist `400` `ODR-E6005` und `/Top(1.5f)` `501` `ODR-E6006`. | `SPEC-174` Nr. 7 („Einzel-Lookup“), `LH-QA-05` | `docs/user/benutzerhandbuch.md` · „auch in der Form `/<Name>(…)` oder `/<Name>/$count`“ | nein | Handbuch sagt mehr zu als das Verhalten |
| F-3 | INFO | Die Änderung „Nr. 7 und 8“ in `LH-RB-01.a` ist inhaltlich richtig und nötig: ohne sie wiese der Satz dem Funktionsimport `ODR-E6006` zu, `SPEC-174` Nr. 7 und `SPEC-022` nennen `ODR-E6001` (am Binary bestätigt), eine neue Entscheidung enthält sie nicht. Die Sätze in `SPEC-174` *Begriff* und `SPEC-170` Nr. 3, die für `ODR-E6001` allein auf Nr. 8 zeigen, bleiben wahr, nennen Nr. 7 aber nicht. Die offene Zeile *Code-Klammer* in §6 des Plans (Adresse Architect, Reviewer) ist für den Reviewer damit beantwortet. | `AGENTS.md` §3.9 | `spec/spezifikation.md` · „was erst gegen das Modell entscheidbar ist, trägt `ODR-E6001` (`SPEC-174` Nr. 8)“ | nein | Verweis nennt nicht alle Fälle |
| F-4 | INFO | Die Bedingung „allein unter `Schema`“ für den Namen eines `ComplexType`, die dieser Diff nach `merke` verschiebt, hat keinen Fänger (M3). Der Diff führt die Bedingung nicht ein und ändert keinen Test zu ihr; am Stand vorher ist nicht gemessen. | `AGENTS.md` §3.15 | `src/adapters/driven/odata/csdlv2/elemente.go` · `case p.art == kSchema && se.Name.Local == "ComplexType":` | ja — `make test` mit M3 (bleibt grün) | Verschobene Bedingung ohne Fänger |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/hexagon/model/` | geprüft, ohne Befund: ein Feld am Bericht; Port-Signaturen und Domain-Modell nach `SPEC-002` unverändert. Zur offenen Zeile *Weg der Namen* in §6: kein Widerspruch zu [ADR-0011](../plan/adr/0011-versionierter-adapter-fuer-odata-v2.md) |
| `src/hexagon/services/mock/` | geprüft, ohne Befund: keine Verzweigung nach der Version, bytegleicher Vergleich, das Set geht vor, der Schreibpfad verwirft den Bericht, kein Wert der Anfrage in Fehlertext oder Span |
| `src/adapters/driven/odata/csdlv2/` | F-1, F-4; sonst ohne Befund: Fund `konstrukt` und Modell bleiben, keine neue Ablehnung eines Dokuments |
| `src/adapters/driven/odata/csdl/` | geprüft, ohne Befund: kein Produktcode geändert, das Feld bleibt leer (auch am Binary) |
| `tests/integration/` | geprüft, ohne Befund: der Fall am Binary prüft Status, Code, `HEAD` und Zustand; der umbenannte Name in `TestV2UnbekanntesSet` ist weder Set noch Funktionsimport |
| `spec/` | geprüft: *Stand*-Sätze und Ausnahme vom `501` sind entfernt, die Zeile der Änderungs-Tabelle passt zum Diff; F-3 |
| `docs/user/` | F-2; sonst ohne Befund: kein zweiter Satz führt den Funktionsimport noch als `ODR-E6008`, keine Kennung der Planung |
| `docs/plan/planning/` | geprüft, ohne Befund: Mutations-Tabelle, Messung und offene Zeile stehen im Plan |
| Commit-Messages | geprüft, ohne Befund: `LH-FA-17` genannt; keine `//nolint`-Direktive im Diff |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 1 |
| LOW | 1 |
| INFO | 2 |

**Finding-Klassen dieses Laufs:** Zusage ohne Fänger · Handbuch sagt mehr zu als das Verhalten · Verweis nennt nicht alle Fälle · Verschobene Bedingung ohne Fänger

## Verdikt

**Merge-blockierend:** ja, allein F-1 (MEDIUM, Fänger; kein Befund am Verhalten des Produktcodes).

**Übergabe:** F-1 und F-2 an den Implementer; F-3 und F-4 verlangen keine Aktion. Die Finding-Klassen gehen in die Closure-Notiz des Slice. Der Report ersetzt keine Verifikation.
