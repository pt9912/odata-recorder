# Review-Report: slice-redaction-header-query (Redaction in Header-Werten mit URL und in den neuen Query-Namen) — 2026-11-30

**Review-Art:** Code gegen Plan, Spezifikation, Entscheidungen und Hard Rules. Kein Review gegen die DoD (Aufgabe des Verifiers). Genau ein Lauf.

**Gegenstand:** `git diff da9e2b6b...8ba1e00a`.

**Skill:** `.harness/skills/reviewer.md` @ Stand des Zweigs (`8ba1e00a`) · **Modell:** claude-sonnet-5-5 · **Datum:** 2026-11-30

**Eingangs-Kontext:** Plan `slice-redaction-header-query` (§1, §3 mit II1 bis II14, §6); `LH-QA-04`, `LH-FA-14` (Lastenheft 0.15.0, Out-of-Scope), `LH-RB-04`; `SPEC-084`, `SPEC-110` Nr. 6, `SPEC-115` Nr. 3 und 8, `SPEC-116` Nr. 5, `SPEC-135` Nr. 13; `SPEC-041`; `AGENTS.md` §3. Der Diff berührt keine ADR. Ein gelisteter Name hinter `;` ist nicht Gegenstand (Folge-Slice).

**Urteil:** Kein Weg gefunden, der gegen den Wortlaut der URL-Regel einen gelisteten Wert speichert; die Regel ist in allen erzeugten Texten wiederholbar, Record und Replay bilden denselben Match-Key. Kein HIGH. Offen sind ein Klartext-Fall, den keine benannte Grenze trägt (F-1), und die im Code entschiedene Randform aus §6 Nr. 5 (F-2). Beide verlangen nach diesem Review keine Änderung am Code, sondern Wortlaut und Entscheidung.

**Vorgehen.** Je Lauf ein Wegwerf-Container ohne Netz und ohne Mount (`--memory=4g`, `--cpus=4`), einer zur Zeit, unter `flock /tmp/odata-recorder-heavy.lock`; Quellen als Kopie von `8ba1e00a`, Mutationen allein im Container.

- **Eigenes Referenzmodell** aus dem Wortlaut von `SPEC-115` Nr. 8 (Token-Liste, ohne Code des Lesers und ohne das Orakel der Tests), gegen `RedigiereHeader` mit vier Parameter-Mengen in beiden Profilen: 3 000 000 kurze und 150 000 lange Zufallstexte (Abschnitte um 4096 Bytes). Keine Abweichung, zweite Anwendung immer gleich. Dazu 1 500 000 Texte mit zufälligen, in der Konfiguration zulässigen Namen (`/`, `@`, `?`, `.`, `<` und weitere, ohne `//`) in beiden Profilen: immer wiederholbar.
- **Strukturierte URLs** (1 500 000, mit Benutzerangabe, gelisteten Namen in beliebiger `%XX`- und Groß-Schreibweise in Query und Fragment, mehrere URLs in `Link`): kein eingesetzter Wert blieb stehen. Der Generator setzt in `Link` keinen Begrenzer in einen Wert (F-1).
- **Nicht weniger als vorher:** 2 000 000 Texte gegen die alte Redaction von `Location` (Stand `da9e2b6b`) mit der Ausgangsliste und mit `t`: kein Wert, den die alte entfernte, bleibt jetzt stehen (Ausnahme außerhalb dieser Mengen: F-6).
- **Probe am Binary** (eigener Upstream mit rohen Antwortzeilen): alle acht Header in mehreren Schreibungen, doppelte Zeilen, gefaltete Fortsetzungszeile, Trailer, `103 Early Hints`, `%XX`-Namen, Vary über `Referer`, `X-Original-URL`, `Link`; `record`, Verwaltungsschnittstelle, Import, Workspace, `replay`. Unter `DATA_DIR`, auf `stdout`/`stderr` und in den Antworten der Verwaltungsschnittstelle stand kein gelisteter Wert; im Klartext blieben allein die Kontrolle (anderer Header) und die Zeile `Location :` (F-7). `replay` mit anderen Werten und mit dem Marker in der Query: 201, `X-Recorder-Match-Redacted: true`, URL-Header mit Marker und ohne Benutzerangabe.
- **Mutationen** (eigene, 18 gegen `redaktor_url.go`; Generatoren auf Länge 5 verkürzt, ein Überlebender bei Länge 7 nachgefahren): 15 rot; „vorgemerkter Marker bleibt nach Ende der Autorität“ grün bei Länge 5 und rot bei Länge 7 (F-5); „`#` beginnt in der Autorität keinen Namen“ grün und gleichwertig (`#` beendet die Autorität vorher); eine übersetzte nicht und zählt nicht.
- Nicht gefahren: `make gates`, `make test`, `make test-security`, `make test-race`, `make gegenproben`; die Mutationen des Implementers sind nicht wiederholt.

