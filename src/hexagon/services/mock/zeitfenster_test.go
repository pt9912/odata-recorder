package mock_test

import (
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

type fensterUhr struct {
	jetzt   time.Time
	aufrufe int
}

func (u *fensterUhr) Now() time.Time {
	u.aufrufe++
	return u.jetzt
}

func zeitUmg(t *testing.T, optionen model.ZeitOptionen, uhr *fensterUhr) *umg {
	t.Helper()
	u := leseUmg(t)
	zeitBestand(u, uhr)
	u.c.url.f = func(string, string) (model.ODataURL, error) {
		return model.ODataURL{Ressource: model.Ressource{Art: model.RessourceMenge, EntitySet: setProducts}, Zeit: optionen}, nil
	}
	return u
}

func zeitBestand(u *umg, uhr *fensterUhr) {
	u.k.Dienste[0].Zeitfenster = true
	u.k.Uhr = uhr
	u.k.Zeitzone = time.FixedZone("Test", 2*60*60)
	typ := model.EntityType{Name: typProduct, Keys: []string{"Id"}, Properties: []model.Property{
		{Name: "Id", EdmType: "Edm.Int32"}, {Name: "startDate", EdmType: "Edm.Date", Nullable: true},
		{Name: "endDate", EdmType: "Edm.Date", Nullable: true},
	}}
	u.c.mc.modell = model.NeuesServiceModel("2.0", []string{"N"}, []model.EntityType{typ},
		[]model.EntitySet{{Name: setProducts, EntityType: typProduct}}, nil)
	var werte []model.EntityState
	for i, grenzen := range [][2]string{{"null", `"2026-03-01"`}, {`"2026-03-02"`, `"2026-03-02"`}, {`"2026-03-03"`, "null"}} {
		payload := fmt.Sprintf(`{"Id":%d,"startDate":%s,"endDate":%s}`, i+1, grenzen[0], grenzen[1])
		werte = append(werte, eintrag(setProducts, fmt.Sprint(i+1), payload, "Id", "startDate", "endDate"))
	}
	u.en.setze(setProducts, werte...)
}

func TestZeitfensterUhrUndGrenzen(t *testing.T) {
	f := model.Datum{Gesetzt: true, Text: "2026-03-01"}
	b := model.Datum{Gesetzt: true, Text: "2026-03-03"}
	for _, fall := range []struct {
		z       model.ZeitOptionen
		ids     string
		aufrufe int
	}{
		{model.ZeitOptionen{}, "2", 1},
		{model.ZeitOptionen{AsOfDate: f}, "1", 0},
		{model.ZeitOptionen{FromDate: b}, "3", 0},
		{model.ZeitOptionen{FromDate: f, ToDate: b}, "1,2,3", 0},
		{model.ZeitOptionen{ToDate: b}, "1,2,3", 0},
	} {
		uhr := &fensterUhr{jetzt: time.Date(2026, 3, 1, 23, 0, 0, 0, time.UTC)}
		u := zeitUmg(t, fall.z, uhr)
		antwort, err := u.leseGET()
		if err != nil {
			t.Fatalf("%+v: %v", fall.z, err)
		}
		lies(t, antwort)
		if got := ids(u.letzteCollection().Entities); got != fall.ids || uhr.aufrufe != fall.aufrufe {
			t.Errorf("%+v: IDs %q, Uhr %d; erwartet %q, %d", fall.z, got, uhr.aufrufe, fall.ids, fall.aufrufe)
		}
	}
}

func TestZeitfensterUhrFehlerfolge(t *testing.T) {
	for _, jetzt := range []time.Time{
		{},
		time.Date(0, 12, 31, 23, 0, 0, 0, time.UTC),
		time.Date(9999, 12, 31, 23, 0, 0, 0, time.UTC),
		time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC),
	} {
		uhr := &fensterUhr{jetzt: jetzt}
		u := zeitUmg(t, model.ZeitOptionen{}, uhr)
		_, err := u.leseGET()
		if fehlercode(err) != model.CodeE9001 || uhr.aufrufe != 1 {
			t.Errorf("Uhr-Randfall: %v, %d Uhrzugriffe", err, uhr.aufrufe)
		}
	}
	uhr := &fensterUhr{}
	u := zeitUmg(t, model.ZeitOptionen{}, uhr)
	u.en.setze(setProducts, eintrag(setProducts, "1", `{"Id":1,"startDate":null,"endDate":null}`, "Id", "startDate"))
	_, err := u.leseGET()
	if fehlercode(err) != model.CodeE6003 || uhr.aufrufe != 0 {
		t.Errorf("Unvollständige Beobachtung: %v, %d Uhrzugriffe", err, uhr.aufrufe)
	}
}

