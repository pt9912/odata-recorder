# Verifikationsbericht: Lasttest `abnahme` am Abnahmestand — 2026-11-29

**Rolle:** Verifier (Baseline-Regelwerk Modul 11): „Bauen wir es richtig?“ gegen Anforderung, Vertrag und Entscheidung. Messender ist der Verifier.

**Gegenstand:** `main`, Stand `0b78c3fe` (gleich `origin/main`, Arbeitsbaum vor und nach dem Lauf ohne Änderung). Er enthält die Merges von slice-race-laufzeit (`f2dc1316`) und slice-test-fake-uhr (`36299a45`).

**Eingang:** Entscheidung des Users vom 2026-11-29 (welle-betrieb §4, *Lasttest neu*) und der Auftrag an diese Rolle. Es ist keine Slice-Verifikation: es gibt keinen Diff eines Slice und keine DoD außer der Entscheidung.

**Berührt:** `LH-QA-01`, `LH-QA-01.a`; `SPEC-216` Nr. 1, 2, 3, 5, 8, 10, 11, 12 und 16.

---

## Verdikt

**`abnahme=ja grund=ok`, Exit 0.** Beide Betriebsarten sind gültig und `bestanden`: `replay` p95 **10,451 ms**, `mock` p95 **32,407 ms**, gegen den Zielwert 100 ms; 0 Fehler in 4 Läufen mit je 13200 Anfragen. Es gibt keinen Befund am Produkt. Die Carveout-Regel (p95 über 100 ms) greift nicht.

Es war genau ein Aufruf; keine Wiederholung.

## Messwerte

| Betriebsart | Lauf | p95 Gesamtspan | Maximum | p95 Kind-Span | Anteil Kind | Anfragen | Fehler | gleichzeitig max | Verspätung max | gültig |
|---|---|---|---|---|---|---|---|---|---|---|
| `replay` | 1 | 10,413 ms | 24,349 ms | 10,355 ms (Match) | 99,6 % | 13200 | 0 | 1 | 1,407 ms | ja |
| `replay` | 2 | 10,451 ms | 26,488 ms | 10,406 ms (Match) | 99,6 % | 13200 | 0 | 1 | 2,196 ms | ja |
| `mock` | 1 | 32,407 ms | 102,048 ms | 32,182 ms (Query) | 97,8 % | 13200 | 0 | 3 | 2,797 ms | ja |
| `mock` | 2 | 32,024 ms | 93,840 ms | 31,829 ms (Query) | 97,7 % | 13200 | 0 | 2 | 1,436 ms | ja |

| Betriebsart | Urteil | Urteilswert (größeres p95) | Streuung / Toleranz |
|---|---|---|---|
| `replay` | `bestanden`, `grund=ok` | 10,451 ms | 0,038 / 2,000 ms |
| `mock` | `bestanden`, `grund=ok` | 32,407 ms | 0,383 / 3,202 ms |

Das Maximum eines Laufs (`mock`, Lauf 1: 102,048 ms) liegt über 100 ms. `LH-QA-01` sagt p95 zu, kein Maximum.

## Ausgabe, wörtlich

stdout des Programms (ohne die Zeile, mit der `make` den Aufruf des Treibers nennt):

