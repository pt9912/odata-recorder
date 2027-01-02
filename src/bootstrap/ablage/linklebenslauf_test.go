package ablage_test

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"reflect"
	"testing"

	"github.com/pt9912/odata-recorder/src/bootstrap/bootstraptest"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/support/supporttest"
	"github.com/pt9912/odata-recorder/src/hexagon/services/workspace"
)

// Die Baseline hat eine teilweise belegte Richtung. Erst der Workspace kennt auch die Gegenrichtung.
func linkBaseline(t *testing.T, d *wsDatei) {
	t.Helper()
	ctx := context.Background()
	bootstraptest.Must(t, d.db.Metadata().Create(ctx, model.Service{ID: "v2", ServiceRoot: "/v2", ODataVersion: "2.0"}))
	bootstraptest.Must(t, d.db.Sessions().Create(ctx, model.Session{ID: "ses-v2", ServiceID: "v2", CreatedAt: wsT0(), Status: model.SessionOpen}))
	bootstraptest.Must(t, d.db.Sessions().SetStatus(ctx, "ses-v2", model.SessionComplete))
	nachweis := []any{map[string]any{
		"source_entity_set": "Categories", "source_typed_key": "Id=1", "navigation": "Products",
		"target_entity_set": "Products", "target_typed_keys": []string{"Id=2"}, "status": "partial",
		"provenance": []any{map[string]any{"exchange_id": "ex-v2", "sequence_no": 1, "session_id": "ses-v2"}},
	}}
	publiziereLinkBaseline(t, d, "bsl-v2", wsStandard(), nachweis)
}

func publiziereLinkBaseline(t *testing.T, d *wsDatei, id string, es []wsEntity, nachweis []any) {
	t.Helper()
	ctx := t.Context()
	var manifest map[string]any
	bootstraptest.Must(t, json.Unmarshal(bootstraptest.Manifest(id, es), &manifest))
	hash := wsMetadatenHash(id)
	manifest["service_id"] = "v2"
	manifest["metadata_hash"] = hash
	manifest["source_session_ids"] = []string{"ses-v2"}
	if len(nachweis) != 0 {
		manifest["link_evidence"] = nachweis
	}
	b, err := json.Marshal(manifest)
	bootstraptest.Must(t, err)
	snap := wsBaselineSnapshot(id, d.blob(b))
	snap.MetadataHash, snap.ServiceID = hash, "v2"
	_, neu, err := d.db.Imports().Publish(ctx, model.Publication{
		Import:   model.Import{ID: "imp-" + id, RequestHash: "req-" + id, BaselineSnapshotID: snap.ID, ServiceID: "v2", CreatedAt: wsT0(), ReportJSON: "{}"},
		Snapshot: snap, SourceSessionIDs: []string{"ses-v2"},
	})
	bootstraptest.Must(t, err)
	if !neu {
		t.Fatal("Baseline bereits vorhanden")
	}
}

func TestLinklebenslaufSQLite(t *testing.T) {
	ctx := context.Background()
	d := wsNeueDatei(t)
	linkBaseline(t, d)
	snap, _ := snDienst(t, d, d.waechter)
	const id = "ws-v2"
	hin := model.Linkzustand{QuellSet: "Categories", Quellschluessel: "Id=1", Navigation: "Products",
		ZielSet: "Products", Zielschluessel: []string{"Id=2"}, Status: model.LinkPartial}
	zurueck := model.Linkzustand{QuellSet: "Products", Quellschluessel: "Id=2", Navigation: "Category",
		ZielSet: "Categories", Zielschluessel: []string{}, Status: model.LinkComplete}
	pruefe := func(soll ...model.Linkzustand) {
		t.Helper()
		es, links, err := d.db.Links().ListMitLinks(ctx, id)
		bootstraptest.Must(t, err)
		if len(es) != len(wsStandard()) || !reflect.DeepEqual(links, soll) {
			t.Fatalf("%d Entities und Links %+v, erwartet %+v", len(es), links, soll)
		}
	}
	_, err := d.dienst.Create(ctx, "bsl-v2", id)
	bootstraptest.Must(t, err)
	pruefe(hin)
	bootstraptest.Must(t, d.db.WithWorkspaceTransaction(ctx, func(s outbound.WorkspaceStores) error {
		if err := s.Links.Setze(ctx, id, zurueck); err != nil {
			return err
		}
		_, err := s.Workspaces.Advance(ctx, id, 0)
		return err
	}))
	pruefe(hin, zurueck)
	s, err := snap.Create(ctx, id, "beide")
	bootstraptest.Must(t, err)
	_, err = d.dienst.Reset(ctx, id)
	bootstraptest.Must(t, err)
	pruefe(hin)
	_, err = d.dienst.Restore(ctx, id, s.ID)
	bootstraptest.Must(t, err)
	pruefe(hin, zurueck)
	_, err = d.dienst.Delete(ctx, id)
	bootstraptest.Must(t, err)
	if _, _, err := d.db.Links().ListMitLinks(ctx, id); !errors.Is(err, outbound.ErrNichtGefunden) {
		t.Fatalf("Linkbestand nach dem Löschen: %v", err)
	}
}

