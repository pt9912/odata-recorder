# Review-Report: slice-metadata-xml-typen — 2026-12-02

**Review-Art:** Code — Diff gegen Plan, Spezifikation, Entscheidungen und Hard Rules; nicht gegen die DoD.

**Gegenstand:** `3f863dea..a08bc706`; Slice-Commit `a08bc706`.

**Skill:** `.harness/skills/reviewer.md` @ `c3741274` ·
**Modell:** claude-opus-5-5 · **Datum:** 2026-12-02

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

- Plan `slice-metadata-xml-typen` (§1 bis §4, §3 mit Tabelle *Zusage · Fänger* X1 bis X13 und N1 und der Tabelle der Mutationen, §6 mit Raster und Zusatztabelle)
- `spec/lastenheft.md`: `LH-FA-06`, `LH-FA-14`, `LH-FA-17`, `LH-FA-18`, `LH-QA-04` (der ungeschwärzte Durchgang darf nur enger werden)
- `spec/spezifikation.md`: `SPEC-118` Nr. 2, Nr. 3 a bis d, Nr. 6, 7, 9; `SPEC-127` Nr. 7 a, 8 g; `SPEC-046` Nr. 3; `SPEC-170` Nr. 6; `SPEC-175` Nr. 4 b; `SPEC-198` Nr. 4
- Keine ADR im Diff oder in der Commit-Nachricht genannt; der Slice ändert keine Entscheidung einer ADR.
- `AGENTS.md` (Hard Rules, besonders §3.9, §3.11, §3.15 bis §3.18)

**Eigene Läufe** (Container aus dem Image der Stufe `test`, ohne Netz, 4 GiB ohne Swap, 4 CPU, Wegwerfkopie aus `git archive a08bc706`, je Lauf unter der gemeinsamen Sperre; Skripte und Probe im Scratchpad, auf dem Host lief keine Toolchain; kein Lauf unter dem Detektor):

- Ohne Mutation: `TestEdmx…`, `TestXMLTyp`, `TestBodyEdmx`, `TestBodyTyp`, `TestBodyGrenze`, `TestBodyEingabeFehler`, `TestBodyLeer` grün.
- Zehn eigene Mutationen an Elementen, die Plan und Bericht nicht nennen, je gegen das ganze Paket `src/hexagon/model` (m1, m8, m9, m10 zusätzlich gegen `src/hexagon/services/record/...`); Tabelle unten.
- Probe am gebauten Binary (`go build ./src/bootstrap/main`, Start mit `start` über Umgebungsvariablen, Admin-Schnittstelle mit Token, eigene Upstream-Attrappe auf der Schleife): je Fall `record`, `GET /odata/$metadata`, Session schließen, Import, bei 201 Workspace und `mock` auf demselben Datenverzeichnis; danach `grep -r` nach der Canary im Datenverzeichnis.
- Rohbytes von `src/hexagon/services/record/capture/faelle_test.go` gegengelesen (`LC_ALL=C grep -P`, `od -c`).

**Eigene Mutationen:**

| Nr. | Mutation (redaktor.go) | Ergebnis |
|---|---|---|
| m1 | `ende()` nimmt den Zustand *im Namen* als Ende an (`<Edmx` als ganzer Body) | grün (model, record) |
| m2 | Klassenprüfung des Präfixes ab dem zweiten Byte, das erste nur gegen Ziffer, `-`, `.` | grün |
| m3 | im Präfix ist allein `:` verboten | grün |
| m4 | Großbuchstaben im Präfix verboten | grün |
| m5 | nach `--` im Kommentar führt ein weiteres `-` aus dem Zustand heraus (`--->` schließt nicht) | grün |
| m6 | `-` ist ein weiteres Entscheidungsbyte | rot (`TestEdmxWurzel`) |
| m7 | im Vorlauf gilt `0x0C` als Leerraum | grün |
| m8 | `ende()` nimmt den Zustand nach `<` als Ende an | grün (model, record) |
| m9 | `ende()` nimmt die Zustände nach `<!` und `<!-` als Ende an | grün (model, record) |
| m10 | `ende()` nimmt den Zustand nach dem ersten BOM-Byte als Ende an | grün (model, record) |

