package beziehungvertrag_test

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

func bezEDMTypen() []string {
	return []string{"Edm.String", "Edm.Boolean", "Edm.Int32", "Edm.Int64", "Edm.Decimal", "Edm.Guid", "Edm.Date", "Edm.DateTimeOffset"}
}

type bezForm struct {
	selbst, abgeleitet, partnerBasis bool
}

func bezFormen(sammlung bool) []bezForm {
	var formen []bezForm
	for _, selbst := range []bool{false, true} {
		for _, abgeleitet := range []bool{false, true} {
			formen = append(formen, bezForm{selbst: selbst, abgeleitet: abgeleitet})
			if sammlung {
				formen = append(formen, bezForm{selbst: selbst, abgeleitet: abgeleitet, partnerBasis: true})
			}
		}
	}
	return formen
}

type bezFall struct {
	typen    []model.EntityType
	sets     []model.EntitySet
	bindings []model.NavigationBinding
	zieltyp  int
	zielset  string
	sammlung bool
	version  string
	paare    []model.BeziehungsPaar
}

func bezNamen(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

// bezOrdnungen führt Identität, alle Transpositionen und die zusätzliche
// Umkehrung ab vier Elementen (G1); die jeweils andere Achse bleibt identisch.
func bezOrdnungen(n int) [][]int {
	id := bezNamen(n)
	out := [][]int{id}
	for i := range n {
		for j := i + 1; j < n; j++ {
			folge := slices.Clone(id)
			folge[i], folge[j] = folge[j], folge[i]
			out = append(out, folge)
		}
	}
	if n >= 4 {
		folge := slices.Clone(id)
		slices.Reverse(folge)
		out = append(out, folge)
	}
	return out
}

func bezTyp(name string, schluessel []int) model.EntityType {
	t := model.EntityType{Name: name}
	edm := bezEDMTypen()
	for _, i := range schluessel {
		t.Keys = append(t.Keys, fmt.Sprint("K", i))
	}
	for i := range schluessel {
		for _, praefix := range []string{"K", "F"} {
			t.Properties = append(t.Properties, model.Property{Name: fmt.Sprint(praefix, i), EdmType: edm[i%len(edm)]})
		}
	}
	return t
}

func bezRollenTyp(t model.EntityType, praefix string) model.EntityType {
	for i := range t.Keys {
		t.Keys[i] = praefix + t.Keys[i]
	}
	for i := range t.Properties {
		t.Properties[i].Name = praefix + t.Properties[i].Name
	}
	return t
}

// bezWelt erzeugt unterschiedliche Schlüssel- und Fremdschlüsselnamen.
// Die erwarteten Paare folgen den Eingabeindizes, ohne den Resolver aufzurufen.
func bezWelt(sammlung bool, form bezForm, keys, ordnung []int) bezFall {
	q, z := bezTyp("Ns.Q", bezNamen(len(keys))), bezTyp("Ns.Z", bezNamen(len(keys)))
	if sammlung || form.selbst {
		q = bezTyp(q.Name, keys)
	} else {
		z = bezTyp(z.Name, keys)
	}
	q = bezRollenTyp(q, "Q")
	zielPraefix := "Z"
	if form.selbst {
		z = q
		zielPraefix = "Q"
	} else {
		z = bezRollenTyp(z, zielPraefix)
	}
	f := bezFall{sammlung: sammlung, version: "4.0", zieltyp: 1, zielset: "Ziele"}
	if form.selbst {
		f.zieltyp = 0
		if !form.abgeleitet {
			f.zielset = "Quellen"
		}
	}
	var bedingungen []model.Referenzbedingung
	for _, i := range ordnung {
		fk, key := fmt.Sprint("QF", i), fmt.Sprint(zielPraefix, "K", i)
		if sammlung {
			fk, key = fmt.Sprint(zielPraefix, "F", i), fmt.Sprint("QK", i)
		}
		bedingungen = append(bedingungen, model.Referenzbedingung{Property: fk, ReferencedProperty: key})
		if sammlung {
			fk, key = key, fk
		}
		f.paare = append(f.paare, model.BeziehungsPaar{Quelle: fk, Ziel: key})
	}
	n := model.NavigationProperty{Name: "N", Target: z.Name, Collection: sammlung, Bedingungen: bedingungen}
	p := model.NavigationProperty{Name: "Rueck", Target: q.Name, Bedingungen: bedingungen}
	if sammlung {
		n.Partner = p.Name
		n.Bedingungen = []model.Referenzbedingung{{Property: "fremd", ReferencedProperty: "fremd"}}
	}
	if form.partnerBasis {
		q.BaseType = "Ns.Basis"
		p.Target = q.BaseType
	}
	q.NavigationProperties = []model.NavigationProperty{n}
	if form.selbst {
		q.NavigationProperties = append(q.NavigationProperties, p)
		f.typen = []model.EntityType{q}
	} else {
		z.NavigationProperties = []model.NavigationProperty{p}
		f.typen = []model.EntityType{q, z}
	}
	if form.partnerBasis {
		f.typen = append(f.typen, bezRollenTyp(bezTyp(q.BaseType, keys), "Q"))
	}
	f.sets = []model.EntitySet{{Name: "Quellen", EntityType: q.Name}}
	if f.zielset != "Quellen" {
		ziel := f.typen[f.zieltyp]
		if form.abgeleitet {
			ziel.BaseType = ziel.Name
			ziel.Name = "Ns.Kind"
			f.typen = append(f.typen, ziel)
		}
		f.sets = append(f.sets, model.EntitySet{Name: f.zielset, EntityType: ziel.Name})
	}
	f.bindings = []model.NavigationBinding{{Set: "Quellen", Path: n.Name, Target: "Ns.C/" + f.zielset}}
	if sammlung {
		f.bindings = append(f.bindings, model.NavigationBinding{Set: f.zielset, Path: p.Name, Target: "Ns.C/Quellen"})
	}
	return f
}

func bezEinfach(sammlung bool) bezFall { return bezWelt(sammlung, bezForm{}, []int{0}, []int{0}) }
func (f bezFall) modell() model.ServiceModel {
	return model.NeuesServiceModel(f.version, nil, f.typen, f.sets, f.bindings)
}
func (f *bezFall) n() *model.NavigationProperty { return &f.typen[0].NavigationProperties[0] }
func (f *bezFall) partner() *model.NavigationProperty {
	navs := f.typen[f.zieltyp].NavigationProperties
	return &navs[len(navs)-1]
}
func (f *bezFall) bedingungen() *[]model.Referenzbedingung {
	if f.sammlung {
		return &f.partner().Bedingungen
	}
	return &f.n().Bedingungen
}
func (f bezFall) want() []model.Beziehung {
	return []model.Beziehung{{Name: "N", ZielSet: f.zielset, Sammlung: f.sammlung, Paare: f.paare}}
}

func bezKnoten(namen ...string) *model.ExpandOption {
	o := &model.ExpandOption{}
	for _, n := range namen {
		o.Elemente = append(o.Elemente, model.ExpandElement{Name: n})
	}
	return o
}

func bezPruefe(t *testing.T, f bezFall, gueltig bool) {
	t.Helper()
	got, err := model.Beziehungen(f.modell(), "Quellen", bezKnoten("N"))
	if gueltig {
		if err != nil || !reflect.DeepEqual(got, f.want()) {
			t.Fatalf("Beziehung %v / %v, erwartet %v", got, err, f.want())
		}
	} else {
		bezFehler(t, got, err)
	}
}

func bezFehlerPasst(got []model.Beziehung, err error) bool {
	e, ok := err.(*model.ExpandFehler)
	return got == nil && ok && e != nil && e.Ursache == model.ExpandNavigationNichtUnterstuetzt && e.Code() == model.CodeE6001 &&
		errors.Is(err, model.ErrURLNichtUnterstuetzt) && !errors.Is(err, model.ErrUngueltig) && !errors.Is(err, model.ErrURLUngueltig) &&
		err.Error() == "ODR-E6001: Expand nicht unterstützt: navigation_nicht_unterstuetzt"
}

func bezFehler(t *testing.T, got []model.Beziehung, err error) {
	t.Helper()
	if !bezFehlerPasst(got, err) {
		t.Fatalf("Beziehung %v, Fehler %v (%T)", got, err, err)
	}
}

// A6/A7/G1: je Schlüsselzahl beide Ordnungsachsen unabhängig, die komplette
// Kombination der Zielset-, Selbstbezug- und Partner-Basistypformen.
func bezOrdnungsRaster(t *testing.T, sammlung bool) {
	for n := 1; n <= 32; n++ {
		id := bezNamen(n)
		ordnungen := bezOrdnungen(n)
		erwartet := 1 + n*(n-1)/2
		if n >= 4 {
			erwartet++
		}
		if len(ordnungen) != erwartet {
			t.Fatalf("n=%d, Ordnungen %d", n, len(ordnungen))
		}
		for _, form := range bezFormen(sammlung) {
			for i, folge := range ordnungen {
				bezPruefe(t, bezWelt(sammlung, form, folge, id), true)
				if i > 0 {
					bezPruefe(t, bezWelt(sammlung, form, id, folge), true)
				}
			}
		}
	}
}

func TestBeziehungenEntity(t *testing.T)     { bezOrdnungsRaster(t, false) }
func TestBeziehungenCollection(t *testing.T) { bezOrdnungsRaster(t, true) }

// bezNamensformen bezeichnet die byteverschiedenen Schreibweisen der
// direkten Modellnamen, einschließlich ASCII- und Unicode-Leerraum.
func bezNamensformen(name string) []string {
	leerraum := string(rune(0x00a0))
	return []string{strings.ToLower(name), " " + name, name + " ", leerraum + name, name + leerraum}
}

// A6: Singular liest nur eigene Bedingungen. Jede Partnerform und auch
// eine tatsächlich untaugliche Navigation dieses Namens bleiben ohne Wirkung.
func TestBeziehungenSingularPartnerIgnoriert(t *testing.T) {
	for n := 1; n <= 32; n++ {
		id := bezNamen(n)
		for _, form := range bezFormen(false) {
			f := bezWelt(false, form, id, id)
			partner := f.partner().Name
			for _, name := range append([]string{"", partner, "Fremd", "/", "Ns.Z/" + partner}, bezNamensformen(partner)...) {
				f.n().Partner = name
				bezPruefe(t, f, true)
			}
			for _, a := range []func(*bezFall){
				func(f *bezFall) { f.partner().Bedingungen = bezEigeneSammlungsbedingungen(*f, n) },
				func(f *bezFall) { f.partner().Collection = true },
				func(f *bezFall) { f.partner().Target = "Fremd" },
				func(f *bezFall) { f.partner().Bedingungen = nil },
				func(f *bezFall) { f.partner().Bedingungen = []model.Referenzbedingung{} },
				func(f *bezFall) {
					f.partner().Bedingungen = []model.Referenzbedingung{{Property: "Fremd", ReferencedProperty: "Fremd"}}
				},
				func(f *bezFall) {
					f.bindings = append(f.bindings, model.NavigationBinding{Set: f.zielset, Path: f.partner().Name, Target: "Fremd"})
				},
			} {
				f := bezWelt(false, form, id, id)
				f.n().Partner = f.partner().Name
				a(&f)
				bezPruefe(t, f, true)
			}
		}
	}
}

// Eigene tauglich aussehende Bedingungen der Collection nennen bewusst
// Schlüssel- statt Fremdschlüssel-Properties des Ziels.
func bezEigeneSammlungsbedingungen(f bezFall, n int) []model.Referenzbedingung {
	praefix := "Z"
	if f.zieltyp == 0 {
		praefix = "Q"
	}
	out := make([]model.Referenzbedingung, n)
	for i := range out {
		key := i % len(f.paare)
		out[i] = model.Referenzbedingung{Property: fmt.Sprint(praefix, "K", key), ReferencedProperty: fmt.Sprint("QK", key)}
	}
	return out
}

// A7: jedes eigene Feld der Collection ist ungelesen, auch bei tauglicher
// eigener Liste und untauglichem wirksamem Partner.
func TestBeziehungenCollectionEigeneIgnoriert(t *testing.T) {
	for n := 1; n <= 32; n++ {
		id := bezNamen(n)
		for _, form := range bezFormen(true) {
			f := bezWelt(true, form, id, id)
			f.n().Bedingungen = nil
			bezPruefe(t, f, true)
			for laenge := 0; laenge <= 33; laenge++ {
				f.n().Bedingungen = bezEigeneSammlungsbedingungen(f, laenge)
				bezPruefe(t, f, true)
			}
			f.n().Bedingungen = slices.Clone(f.partner().Bedingungen)
			bezPruefe(t, f, true)
			gut := bezEigeneSammlungsbedingungen(f, n)
			f.n().Bedingungen = slices.Clone(gut)
			slices.Reverse(f.n().Bedingungen)
			bezPruefe(t, f, true)
			bezIgnoriertePaarformen(t, f, gut)
			for _, a := range []func(*bezFall){
				func(f *bezFall) { f.n().Partner = "" },
				func(f *bezFall) { f.n().Partner = "Fremd" },
				func(f *bezFall) { f.n().Partner = "Ns.Z/Rueck" },
				func(f *bezFall) { f.partner().Bedingungen = nil },
				func(f *bezFall) { f.partner().Bedingungen = []model.Referenzbedingung{} },
				func(f *bezFall) { f.partner().Bedingungen[0].Property = "Fremd" },
				func(f *bezFall) { f.partner().Bedingungen[0].ReferencedProperty = "Fremd" },
				func(f *bezFall) { f.partner().Bedingungen[0].ReferencedProperty = "QF0" },
				func(f *bezFall) { f.partner().Collection = true },
				func(f *bezFall) { f.partner().Target = "Fremd" },
				func(f *bezFall) {
					f.bindings = append(f.bindings, model.NavigationBinding{Set: f.zielset, Path: f.partner().Name, Target: "Fremd"})
				},
			} {
				f := bezWelt(true, form, id, id)
				f.n().Bedingungen = bezEigeneSammlungsbedingungen(f, n)
				a(&f)
				bezPruefe(t, f, false)
			}
			bezEigeneBeiUngueltigenPaaren(t, form, id)
		}
	}
}

func bezIgnoriertePaarformen(t *testing.T, f bezFall, gut []model.Referenzbedingung) {
	t.Helper()
	for i := range f.typen {
		f.typen[i].Properties = append(slices.Clone(f.typen[i].Properties),
			model.Property{Name: "EigeneBinary", EdmType: "Edm.Binary"},
			model.Property{Name: "EigeneString", EdmType: "Edm.String"},
			model.Property{Name: "EigeneBoolean", EdmType: "Edm.Boolean"})
	}
	for i, b := range gut {
		for _, ref := range []bool{false, true} {
			name := b.Property
			if ref {
				name = b.ReferencedProperty
			}
			werte := append([]string{"", "Fremd", strings.Replace(name, "K", "F", 1), "EigeneBinary", "EigeneString", "EigeneBoolean"}, bezNamensformen(name)...)
			for _, wert := range werte {
				f.n().Bedingungen = slices.Clone(gut)
				if ref {
					f.n().Bedingungen[i].ReferencedProperty = wert
				} else {
					f.n().Bedingungen[i].Property = wert
				}
				bezPruefe(t, f, true)
			}
		}
		for j := i + 1; j < len(gut); j++ {
			f.n().Bedingungen = slices.Clone(gut)
			f.n().Bedingungen[j].ReferencedProperty = b.ReferencedProperty
			bezPruefe(t, f, true)
			f.n().Bedingungen = slices.Clone(gut)
			f.n().Bedingungen[j].Property = b.Property
			bezPruefe(t, f, true)
		}
	}
}

// Eine taugliche eigene Liste heilt kein fehlerhaftes Paar des Partners.
func bezEigeneBeiUngueltigenPaaren(t *testing.T, form bezForm, id []int) {
	t.Helper()
	for i := range id {
		for _, a := range []func(*bezFall){
			func(f *bezFall) { f.partner().Bedingungen[i].Property = "" },
			func(f *bezFall) { f.partner().Bedingungen[i].ReferencedProperty = "" },
			func(f *bezFall) { f.partner().Bedingungen[i].ReferencedProperty = fmt.Sprint("QF", i) },
			func(f *bezFall) { f.typen[f.zieltyp].Properties[bezFeld(true, 1, i)].EdmType = "Edm.Binary" },
			func(f *bezFall) {
				p := &f.typen[f.zieltyp].Properties[bezFeld(true, 1, i)]
				if p.EdmType == "Edm.String" {
					p.EdmType = "Edm.Boolean"
				} else {
					p.EdmType = "Edm.String"
				}
			},
		} {
			f := bezWelt(true, form, id, id)
			f.n().Bedingungen = bezEigeneSammlungsbedingungen(f, len(id))
			a(&f)
			bezPruefe(t, f, false)
		}
	}
	for _, a := range []func(*bezFall){
		func(f *bezFall) { f.partner().Bedingungen = f.partner().Bedingungen[:len(id)-1] },
		func(f *bezFall) {
			f.partner().Bedingungen = append(f.partner().Bedingungen, f.partner().Bedingungen[0])
		},
	} {
		f := bezWelt(true, form, id, id)
		f.n().Bedingungen = bezEigeneSammlungsbedingungen(f, len(id))
		a(&f)
		bezPruefe(t, f, false)
	}
	for i := range id {
		for j := i + 1; j < len(id); j++ {
			f := bezWelt(true, form, id, id)
			f.n().Bedingungen = bezEigeneSammlungsbedingungen(f, len(id))
			f.partner().Bedingungen[j].ReferencedProperty = f.partner().Bedingungen[i].ReferencedProperty
			f.typen[f.zieltyp].Properties[bezFeld(true, 1, j)].EdmType = f.typen[0].Properties[bezFeld(true, 0, i)].EdmType
			bezPruefe(t, f, false)
		}
	}
}

// A9: abstrakte Typen können ohne Schlüssel im ServiceModel vorkommen.
// Die Bedingung muss auch bei der Gleichheit beider Anzahlen nichtleer sein.
func TestBeziehungenAbstrakteNullschluessel(t *testing.T) {
	for _, sammlung := range []bool{false, true} {
		for _, form := range bezFormen(sammlung) {
			for _, keys := range [][]string{nil, {}} {
				for n := 0; n <= 32; n++ {
					id := bezNamen(max(1, n))
					f := bezWelt(sammlung, form, id, id)
					keytyp := f.zieltyp
					if sammlung {
						keytyp = 0
					}
					f.typen[keytyp].Abstract, f.typen[keytyp].Keys = true, keys
					if form.partnerBasis {
						for i := range f.typen {
							if f.typen[i].Name == f.typen[0].BaseType {
								f.typen[i].Abstract, f.typen[i].Keys = true, keys
							}
						}
					}
					if n == 0 {
						for _, leer := range [][]model.Referenzbedingung{nil, {}} {
							*f.bedingungen() = leer
							bezPruefe(t, f, false)
						}
					} else {
						bezPruefe(t, f, false)
						if !form.selbst {
							f := bezWelt(sammlung, form, id, id)
							andereSeite := 1 - keytyp
							f.typen[andereSeite].Keys, f.typen[andereSeite].Abstract = keys, true
							bezPruefe(t, f, true)
						}
					}
				}
			}
		}
	}
}

// A8: jedes Binding-Kriterium und der endliche Typweg, in beiden Richtungen.
func TestBeziehungenBinding(t *testing.T) {
	for _, sammlung := range []bool{false, true} {
		for _, f := range []struct {
			name string
			a    func(*bezFall)
			ok   bool
		}{
			{"kein Binding", func(f *bezFall) { f.bindings = f.bindings[1:] }, false},
			{"doppelt gleich", func(f *bezFall) { f.bindings = append(f.bindings, f.bindings[0]) }, false},
			{"doppelt verschieden", func(f *bezFall) { b := f.bindings[0]; b.Target = "Quellen"; f.bindings = append(f.bindings, b) }, false},
			{"fremdes Set der Bindung", func(f *bezFall) { f.bindings[0].Set = "quellen" }, false},
			{"fremder Pfad", func(f *bezFall) { f.bindings[0].Path = "n" }, false},
			{"Cast", func(f *bezFall) { f.bindings[0].Path = "Ns.Q/N" }, false},
			{"Singleton", func(f *bezFall) { f.bindings[0].Target = "Ns.C/Sing" }, false},
			{"unbekanntes Set", func(f *bezFall) { f.bindings[0].Target = "ZieleX" }, false},
			{"leerer Zielname", func(f *bezFall) { f.bindings[0].Target = "Ns.C/" }, false},
			{"fremder Typ", func(f *bezFall) { f.sets[1].EntityType = "Ns.Q" }, false},
			{"unbekannter Typ", func(f *bezFall) { f.sets[1].EntityType = "Ns.Fremd" }, false},
			{"Basistyp als Ziel", func(f *bezFall) {
				f.typen[1].BaseType = "Ns.Basis"
				f.typen = append(f.typen, bezTyp("Ns.Basis", []int{0}))
				f.sets[1].EntityType = "Ns.Basis"
			}, false},
			{"Kette", func(f *bezFall) {
				a, b := bezTyp("Ns.Kind", []int{0}), bezTyp("Ns.Enkel", []int{0})
				a.BaseType = "Ns.Z"
				b.BaseType = a.Name
				f.typen = append(f.typen, a, b)
				f.sets[1].EntityType = b.Name
			}, true},
			{"Zyklus", func(f *bezFall) {
				a, b := bezTyp("Ns.C1", []int{0}), bezTyp("Ns.C2", []int{0})
				a.BaseType = b.Name
				b.BaseType = a.Name
				f.typen = append(f.typen, a, b)
				f.sets[1].EntityType = a.Name
			}, false},
			{"Kette mit fehlendem Typ", func(f *bezFall) {
				a := bezTyp("Ns.C1", []int{0})
				a.BaseType = "Ns.Fremd"
				f.typen = append(f.typen, a)
				f.sets[1].EntityType = a.Name
			}, false},
			{"Ziel ohne Prefix", func(f *bezFall) { f.bindings[0].Target = "Ziele" }, true},
			{"letzter Slash", func(f *bezFall) { f.bindings[0].Target = "Container/Weg/Ziele" }, true},
			{"fremde Nachbarbindungen", func(f *bezFall) {
				f.bindings = append(f.bindings, model.NavigationBinding{Set: "Fremd", Path: "N", Target: "X"}, model.NavigationBinding{Set: "Quellen", Path: "n", Target: "X"})
			}, true},
		} {
			t.Run(fmt.Sprint(sammlung, "/", f.name), func(t *testing.T) { welt := bezEinfach(sammlung); f.a(&welt); bezPruefe(t, welt, f.ok) })
		}
		for i := range bezNamensformen("Quellen") {
			for _, a := range []func(*bezFall){
				func(f *bezFall) { f.bindings[0].Set = bezNamensformen("Quellen")[i] },
				func(f *bezFall) { f.bindings[0].Path = bezNamensformen("N")[i] },
				func(f *bezFall) { f.bindings[0].Target = "Ns.C/" + bezNamensformen("Ziele")[i] },
				func(f *bezFall) { f.sets[1].EntityType = bezNamensformen("Ns.Z")[i] },
				func(f *bezFall) { f.n().Target = bezNamensformen("Ns.Z")[i] },
				func(f *bezFall) {
					kind := f.typen[1]
					kind.Name = bezNamensformen(kind.Name)[i]
					f.sets[1].EntityType = kind.Name
					f.typen = append(f.typen, kind)
				},
				func(f *bezFall) {
					kind := f.typen[1]
					kind.BaseType = bezNamensformen(kind.Name)[i]
					kind.Name = "Ns.Kind"
					f.sets[1].EntityType = kind.Name
					f.typen = append(f.typen, kind)
				},
			} {
				f := bezEinfach(sammlung)
				a(&f)
				bezPruefe(t, f, false)
			}
		}

	}
}

// A8: jede Stelle eines einzelnen Bindings und jedes Paar mehrfacher
// Bindings, mit unterscheidbaren nicht passenden Nachbarn.
func TestBeziehungenBindingPositionen(t *testing.T) {
	for _, sammlung := range []bool{false, true} {
		for n := 0; n <= 32; n++ {
			f := bezEinfach(sammlung)
			passend := f.bindings[0]
			rueck := slices.Clone(f.bindings[1:])
			for _, b := range []model.NavigationBinding{
				{Set: passend.Set, Path: "Anderes", Target: "Fremd"},
				{Set: "Anderes", Path: passend.Path, Target: "Fremd"},
				{Set: "Anderes", Path: "Anderes", Target: "Fremd"},
			} {
				fremd := make([]model.NavigationBinding, n)
				for i := range fremd {
					fremd[i] = b
				}
				f.bindings = append(slices.Clone(fremd), rueck...)
				bezPruefe(t, f, false)
				for i := range n {
					liste := slices.Clone(fremd)
					liste[i] = passend
					f.bindings = append(liste, rueck...)
					bezPruefe(t, f, true)
					for j := i + 1; j < n; j++ {
						for _, abweichung := range []int{-1, i, j} {
							liste := slices.Clone(liste)
							liste[j] = passend
							if abweichung >= 0 {
								liste[abweichung].Target = "Fremd"
							}
							f.bindings = append(liste, rueck...)
							bezPruefe(t, f, false)
						}
					}
				}
				for zahl := 3; zahl <= n; zahl++ {
					liste := slices.Clone(fremd)
					for i := range zahl {
						liste[i] = passend
					}
					f.bindings = append(liste, rueck...)
					bezPruefe(t, f, false)
				}
			}
		}
	}
}

// bezFeld bezeichnet die Position der Property, die das gegebene Paar benutzt.
func bezFeld(sammlung bool, seite, i int) int {
	if sammlung && seite == 1 || !sammlung && seite == 0 {
		return 2*i + 1
	}
	return 2 * i
}

func bezNichtUnterstuetzteTypen() []string {
	out := []string{"Edm.Binary", "Edm.Byte", "Edm.Double", "Edm.Duration", "Edm.Int16", "Edm.SByte", "Edm.Single", "Edm.Stream", "Edm.TimeOfDay", "Edm.Untyped", "Collection(Edm.String)", "Ns.C", "", "edm.String"}
	for _, prefix := range []string{"Edm.Geography", "Edm.Geometry"} {
		for _, suffix := range []string{"", "Point", "LineString", "Polygon", "MultiPoint", "MultiLineString", "MultiPolygon", "Collection"} {
			out = append(out, prefix+suffix)
		}
	}
	return out
}

// A9: alle Anzahllängen und Paarpositionen, EdmType-Gleichheit einschließlich
// jeder unterstützten Art und jeder bekannten nicht unterstützten Primitive.
func TestBeziehungenUntauglich(t *testing.T) {
	edm := bezEDMTypen()
	for _, sammlung := range []bool{false, true} {
		for n := 1; n <= 32; n++ {
			id := bezNamen(n)
			for _, zahl := range slices.Compact([]int{0, n - 1, n + 1}) {
				f := bezWelt(sammlung, bezForm{}, id, id)
				bedingungen := f.bedingungen()
				if zahl <= n {
					*bedingungen = (*bedingungen)[:zahl]
				} else {
					*bedingungen = append(*bedingungen, (*bedingungen)[0])
				}
				bezPruefe(t, f, false)
			}
			for i := range n {
				for _, ref := range []bool{false, true} {
					gut := bezWelt(sammlung, bezForm{}, id, id)
					bedingung := (*gut.bedingungen())[i]
					original := bedingung.Property
					if ref {
						original = bedingung.ReferencedProperty
					}
					for _, wert := range append([]string{"", "Fremd"}, bezNamensformen(original)...) {
						f := bezWelt(sammlung, bezForm{}, id, id)
						b := &(*f.bedingungen())[i]
						if ref {
							b.ReferencedProperty = wert
						} else {
							b.Property = wert
						}
						bezPruefe(t, f, false)
					}
				}
				f := bezWelt(sammlung, bezForm{}, id, id)
				praefix := "ZF"
				if sammlung {
					praefix = "QF"
				}
				(*f.bedingungen())[i].ReferencedProperty = fmt.Sprint(praefix, i)
				bezPruefe(t, f, false)
				for j := i + 1; j < n; j++ {
					f := bezWelt(sammlung, bezForm{}, id, id)
					(*f.bedingungen())[j].ReferencedProperty = (*f.bedingungen())[i].ReferencedProperty
					if sammlung {
						f.typen[1].Properties[bezFeld(sammlung, 1, j)].EdmType = f.typen[0].Properties[bezFeld(sammlung, 0, i)].EdmType
					} else {
						f.typen[0].Properties[bezFeld(sammlung, 0, j)].EdmType = f.typen[1].Properties[bezFeld(sammlung, 1, i)].EdmType
					}
					bezPruefe(t, f, false)
				}
			}
		}
		id := bezNamen(32)
		for i := range id {
			for _, q := range edm {
				for _, z := range edm {
					f := bezWelt(sammlung, bezForm{}, id, id)
					f.typen[0].Properties[bezFeld(sammlung, 0, i)].EdmType = q
					f.typen[1].Properties[bezFeld(sammlung, 1, i)].EdmType = z
					bezPruefe(t, f, q == z)
					if q == z {
						for _, seite := range []int{0, 1} {
							p := &f.typen[seite].Properties[bezFeld(sammlung, seite, i)]
							p.Nullable = true
							p.VersatzErhalten = q == "Edm.DateTimeOffset"
							bezPruefe(t, f, true)
							p.Nullable = false
							p.VersatzErhalten = false
						}
					}
				}
			}
			for _, typ := range bezNichtUnterstuetzteTypen() {
				for _, seiten := range [][]int{{0}, {1}, {0, 1}} {
					f := bezWelt(sammlung, bezForm{}, id, id)
					for _, seite := range seiten {
						f.typen[seite].Properties[bezFeld(sammlung, seite, i)].EdmType = typ
					}
					bezPruefe(t, f, false)
				}
			}
		}
		// Wiederholte Nichtschlüssel-Property ist zulässig; die Schlüssel bleiben verschieden.
		f := bezWelt(sammlung, bezForm{}, []int{0, 1}, []int{0, 1})
		(*f.bedingungen())[1].Property = (*f.bedingungen())[0].Property
		for i := range 2 {
			for j := range f.typen[i].Properties {
				f.typen[i].Properties[j].EdmType = "Edm.String"
			}
		}
		if sammlung {
			f.paare[1].Ziel = f.paare[0].Ziel
		} else {
			f.paare[1].Quelle = f.paare[0].Quelle
		}
		bezPruefe(t, f, true)
		// Die Property im gebundenen Kind ersetzt keine fehlende Property
		// des Navigationstyps; bei Singular prüft dies den direkten Modellwert
		// mit inkonsistentem Schlüssel, bei Collection die Nichtschlüssel-Property.
		f = bezWelt(sammlung, bezForm{abgeleitet: true}, []int{0}, []int{0})
		feld := bezFeld(sammlung, 1, 0)
		f.typen[1].Properties = slices.Delete(slices.Clone(f.typen[1].Properties), feld, feld+1)
		bezPruefe(t, f, false)
		for _, marker := range []bool{false, true} {
			f := bezEinfach(sammlung)
			f.version = "2.0"
			f.n().ReferenzbedingungDeklariert = marker
			bezPruefe(t, f, true)
			*f.bedingungen() = nil
			bezPruefe(t, f, false)
		}
	}
}

// A9: Die Nichtschlüsselseite darf denselben Wert an zwei beliebigen
// Paarpositionen verwenden; die maßgeblichen Schlüssel bleiben verschieden.
func TestBeziehungenWiederholteNichtschluessel(t *testing.T) {
	edm := bezEDMTypen()
	for _, sammlung := range []bool{false, true} {
		for n := 2; n <= 32; n++ {
			keys, ordnung := bezNamen(n), bezNamen(n)
			slices.Reverse(ordnung)
			for i := range n {
				for j := i + 1; j < n; j++ {
					f := bezWelt(sammlung, bezForm{}, keys, ordnung)
					(*f.bedingungen())[j].Property = (*f.bedingungen())[i].Property
					if sammlung {
						f.typen[0].Properties[2*ordnung[j]].EdmType = edm[ordnung[i]%len(edm)]
						f.paare[j].Ziel = f.paare[i].Ziel
					} else {
						f.typen[1].Properties[2*ordnung[j]].EdmType = edm[ordnung[i]%len(edm)]
						f.paare[j].Quelle = f.paare[i].Quelle
					}
					bezPruefe(t, f, true)
				}
			}
		}
	}
}

// A10/G2: der Partner muss singulär und typverträglich sein. Jedes
// einschlägige Rück-Binding muss passen, eine Rück-Partnerangabe ist unerheblich.
func TestBeziehungenPartnerUntauglich(t *testing.T) {
	for _, f := range []struct {
		name string
		a    func(*bezFall)
		ok   bool
	}{
		{"leer", func(f *bezFall) { f.n().Partner = "" }, false},
		{"Pfad", func(f *bezFall) { f.n().Partner = "Ns.Z/Rueck" }, false},
		{"fremd", func(f *bezFall) { f.n().Partner = "rueck" }, false},
		{"Collection", func(f *bezFall) { f.partner().Collection = true }, false},
		{"fremdes Target", func(f *bezFall) { f.partner().Target = "Ns.Z" }, false},
		{"unbekanntes Target", func(f *bezFall) { f.partner().Target = "Ns.X" }, false},
		{"abgeleitetes Partnerziel", func(f *bezFall) {
			t := bezTyp("Ns.QKind", []int{0})
			t.BaseType = "Ns.Q"
			f.typen = append(f.typen, t)
			f.partner().Target = t.Name
		}, false},
		{"zweistufiger Basistyp", func(f *bezFall) {
			a, b := bezTyp("Ns.QBasis", []int{0}), bezTyp("Ns.QWurzel", []int{0})
			f.typen[0].BaseType = a.Name
			a.BaseType = b.Name
			f.typen = append(f.typen, a, b)
			f.partner().Target = b.Name
		}, true},
		{"Partner allein im gebundenen Kind", func(f *bezFall) {
			t := f.typen[1]
			t.BaseType = t.Name
			t.Name = "Ns.ZKind"
			f.typen[1].NavigationProperties = nil
			f.typen = append(f.typen, t)
			f.sets[1].EntityType = t.Name
		}, false},
		{"kein Rück-Binding", func(f *bezFall) { f.bindings = f.bindings[:1] }, true},
		{"zwei passende Rück-Bindings", func(f *bezFall) { f.bindings = append(f.bindings, f.bindings[1]) }, true},
		{"Rück-Binding fremd", func(f *bezFall) { f.bindings[1].Target = "Ns.C/Ziele" }, false},
		{"Rück-Binding leer", func(f *bezFall) { f.bindings[1].Target = "" }, false},
		{"Rück-Binding am Schluss leer", func(f *bezFall) { f.bindings[1].Target = "Ns.C/" }, false},
		{"Rück-Binding ohne Prefix", func(f *bezFall) { f.bindings[1].Target = "Quellen" }, true},
		{"Rück-Binding letzter Slash", func(f *bezFall) { f.bindings[1].Target = "Container/Weg/Quellen" }, true},
		{"zweites Rück-Binding fremd", func(f *bezFall) { b := f.bindings[1]; b.Target = "Fremd"; f.bindings = append(f.bindings, b) }, false},
		{"erstes Rück-Binding fremd", func(f *bezFall) { f.bindings = append(f.bindings, f.bindings[1]); f.bindings[1].Target = "Fremd" }, false},
		{"andere Pfade/ Sets", func(f *bezFall) {
			f.bindings = append(f.bindings, model.NavigationBinding{Set: "Ziele", Path: "Ns.Z/Rueck", Target: "Fremd"}, model.NavigationBinding{Set: "Andere", Path: "Rueck", Target: "Fremd"})
		}, true},
		{"Rück-Partner fehlt", func(f *bezFall) { f.partner().Partner = "" }, true},
		{"Rück-Partner anders", func(f *bezFall) { f.partner().Partner = "Fremd/Pfad" }, true},
		{"Rück-Partner gleich", func(f *bezFall) { f.partner().Partner = "N" }, true},
	} {
		t.Run(f.name, func(t *testing.T) { welt := bezEinfach(true); f.a(&welt); bezPruefe(t, welt, f.ok) })
	}
	for i := range bezNamensformen("Rueck") {
		for _, a := range []func(*bezFall){
			func(f *bezFall) { f.n().Partner = bezNamensformen("Rueck")[i] },
			func(f *bezFall) { f.partner().Target = bezNamensformen("Ns.Q")[i] },
			func(f *bezFall) { f.bindings[1].Target = "Ns.C/" + bezNamensformen("Quellen")[i] },
		} {
			f := bezEinfach(true)
			a(&f)
			bezPruefe(t, f, false)
		}
		for _, a := range []func(*model.NavigationBinding){
			func(b *model.NavigationBinding) { b.Set = bezNamensformen("Ziele")[i] },
			func(b *model.NavigationBinding) { b.Path = bezNamensformen("Rueck")[i] },
		} {
			f := bezEinfach(true)
			fremd := f.bindings[1]
			fremd.Target = "Fremd"
			a(&fremd)
			f.bindings = append(f.bindings, fremd)
			bezPruefe(t, f, true)
		}
	}

}

// A10: jede Partner-Binding-Stelle und jeder Zwischenraum fremder
// Selektoren; eine einzige widersprechende passende Bindung genügt.
func TestBeziehungenPartnerBindingPositionen(t *testing.T) {
	for n := 0; n <= 32; n++ {
		f := bezEinfach(true)
		vor, passend := f.bindings[0], f.bindings[1]
		for vorPos := 0; vorPos <= n; vorPos++ {
			liste := make([]model.NavigationBinding, n)
			for i := range liste {
				liste[i] = passend
			}
			liste = slices.Insert(liste, vorPos, vor)
			f.bindings = liste
			bezPruefe(t, f, true)
			for i := range liste {
				if i == vorPos {
					continue
				}
				f.bindings = slices.Clone(liste)
				f.bindings[i].Target = "Fremd"
				bezPruefe(t, f, false)
			}
			for i := 0; i <= n+1; i++ {
				for _, b := range []model.NavigationBinding{
					{Set: "Anderes", Path: passend.Path, Target: "Fremd"},
					{Set: passend.Set, Path: "Anderes", Target: "Fremd"},
					{Set: "Anderes", Path: "Anderes", Target: "Fremd"},
				} {
					f.bindings = slices.Insert(slices.Clone(liste), i, b)
					bezPruefe(t, f, true)
				}
			}
		}
	}
}

// bezMehrfach erzeugt 33 gültige Namen und vier verschiedene fachlich
// untaugliche Navigationen. Der Knoten wird je Position unabhängig gebildet.
func bezMehrfach() (model.ServiceModel, []string, []string) {
	f := bezEinfach(false)
	original := *f.n()
	var namen []string
	f.typen[0].NavigationProperties = nil
	f.bindings = nil
	for i := range 33 {
		n := original
		n.Name = fmt.Sprint("N", i)
		namen = append(namen, n.Name)
		f.typen[0].NavigationProperties = append(f.typen[0].NavigationProperties, n)
		f.bindings = append(f.bindings, model.NavigationBinding{Set: "Quellen", Path: n.Name, Target: "Ziele"})
	}
	fehler := []string{"OhneBinding", "OhneBedingung", "OhnePartner", "FalscherTyp"}
	for i, name := range fehler {
		n := original
		n.Name = name
		switch i {
		case 1:
			n.Bedingungen = nil
		case 2:
			n.Collection = true
		case 3:
			n.Bedingungen = []model.Referenzbedingung{{Property: "Fremd", ReferencedProperty: "ZK0"}}
		}
		f.typen[0].NavigationProperties = append(f.typen[0].NavigationProperties, n)
		if i != 0 {
			f.bindings = append(f.bindings, model.NavigationBinding{Set: "Quellen", Path: name, Target: "Ziele"})
		}
	}
	return f.modell(), namen, fehler
}

func bezProgrammfehler(t *testing.T, m model.ServiceModel, set string, o *model.ExpandOption) {
	t.Helper()
	got, err := model.Beziehungen(m, set, o)
	var e *model.ExpandFehler
	if got != nil || !errors.Is(err, model.ErrUngueltig) || errors.As(err, &e) {
		t.Fatalf("Programmfehler %v / %v", got, err)
	}
}

// A11: alle Listenlängen und Einzelpositionen sowie beide Ordnungen aller
// Positionspaare. Programmfehler haben Vorrang über die ganze Liste.
func TestBeziehungenFehler(t *testing.T) {
	m, namen, fehler := bezMehrfach()
	for n := 1; n <= 32; n++ {
		gueltig := namen[:n]
		for _, folge := range bezOrdnungen(n) {
			var names []string
			for _, i := range folge {
				names = append(names, gueltig[i])
			}
			o := bezKnoten(names...)
			got, err := model.Beziehungen(m, "Quellen", o)
			var want []model.Beziehung
			for _, name := range names {
				want = append(want, model.Beziehung{Name: name, ZielSet: "Ziele", Paare: []model.BeziehungsPaar{{Quelle: "QF0", Ziel: "ZK0"}}})
			}
			if err != nil || !reflect.DeepEqual(got, want) || !reflect.DeepEqual(o, bezKnoten(names...)) {
				t.Fatalf("Reihenfolge %v: %v / %v", names, got, err)
			}
		}
		for i := range n {
			for _, f := range fehler {
				bad := slices.Clone(gueltig)
				bad[i] = f
				got, err := model.Beziehungen(m, "Quellen", bezKnoten(bad...))
				bezFehler(t, got, err)
			}
			for _, p := range []string{"", "*", "Fremd", "QK0"} {
				bad := slices.Clone(gueltig)
				bad[i] = p
				bezProgrammfehler(t, m, "Quellen", bezKnoten(bad...))
			}
			for j := i + 1; j < n; j++ {
				for _, paar := range [][2]int{{i, j}, {j, i}} {
					bad := slices.Clone(gueltig)
					bad[paar[0]], bad[paar[1]] = fehler[0], fehler[1]
					got, err := model.Beziehungen(m, "Quellen", bezKnoten(bad...))
					bezFehler(t, got, err)
					for _, f := range fehler {
						for _, p := range []string{"", "*", "Fremd", "QK0", f} {
							bad := slices.Clone(gueltig)
							bad[paar[0]], bad[paar[1]] = f, p
							bezProgrammfehler(t, m, "Quellen", bezKnoten(bad...))
						}
					}
					bad = slices.Clone(gueltig)
					bad[paar[1]] = bad[paar[0]]
					bezProgrammfehler(t, m, "Quellen", bezKnoten(bad...))
				}
				// Eine Wiederholung an zwei anderen Stellen hat unabhängig vom
				// Rang des fachlichen Fehlers Vorrang.
				for k := j + 1; k < n; k++ {
					for _, p := range [][3]int{{i, j, k}, {j, i, k}, {k, i, j}} {
						bad := slices.Clone(gueltig)
						bad[p[0]] = fehler[0]
						bad[p[2]] = bad[p[1]]
						bezProgrammfehler(t, m, "Quellen", bezKnoten(bad...))
					}
				}
			}
		}
	}
	// Das direkte Modell kennt keine HTTP-Listengrenze (SPEC-263 Nr. 6).
	got, err := model.Beziehungen(m, "Quellen", bezKnoten(namen...))
	if err != nil || len(got) != 33 || got[32].Name != namen[32] {
		t.Fatalf("Direkter Knoten: %v / %v", got, err)
	}
	bad := slices.Clone(namen)
	bad[0], bad[32] = fehler[0], "Fremd"
	bezProgrammfehler(t, m, "Quellen", bezKnoten(bad...))
	for _, o := range []*model.ExpandOption{nil, {}, bezKnoten(fehler[0])} {
		for _, set := range []string{"", "quellen", "Fremd"} {
			bezProgrammfehler(t, m, set, o)
		}
		f := bezEinfach(false)
		f.sets[0].EntityType = "Fremd"
		bezProgrammfehler(t, f.modell(), "Quellen", o)
	}
	for i, name := range bezNamensformen("Quellen") {
		bezProgrammfehler(t, m, name, bezKnoten(namen[0]))
		f := bezEinfach(false)
		f.sets[0].EntityType = bezNamensformen("Ns.Q")[i]
		bezProgrammfehler(t, f.modell(), "Quellen", bezKnoten("N"))
	}

	bezProgrammfehler(t, m, "Quellen", nil)
	bezProgrammfehler(t, m, "Quellen", &model.ExpandOption{})
	// Byteverschiedene Namen dürfen gleichzeitig wirksam sein und tragen
	// unterschiedliche Beziehungen, auch in der anderen URL-Reihenfolge.
	for _, nameVariante := range bezNamensformen("N") {
		f := bezEinfach(false)
		klein := *f.n()
		klein.Name = nameVariante
		klein.Bedingungen = []model.Referenzbedingung{{Property: "QK0", ReferencedProperty: "ZK0"}}
		f.typen[0].NavigationProperties = append(f.typen[0].NavigationProperties, klein)
		f.bindings = append(f.bindings, model.NavigationBinding{Set: "Quellen", Path: nameVariante, Target: "Ziele"})
		for _, folge := range [][]string{{"N", nameVariante}, {nameVariante, "N"}} {
			var want []model.Beziehung
			for _, name := range folge {
				quelle := "QF0"
				if name == nameVariante {
					quelle = "QK0"
				}
				want = append(want, model.Beziehung{Name: name, ZielSet: "Ziele", Paare: []model.BeziehungsPaar{{Quelle: quelle, Ziel: "ZK0"}}})
			}
			got, err := model.Beziehungen(f.modell(), "Quellen", bezKnoten(folge...))
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("Byteverschiedene Namen %v: %v / %v", folge, got, err)
			}
		}
	}

	f := bezEinfach(false)
	f.typen[0].Open = true
	bezProgrammfehler(t, f.modell(), "Quellen", bezKnoten("Fremd"))
	f.typen[0].Open = false
	tief := f.typen[0]
	tief.Name = "Ns.Nachfolger"
	tief.BaseType = "Ns.Q"
	tief.NavigationProperties = append(slices.Clone(tief.NavigationProperties), model.NavigationProperty{Name: "NurKind", Target: "Ns.Z"})
	f.typen = append(f.typen, tief)
	bezProgrammfehler(t, f.modell(), "Quellen", bezKnoten("NurKind"))
}

