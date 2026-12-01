# Verifikationsbericht: Lasttest `abnahme` nach der Redaction-Härtung — 2026-12-01

**Rolle:** Verifier (Baseline-Regelwerk Modul 11): „Bauen wir es richtig?“ gegen Anforderung, Vertrag und Entscheidung. Messender ist der Verifier.

**Gegenstand:** `main`, Stand `17c2f104` (gleich `origin/main`, Arbeitsbaum vor und nach dem Lauf ohne Änderung). Er enthält den Merge von slice-redaction-restformen (`ae848091`); von `ae848091` bis `17c2f104` sind `src/`, `tests/`, `go.mod`, `go.sum`, `Dockerfile`, `tools/` und `harness/mk/` unverändert.

**Eingang:** Auftrag an diese Rolle; Roadmap, Zeile M7: der Lasttest `abnahme` ist nach dem Merge der Härtung neu zu fahren. Es ist keine Slice-Verifikation: es gibt keinen Diff eines Slice und keine DoD außer dieser Bedingung.

**Berührt:** `LH-QA-01`, `LH-QA-01.a`; `SPEC-216` Nr. 1, 2, 3, 5, 8, 10, 11, 12 und 16.

---

## Verdikt

**`abnahme=ja grund=ok`, `make` Exit 0.** Beide Betriebsarten sind gültig und `bestanden`: `replay` p95 **11,000 ms**, `mock` p95 **30,342 ms**, gegen den Zielwert 100 ms; 0 Fehler in 4 Läufen mit je 13200 Anfragen. Es gibt keinen Befund am Produkt. Die Carveout-Regel (p95 über 100 ms) greift nicht.

Es war genau ein Aufruf; keine Wiederholung.

**Gültigkeit der Zahl:** Beantwortet der fachliche Owner eine der offenen Entscheidungen Nr. 36, 40, 41 oder 42 mit *härten* und ändert der Slice dazu den Weg einer gemessenen Antwort (`SPEC-216` Nr. 1), ist der Lauf erneut fällig.

## Messwerte

| Betriebsart | Lauf | p95 Gesamtspan | Maximum | p95 Kind-Span | Anteil Kind | Anfragen | Fehler | gleichzeitig max | Verspätung max | gültig |
|---|---|---|---|---|---|---|---|---|---|---|
| `replay` | 1 | 10,810 ms | 78,511 ms | 10,740 ms (Match) | 99,5 % | 13200 | 0 | 2 | 1,290 ms | ja |
| `replay` | 2 | 11,000 ms | 32,519 ms | 10,925 ms (Match) | 99,6 % | 13200 | 0 | 1 | 1,418 ms | ja |
| `mock` | 1 | 30,342 ms | 69,496 ms | 30,145 ms (Query) | 97,9 % | 13200 | 0 | 2 | 1,265 ms | ja |
| `mock` | 2 | 29,313 ms | 51,009 ms | 29,142 ms (Query) | 98,0 % | 13200 | 0 | 2 | 1,330 ms | ja |

| Betriebsart | Urteil | Urteilswert (größeres p95) | Streuung / Toleranz |
|---|---|---|---|
| `replay` | `bestanden`, `grund=ok` | 11,000 ms | 0,190 / 2,000 ms |
| `mock` | `bestanden`, `grund=ok` | 30,342 ms | 1,029 / 2,931 ms |

## Ausgabe, wörtlich

stdout des Programms (ohne die Zeile, mit der `make` den Aufruf des Treibers nennt):