```
lasttest: Start profil=abnahme betriebsart=beide ziel_ms=100 startwert=1 kerne=20
lasttest: Aufbau exchanges=10000 entities=10000 daten_mib=69 dauer_s=279.966
lasttest: Messung betriebsart=replay lauf=1 anfragen=13200 spans=13200 messphase=12000 fehler=0 fremde_zeilen=1 p95_ms=10.413 max_ms=24.349 kind=12000 kind_p95_ms=10.355 kind_anteil=99.6 ohne_kind=0 kind_ohne_eltern=0 gleichzeitig_max=1 verspaetung_max_ms=1.407 bytes=32835588 treiber_cpu_s=7.445 gueltig=ja grund=ok
lasttest: Last betriebsart=replay lauf=1 proben=23 min=1.42 max=3.31 schwelle=10.00
lasttest: Messung betriebsart=replay lauf=2 anfragen=13200 spans=13200 messphase=12000 fehler=0 fremde_zeilen=1 p95_ms=10.451 max_ms=26.488 kind=12000 kind_p95_ms=10.406 kind_anteil=99.6 ohne_kind=0 kind_ohne_eltern=0 gleichzeitig_max=1 verspaetung_max_ms=2.196 bytes=32835588 treiber_cpu_s=7.628 gueltig=ja grund=ok
lasttest: Last betriebsart=replay lauf=2 proben=23 min=1.55 max=3.75 schwelle=10.00
lasttest: Messung betriebsart=mock lauf=1 anfragen=13200 spans=13200 messphase=12000 fehler=0 fremde_zeilen=1 p95_ms=32.407 max_ms=102.048 kind=12000 kind_p95_ms=32.182 kind_anteil=97.8 ohne_kind=0 kind_ohne_eltern=0 gleichzeitig_max=3 verspaetung_max_ms=2.797 bytes=97900912 treiber_cpu_s=6.737 gueltig=ja grund=ok
lasttest: Last betriebsart=mock lauf=1 proben=23 min=1.83 max=4.13 schwelle=10.00
lasttest: Messung betriebsart=mock lauf=2 anfragen=13200 spans=13200 messphase=12000 fehler=0 fremde_zeilen=1 p95_ms=32.024 max_ms=93.840 kind=12000 kind_p95_ms=31.829 kind_anteil=97.7 ohne_kind=0 kind_ohne_eltern=0 gleichzeitig_max=2 verspaetung_max_ms=1.436 bytes=97900912 treiber_cpu_s=6.868 gueltig=ja grund=ok
lasttest: Last betriebsart=mock lauf=2 proben=23 min=1.70 max=3.99 schwelle=10.00
lasttest: Urteil betriebsart=replay laeufe=2 ziel_ms=100 p95_ms=10.451 streuung_ms=0.038 toleranz_ms=2.000 ergebnis=bestanden grund=ok
lasttest: Urteil betriebsart=mock laeufe=2 ziel_ms=100 p95_ms=32.407 streuung_ms=0.383 toleranz_ms=3.202 ergebnis=bestanden grund=ok
lasttest: Abnahme ziel_ms=100 abnahmewert_ms=100 abnahme=ja grund=ok
```

stderr trägt die Ausgabe des Baus und keine Zeile mit dem Präfix `lasttest:`. Es steht keine Zeile `Hinweis`.

## Bedingungen des Laufs

Aufruf: `flock -o /tmp/odata-recorder-heavy.lock` um `make lasttest` im Hauptbaum, ohne `LASTTEST_`-Variable (also die Vorgaben), als Hintergrundlauf; 2026-11-29, 16:14:30 bis 17:03:29 (49 Minuten).

