package csdlv2_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/adapters/driven/odata/csdlv2"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
)

var _ outbound.MetadatenProjektion = (*csdlv2.Leser)(nil)

const sapKopf = `<edmx:Edmx xmlns:edmx="http://schemas.microsoft.com/ado/2007/06/edmx" Version="1.0"
 xmlns:sap="http://www.sap.com/Protocols/SAPData" xmlns:s="http://www.sap.com/Protocols/SAPData">
 <edmx:DataServices xmlns="http://schemas.microsoft.com/ado/2008/09/edm">`

const sapEnde = `</edmx:DataServices></edmx:Edmx>`

const sapSchema = `<Schema Namespace="A" Alias="Kurz" sap:label="Profil">
<EntityType Name="Basis" Abstract="true">
<Key><PropertyRef Name="Id"/></Key>
<Property Name="Id" Type="Edm.Int32" s:label='L&amp;R'/>
</EntityType>
<EntityType Name="Kind" BaseType="Kurz.Basis" sap:required = 'tr&#x75;e'>
<Property Name="Ohne" Type="Edm.String"/>
<Property Name="Mit" Type="A.Adresse" sap:updatable="false"/>
<NavigationProperty Name="Dort" Relationship="Kurz.Weg" FromRole="Start" ToRole="Ziel" sap:quickinfo="Z&amp;Z"/>
<Extra xmlns="urn:erweiterung" sap:hinweis="&#65;"/>
</EntityType>
<ComplexType Name="Adresse"><Property Name="Ort" Type="A.Ort"/></ComplexType>
<ComplexType Name="Ort"/>
<EntityType Name="Partner" BaseType="A.Basis">
<NavigationProperty Name="Zurueck" Relationship="A.Weg" FromRole="Ziel" ToRole="Start"/>
</EntityType>
<Association Name="Weg"><End Role="Start" Type="A.Kind" Multiplicity="1"/><End Role="Ziel" Type="A.Partner" Multiplicity="*"/></Association>
<EntityContainer Name="D">
<EntitySet Name="Kinder" EntityType="Kurz.Kind" sap:upsertable="false"/>
<EntitySet Name="PartnerSet" EntityType="A.Partner"/>
<AssociationSet Name="Verbindung" Association="A.Weg"><End Role="Start" EntitySet="Kinder"/><End Role="Ziel" EntitySet="PartnerSet"/></AssociationSet>
</EntityContainer>
</Schema>`

const sapFremd = `<Schema Namespace="B"><EntityType Name="Kind" Abstract="true"/><EntityType Name="Fremd" Abstract="true"/></Schema>`

func projiziere(t *testing.T, src string, namen ...string) []byte {
	t.Helper()
	ctx := context.Background()
	leser := csdlv2.New()
	b, err := leser.Teilmenge(ctx, strings.NewReader(src), int64(len(src)), namen)
	if err != nil {
		t.Fatalf("Teilmenge %v: %v", namen, err)
	}
	if _, _, err := leser.ParseMetadata(ctx, bytes.NewReader(b), int64(len(src))); err != nil {
		t.Fatalf("Projektion ist unlesbar: %v, %s", err, b)
	}
	return b
}

func TestSAPReferenzen(t *testing.T) {
	fremd := []string{
		`<EntityType Name="Aussen" Abstract="true"/>`,
		`<ComplexType Name="FreieAdresse"/>`,
		`<Association Name="FremdeRollen"><End Type="A.Aussen" Role="X" Multiplicity="1"/><End Type="A.Aussen" Role="Y" Multiplicity="1"/></Association>`,
		`<EntitySet Name="Andere" EntityType="A.Aussen"/>`,
		`<AssociationSet Name="AndereRollen" Association="A.FremdeRollen"><End Role="X" EntitySet="Andere"/><End Role="Y" EntitySet="Andere"/></AssociationSet>`,
		`<FunctionImport Name="Los"/>`,
	}
	schema := strings.Replace(sapSchema, "<EntityContainer", strings.Join(fremd[:3], "")+"<EntityContainer", 1)
	schema = strings.Replace(schema, "</EntityContainer>", strings.Join(fremd[3:], "")+"</EntityContainer>", 1)
	for _, namen := range [][]string{{"Kind"}, {"Partner"}, {"A.Kind", "Partner", "Kind"}, {"Partner", "A.Kind"}} {
		got := projiziere(t, sapKopf+schema+sapEnde, namen...)
		if string(got) != sapKopf+sapSchema+sapEnde {
			t.Fatalf("Referenzabschluss %v: %s", namen, got)
		}
	}
}

