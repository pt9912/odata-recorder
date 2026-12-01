# Review-Report: slice-v2-faenger — 2026-12-01

**Review-Art:** Code — geprüft gegen Plan, Spezifikation, Entscheidungen und Hard Rules, nicht gegen die DoD.

**Gegenstand:** `git diff a1230f1b..0fa3ffdf` (Zweig `slice-v2-faenger`; nur Tests und Plan).

**Skill:** `.harness/skills/reviewer.md` @ `0fa3ffdf` ·
**Modell:** claude-sonnet-5-5 · **Datum:** 2026-12-01

> **Zitier-Form** *(dieser Block bleibt stehen — er ist Norm, kein
> Ausfüll-Hinweis)*. Dieser Report friert ein; was er zitiert, bewegt sich
> weiter. Deshalb: **Kennung, nicht Adresse** — `slice-<Kennung>` statt seines
> Lifecycle-Pfads, `make <target>` statt eines Links auf die Sensor-Datei, eine
> Baseline-Stelle als Tag und Pfad in Inline-Code statt als Link. Ein `pfad`-Feld
> auf den geprüften Gegenstand ist davon nicht betroffen.

**Eingangs-Kontext:**

- Plan `slice-v2-faenger` (§1, §3 mit den Zeilen F01 bis F09, §6)
- Geber `slice-v2-payload-lesen`, `slice-v2-query`, `slice-v2-query-filter` (Absatz *Akzeptierte Negative nach der Verifikation*) und die Verifikation zu `slice-v2-query-filter`
- `SPEC-162` Nr. 6 und 7, `SPEC-164` Nr. 3 und 4, `SPEC-172` Nr. 3, `SPEC-173` Nr. 1, 3 bis 6, `SPEC-122`
- [ADR-0011](../plan/adr/0011-versionierter-adapter-fuer-odata-v2.md)
- `LH-FA-17`, `LH-QA-05`
- `AGENTS.md` (Hard Rules)

**Läufe dieses Reviews:** je im Container ohne Netz, 4 GiB, 4 CPU, unter der Sperre des Hosts, auf Wegwerfkopien im Scratchpad (Kopie schreibgeschützt eingehängt, Arbeitskopie im Container), Image `odata-recorder:race` (Mutationen `sha256:d6434de39da7`; Probe und Laufzeit `sha256:f1a35a77aabf`, der Tag war inzwischen neu gebaut). Mutationen: je eine Ersetzung im Produktcode, `go test -count=1` des ganzen Pakets ohne Detektor, Klasse `andere`, ein Prozess je Mutation. `make gates` und `make gegenproben` sind nicht gefahren; `make docs-check` ist über diesen Report gefahren.

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Die Ersatzzeichen je Stelle sind eine Auswahl, die weder alle Nachbarn der Klassen noch den Trenner der anderen Stelle führt. Fünf Mutanten bleiben im ganzen Paket grün: die Guid-Form nimmt U+0060 (Nachbar unter `a`) als Hex-Ziffer; die Guid-Form nimmt `:` als Trenner; der Datums-Trenner an Stelle 4 bzw. 7 nimmt `:`; der Uhrzeit-Trenner nimmt `-`. Jeder ändert das Verhalten (`literal` wird `wert`, beides `400` mit `ODR-E6005`). Der Plan führt die Zeichen als Aufzählung und nennt als Prüfgrenze allein „eine Ersetzung je Lauf“, ohne Grund und Folge für die übrigen Zeichen. | `SPEC-173` Nr. 5 c; `SPEC-164` Nr. 4 b; `AGENTS.md` §3.17, §3.15; Skill *Fänger schmaler als Zusage* | `src/adapters/driven/odata/urlparserv2/fl_menge_test.go` · „func flV4Ersatz(form string, p int) []string“ | ja — Schleife über die ASCII-Zeichen je Stelle in `make test` | Fix deckt die genannten Elemente, nicht die Klasse (Ersatzzeichen als Auswahl) |
| F-2 | MEDIUM | Die `wert`-Formen von `$select` führen das doppelte Element nur als doppelten Namen, nicht als doppeltes `*`, das der Vertrag ausdrücklich nennt und der Code in einem eigenen Zweig behandelt. Die Mutation „zweites `*` vor der Zählung als `wert` gemeldet“ bleibt im ganzen Paket grün; mit 257 Elementen liefert sie `wert` statt `zu_viele`. | `SPEC-162` Nr. 6; `AGENTS.md` §3.15; Skill *Fänger führt nur eine Form der Eingabe* | `src/adapters/driven/odata/urlparserv2/query_test.go` · „func selectFormen(doppelt string) []string“ | ja — Form `*` in `TestRangElementzahl` | Fänger führt nur eine Form der Eingabe |
| F-3 | MEDIUM | F06 sagt „jeder Wortlauf unmittelbar vor `(` außer `not`“ zu, eine unbeschränkte Menge; Plan und Test nennen dafür weder Prüfgrenze noch Grund und Folge (der Absatz *Prüfgrenzen* führt F01 bis F03 und F07). Die Mutation „kein Aufruf, wenn der Lauf mit `_1` beginnt“ bleibt im ganzen Paket grün (`_1(1)` wird `wert` statt `filter`). | `AGENTS.md` §3.17, §3.15; Skill *Fänger schmaler als Zusage* | `docs/plan/planning/in-progress/slice-v2-faenger.md` · „Prüfgrenzen: F01 und F02 Ringlänge 12 und Anhang 4“ | nein — Aussage des Plans | Unbeschränkte Menge ohne benannte Prüfgrenze |

