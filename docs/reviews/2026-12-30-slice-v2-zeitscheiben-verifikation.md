# Verifikation von slice-v2-zeitscheiben am 30.12.2026

Codex als unabhängiger Verifier. Basis 716e3755, Stand 3b47d446,
Review 7b5ff7f4. Bezug LH-FA-17.e und
[ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md).

## Plan und Lieferung

Die 24 Dateien unter src und tests tragen Leser, Modell, Verdrahtung,
Mock und Prüfungen aus §3. Die drei Datumsoptionen prüfen Format,
Ausschluss und Reihenfolge beim Lesen. Der Dienst bindet die Uhr für
den impliziten Tag und prüft beide Beobachtungen vor der Auswahl.
Die Schnittprüfung umfasst offene Grenzen und beide Gleichheiten.
Bei toDate allein zählt der Beginn. Das Fenster liegt vor Abfrage
und Paging. Die Matrix Z1 bis Z21 erfasst auch Fehlerwege für
Einzelzugriff, fehlende Staffelung und Cursor.

TestE2EAdmin ruft den Referenzdienst über das Binary auf. Die fünf
Datensätze umfassen zwei Änderungen am selben Tag, Vergangenheit
und Zukunft. Das Handbuch führt die Abfragen im Kapitel Zeitscheiben.
Die Katalogprüfung ist grün. Die Lieferung verwendet bestehende Codes.

## Sensorbelege und Ergebnis

Ich prüfte gates3.log in z-mut-_sxbhsg3 bis zur Zeichenprüfung.
Stufe 11 ist grün. Die Stufen test und race liefen frisch (#16 und
#24). CACHED betrifft unter anderem Abhängigkeiten, Prüfwerkzeuge,
Build und Katalog. Die Größenmessung ergibt 1325 von 2900.
Die SHA256-Werte beider Protokolle für Z7 und Z19 entsprechen §3.
Das Review meldet keine offenen Befunde.

Die fachlichen DoD-Punkte sind erfüllt. Keine Abweichung vom Plan,
kein offenes HIGH oder MEDIUM. Der Planner führt Register, Ausgänge
und Closure-Notiz beim Abschluss nach.