| Gegenstand | Wert |
|---|---|
| Host | 20 Kerne (13th Gen Intel Core i9-13900H), 31 GiB, Governor `powersave`, Kernel 6.8.0-147, Docker 29.10.0 |
| Warten vor dem Lauf | bis Last 1 min höchstens 4,00 und 5 min höchstens 6,00 (16:13:00 bis 16:14:30) |
| Last vor dem Lauf (1 · 5 · 15 min) | 1,96 · 5,69 · 8,40 (beim Nehmen der Sperre 2,04 · 5,64 · 8,37); die Werte über 5 und 15 min zeigen frühere Last, deren Quelle ich nicht erhoben habe |
| Last nach dem Lauf | 2,20 · 2,57 · 2,94 |
| Proben des Programms | 1,42 bis 4,13 bei Schwelle 10,00; 23 Proben in jedem der 4 Läufe |
| Eigene Stichprobe je Minute (Last 1 min) | 1,50 bis 3,98 |
| Speicher | vor dem Start 14 GiB verfügbar, Swap 13 von 15 GiB belegt; nach dem Ende 13 GiB verfügbar, Swap 12 von 15 GiB (`free -g`, gerundet) |
| Platte | `/docker` nach dem Lauf 92 GiB frei (81 % belegt) |
| Fremde Container | 6, vor und nach dem Lauf dieselben, nicht angefasst: `d-migrate-mcp`, `d-migrate-mysql`, `d-migrate-postgres`, `d-migrate-oracle`, `d-migrate-mssql`, `k3d-viper-registry` |
| Andere Arbeit | kein anderer Lauf der Kette, kein Bau, kein Test von mir; während des Laufs allein Lesen von Dateien, `git`, einmal `docker ps` und die Stichprobe der Last |
| Kernel-Protokoll seit dem Start | keine Zeile zum OOM-Killer |
| Image | `odata-recorder:lasttest`, `sha256:76bc7b2b55f2…`; die Stufe `build` (Produkt-Binary) kam aus dem Schicht-Cache (gleiche Eingaben), das Programm des Lasttests wurde neu übersetzt |
| Nach dem Lauf | kein Container des Images |

**Ruhiger Host?** Ruhig im Sinne des Vertrags: jede Probe liegt unter der Schwelle, die höchste bei 4,13 von 10,00. Der Host war keine freie Maschine: Entwicklungsumgebung und Browser liefen, dazu die 6 fremden Container, und der Swap des Hosts war stark belegt (der Container selbst läuft ohne Swap).

## Konformität

| Zusage | Prüfung | Ergebnis |
|---|---|---|
| Entscheidung: nach beiden Merges | `36299a45` ist Vorfahre von `0b78c3fe`, `f2dc1316` steht in dessen Historie | erfüllt |
| Entscheidung: ruhiger Rechner, keine schweren Läufe daneben, Verifier führt | Tabelle oben | erfüllt, mit der Grenze unter *Ruhiger Host* |
| `SPEC-216` Nr. 1: ein Aufruf `abnahme` mit Vorgaben | ein Aufruf; erste Zeile `profil=abnahme betriebsart=beide ziel_ms=100 startwert=1` | erfüllt |
| Nr. 3 b: 2 CPU, 4 GiB ohne Swap, ohne Netz, ohne Mount | am Treiber gelesen (`--rm --network none --cpus 2 --memory 4g --memory-swap 4g`, kein Mount); nicht am laufenden Container nachgesehen | erfüllt (gelesen) |
| Nr. 5: Werte des Profils | 10000 Exchanges, 10000 Entities, je Lauf 13200 Anfragen und 12000 in der Messphase, 2 Läufe je Betriebsart; Aufbau 280,0 s unter der Frist von 30 min | erfüllt |
| Nr. 8 f, 10 h, 11: Gültigkeit | 0 Fehler, `spans` gleich `anfragen`, Verspätung höchstens 2,797 ms bei Grenze 1 s, alle Proben unter der Schwelle | erfüllt |
| Nr. 12 b, c: Urteil | Streuung und Toleranz nachgerechnet (10,451 − 10,413 = 0,038; 32,407 − 32,024 = 0,383; ein Zehntel von 32,024 ist 3,202); Urteilswert je das größere p95 | erfüllt |
| Nr. 16 k: nicht in der Gate-Kette | `make -n gates` nennt `lasttest.sh` in keiner Zeile; das Fragment trägt keine Zeile `GATE_CHECKS +=` | erfüllt |

## Stand gegenüber der vorigen Messung

Die vorige Messung lief auf `9c3f5f10` (2026-11-27): `replay` 10,613 ms, `mock` 32,648 ms. Zwischen `9c3f5f10` und `0b78c3fe` sind unter `src/`, `go.mod`, `go.sum`, `Dockerfile`, `tests/lasttest/`, Treiber und Fragment diese Dateien ohne `_test.go` geändert:

