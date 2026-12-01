# Slice slice-v2-adresse-schluessel: Adresse in `__metadata.uri` mit Schlüsseln vom Typ `Edm.Guid` und `Edm.DateTime` in der Literalform der V2-URL (Fix eines Produktfehlers)

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-odata-v2](../welle-odata-v2.md).

**Bezug:** `LH-FA-17`, [ADR-0001](../../adr/0001-implementierungssprache-go.md), [ADR-0011](../../adr/0011-versionierter-adapter-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-172` Nr. 5 (Literalform von `Entity.Schluessel`, unverändert), Nr. 6 a und h (Adresse), Nr. 7 und *Ungeprüft* · `SPEC-173` Nr. 3 (Literale der URL, unverändert) · `SPEC-168` (Fehler der Schreib-Schnittstelle) · `LH-FA-17.a` (keine Vermischung von V2 und V4).
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie
(Baseline-Regelwerk `grundlagen-referenz-richtung.md`
§Referenz-Richtung (SDP), `grundlagen-source-precedence.md` §ID-Schema als Klammer).

**Verantwortlich:** pt9912 (Zweig slice-v2-adresse-schluessel).

**Autor:** pt9912 (Planner; Schnitt nach der Entscheidung des Architect in [slice-v2-rundlauf](../done/slice-v2-rundlauf.md) §6). **Datum:** 2026-12-01.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Ein V2-Client, der `__metadata.uri` einer Entity mit Schlüssel vom Typ `Edm.Guid` oder `Edm.DateTime` folgt, erhält diese Entity (`LH-FA-17` Happy Path).

**Befund** (gemessen vom Implementer von [slice-v2-rundlauf](../done/slice-v2-rundlauf.md), vom Architect als Produktfehler entschieden, dort §6): der Mock schreibt die Adresse ohne Präfix (`KGuid(0a1b…)`, `KDateTime(2020-01-02T03%3A04%3A05Z)`), und ein `GET` darauf ist `400` mit `ODR-E6005`, weil die URL von V2 `guid'…'` und `datetime'…'` verlangt (`SPEC-173` Nr. 3). Für `Edm.String` und `Edm.Int64` ist die Adresse lesbar. Der Vertrag (`SPEC-172` Nr. 6 a und h, dort mit *Stand* nicht geliefert) ist mit `slice-v2-rundlauf` berichtigt.

**Übernimmt** (Geber [slice-v2-rundlauf](../done/slice-v2-rundlauf.md), `AGENTS.md` §3.13; sein §1 *Ausdrücklich NICHT* und sein §6 nennen die Umsetzung als Fix-Slice dieser Welle):

1. **Schreiber** (`src/adapters/driven/odata/jsoncodecv2/`): `__metadata.uri` und `Adresse` schreiben den Schlüssel in der Literalform der V2-URL nach `SPEC-172` Nr. 6 h, mit der Zerlegung eines zusammengesetzten Schlüssels (auch mit `,` in Zeichenketten) und `ErrUngueltig` dort; Tests je Typ und für zusammengesetzte Schlüssel.
2. **Fall im Rundlauf umkehren** (`tests/integration/v2_rundlauf_test.go`): der Fänger für den Handbuch-Satz, den `slice-v2-rundlauf` anlegt (Adresse ohne Präfix, `GET` darauf `400` mit `ODR-E6005`; sein §6, *Fänger für den Handbuch-Satz*), erwartet die Form mit Präfix; je Schlüsseltyp folgt ein Fall der Adresse (`200`, dieselbe Entity).
3. **Handbuch** (`docs/user/benutzerhandbuch.md`): der Absatz zu `__metadata.uri` im Kapitel zu V2 nennt das neue Verhalten.
4. ***Stand* in `SPEC-172` Nr. 6 h** entfällt.
5. **Akzeptiertes Negativ:** `Edm.Int64` und `Edm.Decimal` bleiben in der Adresse ohne Suffix `L` oder `M`. Grund: `SPEC-173` Nr. 3 liest sie so; Folge: ein Client, der das Suffix verlangt, ist nicht belegt.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- `Entity.Schluessel`, Speicher, Zuordnung, Mock-Kern und URL-Leser (`urlparserv2`) — bleiben unverändert (`SPEC-172` Nr. 6 h; Umfang nach `slice-v2-rundlauf` §6: kein anderes Paket).
- Formen ohne Präfix in der URL annehmen — vom Architect verworfen (`SPEC-172` Nr. 6 h, *Entscheidung*: keine Literalformen von V2).
- Der Pfad der Version `4.0` (`jsoncodec`) — anderes Paket, das Paket von V2 teilt keinen Code mit ihm (`LH-FA-17.a`).
- `Edm.DateTimeOffset` der Version 2 mit `datetimeoffset'…'` — der Typ ist heute außerhalb des Umfangs; er kommt mit [slice-v2-datetimeoffset](../open/slice-v2-datetimeoffset.md), der die Adresse seines Schlüssels annimmt (dessen §1).
- Die Fehlerform von OData V2 — [slice-v2-fehlerobjekt](../in-progress/slice-v2-fehlerobjekt.md) (Antwort des Users vom 2026-12-01 zu Nr. 43 der offenen Entscheidungen), kein Teil dieses Fehlers.

**Keine Mindestzahl.** Ein Slice mit *einem* echten Ausschluss ist besser als
einer mit vier erfundenen; die vier Klassen sind ein Suchraster, keine
Ausfüll-Liste. Suchreihenfolge: Was übernimmt ein **Folge-Slice** (mit
Kennung — und die Kennung muss den Punkt auch annehmen)? Was bleibt als
**Bestand** bewusst stehen (mit Begründung)? Was wäre ein **anderer Vorgang**?
Welche **Schicht** rührt der Slice nicht an?

Was hier steht, ist die Grenze, an der ein wachsender Slice sich messen lässt:
Wer später etwas mitnimmt, das hier ausgeschlossen war, hat den Plan
**geändert**, nicht nur ergänzt.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst — die
Gate-Läufe und die fünf Closure-Pflichten darunter zählen nicht mit.

- [x] Schreiber (`LH-FA-17`): `__metadata.uri` (Entity und Element einer Collection) und `Adresse` tragen dieselbe Zeichenfolge in der Literalform der V2-URL nach `SPEC-172` Nr. 6 h, je Schlüsseltyp, für zusammengesetzte Schlüssel und mit jedem `ErrUngueltig` des Vertrags; je Zusage eine rote Mutation (`AGENTS.md` §3.10, §3.15, §3.17).
- [x] Am Binary (`LH-FA-17` Happy Path; im Testprozess über `bootstrap.Build`, V-3 der Verifikation, §3): in `tests/integration/v2_rundlauf_test.go` folgt je Schlüsseltyp ein Fall der Adresse aus `__metadata.uri` und erhält `200` mit derselben Entity (Schleife über die sieben Typen mit Zählprüfung); der Fall, der heute `400` mit `ODR-E6005` erwartet, ist umgekehrt.
- [x] Doku: der Handbuch-Absatz zu `__metadata.uri` nennt das gelieferte Verhalten (kein Rat mehr, die URL selbst zu bilden; ohne Kennung der Planung), *Stand* in `SPEC-172` Nr. 6 h entfällt; `make handbuch-check` und `make katalog-check` grün.
- [x] `make gates` grün (Stempel am Stand `d5ac984d`; Grenze in §7, *Gates*).
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register (`../observations/`) fortgeschrieben — neues Verzeichnis `BEO-<KUERZEL>/<slug>/` oder eine weitere Datei in dessen `evidence/`; **kein Zaehler wird gesetzt**, er folgt aus den Dateien. Keine Beobachtung angefallen ist ebenfalls eine Antwort und wird in §7 notiert.
- [x] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [x] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen — im Repo **ohne** Wellen-Betrieb hier geprüft, im Repo **mit** Wellen von der nächsten Welle-Closure (auch für Slices ohne Wellen-Zugehörigkeit).

## 3. Plan (vor Code)

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8,
nicht die Antwort: Pfad-Berührung ist nicht hinreichend, und eine
Aussagen-Berührung steht hier gar nicht.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/adapters/driven/odata/jsoncodecv2/schreiber_adresse.go`, `schreiber.go`, `schreiber_bau.go` | update | `Adresse` und `__metadata.uri` bekommen den Typ, dessen `Keys` maßgeblich sind (`LH-FA-17`) |
| `src/adapters/driven/odata/jsoncodecv2/schreiber_schluessel.go` | neu | Zerlegung und Literalform der V2-URL (`LH-FA-17`) |
| `src/adapters/driven/odata/jsoncodecv2/schreiber_schluessel_test.go` | neu | Zeilen Z1 bis Z10 (`LH-FA-17`); die Tests des Bestands bleiben unverändert |
| `tests/integration/v2_adresse_test.go` | neu | Zeile Z11: Schreiber und URL-Leser als Paar; die Datei steht nicht in der Menge von `TestV2OrakelOhneCode` und darf beide Pakete importieren (`LH-FA-17`) |
| `tests/integration/v2_rundlauf_test.go` | update | Adresse folgen je Schlüsseltyp, Umkehr des Falls mit `400` (`LH-FA-17` Happy Path) |
| `docs/user/benutzerhandbuch.md` | update | Absatz zu `__metadata.uri`; zählt nicht in die Größenmarke (`SPEC-128` Nr. 3 m) |
| `spec/spezifikation.md` | update | *Stand* in `SPEC-172` Nr. 6 h entfällt, *Ungeprüft* zieht nach Z11 und Z12, eine Zeile in der Historie; keine Änderung an einer Zusage (die Form je Teil steht seit dem Architect-Teil in Nr. 6 h); vor dem Review stellt der Architect dort die Grenzen je Teil klar, mit eigener Zeile in der Historie, ohne Änderung am Code |

**Leser des geänderten Verhaltens** (gesucht am 2026-12-01 auf dem Zweig von `slice-v2-rundlauf`, Stand `da441d2f`, nach `__metadata`, `Adresse`, `KGuid`, `KDateTime` unter `src/`, `tests/` und `harness/vertraege/`; der Planner sucht beim Start neu):

- in `jsoncodecv2`: `schreiber_adresse_test.go` (Kodierung, Gleichheit von `Adresse` und `__metadata.uri`), `schreiber_helfer_test.go` (Modell mit je einem Schlüssel der sieben Typen) und `schreiber_rundlauf_test.go` (Rundlauf über dieses Modell; der Leser liest `uri` nicht, `SPEC-172` Nr. 3);
- unter `tests/integration/`: `v2_rundlauf_test.go` und `v2_referenzdienst_test.go` (Sets `KGuid` und `KDateTime`);
- unter `harness/vertraege/` und `tests/e2e/`: kein Treffer. Die `Location` des Mock entsteht aus `Adresse` allein bei Mutationen, die ein V2-Dienst nicht ausführt (`SPEC-175` Nr. 3, `NurLesend`).

**Neu gesucht beim Start** (Planner, 2026-12-01, `main` `65bbd193`, nach `__metadata`, `Adresse`, `KGuid`, `KDateTime` und den Importen von `jsoncodecv2`; gelesen, nicht ausgeführt): in `jsoncodecv2` treffen außer den oben genannten Dateien auch `schreiber_entity_test.go`, `schreiber_format_test.go`, `schreiber_klasse_test.go` und `schreiber_vertrag_test.go`; ob einer ihrer Fälle einen Schlüssel mit Guid- oder Zeitpunkt-Teil führt, zeigt `make test` beim Implementer. Außerhalb: `src/bootstrap/version.go` verdrahtet den Satz, `src/bootstrap/v2_ursache_test.go` und `outboundtest/odata_codec_v2_*.go` führen `__metadata` allein als Eingabe von Lesern.

**Zusage · Fänger** (`AGENTS.md` §3.15; Architect, 2026-12-01). *Einheit* heißt `schreiber_schluessel_test.go`; jede Erwartung ist aus den Teilen gebaut, nie mit Code des Schreibers.

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| Z1 | Ein Teil vom Typ `Edm.Guid` steht als `guid'<Text>'` | Einheit, ein Schlüssel; `__metadata.uri` und `Adresse` | Präfix und Anführungszeichen entfallen | andere |
| Z2 | Ein Teil vom Typ `Edm.DateTimeOffset` steht als `datetime'<Text ohne Z>'`, mit Bruchteil von 0 bis 3 Ziffern, für die Jahre `0001` und `9999` | Einheit, Schleife über die Formen | das `Z` bleibt; der Bruchteil wird abgeschnitten | andere |
| Z3 | Ein Teil der fünf übrigen Typen steht unverändert, ohne Suffix `L` oder `M` (§1 Punkt 5) | Einheit, Schleife über die fünf Typen, bei den Zahlen mit negativem Wert | `L` anhängen; jeden Teil mit Präfix schreiben | andere |
| Z4 | Zusammengesetzt: je `<Name>=<Literal>` in unveränderter Folge | Einheit, Schleife über die 49 geordneten Paare der sieben Typen und ein Tripel | nur der erste Teil wird übersetzt; die Teile werden nach Namen sortiert | andere |
| Z5 | Zeichenketten-Teile mit `,`, `=` und `'` zerlegen richtig | Einheit, Generator: jede Zeichenkette über `a`, `'`, `,`, `=` bis Länge 4 als Wert, vor und hinter einem Guid-Teil | Zerlegung am ersten `,`; Verdopplung nicht beachtet | andere |
| Z6 | Ein Typ ohne Teil vom Typ Guid oder Zeitpunkt wird nicht zerlegt: `Schluessel` steht unverändert, auch wenn er nicht die Form von Nr. 5 hat | Einheit; dazu die Tests des Bestands (`TestAdresseGleich`) | jeder Schlüssel wird zerlegt und geprüft | andere |
| Z7 | Einzelschlüssel Guid oder Zeitpunkt ohne die Form von Nr. 5 ist `ErrUngueltig` bei `Adresse`, `SchreibeEntity` und `SchreibeCollection` (dort auch am zweiten Element), nichts in `dst`, auch bei beendetem Kontext | Einheit, Schleife: Guid in Großbuchstaben, 35 und 37 Zeichen, mit Präfix, in Anführungszeichen; Zeitpunkt ohne `Z`, mit 4 Ziffern Bruchteil, mit `0` am Ende, mit Versatz, mit Präfix, 30. Februar | ungültige Form wird unverändert eingesetzt; nur `Adresse` prüft | andere |
| Z8 | Zusammengesetzt ohne die Form ist `ErrUngueltig`: Name fehlt, fremd oder vertauscht, Teil fehlt oder überzählig, Rest hinter dem letzten Teil, Zeichenkette ohne Ende, ein anderer Teil nicht kanonisch (`01`, `TRUE`, `1.50`, `Edm.Decimal` über 1024 Zeichen) | Einheit, Schleife über die Menge, `Edm.Decimal` mit 1024 und 1025 Zeichen; dazu jede Zeichenfolge über `a`, `'`, `,`, `=` bis Länge 4 roh an der Stelle des Zeichenketten-Literals, angenommen genau bei `'`, Inhalt mit verdoppeltem `'`, `'` (Orakel: eigener Ausdruck im Test); je Typ der sieben kanonische und nicht kanonische Literale an jeder von drei Stellen neben zwei Teilen vom Typ Guid oder Zeitpunkt; für `Edm.Int32`, `Edm.Int64` und `Edm.Decimal` dazu jede Zeichenfolge über `0`, `1`, `5`, `-`, `.`, `+`, `L` bis Länge 4 (Orakel: eigener Ausdruck im Test); Name, Trenner und Zahl der Teile an jeder Stelle eines Schlüssels aus 2, 3 und 4 Teilen; jede Folge von 2 und von 3 der sieben Typen mit einem Teil vom Typ Guid oder Zeitpunkt, ein nicht kanonisches Literal an jeder Stelle | Rest wird ignoriert; fremder Teil bleibt ungeprüft; ein Teil eines Typs, einer Stelle oder neben einem Nachbarn bleibt ungeprüft | andere |
| Z9 | Schlüsselname ohne Property und Schlüssel-Property mit Typ außerhalb der sieben (`Edm.Date`, `Edm.Double`) neben einem Guid-Teil: `ErrUngueltig` | Einheit, von Hand gebautes Modell | solcher Teil wird unverändert übernommen | andere |
| Z10 | Maßgeblich sind bei `__metadata.uri` die `Keys` des Typs der Entity, bei `Adresse` die des Typs des Sets | Einheit, von Hand gebautes Modell: abgeleiteter Typ mit anderen `Keys` als der Typ des Sets | `__metadata.uri` nimmt die `Keys` des Sets | andere |
| Z11 | Der URL-Leser liest die Adresse zu genau diesem Schlüssel: Teile, Arten und Texte, wieder zu `<Name>=<Text>` verbunden (ein Teil: der Text), sind `Entity.Schluessel` | `tests/integration/v2_adresse_test.go`: `Adresse`, Rest hinter der Wurzel an `urlparserv2.New().ParseURL`; Einzelschlüssel je Typ, die 49 Paare und die Werte von Z5 | Präfix `datetimeoffset` statt `datetime`; verdoppeltes `'` wird einfach geschrieben | andere |
| Z12 | Am zusammengesetzten Programm im Testprozess (`bootstrap.Build`, nicht das gebaute Binary): `GET` auf `__metadata.uri` ist `200` mit demselben Body, je Typ der sieben (Zählprüfung 7) | `tests/integration/v2_rundlauf_test.go`, `TestV2AdresseOhnePraefix` umgekehrt und umbenannt | Präfix entfällt (Guid und Zeitpunkt je allein rot) | andere |
| N1 | Akzeptiertes Negativ: ein zusammengesetzter Schlüssel wird nicht durch den ganzen Mock geführt. Grund: der Referenzdienst führt keinen, eine Ergänzung verschöbe die Mengen der 13 Austausche. Folge: ungeführt ist allein die Bildung des Schlüssels im Mock aus den Teilen der URL, die für beide Versionen dieselbe ist; Maß: 0 von 49 Paaren am Binary, 49 von 49 als Paar | Z11 | keine | andere |
| N2 | Akzeptiertes Negativ: der URL-Leser nimmt einen Pfad bis 2048 Bytes (roh, relativ zum Service-Root), höchstens 16 Teile und 512 Bytes je Literal (`SPEC-160` Nr. 6); eine Adresse darüber schreibt der Schreiber, ein `GET` darauf ist `400`. Grund: die Grenzen sind die der URL, auch in Version 4. Die übrigen Grenzen dort überschreitet eine Adresse nicht (ein Segment, keine Query, Namen höchstens 128 Zeichen aus dem Metadatenleser). Maß: 3 von 3 erreichbaren Grenzen ungeführt | keiner | keine | andere |
| N3 | Akzeptiertes Negativ: `ErrUngueltig` aus Z7 bis Z9 ist am Binary nicht geführt. Grund: nicht erreichbar, den Schlüssel bildet der Leser kanonisch (`SPEC-172` Nr. 5), ein V2-Dienst ändert keinen Zustand (`SPEC-175` Nr. 3), und die Version eines Service wechselt nicht (`SPEC-175` Nr. 2). Folge, falls doch: `ODR-E9001` (`SPEC-168` Nr. 1) für die ganze Antwort | Z7 bis Z9 | keine | andere |

**Mutationen und Mengen** (Implementer, 2026-12-01; `sh tools/harness/mutationslauf.sh`, Image `odata-recorder:test`, 4g, Klasse `andere`, je Mutation ein Prozess, keine Raten, denn kein Fänger ist nebenläufig; Last des Hosts 4,0 bis 5,2 bei 4 CPUs des Containers). Ergebnis: 35 von 35 rot, kein Übersetzungsfehler, kein Abbruch.

| Zusage | Mutation (rot gesehen) | Roter Test | Menge des Fängers |
|---|---|---|---|
| Z1 | Präfix `guid'…'` entfällt; Typ Guid löst die Zerlegung nicht aus | `TestSchluesselGUID` | ein Schlüssel an `Adresse`, Entity und Collection, ein Golden |
| Z2 | `Z` bleibt; Bruchteil abgeschnitten; Typ Zeitpunkt löst die Zerlegung nicht aus | `TestSchluesselZeitpunkt` | 7 Formen, ein Golden |
| Z3 | `L` an Int64; `M` an Decimal; jeder Teil mit Präfix | `TestSchluesselUnveraendert` | 5 Typen mal 3 Stellen (allein, vor und hinter Guid) |
| Z4 | nur der erste Teil wird übersetzt; Teile sortiert | `TestSchluesselPaare` | 49 Paare, ein Tripel |
| Z5 | Zerlegung am ersten `,`; Verdopplung nicht beachtet | `TestSchluesselZeichenketten` | 341 Werte mal 2 Stellen (682) |
| Z6 | jeder Schlüssel wird zerlegt | `TestSchluesselOhneZerlegung` | 8 Typen mal 3 Formen der Keys mal 11 Schlüssel (264), dazu ein Typ ohne Keys |
| Z7 | ungültige Form unverändert eingesetzt; Guid ungeprüft; Zeitpunkt ungeprüft; nur `Adresse` prüft; zweites Element geschluckt; Kontext vor Argument | `TestSchluesselEinzelUngueltig` | 13 Schlüssel an `Adresse`, Entity, Collection mit einem und zwei Elementen, Kontext aktiv und beendet |
| Z8 | Rest ignoriert; Name ungeprüft; Int32, `TRUE`, Decimal ungeprüft | `TestSchluesselZusammengesetztUngueltig` | 24 Verstöße, Decimal mit 1024 und 1025 Zeichen |
| Z8 | leeres Literal angenommen; Zeichenkette ohne Ende; ohne Anfang | `TestSchluesselZeichenkettenForm` | 341 Zeichenfolgen (14 angenommen, 327 abgewiesen) mal 2 Stellen |
| Z8 je Typ (Review F-1) | `Edm.Int64` angenommen, `Edm.Int64` nur nicht leer; Int64 als Int32 und umgekehrt; `Edm.String`, `Edm.Boolean`, `Edm.Decimal`, `Edm.Guid`, Zeitpunkt abgeschwächt; mittlere und letzte Stelle ungeprüft | `TestSchluesselTeilForm` | 7 Typen, 30 kanonische und 87 nicht kanonische Literale, je mal 2 Nachbartypen mal 3 Stellen (180 und 522) |
| Z8 Zahlen (Review F-1) | `Edm.Int64` nur nicht leer; `-0` angenommen; Decimal mit `0` am Ende angenommen | `TestSchluesselTeilZahlen` | 2801 Zeichenfolgen mal 3 Typen mal 3 Stellen |
| Z8 Stelle (Verifikation V-1) | fremder Name ab dem zweiten, dritten und vierten Teil angenommen; Trenner vor dem zweiten, dritten, vierten Teil wahlfrei | `TestSchluesselStrukturJeStelle` | je Stelle 17 Verstöße von Name, Rest und Teil, dazu Trenner und Vertauschung: Schlüssel aus 2, 3, 4 Teilen, je eine gemischte Typfolge und je Stelle eine Zeichenkette zwischen Guid-Teilen (3 mal 40, 4 mal 64, 5 mal 89, 821) |
| Z8 Nachbarn (Verifikation V-2) | Guid in Schlüssel aus 2 Teilen ungeprüft; Int32 hinter String; Boolean hinter Int64; Zeitpunkt vor Decimal | `TestSchluesselTeilNachbarn` | 24 Folgen aus 2 und 218 aus 3 der sieben Typen mit Guid oder Zeitpunkt, 538 und 7689 nicht kanonische Literale an jeder Stelle |
| Z9 | Typ außerhalb der sieben übernommen; Name ohne Property übernommen | `TestSchluesselOhneForm` | 10 Typen außerhalb mal 2 Stellen, Name ohne Property an 2 Stellen |
| Z10 | `__metadata.uri` nimmt die `Keys` des Sets; `Adresse` ohne die `Keys` des Sets | `TestSchluesselKeysJeTyp` | 2 Richtungen, Basis- und abgeleitete Entity in derselben Collection |
| Z11 | Präfix `datetimeoffset`; verdoppeltes `'` einfach geschrieben | `TestV2AdresseLiestDerURLLeser` | 7 einzeln, 49 Paare, 341 Werte allein, vor und hinter Guid |
| Z12 | Präfix `guid` entfällt; Präfix `datetime` entfällt, je allein | `TestV2AdresseFolgt` (bisher `TestV2AdresseOhnePraefix`) | 7 Typen, 7 gefolgte Adressen |

Der bisherige Fall `TestV2AdresseOhnePraefix` war gegen den neuen Schreiber rot (200 statt 400), bevor er umgekehrt wurde; die Tests des Bestands in `jsoncodecv2` sind unverändert grün (`make test`).

**Fix-Runde zu Review F-1** (Implementer, 2026-12-01): 16 Mutationen, 15 rot, 1 grün. Die grüne ist gleichwertig: `Edm.String` nur auf „nicht leer“ statt auf die Form geprüft ändert nichts, denn `teilEnde` übergibt bei `Edm.String` ein vollständiges Literal oder den leeren Text; die beobachtbaren Fälle (`Edm.String` immer angenommen, Zeichenkette ohne Ende) sind rot. Der Produktcode ist unverändert. F-2 (INFO) bleibt ohne Änderung (§6, *Maß von N2*).

**Fix-Runde zur Verifikation** (Implementer, 2026-12-01; Sperre des Hosts, Image `odata-recorder:test`, 4g, Last des Hosts 4,0 bis 5,2): 10 Mutationen, 10 rot, im ersten Lauf 7 von 8. Die grüne („Trenner vor dem dritten Teil wahlfrei“) war ein Fehler der Testdaten, nicht gleichwertig: ein fehlender Trenner ist allein hinter einer Zeichenkette zu sehen, denn jeder andere Teil wird am `,` geschnitten und verschluckt den Rest; die Schlüssel führen die Zeichenkette jetzt an jeder Stelle. V-1: ein Fänger je Stelle als Schleife statt eines Falls am ersten Teil. V-2: kein Negativ, sondern ein Fänger über jede Folge aus 2 und aus 3 Typen; bei 4 und mehr Teilen führt die Zahl der Teile allein `TestSchluesselStrukturJeStelle` (Prüfgrenze: die URL nimmt bis zu 16 Teile, `SPEC-160` Nr. 6; Folge: ein Typ neben einem Nachbarn, der erst ab dem vierten Teil auftritt, ist ungeführt, die Prüfung selbst ist je Teil gleich). V-3: „am Binary“ in Z12 heißt das im Testprozess zusammengesetzte Programm (`bootstrap.Build`); die Probe am gebauten Binary (`go build ./src/bootstrap/main` im Container ohne Netz, Modus `mock` als eigener Prozess auf der Ablage von Aufnahme und Import) ergab je Schlüsseltyp `200` mit byte-gleichem Body auf `__metadata.uri`, 7 von 7. Die Probe ist ein Wegwerf-Lauf und kein Test des Repos. Der Produktcode ist unverändert.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`open` → `next` → `in-progress`): [slice-v2-rundlauf](../done/slice-v2-rundlauf.md) liegt in `done/` und ist nach `main` gemergt (damit liegen `SPEC-172` Nr. 6 h in der berichtigten Fassung, der Rundlauf und das Kapitel zu V2 auf `main`). **Eingetreten** (2026-12-01, Merge `7a5dc585`); der Architect-Teil liegt mit `65bbd193` auf `main`. Worktree `/Development/odata-recorder-wt-v2adr`, Zweig `slice-v2-adresse-schluessel`.

