package jsoncodecv2_test

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

const guidWert = "0a1b2c3d-4e5f-6a7b-8c9d-0e1f2a3b4c5d"

// schluesselTeil ist ein Teil eines Schlüssels: der EDM-Typ, das Literal in Entity.Schluessel und das Literal der V2-URL. Die
// Literale der URL sind hier von Hand geschrieben, nie mit Code des Schreibers.
type schluesselTeil struct{ edm, text, url string }

func guidTeil() schluesselTeil {
	return schluesselTeil{"Edm.Guid", guidWert, "guid'" + guidWert + "'"}
}

// fuenfTeile sind die Typen, deren Literal die URL unverändert trägt, die Zahlen mit negativem Wert.
func fuenfTeile() []schluesselTeil {
	return []schluesselTeil{
		{"Edm.String", "'x,y=''z'", "'x,y=''z'"},
		{"Edm.Boolean", "true", "true"},
		{"Edm.Int32", "-7", "-7"},
		{"Edm.Int64", "-9007199254740993", "-9007199254740993"},
		{"Edm.Decimal", "-1.25", "-1.25"},
	}
}

func siebenTeile() []schluesselTeil {
	return append(fuenfTeile(), guidTeil(),
		schluesselTeil{"Edm.DateTimeOffset", "2020-01-02T03:04:05.5Z", "datetime'2020-01-02T03:04:05.5'"})
}

// modellMit hat das Set S mit dem Typ Ns.T, dessen Keys keys und dessen Properties props sind.
func modellMit(keys []string, props ...model.Property) model.ServiceModel {
	typ := model.EntityType{Name: "Ns.T", Keys: keys, Properties: props}
	return model.NeuesServiceModel("2.0", []string{"Ns"}, []model.EntityType{typ}, []model.EntitySet{{Name: "S", EntityType: "Ns.T"}}, nil)
}

// modellAus hat die Keys und ihre Typen in der Folge der Paare Name, EDM-Typ.
func modellAus(paare ...string) model.ServiceModel {
	var keys []string
	var props []model.Property
	for i := 0; i+1 < len(paare); i += 2 {
		keys = append(keys, paare[i])
		props = append(props, prop(paare[i], paare[i+1], false))
	}
	return modellMit(keys, props...)
}

// adresseErwartet ist die Adresse im Set S zum Schlüssel in der Form der URL.
func adresseErwartet(urlForm string) string { return wurzel + "/S(" + kodiertErwartet(urlForm) + ")" }

func entitaet(typ, schluessel string) model.Entity {
	return model.Entity{Typ: typ, Schluessel: schluessel}
}

// pruefeAdressen hält, dass Adresse, __metadata.uri der Entity und __metadata.uri des Elements die Adresse zu urlForm sind.
func pruefeAdressen(t *testing.T, m model.ServiceModel, schluessel, urlForm string) {
	t.Helper()
	want := adresseErwartet(urlForm)
	if got, err := schreiber().Adresse(m, wurzel, "S", schluessel); err != nil || got != want {
		t.Errorf("Adresse %q: %q, %v; will %q", schluessel, got, err, want)
	}
	e := entitaet("Ns.T", schluessel)
	zl := neuesZiel()
	if _, err := schreiber().SchreibeEntity(context.Background(), zl, m, model.EntityAntwort{Wurzel: wurzel, Set: "S", Entity: e}); err != nil || uriVon(zl.body()) != want {
		t.Errorf("Entity %q: %q, %v; will %q", schluessel, uriVon(zl.body()), err, want)
	}
	zc := neuesZiel()
	if _, err := schreiber().SchreibeCollection(context.Background(), zc, m, model.CollectionAntwort{Wurzel: wurzel, Set: "S", Entities: []model.Entity{e}}); err != nil || uriVon(zc.body()) != want {
		t.Errorf("Collection %q: %q, %v; will %q", schluessel, uriVon(zc.body()), err, want)
	}
}

