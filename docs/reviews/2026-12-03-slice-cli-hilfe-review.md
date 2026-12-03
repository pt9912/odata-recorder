# Review-Report: slice-cli-hilfe — 2026-12-03

**Review-Art:** Code — Diff gegen Plan, Spezifikation, Entscheidungen und Hard Rules; nicht gegen die DoD.

**Gegenstand:** `468de890..2c15b53d` (Commits `6ad34b4c`, `f9af18fb`, `4984f23b`, `2c15b53d`). Der Bereich enthält den Merge von `main` (`f9af18fb`) und damit Dateien, die nicht zum Slice gehören (Release-Workflow, Tap-README, Release-Vertrag, `README.md`, `README.de.md`, `docs/maintainer/releasing.md`); sie sind nicht Gegenstand dieses Reviews. Geprüft: `src/adapters/driving/cli/` (`cli.go`, `hilfe_test.go`, `kommando_test.go`), `src/bootstrap/hilfe_test.go`, `Dockerfile`, `docs/user/benutzerhandbuch.md` samt vier Beispiel-Dateien, Plan `slice-cli-hilfe` (§3, §6).

**Skill:** `.harness/skills/reviewer.md` ·
**Modell:** claude-sonnet-5-5 · **Datum:** 2026-12-03

> **Zitier-Form** *(dieser Block bleibt stehen — er ist Norm, kein
> Ausfüll-Hinweis; die `<Platzhalter>` darin sind Formbeispiele)*. Dieser
> Report friert ein; was er zitiert, bewegt sich
> weiter. Deshalb: **Kennung, nicht Adresse** — `slice-<Kennung>` statt seines
> Lifecycle-Pfads, `make <target>` statt eines Links auf die Sensor-Datei, eine
> Baseline-Stelle als **Tag + Pfad in Inline-Code** statt als Link
> (`v<X.Y.Z>` · `regelwerk/<datei>.md` §<Abschnitt>). Der vendored Baum trägt
> genau einen Tag; der Sprung löscht den alten, und ein Link darauf färbt beim
> nächsten Bump ein Artefakt rot, das niemand mehr anfassen darf. Ein `pfad`-Feld
> auf den **geprüften Gegenstand** ist davon nicht betroffen — es zitiert den
> Stand des Laufs und darf ihn festhalten (`v<X.Y.Z>` ·
> `regelwerk/grundlagen-harness-dateien.md` §harness/README.md als
> Einstiegspunkt — diese Zeile ist selbst ein Beispiel der Form).

**Eingangs-Kontext:**

- Plan `slice-cli-hilfe` (§1, §3 mit Tabelle *Zusage · Fänger* H1 bis H8 und Bericht, §4 Marke, §6 Risiken)
- `spec/lastenheft.md`: `LH-QA-05`
- `spec/spezifikation.md`: `SPEC-138` Nr. 1 bis 5, 9 bis 12; `harness/vertraege/SPEC-036-test.md` (Randformen des Aufrufs); `SPEC-201` Nr. 5, 9 h, 11; `SPEC-210` Nr. 4 a (über den Plan)
- `AGENTS.md` §3.1, §3.6, §3.7, §3.9 bis §3.18; keine ADR berührt
- vorherige Findings am Modul: Reports zu `slice-v2-schreib-eingabe` und `slice-v2-query-plus` (Muster *Fänger führt nur eine Form*)

**Mutationen des Reviewers** (Wegwerfkopien im Container `hilfe-reviewer` aus `odata-recorder:test`, ohne Netz, `--memory=3g --memory-swap=3g --cpus=4`, unter `flock`; je Mutation frische Kopie von `src`, `tests`, `go.mod`, `go.sum` und des Handbuchs, ein `sed`-Ausdruck, per `cmp` als Änderung bestätigt; je Mutation ein Prozess `go test -count=1 -run <Muster>`; Last des Hosts beim Start 38, keine Rate: jede Mutation ist ein deterministischer Test, die Zusagen haben keine Nebenläufigkeit). Ungemutiert: `ok` für `src/adapters/driving/cli` und `src/bootstrap`. Rot heißt `--- FAIL` eines Tests des Musters, nicht Aufbaufehler. 41 Mutationen an Elementen, die der Plan nicht nannte: 33 rot, 8 grün. Die Container wurden entfernt.

