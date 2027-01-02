# Slice slice-v2-linkresolver: Gerichtete Verknüpfungen ohne Referenzbedingung auflösen

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-odata-v2-iam](../welle-odata-v2-iam.md), W6 und W9.

**Bezug:** `LH-FA-11`, `LH-FA-16`, `LH-FA-17` g und h, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md).

**Berührte Spec-Stellen:** `SPEC-108` Nr. 9, `SPEC-125` Nr. 11, `SPEC-127` Nr. 19, `SPEC-171` Nr. 6, `SPEC-263` Nr. 4 und `SPEC-264` Nr. 1 bis 5.

**Verantwortlich:** —

**Autor:** pt9912. **Datum:** 2027-01-02.

---

## 1. Ziel und Abgrenzung

**Ziel:** Das Modell bestimmt je Navigation die Datenbasis und macht bei ausdrücklich gebundener Fähigkeit den gerichteten Linkbefund für Aufrufer auswertbar.

**Übernimmt:** von [`slice-v2-linklebenslauf`](../in-progress/slice-v2-linklebenslauf.md) die Erweiterung von `model.Beziehungen` um die Wahl der zweiten Datenbasis und die Unterscheidung der Kenntnisstände. Die [gemeinsamen Bausteine](../done/slice-expand-bausteine.md) liefern den Resolver mit Paaren aus Referenzbedingungen und den Deklarationsmarker.

**Ausdrücklich NICHT in diesem Slice**

- Anlage, Reset, Snapshot und Restore gehören zum [Linklebenslauf](../in-progress/slice-v2-linklebenslauf.md), weil dort die Dienste die Daten einer Transaktion verwalten.
- Die Bindung an V2-Metadaten übernehmen die [V2-Bausteine](slice-v2-expand-bausteine.md). Die Protokollaufrufe und ihre Antworten gehören zu [V2-Expand](slice-v2-expand.md) und [V2-Links](slice-v2-links.md). Das Modell ist unabhängig vom Protokoll direkt prüfbar.

## 2. Definition of Done

- [ ] Die Modelltests belegen die ausdrückliche Aktivierung je Satz, das eindeutige Ziel und den Vorrang jeder deklarierten Referenzbedingung einschließlich unbrauchbarer Bedingungen.
- [ ] Der gerichtete Befund unterscheidet unbekannt, teilweise und vollständig auch bei leerer Zielmenge. Die Tests prüfen die Identität von Quelle, Navigation und Ziel-Set sowie die Eigenständigkeit beider Richtungen.
- [ ] Die bisherigen Fälle für Version `4.0` einschließlich Partner, Paaren, Binding, Vererbung, Kopien, Vorprüfung und Fehlerrang bestehen.
- [ ] `make gates` grün.
- [ ] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [ ] Doku-Update für die Auflösung von Navigationen falls öffentlicher Vertrag berührt.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register (`../observations/`) fortgeschrieben — neues Verzeichnis `BEO-<KUERZEL>/<slug>/` oder eine weitere Datei in dessen `evidence/`; **kein Zaehler wird gesetzt**, er folgt aus den Dateien. Keine Beobachtung angefallen ist ebenfalls eine Antwort und wird in §7 notiert.
- [ ] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [ ] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen — im Repo **ohne** Wellen-Betrieb hier geprüft, im Repo **mit** Wellen von der nächsten Welle-Closure (auch für Slices ohne Wellen-Zugehörigkeit).

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `spec/spezifikation.md` | update | Der Architect legt vor dem Start die Modellform, die Bindung der Fähigkeit und die Randformen in `SPEC-264` fest und prüft die Bedingungen (a) bis (d) von [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md). |
| `src/hexagon/model/beziehung.go` | update | Wahl der Datenbasis und Auswertung des gerichteten Befunds für `LH-FA-17` g und h |
| `src/hexagon/model/beziehungvertrag` | update | Gutfälle, Grenzen und Fehler für beide Datenbasen nach `LH-FA-11`, `LH-FA-16`, `LH-FA-17` und `LH-RB-01` |

Vor dem Start ergänzt der Planner die Tabelle Zusage · Fänger und das Raster in §6 nach dem Vertrag des Architect.

## 4. Trigger

**Start** (`next` → `in-progress`): [Linklebenslauf](../in-progress/slice-v2-linklebenslauf.md) und [gemeinsame Bausteine](../done/slice-expand-bausteine.md) in `done/`, vollständiger Resolver-Vertrag auf `main`, Raster und Größenmarke nach `SPEC-128` Nr. 1 vor Code festgelegt.

- `in-progress` → `next`, wenn die Größenprüfung einen eigenständig lieferbaren Teil zum Schnitt ergibt.
- `in-progress` → `open`, wenn eine Randform ohne Vertragsort bleibt.

## 5. Closure-Trigger

Die DoD ist erfüllt, die Modelltests bestehen im Integrationslauf auf `main` und §7 enthält den Lerneintrag.

## 6. Risiken und offene Punkte

- Ein unbrauchbarer deklarierter Zusammenhang könnte als fehlend gelten und auf den Linkbestand zurückfallen. **Ausgang:** Vorrang entschieden in `SPEC-264` Nr. 5. Offen beim Architect sind der genaue Fähigkeits- und Ergebnisvertrag sowie die Prüfung des Fehlerrangs für gemischte Knoten.
- Eine leere Zielliste könnte als Beweis der Vollständigkeit gelten. **Ausgang:** Der Kenntnisstand folgt `SPEC-127` Nr. 19 h und `SPEC-264` Nr. 5. Der Planner ergänzt vor Code das Raster für Aktivierung, Deklaration, eindeutige Bindung, Richtung und Kenntnisstand.

## 7. Closure-Notiz

- **Was hat funktioniert:** —
- **Was ging anders als geplant:** —
- **Steering-Loop-Eintrag:** —
- **Beobachtungs-Register:** —
- **Folge-Slices:** —
- **Risiken aus §6:** —

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** Modell und Spezifikation folgen dem Default `*` aus `harness/conventions.md` mit gemeinsamem Vertrag und denselben Gates. Alle berührten Sub-Areas GF.

**Vorgelagert — offene Beobachtungen sichten:** [Paketlaufzeit unter dem Detektor](../observations/BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze/state.md) mit 15 Belegen am 2027-01-02. Der Planner prüft vor dem Start den Zähler und die Lage des Modellpakets erneut.
