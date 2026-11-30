# Slice slice-handbuch-etag-zeile: Zeile `ETAG_ENABLED` des Handbuchs auf die Einstellung kürzen

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-benutzerhandbuch](../welle-benutzerhandbuch.md).

**Bezug:** `LH-FA-15` (ETag), `LH-QA-06` (Handbuch), [ADR-0004](../../adr/0004-vertraege-der-harness-werkzeuge-im-ordner-harness.md)

**Berührte Spec-Stellen:** `SPEC-200` Nr. 1 (Verhalten des Binary im Handbuch nur als gebundenes Beispiel) und Nr. 14 b (Prosa über Verhalten bleibt ungeprüft) · `SPEC-201` (Schlüsselkatalog nennt `ETAG_ENABLED`) · `SPEC-280`, `SPEC-283` (das Verhalten, das die Zeile heute beschreibt).
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie.

**Verantwortlich:** —

**Autor:** pt9912 (Planner). **Datum:** 2026-11-18.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Die Zeile `ETAG_ENABLED` der Tabelle *Einstellungen* in `docs/user/benutzerhandbuch.md` nennt den Schlüssel und seine Wirkung als Einstellung (Wert, Modus, Vorgabe, was `true` einschaltet) und beschreibt kein HTTP-Verhalten ohne gebundenes Beispiel mehr (Form des ETag, Kopfzeile, `@odata.etag`, Vergleich, `412`); das Verhalten tragen `SPEC-280` bis `SPEC-283`.

**Übernimmt (Sendung von `slice-prefer-return`, Planner 2026-11-18, `AGENTS.md` §3.13; Entscheidung des Architect zum Handbuch von `Prefer`, Weg B):** das Kürzen der Zeile `ETAG_ENABLED`. Grund beim Geber: die Zeile weicht von `SPEC-200` Nr. 1 ab; `slice-etag-versionen` und `slice-if-match` liegen in `done/`, und `slice-handbuch-mock` schließt das Kürzen in §1 aus (die Zeile trug der Geber).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Das gebundene Beispiel zu `ETAG_ENABLED` und das Kapitel zum Modus `mock` — `slice-handbuch-mock` (Sendung von `slice-etag-versionen`); dieser Slice schreibt kein Kapitel und kein Beispiel.
- Eine Beispiel-Form für HTTP in `SPEC-200` — Entscheidung des Architect (Weg B, `slice-prefer-return` §6): kein Eingriff in den Vertrag.
- Andere Zeilen der Tabelle *Einstellungen* und die Zeile `ODR-E6010` der Tabelle *Fehlercodes* — der Katalog-Abgleich (`SPEC-201`) trägt sie; eine Prüfung weiterer Prosa über Verhalten wäre ein eigener Auftrag.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**.

- [ ] Die Zeile `ETAG_ENABLED` trägt Schlüssel, Wert, Modus, Vorgabe und die Wirkung als Einstellung; keine Aussage über Header, Form des ETag oder `412` ohne gebundenes Beispiel.
- [ ] `make katalog-check` und `make handbuch-check` bleiben grün; `make gates` grün.
- [ ] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register (`../observations/`) fortgeschrieben; keine Beobachtung angefallen ist ebenfalls eine Antwort und wird in §7 notiert.
- [x] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [x] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen.

## 3. Plan (vor Code)

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `docs/user/benutzerhandbuch.md` | update | Zeile `ETAG_ENABLED` der Tabelle *Einstellungen* kürzen (`SPEC-200` Nr. 1) |

Kein Code, kein Vertrag, kein neuer Fänger: Die Zeile ist Prosa über Verhalten, die `SPEC-200` Nr. 14 b ungeprüft lässt; der Schlüsselkatalog (`make katalog-check`) hält den Schlüssel, nicht den Wortlaut.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): `slice-handbuch-record-replay` liegt in `done/` (Reihenfolge der Welle, Entscheidung des Users, 2026-11-29: beide schreiben dasselbe Dokument); eine Code-Abhängigkeit gibt es nicht. `slice-handbuch-mock` folgt danach (die gekürzte Zeile zuerst, das Kapitel mit dem Beispiel danach).