// A11: unabhängig vom vorherigen Ergebnis können Zielset und Kardinalität
// je Navigation wechseln. Quellen und zwei getrennte Zielsets unterscheiden
// auch einen Selbstbezug von zwei Bindings auf denselben Zieltyp.
type bezErgebnisform struct {
	ziel     int
	sammlung bool
}

func bezGemischterKnoten(n, pos int, grund, abweichung bezErgebnisform) (model.ServiceModel, *model.ExpandOption, []model.Beziehung) {
	f := bezEinfach(false)
	f.sets = append(f.sets, model.EntitySet{Name: "Weitere", EntityType: "Ns.Z"})
	f.typen[0].NavigationProperties = []model.NavigationProperty{{Name: "RueckSelbst", Target: "Ns.Q", Bedingungen: []model.Referenzbedingung{{Property: "QF0", ReferencedProperty: "QK0"}}}}
	f.typen[1].NavigationProperties[0].Bedingungen = []model.Referenzbedingung{{Property: "ZF0", ReferencedProperty: "QK0"}}
	f.bindings = nil
	var namen []string
	var want []model.Beziehung
	for i := range n {
		form := grund
		if i == pos {
			form = abweichung
		}
		name := fmt.Sprint("N", i)
		set := f.sets[form.ziel]
		key, fremd, partner := "ZK0", "ZF0", "Rueck"
		if form.ziel == 0 {
			key, fremd, partner = "QK0", "QF0", "RueckSelbst"
		}
		obj := model.NavigationProperty{Name: name, Target: set.EntityType, Collection: form.sammlung}
		paar := model.BeziehungsPaar{Quelle: "QF0", Ziel: key}
		if form.sammlung {
			obj.Partner = partner
			paar = model.BeziehungsPaar{Quelle: "QK0", Ziel: fremd}
		} else {
			obj.Bedingungen = []model.Referenzbedingung{{Property: "QF0", ReferencedProperty: key}}
		}
		f.typen[0].NavigationProperties = append(f.typen[0].NavigationProperties, obj)
		f.bindings = append(f.bindings, model.NavigationBinding{Set: "Quellen", Path: name, Target: set.Name})
		namen = append(namen, name)
		want = append(want, model.Beziehung{Name: name, ZielSet: set.Name, Sammlung: form.sammlung, Paare: []model.BeziehungsPaar{paar}})
	}
	return f.modell(), bezKnoten(namen...), want
}

