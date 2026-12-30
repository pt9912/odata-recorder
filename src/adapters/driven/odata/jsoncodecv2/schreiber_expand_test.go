package jsoncodecv2_test

import (
	"context"
	"io"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

func TestSchreiberV2Erweiterung(t *testing.T) {
	basis := map[string]string{}
	for _, liste := range [][]model.Erweiterung{nil, {}, {{Name: "Kategorie", Set: "Produkte"}}, {{}}} {
		ueberStellen(t, "Erweiterungen", func(e *model.Entity) { e.Erweiterungen = liste }, len(liste) != 0, func(stelle, body string) {
			if liste == nil {
				basis[stelle] = body
			} else if basis[stelle] != body {
				t.Errorf("%s: %s, erwartet %s", stelle, body, basis[stelle])
			}
		})
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	a := gutEntity()
	a.Entity.Erweiterungen = []model.Erweiterung{{Name: "Kategorie", Set: "Produkte"}}
	scheitert(t, "Entity vor Abbruch", func(_ context.Context, w io.Writer) (model.Darstellung, error) {
		return schreiber().SchreibeEntity(ctx, w, testModell(), a)
	})
	for i := range gutCollection().Entities {
		c := gutCollection()
		c.Entities = append([]model.Entity{}, c.Entities...)
		c.Entities[i].Erweiterungen = a.Entity.Erweiterungen
		scheitert(t, "Collection vor Abbruch", func(_ context.Context, w io.Writer) (model.Darstellung, error) {
			return schreiber().SchreibeCollection(ctx, w, testModell(), c)
		})
	}
}