// pruefeUngueltig hält, dass der Schlüssel bei Adresse, SchreibeEntity und SchreibeCollection (als erstes und, mit gut davor, als
// zweites Element) ErrUngueltig ist und nichts in dst steht, mit aktivem und mit beendetem Kontext.
func pruefeUngueltig(t *testing.T, m model.ServiceModel, schluessel string, gut ...string) {
	t.Helper()
	if got, err := schreiber().Adresse(m, wurzel, "S", schluessel); !errors.Is(err, model.ErrUngueltig) || got != "" {
		t.Errorf("Adresse %q: %q, %v; will ErrUngueltig", schluessel, got, err)
	}
	beendet, abbrechen := context.WithCancel(context.Background())
	abbrechen()
	sammlungen := [][]model.Entity{{entitaet("Ns.T", schluessel)}}
	for _, g := range gut {
		sammlungen = append(sammlungen, []model.Entity{entitaet("Ns.T", g), entitaet("Ns.T", schluessel)})
	}
	for _, ctx := range []context.Context{context.Background(), beendet} {
		zl := neuesZiel()
		_, err := schreiber().SchreibeEntity(ctx, zl, m, model.EntityAntwort{Wurzel: wurzel, Set: "S", Entity: entitaet("Ns.T", schluessel)})
		if !errors.Is(err, model.ErrUngueltig) {
			t.Errorf("SchreibeEntity %q: %v; will ErrUngueltig", schluessel, err)
		}
		zl.leer(t, "SchreibeEntity "+schluessel)
		for _, es := range sammlungen {
			zc := neuesZiel()
			_, err := schreiber().SchreibeCollection(ctx, zc, m, model.CollectionAntwort{Wurzel: wurzel, Set: "S", Entities: es})
			if !errors.Is(err, model.ErrUngueltig) {
				t.Errorf("SchreibeCollection %q (%d Elemente): %v; will ErrUngueltig", schluessel, len(es), err)
			}
			zc.leer(t, "SchreibeCollection "+schluessel)
		}
	}
}

func zaehle(t *testing.T, was string, got, soll int) {
	t.Helper()
	if got != soll {
		t.Errorf("Menge %s hat %d Elemente, erwartet %d", was, got, soll)
	}
}

// TestSchluesselGUID hält Z1: ein Teil vom Typ Edm.Guid steht als guid'<Text>'.
func TestSchluesselGUID(t *testing.T) {
	m := modellAus("K", "Edm.Guid")
	pruefeAdressen(t, m, guidWert, "guid'"+guidWert+"'")
	got, err := schreiber().Adresse(m, wurzel, "S", guidWert)
	if want := "http://h:8080/odata/S(guid'0a1b2c3d-4e5f-6a7b-8c9d-0e1f2a3b4c5d')"; err != nil || got != want {
		t.Errorf("%q, %v; will %q", got, err, want)
	}
}

// TestSchluesselZeitpunkt hält Z2: datetime'<Text ohne Z>' mit Bruchteil von 0 bis 3 Ziffern, Jahre 0001 und 9999.
func TestSchluesselZeitpunkt(t *testing.T) {
	m := modellAus("K", "Edm.DateTimeOffset")
	formen := []struct{ text, url string }{
		{"2020-01-02T03:04:05Z", "datetime'2020-01-02T03:04:05'"},
		{"2020-01-02T03:04:05.1Z", "datetime'2020-01-02T03:04:05.1'"},
		{"2020-01-02T03:04:05.12Z", "datetime'2020-01-02T03:04:05.12'"},
		{"2020-01-02T03:04:05.123Z", "datetime'2020-01-02T03:04:05.123'"},
		{"2020-01-02T03:04:05.001Z", "datetime'2020-01-02T03:04:05.001'"},
		{"0001-01-01T00:00:00Z", "datetime'0001-01-01T00:00:00'"},
		{"9999-12-31T23:59:59.999Z", "datetime'9999-12-31T23:59:59.999'"},
	}
	for _, f := range formen {
		pruefeAdressen(t, m, f.text, f.url)
	}
	zaehle(t, "Formen des Zeitpunkts", len(formen), 7)
	got, err := schreiber().Adresse(m, wurzel, "S", "2020-01-02T03:04:05Z")
	if want := "http://h:8080/odata/S(datetime'2020-01-02T03%3A04%3A05')"; err != nil || got != want {
		t.Errorf("%q, %v; will %q", got, err, want)
	}
}

// TestSchluesselUnveraendert hält Z3: die fünf übrigen Typen stehen unverändert, ohne Suffix, allein und neben einem Guid-Teil
// (davor und dahinter).
func TestSchluesselUnveraendert(t *testing.T) {
	n, g := 0, guidTeil()
	for _, f := range fuenfTeile() {
		pruefeAdressen(t, modellAus("A", f.edm), f.text, f.url)
		pruefeAdressen(t, modellAus("A", f.edm, "G", g.edm), "A="+f.text+",G="+g.text, "A="+f.url+",G="+g.url)
		pruefeAdressen(t, modellAus("G", g.edm, "A", f.edm), "G="+g.text+",A="+f.text, "G="+g.url+",A="+f.url)
		n += 3
	}
	zaehle(t, "Typen mal Stellen", n, 15)
}