**Vor dem ersten Code-Commit:** die Tabelle *Zusage · Fänger* in §3 und das Raster *Operation × Argumentart* in §6 liegen (Architect, 2026-12-01); der Planner setzt `basis`, `schaetzung` und `marke` im Block (`SPEC-128` Nr. 1, 3 k).

**Größenmarke** (Teil des Architect): die Pfade nennen Dateien einzeln; eine weitere Datei meldet der Implementer vor dem Anlegen (§6). Kein Port-Fake.

```groessenmarke
pfad: src/adapters/driven/odata/jsoncodecv2/schreiber_adresse.go
pfad: src/adapters/driven/odata/jsoncodecv2/schreiber_schluessel.go
pfad: src/adapters/driven/odata/jsoncodecv2/schreiber.go
pfad: src/adapters/driven/odata/jsoncodecv2/schreiber_bau.go
pfad: src/adapters/driven/odata/jsoncodecv2/schreiber_schluessel_test.go
pfad: tests/integration/v2_adresse_test.go
pfad: tests/integration/v2_rundlauf_test.go
produktcode: 120
fakes: 0
basis: 65bbd193
schaetzung: 1320
marke: 1800
```

Marke beim Start gesetzt (Planner, 2026-12-01, `AGENTS.md` §3.14, `SPEC-128` Nr. 1): 15 Zeilen `andere`, keine `nebenläufig`, `produktcode` 120, `fakes` 0 ergeben *S* = 1320 und *M* = 1800; keine Schnittfrage. Metrik: Summe aus Einfügungen und Löschungen von `git diff --numstat 65bbd193..<letzter Commit des Slice>` über die Pfade des Blocks, Tests eingeschlossen. `basis` ist der Stand von `main`, der den Vertrag abschließt. Kein Teil ist für einen Schnitt beim Handoff benannt.

