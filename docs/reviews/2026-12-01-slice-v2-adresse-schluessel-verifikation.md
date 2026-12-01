# Verifikationsbericht: slice-v2-adresse-schluessel — 2026-12-01

**Art:** DoD- und Entscheidungs-Konformität, Plan-gegen-Code-Diff.

**Gegenstand:** `1a250b0c` (Zweig `slice-v2-adresse-schluessel`, enthält `main` bis `951b1798`). **Modell:** claude-sonnet-5-5.

**Eingang:** Plan `slice-v2-adresse-schluessel` (Tabellen in §3), `2026-12-01-slice-v2-adresse-schluessel-review` (F-1, F-2), Gate-Stempel des Worktrees. Ein eigener Bericht des Implementers lag nicht vor.

**Entscheidungen:** [ADR-0001](../plan/adr/0001-implementierungssprache-go.md) und [ADR-0011](../plan/adr/0011-versionierter-adapter-fuer-odata-v2.md): Die neue Datei importiert allein die Standardbibliothek und das Domain-Modell, kein Paket der Version 4.0. Ohne Befund (`make a-check` nur über den Gate-Stempel).

## Verdikt

- Das Verhalten des Produktcodes entspricht beim Lesen gegen `SPEC-172` Nr. 6 h dem Vertrag; ein Produktfehler ist nicht gefunden.
- F-1 des Reviews ist in der genannten Klasse (Form je Typ an drei Stellen) geschlossen.
- **Ein MEDIUM (V-1):** ein fremder Schlüsselname hinter dem ersten Teil hat keinen Fänger. Der Slice ist damit nach §5 des Plans noch nicht reif für `done/`.
- **Die Verifikation ist unvollständig:** Die eigene Probe am gebauten Binary, die frischen Läufe von `test` und `race` und `make docs-check` über diesen Bericht sind nicht gefahren (unten, *Nicht gefahren*).

## Befunde

| ID | Kategorie | Befund | Quelle | Nachweis |
|---|---|---|---|---|
| V-1 | MEDIUM | Z8 sagt „Name fehlt, fremd oder vertauscht“ zu. Ein fremder Name steht in den Tests allein am ersten Teil (`X=1`, `z=1`, die Vertauschung bricht ebenfalls dort). Nimmt der Schreiber ab dem zweiten (oder dritten) Teil jeden Namen gleicher Länge an, bleiben alle gewählten Tests grün; er schriebe dann zu `Z=1,X=true,…` eine Adresse mit dem richtigen Namen statt `ErrUngueltig` (diese Wirkung ist aus dem Code gelesen, nicht ausgeführt). | `AGENTS.md` §3.15 (Achse *Stelle*), §3.17; Plan Z8 | Mutationen M02 und M03 grün |
| V-2 | LOW | Die Form je Teil führt für Typen außer `Edm.String` an drei Stellen allein Nachbarn vom Typ Guid oder Zeitpunkt, dazu einen Schlüssel aus vier Teilen. Ungeprüfter Guid-Teil in einem Schlüssel aus genau zwei Teilen und ungeprüfter `Edm.Int32`-Teil hinter einem `Edm.String`-Teil bleiben grün. Die Achsen Zahl der Teile und Typ des Nachbarn stehen weder im Fänger noch als Negativ. | `AGENTS.md` §3.15 | Mutationen M08 und M10 grün |
| V-3 | INFO | DoD Punkt 2, Z12 und N1 sagen „am Binary“. `TestV2AdresseFolgt` baut das Programm im Testprozess (`bootstrap.Build`), nicht das gebaute Binary. Die DoD nennt die Testdatei ausdrücklich; die Probe am Binary liegt allein aus dem Review vor (Stand `730921af`; der Produktcode von `jsoncodecv2` ist seither unverändert, andere Pakete sind durch den Merge von `main` geändert). | Plan §2, §3 | Lesen von `tests/integration` |

## F-1 des Reviews und die gleichwertige Mutante

Eigene Mutationen an Stellen und Typen, die F-1 nicht nannte: siehe M04 bis M10. F-1 selbst (M01) ist rot in `TestSchluesselTeilForm` und `TestSchluesselTeilZahlen`.

Die vom Implementer gemeldete gleichwertige grüne Mutante (`Edm.String` nur auf „nicht leer“ geprüft, M00) ist **bestätigt**: grün gelaufen, und beim Lesen gleichwertig. `urlLiteral` hat eine Aufrufstelle; sie übergibt bei `Edm.String` den Abschnitt bis `textEnde`, also entweder den leeren Text oder ein vollständiges Literal, für das `textEnde(lit) == len(lit)` immer gilt.

## Eigene Mutationen

Wegwerfkopie aus `git archive 1a250b0c`, Container ohne Netz, 4 GiB, 4 CPU, unter der Sperre des Hosts. Je Mutation `go test -count=1` über das ganze Paket `jsoncodecv2` und über `tests/integration` mit `-run 'Adresse|V2'`, ohne Detektor, ein Prozess. Die Nullprobe war grün. Alle Mutationen stehen in `schreiber_schluessel.go`.