```
lasttest: Start profil=abnahme betriebsart=beide ziel_ms=100 startwert=1 kerne=20
lasttest: Aufbau exchanges=10000 entities=10000 daten_mib=69 dauer_s=283.095
lasttest: Messung betriebsart=replay lauf=1 anfragen=13200 spans=13200 messphase=12000 fehler=0 fremde_zeilen=1 p95_ms=10.810 max_ms=78.511 kind=12000 kind_p95_ms=10.740 kind_anteil=99.5 ohne_kind=0 kind_ohne_eltern=0 gleichzeitig_max=2 verspaetung_max_ms=1.290 bytes=32835588 treiber_cpu_s=8.465 gueltig=ja grund=ok
lasttest: Last betriebsart=replay lauf=1 proben=23 min=2.27 max=4.70 schwelle=10.00
lasttest: Messung betriebsart=replay lauf=2 anfragen=13200 spans=13200 messphase=12000 fehler=0 fremde_zeilen=1 p95_ms=11.000 max_ms=32.519 kind=12000 kind_p95_ms=10.925 kind_anteil=99.6 ohne_kind=0 kind_ohne_eltern=0 gleichzeitig_max=1 verspaetung_max_ms=1.418 bytes=32835588 treiber_cpu_s=7.931 gueltig=ja grund=ok
lasttest: Last betriebsart=replay lauf=2 proben=23 min=1.86 max=3.28 schwelle=10.00
lasttest: Messung betriebsart=mock lauf=1 anfragen=13200 spans=13200 messphase=12000 fehler=0 fremde_zeilen=1 p95_ms=30.342 max_ms=69.496 kind=12000 kind_p95_ms=30.145 kind_anteil=97.9 ohne_kind=0 kind_ohne_eltern=0 gleichzeitig_max=2 verspaetung_max_ms=1.265 bytes=97900912 treiber_cpu_s=6.661 gueltig=ja grund=ok
lasttest: Last betriebsart=mock lauf=1 proben=23 min=1.50 max=2.65 schwelle=10.00
lasttest: Messung betriebsart=mock lauf=2 anfragen=13200 spans=13200 messphase=12000 fehler=0 fremde_zeilen=1 p95_ms=29.313 max_ms=51.009 kind=12000 kind_p95_ms=29.142 kind_anteil=98.0 ohne_kind=0 kind_ohne_eltern=0 gleichzeitig_max=2 verspaetung_max_ms=1.330 bytes=97900912 treiber_cpu_s=6.334 gueltig=ja grund=ok
lasttest: Last betriebsart=mock lauf=2 proben=23 min=1.22 max=2.59 schwelle=10.00
lasttest: Urteil betriebsart=replay laeufe=2 ziel_ms=100 p95_ms=11.000 streuung_ms=0.190 toleranz_ms=2.000 ergebnis=bestanden grund=ok
lasttest: Urteil betriebsart=mock laeufe=2 ziel_ms=100 p95_ms=30.342 streuung_ms=1.029 toleranz_ms=2.931 ergebnis=bestanden grund=ok
lasttest: Abnahme ziel_ms=100 abnahmewert_ms=100 abnahme=ja grund=ok
```

stderr trägt die Ausgabe des Baus und keine Zeile mit dem Präfix `lasttest:`. Es steht keine Zeile `Hinweis`.

## Bedingungen des Laufs

Aufruf: `flock -o /tmp/odata-recorder-heavy.lock` um `make lasttest` im Hauptbaum, ohne `LASTTEST_`-Variable (also die Vorgaben), als Hintergrundlauf; 2026-12-01, 00:09:59 bis 00:59:05 (2946 s).

| Gegenstand | Wert |
|---|---|
| Host | 20 Kerne (13th Gen Intel Core i9-13900H), 31 GiB, Governor `powersave`, Kernel 6.8.0-147, Docker 29.10.0 |
| Warten vor dem Lauf | bis Last 1 min höchstens 4,00 und 5 min höchstens 6,00 (00:07:29 bis 00:09:59; erste Lesung 4,47 · 8,33 · 9,89) |
| Last vor dem Lauf (1 · 5 · 15 min) | 2,24 · 5,99 · 8,78; die Werte über 5 und 15 min zeigen frühere Last, deren Quelle ich nicht erhoben habe |
| Last nach dem Lauf | 1,20 · 1,53 · 2,20 |
| Proben des Programms | 1,22 bis 4,70 bei Schwelle 10,00; 23 Proben in jedem der 4 Läufe |
| Eigene Abtastung alle 5 s (588 Lesungen) | Last 1 min 1,22 bis 5,00 |
| Speicher vorher | `free -g`: 15 GiB verfügbar, Swap 11 von 15 GiB belegt |
| Speicher im Lauf | `MemAvailable` mindestens 15820792 kB; `SwapFree` 4802004 bis 4885460 kB |
| Speicher nachher | `free -g`: 16 GiB verfügbar, Swap 11 von 15 GiB belegt |
| Wächter | Abbruch der eigenen Prozessgruppe bei `MemAvailable` unter 2 GiB in drei Lesungen; er griff nicht ein |
| Platte | `/docker` nach dem Lauf 85 GiB frei (82 % belegt) |
| Fremde Container | 6, vor und nach dem Lauf dieselben, nicht angefasst: `d-migrate-mcp`, `d-migrate-mysql`, `d-migrate-postgres`, `d-migrate-oracle`, `d-migrate-mssql`, `k3d-viper-registry` |
| Andere Arbeit | von mir während der Messung kein Kommando außer der Abtastung. Desktop (Browser, Entwicklungsumgebung, Sitzungen des Assistenten) lief; kurz vor dem Lauf lief auf dem Host ein `gh run watch` (Beobachtung eines CI-Laufs über das Netz, Abfrage alle 120 s) einer anderen Sitzung; ob er während der Messung weiterlief, habe ich nicht geprüft |
| Kernel-Protokoll seit dem Start | keine Zeile (`journalctl -k --since`), also keine zum OOM-Killer |
| Image | `odata-recorder:lasttest`, `sha256:5729cf5855c0…`; die Stufe `build` (Produkt-Binary) kam aus dem Schicht-Cache (gleiche Eingaben), das Programm des Lasttests wurde neu übersetzt |
| Nach dem Lauf | kein Container des Images |