// TestSchluesselPaare hält Z4: je <Name>=<Literal> in unveränderter Folge, über die 49 geordneten Paare der sieben Typen und ein
// Tripel mit Namen gegen die alphabetische Folge.
func TestSchluesselPaare(t *testing.T) {
	n := 0
	for _, a := range siebenTeile() {
		for _, b := range siebenTeile() {
			pruefeAdressen(t, modellAus("B", a.edm, "A", b.edm), "B="+a.text+",A="+b.text, "B="+a.url+",A="+b.url)
			n++
		}
	}
	zaehle(t, "geordnete Paare", n, 49)
	s := siebenTeile()
	g, str, z := s[5], s[0], s[6]
	pruefeAdressen(t, modellAus("Z", g.edm, "M", str.edm, "A", z.edm),
		"Z="+g.text+",M="+str.text+",A="+z.text, "Z="+g.url+",M="+str.url+",A="+z.url)
}

// woerter sind alle Zeichenfolgen über alphabet bis zur Länge laenge, die leere eingeschlossen.
func woerter(alphabet string, laenge int) []string {
	out := []string{""}
	for letzte, i := out, 0; i < laenge; i++ {
		var neu []string
		for _, w := range letzte {
			for j := range len(alphabet) {
				neu = append(neu, w+alphabet[j:j+1])
			}
		}
		out, letzte = append(out, neu...), neu
	}
	return out
}

// TestSchluesselZeichenketten hält Z5: Zeichenketten über a ' , = bis Länge 4 als Wert, vor und hinter einem Guid-Teil.
func TestSchluesselZeichenketten(t *testing.T) {
	werte, g := woerter("a',=", 4), guidTeil()
	davor, dahinter := modellAus("S", "Edm.String", "G", g.edm), modellAus("G", g.edm, "S", "Edm.String")
	n := 0
	for _, v := range werte {
		lit := "'" + strings.ReplaceAll(v, "'", "''") + "'"
		pruefeAdressen(t, davor, "S="+lit+",G="+g.text, "S="+lit+",G="+g.url)
		pruefeAdressen(t, dahinter, "G="+g.text+",S="+lit, "G="+g.url+",S="+lit)
		n += 2
	}
	zaehle(t, "Werte", len(werte), 341)
	zaehle(t, "Werte mal Stellen", n, 682)
}

// TestSchluesselOhneZerlegung hält Z6: ohne Teil vom Typ Guid oder Zeitpunkt steht Schluessel unverändert, auch außerhalb der
// Form von Nr. 5: je Typ der fünf, außerhalb der sieben und bei einem Namen ohne Property, als ein Teil und als zwei.
func TestSchluesselOhneZerlegung(t *testing.T) {
	typen := []string{"Edm.String", "Edm.Boolean", "Edm.Int32", "Edm.Int64", "Edm.Decimal", "Edm.Date", "Edm.Double", "Edm.DateTimeOffset(V2)"}
	roh := []string{"01", "TRUE", "1.50", "x,y", "A=", "'a", "guid'x'", "A=1,B=2", "datetime'", "a b", guidWert}
	n := 0
	for _, edm := range typen {
		for _, m := range []model.ServiceModel{
			modellAus("A", edm), modellAus("A", edm, "B", edm), modellMit([]string{"A", "Fehlt"}, prop("A", edm, false)),
		} {
			for _, r := range roh {
				pruefeAdressen(t, m, r, r)
				n++
			}
		}
	}
	pruefeAdressen(t, modellMit(nil, prop("G", "Edm.Guid", false)), "01", "01")
	zaehle(t, "Typen mal Formen mal Schlüssel", n, 8*3*11)
}

// TestSchluesselEinzelUngueltig hält Z7: ein Einzelschlüssel Guid oder Zeitpunkt ohne die Form von Nr. 5 ist ErrUngueltig.
func TestSchluesselEinzelUngueltig(t *testing.T) {
	mengen := []struct {
		edm, gut string
		schlecht []string
	}{
		{"Edm.Guid", guidWert, []string{
			strings.ToUpper(guidWert), guidWert[:35], guidWert + "0", "guid'" + guidWert + "'", "'" + guidWert + "'", guidWert + ",x",
		}},
		{"Edm.DateTimeOffset", "2020-01-02T03:04:05Z", []string{
			"2020-01-02T03:04:05", "2020-01-02T03:04:05.1234Z", "2020-01-02T03:04:05.10Z", "2020-01-02T03:04:05+01:00",
			"datetime'2020-01-02T03:04:05'", "2021-02-30T00:00:00Z", "2020-01-02T03:04:05Z,x",
		}},
	}
	n := 0
	for _, menge := range mengen {
		m := modellAus("K", menge.edm)
		if _, err := schreiber().Adresse(m, wurzel, "S", menge.gut); err != nil {
			t.Fatalf("%s: der gute Schlüssel: %v", menge.edm, err)
		}
		for _, s := range menge.schlecht {
			pruefeUngueltig(t, m, s, menge.gut)
			n++
		}
	}
	zaehle(t, "ungültige Einzelschlüssel", n, 13)
}

