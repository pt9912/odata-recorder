# Eine Verletzung einer Muss-Anforderung fällt erst auf, wenn ein Slice das Verhalten für den Anwender beschreibt

**Sub-Area:** `*` (gesamtes Repo, Kürzel `REPO`)

Die Slices, die ein Verhalten liefern, und die Tests dazu prüfen die genannten Fälle (gelistete Namen an gelisteten Stellen). Wer das Verhalten für den Anwender aufschreibt, muss auch sagen, was es **nicht** leistet; dabei, in Review und Verifikation dieses Textes, zeigt sich, dass das Produkt eine Muss-Anforderung verletzt. Kein Gate und kein früherer Prüflauf hatte die Orte und Formen als Menge geführt. Nahe an `suite-ohne-generator-fuer-klassen-der-spezifikation`: dort ist die Menge eine Klasse der Spezifikation und der Code richtig oder falsch dagegen, hier fehlt die Menge gegen den Wortlaut des Lastenhefts.
