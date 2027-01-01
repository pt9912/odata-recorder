package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"slices"
	"unicode/utf8"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
)

// LinkRepository speichert gerichtete Befunde nach SPEC-108 Nr. 9.
type LinkRepository struct {
	z zugriff
}

var _ outbound.LinkRepository = (*LinkRepository)(nil)

// Links liefert den Linkbestand der Workspaces.
func (d *DB) Links() *LinkRepository { return &LinkRepository{z: zugriff{db: d}} }

const linkSpalten = "source_entity_set, source_typed_key, navigation, target_entity_set, status, target_typed_keys_json"
const linkTripel = "workspace_id = ? AND source_entity_set = ? AND source_typed_key = ? AND navigation = ?"

func leseLink(row zeile) (model.Linkzustand, error) {
	var l model.Linkzustand
	var daten string
	if err := row.Scan(&l.QuellSet, &l.Quellschluessel, &l.Navigation, &l.ZielSet, &l.Status, &daten); err != nil {
		return l, err
	}
	if !utf8.ValidString(daten) || json.Unmarshal([]byte(daten), &l.Zielschluessel) != nil ||
		l.Zielschluessel == nil || !slices.IsSorted(l.Zielschluessel) ||
		model.ValidateLinkzustaende([]model.Linkzustand{l}) != nil {
		return model.Linkzustand{}, outbound.ErrBeschaedigt
	}
	return l, nil
}

func leseLinks(ctx context.Context, q querier, id string) ([]model.Linkzustand, error) {
	rows, err := q.QueryContext(ctx, "SELECT "+linkSpalten+" FROM workspace_links WHERE workspace_id = ? ORDER BY source_entity_set, source_typed_key, navigation", id)
	if err != nil {
		return nil, klassifiziere(err)
	}
	return sammle(rows, leseLink)
}

func pruefeEndpunkte(es []model.EntityState, links []model.Linkzustand) error {
	lebend := make(map[[2]string]bool, len(es))
	for _, e := range es {
		lebend[[2]string{e.EntitySet, e.EntityKey}] = !e.Deleted
	}
	for _, l := range links {
		if !lebend[[2]string{l.QuellSet, l.Quellschluessel}] {
			return outbound.ErrNichtGefunden
		}
		for _, k := range l.Zielschluessel {
			if !lebend[[2]string{l.ZielSet, k}] {
				return outbound.ErrNichtGefunden
			}
		}
	}
	return nil
}

// ListMitLinks hält die Sicht über beide Abfragen, auch beim direkten Lesen.
func (r *LinkRepository) ListMitLinks(ctx context.Context, id string) ([]model.EntityState, []model.Linkzustand, error) {
	if r.z.conn != nil {
		return leseBestand(ctx, r.z, id)
	}
	var es []model.EntityState
	var links []model.Linkzustand
	err := r.z.db.imLesestand(ctx, func(c *sql.Conn) error {
		var err error
		es, links, err = leseBestand(ctx, c, id)
		return err
	})
	if err != nil {
		return nil, nil, err
	}
	return es, links, nil
}

func leseBestand(ctx context.Context, q querier, id string) ([]model.EntityState, []model.Linkzustand, error) {
	es, err := listeEntities(ctx, q, id, "")
	if err != nil {
		return nil, nil, err
	}
	links, err := leseLinks(ctx, q, id)
	if err != nil {
		return nil, nil, err
	}
	if pruefeEndpunkte(es, links) != nil {
		return nil, nil, outbound.ErrBeschaedigt
	}
	return es, links, nil
}

func leereLinks(ctx context.Context, q querier, id string) error {
	_, err := q.ExecContext(ctx, "DELETE FROM workspace_links WHERE workspace_id = ?", id)
	return klassifiziere(err)
}

