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

**Berührte Spec-Stellen:** `SPEC-177` Nr. 2, 4, 7 (soweit `offset`), 9 und 10 (Folge-Link, Modus `offset`, Token, Ressourcen, Seitengröße) · `SPEC-173` Nr. 10 e und 12 (rohe Query und letzter `$skiptoken`) · `SPEC-179` (Schlüssel `SERVICE_PAGE_SIZE`, Tabelle der Defaults) · `SPEC-110` Nr. 18 (Muster der Einstellung je Service) · `SPEC-174` Nr. 3 (`option` vom Mock) · `SPEC-170` Nr. 2, 3 · `SPEC-175` (Satz je Dienst) · `SPEC-195`, `SPEC-196` (Collection im Mock) · `SPEC-201` (Kataloge) · `LH-FA-17.a`.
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

**Übernimmt** (Geber [`slice-v2-paging-bausteine`](../in-progress/slice-v2-paging-bausteine.md), `AGENTS.md` §3.13): Einhängen von `$skiptoken`, Setzen des Folge-Links, Seitengröße, Handbuch. Die Pflichten, die der Vertrag des Gebers dem Aufrufer stellt, führt der Architect vor dem Code hier mit ihren Nummern.

**Folge-Link an der Query-Grenze** (F-8, Review zu `slice-v2-paging-bausteine`). Der V2-Mock liefert einen direkt aufrufbaren `__next` auch nach einer Abfrage mit 32768 rohen Query-Bytes und 64 nichtleeren Segmenten. `SPEC-173` Nr. 12 bindet das Zusatzbudget an das letzte `$skiptoken` in der vom Mock ausgegebenen Form. `SPEC-177` Nr. 2 bindet den Schreiber an diese Form.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Grammatik der drei Blätteroptionen und Ausgabe des JSON-Felds `__next` — [`slice-v2-paging-bausteine`](../in-progress/slice-v2-paging-bausteine.md). Die Prüfung des zusätzlichen Budgets der Folgeseite gehört hierher.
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
- [ ] Mock: Seiten zusammen mit `$filter`, `$orderby`, `$top`, `$skip`, `$select` und `$inlinecount`; `__next` absolut aus der öffentlichen Basis-URL; vollständig, ohne Doppel und wiederholbar (`LH-QA-02`), am Binary belegt. Der unverändert aufgerufene Folge-Link funktioniert auch an der Byte- und Segmentgrenze der Ausgangsabfrage (`SPEC-173` Nr. 12).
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
| `src/adapters/driven/odata/urlparserv2` | update | Gesamtform der Anfrage für Folgeseiten prüfen (`SPEC-173` Nr. 12) |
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

