package bootstrap_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/bootstrap"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
)

const datetimeAufzaehlung = "Wert nicht in der Aufzählung: sap, iso8601"

type datetimeForm struct {
	roh, wirksam, grund string
}

func datetimeFormen() []datetimeForm {
	formen := []datetimeForm{{}, {roh: " \t\r\n"}}
	for _, format := range []string{"sap", "iso8601"} {
		formen = append(formen, datetimeForm{roh: format, wirksam: format})
		for _, rand := range []string{" ", "\t", "\r", "\n"} {
			for _, roh := range []string{rand + format, format + rand, rand + format + rand} {
				formen = append(formen, datetimeForm{roh: roh, wirksam: format})
			}
		}
	}
	for _, roh := range []string{"SAP", "ISO8601", "iso-8601", "true", nbsp() + "sap", "iso8601" + nbsp()} {
		formen = append(formen, datetimeForm{roh: roh, grund: datetimeAufzaehlung})
	}
	return formen
}

// datetimeErwartet beschreibt die wirksame Schreibform und den einzigen Grund am Format-Schlüssel nach SPEC-110 Nr. 19.
func datetimeErwartet(f datetimeForm, version string) (format, grund string) {
	if f.grund != "" {
		return "", f.grund
	}
	switch version {
	case "2.0":
		if f.wirksam == "" {
			return "sap", ""
		}
		return f.wirksam, ""
	case "4.0":
		if f.wirksam != "" {
			return "", "nur für Version 2.0"
		}
	}
	return "", ""
}

func pruefeDateTimeLaden(t *testing.T, was string, env, want []string, index int, format string) {
	t.Helper()
	k, got := lade(t, env...)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("%s: Meldungen %q, erwartet %q", was, got, want)
	}
	if len(want) != 0 {
		keinDatenverzeichnis(t, env)
	} else if len(k.Dienste) <= index || k.Dienste[index].DateTimeFormat != format {
		t.Errorf("%s: Dienste %+v, erwartet Format %q an Stelle %d", was, k.Dienste, format, index)
	}
}

func datetimeUmgebung(t *testing.T, f datetimeForm, v plusVersion, datei bool) ([]string, string, string) {
	t.Helper()
	if datei {
		felder := `,"upstream_url":"http://localhost/odata","datetime_format":` + versionJSON(t, f.roh)
		if !v.fehlt {
			felder += `,"odata_version":` + versionJSON(t, v.roh)
		}
		return plusDateiUmgebung(t, felder), "SERVICES_FILE[0].datetime_format", "SERVICES_FILE[0].odata_version"
	}
	env := append(versionEinzel(t), "UPSTREAM_URL=http://localhost/odata", "SERVICE_DATETIME_FORMAT="+f.roh)
	if !v.fehlt {
		env = append(env, "SERVICE_ODATA_VERSION="+v.roh)
	}
	return env, "SERVICE_DATETIME_FORMAT", "SERVICE_ODATA_VERSION"
}

func pruefeDateTimeForm(t *testing.T, modus string, f datetimeForm, v plusVersion, datei bool) {
	t.Helper()
	format, grund := datetimeErwartet(f, v.wirksam)
	env, fschluessel, vschluessel := datetimeUmgebung(t, f, v, datei)
	env = append(env, "MODE="+modus)
	var want []string
	if grund != "" {
		want = append(want, zeile(fschluessel, grund))
	}
	if v.wirksam == versionUngueltig {
		want = append(want, zeile(vschluessel, grundVersionAufzaehlung))
	}
	switch {
	case modus == "hybrid" && v.wirksam == "2.0":
		want = append(want, zeile("MODE", "Modus hybrid für Version 2.0 nicht unterstützt"))
	case modus == "anderer":
		want = append(want, zeile("MODE", "Wert nicht in der Aufzählung: record, replay, mock, hybrid"))
	}
	pruefeDateTimeLaden(t, fmt.Sprintf("Modus %s, Version %s, Format %q, Datei %v", modus, v.name, f.roh, datei),
		env, want, 0, format)
}

