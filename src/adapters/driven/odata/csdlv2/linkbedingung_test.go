package csdlv2_test

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/adapters/driven/odata/csdlv2"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

func bedingungEDM() []string {
	return []string{
		"http://schemas.microsoft.com/ado/2006/04/edm",
		"http://schemas.microsoft.com/ado/2007/05/edm",
		"http://schemas.microsoft.com/ado/2008/09/edm",
	}
}

func bedingungDokument(ns, namen, assoziationen, weiteres string) string {
	return `<edmx:Edmx xmlns:edmx="http://schemas.microsoft.com/ado/2007/06/edmx" Version="1.0"><edmx:DataServices>` +
		`<Schema xmlns="` + ns + `" Namespace="Ns" Alias="A">` +
		`<EntityType Name="Basis"><Key><PropertyRef Name="Id"/></Key><Property Name="Id" Type="Edm.Int32"/>` + namen +
		`</EntityType><EntityType Name="Kind" BaseType="A.Basis"/><EntityType Name="Enkel" BaseType="Ns.Kind"/>` + assoziationen + weiteres +
		`</Schema></edmx:DataServices></edmx:Edmx>`
}

func bedingungNavigation(name, ref, von, nach string) string {
	return `<NavigationProperty Name="` + name + `" Relationship="` + ref + `" FromRole="` + von + `" ToRole="` + nach + `"/>`
}

func bedingungAssociation(name string, kinder [3]string, endKind string) string {
	return `<Association Name="` + name + `">` + kinder[0] +
		`<End Type="A.Basis" Role="F" Multiplicity="*">` + endKind + `</End>` + kinder[1] +
		`<End Type="Ns.Basis" Role="G" Multiplicity="0..1"/>` + kinder[2] + `</Association>`
}

func bedingungPruefe(t *testing.T, doc string, erwartet map[string]bool) model.ValidierungsBericht {
	t.Helper()
	m, bericht, err := csdlv2.New().ParseMetadata(context.Background(), strings.NewReader(doc), int64(len(doc)))
	if err != nil {
		t.Fatalf("Metadaten: %v", err)
	}
	if len(m.EntityTypes()) != 3 {
		t.Fatalf("Typen: %v", m.EntityTypes())
	}
	for _, name := range []string{"Ns.Basis", "Ns.Kind", "Ns.Enkel"} {
		typ, ok := m.EntityType(name)
		got := map[string]bool{}
		for _, nav := range typ.NavigationProperties {
			got[nav.Name] = nav.ReferenzbedingungDeklariert
			if nav.Partner != "" || len(nav.Bedingungen) != 0 {
				t.Errorf("%s/%s: V2-Referenzangaben vor der Referenzauswertung: %+v", name, nav.Name, nav)
			}
		}
		if !ok || !reflect.DeepEqual(got, erwartet) {
			t.Errorf("%s: %v, erwartet %v", name, got, erwartet)
		}
	}
	return bericht
}

func TestLinkbedingungDeklaration(t *testing.T) {
	nav := bedingungNavigation("N", "Ns.R", "F", "G")
	for _, ns := range bedingungEDM() {
		for _, kindNS := range append(append([]string{}, bedingungEDM()...), "urn:fremd", "", "http://schemas.microsoft.com/ado/2007/06/edmx", "http://schemas.microsoft.com/ado/2009/11/edm", "http://docs.oasis-open.org/odata/ns/edm") {
			for i := range 3 {
				for _, inhalt := range []string{"", `<Principal Role="F"/><Dependent Role="G"/>`, `<Principal Role="fremd"/>`} {
					t.Run(fmt.Sprintf("%s/%s/%d/%s", ns, kindNS, i, inhalt), func(t *testing.T) {
						element := `<ReferentialConstraint xmlns="` + kindNS + `">` + inhalt + `</ReferentialConstraint>`
						kinder := [3]string{}
						kinder[i] = element
						deklaration := false
						fund := model.Fund{Art: model.FundErweiterung, Ort: "Ns.R", Name: "{" + kindNS + "}ReferentialConstraint"}
						for _, edm := range bedingungEDM() {
							if kindNS == edm {
								deklaration = true
								fund = model.Fund{Art: model.FundKonstrukt, Ort: "Ns.R", Name: "ReferentialConstraint"}
							}
						}
						if kindNS == "http://schemas.microsoft.com/ado/2007/06/edmx" {
							fund = model.Fund{Art: model.FundKonstrukt, Ort: "Ns.R", Name: "ReferentialConstraint"}
						}
						doc := bedingungDokument(ns, nav, bedingungAssociation("R", kinder, ""), "")
						bericht := bedingungPruefe(t, doc, map[string]bool{"N": deklaration})
						if !reflect.DeepEqual(bericht.Funde, []model.Fund{fund}) {
							t.Errorf("Funde: %v, erwartet %v", bericht.Funde, fund)
						}
					})
				}
			}
		}
	}
	const constraint = `<ReferentialConstraint/>`
	for _, kinder := range [][3]string{{}, {`<Documentation>` + constraint + `</Documentation>`}, {constraint, constraint}, {constraint, constraint, constraint}, {constraint, `<ReferentialConstraint xmlns="urn:x"/>`, ""}} {
		deklaration := kinder[0] == constraint
		doc := bedingungDokument(bedingungEDM()[2], nav, bedingungAssociation("R", kinder, constraint), constraint)
		bedingungPruefe(t, doc, map[string]bool{"N": deklaration})
	}
}

