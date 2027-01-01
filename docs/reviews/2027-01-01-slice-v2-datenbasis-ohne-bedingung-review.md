# Review-Report: slice-v2-datenbasis-ohne-bedingung — 2027-01-01

**Review-Art:** Code gegen Plan und Konventionen

**Gegenstand:** `51941a4f...f474a47d`

**Skill:** `.harness/skills/reviewer.md` @ f474a47d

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

**Eingangs-Kontext**

- `slice-v2-datenbasis-ohne-bedingung` §3 und §6, LH-FA-17 und LH-FA-09
- [ADR-0014](../plan/adr/README.md), SPEC-108 Nr. 9, SPEC-103, SPEC-004, SPEC-104 und SPEC-102
- `AGENTS.md` §3 und die Reviews zu `slice-v2-schreib-replay` und `slice-expand-validator`

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | L8 bleibt grün, wenn die Prüfung der UTF-8-Bytes des Ziel-JSON entfällt. Der Decoder ersetzt das ungültige Byte durch U+FFFD und die Endpunktprüfung verwirft den fremden Schlüssel, bei lebendem Ersatzschlüssel wäre das falsche Ziel sichtbar. | AGENTS.md §3.15, SPEC-108 Nr. 9 b | `src/adapters/driven/sqlite/links_test.go` · `werte = append(werte, "null"` | ja, TestLinkBeschaedigt mit Mutation unten | Fixture verdeckt Prüfgrund |
| F-2 | MEDIUM | L5 bleibt grün, wenn Setze bei mehreren Zielen Erfolg ohne Schreiben meldet. Der folgende leere Ersatz löscht den Bestand vor der Kontrolle, sodass eine Mehrfachzuweisung wirkungslos bleiben kann. | AGENTS.md §3.15, SPEC-108 Nr. 9 c | `src/hexagon/ports/outbound/outboundtest/link_vertrag.go` · `ok(t, v.Links.Setze(ctx, "w", x))` | ja, TestLinkVertrag mit Mutation unten | Fänger schmaler als Zusage |

## Gegenproben

Im isolierten Race-Image mit Rechner-Sperre und Limits lief je Mutation die SQLite-Auswahl `^TestLink` einmal mit `-count=1`. F-1 setzte vor `!utf8.ValidString(daten)` die Bedingung `false &&`. F-2 gab im Complete-Zweig von `aendere` bei mehr als einem Ziel sofort nil zurück. Beide Läufe waren grün. Die ausgeschaltete Ziel-Set-Prüfung machte `TestLinkVertrag/Rang` und `TestLinkVertragInTransaktion/Rang` rot. Das Protokoll des Implementers zeigt für L3 den Mischstand in 20 von 20 Wiederholungen eines Prozesses.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| src/hexagon/model | Form und Identität geprüft, ohne Befund |
| src/adapters/driven/sqlite | Migration und Transaktionsbindung geprüft, ohne Befund |
| harness/mk und tools/harness | Versionsfolge geprüft, ohne Befund |
| tools/schema und tools/gegenproben | Schemaabgleich und Fälle geprüft, ohne Befund |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 2 |
| LOW | 0 |
| INFO | 0 |

**Finding-Klassen dieses Laufs:** Fixture verdeckt Prüfgrund · Fänger schmaler als Zusage

## Verdikt

**Merge-blockierend:** ja, F-1 und F-2.

**Übergabe:** Implementer für die beiden Testlücken und die Nachführung des Plans. Die Klassen gehen in die Slice-Closure §7.