// TestSchluesselZusammengesetztUngueltig hält Z8 für die Struktur und die Teile: Name, Folge, Zahl der Teile, Rest, Trenner,
// nicht kanonische Teile und beide Seiten der Grenze von Edm.Decimal.
func TestSchluesselZusammengesetztUngueltig(t *testing.T) {
	m := modellAus("Z", "Edm.Int32", "B", "Edm.Boolean", "D", "Edm.Decimal", "G", "Edm.Guid")
	const z, b, d = "Z=1", "B=true", "D=1.5"
	g := "G=" + guidWert
	gut := z + "," + b + "," + d + "," + g
	pruefeAdressen(t, m, gut, z+","+b+","+d+",G=guid'"+guidWert+"'")
	schlecht := []string{
		// Name fehlt, fremd, anders geschrieben, vertauscht
		"1," + b + "," + d + "," + g, z + ",true," + d + "," + g, "X=1," + b + "," + d + "," + g, "z=1," + b + "," + d + "," + g,
		b + "," + z + "," + d + "," + g,
		// Teil fehlt oder überzählig
		b + "," + d + "," + g, z + "," + b + "," + d, z, gut + ",X=1", z + "," + gut,
		// Rest hinter dem letzten Teil, Trenner, Leerraum, leeres Literal
		gut + "x", gut + ",", gut + "'", "," + gut, "Z=1;" + b + "," + d + "," + g, "Z=1" + b + "," + d + "," + g, "Z = 1," + b + "," + d + "," + g,
		"Z=," + b + "," + d + "," + g,
		// ein Teil nicht kanonisch, an jedem Teil
		"Z=01," + b + "," + d + "," + g, "Z=2147483648," + b + "," + d + "," + g, z + ",B=TRUE," + d + "," + g, z + "," + b + ",D=1.50," + g,
		z + "," + b + "," + d + ",G=" + strings.ToUpper(guidWert), z + "," + b + "," + d + ",G=guid'" + guidWert + "'",
	}
	for _, s := range schlecht {
		pruefeUngueltig(t, m, s, gut)
	}
	zaehle(t, "Verstöße", len(schlecht), 24)

	lang := "1" + strings.Repeat("0", 1023)
	dm := modellAus("D", "Edm.Decimal", "G", "Edm.Guid")
	pruefeAdressen(t, dm, "D="+lang+","+g, "D="+lang+",G=guid'"+guidWert+"'")
	pruefeUngueltig(t, dm, "D="+lang+"0,"+g)
}

// teilMenge sind zu einem Typ die kanonischen Literale mit ihrer Form in der URL und die nicht kanonischen.
type teilMenge struct {
	edm      string
	gut      []string
	url      func(string) string
	schlecht []string
}

