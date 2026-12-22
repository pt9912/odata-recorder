package jsoncodecv2_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/adapters/driven/odata/jsoncodecv2"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
)

var _ outbound.LinkseitenCodec = (*jsoncodecv2.Leser)(nil)

const linkLeer = `{"d":{"results":[]}}`

func linkNavigationen() []model.Linknavigation {
	return []model.Linknavigation{{Name: "Viele", ZielSet: "Ziele", Sammlung: true}, {Name: "Ein", ZielSet: "Ziele"}}
}

func linkTyp(name string, p model.Property, verbund bool) model.EntityType {
	p.Name = "Id"
	t := model.EntityType{Name: name, Keys: []string{"Id"}, Properties: []model.Property{p, {Name: "Sonst", EdmType: "Edm.Int32"}}}
	if verbund {
		t.Keys = []string{"Teil", "Id"}
		t.Properties = append(t.Properties, model.Property{Name: "Teil", EdmType: "Edm.String"})
	}
	return t
}

func linkModell(q, z model.Property, verbund bool) model.ServiceModel {
	qt := linkTyp("Ns.Q", q, verbund)
	qt.NavigationProperties = []model.NavigationProperty{{Name: "Ein", Target: "Ns.Z"}, {Name: "Viele", Target: "Ns.Z", Collection: true}}
	zt := linkTyp("Ns.Z", z, verbund)
	kind, enkel := zt, zt
	kind.Name, kind.BaseType = "Ns.Kind", zt.Name
	enkel.Name, enkel.BaseType = "Ns.Enkel", kind.Name
	fremd := linkTyp("Ns.Fremd", z, verbund)
	abstrakt := enkel
	abstrakt.Name, abstrakt.Abstract = "Ns.Abstrakt", true
	qkind := qt
	qkind.Name, qkind.BaseType = "Ns.QKind", qt.Name
	return model.NeuesServiceModel("2.0", []string{"Ns"}, []model.EntityType{qt, zt, kind, enkel, fremd, abstrakt, qkind},
		[]model.EntitySet{{Name: "Quellen", EntityType: qt.Name}, {Name: "Ziele", EntityType: kind.Name}, {Name: "Andere", EntityType: kind.Name}, {Name: "OhneTyp", EntityType: "Ns.Fehlend"}},
		[]model.NavigationBinding{{Set: "Quellen", Path: "Viele", Target: "C/Ziele"}, {Set: "Quellen", Path: "Ein", Target: "D/Ziele"}})
}

func linkStandardmodell() model.ServiceModel {
	p := model.Property{EdmType: "Edm.Int32"}
	return linkModell(p, p, false)
}

func linkSeite(t *testing.T, m model.ServiceModel, nav []model.Linknavigation, body string) model.Linkseite {
	t.Helper()
	s, err := jsoncodecv2.New().ParseLinkseite(context.Background(), strings.NewReader(body), m, "Quellen", nav, eGrenze)
	if err != nil {
		t.Fatalf("Linkseite %s: %v", body, err)
	}
	return s
}

func linkPruefe(t *testing.T, m model.ServiceModel, nav []model.Linknavigation, body string, erwartet model.Linkseite) {
	t.Helper()
	if got := linkSeite(t, m, nav, body); !reflect.DeepEqual(got, erwartet) {
		t.Errorf("%s: Ergebnis %+v, erwartet %+v", body, got, erwartet)
	}
}

func linkDatenfehler(t *testing.T, s model.Linkseite, err error, u model.DatenUrsache, ort string) {
	t.Helper()
	var df *model.DatenFehler
	if !errors.As(err, &df) || df.Ursache != u || df.Ort != ort || df.Code() != model.CodeE6101 || !errors.Is(err, model.ErrDatenUngueltig) {
		t.Errorf("Datenfehler %v, erwartet %s an %q", err, u, ort)
	}
	if !reflect.DeepEqual(s, model.Linkseite{}) {
		t.Errorf("Fehler mit Teilergebnis: %+v", s)
	}
}

func linkUngueltig(t *testing.T, s model.Linkseite, err error) {
	t.Helper()
	var df *model.DatenFehler
	var code interface{ Code() model.Code }
	if !errors.Is(err, model.ErrUngueltig) || errors.As(err, &df) || errors.As(err, &code) || !reflect.DeepEqual(s, model.Linkseite{}) {
		t.Errorf("Programmfehler mit Nullwert erwartet, erhalten %+v, %v", s, err)
	}
}

// R1: Die statischen Fehler gehen dem Kontext und beide der Aufloesung des Quell-Sets und der Modellbindung vor.
func TestLinkseiteSatz(t *testing.T) {
	if (outbound.CodecSatz{}).Linkseiten != nil {
		t.Fatal("Nullwert des Satzes hat einen Linkseitenleser")
	}
	satz := outbound.CodecSatz{Linkseiten: jsoncodecv2.New()}
	got, err := satz.Linkseiten.ParseLinkseite(context.Background(), strings.NewReader(linkLeer), linkStandardmodell(), "Quellen", linkNavigationen(), eGrenze)
	if err != nil || !reflect.DeepEqual(got, model.Linkseite{Quellen: []model.Linkquelle{}, Fortsetzung: model.Linkfortsetzung{Art: model.LinkEnde}}) {
		t.Errorf("Linkseite im Satz: %+v %v", got, err)
	}
}

func TestLinkseiteVorpruefungen(t *testing.T) {
	m := linkStandardmodell()
	leser := jsoncodecv2.New()
	done, cancel := context.WithCancel(context.Background())
	cancel()
	for _, ctx := range []context.Context{context.Background(), done} {
		for _, set := range []string{"Quellen", "unbekannt", "OhneTyp"} {
			for _, f := range []string{"nil ctx", "nil src", "leerer Setname", "Grenze 0", "Grenze -1", "Nullmodell", "V4", "nil Liste", "leere Liste"} {
				strom := eStromText(linkLeer)
				c, src, mod, name, grenze, navs := ctx, io.Reader(strom), m, set, eGrenze, linkNavigationen()
				switch f {
				case "nil ctx":
					c = nil
				case "nil src":
					src = nil
				case "leerer Setname":
					name = ""
				case "Grenze 0":
					grenze = 0
				case "Grenze -1":
					grenze = -1
				case "Nullmodell":
					mod = model.ServiceModel{}
				case "V4":
					mod = model.NeuesServiceModel("4.0", m.Namespaces(), m.EntityTypes(), m.EntitySets(), m.NavigationBindings())
				case "nil Liste":
					navs = nil
				case "leere Liste":
					navs = []model.Linknavigation{}
				}
				s, err := leser.ParseLinkseite(c, src, mod, name, navs, grenze)
				linkUngueltig(t, s, err)
				if strom.readN != 0 {
					t.Errorf("%s: %d Reads", f, strom.readN)
				}
			}
			for i := range linkNavigationen() {
				for _, f := range []string{"leerer Name", "leeres Ziel", "doppelt", "fremder Name", "fremdes Ziel", "andere Kardinalitaet"} {
					strom := eStromText(linkLeer)
					navs := linkNavigationen()
					statisch := true
					switch f {
					case "leerer Name":
						navs[i].Name = ""
					case "leeres Ziel":
						navs[i].ZielSet = ""
					case "doppelt":
						navs[i].Name = navs[1-i].Name
					case "fremder Name":
						navs[i].Name, statisch = "fremd", false
					case "fremdes Ziel":
						navs[i].ZielSet, statisch = "Andere", false
					case "andere Kardinalitaet":
						navs[i].Sammlung, statisch = !navs[i].Sammlung, false
					}
					s, err := leser.ParseLinkseite(ctx, strom, m, set, navs, eGrenze)
					switch {
					case statisch:
						linkUngueltig(t, s, err)
					case ctx.Err() != nil:
						if err != ctx.Err() || !reflect.DeepEqual(s, model.Linkseite{}) {
							t.Errorf("%s: Kontextfehler erwartet, %+v %v", f, s, err)
						}
					case set != "Quellen":
						linkDatenfehler(t, s, err, model.DatenEntitySet, set)
					default:
						linkUngueltig(t, s, err)
					}
					if strom.readN != 0 {
						t.Errorf("%s: %d Reads", f, strom.readN)
					}
				}
			}
		}
	}
}