**Ergebnis der Probe am Binary:**

| Fall (Upstream auf `/$metadata`) | beobachtet |
|---|---|
| Version `4.0`, `text/xml`, Wurzel `edmx:Edmx` | Client 200 `text/xml`; Session `complete`; Import 201; `mock` 200 `application/xml`, Body byte-gleich |
| Version `2.0`, `application/atom+xml`, Wurzel `edmx:Edmx` | Client 200; Session `complete`; Import 201; `mock` 200 `application/xml`, Body byte-gleich |
| `application/xml`, Wurzel `edmx:Edmx` (Bestand) | wie `text/xml` |
| Atom-Feed mit Canary, `application/atom+xml` | Client erhält den Feed; `ODR-E2401` auf der Fehlerausgabe; Session `incomplete`; Import 422; Canary nicht im Datenverzeichnis |
| HTML-Fehlerseite mit `DOCTYPE` und Canary, Status 500, `application/xml` | Client erhält 500; `ODR-E2401`; Session `incomplete`; Import 422; Canary nicht im Datenverzeichnis |
| `DOCTYPE` mit internem Teil und Canary vor einer Wurzel `edmx:Edmx`, `application/xml` | Client 200; `ODR-E2401`; Session `incomplete`; Import 422; Canary nicht im Datenverzeichnis |

Das beobachtete Verhalten deckt sich mit Schritt 3 des Rundlaufs, der Zeile `Bodies` und dem Absatz zu Atom im Handbuch, auch mit der Folge für Version `4.0` (`text/xml` wird importierbar, ein `$metadata` ohne Wurzel `Edmx` wird nicht gespeichert).

---

## Findings

