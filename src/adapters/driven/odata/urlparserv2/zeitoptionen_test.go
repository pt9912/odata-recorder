package urlparserv2_test

import (
	"testing"

	"github.com/pt9912/odata-recorder/src/adapters/driven/odata/urlparserv2"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

func TestZeitoptionen(t *testing.T) {
	p := urlparserv2.New(urlparserv2.WithZeit())
	for _, name := range []string{"asOfDate", "fromDate", "toDate"} {
		for _, wert := range []string{"", "0000-01-01", "1900-02-29", "2026-02-30", "2026-1-01", "2026-01-1", "2026-01-01T00:00:00", "2026-01-01Z", "%202026-01-01"} {
			pruefe(t, p, "/S", name+"="+wert, ung(model.URLWert, "query/1"))
		}
		q := name + "=2024-02-29"
		pruefe(t, p, "/S", q+"&"+q, ung(model.URLOptionDoppelt, "query/2"))
		pruefe(t, p, "/S", name, ung(model.URLWert, "query/1"))
		pruefe(t, p, "/S", name+"=%FF", ung(model.URLKodierung, "query/1"))
		pruefe(t, p, "/S", "$"+name+"=2024-02-29", ung(model.URLOptionName, "query/1"))
		pruefe(t, p, "/S", "$expand=X&"+name+"=2025-02-29", ung(model.URLWert, "query/2"))
		pruefe(t, p, "/S", q+"&"+name+"=%FF", ung(model.URLOptionDoppelt, "query/2"))
		for _, parser := range []*urlparserv2.Parser{urlparserv2.New(), urlparserv2.New(urlparserv2.WithBlaettern())} {
			pruefe(t, parser, "/S", q, erw{url: &model.ODataURL{Ressource: mengeR("S"), Optionen: model.Optionen{
				Sonstige: []model.SonstigeOption{{Name: name, Wert: "2024-02-29"}},
			}}})
		}
	}
	for _, q := range []string{"fromDate=2025-01-02&toDate=2025-01-01", "toDate=2025-01-01&fromDate=2025-01-02"} {
		pruefe(t, p, "/S", q, ung(model.URLWert, "query/2"))
	}
	for _, name := range []string{"fromDate", "toDate"} {
		for _, q := range []string{"asOfDate=0001-01-01&" + name + "=9999-12-31", name + "=9999-12-31&asOfDate=0001-01-01"} {
			pruefe(t, p, "/S", q, ung(model.URLWert, "query/2"))
		}
	}
	for _, wert := range []string{"0001-01-01", "2000-02-29", "2024-02-29", "9999-12-31"} {
		tag := model.Datum{Gesetzt: true, Text: wert}
		pruefe(t, p, "/S", "asOfDate="+wert, erw{url: &model.ODataURL{Ressource: mengeR("S"), Zeit: model.ZeitOptionen{AsOfDate: tag}}})
		for _, q := range []string{"fromDate=" + wert + "&toDate=" + wert, "toDate=" + wert + "&fromDate=" + wert} {
			pruefe(t, p, "/S", q, erw{url: &model.ODataURL{Ressource: mengeR("S"), Zeit: model.ZeitOptionen{FromDate: tag, ToDate: tag}}})
		}
	}
}

func TestZeitoptionenRang(t *testing.T) {
	p := urlparserv2.New(urlparserv2.WithZeit(), urlparserv2.WithBlaettern())
	frueh := model.Datum{Gesetzt: true, Text: "2025-01-01"}
	spaet := model.Datum{Gesetzt: true, Text: "2025-01-02"}
	for _, q := range []string{"fromDate=2025-01-01&toDate=2025-01-02", "toDate=2025-01-02&fromDate=2025-01-01"} {
		pruefe(t, p, "/S", q+"&paging=snapshot", erw{url: &model.ODataURL{Ressource: mengeR("S"),
			Zeit: model.ZeitOptionen{FromDate: frueh, ToDate: spaet}, Blaettern: model.Blaettern{Modus: model.BlaetternSnapshot}}})
	}
	pruefe(t, p, "/S", "fromdate=2025-01-01", erw{url: &model.ODataURL{Ressource: mengeR("S"),
		Optionen: model.Optionen{Sonstige: []model.SonstigeOption{{Name: "fromdate", Wert: "2025-01-01"}}}}})
	pruefe(t, p, "/S", "$fromDate=2025-01-01", ung(model.URLOptionName, "query/1"))
	pruefe(t, p, "/S", "$expand=X&fromDate=2025-02-29", ung(model.URLWert, "query/2"))
	pruefe(t, p, "/S", "asOfDate=2025-01-01&as%4FfDate=%FF", ung(model.URLOptionDoppelt, "query/2"))
	pruefe(t, p, "/S", "fromDate=2025-01-01", erw{url: &model.ODataURL{Ressource: mengeR("S"), Zeit: model.ZeitOptionen{FromDate: frueh}}})
	pruefe(t, p, "/S", "toDate=2025-01-02", erw{url: &model.ODataURL{Ressource: mengeR("S"), Zeit: model.ZeitOptionen{ToDate: spaet}}})
}
