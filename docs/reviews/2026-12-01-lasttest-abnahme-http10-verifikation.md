# Verifikationsbericht: Lasttest `abnahme` auf dem Stand mit der Härtung zur Protokollversion — 2026-12-01

**Rolle:** Verifier (Baseline-Regelwerk Modul 11): „Bauen wir es richtig?“ gegen Anforderung, Vertrag und Entscheidung. Messender ist der Verifier.

**Gegenstand:** `main`, Stand `951b1798` (gleich `origin/main`, Arbeitsbaum vor und nach dem Lauf ohne Änderung). Er enthält den Merge von slice-redaction-http10 (`ea149659`); von `ea149659` bis `951b1798` sind `src/`, `tests/`, `go.mod`, `go.sum`, `Dockerfile`, `tools/`, `harness/mk/`, `Makefile`, `VERSION` und `.dockerignore` unverändert.

**Eingang:** Auftrag an diese Rolle; Roadmap, Zeile M7: der Lasttest `abnahme` ist nach dem Merge von slice-redaction-http10 neu zu fahren (Entscheidung des Orchestrators). Es ist keine Slice-Verifikation: es gibt keinen Diff eines Slice und keine DoD außer dieser Bedingung.

**Berührt:** `LH-QA-01`, `LH-QA-01.a`; `SPEC-216` Nr. 1, 3, 5, 8, 10, 11, 12 und 16.

---

## Verdikt

**`abnahme=ja grund=ok`, `make` Exit 0.** Beide Betriebsarten sind gültig und `bestanden`: `replay` p95 **10,627 ms**, `mock` p95 **31,327 ms**, gegen den Zielwert 100 ms; 0 Fehler in 4 Läufen mit je 13200 Anfragen. Es gibt keinen Befund am Produkt. Die Carveout-Regel (p95 über 100 ms) greift nicht.

Es war genau ein Aufruf; keine Wiederholung.

**Folge für M7:** Die Bedingung „Lasttest `abnahme` nach dem Merge von slice-redaction-http10“ ist erfüllt. Von den Bedingungen der Zeile M7 steht danach allein die Entscheidung des Users über den Status `Accepted` des Lastenhefts aus.

**Gültigkeit der Zahl:** Sie gilt für `951b1798`. Ändert ein später gemergter Slice den Weg einer gemessenen Antwort, ist sie älter als der Produktcode. Das ist absehbar: der offene Zweig `slice-v2-funktionsimport` ändert `src/hexagon/services/mock/lesen.go` (Stand beim Schreiben, nicht in `main`, nicht Teil dieser Messung). Ob dann neu zu fahren ist, ist keine Bedingung der Zeile M7 und Sache des Auftraggebers (`SPEC-216` Nr. 1).

## Messwerte

| Betriebsart | Lauf | p95 Gesamtspan | Maximum | p95 Kind-Span | Anteil Kind | Anfragen | Fehler | gleichzeitig max | Verspätung max | gültig |
|---|---|---|---|---|---|---|---|---|---|---|
| `replay` | 1 | 10,393 ms | 33,493 ms | 10,344 ms (Match) | 99,6 % | 13200 | 0 | 1 | 2,749 ms | ja |
| `replay` | 2 | 10,627 ms | 31,751 ms | 10,578 ms (Match) | 99,6 % | 13200 | 0 | 1 | 1,579 ms | ja |
| `mock` | 1 | 31,327 ms | 68,406 ms | 31,172 ms (Query) | 97,9 % | 13200 | 0 | 2 | 2,673 ms | ja |
| `mock` | 2 | 30,565 ms | 58,432 ms | 30,370 ms (Query) | 97,8 % | 13200 | 0 | 2 | 1,290 ms | ja |

| Betriebsart | Urteil | Urteilswert (größeres p95) | Streuung / Toleranz |
|---|---|---|---|
| `replay` | `bestanden`, `grund=ok` | 10,627 ms | 0,234 / 2,000 ms |
| `mock` | `bestanden`, `grund=ok` | 31,327 ms | 0,762 / 3,056 ms |