func TestBeziehungenGemischteErgebnisfelder(t *testing.T) {
	var formen []bezErgebnisform
	for ziel := range 3 {
		for _, sammlung := range []bool{false, true} {
			formen = append(formen, bezErgebnisform{ziel, sammlung})
		}
	}
	for n := 1; n <= 33; n++ {
		for pos := range n {
			for _, grund := range formen {
				for _, abweichung := range formen {
					m, o, want := bezGemischterKnoten(n, pos, grund, abweichung)
					got, err := model.Beziehungen(m, "Quellen", o)
					if err != nil || !reflect.DeepEqual(got, want) {
						t.Fatalf("n=%d pos=%d %v/%v: %v / %v, erwartet %v", n, pos, grund, abweichung, got, err, want)
					}
				}
			}
		}
	}
}

// bezPaarlistenForm erzeugt einen eigenen Zieltyp und eine eigene Paarliste
// pro Form. Die Schlüssel- und Bedingungsreihenfolgen sind unabhängig.
func bezPaarlistenForm(q *model.EntityType, gruppe, laenge int, sammlung bool) (model.EntityType, model.NavigationProperty, model.Beziehung) {
	praefix := fmt.Sprint("Z", gruppe)
	z := bezRollenTyp(bezTyp("Ns."+praefix, bezNamen(laenge)), praefix)
	nav := model.NavigationProperty{Target: z.Name, Collection: sammlung}
	want := model.Beziehung{ZielSet: praefix, Sammlung: sammlung}
	ordnung := bezNamen(laenge)
	slices.Reverse(ordnung)
	if gruppe == 0 {
		ordnung = append(ordnung[1:], ordnung[0])
	}
	var bedingungen []model.Referenzbedingung
	edm := bezEDMTypen()
	for _, i := range ordnung {
		quelle, ziel := fmt.Sprint("Q", gruppe, "F", i), fmt.Sprint(praefix, "K", i)
		if sammlung {
			quelle, ziel = fmt.Sprint("QK", i), fmt.Sprint(praefix, "F", i)
			bedingungen = append(bedingungen, model.Referenzbedingung{Property: ziel, ReferencedProperty: quelle})
		} else {
			q.Properties = append(q.Properties, model.Property{Name: quelle, EdmType: edm[i%len(edm)]})
			bedingungen = append(bedingungen, model.Referenzbedingung{Property: quelle, ReferencedProperty: ziel})
		}
		want.Paare = append(want.Paare, model.BeziehungsPaar{Quelle: quelle, Ziel: ziel})
	}
	if sammlung {
		z.Keys = z.Keys[:1]
		nav.Partner = "Rueck"
		z.NavigationProperties = []model.NavigationProperty{{Name: nav.Partner, Target: q.Name, Bedingungen: bedingungen}}
	} else {
		nav.Bedingungen = bedingungen
	}
	return z, nav, want
}