// TestDateTimeFormatLesen prüft die Formatwerte und ihre Randzeichen über Einzelschlüssel und Datei je Versionsklasse.
func TestDateTimeFormatLesen(t *testing.T) {
	for _, f := range datetimeFormen() {
		for _, v := range plusVersionen() {
			for _, datei := range []bool{false, true} {
				pruefeDateTimeForm(t, "replay", f, v, datei)
			}
		}
	}
}

type datetimeFeld struct {
	roh     string
	deutung datetimeForm
}

func datetimeFelder() []datetimeFeld {
	felder := []datetimeFeld{
		{roh: "null"}, {roh: `""`}, {roh: `" \t\n\r"`},
		{roh: `"sap"`, deutung: datetimeForm{wirksam: "sap"}},
		{roh: `"iso8601"`, deutung: datetimeForm{wirksam: "iso8601"}},
		{roh: `"ISO8601"`, deutung: datetimeForm{grund: datetimeAufzaehlung}},
	}
	for _, roh := range versionT() {
		felder = append(felder, datetimeFeld{roh, datetimeForm{grund: grundNurZeichenkette}})
	}
	return felder
}

// TestDateTimeFormatFeld prüft Abwesenheit und Wiederholung der Dateiwerte über alle Paare der JSON-Wertklassen,
// alle Versionsklassen und jede Eintragsposition einer Datei mit einem bis drei Diensten.
func TestDateTimeFormatFeld(t *testing.T) {
	felder := datetimeFelder()
	ersteFelder := append([]datetimeFeld{{}}, felder...)
	for _, v := range plusVersionen() {
		var anfang string
		if !v.fehlt {
			anfang = `,"odata_version":` + versionJSON(t, v.roh)
		}
		for _, a := range ersteFelder {
			for _, b := range ersteFelder {
				feld := anfang
				deutung := a.deutung
				if a.roh != "" {
					feld += `,"datetime_format":` + a.roh
				}
				if b.roh != "" {
					feld += `,"datetime_format":` + b.roh
					deutung = b.deutung
				}
				format, grund := datetimeErwartet(deutung, v.wirksam)
				for n := 1; n <= 3; n++ {
					for i := 0; i < n; i++ {
						eintraege := make([]string, n)
						eintraege[i] = feld
						var want []string
						if grund != "" {
							want = append(want, zeile(fmt.Sprintf("SERVICES_FILE[%d].datetime_format", i), grund))
						}
						if v.wirksam == versionUngueltig {
							want = append(want, zeile(fmt.Sprintf("SERVICES_FILE[%d].odata_version", i), grundVersionAufzaehlung))
						}
						pruefeDateTimeLaden(t, fmt.Sprintf("Eintrag %d von %d, Version %s, Werte %s und %s", i, n, v.name, a.roh, b.roh),
							plusDateiUmgebung(t, eintraege...), want, i, format)
					}
				}
			}
		}
	}
}

func TestDateTimeFormatRang(t *testing.T) {
	formatSchluessel := "SERVICES_FILE[0].datetime_format"
	versionSchluessel := "SERVICES_FILE[0].odata_version"
	// Die Datei behält ihre eigene Format- und Versionsprüfung auch bei einem Einzelschlüssel.
	type dateiVersion struct {
		feld, wirksam, grund string
	}
	versionen := []dateiVersion{
		{`,"odata_version":null`, "4.0", ""},
		{`,"odata_version":""`, "4.0", ""},
		{`,"odata_version":" \t\n\r"`, "4.0", ""},
	}
	for _, v := range plusVersionen() {
		feld, grund := "", ""
		if !v.fehlt {
			feld = `,"odata_version":` + versionJSON(t, v.roh)
		}
		if v.wirksam == versionUngueltig {
			grund = grundVersionAufzaehlung
		}
		versionen = append(versionen, dateiVersion{feld, v.wirksam, grund})
	}
	for _, v := range versionT() {
		versionen = append(versionen, dateiVersion{`,"odata_version":` + v, versionUngueltig, grundNurZeichenkette})
	}
	for _, v := range versionen {
		for _, f := range datetimeFormen() {
			for _, d := range append([]datetimeFeld{{}}, datetimeFelder()...) {
				felder := v.feld
				if d.roh != "" {
					felder += `,"datetime_format":` + d.roh
				}
				env := append(plusDateiUmgebung(t, felder), "SERVICE_DATETIME_FORMAT="+f.roh)
				var want []string
				if strings.Trim(f.roh, " \t\r\n") != "" {
					want = append(want, zeile("SERVICE_DATETIME_FORMAT", "zugleich mit SERVICES_FILE gesetzt"))
				}
				if v.grund != "" {
					want = append(want, zeile(versionSchluessel, v.grund))
				}
				format, grund := datetimeErwartet(d.deutung, v.wirksam)
				if grund != "" {
					want = append(want, zeile(formatSchluessel, grund))
				}
				pruefeDateTimeLaden(t, "Datei und Einzelschlüssel "+strconv.Quote(f.roh)+" und "+felder, env, want, 0, format)
			}
		}
	}
}

