package outboundtest

import (
	"context"
	"reflect"
	"slices"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
)

// RunLinkVertrag prüft SPEC-108 Nr. 9 direkt und über InTransaktion.
func RunLinkVertrag(t *testing.T, neu Neu) {
	t.Run("Bestand", func(t *testing.T) { linkBestand(t, neu) })
	t.Run("Setze", func(t *testing.T) { linkSetze(t, neu) })
	t.Run("Loese", func(t *testing.T) { linkLoese(t, neu) })
	t.Run("Rang", func(t *testing.T) { linkRang(t, neu) })
	t.Run("Tombstone", func(t *testing.T) { linkTombstone(t, neu) })
}

func linkBasis(t *testing.T, neu Neu) Verbindung {
	t.Helper()
	v := entityBasis(t, neu)
	for _, id := range []string{"w", "w2"} {
		for _, set := range []string{"P", "PP"} {
			for _, k := range []string{"1", "10", "2", "3"} {
				ok(t, v.Entities.Put(context.Background(), entity(id, set, k)))
			}
		}
	}
	return v
}

func befund(q, nav string, status model.Linkstatus, ziele ...string) model.Linkzustand {
	return model.Linkzustand{QuellSet: "P", Quellschluessel: q, Navigation: nav,
		ZielSet: "P", Status: status, Zielschluessel: ziele}
}

func pruefeLinks(t *testing.T, v Verbindung, id string, soll ...model.Linkzustand) {
	t.Helper()
	ctx := context.Background()
	es, links, err := v.Links.ListMitLinks(ctx, id)
	ok(t, err)
	e, err := v.Entities.List(ctx, id)
	ok(t, err)
	if es == nil || links == nil || !reflect.DeepEqual(es, e) || !slices.EqualFunc(links, soll, func(a, b model.Linkzustand) bool {
		return reflect.DeepEqual(a, b)
	}) {
		t.Fatalf("%s: Entities %+v statt %+v, Links %+v statt %+v", id, es, e, links, soll)
	}
}

func linkBestand(t *testing.T, neu Neu) {
	ctx := context.Background()
	v := linkBasis(t, neu)
	ok(t, v.Entities.ReplaceAll(ctx, "w2", nil))
	pruefeLinks(t, v, "w2")
	es, err := v.Entities.List(ctx, "w")
	ok(t, err)
	for i := range es {
		es[i].WorkspaceID = "w2"
	}
	ok(t, v.Entities.ReplaceAll(ctx, "w2", es))
	x := befund("1", "n", model.LinkComplete, "3", "1", "2")
	y := befund("1", "nn", model.LinkPartial)
	z := befund("10", "n", model.LinkPartial, "1")
	u := befund("1", "n", model.LinkComplete, "1")
	u.QuellSet = "PP"
	alle := []model.Linkzustand{u, z, y, x}
	for _, id := range []string{"w", "w2"} {
		for range 2 {
			ok(t, v.Links.ReplaceAll(ctx, id, alle))
		}
	}
	if !slices.Equal(x.Zielschluessel, []string{"3", "1", "2"}) || alle[0].QuellSet != "PP" {
		t.Fatal("ReplaceAll änderte Eingabe")
	}
	x.Zielschluessel[0] = "anders"
	alle[0].QuellSet = "anders"
	x.Zielschluessel = []string{"1", "2", "3"}
	y.Zielschluessel = []string{}
	pruefeLinks(t, v, "w", x, y, z, u)
	_, gelesen, err := v.Links.ListMitLinks(ctx, "w")
	ok(t, err)
	gelesen[0].Zielschluessel[0] = "anders"
	gelesen[1].Status = model.LinkComplete
	pruefeLinks(t, v, "w", x, y, z, u)
	for range 2 {
		ok(t, v.Links.Setze(ctx, "w", befund("1", "n", model.LinkComplete)))
		pruefeLinks(t, v, "w", befund("1", "n", model.LinkComplete, []string{}...), y, z, u)
	}
	for _, leer := range [][]model.Linkzustand{nil, {}} {
		ok(t, v.Links.Setze(ctx, "w", x))
		ok(t, v.Links.ReplaceAll(ctx, "w", leer))
		pruefeLinks(t, v, "w")
		pruefeLinks(t, v, "w2", x, y, z, u)
	}
}