| Mutation (Datei) | Zeile | Ergebnis |
|---|---|---|
| `istHilfe` nimmt `--HELP` an (`cli.go`) | H5 | **grün** (F-4) |
| `istHilfe` nimmt `?` an | H5 | **grün** (F-4) |
| `istHilfe` nimmt `h` an | H5 | rot, `TestAblehnungKlasse` |
| `istHilfe` nimmt `""` an | H5 | rot, `TestAblehnung` |
| Kurzhilfe nach `Stderr` statt `Stdout` | H1 | rot, `TestHilfeAufrufe`, `TestHilfeZeilen`, `TestHilfeVersionKlasse` |
| `start` bei `Start` gleich `nil`: Exit 1 statt 2 | H5 | rot, `TestHilfeHinterKommando`, `TestKommandoWahl`, `TestAblehnung` |
| Hinweiszeile nach `Stdout` | H5 | rot, `TestHilfeZusatz`, `TestHilfeSchreibweisen`, `TestHilfeHinterKommando` |
| `Stderr` gleich `nil` ohne Ersatz | H6 | rot, `TestWriterRandformen` (Panic im Test, `--- FAIL` des benannten Tests steht davor) |
| Schreibfehler der Hilfe ergibt Exit 1 | H6 | rot, `TestWriterRandformen` |
| Paketzustand: zweite Hilfe leer | Nr. 11 *zwei Aufrufe* | rot, `TestHilfeAufrufe`, `TestHilfeZeilen`, `TestHilfeVersionKlasse` |
| `help` bei `Start` gleich `nil` verwirft die Ausgabe | H1 | rot, `TestHilfeAufrufe`, `TestHilfeWiederholung` |
| `-h` meldet Signale an und ab (über `k.Signale`) | H1 | rot, `TestHilfeAufrufe` |
| Hilfe hängt bei nicht leerem `ADMIN_TOKEN_FILE` eine Zeile mit dem Wert an (`os.Getenv`) | Nr. 3 b *kein Wert aus der Umgebung* | **grün** (F-2) |
| `help x` wird als `help` angenommen | H5 | rot, `TestHilfeZusatz`, `TestAblehnung`, `TestAblehnungKlasse` |
| Ablehnung nennt das letzte statt des ersten Arguments | H5 | rot, `TestHilfeZusatz`, `TestHilfeHinterKommando`, `TestAblehnung` |
| Ablehnung liefert 1 statt 2 | H5 | rot, `TestHilfeZusatz`, `TestHilfeSchreibweisen`, `TestHilfeHinterKommando` |
| Leerzeichen am Ende der Zeile `DATA_DIR` | H2 | rot, `TestHilfeAufrufe`, `TestHilfeZeilen`, `TestHilfeVersionKlasse` |
| Zeile `ADMIN_TOKEN_FILE` hinter der Schlusszeile | H2 | rot, `TestHilfeZeilen` (zwei Wächter: Zeilengleichheit und Teilzeichenkette, F-2) |
| Vergleich mit `strings.ToLower` | H5 | rot, `TestHilfeSchreibweisen`, `TestAblehnungKlasse` |
| Hilfe-Wort als letztes Argument statt als einziges | H5 | rot, `TestHilfeZusatz`, `TestHilfeHinterKommando`, `TestAblehnung` |
| `-h` schreibt eine Zeile nach `Stderr` | H1 | rot, `TestHilfeAufrufe` |
| Zehnter Eintrag `SERVICES_FILE` in der Hilfe (`cli.go`, Test in `src/bootstrap`) | H4 | rot, `TestHilfeNamenSindSchluessel` |
| `Standard: mock` zu `Standard: replay` | H4 | rot, `TestHilfeStandardGleichKonfigurationUndHandbuch` |
| `Standard: false` zu `Standard: true` | H4 | rot, `TestHilfeStandardGleichKonfigurationUndHandbuch` |
| Beispiel mit `MODE=record` ohne `UPSTREAM_URL` | H4 | rot, `TestHilfeBeispielLaedt` |
| `ADMIN_TLS_CERT` zu `ADMIN_TLS_CERTT` in der Hilfe | H4 | rot, `TestHilfeNamenSindSchluessel` |
| `MODE` zu `MODEX` in der Hilfe | H4 | rot, `TestHilfeNamenSindSchluessel`, `TestHilfeStandardGleichKonfigurationUndHandbuch` |
| Zeile hinter der Schlusszeile in der Hilfe | H4 | **grün** im Test von `src/bootstrap` (der Test liest die Schlusszeile nur als Pfad; die Zeilengleichheit liegt bei `TestHilfeZeilen`, in diesem Lauf nicht gefahren) |
| Einträge `ADMIN_TLS_CERT` und `ADMIN_TLS_KEY` vertauscht (Namen) | H4 | rot, `TestHilfeNamenSindSchluessel` |
| `Standard: 127.0.0.1:8081 (Loopback)` | H4 | rot, `TestHilfeStandardGleichKonfigurationUndHandbuch` |
| Handbuch: `Ohne Angabe ist es `127.0.0.1:8081`` statt `gilt` | H4 | rot, `TestHilfeStandardGleichKonfigurationUndHandbuch` (F-3) |
| Handbuch: zweite Zeile für `DATA_DIR` | H4 | rot, `TestHilfeStandardGleichKonfigurationUndHandbuch` |
| Konfiguration liest `MODE` unter `MODEX` | H4 | rot, `TestHilfeNamenSindSchluessel` |
| Konfiguration liest `LISTEN` unter `LISTENX` | H4 | rot, `TestHilfeNamenSindSchluessel` |
| Konfiguration liest `DATA_DIR` unter `DATA_DIRX` | H4 | rot, `TestHilfeNamenSindSchluessel` |
| Konfiguration liest `PUBLIC_BASE_URL` unter `PUBLIC_BASE_URLX` | H4 | rot, `TestHilfeNamenSindSchluessel` |
| Konfiguration liest `UPSTREAM_URL` unter `UPSTREAM_URLX` | H4 | rot, `TestHilfeNamenSindSchluessel` |
| Konfiguration liest `ADMIN_LISTEN` unter `ADMIN_LISTENX` | H4 | **grün** (F-1) |
| Konfiguration liest `ADMIN_TLS_CERT` unter `ADMIN_TLS_CERTX` | H4 | **grün** (F-1) |
| Konfiguration liest `ADMIN_TLS_KEY` unter `ADMIN_TLS_KEYX` | H4 | **grün** (F-1) |
| Konfiguration liest `ADMIN_ALLOW_PLAINTEXT` unter `ADMIN_ALLOW_PLAINTEXTX` | H4 | **grün** (F-1) |