func bezVerschiedenePaarlisten(sammlungen [2]bool, laengen [2]int, n, pos int) (model.ServiceModel, *model.ExpandOption, []model.Beziehung) {
	schluessel := 1
	for i, sammlung := range sammlungen {
		if sammlung {
			schluessel = laengen[i]
		}
	}
	q := bezRollenTyp(bezTyp("Ns.Q", bezNamen(schluessel)), "Q")
	var z [2]model.EntityType
	var navs [2]model.NavigationProperty
	var erwartet [2]model.Beziehung
	for i := range sammlungen {
		z[i], navs[i], erwartet[i] = bezPaarlistenForm(&q, i, laengen[i], sammlungen[i])
	}
	sets := []model.EntitySet{{Name: "Quellen", EntityType: q.Name}, {Name: "Z0", EntityType: z[0].Name}, {Name: "Z1", EntityType: z[1].Name}}
	var bindings []model.NavigationBinding
	var namen []string
	var want []model.Beziehung
	for i := range n {
		gruppe := 0
		if i == pos {
			gruppe = 1
		}
		nav, b := navs[gruppe], erwartet[gruppe]
		nav.Name = fmt.Sprint("N", i)
		b.Name = nav.Name
		q.NavigationProperties = append(q.NavigationProperties, nav)
		bindings = append(bindings, model.NavigationBinding{Set: "Quellen", Path: nav.Name, Target: b.ZielSet})
		namen = append(namen, nav.Name)
		want = append(want, b)
	}
	q.NavigationProperties = append(q.NavigationProperties, model.NavigationProperty{Name: "Untauglich", Target: z[0].Name})
	return model.NeuesServiceModel("4.0", nil, []model.EntityType{q, z[0], z[1]}, sets, bindings), bezKnoten(namen...), want
}

