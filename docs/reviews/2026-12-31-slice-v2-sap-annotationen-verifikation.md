# Verifikation von slice-v2-sap-annotationen am 31.12.2026

Codex als unabhängiger Verifier nach Modul 11, v6.18.1.
Basis 0e86d9fc, Stand 6fd3446f, Review 5eaf5a92. LH-FA-17 c,
LH-FA-06, LH-QA-05 und
[ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md).

## Plan und Lieferung

26 Dateien in src und tests, 1457 Einfügungen und 43 Löschungen,
zusammen 1500 unter der Marke 3000. Das Handbuch nennt die Abrufwege.
A1 bis A9 erfassen den Vollstrom, die Pfadliste, Namensauflösung,
Geerbtes und die XML-Auswahl nach SPEC-171 Nr. 11 und SPEC-173 Nr. 13.
TestSAPAttribute vergleicht auch die Property Ohne bytegenau.
A10 bis A14 prüfen JSON, Fehlerfolge, Ports, Version und Isolation.
Der V2-Satz bindet beide Fähigkeiten. Bei einem echten Set Entity
nutzt der Dienst das gelesene Modell für den regulären Lookup.

TestE2EAdmin ruft v2SAPAmBinary mit Record, Import und Mock auf.
GET und HEAD prüfen alle drei Wege einschließlich Medientyp und
Versionskopf. Die Auswahl enthält die beiden rohen Annotationen,
der Schlüsselabruf liefert Id. Die Negativgrenze für Annotationen
belegt der XML-Vergleich im Adapter.

## F-1 und Sensoren

EntityType und ComplexType registrieren BaseType gemeinsam. Die
Warteschlange folgt auch weiteren Kanten. Ich prüfte klasse.log
und mutierte unabhängig die zweite lokale Alias-Kante Kurz.Ort.
Im isolierten Testimage unter Rechnersperre mit vier CPUs und 4 GiB
lief die SAP-Nullprobe mit Race 1/1 grün. Ohne diese Kante wurde
TestSAPKomplexeBasen 1/1 rot, weil Ort hinter Gebiet fehlte.
Last vor und nach dem Mutationsprozess 8.68/10.45/12.61 und
8.86/10.46/12.60. Die 64 Varianten prüfen zwei Folgekanten.
Größere Tiefen durchlaufen dieselbe Schleife ohne eigenen Tiefenbeleg.

sap-aktiv-gates-F1.log belegt frische Stufen test (#16) und race
(#24), Stufe 11 grün und die abschließende Zeichenprüfung.
CACHED betrifft unter anderem Abhängigkeiten und Werkzeugstufen.
F-1 ist geschlossen. Keine offene fachliche Abweichung, kein HIGH
oder MEDIUM. Register und Closure-Notiz liegen beim Planner.
