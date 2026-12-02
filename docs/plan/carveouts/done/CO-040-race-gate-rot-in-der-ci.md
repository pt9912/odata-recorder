# CO-040: `make test-race` ist in der CI rot, `src/hexagon/model` reißt die Zeitgrenze je Paket

**Status:** Aufgelöst am 2026-12-02 (Auflösung unten; was ein einzelner Lauf nicht belegt, steht dort).

**Datum angelegt:** 2026-12-01. **Letzte Prüfung:** 2026-12-02.

**Betroffenes Gate:** `make test-race` ([ADR-0007](../../adr/0007-race-detektor-im-gate.md); Zeitgrenze und Marke aus `SPEC-122` Nr. 5).

**Geltungsbereich:** der Lauf der CI; Paket `src/hexagon/model` (rot), `src/adapters/driven/odata/csdlv2` und `src/adapters/driving/admin` (über 450 s, kein Rot).

**Folge-Slice:** [slice-race-laufzeit-modell](../../planning/done/slice-race-laufzeit-modell.md)

Regeln: Baseline-Regelwerk `modul-07-carveouts.md` §Ziel-Form: Carveout — ein
Carveout braucht immer einen Auflösungs-Trigger **und** einen Folge-Slice.

---

## Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-07-carveouts.md`
§Ziel-Form: Carveout — technische Begründung, keine
„noch nicht geschafft"-Aussagen.

