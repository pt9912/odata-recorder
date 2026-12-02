# Slice slice-redaction-header-query: Redaction in Header-Werten mit URL und in den neuen Query-Namen

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** ohne Welle, aus demselben Grund wie beim Vorgänger [slice-redaction-orte](../done/slice-redaction-orte.md).

**Bezug:** `LH-QA-04` (Datensicherheit), `LH-FA-14` (Schutz sensibler Aufzeichnungsdaten), `LH-RB-04` (Schutz von Daten und Zugangsdaten). Keine ADR.

**Berührte Spec-Stellen:** `LH-FA-14.a` in der Spezifikation · `SPEC-045` (Matrix der Replayfähigkeit) · `SPEC-084` (Ausgangsliste der Query) · `SPEC-115` Nr. 3 und 8 (URL-Header, URL-Regel) · `SPEC-110` Nr. 6 (Form der Query-Namen) · `SPEC-118` Nr. 13 b und d (zieht mit der URL-Regel mit) · `SPEC-116` Nr. 5 (Vary) · `SPEC-135` Nr. 13 (Auslieferung) · `SPEC-041` Nr. 4, 6 und 11 (`harness/vertraege/`, Security-Tests).
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie.

**Verantwortlich:** pt9912 (Zweig slice-redaction-header-query)

**Autor:** pt9912. **Datum:** 2026-11-30.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Beim Aufzeichnen legt der Dienst in Header-Werten, die eine Adresse tragen, und unter den vier neuen Query-Namen keinen Klartext eines gelisteten Geheimnisses mehr ab, und Record und Replay bilden weiter denselben Match-Key.

**Herkunft:** Teil II des Slice A der Härtung. Der fachliche Owner hat A und B vor `Accepted` des Lastenhefts entschieden (User, 2026-11-30, Antwort „a und b, ja“; Grundlage `2026-11-29-redaction-audit` §4.1, §5.1, §5.4, §6). Der Planner hat A vor dem ersten Code-Commit nach dem Vorschlag des Architect geschnitten (`AGENTS.md` §3.14): Teil I ist [slice-redaction-orte](../done/slice-redaction-orte.md), Teil II dieser Slice.

**Die zwei Formen** (Regeln im Einzelnen in der Spezifikation; die Nummern 3 und 4 sind die Zählung von A):

- **Form 3, Header mit URL.** In `Location`, `Content-Location`, `Link`, `Refresh`, `OData-EntityId`, `OData-Location`, `Referer` und `X-Original-URL` werden die Werte gelisteter Parameter (auch im Fragment) geschwärzt und die Benutzerangabe entfernt (`SPEC-115` Nr. 3, 8). `X-Original-URL` nennt `2026-11-29-redaction-audit` §3.2 als Klartext, §5.1 nicht; er gehört zu den Kopfzeilen mit Adressen.
- **Form 4, Query-Ausgangsliste** zusätzlich mit `password`, `passwd`, `secret`, `refresh_token` (`SPEC-084`).

**Match-Key** (`record`, `replay`, Replay-Fallback in `hybrid` gleich; `mock` bildet keinen Key und redigiert nicht): Anfragen, die sich allein in den neuen Query-Namen unterscheiden, teilen den Key; ein URL-Header wirkt nur als Vary-Header.

**Folgen im Betrieb:** Die Benutzerangabe eines URL-Headers fehlt auch beim Abspielen, und der Marker steht in ausgelieferten URLs; bestehende Datenverzeichnisse behalten den Klartext und werden neu aufgezeichnet, und Anfragen mit betroffenen Werten finden alte Aufzeichnungen nicht mehr. Steht ein gelisteter Name in der Autorität einer URL, kann ihr Host mit entfallen (`http://[REDACTED]`), und ein Eintrag mit `//` in `REDACT_QUERY_PARAMS` beendet den Start mit `ODR-E2001` (`SPEC-110` Nr. 6).

**Sendungen an diesen Slice** (Planner, 2026-11-30, `AGENTS.md` §3.13):

