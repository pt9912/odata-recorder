package model

// Hilfe für die externen Tests: die zwei Regeln aus dem Pfad, die TestRedigiereBodyPfadErzeuger und TestRedigiereBodyPfadBytes ohne den Strom eines
// Bodys fahren, die URL-Regel mit ihrer Änderungsmeldung und die Auswertung eines Knotens des Filters ohne die Typprüfung davor.

// BatchPfad ruft batchPfad.
func BatchPfad(pfad string) bool { return batchPfad(pfad) }

// GeheimnisPfad ruft geheimnisPfad.
func GeheimnisPfad(pfad string, pfade []JSONPfad) bool { return geheimnisPfad(pfad, pfade) }

// URLRegel liefert die URL-Regel (SPEC-115 Nr. 8) mit parameter als Funktion eines Textes im gewählten Profil.
func URLRegel(parameter []string) func(text string, eingebettet bool) (string, bool) {
	return neueURLRegel(parameter).redigiere
}

// FilterWert ruft filterWert (SPEC-191 Nr. 2 c, 2 d): FuehreAus ruft PruefeFilter vorher, die Programmfehler der Auswertung
// selbst (SPEC-190 Nr. 3 g) erreicht nur dieser Aufruf.
func FilterWert(a FilterAusdruck, e Entity) (Wert, error) { return filterWert(a, e) }
