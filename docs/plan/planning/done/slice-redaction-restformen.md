# Slice slice-redaction-restformen: Kopfzeilenname mit Leerzeichen und Fragment-Routing

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** ohne Welle, aus demselben Grund wie bei den Vorgängern [slice-redaction-orte](../done/slice-redaction-orte.md) und [slice-redaction-header-query](../done/slice-redaction-header-query.md): keine Closure-Bedingung, die von der DoD verschieden ist.

**Bezug:** `LH-QA-04` (Datensicherheit), `LH-FA-14` (Schutz sensibler Aufzeichnungsdaten), `LH-RB-04` (Schutz von Daten und Zugangsdaten). Keine ADR.

**Berührte Spec-Stellen:** `LH-FA-14.a` in der Spezifikation · `SPEC-115` Nr. 2 (*Name mit Leerzeichen am Ende*, *Kopfzeilen zum Lesen des Bodys mit Leerzeichen am Ende*), Nr. 3, Nr. 8 a (*Fragment-Routing*), d, e und *Ungeprüft* · `SPEC-118` Nr. 13 (Strings eines Bodys und `$value`) und *Ungeprüft* · `SPEC-119` Nr. 6 · `SPEC-120` Nr. 5 · `SPEC-121` Nr. 5 · `SPEC-136` *Ungeprüft*.
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie.

**Verantwortlich:** pt9912 (Zweig slice-redaction-restformen)

**Autor:** pt9912. **Datum:** 2026-11-30.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Bei neuen Aufzeichnungen steht ein Geheimnis in zwei weiteren Formen nicht mehr im Datenverzeichnis: unter einem Kopfzeilennamen mit Leerzeichen am Ende und unter einem gelisteten Namen im Fragment-Routing. Dazu kommt als Auflage aus der Verifikation (V-1): ein Body, dessen `Content-Encoding` oder `Transfer-Encoding` so geschrieben ist, steht nicht mehr gepackt oder mit Chunk-Rahmen im Datenverzeichnis.

**Geschnitten** (Planner, 2026-11-30): die dritte Form, ein rohes `#` im Request-Target, liegt in [slice-redaction-raute](../done/slice-redaction-raute.md) und läuft neben [slice-redaction-body-links](../done/slice-redaction-body-links.md); sie teilt mit den zwei Formen hier keinen Mechanismus. Die Nummern 14 bis 18 der Tabelle sind dorthin gewandert.

**Entscheidung des fachlichen Owners** (User, 2026-11-30, „wie empfohlen“; [offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen), Eintrag Nr. 25, 26, 27): härten, in einem eigenen kleinen Slice nach [slice-redaction-body-links](../done/slice-redaction-body-links.md), nicht in diesem. Der Vertrag steht in der Spezifikation (Architect, `6dade431`), beim Start nicht geliefert; die Lieferung führt §7.

**Liefert** (die Regeln im Einzelnen stehen dort und werden hier nicht wiederholt):

- Ein Kopfzeilenname zählt für den Vergleich mit `REDACT_HEADERS` und den Headern mit Adresse ohne Leerzeichen und Tabulatoren an seinem Ende (`SPEC-115` Nr. 2).
- `#/name=`, `#!name=` und `#!/name=` zählen wie `#name=`, in Headern mit Adresse, in Strings eines Bodys und im Text von `$value` (`SPEC-115` Nr. 8 a, `SPEC-118` Nr. 13).
- (Auflage V-1) `Content-Encoding` oder `Transfer-Encoding` mit Leerzeichen oder Tabulatoren am Ende des Namens: der Body dieser Richtung wird nicht gespeichert, Grund `encoding` (`SPEC-115` Nr. 2, `SPEC-121` Nr. 5).

**Folgen im Betrieb** (aus dem Vertrag): Ein Body mit einem Link der Fragment-Form gilt als geschwärzt; eine ältere Aufzeichnung, deren Request-Body oder Vary-Header die Form trägt, wird beim Abspielen nicht gefunden und wird neu aufgezeichnet. Ein Austausch mit einer so geschriebenen Kopfzeile zum Lesen des Bodys ist `failed` und im Replay `ODR-E5008`, auch wenn sein Body lesbar gewesen wäre. Bestehende Datenverzeichnisse behalten den Klartext.

**Sendungen an diesen Slice** (Planner, 2026-11-30, `AGENTS.md` §3.13):