func TestLinkseiteModellbindung(t *testing.T) {
	m := linkStandardmodell()
	for i, nav := range linkNavigationen() {
		for _, f := range []string{"Bedingung", "kein Binding", "doppelt", "mehrdeutig", "falscher Pfad", "falsches Set", "falsches Ziel", "unbekanntes Ziel", "Zieltyp", "Basistyp unbekannt", "Basistyp im Ring", "Zielset ohne Typ"} {
			t.Run(fmt.Sprintf("%s/%s", nav.Name, f), func(t *testing.T) {
				typen, sets, bindings := m.EntityTypes(), m.EntitySets(), m.NavigationBindings()
				switch f {
				case "Bedingung":
					for n := range typen[0].NavigationProperties {
						if typen[0].NavigationProperties[n].Name == nav.Name {
							typen[0].NavigationProperties[n].ReferenzbedingungDeklariert = true
						}
					}
				case "kein Binding":
					bindings = slices.Delete(bindings, i, i+1)
				case "doppelt":
					bindings = append(bindings, bindings[i])
				case "mehrdeutig":
					bindings = append(bindings, model.NavigationBinding{Set: "Quellen", Path: nav.Name, Target: "Andere"})
				case "falscher Pfad":
					bindings[i].Path = "fremd"
				case "falsches Set":
					bindings[i].Set = "Andere"
				case "falsches Ziel":
					bindings[i].Target = "D/Andere"
				case "unbekanntes Ziel":
					bindings[i].Target = "D/unbekannt"
				case "Zieltyp":
					sets[1].EntityType = "Ns.Fremd"
				case "Basistyp unbekannt":
					typen[2].BaseType = "fremd"
				case "Basistyp im Ring":
					typen[2].BaseType = "Ns.Enkel"
				case "Zielset ohne Typ":
					sets[1].EntityType = "fremd"
				}
				mod := model.NeuesServiceModel("2.0", m.Namespaces(), typen, sets, bindings)
				strom := eStromText(linkLeer)
				s, err := jsoncodecv2.New().ParseLinkseite(context.Background(), strom, mod, "Quellen", linkNavigationen(), eGrenze)
				linkUngueltig(t, s, err)
				if strom.readN != 0 {
					t.Errorf("%d Reads", strom.readN)
				}
			})
		}
	}
	for i := range linkNavigationen() {
		navs := linkNavigationen()
		navs[i].Name = "Fremd"
		bindungen := append(m.NavigationBindings(), model.NavigationBinding{Set: "Quellen", Path: "Fremd", Target: "Ziele"})
		mod := model.NeuesServiceModel("2.0", m.Namespaces(), m.EntityTypes(), m.EntitySets(), bindungen)
		strom := eStromText(linkLeer)
		got, err := jsoncodecv2.New().ParseLinkseite(context.Background(), strom, mod, "Quellen", navs, eGrenze)
		linkUngueltig(t, got, err)
		if strom.readN != 0 {
			t.Errorf("Fremder Navigationsname: %d Reads", strom.readN)
		}
	}
	// Ein fremdes Binding mit gleichem Pfad oder ein anderer Pfad am gleichen Set stoert die eindeutige Bindung nicht.
	bindings := append(m.NavigationBindings(), model.NavigationBinding{Set: "Andere", Path: "Viele", Target: "Andere"}, model.NavigationBinding{Set: "Quellen", Path: "Fremd", Target: "Andere"})
	mod := model.NeuesServiceModel("2.0", m.Namespaces(), m.EntityTypes(), m.EntitySets(), bindings)
	linkPruefe(t, mod, linkNavigationen(), linkLeer, model.Linkseite{Quellen: []model.Linkquelle{}, Fortsetzung: model.Linkfortsetzung{Art: model.LinkEnde}})
	for _, zielpfad := range []string{"Ziele", "C/Ziele", "C/D/Ziele"} {
		for _, typname := range []string{"Ns.Z", "Ns.Kind", "Ns.Enkel"} {
			sets, bindings := m.EntitySets(), m.NavigationBindings()
			sets[1].EntityType = typname
			for i := range bindings {
				bindings[i].Target = zielpfad
			}
			mod := model.NeuesServiceModel("2.0", m.Namespaces(), m.EntityTypes(), sets, bindings)
			linkPruefe(t, mod, linkNavigationen(), linkLeer, model.Linkseite{Quellen: []model.Linkquelle{}, Fortsetzung: model.Linkfortsetzung{Art: model.LinkEnde}})
		}
	}
}

func TestLinkseiteLesen(t *testing.T) {
	m, navs, leser := linkStandardmodell(), linkNavigationen(), jsoncodecv2.New()
	kontext := context.Background()
	for _, n := range []int{len(linkLeer) - 1, len(linkLeer), len(linkLeer) + 1} {
		for teil := range len(linkLeer) + 1 {
			strom := eStromGeteilt([]byte(linkLeer), teil)
			s, err := leser.ParseLinkseite(kontext, strom, m, "Quellen", navs, int64(n))
			if n < len(linkLeer) {
				linkDatenfehler(t, s, err, model.DatenZuGross, "")
			} else if err != nil || len(s.Quellen) != 0 || s.Quellen == nil || s.Fortsetzung.Art != model.LinkEnde {
				t.Errorf("Grenze %d, Teilung %d: %+v %v", n, teil, s, err)
			}
			rest := n + 1
			for i, angefordert := range strom.angefordert {
				if angefordert > rest {
					t.Errorf("Read %d: %d > %d", i, angefordert, rest)
				}
				rest -= strom.geliefert[i]
			}
			strom.verboten(t, "Grenze")
		}
	}
	if s, err := leser.ParseLinkseite(kontext, strings.NewReader(linkLeer), m, "Quellen", navs, math.MaxInt64); err != nil || s.Fortsetzung.Art != model.LinkEnde {
		t.Errorf("MaxInt64: %+v %v", s, err)
	}
	for _, klammer := range [][2]string{{"[", "]"}, {`{"X":`, "}"}} {
		for _, tiefe := range []int{511, 512, 513} {
			body := `{"d":{"results":[{"Id":1,"Ignoriert":` + strings.Repeat(klammer[0], tiefe-4) + `0` + strings.Repeat(klammer[1], tiefe-4) + `}]}}`
			s, err := leser.ParseLinkseite(kontext, strings.NewReader(body), m, "Quellen", navs, eGrenze)
			if tiefe > 512 {
				linkDatenfehler(t, s, err, model.DatenTiefe, "")
			} else if err != nil || len(s.Quellen) != 1 || s.Quellen[0].Schluessel != "1" {
				t.Errorf("Tiefe %d: %+v %v", tiefe, s, err)
			}
		}
	}
	for _, objekt := range []string{
		`{"d":{},%s}`,                                                    // Wurzel
		`{"d":{"results":[],%s}}`,                                        // d
		`{"d":{"results":[{"Id":1,%s}]}}`,                                // Quelle
		`{"d":{"results":[{"Id":1,"__metadata":{%s}}]}}`,                 // Quellmetadata
		`{"d":{"results":[{"Id":1,"Viele":{"results":[],%s}}]}}`,         // Sammlung
		`{"d":{"results":[{"Id":1,"Viele":{"results":[{"Id":2,%s}]}}]}}`, // Ziel der Sammlung
		`{"d":{"results":[{"Id":1,"Ein":{"Id":2,%s}}]}}`,                 // Einzelziel
		`{"d":{"results":[{"Id":1,"Ein":{"Id":2,"__metadata":{%s}}}]}}`,  // Zielmetadata
		`{"d":{"results":[{"Id":1,"Ignoriert":[{"X":{%s}}]}]}}`,          // unbekannte Property
	} {
		for _, zweiter := range []string{`"a"`, `"` + esc("0061") + `"`} {
			body := fmt.Sprintf(objekt, `"a":1,`+zweiter+`:1`)
			s, err := leser.ParseLinkseite(kontext, strings.NewReader(body), m, "Quellen", navs, eGrenze)
			linkDatenfehler(t, s, err, model.DatenDoppelterName, "")
		}
	}
	for _, f := range []struct {
		body    string
		ursache model.DatenUrsache
	}{
		{linkLeer + `x`, model.DatenSyntax}, {linkLeer + `null`, model.DatenSyntax}, {`{"d":`, model.DatenSyntax},
		{string([]byte{239, 187, 191}) + linkLeer, model.DatenKodierung},
		{`{"d":{"results":[{"Id":1,"X":"` + string([]byte{0xc3, 0x28}) + `"}]}}`, model.DatenKodierung},
		{`{"d":{"results":[{"Id":1,"X":"` + esc("d800") + `"}]}}`, model.DatenKodierung},
	} {
		s, err := leser.ParseLinkseite(kontext, strings.NewReader(f.body), m, "Quellen", navs, eGrenze)
		linkDatenfehler(t, s, err, f.ursache, "")
	}
	for _, body := range []string{`{"x":{"a":1,"a":2}}`, `{"d":{"results":null,"x":{"a":1,"a":2}}}`, `{"d":{"x":0,"results":[{"Id":1,"Id":2}]}}`} {
		got, err := leser.ParseLinkseite(kontext, strings.NewReader(body), m, "Quellen", navs, eGrenze)
		linkDatenfehler(t, got, err, model.DatenDoppelterName, "")
	}
	quelle := errors.New("Stromfehler")
	for _, e := range []error{quelle, io.ErrUnexpectedEOF, fmt.Errorf("eingepackt: %w", io.EOF)} {
		for _, body := range []string{"", `{"d":`, linkLeer} {
			for _, getrennt := range []bool{false, true} {
				schritte := []eSchritt{{daten: []byte(body), err: e}}
				if getrennt {
					schritte = []eSchritt{{daten: []byte(body)}, {err: e}}
				}
				strom := eNeuerStrom(schritte...)
				seite, err := leser.ParseLinkseite(kontext, strom, m, "Quellen", navs, eGrenze)
				if !errors.Is(err, e) || !reflect.DeepEqual(seite, model.Linkseite{}) {
					t.Errorf("%q: %+v %v, erwartet %v", body, seite, err, e)
				}
				strom.verboten(t, "Stromfehler")
			}
		}
	}
	for _, e := range []error{io.EOF, quelle} {
		strom := eNeuerStrom(eSchritt{daten: []byte(`{x`), err: e})
		s, err := leser.ParseLinkseite(kontext, strom, m, "Quellen", navs, eGrenze)
		linkDatenfehler(t, s, err, model.DatenSyntax, "")
		strom = eNeuerStrom(eSchritt{daten: []byte(linkLeer), err: e})
		s, err = leser.ParseLinkseite(kontext, strom, m, "Quellen", navs, int64(len(linkLeer)-1))
		linkDatenfehler(t, s, err, model.DatenZuGross, "")
	}
	// Der bestehende Strom-Fake zeichnet auch alle optionalen io-Schnittstellen auf.
	body := []byte(`{"d":{"results":[{"Id":1,"Ein":{"Id":2,"X":"` + esc("0061") + string([]byte{0xc3, 0xa9}) + `"}}]}}`)
	erwartet := linkSeite(t, m, navs, string(body))
	for _, laengen := range append([][]int{nil, slices.Repeat([]int{1}, len(body))}, func() [][]int {
		var teile [][]int
		for i := 1; i < len(body); i++ {
			teile = append(teile, []int{i})
		}
		return teile
	}()...) {
		strom := eStromGeteilt(body, laengen...)
		s, err := leser.ParseLinkseite(kontext, strom, m, "Quellen", navs, eGrenze)
		if err != nil || !reflect.DeepEqual(s, erwartet) {
			t.Errorf("Zerlegung %v: %+v %v", laengen, s, err)
		}
		strom.verboten(t, "Zerlegung")
	}
}

