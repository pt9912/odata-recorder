# H2: Die Ausführung von Funktionsimporten eines V2-Dienstes im Mock hat keine Menge

**Sub-Area:** `*` (gesamtes Repo, Kürzel `REPO`)

Der Owner hat am 2026-12-03 die Ausführung von Funktionsimporten zugesagt (`LH-FA-17` Zusage b, Lastenheft 1.1.0). Ein Funktionsimport trägt Geschäftslogik, die der Mock nicht kennt (Lastenheft §5: keine automatische Ausführung unbekannter Geschäftslogik, ausgenommen die Funktionsimporte von `LH-FA-17` Zusage b). Bis heute ist jeder Funktionsimport ein Kompatibilitätsfehler (`SPEC-174` Nr. 7); der Upsert ist als Träger in `slice-v2-upsert` geplant.

Offen ist, **welche** Funktionsimporte der Mock mit welcher Wirkung ausführt:

- allein der Upsert und weitere, die die Spezifikation einzeln nennt (jeder mit eigener, festgelegter Wirkung auf den Workspace);
- oder ein allgemeiner Weg, bei dem der Nutzer die Antwort eines Funktionsimports hinterlegt (aus einer Aufzeichnung oder per Konfiguration) und der Mock sie ohne Wirkung auf den Zustand ausliefert.

**Empfehlung des Architects:** beide Wege nacheinander. Zuerst eine geschlossene Menge, mit dem Upsert beginnend, jeder Eintrag mit festgelegter Wirkung; was nicht in ihr steht, bleibt `ODR-E6001`. Für lesende Funktionsimporte zusätzlich die abgespielte Aufzeichnung: im Modus `replay` ist der Austausch ein gewöhnlicher aufgezeichneter Austausch, im Modus `mock` liefert ihn die importierte Baseline nicht, also bleibt er dort der Kompatibilitätsfehler, bis der Owner einen Fall nennt. Eine allgemeine Ausführung ohne Wirkungsbeschreibung wäre eine erfundene Antwort und widerspräche `LH-RB-01`.
**Adresse:** User (Owner): welche Funktionsimporte braucht der Connector im Mock (Namen, Parameter, erwartete Wirkung)? Träger nach der Antwort: `slice-v2-funktionsimport-ausfuehrung` in `welle-odata-v2-hybrid-funktionen` (Roadmap, *Nächste Wellen*).
