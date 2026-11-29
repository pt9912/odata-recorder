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

**Berührte Spec-Stellen:** `SPEC-122` Nr. 1 (Ausgabe ohne Befund), Nr. 5 (Zeitgrenze bleibt; Abstand), Nr. 6, 9, 10 und 11 (Aufteilung) · `SPEC-102` (Fall 34, *Eingaben*) · `SPEC-217` Nr. 5 d · `SPEC-048` Nr. 1 und `SPEC-049` Nr. 1 (Ablage: ein Testpaket des Composition Root statt allein `src/bootstrap/`) · `SPEC-129` *Ungeprüft* (Ort von `TestSnapshotRundlauf`) · wandern die Tests `TestVertrag…`, zieht der Commit nach dem Move `SPEC-042` nach (`SPEC-122` Nr. 11 g). Vom Architect vor dem Code geschrieben (§6); Nr. 11 c, e und g und die Zeile der Historie der Spezifikation nach der Umsetzung (§6, *Offen aus der Umsetzung*); Nr. 11 d (*Importverbot*) und `SPEC-039` Nr. 2 nach der Verifikation (ebenda).
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie.

**Verantwortlich:** pt9912 (Zweig `slice-race-laufzeit`)

**Autor:** pt9912 (Planner). **Datum:** 2026-11-28.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar.

**Ziel:** Ein grüner Lauf von `make test-race` nennt im Log die Laufzeit je Paket, und die Tests des heutigen `src/bootstrap` sind auf Pakete aufgeteilt (§6, Frage 4), von denen jedes im Lauf über alle Pakete in der Form von `SPEC-217` Nr. 5 c unter 450 s liegt, der Marke aus `SPEC-122` Nr. 5 (§6, Frage 3). Die Zeitgrenze von 10 Minuten je Paket bleibt. Die Zeit je Paket auf dem Runner ist nicht Teil der Abnahme (§6, *Offen aus der Umsetzung*).

**Ausgangslage** (Zahlen aus den Läufen anderer Vorgänge, je Einzelwert und Größenordnung, kein fester Wert):

