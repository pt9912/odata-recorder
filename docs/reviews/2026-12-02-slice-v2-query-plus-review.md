# Review-Report: slice-v2-query-plus — 2026-12-02

**Review-Art:** Code — Diff gegen Plan, Spezifikation, Entscheidungen und Hard Rules; nicht gegen die DoD.

**Gegenstand:** `21d0f963..5ad388e0` (Commits `1bc363c4`, `5ad388e0`).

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

- Plan `slice-v2-query-plus` (§1 bis §4, §3 mit *Zusage · Fänger* Q1 bis Q13, N1, N2, *Generatoren und Mengen* und der Tabelle der Mutationen, §6 mit Raster *Konfiguration* und den zwei Zusatztabellen)
- `spec/lastenheft.md`: `LH-FA-17`, `LH-FA-08`, `LH-FA-04`, `LH-RB-01`
- `spec/spezifikation.md`: `SPEC-110` Nr. 1, 2, 9, 12, 17, 18; `SPEC-324`; `SPEC-139` Nr. 2; `SPEC-162` Nr. 2, 3; `SPEC-173` Nr. 4, 8 a bis d; `SPEC-175` Nr. 3, 6, 8; `SPEC-170` Nr. 6
- [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) (Satz je Service, Wahl im Composition Root; der V4-Pfad bleibt)
- `AGENTS.md` (Hard Rules, besonders §3.9, §3.11 bis §3.17)

**Eigene Läufe** (Container aus dem Image der Stufe `test`, ohne Netz, 4 GiB ohne Swap, 4 CPU, Wegwerfkopie aus `git archive 5ad388e0`, je Lauf unter der gemeinsamen Sperre; Skripte und Probe im Scratchpad, auf dem Host lief keine Toolchain; kein Lauf unter dem Detektor):

- Ohne Mutation: Pakete `urlparserv2` und `urlparser` ganz, in `src/bootstrap` `-run "QueryPlus|Doppelkonfiguration|BuildQueryPlus|WahlQueryPlus|M3KonfigDesMock"`, in `tests/integration` `-run V2Plus`: grün.
- Eigene Mutationen, je ein Prozess, gegen das ganze Paket `urlparserv2` bzw. eine Auswahl in `src/bootstrap` (`QueryPlus`, `Doppelkonfiguration`, `BuildQueryPlus`, `WahlQueryPlus`, `M3KonfigDesMock`, `TestVersion…`, `TestHybrid…`); Tabelle unten.
- Probe am gebauten Binary (`go build ./src/bootstrap/main`, `start` über Umgebungsvariablen im Modus `mock`, Ablage aus dem Aufbau von `v2Aufbau` bzw. `v2GemischtAufbau` im Testprozess): Tabelle unten.

**Eigene Mutationen** (Elemente, die die Tabelle der Mutationen in §3 nicht nennt, und die zwei als gleichwertig erklärten):

| Nr. | Mutation | Ergebnis |
|---|---|---|
| p9name | `query.go`: auch der Name geht durch die Lesart (`dekodiere(l.p.plusWert(seg.Name))`) | grün über das ganze Paket — gleichwertig (unten) |
| p9query | `parser.go`: die ganze rohe Query geht vor `gesamtform` durch die Lesart | grün über das ganze Paket — gleichwertig (unten) |
| u2 | keine Ersetzung, sobald der rohe Wert ein `%` trägt | rot (`TestPlusLesartAnJederStelle`, Stellen Anfang, Mitte und zwei hintereinander an `$filter` mit `%20`) |
| u3 | Ersetzung allein im ersten Segment der Query | rot (ebenda, Nachbar `z=a+b`) |
| u5 | keine Ersetzung in einem Wert mit `'` | rot (ebenda, Vorlagen mit Zeichenkette) |
| m1 | `liesQueryPlus`: an `2.0` bleibt der wirksame Wert ohne Angabe leer | rot (`TestQueryPlusFeld`, `null an 2.0`) |
| m2 | `dateiEintrag`: das Feld wird mit leerer Version gelesen | rot (`TestQueryPlusLesen`, Ort Feld, Version ungesetzt, `4.0`, `2.0`) |
| m3 | `liesQueryPlus`: jede Version außer `2.0`, auch die ungültige, meldet `nur für Version 2.0` | rot (`TestQueryPlusFeld`, `Version falschen Typs`) |
| m4b | Eintrag `4.0` der Tabelle bildet je Aufruf einen neuen Satz | rot (`TestM3KonfigDesMock`) |
| m5b | Eintrag `2.0`: leer gilt wörtlich (`d.QueryPlus == plusLeerzeichen`) | rot (`TestBuildQueryPlus`, Modus `mock`, Version `2.0`, leer) |