**Ruhiger Host?** Ruhig im Sinne des Vertrags: jede Probe liegt unter der Schwelle, die höchste bei 4,70 von 10,00. Der Host war keine freie Maschine: Desktop und die 6 fremden Container liefen, und der Swap des Hosts war stark belegt (der Container selbst läuft ohne Swap).

## Konformität

| Zusage | Prüfung | Ergebnis |
|---|---|---|
| M7: Lasttest nach dem Merge der Härtung | `ae848091` ist Vorfahre von `17c2f104`; Code, Tests und Bau seither unverändert | erfüllt |
| `SPEC-216` Nr. 1: Messung ist neu fällig | seit `0b78c3fe` geändert (Liste unten), darunter der HTTP-Adapter, `replay/key.go` und `bootstrap` | ja, und gefahren |
| Nr. 1: ein Aufruf `abnahme` mit Vorgaben, der Verifier fährt ihn | ein Aufruf; erste Zeile `profil=abnahme betriebsart=beide ziel_ms=100 startwert=1` | erfüllt |
| Nr. 3 b: 2 CPU, 4 GiB ohne Swap, ohne Netz, ohne Mount | am Treiber gelesen (`--rm --network none --cpus 2 --memory 4g --memory-swap 4g`, kein Mount); nicht am laufenden Container nachgesehen | erfüllt (gelesen) |
| Nr. 5: Werte des Profils | 10000 Exchanges, 10000 Entities, je Lauf 13200 Anfragen und 12000 in der Messphase, 2 Läufe je Betriebsart; Aufbau 283,1 s unter der Frist von 30 min | erfüllt |
| Nr. 8 f, 10 h, 11: Gültigkeit | 0 Fehler, `spans` gleich `anfragen`, Verspätung höchstens 1,418 ms bei Grenze 1 s, alle Proben unter der Schwelle | erfüllt |
| Nr. 12 b, c: Urteil | Streuung und Toleranz nachgerechnet (11,000 − 10,810 = 0,190; 30,342 − 29,313 = 1,029; ein Zehntel von 29,313 ist 2,931); Urteilswert je das größere p95 | erfüllt |
| Nr. 16 k: nicht in der Gate-Kette | `make -n gates` nennt `lasttest` in keiner Zeile; das Fragment trägt keine Zeile `GATE_CHECKS +=` | erfüllt |

## Stand gegenüber der vorigen Messung

Die vorige Messung lief auf `0b78c3fe` (2026-11-29): `replay` 10,451 ms, `mock` 32,407 ms. Zwischen `0b78c3fe` und `17c2f104` sind unter `src/`, `go.mod`, `go.sum`, `Dockerfile`, `tests/lasttest/`, Treiber und Fragment diese Dateien ohne `_test.go` geändert:

- `src/adapters/driving/httpodata/server.go`
- `src/bootstrap/` (`konfig_werte.go`, `wurzel.go`)
- `src/hexagon/model/` (`redaction.go`, `redaktor.go`, `redaktor_json.go`, `redaktor_pfad.go`, `redaktor_text.go`, `redaktor_url.go`)
- `src/hexagon/services/record/` (`capture/aufnahme.go`, `capture/pipeline.go`, `ende.go`, `header.go`)
- `src/hexagon/services/replay/key.go`

