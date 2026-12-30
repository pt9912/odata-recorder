# Slice slice-v2-sichtbarkeitsfenster: Verzögerte Sichtbarkeit von Schreibvorgängen je Dienst der Version 2.0

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese Datei liegt (`open/`, `next/`, `in-progress/`, `done/`); er wechselt nur durch `git mv`, siehe Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.

**Welle:** [welle-odata-v2-schreiben](../welle-odata-v2-schreiben.md), Bedarf-Schritt 4 (nach [`slice-v2-upsert`](slice-v2-upsert.md)).

**Bezug:** [LH-FA-17](../../../../spec/lastenheft.md#lh-fa-17--weitere-odata-versionen-kann) Zusage h (Sichtbarkeitsfenster), `LH-FA-07`, `LH-QA-02`, `LH-QA-03`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-192` bis `SPEC-195` (Zustand, Lesen nach Schreiben) · `SPEC-110` (Schlüssel, Defaults) · `SPEC-201` (Kataloge) · `LH-FA-17.a`.

**Verantwortlich:** —

**Autor:** pt9912 (Architect-Lauf, Bedarf von open-iam). **Datum:** 2026-12-03.

---

## 1. Ziel und Abgrenzung

**Ziel:** Ein Dienst der Version `2.0` im Modus `mock` lässt sich so einstellen, dass ein Schreibvorgang erst nach einer Frist im Lesezugriff erscheint; ohne Einstellung ist er im nächsten Lesezugriff sichtbar.

**Bedarf** (Beleg, `/Development/open-iam/spec/specification.md`): SPEC-505 Nr. 8 („wann ein Schreiben beim Lesen sichtbar ist (Sichtbarkeitsfenster, SPEC-138 Nr. 5)“ ist nicht dokumentiert, die Emulation nimmt einen Fall an), SPEC-138 Nr. 5 und SPEC-161 (`TARGET_VISIBILITY_WINDOW`, 300 s), SF-E2E-006 („gesetzt und gelesen verifiziert“).

**Entscheidungen des Architect:** Schlüssel je Dienst `SERVICE_VISIBILITY_DELAY` (Dauer; Feld `visibility_delay` der `SERVICES_FILE`), Vorgabe `0` (aus: Grund `LH-QA-02`, Tests brauchen den Determinismus; wer das Fenster will, schaltet es ein); Obergrenze 1 h; an einem Dienst der Version `4.0` ist der Schlüssel `ODR-E2001`. Schreibvorgänge prüfen und wirken auf dem neuesten Stand (keine Sperre durch das Fenster); jeder Lesezugriff (Collection, Einzel-Entity, `/$count`, `$expand`) sieht den Stand, den es zur Zeit `jetzt − Frist` gab; die Antwort des Schreibvorgangs selbst nennt das Ergebnis des Schreibens. `reset`, `restore` und Snapshot wirken sofort und ohne Frist; die Zeit liefert die Uhr des Mock (Fake-Uhr der Tests).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Die Schreiboperationen selbst — [`slice-v2-mutationen`](../in-progress/slice-v2-mutationen.md), [`slice-v2-upsert`](slice-v2-upsert.md).
- Verzögerung für Dienste der Version `4.0` und für Record, Replay, Hybrid — kein Bedarf.
- Zufällige oder pro Entität verschiedene Fristen — der Bedarf kennt eine Frist (SPEC-161).

## 2. Definition of Done

- [ ] Schlüssel je Dienst, Prüfung, Weitergabe; Lesen nach Frist im Mock nach dem Vertrag; am Binary mit Fake-Uhr belegt.
- [ ] Kapitel zu V2 im Handbuch, Kataloge (Schlüssel, Folge nach Reset).
- [ ] `make gates` grün; Review, Closure-Notiz, Register, Ausgänge in §6.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/hexagon/services/mock`, Workspace-Zustand | update | Stand zur Zeit `jetzt − Frist` lesen |
| `src/bootstrap` | update | Schlüssel, Prüfung je Version |
| Referenzdienst V2, Handbuch, Kataloge | update | Beleg, Kapitel |

**Zusage · Fänger** (`AGENTS.md` §3.15):

| Zusage | Fänger |
|---|---|
| Frist 0: sofort sichtbar (Bestand unverändert) | vorhandene Tests |
| Vor Ablauf der Frist alter Stand, ab Ablauf neuer Stand (Zeit −1 ns, = Frist, +1 ns) | Test mit Fake-Uhr an beiden Seiten der Grenze; Mutation „`<` statt `≤`“ |
| Jede Leseart (Collection, Einzel, `/$count`, `$filter`) sieht den alten Stand | Schleife über die Lesearten |
| Mehrere Schreibvorgänge in der Frist erscheinen in ihrer Reihenfolge | Test mit drei Schreibvorgängen |
| `reset` und `restore` ohne Frist | Test: nach `reset` sofort Baseline |
| Antwort des Schreibens ist sofort der neue Stand | Test |
| Schlüssel an Version `4.0` und negativer Wert: `ODR-E2001` | Test |

## 4. Trigger

**Start:** [`slice-v2-upsert`](slice-v2-upsert.md) in `done/` (Lesepfad des Workspace und beide Schreibwege liegen vor), der Vertrag liegt auf `main`. **Marke:** setzt der Planner nach `SPEC-128` Nr. 1. Rückführung: eine Randform ohne Ort → `open`.

## 5. Closure-Trigger

DoD vollständig, Review und Verifikation ohne offenes HIGH oder MEDIUM, `make gates` grün, Closure-Notiz mit Lerneintrag in §7.

## 6. Risiken und offene Punkte

**Raster Operation × Argumentart** (`AGENTS.md` §3.16; Ort: der Architect schreibt den Vertragstext vor dem Start in `SPEC-195`; Entscheidungen in §1):

| Operation × Argumentart | Entscheidung | Fänger |
|---|---|---|
| konfigurieren × fehlend / `0` / negativ / nicht lesbar / über 1 h | Vorgabe 0 / aus / `ODR-E2001` / `ODR-E2001` / `ODR-E2001` | Test je Wert |
| lesen × Zeitpunkt vor dem ersten Schreiben, genau zur Frist | alter Stand; neuer Stand | Test |
| schreiben × Schlüssel nur im alten oder nur im neuen Stand | Prüfung auf dem neuesten Stand (Duplikat erkannt) | Test |
| `snapshot`-Folge von [`slice-v2-paging-modi`](../done/slice-v2-paging-modi.md) × Frist | die Folge hält den Stand der ersten Seite, die Frist wirkt beim Erzeugen | Test |
| Abbruch, Wiederholung | Wiederholung eines Schreibens ist ein neuer Schreibvorgang | Test |
| Journal ([`slice-v2-journal`](slice-v2-journal.md)) | Zeit des Eintrags ist die des Eingangs | Test im Journal-Slice |

- Folge im Betrieb im Handbuch — **Ausgang:** offen.

## 7. Closure-Notiz

*Wird bei der Closure gefüllt.*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** Berührt ist allein der Default `*`. **Vorgelagert — offene Beobachtungen sichten:** der Planner beim Start. Alle berührten Sub-Areas GF.
