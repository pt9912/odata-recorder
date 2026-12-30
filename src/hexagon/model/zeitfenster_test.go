package model_test

import (
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

func TestZeitfensterSchnitt(t *testing.T) {
	const heute = "2026-03-02"
	f := model.Datum{Gesetzt: true, Text: "2026-03-01"}
	b := model.Datum{Gesetzt: true, Text: "2026-03-03"}
	for _, fall := range []struct {
		z        model.ZeitOptionen
		von, bis string
	}{
		{model.ZeitOptionen{}, heute, heute},
		{model.ZeitOptionen{AsOfDate: b}, b.Text, b.Text},
		{model.ZeitOptionen{FromDate: f}, f.Text, f.Text},
		{model.ZeitOptionen{ToDate: b}, "", b.Text},
		{model.ZeitOptionen{FromDate: f, ToDate: b}, f.Text, b.Text},
	} {
		tage := []string{"", "2026-02-28", f.Text, heute, b.Text, "2026-03-04"}
		for _, start := range tage {
			for _, ende := range tage {
				want := (start == "" || start <= fall.bis) && (ende == "" || ende >= fall.von)
				if got := fall.z.Schneidet(start, ende, heute); got != want {
					t.Errorf("%+v bei %q bis %q: %t, erwartet %t", fall.z, start, ende, got, want)
				}
			}
		}
	}
}

func TestKalendertag(t *testing.T) {
	for _, fall := range []struct {
		w        model.Wert
		typ, tag string
		gueltig  bool
	}{
		{model.Wert{Art: model.ArtNull}, "Edm.Date", "", true},
		{model.Wert{Art: model.ArtDate, Text: "2024-02-29"}, "Edm.Date", "2024-02-29", true},
		{model.Wert{Art: model.ArtDate, Text: "2025-02-29"}, "Edm.Date", "", false},
		{model.Wert{Art: model.ArtDate, Text: "0000-01-01"}, "Edm.Date", "", false},
		{model.Wert{Art: model.ArtDateTimeOffset, Text: "2026-12-03T23:30:00Z"}, "Edm.DateTimeOffset", "2026-12-03", true},
		{model.Wert{Art: model.ArtDateTimeOffset, Text: "2026-12-03T23:30:00+02:00"}, "Edm.DateTimeOffset", "", false},
		{model.Wert{Art: model.ArtDate, Text: "2026-01-01"}, "Edm.DateTimeOffset", "", false},
		{model.Wert{Art: model.ArtString, Text: "2026-01-01"}, "Edm.Date", "", false},
	} {
		got, err := model.Kalendertag(fall.w, fall.typ)
		if got != fall.tag || (err == nil) != fall.gueltig {
			t.Errorf("%+v %s ergibt %q, %v", fall.w, fall.typ, got, err)
		}
	}
}

func TestGestaffelt(t *testing.T) {
	grenzen := []model.Property{
		{},
		{EdmType: "Edm.String"},
		{EdmType: "Edm.DateTimeOffset", VersatzErhalten: true},
		{EdmType: "Edm.DateTimeOffset"},
		{EdmType: "Edm.Date"},
	}
	for i, start := range grenzen {
		for j, ende := range grenzen {
			var typ model.EntityType
			if start.EdmType != "" {
				start.Name = "startDate"
				typ.Properties = append(typ.Properties, start)
			}
			if ende.EdmType != "" {
				ende.Name = "endDate"
				typ.Properties = append(typ.Properties, ende)
			}
			if got, want := typ.Gestaffelt(), i >= 3 && j >= 3; got != want {
				t.Errorf("Grenzen %+v: gestaffelt=%v, erwartet %v", typ.Properties, got, want)
			}
		}
	}
}