func TestLinkseiteLesekontext(t *testing.T) {
	for _, kontextFehler := range []error{context.Canceled, context.DeadlineExceeded} {
		for ab := 1; ab <= 5; ab++ {
			strom := eNeuerStrom(eSchritt{daten: []byte(`{"d":`)}, eSchritt{daten: []byte(`{"results":`)}, eSchritt{daten: []byte(`[]}}`), err: io.EOF})
			ctx := &eKontext{log: strom.log, ab: ab, err: kontextFehler}
			s, err := jsoncodecv2.New().ParseLinkseite(ctx, strom, linkStandardmodell(), "Quellen", linkNavigationen(), eGrenze)
			if err != kontextFehler || !reflect.DeepEqual(s, model.Linkseite{}) || strom.readN != max(0, ab-2) {
				t.Errorf("Abbruch %d: %+v %v, %d Reads", ab, s, err, strom.readN)
			}
			strom.verboten(t, "Kontext")
		}
		strom := eNeuerStrom(eSchritt{daten: []byte(`{x`)})
		ctx := &eKontext{log: strom.log, ab: 3, err: kontextFehler}
		s, err := jsoncodecv2.New().ParseLinkseite(ctx, strom, linkStandardmodell(), "Quellen", linkNavigationen(), eGrenze)
		linkDatenfehler(t, s, err, model.DatenSyntax, "")
	}
}

func TestLinkseiteHuelleUndLesefolge(t *testing.T) {
	m, nav := linkStandardmodell(), linkNavigationen()
	for _, f := range []struct{ body, ort string }{
		{`{}`, "/d"}, {`{"x":{}}`, "/d"}, {`{"d":{"results":[]},"x":0}`, "/x"}, {`{"d":{"x":0}}`, "/d/x"}, {`{"d":{}}`, "/d/results"},
	} {
		s, err := jsoncodecv2.New().ParseLinkseite(context.Background(), strings.NewReader(f.body), m, "Quellen", nav, eGrenze)
		linkDatenfehler(t, s, err, model.DatenStruktur, f.ort)
	}
	for _, v := range []string{"null", `""`, `"x"`, "5", "true", "false", "[]"} {
		for _, f := range []struct{ body, ort string }{{v, ""}, {`{"d":` + v + `}`, "/d"}} {
			s, err := jsoncodecv2.New().ParseLinkseite(context.Background(), strings.NewReader(f.body), m, "Quellen", nav, eGrenze)
			linkDatenfehler(t, s, err, model.DatenStruktur, f.ort)
		}
	}
	for _, v := range []string{"null", `""`, `"x"`, "5", "true", "false", "{}"} {
		s, err := jsoncodecv2.New().ParseLinkseite(context.Background(), strings.NewReader(`{"d":{"results":`+v+`}}`), m, "Quellen", nav, eGrenze)
		linkDatenfehler(t, s, err, model.DatenStruktur, "/d/results")
	}
	for _, f := range []struct{ body, ort string }{
		{`{"x":0,"d":null}`, "/x"}, {`{"x":0,"d":{}}`, "/x"}, {`{"d":null,"x":0}`, "/x"},
		{`{"d":{"x":0,"results":null}}`, "/d/x"}, {`{"d":{"results":null,"x":0}}`, "/d/results"},
		{`{"d":{"__count":false,"__next":"","results":null}}`, "/d/results"},
		{`{"d":{"results":[null],"x":0,"__count":false,"__next":""}}`, "/d/x"},
		{`{"d":{"__count":false,"__next":""}}`, "/d/results"},
	} {
		got, err := jsoncodecv2.New().ParseLinkseite(context.Background(), strings.NewReader(f.body), m, "Quellen", nav, eGrenze)
		linkDatenfehler(t, got, err, model.DatenStruktur, f.ort)
	}
	linkPruefe(t, m, nav, linkLeer, model.Linkseite{Quellen: []model.Linkquelle{}, Fortsetzung: model.Linkfortsetzung{Art: model.LinkEnde}})
	body := `{"d":{"results":[{"Ein":{"Id":8},"Id":3,"Viele":{"results":[{"Id":7},{"Id":5},{"Id":7}]}},{"Id":1,"Ein":null,"Viele":{"results":[]}}]}}`
	viele := model.Linkteilbefund{Name: "Viele", Status: model.LinkComplete, Ziele: []model.Linkziel{{Schluessel: "7"}, {Schluessel: "5"}, {Schluessel: "7"}}}
	ein := model.Linkteilbefund{Name: "Ein", Status: model.LinkComplete, Ziele: []model.Linkziel{{Schluessel: "8"}}}
	for _, umgekehrt := range []bool{false, true} {
		navs := slices.Clone(nav)
		teile := []model.Linkteilbefund{viele, ein}
		leer := []model.Linkteilbefund{{Name: "Viele", Status: model.LinkComplete, Ziele: []model.Linkziel{}}, {Name: "Ein", Status: model.LinkComplete, Ziele: []model.Linkziel{}}}
		if umgekehrt {
			slices.Reverse(navs)
			slices.Reverse(teile)
			slices.Reverse(leer)
		}
		linkPruefe(t, m, navs, body, model.Linkseite{Quellen: []model.Linkquelle{{Schluessel: "3", Teilbefunde: teile}, {Schluessel: "1", Teilbefunde: leer}}, Fortsetzung: model.Linkfortsetzung{Art: model.LinkEnde}})
	}
}

func linkObjekt(literal string, verbund bool, weitere string) string {
	felder := []string{`"Id":` + literal}
	if verbund {
		felder = append(felder, `"Teil":"a'b"`)
	}
	if weitere != "" {
		felder = append(felder, weitere)
	}
	return "{" + strings.Join(felder, ",") + "}"
}

func linkBody(quellen ...string) string {
	return `{"d":{"results":[` + strings.Join(quellen, ",") + `]}}`
}

func linkKanonischerSchluessel(lit string, verbund bool) string {
	if verbund {
		return "Teil='a''b',Id=" + lit
	}
	return lit
}

func linkQuellziel(qKey, zKey string, verbund bool) model.Linkseite {
	return model.Linkseite{Quellen: []model.Linkquelle{{Schluessel: linkKanonischerSchluessel(qKey, verbund), Teilbefunde: []model.Linkteilbefund{
		{Name: "Ein", Status: model.LinkComplete, Ziele: []model.Linkziel{{Schluessel: linkKanonischerSchluessel(zKey, verbund)}}},
	}}}, Fortsetzung: model.Linkfortsetzung{Art: model.LinkEnde}}
}

