package jsoncodecv2_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/pt9912/odata-recorder/src/adapters/driven/odata/jsoncodecv2"
	"github.com/pt9912/odata-recorder/src/adapters/driven/odata/urlparserv2"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

func zeitSchreiben(s *jsoncodecv2.Schreiber, m model.ServiceModel, e model.Entity, collection bool) (string, error) {
	ctx := context.Background()
	var b bytes.Buffer
	var err error
	if collection {
		_, err = s.SchreibeCollection(ctx, &b, m, model.CollectionAntwort{Wurzel: wurzel, Set: "Zeiten", Entities: []model.Entity{e}})
	} else {
		_, err = s.SchreibeEntity(ctx, &b, m, model.EntityAntwort{Wurzel: wurzel, Set: "Zeiten", Entity: e})
	}
	return b.String(), err
}

func zeitSchreibentity(p string, w model.Wert) model.Entity {
	return model.Entity{Typ: "Ns.Zeit", Schluessel: "1", Properties: []model.PropertyWert{
		{Name: "Id", Wert: model.Wert{Art: model.ArtInt32, Text: "1"}},
		{Name: p, Wert: w},
	}}
}

func zeitZuruecklesen(m model.ServiceModel, roh string, collection bool) (model.Entity, error) {
	ctx := context.Background()
	r := jsoncodecv2.New()
	if !collection {
		return r.ParseEntity(ctx, strings.NewReader(roh), m, "Zeiten", eGrenze)
	}
	s, err := r.ParseCollection(ctx, strings.NewReader(roh), m, "Zeiten", eGrenze)
	if err != nil {
		return model.Entity{}, err
	}
	return s.Entities[0], nil
}

// TestZeitSchreibformen vergleicht die genauen Ausgabe-Bytes und liest jede Form wieder ein (SPEC-172 Nr. 9 d).
func TestZeitSchreibformen(t *testing.T) {
	type zeitfall struct {
		w        model.Wert
		sap, iso string
	}
	faelle := []zeitfall{
		{zeitkonkret("1969-12-31T23:59:59.999", "-05:30"), `"\/Date(-1-0530)\/"`, `"1969-12-31T18:29:59.999-05:30"`},
		{zeitkonkret("1970-01-01T00:00:00", "+00:00"), `"\/Date(0+0000)\/"`, `"1970-01-01T00:00:00+00:00"`},
		{zeitkonkret("1970-01-01T00:00:00.001", "+05:30"), `"\/Date(1+0530)\/"`, `"1970-01-01T05:30:00.001+05:30"`},
		{zeitkonkret("2000-01-02T03:04:05.123456789123", "-05:30"), `"2000-01-01T21:34:05.123456789123-05:30"`, `"2000-01-01T21:34:05.123456789123-05:30"`},
		{zeitkonkret("2000-01-02T03:04:05.0001", "+05:30"), `"2000-01-02T08:34:05.0001+05:30"`, `"2000-01-02T08:34:05.0001+05:30"`},
		{model.Wert{Art: model.ArtNull}, "null", "null"},
	}
	// Um den Ursprung: ganze und gebrochene Millisekunden je Bruchlänge und Vorzeichen des Versatzes.
	for _, zeit := range []struct {
		utc, zone, lokal, sapZone string
		ms                        int
	}{
		{"1969-12-31T23:59:59", "-05:30", "1969-12-31T18:29:59", "-0530", -1000},
		{"1969-12-31T23:59:59", "+00:00", "1969-12-31T23:59:59", "+0000", -1000},
		{"1969-12-31T23:59:59", "+05:30", "1970-01-01T05:29:59", "+0530", -1000},
		{"1970-01-01T00:00:00", "-05:30", "1969-12-31T18:30:00", "-0530", 0},
		{"1970-01-01T00:00:00", "+00:00", "1970-01-01T00:00:00", "+0000", 0},
		{"1970-01-01T00:00:00", "+05:30", "1970-01-01T05:30:00", "+0530", 0},
	} {
		bruchteile := []string{""}
		for n := 1; n <= 12; n++ {
			bruchteile = append(bruchteile, strings.Repeat("0", n-1)+"1", strings.Repeat("9", n))
		}
		for _, ziffern := range bruchteile {
			bruch := ""
			if ziffern != "" {
				bruch = "." + ziffern
			}
			iso := strconv.Quote(zeit.lokal + bruch + zeit.zone)
			sap := iso
			if len(ziffern) <= 3 {
				ms, err := strconv.Atoi((ziffern + "000")[:3])
				if err != nil {
					t.Fatal(err)
				}
				sap = `"\/Date(` + strconv.Itoa(zeit.ms+ms) + zeit.sapZone + `)\/"`
			}
			faelle = append(faelle, zeitfall{zeitkonkret(zeit.utc+bruch, zeit.zone), sap, iso})
		}
	}
	m := zeitModell(true)
	var nullwert jsoncodecv2.Schreiber
	sap, iso := jsoncodecv2.NewSchreiber(), jsoncodecv2.NewSchreiber(jsoncodecv2.WithISO8601())
	for _, collection := range []bool{false, true} {
		for _, f := range faelle {
			for _, variante := range []struct {
				s    *jsoncodecv2.Schreiber
				want string
			}{{sap, f.sap}, {iso, f.iso}, {&nullwert, f.sap}} {
				body, err := zeitSchreiben(variante.s, m, zeitSchreibentity("Zeit", f.w), collection)
				if err != nil || !strings.Contains(body, `"Zeit":`+variante.want) {
					t.Errorf("Collection %v, Wert %+v: %s %v, erwartet %s", collection, f.w, body, err, variante.want)
					continue
				}
				e, err := zeitZuruecklesen(m, body, collection)
				if err != nil || len(e.Properties) != 2 || e.Properties[1].Wert != f.w {
					t.Errorf("Rundlauf %s: %+v %v, erwartet %+v", body, e.Properties, err, f.w)
				}
			}
		}
	}
}

