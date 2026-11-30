# Eine Messung in einer Übergabe gilt nur unter einer Bedingung, die die Testhilfe selbst setzt

**Sub-Area:** `*` (gesamtes Repo, Kürzel `REPO`)

Eine Rolle gibt eine Frage mit einer Messung weiter (hier: ob die Verbindung nach einer Abweisung offen bleibt). Die Hilfe, mit der gemessen wurde, setzt bei jeder Anfrage selbst eine Eigenschaft (eine Kopfzeile zum Schließen der Verbindung), die das Ergebnis bestimmt. Die Messung steht ohne diese Bedingung da, und der Empfänger liest sie als Verhalten des Dienstes. Nahe an `hilfe-ersetzt-argument-verdeckt-eigenschaften`: dort verdeckt eine Hilfe, was ein Test prüft; hier bestimmt sie, was eine Messung außerhalb jedes Tests aussagt.
