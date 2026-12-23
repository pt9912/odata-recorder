package outboundtest

import (
	"bytes"
	"context"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
)

// Der Constraint bleibt ein Konstrukt-Fund, auch bei gelesenen Attributen.
func navFund(ort string) model.Fund {
	return model.Fund{Art: model.FundKonstrukt, Ort: ort, Name: "ReferentialConstraint"}
}
func navErweiterung(name string) model.Fund {
	return model.Fund{Art: model.FundErweiterung, Ort: navOrt, Name: "{urn:x}" + name}
}

const navOrt = "Ns.T/N"
const navNachbarOrt = "Ns.T/M"

func navTyp(sammlung bool) string {
	if sammlung {
		return "Collection(Ns.T)"
	}
	return "Ns.T"
}

func navDokument(sammlung bool, attrs, kinder string) []byte {
	return eins(typ("T", `<NavigationProperty Name="N" Type="`+navTyp(sammlung)+`" xmlns:x="urn:x"`+attrs+`>`+kinder+`</NavigationProperty>`+
		`<NavigationProperty Name="M" Type="`+navTyp(!sammlung)+`" Partner="Nachbar"><ReferentialConstraint Property="Qm" ReferencedProperty="Zm"/></NavigationProperty>`) +
		ableitung("D", "Ns.T", "") + ableitung("E", "Ns.D", ""))
}

func navModellPruefen(t *testing.T, m model.ServiceModel, sammlung bool, partner string, bedingungen []model.Referenzbedingung) {
	t.Helper()
	want := []model.NavigationProperty{
		{Name: "N", Target: "Ns.T", Collection: sammlung, Partner: partner, Bedingungen: bedingungen},
		{Name: "M", Target: "Ns.T", Collection: !sammlung, Partner: "Nachbar", Bedingungen: []model.Referenzbedingung{{Property: "Qm", ReferencedProperty: "Zm"}}},
	}
	if len(m.EntityTypes()) != 3 {
		t.Fatalf("Typen: %v", m.EntityTypes())
	}
	for _, name := range []string{"Ns.T", "Ns.D", "Ns.E"} {
		typ, ok := m.EntityType(name)
		if !ok || !reflect.DeepEqual(typ.NavigationProperties, want) {
			t.Fatalf("%s: %v, erwartet %v", name, typ.NavigationProperties, want)
		}
	}
	for _, typ := range m.EntityTypes() {
		if !reflect.DeepEqual(typ.NavigationProperties, want) {
			t.Fatalf("EntityTypes %s: %v, erwartet %v", typ.Name, typ.NavigationProperties, want)
		}
	}
}

// Jedes Attribut-, Listen- und Inhaltsraster führt beide Navigationsarten.
// Der jeweilige Nachbar trägt die Gegenart und einen eigenen Wert/Fund.
func navFallPruefen(t *testing.T, neu CodecNeu, attrs, kinder, partner string, bedingungen []model.Referenzbedingung, funde []model.Fund) {
	t.Helper()
	want := append(slices.Clone(funde), navFund(navNachbarOrt))
	for _, sammlung := range []bool{false, true} {
		m, b := pruefeFall(t, neu, gut(attrs+kinder, navDokument(sammlung, attrs, kinder)))
		navModellPruefen(t, m, sammlung, partner, bedingungen)
		if !reflect.DeepEqual(b.Funde, want) {
			t.Fatalf("Sammlung=%t %s %s: Funde %v, erwartet %v", sammlung, attrs, kinder, b.Funde, want)
		}
	}
}

type navAttribut struct{ roh, wert, fund string }

func navAttribute(name, wert string) []navAttribut {
	return []navAttribut{
		{},
		{roh: ` ` + name + `=""`},
		{roh: ` ` + name + `="` + wert + `"`, wert: wert},
		{roh: ` ` + name + `=" ` + wert + ` "`, wert: " " + wert + " "},
		{roh: ` ` + name + `="Ns.T/` + wert + `"`, wert: "Ns.T/" + wert},
		{roh: ` ` + name + `="` + strings.ToLower(wert) + `"`, wert: strings.ToLower(wert)},
		{roh: ` ` + name + `="` + wert + `&amp;` + string(rune(0x03b1)) + `"`, wert: wert + "&" + string(rune(0x03b1))},
		{roh: ` x:` + name + `="` + wert + `"`, fund: name},
		{roh: ` ` + name + `="` + wert + `" x:` + name + `="Fremd"`, wert: wert, fund: name},
	}
}

