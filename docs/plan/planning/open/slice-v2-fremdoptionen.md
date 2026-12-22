# Slice slice-v2-fremdoptionen: Optionen ohne `$`, die das Ergebnis ändern würden, abweisen

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-odata-v2-iam](../welle-odata-v2-iam.md), Punkt 4 des Auftrags.

**Bezug:** `LH-FA-17`, `LH-QA-05`, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-173` Nr. 11 (Menge der verarbeiteten Namen, Abweisung jedes anderen Namens ohne `$`, Einhängestelle `WithFremdoptionen()`; der Vertrag entscheidet W5 (a), (b), (c) mit der Menge `asOfDate`, `fromDate`, `toDate`, `customPageSize`, `paging`, dazu Namen mit `sap-` und Aliase ohne Wirkung) · `SPEC-177` Nr. 1, `SPEC-178` Nr. 1 (Werte der fünf Namen) · `SPEC-170` Nr. 2, 3 · `SPEC-173` Nr. 4 · `SPEC-174` Nr. 2, 4 · `SPEC-162` Nr. 3 e (Regel der Version `4.0` und ihre Begründung) · `LH-FA-17.a` · `ARC-011`.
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

**Ziel:** Ein V2-Dienst im Modus `mock` verarbeitet die fünf dokumentierten Optionen ohne `$` nach `SPEC-173` Nr. 11. Namen mit Präfix `sap-` und Parameter-Aliase bleiben ohne Wirkung. Alle anderen Namen ohne `$` ergeben `ODR-E6006`.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Die Wirkung von `asOfDate`, `fromDate`, `toDate` ([`slice-v2-zeitscheiben`](slice-v2-zeitscheiben.md)), von `paging` ([`slice-v2-paging-modi`](slice-v2-paging-modi.md)) und `customPageSize` ([`slice-v2-paging`](../in-progress/slice-v2-paging.md)) — Zusagen `LH-FA-17` d und e, Bedarf von open-iam; dieser Slice weist fremde Namen nach `SPEC-173` Nr. 11 c ab (`recordStatus`, `versionId`, `filterParentDate` und Unbekanntes).
- Dienste der Version `4.0` — ihre Lesart von Optionen ohne `$` bleibt nach W5 bestehen.
- Record, Replay und Import — die Aufzeichnung und der Match-Key führen die Query unverändert, und der Import liest den URL-Leser nie.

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

- [ ] Der Leser V2 weist jeden Namen der entschiedenen Menge in jeder Schreibweise nach dem Vertrag ab (`LH-FA-17` Negative, `LH-RB-01`), Rang zu anderen Fehlern nach `SPEC-174`; Namen mit Präfix `sap-` und Parameter-Aliase bleiben ohne Wirkung.
- [ ] Am Binary belegt: `asOfDate` am V2-Mock ergibt `501` mit `ODR-E6006`; dieselbe Anfrage an Version `4.0` und im Replay verhält sich wie vorher.
- [ ] Kapitel zu V2 im Handbuch nennt die Namen und die Abweichung zur Version `4.0`.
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
| `src/adapters/driven/odata/urlparserv2` | update | Klasse der abgewiesenen Namen, Ausnahmen für Präfix `sap-` und Aliase, Name bytegleich nach Dekodierung |
| Rundlauf V2 | update | Beleg am Binary |
| `docs/user/benutzerhandbuch.md` | update | Kapitel zu V2 |

**Leser des geänderten Verhaltens** (gesucht am Stand der Anlage nach `sap-client` und `Sonstige`; der Planner sucht beim Start neu): `urlparserv2/query.go`, `urlparserv2/query_test.go`, `urlparserv2/orakel_test.go`; das Handbuch führt für Version `4.0` den Satz „Parameter ohne `$`, etwa `sap-client`, bleiben ohne Wirkung“, der für V2 eine Einschränkung braucht; die Tests zu `sap-client` unter `urlparser`, `baselineimport` und `tests/integration` gehören zu Version `4.0` und zum Import und bleiben.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): [welle-odata-v2](../done/welle-odata-v2.md) und [`slice-metadata-xml-typen`](../done/slice-metadata-xml-typen.md) (Trigger der [Welle](../welle-odata-v2-iam.md)) liegen in `done/`, W5 (§6) ist beantwortet und der Vertrag liegt auf `main`.

**Marke:** setzt der Planner beim Start (`SPEC-128` Nr. 1).

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): die Antwort zu W5 verlangt eine Konfiguration oder eine Änderung an Version `4.0`; dann schneidet der Planner neu.
- `in-progress` → `open` (blockiert): die Antwort zu W5 verlangt eine Änderung des Lastenhefts, die nicht vorliegt.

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

- **W5 (a), Menge:** geschlossene Liste (`asOfDate`, `fromDate`, `toDate`, `paging` mit jedem Wert), alle Namen außer einer Erlaubnisliste, oder konfigurierbar? **Vorschlag** des Planners: die geschlossene Liste; eine Abweisung aller Namen träfe `sap-client` und andere Parameter, die V2-Clients mitsenden. Dazu: Groß- und Kleinschreibung, leerer Wert, `$metadata` und `/$count` — **Ausgang:** offen; der User (Menge), Architect (Randformen).
- **W5 (a), Änderung des Vorschlags** (`2026-12-01-sap-handbuch-odata-v2-abgleich`; gelesen, nicht gemessen): (1) `paging` verlässt die vorgeschlagene Liste, bis W7 ([`slice-v2-paging`](../in-progress/slice-v2-paging.md) §6) beantwortet ist: der Hersteller empfiehlt Integrationen `paging=cursor` und `paging=snapshot`. (2) Ergebnisändernd und im Vorschlag nicht genannt sind `recordStatus`, `versionId`, `filterParentDate` und `customPageSize` (dieser hängt an W4). (3) Beispiele schreiben die Datumsparameter auch mit `$` (`$asOfDate`, `$fromDate`); ein unbekannter Name mit `$` ist heute ein ungültiger Name und nicht `ODR-E6006`. Zu den Parametern an Schreibzugriffen: S11 in [welle-odata-v2-schreiben](../welle-odata-v2-schreiben.md) — **Ausgang:** offen; der User (Menge), Architect.
- **W5 (b), Version `4.0`:** gilt das Abweisen auch dort? **Vorschlag** des Planners: nein; Version `4.0` ist Muss-Umfang, das Handbuch sagt das Ignorieren zu, und die Welle schließt Änderungen dort aus. Folge: ein Dienst der Version `4.0` ignoriert `asOfDate` weiter still — **Ausgang:** offen; der User, in derselben Frage wie (a), mit beiden Versionen genannt.
- **W5 (c), vertragsgemäß:** ein Name ohne `$` ist in OData eine herstellerspezifische Option, deren Bedeutung der Dienst bestimmt. `SPEC-162` Nr. 3 e begründet das Ignorieren mit „OData: Server ignorieren sie“; der Architect prüft am Standard, ob ein V2-Dienst abweisen darf, und fasst die Begründung entsprechend. Lastenheft: **Lesart** des Planners: gedeckt durch `LH-FA-17` Negative und `LH-RB-01` (still ignoriert erscheint die Einschränkung als unterstützt), keine Änderung; `LH-FA-17` Out-of-Scope schließt allein die Zusage der Kompatibilität aus. Hält der Architect die Option für keine „V2-Eigenschaft“, geht die Frage an den User. Ob eine ADR nötig ist, entscheidet der Architect (Planner: Regel der Spezifikation, keine ADR) — **Ausgang:** offen; Architect.
- Ein aufgezeichneter Abruf mit `asOfDate` wird beim Import als Beobachtung übernommen (kein Vollständigkeitsnachweis, `LH-FA-18.a`); widersprechen seine Werte dem heutigen Stand desselben Schlüssels, scheitert der Import (`ODR-E6101`). Für Daten mit Gültigkeitszeitraum ist das erreichbar und nicht Teil dieses Slice — **Ausgang:** offen; Planner, bei der Closure als Frage an den User.
- Randformen (`AGENTS.md` §3.12, §3.16): das Raster schreibt der Architect vor dem ersten Code-Commit; Operationen: Query lesen je Ressource; Argumentarten: Name in anderer Schreibweise oder kodiert, ohne `=`, leerer Wert, doppelt, zusammen mit ungültiger oder anderer nicht unterstützter Option — **Ausgang:** offen; Architect.
- **Lastenheft 1.1.0 (Owner, 2026-12-03, `LH-FA-17` Zusage e und Happy Path e, Boundary e, Negative e):** Optionen ohne `$`, die der dokumentierte Umfang nennt (`asOfDate`, `fromDate`, `toDate` und weitere), werden **verarbeitet**, nicht allein abgewiesen; nur eine nicht genannte Option, die das Ergebnis ändern würde, ist ein Kompatibilitätsfehler. Dieser Slice plante allein das Abweisen; die Verarbeitung (Wirkung je Name auf die Datenbasis des Mock, Import nach `LH-FA-18.a`) ist Umfang, den der Planner neu schneidet — **Ausgang:** offen; User (Menge und Wirkung je Name, Empfehlung in W5 von [welle-odata-v2-iam](../welle-odata-v2-iam.md) §5), Architect (Vertrag).

- **Bedarf von open-iam (Architect, 2026-12-03):** **W5 entschieden:** die Menge der verarbeiteten Namen ist `asOfDate`, `fromDate`, `toDate`, `customPageSize`, `paging` (Beleg SPEC-505 Nr. 5, 6); Namen mit Präfix `sap-` und Parameter-Aliase bleiben ohne Wirkung; jeder andere Name ohne `$` ist `ODR-E6006` (Negative e). Der Ausgang oben „asOfDate am V2-Mock ergibt `501`“ gilt damit nur noch bis [`slice-v2-zeitscheiben`](slice-v2-zeitscheiben.md); der Start dieses Slice folgt auf `slice-v2-zeitscheiben` und `slice-v2-paging-modi` in `done/` (derselbe Leser, die Menge ist erst dann bekannt) — **Ausgang:** entschieden (Architect); der Planner zieht §1, §2, Start und Test-Bezug beim Start nach.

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

**Vorgelagert — offene Beobachtungen sichten:** Register am Tag der Anlage gesichtet (2026-12-01); der Planner zieht Treffer und Zähler beim Start nach. `BEO-REPO/antwort-des-owners-auf-weniger-faelle-als-der-vertrag-traegt` (3×) für W5: die Frage nennt Namen, Versionen und Betriebsarten; `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (7×). Kein offener Eintrag verlangt vor diesem Slice einen eigenen Slice.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
