package model_test

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

type cursorFamilie struct {
	edm           string
	art           model.WertArt
	werte, falsch []string
}

// Die Wertlisten sind in aufsteigender Ordnung ausgeschrieben und bilden das Vergleichsorakel.
func cursorFamilien() []cursorFamilie {
	return []cursorFamilie{
		{"Edm.String", model.ArtString, []string{"", "A", model.Marker, "a", "ab", "e" + string([]byte{0xcc, 0x81}), "z", string([]byte{0xc3, 0xa9})}, []string{string([]byte{0}), string([]byte{255})}},
		{"Edm.Boolean", model.ArtBoolean, []string{"false", "true"}, []string{"", "False", "0", "1"}},
		{"Edm.Int32", model.ArtInt32, []string{"-2147483648", "-10", "-2", "0", "2", "10", "2147483647"}, []string{"-2147483649", "2147483648", "1.5", "1.0", "01", "-0", "+1", "1e2"}},
		{"Edm.Int64", model.ArtInt64, []string{"-9223372036854775808", "-9007199254740993", "-9007199254740992", "0", "9007199254740992", "9007199254740993", "9223372036854775807"}, []string{"-9223372036854775809", "9223372036854775808", "1.5", "1.0", "01", "-0", "+1", "1e2"}},
		{"Edm.Decimal", model.ArtDecimal, []string{"-10", "-2", "-0.1", "0", "0.1", "0.10000000000000001", "2", strings.Repeat("9", 1024)}, []string{"1.0", "01", "-0", "+1", "1e2", strings.Repeat("9", 1025)}},
		{"Edm.Guid", model.ArtGUID, []string{"00000000-0000-0000-0000-000000000000", "00000000-0000-0000-0000-000000000009", "00000000-0000-0000-0000-00000000000a", "ffffffff-ffff-ffff-ffff-ffffffffffff"}, []string{"", "00000000-0000-0000-0000-00000000000A", "00000000-0000-0000-0000-00000000000g", "00000000-0000-0000-0000-00000000000"}},
		{"Edm.Date", model.ArtDate, []string{"0001-01-01", "2020-02-29", "2020-03-01", "9999-12-31"}, []string{"0000-01-01", "2021-02-29", "2020-13-01", "2020-01-00", "2020-1-01"}},
		{"Edm.DateTimeOffset", model.ArtDateTimeOffset, []string{"0001-01-01T00:00:00Z", "2020-01-01T00:00:00Z", "2020-01-01T00:00:00.000000000001Z", "2020-01-01T00:00:01Z", "9999-12-31T23:59:59.999999999999Z"}, []string{"0000-01-01T00:00:00Z", "2021-02-29T00:00:00Z", "2020-01-01T24:00:00Z", "2020-01-01T00:00:60Z", "2020-01-01T00:00:00.0Z", "2020-01-01T00:00:00.1234567890123Z", "2020-01-01T00:00:00+00:00"}},
	}
}

// cursorPruefgrenze begrenzt die Stelligkeit der vollständigen Komponentenproben.
const cursorPruefgrenze = 32

func cursorTyp(familien ...cursorFamilie) model.EntityType {
	typ := model.EntityType{Name: "Ns.T", Properties: []model.Property{{Name: "Name", EdmType: "Edm.String"}}}
	for i, f := range familien {
		name := fmt.Sprintf("K%d", i)
		typ.Keys = append(typ.Keys, name)
		typ.Properties = append(typ.Properties, model.Property{Name: name, EdmType: f.edm})
	}
	return typ
}

// TestCursorOrdnung führt jede Wertfamilie an jeder Position eines Einzel- und Verbundschlüssels, inklusive Gleichstand.
func TestCursorOrdnung(t *testing.T) {
	familien := cursorFamilien()
	var edmTypen []string
	for _, f := range familien {
		edmTypen = append(edmTypen, f.edm)
	}
	if !slices.Equal(edmTypen, model.UnterstuetzteEDMTypen()) {
		t.Fatalf("Cursor-Wertfamilien %v", edmTypen)
	}

	for _, f := range familien {
		for n := 1; n <= cursorPruefgrenze; n++ {
			for pos := range n {
				fs := slices.Repeat([]cursorFamilie{familien[0]}, n)
				fs[pos] = f
				typ := cursorTyp(fs...)
				var entities []model.Entity
				werte := f.werte
				if n > 3 {
					werte = werte[:2]
					for i := 1; i < len(f.werte); i++ {
						if f.werte[i-1] > f.werte[i] {
							werte = f.werte[i-1 : i+1]
							break
						}
					}
				}
				for i, wert := range werte {
					for _, rest := range []string{"a", "z"} {
						e := model.Entity{Typ: typ.Name, Schluessel: fmt.Sprintf("%02d%s", len(werte)-i, rest), Properties: []model.PropertyWert{abS("Name", rest)}}
						for j, k := range typ.Keys {
							w := fs[j].werte[0]
							if j == pos {
								w = wert
							}
							p := abPW(k, fs[j].art, w)
							if fs[j].art == model.ArtDateTimeOffset {
								p.Wert.Versatz = "+00:00"
								if rest == "a" {
									p.Wert.Versatz = "+01:00"
									if strings.HasPrefix(w, "9999") {
										p.Wert.Versatz = "-01:00"
									}
								}
							}
							e.Properties = append(e.Properties, p)
						}
						entities = append(entities, e)
					}
				}
				pruefeCursorModell(t, typ, entities)
			}
		}
	}
	pruefeCursorModell(t, cursorTyp(), []model.Entity{{Schluessel: "10", Properties: []model.PropertyWert{abS("Name", "x")}}, {Schluessel: "2", Properties: []model.PropertyWert{abS("Name", "y")}}})
}