- aus [slice-redaction-body-links](../done/slice-redaction-body-links.md) §1, bedingte Sendungen (a) und (b): die Bedingung „Ja des Users“ ist eingetreten, der Nehmer ist nach seiner Entscheidung dieser Slice; die Sendung (c) liegt in [slice-redaction-raute](../done/slice-redaction-raute.md);
- aus [slice-redaction-header-query](../done/slice-redaction-header-query.md) §6 Nr. 7 und 8: Herkunft derselben zwei Formen;
- aus [offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 25 und 26;
- aus [offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 35: das Handbuch nennt die bleibenden Reste des Fragment-Routings (`#//name=`, `#!!name=`, `#/!name=`, `#/pfad/name=`, `#%2Fname=`) als Stellen, an denen der Wert stehen bleibt (DoD, *Handbuch und Stand*);
- aus [Verifikation](../../../reviews/2026-11-30-slice-redaction-restformen-verifikation.md) V-1 (§6 Nr. 7): fail-closed schließen, noch in diesem Slice (Entscheidung des Orchestrators nach dem generell genehmigten Vorgehen, 2026-11-30; keine eigene Antwort des Users zu dieser Frage).

**Handbuch-Sendungen aus den offenen Entscheidungen Nr. 33 bis 35, beim Start geprüft** (Planner, 2026-11-30, `main` `38f297d0`): Nr. 33 und Nr. 34 stehen im Handbuch (Leerraum im Parameternamen in Headern, Bodies, `$value` und der Query der Anfrage; Weiterblättern bei geändertem Pfad, auch zu Adressen aus `Location` und `Link`; geliefert von [slice-redaction-body-links](../done/slice-redaction-body-links.md)). Offen ist allein Nr. 35, die Sendung oben. Nr. 36 ist eine offene Frage an den User und keine Sendung an diesen Slice.

**Bedingung von M7** (Setzung des Planners, 2026-11-30): Der Slice liegt vor `Accepted` des Lastenhefts in `done/`, weil `LH-QA-04` für diese zwei Formen sonst nicht erfüllt ist. Die Entscheidung des Users nennt den Zeitpunkt nicht.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Die sechs Formen, die der Owner am 2026-11-30 als Klartext-Grenzen anerkannt hat (offene Entscheidungen Nr. 24 und 28 bis 32, Lastenheft 0.16.0), darunter die Kopfzeile ohne Doppelpunkt, und die früher bestätigten Grenzen aus `LH-FA-14.a` — Entscheidung, kein Code.
- Die Reste des Fragment-Routings (`#//name=`, `#!!name=`, `#/!name=`, `#/pfad/name=`, `#%2Fname=`) — bestätigte Klartext-Grenze (`LH-FA-14.a`, Lastenheft 0.17.0; §6, offene Entscheidung 3), kein Code; allein der Handbuch-Satz gehört hierher (Sendungen).
- Weitere Formen derselben Klasse, die das Lastenheft nicht nennt (etwa `#!/seite/name=`, `#seite/name=`, `#!//name=`, `#!/!name=`): kein Code und keine Änderung am Lastenheft; Handbuch und `SPEC-115` *Ungeprüft* beschreiben die Klasse, die Entscheidung des Owners steht aus (§6, offene Entscheidung 6).
- `Content-Type` mit Leerzeichen im Namen — er wird nicht gelesen: allein ist der Typ unbekannt, neben einem `Content-Type` ohne Leerzeichen gilt dieser, den auch der Client erhält (`SPEC-115` Nr. 2).
- `Content-Length` mit Leerzeichen im Namen und gepackte Bytes oder Chunk-Rahmen ohne jede Kopfzeile, die es sagt — die erste ändert die Bytes des Bodys nicht (`SPEC-115` Nr. 2), die zweite meldet keine Kopfzeile (`SPEC-118` *Ungeprüft*).
- Die Abweisung eines rohen `#` im Request-Target — [slice-redaction-raute](../done/slice-redaction-raute.md).
- Neue Zellen der Matrix von `make test-security` und neue Stufen der Prozess-Tests — §6, offene Entscheidung 1; damit ändert der Slice die Gate-Kette nicht.
- Die URLs in Strings eines Bodys selbst und der Name hinter `;` — [slice-redaction-body-links](../done/slice-redaction-body-links.md); dieser Slice setzt dessen Leser voraus.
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

- [x] **Redaction** (`LH-FA-14`, `LH-QA-04`): Kopfzeilenname mit Leerzeichen am Ende und Fragment-Routing werden nach `SPEC-115` Nr. 2 und 8 a geschwärzt, in Headern, Bodies und `$value`; Record und Replay bilden denselben Match-Key; je Zusage der Tabelle ein Test mit gesehener Mutation, bei der unbeschränkten Menge nach `AGENTS.md` §3.17.
- [x] **Kopfzeilen zum Lesen des Bodys** (Auflage V-1; `LH-QA-04`, `LH-FA-14`): Nach `SPEC-115` Nr. 2 wird der Body einer Richtung mit `Content-Encoding` oder `Transfer-Encoding` unter einem Namen mit Leerzeichen am Ende nicht gespeichert; Zeilen 5 und 21 bis 25 je mit gesehener Mutation; Handbuch-Absatz *Header-Name mit Leerzeichen am Ende* und die `*Stand:*`-Sätze in `SPEC-115` Nr. 2 und `SPEC-121` Nr. 5 nachgezogen, mit Zeile der Änderungs-Tabelle. (Beleg allein vom Implementer, `28e22dc3`; kein Review und keine Verifikation, §7.)
- [x] **Handbuch und Stand** (`LH-RB-04`), `make handbuch-check` grün: Die Sätze zu `#/…` und `#!…` stimmen mit dem Binary, die Folgen aus §1 und die Reste des Fragment-Routings (Sendungen) stehen im Handbuch; in `SPEC-115` sind die `*Stand:*`-Sätze der zwei Regeln (Nr. 2, Nr. 8 a) und die zwei Sätze zum Stand davor („solange … nicht geliefert“, „auch nach dessen Lieferung“) nachgezogen, dazu die Änderungs-Tabelle der Spezifikation.

Ohne Zählung:

- [x] Vertrag in der Spezifikation (Architect, `6dade431`).
- [x] Vertrag der Auflage V-1 vor ihrem Code (Architect, 2026-11-30): `SPEC-115` Nr. 2, `SPEC-121` Nr. 5, `SPEC-118` und `SPEC-136` *Ungeprüft*; Tabelle, Raster und Pfade des Blocks (§3, §6).
- [x] Vor dem ersten Code-Commit: Der Architect hat Tabelle, Raster und seinen Teil des Blocks der Größenmarke (`pfad`, `produktcode`, `fakes`), der Planner `basis`, `schaetzung` und `marke` (§4).
- [x] `make gates` grün (Implementer am Stand `28e22dc3`; Grenze in §7, *Gates*).
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8). Der Report deckt den Stand `31c73701`, nicht die Auflage V-1 (§7).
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
| `src/hexagon/model/redaction.go`, `redaktor_url.go` | update | Namensvergleich ohne Leerzeichen am Ende (`SPEC-115` Nr. 2); zusätzlicher Vergleich im Fragment (Nr. 8 a) |
| Tests unter `src/hexagon/model/` und `src/hexagon/services/record/` | neu / update | Happy, Boundary, Negative je Zusage (`LH-FA-14`) |
| `tests/integration/kopfname_test.go`, `link_test.go` | neu / update | Verdrahtung: roher Upstream mit `Location : …` und `Set-Cookie : …`; Fall im Rundlauf (`LH-QA-04`) |
| `docs/user/benutzerhandbuch.md` | update | DoD, Punkt 3; Fix-Runde: Klartext-Klasse im Fragment, Folge eines `Content-Encoding` mit Leerzeichen |
| `spec/spezifikation.md` | update | `*Stand:*`-Sätze (DoD, Punkt 3); Fix-Runde: `SPEC-115` Nr. 2 und *Ungeprüft*, `SPEC-136` *Ungeprüft* |
| `docs/plan/planning/offene-entscheidungen.md` <!-- d-check:ignore (Datei entfernt, Stand in planning/README.md) --> | update | Fix-Runde: Frage zur Klartext-Klasse im Fragment (§6 Nr. 6) |
| `src/hexagon/services/record/header.go`, `ende.go` | update | Auflage V-1: Namen `Content-Encoding` und `Transfer-Encoding` mit Leerzeichen am Ende ergeben in beiden Richtungen eine unbekannte Kette; allein die Namen zählen, nicht die Werte (`werteVon` reicht für eine leere Liste nicht) |
| `src/hexagon/services/record/kopfname_test.go`, `tests/integration/kopfname_test.go` | update | Auflage V-1: die zwei Tests, die das bisherige Verhalten halten, und der Fall am Prozess (Zeilen 5, 21 bis 25) |
| `spec/spezifikation.md`, `docs/user/benutzerhandbuch.md` | update | Auflage V-1: Vertrag (Architect), *Stand* und Handbuch-Absatz (Implementer); die Sätze zum Entpacken, zum gepackt gespeicherten `$value` und „Ohne erkannten Typ“ stimmen danach mit `SPEC-115` Nr. 2 |

**Leser des geänderten Verhaltens** (`grep` unter `src/`, `tests/`, `harness/vertraege/`, `docs/user/`; Planner beim Start, 2026-11-30, `main` `38f297d0`):

- `RedigiereHeader` rufen `services/record/ende.go` und `model/schluessel.go`; `OhneRedigierte` (`services/replay/antwort.go`) vergleicht allein Marker. `Content-Type` und `Content-Encoding` liest `services/record` über einen eigenen Namensvergleich (`werteVon`), nicht über die Redaction (Zeile 5).
- `src/hexagon/model/redaktor_url_test.go` führt `Location ` mit Leerzeichen unter den Namen, die nicht untersucht werden (`TestRedigiereHeaderURLHeader`); das ist das alte Verhalten. Der Name wechselt auf die Gegenseite, die übrigen Namen bleiben geprüft.
- Dieselbe Datei trägt ein Orakel der URL-Regel (`urlOrakelWerte`), dessen Alphabete `#`, `/` und den gelisteten Namen `t` führen: Es kennt das Fragment-Routing nicht und weicht mit der Lieferung ab. Es wird ohne Code des Lesers um die Regel ergänzt (`AGENTS.md` §3.17); die Prüflänge steht in `urlpruefung_voll_test.go` und `urlpruefung_detektor_test.go`.
- Handbuch: zwei Sätze nennen `#/access_token=…` und `#!access_token=…` als stehenbleibend (Absatz *Adressen in Headern*, erster Punkt; Liste *Auch in den Adressen in Headern und Bodies bleibt manches stehen*).
- `SPEC-041` Nr. 11 führt in M9 allein `#access_token=c`; unter `tests/` hält kein Test `#/` oder `#!` wörtlich als Klartext fest.
- [slice-redaction-raute](../done/slice-redaction-raute.md) (Zweig, Stand `f6e539eb`) legt im selben Test-Paket `tests/integration` die Namen `ausgabe`, `prozess`, `freieAdresse`, `startBefehl`, `zweiZaehler` und Namen mit `raute` an; neue Hilfen hier heißen anders, sonst übersetzt das Paket nach dem Merge nicht.

**Überschneidung mit [slice-redaction-raute](../done/slice-redaction-raute.md)** (`git diff main...slice-redaction-raute`, Stand `f6e539eb`): keine gemeinsame Quell- oder Testdatei. Gemeinsam sind `docs/user/benutzerhandbuch.md` (jener Slice: die Zeile `Stand:` im Kopf und die zwei Zeilen zu `ODR-E5006`) und `spec/spezifikation.md` (jener: die Abschnitte zum HTTP-Adapter und die Zeile zum Fehlercode; beide: die Änderungs-Tabelle). Textkonflikte beim Merge, kein geteilter Mechanismus; die zwei Slices laufen nebeneinander.

**Tabelle *Zusage · Fänger*** (`AGENTS.md` §3.15; Entwurf des Planners aus dem Vertrag, vom Architect geprüft, §6; Testnamen sind Vorgaben):

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| 1 | Ein Name mit Leerzeichen oder Tabulatoren am Ende gleicht für `REDACT_HEADERS` samt Default dem Namen ohne sie, ohne Beachtung der ASCII-Schreibweise; der Header trägt allein den Marker (`SPEC-115` Nr. 2) | `TestRedigiereHeaderLeerzeichenAmEnde` (Schleife: Default-Namen × ein und mehrere Leerzeichen, Tabulator, gemischt × Schreibweise) | nur das Leerzeichen entfernt; nur ein Zeichen entfernt | andere |
| 2 | Dasselbe für die acht Header mit Adresse: URL-Regel mit dem Profil dieses Namens; `REDACT_HEADERS` geht vor (Nr. 2, 3) | `TestRedigiereHeaderLeerzeichenURLHeader` (acht Namen, beide Profile) | Profil am Namen mit Leerzeichen bestimmt; Vorrang übersehen | andere |
| 3 | Der Name bleibt im Ergebnis byte-gleich; `Location` und `Location ` sind zwei Einträge, jeder für sich redigiert; die zweite Anwendung ist gleich (Nr. 2) | `TestRedigiereHeaderLeerzeichenZweiEintraege` | Name getrimmt ausgegeben; Einträge zusammengeführt | andere |
| 4 | Führendes oder inneres Leerzeichen, ein Name nur aus Leerzeichen, anderer Leerraum am Ende (CR, LF, VT, U+00A0) und `Location https` gleichen keinem Eintrag (Nr. 2) | `TestRedigiereHeaderLeerzeichenRandformen` (aus Bytewerten) | `strings.TrimSpace`; alle Leerzeichen entfernt | andere |
| 5 | `Content-Type` mit Leerzeichen am Ende wird nicht gelesen: allein ist der Typ unbekannt und der Body nicht gespeichert, neben einem `Content-Type` ohne Leerzeichen gilt allein dieser (Nr. 2) | `TestInhaltstypMitLeerzeichenAmEnde` (`services/record`; neuer Fall: beide Zeilen nebeneinander, Body gespeichert) | der Vergleich ohne Leerzeichen gilt auch für den Typ | andere |
| 6 | Antwort eines Upstreams mit `Location : …` und `Set-Cookie : …` in Rohbytes: kein Wert im gespeicherten Austausch (`SPEC-120` Nr. 5) | `TestKopfnameMitLeerzeichenAmEnde` (`tests/integration`, roher TCP-Upstream; Kontrolle: der Austausch ist gespeichert) | Namensvergleich ohne Kürzen | andere |
| 7 | `#/name=`, `#!name=`, `#!/name=` zählen wie `#name=`, in beiden Profilen; Ende und Ersatz des Werts wie sonst, der Text vor `=` byte-gleich (Nr. 8 a) | `TestURLRegelFragmentRouting` (Beispiele des Vertrags; Präfixe × gelistete Namen × beide Profile) | nur `/` übersprungen; nur `!` übersprungen | andere |
| 8 | Genau ein `!`, dann ein `/`: `#//`, `#!!`, `#/!`, `#/pfad/`, `%21`, `%2F` und `!` oder `/` hinter `?`, `&`, `;` ändern nichts; ein leerer Rest trifft nie (Nr. 8 a) | `TestURLRegelFragmentRoutingGrenzen` (Generator gegen das Orakel, Alphabet, Prüfgrenze und Parameter-Mengen unter der Tabelle) | ganze Folge aus `!` und `/` übersprungen; Regel auch hinter `?`; „beginnt der Rest noch mit `/`“ entfernt (rot allein mit dem Eintrag `/t`) | andere |
| 9 | Der Name samt `!` und `/` wird daneben wie bisher verglichen (Nr. 8 a) | `TestURLRegelFragmentRoutingEigenerName` (konfigurierter Name, der mit `/` oder `!` beginnt) | der zusätzliche Vergleich ersetzt den bisherigen | andere |
| 10 | Die Längengrenze aus Nr. 8 d gilt für den Rest hinter dem Präfix: an der Grenze mit `#!/` trifft er, darüber nie | `TestURLRegelFragmentRoutingLaenge` (Eintrag `refresh_token`, ganz `%XX`-kodiert an der Grenze; darüber um 1, 2, 3 und viele Bytes; die drei Präfixe) | Grenze auf den Namen samt Präfix angewandt; Sammelgrenze des Namens nicht um das Präfix erweitert (bei kurzen Einträgen unsichtbar, die Länge der Ausnahme-Schlüssel verdeckt sie) | andere |
| 11 | Zusammenwirken mit der Benutzerangabe und Wiederholung: die zweite Anwendung ist gleich und ohne Änderung (Nr. 8 a, e; `#//x@access_token=v`) | Orakel der Zeile 8 mit `@` im Alphabet, je Ergebnis zweimal angewandt | Präfix am Ergebnis statt an der Eingabe erkannt | andere |
| 12 | In Strings eines Bodys und im Text von `$value` gilt dieselbe Regel, auch für `#`, `!`, `/` in Escape-Schreibweise, unabhängig von der Zerlegung in Reads (`SPEC-118` Nr. 8, 13) | `TestRedigiereBodyURLFragmentRouting` (Escapes aus Bytewerten, jede Zweiteilung) | Regel nur für Header; Escape von `!` als gewöhnliches Zeichen | andere |
| 13 | Request-Body mit der Form: Record und Replay bilden denselben Key, ein anderer Wert trifft; die geänderte Antwort braucht `REPLAY_REDACTED_BODIES=true` (`SPEC-115` Nr. 8 a, Folge) | `TestSchluesselFragmentRouting` (Request-Body durch den Redaktor; `Referer` in `MATCH_VARY_HEADERS`), Fall in `TestRundlaufGeschwaerzterNextLink` | zusätzlicher Vergleich entfernt; Replay redigiert den Request-Body nicht (Rundlauf) | andere |
| 19 | Akzeptiert: `#//name=`, `#!!name=`, `#/!name=`, `#/pfad/name=`, `#%2Fname=` und `Location https` bleiben Klartext (Grund: der Name ist ein anderer, weitere Zerlegung träfe Pfade fremder Routing-Anwendungen; Folge: Wert gespeichert; Maß: die in `LH-FA-14.a` als Grenze genannten Formen; die Klasse darüber hinaus in Zeile 20) | Fälle der Zeilen 4 und 8, die das Stehenbleiben zeigen | — | andere |
| 20 | Fix-Runde: Hinter `#`, `#!`, `#/`, `#!/` zählt allein der unmittelbar folgende Name; steht anderes davor (Pfad, weitere `/` oder `!`, `%21`, `%2F`, `\`), bleibt der Wert; mit `?`, `&`, `;` oder `#` unmittelbar vor dem Namen wird er ersetzt (Beschreibung in Handbuch und `SPEC-115` *Ungeprüft*; die Klasse ist nur für die Formen in `LH-FA-14.a` als Grenze bestätigt, §6 Nr. 6) | `TestURLRegelFragmentRoutingUnmittelbar` (Formen des Handbuchs; jedes Zwischenstück bis vier der Bausteine `!`, `/`, `s`, `=`, `%21`, `%2f`, `\`: 2801, direkt und mit vier Trennern, beide Profile) | alle `!` und `/` übersprungen; letztes Pfadstück verglichen; `%2F` übersprungen; `\` übersprungen; `?` bzw. `;` beginnt im Fragment keinen Namen | andere |
| 21 | Fix-Runde: Eine Kopfzeile des Upstreams mit Leerzeichen vor dem `:` erreicht den Client weder beim Aufzeichnen noch beim Abspielen | `TestKopfnameMitLeerzeichenBeimClient` (`tests/integration`: Header mit Adresse, gelisteter, zwei nicht genannte und `Content-Type` in einem Austausch, der aufgezeichnet und abgespielt wird; Kontrolle ohne Leerzeichen in beiden Modi). Angepasst durch V-1: `Content-Encoding` und `Transfer-Encoding` mit Leerzeichen stehen in einem zweiten Austausch; die Prüfung beim Aufzeichnen bleibt dieselbe, sein Abspielen ist 422 `ODR-E5008` | der Adapter kürzt den Namen (ganz; ein Leerzeichen); allein der Record-Dienst kürzt; allein die Wiedergabe kürzt | andere |
| 22 | V-1: `Content-Encoding` oder `Transfer-Encoding` mit Leerzeichen oder Tabulatoren am Ende, in Anfrage und Antwort: der Body wird nicht gespeichert, Grund `encoding`, der Strom geht byte-gleich weiter; kein Wert und keine Zeile daneben ändert das (`SPEC-115` Nr. 2, `SPEC-121` Nr. 5) | `TestInhaltstypMitLeerzeichenAmEnde` als Schleife: zwei Namen × ein Leerzeichen, zwei, Tabulator, gemischt × Schreibweise × Werte `identity`, `gzip`, `deflate`, `br`, `chunked`, leer, Kommaliste, zwei Zeilen, leere Liste × beide Richtungen; Body je lesbares JSON (ohne die Regel wäre er gespeichert); dazu korrektes `Content-Encoding: gzip` mit gzip-Body daneben und `Content-Type ` daneben (Grund bleibt `encoding`) | Regel allein für `Content-Encoding`; nur bei Werten außer `identity`; nur ohne korrekte Kopfzeile daneben; Werte statt Namen geprüft; nur ein Zeichen oder allein Leerzeichen gekürzt; nur in der Antwort | andere |
| 23 | V-1: Die Regel gilt für jeden Body-Weg, auch für einen Body ohne Rohbyte | `TestInhaltstypMitLeerzeichenAmEnde`: Schleife über JSON, `$metadata`, `$value`, `$count`, leeren Antwort-Body und den Request-Body, jeder ohne die Kopfzeile als Kontrolle gespeichert | Regel übersprungen bei `Metadata`, `Zaehlung` oder `Wert`; leerer Body gilt als ohne Body | andere |
| 24 | V-1: Kein anderer Name löst die Regel aus: die zwei Namen ohne Leerzeichen am Ende (`identity` bleibt gespeichert), führendes oder inneres Leerzeichen, CR, VT, U+00A0 am Ende (aus Bytewerten), `Content-Length `, `Content-Transfer-Encoding `, `Content-Encodings `; Antworten ohne Body nach HTTP (`HEAD`, 204, 304) bleiben `complete` | `TestInhaltstypMitLeerzeichenAmEnde`: Schleife über diese Namen und Fälle | `strings.TrimSpace`; Vergleich als Präfix oder Teilfolge; Regel schon beim Namen ohne Leerzeichen; Exchange ohne Body `failed` | andere |
| 25 | V-1 am Prozess: ein mit `deflate` gepackter `$value` unter `Content-Encoding : ` und ein `$value` mit Chunk-Rahmen unter `Transfer-Encoding : chunked`, der den Namen `access_token` zerteilt, stehen weder gepackt noch gerahmt in `DATA_DIR`; der Client erhält beim Aufzeichnen die Bytes des Upstreams, das Abspielen ist 422 `ODR-E5008`, auch mit `REPLAY_REDACTED_BODIES=true` | `TestRahmungMitLeerzeichenAmEnde` in `tests/integration/kopfname_test.go` (roher TCP-Upstream; gepackte Bytes aus Bytewerten wie in der Verifikation, `REDACT_QUERY_PARAMS` mit `m`; Kontrolle: der Austausch ist angelegt, derselbe Lauf ohne die zwei Kopfzeilen findet die Bytes) | Regel entfernt; allein `Content-Encoding` | andere |

**Orakel der Fragment-Regel** (Architect; ohne Code des Lesers, `AGENTS.md` §3.17):

- *Regel.* In `urlOrakelWerte` allein im Zweig eines Namens, den `#` beginnt (nicht `?`, `&`, `;`). Der Name *n* ist wie bisher der Eingabetext hinter `#` bis zum `=` (`gleichNach`). Er trifft, wenn `urlOrakelTrifft(n)` gilt (wie bisher) **oder** wenn für eines der drei Literale *p* aus `!`, `/`, `!/` gilt: *n* beginnt mit *p*, der Rest *w* dahinter ist nicht leer, beginnt nicht mit `/`, und `urlOrakelTrifft(w)`. Höchstens ein *p* erfüllt die ersten drei Bedingungen. Länge und Dekodierung gelten damit für *w*; `%21` und `%2F` sind keine Präfixe, weil der Vergleich am rohen *n* steht. Ende des Werts, Ausnahme (`setzt`) und der Zweig hinter `;` bleiben unverändert: `#` setzt nie eine Ausnahme. Der Leser geht zeichenweise vor; das Orakel zählt die Literale auf und übernimmt seine Schritte nicht.
- *Bestand.* Die vorhandenen Reihen führen `#`, `/` und `t` und laufen mit dem so ergänzten Orakel unverändert weiter; `urlOrakel` und die Body-Tests erben die Regel.
- *Generator der Zeilen 8 und 11.* Eigene Reihe mit eigener Zählung, `urlReihen` und `urlPrueftexte` bleiben: Bausteine `#`, `!`, `/`, `//`, `=`, `t`, `@`, `?`, `&`, `;`, im Profil *eingebettet* zusätzlich das Leerzeichen; jede Folge bis `urlPrueflaenge-1` Bausteine (Prüfgrenze); Parameter-Mengen {`t`} und {`t`, `/t`, `!t`}; jedes Ergebnis zweimal angewandt. Die zweite Menge ist nötig: nur ein Eintrag mit `/` am Anfang unterscheidet, ob „beginnt der Rest noch mit `/`“ gilt, und an ihm hängt die Wiederholbarkeit (`#//x@t=v`).
- *Negativ.* Folgen über der Prüfgrenze und Einträge außerhalb der zwei Mengen führt kein Generator (die Menge ist unbeschränkt); die Länge führt Zeile 10, Escapes im Body führt Zeile 12.

**Größenmarke** (Teil des Architect: `pfad`, `produktcode`, `fakes`, geprüft und unverändert; Teil des Planner: `basis`, `schaetzung`, `marke`):

```groessenmarke
pfad: src/hexagon/model/redaction.go
pfad: src/hexagon/model/redaktor_url.go
pfad: src/hexagon/model/redaction_test.go
pfad: src/hexagon/model/redaktor_url_test.go
pfad: src/hexagon/model/redaktor_url_body_test.go
pfad: src/hexagon/model/schluessel_test.go
pfad: src/hexagon/model/urlpruefung_voll_test.go
pfad: src/hexagon/model/urlpruefung_detektor_test.go
pfad: src/hexagon/model/export_test.go
pfad: src/hexagon/services/record/kopfname_test.go
pfad: tests/integration/kopfname_test.go
pfad: tests/integration/link_test.go
pfad: src/hexagon/services/record/header.go
pfad: src/hexagon/services/record/ende.go
produktcode: 60
fakes: 1
basis: 38f297d0
schaetzung: 1380
marke: 1900
```

Marke beim Start gesetzt (Planner, 2026-11-30, `SPEC-128` Nr. 1): 14 Zeilen `andere`, `produktcode` 60, `fakes` 1 (der rohe Upstream der Zeile 6) ergeben *S* = 1380 und *M* = 1900; keine Schnittfrage. Der Block nennt Dateien und kein Verzeichnis, damit die Messung keine Zeilen eines anderen Slice zählt. Wer eine weitere Datei unter `src/`, `tests/` oder `tools/` anlegt oder ändert, ergänzt sie im Block (`AGENTS.md` §3.9).

Auflage V-1 (Architect, 2026-11-30): zwei Pfade ergänzt, beide seit `basis` bisher unverändert. `marke` bleibt, sie steht nach dem ersten Code-Commit fest (`SPEC-128` Nr. 5 c); auch `schaetzung`, `produktcode` und `fakes` bleiben, die gewachsene Tabelle meldet das Gate als Hinweis. Gemessen sind 838 von 1900 Zeilen; die Auflage hat darunter Platz, kein Schnitt.

**Messung beim Handoff** (Implementer, 2026-11-30): 715 Zeilen (Summe aus `git diff --numstat 38f297d0..` über die Dateien des Blocks, Tests eingeschlossen), unter der Marke; `export_test.go` blieb unverändert. Nach der Fix-Runde, gleiche Messung bis `8b061c3f`: 838 Zeilen, unter der Marke. Mit der Auflage V-1, gleiche Messung: 1287 Zeilen, unter der Marke.

**Messung bei der Closure** (Planner, 2026-11-30, `SPEC-128` Nr. 9, `make groessenmarke` auf `28e22dc3`): Ende `Messpunkt slice-redaction-restformen.md: zeilen=20 nebenlaeufig=0 fakes=1 produktcode=60 schaetzung=1860 marke=1900 messung=1287`; von Hand: Produktcode 55 (Summe aus `git diff --numstat 38f297d0..` über die vier Quelldateien; erwartet 60). Handoff 715. Ende ÷ Handoff 1,80, Ende ÷ *S* (1380, Block) 0,93. Auslastung 1287 ÷ 1900 = 0,68: zwischen 0,45 und 1,00, keine Meldung an den Architect. Die Hinweis-Zeile des Gates nennt für die gewachsene Tabelle 1860 statt 1380 (§3, *Auflage V-1*).

**Umsetzung** (Implementer, 2026-11-30). `RedigiereHeader` vergleicht den Namen ohne Leerzeichen und Tabulatoren am Ende, mit `REDACT_HEADERS` wie mit den URL-Headern; das Ergebnis behält ihn byte-gleich. Der Leser der URL-Regel merkt sich, ob ein Name hinter `#` begann, vergleicht ihn am `=` zusätzlich ohne `!` und danach ohne `/` und sammelt ihn dafür um zwei Bytes über die Grenze hinaus. Kein Port, kein Dienst, kein Key-Format geändert; `RedigiereQuery` bleibt. Der bestehende Test `TestRedigiereHeaderURLHeader` führt `Location ` jetzt auf der Gegenseite (der ganze Wert wird verlangt), die übrigen Namen bleiben geprüft. Handbuch: Absatz *Header-Name mit Leerzeichen am Ende*, die zwei Sätze zum Fragment berichtigt, die Reste als eigene Zeile der Liste (Sendung Nr. 35), die Folge für ältere Aufzeichnungen unter *Vorhandene Datenverzeichnisse*. Spezifikation: die zwei *Stand*-Sätze, die zwei Sätze zum Stand davor und eine Zeile der Änderungs-Tabelle.

*Zusage · Mutation · roter Test* (Mutationslauf `tools/harness/mutationslauf.sh` im Image `odata-recorder:race`, ein Prozess je Mutation, alle Klasse `andere`; keine Zusage zur Nebenläufigkeit):

| Nr. | Mutation | roter Test |
|---|---|---|
| 1 | nur Leerzeichen gekürzt; nur ein Zeichen je Art gekürzt | `TestRedigiereHeaderLeerzeichenAmEnde` |
| 2 | Profil am ungekürzten Namen (ganz; allein *eingebettet*); `REDACT_HEADERS` am ungekürzten Namen | `TestRedigiereHeaderLeerzeichenURLHeader` |
| 3 | Name gekürzt ausgegeben und zusammengeführt; Nicht-Token ohne Schreibweise zusammengeführt | `TestRedigiereHeaderLeerzeichenZweiEintraege` |
| 4 | `TrimSpace`; alle Leerzeichen entfernt; auch CR und LF gekürzt; auch vorn gekürzt | `TestRedigiereHeaderLeerzeichenRandformen` |
| 5 | `werteVon` des Record-Dienstes kürzt den Namen | `TestInhaltstypMitLeerzeichenAmEnde` |
| 6 | Vergleich ohne Kürzen; zusätzlicher Vergleich im Fragment entfernt | `TestKopfnameMitLeerzeichenAmEnde` |
| 7 | nur `/` übersprungen; nur `!` übersprungen; der gekürzte Name setzt die Ausnahme; Regel auch in `raw_query` (`!`) | `TestURLRegelFragmentRouting` |
| 8, 11 | ganze Folge aus `!` und `/`; auch hinter `?`; auch hinter `&`; Merker nie zurückgesetzt; „Rest beginnt mit `/`" entfernt; auch am Namen hinter `;`; dekodiert vor dem Anfang; Name am Ergebnis hinter `@` neu begonnen | `TestURLRegelFragmentRoutingGrenzen` |
| 9 | zusätzlicher Vergleich ersetzt den bisherigen | `TestURLRegelFragmentRoutingEigenerName` |
| 10 | Grenze auf den Namen samt Anfang; Sammelgrenze nicht erweitert; nur um eins | `TestURLRegelFragmentRoutingLaenge` |
| 12 | im JSON-String bzw. im Text von `$value` nach jedem Byte ohne Merker; Escape von `#`, von `!`, von `/` als gewöhnliches Zeichen (drei Mutationen) | `TestRedigiereBodyURLFragmentRouting` |
| 13 | zusätzlicher Vergleich entfernt; `Referer` ohne Parameter-Liste | `TestSchluesselFragmentRouting` |
| 13 | Replay redigiert den Request-Body ohne Parameter-Liste | `TestRundlaufGeschwaerzterNextLink` (Teil `fragmentRundlauf`) |

*Generator der Zeilen 8 und 11:* `TestURLRegelFragmentRoutingGrenzen`, Orakel `urlOrakel` samt `urlOrakelFragment`; er zählt 6119656 Texte (`make test`, Länge bis 6) und 54432 unter dem Detektor (bis 4).

*Probe am gebauten Binary* (roher TCP-Upstream, Modus `record`, im Container ohne Netz): Stand `a30ce400` trägt im Datenverzeichnis sieben von sieben Canaries (Kopfzeilen `Location :`, `Set-Cookie :`, `X-Api-Key  :`; `#!/` in `Content-Location`; `#/` und `#!` im Body; `#/` im `Referer` der Anfrage), der neue Stand keinen; die Kontrolle `#//` im Body und ein nicht gelisteter Kopfname mit Leerzeichen stehen in beiden. Der Client erhielt in beiden Ständen keine der Kopfzeilen mit Leerzeichen.

*Laufzeit unter dem Detektor* (`go test -race ./src/hexagon/model/`, Container mit 4 CPU, 4 GiB, je ein Lauf, Implementer): Basis 172,8 s (Last des Hosts davor 7,23, danach 5,72), neuer Stand 180,6 s (5,72, 6,63). Ein Lauf je Seite belegt weder Gewinn noch Verlust; beide liegen unter der Schwelle von 450 s aus `SPEC-122` Nr. 5. Im Lauf von `make gates` auf `65a5ae8a` (alle Pakete zugleich) nannte die Stufe `race` für `hexagon/model` 244,8 s.

**Fix-Runde nach dem Review** (Implementer, 2026-11-30; Produktcode unverändert). Je Mutation eine frische Kopie des Baums in einem Container ohne Netz und Mount, ein Lauf je Mutation, Nullprobe grün; alle Klasse `andere`, kein `mutationslauf.sh`, weil die Fehlertexte je Mutation gelesen wurden.

| Zeile | Mutation | roter Test und Grund |
|---|---|---|
| 20 | alle `!` und `/` am Anfang übersprungen | `TestURLRegelFragmentRoutingUnmittelbar`: `#//`, `#!//`, `#!/!`, `#!!` ersetzt |
| 20 | der Teil hinter dem letzten `/` verglichen | ebenda: `#!/seite/`, `#seite/`, `#/seite/` ersetzt |
| 20 | `%2F` übersprungen; `\` übersprungen | ebenda: `#%2F…` bzw. `#\…` ersetzt |
| 20 | `?` bzw. `;` beginnt im Fragment keinen Namen | ebenda: `#!/seite?` bzw. `#!/seite;` bleibt stehen |
| 21 | Adapter kürzt den Namen (ganz; ein Leerzeichen) | `TestKopfnameMitLeerzeichenBeimClient`: Zeilen `record` und `replay` |
| 21 | allein der Record-Dienst kürzt | ebenda: allein `record` |
| 21 | allein die Wiedergabe kürzt | ebenda: allein `replay` |

*Probe zu Zeile 22 in ihrer Fassung vor der Auflage V-1* (Prozess im Test-Container, roher TCP-Upstream, `Content-Encoding : …`): der Client erhält die gepackten Bytes byte-gleich ohne `Content-Encoding`; `gzip` und `deflate` (Stufen 0, 6, 9) bei JSON, `$metadata`, `$value` und `$count`: 24 von 24 nicht gespeichert; `identity`: gespeichert; Abspielen eines gepackten JSON ist 422 `ODR-E5008`, mit und ohne `REPLAY_REDACTED_BODIES=true`. Von 866495 Texten bis drei Zeichen sind mit `deflate` bei Stufe 9 16772 gepackt gültiges UTF-8 (Stufen 1 und 6: keiner); ein solcher `$value` (`~q `) wird gepackt gespeichert und beim Abspielen mit 200 ohne `Content-Encoding` ausgeliefert.

**Auflage V-1, Umsetzung** (Implementer, 2026-11-30). `codierungVon` in `services/record/header.go` liefert für beide Aufrufe von `Tee` ein leeres Glied, sobald ein Name auf Leerzeichen oder Tabulatoren endet und ohne sie `Content-Encoding` oder `Transfer-Encoding` gleicht; `Tee` verwirft die Aufnahme damit wie bei jeder unbekannten Kette. Pipeline, Ports und Adapter sind unverändert. Handbuch: der Absatz *Header-Name mit Leerzeichen am Ende* nennt die Regel, die Folgen und die Antworten ohne Body; die Sätze zum Entpacken und zum gepackt gespeicherten `$value` stehen nicht mehr darin. Spezifikation: die *Stand*-Sätze in `SPEC-115` Nr. 2 und `SPEC-121` Nr. 5 und eine Zeile der Änderungs-Tabelle.

*Zusage · Mutation · roter Test* (Wegwerf-Werkzeug der Rolle im Container ohne Netz und Mount, je Mutation eine frische Kopie des Baums, ein Lauf je Mutation, Nullprobe grün; 46 Mutationen, 46 rot, kein Übersetzungsfehler; alle Klasse `andere`, keine Zusage zur Nebenläufigkeit). `TestInhaltstyp…` steht für `TestInhaltstypMitLeerzeichenAmEnde`:

| Nr. | Mutation | roter Test |
|---|---|---|
| 22 | Regel entfernt; allein `Content-Encoding`; allein `Transfer-Encoding`; `identity` ausgenommen; leere Liste ausgenommen; leerer Wert ausgenommen; nur ohne richtige Kopfzeile daneben; Werte statt Namen; leere Liste statt leeres Glied; ein Zeichen je Art gekürzt; nur Leerzeichen; nur Tabulator; Schreibweise beachtet; nur Antwort; nur Anfrage; Strom nicht weitergereicht (16) | `TestInhaltstyp…` (Teile *der Name genuegt*, *daneben*) |
| 22 (Raster *Abbruch*) | die Pipeline wartet bei unbekannter Kette das Ende des Stroms ab und meldet `abbruch` | `TestInhaltstyp…` (*Abbruch*) |
| 23 | Regel nicht bei `$metadata`; nicht bei `$count`; nicht bei `$value`; ein Body ohne Rohbyte gilt als ohne Body | `TestInhaltstyp…` (*jeder Body-Weg*) |
| 24 | `TrimSpace`; auch vorn gekürzt; alle Leerzeichen entfernt; auch CR und LF gekürzt; Vergleich als Präfix, als Suffix, als Teilfolge; schon beim Namen ohne Leerzeichen; `Content-Length` ebenso | `TestInhaltstyp…` (*andere Namen*) |
| 24 | Antwort ohne Body nach HTTP wird `failed`; Anfrage ohne Body wird `failed` | `TestInhaltstyp…` (*ohne Body*) |
| 5 | `werteVon` kürzt den Namen; `Content-Type` verwirft wie die zwei Namen | `TestInhaltstyp…` (*Inhaltstyp*) |
| 25 | Regel entfernt; allein `Content-Encoding`; allein `Transfer-Encoding`; Werte statt Namen (rot allein am Abspielen mit `REPLAY_REDACTED_BODIES=true`); Regel nur in der Anfrage | `TestRahmungMitLeerzeichenAmEnde` |
| 21 | Adapter kürzt den Namen (ganz; ein Leerzeichen; allein `Content-Encoding`); allein der Record-Dienst kürzt; allein die Wiedergabe kürzt; `werteVon` kürzt den Namen; Regel entfernt | `TestKopfnameMitLeerzeichenBeimClient` |

*Generierte Menge der Zeile 22:* Schleife über 2 Namen in je 4 Schreibweisen, 5 Enden (ein und zwei Leerzeichen, Tabulator, beide Folgen aus Leerzeichen und Tabulator), 9 Werte und 2 Richtungen; der Test zählt 720 Durchläufe, Orakel: verworfen mit `encoding`, kein Blob begonnen, Bytes unverändert weiter. Daneben 9 Fälle mit zweiter Kopfzeile je Richtung. *Zeile 24:* 28 Namen je Richtung, 56 gezählte Durchläufe. Die Zeichen CR, LF, VT und U+00A0 und die gepackten Bytes entstehen aus Bytewerten; gegengelesen (`LC_ALL=C grep -P` auf NBSP und BOM, je 0 Treffer) sind `services/record/kopfname_test.go` und `tests/integration/kopfname_test.go`.

*Angepasste Tests und ihre Fänger.* `TestKopfnameMitLeerzeichenBeimClient`: `Content-Encoding` und `Transfer-Encoding` stehen im zweiten Austausch; beim Aufzeichnen gilt dieselbe Prüfung, beim Abspielen 422. `TestInhaltstypMitLeerzeichenAmEnde`: die fünf Fälle von vorher stehen unverändert im Teil *Inhaltstyp*, dazu die zwei Fälle mit beiden `Content-Type`-Zeilen (Zeile 5).

*Probe am gebauten Binary* (Stufe `build` über `make build`, vorher `2b7b621a`, nachher mit der Änderung; roher TCP-Upstream im selben Container ohne Netz, `record`, Import, Workspace, `replay` mit `REPLAY_REDACTED_BODIES=true`; `DATA_DIR` roh und entpackt durchsucht):

| Antwort des Upstreams | vorher | nachher |
|---|---|---|
| `$value`, `Content-Encoding : deflate`, `?m=!!` gepackt | gespeichert, Abspielen 200 | nicht gespeichert, 422 |
| `$value`, `Transfer-Encoding : chunked`, Canary hinter zerteiltem `access_token` | gespeichert, 200 | nicht gespeichert, 422 |
| `$value`, `Content-Encoding : br`, Text mit Canary | gespeichert, 200 | nicht gespeichert, 422 |
| JSON, `Content-Encoding : identity`, Canary | gespeichert, 200 | nicht gespeichert, 422 |
| `$value`, `Content-Encoding : gzip` | nicht gespeichert, 422 | nicht gespeichert, 422 |
| Kontrollen: `Content-Encoding: deflate`; JSON ohne die Kopfzeile | `?m=[REDACTED]`; gespeichert, 200 | ebenso |

Der Client erhielt in beiden Ständen beim Aufzeichnen die Bytes des Upstreams ohne die Kopfzeile mit Leerzeichen. Nachher stehen 5 Meldungen mit Grund `encoding` auf der Fehlerausgabe (vorher 0), keine trägt einen Canary.

**Negative** (`AGENTS.md` §3.15):

- Zeile 21, Abspielen von `Content-Encoding` und `Transfer-Encoding` mit Leerzeichen: seit V-1 spielt kein Austausch mit diesen Namen ab, eine Wiedergabe, die allein diese zwei Namen kürzte, führt kein Fall (2 von 7 Kopfzeilen mit Leerzeichen des Tests, allein in der Richtung Abspielen). Grund: der Austausch ist `failed`; Folge: keine, solange die 422 hält, und diese prüft derselbe Test.
- Die Mutation „`werteVon` kürzt den Namen" ist für `Content-Encoding` seit V-1 gleichwertig (die Regel entscheidet vorher); rot bleibt sie über `Content-Type`.

- Prüfgrenze der Zeile 20: Zwischenstücke über vier Bausteine und andere Zeichen als die sieben führt kein Generator (die Menge ist unbeschränkt); Folge: eine Abweichung, die erst eine längere Folge zeigt, bleibt ungesehen.
- Zeile 21 führt HTTP/1.1; HTTP/2 (Listener mit TLS), `HEAD` und die Modi `mock` und `hybrid` führt kein Fall; Folge: ein Weg, auf dem die Laufzeit den Namen nicht wegließe, bliebe ungesehen.
- Zeilen 22 bis 24: Leerzeichen und Tabulatoren am Ende führen die Tests bis zwei Zeichen und gemischt, die Menge ist unbeschränkt; ebenso die Menge der Werte und der fremden Namen. Folge: eine Abweichung, die erst eine längere Form zeigt, bleibt ungesehen; die Regel liest keine Werte.
- Zeile 22, Anfrage: am Prozess entsteht die Form nicht (`net/http` weist sie mit 400 ab, Probe des Architect mit dem Go-Image des `Dockerfile`); ihn führen allein die Tests des Record-Dienstes. Replay, Mock und Hybrid speichern keine Antwort des Upstreams (`SPEC-115` Nr. 2), dort führt kein Fall.
- Zeile 25 führt HTTP/1.1 ohne TLS; Folge: ein Weg, auf dem die Laufzeit den Namen anders lieferte, bliebe ungesehen.
- Gepackte Bytes oder Chunk-Rahmen ohne Kopfzeile, die es sagt, werden so gespeichert, wenn sie die Prüfung ihres Typs bestehen (`SPEC-118` *Ungeprüft*); Grund: keine Kopfzeile meldet es; Folge: ein gelisteter Wert darin bleibt unerkannt. Maß: die Klasse ist unbeschränkt.

- Die Bedingung „der Rest ist nicht leer" in `trifftFragment` ist gleichwertig entfernbar (Mutation gesehen grün): kein Eintrag von `REDACT_QUERY_PARAMS` ist leer. Folge: keine.
- Folgen über der Prüfgrenze des Generators und Einträge außerhalb seiner zwei Mengen führt kein Generator (die Menge ist unbeschränkt); Folge: eine Abweichung, die erst eine längere Folge zeigt, bleibt ungesehen. Länge und Escapes führen die Zeilen 10 und 12.
- Ein Tabulator am Ende eines Kopfzeilennamens entsteht im Betrieb nicht (`net/http` weist die Antwort ab, `SPEC-120` Nr. 5); ihn führen allein die Tests des Modells und des Record-Dienstes.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): [slice-redaction-body-links](../done/slice-redaction-body-links.md) liegt in `done/` **und ist nach `main` gemergt** (gemeinsamer Leser der URL-Regel, Handbuch-Kapitel), und kein anderer Slice der Gate-Kette oder des Handbuchs liegt in `in-progress/` ([Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln) Nr. 7). [slice-redaction-raute](../done/slice-redaction-raute.md) ist davon ausgenommen: er überschneidet sich allein textuell in Handbuch und Spezifikation. Vor dem ersten Code-Commit liest der Planner die Leser aus §3 am neuen Stand, der Architect prüft Tabelle und Raster, und der Block der Größenmarke entsteht.

**Beim Start geprüft** (Planner, 2026-11-30, `main` `38f297d0`): [slice-redaction-body-links](../done/slice-redaction-body-links.md) liegt in `done/` und ist gemergt; in `in-progress/` liegt allein [slice-redaction-raute](../done/slice-redaction-raute.md), dessen Zweig keine Datei des Blocks ändert (§3).

**Größe:** Block und Marke stehen in §3 (`AGENTS.md` §3.14, `SPEC-128` Nr. 1); keine Schnittfrage. Der Schnitt vor dem Code ist gezogen ([slice-redaction-raute](../done/slice-redaction-raute.md)). Rechnet der Architect andere Zeilen, Fakes oder anderen Produktcode, setzt der Planner `schaetzung` und `marke` vor dem ersten Code-Commit neu (Eintrag `ersetzt` mit Grund).

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): Eine der zwei Formen verlangt eine Änderung an einem Port, einem Dienst oder am Format des Match-Keys, die der Vertrag nicht nennt.
- `in-progress` → `open` (blockiert — Carveout?): Das Fragment-Routing lässt sich mit dem Leser nach [slice-redaction-body-links](../done/slice-redaction-body-links.md) nicht wiederholbar umsetzen (`SPEC-115` Nr. 8 e), oder `net/http` liefert den Kopfzeilennamen nicht so, wie der Vertrag annimmt; die Frage geht an den Architect.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Die DoD ist vollständig, `make gates` ist grün, Review und Verifikation liegen vor, der Zweig ist gemergt und die Closure-Notiz trägt den Lerneintrag. Der Verifier misst die zwei Formen am gebauten Binary, ausgehend von `2026-11-30-slice-redaction-header-query-verifikation` (V-4) und `2026-11-30-slice-redaction-header-query-review` (F-1, F-7), und nennt je Form das Ergebnis; was klar bleibt und weder bestätigte Grenze noch offene Frage ist, geht als Befund an den Planner. Danach, außerhalb der DoD: der Lasttest `abnahme` (`LH-QA-01`, Bedingung von M7, nach dem letzten Härtungs-Slice) und im Integrationsschritt `make gegenproben` mit neuem Stempel.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

