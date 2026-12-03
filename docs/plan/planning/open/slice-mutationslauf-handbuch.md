# Slice slice-mutationslauf-handbuch: Der Mutationslauf kopiert das Benutzerhandbuch ins Wurzelmodul

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese Datei liegt (`open/`, `next/`, `in-progress/`, `done/`); er wechselt nur durch `git mv`, siehe Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.

**Welle:** ohne Welle — kein Produkt-Slice. Er ändert `tools/mutationslauf`, `tools/harness/mutationslauf.sh` und den Vertrag `SPEC-210`, nicht die Gate-Kette.

**Bezug:** `LH-QA-06`, [ADR-0005](../../adr/0005-gegenproben-ausserhalb-der-gate-kette.md)

**Berührte Spec-Stellen:** [SPEC-210](../../../../harness/vertraege/SPEC-210-mutationslauf.md) Nr. 4 a (Kopie des Wurzelmoduls) · `SPEC-138` Nr. 12 a (der Test, der das Handbuch liest).
Der Verweis zeigt **aufwärts**: die Spezifikation nennt diesen Slice nie.

**Verantwortlich:** —

**Autor:** pt9912 (Architect, aus Review F-6 von `slice-cli-hilfe`). **Datum:** 2026-12-03.

---

## 1. Ziel und Abgrenzung

**Ziel:** Der Mutationslauf kopiert in die Wegwerfkopie des Wurzelmoduls zusätzlich `docs/user/benutzerhandbuch.md`, damit eine Mutation in `src/bootstrap` die Nullprobe besteht (`hilfe_test.go` liest das Handbuch).

**Entscheidung (Architect):** Ausweg A (Datei mitkopieren) statt B (Test in ein eigenes Unterpaket). B löste nichts: ein Unterpaket von `src` oder `tests` bliebe im selben Modul, die Kopie fehlte weiter die Datei; B verlangte, den Test aus der Nähe des Composition Root zu lösen, wo `SPEC-138` Nr. 12 a ihn will. A kostet eine Zeile im Vertrag und im Skript.

**Ausdrücklich NICHT in diesem Slice:** weitere Dateien unter `docs/` (nur die eine; `SPEC-210` Nr. 4 a nennt die Regel für eine neue); die Gate-Kette ([ADR-0005](../../adr/0005-gegenproben-ausserhalb-der-gate-kette.md)).

## 2. Definition of Done

- [ ] `tools/harness/mutationslauf.sh` und `tools/mutationslauf` kopieren die Datei; eine Mutation in `src/bootstrap` besteht die Nullprobe.
- [ ] Gegenprobe oder Test: ohne die Datei in der Kopie ist die Nullprobe `Ausgangsstand rot` (Mutation „Datei nicht kopiert“ rot).
- [ ] `make gates` grün; Review, Closure-Notiz.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `tools/mutationslauf` (Kopie des Wurzelmoduls) | update | die eine Datei kopieren |
| `tools/harness/mutationslauf.sh` | update | falls das Skript die Kopie baut |

| Zusage | Fänger |
|---|---|
| Die Kopie trägt `docs/user/benutzerhandbuch.md` an demselben Pfad (`SPEC-210` Nr. 4 a) | Test des Werkzeugs; Mutation „Datei nicht kopiert“ |
| Keine weitere Datei unter `docs/` in der Kopie | Test: Verzeichnis der Kopie |

## 4. Trigger

**Start:** `slice-cli-hilfe` liegt in `done/` (der Test, der die Datei liest). **Marke:** setzt der Planner nach `SPEC-128` Nr. 1.

## 5. Closure-Trigger

DoD vollständig, Review ohne offenes HIGH oder MEDIUM, `make gates` grün, Closure-Notiz mit Lerneintrag in §7.

## 6. Risiken und offene Punkte

- Fehlt das Handbuch im Baum (Kopie ohne `docs/`): Nullprobe `Ausgangsstand rot`; **Ausgang:** entschieden (Randform steht in `SPEC-210` Nr. 4 a).
- Folge bis zum Slice: eine Mutationsliste mit `src/bootstrap` ist rot; **Ausgang:** offen, Adresse dieser Slice.

## 7. Closure-Notiz

*Wird bei der Closure gefüllt.*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** allein der Default `*`. **Vorgelagert — offene Beobachtungen sichten:** der Planner beim Start. Alle berührten Sub-Areas GF.
