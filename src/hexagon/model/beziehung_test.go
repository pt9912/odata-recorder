package model_test

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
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
func (f *bezFall) n() *model.NavigationProperty       { return &f.typen[0].NavigationProperties[0] }
func (f *bezFall) partner() *model.NavigationProperty { return &f.typen[1].NavigationProperties[0] }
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

func bezFehler(t *testing.T, got []model.Beziehung, err error) {
	t.Helper()
	var e *model.ExpandFehler
	if got != nil || !errors.As(err, &e) || e.Ursache != model.ExpandNavigationNichtUnterstuetzt || e.Code() != model.CodeE6001 ||
		!errors.Is(err, model.ErrURLNichtUnterstuetzt) || errors.Is(err, model.ErrUngueltig) || errors.Is(err, model.ErrURLUngueltig) ||
		err.Error() != "ODR-E6001: Expand nicht unterstützt: navigation_nicht_unterstuetzt" {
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
		for _, selbst := range []bool{false, true} {
			for _, abgeleitet := range []bool{false, true} {
				basen := []bool{false}
				if sammlung {
					basen = append(basen, true)
				}
				for _, basis := range basen {
					form := bezForm{selbst, abgeleitet, basis}
					for i, folge := range ordnungen {
						bezPruefe(t, bezWelt(sammlung, form, folge, id), true)
						if i > 0 {
							bezPruefe(t, bezWelt(sammlung, form, id, folge), true)
						}
					}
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

// Alle Ergebniswege lassen die vom Aufrufer gehaltenen Argumente unverändert.
func TestBeziehungenArgumenteUnveraendert(t *testing.T) {
	for _, sammlung := range []bool{false, true} {
		for _, fall := range []struct {
			name, set string
			namen     []string
			nilKnoten bool
			anpassen  func(*bezFall)
			fehler    error
		}{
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
		} {
			f := bezEinfach(sammlung)
			if fall.anpassen != nil {
				fall.anpassen(&f)
			}
			m := model.NeuesServiceModel(f.version, []string{"Ns", "Andere"}, f.typen, f.sets, f.bindings)
			wantM := model.NeuesServiceModel(f.version, []string{"Ns", "Andere"}, f.typen, f.sets, f.bindings)
			var o, wantO *model.ExpandOption
			if !fall.nilKnoten {
				o, wantO = bezKnoten(fall.namen...), bezKnoten(fall.namen...)
			}
			got, err := model.Beziehungen(m, fall.set, o)
			if !errors.Is(err, fall.fehler) || fall.fehler == nil && !reflect.DeepEqual(got, f.want()) || fall.fehler != nil && got != nil {
				t.Fatalf("%t/%s: %v / %v", sammlung, fall.name, got, err)
			}
			if !reflect.DeepEqual(o, wantO) || !reflect.DeepEqual(m, wantM) {
				t.Fatalf("%t/%s: Knoten oder Modell verändert", sammlung, fall.name)
			}
		}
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
