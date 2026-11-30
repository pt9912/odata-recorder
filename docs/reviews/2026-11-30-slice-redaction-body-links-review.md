# Review-Report: slice-redaction-body-links (URLs in Bodies und Name hinter `;`) — 2026-11-30

**Review-Art:** Code gegen Plan, Spezifikation, Entscheidungen und Hard Rules. Kein Review gegen die DoD (Aufgabe des Verifiers). Genau ein Lauf.

**Gegenstand:** `git diff 7f56bd67..7fff6394`.

**Skill:** `.harness/skills/reviewer.md` @ Stand des Zweigs (`7fff6394`) · **Modell:** claude-sonnet-5-5 · **Datum:** 2026-11-30

**Eingangs-Kontext:** Plan `slice-redaction-body-links` (§1, §3, §4, §6 samt offener Entscheidung 7); `LH-QA-04`, `LH-FA-14` (Lastenheft 0.15.0, Out-of-Scope); `LH-FA-14.a`, `SPEC-115` Nr. 4 und 8, `SPEC-118` Nr. 13, `SPEC-119`, `SPEC-135` Nr. 7; `SPEC-041` Nr. 11; `AGENTS.md` §3. Der Diff berührt keine ADR. Die offenen Entscheidungen Nr. 24 bis 32 gehören nicht in den Slice.

**Urteil:** Ein Weg, auf dem der Wert unter einem gelisteten Namen aus einem Link in JSON oder `$value` gegen den Vertrag gespeichert wird, ließ sich nicht finden. Das Weiterblättern, das der Slice zusagt, bricht aber für Links, deren Query die URL-Regel anders ändert als die Redaction von `raw_query`; die Spezifikation, das Handbuch und die Coverage-Zusage sagen dort etwas Falsches.

**Vorgehen.** Wegwerfkopien beider Stände im Scratchpad, eigene Image-Tags, Container ohne Netz und ohne Mount (`--memory=4g`, `--cpus=4`), einer zur Zeit unter `flock`.

