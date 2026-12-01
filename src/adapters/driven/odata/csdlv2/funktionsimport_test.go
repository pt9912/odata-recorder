package csdlv2_test

import (
	"context"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/adapters/driven/odata/csdlv2"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// Die Namensräume von CSDL 1.0 bis 2.0 (SPEC-171 Nr. 3), als Literale des Tests.
const (
	fiEdm2006 = "http://schemas.microsoft.com/ado/2006/04/edm"
	fiEdm2007 = "http://schemas.microsoft.com/ado/2007/05/edm"
	fiEdm2008 = "http://schemas.microsoft.com/ado/2008/09/edm"
)

// fiStellen sind die Stellen eines Dokuments, an die ein Test Elemente setzt; ein leeres Feld setzt nichts.
type fiStellen struct {
	wurzel, dienste, schema, typ, assoziation, setKind, assocSet, container string
}

// fiDokument ist ein V2-Dokument mit zwei Entity-Typen, einer Association, einem Container mit zwei Sets und einer
// AssociationSet; edm ist der Namensraum des Schemas, s trägt die zusätzlichen Elemente.
func fiDokument(edm string, s fiStellen) string {
	return `<edmx:Edmx Version="1.0" xmlns:edmx="http://schemas.microsoft.com/ado/2007/06/edmx"` +
		` xmlns:m="http://schemas.microsoft.com/ado/2007/08/dataservices/metadata">` + s.wurzel +
		`<edmx:DataServices m:DataServiceVersion="2.0">` + s.dienste +
		`<Schema Namespace="Ns" xmlns="` + edm + `">` + s.schema +
		`<EntityType Name="Ding"><Key><PropertyRef Name="Id"/></Key><Property Name="Id" Type="Edm.Int32" Nullable="false"/>` +
		`<NavigationProperty Name="Teile" Relationship="Ns.A" FromRole="Von" ToRole="Nach"/>` + s.typ + `</EntityType>` +
		`<EntityType Name="Teil"><Key><PropertyRef Name="Id"/></Key><Property Name="Id" Type="Edm.Int32" Nullable="false"/></EntityType>` +
		`<Association Name="A"><End Type="Ns.Ding" Role="Von" Multiplicity="1"/><End Type="Ns.Teil" Role="Nach" Multiplicity="*"/>` +
		s.assoziation + `</Association>` +
		`<EntityContainer Name="C">` +
		`<EntitySet Name="Dinge" EntityType="Ns.Ding">` + s.setKind + `</EntitySet>` + s.container +
		`<EntitySet Name="Teile" EntityType="Ns.Teil"/>` +
		`<AssociationSet Name="AS" Association="Ns.A"><End Role="Von" EntitySet="Dinge"/><End Role="Nach" EntitySet="Teile"/>` +
		s.assocSet + `</AssociationSet>` +
		`</EntityContainer></Schema></edmx:DataServices></edmx:Edmx>`
}

func fiLies(t *testing.T, name, doc string) (model.ServiceModel, model.ValidierungsBericht) {
	t.Helper()
	m, b, err := csdlv2.New().ParseMetadata(context.Background(), strings.NewReader(doc), 1<<20)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return m, b
}

// TestFunktionsimportNamen hält Z1 (SPEC-171 Nr. 9): der Leser führt den Namen jedes FunctionImport des Containers in der
// Folge des Dokuments, vor, zwischen und hinter den Sets, mit und ohne m:HttpMethod, in jedem der drei Namensräume; der
// Namensraum des Elements muss nicht der des Schemas sein. Namensraum des Schemas 3 × Namensraum des Elements 3 = 9.
func TestFunktionsimportNamen(t *testing.T) {
	namensraeume := []string{fiEdm2006, fiEdm2007, fiEdm2008}
	n := 0
	for _, schema := range namensraeume {
		for _, element := range namensraeume {
			n++
			imp := func(name, mehr string) string {
				return `<FunctionImport xmlns="` + element + `" Name="` + name + `"` + mehr + `/>`
			}
			doc := fiDokument(schema, fiStellen{container: imp("Eins", ` m:HttpMethod="GET"`) + imp("Zwei", ``) +
				`<EntitySet Name="Mitte" EntityType="Ns.Teil"/>` + imp("Drei", ` m:HttpMethod="POST" ReturnType="Edm.String"`) +
				`<FunctionImport xmlns="` + element + `" Name="Vier"><Parameter Name="P" Type="Edm.Int32"/></FunctionImport>`})
			_, b := fiLies(t, schema+" "+element, doc)
			if soll := []string{"Eins", "Zwei", "Drei", "Vier"}; !slices.Equal(b.Funktionsimporte, soll) {
				t.Errorf("Schema %s, Element %s: Funktionsimporte %q, erwartet %q", schema, element, b.Funktionsimporte, soll)
			}
		}
	}
	if n != 9 {
		t.Errorf("%d Fälle, erwartet 9", n)
	}
}

// fiNichtGefuehrt ist je Element der Menge, die der Leser nicht führt, ein Fall; jedes nennt, wenn es einen Namen trägt, `X`.
func fiNichtGefuehrt() map[string]fiStellen {
	mit := func(kopf string) string { return `<` + kopf + `/>` }
	edm := func(el string) string { return `<` + el + ` xmlns="` + fiEdm2008 + `" Name="X"/>` }
	fremd := func(ns string) string { return `<FunctionImport xmlns="` + ns + `" Name="X"/>` }
	im := func(s string) fiStellen { return fiStellen{container: s} }
	return map[string]fiStellen{
		"ohne Name":                  im(mit(`FunctionImport ReturnType="Edm.String"`)),
		"leerer Name":                im(mit(`FunctionImport Name=""`)),
		"Name allein mit Namensraum": im(mit(`FunctionImport m:Name="X"`)),
		"Namensraum edmx":            im(fremd("http://schemas.microsoft.com/ado/2007/06/edmx")),
		"Namensraum CSDL 3.0":        im(fremd("http://schemas.microsoft.com/ado/2009/11/edm")),
		"Namensraum edm V4":          im(fremd("http://docs.oasis-open.org/odata/ns/edm")),
		"Namensraum fremd":           im(fremd("urn:fremd")),
		"ohne Namensraum":            im(fremd("")),
		"Kind der Wurzel":            {wurzel: edm("FunctionImport")},
		"Kind von DataServices":      {dienste: edm("FunctionImport")},
		"Kind von Schema":            {schema: mit(`FunctionImport Name="X"`)},
		"Kind von EntityType":        {typ: mit(`FunctionImport Name="X"`)},
		"Kind von Association":       {assoziation: mit(`FunctionImport Name="X"`)},
		"Kind von EntitySet":         {setKind: mit(`FunctionImport Name="X"`)},
		"Kind von AssociationSet":    {assocSet: mit(`FunctionImport Name="X"`)},
		"Enkel des Containers":       im(`<Documentation><FunctionImport Name="X"/></Documentation>`),
		"Kind eines FunctionImport":  im(`<FunctionImport><FunctionImport Name="X"/></FunctionImport>`),
		"anderes Kind Documentation": im(mit(`Documentation Name="X"`)),
		"anderes Kind Function":      im(mit(`Function Name="X"`)),
		"anderes Kind ActionImport":  im(mit(`ActionImport Name="X"`)),
		"anderes Kind Mehrzahl":      im(mit(`FunctionImports Name="X"`)),
		"anderes Kind klein":         im(mit(`functionImport Name="X"`)),
	}
}

// TestFunktionsimportNichtGefuehrt hält Z2 (SPEC-171 Nr. 9): je Element der Menge führt der Leser es nicht, neben einem
// geführten Zeugen; ohne Zeugen und ohne jedes Element ist das Feld leer.
func TestFunktionsimportNichtGefuehrt(t *testing.T) {
	faelle := fiNichtGefuehrt()
	for name, s := range faelle {
		_, allein := fiLies(t, name, fiDokument(fiEdm2008, s))
		if len(allein.Funktionsimporte) != 0 {
			t.Errorf("%s: Funktionsimporte %q, erwartet keine", name, allein.Funktionsimporte)
		}
		s.container += `<FunctionImport Name="Zeuge"/>`
		_, b := fiLies(t, name+" mit Zeuge", fiDokument(fiEdm2008, s))
		if !slices.Equal(b.Funktionsimporte, []string{"Zeuge"}) {
			t.Errorf("%s: Funktionsimporte %q, erwartet allein den Zeugen", name, b.Funktionsimporte)
		}
	}
	if len(faelle) != 22 {
		t.Errorf("%d Fälle, erwartet 22", len(faelle))
	}
	if _, b := fiLies(t, "ohne Element", fiDokument(fiEdm2008, fiStellen{})); len(b.Funktionsimporte) != 0 {
		t.Errorf("ohne Element: Funktionsimporte %q", b.Funktionsimporte)
	}
}

// TestFunktionsimportWirkungslos hält Z3 und die Zellen „doppelt oder gleich einem Set“ und „Wiederholung“ (SPEC-171 Nr. 9):
// ohne Namen, doppelt, gleich einem Set und in ungültiger Form bleibt das Dokument lesbar, das Modell ist das des Dokuments
// ohne Funktionsimporte, je Vorkommen steht ein Fund `konstrukt`, und der Name steht wie im Dokument im Feld.
func TestFunktionsimportWirkungslos(t *testing.T) {
	namen := []string{"", "Doppelt", "Doppelt", "Dinge", "a b", " ", "1x", "x.y", "dinge", strings.Repeat("x", 200)}
	container := `<FunctionImport/>`
	funde := []model.Fund{{Art: model.FundKonstrukt, Ort: "Ns.C", Name: "FunctionImport"}}
	var gefuehrt []string
	for _, n := range namen {
		container += `<FunctionImport Name="` + n + `"/>`
		ort := "Ns.C/" + n
		if n == "" {
			ort = "Ns.C"
		} else {
			gefuehrt = append(gefuehrt, n)
		}
		funde = append(funde, model.Fund{Art: model.FundKonstrukt, Ort: ort, Name: "FunctionImport"})
	}
	ohne, ohneBericht := fiLies(t, "ohne", fiDokument(fiEdm2008, fiStellen{}))
	if len(ohneBericht.Funde) != 0 || ohneBericht.Funde == nil || len(ohne.EntitySets()) != 2 {
		t.Fatalf("Dokument ohne Funktionsimporte: %d Funde, %d Sets", len(ohneBericht.Funde), len(ohne.EntitySets()))
	}
	doc := fiDokument(fiEdm2008, fiStellen{container: container})
	for lauf := range 2 {
		m, b := fiLies(t, "mit", doc)
		if !reflect.DeepEqual(m, ohne) {
			t.Errorf("Lauf %d: Modell %+v, erwartet %+v", lauf, m, ohne)
		}
		if !slices.Equal(b.Funde, funde) {
			t.Errorf("Lauf %d: Funde %v, erwartet %v", lauf, b.Funde, funde)
		}
		if !slices.Equal(b.Funktionsimporte, gefuehrt) {
			t.Errorf("Lauf %d: Funktionsimporte %q, erwartet %q", lauf, b.Funktionsimporte, gefuehrt)
		}
	}
	if len(funde) != 11 || len(gefuehrt) != 9 {
		t.Errorf("%d Funde und %d Namen, erwartet 11 und 9", len(funde), len(gefuehrt))
	}
}
