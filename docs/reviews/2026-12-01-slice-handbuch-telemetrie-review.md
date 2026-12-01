# Review-Report: slice-handbuch-telemetrie (Teil 1) — 2026-12-01

**Review-Art:** Code — geprüft gegen Plan, Spezifikation, Verträge und Hard Rules, nicht gegen die DoD.

**Gegenstand:** `git diff f9c2cf29..bfb2e427` (Zweig `slice-handbuch-telemetrie`; Commits `fb8d14c3`, `bfb2e427`).

**Skill:** `.harness/skills/reviewer.md` @ `bfb2e427` ·
**Modell:** claude-sonnet-5-5 · **Datum:** 2026-12-01

> **Zitier-Form** *(dieser Block bleibt stehen — er ist Norm, kein
> Ausfüll-Hinweis)*. Dieser Report friert ein; was er zitiert, bewegt sich
> weiter. Deshalb: **Kennung, nicht Adresse** — `slice-<Kennung>` statt seines
> Lifecycle-Pfads, `make <target>` statt eines Links auf die Sensor-Datei, eine
> Baseline-Stelle als Tag und Pfad in Inline-Code statt als Link. Ein `pfad`-Feld
> auf den geprüften Gegenstand ist davon nicht betroffen.

**Eingangs-Kontext:**

- Plan `slice-handbuch-telemetrie` (§1, §2 nur zur Abgrenzung, §3 mit Tabelle, Lieferung und Zeittest, §6 mit Raster und Zusatztabelle)
- `SPEC-200` (Nr. 1, 6 b, 6 e, 7 a, 7 b, 7 d, 7 f, 7 h, 14 i bis l, Gegenprobe H12 bis H14, Stand), `SPEC-102` (Fälle 238 bis 240)
- [ADR-0004](../plan/adr/0004-vertraege-der-harness-werkzeuge-im-ordner-harness.md), [ADR-0005](../plan/adr/0005-gegenproben-ausserhalb-der-gate-kette.md)
- `LH-QA-05`, `LH-RB-04`, `LH-RB-01`
- `AGENTS.md` (Hard Rules)
- Review-Report zu `slice-handbuch-mock` (Befund F-10 zum Zeittest)

**Läufe dieses Reviews** (Mutationen nur in Wegwerfkopien; `docker run` ohne Netz, 4 GiB, 4 CPU, unter der Sperre des Hosts):

