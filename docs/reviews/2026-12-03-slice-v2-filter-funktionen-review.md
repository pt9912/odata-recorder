# Review-Report: slice-v2-filter-funktionen — 2026-12-03

**Review-Art:** Code — Diff gegen Plan, Spezifikation, Entscheidungen und Hard Rules; nicht gegen die DoD.

**Gegenstand:** `6247f16a..c632590d` (Commits `39cdb6c6`, `c632590d`; 21 Dateien).

**Skill:** `.harness/skills/reviewer.md` · **Modell:** claude-sonnet-5-5 · **Datum:** 2026-12-03

> **Zitier-Form:** Kennung, nicht Adresse; ein Befund nennt Datei und wörtliches Kurzzitat.

**Eingangs-Kontext:**

- Plan `slice-v2-filter-funktionen` (§3 mit *Zusage · Fänger* F1 bis F19, N1, *Umsetzung* mit Mengen, Mutationstabelle, Raten und Negativen N2 bis N4; §6 mit Raster und den zwei Zusatztabellen)
- `spec/lastenheft.md`: `LH-FA-17`, `LH-FA-08`, `LH-QA-05`, `LH-QA-04`
- `spec/spezifikation.md`: `SPEC-173` Nr. 9 a bis h, `SPEC-165` Nr. 4, `SPEC-164`, `SPEC-170` Nr. 2 und 3, `SPEC-196` Nr. 4 e, `SPEC-191` Nr. 2 d und *Ungeprüft*, `SPEC-127` Nr. 10
- [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)
- `AGENTS.md` §3.7, §3.9 bis §3.18

**Eigene Läufe** (Container aus dem Image `odata-recorder:race`, ohne Netz, 3 GiB ohne zusätzlichen Swap, 4 CPU, Wegwerfkopie des Arbeitsbaums, je Lauf unter der gemeinsamen Sperre; Skripte und Probe im Scratchpad; der Arbeitsbaum des Implementers blieb unberührt, der Container ist entfernt):

- Ohne Mutation: `urlparserv2` ganz, `src/bootstrap` ganz und `src/adapters/driven/odata/...` ganz: grün; `gofmt -l` leer, `go vet` über `odata/...`, `bootstrap` und `tests/...` ohne Meldung. Die Stufen unter `tests/integration/` fuhr der Review nicht (Binary-Bau); belegt ist dort nur, dass sie übersetzen und `go vet` sie annimmt.
- 22 eigene Mutationen an `filter.go`, je ein Prozess gegen das ganze Paket `urlparserv2`; Tabelle unten.
- Detektor: F15 mit `go test -race -c`, danach je Lauf ein Prozess mit `-test.count=1`.

**Eigene Mutationen** („rot“ nennt die Zahl der roten Tests des Pakets):

