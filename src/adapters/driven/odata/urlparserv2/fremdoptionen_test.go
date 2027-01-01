package urlparserv2_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/adapters/driven/odata/urlparserv2"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// Die erwarteten Werte kommen aus den Verträgen der Zeit- und Blätteroptionen.
// Jede Zeile benennt neben dem gültigen Wert einen Fehler der eigenen Grammatik.
func TestFremdSchalter(t *testing.T) {
	tag := model.Datum{Gesetzt: true, Text: "2024-02-29"}
	for schalter := range 8 {
		fremd, zeit, blatt := schalter&1 != 0, schalter&2 != 0, schalter&4 != 0
		var opts []urlparserv2.Option
		if fremd {
			opts = append(opts, urlparserv2.WithFremdoptionen())
		}
		if zeit {
			opts = append(opts, urlparserv2.WithZeit())
		}
		if blatt {
			opts = append(opts, urlparserv2.WithBlaettern())
		}
		p := urlparserv2.New(opts...)
		for _, f := range []struct {
			name, wert string
			aktiv      bool
			soll       erw
		}{
			{"asOfDate", tag.Text, zeit, zeitErwartung(model.ZeitOptionen{AsOfDate: tag})},
			{"fromDate", tag.Text, zeit, zeitErwartung(model.ZeitOptionen{FromDate: tag})},
			{"toDate", tag.Text, zeit, zeitErwartung(model.ZeitOptionen{ToDate: tag})},
			{"paging", "offset", blatt, blOk(model.Blaettern{Modus: model.BlaetternOffset})},
			{"customPageSize", "7", blatt, blOk(model.Blaettern{Groesse: 7})},
			{"$skiptoken", "abc", blatt, blOk(model.Blaettern{Token: "abc"})},
		} {
			for _, name := range []string{f.name, pct(f.name)} {
				q := name + "=" + f.wert
				if !f.aktiv {
					if f.name == "$skiptoken" {
						pruefe(t, p, "/S", q, kmp(model.KompatOption, "query/1"))
					} else {
						pruefe(t, p, "/S", q, optOk(sonstige(f.name, f.wert)))
						pruefe(t, p, "/S", name+"=x", optOk(sonstige(f.name, "x")))
					}
					continue
				}
				pruefe(t, p, "/S", q, f.soll)
				for _, defekt := range []string{"", "=", "=!"} {
					pruefe(t, p, "/S", name+defekt, ung(model.URLWert, "query/1"))
				}
				pruefe(t, p, "/S", q+"&"+f.name+"=%FF", ung(model.URLOptionDoppelt, "query/2"))
			}
		}
		pruefe(t, p, "/S", "sap-client=a&@x=1", optOk(sonstige("sap-client", "a", "@x", "1")))
		soll := optOk(sonstige("recordStatus", "x"))
		if fremd {
			soll = kmp(model.KompatOption, "query/1")
		}
		pruefe(t, p, "/S", "recordStatus=x", soll)
	}
}

func zeitErwartung(z model.ZeitOptionen) erw {
	return erw{url: &model.ODataURL{Ressource: mengeR("S"), Zeit: z}}
}

func TestFremdNamen(t *testing.T) {
	p := urlparserv2.New(urlparserv2.WithFremdoptionen(), urlparserv2.WithZeit(), urlparserv2.WithBlaettern())
	for _, c := range "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ_0123456789-." {
		name := "x" + string(c)
		pruefe(t, p, "/S", name, kmp(model.KompatOption, "query/1"))
		if strings.ContainsRune("0123456789-.", c) {
			pruefe(t, p, "/S", string(c), ung(model.URLOptionName, "query/1"))
		} else {
			pruefe(t, p, "/S", string(c), kmp(model.KompatOption, "query/1"))
		}
	}
	pruefe(t, p, "/S", "", okR(mengeR("S")))
	pruefe(t, p, "/S", "sap-client=1&foo=2&foo=3", kmp(model.KompatOption, "query/2"))
	pruefe(t, p, "/S", "sap-"+strings.Repeat("x", 124), optOk(sonstige("sap-"+strings.Repeat("x", 124), "")))
	pruefe(t, p, "/S", "sap-"+strings.Repeat("x", 125), ung(model.URLOptionName, "query/1"))
	for _, name := range []string{"recordStatus", "versionId", "filterParentDate", "a", "_", "x.-0", "sap", "SAP-client", "sAp-a", "saP-a", "sap_", strings.Repeat("x", 128)} {
		for _, wert := range []string{"", "=", "=wert", "=%FF", "=%00", "=%zz"} {
			pruefe(t, p, "/S", name+wert, kmp(model.KompatOption, "query/1"))
		}
	}
	for _, name := range []string{"", "1a", ".", "-", "a!", "@", "@1", "@a-b", "$unbekannt", "sap-!", "a+b", "%2573ap-client", strings.Repeat("a", 129)} {
		pruefe(t, p, "/S", name+"=%FF", ung(model.URLOptionName, "query/1"))
	}
	for _, n := range []string{"%", "%00", "%FF", "%zz", "sap-%C0%80", "@%00"} {
		pruefe(t, p, "/S", n, ung(model.URLKodierung, "query/1"))
	}
	for _, n := range []string{"asOfDate", "fromDate", "toDate", "paging", "customPageSize", "sap-client", "@Name", "versionId"} {
		q := n + "=x"
		for i := range len(n) {
			for _, form := range []string{"%%%02X", "%%%02x"} {
				kodiert := n[:i] + fmt.Sprintf(form, n[i]) + n[i+1:]
				a, err := p.ParseURL("/S", q)
				b, fehler := p.ParseURL("/S", kodiert+"=x")
				if !reflect.DeepEqual(a, b) || !reflect.DeepEqual(err, fehler) {
					t.Errorf("%s und %s: %+v %v, %+v %v", n, kodiert, a, err, b, fehler)
				}
			}
			if n[0] != '@' && (!strings.HasPrefix(n, "sap-") || i < 3) {
				falsch := n[:i] + string(n[i]^32) + n[i+1:]
				pruefe(t, p, "/S", falsch+"=x", kmp(model.KompatOption, "query/1"))
			}
		}
	}
}