func TestLinkseiteKanonischeSchluessel(t *testing.T) {
	faelle := []struct {
		p      model.Property
		formen []string
		kanon  string
	}{
		{model.Property{EdmType: "Edm.String"}, []string{`"x'y"`, `"x` + esc("0027") + `y"`}, "'x''y'"},
		{model.Property{EdmType: "Edm.String"}, []string{`""`}, "''"},
		{model.Property{EdmType: "Edm.Boolean"}, []string{`true`}, "true"},
		{model.Property{EdmType: "Edm.Boolean"}, []string{`false`}, "false"},
		{model.Property{EdmType: "Edm.Int32"}, []string{`12`, `1.2e1`}, "12"},
		{model.Property{EdmType: "Edm.Int64"}, []string{`9223372036854775807`, `"9223372036854775807"`}, "9223372036854775807"},
		{model.Property{EdmType: "Edm.Decimal"}, []string{`12.300`, `"1.23e1"`}, "12.3"},
		{model.Property{EdmType: "Edm.Guid"}, []string{`"CBCFA7A4-B703-49A3-8AEE-D9891BF790DD"`, `"cbcfa7a4-b703-49a3-8aee-d9891bf790dd"`}, "cbcfa7a4-b703-49a3-8aee-d9891bf790dd"},
		{model.Property{EdmType: "Edm.DateTimeOffset", VersatzErhalten: true}, []string{`"/Date(0+0530)/"`, `"/Date(0-2345)/"`, `"1970-01-01T01:00+01:00"`, `"1969-12-31T23:00-01:00"`, `"1970-01-01T00:00Z"`}, "1970-01-01T00:00:00Z"},
		{model.Property{EdmType: "Edm.DateTimeOffset", VersatzErhalten: true}, []string{`"/Date(1)/"`, `"1970-01-01T01:00:00.001+01:00"`}, "1970-01-01T00:00:00.001Z"},
		{model.Property{EdmType: "Edm.DateTimeOffset", VersatzErhalten: false}, []string{`"/Date(0)/"`}, "1970-01-01T00:00:00Z"},
		{model.Property{EdmType: "Edm.DateTimeOffset", VersatzErhalten: false}, []string{`"/Date(1)/"`}, "1970-01-01T00:00:00.001Z"},
	}
	navs := linkNavigationen()[1:]
	intTyp := model.Property{EdmType: "Edm.Int32"}
	for _, verbund := range []bool{false, true} {
		for _, f := range faelle {
			for _, form := range f.formen {
				for _, anQuelle := range []bool{false, true} {
					qp, zp, ql, zl, qk, zk := intTyp, f.p, "23", form, "23", f.kanon
					if anQuelle {
						qp, zp, ql, zl, qk, zk = f.p, intTyp, form, "23", f.kanon, "23"
					}
					m := linkModell(qp, zp, verbund)
					for _, n := range linkNavigationen() {
						ziel := linkObjekt(zl, verbund, `"__metadata":{"uri":"nicht-der-Schluessel"}`)
						if n.Sammlung {
							ziel = `{"results":[` + ziel + `]}`
						}
						quelle := linkObjekt(ql, verbund, strconv.Quote(n.Name)+`:`+ziel+`,"__metadata":{"uri":"auch-nicht"}`)
						erwartet := linkQuellziel(qk, zk, verbund)
						erwartet.Quellen[0].Teilbefunde[0].Name = n.Name
						linkPruefe(t, m, []model.Linknavigation{n}, linkBody(quelle), erwartet)
					}
				}
			}
		}
		// Beide Endpunkte gemeinsam mit verschiedenen versetzten Formen des gleichen bzw. eines anderen UTC-Zeitpunkts.
		for _, q := range faelle[8:12] {
			for _, z := range faelle[8:12] {
				for _, ql := range q.formen {
					for _, zl := range z.formen {
						quelle := linkObjekt(ql, verbund, `"Ein":`+linkObjekt(zl, verbund, ""))
						linkPruefe(t, linkModell(q.p, z.p, verbund), navs, linkBody(quelle), linkQuellziel(q.kanon, z.kanon, verbund))
					}
				}
			}
		}
	}
}

func TestLinkseiteTypenUndUebrigeProperties(t *testing.T) {
	m := linkStandardmodell()
	for _, extra := range []string{`"Sonst":null`, `"Sonst":"[REDACTED]"`, `"Sonst":{}`, `"Unbekannt":[false]`, `"__metadata":{"uri":{"falsche":"Adresse"},"etag":false}`} {
		for _, anQuelle := range []bool{false, true} {
			qe, ze := "", extra
			if anQuelle {
				qe, ze = extra, ""
			}
			if qe != "" {
				qe += ","
			}
			for _, n := range linkNavigationen() {
				ziel := linkObjekt("2", false, ze)
				if n.Sammlung {
					ziel = `{"results":[` + ziel + `]}`
				}
				body := linkBody(linkObjekt("1", false, qe+strconv.Quote(n.Name)+`:`+ziel))
				erwartet := linkQuellziel("1", "2", false)
				erwartet.Quellen[0].Teilbefunde[0].Name = n.Name
				linkPruefe(t, m, []model.Linknavigation{n}, body, erwartet)
			}
		}
	}
	for _, f := range []struct{ extra, typ string }{
		{"", ""}, {`"__metadata":{}`, ""}, {`"__metadata":{"uri":"N(0)"}`, ""},
		{`"__metadata":{"type":"Ns.Kind"}`, "Ns.Kind"}, {`"__metadata":{"type":"Ns.Enkel"}`, "Ns.Enkel"},
	} {
		for _, qtyp := range []string{"Ns.Q", "Ns.QKind"} {
			for _, n := range linkNavigationen() {
				ziel := linkObjekt("2", false, f.extra)
				if n.Sammlung {
					ziel = `{"results":[` + ziel + `]}`
				}
				body := linkBody(linkObjekt("1", false, `"__metadata":{"type":`+strconv.Quote(qtyp)+`},`+strconv.Quote(n.Name)+`:`+ziel))
				erwartet := linkQuellziel("1", "2", false)
				erwartet.Quellen[0].Teilbefunde[0].Name = n.Name
				erwartet.Quellen[0].Teilbefunde[0].Ziele[0].Typ = f.typ
				linkPruefe(t, m, []model.Linknavigation{n}, body, erwartet)
			}
		}
	}
	for _, anQuelle := range []bool{false, true} {
		for _, metadata := range []string{"null", "false", "true", `""`, `"x"`, "5", "[]"} {
			linkTypfehler(t, m, anQuelle, `"__metadata":`+metadata)
		}
		for _, typ := range []string{`""`, `"#Ns.Kind"`, `"A.Kind"`, `"Kind"`, `"Ns.Unbekannt"`, `"Ns.Fremd"`, `"Ns.Z"`, `"Ns.Abstrakt"`, `"Ns.kind"`, `" Ns.Kind"`, `"Ns.Kind "`, `"[REDACTED]"`, "null", "false", "true", "5", "[]", "{}"} {
			linkTypfehler(t, m, anQuelle, `"__metadata":{"type":`+typ+`}`)
		}
	}
}

func linkTypfehler(t *testing.T, m model.ServiceModel, anQuelle bool, extra string) {
	t.Helper()
	qExtra, zExtra := "", extra
	if anQuelle {
		qExtra, zExtra = extra+",", ""
	}
	for _, n := range linkNavigationen() {
		ziel := linkObjekt("2", false, zExtra)
		if n.Sammlung {
			ziel = `{"results":[` + ziel + `]}`
		}
		body := linkBody(linkObjekt("1", false, qExtra+strconv.Quote(n.Name)+`:`+ziel))
		erwartet := linkQuellziel("1", "2", false)
		q := &erwartet.Quellen[0]
		q.Teilbefunde[0].Name = n.Name
		q.Teilbefunde[0].Status = model.LinkPartial
		if anQuelle {
			q.Schluessel = ""
		} else {
			q.Teilbefunde[0].Ziele = []model.Linkziel{}
		}
		linkPruefe(t, m, []model.Linknavigation{n}, body, erwartet)
	}
}

func TestLinkseiteUnlesbareSchluessel(t *testing.T) {
	for _, f := range []struct {
		p      model.Property
		gut    string
		fehler []string
	}{
		{model.Property{EdmType: "Edm.Int32"}, "1", []string{"null", `"[REDACTED]"`, `"1"`, "{}", "[]", "true", "2147483648", "1.1", ""}},
		{model.Property{EdmType: "Edm.String"}, `"gut"`, []string{"null", `"[REDACTED]"`, `"` + esc("0000") + `"`, "{}", "[]", "true", "5", ""}},
		{model.Property{EdmType: "Edm.DateTimeOffset", VersatzErhalten: true}, `"/Date(0)/"`, []string{`"/Date(0+2400)/"`, `"1970-01-01T00:00+00:60"`, `"1970-01-01T00:00:00.1234567890123Z"`, `"1970-01-01T00:00:60Z"`, `"[REDACTED]"`, "null", "5", ""}},
		{model.Property{EdmType: "Edm.DateTimeOffset"}, `"/Date(0)/"`, []string{`"/Date(0+0000)/"`, `"1970-01-01T00:00Z"`, `"[REDACTED]"`, "null", "5", ""}},
	} {
		for _, verbund := range []bool{false, true} {
			f.p.Nullable = true
			m := linkModell(f.p, f.p, verbund)
			for _, n := range linkNavigationen() {
				nav := []model.Linknavigation{n}
				name := strconv.Quote(n.Name) + ":"
				gutZiel := linkObjekt(f.gut, verbund, "")
				if n.Sammlung {
					gutZiel = `{"results":[` + gutZiel + `]}`
				}
				gutQuelle := linkObjekt(f.gut, verbund, name+gutZiel)
				gut := linkSeite(t, m, nav, linkBody(gutQuelle)).Quellen[0]
				for _, wert := range f.fehler {
					falsch := linkObjekt(wert, verbund, `"__metadata":{"uri":"S(1)"}`)
					if wert == "" {
						falsch = strings.Replace(falsch, `"Id":,`, "", 1)
					}
					for _, anQuelle := range []bool{false, true} {
						z := falsch
						if n.Sammlung {
							z = `{"results":[` + z + `]}`
						}
						q := linkObjekt(f.gut, verbund, name+z)
						schlecht := model.Linkquelle{Schluessel: gut.Schluessel, Teilbefunde: []model.Linkteilbefund{{Name: n.Name, Status: model.LinkPartial, Ziele: []model.Linkziel{}}}}
						if anQuelle {
							q = strings.TrimSuffix(falsch, "}") + "," + name + gutZiel + "}"
							schlecht.Schluessel, schlecht.Teilbefunde[0].Ziele = "", gut.Teilbefunde[0].Ziele
						}
						for i := range 3 {
							objekte, quellen := []string{gutQuelle, gutQuelle, gutQuelle}, []model.Linkquelle{gut, gut, gut}
							objekte[i], quellen[i] = q, schlecht
							body := `{"d":{"results":[` + strings.Join(objekte, ",") + `],"__next":"weiter"}}`
							linkPruefe(t, m, nav, body, model.Linkseite{Quellen: quellen, Fortsetzung: model.Linkfortsetzung{Art: model.LinkURL, URL: "weiter"}})
						}
					}
					if n.Sammlung {
						for i := range 3 {
							z := linkObjekt(f.gut, verbund, "")
							objekte := []string{z, z, z}
							objekte[i] = falsch
							q := linkObjekt(f.gut, verbund, name+`{"results":[`+strings.Join(objekte, ",")+`]}`)
							befund := model.Linkquelle{Schluessel: gut.Schluessel, Teilbefunde: []model.Linkteilbefund{{Name: n.Name, Status: model.LinkPartial, Ziele: []model.Linkziel{gut.Teilbefunde[0].Ziele[0], gut.Teilbefunde[0].Ziele[0]}}}}
							linkPruefe(t, m, nav, linkBody(q), model.Linkseite{Quellen: []model.Linkquelle{befund}, Fortsetzung: model.Linkfortsetzung{Art: model.LinkEnde}})
						}
					}
				}
			}
		}
	}
}