| Nr. | Zusage | Mutation | Ergebnis |
|---|---|---|---|
| M1 | F5 | `maxFunktionsname` 11 auf 10 (`substringof` zu lang) | rot, 13 |
| M2 | F5 | `len(t.text) >` auf `>=` (Längengrenze um eins verschoben) | rot, 13 |
| M3 | F6 | `!t.vorKlammer` aus `funktionsname` entfernt | rot, 2 (`TestFlFunktionLeerraum`, `TestFlFunktionLesart`) |
| M4 | F1, F7 | `endswith` in der Behandlung mit einem Argument (Typ `FilterFunktion1`) | rot, 8 |
| M5 | F2 | Vertauschung nur bei `startswith` | rot, 10 |
| M6 | F12 | Aufruf von `name2` zählt nicht zur Tiefe | rot, 1 (`TestFlTiefeAufruf`) |
| M7 | F3 | Argument von `name1` nur bis `and` | rot, 2 |
| M8 | F3 | `Zweites` nur bis `eq` | rot, 2 |
| M9 | F3 | `Erstes` nur bis `lt` | rot, 2 |
| **M10** | **F7, F9** | **die Prüfung auf das `,` nach dem ersten Argument entfernt** | **grün über das ganze Paket (MEDIUM)** |
| M11 | F9 | die Prüfung auf `)` am Ende des Aufrufs entfernt | rot, 2 |
| M12 | F8 | `komma` nach dem `,` nicht auf `false` gesetzt | grün, gleichwertig (INFO 2) |
| M13 | F7 | Klasse bei fehlendem `,` `literal` statt `wert` | rot, 1 |
| M14 | F9 | Klasse bei fehlender `)` `literal` statt `wert` | rot, 1 |
| M15 | F9 | `klammern` nach dem Aufruf nicht abgebaut | rot, 1 |
| M16 | F12 | `tiefe` nach dem Aufruf nicht freigegeben | rot, 1 |
| M17 | F2 | Vertauschung nur bei `endswith` | rot, 6 |
| M18 | F12 | `not` zählt nicht zur Tiefe | rot, 2 |
| M19 | F12 | `maxFilterTiefe` 32 auf 33 | rot, 5 |
| M20 | F1 | `toupper` nicht in der Menge der Namen | rot, 7 |
| M21 | F8 | `komma` im zweiten Argument wahr | grün, gleichwertig (INFO 2) |
| M22 | F8 | `komma` im Argument von `name1` wahr | grün, gleichwertig (INFO 2) |

Elemente, die die Tabelle des Plans nicht nennt: M1, M2, M4 bis M10, M13, M14, M17 bis M22 (Achsen: Name, Stelle des Arguments, Grenzwert der Länge und der Tiefe, Art des Verstoßes). Die übrigen (M3, M11, M12, M15, M16) liegen nah an Mutationen des Plans.

**Probe zu M10** (Wegwerfkopie, Aufruf von `LeseFilter`): ohne Mutation sind `substringof('a') Name)` und `startswith(Id) 'a')` `wert`; mit der Mutation sind es lesbare Bäume (`FilterFunktion2{substringof, 'a', Name}` und `FilterFunktion2{startswith, Id, 'a'}`). `substringof('a'))` und `substringof('a'Name)` bleiben in beiden Fassungen Fehler.

**Rate F15** (Messender: der Reviewer; Container 4 CPU, 3 GiB; Last des Hosts 5,5 vor und 5,2 nach dem Lauf): Mutation „Puffer der Argumente als Variable des Pakets“ (Zuweisung `rvPuffer = append(rvPuffer[:0], knotenWert)` am Ende von `aufruf`): `-race`, `-test.count=1 -test.run TestGleichzeitigFunktionen`, je ein Prozess: rot in 20 von 20 Prozessläufen; das ganze Paket unter `-race`: rot in 20 von 20; ohne die Mutation grün in 20 von 20 (Kontrolle). Die Angabe des Plans (20 von 20) stimmt.

## Findings

### MEDIUM

- `kategorie`: MEDIUM
- `quelle`: `AGENTS.md` §3.15 (Fänger führt nur eine Form der Eingabe), `SPEC-173` Nr. 9 d (Raster *Trenner und Schluss*, Zelle `,` fehlt)
- `pfad`: `src/adapters/driven/odata/urlparserv2/filter.go` · `if p.z.peek().art != tokKomma {`; Fänger `src/adapters/driven/odata/urlparserv2/fl_funktion_test.go` · `TestFlFunktionStelligkeit`
- `befund`: Die Zusage „fehlendes `,` ist `wert`“ hat nur Fälle, die auch ohne die Prüfung `wert` ergeben (`substringof('a')`, weil dahinter nichts mehr zu lesen ist). Wird die Prüfung entfernt (M10), bleibt das ganze Paket grün, und `substringof('a') Name)` sowie `startswith(Id) 'a')` sind lesbare Aufrufe; der Fänger führt keinen Text, in dem hinter der `)` ein Operand folgt.
- `verifizierbar`: ja (M10 gegen `make test`; Probe oben)
- `klasse`: Fänger der Randform „Trenner fehlt“ führt nur die Form ohne Fortsetzung