**Offene Entscheidungen** (`AGENTS.md` §3.13):

1. **Zellen der Matrix** (`SPEC-041` Nr. 11). — **Ausgang:** entschieden (Planner, 2026-11-30): keine neuen Zellen. Grund: Der Slice führt keinen Body-Typ, kein Pfad-Ziel und keinen Header mit Adresse ein (Nr. 11 f); Kopfzeilenname und Fragment-Form gehen auf den Wegen in die Ablage, die M8, M9 und M11 bis M13 führen, und die Regel fangen die Tests der Zeilen 1 bis 13. Den Weg, den die Matrix nicht führt, die Kopfzeile mit Leerzeichen aus Rohbytes des Upstreams, fängt Zeile 6. Hält der Architect eine Zelle für nötig, schreibt er `SPEC-041` vor dem ersten Code-Commit.
2. **Tabelle, Raster, Zusatztabelle und der Architect-Teil des Blocks** waren Entwurf des Planners; zu prüfen waren auch `fakes`, `produktcode` und ob die Orakel ohne Code des Lesers auskommen. — **Ausgang:** entschieden (Architect, 2026-11-30, vor dem ersten Code-Commit): Der Vertrag (`SPEC-115` Nr. 2 und 8 a) trägt, keine Randform fehlt, keine Folge-ADR, keine Spec-Änderung. `fakes` 1, `produktcode` 60 und die Pfade stehen; Zeilenzahl und Klassen unverändert, `schaetzung` und `marke` bleiben. Beide Orakel kommen ohne Code des Lesers aus (§3 *Orakel der Fragment-Regel*). Geschärft: Fänger der Zeilen 8, 10 und 13 (drei Mutationen wären sonst grün oder nicht fahrbar), drei Zeilen der Zusatztabelle. Keine neue Zelle von `make test-security` (Nr. 1 bestätigt). Die Redaction der Query der Anfrage (`RedigiereQuery`) bleibt unberührt: die Fragment-Regel gilt dort nicht.
3. **Reste des Fragment-Routings** (`#//name=`, `#!!name=`, `#/!name=`, `#/pfad/name=`, `#%2Fname=`): die Antwort des Users zu Nr. 26 nennt allein `#/name=` und `#!name=`. — **Ausgang:** entschieden (User, 2026-11-30): bestätigte Klartext-Grenze (`LH-FA-14.a`, Lastenheft 0.17.0; [offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 35); Handbuch-Satz in §1 *Sendungen*.
4. **Stand im Plan des Vorgängers:** [slice-redaction-body-links](../done/slice-redaction-body-links.md) nennt diesen Slice in seinem Zweig (Stand `a7b1e7c5`) als Nehmer der Restfälle (a) bis (c); (c) liegt in [slice-redaction-raute](../done/slice-redaction-raute.md). Auch sein §5 („B der letzte Härtungs-Slice“) gilt nicht mehr. — **Ausgang:** erledigt (Planner, Closure jenes Slice, dort §6 Nr. 14): die drei Stellen sind berichtigt.
5. **Wortlaut in `SPEC-115` Nr. 2** (Implementer, 2026-11-30): Der Satz „ein anderer Name … wird nur nach seiner ASCII-Schreibweise mit `Namen` verglichen“ steht unverändert neben *Name mit Leerzeichen am Ende*, der ein solches Ende beim Vergleich auslässt; der Code folgt dem zweiten. — **Ausgang:** erledigt (Implementer in der Fix-Runde nach dem Review, F-2, auf Anweisung des Orchestrators): beide Sätze in `SPEC-115` Nr. 2 nennen den Vergleich ohne Leerzeichen und Tabulatoren am Ende; kein Verhalten geändert.
6. **Klartext-Formen im Fragment über die bestätigten hinaus** (Review F-1): „Zählen diese Fragment-Formen zur bekannten Grenze (Lastenheft-Wortlaut ergänzen) oder wird gehärtet?“ Betroffen ist ein genannter Name, der nicht unmittelbar hinter `#`, `#!`, `#/`, `#!/`, `?`, `&` oder `;` steht, etwa `#!/seite/name=`, `#seite/name=`, `#!//name=`, `#!/!name=`. Empfehlung des Orchestrators: bekannte Grenze; die allgemeine Genehmigung „deine Empfehlungen sind genehmigt“ gilt hier nicht als Antwort. — **Ausgang:** offen; **Adresse:** der User, zusammen mit Nr. 36 der [offenen Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) zu stellen (dort Nr. 40). Das Lastenheft bleibt bis zur Antwort unverändert.
7. **Gepackter `$value` nach `Content-Encoding` mit Leerzeichen** (Implementer, Fix-Runde, an der Probe): Sind die mit `deflate` gepackten Bytes gültiges UTF-8 (beobachtet bei sehr kurzen Werten, Stufe 9), speichert der Dienst sie gepackt und spielt sie ohne `Content-Encoding` ab; die Randform ist im Vertrag nicht entschieden, `SPEC-115` Nr. 2 und das Handbuch beschreiben das Verhalten. — Die [Verifikation](../../../reviews/2026-11-30-slice-redaction-restformen-verifikation.md) (V-1) belegt es am Binary als gespeicherten gelisteten Wert, auch ohne Abweisung von `br`. — **Ausgang:** entschieden (2026-11-30): fail-closed schließen, noch in diesem Slice (Entscheidung des Orchestrators nach dem generell genehmigten Vorgehen; Vertrag vom Architect). Der Body wird verworfen bei `Content-Encoding` **und** `Transfer-Encoding` unter einem Namen mit Leerzeichen am Ende, bei jedem Wert (`SPEC-115` Nr. 2). `Transfer-Encoding : chunked` öffnet denselben Weg ohne eigenen Namen in der Liste: `net/http` liest den Namen nicht, der Chunk-Rahmen bleibt im Body und kann `access_token` zerteilen (Probe des Architect an der Laufzeit; am Binary führt es Zeile 25). `Content-Type` und `Content-Length` öffnen ihn nicht (`SPEC-115` Nr. 2, *Entscheidung*). Keine ADR, Lastenheft unverändert, kein Folge-Slice; **Adresse der Umsetzung:** Implementer dieses Slice (§2, zweiter Liefer-Punkt; §3, Zeilen 5 und 21 bis 25). Umgesetzt in `28e22dc3` (§3, *Auflage V-1, Umsetzung*).

8. **Gepackte Bytes oder Chunk-Rahmen ohne Kopfzeile** (Implementer, Auflage V-1, 2026-11-30): `SPEC-118` *Ungeprüft* nennt die Klasse, in der ein gelisteter Wert unerkannt bleibt; die Liste der Klartext-Stellen im Handbuch nennt sie nicht, und die DoD verlangt den Satz nicht. Soll das Handbuch sie nennen, und gilt sie als Grenze (`LH-QA-04`)? — **Ausgang:** offen (Planner, Closure, 2026-11-30: das ist eine Frage nach dem Umfang der Anforderung, keine Setzung des Planners); **Adresse:** der User, gebündelt mit Nr. 36 und Nr. 40 der [offenen Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) zu stellen (dort Nr. 41). Empfehlung des Orchestrators: bekannte Grenze; die allgemeine Genehmigung „deine Empfehlungen sind genehmigt“ gilt hier nicht als Antwort. Handbuch und Lastenheft bleiben bis zur Antwort unverändert.

9. **Text in einem anderen Zeichensatz ohne `charset`** (Planner, Closure, 2026-11-30, beim Abgleich der Spezifikation gegen Out-of-Scope von `LH-FA-14`): `SPEC-118` *Ungeprüft* führt einen Text, der gültiges UTF-8 ist und in Wahrheit ein anderer Zeichensatz, mit unverändertem Inhalt; das [Lastenheft](../../../../spec/lastenheft.md) nennt die Stelle nicht, und am Binary ist sie nicht gemessen. Der Slice ändert daran nichts. — **Ausgang:** offen; **Adresse:** Architect ([offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 42).

**Risiken** (Ausgang bei der Closure):

- Ein vorhandener Test hält das alte Verhalten fest und wird beim Anpassen gelockert (`BEO-REPO/anpassung-eines-bestehenden-tests-lockert-seinen-faenger`; eine Stelle in §3, durch die Auflage V-1 dazu die Tests der Zeilen 5 und 21). — **Ausgang:** weiter offen. Für `TestRedigiereHeaderURLHeader` sah das Review keine Lockerung. Die durch V-1 angepassten Tests (`TestKopfnameMitLeerzeichenBeimClient`, `TestInhaltstypMitLeerzeichenAmEnde`) hat weder Review noch Verifikation gesehen, und für zwei Kopfzeilen fängt kein Fall mehr eine Wiedergabe, die sie kürzte (§3, *Negative*). Register: `BEO-REPO/anpassung-eines-bestehenden-tests-lockert-seinen-faenger`.
- Der zusätzliche Vergleich im Fragment bricht die Wiederholbarkeit zusammen mit der Ausnahme oder dem Namen hinter `;` aus [slice-redaction-body-links](../done/slice-redaction-body-links.md) (dort §6 Nr. 4). — **Ausgang:** entfallen: der Generator der Zeilen 8 und 11 führt `;` und `@` und wendet jedes Ergebnis zweimal an (§3), dazu das Golden `#/$filter=x;t=v` der Zusatztabelle; Review (Mutationen A bis K, keine grün) und Verifikation (V1 bis V3) fanden keine Abweichung. Prüfgrenze: §3, *Negative*.
- Die Menge der Fragment-Schreibweisen ist unbeschränkt; die Härtung deckt die entschiedenen Formen, nicht die Klasse (`BEO-REPO/fix-deckt-die-genannte-mutation-nicht-die-klasse`, `BEO-REPO/unbeschraenkte-menge-ohne-benannte-pruefgrenze`). — **Ausgang:** weiter offen: Formen außerhalb der entschiedenen stehen am Binary im Klartext (Review F-1, Verifikation *Review-Findings*); die Klasse ist in Handbuch und `SPEC-115` *Ungeprüft* beschrieben, die Frage steht in den [offenen Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 40. Register: `BEO-REPO/klartext-form-ausserhalb-des-regelwortlauts-erst-an-der-probe`.
- Ein Satz zum alten Verhalten bleibt in Spezifikation oder Handbuch stehen (`BEO-REPO/berichtigung-erreicht-nicht-jede-stelle`). — **Ausgang:** eingetreten: ein Satz in `SPEC-115` Nr. 2 stand unverändert neben der neuen Regel (§6 Nr. 5, Review F-2), berichtigt in der Fix-Runde (`1f58b050`), von der Verifikation als geschlossen belegt. Kein Carveout (kein Gate rot), kein Folge-Slice. Die mit V-1 geschriebenen Sätze hat keine Prüfrunde gelesen (nächstes Risiko). Register: dieselbe Kennung.
- Der Merge mit [slice-redaction-raute](../done/slice-redaction-raute.md) löst einen Textkonflikt in Handbuch oder Spezifikation falsch auf, oder zwei Hilfen im Paket `tests/integration` heißen gleich; wer zuletzt merged, prüft beide Sätze und fährt `make gates`. — **Ausgang:** entfallen: der Zweig hat `main` mit jenem Slice aufgenommen (`65a5ae8a`, `a8a1a474`, `8b061c3f`), das Review las die Konfliktauflösungen ohne Befund, und `make gates` ist auf `28e22dc3` grün.
- Die Auflage V-1 ist nach Review und Verifikation geliefert, und keine zweite Prüfrunde sieht sie (aufgenommen bei der Closure; Entscheidung des Orchestrators: kein zweiter Durchgang). — **Ausgang:** weiter offen: Produktcode, Tests und die Sätze in Handbuch und Spezifikation aus `2b7b621a` und `28e22dc3` sind allein durch den Implementer belegt. Register: `BEO-REPO/auflage-nach-der-pruefung-ohne-zweite-pruefrunde`.

**Randformen** (`AGENTS.md` §3.16):

| Operation | fehlender Wert | leerer Wert | unbekannter oder fremder Wert | Abbruch | Wiederholung |
|---|---|---|---|---|---|
| Kopfzeilenname vergleichen | ohne Leerzeichen am Ende wie bisher (`SPEC-115` Nr. 2) | ein Name nur aus Leerzeichen gleicht keinem Eintrag (Nr. 2) | führendes oder inneres Leerzeichen, Kopfzeile ohne Doppelpunkt: unverändert (Nr. 2) | gilt nicht: reine Funktion (Nr. 2) | zweite Anwendung gleich (Nr. 2) |
| Name im Fragment vergleichen | ohne `=` unverändert (Nr. 8 a) | leerer Rest trifft nie, leerer Wert wird Marker (Nr. 8 a) | `#//`, `%21`, `%2F`, hinter `?`, `&`, `;`: unverändert (Nr. 8 a) | Header: gilt nicht; Body: `SPEC-118` Nr. 7 und 9 (Nr. 8 a) | zweite Anwendung gleich (Nr. 8 e) |
| Body unter Kopfzeile mit Leerzeichen am Ende aufnehmen (V-1) | Name mit leerer Liste: verworfen; Name ohne Leerzeichen: wie bisher (`SPEC-115` Nr. 2) | leerer Wert und leerer Body: verworfen, `encoding` (Nr. 2) | jeder Wert: verworfen; anderer Name oder anderer Leerraum: Regel greift nicht (Nr. 2) | `encoding` geht jeder Ursache vor, auch dem Abbruch (`SPEC-119` Nr. 9); Weiterleitung unverändert (Nr. 2) | mehrere Zeilen und Schreibweisen: eine genügt (Nr. 2) |

**Zusatztabelle** (Paare und Modi):

| Fall | Entscheidung | Fänger |
|---|---|---|
| Name mit Leerzeichen in `REDACT_HEADERS` und zugleich Header mit Adresse | allein der Marker (`SPEC-115` Nr. 2) | Zeile 2 |
| `record` | beide Schwärzungen beim Speichern | Zeilen 6, 13 |
| `replay` | gleicher Key | Zeile 13 |
| Name hinter `#` und Name hinter `;` darin (`#/x;t=v`, `#!/t;x=v`) | allein der `;`-Name kürzt nichts; `!` und `/` hinter `;` zählen nicht (`SPEC-115` Nr. 4, 8 a) | Zeile 8 (`;` im Alphabet) |
| `#/$filter=x;t=v` | `#` setzt keine Ausnahme, auch nicht gekürzt: `;t` wird ersetzt (Nr. 4 (i)) | Golden in `TestURLRegelFragmentRouting`; Mutation: der gekürzte Name setzt die Ausnahme |
| Header-Name mit Leerzeichen am Ende und Match-Key | kein Nicht-Token-Name geht in den Key ein, in beiden Modi unverändert (Nr. 2) | gilt nicht: der Slice ändert allein den Vergleich der Redaction, nicht die Vary-Folge; eine Anfrage mit solchem Namen weist `net/http` ab |
| `Content-Encoding : …` neben `Content-Encoding: gzip` | verworfen, `encoding` (`SPEC-115` Nr. 2) | Zeile 22 |
| `Content-Encoding : …` oder `Transfer-Encoding : …` zugleich mit `Content-Type : …` ohne korrekten Typ | `encoding`, nicht `typ`: in `Tee` entschieden (`SPEC-119` Nr. 6, 9) | Zeile 22 |
| beide Rahmungs-Namen zugleich | einmal verworfen, `encoding` (Nr. 2) | Zeile 22 (Fall mit beiden) |
| `record`, Anfrage und Antwort | je Richtung für sich; der Match-Key folgt dem nicht gespeicherten Request-Body (`SPEC-121` Nr. 6) | Zeilen 22, 23 |
| `replay`, `mock`, `hybrid` | gilt nicht: keine Antwort des Upstreams wird gespeichert, eine solche Anfrage weist `net/http` ab (`SPEC-115` Nr. 2) | Zeile 25 für das Abspielen (422); sonst kein Fall |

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

**Closure** (Planner, 2026-11-30, Zweig `slice-redaction-restformen`, Stand `28e22dc3`; `main` `d7924580` ist enthalten). Geliefert, nur für neue Aufzeichnungen:

- ein Kopfzeilenname mit Leerzeichen oder Tabulatoren am Ende zählt für `REDACT_HEADERS` samt Default und für die acht Header mit Adresse wie ohne sie (`SPEC-115` Nr. 2; [offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 25);
- `#/name=`, `#!name=` und `#!/name=` zählen wie `#name=`, in Headern mit Adresse, in Strings eines Bodys und im Text von `$value` (`SPEC-115` Nr. 8 a; Nr. 26);
- Auflage V-1: der Body einer Richtung mit `Content-Encoding` oder `Transfer-Encoding` unter einem so geschriebenen Namen wird nicht gespeichert (`SPEC-115` Nr. 2);
- Handbuch samt Folgen im Betrieb und den Resten des Fragment-Routings (Nr. 35).

Hingenommen und benannt: die Negative in §3.

**Prüfrunden und ihre Reichweite:**

- Review `2026-11-30-slice-redaction-restformen-review` (Stand `31c73701`): 0 HIGH, 1 MEDIUM, 1 LOW, 2 INFO. F-1 (MEDIUM): Handbuch und `SPEC-115` *Ungeprüft* beschreiben die Klasse, die Frage steht in Nr. 40. F-2 bis F-4: berichtigt oder mit Fänger versehen (`1f58b050`).
- Verifikation `2026-11-30-slice-redaction-restformen-verifikation` (Stand `1592a129`): bestätigt, F-1 bis F-4 geschlossen, V-1 (MEDIUM, Bedingung vor `Accepted`), V-2 (INFO, im Beleg-Stand befolgt).
- **Die Auflage V-1 haben Review und Verifikation nicht gesehen.** Vertrag `2b7b621a` (Architect), Code, Tests und Sätze `28e22dc3` (Implementer) entstanden danach; ein zweiter Durchgang findet nicht statt (Entscheidung des Orchestrators). Der Beleg ist allein der des Implementers: 46 Mutationen, 46 rot; Probe am gebauten Binary vorher und nachher (§3); `make gates` grün. Die Release-Bedingung aus V-1 ist danach vom Verifier nicht nachgemessen.

**Beleg-Stand** (`LH-QA-04`, `LH-FA-14`; geführt in [beleg-erstabnahme](../beleg-erstabnahme.md)):

- **Belegt:** Nr. 25 und 26 durch Tests und die Probe des Verifiers am gebauten Binary (`record`, Import, `replay`; nicht TLS, HTTP/2, `mock`, `hybrid`); V-1 allein durch den Implementer.
- **Offen:** drei Fragen an den User, Nr. 36 (`%20` und `+` im Namen in Headern), Nr. 40 (weitere Fragment-Formen), Nr. 41 (gepackte Bytes oder Chunk-Rahmen ohne Kopfzeile), und die Prüfung zu Nr. 42 beim Architect (anderer Zeichensatz ohne `charset`). An diesen Stellen steht ein gelisteter Wert im Datenverzeichnis (Nr. 36 und 40 am Binary gemessen, Nr. 41 und 42 nicht), und das Lastenheft nennt sie nicht unter Out-of-Scope.
- `LH-QA-04` und `LH-FA-14` sind damit **nicht als erfüllt belegt**; eine entschiedene, nicht gelieferte Härtung gibt es nicht mehr. Vorhandene Datenverzeichnisse behalten den Klartext.

**Vor `Accepted` außerdem offen** (M7, [Roadmap](../in-progress/roadmap.md)):

- Bedingungen der Roadmap: die Antworten zu Nr. 36, 40 und 41 (bei *Grenze* ein Nachtrag in Lastenheft und `LH-FA-14.a` durch den Architect, bei *härten* ein weiterer Slice), der Lasttest `abnahme` nach dem Merge (nach einer etwaigen weiteren Härtung) und `Accepted` selbst. Dazu liegt dieser Slice erst nach seinem Merge auf `main`.
- Keine Bedingung der Roadmap, vor der Entscheidung zu wissen: kein CI-Lauf auf dem Code nach der Härtung (braucht einen Push auf Anweisung); `make gates` auf `main` und `make gegenproben` samt Stempel nach dem Merge; V-1 ohne unabhängige Prüfung; die Bewertung von `LH-RB-04`, die der Beleg-Stand unter Vorbehalt führt; Nr. 42.

**Gates:** `make gates` grün durch den Implementer am Stand `28e22dc3`, der Stempel `.harness/state/gates-passed.head` nennt diesen Commit; welche Stufen dabei aus dem Schicht-Cache kamen, liegt dem Planner nicht vor. Die frischen Läufe von `test` und `race` der Verifikation liegen vor der Auflage (`1592a129`). Für die Closure sind `make docs-check`, `make zeichen-check` und `make groessenmarke` gefahren. Nicht gefahren: `make gates` auf den Commits der Closure, `make gegenproben`; ein CI-Lauf liegt nicht vor.

**Größe:** §3, *Messung bei der Closure*.

**Abweichung zu §5:** *der Zweig ist gemergt* ist beim Wechsel nach `done/` nicht erfüllt; der Merge gehört dem Integrationsschritt. Die Verifikation deckt die zwei Formen, nicht die Auflage V-1.

**Lerneintrag** (`modul-05-planning-harness.md` §Closure- und Lerneintrag-Regeln; keine Regel ist verkörpert, darum kein Anker):

- Neuer Sensor (`LH-QA-04`): ein roher TCP-Upstream in `tests/integration/kopfname_test.go` (`TestKopfnameMitLeerzeichenAmEnde`, `TestRahmungMitLeerzeichenAmEnde`) liefert Kopfzeilen, die der Go-Server nicht schreibt, und durchsucht das Datenverzeichnis.
- Benannte Spec-Lücke (`LH-QA-04`, `LH-FA-14`): Out-of-Scope von `LH-FA-14` zählt Stellen einzeln auf, die Redaction lässt Klassen offen (`SPEC-115` und `SPEC-118`, *Ungeprüft*); Nr. 36, 40, 41 und 42 sind die Differenz.
- Gezählt, nicht verkörpert: Der Vertrag nahm zwei Kopfzeilen ausdrücklich von der neuen Regel aus, ohne die Folge gegen `LH-QA-04` zu halten; erst die Probe der Verifikation zeigte den gespeicherten Wert (V-1).

**Register:** je eine Datei `evidence/slice-redaction-restformen.md` in `BEO-REPO/klartext-form-ausserhalb-des-regelwortlauts-erst-an-der-probe` (F-1, V-1), `antwort-des-owners-auf-weniger-faelle-als-der-vertrag-traegt` (F-1), `ein-negativ-benennt-die-ungefangene-klasse-zu-eng` (F-1), `berichtigung-erreicht-nicht-jede-stelle` (F-2), `folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (F-4), `randform-erst-im-review-entschieden` (§6 Nr. 7), `anpassung-eines-bestehenden-tests-lockert-seinen-faenger` (Risiko 1) und im neuen `auflage-nach-der-pruefung-ohne-zweite-pruefrunde` (Risiko 6). Die Schwelle 3x erreichen mit diesem Slice neu `klartext-form-ausserhalb-des-regelwortlauts-erst-an-der-probe` und `antwort-des-owners-auf-weniger-faelle-als-der-vertrag-traegt`; ihr Ausgang gehört dem Lese-Schritt der nächsten Welle-Closure.

**Paarungen:** Anker: kein Feld `liegt in`, nichts zu paaren. Folge-Slice: keiner genannt; ein Slice zu Nr. 36, 40 oder 41 entsteht erst mit einer Antwort *härten*. Register: jede genannte Kennung besteht als Verzeichnis mit `evidence/`.

**Offen für den Integrationsschritt:** Merge nach `main` ([slice-handbuch-mock](../done/slice-handbuch-mock.md) nimmt `main` danach auf: Handbuch, Spezifikation, Verweise auf diesen Plan), `make gates` im Hauptbaum mit frisch ausgeführten Stufen `test` und `race`, `make gegenproben` samt Stempel (`src` und `tests` sind Eingabe), CI-Lauf nach einem Push auf Anweisung des Users. Die Fragen Nr. 36, 40 und 41 an den User, vor dem Lasttest `abnahme`, weil eine Antwort *härten* den Produktcode noch ändert.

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

**Vorgelagert — offene Beobachtungen sichten** (Zähler = Dateien unter `evidence/`, Stand beim Start am 2026-11-30):

- `BEO-REPO/klartext-form-ausserhalb-des-regelwortlauts-erst-an-der-probe` (2×, offen): die Formen fand erst die Probe am gebauten Binary; hier die Messung aus §5.
- `BEO-REPO/antwort-des-owners-auf-weniger-faelle-als-der-vertrag-traegt` (2×, offen): die Reste des Fragment-Routings (§6, offene Entscheidung 3).
- `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (5×, offen): Schwelle erreicht, Ausgang beim Lese-Schritt der nächsten Welle-Closure; die Folgen aus §1 gehören ins Handbuch.
- Verkörpert und hier einschlägig: `BEO-REPO/vertrag-sagt-mehr-zu-als-ein-gate-prueft` (98), `BEO-REPO/fix-deckt-die-genannte-mutation-nicht-die-klasse` (86), `BEO-REPO/berichtigung-erreicht-nicht-jede-stelle` (65), `BEO-REPO/randform-erst-im-review-entschieden` (49), `BEO-REPO/unbeschraenkte-menge-ohne-benannte-pruefgrenze` (43), `BEO-REPO/menge-ohne-ihre-positionen` (31), `BEO-REPO/ausgabeformat-wechsel-zieht-tests-ausserhalb-des-blocks-mit` (5; die Leser stehen in §3), `BEO-REPO/anpassung-eines-bestehenden-tests-lockert-seinen-faenger` (5), `BEO-REPO/werkzeug-eingabe-setzt-escape-in-zeichen-um` (5; Zeilen 4 und 12 bauen Werte aus Bytewerten), `BEO-REPO/menge-im-plan-weicht-vom-orakel-des-tests-ab` (14; das bestehende Orakel, §3), `BEO-REPO/bedingter-blockpfad-zaehlt-fremde-zeilen` (7; der Block nennt Dateien).
- Zum Parallelbetrieb: `BEO-REPO/image-tag-race-von-allen-worktrees-geteilt` (2×, offen): zwei Linien laufen zugleich, schwere Läufe unter der Sperre ([Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln) Nr. 1). `BEO-REPO/roadmap-links-brechen-im-zweig-nach-dem-start-move` (2×, offen) und `BEO-REPO/verweis-aus-dem-slice-zweig-ueberlebt-den-slice-mv-von-main` (1×, offen): der Start-Move liegt auf `main` vor dem Zweig; Zustandswechsel eines anderen Slice während der Laufzeit prüft `make docs-check` nach dem Merge von `main`.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