Gemessen beim Handoff (Implementer, 2026-12-01): 668 Zeilen nach dieser Metrik, nach der Fix-Runde zum Review 803, nach der zur Verifikation 949, unter der Marke.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): nur vor dem Code und nur über der Schnittgrenze (`SPEC-128` Nr. 1).
- `in-progress` → `open` (blockiert): eine Randform ohne Ort, die der Architect nicht im laufenden Slice entscheiden kann, oder der Fehler verlangt eine Änderung an `urlparserv2`, am Mock oder an `Entity.Schluessel`, die §1 ausschließt.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Die DoD ist vollständig, Review und Verifikation ohne offenes HIGH oder MEDIUM, `make gates` ist grün, und die Closure-Notiz mit Lerneintrag liegt in §7.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- **Zusammengesetzte Schlüssel am Binary:** der Referenzdienst V2 führt keinen; die Tests des Schreibers prüfen die Zeichenfolge, nicht, dass der URL-Leser sie liest. Die Testdateien des Rundlaufs dürfen die Pakete von V2 nicht importieren (Zeile B19 in `slice-v2-rundlauf`); ein Fänger über beide Seiten braucht einen Ort außerhalb davon, eine Ergänzung der Fixture oder ein benanntes Negativ. Entschieden (Architect, 2026-12-01): Schreiber und URL-Leser laufen als Paar in einer eigenen Datei außerhalb der Menge von B19 (Z11), die Fixture bleibt, am Binary gilt N1 — **Ausgang:** entfallen (Z11 liegt mit `TestV2AdresseLiestDerURLLeser`, 49 von 49 Paaren; am Binary bleibt N1 als akzeptiertes Negativ).
- **Zeichenketten mit `,`, `=` und `'` in zusammengesetzten Schlüsseln:** die Zerlegung ist eine unbeschränkte Klasse; der Fänger läuft über das Alphabet der Grammatik bis zur Prüfgrenze (`AGENTS.md` §3.17) — **Ausgang:** entfallen (Generator über `a`, `'`, `,`, `=` bis Länge 4 in Z5, Z8 und Z11; Fänger in §3).
- **`ErrUngueltig` im Betrieb:** ein Schlüssel mit Guid- oder Zeitpunkt-Teil, der nicht die Form von `SPEC-172` Nr. 5 hat, lässt die ganze Ausgabe scheitern; ob ein Bestand ihn tragen kann und was der Client dann sieht, ist am Binary nicht gemessen. Entschieden (Architect, 2026-12-01, an Vertrag und Code gelesen): kein Bestand ist erreichbar, der ihn auslöst (§3, N3) — **Ausgang:** entfallen (Review, *Negativbefunde*: N3 gegen den Code des Lesers geprüft, ohne Befund; am Binary bleibt N3 als akzeptiertes Negativ).
- **Schreiber und Leser nicht als Paar geprüft** (`BEO-REPO/schreiber-und-leser-nicht-als-paar-geprueft`): so ist dieser Fehler stehen geblieben (`SPEC-172` *Ungeprüft*: Gleichheit von Adresse und Pfad des URL-Lesers); die Aussage unter *Ungeprüft* zieht der Slice nach dem, was seine Fänger prüfen (`AGENTS.md` §3.9, §3.11) — **Ausgang:** entfallen (Z11 prüft das Paar; *Ungeprüft* nennt die Tests von Z11 und Z12, Verifikation *Plan gegen Code*).
- **Handbuch und Vertrag nach der Berichtigung** (`BEO-REPO/berichtigung-erreicht-nicht-jede-stelle`): jede Stelle, die das alte Verhalten oder den *Stand* trägt (Handbuch, Spezifikation, Kommentare an Code und Test), zieht im selben Commit nach; der Plan von `slice-v2-rundlauf` in `done/` bleibt als Zeitdokument stehen — **Ausgang:** entfallen (bei der Closure gesucht nach „ohne Präfix“ in Handbuch, Spezifikation, `jsoncodecv2` und `tests/integration`: kein Treffer trägt das alte Verhalten; *Stand* in Nr. 6 h ist entfallen).
- **Gleichzeitig laufende Slices an `jsoncodecv2` oder `v2_rundlauf_test.go`:** [slice-v2-datetimeoffset](../open/slice-v2-datetimeoffset.md) und die übrigen Slices der Folgewellen ändern `jsoncodecv2`; ihre Wellen warten auf `welle-odata-v2` in `done/` (Ausnahmen je Slice in deren §2). In derselben Welle ändern [slice-v2-funktionsimport](../in-progress/slice-v2-funktionsimport.md) und [slice-v2-fehlerobjekt](../in-progress/slice-v2-fehlerobjekt.md) den Rundlauf und das Kapitel zu V2; das Fehlerobjekt folgt diesem Slice, der Funktionsimport läuft neben ihm (je deren §4). **Beim Start geprüft** (2026-12-01, `git diff main...slice-redaction-http10`, Stand `17853f6e`, im Review): [slice-redaction-http10](../done/slice-redaction-http10.md) hat keine Quell- oder Testdatei mit dem Block aus §4 gemeinsam; Handbuch und Spezifikation ändern beide, an verschiedenen Stellen. Er legt `tests/integration/protokollversion_test.go` im selben Paket wie `v2_adresse_test.go` an (Namen mit Präfix `proto`); die Hilfen dieses Slice tragen ein anderes Präfix. Wer zuerst gemergt ist, gilt; der andere nimmt `main` vor dem Handoff auf (Übergangsregeln Nr. 5). Er ist zuerst gemergt; `main` (`31a35c08`) ist in diesen Zweig aufgenommen (Implementer, Fix-Runde); bei der Closure ist `main` `252ff7a2` ohne Konflikt aufgenommen (Planner) — **Ausgang:** weiter offen; Adresse: Planner (Integrationsschritt). Der Merge nach `main` steht aus, und [slice-v2-funktionsimport](../in-progress/slice-v2-funktionsimport.md) läuft weiter neben diesem Slice an denselben Dateien (Rundlauf, Kapitel zu V2, Spezifikation); wer nach diesem Slice merget, nimmt `main` vor seinem Handoff auf.
- **Länge eines Teils vom Typ `Edm.Decimal`** (vom Implementer an den Architect, 2026-12-01): der Schreiber prüft jeden Teil als kanonische Schreibweise wie `Wert.Text` (`SPEC-172` Nr. 6 k), also mit der Grenze von 1024 Zeichen; Nr. 6 h nennt aus Nr. 6 k ausdrücklich allein den Bruchteil, und die Zelle *Grenzen* des Rasters sagt „keine Länge“ (`SPEC-168` Nr. 3 b, dort über den ganzen Schlüssel). Wirkung allein in einem Schlüssel mit Guid- oder Zeitpunkt-Teil; einen längeren Teil liest kein Leser (`SPEC-126` Nr. 5). Fänger beider Seiten: `TestSchluesselZusammengesetztUngueltig`. Entschieden (Architect, 2026-12-01): die Lesart gilt, der Code bleibt. Ein Teil in der Form von `SPEC-172` Nr. 5 entsteht nach `SPEC-126` Nr. 11 und 10 und hat bei `Edm.Decimal` höchstens 1024 Zeichen; „keine Länge“ aus `SPEC-168` Nr. 3 b betrifft den ganzen Schlüssel. Nr. 6 h nennt die Grenze jetzt je Teil, die Zelle *Grenzen* des Rasters folgt — **Ausgang:** entfallen (kein Widerspruch zwischen Vertrag und Code).
- **Maß von N2** (vom Implementer, 2026-12-01): N2 nennt 2 Grenzen der URL (16 Teile, 512 Bytes je Literal); `SPEC-160` Nr. 6 führt daneben die Länge des Pfads (2048 Bytes), die eine lange Adresse ebenfalls überschreiten kann, auch sie ist am Paar ungeführt. Handbuch und `SPEC-172` *Ungeprüft* sagen „Grenzen der URL“ ohne Abzählung. Entschieden (Architect, 2026-12-01): N2 führt die Pfadlänge als dritte Grenze, das Maß ist 3 von 3; Handbuch (Beispiele mit „etwa“) und *Ungeprüft* (Verweis auf `SPEC-160` Nr. 6) bleiben; kein zusätzlicher Fänger, Grund und Folge stehen in N2 — **Ausgang:** entfallen (in den Wortlaut von N2 aufgenommen).