// TestZeitSchreibfehler verlangt leere Ausgabe bei einem ungültigen Zeitpunkt oder Versatz (SPEC-172 Nr. 9 d).
func TestZeitSchreibfehler(t *testing.T) {
	const text = "2020-01-02T03:04:05Z"
	type fehlerfall struct {
		name, property string
		w              model.Wert
	}
	faelle := []fehlerfall{
		{"fehlender Versatz", "Zeit", model.Wert{Art: model.ArtDateTimeOffset, Text: text}},
		{"falscher Zeitpunkt", "Zeit", zeitkonkret("2020-01-02T24:04:05", "+00:00")},
		{"fremde Zone im UTC-Text", "Zeit", zeitkonkret("2020-01-02T03:04:05+00:00", "+00:00")},
		{"UTC-Jahr", "Zeit", zeitkonkret("0000-01-01T00:00:00", "+00:00")},
		{"lokales Jahr", "Zeit", zeitkonkret("0001-01-01T00:00:00", "-00:01")},
		{"Null am Bruchende", "Zeit", zeitkonkret("2020-01-02T03:04:05.1234567890", "+00:00")},
		{"zu lang", "Zeit", zeitkonkret("2020-01-02T03:04:05.1234567891234", "+00:00")},
		{"Versatz ohne Merkmal", "AlteZeit", model.Wert{Art: model.ArtDateTimeOffset, Text: text, Versatz: "+00:00"}},
		{"Null mit Versatz", "Zeit", model.Wert{Art: model.ArtNull, Versatz: "+00:00"}},
	}
	for _, v := range []string{"-00:00", "+0530", "Z", "+00:60", "-24:00", "+5:30", " +00:00"} {
		faelle = append(faelle, fehlerfall{"ungültige Zone " + v, "Zeit", model.Wert{Art: model.ArtDateTimeOffset, Text: text, Versatz: v}})
	}
	m := zeitModell(true)
	for _, s := range []*jsoncodecv2.Schreiber{jsoncodecv2.NewSchreiber(), jsoncodecv2.NewSchreiber(jsoncodecv2.WithISO8601())} {
		for _, collection := range []bool{false, true} {
			for _, f := range faelle {
				body, err := zeitSchreiben(s, m, zeitSchreibentity(f.property, f.w), collection)
				if !errors.Is(err, model.ErrUngueltig) || body != "" {
					t.Errorf("%s (Collection %v): Ausgabe %q, Fehler %v", f.name, collection, body, err)
				}
			}
		}
	}
}

