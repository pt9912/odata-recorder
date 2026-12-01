# Slice slice-v2-schreib-replay: schreibende Anfragen mit Methoden-Header aufzeichnen und abspielen

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-odata-v2-schreiben](../welle-odata-v2-schreiben.md), Position 1.

**Bezug:** `LH-FA-02`, `LH-FA-04`, `LH-FA-05`, `LH-FA-14`, `LH-FA-17`, `LH-QA-02`, `LH-QA-04`

**Berührte Spec-Stellen:** `SPEC-061` (Vorgabe von `MATCH_VARY_HEADERS`) · `LH-FA-05.a` (Vorgabe, Spezifikation) · `SPEC-116` Nr. 5 (Vary-Header im Match-Key, Header zum Überschreiben der Methode), Nr. 8 · `SPEC-110` Nr. 1, 6 (eigene Liste, `none`) · `SPEC-120` Nr. 3, `SPEC-121` Nr. 4 (Header zum Upstream) · `SPEC-117`, `SPEC-118`, `LH-FA-14.a` (Redaction und Abspielen) · `SPEC-284` Nr. 8 c (nur gelesen).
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

**Ziel:** Wer die Schreibzugriffe eines Connectors aufzeichnet (Insert, `MERGE` über `x-http-method`, `PUT`, `DELETE`, Upsert), erhält beim Abspielen zu jeder Anfrage die zu ihr aufgezeichnete Antwort, auch wenn sich zwei Anfragen nur im Header der Methode unterscheiden.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Ausführen einer Schreiboperation im Mock — [`slice-v2-mutationen`](../open/slice-v2-mutationen.md).
- Speichern und Abspielen von `multipart/mixed` (`$batch`) und von Atom/XML-Bodies — ein Body, den der Redaktor nicht lesen kann, wird nicht abgelegt (`LH-FA-14`); offene Frage S7 der Welle.
- Modus `hybrid` — für Version `2.0` gibt es ihn nicht, und das Entfernen des Headers im Upstream-Fallback ist eine entschiedene Regel (`SPEC-284` Nr. 8 c).
- Der V2-Adapter — Aufzeichnen und Abspielen hängen nicht an der Version.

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

- [ ] Der Upstream erhält `x-http-method` und seine Schreibweisen unverändert; am Binary belegt (Test), auch bei einem `POST` an eine Entity mit leerem Body.
- [ ] Ein Test am Binary zeichnet Insert, getunneltes `MERGE`, `PUT`, `DELETE` und Upsert auf und spielt sie ohne Upstream ab, jede mit ihrer Antwort; nach dem Vertrag zu S9 (`SPEC-116` Nr. 5) unterscheidet das Abspielen zwei Anfragen, die sich nur in diesem Header unterscheiden (getunneltes `MERGE` und getunneltes `PUT`, beide `POST` mit gleicher Adresse und gleichem Body) (`LH-FA-04`, `LH-QA-02`); was mit vorhandenen Aufzeichnungen und eigenen Listen gilt, hat einen Test.
- [ ] Handbuch zum Aufzeichnen und Abspielen von Schreibzugriffen: welche Bodies geschwärzt werden, dass eine Antwort mit geschwärztem Body nur mit `REPLAY_REDACTED_BODIES` abgespielt wird, dass `$batch` nicht abspielbar ist, wie die Vary-Liste den Header nennt; ein Test belegt die Schwärzung eines Kennworts in Insert und Upsert.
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
| `src/bootstrap/konfig_werte.go` | update | Vorgabe der Vary-Liste mit den drei Headern (`SPEC-061`, `SPEC-116` Nr. 5) |
| `src/bootstrap/konfig_test.go`, `admin_inspektion_test.go`, neu `vary_methode_test.go` | update / neu | Zeilen R1 bis R5 |
| neu `tests/integration/schreib_replay_test.go` | neu | Zeilen R6 bis R9 mit eigenem Upstream-Fake im Paket `tests/integration`; `v2_referenzdienst_test.go` bleibt unverändert (ihn ändert der Zweig `slice-v2-funktionsimport`) |
| `docs/user/benutzerhandbuch.md` | update | Kapitel zum Aufzeichnen und Abspielen von Schreibzugriffen, Vorgabe in der Tabelle der Konfiguration |
| `spec/spezifikation.md` | update | der Vertrag steht (Architect); die *Stand*-Sätze in `SPEC-116` Nr. 5, `SPEC-061` und `LH-FA-05.a` entfernt der Implementer |

