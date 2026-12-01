# Review-Report: slice-v2-rundlauf — 2026-12-01

**Review-Art:** Code — Diff gegen Plan, Spezifikation, Entscheidungen und Hard Rules; nicht gegen die DoD.

**Gegenstand:** `ae746521..5d28d720` ohne die Merges von `main`; Slice-Commits `800b2c83`, `da441d2f`, `a11ec9fa`.

**Skill:** `.harness/skills/reviewer.md` @ `c3741274` ·
**Modell:** claude-sonnet-5-5 · **Datum:** 2026-12-01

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

**Eingangs-Kontext:**

- Plan `slice-v2-rundlauf` (§1, §3, §6), Welle `welle-odata-v2`, Plan `slice-v2-adresse-schluessel`
- `spec/lastenheft.md`: `LH-FA-17`, `LH-FA-12`, `LH-RB-01`
- `spec/spezifikation.md`: `SPEC-170` bis `SPEC-177`, `SPEC-196`, `LH-RB-01.a`
- [ADR-0011](../plan/adr/0011-versionierter-adapter-fuer-odata-v2.md), [ADR-0001](../plan/adr/0001-implementierungssprache-go.md)
- `AGENTS.md` (Hard Rules)

**Eigene Läufe** (Container aus `odata-recorder:race`, ohne Netz, 4 GiB, 4 CPU, Wegwerfkopie aus `git archive 5d28d720`, unter der gemeinsamen Sperre; Skripte im Scratchpad, auf dem Host lief keine Toolchain):

- Probe am gebauten Binary gegen einen eigenen Upstream mit eigenem Dokument (andere Namen und Property-Folge, Navigation, Funktionsimport, zusammengesetzter Schlüssel, `Edm.Binary`): Aufzeichnen, Beenden, Import, Replay, Mock mit `STRICT_COVERAGE` `true` und `false`, `hybrid` mit `SERVICES_FILE`, Import eines V4-Dokuments unter `2.0`.
- Eigene Mutationen, je Ausgang in den Tabellen unten.

| Mutation (eigene) | `TestV2…` in `tests/integration` | `TestV2…` in `src/bootstrap` | Tests von `urlparserv2` |
|---|---|---|---|
| ohne | grün | grün | grün |
| M1: Leser von `$filter` V2 weist `datetime'…'` ab | grün | grün | rot (4 Tests) |
| M2: Leser von `$filter` V2 weist `guid'…'` ab | rot, allein `TestV2WeitereFolgen` | grün | rot (3 Tests) |
| M3: Leser von `$filter` V2 weist Suffix `L` und `M` ab | grün | grün | rot (4 Tests) |

| Mutation zu B18 (je 20 Prozesse, `-test.count=1`, Messender: Reviewer) | ohne Detektor | mit Detektor |
|---|---|---|
| ohne | 0 von 20 rot | 0 von 20 rot |
| M4: ein Puffer des Pakets für die Collection im Mock-Kern | 20 von 20 rot (Wirkung 20) | 20 von 20 rot (Datenrennen 20) |
| M5: ein Puffer des Pakets für die Collection im Schreiber von V2 | 0 von 20 rot | 17 von 20 rot (Datenrennen 17, Wirkung 0) |

