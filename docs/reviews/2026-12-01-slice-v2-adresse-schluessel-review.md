# Review-Report: slice-v2-adresse-schluessel — 2026-12-01

**Review-Art:** Code — geprüft gegen Plan, Spezifikation, Entscheidungen und Hard Rules, nicht gegen die DoD.

**Gegenstand:** `git diff 8be23490..730921af` (Zweig `slice-v2-adresse-schluessel`).

**Skill:** `.harness/skills/reviewer.md` @ `730921af` ·
**Modell:** claude-sonnet-5-5 · **Datum:** 2026-12-01

> **Zitier-Form** *(dieser Block bleibt stehen — er ist Norm, kein
> Ausfüll-Hinweis)*. Dieser Report friert ein; was er zitiert, bewegt sich
> weiter. Deshalb: **Kennung, nicht Adresse** — `slice-<Kennung>` statt seines
> Lifecycle-Pfads, `make <target>` statt eines Links auf die Sensor-Datei, eine
> Baseline-Stelle als Tag und Pfad in Inline-Code statt als Link. Ein `pfad`-Feld
> auf den geprüften Gegenstand ist davon nicht betroffen.

**Eingangs-Kontext:**

- Plan `slice-v2-adresse-schluessel` (§1, §3 mit Z1 bis Z12 und N1 bis N3, §6)
- `SPEC-172` Nr. 5, 6 a, h, k und *Ungeprüft*; `SPEC-173` Nr. 3; `SPEC-160` Nr. 6; `SPEC-126` Nr. 11
- [ADR-0001](../plan/adr/0001-implementierungssprache-go.md), [ADR-0011](../plan/adr/0011-versionierter-adapter-fuer-odata-v2.md)
- `LH-FA-17`
- `AGENTS.md` (Hard Rules)

**Läufe dieses Reviews:** im Container ohne Netz, 4 GiB, 4 CPU, unter der Sperre des Hosts, auf Wegwerfkopien im Scratchpad (schreibgeschützt eingehängt, Arbeitskopie im Container), Image `odata-recorder:test`. Mutationen: je eine Ersetzung im Produktcode, `go test -count=1 -run "Schluessel|Adresse|V2|Schreib"` über `jsoncodecv2` und `tests/integration` ohne Detektor, Klasse `andere`, ein Prozess je Mutation. `make gates` und `make gegenproben` sind nicht gefahren; `make docs-check` ist über diesen Report gefahren.

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Die Form je Teil hat für einen Schlüsselteil vom Typ `Edm.Int64` keinen Fänger. Wird die Prüfung durch „angenommen“ oder „nicht leer“ ersetzt, bleiben alle gewählten Tests grün; ein zusammengesetzter Schlüssel mit Guid- oder Zeitpunkt-Teil schriebe dann etwa `L=01` oder einen beliebigen Text in die Adresse statt `ErrUngueltig`. | `SPEC-172` Nr. 6 h („Die Form gilt je Teil“); `AGENTS.md` §3.15, §3.17; Skill *Fänger führt nur eine Form der Eingabe* | `src/adapters/driven/odata/jsoncodecv2/schreiber_schluessel_test.go` · „// ein Teil nicht kanonisch, an jedem Teil“ (das Modell dort führt `Edm.Int32`, `Edm.Boolean`, `Edm.Decimal`, `Edm.Guid`) | ja — ein Fall `Edm.Int64` neben einem Guid-Teil in `make test` | Fänger führt nur eine Form der Eingabe |
| F-2 | INFO | Das Handbuch nennt als Grenzen der URL zwei Beispiele (512 Bytes je Schlüsselteil, 16 Teile), nicht die Länge des Pfads von 2048 Bytes. Sie war in der Probe schon mit Teilen unter 512 Bytes erreicht (zwei lange Zeichenketten, die zweite prozentkodiert: Pfad 2054 Bytes, `400`). Der Architect hat die Beispiel-Form entschieden (Plan §6, *Maß von N2*); keine Aktion erwartet. | `SPEC-160` Nr. 6; Plan N2 | `docs/user/benutzerhandbuch.md` · „Eine Adresse über den Grenzen einer URL ist auch dann“ | nein — Aussage des Handbuchs | Grenze im Handbuch nur als Beispiel genannt |

## Probe am gebauten Binary

Wegwerf-Fixture (eigene `$metadata` und Collections), Aufnahme und Import im Testprozess, danach das mit `go build` gebaute Binary im Modus `mock` als eigener Prozess. Je Entity der Collection: `GET` auf den Pfad aus `__metadata.uri`; gezählt als gleich nur `200` mit dem Body `{"d":<Element>}`, byte-gleich.