func bezPruefePaarlisten(t *testing.T, sammlungen [2]bool, laengen [2]int, n, pos int) {
	t.Helper()
	m, o, want := bezVerschiedenePaarlisten(sammlungen, laengen, n, pos)
	got, err := model.Beziehungen(m, "Quellen", o)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("Kardinalität %v, Paarlängen %v, n=%d pos=%d: %v / %v, erwartet %v", sammlungen, laengen, n, pos, got, err, want)
	}
}

// A11: Jede Paarliste hat ihre eigene Länge. Zwei Collections desselben
// Knotens benötigen beide die Schlüssel von T und damit dieselbe Länge.
func TestBeziehungenVerschiedenePaarlisten(t *testing.T) {
	for _, sammlungen := range [][2]bool{{false, false}, {false, true}, {true, false}} {
		for erste := 1; erste <= 32; erste++ {
			for zweite := 1; zweite <= 32; zweite++ {
				if erste != zweite {
					bezPruefePaarlisten(t, sammlungen, [2]int{erste, zweite}, 2, 1)
				}
			}
		}
		for _, laengen := range [][2]int{{2, 3}, {3, 2}} {
			for n := 3; n <= 33; n++ {
				for pos := range n {
					bezPruefePaarlisten(t, sammlungen, laengen, n, pos)
				}
			}
			bezPaarlistenFehler(t, sammlungen, laengen)
		}
	}
}