## Mutationen dieses Reviews

| Zeile | Mutation | Herkunft | Ergebnis |
|---|---|---|---|
| F01 | Markierung bei 4 Einträgen geleert | Geber | rot, `TestVertrag` N1 (Leser kehrt nicht zurück) |
| F01 | ein Ring der Länge 14 gilt als abgeleitet; nur die ersten 7 Typen markiert | neu, jenseits der Prüfgrenze (Länge 12, Anhang 4) | grün, von der benannten Prüfgrenze gedeckt |
| F02 | Kreisprüfung vor der Suche nach dem Typ des Sets | Geber | rot, `TestVertrag` N1 |
| F02 | Typ des Sets nach 15 Typen nicht mehr erkannt | neu | rot, an `Y.S12_1_A4` |
| F03 | Rückkehr nach `literal_typ` am dritten Teil | Geber | rot, `TestSchluesselLiteralPaar` |
| F03 | Rückkehr nach `literal_typ` ab dem 15. Teil | neu | rot, `TestSchluesselLiteralPaar` |
| F04 | leeres Element vor der Zählung | Geber | rot, `TestRangElementzahl` |
| F04 | zweites `*` vor der Zählung | neu | grün (F-2) |
| F04 | innerer Leerraum vor der Zählung | neu | grün, konstruierte Mutation ohne eigenen Befund |
| F05 | Zählung hinter der Schleife | Geber | rot, `TestRangElementzahl` |
| F05 | nachgestellter Leerraum hinter `desc` vor der Zählung | neu | grün, konstruierte Mutation ohne eigenen Befund |
| F06 | `null` kein Aufruf | Geber | rot, `TestFlAufrufWortlaeufe` |
| F06 | `mOd` kein Aufruf | neu | rot, `TestFlAufrufWortlaeufe` |
| F06 | Lauf mit `_1` am Anfang kein Aufruf | neu | grün (F-3) |
| F07 | Ziffer an Stelle 0 des Datums ungeprüft | Geber | rot, `TestFlV4FormPositionen` |
| F07 | `G` an der letzten Stelle der Guid-Form | neu | rot, `TestFlV4FormPositionen` |
| F07 | U+0060 als Hex-Ziffer; `:` als Trenner der Guid; `:` an Stelle 4 bzw. 7 des Datums; `-` als Trenner der Uhrzeit | neu | grün, alle fünf (F-1) |
| F08 | `+INF` als `literal_typ`; `-iNf` im Test des Literal-Laufs als `-INF` | Geber | rot, `TestFlInfNanSchreibweise` |
| F08 | `+Nan` als `literal_typ` | neu | rot, `TestFlInfNanSchreibweise` |
| F08 | `-INF` mit Anhang als Literal-Lauf | neu | rot im Bestand (`TestFlMinusLaeufe`, `TestFlNichtUnterstuetzt`) |
| §6 | `-iNf` allein im Fall `-INF` von `laufLiteral` | äquivalente Mutante | grün |

