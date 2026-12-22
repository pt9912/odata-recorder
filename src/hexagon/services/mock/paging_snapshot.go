package mock

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/inbound"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/support"
)

func snapshotToken(dienst string, segmente []string, kennung string, position int) string {
	return kodiereToken(fmt.Appendf(tokenPraefix(model.BlaetternSnapshot, dienst, segmente), "%s:%d", kennung, position))
}

func snapshotTokenPosition(token, dienst string, segmente []string) (string, int, bool) {
	daten, ok := tokenDaten(token)
	if !ok {
		return "", 0, false
	}
	rest, ok := bytes.CutPrefix(daten, tokenPraefix(model.BlaetternSnapshot, dienst, segmente))
	kennung, position, da := strings.Cut(string(rest), ":")
	p, err := strconv.ParseUint(position, 10, strconv.IntSize-1)
	return kennung, int(p), ok && da && err == nil && token == snapshotToken(dienst, segmente, kennung, int(p))
}

// snapshotAusgabe führt die bereits unter der Ordnung gebildete erste Antwort oder die eigenständig angenommene Folgeseite.
type snapshotAusgabe struct {
	lauf      lauf
	antwort   inbound.Antwort
	ergebnis  model.Ergebnis
	folgeLink string
	coverage  model.CoverageStatus
}

// snapshotCollection hält S29 vom Workspace-Lesen bis zur Publikation bzw. Übernahme der Seite. Erst die übernommene Folgeseite
// gibt der Schreiber außerhalb von Mit aus (SPEC-177 Nr. 6 f/g/h).
func (m *Mocker) snapshotCollection(ctx context.Context, a inbound.Anfrage, d Dienst, ws string, u model.ODataURL) (inbound.Antwort, error) {
	var ausgabe snapshotAusgabe
	var span support.Span
	defer func() {
		if span != nil {
			span.End()
		}
	}()
	var fe error
	err := m.k.Paging.Mit(ctx, func(p *model.PagingFolgen) error {
		w, err := m.holeWorkspace(ctx, d, ws)
		if err != nil {
			fe = err
			return fe
		}
		span = m.querySpan(ctx)
		ausgabe, fe = m.snapshotUnterOrdnung(ctx, a, d, w, u, span, p)
		return fe
	})
	if err != nil {
		if fe != nil && errors.Is(err, fe) {
			return inbound.Antwort{}, fe
		}
		return inbound.Antwort{}, abbilden(err, outbound.GegenstandSonstiges)
	}
	if u.Blaettern.Token == "" {
		return ausgabe.antwort, nil
	}
	return m.schreibeCollection(ctx, ausgabe.lauf, model.BlaetternSnapshot, ausgabe.ergebnis, ausgabe.folgeLink, ausgabe.coverage)
}

func (m *Mocker) snapshotUnterOrdnung(ctx context.Context, a inbound.Anfrage, d Dienst, w model.Workspace, u model.ODataURL, span support.Span, p *model.PagingFolgen) (snapshotAusgabe, error) {
	s, err := m.holeService(ctx, d)
	if err != nil {
		return snapshotAusgabe{}, err
	}
	l, err := m.leseLauf(ctx, a, d, w, s, u, span)
	if err != nil {
		return snapshotAusgabe{}, err
	}
	seite, err := leseBlaetterSeite(l)
	if err != nil {
		return snapshotAusgabe{}, err
	}
	bindung := model.PagingBindung{DienstID: d.ID, WorkspaceID: w.ID, Set: l.set, Fingerabdruck: queryFingerabdruck(seite.segmente)}
	if u.Blaettern.Token == "" {
		antwort, err := m.snapshotErste(ctx, l, seite, bindung, p)
		return snapshotAusgabe{antwort: antwort}, err
	}
	gehalten, ok, err := p.NehmeAn(bindung, seite.snapshot, seite.position, seite.groesse)
	if err != nil {
		return snapshotAusgabe{}, abbilden(err, outbound.GegenstandSonstiges)
	}
	if !ok {
		return snapshotAusgabe{}, ungueltigesToken(l)
	}
	span.Set(support.Str(attrCoverageStatus, string(gehalten.Coverage)))
	folge := ""
	weiter := seite.position + len(gehalten.Entities)
	if weiter < gehalten.Anzahl {
		folge = m.folgeLink(l, seite, snapshotToken(d.ID, seite.segmente, seite.snapshot, weiter))
	}
	return snapshotAusgabe{lauf: l, ergebnis: model.Ergebnis{Entities: gehalten.Entities, Anzahl: gehalten.Anzahl}, folgeLink: folge, coverage: gehalten.Coverage}, nil
}

func (m *Mocker) snapshotErste(ctx context.Context, l lauf, seite blaetterSeite, bindung model.PagingBindung, p *model.PagingFolgen) (inbound.Antwort, error) {
	status, entities, beobachtet, err := m.vorErgebnis(ctx, l)
	if err != nil {
		return inbound.Antwort{}, err
	}
	o := l.u.Optionen
	erg, err := fuehreAus(l.typ, entities, model.Optionen{Filter: o.Filter, OrderBy: o.OrderBy, Select: o.Select}, beobachtet)
	if err != nil {
		return inbound.Antwort{}, err
	}
	if err := snapshotGrenze(len(erg.Entities), l.rohQuery); err != nil {
		return inbound.Antwort{}, err
	}
	if len(erg.Entities) <= seite.groesse {
		return m.schreibeCollection(ctx, l, model.BlaetternSnapshot, erg, "", status)
	}
	kennung := m.k.PagingIDs.PagingID()
	if err := p.PruefeKennung(l.d.ID, kennung); err != nil {
		return inbound.Antwort{}, abbilden(err, outbound.GegenstandSonstiges)
	}
	w := erg.Entities
	erg.Entities = model.KopierePagingEntities(w[:seite.groesse])
	folge := m.folgeLink(l, seite, snapshotToken(l.d.ID, seite.segmente, kennung, seite.groesse))
	antwort, err := m.schreibeCollection(ctx, l, model.BlaetternSnapshot, erg, folge, status)
	if err != nil {
		return inbound.Antwort{}, err
	}
	if err := ctx.Err(); err != nil {
		return inbound.Antwort{}, err
	}
	if err := p.Veroeffentliche(model.PagingFolge{Bindung: bindung, Kennung: kennung, Entities: w, Coverage: status}, seite.groesse); err != nil {
		return inbound.Antwort{}, abbilden(err, outbound.GegenstandSonstiges)
	}
	return antwort, nil
}

func snapshotGrenze(n int, rohQuery string) error {
	if n > model.MaxPagingEntities {
		return optionBlaettern(blaetterOrt(rohQuery, "paging"))
	}
	return nil
}