### LOW

- `kategorie`: LOW
- `quelle`: `AGENTS.md` §3.13 (offene Entscheidung steht in §6 mit Ausgang *offen* und Adresse), §3.12
- `pfad`: `docs/plan/planning/in-progress/slice-v2-filter-funktionen.md` · `F6: hinter einer Zeichenkette ist anderer Leerraum neben`
- `befund`: Die Abweichung zwischen `SPEC-173` Nr. 9 c („anderer Leerraum neben `,` ist `wert`“) und dem Code (hinter einer Zeichenkette `literal`, nach `SPEC-164` Nr. 4 a) steht nur als Zeile unter den akzeptierten Negativen in §3; §6 trägt weder Zeile noch Ausgang *offen* noch Adresse. Die Aussage selbst stimmt: der Fänger (`TestFlFunktionLeerraum`) führt beide Formen (`wert` hinter `Id`, `literal` hinter `'a'`, je Tab und U+00A0, 3 Namen × 2 Zeichen × 3 Stellen).
- `verifizierbar`: nein (Plan-Befund)
- `klasse`: Offene Spec-Ungenauigkeit ohne Adresse in §6

- `kategorie`: LOW
- `quelle`: `AGENTS.md` §3.15 (akzeptiertes Negativ nennt das Maß), §3.9
- `pfad`: `docs/plan/planning/in-progress/slice-v2-filter-funktionen.md` · `N1 | Akzeptiertes Negativ: der Inhalt des Kapitels im Handbuch`
- `befund`: Das Maß „5 von 5 Aussagen ohne Fänger“ zählt fünf Gruppen; das Kapitel führt darüber hinaus Aussagen, die N1 nicht nennt (Folge der Argumente und `contains` außerhalb, Typprüfung erst beim Auswerten mit `400`, Folge eines Syntaxfehlers hinter einer unbekannten Funktion, Fehlerklasse bei falscher Stelligkeit, Byte-Vergleich, `trim` auf `White_Space`, `ß`). Der Review las diese gegen Code und Spezifikation: sie stimmen, und mehrere haben am Binary oder im Paket einen Fänger (zum Beispiel `ne true` in `TestV2Funktionen`, falsche Formen mit `400`); N1 sagt also zu wenig über die Menge, nicht zu viel über die Fänger.
- `verifizierbar`: nein
- `klasse`: Maß eines akzeptierten Negativs zählt eine Teilmenge

### INFO

1. **F19 (adressiert, kein Befund).** Die Aussage des Implementers stimmt. `SPEC-127` Nr. 10 lässt eine Property, die nur redigiert beobachtet ist, unbekannt maskiert (weder Payload noch `selected_properties`); ein Filter über ihr endet nach `SPEC-196` Nr. 4 a mit `ODR-E6003` vor der Auswertung. Der Ersatz `TestV2FunktionMaskiert` begrenzt die Zusage ehrlich: Kopf des Tests („der Fall `500` `ODR-E9001` … ist über den Import nicht erreichbar und hier nicht belegt“), F19-Zeile („das die Zusage nicht ersetzt“), §6 (*eingetreten*, offen, Adresse Architect) und DoD (Punkt 2 bleibt offen). Die Mengen des Tests stimmen (12 Formen = 3 + 6 + 3, je zwei Anfragen, dazu 2 ohne die Property). Der Plan-Nachzug (§3.9, §3.13) ist für F19 vollständig.
2. **Gleichwertige Mutanten über N2 hinaus.** M12, M21 und M22 (`komma` bleibt wahr im zweiten Argument oder im Argument von `name1`) bleiben grün und sind gleichwertig: der Fehler ist an derselben Stelle `wert` und trägt keinen Ort (`fehler(model.URLWert, "")`). N2 nennt einen gleichwertigen von 40; der Review fand drei weitere in 22. Keine Aktion nötig.
3. **N3** (U+212A faltet zu `k`, kein Name enthält `k`) stimmt: `substringof`, `startswith`, `endswith`, `tolower`, `toupper`, `trim` tragen kein `k`.
4. **Nicht gefahren:** die Stufen unter `tests/integration/` (F18, `TestV2Funktionen`, `TestV2FunktionMaskiert`) als Lauf am Binary und `make gates`; beides liegt beim Verifier.