func TestLinkbedingungAndereStellen(t *testing.T) {
	for _, ns := range bedingungEDM() {
		nav := bedingungNavigation("N", "Ns.R", "F", "G")
		container := `<EntityContainer Name="C"><EntitySet Name="S" EntityType="Ns.Basis"/><AssociationSet Name="AS" Association="Ns.R"><End Role="F" EntitySet="S"/><End Role="G" EntitySet="S"/></AssociationSet></EntityContainer>`
		doc := bedingungDokument(ns, nav, bedingungAssociation("R", [3]string{}, ""), container)
		for _, stelle := range []string{`<edmx:Edmx xmlns:edmx="http://schemas.microsoft.com/ado/2007/06/edmx" Version="1.0">`, `<edmx:DataServices>`, `<Schema xmlns="` + ns + `" Namespace="Ns" Alias="A">`, `<EntityType Name="Basis">`, `<Key>`, `<PropertyRef Name="Id"/>`, `<Property Name="Id" Type="Edm.Int32"/>`, nav, `<End Type="A.Basis" Role="F" Multiplicity="*">`, `<EntityContainer Name="C">`, `<EntitySet Name="S" EntityType="Ns.Basis"/>`, `<AssociationSet Name="AS" Association="Ns.R">`, `<End Role="F" EntitySet="S"/>`} {
			for _, kindNS := range bedingungEDM() {
				constraint := `<ReferentialConstraint xmlns="` + kindNS + `"/>`
				ersatz := stelle + constraint
				if strings.HasSuffix(stelle, "/>") {
					name := strings.Fields(stelle)[0][1:]
					ersatz = strings.TrimSuffix(stelle, "/>") + ">" + constraint + "</" + name + ">"
				}
				if strings.Count(doc, stelle) != 1 {
					t.Fatalf("Stelle %s fehlt", stelle)
				}
				bericht := bedingungPruefe(t, strings.Replace(doc, stelle, ersatz, 1), map[string]bool{"N": false})
				if len(bericht.Funde) != 1 || bericht.Funde[0].Art != model.FundKonstrukt || bericht.Funde[0].Name != "ReferentialConstraint" {
					t.Errorf("%s: %v", stelle, bericht.Funde)
				}
			}
		}
	}
}

func TestLinkbedingungNavigationen(t *testing.T) {
	for _, markiert := range []string{"R", "R2"} {
		for _, zuerst := range []string{"R", "R2"} {
			for bits := range 16 {
				var navs, assocs string
				erwartet := map[string]bool{}
				for i, a := range []string{"R", "R2"} {
					for j, richtung := range [][2]string{{"F", "G"}, {"G", "F"}} {
						name := a + richtung[0]
						ns := "Ns"
						if bits&(1<<(i*2+j)) != 0 {
							ns = "A"
						}
						navs += bedingungNavigation(name, ns+"."+a, richtung[0], richtung[1])
						erwartet[name] = a == markiert
					}
					var kinder [3]string
					if a == markiert {
						kinder[1] = `<ReferentialConstraint/>`
					}
					assoc := bedingungAssociation(a, kinder, "")
					if a == zuerst {
						assocs = assoc + assocs
					} else {
						assocs += assoc
					}
				}
				bedingungPruefe(t, bedingungDokument(bedingungEDM()[2], navs, assocs, ""), erwartet)
			}
		}
	}
}

// A5: V4-artige Rollenangaben in der V2-Navigation bleiben bis zur
// V2-Referenzauswertung ungelesen. Der Association-Marker bleibt unabhängig.
func TestLinkbedingungKeineReferenzangaben(t *testing.T) {
	for _, ns := range bedingungEDM() {
		for _, partner := range []string{"", ` Partner=""`, ` Partner="N"`, ` Partner=" Ns.T/N "`} {
			for _, attrs := range []string{"", ` Property="Q"`, ` ReferencedProperty="Z"`, ` Property="Q" ReferencedProperty="Z"`, ` Property="" ReferencedProperty=""`} {
				for _, deklariert := range []bool{false, true} {
					var kinder [3]string
					if deklariert {
						kinder[0] = `<ReferentialConstraint/>`
					}
					nav := strings.TrimSuffix(bedingungNavigation("N", "Ns.R", "F", "G"), "/>") + partner + `><ReferentialConstraint` + attrs + `/></NavigationProperty>`
					doc := bedingungDokument(ns, nav, bedingungAssociation("R", kinder, ""), "")
					bericht := bedingungPruefe(t, doc, map[string]bool{"N": deklariert})
					want := []model.Fund{{Art: model.FundKonstrukt, Ort: "Ns.Basis/N", Name: "ReferentialConstraint"}}
					if deklariert {
						want = append(want, model.Fund{Art: model.FundKonstrukt, Ort: "Ns.R", Name: "ReferentialConstraint"})
					}
					if !reflect.DeepEqual(bericht.Funde, want) {
						t.Errorf("Funde: %v, erwartet %v", bericht.Funde, want)
					}
				}
			}
		}
	}
}
