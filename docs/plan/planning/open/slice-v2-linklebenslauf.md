# Slice slice-v2-linklebenslauf: Verknüpfungen aus der Baseline im Workspace erhalten und auflösen

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).


**Welle:** [welle-odata-v2-iam](../welle-odata-v2-iam.md), W6 und W9.

**Bezug:** `LH-FA-09`, `LH-FA-10`, `LH-FA-11`, `LH-FA-16`, `LH-FA-17` g, `LH-FA-18`, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-108` Nr. 9, `SPEC-129` Nr. 6, 7, 10, 16 und 20, `SPEC-260` Nr. 21 und 22, `SPEC-264` Nr. 1 bis 5, `SPEC-127` Nr. 19 h und i.

**Verantwortlich:** —

**Autor:** pt9912. **Datum:** 2027-01-01.

---

## 1. Ziel und Abgrenzung

Der Workspace macht den gerichteten Baseline-Nachweis über seinen gesamten Lebenslauf für die Auflösung von Navigationen ohne Referenzbedingung nutzbar.

**Übernimmt** von [slice-v2-datenbasis-ohne-bedingung](../in-progress/slice-v2-datenbasis-ohne-bedingung.md) die Materialisierung beim Anlegen und Reset, Snapshot und Restore sowie die ausdrücklich je Satz aktivierte zweite Datenbasis von `model.Beziehungen`. Er nimmt den transaktionalen Port samt Löschpflege und SQLite-Schema v2 an. Vom [Baseline-Geber](../done/slice-v2-linknachweis-baseline.md) übernimmt er das optionale Manifestglied und seine Gültigkeitsgrenze. Vom [Resolver-Geber](../done/slice-expand-bausteine.md) übernimmt er alle Fälle der Version `4.0` einschließlich Paaren, Rang, Binding, Vererbung, Kopien und Fehlerrang sowie den Deklarationsmarker der Version `2.0`.

**Ausdrücklich NICHT in diesem Slice**

- Migration und Einzeloperationen am Linkbestand liefert `slice-v2-datenbasis-ohne-bedingung` als direkt prüfbaren Port.
- [V2-Expand-Bausteine](slice-v2-expand-bausteine.md) und [V2-Links](slice-v2-links.md) binden die Datenbasis ein, weil sie die jeweiligen Protokollaufrufe besitzen.

## 2. Definition of Done

- [ ] Anlegen und Reset materialisieren die Baseline atomar, auch ohne optionales Glied. Entfernen berücksichtigt den Linkbestand.
- [ ] Snapshot und Restore erhalten gerichtete Paare und den Kenntnisstand unbekannt, teilweise oder vollständig.
- [ ] Der Resolver belegt die ausdrückliche Aktivierung, den Vorrang deklarierter Bedingungen auch bei unbrauchbarer Bedingung und alle bisherigen Fälle der Version `4.0`.

- [ ] `make gates` grün.
- [ ] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [ ] Doku-Update für die betroffenen Workspace- und Snapshot-Aufrufe falls öffentlicher Vertrag berührt.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register (`../observations/`) fortgeschrieben — neues Verzeichnis `BEO-<KUERZEL>/<slug>/` oder eine weitere Datei in dessen `evidence/`; **kein Zaehler wird gesetzt**, er folgt aus den Dateien. Keine Beobachtung angefallen ist ebenfalls eine Antwort und wird in §7 notiert.
- [ ] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [ ] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen — im Repo **ohne** Wellen-Betrieb hier geprüft, im Repo **mit** Wellen von der nächsten Welle-Closure (auch für Slices ohne Wellen-Zugehörigkeit).

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/hexagon/services/workspace` | update | Anlegen, Reset und Entfernen nach `SPEC-129` |
| `src/hexagon/services/snapshot` | update | Linkbestand nach `SPEC-260` sichern und wiederherstellen |
| `src/hexagon/model` | update | Satzfähigkeit und Linkbefund nach `SPEC-264` Nr. 5 |
| Port-Fakes und Tests der drei Pakete | neu / update | `LH-FA-09`, `LH-FA-10`, `LH-FA-16`, `LH-FA-17` einschließlich Abbruch und Altbestand |

Vor Code prüft der Planner die Schnittfrage erneut und ergänzt Zusage und Fänger je Aufrufstelle, Transaktionsfenster und Resolver-Fall.

## 4. Trigger

**Start** (`next` → `in-progress`): Wellentrigger erfüllt, `slice-v2-datenbasis-ohne-bedingung` in `done/`, Verträge aus dem Kopf auf `main`, Raster und Marke nach `SPEC-128` Nr. 1 vor Code festgelegt.

- `in-progress` → `next`, wenn die Lieferpunkte einen weiteren unabhängigen Schnitt verlangen.
- `in-progress` → `open`, wenn eine Randform ohne Vertragsort bleibt.

## 5. Closure-Trigger

DoD erfüllt, Änderung auf `main` integriert und Lerneintrag in §7 dokumentiert.

## 6. Risiken und offene Punkte

- Ein fehlender Nachweis könnte als vollständig leere Menge erscheinen. Vor Start prüft der Planner die Randformen je Lebenslaufoperation und den Resolver mit und ohne Aktivierung. **Ausgang:** offen.

## 7. Closure-Notiz

- **Was hat funktioniert:** —
- **Was ging anders als geplant:** —
- **Steering-Loop-Eintrag:** —
- **Beobachtungs-Register:** —
- **Folge-Slices:** —
- **Risiken aus §6:** —

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** Default `*` aus `harness/conventions.md`, alle berührten Sub-Areas GF.

**Vorgelagert — offene Beobachtungen sichten:** Beim Start die Register-Sichtung des Gebers für Portbindung und Modelllaufzeit unter dem Detektor aktualisieren.
