# ADR-0014: Versionierter Adapter für OData V2 — das Modell wächst um versionsneutrale Elemente, die der V2-Umfang verlangt

**Status:** Accepted

**Datum:** 2026-12-01

**Autor:** pt9912

**Bezug:** [`LH-FA-17`](../../../spec/lastenheft.md#lh-fa-17--weitere-odata-versionen-kann), [`LH-FA-08`](../../../spec/lastenheft.md#lh-fa-08--odata-abfrageoptionen-muss), [`LH-RB-01`](../../../spec/lastenheft.md#lh-rb-01--odata-kompatibilität-muss), [`LH-QA-02`](../../../spec/lastenheft.md#lh-qa-02--determinismus-muss), [ADR-0011](README.md)

**Supersedes:** [ADR-0011](README.md)

**Schärft:** [`LH-FA-17.a`](../../../spec/spezifikation.md#lh-fa-17a--odata-v2-kann), [`SPEC-170`](../../../spec/spezifikation.md#spec-170--odata-v2-umfang-version-je-service-und-abbildung-auf-das-modell), [`SPEC-165`](../../../spec/spezifikation.md#spec-165--filter-ast-des-modells), [`SPEC-175`](../../../spec/spezifikation.md#spec-175--odata-v2-version-je-service-wahl-der-implementierungen-und-import), [`ARC-004`, `ARC-011`, `ARC-012`](../../../spec/architecture.md#1-komponenten-übersicht)

**Regeln:** Baseline-Regelwerk `modul-04-adrs.md` §Ziel-Form: ADR (MADR).

---

## Kontext

ADR-0011 wählte versionsneutrale Ports, eine Implementierung je Version und einen Satz je Service (Option G) unter zwei Annahmen: (1) der V2-Umfang lässt sich auf die vorhandenen Begriffe des Modells abbilden, (2) ein Service hat zu jeder Zeit genau eine Version.
Für Annahme (1) nannte sie die Folge: kippt sie, weil ein Konstrukt im Umfang ein neues Element des Modells braucht, ist G gegen Option D (eigenes V2-Modell, eigener Mock-Pfad) neu zu wägen.
Dieser Fall ist eingetreten.
Die Welle für den lesenden IAM-Zugriff nimmt Zeichenketten-Funktionen in `$filter` in den Umfang (`substringof`, `startswith`, `endswith`, `tolower`, `toupper`, `trim`); der Filter-AST hat dafür keinen Knoten, und der Interpreter keine Auswertung.
Dieselbe Welle braucht voraussichtlich weitere Elemente: die Unterscheidung zweier Zeittypen von V2 und das Schreiben eines Folge-Links.
Annahme (2) gilt unverändert.
Neue Annahme: jedes Element, das der V2-Umfang verlangt, hat eine Bedeutung, die nicht an der Version hängt (eine Funktion von OData, eine Eigenschaft eines Werts); was nur als „so macht es V2“ beschreibbar ist, bleibt außerhalb des Umfangs.

## Entscheidung

Wir wählen **G mit versionsneutraler Erweiterung des Modells**: Ports, Satz je Service, Wahl im Composition Root und die Trennung der Pakete je Version bleiben, wie ADR-0011 sie entschied; das Domain-Modell und der Interpreter wachsen um ein Element, wenn ein Konstrukt im dokumentierten V2-Umfang es verlangt und vier Bedingungen gelten.
(a) Das Element trägt eine Bedeutung, keine Version: sein Name und seine Regeln nennen weder `2.0` noch V2, und kein Teil des Kerns verzweigt nach der Version.
(b) Kein Leser und kein Schreiber der Version `4.0` erzeugt oder verlangt es; der V4-Pfad bleibt Byte für Byte, seine Tests laufen unverändert.
(c) Es gibt ein Modell und einen Interpreter für beide Versionen; Option D bleibt verworfen.
(d) Jedes Element steht vor dem Code mit Vertrag und Randformen in der Spezifikation, und jede Stelle, die über das erweiterte Gebilde läuft (Baum, Modell, Wert), führt das Element; ein zweiter Gang, der es ausließe, ist ein Fehler.
Eine Version wird weiterhin nie aus Dokument, Antwort oder Header erkannt; ein Element, das (a) oder (b) verfehlt, ist außerhalb des Umfangs und ergibt einen Kompatibilitätsfehler.
Die Regeln im Einzelnen stehen in `SPEC-170` (Umfang), `SPEC-165`, `SPEC-167` und `SPEC-191` (die Funktionen des Filters) und `SPEC-175` (Version, Wahl, Import).

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — nichts tun: ADR-0011 bleibt, Funktionen außerhalb des Umfangs | kein neues Element, kein Risiko für den V4-Pfad | die Welle verfehlt ihr Ziel; ein IAM-Client mit `substringof(…,tolower(…)) eq true`, der üblichen Form beim Hersteller, erhält stets `501` |
| B — Option D: eigenes V2-Modell, eigener Interpreter | maximale Trennung, V4-Modell unberührt | Interpreter, Workspace, Coverage und Snapshot entstünden doppelt; der Aufwand liegt weit über dem Kann-Umfang (der Grund, aus dem ADR-0011 D verwarf, gilt weiter) |
| C — der V2-Adapter wertet die Funktionen selbst aus oder schreibt sie in vorhandene Knoten um | Modell unverändert | der Adapter hat keine Entities; eine Umschreibung von `substringof` in Vergleiche gibt es nicht; die Auswertung wanderte in den Driven Adapter (gegen `ARC-004`) |
| D' — je neuem Element eine eigene ADR | jede Erweiterung einzeln entschieden | dieselbe Abwägung dreimal in einer Welle; die Bedingungen wären je Fall neu zu finden statt einmal festgelegt |
| **E — G mit versionsneutraler Erweiterung unter vier Bedingungen (gewählt)** | ein Kern für beide Versionen; die Funktionen sind Begriffe von OData, die V4 ebenso kennt; die Bedingungen sind prüfbar (V4-Tests unverändert, kein Leser der Version 4 liefert das Element) | das Modell trägt Elemente, die heute allein ein V2-Service erreicht; jede Stelle, die über den Baum läuft, muss sie führen (Bedingung d) |

## Konsequenzen

- Positiv: Ein V2-Service nutzt weiter Interpreter, Workspace, Coverage und Snapshot des Kerns; die Funktionen bekommen eine Auswertung, die ein späterer Umfang der Version `4.0` (heute `LH-FA-08` außerhalb) ohne zweites Element nutzen könnte.
- Negativ: Das Modell wächst um Begriffe, die der V4-Pfad nie erzeugt; ein Leser des Baums, der sie vergisst, verhält sich für V2 falsch, ohne dass ein V4-Test rot wird (Bedingung d verlangt dafür einen Fänger je Gang über den Baum). Der Satz in `LH-FA-17.a` „ohne Verunreinigung“ gilt in der Lesart: kein Element trägt eine Version, und V2 und V4 mischen sich nie in einem Modell.
- Folgepflicht: Vertrag der Funktionen in `SPEC-165`, `SPEC-167`, `SPEC-191` und `SPEC-196` (geschrieben vor dem Code, *Stand:* nicht geliefert); der Satz zum unveränderten Modell in `SPEC-170`; jedes weitere Element der Welle (Zeittypen, Folge-Link) prüft der Architect vor dem Code gegen (a) bis (d) und nennt die Prüfung im Plan seines Slice; der Index der ADRs; bei `Accepted` trägt ADR-0011 den Status `Superseded by ADR-0014`.

## Fitness Function (falls maschinell prüfbar)

| Tooling | Regel | Make-Target |
|---|---|---|
| `go test` der V4-Pakete und des Mock-Kerns ohne Änderung | der V4-Pfad verhält sich nach jeder Erweiterung wie vorher; der Leser von `$filter` der Version `4.0` liefert für jeden Aufruf weiter `filter` | `make test` |
| `go test` über die Importe der Pakete unter `src/adapters/driven/odata/` | kein V2-Paket importiert ein V4-Paket und umgekehrt | `make test` |
| a-check mit `.a-check.yml` | die Richtungen der Schichten gelten für die V2-Pakete wie für alle Driven Adapter | `make a-check` |

## Re-Evaluierungs-Trigger

Wenn ein Konstrukt im V2-Umfang ein Element verlangt, das Bedingung (a) oder (b) verfehlt; wenn die Version `4.0` die Funktionen des Filters bekommen soll (`LH-FA-08` ändert sich, Bedingung b fällt für sie); wenn eine dritte Version hinzukommt oder ein Service mehr als eine Version zugleich bedienen soll; oder wenn V2 aufhört, ein Kann-Umfang zu sein.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-12-01 | Proposed | Architect zur Frage W1 der Welle für den lesenden IAM-Zugriff (`welle-odata-v2-iam`); der Re-Evaluierungs-Trigger von ADR-0011 ist eingetreten; die Annahme steht beim User aus |
| 2026-12-01 | Accepted | Entscheidung des Users („ADR-0014 annehmen“); [ADR-0011](README.md) ist damit `Superseded by ADR-0014` |