- aus den [offenen Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 13: die Berichtigung der Handbuch-Sätze, die dieser Teil falsch macht (DoD, Punkt 3), und die Canary-Stellen der neuen Query-Namen samt den Matrix-Zellen der Header (DoD, Punkt 2);
- aus [slice-handbuch-record-replay](../done/slice-handbuch-record-replay.md) §6: der Befund V-3 (Benutzerangabe und Fragment in `Location`);
- aus [slice-redaction-orte](../done/slice-redaction-orte.md) §1: die Formen 3 und 4;
- aus der Closure von [slice-redaction-orte](../done/slice-redaction-orte.md): bedingt bei einem Ja des Users auf [offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 21. Beim Start (2026-11-30) liegt keine Antwort vor; die Sendung ist an [slice-redaction-body-links](../done/slice-redaction-body-links.md) §1 weitergegeben (§6, offene Entscheidung 3).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- JSON-`$batch` und die Eigenschaft im Pfad (Formen 1 und 2) sowie der Aufbau der Matrix — [slice-redaction-orte](../done/slice-redaction-orte.md); dieser Slice stellt in der Matrix allein das Soll seiner Zellen um.
- Ein gelisteter Query-Name hinter `;` (`?x=1;access_token=…`), in `raw_query` wie in der URL-Regel: entschieden (User, 2026-11-30, [offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 21, `SPEC-115` Nr. 4 *Name hinter `;`*), geliefert mit [slice-redaction-body-links](../done/slice-redaction-body-links.md).
- Query-Werte in URLs innerhalb von Strings eines Bodys (Befund F-10) — [slice-redaction-body-links](../done/slice-redaction-body-links.md); ein eigener Mechanismus (streamender Leser in jedem String) mit eigener Folge für das Abspielen.
- Weitere URL-Header oder eine konfigurierbare Menge — die Menge ist fest (`SPEC-115` Nr. 3, Entscheidung); `REDACT_HEADERS` ersetzt jeden weiteren Header ganz.
- Die vom Owner am 2026-11-30 bestätigten Klartext-Grenzen (Pfad und Schlüssel, `$filter`, Freitext, nicht gelistete Namen und die drei Fälle der URL-Regel aus §6), dazu die weiteren Punkte aus `2026-11-29-redaction-audit` §5.4 ([offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 14) — Entscheidung, kein Code.
- `token`, `code`, `key`, `sig`, `authorization`, `cookie` in die Ausgangsliste der JSON-Namen — oft Fachfelder (`2026-11-29-redaction-audit` §5.1, nicht empfohlen).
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

- [x] **Redaction** (`LH-FA-14`, `LH-QA-04`): die Formen 3 und 4 aus §1 wirken im Aufzeichnen, und Record, Replay und der Replay-Fallback in `hybrid` bilden denselben Match-Key; je Zusage ein Test mit gesehener Mutation (`AGENTS.md` §3.10, §3.15), bei der unbeschränkten Menge der URL-Regel nach `AGENTS.md` §3.17.
- [x] **Canary** (`LH-QA-04`, Nachweis zu `LH-RB-04`): `make test-security` führt 106 Stellen und 2912 Suchzellen (`SPEC-041` Nr. 4, 6), die Matrix stellt M8, M9 und die Zellen der neuen Query-Namen auf *geschwärzt* (`SPEC-041` Nr. 11); die Zahlen in `SPEC-041` und in `harness/README.md` (Stellen und Zahlen der Matrix) stimmen, und der Satz *Stand* dort und die `*Stand:*`-Sätze der gelieferten Regeln in der Spezifikation sind nachgezogen.
- [x] **Handbuch** (`LH-RB-04`), `make handbuch-check` grün: Im Kapitel *Aufzeichnen und Wiedergeben* sind berichtigt der Absatz *`Location` und `Content-Location`*; in der Tabelle unter *Geschwärzte Werte* die Zeile der Query-Parameter; im Absatz *Nicht geschwärzt werden außerdem* die anderen Header und die anderen Query-Parameter; beim Abspielen der Punkt zu `Location`; der Satz *Die Namen der Tabelle schützen nicht jede Stelle*; in der Tabelle der Konfiguration die Zeile `REDACT_QUERY_PARAMS` (kein `//` im Namen). Weitere Sätze, die dieser Teil falsch macht (etwa in *Welche Antwort beim Abspielen kommt* und unter *Fehlerbilder*), gehören dazu (`AGENTS.md` §3.9).

Ohne Zählung:

- [x] Vor dem ersten Code-Commit (Architect, für den ungeschnittenen Plan): Vertrag in der Spezifikation, `SPEC-041` fortgeschrieben, Raster in §6 gefüllt.
- [x] `make gates` grün (Stempel auf dem Inhalt von `aa84c6fd`, §7 *Gates*).
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beleg-Stand zur Erstabnahme ([beleg-erstabnahme](../beleg-erstabnahme.md), *Redaction*) und Roadmap Zeile M7 nachgezogen (Planner, Closure); `LH-QA-04` und `LH-FA-14` bleiben bis zur Closure von [slice-redaction-body-links](../done/slice-redaction-body-links.md) und bis zur Antwort auf die offenen Entscheidungen Nr. 24 bis 32 nicht belegt.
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
| `spec/spezifikation.md`, `harness/vertraege/SPEC-041-test-security.md` | erledigt (Architect, vor dem Code) | Vertrag der Formen 3 und 4, Zahlen des Canary |
| `src/hexagon/model/redaction.go`, neu `redaktor_url.go` | update / neu | URL-Regel (`SPEC-115` Nr. 8) und URL-Header (Nr. 3) |
| `src/hexagon/services/record/` | update / prüfen | `ende.go` ruft die Header-Redaction; Tests der Header |
| `src/hexagon/services/replay/` | update / prüfen | URL-Header in der Antwort (`SPEC-135` Nr. 13) |
| `src/bootstrap/konfig_werte.go` | update | Ausgangsliste der Query-Namen; `istQueryName` weist einen Namen mit `//` ab (`SPEC-110` Nr. 6) |
| `src/bootstrap/konfig_test.go`, `m4_konfig_klassen_test.go`, `admin_inspektion_test.go` | update | `konfig_test.go` und `admin_inspektion_test.go` führen die Ausgangsliste der Query als Literal (13 Namen), `konfig_test.go` dazu `TestKonfigQueryNameDoppelschraeg`; `m4_konfig_klassen_test.go` liest die Listen (unverändert) |
| Tests neben den genannten Dateien, `src/hexagon/model/schluessel_test.go` | update / neu | je Zusage Happy, Boundary, Negative (`LH-FA-14`) |
| `tests/e2e/sicherheit_canary_test.go`, `sicherheit_suche_test.go`, Matrix, `harness/README.md` | update | 106 Stellen, Matrix-Zellen, Zeile des Ziels |
| `docs/user/benutzerhandbuch.md` | update | DoD, Punkt 3 |

Leser des geänderten Verhaltens (`grep` unter `src/`, `tests/`, Planner 2026-11-30): `RedigiereHeader` rufen `model/schluessel.go` und `services/record/ende.go`; `SPEC-041` Nr. 4, 6 und `sicherheit_suche_test.go` tragen die Zahlen der Listen und Stellen (9 Query-Namen, 94 Stellen), `harness/README.md` die 94, `src/bootstrap/konfig_test.go` die neun Namen; unter `tests/` und `src/` fand die Suche keine Anfrage mit `password=`, `passwd=`, `secret=` oder `refresh_token=` in der Query. Nach dem Merge von Teil I nachgelesen (Planner, 2026-11-30, `grep`): `harness/README.md` führt in der Zeile von `make test-security` neben den 94 Stellen die Zahlen der Matrix (99 geschwärzt, 41 verworfen, 451 Klartext), die dieser Teil verschiebt; `tests/e2e/sicherheit_matrix_test.go` führt die noch nicht gelieferten Zellen der URL-Header und Query-Namen unter der Konstante `sicherheitOffenURL`; `RedigiereQuery` und `RedigiereHeader` rufen `model/schluessel.go`, `RedigiereHeader` auch `services/record/ende.go`. Die Liste ist keine Messung der Leser; der Implementer ergänzt sie.

**Voraussetzung des Folge-Slice** (Architect): [slice-redaction-body-links](../done/slice-redaction-body-links.md) setzt voraus, dass die URL-Regel hier als Byte-Leser gebaut wird, den er in Strings eines Bodys streamend nutzt. Baut der Implementer sie anders, nennt er es im Plan und im Bericht (§6, Risiko).

**Schnitt** (Planner, 2026-11-30, vor dem Code): Naht und Aufteilung nach dem Vorschlag des Architect. Der ungeschnittene Plan lag bei *S* = 2785 über der Schnittgrenze (`SPEC-128` Nr. 1); die zwei Teile teilen keinen Produktmechanismus. Reihenfolge: [slice-redaction-orte](../done/slice-redaction-orte.md), dieser, [slice-redaction-body-links](../done/slice-redaction-body-links.md).

**Tabelle *Zusage · Fänger*** (`AGENTS.md` §3.15; Architect; Testnamen sind Vorgaben, die der Implementer im Plan nachzieht; Orakel und Erwartungen entstehen im Test ohne Code der Redaction):

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| II1 | URL-Header: die acht Namen, jede Schreibweise, Request und Response; ein neunter Header bleibt (`SPEC-115` Nr. 3) | `TestRedigiereHeaderURLHeader` (Schleife über die Menge) | ein Name fehlt | andere |
| II2 | Parameter: Anfang `?`, `&`, `#`; Name `%XX` (genau einmal dekodiert, auch der Schlüssel der Query, Nr. 4), ungültig, ohne `=`; leerer Wert; Ende `&`, `#`, Textende; `;`, `,`, `'`, `?` beenden nicht; Namen am Eingabetext erkannt; im ersetzten Wert beginnt weder Name noch Autorität (`SPEC-115` Nr. 8 a) | `TestURLRegelParameter` (Alphabet bis zur Prüflänge, Orakel ohne Code der Regel; Beispiele `?token=a//b&u@h`, `//h&a@b=v`), `TestNameEinmalDekodiert`, `TestNameEinmalDekodiertAlphabet` | `;` beendet; `#` kein Anfang; Name ohne Dekodierung; zweimal dekodiert; `//` im Wert beginnt eine Autorität; Namen erst nach dem Entfernen erkannt | andere |
| II3 | Benutzerangabe entfällt bis zum letzten `@`, ohne Marker, auch relativ `//`; ohne `@` unverändert; Autorität hinter jedem `/` nach `/` im Ergebnis, über `&` hinweg; letztes `@` in einem ersetzten Wert: Rest des Werts entfällt, Marker (Nr. 8 b) | `TestURLRegelBenutzerangabe` (jede Zeile der Beispiele Nr. 8 f) und das Orakel von II2 | Marker statt Entfernen; erstes `@`; nur nicht überlappende `//`; `&` beendet die Autorität; ohne Marker beim `@` im Wert; erst Benutzerangabe, dann Parameter | andere |
| II4 | Grenzen: Abschnitt 4096 entfernt, 4097 bleibt, Bytes ersetzter Werte nicht gezählt (Fall `//h&token=`, 5000 mal `x`, `&b@y` ergibt `//y`); ein früher entferntes `@` bleibt entfernt, samt Marker; Name am Dreifachen des längsten Parameters (Nr. 8 d) | `TestURLRegelGrenzen` | Grenze um eins verschoben; Wert mitgezählt; bei Überlänge alles zurückgenommen | andere |
| II5 | Profile: einzeln (Wert mit Leerzeichen ganz ersetzt) gegen eingebettet (`Link`, `Refresh`: jeder Begrenzer beendet, `rel=` bleibt, mehrere URLs) (Nr. 8 c) | `TestURLRegelProfile` (Begrenzer × Header) | Profile vertauscht | andere |
| II6 | `REDACT_HEADERS` geht vor; ein geänderter URL-Header ist nicht „redigiert“ (`SPEC-115` Nr. 3, 5) | `TestRedigiereHeaderVorrang` | URL-Regel vor der Liste | andere |
| II7 | Wiederholung ohne Änderung (Nr. 8 e), über dasselbe Alphabet wie II2 | `TestURLRegelWiederholung` | Marker zählt als Änderung; `/` hinter leerem Host setzt die Folge nicht fort | andere |
| II8 | Vary: ein URL-Header geht redigiert in den Key; anderes Geheimnis, gleicher Key (`SPEC-116` Nr. 5) | `TestMatchKeyVaryURLHeader` | Key aus dem Rohwert | andere |
| II9 | Replay liefert die acht URL-Header mit allen Werten, mit Marker und ohne Benutzerangabe aus (`SPEC-135` Nr. 13) | `TestReplayURLHeader` (Schleife über die acht Namen, je zwei Werte) | Header weggelassen; ein Wert weggelassen | andere |
| II10 | Query-Ausgangsliste hat 13 Namen, die Konfiguration ergänzt; ein Eintrag mit `//` (Anfang, Mitte, Ende, allein) ist `ODR-E2001`, einer mit einzelnem `/` gültig (`SPEC-084`, `SPEC-110` Nr. 1, 6) | `m4_konfig_klassen_test.go` (Liste gelesen), `konfig_test.go` (Fälle `//`) | ein Name fehlt; `//` angenommen; jedes `/` abgewiesen | andere |
| II11 | Die neuen Namen in `raw_query`, auch `?Password=` eines Funktionsimports der Version 2: geschwärzt, gleicher Key, `key_redacted` | `TestSchluesselNeueQueryNamen` | Vergleich mit Schreibweise | andere |
| II12 | Canary mit 106 Stellen und 2912 Suchzellen (`SPEC-041` Nr. 4, 6) | `TestSicherheitListen`, `TestSicherheitCanary` | ein Name der Liste fehlt | andere |
| II13 | Matrix: M8, M9 und die Zellen der neuen Query-Namen wechseln auf *geschwärzt*, Literale mit | `TestSicherheitMatrix` | URL-Regel eines Headers entfernt | andere |
| II14 | Akzeptiert: die Fälle von `SPEC-115` *Ungeprüft* zur URL-Regel bleiben Klartext (Grund: Textregel ohne Dekodierung; Folge: Wert gespeichert; Maß: die dort genannten Klassen) | Matrix M18, soweit dort geführt; sonst benanntes Negativ | — | andere |

**Orakel zu II2, II3 und II7** (Architect, nach offener Entscheidung 4): Es rechnet mit Indizes auf dem ganzen Text, nicht als Automat wie der Leser. Schritt 1 bestimmt allein aus dem Eingabetext die Wertintervalle (Nr. 8 a, c; ein Intervall kann leer sein). Schritt 2 geht die Positionen von links nach rechts durch und führt das Ergebnis: ein Intervall wird zum Marker und übersprungen; steht außerhalb ein `/` an und endet das bisherige Ergebnis auf `/`, ist die Autorität der **Eingabetext** dahinter bis vor `/`, `?`, `#` (im Profil *eingebettet* auch vor einem Begrenzer), auch durch Intervalle hindurch; die Schnittstelle ist ihr letztes `@` innerhalb der Grenze; liegt es in einem Intervall, wird bis zu dessen Ende übersprungen und der Marker geschrieben, sonst bis hinter das `@`. Daneben als Eigenschaften je Text: zweite Anwendung gleich und ohne Änderung. Alphabet mindestens `/`, `@`, `?`, `&`, `#`, `=`, `;`, `t`, `a`, im Profil *eingebettet* dazu Leerzeichen und `"`; `Parameter` einmal `t`, einmal mit `a@t` und `t/a` (nie mit `//`); Länge mindestens 7, die Prüfgrenze nennt der Bericht (`AGENTS.md` §3.17). Die längeren Fälle führen die Beispiele von Nr. 8 f und II4.

**Umsetzung** (Implementer, 2026-11-30): Die URL-Regel ist der Byte-Leser `urlLeser` in `redaktor_url.go` (Schritt je Byte, `ende`, Ausgabe nur, was feststeht; er hält den Namen bis zum Dreifachen des längsten Eintrags und den Abschnitt der Autorität seit ihrem Beginn bzw. letzten `@`). Er entscheidet und schreibt je Byte dasselbe Byte; für Strings eines Bodys (`SPEC-118` Nr. 13 a, b, d: am dekodierten Zeichen entscheiden, Rohbytes schreiben und zählen) braucht [slice-redaction-body-links](../done/slice-redaction-body-links.md) einen Schritt mit Zeichen und Rohbytes. Zu `;` entscheidet der Code nichts über Nr. 8 a hinaus. Die Autorität reicht über einen Wert hinweg, der in ihr beginnt: ein `/` oder `?` darin beendet sie nicht (§6, offene Entscheidung 5).

**Zusage · Mutation · roter Test** (Implementer; Mutationen an der Quelle, Lauf ohne Netz; alle Klasse `andere`: die Regel ist eine reine Funktion ohne gemeinsamen Zustand, keine Zusage über Nebenläufigkeit und keine Rate). Läufe mit `tools/harness/mutationslauf.sh` (Image `odata-recorder:test`, 4 g, Host-Last 5,6 bis 6,9 bei 4 CPU): 40 von 40 rot, kein Übersetzungsfehler. II10 mit einem Skript im Container (4 von 4 rot), II12 und II13 mit `make test-security` an der veränderten Quelle (rot, danach zurückgenommen).

| Zusage | Mutation (je eine) | roter Test |
|---|---|---|
| II1 | `x-original-url` fehlt; `odata-location` fehlt | `TestRedigiereHeaderURLHeader` |
| II2 | `;` beendet den Wert; `#` kein Anfang; ohne `%XX`-Dekodierung; ungültige Kodierung wird leer; `/` im Wert beginnt eine Autorität; Entfernen verwirft den offenen Namen; ein neuer Anfang im Namen zählt nicht | `TestURLRegelParameter` |
| II3 | Marker statt Entfernen; erstes `@`; nur nicht überlappende `//`; `&` beendet die Autorität; ohne Marker beim `@` im Wert; `/`, `?` im Wert beendet die Autorität; späteres `@` hält den Marker | `TestURLRegelBenutzerangabe` |
| II4 | Grenze um eins nach unten und oben; Wert mitgezählt; Überlänge verwirft den Marker; Namenspuffer um eins kürzer; Namensgrenze das Zweifache | `TestURLRegelGrenzen` |
| II5 | `Link`/`Refresh` einzeln; Leerzeichen, `>`, U+007F kein Begrenzer; Begrenzer beendet die Autorität nicht; Begrenzer verwirft den Namen nicht | `TestURLRegelProfile` |
| II6 | URL-Regel vor der Liste | `TestRedigiereHeaderVorrang` |
| II7 | Marker zählt als Änderung; `/` hinter leerer Folge setzt sie nicht fort; `/`, `?` im Wert beendet die Autorität | `TestURLRegelWiederholung` |
| II8 | Key aus dem Rohwert; ohne Parameter | `TestMatchKeyVaryURLHeader` |
| II9 | `Location` weggelassen | `TestReplayURLHeader` |
| II10 | `passwd` fehlt; `//` angenommen; jedes `/` abgewiesen; nur `//` am Anfang abgewiesen | `TestKonfigDefaults`, `TestKonfigQueryNameDoppelschraeg` |
| II11 | Vergleich mit Schreibweise | `TestSchluesselNeueQueryNamen` |
| Aufrufstellen | `ende.go` ohne Parameter, ohne Redaction; `recorder.go` mit rohen Request-Headern; `schluessel.go` ohne Parameter | `TestURLHeaderAufnahme` |
| II12 | `passwd` fehlt in der Ausgangsliste | `TestSicherheitListen`, `TestSicherheitCanary` (Stellen `qq-passwd`, `ql-passwd`, `qc-passwd`), `TestSicherheitMatrix` |
| II13 | `referer` kein URL-Header | `TestSicherheitMatrix` (M8, M9 `Referer`) |

**Probe am gebauten Binary** (Implementer, ohne Netz): `record` mit 17 Canary-Werten in allen acht URL-Headern (sechs in der Antwort, `Referer` als Vary-Header und `X-Original-URL` in der Anfrage) und unter `Password` und `refresh_token` in der Query; kein Canary-Wert im Datenverzeichnis vor und nach dem Ende und keiner auf `stderr`; nach Import und Workspace trifft `replay` mit anderen Werten (201, `X-Recorder-Match-Redacted: true`) und liefert die URL-Header mit Marker und ohne Benutzerangabe; `REDACT_QUERY_PARAMS=a//b` endet mit `ODR-E2001`.

**Fix-Runde nach dem Review** (Implementer, 2026-11-30; Aufträge in §6). Am Code der Regel ändern sich allein zwei Kommentare (F-8). Mutationen mit `tools/harness/mutationslauf.sh` (Image `odata-recorder:test`, 4 g, Host-Last 3,0 bis 3,3 bei 4 CPU): 14 von 14 rot, kein Übersetzungsfehler; die Detektor-Variante zu F-5 in einem Container mit `go test -race` (die Nullprobe des Werkzeugs scheitert, das Paket braucht unter dem Detektor 143 s gegen seine Grenze von 2 min). Klasse `andere`, keine Rate.

| Befund | Menge und Achsen (Elemente) | Fänger | Mutation, rot (*kursiv*: im Befund nicht genannt) |
|---|---|---|---|
| F-2 | Zeilen der Beispiele Nr. 8 f (10), in beiden Profilen; Zeichen, die in einem Wert die Autorität nicht beenden (`/`, `?`) | `TestURLRegelBenutzerangabe` | `/` und `?` im Wert beenden die Autorität; *allein `?`*; *eine Beispielzeile fehlt* |
| F-1 | Begrenzer (37) × Header (`Link`, `Refresh`) × Lage (Rest eines Werts, Benutzerangabe); Handbuch | `TestURLRegelProfile`, dazu die zwei Beispiele des Handbuchs als Goldens | *`<` kein Begrenzer*; *U+0001 kein Begrenzer*; *`Refresh` im Profil einzeln* |
| F-3 | Zeichen zwischen Host und `@`: `/`, `?`, `#` halten, jedes andere lässt entfallen; Handbuch | `TestURLRegelBenutzerangabe` (Golden `?redirect_uri=…&login_hint=…`) | *`=` beendet die Autorität* |
| F-4 | Was in einem Vary-URL-Header abweicht: gelisteter Wert, Benutzerangabe, Wert außerhalb der Liste (3) × acht Header; Handbuch | `TestMatchKeyVaryURLHeader` (neuer Fall außerhalb der Liste) | *jeder Name gilt als gelistet* |
| F-5 | Länge je Bau-Variante (`make test`, `make test-race`); Enden der ersten Autorität mit vorgemerktem Marker: `/`, `?`, `#`, Grenze 4096, je Begrenzer (4 `einzeln` + 41 `eingebettet`) | `urlZaehle` gegen `urlPrueftexte` (59 753 112 bzw. 541 604); `TestURLRegelBenutzerangabe` (Golden `//u&token=x@h&a/p//v` und Schleife) | Länge 5; *Länge 6*; *Länge 4 unter dem Detektor*; Marker bleibt nach Ende der Autorität; *allein beim Ende an der Grenze*; *allein bei `?`, `#`*; *allein an einem Begrenzer* |
| F-8 | Kommentare in `redaktor_url.go`, die eine Speichergrenze zusagen (Kopf, `name`): beide ohne diese Zusage | keiner (akzeptiertes Negativ unten) | Namenspuffer ohne Grenze bleibt grün: gesehen |

**Fix-Runde nach der Verifikation** (Implementer, 2026-11-30; Report `2026-11-30-slice-redaction-header-query-verifikation`, V-1 und V-2; V-3 und V-4 sind nicht Teil dieser Runde). Allein Tests, kein Produktcode. Mutationen mit `tools/harness/mutationslauf.sh` (Image `odata-recorder:test`, 4 g, Host-Last 3,4 bis 3,5 bei 4 CPU, ein Lauf): 14 von 14 rot, kein Übersetzungsfehler. Klasse `andere`, keine Rate.

| Befund | Menge und Achsen (Elemente) | Fänger | Mutation, rot (*kursiv*: im Befund nicht genannt) |
|---|---|---|---|
| V-1 | Der Satz „ein Name wird einmal `%XX`-dekodiert“ an seinen zwei Stellen: URL-Regel und Schlüssel der Query (2). Feste Menge: kodierte Stelle in `token` (5 und alle: 6) × Hex-Schreibweise (2) × Tiefe und Form der zweiten Schicht (Tiefe 1; Tiefe 2 mit `%` allein, erster, zweiter, beiden Ziffern kodiert; Tiefe 3: 6) = 72 Namen; URL: × Header (8) × Anfang `?`, `&`, `#` (3) = 1728 Fälle; Query: 72. Orakel: Tiefe 1 trifft, jede höhere nie | `TestNameEinmalDekodiert` | URL-Regel zweimal; *Query zweimal*; *allein bei Tiefe 3*; *allein bei kodierter zweiter Ziffer*; *allein, wo nach dem ersten Durchgang das erste Zeichen kein `%` ist*; *allein hinter `#`* |
| V-1 | Namen aus `%`, `2`, `5`, `7`, `4`, `t` bis Länge 7 (335 923) × Parameter-Menge (`t`; die `%XX`-Form von `t`; je mit einem langen Eintrag: 2) × Stelle (2). Orakel `urlOrakelTrifft` (`url.PathUnescape` einmal), dazu die Zahl der Treffer je Menge (3 und 1) | `TestNameEinmalDekodiertAlphabet` | URL-Regel zweimal; *Query zweimal*; *keine Dekodierung, wo der Name mit der Kodierung von `%` beginnt* |
| V-2 | URL-Header (8) × Werte je Header (2: mit Parameter-Wert, Benutzerangabe allein); je Header eigene Werte | `TestReplayURLHeader` | `Refresh` weggelassen; `Odata-Location` weggelassen; `Referer` weggelassen; *allein der erste Wert von `Refresh`*; *der erste Wert von `Odata-Location` fehlt* |

**Größe** (Stand nach der Fix-Runde nach der Verifikation): 1319 von der Marke 1800.

**Prüfgrenze zu II2, II3, II7:** zwei Parameter-Mengen (`t`; `t`, `a@t`, `t/a`), je jeder Text über neun Zeichen (`einzeln`) bzw. elf (`eingebettet`) bis Länge 7 und jede Folge von zehn bzw. elf Bausteinen (darunter `//`, `&t=`, `?t=`) bis sechs Bausteinen: 59 753 112 Texte, `TestURLRegelParameter` (Orakel) und `TestURLRegelWiederholung`. Unter dem Detektor (`make test-race`) allein Länge 5 bzw. vier Bausteine: 541 604 Texte. Länge und Zahl stehen je Bau-Variante fest (`urlPrueflaenge`, `urlPrueftexte`). Längere Fälle führen die Beispiele und II4.

**Akzeptierte Negative** (Grund, Folge, Maß):

- Der Speicher des Lesers ist an Ausgaben nicht zu sehen: ohne Grenze des Namenspuffers oder mit gehaltenen Wertbytes liefert die Regel dasselbe; ihre Kommentare sagen keine Speichergrenze zu. Folge: ein Kopfzeilenwert wüchse den Speicher um seine Länge (in Headern durch die Header-Grenze des Servers beschränkt; in Bodies erst mit [slice-redaction-body-links](../done/slice-redaction-body-links.md)). Maß: 2 von 2 Speicher-Zusagen aus `SPEC-115` Nr. 8 d bzw. `SPEC-118` Nr. 13 d ohne Fänger.
- II14: die Klassen unter *Ungeprüft* in `SPEC-115` zur URL-Regel; Matrix M18 führt die kodierte URL im Body, nicht im Header.
- Die Prüfgrenze oben: ein Fehler, der erst in längeren oder anderen Texten auftritt, bleibt grün. `%XX`-Namen führen die Goldens und, allein für die Zahl der Dekodier-Durchgänge, `TestNameEinmalDekodiert` (Name `token`) und `TestNameEinmalDekodiertAlphabet` (sechs Zeichen bis Länge 7, ohne weitere Zeichen und ohne längere Namen).

**Größenmarke** (Teil des Architect: `pfad`, `produktcode`, `fakes`; Teil des Planner: `basis`, `schaetzung`, `marke`; Planner, 2026-11-30, `SPEC-128` Nr. 1: 14 Zeilen, *a* = 0, *b* = 14, *f* = 0, *p* = 150):

```groessenmarke
pfad: src/hexagon/model/redaction.go
pfad: src/hexagon/model/redaction_test.go
pfad: src/hexagon/model/redaktor_url.go
pfad: src/hexagon/model/redaktor_url_test.go
pfad: src/hexagon/model/urlpruefung_voll_test.go
pfad: src/hexagon/model/urlpruefung_detektor_test.go
pfad: src/hexagon/model/export_test.go
pfad: src/hexagon/model/schluessel_test.go
pfad: src/hexagon/services/record
pfad: src/hexagon/services/replay
pfad: src/bootstrap/konfig_werte.go
pfad: src/bootstrap/konfig_test.go
pfad: src/bootstrap/m4_konfig_klassen_test.go
pfad: src/bootstrap/admin_inspektion_test.go
pfad: tests/e2e
produktcode: 150
fakes: 0
basis: a6815fbe
schaetzung: 1270
marke: 1800
```

`basis` ist der Stand von `main` beim Start (Planner, 2026-11-30), nach dem Merge von Teil I, der dieselben Verzeichnisse ändert. Marke beim Start nachgerechnet (`SPEC-128` Nr. 1): 14 Zeilen `andere` und `produktcode` 150 ergeben *S* = 1270 und *M* = 1800, keine Schnittfrage. Der Implementer ergänzt eine Datei, die er neu anlegt und die der Block nicht deckt, im Block (`AGENTS.md` §3.9).

**Verzeichnisse des Blocks** (`SPEC-128` Nr. 11; das Programm prüft die Nummer noch nicht und kennt den Schlüssel `teilt` nicht): `src/hexagon/services/record`, `src/hexagon/services/replay` und `tests/e2e` nennen auch [slice-redaction-orte](../done/slice-redaction-orte.md) (vor diesem Slice in `done/`) und [slice-redaction-body-links](../done/slice-redaction-body-links.md) (startet nach ihm): die drei laufen nacheinander.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): [slice-redaction-orte](../done/slice-redaction-orte.md) liegt in `done/` **und ist nach `main` gemergt** (Matrix des Canary, gemeinsame Verzeichnisse und Handbuch-Kapitel), der Planner hat `basis` im Block auf den Stand von `main` nach diesem Merge gesetzt, und kein anderer Slice der Gate-Kette oder des Handbuchs liegt in `in-progress/`: Der Slice ändert `harness/README.md` ([Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln) Nr. 7) und schreibt dasselbe Handbuch wie die offenen Slices von [welle-benutzerhandbuch](../welle-benutzerhandbuch.md). Er geht den offenen Handbuch-Slices vor, weil er an M7 hängt (Setzung des Planners).

**Größe:** Marke 1800 Zeilen (Summe aus `git diff --numstat` über die Pfade des Blocks, Tests eingeschlossen; *S* = 1270, keine Schnittfrage).

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): Eine der Formen verlangt beim Bauen einen Eingriff, den der Vertrag nicht nennt (etwa in Import, Mock oder Persistenz).
- `in-progress` → `open` (blockiert — Carveout?): Eine Form lässt sich nur mit einer Folge umsetzen, die der Owner nicht bestätigt hat (etwa Verlust der Replayfähigkeit über die in §1 genannten Folgen hinaus); die Frage geht an den User.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Die DoD ist vollständig, `make test-security` mit der Matrix und `make gates` sind grün, Review und Verifikation liegen vor, der Zweig ist gemergt und die Closure-Notiz trägt den Lerneintrag. Der neue Lasttest ist keine Bedingung dieses Slice; er läuft nach [slice-redaction-body-links](../done/slice-redaction-body-links.md) (Roadmap, M7). `make gegenproben` und der Stempel gehören dem Integrationsschritt.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

**Fragen an den Architect** (vor dem ersten Code-Commit, `AGENTS.md` §3.12; die Nummern sind die von A):

- 3. Header mit URL — **Ausgang:** entschieden, `SPEC-115` Nr. 3 und 8: `X-Original-URL` aufgenommen; Profile *einzeln* und *eingebettet*; `;` beendet keinen Wert (abweichend vom Vorschlag des Audits, sonst bliebe der Rest eines Geheimnisses stehen); die Benutzerangabe entfällt ohne Marker (`[REDACTED]@host` ist keine gültige URL); Vary `SPEC-116` Nr. 5, Auslieferung `SPEC-135` Nr. 13.
- 4. Query-Liste — **Ausgang:** entschieden, `SPEC-084`; der Vergleich ohne Schreibweise erfasst `?Password=` (`SPEC-115` Nr. 4); Anfragen, die sich allein darin unterscheiden, teilen den Match-Key.
- 5. `LH-FA-14.a` — **Ausgang:** eingetragen, im bestätigten Umfang.
- 6. Canary — **Ausgang:** entschieden, `SPEC-041` Nr. 4, 6 und 11: 106 Stellen, 2912 Suchzellen; in der Matrix stellt dieser Slice M8, M9 und die Zellen der neuen Query-Namen um.

**Offene Entscheidungen** (`AGENTS.md` §3.13; keine blockiert den Start):

1. **Neue Klartext-Fälle der Textregel**: eine URL, die `%XX`- oder HTML-kodiert in einer anderen steht; eine URL in einem Mitgliedsnamen; eine Benutzerangabe mit unkodiertem `/`, `?`, `#` oder über 4096 Bytes. — **Ausgang:** entschieden (User, 2026-11-30): anerkannte Klartext-Grenzen, `LH-FA-14.a`.
2. **Lastenheft.** Soll ein Satz zu den Klartext-Grenzen unter Out-of-Scope von `LH-FA-14`? — **Ausgang:** entschieden (User, 2026-11-30): ja, Lastenheft 0.12.0.
3. **Gelisteter Query-Name hinter `;`** (Sendung aus der Closure von [slice-redaction-orte](../done/slice-redaction-orte.md), V-2): vorgelegt am 2026-11-30 mit der Empfehlung, hier zu härten, sofern ohne Nebenwirkung auf `$expand`. — **Ausgang:** entschieden (User, 2026-11-30, [offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 21): härten, `SPEC-115` Nr. 4 *Name hinter `;`*; geliefert mit [slice-redaction-body-links](../done/slice-redaction-body-links.md). Dieser Slice entscheidet zu `;` nichts: der Code führt `SPEC-115` Nr. 8 a (`;` beendet keinen Wert) und beginnt hinter `;` keinen Namen.

4. **Zusammenwirken von `SPEC-115` Nr. 8 a und b** (Rückgabe des Implementers vor dem ersten Code-Commit, 2026-11-30, `AGENTS.md` §3.12; kein Code geschrieben). — **Ausgang:** entschieden (Architect, 2026-11-30, vor dem Code): `SPEC-115` Nr. 8 a, b, d, e, f, `SPEC-110` Nr. 6, `SPEC-118` Nr. 13 b, d. Keine neue Klartext-Grenze, keine Frage an den User. Je Frage:
   - (α) beide am selben Eingabetext; liegt das letzte `@` in einem ersetzten Wert, entfällt der Rest des Werts und es steht der Marker (`http://[REDACTED]`, wie vorgeschlagen).
   - (δ) wie vorgeschlagen: im ersetzten Wert beginnt keine Autorität. Das stehenbleibende `&u@h` ist ein Segment ohne `=` hinter dem Ende des Werts, wie `?token=a&u@h`.
   - (ε) jedes `//`, auch überlappend und auch das durch die Entfernung entstandene.
   - (β) **abweichend vom Vorschlag:** Namen werden am Eingabetext erkannt (`//h&a@b=v` bliebe sonst klar); dass ein erst entstehender Name nie trifft, trägt `SPEC-110` Nr. 6 (kein `//` in `REDACT_QUERY_PARAMS`), ohne Ausnahme von Nr. 8 e und ohne Code in der Regel.
   - (ζ) **einfacher als vorgeschlagen:** Bytes ersetzter Werte zählen gar nicht (nie weniger entfernt als nach den Rohbytes); `SPEC-118` Nr. 13 d zieht mit.

   Die Fragen der Rückgabe (`Parameter` in den Beispielen `password` und `token`, Profil *einzeln*):

   | Frage | Eingabe | Lesart und Ergebnis | Vorschlag |
   |---|---|---|---|
   | (α) Das letzte `@` einer Autorität liegt in einem Wert, der in ihr beginnt | `http://app.example&password=p@ssw0rd`; ebenso `//u&token=x@h` | b vor a: `http://ssw0rd` und `//h` (Rest des Passworts im Klartext, gegen a). a vor b, b liest den Marker: `http://app.example&password=[REDACTED]` und `//u&token=[REDACTED]` (gegen den Wortlaut von b; `u` bleibt, eine neue Klartext-Grenze). Beide Entfernungen vereinigt: `http://[REDACTED]` und `//[REDACTED]`, oder ohne Marker `http://` und `//` | vereinigt, der Rest des Werts wird zum Marker: `http://[REDACTED]` |
   | (δ) Ein `//` liegt in einem ersetzten Wert, seine Autorität reicht darüber hinaus | `?token=a//b&u@h` | b liest das `//` nicht: `?token=[REDACTED]&u@h`. b vor a: `?token=[REDACTED]` (das Segment `&u@h` fehlt). Vereinigt: `?token=[REDACTED]h` | ein `//` in einem ersetzten Wert beginnt keine Autorität, wie `?`, `&`, `#` dort keinen Namen beginnen |
   | (ε) Zählt jedes `//`, auch ein überlappendes? | `///u:pw@h`, `////u:pw@h`, `file:///x@y/z`; `//a@/b@c` | jedes: `///h`, `////h`, `file:///y/z`; dann ergibt `//a@/b@c` in einem Durchgang `///b@c`, und Nr. 8 e verlangt `///c`. Nur nicht überlappende: `///u:pw@h` und `file:///x@y/z` bleiben unverändert (`////u:pw@h` wird weiter `////h`), die Benutzerangabe in `///u:pw@h` steht im Klartext | jedes `//`; Nr. 8 e gilt auch für das durch die Entfernung entstandene `//` |
   | (β) Namen vor oder nach der Entfernung der Benutzerangabe lesen (trifft allein konfigurierte Namen mit `/` oder `@`) | `REDACT_QUERY_PARAMS=x//y`, Eingabe `?x//u@y=v` | Name vor der Entfernung: erster Durchgang `?x//y=v`, der zweite ersetzt `v` (gegen Nr. 8 e). Danach gelesen: sofort `?x//y=[REDACTED]` | folgt aus (α) und (δ); sonst als *Ungeprüft* mit Ausnahme von Nr. 8 e |
   | (ζ) Misst die Grenze von Nr. 8 d den Abschnitt vor oder nach dem Ersetzen eines Werts darin? | `//h&token=`, dann 5000 mal `x`, dann `&b@y` | vorher gemessen: der Abschnitt ist zu lang, allein der Wert wird ersetzt (`//h&token=[REDACTED]&b@y`); der zweite Durchgang misst 20 Bytes und liefert `//y` (gegen Nr. 8 e). Nachher gemessen: sofort `//y` | ein ersetzter Wert zählt mit der Länge des Markers; `SPEC-118` Nr. 13 d (Rohbytes im Body) zieht mit |

5. **Autorität über einen Wert** (Implementer, 2026-11-30, beim Bauen, `AGENTS.md` §3.13). `SPEC-115` Nr. 8 b sagt „bis vor das erste `/`, `?` oder `#` …, über `&`, `=` und darin beginnende Werte hinweg“, das Orakel oben „auch durch Intervalle hindurch“. Gebaut ist: ein `/` oder `?` in einem Wert, der in der Autorität beginnt, beendet sie nicht (`//u&token=a/b@c&d@e` ergibt `//e`). Die andere Lesart (beendet sie) widerspricht Nr. 8 e: aus `//&token=/&@` würde `//&token=[REDACTED]&@` und beim zweiten Durchgang `//`. Die Zeichen-Reihe des Orakels bis Länge 7 sieht diesen Fall nicht (er braucht acht Zeichen); die Goldens und die Bausteine-Reihe führen ihn. — **Ausgang:** entschieden (Architect, 2026-11-30, nach dem Review, F-2): das gebaute Verhalten gilt. `SPEC-115` Nr. 8 b sagt „außerhalb ersetzter Werte“ und nennt den Fall, Nr. 8 f führt `//u&token=a/b@c&d` (ein Golden der Zeile II3), die Entscheidung nennt die verworfene Lesart. Keine Änderung am Code, keine neue Klartext-Grenze.

6. **Rest eines Werts und Benutzerangabe an einem Begrenzer** (Review F-1; Profil *eingebettet*: `Link`, `Refresh`, mit [slice-redaction-body-links](../done/slice-redaction-body-links.md) auch Strings eines Bodys). `SPEC-115` *Ungeprüft* nennt den Fall mit Beispielen und Folge als nicht bestätigt; der Code folgt Nr. 8 c. Empfehlung: bekannte Grenze (ein unkodiertes Zeichen dieser Menge ist in einer URL ungültig, `REDACT_HEADERS` ersetzt den Header ganz). — **Ausgang:** offen; **Adresse:** der User ([offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 24). Das Lastenheft ändert sich bis zur Antwort nicht. Dem User am 2026-11-30 mit den Nummern 25 bis 32 gebündelt vorgelegt, Vorschlag: Grenze; die Antwort steht aus.
   - Bei „Grenze“ (Architect): ein Punkt unter Out-of-Scope von `LH-FA-14`, eine Zeile der Klartext-Grenzen in `LH-FA-14.a`, der Eintrag unter *Ungeprüft* verweist darauf. Kein Code.
   - Bei „härten“ (Architect vor dem Code, Planner schneidet): (i) `Refresh` wechselt ins Profil *einzeln* (`SPEC-115` Nr. 3; klein: `urlProfil` und Goldens; ein schließendes Anführungszeichen wie in `url='…'` fällt dann mit in den Marker, es wird mehr ersetzt, nicht weniger); (ii) `Link`: zwischen `<` und `>` beenden allein `>` und die Zeichen des Profils *einzeln* (neuer Zustand im Leser, Nr. 8 c; Orakel, Alphabet um `<` und `>`, Wiederholbarkeit Nr. 8 e neu zu prüfen); (iii) Strings eines Bodys haben keine umschließende Syntax: eine eigene Entscheidung vor dem Code von [slice-redaction-body-links](../done/slice-redaction-body-links.md), etwa *einzeln* für einen String, der mit `http://` oder `https://` beginnt (nicht geprüft). Danach die Sätze in `SPEC-115` *Ungeprüft* und im Handbuch.
7. **Kopfzeilenname mit Leerzeichen vor dem Doppelpunkt** (Review F-7; Bestand, nicht aus diesem Diff). Eine Antwortzeile `Location : …` bleibt unter dem Namen mit Leerzeichen im Klartext (an der Probe des Reviews gesehen); für `Set-Cookie` und die weiteren Namen folgt dasselbe aus dem Vergleich in `RedigiereHeader`, nicht gemessen. `SPEC-115` *Ungeprüft* nennt den Fall. Nicht in diesem Slice: er ändert den Namensvergleich aller Header (Nr. 2) und das Golden `"Location "` in `TestRedigiereHeaderURLHeader`, der Upstream muss dafür ungültiges HTTP senden. Empfehlung: härten, indem `RedigiereHeader` Leerzeichen am Ende des Namens für den Vergleich mit beiden Mengen weglässt. — **Ausgang:** offen; **Adresse:** der User ([offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 25). Gebündelt vorgelegt am 2026-11-30, Vorschlag: härten in [slice-redaction-body-links](../done/slice-redaction-body-links.md) (dort §1, bedingt).

Die Nummern 8 bis 14 stammen aus der Verifikation (V-3, V-4; Planner, Closure, 2026-11-30). Die Formen sind am gebauten Binary im Klartext gesehen, von keinem Out-of-Scope-Punkt des Lastenhefts wörtlich genannt und dem User mit Nr. 24 und 25 am 2026-11-30 gebündelt vorgelegt; die Antwort steht aus.

8. **Fragment-Routing** (V-4): `#/access_token=WERT` und `#!access_token=WERT` in einem URL-Header; der Name heißt `/access_token` bzw. `!access_token`. Das [Benutzerhandbuch](../../../user/benutzerhandbuch.md) nennt `#access_token=…` als erfasst. Vorschlag: härten in [slice-redaction-body-links](../done/slice-redaction-body-links.md). — **Ausgang:** offen; **Adresse:** der User ([offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 26).
9. **`#` in der Anfragezeile** (V-3): `?x=1#password=WERT` endet mit 500 `ODR-E9001`, und der Wert liegt in `raw_query` im Klartext. Der 500 ist zugleich ein Programmfehler, unabhängig von der Antwort zur Redaction. Bestand, von diesem Slice nicht geändert. Vorschlag: härten in [slice-redaction-body-links](../done/slice-redaction-body-links.md). — **Ausgang:** offen; **Adresse:** der User ([offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 27).
10. **Benutzerangabe mit `\` oder einfachem `/`** (V-4): `https:\\name:WERT@host`, `https:/name:WERT@host`; die Regel erkennt eine Benutzerangabe allein hinter `//`. Vorschlag: Grenze. — **Ausgang:** offen; **Adresse:** der User ([offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 28).
11. **`??password=WERT`** in der Anfrage (V-4): das zweite `?` gehört zum Schlüssel. Vorschlag: Grenze. — **Ausgang:** offen; **Adresse:** der User ([offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 29).
12. **Unkodierte Adresse in einem nicht gelisteten Query-Parameter** der Anfrage (V-4): `?redirect_uri=https://h/cb?token=WERT`, `?next=//name:WERT@h`; die URL-Regel gilt nicht für `raw_query`. Vorschlag: Grenze. — **Ausgang:** offen; **Adresse:** der User ([offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 30).
13. **Leerraum im Namen, auch durch eine gefaltete Kopfzeile** (V-4): `?password =WERT`, `? password=WERT` in einem URL-Header; der Leerraum gehört zum Namen. Vorschlag: Grenze. — **Ausgang:** offen; **Adresse:** der User ([offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 31).
14. **Kopfzeile ohne Doppelpunkt hinter dem Namen** (V-4): `Location https://h/?secret=WERT`; der Name wird `Location https`, kein URL-Header; die Härtung aus Nr. 7 fängt die Form nicht. Vorschlag: Grenze. — **Ausgang:** offen; **Adresse:** der User ([offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 32).

**Fix-Runde nach dem Review** (Aufträge an den Implementer; Report `2026-11-30-slice-redaction-header-query-review`; Architect, 2026-11-30):

- F-2: `TestURLRegelBenutzerangabe` führt die neue Zeile `//u&token=a/b@c&d` von Nr. 8 f unter `beispiele` statt unter `faelle`, und die geführte Zahl der Beispiele ist 10.
- F-1 und F-3, Handbuch: Die Liste *Auch in den Adressen in Headern bleibt manches stehen* nennt den Rest eines Werts ab einem der Zeichen und die Benutzerangabe mit einem solchen Zeichen in `Link` und `Refresh`, mit der Abhilfe `REDACT_HEADERS` (gilt unabhängig von der Antwort auf Nr. 24). Der Absatz *Weil er Text liest* nennt auch den Fall aus `SPEC-115` *Folge im Betrieb*: eine Adresse ohne Pfad in einem Query-Wert vor einem nicht gelisteten Parameter mit `@` verliert Host und Parameter ohne Marker.
- F-4, Handbuch, beim Abspielen: „ein Parameter-Wert“ in einem Header aus `MATCH_VARY_HEADERS` gilt allein für Werte der Namen der Liste.
- F-5: Die Zahl 59 753 112 wird ohne die Bedingung `l == 7` gehalten (etwa als Konstante je Bau-Variante neben `urlPrueflaenge`, mit der Länge selbst), sodass `make test` bei kürzerer Länge rot wird; dazu ein Golden mit zwei Autoritäten nacheinander und Marker in der ersten (Vorschlag, nachzurechnen: `//u&token=x@h&a/p//v` ergibt `//[REDACTED]&a/p//v`). Beide Mutationen rot sehen.
- F-8: Der Kopfkommentar von `redaktor_url.go` sagt die Speichergrenze nicht zu, solange kein Test sie prüft (`AGENTS.md` §3.11), oder er bekommt den Fänger über `export_test.go`; die erste Möglichkeit genügt, der Folge-Slice führt seine Speicher-Zusage selbst (`SPEC-118` Nr. 13 d).
- F-6 ohne Auftrag: bestätigte Grenze, im Handbuch genannt.
- **Stand** (Implementer, 2026-11-30): F-1 bis F-5 und F-8 erledigt, Mengen und Mutationen in §3. Die Beispiele von F-2 laufen in beiden Profilen, damit die verschobene Zeile ihr Profil *eingebettet* behält. Die Entscheidungen 6 und 7 bleiben offen (Nr. 24, 25).

**Fix-Runde nach der Verifikation** (Implementer, 2026-11-30; Report `2026-11-30-slice-redaction-header-query-verifikation`): V-1 und V-2 erledigt, Mengen und Mutationen in §3; kein Produktcode geändert. V-3 und V-4 gehören nicht zu diesem Auftrag.

**Risiken** (Ausgang gesetzt bei der Closure, Planner, 2026-11-30):

- Record und Replay laufen im Match-Key auseinander, weil die URL-Header oder die neuen Query-Namen nur auf einer Seite wirken (`BEO-REPO/schreiber-und-leser-nicht-als-paar-geprueft`). — **Ausgang:** entfallen. Beide Seiten redigieren über dieselbe Funktion (II8, II11); die Verifikation fand am gebauten Binary keinen Bruch von Match-Key oder Replay. Am Modus `hybrid` nicht am Binary gefahren.
- Die Härtung deckt die gemessenen Fälle, nicht die Klasse der URL-Regel (`BEO-REPO/fix-deckt-die-genannte-mutation-nicht-die-klasse`, `BEO-REPO/unbeschraenkte-menge-ohne-benannte-pruefgrenze`). — **Ausgang:** weiter offen. Gegen den Wortlaut der Regel fand das Referenzmodell des Reviews keine Abweichung; außerhalb des Wortlauts stehen Formen im Klartext (Nr. 6 bis 14 oben). **Adresse:** der User, [offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 24 bis 32.
- Die vier neuen Namen verlangen die Anpassung bestehender Tests, und die Anpassung lockert ihren Fänger (`BEO-REPO/anpassung-eines-bestehenden-tests-lockert-seinen-faenger`). — **Ausgang:** entfallen (Review, *Angepasste bestehende Tests*: keine Lockerung).
- Die URL-Regel entsteht nicht als Byte-Leser, und [slice-redaction-body-links](../done/slice-redaction-body-links.md) wächst; seine Marke setzt der Planner nach diesem Slice. — **Ausgang:** entfallen: der Leser ist `urlLeser`, ein Byte-Leser (Verifikation, *Plan gegen Code*). Der Schritt mit Zeichen und Rohbytes für Bodies gehört dem Folge-Slice und steht dort in §1.
- Ein Handbuch-Satz bleibt falsch stehen, weil kein Gate ihn bindet (`BEO-REPO/berichtigung-erreicht-nicht-jede-stelle`). — **Ausgang:** eingetreten: ein Satz zum Abspielen sagte mehr zu als der Vertrag (Review F-4), behoben in `0ec906e6`. Den Satz zu `#access_token=…` führt Nr. 8.
- Eine Folge im Betrieb aus §1 fehlt im Handbuch (`BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch`). — **Ausgang:** eingetreten: vom Wegfall des Hosts nannte das Handbuch allein den Fall eines gelisteten Namens, nicht den eines nicht gelisteten Parameters mit `@` (Review F-3), behoben in `0ec906e6`.

**Randformen** (`AGENTS.md` §3.16):

| Operation | fehlender Wert | leerer Wert | unbekannter oder fremder Wert | Abbruch | Wiederholung |
|---|---|---|---|---|---|
| URL-Header schwärzen | Header fehlt: leere Eingabe (`SPEC-115` Nr. 2) | leerer Wert bleibt; `?token=` wird Marker (Nr. 8 a) | anderer Header bleibt (Nr. 3, Entscheidung); relative und ungültige URL gleich (Nr. 8) | gilt nicht: reine Funktion ohne Strom (`SPEC-115` Kopf) | Nr. 8 e |
| Query-Namen der Ausgangsliste | `REDACT_QUERY_PARAMS` ungesetzt: Default (`SPEC-084`, `SPEC-110` Nr. 1) | leere Liste ist der Default (`SPEC-110` Nr. 1); leerer Wert wird Marker, Segment ohne `=` bleibt (`SPEC-115` Nr. 4) | nicht gelisteter Name bleibt (`LH-FA-14.a`, Grenzen) | gilt nicht: reine Funktion ohne Strom | doppelt: Menge (`SPEC-110` Nr. 6); zweite Anwendung `SPEC-115` Nr. 4 |
| Match-Key beim Abspielen bilden | Request ohne Body: `SPEC-135` Nr. 7 a | leerer Body: `SPEC-116` Nr. 6 | URL-Header nur als Vary-Header (`SPEC-116` Nr. 5) | Kontextfehler ohne Code (`SPEC-135` Nr. 7 c) | `SPEC-116` Nr. 8 (Idempotenz) |

**Zusatztabelle** (Paare von Verstößen und Modi):

| Fall | Entscheidung | Fänger |
|---|---|---|
| URL-Header, der auch in `REDACT_HEADERS` steht | ganzer Marker (`SPEC-115` Nr. 3) | II6 |
| gelisteter Parameter und Benutzerangabe überschneiden sich | letztes `@` im Wert: Marker bis Wertende; Wert ganz vor dem letzten `@`: entfällt mit (`SPEC-115` Nr. 8 b) | II3 |
| `//` in einem ersetzten Wert | beginnt nichts (Nr. 8 a) | II2 |
| überlappende und erst entstehende `//` | jede zählt (Nr. 8 b) | II3, II7 |
| Name über eine entfallene Benutzerangabe | Erkennung am Eingabetext (Nr. 8 a); ein Eintrag mit `//` existiert nicht (Nr. 8 e, `SPEC-110` Nr. 6) | II2, II10 |
| ersetzter Wert und Grenze von 4096 | Wert zählt nicht (Nr. 8 d) | II4 |
| `record` | Formen 3 und 4 (`SPEC-115` Nr. 3, `SPEC-121` Nr. 6) | II-Zeilen, Matrix |
| `replay` | gleicher Key (`SPEC-135` Nr. 7), URL-Header ausgeliefert (Nr. 13) | II8, II9, II11 |
| `mock` | gilt nicht: kein Match-Key, Geschriebenes wird nicht redigiert (`SPEC-053`) | akzeptiertes Negativ (Entscheidung des Owners) |
| `hybrid` | Replay-Fallback wie `replay`; der Upstream-Fallback speichert nichts | II8 (gemeinsamer Aufruf; am Modus `hybrid` ohne eigenen Fall: akzeptiert, derselbe Dienst) |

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

**Closure** (Planner, 2026-11-30, Zweig `slice-redaction-header-query`, Stand `aa84c6fd`; `main` `da9e2b6b` ist enthalten). Geliefert: in den acht Headern mit Adressen, in Anfrage und Antwort, werden die Werte gelisteter Parameter (auch hinter `#name=`) geschwärzt und die Benutzerangabe entfernt (`SPEC-115` Nr. 3, 8); die Query-Ausgangsliste führt zusätzlich `password`, `passwd`, `secret`, `refresh_token` (`SPEC-084`); ein Name mit `//` in `REDACT_QUERY_PARAMS` beendet den Start mit `ODR-E2001`; Record und Replay bilden denselben Match-Key; `replay` liefert die Header mit Marker und ohne Benutzerangabe; `make test-security` führt 106 Stellen, 2912 Suchzellen und die Matrix mit 303 geschwärzten, 41 verworfenen und 247 Klartext-Zellen; das Handbuch beschreibt beide Formen und was in Headern stehen bleibt.

**Beleg-Stand** (`LH-FA-14`, `LH-QA-04`):

- **Belegt durch Teil II:** die Formen 3 und 4 aus §1, nur für neue Aufzeichnungen; damit aus dem Audit die Header mit Adressen samt Benutzerangabe und Fragment in der Form `#name=` und die vier Query-Namen. Fänger: Tests zu II1 bis II13 (§3), Canary und Matrix; dazu je ein Lauf am gebauten Binary in Review und Verifikation.
- **Grenze im Beleg:** das Handbuch nennt „auch im Fragment wie `#access_token=…`“. Erfasst ist allein der Name unmittelbar hinter `#`; `#/access_token=…` und `#!access_token=…` bleiben im Klartext (§6 Nr. 8), und das Handbuch sagt das nicht.
- **Offen:** Query-Werte in Links im Body und ein gelisteter Name hinter `;` ([slice-redaction-body-links](../done/slice-redaction-body-links.md)); die Antwort des Users zu den [offenen Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 24 bis 32 (§6 Nr. 6 bis 14). `LH-FA-14` und `LH-QA-04` sind damit weiter nicht erfüllt.

**Vorgelegt, nicht entschieden** (dem User am 2026-11-30 gebündelt): *härten* in [slice-redaction-body-links](../done/slice-redaction-body-links.md) für Fragment-Routing (Nr. 26), `#` in der Anfragezeile (Nr. 27) und `Location :` (Nr. 25); *Grenze* für `Link` und `Refresh` mit unkodierten Leerzeichen (Nr. 24), Benutzerangabe mit `\` oder einfachem `/` (Nr. 28), `??password=` (Nr. 29), unkodierte Adresse in einem nicht gelisteten Query-Parameter (Nr. 30), Leerraum im Namen und gefaltete Kopfzeile (Nr. 31), Kopfzeile ohne Doppelpunkt (Nr. 32). Schweigen ist keine Zustimmung.

**Befunde** (je ein Lauf, keine zweite Runde): Review `2026-11-30-slice-redaction-header-query-review` (2 MEDIUM, 3 LOW, 3 INFO), Verifikation `2026-11-30-slice-redaction-header-query-verifikation` (1 MEDIUM, 2 LOW, 1 INFO).

- F-1 (MEDIUM): Nr. 24, im Handbuch genannt. F-2 (MEDIUM): vom Architect entschieden (§6 Nr. 5). F-3, F-4, F-5, F-8: in der Fix-Runde bearbeitet (§3). F-6: bestätigte Grenze. F-7: Nr. 25.
- V-1 (MEDIUM) und V-2 (LOW): in `aa84c6fd` mit Tests behoben, Produktcode unverändert; **nicht erneut geprüft**. V-3 (LOW): Nr. 27. V-4 (INFO): Nr. 26 und 28 bis 32.

**Gates:** der Stempel unter `.harness/state/` (Zeitpunkt 14:55) trägt den Inhalts-Hash, den der Arbeitsbaum von `aa84c6fd` hat (von der Closure nachgerechnet), mit HEAD `17ce8b75`, also vor dem Commit. Die Closure hat den Lauf nicht wiederholt und kennt seine Ausgabe nicht; ob `test` und `race` darin ausgeführt wurden oder aus dem Schicht-Cache kamen, ist nicht belegt. Frisch (`--no-cache-filter`) belegt sind beide Stufen allein durch die Verifikation auf `0ec906e6`, vor den Tests zu V-1 und V-2. Für die Änderungen der Closure (nur Doku) sind `make docs-check`, `make zeichen-check` und `make groessenmarke` gefahren. `make gegenproben` ist nicht gefahren; ein CI-Lauf liegt nicht vor.

**Größe:** 1319 Zeilen von Marke 1800 (Summe aus `git diff --numstat` über die Pfade des Blocks, `a6815fbe..aa84c6fd`; *S* = 1270). Kein Eintrag `ueberschreitung`.

**Abweichung zu §5:** *der Zweig ist gemergt* ist beim Wechsel nach `done/` noch nicht erfüllt; der Merge gehört dem Integrationsschritt.

**Lerneintrag** (`modul-05-planning-harness.md` §Closure- und Lerneintrag-Regeln; keine Regel ist verkörpert, darum kein Anker):

- Benannte Spec-Lücke (`LH-QA-04`, `LH-FA-14`): die Anforderung nennt Geheimnisse, die Spezifikation eine Textregel über Namen und Begrenzer; dazwischen liegen Formen, die weder die Regel erfasst noch Out-of-Scope ausnimmt (§6 Nr. 6 bis 14). Bis zur Antwort ist keine davon Grenze.
- Neuer Sensor: eine Zusage „genau einmal dekodiert“ braucht eine Fixture, die ein zweiter Durchgang anders behandelt; das Alphabet des Orakels führte kein `%` (V-1). Geliefert: `TestNameEinmalDekodiert`, `TestNameEinmalDekodiertAlphabet`. Die Zahl der erzeugten Prüftexte steht als Konstante je Bau-Variante, eine kürzere Prüflänge wird rot (F-5).
- Gezählt, nicht verkörpert (Prüflauf): die Formen außerhalb des Regelwortlauts fanden erst die Proben am gebauten Binary mit rohen Kopf- und Anfragezeilen, nach dem Bau; vor dem Vertrag hatte sie niemand als Menge geführt.

**Register:** je eine Datei `evidence/slice-redaction-header-query.md` in `BEO-REPO/randform-erst-im-review-entschieden` (F-2), `folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (F-3), `vertrag-sagt-mehr-zu-als-ein-gate-prueft` (V-1, F-5, F-8), `menge-im-plan-weicht-vom-orakel-des-tests-ab` (V-2), `nullprobe-grenze-unter-der-paketlaufzeit` (Fix-Runde unter dem Detektor) und dem neuen `klartext-form-ausserhalb-des-regelwortlauts-erst-an-der-probe` (F-1, F-7, V-3, V-4). `folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` stand schon über der Schwelle; ihr Ausgang gehört dem Lese-Schritt der nächsten Welle-Closure.

**Paarungen:** Anker: kein Feld `liegt in`, nichts zu paaren. Folge-Slice: [slice-redaction-body-links](../done/slice-redaction-body-links.md) besteht unter `open/` und führt die Sendung in §1. Register: jede genannte Kennung besteht als Verzeichnis mit `evidence/`.

**Offen für den Integrationsschritt:** Merge nach `main`, danach `make gates` im Hauptbaum mit frisch ausgeführten Stufen `test` und `race`, `make gegenproben` samt Stempel (`src` ist Eingabe), CI-Lauf nach einem Push auf Anweisung des Users; danach der Stand `basis` für [slice-redaction-body-links](../done/slice-redaction-body-links.md). Der Lasttest `abnahme` folgt nach ihm (Roadmap, M7).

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

**Vorgelagert — offene Beobachtungen sichten** (Zähler = Dateien unter `evidence/`, Stand beim Start am 2026-11-30, nach der Closure von [slice-redaction-orte](../done/slice-redaction-orte.md)):

- `BEO-REPO/luecke-gegen-die-anforderung-erst-beim-beschreiben-gefunden` (1×, offen): der Anlass der Härtung.
- `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (3×, offen): Schwelle erreicht, Ausgang beim Lese-Schritt der nächsten Welle-Closure.
- `BEO-REPO/fixture-gleicht-dem-wert-der-mutation` (verkörpert; zuletzt in Teil I): ein Fänger an der Aufrufstelle führt mindestens einen Fall, in dem keine ältere Regel dasselbe Ergebnis erzeugt (Lerneintrag von [slice-redaction-orte](../done/slice-redaction-orte.md) §7).
- `BEO-REPO/antwort-des-owners-auf-weniger-faelle-als-der-vertrag-traegt` (1×, offen): bestätigt sind die drei Fälle der URL-Regel aus §6; die weiteren unter *Ungeprüft* in `SPEC-115` (etwa Parameter hinter `;`, Fragment ohne `name=`) sind es nicht.
- Verkörpert und hier einschlägig: `BEO-REPO/vertrag-sagt-mehr-zu-als-ein-gate-prueft` (97), `BEO-REPO/fix-deckt-die-genannte-mutation-nicht-die-klasse` (86), `BEO-REPO/berichtigung-erreicht-nicht-jede-stelle` (64), `BEO-REPO/randform-erst-im-review-entschieden` (48; in Teil I die Vergleichsform der Namen), `BEO-REPO/unbeschraenkte-menge-ohne-benannte-pruefgrenze` (43), `BEO-REPO/menge-ohne-ihre-positionen` (31), `BEO-REPO/akzeptiertes-negativ-ohne-folge` (23), `BEO-REPO/anpassung-eines-bestehenden-tests-lockert-seinen-faenger` (5), `BEO-REPO/schreiber-und-leser-nicht-als-paar-geprueft` (3).
- `BEO-REPO/bedingter-blockpfad-zaehlt-fremde-zeilen` (7×, geplant): die Verzeichnisse des Blocks zählen Zeilen anderer Arbeit auf `main` mit, wenn der Zweig `main` nach `basis` aufnimmt.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
