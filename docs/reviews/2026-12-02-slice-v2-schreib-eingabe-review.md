# Review-Report: slice-v2-schreib-eingabe — 2026-12-02

**Review-Art:** Code — Diff gegen Plan, Spezifikation, Entscheidungen und Hard Rules; nicht gegen die DoD.

**Gegenstand:** `f6217456..df0985b2`; Slice-Commit `df0985b2`.

**Skill:** `.harness/skills/reviewer.md` @ `c3741274` ·
**Modell:** claude-opus-5-5 · **Datum:** 2026-12-02

> **Zitier-Form** *(dieser Block bleibt stehen — er ist Norm, kein
> Ausfüll-Hinweis; die `<Platzhalter>` darin sind Formbeispiele)*. Dieser
> Report friert ein; was er zitiert, bewegt sich
> weiter. Deshalb: **Kennung, nicht Adresse** — `slice-<Kennung>` statt seines
> Lifecycle-Pfads, `make <target>` statt eines Links auf die Sensor-Datei, eine
> Baseline-Stelle als **Tag + Pfad in Inline-Code** statt als Link
> (`v<X.Y.Z>` · `regelwerk/<datei>.md` §<Abschnitt>). Der vendored Baum trägt
> genau einen Tag; der Sprung löscht den alten, und ein Link darauf färbt beim
> nächsten Bump ein Artefakt rot, das niemand mehr anfassen darf. Ein `pfad`-Feld
> auf den **geprüften Gegenstand** ist davon nicht betroffen — es zitiert den
> Stand des Laufs und darf ihn festhalten (`v<X.Y.Z>` ·
> `regelwerk/grundlagen-harness-dateien.md` §harness/README.md als
> Einstiegspunkt — diese Zeile ist selbst ein Beispiel der Form).

**Eingangs-Kontext:**

- Plan `slice-v2-schreib-eingabe` (§1 bis §4, §3 mit Tabelle *Zusage · Fänger* E1 bis E20 und N1, Mutationstabelle, Raten von E17, Generator, N2; §6 mit Raster, Zusatztabellen *Art × Hülle* und *Paare*)
- `spec/lastenheft.md`: `LH-FA-07` (Client-Bodies, Negative), `LH-FA-17`, `LH-QA-05`, `LH-RB-01`; `LH-FA-04` aus der Commit-Nachricht
- `spec/spezifikation.md`: `SPEC-172` Nr. 3 bis 5 und Nr. 8 (a) bis (k); `SPEC-180` (Kopf, Nr. 1 bis 5); `SPEC-181` Nr. 1, 2, 6, 7, 8; `harness/vertraege/SPEC-128-groessenmarke.md` Nr. 1, 5 d, 10 e, 12
- [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) (im Plan und in der Folgepflicht genannt): kein neues Element des Modells, Satz der Version `2.0` ohne `Eingabe`
- `AGENTS.md` (Hard Rules, besonders §3.7, §3.9, §3.10, §3.11, §3.15 bis §3.17)
- vorherige Findings am Modul: Reports zu `slice-v2-rundlauf` und `slice-v2-schreib-replay` (Paket `jsoncodecv2`)

**Mutationen des Reviewers** (Wegwerfkopien im Scratchpad unter `eingabe-review/`, ein Container aus `odata-recorder:test` ohne Netz, 4 CPU, 4 GiB, unter `flock`; die überlagerte Datei je Mutation per Diff gegen das Original geprüft; je Mutation `go test -count=1 -run <Test>` im Paket; ungemutiert `ok` in 49,3 s; Last des Hosts beim Start 9,2). Rot heißt `--- FAIL` des genannten Tests mit der Meldung der Zusage, nie Bau oder Absturz.

| Mutation | Zeile | Ergebnis |
|---|---|---|
| Prüfung „Navigation `d` am Typ des Sets“ in `eingabeHuelle` entfernt | E8 | rot, `TestEingabeHuelle` (`DN {"d":{"Id":1}}`) |
| Prüfung „Property `d` am Typ des Sets“ entfernt | E8 | rot, `TestEingabeHuelle` (`DP`, `DU`) |
| Hülle fällt ein zweites Mal (rekursiv) | E8 | rot, `TestEingabeHuelle` (`{"d":{"d":{}}}`) |
| `__deferred` mit Nicht-Objekt angenommen | E10 | rot, `TestEingabeNavigation` |
| abstrakter Typ des Sets ohne `type` angenommen | E9 | rot, `TestEingabeAbstrakt` |
| `uri` in `__metadata` als String geprüft (eigene Mutation, Form `{"uri":5}`) | E9 | rot, `TestEingabeMetadata` |
| Marker nicht auf gewöhnlich gesetzt (`gewoehnlich.marker = false` entfernt) | E11 | rot, `TestEingabeMarker` |
| zweite Stelle der Werte: `Edm.Boolean` nimmt den String `"true"` an | E11 | rot, `TestEingabeWerte` |
| Medientyp mit `strings.TrimSpace` statt Leerzeichen und Tabulator | E4 | rot, `TestEingabeCharsetPositionen` |
| `charset` in Anführungszeichen angenommen | E4 | rot, `TestEingabeCharset` |
| `Edm.Date` als unterstützt | E10 | rot, `TestEingabeMitglieder` |
| nicht unterstützte Property erforderlich | E12 | rot, `TestEingabePflicht` (`/U0`) |
| nullbare Schlüssel-Property nicht erforderlich | E12 | rot, `TestEingabePflicht` (`fehlt Id`) |
| U+0000 im Schlüssel nur am Anfang geprüft | E13 | rot, `TestEingabeSchluesselNul` |
| Schlüsselteil `Edm.Guid` in Anführungszeichen | E13 | rot, `TestEingabeSchluessel` (`K5`) |
| `MERGE` in `EingabeArt.Gueltig` (`src/hexagon/model/eingabe.go`) | E20 | rot, `TestEingabeProgrammfehler` (`art MERGE`) |
| Fixture „Kontext vor Content-Type“ ohne `cancel()` | E17 | **grün**, `TestEingabeGleichzeitig` (F-1) |
| Fixture „Fehler von `src`“ liefert einen vollständigen Body mit `io.EOF` | E17 | **grün**, `TestEingabeGleichzeitig` (F-1) |

