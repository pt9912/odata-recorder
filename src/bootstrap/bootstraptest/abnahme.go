package bootstraptest

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/pt9912/odata-recorder/src/adapters/driven/blobs"
	"github.com/pt9912/odata-recorder/src/adapters/driven/odata/csdl"
	"github.com/pt9912/odata-recorder/src/adapters/driven/odata/jsoncodec"
	"github.com/pt9912/odata-recorder/src/adapters/driven/odata/urlparser"
	"github.com/pt9912/odata-recorder/src/adapters/driven/sqlite"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/support/supporttest"
	"github.com/pt9912/odata-recorder/src/hexagon/services/maintenance"
	"github.com/pt9912/odata-recorder/src/hexagon/services/mock"
	"github.com/pt9912/odata-recorder/src/hexagon/services/snapshot"
	"github.com/pt9912/odata-recorder/src/hexagon/services/workspace"
)

// CSDL ist das CSDL der Ausgangsdaten (SPEC-049 Nr. 2): eine Zeile, ohne Zeilenende.
const CSDL = `<?xml version="1.0" encoding="utf-8"?><edmx:Edmx Version="4.0" xmlns:edmx="http://docs.oasis-open.org/odata/ns/edmx"><edmx:DataServices>` +
	`<Schema Namespace="N" xmlns="http://docs.oasis-open.org/odata/ns/edm"><EntityType Name="Product"><Key><PropertyRef Name="Id"/></Key>` +
	`<Property Name="Id" Type="Edm.Int32" Nullable="false"/><Property Name="Name" Type="Edm.String"/><Property Name="Active" Type="Edm.Boolean"/>` +
	`<Property Name="Stock" Type="Edm.Int64"/><Property Name="Price" Type="Edm.Decimal"/><Property Name="Ref" Type="Edm.Guid"/>` +
	`<Property Name="Released" Type="Edm.Date"/><Property Name="Updated" Type="Edm.DateTimeOffset"/></EntityType>` +
	`<EntityType Name="Order"><Key><PropertyRef Name="Id"/></Key><Property Name="Id" Type="Edm.Int32" Nullable="false"/><Property Name="Note" Type="Edm.String"/></EntityType>` +
	`<EntityType Name="Label"><Key><PropertyRef Name="Id"/></Key><Property Name="Id" Type="Edm.Int32" Nullable="false"/><Property Name="Text" Type="Edm.String"/></EntityType>` +
	`<EntityContainer Name="C"><EntitySet Name="Products" EntityType="N.Product"/><EntitySet Name="Orders" EntityType="N.Order"/>` +
	`<EntitySet Name="Labels" EntityType="N.Label"/></EntityContainer></Schema></edmx:DataServices></edmx:Edmx>`

// Mitglieder sind die Mitglieder von Product in der Folge des Modells.
func Mitglieder() []string {
	return []string{"Id", "Name", "Active", "Stock", "Price", "Ref", "Released", "Updated"}
}

// Werte sind die Werte der fünf Produkte der Ausgangsdaten als JSON-Text der Antwort (Stock und Price als Zahl).
func Werte() map[int]map[string]string {
	return map[int]map[string]string{
		1: {"Id": "1", "Name": `"Anvil"`, "Active": "true", "Stock": "9007199254740993", "Price": "12.5", "Ref": `"00000000-0000-0000-0000-000000000001"`, "Released": `"2026-01-15"`, "Updated": `"2026-01-15T10:00:00Z"`},
		2: {"Id": "2", "Name": `"Bolt"`, "Active": "false", "Stock": "0", "Price": "0.25", "Ref": `"00000000-0000-0000-0000-000000000002"`, "Released": `"2025-12-31"`, "Updated": `"2025-12-31T23:59:59.5Z"`},
		3: {"Id": "3", "Name": `"Chain"`, "Active": "true", "Stock": "40", "Price": "100", "Ref": `"0000000c-0000-0000-0000-00000000000c"`, "Released": `"2026-03-01"`, "Updated": `"2026-03-01T08:30:00Z"`},
		4: {"Id": "4", "Name": "null", "Active": "true", "Stock": "-5", "Price": "-3.75", "Ref": `"00000000-0000-0000-0000-000000000004"`, "Released": `"2024-02-29"`, "Updated": `"2024-02-29T00:00:00Z"`},
		5: {"Id": "5", "Name": `"Drill"`, "Active": "null", "Stock": "7", "Price": "null", "Ref": `"00000000-0000-0000-0000-000000000005"`, "Released": `"2026-06-30"`, "Updated": `"2026-06-30T12:00:00.25Z"`},
	}
}

