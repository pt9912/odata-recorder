package baselineimport

import (
	"strings"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// linknavigationen bindet die Namen in Query-Reihenfolge (SPEC-127 Nr. 19 j,
// SPEC-264 Nr. 3 a).
func linknavigationen(m model.ServiceModel, auswahl linkauswahl) []model.Linknavigation {
	set, _ := m.EntitySet(auswahl.set)
	typ, _ := m.EntityType(set.EntityType)
	bindungen := map[string][]string{}
	for _, b := range m.NavigationBindings() {
		if b.Set == set.Name {
			bindungen[b.Path] = append(bindungen[b.Path], b.Target[strings.LastIndex(b.Target, "/")+1:])
		}
	}
	var out []model.Linknavigation
	for _, name := range auswahl.namen {
		ziel := bindungen[name]
		if len(ziel) != 1 {
			continue
		}
		for _, nav := range typ.NavigationProperties {
			if nav.Name == name && !nav.ReferenzbedingungDeklariert && linkZieltypPasst(m, ziel[0], nav.Target) {
				out = append(out, model.Linknavigation{Name: name, ZielSet: ziel[0], Sammlung: nav.Collection})
				break
			}
		}
	}
	return out
}

func linkZieltypPasst(m model.ServiceModel, set, basis string) bool {
	ziel, ok := m.EntitySet(set)
	if !ok {
		return false
	}
	besucht := map[string]bool{}
	for t, ok := m.EntityType(ziel.EntityType); ok && !besucht[t.Name]; t, ok = m.EntityType(t.BaseType) {
		if t.Name == basis {
			return true
		}
		besucht[t.Name] = true
	}
	return false
}
