package model

import (
	"cmp"
	"slices"
	"unicode/utf8"
)

// Linkstatus bezeichnet den Kenntnisstand eines beobachteten Navigationsmitglieds (SPEC-127 Nr. 19).
type Linkstatus string

const (
	// LinkPartial belegt beobachtete Ziele bei offener Zielmenge.
	LinkPartial Linkstatus = "partial"

	// LinkComplete belegt die vollständige Zielmenge.
	LinkComplete Linkstatus = "complete"
)

// Linkbelegseite bezeichnet eine gelesene Seite in der Quell-Session.
type Linkbelegseite struct {
	SessionID  string
	ExchangeID string
	SequenceNo int
}

// Linkbeobachtung trägt die normalisierten Endpunkte eines konkreten Navigationsmitglieds.
// ExchangeID bezeichnet dessen Seite, Provenienz die tragenden Seiten (SPEC-127 Nr. 19 l).
type Linkbeobachtung struct {
	QuellSet        string
	Quellschluessel string
	Navigation      string
	ZielSet         string
	Sammlung        bool
	Status          Linkstatus
	Zielschluessel  []string
	ExchangeID      string
	Provenienz      []Linkbelegseite
}

// Linknachweis enthält den Kenntnisstand einer gerichteten Navigation mit seinen Belegen (SPEC-127 Nr. 19 h und l).
type Linknachweis struct {
	QuellSet        string
	Quellschluessel string
	Navigation      string
	ZielSet         string
	Status          Linkstatus
	Zielschluessel  []string
	Provenienz      []Linkbelegseite
}

// Linknachweise führt die Beobachtungen eines Imports sequenziell zusammen. Sein Nullwert ist leer.
type Linknachweise struct {
	eintraege map[linkidentitaet]*linkeintrag
	session   string
	kennungen map[int]string
	sequenzen map[string]int
}

type linkidentitaet struct {
	set        string
	schluessel string
	navigation string
}

// linkzeuge hält den ersten positiven Beleg eines Ziels oder den ersten vollständigen Befund. Rang 0 heißt fehlend.
type linkzeuge struct {
	rang       int
	exchangeID string
}

type linkeintrag struct {
	zielSet   string
	sammlung  bool
	rang      int
	abschluss linkzeuge
	ziele     map[string]linkzeuge
	belege    map[int]Linkbelegseite
}

// Beobachte prüft die Repräsentation und den fachlichen Widerspruch vor jeder Änderung des Nachweises.
func (l *Linknachweise) Beobachte(b Linkbeobachtung) error {
	id := linkidentitaet{set: b.QuellSet, schluessel: b.Quellschluessel, navigation: b.Navigation}
	alt := l.eintraege[id]
	ziele, gueltig := linkziele(b)
	if !gueltig || !l.gueltigeLinkbelege(b) || alt != nil && (alt.zielSet != b.ZielSet || alt.sammlung != b.Sammlung) {
		return ErrUngueltig
	}
	if alt != nil {
		if zeuge := alt.widerspruch(ziele, b.Status); zeuge.rang != 0 {
			return &KonfliktFehler{
				Ursache: KonfliktNavigation, EntitySet: b.QuellSet, Property: b.Navigation,
				Erste: zeuge.exchangeID, Zweite: b.ExchangeID,
			}
		}
	}
	l.uebernehmeLinkbeobachtung(id, b, ziele, alt)
	return nil
}

func linkziele(b Linkbeobachtung) (map[string]struct{}, bool) {
	for _, text := range []string{b.QuellSet, b.Quellschluessel, b.Navigation, b.ZielSet} {
		if text == "" || !utf8.ValidString(text) {
			return nil, false
		}
	}
	if b.Status != LinkPartial && b.Status != LinkComplete {
		return nil, false
	}
	ziele := make(map[string]struct{}, len(b.Zielschluessel))
	for _, ziel := range b.Zielschluessel {
		if ziel == "" || !utf8.ValidString(ziel) {
			return nil, false
		}
		ziele[ziel] = struct{}{}
	}
	return ziele, b.Sammlung || len(ziele) <= 1
}

func (l *Linknachweise) gueltigeLinkbelege(b Linkbeobachtung) bool {
	if len(b.Provenienz) == 0 {
		return false
	}
	session := b.Provenienz[0].SessionID
	if session == "" || !utf8.ValidString(session) || l.session != "" && session != l.session {
		return false
	}
	kennungen := make(map[int]string, len(b.Provenienz))
	sequenzen := make(map[string]int, len(b.Provenienz))
	for _, seite := range b.Provenienz {
		if seite.SessionID != session || seite.ExchangeID == "" || !utf8.ValidString(seite.ExchangeID) || seite.SequenceNo <= 0 {
			return false
		}
		if b.Status == LinkPartial && seite.ExchangeID != b.ExchangeID {
			return false
		}
		if !passtLinkbeleg(seite, kennungen, sequenzen) || !passtLinkbeleg(seite, l.kennungen, l.sequenzen) {
			return false
		}
		kennungen[seite.SequenceNo] = seite.ExchangeID
		sequenzen[seite.ExchangeID] = seite.SequenceNo
	}
	return sequenzen[b.ExchangeID] != 0
}

