# CO-041: `make test-race` erreicht lokal und in der CI die Zeitgrenze des Modellpakets

**Status:** Aktiv.

**Datum angelegt:** 2026-12-23. **Letzte Prüfung:** 2026-12-23.

**Betroffenes Gate:** `make test-race` ([ADR-0007](../adr/0007-race-detektor-im-gate.md); Zeitgrenze und Planermarke nach `SPEC-122` Nr. 5).

**Geltungsbereich:** lokaler Vollgate-Lauf und CI, allein `src/hexagon/model`, Rot durch die Paketzeitgrenze. Die Ausnahme gilt für die Closure bei nachgewiesenem gleichen Zeitgrenzenbefund und vollständiger unabhängig bestätigter fachlicher Lieferung; Gate-Konfiguration und Gate-Urteil bleiben erhalten. Begleitende Paketzeitbefunde über 450 s in `csdl` und `mock` haben eigene Empfänger.

**Folge-Slice:** [slice-race-laufzeit-beziehungen](../planning/in-progress/slice-race-laufzeit-beziehungen.md)

Regeln: Baseline-Regelwerk `modul-07-carveouts.md` §Ziel-Form: Carveout — ein
Carveout braucht immer einen Auflösungs-Trigger **und** einen Folge-Slice.

---

## Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-07-carveouts.md`
§Ziel-Form: Carveout — technische Begründung, keine
„noch nicht geschafft"-Aussagen.