func bezPaarlistenFehler(t *testing.T, sammlungen [2]bool, laengen [2]int) {
	t.Helper()
	m, _, _ := bezVerschiedenePaarlisten(sammlungen, laengen, 2, 1)
	for pos := range 3 {
		namen := slices.Insert([]string{"N0", "N1"}, pos, "Untauglich")
		got, err := model.Beziehungen(m, "Quellen", bezKnoten(namen...))
		bezFehler(t, got, err)
		for programm := range 4 {
			bezProgrammfehler(t, m, "Quellen", bezKnoten(slices.Insert(slices.Clone(namen), programm, "Fremd")...))
		}
	}
}

// bezGleicheNavigationen macht alle Paarwerte gleich, hält aber die
// einzelnen Ergebnisnamen und Bindings unterscheidbar.
func bezGleicheNavigationen(f bezFall, anzahl int) (bezFall, *model.ExpandOption, []model.Beziehung) {
	original := *f.n()
	var namen []string
	var want []model.Beziehung
	for i := range anzahl {
		name := fmt.Sprint("N", i)
		if i == 0 {
			f.n().Name = name
			f.bindings[0].Path = name
		} else {
			obj := original
			obj.Name = name
			f.typen[0].NavigationProperties = append(f.typen[0].NavigationProperties, obj)
			b := f.bindings[0]
			b.Path = name
			f.bindings = append(f.bindings, b)
		}
		namen = append(namen, name)
		want = append(want, model.Beziehung{Name: name, ZielSet: f.zielset, Sammlung: f.sammlung, Paare: slices.Clone(f.paare)})
	}
	return f, bezKnoten(namen...), want
}

