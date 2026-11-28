# Verifikationsbericht: slice-test-flackern (drei unter Last flackernde Tests) — 2026-11-28

**Art:** Verifikation gegen Plan und DoD („bauen wir es richtig?“). Genau ein Lauf. Kein Review, keine Validierung.

**Gegenstand:** Zweig `slice-test-flackern`, HEAD `f021b6dd`; eigener Anteil `b13d85e9..HEAD` an den drei Testdateien in `hybrid`, `urlparser` und `httpodata` und am Plan.

**Eingang:** Plan `slice-test-flackern` (DoD, §1, FK1 bis FK8, §3, §6 mit N1 bis N3); `LH-QA-06`; [ADR-0007](../plan/adr/0007-race-detektor-im-gate.md); Review `2026-11-28-slice-test-flackern-review`; Gate-Stempel und Gate-Log des Implementers.

## Verdikt

**Bestanden mit Auflagen.** Die Liefer-Punkte 1 bis 3 sind belegt, die Fix-Runde deckt F-1 bis F-4 als Klasse. Das akzeptierte Negativ N1 hat aber keinen tragfähigen Grund: Die fremde Zuteilung lässt sich ausschließen, statt sie zu dulden, ohne Verlust an Fang.

| Nr. | Gewicht | Auflage (Adresse: Planner, vor der Closure) |
|---|---|---|
| A1 | MEDIUM | N1 zurücknehmen: `kleinsteZuteilung` durch eine Einzelmessung unter `runtime.GOMAXPROCS(1)` und `debug.SetGCPercent(-1)` ersetzen (Beleg unten). FK4, N1 und den Testkommentar nachziehen. Bleibt das Negativ, sind sein Grund und sein Maß zu berichtigen |
| A2 | LOW | Plan §6 berichtigen: (a) das Maß von N1 („vorher rot“) gilt nur für den Test allein (`-test.run`); im ganzen Paket waren „einmal je Prozess“ und „jeder zweite Aufruf“ schon bei `b13d85e9` grün, und die Klasse umfasst auch einen Puffer je Parser und einen Merker der letzten Eingabe. (b) N2 „Achtzigstel bis Hundertfachen“ ist falsch: 64 KiB gegen 8 MiB je 10 s ist 1/128 |
| A3 | Closure | DoD-Häkchen, §7, Register, Ausgänge in §6 (Risiko „keine Behebung außer höherer Grenze“: entfallen); diesen Bericht als `2026-11-28-slice-test-flackern-verifikation` nennen; über `TestAntwortBytes` entscheiden (Antwort von 8 MiB, Gesamtfrist 10 s, dieselbe Form wie das behobene Flackern, im selben Paket) |

## DoD

| Punkt | Ergebnis |
|---|---|
| `TestGleichzeitigeSpans` wartet am Haltepunkt, Ursache vorher nachgestellt | erfüllt (FK1 selbst nachgestellt: alt 5 von 5 rot, HEAD 0 von 5) |
| `TestUeberlangeEingabe`, `TestAnfrageBodyBytes`: untersucht, Behebung oder Negativ mit Grund, Folge, Maß | formal erfüllt; N1 siehe A1 und A2. Die Ursache von `TestAnfrageBodyBytes` ist natürlich nicht nachgestellt (im Plan so benannt) |
| `make gates` grün | erfüllt (siehe Gate-Nachweis) |
| Review mit Report | erfüllt; die Fix-Runde ist hier gegen F-1 bis F-4 geprüft |
| Closure-Notiz, Register, Risiko-Ausgänge, Paarungen | offen, Sache der Closure (§7 „Noch nicht begonnen“; kein Häkchen gesetzt) |

Abgrenzung §1: kein Produktcode, kein Gate, keine Spezifikation geändert; Größen, Bindungen, vier Formen und 16 Goroutinen unverändert; die Grenze 4096 Bytes unverändert. Größenmarke: 164 Zeilen (`git diff --numstat` über die drei Pfade) bei Marke 900.

## Gate-Nachweis

- Stempel: `gates-passed.head` = `f021b6dd` = HEAD; `gates-passed.diffsha` `9bae8090…` = Hash des Arbeitsbaums vor diesem Bericht.
- Gate-Log des Implementers, Image-Kennungen `:test` `09d77eb55ad5` und `:race` `5267873e842d` gleich den liegenden Images.
- **Frisch:** `test` (459,7 s), `race` (507,5 s), `build`, `lint`, `handbuch`; `contract`, `determinism`, `integration`, `security`, `docs-check`, `zeichen-check` mit grüner Ausgabe.
- **Aus dem Cache (`CACHED`):** `deps`, `pruefung` (Bau und eigene Tests), `groessenmarke`, `katalog-bin` und `katalog` (auch der Lauf `katalog 8/8`), `zeichen` (Bau), Versionsprüfung der Stufe `race`, in `handbuch` die zuvor frisch gebaute Stufe `build`. Ihre Eingaben ändert der Slice nicht.
- `test` und `race` liefen frisch; ein Nachlauf mit `--no-cache-filter` ist nicht nötig. Zusätzlich im eigenen Container: die drei Pakete mit `-count=1` ohne und mit Detektor grün, die drei Testdateien im Image byte-gleich HEAD.
- `make gegenproben` nicht gefahren.

