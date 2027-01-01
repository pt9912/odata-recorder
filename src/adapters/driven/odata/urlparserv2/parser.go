// Package urlparserv2 liest Pfad und Query einer OData-V2-URL in den Query-AST des Modells (SPEC-173, mit SPEC-160 bis SPEC-162).
// Er ist der Driven Adapter des Ports outbound.URLCodec für die Version 2.0 (ADR-0011), kennt das Modell des Dienstes nicht und
// nutzt allein die Standardbibliothek, das Modell und die Ports; kein Paket der Version 4 wird importiert.
package urlparserv2

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// Die Grenzen des Lesers (SPEC-173 Nr. 1 und 10 e mit SPEC-160 Nr. 6); jede Zahl ist erlaubt, die nächste der Verstoß.
const (
	maxPfad          = 2048
	maxQuery         = 32768
	maxPfadSegmente  = 16
	maxQuerySegmente = 64
	maxTeile         = 16
	maxLiteral       = 512
	maxName          = 128
	maxSelect        = 256
	maxOrderBy       = 32
)

// FilterLeser liest den dekodierten Wert von `$filter` (SPEC-160 Nr. 8 mit SPEC-173 Nr. 1). Er muss zustandslos und nebenläufig
// aufrufbar sein.
type FilterLeser interface {
	LeseFilter(text string) (model.FilterAusdruck, error)
}

// Option konfiguriert New.
type Option func(*Parser)

// WithFilter hängt einen FilterLeser ein; die letzte Option gilt, nil ist kein Leser.
func WithFilter(l FilterLeser) Option {
	return func(p *Parser) { p.filter = l }
}

// WithPlusLeerzeichen setzt die Lesart von `+` im Wert einer Option (SPEC-173 Nr. 8): true ist Leerzeichen, false wörtlich; die
// letzte Option gilt, ohne Option ist die Lesart wörtlich.
func WithPlusLeerzeichen(an bool) Option {
	return func(p *Parser) { p.plusLeerzeichen = an }
}

// WithBlaettern schaltet das Lesen von `$skiptoken`, `paging` und `customPageSize` ein (SPEC-173 Nr. 11, SPEC-177 Nr. 1); ohne
// sie ist `$skiptoken` die Kompatibilitätsursache `option`, und `paging` und `customPageSize` stehen in `Sonstige`.
func WithBlaettern() Option {
	return func(p *Parser) { p.blaettern = true }
}

// WithZeit aktiviert die drei V2-Zeitoptionen nach SPEC-178 Nr. 1.
func WithZeit() Option {
	return func(p *Parser) { p.zeit = true }
}

// WithFremdoptionen weist unbekannte herstellerspezifische Namen im V2-Mock ab (SPEC-173 Nr. 11).
// Die Zeit- und Blätternamen behalten ihre eigene Einhängung.
func WithFremdoptionen() Option {
	return func(p *Parser) { p.fremdoptionen = true }
}

// Parser setzt outbound.URLCodec um. Nach New hat er keinen veränderlichen Zustand (SPEC-160 Nr. 7).
type Parser struct {
	fremdoptionen   bool
	zeit            bool
	filter          FilterLeser
	plusLeerzeichen bool
	blaettern       bool
}

// New bildet einen Parser; ohne WithFilter ist `$filter` die Kompatibilitätsursache `filter`.
func New(opts ...Option) *Parser {
	p := &Parser{}
	for _, o := range opts {
		o(p)
	}
	return p
}

// lauf ist der Zustand eines Aufrufs: der erste Kompatibilitätsfehler, der das Lesen nicht beendet.
type lauf struct {
	formatJSON bool
	p          *Parser
	erstes     *model.KompatFehler
}

func fehler(u model.URLUrsache, ort string) *model.URLFehler {
	return &model.URLFehler{Ursache: u, Ort: ort}
}

func (l *lauf) kompat(u model.KompatUrsache, ort string) {
	if l.erstes == nil {
		l.erstes = &model.KompatFehler{Ursache: u, Ort: ort}
	}
}

func ortNr(praefix string, n int) string { return praefix + "/" + strconv.Itoa(n) }

// ParseURL liest pfad und rawQuery (SPEC-173 Nr. 1 und 6): zuerst die Form der Argumente, dann die Gesamtform, dann der Pfad
// vor der Query; ein Verstoß der Klasse `ungueltig` beendet das Lesen, ein Kompatibilitätsfehler nicht.
func (p *Parser) ParseURL(pfad, rawQuery string) (model.ODataURL, error) {
	if err := pruefeArgumente(pfad, rawQuery); err != nil {
		return model.ODataURL{}, err
	}
	segs, f := p.gesamtform(pfad, rawQuery)
	if f != nil {
		return model.ODataURL{}, f
	}
	l := &lauf{p: p}
	var u model.ODataURL
	if err := l.lesePfad(pfad, &u.Ressource); err != nil {
		return model.ODataURL{}, err
	}
	if err := l.leseQuery(segs, &u.Optionen, &u.Blaettern, &u.Zeit); err != nil {
		return model.ODataURL{}, err
	}
	if l.erstes != nil {
		return model.ODataURL{}, l.erstes
	}
	u.FormatJSON = l.formatJSON && istSchluesselpfad(u.Ressource)
	return u, nil
}

func istSchluesselpfad(r model.Ressource) bool {
	return r.Art == model.RessourceEntity && r.EntitySet == "Entity" && len(r.Schluessel) == 1 &&
		r.Schluessel[0].Name == "" && r.Schluessel[0].Literal.Art == model.LiteralZeichenkette
}

// pruefeArgumente prüft die Form der Argumente (SPEC-160 Nr. 1); ein Verstoß ist ein Programmfehler des Aufrufers.
func pruefeArgumente(pfad, rawQuery string) error {
	if pfad == "" || pfad[0] != '/' {
		return fmt.Errorf("%w: urlparserv2: pfad ohne führenden Schrägstrich", model.ErrUngueltig)
	}
	for i := range len(pfad) {
		if c := pfad[i]; steuerzeichen(c) || c == '?' || c == '#' {
			return fmt.Errorf("%w: urlparserv2: pfad mit rohem Steuerzeichen, ? oder #", model.ErrUngueltig)
		}
	}
	for i := range len(rawQuery) {
		if steuerzeichen(rawQuery[i]) {
			return fmt.Errorf("%w: urlparserv2: rawQuery mit rohem Steuerzeichen", model.ErrUngueltig)
		}
	}
	return nil
}

func steuerzeichen(c byte) bool { return c < 0x20 || c == 0x7f }

// gesamtform prüft Stufe 0 der Rangfolge (SPEC-160 Nr. 5) und liefert die Segmente der Query.
func (p *Parser) gesamtform(pfad, rawQuery string) ([]model.QuerySegment, *model.URLFehler) {
	if len(pfad) > maxPfad {
		return nil, fehler(model.URLZuLang, "pfad")
	}
	queryLaenge, zusatzsegment := p.queryBudget(rawQuery)
	switch {
	case queryLaenge > maxQuery:
		return nil, fehler(model.URLZuLang, "query")
	case strings.Count(pfad, "/") > maxPfadSegmente:
		return nil, fehler(model.URLZuViele, "pfad")
	}
	segs := model.QuerySegmente(rawQuery)
	if len(segs)-zusatzsegment > maxQuerySegmente {
		return nil, fehler(model.URLZuViele, "query")
	}
	return segs, nil
}
