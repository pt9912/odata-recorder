# Slice slice-race-laufzeit: `make test-race` nennt die Laufzeit je Paket, und die Tests von `src/bootstrap` haben Abstand zur Zeitgrenze

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** ohne Welle — ein einzelner Slice, dessen Closure-Bedingung seine DoD ist; kein repo-weiter Beleg geht darüber hinaus (Baseline-Regelwerk `modul-06-roadmap.md` §Wann Arbeit eine Welle braucht). Er gehört nicht zu [welle-betrieb](../welle-betrieb.md): deren Closure-Trigger (§3 dort) verlangt ihn nicht. Er ist eine Bedingung der Erstabnahme (M7, [Roadmap](../in-progress/roadmap.md); Entscheidung des Users vom 2026-11-28, [welle-betrieb](../welle-betrieb.md) §4) und ein **Kettenslice** (Linie C, Nr. 7 der [Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln)): er ändert das Programm des Gates unter `tools/pruefung/`, Fälle unter `tools/gegenproben/` und voraussichtlich `harness/README.md`.

**Bezug:** `LH-QA-06` (Reproduzierbarkeit der Prüfläufe), `LH-RB-03` (Entwicklung und Ausführung in Docker-basierten CI-Umgebungen), [ADR-0007](../../adr/0007-race-detektor-im-gate.md) (Race-Detektor als Gate; Re-Evaluierungs-Trigger: ein Paket erreicht die 10 Minuten), [ADR-0001](../../adr/0001-implementierungssprache-go.md), Register `BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze`.

**Berührte Spec-Stellen:** `SPEC-122` Nr. 1 (Ausgabe ohne Befund) und Nr. 5 (Zeitgrenze, bleibt) · `SPEC-102` (Fälle 34 bis 36) · `SPEC-217` Nr. 5 (Laufzeit auf dem Runner) · bei einer Aufteilung des Pakets `SPEC-041` und `SPEC-042` (die Treiber rufen Tests aus `bootstrap.test` beim Namen). Die Änderungen an den Verträgen schreibt der Architect (§6).
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie.

**Verantwortlich:** —

**Autor:** pt9912 (Planner). **Datum:** 2026-11-28.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar.

**Ziel:** Ein grüner Lauf von `make test-race` nennt im Log die Laufzeit je Paket, und die Tests, die heute das Paket `src/bootstrap` bilden, bleiben auch im Lauf über alle Pakete mit Abstand unter der Zeitgrenze von 10 Minuten je Paket, weil sie beschleunigt oder auf Pakete aufgeteilt sind.

**Ausgangslage** (Zahlen aus den Läufen anderer Vorgänge, je Einzelwert und Größenordnung, kein fester Wert):

