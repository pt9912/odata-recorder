# Lesart zu `SPEC-110` Nr. 9, 17 a und 18 b: Version falschen Typs neben einem gültigen `query_plus`

**Sub-Area:** `*` (gesamtes Repo, Kürzel `REPO`)

Ein Feld `odata_version` falschen Typs neben einem gültigen `query_plus` gibt allein die Zeile „muss eine Zeichenkette sein“ an `odata_version`, und am Wert steht kein Grund, weil die Version dann weder als `2.0` noch als `4.0` gilt (`LH-FA-17`, `AGENTS.md` §3.12, §3.16). Die Lesart ist vom Wortlaut gedeckt (Review `2026-12-02-slice-v2-query-plus-review` F-2, INFO; Verifikation ebenda: Rasterzelle vom Implementer gesetzt, Fänger `TestQueryPlusFeld`, Fall *Version falschen Typs*, Mutation m3 rot). Die Zusatztabelle des Architect führt die Zelle nicht. Der Slice nennt die Lücke in §7 als benannte Spec-Lücke. Früher Nr. 64 der Liste offener Entscheidungen.
