# Slice slice-v2-query-plus: `+` im Query eines V2-Dienstes nach einer Einstellung je Dienst

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-odata-v2-iam](../welle-odata-v2-iam.md), Punkt (d) der Entscheidung zur Toleranz (§5 dort).

**Bezug:** `LH-FA-17`, `LH-FA-08`, `LH-RB-01`

**Berührte Spec-Stellen:** `SPEC-162` Nr. 2 (`+` bleibt `+`; Version `4.0` unverändert) · `SPEC-110` Nr. 17 (Prüfung der Konfiguration je Version) · `SPEC-173` (Leser der Query V2) · `SPEC-175` Nr. 1 (Konfiguration je Dienst), Nr. 3 (Sätze je Version) · `SPEC-201` (Katalog der Schlüssel) · `SPEC-200` (Handbuch).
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

**Ziel:** Der Leser der Query eines Dienstes der Version `2.0` liest ein `+` in den Werten der Optionen nach einer Einstellung je Dienst (Vorgabe Leerzeichen, `literal` lässt `+` stehen), sichtbar am Binary im Modus `mock`; der Pfad, `%2B` und jeder Dienst der Version `4.0` bleiben unberührt, die Einstellung an einem Dienst der Version `4.0` ist `ODR-E2001`.

**Übernimmt:** Nr. 45 der [offenen Entscheidungen](../offene-entscheidungen.md) (Antwort des Users vom 2026-12-01; Träger bis dahin keiner).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Ein `+` im Pfad und `%2B` — die Antwort des Users nimmt sie aus.
- Der Match-Key der Modi `replay` und `hybrid` und das Schwärzen der Query bei der Aufzeichnung — sie hängen nicht an der Version (`SPEC-170` Nr. 6) und lesen die rohe Query; die Einstellung wirkt allein im Leser des Mock.
- Weitere Einstellungen je Dienst (`datetime_format`, `page_size`) — [`slice-v2-datetimeoffset`](slice-v2-datetimeoffset.md) und [`slice-v2-paging`](slice-v2-paging.md); dieser Slice legt den Mechanismus einer V2-Einstellung je Dienst an, die beiden nutzen ihn (§6).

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

- [ ] Konfiguration: Einzelschlüssel und Feld der `SERVICES_FILE` nach dem Vertrag (Vorschlag des Architect: `SERVICE_QUERY_PLUS`, `query_plus`, Werte `space` und `literal`); ein anderer Wert und die Einstellung an einem Dienst der Version `4.0` verhindern den Start (`ODR-E2001`, kein neuer Code).
- [ ] Leser V2: `+` in den Werten der Optionen nach der Einstellung, ohne Angabe Leerzeichen; Pfad, `%2B` und Version `4.0` unverändert (`LH-FA-17`, `LH-FA-08`); am Binary belegt (Rundlauf V2: `$filter` in der Schreibweise der Beispiele des Herstellers).
- [ ] Kapitel zu V2 im Handbuch und Kataloge nachgezogen (Schlüssel, Werte, Vorgabe, Folge im Betrieb: ein vorhandener Aufbau der Version `2.0` liest `+` danach als Leerzeichen).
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
| `src/bootstrap` (Konfiguration, Prüfung je Version, Weitergabe je Dienst) | update | Schlüssel, Feld, `ODR-E2001` (`SPEC-110` Nr. 17, `SPEC-175` Nr. 1) |
| `src/adapters/driven/odata/urlparserv2` (`dekodieren.go`, `query.go`) | update | `+` in den Werten der Optionen nach der Einstellung, Pfad unberührt (`SPEC-162` Nr. 2, `SPEC-173`) |
| Tests der Pakete, Rundlauf V2 und Referenzdienst V2 | update / neu | Happy, Boundary, Negative nach `LH-FA-17`; Beleg am Binary |
| `docs/user/benutzerhandbuch.md`, Kataloge der Spezifikation | update | Kapitel zu V2, Tabelle der Konfiguration |