- **Eigenes Orakel ohne Code des Lesers:** 300 000 aus der Struktur gebaute Adressen (gelistete Namen hinter `?`, `&`, `#`, `;`, `%XX`-Schreibweisen, Benutzerangabe, Ausnahme `$filter`), jedes Zeichen zufällig roh, kurz maskiert oder als Hex-Folge mit Surrogatpaaren, sieben JSON-Hüllen und `$value`, zufällige Read-Größen. Erwartung aus der Struktur. Ergebnis: kein Wert in der Ausgabe, keine Abweichung, `applied` nur bei Änderung, zweite Anwendung gleich.
- **Rauschen:** 600 000 Folgen aus Bausteinen: Body-Weg gleich der Header-Regel `Link` auf dem dekodierten Text, gültiges JSON, gleich bei jeder Zerlegung, wiederholbar.
- **Grenze 4096:** mit rohen Zeichen, Hex-Folgen und Mehrbyte-Zeichen von 4080 bis 4100: entfernt genau bis 4096 Rohbytes. Eine Autorität von 2 MB mit 800 und mehr Parametern und Werten von 100 000 Bytes bleibt im festen Rahmen (12 KB Ausgabe).
- **Probe am Binary, alt gegen neu** (eigener Upstream, `record`, `close`, `import`, `replay` mit `REPLAY_REDACTED_BODIES=true`, Suche unter `DATA_DIR` und in beiden Strömen): `__next` mit maskierten Schrägstrichen und Benutzerangabe, `__metadata.uri`, `@odata.deltaLink` mit Hex-Folgen, Name hinter `;`, `$value`. Neu steht keiner dieser Werte mehr in einer Datei; die Folgeanfragen treffen. Die Fälle, die nicht treffen oder nicht importieren, stehen in F-1 und F-3.
- **Mutationen** (16 eigene gegen `src/hexagon/model`): 15 rot (Rücksetzen der Ausnahme zwischen Strings; `frage`, `ausnahme` am Begrenzer; `?` im Wert; `start` bei `&`; Ausnahme nur mit `$` als erstem Zeichen; `geaendert` je String; Fehler von `dst` vergessen; `$value` im Profil *einzeln*; Namenszustand am Begrenzer; Ende der Ausnahme; „erstes `?`" in zwei Formen; Marker-Länge; U+007F). Grün allein: die Ausnahme überlebt ein `@` in einem ersetzten Wert (gleichwertig, jedes Ende dieses Werts setzt sie zurück).
- **Durchsatz** (Stichprobe, I-1).
- Nicht gefahren: `make gates`, `make test-security`, `make test-race`, `make test-integration`, `make handbuch-check`, `make gegenproben`; die Mutationen des Implementers sind nicht wiederholt.

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | HIGH | Ändert die URL-Regel die Query eines Links an einer Stelle, die die Redaction von `raw_query` nicht ändert, trifft die Folgeanfrage zum ausgelieferten Link nicht mehr. Am Binary alt 200, neu 404 `ODR-E5001`: (a) `//…@` in der Query, auch als Überschwärzung im vom Dienst wiederholten Filter `$filter=Home%20eq%20'http://a.example'%20or%20Mail%20eq%20'x@y.example'` (ausgeliefert `…'http://y.example'`); (b) `cb=//user@h.example`; (c) `returnUrl=/cb?token=WERT`. Im Import endet die Kette zu (b) statt `proven`/`complete` mit `seite_fehlt`/`partial`. Das widerspricht „trifft denselben Key wie der aufgezeichnete" (`SPEC-118` Nr. 13), „die Enden der Kette bleiben" (`LH-FA-14.a`) und „die Anfrage dazu findet die nächste Antwort" (Handbuch). §6 nennt als Risiko allein `$filter` mit `?name=`; §4 führt den Verlust des Weiterblätterns als Rückführung an den User. Kein Test führt die Form. | `LH-FA-14`; `SPEC-118` Nr. 13; `LH-FA-14.a`; `LH-RB-04` | `spec/spezifikation.md` · „Der Folge-Request zum ausgelieferten Link trifft denselben Key wie der aufgezeichnete"; `docs/user/benutzerhandbuch.md` · „die Anfrage dazu findet die nächste Antwort" | ja — Rundlauf am Binary mit einem solchen Link | Schreiber und Leser mit verschiedener Regel |
| F-2 | HIGH | Ein neuer Kommentar beschreibt im Konjunktiv, was die nicht gewählte Fixture täte („hinter einem rohen `?` begänne das `;` der Zeichenreferenz einen Namen"). Ohne Wirkung auf das Verhalten; die Stufe folgt dem Anker des Skills. | `AGENTS.md` §3.7; Reviewer-Skill (Kommentar ohne Kommentar-Klasse) | `tests/e2e/sicherheit_matrix_test.go` · „hinter einem rohen `?` begänne das `;`" | nein | Kommentar beschreibt die verworfene Alternative |
| F-3 | MEDIUM | Eine Session, die heute importiert, scheitert neu als Ganzes: zwei Entities mit den Schlüsseln `http://shop/p?code=DE` und `…?code=FR` und verschiedenen Werten ergeben am Binary alt 201 (2 Entities, `complete`), neu 422 `ODR-E6101`. `LH-FA-14.a` nennt die Folge; §4 des Plans verlangt für einen solchen Bruch die Frage an den User, und weder §1 („Dem User wurde B so genannt") noch §6 hält sie fest. Das Handbuch sagt allein „gelten als dieselbe" und nennt weder `ODR-E6101` noch, dass der ganze Import scheitert. | Plan §4 (Rückführung); `LH-FA-14.a`; `LH-RB-04` | `docs/user/benutzerhandbuch.md` · „gelten als dieselbe"; Plan · „oder sie bricht den Import von Aufzeichnungen, die heute importierbar sind" | ja — Import am Binary mit zwei solchen Schlüsseln | Folge im Betrieb steht im Vertrag, nicht im Handbuch |
| F-4 | LOW | Zur offenen Entscheidung 7: die Tabelle der bestätigten Grenzen sagt zu, eine URL mit HTML-kodierten Trennzeichen werde „im Klartext gespeichert"; hinter `?` oder `#` wird der Wert ersetzt, bei `&#38;token=` auch ohne vorheriges `?`, weil das `#` selbst zählt. `SPEC-115` *Ungeprüft* und M18 tragen die Einschränkung schon; die Zeile in `LH-FA-14.a` steht offen beim Architect. | `LH-FA-14.a`; `SPEC-115` Nr. 4 | `spec/spezifikation.md` · „eine URL mit selbst `%XX`- oder HTML-kodierten Trennzeichen, auch außerhalb einer anderen URL" | ja — Aufruf der Regel mit der Form | Vertrag sagt Klartext zu, Code ersetzt |
| I-1 | INFO | Der Redaktor ist für JSON langsamer, der Speicher bleibt fest (74 KB je Lauf, 28 bis 32 statt 10 Allokationen). 8-MiB-Bodies, alt zu neu: viele kurze Strings 134–146 zu 59–61 MB/s, lange Strings 203–205 zu 57–58, Links 144–158 zu 50–51. Zwei Runden im Wechsel mit je drei Läufen, Last des Hosts 5,2 bis 6,4, Messender Reviewer. `make lasttest` misst das Aufzeichnen nicht. | Plan §6 (Risiko Durchsatz) | `src/hexagon/model/redaktor_json.go` · „func (s *jsonRedaktor) leereURL()" | ja — Benchmark | Durchsatz ungemessen |
| I-2 | INFO | Zur offenen Entscheidung Nr. 30 des Planungs-Registers: folgt der Client beim Aufzeichnen dem Link aus F-1 (c), steht der Wert über `raw_query` der Folgeanfrage in `odata-recorder.db`, obwohl er im gespeicherten Link ersetzt ist. Der Vorschlag „Grenze" nennt weder diesen Weg noch den Bruch des Weiterblätterns. Kein neuer Weg dieses Diffs. | offene Entscheidungen Nr. 30; `SPEC-115` Nr. 4 | `spec/spezifikation.md` · „Zerlegt wird nur an `&`" | ja — Suche unter `DATA_DIR` | Verschachtelte Adresse in der Anfrage |

## Offene Entscheidung 7 (`&amp;` und M18)

Der Code folgt `SPEC-115` Nr. 4; er ersetzt mehr, nicht weniger, und das Lastenheft erlaubt Klartext, verlangt ihn nicht. Die geänderte Fixture von M18 (kodiertes `?`) lockert keinen Schutz: die Zelle führt die Form, die Klartext bleibt, und das Ersetzen hinter `;` fangen die Tests der Zeilen 17 bis 19. Offen bleibt allein der Wortlaut (F-4).

## Geänderte Bestandserwartungen

`a=1;token=x` und `?x=1;token=a` erwarten jetzt den Marker (neue Zusage). Das Orakel der Textregel ist um Name hinter `;` und Ausnahmen erweitert, die Zahlen der geführten Texte steigen, die Prüflängen bleiben. Die Zahlen der Matrix wechseln von Klartext zu geschwärzt (M11 bis M13). Keine Erwartung ist gelockert.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/hexagon/model` | geprüft, ohne Befund zu gespeicherten Werten: Escapes, Surrogate, Chunk-Grenzen, 4096, Fehlerpfade ohne Wert in `dst`, Wiederholbarkeit, `;` in `raw_query` und URL-Regel, tiefe Verschachtelung über die Hüllen und die Mutationen |
| `src/hexagon/services/record`, `services/replay`, `src/bootstrap` | geprüft, ohne Befund: `Parameter` an Pipeline und Replay, Kopie in `New`, gleicher Aufruf für `record`, `replay` und den Replay-Fallback |
| `src/hexagon/services/baselineimport` | geprüft, kein Produktcode geändert; die Wirkung auf Ketten und Schlüssel steht in F-1 und F-3 |
| `tests/integration`, `tests/e2e` | geprüft, bis auf F-2 ohne Befund |
| `spec/spezifikation.md`, `harness/vertraege`, `harness/README.md` | geprüft, bis auf F-1 und F-4 ohne Befund: Zählungen 513, 41, 37 gleich dem Test; kein Widerspruch zum Lastenheft |
| `docs/user/benutzerhandbuch.md` | geprüft, bis auf F-1 und F-3 ohne Befund |
| `docs/plan/planning/in-progress` | geprüft, bis auf F-1 und F-3 ohne Befund |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 2 |
| MEDIUM | 1 |
| LOW | 1 |
| INFO | 2 |

**Finding-Klassen dieses Laufs:** Schreiber und Leser mit verschiedener Regel · Kommentar beschreibt die verworfene Alternative · Folge im Betrieb steht im Vertrag, nicht im Handbuch · Vertrag sagt Klartext zu, Code ersetzt · Durchsatz ungemessen · Verschachtelte Adresse in der Anfrage

## Verdikt

**Merge-blockierend:** ja. F-1 verlangt eine Entscheidung (härten oder Verlust des Weiterblätterns für diese Formen hinnehmen; §4 nennt den User als Adresse) und berichtigte Sätze in Spezifikation und Handbuch; F-2 ist ein Satz im Kommentar. Keiner der Befunde ist ein neu gespeichertes Geheimnis.

**Übergabe:** Findings an den Implementer; F-1 und F-3 (Rückkante Review zu Plan) an Planner und Architect, die Frage an den User; I-2 an den Träger der offenen Entscheidung Nr. 30. Die Finding-Klassen gehen in die Slice-Closure §7. Dieser Report ist ein Lauf-Beleg und ersetzt keine Verifikation.