// Payload ist der Payload eines Produkts der Baseline in der Kanonform von SPEC-127 Nr. 14: die Mitglieder aufsteigend nach den Bytes
// ihrer Namen, Id als Zahl, Stock und Price als String, null als null; ueber ersetzt Werte.
func Payload(n int, ueber map[string]string) string {
	namen := Mitglieder()
	sort.Strings(namen)
	var teile []string
	for _, m := range namen {
		w := Werte()[n][m]
		if v, da := ueber[m]; da {
			w = v
		}
		if (m == "Stock" || m == "Price") && w != "null" && !strings.HasPrefix(w, `"`) {
			w = `"` + w + `"`
		}
		teile = append(teile, `"`+m+`":`+w)
	}
	return "{" + strings.Join(teile, ",") + "}"
}

// AlleProperties sind die acht Namen von Product aufsteigend.
func AlleProperties() []string {
	l := Mitglieder()
	sort.Strings(l)
	return l
}

// Ausgang ist der Entity-State der Baseline bsl-1 für den Workspace id: fünf Produkte, ein Eintrag in Orders (partial), Labels leer.
func Ausgang(id string) []model.EntityState {
	es := []model.EntityState{{WorkspaceID: id, EntitySet: "Orders", EntityKey: "1", Payload: `{"Id":1}`, KnownProperties: []string{"Id"}, Completeness: model.EntityPartial}}
	for n := 1; n <= 5; n++ {
		es = append(es, model.EntityState{WorkspaceID: id, EntitySet: "Products", EntityKey: strconv.Itoa(n), Payload: Payload(n, nil),
			KnownProperties: AlleProperties(), Completeness: model.EntityComplete})
	}
	return es
}

// AusgangsManifest ist das Manifest der Baseline bsl-1 (SPEC-127 Nr. 14, so weit SPEC-129 Nr. 6 es liest).
func AusgangsManifest() []byte {
	var l []any
	for _, e := range Ausgang("") {
		l = append(l, map[string]any{"completeness": string(e.Completeness), "entity_set": e.EntitySet, "payload": json.RawMessage(e.Payload),
			"provenance": []any{}, "selected_properties": e.KnownProperties, "typed_key": e.EntityKey})
	}
	b, err := json.Marshal(map[string]any{"baseline_snapshot_id": "bsl-1", "coverage": []any{}, "created_at": "2026-10-20T10:00:00.000000000Z",
		"entities": l, "entity_count": len(l), "import_id": "imp-bsl-1", "manifest_version": 1, "metadata_hash": "sha256:" + strings.Repeat("0", 64),
		"provenance": []any{}, "service_id": "svc", "snapshot_kind": "baseline", "source_session_ids": []string{"ses-1"}})
	if err != nil {
		panic(err)
	}
	return b
}

// Umgebung ist der Aufbau der Abnahme: eine Datei, eine Ablage, die Dienste darüber und der Prüfling (lax und strikt).
type Umgebung struct {
	T        TB
	DBPfad   string
	BlobPfad string
	DB       *sqlite.DB
	Store    *blobs.Store
	Waechter *maintenance.BlobWaechter
	WS       *workspace.Verwaltung
	Snap     *snapshot.Dienst
	Uhr      *supporttest.FestUhr
	IDs      *supporttest.FestIDs
	Mock     *mock.Mocker
	Strikt   *mock.Mocker
	zu       bool
}

// Oeffne öffnet Datei und Ablage und baut Wächter, Wartung, beide Dienste und den Prüfling; es legt keine Daten an (Aufbaufehler sind Fatal,
// SPEC-049 Nr. 9 a). Das Ende des Tests schließt die Datenbank.
func Oeffne(t TB, dbPfad, blobPfad string) *Umgebung {
	t.Helper()
	ctx := context.Background()
	db, err := sqlite.Open(ctx, dbPfad, sqlite.Options{})
	Must(t, err)
	store, err := blobs.New(blobPfad)
	Must(t, err)
	u := &Umgebung{T: t, DBPfad: dbPfad, BlobPfad: blobPfad, DB: db, Store: store, Uhr: supporttest.NewFestUhr(T0()), IDs: supporttest.NewFestIDs()}
	t.Cleanup(func() { u.Schliesse() })
	u.Waechter, err = maintenance.NewBlobWaechter(store, u.Uhr, time.Nanosecond)
	Must(t, err)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	audit := supporttest.NewFakeAudit()
	wartung, err := maintenance.New(maintenance.Konfig{Sessions: db.Sessions(), Dienste: db.Metadata(), Speicher: db.Maintenance(),
		Blobs: u.Waechter, Uhr: u.Uhr, Log: log, Audit: audit})
	Must(t, err)
	u.WS, err = workspace.New(workspace.Konfig{Workspaces: db.Workspaces(), Transaktion: db, Snapshots: db.Snapshots(), Blobs: u.Waechter,
		Dienste: db.Metadata(), Wartung: wartung, Uhr: u.Uhr, IDs: u.IDs, Log: log, Audit: audit})
	Must(t, err)
	u.Snap, err = snapshot.New(snapshot.Konfig{Workspaces: db.Workspaces(), Entities: db.Entities(), Snapshots: db.Snapshots(), Blobs: u.Waechter,
		Uhr: u.Uhr, IDs: u.IDs})
	Must(t, err)
	u.Mock, u.Strikt = u.BaueMock(nil, nil)
	return u
}