func linkSetze(t *testing.T, neu Neu) {
	ctx := context.Background()
	v := linkBasis(t, neu)
	nachbar := befund("1", "nn", model.LinkPartial, "1")
	for _, status := range []model.Linkstatus{model.LinkPartial, model.LinkComplete} {
		for _, ziele := range [][]string{{}, {"2"}, {"3", "2"}, {"3", "1", "2"}} {
			alt := befund("1", "n", status, "10")
			ok(t, v.Links.ReplaceAll(ctx, "w", []model.Linkzustand{alt, nachbar}))
			soll := befund("1", "n", model.LinkComplete, slices.Clone(ziele)...)
			slices.Sort(soll.Zielschluessel)
			for range 2 {
				eingabe := befund("1", "n", model.LinkComplete, slices.Clone(ziele)...)
				ok(t, v.Links.Setze(ctx, "w", eingabe))
				if !slices.Equal(eingabe.Zielschluessel, ziele) {
					t.Fatal("Setze änderte die Ziele des Aufrufers")
				}
				if len(eingabe.Zielschluessel) != 0 {
					eingabe.Zielschluessel[0] = "anders"
				}
				pruefeLinks(t, v, "w", soll, nachbar)
			}
		}
	}
}

func linkLoese(t *testing.T, neu Neu) {
	ctx := context.Background()
	v := linkBasis(t, neu)
	for _, status := range []model.Linkstatus{model.LinkPartial, model.LinkComplete} {
		for _, keys := range [][]string{{"1"}, {"1", "10", "2"}} {
			for _, k := range []string{"1", "10", "2", "3"} {
				a := befund("1", "n", status, keys...)
				b := befund("2", "n", status, "1")
				ok(t, v.Links.ReplaceAll(ctx, "w", []model.Linkzustand{b, a}))
				a.Zielschluessel = slices.DeleteFunc(slices.Clone(keys), func(s string) bool { return s == k })
				for range 2 {
					ok(t, v.Links.Loese(ctx, "w", befund("1", "fehlend", "", k)))
					ok(t, v.Links.Loese(ctx, "w", befund("1", "n", "", k)))
					pruefeLinks(t, v, "w", a, b)
				}
			}
		}
	}
}

func linkRang(t *testing.T, neu Neu) {
	ctx := context.Background()
	v := linkBasis(t, neu)
	a := befund("1", "n", model.LinkComplete, "2")
	ok(t, v.Links.Setze(ctx, "w", a))
	for _, id := range []string{"", "x"} {
		for _, c := range []context.Context{ctx, abgebrochen()} {
			want := outbound.ErrNichtGefunden
			if c.Err() != nil {
				want = c.Err()
			}
			es, ls, err := v.Links.ListMitLinks(c, id)
			erwarte(t, err, want)
			if es != nil || ls != nil {
				t.Fatal("Teilergebnis bei Fehler")
			}
			erwarte(t, v.Links.ReplaceAll(c, id, nil), want)
			erwarte(t, v.Links.Setze(c, id, a), want)
			erwarte(t, v.Links.Loese(c, id, befund("1", "n", "", "2")), want)
			erwarte(t, v.Links.ReplaceAll(c, id, []model.Linkzustand{a, a}), model.ErrUngueltig)
			erwarte(t, v.Links.Setze(c, id, befund("1", "n", model.LinkPartial, "2")), model.ErrUngueltig)
			erwarte(t, v.Links.Loese(c, id, a), model.ErrUngueltig)
		}
	}
	for _, l := range []model.Linkzustand{
		befund("1", "n", model.LinkComplete, "2", "2"),
		befund("1", "", model.LinkComplete, "2"),
		befund("1", "n", model.LinkComplete, ""),
	} {
		erwarte(t, v.Links.Setze(ctx, "w", l), model.ErrUngueltig)
		erwarte(t, v.Links.ReplaceAll(ctx, "w", []model.Linkzustand{l}), model.ErrUngueltig)
		l.Status = ""
		erwarte(t, v.Links.Loese(ctx, "w", l), model.ErrUngueltig)
	}
	for _, menge := range [][]string{nil, {}, {"1", "2"}} {
		erwarte(t, v.Links.Loese(ctx, "w", befund("1", "n", "", menge...)), model.ErrUngueltig)
	}
	for _, ende := range []string{"P", "PP"} {
		b := befund("1", "n", model.LinkComplete, "2")
		b.ZielSet = ende
		if ende != "P" {
			erwarte(t, v.Links.Setze(ctx, "w", b), model.ErrUngueltig)
			b.Status = ""
			erwarte(t, v.Links.Loese(ctx, "w", b), model.ErrUngueltig)
		}
		b.Zielschluessel = []string{"fehlt"}
		b.Status = model.LinkComplete
		erwarte(t, v.Links.Setze(abgebrochen(), "w", b), context.Canceled)
		b.Status = ""
		erwarte(t, v.Links.Loese(abgebrochen(), "w", b), context.Canceled)
	}
	linkEndpunkte(t, v)
	pruefeLinks(t, v, "w", a)
}