func TestZeitfensterSeiten(t *testing.T) {
	tag := model.Datum{Gesetzt: true, Text: "2026-03-01"}
	for _, modus := range []string{"offset", "cursor", "snapshot"} {
		for _, fall := range []struct {
			roh string
			z   model.ZeitOptionen
		}{
			{"", model.ZeitOptionen{}},
			{"&asOfDate=" + tag.Text, model.ZeitOptionen{AsOfDate: tag}},
			{"&fromDate=" + tag.Text, model.ZeitOptionen{FromDate: tag}},
			{"&toDate=" + tag.Text, model.ZeitOptionen{ToDate: tag}},
			{"&fromDate=" + tag.Text + "&toDate=" + tag.Text, model.ZeitOptionen{FromDate: tag, ToDate: tag}},
		} {
			t.Run(modus+fall.roh, func(t *testing.T) {
				u := snapshotUmg(t, 1)
				uhr := &fensterUhr{jetzt: time.Date(2026, 3, 1, 21, 59, 0, 0, time.UTC)}
				zeitBestand(u, uhr)
				var daten []model.EntityState
				for i, grenzen := range [][2]string{
					{"null", "null"}, {"null", `"2026-03-01"`}, {`"2026-03-02"`, "null"},
					{"null", `"2026-03-01"`}, {`"2026-03-02"`, "null"}, {`"2026-03-02"`, "null"},
				} {
					payload := fmt.Sprintf(`{"Id":%d,"startDate":%s,"endDate":%s}`, i+1, grenzen[0], grenzen[1])
					daten = append(daten, eintrag(setProducts, fmt.Sprint(i+1), payload, "Id", "startDate", "endDate"))
				}
				u.en.setze(setProducts, daten...)
				m := u.mocker()
				roh := "paging=" + modus + "&$inlinecount=allpages"
				roh += fall.roh
				explizit := fall.roh != ""
				for i := range 3 {
					opt := model.Optionen{Count: model.WahrOption{Gesetzt: true, Wert: true}}
					ast := pagingURL(t, model.RessourceMenge, setProducts, roh, opt)
					ast.Zeit = fall.z
					a, err := pagingRufe(u, m, "GET", roh, ast)
					if err != nil {
						t.Fatalf("Seite %d: %v", i, err)
					}
					lies(t, a)
					c := u.letzteCollection()
					want, anzahl := []string{"1", "2", "4"}[i], int64(3)
					lesen, aufrufe := 1, i+1
					if modus == "snapshot" && i > 0 {
						lesen, aufrufe = 0, 1
					} else if !explizit && i > 0 {
						want, anzahl = []string{"1", "3", "5"}[i], 4
					}
					if explizit {
						aufrufe = 0
					}
					if ids(c.Entities) != want || c.Anzahl != (model.Anzahl{Vorhanden: true, Wert: anzahl}) || uhr.aufrufe != aufrufe {
						t.Fatalf("Seite %d: IDs %s, Anzahl %+v, Uhr %d. Erwartet %s, %d, %d", i, ids(c.Entities), c.Anzahl, uhr.aufrufe, want, anzahl, aufrufe)
					}
					for _, op := range []string{"Coverage.Get", "Entities.ListSet"} {
						if u.p.anzahl(op) != lesen {
							t.Errorf("Seite %d: %s %d mal, erwartet %d", i, op, u.p.anzahl(op), lesen)
						}
					}
					if i < 2 {
						roh = pagingQuery(t, c.FolgeLink)
					}
					uhr.jetzt = time.Date(2026, 3, 1, 22, 0, 0, 0, time.UTC)
				}
			})
		}
	}
}

