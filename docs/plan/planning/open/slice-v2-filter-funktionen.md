# Slice slice-v2-filter-funktionen: `$filter` der Version 2.0 liest die Zeichenketten-Funktionen

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-odata-v2-iam](../welle-odata-v2-iam.md), Punkt 2 des Auftrags, Teil 2.

**Bezug:** `LH-FA-17`, `LH-QA-05`, `LH-QA-04`, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-170` Nr. 2, 3 · `SPEC-173` Nr. 5 · `SPEC-174` Nr. 2 · `LH-FA-17.a` · `ARC-011`.
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie.

**Verantwortlich:** —

**Autor:** pt9912. **Datum:** 2026-12-01.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Ein Client filtert im Modus `mock` eines V2-Dienstes mit den entschiedenen Funktionen; jede andere Funktion bleibt der Kompatibilitätsfehler `ODR-E6006` mit der Ursache `filter`.

**Übernimmt** (Geber [`slice-v2-filter-funktionen-modell`](../in-progress/slice-v2-filter-funktionen-modell.md), `AGENTS.md` §3.13): den Leser, der die Funktionsknoten liefert, die Wirkung am Binary und das Handbuch; dazu zwei Sendungen der Closure des Gebers (Planner, 2026-12-02): die Probe von `LH-QA-04` am gebauten Binary (Funktion über einer redigierten Property am Mock der Version `2.0` ergibt `ODR-E9001`, `SPEC-196` Nr. 4 e; beim Geber nur unterhalb des Binary belegt, Verifikation V-2) und im Handbuch die ungeprüften Annahmen über den fremden Dienst (`SPEC-191` *Ungeprüft*, Negativ N1 des Gebers). Die Pflichten, die der Vertrag des Gebers dem Aufrufer stellt, führt der Architect vor dem Code hier mit ihren Nummern.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Knoten, Typprüfung, Interpreter — [`slice-v2-filter-funktionen-modell`](../in-progress/slice-v2-filter-funktionen-modell.md); findet dieser Slice dort einen Fehler, hält er an.
- Funktionen für Version `4.0` und in `$orderby` — Out-of-Scope der Welle.
- Literale von `Edm.DateTimeOffset` — [`slice-v2-datetimeoffset`](slice-v2-datetimeoffset.md).

**Keine Mindestzahl.** Ein Slice mit *einem* echten Ausschluss ist besser als
einer mit vier erfundenen; die vier Klassen sind ein Suchraster, keine
Ausfüll-Liste. Suchreihenfolge: Was übernimmt ein **Folge-Slice** (mit
Kennung — und die Kennung muss den Punkt auch annehmen)? Was bleibt als
**Bestand** bewusst stehen (mit Begründung)? Was wäre ein **anderer Vorgang**?
Welche **Schicht** rührt der Slice nicht an?

Was hier steht, ist die Grenze, an der ein wachsender Slice sich messen lässt:
Wer später etwas mitnimmt, das hier ausgeschlossen war, hat den Plan
**geändert**, nicht nur ergänzt.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst — die
Gate-Läufe und die fünf Closure-Pflichten darunter zählen nicht mit.

- [ ] Der Leser V2 liefert die Funktionen der Menge an jeder Stelle des Ausdrucks (verschachtelt, mit `and`, `or`, `not`); jede andere bleibt `filter` (`LH-FA-17` Negative), Fehlformen und Rang nach dem Vertrag (`LH-QA-05`).
- [ ] Am Binary belegt: der Rundlauf V2 filtert mit jeder Funktion der Menge die erwartete Menge; eine Funktion über einer redigierten Property ergibt am Mock `ODR-E9001` (`LH-QA-04`; Sendung von `slice-v2-filter-funktionen-modell`).
- [ ] Kapitel zu V2 im Handbuch nachgezogen (Funktionen im Umfang und außerhalb, die ungeprüften Annahmen von `SPEC-191` *Ungeprüft*; Sendung N1 von `slice-v2-filter-funktionen-modell`).
- [ ] `make gates` grün.
- [ ] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register (`../observations/`) fortgeschrieben — neues Verzeichnis `BEO-<KUERZEL>/<slug>/` oder eine weitere Datei in dessen `evidence/`; **kein Zaehler wird gesetzt**, er folgt aus den Dateien. Keine Beobachtung angefallen ist ebenfalls eine Antwort und wird in §7 notiert.
- [ ] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [ ] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen — im Repo **ohne** Wellen-Betrieb hier geprüft, im Repo **mit** Wellen von der nächsten Welle-Closure (auch für Slices ohne Wellen-Zugehörigkeit).

## 3. Plan (vor Code)

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8,
nicht die Antwort: Pfad-Berührung ist nicht hinreichend, und eine
Aussagen-Berührung steht hier gar nicht.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/adapters/driven/odata/urlparserv2` (Filter) | update | Grammatik der Funktionen (`LH-FA-17`) |
| Rundlauf V2 und Referenzdienst V2 | update | Beleg am Binary |
| `docs/user/benutzerhandbuch.md` | update | Kapitel zu V2 |

