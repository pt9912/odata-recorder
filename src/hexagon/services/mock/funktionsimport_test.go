package mock_test

import (
	"reflect"
	"slices"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/inbound"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
)

// fiNamen sind die Namen, die der Bericht im Aufbau als Funktionsimporte führt; der letzte ist auch ein Entity-Set.
func fiNamen() []string { return []string{"TopProducts", "Zweiter", setProducts} }

// fiUmg ist der Aufbau des Lesens, dessen Metadatenleser im Bericht die Funktionsimporte führt.
func fiUmg(t *testing.T) *umg {
	t.Helper()
	u := leseUmg(t)
	u.c.mc.bericht = model.ValidierungsBericht{Funde: []model.Fund{}, Funktionsimporte: fiNamen()}
	return u
}

// fiArt ist eine Form der Ressource: /Name, /Name(1), /Name/$count.
type fiArt struct {
	name  string
	art   model.RessourcenArt
	teile []model.SchluesselTeil
}

func fiArten() []fiArt {
	return []fiArt{
		{name: "Collection", art: model.RessourceMenge},
		{name: "Entity", art: model.RessourceEntity, teile: []model.SchluesselTeil{zahl("", "1")}},
		{name: "Anzahl", art: model.RessourceAnzahl},
	}
}

// fiOptionen sind die Formen der Query, wie der URL-Leser sie liefert.
func fiOptionen() map[string]model.Optionen {
	return map[string]model.Optionen{
		"ohne":              {},
		"eigener Parameter": {Sonstige: []model.SonstigeOption{{Name: "anzahl", Wert: "1"}}},
		"$top":              {Top: model.ZahlOption{Gesetzt: true, Wert: 1}},
		"$filter":           {Filter: filterOpt(nameGleich("a"))},
		"$select":           {Select: &model.SelectOption{Namen: []string{"Name"}}},
	}
}

func (u *umg) fiRufe(methode string) (inbound.Antwort, error) {
	u.t.Helper()
	return u.rufe(anfrage(methode, dienstRoot+"/x"))
}

// TestFunktionsimportAbgewiesen hält Z5 (SPEC-174 Nr. 7): GET und HEAD auf jeden Namen eines Funktionsimports sind in jeder
// Form der Ressource und der Query ODR-E6001 (501); nach dem Lesen der Metadaten ruft der Dienst keinen Port mehr (weder
// Coverage noch Entities, kein Schreiber, keine Transaktion), der Strom ist einmal zu, der Zustand bleibt und der Span
// behält den Platzhalter. Methode 2 × Name 2 × Art 3 × Query 5 × strikt 2 = 120.
func TestFunktionsimportAbgewiesen(t *testing.T) {
	aufrufe := []string{"URL.ParseURL", "Workspaces.Get", "Metadaten.Get", "Blobs.Open", "MetadatenCodec.ParseMetadata"}
	n := 0
	for _, methode := range []string{"GET", "HEAD"} {
		for _, name := range []string{"TopProducts", "Zweiter"} {
			for _, a := range fiArten() {
				for query, opt := range fiOptionen() {
					for _, strikt := range []bool{false, true} {
						n++
						kontext := methode + " " + name + " " + a.name + " " + query
						u := fiUmg(t)
						u.k.StrictCoverage = strikt
						u.co.setze(baselineID, name, model.CoverageComplete)
						u.ressource(a.art, name, opt, a.teile...)
						vorher := u.en.inhalt()
						_, err := u.fiRufe(methode)
						_ = erwarteFehler(t, kontext, err, model.CodeE6001)
						if ops := u.p.ops(); !slices.Equal(ops, aufrufe) {
							t.Errorf("%s: Aufrufe %v, erwartet %v", kontext, ops, aufrufe)
						}
						if s := u.bl.strome(); len(s) != 1 || s[0].geschlossen() != 1 {
							t.Errorf("%s: Strom nicht genau einmal geschlossen", kontext)
						}
						if nachher := u.en.inhalt(); !reflect.DeepEqual(nachher, vorher) || u.ws.revision(wsID) != 0 {
							t.Errorf("%s: Zustand geändert", kontext)
						}
						erwarteSpan(t, kontext, u, "_.", "nicht_gelesen", 0)
					}
				}
			}
		}
	}
	if n != 120 || len(fiOptionen()) != 5 || len(fiArten()) != 3 {
		t.Errorf("%d Fälle, erwartet 120", n)
	}
}

