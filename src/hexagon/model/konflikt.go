package model

import (
	"errors"
	"strconv"
)

// KonfliktUrsache ist die Ursache eines KonfliktFehler (SPEC-127 Nr. 10 h und 19 g).
type KonfliktUrsache string

// Konflikte betreffen bekannte Property-Werte, Entity-Typen oder beobachtete Navigationen.
const (
	KonfliktWert       KonfliktUrsache = "wert"
	KonfliktTyp        KonfliktUrsache = "typ"
	KonfliktNavigation KonfliktUrsache = "navigation"
)

// ErrKonflikt erkennt jeden KonfliktFehler über errors.Is.
var ErrKonflikt = errors.New("model: Konflikt zwischen zwei Beobachtungen")

// KonfliktFehler beendet den Import (SPEC-127 Nr. 10 h und 19 g). Er trägt die Kennungen
// der beiden Exchanges, das Set und den Property- oder Navigationsnamen. Bei einem Typkonflikt
// bleibt Property leer. Werte und Schlüssel sind von der Ausgabe ausgeschlossen.
type KonfliktFehler struct {
	Ursache   KonfliktUrsache
	EntitySet string
	Property  string
	Erste     string
	Zweite    string
}

// Error nennt den Code, die Ursache und die Namen; sie stehen in der Schreibweise von strconv.Quote
// dahinter, denn Namen und Kennungen sind Text der Aufzeichnung.
func (e *KonfliktFehler) Error() string {
	s := "ODR-E6101: Baseline-Import ungültig oder inkonsistent: konflikt " + string(e.Ursache) + " " + strconv.Quote(e.EntitySet)
	if e.Property != "" {
		s += " " + strconv.Quote(e.Property)
	}
	return s + " " + strconv.Quote(e.Erste) + " " + strconv.Quote(e.Zweite)
}

// Code liefert ODR-E6101.
func (*KonfliktFehler) Code() Code { return CodeE6101 }

// Unwrap macht ErrKonflikt und ErrDatenUngueltig erreichbar.
func (*KonfliktFehler) Unwrap() []error { return []error{ErrKonflikt, ErrDatenUngueltig} }