**Leser des geänderten Verhaltens** (gesucht am Stand der Anlage nach `substringof`; der Planner sucht beim Start neu, auch im dann gemergten Rundlauf V2): `urlparserv2/fl_echt_test.go`, `urlparserv2/fl_konstrukte_test.go` (führt alle Funktionsnamen), `urlparserv2/fl_generator_test.go`, `src/bootstrap/version_wahl_test.go` (`substringof` als Beispiel außerhalb des Umfangs); `urlparser/filter_lexik_test.go` gehört zu Version `4.0` und bleibt.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): [welle-odata-v2](../done/welle-odata-v2.md), [`slice-metadata-xml-typen`](../done/slice-metadata-xml-typen.md) (Trigger der [Welle](../welle-odata-v2-iam.md)) und `slice-v2-filter-funktionen-modell` liegen in `done/`, der Vertrag der Grammatik liegt auf `main`.

**Marke:** setzt der Planner beim Start (`SPEC-128` Nr. 1).

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): die Formel stellt beim Start die Schnittfrage.
- `in-progress` → `open` (blockiert): eine Randform ohne Ort oder ein Fehler in den Bausteinen des Gebers.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

DoD vollständig, Review und Verifikation ohne offenes HIGH oder MEDIUM, `make gates` grün, und die Closure-Notiz mit Lerneintrag liegt in §7.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- Bestehende Fänger führen die Funktionen als außerhalb; sie ändern sich allein für die entschiedene Menge und bleiben für den Rest scharf (§3, Leser) — **Ausgang:** offen.
- Eine Folge im Betrieb fehlt im Handbuch (`BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch`) — **Ausgang:** offen.
- Randformen (`AGENTS.md` §3.12, §3.16): das Raster schreibt der Architect vor dem ersten Code-Commit; Operationen: Aufruf lesen je Funktion; Argumentarten: Leerraum, Klammern, Schreibweise des Namens, Verschachtelung, Tiefe und Länge, Syntaxfehler hinter der Funktion (`SPEC-173` Nr. 5, *Rangfolge im Ausdruck*) — **Ausgang:** offen; Architect.

## 7. Closure-Notiz

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Das Beobachtungs-Register (vorhandene `BEO-<KUERZEL>/<slug>` **zitieren** statt neu
formulieren — sonst zählt das Register zwei Namen getrennt) ·
`grundlagen-traceability.md` §Herkunfts-Anker für Steering-Loop-Regeln (das
Feld `liegt in` steht **nur**, wenn mit diesem Slice wirklich etwas verkörpert
wurde; Feld und Zielort auf **einer** Zeile, Sektionsangabe innerhalb der
Backticks). Ging der Gegenstand an einen anderen Slice oder entfiel er, trägt
diese Sektion die Zeile `Gegenstand:` mit Kennung oder Grund und jedes Risiko
aus §6 seinen Ausgang; die Liefer-Punkte der DoD bleiben leer
(`modul-05-planning-harness.md` §Ein Slice, dessen Gegenstand ein anderer
übernimmt).

*Wird bei der Closure gefüllt.*

## 8. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung — dort die **zwei vorgelagerten
Schritte** (sie stehen in jedem Slice-Plan, unabhängig von Modus und
Slice-Typ) und die **vier Pflichtkriterien** (Konventionen-Dichte ·
Phase-Reife · Evidenz-/Diskrepanz-Risiko · Reconciliation-Aufwand), vier und
nicht mehr.

**Der Abschnitt selbst entfällt nie.** Die zwei vorgelagerten Prüfungen laufen
in **jedem** Slice-Plan — sie hängen weder am Modus noch am Slice-Typ. Bedingt
ist allein der Modus-Begründungsblock am Ende; deshalb nennt der Titel beide
Hälften.

**Vorgelagert — Sub-Area-Wahl prüfen:** Berührt ist allein der Default `*` aus der Modus-Deklaration in `harness/conventions.md`; es gibt keine feinere Sub-Area, die zu prüfen wäre.

**Vorgelagert — offene Beobachtungen sichten:** Register am Tag der Anlage gesichtet (2026-12-01); der Planner zieht Treffer und Zähler beim Start nach. `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (7×), `BEO-REPO/regel-in-zwei-adaptern-ohne-sensor` (1×), `BEO-REPO/fehlertext-nennt-ort-und-wert-ohne-faenger` (2×). Kein offener Eintrag verlangt vor diesem Slice einen eigenen Slice.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