func linkMitglied(t *testing.T, navigation model.Linknavigation, literal string, status model.Linkstatus, ziele ...model.Linkziel) {
	t.Helper()
	q := model.Linkquelle{Schluessel: "1", Teilbefunde: []model.Linkteilbefund{}}
	objekt := `{"Id":1}`
	if literal != "" {
		objekt = linkObjekt("1", false, strconv.Quote(navigation.Name)+":"+literal)
	}
	if status != "" {
		q.Teilbefunde = append(q.Teilbefunde, model.Linkteilbefund{Name: navigation.Name, Status: status, Ziele: append([]model.Linkziel{}, ziele...)})
	}
	linkPruefe(t, linkStandardmodell(), []model.Linknavigation{navigation}, linkBody(objekt), model.Linkseite{Quellen: []model.Linkquelle{q}, Fortsetzung: model.Linkfortsetzung{Art: model.LinkEnde}})
}

func TestLinkseiteKenntnisstand(t *testing.T) {
	ziel := model.Linkziel{Schluessel: "2"}
	for _, n := range linkNavigationen() {
		for _, wert := range []string{"", `"[REDACTED]"`, `{"__deferred":null}`, `{"__deferred":true}`, `{"__deferred":false}`, `{"__deferred":2}`, `{"__deferred":"x"}`, `{"__deferred":[]}`, `{"__deferred":{}}`} {
			linkMitglied(t, n, wert, "")
		}
		for _, form := range []string{`"` + esc("005b") + `REDACTED]"`, `""`, `"x"`, "5", "true", "false", "[]", `[{"Id":2}]`, `{}`, `{"__deferred":{},"Id":2}`} {
			linkMitglied(t, n, form, model.LinkPartial)
		}
		for _, form := range []string{"null", `{"Id":2}`, `{"results":[]}`, `{"results":[{"Id":2}]}`} {
			status, ziele := model.LinkPartial, []model.Linkziel{}
			if n.Sammlung && strings.HasPrefix(form, `{"results":`) || !n.Sammlung && (form == "null" || form == `{"Id":2}`) {
				status = model.LinkComplete
				if strings.Contains(form, `"Id":2`) {
					ziele = append(ziele, ziel)
				}
			}
			linkMitglied(t, n, form, status, ziele...)
		}
		for _, reserviert := range []string{"results", "__deferred", "__count", "__next"} {
			for _, wert := range []string{"null", "false", "true", `""`, `"x"`, "5", "[]", `{}`} {
				linkMitglied(t, n, `{"Id":2,`+strconv.Quote(reserviert)+`:`+wert+`}`, model.LinkPartial)
			}
		}
	}
	// Innerhalb eines als Ziel erkannten Sammlungs-Elements haben die vier Namen keine Hüllenwirkung.
	for _, reserviert := range []string{"results", "__deferred", "__count", "__next"} {
		linkMitglied(t, linkNavigationen()[0], `{"results":[{"Id":2,`+strconv.Quote(reserviert)+`:false}]}`, model.LinkComplete, ziel)
	}
	// Nur angeforderte Namen und nur konkrete Befunde erscheinen in der Ergebnisfolge.
	m := linkStandardmodell()
	body := linkBody(`{"Id":1,"Viele":{"results":[{"Id":2}]},"Ein":null}`)
	for _, nav := range linkNavigationen() {
		erwartet := linkMitgliedErgebnis(nav)
		linkPruefe(t, m, []model.Linknavigation{nav}, body, erwartet)
	}
}

func linkMitgliedErgebnis(nav model.Linknavigation) model.Linkseite {
	ziele := []model.Linkziel{}
	if nav.Sammlung {
		ziele = append(ziele, model.Linkziel{Schluessel: "2"})
	}
	return model.Linkseite{Quellen: []model.Linkquelle{{Schluessel: "1", Teilbefunde: []model.Linkteilbefund{{Name: nav.Name, Status: model.LinkComplete, Ziele: ziele}}}}, Fortsetzung: model.Linkfortsetzung{Art: model.LinkEnde}}
}

func TestLinkseiteSammlungsbefunde(t *testing.T) {
	nav := linkNavigationen()[0]
	ziele := []model.Linkziel{{Schluessel: "2"}, {Schluessel: "3"}, {Schluessel: "2"}}
	const anfang = `{"results":[{"Id":2},{"Id":3},{"Id":2}]`
	for _, name := range []string{"__next", "__deferred", "Id", "Unbekannt"} {
		for _, wert := range []string{"null", "true", "false", "1", `""`, `"link"`, `"[REDACTED]"`, "[]", "{}"} {
			linkMitglied(t, nav, anfang+`,`+strconv.Quote(name)+`:`+wert+`}`, model.LinkPartial, ziele...)
		}
	}
	for _, wert := range []string{"", "0", "1", "2", "3", "4", `"2"`, `"2e0"`, "2.0", "2.1", "-1", `""`, `"x"`, `"[REDACTED]"`, "9223372036854775808", "null", "true", "false", "[]", "{}"} {
		status := model.LinkPartial
		if slices.Contains([]string{"", "2", `"2"`, `"2e0"`, "2.0"}, wert) {
			status = model.LinkComplete
		}
		glied := anfang + `}`
		if wert != "" {
			glied = anfang + `,"__count":` + wert + `}`
		}
		linkMitglied(t, nav, glied, status, ziele...)
	}
	for _, wert := range []string{"0", `"0"`, "1", "-1", "null"} {
		status := model.LinkPartial
		if wert == "0" || wert == `"0"` {
			status = model.LinkComplete
		}
		linkMitglied(t, nav, `{"results":[],"__count":`+wert+`}`, status)
	}
	for _, fehler := range []string{"null", "true", "false", `"x"`, "5", "[]", `{}`, `{"Id":null}`, `{"Id":"[REDACTED]"}`, `{"Id":4,"__metadata":{"type":"Ns.Fremd"}}`} {
		for i := range 3 {
			elemente := []string{`{"Id":2}`, `{"Id":3}`, `{"Id":4}`}
			ziel := []model.Linkziel{{Schluessel: "2"}, {Schluessel: "3"}, {Schluessel: "4"}}
			elemente[i], ziel = fehler, slices.Delete(ziel, i, i+1)
			linkMitglied(t, nav, `{"results":[`+strings.Join(elemente, ",")+`],"__count":2}`, model.LinkPartial, ziel...)
		}
	}
}