| Messung | Wert | Quelle |
|---|---|---|
| `src/bootstrap` allein, 4 CPUs | 422,4 s | `slice-betrieb-spans-nachweis` ([Plan](../done/slice-betrieb-spans-nachweis.md) §3) |
| `src/bootstrap` im Lauf über alle Pakete, 4 CPUs und 4 GiB, leerer Bau-Cache | 519,6 s und 513,4 s (Lauf gesamt 733 s und 721 s) | Vorproben von [slice-ci-github-actions](../in-progress/slice-ci-github-actions.md) §3 (Zweig, beim Anlegen nicht in `main`) |
| Stufe `race` gesamt auf dem Runner mit 4 Kernen | 954,0 s ([Lauf 46163874945](https://github.com/pt9912/odata-recorder/actions/runs/46163874945)) und 593,9 s ([Lauf 46170747049](https://github.com/pt9912/odata-recorder/actions/runs/46170747049)) | ebenda; das Log nennt **keine** Zeit je Paket |

Die Zeit je Paket fehlt, weil `pruefung race` die Ausgabe von `go test` bei grünem Lauf verwirft und allein `pruefung race: ok` schreibt (`SPEC-122` Nr. 1). Der Abstand zur Zeitgrenze auf dem Runner ist damit unbekannt.

**Übernimmt:** von [slice-ci-github-actions](../in-progress/slice-ci-github-actions.md) (§6, *Paketlaufzeit*): `src/bootstrap` liegt in zwei Vorproben über der Schwelle von 450 s (`SPEC-217` Nr. 5 c), und der Abstand zu den zehn Minuten je Paket auf dem Runner ist unbekannt. Gelesen wird er aus dem Log eines Laufs der CI, sobald die Ausgabe je Paket geliefert ist (§5).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Eine Anhebung der Zeitgrenze (`-timeout`), ein ausgenommenes Paket oder ein ausgelassener Test — Entscheidung des Users vom 2026-11-28 („Zeitgrenze nicht erhöhen“) und `AGENTS.md` §3.6.
- Die Pakete unter dem Detektor nacheinander fahren oder ein größerer Runner — die beiden anderen Wege aus `SPEC-217` Nr. 5 d; der User hat die Beschleunigung oder Aufteilung gewählt. Reicht sie nicht, gilt die Rückführung (§4).
- Ein Fänger mit kleinerer Menge (weniger Wiederholungen, kürzere Prüfgrenze, weniger Fälle), damit ein Test schneller wird — eine Lockerung des Fängers (`AGENTS.md` §3.10 und §3.15).
- Die Laufzeit der übrigen Pakete (in den Vorproben `hexagon/model` rund 224 s, `driven/odata/csdlv2` rund 180 s) — sie liegen unter der Schwelle von 450 s (`SPEC-217` Nr. 5 c); ihre Zeit steht mit der Ausgabe aus diesem Slice in jedem frischen Log.
- Die drei unter Last roten Tests außerhalb von `src/bootstrap` — [slice-test-flackern](../in-progress/slice-test-flackern.md).
- Die Nullprobe des Mutationslaufs und die Modulwurzel — [slice-mutationslauf-modulwurzel](slice-mutationslauf-modulwurzel.md).
- Laufzeit und Eichung von `make gegenproben` — [slice-gegenproben-eichung](slice-gegenproben-eichung.md).
- Eine Änderung am Verhalten des Produkts — der Slice ändert Tests, das Gate-Programm und Verträge. Ob eine Naht im Produktcode für schnellere Tests erlaubt ist, steht als Frage 5 in §6.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst — die
Gate-Läufe und die fünf Closure-Pflichten darunter zählen nicht mit.

- [ ] Ein grüner Lauf von `make test-race`, der die Stufe frisch fährt, nennt je Paket die Laufzeit, in der Form, die `SPEC-122` dann sagt; ein roter Lauf zeigt weiter die ganze Ausgabe von `go test`. Fänger: Tests unter `tools/pruefung/` und ein Fall der Gegenprobe.
- [ ] Jedes Paket, das Tests des heutigen `src/bootstrap` trägt, liegt im Lauf über alle Pakete in der Form von `SPEC-217` Nr. 5 c (4 CPUs, 4 GiB, ohne Netz, leerer Bau-Cache) unter 450 s oder unter dem Wert, den der Architect nach Frage 3 festlegt; gemessen mit mindestens drei Läufen je Seite (vorher, nachher), Last vor und nach jedem Lauf und Messendem (`AGENTS.md` §3.10), die Zahlen stehen in §3.
- [ ] Die Menge der Tests und ihrer Fänger ist unverändert: die Liste der Testfunktionen vorher und nachher ist gleich (Umbenennungen und Verschiebungen je Zeile genannt), die Treiber von `make test-contract` und `make test-security` fahren ihre Tests weiter beim Namen, und für jede Änderung am Aufbau eines Tests (Parallelität, geteilte Fixture, Warten) ist je betroffenem Fänger eine Mutation rot gesehen.
- [ ] `make gates` grün; der Report nennt die Stufen aus dem Cache, `test` und `race` liefen frisch.
- [ ] Review und Verifikation durchgeführt, Reports unter `docs/reviews/` (kein Self-Review).
- [ ] Doku-Update: die Zeile von `make test-race` in `harness/README.md` und der Hilfetext des Ziels, soweit sie nach der Änderung zu wenig oder zu viel sagen.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register (`../observations/`) fortgeschrieben; keine Beobachtung ist ebenfalls eine Antwort in §7.
- [ ] Jedes Risiko aus §6 trägt einen Ausgang.
- [ ] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen (nächste Welle-Closure).

## 3. Plan (vor Code)

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8,
nicht die Antwort.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `harness/vertraege/SPEC-122-test-race.md`, `harness/vertraege/SPEC-102-gegenproben.md` | update (Architect, vor dem Code) | Ausgabe ohne Befund samt Randformen; Fall der Gegenprobe |
| `tools/pruefung/main.go`, `tools/pruefung/main_test.go` | update | `pruefung race` reicht die Zeilen je Paket durch |
| `tools/gegenproben/faelle.go` (samt Test) | update | der Fall ohne Rennen verlangt die Zeile des Pakets |
| `src/bootstrap/*_test.go`, ggf. neue Test-Verzeichnisse | update / refactor | Beschleunigung oder Aufteilung, nach der Messung je Test |
| `Dockerfile` (Stufen `contract`, `security`), `tools/harness/test-contract.sh`, `tools/harness/test-security.sh`, `.a-check.yml`, `.golangci.yml` | update, **nur bei Aufteilung** | sie übersetzen oder nennen `src/bootstrap` |
| `harness/README.md`, `harness/mk/go-gates.mk` | update | Zeile und Hilfetext von `make test-race` |

**Reihenfolge der Arbeit:**

1. Die Ausgabe je Paket, als eigener Commit: sie liefert die Messgrundlage und steht damit auch dann, wenn die Beschleunigung nicht reicht.
2. Messung je Test in `src/bootstrap` unter dem Detektor (`-v` oder `-json`), außerhalb des Gates in einem eigenen Container (`--memory`, ohne Netz; Image-Falle der Übergangsregeln Nr. 8). Die zehn längsten Tests mit Zeit stehen hier, bevor ein Test geändert wird.
3. Änderung an den Tests, dann die Messung nach DoD Punkt 2.

**Leser der geänderten Ausgabe und des Pakets** (Planner, 2026-11-28, `grep` über `tests/`, `src/`, `harness/vertraege/`, dazu `tools/`, `Dockerfile` und die Konfigurationen; `plan-welle`, seit welle-betrieb). Beim Start neu zu suchen:

- *Ausgabe `pruefung race`:* `tools/pruefung/main_test.go` (`TestRaceOhneBefund` und die Tabelle der Ausgänge verlangen `pruefung race: ok`), `tools/gegenproben/faelle.go` (Fall `race/ohne-rennen`, `WantText`), `SPEC-122` Nr. 1, `SPEC-102` (Fälle 34 bis 36), `SPEC-217` (Vorprobe, Beleg eines Laufs). Unter `tests/` und `src/` liest kein Treffer die Ausgabe; die Fundstellen dort nennen `make test-race` als Fänger.
- *Paket `src/bootstrap` und seine Testnamen:* `Dockerfile` (`go test -c ./src/bootstrap` in zwei Stufen), `tools/harness/test-contract.sh` und `tools/harness/test-security.sh` (rufen `bootstrap.test` mit Testnamen), `SPEC-041`, `SPEC-042` und weitere Verträge, die `src/bootstrap` nennen (`grep -rl 'src/bootstrap' harness/vertraege`), die Spezifikation (10 Zeilen mit dem Pfad), `.a-check.yml`, `.golangci.yml`, `tools/katalog/quellen.go` (liest `konfig*.go`, keine Tests), die Fänger-Spalten geschlossener Pläne (bleiben stehen).

Die Tabelle *Zusage · Fänger* trägt der Implementer vor dem Handoff ein, nachdem der Architect den Vertrag geschrieben hat (`AGENTS.md` §3.15).

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`), alle Bedingungen:

1. [slice-ci-github-actions](../in-progress/slice-ci-github-actions.md) liegt in `done/` und ist in `main`; er hält die Gate-Kette (Nr. 7 der [Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln)), und sein Lauf auf dem Runner ist die Umgebung, in der die neue Ausgabe gelesen wird.
2. Die Fragen aus §6 sind beantwortet, `SPEC-122` und `SPEC-102` sind auf `main` geändert, das Raster hat keine offene Zelle (`AGENTS.md` §3.12, §3.16).
3. War der Lauf von `make gegenproben` (Entscheidung des Users vom 2026-11-28, [welle-betrieb](../welle-betrieb.md) §4) allein durch `lint/*` mit `Zeit überschritten` rot, liegt [slice-gegenproben-eichung](slice-gegenproben-eichung.md) in `done/`; er ist dann vorgezogen und läuft in der Kette davor.
4. Kein anderer Slice in `in-progress/` ändert Tests in `src/bootstrap/` (Vergleich der Pfade beim Start).

Die Größenmarke setzt der Planner beim Start nach `SPEC-128` Nr. 1, oder er nennt den Grund, ohne Block zu führen (Geltungsgrenze in Nr. 2: überwiegend Messläufe und Ausgaben eines Gates als Fänger).

**Rückführungen — vorab benannt:**

- `in-progress` → `next` (zu groß): die Aufteilung zieht Treiber und Verträge von `test-contract` oder `test-security` mit und der Slice trägt mehr als einen davon. Dann wird die Ausgabe je Paket (Schritt 1) allein geliefert, und die Aufteilung wird ein eigener Slice.
- `in-progress` → `open` (blockiert): weder Beschleunigung noch Aufteilung erreicht den Wert aus DoD Punkt 2, ohne einen Fänger zu verkleinern. Dann geht die Frage mit den Zahlen an den User (`SPEC-217` Nr. 5 d, die beiden anderen Wege); die Zeitgrenze bleibt.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

DoD vollständig, Review und Verifikation bestanden, `make gates` grün im Hauptbaum nach dem Merge, Closure-Notiz in §7 mit Lerneintrag.
Nach dem nächsten Push auf Anweisung des Users liest der Integrationsschritt den Lauf der CI und trägt die Zeit der längsten Pakete mit Adresse des Laufs in §7 ein; wird vor der Closure nicht gepusht, steht das als benanntes Negativ mit Adresse in §6.
`harness/gegenproben.stempel` ist danach veraltet (`tools/` und `src/` sind Eingabe); ihn schreibt der Integrationsschritt (Nr. 2 der Übergangsregeln).

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang.

### Fragen an den Architect (vor dem Start; jede offen)

1. **Form der Ausgabe** (`SPEC-122` Nr. 1; der Satz „Ohne Befund: Text `pruefung race: ok`“ ändert sich). Die ganze Ausgabe von `go test` bei Exit 0 oder allein die Zeilen je Paket? Welche Ströme, welche Reihenfolge gegenüber `pruefung race: ok`, was bei Paketen ohne Testdatei? — **Ausgang:** offen, Adresse Architect.
2. **`make test`.** Der User hat die Zeit je Paket für `make test-race` verlangt. Bleibt `pruefung test` unverändert (Empfehlung des Planners: ja)? — **Ausgang:** offen, Adresse Architect.
3. **Zielwert und Messform.** Genügt „unter 450 s in der Vorprobe“ (`SPEC-217` Nr. 5 c), oder verlangt der Abstand auf dem Runner einen kleineren Wert? Die Stufe `race` brauchte dort in einem Lauf 954,0 s gegen 721 bis 733 s in den Vorproben; ein Faktor je Paket folgt daraus nicht. Und: gilt der Wert als Abnahme dieses Slice allein, oder bekommt er einen Ort im Vertrag? — **Ausgang:** offen, Adresse Architect.
4. **Zulässige Mittel.** Parallele Tests (`t.Parallel`; Teile der Tests setzen Umgebungsvariablen), geteilte Fixtures (Zertifikate, gebaute Dienste), Aufteilung in weitere Test-Verzeichnisse unter `src/bootstrap/` oder unter `tests/` (Wirkung auf die Schichten von `a-check`, `export_test.go` gilt nur in seinem Verzeichnis, die Treiber von `test-contract` und `test-security`)? Was ist ausgeschlossen? — **Ausgang:** offen, Adresse Architect.
5. **Naht im Produktcode.** Darf `src/bootstrap` eine Naht bekommen (etwa eine injizierbare Wartezeit), wenn ein Test sonst nicht schneller wird, und welcher Vertrag ist dann berührt? — **Ausgang:** offen, Adresse Architect.
6. **Nachweis „kein Fänger entfallen“.** Genügt die Liste der Testfunktionen (`go test -list`) und die Mutationen je geändertem Aufbau (DoD Punkt 3), oder braucht es mehr, etwa eine Abdeckung vorher und nachher als Vergleich? — **Ausgang:** offen, Adresse Architect.
7. **ADR.** Empfehlung des Planners: keine; der Re-Evaluierungs-Trigger von [ADR-0007](../../adr/0007-race-detektor-im-gate.md) ist nicht eingetreten, und keine Schwelle ändert sich. — **Ausgang:** offen, Adresse Architect.

### Randformen (Raster, `AGENTS.md` §3.16)

Die Zellen mit Frage-Nummer sind **offen**; vor dem ersten Code-Commit trägt jede einen Ort im Vertrag oder „gilt nicht“ mit Grund.

| Operation | fehlend oder leer | unbekannt oder fremd | Abbruch | Wiederholung |
|---|---|---|---|---|
| Lauf ohne Befund, Ausgabe | Paket ohne Testdatei, Quellstand ohne Paket (heute Befund, `SPEC-122` Nr. 2): Frage 1 | Ausgabe eines grünen Testbinary neben der Zeile des Pakets: Frage 1 | gilt nicht: ein beendeter Lauf | Stufe aus dem Schicht-Cache zeigt keine Zeiten (`SPEC-122` Nr. 6): Frage 1 |
| Lauf mit Befund, Ausgabe | leere Ausgabe von `go test`: Frage 1 | Rennen, roter Test, Baufehler: ganze Ausgabe wie heute (`SPEC-122` Nr. 1, 3) | Zeitgrenze, Signal: `SPEC-122` Nr. 3, 5 | gilt nicht: jeder Lauf berichtet für sich |
| Muster auf der Aufrufzeile | ohne Muster `./...` (`SPEC-122` Nr. 1) | Argument mit `-` (`-v`, `-json`) ändert die Ausgabe: Frage 1 | gilt nicht | gilt nicht |
| Aufteilung des Pakets | neues Verzeichnis ohne Eintrag fährt mit (`SPEC-122` Nr. 2) | ein Treiber findet einen Testnamen nicht: Prüfung der Namen in den Treibern (`SPEC-041`, `SPEC-042`), Frage 4 | gilt nicht | zwei Pakete bauen dieselbe teure Fixture je Prozess: Frage 4 |

### Risiken

- Die Beschleunigung lockert einen Fänger (`BEO-REPO/anpassung-eines-bestehenden-tests-lockert-seinen-faenger`, 2×; ein weiteres Auftreten erreicht die Schwelle). — **Ausgang:** offen.
- Parallele Tests werden unter Last rot oder grün nur im Glück (`BEO-REPO/test-fremden-pakets-flackert-unter-last`, `BEO-REPO/nebenlaeufiger-lauf-nur-im-glueck-gruen`). — **Ausgang:** offen.
- Eine Zeit aus einem Lauf je Seite wird als Gewinn gelesen; die Werte desselben Stands schwanken mit der Last (`AGENTS.md` §3.10). — **Ausgang:** offen.
- Der Runner bleibt trotz lokaler Verbesserung näher an der Grenze als gedacht; lokal ist er nicht nachzustellen. — **Ausgang:** offen.
- Ein Paket erreicht die 10 Minuten, bevor der Slice liefert; `make gates` wird dann dort rot. Kein stilles Rot: Befund an den Planner, Carveout oder Vorziehen. — **Ausgang:** offen.
- Der Slice wartet auf den CI-Slice und gegebenenfalls auf die Eichung; er ist eine Bedingung von M7. — **Ausgang:** offen, Adresse Planner.

## 7. Closure-Notiz

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Das Beobachtungs-Register · `grundlagen-traceability.md` §Herkunfts-Anker für Steering-Loop-Regeln.

Offen; der Slice ist noch nicht begonnen.

## 8. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung.

**Vorgelagert — Sub-Area-Wahl prüfen:** eine Sub-Area, `*` (Kürzel `REPO`); alle berührten Sub-Areas GF.

**Vorgelagert — offene Beobachtungen sichten** (Planner, 2026-11-28; Zähler: Dateien unter `evidence/`):

- `paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze` (4×): Gegenstand dieses Slice (Ausgang *geplant*).
- `anpassung-eines-bestehenden-tests-lockert-seinen-faenger` (2×): Risiko in §6; offen unter der Schwelle.
- `zeitbudget-der-kette-ohne-messung-nach-neuem-ziel` (1×), `test-nicht-wiederholbar-im-selben-container` (1×): Hinweis für die Wiederholläufe der Messung.
- Ab der Schwelle mit Träger: `test-fremden-pakets-flackert-unter-last` (geplant in `slice-test-flackern`), `nebenlaeufiger-lauf-nur-im-glueck-gruen` und `laufzeitmessung-widerspricht-sich-unter-last` (verkörpert in `AGENTS.md` §3.10), `nullprobe-grenze-unter-der-paketlaufzeit` (geplant in `slice-mutationslauf-modulwurzel`), `gate-lauf-stufen-aus-dem-schicht-cache` (verkörpert, seit welle-betrieb).
