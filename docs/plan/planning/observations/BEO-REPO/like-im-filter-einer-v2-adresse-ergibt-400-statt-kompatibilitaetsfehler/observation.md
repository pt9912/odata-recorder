# `like` im `$filter` der Version `2.0` ergibt einen ungültigen Ausdruck statt des Kompatibilitätsfehlers

**Sub-Area:** `*` (gesamtes Repo, Kürzel `REPO`)

Am Mock eines Service der Version `2.0` ergibt `like` die Antwort 400, `in` und die Rechenoperatoren ergeben 501 (am Code `src/adapters/driven/odata/urlparserv2/filter.go` gelesen; `SPEC-170` Nr. 3, `SPEC-173` Nr. 5). Der Negativfall von `LH-FA-17` verlangt für Konstrukte außerhalb des Umfangs den Kompatibilitätsfehler. Früher Nr. 47 der Liste offener Entscheidungen, Priorität 3.
