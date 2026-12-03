# Slice slice-v2-paging: serverseitiges Blättern im Mock der Version 2.0

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-odata-v2-iam](../welle-odata-v2-iam.md), Punkt 3 des Auftrags, Teil 2.

**Bezug:** `LH-FA-17`, `LH-FA-12`, `LH-QA-02`, `LH-QA-05`, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-170` Nr. 2, 3 · `SPEC-175` (Satz je Dienst) · `SPEC-195`, `SPEC-196` (Collection im Mock) · `SPEC-110` (Konfiguration) und die Tabelle der Defaults · `SPEC-201` (Kataloge) · `LH-FA-17.a`.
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

**Ziel:** Ein V2-Dienst mit gesetzter Seitengröße liefert eine Collection im Modus `mock` in Seiten mit `__next`; wer dem Link folgt, bis er fehlt, erhält jede Entity genau einmal; die Option `customPageSize` (1 bis 1000, je Anfrage; sie ersetzt die Seitengröße des Dienstes, auch nach oben) wählt die Seitengröße der Anfrage, ein Wert darüber oder unter 1 ist ein Fehler (`LH-FA-17` Zusage d; Bedarf von open-iam, Schritt 2 der Reihenfolge nach Bedarf).

**Übernimmt** (Geber [`slice-v2-paging-bausteine`](slice-v2-paging-bausteine.md), `AGENTS.md` §3.13): Einhängen von `$skiptoken`, Setzen des Folge-Links, Seitengröße, Handbuch. Die Pflichten, die der Vertrag des Gebers dem Aufrufer stellt, führt der Architect vor dem Code hier mit ihren Nummern.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Leser und Schreiber selbst — [`slice-v2-paging-bausteine`](slice-v2-paging-bausteine.md).
- `@odata.nextLink` für Version `4.0` — Out-of-Scope der Welle.
- `paging=cursor` und `paging=snapshot` samt Kopf `X-SF-Paging` — Zusage (`LH-FA-17` d) und [`slice-v2-paging-modi`](slice-v2-paging-modi.md), das diesen Slice in `done/` braucht (W7 ist entschieden, §6); dieser Slice trägt allein das Blättern ohne `paging` (Modus `offset`) und `customPageSize`.
- Blättern innerhalb eingebetteter Collections — Out-of-Scope der Welle.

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

- [ ] Konfiguration der Seitengröße je Dienst nach dem Vertrag; ungültige Werte und die Einstellung an einem Dienst der Version `4.0` verhindern den Start (`ODR-E2001`), ohne Wert gilt die Vorgabe 1000 (W4, §6).
- [ ] Mock: Seiten zusammen mit `$filter`, `$orderby`, `$top`, `$skip`, `$select` und `$inlinecount`; `__next` absolut aus der öffentlichen Basis-URL; vollständig, ohne Doppel und wiederholbar (`LH-QA-02`), am Binary belegt.
- [ ] Kapitel zu V2 im Handbuch und Kataloge nachgezogen (Schlüssel, Verhalten, Folge nach Reset).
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
| `src/hexagon/services/mock` | update | Seiten und Folge-Link, ohne Verzweigung nach der Version |
| `src/bootstrap` (Konfiguration, Wahl je Dienst) | update | Schlüssel und Weitergabe |
| Rundlauf V2 und Referenzdienst V2 | update | Beleg am Binary |
| `docs/user/benutzerhandbuch.md` und Kataloge der Spezifikation | update | Schlüssel und Kapitel |

**Leser des geänderten Verhaltens** (am Stand der Anlage; der Planner sucht beim Start neu): `src/hexagon/services/mock/lesen.go` (Collection), die Tests der Konfiguration und der Wahl je Version unter `src/bootstrap`, `make katalog-check` (neuer Schlüssel), die Aussagen zu `$skiptoken` im Handbuch.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): [welle-odata-v2](../done/welle-odata-v2.md), [`slice-metadata-xml-typen`](../done/slice-metadata-xml-typen.md) (Trigger der [Welle](../welle-odata-v2-iam.md)) und `slice-v2-paging-bausteine` liegen in `done/`, W4 (§6) ist beantwortet und der Vertrag liegt auf `main`.

**Marke und Schnitt:** Die Größenmarke setzt der Planner beim Start (`SPEC-128` Nr. 1). Geprüft am 2026-12-01 nach der Antwort zu W4 (Schlüssel je Dienst, Vorgabe 1000): die Marke ist noch nicht gesetzt; der Block beim Start nennt die Pfade des Schlüssels unter `src/bootstrap` (den Mechanismus der Einstellung je Dienst legte [`slice-v2-query-plus`](../done/slice-v2-query-plus.md) an, [Welle](../welle-odata-v2-iam.md) §5; dieser Slice nutzt ihn und legt keinen an). Stellt die Formel die Schnittfrage, ist die Konfiguration (Liefer-Punkt 1) der Teil, der vor dem Code abgetrennt wird.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): die Marke ist vor dem Mock-Teil überschritten.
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

- **W4, Seitengröße:** woher sie kommt (Schlüssel je Dienst oder global, Feld der `SERVICES_FILE`), Name, Grenzen und Vorgabe. **Vorschlag** des Planners: Schlüssel je Dienst, Vorgabe aus (kein Blättern), keine vom Client gewählte Größe — **Ausgang:** beantwortet, User 2026-12-01 (Toleranz, [Welle](../welle-odata-v2-iam.md) §5): je Dienst einstellbar, Vorgabe 1000 nach dem Handbuch von SAP (Wahl (b) unten mit Einstellung). Vorschlag des Architect für den Vertrag: Einzelschlüssel `SERVICE_PAGE_SIZE`, Feld `page_size` der `SERVICES_FILE`, eine ganze Zahl ab 1; Obergrenze und ein Wert für „kein Blättern“ legt der Vertrag fest; ein anderer Wert und die Einstellung an einem Dienst der Version `4.0` sind `ODR-E2001` (kein neuer Code). Folge im Betrieb: ein vorhandener Aufbau mit Version `2.0` blättert danach ab 1000 Entities (Handbuch).
- **W4, Änderung des Vorschlags** (`2026-12-01-sap-handbuch-odata-v2-abgleich`; gelesen, nicht gemessen): Vorgabe und Maximum des Dienstes sind 1000 mit `__next`, `$top` höchstens 1000, `customPageSize` ändert die Seite. Der Vorschlag „Vorgabe aus“ weicht davon ab: ein Client sähe am Mock keinen Folge-Link, wo der Dienst einen liefert. Zur Wahl stehen (a) Vorgabe aus, wie vorgeschlagen, mit dem Wert 1000 als Rat im Handbuch, (b) Vorgabe 1000 für Version `2.0` ohne Konfiguration, eine Änderung des Verhaltens vorhandener Aufbauten — **Ausgang:** beantwortet mit W4 oben (Vorgabe 1000, je Dienst einstellbar); `customPageSize` gehört nicht zur Entscheidung und bleibt beim Vertrag (Architect).
- **W7, `paging=cursor` und `paging=snapshot`:** der Hersteller empfiehlt sie Integrationen; mit der Abweisung erreichte ein Connector, der dem folgt, `__next` nie. Zur Wahl stehen (a) abweisen, wie vorgeschlagen, (b) beide Werte annehmen und wie das eigene Blättern behandeln, ohne die Zusagen einer Momentaufnahme oder eines Cursors, mit der Folge im Handbuch. Der Planner neigt zu (b), sofern die Seitengröße gesetzt ist. Zum Vertrag gehören dann: `__next` trägt ein undurchsichtiges `$skiptoken` und die übrigen Optionen, `snapshot` verträgt sich nicht mit `$top` und `$skip`, `cursor` nicht mit `$orderby`, Kopfzeile `X-SF-Paging` — **Ausgang:** offen; der User, Architect.
- Eine Reihenfolge ohne `$orderby`, die zwischen zwei Seiten wechselt, verlöre oder verdoppelte Entities — **Ausgang:** offen.
- Eine Änderung des Bestands zwischen zwei Seiten (Reset, Restore) — **Ausgang:** offen.
- Eine Folge im Betrieb fehlt im Handbuch (`BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch`) — **Ausgang:** offen.
- Randformen (`AGENTS.md` §3.12, §3.16): das Raster schreibt der Architect vor dem ersten Code-Commit; Operationen: konfigurieren, Collection lesen, Folgeseite lesen, `/$count`, Einzel-Entity; Argumentarten: Seitengröße fehlend, `0`, negativ, zu groß; leeres Ergebnis; `$top` kleiner, gleich, größer als die Seite; Modus je Betriebsart — **Ausgang:** offen; Architect.
- **Lastenheft 1.1.0 (Owner, 2026-12-03, `LH-FA-17` Zusage d und Happy Path d, Negative d):** `paging=cursor` und `paging=snapshot` werden angenommen und bedient; ein Plan, der sie abweist (W7, Vorschlag), ist überholt. Offen bleiben die Form des Folgeverweises und der Token (Empfehlung in W7 von [welle-odata-v2-iam](../welle-odata-v2-iam.md) §5) und das Verhalten bei fremdem oder abgelaufenem Token — **Ausgang:** offen; Architect (Vertrag), User (Bestätigung); der Planner schneidet den Slice vor dem Start neu (§1, §2, §3 nachziehen).

- **Bedarf von open-iam (Architect, 2026-12-03; Beleg `/Development/open-iam/spec/specification.md` SPEC-505 Nr. 5, SF-E2E-003):** der Slice rückt in der Reihenfolge nach Bedarf auf Schritt 2 (nach `slice-v2-filter-in`). **Entschieden:** W4, `customPageSize` bis 1000 (Option ohne `$`, Teil von `slice-v2-paging`, ungültiger Wert ist ein Fehler); `__next` ist absolut aus der öffentlichen Basis-URL und trägt alle Optionen der Anfrage (der Connector folgt ihm „unverändert“, ein Verweis außerhalb des eigenen Hosts verwirft das Ergebnis); `$top` und `$skip` bleiben unterstützt (der Bedarf verbietet dem Connector sie, nicht dem Mock). **Zurückgestellt:** die Sonderfälle zu `$top` kleiner als die Seite im Raster bleiben Architect; die Zeile *Lastenheft 1.1.0* oben ist mit W7 beantwortet (annehmen und bedienen: [`slice-v2-paging-modi`](slice-v2-paging-modi.md)) — **Ausgang:** entschieden (Architect), der Planner zieht §1 bis §3 beim Start nach.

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

**Vorgelagert — offene Beobachtungen sichten:** Register am Tag der Anlage gesichtet (2026-12-01); der Planner zieht Treffer und Zähler beim Start nach. `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (7×), `BEO-REPO/auswahl-statt-menge-der-konfiguration` (1×) für Schlüssel je Dienst, `BEO-REPO/antwort-des-owners-auf-weniger-faelle-als-der-vertrag-traegt` (3×) für W4. Kein offener Eintrag verlangt vor diesem Slice einen eigenen Slice.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
