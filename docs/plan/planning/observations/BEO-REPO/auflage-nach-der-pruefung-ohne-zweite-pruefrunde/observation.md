# Eine Auflage der letzten Prüfrunde wird im selben Slice geliefert, und keine Prüfrunde sieht sie

**Sub-Area:** `*` (gesamtes Repo, Kürzel `REPO`)

Review und Verifikation laufen je einmal. Verlangt die Verifikation eine Änderung an Produktcode und liefert der Slice sie noch, steht dieser Teil ohne unabhängige Prüfung in `done/`; Gate und Mutationen des Implementers sind sein einziger Beleg, und eine Release-Bedingung der Prüfrunde bleibt von ihr nicht nachgemessen. Nahe an `uebernommene-datei-gilt-als-gegen-den-plan-geprueft`.