func pruefeDateTimeSchreiber(t *testing.T, was string, s *outbound.CodecSatz, version, format string) {
	t.Helper()
	if s == nil || s.Version != version {
		t.Fatalf("%s: Codec-Satz %+v, erwartet Version %s", was, s, version)
	}
	p := []model.Property{
		{Name: "Id", EdmType: "Edm.Int32"}, {Name: "Legacy", EdmType: "Edm.DateTimeOffset"},
	}
	legacy := model.PropertyWert{Name: "Legacy", Wert: model.Wert{Art: model.ArtDateTimeOffset, Text: "1970-01-01T00:00:00Z"}}
	sollLegacy := `"Legacy":"1970-01-01T00:00:00Z"`
	if s.Version == "2.0" {
		p = append(p, model.Property{Name: "Zeit", EdmType: "Edm.DateTimeOffset", VersatzErhalten: true})
		sollLegacy = `"Legacy":"\/Date(0)\/"`
	}
	m := model.NeuesServiceModel(s.Version, []string{"Ref"},
		[]model.EntityType{{Name: "Ref.Product", Keys: []string{"Id"}, Properties: p}},
		[]model.EntitySet{{Name: "Products", EntityType: "Ref.Product"}}, nil)
	faelle := []struct{ utc, versatz, sap, iso string }{
		{"1969-12-31T23:59:59.999Z", "-05:30", `"\/Date(-1-0530)\/"`, `"1969-12-31T18:29:59.999-05:30"`},
		{"1970-01-01T00:00:00.001Z", "+05:30", `"\/Date(1+0530)\/"`, `"1970-01-01T05:30:00.001+05:30"`},
		{"1970-01-01T00:00:00.0001Z", "+00:00", `"1970-01-01T00:00:00.0001+00:00"`, `"1970-01-01T00:00:00.0001+00:00"`},
	}
	if s.Version == "4.0" {
		faelle = faelle[:1]
	}
	for _, f := range faelle {
		e := model.Entity{Typ: "Ref.Product", Schluessel: "1", Properties: []model.PropertyWert{
			{Name: "Id", Wert: model.Wert{Art: model.ArtInt32, Text: "1"}}, legacy,
		}}
		if s.Version == "2.0" {
			e.Properties = append(e.Properties, model.PropertyWert{Name: "Zeit", Wert: model.Wert{
				Art: model.ArtDateTimeOffset, Text: f.utc, Versatz: f.versatz,
			}})
		}
		var b bytes.Buffer
		_, err := s.Schreiber.SchreibeEntity(context.Background(), &b, m, model.EntityAntwort{
			Wurzel: "http://127.0.0.1/odata", Set: "Products", Entity: e,
		})
		if err != nil || !strings.Contains(b.String(), sollLegacy) {
			t.Errorf("%s: Ausgabe %s, Fehler %v, erwartet %s", was, &b, err, sollLegacy)
		}
		if s.Version == "2.0" {
			want := f.sap
			if format == "iso8601" {
				want = f.iso
			}
			if !strings.Contains(b.String(), `"Zeit":`+want) {
				t.Errorf("%s: Ausgabe %s, erwartet Zeit %s", was, &b, want)
			}
		}
	}
}

func datetimeBuildFormate() []string {
	return []string{"", "sap", "iso8601", "SAP", "foo", " sap", "iso8601 ", "\t", nbsp() + "sap"}
}

