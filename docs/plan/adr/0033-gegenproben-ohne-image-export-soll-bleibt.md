# ADR-0033: Der Lauf der Gegenproben exportiert kein Image; das Soll von 120 s bleibt

**Status:** Proposed

**Datum:** 2026-11-30

**Autor:** pt9912

**Bezug:** [`LH-QA-06`](../../../spec/lastenheft.md#lh-qa-06--portabilität-und-reproduzierbarkeit), [ADR-0005](0005-gegenproben-ausserhalb-der-gate-kette.md), [ADR-0013](README.md)

**Supersedes:** [ADR-0013](README.md), wirksam erst mit `Accepted`; bis dahin gilt sie unverändert.

**Schärft:** [`SPEC-102`](../../../harness/vertraege/SPEC-102-gegenproben.md)

**Regeln:** Baseline-Regelwerk `modul-04-adrs.md` §Ziel-Form: ADR (MADR).

---

## Kontext

[ADR-0013](README.md) führt das Zeitbudget von `make gegenproben` als Soll von 120 s mit Messvorschrift und die Frist je Fall als einzige maschinell geprüfte Schwelle.
Ihr Re-Evaluierungs-Trigger ist eingetreten: drei gültige Läufe liegen über dem Soll.
Sie nennt als Ausgang die Anhebung des Soll mit diesen Messwerten.

Alle drei Läufe: 236 Fälle, 0 rot, kein Fall mit `Zeit überschritten`, 20 Kerne, Messender der Orchestrator (Reihe in [`SPEC-102`](../../../harness/vertraege/SPEC-102-gegenproben.md) *Zeitbudget*).

| Beginn | Wanduhr | Load vorher / nachher | Schritt mit den Fällen | Export des Images | Stufe `pruefung` |
|---|---|---|---|---|---|
| 2026-11-29 08:48 | 215 s (mindestens 210 s) | 9,43 / 18,49 | 87,2 s | 62,4 s | neu gebaut, 46,4 s |
| 2026-11-29 15:50 | 175 s (mindestens 170 s) | 2,44 / 17,31 | 64,6 s | 52,9 s | neu gebaut, 37,7 s |
| 2026-11-30 11:39 | 144,7 s | 2,51 / 18,99 | 73,8 s | 53,7 s | aus dem Cache |

Der Export ist in den drei Läufen 29 bis 37 % der Wanduhr.
Er prüft nichts: den Ausgang trägt der Schritt mit den Fällen, und kein Ziel, Gate oder Skript des Repos liest das Image `odata-recorder:gegenproben`.
Ein Bau ohne Ausgabe endet bei rotem Schritt weiter mit Exit ungleich 0 und überspringt den Export (Probe am 2026-11-30, Messender der Architect, ein Bau mit zwei Stufen auf demselben Host).
Rechnerisch, ohne Export und bei sonst gleichem Lauf: 148 bis 153 s, 117 bis 122 s und 91 s.
Das ist nicht gemessen.

## Entscheidung

Wir heben das Soll nicht an, sondern nehmen dem Lauf den Aufwand, der nichts prüft: `make gegenproben` baut und fährt die Stufe, ohne ein Image zu exportieren.

Aus [ADR-0013](README.md) gelten weiter: Das Gesamtbudget von 120 s ist ein Soll mit Messvorschrift unter definierter Last, ohne Prüfer; die Frist von 120 s je Fall bleibt die einzige maschinell geprüfte Schwelle.
Von den ungültigen Läufen wird nur ein roter wiederholt; ein grüner ungültiger Lauf bleibt grün, und niemand wertet seine Zeit.
Die drei Läufe oben sind mit dieser Entscheidung verbraucht; die Zählung des Triggers beginnt mit dem ersten gültigen Lauf ohne Export neu.
Die Einzelregeln stehen in `SPEC-102`.

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — Soll auf 240 s anheben, Lauf unverändert | keine Änderung an der Gate-Kette; der Wert ruht auf Messungen (Maximum 215 s, Zuschlag rund 12 %) | rund 54 s je Lauf bleiben ohne Gegenwert; ein Soll beim Doppelten meldet ein Wachsen der Fälle erst spät |
| **B — kein Export, Soll bleibt 120 s (empfohlen)** | eine Zeile in `harness/mk/gegenproben.mk`; spart rechnerisch 53 bis 62 s je Lauf; kein Wert steigt, nichts wird gelockert | die Ersparnis ist gerechnet; ein Lauf, der `pruefung` neu baut, kann über 120 s bleiben (oberster gerechneter Wert 153 s) und zählt dann neu |
| C — kein Export und Soll auf 180 s | deckt auch den obersten gerechneten Wert mit Abstand | der neue Wert ruht auf einer Rechnung, nicht auf einem Lauf; dieselbe Änderung wie B, dazu eine Lockerung, deren Bedarf offen ist |
| D — Fälle beschleunigen (mehr speicherschwere Fälle zugleich oder die Stufe aufteilen) | träfe den Schritt mit den Fällen, den größten Posten | mehr Fälle zugleich nimmt den Schutz des Arbeitsspeichers zurück, den die *Begrenzung* in `SPEC-102` gibt; weder Ersparnis noch Speicherbedarf sind gemessen; eigener Umbau mit Tests |
| E — nichts tun | kein Aufwand | der Trigger bliebe ohne Antwort, jeder Lauf meldet weiter ein gerissenes Soll |

**Empfehlung: B.** B ist die kleinste Änderung, die die Wanduhr senkt, und lässt die Frage nach einem höheren Wert für Läufe offen, die gemessen statt gerechnet sind.
Wählt der User A oder C, wird dieser Entwurf vor `Accepted` auf diese Option umgeschrieben.

## Konsequenzen

- Positiv: Jeder Lauf mit geänderter Eingabe wird kürzer; Fälle, Erwartungen, Frist, *Begrenzung* und Stempel bleiben.
- Positiv: Der Stempel hängt weiter am grünen Bau.
- Negativ: Nach dem Lauf liegt kein neues Image `odata-recorder:gegenproben` mehr vor; wer es von Hand nutzen will, baut es selbst. Ein altes lokales Image dieses Namens bleibt liegen und veraltet.
- Negativ: Kein Fall und kein Gate merkt, wenn der Export zurückkehrt; sichtbar wird es allein in der Messung. Akzeptiert: eine Zeile, deren Rückkehr nur Zeit kostet.
- Negativ: Das Soll hat weiter keinen Prüfer.
- Folgepflicht nach `Accepted`: die Änderung am Ziel und der Nachzug in `SPEC-102`, ein Arbeitspaket der Gate-Kette; der erste Lauf eines Integrationsschritts danach ist die erste Messung.
- Folgepflicht nach `Accepted`, im selben Commit wie der Statuswechsel: [ADR-0013](README.md) erhält `Superseded by ADR-0033`, und `make docs-check` meldet dann jeden Verweis auf ihre Datei (am 2026-11-30 rund 20). Lebende Dateien zeigen auf diese ADR; abgeschlossene Aufzeichnungen behalten ihren Wortlaut und zeigen auf den [ADR-Index](README.md). Die Konfiguration von `d-check` bleibt.

## Fitness Function (falls maschinell prüfbar)

| Tooling | Regel | Make-Target |
|---|---|---|
| `tools/gegenproben` | Frist je Fall von 120 s, Text `Zeit überschritten` (besteht, unverändert) | `make gegenproben` |

Soll und fehlender Export sind nicht maschinell geprüft.

## Re-Evaluierungs-Trigger

Drei gültige Läufe ohne Export über 120 s: Anhebung des Soll als neue ADR mit diesen Messwerten.
Oder: die Frist je Fall reißt in einem gültigen Lauf: Befund an den Planner, kein Wiederholen bis grün.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-11-30 | Proposed | Architect, nach dem dritten gültigen Lauf über dem Soll |
