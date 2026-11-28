# Das Ergebnis der CI liest kein Wächter

**Sub-Area:** `*` (gesamtes Repo, Kürzel `REPO`)

Die CI läuft außerhalb des lokalen Gate-Laufs: sie meldet Rot erst nach dem Push, kein Lauf sperrt einen Push oder Merge, und dass jemand den Lauf liest, steht als Pflicht im Text (Übergangsregeln Nr. 5), nicht in einem Gate. Ein roter oder ausbleibender Lauf kann damit unbemerkt bleiben. Nahe an `pflichtlauf-neben-der-gate-kette-ohne-traeger`: dort wird ein Lauf nicht gestartet, hier wird sein Ergebnis nicht gelesen.