| Nr. | Mutation | Ergebnis |
|---|---|---|
| M00 | `Edm.String` nur „nicht leer“ | grün (gleichwertig) |
| M01 | `Edm.Int64` ungeprüft (F-1) | rot |
| M02 | fremder Name gleicher Länge ab dem zweiten Teil angenommen | **grün** (V-1) |
| M03 | dasselbe ab dem dritten Teil | **grün** (V-1) |
| M04 | `Edm.Boolean` an der letzten Stelle ungeprüft | rot |
| M05 | Zeitpunkt an der mittleren Stelle ungeprüft | rot |
| M06 | jeder Teil ab dem vierten ungeprüft | rot |
| M07 | `Edm.String` an der mittleren Stelle ungeprüft | rot |
| M08 | Guid in einem Schlüssel aus zwei Teilen ungeprüft | **grün** (V-2) |
| M09 | `Edm.Decimal` an dritter Stelle hinter einem Zeitpunkt ungeprüft | rot |
| M10 | `Edm.Int32` hinter `Edm.String` ungeprüft | **grün** (V-2) |
| M11 | Zerlegung nur, wenn Guid oder Zeitpunkt unter den ersten zwei Teilen steht | rot |
| M12 | Rest hinter dem letzten Teil angenommen, wenn er mit `,` beginnt | rot |
| M13 | jeder Name ab dem zweiten Teil angenommen | rot (allein `TestSchluesselZeichenkettenForm`) |
| Z6 | jeder Schlüssel wird zerlegt | rot |
| Z12 | Präfix `datetime` entfällt | rot, darunter `TestV2AdresseFolgt` und `TestV2AdresseLiestDerURLLeser` |

## Sensoren

| Sensor | Stand |
|---|---|
| `make gates` | Beleg allein durch den Stempel `.harness/state/`: HEAD `1a250b0c` und Hash des Arbeitsbaums gleichen dem Stand vor diesem Bericht. Die Ausgabe des Laufs lag nicht vor; welche Stufen aus dem Cache kamen (`CACHED`), ist unbekannt |
| Größenmarke | selbst gerechnet über `git diff --numstat 65bbd193..HEAD` und die Pfade des Blocks: 803 Zeilen, Marke 1800; gleich der Angabe im Plan |
| Tests ohne Detektor | Nullprobe der Mutationen frisch grün (`jsoncodecv2` ganz, `tests/integration` allein `Adresse\|V2`) |

## Nicht gefahren

Die Sperre des Hosts ging an den Abnahme-Lasttest; der eigene Mutationslauf wurde auf Weisung des Aufrufers beendet, eigene wartende Läufe wurden abgebrochen.

- `make test` und `make test-race` mit `--no-cache-filter`, `make handbuch-check` und `make katalog-check` frisch.
- Probe am gebauten Binary: Der erste Lauf brach an einem Schreibfehler im Probe-Paket ab (falscher Importpfad), der zweite kam nicht an die Reihe. Über das Verhalten am Binary behauptet dieser Bericht nichts.
- Mutation Z10 (`__metadata.uri` nimmt die `Keys` des Sets) und Z12 Präfix `guid` (die Ersetzung traf den Code nicht); Z1 bis Z5, Z7, Z9 und Z11 sind nicht eigens mutiert.
- `make docs-check` über diesen Bericht.
- `make gegenproben` nach Auftrag nicht.

## DoD

| Punkt | Stand | Beleg |
|---|---|---|
| Schreiber nach `SPEC-172` Nr. 6 h, je Zusage eine rote Mutation | erfüllt mit Lücke V-1 (und V-2) | Code gelesen; Mutationen oben; 35 + 16 Mutationen in §3 des Plans, davon eigene Stichprobe |
| Am Binary: je Schlüsseltyp `200` mit derselben Entity, Zählprüfung 7, Fall mit `400` umgekehrt | erfüllt im Wortlaut zur Testdatei, V-3 | `TestV2AdresseFolgt` mit beiden Zählprüfungen auf 7, grün und unter Z12 rot |
| Handbuch-Absatz, *Stand* entfällt, `handbuch-check` und `katalog-check` | erfüllt | Diff gelesen: neuer Absatz ohne Kennung der Planung, *Stand* in Nr. 6 h entfallen; die zwei Gates allein über den Gate-Stempel |
| `make gates` grün | durch Stempel belegt, nicht frisch bestätigt | oben |
| Review | erfüllt | Report liegt; F-1 siehe oben; F-2 (INFO) unverändert |
| Closure-Notiz, Register, Ausgang je Risiko, Paarungen | offen | §7 leer, Risiken in §6 überwiegend *offen* |

## Plan gegen Code

Geändert sind genau die Dateien der Tabelle in §3 des Plans, dazu Plan und Review-Report. `urlparserv2`, Mock-Kern, `Entity.Schluessel` und `jsoncodec` sind unberührt (§1, *Ausdrücklich NICHT*). Die geänderte Fassung von *Ungeprüft* in `SPEC-172` nennt, was die zwei genannten Tests führen.

## Übergabe

- An den Implementer: V-1 (je Stelle hinter der ersten ein fremder Name, als Schleife über die Stellen) und V-2 (Fänger oder benanntes Negativ).
- An den Aufrufer: die Läufe unter *Nicht gefahren*, zuerst `make docs-check`.