// TestSAPKomplexeBasen prüft den Abschluss ab jeder komplexen Deklaration
// über BaseType und Property, je mit Alias und Namespace (SPEC-171 Nr. 11 b).
func TestSAPKomplexeBasen(t *testing.T) {
	const wurzel = `<EntityType Name="Kind" Abstract="true"><Property Name="Ziel" Type="A.Adresse"/></EntityType>`
	const ort = `<ComplexType Name="Ort" sap:label="B&amp;C"/>`
	const fremd = `<ComplexType Name="Fremd" BaseType="A.Adresse"/>`
	for _, erste := range []string{"A", "Kurz"} {
		for _, zweite := range []string{"A", "Kurz", "B", "Fern"} {
			for _, feld := range []string{"BaseType", "Property"} {
				adresse := sapKomplex("Adresse", erste+".Gebiet", feld)
				for _, weiter := range []string{"BaseType", "Property"} {
					gebiet := sapKomplex("Gebiet", zweite+".Ort", weiter)
					for _, vorne := range []bool{false, true} {
						schema := sapKomplexSchema(wurzel+adresse+gebiet, ort, zweite, vorne)
						quelle := strings.Replace(schema, adresse, adresse+fremd, 1)
						got := projiziere(t, sapKopf+quelle+sapEnde, "Kind", "A.Kind")
						if string(got) != sapKopf+schema+sapEnde {
							t.Fatalf("%s über %s, %s über %s, vorne=%t: %s", erste, feld, zweite, weiter, vorne, got)
						}
					}
				}
			}
		}
	}
}

func sapKomplex(name, ziel, feld string) string {
	start := `<ComplexType Name="` + name + `"`
	if feld == "BaseType" {
		return start + ` BaseType="` + ziel + `"/>`
	}
	return start + `><Property Name="Weiter" Type="` + ziel + `"/></ComplexType>`
}

func sapKomplexSchema(typen, ort, bindung string, vorne bool) string {
	if bindung == "A" || bindung == "Kurz" {
		if vorne {
			typen = ort + typen
		} else {
			typen += ort
		}
		ort = ""
	} else {
		ort = `<Schema Namespace="B" Alias="Fern">` + ort + `</Schema>`
	}
	schema := `<Schema Namespace="A" Alias="Kurz">` + typen + `</Schema>`
	if vorne {
		return ort + schema
	}
	return schema + ort
}

func TestSAPAttribute(t *testing.T) {
	src := sapKopf + sapSchema + sapFremd + sapEnde
	got := projiziere(t, src, "A.Kind")
	if string(got) != sapKopf+sapSchema+sapEnde {
		t.Fatalf("Attribut-, Reihenfolge- oder Deklarationsabweichung: %s", got)
	}
	got[0] = '!'
	if string(projiziere(t, src, "A.Kind")) != sapKopf+sapSchema+sapEnde {
		t.Fatal("Projektion teilt Rückgabespeicher")
	}
}

func TestSAPTypenAuswahl(t *testing.T) {
	src := sapKopf + sapSchema + sapFremd + sapEnde
	for _, name := range []string{"Kind", "Unbekannt", "Kurz.Kind", "Kinder", "A.Adresse", "partner"} {
		for _, namen := range [][]string{{name}, {name, "Partner"}, {"Partner", name}} {
			b, err := csdlv2.New().Teilmenge(context.Background(), strings.NewReader(src), int64(len(src)), namen)
			if b != nil || !errors.Is(err, outbound.ErrNichtGefunden) {
				t.Fatalf("Namensauflösung %v: %q, %v", namen, b, err)
			}
		}
	}
	if got := projiziere(t, src, "B.Kind"); string(got) != sapKopf+`<Schema Namespace="B"><EntityType Name="Kind" Abstract="true"/></Schema>`+sapEnde {
		t.Fatalf("Schemaauswahl: %s", got)
	}
}

