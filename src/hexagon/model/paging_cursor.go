package model

import (
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// CursorWert trägt Art und kanonischen Vergleichstext eines Key-Wertes (SPEC-177 Nr. 5).
type CursorWert struct {
	Art  WertArt
	Text string
}

// CursorPosition ist die vollständige Schlüsselposition einschließlich der letzten Textvergleichsstufe.
type CursorPosition struct {
	Werte      []CursorWert
	Schluessel string
}

// GueltigFuer prüft die Darstellbarkeit und genaue Typbindung der Position an die effektiven Keys (SPEC-177 Nr. 7 c).
func (p CursorPosition) GueltigFuer(typ EntityType) bool {
	if p.Schluessel == "" || !utf8.ValidString(p.Schluessel) || p.Werte == nil || len(p.Werte) != len(typ.Keys) {
		return false
	}
	for i, name := range typ.Keys {
		j := slices.IndexFunc(typ.Properties, func(prop Property) bool { return prop.Name == name })
		if j < 0 || !cursorWertGueltig(p.Werte[i], typ.Properties[j]) {
			return false
		}
	}
	return true
}

func cursorWertGueltig(w CursorWert, prop Property) bool {
	if !prop.Unterstuetzt() || string(w.Art) != strings.ToLower(strings.TrimPrefix(prop.EdmType, "Edm.")) {
		return false
	}
	if _, err := pruefeWert(Wert{Art: w.Art, Text: w.Text}); err != nil {
		return false
	}
	switch w.Art {
	case ArtString:
		return utf8.ValidString(w.Text) && !strings.ContainsRune(w.Text, 0)
	case ArtInt32:
		_, err := strconv.ParseInt(w.Text, 10, 32)
		return err == nil
	case ArtInt64:
		_, err := strconv.ParseInt(w.Text, 10, 64)
		return err == nil
	case ArtDate:
		t, err := time.Parse("2006-01-02", w.Text)
		return err == nil && zeitJahrGueltig(t)
	case ArtDateTimeOffset:
		return KanonischerZeitpunkt(w.Text)
	}
	return true
}

// cursorPosition gewinnt die Position vor der Projektion, wenn tatsächlich eine Folgeseite nötig ist.
func cursorPosition(typ EntityType, e Entity) (*CursorPosition, error) {
	p := CursorPosition{Werte: make([]CursorWert, len(typ.Keys)), Schluessel: e.Schluessel}
	for i, name := range typ.Keys {
		w, _ := wertVon(e, name)
		p.Werte[i] = CursorWert{Art: w.Art, Text: w.Text}
	}
	if !p.GueltigFuer(typ) {
		return nil, formFehler("Cursor-Position")
	}
	return &p, nil
}

// vergleicheCursor benutzt die Schlüsselordnung der Abfrage einschließlich des letzten Textvergleichs.
func vergleicheCursor(typ EntityType, e Entity, p *CursorPosition) (int, error) {
	for i, name := range typ.Keys {
		w, _ := wertVon(e, name)
		v := p.Werte[i]
		c, err := ordneSchluesselWerte(w, Wert{Art: v.Art, Text: v.Text}, v.Art == ArtGUID)
		if err != nil || c != 0 {
			return c, err
		}
	}
	return strings.Compare(e.Schluessel, p.Schluessel), nil
}

// FuehreCursorAus schneidet die Cursor-Seite aus den aktuellen geordneten Filtertreffern, vor der Projektion.
// Die Anzahl zählt alle Filtertreffer, die Folgeseite trägt die Position der letzten ausgegebenen Entity (SPEC-177 Nr. 5).
func FuehreCursorAus(typ EntityType, entities []Entity, opt Optionen, beobachtet func(string) bool, position *CursorPosition, groesse int) (Ergebnis, *CursorPosition, error) {
	geordnet, err := fuehreGeordnetAus(typ, entities, opt, beobachtet)
	if err != nil {
		return Ergebnis{}, nil, err
	}
	if groesse < 1 || position != nil && !position.GueltigFuer(typ) {
		return Ergebnis{}, nil, formFehler("Cursor-Position oder Seitengröße")
	}
	rest := geordnet
	if position != nil {
		for i, e := range geordnet {
			c, err := vergleicheCursor(typ, e, position)
			if err != nil {
				return Ergebnis{}, nil, err
			}
			if c > 0 {
				rest = geordnet[i:]
				break
			}
			rest = geordnet[i+1:]
		}
	}
	var folge *CursorPosition
	if len(rest) > groesse {
		rest = rest[:groesse]
		folge, err = cursorPosition(typ, rest[len(rest)-1])
		if err != nil {
			return Ergebnis{}, nil, err
		}
	}
	return Ergebnis{Entities: projiziere(rest, opt.Select), Anzahl: len(geordnet)}, folge, nil
}
