package jsoncodec

import "github.com/pt9912/odata-recorder/src/hexagon/model"

// Die Navigationen des Modells legen die Ausgabereihenfolge fest (SPEC-266 Nr. 3).
func (s *sicht) erweiterungen(a *ausgabe, typ model.EntityType, liste []model.Erweiterung, wurzel string, f form, erstes *bool) error {
	if len(liste) == 0 {
		return nil
	}
	offen := make(map[string]model.Erweiterung, len(liste))
	for _, e := range liste {
		if _, doppelt := offen[e.Name]; doppelt || e.Name == "" {
			return ungueltig("Name der Erweiterung fehlt oder ist doppelt")
		}
		offen[e.Name] = e
	}
	for _, nav := range typ.NavigationProperties {
		e, ok := offen[nav.Name]
		if !ok {
			continue
		}
		delete(offen, nav.Name)
		if nav.Collection != e.Sammlung || !e.Sammlung && len(e.Entities) > 1 {
			return ungueltig("Art oder Anzahl der Erweiterung passt nicht zur Navigation")
		}
		ziel, err := neueSicht(s.m, e.Set)
		if err != nil {
			return err
		}
		if err := ziel.pruefeZiel(nav.Target); err != nil {
			return err
		}
		a.mitglied(erstes, nav.Name)
		if err := ziel.schreibeVerknuepfte(a, e, wurzel, f); err != nil {
			return err
		}
	}
	if len(offen) > 0 {
		return ungueltig("Navigation der Erweiterung unbekannt")
	}
	return nil
}

func (s *sicht) pruefeZiel(name string) error {
	besucht := map[string]bool{}
	for typ := s.set; ; {
		if typ.Name == name && name != "" {
			return nil
		}
		if besucht[typ.Name] || typ.BaseType == "" {
			return ungueltig("Set passt nicht zum Ziel der Navigation")
		}
		besucht[typ.Name] = true
		basis, ok := s.m.EntityType(typ.BaseType)
		if !ok {
			return ungueltig("Basistyp des Zielsets fehlt")
		}
		typ = basis
	}
}

func (s *sicht) schreibeVerknuepfte(a *ausgabe, e model.Erweiterung, wurzel string, f form) error {
	if e.Sammlung {
		a.roh("[")
	} else if len(e.Entities) == 0 {
		a.roh("null")
	}
	for i, kind := range e.Entities {
		if len(kind.Erweiterungen) > 0 {
			return ungueltig("Verschachtelte Erweiterung")
		}
		if i > 0 {
			a.roh(",")
		}
		if err := s.entity(a, kind, wurzel, e.Set, f, ""); err != nil {
			return err
		}
	}
	if e.Sammlung {
		a.roh("]")
	}
	return nil
}