| Set | Schlüssel | Entities | gleich | `400` mit `ODR-E6005` |
|---|---|---|---|---|
| `SK` | eine Zeichenkette: `'`, `,`, `=`, `/`, `//`, `..`, `#`, `%`, `%2F`, `?`, `&`, `+`, Leerzeichen, Klammern, Steuerzeichen, Nicht-ASCII, Literale bis 512 Bytes | 64 | 64 | 0 |
| `CS` | zwei Zeichenketten, Folge der Keys gegen die Folge der Properties | 64 | 62 | 2 (Pfad über 2048 Bytes) |
| `CK` | acht Teile aller sieben Typen, Zeichenketten mit denselben Sonderzeichen | 61 | 61 | 0 |
| `DT` | Zeitpunkt: Bruchteil 0 bis 3 Ziffern, Ursprung, davor, Jahre 0001 und 9999 | 9 | 9 | 0 |
| `GK` | Guid | 1 | 1 | 0 |
| `Basis` | Guid und Zeitpunkt, Basis- und abgeleiteter Typ | 2 | 2 | 0 |
| `MK` | `Edm.Decimal` mit 1, 511, 512, 513, 600 Zeichen | 5 | 3 | 2 (Literal über 512 Bytes) |
| `N16`, `N17` | 16 und 17 Guid-Teile | 2 | 1 | 1 (17 Teile) |
| `Lang` | drei Zeichenketten, jede unter 512 Bytes dekodiert | 1 | 0 | 1 (Pfad über 2048 Bytes) |

Jede Adresse innerhalb der Grenzen von `SPEC-160` Nr. 6 führte zur selben Entity; die Adressen je Set waren paarweise verschieden. Die Zeichenkette `[REDACTED]` ist nicht in der Probe: der Import weist sie als Schlüssel ab (`ODR-E6101`, `schluessel`; `SPEC-126` Nr. 11, außerhalb des Diffs).

## Mutationen dieses Reviews

| Mutation | Ergebnis |
|---|---|
| Schlüsselteil `Edm.Decimal` mit 1025 Zeichen angenommen | rot, `TestSchluesselZusammengesetztUngueltig` |
| Schlüsselteil `Edm.Decimal` mit 1024 Zeichen abgewiesen | rot, `TestSchluesselZusammengesetztUngueltig` |
| gemeinsame Grenze der Länge um eins erhöht | rot, `TestSchluesselZusammengesetztUngueltig` |
| Teil `Edm.Int64` ungeprüft | grün (F-1) |
| Teil `Edm.Int64` nur auf „nicht leer“ geprüft | grün (F-1) |
| Teil `Edm.Int32` ungeprüft | rot, `TestSchluesselZusammengesetztUngueltig` |
| Teil `Edm.Boolean` ungeprüft | rot, `TestSchluesselZusammengesetztUngueltig` |
| Typ des Schlüsselteils nach Stelle statt nach Namen der Property | rot, allein `TestSchluesselKeysJeTyp` |
| Ende eines Teils ohne Zeichenkette am letzten `,` | rot, sechs Tests, darunter `TestV2AdresseLiestDerURLLeser` |
| Zerlegung nur, wenn beide Typen Guid und Zeitpunkt vorkommen | rot, zwölf Tests, darunter `TestV2AdresseFolgt` |
| verdoppeltes `'` am Ende des Rests als Ende gelesen (`i+2` statt `i+1`) | grün; gleichwertige Mutation (der Rest beginnt dann mit `'`, und jeder Weg endet in `ErrUngueltig`), kein Befund |
| `<Name>=` darf fehlen | rot, `TestSchluesselZusammengesetztUngueltig` |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/adapters/driven/odata/jsoncodecv2/` (Produktcode) | geprüft, ohne Befund: Form je Teil nach `SPEC-172` Nr. 6 h, `Keys` der Entity bzw. des Sets, Import-Richtung unverändert, Kommentare ohne verworfene Alternative oder abwesenden Text |
| Plan N3 gegen den Code des Lesers | geprüft, ohne Befund: Guid wird kleingeschrieben, `null`, Marker und U+0000 sind als Schlüssel abgewiesen, ein Schlüsselteil mit nicht unterstütztem Typ lässt keinen Schlüssel entstehen (`entity.go`) |
| `src/adapters/driven/odata/jsoncodecv2/` (Tests) | Befund F-1; sonst ohne Befund |
| `tests/integration/v2_rundlauf_test.go` | geprüft, ohne Befund: der angepasste Fall ist nicht geschwächt (sieben statt zwei Typen, Adresse weiter wörtlich, `200` mit byte-gleichem Body statt `400`, Zählprüfung auf beide Mengen); die Formen ohne Präfix weist der URL-Leser weiter in `urlparserv2` ab |
| `tests/integration/v2_adresse_test.go` | geprüft, ohne Befund; die Menge von `TestV2OrakelOhneCode` ist unverändert |
| `docs/user/benutzerhandbuch.md` | geprüft: die Sätze zu Schreibweise, Prozentkodierung, `GET` und Grenzen hielten in der Probe; INFO F-2 |
| `spec/spezifikation.md` | geprüft, ohne Befund: *Stand* entfällt, Grenze je Teil passt zu Nr. 6 k, *Ungeprüft* nennt nicht mehr, als die genannten Tests führen, Historie mit zwei Zeilen; `spec/lastenheft.md` und `spec/architecture.md` unverändert |
| Alte Aussage an anderen Stellen (`spec/`, `harness/`, `docs/user/`, `src/`, `tests/`) | geprüft, ohne Befund |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 1 |
| LOW | 0 |
| INFO | 1 |

**Finding-Klassen dieses Laufs:** Fänger führt nur eine Form der Eingabe · Grenze im Handbuch nur als Beispiel genannt

## Verdikt

**Merge-blockierend:** ja — F-1 (MEDIUM, Zusage ohne Fänger für einen Typ).

**Übergabe:** F-1 und F-2 gehen an den Implementer; die Finding-Klassen gehen zusätzlich in die Slice-Closure §7. Der Report ersetzt keine Verifikation.