Die Zeit je Paket unter dem Detektor hängt an der Maschine des gehosteten Runners, auf die das Repo keinen Einfluss hat: derselbe Code unter `src/` und `tests/` brauchte für `src/hexagon/model` 297,8 s und grün ([Lauf 46630972235](https://github.com/pt9912/odata-recorder/actions/runs/46630972235) auf `8be23490`) und über 600 s ([Lauf 46641764187](https://github.com/pt9912/odata-recorder/actions/runs/46641764187) auf `cf0b5859`). Die Läufe auf den langsameren Maschinen davor lagen bei rund 420 s; der Abstand zur Grenze reicht für diese Streuung nicht. Gemeldet ist allein die Zeitgrenze, kein Datenrennen. Das Gate bleibt unverändert: es gibt keine Ausnahme, keine höhere Zeitgrenze und kein ausgenommenes Paket. Der Carveout hält fest, dass ein Lauf der CI bis zur Auflösung an diesem Punkt rot sein kann und dass dieses Rot den Inhalt eines Pushs nicht beurteilt; ein Rot an einer anderen Stelle ist davon nicht gedeckt.

## Auflösung

Der Auflösungs-Trigger ist eingetreten; gelesen am Log, Messender Planner, 2026-12-02.

- **Lauf:** [46789442933](https://github.com/pt9912/odata-recorder/actions/runs/46789442933), Workflow `gates`, Push auf `main`, Stand `c7155e2e`, `success`. Es ist der erste Lauf der CI auf `main`, dessen Stand den Merge `d3e5e284` von [slice-race-laufzeit-modell](../../planning/done/slice-race-laufzeit-modell.md) enthält; der Lauf davor (`3f863dea`) liegt vor dem Merge.
- **Zeilen der Stufe `race`** (`pruefung race: ok`, Stufe 625,9 s): `src/hexagon/model` 168,521 s, `model/rueckgabesymbole` 213,653 s, `model/rueckgabezeichen` 176,762 s, `driven/odata/csdlv2` 174,222 s, `driving/admin` 196,485 s, `driving/admin/tokenentropie` 2,534 s. Jede liegt unter 450 s; 213,653 s ist zugleich die höchste Zeit der ganzen Stufe.
- **Zur Einordnung, grüne Läufe vor dem Merge:** [46713465485](https://github.com/pt9912/odata-recorder/actions/runs/46713465485) auf `1534f880` (`model` 404,390 s, `csdlv2` 330,609 s, `driving/admin` 310,075 s), [46727908170](https://github.com/pt9912/odata-recorder/actions/runs/46727908170) auf `9fafdb80` (`model` 387,844 s, `csdlv2` 307,463 s, `driving/admin` 295,135 s).

**Was der Lauf nicht belegt.** Ein Lauf belegt den Stand dieses Laufs auf dieser Maschine, keinen Abstand auf jeder Maschine des gehosteten Runners; über die Maschine gibt es keine Zusage. Das Verhältnis der Zeit auf dem Runner zur lokalen schwankte in früheren Lesungen je Paket zwischen 2,7 und 5,1. In diesem Lauf lag es gegen die lokalen Zeilen auf `02f1e7de` ([slice-race-laufzeit-modell](../../planning/done/slice-race-laufzeit-modell.md) §6, Log des Implementers) bei 1,1 (`model`) bis 2,3 (`rueckgabesymbole`): der Lauf traf eine schnelle Maschine. Mit dem Verhältnis 5,1 lägen von diesen lokalen Zeilen `rueckgabesymbole` über 450 s und `model`, `csdlv2` und `driving/admin` über 600 s (Schätzung aus verschiedenen Formen, kein Beleg). Nennt ein späterer Lauf mehr als 450 s, ist das ein Befund an den Planner (`SPEC-122` Nr. 5, *Abstand zur Grenze*); ein Rot an der Zeitgrenze ist ein rotes Gate, das dieser Carveout nicht mehr deckt, und braucht einen neuen Carveout mit Folge-Slice. Die Wege ohne Lockerung nennt [slice-race-laufzeit-modell](../../planning/done/slice-race-laufzeit-modell.md) §6, *Abstand auf dem Runner*. Die Zeilen späterer Läufe liest der Integrationsschritt weiter mit; den Stand trägt das Register [`BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze`](../../planning/observations/BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze/state.md).

## Auflösungs-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-07-carveouts.md`
§Ziel-Form: Carveout — konkret und prüfbar. „Wenn Zeit ist" ist kein Trigger.

Ein Lauf der CI auf `main`, dessen Stand [slice-race-laufzeit-modell](../../planning/done/slice-race-laufzeit-modell.md) enthält, ist grün, und jede Zeile der Stufe `race` für die Pakete des Geltungsbereichs und die daraus aufgeteilten Pakete nennt höchstens 450 s. Nennt eine Zeile mehr, bleibt der Carveout aktiv, und der Planner legt den nächsten Schritt fest. Ein einzelner Lauf belegt den Stand dieses Laufs und keinen Abstand auf jeder Maschine; die Zeilen späterer Läufe liest der Integrationsschritt weiter mit (`SPEC-122` Nr. 5). Gepusht wird nur auf Anweisung des Users.

## Geltungs-Konfiguration

| Datei | Zeile/Section | Wert |
|---|---|---|
| keine | — | Nichts war ausgenommen oder gesenkt; das Gate nannte die Kennung nicht in seiner Ausgabe. Der Verweis in [`harness/README.md`](../../../../harness/README.md) §Sensors ist entfernt: Zeile „Rote Gates“ wieder `keine`, Spalte *Bindung* von `make test-race` wieder allein [ADR-0007](../../adr/0007-race-detektor-im-gate.md). |

## Verifikation (nach Auflösung)

- [x] Der Auflösungs-Trigger ist am Log eines Laufs der CI gelesen (Lauf, Stand, Zeiten je Paket; *Auflösung*).
- [x] `make gates` grün ohne Ausnahme: im Lauf 46789442933 auf `c7155e2e` (CI). Lokal nicht gefahren; die Commits der Auflösung ändern allein Dokumente außerhalb von `src/` und `tests/`, gefahren sind `make docs-check` und `make zeichen-check`.
- [x] `harness/README.md` §Sensors nennt den Carveout nicht mehr.
- [x] Datei wird nach `docs/plan/carveouts/done/` bewegt (reiner `git mv`).
- [x] Folge-Slice geschlossen: [slice-race-laufzeit-modell](../../planning/done/slice-race-laufzeit-modell.md) liegt in `done/` (§7).

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-12-01 | Angelegt | [slice-race-laufzeit-modell](../../planning/done/slice-race-laufzeit-modell.md) |
| 2026-12-02 | Folge-Slice geschlossen, Trigger nicht eingetreten: lokal in der Form von `SPEC-217` Nr. 5 c jedes Paket des Geltungsbereichs und die abgeteilten (`model/rueckgabezeichen`, `model/rueckgabesymbole`, `driving/admin/tokenentropie`) unter 450 s, auf dem Runner ungemessen; aktiv bis zum ersten Lauf der CI auf `main` nach dem Merge | [slice-race-laufzeit-modell](../../planning/done/slice-race-laufzeit-modell.md) §7 |
| 2026-12-02 | Aufgelöst: Lauf der CI auf `c7155e2e` grün, höchste Zeit je Paket der Stufe `race` 213,653 s; ein Lauf ohne Zusage über die Maschine (*Auflösung*) | [Lauf 46789442933](https://github.com/pt9912/odata-recorder/actions/runs/46789442933) |
