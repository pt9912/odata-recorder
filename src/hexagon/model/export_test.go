package model

// Hilfe für die externen Tests: die zwei Regeln aus dem Pfad, die TestRedigiereBodyPfadErzeuger und TestRedigiereBodyPfadBytes ohne den Strom eines
// Bodys fahren.

// BatchPfad ruft batchPfad.
func BatchPfad(pfad string) bool { return batchPfad(pfad) }

// GeheimnisPfad ruft geheimnisPfad.
func GeheimnisPfad(pfad string, pfade []JSONPfad) bool { return geheimnisPfad(pfad, pfade) }
