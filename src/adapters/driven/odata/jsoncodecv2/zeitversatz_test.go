package jsoncodecv2_test

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/adapters/driven/odata/jsoncodecv2"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

type zeitLeseweg struct {
	name, ort string
	eingabe   bool
	lies      func(model.ServiceModel, string) ([]model.PropertyWert, error)
}

func zeitLesewege() []zeitLeseweg {
	ctx := context.Background()
	leser := jsoncodecv2.New()
	wege := []zeitLeseweg{{name: "Entity", ort: "/d", lies: func(m model.ServiceModel, obj string) ([]model.PropertyWert, error) {
		e, err := leser.ParseEntity(ctx, strings.NewReader(`{"d":`+obj+`}`), m, "Zeiten", eGrenze)
		return e.Properties, err
	}}}
	for _, h := range []struct{ ort, anfang, ende string }{
		{"/d/0", `{"d":[`, `]}`}, {"/d/results/0", `{"d":{"results":[`, `]}}`},
	} {
		wege = append(wege, zeitLeseweg{name: h.ort, ort: h.ort, lies: func(m model.ServiceModel, obj string) ([]model.PropertyWert, error) {
			s, err := leser.ParseCollection(ctx, strings.NewReader(h.anfang+obj+h.ende), m, "Zeiten", eGrenze)
			if err != nil {
				return nil, err
			}
			return s.Entities[0].Properties, nil
		}})
	}
	for _, art := range eArten() {
		for _, h := range eHuellen() {
			wege = append(wege, zeitLeseweg{name: string(art) + " " + h.name, ort: h.praefix, eingabe: true,
				lies: func(m model.ServiceModel, obj string) ([]model.PropertyWert, error) {
					e, err := jsoncodecv2.NewEingabe().LeseEntity(ctx, strings.NewReader(h.body(obj)), []string{"application/json"}, m, "Zeiten", art, eGrenze)
					return e.Properties, err
				},
			})
		}
	}
	return wege
}

func zeitModell(nullable bool) model.ServiceModel {
	zeit := model.Property{Name: "Zeit", EdmType: "Edm.DateTimeOffset", Nullable: nullable, VersatzErhalten: true}
	weitere := model.Property{Name: "Weitere", EdmType: "Edm.DateTimeOffset", Nullable: true, VersatzErhalten: true}
	typ := model.EntityType{Name: "Ns.Zeit", Keys: []string{"Id"}, Properties: []model.Property{
		{Name: "Id", EdmType: "Edm.Int32"}, zeit, weitere,
		{Name: "AlteZeit", EdmType: "Edm.DateTimeOffset", Nullable: true},
	}}
	return model.NeuesServiceModel("2.0", []string{"Ns"}, []model.EntityType{typ}, []model.EntitySet{{Name: "Zeiten", EntityType: typ.Name}}, nil)
}

func zeitPruefeWert(t *testing.T, wege []zeitLeseweg, nullable bool, literal string, want model.Wert) {
	t.Helper()
	m := zeitModell(nullable)
	for _, w := range wege {
		props, err := w.lies(m, `{"Id":1,"Zeit":`+literal+`}`)
		i := slices.IndexFunc(props, func(p model.PropertyWert) bool { return p.Name == "Zeit" })
		if err != nil || i < 0 || props[i].Wert != want {
			t.Errorf("%s %s: %v, %v, erwartet %+v", w.name, literal, props, err, want)
		}
	}
}

func zeitkonkret(utc, zone string) model.Wert {
	return model.Wert{Art: model.ArtDateTimeOffset, Text: utc + "Z", Versatz: zone}
}

// TestZeitwertSAP prüft den Zeitpunkt und den getrennten Versatz je Vorzeichen (SPEC-172 Nr. 9 a und b).
func TestZeitwertSAP(t *testing.T) {
	wege := zeitLesewege()
	faelle := 0
	for _, z := range []struct{ ms, utc string }{
		{"-1", "1969-12-31T23:59:59.999"}, {"0", "1970-01-01T00:00:00"}, {"1", "1970-01-01T00:00:00.001"},
		{"120", "1970-01-01T00:00:00.12"},
	} {
		for _, v := range []struct{ form, kanon string }{
			{"", "+00:00"}, {"+0000", "+00:00"}, {"-0000", "+00:00"}, {"+0530", "+05:30"}, {"-2345", "-23:45"},
		} {
			zeitPruefeWert(t, wege, true, strconv.Quote("/Date("+z.ms+v.form+")/"), zeitkonkret(z.utc, v.kanon))
			faelle++
		}
	}
	for _, f := range []struct{ quelle, utc, zone string }{
		{"/Date(-62135596800000)/", "0001-01-01T00:00:00", "+00:00"},
		{"/Date(-62135596800000+2359)/", "0001-01-01T00:00:00", "+23:59"},
		{"/Date(253402300799999)/", "9999-12-31T23:59:59.999", "+00:00"},
		{"/Date(253402300799999-2359)/", "9999-12-31T23:59:59.999", "-23:59"},
	} {
		zeitPruefeWert(t, wege, true, strconv.Quote(f.quelle), zeitkonkret(f.utc, f.zone))
		faelle++
	}
	if faelle != 24 || len(wege) != 9 {
		t.Fatalf("%d Zeitformen × %d Wege, erwartet 24 × 9", faelle, len(wege))
	}
}