**Gleichwertigkeit von p9name und p9query** (Plan §3, Zeile Q9; §6, *Gleichwertige Mutanten*), unabhängig gelesen: Jeder Name mit `+` und jeder mit Leerzeichen fällt in `leseQuery` auf `option_name` (keiner ist eine der sieben Optionen oder eine Option außerhalb, `sonstigerName` und `einfacherName` nehmen beide Zeichen nicht an); die Ersetzung ändert weder `%XX` noch die Gültigkeit als UTF-8, also auch nicht `kodierung` und nicht die Folge der Prüfungen. Für die ganze Query: `QuerySegmente` trennt an `&` und `=`, nicht an `+` oder Leerzeichen; `pruefeArgumente` nimmt `0x20` als Zeichen an; Länge und Zahl der Segmente bleiben; der Wert einer Option außerhalb wird nicht gelesen; der Pfad ist ein eigenes Argument. Beide Mutanten ändern kein beobachtbares Ergebnis; die Begründung trägt.

**Ergebnis der Probe am Binary** (Modus `mock`, Ablage aus Aufnahme und Import der Referenzdienste):

| Fall | beobachtet |
|---|---|
| ein Service `2.0`, ohne `SERVICE_QUERY_PLUS` und mit `space` | `$filter=Name+eq+'Bolt'` 200 mit `Id` 2, gleich `%20`; `$orderby=Id+desc` 200 absteigend; `Id eq +2` 200 mit `Id` 2; `Id eq %2B2` 400 `ODR-E6005`; `1e+3` 400 `ODR-E6005`; `1e%2B3` 501 `ODR-E6006`; `'a%2Bb'` 200 leer; `sap-client=0+1` ohne Wirkung |
| ein Service `2.0`, `literal` | `$filter=Name+eq+'Bolt'` und `$orderby=Id+desc` 400 `ODR-E6005`, mit `%20` 200; `Id eq +2` 400 `ODR-E6005`; `1e+3` 501 `ODR-E6006` wie `1e%2B3` |
| Pfad `/Products('a+b')` | in allen drei Lesarten dieselbe Antwort (400 `ODR-E6005`) |
| `SERVICES_FILE` mit `4.0` und `2.0` (ohne, `space`, `literal` am V2-Eintrag) | V4: `$orderby=Name+desc` und `$filter=Name+eq+'x'` in allen drei 400 `ODR-E6005` in der Form von V4, mit `%20` 200; V2 liest nach seiner Einstellung |
| Start mit `SERVICE_QUERY_PLUS=plus` an `2.0`; `space` ohne Version; `literal` an `4.0`; `Space` an `4.0`; `space` an `v2`; `space` mit `SERVICES_FILE`; Feld `query_plus` `space` an `4.0` | Exit 1, je genau die Zeilen nach `SPEC-110` Nr. 18 a, b (die Form; `nur für Version 2.0`; `nur für Version 2.0`; allein die Form; allein die Zeile der Version; `zugleich mit SERVICES_FILE gesetzt` neben den Zeilen der Datei; `SERVICES_FILE[0].query_plus: nur für Version 2.0`), ohne den Wert |

Das beobachtete Verhalten deckt sich mit `SPEC-173` Nr. 8 c, mit dem Kapitel `Pluszeichen in der Abfrage` und der Zeile `SERVICE_QUERY_PLUS` des Handbuchs, auch mit der Folge im Betrieb (Vorzeichen, Exponent, `%2B` wie `literal`).

---

## Findings

