package baselineimport

import (
	"context"
	"errors"
	"io"
	"slices"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
)

// linkspur hält den gewöhnlichen Bestand und den importlokalen Lesebefund.
// nil im Cache bezeichnet eine formatbedingt unlesbare Seite.
type linkspur struct {
	i            *Importer
	dienst       Dienst
	session      string
	modell       model.ServiceModel
	exchanges    []model.Exchange
	bestand      *zusammen
	vollstaendig map[string]map[string]struct{}
	cache        map[string]*model.Linkseite
}

func (i *Importer) linknachweise(ctx context.Context, r ergebnis, exs []model.Exchange, m model.ServiceModel, z *zusammen, d Dienst) ([]model.Linknachweis, error) {
	if d.Codecs == nil || d.Codecs.Linkseiten == nil {
		return nil, nil
	}
	l := linkspur{i: i, dienst: d, session: r.sessionID, modell: m, exchanges: exs, bestand: z,
		vollstaendig: map[string]map[string]struct{}{}, cache: map[string]*model.Linkseite{}}
	for _, c := range r.coverage {
		if c.Status == model.CoverageComplete {
			l.vollstaendig[c.EntitySet] = map[string]struct{}{}
		}
	}
	for identitaet := range z.entities {
		if keys, bekannt := l.vollstaendig[identitaet.set]; bekannt {
			keys[identitaet.schluessel] = struct{}{}
		}
	}
	var nachweise model.Linknachweise
	for _, e := range exs {
		a := linkkandidat(e, m)
		if len(a.namen) == 0 || a.folge {
			continue
		}
		k, err := l.laufe(ctx, e, a)
		if err != nil {
			return nil, err
		}
		if err := l.beobachteKette(a.set, k, &nachweise); err != nil {
			return nil, sonst(err)
		}
	}
	return nachweise.Eintraege(), nil
}

// liesLinkseite liest genau einmal je Exchange und seiner aus dem Importmodell
// und der eigenen Query bestimmten Bindung (SPEC-127 Nr. 19 g/j).
func (i *Importer) liesLinkseite(ctx context.Context, cache map[string]*model.Linkseite, e model.Exchange, m model.ServiceModel, set string, navs []model.Linknavigation, codec outbound.LinkseitenCodec) (*model.Linkseite, error) {
	if s, gefunden := cache[e.ID]; gefunden {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return s, nil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var seite model.Linkseite
	unlesbar := false
	err := i.oeffne(ctx, e.ResponseBlob, func(src io.Reader) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		var err error
		seite, err = codec.ParseLinkseite(ctx, src, m, set, navs, i.k.MaxCaptureBody)
		var datenfehler *model.DatenFehler
		if !kontextFehler(err) && errors.As(err, &datenfehler) {
			unlesbar = true
			return nil
		}
		return err
	})
	if kontextFehler(err) {
		return nil, err
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil {
		return nil, err
	}
	var s *model.Linkseite
	if !unlesbar {
		s = &seite
	}
	cache[e.ID] = s
	return s, nil
}

func (l *linkspur) beobachteKette(set string, k linkkette, nachweise *model.Linknachweise) error {
	belege := make([]model.Linkbelegseite, 0, len(k.seiten))
	for _, s := range k.seiten {
		belege = append(belege, s.beleg)
	}
	for _, s := range k.seiten {
		for _, q := range s.seite.Quellen {
			if q.Schluessel == "" || l.bestand.entities[entitaetSchluessel{set, q.Schluessel}] == nil {
				continue
			}
			if err := l.beobachteLinkquelle(set, q, s, k.geschlossen, belege, nachweise); err != nil {
				return err
			}
		}
	}
	return nil
}

func (l *linkspur) beobachteLinkquelle(set string, q model.Linkquelle, s geleseneLinkseite, geschlossen bool, belege []model.Linkbelegseite, nachweise *model.Linknachweise) error {
	for _, t := range q.Teilbefunde {
		n := slices.IndexFunc(s.navs, func(nav model.Linknavigation) bool { return nav.Name == t.Name })
		if n < 0 {
			continue
		}
		b := l.linkbeobachtung(set, q.Schluessel, t, s.navs[n], s.beleg)
		if geschlossen && b.Status == model.LinkComplete {
			b.Provenienz = belege
		} else {
			b.Status = model.LinkPartial
		}
		if err := nachweise.Beobachte(b); err != nil {
			return err
		}
	}
	return nil
}

func (l *linkspur) linkbeobachtung(set, key string, t model.Linkteilbefund, nav model.Linknavigation, beleg model.Linkbelegseite) model.Linkbeobachtung {
	b := model.Linkbeobachtung{QuellSet: set, Quellschluessel: key, Navigation: nav.Name, ZielSet: nav.ZielSet,
		Sammlung: nav.Sammlung, Status: t.Status, ExchangeID: beleg.ExchangeID, Provenienz: []model.Linkbelegseite{beleg}}
	for _, ziel := range t.Ziele {
		ent := l.bestand.entities[entitaetSchluessel{nav.ZielSet, ziel.Schluessel}]
		if ziel.Schluessel == "" || ent == nil || ziel.Typ != "" && ziel.Typ != ent.typ {
			b.Status = model.LinkPartial
			continue
		}
		b.Zielschluessel = append(b.Zielschluessel, ziel.Schluessel)
	}
	return b
}
