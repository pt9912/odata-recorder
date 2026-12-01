# Slice slice-v2-faenger: Nachzug der Fänger der V2-Leser, die schmaler als ihre Zusage sind (Kreis in `BaseType`, Schlüsselliteral-Paar, Elementzahl, Filter-Leser)

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-odata-v2](../welle-odata-v2.md).

**Bezug:** `LH-FA-17`, `LH-QA-05`, [ADR-0011](../../adr/0011-versionierter-adapter-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-172` Nr. 3 (Kreis in `BaseType`) · `SPEC-173` Nr. 1, 4, 5, 6 · `SPEC-162` Nr. 6 und 7 (Nr. 7: Wortlaut ergänzt, Architect) · `SPEC-164` Nr. 3, 4 b, 4 c (Absätze 1 und 7), 4 d, *Ungeprüft*
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie
(Baseline-Regelwerk `grundlagen-referenz-richtung.md`
§Referenz-Richtung (SDP), `grundlagen-source-precedence.md` §ID-Schema als Klammer).

**Verantwortlich:** pt9912 (Zweig `slice-v2-faenger`).

**Autor:** pt9912 (Planner; angelegt auf den Auftrag des Users zur Welle). **Datum:** 2026-12-01.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Jede Zusage der V2-Leser, deren Fänger laut Verifikation schmaler ist als die Zusage, bekommt einen Fänger in der Suite, der die ganze Klasse als Schleife führt (`AGENTS.md` §3.17), oder bleibt als akzeptiertes Negativ mit benannter Prüfgrenze stehen; die Mutanten, die die Verifier grün gesehen haben, sind danach rot. Der Produktcode ändert sich nicht: er ist laut den Probe-Paketen der Verifier richtig.

**Übernimmt (Sendungen, `AGENTS.md` §3.13; Eintrag des Planners beim Anlegen, 2026-12-01).** Die Geber liegen in `done/` und sind Zeitdokumente; sie nennen den Nachzug *weiter offen* beim Planner und in [welle-odata-v2](../welle-odata-v2.md) §5, die seit diesem Commit hierher zeigt. Gelesen: §1 *Ausdrücklich NICHT* und die DoD dieses Plans sind mit den Sendungen geschrieben, kein Ausschluss trifft eine. Mengen und Mutanten stehen bei den Gebern in §3, Absatz *Akzeptierte Negative nach der Verifikation*.

1. **Geber [slice-v2-payload-lesen](../done/slice-v2-payload-lesen.md), V-1:** zwei Sätze von `SPEC-172` Nr. 3 zum Kreis in `BaseType` ohne Fänger: die Länge des Rings ist ohne Wirkung (auch ab Länge 4), und ein Typ in einer geschlossenen Kette, die den Typ des Sets erreicht, ist abgeleitet.
2. **Geber [slice-v2-query](../done/slice-v2-query.md), V-1 und V-3:** `TestSchluesselLiteralPaar` führt nur Schlüssel mit zwei Teilen und zählt 75 Einzelverstöße als Paare mit; Nachzug als Schleife über die Teilezahl 3 bis 16 mit der Stelle des Paares, die Einzelverstöße getrennt gezählt.
3. **Geber [slice-v2-query](../done/slice-v2-query.md), V-2:** `TestRangElementzahl` führt die Elementzahl nur gegen die Form `option`, nicht gegen die `wert`-Formen (leeres und doppeltes Element, Leerraum, `(`, Name über 128 Zeichen, falsche Richtung), in `$select` (257 Elemente) und `$orderby` (33 Elemente). `(` ist allein in `$select` eine `wert`-Form: in `$orderby` geht es der Zahl der Elemente voran (`SPEC-162` Nr. 7, `SPEC-173` Nr. 4; Zeile F05).
4. **Geber [slice-v2-query-filter](../done/slice-v2-query-filter.md), V-1:** der Aufruf vor `(` nicht über die Wortarten der Lesefolge (`null`, `false`, `INF`, `NaN`, `and`, `or`, `eq`, Namen mit `_` oder Nicht-ASCII am Anfang); 6 Mutanten grün.
5. **Geber [slice-v2-query-filter](../done/slice-v2-query-filter.md), V-2:** die Form von V4 nicht je Position mit Ersatzzeichen (Nachbarzeichen der Klassen, Trenner anderer Art, Anfänge mit `+`, `.`, `-`); 15 von 28 Mutanten grün.
6. **Geber [slice-v2-query-filter](../done/slice-v2-query-filter.md), V-3:** `INF` und `NaN` nicht über die Schreibweisen mit den Vorzeichen `-`, `+` und ohne; 4 Mutanten grün.
7. **Geber [slice-v2-query-filter](../done/slice-v2-query-filter.md), V-4:** die Kompatibilitätsfaltung ist unbeschränkt, die Prüfgrenze ist dort benannt, ein Nachzug ist laut Geber nicht nötig, solange der Code nicht normalisiert; dieser Slice führt den Punkt als akzeptiertes Negativ weiter (Zeile F09) und schreibt keinen Fänger.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Eine Änderung am Produktcode — die Verifikationen fanden keine Abweichung; macht ein neuer Fänger eine sichtbar, hält der Implementer an (§6, Rückgabe an den Planner).
- Rundlauf, Referenzdienst V2, Kapitel zu V2, der Test über beide Seiten und die Kopie der Grammatik gegen V4 — [slice-v2-rundlauf](../in-progress/slice-v2-rundlauf.md) (dort §1, Sendungen).
- Eine Änderung der Spezifikation über den Wortlaut von `SPEC-162` Nr. 7 hinaus — den hat der Architect vor dem ersten Code-Commit in diesem Zweig ergänzt (§6, Rückgabe); der Implementer ändert keine Spezifikation.
- Fänger der Leser von V4 (`urlparser`) und die übrigen benannten Prüfgrenzen der V2-Leser (Minus-Läufe, Namen, Generator der Ausdrücke) — Bestand: sie stehen als akzeptierte Negative mit Prüfgrenze bei den Gebern, keine Verifikation nennt sie als Lücke gegen die Klasse.
- Die Fragen an den User zur Verkörperung ab 3× aus den V2-Slices — Lese-Schritt der Closure von [welle-odata-v2](../welle-odata-v2.md).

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

- [x] Der Kreis in `BaseType` (`LH-FA-17`, Sendung 1): Zeilen F01 und F02 in `v2N1Kreis`, die Mutanten des Gebers rot.
- [x] Die Rangfolgen des URL-Lesers (`LH-QA-05`, Sendungen 2 und 3): Zeilen F03 bis F05, Zählprüfung ohne Einzelverstöße als Paare, die Mutanten des Gebers rot.
- [x] Der Filter-Leser (`LH-QA-05`, Sendungen 4 bis 7): Zeilen F06 bis F08, die Mutanten des Gebers rot (zur einen äquivalenten Mutante: §6); F09 als akzeptiertes Negativ mit Prüfgrenze.
- [x] `make gates` grün: Lauf des Verifiers auf `073188f8`, die Stufen `test` und `race` frisch mit `--no-cache-filter` nachgefahren (`2026-12-01-slice-v2-faenger-verifikation`).
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Doku-Update: kein Verhalten eines öffentlichen Vertrags berührt; allein der Wortlaut von `SPEC-162` Nr. 7 (Architect, vor dem Code), der Rest sind Tests.
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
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
| `src/hexagon/ports/outbound/outboundtest/odata_codec_v2_entity.go` | update | `v2N1Kreis` (F01, F02) |
| `src/hexagon/ports/outbound/outboundtest/odata_codec_v2_vertrag.go` | update | `v2ModellY`: die Ringe und der Typ des Sets im Ring (F01, F02) |
| `src/adapters/driven/odata/urlparserv2/rang_test.go` | update | `TestSchluesselLiteralPaar` (F03) |
| `src/adapters/driven/odata/urlparserv2/query_test.go` | update | `TestRangElementzahl` (F04, F05) |
| `src/adapters/driven/odata/urlparserv2/fl_menge_test.go` | update | `TestFlAufrufWortlaeufe`, `TestFlV4FormPositionen`, `TestFlInfNanSchreibweise` (F06 bis F08) |
| `src/adapters/driven/odata/urlparserv2/fl_konstrukte_test.go` | nicht geändert | `TestFlAufruf`; F06 liegt in `fl_menge_test.go` |
| `spec/spezifikation.md` | update (Architect, vor dem Code; nicht im Block) | Wortlaut von `SPEC-162` Nr. 7 und Zeile der Historie (§6, Rückgabe) |

**Tabelle *Zusage · Fänger*** (`AGENTS.md` §3.15; Vorschlag des Planners aus dem Wortlaut der Geber, vom Architect vor dem ersten Code-Commit bestätigt und in den Mengen berichtigt; der Implementer trägt Mutationen und Raten darunter ein):

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| F01 | Ein Kreis in `BaseType` ohne den Typ des Sets ist `odata_typ`, bei jeder Länge des Rings (`SPEC-172` Nr. 3) | `v2N1Kreis`: Schleife über Ringlängen 1 bis 12, Anhänge 0 bis 4, beide Methoden; Prüfgrenze Länge 12 | Abbruch wirkt nur bis zur Ringlänge 3 | andere |
| F02 | Erreicht die geschlossene Kette den Typ des Sets, ist der Typ abgeleitet (`SPEC-172` Nr. 3) | `v2N1Kreis`: Ringlängen 1 bis 12 mit dem Typ des Sets im Ring, jeder Abstand vom genannten Typ (auch 0) und Anhänge 0 bis 4; die Entity trägt den genannten Typ; Prüfgrenze Länge 12 | Kreis vor der Suche nach dem Typ des Sets geprüft | andere |
| F03 | Ein ungültiges Literal geht dem Kompatibilitätsfehler im Schlüssel vor, in jeder Teilezahl bis 16 (`SPEC-173` Nr. 1, 6) | `TestSchluesselLiteralPaar`: Teilezahl 2 bis 16 mal jedes geordnete Paar von Stellen (1360), übrige Teile gültig; bei zwei Teilen die volle Menge der Formen, Einzelverstöße (ungerade Zahl von `'` im vorderen Teil) getrennt gezählt; Prüfgrenze: ab drei Teilen je Stellenpaar nur ein `literal_typ` gegen ein `literal` und gegen das `zu_lang`, höchstens zwei Verstöße je Schlüssel | Rückkehr nach `literal_typ` ab dem dritten Teil | andere |
| F04 | Mehr als 256 Elemente in `$select` sind `zu_viele` vor der Prüfung der Elemente (`SPEC-162` Nr. 6) | `TestRangElementzahl`: die Formen des Vertrags (leeres Element, doppelter Name, Leerraum davor, dahinter und darin, `(` an drei Stellen, Name mit 129 Zeichen, `**`, `1a`, `a.b`) je Form an jeder der 257 Stellen `zu_viele`, dazu `*` zweimal und derselbe Name zweimal an jeder Stelle mit den Abständen 1, 2 und 128; Gegenprobe mit 256 Elementen: `wert`; Prüfgrenze unten | leeres Element vor der Zählung gemeldet | andere |
| F05 | Mehr als 32 Elemente in `$orderby` sind `zu_viele` vor der Prüfung der Elemente (`SPEC-162` Nr. 7) | `TestRangElementzahl`: die Formen des Vertrags (leeres Element, doppelter Name, Leerraum führend, nachgestellt, zwei vor `asc` und `desc`, hinter `desc`, Name mit 129 Zeichen, falsche Richtung, Wort, das keine Richtung ist, Richtung zweimal, `*`, `1a`, `a.b`) je Form an jeder der 33 Stellen `zu_viele`, dazu derselbe Name zweimal in fünf Richtungspaaren mit den Abständen 1, 2 und 16; Gegenprobe mit 32 Elementen: `wert`. `(` und `/` sind hier keine `wert`-Formen: sie gehen der Zahl voran (die 66 Fälle des Bestands bleiben) | falsch gerichtetes Element vor der Zählung gemeldet | andere |
| F06 | Jeder Wortlauf unmittelbar vor `(` außer `not` ist ein Aufruf (`SPEC-164` Nr. 4 c, 4 d) | `TestFlAufrufWortlaeufe`: am Platz eines Operanden `null`, `true`, `false`, `INF`, `NaN` und jedes Operatorwort außer `not`, dazu `_` und ein Nicht-ASCII-Buchstabe am Anfang; dazu jeder Lauf bis Länge 4 über einem Alphabet von 16 Zeichen (Anfang: `a`, `n`, `o`, `t`, `T`, U+00E4, `_`, `$`, `@`); Gegenprobe: `not(` ist in keiner ASCII-Schreibweise ein Aufruf. `-INF` und die Guid-Form sind Literal-Läufe (Nr. 4 b) und nicht Teil der Menge. Die Menge ist unbeschränkt, Prüfgrenze unten | `null(1)` nicht als Aufruf | andere |
| F07 | Die Form von V4 wird Position für Position erkannt (`SPEC-173` Nr. 5 c, `SPEC-164` Nr. 4 b) | `TestFlV4FormPositionen`: an jeder Stelle der Form jedes Zeichen eines Alphabets von 136 Zeichen (U+0001 bis U+007F ohne die fünf, die einen Lauf beenden, und 14 jenseits von ASCII), an Ziffer, Hex-Ziffer und Trenner dasselbe; Erwartung aus dem Wortlaut, nicht aus dem ersten Zeichen allein (`-` vor einem Buchstaben ist `filter`, `12.30` und `12030` sind Zahlen, `12e30` ist `literal_typ`); Prüfgrenze unten | `g` als Hex-Ziffer | andere |
| F08 | `INF`, `-INF`, `NaN` gelten genau so (`SPEC-173` Nr. 5 a bis d, `SPEC-164` Nr. 4 b, 4 c) | `TestFlInfNanSchreibweise`: die 16 ASCII-Schreibweisen von `inf` und `nan` mal ohne Vorzeichen (`INF`, `NaN`: `literal_typ`, sonst Name), `-` (allein `-INF`: `literal_typ`, sonst `filter`), `+` (immer `literal`) | `-iNf` als `-INF` gelesen | andere |
| F09 | Schlüsselwörter ohne Beachtung der ASCII-Schreibweise, ohne Kompatibilitätsfaltung (`SPEC-164` Nr. 3, *Ungeprüft*: Unicode-Normalisierung): akzeptiertes Negativ | benannt, kein Fänger: die Menge ist unbeschränkt (Vollbreite, Ligaturen, hochgestellt); Folge: ein faltender Leser läse ein Vollbreite-Wort als Operator statt `wert`; Maß: geführt sind 4 Zeichen mit einfachem Klein-, Groß- oder Faltungsbild in ASCII (`TestFlSchreibweiseNichtASCII`), 0 mit Kompatibilitätsfaltung | Vollbreite als ASCII gefaltet bleibt grün | andere |

**Entscheidungs-Bezug** (Architect, 2026-12-01, vor dem Code): [ADR-0011](../../adr/0011-versionierter-adapter-fuer-odata-v2.md) gilt, kein Folge-Entscheid; der Slice ändert weder Schnitt noch Abhängigkeit der Adapter. Neun Zeilen, alle `andere` (die Goroutine in `v2N1Kreis` ist ein Wächter gegen Hängen, keine Zusage über Nebenläufigkeit). Die Folge in `SPEC-162` Nr. 6 und 7 entspricht dem Code beider URL-Leser: in `$orderby` zuerst `(` (V2: auch `/`), dann die Zahl, dann die Elemente; in `$select` zuerst die Zahl, dann die Elemente.

**Akzeptiertes Negativ** (Architect): dieselbe Folge im Leser von V4 (`urlparser`) bekommt in diesem Slice keinen Fänger gegen die `wert`-Formen (nicht per Mutation geprüft). Grund: §1 schließt die Fänger der V4-Leser aus, kein Befund nennt die Stelle. Folge: eine Umstellung dort kann unbemerkt bleiben; der Client sähe `wert` statt `zu_viele`, beides `400` mit `ODR-E6005`.

**Bericht des Implementers** (`AGENTS.md` §3.10, §3.15, §3.17; Stand Handoff). Alle neuen Fänger sind am unveränderten Produktcode grün; keine Abweichung des Codes vom Vertrag. Der Produktcode ist unverändert.

Mengen, wie der Test sie zählt:

| Zeile | Fänger | Generator und Orakel | Gezählt |
|---|---|---|---|
| F01 | `v2N1Kreis` | `v2ModellY`: Ringlänge 1 bis 12, Anhang 0 bis 4, drei Formen des Bodys; Erwartung `odata_typ` | 180 |
| F02 | `v2N1Kreis` | dazu der Typ des Sets im Ring, jeder Abstand 0 bis Länge minus 1; Erwartung: gelesen mit dem genannten Typ | 1170 |
| F03 | `TestSchluesselLiteralPaar` | zwei Teile mit allen Formen; Teilezahl 2 bis 16 mal jedes geordnete Paar von Stellen, `1d` gegen `yes` und gegen das `zu_lang`; Erwartung: die Ursache des ungültigen Literals | 1525 Paare und 75 Einzelverstöße; 1360 Stellenpaare, 2720 Fälle |
| F04, F05 | `TestRangElementzahl` (`elementFormenGegenZahl`, `selectFormen`, `selectPaare`, `orderByFormen`, `orderByPaare`) | jede einzelne Form (12 bzw. 15) an jeder Stelle und jedes Paar (2 bzw. 5) an jeder Stelle mit drei Abständen, über und an der Grenze; Erwartung `zu_viele` bzw. `wert` | `$select` 4626 und 4608, `$orderby` 990 und 960; dazu die 323 Fälle des Bestands |
| F06 | `TestFlAufrufWortlaeufe` (`flAufrufWortarten`, `flAufrufAlphabet`) | alle ASCII-Schreibweisen von 21 Wörtern und 7 Anfänge mit `_` oder Nicht-ASCII; jeder Lauf bis Länge 4 aus 9 Anfängen und 16 Zeichen, ohne `not` und `noT`; je links und rechts; Erwartung `filter`; Gegenprobe `not` | 414 und 16; 39319 Läufe |
| F07 | `TestFlV4FormPositionen` (`flV4Ersatzzeichen`, `flV4Alphabet`) | an jeder der 189 Stellen jedes der 136 Zeichen; Orakel `flV4Orakel` (Muster aus dem Wortlaut, ohne Code des Lesers); zehnte Form mit zwei Buchstaben am Anfang | 25704, davon 11 Zahlen, 2 mit Exponent und ein unäres Minus |
| F08 | `TestFlInfNanSchreibweise` (`flInfNanMitVorzeichen`) | 16 Schreibweisen hinter `-` und `+`, links und rechts | 32, dazu die 21 des Bestands |

Mutationen (Zusage · Mutation · roter Test). Messender: der Implementer; je Mutation eine Ersetzung im Produktcode auf einer frischen Kopie, `go test -count=1 -run` des Zieltests ohne Detektor, Image `odata-recorder:race`, `--network none --memory=4g --cpus=4`, unter `flock /tmp/odata-recorder-heavy.lock`, Last des Hosts 7 bis 16. Klasse `andere`: ein Prozess je Mutation, keine Rate. „Geber“ ist der Mutant der Verifikation, „neu“ ein Element, das der Befund nicht nannte. Ergebnis: 54 Mutationen, 52 rot an der Zusage, 2 grün (beide unten benannt), keine mit Baufehler.

| Zusage | Mutation des Gebers (rot) | Mutation an nicht genanntem Element (rot) | Roter Test |
|---|---|---|---|
| F01 | Markierung bei 4 Einträgen geleert (`Y.R4_0` kehrt nicht zurück) | bei 12 Einträgen geleert (`Y.R12_0`); Abbruch nur bei Rückkehr zum genannten Typ (`Y.R1_0_A1`) | `TestVertrag`, N1 |
| F01 (Bestand bleibt rot) | Markierung entfernt (`Y.R1_0`); nur am ersten Typ gesetzt (`Y.R1_0_A1`) | | `TestVertrag`, N1 |
| F02 | Zyklus-Vorprüfung vor der Suche (1170 Meldungen) | Kette höchstens 15 Typen (nur `Y.S12_1_A4`); der Typ des Sets selbst mit Basistyp abgewiesen (36 Meldungen) | `TestVertrag`, N1 |
| F03 | Rückkehr nach `literal_typ` ab Teil 2; bei mehr als 2 Teilen; am 3. Teil | bei 16 Teilen am 15. Teil (2 Meldungen); `zu_lang` ab Teil 4 als `literal_typ` | `TestSchluesselLiteralPaar` |
| F04 | leeres, doppeltes Element in `$select` vor der Zählung | Name über 128 Zeichen an der letzten Stelle; `(` vor der Zählung | `TestRangElementzahl` |
| F05 | Zählung in `$orderby` hinter der Schleife; leeres Element, Richtung `up` vor der Zählung | doppeltes Element; Richtung zweimal; führender Leerraum | `TestRangElementzahl` |
| F06 | Aufruf nicht für `null`; `false`; `INF` und `NaN`; `and`, `or`, `eq`; `_` am Anfang; Nicht-ASCII am Anfang | nicht für die Schreibweise `DivBy`; `not(` als Aufruf | `TestFlAufrufWortlaeufe` |
| F07 | Hex-Ziffer nimmt `g`, `G`, `:`, `/`, `@`, `g` bis `w`; Ziffer an Stelle 0 von Datum und Uhrzeit ungeprüft; Trenner der Guid und des Datums (4: `_`, 7: `.`) und der Uhrzeit (`.`); Ziffer nimmt `:`, `/`, U+0663 | `-` vor einem Buchstaben als Literal-Lauf (2 Meldungen) | `TestFlV4FormPositionen` |
| F08 | `-iNf` im Test des Literal-Laufs als `-INF`; `+INF` als `literal_typ`; `-NaN` als `literal_typ` | `-iNf` vor dem Literal-Lauf als `literal_typ`; `+nAn` als `literal_typ` | `TestFlInfNanSchreibweise` |

Grün geblieben, beide ohne Fänger: (1) der zweite Ort des Gebers zu `-iNf`, allein die Schreibweise im Fall `-INF` von `laufLiteral`: äquivalente Mutante, denn `laufLiteral` erreicht nur, was `literalLauf` annimmt, und das ist von den Schreibweisen allein `-INF` (§6). (2) F09, „Vollbreite als ASCII gefaltet“ in `asciiKlein`: das akzeptierte Negativ der Zeile F09.

**Fix-Runde nach dem Review** `2026-12-01-slice-v2-faenger-review` (F-1 bis F-3; nur Tests und Plan, keine Abweichung des Produktcodes). Die Mutationszeilen F04 bis F07 oben stammen aus dem Stand davor; die Mengen der Fänger enthalten dessen Fälle, und je ein Mutant davon ist neu rot gesehen (F04: leeres Element vor der Zählung; F05: Richtung `up` vor der Zählung; F06: `null` kein Aufruf; F07: `g` als Hex-Ziffer, `-` vor einem Buchstaben als Literal-Lauf). Messender: der Implementer; je Mutation eine Ersetzung im Produktcode, `go test -count=1` des Zieltests ohne Detektor, ein Prozess je Mutation, Klasse `andere`, Image `odata-recorder:race`, `--network none --memory=4g --memory-swap=4g --cpus=4`, unter der Sperre, Last des Hosts 5 bis 10. Ergebnis: 27 Mutationen, alle rot an der Zusage, keine mit Baufehler.

| Befund | Menge und Achsen (Elemente je Achse) | Mutanten des Reviews (rot) | Mutation an nicht genanntem Element (rot), je Achse |
|---|---|---|---|
| F-1 | Ersetzungen an der Form von V4: Zeichen (136), Stelle (189), Form (10), Seite (2) | U+0060 als Hex-Ziffer; `:` als Trenner der Guid; `:` an Stelle 4 und an Stelle 7 des Datums; `-` als Trenner der Uhrzeit | Zeichen: `{` als Hex-Ziffer, U+FF1A als Trenner der Uhrzeit; Stelle: `;` an Stelle 5 des Datums, `T` an Stelle 7; Form: `+` als Trenner der Guid, `h` als Trenner der Uhrzeit. Die Achse Seite hat keine eigene Mutation: beide Seiten liest derselbe Aufruf `laufOperand` |
| F-2 | Formen der Elemente gegen die Zahl: einzelne Form (12 und 15), Paar (2 und 5), Stelle (257 und 33), Abstand (3), Seite der Grenze (2) | zweites `*` vor der Zählung | Form: `**` vor der Zählung; Paar: derselbe Name mit anderer Richtung vor der Zählung; Abstand: derselbe Name im Abstand 16 vor der Zählung; Stelle: `1a` an der letzten Stelle vor der Zählung; Grenze (an ihr): `**` als `*` angenommen, `*` zweimal angenommen |
| F-3 | Wortläufe vor `(`: Anfang (9), Zeichen (16), Länge (1 bis 4), Seite (2) | Lauf mit `_1` am Anfang kein Aufruf | Anfang: `$o` kein Aufruf; Länge: vier Zeichen mit `#` am Ende kein Aufruf; Zeichen: Lauf, der auf `T:` endet, kein Aufruf. Die Achse Seite wie bei F-1 |

Prüfgrenzen, je mit Grund und Folge im Betrieb (`AGENTS.md` §3.15, §3.17):

- F01 und F02: Ringlänge 12 und Anhang 4. F03: ab drei Teilen zwei Verstöße mit den Formen `1d`, `yes` und `zu_lang`.
- F04 und F05: die Menge der ungültigen Elemente und der Verteilungen ist unbeschränkt; geführt sind die Formen des Wortlauts mit je einem bis drei Vertretern, höchstens zwei geänderte Elemente und drei Abstände. Grund: der Code zählt vor jeder Prüfung eines Elements. Folge: ein Leser, der ein anderes ungültiges Element oder ein Paar in anderem Abstand vor der Zählung meldet, bliebe unbemerkt; der Client sähe `wert` statt `zu_viele`, beides `400` mit `ODR-E6005`.
- F06: Länge 4 und das Alphabet von 16 Zeichen; darüber nur die einzeln geführten Läufe (jedes der 128 Zeichen in der Mitte, die 21 Wörter, Pfade, ein Name mit 129 Zeichen). Grund: jeder Wortlauf ist unbeschränkt lang, und der Code entscheidet den Aufruf an der folgenden Klammer, ohne den Lauf zu lesen. Folge: ein Leser, der einen längeren Lauf oder eine ungeführte Zeichenfolge vom Aufruf ausnähme, bliebe unbemerkt; der Client sähe `400` mit `ODR-E6005` statt `501` mit `ODR-E6006`.
- F07: eine Ersetzung je Lauf und das Alphabet von 136 Zeichen; U+0000 (`kodierung`, `SPEC-164` Nr. 1) und die Zeichen, die einen Lauf beenden (Nr. 2), gehören nicht dazu. Grund: die Zeichen jenseits von ASCII sind unbeschränkt, und der Code vergleicht je Stelle Bytes. Folge: ein Leser, der ein anderes Zeichen jenseits von ASCII als Ziffer oder Trenner nähme oder erst bei zwei Abweichungen irrte, bliebe unbemerkt; der Client sähe `wert` statt `literal`, beides `400` mit `ODR-E6005`.

Laufzeit unter dem Detektor (`go test -race -count=1`, ein Lauf, vier CPUs, Messender der Implementer): `jsoncodecv2` 40,0 s (Last des Hosts 7 bis 8, vor der Fix-Runde), `urlparserv2` 3,7 s (Last des Hosts 3,9 vor und 5,0 nach dem Lauf). Gegengelesen auf Rohbytes: der Zusatz des Diffs enthält jenseits von ASCII nur Umlaute, `ß` und `×` in Kommentaren und Meldungen; die Zeichen jenseits von ASCII in den Eingaben entstehen aus `flRune`.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`open` → `next` → `in-progress`): die Geber liegen in `done/` ([slice-v2-payload-lesen](../done/slice-v2-payload-lesen.md), [slice-v2-query](../done/slice-v2-query.md), [slice-v2-query-filter](../done/slice-v2-query-filter.md); beim Anlegen erfüllt). Vor dem ersten Code-Commit hat der Architect die Rückgabe zu `SPEC-162` Nr. 7 beantwortet und die Tabelle in §3 bestätigt (`AGENTS.md` §3.12).

- Keine Code-Abhängigkeit zu [slice-v2-rundlauf](../in-progress/slice-v2-rundlauf.md) und `slice-handbuch-telemetrie`: die Pfade überschneiden sich nicht. Kein Kettenslice (Nr. 7 der Übergangsregeln): kein Pfad von `Makefile`, `harness/mk/`, `Dockerfile`, `harness/README.md`, `tools/gegenproben/`.
- Parallelbetrieb: eigener Worktree; auf der Sperre für schwere Läufe warten oder fahren höchstens zwei Linien zugleich (Nr. 1).

**Beim Start geprüft** (Planner, 2026-12-01, `main` `38cbface`, auf den Auftrag des Users zur Welle):

- Erfüllt: die drei Geber liegen in `done/` (geprüft an den Dateien); die in §3 genannten Testfunktionen und `v2N1Kreis` stehen an den Pfaden des Blocks.
- In `in-progress/` liegen `slice-handbuch-telemetrie` (Kettenslice) und [slice-v2-rundlauf](../in-progress/slice-v2-rundlauf.md), je in eigenem Worktree; dieser Slice ist der dritte Worktree (`/Development/odata-recorder-wt-v2f`, Obergrenze drei). Kein Block eines dieser Pläne nennt einen Pfad dieses Blocks.
- Der Architect hat die Rückgabe zu `SPEC-162` Nr. 7 beantwortet und die Tabelle in §3 bestätigt (§3, §6; im Zweig des Slice, Übergangsregeln Nr. 3).

**Größenmarke** (`SPEC-128` Nr. 1; gesetzt vom Planner beim Start, 2026-12-01): die Tabelle in §3 trägt 9 Zeilen (F01 bis F09), *a* = 0, *b* = 9 (F09 ist das akzeptierte Negativ und zählt als `andere`, `SPEC-128` Nr. 3 e), *f* = 0, *p* = 0: *S* = 720, *M* = 1000; die Schnittfrage stellt sich nicht. Die Metrik ist die Summe aus Einfügungen und Löschungen von `git diff --numstat` von der Basis bis zum letzten Commit des Slice über die Pfade des Blocks, Tests eingeschlossen; die Pfade nennen Dateien einzeln. Ändert der Architect die Zeilen der Tabelle vor dem ersten Code-Commit, rechnet der Planner `schaetzung` und `marke` neu (`SPEC-128` Nr. 5 c).

```groessenmarke
pfad: src/hexagon/ports/outbound/outboundtest/odata_codec_v2_entity.go
pfad: src/hexagon/ports/outbound/outboundtest/odata_codec_v2_vertrag.go
pfad: src/adapters/driven/odata/urlparserv2/rang_test.go
pfad: src/adapters/driven/odata/urlparserv2/query_test.go
pfad: src/adapters/driven/odata/urlparserv2/fl_menge_test.go
pfad: src/adapters/driven/odata/urlparserv2/fl_konstrukte_test.go
produktcode: 0
fakes: 0
basis: 38cbface
schaetzung: 720
marke: 1000
```

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): nur vor dem Code über der Schnittgrenze nach `SPEC-128` Nr. 1; nicht erwartet.
- `in-progress` → `open` (blockiert): ein neuer Fänger zeigt eine Abweichung des Produktcodes, die kein Slice annimmt.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Die DoD ist vollständig, `make gates` ist grün, je Zeile F01 bis F08 ist der Mutant des Gebers und eine Mutation an einem nicht genannten Element rot gesehen (`AGENTS.md` §3.17); die Closure-Notiz mit Lerneintrag liegt vor.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- **Rückgabe an den Architect** (Geber [slice-v2-query](../done/slice-v2-query.md), benannte Spec-Lücke): `SPEC-162` Nr. 6 nennt die Rangfolge der Elementzahl vor der Prüfung der Elemente für `$select` mit dem Wort „vor“, `SPEC-162` Nr. 7 für `$orderby` nur durch die Folge der Sätze; der Code hält die Folge in beiden Optionen. F05 zeigt auf Nr. 7 (`AGENTS.md` §3.16: der Ort trägt die Entscheidung mit seinem Wortlaut) — **Ausgang:** entfallen: der Architect hat Nr. 7 um „vor der Prüfung der Elemente, wie in Nr. 6“ ergänzt; der Code hält die Folge, Verhalten unverändert.
- Die Zeile *Rückgabe an den Architect* in [welle-odata-v2](../welle-odata-v2.md) §5 führt die Spec-Lücke noch als offen; der Architect ändert sie nicht in diesem Zweig, weil `slice-v2-rundlauf` dieselben Zeilen ändert — **Ausgang:** entfallen: die Closure hat die Zeile auf den entschiedenen Stand gesetzt.
- Der Block nennt zusätzlich `odata_codec_v2_vertrag.go` (Modell `Y` für F01 und F02; Architect); Zeilenzahl und Klassen der Tabelle sind unverändert, `schaetzung` und `marke` bleiben — **Ausgang:** entfallen: der Planner nimmt es zur Kenntnis; die Messung zählt die Datei mit (§7, *Größen*).
- Ein neuer Fänger zeigt eine Abweichung des Produktcodes — **Ausgang:** entfallen: keine Abweichung; alle neuen Fänger sind am unveränderten Produktcode grün, die Verifikation bestätigt den Produktcode als unverändert.
- Einer der Mutanten des Gebers zu F08 ist äquivalent (`-iNf` allein im Fall `-INF` von `laufLiteral`, §3): §5 verlangt den Mutanten des Gebers rot, dieser Ort kann es nicht sein; rot sind der erste Ort des Gebers und eine Mutation, die `-iNf` vor dem Literal-Lauf als `-INF` liest — **Ausgang:** eingetreten: das Review hat die Äquivalenz bestätigt, die Verifikation führt sie als einzige Ausnahme vom Trigger in §5; der Planner nimmt sie an, ein Fänger ist nicht möglich, keine Folgearbeit (Register: §7).
- Der Fix deckt die genannten Mutanten statt der Klasse (`BEO-REPO/fix-deckt-die-genannte-mutation-nicht-die-klasse`, 86×, verkörpert; `BEO-REPO/ziffern-klasse-ohne-schleife`, 5×, verkörpert; `BEO-REPO/unbeschraenkte-menge-ohne-benannte-pruefgrenze`, 44×, verkörpert); Fänger: Tabelle in §3, Schleifen aus dem Wortlaut mit Prüfgrenze — **Ausgang:** eingetreten: das Review traf es an F07, F04 und F06 (`2026-12-01-slice-v2-faenger-review`, F-1 bis F-3); in der Fix-Runde behoben, die Verifikation hat die drei Befunde gegen die Klasse als geschlossen geprüft; was jenseits der Prüfgrenzen liegt, ist akzeptiertes Negativ (§3); keine Folgearbeit (Register: §7).
- Die Schleifen verlängern die Pakete unter `make test-race` ([SPEC-122](../../../../harness/vertraege/SPEC-122-test-race.md) Nr. 5) — **Ausgang:** entfallen: im frischen Lauf der Verifikation `jsoncodecv2` 58,7 s und `urlparserv2` 6,4 s (alle Pakete zugleich, fremde Last), weit unter der Schwelle von 450 s.
- `slice-expand-bausteine` nennt im Block das Verzeichnis `src/hexagon/ports/outbound/outboundtest` und `jsoncodecv2`; läuft er zugleich, überschneidet sich F01/F02 mit ihm und sein Block braucht den Eintrag nach `SPEC-128` Nr. 11 — **Ausgang:** entfallen: [slice-expand-bausteine](../open/slice-expand-bausteine.md) lag während dieses Slice in `open/`, beide liefen nicht zugleich.
- Raster *Operation × Argumentart* (`AGENTS.md` §3.16): gilt nicht — dieser Slice liefert keinen neuen Vertrag; die Randformen stehen in `SPEC-162`, `SPEC-164`, `SPEC-172` und `SPEC-173` — **Ausgang:** entfallen: kein neuer Vertrag.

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

**Stand der Closure** (Planner, 2026-12-01, im Zweig `slice-v2-faenger`; `git merge main` bei `71add0e7` brachte nichts Neues). Belege: Review-Report `2026-12-01-slice-v2-faenger-review` (0 HIGH, 3 MEDIUM, 0 LOW, 0 INFO; Fix-Runde `8af7476b`), Verifikations-Report `2026-12-01-slice-v2-faenger-verifikation` (konform; 0 HIGH, MEDIUM und LOW, 3 INFO). Die Verifikation fuhr `make gates` (Exit 0), `test` und `race` frisch, die 34 Mutanten der Geber (alle rot) und 22 eigene (20 rot; die zwei grünen: eine jenseits der Prüfgrenze von F04, eine äquivalent). Nicht gefahren: `make gegenproben`; es ist Closure-Trigger der [Welle](../welle-odata-v2.md), nicht dieses Slice.

**Gegenstand:** geliefert. Die sieben Sendungen aus §1 sind angenommen: F01 bis F08 tragen Fänger in der Suite, F09 steht als akzeptiertes Negativ. Der Produktcode ist unverändert; keine Abweichung vom Vertrag. Dazu allein der Wortlaut von `SPEC-162` Nr. 7 (Architect, vor dem Code).

**Hinweise der Verifikation:** V-1 (Dateitabelle §3 ohne die Spezifikation) mit dieser Closure nachgetragen. V-2 (Rückgabe zu `SPEC-162` Nr. 7 in [welle-odata-v2](../welle-odata-v2.md) §5 noch offen) dort nachgezogen. V-3 (Häkchen, §7, Ausgänge in §6) mit dieser Closure erfüllt.

**Größen:** Messung 467 von Marke 1000 (Auslastung 0,47), Schätzung *S* = 720 nach `SPEC-128`, Ende ÷ *S* = 0,65. Marke nicht verändert.

**Was nicht gedeckt ist:** die Prüfgrenzen in §3 je mit Grund und Folge im Betrieb, F09 (Kompatibilitätsfaltung) und die Folge der Elementzahl im Leser von V4 (akzeptiertes Negativ des Architect, §3). Die äquivalente Mutante aus §6 hat keinen Fänger.

**Risiko-Ausgänge (§6):** je Zeile im Plan selbst. Eingetreten sind zwei (äquivalente Mutante des Gebers; Fix deckt die Mutanten statt der Klasse), beide ohne Folgearbeit; die übrigen sind entfallen. Weiter offen ist keines.

**Steering-Loop-Einträge:**

- Lerneintrag, neuer Sensor (Tests in `make test`, keine Regel, kein `liegt in`): `v2N1Kreis` führt den Kreis in `BaseType` als Schleife über Ringlänge, Anhang und Abstand; `TestSchluesselLiteralPaar` und `TestRangElementzahl` führen Teilezahl, Stellenpaare und Formen gegen die Zahl; `TestFlAufrufWortlaeufe`, `TestFlV4FormPositionen` und `TestFlInfNanSchreibweise` führen Alphabete mit Orakel aus dem Wortlaut.
- Lerneintrag, gezählt: Auch ein Slice, dessen Gegenstand der Nachzug von Klassen-Fängern ist, mit Tabelle aus dem Wortlaut und Mutation je Zeile, führte an F07, F04 und F06 wieder Vertreter oder keine Prüfgrenze. Die Mutationen je Zeile (Mutant des Gebers und ein ungenanntes Element) zeigten es nicht, erst das Review mit Mutationen je Achse; die Fix-Runde mit Achsen und Elementzahl je Achse (§3) hielt in der Verifikation. Die Regeln stehen (`AGENTS.md` §3.15, §3.17); keine neue Regel mit diesem Slice.
- Lerneintrag, gezählt: Ein Closure-Trigger „der Mutant des Gebers ist rot“ ist für eine Mutante hinter einem früheren Wächter nicht erfüllbar (§6). Evidenz zu `BEO-REPO/aequivalente-mutation-hinter-doppeltem-waechter`, damit 3×.
- Lerneintrag, Spec-Lücke geschlossen: die von [slice-v2-query](../done/slice-v2-query.md) benannte Lücke zu `SPEC-162` Nr. 7 (Elementzahl vor der Prüfung der Elemente auch für `$orderby`) ist mit dem Wortlaut des Architect geschlossen.

**Register:** je eine Datei `evidence/slice-v2-faenger.md` zu `BEO-REPO/fix-deckt-die-genannte-mutation-nicht-die-klasse` (Review F-1), `BEO-REPO/vertrag-sagt-mehr-zu-als-ein-gate-prueft` (F-2), `BEO-REPO/unbeschraenkte-menge-ohne-benannte-pruefgrenze` (F-3), `BEO-REPO/berichtigung-erreicht-nicht-jede-stelle` (V-1), `BEO-REPO/aequivalente-mutation-hinter-doppeltem-waechter` und `BEO-REPO/schaetzformel-ueberschaetzt-den-slice`; keine neue Beobachtung. `BEO-REPO/aequivalente-mutation-hinter-doppeltem-waechter` erreicht mit diesem Beleg die Schwelle (3×) ohne zugewiesenen Ausgang; Adresse: Lese-Schritt der nächsten Welle-Closure (die Frage der Verkörperung geht dort an den User). Die übrigen fünf sind verkörpert.

**Drei Paarungen:** Anker (kein Feld `liegt in`, nichts verkörpert) · Folge-Slice (kein neuer Folge-Slice genannt) · Register (jede in §7 genannte Kennung `BEO-REPO/<slug>` existiert als Verzeichnis mit nicht leerem `evidence/`) — die nächste Welle-Closure prüft die Paarungen erneut.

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

**Vorgelagert — offene Beobachtungen sichten** (Stand 2026-12-01, beim Start gesichtet; Zähler = Dateien unter `evidence/`): für die Arbeit an den Fängern zusätzlich einschlägig `BEO-REPO/ein-negativ-benennt-die-ungefangene-klasse-zu-eng` (41×; F01, F09), `BEO-REPO/kommentar-nennt-mehr-elemente-als-der-test-prueft` (24×), `BEO-REPO/fixture-gleicht-dem-wert-der-mutation` (18×), `BEO-REPO/anpassung-eines-bestehenden-tests-lockert-seinen-faenger` (6×; die Fänger ändern bestehende Tests, keine bisherige Prüfung fällt weg) und `BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze` (6×; Risiko in §6). Einschlägig außerdem `BEO-REPO/fix-deckt-die-genannte-mutation-nicht-die-klasse` (86×, verkörpert; der Anlass des Slice), `BEO-REPO/vertrag-sagt-mehr-zu-als-ein-gate-prueft` (99×, verkörpert), `BEO-REPO/unbeschraenkte-menge-ohne-benannte-pruefgrenze` (44×, verkörpert; F01, F09), `BEO-REPO/menge-ohne-ihre-positionen` (31×; Stelle des Elements und des Paares), `BEO-REPO/ziffern-klasse-ohne-schleife` (5×, verkörpert; F07), `BEO-REPO/schaetzformel-ueberschaetzt-den-slice` (38×, verkörpert; Zeilen mit kleinen Schleifen). Kein offener Eintrag erreicht mit diesem Slice 3×.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