**Leser des geänderten Verhaltens** (am Stand der Anlage; der Planner sucht beim Start neu nach `MATCH_VARY_HEADERS` und `If-Match, Prefer`): `src/bootstrap/konfig_werte.go`, `konfig_test.go`, `admin_inspektion_test.go` (nennen die Vorgabe), die Konfigurationstabelle des Handbuchs. Gesucht vom Architect am 2026-12-01 auf `main` `e48f8583` nach `If-Match", "Prefer` und `If-Match, Prefer`: dieselben Stellen; `src/bootstrap/abnahme/if_match_ende_zu_ende_test.go` und `tests/integration/m4_test.go` nennen `If-Match` als Header einer Anfrage, nicht die Vorgabe.

**Zusage · Fänger** (`AGENTS.md` §3.15; Architect, 2026-12-01). Die Menge der Header ist die von `SPEC-116` Nr. 5: `X-HTTP-Method`, `X-HTTP-Method-Override`, `X-Method-Override`; jeder Fänger läuft als Schleife über alle drei.

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| R1 | Ohne `MATCH_VARY_HEADERS` ist die Menge die acht Namen der Vorgabe (`SPEC-061`); die Diagnose zeigt sie | `konfig_test.go`, `admin_inspektion_test.go`, Schleife über die acht | je einer der drei Namen fehlt in der Vorgabe | andere |
| R2 | Unter der Vorgabe haben zwei Anfragen gleicher Methode, Adresse und gleichen Bodys verschiedene Keys, wenn sie sich im Wert eines der drei Header oder in seinem Fehlen unterscheiden; der Wert zählt mit seiner Schreibweise (`MERGE`, `merge`), der Name nicht (`x-http-method`); zwei der Namen zugleich sind zwei Einträge (`SPEC-116` Nr. 5) | `vary_methode_test.go`: Vorgabe aus der Konfiguration, `model.BildeSchluessel`, Schleife drei Namen × Werte (fehlt, leer, `MERGE`, `merge`, `PUT`, `DELETE`, `FOO`) paarweise verschieden; Schreibweisen des Namens gleich | ein Name nicht in der Vorgabe; der Wert vor dem Key großgeschrieben | andere |
| R3 | Eine Anfrage ohne die drei Header hat unter der neuen Vorgabe denselben Key wie unter den fünf früheren Namen (`SPEC-116` Nr. 5) | ebenda, Schleife über `GET`, `HEAD`, `POST`, `PUT`, `PATCH`, `DELETE`, `MERGE` mit und ohne Body | die Kodierung zählt die konfigurierten statt der getragenen Namen | andere |
| R4 | Eine eigene Liste ersetzt die Vorgabe: ohne die drei gehen sie nicht ein, `none` ergibt keinen Vary-Header (`SPEC-110` Nr. 1, `SPEC-116` Nr. 5) | ebenda, Listen `Accept`, `none`, `Accept,X-HTTP-Method` | die drei werden der eigenen Liste zugefügt | andere |
| R5 | Ein Name der drei in `REDACT_HEADERS` oder `VOLATILE_HEADERS` geht nicht ein (`SPEC-116` Nr. 5) | ebenda, Schleife drei Namen × zwei Listen | die Ausnahme nicht von der Vorgabe abgezogen | andere |
| R6 | `record` reicht jeden der drei Header mit Namen und Werten unverändert an den Upstream, auch an einem `POST` mit leerem Body (`SPEC-121` Nr. 4) | `schreib_replay_test.go`, der Upstream-Fake hält die Header fest | `record` filtert die drei wie `SPEC-284` Nr. 8 c | andere |
| R7 | Am Binary: Insert, getunneltes `MERGE`, getunneltes `PUT`, `PUT`, `DELETE` und Upsert aufgezeichnet, Upstream gestoppt, abgespielt: jede Anfrage erhält Status und Body ihrer Aufnahme, auch die zwei getunnelten mit gleicher Adresse und gleichem Body (`LH-FA-04`, `LH-QA-02`) | ebenda; das Abspielen läuft in umgekehrter Folge der Aufnahme, damit die Strategie `sequential` gleiche Keys nicht in der Folge der Aufnahme verdeckt | die Vorgabe ohne die drei | andere |
| R8 | Eine Aufzeichnung unter den fünf früheren Namen: im Abspielen unter der Vorgabe ist die getunnelte Anfrage `ODR-E5001`, die übrigen finden; mit den fünf Namen als eigener Liste findet auch sie (`SPEC-116` Nr. 5, Folge) | ebenda, zwei Abspielläufe derselben Session | die Vorgabe unverändert; die Liste des Abspielens nicht wirksam | andere |
| R9 | `password` im Body von Insert und Upsert ist in der Ablage geschwärzt; eine Antwort mit geschwärztem Body spielt nur mit `REPLAY_REDACTED_BODIES` ab (`LH-FA-14.a`, `SPEC-117`) | ebenda, Rohbytes der Ablage über den Adapter `sqlite` | `password` aus der Vorgabe von `REDACT_JSON_PATHS` | andere |
| N1 | Akzeptiertes Negativ: Bodies in Atom/XML und `multipart/mixed` werden nicht gespeichert, der Austausch ist nicht abspielbar (`SPEC-118`, `SPEC-170` Nr. 6). Grund: kein Redaktor liest sie (`LH-FA-14`). Maß: 2 von 3 Formaten eines Schreib-Bodys | bestehende Tests von `SPEC-118` | keine | andere |

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): S9 (§6) ist beantwortet und der Vertrag liegt auf `main`. Der Trigger der Welle ist nicht nötig (Ausnahme je Slice, §2 der Welle).