// TestFunktionsimportAndererName hält Z6 (SPEC-174 Nr. 7, SPEC-196 Nr. 2): ein Name, der weder Set noch Funktionsimport
// ist, auch in anderer Schreibweise, mit Anfang oder Verlängerung eines Namens, bleibt ODR-E6008. Name 9 × Art 3 = 27.
func TestFunktionsimportAndererName(t *testing.T) {
	namen := []string{"Unbekannt", "topproducts", "TOPPRODUCTS", "topProducts", "TopProduct", "TopProductsX", "TopProducts ", " TopProducts", "zweiter"}
	n := 0
	for _, name := range namen {
		for _, a := range fiArten() {
			n++
			u := fiUmg(t)
			u.ressource(a.art, name, model.Optionen{}, a.teile...)
			_, err := u.fiRufe("GET")
			_ = erwarteFehler(t, name+" "+a.name, err, model.CodeE6008)
		}
	}
	if n != 27 {
		t.Errorf("%d Fälle, erwartet 27", n)
	}
}

// TestFunktionsimportVersionVierBleibt hält N1 und „der Dienst verzweigt nicht nach der Version“ (SPEC-174 Nr. 7): ein Bericht
// mit dem Fund `konstrukt` `FunctionImport` und leerem Feld `Funktionsimporte`, wie ihn der Leser der Version 4.0 liefert,
// lässt ODR-E6008; der Dienst liest die Namen nie aus den Funden. Methode 2 × Art 3 = 6.
func TestFunktionsimportVersionVierBleibt(t *testing.T) {
	n := 0
	for _, methode := range []string{"GET", "HEAD"} {
		for _, a := range fiArten() {
			n++
			u := fiUmg(t)
			u.c.mc.bericht = model.ValidierungsBericht{Funde: []model.Fund{
				{Art: model.FundKonstrukt, Ort: "N.Container/TopProducts", Name: "FunctionImport"},
				{Art: model.FundKonstrukt, Ort: "N.Container/Zweiter", Name: "FunctionImport"},
			}}
			u.ressource(a.art, "TopProducts", model.Optionen{}, a.teile...)
			_, err := u.fiRufe(methode)
			_ = erwarteFehler(t, methode+" "+a.name, err, model.CodeE6008)
		}
	}
	if n != 6 {
		t.Errorf("%d Fälle, erwartet 6", n)
	}
}

// TestFunktionsimportSetGehtVor hält Z7 (SPEC-174 Nr. 7): führt das Modell ein Entity-Set desselben Namens, beantwortet der
// Dienst das Set mit Coverage und Entities. Methode 2 × Art 3 = 6.
func TestFunktionsimportSetGehtVor(t *testing.T) {
	n := 0
	for _, methode := range []string{"GET", "HEAD"} {
		for _, a := range fiArten() {
			n++
			u := fiUmg(t)
			u.ressource(a.art, setProducts, model.Optionen{}, a.teile...)
			antwort, err := u.fiRufe(methode)
			if err != nil {
				t.Errorf("%s %s: %v", methode, a.name, err)
				continue
			}
			lies(t, antwort)
			lesend := u.p.anzahl("Entities.Get") + u.p.anzahl("Entities.ListSet")
			if antwort.Status != 200 || lesend != 1 {
				t.Errorf("%s %s: Status %d, %d Lesezugriffe, erwartet 200 und 1", methode, a.name, antwort.Status, lesend)
			}
		}
	}
	if n != 6 {
		t.Errorf("%d Fälle, erwartet 6", n)
	}
}