## Ausgabe, wörtlich

stdout des Programms (ohne die Zeile, mit der `make` den Aufruf des Treibers nennt):

```
lasttest: Start profil=abnahme betriebsart=beide ziel_ms=100 startwert=1 kerne=20
lasttest: Aufbau exchanges=10000 entities=10000 daten_mib=69 dauer_s=280.457
lasttest: Messung betriebsart=replay lauf=1 anfragen=13200 spans=13200 messphase=12000 fehler=0 fremde_zeilen=1 p95_ms=10.393 max_ms=33.493 kind=12000 kind_p95_ms=10.344 kind_anteil=99.6 ohne_kind=0 kind_ohne_eltern=0 gleichzeitig_max=1 verspaetung_max_ms=2.749 bytes=32835588 treiber_cpu_s=7.122 gueltig=ja grund=ok
lasttest: Last betriebsart=replay lauf=1 proben=23 min=1.61 max=3.53 schwelle=10.00
lasttest: Messung betriebsart=replay lauf=2 anfragen=13200 spans=13200 messphase=12000 fehler=0 fremde_zeilen=1 p95_ms=10.627 max_ms=31.751 kind=12000 kind_p95_ms=10.578 kind_anteil=99.6 ohne_kind=0 kind_ohne_eltern=0 gleichzeitig_max=1 verspaetung_max_ms=1.579 bytes=32835588 treiber_cpu_s=7.095 gueltig=ja grund=ok
lasttest: Last betriebsart=replay lauf=2 proben=23 min=1.70 max=3.02 schwelle=10.00
lasttest: Messung betriebsart=mock lauf=1 anfragen=13200 spans=13200 messphase=12000 fehler=0 fremde_zeilen=1 p95_ms=31.327 max_ms=68.406 kind=12000 kind_p95_ms=31.172 kind_anteil=97.9 ohne_kind=0 kind_ohne_eltern=0 gleichzeitig_max=2 verspaetung_max_ms=2.673 bytes=97900912 treiber_cpu_s=6.522 gueltig=ja grund=ok
lasttest: Last betriebsart=mock lauf=1 proben=23 min=1.28 max=2.79 schwelle=10.00
lasttest: Messung betriebsart=mock lauf=2 anfragen=13200 spans=13200 messphase=12000 fehler=0 fremde_zeilen=1 p95_ms=30.565 max_ms=58.432 kind=12000 kind_p95_ms=30.370 kind_anteil=97.8 ohne_kind=0 kind_ohne_eltern=0 gleichzeitig_max=2 verspaetung_max_ms=1.290 bytes=97900912 treiber_cpu_s=6.847 gueltig=ja grund=ok
lasttest: Last betriebsart=mock lauf=2 proben=23 min=1.20 max=2.57 schwelle=10.00
lasttest: Urteil betriebsart=replay laeufe=2 ziel_ms=100 p95_ms=10.627 streuung_ms=0.234 toleranz_ms=2.000 ergebnis=bestanden grund=ok
lasttest: Urteil betriebsart=mock laeufe=2 ziel_ms=100 p95_ms=31.327 streuung_ms=0.762 toleranz_ms=3.056 ergebnis=bestanden grund=ok
lasttest: Abnahme ziel_ms=100 abnahmewert_ms=100 abnahme=ja grund=ok
```

stderr trägt die Ausgabe des Baus und keine Zeile mit dem Präfix `lasttest:`. Es steht keine Zeile `Hinweis`.

## Bedingungen des Laufs

Aufruf: `flock -o /tmp/odata-recorder-heavy.lock` um `make lasttest` im Hauptbaum, ohne `LASTTEST_`-Variable (also die Vorgaben), als Hintergrundlauf; 2026-12-01, 14:50:07 bis 15:39:11 (2944 s). Eingereiht um 14:29:23 hinter anderen Linien, Sperre erhalten um 14:49:37.