// Markiert jede Ergebnis- und Paarstelle mit ihrem eigenen Wert. Dadurch
// ist auch eine teilüberlappende Paarliste unmittelbar unterscheidbar.
func bezMarkiereErgebnis(out []model.Beziehung, aufruf int) {
	for i := range out {
		kennung := strconv.Itoa(aufruf) + "_" + strconv.Itoa(i)
		out[i].Name = "N" + kennung
		out[i].ZielSet = "S" + kennung
		out[i].Sammlung = !out[i].Sammlung
		for j := range out[i].Paare {
			stelle := kennung + "_" + strconv.Itoa(j)
			out[i].Paare[j] = model.BeziehungsPaar{Quelle: "Q" + stelle, Ziel: "Z" + stelle}
		}
	}
}

// A12: alle Paarstellen in jedem Ergebnis gehören dem Aufrufer, auch wenn
// die Paarwerte zuvor gleich waren und Aufrufe dieselben Argumente teilen.
func TestBeziehungenEigentumGleicherPaare(t *testing.T) {
	for _, sammlung := range []bool{false, true} {
		for paare := 1; paare <= 32; paare++ {
			for anzahl := 1; anzahl <= 33; anzahl++ {
				bezPruefeEigentum(t, sammlung, bezForm{}, paare, anzahl)
			}
		}
		for _, form := range bezFormen(sammlung)[1:] {
			for _, paare := range []int{1, 32} {
				for _, anzahl := range []int{1, 33} {
					bezPruefeEigentum(t, sammlung, form, paare, anzahl)
				}
			}
		}
	}
}

func bezPruefeEigentum(t *testing.T, sammlung bool, form bezForm, paare, anzahl int) {
	t.Helper()
	id := bezNamen(paare)
	f, o, want := bezGleicheNavigationen(bezWelt(sammlung, form, id, id), anzahl)
	bezEigentum(t, f, o, want)
}

func bezEigentum(t *testing.T, f bezFall, o *model.ExpandOption, want []model.Beziehung) {
	t.Helper()
	m := f.modell()
	andereO := &model.ExpandOption{Elemente: slices.Clone(o.Elemente)}
	andereM := f.modell()
	var ergebnisse, erwartet [][]model.Beziehung
	for _, arg := range []struct {
		m model.ServiceModel
		o *model.ExpandOption
	}{{m, o}, {m, o}, {m, andereO}, {andereM, o}, {andereM, andereO}} {
		got, err := model.Beziehungen(arg.m, "Quellen", arg.o)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("Gleiche Ausgangspaare %v / %v, erwartet %v", got, err, want)
		}
		ergebnisse = append(ergebnisse, got)
		kopie := slices.Clone(want)
		for i := range kopie {
			kopie[i].Paare = slices.Clone(want[i].Paare)
		}
		erwartet = append(erwartet, kopie)
	}
	for i, got := range ergebnisse {
		bezMarkiereErgebnis(got, i)
		bezMarkiereErgebnis(erwartet[i], i)
		if !reflect.DeepEqual(ergebnisse, erwartet) {
			t.Fatalf("Eigentum bei %d Paaren, %d Beziehungen, Aufruf %d: %v, erwartet %v", len(f.paare), len(want), i, ergebnisse, erwartet)
		}
	}
}

// Gleiche Paarwerte sind auch bei verschiedenen Setnamen und Kardinalitäten
// möglich. Die wirksamen Schlüssel des Selbstbezugs liefern beide Richtungen.
func TestBeziehungenEigentumGemischterPaare(t *testing.T) {
	formen := []bezErgebnisform{{0, false}, {0, true}, {1, false}, {1, true}}
	for paare := 1; paare <= 32; paare++ {
		maxAnzahl := 2
		if paare == 1 {
			maxAnzahl = 33
		}
		for anzahl := 2; anzahl <= maxAnzahl; anzahl++ {
			for pos := range anzahl {
				for _, grund := range formen {
					for _, abweichung := range formen {
						bezEigentumGemischt(t, paare, anzahl, pos, grund, abweichung)
					}
				}
			}
		}
	}
}

func bezEigentumGemischt(t *testing.T, paare, anzahl, pos int, grund, abweichung bezErgebnisform) {
	t.Helper()
	id := bezNamen(paare)
	f := bezWelt(false, bezForm{selbst: true}, id, id)
	var bedingungen []model.Referenzbedingung
	for i := range paare {
		key := fmt.Sprint("QK", i)
		bedingungen = append(bedingungen, model.Referenzbedingung{Property: key, ReferencedProperty: key})
		f.paare[i] = model.BeziehungsPaar{Quelle: key, Ziel: key}
	}
	f.n().Bedingungen, f.partner().Bedingungen = bedingungen, bedingungen
	f.sets = append(f.sets, model.EntitySet{Name: "Weitere", EntityType: "Ns.Q"})
	f, o, want := bezGleicheNavigationen(f, anzahl)
	for i := range want {
		form := grund
		if i == pos {
			form = abweichung
		}
		stelle := i
		if i > 0 {
			stelle++
		} // Rück-Partner bleibt zwischen erster und weiterer Navigation.
		obj := &f.typen[0].NavigationProperties[stelle]
		obj.Collection = form.sammlung
		if form.sammlung {
			obj.Partner = "Rueck"
		}
		set := f.sets[form.ziel].Name
		f.bindings[i].Target = set
		want[i].ZielSet, want[i].Sammlung = set, form.sammlung
	}
	bezEigentum(t, f, o, want)
}

// A12: spätere Aufrufe und Änderungen am Ergebnis lassen frühere Paarlisten
// und die Modell-/Knotenwerte unverändert.
func TestBeziehungenEigenstaendig(t *testing.T) {
	for _, sammlung := range []bool{false, true} {
		f := bezWelt(sammlung, bezForm{}, []int{0, 1}, []int{1, 0})
		m := f.modell()
		o := bezKnoten("N")
		erste, err := model.Beziehungen(m, "Quellen", o)
		if err != nil {
			t.Fatal(err)
		}
		g := bezEinfach(!sammlung)
		andere, err := model.Beziehungen(g.modell(), "Quellen", o)
		if err != nil || !reflect.DeepEqual(erste, f.want()) || !reflect.DeepEqual(andere, g.want()) {
			t.Fatalf("Ergebnisse %v / %v / %v", erste, andere, err)
		}
		andere[0].Paare[0].Quelle = "Fremd"
		erneut, err := model.Beziehungen(m, "Quellen", o)
		if err != nil || !reflect.DeepEqual(erste, f.want()) || !reflect.DeepEqual(erneut, f.want()) || !reflect.DeepEqual(o, bezKnoten("N")) || !reflect.DeepEqual(m.EntityTypes(), f.modell().EntityTypes()) {
			t.Fatalf("Ergebnis oder Argument verändert: %v / %v", erste, erneut)
		}
	}
}

