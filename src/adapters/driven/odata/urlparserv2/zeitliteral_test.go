package urlparserv2_test

import (
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/adapters/driven/odata/urlparserv2"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

func zeitliteralFormen(iso string) [2]string { return [2]string{iso, "datetimeoffset'" + iso + "'"} }

type zeitliteralFilterfall struct {
	text string
	ast  flBaum
}

func zeitliteralFilterfaelle(literal, utc string) [4]zeitliteralFilterfall {
	name, wert := flEig("Zeit"), flLit(model.LiteralZeitpunkt, utc)
	liste := flIn("Zeit", flLiteral(model.LiteralZeitpunkt, utc), flLiteral(model.LiteralZeitpunkt, "2024-01-02T03:04:05Z"))
	ausdruecke := flInFormen("Zeit in", []string{literal, "2024-01-02T03:04:05Z"})
	return [4]zeitliteralFilterfall{
		{"Zeit eq " + literal, flBin("eq", name, wert)},
		{literal + " eq Zeit", flBin("eq", wert, name)},
		{ausdruecke[0], liste},
		{ausdruecke[1], liste},
	}
}

// TestZeitliteralFormen prüft beide Formen, Einzel- und zusammengesetzte Schlüssel und die vier Filterstellen (SPEC-173 Nr. 3, 5 und 10).
func TestZeitliteralFormen(t *testing.T) {
	faelle := []struct{ iso, utc string }{
		{"2020-01-02T00:01", "2020-01-02T00:01:00Z"},
		{"2020-01-02T00:01Z", "2020-01-02T00:01:00Z"},
		{"2020-01-02T00:01:12+05:30", "2020-01-01T18:31:12Z"},
		{"2020-01-02T00:01:12.123456789123+0530", "2020-01-01T18:31:12.123456789123Z"},
		{"2020-01-02T00:01:12-05:30", "2020-01-02T05:31:12Z"},
		{"2020-01-02T00:01:12.012000000000-0530", "2020-01-02T05:31:12.012Z"},
		{"0001-01-01T23:59:59+23:59", "0001-01-01T00:00:59Z"},
		{"9999-12-31T00:00-2359", "9999-12-31T23:59:00Z"},
	}
	for _, f := range faelle {
		for _, lit := range zeitliteralFormen(f.iso) {
			pruefeZeitSchluessel(t, lit, f.utc)
			for _, fl := range zeitliteralFilterfaelle(lit, f.utc) {
				flGut(t, fl.text, fl.ast)
				pruefe(t, flMitLeser(), "/S", flQ(fl.text), optOk(model.Optionen{
					Filter: &model.FilterOption{Text: fl.text, Ausdruck: fl.ast},
				}))
			}
		}
	}
}

func pruefeZeitSchluessel(t *testing.T, lit, utc string) {
	t.Helper()
	p := urlparserv2.New()
	for _, text := range []string{lit, strings.ReplaceAll(lit, "+", "%2B")} {
		a := teil("A", model.LiteralZeitpunkt, utc)
		b := teil("B", model.LiteralZeitpunkt, utc)
		pruefe(t, p, "/S("+text+")", "", keyOk(model.LiteralZeitpunkt, utc))
		pruefe(t, p, "/S(A="+text+",B=1)", "", okR(entityR("S", a, teil("B", model.LiteralZahl, "1"))))
		pruefe(t, p, "/S(A=1,B="+text+")", "", okR(entityR("S", teil("A", model.LiteralZahl, "1"), b)))
	}
}

// TestZeitliteralSchreibweisen prüft alle ASCII-Schreibweisen des Präfixes mit repräsentativem UTC-Zeitpunkt.
func TestZeitliteralSchreibweisen(t *testing.T) {
	const praefix, iso, utc = "datetimeoffset", "'2020-01-02T03:04:05-01:30'", "2020-01-02T04:34:05Z"
	p := urlparserv2.New()
	for maske := 0; maske < 1<<len(praefix); maske++ {
		lit := schreibweise(praefix, maske) + iso
		pruefe(t, p, "/S("+lit+")", "", keyOk(model.LiteralZeitpunkt, utc))
		flGut(t, "Zeit eq "+lit, flBin("eq", flEig("Zeit"), flLit(model.LiteralZeitpunkt, utc)))
	}
}

// TestZeitliteralPlus prüft das Plus-Escaping an jeder Filterposition und in beiden Schreibweisen (SPEC-173 Nr. 8).
func TestZeitliteralPlus(t *testing.T) {
	const utc = "2020-01-02T03:04:05Z"
	for i, lit := range zeitliteralFormen("2020-01-02T08:34:05+05:30") {
		for _, f := range zeitliteralFilterfaelle(lit, utc) {
			roh := "$filter=" + strings.ReplaceAll(f.text, " ", "%20")
			kodiert := strings.ReplaceAll(roh, "+", "%2B")
			want := optOk(model.Optionen{Filter: &model.FilterOption{Text: f.text, Ausdruck: f.ast}})
			for _, leer := range []bool{false, true} {
				p := urlparserv2.New(urlparserv2.WithFilter(urlparserv2.NewFilterLeser()), urlparserv2.WithPlusLeerzeichen(leer))
				pruefe(t, p, "/S", kodiert, want)
				if leer {
					u := model.URLWert
					if i == 1 {
						u = model.URLLiteral
					}
					pruefe(t, p, "/S", roh, ung(u, "query/1"))
				} else {
					pruefe(t, p, "/S", roh, want)
				}
			}
		}
	}
}

// TestZeitliteralFehler prüft Form, Länge und die Fehlerorte der Schlüssel- und Filterformen (SPEC-173 Nr. 3 und 5).
func TestZeitliteralFehler(t *testing.T) {
	p := flMitLeser()
	for _, iso := range []string{
		"0000-01-02T00:00", "0001-01-01T00:00:00+00:01", "9999-12-31T23:59:59-0001", "2023-02-29T01:00",
		"2020-01-02T24:00", "2020-01-02T00:60", "2020-01-02T00:01:60", "2020-01-02T00:01:00.",
		"2020-01-02T00:01:00.1234567891234", "2020-01-02T00:01:00+0060", "2020-01-02T00:01:00-24:00", "2020-01-02Tdefekt",
	} {
		for _, lit := range zeitliteralFormen(iso) {
			zeitliteralFehlerformen(t, p, lit, model.URLLiteral, model.URLLiteral)
		}
	}
	for _, lit := range []string{"2020-01-02", "2020-01-02t00:00Z"} {
		zeitliteralFehlerformen(t, p, lit, model.URLLiteral, model.URLWert)
	}
	for n := 512; n <= 513; n++ {
		for _, h := range []struct{ vor, nach string }{{"2020-01-02T", ""}, {"datetimeoffset'2020-01-02T", "'"}} {
			ursache := model.URLLiteral
			if n == 513 {
				ursache = model.URLZuLang
			}
			lit := h.vor + strings.Repeat("x", n-len(h.vor)-len(h.nach)) + h.nach
			zeitliteralFehlerformen(t, p, lit, ursache, ursache)
		}
	}
}

func zeitliteralFehlerformen(t *testing.T, p *urlparserv2.Parser, lit string, schluessel, filter model.URLUrsache) {
	t.Helper()
	for _, k := range []string{lit, "A=" + lit + ",B=1", "A=1,B=" + lit} {
		pruefe(t, p, "/S("+k+")", "", ung(schluessel, "pfad/1"))
	}
	for _, form := range zeitliteralFilterfaelle(lit, "2020-01-01T00:00:00Z") {
		flFehler(t, form.text, flU(filter))
		pruefe(t, p, "/S", flQ(form.text), ung(filter, "query/1"))
	}
}

// TestZeitliteralRang prüft ISO-Formfehler gegen erste Fehler, Query-Priorität und den 1001. Listenplatz.
func TestZeitliteralRang(t *testing.T) {
	p := flMitLeser()
	werte := strings.Repeat("2020-01-02T00:01Z,", 999)
	for _, lit := range zeitliteralFormen("2020-01-02T00:01+2400") {
		flFehler(t, "Zeit eq "+lit+" and length(Name)", flU(model.URLLiteral))
		flFehler(t, "length(Name) and Zeit eq "+lit, flK(model.KompatFilter))
		pruefe(t, p, "/S", "$expand=A&"+flQ("Zeit eq "+lit), ung(model.URLLiteral, "query/2"))
		pruefe(t, p, "/S", flQ("Zeit eq "+lit)+"&$expand=A", ung(model.URLLiteral, "query/1"))
		for _, h := range []struct{ auf, zu string }{{"(", ")"}, {"", ""}} {
			flFehler(t, "Zeit in "+h.auf+werte+lit+",2020-01-01T00:00Z"+h.zu, flU(model.URLLiteral))
			flFehler(t, "Zeit in "+h.auf+werte+"2020-01-01T00:00Z,"+lit+h.zu, flU(model.URLZuViele))
		}
	}
}