func datetimeBuildFormatGueltig(version, format string) bool {
	gueltig := map[string][]string{"2.0": {"", "sap", "iso8601"}, "4.0": {""}, "": {""}}
	return slices.Contains(gueltig[version], format)
}

func pruefeDateTimeBuildFehler(t *testing.T, was, dir string, h *bootstrap.Handle, err error, v *versionHaken) {
	t.Helper()
	if !errors.Is(err, model.ErrUngueltig) || h != nil {
		t.Errorf("%s: Build liefert %v, erwartet ErrUngueltig ohne Handle", was, err)
	}
	if h != nil {
		_ = h.Herunterfahren(context.Background())
	}
	if v.oeffnen != 0 || v.p.zaehle(pAblage) != 0 || v.p.zaehle(pAblageZu) != 0 {
		t.Errorf("%s: Ablage berührt", was)
	}
	for _, name := range []string{dateiDB, verzeichnisB} {
		if _, err := os.Stat(filepath.Join(dir, name)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s: Pfad %s kommt mit Fehler %v, erwartet fehlend", was, name, err)
		}
	}
}

// TestDateTimeFormatBuild prüft jede typisierte Formatklasse vor der Ablage und bei gültigem Mock den tatsächlichen Schreiber.
func TestDateTimeFormatBuild(t *testing.T) {
	modi := []string{"record", "replay", "mock", "hybrid"}
	for _, version := range []string{"2.0", "4.0", "", "2"} {
		for _, format := range datetimeBuildFormate() {
			for _, modus := range modi {
				v := neuVersionHaken()
				dir := t.TempDir()
				k := versionKonfig(dir, modus, []string{version})
				k.Dienste[0].DateTimeFormat = format
				vorher := k.Dienste[0]
				was := fmt.Sprintf("Modus %s, Version %q, Format %q", modus, version, format)
				h, err := bootstrap.BuildMit(context.Background(), k, nil, v.bauteile())
				if k.Dienste[0] != vorher {
					t.Errorf("%s: Dienstliste verändert: %+v", was, k.Dienste)
				}
				if datetimeBuildFormatGueltig(version, format) && (version != "2.0" || modus != "hybrid") {
					if err != nil || h == nil {
						t.Errorf("%s: Build liefert %v, erwartet Handle", was, err)
					} else if modus == "mock" {
						wirksam := version
						if wirksam == "" {
							wirksam = "4.0"
						}
						pruefeDateTimeSchreiber(t, was, v.mock[0].Dienste[0].Codecs, wirksam, format)
					}
					if h != nil {
						_ = h.Herunterfahren(context.Background())
					}
					continue
				}
				pruefeDateTimeBuildFehler(t, was, dir, h, err, v)
			}
		}
	}
}

// TestDateTimeFormatBuildDienste prüft die typisierte Schreibform an jeder Position in Listen mit bis zu drei Diensten.
func TestDateTimeFormatBuildDienste(t *testing.T) {
	for _, version := range []string{"2.0", "4.0", ""} {
		for _, format := range datetimeBuildFormate() {
			if datetimeBuildFormatGueltig(version, format) {
				continue
			}
			for _, modus := range versionModi([]string{version}) {
				for n := 1; n <= 3; n++ {
					for i := 0; i < n; i++ {
						versionen := make([]string, n)
						for j := range versionen {
							versionen[j] = "4.0"
						}
						versionen[i] = version
						v, dir := neuVersionHaken(), t.TempDir()
						k := versionKonfig(dir, modus, versionen)
						k.Dienste[i].DateTimeFormat = format
						vorher := slices.Clone(k.Dienste)
						h, err := bootstrap.BuildMit(context.Background(), k, nil, v.bauteile())
						was := fmt.Sprintf("Modus %s, Version %q, Format %q, Dienst %d von %d", modus, version, format, i+1, n)
						if !slices.Equal(k.Dienste, vorher) {
							t.Errorf("%s: Dienstliste verändert: %+v", was, k.Dienste)
						}
						pruefeDateTimeBuildFehler(t, was, dir, h, err, v)
					}
				}
			}
		}
	}
}