Spalten nach dem §Output-Schema des Reviewer-Skills (`v6.18.1` · `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill).

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | `SPEC-118` Nr. 3 c sagt für jedes Ende des Stroms vor dem Entscheidungsbyte `mismatch` zu, „auch `<Edmx` als ganzer Body“; kein Test endet den Strom im Namen, nach `<`, nach `<!` oder `<!-` oder nach dem ersten BOM-Byte, und m1, m8, m9, m10 bleiben über `model` und `record` grün. Unter m1 wird ein sauber endender Body `…<edmx:Edmx` zu `none` mit leerer Ausgabe, statt verworfen zu werden, ohne dass ein Test rot wird; Fälle am Ende des Stroms gibt es nach dem zweiten BOM-Byte, im Leerraum, im Kommentar und in der Anweisung, für mindestens 5 der 12 Zustände nach dem ersten Byte fehlt einer. | `AGENTS.md` §3.15 (Allaussage als Schleife), `LH-QA-04` | `src/hexagon/model/redaktor.go` · `func (e *edmxPruefer) ende() *UnsicherFehler {`; `src/hexagon/model/redaktor_edmx_test.go` · `func edmxStroeme()` | ja — Mutation m1 gegen `make test` | Allaussage über die Zustände des Automaten ohne Schleife |
| F-2 | MEDIUM | Die Menge des Präfixes (`SPEC-118` Nr. 3 b: ASCII-Buchstaben, Ziffern, `_`, `-`, `.`, Bytes ab `0x80`; erstes Byte keine Ziffer, kein `-`, kein `.`) ist in X3 nur mit Kleinbuchstaben und als verbotenes Byte nur mit `:` (innen) und Ziffer, `-`, `.` (vorn) geführt. m2 und m3 lassen `<@a:Edmx` bzw. `<a=b:Edmx` als Wurzel ungeschwärzt durch, m4 weist `<Ns:Edmx` ab; alle drei bleiben grün. | `AGENTS.md` §3.15, §3.17 | `src/hexagon/model/redaktor_edmx_test.go` · `gueltig := []string{"Edmx", "edmx:Edmx"` | ja — Mutationen m2 bis m4 gegen `make test` | Fänger führt nur eine Form der Eingabe |
| F-3 | MEDIUM | Nr. 3 a sagt für den Vorlauf „jedes andere Byte ist das Verstoßbyte“ und schließt den Kommentar „am ersten `-->`“; X5 führt von den übrigen Bytes nur Text, `&`, `NUL`, `{` und die BOM-Formen, und kein Baustein enthält mehr als zwei `-` vor `>`. m7 (`0x0C` als Leerraum, ein weiterer Durchgang) und m5 (`--->` schließt nicht) bleiben grün. | `AGENTS.md` §3.15 (beide Seiten jeder Grenze), `LH-QA-04` | `src/hexagon/model/redaktor_edmx_test.go` · `verstoesse := []string{"<!DOCTYPE edmx -->"`; `func edmxBausteine() []string {` | ja — Mutationen m5 und m7 gegen `make test` | Fänger schmaler als Zusage |
| F-4 | LOW | §3 führt `redaktor_pfad_test.go` als *update* und als `pfad` im Block; der Diff ändert die Datei nicht, ihr EDMX-Fall trägt schon `<edmx:Edmx>`. | `AGENTS.md` §3.9 | `docs/plan/planning/in-progress/slice-metadata-xml-typen.md` · `` `redaktor_url_body_test.go`, `redaktor_pfad_test.go` unter `src/hexagon/model` `` | nein | Plan nennt eine Änderung, die der Diff nicht hat |
| F-5 | LOW | Zeile X13 der Tabelle nennt „Am Binary“; der Fänger `TestMetadataXMLTypRundlauf` fährt die Komposition im Prozess (`bootstrap.Build`), nicht das gebaute Binary. Die Probe dieses Reviews am Binary sah das zugesagte Verhalten (Tabelle oben). | `AGENTS.md` §3.11 | `docs/plan/planning/in-progress/slice-metadata-xml-typen.md` · `\| X13 \| Am Binary:` | nein | Plan nennt mehr als der Test |
| F-6 | INFO | Zum offenen Punkt in §6 (Zelle „`src` ungelesen (Nr. 3)“), unabhängig gelesen: Nr. 2 setzt die leere Eingabe vor den Typ und verlangt damit einen Read; der Code liest genau einen und schreibt nichts, X2 prüft höchstens einen Read. Die Zelle nennt einen Ort, dessen Wortlaut sie nicht trägt (`AGENTS.md` §3.16); Adresse bleibt der Architect. | `AGENTS.md` §3.16 | `docs/plan/planning/in-progress/slice-metadata-xml-typen.md` · `` `typ`, `src` ungelesen (Nr. 3) `` | nein | Rasterzelle ohne tragenden Wortlaut |
| F-7 | INFO | `faelle_test.go`, nach Angabe des Auftrags per Heredoc ergänzt: die Rohbytes tragen außer ASCII nur `ä`, `ö`, `ü`, `ß` als UTF-8, kein BOM, NBSP, CR oder Steuerzeichen, keine Folge aus Backslash und `u`, die Datei endet mit LF; die Fixtures des Slice sind ASCII-Konstanten. Der Weg des Schreibens liegt außerhalb des Diffs und ist ein Punkt für die Closure, nicht für dieses Review. | `AGENTS.md` §3.18 | `src/hexagon/services/record/capture/faelle_test.go` · `func TestEdmxGepackt(t *testing.T) {` | ja — `make zeichen-check` | Schreibweg außerhalb der Werkzeuge |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/hexagon/model/xmltyp.go` | geprüft, ohne Befund: die Menge steht allein in `XMLTyp`, Redaktor (`klassifiziereBody`) und Import (`medientypPasst`) rufen sie; sonst nennt kein Produktcode `text/xml` oder `atom+xml`, `application/xml` nur als Typ der Auslieferung im Mock (`SPEC-198` Nr. 4) |
| `src/hexagon/model/redaktor.go` (Automat) | geprüft: Vorlauf, Wurzel, Entscheidungsbytes und Präfix-Regel gegen Nr. 3 a und b gelesen; Grenze (Prüfung vor dem Anhängen des Bytes 16 385, `zu_gross` bei `MaxBytes` bis 16 384 kommt aus dem gekürzten Chunk zuerst), nichts nach `dst` vor dem Urteil (der gehaltene Vorlauf geht erst nach dem Entscheidungsbyte in den Ausgabepuffer), Zerlegung in Reads (Zustand liegt im Typ, nicht im Read) und `ausgabe` beim ersten Write ohne Befund; Befunde F-1 bis F-3 betreffen die Fänger |
| `LH-QA-04` (nur enger) | geprüft, ohne Befund: ungeschwärzt geht nur noch ein Body mit Wurzel `Edmx` oder `<p>:Edmx` durch; Feed, Fehlerseite, `DOCTYPE` verworfen, am Binary ohne Canary in der Ablage; die Matrix von `make test-security` bleibt laut Plan bei ihren Zahlen (nicht selbst gefahren) |
| `src/hexagon/services/baselineimport` | geprüft, ohne Befund: `inhaltstypOK` liest den Medientyp über `model.XMLTyp`, `charset` wie bisher; die bestehenden Fälle von E3 vergleichen nie zwei verschiedene Medientypen und behalten ihre Zusage |
| angepasste bestehende Fixtures (`redaktor_test.go`, `redaktor_url_body_test.go`, `aufnahme_test.go`, `capture/writer_test.go`, `export_test.go`) | geprüft, ohne Befund: kein Fall lockert seinen Fänger; die BOM-Fälle tragen `<Edmx/>` hinter dem Verstoß, der Verstoß bleibt die Ursache; `TestBodyEingabeFehler` prüft jetzt beide Seiten des Entscheidungsbytes; `/a/x/$metadata` in `aufnahme_test.go` scheitert jetzt allein am Pfad |
| `src/hexagon/services/record`, `tests/integration` | geprüft: X11 und X12 führen Canary und Rohbytes der Ablage; X13 siehe F-5 |
| `spec/spezifikation.md` | geprüft, ohne Befund: allein die *Stand*-Sätze entfallen, eine Zeile der Änderungs-Tabelle; kein Widerspruch zwischen den Straten |
| `docs/user/benutzerhandbuch.md` | geprüft, ohne Befund: Schritt 3, Zeile `Bodies`, Absatz zu Atom und `ODR-E6004` entsprechen dem Verhalten am Binary, samt Folge für Version `4.0` und Typ des Mock |
| Plan §6, Zeile der Stufe `race` vor dem Slice | nicht geprüft (Adresse Planner; volle Läufe unter dem Detektor lagen außerhalb dieses Laufs) |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 3 |
| LOW | 2 |
| INFO | 2 |

**Finding-Klassen dieses Laufs:** Allaussage über die Zustände des Automaten ohne Schleife · Fänger führt nur eine Form der Eingabe · Fänger schmaler als Zusage · Plan nennt eine Änderung, die der Diff nicht hat · Plan nennt mehr als der Test · Rasterzelle ohne tragenden Wortlaut · Schreibweg außerhalb der Werkzeuge

## Verdikt

**Merge-blockierend:** ja — drei MEDIUM (F-1 bis F-3); der Closure-Trigger des Plans verlangt Review ohne offenes MEDIUM. Kein Befund betrifft das Verhalten des Binary: der Durchgang ist am Binary enger geworden, wie `LH-QA-04` verlangt; die Befunde betreffen Zusagen von `SPEC-118` Nr. 3 ohne Fänger.

**Übergabe:** Findings an den Implementer; F-6 an den Architect (offen in §6); F-5 berührt den Liefer-Punkt „Am Binary belegt“ der DoD, den der Verifier prüft. Die Finding-Klassen gehen in die Closure §7. Dieser Report ersetzt keine Verifikation.
