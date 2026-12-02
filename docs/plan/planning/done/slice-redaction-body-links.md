# Slice slice-redaction-body-links: Geheimnisse in URLs innerhalb eines Bodys werden geschwärzt

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** ohne Welle, aus demselben Grund wie bei den Vorgängern [slice-redaction-orte](../done/slice-redaction-orte.md) und [slice-redaction-header-query](../done/slice-redaction-header-query.md).

**Bezug:** `LH-QA-04` (Datensicherheit), `LH-FA-14` (Schutz sensibler Aufzeichnungsdaten), `LH-RB-04` (Schutz von Daten und Zugangsdaten). Keine ADR.

**Berührte Spec-Stellen:** `LH-FA-14.a` (samt *Redaction und Import*) in der Spezifikation · `SPEC-115` Nr. 3 (*Folge im Betrieb*), Nr. 4 (*Name hinter `;`*) und Nr. 8 (URL-Regel) · `SPEC-116` (Match-Key) · `SPEC-117` (Replayfähigkeit) · `SPEC-118` Nr. 13 · `SPEC-119` (`Parameter` der Pipeline) · `SPEC-135` Nr. 7 (Replay) · `SPEC-041` Nr. 11 (`harness/vertraege/`, Matrix M11 bis M13).
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie.

**Verantwortlich:** pt9912 (Zweig slice-redaction-body-links)

**Autor:** pt9912. **Datum:** 2026-11-30.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Ein Geheimnis unter einem gelisteten Query-Namen in einer URL, die in einem String eines JSON-Bodys steht, wird nicht mehr im Klartext gespeichert, und ein Client kann beim Abspielen weiterblättern (Ausnahmen: §6, offene Entscheidungen 8 und 12). Leerraum am Parameternamen bleibt dabei im Klartext (§6, offene Entscheidung 11).

**Entscheidung des fachlichen Owners** (User, 2026-11-30, Antwort „a und b, ja“): Slice B läuft nach A, beide vor `Accepted` des Lastenhefts; A hat der Planner in [slice-redaction-orte](../done/slice-redaction-orte.md) und [slice-redaction-header-query](../done/slice-redaction-header-query.md) geschnitten. Dem User wurde B so genannt: Geheimnisse in Links werden geschwärzt, das Weiterblättern beim Abspielen bleibt, betroffene Antworten brauchen `REPLAY_REDACTED_BODIES=true`. Grundlage ist `2026-11-29-redaction-audit` §5.2.

**Liefert** (Regeln im Einzelnen: `SPEC-118` Nr. 13 mit der URL-Regel `SPEC-115` Nr. 8):

- In jedem JSON-String, der ein Wert ist, und im Text von `$value` wird der Wert hinter `?`, `&` oder `#` mit gelistetem Query-Namen und `=` ersetzt und die Benutzerangabe einer URL (`//…@`) entfernt, auch bei maskierten Schrägstrichen und Zeichen in der Escape-Schreibweise, streamend mit festem Speicher. Das trifft `@odata.nextLink`, `deltaLink`, `id`, `__next`, `uri` und künftige Annotationen ohne Namensliste.
- Der falsche Satz in `LH-FA-14.a`, Link-Annotationen seien über `REDACT_JSON_PATHS` schwärzbar, ist mit dem Vertrag berichtigt.
- Ein gelisteter Query-Name hinter `;` (`?x=1;access_token=…`) wird in `raw_query` und in der URL-Regel geschwärzt, bis zum Ende des Werts; nicht in `$filter`, `$search`, `$apply` und nicht ohne `?` oder `#` im Text (`SPEC-115` Nr. 4). Canary und Matrix bekommen dafür keine eigene Zelle: der Weg in die Ablage ist der der Query-Namen, die Regel fangen die Tests der Zeilen 17 bis 19.

**Match-Key** (`record`, `replay`, Replay-Fallback in `hybrid` gleich; `mock` bildet keinen): ein Request-Body mit einer solchen URL trifft mit jedem Wert denselben Key (`key_redacted`); der Folge-Request zu einem ausgelieferten Link trifft den aufgezeichneten, weil der Wert unter dem Namen in der Query ohnehin zum Marker wird, roh oder `%XX`-kodiert. Das gilt nicht, wo die URL-Regel in der Query eines Links mehr ändert als die Redaction von `raw_query`: dann `ODR-E5001`, im Import endet die Kette `seite_fehlt` (§6, offene Entscheidung 8, hingenommen). Ebenso trifft er nicht, wo die URL-Regel den Pfad eines Links ändert (§6, offene Entscheidung 12, hingenommen). Für Adressen in URL-Headern gilt beim Abspielen dasselbe.

**Folgen im Betrieb:** Das Blättern trifft beim Abspielen, außer bei den Links aus §6 Nr. 8 und 12; Entities, deren Schlüssel sich allein im geschwärzten Teil unterscheiden, sind im Import dieselbe (`ODR-E6101` bei verschiedenen Werten; bei gleichen und `@odata.count` mit beiden ist die Collection `partial`, §6 Nr. 9); die betroffene Seite gilt als geschwärzt und liefert ohne `REPLAY_REDACTED_BODIES=true` `ODR-E5008`. Der ausgelieferte Link trägt `[REDACTED]` im Parameter und keine Benutzerangabe; ein Client, der `[` und `]` in der Query abweist, kann ihm nicht folgen. Falschtreffer in Freitext mit `?code=` oder `//name@` sind möglich. Ein roher `;`, ein gelisteter Name und `=` außerhalb von `$filter`, `$search` und `$apply` ersetzt den Rest des Segments, auch in einem Literal eines verschachtelten `$filter`, in URLs auch im Wert dieser Optionen hinter einer entfallenen Benutzerangabe; eine ältere Aufzeichnung mit einem solchen Namen findet nicht mehr (`SPEC-115` Nr. 4). Der Import übernimmt eine Property mit geschwärztem Link samt Marker. Bestehende Datenverzeichnisse behalten den Klartext und werden neu aufgezeichnet.

**Sendungen an diesen Slice** (Planner, 2026-11-30, `AGENTS.md` §3.13):