**Marke:** setzt der Planner beim Start (`SPEC-128` Nr. 1).

**Größenmarke** (Teil des Architect):

```groessenmarke
pfad: src/bootstrap/konfig_werte.go
pfad: src/bootstrap/konfig_test.go
pfad: src/bootstrap/admin_inspektion_test.go
pfad: src/bootstrap/vary_methode_test.go
pfad: tests/integration/schreib_replay_test.go
produktcode: 5
fakes: 1
```

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): die Antwort zu S9 verlangt eine Behandlung vorhandener Aufzeichnungen im Code (Umrechnen gespeicherter Keys); dann schneidet der Planner neu.
- `in-progress` → `open` (blockiert): der Architect hält die Änderung für eine neue Version des Aufzeichnungsformats (`SPEC-116`, `SPEC-015`), oder eine Randform hat keinen Ort.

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

- **S9, Match-Key:** `x-http-method` steht nicht in der Vorgabe von `MATCH_VARY_HEADERS`; zwei getunnelte Anfragen mit gleicher Adresse und gleichem Body haben denselben Key, und das Abspielen kann die falsche Antwort geben (an `SPEC-116` Nr. 5 gelesen, nicht gemessen). **Vorschlag** des Planners: den Header (und seine Schreibweisen `X-HTTP-Method-Override`, `X-Method-Override`) in die Vorgabe aufnehmen; nur Anfragen, die ihn tragen, ändern ihren Key, ältere Aufzeichnungen solcher Anfragen finden dann nicht mehr; wer eine eigene Liste setzt, nennt ihn selbst. Heute geht dasselbe ohne Code, indem die Liste die fünf Vorgaben und `X-HTTP-Method` nennt — **Ausgang:** entschieden (Architect, 2026-12-01; der User wird mit dem Bericht informiert): die drei Header gehen in die Vorgabe, mit Entscheidung und Folge in `SPEC-116` Nr. 5, Vorgabe in `SPEC-061` und `LH-FA-05.a`, *Stand:* nicht geliefert. Keine neue Version des Aufzeichnungsformats und keine ADR: die Kodierung des Keys (`SPEC-116` Nr. 1 bis 6) bleibt, geändert ist die Vorgabe einer Regel, die der Betreiber schon setzen konnte; die Rückführung nach `open/` (§4) tritt deshalb nicht ein. Vorhandene Aufzeichnungen werden nicht umgerechnet (R8), die Rückführung nach `next/` tritt nicht ein.
- **S10, soweit dieser Slice ihn braucht:** nicht. Aufzeichnen und Abspielen verzweigen nicht nach der Version (`SPEC-170` Nr. 6), und `If-Match` steht schon in der Vorgabe; Methode und Status je Version und `If-Match` am Mock der Version `2.0` gehören [slice-v2-mutationen](../open/slice-v2-mutationen.md) — **Ausgang:** entfallen für diesen Slice.
- **Startausnahme der Welle** (`welle-odata-v2-schreiben` §2): sie trägt; der Slice ändert weder den V2-Adapter noch den Mock noch eine Fehlerantwort. Gemeinsam mit [slice-v2-funktionsimport](../done/slice-v2-funktionsimport.md) wäre `tests/integration/v2_referenzdienst_test.go`; §3 meidet ihn mit einem eigenen Upstream-Fake. Das Handbuch ändern auch [slice-v2-fehlerobjekt](../in-progress/slice-v2-fehlerobjekt.md) und der Funktionsimport (Kapitel zu V2, hier Kapitel zum Aufzeichnen und Tabelle der Konfiguration) — **Ausgang:** offen; Planner beim Start (Kollision prüfen).
- Dass `record` den Header weiterreicht, ist am Code gelesen (`src/hexagon/services/record`, `src/adapters/driven/httpupstream` filtern ihn nicht), nicht am Binary gemessen — **Ausgang:** offen; Fänger R6.
- Eine Antwort auf Insert nennt beim fremden Dienst das Kennwort wieder (Beispiel im Handbuch von SAP); sie wird geschwärzt und ist ohne `REPLAY_REDACTED_BODIES` nicht abspielbar; zwei Anfragen, die sich nur im Kennwort unterscheiden, haben denselben Key (`SPEC-116` Nr. 8) — **Ausgang:** offen.
- Der Connector sendet Atom/XML oder `$batch`: der Body wird nicht gespeichert, der Austausch ist nicht abspielbar (S1, S7) — **Ausgang:** offen.
- `X-CSRF-Token` wird in der Vorgabe geschwärzt; beim Abspielen erhält der Client den Marker als Token. Ob ein Connector das annimmt, ist nicht gemessen (S8) — **Ausgang:** offen.
- Eine Folge im Betrieb fehlt im Handbuch (`BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch`) — **Ausgang:** offen.
- Randformen (`AGENTS.md` §3.12, §3.16): das Raster schreibt der Architect vor dem ersten Code-Commit; Operationen: aufzeichnen, abspielen, konfigurieren; Argumentarten: Header fehlend, leer, doppelt, andere Schreibweise des Namens und des Werts (`merge`), unbekannter Wert, Header an einem `GET`; eigene Liste, `none` — **Ausgang:** entschieden (Raster unten, Architect, 2026-12-01).