func TestSAPProjektionsgrenzen(t *testing.T) {
	leser := csdlv2.New()
	ctx := context.Background()
	src := sapKopf + sapSchema + sapEnde
	namen := []string{"Kind", "A.Basis"}
	grenze := int64(len(src))
	for _, n := range [][]string{nil, {}, {""}, {"0", "Kind"}, {"Kind", "A."}, {".Typ"}, {"A..Typ"}, {"A. Typ"}} {
		b, err := leser.Teilmenge(ctx, strings.NewReader(src), grenze, n)
		if b != nil || !errors.Is(err, model.ErrUngueltig) {
			t.Fatalf("Ungültige Eingabe %q: %q, %v", n, b, err)
		}
	}
	for _, g := range []int64{-1, 0} {
		if b, err := leser.Teilmenge(ctx, strings.NewReader(src), g, namen); b != nil || !errors.Is(err, model.ErrUngueltig) {
			t.Fatalf("Grenze %d: %q, %v", g, b, err)
		}
	}
	if b, err := leser.Teilmenge(ctx, nil, grenze, namen); b != nil || !errors.Is(err, model.ErrUngueltig) {
		t.Fatalf("Strom fehlt: %q, %v", b, err)
	}
	for _, g := range []int64{1, grenze - 1} {
		b, err := leser.Teilmenge(ctx, strings.NewReader(src), g, namen)
		var m *model.MetadatenFehler
		if b != nil || !errors.As(err, &m) || m.Ursache != model.UrsacheZuGross {
			t.Fatalf("Stromgrenze %d: %q, %v", g, b, err)
		}
	}
	vorher := slices.Clone(namen)
	if _, err := leser.Teilmenge(ctx, strings.NewReader(src), grenze, namen); err != nil || !slices.Equal(namen, vorher) {
		t.Fatalf("Auswahl nach Aufruf %v: %v", namen, err)
	}
}

func TestSAPProjektionsrang(t *testing.T) {
	src := sapKopf + sapSchema + sapEnde
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for _, name := range []string{"Kind", "Unbekannt", "!"} {
		strom := strings.NewReader(src)
		b, err := csdlv2.New().Teilmenge(ctx, strom, int64(len(src)), []string{name})
		if b != nil || err != context.Canceled || strom.Len() != len(src) {
			t.Fatalf("Kontext vor Lesen: %q, %v, %d", b, err, strom.Len())
		}
		for _, defekt := range []string{"<", strings.Replace(src, "Edm.Int32", "Ungeloest", 1)} {
			b, err := csdlv2.New().Teilmenge(context.Background(), strings.NewReader(defekt), int64(len(src)), []string{name})
			var m *model.MetadatenFehler
			if b != nil || !errors.As(err, &m) {
				t.Fatalf("Quelldefekt vor %q: %q, %v", name, b, err)
			}
		}
	}
}

type sapQuelle struct {
	io.Reader
	beiEnde func()
	zu      int
}

func (q *sapQuelle) Read(b []byte) (int, error) {
	n, err := q.Reader.Read(b)
	if err == io.EOF {
		q.beiEnde()
	}
	return n, err
}

func (q *sapQuelle) Close() error {
	q.zu++
	return nil
}

func TestSAPStrom(t *testing.T) {
	leser := csdlv2.New()
	src := sapKopf + sapSchema + sapEnde
	for _, abbruch := range []bool{false, true} {
		ctx, cancel := context.WithCancel(context.Background())
		quelle := &sapQuelle{Reader: strings.NewReader(src), beiEnde: func() {
			if abbruch {
				cancel()
			}
		}}
		b, err := leser.Teilmenge(ctx, quelle, int64(len(src)), []string{"Kind"})
		cancel()
		if quelle.zu != 0 || abbruch && (b != nil || err != context.Canceled) || !abbruch && (err != nil || string(b) != src) {
			t.Fatalf("Abbruch %t: %q, %v, %d Schließungen", abbruch, b, err, quelle.zu)
		}
	}
	strom := io.MultiReader(strings.NewReader(src), fehlerQuelle{})
	b, err := leser.Teilmenge(context.Background(), strom, int64(len(src)), []string{"Kind"})
	if b != nil || !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("Quellfehler: %q, %v", b, err)
	}
}

type fehlerQuelle struct{}

func (fehlerQuelle) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }

func TestSAPParallel(t *testing.T) {
	ctx := context.Background()
	leser := csdlv2.New()
	src := sapKopf + sapSchema + sapFremd + sapEnde
	start := make(chan struct{})
	bereit := make(chan struct{})
	antwort := make(chan string, 1)
	go func() {
		q := &sapQuelle{Reader: strings.NewReader(src), beiEnde: func() { close(bereit); <-start }}
		b, err := leser.Teilmenge(ctx, q, int64(len(src)), []string{"A.Kind"})
		if err != nil {
			t.Errorf("A.Kind: %v", err)
		}
		antwort <- string(b)
	}()
	select {
	case <-bereit:
	case frueh := <-antwort:
		t.Fatalf("Erste Projektion endete vor dem letzten Read: %s", frueh)
	}
	b, err := leser.Teilmenge(ctx, strings.NewReader(src), int64(len(src)), []string{"Fremd", "B.Kind"})
	close(start)
	a := <-antwort
	if err != nil || string(b) != sapKopf+sapFremd+sapEnde || a != sapKopf+sapSchema+sapEnde {
		t.Fatalf("A: %s, B: %s, %v", a, b, err)
	}
}
