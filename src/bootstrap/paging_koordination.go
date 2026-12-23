package bootstrap

import (
	"context"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/support"
)

// pagingKoordination hält die Folgen je gebautem Handle; der Kanal ordnet den Zugriff auch bei abgebrochenem Warten.
type pagingKoordination struct {
	frei   chan struct{}
	folgen model.PagingFolgen
}

func snapshotBlaettern(modus string, d Dienst) bool {
	// Die normalisierte Dienstgröße ist ausschließlich für V2 wirksam (SPEC-139 Nr. 11 h).
	return modus == modusMock && d.PageSize > 0
}

func pagingFuer(k Konfiguration) support.PagingKoordination {
	for _, d := range k.Dienste {
		if snapshotBlaettern(k.Modus, d) {
			p := &pagingKoordination{frei: make(chan struct{}, 1)}
			p.frei <- struct{}{}
			return p
		}
	}
	return nil
}

// Mit wartet auf exklusive Ordnung bis ctx endet. Nach Eintritt zählt das Ergebnis des Callbacks; jeder Rückweg gibt die Ordnung frei.
func (p *pagingKoordination) Mit(ctx context.Context, f func(*model.PagingFolgen) error) error {
	if ctx == nil || f == nil {
		return model.ErrUngueltig
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-p.frei:
	}
	defer func() { p.frei <- struct{}{} }()
	if err := ctx.Err(); err != nil {
		return err
	}
	return f(&p.folgen)
}