**§6 Nr. 5** (Wert in der Autorität mit `/` oder `?`): Das gebaute Verhalten ist nach diesem Review das richtige. „über `&`, `=` und darin beginnende Werte hinweg“ trägt es, das Orakel im Plan nennt „auch durch Intervalle hindurch“, die andere Lesart verletzt Nr. 8 e (`//&token=/&@` ergäbe im zweiten Durchgang `//`) und entfernt weniger. Es fehlt „außerhalb ersetzter Werte“ im Satz über das Ende der Autorität und ein Beispiel in Nr. 8 f; `SPEC-118` Nr. 13 erbt die Stelle.

**Kürzere Generatorlänge unter dem Detektor:** keine Lockerung nach `AGENTS.md` §3.6. Kein bestehender Fänger und keine Schwelle ändert sich, `make test` führt Länge 7, und die Regel ist eine reine Funktion ohne gemeinsamen Zustand. Schwach ist allein, dass nichts die Länge 7 festhält (F-5).

**Angepasste bestehende Tests:** keine Lockerung. Die geänderten Erwartungen (`Location` mit Parameter im Fragment, `Origin` statt `Referer` als Gegenbeispiel) folgen Nr. 3 und 8; die Listen in `konfig_test.go`, `admin_inspektion_test.go` und im Canary wachsen; die Matrix verliert die Ausnahme für die offenen Namen und vergleicht jetzt die ganze Liste.

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | In `Link` und `Refresh` bleibt der Rest eines gelisteten Werts ab Leerzeichen, Steuerzeichen, `"`, `<` oder `>` stehen, und eine Benutzerangabe mit einem dieser Zeichen bleibt ganz: `Refresh: 0; url=https://app.example/cb?token=abc REST1` wird `…?token=[REDACTED] REST1`, `url=https://u:pa REST2@app.example/` bleibt unverändert. Weder *Ungeprüft* in `SPEC-115` noch die Klartext-Grenzen noch Out-of-Scope von `LH-FA-14` nennen den Fall (dort stehen Namen mit diesen Zeichen und Benutzerangaben mit `/`, `?`, `#`), und die Liste „bleibt manches stehen“ im Handbuch auch nicht. Der Code folgt Nr. 8 c. Versagen: ein Upstream sendet in `Refresh` ein unkodiertes Leerzeichen, das ein Browser annimmt, und der Rest des Geheimnisses liegt im Datenverzeichnis. | `LH-QA-04`, `LH-FA-14`; `AGENTS.md` §3.15 | `spec/spezifikation.md` · „zusätzlich beendet jedes Zeichen bis U+0020, U+007F, `"`, `<` und `>` den Wert und die Autorität“ | ja — Aufruf von `RedigiereHeader`; `TestURLRegelProfile` hält beide Fälle fest | Klartext-Fall außerhalb der benannten Grenzen |
| F-2 | MEDIUM | Eine Randform, die der Vertrag nicht ausdrücklich nennt (ein `/` oder `?` in einem Wert, der in der Autorität beginnt), ist im Code entschieden und mit Goldens festgehalten; §6 Nr. 5 trägt „Ausgang: offen“. Das Verhalten hält dieses Review für richtig (oben); offen ist der Wortlaut von Nr. 8 b und die Zeile in Nr. 8 f. | `AGENTS.md` §3.12, §3.16 | `docs/plan/planning/in-progress/slice-redaction-header-query.md` · „Gebaut ist: ein `/` oder `?` in einem Wert, der in der Autorität beginnt, beendet sie nicht“ | nein | Randform im Code entschieden |
| F-3 | LOW | Eine Adresse ohne Pfad in einem Query-Wert, gefolgt von einem nicht gelisteten Parameter mit `@`, verliert den Host und den Parameter ohne Marker: `…/authorize?redirect_uri=https://app.example&login_hint=user@corp.example` wird `…/authorize?redirect_uri=https://corp.example`. Beim Abspielen zeigt `Location` auf die Domain der Mailadresse. Nr. 8 b verlangt es so; die Folge im Betrieb in `SPEC-115` und im Handbuch nennt den Wegfall des Hosts allein für einen gelisteten Namen. | `LH-RB-04` | `docs/user/benutzerhandbuch.md` · „Liegt das `@` im Wert eines Namens der Liste, bevor der Pfad der Adresse beginnt“ | ja — Aufruf von `RedigiereHeader` | Folge im Betrieb steht nicht im Handbuch |
| F-4 | LOW | Der Satz sagt zu, eine Anfrage finde denselben Austausch, „auch wenn sich allein ein Parameter-Wert“ in einem Header aus `MATCH_VARY_HEADERS` unterscheidet; das gilt allein für Werte der Namen aus der Liste. | `LH-RB-04` | `docs/user/benutzerhandbuch.md` · „auch wenn sich allein ein Parameter-Wert oder die Benutzerangabe in einem Header mit Adresse“ | ja — Aufruf von `BildeSchluessel` | Handbuch sagt mehr zu als der Vertrag |
| F-5 | LOW | Nichts hält die Prüflänge 7 fest: `urlZaehle` rechnet das Soll aus `urlPrueflaenge` und vergleicht 59 753 112 nur, wenn die Länge 7 ist. Mit Länge 5 bleiben die URL-Tests grün, und die Mutation „vorgemerkter Marker bleibt nach Ende der Autorität“ überlebt, weil kein Golden zwei Autoritäten nacheinander mit Marker in der ersten führt. | `AGENTS.md` §3.10, §3.15 | `src/hexagon/model/redaktor_url_test.go` · „if l == 7 && n != 59753112“ | ja — Mutation bei Länge 5 und 7 | Prüfgrenze nicht festgehalten |
| F-6 | INFO | Ein konfigurierter Name mit `?` wurde in der Query von `Location` bisher geschwärzt und wird es nicht mehr (`http://h/p?a?b=REST5` bleibt). Die Grenze ist bestätigt (Lastenheft, `SPEC-115` *Ungeprüft*) und im Handbuch genannt. | `LH-FA-14` | `src/hexagon/model/redaktor_url.go` · „func (l *urlLeser) liesName(c byte, begrenzer bool)“ | ja — Aufruf von `RedigiereHeader` | Bestätigte Grenze verkleinert früheren Schutz |
| F-7 | INFO | Nicht aus diesem Diff, an den Architect: eine Antwortzeile `Location : …` (Leerzeichen vor dem Doppelpunkt) bleibt unter dem Namen mit Leerzeichen und steht im Klartext im Datenverzeichnis (an der Probe gesehen). Für die Namen aus `REDACT_HEADERS` ist dieselbe Wirkung zu erwarten, nicht gemessen. | `LH-QA-04` | `src/hexagon/model/redaction.go` · „case redigiert[asciiKlein(name)]:“ | ja — Probe am Binary | Kopfzeilenname außerhalb der Token-Form |
| F-8 | INFO | Der Kopfkommentar sagt eine Speichergrenze zu, die kein Test prüft; der Plan führt sie als akzeptiertes Negativ. Der Folge-Slice baut auf ihr auf, und der Zustand des Lesers wäre über `export_test.go` erreichbar. | `AGENTS.md` §3.11 | `src/hexagon/model/redaktor_url.go` · „höchstens den Namen bis zur Grenze und den Abschnitt der Autorität“ | nein | Kommentar sagt Ungeprüftes zu |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/hexagon/model` | geprüft, bis auf F-1, F-5, F-7 und F-8 ohne Befund: Namen, Werte, Autorität, überlappende und erst entstehende `//`, Grenze 4096, Änderungsmeldung, Wiederholbarkeit, Vorrang von `REDACT_HEADERS` |
| `src/hexagon/services/record`, `services/replay` | geprüft, ohne Befund: beide Aufrufstellen redigieren, Upstream und Client sehen die Originale, Replay und Import bilden den Key über dieselbe Funktion; die zweite Anwendung auf gespeicherte Header ändert nichts |
| `src/bootstrap` | geprüft, ohne Befund: 13 Namen, `//` als `ODR-E2001`, einzelnes `/` gültig; die Fänger führen Anfang, Mitte, Ende, allein und neben gültigen Einträgen |
| `tests/e2e` | gelesen, nicht gefahren, ohne Befund: Zahlen als Literale, Matrix gegen die wirksame Liste |
| `spec/spezifikation.md`, `harness/vertraege`, `harness/README.md` | geprüft, bis auf F-1 und F-2 ohne Befund: Zahlen 106, 303, 41, 247 stimmen mit den Literalen der Tests überein; die `*Stand:*`-Sätze zu Nr. 3, `SPEC-110` Nr. 6 und der Redaction nennen den gelieferten Stand |
| `docs/user/benutzerhandbuch.md` | geprüft, bis auf F-1, F-3 und F-4 ohne Befund |
| `docs/plan/planning` | geprüft, bis auf F-2 ohne Befund: Größenmarke 1159 deckt sich mit `git diff --numstat` über die Pfade des Blocks; der Folge-Slice führt die Übernahme der URL-Regel |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 2 |
| LOW | 3 |
| INFO | 3 |

**Finding-Klassen dieses Laufs:** Klartext-Fall außerhalb der benannten Grenzen · Randform im Code entschieden · Folge im Betrieb steht nicht im Handbuch · Handbuch sagt mehr zu als der Vertrag · Prüfgrenze nicht festgehalten · Bestätigte Grenze verkleinert früheren Schutz · Kopfzeilenname außerhalb der Token-Form · Kommentar sagt Ungeprüftes zu

## Verdikt

**Merge-blockierend:** ja, bis F-1 und F-2 entschieden sind. F-1 geht an den Architect (benennen und dem fachlichen Owner vorlegen, oder die Regel schärfen), F-2 an den Architect (Wortlaut und Beispiel); kein Verhalten des Codes widerspricht dem geltenden Wortlaut. F-3 bis F-5 sind Nachzüge im Handbuch und in den Tests.