// TestZeitwertISO prüft Minuten, Sekunden und Bruchteile aller unterstützten Längen je Zonenform (SPEC-172 Nr. 9 a und b).
func TestZeitwertISO(t *testing.T) {
	wege := zeitLesewege()
	faelle := 0
	for _, z := range []struct{ form, utcMinuten, kanon string }{
		{"", "2000-01-02T03:04", "+00:00"}, {"Z", "2000-01-02T03:04", "+00:00"},
		{"+00:00", "2000-01-02T03:04", "+00:00"}, {"-00:00", "2000-01-02T03:04", "+00:00"},
		{"+05:30", "2000-01-01T21:34", "+05:30"}, {"-05:45", "2000-01-02T08:49", "-05:45"},
	} {
		const minute = "2000-01-02T03:04"
		zeitPruefeWert(t, wege, true, strconv.Quote(minute+z.form), zeitkonkret(z.utcMinuten+":00", z.kanon))
		zeitPruefeWert(t, wege, true, strconv.Quote(minute+":05"+z.form), zeitkonkret(z.utcMinuten+":05", z.kanon))
		zeitPruefeWert(t, wege, true, strconv.Quote(minute+":05.000000000000"+z.form), zeitkonkret(z.utcMinuten+":05", z.kanon))
		faelle += 3
		for n := 1; n <= 12; n++ {
			bruch := "123456789123"[:n]
			zeitPruefeWert(t, wege, true, strconv.Quote(minute+":05."+bruch+z.form), zeitkonkret(z.utcMinuten+":05."+bruch, z.kanon))
			mitNull := "1" + strings.Repeat("0", n-1)
			zeitPruefeWert(t, wege, true, strconv.Quote(minute+":06."+mitNull+z.form), zeitkonkret(z.utcMinuten+":06.1", z.kanon))
			faelle += 2
		}
	}
	for _, f := range []struct{ quelle, utc, zone string }{
		{"0001-01-01T00:00Z", "0001-01-01T00:00:00", "+00:00"},
		{"0001-01-01T23:59+23:59", "0001-01-01T00:00:00", "+23:59"},
		{"0001-01-01T00:00-23:59", "0001-01-01T23:59:00", "-23:59"},
		{"2000-02-29T16:30:59", "2000-02-29T16:30:59", "+00:00"},
		{"9999-12-31T00:00:59-23:59", "9999-12-31T23:59:59", "-23:59"},
		{"9999-12-31T23:59:59.999999999999Z", "9999-12-31T23:59:59.999999999999", "+00:00"},
	} {
		zeitPruefeWert(t, wege, true, strconv.Quote(f.quelle), zeitkonkret(f.utc, f.zone))
		faelle++
	}
	if faelle != 168 || len(wege) != 9 {
		t.Fatalf("%d Zeitformen × %d Wege, erwartet 168 × 9", faelle, len(wege))
	}
}

func zeitPruefeFehler(t *testing.T, w zeitLeseweg, nullable bool, felder, ursache, name string) {
	t.Helper()
	_, err := w.lies(zeitModell(nullable), `{"Id":1,`+felder+`}`)
	var e *model.EingabeFehler
	var d *model.DatenFehler
	switch {
	case w.eingabe && errors.As(err, &e) && string(e.Ursache) == ursache && e.Ort == w.ort+"/"+name:
	case !w.eingabe && errors.As(err, &d) && string(d.Ursache) == ursache && d.Ort == w.ort+"/"+name:
	default:
		t.Errorf("%s %s: %v, erwartet %s an %s/%s", w.name, felder, err, ursache, w.ort, name)
	}
}