// TestFunktionsimportRang hält Z8 (SPEC-174 Nr. 4, 7): Fehler der URL (auch eine ungültige Option neben dem Funktionsimport),
// der Methode, des Workspace und der Metadaten gehen dem Funktionsimport vor.
func TestFunktionsimportRang(t *testing.T) {
	urlFehler := func(err error) func(u *umg, a *inbound.Anfrage) {
		return func(u *umg, _ *inbound.Anfrage) {
			u.c.url.f = func(string, string) (model.ODataURL, error) { return model.ODataURL{}, err }
		}
	}
	faelle := []struct {
		name string
		code model.Code
		bau  func(u *umg, a *inbound.Anfrage)
	}{
		{"URL ungültig", model.CodeE6005, urlFehler(&model.URLFehler{Ursache: model.URLSegment})},
		{"URL Kompatibilität", model.CodeE6006, urlFehler(&model.KompatFehler{Ursache: model.KompatOption})},
		{"Methode nur lesend", model.CodeE6006, func(u *umg, a *inbound.Anfrage) {
			a.Methode = "POST"
			u.k.Dienste[0].Codecs = u.c.satz(true, "2.0")
		}},
		{"Methode unbekannt", model.CodeE6002, func(_ *umg, a *inbound.Anfrage) { a.Methode = "OPTIONS" }},
		{"Zuordnung fehlt", model.CodeE5003, func(_ *umg, a *inbound.Anfrage) { delete(a.Header, headerName) }},
		{"Workspace unbekannt", model.CodeE7001, func(u *umg, _ *inbound.Anfrage) { u.ws.entferne(wsID) }},
		{"Service unbekannt", model.CodeE5005, func(u *umg, _ *inbound.Anfrage) { u.md.entferne(dienstID) }},
		{"Blob fehlt", model.CodeE3001, func(u *umg, _ *inbound.Anfrage) { u.p.setzeFehler("Blobs.Open", outbound.ErrBlobFehlt) }},
		{"Metadaten ungültig", model.CodeE6004, func(u *umg, _ *inbound.Anfrage) {
			u.p.setzeFehler("MetadatenCodec.ParseMetadata", model.ErrMetadatenUngueltig)
		}},
	}
	n := 0
	for _, f := range faelle {
		for _, a := range fiArten() {
			n++
			u := fiUmg(t)
			u.ressource(a.art, "TopProducts", model.Optionen{}, a.teile...)
			anf := anfrage("GET", dienstRoot+"/x")
			f.bau(u, &anf)
			_, err := u.rufe(anf)
			_ = erwarteFehler(t, f.name+" "+a.name, err, f.code)
		}
	}
	if n != 27 {
		t.Errorf("%d Fälle, erwartet 27", n)
	}
}

// TestFunktionsimportJeAufruf hält Z8 und die Zelle „Wiederholung“ (SPEC-174 Nr. 7, SPEC-195 Nr. 12): ein leeres Feld lässt
// ODR-E6008, und derselbe Dienst entscheidet je Aufruf allein nach dem Bericht dieses Aufrufs.
func TestFunktionsimportJeAufruf(t *testing.T) {
	for _, a := range fiArten() {
		u := fiUmg(t)
		u.ressource(a.art, "TopProducts", model.Optionen{}, a.teile...)
		m := u.mocker()
		folge := []struct {
			namen []string
			code  model.Code
		}{{nil, model.CodeE6008}, {fiNamen(), model.CodeE6001}, {fiNamen(), model.CodeE6001}, {[]string{}, model.CodeE6008}, {[]string{"Zweiter"}, model.CodeE6008}}
		for i, s := range folge {
			u.c.mc.bericht = model.ValidierungsBericht{Funktionsimporte: s.namen}
			_, err := m.Mock(u.ctx, anfrage("GET", dienstRoot+"/x"))
			_ = erwarteFehler(t, a.name+" Aufruf "+string(rune('1'+i)), err, s.code)
		}
	}
}