func pruefeCursorModell(t *testing.T, typ model.EntityType, erwartet []model.Entity) {
	t.Helper()
	for _, perm := range abPermutationen(len(erwartet)) {
		es := make([]model.Entity, len(perm))
		for i, p := range perm {
			es[i] = erwartet[p]
		}
		for groesse := 1; groesse <= len(es)+1; groesse++ {
			var p *model.CursorPosition
			for start := 0; ; start += groesse {
				r, folge, err := model.FuehreCursorAus(typ, es, model.Optionen{Select: abSel("Name")}, nil, p, groesse)
				ende := min(start+groesse, len(erwartet))
				if err != nil || r.Anzahl != len(es) || !slices.Equal(abIDs(r.Entities), abIDs(erwartet[start:ende])) {
					t.Fatalf("Cursor %v ab %d Größe %d: %+v, %v; erwartet %v", typ.Keys, start, groesse, r, err, abIDs(erwartet[start:ende]))
				}
				for _, e := range r.Entities {
					if len(e.Properties) != 1 || e.Properties[0].Name != "Name" {
						t.Fatalf("Projektion: %+v", e)
					}
				}
				if ende == len(es) {
					if folge != nil {
						t.Fatal("Position am Ende")
					}
					break
				}
				letzte := erwartet[ende-1]
				want := model.CursorPosition{Werte: make([]model.CursorWert, len(typ.Keys)), Schluessel: letzte.Schluessel}
				for i, name := range typ.Keys {
					for _, p := range letzte.Properties {
						if p.Name == name {
							want.Werte[i] = model.CursorWert{Art: p.Wert.Art, Text: p.Wert.Text}
							break
						}
					}
				}
				if folge == nil || !reflect.DeepEqual(*folge, want) {
					t.Fatalf("Position %+v, erwartet %+v", folge, want)
				}
				p = folge
			}
		}
	}
}

// TestCursorPositionForm prüft jede Wertfamilie an jeder Komponentenposition samt fehlender und zusätzlicher Komponente.
func TestCursorPositionForm(t *testing.T) {
	familien := cursorFamilien()
	ohne := cursorTyp()
	if !(model.CursorPosition{Schluessel: "key", Werte: []model.CursorWert{}}).GueltigFuer(ohne) || (model.CursorPosition{Schluessel: "key"}).GueltigFuer(ohne) {
		t.Error("Die reine Textposition verlangt eine leere, vorhandene Wertefolge")
	}
	for _, f := range familien {
		if (model.CursorPosition{Schluessel: "key", Werte: []model.CursorWert{{Art: f.art, Text: f.werte[0]}}}).GueltigFuer(ohne) {
			t.Errorf("Unerwartete Komponente %s ohne Keys", f.art)
		}
	}
	for _, f := range familien {
		for n := 1; n <= cursorPruefgrenze; n++ {
			for pos := range n {
				fs := slices.Repeat([]cursorFamilie{familien[0]}, n)
				fs[pos] = f
				typ := cursorTyp(fs...)
				p := model.CursorPosition{Schluessel: "key", Werte: make([]model.CursorWert, n)}
				for i, ff := range fs {
					p.Werte[i] = model.CursorWert{Art: ff.art, Text: ff.werte[0]}
				}
				check := func(w model.CursorWert, gut bool) {
					t.Helper()
					p.Werte[pos] = w
					if p.GueltigFuer(typ) != gut {
						t.Errorf("Position %d/%d %s %q: erwartet %t", pos, n, w.Art, w.Text, gut)
					}
				}
				for _, w := range f.werte {
					check(model.CursorWert{Art: f.art, Text: w}, true)
				}
				for _, w := range f.falsch {
					check(model.CursorWert{Art: f.art, Text: w}, false)
				}
				for _, ff := range familien {
					if ff.art != f.art {
						check(model.CursorWert{Art: ff.art, Text: ff.werte[0]}, false)
					}
				}
				for _, art := range []model.WertArt{"", model.ArtNull, model.ArtRedigiert, "andere"} {
					check(model.CursorWert{Art: art}, false)
				}
				p.Werte[pos] = model.CursorWert{Art: f.art, Text: f.werte[0]}
				for _, werte := range [][]model.CursorWert{nil, slices.Delete(slices.Clone(p.Werte), pos, pos+1), slices.Insert(slices.Clone(p.Werte), pos, p.Werte[pos])} {
					if (model.CursorPosition{Schluessel: p.Schluessel, Werte: werte}).GueltigFuer(typ) {
						t.Error("Falsche Komponentenanzahl")
					}
				}
				for _, key := range []string{string([]byte{0}), string([]byte{0xc3, 0xa9})} {
					if !(model.CursorPosition{Schluessel: key, Werte: p.Werte}).GueltigFuer(typ) {
						t.Error("Darstellbarer Schlüsseltext abgewiesen")
					}
				}
				for _, key := range []string{"", string([]byte{255})} {
					if (model.CursorPosition{Schluessel: key, Werte: p.Werte}).GueltigFuer(typ) {
						t.Error("Ungültiger Schlüsseltext")
					}
				}
			}
		}
	}
}