// teilMengen führt jeden der sieben Typen, die Zahlen mit beiden Seiten ihrer Grenzen.
func teilMengen() []teilMenge {
	gleich := func(s string) string { return s }
	lang := "1" + strings.Repeat("0", 1023)
	ganz := []string{"", "-0", "00", "01", "-01", "+1", "1.0", "1e1", "1L", " 1", "1 ", "-", "x", "'1'"}
	return []teilMenge{
		{
			"Edm.String", []string{"''", "'a'", "'a''b'", "'x,y=z'", "''''"}, gleich,
			[]string{"", "a", "'", "'a", "a'", "'a'b'", "'a'b", "'''"},
		},
		{
			"Edm.Boolean", []string{"true", "false"}, gleich,
			[]string{"", "TRUE", "True", "FALSE", "1", "0", "tru", "truex", "'true'", " true", "true "},
		},
		{
			"Edm.Int32", []string{"0", "1", "-1", "2147483647", "-2147483648"}, gleich,
			append([]string{"2147483648", "-2147483649"}, ganz...),
		},
		{
			"Edm.Int64", []string{"0", "-1", "2147483648", "-2147483649", "9223372036854775807", "-9223372036854775808"}, gleich,
			append([]string{"9223372036854775808", "-9223372036854775809"}, ganz...),
		},
		{
			"Edm.Decimal", []string{"0", "-1", "1.5", "-0.5", "0.001", lang}, gleich,
			[]string{"", "-0", "00", "01", "1.50", "1.0", "-0.0", ".5", "1.", "+1", "1e2", "1M", "1.5m", " 1", "x", "'1.5'", lang + "0"},
		},
		{
			"Edm.Guid", []string{guidWert, "00000000-0000-0000-0000-000000000000"}, func(s string) string { return "guid'" + s + "'" },
			[]string{
				"", strings.ToUpper(guidWert), guidWert[:35], guidWert + "0", "guid'" + guidWert + "'", "'" + guidWert + "'",
				strings.Replace(guidWert, "-", "0", 1), "g" + guidWert[1:],
			},
		},
		{
			"Edm.DateTimeOffset",
			[]string{"2020-01-02T03:04:05Z", "2020-01-02T03:04:05.123Z", "0001-01-01T00:00:00Z", "9999-12-31T23:59:59.999Z"},
			func(s string) string { return "datetime'" + strings.TrimSuffix(s, "Z") + "'" },
			[]string{
				"", "2020-01-02T03:04:05", "2020-01-02T03:04:05.1234Z", "2020-01-02T03:04:05.10Z", "2020-01-02T03:04:05.0Z",
				"2020-01-02T03:04:05+01:00", "datetime'2020-01-02T03:04:05'", "2021-02-30T00:00:00Z", "0000-01-01T00:00:00Z",
				"2020-01-02t03:04:05Z", "2020-01-02T24:00:00Z",
			},
		},
	}
}

// anStelle hat drei Keys A, B, C: an der Stelle i den Typ edm mit dem Literal lit, an den beiden anderen den Teil nachbar. Es
// liefert das Modell, den Schlüssel und seine Form in der URL mit urlForm an der Stelle i.
func anStelle(i int, edm, lit, urlForm string, nachbar schluesselTeil) (model.ServiceModel, string, string) {
	var paare, text, url []string
	for j, name := range []string{"A", "B", "C"} {
		typ, t, u := nachbar.edm, nachbar.text, nachbar.url
		if j == i {
			typ, t, u = edm, lit, urlForm
		}
		paare, text, url = append(paare, name, typ), append(text, name+"="+t), append(url, name+"="+u)
	}
	return modellAus(paare...), strings.Join(text, ","), strings.Join(url, ",")
}

// TestSchluesselTeilForm hält Z8 je Typ: jeder der sieben Typen steht an jeder der drei Stellen neben zwei Teilen vom Typ Guid
// oder Zeitpunkt; ein kanonisches Literal ergibt die Adresse, jedes nicht kanonische ist ErrUngueltig.
func TestSchluesselTeilForm(t *testing.T) {
	nachbarn := []schluesselTeil{guidTeil(), {"Edm.DateTimeOffset", "2020-01-02T03:04:05Z", "datetime'2020-01-02T03:04:05'"}}
	typen, angenommen, abgewiesen := map[string]bool{}, 0, 0
	for _, menge := range teilMengen() {
		typen[menge.edm] = true
		for _, n := range nachbarn {
			for i := range 3 {
				var gut string
				for _, lit := range menge.gut {
					m, schluessel, url := anStelle(i, menge.edm, lit, menge.url(lit), n)
					pruefeAdressen(t, m, schluessel, url)
					gut = schluessel
					angenommen++
				}
				for _, lit := range menge.schlecht {
					m, schluessel, _ := anStelle(i, menge.edm, lit, "", n)
					pruefeUngueltig(t, m, schluessel, gut)
					abgewiesen++
				}
			}
		}
	}
	zaehle(t, "Typen", len(typen), 7)
	zaehle(t, "kanonische Literale mal Nachbarn mal Stellen", angenommen, 30*2*3)
	zaehle(t, "nicht kanonische Literale mal Nachbarn mal Stellen", abgewiesen, 87*2*3)
}