func TestZeitfensterBeobachtung(t *testing.T) {
	for _, art := range []model.RessourcenArt{model.RessourceMenge, model.RessourceAnzahl} {
		for _, name := range []string{"startDate", "endDate"} {
			for _, form := range []string{"Maske", "fehlt", "Marker", "ungültig", "null", "Wert"} {
				for pos := range 3 {
					uhr := &fensterUhr{jetzt: time.Date(2026, 3, 5, 0, 0, 0, 0, time.UTC)}
					u := zeitUmg(t, model.ZeitOptionen{}, uhr)
					u.ressource(art, setProducts, model.Optionen{Filter: idGroesser("9")})
					u.en.setze(setProducts, zeitProbe(name, form, pos)...)
					a, err := u.leseGET()
					switch form {
					case "null", "Wert":
						if err != nil {
							t.Fatalf("%s %s %d: %v", name, form, pos, err)
						}
						lies(t, a)
						if uhr.aufrufe != 1 {
							t.Errorf("%s %s %d: Uhr %d", name, form, pos, uhr.aufrufe)
						}
					default:
						want := model.CodeE6003
						if form == "ungültig" {
							want = model.CodeE9001
						}
						if fehlercode(err) != want || uhr.aufrufe != 0 {
							t.Errorf("%s %s %d: %v, Uhr %d, erwartet %s vor der Uhr", name, form, pos, err, uhr.aufrufe, want)
						}
					}
				}
			}
		}
	}
}

func zeitProbe(name, form string, pos int) []model.EntityState {
	var daten []model.EntityState
	for i := range 3 {
		mask := []string{"Id"}
		payload := fmt.Sprintf(`{"Id":%d`, i+1)
		for _, grenze := range []string{"startDate", "endDate"} {
			if name != grenze || form != "Maske" {
				mask = append(mask, grenze)
			}
			wert := `"2026-03-01"`
			if i == pos && name == grenze {
				switch form {
				case "fehlt":
					continue
				case "Marker":
					wert = fmt.Sprintf("%q", model.Marker)
				case "ungültig":
					wert = `"2025-02-29"`
				case "null":
					wert = "null"
				}
			}
			payload += fmt.Sprintf(`,"%s":%s`, grenze, wert)
		}
		daten = append(daten, eintrag(setProducts, fmt.Sprint(i+1), payload+"}", mask...))
	}
	return daten
}

func TestZeitfensterLeereMenge(t *testing.T) {
	for _, status := range []model.CoverageStatus{model.CoverageComplete, model.CoveragePartial, model.CoverageUnknown} {
		for maske := range 5 {
			uhr := &fensterUhr{jetzt: time.Date(2026, 3, 5, 0, 0, 0, 0, time.UTC)}
			u := zeitUmg(t, model.ZeitOptionen{}, uhr)
			u.co.setze(baselineID, setProducts, status)
			var daten []model.EntityState
			if maske > 0 {
				bekannt := []string{"Id"}
				for i, name := range []string{"startDate", "endDate"} {
					if (maske-1)&(1<<i) != 0 {
						bekannt = append(bekannt, name)
					}
				}
				e := eintrag(setProducts, "1", "{}", bekannt...)
				e.Deleted = true
				daten = append(daten, e)
			}
			u.en.setze(setProducts, daten...)
			a, err := u.leseGET()
			if maske == 4 || maske == 0 && status == model.CoverageComplete {
				if err != nil || uhr.aufrufe != 1 || len(u.letzteCollection().Entities) != 0 {
					t.Fatalf("%s Maske=%d: %v, Uhr %d", status, maske, err, uhr.aufrufe)
				}
				lies(t, a)
			} else if fehlercode(err) != model.CodeE6003 || uhr.aufrufe != 0 {
				t.Errorf("%s: %v, Uhr %d", status, err, uhr.aufrufe)
			}
		}
	}
}

