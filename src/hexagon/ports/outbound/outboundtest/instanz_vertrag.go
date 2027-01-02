package outboundtest

import (
	"context"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
)

// RunInstanzVertrag prüft SPEC-108 Nr. 2, 3, 5 und 13 über beide Zugriffswege.
func RunInstanzVertrag(t *testing.T, neu Neu) {
	ctx := context.Background()
	v := wsBasis(t, neu)
	w := arbeitsraum("w", 0)
	s := arbeitsraumSnapshot("sn", "d", "w", "n", 0)
	for _, id := range []string{"", "w"} {
		for _, c := range []context.Context{ctx, abgebrochen()} {
			got, nr, err := v.Workspaces.GetMitInstanz(c, id)
			want := outbound.ErrNichtGefunden
			if c.Err() != nil {
				want = c.Err()
			}
			erwarte(t, err, want)
			if got != (model.Workspace{}) || nr != 0 {
				t.Fatal("Teilergebnis")
			}
			erwarte(t, v.Snapshots.CreateWorkspaceFuerInstanz(c, s, 0), want)
			erwarte(t, v.Snapshots.CreateWorkspaceFuerInstanz(c, model.WorkspaceSnapshot{}, 0), model.ErrUngueltig)
		}
	}
	ok(t, v.Workspaces.Create(ctx, w))
	got, alt, err := v.Workspaces.GetMitInstanz(ctx, "w")
	ok(t, err)
	if got != w || alt <= 0 {
		t.Fatal(got, alt)
	}
	_, err = v.Workspaces.Advance(ctx, "w", 0)
	ok(t, err)
	got, nr, err := v.Workspaces.GetMitInstanz(ctx, "w")
	ok(t, err)
	if got.Revision != 1 || nr != alt {
		t.Fatal(got, nr)
	}
	ok(t, v.Workspaces.Delete(ctx, "w"))
	ok(t, v.Workspaces.Create(ctx, w))
	got, nr, err = v.Workspaces.GetMitInstanz(ctx, "w")
	ok(t, err)
	if got != w || nr <= alt {
		t.Fatal(got, nr, alt)
	}
	for _, fremd := range []int64{alt, 0, -1, nr + (1 << 32), -1 << 63, 1<<63 - 1} {
		erwarte(t, v.Snapshots.CreateWorkspaceFuerInstanz(ctx, s, fremd), outbound.ErrNichtGefunden)
		erwarte(t, v.Snapshots.CreateWorkspaceFuerInstanz(abgebrochen(), s, fremd), context.Canceled)
	}
	ok(t, v.Snapshots.CreateWorkspaceFuerInstanz(ctx, s, nr))
	erwarte(t, v.Snapshots.CreateWorkspaceFuerInstanz(ctx, s, nr), outbound.ErrBereitsVorhanden)
	erwarte(t, v.Snapshots.CreateWorkspaceFuerInstanz(ctx, s, alt), outbound.ErrNichtGefunden)
	s.ServiceID = "fremd"
	erwarte(t, v.Snapshots.CreateWorkspaceFuerInstanz(ctx, s, nr), outbound.ErrFremderService)
	erwarte(t, v.Snapshots.CreateWorkspaceFuerInstanz(ctx, s, alt), outbound.ErrNichtGefunden)
}
