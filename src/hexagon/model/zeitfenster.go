package model

import "time"

// Gestaffelt erkennt die beiden wirksamen Zeitgrenzen nach SPEC-178 Nr. 2.
func (typ EntityType) Gestaffelt() bool {
	var start, ende bool
	for _, p := range typ.Properties {
		if p.EdmType != "Edm.Date" && (p.EdmType != "Edm.DateTimeOffset" || p.VersatzErhalten) {
			continue
		}
		switch p.Name {
		case "startDate":
			start = true
		case "endDate":
			ende = true
		}
	}
	return start && ende
}

// Angegeben erfasst auch ein alleinstehendes toDate.
func (z ZeitOptionen) Angegeben() bool {
	return z.AsOfDate.Gesetzt || z.FromDate.Gesetzt || z.ToDate.Gesetzt
}

// Schneidet vergleicht validierte UTC-Kalendertage. Die leere Grenze ist offen.
// Bei toDate allein zählt ausschließlich der Beginn der Scheibe (SPEC-178 Nr. 3).
func (z ZeitOptionen) Schneidet(start, ende, heute string) bool {
	von, bis := heute, heute
	switch {
	case z.AsOfDate.Gesetzt:
		von, bis = z.AsOfDate.Text, z.AsOfDate.Text
	case z.FromDate.Gesetzt:
		von, bis = z.FromDate.Text, z.FromDate.Text
		if z.ToDate.Gesetzt {
			bis = z.ToDate.Text
		}
	case z.ToDate.Gesetzt:
		return start == "" || start <= z.ToDate.Text
	}
	return (start == "" || start <= bis) && (ende == "" || ende >= von)
}

// Kalendertag liefert den UTC-Tag eines konkreten Werts oder die offene Grenze.
func Kalendertag(w Wert, edm string) (string, error) {
	if w.Art == ArtNull {
		return "", nil
	}
	if edm == "Edm.Date" && w.Art == ArtDate {
		tag, err := time.Parse(time.DateOnly, w.Text)
		if err == nil && tag.Year() > 0 {
			return w.Text, nil
		}
	}
	if edm == "Edm.DateTimeOffset" && w.Art == ArtDateTimeOffset && KanonischerZeitpunkt(w.Text) {
		return w.Text[:len(time.DateOnly)], nil
	}
	return "", ErrUngueltig
}