// A1: jedes Attributformat auf deklarierter und geerbter Navigation, mit
// erwartetem Bericht einschließlich einer fremden Attributangabe.
func testNavigationPartner(t *testing.T, neu CodecNeu) {
	for _, a := range navAttribute("Partner", "N") {
		var want []model.Fund
		if a.fund != "" {
			want = append(want, navErweiterung(a.fund))
		}
		navFallPruefen(t, neu, a.roh, "", a.wert, nil, want)
	}
}

func navBedingung(a, b navAttribut) (string, model.Referenzbedingung, []model.Fund) {
	funde := []model.Fund{navFund(navOrt)}
	for _, x := range []navAttribut{a, b} {
		if x.fund != "" {
			funde = append(funde, navErweiterung(x.fund))
		}
	}
	return `<ReferentialConstraint` + a.roh + b.roh + `/>`, model.Referenzbedingung{Property: a.wert, ReferencedProperty: b.wert}, funde
}

// A2: alle Attribute unabhängig an jeder Position in Listen bis zur
// Feldgrenze; die übrigen Angaben tragen unterscheidbare Werte.
func testNavigationBedingungen(t *testing.T, neu CodecNeu) {
	var standardQ, standardZ []navAttribut
	for i := range 32 {
		standardQ = append(standardQ, navAttribute("Property", fmt.Sprint("Q", i))[2])
		standardZ = append(standardZ, navAttribute("ReferencedProperty", fmt.Sprint("Z", i))[2])
	}
	qFormen, zFormen := navAttribute("Property", "Q"), navAttribute("ReferencedProperty", "Z")
	for n := 1; n <= 32; n++ {
		for pos := range n {
			for _, a := range qFormen {
				for _, z := range zFormen {
					pruefeNavigationBedingungsform(t, neu, standardQ[:n], standardZ[:n], pos, a, z)
				}
			}
		}
	}
	navFallPruefen(t, neu, "", "", "", nil, nil)
	testNavigationBedingungenStellen(t, neu)
}

func pruefeNavigationBedingungsform(t *testing.T, neu CodecNeu, standardQ, standardZ []navAttribut, pos int, a, z navAttribut) {
	t.Helper()
	var kinder strings.Builder
	want := make([]model.Referenzbedingung, 0, len(standardQ))
	funde := make([]model.Fund, 0, len(standardQ)+3)
	for i := range len(standardQ) {
		q, r := standardQ[i], standardZ[i]
		if i == pos {
			q, r = a, z
		}
		el, p, fs := navBedingung(q, r)
		kinder.WriteString(el)
		want = append(want, p)
		funde = append(funde, fs...)
	}
	navFallPruefen(t, neu, ` Partner="R"`, kinder.String(), "R", want, funde)
}

// Die bestehenden zwölf Strukturpositionen und Namensraumklassen erfassen
// nur direkte EDM-Constraints an NavigationProperty.
func testNavigationBedingungenStellen(t *testing.T, neu CodecNeu) {
	for _, pos := range positionen() {
		for _, ns := range []string{edmNs, edmxNs, "urn:fremd", ""} {
			pruefeNavigationBedingungsstelle(t, neu, pos, ns, false)
			if pos.name == "NavigationProperty" {
				pruefeNavigationBedingungsstelle(t, neu, pos, ns, true)
			}
		}
	}
	const inner = `<ReferentialConstraint Property="Fremd" ReferencedProperty="Fremd"/><Annotation Term="Innen"/><x:Anderes/>`
	for _, wrapper := range []string{"ReferentialConstraint", "Documentation", "Annotation"} {
		kinder := `<` + wrapper + ` Property="Q" ReferencedProperty="Z" Term="A">` + inner + `</` + wrapper + `>`
		var want []model.Referenzbedingung
		fund := model.Fund{Art: model.FundKonstrukt, Ort: navOrt, Name: wrapper}
		if wrapper == "ReferentialConstraint" {
			want = []model.Referenzbedingung{{Property: "Q", ReferencedProperty: "Z"}}
		}
		if wrapper == "Annotation" {
			fund = model.Fund{Art: model.FundAnnotation, Ort: navOrt, Name: "A"}
		}
		navFallPruefen(t, neu, "", kinder, "", want, []model.Fund{fund})
	}
}