**Raster** (`AGENTS.md` §3.16; Architect, 2026-12-01). Spalten je Header der Menge; Abbruch gilt in keiner Zeile außer der Weiterleitung: der Key ist eine reine Funktion ohne `ctx` (`SPEC-116`).

| Operation | fehlend | leerer Wert | zwei Wertzeilen; zwei Namen der Menge zugleich | andere Schreibweise des Namens | andere Schreibweise des Werts (`merge`) | unbekannter Wert (`FOO`) | an `GET` | Abbruch | Wiederholung |
|---|---|---|---|---|---|---|---|---|---|
| Konfigurieren (`MATCH_VARY_HEADERS`) | Vorgabe der acht (`SPEC-061`, `SPEC-110` Nr. 1) | wie fehlend (`SPEC-110` Nr. 1) | Menge, Doppelte ohne Wirkung (`SPEC-110` Nr. 6) | ohne Wirkung (`SPEC-110` Nr. 6) | gilt nicht: die Liste nennt Namen | ein Token gilt, `none` ist die leere Menge (`SPEC-110` Nr. 1, 6) | gilt nicht | gilt nicht: beim Start | gleiche Menge |
| Key bilden (Record, Replay, Fallback von `hybrid`, Import) | nicht im Tupel, Key wie unter der früheren Vorgabe (`SPEC-116` Nr. 5) | im Tupel, verschieden von fehlend (Nr. 5) | beide Zeilen in ihrer Folge; je Name ein Eintrag (Nr. 5) | zusammengeführt (Nr. 5, `SPEC-115` Nr. 2) | verschieden; nur Leerraum am Rand entfällt (Nr. 5) | geht unverändert ein, keine Deutung (Nr. 5) | geht ein, die Methode des Keys bleibt `GET` (Nr. 2, 5) | gilt nicht: reine Funktion | gleicher Key (Nr. 10) |
| Weiterleiten (`record`) | nichts gesendet | unverändert (`SPEC-121` Nr. 4) | unverändert, alle Werte in ihrer Folge (Nr. 4) | unverändert (Nr. 4) | unverändert (Nr. 4) | unverändert (Nr. 4) | unverändert; der Upstream entscheidet | wie jede Weiterleitung (`SPEC-121`), kein neuer Fall | je Anfrage eine Weiterleitung |
| Abspielen einer früheren Aufzeichnung | Key unverändert, findet (Nr. 5, Folge) | Key unter der Vorgabe neu: `ODR-E5001` (Nr. 5, Folge) | wie leer | wie leer | wie leer | wie leer | wie leer | gilt nicht | gleiches Ergebnis |

