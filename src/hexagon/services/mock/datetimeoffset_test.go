package mock_test

import (
	"slices"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

const (
	zeitPayloadUTC     = "2024-01-02T03:04:05.123456789123Z"
	zeitPayloadVersatz = "-05:30"
	zeitPayloadLokal   = "2024-01-01T21:34:05.123456789123-05:30"
	zeitPayloadLegacy  = "2024-02-01T04:05:06Z"
)

func payloadZeitUmg(t *testing.T) *umg {
	t.Helper()
	u := schreibUmg(t)
	p := []model.Property{
		{Name: "Id", EdmType: "Edm.Int32"},
		{Name: "Legacy", EdmType: "Edm.DateTimeOffset", Nullable: true},
		{Name: "Zeit", EdmType: "Edm.DateTimeOffset", Nullable: true, VersatzErhalten: true},
	}
	u.c.mc.modell = model.NeuesServiceModel("4.0", []string{"Ref"},
		[]model.EntityType{{Name: typProduct, Keys: []string{"Id"}, Properties: p}},
		[]model.EntitySet{{Name: setProducts, EntityType: typProduct}}, nil)
	u.en.setze(setProducts, payloadZeitEintrag(`"2024-01-02T03:04:05+00:00"`))
	return u
}

func payloadZeitEintrag(roh string) model.EntityState {
	return model.EntityState{
		WorkspaceID: wsID, EntitySet: setProducts, EntityKey: "1", Completeness: model.EntityComplete, Version: 1,
		Payload: `{"Id":1,"Legacy":"` + zeitPayloadLegacy + `","Zeit":` + roh + `}`, KnownProperties: []string{"Id", "Legacy", "Zeit"},
	}
}

func payloadZeitProperties(t *testing.T, u *umg, id string) []model.PropertyWert {
	t.Helper()
	u.entity(model.Optionen{}, id)
	if _, err := u.leseGET(); err != nil {
		t.Fatalf("GET %s: %v", id, err)
	}
	aufrufe := u.p.von("Schreiber.SchreibeEntity")
	return aufrufe[len(aufrufe)-1].args[2].(model.EntityAntwort).Entity.Properties
}

// TestWorkspaceZeitpayload prüft die gemeinsam genutzte Payload-Schreiblogik und den Rücklesepfad für POST, PUT und PATCH.
func TestWorkspaceZeitpayload(t *testing.T) {
	faelle := []struct {
		w   model.Wert
		roh string
	}{
		{model.Wert{Art: model.ArtDateTimeOffset, Text: zeitPayloadUTC, Versatz: zeitPayloadVersatz}, `"` + zeitPayloadLokal + `"`},
		{model.Wert{Art: model.ArtNull}, "null"},
	}
	for _, m := range []string{"POST", "PUT", "PATCH"} {
		for _, f := range faelle {
			u := payloadZeitUmg(t)
			id := "1"
			if m == "POST" {
				id = "2"
			}
			e := model.EntityEingabe{Typ: typProduct, Schluessel: id, Properties: []model.PropertyWert{
				pw("Id", model.ArtInt32, id), pw("Legacy", model.ArtDateTimeOffset, zeitPayloadLegacy), {Name: "Zeit", Wert: f.w},
			}}
			if m == "PATCH" {
				e.Properties = e.Properties[2:]
			}
			a, err := u.mutiere(m, id, e)
			erwarteStatus(t, m, a, err, sollStatus(m))
			want := `{"Id":` + id + `,"Legacy":"` + zeitPayloadLegacy + `","Zeit":` + f.roh + `}`
			if got := u.zustand()[id].Payload; got != want {
				t.Errorf("%s: Payload %q, erwartet %q", m, got, want)
			}
			props := payloadZeitProperties(t, u, id)
			erwartet := []model.PropertyWert{pw("Id", model.ArtInt32, id), pw("Legacy", model.ArtDateTimeOffset, zeitPayloadLegacy), {Name: "Zeit", Wert: f.w}}
			if !slices.Equal(props, erwartet) {
				t.Errorf("%s: Properties %v, erwartet %v", m, props, erwartet)
			}
		}
	}
}

// TestWorkspaceZeitpayloadFehler führt defekte Payload-Zeiten an Collection, Count und Einzel-Entity (SPEC-196 Nr. 3).
func TestWorkspaceZeitpayloadFehler(t *testing.T) {
	escape := string([]byte{92, 117, 48, 48, 53, 98})
	fehler := []string{
		`""`, `"2024-01-02T03:04:05Z"`, `"2024-01-02T03:04+00:00"`, `"2024-01-02T03:04:05"`,
		`"2024-01-02T03:04:05-00:00"`, `"2024-01-02T03:04:05.10+00:00"`, `"2024-01-02T03:04:05+0000"`,
		`"2024-01-02T03:04:05+24:00"`, `"0001-01-01T00:00:00+00:01"`, `"9999-12-31T23:59:59-00:01"`, "1", `"` + escape + `REDACTED]"`,
	}
	for _, roh := range fehler {
		for _, ressource := range []model.RessourcenArt{model.RessourceMenge, model.RessourceAnzahl, model.RessourceEntity} {
			u := payloadZeitUmg(t)
			u.en.setze(setProducts, payloadZeitEintrag(roh))
			switch ressource {
			case model.RessourceMenge:
				u.menge(model.Optionen{})
			case model.RessourceAnzahl:
				u.anzahl(model.Optionen{})
			case model.RessourceEntity:
				u.entity(model.Optionen{}, "1")
			}
			a, err := u.leseGET()
			pruefeFehler(t, roh, err, model.CodeE9001)
			if a.Status != 0 || a.Body != nil || u.p.anzahl("Schreiber.SchreibeEntity")+u.p.anzahl("Schreiber.SchreibeCollection")+u.p.anzahl("Schreiber.SchreibeAnzahl") != 0 {
				t.Errorf("Payload-Fehler neben Antwort: %+v %v", a, err)
			}
		}
	}
}

func TestWorkspaceZeitpayloadNichtBeobachtet(t *testing.T) {
	u := payloadZeitUmg(t)
	e := payloadZeitEintrag("null")
	e.Payload = `{"Id":1,"Legacy":"` + zeitPayloadLegacy + `"}`
	e.KnownProperties, e.Completeness = []string{"Id", "Legacy"}, model.EntityPartial
	u.en.setze(setProducts, e)
	u.entity(model.Optionen{}, "1")
	_, err := u.leseGET()
	pruefeFehler(t, "alter Payload ohne beobachteten Zeitwert", err, model.CodeE6003)

	u.entity(model.Optionen{Select: &model.SelectOption{Namen: []string{"Legacy"}}}, "1")
	if _, err := u.leseGET(); err != nil {
		t.Errorf("Projektion allein mit älterem Zeittyp: %v", err)
	}
}

func TestWorkspaceZeitpayloadMarker(t *testing.T) {
	u := payloadZeitUmg(t)
	u.en.setze(setProducts, payloadZeitEintrag(`"[REDACTED]"`))
	props := payloadZeitProperties(t, u, "1")
	if slices.ContainsFunc(props, func(p model.PropertyWert) bool { return p.Name == "Zeit" }) {
		t.Errorf("redigierte Property im Ergebnis: %+v", props)
	}
}
