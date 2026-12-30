package urlparserv2

import (
	"time"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

func zeitIndex(idx int) bool {
	return idx == optAsOfDate || idx == optFromDate || idx == optToDate
}

// SPEC-178 Nr. 1 ordnet den Fehler der späteren Option zu.
func leseZeitoption(idx int, wert, ort string, z *model.ZeitOptionen) error {
	tag, err := time.Parse(time.DateOnly, wert)
	if err != nil || tag.Year() == 0 || tag.Format(time.DateOnly) != wert {
		return fehler(model.URLWert, ort)
	}
	datum := model.Datum{Gesetzt: true, Text: wert}
	switch idx {
	case optAsOfDate:
		if z.FromDate.Gesetzt || z.ToDate.Gesetzt {
			return fehler(model.URLWert, ort)
		}
		z.AsOfDate = datum
	case optFromDate:
		if z.AsOfDate.Gesetzt || z.ToDate.Gesetzt && wert > z.ToDate.Text {
			return fehler(model.URLWert, ort)
		}
		z.FromDate = datum
	case optToDate:
		if z.AsOfDate.Gesetzt || z.FromDate.Gesetzt && wert < z.FromDate.Text {
			return fehler(model.URLWert, ort)
		}
		z.ToDate = datum
	}
	return nil
}
