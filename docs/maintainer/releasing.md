# Release — Ablauf für Maintainer

**Art dieses Dokuments:** Betriebs-Dokument für Maintainer (Rang 6 der Source Precedence, [`harness/README.md`](../../harness/README.md)). Es nennt, was ein Release voraussetzt und wie es abläuft, soweit der Stand des Repos es trägt. Widerspricht es einer höheren Quelle, gewinnt die Quelle. Ein Release ist bisher nicht erschienen; was als **Vorschlag** oder **offen** markiert ist, entscheidet der User ([Offene Entscheidungen](../plan/planning/offene-entscheidungen.md) Nr. 60 bis 63).

## Voraussetzungen

Alle gelten für **einen** Commit, den Release-Commit.

| Voraussetzung | Wie geprüft | Stand |
|---|---|---|
| Lastenheft `Accepted` | Statuszeile von [`spec/lastenheft.md`](../../spec/lastenheft.md); ein Change Request seither steht dort in §7 | `Accepted`, Version 1.0.0 |
| Beleg je abnahmebindender Anforderung | [Beleg-Stand zur Erstabnahme](../plan/planning/beleg-erstabnahme.md); die Release-Notiz nennt seine Grenzen und Vorbehalte | Auslesestand zu `951b1798`; spätere Merges sind dort genannt, nicht neu ausgelesen |
| `make gates` grün | lokal auf dem Release-Commit | je Release neu |
| Gegenproben aktuell | `make gegenproben` meldet „Eingaben unverändert“ oder läuft grün; der Stempel `harness/gegenproben.stempel` gehört zum Release-Commit | je Release neu |
| CI grün auf genau diesem Commit | Workflow `gates` (Push auf `main`), Lauf gelesen; ein Lauf auf einem anderen Commit zählt nicht | setzt einen Push voraus, nur auf Anweisung |
| Lasttest `abnahme` (`LH-QA-01`) | `make lasttest` (Profil `abnahme`, rund 50 Minuten); neu nötig, sobald ein Merge seit dem letzten Lauf den Weg einer gemessenen Antwort (`GET` in `replay` oder `mock`) ändert | letzter Lauf auf `951b1798`; ob die späteren Merges den Weg ändern, ist nicht geprüft, **Vorschlag:** vor dem ersten Release neu fahren |
| Carveouts | kein Eintrag unter [`docs/plan/carveouts/`](../plan/carveouts/README.md) außerhalb von `done/`; ein aktiver steht in der Release-Notiz mit Trigger und Folge-Slice | keiner aktiv |

## Version

Die Version kommt allein über die Make-Variable `VERSION` ins Binary: `make build`, `make image` und `make test-image` reichen sie als `--build-arg VERSION` an das `Dockerfile` (Fragmente [`harness/mk/go-gates.mk`](../../harness/mk/go-gates.mk) und [`harness/mk/image.mk`](../../harness/mk/image.mk)); die Stufe `build` setzt sie per `-ldflags -X main.version` und prüft sie mit `pruefung build`. Ohne Angabe ist sie `dev`. Eine Datei `VERSION` gibt es nicht. Das Binary nennt sie beim Kommando `version`.

**Vorschlag** (offen, Nr. 60 und 61): Semantic Versioning `X.Y.Z`, der Tag `vX.Y.Z` annotiert auf dem Release-Commit, `VERSION` ohne `v`.

## Ablauf

1. Release-Commit festlegen; die Voraussetzungen oben auf ihm prüfen.
2. Tag setzen: `git tag -a vX.Y.Z -m "<Kurztext>" <Commit>` (Form nach Nr. 61).
3. Image bauen: `make image VERSION=X.Y.Z` (Image `odata-recorder:image`).
4. Image prüfen: `make test-image VERSION=X.Y.Z`.
5. Release-Notiz schreiben: aus der [Roadmap](../plan/planning/in-progress/roadmap.md) (Meilensteine, abgeschlossene Wellen) und den Ergebnis-Notizen der seit dem letzten Release geschlossenen Wellen (die Roadmap verlinkt sie unter *Abgeschlossene Wellen*); dazu Grenzen und Vorbehalte des Beleg-Stands und aktive Carveouts. Ihr Ort ist offen (Nr. 62).
6. Veröffentlichen: **offen.** Ein GitHub-Release (Nr. 62) und eine Registry für das Image (Nr. 63) sind nicht eingerichtet; kein Ziel lädt etwas hoch.

## Was ein Release nicht tut

- Kein Push von Commit oder Tag ohne Anweisung des Users.
- Keine Lockerung eines Gates und kein Übergehen einer roten Prüfung ([`AGENTS.md`](../../AGENTS.md) §3.6); ein rotes Gate verhindert das Release.
- Keine Änderung am Lastenheft außer über einen Change Request (dort §7).
- Kein Bau mit Netz außer der Stufe `deps`; das Image entsteht wie jeder Prüflauf über `make`.