| Gegenstand | Wert |
|---|---|
| Host | 20 Kerne (13th Gen Intel Core i9-13900H), 31 GiB, Governor `powersave`, Kernel 6.8.0-147, Docker 29.10.0 |
| Warten unter der Sperre | bis Last 1 min höchstens 4,00 und 5 min höchstens 6,00 (14:49:37 bis 14:50:07) |
| Last vor dem Lauf (1 · 5 · 15 min) | 3,47 · 4,57 · 6,24; die Werte über 5 und 15 min zeigen frühere Last, deren Quelle ich nicht erhoben habe |
| Last nach dem Lauf | 2,30 · 1,88 · 2,04 |
| Proben des Programms | 1,20 bis 3,53 bei Schwelle 10,00; 23 Proben in jedem der 4 Läufe |
| Eigene Abtastung alle 5 s (587 Lesungen) | Last 1 min 1,09 bis 5,12; ab 14:55:00 (528 Lesungen) 1,09 bis 3,53, Mittel 2,00 |
| Speicher vorher | `free -g`: 15 GiB verfügbar, Swap 11 von 15 GiB belegt |
| Speicher im Lauf | `MemAvailable` mindestens 15588332 kB; `SwapFree` 4651236 bis 4807396 kB |
| Speicher nachher | `free -g`: 15 GiB verfügbar, Swap 11 von 15 GiB belegt |
| Wächter | Abbruch der eigenen Prozessgruppe bei `MemAvailable` unter 2 GiB in drei Lesungen; er griff nicht ein |
| Platte | `/docker` vor und nach dem Lauf 85 GiB frei (82 % belegt) |
| Fremde Container | 6, vor und nach dem Lauf dieselben, nicht angefasst: `d-migrate-mcp`, `d-migrate-mysql`, `d-migrate-postgres`, `d-migrate-oracle`, `d-migrate-mssql`, `k3d-viper-registry`. Die Abtastung alle 60 s sah daneben allein den Container dieses Laufs |
| Prozesse des Hosts | `Suricata-Main` belegte in den Abtastungen rund einen Kern (siehe unten); der Browser des Desktops zeitweise 0,8 bis 1,4 Kerne |
| Andere Arbeit von mir | während der Messung kein Kommando außer der Abtastung (alle 5 s, alle 60 s mit `docker ps` und `ps`) und dem passiven Warten mit gelegentlichem Lesen der Ausgabedatei |
| Kernel-Protokoll im Lauf | allein Meldungen von AppArmor, keine zum OOM-Killer |
| Image | `odata-recorder:lasttest`, `sha256:746f146e257b…`; die Stufe `build` (Produkt-Binary) kam aus dem Schicht-Cache bei Treffer auf `COPY src` (gleiche Eingaben), das Programm des Lasttests wurde neu übersetzt |
| Nach dem Lauf | kein Container des Images |

**Ruhiger Host?** Ruhig im Sinne des Vertrags: jede Probe liegt unter der Schwelle, die höchste bei 3,53 von 10,00. Der Host war keine freie Maschine: Desktop, die 6 fremden Container und der unten genannte Dienst liefen, und der Swap des Hosts war stark belegt (der Container selbst läuft ohne Swap).

**Nebenbefund am Host, nicht am Repo:** Der Dienst `suricata` (Intrusion Detection) des Hosts startet in einer Schleife neu; das gelesene Protokoll nennt eine nicht vorhandene Schnittstelle `eth0` und das Ende mit Status 1. `systemctl` nennt 60684 Neustarts, im Fenster dieses Laufs waren es 513, im Fenster der vorigen Messung (00:09:59 bis 00:59:05) 502. Beide Messungen liefen also unter dieser Last. Ich habe nichts daran geändert; die Adresse ist der Betreiber der Maschine.

## Konformität

