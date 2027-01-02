# Slice slice-v2-expand-bausteine: Beziehungen aus V2-Metadaten, eingebettete Entities schreiben, `$expand` lesen

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-odata-v2-iam](../welle-odata-v2-iam.md), Punkt 5 des Auftrags, Teil 1.

**Bezug:** `LH-FA-16`, `LH-FA-17`, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-170` Nr. 3 · `SPEC-171` Nr. 4 und 6 (Deklaration und Auswertung der Bedingung) · `SPEC-172` Nr. 6 (Schreiber) · `SPEC-173` Nr. 4 · `SPEC-262` · `SPEC-264` Nr. 1 (Datenbasis, mit und ohne Bedingung), Nr. 2 · `SPEC-266` Nr. 5 (die Version `2.0` lehnt Erweiterungen heute ab) · `ARC-011` · `SPEC-264` Nr. 2 f/4 und `SPEC-266` Nr. 1/2/5 (A-/B-Lieferstufen). · `SPEC-108` Nr. 9 a bis d · `SPEC-264` Nr. 5.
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

**Ziel:** Die Metadaten der Version `2.0` liefern die Angaben, aus denen `model.Beziehungen` die Verknüpfung bestimmt, der Schreiber gibt eingebettete Entities in der V2-Form aus, und der URL-Leser liest `$expand` hinter einer Einhängestelle; am Binary bleibt `$expand` für V2 `ODR-E6006`. Der Leser nimmt mehrere Navigationen einer Ebene und `$select`-Pfade zu den expandierten Navigationen an (W8, §6).

**Nimmt an** (A aus [`slice-expand-bausteine`](../done/slice-expand-bausteine.md), B aus [`slice-expand-schreiber`](../done/slice-expand-schreiber.md)): A liefert die V4-Paare und den unabhängig erhaltenen V2-Deklarationsmarker (A5); die zweite Datenbasis ergänzt daran ihre gebundene Fähigkeit und ihr Beziehungs-Ergebnis. B liefert den gemeinsamen Ausgabe-Wert und direkten V4-Schreiber (B1–B9) mit der V2-Abweisung nichtleerer Erweiterungen (B8). Dieser V2-Plan nimmt die später zu aktivierende V2-Rollen-/Bedingungs-Auswertung und V2-Schreiberform an. Die vollständige vorbereitete W8-Präzisierung muss vor Code auf main liegen; sie bewahrt die V4-Fälle, den Marker, mehrere Navigationen derselben Ebene und W8-`$select`.

**Nimmt an** (Port aus [`slice-v2-datenbasis-ohne-bedingung`](../done/slice-v2-datenbasis-ohne-bedingung.md), Materialisierung aus [`slice-v2-linklebenslauf`](../in-progress/slice-v2-linklebenslauf.md), Resolver aus [`slice-v2-linkresolver`](slice-v2-linkresolver.md), `AGENTS.md` §3.13): Dieser Slice bindet die Fähigkeit an die Metadaten der Navigation. Er erhält den Vorrang jeder deklarierten Bedingung, die Vorprüfung und den Fehlerrang. Bei fehlender Deklaration übernimmt er den gerichteten Befund des Resolvers und trennt unbekannt, teilweise und vollständig, auch bei leerer Zielmenge (`SPEC-108` Nr. 9 a bis d, `SPEC-264` Nr. 5).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Ausführen im Mock, Handbuch, Rundlauf — [`slice-v2-expand`](slice-v2-expand.md) (dessen §1 nimmt sie an).
- Gemeinsame Resolver-/Modellform (A), Ausgabe-Wert und Schreiberfassung für Version `4.0` (B) — [`slice-expand-bausteine`](../done/slice-expand-bausteine.md) (A) und [`slice-expand-schreiber`](../done/slice-expand-schreiber.md) (B), beide hier in `done/` vorausgesetzt.
- Mehr als eine Ebene (`A/B`), `__deferred` für nicht erweiterte Navigationen — Out-of-Scope der Welle.
- Importiertes `link_evidence` liefert [`slice-v2-linknachweis-baseline`](../done/slice-v2-linknachweis-baseline.md). Den daraus abgeleiteten Linkzustand liefert [`slice-v2-linklebenslauf`](../in-progress/slice-v2-linklebenslauf.md), den dieser Slice in `done/` voraussetzt (W6, §6).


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

- [ ] Metadaten V2: auf dem übernommenen A-Modellvertrag Referenzbedingungen der Assoziation und die Gegenrichtung als Angaben des Modells; `model.Beziehungen` bestimmt daraus die Verknüpfung; eine Navigation ohne Referenzbedingung nutzt den gerichteten Befund aus [`slice-v2-linkresolver`](slice-v2-linkresolver.md), eine unbekannte Navigation nicht (`LH-RB-01`).
- [ ] Schreiber V2: der übernommene B-Ausgabe-Wert für Collection, Einzel-Entity und leere Navigation eingebettet nach dem Vertrag (`LH-FA-16` Boundary).
- [ ] URL-Leser V2: `$expand` mit der Einhängestelle nach dem Vertrag, ohne sie wie heute.
- [ ] `make gates` grün.
- [ ] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register (`../observations/`) fortgeschrieben — neues Verzeichnis `BEO-<KUERZEL>/<slug>/` oder eine weitere Datei in dessen `evidence/`; **kein Zaehler wird gesetzt**, er folgt aus den Dateien. Keine Beobachtung angefallen ist ebenfalls eine Antwort und wird in §7 notiert.
- [ ] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [ ] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen — im Repo **ohne** Wellen-Betrieb hier geprüft, im Repo **mit** Wellen von der nächsten Welle-Closure (auch für Slices ohne Wellen-Zugehörigkeit).

## 3. Plan (vor Code)

Die Aufruferpflichten aus §1 werden je Navigation mit und ohne Deklaration und für jede betroffene Aufrufstelle geprüft.

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8,
nicht die Antwort: Pfad-Berührung ist nicht hinreichend, und eine
Aussagen-Berührung steht hier gar nicht.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/adapters/driven/odata/csdlv2` | update | Inhalt und Richtung von Referenzbedingungen auswerten. Die Deklaration für die Linkspur steht in `SPEC-171` Nr. 6 |
| `src/adapters/driven/odata/jsoncodecv2` | update | eingebettete Entities schreiben |
| `src/adapters/driven/odata/urlparserv2` | update | `$expand` und passende `$select`-Navigationspfade hinter der Einhängestelle, mehrere Navigationen auf einer Ebene |
| Tests der Pakete und `outboundtest` | neu / update | Happy, Boundary, Negative nach `LH-FA-16` |

