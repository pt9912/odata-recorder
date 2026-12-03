# Slice slice-v2-filter-in: Operator `in` in `$filter` der Version 2.0

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese Datei liegt (`open/`, `next/`, `in-progress/`, `done/`); er wechselt nur durch `git mv`, siehe Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.

**Welle:** [welle-odata-v2-iam](../welle-odata-v2-iam.md), Bedarf-Schritt 1 (Roadmap, *Reihenfolge nach Bedarf*).

**Bezug:** [LH-FA-17](../../../../spec/lastenheft.md#lh-fa-17--weitere-odata-versionen-kann) Zusage i, `LH-QA-05`, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-173` Nr. 10 (`in` lesen; Nr. 5 und 11 geändert) · `SPEC-165` Nr. 6 (Knoten `FilterIn`) · `SPEC-167` Nr. 3 f und Nr. 7 (Typprüfung) · `SPEC-191` Nr. 2 e (Auswertung) · `SPEC-174` (Kompatibilitätsfehler) · `LH-FA-17.a`.
Der Verweis zeigt **aufwärts**: Die Spezifikation nennt diesen Slice nie.

**Verantwortlich:** —

**Autor:** pt9912 (Architect-Lauf, Bedarf von open-iam). **Datum:** 2026-12-03.

---

## 1. Ziel und Abgrenzung

**Ziel:** Ein V2-Dienst im Modus `mock` beantwortet `$filter=Name in ('a','b')` und `$filter=Name in 'a','b'`, allein und verknüpft mit `eq` und `and` (`LH-FA-17` Zusage i).

**Bedarf** (Beleg, `/Development/open-iam/spec/specification.md`): SPEC-505 Nr. 6 (zweite Abfrage „gefiltert mit `in` in Blöcken von höchstens 1000 Werten“), Nr. 7 („ein `in`-Filter höchstens 1000 Werte“), SPEC-507 Nr. 4 (`status in 't','f','T','F','e','d'` bei jedem Lesen von `User`: **ohne Klammer**).

**Entscheidungen des Architect** (kein Owner-Entscheid nötig, der Bedarf trägt sie; Vertrag: `SPEC-173` Nr. 10):

- **Beide Formen:** geklammert (`in ('a','b')`, Wortlaut der Zusage i) und ohne Klammer (`in 'a','b'`, die Form, die der Bedarf schreibt). Der Plan des Planners kannte nur die geklammerte; der Bedarf entscheidet.
- `in` ist ein eigener Knoten `FilterIn{Eigenschaft, Werte}`, keine Umschreibung zu `eq` und `or` (1000 Werte ergäben rund 4000 Knoten und verletzten die Grenzen von `SPEC-164` Nr. 7); die Wirkung ist die von `eq` mit `or`, ohne unbekannt (`null` trifft nie).
- Links steht allein eine Property; Werte sind Literale (Zusage i), `null` und Properties in der Liste sind `501`; 1 bis 1000 Werte, der 1001. ist `zu_viele` (`400`).
- **Abweichung vom Plan der Anlage:** `in` gilt ohne Beachtung der ASCII-Schreibweise wie jedes Schlüsselwort (`SPEC-164` Nr. 3; die Zeile „`IN`, `In` nicht lesbar“ und „klein geschrieben (wie `eq`)“ widersprach der Regel, die `eq` selbst hat).
- **Länge der Query:** für `urlparserv2` bis 32768 Bytes statt 8192 (`SPEC-173` Nr. 10 e); mit 8192 passten 1000 Werte nur bis 7 Zeichen je Wert, der Bedarf liest in Blöcken von 1000. Der Implementer zieht die Grenzfälle der Länge im Leser von V2 nach (die Zahl 8192 steht in `SPEC-173` Nr. 1 nicht mehr); `urlparser` (Version 4) behält 8192.
- Version `4.0` bleibt unverändert.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- `in` mit Ausdruck links (Funktion, Arithmetik) — der Bedarf nennt es nicht; Kompatibilitätsfehler `filter` (`SPEC-173` Nr. 10 a).
- `in` in `$orderby`, `$select`, `$expand` — kein Bedarf.
- Dienste der Version `4.0` — unverändert (`LH-FA-17` Satz „Dienste der Version V4 verhalten sich unverändert“).
- Aufzeichnung und Match-Key — die Query bleibt wie aufgezeichnet.

## 2. Definition of Done

- [ ] Leser von `$filter` V2 liest `in` nach dem Vertrag, Auswertung im Interpreter ohne Verzweigung nach der Version; ungültige Formen sind Fehler nach dem Raster (§6).
- [ ] Am Binary belegt: Abfrage mit `in` allein (beide Formen), mit `and` und `eq`, mit 1000 Werten; Kapitel zu V2 im Handbuch und Kataloge nachgezogen.
- [ ] `make gates` grün; Review, Closure-Notiz, Register, Ausgänge in §6 (Pflichten nach `AGENTS.md` §6 und Modul 5).

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/adapters/driven/odata/urlparserv2` (Filter-Leser, Grenze der Query) | update | `in` lesen, Obergrenze 1000, Query bis 32768 Bytes |
| `src/hexagon/model` (Filter-AST, `PruefeFilter`, `FilterNamen`) und `src/hexagon/services/mock/deuten.go`, Interpreter | update | Knoten `FilterIn`, Prüfung, Auswertung |
| Referenzdienst V2, Handbuch, Kataloge | update | Beleg und Kapitel |

**Zusage · Fänger** (`AGENTS.md` §3.15; Mutation je Zeile vom Implementer selbst rot zu sehen; Ort der Zusage in Klammern):

| Zusage | Fänger |
|---|---|
| Jeder Wert der Liste trifft (ein Fall je Position: erste, mittlere, letzte; geklammert und ohne Klammer) (`SPEC-191` Nr. 2 e) | Test über Schleife der Positionen und beider Formen; Mutation „letzter Wert nicht geprüft“ |
| 1000 Werte gehen, 1001 nicht (`SPEC-173` Nr. 10 d), geklammert und ohne Klammer | Test 1000 / 1001 je Form; Mutation „Grenze 1001“ |
| 1000 Werte von 29 Zeichen gehen, mehr als 32768 Bytes der Query sind `zu_lang` (`SPEC-173` Nr. 10 e) | Test an der Grenze der Query in Bytes, beide Seiten |
| Beide Formen ergeben denselben Baum, `in('a')`, `( 'a' , 'b' )`, `IN` (`SPEC-173` Nr. 10 a, b) | Test `reflect.DeepEqual` über die Schreibweisen |
| `in` und `eq` und `and` verknüpft liefern die Schnittmenge, `or` die Vereinigung (`SPEC-191` Nr. 2 e) | Test Verknüpfung; Mutation „`and` als `or`“ |
| Doppelter Wert in der Liste liefert jede Entität einmal (`SPEC-191` Nr. 2 e) | Test mit `('a','a')` |
| `null` der Property trifft nie, `not (Name in …)` trifft sie (`SPEC-191` Nr. 2 e) | Test mit einer Entity `null`; Mutation „unbekannt statt falsch“ |
| Jeder Typ der Property nimmt Literale seiner Klasse und weist andere ab, `literal_bereich` je Wert der Liste (`SPEC-167` Nr. 3 f) | Test Schleife über die acht Typen und alle sechs Literalarten; Mutation „nur der erste Wert geprüft“ |
| Eine Property im Knoten wird wie jede Property geprüft (unbekannt, nicht unterstützt, nicht beobachtet, `redigiert`) (`SPEC-165` Nr. 5, `SPEC-167` Nr. 3 a) | Test je Ursache; Mutation „`FilterNamen` überspringt `FilterIn`“ |
| Links ein anderer Operand als eine Property ist `filter` (`SPEC-173` Nr. 10 a) | Test je Operand (Literal, `null`, Aufruf, `not Name`, Vergleich, zweites `in`, Pfad) |
| `null`, Property, Aufruf als Wert sind `filter`; Syntaxformen der Liste sind `wert` (`SPEC-173` Nr. 10 b, c) | Test je Form des Rasters |
| Version `4.0` unverändert, `in` bleibt dort `filter` (`SPEC-173` Nr. 10 g) | Test an V4-Dienst: Antwort wie vor dem Slice |
| Kein Treffer ist gültig leer | Test leere Menge, V2-Format |

## 4. Trigger

**Start** (`next` → `in-progress`): `slice-v2-filter-funktionen` liegt in `done/` (erfüllt; derselbe Leser und Filter-Baum, die Kollision prüft der Planner beim Start), der Vertrag liegt auf `main`. **Marke:** setzt der Planner vor dem ersten Code-Commit nach `SPEC-128` Nr. 1 (Metrik wie `AGENTS.md` §3.14). Rückführung `in-progress` → `open`: eine Randform ohne Ort.

## 5. Closure-Trigger

DoD vollständig, Review und Verifikation ohne offenes HIGH oder MEDIUM, `make gates` grün, Closure-Notiz mit Lerneintrag in §7.

## 6. Risiken und offene Punkte

**Vertrag:** `SPEC-173` Nr. 10, `SPEC-165` Nr. 6, `SPEC-167` Nr. 3 f, `SPEC-191` Nr. 2 e (der Architect hat sie vor dem Start geschrieben; der Implementer hält an einer Zelle ohne Ort an, `AGENTS.md` §3.12).

**Raster Operation × Argumentart** (`AGENTS.md` §3.16). Operation: `in` lesen und auswerten. Jede Zelle hat einen Ort:

| Argumentart | Entscheidung | Ort | Fänger |
|---|---|---|---|
| fehlende Liste (`in` am Textende), leere Liste `()`, `,` am Ende oder Anfang, `,,`, fehlendes `)`, Rest hinter `)` | `wert` (`400`) | `SPEC-173` Nr. 10 b | Test je Form |
| geklammert / ohne Klammer, mit Leerraum um `(`, `,`, `)` | gleicher Baum | `SPEC-173` Nr. 10 b | Test |
| ein Wert / 1000 / 1001 Werte | Treffer / Treffer / `zu_viele` | `SPEC-173` Nr. 10 d | Test 1000 / 1001 je Form |
| Query über 32768 Bytes | `zu_lang` | `SPEC-173` Nr. 10 e | Test |
| Wert anderen Typs als die Property | `typ_unvertraeglich` (`400`) | `SPEC-167` Nr. 3 f | Test je Typ |
| Zahl außerhalb des Bereichs von `Edm.Int32` / `Edm.Int64` | `literal_bereich` | `SPEC-167` Nr. 3 f | Test je Wert der Liste |
| `null` oder Property oder Aufruf als Wert | `filter` (`501`) | `SPEC-173` Nr. 10 c | Test |
| `IN`, `In` | lesbar wie `in` | `SPEC-173` Nr. 10 a | Test |
| Links Literal, Aufruf, `not Name`, Vergleich, zweites `in` | `filter` (`501`) | `SPEC-173` Nr. 10 a | Test je Operand |
| unbekannte Property / nicht beobachtet | `400` / `ODR-E6003` | `SPEC-167` Nr. 3 a | Test |
| `+` statt `%20` im Query | wie bei `eq` (Einstellung je Dienst) | `SPEC-173` Nr. 10 g | Test mit beiden Formen |
| `/$count` | zählt die Treffer | `SPEC-196` Nr. 1 | Test |
| Einzel-Entity | `501` mit `ODR-E6001` wie jedes `$filter` | `SPEC-196` Nr. 1 | Test |
| Property mit dem Wert `null` | trifft nie | `SPEC-191` Nr. 2 e | Test |
| Record, Replay | Query unverändert aufgezeichnet | `SPEC-173` Nr. 10 g | vorhandener Test, ein Fall mit `in` |
| Modus `hybrid` | nicht zulässig für V2 | `SPEC-175` Nr. 5 | — (gilt nicht, Grund dort) |

- Kollision mit `slice-v2-filter-funktionen` auf `urlparserv2` — **Ausgang:** entfallen; der Slice liegt in `done/` und auf `main`, der Planner prüft den Stand beim Start.
- Die Länge der Query für V2 (32768) ändert Fälle im Leser, die 8192 nennen — **Ausgang:** entschieden (Architect, `SPEC-173` Nr. 10 e); der Implementer zieht die Tests des Lesers von V2 nach.
- Laufzeit der Auswertung (1000 Werte mal Entities): keine Zusage; **akzeptiertes Negativ** — Grund: eine Menge von 1000 Vergleichen je Entity ist linear und der Mock liest ohnehin alle Entities des Sets (`SPEC-196` Nr. 5); Folge: ein Set von 300000 Entities mit 1000 Werten rechnet rund 3 · 10^8 Vergleiche (Sekunden); ein Fänger der Zeit fehlt (Maß: einmalig an dem einen Fall gemessen, falls der Implementer es misst, im Plan).
- Folge im Betrieb im Handbuch (`BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch`) — **Ausgang:** offen.

## 7. Closure-Notiz

*Wird bei der Closure gefüllt.*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** Berührt ist allein der Default `*` aus `harness/conventions.md`. **Vorgelagert — offene Beobachtungen sichten:** der Planner sichtet das Register beim Start. Alle berührten Sub-Areas GF.
