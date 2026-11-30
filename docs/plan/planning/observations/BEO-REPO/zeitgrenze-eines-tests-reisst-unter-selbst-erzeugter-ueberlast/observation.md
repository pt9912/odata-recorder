# Eine Zeitgrenze in einem Test reißt unter der Überlast, die eine Messreihe selbst erzeugt

**Sub-Area:** `*` (gesamtes Repo, Kürzel `REPO`)

Eine Rolle fährt viele Prozesse eines Testpakets zugleich, weit über der Zahl der CPUs des Containers, um ein seltenes Rot zu sehen. Dabei werden Tests rot, die eine feste Gesamtfrist je Warten tragen, an einer anderen Stelle als der gesuchten. Das Rot sagt nichts über das Programm und verdeckt, wenn nur gezählt wird, die gesuchte Meldung. Verwandt mit `test-fremden-pakets-flackert-unter-last` (dort das Rot in Gate oder CI) und `gegenproben-erzeugen-die-last-selbst` (dort reißt eine Frist des Gates).