- `Dockerfile`
- `src/adapters/driven/odata/batchcodec/` (`contenttype.go`, `kopf.go`, `leser.go`, `rahmen.go`, `teil.go`)
- `src/adapters/driving/admin/` (`abweisen_fenster.go`, `admin.go`)
- `src/bootstrap/` (`admintls.go`, `konfig.go`, `konfig_admin.go`, `lebenszyklus.go`, `start.go`, `wurzel.go`, `bootstraptest/` mit `ablage.go`, `abnahme.go`, `hilfen.go`)
- `src/hexagon/model/` (`batch.go`, `batch_fehler.go`, `batch_pruefen.go`)
- `src/hexagon/ports/` (`outbound/abbildung.go`, `outbound/odata_batch.go`, `support/supporttest/fest.go`)

`go.mod`, `go.sum`, der Treiber, das Fragment und der Quelltext des Lasttest-Programms außerhalb der Tests sind unverändert. Die neue Messung ersetzt die alte für den Abnahmestand. Aus den Unterschieden der p95 (0,162 ms und 0,241 ms, je ein Aufruf je Seite) folgt keine Aussage über eine Änderung der Laufzeit (`AGENTS.md` §3.10).

## Grenzen

- Ein Aufruf, eine Maschine, kein Gate; die Zahl gilt für `0b78c3fe`. Ändert sich Produktcode auf dem Weg einer gemessenen Antwort, ist sie wieder älter (`SPEC-216` Nr. 1).
- Gemessen im Prozess des Binary am Gesamtspan, nicht beim Client; konstanter Takt, ein Client, keine Mutation, keine Stöße, höchstens 3 gleichzeitige Anfragen (`SPEC-216` Nr. 16 f). Zur Zahl gleichzeitiger Requests gibt es keine Zusage.
- Der Treiber teilt die 2 CPU mit dem Binary (`treiber_cpu_s` 6,7 bis 7,6 s je Lauf, Nr. 16 i).
- Ob jede Antwort des Mock unter 64 KiB liegt, ist nicht gemessen (Nr. 16 l).
- Nicht gefahren: `make gates`, die Tests des Pakets `tests/lasttest` und `make gegenproben` (nicht Teil des Auftrags).

## Offen an Planner und Architect

| # | Klasse | Punkt | Adresse |
|---|---|---|---|
| L-1 | INFO | Der Trigger der Prüfung der Setzungen (`SPEC-216` Nr. 16 g: drei gültige Läufe der Abnahme je Betriebsart) ist für beide Betriebsarten erreicht: mit diesem Aufruf `replay` 4, `mock` 6 (gezählt aus Register und früheren Berichten). Streuung, Last und `verspaetung_max_ms` dieses Aufrufs liegen weit unter den Grenzen. Die Prüfung gehört dem Architect; das Register (`setzungen-des-lasttests-ungemessen`) führt sie als nicht erfolgt | Architect |
| L-2 | LOW | Roadmap (Zeilen M5 und M7) und welle-betrieb §7 (*Lasttest*) führen noch den Stand `9c3f5f10` und den neuen Lauf als ausstehend. Ich habe sie nicht nachgezogen: diese Rolle hatte in diesem Lauf kein Werkzeug `Edit`, das Schreiben über die Shell ist gesperrt, und ein Neuschreiben der Dateien (72 und 91 KB) mit `Write` hätte ihren Bestand gefährdet. Bis dahin ist `AGENTS.md` §3.9 für diese Messung nicht erfüllt | Planner |

Für die Results-Notiz: p95 `replay` 10,451 ms, p95 `mock` 32,407 ms, je zwei Läufe, 0 Fehler; Messender Verifier; Commit `0b78c3fe`; Last des Hosts 1,96 vor und 2,20 nach dem Lauf, Proben 1,42 bis 4,13; 2026-11-29.