- **W4, Seitengröße:** woher sie kommt (Schlüssel je Dienst oder global, Feld der `SERVICES_FILE`), Name, Grenzen und Vorgabe. **Vorschlag** des Planners: Schlüssel je Dienst, Vorgabe aus (kein Blättern), keine vom Client gewählte Größe — **Ausgang:** beantwortet, User 2026-12-01 (Toleranz, [Welle](../welle-odata-v2-iam.md) §5): je Dienst einstellbar, Vorgabe 1000 nach dem Handbuch von SAP (Wahl (b) unten mit Einstellung). Vertrag des Architect (`SPEC-177` Nr. 10, `SPEC-179`): Einzelschlüssel `SERVICE_PAGE_SIZE`, Feld `page_size` der `SERVICES_FILE`, eine ganze Zahl von 1 bis 1000; einen Wert für „kein Blättern“ gibt es nicht (Vorgabe und Obergrenze sind 1000, wie beim Hersteller); ein anderer Wert und die Einstellung an einem Dienst der Version `4.0` sind `ODR-E2001` (kein neuer Code). Folge im Betrieb: ein vorhandener Aufbau mit Version `2.0` blättert danach ab 1000 Entities (Handbuch).
- **W4, Änderung des Vorschlags** (`2026-12-01-sap-handbuch-odata-v2-abgleich`; gelesen, nicht gemessen): Vorgabe und Maximum des Dienstes sind 1000 mit `__next`, `$top` höchstens 1000, `customPageSize` ändert die Seite. Der Vorschlag „Vorgabe aus“ weicht davon ab: ein Client sähe am Mock keinen Folge-Link, wo der Dienst einen liefert. Zur Wahl stehen (a) Vorgabe aus, wie vorgeschlagen, mit dem Wert 1000 als Rat im Handbuch, (b) Vorgabe 1000 für Version `2.0` ohne Konfiguration, eine Änderung des Verhaltens vorhandener Aufbauten — **Ausgang:** beantwortet mit W4 oben (Vorgabe 1000, je Dienst einstellbar); `customPageSize` gehört nicht zur Entscheidung und bleibt beim Vertrag (Architect).
- **W7, `paging=cursor` und `paging=snapshot`:** der Hersteller empfiehlt sie Integrationen; mit der Abweisung erreichte ein Connector, der dem folgt, `__next` nie — **Ausgang:** entschieden (Owner, Lastenheft 1.1.0 und 1.2.0: annehmen und bedienen; Vertrag `SPEC-177` Nr. 5, 6, 8, Träger [`slice-v2-paging-modi`](slice-v2-paging-modi.md)); Abweisung ist überholt.
- Eine Reihenfolge ohne `$orderby`, die zwischen zwei Seiten wechselt, verlöre oder verdoppelte Entities — **Ausgang:** entfallen: die Ordnung ist total und nach dem Schlüssel (`SPEC-191` Nr. 3 d, `SPEC-177` Nr. 4); der Fänger ist der Test mit gemischter Reihenfolge der Eingabe.
- Eine Änderung des Bestands zwischen zwei Seiten (Reset, Restore, Schreiben) — **Ausgang:** entschieden (Architect, 2026-12-03): `offset` liest je Seite neu und kann eine Entity doppelt oder gar nicht liefern; das ist eine *Folge im Betrieb* des Modus ohne Zustand (`SPEC-177` Nr. 4), `snapshot` und `cursor` sind der Weg dagegen ([`slice-v2-paging-modi`](slice-v2-paging-modi.md)); das Handbuch nennt es.
- Eine Folge im Betrieb fehlt im Handbuch (`BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch`) — **Ausgang:** offen.
- **F-8, Query-Grenze beim Folge-Link** — **Ausgang:** entschieden (Architect, `SPEC-173` Nr. 12 und `SPEC-177` Nr. 2). Eine Erhöhung des gemeinsamen Budgets würde auch Erstabfragen betreffen und ein Kunde könnte erneut eine Query ohne Platz für den Folgeverweis senden. Das separate Budget gilt für das letzte rohe `$skiptoken` in Ausgabeform. Das Raster führt die beiden unabhängigen Grenzen sowie die Rangfolge.
- **Lastenheft 1.1.0 (Owner, 2026-12-03, `LH-FA-17` Zusage d und Happy Path d, Negative d):** `paging=cursor` und `paging=snapshot` werden angenommen und bedient; ein Plan, der sie abweist (W7, Vorschlag), ist überholt. Form des Folgeverweises und Token, Verhalten bei fremdem oder abgelaufenem Token — **Ausgang:** entschieden (Architect, 2026-12-03): `SPEC-177` Nr. 2 und 7 (Link absolut mit allen Optionen und `$skiptoken` zuletzt; jedes fremde oder verfallene Token ist `ODR-E6005`, `400`, kein neuer Code); die Bestätigung des Owners ersetzt der Bedarf (`LH-FA-17` d nennt `X-SF-Paging` und die Modi); der Planner schneidet den Slice vor dem Start neu (§1, §2, §3 nachziehen).
- **Randformen** (`AGENTS.md` §3.12, §3.16) — **Ausgang:** entschieden (Architect, 2026-12-03), Raster:

