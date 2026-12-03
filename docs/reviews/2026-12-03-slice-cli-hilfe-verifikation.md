# Verifikation: slice-cli-hilfe — 2026-12-03

**Frage:** Bauen wir es richtig? Geprüft gegen den Plan (DoD, Tabelle H1 bis H8, §6) und den Vertrag, nicht gegen den Bedarf.

**Gegenstand:** Zweig `slice-cli-hilfe` bei `6a80cd5b` (Merge von `main` nach der Fixrunde `908f0acb`); Basis `468de890`. Produktcode `src/adapters/driving/cli/cli.go`, Tests in `src/adapters/driving/cli/` und `src/bootstrap/hilfe_test.go`, `Dockerfile`, Handbuch samt vier Beispielen.
**Rolle:** Verifier, ein Lauf · **Modell:** claude-sonnet-5-5.

**Eingang:** Plan `slice-cli-hilfe` (§1 bis §6, Bericht zu H1 bis H8), Review `2026-12-03-slice-cli-hilfe-review` (F-1 bis F-7), Fixrunde `0159831c` und `908f0acb`, `SPEC-138` Nr. 2 bis 5 und 10 bis 12 (Nr. 12 a in der Form `gilt` plus Wert in Backticks), `SPEC-201` Nr. 5 b, `SPEC-036`, `SPEC-210` Nr. 4 a, `SPEC-122` Nr. 2.

## Verdikt

**Bestanden mit offenen Adressen.** Kein HIGH, kein MEDIUM. Die drei Liefer-Punkte L1 bis L3 sind am gebauten Binary und im Gate belegt; sechs eigene Mutationen (fünf an Elementen, die Plan und Review nicht nennen) und fünf Mutationen am Handbuch sind bis auf zwei Prosa-Fälle rot. Zwei LOW (V-1, V-2) und ein INFO (V-3) gehen an den Architect. Offen aus der DoD sind allein die Closure-Pflichten des Planners (Häkchen, §7, Register, `make gates` als frischer Beleg, siehe unten).

## Eigene Läufe

Alle Container-Läufe unter `flock /tmp/odata-recorder-heavy.lock`; eigene `docker run` mit `--rm --network none --memory=3g --memory-swap=3g --cpus=4`, Container danach entfernt (`docker ps -a` ohne Rest). Host-Last (1 min) beim Abschluss 8,3; Messender: der Verifier.

| Lauf | Ergebnis |
|---|---|
| `make build` (Image `odata-recorder:build`) | grün |
| Binary: `help`, `--help`, `-h`, ohne Argument, `foo`, `start --help`, `version x`, `help x`, `Help`, `--version` (`docker run --entrypoint /out/odata-recorder`) | siehe *Probe am Binary* |
| `make handbuch-check` | Exit 0 (`pruefung handbuch: ok`) |
| `make katalog-check` | Exit 0 |
| Nullprobe: `go test ./src/adapters/driving/cli/ ./src/bootstrap/` auf einer Wegwerfkopie (`go.mod`, `go.sum`, `src`, `tests`, `docs/user`) | beide `ok` (`bootstrap` 174,6 s ohne Cache) |
| Mutationen M1 bis M6 an `cli.go` und `konfig_werte.go`: `go test ./src/adapters/driving/cli/` und `go test -run TestHilfe ./src/bootstrap/`, je in frischer Kopie | je rot (Tabelle unten) |
| Mutationen E1 bis E3, F1, F2 am Handbuch: `docker build --target handbuch` auf Wegwerfkopie des Baums ohne `.git` | E1 bis E3 rot, F1 und F2 grün (V-2) |

`make gates` ist nicht gefahren (Auftrag); die Stufen `test` und `race` des Implementers sind hier nicht belegt (siehe *DoD*, Punkt 4).

## Probe am Binary

Aufrufe am gebauten Binary (`odata-recorder:build`, `/out/odata-recorder`), ohne Netz:

| Aufruf | stdout | stderr | Exit |
|---|---|---|---|
| ohne Argument, `help`, `--help`, `-h` | je 1337 Byte, byte-gleich (`cmp`), beginnt mit `odata-recorder dev`, endet mit Zeilenende | leer | 0 |
| `foo` | leer | `Unbekanntes Kommando: foo` und `Hilfe: odata-recorder help` | 2 |
| `start --help` | leer | `Unbekanntes Kommando: start` und die Hinweiszeile | 2 |
| `version x`, `help x` | leer | erstes Argument in Zeile 1 (`version`, `help`), Hinweiszeile | 2 |
| `Help`, `--version` | leer | erstes Argument unverändert in Zeile 1, Hinweiszeile | 2 |

