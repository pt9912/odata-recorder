package mock

import (
	"time"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

func zeitFehler(roh string) error {
	return optionBlaettern(blaetterOrt(roh, "asOfDate", "fromDate", "toDate"))
}

// Die Maske und jede Beobachtung gelten für die gesamte Eingabe vor dem Zeitschnitt (SPEC-178 Nr. 3).
func (m *Mocker) zeitfenster(l lauf, entities []model.Entity, bekannt func(string) bool) ([]model.Entity, error) {
	tage, err := beobachteteGrenzen(l.typ, entities, bekannt)
	if err != nil {
		return nil, err
	}
	if _, err := model.FuehreAus(l.typ, entities, model.Optionen{}, bekannt); err != nil {
		return nil, mitCode(model.CodeE9001, err)
	}
	heute := ""
	if !l.u.Zeit.Angegeben() {
		heute, err = m.heutigerTag()
		if err != nil {
			return nil, err
		}
	}
	fenster := make([]model.Entity, 0, len(entities))
	for i, paar := range tage {
		if l.u.Zeit.Schneidet(paar[0], paar[1], heute) {
			fenster = append(fenster, entities[i])
		}
	}
	return fenster, nil
}

func (m *Mocker) heutigerTag() (string, error) {
	jetzt := m.k.Uhr.Now().UTC()
	ort := jetzt.In(m.k.Zeitzone)
	if jetzt.IsZero() || jetzt.Year() < 1 || jetzt.Year() > 9999 || ort.Year() < 1 || ort.Year() > 9999 {
		return "", mitCode(model.CodeE9001, model.ErrUngueltig)
	}
	return ort.Format(time.DateOnly), nil
}

// Eine fehlende Beobachtung an einer der beiden Grenzen hat Vorrang vor jeder Datumsprüfung.
func beobachteteGrenzen(typ model.EntityType, entities []model.Entity, bekannt func(string) bool) ([][2]string, error) {
	namen := [2]string{"startDate", "endDate"}
	var typen [2]string
	for _, p := range typ.Properties {
		for i, name := range namen {
			if p.Name == name {
				typen[i] = p.EdmType
			}
		}
	}
	werte := make([][2]model.Wert, len(entities))
	for j, name := range namen {
		if bekannt != nil && !bekannt(name) {
			return nil, mitCode(model.CodeE6003, nil)
		}
		for i, e := range entities {
			w, ok := zeitWert(e, name)
			if !ok {
				return nil, mitCode(model.CodeE6003, nil)
			}
			werte[i][j] = w
		}
	}
	return kanonischeGrenzen(werte, typen)
}

func kanonischeGrenzen(werte [][2]model.Wert, typen [2]string) ([][2]string, error) {
	tage := make([][2]string, len(werte))
	for i, paar := range werte {
		for j, w := range paar {
			tag, err := model.Kalendertag(w, typen[j])
			if err != nil {
				return nil, mitCode(model.CodeE9001, err)
			}
			tage[i][j] = tag
		}
	}
	return tage, nil
}

func zeitWert(e model.Entity, name string) (model.Wert, bool) {
	for _, p := range e.Properties {
		if p.Name == name {
			return p.Wert, p.Wert.Art != model.ArtRedigiert
		}
	}
	return model.Wert{}, false
}
