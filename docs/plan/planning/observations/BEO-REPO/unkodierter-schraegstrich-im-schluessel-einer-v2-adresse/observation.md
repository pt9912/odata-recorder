# Ein unkodiertes `/` in einem Schlüssel der Version `2.0` gehört nicht zum Schlüssel

**Sub-Area:** `*` (gesamtes Repo, Kürzel `REPO`)

Der Pfad einer Adresse der Version `2.0` wird vor der Dekodierung an rohem `/` zerlegt (`SPEC-161` Nr. 1); `%2F` ist kein Trenner. Ein unkodiertes `/` in einem Schlüssel trennt deshalb den Pfad und gehört nicht zum Schlüssel (`LH-FA-17`). Aus Handbuch und Spezifikation gelesen, nicht gemessen. Früher Nr. 46 der Liste offener Entscheidungen, Priorität 3 (sie ordnet die Fragen und ist keine Zusage).
