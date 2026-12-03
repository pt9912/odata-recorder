# Slice slice-cli-hilfe: Kurzhilfe im Binary (`help`, `--help`, `-h`, Aufruf ohne Argument)

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** ohne Welle — keine Closure-Bedingung außer der DoD dieses Slice (`modul-06-roadmap.md` §Wann Arbeit eine Welle braucht); er ist ein Teil des Pakets `cli` samt Handbuch und hängt an keiner offenen Welle.

**Bezug:** [LH-QA-05](../../../../spec/lastenheft.md#lh-qa-05--bedienbarkeit-und-fehlerdiagnose) (Bedienbarkeit; Lastenheft unverändert, der Vertrag ist eine Frage der Spezifikation). Keine aktive ADR trägt die Kommandos des Binary.

**Berührte Spec-Stellen:** `SPEC-138` (Nr. 2, 3, 4, 5, 10, neu 11 und 12) · `SPEC-201` Nr. 5 b · `SPEC-110` (Eingang) · `SPEC-036` (Randformen des Aufrufs) · `SPEC-200` (Beispiele gegen das Binary, unverändert) · `SPEC-210` Nr. 4 a (der Mutationslauf kopiert das Handbuch nicht mit, §6).

**Verantwortlich:** —

**Autor:** Architect. **Datum:** 2026-12-03.

---

## 1. Ziel und Abgrenzung

**Ziel:** Wer `odata-recorder` ohne Argument oder mit `help`, `--help` oder `-h` aufruft, sieht eine Kurzhilfe (Kommandos, wichtigste Einstellungen, Verweis aufs Handbuch) mit Exit 0, und ein unbekanntes Kommando nennt `help`.

Der Vertrag ist vor dem Code in `SPEC-138` Nr. 2 bis 5 und 10 bis 12 entschieden (Aufruf ohne Argument = Kurzhilfe mit der Versionszeile oben; Ablehnung mit zweiter Zeile `Hilfe: odata-recorder help`; Raster der Randformen in Nr. 11).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Weitere Schalter oder Optionen (`--version`, `-v`, `help <Kommando>`) — der Anlass ist die fehlende Hilfe; jede weitere Option ändert `SPEC-110` und `SPEC-201` Nr. 5 b erneut.
- Vollständige Liste der Einstellungen in der Hilfe (aus dem Katalog erzeugt) — der Adapter liest keine Konfiguration (`SPEC-138` Kopf), rund 50 Schlüssel verfehlten die Kurzhilfe, das Handbuch führt die Liste und `make katalog-check` hält sie; die Auswahl hält der Test von L2.
- Änderung des Standardarguments `start` im Image und des Verhaltens von `start` — die Hilfe berührt `SPEC-322` nicht (der Eintrittspunkt bleibt, `docker run <Image> help` wirkt über das ersetzte Standardargument).
- Eine URL im Binary — Entscheidung des Orchestrators (2026-12-03): der Verweis auf `docs/user/benutzerhandbuch.md` genügt; die Beispielzeile bleibt `LISTEN=127.0.0.1:9000 odata-recorder start`. Beide Fragen sind damit entschieden, keine steht offen.
- Der Hinweis in `README.md` und im Release-Text — Bestand, kein Vertrag; eine Zeile bei Gelegenheit, kein Gate hängt daran.

## 2. Definition of Done

Drei Liefer-Punkte:

- [x] **L1** `src/adapters/driving/cli/cli.go`: Kommando `help`, Schalter, Kurzhilfe, zweite Zeile der Ablehnung nach `SPEC-138` Nr. 2 bis 5, 10; Tests nach dem Raster von Nr. 11, Zeile für Zeile; kein Wert der Form `^[a-z]+$` außer den drei Kommandos als Konstante.
- [x] **L2** Test in `src/bootstrap` nach `SPEC-138` Nr. 12 a: jeder Name der Einstellungen der Hilfe ist ein Schlüssel der Konfiguration, jeder `Standard:` gleicht dem Wert der Konfiguration bei leerer Umgebung und dem Text der Handbuch-Zeile des Schlüssels, das Beispiel lädt, der Pfad der Schlusszeile liegt im Repo.
- [x] **L3** Handbuch nach `SPEC-138` Nr. 12 b: Beispiel `aufruf-ohne-argument.txt` mit der ganzen Kurzhilfe, Abschnitt `Aufruf und Version`, Zeile `help` in `Kommandos`, jeder `Standard:` der Hilfe als Text in der Handbuch-Zeile des Schlüssels (`Einstellungen`), zweite Zeile in den drei Fehler-Beispielen und im Beispiel `start x`, Lösung im Abschnitt `Unbekanntes Kommando`.
- [x] `make gates` grün (insbesondere `make test`, `make a-check`, `make lint`, `make handbuch-check`, `make katalog-check`, `make test-security` unverändert).
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor (`.harness/skills/reviewer.md`), kein Self-Review.
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register fortgeschrieben oder „keine Beobachtung angefallen“ in §7.
- [x] Jedes Risiko aus §6 trägt einen Ausgang.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/adapters/driving/cli/cli.go` | update | Konstante `help`, Wahl der drei Hilfe-Wörter und des leeren Arguments, Kurzhilfe als eine Konstante mit Zeilenenden, zweite Zeile der Ablehnung (`LH-QA-05`) |
| `src/adapters/driving/cli/kommando_test.go`, neu `hilfe_test.go` | update, neu | Raster `SPEC-138` Nr. 11; Soll-Text Zeile für Zeile (Nr. 12 a); bestehende Fälle um die zweite Zeile erweitert; die Mengen des Bestands nennen die Hilfe-Wörter nicht mehr als Verstoß (`TestAblehnung` 97 statt 100 Fälle, `TestAblehnungKlasse` 3880 statt 1558 durch die drei Hilfe-Wörter als Wörter der Klasse, `TestWriterRandformen` 24 statt 18 mit `help`; `TestVersionAusgabe` 5 statt 10, der Aufruf ohne Argument ist die Hilfe) |
| `src/bootstrap/hilfe_test.go` | neu | Schlüssel der Hilfe gegen die Konfiguration, `Standard:` gegen Konfiguration und Handbuch-Zeile, Beispiel lädt, Pfad der Schlusszeile (Nr. 12 a) |
| `Dockerfile` (Stufe `source`) | update | `COPY docs/user/benutzerhandbuch.md`: der Test in `src/bootstrap` liest das Handbuch, und die Stufe kannte bis dahin nur `src/` und `tests/`; `.dockerignore` lässt `docs/user` schon zu; Folge: eine Änderung des Handbuchs baut die Stufen `test`, `build`, `race` und `lint` neu |
| `docs/user/benutzerhandbuch.md`, `docs/user/beispiele/aufruf-ohne-argument.txt`, `aufruf-start-mit-zusatz.txt`, `fehler-unbekanntes-kommando.txt`, `fehler-version-mit-zusatz.txt` | update | Nr. 12 b; dasselbe Commit wie die Konstante, sonst rot (`make handbuch-check`, `make katalog-check`) |

Nicht anzufassen, aber zu prüfen: `tools/gegenproben/handbuch.go` (das Ersatz-Binary ist ein Fake und antwortet für sich), `tests/` und `tools/` rufen das Binary nirgends ohne Argument (gesehen: `grep` nach dem Aufruf, nur das Handbuch-Beispiel liest die Ausgabe).

**Zusage · Fänger** (Mutation und roter Test trägt der Implementer nach dem Lauf ein, `AGENTS.md` §3.10; die Randformen stehen in `SPEC-138` Nr. 11, die Zeilen dort sind die Zusagen):

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| H1 | ohne Argument, `help`, `--help`, `-h`: gleiche Kurzhilfe, Exit 0, stderr leer, `Start` und `Signale` nicht gerufen | `TestHilfeAufrufe`: Schleife über 5 Aufrufe (`nil`, leere Liste, 3 Wörter) × `Start` gesetzt und `nil` = 10 | je Wort aus der Wahl streichen (3); ohne Argument zurück auf `version`; die Hilfe ruft `Start`; die Hilfe meldet Signale an; Ausgabe nach stderr; Exit 1: je rot in `TestHilfeAufrufe` (8 von 8) | andere |
| H2 | Text der Hilfe Zeile für Zeile (Nr. 3 b (1) bis (6)) | `TestHilfeZeilen`: Soll-Text-Vergleich, eine Zeile je Prüfung (24 Zeilen als Unterfälle, nach `sollZeilen` gezählt) | jede der 19 Textzeilen ändern (19), 4 Zeilen entfernen, jede der 4 Leerzeilen entfernen, das Zeilenende am Schluss entfernen, `ADMIN_TOKEN_FILE` in eine Zeile setzen: 29 von 29 rot in `TestHilfeZeilen` | andere |
| H3 | erste Zeile = Zeile von `version`, `Version` unverändert (leer, Leerraum) | `TestHilfeVersionKlasse`: die Klasse der Werte von `Version` (1035 aus `TestVersionKlasse`: jedes Byte allein, davor, dahinter, in der Mitte, Mehrbyte, Längen, Formatfolgen) und die leere Version = 1036, je mit `nil` und `help`, Rest gleich dem Text mit `1.2.3` | `Version` kürzen; leere Version zu `dev`; Leerraum am Ende trimmen: 3 von 3 rot (die leere Version stand zuerst nicht in der Klasse: die Mutation „leer zu `dev`“ blieb grün, bis `""` aufgenommen war) | andere |
| H4 | Namen der Einstellungen sind Schlüssel; `Standard:` gleich Konfiguration und Handbuch-Zeile; Beispiel lädt; Pfad gültig; kein Token-Wert | `src/bootstrap/hilfe_test.go` (dreiseitiger Vergleich Hilfe · Konfiguration · Handbuch): `TestHilfeNamenSindSchluessel` (9 Namen, Beleg ist die Wirkung: mit gültigem Wert unter diesem Namen geladen liefert die Konfiguration keinen Verstoß und den Wert im Feld des Schlüssels; ein Verstoß unter dem Namen belegt nichts, weil die Konfiguration jeden nicht gelesenen Namen mit dem Präfix `ADMIN_` unter seinem eigenen Namen meldet), `TestHilfeOhneUmgebungswerte` (kein Wert aus der Umgebung in `help`, `--help`, `-h`, ohne Argument und in der Ablehnung: jeder Schlüssel der Tabelle `Einstellungen` des Handbuchs, je auf einen Marker gesetzt, rund 50 Schlüssel), `TestHilfeStandardGleichKonfigurationUndHandbuch` (5 Schlüssel mit Standard, Soll aus `LadeKonfiguration(nil)` und aus `gilt` plus Wert in Backticks in der Handbuch-Zeile), `TestHilfeBeispielLaedt`, `TestHilfeSchlusszeilePfad`; die Stufe `source` des `Dockerfile` trägt das Handbuch in den Test-Container | jeden der 9 Namen in der Konfiguration unter einem anderen Namen lesen (9 von 9 rot, darunter die vier `ADMIN_*`); je ein Umgebungswert (`ADMIN_TOKEN_FILE`, `ADMIN_TLS_KEY`, `SERVICES_FILE`, `LISTEN`) in die Hilfe und in die Ablehnung anhängen (5 von 5 rot in `TestHilfeOhneUmgebungswerte`); `Standard:` je Schlüssel falsch (5), fehlend (`MODE`), zu viel (`UPSTREAM_URL`); Standard der Konfiguration ändern (4: `LISTEN`, `DATA_DIR`, `ADMIN_LISTEN`, `ADMIN_ALLOW_PLAINTEXT`); Handbuch-Zeile ändern (5) oder entfernen (`LISTEN`); Beispiel auf `0.0.0.0` und ohne `start` (2); Pfad falsch; `COPY` des Handbuchs im `Dockerfile` entfernen: alle rot im benannten Test (22 von 22 bei `go test` im Container, die `COPY`-Mutation mit `make test`) | andere |
| H5 | Ablehnung: erste Zeile nennt das erste Argument, zweite `Hilfe: odata-recorder help`, stdout leer, Exit 2, für jede Zelle von Nr. 11 | `TestHilfeZusatz` (12), `TestHilfeSchreibweisen` (12), `TestHilfeHinterKommando` (9), `TestHilfeGrossKlein` (Klasse: jede Groß-/Kleinschreibung der drei Hilfe-Wörter, 31, und `?`, `/?`, `-?`, `--?`, 4 = 35; Prüfgrenze: Zeichenfolgen ohne Bezug zu einem Hilfe-Wort trägt allein die Klasse des Bestands, deren Bytes vor, hinter und neben den fünf Wörtern und deren echte Präfixe), die Fälle des Bestands (`TestAblehnung` 97, `TestAblehnungKlasse` 3880 aus 5 Wörtern × 768 Bytefolgen, Groß-/Kleinschreibung und echten Präfixen) | zweite Zeile entfernen (je Test); `--help x` als Hilfe annehmen; Präfix, `-H`, `HELP`, ` help`, `hElp` als Hilfe annehmen; Hilfe-Wort hinter `version` oder `start` annehmen; Ablehnung nach stdout, mit Exit 1, mit Signalanmeldung; Text der Zeile ändern: je rot im benannten Test (18 von 18); `--HELP`, `HeLp`, `HELP`, `--hElp`, `?`, `-?`, `--?` als Hilfe annehmen: 7 von 7 rot in `TestHilfeGrossKlein` (die Mutation mit `/?` scheiterte am Skript, nicht am Test, und ist nicht gefahren) | andere |
| H6 | `nil`-Writer und Schreibfehler ändern den Exit-Code nicht | `TestWriterRandformen` (Writer {nil, Fehler} × Seite × Kommando {version, help, foo, start} = 24) | Exit-Code der Hilfe und der Ablehnung vom Schreibfehler abhängig machen; `nil`-Writer ohne Ersatz: 3 von 3 rot | andere |
| H7 | keine Konstante mit Wert `^[a-z]+$` außer `start`, `version`, `help` | `make katalog-check` (neue Konstante ohne Zeile: Art 7) | Konstante `record` in `cli.go` anlegen: rot, Ausgabe `katalog: Kommandos: record fehlt im Handbuch` | andere |
| H8 | Handbuch trägt Hilfe, Fehlerzeilen und `help` | `make handbuch-check` am gebauten Binary, `make katalog-check` | Zeile `Aufruf: odata-recorder [Kommando]` im Beispiel ändern: rot, `Standardausgabe weicht ab`; Zeile `help` aus der Tabelle `Kommandos` entfernen: rot, `katalog: Kommandos: help fehlt im Handbuch` | andere |
| H9 | zwei Aufrufe nacheinander im selben Prozess sind unabhängig, gleiche Ausgabe (Nr. 9, Nr. 11 Zeile „zwei Aufrufe nacheinander“): `help` zweimal, dann `version` | `TestHilfeWiederholung` (3 Aufrufe: die Ausgaben des ersten und zweiten `help` gleich dem Soll-Text, die von `version` gleich der Versionszeile; nach der Closure ergänzt, der Test liegt seit dem Code im Slice) | Paketvariable, die den zweiten Aufruf der Hilfe leer lässt: rot in `TestHilfeWiederholung` (1 von 1, Planner, Closure, ein Prozess in `odata-recorder:test` ohne Netz, `--memory=3g`, unter `flock`, keine Rate: deterministisch); dieselbe Mutation fing der Reviewer auch in `TestHilfeAufrufe`, `TestHilfeZeilen` und `TestHilfeVersionKlasse`; „`help` bei `Start` gleich `nil` verwirft die Ausgabe“ (Reviewer): rot in `TestHilfeAufrufe` und `TestHilfeWiederholung` | andere |

**Bericht zu H1 bis H8** (Implementer, 2026-12-03): Mutationen H1, H2, H3, H5 und H6 fuhr `sh tools/harness/mutationslauf.sh` (Image `odata-recorder:test`, `MUTATIONSLAUF_SPEICHER=3g`, unter `flock`; Klasse `andere`, 1 Prozess je Mutation, kein Detektor, daher keine Rate: jede Mutation ist ein deterministischer Test, kein Fänger fängt mit Wahrscheinlichkeit): 61 Mutationen, 61 rot (60 im ersten Lauf, davon 59 rot und eine grün: „leere `Version` zu `dev`“, weil `""` nicht in der Klasse stand; nach der Aufnahme von `""` rot, zusammen mit „Leerraum am Ende trimmen“). Mutationen H4 (16 am Code von `cli.go` und der Konfiguration, 6 am Handbuch) fuhr ein Skript im Container ohne Netz, mit `--memory 3g`, Baum schreibgeschützt eingehängt, je Fall frische Kopie und ein `sed` (Grund: der Mutationslauf kopiert je Modul nur `go.mod`, `go.sum`, `src` und `tests`, das Handbuch fehlt, die Nullprobe von `src/bootstrap` meldet `Ausgangsstand rot`): 22 von 22 rot im benannten Test. Die `COPY`-Mutation im `Dockerfile` fuhr `make test`: rot mit `Handbuch: open ../../docs/user/benutzerhandbuch.md: no such file or directory`. H7 und H8 fuhren `make katalog-check` und `make handbuch-check`: rot wie oben. Klassen: Aufrufe der Hilfe (10), Ablehnung (97 + 3880 + 12 + 12 + 9), `Version` (1036), Schreibweisen (Elemente je Wort: 768 Bytefolgen, 4 bis 7 umgeschaltete Buchstaben, echte Präfixe), Standards (5 Schlüssel), Namen (9). Eine Mutation am Datenrennen gibt es nicht (keine Nebenläufigkeit im Vertrag).

## 4. Trigger

**Start** (`next` → `in-progress`): kein Vorgänger; er läuft neben jedem anderen Slice, der `cli.go` und das Handbuch nicht berührt.

**Marke und Schnitt** (Planner, Start 2026-12-03, [SPEC-128](../../../../harness/vertraege/SPEC-128-groessenmarke.md) Nr. 1): 8 Zeilen `andere` (H1 bis H8), keine `nebenläufig`, `fakes` 0, `produktcode` 100 (Konstante und Wahl der Hilfe-Wörter rund 30, Kurzhilfe als Text rund 50, zweite Zeile der Ablehnung rund 20); Schätzung 740, Marke 1000; keine Schnittfrage, kein Schnitt. Basis `76046ee4` (reiner Move-Commit; der Zweig entsteht nach dem Start-Commit). Metrik: Summe aus Einfügungen und Löschungen von `git diff --numstat 76046ee4..<letzter Commit des Slice>` über die Pfade des Blocks, Tests eingeschlossen; `docs/` (Handbuch, Beispiele) zählt nicht (`SPEC-128` Nr. 3 m).

```groessenmarke
pfad: src/adapters/driving/cli/cli.go
pfad: src/adapters/driving/cli/kommando_test.go
pfad: src/adapters/driving/cli/hilfe_test.go
pfad: src/bootstrap/hilfe_test.go
produktcode: 100
fakes: 0
basis: 76046ee4
schaetzung: 820
marke: 1200
ersetzt: 1000 | Zeile H9 (zwei Aufrufe nacheinander, SPEC-138 Nr. 11) bei der Closure in die Tabelle aufgenommen: 9 Zeilen `andere` statt 8, Schätzung 820 statt 740; der Fänger lag seit dem Code im Slice, die Zeile fehlte in §3; die ältere Marke rechnete die kleinere Tabelle, gesetzt nach dem ersten Code-Commit; die Messung (629) liegt unter beiden Marken
```

**Ersetzung der Marke** (Planner, Closure 2026-12-03): die Verifikation fand die Zeile „zwei Aufrufe nacheinander“ des Rasters (`SPEC-138` Nr. 11) ohne Zeile in §3 (V-1); mit H9 hat die Tabelle 9 Zeilen `andere`, *S* = 80·9 + 100 = 820, Marke 100 · ⌈135·820 / 10000⌉ = 1200. Der Block trägt die neue Marke mit `ersetzt` und Grund; der Schnitt bleibt entfallen (keine Schnittfrage).

**Rückführungen — vorab benannt:**

- `in-progress` → `next`: die Marke ist überschritten; der vorab benannte Schnitt ist L3 (Handbuch), zuletzt in eigenem Commit geschrieben. Er ist kein sauberer Schnitt (L1 und L3 teilen den Text der Hilfe und dürfen nicht getrennt landen, sonst ist `make handbuch-check` rot); bei Überschreitung zählt der Planner neu.
- `in-progress` → `open`: ein Konflikt mit einem Slice, der `cli.go` oder das Handbuch zugleich ändert.

## 5. Closure-Trigger

DoD vollständig, `make gates` grün, Review und Verifier je einmal, Closure-Notiz mit Lerneintrag geschrieben, dann reiner `git mv` nach `done/`.

## 6. Risiken und offene Punkte

Randformen: sie stehen als Raster in `SPEC-138` Nr. 11, jede Zeile mit Ort und Fänger; eine Zelle ohne Ort gibt es nicht. Entscheidet der Implementer eine Form, die dort fehlt, hält er an und gibt sie an den Architect zurück (`AGENTS.md` §3.12, §3.13).

- Die Ausgabe ohne Argument ändert sich für jeden Leser, der die ganze Standardausgabe als Version nahm — **Ausgang:** entfallen: im Repo liest nur das Handbuch-Beispiel sie (gesehen an `tests/`, `tools/`, `Dockerfile`, `harness/`); außerhalb des Repos ist `version` der Weg, die erste Zeile bleibt gleich; Begründung in `SPEC-138` Nr. 2.
- Die Hilfe driftet hinter die Schlüssel der Konfiguration — **Ausgang:** entfallen: der Test von Nr. 12 a prüft die Namen; die Sätze sind benannt *Ungeprüft* (`SPEC-138`), akzeptiertes Negativ mit Grund.
- Eine neue Konstante in `cli.go` mit Wert `^[a-z]+$` (etwa für eine Betriebsart) macht `make katalog-check` rot — **Ausgang:** entfallen: `SPEC-138` Nr. 10 verbietet sie, der Katalog fängt sie; rot gesehen (H7).
- Die Stufe `source` des `Dockerfile` kopiert `docs/user/benutzerhandbuch.md`, damit der Test von `SPEC-138` Nr. 12 a das Handbuch liest; im Plan stand die Datei nicht, der Vertrag nennt die Handbuch-Zeile als Quelle. Eine Änderung des Handbuchs baut dadurch die Stufen `test`, `build`, `race` und `lint` neu — **Ausgang:** entfallen: Folge benannt, Fänger gesehen (H4, `COPY` entfernen: rot).
- Der Mutationslauf (`SPEC-210` Nr. 4 a) kopiert je Modul nur `go.mod`, `go.sum`, `src` und `tests`; `src/bootstrap/hilfe_test.go` liest `docs/user/benutzerhandbuch.md` und bricht dort: die Nullprobe jeder Liste mit einem Paket `src/bootstrap` meldet `Ausgangsstand rot` und Exit 2 — **Ausgang (F-6):** übergeben, Adresse `slice-mutationslauf-handbuch` (der Architect wählte die Kopie der Datei durch den Mutationslauf; der Nehmer führt die Sendung in seiner DoD, sein §1 schließt sie nicht aus). Bis dahin fährt man Mutationen in `src/bootstrap` von Hand im Container mit dem Handbuch in der Kopie.
- **Review `2026-12-03-slice-cli-hilfe-review`** (Reviewer, 2026-12-03): F-1 (MEDIUM, der Beleg der Namen gilt nicht für die vier Schlüssel `ADMIN_*`), F-2 (MEDIUM, keine Prüfung gegen einen Umgebungswert in der Hilfe; H4 nennt „kein Token-Wert" mit falschem Fänger), F-3 bis F-5 (LOW), F-6 und F-7 (INFO) — **Ausgang:** F-1, F-2, F-4, F-5 behoben in der Fixrunde (Mutationen in H4 und H5 rot gesehen, §3); F-3 entschieden (der Architect berichtigt `SPEC-138` Nr. 12 a: die Handbuch-Zeile trägt den Standard als `gilt`, Leerzeichen, Wert in Backticks; der Test ist damit gedeckt; Quelle: Commits 935ca305 und def04e16 auf dem Zweig `v2-vertraege-1`, auf main nach dem Merge); F-6 übergeben (siehe oben); F-7 (INFO) ohne Handlung.
- **Verifikation `2026-12-03-slice-cli-hilfe-verifikation`** (Verifier, 2026-12-03; bestanden mit offenen Adressen, kein HIGH, kein MEDIUM): V-1 (LOW, Zeile „zwei Aufrufe nacheinander“ ohne Zeile in §3) — **Ausgang:** behoben bei der Closure: Zeile H9 in §3, Marke in §4 mit Grund ersetzt. V-2 (LOW, Prosa von Nr. 12 b ohne Fänger und ohne Negativ) und V-3 (INFO, `SPEC-122` Nr. 2 nennt den Quellstand der Stufe `source` nicht mehr genau) — **Ausgang:** übergeben, Adresse Architect (kein Slice; beide Punkte betreffen die Spezifikation, `SPEC-138` *Ungeprüft* bzw. `SPEC-122` Nr. 2).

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

**Closure** (Planner, 2026-12-03, Zweig `slice-cli-hilfe`; geprüfter Code-Stand `908f0acb` (Fixrunde), danach allein Plan, Register und der Merge von `main` `6a80cd5b`; `git merge main` bei der Closure war ohne Wirkung, `main` ist Vorfahr des Zweigs). Geliefert ([LH-QA-05](../../../../spec/lastenheft.md#lh-qa-05--bedienbarkeit-und-fehlerdiagnose)): `odata-recorder` ohne Argument, mit `help`, `--help` und `-h` zeigt die Kurzhilfe (Versionszeile, Kommandos, neun Einstellungen mit den Standards, Beispiel, Verweis aufs Handbuch) mit Exit 0; ein unbekanntes Kommando nennt in einer zweiten Zeile `help` (Exit 2); `src/bootstrap/hilfe_test.go` hält Namen, Standards und Beispiel der Hilfe gegen Konfiguration und Handbuch; das Handbuch trägt Beispiel, Abschnitt und Zeile `help`.

**Prüfrunden** (je einmal): Review `2026-12-03-slice-cli-hilfe-review` (2 MEDIUM F-1 und F-2, LOW F-3 bis F-5, INFO F-6 und F-7); F-1, F-2, F-4 und F-5 in der Fixrunde behoben (`0159831c`, `908f0acb`), F-3 vom Architect entschieden (`SPEC-138` Nr. 12 a), F-6 übergeben, F-7 ohne Handlung. Verifikation `2026-12-03-slice-cli-hilfe-verifikation` auf `6a80cd5b`: bestanden mit offenen Adressen (V-1 LOW an den Planner, behoben bei dieser Closure: Zeile H9 in §3, Mutation vom Planner rot gesehen; V-2 LOW und V-3 INFO an den Architect).

**Gates:** `make gates` Exit 0 im Arbeitsbaum am Stand `27a613fe` (Commit mit H9, Marke und Register; Stempel auf dem Hash des Baums, nicht committet); die Stufen `test` (306 s), `race` (392 s), `lint` und `handbuch` liefen frisch, keine kam aus dem Cache. `make groessenmarke` grün (siehe Größe), `make docs-check` grün im selben Lauf. Nicht gefahren: ein Lauf der CI, Merge nach `main` und Push (Integrationsschritt).

**Größe** (`SPEC-128` Nr. 9): Messung 629 von Marke 1200 (`git diff --numstat 76046ee4..HEAD` über die Pfade des Blocks, gleich `make groessenmarke`); 629 ÷ 1200 = 0,52, im Band von 0,45 bis 1,00, keine Meldung an den Architect; Ende ÷ *S* = 0,77. Messpunkt: `zeilen=9 nebenlaeufig=0 fakes=0 produktcode=100 schaetzung=820 marke=1200 messung=629`; Stand `Ende`, Produktcode von Hand gemessen 53 Zeilen in `cli.go` (50 Einfügungen, 3 Löschungen) gegen erwartete 100. Die Marke 1000 des Starts ist bei der Closure ersetzt (§4, `ersetzt`): H9 stand nicht in der Tabelle.

**Lerneintrag** (`modul-05-planning-harness.md` §Closure- und Lerneintrag-Regeln; keine Regel ist verkörpert, darum kein Anker; kein Eintrag des Registers erreicht mit diesem Slice die Schwelle von 3×, ohne verkörpert zu sein):

- Neu, 1×, nicht verkörpert: ein Test belegt „der Name wird gelesen“ mit der Meldung eines Verstoßes statt mit der Wirkung, und ein zweiter Weg der Konfiguration (Prüfung auf nicht gelesene Namen mit dem Präfix `ADMIN_`) meldet denselben Verstoß unter demselben Namen; für vier von neun Namen blieb die Mutation „unter anderem Namen lesen“ grün (F-1). Die Frage „welcher andere Weg erzeugt die Beobachtung, die der Test als Beleg nimmt?“ gehört vor den Beleg; der Fix liest die Wirkung (Wert im Feld). `BEO-REPO/beleg-ueber-verstoss-den-ein-zweiter-weg-ebenfalls-meldet` steht bei 1×.
- Neu, 1×, nicht verkörpert: ein Test liest eine Datei außerhalb von `src` und `tests`, und die Wegwerfkopie des Mutationslaufs enthält sie nicht (F-6); die Adresse `slice-mutationslauf-handbuch` liegt in `open/`. `BEO-REPO/test-liest-datei-ausserhalb-der-kopie-des-mutationslaufs` steht bei 1×.
- Gezählt, bereits verkörpert, keine neue Regel: F-1 und F-4 (Allaussage mit Fänger an einem Teil der Menge, jetzt 9×: `BEO-REPO/allaussage-an-jeder-stelle-mit-faenger-an-erster-und-zweiter-stelle`, verkörpert in `AGENTS.md` §3.15); F-2, V-1 und V-2 (Zusage, Raster-Zeile oder Satz ohne Fänger bzw. ohne Zeile, jetzt 105×: `BEO-REPO/vertrag-sagt-mehr-zu-als-ein-gate-prueft`); V-3 (Aussage berichtigt, eine tragende Stelle bleibt, jetzt 74×: `BEO-REPO/berichtigung-erreicht-nicht-jede-stelle`, `AGENTS.md` §3.9). Die Regeln stehen und trafen den Implementer trotzdem; ein Sensor ist nicht möglich: welche Menge „jeder Name“ meint und welche Stelle eine Aussage trägt, steht allein im Wortlaut des Vertrags.
- Gezählt, 2×, nicht verkörpert: `BEO-REPO/marke-nach-dem-ersten-code-commit-ersetzt` (Marke bei der Closure ersetzt, weil eine Zeile der Tabelle fehlte); unter der Schwelle.
- Benannte Spec-Lücken: `SPEC-138` Nr. 12 a verlangte „als Text“, der Test band strenger (F-3), vom Architect berichtigt; `SPEC-138` *Ungeprüft* nennt die Prosa von Nr. 12 b nicht (V-2) und `SPEC-122` Nr. 2 den Quellstand der Stufe `source` nicht mehr genau (V-3), beide beim Architect.

**Register:** je eine Datei `evidence/slice-cli-hilfe.md` in `BEO-REPO/beleg-ueber-verstoss-den-ein-zweiter-weg-ebenfalls-meldet` (neu, 1×), `BEO-REPO/test-liest-datei-ausserhalb-der-kopie-des-mutationslaufs` (neu, 1×), `BEO-REPO/allaussage-an-jeder-stelle-mit-faenger-an-erster-und-zweiter-stelle`, `BEO-REPO/vertrag-sagt-mehr-zu-als-ein-gate-prueft`, `BEO-REPO/berichtigung-erreicht-nicht-jede-stelle` und `BEO-REPO/marke-nach-dem-ersten-code-commit-ersetzt`. Ohne Eintrag: F-5 und F-7 (einmalige Nachführung, ohne Handlung).

**Risiko-Ausgänge** (§6): entfallen: Ausgabe ohne Argument, Drift der Hilfe hinter die Schlüssel, neue Konstante `^[a-z]+$`, Stufe `source` kopiert das Handbuch. Weiter offen: keines. Übergeben (Ausgang der Zeilen mit eigener Adresse, kein Wert des Dreiers): F-6 an `slice-mutationslauf-handbuch`; V-2 und V-3 an den Architect.

**Sendung** (`AGENTS.md` §3.13): F-6 geht an `slice-mutationslauf-handbuch` (`open/`): dessen §1 schließt die Sendung nicht aus („weitere Dateien unter `docs/` (nur die eine)“ meint die Handbuch-Datei), seine DoD trägt sie (Datei kopieren, Nullprobe von `src/bootstrap` besteht) und sein Start verlangt `done/` dieses Slice; keine neue Sendung. V-2 und V-3 gehen an den Architect, kein Slice, kein Nehmer.

**Paarungen:** Anker: kein Feld `liegt in`, nichts zu paaren. Folge-Slice: `slice-mutationslauf-handbuch` besteht als Datei in `open/`. Register: jede genannte Kennung besteht als Verzeichnis mit nicht leerem `evidence/`.

**Abweichung zu §5:** keine; Merge, Push und der Lauf der CI gehören dem Integrationsschritt. **Roadmap:** der Eintrag unter *In Arbeit* entfällt.

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** berührt ist die Sub-Area `*` (`REPO`, Greenfield); sie ist nicht zu grob für diesen Schnitt (ein Paket, ein Test, ein Handbuch-Abschnitt).

**Vorgelagert — offene Beobachtungen sichten:** das Register `docs/plan/planning/observations/` ist durchgegangen: keine Beobachtung zu Kommandozeile oder Hilfe, keine Treffer.

Alle berührten Sub-Areas GF.