// TestDateTimeFormatJeDienst prüft zwei V2-Schreibformen und V4 im selben Mock in allen Dienstreihenfolgen.
func TestDateTimeFormatJeDienst(t *testing.T) {
	versionen, formate := []string{"2.0", "2.0", "4.0"}, []string{"sap", "iso8601", ""}
	for _, folge := range [][]int{{0, 1, 2}, {0, 2, 1}, {1, 0, 2}, {1, 2, 0}, {2, 0, 1}, {2, 1, 0}} {
		k := versionKonfig(t.TempDir(), "mock", []string{versionen[folge[0]], versionen[folge[1]], versionen[folge[2]]})
		for i, j := range folge {
			k.Dienste[i].DateTimeFormat = formate[j]
		}
		v := neuVersionHaken()
		h, err := bootstrap.BuildMit(context.Background(), k, nil, v.bauteile())
		if err != nil {
			t.Fatalf("Build für Folge %v: %v", folge, err)
		}
		for i, j := range folge {
			pruefeDateTimeSchreiber(t, fmt.Sprintf("Folge %v an Position %d", folge, i), v.mock[0].Dienste[i].Codecs, versionen[j], formate[j])
		}
		_ = h.Herunterfahren(context.Background())
	}
}

// TestDateTimeFormatModi prüft Form- und Versionsverstöße auch bei hybrid und einem fremden Modus.
func TestDateTimeFormatModi(t *testing.T) {
	modi := []string{"record", "replay", "mock", "hybrid", "anderer"}
	formen := []datetimeForm{
		{}, {roh: "sap", wirksam: "sap"}, {roh: "iso8601", wirksam: "iso8601"}, {roh: "fremd", grund: datetimeAufzaehlung},
	}
	for _, modus := range modi {
		for _, v := range plusVersionen() {
			for _, f := range formen {
				for _, datei := range []bool{false, true} {
					pruefeDateTimeForm(t, modus, f, v, datei)
				}
			}
		}
	}
}

// TestDateTimeFormatDoppelsatzDiensteModi prueft die eigenstaendige
// Formatpruefung der Datei bei gesetztem Einzelschluessel ueber alle
// Modusklassen und die sechs Positionen in Dateien mit bis zu drei Diensten.
func TestDateTimeFormatDoppelsatzDiensteModi(t *testing.T) {
	for _, modus := range []string{"record", "replay", "mock", "hybrid", "anderer"} {
		for _, version := range []string{`,"odata_version":"4.0"`, "", `,"odata_version":"v2.0"`} {
			for _, feld := range []string{`"sap"`, `"iso8601"`, `"ISO8601"`, `true`} {
				for n := 1; n <= 3; n++ {
					for i := 0; i < n; i++ {
						eintraege := make([]string, n)
						for j := range eintraege {
							eintraege[j] = `,"upstream_url":"http://localhost/odata"`
						}
						eintraege[i] += version + `,"datetime_format":` + feld
						for _, einzeln := range []string{"sap", "iso8601", "arbitrary"} {
							env := append(plusDateiUmgebung(t, eintraege...), "MODE="+modus, "SERVICE_DATETIME_FORMAT="+einzeln)
							want := []string{zeile("SERVICE_DATETIME_FORMAT", "zugleich mit SERVICES_FILE gesetzt")}
							if modus == "anderer" {
								want = append(want, zeile("MODE", "Wert nicht in der Aufzählung: record, replay, mock, hybrid"))
							}
							key := fmt.Sprintf("SERVICES_FILE[%d]", i)
							if version == `,"odata_version":"v2.0"` {
								want = append(want, zeile(key+".odata_version", grundVersionAufzaehlung))
							}
							switch feld {
							case `"ISO8601"`:
								want = append(want, zeile(key+".datetime_format", datetimeAufzaehlung))
							case `true`:
								want = append(want, zeile(key+".datetime_format", grundNurZeichenkette))
							default:
								if version != `,"odata_version":"v2.0"` {
									want = append(want, zeile(key+".datetime_format", "nur für Version 2.0"))
								}
							}
							pruefeDateTimeLaden(t, fmt.Sprintf("Modus %s, Eintrag %d von %d, Version %s, Feld %s, Einzelwert %s",
								modus, i, n, version, feld, einzeln), env, want, 0, "")
						}
					}
				}
			}
		}
	}
}