func linkEndpunkte(t *testing.T, v Verbindung) {
	t.Helper()
	ctx := context.Background()
	for _, key := range []string{"fremd", "tot"} {
		ok(t, v.Entities.Put(ctx, entity("w2", "P", key)))
		if key == "tot" {
			e := entity("w", "P", key)
			e.Deleted = true
			ok(t, v.Entities.Put(ctx, e))
		}
		for _, l := range []model.Linkzustand{befund(key, "n", model.LinkComplete, "1"), befund("1", "n", model.LinkComplete, key)} {
			for i := 0; i < 3; i++ {
				links := []model.Linkzustand{befund("2", "a", model.LinkPartial), befund("1", "b", model.LinkComplete), befund("1", "c", model.LinkComplete)}
				links[i] = l
				erwarte(t, v.Links.ReplaceAll(ctx, "w", links), outbound.ErrNichtGefunden)
			}
			erwarte(t, v.Links.Setze(ctx, "w", l), outbound.ErrNichtGefunden)
			l.Status = ""
			erwarte(t, v.Links.Loese(ctx, "w", l), outbound.ErrNichtGefunden)
		}
		falsch := befund("1", "n", model.LinkComplete, key)
		falsch.ZielSet = "falsch"
		erwarte(t, v.Links.Setze(ctx, "w", falsch), model.ErrUngueltig)
		falsch.Status = ""
		erwarte(t, v.Links.Loese(ctx, "w", falsch), model.ErrUngueltig)
	}
}

func linkTombstone(t *testing.T, neu Neu) {
	ctx := context.Background()
	v := linkBasis(t, neu)
	a := befund("1", "n", model.LinkComplete, "1", "2")
	b := befund("2", "n", model.LinkPartial, "1", "2")
	c := befund("3", "n", model.LinkComplete, "1")
	d := befund("1", "n", model.LinkComplete, "1")
	d.QuellSet, d.ZielSet = "PP", "PP"
	alle := []model.Linkzustand{a, b, c, d}
	for _, id := range []string{"w", "w2"} {
		ok(t, v.Links.ReplaceAll(ctx, id, alle))
	}
	e := entity("w", "P", "1")
	ok(t, v.Entities.Put(ctx, e))
	pruefeLinks(t, v, "w", alle...)
	e.Deleted = true
	ok(t, v.Entities.Put(ctx, e))
	b.Zielschluessel = []string{"2"}
	c.Zielschluessel = []string{}
	pruefeLinks(t, v, "w", b, c, d)
	e.Deleted = false
	ok(t, v.Entities.Put(ctx, e))
	pruefeLinks(t, v, "w", b, c, d)
	ok(t, v.Entities.ReplaceAll(ctx, "w", []model.EntityState{e}))
	pruefeLinks(t, v, "w")
	pruefeLinks(t, v, "w2", alle...)
}
