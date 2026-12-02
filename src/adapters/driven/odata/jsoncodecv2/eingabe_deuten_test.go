package jsoncodecv2_test

import (
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

const eTypOrt = "/__metadata/type"

// eID1 ist das Ergebnis eines Bodys, der allein `Id` 1 nennt.
func eID1(typ string) model.EntityEingabe {
	return model.EntityEingabe{Typ: typ, Schluessel: "1", Properties: []model.PropertyWert{pw("Id", model.ArtInt32, "1")}}
}

// TestEingabeWurzel hält E7: die Wurzel ist ein Objekt, sonst `struktur` mit leerem Ort, für jeden der sechs anderen JSON-Typen;
// auch ein Array von Sätzen. Menge 7 × 3 + `{}` × 3.
func TestEingabeWurzel(t *testing.T) {
	n := 0
	for _, w := range []string{"[]", `[{"Id":1}]`, `"s"`, "0", "true", "false", "null"} {
		for _, art := range eArten() {
			got, err := eA("Mitten", art, w).los()
			eFehler(t, "Wurzel "+w, got, err, model.EingabeStruktur, "")
			n++
		}
	}
	for _, art := range eArten() {
		got, err := eA("Mitten", art, "{}").los()
		eMitteLeer(t, "{}", art, got, err, "/Id")
		n++
	}
	if n != 24 {
		t.Errorf("Menge %d, erwartet 24", n)
	}
}

// eHuellenFall ist eine Form von E8 mit absoluter Erwartung: Ergebnis bei jeder Art oder Ursache und Ort.
type eHuellenFall struct {
	set, body string
	ursache   model.EingabeUrsache
	ort       string
	soll      model.EntityEingabe
}

// eHuellenFaelle sind die Formen von E8 (SPEC-172 Nr. 8 d): die Hülle fällt nur als einziges Mitglied mit einem Objekt an einem
// Typ ohne Mitglied `d`, und nur einmal.
func eHuellenFaelle() []eHuellenFall {
	unb := model.EingabeUnbekannteProperty
	out := []eHuellenFall{
		{"Mitten", `{"d":{"Id":1}}`, "", "", eID1("Ns.Mitte")},
		{"Mitten", `{"d":{"Id":1},"Id":1}`, unb, "/d", model.EntityEingabe{}},
		{"Mitten", `{"Id":1,"d":{"Id":1}}`, unb, "/d", model.EntityEingabe{}},
		{"Mitten", `{"d":{"d":{}}}`, unb, "/d/d", model.EntityEingabe{}},
		{"Mitten", `{"d":{"Id":1,"d":{"Id":1}}}`, unb, "/d/d", model.EntityEingabe{}},
		{"DP", `{"d":{"Id":1}}`, model.EingabeTyp, "/d", model.EntityEingabe{}},
		{"DP", `{"d":"x","Id":1}`, "", "", model.EntityEingabe{Typ: "Ns.DP", Schluessel: "1", Properties: []model.PropertyWert{pw("d", model.ArtString, "x"), pw("Id", model.ArtInt32, "1")}}},
		{"DU", `{"d":{"Id":1}}`, model.EingabePropertyTyp, "/d", model.EntityEingabe{}},
		{"DN", `{"d":{"Id":1}}`, model.EingabeNavigation, "/d", model.EntityEingabe{}},
		{"DN", `{"Id":1,"d":{"__deferred":{"uri":"x"}}}`, "", "", eID1("Ns.DN")},
	}
	for _, w := range []string{"[]", `"s"`, "5", "true", "false", "null"} {
		out = append(out, eHuellenFall{"Mitten", `{"d":` + w + `}`, unb, "/d", model.EntityEingabe{}})
	}
	return out
}

// TestEingabeHuelle hält E8 und die Zeile Hülle des Rasters. Menge 16 × 3, dazu `{"d":{}}` und `{"d":null}` je Art.
func TestEingabeHuelle(t *testing.T) {
	n := 0
	for _, f := range eHuellenFaelle() {
		for _, art := range eArten() {
			got, err := eA(f.set, art, f.body).los()
			if f.ursache != "" {
				eFehler(t, f.set+" "+f.body+" "+string(art), got, err, f.ursache, f.ort)
			} else {
				eOK(t, f.set+" "+f.body+" "+string(art), got, err, f.soll)
			}
			n++
		}
	}
	if n != 16*3 {
		t.Errorf("Menge %d, erwartet 48", n)
	}
	for _, art := range eArten() {
		got, err := eA("Mitten", art, `{"d":{}}`).los()
		eMitteLeer(t, `{"d":{}}`, art, got, err, "/d/Id")
		got, err = eA("DP", art, `{"d":null}`).los()
		if art == model.EingabePatch {
			eOK(t, "DP d null", got, err, model.EntityEingabe{Typ: "Ns.DP", Properties: []model.PropertyWert{pw("d", model.ArtNull, "")}})
		} else {
			eFehler(t, "DP d null "+string(art), got, err, model.EingabeFehlend, "/Id")
		}
	}
}

// TestEingabeMetadata hält E9: `__metadata` wird vor allen Mitgliedern gedeutet, wo es steht; `type` nennt den Typ des Sets oder
// einen abgeleiteten, nicht abstrakten; `uri`, `etag`, `id` und fremde Mitglieder sind ohne Wirkung. Menge gültig 11 × 2 Stellen ×
// 2 Hüllen × 3 Arten, ungültig (5 + 17) × 2 × 3.
func TestEingabeMetadata(t *testing.T) {
	gueltig := []struct{ md, typ string }{
		{`{}`, "Ns.Mitte"}, {`{"type":"Ns.Mitte"}`, "Ns.Mitte"}, {`{"type":"Ns.Blatt"}`, "Ns.Blatt"}, {`{"type":"Ns.Blatt2"}`, "Ns.Blatt2"},
		{`{"uri":"http://x/Fremde(9)","type":"Ns.Blatt"}`, "Ns.Blatt"}, {`{"uri":5}`, "Ns.Mitte"}, {`{"etag":"W/\"1\"","id":null}`, "Ns.Mitte"},
		{`{"id":{"a":[1]},"uri":[]}`, "Ns.Mitte"}, {`{"fremd":true,"type":"Ns.Mitte","media_src":"x"}`, "Ns.Mitte"}, {`{"uri":"","etag":"","id":""}`, "Ns.Mitte"},
		{`{"Type":5,"TYPE":"x"}`, "Ns.Mitte"},
	}
	n := 0
	for _, h := range eHuellen() {
		for _, g := range gueltig {
			for _, body := range []string{`{"__metadata":` + g.md + `,"Id":1}`, `{"Id":1,"__metadata":` + g.md + `}`} {
				for _, art := range eArten() {
					got, err := eA("Mitten", art, h.body(body)).los()
					eOK(t, h.name+" "+body+" "+string(art), got, err, eID1(g.typ))
					n++
				}
			}
		}
	}
	if n != 11*2*2*3 {
		t.Errorf("Menge gültig %d, erwartet 132", n)
	}
	m := 0
	for _, h := range eHuellen() {
		for _, md := range []string{"5", `"s"`, "null", "[]", "true"} {
			for _, art := range eArten() {
				got, err := eA("Mitten", art, h.body(`{"Id":1,"__metadata":`+md+`}`)).los()
				eFehler(t, "__metadata "+md, got, err, model.EingabeStruktur, h.ort("/__metadata"))
				m++
			}
		}
		for _, typ := range []string{"5", "null", "[]", "{}", `""`, `"#Ns.Mitte"`, `"A.Mitte"`, `"Mitte"`, `"Ns.Gibtsnicht"`, `"Ns.Mitte "`,
			`"Ns.Fremd"`, `"Ns.Abs"`, `"Ns.Wurzel"`, `"Ns.R1"`, `"Ns.R2a"`, `"Ns.R4a"`, `"Ns.RingZuMitte"`} {
			for _, art := range eArten() {
				got, err := eA("Mitten", art, h.body(`{"Id":1,"__metadata":{"uri":"x","type":`+typ+`}}`)).los()
				eFehler(t, "type "+typ, got, err, model.EingabeODataTyp, h.ort(eTypOrt))
				m++
			}
		}
	}
	if m != 22*2*3 {
		t.Errorf("Menge ungültig %d, erwartet 132", m)
	}
}

// TestEingabeAbstrakt hält E9 für den abstrakten Typ: ohne `type` (mit und ohne `__metadata`) und als `type` ist er `odata_typ`;
// ein abgeleiteter gilt. Menge 4 Fälle × 2 Hüllen × 3 Arten.
func TestEingabeAbstrakt(t *testing.T) {
	n := 0
	for _, h := range eHuellen() {
		for _, art := range eArten() {
			for _, body := range []string{`{"Id":1}`, `{"__metadata":{"uri":"x"},"Id":1}`, `{"__metadata":{"type":"Ns.Wurzel"},"Id":1}`} {
				got, err := eA("Wurzeln", art, h.body(body)).los()
				eFehler(t, "abstrakt "+body, got, err, model.EingabeODataTyp, h.ort(eTypOrt))
				n++
			}
			got, err := eA("Wurzeln", art, h.body(`{"__metadata":{"type":"Ns.Mitte"},"Id":1}`)).los()
			eOK(t, "abgeleitet", got, err, eID1("Ns.Mitte"))
			n++
		}
	}
	if n != 24 {
		t.Errorf("Menge %d, erwartet 24", n)
	}
}

// TestEingabeAbgeleiteterTypPflicht hält E12 für den abgeleiteten Typ: `POST` und `PUT` mit `__metadata.type` eines abgeleiteten
// Typs verlangen dessen eigene nicht nullbare Property, nicht die des Typs des Sets. Menge 6 × 3.
func TestEingabeAbgeleiteterTypPflicht(t *testing.T) {
	faelle := []struct{ typ, body, fehlt string }{
		{"Ns.Pflicht", `"Id":1`, "/Muss"}, {"Ns.Pflicht", `"Id":1,"Muss":3`, ""},
		{"Ns.Pflicht2", `"Id":1`, "/Muss"}, {"Ns.Pflicht2", `"Id":1,"Muss":3`, "/Muss2"}, {"Ns.Pflicht2", `"Id":1,"Muss2":4`, "/Muss"},
		{"Ns.Pflicht2", `"Id":1,"Muss":3,"Muss2":4`, ""},
	}
	for _, f := range faelle {
		body := `{"__metadata":{"type":"` + f.typ + `"},` + f.body + `}`
		for _, art := range eArten() {
			got, err := eA("Mitten", art, body).los()
			if f.fehlt != "" && art != model.EingabePatch {
				eFehler(t, f.typ+" "+f.body+" "+string(art), got, err, model.EingabeFehlend, f.fehlt)
			} else if err != nil || got.Typ != f.typ || got.Schluessel != "1" {
				t.Errorf("%s %s %s: %+v %v", f.typ, f.body, art, got, err)
			}
		}
	}
}

// eNavFormen sind die Werte einer Navigation, die `navigation` sind (SPEC-172 Nr. 8 f (3)).
func eNavFormen() []string {
	return []string{"null", "[]", `[{"Id":1}]`, "5", `"s"`, "true", "{}", `{"__metadata":{"uri":"http://x/Ms(1)"}}`, `{"Id":1}`, `{"results":[]}`,
		`{"__deferred":5}`, `{"__deferred":null}`, `{"__deferred":[]}`, `{"__deferred":"x"}`, `{"__deferred":{},"x":1}`, `{"x":1,"__deferred":{}}`,
		`{"__deferred":{},"__metadata":{}}`, `{"__Deferred":{}}`}
}

// TestEingabeNavigation hält E10 für die Navigation: `{"__deferred":{…}}` ist ohne Wirkung und ohne Eintrag, jeder andere Wert
// `navigation`. Menge (18 + 3) × 2 Navigationen × 2 Sets × 2 Hüllen × 3 Arten = 504.
func TestEingabeNavigation(t *testing.T) {
	n := 0
	for _, set := range []string{"Ms", "Os"} {
		typ := map[string]string{"Ms": "Ns.M", "Os": "Ns.MO"}[set]
		for _, nav := range []string{"Einzel", "Liste"} {
			for _, h := range eHuellen() {
				for _, art := range eArten() {
					for _, w := range eNavFormen() {
						got, err := eA(set, art, h.body(eObj("Id", "1", nav, w))).los()
						eFehler(t, set+" "+nav+" "+w, got, err, model.EingabeNavigation, h.ort("/"+nav))
						n++
					}
					for _, w := range []string{`{"__deferred":{}}`, `{"__deferred":{"uri":"http://x/Ms(1)/Einzel"}}`, `{"__deferred":{"uri":5,"x":[{}]}}`} {
						got, err := eA(set, art, h.body(eObj(nav, w, "Id", "1"))).los()
						eOK(t, set+" "+nav+" "+w, got, err, eID1(typ))
						n++
					}
				}
			}
		}
	}
	if n != 21*2*2*2*3 {
		t.Errorf("Menge %d, erwartet 504", n)
	}
}

// TestEingabeMitglieder hält E10 für Properties anderen Typs und andere Namen: jeder Wert, auch `null`, an einem Typ mit und ohne
// `Open`; Namen mit `@` und `__` und `d` neben einem Mitglied sind gewöhnliche Namen. Menge (7 + 19) Namen × 7 Werte × 2 Sets × 3
// Arten = 1092.
func TestEingabeMitglieder(t *testing.T) {
	klassen := map[string]model.EingabeUrsache{}
	for _, name := range []string{"Dbl", "Bin", "Col", "Kom", "Dat", "Alt", "Single"} {
		klassen[name] = model.EingabePropertyTyp
	}
	for _, name := range []string{"dyn", "", "@odata.type", "Name@odata.bind", "Einzel@odata.bind", "@odata.bind", "@", "Name@odata.type",
		"__count", "__deferred", "__next", "results", "__metadata ", "__Metadata", "odata.type", "id", "@odata.context", "d", "a/b~c"} {
		klassen[name] = model.EingabeUnbekannteProperty
	}
	n := 0
	for name, u := range klassen {
		for _, w := range []string{`"s"`, `5`, `true`, `null`, `{}`, `[]`, `{"__deferred":{}}`} {
			for _, set := range []string{"Ms", "Os"} {
				for _, art := range eArten() {
					got, err := eA(set, art, eObj("Id", "1", name, w)).los()
					eFehler(t, set+" "+name+" "+w, got, err, u, "/"+strings.NewReplacer("~", "~0", "/", "~1").Replace(name))
					n++
				}
			}
		}
	}
	if n != 26*7*2*3 {
		t.Errorf("Menge %d, erwartet 1092", n)
	}
}

// TestEingabeMitgliederAbgeleiteterTyp hält E10 für die Achse „Typ der Entity“: jede Klasse gegen den Typ des Sets (`Ns.VB`) und die
// abgeleiteten `Ns.VD` und `Ns.VDO` (mit Open, ohne Wirkung) aus `__metadata.type`. Menge 3 × 5 × 3.
func TestEingabeMitgliederAbgeleiteterTyp(t *testing.T) {
	typen := []struct{ name, kopf string }{{"Ns.VB", ""}, {"Ns.VD", `"__metadata":{"type":"Ns.VD"},`}, {"Ns.VDO", `"__metadata":{"type":"Ns.VDO"},`}}
	klassen := []struct {
		name, body string
		ursache    model.EingabeUrsache
		ort        string
	}{
		{"Navigation", `"Id":"k","Nav":{}`, model.EingabeNavigation, "/Nav"},
		{"nicht unterstützt", `"Id":"k","Dbl":1`, model.EingabePropertyTyp, "/Dbl"},
		{"unbekannt", `"Id":"k","zz":1`, model.EingabeUnbekannteProperty, "/zz"},
		{"Schlüssel mit U+0000", `"Id":"a` + esc("0000") + `b"`, model.EingabeSchluessel, "/Id"},
		{"gültig", `"Id":"k","N1":5,"Nav":{"__deferred":{}}`, "", ""},
	}
	n := 0
	for _, ty := range typen {
		for _, k := range klassen {
			for _, art := range eArten() {
				got, err := eA("VB", art, "{"+ty.kopf+k.body+"}").los()
				if k.ursache != "" {
					eFehler(t, ty.name+" "+k.name, got, err, k.ursache, k.ort)
				} else {
					eOK(t, ty.name+" "+k.name, got, err, model.EntityEingabe{Typ: ty.name, Schluessel: "'k'", Properties: []model.PropertyWert{pw("Id", model.ArtString, "k"), pw("N1", model.ArtInt32, "5")}})
				}
				n++
			}
		}
	}
	if n != 45 {
		t.Errorf("Menge %d, erwartet 45", n)
	}
}

// eZustandWerte sind je Typ von Z ein gültiger Wert (JSON, Art, Text) und die Ursache des leeren Textes `""` (leer: gültig).
func eZustandWerte() []struct {
	json, text string
	art        model.WertArt
	leer       model.EingabeUrsache
} {
	return []struct {
		json, text string
		art        model.WertArt
		leer       model.EingabeUrsache
	}{
		{`"x"`, "x", model.ArtString, ""}, {`true`, "true", model.ArtBoolean, model.EingabeTyp}, {`7`, "7", model.ArtInt32, model.EingabeTyp},
		{`8`, "8", model.ArtInt64, model.EingabeWert}, {`9.5`, "9.5", model.ArtDecimal, model.EingabeWert},
		{`"` + eGUID + `"`, eGUID, model.ArtGUID, model.EingabeWert}, {eDt("1000"), "1970-01-01T00:00:01Z", model.ArtDateTimeOffset, model.EingabeWert},
	}
}

// TestEingabeZustaende hält E14 (vier Zustände) und E12 (`null` statt `fehlend`): genannt mit Wert, mit `null`, mit leerem Text,
// nicht genannt. Menge 7 Typen × 4 Zustände × 2 Nullbarkeiten × 3 Arten × 2 Hüllen = 336.
func TestEingabeZustaende(t *testing.T) {
	werte := eZustandWerte()
	n := 0
	for i, w := range werte {
		for _, nullbar := range []bool{false, true} {
			x := map[bool]string{false: "P", true: "Q"}[nullbar] + eP(i)
			for _, zustand := range []string{"wert", "null", "leer", "fehlt"} {
				for _, art := range eArten() {
					paare := []string{"K", "1"}
					props := []model.PropertyWert{pw("K", model.ArtInt32, "1")}
					for j, v := range werte {
						if name := "P" + eP(j); name != x {
							paare = append(paare, name, v.json)
							props = append(props, pw(name, v.art, v.text))
						}
					}
					var ursache model.EingabeUrsache
					switch {
					case zustand == "wert":
						paare, props = append(paare, x, w.json), append(props, pw(x, w.art, w.text))
					case zustand == "null" && nullbar:
						paare, props = append(paare, x, "null"), append(props, pw(x, model.ArtNull, ""))
					case zustand == "null":
						paare, ursache = append(paare, x, "null"), model.EingabeNull
					case zustand == "leer" && w.leer == "":
						paare, props = append(paare, x, `""`), append(props, pw(x, w.art, ""))
					case zustand == "leer":
						paare, ursache = append(paare, x, `""`), w.leer
					case !nullbar && art != model.EingabePatch:
						ursache = model.EingabeFehlend
					}
					for _, h := range eHuellen() {
						got, err := eA("Zs", art, h.body(eObj(paare...))).los()
						was := x + " " + zustand + " " + string(art) + " " + h.name
						if ursache == "" {
							eOK(t, was, got, err, model.EntityEingabe{Typ: "Ns.Z", Schluessel: "1", Properties: props})
						} else {
							eFehler(t, was, got, err, ursache, h.ort("/"+x))
						}
						n++
					}
				}
			}
		}
	}
	if n != 336 {
		t.Errorf("Menge %d, erwartet 336", n)
	}
}

// eRBody nennt die erforderlichen Properties von R ohne die genannten, umgekehrt zur Reihenfolge des Modells; eRErgebnis ist das
// Ergebnis dazu.
func eRBody(ohne ...string) (string, []model.PropertyWert) {
	er, werte := eRErforderlich(), eRWerte()
	var kv []string
	out := []model.PropertyWert{}
	for i := len(er) - 1; i >= 0; i-- {
		weg := false
		for _, o := range ohne {
			weg = weg || o == er[i][0]
		}
		if !weg {
			kv = append(kv, er[i][0], er[i][1])
			out = append(out, werte[er[i][0]])
		}
	}
	return eObj(kv...), out
}

// TestEingabePflicht hält E12: bei POST und PUT ist die erste nicht genannte erforderliche Property in der Folge des Modells
// `fehlend`, Ort mit und ohne Hülle; bei PATCH nie; nullbare und nicht unterstützte (auch `Edm.Date`) sind nie erforderlich.
// Menge ((8 + 28) × 2 + 8 + 1 + 7 × 3 + 3) × 2 Hüllen = 210.
func TestEingabePflicht(t *testing.T) {
	er := eRErforderlich()
	n := 0
	for _, h := range eHuellen() {
		for _, art := range []model.EingabeArt{model.EingabePost, model.EingabePut} {
			for a := range er {
				body, _ := eRBody(er[a][0])
				got, err := eA("Rs", art, h.body(body)).los()
				eFehler(t, "fehlt "+er[a][0], got, err, model.EingabeFehlend, h.ort("/"+er[a][0]))
				n++
				for b := a + 1; b < len(er); b++ {
					body, _ := eRBody(er[a][0], er[b][0])
					got, err := eA("Rs", art, h.body(body)).los()
					eFehler(t, "fehlt "+er[a][0]+" "+er[b][0], got, err, model.EingabeFehlend, h.ort("/"+er[a][0]))
					n++
				}
			}
		}
		for _, p := range er {
			body, props := eRBody(p[0])
			schluessel := map[bool]string{true: "", false: "1"}[p[0] == "Id"]
			got, err := eA("Rs", model.EingabePatch, h.body(body)).los()
			eOK(t, "PATCH ohne "+p[0], got, err, model.EntityEingabe{Typ: "Ns.R", Schluessel: schluessel, Properties: props})
			n++
		}
		got, err := eA("Rs", model.EingabePatch, h.body("{}")).los()
		eOK(t, "PATCH {}", got, err, model.EntityEingabe{Typ: "Ns.R"})
		n++
		for i := range 7 {
			body, props := eRBody()
			body = strings.TrimSuffix(body, "}")
			for j := range 7 {
				if j != i {
					body += `,"N` + eP(j) + `":null`
					props = append(props, pw("N"+eP(j), model.ArtNull, ""))
				}
			}
			for _, art := range eArten() {
				got, err := eA("Rs", art, h.body(body+"}")).los()
				eOK(t, "nullbar fehlt N"+eP(i), got, err, model.EntityEingabe{Typ: "Ns.R", Schluessel: "1", Properties: props})
				n++
			}
		}
		for _, art := range eArten() {
			body, props := eRBody()
			got, err := eA("Rs", art, h.body(body)).los()
			eOK(t, "nicht unterstützt fehlt", got, err, model.EntityEingabe{Typ: "Ns.R", Schluessel: "1", Properties: props})
			n++
		}
	}
	if n != 210 {
		t.Errorf("Menge %d, erwartet 210", n)
	}
}

// eSchluesselFall ist eine Zelle von E13.
type eSchluesselFall struct {
	name, set, body, soll string
	nurPatch              bool
	props                 []model.PropertyWert
}

func eSchluesselFaelle() []eSchluesselFall {
	var out []eSchluesselFall
	for i, w := range eZustandWerte() {
		lit := map[bool]string{true: "'x'", false: w.text}[i == 0]
		out = append(out, eSchluesselFall{"K" + eP(i), "K" + eP(i), eObj("K", w.json), lit, false, []model.PropertyWert{pw("K", w.art, w.text)}})
	}
	z := "2020-01-01T00:00:00.5Z"
	out = append(out,
		eSchluesselFall{"KZ2 Id Region", "KZ2", eObj("Id", "1", "Region", `"EU"`), "Region='EU',Id=1", false,
			[]model.PropertyWert{pw("Id", model.ArtInt32, "1"), pw("Region", model.ArtString, "EU")}},
		eSchluesselFall{"KZ2 Region Id", "KZ2", eObj("Region", `"EU"`, "Id", "1"), "Region='EU',Id=1", false,
			[]model.PropertyWert{pw("Region", model.ArtString, "EU"), pw("Id", model.ArtInt32, "1")}},
		eSchluesselFall{"KZ3 C B A", "KZ3", eObj("C", eDt("1577836800500"), "B", `"x"`, "A", "1"), "A=1,B='x',C=" + z, false,
			[]model.PropertyWert{pw("C", model.ArtDateTimeOffset, z), pw("B", model.ArtString, "x"), pw("A", model.ArtInt32, "1")}},
		eSchluesselFall{"O'Hara", "K0", eObj("K", `"O'Hara"`), "'O''Hara'", false, []model.PropertyWert{pw("K", model.ArtString, "O'Hara")}},
		eSchluesselFall{"leerer String", "K0", eObj("K", `""`), "''", false, []model.PropertyWert{pw("K", model.ArtString, "")}},
		eSchluesselFall{"Schlüssel Edm.Date", "KD", eObj("X", `"a"`), "", false, []model.PropertyWert{pw("X", model.ArtString, "a")}},
		eSchluesselFall{"ohne Schlüssel", "OhneKey", eObj("X", `"a"`), "", false, []model.PropertyWert{pw("X", model.ArtString, "a")}},
		eSchluesselFall{"PATCH mit einem Teil", "KZ2", eObj("Id", "1"), "", true, []model.PropertyWert{pw("Id", model.ArtInt32, "1")}},
		eSchluesselFall{"PATCH ohne Teil", "KZ2", "{}", "", true, nil},
	)
	return out
}

// TestEingabeSchluessel hält E13: die Literalform in der Folge des Modells (Zeitpunkt kanonisch, Nr. 5), wenn der Body alle
// Schlüssel nennt, sonst leer; ein Schlüssel `Edm.Date` ist nie erforderlich. Menge (14 × 3 + 2) × 2 Hüllen = 88.
func TestEingabeSchluessel(t *testing.T) {
	n := 0
	for _, h := range eHuellen() {
		for _, f := range eSchluesselFaelle() {
			arten := eArten()
			if f.nurPatch {
				arten = []model.EingabeArt{model.EingabePatch}
			}
			for _, art := range arten {
				got, err := eA(f.set, art, h.body(f.body)).los()
				eOK(t, f.name+" "+string(art)+" "+h.name, got, err, model.EntityEingabe{Typ: "Ns." + f.set, Schluessel: f.soll, Properties: f.props})
				n++
			}
		}
	}
	if n != 88 {
		t.Errorf("Läufe %d, erwartet 88", n)
	}
}

// TestEingabeSchluesselNul hält E13 und E11: U+0000 in einer Schlüssel-Property ist `schluessel` an jeder der 25 Stellen und bei
// jeder Art, in einer anderen Property ein gültiges Zeichen; `null` am Schlüssel ist `null`, auch wenn das Modell ihn nullbar
// führt. Menge (25 × 2 + 4) × 3 Arten × 2 Hüllen = 324.
func TestEingabeSchluesselNul(t *testing.T) {
	lang := strings.Repeat("a", 25)
	n := 0
	for _, h := range eHuellen() {
		for _, art := range eArten() {
			for i := range 25 {
				text := lang[:i] + "\x00" + lang[i+1:]
				got, err := eA("Sts", art, h.body(eObj("Id", eQuote(text)))).los()
				eFehler(t, "NUL an Stelle "+eP(i), got, err, model.EingabeSchluessel, h.ort("/Id"))
				got, err = eA("Ws", art, h.body(eObj("Id", "1", "S", eQuote(text)))).los()
				eOK(t, "andere Property", got, err, model.EntityEingabe{Typ: "Ns.W", Schluessel: "1",
					Properties: []model.PropertyWert{pw("Id", model.ArtInt32, "1"), pw("S", model.ArtString, text)}})
				n += 2
			}
			for _, f := range []struct{ set, name string }{{"Sts", "Id"}, {"Rs", "Id"}, {"KN", "A"}, {"KN", "B"}} {
				got, err := eA(f.set, art, h.body(eObj(f.name, "null"))).los()
				eFehler(t, f.set+"."+f.name+" null", got, err, model.EingabeNull, h.ort("/"+f.name))
				n++
			}
		}
	}
	if n != 324 {
		t.Errorf("Menge %d, erwartet 324", n)
	}
}