// wiederanlageTx ersetzt den Workspace nach der Manifestprüfung vor Beginn der Schreibtransaktion.
type wiederanlageTx struct {
	outbound.WorkspaceTransactor
	wechsel func()
}

func (h wiederanlageTx) WithWorkspaceTransaction(ctx context.Context, f func(outbound.WorkspaceStores) error) error {
	h.wechsel()
	return h.WorkspaceTransactor.WithWorkspaceTransaction(ctx, f)
}

func TestWorkspaceWiederanlageSQLite(t *testing.T) {
	for _, op := range []string{"Reset", "Restore", "Snapshot"} {
		for _, baseline := range []string{"bsl-v2", "bsl-andere"} {
			t.Run(op+"/"+baseline, func(t *testing.T) {
				pruefeWiederanlage(t, op, baseline)
			})
		}
	}
}

func pruefeWiederanlage(t *testing.T, op, baseline string) {
	t.Helper()
	ctx := t.Context()
	d := wsNeueDatei(t)
	linkBaseline(t, d)
	if baseline != "bsl-v2" {
		publiziereLinkBaseline(t, d, baseline, wsAndere(), nil)
	}
	const id = "ws-v2"
	alt, err := d.dienst.Create(ctx, "bsl-v2", id)
	bootstraptest.Must(t, err)
	var neu model.Workspace
	var entities []model.EntityState
	var links []model.Linkzustand
	wechsel := func() {
		_, err := d.dienst.Delete(ctx, id)
		bootstraptest.Must(t, err)
		neu, err = d.dienst.Create(ctx, baseline, id)
		bootstraptest.Must(t, err)
		if baseline == "bsl-v2" && neu != alt {
			t.Fatalf("sichtbare Felder der Wiederanlage weichen ab: %+v und %+v", neu, alt)
		}
		entities, links, err = d.db.Links().ListMitLinks(ctx, id)
		bootstraptest.Must(t, err)
	}
	w, err := workspace.New(workspace.Konfig{
		Workspaces: d.db.Workspaces(), Transaktion: wiederanlageTx{d.db, wechsel}, Snapshots: d.db.Snapshots(),
		Blobs: d.waechter, Dienste: d.db.Metadata(), Wartung: d.wartung, Uhr: d.uhr, IDs: supporttest.NewFestIDs(),
		Log: slog.New(slog.DiscardHandler), Audit: supporttest.NewFakeAudit(),
	})
	bootstraptest.Must(t, err)
	switch op {
	case "Reset":
		_, err = w.Reset(ctx, id)
	case "Restore":
		snap, _ := snDienst(t, d, d.waechter)
		s, e := snap.Create(ctx, id, "vorher")
		bootstraptest.Must(t, e)
		_, err = w.Restore(ctx, id, s.ID)
	case "Snapshot":
		snap, _ := snDienst(t, d, hakenBlobs{d.waechter, wechsel})
		_, err = snap.Create(ctx, id, "vorher")
	}
	wsCode(t, err, model.CodeE7001)
	stand, err := d.dienst.Get(ctx, id)
	bootstraptest.Must(t, err)
	es, ls, err := d.db.Links().ListMitLinks(ctx, id)
	bootstraptest.Must(t, err)
	snaps, err := d.db.Snapshots().ListWorkspace(ctx, id)
	bootstraptest.Must(t, err)
	if neu.ID != id || stand != neu || !reflect.DeepEqual(es, entities) || !reflect.DeepEqual(ls, links) || len(snaps) != 0 {
		t.Fatalf("Zustand nach Wiederanlage: %+v, Entities %+v, Links %+v, Snapshots %+v", stand, es, ls, snaps)
	}
}
