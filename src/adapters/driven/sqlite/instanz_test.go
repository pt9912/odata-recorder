package sqlite_test

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sync/atomic"
	"testing"

	"github.com/pt9912/odata-recorder/src/adapters/driven/sqlite"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
)

func instanzFehler(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestWorkspaceInstanzAltbestand(t *testing.T) {
	ctx := context.Background()
	for _, n := range []int64{0, -1, 1 << 50} {
		d := abbruchBasis(t)
		_, err := d.SQL().Exec("UPDATE workspaces SET rowid = ?", n)
		instanzFehler(t, err)
		w, nr, err := d.Workspaces().GetMitInstanz(ctx, "w")
		instanzFehler(t, err)
		if nr != n {
			t.Fatal(nr, n)
		}
		s, err := d.Snapshots().GetWorkspace(ctx, "w", "sn")
		instanzFehler(t, err)
		s.Name, s.ID = "neu", "neu"
		instanzFehler(t, d.Snapshots().CreateWorkspaceFuerInstanz(ctx, s, n))
		instanzFehler(t, d.Workspaces().Delete(ctx, "w"))
		instanzFehler(t, d.Workspaces().Create(ctx, w))
		got, neu, err := d.Workspaces().GetMitInstanz(ctx, "w")
		instanzFehler(t, err)
		if got != w || neu <= n {
			t.Fatal(got, neu, n)
		}
		if err := d.Snapshots().CreateWorkspaceFuerInstanz(ctx, s, n); !errors.Is(err, outbound.ErrNichtGefunden) {
			t.Fatal(err)
		}
	}
}

func instanzPfad(t *testing.T, d *sqlite.DB) string {
	t.Helper()
	var pfad, name string
	var nr int
	instanzFehler(t, d.SQL().QueryRow("PRAGMA database_list").Scan(&nr, &name, &pfad))
	return pfad
}

func TestWorkspaceInstanzZweiHandles(t *testing.T) {
	for anlage := range 2 {
		for loeschen := range 2 {
			for wieder := range 2 {
				for _, schliessen := range []bool{false, true} {
					t.Run(fmt.Sprintf("%d-%d-%d/neu=%t", anlage, loeschen, wieder, schliessen), func(t *testing.T) {
						pruefeGriffe(t, anlage, loeschen, wieder, schliessen)
					})
				}
			}
		}
	}
}

func pruefeGriffe(t *testing.T, anlage, loeschen, wieder int, schliessen bool) {
	t.Helper()
	ctx := t.Context()
	d := abbruchBasis(t)
	pfad := instanzPfad(t, d)
	w, err := d.Workspaces().Get(ctx, "w")
	instanzFehler(t, err)
	s, err := d.Snapshots().GetWorkspace(ctx, "w", "sn")
	instanzFehler(t, err)
	instanzFehler(t, d.Workspaces().Delete(ctx, "w"))
	instanzFehler(t, d.Close())
	griff := [2]*sqlite.DB{open(t, pfad), open(t, pfad)}
	instanzFehler(t, griff[anlage].Workspaces().Create(ctx, w))
	_, alt, err := griff[1-anlage].Workspaces().GetMitInstanz(ctx, "w")
	instanzFehler(t, err)
	instanzFehler(t, griff[loeschen].Workspaces().Delete(ctx, "w"))
	if schliessen {
		for _, g := range griff {
			instanzFehler(t, g.Close())
		}
		for i := range griff {
			griff[i] = open(t, pfad)
		}
	}
	instanzFehler(t, griff[wieder].Workspaces().Create(ctx, w))
	leser := griff[1-wieder]
	if err := leser.Snapshots().CreateWorkspaceFuerInstanz(ctx, s, alt); !errors.Is(err, outbound.ErrNichtGefunden) {
		t.Fatalf("Snapshot mit alter Instanz %d: %v", alt, err)
	}
	got, neu, err := leser.Workspaces().GetMitInstanz(ctx, "w")
	instanzFehler(t, err)
	if got != w || neu <= alt {
		t.Fatal(got, neu, alt)
	}
	instanzFehler(t, leser.Snapshots().CreateWorkspaceFuerInstanz(ctx, s, neu))
}

func TestWorkspaceInstanzNachRollbackAufAndererVerbindung(t *testing.T) {
	ctx := t.Context()
	d := abbruchBasis(t)
	b := open(t, instanzPfad(t, d))
	w, err := d.Workspaces().Get(ctx, "w")
	instanzFehler(t, err)
	w.ID = "probe"
	stop := errors.New("stop")
	var reserviert int64
	err = d.WithWorkspaceTransaction(ctx, func(s outbound.WorkspaceStores) error {
		instanzFehler(t, s.Workspaces.Create(ctx, w))
		_, nr, err := s.Workspaces.GetMitInstanz(ctx, w.ID)
		instanzFehler(t, err)
		reserviert = nr
		return stop
	})
	if err != stop {
		t.Fatal(err)
	}
	instanzFehler(t, b.Workspaces().Create(ctx, w))
	_, neu, err := b.Workspaces().GetMitInstanz(ctx, w.ID)
	instanzFehler(t, err)
	andere := abbruchBasis(t)
	_, fremd, err := andere.Workspaces().GetMitInstanz(ctx, "w")
	instanzFehler(t, err)
	if neu <= reserviert || fremd <= neu {
		t.Fatalf("reserviert %d, zweiter Griff %d, zweite Datei %d", reserviert, neu, fremd)
	}
}

func TestWorkspaceInstanzGrenze(t *testing.T) {
	ctx := context.Background()
	for _, wert := range []int64{0, math.MaxInt64 - 1, math.MaxInt64} {
		d := abbruchBasis(t)
		w, err := d.Workspaces().Get(ctx, "w")
		instanzFehler(t, err)
		_, err = d.SQL().Exec("UPDATE workspaces SET rowid = ?", wert)
		instanzFehler(t, err)
		var grenze atomic.Int64
		w.ID = "neu"
		if wert != math.MaxInt64 {
			instanzFehler(t, d.Workspaces().ErstelleMitGrenze(ctx, w, &grenze))
			_, nr, err := d.Workspaces().GetMitInstanz(ctx, w.ID)
			instanzFehler(t, err)
			if nr != wert+1 || grenze.Load() != nr {
				t.Fatal(nr, wert, grenze.Load())
			}
		}
		if wert == math.MaxInt64 {
			if err := d.Workspaces().ErstelleMitGrenze(ctx, w, &grenze); err == nil || grenze.Load() != 0 {
				t.Fatal(err, grenze.Load())
			}
		}
		if wert >= math.MaxInt64-1 {
			var sicherung atomic.Int64
			instanzFehler(t, d.Workspaces().LoescheMitGrenze(ctx, "w", &sicherung))
			if sicherung.Load() != wert {
				t.Fatal(sicherung.Load(), wert)
			}
		}
		grenze.Store(math.MaxInt64)
		w.ID = "weiter"
		for range 2 {
			err = d.Workspaces().ErstelleMitGrenze(ctx, w, &grenze)
			if err == nil || errors.Is(err, model.ErrUngueltig) || grenze.Load() != math.MaxInt64 {
				t.Fatal(err, grenze.Load())
			}
			if _, err := d.Workspaces().Get(ctx, w.ID); !errors.Is(err, outbound.ErrNichtGefunden) {
				t.Fatal(err)
			}
		}
	}
}

func TestWorkspaceInstanzRollback(t *testing.T) {
	ctx := context.Background()
	d := abbruchBasis(t)
	w, alt, err := d.Workspaces().GetMitInstanz(ctx, "w")
	instanzFehler(t, err)
	var reserviert int64
	stop := errors.New("stop")
	err = d.WithWorkspaceTransaction(ctx, func(s outbound.WorkspaceStores) error {
		instanzFehler(t, s.Workspaces.Delete(ctx, "w"))
		instanzFehler(t, s.Workspaces.Create(ctx, w))
		_, nr, err := s.Workspaces.GetMitInstanz(ctx, "w")
		instanzFehler(t, err)
		reserviert = nr
		return stop
	})
	if err != stop {
		t.Fatal(err)
	}
	_, nach, err := d.Workspaces().GetMitInstanz(ctx, "w")
	instanzFehler(t, err)
	if nach != alt || reserviert <= alt {
		t.Fatal(nach, alt, reserviert)
	}
	w.ID = "weiter"
	instanzFehler(t, d.Workspaces().Create(ctx, w))
	_, neu, err := d.Workspaces().GetMitInstanz(ctx, w.ID)
	instanzFehler(t, err)
	if neu <= reserviert {
		t.Fatal(neu, reserviert)
	}
}

func TestWorkspaceInstanzSavepoint(t *testing.T) {
	ctx := context.Background()
	d := abbruchBasis(t)
	w, _, err := d.Workspaces().GetMitInstanz(ctx, "w")
	instanzFehler(t, err)
	w.ID = "probe"
	var grenze atomic.Int64
	_, err = d.SQL().Exec("CREATE TRIGGER sperre BEFORE INSERT ON workspaces BEGIN SELECT RAISE(FAIL,'sperre'); END")
	instanzFehler(t, err)
	var verbraucht int64
	instanzFehler(t, d.WithWorkspaceTransaction(ctx, func(s outbound.WorkspaceStores) error {
		adapter := s.Workspaces.(*sqlite.WorkspaceRepository)
		if err := adapter.ErstelleMitGrenze(ctx, w, &grenze); err == nil {
			t.Fatal("Anlage trotz Trigger")
		}
		verbraucht = grenze.Load()
		if verbraucht <= 0 {
			t.Fatal(verbraucht)
		}
		_, err := s.Workspaces.Advance(ctx, "w", 0)
		return err
	}))
	_, err = d.SQL().Exec("DROP TRIGGER sperre")
	instanzFehler(t, err)
	instanzFehler(t, d.Workspaces().ErstelleMitGrenze(ctx, w, &grenze))
	_, nr, err := d.Workspaces().GetMitInstanz(ctx, "probe")
	instanzFehler(t, err)
	if nr != verbraucht+1 {
		t.Fatal(nr, verbraucht)
	}
	alt, err := d.Workspaces().Get(ctx, "w")
	instanzFehler(t, err)
	if alt.Revision != 1 {
		t.Fatal(alt)
	}
}

func TestWorkspaceInstanzSicherung(t *testing.T) {
	ctx := context.Background()
	d := abbruchBasis(t)
	var grenze atomic.Int64
	_, err := d.SQL().Exec("UPDATE workspaces SET rowid = 771")
	instanzFehler(t, err)
	stop := errors.New("stop")
	err = d.WithWorkspaceTransaction(ctx, func(s outbound.WorkspaceStores) error {
		adapter := s.Workspaces.(*sqlite.WorkspaceRepository)
		instanzFehler(t, adapter.LoescheMitGrenze(ctx, "w", &grenze))
		return stop
	})
	if err != stop || grenze.Load() != 771 {
		t.Fatal(err, grenze.Load())
	}
	_, nr, err := d.Workspaces().GetMitInstanz(ctx, "w")
	instanzFehler(t, err)
	if nr != 771 {
		t.Fatal(nr)
	}
	grenze.Store(772)
	instanzFehler(t, d.Workspaces().LoescheMitGrenze(ctx, "w", &grenze))
	if grenze.Load() != 772 {
		t.Fatal(grenze.Load())
	}
}