Spalten nach dem §Output-Schema des Reviewer-Skills (`v6.18.1` · `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill).

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | LOW | Der Satz nennt als Grund, dass die Modi `record` und `replay` „die Abfrage nicht lesen“; `SPEC-110` Nr. 18 c sagt enger, dass sie die Query nicht über den URL-Leser lesen, und dasselbe Handbuch bildet im Abschnitt zum Match-Key den Schlüssel aus der Query (Schwärzen und Match-Key lesen sie). Ein Betreiber kann daraus schließen, die Query spiele beim Abspielen keine Rolle. | `AGENTS.md` §3.11; `SPEC-200` | `docs/user/benutzerhandbuch.md` · ``die Modi `record` und `replay`, die die Abfrage nicht lesen`` | nein | Handbuch-Satz breiter als die Bedingung im Code |
| F-2 | INFO | Für den Architect (Auftrag): die Lesart des Implementers zur Version falschen Typs neben gültigem `query_plus` (eine Zeile allein an `odata_version`, kein Grund am Wert) trägt der Wortlaut: `SPEC-110` Nr. 9 sagt für ein Feld falschen Typs „steht in der Datei und fehlt nicht“ (also nicht Vorgabe `4.0`), und Nr. 18 b nimmt einer Version, die weder als `2.0` noch als `4.0` gilt, den Grund am Wert. Die Zelle steht vom Implementer in der Zusatztabelle des Architect, nicht als offener Punkt in §6; ihr Fänger ist ein Fall (Zahl `2`, Wert `space`), m3 macht ihn rot, und der Code behandelt jeden falschen Typ und jeden gültigen Wert auf demselben Weg. | `AGENTS.md` §3.12, §3.13, §3.16 | `docs/plan/planning/in-progress/slice-v2-query-plus.md` · ``gültiger Wert und Feld `odata_version` falschen Typs (Implementer, 2026-12-02`` | ja — m3 gegen `make test` | Rasterzelle vom Implementer gesetzt |
| F-3 | INFO | Zeile Q13 nennt „Am Binary“, der Fänger fährt den Composition Root im Testprozess; der Plan sagt das selbst und adressiert die Frage in §6 an den Verifier. Die Probe dieses Reviews am gebauten Binary sah das zugesagte Verhalten (Tabelle oben). | `AGENTS.md` §3.11 | `docs/plan/planning/in-progress/slice-v2-query-plus.md` · ``Q13 \| Am Binary im Modus `mock` `` | nein | Plan nennt mehr als der Test |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/adapters/driven/odata/urlparserv2` | geprüft, ohne Befund: die Ersetzung liegt allein am Aufruf von `dekodiere` für den Wert, `pfad.go` und der Name rufen `dekodiere` ohne sie; Klasse Option × Stelle × Lesart als Generator (1000 Aufrufe, gezählt, Orakel ohne Code des Lesers), u2, u3, u5 rot; p9name und p9query gleichwertig (oben); `WithPlusLeerzeichen` schreibt das Feld allein im Bau (N1 mit Grund, Folge und Maß) |
| `src/adapters/driven/odata/urlparser` (Version `4.0`) | geprüft, ohne Befund: nicht im Diff, Tests grün; am Binary liest V4 `+` als `+` neben jedem V2-Wert |
| `src/bootstrap` (`konfig*.go`) | geprüft, ohne Befund: Schlüssel und Feld, Doppelkonfiguration über die fünf Einzelschlüssel, Gründe byte-gleich ohne Wert, ein Grund je Schlüssel (ungültiger Wert allein die Form, auch an `4.0`), falscher Typ allein „muss eine Zeichenkette sein“, `null` und Leerraum ungesetzt; m1 bis m3 rot |
| `src/bootstrap/version.go` | geprüft, ohne Befund: der Satz `4.0` bleibt je Tabelle geteilt (Rückfall und jeder V4-Dienst, m4b rot über `TestM3KonfigDesMock`), jeder V2-Dienst erhält einen eigenen Satz; `waehle` weist fremdes und an `4.0` nichtleeres `QueryPlus` vor der Ablage ab (`SPEC-139` Nr. 2), leer an `2.0` ist Leerzeichen (m5b rot); Import, Aufzeichnung und Replay rufen `ParseURL` nicht (allein `mock.go`), N2 trägt |
| [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) | geprüft, ohne Befund: kein Port ändert seine Signatur, die Einstellung ist kein Element des Modells, die Wahl liegt im Root |
| `tests/integration` | geprüft, ohne Befund: `TestV2PlusLesart` und `TestV2PlusNebenV4` zählen ihre Mengen; V4 neben V2 gegen V4 allein |
| `spec/spezifikation.md` | geprüft, ohne Befund: allein die *Stand*-Sätze entfallen und eine Zeile der Änderungs-Tabelle; kein Widerspruch zwischen den Straten |
| `docs/user/benutzerhandbuch.md` | geprüft: Zeile `SERVICE_QUERY_PLUS`, Zeile `SERVICES_FILE` und Kapitel `Pluszeichen in der Abfrage` decken sich mit dem Binary, die Folge im Betrieb nennt Modus, Version und fehlende Einstellung als Bedingung; Befund F-1 |
| Kataloge | geprüft, gelesen, nicht gefahren: der Schlüssel steht als Konstante in `konfig_version.go`, in `SPEC-110` Nr. 2 und 9, in `SPEC-324` und in der Tabelle des Handbuchs, nicht in `harness/katalog-ausnahmen.txt`; `make katalog-check` nicht selbst gefahren |
| Plan §3, §6 | geprüft: Zeilen Q1 bis Q13 gegen den Quelltext (jeder genannte Test liegt), Raster und Zusatztabellen mit Ort; F-2, F-3 |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 0 |
| LOW | 1 |
| INFO | 2 |

**Finding-Klassen dieses Laufs:** Handbuch-Satz breiter als die Bedingung im Code · Rasterzelle vom Implementer gesetzt · Plan nennt mehr als der Test

## Verdikt

**Merge-blockierend:** nein — kein HIGH, kein MEDIUM. F-1 ist ein Satz des Handbuchs, dessen Grund breiter ist als der Vertrag; das Verhalten am Binary deckt sich mit Vertrag und Handbuch.

**Übergabe:** F-1 an den Implementer; F-2 an den Architect (Bewertung der Lesart, die Entscheidung bleibt bei ihm); F-3 berührt den Liefer-Punkt „am Binary belegt“, den der Verifier prüft. Die Finding-Klassen gehen in die Closure §7. Dieser Report ersetzt keine Verifikation.