**Raster** (`AGENTS.md` §3.16; Architect, 2026-12-01). Jede Zelle nennt ihren Ort.

| Operation | fehlender oder leerer Wert | unbekannte oder fremde Form | Grenzen | Abbruch | Wiederholung |
|---|---|---|---|---|---|
| `Adresse` | leerer Schlüssel: `SPEC-168` Nr. 3 b, 8 | `SPEC-172` Nr. 6 h (Form je Teil), Nr. 5 | je zerlegtem Teil Bruchteil und `Edm.Decimal` bis 1024 Zeichen: `SPEC-172` Nr. 6 h, k; keine Länge des ganzen Schlüssels: `SPEC-168` Nr. 3 b | gilt nicht: reine Funktion ohne `ctx` (`SPEC-168` Nr. 8) | `SPEC-168` Nr. 9 |
| `SchreibeEntity` (`__metadata.uri`) | wie `Adresse` | wie `Adresse`; `Keys` der Entity: `SPEC-172` Nr. 6 h | wie `Adresse` | Argumente vor Kontext: `SPEC-168` Nr. 1 | `SPEC-168` Nr. 9 |
| `SchreibeCollection` (je Element) | keine Entity: keine Adresse, `Wurzel` bleibt geprüft (`SPEC-172` Nr. 6 h) | ein Element ohne Form: nichts in `dst` (`SPEC-168` Nr. 6) | wie `Adresse` | `SPEC-168` Nr. 1 | `SPEC-168` Nr. 9 |
| `GET` auf die Adresse (Mock, unverändert) | leere Klammer: `SPEC-161` Nr. 5 über `SPEC-173` Nr. 2 | Form ohne Präfix oder mit `Z`: `SPEC-173` Nr. 3 | `SPEC-160` Nr. 6 über `SPEC-173` Nr. 1 (N2) | gilt nicht: der Lesepfad ändert sich nicht | `SPEC-195` Nr. 12 |

