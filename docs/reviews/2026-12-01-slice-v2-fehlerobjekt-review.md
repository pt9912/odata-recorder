# Review-Report: slice-v2-fehlerobjekt — 2026-12-01

**Review-Art:** Code — Diff gegen Plan, Spezifikation, Entscheidungen und Hard Rules; nicht gegen die DoD.

**Gegenstand:** `afc95d94..4fe7e785` (Merge-Basis mit `main`; Slice-Commits `0b7591f1`, `6b97a3ef`, `4fe7e785`; der Merge `92f69edf` bringt `slice-v2-funktionsimport` und [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) und ist allein an seinen Aufrufstellen von `v2Fehlerobjekt` gelesen).

**Skill:** `.harness/skills/reviewer.md` im Stand von `4fe7e785` ·
**Modell:** claude-opus-5-5 · **Datum:** 2026-12-01

**Eingangs-Kontext:**

- Plan `slice-v2-fehlerobjekt` (§1, §3 mit G1 bis G10 und N1 bis N3, Mutations-Tabelle, §4, §6 mit Raster)
- `spec/lastenheft.md`: `LH-FA-17`, `LH-QA-05`
- `spec/spezifikation.md`: `SPEC-006`, `SPEC-136` Nr. 8, `SPEC-139` Nr. 11 b und e, `SPEC-170` Nr. 2, `SPEC-172` Nr. 6 e und g, `SPEC-195` Nr. 4 und 10, `SPEC-280` Nr. 2
- [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) (löst [ADR-0011](../plan/adr/0011-versionierter-adapter-fuer-odata-v2.md) ab)
- `AGENTS.md` (Hard Rules), `docs/user/benutzerhandbuch.md`, offene Entscheidung Nr. 55, `BEO-REPO/regel-in-zwei-adaptern-ohne-sensor`

**Eigene Läufe** (Wegwerfkopie aus `git archive 4fe7e785`, Stufen `source` und `build` mit eigenem Tag gebaut, je Lauf ein Container ohne Netz, 4 GiB, 4 CPU, Mutation per `docker cp`, unter der gemeinsamen Sperre; keine Toolchain auf dem Host):

- Probe am gebauten Binary, Modus `mock`, `SERVICES_FILE` mit `/v2` (Version `2.0`) und `/v4` (Version `4.0`) im selben Prozess, Anfragen roh über `nc`: unter `/v2` tragen `400` `ODR-E5003` (auch mit Query), `HEAD` darauf (Kopf samt `Content-Length: 116`, kein Body), `404` `ODR-E7001` (auch an `$metadata`), `501` `ODR-E6006` (`POST`) und `400` `ODR-E5006` (`/v2/Products#f`, `/v2?x=1#f`) die Form von V2 mit `Content-Type: application/json;charset=utf-8`, `DataServiceVersion: 2.0` und Korrelations-ID; zwei Anfragen auf einer Verbindung tragen je eine Kopfzeile. Unter `/v4`, ohne Service (`/nichts`, `/v2x/Products`, `/v2%2FProducts`, absolute Form `http://x/v2/Products`) und bei `/v2#f` bleibt die gemeinsame Form ohne Kennzeichen. Modus `replay` mit denselben Services: jede Fehlerantwort in der gemeinsamen Form.
- Nicht am Binary erreicht: `503` beim Herunterfahren und `500` `ODR-E9001`; beide hält `TestFehlerformStellen` im Adapter.
- Eigene Mutationen (je ein Lauf, `-count=1`; Basis grün für `httpodata` mit `-run 'Fehlerform|PaketNennt'`):

| Mutation (eigene) | Ergebnis |
|---|---|
| M1: der Adapter gibt der Funktion `r.URL.EscapedPath()` vor dem ersten `?` statt des Request-Targets | grün in `src/adapters/driving/httpodata/` (ganzes Paket) und in `tests/integration/` mit `-run TestV2` |
| M4: `fehlerform` vergleicht `saetze[i].Version == version2` selbst | rot, `TestVersionLiteraleAnEinerStelle` (Datei und Zählung) |
| M5: `fehlerform` nimmt `!etagFuerSatz(saetze[i], true)` statt `v2FormFuerSatz` | grün in `src/bootstrap/` (`TestVersionLiteraleAnEinerStelle`, `TestFehlerform*`); bei zwei Versionen gleichwertig |