Der frische, abgeschlossene [CI-Lauf 51262483037, Attempt 1](https://github.com/pt9912/odata-recorder/actions/runs/51262483037/attempts/1) auf `be4ee7d4276567f2d3d440e6d69651e9692cc070` meldet `panic: test timed out after 10m0s`, `FAIL` für `src/hexagon/model` in 600,086 s, um 06:46:39 UTC in der Race-Stufe (1549,6 s bis zur Ausgabe). Im Log steht beim Ablauf `TestTypAusserhalb (0s)`; der ganze Paketprozess erreichte seine Grenze. Das Log enthält keine Meldung `WARNING: DATA RACE`. Der lokal auf derselben SHA gefahrene vollständige `make -k -j1 gates`-Lauf ist grün; seine Modell-Paketzeit 569,248 s liegt über 450 s. Der Paketzeitabstand unter wechselnder Umgebung reicht daher nicht aus; keine Ursache eines Einzeltests und kein Laufzeitvergleich durch Code sind aus diesen zwei Einzellaufwerten ableitbar. Der neue Befund trifft den Re-Evaluierungs-Trigger von [ADR-0007](../adr/0007-race-detektor-im-gate.md). Der Integrationsschritt dokumentiert ihn nach `SPEC-217` Nr. 6 d; die Abhilfe folgt `SPEC-122` Nr. 5/11. Das Gate bleibt mit allen Paketen und der harten 600-s-Grenze wirksam. Der Carveout trägt allein den beobachteten roten Modell-Zeitgrenzenbefund lokal und in der CI bis zu seiner regelkonformen Abhilfe, ein Rot an einer anderen Stelle bleibt ein eigener Befund. Der User hat nach Abschluss der beiden aktiven Slices die Pause angeordnet; neue Starts folgen nur einer späteren ausdrücklichen Priorisierung.

Der manuelle [Wiederholungslauf 51262483037, Attempt 2](https://github.com/pt9912/odata-recorder/actions/runs/51262483037/attempts/2), Job 158370916155, dieselbe SHA, meldet am 23.12.2026 07:29:13 UTC erneut `panic: test timed out after 10m0s` und `FAIL` des Modellpakets in 600,154 s (Race-Stufe 1546,2 s), ohne `WARNING: DATA RACE`. Aktuell lief dabei `TestPruefeExpandGleichzeitig (8s)`, im ersten Versuch `TestTypAusserhalb (0s)`. Beide Momentaufnahmen bezeichnen die Paketzeitgrenze. Der zweite abgeschlossene CI-Lauf ist ebenfalls rot, sein Log-Abgleich steht [hier](../../reviews/2026-12-23-ci-race-lauf-51262483037-attempt-2.md). Beide Läufe bleiben belegt.

Der lokale abschließende Snapshot-Lauf `make -k -j1 gates` auf `ab4c442f35576542ce44b54a0bf9679fd0ef22c9`, Tree `f7ef542b5520041b1daed1b6a9ae29c01f24580a`, Arbeitsbaumhash vor/nach `229200105807cbb503606f853e2e9b3a32a0fa849c9faf9825438be4827484c9`, Exit 2 um `2026-12-23T08:45:57+01:00`, Log `/tmp/snapshot-verifier-fix-round/vollgate-ab4c442f.log`, SHA256 `cd46868c9ae6b5abc4de5d7aa66c6529ceb69415c32aaa3fa3b975955792604b`, Hostlast vor 27,95/22,97/19,77 und nach 20,01/27,52/29,72, Messender Implementer, vom Planner gelesen. Frische Unit-Stufe 697,9 s grün; Race-Stufe 1364,9 s, `src/hexagon/model` `FAIL` nach 600,080 s, `panic: test timed out after 10m0s`, aktuell `TestURLRegelGrenzen (1s)` im unveränderten `redaktor_url_test.go`, keine DATA-RACE-Meldung; `src/hexagon/services/mock` `ok` 597,935 s. Die anderen Race-Pakete und alle übrigen Gate-Sensoren sind grün. Damit ist der Zeitgrenzenbefund auch lokal auf einem tatsächlich neuen Lieferstand eingetreten. Die drei beim Ablauf genannten Tests sind Momentaufnahmen des Paketprozesses; keine Einzeltestursache ist belegt. Nur dieser Modell-Zeitgrenzenbefund ist vom Carveout gedeckt. Der fachliche Snapshot-Lieferumfang braucht unabhängig davon eine vollständige Verifikation, insbesondere der betroffenen Modell-Fänger auf dem exakten Lieferstand. Ein anderes Rot ist ein eigener Befund.

Die CI-Paketzeilen `csdl` 506,796 s und 505,975 s sowie `mock` 517,790 s und 520,679 s und die lokale Snapshot-Paketzeile `mock` 597,935 s sind grüne Befunde über 450 s, angenommen in [slice-race-laufzeit-csdl](../planning/open/slice-race-laufzeit-csdl.md) und [slice-race-laufzeit-mock-paging](../planning/open/slice-race-laufzeit-mock-paging.md). Sie erhalten die vollständige Fangweite und bleiben unabhängig davon im Register. Die tatsächlichen Logs und der lokale Beleg stehen im [CI-Log-Abgleich](../../reviews/2026-12-23-ci-race-lauf-51262483037-attempt-1.md).

Der abschließende lokale Integrationsschritt nach Aufnahme beider geschlossenen Slices wiederholt den tatsächlichen Zeitgrenzenbefund. `make -k -j1 gates` auf `main` `8278c50c4b82de40c00adea94234790cd9b0c025`, Tree `2eb7252b2b3a5cb3168fa984073922045fb640e2`, kanonischer Arbeitsbaumhash `2add2553cb743efaf4dbaa046f996673cda1e03740794407e9ce6dfbed6fca1a`, Exit 2 am 23.12.2026 09:50:07 MEZ, Log `/tmp/odata-main-gates-8278c50c.log`, SHA256 `1ed5612533581d853fa27e9266e937f1c5c0f874d526d486eed137523f9ce832`, Hostlast vor 27,92/29,03/24,97 und nach 24,35/24,42/23,88, Messender Integrationsrolle. `src/hexagon/model` `FAIL` nach 600,118 s (Zeitgrenze 10 min, Race-Stufe 1322,7 s). Beim Erreichen der Paketgrenze läuft `TestLiesRueckgabeBackslashWort (0s)` aus `rueckgabe_test.go`; die Momentaufnahme belegt keine Einzeltestursache. Keine DATA-RACE-Meldung. `src/hexagon/services/mock` `ok` 595,841 s, 145,841 s über 450 s und 4,159 s unter 600 s. Alle übrigen Paketzeilen höchstens 450 s, alle übrigen Gate-Sensoren grün. [Integrations-Log-Abgleich](../../reviews/2026-12-23-main-integrationsgate-8278c50c.md). Der Modellbefund liegt im bestehenden Geltungsbereich, der Mock-Befund beim gesonderten Empfänger. Der Auflösungs-Trigger bleibt bestehen.

## Auflösungs-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-07-carveouts.md`
§Ziel-Form: Carveout — konkret und prüfbar. „Wenn Zeit ist" ist kein Trigger.


Ein frischer vollständiger lokaler Gate-Lauf und ein abgeschlossener CI-Lauf auf `main`, dessen Stand [slice-race-laufzeit-beziehungen](../planning/in-progress/slice-race-laufzeit-beziehungen.md) enthält, sind grün; beide nennen für `src/hexagon/model` und alle daraus aufgeteilten Testpakete höchstens 450 s. Der lokale Lauf belegt die Abhilfe auch für den jetzt eingetretenen lokalen Befund; die CI liest dieselbe aufgenommene Lieferung. Bei einer erneuten Meldung über der Planermarke bleibt dieser Carveout offen und der Planner legt die Abhilfe fest. Ein manueller Wiederholungslauf auf der unveränderten be4ee7d4-SHA bleibt kenntlich, auch bei Grün ersetzt er die beobachtete rote Zeile und den vereinbarten Abhilfe-Trigger nicht. Ein einzelner grüner Lauf belegt die Zeiten auf der Maschine dieses Laufs; jede weitere CI-Paketzeile wird nach `SPEC-122` Nr. 5 gelesen. Gepusht wird nur auf Anweisung des Users.

## Geltungs-Konfiguration


| Datei | Zeile/Section | Wert |
|---|---|---|
| keine Gate-Ausnahme | — | Die Gate-Grenze, Fallmengen, Paketauswahl und Wertung gelten weiter. Die Kennung steht in `harness/README.md` §Sensors unter *Rote Gates* und in der Bindung von `make test-race`. |

## Verifikation (nach Auflösung)


- [ ] Auflösungs-Trigger am CI-Log gelesen (Stand, Lauf, Paketzeiten).
- [ ] `make gates` grün ohne Ausnahme.
- [ ] `harness/README.md` §Sensors nennt den Carveout nach Auflösung nicht mehr.
- [ ] Datei wird nach `docs/plan/carveouts/done/` bewegt (reiner `git mv`).
- [ ] Folge-Slice liegt in `done/`.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-12-23 | Angelegt: CI-Zeitgrenze des Modellpakets erreicht, Folgeslice angenommen | [Lauf 51262483037 Attempt 1](https://github.com/pt9912/odata-recorder/actions/runs/51262483037/attempts/1) |
| 2026-12-23 | Geprüft: Wiederholung auf derselben SHA erneut rot an der Modell-Paketzeitgrenze, weiterhin aktiv | [Lauf 51262483037 Attempt 2](https://github.com/pt9912/odata-recorder/actions/runs/51262483037/attempts/2) |
| 2026-12-23 | Geprüft: lokaler Snapshot-Endlauf mit gleicher Zeitgrenze des Modellpakets, Geltungsbereich umfasst lokal und CI, weiterhin aktiv | `ab4c442f`, Snapshot-Plan §3/6 |
| 2026-12-23 | Fachliche Snapshot-Nachprüfung PASS mit allen 15 Modell-Paging-Fängern im engen Race-Fokus; Closure unter dem unveränderten roten Gate-Befund, weiterhin aktiv | [Nachprüfbericht](../../reviews/2026-12-23-slice-v2-paging-modi-verifikation-nachpruefung.md), `slice-v2-paging-modi` §7 |
| 2026-12-23 | Geprüft: lokaler integrierter main-Lauf erneut rot an der Modell-Paketgrenze, weiterhin aktiv | [Integrations-Log-Abgleich](../../reviews/2026-12-23-main-integrationsgate-8278c50c.md), `8278c50c` |
