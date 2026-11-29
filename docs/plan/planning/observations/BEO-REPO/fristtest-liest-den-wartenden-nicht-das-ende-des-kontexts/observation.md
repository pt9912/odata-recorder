# Der Test einer Frist liest den Wartenden in der Uhr des Tests, nicht was den Kontext beendet

**Sub-Area:** `*` (gesamtes Repo, Kürzel `REPO`)

Ein Test einer Frist über eine ersetzbare Uhr prüft den Eintrag des Wartenden und den Zeitpunkt, auf den gewartet wird, nicht den Kontext vor der Frist und nicht, welcher Aufruf der Uhr ihn beendet. Ein zweiter Weg, der den Kontext beendet, oder ein Ende über einen anderen Aufruf neben einem Warten ohne Wirkung bleibt in diesem Test grün.