| Zusatz | Entscheidung | Fänger |
|---|---|---|
| mehrere Verstöße an einem Aufruf (Schlüssel und Wurzel, Schlüssel und Wert) | alle `ErrUngueltig`, ohne Rang (`SPEC-168` Nr. 1 b) | Z7 (eine Fehlerart über alle Fälle) |
| Modus | allein `mock` schreibt (`SPEC-170` Nr. 6); `hybrid` startet nicht (`SPEC-175` Nr. 5) | Z12 für `mock` |

## 7. Closure-Notiz

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Das Beobachtungs-Register (vorhandene `BEO-<KUERZEL>/<slug>` **zitieren** statt neu
formulieren — sonst zählt das Register zwei Namen getrennt) ·
`grundlagen-traceability.md` §Herkunfts-Anker für Steering-Loop-Regeln (das
Feld `liegt in` steht **nur**, wenn mit diesem Slice wirklich etwas verkörpert
wurde; Feld und Zielort auf **einer** Zeile, Sektionsangabe innerhalb der
Backticks). Ging der Gegenstand an einen anderen Slice oder entfiel er, trägt
diese Sektion die Zeile `Gegenstand:` mit Kennung oder Grund und jedes Risiko
aus §6 seinen Ausgang; die Liefer-Punkte der DoD bleiben leer
(`modul-05-planning-harness.md` §Ein Slice, dessen Gegenstand ein anderer
übernimmt).

