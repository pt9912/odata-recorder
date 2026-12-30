# Verifikationsbericht für slice-race-laufzeit-beziehungen am 30.12.2026

**PASS für die lokale Lieferung.** Codex als unabhängiger Verifier auf
`01c562c3`, Review `2026-12-30-slice-race-laufzeit-beziehungen-review` ohne Findings.
Maßgeblich sind LH-QA-06, LH-FA-16, [ADR-0007](../plan/adr/0007-race-detektor-im-gate.md),
`SPEC-122` Nr. 5 und 11 sowie `SPEC-217` Nr. 5 c.

## Plan und Diff

Gegenüber `c47309f1` ändert sich im Quellbaum nur der Paketname
der verschobenen Datei beziehung_test.go. Damit bleiben alle Orakel,
Schleifengrenzen und die 15 Paging-Funktionen erhalten. Die Datei arbeitet
ohne relative Dateizugriffe und externe Ressourcen. Der Treiber findet das
Unterpaket über ./... in allen drei Läufen. Das akzeptierte Negativ aus
Nr. 11 i gilt an der Prozessgrenze. Die zusätzlichen SAP-Portregeln und
der SAP-Plan stammen aus der Integration. Der Vergleich der Baueingaben
von `9ffd46de` bis zum Review zeigt keine Differenz.

## Belege zur DoD

Ich prüfte die vorhandenen Ausgaben des Implementers im Verzeichnis
`bez-race.Mqeizy`. Die Vorproben lauf1 bis lauf3 ergeben in Sekunden
jeweils für Modell, Beziehungen, Symbole und Zeichen folgende Werte.

| Lauf | Modell | Beziehungen | Symbole | Zeichen |
|---|---|---|---|---|
| 1 | 257,175 | 334,190 | 109,569 | 87,184 |
| 2 | 270,315 | 373,503 | 162,408 | 124,295 |
| 3 | 267,853 | 323,007 | 106,385 | 78,774 |

Alle zwölf Werte liegen unter 450 s. Die drei gemeinsamen Läufe bestehen
auch mit dem unveränderten Zeit- und Speicherorakel. Der Namensabgleich
ohne Paketspalte erfasst 1217 Erfolge einschließlich 784 Beziehungsnamen.
Das isolierte Race-Profil im Ursprungspaket lässt die drei Namen der
Rückgabe-Unterpakete aus. Die Rotproben des Plans erfassen die 21 Funktionen
einschließlich der zwei Serien mit je 20 getrennten Detektorprozessen.
Die Diagnosezeilen wiederholen sich, für die Rate zählt der Prozess.
Der Reviewer bestätigte die Paarfolge unabhängig durch eine Mutation.

Das erste Vollgate scheiterte an Dokumentation und Größenmarke, mit
frischen erfolgreichen Stufen test und race (Modell 227,837 s und
Beziehungen 327,215 s). Die beiden Folgeläufe bestanden laut Übergabe.
In gates3.log sind test, race, build, lint, handbuch und vorbereitende
Werkzeug- und Quellschichten im Cache. Die frischen Belege des ersten
Laufs gelten am gleichen Quellstand. Ich habe die Protokolle ausgewertet
und die schweren Läufe nicht wiederholt.

Closure, Register und Paarungen folgen beim Planner bzw. Wellenabschluss.
Der Integrator prüft die CI-Paketzeiten und das frische Vollgate für CO-041.
