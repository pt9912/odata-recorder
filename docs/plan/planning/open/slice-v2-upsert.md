# Slice slice-v2-upsert: Upsert eines V2-Service im Mock mit Ergebnis je Satz

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-odata-v2-schreiben](../welle-odata-v2-schreiben.md), Position 4.

**Bezug:** `LH-FA-17`, `LH-FA-07`, `LH-QA-02`, `LH-QA-03`, `LH-QA-05`, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-170` Nr. 2, 3 (ein Funktionsimport ist heute ein Set-Name) · `SPEC-172` (Schreiber) · `SPEC-173`, `SPEC-174` · `SPEC-192`, `SPEC-193` (Transaktion und Zustand) · `SPEC-044` · `LH-FA-07.a`, `LH-FA-17.a`.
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

**Ziel:** Der Mock führt `POST /upsert` eines V2-Service mit einem Objekt oder einem Array aus: ein fehlender Satz wird angelegt, ein vorhandener geändert, und die Antwort nennt je Satz Schlüssel, Status, Art der Änderung, Meldung, Position und Code.

**Übernimmt** (Geber [`slice-v2-schreib-eingabe`](../done/slice-v2-schreib-eingabe.md), `AGENTS.md` §3.13): das Array von Sätzen und der Schlüssel aus `__metadata.uri`.

**Übernimmt** (Geber [`slice-v2-funktionsimport`](../done/slice-v2-funktionsimport.md), `AGENTS.md` §3.13): `upsert` ist ein Funktionsimport, und der Geber weist Funktionsimporte eines V2-Service mit einem Kompatibilitätsfehler ab. `POST` auf `upsert` wird ausgeführt, ob das `$metadata` ihn als `FunctionImport` deklariert oder nicht; `GET` und `HEAD` auf einen deklarierten `upsert` bleiben abgewiesen, jeder andere Funktionsimport bleibt abgewiesen.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- `purgeType` außer der Vorgabe `incremental`, Zeitscheiben-Logik — Out-of-Scope der Welle (S2); der Slice weist den Parameter ab.
- Verknüpfungen im Satz — [`slice-v2-links`](slice-v2-links.md); bis dahin scheitert der Satz.
- Eingebettete Entities mit eigenen Properties und `inlineResults` — Deep Insert, Out-of-Scope der Welle.
- Upsert in einem Changeset und `enableUpsertResponseExtensionInChangeset` — `$batch` ist nicht Teil der Welle; der Parameter ist eine herstellerspezifische Batch-Erweiterung (`LH-FA-16` Out-of-Scope).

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

- [ ] Der URL-Leser liest `upsert`, auch mit der Liste der Sets davor (`E1,E2/upsert`); jeder Parameter ist nach dem Vertrag ausgewertet oder abgewiesen, keiner wird still übergangen (`LH-RB-01`); ein im `$metadata` deklarierter `upsert` wird bei `POST` ebenso ausgeführt und bleibt bei `GET` und `HEAD` abgewiesen, jeder andere Funktionsimport bleibt abgewiesen, je mit Fänger (Sendung aus [`slice-v2-funktionsimport`](../done/slice-v2-funktionsimport.md), `LH-FA-17`).
- [ ] Ausführung und Antwort `d` je Satz nach dem Vertrag; ein gescheiterter Satz lässt seine Entity unverändert, die Wirkung auf die übrigen folgt S3 (nach dem Vorschlag: ohne Parameter bleibt jede Entity des Requests unverändert, mit `strictTransactionIsolate=true` werden die übrigen übernommen), je mit Fänger (`LH-FA-07`, `LH-QA-03`).
- [ ] Rundlauf V2 am Binary erweitert (anlegen, ändern, ein gescheiterter Satz ohne und mit `strictTransactionIsolate=true`, zurücklesen), Kapitel zu V2 im Handbuch und Kataloge; solange S3 nicht an einer Instanz beobachtet ist, nennt das Kapitel die Regel zum Teilfehler als Annahme.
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
| `src/adapters/driven/odata/urlparserv2`, `jsoncodecv2` | update | Ressource `upsert`, Array lesen, Antwort schreiben |
| `src/hexagon/model`, `src/hexagon/services/mock` | update | mehrere Sätze eines Requests, Ergebnis je Satz |
| Rundlauf V2 und Referenzdienst V2 | update | Beleg am Binary (`LH-FA-07`) |
| `docs/user/benutzerhandbuch.md`, Kataloge der Spezifikation | update | Kapitel zu V2 |

**Leser des geänderten Verhaltens** (der Planner sucht beim Start neu): die Aussagen zum Funktionsimport als Set-Name (`SPEC-170` Nr. 3, `SPEC-174` Nr. 7), die Abweisung der Funktionsimporte aus [`slice-v2-funktionsimport`](../done/slice-v2-funktionsimport.md) und die Tests des URL-Lesers V2 zu unbekannten Namen.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): `slice-v2-mutationen` liegt in `done/`, S1 bis S3 sind beantwortet und der Vertrag liegt auf `main`.

**Marke und Schnitt:** Die Größenmarke setzt der Planner beim Start (`SPEC-128` Nr. 1). Stellt die Formel die Schnittfrage, ist das Lesen (URL und Array, nicht verdrahtet) der Teil, der vor dem Code abgetrennt wird.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): die Antwort zu S2 verlangt Zeitscheiben-Logik; dann schneidet der Planner neu.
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

- **S2, effektiv-datierte Entitäten:** **Vorschlag** des Planners: jede Zeitscheibe ist eine Entity mit eigenem Schlüssel; keine berechneten Enddaten, keine Änderung an Nachbarscheiben, bei isolierten Sätzen kein gemeinsames Scheitern der Zeitscheiben; `purgeType` mit `full`, `fullPurge` oder `record` ist ein Kompatibilitätsfehler. Folge im Betrieb: ein Test gegen den Mock sieht die Logik der Zeitscheiben nicht — **Ausgang:** offen; der User.
- **S3, Teilfehler:** am Handbuch von SAP (Stand 2611) gelesen: Die Parametertabelle zu `strictTransactionIsolate` sagt für die Vorgabe `false`, ein fehlerhafter Satz lasse alle scheitern, und für `true`, die Sätze berührten einander nicht; ein Tipp bei einer Entity zur Ausbildung (`Background_Education`) empfiehlt `true` für Teilerfolge; ein Upsert in einem Changeset ist stets alles oder nichts, der Parameter dort ohne Wirkung. Die Einleitung zum Upsert sagt dagegen, ein fehlerhafter Satz berühre die anderen nicht. Nach Angabe des Orchestrators stützen Wissensartikel von SAP die Parametertabelle (vom Planner nicht geprüft). **Vorschlag:** alles oder nichts ohne Parameter und mit `false`, je Satz mit `true`, als Annahme gekennzeichnet, bis der User das Verhalten an seinem Testsystem (nicht Produktion) beobachtet hat; den Lauf kann er mit dem Modus `record` aufzeichnen — **Ausgang:** offen; der User.
- Die Antwort eines zurückgenommenen Satzes: Im Beispiel des Herstellers zu Zeitscheiben tragen die nicht fehlerhaften Sätze `ACCEPTED` und `202` ohne Art der Änderung und sind dennoch gescheitert. Ob das für alles oder nichts allgemein gilt, ist nicht belegt; ein Client, der nur `ERROR` zählt, hielte sie für übernommen — **Ausgang:** offen; Architect, Bestätigung an der Aufzeichnung zu S3.
- Form der Antwort: die Beispiele des Herstellers führen die Position einmal als Zeichenkette, einmal als Zahl, und ein Eintrag fehlt der Code; der Status der Antwort als Ganzes bei gescheiterten Sätzen ist dort nicht genannt (an den gelesenen Abschnitten) — **Ausgang:** offen; Architect, eine Form, Bestätigung an einer Aufzeichnung.
- Ein Upsert auf einen fehlenden Eintrag bei unvollständiger Baseline legt an, auch wenn der Dienst die Entity führt; auf eine unvollständige Entity ändert er nicht (`SPEC-193` Nr. 2) — **Ausgang:** offen; Architect.
- Alles oder nichts braucht eine Transaktion über alle Sätze, die Isolation eine je Satz; die Zählung der Revision und der Entity-Versionen folgt daraus (`SPEC-192` Nr. 6, 8) — **Ausgang:** offen; Architect.
- **S12, `&&NO_OVERWRITE&&`** (`2026-12-01-sap-handbuch-odata-v2-abgleich`; gelesen, nicht gemessen): der Wert lässt beim Dienst ein Feld unverändert; der Plan führte ihn nicht, der Mock speicherte ihn als Zeichenkette. **Vorschlag** des Planners: bis zur Antwort abweisen — **Ausgang:** offen; der User.
- **Formen aus derselben Quelle:** je Satz `INSERTED` mit `201`, `UPDATED` mit `204`, `UPSERTED` mit `200`; der Schlüssel erscheint auch zusammengesetzt in Pfadform; eine Grenze von 1000 Sätzen je Upsert. Der Plan führt Status und Grenze noch nicht — **Ausgang:** offen; Architect, im Vertrag.
- Der Mock wertet `Accept` nicht aus; ein Client mit Atom-Antwort erhält JSON — **Ausgang:** offen.
- Randformen (`AGENTS.md` §3.12, §3.16): das Raster schreibt der Architect vor dem ersten Code-Commit; Operationen: URL lesen, Body lesen, je Satz ausführen, antworten; Argumentarten: leeres Array, Satz ohne `__metadata`, unbekanntes Set, Schlüssel gegen `uri`, derselbe Schlüssel zweimal, Menge über der Grenze, Abbruch mitten im Array, anderes Verb als `POST`, `strictTransactionIsolate` fehlend, leer, doppelt, unbekannter Wert oder andere Schreibweise, gescheiterter Satz an erster, mittlerer und letzter Stelle — **Ausgang:** offen; Architect.
- **Lastenheft 1.1.0 (Owner, 2026-12-03, `LH-FA-17` Zusagen b und h):** der Upsert ist Zusage (Funktionsimport und Schreiben); S2 (Zeitscheiben, `purgeType`), S3 (Teilfehler: alles oder nichts, `strictTransactionIsolate`) und S12 (`&&NO_OVERWRITE&&`) sind Entwurfsentscheidungen unter der Zusage, Empfehlung in [welle-odata-v2-schreiben](../welle-odata-v2-schreiben.md) §5; die Regel zu Teilfehlern ist das Messbare von Negative h und steht vor dem Code in `SPEC-173` — **Ausgang:** offen; User (S2, S3, S12), Architect (Vertrag). Die Ausführung weiterer Funktionsimporte ist [H2](../observations/BEO-REPO/h2-v2-funktionsimport-ausfuehrung-ohne-entscheidung/observation.md), nicht dieser Slice.

- **Bedarf von open-iam (Architect, 2026-12-03; Beleg `/Development/open-iam/spec/specification.md` SPEC-507 Nr. 7 b, c)):** der Slice rückt auf Schritt 4 der Reihenfolge nach Bedarf (nach `slice-v2-mutationen`). **Entschieden:** (a) der Upsert antwortet **immer HTTP 200**, auch wenn jeder Satz scheitert; das Ergebnis steht je Satz in `status` (`OK` oder Fehler) und `httpCode` (`200`, `201`, `204` oder Fehlercode) — der Connector wertet allein sie (Zusage h, Boundary h); ein Fehler des ganzen Requests (ungültiges JSON, unbekannter Pfad) bleibt ein HTTP-Fehler; (b) der Bedarf sendet genau einen Satz je Aufruf, der Mock bleibt beim Array (Boundary h); (c) S1: JSON, kein `purgeType`, keine Eigenschaft `operation`; S2 entschieden: `purgeType` ist ein Kompatibilitätsfehler (der Connector sendet es nie), keine Nachbarscheiben, kein Berechnen von Enddaten; (d) S12 entschieden: `&&NO_OVERWRITE&&` wird abgewiesen (kein Bedarf); (e) S3 bleibt für den Bedarf ohne Wirkung (ein Satz je Aufruf), die Empfehlung gilt als Annahme für Arrays — **Ausgang:** entschieden (Architect); der Planner zieht §1 und §2 beim Start nach.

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

**Vorgelagert — offene Beobachtungen sichten:** Register am Tag der Anlage gesichtet (2026-12-01); der Planner zieht Treffer und Zähler beim Start nach. `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (7×), `BEO-REPO/antwort-des-owners-auf-weniger-faelle-als-der-vertrag-traegt` (3×) für S2 und S3, `BEO-REPO/zustand-unveraendert-nach-fehler-ohne-ruecklesen` für die Atomarität je Satz. Kein offener Eintrag verlangt vor diesem Slice einen eigenen Slice.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