// TestSchluesselTeilZahlen hält Z8 für die Zahlentypen als Klasse: jede Zeichenfolge über 0 1 5 - . + L bis Länge 4 an jeder
// der drei Stellen neben Guid-Teilen ist an Adresse angenommen genau, wenn der Ausdruck hier sie nennt.
func TestSchluesselTeilZahlen(t *testing.T) {
	const ganz = `^(?:0|-?[1-9][0-9]*)$`
	typen := []struct {
		edm        string
		orakel     *regexp.Regexp
		angenommen int
	}{
		{"Edm.Int32", regexp.MustCompile(ganz), 107},
		{"Edm.Int64", regexp.MustCompile(ganz), 107},
		{"Edm.Decimal", regexp.MustCompile(ganz + `|^-?(?:0|[1-9][0-9]*)\.[0-9]*[1-9]$`), 149},
	}
	rohe := woerter("015-.+L", 4)
	for _, f := range typen {
		angenommen := 0
		for _, r := range rohe {
			soll := f.orakel.MatchString(r)
			if soll {
				angenommen++
			}
			for i := range 3 {
				m, schluessel, url := anStelle(i, f.edm, r, r, guidTeil())
				want := ""
				if soll {
					want = adresseErwartet(url)
				}
				got, err := schreiber().Adresse(m, wurzel, "S", schluessel)
				if got != want || soll != (err == nil) || (!soll && !errors.Is(err, model.ErrUngueltig)) {
					t.Errorf("%s an Stelle %d, %q: %q, %v; will %q", f.edm, i, r, got, err, want)
				}
			}
		}
		zaehle(t, "angenommene Zeichenfolgen "+f.edm, angenommen, f.angenommen)
	}
	zaehle(t, "Zeichenfolgen", len(rohe), 2801)
}

// strukturVerstoesse sind zu den Teilen (Namen und Literale) jeder Verstoß gegen Name, Trenner und Zahl der Teile an der Stelle i.
func strukturVerstoesse(namen, literale []string, i int) []string {
	teile := make([]string, len(namen))
	for j := range namen {
		teile[j] = namen[j] + "=" + literale[j]
	}
	mit := func(ersatz ...string) string {
		neu := append(append(append([]string{}, teile[:i]...), ersatz...), teile[i+1:]...)
		return strings.Join(neu, ",")
	}
	name, lit := namen[i], literale[i]
	var out []string
	// Name: fremd mit gleicher Länge, kürzer, länger, Anfang, Schreibweise, leer, der eines anderen Teils; Teil ohne `<Name>=`
	for _, fremd := range []string{"Xx", "X", name + "x", name[:1], strings.ToLower(name), "", namen[(i+1)%len(namen)]} {
		out = append(out, mit(fremd+"="+lit))
	}
	out = append(out, mit(lit))
	// Zeichen zwischen Name und Literal, Rest hinter dem Literal
	out = append(out, mit(name+":"+lit), mit(name+"=="+lit), mit(name+" ="+lit), mit(name+"= "+lit), mit(teile[i]+"x"), mit(teile[i]+" "))
	// Teil fehlt, doppelt, ein fremder davor
	out = append(out, mit(), mit(teile[i], teile[i]), mit("Xx=1", teile[i]))
	// Trenner vor dem Teil
	if i > 0 {
		for _, trenner := range []string{"", ";", ",,", " ,", ", "} {
			out = append(out, strings.Join(teile[:i], ",")+trenner+strings.Join(teile[i:], ","))
		}
	}
	// Namen mit einem späteren Teil vertauscht
	for j := i + 1; j < len(namen); j++ {
		neu := append([]string{}, teile...)
		neu[i], neu[j] = namen[j]+"="+literale[i], namen[i]+"="+literale[j]
		out = append(out, strings.Join(neu, ","))
	}
	return out
}

// strukturSchluessel sind zu anzahl Teilen die geprüften Typfolgen: eine gemischte und, je Stelle, lauter Guid-Teile mit einer
// Zeichenkette an dieser Stelle (ein fehlender Trenner ist allein hinter einer Zeichenkette zu sehen).
func strukturSchluessel(anzahl int) [][]schluesselTeil {
	text := schluesselTeil{"Edm.String", "'a'", "'a'"}
	gemischt := []schluesselTeil{guidTeil(), {"Edm.Int32", "7", "7"}, text, siebenTeile()[6]}
	out := [][]schluesselTeil{gemischt[:anzahl]}
	for p := range anzahl {
		folge := make([]schluesselTeil, anzahl)
		for j := range folge {
			folge[j] = guidTeil()
		}
		folge[p] = text
		out = append(out, folge)
	}
	return out
}