func TestCursorNurNoetigePosition(t *testing.T) {
	typ := cursorTyp(cursorFamilien()[2])
	es := []model.Entity{{Schluessel: "a", Properties: []model.PropertyWert{abPW("K0", model.ArtInt32, "-2147483649")}}, {Schluessel: "b", Properties: []model.PropertyWert{abPW("K0", model.ArtInt32, "1")}}}
	for g := 1; g <= 2; g++ {
		r, pos, err := model.FuehreCursorAus(typ, es, model.Optionen{}, nil, nil, g)
		if g == 1 && (!errors.Is(err, model.ErrUngueltig) || r.Entities != nil || pos != nil) || g == 2 && (err != nil || len(r.Entities) != 2 || pos != nil) {
			t.Errorf("Größe %d: %+v %+v %v", g, r, pos, err)
		}
	}
}

// TestCursorVerbundVorrang bildet die volle Kombination zweier unterschiedlicher Werte je Schlüsselkomponente.
func TestCursorVerbundVorrang(t *testing.T) {
	familien := cursorFamilien()
	for _, f := range familien {
		for _, g := range familien {
			typ := cursorTyp(f, g)
			var entities []model.Entity
			for i, a := range f.werte[:2] {
				for j, b := range g.werte[:2] {
					entities = append(entities, model.Entity{Typ: typ.Name, Schluessel: fmt.Sprintf("%d%d", 1-i, 1-j), Properties: []model.PropertyWert{abS("Name", "n"), abPW("K0", f.art, a), abPW("K1", g.art, b)}})
				}
			}
			for _, modellUmgekehrt := range []bool{false, true} {
				modell := typ
				modell.Properties = slices.Clone(typ.Properties)
				if modellUmgekehrt {
					slices.Reverse(modell.Properties)
				}
				for _, entityUmgekehrt := range []bool{false, true} {
					es := slices.Clone(entities)
					if entityUmgekehrt {
						for i := range es {
							es[i].Properties = slices.Clone(es[i].Properties)
							slices.Reverse(es[i].Properties)
						}
					}
					pruefeCursorModell(t, modell, es)
				}
			}
		}
	}
	for n := 3; n <= cursorPruefgrenze; n++ {
		typ := cursorTyp(slices.Repeat([]cursorFamilie{familien[2]}, n)...)
		for frueh := 0; frueh < n-1; frueh++ {
			for spaet := frueh + 1; spaet < n; spaet++ {
				vorne, hinten := model.Entity{Typ: typ.Name, Schluessel: "z"}, model.Entity{Typ: typ.Name, Schluessel: "a"}
				for i, name := range typ.Keys {
					x, y := "0", "0"
					switch i {
					case frueh:
						x, y = "2", "10"
					case spaet:
						x, y = "10", "2"
					}
					vorne.Properties = append(vorne.Properties, abPW(name, model.ArtInt32, x))
					hinten.Properties = append(hinten.Properties, abPW(name, model.ArtInt32, y))
				}
				bestand := []model.Entity{hinten, vorne}
				r, pos, err := model.FuehreCursorAus(typ, bestand, model.Optionen{}, nil, nil, 1)
				if err != nil || !slices.Equal(abIDs(r.Entities), []string{"z"}) || pos == nil {
					t.Fatalf("Vorrang %d vor %d/%d: %+v, %v", frueh, spaet, n, r, err)
				}
				r, pos, err = model.FuehreCursorAus(typ, bestand, model.Optionen{}, nil, pos, 1)
				if err != nil || !slices.Equal(abIDs(r.Entities), []string{"a"}) || pos != nil {
					t.Fatalf("Vorrang-Folge %d vor %d/%d: %+v, %v", frueh, spaet, n, r, err)
				}
			}
		}
	}
}