// TestZeitSchluesselAdresse prüft Einzel- und gemischte Schlüssel beider Zeittypen am Schreiber und URL-Leser (SPEC-172 Nr. 9 c).
func TestZeitSchluesselAdresse(t *testing.T) {
	const utc = "2020-01-02T03:04:05.123456789123Z"
	const alt = "1999-02-01T22:33:44.5Z"
	p, a := model.Property{Name: "P", EdmType: "Edm.DateTimeOffset", VersatzErhalten: true}, model.Property{Name: "A", EdmType: "Edm.DateTimeOffset"}
	lit, altLit := "datetimeoffset'"+utc+"'", "datetime'1999-02-01T22:33:44.5'"
	faelle := []struct {
		props           []model.Property
		schluessel, url string
	}{
		{[]model.Property{p}, utc, lit}, {[]model.Property{a}, alt, altLit},
		{[]model.Property{p, a}, "P=" + utc + ",A=" + alt, "P=" + lit + ",A=" + altLit},
		{[]model.Property{a, p}, "A=" + alt + ",P=" + utc, "A=" + altLit + ",P=" + lit},
	}
	for _, f := range faelle {
		keys := make([]string, len(f.props))
		for i, k := range f.props {
			keys[i] = k.Name
		}
		m := model.NeuesServiceModel("2.0", []string{"Ns"}, []model.EntityType{{Name: "Ns.T", Keys: keys, Properties: f.props}},
			[]model.EntitySet{{Name: "S", EntityType: "Ns.T"}}, nil)
		pruefeAdressen(t, m, f.schluessel, f.url)
		got, err := schreiber().Adresse(m, wurzel, "S", f.schluessel)
		if err != nil {
			t.Fatal(err)
		}
		u, err := urlparserv2.New().ParseURL(strings.TrimPrefix(got, wurzel), "")
		if err != nil || len(u.Ressource.Schluessel) != len(f.props) {
			t.Fatalf("Adresse %s: %+v %v", got, u, err)
		}
		for i, schluessel := range u.Ressource.Schluessel {
			want := alt
			if f.props[i].VersatzErhalten {
				want = utc
			}
			if schluessel.Literal.Art != model.LiteralZeitpunkt || schluessel.Literal.Text != want {
				t.Errorf("Adresse %s, Teil %d: %+v, erwartet Zeitpunkt %s", got, i, schluessel, want)
			}
		}
	}
}

// TestZeitwertUmfang führt dieselbe Typmenge über Antwortleser, Client-Body und Antwortschreiber (SPEC-170 Nr. 4).
func TestZeitwertUmfang(t *testing.T) {
	faelle := []struct {
		edm     string
		roh     string
		w       model.Wert
		versatz bool
	}{
		{"Edm.String", `"Text"`, model.Wert{Art: model.ArtString, Text: "Text"}, false},
		{"Edm.Boolean", "true", model.Wert{Art: model.ArtBoolean, Text: "true"}, false},
		{"Edm.Int32", "2", model.Wert{Art: model.ArtInt32, Text: "2"}, false},
		{"Edm.Int64", `"3"`, model.Wert{Art: model.ArtInt64, Text: "3"}, false},
		{"Edm.Decimal", `"4.5"`, model.Wert{Art: model.ArtDecimal, Text: "4.5"}, false},
		{"Edm.Guid", `"47c0be81-c86c-4a56-b9d2-8fc0e4497337"`, model.Wert{Art: model.ArtGUID, Text: "47c0be81-c86c-4a56-b9d2-8fc0e4497337"}, false},
		{"Edm.DateTimeOffset", `"/Date(1)/"`, model.Wert{Art: model.ArtDateTimeOffset, Text: "1970-01-01T00:00:00.001Z"}, false},
		{"Edm.DateTimeOffset", `"/Date(1+0600)/"`, zeitkonkret("1970-01-01T00:00:00.001", "+06:00"), true},
	}
	for _, f := range faelle {
		p := model.Property{Name: "Zeit", EdmType: f.edm, VersatzErhalten: f.versatz}
		m := zeitWertModell(p)
		for _, weg := range zeitLesewege() {
			props, err := weg.lies(m, `{"Id":1,"Zeit":`+f.roh+`}`)
			if err != nil || len(props) != 2 || props[1].Wert != f.w {
				t.Errorf("%s %s, Versatz %v: %v %v", weg.name, f.edm, f.versatz, props, err)
			}
		}
		for _, collection := range []bool{false, true} {
			roh, err := zeitSchreiben(jsoncodecv2.NewSchreiber(), m, zeitSchreibentity("Zeit", f.w), collection)
			if err != nil || !strings.Contains(roh, `"Zeit":`) {
				t.Errorf("%s, Versatz %v: %q %v", f.edm, f.versatz, roh, err)
			}
		}
	}
	zeitPruefeFremdeTypen(t)
}