| Zusatz | Entscheidung | Fänger |
|---|---|---|
| Modus `record` | Key nach Vorgabe oder eigener Liste; Weiterleitung unverändert | R2, R6 |
| Modus `replay` | Key nach der Liste des Abspielens, nicht der der Aufnahme (Nr. 5, Folge) | R7, R8 |
| Modus `hybrid` | Fallback zum Upstream ohne die drei (`SPEC-284` Nr. 8 c, unverändert); Fallback auf den Replay mit dem Key nach Nr. 5; Version `2.0` startet nicht (`SPEC-175` Nr. 5) | R2 (Key); der Fallback bleibt Bestand |
| eigene Liste, `none` | ersetzt die Vorgabe (`SPEC-110` Nr. 1) | R4 |
| Name in `REDACT_HEADERS` oder `VOLATILE_HEADERS` | geht nicht ein (Nr. 5) | R5 |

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

**Vorgelagert — offene Beobachtungen sichten:** Register am Tag der Anlage gesichtet (2026-12-01); der Planner zieht Treffer und Zähler beim Start nach. `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (7×), `BEO-REPO/antwort-des-owners-auf-weniger-faelle-als-der-vertrag-traegt` (3×), `BEO-REPO/auswahl-statt-menge-der-konfiguration` (1×) für die Vorgabe der Liste. Kein offener Eintrag verlangt vor diesem Slice einen eigenen Slice.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