| Zusage | Prüfung | Ergebnis |
|---|---|---|
| M7: Lasttest nach dem Merge von slice-redaction-http10 | `ea149659` ist Vorfahre von `951b1798`; Code, Tests und Bau seither unverändert | erfüllt |
| `SPEC-216` Nr. 1: ein Aufruf `abnahme` mit Vorgaben, der Verifier fährt ihn | ein Aufruf; erste Zeile `profil=abnahme betriebsart=beide ziel_ms=100 startwert=1` | erfüllt |
| Nr. 3 b: 2 CPU, 4 GiB ohne Swap, ohne Netz, ohne Mount | am Treiber gelesen (`--rm --network none --cpus 2 --memory 4g --memory-swap 4g`, kein Mount); nicht am laufenden Container nachgesehen | erfüllt (gelesen) |
| Nr. 5: Werte des Profils | 10000 Exchanges, 10000 Entities, je Lauf 13200 Anfragen und 12000 in der Messphase, 2 Läufe je Betriebsart; Aufbau 280,5 s unter der Frist von 30 min | erfüllt |
| Nr. 8 f, 10 h, 11: Gültigkeit | 0 Fehler, `spans` gleich `anfragen`, Verspätung höchstens 2,749 ms bei Grenze 1 s, alle Proben unter der Schwelle | erfüllt |
| Nr. 12 b, c: Urteil | Streuung und Toleranz nachgerechnet (10,627 − 10,393 = 0,234; 31,327 − 30,565 = 0,762; ein Zehntel von 30,565 ist 3,056); Urteilswert je das größere p95 | erfüllt |
| Nr. 16 k: nicht in der Gate-Kette | `make -n gates` nennt `lasttest` in keiner Zeile; das Fragment trägt keine Zeile `GATE_CHECKS +=` | erfüllt |

## Lauf in der CI auf demselben Stand

