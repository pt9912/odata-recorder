package baselineimport

import (
	"context"
	"slices"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

type geleseneLinkseite struct {
	beleg model.Linkbelegseite
	seite *model.Linkseite
	navs  []model.Linknavigation
}

type linkkette struct {
	seiten      []geleseneLinkseite
	geschlossen bool
}

// laufe bestimmt Abschluss, Quellmenge und Seitenbelege je Kettenstart
// (SPEC-127 Nr. 19 b/c/g/j).
func (l *linkspur) laufe(ctx context.Context, start model.Exchange, auswahl linkauswahl) (linkkette, error) {
	var k linkkette
	schluessel := map[string]struct{}{}
	var keys []string
	anzahlOK := true
	e, a := start, auswahl
	for {
		navs := linknavigationen(l.modell, a)
		if len(navs) == 0 {
			break
		}
		s, err := l.i.liesLinkseite(ctx, l.cache, e, l.modell, a.set, navs, l.dienst.Codecs.Linkseiten)
		if err != nil {
			return linkkette{}, err
		}
		if s == nil {
			break
		}
		k.seiten = append(k.seiten, geleseneLinkseite{
			beleg: model.Linkbelegseite{SessionID: l.session, ExchangeID: e.ID, SequenceNo: e.SequenceNo}, seite: s, navs: navs,
		})
		anzahlOK = anzahlOK && !s.AnzahlUnbrauchbar
		if !sammleLinkquellen(s.Quellen, schluessel) {
			break
		}
		if s.Fortsetzung.Art == model.LinkEnde {
			k.geschlossen = anzahlOK && l.mengenPassen(a.set, k.seiten[0].seite.Anzahl, schluessel)
			break
		}
		if s.Fortsetzung.Art != model.LinkURL {
			break
		}
		keys = append(keys, e.MatchKey)
		naechste, folge, ok := l.linkWeiter(e, s.Fortsetzung.URL, keys, auswahl)
		if !ok {
			break
		}
		e, a = naechste, folge
	}
	return k, nil
}

func sammleLinkquellen(quellen []model.Linkquelle, keys map[string]struct{}) bool {
	ok := true
	for _, q := range quellen {
		if q.Schluessel == "" {
			ok = false
		} else {
			keys[q.Schluessel] = struct{}{}
		}
	}
	return ok
}

func (l *linkspur) mengenPassen(set string, anzahl model.Anzahl, keys map[string]struct{}) bool {
	if anzahl.Vorhanden && anzahl.Wert != int64(len(keys)) {
		return false
	}
	bestand, bekannt := l.vollstaendig[set]
	return !bekannt || gleicheMenge(bestand, keys)
}

// linkWeiter verwendet den bestehenden lokalen Match-Key-Resolver und den
// ersten späteren Treffer, auch wenn dieser unlesbar ist.
func (l *linkspur) linkWeiter(e model.Exchange, link string, keys []string, auswahl linkauswahl) (model.Exchange, linkauswahl, bool) {
	a := &antwort{ex: e, seite: model.EntitySeite{FolgeLink: model.FolgeLink{Vorhanden: true, Wert: link}}}
	key, ok := schluesselDesLinks(l.dienst, l.i.k.Regeln, a)
	if !ok || slices.Contains(keys, key) {
		return model.Exchange{}, linkauswahl{}, false
	}
	n := slices.IndexFunc(l.exchanges, func(ex model.Exchange) bool {
		return ex.SequenceNo > e.SequenceNo && ex.MatchKey == key
	})
	if n < 0 {
		return model.Exchange{}, linkauswahl{}, false
	}
	folge := linkkandidat(l.exchanges[n], l.modell)
	return l.exchanges[n], folge, folge.set == auswahl.set && gleicheExpandMenge(folge.namen, auswahl.namen)
}
