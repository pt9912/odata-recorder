package model

import (
	"slices"
	"strings"
)

const (
	// MaxPagingEntities begrenzt W bei Snapshot (SPEC-177 Nr. 6 a).
	MaxPagingEntities = 300000
	maxPagingFolgen   = 8
)

// PagingBindung trägt die bereits aufgelösten Namen und den Fingerabdruck der übrigen Rohquery (SPEC-177 Nr. 6 a/e).
type PagingBindung struct {
	DienstID, WorkspaceID, Set string
	Fingerabdruck              [32]byte
}

// PagingFolge ist die gebildete projizierte Folge eines erfolgreichen Erstaufrufs.
type PagingFolge struct {
	Bindung  PagingBindung
	Kennung  string
	Entities []Entity
	Coverage CoverageStatus
}

// PagingSeite ist die eigenständige Kopie einer angenommenen Seite samt Länge der gehaltenen Folge und Coverage.
type PagingSeite struct {
	Entities []Entity
	Anzahl   int
	Coverage CoverageStatus
}

// PagingFolgen hält je Dienst die Folgen in Veröffentlichungsfolge. Der Nullwert ist leer; Zugriff nur innerhalb von Mit.
type PagingFolgen struct {
	jeDienst map[string][]PagingFolge
}

func (b PagingBindung) gueltig() bool {
	return b.DienstID != "" && b.WorkspaceID != "" && b.Set != ""
}

func pagingKennungGueltig(id string) bool {
	if len(id) != 36 || !strings.HasPrefix(id, "pgf-") {
		return false
	}
	for _, c := range []byte(id[4:]) {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

func pagingGroesseGueltig(g int) bool { return g >= 1 && g <= 1000 }

// PruefeKennung prüft die Form und die freie Kennung desselben Dienstes vor dem Schreiber.
func (p *PagingFolgen) PruefeKennung(dienst, kennung string) error {
	if dienst == "" || !pagingKennungGueltig(kennung) || slices.ContainsFunc(p.jeDienst[dienst], func(f PagingFolge) bool { return f.Kennung == kennung }) {
		return ErrUngueltig
	}
	return nil
}

// KopierePagingEntities kopiert die strukturellen Entity-Werte samt sämtlichen Listen (SPEC-177 Nr. 6 e/i).
func KopierePagingEntities(es []Entity) []Entity {
	kopie := slices.Clone(es)
	for i := range kopie {
		kopie[i].Properties = slices.Clone(kopie[i].Properties)
		kopie[i].Uebersprungen = slices.Clone(kopie[i].Uebersprungen)
		kopie[i].Erweiterungen = nil
	}
	return kopie
}

// Veroeffentliche übernimmt eine vollständige Folge nach Prüfung aller Modellargumente und verdrängt ggf. die älteste Folge desselben Dienstes.
func (p *PagingFolgen) Veroeffentliche(f PagingFolge, groesse int) error {
	if !f.Bindung.gueltig() || !pagingGroesseGueltig(groesse) || len(f.Entities) <= groesse || len(f.Entities) > MaxPagingEntities ||
		!slices.Contains(AlleCoverageStatus(), f.Coverage) {
		return ErrUngueltig
	}
	for _, e := range f.Entities {
		if len(e.Erweiterungen) > 0 {
			return ErrUngueltig
		}
	}
	if err := p.PruefeKennung(f.Bindung.DienstID, f.Kennung); err != nil {
		return err
	}
	f.Entities = KopierePagingEntities(f.Entities)
	if p.jeDienst == nil {
		p.jeDienst = make(map[string][]PagingFolge)
	}
	folgen := p.jeDienst[f.Bindung.DienstID]
	if len(folgen) == maxPagingFolgen {
		folgen = slices.Delete(folgen, 0, 1)
	}
	p.jeDienst[f.Bindung.DienstID] = append(folgen, f)
	return nil
}

// NehmeAn trennt Programmfehler der aufgelösten Bindungs-/Größenangaben vom ungültigen Folgetoken und liefert eine eigenständige Seite.
func (p *PagingFolgen) NehmeAn(bindung PagingBindung, kennung string, position, groesse int) (PagingSeite, bool, error) {
	if !bindung.gueltig() || !pagingGroesseGueltig(groesse) {
		return PagingSeite{}, false, ErrUngueltig
	}
	if !pagingKennungGueltig(kennung) || position < 0 {
		return PagingSeite{}, false, nil
	}
	for _, f := range p.jeDienst[bindung.DienstID] {
		if f.Kennung == kennung && f.Bindung == bindung && position < len(f.Entities) {
			ende := min(position+groesse, len(f.Entities))
			return PagingSeite{Entities: KopierePagingEntities(f.Entities[position:ende]), Anzahl: len(f.Entities), Coverage: f.Coverage}, true, nil
		}
	}
	return PagingSeite{}, false, nil
}

// VerwirfDienst entfernt alle Folgen des bestätigten Dienstes.
func (p *PagingFolgen) VerwirfDienst(dienst string) { delete(p.jeDienst, dienst) }

// VerwirfWorkspace entfernt die Folgen dieser Kennung über die Dienstbestände hinweg.
func (p *PagingFolgen) VerwirfWorkspace(workspace string) {
	for dienst, folgen := range p.jeDienst {
		folgen = slices.DeleteFunc(folgen, func(f PagingFolge) bool { return f.Bindung.WorkspaceID == workspace })
		if len(folgen) == 0 {
			delete(p.jeDienst, dienst)
		} else {
			p.jeDienst[dienst] = folgen
		}
	}
}
