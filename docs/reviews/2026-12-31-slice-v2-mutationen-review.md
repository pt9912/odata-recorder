# Review-Report: slice-v2-mutationen — 2026-12-31

**Review-Art** · Code gegen Vertrag und Plan

**Gegenstand** · `431c083a..7205bf2c`

**Skill** · `.harness/skills/reviewer.md` @ `7205bf2c` · **Modell** GPT-6 · **Datum** 2026-12-31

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

**Eingangs-Kontext** · LH-FA-17, SPEC-192 Nr. 10, SPEC-194 Nr. 6, SPEC-210 Nr. 9 c, slice-v2-mutationen §3 und §6, AGENTS.md §3.15.

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Die Prüfung der Eingabe-Header auf Gleichheit in den Fehlerfällen lässt den Erfolgsfall aller sechs Wege offen. TestSchreibwege sieht nur die Antwort-Header. Der Helfer rufe reicht die Anfrage direkt an Mock durch. | SPEC-192 Nr. 10 a, AGENTS.md §3.15 | `src/hexagon/services/mock/schreiben_v2_test.go` · `antwort, err := u.rufe(a)` | ja, R8 | Fänger führt nur eine Form der Eingabe |

**Gegenproben.** Im Race-Image unter Rechner-Sperre mit vier CPUs und 4 GiB, ohne Netz und mit schreibgeschütztem Arbeitsbaum liefen sechs isolierte Änderungen je einmal rot. Die geänderte Schreibweise des direkten MERGE traf TestSchreibwege. Zwei zugelassene If-Match-Zeilen, ausgelassenes Top und ein zugelassener fremder Einzelwert trafen TestSchreiboptionen. Der Tunnel an einem anderen Verb und die Zulassung mehrerer Tunnelzeilen trafen TestTunnel. R7 fügte bei jeder Normalisierung auf PATCH den Schlüssel X-Review ein. TestSchreiboptionen erkannte ihn bei einer abgelehnten Ressource.

**R8.** In mock.go direkt nach dem Aufruf von m.schreibe bei fehlerfreiem Ergebnis und MutationMerge den Eintrag X-Review in a.Header setzen. Das ganze Mock-Paket blieb mit dieser Änderung grün (1/1, 60,385 s).

**Treibergrenze.** SPEC-210 Nr. 9 c begrenzt den Testprozess auf zwei Minuten. Die gezielten 20 Prozesse je Arm aus §3 messen den Revisionsverlust in TestSchreibrevision. §6 weist die Zeitgrenze der vollständigen Nullprobe dem Planner zu. Der Wirkungsnachweis nach AGENTS.md §3.10 ist damit für das Revisionsfenster nachvollziehbar.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| src/bootstrap | Versionswahl geprüft, ohne Befund |
| src/hexagon/ports/outbound | Satzwahl geprüft, ohne Befund |
| src/hexagon/services/mock | Normalisierung und Statuswahl im Produkt geprüft, ohne Befund |
| tests/integration | Zeitwerte und Rücklesen geprüft, ohne Befund |
| docs/user und spec | Methodentabelle geprüft, ohne Befund |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 1 |
| LOW | 0 |
| INFO | 0 |

**Finding-Klassen dieses Laufs** · Fänger führt nur eine Form der Eingabe

## Verdikt

**Merge-blockierend** · ja, F-1.

**Übergabe** · F-1 an den Implementer, Klasse an §7.