Gegen `SPEC-138` Nr. 2 bis 5: bytegleicher Vergleich, ein Ausgabestrom je Fall, zwei Zeilen in der Ablehnung, Exit 2. Die Ausgabe ohne Argument gleicht dem Standardausgabe-Block des Beispiels `aufruf-ohne-argument.txt` (Rahmen `$ …`, `--- …` ausgenommen); die Gliederung (1) bis (6) von Nr. 3 b stimmt Zeile für Zeile.

## DoD

| Punkt | Urteil | Beleg |
|---|---|---|
| L1 `cli.go`: Kommando `help`, Schalter, Kurzhilfe, zweite Zeile der Ablehnung, Tests nach Nr. 11; keine Konstante `^[a-z]+$` außer den drei Kommandos | erfüllt | Probe am Binary; `make katalog-check` Exit 0; die Konstanten `hilfe*` und `kurzhilfe` tragen Leerraum und Zeilenenden (Nr. 10); Tests `TestHilfe*` plus Bestand; M1 bis M3, M6 rot |
| L2 Test in `src/bootstrap` nach Nr. 12 a (Namen, `Standard:` dreiseitig, Beispiel lädt, Pfad) | erfüllt | Nullprobe grün; M4 (Standard von `MODE` in der Konfiguration) und M5 (Umgebungswert in der Hilfe) rot in `TestHilfeStandardGleichKonfigurationUndHandbuch` bzw. `TestHilfeOhneUmgebungswerte`; die Handbuch-Zeilen tragen `gilt` plus Wert in Backticks (der Test liest sie) |
| L3 Handbuch nach Nr. 12 b | erfüllt | vier Beispiele, Zeile `help` in `Kommandos`, Abschnitt `Aufruf und Version`, Lösung in `Unbekanntes Kommando` gelesen gegen das Binary; `make handbuch-check` Exit 0; E1 bis E3 rot; die Prosa ist nicht gefangen (V-2) |
| 4. `make gates` grün | nicht belegt | Auftrag verbot den Lauf; belegt hier sind `build`, `handbuch-check`, `katalog-check` und die Pakete `cli` und `bootstrap` (`-run TestHilfe` und Nullprobe). Der Beleg der Stufen `test`, `race`, `lint`, `a-check` und `test-security` liegt beim Implementer und ist nach dem Merge `6a80cd5b` am Stempel `.harness/state/gates-passed.*` zu prüfen; die Frische der Stufen (`CACHED`) nenne ich nicht, weil ich den Lauf nicht gesehen habe |
| 5. Review mit Report | erfüllt | `2026-12-03-slice-cli-hilfe-review`; Befunde unten |
| 6 bis 8. Closure-Notiz, Register, Ausgänge der Risiken | offen | Closure des Planners; §7 ist leer, die Häkchen in §2 fehlen; die Ausgänge in §6 stehen (jede Zeile trägt einen) |

Größenmarke: `git diff --numstat 76046ee4..HEAD` und `468de890..908f0acb` über die vier Pfade des Blocks ergeben beide 629 (Marke 1000), gleich der Angabe.

## Review-Befunde

| Befund | Stand | Beleg |
|---|---|---|
| F-1 (MEDIUM, Beleg der Namen gilt nicht für `ADMIN_*`) | geschlossen | `TestHilfeNamenSindSchluessel` belegt über die Wirkung (Wert im Feld); Plan H4 trägt 9 von 9 rot |
| F-2 (MEDIUM, kein Umgebungswert in der Hilfe geprüft) | geschlossen | `TestHilfeOhneUmgebungswerte`; eigene M5 mit `SERVICE_QUERY_PLUS` rot, eigene M6 mit `HOME` rot schon im Paket `cli` (der Soll-Text-Vergleich) |
| F-3 (LOW, Form des Standards im Handbuch) | geschlossen | `SPEC-138` Nr. 12 a trägt `gilt` plus Wert in Backticks; der Test liest genau diese Form |
| F-4, F-5 (LOW) | geschlossen | Fixrunde `0159831c` |
| F-6 (INFO, Mutationslauf kopiert das Handbuch nicht) | übergeben, nicht Gegenstand | `SPEC-210` Nr. 4 a nennt die Kopie bereits; §6 trägt die Adresse `slice-mutationslauf-handbuch` |
| F-7 (INFO) | ohne Handlung | wie berichtet |

