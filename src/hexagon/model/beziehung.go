package model

import (
	"slices"
	"strings"
)

// Beziehung nennt die Datenbasis einer Navigation aus dem Metadatenmodell (SPEC-264 Nr. 3/4).
type Beziehung struct {
	Name     string
	ZielSet  string
	Sammlung bool
	Paare    []BeziehungsPaar
}

// BeziehungsPaar vergleicht eine Property der Quelle mit einer Property des Ziels.
type BeziehungsPaar struct {
	Quelle string
	Ziel   string
}

// Beziehungen bestimmt die Beziehung je Element eines geprüften Expand-Knotens.
// Die Vorbedingungen werden für den ganzen Knoten vor jeder Beziehung geprüft
// (SPEC-264 Nr. 4). Jede Paarliste gehört dem Aufrufer.
func Beziehungen(m ServiceModel, entitySet string, o *ExpandOption) ([]Beziehung, error) {
	set, ok := m.EntitySet(entitySet)
	if !ok {
		return nil, ErrUngueltig
	}
	typ, ok := m.EntityType(set.EntityType)
	if !ok || PruefeExpand(typ, o) != nil {
		return nil, ErrUngueltig
	}
	bindings := m.NavigationBindings()
	out := make([]Beziehung, 0, len(o.Elemente))
	for _, e := range o.Elemente {
		n := navigationVon(typ, e.Name)
		b, ok := beziehung(m, bindings, entitySet, typ, n)
		if !ok {
			return nil, &ExpandFehler{Ursache: ExpandNavigationNichtUnterstuetzt}
		}
		out = append(out, b)
	}
	return out, nil
}

func navigationVon(t EntityType, name string) NavigationProperty {
	for _, n := range t.NavigationProperties {
		if n.Name == name {
			return n
		}
	}
	return NavigationProperty{}
}

func beziehung(m ServiceModel, bindings []NavigationBinding, set string, t EntityType, n NavigationProperty) (Beziehung, bool) {
	ziel, ok := beziehungsZiel(m, bindings, set, n)
	if !ok {
		return Beziehung{}, false
	}
	zieltyp, ok := m.EntityType(n.Target)
	if !ok {
		return Beziehung{}, false
	}
	bedingungen, keys := n.Bedingungen, zieltyp.Keys
	if n.Collection {
		p, ok := beziehungsPartner(m, bindings, set, ziel, t, zieltyp, n)
		if !ok {
			return Beziehung{}, false
		}
		bedingungen, keys = p.Bedingungen, t.Keys
	}
	paare, ok := beziehungsPaare(t, zieltyp, bedingungen, keys, n.Collection)
	return Beziehung{Name: n.Name, ZielSet: ziel, Sammlung: n.Collection, Paare: paare}, ok
}

// bindungsZiel ist der Teil der Zielangabe hinter dem letzten Schrägstrich.
func bindungsZiel(target string) string { return target[strings.LastIndexByte(target, '/')+1:] }

func beziehungsZiel(m ServiceModel, bindings []NavigationBinding, set string, n NavigationProperty) (string, bool) {
	var name string
	anzahl := 0
	for _, b := range bindings {
		if b.Set == set && b.Path == n.Name {
			anzahl++
			name = bindungsZiel(b.Target)
		}
	}
	if anzahl != 1 {
		return "", false
	}
	ziel, ok := m.EntitySet(name)
	if !ok {
		return "", false
	}
	typ, ok := m.EntityType(ziel.EntityType)
	return name, ok && beziehungsTyp(m, typ, n.Target)
}

// beziehungsTyp prüft Gleichheit oder die Basistypkette, jeden Typ höchstens einmal.
func beziehungsTyp(m ServiceModel, t EntityType, basis string) bool {
	gesehen := map[string]bool{}
	for !gesehen[t.Name] {
		if t.Name == basis {
			return true
		}
		gesehen[t.Name] = true
		if t.BaseType == "" {
			return false
		}
		var ok bool
		t, ok = m.EntityType(t.BaseType)
		if !ok {
			return false
		}
	}
	return false
}

func beziehungsPartner(m ServiceModel, bindings []NavigationBinding, set, ziel string, typ, zieltyp EntityType, n NavigationProperty) (NavigationProperty, bool) {
	if n.Partner == "" || strings.Contains(n.Partner, "/") {
		return NavigationProperty{}, false
	}
	p := navigationVon(zieltyp, n.Partner)
	if p.Name == "" || p.Collection || !beziehungsTyp(m, typ, p.Target) {
		return NavigationProperty{}, false
	}
	for _, b := range bindings {
		if b.Set == ziel && b.Path == p.Name && bindungsZiel(b.Target) != set {
			return NavigationProperty{}, false
		}
	}
	return p, true
}

func beziehungsPaare(typ, zieltyp EntityType, bedingungen []Referenzbedingung, keys []string, sammlung bool) ([]BeziehungsPaar, bool) {
	if len(bedingungen) == 0 || len(bedingungen) != len(keys) {
		return nil, false
	}
	paare := make([]BeziehungsPaar, 0, len(bedingungen))
	gesehen := map[string]bool{}
	for _, b := range bedingungen {
		q, z, key := b.Property, b.ReferencedProperty, b.ReferencedProperty
		if sammlung {
			q, z = z, q
		}
		if gesehen[key] || !slices.Contains(keys, key) || !beziehungsProperties(typ, zieltyp, q, z) {
			return nil, false
		}
		gesehen[key] = true
		paare = append(paare, BeziehungsPaar{Quelle: q, Ziel: z})
	}
	return paare, true
}

func beziehungsProperties(typ, zieltyp EntityType, quelle, ziel string) bool {
	q := slices.IndexFunc(typ.Properties, func(p Property) bool { return p.Name == quelle })
	z := slices.IndexFunc(zieltyp.Properties, func(p Property) bool { return p.Name == ziel })
	return q >= 0 && z >= 0 && typ.Properties[q].Unterstuetzt() && zieltyp.Properties[z].Unterstuetzt() && typ.Properties[q].EdmType == zieltyp.Properties[z].EdmType
}