**Closure** (Planner, 2026-12-01, Zweig `slice-v2-adresse-schluessel`; geprüfter Code-Stand `d5ac984d`, danach `main` `252ff7a2` ohne Konflikt aufgenommen, dazwischen allein Planungsdateien, Reports, Lasttest-Belege und der Gegenproben-Stempel von `main`). Geliefert (`LH-FA-17` Happy Path):

- `__metadata.uri` und `Adresse` schreiben Schlüssel mit Teilen vom Typ `Edm.Guid` und `Edm.DateTime` in der Literalform der V2-URL (`guid'…'`, `datetime'…'`), zusammengesetzte Schlüssel je Teil, jedes `ErrUngueltig` des Vertrags (`SPEC-172` Nr. 6 h);
- ein `GET` auf `__metadata.uri` ist je Schlüsseltyp `200` mit derselben Entity (Z12; der Fall mit `400` ist umgekehrt), Schreiber und URL-Leser laufen als Paar (Z11);
- Handbuch-Absatz zu `__metadata.uri`; *Stand* in `SPEC-172` Nr. 6 h entfallen.

**Prüfrunden und ihre Reichweite** (je einmal):

- Review `2026-12-01-slice-v2-adresse-schluessel-review` (Stand `730921af`): 0 HIGH, 1 MEDIUM (F-1, Form je Teil ohne Fänger für `Edm.Int64`), 1 INFO (F-2); Probe am gebauten Binary 7 von 7. F-1 in `dc609368` geschlossen, ohne Änderung am Produktcode; F-2 ohne Änderung (§6, *Maß von N2*).
- Verifikation `2026-12-01-slice-v2-adresse-schluessel-verifikation` (Stand `1a250b0c`): F-1 in der Klasse geschlossen, kein Produktfehler; V-1 (MEDIUM, fremder Name hinter dem ersten Teil ohne Fänger), V-2 (LOW, Nachbartypen und Zahl der Teile), V-3 (INFO, „am Binary“ heißt `bootstrap.Build`); **unvollständig** nach eigener Angabe (frische Läufe von `test` und `race`, eigene Probe am Binary und `make docs-check` nicht gefahren, Sperre beim Lasttest).
- **Die Auflagen V-1 bis V-3 sind in `d5ac984d` umgesetzt** (§3, *Fix-Runde zur Verifikation*: 10 Mutationen, 10 rot; Probe am gebauten Binary 7 von 7; Produktcode unverändert). **Diese Fix-Runde hat keine Prüfrunde gesehen**: keine zweite Verifikation (je Rolle ein Lauf). §5 (*ohne offenes MEDIUM*) gilt für V-1 allein durch den Bericht des Implementers und die Mutationen in §3.

