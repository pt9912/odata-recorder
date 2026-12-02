# CO-040: `make test-race` ist in der CI rot, `src/hexagon/model` reißt die Zeitgrenze je Paket

**Status:** Aktiv.

**Datum angelegt:** 2026-12-01. **Letzte Prüfung:** 2026-12-02.

**Betroffenes Gate:** `make test-race` ([ADR-0007](../adr/0007-race-detektor-im-gate.md); Zeitgrenze und Marke aus `SPEC-122` Nr. 5).

**Geltungsbereich:** der Lauf der CI; Paket `src/hexagon/model` (rot), `src/adapters/driven/odata/csdlv2` und `src/adapters/driving/admin` (über 450 s, kein Rot).

**Folge-Slice:** [slice-race-laufzeit-modell](../planning/in-progress/slice-race-laufzeit-modell.md)

Regeln: Baseline-Regelwerk `modul-07-carveouts.md` §Ziel-Form: Carveout — ein
Carveout braucht immer einen Auflösungs-Trigger **und** einen Folge-Slice.

---

## Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-07-carveouts.md`
§Ziel-Form: Carveout — technische Begründung, keine
„noch nicht geschafft"-Aussagen.

Die Zeit je Paket unter dem Detektor hängt an der Maschine des gehosteten Runners, auf die das Repo keinen Einfluss hat: derselbe Code unter `src/` und `tests/` brauchte für `src/hexagon/model` 297,8 s und grün ([Lauf 46630972235](https://github.com/pt9912/odata-recorder/actions/runs/46630972235) auf `8be23490`) und über 600 s ([Lauf 46641764187](https://github.com/pt9912/odata-recorder/actions/runs/46641764187) auf `cf0b5859`). Die Läufe auf den langsameren Maschinen davor lagen bei rund 420 s; der Abstand zur Grenze reicht für diese Streuung nicht. Gemeldet ist allein die Zeitgrenze, kein Datenrennen. Das Gate bleibt unverändert: es gibt keine Ausnahme, keine höhere Zeitgrenze und kein ausgenommenes Paket. Der Carveout hält fest, dass ein Lauf der CI bis zur Auflösung an diesem Punkt rot sein kann und dass dieses Rot den Inhalt eines Pushs nicht beurteilt; ein Rot an einer anderen Stelle ist davon nicht gedeckt.

## Auflösungs-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-07-carveouts.md`
§Ziel-Form: Carveout — konkret und prüfbar. „Wenn Zeit ist" ist kein Trigger.

Ein Lauf der CI auf `main`, dessen Stand [slice-race-laufzeit-modell](../planning/in-progress/slice-race-laufzeit-modell.md) enthält, ist grün, und jede Zeile der Stufe `race` für die Pakete des Geltungsbereichs und die daraus aufgeteilten Pakete nennt höchstens 450 s. Nennt eine Zeile mehr, bleibt der Carveout aktiv, und der Planner legt den nächsten Schritt fest. Ein einzelner Lauf belegt den Stand dieses Laufs und keinen Abstand auf jeder Maschine; die Zeilen späterer Läufe liest der Integrationsschritt weiter mit (`SPEC-122` Nr. 5). Gepusht wird nur auf Anweisung des Users.

## Geltungs-Konfiguration

| Datei | Zeile/Section | Wert |
|---|---|---|
| keine | — | Nichts ist ausgenommen oder gesenkt; das Gate nennt die Kennung deshalb nicht in seiner Ausgabe. Offen: der Verweis in [`harness/README.md`](../../../harness/README.md) §Sensors (Zeile „Rote Gates“ und Spalte *Bindung* von `make test-race`) steht noch aus; Adresse Integrationsschritt (Planner) beim nächsten Stand, der diese Datei ändert. |

## Verifikation (nach Auflösung)

- [ ] Der Auflösungs-Trigger ist am Log eines Laufs der CI gelesen (Lauf, Stand, Zeiten je Paket).
- [ ] `make gates` grün ohne Ausnahme.
- [ ] `harness/README.md` §Sensors nennt den Carveout nicht mehr, falls der Verweis dort eingetragen war.
- [ ] Datei wird nach `docs/plan/carveouts/done/` bewegt (reiner `git mv`). <!-- d-check:ignore (done/ entsteht erst bei erster Carveout-Auflösung) -->
- [ ] Folge-Slice geschlossen oder explizit dokumentiert.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-12-01 | Angelegt | [slice-race-laufzeit-modell](../planning/in-progress/slice-race-laufzeit-modell.md) |
| 2026-12-02 | Folge-Slice geschlossen, Trigger nicht eingetreten: lokal in der Form von `SPEC-217` Nr. 5 c jedes Paket des Geltungsbereichs und die abgeteilten (`model/rueckgabezeichen`, `model/rueckgabesymbole`, `driving/admin/tokenentropie`) unter 450 s, auf dem Runner ungemessen; aktiv bis zum ersten Lauf der CI auf `main` nach dem Merge | [slice-race-laufzeit-modell](../planning/in-progress/slice-race-laufzeit-modell.md) §7 |
