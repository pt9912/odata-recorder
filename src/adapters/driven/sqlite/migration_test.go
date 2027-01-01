package sqlite_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/pt9912/odata-recorder/src/adapters/driven/sqlite"
	sqlitedriver "modernc.org/sqlite"
)

func versionEins(t *testing.T) string {
	t.Helper()
	pfad := filepath.Join(t.TempDir(), "bestand.db")
	ddl, err := os.ReadFile("migrations/0001_init.sql")
	if err != nil {
		t.Fatal(err)
	}
	roh(t, pfad, string(ddl)+`
INSERT INTO services VALUES ('s','/','2.0','metadaten','hash');
INSERT INTO snapshots VALUES ('b','s','t','zustand','h','m','baseline',NULL,NULL);
INSERT INTO workspaces VALUES ('w','s','b','baseline',7,'t');
INSERT INTO entities VALUES ('w','A','a','{}','[]','complete',4,0);
PRAGMA user_version = 1;`)
	return pfad
}

func pruefeBestand(t *testing.T, db *sql.DB) {
	t.Helper()
	for abfrage, erwartet := range map[string]string{
		"SELECT metadata_blob FROM services WHERE id='s'":            "metadaten",
		"SELECT state_blob FROM snapshots WHERE id='b'":              "zustand",
		"SELECT revision FROM workspaces WHERE id='w'":               "7",
		"SELECT entity_version FROM entities WHERE workspace_id='w'": "4",
		"PRAGMA integrity_check":                                     "ok",
		"SELECT count(*) FROM pragma_foreign_key_check":              "0",
	} {
		if got := skalar(t, db, abfrage); got != erwartet {
			t.Errorf("%s: %s, erwartet %s", abfrage, got, erwartet)
		}
	}
}

func TestMigrationVonVersionEins(t *testing.T) {
	pfad := versionEins(t)
	for range 2 {
		d := open(t, pfad)
		pruefeBestand(t, d.SQL())
		if v := skalar(t, d.SQL(), "PRAGMA user_version"); v != "2" {
			t.Fatalf("Version %s", v)
		}
		if n := skalar(t, d.SQL(), "SELECT count(*) FROM workspace_links"); n != "0" {
			t.Fatalf("Altbestand mit %s Links", n)
		}
		if err := d.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestMigrationRollbackJeSchritt(t *testing.T) {
	const fehler = "CREATE TABLE a (x INTEGER); CREATE TABLE a (y INTEGER);"
	for _, start := range []string{"0", "1"} {
		t.Run(start, func(t *testing.T) {
			pfad := filepath.Join(t.TempDir(), "leer.db")
			if start == "1" {
				pfad = versionEins(t)
			}
			db, err := sql.Open("sqlite", pfad)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = db.Close() }()
			vorher := skalar(t, db, "SELECT count(*) FROM sqlite_schema")
			if err := sqlite.MigrationMitFehler(context.Background(), db, fehler); err == nil {
				t.Fatal("zweiter Schritt trotz DDL-Fehler gelungen")
			}
			if v := skalar(t, db, "PRAGMA user_version"); v != start {
				t.Fatalf("Version nach Fehler %s", v)
			}
			if got := skalar(t, db, "SELECT count(*) FROM sqlite_schema"); got != vorher {
				t.Fatalf("Schema nach Fehler %s statt %s", got, vorher)
			}
			if start == "1" {
				pruefeBestand(t, db)
			}
			d := open(t, pfad)
			if v := skalar(t, d.SQL(), "PRAGMA user_version"); v != "2" {
				t.Fatalf("Version nach Wiederholung %s", v)
			}
		})
	}
}

// sperrProbe prüft an der Versionsabfrage, ob eine zweite Verbindung schreiben kann.
type sperrProbe struct {
	pfad       string
	geprueft   bool
	schreibbar bool
}

func (p *sperrProbe) Driver() driver.Driver { return &sqlitedriver.Driver{} }

func (p *sperrProbe) Connect(context.Context) (driver.Conn, error) {
	c, err := p.Driver().Open(p.pfad)
	if err != nil {
		return nil, err
	}
	return &pruefVerbindung{Conn: c, probe: p}, nil
}

type pruefVerbindung struct {
	driver.Conn
	probe *sperrProbe
}

func (v *pruefVerbindung) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	if query == "PRAGMA user_version" {
		zweite, err := sql.Open("sqlite", v.probe.pfad)
		if err != nil {
			return nil, err
		}
		defer func() { _ = zweite.Close() }()
		_, err = zweite.ExecContext(ctx, "BEGIN IMMEDIATE")
		var treiber *sqlitedriver.Error
		if err != nil && (!errors.As(err, &treiber) || treiber.Code() != 5) {
			return nil, err
		}
		v.probe.geprueft = true
		v.probe.schreibbar = err == nil
	}
	return v.Conn.(driver.QueryerContext).QueryContext(ctx, query, args)
}

func (v *pruefVerbindung) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	return v.Conn.(driver.ExecerContext).ExecContext(ctx, query, args)
}

func TestMigrationVersionsabfrageUnterSperre(t *testing.T) {
	for _, pfad := range []string{filepath.Join(t.TempDir(), "leer.db"), versionEins(t)} {
		probe := &sperrProbe{pfad: pfad}
		db := sql.OpenDB(probe)
		err := sqlite.MigriereDatei(context.Background(), db)
		_ = db.Close()
		if err != nil || !probe.geprueft || probe.schreibbar {
			t.Fatalf("%s: Sperrprobe %+v, Fehler %v", pfad, probe, err)
		}
	}
}