func zeitWertModell(p model.Property) model.ServiceModel {
	t := model.EntityType{Name: "Ns.Zeit", Keys: []string{"Id"}, Properties: []model.Property{{Name: "Id", EdmType: "Edm.Int32"}, p}}
	return model.NeuesServiceModel("2.0", []string{"Ns"}, []model.EntityType{t}, []model.EntitySet{{Name: "Zeiten", EntityType: t.Name}}, nil)
}

func zeitPruefeFremdeTypen(t *testing.T) {
	t.Helper()
	for _, typ := range []string{"Edm.Date", "Edm.Binary", "Edm.Byte", "Edm.Double", "Edm.Int16", "Edm.SByte", "Edm.Single", "Edm.Time"} {
		m := zeitWertModell(model.Property{Name: "Zeit", EdmType: typ})
		for _, weg := range zeitLesewege() {
			props, err := weg.lies(m, `{"Id":1,"Zeit":"2000-01-01"}`)
			var e *model.EingabeFehler
			gueltig := err == nil && len(props) == 1 && props[0].Name == "Id"
			if weg.eingabe {
				gueltig = errors.As(err, &e) && e.Ursache == model.EingabePropertyTyp && e.Ort == weg.ort+"/Zeit"
			}
			if !gueltig {
				t.Errorf("%s, %s: %v %v", weg.name, typ, props, err)
			}
		}
		e := zeitSchreibentity("Zeit", model.Wert{Art: model.ArtDate, Text: "2000-01-01"})
		for _, collection := range []bool{false, true} {
			roh, err := zeitSchreiben(jsoncodecv2.NewSchreiber(), m, e, collection)
			if !errors.Is(err, model.ErrUngueltig) || roh != "" {
				t.Errorf("%s: %q %v", typ, roh, err)
			}
		}
	}
}

// TestZeitSchreibformenAlleVersaetze prueft jeden der 2879 kanonischen
// Minutenversaetze fuer Entity und Collection mit beiden Ausgabeformen.
// Drei UTC-Zeitpunkte belegen negative Millisekunden, Submillisekunden
// und den Ursprung. Das Orakel rechnet Ortszeit und Versatz getrennt.
func TestZeitSchreibformenAlleVersaetze(t *testing.T) {
	m := zeitModell(true)
	sap := jsoncodecv2.NewSchreiber()
	iso := jsoncodecv2.NewSchreiber(jsoncodecv2.WithISO8601())
	zeitpunkte := []struct {
		utc       time.Time
		bruch     string
		sapMillis int64
	}{
		{time.Date(1969, 12, 31, 23, 59, 59, 0, time.UTC), ".999", -1},
		{time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC), ".123456789123", 0},
		{time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC), "", 0},
	}
	for minuten := -1439; minuten <= 1439; minuten++ {
		vorzeichen, betrag := "+", minuten
		if minuten < 0 {
			vorzeichen, betrag = "-", -minuten
		}
		zone := fmt.Sprintf("%s%02d:%02d", vorzeichen, betrag/60, betrag%60)
		sapZone := fmt.Sprintf("%s%02d%02d", vorzeichen, betrag/60, betrag%60)
		for _, z := range zeitpunkte {
			w := zeitkonkret(z.utc.Format("2006-01-02T15:04:05")+z.bruch, zone)
			lokal := z.utc.Add(time.Duration(minuten) * time.Minute)
			isoText := strconv.Quote(lokal.Format("2006-01-02T15:04:05") + z.bruch + zone)
			sapText := isoText
			if len(z.bruch) <= 4 {
				sapText = `"\/Date(` + strconv.FormatInt(z.sapMillis, 10) + sapZone + `)\/"`
			}
			for _, f := range []struct {
				s    *jsoncodecv2.Schreiber
				want string
			}{{sap, sapText}, {iso, isoText}} {
				for _, collection := range []bool{false, true} {
					body, err := zeitSchreiben(f.s, m, zeitSchreibentity("Zeit", w), collection)
					if err != nil || !strings.Contains(body, `"Zeit":`+f.want) {
						t.Fatalf("Zone %s, UTC %s, Collection %t: %s %v, erwartet %s", zone, w.Text, collection, body, err, f.want)
					}
					e, err := zeitZuruecklesen(m, body, collection)
					if err != nil || len(e.Properties) != 2 || e.Properties[1].Wert != w {
						t.Fatalf("Rundlauf Zone %s, UTC %s: %v %v", zone, w.Text, e, err)
					}
				}
			}
		}
	}
}