## Zusage · Fänger gegen den Vertrag

Gelesen gegen jede Nummer von `SPEC-138` Nr. 2 bis 5, 10 bis 12 und jede Zeile des Rasters Nr. 11:

| Vertrag | Zeile im Plan | Urteil |
|---|---|---|
| Nr. 2, 3 b (kein Argument, drei Wörter, Exit, Ströme, `Start` und `Signale`) | H1 | gedeckt |
| Nr. 3 b (1) bis (6) | H2, H3 | gedeckt, Klasse der Versionen 1036 |
| Nr. 3 b Namen, `Standard:`, Beispiel, Pfad, kein Token | H4 | gedeckt |
| Nr. 4, Raster Zeilen 4 bis 9 | H5 | gedeckt |
| Nr. 1, Raster Zeile `nil`-Writer und Schreibfehler | H6 | gedeckt |
| Nr. 10, Nr. 12 c | H7 | gedeckt (Katalog, nicht Test) |
| Nr. 12 b Beispiele | H8 | gedeckt |
| Raster Zeile „zwei Aufrufe nacheinander“ (Nr. 9) | keine Zeile; `TestHilfeWiederholung` liegt im Code | Zeile fehlt in der Tabelle (V-1) |
| Nr. 12 b Prosa (Abschnitt `Aufruf und Version`, Lösung in `Unbekanntes Kommando`) | keine Zeile, kein Negativ | ohne Fänger (V-2) |

**Eigene Mutationen** (`AGENTS.md` §3.17; je ein Prozess, ohne Zufall; M1, M2, M4, M5, M6 und E1, E2 an Elementen, die Plan und Review nicht nennen; M3 und E3 an einer genannten Klasse):

| Nr. | Zeile | Menge und Element | Mutation | Ergebnis |
|---|---|---|---|---|
| M1 | H5 | Schreibweisen der Hilfe: `--help` mit Zeilenende dahinter (Menge: jedes Byte hinter dem Wort, Plan: 768 Bytefolgen) | `istHilfe` nimmt zusätzlich `--help\n` | rot: `TestAblehnungKlasse` |
| M2 | H5 | Zahl der Argumente: drei Argumente `x y` hinter `version` und `start` | zweite Zeile nur bei weniger als drei Argumenten | rot: `TestAblehnung`, Unterfälle `S3` (`version x y`) und `S4` (`start x y`) |
| M3 | H2 | Zeile `help` in `Kommandos` ohne `-h` | Text der Zeile gekürzt | rot: `TestHilfeAufrufe`, `TestHilfeZeilen/Zeile_8`, `TestHilfeVersionKlasse` |
| M4 | H4 | Standard von `MODE` in der Konfiguration (Plan nennt vier andere Schlüssel) | `MODE` ohne Angabe gleich `replay` | rot: `TestHilfeStandardGleichKonfigurationUndHandbuch` |
| M5 | H4 | Umgebungsschlüssel `SERVICE_QUERY_PLUS` (Plan nennt vier andere) | hängt `os.Getenv` an die Hilfe | rot: `TestHilfeOhneUmgebungswerte` |
| M6 | H4 | Umgebungsschlüssel außerhalb des Handbuchs (`HOME`) | hängt `os.Getenv("HOME")` an | rot: `TestHilfeAufrufe`, `TestHilfeZeilen`, `TestHilfeVersionKlasse`, `TestHilfeWiederholung` |
| E1 | H8 | drittes Fehler-Beispiel `fehler-version-mit-zusatz.txt` ohne zweite Zeile | Zeile gelöscht | rot: `Fehlerausgabe weicht ab` |
| E2 | H8 | Beispiel `aufruf-start-mit-zusatz.txt` ohne zweite Zeile | Zeile gelöscht | rot: `Fehlerausgabe weicht ab` |
| E3 | H8 | letzte Zeile des Beispiels ohne Argument: `help` ohne `-h` | Text gekürzt | rot: `Standardausgabe weicht ab` |
| F1 | Nr. 12 b | Lösung in `Unbekanntes Kommando` nennt `help` nicht mehr | Satz entfernt | grün: `pruefung handbuch: ok` (V-2) |
| F2 | Nr. 12 b | Abschnitt `Aufruf und Version` nennt `help` und die Schalter nicht mehr | Satz geändert | grün (V-2) |