func TestZeitfensterRessourcen(t *testing.T) {
	tag := model.Datum{Gesetzt: true, Text: "2026-03-01"}
	for _, methode := range []string{"GET", "HEAD"} {
		for _, fall := range []struct {
			roh string
			z   model.ZeitOptionen
		}{
			{"asOfDate=" + tag.Text, model.ZeitOptionen{AsOfDate: tag}},
			{"fromDate=" + tag.Text, model.ZeitOptionen{FromDate: tag}},
			{"toDate=" + tag.Text, model.ZeitOptionen{ToDate: tag}},
			{"fromDate=" + tag.Text + "&toDate=" + tag.Text, model.ZeitOptionen{FromDate: tag, ToDate: tag}},
			{"toDate=" + tag.Text + "&fromDate=" + tag.Text, model.ZeitOptionen{FromDate: tag, ToDate: tag}},
		} {
			for _, art := range []model.RessourcenArt{model.RessourceMenge, model.RessourceAnzahl, model.RessourceEntity} {
				for _, gestaffelt := range []bool{false, true} {
					uhr := &fensterUhr{}
					u := leseUmg(t)
					if gestaffelt {
						zeitBestand(u, uhr)
					} else {
						u.k.Dienste[0].Zeitfenster = true
						u.k.Uhr = uhr
					}
					roh := "sap-x=1&" + fall.roh
					ast := pagingURL(t, art, setProducts, roh, model.Optionen{})
					ast.Zeit = fall.z
					if gestaffelt && art != model.RessourceEntity {
						ast.Optionen.Expand = &model.ExpandOption{}
						roh += "&$expand=Details"
					}
					a, err := pagingRufe(u, u.mocker(), methode, roh, ast)
					pagingFehler(t, u, a, err, model.CodeE6006, "query/2")
					if uhr.aufrufe != 0 || u.p.anzahl("Entities.Get") != 0 {
						t.Errorf("%s %s: Uhr %d, Ports %v", methode, roh, uhr.aufrufe, u.p.ops())
					}
				}
			}
		}
	}
}

func TestZeitfensterAnzahl(t *testing.T) {
	for _, art := range []model.RessourcenArt{model.RessourceMenge, model.RessourceAnzahl} {
		for _, grenze := range []string{"0", "1", "2", "3"} {
			uhr := &fensterUhr{jetzt: time.Date(2026, 3, 5, 0, 0, 0, 0, time.UTC)}
			u := zeitUmg(t, model.ZeitOptionen{}, uhr)
			opt := model.Optionen{Filter: idGroesser(grenze), Count: model.WahrOption{Gesetzt: true, Wert: true}, Top: model.ZahlOption{Gesetzt: true, Wert: 1}}
			u.ressource(art, setProducts, opt)
			a, err := u.leseGET()
			if err != nil {
				t.Fatal(err)
			}
			lies(t, a)
			var n int64
			if art == model.RessourceAnzahl {
				n = u.letzteAnzahl()
			} else {
				n = u.letzteCollection().Anzahl.Wert
			}
			if want := map[string]int64{"0": 1, "1": 1, "2": 1, "3": 0}[grenze]; n != want || uhr.aufrufe != 1 {
				t.Errorf("Art %d, Grenze %s: Anzahl %d, erwartet %d, Uhr %d", art, grenze, n, want, uhr.aufrufe)
			}
		}
	}
}

func TestZeitfensterOrtUndFaehigkeit(t *testing.T) {
	for _, fall := range []struct {
		ort   *time.Location
		jetzt time.Time
		want  string
	}{
		{nil, time.Date(2026, 3, 1, 23, 30, 0, 0, time.UTC), "1"},
		{nil, time.Date(2026, 3, 2, 0, 0, 0, 0, time.UTC), "2"},
		{nil, time.Date(2026, 3, 2, 0, 0, 1, 0, time.UTC), "2"},
		{nil, time.Date(2026, 3, 2, 23, 59, 59, 0, time.UTC), "2"},
		{time.FixedZone("West", -3600), time.Date(2026, 3, 2, 0, 30, 0, 0, time.UTC), "1"},
		{time.FixedZone("West", -3600), time.Date(2026, 3, 2, 1, 0, 0, 0, time.UTC), "2"},
		{time.FixedZone("Ost", 3600), time.Date(2026, 3, 1, 22, 59, 59, 0, time.UTC), "1"},
		{time.FixedZone("Ost", 3600), time.Date(2026, 3, 1, 23, 0, 0, 0, time.UTC), "2"},
	} {
		for _, aktiv := range []bool{false, true} {
			uhr := &fensterUhr{jetzt: fall.jetzt}
			u := zeitUmg(t, model.ZeitOptionen{}, uhr)
			u.k.Dienste[0].Zeitfenster = aktiv
			u.k.Zeitzone = fall.ort
			antwort, err := u.leseGET()
			if err != nil {
				t.Fatal(err)
			}
			lies(t, antwort)
			want, aufrufe := "1,2,3", 0
			if aktiv {
				want, aufrufe = fall.want, 1
			}
			if got := ids(u.letzteCollection().Entities); got != want || uhr.aufrufe != aufrufe {
				t.Errorf("%+v aktiv=%t: IDs %s, Uhr %d; erwartet %s, %d", fall, aktiv, got, uhr.aufrufe, want, aufrufe)
			}
		}
	}
}