func schreibeLink(ctx context.Context, q querier, id string, l model.Linkzustand) error {
	ziele := append([]string{}, l.Zielschluessel...)
	slices.Sort(ziele)
	daten, err := json.Marshal(ziele)
	if err != nil {
		return err
	}
	_, err = q.ExecContext(ctx, "INSERT INTO workspace_links(workspace_id, "+linkSpalten+") VALUES (?, ?, ?, ?, ?, ?, ?)"+
		" ON CONFLICT(workspace_id, source_entity_set, source_typed_key, navigation) DO UPDATE SET"+
		" target_entity_set = excluded.target_entity_set, status = excluded.status, target_typed_keys_json = excluded.target_typed_keys_json",
		id, l.QuellSet, l.Quellschluessel, l.Navigation, l.ZielSet, l.Status, string(daten))
	return klassifiziere(err)
}

// ReplaceAll ersetzt die Befunde eines Workspace.
func (r *LinkRepository) ReplaceAll(ctx context.Context, id string, links []model.Linkzustand) error {
	if err := model.ValidateLinkzustaende(links); err != nil {
		return err
	}
	return r.z.schreibe(ctx, func(q querier) error {
		es, err := listeEntities(ctx, q, id, "")
		if err != nil {
			return err
		}
		if err := pruefeEndpunkte(es, links); err != nil {
			return err
		}
		if err := leereLinks(ctx, q, id); err != nil {
			return err
		}
		for _, l := range links {
			if err := schreibeLink(ctx, q, id, l); err != nil {
				return err
			}
		}
		return nil
	})
}

// Setze ersetzt die vollständige Zielmenge eines Tripels.
func (r *LinkRepository) Setze(ctx context.Context, id string, l model.Linkzustand) error {
	if l.Status != model.LinkComplete {
		return model.ErrUngueltig
	}
	if err := model.ValidateLinkzustaende([]model.Linkzustand{l}); err != nil {
		return err
	}
	return r.aendere(ctx, id, l)
}

// Loese erhält den Befund auch beim letzten Ziel.
func (r *LinkRepository) Loese(ctx context.Context, id string, l model.Linkzustand) error {
	if err := l.ValidateLoese(); err != nil {
		return err
	}
	return r.aendere(ctx, id, l)
}

func (r *LinkRepository) aendere(ctx context.Context, id string, l model.Linkzustand) error {
	return r.z.schreibe(ctx, func(q querier) error {
		es, links, err := leseBestand(ctx, q, id)
		if err != nil {
			return err
		}
		var alt model.Linkzustand
		for _, a := range links {
			if a.QuellSet == l.QuellSet && a.Quellschluessel == l.Quellschluessel && a.Navigation == l.Navigation {
				if a.ZielSet != l.ZielSet {
					return model.ErrUngueltig
				}
				alt = a
				break
			}
		}
		if err := pruefeEndpunkte(es, []model.Linkzustand{l}); err != nil {
			return err
		}
		if l.Status == model.LinkComplete {
			return schreibeLink(ctx, q, id, l)
		}
		return entferneZiel(ctx, q, id, alt, l.Zielschluessel[0])
	})
}

func entferneZiel(ctx context.Context, q querier, id string, l model.Linkzustand, key string) error {
	i, ok := slices.BinarySearch(l.Zielschluessel, key)
	if !ok {
		return nil
	}
	l.Zielschluessel = slices.Delete(l.Zielschluessel, i, i+1)
	return schreibeLink(ctx, q, id, l)
}

func entferneBezug(ctx context.Context, q querier, e model.EntityState) error {
	links, err := leseLinks(ctx, q, e.WorkspaceID)
	if err != nil {
		return err
	}
	for _, l := range links {
		switch {
		case l.QuellSet == e.EntitySet && l.Quellschluessel == e.EntityKey:
			_, err = q.ExecContext(ctx, "DELETE FROM workspace_links WHERE "+linkTripel, e.WorkspaceID, l.QuellSet, l.Quellschluessel, l.Navigation)
		case l.ZielSet == e.EntitySet:
			err = entferneZiel(ctx, q, e.WorkspaceID, l, e.EntityKey)
		}
		if err != nil {
			return klassifiziere(err)
		}
	}
	return nil
}