func passtLinkbeleg(seite Linkbelegseite, kennungen map[int]string, sequenzen map[string]int) bool {
	kennung := kennungen[seite.SequenceNo]
	sequenz := sequenzen[seite.ExchangeID]
	return (kennung == "" || kennung == seite.ExchangeID) && (sequenz == 0 || sequenz == seite.SequenceNo)
}

// widerspruch vergleicht neue Ziele mit dem Abschluss und fehlende Ziele mit ihren ersten positiven Belegen.
func (a *linkeintrag) widerspruch(ziele map[string]struct{}, status Linkstatus) linkzeuge {
	var frueh linkzeuge
	if status == LinkComplete {
		for ziel, zeuge := range a.ziele {
			if _, vorhanden := ziele[ziel]; !vorhanden {
				frueh = ersterLinkzeuge(frueh, zeuge)
			}
		}
	}
	for ziel := range ziele {
		if _, vorhanden := a.ziele[ziel]; vorhanden {
			continue
		}
		frueh = ersterLinkzeuge(frueh, a.abschluss)
		if !a.sammlung {
			for _, zeuge := range a.ziele {
				frueh = ersterLinkzeuge(frueh, zeuge)
			}
		}
		break
	}
	return frueh
}

func ersterLinkzeuge(a, b linkzeuge) linkzeuge {
	if b.rang != 0 && (a.rang == 0 || b.rang < a.rang) {
		return b
	}
	return a
}

func (l *Linknachweise) uebernehmeLinkbeobachtung(id linkidentitaet, b Linkbeobachtung, ziele map[string]struct{}, a *linkeintrag) {
	if l.eintraege == nil {
		l.eintraege = make(map[linkidentitaet]*linkeintrag)
		l.kennungen = make(map[int]string)
		l.sequenzen = make(map[string]int)
		l.session = b.Provenienz[0].SessionID
	}
	if a == nil {
		a = &linkeintrag{
			zielSet: b.ZielSet, sammlung: b.Sammlung,
			ziele: make(map[string]linkzeuge), belege: make(map[int]Linkbelegseite),
		}
		l.eintraege[id] = a
	}
	a.rang++
	zeuge := linkzeuge{rang: a.rang, exchangeID: b.ExchangeID}
	if b.Status == LinkComplete && a.abschluss.rang == 0 {
		a.abschluss = zeuge
	}
	for ziel := range ziele {
		if _, vorhanden := a.ziele[ziel]; !vorhanden {
			a.ziele[ziel] = zeuge
		}
	}
	for _, seite := range b.Provenienz {
		a.belege[seite.SequenceNo] = seite
		l.kennungen[seite.SequenceNo] = seite.ExchangeID
		l.sequenzen[seite.ExchangeID] = seite.SequenceNo
	}
}

// Eintraege gibt eigene Listen in Bytefolge der Identitäten und Ziele und in Sequenzfolge der Belegseiten aus.
func (l Linknachweise) Eintraege() []Linknachweis {
	eintraege := make([]Linknachweis, 0, len(l.eintraege))
	for id, a := range l.eintraege {
		eintraege = append(eintraege, a.nachweis(id))
	}
	slices.SortFunc(eintraege, func(a, b Linknachweis) int {
		if c := cmp.Compare(a.QuellSet, b.QuellSet); c != 0 {
			return c
		}
		if c := cmp.Compare(a.Quellschluessel, b.Quellschluessel); c != 0 {
			return c
		}
		return cmp.Compare(a.Navigation, b.Navigation)
	})
	return eintraege
}

func (a *linkeintrag) nachweis(id linkidentitaet) Linknachweis {
	ergebnis := Linknachweis{
		QuellSet: id.set, Quellschluessel: id.schluessel, Navigation: id.navigation, ZielSet: a.zielSet, Status: LinkPartial,
		Zielschluessel: make([]string, 0, len(a.ziele)), Provenienz: make([]Linkbelegseite, 0, len(a.belege)),
	}
	if a.abschluss.rang != 0 {
		ergebnis.Status = LinkComplete
	}
	for ziel := range a.ziele {
		ergebnis.Zielschluessel = append(ergebnis.Zielschluessel, ziel)
	}
	for _, seite := range a.belege {
		ergebnis.Provenienz = append(ergebnis.Provenienz, seite)
	}
	slices.Sort(ergebnis.Zielschluessel)
	slices.SortFunc(ergebnis.Provenienz, func(a, b Linkbelegseite) int {
		return cmp.Compare(a.SequenceNo, b.SequenceNo)
	})
	return ergebnis
}