func pruefeNavigationBedingungsstelle(t *testing.T, neu CodecNeu, pos position, ns string, sammlung bool) {
	t.Helper()
	kind := `<ReferentialConstraint xmlns="` + ns + `" Property="Q" ReferencedProperty="Z"/>`
	doc := pos.doc(kind)
	if sammlung {
		doc = bytes.Replace(doc, []byte(`NavigationProperty Name="N" Type="Ns.T"`), []byte(`NavigationProperty Name="N" Type="Collection(Ns.T)"`), 1)
	}
	m, b := pruefeFall(t, neu, gut(pos.name+ns, doc))
	if pos.name == "NavigationProperty" {
		typ, ok := m.EntityType("Ns.T")
		if !ok || len(typ.NavigationProperties) != 1 || typ.NavigationProperties[0].Collection != sammlung {
			t.Fatalf("Navigation an der Strukturposition Sammlung=%t: %v", sammlung, typ.NavigationProperties)
		}
	}
	var want []model.Referenzbedingung
	if pos.name == "NavigationProperty" && ns == edmNs {
		want = []model.Referenzbedingung{{Property: "Q", ReferencedProperty: "Z"}}
	}
	var got []model.Referenzbedingung
	for _, typ := range m.EntityTypes() {
		for _, nav := range typ.NavigationProperties {
			got = append(got, nav.Bedingungen...)
		}
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s/%s: %v, erwartet %v", pos.name, ns, got, want)
	}
	fund := model.Fund{Art: model.FundErweiterung, Ort: pos.ort, Name: "{" + ns + "}ReferentialConstraint"}
	if ns == edmNs || ns == edmxNs {
		fund = navFund(pos.ort)
	}
	if !reflect.DeepEqual(b.Funde, []model.Fund{fund}) {
		t.Errorf("%s/%s: Funde %v, erwartet %v", pos.name, ns, b.Funde, fund)
	}
}

// A3: die 32er-Grenze verändert allein das Listenfeld; die Funde bleiben
// je Kind und in Dokumentfolge, auch nach Überschreitung und am Nachbarn.
func testNavigationBedingungenGrenze(t *testing.T, neu CodecNeu) {
	for n := 0; n <= 65; n++ {
		pruefeNavigationBedingungslaenge(t, neu, n)
	}
}

func pruefeNavigationBedingungslaenge(t *testing.T, neu CodecNeu, n int) {
	t.Helper()
	var kinder []string
	var want []model.Referenzbedingung
	var funde []model.Fund
	for i := range n {
		q, z := fmt.Sprint("Q", i), fmt.Sprint("Z", i)
		kinder = append(kinder, fmt.Sprintf(`<ReferentialConstraint Property="%s" ReferencedProperty="%s" x:a%d="v"/>`, q, z, i))
		want = append(want, model.Referenzbedingung{Property: q, ReferencedProperty: z})
		funde = append(funde, navFund(navOrt), navErweiterung(fmt.Sprint("a", i)))
	}
	if n > 32 {
		want = nil
	}
	navGrenzfall(t, neu, kinder, want, funde)
	for pos := 0; pos <= n; pos++ {
		for _, ns := range []string{edmxNs, "urn:fremd", ""} {
			fremd := `<ReferentialConstraint xmlns="` + ns + `" Property="Fremd"/>`
			fund := model.Fund{Art: model.FundErweiterung, Ort: navOrt, Name: "{" + ns + "}ReferentialConstraint"}
			if ns == edmxNs {
				fund = navFund(navOrt)
			}
			navGrenzfall(t, neu, slices.Insert(slices.Clone(kinder), pos, fremd), want, slices.Insert(slices.Clone(funde), 2*pos, fund))
		}
		if pos < n {
			kopie := slices.Clone(kinder)
			kopie[pos] = strings.TrimSuffix(kopie[pos], "/>") + `><ReferentialConstraint Property="Fremd"/></ReferentialConstraint>`
			navGrenzfall(t, neu, kopie, want, funde)
		}
	}
}

func navGrenzfall(t *testing.T, neu CodecNeu, kinder []string, want []model.Referenzbedingung, funde []model.Fund) {
	t.Helper()
	navFallPruefen(t, neu, ` Partner="R"`, strings.Join(kinder, ""), "R", want, funde)
}

// A4: zusätzliche Angaben ändern den Rang eines vorhandenen echten
// Metadatenfehlers nicht. Für gültige Eingaben prüfen A1–A3 die Fundfolge.
func testNavigationBedingungenBericht(t *testing.T, neu CodecNeu) {
	for _, partner := range navAttribute("Partner", "R") {
		for _, q := range navAttribute("Property", "Q") {
			for _, z := range navAttribute("ReferencedProperty", "Z") {
				kind, _, _ := navBedingung(q, z)
				for _, sammlung := range []bool{false, true} {
					doc := navDokument(sammlung, partner.roh, kind)
					doc = bytes.Replace(doc, []byte(`<NavigationProperty Name="N"`), []byte(`<Property Name="Fehler" Type="Ns.Fremd"/><NavigationProperty Name="N"`), 1)
					pruefeFall(t, neu, schlecht("echter Metadatenfehler", doc, model.UrsacheNichtAufloesbar, "Ns.T/Fehler@Type"))
				}
			}
		}
	}
}