**Leser des geänderten Verhaltens** (gesucht am Stand der Anlage nach `ReferentialConstraint` und `$expand`; der Planner sucht beim Start neu): unter `outboundtest` die Dateien `metadata_codec_v2_funde.go` und `metadata_codec_v2_lesen.go`; unter `urlparserv2` die Dateien `query_test.go`, `orakel_test.go`, `helfer_test.go`, `rang_test.go`, `einhaengung_test.go`, `nebenlaeufig_test.go`, `argumente_test.go`, `kompat_test.go`; die Schreiber-Tests unter `jsoncodecv2`; `src/bootstrap/expand_wurzel_test.go`.

**Annahme-Fänger der Zwischenstände:** Die V2-Auswertung ergänzt die A5-Fälle am vorhandenen Marker und an den später aufgelösten Rollen; die V2-Schreiberform übernimmt B8 an jeder Entity-Position. Die bereits gelieferten Fänger für V4-Bestimmung, V4-Ausgabe, nil/leer und unzulässige Tiefe bleiben wirksam. Die eigentliche Ausführung und gegebenenfalls verbundene Paging-Ausführung liegen bei `slice-v2-expand`.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): [welle-odata-v2](../done/welle-odata-v2.md), [`slice-metadata-xml-typen`](../done/slice-metadata-xml-typen.md) (Trigger der [Welle](../welle-odata-v2-iam.md)), [`slice-expand-bausteine`](../done/slice-expand-bausteine.md), [`slice-expand-schreiber`](../done/slice-expand-schreiber.md) und [`slice-v2-datenbasis-ohne-bedingung`](../done/slice-v2-datenbasis-ohne-bedingung.md) liegen in `done/`, W1, W6 und W8 (§6) sind beantwortet und der vollständige vorbereitete W8-Vertrag liegt auf `main`. Zusätzlich liegen [`slice-v2-linklebenslauf`](../in-progress/slice-v2-linklebenslauf.md) und [`slice-v2-linkresolver`](slice-v2-linkresolver.md) in `done/`.

**Marke und Schnitt:** Die Größenmarke setzt der Planner beim Start (`SPEC-128` Nr. 1). Vorab benannter Teil (`AGENTS.md` §3.14): der URL-Leser (Liefer-Punkt 3, allein `urlparserv2`), zuletzt in eigenem Commit; er teilt mit Metadaten und Schreiber keinen Code.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): die Marke ist vor dem benannten Teil überschritten.
- `in-progress` → `open` (blockiert): eine Randform ohne Ort, oder der Vertrag des Gebers der zweiten Datenbasis trägt eine Pflicht dieses Slice nicht.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

DoD vollständig, Review und Verifikation ohne offenes HIGH oder MEDIUM, `make gates` grün, und die Closure-Notiz mit Lerneintrag liegt in §7.

## 6. Risiken und offene Punkte