**Äquivalente Mutante (§6 des Plans): bestätigt.** `laufLiteral` hat genau eine Aufrufstelle, hinter `literalLauf`. Ein Lauf, der ohne Beachtung der Schreibweise `-INF` gleicht, kommt dort nur durch den Vergleich `s == "-INF"` an: die Guid-Form hat 36 Zeichen, und hinter `-` steht weder Ziffer noch `.`.

**Nicht äquivalent:** für die fünf Mutanten von F-1 und je den von F-2 und F-3 liefert eine Probe-Eingabe am unveränderten Code `literal`, `zu_viele` bzw. `filter` und an der Mutation `wert`.

Außerhalb des Pakets importiert allein `src/bootstrap` den Leser. Der Mutant zu U+0060 bleibt auch in `./src/bootstrap/...` grün; die Läufe zu zwei weiteren Mutanten gegen dieses Paket hat dieses Review abgebrochen, um die Sperre des Hosts freizugeben.

## Laufzeit unter dem Detektor

`go test -race -count=1 -p 1`, ein Lauf je Seite, vier CPUs, Last des Hosts 8,0 vor und 6,6 nach dem Lauf beider Seiten, Messender der Reviewer:

| Paket | `a1230f1b` | `0fa3ffdf` |
|---|---|---|
| `jsoncodecv2` | 36,5 s | 32,8 s |
| `urlparserv2` | 1,6 s | 2,0 s |

Ein Gewinn oder Verlust ist daraus nicht abzuleiten. Beide Pakete liegen weit unter der Schwelle von 450 s aus `SPEC-122` Nr. 5.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/hexagon/ports/outbound/outboundtest/` (F01, F02) | geprüft, ohne Befund: die Erwartung folgt aus dem Aufbau des Modells, nicht aus dem Leser; die Formen des früheren Modells `Y` (Selbstbezug, Ring über 2 und 3, Anhang) sind in der Schleife enthalten; die Nullwert-Prüfung ist hinzugekommen; `Y` nutzt sonst kein Test |
| `src/adapters/driven/odata/urlparserv2/rang_test.go` (F03) | geprüft, ohne Befund: die 1600 früheren Fälle bleiben, nur die Zählung ist getrennt (1525 Paare, 75 Einzelverstöße); Teilezahl 2 bis 16 mit jedem geordneten Stellenpaar; Prüfgrenze benannt |
| `src/adapters/driven/odata/urlparserv2/query_test.go` (F04, F05) | Befund F-2; sonst ohne Befund: die 323 früheren Fälle bleiben, Gegenprobe an der Grenze, die Namen der Formen kollidieren nicht mit der Namensliste |
| `src/adapters/driven/odata/urlparserv2/fl_menge_test.go` (F06 bis F08) | Befunde F-1, F-3; sonst ohne Befund: Testpaket extern; `flV4Orakel` arbeitet mit eigenen Mustern aus dem Wortlaut und ruft keinen Code des Lesers; keine frühere Prüfung entfernt oder abgeschwächt |
| Produktcode, `spec/` | geprüft, ohne Befund: im Diff unverändert |
| `AGENTS.md` §3.2, §3.7, §3.18 | geprüft, ohne Befund: keine `//nolint`-Direktive, Kommentare mit Mengen, die zu den Zählprüfungen passen, Zeichen jenseits von ASCII aus Werten gebaut, `git diff --check` leer |
| [ADR-0011](../plan/adr/0011-versionierter-adapter-fuer-odata-v2.md) | geprüft, ohne Befund: Schnitt und Abhängigkeiten der Adapter unverändert |
| F09 (akzeptiertes Negativ) | geprüft, ohne Befund: Grund, Folge und Maß stehen in der Zeile |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 3 |
| LOW | 0 |
| INFO | 0 |

**Finding-Klassen dieses Laufs:** Fix deckt die genannten Elemente, nicht die Klasse · Fänger führt nur eine Form der Eingabe · Unbeschränkte Menge ohne benannte Prüfgrenze

## Verdikt

**Merge-blockierend:** nach der Klassifikation des Skills ja (drei MEDIUM). Kein Befund betrifft den Produktcode, kein Bestandstest ist gelockert, und die nachgefahrenen Mutanten der Geber sind rot.

**Übergabe:** Findings gehen an den Implementer; ob nachgezogen oder als akzeptiertes Negativ mit Grund und Folge geführt wird, entscheidet nicht dieser Report. Die Finding-Klassen gehen in die Slice-Closure. DoD-Konformität prüft der Verifier.
