package jsoncodecv2_test

import (
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// eVerstossDeuten ist einer der neun Verstöße des Deutens am Set Sts (E15): Ursache, Name des Mitglieds an den Stellen a und b,
// Wert und Ort relativ zur Entity.
type eVerstossDeuten struct {
	ursache model.EingabeUrsache
	name    [2]string
	wert    string
	ort     [2]string
}

func eVerstoesseDeuten() []eVerstossDeuten {
	v := func(u model.EingabeUrsache, a, b, wert string) eVerstossDeuten {
		return eVerstossDeuten{u, [2]string{a, b}, wert, [2]string{"/" + a, "/" + b}}
	}
	return []eVerstossDeuten{
		v(model.EingabeUnbekannteProperty, "ax", "bx", "1"),
		v(model.EingabeTyp, "an", "bn", `"s"`),
		v(model.EingabeWert, "an", "bn", "1.5"),
		v(model.EingabeNull, "ap", "bp", "null"),
		v(model.EingabePropertyTyp, "ad", "bd", "1"),
		v(model.EingabeNavigation, "av", "bv", "{}"),
		v(model.EingabeSchluessel, "Id", "Id", `"a`+esc("0000")+`b"`),
		{model.EingabeODataTyp, [2]string{"__metadata", "__metadata"}, `{"type":5}`, [2]string{eTypOrt, eTypOrt}},
		{model.EingabeStruktur, [2]string{"__metadata", "__metadata"}, "5", [2]string{"/__metadata", "/__metadata"}},
	}
}

func (v eVerstossDeuten) member(i int) []string { return []string{v.name[i], v.wert} }

func (v eVerstossDeuten) metadata() bool { return v.name[0] == "__metadata" }

// TestEingabeLesenVorDeuten hält das Paar „Verstoß des Lesens hinten, des Deutens vorn“: jeder Verstoß des Lesens geht jedem des
// Deutens vor. Menge 5 Ursachen des Lesens × 9 Verstöße × 2 Hüllen = 90.
func TestEingabeLesenVorDeuten(t *testing.T) {
	n := 0
	for _, h := range eHuellen() {
		for _, d := range eVerstoesseDeuten() {
			for _, l := range eLesenAusloeserListe() {
				body, g := l.body(eQuote(d.name[0]) + ":" + d.wert)
				a := eA("Sts", eArten()[n%3], h.body(body))
				a.grenze = g + int64(len(h.body("")))
				got, err := a.los()
				eFehler(t, string(d.ursache)+" vor "+string(l.ursache), got, err, l.ursache, "")
				n++
			}
		}
	}
	if n != 90 {
		t.Errorf("Menge %d, erwartet 90", n)
	}
}

// TestEingabeRangfolge hält E15: `__metadata` vor jedem Mitglied, wo es auch steht, sonst der erste Verstoß im Dokument, kein
// Vorrang einer Klasse, `fehlend` zuletzt. Menge 81 geordnete Paare (2 unmöglich: `odata_typ` und `struktur` teilen den Namen
// `__metadata`; 3 mit gleichem einmaligen Namen bilden ein Mitglied) × 2 Hüllen, dazu 9 × 2 Arten × 2 Hüllen Verstoß und `fehlend`.
func TestEingabeRangfolge(t *testing.T) {
	vs := eVerstoesseDeuten()
	paare, unmoeglich, n := 0, 0, 0
	for _, h := range eHuellen() {
		for i, a := range vs {
			for j, b := range vs {
				paare++
				mitglieder := a.member(0)
				switch {
				case a.name[0] == b.name[1] && i != j:
					unmoeglich++
					continue
				case a.name[0] != b.name[1]:
					mitglieder = append(mitglieder, b.member(1)...)
				}
				ursache, ort := a.ursache, a.ort[0]
				if b.metadata() && !a.metadata() {
					ursache, ort = b.ursache, b.ort[1]
				}
				got, err := eA("Sts", eArten()[n%3], h.body(eObj(mitglieder...))).los()
				eFehler(t, string(a.ursache)+" vor "+string(b.ursache)+" "+h.name, got, err, ursache, h.ort(ort))
				n++
			}
		}
	}
	if paare != 162 || unmoeglich != 4 || n != 158 {
		t.Errorf("Paare %d, unmöglich %d, geprüft %d", paare, unmoeglich, n)
	}
	for _, h := range eHuellen() {
		for _, v := range vs {
			for _, art := range []model.EingabeArt{model.EingabePost, model.EingabePut} {
				got, err := eA("Sts", art, h.body(eObj(v.member(0)...))).los()
				eFehler(t, string(v.ursache)+" und fehlend "+string(art), got, err, v.ursache, h.ort(v.ort[0]))
				n++
			}
		}
	}
	if n != 158+36 {
		t.Errorf("Menge %d, erwartet 194", n)
	}
}

// TestEingabeRangfolgeAmMitglied hält die Paare am selben Namen und am selben Mitglied: doppelter Name mit ungültigem Wert ist
// `doppelter_name`; eine Property nicht unterstützten Typs mit `null` an einer nicht nullbaren ist `property_typ`. Menge 2 × 3 × 2.
func TestEingabeRangfolgeAmMitglied(t *testing.T) {
	for _, h := range eHuellen() {
		for _, art := range eArten() {
			got, err := eA("Sts", art, h.body(`{"an":"s","an":1.5}`)).los()
			eFehler(t, "doppelter Name mit ungültigem Wert", got, err, model.EingabeDoppelterName, "")
			got, err = eA("Rs", art, h.body(`{"Id":1,"U0":null}`)).los()
			eFehler(t, "property_typ und null", got, err, model.EingabePropertyTyp, h.ort("/U0"))
		}
	}
}

// TestEingabeStellen hält E15 für die Achse Stelle: derselbe Verstoß an jeder Stelle der Mitgliederliste (einziges, erstes,
// mittleres, letztes) mit dem Ort der Stelle. Menge 9 × 4 × 3 × 2 = 216.
func TestEingabeStellen(t *testing.T) {
	n := 0
	for _, h := range eHuellen() {
		for _, v := range eVerstoesseDeuten() {
			m := v.member(0)
			stellen := [][]string{
				m, append(append([]string{}, m...), "n2", "1", "n3", "2"),
				append(append([]string{"n1", "1"}, m...), "n3", "2"), append([]string{"n1", "1", "n2", "2"}, m...),
			}
			for s, paare := range stellen {
				for _, art := range eArten() {
					got, err := eA("Sts", art, h.body(eObj(paare...))).los()
					eFehler(t, string(v.ursache)+" Stelle "+eP(s)+" "+h.name, got, err, v.ursache, h.ort(v.ort[0]))
					n++
				}
			}
		}
	}
	if n != 216 {
		t.Errorf("Menge %d, erwartet 216", n)
	}
}

// eNullwertFall ist ein Fehlerfall, in dem der Leser schon Properties gelesen hat, bevor der Verstoß kommt.
type eNullwertFall struct {
	ursache   model.EingabeUrsache
	ort       string
	set, body string
	art       model.EingabeArt
}

// eNullwertFaelle haben je erreichbarer Ursache (17; `offen` und `bind` kommen in V2 nie vor) einen Body mit gültigen Mitgliedern
// vor dem Verstoß.
func eNullwertFaelle() []eNullwertFall {
	gut := `"K":1,"P0":"x","P1":true,"P2":7,"P3":8,"P4":9.5,"P5":"` + eGUID + `"`
	patch, post := model.EingabePatch, model.EingabePost
	return []eNullwertFall{
		{model.EingabeSyntax, "", "Zs", `{` + gut + `,"Q0":x}`, patch},
		{model.EingabeKodierung, "", "Zs", `{` + gut + `,"Q0":"` + "\xff" + `"}`, patch},
		{model.EingabeTiefe, "", "Zs", `{` + gut + `,"Q0":` + strings.Repeat("[", 513) + `}`, patch},
		{model.EingabeDoppelterName, "", "Zs", `{` + gut + `,"K":2}`, patch},
		{model.EingabeZuGross, "", "Zs", `{` + gut + `}` + strings.Repeat(" ", 20), patch},
		{model.EingabeContentType, "", "Zs", `{` + gut + `}`, patch},
		{model.EingabeStruktur, "/__metadata", "Zs", `{` + gut + `,"__metadata":[]}`, patch},
		{model.EingabeODataTyp, eTypOrt, "Zs", `{` + gut + `,"__metadata":{"type":"Ns.X"}}`, patch},
		{model.EingabeUnbekannteProperty, "/zz", "Zs", `{` + gut + `,"zz":1}`, patch},
		{model.EingabeTyp, "/Q0", "Zs", `{` + gut + `,"Q0":5}`, patch},
		{model.EingabeWert, "/Q3", "Zs", `{` + gut + `,"Q3":1.5}`, patch},
		{model.EingabeNull, "/P6", "Zs", `{` + gut + `,"P6":null}`, patch},
		{model.EingabeZahlZuLang, "/Q4", "Zs", `{` + gut + `,"Q4":1e1024}`, patch},
		{model.EingabeSchluessel, "/Id", "Sts", `{"n1":1,"Id":"a` + esc("0000") + `"}`, patch},
		{model.EingabeFehlend, "/P6", "Zs", `{` + gut + `}`, post},
		{model.EingabePropertyTyp, "/ad", "Sts", `{"n1":1,"ad":1}`, patch},
		{model.EingabeNavigation, "/av", "Sts", `{"n1":1,"av":{}}`, patch},
	}
}

// TestEingabeNullwertBeiFehler hält E14: bei jedem Fehler ist das Ergebnis der Nullwert, auch nach gelesenen Properties; je
// erreichbarer Ursache Klasse, Code und genau eine Sentinel (eFehler). Die Zählung hält die Menge gegen model.AlleEingabeUrsachen.
func TestEingabeNullwertBeiFehler(t *testing.T) {
	gesehen := map[model.EingabeUrsache]bool{}
	for _, h := range eHuellen() {
		for _, f := range eNullwertFaelle() {
			a := eA(f.set, f.art, h.body(f.body))
			switch f.ursache {
			case model.EingabeContentType:
				a.ct = []string{"application/atom+xml"}
			case model.EingabeZuGross:
				a.grenze = int64(len(h.body(f.body))) - 10
			}
			got, err := a.los()
			ort := f.ort
			if ort != "" {
				ort = h.ort(ort)
			}
			eFehler(t, string(f.ursache)+" "+h.name, got, err, f.ursache, ort)
			gesehen[f.ursache] = true
		}
	}
	for _, u := range model.AlleEingabeUrsachen() {
		if !gesehen[u] && u != model.EingabeOffen && u != model.EingabeBind {
			t.Errorf("Ursache %s ohne Fall", u)
		}
	}
	if len(gesehen) != 17 {
		t.Errorf("Ursachen %d, erwartet 17", len(gesehen))
	}
}

// TestEingabeFehlerEnthaeltKeinenWert hält E14: in keinem Fehlerfall steht ein Wert des Bodys im Text.
func TestEingabeFehlerEnthaeltKeinenWert(t *testing.T) {
	g := `"GEHEIM-7"`
	faelle := []struct{ set, body string }{
		{"Zs", `{"K":1,"P2":` + g + `}`}, {"Zs", `{"K":1,"P3":` + g + `}`}, {"Zs", `{"K":1,"P5":` + g + `}`}, {"Zs", `{"K":1,"P6":` + g + `}`},
		{"Zs", `{"K":` + g + `}`}, {"Zs", `{"__metadata":{"type":` + g + `}}`}, {"Zs", `{"__metadata":` + g + `}`},
		{"Sts", `{"Id":"GEHEIM-7` + esc("0000") + `"}`}, {"Sts", `{"ad":` + g + `}`}, {"Sts", `{"av":` + g + `}`}, {"Sts", `{"ax":` + g + `}`},
		{"Sts", `{"an":` + g + `}`}, {"Sts", `{"n1":1,"n1":` + g + `}`}, {"Sts", `{"n1":x` + g + `}`},
	}
	for _, f := range faelle {
		for _, art := range eArten() {
			_, err := eA(f.set, art, f.body).los()
			if err == nil || strings.Contains(err.Error(), "GEHEIM-7") {
				t.Errorf("%s: Fehler %v ohne Wert des Bodys erwartet", f.body, err)
			}
		}
	}
}