// TestZeitwertFehler führt ungültige Datenformen, Fehlerpaare, null und Marker an allen neun Wegen (SPEC-172 Nr. 4, 8 und 9).
func TestZeitwertFehler(t *testing.T) {
	wege := zeitLesewege()
	mitEscape := `"` + string([]byte{92, 117, 48, 48, 53, 98}) + `REDACTED]"`
	for _, w := range wege {
		zeitFehlformen(t, w, mitEscape)
		zeitPruefeWert(t, []zeitLeseweg{w}, true, "null", model.Wert{Art: model.ArtNull})
		zeitPruefeFehler(t, w, false, `"Zeit":null`, "null", "Zeit")
		if w.eingabe {
			zeitPruefeFehler(t, w, true, `"Zeit":"[REDACTED]"`, "wert", "Zeit")
		} else {
			zeitPruefeWert(t, []zeitLeseweg{w}, true, `"[REDACTED]"`, model.Wert{Art: model.ArtRedigiert})
		}
		zeitFehlerfolge(t, w)
	}
}

func zeitFehlformen(t *testing.T, w zeitLeseweg, mitEscape string) {
	t.Helper()
	for _, typ := range []string{"1", "true", "false", "{}", "[]"} {
		zeitPruefeFehler(t, w, true, `"Zeit":`+typ, "typ", "Zeit")
	}
	for _, zeit := range []string{
		"", "/Date()/", "/Date(+1)/", "/Date(-0)/", "/Date(01)/", "/Date(0+0060)/", "/Date(0-2400)/", "/Date(0+05:30)/",
		"/Date(-62135596800001)/", "/Date(253402300800000)/", "/Date(-62135596800000-0001)/", "/Date(253402300799999+0001)/",
		"0000-01-01T00:00", "10000-01-01T00:00", "0001-01-01T00:00+00:01", "9999-12-31T23:59:59-00:01",
		"2024-00-01T00:00", "2024-13-01T00:00", "2024-02-00T00:00", "2024-02-30T00:00", "2023-02-29T00:00",
		"2024-02-29T24:00", "2024-02-29T23:60", "2024-02-29T23:59:60", "2024-02-29T23:59.1",
		"2024-02-29T23:59:59.", "2024-02-29T23:59:59.1234567891234", "2024-02-29t23:59", "2024-02-29T23:59z",
		"2024-02-29T23:59+0530", "2024-02-29T23:59+24:00", "2024-02-29T23:59-00:60", "2024-02-29T23:59+5:30",
	} {
		zeitPruefeFehler(t, w, true, `"Zeit":`+strconv.Quote(zeit), "wert", "Zeit")
	}
	zeitPruefeFehler(t, w, true, `"Zeit":`+mitEscape, "wert", "Zeit")
}

func zeitFehlerfolge(t *testing.T, w zeitLeseweg) {
	t.Helper()
	faelle := []struct{ name, roh, ursache string }{
		{"Zeit", "null", "null"}, {"Zeit", "true", "typ"}, {"Zeit", `""`, "wert"},
		{"Weitere", "true", "typ"}, {"Weitere", `""`, "wert"},
	}
	for _, a := range faelle {
		for _, b := range faelle {
			if a.name == b.name {
				continue
			}
			felder := strconv.Quote(a.name) + ":" + a.roh + "," + strconv.Quote(b.name) + ":" + b.roh
			zeitPruefeFehler(t, w, false, felder, a.ursache, a.name)
		}
	}
}

// TestZeitwertAlteDeklaration führt den bisherigen Zeittyp neben der Deklaration mit Versatz.
func TestZeitwertAlteDeklaration(t *testing.T) {
	m := zeitModell(true)
	want := []model.PropertyWert{
		{Name: "Id", Wert: model.Wert{Art: model.ArtInt32, Text: "1"}},
		{Name: "Zeit", Wert: zeitkonkret("2026-01-02T03:04:05.123456789123", "+04:00")},
		{Name: "AlteZeit", Wert: model.Wert{Art: model.ArtDateTimeOffset, Text: "1970-01-01T00:00:00.001Z"}},
	}
	for _, w := range zeitLesewege() {
		felder := `{"Id":1,"Zeit":"2026-01-02T07:04:05.123456789123+04:00","AlteZeit":"/Date(1)/"}`
		props, err := w.lies(m, felder)
		if err != nil || !slices.Equal(props, want) {
			t.Errorf("%s: %v, %v, erwartet %v", w.name, props, err, want)
		}
		for _, falsch := range []string{`"/Date(1+0400)/"`, `"2026-01-02T03:04:05Z"`} {
			zeitPruefeFehler(t, w, true, `"AlteZeit":`+falsch, "wert", "AlteZeit")
		}
	}
}
