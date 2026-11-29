package ablage_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/pt9912/odata-recorder/src/adapters/driven/blobs"
	"github.com/pt9912/odata-recorder/src/adapters/driven/sqlite"
	"github.com/pt9912/odata-recorder/src/bootstrap/bootstraptest"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/inbound"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/support/supporttest"
	"github.com/pt9912/odata-recorder/src/hexagon/services/maintenance"
	"github.com/pt9912/odata-recorder/src/hexagon/services/workspace"
)

// wsDatei ist bootstraptest.Datei unter den Namen dieses Pakets.
type wsDatei struct {
	t        *testing.T
	db       *sqlite.DB
	store    *blobs.Store
	waechter *maintenance.BlobWaechter
	wartung  *maintenance.Wartung
	dienst   *workspace.Verwaltung
	uhr      *supporttest.FestUhr
}

func wsT0() time.Time { return bootstraptest.T0() }

func wsMetadatenHash(ref string) string { return bootstraptest.MetadatenHash(ref) }

// wsBaselineSnapshot und wsWorkspaceSnapshot sind die Snapshots der Fixtures: StateHash gleich StateBlob (SPEC-129
// Nr. 5 b), sonst trägt kein Feld den Wert eines anderen (TestWsFixtureFelderVerschieden).
func wsBaselineSnapshot(id, ref string) model.BaselineSnapshot {
	return bootstraptest.BaselineSnapshot(id, ref)
}

func wsWorkspaceSnapshot(id, workspaceID, ref string) model.WorkspaceSnapshot {
	return model.WorkspaceSnapshot{ID: id, ServiceID: "svc", WorkspaceID: workspaceID, Name: "n-" + id, CreatedAt: wsT0(),
		StateBlob: ref, StateHash: ref, MetadataHash: wsMetadatenHash(ref)}
}

// TestWsFixtureFelderVerschieden: in den Snapshots der Fixtures tragen alle Felder aus Zeichenketten und Zeiten
// paarweise verschiedene Werte, außer StateBlob und StateHash, die der Vertrag gleich verlangt.
func TestWsFixtureFelderVerschieden(t *testing.T) {
	ref := "sha256:" + strings.Repeat("c", 64)
	for name, v := range map[string]any{"Baseline": wsBaselineSnapshot("bsl-x", ref), "Workspace-Snapshot": wsWorkspaceSnapshot("snp-x", "ws-x", ref)} {
		rv := reflect.ValueOf(v)
		var namen, werte []string
		for i := 0; i < rv.NumField(); i++ {
			if k := rv.Type().Field(i).Type; k.Kind() == reflect.String || k == reflect.TypeOf(time.Time{}) {
				namen = append(namen, rv.Type().Field(i).Name)
				werte = append(werte, fmt.Sprint(rv.Field(i).Interface()))
			}
		}
		gleich := map[string]bool{}
		for i := range werte {
			for j := i + 1; j < len(werte); j++ {
				if werte[i] == werte[j] {
					gleich[namen[i]+"="+namen[j]] = true
				}
			}
		}
		if len(gleich) != 1 || !gleich["StateBlob=StateHash"] {
			t.Errorf("%s: Felder gleichen Wertes %v, erwartet allein StateBlob=StateHash", name, gleich)
		}
	}
}

func wsNeueDatei(t *testing.T) *wsDatei {
	t.Helper()
	d := bootstraptest.NeueDatei(t)
	return &wsDatei{t: t, db: d.DB, store: d.Store, waechter: d.Waechter, wartung: d.Wartung, dienst: d.Dienst, uhr: d.Uhr}
}

type wsEntity = bootstraptest.Entity

func (d *wsDatei) teil() *bootstraptest.Datei {
	return &bootstraptest.Datei{T: d.t, DB: d.db, Store: d.store}
}

// blob legt b im Blob-Speicher ab, am Wächter vorbei, und liefert die Referenz.
func (d *wsDatei) blob(b []byte) string {
	d.t.Helper()
	return d.teil().Blob(b)
}

// baseline veröffentlicht die Baseline id mit den Einträgen es.
func (d *wsDatei) baseline(id string, es []wsEntity) {
	d.t.Helper()
	d.teil().Baseline(id, es)
}

func wsStandard() []wsEntity { return bootstraptest.Standard() }

func wsAndere() []wsEntity {
	return []wsEntity{{Set: "Products", Key: "Id=9", Payload: `{"Id":"9","Name":"Andere"}`}, {Set: "Orders", Key: "Id=1", Payload: `{"Id":"1"}`}}
}