## Zeilen der Tabelle *Zusage · Fänger*

| Zeile | Mutation des Reviews | Ergebnis |
|---|---|---|
| F1 | M4, M20 | rot |
| F2 | M5, M17 | rot |
| F3 | M7, M8, M9 | rot |
| F4 | nicht eigens mutiert (Mutationen des Plans übernommen, nicht nachgefahren) | — |
| F5 | M1, M2 | rot |
| F6 | M3 | rot; Spec-Frage siehe LOW 1 |
| F7 | M10, M13 | **M10 grün** (MEDIUM), M13 rot |
| F8 | M12, M21, M22 | grün, gleichwertig |
| F9 | M11, M14, M15 | rot |
| F10, F11, F13, F14 | nicht eigens mutiert (Mutationen des Plans übernommen, nicht nachgefahren) | — |
| F12 | M6, M16, M18, M19 | rot |
| F15 | Detektor, 20 von 20 | bestätigt |
| F16, F17, F18 | nicht gefahren (Binary, Satz der Version) | — |
| F19 | adressiert (INFO 1) | — |

Stichprobe: 22 Mutationen an 10 Zeilen (F1, F2, F3, F5, F6, F7, F8, F9, F12, F15).

## Randformen-Raster (§3.16) und Plan-Nachzug (§3.9)

Raster und beide Zusatztabellen: keine leere Zelle, jede Zelle nennt einen Ort oder „gilt nicht“ mit Grund; keine im Code entschiedene Randform gefunden (die einzige Abweichung ist LOW 1). Kommentare in `filter.go` (`funktionsname`, `aufruf`, Feld `komma`) tragen Zusage oder Kopplung im Indikativ, keine verworfene Alternative. Kopf und §1 bis §6 des Plans sind nachgezogen, die *Stand*-Sätze der Spezifikation entfallen mit einer Zeile in der Historie, das Handbuch führt Umfang und Außerhalb. `//nolint` kommt im Diff nicht vor; kein Gate ist gelockert (keine Datei unter `harness/`, keine Konfiguration von Lint oder Architektur-Gate im Diff).

## Handbuch (3.11)

Gelesen gegen Code und Spezifikation: Namen ohne Beachtung der ASCII-Schreibweise, kein Leerzeichen vor `(`, `+` vor `(` mit Vorgabe `ODR-E6005` und mit `literal` `ODR-E6006`, Typprüfung beim Auswerten (`400`), andere Funktion `501` samt Tippfehler und Pfad, `null` und `ne true`, Byte-Vergleich, `tolower`, `toupper`, `trim`, drei ungeprüfte Annahmen (entsprechen `SPEC-191` *Ungeprüft*). Kein Satz breiter als die Bedingung im Code.

## Negativbefund (geprüft, ohne Befund)

- `src/adapters/driven/odata/urlparserv2` (Code `filter.go`, Tests `fl_*`, `nebenlaeufig_test.go`): geprüft; ein MEDIUM (M10), sonst ohne Befund
- `src/bootstrap` (`version_wahl_test.go`, `v2_ursache_test.go`): geprüft, ohne Befund (Lauf grün)
- `tests/integration` (`v2_rundlauf_test.go`, `v2_referenzdienst_test.go`): gelesen, übersetzt und vet-frei, nicht gefahren; ohne Befund
- `spec/spezifikation.md`: geprüft gegen `SPEC-173` Nr. 9, ohne Befund außer LOW 1
- `docs/user/benutzerhandbuch.md`: geprüft, ohne Befund außer LOW 2
- `docs/plan/planning`: geprüft, LOW 1 und LOW 2