func TestFremdAusnahmen(t *testing.T) {
	for _, leer := range []bool{false, true} {
		p := urlparserv2.New(urlparserv2.WithFremdoptionen(), urlparserv2.WithPlusLeerzeichen(leer))
		wert := "a++"
		if leer {
			wert = "a +"
		}
		for _, name := range []string{"sap-", "sap-client", "sap-A", "@a", "@_1"} {
			q := name + "&" + pct(name) + "=&" + name + "=a+%2B"
			pruefe(t, p, "/S", q, optOk(sonstige(name, "", name, "", name, wert)))
			pruefe(t, p, "/S", name+"=%zz", ung(model.URLKodierung, "query/1"))
		}
	}
}

func TestFremdRang(t *testing.T) {
	p := urlparserv2.New(urlparserv2.WithFremdoptionen(), urlparserv2.WithBlaettern(), urlparserv2.WithZeit())
	for _, name := range []string{"recordStatus", "versionId", "filterParentDate", "eigen"} {
		fremd := pct(name) + "=%FF"
		pruefe(t, p, "/S", "sap-x=1&"+fremd, kmp(model.KompatOption, "query/2"))
		pruefe(t, p, "/S/", fremd, ung(model.URLSegment, "pfad/2"))
		pruefe(t, p, "/S/N", fremd, kmp(model.KompatPfad, "pfad/2"))
		for _, fall := range []struct {
			q string
			u model.URLUrsache
		}{
			{"%FF=x", model.URLKodierung}, {"@1", model.URLOptionName}, {"sap-x=%FF", model.URLKodierung},
			{"@k=%FF", model.URLKodierung}, {"$top=-1", model.URLWert}, {"$skip=-1", model.URLWert},
			{"$inlinecount=x", model.URLWert}, {"$orderby=", model.URLWert}, {"$select=", model.URLWert},
			{"$format=", model.URLWert}, {"$filter=", model.URLWert}, {"customPageSize=0", model.URLWert},
			{"paging=X", model.URLWert}, {"$skiptoken=!", model.URLWert}, {"asOfDate=x", model.URLWert},
			{"fromDate=x", model.URLWert}, {"toDate=x", model.URLWert},
		} {
			pruefe(t, p, "/S", fremd+"&&"+fall.q, ung(fall.u, "query/2"))
			pruefe(t, p, "/S", fall.q+"&&"+fremd, ung(fall.u, "query/1"))
		}
		for _, q := range []string{"customPageSize=1", "paging=offset", "$skiptoken=x", "asOfDate=2024-01-01", "fromDate=2025-02-01", "toDate=2026-03-01", "$top=0"} {
			doppelt := q + "&" + q
			pruefe(t, p, "/S", fremd+"&"+doppelt, ung(model.URLOptionDoppelt, "query/3"))
			pruefe(t, p, "/S", doppelt+"&"+fremd, ung(model.URLOptionDoppelt, "query/2"))
		}
		for _, f := range []struct {
			q string
			k model.KompatUrsache
		}{
			{"zweite", model.KompatOption}, {"$count=true", model.KompatOption}, {"$format=atom", model.KompatFormat}, {"$filter=X", model.KompatFilter},
		} {
			pruefe(t, p, "/S", fremd+"&"+f.q, kmp(model.KompatOption, "query/1"))
			pruefe(t, p, "/S", f.q+"&"+fremd, kmp(f.k, "query/1"))
		}
	}
}