// TestSchluesselStrukturJeStelle hält Z8 für Name, Trenner und Zahl der Teile an jeder Stelle eines Schlüssels aus 2, 3 und 4
// Teilen.
func TestSchluesselStrukturJeStelle(t *testing.T) {
	namen := []string{"Id", "Nr", "Zt", "Gd"}
	n := 0
	for anzahl := 2; anzahl <= len(namen); anzahl++ {
		for _, folge := range strukturSchluessel(anzahl) {
			var paare, literale, text, url []string
			for j, teil := range folge {
				paare = append(paare, namen[j], teil.edm)
				literale = append(literale, teil.text)
				text = append(text, namen[j]+"="+teil.text)
				url = append(url, namen[j]+"="+teil.url)
			}
			m, gut := modellAus(paare...), strings.Join(text, ",")
			pruefeAdressen(t, m, gut, strings.Join(url, ","))
			for i := range anzahl {
				for _, s := range strukturVerstoesse(namen[:anzahl], literale, i) {
					pruefeUngueltig(t, m, s, gut)
					n++
				}
			}
		}
	}
	zaehle(t, "Verstöße je Stelle", n, 3*40+4*64+5*89)
}

// tupel sind alle Folgen der Länge n über die Indizes 0 bis basis-1.
func tupel(basis, n int) [][]int {
	out := [][]int{{}}
	for range n {
		var neu [][]int
		for _, t := range out {
			for i := range basis {
				neu = append(neu, append(append([]int{}, t...), i))
			}
		}
		out = neu
	}
	return out
}

// TestSchluesselTeilNachbarn hält Z8 je Typ und Nachbar: jede Folge von 2 und von 3 der sieben Typen mit einem Teil vom Typ Guid
// oder Zeitpunkt; die kanonischen Teile ergeben die Adresse, ein nicht kanonisches Literal an jeder Stelle ist an Adresse
// ErrUngueltig.
func TestSchluesselTeilNachbarn(t *testing.T) {
	mengen := teilMengen()
	namen := []string{"A", "B", "C"}
	folgen, abgewiesen := 0, 0
	for anzahl := 2; anzahl <= len(namen); anzahl++ {
		for _, folge := range tupel(len(mengen), anzahl) {
			var paare []string
			zerlegt := false
			for j, k := range folge {
				paare = append(paare, namen[j], mengen[k].edm)
				zerlegt = zerlegt || mengen[k].edm == "Edm.Guid" || mengen[k].edm == "Edm.DateTimeOffset"
			}
			if !zerlegt {
				continue
			}
			folgen++
			m := modellAus(paare...)
			teile := func(an int, lit string, form func(teilMenge, string) string) string {
				out := make([]string, len(folge))
				for j, k := range folge {
					l := mengen[k].gut[0]
					if j == an {
						l = lit
					}
					out[j] = namen[j] + "=" + form(mengen[k], l)
				}
				return strings.Join(out, ",")
			}
			roh := func(_ teilMenge, l string) string { return l }
			want := adresseErwartet(teile(-1, "", func(k teilMenge, l string) string { return k.url(l) }))
			if got, err := schreiber().Adresse(m, wurzel, "S", teile(-1, "", roh)); err != nil || got != want {
				t.Errorf("%v: %q, %v; will %q", paare, got, err, want)
			}
			for i, k := range folge {
				for _, lit := range mengen[k].schlecht {
					s := teile(i, lit, roh)
					if got, err := schreiber().Adresse(m, wurzel, "S", s); !errors.Is(err, model.ErrUngueltig) || got != "" {
						t.Errorf("%v, %q: %q, %v; will ErrUngueltig", paare, s, got, err)
					}
					abgewiesen++
				}
			}
		}
	}
	zaehle(t, "Folgen mit Guid oder Zeitpunkt", folgen, 24+218)
	zaehle(t, "nicht kanonische Teile", abgewiesen, 538+7689)
}

// TestSchluesselZeichenkettenForm hält Z8 für die Zeichenkette: jede Zeichenfolge über a ' , = bis Länge 4 roh an der Stelle des
// Literals ist angenommen genau bei ', Inhalt mit verdoppeltem ', ' (Orakel: der Ausdruck hier), vor und hinter einem Guid-Teil.
func TestSchluesselZeichenkettenForm(t *testing.T) {
	orakel := regexp.MustCompile(`^'(?:[^']|'')*'$`)
	g := guidTeil()
	davor, dahinter := modellAus("S", "Edm.String", "G", g.edm), modellAus("G", g.edm, "S", "Edm.String")
	rohe := woerter("a',=", 4)
	angenommen, abgewiesen := 0, 0
	for _, r := range rohe {
		a, b := "S="+r+",G="+g.text, "G="+g.text+",S="+r
		if orakel.MatchString(r) {
			pruefeAdressen(t, davor, a, "S="+r+",G="+g.url)
			pruefeAdressen(t, dahinter, b, "G="+g.url+",S="+r)
			angenommen++
			continue
		}
		pruefeUngueltig(t, davor, a)
		pruefeUngueltig(t, dahinter, b)
		abgewiesen++
	}
	zaehle(t, "Zeichenfolgen", len(rohe), 341)
	zaehle(t, "angenommen", angenommen, 14)
	zaehle(t, "abgewiesen", abgewiesen, 327)
}

