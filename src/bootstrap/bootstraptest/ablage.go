package bootstraptest

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"path/filepath"
	"time"

	"github.com/pt9912/odata-recorder/src/adapters/driven/blobs"
	"github.com/pt9912/odata-recorder/src/adapters/driven/sqlite"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/support/supporttest"
	"github.com/pt9912/odata-recorder/src/hexagon/services/maintenance"
	"github.com/pt9912/odata-recorder/src/hexagon/services/workspace"
)

// Datei ist der Workspace-Dienst über der echten SQLite-Datei, dem echten Blob-Speicher und der echten
// Wartung (SPEC-129 *Ungeprüft*, Verdrahtung): Workspaces, Transaktion und Snapshots über dieselbe Datenbank, Blobs
// über den Wächter derselben Ablage. Blob, Baseline und State brauchen allein T, DB und Store.
type Datei struct {
	T        TB
	DB       *sqlite.DB
	Store    *blobs.Store
	Waechter *maintenance.BlobWaechter
	Wartung  *maintenance.Wartung
	Dienst   *workspace.Verwaltung
	Uhr      *supporttest.FestUhr
}

// T0 ist die Zeit der Fixtures.
func T0() time.Time { return time.Date(2026, 10, 20, 10, 0, 0, 0, time.UTC) }

// MetadatenHash ist der Hash der Metadaten einer Fixture; er ist nie die Referenz des Zustands, damit ein
// Aufruf von Blobs.Open mit ihm statt mit StateBlob auffällt.
func MetadatenHash(ref string) string {
	sum := sha256.Sum256([]byte("metadata:" + ref))
	return "sha256:" + hex.EncodeToString(sum[:])
}

// BaselineSnapshot ist der Baseline-Snapshot der Fixtures: StateHash gleich StateBlob (SPEC-129
// Nr. 5 b), sonst trägt kein Feld den Wert eines anderen.
func BaselineSnapshot(id, ref string) model.BaselineSnapshot {
	return model.BaselineSnapshot{ID: id, ServiceID: "svc", CreatedAt: T0(), StateBlob: ref, StateHash: ref, MetadataHash: MetadatenHash(ref)}
}

// NeueDatei legt Datenbank und Ablage in Verzeichnissen des Tests an, mit dem Service svc und der
// abgeschlossenen Session ses-1.
func NeueDatei(t TB) *Datei {
	t.Helper()
	ctx := context.Background()
	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "r.db"), sqlite.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	store, err := blobs.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	uhr := supporttest.NewFestUhr(T0())
	waechter, err := maintenance.NewBlobWaechter(store, uhr, time.Nanosecond)
	if err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	audit := supporttest.NewFakeAudit()
	wartung, err := maintenance.New(maintenance.Konfig{Sessions: db.Sessions(), Dienste: db.Metadata(), Speicher: db.Maintenance(),
		Blobs: waechter, Uhr: uhr, Log: log, Audit: audit})
	if err != nil {
		t.Fatal(err)
	}
	dienst, err := workspace.New(workspace.Konfig{Workspaces: db.Workspaces(), Transaktion: db, Snapshots: db.Snapshots(), Blobs: waechter,
		Dienste: db.Metadata(), Wartung: wartung, Uhr: uhr, IDs: supporttest.NewFestIDs(), Log: log, Audit: audit})
	if err != nil {
		t.Fatal(err)
	}
	d := &Datei{T: t, DB: db, Store: store, Waechter: waechter, Wartung: wartung, Dienst: dienst, Uhr: uhr}
	Must(t, db.Metadata().Create(ctx, model.Service{ID: "svc", ServiceRoot: "/", ODataVersion: "4.0"}))
	Must(t, db.Sessions().Create(ctx, model.Session{ID: "ses-1", ServiceID: "svc", CreatedAt: T0(), Status: model.SessionOpen}))
	Must(t, db.Sessions().SetStatus(ctx, "ses-1", model.SessionComplete))
	return d
}

// Entity ist ein Eintrag der Baseline; Payload ist ein JSON-Text.
type Entity struct{ Set, Key, Payload string }

// Manifest ist das Manifest in der Form von SPEC-127 Nr. 14 a; die Hilfe schreibt es selbst (der Importer ist
// nicht beteiligt).
func Manifest(id string, es []Entity) []byte {
	l := make([]any, 0, len(es))
	for _, e := range es {
		l = append(l, map[string]any{"completeness": "complete", "entity_set": e.Set, "payload": json.RawMessage(e.Payload),
			"provenance": []any{}, "selected_properties": []string{"Id"}, "typed_key": e.Key})
	}
	b, err := json.Marshal(map[string]any{"baseline_snapshot_id": id, "coverage": []any{}, "created_at": "2026-10-20T10:00:00.000000000Z",
		"entities": l, "entity_count": len(es), "import_id": "imp-" + id, "manifest_version": 1, "metadata_hash": "sha256:" + hex.EncodeToString(make([]byte, 32)),
		"provenance": []any{}, "service_id": "svc", "snapshot_kind": "baseline", "source_session_ids": []string{"ses-1"}})
	if err != nil {
		panic(err)
	}
	return b
}

// Blob legt b im Blob-Speicher ab, am Wächter vorbei, und liefert die Referenz.
func (d *Datei) Blob(b []byte) string {
	d.T.Helper()
	w, err := d.Store.Begin(context.Background(), int64(len(b))+1)
	if err != nil {
		d.T.Fatal(err)
	}
	if _, err := w.Write(b); err != nil {
		d.T.Fatal(err)
	}
	ref, _, err := w.Commit()
	if err != nil {
		d.T.Fatal(err)
	}
	return ref
}

// Baseline veröffentlicht die Baseline id mit den Einträgen es.
func (d *Datei) Baseline(id string, es []Entity) {
	d.T.Helper()
	ref := d.Blob(Manifest(id, es))
	_, neu, err := d.DB.Imports().Publish(context.Background(), model.Publication{
		Import:           model.Import{ID: "imp-" + id, RequestHash: "req-" + id, BaselineSnapshotID: id, ServiceID: "svc", CreatedAt: T0(), ReportJSON: "{}"},
		Snapshot:         BaselineSnapshot(id, ref),
		SourceSessionIDs: []string{"ses-1"},
	})
	if err != nil || !neu {
		d.T.Fatalf("Publish: %v, neu=%v", err, neu)
	}
}

// State liefert den Entity-State des Workspace in der Folge der Datei (nach Menge und Schlüssel), ohne Version
// und Tombstones herauszurechnen.
func (d *Datei) State(id string) []model.EntityState {
	d.T.Helper()
	es, err := d.DB.Entities().List(context.Background(), id)
	if err != nil {
		d.T.Fatal(err)
	}
	return es
}

// Standard sind die drei Einträge der Standard-Baseline.
func Standard() []Entity {
	return []Entity{{"Products", "Id=1", `{"Id":"1","Name":"Milk"}`}, {"Products", "Id=2", `{"Id":"2","Name":"Bread"}`}, {"Categories", "Id=1", `{"Id":"1"}`}}
}
