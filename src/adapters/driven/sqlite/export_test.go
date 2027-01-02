package sqlite

import (
	"context"
	"database/sql"
	"sync/atomic"
	"time"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
)

// AbfragenListByMatchKey sind die Texte der Abfragen von ListByMatchKey: die größte Nummer, dann die Treffer.
func AbfragenListByMatchKey() []string { return []string{abfrageHoechsteSequenz, abfrageTreffer} }

// SQL gibt die Datenbank für die Tests zurück.
func (d *DB) SQL() *sql.DB { return d.sql }

// Klassifiziere macht klassifiziere für die Tests erreichbar.
func Klassifiziere(err error) error { return klassifiziere(err) }

// StelleWalSicherMit fährt die Wiederholung mit einem eigenen Versuch.
func (d *DB) StelleWalSicherMit(ctx context.Context, frist time.Duration, versuch func(context.Context) error) error {
	return stelleWalSicher(ctx, frist, versuch)
}

// MigrationMitFehler prüft den Abbruch im zweiten Schritt ab beiden Ausgangsversionen.
func MigrationMitFehler(ctx context.Context, db *sql.DB, ddl string) error {
	return (&DB{sql: db}).migrate(ctx, migration0001, ddl)
}

// MigriereDatei führt die eingebetteten Schritte auf einer übergebenen Verbindung aus.
func MigriereDatei(ctx context.Context, db *sql.DB) error {
	return (&DB{sql: db}).migrate(ctx, migration0001, migration0002)
}

// MigrateWith prüft den Abbruch im ersten Schritt.
func (d *DB) MigrateWith(ctx context.Context, erstesDDL, zweitesDDL string) error {
	return d.migrate(ctx, erstesDDL, zweitesDDL)
}

// TransaktionAktiv sagt, ob die Verbindung der Stores eine offene Transaktion trägt.
// Der Treiber bietet kein sqlite3_get_autocommit; die Probe führt BEGIN aus: scheitert es,
// läuft eine Transaktion; gelingt es, war keine offen, und ein ROLLBACK stellt den Zustand her.
func TransaktionAktiv(ctx context.Context, s outbound.WorkspaceStores) bool {
	c := s.Workspaces.(*WorkspaceRepository).z.conn.conn
	if _, err := c.ExecContext(ctx, "BEGIN"); err != nil {
		return true
	}
	_, _ = c.ExecContext(ctx, "ROLLBACK")
	return false
}

// scheiterndeVerbindung führt jedes Statement auf der Verbindung der Transaktion aus, außer
// denen in scheitern: sie liefern den zugeordneten Fehler, ohne die Datenbank zu erreichen.
type scheiterndeVerbindung struct {
	querier
	scheitern map[string]error
}

func (s *scheiterndeVerbindung) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	if err, ok := s.scheitern[query]; ok {
		return nil, err
	}
	return s.querier.ExecContext(ctx, query, args...)
}

// ScheitereBei lässt auf der Verbindung der Stores jedes Statement aus scheitern mit dem
// zugeordneten Fehler (Text des Statements wie im Adapter, etwa "ROLLBACK TO operation").
func ScheitereBei(s outbound.WorkspaceStores, scheitern map[string]error) {
	v := s.Workspaces.(*WorkspaceRepository).z.conn
	v.conn = &scheiterndeVerbindung{querier: v.conn, scheitern: scheitern}
}

// StatementAufVerbindung führt query auf der Verbindung der Stores aus, ohne die Prüfung der
// Transaktion: der Eingriff, den ein Test zwischen zwei Statements einer Operation setzt.
func StatementAufVerbindung(ctx context.Context, s outbound.WorkspaceStores, query string) error {
	_, err := s.Workspaces.(*WorkspaceRepository).z.conn.conn.ExecContext(ctx, query)
	return err
}

// ErstelleMitGrenze isoliert die Erschöpfungsprobe vom Zähler des Prozesses.
func (r *WorkspaceRepository) ErstelleMitGrenze(ctx context.Context, w model.Workspace, grenze *atomic.Int64) error {
	return r.erstelle(ctx, w, grenze)
}

// LoescheMitGrenze isoliert die Sicherung der letzten Nummer.
func (r *WorkspaceRepository) LoescheMitGrenze(ctx context.Context, id string, grenze *atomic.Int64) error {
	return r.loesche(ctx, id, grenze)
}
