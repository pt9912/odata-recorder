package workspace

import (
	"context"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
)

// Reset setzt den Workspace id auf seine Baseline zurück (SPEC-129 Nr. 10): Workspace lesen, Baseline
// und Manifest lesen, dann eine Transaktion mit GetMitInstanz, Entities.ReplaceAll, Links.ReplaceAll, ResetAll und Advance. Die Revision wächst
// bei jedem Aufruf um 1; ein Fehler vor oder in der Transaktion lässt den Zustand unverändert.
func (v *Verwaltung) Reset(ctx context.Context, id string) (model.Workspace, error) {
	if ctx == nil {
		return model.Workspace{}, ctxNil()
	}
	var ergebnis model.Workspace
	err := v.mitPaging(ctx, func(p *model.PagingFolgen) error {
		var err error
		ergebnis, err = v.reset(ctx, id)
		if err == nil && p != nil {
			p.VerwirfDienst(ergebnis.ServiceID)
		}
		return err
	})
	if err != nil {
		return model.Workspace{}, err
	}
	return ergebnis, nil
}

func (v *Verwaltung) reset(ctx context.Context, id string) (model.Workspace, error) {
	w, instanz, err := v.k.Workspaces.GetMitInstanz(ctx, id)
	if err != nil {
		return model.Workspace{}, mitCode(err, outbound.GegenstandWorkspace)
	}
	_, eintraege, links, err := v.baseline(ctx, w.BaselineSnapshotID)
	if err != nil {
		return model.Workspace{}, err
	}
	state := abbilden(id, eintraege)
	var ergebnis model.Workspace
	err = v.transaktion(ctx, func(s outbound.WorkspaceStores) error {
		aktuell, jetzigeInstanz, err := s.Workspaces.GetMitInstanz(ctx, id)
		if err != nil {
			return mitCode(err, outbound.GegenstandWorkspace)
		}
		if jetzigeInstanz != instanz {
			return mitCode(outbound.ErrNichtGefunden, outbound.GegenstandWorkspace)
		}
		if err := s.Entities.ReplaceAll(ctx, id, state); err != nil {
			return mitCode(err, outbound.GegenstandWorkspace)
		}
		if err := s.Links.ReplaceAll(ctx, id, links); err != nil {
			return mitCode(err, outbound.GegenstandWorkspace)
		}
		if err := s.Cursors.ResetAll(ctx, id); err != nil {
			return mitCode(err, outbound.GegenstandWorkspace)
		}
		revision, err := s.Workspaces.Advance(ctx, id, aktuell.Revision)
		if err != nil {
			return mitCode(err, outbound.GegenstandWorkspace)
		}
		aktuell.Revision = revision
		ergebnis = aktuell
		return nil
	})
	if err != nil {
		return model.Workspace{}, err
	}
	return ergebnis, nil
}
