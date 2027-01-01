# Verifikation von slice-v2-fremdoptionen am 01.01.2027

Codex als unabhängiger Verifier. Basis 5486385c, Lieferung b5d55354,
Review 0cfec167. Bezug LH-FA-17, LH-RB-01, ARC-011 und
[ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md).

## Plan und Lieferung

§§1 bis 3 stimmen mit SPEC-173 Nr. 11 und dem Diff überein.
W1 bis W5 prüfen die acht Schalterkombinationen, Dekodierung,
Namensgrenzen, Ausnahmen und die sechs behandelten Optionen.
Der Leser erkennt die Namen unabhängig von der Aktivierung und
weist Fremdnamen vor der Wertdekodierung ab. W6 prüft den Ort und
den Vorrang ungültiger Optionen in beiden Reihenfolgen.

W7 bindet den Schalter im V2-Mock. Die Prozessprobe führt zwei
V2-Dienste und einen V4-Dienst, prüft Zeitfenster und Seitenketten,
Importzahlen, die Query am Upstream und beim Replay auch einen
abweichenden Wert. W8 prüft die Ressourcen mit GET, HEAD und POST
am Binary sowie die Portaufrufe bei GET und HEAD. Das Handbuch
nennt die Beispiele, HTTP 501 und das Verhalten von Version 4.0.

## Sensorbelege und Ergebnis

In iam-fremd-gates4.log liefen test (#16) und race (#24) frisch.
CACHED betrifft unter anderem Abhängigkeiten und Prüfwerkzeuge.
Die Mock-Stufe 8 ist grün. Die Messung in iam-fremd-marke.log
beträgt 464 von 1000 und erfüllt §4. Die Parserproben zeigen zwölf
gezielte Treffer und einen Paketfehler. Der gesonderte Lauf in
iam-fremd-ort.log bestätigt für den Ort TestFremdRang. Die Root-Proben
treffen TestWahlSatz, TestWahlImport und TestV2FremdAmPort.
Im Protokoll der W7-Gegenprobe scheitert die Mock-Stufe am Binary
ohne Fremdschalter. Das Review enthält keine offenen Befunde.

Die fachliche DoD ist erfüllt. Die Trigger aus §§4 und 5 sind
erreicht. W5 ist in §6 entschieden. Der Planner trägt Risikoausgänge,
Beobachtungen und Lerneintrag bei der Closure in §§6 und 7 nach.
Die Paarungen prüft die Wellen-Closure. §8 führt den Default GF
und die beiden vorgelagerten Prüfungen. Freigabe zur Closure.
