# Verifikation von slice-v2-datenbasis-ohne-bedingung am 01.01.2027

Codex als unabhängiger Verifier nach Modul 11, Stand 087f745a gegen 51941a4f.
LH-FA-16, LH-FA-17 g, LH-FA-18, LH-FA-11 und LH-RB-01 nach
[ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md).

## Plan und Lieferung

PASS für die technische DoD. SPEC-004 und SPEC-103 tragen Version 2.
Die eingefrorene Version 1, der Vergleich beider Aufbauwege und
TestMigrationVonVersionEins prüfen den Bestand. TestMigrationRollbackJeSchritt
und TestMigrationVersionsabfrageUnterSperre prüfen Fehler und konkurrierendes Öffnen.

Zu SPEC-108 Nr. 9 a bis d passen die Formprüfung, die gemeinsame Lesesicht,
der Abgleich lebender Endpunkte und die Fehlerfolge im direkten und gebundenen Port.
TestLinkSicht reagierte auf das Trennen der Sicht in 20 von 20 Wiederholungen.
TestLinkVertrag prüft beim Tombstone beide Richtungen. TestLinkRollback und
TestLinkNeustart prüfen die Wirkung über Operationsgrenzen hinweg.
Die Nehmer in §1 tragen die Modellbindung und die Übernahme beim Reset.
Der Schnitt umfasst 2196 von 3000 Zeilen auf den Blockpfaden.

## Review und Sensoren

Beide MEDIUM aus dem [Review](2027-01-01-slice-v2-datenbasis-ohne-bedingung-review.md)
sind geschlossen. Die zwei Docker-Protokolle zeigen je einen grünen Ausgangslauf.
Bei F-1 liefert die abgeschaltete Byteprüfung in TestLinkZielUTF8 für Byte 80
einen Erfolg trotz beschädigter Zeile. Der lebende Ersatzschlüssel isoliert den
Prüfgrund für 128 Einzelbytes an vier Positionen. Bei F-2 scheitern Schreibausfälle
für mehrere, genau zwei und genau drei Ziele jeweils direkt in TestLinkVertrag/Setze
und gebunden in TestLinkVertragInTransaktion/Setze. Der Vergleich erfolgt vor
dem nächsten Schreiben. Die Grenze von drei lebenden Zielen steht in §3.

Der vorgelegte Lauf von make -k -j1 gates ist grün. SHA-256 des Protokolls
ist df39351997aea57562119542b6b2a1c15cc09597731c796a599e7eead7504baa.
Der Race-Lauf zeigt SQLite mit 159,450 s und Mock mit 564,801 s.
Der Planner trägt die Closure-Notiz, Beobachtungen und die abschließenden Haken nach.