**Leser des geänderten Verhaltens** (gesucht am Stand der Anlage nach `'+'`, `%2B` und `odata_version`, `main` `2dec3b07`; der Planner sucht beim Start neu): `urlparserv2/dekodieren.go` (dekodiert Namen und Werte der Query; ob der Pfad dieselbe Funktion nutzt, prüft der Architect), `urlparserv2/query.go`, `urlparserv2/filter.go` (ein `+` beginnt eine Zahl, `+5`), `urlparserv2/literal.go` (Vorzeichen des Exponenten); in Tests `urlparserv2/fl_lexik_test.go`, `fl_dienst_test.go`, `fl_literal_test.go`, `fl_menge_test.go`; unter `src/bootstrap` `konfig_version.go`, `lebenszyklus.go` (Felder je Dienst) und in Tests `konfig_version_test.go`, `version_anlage_test.go`, `wurzel_test.go`; `make katalog-check` (neuer Schlüssel); im Handbuch die Tabelle der Konfiguration und das Kapitel zu V2.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): der Trigger der [Welle](../welle-odata-v2-iam.md) (§2 dort, samt [`slice-metadata-xml-typen`](../in-progress/slice-metadata-xml-typen.md) in `done/`) ist eingetreten, und der Vertrag samt Raster liegt auf `main` (Architect: `SPEC-162` Nr. 2, `SPEC-110`, `SPEC-173`, `SPEC-175` Nr. 1 und 3).

**Marke und Schnitt:** Die Größenmarke setzt der Planner beim Start (`SPEC-128` Nr. 1); erwartet klein. Stellt die Formel die Schnittfrage, ist der Leser (allein `urlparserv2`) der Teil, der vor dem Code abgetrennt wird.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): der Mechanismus der Einstellung je Dienst verlangt einen Satz je Dienst statt je Version (§6) und die Marke ist vor dem Leser überschritten.
- `in-progress` → `open` (blockiert): eine Randform ohne Ort.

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

- **Mechanismus der Einstellung je Dienst:** die Sätze der Codecs stehen je Version, ohne Zustand (`SPEC-175` Nr. 3); eine Einstellung je Dienst am Leser verlangt einen Satz je Dienst oder ein Argument je Aufruf. Derselbe Mechanismus trägt `datetime_format` ([`slice-v2-datetimeoffset`](slice-v2-datetimeoffset.md)); `page_size` ([`slice-v2-paging`](slice-v2-paging.md)) wirkt im Mock, nicht im Codec. Dieser Slice ist der kleinste der drei und legt ihn zuerst an — **Ausgang:** offen; Architect (Vertrag, falls nötig ADR).
- **Vorgabe ändert ein Verhalten:** ohne Angabe liest ein vorhandener Aufbau der Version `2.0` `+` als Leerzeichen; ein Client, der `+` wörtlich meint und nicht kodiert, sieht eine andere Antwort (Folge im Betrieb, `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch`, 8×) — **Ausgang:** offen.
- `+` als Vorzeichen einer Zahl in `$filter` (`eq +5`, Exponent `1e+3`): mit der Vorgabe wird daraus ein Leerzeichen; ob die Grammatik das trägt oder die Schreibweise abweist, entscheidet der Vertrag — **Ausgang:** offen; Architect.
- Randformen (`AGENTS.md` §3.12, §3.16): das Raster schreibt der Architect vor dem ersten Code-Commit; Operationen: Konfiguration lesen (Schlüssel, Feld, beide), Query lesen; Argumentarten: Wert fehlend, leer, unbekannt, in anderer Schreibweise, an einem Dienst der Version `4.0`, Schlüssel und Feld zugleich; `+` im Namen und im Wert einer Option, in einer Option außerhalb (`ODR-E6006`), neben `%2B` und `%20`, im Pfad, im Literal in Anführungszeichen, im Schlüssel in Klammern — **Ausgang:** offen; Architect.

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

**Vorgelagert — offene Beobachtungen sichten:** Register am Tag der Anlage gesichtet (2026-12-01); der Planner zieht Treffer und Zähler beim Start nach. `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (8×) für die geänderte Vorgabe; `BEO-REPO/fehlertext-nennt-ort-und-wert-ohne-faenger` (2×) für `ODR-E2001`; `BEO-REPO/auswahl-statt-menge-der-konfiguration` (1×) für den Fänger über die Werte und Orte der Einstellung. Kein offener Eintrag verlangt vor diesem Slice einen eigenen Slice, keiner erreicht durch ihn 3×.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
