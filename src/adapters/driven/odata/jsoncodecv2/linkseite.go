package jsoncodecv2

import (
	"context"
	"io"
	"strings"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// ParseLinkseite liest die aufgezeichnete Linkspur (SPEC-127 Nr. 19 j/k).
func (*Leser) ParseLinkseite(ctx context.Context, src io.Reader, m model.ServiceModel, quellSet string, navigationen []model.Linknavigation, grenze int64) (model.Linkseite, error) {
	if err := pruefeArgumente(ctx, src, m, quellSet, grenze); err != nil {
		return model.Linkseite{}, err
	}
	if !gueltigeLinknavigationen(navigationen) {
		return model.Linkseite{}, model.ErrUngueltig
	}
	d, err := quellDeuter(ctx, m, quellSet)
	if err != nil {
		return model.Linkseite{}, err
	}
	gebunden, ok := d.bindeLinknavigationen(navigationen)
	if !ok {
		return model.Linkseite{}, model.ErrUngueltig
	}
	wurzel, err := liesBaum(ctx, src, grenze)
	if err != nil {
		return model.Linkseite{}, err
	}
	return d.linkseite(&wurzel, gebunden)
}

func gueltigeLinknavigationen(navs []model.Linknavigation) bool {
	if len(navs) == 0 {
		return false
	}
	gesehen := make(map[string]bool, len(navs))
	for _, n := range navs {
		if n.Name == "" || n.ZielSet == "" || gesehen[n.Name] {
			return false
		}
		gesehen[n.Name] = true
	}
	return true
}

type gebundeneLinknavigation struct {
	model.Linknavigation
	ziel *deuter
}

// bindeLinknavigationen prüft die Bindung und den Zieltyp je angefordertem Namen (SPEC-127 Nr. 19 j, SPEC-264 Nr. 3 a).
func (d *deuter) bindeLinknavigationen(navs []model.Linknavigation) ([]gebundeneLinknavigation, bool) {
	bindings := map[string][]string{}
	for _, b := range d.m.NavigationBindings() {
		if b.Set == d.set {
			bindings[b.Path] = append(bindings[b.Path], b.Target[strings.LastIndex(b.Target, "/")+1:])
		}
	}
	out := make([]gebundeneLinknavigation, 0, len(navs))
	for _, n := range navs {
		index, ok := d.setTyp.navs[n.Name]
		if !ok || len(bindings[n.Name]) != 1 || bindings[n.Name][0] != n.ZielSet {
			return nil, false
		}
		nav := d.setTyp.typ.NavigationProperties[index]
		if nav.Collection != n.Sammlung || nav.ReferenzbedingungDeklariert {
			return nil, false
		}
		ziel, ok := d.fuerSet(n.ZielSet)
		if !ok || !ziel.typAbgeleitet(ziel.setTyp, nav.Target) {
			return nil, false
		}
		out = append(out, gebundeneLinknavigation{Linknavigation: n, ziel: ziel})
	}
	return out, true
}

// linkseite deutet die V2-Hülle. Strukturfehler liefern den Nullwert, unbrauchbare Werte von Anzahl und Fortsetzung sind Befunde.
func (d *deuter) linkseite(w *knoten, navs []gebundeneLinknavigation) (model.Linkseite, error) {
	h, err := d.huelle(w)
	if err != nil {
		return model.Linkseite{}, err
	}
	d.pfad = []string{"d"}
	if h.art != artObjekt {
		return model.Linkseite{}, d.fehler(model.DatenStruktur)
	}
	seite := model.Linkseite{Fortsetzung: model.Linkfortsetzung{Art: model.LinkEnde}}
	for i, name := range h.namen {
		k := &h.kinder[i]
		switch name {
		case "results":
			if k.art != artArray {
				return model.Linkseite{}, d.fehler(model.DatenStruktur, name)
			}
			seite.Quellen = d.linkquellen(k, navs)
		case "__count":
			seite.Anzahl, err = d.anzahl(k)
			seite.AnzahlUnbrauchbar = err != nil
		case "__next":
			folge, err := d.folgeLink(k)
			if err != nil || folge.Redigiert {
				seite.Fortsetzung = model.Linkfortsetzung{Art: model.LinkUnbrauchbar}
			} else {
				seite.Fortsetzung = model.Linkfortsetzung{Art: model.LinkURL, URL: folge.Wert}
			}
		default:
			return model.Linkseite{}, d.fehler(model.DatenStruktur, name)
		}
	}
	if seite.Quellen == nil {
		return model.Linkseite{}, d.fehler(model.DatenStruktur, "results")
	}
	return seite, nil
}

func (d *deuter) linkquellen(k *knoten, navs []gebundeneLinknavigation) []model.Linkquelle {
	out := make([]model.Linkquelle, 0, len(k.kinder))
	for i := range k.kinder {
		o := &k.kinder[i]
		q := model.Linkquelle{Schluessel: d.linkidentitaet(o).Schluessel, Teilbefunde: []model.Linkteilbefund{}}
		for _, n := range navs {
			glied := mitgliedMitName(o, n.Name)
			if linkUnbekannt(glied) {
				continue
			}
			befund := n.linkteilbefund(glied)
			if q.Schluessel == "" {
				befund.Status = model.LinkPartial
			}
			q.Teilbefunde = append(q.Teilbefunde, befund)
		}
		out = append(out, q)
	}
	return out
}

// linkidentitaet nutzt die Typ- und Schlüsselregeln des Entity-Lesers allein für die Schlüssel-Properties.
func (d *deuter) linkidentitaet(o *knoten) model.Linkziel {
	if o.art != artObjekt {
		return model.Linkziel{}
	}
	info, explizit, err := d.entityTyp(o)
	if err != nil {
		return model.Linkziel{}
	}
	var e model.Entity
	for i, name := range o.namen {
		if _, istSchluessel := info.schluessel[name]; !istSchluessel {
			continue
		}
		p, ok := info.props[name]
		if !ok || d.property(info, &e, info.typ.Properties[p], &o.kinder[i]) != nil {
			return model.Linkziel{}
		}
	}
	if d.schluessel(info, &e) != nil {
		return model.Linkziel{}
	}
	ziel := model.Linkziel{Schluessel: e.Schluessel}
	if explizit {
		ziel.Typ = info.typ.Name
	}
	return ziel
}

func linkUnbekannt(k *knoten) bool {
	return k == nil || k.marker || k.art == artObjekt && len(k.namen) == 1 && k.namen[0] == "__deferred"
}

func (n gebundeneLinknavigation) linkteilbefund(k *knoten) model.Linkteilbefund {
	befund := model.Linkteilbefund{Name: n.Name, Status: model.LinkComplete, Ziele: []model.Linkziel{}}
	if n.Sammlung {
		n.ziel.linkSammlung(k, &befund)
	} else {
		n.ziel.linkEinzel(k, &befund)
	}
	return befund
}

func (d *deuter) linkEinzel(k *knoten, befund *model.Linkteilbefund) {
	if k.art == artNull {
		return
	}
	for _, name := range []string{"results", "__deferred", "__next", "__count"} {
		if mitgliedMitName(k, name) != nil {
			befund.Status = model.LinkPartial
			return
		}
	}
	ziel := d.linkidentitaet(k)
	if ziel.Schluessel == "" {
		befund.Status = model.LinkPartial
		return
	}
	befund.Ziele = append(befund.Ziele, ziel)
}

func (d *deuter) linkSammlung(k *knoten, befund *model.Linkteilbefund) {
	results := mitgliedMitName(k, "results")
	if k.art != artObjekt || results == nil || results.art != artArray {
		befund.Status = model.LinkPartial
		return
	}
	for i := range results.kinder {
		ziel := d.linkidentitaet(&results.kinder[i])
		if ziel.Schluessel == "" {
			befund.Status = model.LinkPartial
			continue
		}
		befund.Ziele = append(befund.Ziele, ziel)
	}
	for i, name := range k.namen {
		switch name {
		case "results":
		case "__count":
			anzahl, err := d.anzahl(&k.kinder[i])
			if err != nil || anzahl.Wert != verschiedeneLinkziele(befund.Ziele) {
				befund.Status = model.LinkPartial
			}
		default:
			befund.Status = model.LinkPartial
		}
	}
}

func verschiedeneLinkziele(ziele []model.Linkziel) int64 {
	gesehen := make(map[string]struct{}, len(ziele))
	for _, z := range ziele {
		gesehen[z.Schluessel] = struct{}{}
	}
	return int64(len(gesehen))
}