**Größenmarke:** Prosa, kein Block; die Änderung ist eine Tabellenzeile. Der Planner setzt beim Start den Block nach `SPEC-128` Nr. 1, falls das Gate ihn verlangt.

**Rückführungen — vorab benannt:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): die Marke liegt nach `SPEC-128` über der Schnittgrenze (nicht zu erwarten).
- `in-progress` → `open` (blockiert): der Architect entscheidet, dass die Zeile die Aussagen behalten soll (Änderung von `SPEC-200` Nr. 1 statt der Zeile).

## 5. Closure-Trigger

DoD vollständig, Review und Verifikation bestanden, `make gates` grün im Hauptbaum, Closure-Notiz in §7 mit Lerneintrag.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst.

- Die gekürzte Zeile verliert Aussagen (`If-Match`, `412`), die kein gebundenes Beispiel trägt; ein Anwender findet sie nur in der Spezifikation — **Ausgang:** entfallen: dieser Slice kürzt nichts; die Zeile ändert sich allein im Commit mit dem Kapitel, das die Aussagen aufnimmt (DoD und §6 von [slice-handbuch-mock](../in-progress/slice-handbuch-mock.md)).
- Der Wortlaut der Zeile (was „Wirkung als Einstellung“ ist) ist nicht entschieden — **Ausgang:** entfallen: der Architect hat ihn entschieden (2026-11-29, unten); er steht in §1 von [slice-handbuch-mock](../in-progress/slice-handbuch-mock.md) (fünfte Sendung).
- Zusammenlegung mit `slice-handbuch-mock` (Empfehlung des Architect, 2026-11-29) — **Ausgang:** eingetreten: [slice-handbuch-mock](../in-progress/slice-handbuch-mock.md).

**Entscheidung des Architect (2026-11-29): dieser Slice startet nicht allein; sein Gegenstand gehört in `slice-handbuch-mock`.**

Befund am Bestand (`docs/user/benutzerhandbuch.md`):

- Die Zeile `ETAG_ENABLED` steht wie bei der Anlage dieses Plans. Form, Ort und Auswertung des ETag beschreibt nur sie; sonst nennt das Handbuch `412` in der Zeile `ODR-E6010` und im Abschnitt `Modus hybrid`. Die Kürzung allein nähme dem Anwender diese Auskunft.
- `SPEC-200` Nr. 1 führt inzwischen eine Ausnahme: ein Kapitel, das ein Vertrag des Produkts verlangt und dessen Verhalten das Beispiel-Format nicht ausdrückt, steht als Prosa oder Tabelle. `slice-handbuch-mock` setzt für sein Kapitel ohnehin eine solche Anforderung in die Spezifikation (vierte Sendung dort). ETag und bedingte Änderung gehen dort mit hinein; `SPEC-200` bleibt unverändert.

Was der Planner in `slice-handbuch-mock` (§1 und DoD, `AGENTS.md` §3.13, Geber `slice-prefer-return` über diesen Slice) einträgt:

1. Die Anforderung an das Kapitel (Architect jenes Slice, in der Spezifikation) umfasst Form des ETag, wo er steht (`SPEC-281` Nr. 1), die Auswertung von `If-Match` und `If-None-Match`, den schwachen Vergleich, `412` ohne Änderung und das Verhalten bei `false` (`SPEC-280`, `SPEC-283`). Die heutige Zeile ist beim Ort ungenau: eine Collection und die Antwort auf `DELETE` tragen keine Kopfzeile `ETag`; das Kapitel folgt der Tabelle von `SPEC-281` Nr. 1.
2. Im selben Commit wie das Kapitel wird die Zeile zu (der Verweis nennt den Titel, den das Kapitel dann trägt):

   ```text
   | `ETAG_ENABLED` | Wahrheitswert; wirkt in den Modi `mock` und `hybrid` für Services der OData-Version 4.0: `true` schaltet die ETags der Entities und die Auswertung von `If-Match` und `If-None-Match` ein (Abschnitt `Modus mock`). Ohne Angabe gilt `false`. |
   ```

3. Der Satz in §1 und §3 jenes Plans, die Zeile trage der Geber, entfällt. Ob dort zusätzlich ein gebundenes Beispiel mit Anfragen entsteht, bleibt die offene Entscheidung seines §6; die Zeile hängt nicht daran.