Die Aussage des Plans zu M5, ein `HOME` bliebe außerhalb des Fängers, trifft nicht zu: der Soll-Text-Vergleich im Paket `cli` fängt jeden nicht leeren Wert, den der Prozess liest.

## Befunde

**V-1 (LOW) — Zusage ohne Zeile in der Tabelle.** Der Vertrag (Nr. 11, Zeile „zwei Aufrufe nacheinander“, Nr. 9) trägt einen Fänger, `TestHilfeWiederholung` liegt im Code, die Tabelle `Zusage · Fänger` in §3 führt keine Zeile dafür (`AGENTS.md` §3.15, §3.9). Folge: keine im Betrieb; die Lesbarkeit der Tabelle für Reviewer und Verifier leidet. Adresse: Planner, bei der Closure eine Zeile ergänzen (Fänger `TestHilfeWiederholung`, die Mutation fährt der Planner oder nennt das Negativ).

**V-2 (LOW) — Prosa von Nr. 12 b ohne Fänger und ohne Negativ.** Der Satz „der Abschnitt `Aufruf und Version` nennt `help` und die Schalter“ und die Lösung „`help`“ im Abschnitt `Unbekanntes Kommando` sind im Vertrag zugesagt (Nr. 12 b), `make handbuch-check` und `make katalog-check` lesen sie nicht (`SPEC-201` Nr. 9 d, Prosa); die Mutationen F1 und F2 sind grün. Die Liste *Ungeprüft* von `SPEC-138` nennt sie nicht (sie nennt allein die Sätze der Kurzhilfe). Nach §3.15 ein MEDIUM, wenn die Zusage gilt; hier LOW, weil die Prosa eines Handbuchs nicht maschinell lesbar ist und die Tabelle `Kommandos` samt Beispielen durch Gates gehalten ist. Adresse: Architect, entweder ein Punkt in *Ungeprüft* von `SPEC-138` (Grund Prosa, Folge: ein Satz kann hinter `help` zurückbleiben, die Beispiele halten die Ausgabe) oder ein Fänger.

**V-3 (INFO) — `SPEC-122` Nr. 2 nennt den Quellstand der Stufe `source` nicht mehr genau.** Nr. 2 (Satz „was die Stufe `source` an Quellen aufnimmt (`go.mod`, `go.sum`, `src/` und `tests/`)“) und das Importverbot (Zeile „führt allein `src/` und `tests/`“) stammen aus der Zeit vor `COPY docs/user/benutzerhandbuch.md`; `SPEC-210` Nr. 4 a und `SPEC-212` nennen die Datei schon. Der Plan führt `SPEC-122` nicht unter *Berührte Spec-Stellen* (`AGENTS.md` §3.9: wer eine Aussage berichtigt, sucht alle Stellen). Wirkung: keine auf Gate oder Test (`go test ./...` liest `docs/` nicht als Paket). Adresse: Architect.

## Handbuch-Prosa gegen Binary (§3.11) und Ist-Zustand (§3.7)

Die Absätze `Aufruf und Version` und `Unbekanntes Kommando` sagen zu, was das Binary tut: die Kurzhilfe ohne Argument und bei `help`, `--help`, `-h`; sie beginnt mit der Versionszeile; `version` gibt allein die Zeile aus; die Fehlerausgabe trägt zwei Zeilen; hinter einem Kommando steht kein Argument. Jede Aussage ist am Binary gesehen (Probe oben). Die Zeile „nennt … eine Auswahl der Einstellungen mit ihren Standardwerten“ gleicht der Hilfe (fünf Schlüssel mit `Standard:`). Keine Planung, Chronik, Kennung oder Welle im geänderten Text; `make handbuch-check` bestätigt die Verbote.

## Offene Adressen

| Adresse | Gegenstand |
|---|---|
| Planner | V-1; Closure (§2 Punkt 6 bis 8, §7), Beleg `make gates` nach dem Merge |
| Architect | V-2, V-3 |