func TestZeitfensterKontext(t *testing.T) {
	for _, art := range []model.RessourcenArt{model.RessourceMenge, model.RessourceAnzahl} {
		for _, stelle := range stellenLesen() {
			if stelle.name == "S8" || stelle.name == "S9" ||
				art == model.RessourceMenge && stelle.name == "S11" || art == model.RessourceAnzahl && stelle.name == "S10" {
				continue
			}
			for _, form := range kontextFormen(stelle.tabelle) {
				for _, methode := range []string{"GET", "HEAD"} {
					uhr := &fensterUhr{jetzt: time.Date(2026, 3, 5, 0, 0, 0, 0, time.UTC)}
					u := zeitUmg(t, model.ZeitOptionen{}, uhr)
					u.p.setzeFehler(stelle.op, form.err)
					ast := pagingURL(t, art, setProducts, "", model.Optionen{})
					_, err := pagingRufe(u, u.mocker(), methode, "", ast)
					want := 0
					if stelle.name == "S10" || stelle.name == "S11" {
						want = 1
					}
					if !errors.Is(err, form.ctx) || fehlercode(err) != 0 || !slices.Equal(u.p.ops(), stelle.ops) || uhr.aufrufe != want {
						t.Errorf("%s %s %s: %v, Uhr %d/%d, Ports %v", methode, stelle.name, form.name, err, uhr.aufrufe, want, u.p.ops())
					}
					for _, op := range stelle.ops {
						for _, e := range u.p.von(op) {
							if op != "URL.ParseURL" && e.ctx != u.ctx {
								t.Errorf("%s %s %s: anderer Kontext an %s", methode, stelle.name, form.name, op)
							}
						}
					}
				}
			}
		}
	}
}

func TestZeitfensterRang(t *testing.T) {
	tag := model.Datum{Gesetzt: true, Text: "2026-03-01"}
	for _, methode := range []string{"GET", "HEAD"} {
		for _, art := range []model.RessourcenArt{model.RessourceMenge, model.RessourceAnzahl, model.RessourceEntity} {
			for _, fall := range []struct {
				code model.Code
				bau  func(*umg, *model.ODataURL)
			}{
				{model.CodeE7001, func(u *umg, _ *model.ODataURL) { u.ws.entferne(wsID) }},
				{model.CodeE6004, func(u *umg, _ *model.ODataURL) {
					u.p.setzeFehler("MetadatenCodec.ParseMetadata", model.ErrMetadatenUngueltig)
				}},
				{model.CodeE6008, func(_ *umg, ast *model.ODataURL) { ast.Ressource.EntitySet = "Unbekannt" }},
				{model.CodeE6006, func(u *umg, _ *model.ODataURL) {
					u.k.StrictCoverage = true
					u.co.setze(baselineID, setProducts, model.CoveragePartial)
				}},
			} {
				u := leseUmg(t)
				u.k.Dienste[0].Zeitfenster = true
				uhr := &fensterUhr{}
				u.k.Uhr = uhr
				roh := "fromDate=" + tag.Text
				ast := pagingURL(t, art, setProducts, roh, model.Optionen{})
				ast.Zeit.FromDate = tag
				fall.bau(u, &ast)
				a, err := pagingRufe(u, u.mocker(), methode, roh, ast)
				pagingFehler(t, u, a, err, fall.code, "")
				if uhr.aufrufe != 0 {
					t.Errorf("%s %d: Uhr %d", methode, art, uhr.aufrufe)
				}
			}
		}
	}
}