- `pruefung`: `go vet`, `gofmt`, `go test` grün (74 s); `gofmt`, `go vet` und die Handbuch- und Hüllen-Tests von `gegenproben` mit `pruefung` im PATH grün (H1 bis H14).
- Stufe `handbuch` im Worktree ohne ihren Cache gefahren: `pruefung handbuch: ok`.
- Detektor: `go test -race -run TestHandbuchAblauf` im Image `RACE_IMAGE`: grün.
- `make gegenproben` ist nicht gefahren.

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | HIGH | Der neue Kommentar begründet die Reihenfolge im Konjunktiv über die verworfene Alternative und nennt die Uhr-Schranke als Grund; die im Plan gemessene Ursache (`text file busy` bei gleichzeitigen Fällen) steht nicht darin. Wer die Schranke ändert, hält danach `t.Parallel()` für wieder zulässig und holt das Rot zurück. | `AGENTS.md` §3.7, §3.11; Skill *Kommentar trägt keine der Kommentar-Klassen* | `tools/pruefung/handbuch_runde6_test.go` · „Fälle wären die Last, gegen die sie steht.“ | nein — kein Gate liest Kommentare | Kommentar über die verworfene Alternative |
| F-2 | MEDIUM | Der Lauf mit Ablauf ist eine zweite Aufrufstelle des Binary; Argumente und Umgebung der Beispiel-Datei sowie „nie die des Prozesses“ haben dort keinen Fänger und keine Tabellenzeile. `append(os.Environ(), bsp.env...)` übersteht `go test` der Stufe `pruefung` und die Stufe `handbuch` (gemessen); `nil` für Umgebung oder Argumente übersteht die Tests des Ablaufs und der Umgebung und H1 bis H14. | `AGENTS.md` §3.15 (Aufrufstellen); `SPEC-200` Nr. 7 a, 7 b, 7 f | `tools/pruefung/handbuch_ablauf.go` · „neuerProzess(bin, bsp.env, bsp.args, arbeit, u.Zeitgrenze)“ | ja — Test mit Ablauf, Paar `-e` und Argument | Zusage ohne Fänger an der zweiten Aufrufstelle |
| F-3 | MEDIUM | Dass allein die Ausgabe des Binary maskiert wird und die Datei nie, fängt nichts: Die Mutation, die bei Dateien mit Ablauf auch die erwartete Fehlerausgabe maskiert, übersteht die ganze Suite und H1 bis H14. Folge wäre falsches Grün: Eine Datei mit beliebiger wörtlicher Zeit gliche jeder Ausgabe (am Original Exit 1, gemessen). | `AGENTS.md` §3.15, §3.10; `SPEC-200` Nr. 7 h („in der Ausgabe des Binary“) | `tools/pruefung/handbuch_beispiel.go` · „case ist != bsp.stderr:“ | ja — Test mit wörtlicher Zeit in einer Datei mit Ablauf | Lockerung der Maske ohne Fänger |
| F-4 | MEDIUM | Kommentar und Plan nennen mehr, als die Fänger prüfen: Der Test sagt „zwei Dateien mit demselben Port“, sein Ersatz-Binary öffnet keinen; die Zusatztabelle nennt dafür Zeile 8 (Vergleich nach dem Ende) statt des Tests `Nacheinander`; Zeile 4 führt H12 neben der Mutation „wartet auf eine Zeile statt *k*“, H12 hat aber *k* = 1. | `AGENTS.md` §3.11, §3.16; Skill *Kommentar oder Plan nennt mehr Elemente als der Test* | `tools/pruefung/handbuch_ablauf_test.go` · „zwei Dateien mit demselben Port“; Plan §6 · „zwei Dateien mit demselben Port“ | nein | Kommentar oder Plan nennt mehr als der Test |
| F-5 | LOW | Zwei Lesarten sind im Code entschieden und stehen weder im Vertrag noch als offener Punkt in §6: welche Zeilen zu *k* zählen, wenn die Ausgabe nicht mit den `time=`-Zeilen beginnt, und ob M1 eine letzte Zeile ohne Zeilenende ersetzt (Code und Test: ja; die Rasterzelle sagt „byte-gleich verglichen“ und nennt Nr. 7 d, 7 f). Grün oder Rot ändert keine der beiden, nur Schritt oder Wortlaut der Meldung. | `AGENTS.md` §3.13, §3.16, §3.12 | `tools/pruefung/handbuch_ablauf_test.go` · „auch die ohne Zeilenende“ | nein | Randform ohne Ort im Vertrag |
| F-6 | LOW | Für Mutationen der Zeilen 4 und 7 (Klasse nebenläufig) nennt der Plan 5 von 5 oder „je einmal“ statt der Wiederholung mit `-count=20`. Das akzeptierte Negativ zum Ende-Zweig nennt „1 von 1“ und „selten“, aber kein Maß, wie oft der Zweig erreicht wird. | `AGENTS.md` §3.10, §3.15 | Plan §3 · „5/5 ohne zusätzliche Last“ und „überlebt (1 von 1)“ | nein | Rate unter der verlangten Wiederholung |
| F-7 | INFO | Die Ursache des Zeittests ist hier nicht nachgestellt: Stand `f9c2cf29`, `-test.parallel=16`, 0 rot von 40 Prozessen (16 Rechenschleifen) und 0 von 36 (`GOMAXPROCS=16`, 8 Schleifen), gegen 6 von 120 im Plan. Der Mechanismus ist schlüssig, und `t.Parallel()` entfernt die Gleichzeitigkeit, die ihn braucht; im Paket steht kein weiteres. Das ist die Ursache, nicht das Symptom; dieselbe Form in `tools/gegenproben` steht in §6. | Maintainability | `tools/pruefung/handbuch_runde6_test.go` · „t.Run(z.name+"/"+stelle“ | ja — wiederholter Lauf unter Last | Flackern nicht unabhängig nachgestellt |
| F-8 | INFO | Maß zum Ende-Zweig: 0 von 1000 Läufen eines sofort selbst endenden Ersatz-Binary meldeten `Ablauf gescheitert`, am Original und mit der Mutation (4 CPU, Load Average rund 4). Am Original hängt `unbereit` nicht am gewählten Zweig. | Maintainability | `tools/pruefung/handbuch_ablauf.go` · „l.unbereit = !errb.istBereit()“ | ja — Probe-Test | Maß eines akzeptierten Negativs |
| F-9 | INFO | Das Beispiel zur abgeschalteten Zertifikatsprüfung nennt `UPSTREAM_URL=http://upstream.example`; ohne TLS gibt es kein Zertifikat, die Warnung erscheint trotzdem. Das Beispiel zeigt das Binary richtig; ob es den Leser leitet, ist Sache der Abnahme. | Maintainability (Validator) | `docs/user/benutzerhandbuch.md` · „ohne Prüfung des Zertifikats des Upstreams“ | nein | Beispiel mit unpassender Voraussetzung |

### Eigene Mutationen

| Mutation | Ergebnis |
|---|---|
| Argumente `nil`, Umgebung `nil`, Umgebung des Prozesses dazu (Lauf mit Ablauf) | überlebt (F-2) |
| erwartete Fehlerausgabe mit Ablauf auch maskiert | überlebt (F-3) |
| Maske auch ohne Ablauf auf die Datei | rot: `MaskeNurHier` |
| Leerzeichen hinter der Zeit wahlweise; Jahr `\d+`; Leerraum vor `time=`; ohne `(?m)` | rot: `MaskeForm` (ohne `(?m)` auch `WartetAufAlleZeilen`) |
| `zeitZeilen` zählt über die erste fremde Zeile hinaus | rot: `BeginntMitZeit`, `Zeilenzahl` |
| Senden ohne Argument schickt `Kill` | rot: `Signal` |
| `unbereit` nur bei abweichendem Ausgangswert | rot: `EndetVorBereitschaft` |
| Vergleich der Fehlerausgabe nur als Präfix | rot: `VergleichNachEnde`, `ByteGleich` |
| Platzhalterprüfung auch auf der Standardausgabe | überlebt; strenger als der Vertrag, kein falsches Grün |
| Index der Trennzeile `< 2` statt `!= 2` | überlebt; gleichwertig (`schneide` verlangt die Trennzeile zuerst) |
| Ende-Zweig wertet als „unbereit“ | überlebt (F-8) |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `tools/pruefung` — Maske M1 im vorliegenden Stand (Durchlass, Platzhalter, Zeit nur in der Fehlerausgabe und nur mit Ablauf) | geprüft, kein Weg zu falschem Grün gefunden; ungefangen ist die Lockerung aus F-3 |
| `tools/pruefung` — Lauf mit Signal (Reihenfolge, Zeitgrenze, Datenrennen, Selbstende) | geprüft, ohne weiteren Befund |
| `src` (nicht im Diff; gelesen) — die Signale sind angemeldet, bevor der Start eine Zeile schreibt; die Warnungen stehen vor `start: bereit` | geprüft, ohne Befund |
| `tools/gegenproben` — H12 bis H14, Zählung 240, Hüllen | geprüft, ohne Befund |
| `docs/user` — Kapitel *Logzeilen* und drei Beispiele gegen Code und gebautes Binary, Verweise auf Abschnitte, Aussagen ohne Beispiel | geprüft, ohne Befund außer F-9 |
| `harness/vertraege` — Stand in `SPEC-200`, Fälle 238 bis 240 in `SPEC-102` | geprüft, ohne Befund |
| `docs/plan` — Dateiliste, Größe (993 nachgerechnet), Risiken | geprüft; Befunde F-4 bis F-6 |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 1 |
| MEDIUM | 3 |
| LOW | 2 |
| INFO | 3 |

**Finding-Klassen dieses Laufs:** Kommentar über die verworfene Alternative · Zusage ohne Fänger an der zweiten Aufrufstelle · Lockerung der Maske ohne Fänger · Kommentar oder Plan nennt mehr als der Test · Randform ohne Ort im Vertrag · Rate unter der verlangten Wiederholung

## Verdikt

**Merge-blockierend:** ja — F-1 (HIGH) und F-2 bis F-4 (MEDIUM). Das Verhalten des vorliegenden Stands ist an den geprüften Stellen richtig; die Befunde betreffen Fänger, Kommentare und Plan.

**Übergabe:** Findings gehen an den Implementer; die Finding-Klassen gehen zusätzlich in die Slice-Closure §7. Die DoD prüft der Verifier.