| Messung | Wert | Quelle |
|---|---|---|
| `src/bootstrap` allein, 4 CPUs | 422,4 s | `slice-betrieb-spans-nachweis` ([Plan](../done/slice-betrieb-spans-nachweis.md) §3) |
| `src/bootstrap` im Lauf über alle Pakete, 4 CPUs und 4 GiB, leerer Bau-Cache | 519,6 s und 513,4 s (Lauf gesamt 733 s und 721 s) | Vorproben von [slice-ci-github-actions](../done/slice-ci-github-actions.md) §3 (Zweig, beim Anlegen nicht in `main`) |
| Stufe `race` gesamt auf dem Runner mit 4 Kernen | 954,0 s ([Lauf 46163874945](https://github.com/pt9912/odata-recorder/actions/runs/46163874945)) und 593,9 s ([Lauf 46170747049](https://github.com/pt9912/odata-recorder/actions/runs/46170747049)) | ebenda; das Log nennt **keine** Zeit je Paket |

Die Zeit je Paket fehlt, weil `pruefung race` die Ausgabe von `go test` bei grünem Lauf verwirft und allein `pruefung race: ok` schreibt (`SPEC-122` Nr. 1). Der Abstand zur Zeitgrenze auf dem Runner ist damit unbekannt.

**Übernimmt:** von [slice-ci-github-actions](../done/slice-ci-github-actions.md) (§6, *Paketlaufzeit*): `src/bootstrap` liegt in zwei Vorproben über der Schwelle von 450 s (`SPEC-217` Nr. 5 c), und der Abstand zu den zehn Minuten je Paket auf dem Runner ist unbekannt. Gelesen wird er aus dem Log eines Laufs der CI, sobald die Ausgabe je Paket geliefert ist (§5).

**Übernimmt außerdem** von [slice-gegenproben-eichung](../done/slice-gegenproben-eichung.md) (§6, Nebenbefund der Verifikation; Planner, 2026-11-29): die Aufzählung in `SPEC-102` *Eingaben* führt `tools/katalog/` wie die Prüfsumme in `tools/harness/gegenproben-eingabe.sh` (Architect, 2026-11-29, vor dem Code; die Vertragsdatei ist keine Eingabe der Prüfsumme).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Eine Anhebung der Zeitgrenze (`-timeout`), ein ausgenommenes Paket oder ein ausgelassener Test — Entscheidung des Users vom 2026-11-28 („Zeitgrenze nicht erhöhen“) und `AGENTS.md` §3.6.
- Die Pakete unter dem Detektor nacheinander fahren oder ein größerer Runner — die beiden anderen Wege aus `SPEC-217` Nr. 5 d; der User hat die Beschleunigung oder Aufteilung gewählt. Reicht sie nicht, gilt die Rückführung (§4).
- Ein Fänger mit kleinerer Menge (weniger Wiederholungen, kürzere Prüfgrenze, weniger Fälle), damit ein Test schneller wird — eine Lockerung des Fängers (`AGENTS.md` §3.10 und §3.15).
- Eine weitere Beschleunigung über den gelieferten Stand hinaus, auch mit einer Naht für `export_test.go` — Entscheidung des Users vom 2026-11-29: nachgebessert wird erst, wenn die neue Ausgabe auf dem Runner Enge zeigt (§6, *Offen aus der Umsetzung*).
- Die Laufzeit der übrigen Pakete (in den Vorproben `hexagon/model` rund 224 s, `driven/odata/csdlv2` rund 180 s) — sie liegen unter der Schwelle von 450 s (`SPEC-217` Nr. 5 c); ihre Zeit steht mit der Ausgabe aus diesem Slice in jedem frischen Log.
- Die drei unter Last roten Tests außerhalb von `src/bootstrap` — [slice-test-flackern](../done/slice-test-flackern.md).
- Die Nullprobe des Mutationslaufs und die Modulwurzel — [slice-mutationslauf-modulwurzel](../open/slice-mutationslauf-modulwurzel.md).
- Laufzeit und Eichung von `make gegenproben` — [slice-gegenproben-eichung](../done/slice-gegenproben-eichung.md).
- Eine Änderung am Verhalten des Produkts — der Slice ändert Tests, das Gate-Programm und Verträge. Eine Naht im Produktcode für schnellere Tests ist ausgeschlossen (§6, Frage 5).

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst — die
Gate-Läufe und die fünf Closure-Pflichten darunter zählen nicht mit.

- [x] Ein grüner Lauf von `make test-race`, der die Stufe frisch fährt, nennt je Paket die Laufzeit, in der Form, die `SPEC-122` dann sagt; ein roter Lauf zeigt weiter die ganze Ausgabe von `go test`. Fänger: Tests unter `tools/pruefung/` und ein Fall der Gegenprobe.
- [x] Jedes Paket, das Tests des heutigen `src/bootstrap` trägt, liegt im Lauf über alle Pakete in der Form von `SPEC-217` Nr. 5 c (4 CPUs, 4 GiB, ohne Netz, leerer Bau-Cache) **unter 450 s** (die Marke aus `SPEC-122` Nr. 5; §6, Frage 3), in jedem von drei Läufen nach der Änderung; je Lauf stehen die Zeit jedes dieser Pakete, die Last vor und nach dem Lauf und der Messende in §3. Läufe der Seite „vorher“ verlangt der Punkt nicht, und kein Text des Slice (Plan, Closure, Commit, Bericht) nennt die Änderung einen Gewinn oder Verlust an Laufzeit; die Zahlen von davor stehen allein als Ausgangslage (§1, §3). Wer einen Gewinn nennen will, braucht mehrere Läufe je Seite (`AGENTS.md` §3.10).
- [x] Die Menge der Tests und ihrer Fänger ist unverändert: die Namen aller Tests und Untertests mit ihrem Ergebnis sind vorher und nachher gleich (`SPEC-122` Nr. 11 h), die Tests ziehen unverändert um (Nr. 11 c), die Treiber von `make test-contract` und `make test-security` fahren ihre Tests weiter beim Namen, und für jeden umgezogenen Test, der Dateien liest, ist eine Mutation rot gesehen (Nr. 11 e).
- [x] `make gates` grün; der Report nennt die Stufen aus dem Cache, `test` und `race` liefen frisch.
- [x] Review und Verifikation durchgeführt, Reports unter `docs/reviews/` (kein Self-Review).
- [x] Doku-Update: die Zeile von `make test-race` in `harness/README.md` und der Hilfetext des Ziels, soweit sie nach der Änderung zu wenig oder zu viel sagen.
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register (`../observations/`) fortgeschrieben; keine Beobachtung ist ebenfalls eine Antwort in §7.
- [x] Jedes Risiko aus §6 trägt einen Ausgang.
- [x] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen (nächste Welle-Closure).

## 3. Plan (vor Code)

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8,
nicht die Antwort.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `harness/vertraege/SPEC-122-test-race.md`, `harness/vertraege/SPEC-102-gegenproben.md`, `harness/vertraege/SPEC-217-ci.md`, `spec/spezifikation.md` | update (Architect, vor dem Code); *Stand*-Zeilen „Nicht geliefert“ nimmt der liefernde Commit heraus | Ausgabe ohne Befund samt Randformen; Regeln der Aufteilung; Fall 34; Ablage |
| `harness/vertraege/SPEC-102-gegenproben.md` *Eingaben* | update (Architect, vor dem Code; §6) | der Eintrag `tools/katalog` (§1, *Übernimmt außerdem*); keine Randform des Vertrags dieses Slice |
| `tools/pruefung/main.go`, `tools/pruefung/main_test.go` | update | `pruefung race` reicht die Ausgabe von `go test` bei Exit 0 durch (`SPEC-122` Nr. 1, 10) |
| `tools/gegenproben/faelle.go` (samt Test) | update | Fall 34 verlangt die Zeile des Pakets |
| `src/bootstrap/*_test.go`, neue Verzeichnisse unter `src/bootstrap/`, ggf. ein Hilfspaket dort | move (kein Umbau) | Aufteilung nach `SPEC-122` Nr. 11 |
| `Dockerfile` (Stufe `contract`), `tools/harness/test-contract.sh`, `harness/vertraege/SPEC-042-test-contract.md` | update, **nur wenn `TestVertrag…` wandert** | `SPEC-122` Nr. 11 g; die Stufe `security`, ihr Treiber und `SPEC-041` bleiben |
| `spec/spezifikation.md` (Ort von `absturz_test.go` bei `SPEC-048` und von `TestSnapshotRundlauf` bei `SPEC-129`, Hilfspaket bei `SPEC-049`, Zeile der Historie), Verträge, die einen umgezogenen Pfad nennen | update | beim Umzug neu suchen (`grep -rn 'src/bootstrap' spec harness`, dazu nach den Namen der umgezogenen Tests; `AGENTS.md` §3.9) |
| `src/bootstrap/abnahme/abnahme_neustart_test.go` (`TestAbnahmeKeinSkip`), Paketkommentar in `src/bootstrap/bootstraptest/hilfen.go` | update (Implementer, vor dem Review) | der Fänger liest das Hilfspaket mit (`SPEC-122` Nr. 11 e; Z20) |
| `src/bootstrap/hilfspaket_import_test.go` | neu (Implementer, nach dem Review); update (Implementer, nach der Verifikation) | Fänger zu Z15: Importverbot nach `SPEC-122` Nr. 11 d (*Auftrag nach der Verifikation*, unten) |
| `harness/vertraege/SPEC-122-test-race.md` Nr. 11 d und *Stand*, `harness/vertraege/SPEC-039-architektur-gate.md` Nr. 2 | update (Architect, nach der Verifikation) | Importverbot; der Composition Root ist von `wrong-direction` ausgenommen |
| Paketkommentare in `src/bootstrap/bootstraptest/hilfen.go` und `src/hexagon/ports/support/supporttest/fest.go` | update (Implementer, nach dem Review) | nennen den Fänger; allein Kommentar |
| `.a-check.yml`, `.golangci.yml`, Produktcode unter `src/bootstrap/` | **unverändert** | `SPEC-122` Nr. 11 a, b |
| `harness/README.md`, `harness/mk/go-gates.mk` | update | Zeile und Hilfetext von `make test-race`: Laufzeiten nennt der frisch gefahrene grüne Lauf, aus dem Cache gilt das letzte Ergebnis ohne Zeiten (`SPEC-122` Nr. 6) |

**Reihenfolge der Arbeit:**

1. Die Ausgabe je Paket, als eigener Commit: sie liefert die Messgrundlage und steht damit auch dann, wenn die Aufteilung nicht reicht.
2. Messung vor der Änderung: je Test liegt sie vor (unten), weitere Läufe der Zeit vor der Änderung entfallen (DoD Punkt 2); die Liste der Namen nach `SPEC-122` Nr. 11 h entsteht vor dem ersten Umzug.
3. Aufteilung, dann Nachweis (Nr. 11 h) und Messung nach DoD Punkt 2.

**Messung je Test** (Architect, 2026-11-28, ein Lauf, Stand `f5ea0b74`): `go test -race -count=1 -trimpath -buildvcs=false -json ./src/bootstrap`, allein, Container mit 4 CPUs, `--memory=4g --memory-swap=4g`, ohne Netz, leerer Bau-Cache, unter der Sperre der schweren Läufe; Load Average (1 Minute) 7,8 vor und 3,4 nach dem Lauf, 20 Kerne. Paket **419,4 s**, grün, 387 Testfunktionen nacheinander, kein `SKIP`; Summe der Tests 417,0 s. Je ein Lauf und eine Größenordnung (`AGENTS.md` §3.10).

| Test | s |
|---|---|
| `TestODataCodecVertrag` | 30,5 |
| `TestAnlageAbweichungJeDienst` | 24,7 |
| `TestRestoreGegenRestore` | 13,1 |
| `TestRestoreGegenReset` | 12,6 |
| `TestBuildVersionLeer` | 12,4 |
| `TestAdminTokenPfadformen` | 12,4 |
| `TestAbnahmeIsolation` | 10,8 |
| `TestAdminTokenVerstoss` | 10,4 |
| `TestEtagGleichzeitigSQLite` | 9,5 |
| `TestAdminWegJeModus` | 9,2 |

8 Tests brauchen ab 10 s (zusammen 127 s), 72 zwischen 1 und 10 s (zusammen 247 s). Testdateien ohne Namen aus `export_test.go` tragen zusammen 205 s (133 Tests), die übrigen 212 s (254 Tests), die damit beim Paket bleiben (Nr. 11 b).

**Möglicher Schnitt** (Vorschlag, durch Textsuche, nicht übersetzt; der Implementer wählt): die Abnahme (`abnahme_*`) mit den Dateien, die ihre Hilfen nutzen (`absturz`, `etag_ende_zu_ende`, `if_match_ende_zu_ende`, `prefer_ende_zu_ende`, `vertrag_http`; zusammen rund 98 s), dazu `snapshot_sqlite` (48,9 s) und `odata_codec` (30,5 s), in ein oder zwei Verzeichnisse. Damit blieben rund 240 s allein im Paket; mit dem Verhältnis der Vorproben (rund 1,23 zwischen „alle Pakete“ und „allein“, aus Läufen verschiedener Stände) rund 300 s. `audit_betrieb` bleibt (Hilfen mit `export_test.go`). Kleine Hilfen aus bleibenden Dateien (etwa für Telemetrie und Warten) brauchen nach Nr. 11 d ein Hilfspaket oder eine Kopie.

**Zusage · Fänger** (`AGENTS.md` §3.15; Spalten nach `SPEC-128` Nr. 3; „Nr.“ meint `SPEC-122`; vom Architect vorgegeben, der Implementer führt sie fort und trägt die gesehenen Mutationen ein):

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| Z1 | Bei Exit 0 steht stdout von `go` vollständig und unverändert auf stdout (Nr. 1) | Test in `tools/pruefung/`: der Ersatz für `go` schreibt mehrere Zeilen (`ok`, `?`, eine fremde, mit Tabulatoren); Vergleich des ganzen stdout | stdout verworfen (heutiger Stand); nur Zeilen mit `ok` | andere |
| Z2 | stderr von `go` steht auf stderr, nicht auf stdout (Nr. 1) | derselbe Test, Vergleich des ganzen stderr | stderr verworfen; stderr nach stdout | andere |
| Z3 | `pruefung race: ok` steht hinter der Ausgabe, nichts davor eingefügt (Nr. 1, 10 c) | derselbe Test, ganzer Vergleich; ein Fall ohne Zeilenumbruch am Ende der Ausgabe | die Zeile vor der Ausgabe; ein eingefügter Zeilenumbruch | andere |
| Z4 | leere Ausgabe und ein einzelner Strom sind kein Befund (Nr. 10 a, b) | Fälle: beide leer, nur stdout, nur stderr; je Exit 0 | Exit 1 ohne Zeile des Pakets; stderr bei Exit 0 als Befund | andere |
| Z5 | bei Befund unverändert alles nach stderr, nichts nach stdout (Nr. 1, 10 f) | `TestRaceBefund`, `TestRaceBefundDurchSignal`, dazu der Fall mit leerer Ausgabe | stdout von `go` auch nach stdout; bei leerer Ausgabe Exit 0 | andere |
| Z6 | Argumente mit `-` gehen an `go`, `ok` folgt auch dann; die festen Argumente bleiben, ohne `-timeout` (Nr. 1, 5, 10 d) | `TestRaceMuster` (ganze Aufrufzeile) | ein `-timeout=20m` oder `-v` in den festen Argumenten; ein Argument verschluckt | andere |
| Z7 | das echte `go` schreibt je Paket die Zeile mit Zeit, und `pruefung race` reicht sie durch (Nr. 1) | Fall 34 von `SPEC-102` | die Ausgabe verworfen: Fall 34 rot | andere |
| Z8 | `pruefung test` gibt bei grünem Lauf weiter allein `pruefung test: ok` aus (Nr. 1) | Test in `tools/pruefung/` mit Vergleich des ganzen stdout (fehlt er, kommt er dazu) | `pruefung test` reicht die Ausgabe durch | andere |
| Z9 | ein frischer grüner Lauf der Stufe zeigt je Paket mit Testdatei eine Zeile mit Zeit (Nr. 1, 6, 9) | Beleg: Log von `make test-race` mit `--no-cache-filter race`; Zahl der `ok`-Zeilen gleich der Zahl der Pakete mit Testdatei | ohne dauerhaften Fänger (Nr. 9) | andere |
| Z10 | jedes Paket mit Tests des heutigen `src/bootstrap` liegt unter 450 s (DoD Punkt 2) | drei Läufe in der Form von `SPEC-217` Nr. 5 c, jeder Lauf zählt; Last und Messender | kein Gate (Nr. 9, benanntes Negativ) | andere |
| Z11 | Namen und Ergebnisse aller Tests und Untertests sind vorher und nachher gleich (Nr. 11 h) | Vergleich der zwei Listen | eine Datei beim Umzug ausgelassen: Liste weicht ab | andere |
| Z12 | die Tests ziehen unverändert um (Nr. 11 c) | Review des Diffs mit Umbenennungs-Erkennung je Datei | ohne Test; ein geändertes Orakel fällt allein dem Review auf | andere |
| Z13 | ein umgezogener Test, der Dateien liest, prüft weiter (Nr. 11 e) | je solchem Test eine Mutation, rot gesehen; die Menge nennt der Bericht (`grep` nach `Glob`, `ReadDir`, `WalkDir`, `ParseFile`, `ReadFile` auf Quellen) | `t.Skip` in der umgezogenen Datei, die `TestAbnahmeKeinSkip` am ehesten verliert | andere |
| Z14 | kein Produktcode ändert sich, nichts wird zusätzlich exportiert (Nr. 11 b) | `git diff --stat` über die Nicht-Test-Dateien unter `src/`: allein die Dateien eines Hilfspakets | ein Export in `bootstrap.go`: fällt allein dem Review auf | andere |
| Z15 | keine Produktdatei importiert eines der vier Hilfspakete oder ein Paket in `tests/`, unter `src/` liegt kein symbolischer Link, eine nicht lesbare oder nicht zu parsende Datei ist ein Fehler; eine Hilfe mit Orakel steht einmal (Nr. 11 d; *Gesehen, Fix nach dem Review*; *Gesehen, Verbot nach der Verifikation*) | Import, Link und Fehler: `TestKeinProduktcodeImportiertHilfspaket`, `TestHilfspaketSucheFormen` (Ziele, Formen, Orte und Links erzeugt). Dazu `make a-check` außerhalb des Composition Root. „Steht einmal“: Review | Mutationen am Stand und am Fänger in *Gesehen, Verbot nach der Verifikation* | andere |
| Z16 | die Treiber fahren ihre Tests beim Namen (Nr. 11 g) | `make test-contract`, `make test-security` | wandert `TestVertrag…` und die Stufe baut das alte Verzeichnis: Exit 2 „nicht gefunden“ | andere |
| Z17 | keine Regel von `a-check` und Lint ändert sich (Nr. 11 a) | `make a-check`, `make lint`, Diff der zwei Konfigurationen leer | ein Verzeichnis unter `tests/` statt `src/bootstrap/`: `a-check` rot | andere |
| Z18 | ein umgezogener Test bindet keine feste Adresse und schreibt nichts Geteiltes (Nr. 11 f) | Review; die drei Läufe aus Z10 sind grün | ohne Fänger: ein Zusammenstoß ist nur unter gleichzeitigem Lauf sichtbar | andere |
| Z19 | Texte nachgezogen (`AGENTS.md` §3.9): Zeile und Hilfetext von `make test-race`, umgezogene Pfade, die *Stand*-Zeilen | Review; `make docs-check` für Pfade unter `docs/`, `harness/`, `spec/` | ein alter Pfad unter `src/` bleibt stehen: nur Review | andere |
| Z20 | kein `Skip`, `SkipNow`, `Skipf` und kein `testing.Short` in den Dateien der Abnahme **und** im Hilfspaket (Nr. 11 e; gesehen unten, *Gesehen, Hilfspaket*) | `TestAbnahmeKeinSkip`: zweites Muster `../bootstraptest/*.go` mit Pflichtliste `ablage.go`, `abnahme.go`, `hilfen.go` | (1) `t.(interface{ SkipNow() }).SkipNow()` in `Oeffne` (`abnahme.go`): vor der Änderung grün, danach rot; (2) `testing.Short()` samt Import in `ablage.go`; (3) `Skip` in `TB` und `t.Skip()` in `Must` (`hilfen.go`); (4) das zweite Muster trifft nichts: Pflichtliste rot | andere |

**Maß der Negative:** ohne dauerhaften Fänger nach der Lieferung sind Z9 bis Z14, von Z15 die Hälfte „eine Hilfe mit Orakel steht einmal“, Z18 und Z19; sie hält der Beleg des Slice oder das Review. Grund: sie betreffen den Übergang einmal oder eine Laufzeit, die an Maschine und Last hängt (`SPEC-122` Nr. 9, 11 i).

**Gesehen, Schritt 1** (Implementer, 2026-11-29; je Mutation ein Lauf von `go test -count=1 -run 'Race|TestTest'` in `tools/pruefung/`, Container mit 4 CPUs und 4 GiB ohne Netz; alle deterministisch, ohne Detektor):

| Nr. | Mutation | rot |
|---|---|---|
| Z1 | stdout verworfen; nur Zeilen mit `ok`; leere Zeilen am Ende beschnitten | `TestRaceAusgabeOhneBefund` (die ersten beiden dazu `TestRaceAusgabeMitArgumentenFuerGo`) |
| Z2 | stderr verworfen; stderr nach stdout | `TestRaceAusgabeOhneBefund` |
| Z3 | `pruefung race: ok` vor der Ausgabe; Zeilenumbruch eingefügt | `TestRaceAusgabeOhneBefund`, `TestRaceAusgabeMitArgumentenFuerGo` |
| Z4 | leere Ausgabe ist Befund; stderr bei Exit 0 ist Befund | `TestRaceAusgabeOhneBefund` (die erste dazu `TestRaceOhneBefund`, `TestRaceMuster`, `TestRaceSetztCgo`) |
| Z5 | Befund auch nach stdout; Befund ohne Ausgabe ist Exit 0 | `TestRaceBefund`, `TestRaceBefundDurchSignal`; `TestRaceBefundOhneAusgabe` |
| Z6 | `-timeout=20m` fest; `-v` fest; erstes Argument verschluckt; `ok` fehlt bei Argument mit Strich | `TestRaceMuster`, `TestRaceOhneBefund`, `TestRaceAusgabeMitArgumentenFuerGo` |
| Z7 | Ausgabe verworfen | Fall 34 (`race/ohne-rennen`: Ausgabe nennt `ok  \twegwerf/src/hexagon/sauber\t` nicht); mit der Ausgabe sind die Fälle 34 bis 36 grün |
| Z8 | `pruefung test` reicht die Ausgabe durch | `TestTestGruenGibtAlleinOkAus` |

Die Fälle 34 bis 36 liefen dabei allein, über `fahre(standard(), raceFaelle(), …)` im Image von `RACE_IMAGE`, nicht über die Stufe `gegenproben`; die Stufe fährt der Integrationsschritt.

**Aufteilung, Stand** (Implementer, 2026-11-29): drei Testpakete unter `src/bootstrap/` und ein Hilfspaket; die Dateien zogen im reinen Move-Commit um, Paketklausel, Hilfen, Stufe `contract`, Treiber, [SPEC-042](../../../../harness/vertraege/SPEC-042-test-contract.md) und die Pfade der Spezifikation folgen im Commit darauf (`AGENTS.md` §3.3; `SPEC-122` Nr. 11 g, §6).

| Verzeichnis | Dateien |
|---|---|
| `src/bootstrap/abnahme/` | `abnahme_*`, `absturz`, `etag_ende_zu_ende`, `if_match_ende_zu_ende`, `prefer_ende_zu_ende`, `vertrag_http` (je `_test.go`) |
| `src/bootstrap/ablage/` | `snapshot_sqlite`, `workspace_sqlite` |
| `src/bootstrap/codecvertrag/` | `odata_codec` |
| `src/bootstrap/bootstraptest/` | Hilfspaket (`SPEC-122` Nr. 11 d): Datei-Aufbau der Ablage, Fixtures der Snapshots, Ausgangsdaten und Aufbau der Abnahme |

Die Tests in `abnahme/` und `ablage/` nennen die Hilfen weiter unter den alten Namen (`abOeffne`, `wsNeueDatei`, …), die an das Hilfspaket weiterreichen; ebenso `src/bootstrap/bootstraptest_hilfen_test.go` für die Dateien, die bleiben. Von den Testrümpfen ändert sich allein der von `TestAbnahmeKeinSkip` (zweites Muster über das Hilfspaket mit Pflichtliste, `SPEC-122` Nr. 11 c und e); in den Hilfen ändern sich die Felder von `wsEntity` (`set`, `key`, `payload` zu `Set`, `Key`, `Payload`) und zwei Literale, die dadurch Schlüssel nennen (`go vet` `composites`). Neu kopiert ist allein `telemetrieFuerTest` (eine Zeile, prüft nichts).

**Gesehen, Aufteilung** (Implementer, 2026-11-29; Container mit 4 CPUs und 4 GiB ohne Netz, ohne Detektor, je ein Lauf, deterministisch):

| Nr. | Mutation oder Probe | Ergebnis |
|---|---|---|
| Z11 | Namen aller Tests und Untertests mit Ergebnis vorher (`5d17f4f5`) und nachher | 1461 Namen, alle `pass`, kein `SKIP`, ohne Unterschied; kein Name wechselt je Lauf. Ohne das Paket `ablage` fehlen 22 Zeilen im Vergleich |
| Z13 | `t.Skip` in `abnahme/abnahme_etag_test.go` (die Datei, die `TestAbnahmeKeinSkip` nicht in der Pflichtliste führt) | `TestAbnahmeKeinSkip` rot (`abnahme_etag_test.go: [Skip]`) |
| Z13 | `testing.Short` und `SkipNow` in `abOeffne` der `abnahme_aufbau_test.go` | `TestAbnahmeKeinSkip` rot |
| Z13 | `t.Skip` in `bootstraptest.Oeffne` (Aufbau, der aus der gelesenen Menge herausgezogen ist) | Bau scheitert: `t.Skip undefined (type TB has no field or method Skip)` |
| Z13 | fremde Datei in der Blob-Ablage beim Aufbau (`TestAbsturz` liest sie) | `TestAbsturz` rot (`Ablage: Datei ohne Referenz fremd`); ohne Mutation grün |
| Z13 | Fixture im Hilfspaket: `MetadataHash` gleich der Referenz | `TestWsFixtureFelderVerschieden` rot |
| Z15 | ein Driven Adapter importiert `bootstraptest` | `a-check` rot (`tech-leak`) |
| Z17 | das Verzeichnis `ablage` unter `tests/` | `a-check` rot (`wrong-direction`); `.a-check.yml` und `.golangci.yml` ohne Diff, `make lint` und `make a-check` ohne Befund |
| Z14 | `git status`/`git diff` der Nicht-Test-Dateien unter `src/` | neu allein `src/bootstrap/bootstraptest/`; keine Änderung am Produktcode, kein Export |
| Z16 | die Stufe `contract` baut `src/bootstrap/` statt `src/bootstrap/abnahme/` (Wegwerfkopie) | `test-contract: Test TestVertragMatrix nicht gefunden (/out/abnahme.test)`, Exit 2; die echten Läufe von `make test-contract` und `make test-security` stehen in `make gates` |

Von den umgezogenen Tests liest allein `TestAbnahmeKeinSkip` Quellen relativ zum Arbeitsverzeichnis (`grep` nach `Glob`, `ReadDir`, `WalkDir`, `ParseFile`, `ReadFile`, `testdata`; `TestAbsturz` liest Dateien unter `t.TempDir`, `outboundtest` bettet `testdata` ein). Er liest `abnahme_*_test.go` und jede Datei `*.go` in `src/bootstrap/bootstraptest/`; ein Unterverzeichnis des Hilfspakets liest er nicht (es gibt keines).

**Gesehen, Hilfspaket** (Z20; Implementer, 2026-11-29; Container mit 4 CPUs und 4 GiB ohne Netz, ohne Detektor; je Mutation ein Lauf von `go test -count=1 -run '^TestAbnahmeKeinSkip$' ./src/bootstrap/abnahme/` in frischer Kopie, deterministisch, unter der Sperre der schweren Läufe; ohne Mutation grün. *vorher* ist der Test ohne das zweite Muster, `1d1ef8ac`; „—“ heißt nicht gefahren):

| Mutation | vorher | nachher |
|---|---|---|
| (1) `t.(interface{ SkipNow() }).SkipNow()` in `Oeffne` (`abnahme.go`) | grün | rot `../bootstraptest/abnahme.go: [SkipNow]` |
| (2) `testing.Short()` samt Import in `ablage.go` | grün | rot `../bootstraptest/ablage.go: [testing.Short]` |
| (3) `Skip` in `TB` und `t.Skip()` in `Must` (`hilfen.go`) | grün | rot `../bootstraptest/hilfen.go: [Skip]` |
| (4) zweites Muster `../bootstraptest/*.gox` | — | rot, je Datei der Pflichtliste eine Zeile `fehlt` |
| je eine Datei der Pflichtliste umbenannt (3 Läufe) | grün (`hilfen.go`) | rot, genannt ist allein die fehlende Datei |
| zweites Muster verengt auf `a*.go` | — | rot (`hilfen.go fehlt`) |
| Datei {`ablage.go`, `abnahme.go`, `hilfen.go`} × Form {`Skip`, `SkipNow`, `Skipf` je über eine Typzusicherung, `testing.Short`} (12 Läufe) | grün (2 davon gefahren) | 12 von 12 rot, je mit Datei und Form |
| neue Datei `neu.go` mit `Skipf` als Methodenwert; neue Datei `neu_test.go` mit `SkipNow` | grün (`neu.go`) | beide rot |
| `t.Skip` in `abnahme/abnahme_etag_test.go` (erstes Muster) | — | rot |
| `testing` als `tt` importiert, `tt.Short()` in `ablage.go` | — | **grün**, nicht gefangen (§6) |
| Punkt-Import von `testing` in `ablage.go` | — | der Bau scheitert (`TB` doppelt erklärt) |

**Gesehen, Fix nach dem Review** (Befunde F-1 und F-2 von `2026-11-29-slice-race-laufzeit-review`; Implementer, 2026-11-29; Container mit 4 CPUs und 4 GiB ohne Netz, ohne Detektor, unter der Sperre der schweren Läufe; je Mutation ein Lauf von `go test -count=1 -run '^(TestKeinProduktcodeImportiertHilfspaket|TestHilfspaketSucheFormen)$' ./src/bootstrap/` in frischer Kopie, deterministisch; ohne Mutation grün). Die zwei Tests kommen ohne Untertests zur Menge der Tests hinzu; die Liste nach Z11 gilt für den Umzug. Die Zeiten unter *Gemessen nach der Aufteilung* stammen von einem Stand ohne sie.

Die Tabellen und Zahlen dieses Abschnitts gelten für den Stand `baa87df7` mit zwei Hilfspaketen; Menge und Fänger von heute stehen unter *Gesehen, Verbot nach der Verifikation*. Menge dort: Importe eines Hilfspakets in einer Produktdatei, das ist jede Datei `*.go` unter `src/` ohne die Endung `_test.go` außerhalb der zwei Hilfspakete, erzeugt über einem Baum im Speicher und gezählt:

| Achse | Elemente | Zahl |
|---|---|---|
| Paket | `bootstraptest`, `supporttest`, je ein Paket darunter | 4 |
| Importform | ohne Namen, Alias, Blank, Punkt, Raw-String, Gruppe über Zeilen, Gruppe in einer Zeile, zweite Deklaration | 8 |
| Ort mit Fund | Tiefe 0 bis 6; Nachbarverzeichnisse mit demselben Anfang; ein Pfad, der ein Hilfspaket in der Mitte trägt; `test` im Namen; `_windows.go`; jeder zweite Ort mit einer Build-Bedingung, die kein Bau setzt | 11 |
| Ort ohne Fund | `_test.go` (2), in den Hilfspaketen und darunter (4) | 6 |
| Importpfad ohne Fund | Nachbarn der zwei Pfade, `tlstest`, fremdes Modul, `testing`; dazu eine Datei mit den Pfaden in Kommentar und Literal | 7 + 1 |

Funde: 4 × 8 × 11 = 352 (im Test gezählt); ohne Fund: 192 an den Orten ohne Fund und 56 + 1 an Pfaden. Pflicht-Treffermenge am Stand (`TestKeinProduktcodeImportiertHilfspaket`): sieben Produktdateien je Schicht in der Prüfmenge, dazu gesehen die Importe von `supporttest` in `bootstraptest/abnahme.go` und von `bootstraptest` in `bootstraptest_hilfen_test.go`.

| Mutation am Stand (neue Datei, außer 2) | Ergebnis |
|---|---|
| (1) Blank-Import `bootstraptest` in `src/bootstrap/` (R1 des Reports) | rot |
| (2) derselbe in `bootstrap.go` selbst | rot; `go list -deps ./src/bootstrap/main` nennt dann beide Hilfspakete, ohne Mutation keines |
| (3) Blank `supporttest` in `src/bootstrap/`; (4) Blank `bootstraptest` und (5) Alias `supporttest` in `src/bootstrap/main/` | rot |
| (6) Blank `supporttest` im Driving Adapter `cli`; (7) Punkt-Import in `services/record/capture` | rot |
| (8) Alias `supporttest` in `model` unter einer Build-Bedingung; (9) Paket unter `bootstraptest` in einer `_windows.go` von `adapters/driven/sqlite` | rot |
| (10) `supporttest` als Gruppe in einer Zeile in `outboundtest`; (11) Raw-String `bootstraptest` in `src/bootstrap/` | rot |
| (12) Gegenprobe: eine Testdatei importiert beide | grün |

| Mutation am Fänger (je ein Lauf) | rot |
|---|---|
| keine Rekursion; `adapters` ausgelassen; keine Datei trifft; Wurzel `.` statt `..` | `TestKeinProduktcodeImportiertHilfspaket` (Pflichtdatei fehlt; die ersten drei dazu `TestHilfspaketSucheFormen`) |
| Importpfad von `src/` falsch; Pfad eines der zwei Hilfspakete verschrieben (2); keine Pakete darunter; nur der erste Import | `TestKeinProduktcodeImportiertHilfspaket` (die erste allein, die übrigen dazu `TestHilfspaketSucheFormen`) |
| Ausnahme ohne `/`; Ausnahme per Teilstring des Pfads; Ausnahme für `test` im Namen; Build-Bedingung übersprungen; `_windows.go` übersprungen; Blank-, benannte, Punkt-Importe je übergangen; Raw-String nicht entquotet; Importpfad per Teilstring; eine Importform weniger; Funde verworfen | `TestHilfspaketSucheFormen` |
| Testdateien nicht ausgenommen; Hilfspakete nicht ausgenommen | beide |

**Auftrag nach der Verifikation** (Architect, 2026-11-29; `SPEC-122` Nr. 11 d, *Importverbot*; geliefert, *Gesehen, Verbot nach der Verifikation*). Geändert wird allein der Test `hilfspaket_import_test.go` samt Kommentar; Produktcode, `.a-check.yml` und `.golangci.yml` bleiben. Der liefernde Commit nimmt die Zeile „Nicht geliefert“ aus *Stand* von `SPEC-122`, zieht Z15 nach und trägt das Gesehene samt der neuen Menge und ihrer Zahl hier ein. Die Auflage A1 der Verifikation (`2026-11-29-slice-race-laufzeit-verifikation`) liegt in derselben Datei und gehört dazu.

- *Erwartungen, die sich mit dem Vertrag drehen:* `tlstest` ist jetzt Hilfspaket, nicht mehr Nachbar ohne Fund; an seine Stelle treten Nachbarn wie `tlstestx` und `outboundtestx`. Die Importpfade nach `tests/` schreibt `TestHilfspaketSucheFormen` als eigenes Literal, nicht aus einer Konstante des Fängers: am Stand gibt es keinen Pflicht-Treffer für `tests/`.
- *Mutationen am Stand* (Wegwerfkopie, je rot aus dem benannten Grund): (1) ein neues Paket in `tests/`, das `bootstraptest` importiert, als Zwischenglied im Composition Root (V6); (2) ein vorhandenes Paket in `tests/` importiert in `src/bootstrap/main/` und in einem Driving Adapter; (3) ein symbolisches Verzeichnis `src/bootstrap/verlinkt` auf ein Paket in `tests/` (V5); (4) ein symbolischer Link auf eine Datei (V4) und einer ins Leere ohne Endung `.go`; (5) `outboundtest` in einem Dienst und `tlstest` in einem Adapter importiert. Gegenprobe grün: eine `_test.go` unter `src/` importiert ein Paket in `tests/`.
- *Mutationen am Fänger* (je rot): Verbot für `tests/` gestrichen; Präfix verschrieben; das Paket `tests` selbst nicht erfasst; Link-Bedingung gestrichen; nur Links mit Endung `.go`; nur Links auf Verzeichnisse; `tlstest` oder `outboundtest` aus der Liste gestrichen; aus A1 Ausnahme für die Endung `test.go` (K1), für jeden Pfad mit `_test` (K2), `testdata` und `_*` übersprungen (K6).
- *Einmal durch die Kette des Baus:* Mutation (3) in der Wegwerfkopie durch die Stufe `test`, nicht allein mit `go test`: dass der Link in der Kopie des Docker-Baus als Link ankommt, ist nicht gemessen. Kommt er nicht als Link an, hält der Implementer an und gibt das zurück (`AGENTS.md` §3.12).

**Gesehen, Verbot nach der Verifikation** (Z15, Auflage A1; Implementer, 2026-11-29, Stand: Merge `6e24e46c` samt dem Test dieses Commits). Der Test liest je Datei die ganze Quelle (bis dahin allein bis zu den Importen), damit „nicht zu parsen“ auch einen Rumpf und einen Import hinter einer Deklaration trifft; jeder Link der erzeugten Menge steht in einem eigenen Baum, damit eine Mutation am fehlenden Fund rot wird und nicht allein am Lesen des Links. Menge, über Bäume im Speicher erzeugt:

| Achse | Elemente | Zahl |
|---|---|---|
| Ziel | je Hilfspaket es selbst und eines darunter (8); `tests`, `tests/e2e`, `tests/e2e/fixture` | 11 |
| Importform | ohne Namen, Alias, Blank, Punkt, Raw-String, Gruppe über Zeilen, Gruppe in einer Zeile, zweite Deklaration | 8 |
| Ort mit Fund | die 11 des Abschnitts darüber; Nachbarn `tlstestx`, `outboundtestx`, `ports/outbound`; Endung `test.go`, `_test_x.go`, `_TEST.go`; Verzeichnis `x_test`, `testdata`, `_*`, `.*`; Datei `_a.go` | 22 |
| Ort ohne Fund | `_test.go` (4, auch unter `testdata` und `_*`), in den vier Hilfspaketen und darunter (8) | 12 |
| Importpfad ohne Fund | Nachbarn der Pfade, `src/tests`, Pfade ohne Modulwurzel oder ohne `src/`, fremde Module, `testing`; dazu eine Datei mit den Pfaden in Kommentar und Literal | 18 + 1 |
| Link | Name (`l.go`, `l_test.go`, `l`, `l.txt`) × Ort (Wurzel, Schicht, Tiefe 6, zwei Hilfspakete, `testdata`, `_*`) × Ziel (Datei, Verzeichnis, nichts, außerhalb der Wurzel, absolut) | 4 × 7 × 5 = 140 |
| Fehler | ohne Paketklausel, Importblock offen, Rumpf offen, Import hinter einer Deklaration; Datei und Verzeichnis nicht lesbar | 4 + 2 |

Funde aus Importen 11 × 8 × 22 = 1936, aus Links 140 (beide im Test gezählt); ohne Fund 1056 an den Orten und 145 an Pfaden. Pflicht-Treffer am Stand: je Hilfspaket ein vorhandener Import, dazu die sieben Produktdateien; für `tests/` und für einen Link gibt es am Stand keinen.

Läufe: Container mit 4 CPUs und 4 GiB ohne Netz, ohne Detektor, unter der Sperre der schweren Läufe; je Mutation ein Lauf von `go test -count=1 -run '^(TestKeinProduktcodeImportiertHilfspaket|TestHilfspaketSucheFormen)$' ./src/bootstrap/` in frischer Kopie, deterministisch. Ohne Mutation grün, und `go list -deps ./src/bootstrap/main` nennt dann nichts aus `tests/` und kein Hilfspaket. *Kein* steht für `TestKeinProduktcodeImportiertHilfspaket`, *Formen* für `TestHilfspaketSucheFormen`.

| Zusage | Mutation am Stand | Ergebnis |
|---|---|---|
| kein Import nach `tests/` | (1) neues Paket in `tests/`, das `bootstraptest` importiert, als Zwischenglied im Composition Root (V6); (2) `tests/e2e/fixture` in `src/bootstrap/main/` und in `cli` | *Kein* rot, `importiert tests/…`; das Binary trägt die Pakete |
| kein symbolischer Link | (3) Verzeichnis `src/bootstrap/verlinkt` auf ein Paket in `tests/`, mit Import (V5) und ohne; (4) Link auf eine Datei in `main/` (V4); Link ins Leere ohne Endung `.go` | *Kein* rot, `ist ein symbolischer Link`; bei V4 und V5 trägt das Binary die Pakete |
| vier Hilfspakete | (5) `outboundtest` im Dienst `capture`, `tlstest` im Adapter `sqlite` | *Kein* rot |
| Testdateien und Hilfspakete frei | Gegenproben: `_test.go` unter `src/` importiert `tests/e2e/fixture`; `tlstest.go` importiert `supporttest` (V8) | grün |
| weitere, eigene | `testdata/` unter `cli` importiert `tests/`; Link mit Endung `_test.go` in `tlstest`; absoluter Link in `model`; nicht zu parsender Rumpf unter ungesetzter Build-Bedingung | *Kein* rot, die letzte am Fehler des Parsers |
| aus der Tabelle darüber | (1), (3), (6), (8), (9), (11) | *Kein* rot |

| Zusage | Mutation am Fänger | Ergebnis |
|---|---|---|
| `tests/` | Verbot gestrichen; Präfix `test`; Paket `tests` selbst nicht erfasst | *Formen* rot (528, 536, 176 Meldungen) |
| Link | Bedingung gestrichen; nur Links mit Endung `.go`; nur Links auf Verzeichnisse; Links allein an Produktpfaden | *Formen* rot (140, 70, 112, 65 Meldungen) |
| Liste der Hilfspakete | je eines der vier gestrichen | beide rot |
| Grenze Verzeichnis | allein darunter; allein es selbst; Teilstring | beide, beide, *Formen* rot |
| Modulwurzel und `src/` | nicht verlangt (je eine); Importpfad der Wurzel falsch | *Formen*, *Formen*, beide rot |
| Grenze `_test.go` (A1) | Ausnahme für die Endung `test.go` (K1); für jeden Pfad mit `_test` (K2); ohne Groß- und Kleinschreibung | *Formen* rot |
| jedes Verzeichnis, jede Datei (A1) | `testdata` und `_*` übersprungen (K6), je auch allein; `.*`-Verzeichnisse übersprungen; Dateien mit `_` am Anfang übergangen | *Formen* rot |
| Fehler | Parser allein bis zu den Importen; Syntaxfehler, Lesefehler der Datei, Fehler des Verzeichnisses je übergangen | *Formen* rot |
| Prüfmenge | Wurzel `.` statt `..`; `adapters` ausgelassen; keine Rekursion | *Kein* rot, die zwei letzten dazu *Formen* |
| aus dem Abschnitt darüber | Testdateien oder Hilfspakete nicht ausgenommen; Funde verworfen; Build-Bedingung übersprungen; nur der erste Import | rot |

*Durch die Kette des Baus* (ein Lauf, Wegwerfkopie des Arbeitsbaums, 2026-11-29): Mutation (3) mit Import durch `docker build --target test`: die Stufe `source` führt den Link als Link (`verlinkt -> ../../tests/e2e/fixture`), `pruefung test` lief frisch und ist rot, einziger Befund `bootstrap/verlinkt ist ein symbolischer Link`. Ein Link auf eine Datei und ein Link ins Leere kommen in der Stufe `source` ebenfalls als Link an (gelistet, ohne Testlauf).

**Gemessen nach der Aufteilung** (DoD Punkt 2, Z9, Z10; Messender der Implementer, 2026-11-29, Stand `7e136fa6`, ohne Änderung unter `src/`, `tests/`, `tools/`): ein Container aus dem Image von `RACE_IMAGE` mit den Modulen der Stufe `deps`, `--cpus=4 --memory=4g --memory-swap=4g --network none`, `go.mod`, `go.sum`, `src/`, `tests/` aus dem Arbeitsbaum kopiert (kein eingebackenes `src/`), `GOCACHE` leer, `pruefung race` über alle Pakete, je Lauf unter der Sperre; 20 Kerne; Last als Load Average (1 Minute) vor und nach dem Lauf. Je Lauf Exit 0, `oom_kill` 0, `pruefung race: ok`, 44 Zeilen `ok` mit Zeit bei 44 Verzeichnissen mit Testdatei, 4 Zeilen `[no test files]`.

| | Lauf 1 | Lauf 2 | Lauf 3 |
|---|---|---|---|
| `src/bootstrap` | **383,0 s** | **377,6 s** | **402,1 s** |
| `src/bootstrap/abnahme` | 159,4 s | 159,2 s | 168,9 s |
| `src/bootstrap/ablage` | 72,0 s | 70,1 s | 71,7 s |
| `src/bootstrap/codecvertrag` | 49,5 s | 45,9 s | 59,4 s |
| Lauf gesamt | 611 s | 605 s | 670 s |
| Last vor / nach | 5,89 / 5,54 | 5,22 / 4,35 | 5,92 / 6,85 |
| fremde Container (laufend) vor dem Lauf | 6 | 6 | 7 |

**Gegen DoD Punkt 2:** jedes Paket mit Tests des heutigen `src/bootstrap` liegt in jedem der drei Läufe unter 450 s; das längste ist `src/bootstrap` (383,0 s, 377,6 s, 402,1 s). Unter 350 s, dem Wert, mit dem der Slice begann (§6, Frage 3), liegt `src/bootstrap` in keinem Lauf, und ein weiterer Schnitt nach `SPEC-122` Nr. 11 bringt ihn nicht dorthin: 102 Testfunktionen, die in `src/bootstrap` bleiben, hängen über keinen Namen an `export_test.go` (Auswertung über die Aufrufe je Testfunktion), und sie brauchen zusammen 1,5 s (ohne Detektor, ein Lauf); jede andere braucht einen Namen aus `export_test.go`, selbst oder über eine Hilfe, und bleibt (Nr. 11 b).

**Leser der geänderten Ausgabe und des Pakets** (Planner, 2026-11-28, `grep` über `tests/`, `src/`, `harness/vertraege/`, dazu `tools/`, `Dockerfile` und die Konfigurationen; `plan-welle`, seit welle-betrieb). Beim Start neu gesucht (Planner, 2026-11-29, `cc08350f`): dieselben Leser, kein neuer für die Ausgabe. `src/bootstrap/` ist seit dem Stand der Messung (`f5ea0b74`) unverändert (387 Testfunktionen). Mit Dateiname nennen ein Test des Pakets: `SPEC-041` (`admin_sicherheit_test.go`, bleibt nach Nr. 11 b), `SPEC-042` (`vertrag_http_test.go`, `abnahme_*_test.go`) und die Spezifikation bei `SPEC-048` (`absturz_test.go`).

- *Ausgabe `pruefung race`:* `tools/pruefung/main_test.go` (`TestRaceOhneBefund` und die Tabelle der Ausgänge verlangen `pruefung race: ok`), `tools/gegenproben/faelle.go` (Fall `race/ohne-rennen`, `WantText`), `SPEC-122` Nr. 1, `SPEC-102` (Fälle 34 bis 36), `SPEC-217` (Vorprobe, Beleg eines Laufs). Unter `tests/` und `src/` liest kein Treffer die Ausgabe; die Fundstellen dort nennen `make test-race` als Fänger.
- *Paket `src/bootstrap` und seine Testnamen:* `Dockerfile` (`go test -c ./src/bootstrap` in zwei Stufen), `tools/harness/test-contract.sh` und `tools/harness/test-security.sh` (rufen `bootstrap.test` mit Testnamen), `SPEC-041`, `SPEC-042` und weitere Verträge, die `src/bootstrap` nennen (`grep -rl 'src/bootstrap' harness/vertraege`), die Spezifikation (10 Zeilen mit dem Pfad), `.a-check.yml`, `.golangci.yml`, `tools/katalog/quellen.go` (liest `konfig*.go`, keine Tests), die Fänger-Spalten geschlossener Pläne (bleiben stehen).

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`), alle Bedingungen:

1. [slice-ci-github-actions](../done/slice-ci-github-actions.md) liegt in `done/` und ist in `main` (er gibt damit die Gate-Kette frei, Nr. 7 der [Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln)), und sein Lauf auf dem Runner ist die Umgebung, in der die neue Ausgabe gelesen wird.
2. Die Fragen aus §6 sind beantwortet, `SPEC-122` und `SPEC-102` sind auf `main` geändert, das Raster hat keine offene Zelle (`AGENTS.md` §3.12, §3.16).
3. **Die Eichung zuerst:** [slice-gegenproben-eichung](../done/slice-gegenproben-eichung.md) liegt in `done/` und ist in `main`, und `harness/gegenproben.stempel` ist nach dem grünen Lauf committet (Entscheidung des Users vom 2026-11-29, [welle-betrieb](../welle-betrieb.md) §4; der Lauf nach seiner Entscheidung vom 2026-11-28 wurde ohne Fallergebnis abgebrochen). Der Planner trägt beim Start Stand, Ergebnis und Last dieses Laufs hier ein. **Stand** (Planner, 2026-11-29): Lauf auf `37a793e0` grün und gültig, 236 Fälle, 0 rot, 215 s, Last (1 Minute) 9,43 vor und 18,49 nach dem Lauf bei 20 Kernen, Stempel `d5b7dae7`; erfüllt, sobald die Closure jenes Slice in `main` liegt. Der Slice ändert Eingaben der Prüfsumme; der Lauf seines Integrationsschritts wird gemessen (Nr. 5 der [Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln)).
4. Kein anderer Slice in `in-progress/` ändert Tests in `src/bootstrap/` (Vergleich der Pfade beim Start).

**Start geprüft** (Planner, 2026-11-29, `main` bei `cc08350f`): 1. erfüllt, [slice-ci-github-actions](../done/slice-ci-github-actions.md) liegt in `done/`. 2. erfüllt: die sieben Fragen tragen einen Ausgang, der Vertrag liegt als `17669e3c` auf `main`, keine Zelle des Rasters ist leer. 3. erfüllt: die Closure der Eichung liegt in `main` (`cc08350f`), der Stempel ist `d5b7dae7`, und seither hat sich keine Eingabe der Prüfsumme geändert. 4. erfüllt: `in-progress/` führt keinen Slice und es besteht kein zweiter Arbeitsbaum; der Zweig `adr-gate-laufzeit` (pausierter Versuch, ein Fragment unter `harness/mk/`) berührt `src/bootstrap/` nicht.

**Größe und Block** (Planner, 2026-11-28, vor dem Code): **kein Block** der Größenmarke; `make groessenmarke` misst diesen Plan nicht. Grund ist die Geltungsgrenze in `SPEC-128` Nr. 2: von den 19 Zeilen der Tabelle in §3 tragen 8 einen Test mit Code oder einen Fall der Gegenprobe als Fänger (Z1 bis Z8), 11 einen Lauf von Hand, die Ausgabe eines Gates oder das Review (Z9 bis Z19). Die Fänger sind damit überwiegend keine Tests mit Code; der Slice liefert keinen Messpunkt. Hinzu kommt, ohne eigenes Gewicht: die Messung fährt mit `--no-renames` und zählte jede umgezogene Zeile als Löschung und Einfügung (mehrere tausend), sagte also über die Größe der Arbeit nichts. Zur Einschätzung der Größe bleibt die Rechnung des Architect: *a* = 0, *b* = 19, *f* = 0, *p* rund 15 (Gate-Programm), *S* = 1535, nach `SPEC-128` Nr. 1 wäre die Marke 2100, **unter der Schnittgrenze**; vor dem Code wird nicht geschnitten. Ein Schnitt beim Handoff ist nicht vorab benannt, da ohne Block keine Marke reißt (`AGENTS.md` §3.14). Schritt 1 (die Ausgabe je Paket, `tools/`) ist eigener Commit und für sich lieferbar; darauf baut die erste Rückführung.

**Rückführungen — vorab benannt:**

- `in-progress` → `next` (zu groß): die Aufteilung zieht Treiber und Verträge von `test-contract` oder `test-security` mit und der Slice trägt mehr als einen davon. Dann wird die Ausgabe je Paket (Schritt 1) allein geliefert, und die Aufteilung wird ein eigener Slice.
- `in-progress` → `open` (blockiert): kein Schnitt nach `SPEC-122` Nr. 11 erreicht den Wert aus DoD Punkt 2, ohne einen Fänger zu verkleinern. Dann geht die Frage mit den Zahlen an den User (`SPEC-217` Nr. 5 d, die beiden anderen Wege); die Zeitgrenze bleibt. **Stand** (Planner, 2026-11-29): für den früheren Wert von 350 s traf die Bedingung zu; der User hat gegen das Zurücklegen entschieden und den Wert geändert (§6, *Offen aus der Umsetzung*). Mit 450 s trifft sie nicht zu; sie gilt weiter, falls eine Messung am gemergten Stand diesen Wert nicht hält.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

DoD vollständig, Review und Verifikation bestanden, `make gates` grün im Hauptbaum nach dem Merge, Closure-Notiz in §7 mit Lerneintrag.
Nach dem nächsten Push auf Anweisung des Users liest der Integrationsschritt den Lauf der CI (Nr. 5 der [Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln)) und trägt die Zeit der längsten Pakete mit Adresse des Laufs in §7 ein; wird vor der Closure nicht gepusht, steht das als benanntes Negativ mit Adresse in §6.
`harness/gegenproben.stempel` ist danach veraltet (`tools/` und `src/` sind Eingabe); ihn schreibt der Integrationsschritt (Nr. 2 der Übergangsregeln).

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang.

### Fragen an den Architect (beantwortet vor dem Start; Architect, 2026-11-28)

Kein Bezug einer Entscheidung ändert sich, und es entsteht keine ADR (Frage 7). „Nr.“ meint `SPEC-122`.

1. **Form der Ausgabe.** — **Ausgang:** entfallen: entschieden (Nr. 1 und 10): bei Exit 0 die ganze Ausgabe von `go test`, unverändert und je Strom auf demselben Strom, danach `pruefung race: ok`; kein Filter, kein eigener Leser. Bei einem grünen Paket sind das die Zeilen je Paket mit Zeit, ein Paket ohne Testdatei mit `[no test files]` ohne Zeit (gemessen, Nr. 10). Eine Reihenfolge zwischen den Strömen ist nicht zugesagt.
2. **`make test`.** — **Ausgang:** entfallen: entschieden (Nr. 1): `pruefung test` bleibt unverändert.
3. **Zielwert und Messform.** — **Ausgang:** entfallen: entschieden: Abnahme dieses Slice ist **unter 450 s** je Paket mit Tests des heutigen `src/bootstrap`, in der Form von `SPEC-217` Nr. 5 c, jeder von drei Läufen (Entscheidung des Users vom 2026-11-29, unten unter *Offen aus der Umsetzung*). 450 s ist die dauerhafte Marke im Vertrag: mehr in einer Zeile ist ein Befund an den Planner, kein Rot (Nr. 5, 9). Der Architect hatte vor dem Start 350 s gesetzt: die Stufe `race` brauchte auf dem Runner bis zum 1,32-fachen der Vorprobe (954,0 s gegen 721 s, verschiedene Stände), 350 s ergaben damit rund 460 s von 600 s, und das Paket wächst mit jedem Slice. Ein Faktor je Paket ist daraus nicht belegt; die erste Zahl vom Runner liefert die neue Ausgabe.
4. **Zulässige Mittel.** — **Ausgang:** entfallen: entschieden (Nr. 11): allein die **Aufteilung** in Verzeichnisse unter `src/bootstrap/`, mit unverändert umziehenden Tests. Ausgeschlossen: `t.Parallel`, neu geteilte Fixtures, geänderte Fristen oder Wartezeiten, Verzeichnisse unter `tests/`, jede Änderung an `.a-check.yml` und `.golangci.yml`. Dateien mit Namen aus `export_test.go` bleiben, damit auch `TestSicherheit…`; `TestVertrag…` darf mit der Abnahme wandern, dann ziehen Stufe `contract`, ihr Treiber und `SPEC-042` mit (Nr. 11 g). Die Rückführung „zu groß“ (§4) trifft das nicht: es ist einer der beiden Treiber.
5. **Naht im Produktcode.** — **Ausgang:** entfallen: entschieden (Nr. 11 b): keine. Die Zeit liegt in der Zahl der Tests, nicht in Wartezeiten (Messung in §3); eine Naht brächte wenig und berührte Verträge des Produkts.
6. **Nachweis.** — **Ausgang:** entfallen: entschieden (Nr. 11 e und h): die Namen aller Tests **und Untertests** mit Ergebnis vorher und nachher gleich, ohne neues `SKIP`, dazu je umgezogenem Test, der Dateien liest, eine rot gesehene Mutation. Keine Abdeckung: die Tests ziehen unverändert um, und ein Muster, das nach dem Umzug weniger trifft, zeigt die Liste der Untertests oder die Mutation. Da kein Aufbau geändert wird, entfällt die Mutation je geändertem Aufbau aus DoD Punkt 3.
7. **ADR.** — **Ausgang:** entfallen: entschieden: keine. [ADR-0007](../../adr/0007-race-detektor-im-gate.md) gilt unverändert, ihr Re-Evaluierungs-Trigger ist nicht eingetreten, keine Schwelle ändert sich, und die Regeln stehen in `SPEC-122` (`AGENTS.md` §3.8).

**An den Planner zurück** (`AGENTS.md` §3.13):

- DoD Punkt 2 verlangte drei Läufe je Seite. Die Abnahme ist ein absoluter Wert und kein Gewinn; für „vorher“ liegen zwei Vorproben und die Messung in §3 vor. Vorschlag: drei Läufe allein „nachher“. — **Ausgang:** entfallen: entschieden (Planner, 2026-11-28): angenommen, DoD Punkt 2 so gefasst. `AGENTS.md` §3.10 verlangt mehrere Läufe je Seite für eine Laufzeit, die als Gewinn oder Verlust steht; der Slice nennt keinen, und die Abnahme liest allein den Stand nach der Änderung. Einen Vergleich je Paket gäbe es ohnehin nicht (die neuen Pakete gibt es vorher nicht, die Summe der Zeit sinkt nicht, `SPEC-122` Nr. 11), und drei Läufe vorher hielten die Sperre für drei Läufe über alle Pakete (die Vorproben dauerten 733 s und 721 s) ohne Leser der Zahlen.
- `SPEC-122` Nr. 5 nennt den Integrationsschritt als Leser der Zeilen je Paket; Nr. 5 der [Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln) nannte dort allein den Zustand des Laufs. — **Ausgang:** entfallen: entschieden (Planner, 2026-11-28): Nr. 5 dort trägt das Lesen der Zeiten im Log der CI.
- Start-Bedingung 3: technisch braucht der Slice [slice-gegenproben-eichung](../done/slice-gegenproben-eichung.md) nicht. Er ändert von den Gegenproben allein Fall 34, dessen Ergebnis auch ein Lauf zeigt, der an `lint/*` rot ist. Die Bedingung ist die Entscheidung des Users. — **Ausgang:** entfallen: entschieden (Planner, 2026-11-28): Bedingung 3 neu gefasst; der Lauf liegt vor dem Start. Erst sein Ergebnis sagt, ob die Eichung in der Kette vor diesem Slice läuft (Nr. 7 der [Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln); Drift-Log der [Roadmap](../in-progress/roadmap.md), 2026-11-28); nach dem Start wäre das Vorziehen nicht mehr möglich, ohne diesen Slice zurückzuführen. Mit der Entscheidung des Users vom 2026-11-29 läuft die Eichung zuerst (§4, Bedingung 3; Drift-Log 2026-11-29).

### Randformen (Raster, `AGENTS.md` §3.16)

„Nr.“ meint `SPEC-122`. Die Operationen melden höchstens ein Urteil je Lauf; eine Zusatztabelle für Paare von Verstößen oder Modi entfällt (es gibt keinen Modus).

| Operation | fehlend oder leer | unbekannt oder fremd | Abbruch | Wiederholung |
|---|---|---|---|---|
| Lauf ohne Befund, Ausgabe | Paket ohne Testdatei: Nr. 2; Quellstand ohne Paket: Befund, Nr. 2; `go` schreibt nichts oder nur einen Strom: Nr. 10 a, b | Meldungen von `go` oder dem Compiler auf stderr: Nr. 1 (kein Befund); Ausgabe eines grünen Testbinary: Nr. 10 e; ohne Zeilenumbruch am Ende: Nr. 10 c | gilt nicht: der Lauf ist beendet; ein abgebrochener Bau: Nr. 5 | Stufe aus dem Cache: Nr. 6 |
| Lauf mit Befund, Ausgabe | leere Ausgabe: Nr. 10 f | Rennen, roter Test, Baufehler: Nr. 1, 3 | Zeitgrenze, Signal, Speicher: Nr. 3, 5 | gilt nicht: ein Befund wird nicht zwischengespeichert, Docker fährt den gescheiterten Schritt neu |
| Argumente auf der Aufrufzeile | ohne Muster `./...`: Nr. 1 | `-v`, `-json`: Nr. 10 d; `-timeout`: Nr. 1, 5; leeres Argument: Nr. 10 (Aufruf) | gilt nicht: Prüfung vor dem Start von `go` | gilt nicht: kein Zustand zwischen Aufrufen (Nr. 5) |
| Zeit je Paket und Marke | Paket ohne Testdatei hat keine Zeit: Nr. 1 | Form der Zeile ändert sich mit `go`: Nr. 1 (Fall 34 rot) | Paket über der Grenze: kein `ok`, Befund, Nr. 5 | verschiedene Werte desselben Stands: Nr. 5 (Marke), Nr. 9 (kein Gate) |
| Aufteilung, Verzeichnisse | Hilfspaket ohne Testdatei: Nr. 11 d, Nr. 2 | Datei mit Namen aus `export_test.go`: Nr. 11 b; Test, der relativ Dateien liest: Nr. 11 e; feste Adresse oder geteilter Pfad: Nr. 11 f | ein Paket der Aufteilung rot: die übrigen laufen zu Ende, Nr. 3 | Fixture je Prozess neu gebaut: gilt nicht als Befund, ihre Zeit zählt in ihrem Paket (Nr. 11, Entscheidung, *Folge*) |
| Treiber nach der Aufteilung | Testname nicht gefunden: Nr. 11 g, `SPEC-041`, `SPEC-042` (Exit 2) | gilt nicht: die Namen stehen fest im Treiber | wie bisher, `SPEC-211` | gilt nicht: je Aufruf ein frischer Container |
| Nachweis der Liste | ein Test fehlt nachher: Nr. 11 h | Name, der je Lauf wechselt: Nr. 11 h | roter oder abgebrochener Lauf: gilt nicht als Beleg (Nr. 11 h verlangt Ergebnisse je Name) | gilt nicht: je Seite ein Lauf, die Menge hängt nicht an der Last |
| Importverbot | Prüfmenge ohne Produktdateien oder Importe: rot; Link ins Leere: Befund (Nr. 11 d) | Build-Bedingung, `testdata/`, `_*`: Produktdatei; weiteres Hilfspaket und eingebundenes Modul: Negative (Nr. 11 d); ein Pfad, den Nr. 11 d nicht nennt, ist nicht verboten | Datei nicht lesbar oder nicht zu parsen: Fehler des Tests (Nr. 11 d) | gilt nicht: der Test hält keinen Zustand |

### Offen aus der Umsetzung (`AGENTS.md` §3.13)

- Kein Schnitt nach `SPEC-122` Nr. 11 bringt `src/bootstrap` unter 350 s (§3, *Gemessen nach der Aufteilung*: 383,0 s, 377,6 s, 402,1 s); ob Ausgabe je Paket und Aufteilung auf diesem Stand geliefert werden, war an Planner und User gegeben. — **Ausgang:** entfallen: entschieden (Entscheidung des Users vom 2026-11-29, eingetragen vom Planner; dem Planner über den Orchestrator übermittelt als Antwort „a“ auf drei Wege): der Stand wird geliefert; Ziel ist „jedes Paket mit Tests des heutigen `src/bootstrap` unter 450 s“ (die Marke aus `SPEC-122` Nr. 5) statt unter 350 s; die Zeitgrenze bleibt; nachgebessert wird erst, wenn die neue Ausgabe auf dem Runner Enge zeigt. Nicht gewählt: weitere Beschleunigung, Zurücklegen nach `open/`. Dem User genannt: gemessen 383, 378 und 402 s; auf dem Runner geschätzt rund 530 s von 600 s, mit dem Faktor 1,32, der nicht je Paket belegt ist.
- Die Zeit je Paket auf dem Runner ist nicht gemessen. Trifft die Schätzung von rund 530 s zu, nennt der erste CI-Lauf mit der neuen Ausgabe eine Zeile über 450 s: nach `SPEC-122` Nr. 5 ein Befund an den Planner, kein Rot. Ab welchem Wert Enge vorliegt, ist nicht beziffert; der Planner legt dem User die gelesene Zahl vor. — **Ausgang:** weiter offen; Register `BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze`. **Benanntes Negativ (§5):** der Slice schließt vor einem Push; kein Lauf der CI zu seinem Stand ist gelesen, und §7 nennt keine Zeit vom Runner. *Grund:* gepusht wird nur auf Anweisung des Users. *Folge:* der Abstand zur Zeitgrenze auf dem Runner ist weiter unbekannt; belegt sind allein Läufe auf dem Entwicklungs-Host. *Adresse:* Integrationsschritt: nach dem ersten Push die Zeit je Paket aus dem Log der CI lesen (Nr. 5 der [Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln)), mit der Adresse des Laufs im Stand des Registereintrags und im [Beleg-Stand zur Erstabnahme](../beleg-erstabnahme.md) eintragen und dem User vorlegen.
- Der Aufbau der Abnahme, den die Telemetrie-Tests des Pakets `bootstrap` mitnutzen, liegt jetzt in `bootstraptest` und damit außerhalb der Dateien, die `TestAbnahmeKeinSkip` liest (`SPEC-122` Nr. 11 d gegen 11 e). Ersatz: das Hilfspaket importiert `testing` nicht und nimmt die Schnittstelle `TB` ohne `Skip`. Ungefangen bleibt, wer dort `testing` importiert und `testing.Short` prüft, `TB` um `Skip` erweitert oder über eine Typzusicherung überspringt (`t.(interface{ SkipNow() }).SkipNow()`). — **Ausgang:** entfallen: entschieden (Architect, 2026-11-29): der Ersatz reicht nicht, der Fänger wäre schwächer als vor der Aufteilung (die Typzusicherung baut an `TB`, die Suche im Quelltext hätte sie gefunden; aus den Regeln der Sprache, kein Lauf). `TestAbnahmeKeinSkip` liest das Hilfspaket mit (`SPEC-122` Nr. 11 e, c). Geliefert (Implementer, 2026-11-29; Z20, §3 *Gesehen, Hilfspaket*). Die Weiterreicher in `bootstraptest_hilfen_test.go` bleiben ungelesen (akzeptiertes Negativ: über sie laufen allein die Telemetrie-Tests, deren Dateien auch vor der Aufteilung ungelesen waren; Nr. 11 e).
- Die Suche von `TestAbnahmeKeinSkip` (`abSucheSkip`) erkennt `Short` allein am Namen `testing`: mit `import tt "testing"` und `tt.Short()` in `ablage.go` bleibt der Test grün (§3, *Gesehen, Hilfspaket*). Die Suche ist in diesem Slice unverändert und gilt so auch für die Dateien der Abnahme; ob ein anderer Importname von `testing` zu fangen ist, nennen `SPEC-049` Nr. 9 a und `SPEC-122` Nr. 11 e nicht (`AGENTS.md` §3.12). Bis dahin ein Negativ. *Grund:* die Lücke bestand vor der Aufteilung (F-3 von `2026-11-29-slice-race-laufzeit-review`, am Stand `986cd0eb` gesehen), und eine engere Suche braucht eine Entscheidung, die kein Vertrag trägt. *Folge:* ein Test, der so abbricht, überspringt allein unter `-short`; kein Ziel des Repos setzt es, in den Gates läuft er ganz. *Maß:* von den drei Formen, `testing` zu importieren (ohne Namen, anderer Name, Punkt), findet die Suche `testing.Short` allein bei der ersten, 2 von 3 sind ungefangen (Punkt-Import in `abnahme_neustart_test.go`: baut und bleibt grün, ein Lauf, 2026-11-29); `Skip`, `SkipNow` und `Skipf` als Selektor findet sie ohne Blick auf den Import. — **Ausgang:** weiter offen; Register `BEO-REPO/quelltext-suche-erkennt-nur-den-ueblichen-importnamen`. Dem Planner über den Orchestrator übermittelt (2026-11-29): der Architect empfiehlt, den Punkt als akzeptiertes Negativ mit dem Grund oben zu führen. In `SPEC-049` Nr. 9 a und `SPEC-122` Nr. 11 e ist nichts eingetragen; die Empfehlung ist damit keine Entscheidung. *Adresse:* Architect, wenn ein Slice `abSucheSkip` oder eine der zwei Nummern ändert.
- Beim Stand der Verifikation las der Fänger zu Z15 allein Importe der Hilfspakete in Dateien unter `src/`: ein Paket in `tests/` als Zwischenglied und ein symbolisches Verzeichnis unter `src/` brachten ein Hilfspaket ins Binary, ohne dass er oder `a-check` rot wurde (V5 und V6 von `2026-11-29-slice-race-laufzeit-verifikation`, Auflage A2; `a-check`: Import von `tests/e2e/fixture` im Composition Root Exit 0, in einem Driving Adapter Exit 1; je ein Lauf, 2026-11-29). — **Ausgang:** entfallen: entschieden (Architect, 2026-11-29): kein Negativ. `SPEC-122` Nr. 11 d sagt zu, dass keine Produktdatei ein Paket in `tests/` importiert und unter `src/` kein symbolischer Link liegt. Ein Verbot in diese Richtung nimmt den Prüfprogrammen nichts und braucht am Stand keine Ausnahme; `.a-check.yml` trägt es nicht, weil der Composition Root dort ausgenommen ist. [ADR-0002](../../adr/0002-architektur-gate-a-check.md) und [ADR-0012](../../adr/0012-pruefpakete-unter-tests-als-eigene-schicht-des-architektur-gates.md) sind nicht berührt: Schichten, Kanten und Konfiguration bleiben. Geliefert (Implementer, 2026-11-29; §3, *Gesehen, Verbot nach der Verifikation*).
- Ob die Regel auch für die Hilfspakete `outboundtest` und `tlstest` gilt. — **Ausgang:** entfallen: entschieden (Architect, 2026-11-29): ja, sie gilt für alle vier (`SPEC-122` Nr. 11 d). Am Stand importiert keine Produktdatei eines der beiden (Textsuche, 2026-11-29). Folge: Dateien in beiden sind keine Produktdateien mehr; ein Import von `supporttest` in `tlstest.go` (V8) ist damit erlaubt, und das Binary erreicht ihn nicht, weil keine Produktdatei `tlstest` importieren darf. Geliefert (Implementer, 2026-11-29; ebenda).
- Der Fänger zu Z15 führt die Grenze „Endung `_test.go`“ nicht auf der Seite der Produktdateien (Auflage A1 der Verifikation). — **Ausgang:** entfallen: geliefert (Implementer, 2026-11-29): `TestHilfspaketSucheFormen` führt beide Seiten der Grenze, K1, K2 und K6 sind rot (§3, *Gesehen, Verbot nach der Verifikation*).
- `SPEC-122` Nr. 11 g verlangt Stufe, Treiber und Vertrag „im selben Commit“ wie den Umzug, `AGENTS.md` §3.3 den reinen Move-Commit. Gewählt: der Move-Commit trägt allein die Umbenennungen, der folgende alles, was die Pakete wieder baubar macht, Stufe, Treiber und Vertrag eingeschlossen; dazwischen baut der Stand nicht. — **Ausgang:** entfallen: entschieden (Architect, 2026-11-29): der Weg gilt, Nr. 11 g ist im Wortlaut berichtigt (reiner Move, alles Übrige im Commit unmittelbar danach, beide im selben Push). `ce8d0bd6` und `7e136fa6` entsprechen dem.
- Der Commit der Aufteilung (`7e136fa6`) ändert die Spezifikation an zwei Stellen (Pfad des Absturztests; bei der Abnahme des Mock, Nr. 1, ein Satz zum Hilfspaket) ohne eigene Zeile in deren §7 *Historie*; die Zeile vom 2026-11-28 nennt allein die Ablage in `src/bootstrap/` oder einem Verzeichnis darunter. Ob sie genügt, ist nicht entschieden. — **Ausgang:** entfallen: entschieden (Architect, 2026-11-29): sie genügt nicht, §7 *Historie* trägt eine eigene Zeile vom 2026-11-29; dabei gefunden und berichtigt: *Ungeprüft* von `SPEC-129` nannte `TestSnapshotRundlauf` noch in `src/bootstrap/` statt in `src/bootstrap/ablage/`.
- Die drei Messläufe nach DoD Punkt 2 stammen vom Stand `7e136fa6`, vor den Fängern zum Importverbot und vor der Erweiterung von `TestAbnahmeKeinSkip`. — **Ausgang:** entfallen: keine neue Messung nötig. Der Verifier hat den Stand `ab538d67` dagegen gehalten (*Messläufe*: reicht); den Fänger nach der Verifikation (`2a1eee2e`) deckt sein Urteil nicht, dort nennt der grüne Lauf von `make gates` `src/bootstrap` mit 319,9 s (§7, Form des Gates, nicht die von `SPEC-217` Nr. 5 c; ein Lauf, Größenordnung). Grenze: die Messung gilt nicht für spätere Tests.
- `harness/gegenproben.stempel` ist veraltet (`tools/` und `src/` sind Eingabe), und die Stufe `gegenproben` fuhr zu diesem Stand niemand; Fall 34 lief allein am Image von `RACE_IMAGE` (§3). — **Ausgang:** weiter offen; Register `BEO-REPO/soll-der-gegenproben-nicht-gehalten` (Stand dort; kein Evidence, weil der Lauf aussteht). *Adresse:* Integrationsschritt nach dem Merge: `make gegenproben`, gemessen und in die Reihe eingetragen nach [SPEC-102](../../../../harness/vertraege/SPEC-102-gegenproben.md) *Zeitbudget* Nr. 1 bis 6 samt *Messvorschrift zum Eigenverbrauch* (b), Stempel allein committet (Nr. 2 und 5 der [Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln)). Für [ADR-0013](../../adr/0013-zeitbudget-der-gegenproben-als-soll-mit-messvorschrift.md) liegt ein gültiger Lauf über 120 s vor; ein dritter ist der Befund an den Planner.

### Risiken

- Die Aufteilung lockert einen Fänger (`BEO-REPO/anpassung-eines-bestehenden-tests-lockert-seinen-faenger`, 3×; gefunden wurde es zuletzt durch dieselbe Mutation am Stand vorher und nachher, [slice-test-flackern](../done/slice-test-flackern.md) §7, Steering-Loop 1). — **Ausgang:** weiter offen; Register `BEO-REPO/anpassung-eines-bestehenden-tests-lockert-seinen-faenger`. Im Slice einmal eingetreten und behoben: der Umzug zog Aufbau aus der Menge, die `TestAbnahmeKeinSkip` liest (*Offen aus der Umsetzung*; Z20). Namen und Ergebnisse der Tests sind erhalten (Z11, Verifikation) und zeigen diese Art Verlust nicht.
- Gleichzeitig laufende Tests werden unter Last rot oder grün nur im Glück (`BEO-REPO/test-fremden-pakets-flackert-unter-last`, `BEO-REPO/nebenlaeufiger-lauf-nur-im-glueck-gruen`); `t.Parallel` ist ausgeschlossen (`SPEC-122` Nr. 11 c), es bleibt die Gleichzeitigkeit der neuen Pakete. — **Ausgang:** entfallen: der Verifier fand in den neuen Verzeichnissen keine feste Adresse, kein `t.Chdir`, kein `os.Setenv` und keinen festen Pfad (`SPEC-122` Nr. 11 f), und kein Lauf des Slice über alle Pakete, der in §3 oder den Reports steht, war an einem dieser Pakete rot. Grenze: auf dem Runner lief der Stand nicht (Punkt *Runner* darunter).
- Die Zahlen von davor (Einzelläufe) neben den drei Läufen danach werden als Gewinn gelesen; die Werte desselben Stands schwanken mit der Last (`AGENTS.md` §3.10), und DoD Punkt 2 schließt die Aussage aus. — **Ausgang:** entfallen: kein Text des Slice nennt einen Gewinn oder Verlust (Verifikation, Diff und Commit-Texte durchsucht), die Closure auch nicht.
- Der Runner liegt näher an der Zeitgrenze, als die Läufe auf dem Entwicklungs-Host zeigen (Schätzung rund 530 s von 600 s, *Offen aus der Umsetzung*); lokal ist er nicht nachzustellen. — **Ausgang:** weiter offen; Register `BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze` (benanntes Negativ und Adresse unter *Offen aus der Umsetzung*).
- Ein Paket erreicht die 10 Minuten, bevor der Slice liefert; `make gates` wird dann dort rot. Kein stilles Rot: Befund an den Planner, Carveout oder Vorziehen. — **Ausgang:** entfallen: der Slice hat geliefert, in keinem seiner Läufe erreichte ein Paket die Grenze; der Rest steht im Punkt *Runner*.
- Der Slice wartet nach Start-Bedingung 3 auf [slice-gegenproben-eichung](../done/slice-gegenproben-eichung.md) in `done/`; endet deren Lauf grün, aber ungültig, geht sie nicht ohne weiteren Schritt dorthin (§6 dort, *Grün, aber ungültig*); er ist eine Bedingung von M7. — **Ausgang:** entfallen (Planner, 2026-11-29): der Lauf war grün und gültig, jener Slice schließt.
- Die Hilfen, die umziehende Dateien aus bleibenden brauchen, sind mehr als die Textsuche zeigt, und weniger lässt sich umziehen als nötig; auch verlangt Lint an einem Hilfspaket (Nicht-Test-Datei) mehr als an Testdateien. Stand: für 350 s ließ sich nicht genug umziehen, für 450 s genügt der Schnitt (§3, *Gemessen nach der Aufteilung*); `make lint` ist ohne Befund und ohne neue Ausnahme (§3, Z17). — **Ausgang:** entfallen: der Schnitt ist geliefert und hält die 450 s in den drei Läufen, ohne neue Ausnahme.
- `SPEC-102` *Eingaben* und die Prüfsumme in `gegenproben-eingabe.sh` nennen verschiedene Pfade (§1, *Übernimmt außerdem*). — **Ausgang:** entfallen (Architect, 2026-11-29): die Aufzählung führt `tools/katalog/`; gegen `EINGABEN` im Skript gehalten, fehlt kein weiterer Pfad, die drei Pins stimmen. Kein Programm hält Liste und Skript gleich; akzeptiert, weil das Skript die Prüfsumme bildet und eine Abweichung allein den Text trifft.
- Ein gleichzeitig laufender Slice legt Testdateien in `src/bootstrap/` an oder ändert sie (am 2026-11-29 nennen die Pläne von [slice-expand-ausfuehrung](../open/slice-expand-ausfuehrung.md) und [slice-v2-rundlauf](../open/slice-v2-rundlauf.md) solche); sein Merge trifft dann umgezogene Dateien oder Hilfen, und die Liste nach `SPEC-122` Nr. 11 h und die Zeiten aus DoD Punkt 2 gelten für einen alten Stand. — **Ausgang:** entfallen: während des Slice lief kein anderer, der `src/bootstrap/` ändert ([slice-test-fake-uhr](../done/slice-test-fake-uhr.md) ändert allein `tests/lasttest/`), und `main` bei `36299a45` ist im Zweig. Die beiden genannten Pläne in `open/` tragen seit der Closure einen Hinweis auf die neue Ablage.

## 7. Closure-Notiz

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Das Beobachtungs-Register · `grundlagen-traceability.md` §Herkunfts-Anker für Steering-Loop-Regeln.

**Closure** (Planner, 2026-11-29; Zweig `slice-race-laufzeit`; `main` bei `36299a45` ist mit `6e24e46c` aufgenommen). Ausgabe je Paket `5d17f4f5`, Move `ce8d0bd6`, Aufteilung `7e136fa6`, Skip-Suche `57fe034a`, Review-Report `bf4a1fa7`, Fix `baa87df7`, Verifikations-Report `3504edee`, Entscheidung zum Importverbot `d2690c7c`, Fänger `2a1eee2e`. Review (`2026-11-29-slice-race-laufzeit-review`: 0 HIGH, 1 MEDIUM, 1 LOW, 2 INFO) und Verifikation (`2026-11-29-slice-race-laufzeit-verifikation`: bestanden mit den Auflagen A1 und A2, beide LOW) liefen je einmal. F-1 ist mit `baa87df7`, `d2690c7c` und `2a1eee2e` behoben, F-2 in der Zeile des Ziels und im Hilfetext; F-3 steht in §6; F-4 (INFO, Felder an zwei Orten in `abUmgebung`) ohne Aktion, heute weist kein Test eines der Felder neu zu. A1 ist geliefert, A2 hat der Architect entschieden und der Implementer geliefert. Roadmap, Register, Welle-Plan, Beleg-Stand und zwei Pläne in `open/` sind abweichend von Nr. 4 der [Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln) mit dieser Closure im Zweig geschrieben (Auftrag an den Planner über den Orchestrator).

**Was geliefert ist:** `pruefung race` reicht bei grünem Lauf die Ausgabe von `go test` durch, das Log nennt je Paket die Zeit; die Tests des Composition Root liegen in `src/bootstrap`, `abnahme`, `ablage` und `codecvertrag`, die gemeinsamen Hilfen in `bootstraptest`; ein Test verbietet dem Produktcode Importe der vier Hilfspakete und aus `tests/` sowie Links unter `src/`; `TestAbnahmeKeinSkip` liest das Hilfspaket mit; `SPEC-102` *Eingaben* nennt `tools/katalog/`. Kein Verhalten des Produkts, keine Zeitgrenze und keine Regel von `a-check` oder Lint ist geändert.

**Testmenge** (Verifier, ohne Detektor): 1461 Namen an `main` `30bb1c9f`, 1463 am Stand `ab538d67`, alle `pass`, kein `SKIP`, kein Name fehlt; die zwei zusätzlichen sind die Fänger des Importverbots. Danach ändert sich unter `src/` allein deren Datei, ohne neue Testfunktion und ohne Untertest (Planner, am Quelltext gelesen, kein neuer Lauf).

**Laufzeit je Paket** (DoD Punkt 2; Zahlen, Bedingungen und Last in §3, Stand `7e136fa6`, Messender der Implementer): in drei Läufen in der Form von `SPEC-217` Nr. 5 c liegt jedes der vier Pakete unter 450 s, das längste ist `src/bootstrap` mit 383,0 s, 377,6 s und 402,1 s. Nach Angabe der Verifikation gibt es daneben einen abgebrochenen Lauf ohne Ergebniszeile (`lauf2-abgebrochen.log`, `docker=143`), den §3 nicht nennt und der nicht zählt. Am Stand `2a1eee2e` nennt der Lauf von `make gates` (Form des Gates, alle CPUs des Hosts, ein Lauf, Load Average (1 Minute) 3,46 davor und 7,19 danach, gefahren vom Implementer, gelesen vom Planner): `bootstrap` 319,9 s, `abnahme` 169,1 s, `ablage` 79,3 s, `codecvertrag` 50,8 s, `hexagon/model` 195,8 s; eine Größenordnung, kein Vergleich. Vom Runner liegt keine Zahl vor (§6).

**Größe:** kein Block der Größenmarke (§4), kein Messpunkt.

**Was funktioniert hat:** die Messung je Test vor dem Schnitt und die Liste der Namen vor und nach dem Umzug; die Ausgabe je Paket als eigener erster Commit lieferte die Messgrundlage. **Was anders lief:** der vor dem Start gesetzte Wert von 350 s war mit den zugelassenen Mitteln nicht erreichbar, der User hat auf 450 s geändert; der Ersatz für den Skip-Fänger war schwächer als der Stand davor; die Zusage zum Importverbot hatte weder Fänger noch vollen Wortlaut, Review und Verifikation fanden nacheinander drei Wege; der Gate-Lauf zum Stand `ab538d67` kam für `test` und `race` aus dem Cache, der Verifier fuhr beide frisch.

**Gate:** `make gates` Exit 0 am Stand `2a1eee2e` (`gates-passed.head` trägt `2a1eee2e`; `test` und `race` liefen frisch, die Stufe `katalog` kam aus dem Cache). Die Commits dieser Closure deckt der Stempel nicht; der Planner fuhr dafür `make docs-check`, `make zeichen-check` und `make groessenmarke`, ohne die Sperre nach einer 1-Minuten-Last unter 12 (Vorgabe des Orchestrators; Nr. 1 der Übergangsregeln nennt `make groessenmarke` als schweren Lauf), nicht `make gates`.

**Was weder Review noch Verifikation sahen:** (1) die Entscheidung zum Importverbot (`d2690c7c`) und den Fänger in der heutigen Form (`2a1eee2e`); es gab keinen zweiten Durchgang, die Mutationen in §3 *Gesehen, Verbot nach der Verifikation* sind allein vom Implementer; (2) die Stufe `gegenproben` fuhr niemand; (3) die Mutationstabelle zur Ausgabe je Paket maß der Reviewer nicht Zeile für Zeile nach, die Mutationen zu `TestAbnahmeKeinSkip` wiederholte der Verifier nicht; (4) kein Lauf der CI; (5) die Texte der Closure hat niemand geprüft.

**Prozess:** den Ausgang *akzeptiert* zum mittelbaren Weg eines Imports hatte der Implementer selbst gesetzt, obwohl kein Vertrag den Weg entschied (A2, Punkt 3); der Architect hat entschieden, kein Negativ.

**Steering-Loop-Einträge:**

1. **Neuer Sensor** (ohne neues Ziel von `make`): `make test-race` nennt bei frisch gefahrenem grünem Lauf je Paket die Laufzeit; Fall 34 der Gegenproben verlangt die Zeile. Er ist die Grundlage der Marke von 450 s (`SPEC-122` Nr. 5); die Marke hat kein Gate, sie wirkt nur, wenn jemand liest.
2. **Neuer Sensor:** `TestKeinProduktcodeImportiertHilfspaket` und `TestHilfspaketSucheFormen`. `a-check` trägt das Verbot nicht, weil der Composition Root dort von `wrong-direction` ausgenommen ist.
3. **Lernsignal:** ein Umzug von Aufbau in ein anderes Verzeichnis verkleinert die Menge, die ein Test über Quelltext liest; Namen und Ergebnisse der Tests bleiben dabei gleich. Geprüft werden muss je Fänger, der Dateien liest, auch der Ort, an den Aufbau zieht, nicht allein die Datei, die als Test umzieht. **Gezählt, nicht verkörpert:** `BEO-REPO/anpassung-eines-bestehenden-tests-lockert-seinen-faenger`.
4. **Lernsignal:** ein Zielwert, der aus dem Verhältnis von Läufen verschiedener Stände geschätzt ist, trägt keine Abnahme; die Schätzung von rund 300 s stand neben gemessenen 377,6 bis 402,1 s. Gezählt: `BEO-REPO/zielwert-aus-verhaeltnis-verschiedener-staende-nicht-erreicht`.

**Benannte Spec-Lücke:** `SPEC-049` Nr. 9 a und `SPEC-122` Nr. 11 e sagen nicht, ob die Suche nach einem Überspringen `testing.Short` auch unter einem anderen Importnamen finden muss (§6, weiter offen).

**Lerneintrag:** die neuen Sensoren (Einträge 1 und 2) und die benannte Spec-Lücke.

**Kein Zielort-Feld in diesem Slice:** nichts wurde in einer Regel verkörpert; eine Pflicht zur Anker-Paarung entsteht nicht.

**Reviewer-Skill:** nicht geändert (Nr. 4 der Übergangsregeln).

**Register** (je eine Datei `evidence/slice-race-laufzeit.md`, kein Zähler gesetzt): neu `BEO-REPO/quelltext-suche-erkennt-nur-den-ueblichen-importnamen` (F-3) und `BEO-REPO/zielwert-aus-verhaeltnis-verschiedener-staende-nicht-erreicht`; ergänzt `BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze`, `BEO-REPO/anpassung-eines-bestehenden-tests-lockert-seinen-faenger`, `BEO-REPO/vertrag-sagt-mehr-zu-als-ein-gate-prueft` (F-1, V5, V6, A1), `BEO-REPO/akzeptiertes-negativ-ohne-folge` (F-1), `BEO-REPO/ein-negativ-benennt-die-ungefangene-klasse-zu-eng` (A2), `BEO-REPO/randform-erst-im-review-entschieden`, `BEO-REPO/berichtigung-erreicht-nicht-jede-stelle` und `BEO-REPO/gate-lauf-stufen-aus-dem-schicht-cache`. Allein der Stand ist fortgeschrieben in `BEO-REPO/soll-der-gegenproben-nicht-gehalten`. **Schwellen:** kein neuer Übertritt; `anpassung-eines-bestehenden-tests-lockert-seinen-faenger` stand schon darüber, die Regel ist angenommen, ihr Ablageort beim User offen ([welle-betrieb](../welle-betrieb.md) §4).

**Risiko-Ausgänge (§6):** Liste *Risiken*: 9 Punkte, entfallen 7, eingetreten 0, weiter offen 2. Weiter offen außerhalb der Liste: die Suche nach `testing.Short`, die Zeit je Paket auf dem Runner (dieselbe Sache wie ein Risiko der Liste) und der Lauf der Gegenproben.

**Sendungen (`AGENTS.md` §3.13):** an keinen Slice. [slice-expand-ausfuehrung](../open/slice-expand-ausfuehrung.md) und [slice-v2-rundlauf](../open/slice-v2-rundlauf.md) tragen einen Hinweis auf die neue Ablage, ohne neue Pflicht ihrer DoD; [slice-mutationslauf-modulwurzel](../open/slice-mutationslauf-modulwurzel.md) einen Hinweis, dass seine Zahl zu `src/bootstrap` vom Stand vor der Aufteilung stammt.

**Folge-Slices:** keine.

**Drei Paarungen:** Anker (kein Eintrag trägt ein Zielort-Feld) · Folge-Slice (keiner genannt) · Register (die in §6 und unter *Register* genannten Verzeichnisse existieren und tragen ein nicht leeres `evidence/`). Der Slice ist wellenlos; die nächste Welle-Closure prüft die Paarungen erneut.

**Offen für den Integrationsschritt:**

1. Merge nach `main`, danach `make gates` im Hauptbaum unter der Sperre. Ein Rot dort ist ein Befund an den Planner.
2. `make gegenproben` unter der Sperre, gemessen und eingetragen, Stempel allein committet (§6); erster Lauf der Stufe mit dem geänderten Fall 34.
3. Push nur auf Anweisung des Users; danach den Lauf der CI zum Spitzencommit lesen, die Zeit je Paket eintragen und dem User vorlegen (§6). Über 450 s ist ein Befund an den Planner, kein Rot.
4. Der Lasttest `abnahme` zu `LH-QA-01` wartet auf diesen Merge ([slice-test-fake-uhr](../done/slice-test-fake-uhr.md) ist in `main`); den Termin setzt der Integrationsschritt ([welle-betrieb](../welle-betrieb.md) §4).

**Gegenlesen** (`AGENTS.md` §3.18): dieser Plan, die Roadmap, der Beleg-Stand, die Pläne und die Register-Dateien sind mit dem Edit- und Write-Werkzeug geschrieben; Rohbytes deckt `make zeichen-check`.

## 8. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung.

**Vorgelagert — Sub-Area-Wahl prüfen:** eine Sub-Area, `*` (Kürzel `REPO`); alle berührten Sub-Areas GF.

**Vorgelagert — offene Beobachtungen sichten** (Planner, 2026-11-28, Zähler beim Start am 2026-11-29 nachgelesen: Dateien unter `evidence/`):

- `paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze` (5×): Gegenstand dieses Slice (Ausgang *geplant*).
- `anpassung-eines-bestehenden-tests-lockert-seinen-faenger` (3×): Risiko in §6; offen, den Ausgang weist die nächste Welle-Closure zu.
- `zeitbudget-der-kette-ohne-messung-nach-neuem-ziel` (1×), `test-nicht-wiederholbar-im-selben-container` (1×): Hinweis für die Wiederholläufe der Messung.
- `image-tag-race-von-allen-worktrees-geteilt` (2×): der Slice baut die Stufe `race` aus einem Worktree; jeder Bau läuft unter der Sperre der schweren Läufe (Nr. 1 der [Übergangsregeln](../README.md#parallelbetrieb-in-worktrees-übergangsregeln)), und ein Lauf am Image beachtet Nr. 8 dort (eingebackenes `src/`, nach dem Umzug mit alten Dateien).
- `test-export-in-eigener-datei-verletzt-testpackage` (1×), `lint-anpassung-verengt-den-faenger` (1×): treffen das Hilfspaket nach `SPEC-122` Nr. 11 d.
- Ab der Schwelle mit Träger: `test-fremden-pakets-flackert-unter-last` (geplant in `slice-test-flackern`, dort geliefert), `nebenlaeufiger-lauf-nur-im-glueck-gruen` und `laufzeitmessung-widerspricht-sich-unter-last` (verkörpert in `AGENTS.md` §3.10), `nullprobe-grenze-unter-der-paketlaufzeit` (geplant in `slice-mutationslauf-modulwurzel`), `gate-lauf-stufen-aus-dem-schicht-cache` (verkörpert, seit welle-betrieb).