`go.mod`, `go.sum`, `Dockerfile`, Treiber, Fragment und der Quelltext des Lasttest-Programms sind unverändert. `bytes` je Lauf ist in beiden Betriebsarten dieselbe Zahl wie in der vorigen Messung (32835588 und 97900912). Die neue Messung ersetzt die alte für den Abnahmestand. Aus den Unterschieden der p95 (`replay` +0,549 ms, `mock` −2,065 ms, je ein Aufruf je Seite) folgt keine Aussage über eine Änderung der Laufzeit (`AGENTS.md` §3.10).

## Grenzen

- Ein Aufruf, eine Maschine, kein Gate; die Zahl gilt für `17c2f104`. Ändert sich Produktcode auf dem Weg einer gemessenen Antwort, ist sie wieder älter (`SPEC-216` Nr. 1).
- Gemessen im Prozess des Binary am Gesamtspan, nicht beim Client; konstanter Takt, ein Client, keine Mutation, keine Stöße, höchstens 2 gleichzeitige Anfragen (`SPEC-216` Nr. 16 f). Zur Zahl gleichzeitiger Requests gibt es keine Zusage.
- **Zur Härtung:** jede Anfrage ist `GET` ohne Body, und der Referenzdienst trägt keinen gelisteten Header, kein gelistetes Feld und keinen gelisteten Parameter (`SPEC-216` Nr. 6 b). Die Zahl sagt nichts über die Kosten der Redaction eines Anfrage-Bodys im Replay (`replay/key.go`, nur bei Body) und nichts über die Kosten im Modus `record` und `hybrid`, die `LH-QA-01` nicht misst.
- Der Treiber teilt die 2 CPU mit dem Binary (`treiber_cpu_s` 6,3 bis 8,5 s je Lauf, Nr. 16 i).
- Ob jede Antwort des Mock unter 64 KiB liegt, ist nicht gemessen (Nr. 16 l).
- Nicht gefahren: `make gates`, die Tests des Pakets `tests/lasttest` und `make gegenproben` (nicht Teil des Auftrags).

## Offen an Planner und Architect

| # | Klasse | Punkt | Adresse |
|---|---|---|---|
| L-1 | LOW | Beleg-Stand zur Erstabnahme (Zeile `LH-QA-01`, Abschnitt *Redaction* unter *Härtung*, die Zeilen `LH-QA-01` *am Abnahmestand* und *nach der Härtung*) und die Roadmap-Zeile M7 führen noch den Stand `0b78c3fe` und den neuen Lauf als ausstehend. Ich habe sie nicht nachgezogen: diese Rolle hatte in diesem Lauf kein Werkzeug `Edit`, das Schreiben über die Shell ist gesperrt, und ein Neuschreiben der Dateien (39 und 82 KB) mit `Write` hätte ihren Bestand gefährdet. Die Ersatztexte gehen an den Auftraggeber. Bis dahin ist `AGENTS.md` §3.9 für diese Messung nicht erfüllt | Planner |
| L-2 | LOW | Beleg-Stand, unabhängig von diesem Lauf: die Zeile `make gegenproben` verlangt noch einen neuen Stempel nach dem Merge von slice-redaction-restformen (er steht mit `33ed3eed` für `ae848091`, `SPEC-102` *Zeitbudget*), und die Zeile zum Beleg für `LH-QA-04` nennt „Merge steht aus“ (der Merge ist `ae848091`) | Planner |
| L-3 | INFO | Der Trigger der Prüfung der Setzungen (`SPEC-216` Nr. 16 g: drei gültige Läufe der Abnahme je Betriebsart) ist erreicht; mit diesem Aufruf `replay` 6, `mock` 8 (fortgezählt vom Bericht `2026-11-29-lasttest-abnahme-verifikation`). Streuung, Last und `verspaetung_max_ms` dieses Aufrufs liegen weit unter den Grenzen. Das Register (`setzungen-des-lasttests-ungemessen`, `state.md`) nennt noch 4 und 6 und führt die Prüfung als nicht erfolgt | Architect |
| L-4 | INFO | Die Ergebnisnotiz von welle-betrieb (*Verifikation*) führt zwei Messungen, die Roadmap-Zeile M5 die auf `0b78c3fe`; beide sind als Stand ihres Datums richtig | Planner |

Für den Beleg-Stand: p95 `replay` 11,000 ms, p95 `mock` 30,342 ms, je zwei Läufe, 0 Fehler; Messender Verifier; Commit `17c2f104`; Last des Hosts 2,24 vor und 1,20 nach dem Lauf, Proben 1,22 bis 4,70; 2026-12-01.