| Operation × Argumentart | Entscheidung | Ort | Fänger |
|---|---|---|---|
| konfigurieren × `page_size` fehlend / `1` / `1000` / `0` / `1001` / negativ / `1.5` / `abc` / leer | 1000 / gültig / gültig / `ODR-E2001` / `ODR-E2001` / `ODR-E2001` / `ODR-E2001` / `ODR-E2001` / 1000 | `SPEC-177` Nr. 10, `SPEC-179` | Test je Wert, Schlüssel und Datei |
| konfigurieren × Service der Version `4.0` mit `page_size` | `ODR-E2001` | `SPEC-177` Nr. 10 | Test |
| Collection lesen × Menge 0 / `G` / `G`+1 / 2`G` Entities | leer, kein Link / eine Seite, kein Link / zwei Seiten, Link / zwei Seiten, kein Link auf der zweiten | `SPEC-177` Nr. 4 | Test je Zahl, beide Seiten der Grenze |
| Collection lesen × `$top` kleiner / gleich / größer als `G` | eine Seite ohne Link (`$top` ≤ `G`); mit `$top` > `G` Seiten im Fenster, der Link trägt `$top` | `SPEC-177` Nr. 4 | Test je Fall |
| Collection lesen × `$skip` ab der Zahl der Treffer | leer, kein Link | `SPEC-177` Nr. 4 | Test |
| Collection lesen × `$inlinecount=allpages` | `__count` ist die Zahl der Treffer vor `$skip` und `$top`, auf jeder Seite | `SPEC-177` Nr. 4 | Test auf Seite 1 und 2 |
| Collection lesen × `customPageSize` fehlend / `1` / `1000` / `1001` / `0` / zweimal | Einstellung / gültig / gültig / `wert` / `wert` / `option_doppelt` | `SPEC-177` Nr. 1 c, 10 | Test je Wert (der Leser: `slice-v2-paging-bausteine`) |
| Collection lesen × `customPageSize` über der Einstellung des Service | gilt (ersetzt in beide Richtungen) | `SPEC-177` Nr. 10 | Test mit Einstellung 5 und `customPageSize=7` |
| Folgeseite lesen × Token gültig / abgeschnitten / fremd (anderer Service, andere Option, andere Reihenfolge der Optionen) / hinter dem Ende | Seite / `ODR-E6005` / `ODR-E6005` / leere Seite ohne Link (Position hinter W) | `SPEC-177` Nr. 7 c, 4 | Test je Form |
| Folgeseite lesen × Token des Modus `snapshot` oder `cursor` an einer Anfrage `offset` | `ODR-E6005` | `SPEC-177` Nr. 7 c | Test |
| Query bei aktivem Blättern × Länge der übrigen rohen Query unter / an / über 32768 Byte | normal lesen / normal lesen / `zu_lang` an `query`, mit und ohne Token | `SPEC-173` Nr. 10 e und 12 b | Parser-Test über Grenztripel; am Binary genau 32768 und über 32768 |
| Query bei aktivem Blättern × nichtleere übrige Segmente 63 / 64 / 65 | normal lesen / normal lesen / `zu_viele` an `query`, mit und ohne Token | `SPEC-173` Nr. 1 und 12 b | Parser-Test über Grenztripel; am Binary genau 64 und über 64 |
| Zusatzbudget × letzter Tokenwert 1 / 16384 / 16385 Bytes | eigenes Budget / eigenes Budget / allgemeine Grenze | `SPEC-173` Nr. 12 und Nr. 12 a | Parser-Test bei 32768 übrigen Bytes, je Wert mit reinem Alphabet und an beiden Rändern |
| Zusatzbudget × Name oder Wert prozentkodiert, Token fehlt / leer / alphabetfremd / nicht letztes Segment, ein `&` hinter dem Token, Einhängestelle aus | allgemeines Budget der Query; Fehler nach dem bisherigen Leser innerhalb der allgemeinen Grenze | `SPEC-173` Nr. 12 a, Nr. 11, `SPEC-177` Nr. 1 | Parser-Test je Form innerhalb und jenseits der Byte- und der Segmentgrenze |
| Zusatzbudget × Fehlerpaare der Gesamtform, Pfadsyntaxfehler und doppeltes Token | Reihenfolge Pfadlänge, Query-Länge, Pfadsegmentzahl, Query-Segmentzahl, Pfadsyntax, Optionsprüfung | `SPEC-160` Nr. 5, `SPEC-173` Nr. 12 b, `SPEC-177` Nr. 1 d | Parser-Test über geordnete Fehlerpaare mit und ohne Zusatzbudget; doppelte Option in beiden Namensformen bei gültigem Pfad |
| Tatsächlichen Folge-Link wiederholen × Maximalgrenze der ersten Seite / erste Seite mit gültigem nicht-terminalem Token | weiterblättern / alter Token entfällt und neuer Token steht zuletzt | `SPEC-177` Nr. 2, Nr. 4 und 7; `SPEC-173` Nr. 12 | Binary-Rundlauf am Limit in Bytes und Segmenten zugleich; unveränderte Folge-URL und Wiederholung prüfen |
| `/$count` × `customPageSize`, `paging`, `$skiptoken` | ohne Wirkung, ohne Wirkung, `option` | `SPEC-177` Nr. 9 | Test |
| Einzel-Entity × jede der drei Optionen | `option` (501) | `SPEC-177` Nr. 9, `SPEC-174` Nr. 3 | Test je Option |
| Kopf `X-SF-Paging` × Collection erste Seite / Folgeseite / leer | `offset` je Antwort | `SPEC-177` Nr. 8 (Modus `offset`; die Modi `snapshot` und `cursor` liefert `slice-v2-paging-modi`) | Test je Seite |
| Abbruch des Clients, Wiederholung einer Seite | gleiche Bytes bei gleichem Bestand (kein Zustand) | `SPEC-177` Nr. 4 | Test: zweimal dieselbe Seite |
| Record, Replay | unverändert (Match-Key trägt die Query mit dem Token) | `SPEC-170` Nr. 6 | vorhandener Test, ein Fall |
| Modus `hybrid` | nicht zulässig für V2 | `SPEC-175` Nr. 5 | — (gilt nicht, Grund dort) |
| Version `4.0` | unverändert, kein `__next`, kein Kopf | `SPEC-177` Nr. 9 | vorhandener Test, ein Fall |
| Schreiben zwischen zwei Seiten | `offset` kann doppelt oder gar nicht liefern | `SPEC-177` Nr. 4 | Test, der das Verhalten nennt (kein Fehler) |

**Zusage · Fänger** (Ergänzung zu §3, `AGENTS.md` §3.15): je Zeile des Rasters der Fänger der letzten Spalte; dazu: der Link trägt alle Optionen unverändert, jedes Segment bytegleich, `$skiptoken` zuletzt (`SPEC-177` Nr. 2; Test Schleife über Optionen, Mutation „Option fehlt im Link“ und „`$skiptoken` zweimal“); der Link nennt `PUBLIC_BASE_URL`, nie den `Host` (Test mit fremdem `Host`-Header); jede Entity erscheint auf der Kette genau einmal in der Folge der Ordnung (Test Schleife über Mengen und Größen, Mutation „erste Seite überlappt“).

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