// Schliesse schließt die Datenbank genau einmal.
func (u *Umgebung) Schliesse() {
	if !u.zu {
		u.zu = true
		_ = u.DB.Close()
	}
}

// BaueMock baut den Prüfling lax und strikt über derselben Datei; wsDek und entDek umhüllen die Repositories der Konfig (Haltepunkt, SPEC-049 Nr. 8).
func (u *Umgebung) BaueMock(wsDek func(outbound.WorkspaceRepository) outbound.WorkspaceRepository,
	entDek func(outbound.EntityRepository) outbound.EntityRepository) (*mock.Mocker, *mock.Mocker) {
	u.T.Helper()
	var wr outbound.WorkspaceRepository = u.DB.Workspaces()
	var er outbound.EntityRepository = u.DB.Entities()
	if wsDek != nil {
		wr = wsDek(wr)
	}
	if entDek != nil {
		er = entDek(er)
	}
	bau := func(strikt bool) *mock.Mocker {
		m, err := mock.New(mock.Konfig{
			Dienste: []mock.Dienst{{ID: "svc", Root: "/odata"}}, Metadaten: u.DB.Metadata(), Workspaces: wr, Entities: er, Coverage: u.DB.Coverage(),
			Blobs: u.Store, MetadatenCodec: csdl.New(), URLCodec: urlparser.New(urlparser.WithFilter(urlparser.NewFilterLeser())),
			Schreiber: jsoncodec.NewSchreiber(), Eingabe: jsoncodec.NewEingabe(), Transaktion: u.DB, PublicBaseURL: "http://recorder.test",
			StrictCoverage: strikt, MaxBytes: 8388608, Telemetrie: supporttest.NewFakeTelemetry(),
		})
		Must(u.T, err)
		return m
	}
	return bau(false), bau(true)
}

// Blob legt b in der Ablage ab, am Wächter vorbei, und liefert die Referenz.
func (u *Umgebung) Blob(b []byte) string {
	u.T.Helper()
	w, err := u.Store.Begin(context.Background(), int64(len(b))+1)
	Must(u.T, err)
	_, err = w.Write(b)
	Must(u.T, err)
	ref, _, err := w.Commit()
	Must(u.T, err)
	return ref
}

// Ausgangsdaten legt Dienst, Session, Metadaten und die Baseline an.
func (u *Umgebung) Ausgangsdaten() {
	u.T.Helper()
	ctx := context.Background()
	Must(u.T, u.DB.Metadata().Create(ctx, model.Service{ID: "svc", ServiceRoot: "/", ODataVersion: "4.0"}))
	Must(u.T, u.DB.Sessions().Create(ctx, model.Session{ID: "ses-1", ServiceID: "svc", CreatedAt: T0(), Status: model.SessionOpen}))
	Must(u.T, u.DB.Sessions().SetStatus(ctx, "ses-1", model.SessionComplete))
	csdlRef := u.Blob([]byte(CSDL))
	Must(u.T, u.DB.Metadata().SetMetadata(ctx, "svc", csdlRef, csdlRef))
	ref := u.Blob(AusgangsManifest())
	_, neu, err := u.DB.Imports().Publish(ctx, model.Publication{
		Import:           model.Import{ID: "imp-bsl-1", RequestHash: "req-bsl-1", BaselineSnapshotID: "bsl-1", ServiceID: "svc", CreatedAt: T0(), ReportJSON: "{}"},
		Snapshot:         BaselineSnapshot("bsl-1", ref),
		SourceSessionIDs: []string{"ses-1"},
		Coverage: []model.Coverage{{EntitySet: "Products", Status: model.CoverageComplete, EvidenceJSON: "{}"},
			{EntitySet: "Labels", Status: model.CoverageComplete, EvidenceJSON: "{}"}, {EntitySet: "Orders", Status: model.CoveragePartial, EvidenceJSON: "{}"}},
	})
	if err != nil || !neu {
		u.T.Fatalf("Publish: %v, neu=%v", err, neu)
	}
}