type navLeseergebnis struct {
	modell  model.ServiceModel
	bericht model.ValidierungsBericht
	err     error
}

func navParallelDokument(i int) ([]byte, []model.NavigationProperty, []model.Fund) {
	p, q, z, term := fmt.Sprint("P", i), fmt.Sprint("Q", i), fmt.Sprint("Z", i), fmt.Sprint("A", i)
	doc := eins(typ("T", `<NavigationProperty Name="N" Type="Ns.T" Partner="`+p+`"><ReferentialConstraint xmlns:x="urn:x" Property="`+q+`" ReferencedProperty="`+z+`" x:`+term+`="v"/></NavigationProperty><Annotation Term="`+term+`"/>`))
	return doc, []model.NavigationProperty{{Name: "N", Target: "Ns.T", Partner: p, Bedingungen: []model.Referenzbedingung{{Property: q, ReferencedProperty: z}}}}, []model.Fund{navFund(navOrt), navErweiterung(term), {Art: model.FundAnnotation, Ort: "Ns.T", Name: term}}
}

func navErgebnis(leser CodecNeu, src *teilReader) navLeseergebnis {
	m, b, err := leser.aufruf(context.Background(), src, 1<<20)
	return navLeseergebnis{m, b, err}
}

func navErgebnisPasst(r navLeseergebnis, navs []model.NavigationProperty, funde []model.Fund) bool {
	typ, ok := r.modell.EntityType("Ns.T")
	return r.err == nil && ok && reflect.DeepEqual(typ.NavigationProperties, navs) && reflect.DeepEqual(r.bericht.Funde, funde)
}

// A12: der erste Aufruf hat den Constraint gelesen, bevor sein nächster Read
// wartet. Die zweite Lesung derselben Instanz liefert einen anderen Wert und
// Bericht. Danach werden beide unveränderten Modelle geprüft.
func testNavigationGleichzeitig(t *testing.T, neu CodecNeu) {
	instanz := neu()
	leser := CodecNeu(func() outbound.MetadataCodec { return instanz })
	t.Run("Wirkung", func(t *testing.T) { navGleichzeitigWirkung(t, leser) })
	t.Run("Parallel", func(t *testing.T) { navGleichzeitigParallel(t, leser) })
}

func navGleichzeitigWirkung(t *testing.T, leser CodecNeu) {
	a, an, af := navParallelDokument(1)
	b, bn, bf := navParallelDokument(2)
	schnitt := bytes.Index(a, []byte("</NavigationProperty>"))
	if schnitt <= 0 {
		t.Fatal("Haltepunkt fehlt")
	}
	strom := teile(a, schnitt)
	halt, weiter := make(chan struct{}), make(chan struct{})
	defer close(weiter)
	strom.nach = func(i int) {
		if i == 2 {
			close(halt)
			<-weiter
		}
	}
	ergebnis := make(chan navLeseergebnis, 1)
	go func() { ergebnis <- navErgebnis(leser, strom) }()
	select {
	case <-halt:
	case r := <-ergebnis:
		t.Fatalf("Erster Leser erreichte Haltepunkt nicht: %v", r.err)
	case <-time.After(5 * time.Second):
		t.Fatal("Haltepunkt nicht erreicht")
	}
	zweite := navErgebnis(leser, teile(b))
	if !navErgebnisPasst(zweite, bn, bf) {
		t.Errorf("zweite Lesung: %+v", zweite)
	}
	// Das Freigabesignal wird im Haltepunkt als Nachricht konsumiert.
	// Der Kanal bleibt für die deferred Bereinigung schließbar.
	weiter <- struct{}{}
	select {
	case erste := <-ergebnis:
		if !navErgebnisPasst(erste, an, af) || !navErgebnisPasst(zweite, bn, bf) {
			t.Errorf("Abweichende Lesebefunde: %+v / %+v", erste, zweite)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("erste Lesung hielt nach Freigabe")
	}
}

func navGleichzeitigParallel(t *testing.T, leser CodecNeu) {
	for _, f := range parallel(16, func(i int) []string {
		doc, navs, funde := navParallelDokument(i)
		for range 16 {
			if r := navErgebnis(leser, teile(doc)); !navErgebnisPasst(r, navs, funde) {
				return []string{fmt.Sprint(i, ": ", r)}
			}
		}
		return nil
	}) {
		t.Errorf("Lesebefund entspricht nicht seinem Strom: %s", f)
	}
}