## Eigene Läufe

Ein Container (Image `odata-recorder:race`, `--network none --memory=4g --memory-swap=4g --cpus=4`, Zeitgrenze im Container) unter `flock /tmp/odata-recorder-heavy.lock`, Mutationen nur in Wegwerfkopien, Go 1.27.1, Host mit 20 Prozessoren, geteilt, 1-Minuten-Last 1,5 bis 9,8. Messend: Verifier. Nach den letzten benötigten Ergebnissen selbst beendet (Exit 143); die Raten für die Zwischenformen (nur `GOMAXPROCS(1)`, nur ohne GC) liefen nicht mehr.

### Zusage · Fänger

| Nr. | Eigener Lauf | Ergebnis |
|---|---|---|
| FK1 | 200 ms zwischen Ankunft und `select` | trägt (alt rot mit der Meldung des Registers, HEAD grün) |
| FK2 | ungenannte Elemente, siehe F-1 | trägt |
| FK3 | Fake beachtet `ctx` nicht | `--- FAIL` nach 20 s statt an der Zeitgrenze von 60 s |
| FK4 | nicht erneut eingespielt; die Matrix zu N1 zeigt: eine einmalige Zuteilung ist auf HEAD grün | trägt für HEAD; ändert sich mit A1 |
| FK5 | Lesen vor der Längenprüfung in jedem Aufruf | rot in 4 von 4 Formen |
| FK6 | 100 ms je 64 KiB | alt rot (`Client.Timeout exceeded`), HEAD grün |
| FK7 | siehe F-3 | trägt unterhalb der Schwelle |
| FK8 | letztes Byte fehlt bei 4097; Byte 65535 gekippt bei 65536 (beide nicht im Plan) | je rot an beiden Bindungen |

### Fix-Runde als Klasse

**F-1 (Paare Abbruch × Ende einer Stufe): gedeckt.** Drei Wirkungen je Stufenart, mit Stellen, die der Befund nicht nannte; nur `TestGleichzeitigeSpans`, 20 Prozesse je Zelle; Zellen: ohne Detektor P 1 · P 4, mit Detektor P 1 · P 4.

| Mutation an `span.go` | Art | `b13d85e9` | HEAD |
|---|---|---|---|
| Datenrennen umgekehrt (Ende schreibt unter Sperre, Abbruch liest ohne) | `replay` | 0 · 0 · 20 · 1 | 0 · 0 · 20 · 20 |
| | `upstream` | 0 · 0 · 20 · 20 | 0 · 0 · 20 · 20 |
| Ende neben einem Abbruch ruft `End` zweimal | `replay` | 0 · 3 · 0 · 0 | 20 · 20 · 20 · 20 |
| | `upstream` | 20 · 20 · 20 · 20 | 20 · 20 · 20 · 20 |
| Abbruch neben einem Ende ruft `End` nicht | `replay` | 0 · 1 · 0 · 9 | 20 · 20 · 20 · 20 |
| | `upstream` | 0 · 20 · 20 · 20 | 0 · 19 · 20 · 20 |

**F-2 (Fänger ohne Anlass abgeschwächt): gedeckt.** Die geänderte Messung hat eine Aufrufstelle. `TestWaechterZuteilung` und `TestWaechterGemischt` sind textgleich mit `b13d85e9`; eine Zuteilung in jedem dritten Aufruf innerhalb der Grenzen färbt beide je 10 von 10 rot, alt wie neu.

**F-3 (Schutzfrist): gedeckt für „kein Fortschritt“.** Sieben Formen, die der Befund nicht nannte, je rot nach 10 s mit „Stillstand“, ohne `panic` (`-test.timeout=60s`): `Read` liefert ab 4 MiB endlos `0, nil` · hängt ab 4 MiB · hängt statt `EOF` · Body 4095 verzögert · 11 s vor dem Dienst bei 4096 · knapp unter der Schwelle am Ende (30 KiB je 6 s) · Antwort wird nie geschrieben. Oberhalb der Schwelle: N3.

**F-4: gedeckt.** Der falsche Ausdruck steht an keiner Stelle des Plans mehr; die Zeile FK1 nennt `sU.frei` statt `sA.frei` wie der Code.