**Gates:** `make gates` grün am Stand `d5ac984d` (Stempel `.harness/state/`, HEAD und Hash des Arbeitsbaums gleich `d5ac984d`); welche Stufen frisch liefen, nennt der Stempel nicht. Für die Closure sind `make docs-check` und `make zeichen-check` gefahren. Nicht gefahren: `make gates` auf dem Merge von `main` und den Commits der Closure, `make groessenmarke` (Sperre des Hosts), `make gegenproben`; ein CI-Lauf liegt nicht vor.

**Größe** (`SPEC-128` Nr. 9; von Hand, `make groessenmarke` nicht gefahren): Ende 949 (Summe aus `git diff --numstat 65bbd193..d5ac984d` über die sieben Pfade des Blocks), davon Produktcode 144 (erwartet 120). Ende ÷ *S* = 949 ÷ 1320 = 0,72; Auslastung 949 ÷ 1800 = 0,53: zwischen 0,45 und 1,00, keine Meldung an den Architect.

**Abweichung zu §5:** *ohne offenes MEDIUM* ist für V-1 nicht durch eine Prüfrunde belegt (oben); `make gates` deckt den Merge von `main` nicht.

**Lerneintrag** (`modul-05-planning-harness.md` §Closure- und Lerneintrag-Regeln; keine Regel ist verkörpert, darum kein Anker):