type bezArgumentfall struct {
	name, set string
	namen     []string
	nilKnoten bool
	anpassen  func(*bezFall)
	fehler    error
}

func bezArgumentformen() []bezArgumentfall {
	return []bezArgumentfall{
		{"Erfolg", "Quellen", []string{"N"}, false, nil, nil},
		{"fachlich", "Quellen", []string{"N"}, false, func(f *bezFall) { (*f.bedingungen())[0].Property = "Fremd" }, model.ErrURLNichtUnterstuetzt},
		{"Set", "Fremd", []string{"N"}, false, nil, model.ErrUngueltig},
		{"Typ", "Quellen", []string{"N"}, false, func(f *bezFall) { f.sets[0].EntityType = "Fremd" }, model.ErrUngueltig},
		{"nil", "Quellen", nil, true, nil, model.ErrUngueltig},
		{"leer", "Quellen", nil, false, nil, model.ErrUngueltig},
		{"leerer Name", "Quellen", []string{"N", ""}, false, nil, model.ErrUngueltig},
		{"Stern", "Quellen", []string{"N", "*"}, false, nil, model.ErrUngueltig},
		{"fremder Name", "Quellen", []string{"N", "Fremd"}, false, nil, model.ErrUngueltig},
		{"strukturell", "Quellen", []string{"N", "QK0"}, false, nil, model.ErrUngueltig},
		{"doppelt", "Quellen", []string{"N", "N"}, false, nil, model.ErrUngueltig},
	}
}

func (fall bezArgumentfall) argumente(sammlung bool) (model.ServiceModel, *model.ExpandOption, []model.Beziehung) {
	f := bezEinfach(sammlung)
	if fall.anpassen != nil {
		fall.anpassen(&f)
	}
	m := model.NeuesServiceModel(f.version, []string{"Ns", "Andere"}, f.typen, f.sets, f.bindings)
	var o *model.ExpandOption
	if !fall.nilKnoten {
		o = bezKnoten(fall.namen...)
	}
	return m, o, f.want()
}

func bezErgebnisPasst(got, want []model.Beziehung, err, wantErr error) bool {
	switch wantErr {
	case nil:
		return err == nil && reflect.DeepEqual(got, want)
	case model.ErrURLNichtUnterstuetzt:
		return bezFehlerPasst(got, err)
	default:
		var e *model.ExpandFehler
		return got == nil && errors.Is(err, wantErr) && !errors.As(err, &e)
	}
}

// Alle Ergebniswege lassen die vom Aufrufer gehaltenen Argumente unverändert.
func TestBeziehungenArgumenteUnveraendert(t *testing.T) {
	for _, sammlung := range []bool{false, true} {
		for _, fall := range bezArgumentformen() {
			m, o, want := fall.argumente(sammlung)
			wantM, wantO, _ := fall.argumente(sammlung)
			got, err := model.Beziehungen(m, fall.set, o)
			if !bezErgebnisPasst(got, want, err, fall.fehler) {
				t.Fatalf("%t/%s: %v / %v", sammlung, fall.name, got, err)
			}
			if !reflect.DeepEqual(o, wantO) || !reflect.DeepEqual(m, wantM) {
				t.Fatalf("%t/%s: Knoten oder Modell verändert", sammlung, fall.name)
			}
		}
	}
}

// A12: getrennte und gemeinsame Modell-/Knotenargumente bilden eigene
// Aufrufwege. Die Fälle enthalten Erfolg und jeden Fehlerausgang.
func TestBeziehungenGemeinsameArgumente(t *testing.T) {
	for _, sammlung := range []bool{false, true} {
		for _, fall := range bezArgumentformen() {
			t.Run(fmt.Sprint(sammlung, "/", fall.name), func(t *testing.T) {
				bezGemeinsamPruefen(t, fall.set, fall.fehler, func() (model.ServiceModel, *model.ExpandOption, []model.Beziehung) {
					return fall.argumente(sammlung)
				})
			})
		}
		for n := 1; n <= 33; n++ {
			bezGemeinsamLaengenfall(t, sammlung, 1, n)
		}
		for n := 2; n <= 32; n++ {
			bezGemeinsamLaengenfall(t, sammlung, n, 1)
		}
		bezGemeinsamLaengenfall(t, sammlung, 32, 33)
	}
}

func bezGemeinsamLaengenfall(t *testing.T, sammlung bool, paare, anzahl int) {
	t.Helper()
	t.Run(fmt.Sprint(sammlung, "/Laengen/", paare, "/", anzahl), func(t *testing.T) {
		bezGemeinsamPruefen(t, "Quellen", nil, func() (model.ServiceModel, *model.ExpandOption, []model.Beziehung) {
			id := bezNamen(paare)
			f, o, want := bezGleicheNavigationen(bezWelt(sammlung, bezForm{}, id, id), anzahl)
			return f.modell(), o, want
		})
	})
}

type bezGemeinschaft struct {
	name           string
	modell, knoten bool
}

func bezGemeinsamPruefen(t *testing.T, set string, wantErr error, neu func() (model.ServiceModel, *model.ExpandOption, []model.Beziehung)) {
	t.Helper()
	for _, gemeinschaft := range []bezGemeinschaft{{"Modell", true, false}, {"Knoten", false, true}, {"Beide", true, true}} {
		t.Run(gemeinschaft.name, func(t *testing.T) {
			bezGemeinsamerLauf(t, set, wantErr, gemeinschaft, func(int) (model.ServiceModel, *model.ExpandOption, []model.Beziehung) { return neu() })
		})
	}
}

// A12: ein gemeinsames Modell mit unterschiedlichen Knoten sowie ein
// gemeinsamer Knoten mit unterschiedlichen Modellen halten eigene Ergebnisse.
func TestBeziehungenGemeinsameVerschiedeneWerte(t *testing.T) {
	for n := 1; n <= 33; n++ {
		t.Run(fmt.Sprint("Knoten/", n), func(t *testing.T) {
			bezGemeinsamerLauf(t, "Quellen", nil, bezGemeinschaft{knoten: true}, func(i int) (model.ServiceModel, *model.ExpandOption, []model.Beziehung) {
				return bezGemischterKnoten(n, i%n, bezErgebnisform{i % 3, i%2 == 0}, bezErgebnisform{(i + 1) % 3, i%2 != 0})
			})
		})
		if n == 1 {
			continue
		}
		for _, sammlung := range []bool{false, true} {
			t.Run(fmt.Sprint("Modell/", sammlung, "/", n), func(t *testing.T) {
				bezGemeinsamerLauf(t, "Quellen", nil, bezGemeinschaft{modell: true}, func(i int) (model.ServiceModel, *model.ExpandOption, []model.Beziehung) {
					f, o, want := bezGleicheNavigationen(bezEinfach(sammlung), n)
					if i%2 != 0 {
						slices.Reverse(o.Elemente)
						slices.Reverse(want)
					}
					return f.modell(), o, want
				})
			})
		}
	}
}

func bezGemeinsamerLauf(t *testing.T, set string, wantErr error, gemeinschaft bezGemeinschaft, neu func(int) (model.ServiceModel, *model.ExpandOption, []model.Beziehung)) {
	t.Helper()
	m, o, _ := neu(0)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := range 8 {
		modell, knoten, want := neu(i)
		if gemeinschaft.modell {
			modell = m
		}
		if gemeinschaft.knoten {
			knoten = o
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for range 16 {
				got, err := model.Beziehungen(modell, set, knoten)
				if !bezErgebnisPasst(got, want, err, wantErr) {
					t.Errorf("Gemeinsame Argumente: %v / %v, erwartet %v / %v", got, err, want, wantErr)
				}
			}
		}()
	}
	close(start)
	wg.Wait()
	wantM, wantO, _ := neu(0)
	if !reflect.DeepEqual(m, wantM) || !reflect.DeepEqual(o, wantO) {
		t.Fatal("Gemeinsame Argumente verändert")
	}
}

func TestBeziehungenParallel(t *testing.T) {
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := range 8 {
		f := bezWelt(i%2 == 0, bezForm{}, bezNamen(i+1), bezNamen(i+1))
		m := f.modell()
		o := bezKnoten("N")
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for range 16 {
				got, err := model.Beziehungen(m, "Quellen", o)
				if err != nil || !reflect.DeepEqual(got, f.want()) {
					t.Errorf("Paralleler Aufruf %d: %v / %v", i, got, err)
				}
			}
		}()
	}
	close(start)
	wg.Wait()
}