func TestLinkseiteFortsetzungUndAnzahl(t *testing.T) {
	m, nav := linkStandardmodell(), linkNavigationen()[1:]
	for _, count := range []struct {
		literal     string
		anzahl      model.Anzahl
		unbrauchbar bool
	}{
		{"", model.Anzahl{}, false}, {"0", model.Anzahl{Vorhanden: true}, false}, {`"2"`, model.Anzahl{Vorhanden: true, Wert: 2}, false}, {`"1e2"`, model.Anzahl{Vorhanden: true, Wert: 100}, false},
		{"9223372036854775807", model.Anzahl{Vorhanden: true, Wert: math.MaxInt64}, false}, {"-1", model.Anzahl{}, true}, {"9223372036854775808", model.Anzahl{}, true}, {"0.1", model.Anzahl{}, true},
		{`""`, model.Anzahl{}, true}, {`"[REDACTED]"`, model.Anzahl{}, true}, {`"x"`, model.Anzahl{}, true}, {"null", model.Anzahl{}, true}, {"true", model.Anzahl{}, true}, {"false", model.Anzahl{}, true}, {"[]", model.Anzahl{}, true}, {"{}", model.Anzahl{}, true},
	} {
		for _, next := range []struct {
			literal string
			folge   model.Linkfortsetzung
		}{
			{"", model.Linkfortsetzung{Art: model.LinkEnde}}, {`"/p?x=3"`, model.Linkfortsetzung{Art: model.LinkURL, URL: "/p?x=3"}}, {`" "`, model.Linkfortsetzung{Art: model.LinkURL, URL: " "}}, {`"` + esc("005b") + `REDACTED]"`, model.Linkfortsetzung{Art: model.LinkURL, URL: "[REDACTED]"}},
			{`""`, model.Linkfortsetzung{Art: model.LinkUnbrauchbar}}, {`"[REDACTED]"`, model.Linkfortsetzung{Art: model.LinkUnbrauchbar}}, {"0", model.Linkfortsetzung{Art: model.LinkUnbrauchbar}}, {"null", model.Linkfortsetzung{Art: model.LinkUnbrauchbar}}, {"true", model.Linkfortsetzung{Art: model.LinkUnbrauchbar}}, {"false", model.Linkfortsetzung{Art: model.LinkUnbrauchbar}}, {"[]", model.Linkfortsetzung{Art: model.LinkUnbrauchbar}}, {"{}", model.Linkfortsetzung{Art: model.LinkUnbrauchbar}},
		} {
			glieder := []string{`"results":[{"Id":1,"Ein":{"Id":2}}]`}
			if count.literal != "" {
				glieder = append(glieder, `"__count":`+count.literal)
			}
			if next.literal != "" {
				glieder = append(glieder, `"__next":`+next.literal)
			}
			erwartet := linkQuellziel("1", "2", false)
			erwartet.Anzahl, erwartet.AnzahlUnbrauchbar, erwartet.Fortsetzung = count.anzahl, count.unbrauchbar, next.folge
			for _, fehlerquelle := range []bool{false, true} {
				if fehlerquelle {
					glieder[0] = `"results":[{"Id":1,"Ein":{"Id":2}},{"Ein":{"Id":4}}]`
					erwartet.Quellen = append(erwartet.Quellen, model.Linkquelle{Teilbefunde: []model.Linkteilbefund{{Name: "Ein", Status: model.LinkPartial, Ziele: []model.Linkziel{{Schluessel: "4"}}}}})
				}
				for i := range len(glieder) {
					folge := append(append([]string{}, glieder[i:]...), glieder[:i]...)
					linkPruefe(t, m, nav, `{"d":{`+strings.Join(folge, ",")+`}}`, erwartet)
					slices.Reverse(folge)
					linkPruefe(t, m, nav, `{"d":{`+strings.Join(folge, ",")+`}}`, erwartet)
				}
			}
		}
	}
}

func TestLinkseiteQuellpositionUndWiederholung(t *testing.T) {
	m, nav := linkStandardmodell(), linkNavigationen()
	gut := `{"Id":1,"Viele":{"results":[{"Id":2}]},"Ein":null}`
	gutBefund := linkSeite(t, m, nav, linkBody(gut)).Quellen[0]
	for _, f := range []string{"null", "false", "true", "[]", "1", `"x"`, `{}`, `{"Ein":{"__deferred":{}}}`, `{"Viele":"[REDACTED]"}`} {
		for i := range 3 {
			objekte, quellen := []string{gut, gut, gut}, []model.Linkquelle{gutBefund, gutBefund, gutBefund}
			objekte[i], quellen[i] = f, model.Linkquelle{Teilbefunde: []model.Linkteilbefund{}}
			linkPruefe(t, m, nav, linkBody(objekte...), model.Linkseite{Quellen: quellen, Fortsetzung: model.Linkfortsetzung{Art: model.LinkEnde}})
		}
	}
	leser := jsoncodecv2.New()
	s, err := leser.ParseLinkseite(context.Background(), strings.NewReader(linkBody(gut)), m, "Quellen", nav, eGrenze)
	if err != nil {
		t.Fatal(err)
	}
	s.Quellen[0].Teilbefunde[0].Ziele[0].Schluessel = "kaputt"
	s.Quellen[0].Teilbefunde[0].Name = "Fremd"
	s.Quellen[0].Schluessel = "0"
	got, err := leser.ParseLinkseite(context.Background(), strings.NewReader(linkBody(gut)), m, "Quellen", nav, eGrenze)
	if err != nil || !reflect.DeepEqual(got.Quellen, []model.Linkquelle{gutBefund}) {
		t.Errorf("Wiederholung: %+v %v", got, err)
	}
}

// Jeder Paartyp aus den konkreten Sammlungsverstößen erhält die lesbaren Ziele.
func TestLinkseiteSammlungsverstoesse(t *testing.T) {
	nav := linkNavigationen()[0]
	faelle := []struct{ name, wert string }{
		{"__next", `"link"`}, {"__deferred", `null`}, {"Fremd", "[]"}, {"__count", "false"}, {"__count", "0"}, {"__count", "3"},
	}
	for i, a := range faelle {
		for _, b := range faelle[i+1:] {
			if a.name == b.name {
				continue
			}
			for _, ergebnis := range []string{`[{"Id":2},{"Id":3}]`, `[{"Id":2},null,{"Id":3}]`} {
				teile := []string{strconv.Quote(a.name) + ":" + a.wert, strconv.Quote(b.name) + ":" + b.wert, `"results":` + ergebnis}
				for i := range len(teile) {
					folge := append(append([]string{}, teile[i:]...), teile[:i]...)
					linkMitglied(t, nav, "{"+strings.Join(folge, ",")+"}", model.LinkPartial, model.Linkziel{Schluessel: "2"}, model.Linkziel{Schluessel: "3"})
					slices.Reverse(folge)
					linkMitglied(t, nav, "{"+strings.Join(folge, ",")+"}", model.LinkPartial, model.Linkziel{Schluessel: "2"}, model.Linkziel{Schluessel: "3"})
				}
			}
		}
	}
	for _, f := range faelle {
		for i := range 3 {
			ziele := []string{`{"Id":2}`, `{"Id":2}`, `{"Id":2}`}
			ziele[i] = "null"
			body := `{"results":[` + strings.Join(ziele, ",") + `],` + strconv.Quote(f.name) + `:` + f.wert + `}`
			linkMitglied(t, nav, body, model.LinkPartial, model.Linkziel{Schluessel: "2"}, model.Linkziel{Schluessel: "2"})
		}
	}
}

func TestLinkseiteVerbundrandformen(t *testing.T) {
	p := model.Property{EdmType: "Edm.Int32"}
	m := linkModell(p, p, true)
	for _, n := range linkNavigationen() {
		for _, wert := range []string{"", `null`, `"[REDACTED]"`, `"` + esc("0000") + `"`, `true`, `2`, `{}`, `[]`} {
			gut := `{"Id":1,"Teil":"a'b"}`
			falsch := `{"Id":1}`
			if wert != "" {
				falsch = `{"Id":1,"Teil":` + wert + `}`
			}
			for _, anQuelle := range []bool{false, true} {
				q, z := gut, falsch
				befund := model.Linkteilbefund{Name: n.Name, Status: model.LinkPartial, Ziele: []model.Linkziel{}}
				qkey := "Teil='a''b',Id=1"
				if anQuelle {
					q, z = falsch, gut
					befund.Ziele = append(befund.Ziele, model.Linkziel{Schluessel: qkey})
					qkey = ""
				}
				if n.Sammlung {
					z = `{"results":[` + z + `]}`
				}
				body := linkBody(strings.TrimSuffix(q, "}") + "," + strconv.Quote(n.Name) + ":" + z + "}")
				linkPruefe(t, m, []model.Linknavigation{n}, body, model.Linkseite{Quellen: []model.Linkquelle{{Schluessel: qkey, Teilbefunde: []model.Linkteilbefund{befund}}}, Fortsetzung: model.Linkfortsetzung{Art: model.LinkEnde}})
			}
		}
	}
}

func TestLinkseiteUnlesbareQuelleMitNavigationen(t *testing.T) {
	for _, q := range []string{`{"Ein":null,"Viele":{"results":[{"Id":2}]}}`, `{"Id":"[REDACTED]","Ein":null,"Viele":{"results":[{"Id":2}]}}`} {
		for _, umgekehrt := range []bool{false, true} {
			navs := linkNavigationen()
			teile := []model.Linkteilbefund{{Name: "Viele", Status: model.LinkPartial, Ziele: []model.Linkziel{{Schluessel: "2"}}}, {Name: "Ein", Status: model.LinkPartial, Ziele: []model.Linkziel{}}}
			if umgekehrt {
				slices.Reverse(navs)
				slices.Reverse(teile)
			}
			linkPruefe(t, linkStandardmodell(), navs, linkBody(q), model.Linkseite{Quellen: []model.Linkquelle{{Teilbefunde: teile}}, Fortsetzung: model.Linkfortsetzung{Art: model.LinkEnde}})
		}
	}
}