// TestSchluesselOhneForm hält Z9: neben einem Guid-Teil hat ein Schlüsselname ohne Property und eine Schlüssel-Property mit
// Typ außerhalb der sieben keine Form.
func TestSchluesselOhneForm(t *testing.T) {
	aussen := []string{
		"Edm.Date", "Edm.Double", "Edm.DateTimeOffset(V2)", "Edm.Binary", "Edm.Byte", "Edm.Int16", "Edm.SByte", "Edm.Single", "Edm.Time", "",
	}
	davor, dahinter := "X=1,G="+guidWert, "G="+guidWert+",X=1"
	n := 0
	for _, edm := range aussen {
		pruefeUngueltig(t, modellAus("X", edm, "G", "Edm.Guid"), davor)
		pruefeUngueltig(t, modellAus("G", "Edm.Guid", "X", edm), dahinter)
		n += 2
	}
	pruefeUngueltig(t, modellMit([]string{"X", "G"}, prop("G", "Edm.Guid", false)), davor)
	pruefeUngueltig(t, modellMit([]string{"G", "X"}, prop("G", "Edm.Guid", false)), dahinter)
	zaehle(t, "Typen außerhalb mal Stellen", n, 20)
}

// TestSchluesselKeysJeTyp hält Z10: bei __metadata.uri gelten die Keys des Typs der Entity, bei Adresse die des Typs des Sets;
// beide Richtungen, mit Basis- und abgeleiteter Entity in derselben Collection.
func TestSchluesselKeysJeTyp(t *testing.T) {
	mitGUID, ohne := adresseErwartet("guid'"+guidWert+"'"), adresseErwartet(guidWert)
	faelle := []struct {
		name, a, b                       string
		adresse, uriBasis, uriAbgeleitet string
	}{
		{"Guid allein im abgeleiteten Typ", "Edm.String", "Edm.Guid", ohne, ohne, mitGUID},
		{"Guid allein im Typ des Sets", "Edm.Guid", "Edm.String", mitGUID, mitGUID, ohne},
	}
	for _, f := range faelle {
		props := []model.Property{prop("A", f.a, false), prop("B", f.b, false)}
		m := model.NeuesServiceModel("2.0", []string{"Ns"}, []model.EntityType{
			{Name: "Ns.Basis", Keys: []string{"A"}, Properties: props},
			{Name: "Ns.Ab", BaseType: "Ns.Basis", Keys: []string{"B"}, Properties: props},
		}, []model.EntitySet{{Name: "S", EntityType: "Ns.Basis"}}, nil)
		if got, err := schreiber().Adresse(m, wurzel, "S", guidWert); err != nil || got != f.adresse {
			t.Errorf("%s: Adresse %q, %v; will %q", f.name, got, err, f.adresse)
		}
		for typ, want := range map[string]string{"Ns.Basis": f.uriBasis, "Ns.Ab": f.uriAbgeleitet} {
			zl := neuesZiel()
			an := model.EntityAntwort{Wurzel: wurzel, Set: "S", Entity: entitaet(typ, guidWert)}
			if _, err := schreiber().SchreibeEntity(context.Background(), zl, m, an); err != nil || uriVon(zl.body()) != want {
				t.Errorf("%s: Entity %s %q, %v; will %q", f.name, typ, uriVon(zl.body()), err, want)
			}
		}
		zc := neuesZiel()
		an := model.CollectionAntwort{Wurzel: wurzel, Set: "S", Entities: []model.Entity{entitaet("Ns.Basis", guidWert), entitaet("Ns.Ab", guidWert)}}
		if _, err := schreiber().SchreibeCollection(context.Background(), zc, m, an); err != nil {
			t.Fatalf("%s: Collection: %v", f.name, err)
		}
		_, zweite, _ := strings.Cut(zc.body(), `"uri":`)
		if uriVon(zc.body()) != f.uriBasis || uriVon(zweite) != f.uriAbgeleitet {
			t.Errorf("%s: Collection %s", f.name, zc.body())
		}
	}
}
