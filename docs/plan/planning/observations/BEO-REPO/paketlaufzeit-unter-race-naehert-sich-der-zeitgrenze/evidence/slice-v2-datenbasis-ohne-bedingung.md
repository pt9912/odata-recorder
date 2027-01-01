**Vorgang:** slice-v2-datenbasis-ohne-bedingung
**Fund:** Auf `087f745a` lief `make -k -j1 gates` in einem systemd-Scope mit vier CPU-Anteilen und 4 GiB Speicher. Der Builder war auf vier CPUs und 4 GiB ohne Swap begrenzt. Die Race-Stufe meldete in der Reihenfolge der Läufe:

| Lauf | Bootstrap | Mock | SQLite | SHA-256 des Logs |
|---|---|---|---|---|
| 1 | Timeout 600,180 s | Timeout 600,056 s | 182,876 s | `46be0d65a33e8bf867b6609732b74afae66294c99fc9241a457f24de145c2ae0` |
| 2 | 530,061 s | Timeout 600,053 s | 198,709 s | `6b6bbb45123bbd902eb1d6618e71612db3bdcb9fcf80bc9fe905c6c719f5a5e7` |
| 3 | 461,551 s | 564,801 s | 159,450 s | `df39351997aea57562119542b6b2a1c15cc09597731c796a599e7eead7504baa` |

Der dritte Gesamtlauf war grün. Die Ausgabe des Detektors enthielt bei den Zeitüberschreitungen keine Rennmeldung. Die Hostlast variierte, ein Laufzeitgewinn ist daraus nicht ableitbar. Der Abstand unter 150 s geht nach `SPEC-122` Nr. 5 an den Planner. Der bestehende [Mock-Plan](../../../../open/slice-race-laufzeit-mock-paging.md) hält die Fälle und die Grenze. Bootstrap ist beim nächsten Integrationslauf erneut zu sichten.

## Integration auf `main`

| Lauf | Bootstrap | Mock | SQLite | SHA-256 des Logs |
|---|---|---|---|---|
| 1 | 495,266 s | Timeout 600,047 s | 180,379 s | `aaaa0dcec4b6aa985553dd75744da5d420178a7e0764b4747a1fc7b27891cc4a` |
| 2 | 465,509 s | Timeout 600,057 s | 176,695 s | `90cb527c5f61c3c1bc0d2f080fc4ee0b4e200d1f0d009eec9600bb8a21761358` |
| 3 | 419,597 s | 595,958 s | 152,798 s | `74cb8d113f1cea1e386d410457dfdd4b26fa6b84ad3e089ede7ae4d86168e89a` |

Die ersten beiden Läufe erreichten im Mock-Paket die Paketfrist ohne Rennmeldung. Beim ersten Lauf liefen Fälle von `TestSnapshotTokenNamen`, beim zweiten lief `TestSnapshotKennungUndPublikation`. Im dritten Lauf auf `fd0e11d6` war das Integrationsgate grün. Bei vier CPUs und 4 GiB blieben dem Mock-Paket 4,042 s bis zur Frist. Die Ein-Minuten-Last des Hosts lag während des Mock-Tests bei Stichproben zwischen 27 und 54 auf 20 Kernen. Der Befund nach `SPEC-122` Nr. 5 liegt beim Planner im oben verlinkten Mock-Plan.