// Die Handmodelle führen Ableitungsketten und Ringe derselben Längen, auch jenseits der Metadatengrenze 64.
func TestLinkseiteTypableitung(t *testing.T) {
	m := linkStandardmodell()
	for laenge := 1; laenge <= 128; laenge++ {
		for _, ring := range []bool{false, true} {
			for _, anQuelle := range []bool{false, true} {
				typen, sets := m.EntityTypes(), m.EntitySets()
				basis := typen[2]
				if anQuelle {
					basis = typen[0]
				}
				for i := range laenge {
					typ := basis
					typ.Name = fmt.Sprintf("Ring.T%d", i)
					typ.BaseType = fmt.Sprintf("Ring.T%d", i+1)
					if i == laenge-1 {
						typ.BaseType = basis.Name
						if ring {
							typ.BaseType = "Ring.T0"
						}
					}
					typen = append(typen, typ)
				}
				mod := model.NeuesServiceModel("2.0", m.Namespaces(), typen, sets, m.NavigationBindings())
				extra := `"__metadata":{"type":"Ring.T0"}`
				if ring {
					linkTypfehler(t, mod, anQuelle, extra)
				} else {
					qe, ze := "", extra
					if anQuelle {
						qe, ze = extra+",", ""
					}
					body := linkBody(linkObjekt("1", false, qe+`"Ein":`+linkObjekt("2", false, ze)))
					erwartet := linkQuellziel("1", "2", false)
					if !anQuelle {
						erwartet.Quellen[0].Teilbefunde[0].Ziele[0].Typ = "Ring.T0"
					}
					linkPruefe(t, mod, linkNavigationen()[1:], body, erwartet)
				}
				if anQuelle {
					continue
				}
				sets[1].EntityType = "Ring.T0"
				mod = model.NeuesServiceModel("2.0", m.Namespaces(), typen, sets, m.NavigationBindings())
				strom := eStromText(linkLeer)
				got, err := jsoncodecv2.New().ParseLinkseite(context.Background(), strom, mod, "Quellen", linkNavigationen(), eGrenze)
				if ring {
					linkUngueltig(t, got, err)
					if strom.readN != 0 {
						t.Errorf("Ring %d: %d Reads", laenge, strom.readN)
					}
				} else if err != nil || got.Quellen == nil || len(got.Quellen) != 0 {
					t.Errorf("Kette %d: %+v %v", laenge, got, err)
				}
			}
		}
	}
}

// F-1: jedes Positionspaar bis Länge 16, mit gültigem Modell und bei konkurrierendem Kontext-/Set-Fehler.
func TestLinkseiteDescriptorPaare(t *testing.T) {
	m := linkStandardmodell()
	kontexte := []context.Context{context.Background()}
	beendet, cancel := context.WithCancel(context.Background())
	cancel()
	kontexte = append(kontexte, beendet)
	for laenge := 2; laenge <= 16; laenge++ {
		typen, bindings := m.EntityTypes(), []model.NavigationBinding{}
		navs := make([]model.Linknavigation, 0, laenge)
		typen[0].NavigationProperties = nil
		for i := range laenge {
			name := fmt.Sprintf("%c%d", "Nn"[i%2], i/2)
			navs = append(navs, model.Linknavigation{Name: name, ZielSet: "Ziele"})
			typen[0].NavigationProperties = append(typen[0].NavigationProperties, model.NavigationProperty{Name: name, Target: "Ns.Z"})
			bindings = append(bindings, model.NavigationBinding{Set: "Quellen", Path: name, Target: "C/Ziele"})
		}
		mod := model.NeuesServiceModel("2.0", m.Namespaces(), typen, m.EntitySets(), bindings)
		linkPruefe(t, mod, navs, linkLeer, model.Linkseite{Quellen: []model.Linkquelle{}, Fortsetzung: model.Linkfortsetzung{Art: model.LinkEnde}})
		for i := range navs {
			for j := i + 1; j < len(navs); j++ {
				for _, ziel := range []string{"Ziele", "Andere"} {
					for _, sammlung := range []bool{false, true} {
						doppelt := slices.Clone(navs)
						doppelt[j] = model.Linknavigation{Name: navs[i].Name, ZielSet: ziel, Sammlung: sammlung}
						for _, ctx := range kontexte {
							for _, set := range []string{"Quellen", "unbekannt", "OhneTyp"} {
								strom := eStromText(linkLeer)
								got, err := jsoncodecv2.New().ParseLinkseite(ctx, strom, mod, set, doppelt, eGrenze)
								linkUngueltig(t, got, err)
								if strom.readN != 0 {
									t.Errorf("Länge %d, Positionen %d/%d, Set %s: %d Reads", laenge, i, j, set, strom.readN)
								}
							}
						}
					}
				}
			}
		}
	}
}

type linkSchluesselform struct {
	p                           model.Property
	formen                      [2]string
	kanon, anders, andererKanon string
}

// Gleichwertige Schreibweisen und jeweils eine andere Identität für die V2-Schlüsselarten.
func linkSchluesselformen() []linkSchluesselform {
	schr := string([]byte{92, 47})
	return []linkSchluesselform{
		{model.Property{EdmType: "Edm.String"}, [2]string{`"a'b"`, `"a` + esc("0027") + `b"`}, "'a''b'", `"z"`, "'z'"},
		{model.Property{EdmType: "Edm.Boolean"}, [2]string{"true", "true"}, "true", "false", "false"},
		{model.Property{EdmType: "Edm.Int32"}, [2]string{"12", "1.2e1"}, "12", "13", "13"},
		{model.Property{EdmType: "Edm.Int64"}, [2]string{"123", `"123"`}, "123", `"124"`, "124"},
		{model.Property{EdmType: "Edm.Decimal"}, [2]string{"12.5", `"125e-1"`}, "12.5", "12.6", "12.6"},
		{model.Property{EdmType: "Edm.Guid"}, [2]string{`"CBCFA7A4-B703-49A3-8AEE-D9891BF790DD"`, `"cbcfa7a4-b703-49a3-8aee-d9891bf790dd"`}, "cbcfa7a4-b703-49a3-8aee-d9891bf790dd", `"cbcfa7a4-b703-49a3-8aee-d9891bf790de"`, "cbcfa7a4-b703-49a3-8aee-d9891bf790de"},
		{model.Property{EdmType: "Edm.DateTimeOffset"}, [2]string{`"/Date(0)/"`, `"` + schr + `Date(0)` + schr + `"`}, "1970-01-01T00:00:00Z", `"/Date(1)/"`, "1970-01-01T00:00:00.001Z"},
		{model.Property{EdmType: "Edm.DateTimeOffset", VersatzErhalten: true}, [2]string{`"/Date(0+0530)/"`, `"1969-12-31T23:00-01:00"`}, "1970-01-01T00:00:00Z", `"/Date(1+0530)/"`, "1970-01-01T00:00:00.001Z"},
	}
}

func linkMetadatenTyp(typ string) string {
	if typ == "" {
		return ""
	}
	return `"__metadata":{"type":` + strconv.Quote(typ) + `}`
}

// F-2: jedes Paar der Schlüsselarten und eine dritte Navigation, mit eigener Bindung und expliziter Typidentität.
func TestLinkseiteZielDecoderJeNavigation(t *testing.T) {
	formen := linkSchluesselformen()
	for _, a := range formen {
		for _, b := range formen {
			for wechsel := range 2 {
				for setwechsel := range 2 {
					for typangabe := range 3 {
						m, navs, member, befunde := linkGetrennteZiele([]linkSchluesselform{a, b, formen[3]}, wechsel, setwechsel, typangabe)
						body := linkBody(linkObjekt("23", false, strings.Join(member, ",")))
						for i := range len(navs) {
							folge := append(slices.Clone(navs[i:]), navs[:i]...)
							teile := append(slices.Clone(befunde[i:]), befunde[:i]...)
							for _, rueckwaerts := range []bool{false, true} {
								if rueckwaerts {
									slices.Reverse(folge)
									slices.Reverse(teile)
								}
								for laenge := 2; laenge <= len(folge); laenge++ {
									linkPruefe(t, m, folge[:laenge], body, model.Linkseite{Quellen: []model.Linkquelle{{Schluessel: "23", Teilbefunde: teile[:laenge]}}, Fortsetzung: model.Linkfortsetzung{Art: model.LinkEnde}})
								}
							}
						}
					}
				}
			}
		}
	}
}

func linkGetrennteZiele(formen []linkSchluesselform, wechsel, setwechsel, typangabe int) (model.ServiceModel, []model.Linknavigation, []string, []model.Linkteilbefund) {
	q := linkTyp("Ns.Q", model.Property{EdmType: "Edm.Int32"}, false)
	typen := []model.EntityType{}
	sets := []model.EntitySet{{Name: "Quellen", EntityType: q.Name}}
	var bindings []model.NavigationBinding
	var navs []model.Linknavigation
	var member []string
	var befunde []model.Linkteilbefund
	for i, f := range formen {
		name, set := fmt.Sprintf("N%d", i), fmt.Sprintf("Ziele%d", i)
		verbund := (i+setwechsel)%2 == 0
		basis := linkTyp("Ns.Basis"+set, f.p, verbund)
		kind, enkel := basis, basis
		kind.Name, kind.BaseType = "Ns.Kind"+set, basis.Name
		enkel.Name, enkel.BaseType = "Ns.Enkel"+set, kind.Name
		settyp := basis.Name
		if verbund {
			settyp = kind.Name
		}
		typ := []string{"", settyp, enkel.Name}[typangabe]
		n := model.Linknavigation{Name: name, ZielSet: set, Sammlung: (i+wechsel)%2 == 0}
		navs = append(navs, n)
		q.NavigationProperties = append(q.NavigationProperties, model.NavigationProperty{Name: name, Target: basis.Name, Collection: n.Sammlung})
		typen = append(typen, basis, kind, enkel)
		sets = append(sets, model.EntitySet{Name: set, EntityType: settyp})
		bindings = append(bindings, model.NavigationBinding{Set: "Quellen", Path: name, Target: "Container/" + set})
		ziel := linkObjekt(f.formen[wechsel], verbund, linkMetadatenTyp(typ))
		if n.Sammlung {
			ziel = `{"results":[` + ziel + `]}`
		}
		member = append(member, strconv.Quote(name)+":"+ziel)
		befunde = append(befunde, model.Linkteilbefund{Name: name, Status: model.LinkComplete, Ziele: []model.Linkziel{{Schluessel: linkKanonischerSchluessel(f.kanon, verbund), Typ: typ}}})
	}
	typen = append(typen, q)
	return model.NeuesServiceModel("2.0", []string{"Ns"}, typen, sets, bindings), navs, member, befunde
}

