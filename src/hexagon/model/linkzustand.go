package model

// Linkzustand hält die belegten Ziele einer gerichteten Navigation im Workspace (SPEC-108 Nr. 9).
// Ein fehlender Eintrag bedeutet unbekannt, ein vollständiger Eintrag ohne Ziele belegt die leere Menge.
type Linkzustand struct {
	QuellSet        string
	Quellschluessel string
	Navigation      string
	ZielSet         string
	Status          Linkstatus
	Zielschluessel  []string
}

// ValidateLinkzustaende prüft die Form des Bestands vor der Prüfung der lebenden Endpunkte.
func ValidateLinkzustaende(links []Linkzustand) error {
	gesehen := make(map[linkidentitaet]bool, len(links))
	for _, link := range links {
		id := linkidentitaet{set: link.QuellSet, schluessel: link.Quellschluessel, navigation: link.Navigation}
		if gesehen[id] || !link.gueltigeForm() {
			return ErrUngueltig
		}
		gesehen[id] = true
	}
	return nil
}

// ValidateLoese prüft den Auftrag für genau ein gerichtetes Paar ohne Statusvorgabe.
func (l Linkzustand) ValidateLoese() error {
	if l.Status != "" || len(l.Zielschluessel) != 1 {
		return ErrUngueltig
	}
	l.Status = LinkComplete
	if !l.gueltigeForm() {
		return ErrUngueltig
	}
	return nil
}

// Die Ablage übernimmt die Text- und Statusregeln des Nachweises. Die Ziele bilden bereits eine Menge.
func (l Linkzustand) gueltigeForm() bool {
	ziele, ok := linkziele(Linkbeobachtung{
		QuellSet: l.QuellSet, Quellschluessel: l.Quellschluessel, Navigation: l.Navigation,
		ZielSet: l.ZielSet, Sammlung: true, Status: l.Status, Zielschluessel: l.Zielschluessel,
	})
	return ok && len(ziele) == len(l.Zielschluessel)
}