- Neuer Sensor (`LH-FA-17`): `tests/integration/v2_adresse_test.go` (`TestV2AdresseLiestDerURLLeser`) führt Schreiber und URL-Leser von V2 als Paar, außerhalb der Menge, die die Pakete von V2 nicht importieren darf; dazu `TestV2AdresseFolgt` am zusammengesetzten Programm.
- Gezählt, nicht verkörpert: Eine Zusage „je Teil“ eines zusammengesetzten Werts hatte zuerst Fänger an einem Typ (F-1), an der ersten Stelle (V-1) und neben einem Nachbartyp (V-2); jede Achse kam erst in einer eigenen Prüfrunde. Ein fehlender Trenner ist allein hinter einer Zeichenkette sichtbar; die Testdaten brauchten sie an jeder Stelle (§3).

**Register:** je eine Datei `evidence/slice-v2-adresse-schluessel.md` in `BEO-REPO/universalaussage-im-vertrag-ungeprueft` (F-1), `allaussage-an-jeder-stelle-mit-faenger-an-erster-und-zweiter-stelle` (V-1) und `menge-ohne-ihre-positionen` (V-2). Keiner erreicht mit diesem Slice neu die Schwelle 3x (alle lagen darüber).

**Paarungen:** Anker: kein Feld `liegt in`, nichts zu paaren. Folge-Slice: keiner neu genannt; [slice-v2-datetimeoffset](../open/slice-v2-datetimeoffset.md) führt die Sendung aus §1 in seinem §1. Register: jede genannte Kennung besteht als Verzeichnis mit nicht leerem `evidence/`.

**Offen für den Integrationsschritt:** Merge nach `main` (neben [slice-v2-funktionsimport](../in-progress/slice-v2-funktionsimport.md); wer später merget, nimmt `main` vorher auf, §6), `make gates` im Hauptbaum mit frisch ausgeführten Stufen `test` und `race`, `make groessenmarke`, `make gegenproben` samt Stempel (`src` und `tests` sind Eingabe), CI-Lauf nach einem Push auf Anweisung des Users.

## 8. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung — dort die **zwei vorgelagerten
Schritte** (sie stehen in jedem Slice-Plan, unabhängig von Modus und
Slice-Typ) und die **vier Pflichtkriterien** (Konventionen-Dichte ·
Phase-Reife · Evidenz-/Diskrepanz-Risiko · Reconciliation-Aufwand), vier und
nicht mehr.

**Der Abschnitt selbst entfällt nie.** Die zwei vorgelagerten Prüfungen laufen
in **jedem** Slice-Plan — sie hängen weder am Modus noch am Slice-Typ. Bedingt
ist allein der Modus-Begründungsblock am Ende; deshalb nennt der Titel beide
Hälften.

**Vorgelagert — Sub-Area-Wahl prüfen:** Berührt ist allein der Default `*` aus der Modus-Deklaration in `harness/conventions.md`; es gibt keine feinere Sub-Area, die zu prüfen wäre.

**Vorgelagert — offene Beobachtungen sichten:** Register beim Start gesichtet (2026-12-01, `main` `65bbd193`; Zähler: die Dateien unter `evidence/`). Einschlägig: `BEO-REPO/schreiber-und-leser-nicht-als-paar-geprueft` (5×, verkörpert) für Adresse und URL-Leser (Z11); `BEO-REPO/fix-deckt-die-genannte-mutation-nicht-die-klasse` (88×) und `BEO-REPO/suite-ohne-generator-fuer-klassen-der-spezifikation` (7×, beide verkörpert) für die Zerlegung (Z5, Z8); `BEO-REPO/vertrag-sagt-mehr-zu-als-ein-gate-prueft` (102×) und `BEO-REPO/universalaussage-im-vertrag-ungeprueft` (20×, beide verkörpert) für „je Schlüsseltyp“; `BEO-REPO/ein-negativ-benennt-die-ungefangene-klasse-zu-eng` (41×, verkörpert) für N1 bis N3; `BEO-REPO/berichtigung-erreicht-nicht-jede-stelle` (71×, verkörpert) für *Stand* und Handbuch; `BEO-REPO/ausgabeformat-wechsel-zieht-tests-ausserhalb-des-blocks-mit` (5×, verkörpert) für die Leser in §3; `BEO-REPO/fixture-gleicht-dem-wert-der-mutation` (18×, verkörpert) für die Erwartungen am Binary; `BEO-REPO/werkzeug-eingabe-setzt-escape-in-zeichen-um` (5×, verkörpert) für die kodierten Zeichen der Adressen; `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (7×, offen, Schwelle erreicht, Ausgang beim Lese-Schritt der nächsten Welle-Closure) für das Handbuch; `BEO-REPO/bedingter-blockpfad-zaehlt-fremde-zeilen` (7×, geplant in `slice-groessenmarke-blockpfad`) für den Block (Dateien einzeln); `BEO-REPO/betriebsregel-fuer-repo-dateien-verletzt` (25×, verkörpert) für die Betriebsregel. Kein offener Eintrag verlangt vor diesem Slice einen eigenen Slice.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