Nicht selbst gefahren: die Raten von E17 unter dem Detektor (keine vollen Race-Läufe in diesem Review) und die Aussage, die Tests von `jsoncodec` und `src/hexagon/model` blieben bei `MERGE` grün (E20).

---

## Findings

Spalten gespiegelt aus dem §Output-Schema des Reviewer-Skills; bei Abweichung gilt der Skill bzw.
`v6.18.1` · `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill.

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | `TestEingabeGleichzeitig` prüft von seinen 26 Zweigen nur die Zahl der Ursachen, nicht, dass die vier Zweige ohne Ursache (Kontext vor dem `Content-Type`, Kontext nach dem Lesen, Fehler von `src`, Programmfehler) ihren Weg nehmen; beide Fixture-Mutationen oben bleiben grün. Versagen: verliert eine Fixture ihren Weg, läuft der Weg von `eingabeLesefehler` für Fehler von `src` oder der Kontext-Weg nicht mehr gleichzeitig, und ein Zustand dort bleibt für `make test-race` und den Wirkungs-Fänger ungemeldet; der Test der Version 4 zählt Kontexte und Programmfehler. | `AGENTS.md` §3.10, §3.15; Skill MEDIUM „Zweig ohne Lauf unter dem Detektor“ | `src/adapters/driven/odata/jsoncodecv2/eingabe_vertrag_test.go` · `if len(ursachen) != 17 {` | ja — Fixture-Mutation „Kontext vor Content-Type ohne `cancel()`“, `go test -run '^TestEingabeGleichzeitig$'` bleibt grün | Zweigmenge des Gleichzeitig-Tests ohne Zählprüfung |
| F-2 | LOW | Die Commit-Nachricht des Slice nennt `LH-FA-04` (Deterministisches Replay); der Slice berührt Replay nicht, sein `Bezug` nennt `LH-FA-07`, `LH-QA-05`, `LH-RB-01`. | `harness/README.md` §Traceability rules; `AGENTS.md` §5 Nr. 1 | Commit `df0985b2` · `(LH-FA-17, LH-FA-04)` | nein — der Hook prüft nur, dass eine Kennung steht | Commit nennt fremde Anforderung |
| F-3 | LOW | Der Kopf des Plans nennt `SPEC-172` Nr. 8 weiter mit „*Stand:* nicht geliefert“, während derselbe Commit diesen *Stand*-Satz aus der Spezifikation entfernt. | `AGENTS.md` §3.9 | `docs/plan/planning/in-progress/slice-v2-schreib-eingabe.md` · `(Vertrag dieses Lesers, *Stand:* nicht geliefert)` | nein | Plan-Kopf nicht nachgezogen |
| F-4 | INFO | N2 steht „außerhalb der Tabelle, damit die Formel der Marke unverändert bleibt“: eine Zeile, die nach dem Code in die Tabelle käme, änderte die Formel (`SPEC-128` Nr. 1) und machte `make groessenmarke` rot; der Vertrag kennt keine Form für eine nach dem Code hinzukommende Zeile. Grund, Folge und Maß von N2 sind genannt, und E6 verweist auf N2. Hinweis an Planner und Architect (`SPEC-128`), keine Aktion des Implementers. | `harness/vertraege/SPEC-128-groessenmarke.md` Nr. 1, 12 b | `docs/plan/planning/in-progress/slice-v2-schreib-eingabe.md` · `außerhalb der Tabelle, damit die Formel der Marke unverändert bleibt` | nein | Negativ außerhalb der Tabelle wegen der Formel |
| F-5 | INFO | Die Regel „`Edm.Date` gehört in V2 nicht zu den sieben Typen“ steht im Paket jetzt an drei Stellen (`entity.go`, `schreiber_bau.go`, neu `eingabeUnterstuetzt`); `TestEingabeWerteWieAntwort` vergleicht nur Typen der sieben, eine Abweichung der Menge zwischen beiden Lesern fängt nur je die eigene Tabelle. Betrifft `slice-v2-datetimeoffset`, der dieselbe Stelle ändert. | Maintainability; `SPEC-172` Nr. 3 | `src/adapters/driven/odata/jsoncodecv2/eingabe_deuten.go` · `p.Unterstuetzt() && p.EdmType != "Edm.Date"` | nein | Typenmenge an mehreren Stellen im Paket |

## Negativbefunde

Die gezielt erfragten Punkte, je mit Ergebnis:

| Bereich | Ergebnis |
|---|---|
| Hülle `d` (mit und ohne, Typ mit eigenem Mitglied `d` als Property, nicht unterstützte Property und Navigation, höchstens einmal) | geprüft, ohne Befund: `eingabeHuelle` folgt `SPEC-172` Nr. 8 d (Typ des Sets, wirksame Members; das Modell führt geerbte mit); drei Mutationen rot |
| `__metadata.type` (abgeleitet, abstrakt, Ring, `#`, Alias) | geprüft, ohne Befund: `abgeleitet` (unverändert) weist abstrakte Typen ab und hält eine Besuchsliste; der abstrakte Typ des Sets ohne `type` ist `odata_typ` an `…/__metadata/type`; Mutation rot |
| `__deferred` | geprüft, ohne Befund: genau ein Mitglied mit Objekt; 18 Formen `navigation`, Mutation rot |
| Namen mit `@` und `__`, leerer Name, `d` neben einem Mitglied | geprüft, ohne Befund: 19 andere Namen × 7 Werte, auch an `Open` |
| Atom/XML | geprüft, ohne Befund: `application/atom+xml` und `application/xml` sind `content_type` ohne `Read` |
| `MERGE` als `EingabePatch`, kein neues Element des Modells ([ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)) | geprüft, ohne Befund: der Diff berührt `src/hexagon/model` nicht; die Mutation `MERGE` in `Gueltig` fängt dieses Paket, wie die Zeile E20 und die Mutationstabelle sagen |
| Werte nur über `lesWert` | geprüft, ohne Befund: `eingabeProperty` ruft `lesWert` mit dem Marker auf gewöhnlich; daneben stehen nur die Regeln von Nr. 8 g, h (`null` und U+0000 am Schlüssel); eine eingeschobene zweite Stelle ist rot |
| Gegenstück Schreiber → Leser (E18) | geprüft, ohne Befund: `TestEingabeGegenstueck` schreibt mit `NewSchreiber` und liest mit `EingabePut`; der Marker `[REDACTED]` kommt als Escape und wird `string` |
| E17, Umbau von `TestEingabeGleichzeitig` | gleichzeitige Aufrufe vor den einzelnen: schärft für einen Zustand, der erst beim ersten Aufruf entsteht (er entsteht dann gleichzeitig); `soll` entsteht danach ohne absolutes Orakel, das tragen die Tabellen-Tests, die im Paket vorher laufen. Befund zur Zweigmenge: F-1 |
| Überschreitung der Marke (2755 gegen 2700, Eintrag 2800) | geprüft, ohne Befund: `git diff --numstat 8a4b9941..df0985b2` über die Pfade des Blocks ergibt 2755; der Grund nennt Fänger (Achse Hülle, Formen von `__metadata`, `__deferred`, Navigation, Raten von E17), kein Fänger fehlt der Marke wegen; das entspricht `SPEC-128` Nr. 12 a |
| Binary unverändert (`NurLesend`) | geprüft, ohne Befund: `src/bootstrap/version.go` ändert sich nicht, `jsoncodecv2.NewEingabe` hat außerhalb der Tests keinen Aufrufer; `TestV2Methoden` ist auf `main` seit dem Basis-Commit unverändert |
| `src/adapters/driven/odata/jsoncodecv2/` (Produktcode) | geprüft: Kommentare tragen Zusage oder Abgrenzung, kein Konjunktiv, kein abwesender Text; Befund nur F-5 |
| `spec/spezifikation.md` | geprüft, ohne Befund: beide *Stand*-Sätze entfallen, Historie mit Zeile; kein Widerspruch zwischen den Straten |
| Plan §3, §6 | geprüft; Befunde F-3 und F-4. Jede Testkennung der Spalte *Fänger* existiert (`TestKeinPaketImportiertEineAndereVersion` und `TestV2Methoden` außerhalb des Pakets) |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 1 |
| LOW | 2 |
| INFO | 2 |

**Finding-Klassen dieses Laufs:** Zweigmenge des Gleichzeitig-Tests ohne Zählprüfung · Commit nennt fremde Anforderung · Plan-Kopf nicht nachgezogen · Negativ außerhalb der Tabelle wegen der Formel · Typenmenge an mehreren Stellen im Paket

## Verdikt

**Merge-blockierend:** ja — F-1 (MEDIUM) ist offen; nach §5 des Plans schließt der Slice nicht mit einem offenen MEDIUM.

**Übergabe:** F-1 bis F-3 gehen an den Implementer; F-4 geht als Hinweis an Planner und Architect (`SPEC-128`). Die Finding-Klassen gehen in die Closure §7. Dieser Report ersetzt keine Verifikation.