// state ist bootstraptest.Datei.State.
func (d *wsDatei) state(id string) []model.EntityState {
	d.t.Helper()
	return d.teil().State(id)
}

func wsErwartet(id string, es []wsEntity) []model.EntityState {
	var r []model.EntityState
	for _, e := range es {
		r = append(r, model.EntityState{WorkspaceID: id, EntitySet: e.Set, EntityKey: e.Key, Payload: e.Payload,
			KnownProperties: []string{"Id"}, Completeness: model.EntityComplete})
	}
	// Die Datei liefert nach entity_set und entity_key.
	for i := range r {
		for j := i + 1; j < len(r); j++ {
			if r[j].EntitySet < r[i].EntitySet || (r[j].EntitySet == r[i].EntitySet && r[j].EntityKey < r[i].EntityKey) {
				r[i], r[j] = r[j], r[i]
			}
		}
	}
	return r
}

func wsCode(t *testing.T, err error, c model.Code) {
	t.Helper()
	var f *inbound.Fehler
	if !errors.As(err, &f) || f.Code != c {
		t.Errorf("Fehler %v, erwartet %v", err, c)
	}
}

// TestWorkspaceZweiAusDerselbenBaseline (Z58): zwei Workspaces aus derselben Baseline auf der Datei; eine Änderung
// (Entities.Put und Advance in einer Transaktion) im einen lässt den anderen unverändert.
func TestWorkspaceZweiAusDerselbenBaseline(t *testing.T) {
	ctx := context.Background()
	d := wsNeueDatei(t)
	d.baseline("bsl-1", wsStandard())
	a, err := d.dienst.Create(ctx, "bsl-1", "ws-a")
	if err != nil {
		t.Fatal(err)
	}
	b, err := d.dienst.Create(ctx, "bsl-1", "ws-b")
	if err != nil {
		t.Fatal(err)
	}
	if a.ServiceID != "svc" || a.Revision != 0 || b.ID != "ws-b" {
		t.Errorf("Workspaces %+v %+v", a, b)
	}
	for _, id := range []string{"ws-a", "ws-b"} {
		if got := d.state(id); !reflect.DeepEqual(got, wsErwartet(id, wsStandard())) {
			t.Fatalf("%s: State %+v", id, got)
		}
	}
	err = d.db.WithWorkspaceTransaction(ctx, func(s outbound.WorkspaceStores) error {
		if err := s.Entities.Put(ctx, model.EntityState{WorkspaceID: "ws-a", EntitySet: "Products", EntityKey: "Id=1",
			Payload: `{"Id":"1","Name":"Geaendert"}`, KnownProperties: []string{"Id"}, Completeness: model.EntityComplete, Version: 1}); err != nil {
			return err
		}
		_, err := s.Workspaces.Advance(ctx, "ws-a", 0)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := d.state("ws-b"); !reflect.DeepEqual(got, wsErwartet("ws-b", wsStandard())) {
		t.Errorf("ws-b änderte sich: %+v", got)
	}
	if got, _ := d.dienst.Get(ctx, "ws-b"); got.Revision != 0 {
		t.Errorf("Revision von ws-b: %d", got.Revision)
	}
	if got := d.state("ws-a"); reflect.DeepEqual(got, wsErwartet("ws-a", wsStandard())) {
		t.Error("ws-a änderte sich nicht")
	}
	liste, err := d.dienst.List(ctx)
	if err != nil || len(liste) != 2 {
		t.Errorf("List: %+v, %v", liste, err)
	}
}

// veraendere legt in ws-a Mutation, Tombstone, zusätzliche Entity und einen fortgeschrittenen Cursor an.
func (d *wsDatei) veraendere(id string) {
	d.t.Helper()
	ctx := context.Background()
	err := d.db.WithWorkspaceTransaction(ctx, func(s outbound.WorkspaceStores) error {
		for _, e := range []model.EntityState{
			{WorkspaceID: id, EntitySet: "Products", EntityKey: "Id=1", Payload: `{"Id":"1","Name":"Geaendert"}`, KnownProperties: []string{"Id"}, Completeness: model.EntityComplete, Version: 2},
			{WorkspaceID: id, EntitySet: "Products", EntityKey: "Id=2", Payload: `{"Id":"2"}`, KnownProperties: []string{"Id"}, Completeness: model.EntityComplete, Version: 1, Deleted: true},
			{WorkspaceID: id, EntitySet: "Products", EntityKey: "Id=7", Payload: `{"Id":"7"}`, KnownProperties: []string{"Id"}, Completeness: model.EntityComplete, Version: 1},
		} {
			if err := s.Entities.Put(ctx, e); err != nil {
				return err
			}
		}
		return s.Cursors.Put(ctx, model.ReplayCursor{WorkspaceID: id, ReplaySessionID: "rep-1", RecordingSessionID: "ses-1", ServiceID: "svc",
			Strategy: model.StrategySequential, Position: 2, Consumed: []int64{1, 2}})
	})
	if err != nil {
		d.t.Fatal(err)
	}
}

func (d *wsDatei) cursors(id string) []model.ReplayCursor {
	d.t.Helper()
	cs, err := d.db.Cursors().List(context.Background(), id)
	if err != nil {
		d.t.Fatal(err)
	}
	return cs
}

// TestWorkspaceResetAufDerDatei (Z59): Reset ohne Änderung lässt State und Cursors gleich der Baseline und erhöht die
// Revision; mit Mutation, Tombstone und fortgeschrittenem Cursor stellt er die Baseline und Position 0 her.
func TestWorkspaceResetAufDerDatei(t *testing.T) {
	ctx := context.Background()
	d := wsNeueDatei(t)
	d.baseline("bsl-1", wsStandard())
	if _, err := d.dienst.Create(ctx, "bsl-1", "ws-a"); err != nil {
		t.Fatal(err)
	}
	if _, err := d.dienst.Create(ctx, "bsl-1", "ws-b"); err != nil {
		t.Fatal(err)
	}
	vorher := d.state("ws-a")
	ws, err := d.dienst.Reset(ctx, "ws-a")
	if err != nil || ws.Revision != 1 || !reflect.DeepEqual(d.state("ws-a"), vorher) || len(d.cursors("ws-a")) != 0 {
		t.Errorf("Reset ohne Änderung: %+v, %v", ws, err)
	}
	d.veraendere("ws-a")
	if reflect.DeepEqual(d.state("ws-a"), wsErwartet("ws-a", wsStandard())) {
		t.Fatal("die Änderung fehlt")
	}
	ws, err = d.dienst.Reset(ctx, "ws-a")
	if err != nil || ws.Revision != 2 {
		t.Fatalf("Reset: %+v, %v", ws, err)
	}
	if got := d.state("ws-a"); !reflect.DeepEqual(got, wsErwartet("ws-a", wsStandard())) {
		t.Errorf("State nach Reset: %+v", got)
	}
	cs := d.cursors("ws-a")
	if len(cs) != 1 || cs[0].Position != 0 || len(cs[0].Consumed) != 0 || cs[0].Strategy != model.StrategySequential || cs[0].ReplaySessionID != "rep-1" {
		t.Errorf("Cursors nach Reset: %+v", cs)
	}
	if got, _ := d.dienst.Get(ctx, "ws-a"); got.Revision != 2 || got.BaselineSnapshotID != "bsl-1" {
		t.Errorf("Get: %+v", got)
	}
}

// TestWorkspaceResetUnbekannt (Z60): Reset einer unbekannten id ist ODR-E7001, ein anderer Workspace bleibt
// unverändert.
func TestWorkspaceResetUnbekannt(t *testing.T) {
	ctx := context.Background()
	d := wsNeueDatei(t)
	d.baseline("bsl-1", wsStandard())
	if _, err := d.dienst.Create(ctx, "bsl-1", "ws-a"); err != nil {
		t.Fatal(err)
	}
	d.veraendere("ws-a")
	vorher, cvorher := d.state("ws-a"), d.cursors("ws-a")
	_, err := d.dienst.Reset(ctx, "unbekannt")
	wsCode(t, err, model.CodeE7001)
	if !reflect.DeepEqual(d.state("ws-a"), vorher) || !reflect.DeepEqual(d.cursors("ws-a"), cvorher) {
		t.Error("ws-a änderte sich")
	}
	if got, _ := d.dienst.Get(ctx, "ws-a"); got.Revision != 0 {
		t.Errorf("Revision %d", got.Revision)
	}
}

// TestWorkspaceGleichzeitigesCreate (Z61): zwei gleichzeitige Create mit derselben id auf der Datei (SQLite
// serialisiert): genau eines gelingt, das andere ist ODR-E7007, der State ist der der Baseline des Gewinners.
func TestWorkspaceGleichzeitigesCreate(t *testing.T) {
	ctx := context.Background()
	d := wsNeueDatei(t)
	d.baseline("bsl-a", wsStandard())
	d.baseline("bsl-b", wsAndere())
	gewinner := map[string]int{}
	for i := 0; i < 20; i++ {
		id := fmt.Sprintf("ws-%d", i)
		fehler := make([]error, 2)
		var wg sync.WaitGroup
		start := make(chan struct{})
		for k, b := range []string{"bsl-a", "bsl-b"} {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				_, fehler[k] = d.dienst.Create(ctx, b, id)
			}()
		}
		close(start)
		wg.Wait()
		gelungen := 0
		for _, err := range fehler {
			if err == nil {
				gelungen++
			} else {
				wsCode(t, err, model.CodeE7007)
			}
		}
		ws, err := d.dienst.Get(ctx, id)
		if err != nil || gelungen != 1 {
			t.Fatalf("Durchlauf %d: gelungen %d, Get: %v", i, gelungen, err)
		}
		soll := wsStandard()
		if ws.BaselineSnapshotID == "bsl-b" {
			soll = wsAndere()
		}
		gewinner[ws.BaselineSnapshotID]++
		if got := d.state(id); !reflect.DeepEqual(got, wsErwartet(id, soll)) {
			t.Errorf("Durchlauf %d: State %+v statt der Baseline %s", i, got, ws.BaselineSnapshotID)
		}
	}
	t.Logf("Gewinner: %v", gewinner)
}

// snapshot legt einen Workspace-Snapshot mit eigenem Blob an und liefert die Referenz des Blobs.
func (d *wsDatei) snapshot(id, workspaceID, inhalt string) string {
	d.t.Helper()
	ref := d.blob([]byte(inhalt))
	err := d.db.Snapshots().CreateWorkspace(context.Background(), wsWorkspaceSnapshot(id, workspaceID, ref))
	if err != nil {
		d.t.Fatal(err)
	}
	return ref
}

// blobListe liefert die Referenzen aller Blobs der Ablage.
func (d *wsDatei) blobListe() []string {
	d.t.Helper()
	l, err := d.store.List(context.Background())
	if err != nil {
		d.t.Fatal(err)
	}
	return l
}

// TestWorkspaceLoeschenAufDerDatei (Z62): Delete entfernt Workspace, State, Cursors und Workspace-Snapshots, andere
// Workspaces bleiben; der Blob des gelöschten Workspace-Snapshots wird bereinigt, die Blobs der übrigen bleiben.
func TestWorkspaceLoeschenAufDerDatei(t *testing.T) {
	ctx := context.Background()
	d := wsNeueDatei(t)
	d.baseline("bsl-1", wsStandard())
	for _, id := range []string{"ws-a", "ws-b"} {
		if _, err := d.dienst.Create(ctx, "bsl-1", id); err != nil {
			t.Fatal(err)
		}
	}
	d.veraendere("ws-a")
	refA := d.snapshot("snp-a", "ws-a", "Inhalt des Snapshots von ws-a")
	refB := d.snapshot("snp-b", "ws-b", "Inhalt des Snapshots von ws-b")
	vorher := d.blobListe()
	if !slices.Contains(vorher, refA) || !slices.Contains(vorher, refB) {
		t.Fatalf("die Blobs der Snapshots fehlen vor dem Löschen: %v", vorher)
	}
	zustandB := d.state("ws-b")
	bericht, err := d.dienst.Delete(ctx, "ws-a")
	if err != nil || bericht.Entfernt != 1 || bericht.Zurueckgestellt {
		t.Fatalf("Delete: %+v, %v", bericht, err)
	}
	if _, err := d.dienst.Get(ctx, "ws-a"); err == nil {
		t.Error("ws-a besteht noch")
	}
	if _, err := d.db.Entities().List(ctx, "ws-a"); !errors.Is(err, outbound.ErrNichtGefunden) {
		t.Errorf("State von ws-a: %v", err)
	}
	if _, err := d.db.Cursors().List(ctx, "ws-a"); !errors.Is(err, outbound.ErrNichtGefunden) {
		t.Errorf("Cursors von ws-a: %v", err)
	}
	if _, err := d.db.Snapshots().GetWorkspace(ctx, "ws-a", "snp-a"); err == nil {
		t.Error("der Workspace-Snapshot besteht noch")
	}
	if !reflect.DeepEqual(d.state("ws-b"), zustandB) {
		t.Error("ws-b änderte sich")
	}
	if _, err := d.db.Snapshots().GetWorkspace(ctx, "ws-b", "snp-b"); err != nil {
		t.Errorf("Snapshot von ws-b: %v", err)
	}
	nachher := d.blobListe()
	if slices.Contains(nachher, refA) || !slices.Contains(nachher, refB) || len(nachher) != len(vorher)-1 {
		t.Errorf("Blobs vorher %v, nachher %v", vorher, nachher)
	}
	_, err = d.dienst.Delete(ctx, "ws-a")
	wsCode(t, err, model.CodeE7001)
}
