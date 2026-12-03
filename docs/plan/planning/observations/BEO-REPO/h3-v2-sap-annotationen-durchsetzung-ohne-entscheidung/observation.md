# H3: Die Annotationen `sap:` eines V2-Dienstes werden gelesen, ihre Durchsetzung ist nicht entschieden

**Sub-Area:** `*` (gesamtes Repo, Kürzel `REPO`)

Der Owner hat am 2026-12-03 SAP-Erweiterungen zugesagt (`LH-FA-17` Zusage c, Lastenheft 1.1.0): Annotationen mit dem Präfix `sap:` werden gelesen und bei der Bereitstellung der Metadaten erhalten. Heute gilt `LH-FA-06` Out-of-Scope („Vollständige Interpretation herstellerspezifischer Metadaten-Erweiterungen“); das Modell trägt die Annotationen nicht.

Offen sind zwei Entscheidungen:

- **Menge und Ort:** alle Annotationen erhalten (Entity-Typ, Property, Entity-Set, Navigation, Funktionsimport) oder nur eine benannte Menge? Der Import aus Atom/XML und aus JSON-Metadaten trägt sie verschieden.
- **Durchsetzung:** `sap:creatable`, `sap:updatable`, `sap:upsertable`, `sap:deletable`, `sap:required`, `sap:filterable`, `sap:sortable` (Frage S5 von `welle-odata-v2-schreiben`): setzt der Mock eine davon durch (Schreibzugriff, Filter, Sortierung abweisen), und mit welchem Fehler?

**Empfehlung des Architects:** alle Annotationen `sap:` an allen Stellen erhalten, im Modell als Schlüssel-Wert-Paare ohne Auswertung; durchgesetzt werden zuerst die fünf des Schreibens (`creatable`, `updatable`, `upsertable`, `deletable`, `required`), weil ein Connector sonst Schreibzugriffe annimmt, die der Dienst abweist, und die Spezifikation nennt `filterable` und `sortable` als nicht durchgesetzt, bis der Owner sie verlangt; der Fehler ist ein Kompatibilitätsfehler des Mock mit eigener Ursache.
**Adresse:** User (Owner). Träger nach der Antwort: `slice-v2-sap-annotationen` in `welle-odata-v2-hybrid-funktionen` (Roadmap, *Nächste Wellen*); die Frage S5 in `welle-odata-v2-schreiben` §5 geht in H3 auf.