// F-3: Form von results ohne unabhängigen Hüllen-, Anzahl- oder Schlüsselfehler.
func TestLinkseiteReineResultsForm(t *testing.T) {
	nav := linkNavigationen()[0]
	linkMitglied(t, nav, `{}`, model.LinkPartial)
	for _, form := range []string{"null", "false", "true", "0", "-1", `1.5`, `""`, `"x"`, "{}", `{"x":{"Id":2}}`, `{"x":{"Id":2},"y":{"Id":3}}`, `{"x":[{"Id":2}]}`} {
		linkMitglied(t, nav, `{"results":`+form+`}`, model.LinkPartial)
	}
	linkMitglied(t, nav, `{"results":[]}`, model.LinkComplete)
	linkMitglied(t, nav, `{"results":[{"Id":2}]}`, model.LinkComplete, model.Linkziel{Schluessel: "2"})
}

// F-4: Der Zähler vergleicht allein kanonische Schlüssel, bei erhaltenen Typen und Zielpositionen.
func TestLinkseiteAnzahlKanonischeIdentitaet(t *testing.T) {
	nav := linkNavigationen()[0]
	for _, f := range linkSchluesselformen() {
		for _, verbund := range []bool{false, true} {
			m := linkModell(model.Property{EdmType: "Edm.Int32"}, f.p, verbund)
			for _, typA := range []string{"", "Ns.Kind", "Ns.Enkel"} {
				for _, typB := range []string{"", "Ns.Kind", "Ns.Enkel"} {
					for _, a := range f.formen {
						for _, b := range f.formen {
							linkGleicheZiele(t, m, nav, f, verbund, a, b, typA, typB)
						}
					}
				}
			}
		}
	}
}

func linkGleicheZiele(t *testing.T, m model.ServiceModel, nav model.Linknavigation, f linkSchluesselform, verbund bool, a, b, typA, typB string) {
	t.Helper()
	key := linkKanonischerSchluessel(f.kanon, verbund)
	anders := linkKanonischerSchluessel(f.andererKanon, verbund)
	for laenge := 2; laenge <= 4; laenge++ {
		for i := range laenge {
			for j := i + 1; j < laenge; j++ {
				objekte := slices.Repeat([]string{linkObjekt(f.anders, verbund, "")}, laenge)
				ziele := slices.Repeat([]model.Linkziel{{Schluessel: anders}}, laenge)
				objekte[i], objekte[j] = linkObjekt(a, verbund, linkMetadatenTyp(typA)), linkObjekt(b, verbund, linkMetadatenTyp(typB))
				ziele[i], ziele[j] = model.Linkziel{Schluessel: key, Typ: typA}, model.Linkziel{Schluessel: key, Typ: typB}
				anzahl := min(laenge-1, 2)
				for _, count := range []int{anzahl - 1, anzahl, anzahl + 1} {
					mitglied := `"Viele":{"results":[` + strings.Join(objekte, ",") + `],"__count":` + strconv.Itoa(count) + `}`
					status := model.LinkPartial
					if count == anzahl {
						status = model.LinkComplete
					}
					linkPruefe(t, m, []model.Linknavigation{nav}, linkBody(linkObjekt("23", verbund, mitglied)), model.Linkseite{Quellen: []model.Linkquelle{{Schluessel: linkKanonischerSchluessel("23", verbund), Teilbefunde: []model.Linkteilbefund{{Name: nav.Name, Status: status, Ziele: ziele}}}}, Fortsetzung: model.Linkfortsetzung{Art: model.LinkEnde}})
				}
			}
		}
	}
}

// Der Anzahlabgleich zählt den ganzen Verbundschlüssel. Jedes Bit bezeichnet einen geänderten Schlüsselteil.
func TestLinkseiteVerbundidentitaetAnzahl(t *testing.T) {
	formen := linkSchluesselformen()
	for laenge := 2; laenge <= 4; laenge++ {
		for i := range formen {
			if laenge == 2 {
				for _, andere := range formen {
					linkVerbundTeilmengen(t, []linkSchluesselform{formen[i], andere})
				}
				continue
			}
			gemischt := make([]linkSchluesselform, laenge)
			for j := range gemischt {
				gemischt[j] = formen[(i+j)%len(formen)]
			}
			linkVerbundTeilmengen(t, gemischt)
			linkVerbundTeilmengen(t, slices.Repeat([]linkSchluesselform{formen[i]}, laenge))
		}
	}
}

func linkVerbundTeilmengen(t *testing.T, formen []linkSchluesselform) {
	t.Helper()
	namen := []string{"Teil"}
	for i := 1; i < len(formen)-1; i++ {
		namen = append(namen, fmt.Sprintf("M%d", i))
	}
	namen = append(namen, "Id")
	q := linkTyp("Ns.Q", model.Property{EdmType: "Edm.Int32"}, false)
	q.NavigationProperties = []model.NavigationProperty{{Name: "Viele", Target: "Ns.Z", Collection: true}}
	basis := model.EntityType{Name: "Ns.Z", Keys: namen}
	for i, f := range formen {
		p := f.p
		p.Name = namen[i]
		basis.Properties = append(basis.Properties, p)
	}
	kind, enkel := basis, basis
	kind.Name, kind.BaseType = "Ns.Kind", basis.Name
	enkel.Name, enkel.BaseType = "Ns.Enkel", kind.Name
	m := model.NeuesServiceModel("2.0", []string{"Ns"}, []model.EntityType{q, basis, kind, enkel},
		[]model.EntitySet{{Name: "Quellen", EntityType: q.Name}, {Name: "Ziele", EntityType: kind.Name}},
		[]model.NavigationBinding{{Set: "Quellen", Path: "Viele", Target: "C/Ziele"}})
	for maske := 0; maske < 1<<len(formen); maske++ {
		for _, typA := range []string{"", "Ns.Kind", "Ns.Enkel"} {
			for _, typB := range []string{"", "Ns.Kind", "Ns.Enkel"} {
				a, zielA := linkVerbundObjekt(namen, formen, 0, 0, typA)
				b, zielB := linkVerbundObjekt(namen, formen, maske, 1, typB)
				duplikat, zielD := linkVerbundObjekt(namen, formen, 0, 1, typB)
				for _, permutation := range [][3]int{{0, 1, 2}, {0, 2, 1}, {1, 0, 2}, {1, 2, 0}, {2, 0, 1}, {2, 1, 0}} {
					objekte, ziele := []string{a, b, duplikat}, []model.Linkziel{zielA, zielB, zielD}
					folge := []string{objekte[permutation[0]], objekte[permutation[1]], objekte[permutation[2]]}
					erwartet := []model.Linkziel{ziele[permutation[0]], ziele[permutation[1]], ziele[permutation[2]]}
					linkVerbundAnzahl(t, m, folge, erwartet, maske != 0)
					// Das Paar ohne Dublette gehört ebenso zur Klasse.
					if permutation[2] == 2 {
						linkVerbundAnzahl(t, m, folge[:2], erwartet[:2], maske != 0)
					}
				}
			}
		}
	}
}

func linkVerbundObjekt(namen []string, formen []linkSchluesselform, maske, form int, typ string) (string, model.Linkziel) {
	teile, member := make([]string, len(namen)), make([]string, len(namen))
	for i, f := range formen {
		roh, kanon := f.formen[form], f.kanon
		if maske&(1<<i) != 0 {
			roh, kanon = f.anders, f.andererKanon
		}
		teile[i], member[i] = namen[i]+"="+kanon, strconv.Quote(namen[i])+":"+roh
	}
	// Die Objektfolge läuft entgegen der im Modell festgelegten Reihenfolge der Schlüsselteile.
	slices.Reverse(member)
	if typ != "" {
		member = append(member, linkMetadatenTyp(typ))
	}
	return "{" + strings.Join(member, ",") + "}", model.Linkziel{Schluessel: strings.Join(teile, ","), Typ: typ}
}

func linkVerbundAnzahl(t *testing.T, m model.ServiceModel, objekte []string, ziele []model.Linkziel, verschieden bool) {
	t.Helper()
	anzahl := 1
	if verschieden {
		anzahl = 2
	}
	for _, count := range []int{anzahl - 1, anzahl, anzahl + 1} {
		status := model.LinkPartial
		if count == anzahl {
			status = model.LinkComplete
		}
		body := linkBody(linkObjekt("23", false, `"Viele":{"results":[`+strings.Join(objekte, ",")+`],"__count":`+strconv.Itoa(count)+`}`))
		erwartet := model.Linkseite{Quellen: []model.Linkquelle{{Schluessel: "23", Teilbefunde: []model.Linkteilbefund{{Name: "Viele", Status: status, Ziele: ziele}}}}, Fortsetzung: model.Linkfortsetzung{Art: model.LinkEnde}}
		if got := linkSeite(t, m, linkNavigationen()[:1], body); !reflect.DeepEqual(got, erwartet) {
			t.Fatalf("%s: Ergebnis %+v, erwartet %+v", body, got, erwartet)
		}
	}
}
