package csdlv2

import (
	"bytes"
	"context"
	"encoding/xml"
	"io"
	"strings"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
)

// Teilmenge validiert die vollständige Eingabe vor der Namensauflösung (SPEC-171 Nr. 11).
func (*Leser) Teilmenge(ctx context.Context, src io.Reader, grenze int64, namen []string) ([]byte, error) {
	if ctx == nil || src == nil || grenze < 1 || len(namen) == 0 {
		return nil, model.ErrUngueltig
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	l := neuerLauf(ctx, src, grenze)
	if err := l.lies(); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if _, _, err := l.loese(); err != nil {
		return nil, err
	}
	for _, name := range namen {
		for _, teil := range strings.Split(name, ".") {
			if !einfacherName(teil) {
				return nil, model.ErrUngueltig
			}
		}
	}
	p, err := indexiere(&l.d, l.st.alles)
	if err != nil {
		return nil, err
	}
	start, err := p.waehle(namen)
	if err != nil {
		return nil, err
	}
	p.verknuepfe()
	markieren(start)
	return p.ausgabe(l.st.alles), nil
}

// Ein Abschnitt belegt den halboffenen Bereich einer Deklaration im geprüften Dokument.
// Bei SAP-Attributen gehört die Schreibweise einschließlich der Escapes zur Antwort.
type abschnitt struct {
	von, bis int64
	art      art
	name     string
	eltern   *abschnitt
	refs     []verweis
	ziele    []string
	verweise []*abschnitt
	behalten bool
}

type verweis struct {
	wert        string
	assoziation bool
}

type projektion struct {
	d             *dokument
	folge         []*abschnitt
	typen         map[string]*abschnitt
	assoziationen map[string]*abschnitt
	sets          map[string]*abschnitt
	aliase        map[string]*abschnitt
	aktuell       *abschnitt
}

// indexiere liest die Bytegrenzen der Deklarationen aus demselben UTF-8-Strom wie der Leser.
// Die vollständige Strukturprüfung und Auflösung gehen der Auswahl voraus.
func indexiere(d *dokument, roh []byte) (*projektion, error) {
	p := &projektion{
		d: d, typen: map[string]*abschnitt{}, assoziationen: map[string]*abschnitt{},
		sets: map[string]*abschnitt{}, aliase: map[string]*abschnitt{},
	}
	dec := xml.NewDecoder(bytes.NewReader(roh))
	var tiefe, ebene int
	for {
		von := dec.InputOffset()
		token, err := dec.Token()
		if err == io.EOF {
			return p, nil
		}
		if err != nil {
			return nil, tokenFehler(err)
		}
		switch e := token.(type) {
		case xml.StartElement:
			tiefe++
			if tiefe == ebene+1 && p.hatDeklarationen() {
				p.beginn(e, von)
				ebene++
			}
			if istEdm(e.Name.Space) {
				p.referenz(e)
			}
		case xml.EndElement:
			if tiefe == ebene {
				p.aktuell.bis = dec.InputOffset()
				p.aktuell = p.aktuell.eltern
				ebene--
			}
			tiefe--
		}
	}
}

func (p *projektion) hatDeklarationen() bool {
	if p.aktuell == nil {
		return true
	}
	switch p.aktuell.art {
	case kEdmx, kDataServices, kSchema, kContainer:
		return true
	}
	return false
}

func (p *projektion) beginn(e xml.StartElement, von int64) {
	a := &abschnitt{eltern: p.aktuell, von: von, art: kEdmx}
	p.folge = append(p.folge, a)
	p.aktuell = a
	if a.eltern == nil {
		return
	}
	a.art, _ = ausgewertet(a.eltern.art, e.Name)
	a.name, _ = attr(e, "Name")
	switch a.art {
	case kSchema:
		a.name, _ = attr(e, "Namespace")
		if alias, ok := attr(e, "Alias"); ok {
			p.aliase[alias] = a
		}
	case kEntityType:
		p.deklariereTyp(a, e)
	case kAssoc:
		a.name = a.eltern.name + "." + a.name
		p.assoziationen[a.name] = a
	case kSet:
		p.sets[a.name] = a
	case 0:
		if a.eltern.art == kSchema && istEdm(e.Name.Space) && e.Name.Local == "ComplexType" {
			p.deklariereTyp(a, e)
		}
	}
}

// Nur die Deklaration unter Schema liefert die Basiskante, auch für komplexe Typen (SPEC-171 Nr. 11 b).
func (p *projektion) deklariereTyp(a *abschnitt, e xml.StartElement) {
	a.name = a.eltern.name + "." + a.name
	p.typen[a.name] = a
	a.typRef(e, "BaseType")
}

func (p *projektion) referenz(e xml.StartElement) {
	a := p.aktuell
	switch {
	case (a.art == kEntityType || a.art == 0) && e.Name.Local == "Property":
		a.typRef(e, "Type")
	case a.art == kEntityType && e.Name.Local == "NavigationProperty":
		a.typRef(e, "Relationship")
	case a.art == kAssoc && e.Name.Local == "End":
		a.typRef(e, "Type")
	case a.art == kSet && e.Name.Local == "EntitySet":
		a.typRef(e, "EntityType")
	case a.art == kAssocSet:
		a.assoziationsZiel(e)
	}
}

func (a *abschnitt) assoziationsZiel(e xml.StartElement) {
	switch e.Name.Local {
	case "AssociationSet":
		a.typRef(e, "Association")
	case "End":
		name, _ := attr(e, "EntitySet")
		a.ziele = append(a.ziele, name)
	}
}

func (a *abschnitt) typRef(e xml.StartElement, feld string) {
	if wert, ok := attr(e, feld); ok && !strings.HasPrefix(wert, "Edm.") {
		a.refs = append(a.refs, verweis{wert: wert, assoziation: feld == "Association" || feld == "Relationship"})
	}
}

func (p *projektion) verknuepfe() {
	for _, a := range p.folge {
		for _, ref := range a.refs {
			p.verbinde(a, ref)
		}
		for _, name := range a.ziele {
			a.verweise = append(a.verweise, p.sets[name])
		}
	}
}

// Typen und ihre Sets sowie Assoziationen und ihre Mengen gehören jeweils zusammen.
func (p *projektion) verbinde(a *abschnitt, ref verweis) {
	q, ok := p.d.qualify(ref.wert)
	if !ok {
		return
	}
	ziel := p.typen[q]
	if ref.assoziation {
		ziel = p.assoziationen[q]
	}
	if ziel == nil {
		return
	}
	a.verweise = append(a.verweise, ziel, p.aliase[ref.wert[:strings.LastIndexByte(ref.wert, '.')]])
	if a.art == kSet || a.art == kAssocSet {
		ziel.verweise = append(ziel.verweise, a)
	}
}

func (p *projektion) waehle(namen []string) ([]*abschnitt, error) {
	einfach := map[string]*abschnitt{}
	for _, typ := range p.d.typen {
		if _, ok := einfach[typ.name]; ok {
			einfach[typ.name] = nil
		} else {
			einfach[typ.name] = p.typen[typ.qn]
		}
	}
	var start []*abschnitt
	for _, name := range namen {
		a := einfach[name]
		if strings.Contains(name, ".") {
			a = p.typen[name]
		}
		if a == nil || a.art != kEntityType {
			return nil, outbound.ErrNichtGefunden
		}
		start = append(start, a)
	}
	return start, nil
}

// markieren folgt jeder Kante einmal. Der Rückweg zu den Eltern hält Schema und Container.
func markieren(starts []*abschnitt) {
	for len(starts) > 0 {
		a := starts[0]
		starts = starts[1:]
		if a == nil || a.behalten {
			continue
		}
		a.behalten = true
		starts = append(starts, a.eltern)
		starts = append(starts, a.verweise...)
	}
}

func (p *projektion) ausgabe(roh []byte) []byte {
	ausgabe := make([]byte, 0, len(roh))
	var ab int64
	for _, a := range p.folge {
		if !a.behalten && a.von >= ab {
			ausgabe = append(ausgabe, roh[ab:a.von]...)
			ab = a.bis
		}
	}
	return append(ausgabe, roh[ab:]...)
}