## N1: Messung von `TestUeberlangeEingabe`

Mutation: Der Parser liest die überlange Eingabe vor der Längenprüfung. „Ruhig“ ist eine Einzelmessung unter `GOMAXPROCS(1)` und ohne GC. Zellen: Test allein · ganzes Paket wie in `make test`.

| Form | `b13d85e9` | HEAD | ruhig |
|---|---|---|---|
| jeder Aufruf | rot · rot | rot · rot | rot · rot |
| einmal je Prozess | rot · grün | grün · grün | rot · grün |
| jeder zweite Aufruf | rot · grün | grün · grün | rot · grün |
| gehaltener Puffer | rot · rot | **grün · grün** | rot · rot |
| `sync.Pool` | rot · rot | rot · rot | rot · rot |
| Puffer je Parser (nicht im Plan) | rot · rot | **grün · grün** | rot · rot |
| Merker der letzten Eingabe (nicht im Plan) | rot · rot | **grün · grün** | rot · rot |

- **Verlust von HEAD im Gate:** drei der sieben Formen, darunter zwei gewöhnliche Bauarten (wiederverwendeter Puffer, Zwischenspeicher). Allein gefahren fünf.
- **Ruhig verliert nichts:** jede Zelle gleich `b13d85e9`.
- **Ruhig nimmt die Quelle weg.** Erzwungen (vor jeder Messung binden acht Goroutinen je einen Thread, so dass der Neustart der Welt einen neuen anlegt): einfache Messung 30 von 2000 ohne und 69 von 2000 mit Detektor über 4096 Bytes (Werte 5352 und 5608, die des Plans); unter `GOMAXPROCS(1)`, mit und ohne GC, je 0 von 2000. Je Spalte 10 Prozesse zu 200 Messungen.
- **Natürlich nicht unterschieden:** einfache wie ruhige Messung je 0 von 20 000 Prozessen ohne und 0 von 3000 mit Detektor (4 Rechenschleifen, 4 Ströme). Das Flackern trat in diesem Aufbau nicht auf; die Aussage ruht auf dem erzwungenen Lauf.
- Ruhig im ganzen Paket: 0 von 20 Läufen ohne und 0 von 3 mit Detektor rot.
- **Grenze:** belegt ist die eine gelesene Quelle. Eine unbekannte zweite bliebe möglich; sie fiele als Rot mit Zahl auf. Nicht gelintet.

FK4 muss dann anders lauten: nicht „eine eingespielte fremde Zuteilung ist grün“, sondern „die gelesene Quelle fällt in der Messung nicht an“, Fänger ist die erzwungene Form.

## Einordnung N1 und N3 (`AGENTS.md` §3.6, §3.15)

- **§3.6:** nach Lesart des Verifiers nicht berührt: keine Schwelle eines Gates, keine Regel, keine Konfiguration geändert; die 4096 Bytes bleiben.
- **§3.15:** beide sind abgeschwächte Fänger und brauchen ein angenommenes Negativ mit Grund, Folge und Maß.
- **N1: nicht annehmen, Teil zurücknehmen (A1).** Es schwächt den Fänger einer Zusage der Spezifikation (`SPEC-160`, Stufe 0: hinter dem Verstoß wird nichts weiter gelesen), und sein Grund („nach Bytes nicht zu unterscheiden“) entfällt mit der ruhigen Messung. Kein eigener Slice: wenige Zeilen in einer Datei dieses Slice; die oben gemessene Form ist die vorgeschlagene.
- **N3: annehmen.** Die frühere Gesamtfrist von 10 s war der Vorgabewert des Test-Klienten, keine Zusage über den Durchsatz; `SPEC-136` Nr. 4 e sagt unverändert und ohne Grenze zu. Jede Gesamtschranke bis 10 s bringt das Flackern zurück, eine größere schließt §1 aus. Kein eigener Slice, solange der Owner keinen Durchsatz zusagt.
- **N3, wahlweise enger:** `stillstandBytes` gleich 1 MiB statt 64 KiB hebt die unbemerkte Untergrenze von rund 6,4 auf rund 102 KiB/s. Gemessen: 20 KiB/s ab 4 MiB wird rot nach 10 s (HEAD: `panic` bei 60 s, `b13d85e9`: rot), FK6 bleibt grün. Unter Last nicht gemessen; wer es übernimmt, misst es. Keine Auflage.
- **N2:** annehmen, nach der Berichtigung der Zahl (A2).

## Nicht geprüft

Die elf Mutationen und die zwölf Paare der Tabellen in §3; die natürlichen Raten von `TestGleichzeitigeSpans`; die Zählung der weiteren Stellen gleicher Form in §6 (nur `TestAntwortBytes` gelesen); die CI.