func TestZeitfensterMetadaten(t *testing.T) {
	tag := model.Datum{Gesetzt: true, Text: "2026-03-01"}
	for _, methode := range []string{"GET", "HEAD"} {
		for _, z := range []model.ZeitOptionen{{}, {AsOfDate: tag}, {FromDate: tag}, {ToDate: tag}, {FromDate: tag, ToDate: tag}} {
			uhr := &fensterUhr{}
			u := zeitUmg(t, z, uhr)
			u.c.url.f = func(string, string) (model.ODataURL, error) {
				return model.ODataURL{Ressource: model.Ressource{Art: model.RessourceMetadaten}, Zeit: z}, nil
			}
			a, err := u.rufe(anfrage(methode, dienstRoot+"/$metadata"))
			if err != nil {
				t.Fatalf("%s %+v: %v", methode, z, err)
			}
			lies(t, a)
			if a.Status != 200 || uhr.aufrufe != 0 || u.p.anzahl("Coverage.Get")+u.p.anzahl("Entities.Get")+u.p.anzahl("Entities.ListSet") != 0 {
				t.Errorf("%s %+v: Status %d, Uhr %d, Ports %v", methode, z, a.Status, uhr.aufrufe, u.p.ops())
			}
		}
	}
}

func TestZeitfensterDatenrang(t *testing.T) {
	for _, art := range []model.RessourcenArt{model.RessourceMenge, model.RessourceAnzahl} {
		for _, name := range []string{"startDate", "endDate"} {
			for _, pos := range []int{0, 1, 2} {
				andere := map[string]string{"startDate": "endDate", "endDate": "startDate"}[name]
				for _, defekt := range []string{"fehlt", "Marker"} {
					for _, abstand := range []int{1, 2} {
						uhr := &fensterUhr{}
						u := zeitUmg(t, model.ZeitOptionen{}, uhr)
						u.ressource(art, setProducts, model.Optionen{})
						daten := zeitProbe(name, "ungültig", pos)
						i := (pos + abstand) % len(daten)
						daten[i] = zeitProbe(andere, defekt, i)[i]
						u.en.setze(setProducts, daten...)
						_, err := u.leseGET()
						if fehlercode(err) != model.CodeE6003 || uhr.aufrufe != 0 {
							t.Errorf("%d %s %d mit %s an %d: %v, Uhr %d", art, name, pos, defekt, i, err, uhr.aufrufe)
						}
					}
				}
			}
		}
	}
}

func TestZeitfensterBestandsfehler(t *testing.T) {
	tag := model.Datum{Gesetzt: true, Text: "2026-03-05"}
	for _, art := range []model.RessourcenArt{model.RessourceMenge, model.RessourceAnzahl} {
		for _, z := range []model.ZeitOptionen{{}, {AsOfDate: tag}} {
			for _, defekt := range []string{"leer", "doppelt", "Schluesselfeld", "Zeitwert"} {
				for pos := range 3 {
					uhr := &fensterUhr{}
					u := zeitUmg(t, z, uhr)
					daten := zeitProbe("startDate", "Wert", pos)
					switch defekt {
					case "leer":
						daten[pos].EntityKey = ""
					case "doppelt":
						daten[pos].EntityKey = daten[(pos+1)%3].EntityKey
					case "Schluesselfeld":
						daten[pos].Payload = `{"startDate":"2026-03-01","endDate":"2026-03-01"}`
					case "Zeitwert":
						daten = zeitProbe("endDate", "ungültig", pos)
					}
					u.en.setze(setProducts, daten...)
					ast := pagingURL(t, art, setProducts, "", model.Optionen{Filter: idGroesser("9")})
					ast.Zeit = z
					_, err := pagingRufe(u, u.mocker(), "GET", "", ast)
					if fehlercode(err) != model.CodeE9001 || uhr.aufrufe != 0 {
						t.Errorf("%d %+v %s an %d: %v, Uhr %d", art, z, defekt, pos, err, uhr.aufrufe)
					}
				}
			}
		}
	}
}