Die Last des Hosts ist zu den Raten nicht gemessen; eine zweite Linie fuhr zwischen den eigenen Läufen Container unter derselben Sperre.

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Kein Test des Rundlaufs filtert mit einem Literal der V2-Form: die zehn Filterformen von B06 nutzen Zeichenkette ohne Präfix und ganze Zahl ohne Suffix. Weist der Leser von `$filter` `datetime'…'` oder die Suffixe `L` und `M` ab, bleiben alle `TestV2…` grün (M1, M3), obwohl Sendung 1 in §1 des Plans den Fänger für die Kopie der Grammatik und den Test über beide Seiten (Leser plus Interpreter) bei B06 und B14 führt und das Kapitel Literale in `$filter` als unterstützt nennt; am Binary verhält es sich heute richtig (Probe). | `AGENTS.md` §3.15, §3.13; Reviewer-Skill „Fänger führt nur eine Form der Eingabe“; `LH-FA-17` | `tests/integration/v2_rundlauf_test.go` · `filter := map[string]struct{ ausdruck, ids string }{`; Plan §1 · „gefangen von B06 und B14 gegen Literale in der Form von `SPEC-173` Nr. 3“ | ja — `make test` mit M1 oder M3 | Fänger führt nur eine Form der Eingabe |
| F-2 | MEDIUM | Die Berichtigung bindet den Begriff an einen Code („Der Kompatibilitätsfehler `ODR-E6006`“) und gibt Fällen wie einer Property vom Typ `Edm.Double` `ODR-E6001`; `LH-FA-17` Negative verlangt für eine nicht unterstützte V2-Eigenschaft einen „expliziten Kompatibilitätsfehler“, die Begründung in Nr. 8 zitiert ihn als „den expliziten Fehler“, und das Abschlusskriterium in `welle-odata-v2` §3 führt weiter den Kompatibilitätsfehler. Wer die Welle gegen dieses Kriterium mit einer solchen Property prüft, erhält einen Code, der nach der Spezifikation nicht der Kompatibilitätsfehler ist. Nicht HIGH, weil das Lastenheft an den Begriff keinen Code bindet und das Verhalten ein expliziter Fehler ist. Adresse: Architect. | `LH-FA-17` (Negative); Source Precedence; Reviewer-Skill „unklare Fehlerbehandlung am Rand des Spec-Bereichs“ | `spec/spezifikation.md` · „Der Kompatibilitätsfehler `ODR-E6006` ist der Fehler dessen“; `docs/plan/planning/welle-odata-v2.md` · „ergibt einen expliziten Kompatibilitätsfehler (Träger“ | nein | Begriff des höheren Stratums im niedrigeren verengt |
| F-3 | LOW | Zwei Aussagen sind mit diesem Slice überholt und stehen noch: die Spezifikation nennt den Test über beide Pakete zur Gleichheit des Schlüsselliterals als fehlend (B14 ist er), und §6 des Plans sagt zur Adresse in `__metadata.uri` „kein Fänger im Repo“ (`TestV2AdresseOhnePraefix` ist er). | `AGENTS.md` §3.9 | `spec/spezifikation.md` · „ein Test über beide Pakete fehlt“; Plan §6 · „an der Scratch-Kopie gemessen, kein Fänger im Repo“ | nein | Berichtigung erreicht nicht jede Stelle |
| F-4 | LOW | Der Kommentar von `TestV2UnbekanntesSet` sagt, so sehe der Mock auch einen Funktionsimport; der Test führt keinen Funktionsimport. Plan §3 und §6 nennen die Lücke als Negativ, deshalb LOW; als Grund steht allein, dass die eigene Fixture keinen führt. Die Probe mit einem `FunctionImport` im Dokument ergab `404` mit `ODR-E6008`. | `AGENTS.md` §3.11, §3.15 | `tests/integration/v2_rundlauf_test.go` · „(so sieht der Mock auch einen Funktionsimport)“ | nein | Kommentar nennt mehr als der Test |
| F-5 | INFO | Alle gleichzeitigen Anfragen derselben Version und Art in B18 liefern dieselben Bytes; ein Zustand, den allein der Schreiber von V2 zwischen ihnen teilt, hat dort keine sichtbare Wirkung und wird nur vom Detektor gemeldet (M5: 17 von 20 Prozessen). Die Zusage von B18 über die zwei Dienste fängt die Wirkung in jedem Lauf (M4). Ob `TestGleichzeitig` in `jsoncodecv2` M5 fängt, ist nicht geprüft. | `AGENTS.md` §3.10 | `tests/integration/v2_mehrere_test.go` · `func TestV2Gleichzeitig` | ja — `make test-race` | Wirkungs-Fänger blind bei gleichen Antworten |
| F-6 | INFO | Das Kapitel sagt, `STRICT_COVERAGE` gelte für V2 wie bei V4; ein V2-Test läuft allein mit dem Wert ohne Angabe (`KString`, `ODR-E6003`). Die Probe mit `false` ergab `200` aus den bekannten Entities mit `X-Recorder-Coverage: partial`; das Verhalten hängt nicht an der Version. | `AGENTS.md` §3.16 (Modus) | `docs/user/benutzerhandbuch.md` · „gelten die Abdeckung und `STRICT_COVERAGE`“ | ja — `make test` | Modus der Option nicht an der Version geführt |

## Handbuchsätze am gebauten Binary

Ohne Abweichung beobachtet: Start `hybrid` mit einem V2-Eintrag in `SERVICES_FILE` (`ODR-E2001`, Ausgang 1); Import eines V4-Dokuments unter `2.0` (`ODR-E6004`, kein Import-Eintrag); Atom erreicht den Client, Session `incomplete`, Replay `422` `ODR-E5008`; Form von Collection, Entity, Anzahl, leerem Ergebnis und `$metadata`; Property-Folge des Dokuments auch mit `$select`; `Edm.Binary` fehlt in der Antwort; die Literalformen `datetime'…'`, `guid'…'`, `L`, `l`, `M`, `m` in `$filter`; die Tabelle zum Umfang an Stichproben je Zeile (auch `FOO`, `TRACE`, `POST` auf ein unbekanntes Set: `ODR-E6006`); die Liste mit `ODR-E6001` einschließlich des Namens einer Navigation in `$filter`, `$orderby` und `$select`; Funktionsimport und unbekannter Name `ODR-E6008`; `__metadata.uri` eines zusammengesetzten Schlüssels mit `Edm.Guid` steht ohne Präfix. Der `GET` auf eine solche zusammengesetzte Adresse ist nicht geprüft. Die Meldung mit `ODR-E2401` ist nicht in der Probe gelesen; dafür steht `TestV2AtomProtokoll`.

Nicht aus der Probe belegt: `ETag` und die Kopfzeile `DataServiceVersion` (das Probeskript las beide Namen in anderer Schreibweise); dafür stehen `TestV2Antwortarten` und `TestV2NebenV4`.

## Berichtigungen des Architect

- `ODR-E6001` für gegen das Modell Entschiedenes: Verhalten und Aufzählung (`SPEC-174` Nr. 8) stimmen am Binary; ein weiterer Fall dieser Art fiel in Probe und Lektüre von `filter_typ.go` und `abfrage_ordnung.go` nicht auf (`Open`-Typen setzt der Leser von V2 nach Lektüre nicht). Offen ist allein der Begriff (F-2).
- `__metadata.uri` ohne Präfix, nicht geliefert: `SPEC-172` Nr. 6 h trägt den *Stand*, das Handbuch nennt das gelieferte Verhalten, §1 des Plans schließt die Umsetzung aus, `slice-v2-adresse-schluessel` nimmt sie an und nennt die Umkehr des Fängers. Ohne Befund.

## Orakel

Referenzdienst und Erwartungen sind Konstanten; keine der vier Testdateien importiert `csdlv2`, `jsoncodecv2` oder `urlparserv2` (gelesen). Ohne Befund.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `tests/integration/` | F-1, F-4, F-5; sonst geprüft, ohne Befund |
| `src/bootstrap/` (allein `v2_ursache_test.go`) | geprüft, ohne Befund; kein Produktcode im Diff |
| `docs/user/` | F-6; sonst geprüft, ohne Befund; das Beispiel zu `hybrid` entspricht der Probe, `make handbuch-check` in diesem Lauf nicht gefahren |
| `spec/` | F-2, F-3; sonst geprüft, ohne Befund |
| `docs/plan/planning/` (Plan, Welle, Fix-Slice) | F-2, F-3; sonst geprüft, ohne Befund |
| `harness/` | im Diff nicht geändert; die Zeile *Stand* von `SPEC-200` ist als offen in §6 des Plans geführt, kein Finding |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 2 |
| LOW | 2 |
| INFO | 2 |

**Finding-Klassen dieses Laufs:** Fänger führt nur eine Form der Eingabe · Begriff des höheren Stratums im niedrigeren verengt · Berichtigung erreicht nicht jede Stelle · Kommentar nennt mehr als der Test · Wirkungs-Fänger blind bei gleichen Antworten · Modus der Option nicht an der Version geführt

## Verdikt

**Merge-blockierend:** ja — F-1 (Implementer) und F-2 (Architect). Kein Produktfehler über den bekannten zu `__metadata.uri` hinaus beobachtet.

**Übergabe:** F-1, F-3 (Plan) und F-4 an den Implementer; F-2 und F-3 (Spezifikation) an den Architect. Die Finding-Klassen gehen in §7 des Slice. Der Report ersetzt keine Verifikation.