- aus den [offenen Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 13: die Berichtigung der Handbuch-Sätze, die B falsch macht (DoD, Punkt 3), und die Zellen des Canary zu URLs im Body (DoD, Punkt 2);
- aus [slice-handbuch-record-replay](../done/slice-handbuch-record-replay.md) §6: der Befund F-10 (Query-Werte in Links innerhalb von Bodies);
- aus [slice-redaction-orte](../done/slice-redaction-orte.md) §1 und [slice-redaction-header-query](../done/slice-redaction-header-query.md) §1: die URLs in Strings eines Bodys;
- aus [slice-redaction-header-query](../done/slice-redaction-header-query.md) §6, offene Entscheidung 3 (Herkunft: Closure von [slice-redaction-orte](../done/slice-redaction-orte.md)): ein gelisteter Query-Name hinter `;`, in `raw_query` wie in der URL-Regel und damit auch in URLs eines Bodys. Der User hat das Härten am 2026-11-30 entschieden („deine Empfehlungen“), der Vertrag steht in `SPEC-115` Nr. 4, die Härtung gehört zu Liefer-Punkt 1 der DoD. Ein `;` im Pfad vor dem `?` bleibt bestätigte Grenze. „`;` beendet“ in Zeile 3 bleibt eine Mutation: `;` beendet keinen Wert.
- aus [slice-redaction-header-query](../done/slice-redaction-header-query.md) §3 (*Umsetzung*): die URL-Regel ist der Byte-Leser `urlLeser` und entscheidet und schreibt je Byte dasselbe Byte; Strings eines Bodys (`SPEC-118` Nr. 13 a, b, d) brauchen einen Schritt mit Zeichen und Rohbytes. Seine Speichergrenze fängt kein Test des Gebers; hier fängt sie Zeile 7.
- aus [slice-redaction-header-query](../done/slice-redaction-header-query.md) §6 Nr. 7, 8 und 9, **bedingt** bei einem Ja des Users ([offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 25, 26, 27; Vorschlag: härten, Antwort steht aus): (a) ein Kopfzeilenname mit Leerzeichen vor dem Doppelpunkt (`Location : …`) wird wie der Name ohne Leerzeichen behandelt; (b) Fragment-Routing `#/access_token=` und `#!access_token=` in Headern mit Adresse wird geschwärzt (ob auch in Adressen im Body, entscheidet der Architect); (c) `?x=1#password=WERT` in der Anfragezeile speichert den Wert nicht und endet nicht mit 500 `ODR-E9001`. Bei Ja schreibt der Architect den Vertrag vor dem Code, die Punkte gehören zu Liefer-Punkt 1 der DoD, und der Planner rechnet die Marke samt Schnittfrage mit ihnen.
- aus [slice-redaction-header-query](../done/slice-redaction-header-query.md) §6 Nr. 6 und 8 bis 14, **bedingt** bei „Grenze“ ([offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 24 und 28 bis 32, ebenso eine der Nummern 25 bis 27, die zur Grenze wird): die Handbuch-Sätze dazu gehören zu Liefer-Punkt 3 der DoD, darunter der Satz „auch im Fragment wie `#access_token=…`“, falls Nr. 26 Grenze wird. Das Lastenheft und die Spezifikation schreibt der Architect. Bei „härten“ zu Nr. 24 oder 28 bis 32 schneidet der Planner.

**Sendungen nach der Verifikation** (Entscheidungen des Users vom 2026-11-30; `AGENTS.md` §3.13):

- aus [offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 33: das Handbuch nennt Leerraum im Parameternamen nicht allein für Header, auch für Adressen in Bodies und `$value`, samt `%20` und `+`, auch in der Query der Anfrage (DoD, Punkt 3; geliefert);
- aus [offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 34: ein Satz in `SPEC-118` Nr. 13 und im Handbuch, dass das Weiterblättern auch bei Änderungen am Pfad bricht, ebenso bei `Location` und `Link` (DoD, Punkt 3; geliefert).

**Stand der bedingten Sendungen beim Start** (Planner, 2026-11-30): die [offenen Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 24 bis 32 sind unbeantwortet. Vorgeschlagen und nicht entschieden ist: härten für Nr. 25 (`Location : …`), Nr. 26 (`#/access_token=`, `#!access_token=`) und Nr. 27 (`#` in der Anfragezeile samt dem 500), Grenze für Nr. 24 und 28 bis 32. Der Slice startet ohne diese Punkte; Tabelle, Block und Marke tragen sie nicht.

- Ein Ja **vor dem ersten Code-Commit** wird beim Architect eingearbeitet: Vertrag, Zeilen der Tabelle, Raster und `produktcode` vor dem Code; danach rechnet der Planner *S* und die Marke neu (Eintrag `ersetzt` mit Grund) und prüft die Schnittfrage (§4). Bis dahin schreibt der Implementer keinen Code.
- Ein Ja **nach dem ersten Code-Commit**: Der Planner schneidet, ob der Punkt hier oder in einem eigenen Slice folgt (§4).
- Liegt beim Handoff zu Nr. 26 **keine Antwort** vor, nennt das Handbuch unter den Adressen in Headern, dass `#/…` und `#!…` stehen bleiben; der Satz zu `#access_token=…` sagt sonst mehr zu als das Binary (Liefer-Punkt 3 der DoD, `LH-RB-04`).

**Stand der bedingten Sendungen in der Fix-Runde** (User, 2026-11-30, „wie empfohlen“; Lastenheft 0.16.0): Nr. 25 bis 27 werden gehärtet, nicht hier: Nr. 25 und 26 in [slice-redaction-restformen](../done/slice-redaction-restformen.md) nach diesem, Nr. 27 in [slice-redaction-raute](../done/slice-redaction-raute.md) neben diesem (Schnitt des Planners, §6, offene Entscheidung 14); der Satz zu `#/…` und `#!…` steht im Handbuch. Nr. 24 und 28 bis 32 sind Klartext-Grenzen: ihre Handbuch-Sätze sind geliefert (Liefer-Punkt 3; Nr. 24 stand schon dort).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Die vier Formen von A: JSON-`$batch` und Eigenschaft im Pfad — [slice-redaction-orte](../done/slice-redaction-orte.md); Header mit URL und Query-Ausgangsliste — [slice-redaction-header-query](../done/slice-redaction-header-query.md); B setzt sie voraus.
- Die Restfälle (a) bis (c) aus den Sendungen ([offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 25 bis 27), nach der Antwort des Users vom 2026-11-30 in eigenen Slices (§6, offene Entscheidungen 3 und 14): (a) und (b) nimmt [slice-redaction-restformen](../done/slice-redaction-restformen.md) an, (c) [slice-redaction-raute](../done/slice-redaction-raute.md).
- Die vom Owner am 2026-11-30 bestätigten Klartext-Grenzen, auch innerhalb eines Links: Pfad und Schlüssel, `$filter`, Freitext ohne URL-Form, nicht gelistete Namen, die drei Fälle der URL-Regel aus §6 und die fünf Randfälle aus [offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 22 (Lastenheft 0.15.0) — Entscheidung, kein Code.
- Die weiteren Punkte aus `2026-11-29-redaction-audit` §5.4 (`$search`, `$apply`, Alias, JSON Patch, Name-Wert-Paare, kodierte Strings, EDMX, `$value` mit Schlüssel als Segment) — am 2026-11-30 als Klartext-Grenzen bestätigt ([offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 14), kein Code.
- Umschreiben der Links auf die Adresse des Dienstes — ein anderer Vorgang als das Schwärzen; absolute Links bleiben bis auf die geschwärzten Werte, wie sie sind.
- Werte, die ein Client in `mock` oder `hybrid` schreibt — Entscheidung des Owners vom 2026-11-27 und 2026-11-28.
- Umschreiben bestehender Datenverzeichnisse — der Slice wirkt allein auf neue Aufzeichnungen.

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

Liefer-Punkte:

- [x] **Redaction** (`LH-FA-14`, `LH-QA-04`): URLs in Strings eines JSON-Bodys werden nach dem Vertrag geschwärzt, streamend mit festem Speicher; ein gelisteter Name hinter `;` wird in `raw_query` und in der URL-Regel geschwärzt (`SPEC-115` Nr. 4, dessen *Stand* und der Fall „ein Parameter hinter `;`“ unter *Ungeprüft* werden nachgezogen); Record und Replay bilden denselben Match-Key; ein Test folgt beim Abspielen mit `REPLAY_REDACTED_BODIES=true` einem geschwärzten Link und trifft den nächsten Austausch, ohne die Einstellung ist die Antwort `ODR-E5008`; je Zusage ein Test mit gesehener Mutation, bei der unbeschränkten Menge nach `AGENTS.md` §3.17.
- [x] **Canary** (`LH-QA-04`, Nachweis zu `LH-RB-04`): `make test-security` führt die Zellen der URLs im Body (jede Annotation aus `2026-11-29-redaction-audit` §6 samt `__next` und `uri`, mit Query, Benutzerangabe und Fragment) mit dem Soll nach dem Vertrag von B (`SPEC-041` Nr. 11, M11 bis M13); die Zahlen in `SPEC-041` und `harness/README.md` stimmen, und die `*Stand:*`-Sätze der gelieferten Regeln in der Spezifikation und in `SPEC-041` sind nachgezogen.
- [x] **Handbuch** (`LH-RB-04`), `make handbuch-check` grün: Im Kapitel *Aufzeichnen und Wiedergeben* sind berichtigt die Absätze *Query-Werte in Links innerhalb eines Bodys* und *Steht ein Link in einem Mitglied*, der Zusatz *nicht in Links im Body* in der Zeile der Query-Parameter unter *Geschwärzte Werte*, der Satz *Die Namen der Tabelle schützen nicht jede Stelle*, unter *Was unterstützt ist* die Zeile *Absolute Links* (unverändert gespeichert gilt dann nicht mehr für geschwärzte Werte) und, falls [slice-redaction-orte](../done/slice-redaction-orte.md) ihn nicht schon entfernt hat, der Punkt zu `url` unter *`$batch` als JSON*. Die Folgen aus §1 stehen dort; weitere Sätze, die B falsch macht, gehören dazu (`AGENTS.md` §3.9). Dazu die Sendungen aus [offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 33 (Leerraum im Parameternamen in Bodies, `$value` und der Query der Anfrage, samt `%20` und `+`) und Nr. 34 (Pfad-Änderungen brechen das Weiterblättern, auch aus `Location` und `Link`; Satz im Handbuch und in `SPEC-118` Nr. 13).

Ohne Zählung:

- [x] Vor dem ersten Code-Commit (Architect): Vertrag in der Spezifikation, der Satz in `LH-FA-14.a` berichtigt, `SPEC-041` fortgeschrieben, Raster in §6 gefüllt.
- [x] `make gates` grün (Beleg und Grenze: §7, *Gates*).
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beleg-Stand zur Erstabnahme ([beleg-erstabnahme](../beleg-erstabnahme.md)) und Roadmap Zeile M7 nachgezogen (Planner, Closure): `LH-QA-04` und `LH-FA-14` verlieren *verletzt* nur, soweit die Messung aus §5 es trägt.
- [x] Beobachtungs-Register (`../observations/`) fortgeschrieben — neues Verzeichnis `BEO-<KUERZEL>/<slug>/` oder eine weitere Datei in dessen `evidence/`; **kein Zaehler wird gesetzt**, er folgt aus den Dateien. Keine Beobachtung angefallen ist ebenfalls eine Antwort und wird in §7 notiert.
- [x] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [x] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen — im Repo **ohne** Wellen-Betrieb hier geprüft, im Repo **mit** Wellen von der nächsten Welle-Closure (auch für Slices ohne Wellen-Zugehörigkeit).

## 3. Plan (vor Code)

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8,
nicht die Antwort: Pfad-Berührung ist nicht hinreichend, und eine
Aussagen-Berührung steht hier gar nicht.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `spec/spezifikation.md`, `harness/vertraege/SPEC-041-test-security.md` | erledigt (Architect, vor dem Code) | Vertrag der Schwärzung im String, Berichtigung in `LH-FA-14.a`, Zellen M11 bis M13 |
| `src/hexagon/model/redaction.go`, `redaction_test.go` | update | `RedigiereQuery`: Name hinter `;` (`SPEC-115` Nr. 4) |
| `src/hexagon/model/redaktor_url.go`, `redaktor.go`, `redaktor_json.go`, `redaktor_text.go` | update | URL-Regel aus [slice-redaction-header-query](../done/slice-redaction-header-query.md) streamend in String und Text; `BodyRegeln.Parameter` |
| `src/hexagon/services/record/capture/`, `src/hexagon/services/replay/key.go`, `src/bootstrap/wurzel.go` | update | `Parameter` an Pipeline und Replay (`SPEC-119`, `SPEC-135` Nr. 7) |
| `src/hexagon/services/baselineimport/` | Test | Ketten mit geschwärztem Link und Property mit Teil-Marker; kein Produktcode (`LH-FA-14.a`) |
| Tests neben den genannten Dateien | neu / update | je Zusage Happy, Boundary, Negative (`LH-FA-14`); Rundlauf des Blätterns |
| `tests/e2e/sicherheit_canary_test.go`, `tests/e2e/sicherheit_suche_test.go`, `harness/README.md` | update | Zellen der Links |
| `docs/user/benutzerhandbuch.md` | update | DoD, Punkt 3 |

Leser des geänderten Verhaltens (`grep` unter `src/`, `tests/`, Architect 2026-11-30, vor A; die Aufrufer von `capture.Standard` hat der Planner nachgelesen): `RedigiereBody` rufen `capture/aufnahme.go` und `replay/key.go`; `capture.Standard` rufen `src/bootstrap/wurzel.go` und `src/hexagon/services/record/capture/konfig_test.go` (die neue Signatur ändert sie); `SPEC-041` Nr. 11 und `sicherheit_*_test.go`. Nach A liest der Implementer die Aufrufer erneut. Die Voraussetzung des Blocks ist erfüllt: [slice-redaction-header-query](../done/slice-redaction-header-query.md) hat die URL-Regel als Byte-Leser `urlLeser` gebaut. Beim Start nachgelesen (Planner, 2026-11-30): die Aufrufer von `RedigiereBody`, `capture.Standard` und `model.BodyRegeln` sind die oben genannten, dazu `services/replay/body_test.go` (im Block); `RedigiereQuery` ruft zusätzlich `src/hexagon/model/schluessel.go` (Match-Key; die Änderung aus Zeile 17 wirkt dort, ohne eigene Änderung an der Datei).

**Tabelle *Zusage · Fänger*** (`AGENTS.md` §3.15; Architect; Testnamen sind Vorgaben):

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| 1 | Jeder Wert-String folgt der URL-Regel (Mitglied, Element, Wurzel, `@`-Annotation), in Request und Response; Mitgliedsnamen und ganz ersetzte Strings nicht (`SPEC-118` Nr. 13) | `TestRedigiereBodyURLStellen` (Schleife über die Stellen, mit Geheimnis-Pfad und gelistetem Namen) | nur Mitglieder; Name mitbehandelt; Elemente ausgenommen | andere |
| 2 | Jedes Zeichen der Regel (`?`, `&`, `#`, `=`, `/`, `@`, jeder Begrenzer, Namenszeichen) wirkt roh und in jeder Escape-Schreibweise gleich (Nr. 13 a) | `TestRedigiereBodyURLEscapes` (Menge der Zeichen × Schreibweisen, aus Bytewerten) | ein Escape zählt als gewöhnliches Zeichen | andere |
| 3 | Im Body gilt die Regel wie `SPEC-115` Nr. 8 im Profil *eingebettet*: Ergebnis gleich der Textregel für jeden Text des Alphabets bis zur Prüflänge, samt dem Zusammenwirken von Parameter und Benutzerangabe (`SPEC-115` Nr. 8 a, b, f) | `TestRedigiereBodyURLWieTextregel` (Orakel ohne Code des Lesers) | `;` beendet; Stringende beendet nicht | andere |
| 4 | Außerhalb des Ersetzten byte-gleich; Marker roh; das beendende Escape bleibt; Benutzerangabe samt Escapes entfällt (Nr. 13 b) | `TestRedigiereBodyURLBytegleich` | beendendes Escape verschluckt | andere |
| 5 | `applied` nur bei Änderung; zweite Anwendung gleich und `none` (Nr. 13 c) | `TestRedigiereBodyURLWiederholung` | Marker zählt als Änderung | andere |
| 6 | Unabhängig von der Zerlegung in Reads (`SPEC-118` Nr. 8) | `TestRedigiereBodyURLZerlegung` (jede Zweiteilung, einzelne Bytes) | Zustand je Read zurückgesetzt | andere |
| 7 | Fester Speicher bei langem String und langer Autorität; 4096 entfernt, 4097 bleibt, in Rohbytes außerhalb ersetzter Werte (Nr. 13 d) | `TestRedigiereBodyURLSpeicher` | String gepuffert; Grenze um eins | andere |
| 8 | Bei jedem Fehler steht kein Byte eines ersetzten Werts und kein zurückgehaltener Abschnitt im `dst` (`SPEC-118` Nr. 9) | `TestRedigiereBodyURLFehlerausgabe` (Abbruch, `syntax`, `utf8`, `zu_gross` an jeder Stelle) | Wert vor dem Fehler geschrieben | andere |
| 9 | `$value`-Text: nicht treffender Name folgt der Regel, treffender wird ganz ersetzt; `Zaehlung`, EDMX unverändert (Nr. 13, 13 e) | `TestRedigiereBodyURLText` | Text ausgenommen | andere |
| 10 | Ohne `Parameter` entfällt allein die Benutzerangabe (`SPEC-118` Kopf) | `TestRedigiereBodyURLOhneParameter` | leere Liste schaltet die Regel ab | andere |
| 11 | `Parameter` kommt in Pipeline, Record, Replay und Start-Verdrahtung an (`SPEC-119`, `SPEC-135` Nr. 7) | `TestAufnahmeParameter`, `TestReplayParameter`, Test der Wurzel | an einer Stelle leer | andere |
| 12 | Rundlauf: Aufzeichnen, Abspielen mit `REPLAY_REDACTED_BODIES=true`, dem Link folgen (Wert roh und `%XX`-kodiert) trifft den nächsten Austausch; ohne die Einstellung `ODR-E5008`; ändert die URL-Regel den Pfad oder die Query über `SPEC-115` Nr. 4 hinaus, `ODR-E5001`, Kette `seite_fehlt`, Wert in `raw_query` (`SPEC-118` Nr. 13); zur Adresse aus einem URL-Header ebenso `ODR-E5001` (`SPEC-115` Nr. 3) | `TestRundlaufGeschwaerzterNextLink`, `TestRundlaufLinkOhneTreffer` | Parameter im Replay nicht ersetzt; Name hinter `?` auch in der Anfrage; `&` vor dem ersten `?` ohne Namen; `//` im Pfad ohne Autorität; `Content-Location` kein URL-Header | andere |
| 13 | Request-Body mit URL: Key beim Record gleich beim Replay, anderer Wert trifft, `key_redacted` (`SPEC-116` Nr. 7) | `TestSchluesselURLImRequestBody` | Replay ohne `Parameter` | andere |
| 14 | Import: Kette mit geschwärztem Folge-Link endet wie ohne Schwärzung; Property und Schlüssel mit Teil-Marker werden übernommen; Schlüssel, die sich allein im geschwärzten Teil unterscheiden, sind dieselbe Entity (`ODR-E6101` bei verschiedenen Werten); eine eigene Session davon hindert den Import der anderen nicht (`LH-FA-14.a`); gleiche Werte und `@odata.count` mit beiden ergeben `partial` (`anzahl_abweichend`) und im Mock `ODR-E6003` | `TestImportGeschwaerzterLink`, `TestImportTeilMarker`, `TestImportSchluesselImGeschwaerztenTeil`, `TestImportEigeneSession` | Teil-Marker als nicht beobachtet; Konflikt still übergangen; ohne `anzahl_abweichend` | andere |
| 15 | Matrix M11 bis M13 auf *geschwärzt*, Literale mit (`SPEC-041` Nr. 11) | `TestSicherheitMatrix` | Regel für Bodies entfernt | andere |
| 16 | Akzeptiert: URL in Mitgliedsnamen, kodierte URL, Benutzerangabe über der Grenze und die weiteren Fälle von `SPEC-115` *Ungeprüft* bleiben Klartext (Grund: Textregel ohne Dekodierung, fester Speicher; Folge: Wert gespeichert; Maß: die dort genannten Klassen) | Matrix M18, soweit dort geführt; `TestKlartextLeerraumAmNamen` hält Leerraum am Namen als Klartext fest (§6 Nr. 11; für URL-Header offen, Nr. 13) | Leerraum am Namen zählt nicht (roh, `%20`, `+`) | andere |
| 17 | `raw_query`: gelisteter Name hinter `;` wird bis zum Segmentende ersetzt, `;` beendet keinen Wert, Segmentschlüssel wirkt daneben, Rest byte-gleich, Paare unverändert, `key_redacted`, Record und Replay gleicher Key (`SPEC-115` Nr. 4) | `TestRedigiereQuerySemikolon` (Beispiele aus Nr. 4; jeder Text über `; = & a t` bis zur Prüflänge gegen ein Orakel ohne Code der Funktion); `TestSchluesselSemikolon` | an `;` zerlegt; `;` beendet Wert; nur Segmentschlüssel verglichen | andere |
| 18 | Im Wert von `$filter`, `$search`, `$apply` (auch `%24filter`, andere ASCII-Schreibweise) beginnt bis `&` kein `;` einen Namen; `$expand` mit Optionen bleibt byte-gleich (`SPEC-115` Nr. 4) | `TestRedigiereQuerySemikolonAusnahmen` (drei Optionen × Schreibweisen, Gegenfall hinter `&`) | Ausnahme entfernt; Ausnahme über `&` hinaus | andere |
| 19 | URL-Regel: dasselbe wie 17 und 18, aber erst hinter `?` oder `#` desselben Texts, ein Begrenzer setzt zurück; Pfad und `Server=a;Password=b` bleiben; ein Folge-Link mit Name hinter `;` trifft den nächsten Austausch (`SPEC-115` Nr. 4, `SPEC-118` Nr. 13) | `TestRedigiereBodyURLSemikolon` (auch URL-Header und `;` in Escape-Schreibweise, aus Bytewerten; die Zeilen *URL-Regel* der Beispiele aus `SPEC-115` Nr. 4; `?$filter=x@y;code=1` bleibt, weil keine Benutzerangabe entfällt; hinter einem Begrenzer ist das nächste `?` wieder das erste; zweite Anwendung gleich ohne Änderung für jeden Text über `?`, `&`, `#`, `;t=`, `=`, `//`, `@`, `t=`, `&$filter=`, Leerzeichen bis zur Prüflänge in beiden Profilen), Fall in `TestRundlaufGeschwaerzterNextLink` | Bedingung `?` oder `#` entfernt; Begrenzer setzt nicht zurück; Ausnahme nur in `raw_query`; Ausnahme überlebt die entfallene Benutzerangabe oder endet an jedem `@`; `?` im ersetzten Wert zählt nicht | andere |

**Umsetzung** (Implementer, 2026-11-30). Die URL-Regel ist weiter ein Leser (`urlLeser`), jetzt über Einheiten: je Einheit das dekodierte Zeichen (für die Regel und den Namen) und die Rohbytes (für Ausgabe, 4096 und Marker-Vergleich). In einem Header ist beides dasselbe Byte; im JSON gibt der Redaktor eine Escape-Folge als eine Einheit und hält ihre Rohbytes nur, solange der Leser zurückhält (Wert, Autorität), sonst gehen sie sofort in die Ausgabe (`SPEC-118` Nr. 9). Der Name wird ab 21 Bytes gehalten (`$search` ganz als `%XX`). Einen freigegebenen Abschnitt (bis rund 18 KiB) schreibt die Ausgabe mit Zwischenleeren; nach einem Fehler von `dst` schreibt sie nichts mehr. Namen ohne `%` vergleicht der Leser ohne Speicherbedarf, damit der Zuwachs auch bei vielen Namen fest bleibt. Neu im Block ist `redaktor_url_body_test.go`. Probe am gebauten Binary (Wegwerf-Programm mit eigenem Upstream, `record`, `import`, `replay`): in 13 Dateien unter `DATA_DIR` und beiden Strömen kein Canary; ohne `REPLAY_REDACTED_BODIES` `ODR-E5008`, mit ihr folgt der Client drei geschwärzten Links (auch maskierte Schrägstriche, `;access_token`, `&`, `%5BREDACTED%5D`), `$value` und `POST` mit anderen Werten treffen. `src/hexagon/model` unter `-race` im Gate-Lauf auf `e0d41c0b`: 234,4 s (`src/bootstrap` 321,5 s; ein Lauf, Messender Implementer, Host-Last 3,9 bis 10,5; Marke 450 s). Größenmarke nach dem Code: Messung 1910 von Marke 2400 (Schätzung 1770), nach der Fix-Runde 2229, nach den Auflagen der Verifikation 2324.

**Mutationen** (Implementer; Klasse *andere*, kein Vertrag über Nebenläufigkeit; je ein Lauf mit `tools/harness/mutationslauf.sh` bei 4 GiB, die letzten zwei von Hand; alle rot):

| Zeile | Mutation → roter Test |
|---|---|
| 1 | Elemente ohne Parameter · Namen wie Werte gelesen (die Namen fehlen in der Ausgabe) · Leser nicht je String zurückgesetzt → `TestRedigiereBodyURLStellen` |
| 2 | Escape als gewöhnliches Zeichen · kurze Escape-Folge undekodiert · Namenspuffer ohne die 21 Bytes · Ausnahme-Vorprüfung ohne `%` → `TestRedigiereBodyURLEscapes` |
| 3 | `;` beendet den Wert · Stringende beendet nicht → `TestRedigiereBodyURLWieTextregel` |
| 4 | beendendes Escape verschluckt · Escape trotz Zurückhaltens sofort geschrieben → `TestRedigiereBodyURLBytegleich` |
| 5 | Marker zählt als Änderung · Marker am dekodierten Zeichen verglichen · Änderung nicht gemeldet → `TestRedigiereBodyURLWiederholung` |
| 6 | Leser je Read zurückgesetzt (JSON, Text) → `TestRedigiereBodyURLZerlegung` |
| 7 | Ausgabe des Lesers nicht geleert · String bis zum Ende gepuffert · Name, Name hinter `;`, Autorität unbegrenzt · Grenze 4097 · `>=` · Grenze in Zeichen statt Rohbytes · freigegebener Abschnitt ohne Zwischenleeren → `TestRedigiereBodyURLSpeicher` |
| 8 | Wert ins `dst` · Autorität sofort geschrieben · Escape in der Autorität sofort geschrieben · Text leert bei `utf8` · zweiter Versuch nach Fehler von `dst` · Fehler beim Freigeben übergangen → `TestRedigiereBodyURLFehlerausgabe` |
| 9 | Text ausgenommen · Status ohne den Leser → `TestRedigiereBodyURLText` |
| 10 | leere Liste schaltet die Benutzerangabe ab → `TestRedigiereBodyURLOhneParameter` |
| 11 | Pipeline ohne `Parameter` · `New` ohne Kopie → `TestAufnahmeParameter`; `Standard` ohne → `TestStandard`; Replay ohne → `TestReplayParameter`; Wurzel mit `nil` → `TestWerteErreichenVerbraucher` (von Hand: das Paket `bootstrap` besteht die Nullprobe des Werkzeugs nicht in seiner Zeit) |
| 12 | Name hinter `;` ohne Wirkung · Änderung im Body nicht gemeldet → `TestRundlaufGeschwaerzterNextLink` |
| 13 | Änderung im Body nicht gemeldet → `TestSchluesselURLImRequestBody` |
| 14 | Teil-Marker als nicht beobachtet → `TestImportTeilMarker`; Name hinter `;` ohne Wirkung → `TestImportGeschwaerzterLink` |
| 15 | Pipeline ohne `Parameter`, am Binary → `TestSicherheitMatrix` (M11 bis M13; von Hand) |
| 17 | nur der Segmentschlüssel · `;` beendet den Wert · leerer Name hinter `;` (`raw_query`, URL-Regel) → `TestRedigiereQuerySemikolon`; nur der Segmentschlüssel → `TestSchluesselSemikolon` |
| 18 | Ausnahme entfernt · Ausnahme über `&` hinaus · Schlüssel ohne Dekodierung → `TestRedigiereQuerySemikolonAusnahmen` |
| 19 | Bedingung `?`/`#` entfernt · Begrenzer setzt nicht zurück · Ausnahme nur in `raw_query` · Ausnahme überlebt die entfallene Angabe (auch `TestURLRegelWiederholung`) · endet an jedem `@` · `?` im Wert zählt nicht · `?` beendet die Ausnahme · `#` beendet sie nicht · jedes `?` setzt sie → `TestRedigiereBodyURLSemikolon` |

Beim ersten Lauf blieben drei Mutationen der Zeilen 7 und 8 grün: im Fixture gehörte das schließende `/` zum letzten Wert, der große Abschnitt wurde nie bei fast vollem Puffer freigegeben. Fixtures berichtigt (`urlGrosserAbschnitt`, Fall *Stringende*), danach rot. **Akzeptierte Negative:** `TestRedigiereBodyURLWieTextregel` führt die Reihen im Profil *eingebettet* bis `urlPrueflaenge`-1 (Zeichen) und -2 (Bausteine) statt bis `urlPrueflaenge`; Grund: jeder Text läuft roh und als `\u`-Folge mit zwei Mengen durch den Redaktor, zweimal; Folge: eine Abweichung des Body-Wegs, die erst ein längerer Text zeigt, bleibt dort grün (der Leser selbst läuft gegen das Orakel bis `urlPrueflaenge`). Unter `-race` misst der Speicher-Test Ströme von 2 MiB statt 9 MiB.

**Fix-Runde** (Implementer, 2026-11-30; Entscheidungen §6 Nr. 3, 8, 9; kein Produktcode geändert). Spezifikation, Handbuch und der Kommentar in der Matrix sind nachgezogen; neu ist `tests/integration/link_folge_test.go` als Festhalter des geltenden Verhaltens. Mutationen (Klasse *andere*, `tools/harness/mutationslauf.sh` bei 4 GiB, je ein Prozess, Messender Implementer; 12 von 12 rot):

| Zeile | Mutation → roter Test |
|---|---|
| 12 | Benutzerangabe im Body bleibt · Name hinter `?` auch in `raw_query` · Name hinter `?` allein in `$filter` in `raw_query` · Wert in `raw_query` nur bis `?` · nur bis `//` · fehlende Folgeseite als `key_redacted` → `TestRundlaufLinkOhneTreffer` |
| 14 | Konflikt still · gleiche Werte als Konflikt · im Body trifft kein Name · im Body trifft auch `land` → `TestImportSchluesselImGeschwaerztenTeil`; Konflikt still · Header der Session ignoriert → `TestImportEigeneSession` |

Das Merkmal aus `SPEC-118` Nr. 13 (*Folge im Betrieb*) ist zusätzlich mit einem Wegwerf-Generator gegen `RedigiereBody` und `RedigiereQuery` gelesen: Bausteine `?`, `&`, `;`, `=`, `//`, `@`, `/`, `t`, `t=`, `$filter=`, `x`, `a=` bis Länge 5, absoluter und relativer Link, 542 904 Texte. Jede Abweichung des Keys hatte eine entfallene Benutzerangabe (acht davon mit `@` in einem ersetzten Wert) oder einen Namen hinter einem weiteren `?`; stand das Merkmal auch nach Nr. 4 der Anfrage noch im Text, wich der Key immer ab. **Prüfgrenze** (akzeptiertes Negativ): kein committeter Generator, die Test-Datei führt zehn Fälle; Folge: eine weitere Form, in der die URL-Regel mehr ändert als Nr. 4, bleibt dort grün und der Folge-Link trifft nicht (Replay-Miss, kein neuer Klartext im Link). Die Handbuch-Sätze zu Nr. 28 bis 32 sind am gebauten Binary mit einem Wegwerf-Programm belegt (`record`, `import`, `replay`; Header und Body, gefaltete Zeile, Zeile ohne Doppelpunkt, Gegenfälle geschwärzt); sie führen keinen Test, es sind Grenzen ohne Zusage.

**Auflagen der Verifikation** (Implementer, 2026-11-30; `2026-11-30-slice-redaction-body-links-verifikation`, V-1 bis V-4; kein Produktcode). Handbuch und Spezifikation beschreiben das geltende Verhalten; das Lastenheft ändert der Slice nicht. `tests/integration/link_folge_test.go` hält es fest: Pfad-Änderungen und die Query-Fälle je aus dem Body und aus sechs URL-Headern der Antwort, `@odata.count` bei zusammengefallenen Entities, Leerraum am Namen. Mutationen (Klasse *andere*; Wegwerf-Skript im Container ohne Netz und Mount bei 4 GiB und 4 CPU, je ein Prozess, Messender Implementer; 8 von 8 aus dem benannten Grund rot):

| Zeile | Mutation → roter Test |
|---|---|
| 12 | `&` vor dem ersten `?` beginnt keinen Namen · eine Autorität beginnt nur am Anfang des Texts · `Content-Location` ist kein URL-Header → `TestRundlaufLinkOhneTreffer` |
| 14 | ohne `anzahl_abweichend` → `TestImportSchluesselImGeschwaerztenTeil` |
| 16 | roher Leerraum am Namen zählt nicht · `%20` am Namen zählt nicht · `+` zählt nicht in `raw_query` · `+` zählt nicht in der URL-Regel → `TestKlartextLeerraumAmNamen` |

Am gebauten Binary (Wegwerf-Programm mit eigenem Upstream, `record`, `import`, `replay`): zu den Pfad- und Query-Formen aus V-2, auch ohne Query im Link, antwortet die Anfrage aus `Location`, `Content-Location`, `Link`, `Refresh`, `OData-EntityId`, `OData-Location` und dem Body-Link `ODR-E5001`, die Kontrollen mit 200; Leerraum am Namen (roh und kodiert, auch Tabulator, `%09` und NBSP) steht in Antwort, Anfrage und `$value` im Klartext, kodiert auch in `raw_query` und `Location`; ein gelisteter Name ohne Leerraum steht nicht im Klartext. **Prüfgrenze** (akzeptiertes Negativ): die Formen sind eine Auswahl ohne Generator; Folge: eine weitere Form, in der die Regel einen Pfad ändert oder einen Namen verfehlt, nennt kein Test.

**Größenmarke** (Teil des Architect: `pfad`, `produktcode`, `fakes`; Teil des Planner: `basis`, `schaetzung`, `marke`):

```groessenmarke
pfad: src/hexagon/model/redaction.go
pfad: src/hexagon/model/redaction_test.go
pfad: src/hexagon/model/redaktor.go
pfad: src/hexagon/model/redaktor_json.go
pfad: src/hexagon/model/redaktor_text.go
pfad: src/hexagon/model/redaktor_url.go
pfad: src/hexagon/model/redaktor_url_test.go
pfad: src/hexagon/model/redaktor_url_body_test.go
pfad: src/hexagon/model/redaktor_test.go
pfad: src/hexagon/model/redaktor_text_test.go
pfad: src/hexagon/model/schluessel_test.go
pfad: src/hexagon/model/urlpruefung_voll_test.go
pfad: src/hexagon/model/urlpruefung_detektor_test.go
pfad: src/hexagon/model/export_test.go
pfad: src/hexagon/services/record
pfad: src/hexagon/services/replay
pfad: src/hexagon/services/baselineimport
pfad: src/bootstrap/wurzel.go
pfad: src/bootstrap/wurzel_test.go
pfad: tests/e2e
pfad: tests/integration
produktcode: 250
fakes: 0
basis: 297a7cf2
schaetzung: 1770
marke: 2400
```

Marke beim Start gesetzt (Planner, 2026-11-30, `SPEC-128` Nr. 1): 19 Zeilen `andere`, `produktcode` 250, `fakes` 0 ergeben *S* = 1770 und *M* = 2400. Die Schnittfrage gilt für *S* (ab 2223), nicht für *M*: keine. Mit dem Fall hinter `;` (Zeilen 17 bis 19, 40 Zeilen mehr Produktcode) stieg die Schätzung des Architect von 1490 auf 1770. `basis` ist der Stand von `main` beim Start, nach dem Merge von [slice-redaction-header-query](../done/slice-redaction-header-query.md). Neu im Block sind die drei Testdateien der URL-Regel (§4). Der Implementer ergänzt jede weitere Datei, die er anlegt oder ändert und die der Block nicht deckt (`AGENTS.md` §3.9). `redaction.go` und `redaction_test.go` teilt der Block mit [slice-redaction-header-query](../done/slice-redaction-header-query.md) in `done/`. Unter `src/bootstrap/` nennt der Block Dateien statt des Verzeichnisses (Planner, 2026-11-30; [slice-expand-ausfuehrung](../open/slice-expand-ausfuehrung.md) nennt das Verzeichnis, `SPEC-128` Nr. 11); legt der Implementer dort eine weitere Datei an oder ändert eine, ergänzt er sie im Block. Die Verzeichnisse `src/hexagon/services/record`, `src/hexagon/services/replay`, `tests/e2e` und `tests/integration` teilt der Block mit den beiden Teilen von A, die vor diesem Slice in `done/` liegen; unter `tests/integration` nennen [slice-expand-ausfuehrung](../open/slice-expand-ausfuehrung.md) und [slice-v2-rundlauf](../done/slice-v2-rundlauf.md) einzelne Dateien (`SPEC-128` Nr. 10 g).

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): [slice-redaction-orte](../done/slice-redaction-orte.md) (gemeinsamer Redaktor, Matrix des Canary, Handbuch-Kapitel) und danach [slice-redaction-header-query](../done/slice-redaction-header-query.md) (URL-Regel) liegen in `done/` **und sind nach `main` gemergt**, der Architect ist fertig, der Planner hat im Block `basis` auf den Stand von `main` nach diesem Merge gesetzt und die Größenmarke dazu (`schaetzung`, `marke`), und kein anderer Slice der Gate-Kette oder des Handbuchs liegt in `in-progress/` ([Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln) Nr. 7). Die Antwort auf die [offenen Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 24 bis 32 ist keine Start-Bedingung; der Planner liest sie beim Start. Kommt ein Ja zum Härten nach dem ersten Code-Commit, schneidet er, ob der Punkt hier oder in einem eigenen Slice folgt. Beim Start prüft er den Block auch gegen die Testdateien der URL-Regel, die der Geber angelegt hat (`urlpruefung_voll_test.go`, `urlpruefung_detektor_test.go`, `export_test.go` unter `src/hexagon/model/`).

**Beim Start geprüft** (Planner, 2026-11-30, `main` `297a7cf2`): [slice-redaction-orte](../done/slice-redaction-orte.md) und [slice-redaction-header-query](../done/slice-redaction-header-query.md) liegen in `done/` und sind gemergt (Merge `2fba47b9`); in `in-progress/` liegt kein anderer Slice; der Vertrag für den Fall hinter `;` (`SPEC-115` Nr. 4) und für URLs in Bodies (`SPEC-118` Nr. 13) steht; die Antwort auf Nr. 24 bis 32 fehlt (§1).

**Größe:** Marke 2400 Zeilen (Summe aus `git diff --numstat 297a7cf2..<letzter Commit des Slice>` über die Pfade des Blocks, Tests eingeschlossen; *S* = 1770, keine Schnittfrage). Ein Schnitt beim Handoff ist nicht vorab benannt: nach dem Code wird gemessen und mit Grund berichtet (`AGENTS.md` §3.14). Wächst die Tabelle vor dem ersten Code-Commit durch ein Ja zum Härten (§1) auf *S* ab 2223, wird vor dem Code geschnitten; Kandidaten, die den Byte-Leser der URL-Regel nicht berühren, sind der Name mit Leerzeichen (Nr. 25) und das `#` in der Anfragezeile (Nr. 27), nicht das Fragment-Routing (Nr. 26). Ob sie auch sonst keinen Mechanismus mit dem Rest teilen, prüft der Schnitt. Die grobe Angabe des Audits (700 bis 1000 Zeilen) ist keine Marke.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): Die Schwärzung verlangt eine eigene Regel im Import oder in der Coverage, die der Vertrag nicht nennt.
- `in-progress` → `open` (blockiert — Carveout?): Die Schwärzung lässt sich nicht mit festem Speicher oder nur mit Verlust des Weiterblätterns umsetzen, oder sie bricht den Import von Aufzeichnungen, die heute importierbar sind; die Frage geht an den User.

**Beantwortet** (User, 2026-11-30, „wie empfohlen“): beide Fälle der zweiten Rückführung sind eingetreten und hingenommen (§6, offene Entscheidungen 8 und 9, je Weg a); der Slice geht nicht zurück.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Die DoD ist vollständig, `make test-security` und `make gates` sind grün, Review und Verifikation liegen vor, der Zweig ist gemergt und die Closure-Notiz trägt den Lerneintrag. Weil B die Formen aus `2026-11-29-redaction-audit` §4.1, Stufe 1 bis 3, abschließt, misst der Verifier diese Zellen am gebauten Binary und nennt je Zelle das Ergebnis; was klar bleibt und weder bestätigte Grenze noch offene Frage ist, geht als Befund an den Planner. Danach, außerhalb der DoD: im Integrationsschritt `make gegenproben` mit neuem Stempel; der Lasttest `abnahme` (`LH-QA-01`, Bedingung von M7) folgt auf den letzten Härtungs-Slice. B ist nicht der letzte: [slice-redaction-raute](../done/slice-redaction-raute.md) und [slice-redaction-restformen](../done/slice-redaction-restformen.md) stehen aus.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

**Fragen an den Architect** (vor dem ersten Code-Commit, `AGENTS.md` §3.12):

1. Welche Strings — **Ausgang:** entschieden, `SPEC-118` Nr. 13: jeder Wert-String, Request wie Response, und der Text von `$value`; nicht Mitgliedsnamen (offene Entscheidung unten), `$count` (nur Ziffern), EDMX (offene Entscheidungen Nr. 14).
2. Grammatik — **Ausgang:** entschieden, `SPEC-115` Nr. 4 und 8 und `SPEC-118` Nr. 13 a bis e: Anfang `?`, `&`, `#`, hinter `?` oder `#` zusätzlich `;` (nicht in `$filter`, `$search`, `$apply`); Name einmal `%XX`-dekodiert; Ende `&`, `#`, im Body auch jeder Begrenzer; `;` beendet keinen Wert; `;token=` vor dem `?` gehört zum Pfad (bestätigte Grenze); Idempotenz und Zerlegung in Reads.
3. Benutzerangabe und Fragment — **Ausgang:** abgedeckt: die Benutzerangabe entfällt ohne Marker (ein Marker dort ergäbe keine gültige URL), das Fragment ist über `#` erfasst, soweit es `name=` trägt.
4. Import und Coverage — **Ausgang:** entschieden, `LH-FA-14.a` *Redaction und Import*: nicht beobachtet ist genau der Marker; ein Teil-Marker ist ein gewöhnlicher Wert, auch in einem Schlüssel; `@odata.id`, `editLink`, `__metadata.uri` liest der Import nicht; die Ketten enden wie ohne Schwärzung (heute schon `key_redacted` bei redigierter Folge-Query, nicht `link_redigiert`). Keine neue Regel im Import.
5. Replay — **Ausgang:** entschieden, `SPEC-118` Nr. 13: jeder Austausch, dessen Antwort sich änderte, braucht `REPLAY_REDACTED_BODIES=true`, auch unter `strict`; der Folge-Request trifft denselben Key, roh oder `%XX`-kodiert (Einschränkung: offene Entscheidung 8).

**Offene Entscheidungen** (`AGENTS.md` §3.13; keine blockiert den Start):

1. **Neue Klartext-Fälle**: URL in einem Mitgliedsnamen; URL `%XX`- oder HTML-kodiert in einer anderen; Benutzerangabe mit unkodiertem `/`, `?`, `#` oder über 4096 Bytes. Dieselbe Frage steht in [slice-redaction-header-query](../done/slice-redaction-header-query.md) §6. — **Ausgang:** entschieden (User, 2026-11-30): anerkannte Klartext-Grenzen, `LH-FA-14.a` und Lastenheft `LH-FA-14` Out-of-Scope.
2. **Gelisteter Query-Name hinter `;`** (Sendung in §1): härten oder Klartext-Grenze? — **Ausgang:** entschieden (User, 2026-11-30): härten; Vertrag `SPEC-115` Nr. 4 ([offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 21). Keine neue Klartext-Grenze und keine ADR.
3. **Härten oder Grenze für die Formen aus [offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 24 bis 32** (Sendungen in §1; Planner beim Start, 2026-11-30): vorgeschlagen ist härten für Nr. 25 bis 27, Grenze für Nr. 24 und 28 bis 32. — **Ausgang:** entschieden (User, 2026-11-30, „wie empfohlen“; Antworten in den [offenen Entscheidungen](../README.md#frühere-liste-offener-entscheidungen)): Nr. 25 bis 27 gehen nicht in diesen Slice: Nr. 25 und 26 an [slice-redaction-restformen](../done/slice-redaction-restformen.md) danach, Nr. 27 an [slice-redaction-raute](../done/slice-redaction-raute.md) daneben (offene Entscheidung 14; Vertrag steht, mit diesem Slice nicht geliefert). Nr. 24 und 28 bis 32 sind Klartext-Grenzen; für sie gilt die bedingte Sendung „bei Grenze“ aus §1: Handbuch-Sätze, DoD Liefer-Punkt 3, geliefert.
4. **Widerspruch zwischen `SPEC-115` Nr. 4 (Ausnahme i) und Nr. 8 e** (Implementer, 2026-11-30, vor dem Code; gilt für die URL-Header und für `SPEC-118` Nr. 13 samt c, nicht für `raw_query`). Steht der Schlüssel `$filter`, `$search` oder `$apply`, der die Ausnahme setzt, in einer Benutzerangabe, die entfällt, so wirkt die Ausnahme in der ersten Anwendung und in der zweiten nicht: `?//u&$filter=x@h;token=y` wird `?//h;token=y`, die zweite Anwendung ergibt `?//h;token=[REDACTED]` und meldet eine Änderung; Nr. 8 e und Nr. 4 (*Wiederholung*) sagen dasselbe Ergebnis ohne Änderung zu. Messung an einem Wegwerf-Prototyp (die Regel aus `redaktor_url.go` mit Nr. 4 wörtlich): über jede Folge von 14 Bausteinen (`?`, `&`, `#`, `;`, `=`, `/`, `//`, `@`, `t`, `t=`, `$filter=`, `&$filter=`, `;t=`, Leerzeichen) bis 7, Parameter `t`, je Profil 113 522 235 Texte, nicht wiederholbar 7 634 (*einzeln*) und 6 763 (*eingebettet*). Zur Wahl, Vorschlag a: (a) die Ausnahme (i) entfällt zusammen mit der Benutzerangabe, die den Schlüssel enthält, der sie setzte (am Prototyp über dieselbe Menge 0 nicht wiederholbar; ersetzt wird dabei nie weniger); (b) Nr. 8 e nimmt diese Form als Negativ aus; (c) die Ausnahme (i) gilt in der URL-Regel nicht. — **Ausgang:** entschieden (Architect, 2026-11-30), `SPEC-115` Nr. 4: eine vereinfachte Form von a. Die Ausnahme (i) endet in der URL-Regel an **jedem** `@`, mit dem eine Benutzerangabe entfällt, gleich wo der Schlüssel steht (Gründe und verworfene Wege dort). Der Leser braucht dafür keinen weiteren Zustand. Nachgemessen an einer Kopie des Prototyps (Tiefe 6 statt 7, dazu zwei weitere Mengen bis Tiefe 5 und 8, beide Profile, und 11 070 Texte um die Grenze von 4096 Bytes): wörtlich nicht wiederholbar, mit a und mit der Entscheidung je 0. Gegenüber der wörtlichen Regel bleibt in je 3 von 19 173 961 Texten der dritten Menge je Profil Text hinter `&` stehen, weil ein jetzt ersetzter Wert ein `//` enthält (Folge im Betrieb in `SPEC-115` Nr. 4); a hat dort ebenso viele. Prüfgrenze und Folge: die Messung belegt die Wiederholbarkeit nur bis zu diesen Längen, den Fänger führt Zeile 19.
5. **Lesart zu `SPEC-115` Nr. 4 (i) und (ii)** (Implementer, 2026-11-30): zählt ein `?` in einem ersetzten Wert als `?`, das „stand“, und als „erstes `?`“? `&token=a?b&x;password=c` ergibt bei Ja `&token=[REDACTED]&x;password=[REDACTED]`, bei Nein bleibt `c` stehen. Vorschlag: Ja (Wortlaut „stand“, Erkennung am Eingabetext, im Zweifel wird mehr redigiert). — **Ausgang:** entschieden (Architect, 2026-11-30): ja, `SPEC-115` Nr. 4: für (i) und (ii) zählt jedes `?` der Eingabe, auch eines in einem ersetzten Wert.
6. **Wortlaut `SPEC-118` Nr. 11 b** (Implementer, 2026-11-30): der Satz „Gleicht `Name` keinem Muster, geht der Inhalt byte-gleich nach `dst`, Status `none`“ nennt die Ausnahme aus Nr. 13 nicht (Nr. 5 nennt sie für JSON). Verstanden wird Nr. 13 als Ausnahme. — **Ausgang:** entschieden (Architect, 2026-11-30): Nr. 13 ist die Ausnahme; `SPEC-118` Nr. 11 b und d samt *Ungeprüft* nennen sie jetzt.
7. **`&amp;token=` hinter einem rohen `?` oder `#`** (Implementer, 2026-11-30, beim Umsetzen): nach `SPEC-115` Nr. 4 beginnt das `;` der Zeichenreferenz einen Namen, `?a=1&amp;token=v` wird also geschwärzt (*Folge im Betrieb* dort: roher `;`, gelisteter Name und `=`). Der Satz unter *Ungeprüft* in `SPEC-115` und die Zelle M18 von `SPEC-041` führten diese Form als Klartext; mit der Regel stimmt das nur ohne rohes `?` oder `#` davor. Umgesetzt: der Code folgt Nr. 4, der Satz unter *Ungeprüft* nennt die Einschränkung, die Fixture von M18 trägt das `?` kodiert (`%3F`), das Handbuch nennt beides. Die Zeile *eine URL mit selbst `%XX`- oder HTML-kodierten Trennzeichen* unter den bestätigten Grenzen in `LH-FA-14.a` und im Lastenheft ist unverändert: das Lastenheft erlaubt dort Klartext und verlangt ihn nicht, der Satz „wird im Klartext gespeichert“ in `LH-FA-14.a` sagt für diese eine Form mehr zu. — **Ausgang:** entschieden (Architect, 2026-11-30, Review F-4): der Code bleibt; `LH-FA-14.a` sagt jetzt „darf“ statt „wird“ im Klartext und nennt die Form unter der Tabelle, `SPEC-115` *Ungeprüft* nennt dazu `&#38;token=` (das `#` zählt selbst); `SPEC-041` M18 stimmt unverändert, das Lastenheft ebenso.
8. **Weiterblättern bricht für Links, deren Query die URL-Regel anders ändert als die Redaction der Anfrage** (Review F-1, HIGH; I-2). Die Menge: in der Query eines Links (a) eine entfallende Benutzerangabe (`//…@`, auch als Überschwärzung in `$filter=…'http://a.example'…'x@y.example'`) und (b) ein gelisteter Name hinter `?` innerhalb eines Werts (`returnUrl=/cb?token=`, `??token=`, auch in `$filter`). Die Folgeanfrage ist dann `ODR-E5001`, im Import endet die Kette `seite_fehlt` (`partial`); es wird nie ein falscher Stand als vollständig ausgewiesen, und kein neuer Wert steht im gespeicherten Link. `Location` und `Link` verhalten sich seit [slice-redaction-header-query](../done/slice-redaction-header-query.md) so (gleicher Leser; am Binary gemessen, Nr. 12). §4 führt den Verlust als Frage an den User. Wege:
   - **a (Empfehlung): hinnehmen und benennen.** Kein Code; Sätze in `SPEC-118` Nr. 13, `LH-FA-14.a` und Handbuch (unten). Lastenheft unberührt. Folge: wer solche Links bekommt, kann ihnen beim Abspielen nicht folgen; eine Einstellung dagegen gibt es nicht.
   - **b: `raw_query` nach der ganzen URL-Regel.** Verworfen empfohlen: die Benutzerangabe reicht über `&` und `=` (`SPEC-115` Nr. 8 b), aus `?redirect_uri=https://h&$top=1&u=a@corp` würde `?redirect_uri=https://corp`; Parameter verschwinden aus Ablage und Match-Key, verschiedene Anfragen fänden dieselbe Antwort (aus dem Vertrag abgeleitet, nicht gemessen). Schlösse [offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 30, aber nur für unkodiert gesendete Adressen.
   - **c: nur der Name hinter `?` gilt auch in `raw_query`** (innerhalb eines Segments, ohne `$filter`, `$search`, `$apply`; ohne Benutzerangabe). Heilt den Teil `returnUrl=/cb?token=` von (b) und I-2, schließt nebenbei Nr. 29 und den Token-Teil von Nr. 30; (a) bleibt. Nur für einen Client, der die innere Adresse unkodiert zurücksendet; kodiert er sie, trifft er weiter nicht. Folge: Anfragen, die sich allein dort unterscheiden, teilen den Key; ältere Aufzeichnungen damit werden neu aufgezeichnet. Aufwand klein (Code, Tests mit Orakel, `SPEC-115` Nr. 4, Handbuch; Marke neu prüfen).
   - **d: die URL-Regel in Bodies enger** (in der Query keine inneren Adressen). Verworfen empfohlen: neuer Klartext in gespeicherten Links (`returnUrl=/cb?token=WERT`, `next=//name:WERT@h`), den kein Punkt des Lastenhefts erlaubt.

   — **Ausgang:** entschieden (User, 2026-11-30, „wie empfohlen“): Weg a, hingenommen und benannt; nachgezogen in der Fix-Runde (§3). Zwei Abweichungen des Implementers vom Wortlaut unten, beide am Test gelesen: die Spezifikation nimmt die Werte aus, die Nr. 4 der Anfrage ohnehin ersetzt (`token=a?password=…` und `token=//u@h` treffen), und nennt `??token=` mit („hinter einem weiteren `?`“ statt „innerhalb eines Werts“); das Handbuch trägt die Ausnahme als eigenen Satz und den Filter in der kodierten Schreibweise. Der Wortlaut:
   - `SPEC-118` Nr. 13, *Folge im Betrieb*, statt „Der Folge-Request zum ausgelieferten Link trifft denselben Key wie der aufgezeichnete: …“: „Der Folge-Request zum ausgelieferten Link trifft denselben Key wie der aufgezeichnete, soweit die URL-Regel die Query des Links allein dort ändert, wo auch `SPEC-115` Nr. 4 die der Anfrage ändert: der Wert unter dem Namen wird in der Query ohnehin durch den Marker ersetzt, gleich ob der Client ihn roh oder `%XX`-kodiert sendet; Benutzerangabe und Fragment der Adresse selbst gehen nicht in den Key. Er trifft nicht, wo in der Query eine Benutzerangabe entfällt (`//…@`, auch als Überschwärzung in `$filter`) oder ein gelisteter Name hinter einem `?` innerhalb eines Werts steht (`returnUrl=/cb?token=`, auch in `$filter`): dann `ODR-E5001`, im Import endet die Kette `seite_fehlt`. Der Wert, den ein Client beim Aufzeichnen mit diesem Link sendet, steht in `raw_query` unredigiert, soweit Nr. 4 ihn nicht trifft.“
   - `LH-FA-14.a`, hinter „die Enden der Kette bleiben, wie sie ohne Redaction des Links wären“: „, außer wo die Folgeanfrage den Key nicht trifft (`SPEC-118` Nr. 13): dort endet die Kette `seite_fehlt`“.
   - Handbuch, *Adressen in Bodies*, beim Weiterblättern: „Das gilt nicht, wenn in der Query des Links selbst eine Adresse steht, bei der etwas ersetzt wird: eine Benutzerangabe (auch wenn ein Filter wie `…'http://a.example' or Mail eq 'x@y.example'` nur so aussieht) oder ein gelisteter Name hinter einem zweiten `?`. Dann findet die Anfrage zum Link nichts (`ODR-E5001`), und nach `import` bleibt die Collection unvollständig.“
9. **Import scheitert als Ganzes bei Schlüsseln, die sich allein im ersetzten Teil unterscheiden** (Review F-3, MEDIUM; `…?code=DE` und `…?code=FR` mit verschiedenen Werten: `ODR-E6101`, vorher importierbar). Betroffen sind nur neu aufgezeichnete Sessions mit Adressen als Schlüsselwert; bestehende Datenverzeichnisse bleiben. Fachlich belegbar sind von der Ausgangsliste `code` und `key` (zugleich übliche Geheimnisse: OAuth-Code, Funktions- und API-Schlüssel), weniger `sig`, `signature`, `token`. Gleichen sich auch alle übrigen Werte, werden die Entities zu einer: ohne `@odata.count` bleibt die Coverage dabei `complete`, mit `@odata.count` ist sie `partial` (`anzahl_abweichend`, V-3; `TestImportSchluesselImGeschwaerztenTeil`). Wege:
   - **a (Empfehlung): hinnehmen und im Handbuch sagen.** Kein Code; Abhilfe: das betroffene Entity-Set in einer eigenen Session aufzeichnen und diese nicht importieren (ein Import nimmt eine Session). Lastenheft unberührt (`LH-FA-18` Negative verlangt bei widersprüchlichen Werten den Fehler).
   - **b: `code` und `key` aus der Ausgangsliste, ganz oder nur für Bodies.** Neuer Klartext (Anmelde-Codes, API-Schlüssel in Links); ändert ausgeliefertes Verhalten und den Canary. Nicht empfohlen. Der Betreiber kann einen Namen der Liste nicht selbst entfernen (`SPEC-110` Nr. 1).
   - **c: Schlüssel anders behandeln.** Beim Aufzeichnen nicht möglich (der Redaktor liest ohne `$metadata`, welche Eigenschaft Schlüssel ist, kennt er nicht). Beim Import möglich (solche Entities auslassen, Coverage `partial`, statt abzubrechen): eine neue Import-Regel, nach §4 Rückführung und eigener Slice.

   — **Ausgang:** entschieden (User, 2026-11-30, „wie empfohlen“): Weg a; Handbuch samt Abhilfe in der Fix-Runde, dazu der Verweis in der Zeile `ODR-E6101` der Fehlerbilder. Am Test gelesen: gleiche Werte ergeben eine Entity, auf einer Seite wie auf zwei; die andere Session importiert (§3, Zeile 14). Der Wortlaut für das Handbuch, hinter „gelten als dieselbe“: „Haben sie verschiedene Werte, scheitert der ganze Import (`ODR-E6101`); sind alle Werte gleich, bleibt nur eine Entity. Zeichne ein solches Entity-Set in einer eigenen Session auf und importiere diese nicht.“
10. **Auftrag an den Implementer** (Review F-2, HIGH): der Kommentar in `tests/e2e/sicherheit_matrix_test.go` („hinter einem rohen `?` begänne das `;` …“) sagt im Indikativ, was die Fixture ist (`AGENTS.md` §3.7). — **Ausgang:** erledigt (Fix-Runde, 2026-11-30).
11. **Leerraum am Parameternamen in Adressen** (Verifikation V-1 und V-4): härten oder Klartext-Grenze? Im Klartext steht der Wert (a) bei rohem Leerraum in Strings eines Bodys und im Text von `$value` (`password =`, `& token=`, `? access_token=`, Tabulator, Zeilenumbruch), (b) bei `%20` oder `+` im Namen dort und (c) in `raw_query`. Handbuch und `TestKlartextLeerraumAmNamen` führen alle drei. — **Ausgang:** entschieden (User, 2026-11-30): bestätigte Klartext-Grenze, keine Härtung ([offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 33; Lastenheft 0.17.0, `LH-FA-14.a`). Die Sendung (Handbuch) ist geliefert (§1).
12. **Weiterblättern bricht auch durch Änderungen am Pfad eines Links** (Verifikation V-2): dokumentieren oder härten? Ein `&` mit gelistetem Namen im Pfad ersetzt Rest und Query, ein `//…@` im Pfad entfällt; die Anfrage ist `ODR-E5001`, im Import `seite_fehlt`. Zu Adressen in URL-Headern wie `Location` und `Link` ist die Anfrage in diesen und den Fällen aus Nr. 8 ebenso `ODR-E5001`. Ein neu gespeichertes Geheimnis entsteht nicht. — **Ausgang:** entschieden (User, 2026-11-30): so lassen und dokumentieren, keine Härtung ([offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 34). Die Sendung (Satz in `SPEC-118` Nr. 13 und im Handbuch) ist geliefert (§1).
13. **`%20` oder `+` im Namen in einem URL-Header** (`Location: …?access_token%20=`, am Binary im Klartext): Lastenheft 0.17.0 und `LH-FA-14.a` nennen den kodierten Leerraum für Bodies, `$value` und die Query der Anfrage; ihre Zeile für Kopfzeilen sagt „Leerraum“ mit unkodierten Beispielen. Zählt der kodierte dort mit (Wortlaut), oder ist er eine eigene Grenze oder eine Härtung? Handbuch und `TestKlartextLeerraumAmNamen` führen das Verhalten. — **Ausgang:** offen; **Adresse:** fachlicher Owner, einzeln erfragt ([offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 36). **Vorschlag** (Empfehlung des Orchestrators): bekannte Grenze wie die übrigen Leerraum-Fälle, keine Härtung; die Bestätigung des Users zu genau diesem Punkt steht aus. Allein bei Bestätigung folgt der Nachtrag ins Lastenheft und in `LH-FA-14.a` (Architect, Nr. 37).
14. **Nehmer der Sendung (c) und „letzter Härtungs-Slice“** ([slice-redaction-raute](../done/slice-redaction-raute.md) §6, offene Entscheidung 4): §1, §5 und offene Entscheidung 3 dieses Plans nannten für (a) bis (c) allein [slice-redaction-restformen](../done/slice-redaction-restformen.md), der (c) ausschließt (`AGENTS.md` §3.13), und B als letzten Härtungs-Slice. — **Ausgang:** erledigt (Planner, Closure): (c) liegt bei raute, das sie in §1 mit dieser Herkunft führt; die drei Stellen sind berichtigt.
15. **Spezifikationssätze des Implementers ohne Architect-Blick** (Planner, Closure): Die Fix-Runde (`3958c837`) und die Auflagen der Verifikation (`cb6770d4`, `2c99d1ae`) ändern `LH-FA-14.a`, `SPEC-115` (Nr. 3, *Ungeprüft*), `SPEC-118` Nr. 13 und die Änderungs-Tabelle der Spezifikation; Entscheidungen des Users liegen darunter (offene Entscheidungen 8, 11, 12), den Wortlaut hat kein Architect gelesen, und nach `cb6770d4` kein Review. — **Ausgang:** offen; **Adresse:** Architect nach dem Merge ([offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 37).

**Risiken** (Ausgang gesetzt bei der Closure, Planner, 2026-11-30):

- Mehr Antworten als erwartet gelten als geschwärzt (jeder Link mit `?key=`, `?code=` oder `?sig=`), und das Abspielen verlangt häufig `REPLAY_REDACTED_BODIES=true`. — **Ausgang:** weiter offen. Die Folge ist gebaut und im Handbuch genannt; wie häufig sie bei echten Diensten eintritt, misst kein Lauf. Register: `BEO-REPO/mass-einer-haertungsfolge-ungemessen`.
- Der Import bricht oder maskiert Werte, die bisher übernommen wurden. — **Ausgang:** eingetreten: Schlüssel, die sich allein im ersetzten Teil unterscheiden, lassen den Import mit `ODR-E6101` scheitern (Review F-3), bei gleichen Werten und `@odata.count` wird die Collection `partial` (Verifikation V-3). Vom User hingenommen (offene Entscheidung 9); Handbuch samt Abhilfe, Fänger `TestImportSchluesselImGeschwaerztenTeil`. Kein Carveout (kein Gate rot), kein Folge-Slice.
- Die Menge der Schreibweisen ist unbeschränkt; die Härtung deckt die gemessenen Formen, nicht die Klasse (`BEO-REPO/fix-deckt-die-genannte-mutation-nicht-die-klasse`, `BEO-REPO/unbeschraenkte-menge-ohne-benannte-pruefgrenze`). — **Ausgang:** weiter offen. Gegen den Wortlaut der URL-Regel fanden Review und Verifikation keinen gespeicherten Wert; außerhalb des Wortlauts fand die Probe Formen (V-1, V-4), die als Grenze anerkannt sind (offene Entscheidung 11); der Fall in Kopfzeilen ist offen (13). Register: `BEO-REPO/klartext-form-ausserhalb-des-regelwortlauts-erst-an-der-probe`.
- Der Leser in jedem String verschlechtert den Durchsatz; der Lasttest misst Replay und Mock, nicht das Aufzeichnen. Stichprobe des Reviews (I-1): JSON-Bodies von 8 MiB etwa 50 bis 60 statt 135 bis 205 MB/s, Speicher fest. — **Ausgang:** weiter offen. Der Verlust ist in der Stichprobe gemessen; ob er im Betrieb zählt, ist offen: keine Anforderung begrenzt den Durchsatz beim Aufzeichnen, kein Lauf misst ihn. Register: `BEO-REPO/mass-einer-haertungsfolge-ungemessen`.
- Ein Handbuch-Satz bleibt falsch stehen (`BEO-REPO/berichtigung-erreicht-nicht-jede-stelle`). — **Ausgang:** eingetreten: Sätze zum Weiterblättern und zum Leerraum sagten mehr zu als das Binary (Review F-1, Verifikation V-1 und V-2), berichtigt in `3958c837`, `cb6770d4` und `2c99d1ae`; die Berichtigungen nach der Verifikation sind nicht erneut geprüft.
- Ein Link, dessen `$filter` selbst `?name=` mit gelistetem Namen trägt, wird nach der URL-Regel geschwärzt, die Anfrage des Clients in `raw_query` dort nicht; der Folge-Request trifft dann nicht (Replay-Miss; der Wert der Folgeanfrage steht in `raw_query`). Ein `#` gehört nicht zur Query. Hingenommen (§6, offene Entscheidung 8); Fänger: `TestRundlaufLinkOhneTreffer`. — **Ausgang:** eingetreten: am gebauten Binary `ODR-E5001` (Review F-1, Verifikation, *Handbuch-Sätze*), vom User hingenommen. Kein Carveout, kein Folge-Slice.

**Randformen** (`AGENTS.md` §3.16):

| Operation | fehlender Wert | leerer Wert | unbekannter oder fremder Wert | Abbruch | Wiederholung |
|---|---|---|---|---|---|
| URL im String eines Bodys schwärzen | ohne Anfang oder `//` unverändert (`SPEC-115` Nr. 8 a, b); `Parameter` leer (`SPEC-118` Kopf) | leerer String unverändert; `?token=` wird Marker (`SPEC-115` Nr. 8 a) | nicht gelisteter Name bleibt; ungültiges `%XX` im Namen: unverändert verglichen (Nr. 8 a) | `SPEC-118` Nr. 7, 9 | `SPEC-118` Nr. 13 c |
| Match-Key des Folge-Requests bilden | Client lässt den Parameter weg: anderer Key (`SPEC-116` Nr. 4) | `token=` wird Marker (`SPEC-115` Nr. 4) | anderer Wert: gleicher Key (`SPEC-118` Nr. 13, Folge) | `SPEC-135` Nr. 7 c | gleiche Folge-Requests: Wahl nach `SPEC-135` Nr. 9 |
| Geschwärzten Body abspielen | `REPLAY_REDACTED_BODIES` ungesetzt: `ODR-E5008` (`SPEC-083`, `SPEC-117`) | leer ist der Default (`SPEC-110` Nr. 1) | fremder Wert: `ODR-E2001` (`SPEC-110` Nr. 3) | gilt nicht: ausgeliefert wie jeder gespeicherte Body (`SPEC-135` Nr. 12) | `SPEC-135` Nr. 9 |
| Geschwärzten Body importieren | kein Link: nichts anders (`LH-FA-14.a`) | Property genau der Marker: nicht beobachtet (`LH-FA-14.a`) | Teil-Marker, auch im Schlüssel: gewöhnlicher Wert (`LH-FA-14.a`) | gilt nicht: der Import-Abbruch ist unverändert (`SPEC-127`) | gilt nicht: die Wiederholung eines Imports ist unverändert (`SPEC-127`) |
| Namen hinter `;` schwärzen | `;name` ohne `=`: unverändert (`SPEC-115` Nr. 4) | `;token=` wird Marker; leerer Name (`;=x`, `;;`) trifft nie (Nr. 4) | nicht gelisteter Name, `%3B`, `$filter`/`$search`/`$apply`, ohne `?` oder `#` in der URL-Regel: unverändert (Nr. 4) | gilt nicht für `raw_query` (reine Funktion); im Body `SPEC-118` Nr. 7, 9 | zweite Anwendung gleich (Nr. 4) |

**Zusatztabelle** (Paare und Modi):

| Fall | Entscheidung | Fänger |
|---|---|---|
| gelisteter JSON-Name oder Geheimnis-Pfad und URL im String | ganzer String wird Marker (`SPEC-118` Nr. 13) | Zeile 1 |
| ersetzter Wert und späterer Verstoß | Body verworfen, kein Byte des Werts (`SPEC-118` Nr. 9) | Zeile 8 |
| gelisteter Segmentschlüssel und gelisteter Name hinter `;` | der ganze Wert wird ersetzt (`SPEC-115` Nr. 4) | Zeile 17 |
| `;` in `$filter` und dahinter `&` mit gelistetem Namen hinter `;` | Ausnahme endet am `&` (`SPEC-115` Nr. 4) | Zeile 18 |
| Ausnahme für `$filter` und entfallende Benutzerangabe | Ausnahme endet am `@` (`SPEC-115` Nr. 4) | Zeile 19 |
| `?` in einem ersetzten Wert und gelisteter Name hinter `;` danach | das `?` zählt (`SPEC-115` Nr. 4) | Zeile 19 |
| `record` | Regel in beiden Richtungen | Zeilen 11, 13, 15 |
| `replay` | gleicher Key, Auslieferung nur mit der Einstellung | Zeilen 12, 13 |
| Link, dessen Pfad die URL-Regel oder dessen Query sie über `SPEC-115` Nr. 4 hinaus ändert | `ODR-E5001`, im Import `seite_fehlt` (`SPEC-118` Nr. 13) | Zeile 12 |
| dieselbe Adresse in einem URL-Header | Anfrage dazu `ODR-E5001` (`SPEC-115` Nr. 3) | Zeile 12 |
| Schlüssel, die sich allein im geschwärzten Teil unterscheiden | dieselbe Entity; verschiedene Werte `ODR-E6101` (`LH-FA-14.a`) | Zeile 14 |
| `mock` | gilt nicht: kein Match-Key, Geschriebenes wird nicht redigiert (`SPEC-053`) | akzeptiertes Negativ |
| `hybrid` | Replay-Fallback wie `replay`; Upstream-Fallback speichert nichts | Zeile 13 (gemeinsamer Aufruf; ohne eigenen Fall am Modus: akzeptiert) |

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

**Closure** (Planner, 2026-11-30, Zweig `slice-redaction-body-links`, Stand `2c99d1ae`; `main` `ae7efb94` ist enthalten). Geliefert: in jedem Wert-String eines JSON-Bodys, in Anfrage und Antwort, und im Text von `$value` werden die Werte gelisteter Query-Namen ersetzt und die Benutzerangabe entfernt (`SPEC-118` Nr. 13); ein gelisteter Name hinter `;` wird in `raw_query` und in der URL-Regel geschwärzt (`SPEC-115` Nr. 4); Record und Replay bilden denselben Match-Key; eine so geänderte Antwort braucht beim Abspielen `REPLAY_REDACTED_BODIES=true`; `make test-security` führt die Matrix mit 513 geschwärzten, 41 verworfenen und 37 Klartext-Zellen; das Handbuch beschreibt die Regel, die Fälle ohne Treffer beim Weiterblättern, die Folge für den Import und die Klartext-Grenzen. Hingenommen und benannt: Folge-Anfragen ohne Treffer (offene Entscheidungen 8 und 12), Import bei Schlüsseln im ersetzten Teil (9), Leerraum am Namen (11). Benannt und nicht entschieden: `%20` und `+` im Namen in Kopfzeilen (13).

**Beleg-Stand** (`LH-FA-14`, `LH-QA-04`; geführt in [beleg-erstabnahme](../beleg-erstabnahme.md)):

- **Belegt durch B,** nur für neue Aufzeichnungen: gelistete Query-Namen und die Benutzerangabe in Adressen in Bodies und `$value`, damit die Annotationen aus dem Audit samt `__next` und `uri`; ein gelisteter Name hinter `;`. Fänger: Tests zu den Zeilen der Tabelle in §3, Canary und Matrix (M11 bis M13); dazu die Verifikation auf `a7b1e7c5`: die 102 Zellen aus `2026-11-29-redaction-audit` §4.1, Stufe 1 bis 3, stehen am gebauten Binary nicht im Klartext. Der Produktcode ist seither unverändert.
- **Offen bis raute:** ein rohes `#` in der Anfragezeile (500 `ODR-E9001`, Wert in `raw_query`; `SPEC-136` Nr. 4 j; [slice-redaction-raute](../done/slice-redaction-raute.md)).
- **Offen bis restformen:** Kopfzeilenname mit Leerzeichen vor dem Doppelpunkt (`SPEC-115` Nr. 2) und Fragment-Routing `#/name=`, `#!name=` (Nr. 8 a; [slice-redaction-restformen](../done/slice-redaction-restformen.md)).
- `LH-FA-14` und `LH-QA-04` sind damit **weiter nicht erfüllt**; die drei Formen sind keine Grenzen.
- **Nicht entschieden:** `%20` und `+` im Namen in einer Kopfzeile mit Adresse stehen im Klartext; das Lastenheft nennt den Fall nicht ausdrücklich, und der User hat ihn nicht als Grenze bestätigt (offene Entscheidung 13).

**Befunde** (je ein Lauf, keine zweite Runde): Review `2026-11-30-slice-redaction-body-links-review` (2 HIGH, 1 MEDIUM, 1 LOW, 2 INFO), Verifikation `2026-11-30-slice-redaction-body-links-verifikation` (2 MEDIUM, 1 LOW, 1 INFO).

- F-1 (HIGH) und F-3 (MEDIUM): vom User hingenommen (offene Entscheidungen 8 und 9), benannt und mit Festhalter-Tests. F-2 (HIGH): behoben (10). F-4 (LOW): entschieden (7). I-1: Risiko *Durchsatz*. I-2: bestätigte Grenze ([offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 30).
- V-1 (MEDIUM) und V-4 (INFO): Grenze (11); V-2 (MEDIUM): dokumentiert (12); V-3 (LOW): Handbuch nachgezogen. Die Auflagen sind in `cb6770d4` und `2c99d1ae` umgesetzt, ohne Produktcode, und **nicht erneut geprüft**.

**Gates:** Der Stempel unter `.harness/state/` (HEAD `d5f1e9c9`, geschrieben 19:37, vor dem Commit) trägt den Inhalts-Hash, den der Arbeitsbaum von `2c99d1ae` hat (von der Closure nachgerechnet). Die Closure hat den Lauf nicht wiederholt und kennt seine Ausgabe nicht. Frisch (`--no-cache-filter`) belegt sind `test` und `race` allein durch die Verifikation auf `a7b1e7c5`; danach ist `tests/integration/link_folge_test.go` geändert, und ob die Stufen im letzten Lauf ausgeführt wurden oder aus dem Schicht-Cache kamen, ist nicht belegt. Unter `-race` maß die Verifikation `src/hexagon/model` mit 261,1 s und `src/bootstrap` mit 338,2 s (ein Lauf, Last 3,9 vorher, 8,0 nachher), beide unter der Marke 450 s. Für die Änderungen der Closure (nur Doku) sind `make docs-check`, `make zeichen-check` und `make groessenmarke` gefahren. `make gegenproben` ist nicht gefahren; ein CI-Lauf liegt nicht vor.

**Größe:** 2324 Zeilen von Marke 2400 (Summe aus `git diff --numstat 297a7cf2..2c99d1ae` über die Pfade des Blocks; *S* = 1770). Kein Eintrag `ueberschreitung`. Die Messung liegt vor dem Merge von [slice-redaction-raute](../done/slice-redaction-raute.md): `main` `ae7efb94` trägt dessen Code nicht, die Frage aus dessen §6 (offene Entscheidung 3) tritt für diesen Plan nicht ein.

**Abweichung zu §5:** *der Zweig ist gemergt* ist beim Wechsel nach `done/` noch nicht erfüllt; der Merge gehört dem Integrationsschritt.

**Lerneintrag** (`modul-05-planning-harness.md` §Closure- und Lerneintrag-Regeln; keine Regel ist verkörpert, darum kein Anker):

- Benannte Spec-Lücke (`LH-FA-14`, `LH-FA-04`): Den gespeicherten Link schreibt die URL-Regel, die Folge-Anfrage liest die Redaction der Anfrage, und die Spezifikation sagte den Treffer zu, ohne beide Regeln als Paar über die Klasse der Links zu halten. Review fand die Abweichung in der Query, die Verifikation danach im Pfad. Die Ausnahmen sind jetzt benannt; einen Generator über die Klasse führt das Repo nicht (§3, *Prüfgrenze*).
- Benannte Spec-Lücke (`LH-QA-04`): Die Antwort zu kodiertem Leerraum nannte Bodies, `$value` und die Query der Anfrage, nicht die Kopfzeile mit Adresse (offene Entscheidung 13).
- Neuer Sensor: `TestRundlaufLinkOhneTreffer` und `TestKlartextLeerraumAmNamen` (`tests/integration/link_folge_test.go`) halten die hingenommenen Folgen fest; ändert sich das Verhalten, wird ein Test rot, und die Sätze in Spezifikation und Handbuch sind nachzuziehen.
- Gezählt, nicht verkörpert: Ein Zweig, dessen Nachbar-Slice vor dem Code geschnitten wird, trägt die alte Adresse weiter (offene Entscheidung 14).

**Register:** je eine Datei `evidence/slice-redaction-body-links.md` in `BEO-REPO/schreiber-und-leser-nicht-als-paar-geprueft` (F-1), `folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (F-3, V-3), `universalaussage-im-vertrag-ungeprueft` (F-4, V-2, offene Entscheidung 4), `klartext-form-ausserhalb-des-regelwortlauts-erst-an-der-probe` (V-1, V-4), `antwort-des-owners-auf-weniger-faelle-als-der-vertrag-traegt` (offene Entscheidung 13), `berichtigung-erreicht-nicht-jede-stelle` (offene Entscheidung 14) und den neuen `kommentar-beschreibt-die-verworfene-alternative` (F-2) und `mass-einer-haertungsfolge-ungemessen` (zwei Risiken). `folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` stand schon über der Schwelle; ihr Ausgang gehört dem Lese-Schritt der nächsten Welle-Closure. Keine Beobachtung erreicht mit diesem Slice neu die Schwelle.

**Paarungen:** Anker: kein Feld `liegt in`, nichts zu paaren. Folge-Slice: [slice-redaction-raute](../done/slice-redaction-raute.md) und [slice-redaction-restformen](../done/slice-redaction-restformen.md) bestehen als Dateien und führen ihre Sendungen in §1. Register: jede genannte Kennung besteht als Verzeichnis mit `evidence/`.

**Offen für den Integrationsschritt:** Merge nach `main` (textuelle Überschneidung mit [slice-redaction-raute](../done/slice-redaction-raute.md) in Handbuch, Spezifikation und in dessen Plan durch den Verweis-Nachzug), danach `make gates` im Hauptbaum mit frisch ausgeführten Stufen `test` und `race`, `make gegenproben` samt Stempel (`src` und `tests` sind Eingabe), die Frage an den User zu [offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 36, der Architect zu Nr. 37 (Lastenheft-Teil allein bei Bestätigung), CI-Lauf nach einem Push auf Anweisung des Users. Der Lasttest `abnahme` folgt auf den letzten Härtungs-Slice (Roadmap, M7). [slice-redaction-restformen](../done/slice-redaction-restformen.md) wird mit dem Merge startbar.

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

**Vorgelagert — Sub-Area-Wahl prüfen:** Berührt ist allein die deklarierte Sub-Area `*` (Kürzel `REPO`, `harness/conventions.md`).

**Vorgelagert — offene Beobachtungen sichten** (Zähler = Dateien unter `evidence/`, Stand beim Start am 2026-11-30, nach der Closure von [slice-redaction-header-query](../done/slice-redaction-header-query.md)):

- `BEO-REPO/luecke-gegen-die-anforderung-erst-beim-beschreiben-gefunden` (1×, offen): der Anlass der Härtung.
- `BEO-REPO/klartext-form-ausserhalb-des-regelwortlauts-erst-an-der-probe` (1×, offen): die Formen außerhalb des Wortlauts fand erst die Probe am gebauten Binary; hier die Messung aus §5.
- `BEO-REPO/antwort-des-owners-auf-weniger-faelle-als-der-vertrag-traegt` (1×, offen): bestätigt sind die Grenzen in `LH-FA-14.a`, nicht die weiteren Fälle unter *Ungeprüft* in `SPEC-115`.
- `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (4×, offen): Schwelle erreicht, Ausgang beim Lese-Schritt der nächsten Welle-Closure; die Folgen aus §1 gehören ins Handbuch.
- Verkörpert und hier einschlägig: `BEO-REPO/vertrag-sagt-mehr-zu-als-ein-gate-prueft` (98), `BEO-REPO/fix-deckt-die-genannte-mutation-nicht-die-klasse` (86), `BEO-REPO/berichtigung-erreicht-nicht-jede-stelle` (64), `BEO-REPO/randform-erst-im-review-entschieden` (49), `BEO-REPO/unbeschraenkte-menge-ohne-benannte-pruefgrenze` (43), `BEO-REPO/menge-ohne-ihre-positionen` (31), `BEO-REPO/akzeptiertes-negativ-ohne-folge` (23), `BEO-REPO/fixture-gleicht-dem-wert-der-mutation` (18), `BEO-REPO/menge-im-plan-weicht-vom-orakel-des-tests-ab` (14), `BEO-REPO/werkzeug-eingabe-setzt-escape-in-zeichen-um` (5; Zeile 2 und 19 bauen Escapes aus Bytewerten), `BEO-REPO/anpassung-eines-bestehenden-tests-lockert-seinen-faenger` (5), `BEO-REPO/schreiber-und-leser-nicht-als-paar-geprueft` (3).
- `BEO-REPO/nullprobe-grenze-unter-der-paketlaufzeit` (18×, geplant in [slice-mutationslauf-modulwurzel](../open/slice-mutationslauf-modulwurzel.md)) und `BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze` (6×): die erzeugenden Tests von `src/hexagon/model` verlängern das Paket; die Prüflänge je Bau-Variante steht in den Dateien `urlpruefung_*_test.go`.
- `BEO-REPO/bedingter-blockpfad-zaehlt-fremde-zeilen` (7×, geplant): die Verzeichnisse des Blocks zählen Zeilen anderer Arbeit auf `main` mit, wenn der Zweig `main` nach `basis` aufnimmt.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
