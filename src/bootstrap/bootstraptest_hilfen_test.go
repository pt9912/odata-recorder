package bootstrap_test

// Die Namen, unter denen die Tests dieses Pakets die Hilfen aus bootstraptest nennen; hier wird nur
// weitergereicht (SPEC-122 Nr. 11 d).

import (
	"testing"
	"time"

	"github.com/pt9912/odata-recorder/src/adapters/driven/blobs"
	"github.com/pt9912/odata-recorder/src/adapters/driven/sqlite"
	"github.com/pt9912/odata-recorder/src/bootstrap/bootstraptest"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/services/workspace"
)

type wsDatei struct {
	t      *testing.T
	db     *sqlite.DB
	store  *blobs.Store
	dienst *workspace.Verwaltung
}

type wsEntity = bootstraptest.Entity

func wsT0() time.Time { return bootstraptest.T0() }

func wsStandard() []wsEntity { return bootstraptest.Standard() }

func wsNeueDatei(t *testing.T) *wsDatei {
	t.Helper()
	d := bootstraptest.NeueDatei(t)
	return &wsDatei{t: t, db: d.DB, store: d.Store, dienst: d.Dienst}
}

func (d *wsDatei) teil() *bootstraptest.Datei {
	return &bootstraptest.Datei{T: d.t, DB: d.db, Store: d.store}
}

func (d *wsDatei) blob(b []byte) string {
	d.t.Helper()
	return d.teil().Blob(b)
}

func (d *wsDatei) baseline(id string, es []wsEntity) {
	d.t.Helper()
	d.teil().Baseline(id, es)
}

func (d *wsDatei) state(id string) []model.EntityState {
	d.t.Helper()
	return d.teil().State(id)
}

type abUmgebung struct {
	db *sqlite.DB
	ws *workspace.Verwaltung
	h  *bootstraptest.Umgebung
}

func abMust(t *testing.T, err error) {
	t.Helper()
	bootstraptest.Must(t, err)
}

func abOeffne(t *testing.T, dbPfad, blobPfad string) *abUmgebung {
	t.Helper()
	h := bootstraptest.Oeffne(t, dbPfad, blobPfad)
	return &abUmgebung{db: h.DB, ws: h.WS, h: h}
}

func (u *abUmgebung) ausgangsdaten() {
	u.h.T.Helper()
	u.h.Ausgangsdaten()
}

func (u *abUmgebung) schliesse() { u.h.Schliesse() }