Bis dahin bleibt die Zeile unverändert. Akzeptiertes Negativ: sie beschreibt Verhalten ohne gebundenes Beispiel und ohne die Ausnahme; Grund: die Kürzung vor dem Kapitel kostet Auskunft und ändert am Binary nichts; Folge: kein Gate hält den Wortlaut (`SPEC-200` Nr. 14 b). Sie ist nicht die einzige Zeile der Tabelle *Einstellungen* mit Verhalten in Prosa (etwa `STRICT_COVERAGE`, `HYBRID_REPLAY_FALLBACK`).

Folgt der Planner, geht diese Datei aus `open/` nach `done/` mit der Zeile `Gegenstand: slice-handbuch-mock` in §7; die Reihenfolge in `welle-benutzerhandbuch` §5 und der Trigger von `slice-handbuch-mock` (§4) ziehen mit.

## 7. Closure-Notiz

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Das Beobachtungs-Register · `grundlagen-traceability.md` §Herkunfts-Anker für Steering-Loop-Regeln.

Entstanden aus der Sendung von `slice-prefer-return` (Review Runde 2 N-5, Verifikation V-2); nie begonnen. Closure ohne Lieferung (Planner, 2026-11-29): die Liefer-Punkte der DoD bleiben leer, ein Review entfällt, weil kein Diff am Produkt vorliegt.

- **Gegenstand:** übernommen von `slice-handbuch-mock` ([Plan](../in-progress/slice-handbuch-mock.md), §1 fünfte Sendung, DoD, §3, §6).
- **Was hat funktioniert:** Der Architect hielt die Zeile gegen den Bestand des Handbuchs, bevor der Slice startete, und fand, dass allein sie Form, Ort und Auswertung des ETag beschreibt.
- **Was ging anders als geplant:** Der Plan sah eine Kürzung ohne Ziel für die gekürzten Aussagen vor. Der Nehmer führte außerdem überholte Sätze: die Zeile `ETAG_ENABLED` trage der Geber, und `If-Match` sei ohne Wirkung. Beide sind dort berichtigt; die zwei Zeilen `STRICT_COVERAGE` und `PUBLIC_BASE_URL`, die sein Plan als seine Lieferung führte, standen seit `slice-bootstrap-m3` im Handbuch.
- **Steering-Loop-Eintrag (benannte Lücke, gezählt, nicht verkörpert):** Zeilen der Tabelle *Einstellungen* beschreiben Verhalten in Prosa (`ETAG_ENABLED`, `STRICT_COVERAGE`, `PUBLIC_BASE_URL`, `HYBRID_REPLAY_FALLBACK`), `SPEC-200` Nr. 1 lässt Verhalten nur als gebundenes Beispiel oder in einem verlangten Kapitel zu, und kein Gate hält das (`SPEC-200` Nr. 14 b; `LH-QA-05`). Adresse für die Schlüssel des Mock: §6 von `slice-handbuch-mock`. Wer eine Aussage aus dem Handbuch kürzt, nennt im selben Plan, wo sie danach steht.
- **Beobachtungs-Register (`../observations/`):** `evidence/slice-handbuch-etag-zeile.md` in `BEO-REPO/berichtigung-erreicht-nicht-jede-stelle` ergänzt; keine neue Beobachtung.
- **Folge-Slices:** keiner neu angelegt; Nehmer `slice-handbuch-mock` liegt in `open/`.
- **Risiken aus §6:** entfallen (zwei), eingetreten: `slice-handbuch-mock` (Zusammenlegung).
- **Drei Paarungen:** Anker (kein Zielort-Feld, nichts verkörpert) · Folge-Slice (`slice-handbuch-mock` liegt als Datei in `open/` und führt die Sendung in §1 und der DoD) · Register (die Evidenz-Datei liegt vor).

## 8. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung.

**Vorgelagert — Sub-Area-Wahl prüfen:** eine Sub-Area, `*` (Kürzel `REPO`); alle berührten Sub-Areas GF.

**Vorgelagert — offene Beobachtungen sichten:** nicht gesichtet beim Anlegen; der Planner sichtet beim Start.