Nicht gefahren: `make gates`, `make test-race` (G10 nicht nachgemessen), `make handbuch-check`, `make katalog-check`, die Mutations-Tabelle des Implementers.

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | `SPEC-136` Nr. 8 sagt der Funktion den Pfad „wie `Anfrage.Pfad`“ zu; `TestFehlerformPfad` führt nur Ziele in Pfadform. M1 bleibt grün; unter M1 erhielte `GET http://x/v2/Products` (am Binary `404` `ODR-E5005`, Pfad ohne Service) die Form von V2 statt der gemeinsamen Form (N1). | `AGENTS.md` §3.15; `SPEC-136` Nr. 8 | `src/adapters/driving/httpodata/fehler.go` · `pfad, _, _ := strings.Cut(r.RequestURI, "?")`; `src/adapters/driving/httpodata/fehlerform_test.go` · `"/a/b": "/a/b", "/a/b?": "/a/b"` | ja — `make test` mit M1 (bleibt grün) | Fänger führt nur eine Form der Eingabe |
| F-2 | LOW | Die Zuordnung nach `SPEC-195` Nr. 4 steht im Root (`formDienstFuer`, `unterFormRoot`) ein zweites Mal neben `dienstFuer` des Mock. Beide Kopien prüft je eine eigene Fallmenge gegen die Spezifikation (G6: 25 Fälle; `TestDienstWahl`: 60 Zellen, 4 Ordnungen); dass sie gleich bleiben, prüft kein Fänger. §3 des Plans nennt die Kopie als Umsetzung, nicht als akzeptiertes Negativ mit Grund und Folge. | `BEO-REPO/regel-in-zwei-adaptern-ohne-sensor`; `AGENTS.md` §3.15 | `src/bootstrap/fehlerform.go` · `func unterFormRoot(root, pfad string) bool` | nein | Regel an zwei Stellen, Gleichheit ohne Fänger |
| F-3 | LOW | `SPEC-139` Nr. 11 b sagt, kein anderer Code des Roots vergleiche eine Version mit `4.0` oder `2.0` außer der Prüfung der Konfiguration. `v2FormFuerSatz` vergleicht `satz.Version == version2` (wie zuvor `etagFuerSatz`); der Diff zieht Nr. 11 e nach, Nr. 11 b nicht. | `AGENTS.md` §3.9 | `src/bootstrap/version.go` · `return satz.Version == version2`; `spec/spezifikation.md` · „kein anderer Code des Roots vergleicht eine Version mit `4.0` oder `2.0`“ | nein | Berichtigung erreicht nicht jede Stelle |
| F-4 | LOW | §6 *Ort der Version* stützt die Entscheidung auf [ADR-0011](../plan/adr/0011-versionierter-adapter-fuer-odata-v2.md) („Keine neue ADR: die ADR trägt das“); nach dem Merge `92f69edf` ist sie durch [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) abgelöst. Gegen [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) gelesen hält der Diff die Wahl im Root, Ports und Modell bleiben unverändert, und der Adapter kennt keine Version. | `AGENTS.md` §3.9 | `docs/plan/planning/in-progress/slice-v2-fehlerobjekt.md` · „Keine neue ADR:“ | nein | Plan nennt abgelöste ADR |
| F-5 | INFO | Das Handbuch sagt die Form von V2 „auch für die Abweisung einer Anfrage mit `#`“ zu. Am Binary trägt `GET /v2#f` (Root, dahinter `#` ohne `?`) die gemeinsame Form, weil `/v2#f` byteweise unter keinem Root liegt. Das folgt aus `SPEC-136` Nr. 8 und `SPEC-195` Nr. 4. `/v2/Products#f` und `/v2?x=1#f` tragen die Form von V2. | `SPEC-136` Nr. 8 | `docs/user/benutzerhandbuch.md` · „auch für die Abweisung einer Anfrage mit `#`“ | nein | Randform der Zuordnung im Handbuch nicht genannt |
| F-6 | INFO | `Add` statt `Set` ist hier gleichwertig: Jede Antwort hat einen frischen Header-Satz, und kein Weg setzt die Kopfzeile vorher. Auf der Leitung steht der Name kanonisiert (`Dataserviceversion`), wie bei den Erfolgsantworten über `ziel.Add`. `TestPaketNenntOperationenJeEinmal` zählt Aufrufe nach Selektor-Namen und zählt `Add` nicht. | Maintainability | `src/adapters/driving/httpodata/fehler.go` · `h.Add(d.Kennzeichen.Name, d.Kennzeichen.Wert)` | nein | Gleichwertige Umsetzung, Wächter zählt nach Namen |
| F-7 | INFO | Für den Client nennt das Handbuch die Abweichung bei Code und Sprachkennung. Die dritte Abweichung aus Nr. 55, das Kennzeichen `2.0` statt `1.0` beim Hersteller, nennt es nicht. Nr. 55 ist offen, und die Annahme „beim Vertrag bleiben“ steht in §6 mit Adresse. | `LH-FA-17`; offene Entscheidung Nr. 55 | `docs/user/benutzerhandbuch.md` · „findet sie hier nicht“ | nein | Folge im Betrieb im Handbuch unvollständig |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/adapters/driving/httpodata/` | F-1, F-6; sonst ohne Befund: eine Stelle schreibt das Fehlerobjekt, die Funktion wird je Antwort einmal und nach dem Kontextfehler nie gerufen, Zählung, Korrelations-ID, `Connection: close` und `HEAD` sind in beiden Formen gleich (am Binary für `HEAD` bestätigt), kein Wert der Anfrage erreicht Body oder Kopf |
| `src/bootstrap/` | F-2, F-3; sonst ohne Befund. Die Funktion ist allein in `mock` mit einem V2-Service gesetzt (am Binary: `replay` ohne Form). Sie liest nur ihre Kopie der Dienste. Wurzeln und Sätze sind dieselben wie in `baueMock`. Gegen den abgebrochenen Kontext des Starts hält `context.WithoutCancel`, und `SchreibeFehler` liest keinen Wert daraus. Die Erweiterung von `TestVersionLiteraleAnEinerStelle` lockert den Fänger nicht (M4 rot); M5 ist gleichwertig. |
| `src/hexagon/` | geprüft, ohne Befund: kein Port, kein Modell und kein Dienst geändert; der Mock ruft `SchreibeFehler` weiter nie (`SPEC-195` Nr. 10) |
| `tests/integration/` | geprüft, ohne Befund: `v2Fehlerobjekt` ist umgekehrt und vergleicht Body und Kopf byte-genau. Das gilt an allen Aufrufstellen, auch an der des Funktionsimports. `v2GemeinsamesObjekt` hält den V4-Service daneben, `replay` und den Pfad ohne Service. `HEAD` auf einen Fehler hat einen Fall. |
| `spec/` | F-3; sonst ohne Befund: die *Stand*-Sätze in `SPEC-006`, `SPEC-136` Nr. 8, `SPEC-139` Nr. 11 e und `SPEC-170` Nr. 2 sind entfernt; die Zeile der Änderungs-Tabelle passt zum Diff |
| `docs/user/` | F-5, F-7; sonst ohne Befund: das Beispiel gleicht dem Body am Binary, `target` entfällt mit Folge genannt, `record` und `replay` sind abgegrenzt, keine Kennung der Planung |
| `docs/plan/planning/` | F-2, F-4; sonst ohne Befund: Zusage · Fänger, Mutations-Tabelle mit Raten zu G10, Raster und Messung stehen in §3, §4 und §6; Nr. 55 ist als Annahme mit Adresse vermerkt |
| Commit-Messages | geprüft, ohne Befund: `LH-FA-17` (und `LH-QA-05`) genannt; keine `//nolint`-Direktive im Diff |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 1 |
| LOW | 3 |
| INFO | 3 |

**Finding-Klassen dieses Laufs:** Fänger führt nur eine Form der Eingabe · Regel an zwei Stellen, Gleichheit ohne Fänger · Berichtigung erreicht nicht jede Stelle · Plan nennt abgelöste ADR · Randform der Zuordnung im Handbuch nicht genannt

## Verdikt

**Merge-blockierend:** ja, allein F-1 (MEDIUM, Fänger; am Binary verhält sich der Produktcode wie zugesagt).

**Übergabe:** F-1, F-2 und F-4 an den Implementer, F-3 an den Architect (Wortlaut von `SPEC-139` Nr. 11 b); F-5 bis F-7 verlangen keine Aktion. Die Finding-Klassen gehen in die Closure-Notiz des Slice. Der Report ersetzt keine Verifikation.