- **Übernahme der gerichteten Ablage** — **Ausgang:** Port entschieden in `SPEC-108` Nr. 9 a bis d. Die Anbindung nach `SPEC-264` Nr. 5 setzt [`slice-v2-linklebenslauf`](../in-progress/slice-v2-linklebenslauf.md) und [`slice-v2-linkresolver`](slice-v2-linkresolver.md) voraus.

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- **W6, Datenbasis:** `$expand` verknüpft allein nach den Referenzbedingungen des `$metadata` (`SPEC-264` Nr. 1; für Version `4.0` vom User am 2026-11-28 angenommen, [`slice-expand-ausfuehrung`](slice-expand-ausfuehrung.md) §6). Ob die `$metadata` der IAM-Dienste des Users für V2 `ReferentialConstraint` führen, ist nicht geprüft; ohne sie antwortet `$expand` mit `501`. **Vorschlag** des Planners: dieselbe Datenbasis, die Grenze im Handbuch; der User prüft an einem `$metadata` seines Dienstes — **Ausgang:** beantwortet, User 2026-12-01 (Toleranz, [Welle](../welle-odata-v2-iam.md) §5): `$expand` gilt mit und ohne Referenzbedingung, ohne Prüfung an einem Mandanten. Mit Bedingung bleibt die Datenbasis dieses Slice. Ohne Bedingung bleibt allein, was eine Aufzeichnung zeigt (eingebettete Entities einer Antwort mit `$expand`); das ist ein neues Element unter [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md), das der Architect vor dem Code gegen deren Bedingungen (a) bis (d) prüft. Die Rückführung „die Antwort zu W6 verlangt eine andere Datenbasis“ (§4, vor dem Start) ist damit eingetreten — **Ausgang:** beantwortet, Planner 2026-12-01: Die Materialisierung liefert [`slice-v2-linklebenslauf`](../in-progress/slice-v2-linklebenslauf.md). Den Resolver-Vertrag und die Prüfung gegen [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) übernimmt der Architect in [`slice-v2-linkresolver`](slice-v2-linkresolver.md) (§1, §4).
- **W6, Risiko erhöht** (`2026-12-01-sap-handbuch-odata-v2-abgleich`; gelesen, nicht gemessen): eine Referenzbedingung kommt im Handbuch des Herstellers nicht vor, seine Metadaten-Abschnitte nennen Rollen und Multiplizität. Führt das echte `$metadata` keine, liefert dieser Slice an einem Dienst von SuccessFactors nichts. **Änderung des Vorschlags:** vor dem Start der beiden Slices zu `$expand` wird ein echtes `$metadata` darauf geprüft (ohne Daten); ob und wie es sich abrufen und importieren lässt, hängt an offener Entscheidung 44 — **Ausgang:** beantwortet mit W6 oben (keine Prüfung an einem Mandanten, beide Fälle) und mit Nr. 44 der [offenen Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) (jeder XML-Typ, User 2026-12-01).
- **W8, `$select` und `$expand`** — **Ausgang:** entschieden (Owner, 2026-12-16). Mehrere Navigationen auf einer Ebene und `$select`-Pfade zu diesen Navigationen gehören zum V2-Umfang. Für verschachtelte Navigationen wie `$expand=manager/department` bleibt der Kompatibilitätsfehler. Der Architect beschreibt Projektion, Randformen und Fehlervorrang im Vertrag. Der Planner berücksichtigt sie beim Schnitt.
- Die Linkspur erhält die Angabe einer deklarierten Bedingung nach `SPEC-171` Nr. 6 mit unverändertem Fund. Die konkrete Auswertung und der Fund nach ihr folgen dem Vertrag dieses Slice — **Ausgang:** offen; Architect.
- Randformen (`AGENTS.md` §3.12, §3.16): das Raster schreibt der Architect vor dem ersten Code-Commit; Operationen: Bedingung lesen, Entity eingebettet schreiben, `$expand` lesen; Argumentarten: fehlende Rolle oder Property, ungleiche Zahl der Properties, Richtung 1 zu n und n zu 1, leere Navigation, Pfad mit `/`, doppelt — **Ausgang:** offen; Architect.
- Umfang des Lesers und Schreibers nach W8 — **Ausgang:** offen; Architect für Vertrag und Randformen vor dem Code.

- **Einplanung** ([Roadmap](../in-progress/roadmap.md)): Der Architect kann den Vertrag für `$expand` parallel zum Bedarfspfad vorbereiten. Die Implementierung braucht beide gemeinsamen Expand-Bausteine und die V2-Datenbasis ohne Referenzbedingung (§4).

- Stufenannahme — **Ausgang:** entschieden (`SPEC-264` Nr. 2 f/4, `SPEC-266` Nr. 1/2/5); A5 und B8 gelten bis zu ihrer spezialisierten V2-Erweiterung. Beide Geber sind in §1 angenommen und ihre Closures sind Startbedingungen. Vollständige vorbereitete W8-Fänger vor Code übernehmen.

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

**Vorgelagert — offene Beobachtungen sichten:** Register am Tag der Anlage gesichtet (2026-12-01); der Planner zieht Treffer und Zähler beim Start nach. `BEO-REPO/regel-in-zwei-adaptern-ohne-sensor` (1×) für die zwei Schreiber, `BEO-REPO/antwort-des-owners-auf-weniger-faelle-als-der-vertrag-traegt` (3×) für W6. Kein offener Eintrag verlangt vor diesem Slice einen eigenen Slice.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
