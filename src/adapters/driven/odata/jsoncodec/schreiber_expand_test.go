package jsoncodec_test

import (
	"context"
	"io"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/adapters/driven/odata/jsoncodec"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

func TestSchreiberErweiterung(t *testing.T) {
	a := gutEntity()
	normal := entityBody(t, "Grundform", a)
	for _, e := range [][]model.Erweiterung{nil, {}} {
		a.Entity.Erweiterungen = e
		if got := entityBody(t, "leer", a); got != normal {
			t.Errorf("Leere Erweiterung: %s", got)
		}
	}
	nav := model.Erweiterung{Name: "Kategorie", Set: "Produkte2"}
	a.Entity.Erweiterungen = []model.Erweiterung{nav}
	if got := entityBody(t, "ohne Partner", a); got != strings.TrimSuffix(normal, "}")+`,"Kategorie":null}` {
		t.Errorf("Leere Navigation: %s", got)
	}
	kind := produkt("2", "B")
	kind.Etag = `W/"2"`
	nav.Entities = []model.Entity{kind}
	a.Entity.Erweiterungen[0] = nav
	want := strings.TrimSuffix(normal, "}") + `,"Kategorie":{"@odata.id":"` + wurzel + `/Produkte2(2)","@odata.etag":"W/\"2\"","Id":2,"Name":"B"}}`
	if got := entityBody(t, "mit Partner", a); got != want {
		t.Errorf("Navigation: %s, erwartet %s", got, want)
	}
}

func TestSchreiberErweiterungReihenfolge(t *testing.T) {
	typ := model.EntityType{Name: "Ns.Product", Keys: []string{"Id"}, Properties: produktProps(),
		NavigationProperties: []model.NavigationProperty{
			{Name: "Ziele", Target: "Ns.Product", Collection: true},
			{Name: "Einzel", Target: "Ns.Product"},
		}}
	m := model.NeuesServiceModel("4.0", []string{"Ns"}, []model.EntityType{typ},
		[]model.EntitySet{{Name: "Produkte", EntityType: typ.Name}}, nil)
	for _, fall := range []struct {
		kinder []model.Entity
		want   string
	}{
		{nil, `[]`},
		{[]model.Entity{produkt("2", "B")}, `[{"Id":2,"Name":"B"}]`},
		{[]model.Entity{produkt("3", "C"), produkt("2", "B")}, `[{"Id":3,"Name":"C"},{"Id":2,"Name":"B"}]`},
	} {
		a := gutEntity()
		a.Accept = []string{"application/json;odata.metadata=none"}
		a.Entity.Erweiterungen = []model.Erweiterung{
			{Name: "Einzel", Set: "Produkte"},
			{Name: "Ziele", Set: "Produkte", Sammlung: true, Entities: fall.kinder},
		}
		z := neuesZiel()
		_, err := schreiber().SchreibeEntity(context.Background(), z, m, a)
		want := `{"Id":1,"Name":"A","Ziele":` + fall.want + `,"Einzel":null}`
		if err != nil || z.body() != want {
			t.Fatalf("Ausgabe %q, Fehler %v, erwartet %q", z.body(), err, want)
		}
		z = neuesZiel()
		c := gutCollection()
		c.Accept = a.Accept
		c.Entities = []model.Entity{a.Entity}
		_, err = schreiber().SchreibeCollection(context.Background(), z, m, c)
		if err != nil || z.body() != `{"value":[`+want+`]}` {
			t.Fatalf("Collection %q, Fehler %v", z.body(), err)
		}
	}
}

func TestSchreiberErweiterungKontext(t *testing.T) {
	for form, accept := range formenZahl() {
		for _, auswahl := range [][]string{nil, {"Id", "Name"}, {"*"}} {
			for _, anzahl := range []model.Anzahl{{}, {Vorhanden: true}, {Vorhanden: true, Wert: 17}} {
				c := gutCollection()
				c.Accept, c.Auswahl, c.Anzahl = accept, auswahl, anzahl
				c.Entities = c.Entities[:1]
				basis := strings.TrimSuffix(collectionBody(t, form, c), "}]}")
				c.Entities[0].Erweiterungen = []model.Erweiterung{{
					Name: "Kategorie", Set: "Produkte2", Entities: []model.Entity{produkt("2", "B")},
				}}
				want := basis + `,"Kategorie":{"@odata.id":"` + wurzel + `/Produkte2(2)","Id":2,"Name":"B"}}]}`
				if got := collectionBody(t, form, c); got != want {
					t.Errorf("Collection %s, erwartet %s", got, want)
				}
			}
		}
	}
}

func TestSchreiberErweiterungRundlauf(t *testing.T) {
	leser := jsoncodec.New()
	m := testModell()
	typen := m.EntityTypes()
	for i := range typen {
		if typen[i].Name == "Ns.Sonder" || typen[i].Name == "Ns.Sonder2" {
			typen[i].NavigationProperties = typen[0].NavigationProperties
		}
	}
	m = model.NeuesServiceModel("4.0", m.Namespaces(), typen, m.EntitySets(), nil)
	for _, typ := range []string{"Ns.Product", "Ns.Sonder", "Ns.Sonder2"} {
		for _, accept := range formenZahl() {
			a := gutEntity()
			a.Accept = accept
			a.Auswahl = []string{"Id", "Name"}
			a.Entity.Typ = typ
			want := gelesenVon(a.Entity)
			want.Uebersprungen = []model.Uebersprungen{{Name: "Kategorie", Grund: model.UebersprungNavigation}}
			for _, kinder := range [][]model.Entity{nil, {produkt("2", "B")}} {
				a.Entity.Erweiterungen = []model.Erweiterung{{Name: "Kategorie", Set: "Produkte2", Entities: kinder}}
				z := neuesZiel()
				if _, err := schreiber().SchreibeEntity(context.Background(), z, m, a); err != nil {
					t.Fatal(err)
				}
				z.nurEinWrite(t, typ)
				body := z.body()
				got, err := leser.ParseEntity(context.Background(), strings.NewReader(body), m, a.Set, grenzeLesen)
				if err != nil || !reflect.DeepEqual(got, want) {
					t.Errorf("Entity %s: %+v, %v", body, got, err)
				}
				c := gutCollection()
				c.Accept, c.Auswahl = accept, a.Auswahl
				c.Anzahl = model.Anzahl{Vorhanden: true, Wert: 17}
				c.Entities = []model.Entity{produkt("3", "C"), a.Entity}
				z = neuesZiel()
				if _, err := schreiber().SchreibeCollection(context.Background(), z, m, c); err != nil {
					t.Fatal(err)
				}
				z.nurEinWrite(t, typ)
				body = z.body()
				seite, err := leser.ParseCollection(context.Background(), strings.NewReader(body), m, c.Set, grenzeLesen)
				erwartet := model.EntitySeite{Entities: []model.Entity{gelesenVon(c.Entities[0]), want}, Anzahl: c.Anzahl}
				if err != nil || !reflect.DeepEqual(seite, erwartet) {
					t.Errorf("Collection %s: %+v, %v", body, seite, err)
				}
			}
		}
	}
}

func TestSchreiberErweiterungAnnotationen(t *testing.T) {
	for form, accept := range formenZahl() {
		for _, stufe := range []string{"minimal", "none"} {
			a := gutEntity()
			a.Accept = []string{"application/json;odata.metadata=" + stufe}
			if len(accept) > 0 {
				a.Accept[0] += ";IEEE754Compatible=true"
			}
			basis := strings.TrimSuffix(entityBody(t, form, a), "}")
			for _, typ := range []string{"Ns.Product", "Ns.Sonder", "Ns.Sonder2"} {
				for _, etag := range []string{"", `W/"2"`} {
					kind := produkt("2", mkMarker)
					kind.Typ, kind.Etag = typ, etag
					kind.Properties = append(kind.Properties, pw("Preis", model.ArtDecimal, "0.5"), pw("Gross", model.ArtInt64, "9223372036854775807"))
					a.Entity.Erweiterungen = []model.Erweiterung{{Name: "Kategorie", Set: "Produkte2", Entities: []model.Entity{kind}}}
					want := basis + `,"Kategorie":{`
					if stufe == "minimal" {
						if typ != "Ns.Product" {
							want += `"@odata.type":"#` + typ + `",`
						}
						want += `"@odata.id":"` + wurzel + `/Produkte2(2)",`
						if etag != "" {
							want += `"@odata.etag":` + mkEnc(etag) + ","
						}
					}
					want += `"Id":2,"Name":` + mkEnc(mkMarker)
					if form == "Zeichenkette" {
						want += `,"Preis":"0.5","Gross":"9223372036854775807"}}`
					} else {
						want += `,"Preis":0.5,"Gross":9223372036854775807}}`
					}
					if got := entityBody(t, form, a); got != want {
						t.Errorf("%s %s: %s, erwartet %s", form, stufe, got, want)
					}
				}
			}
		}
	}
}

func TestSchreiberErweiterungWerte(t *testing.T) {
	m := testModell()
	typen := m.EntityTypes()
	typen[0].NavigationProperties = []model.NavigationProperty{{Name: "Werte", Target: "Ns.Alle", Collection: true}}
	m = model.NeuesServiceModel("4.0", m.Namespaces(), typen, m.EntitySets(), nil)
	for form, accept := range formenZahl() {
		a := gutEntity()
		a.Accept = accept
		basis := strings.TrimSuffix(entityBody(t, form, a), "}")
		for _, menge := range artMengen() {
			for _, fall := range menge.gueltig {
				kind := alleAntwort(pw(menge.prop, menge.art, fall.text)).Entity
				a.Entity.Erweiterungen = []model.Erweiterung{{Name: "Werte", Set: "Alles", Sammlung: true, Entities: []model.Entity{kind}}}
				z := neuesZiel()
				_, err := schreiber().SchreibeEntity(context.Background(), z, m, a)
				wert := fall.want
				if form == "Zeichenkette" && (menge.art == model.ArtInt64 || menge.art == model.ArtDecimal) {
					wert = `"` + wert + `"`
				}
				want := basis + `,"Werte":[{"@odata.id":"` + wurzel + `/Alles(k)","` + menge.prop + `":` + wert + `}]}`
				if err != nil || z.body() != want {
					t.Fatalf("%s %s: %q, Fehler %v, erwartet %q", form, menge.prop, z.body(), err, want)
				}
				z.nurEinWrite(t, form)
			}
		}
	}
}

func TestSchreiberErweiterungZieltyp(t *testing.T) {
	m := erweiterungsmodell()
	a := gutEntity()
	kind := produkt("2", "B")
	kind.Typ = "Ns.Sonder2"
	a.Entity.Erweiterungen = []model.Erweiterung{{Name: "Einzel", Set: "Sonder", Entities: []model.Entity{kind}}}
	z := neuesZiel()
	_, err := schreiber().SchreibeEntity(context.Background(), z, m, a)
	want := strings.TrimSuffix(entityBody(t, "Basis", gutEntity()), "}") + `,"Einzel":{"@odata.id":"` + wurzel + `/Sonder(2)","Id":2,"Name":"B"}}`
	if err != nil || z.body() != want {
		t.Fatalf("Zielset %s, Fehler %v, erwartet %s", z.body(), err, want)
	}
	kind.Typ = "Ns.Product"
	a.Entity.Erweiterungen[0].Entities[0] = kind
	pruefeErweiterungsfehler(t, false, m, a.Entity.Erweiterungen)
}

func TestSchreiberErweiterungUngueltig(t *testing.T) {
	for _, abbruch := range []bool{false, true} {
		for _, liste := range [][]model.Erweiterung{
			{{Name: "", Set: "Produkte"}}, {{Name: "Id", Set: "Produkte"}},
			{{Name: "Kategorie", Set: ""}}, {{Name: "Kategorie", Set: "OhneTyp"}},
			{{Name: "Kategorie", Set: "Unbekannt"}}, {{Name: "Kategorie", Set: "Alles"}},
			{{Name: "Fehlt", Set: "Produkte"}}, {{Name: "Kategorie", Set: "Fremde"}},
			{{Name: "Kategorie", Set: "Produkte"}, {Name: "Kategorie", Set: "Produkte"}},
			{{Name: "Kategorie", Set: "Produkte", Sammlung: true}},
			{{Name: "Kategorie", Set: "Produkte", Entities: []model.Entity{produkt("1", "A"), produkt("2", "B")}}},
			{{Name: "Unbekannt"}, {Name: "Kategorie", Set: "Fremde"}},
		} {
			pruefeErweiterungsfehler(t, abbruch, testModell(), liste)
		}
		m := erweiterungsmodell()
		pruefeErweiterungsfehler(t, abbruch, m, []model.Erweiterung{{Name: "Ziele", Set: "Produkte"}})
		for i := range 3 {
			liste := []model.Erweiterung{
				{Name: "Ziele", Set: "Produkte", Sammlung: true},
				{Name: "Einzel", Set: "Produkte"},
			}
			liste = slices.Insert(liste, i, model.Erweiterung{Name: "Fremd", Set: "Produkte"})
			pruefeErweiterungsfehler(t, abbruch, m, liste)
		}
		for _, set := range []string{"Fremde", "Ring", "BasisFehlt"} {
			pruefeErweiterungsfehler(t, abbruch, m, []model.Erweiterung{{Name: "Ziele", Set: set, Sammlung: true}})
		}
		for _, mutiere := range []func(*model.Entity){
			func(e *model.Entity) { e.Typ = "Ns.Abstrakt" },
			func(e *model.Entity) { e.Typ = "Ns.Fremd" },
			func(e *model.Entity) { e.Typ = "Ns.Unbekannt" },
			func(e *model.Entity) { e.Typ = "Ns.R2a" },
			func(e *model.Entity) { e.Schluessel = "" },
			func(e *model.Entity) { e.Etag = "falsch" },
			func(e *model.Entity) { e.Properties[0].Name = "Fremd" },
			func(e *model.Entity) { e.Properties[1].Name = "Id" },
			func(e *model.Entity) { e.Properties[0].Wert.Art = model.ArtNull },
			func(e *model.Entity) { e.Properties[0].Wert.Art = model.ArtString },
			func(e *model.Entity) { e.Properties[0].Wert.Text = "01" },
			func(e *model.Entity) { e.Properties[1].Wert.Text = string([]byte{255}) },
			func(e *model.Entity) { e.Properties = []model.PropertyWert{pw("Blob", model.ArtString, "x")} },
			func(e *model.Entity) {
				e.Erweiterungen = []model.Erweiterung{{Name: "Einzel", Set: "Produkte"}}
			},
			func(e *model.Entity) {
				e.Erweiterungen = []model.Erweiterung{{Name: "Einzel", Set: "Produkte"}}
				e.Erweiterungen[0].Entities = []model.Entity{*e}
			},
		} {
			for i := range 3 {
				kinder := []model.Entity{produkt("2", "B"), produkt("3", "C"), produkt("4", "D")}
				mutiere(&kinder[i])
				pruefeErweiterungsfehler(t, abbruch, m, []model.Erweiterung{
					{Name: "Einzel", Set: "Produkte"},
					{Name: "Ziele", Sammlung: true, Set: "Produkte", Entities: kinder},
				})
				if i == 0 {
					pruefeErweiterungsfehler(t, abbruch, m, []model.Erweiterung{{Name: "Einzel", Set: "Produkte", Entities: kinder[:1]}})
				}
			}
		}
	}
}

func pruefeErweiterungsfehler(t *testing.T, abbruch bool, m model.ServiceModel, liste []model.Erweiterung) {
	t.Helper()
	kontext := func(ctx context.Context) context.Context {
		if abbruch {
			abgebrochen, cancel := context.WithCancel(ctx)
			cancel()
			return abgebrochen
		}
		return ctx
	}
	a := gutEntity()
	a.Entity.Erweiterungen = liste
	scheitert(t, "Entity", func(ctx context.Context, w io.Writer) (model.Darstellung, error) {
		return schreiber().SchreibeEntity(kontext(ctx), w, m, a)
	})
	for i := range gutCollection().Entities {
		c := gutCollection()
		c.Entities[i].Erweiterungen = liste
		scheitert(t, "Collection", func(ctx context.Context, w io.Writer) (model.Darstellung, error) {
			return schreiber().SchreibeCollection(kontext(ctx), w, m, c)
		})
	}
}

func erweiterungsmodell() model.ServiceModel {
	m := testModell()
	typen := append(m.EntityTypes(), ringTyp("Ns.OhneBasis", "Ns.Fehlt"))
	typen[0].NavigationProperties = []model.NavigationProperty{
		{Name: "Ziele", Target: "Ns.Product", Collection: true},
		{Name: "Einzel", Target: "Ns.Product"},
	}
	sets := append(m.EntitySets(), model.EntitySet{Name: "Ring", EntityType: "Ns.R2a"},
		model.EntitySet{Name: "BasisFehlt", EntityType: "Ns.OhneBasis"},
		model.EntitySet{Name: "Sonder", EntityType: "Ns.Sonder2"})
	return model.NeuesServiceModel("4.0", []string{"Ns"}, typen, sets, nil)
}

func TestSchreiberErweiterungUnveraendert(t *testing.T) {
	antwort := func() model.EntityAntwort {
		a := gutEntity()
		a.Entity.Erweiterungen = []model.Erweiterung{
			{Name: "Einzel", Set: "Produkte", Entities: []model.Entity{produkt("2", "B")}},
			{Name: "Ziele", Set: "Produkte", Sammlung: true, Entities: []model.Entity{produkt("3", "C"), produkt("2", "B")}},
		}
		return a
	}
	m := erweiterungsmodell()
	s := schreiber()
	a, want := antwort(), antwort()
	var basis string
	for i := range 20 {
		z := neuesZiel()
		_, err := s.SchreibeEntity(context.Background(), z, m, a)
		if err != nil || !reflect.DeepEqual(a, want) {
			t.Fatalf("Aufruf %d: Eingabe %+v, Fehler %v", i, a, err)
		}
		if i == 0 {
			basis = z.body()
		} else if z.body() != basis {
			t.Fatalf("Aufruf %d: %s, erwartet %s", i, z.body(), basis)
		}
	}
}