Nicht selbst gefahren: `make gates` und die einzelnen Gates (der Implementer meldet grün; `make docs-check` lief nach dem Schreiben dieses Reports), die `COPY`-Mutation im `Dockerfile`, `make handbuch-check` und `make katalog-check` (laufen im Gate), jede Mutation am Verhalten bei `Signale` gleich `nil` (F-7).

---

## Findings

Spalten gespiegelt aus dem §Output-Schema des Reviewer-Skills; bei Abweichung gilt der Skill bzw.
`v6.18.1` · `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill.

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Der Beleg von `TestHilfeNamenSindSchluessel` („die Konfiguration meldet einen Verstoß unter diesem Namen") trägt für vier der neun Namen nicht: `liesAdmin` meldet jeden gesetzten Namen mit Präfix `ADMIN_`, der nicht in `gelesen` steht, als nicht unterstützt unter seinem eigenen Namen. Liest die Konfiguration `ADMIN_LISTEN`, `ADMIN_TLS_CERT`, `ADMIN_TLS_KEY` oder `ADMIN_ALLOW_PLAINTEXT` unter einem anderen Namen, bleibt der Test grün (4 von 4 Mutationen), bei den fünf anderen Namen ist er rot (5 von 5). Versagen: die Konfiguration benennt einen Schlüssel um, die Hilfe nennt weiter den alten, und der Test, der nach `SPEC-138` Nr. 12 a „einen erfundenen oder umbenannten Schlüssel" fangen soll, bleibt grün; `make katalog-check` hält das Handbuch, nicht die Hilfe. Der Kommentar des Tests („ein Name, den die Konfiguration nicht liest, meldet keinen") sagt für diese Namen mehr zu, als der Test prüft; die Mutationen des Plans (`MODE`, `DATA_DIR`) nannten kein Element der Klasse `ADMIN_*`. | `SPEC-138` Nr. 12 a; `AGENTS.md` §3.15, §3.17, §3.11 | `src/bootstrap/hilfe_test.go` · `ein Name, den die Konfiguration nicht liest, meldet keinen` | ja — Mutation `ADMIN_LISTEN` zu `ADMIN_LISTENX` in `src/bootstrap/konfig_admin.go`, `go test -run TestHilfeNamen ./src/bootstrap/` bleibt `ok` | Beleg trifft nur einen Teil der Menge (Klasse `ADMIN_*` von der Prüfung des Namens ausgenommen) |
| F-2 | MEDIUM | Die Zusage „die Hilfe trägt keinen Wert aus der Umgebung und nie den Wert eines Tokens" (`SPEC-138` Nr. 3 b; Kopf: der Adapter liest weder Umgebung noch Dateien) hat keinen Fänger: Eine Mutation, die bei gesetztem `ADMIN_TOKEN_FILE` dessen Wert in die Ausgabe schreibt (`os.Getenv` in `Run`), bleibt grün. `TestNurStandardbibliothek` erlaubt `os` (für `os.Signal`), kein Test setzt die Variable, und die Teilzeichenkette `Token` in `TestHilfeZeilen` sieht allein den festen Text. Die Zeile H4 des Plans nennt „kein Token-Wert" mit dem Fänger in `src/bootstrap/hilfe_test.go`; dort steht keine solche Prüfung. Die Prüfung auf `Token` und die Zeilengleichheit fangen dieselbe Mutation (eine Zeile `ADMIN_TOKEN_FILE` im Text) in derselben Funktion; die Zeile H2 nennt nur die Zeilengleichheit. Die Zusage steht weder mit Fänger noch als akzeptiertes Negativ mit Grund, Folge und Maß im Plan. Versagen: eine spätere Änderung gibt einen Wert aus der Umgebung in der Hilfe aus, und kein Test wird rot. | `SPEC-138` Nr. 3 b; `AGENTS.md` §3.15 | `docs/plan/planning/in-progress/slice-cli-hilfe.md` · `kein Token-Wert`; `src/adapters/driving/cli/hilfe_test.go` · `for _, verboten := range` | ja — Mutation C13 (`os.Getenv("ADMIN_TOKEN_FILE")` an der Spitze von `Run`, Ausgabe nur bei gesetztem Wert), alle Tests des Pakets `cli` bleiben `ok` | Zusage ohne Fänger (Umgebungswert in der Ausgabe); Fänger der Zeile H4 falsch zugeordnet |
| F-3 | LOW | `TestHilfeStandardGleichKonfigurationUndHandbuch` verlangt in der Handbuch-Zeile die Form `gilt `<Wert>`` (Wort `gilt`, Wert in Backticks). `SPEC-138` Nr. 12 a sagt „die den Wert als Text trägt" und „ein Wert, der nicht als Text in der Handbuch-Zeile steht, ist Befund des Tests". Die Verschärfung ist sachlich begründet (die Zeile von `ADMIN_ALLOW_PLAINTEXT` trägt `false` schon als Wort in der Bedeutung), steht aber nicht im Vertrag; ein umformuliertes Handbuch (`Ohne Angabe ist es `127.0.0.1:8081``) macht den Test rot, obwohl der Wert als Text dasteht (rot gesehen). Der Plan (L3, H4) nennt die Form ebenfalls nicht. Adresse: Architect (Wortlaut von Nr. 12 a oder Form im Handbuch-Vertrag). | `SPEC-138` Nr. 12 a; `AGENTS.md` §3.15 | `src/bootstrap/hilfe_test.go` · `strings.Contains(z, "gilt `"+e.standard+"`")` | ja — Mutation D1 im Handbuch | Test bindet strenger als der Vertrag |
| F-4 | LOW | Die Klasse „andere Schreibweise der Hilfe" ist an zwei Stellen schmaler als die Zusage „keine Beachtung der Schreibweise" (`SPEC-138` Nr. 2): `TestAblehnungKlasse` kippt je einen Buchstaben, `TestHilfeSchreibweisen` führt 12 Formen; ein Aufruf `--HELP` (alle Buchstaben groß, nur für `help` ist `HELP` in der Liste) und `?` werden als Hilfe angenommen, ohne dass ein Test rot wird. Realistische Fehler (`strings.EqualFold`, `strings.ToLower`, Leerraum entfernen, Präfix) fängt die Suite (rot gesehen); die Lücke verlangt eine Mutation, die genau diese Zeichenfolge annimmt. Der Plan nennt die Prüfgrenze der Klasse nicht als akzeptiertes Negativ. | `AGENTS.md` §3.17 | `src/adapters/driving/cli/kommando_test.go` · `strings.ToUpper(w[i : i+1])`; `src/adapters/driving/cli/hilfe_test.go` · `formen := []string{"Help", "HELP"` | ja — Mutationen C1, C2 | Prüfgrenze einer unbeschränkten Klasse nicht benannt |
| F-5 | LOW | Der Plan ist an zwei Stellen nicht nachgezogen: (a) der Kopf `Berührte Spec-Stellen` nennt `SPEC-210` nicht, obwohl §6 den Konflikt mit `SPEC-210` Nr. 4 a führt (Nullprobe `Ausgangsstand rot` für jede Liste mit einem Paket `src/bootstrap`); (b) die Zeile H2 nennt „25 Zeilen als Unterfälle", der Soll-Text hat 24 Zeilen (`sollZeilen`, ein Unterfall je Zeile; nach dem Quelltext gezählt, nicht ausgeführt). | `AGENTS.md` §3.9 | `docs/plan/planning/in-progress/slice-cli-hilfe.md` · `**Berührte Spec-Stellen:**`; `25 Zeilen als Unterfälle` | nein | Plan-Kopf und Zählung nicht nachgezogen |
| F-6 | INFO | Der offene Punkt aus §6 (der Mutationslauf kopiert je Modul nur `go.mod`, `go.sum`, `src`, `tests`; der Test in `src/bootstrap` liest das Handbuch) ist mit Ausgang *offen* und Adresse Architect eingetragen, wie `AGENTS.md` §3.13 verlangt, und kein Befund dieses Reviews. Folge bis zur Entscheidung: jede Mutationsliste mit einem Paket `src/bootstrap` endet in der Nullprobe mit Exit 2, auch für spätere Slices; die DoD „jedes Risiko aus §6 trägt einen Ausgang" ist offen. Die Mutationen dieses Reviews gegen `src/bootstrap` fuhren im Container von Hand mit dem Handbuch in der Kopie. Hinweis an Architect. | `SPEC-210` Nr. 4 a; `AGENTS.md` §3.13 | `docs/plan/planning/in-progress/slice-cli-hilfe.md` · `Ausgang:** offen, Adresse Architect` | nein | Werkzeug und Test mit verschiedenem Dateibedarf |
| F-7 | INFO | „Signal nicht angemeldet bei Hilfe und Ablehnung" hängt an `Konfig.Signale`: `rufe` und `konfig` übergeben immer ein Fake, und die Zähler `Anmeldungen` und `Abmeldungen` sehen nur dessen Aufrufe. Eine Anmeldung bei der Laufzeit (`signal.Notify` im Pfad der Hilfe, an `k.Signale` vorbei) sähe der Test nicht; nicht mutiert, weil der Vertrag (Nr. 7 a) die Anmeldung über `Signale` oder die Laufzeit offenlässt und kein Fake die Laufzeit zählt. Hinweis, keine erwartete Aktion. | `SPEC-138` Nr. 7 a, 11 | `src/adapters/driving/cli/hilfe_test.go` · `anm: sig.Anmeldungen()` | nein | Fänger sieht nur den austauschbaren Weg |

## Negativbefunde

Die gezielt erfragten Punkte, je mit Ergebnis:

| Bereich | Ergebnis |
|---|---|
| Zeilen H1 bis H8 mit eigener Mutation | geprüft: 21 Mutationen am Paket `cli` (Hilfe-Wörter, Stdout/Stderr, Exit-Code je Randform, `nil`-Writer, Schreibfehler, Paketzustand, Signal, Start-`nil`, Zusatz, letztes Argument), 18 rot, 3 grün (F-2, F-4); 20 Mutationen an Hilfe, Konfiguration und Handbuch für H4, 15 rot, 5 grün (davon 4 in F-1, eine ohne Befund: Zeile hinter der Schlusszeile, Aufgabe der Zeilengleichheit); H3 und H6 über die Elemente des Plans hinaus (Schreibfehler, `nil`-Stderr) rot |
| Randform-Raster `SPEC-138` Nr. 11 | geprüft, ohne Befund außer F-4: jede der zwölf Zeilen hat eine Schleife über ihre Menge (10, 12, 12, 9 Fälle, 24 Fälle der Writer, 1036 Versionen, 3880 Aufrufe); Mengen im Quelltext nachgezählt (3880 = 5 × 768 + 21 umgeschaltete Buchstaben + 19 Präfixe) |
| Zeile *kein Wert eines Tokens* | Befund F-2 |
| `Dockerfile` | geprüft, ohne Befund: eine `COPY`-Zeile in der Stufe `source` mit Kopplung im Kommentar (Zusage, kein Konjunktiv); `.dockerignore` unverändert (`docs/user` ist erlaubt), die Stufe `image` übernimmt nur das Binary aus `build`, das Handbuch erreicht weder Image noch Binary; `test-security` fährt je Binary `-test.run '^TestSicherheit'` im Verzeichnis des Pakets, `TestHilfe*` läuft dort nicht und der relative Pfad löst im Paketverzeichnis auf; kein Geheimnis, kein Gate gelockert (`AGENTS.md` §3.1, §3.6); Folge (Handbuch ändern baut `test`, `build`, `race`, `lint` neu) steht im Plan |
| Handbuch-Zeile `gilt` plus Wert | Befund F-3 (Vertrag sagt „als Text") |
| Handbuch-Prosa und Beispiele | geprüft, ohne Befund: Abschnitt `Aufruf und Version`, Tabelle `Kommandos`, `Unbekanntes Kommando` und `Stand: 2026-12-03` nennen den Ist-Zustand (Kurzhilfe, vier Aufrufe, zweite Zeile der Fehlerausgabe), keine Planung, Chronik oder Kennung; Beispiel-Texte gleich der Konstante in `cli.go` (gelesen; `make handbuch-check` bindet sie am Binary); kein anderer Satz im Handbuch oder in den READMEs nennt den Aufruf ohne Argument als Versionsausgabe |
| Kommentare (`AGENTS.md` §3.7, §3.11) | geprüft: `cli.go`, `hilfe_test.go`, `kommando_test.go`, `Dockerfile` tragen Zusage, Kopplung oder Rang-Zeiger, kein Konjunktiv, kein abwesender Text; Befund nur zum Kommentar in F-1 |
| Katalog (`SPEC-138` Nr. 10) | geprüft, ohne Befund: neue Konstante `help` mit Zeile in der Tabelle `Kommandos`; `--help` und `-h` sind Konstanten mit Strich; der Text der Hilfe ist Raw-String mit Leerraum; keine weitere Konstante in `cli.go` mit Wert `^[a-z]+$` |
| Marke (`SPEC-128`) | geprüft, ohne Befund: `git diff --numstat 76046ee4..2c15b53d` über die vier Pfade des Blocks ergibt 547 (50 + 3, 197, 49 + 32, 216), Marke 1000 |
| Plan-Nachzug (`AGENTS.md` §3.9) | Befund F-5; §1, §3 (Dockerfile-Zeile, Tabelle, Bericht) und §6 (Dockerfile, `SPEC-210`) sind nachgezogen |
| `src/adapters/driving/cli/` (Produktcode) | geprüft: Befunde F-2, F-4 an den Tests; `Run` liest weder Umgebung noch Datei, `istHilfe` vergleicht bytegleich, Ablehnung schreibt genau zwei Zeilen nach `Stderr`, Exit 2 |
| `src/bootstrap/` (Test) | geprüft: Befunde F-1, F-3; Standards (Hilfe, Handbuch-Zeile, doppelte Zeile: 5 Mutationen rot), Beispiel (lädt, `MODE=record` ohne `UPSTREAM_URL` rot) und Pfad der Schlusszeile ohne Befund |