[46656661746](https://github.com/pt9912/odata-recorder/actions/runs/46656661746) (Push, `main`, `951b1798`, Workflow `gates`): `success`. Log gelesen: die Stufen `test` (`pruefung test: ok`) und `race` (`pruefung race: ok`) wurden im Lauf ausgeführt; höchste Zeit je Paket unter dem Detektor 305,5 s (`src/hexagon/model`), dann 266,3 s (`driven/odata/csdlv2`) und 247,4 s (`driving/admin`). Der Beleg-Stand führt für diese Härtung noch „CI-Lauf nicht vorhanden“; das ist damit überholt. Der Carveout [CO-040](../plan/carveouts/done/CO-040-race-gate-rot-in-der-ci.md) bleibt davon unberührt: sein Trigger verlangt einen Lauf mit `slice-race-laufzeit-modell`, und der Lauf [46641764187](https://github.com/pt9912/odata-recorder/actions/runs/46641764187) auf `cf0b5859` ist als `failure` geführt (nach dem Carveout: Zeitgrenze). Ein grüner Lauf belegt keinen Abstand auf jeder Maschine.

`make gates` habe ich lokal nicht gefahren (nicht Teil des Auftrags).

## Stand gegenüber der vorigen Messung

Die vorige Messung lief auf `17c2f104` (Bericht `2026-12-01-lasttest-abnahme-verifikation`): `replay` 11,000 ms, `mock` 30,342 ms. Zwischen `17c2f104` und `951b1798` sind unter `src/` diese Dateien ohne `_test.go` geändert:

- `src/adapters/driving/httpodata/anfrage.go` (liegt auf dem Weg jeder gemessenen Antwort: ein Vergleich der Protokollversion)
- `src/adapters/driven/httpupstream/antwort.go`
- `src/hexagon/ports/inbound/record.go`, `src/hexagon/ports/outbound/upstream_client.go`
- `src/hexagon/ports/outbound/outboundtest/` (Helfer für Tests)
- `src/hexagon/services/record/ende.go`, `src/hexagon/services/record/header.go`

`go.mod`, `go.sum`, `Dockerfile`, Treiber, Fragment des Lasttests und `tests/lasttest/` sind unverändert. `bytes` je Lauf ist in beiden Betriebsarten dieselbe Zahl wie in der vorigen Messung (32835588 und 97900912). Die neue Messung ersetzt die alte für den Abnahmestand. Aus den Unterschieden der p95 (`replay` −0,373 ms, `mock` +0,985 ms, je ein Aufruf je Seite) folgt keine Aussage über eine Änderung der Laufzeit (`AGENTS.md` §3.10).

## Grenzen

- Ein Aufruf, eine Maschine, kein Gate; die Zahl gilt für `951b1798`.
- Gemessen im Prozess des Binary am Gesamtspan, nicht beim Client; konstanter Takt, ein Client, keine Mutation, keine Stöße, höchstens 2 gleichzeitige Anfragen (`SPEC-216` Nr. 16 f). Zur Zahl gleichzeitiger Requests gibt es keine Zusage.
- **Zur Härtung:** der Treiber spricht über unverschlüsseltes HTTP mit dem Standard-Client von Go, also `HTTP/1.1`; jede Anfrage ist `GET` ohne Body, und der Referenzdienst trägt keinen gelisteten Header, kein gelistetes Feld und keinen gelisteten Parameter (`SPEC-216` Nr. 6 b). Die Zahl sagt nichts über Anfragen unter `HTTP/1.0`, nichts über die Kosten der Redaction eines Anfrage-Bodys und nichts über die Modi `record` und `hybrid`, die `LH-QA-01` nicht misst.
- Der Treiber teilt die 2 CPU mit dem Binary (`treiber_cpu_s` 6,5 bis 7,1 s je Lauf, Nr. 16 i).
- Ob jede Antwort des Mock unter 64 KiB liegt, ist nicht gemessen (Nr. 16 l).
- Dass das Binary im Image dem Quelltext von `951b1798` entspricht, stützt sich auf den inhaltsbasierten Schicht-Cache von Docker; eigens am Binary geprüft habe ich es nicht.
- Nicht gefahren: `make gates` (lokal), die Tests des Pakets `tests/lasttest` und `make gegenproben` (nicht Teil des Auftrags).

## Offen an Planner und Architect

| # | Klasse | Punkt | Adresse |
|---|---|---|---|
| L-1 | LOW | [Beleg-Stand zur Erstabnahme](../plan/planning/beleg-erstabnahme.md) und die Roadmap-Zeile M7 führen noch den neuen Lauf als ausstehend und den Stand `17c2f104`; der Beleg-Stand nennt außerdem zum Stand mit slice-redaction-http10 keinen CI-Lauf. Ich habe die zwei Dateien nicht nachgezogen: diese Rolle hat in diesem Lauf kein Werkzeug `Edit`, und ein Neuschreiben großer Dateien mit `Write` hätte ihren Bestand gefährdet. Die Ersatztexte gehen an den Auftraggeber. Bis dahin ist `AGENTS.md` §3.9 für diese Messung nicht erfüllt | Planner |
| L-2 | INFO | Der Trigger der Prüfung der Setzungen (`SPEC-216` Nr. 16 g) ist seit längerem erreicht; mit diesem Aufruf `replay` 8, `mock` 10 gültige Läufe der Abnahme (fortgezählt vom Bericht `2026-12-01-lasttest-abnahme-verifikation`). Streuung, Last und `verspaetung_max_ms` dieses Aufrufs liegen weit unter den Grenzen. Das Register (`setzungen-des-lasttests-ungemessen`, `state.md`) nennt noch 6 und 8 und führt die Prüfung als nicht erfolgt; sie ist keine Bedingung von M7 | Architect |
| L-3 | INFO | Der Dienst `suricata` des Hosts startet in einer Schleife neu und belegt dabei rund einen Kern (oben) | User (Betreiber der Maschine) |

Für den Beleg-Stand: p95 `replay` 10,627 ms, p95 `mock` 31,327 ms, je zwei Läufe, 0 Fehler; Messender Verifier; Commit `951b1798`; Last des Hosts 3,47 vor und 2,30 nach dem Lauf, Proben 1,20 bis 3,53; 2026-12-01.
