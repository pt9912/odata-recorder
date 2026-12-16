package bootstrap_test

import (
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
)

const (
	pageEnv   = "SERVICE_PAGE_SIZE"
	pageDatei = "SERVICES_FILE[0].page_size"
	pageGrund = "Ganzzahl von 1 bis 1000 erwartet"
)

func pageLies(t *testing.T, env []string, meldungen ...string) bootstrap.Konfiguration {
	t.Helper()
	k, err := bootstrap.LadeKonfiguration(env)
	if len(meldungen) == 0 {
		if err != nil {
			t.Fatalf("Konfiguration: %v", err)
		}
		return k
	}
	slices.Sort(meldungen)
	var f *bootstrap.KonfigFehler
	if !errors.As(err, &f) || f.Code() != model.CodeE2001 || !slices.Equal(f.Zeilen, meldungen) {
		t.Errorf("Konfiguration: %v, erwartet %q", err, meldungen)
	}
	keinDatenverzeichnis(t, env)
	return k
}

func pageFeld(version, groesse string) string {
	var felder string
	if version != "" {
		felder = `,"odata_version":` + version
	}
	if groesse != "" {
		felder += `,"page_size":` + groesse
	}
	return felder
}

func pageWerte(t *testing.T, k bootstrap.Konfiguration, want ...int) {
	t.Helper()
	got := make([]int, len(k.Dienste))
	for i, d := range k.Dienste {
		got[i] = d.PageSize
	}
	if !slices.Equal(got, want) {
		t.Errorf("Seitengrößen je Dienst %v, erwartet %v", got, want)
	}
}

func pageEingabe(t *testing.T, datei bool, version, wert string, fehlt bool) (env []string, schluessel, versionSchluessel string) {
	t.Helper()
	if datei {
		var rohVersion, groesse string
		if version != "" {
			rohVersion = versionJSON(t, version)
		}
		if !fehlt {
			groesse = versionJSON(t, wert)
		}
		return plusDateiUmgebung(t, pageFeld(rohVersion, groesse)), pageDatei, "SERVICES_FILE[0].odata_version"
	}
	env = versionEinzel(t)
	if version != "" {
		env = append(env, "SERVICE_ODATA_VERSION="+version)
	}
	if !fehlt {
		env = append(env, pageEnv+"="+wert)
	}
	return env, pageEnv, "SERVICE_ODATA_VERSION"
}

func TestPageSizeLesen(t *testing.T) {
	faelle := []struct {
		wert  string
		fehlt bool
		v2    int
	}{
		{fehlt: true, v2: 1000}, {v2: 1000}, {wert: " \t\r\n", v2: 1000},
		{wert: "1", v2: 1}, {wert: " 2\t", v2: 2}, {wert: "999", v2: 999}, {wert: "1000", v2: 1000},
	}
	zellen := 0
	for _, datei := range []bool{false, true} {
		for _, version := range []string{"2.0", "4.0", ""} {
			for _, f := range faelle {
				zellen++
				env, schluessel, _ := pageEingabe(t, datei, version, f.wert, f.fehlt)
				if version == "2.0" {
					pageWerte(t, pageLies(t, env), f.v2)
				} else if strings.Trim(f.wert, " \t\r\n") == "" {
					pageWerte(t, pageLies(t, env), 0)
				} else {
					pageLies(t, env, zeile(schluessel, "nur für Version 2.0"))
				}
			}
		}
	}
	zaehle(t, "Quelle × Version × Form", zellen, 2*3*7)
}

func TestPageSizeDienste(t *testing.T) {
	for _, version := range []string{`"2.0"`, `"4.0"`, ""} {
		want := 0
		if version == `"2.0"` {
			want = 1000
		}
		for _, tausch := range []bool{false, true} {
			felder := []string{pageFeld(`"2.0"`, `"7"`), pageFeld(version, `null`), pageFeld(`"2.0"`, `"42"`)}
			groessen := []int{7, want, 42}
			if tausch {
				slices.Reverse(felder)
				slices.Reverse(groessen)
			}
			pageWerte(t, pageLies(t, plusDateiUmgebung(t, felder...)), groessen...)
		}
	}
}

func pageUngueltigeFormen() []string {
	return []string{"0", "0001", "01", "1001", "10000", "-1", "+1", "1.0", "1e2", "1,0", "1_0", "1 0", "x",
		"9999999999999999999999", string(rune(0xFF11)), "1" + string(rune(0xA0)), string(rune(0x85)) + "1", "\v1", "1\f"}
}

func TestPageSizeFormUndVersion(t *testing.T) {
	formen := pageUngueltigeFormen()
	zahl := 0
	for _, datei := range []bool{false, true} {
		for _, version := range []string{"2.0", "4.0", "", "3.0"} {
			for _, wert := range formen {
				zahl++
				env, schluessel, versionsName := pageEingabe(t, datei, version, wert, false)
				soll := []string{zeile(schluessel, pageGrund)}
				if version == "3.0" {
					soll = append(soll, zeile(versionsName, "Wert nicht in der Aufzählung: 4.0, 2.0"))
				}
				pageLies(t, env, soll...)
			}
		}
		for _, form := range []struct {
			wert  string
			fehlt bool
		}{{"5", false}, {"", false}, {"", true}} {
			env, _, versionsName := pageEingabe(t, datei, "3.0", form.wert, form.fehlt)
			pageLies(t, env, zeile(versionsName, "Wert nicht in der Aufzählung: 4.0, 2.0"))
		}
	}
	zaehle(t, "Quelle × Version × ungültige Form", zahl, 2*4*19)
}

func TestPageSizeASCII(t *testing.T) {
	zahl := 0
	for _, datei := range []bool{false, true} {
		for c := range 128 {
			for i := range 3 {
				zeichen := []byte("123")
				zeichen[i] = byte(c)
				roh := string(zeichen)
				normal := strings.Trim(roh, " \t\r\n")
				wert, err := strconv.Atoi(normal)
				env, key, _ := pageEingabe(t, datei, "2.0", roh, false)
				if err != nil || wert < 1 || strings.ContainsAny(normal[:1], "+-0") {
					pageLies(t, env, zeile(key, pageGrund))
				} else {
					pageWerte(t, pageLies(t, env), wert)
				}
				zahl++
			}
		}
	}
	zaehle(t, "Quelle × ASCII × Stelle", zahl, 2*128*3)
}

func TestPageSizeDateityp(t *testing.T) {
	for _, version := range []string{`"2.0"`, `"4.0"`, ""} {
		for _, groesse := range versionT() {
			pageLies(t, plusDateiUmgebung(t, pageFeld(version, groesse)), zeile(pageDatei, "muss eine Zeichenkette sein"))
		}
	}
	versionFehler := zeile("SERVICES_FILE[0].odata_version", "muss eine Zeichenkette sein")
	for _, version := range versionT() {
		pageLies(t, plusDateiUmgebung(t, pageFeld(version, `"5"`)), versionFehler)
		pageLies(t, plusDateiUmgebung(t, pageFeld(version, `"01"`)), versionFehler, zeile(pageDatei, pageGrund))
		for _, groesse := range versionT() {
			pageLies(t, plusDateiUmgebung(t, pageFeld(version, groesse)), versionFehler, zeile(pageDatei, "muss eine Zeichenkette sein"))
		}
	}
}

func TestPageSizeQuellen(t *testing.T) {
	for _, wert := range []string{"", " \t\r\n"} {
		env := append(plusDateiUmgebung(t, pageFeld(`"2.0"`, `"23"`)), pageEnv+"="+wert)
		pageWerte(t, pageLies(t, env), 23)
	}
	for _, wert := range []string{"5", "+5", "1001", string(rune(0xA0))} {
		for _, groesse := range []string{`"23"`, `"01"`} {
			env := append(plusDateiUmgebung(t, pageFeld(`"2.0"`, groesse)), pageEnv+"="+wert)
			soll := []string{zeile(pageEnv, "zugleich mit SERVICES_FILE gesetzt")}
			if groesse == `"01"` {
				soll = append(soll, zeile(pageDatei, pageGrund))
			}
			pageLies(t, env, soll...)
		}
	}
}

func TestPageSizeLetztesFeld(t *testing.T) {
	beispiele := []string{`"6"`, `"9"`, `"01"`, `true`, `null`, `""`}
	for _, erstes := range beispiele {
		for j, letztes := range beispiele {
			env := plusDateiUmgebung(t, pageFeld(`"2.0"`, erstes)+`,"page_size":`+letztes)
			switch j {
			case 0, 1:
				pageWerte(t, pageLies(t, env), []int{6, 9}[j])
			case 2:
				pageLies(t, env, zeile(pageDatei, pageGrund))
			case 3:
				pageLies(t, env, zeile(pageDatei, "muss eine Zeichenkette sein"))
			default:
				pageWerte(t, pageLies(t, env), 1000)
			}
		}
	}
}

func TestBuildPageSize(t *testing.T) {
	for _, modus := range []string{"record", "replay", "mock", "hybrid"} {
		for _, version := range []string{"2.0", "4.0", ""} {
			for _, groesse := range []int{-1, 0, 1, 2, 999, 1000, 1001} {
				if modus == "hybrid" && version == "2.0" {
					continue
				}
				pruefeBuildPageSize(t, modus, version, groesse)
			}
		}
	}
}

func pruefeBuildPageSize(t *testing.T, modus, version string, groesse int) {
	t.Helper()
	t.Run(fmt.Sprintf("%s/%s/%d", modus, version, groesse), func(t *testing.T) {
		ctx := context.Background()
		v := neuVersionHaken()
		k := versionKonfig(t.TempDir(), modus, []string{version})
		k.Dienste[0].PageSize = groesse
		h, err := bootstrap.BuildMit(ctx, k, nil, v.bauteile())
		if h != nil {
			t.Cleanup(func() { _ = h.Herunterfahren(ctx) })
		}
		if groesse < 0 || groesse > 1000 || version != "2.0" && groesse != 0 {
			if h != nil || !errors.Is(err, model.ErrUngueltig) || v.oeffnen != 0 {
				t.Errorf("Build: Handle %t, Fehler %v, Ablage %d-mal geöffnet", h != nil, err, v.oeffnen)
			}
			return
		}
		if err != nil || h == nil {
			t.Fatalf("Build: Handle %t, Fehler %v", h != nil, err)
		}
		want := groesse
		if version == "2.0" && groesse == 0 {
			want = 1000
		}
		if got := bootstrap.PageSizeVon(h, 0); got != want || k.Dienste[0].PageSize != groesse {
			t.Errorf("PageSize im Handle %d, erwartet %d, Eingabe %d, erwartet %d", got, want, k.Dienste[0].PageSize, groesse)
		}
	})
}

type pageStartwert struct {
	text, datei string
	fehlt       bool
}

func (w pageStartwert) json(t *testing.T) string {
	t.Helper()
	if w.fehlt {
		return ""
	}
	if w.datei != "" {
		return w.datei
	}
	return versionJSON(t, w.text)
}

type pageRangVersion struct {
	wert           pageStartwert
	wirksam, grund string
}

func pageRangVersionen(datei bool) []pageRangVersion {
	versionen := []pageRangVersion{
		{wert: pageStartwert{fehlt: true}, wirksam: "4.0"},
		{wirksam: "4.0"},
		{wert: pageStartwert{text: " \t\n\r"}, wirksam: "4.0"},
		{wert: pageStartwert{text: "4.0"}, wirksam: "4.0"},
		{wert: pageStartwert{text: "2.0"}, wirksam: "2.0"},
		{wert: pageStartwert{text: "3.0"}, grund: "Wert nicht in der Aufzählung: 4.0, 2.0"},
	}
	if datei {
		versionen = append(versionen, pageRangVersion{wert: pageStartwert{datei: "null"}, wirksam: "4.0"})
		for _, roh := range versionT() {
			versionen = append(versionen, pageRangVersion{wert: pageStartwert{datei: roh}, grund: "muss eine Zeichenkette sein"})
		}
	}
	return versionen
}

type pageRangGroesse struct {
	wert  pageStartwert
	zahl  int
	grund string
}

func pageRangGroessen(datei bool) []pageRangGroesse {
	groessen := []pageRangGroesse{
		{wert: pageStartwert{fehlt: true}}, {}, {wert: pageStartwert{text: " \t\n\r"}},
		{wert: pageStartwert{text: "1"}, zahl: 1}, {wert: pageStartwert{text: " 2\t"}, zahl: 2},
		{wert: pageStartwert{text: "999"}, zahl: 999}, {wert: pageStartwert{text: "1000"}, zahl: 1000},
	}
	for _, form := range pageUngueltigeFormen() {
		groessen = append(groessen, pageRangGroesse{wert: pageStartwert{text: form}, grund: pageGrund})
	}
	if datei {
		groessen = append(groessen, pageRangGroesse{wert: pageStartwert{datei: "null"}})
		for _, roh := range versionT() {
			groessen = append(groessen, pageRangGroesse{wert: pageStartwert{datei: roh}, grund: "muss eine Zeichenkette sein"})
		}
	}
	return groessen
}

func pageRangUmgebung(t *testing.T, datei bool, modus string, version, groesse pageStartwert) (env []string, groessenSchluessel, versionsSchluessel string) {
	t.Helper()
	if datei {
		felder := pageFeld(version.json(t), groesse.json(t)) + `,"upstream_url":"https://example.test/odata"`
		return append(plusDateiUmgebung(t, felder), "MODE="+modus), pageDatei, "SERVICES_FILE[0].odata_version"
	}
	env = versionEinzel(t, "MODE="+modus)
	if !version.fehlt {
		env = append(env, "SERVICE_ODATA_VERSION="+version.text)
	}
	if !groesse.fehlt {
		env = append(env, pageEnv+"="+groesse.text)
	}
	return env, pageEnv, "SERVICE_ODATA_VERSION"
}

func pageModusGrund(modus string, hatV2 bool) string {
	switch {
	case modus == "fremd":
		return "Wert nicht in der Aufzählung: record, replay, mock, hybrid"
	case modus == "hybrid" && hatV2:
		return "Modus hybrid für Version 2.0 nicht unterstützt"
	default:
		return ""
	}
}

func pageRangMeldungen(version pageRangVersion, groesse pageRangGroesse, gSchluessel, vSchluessel string) []string {
	var meldungen []string
	if version.grund != "" {
		meldungen = append(meldungen, zeile(vSchluessel, version.grund))
	}
	switch {
	case groesse.grund != "":
		meldungen = append(meldungen, zeile(gSchluessel, groesse.grund))
	case groesse.zahl != 0 && version.wirksam == "4.0":
		meldungen = append(meldungen, zeile(gSchluessel, "nur für Version 2.0"))
	}
	return meldungen
}

func pageRangWirksameGroesse(version pageRangVersion, groesse pageRangGroesse) int {
	if version.wirksam == "2.0" && groesse.zahl == 0 {
		return 1000
	}
	return groesse.zahl
}

func pruefePageSizeRang(t *testing.T, datei bool, modus string, version pageRangVersion, groesse pageRangGroesse) {
	t.Helper()
	env, gSchluessel, vSchluessel := pageRangUmgebung(t, datei, modus, version.wert, groesse.wert)
	meldungen := pageRangMeldungen(version, groesse, gSchluessel, vSchluessel)
	if grund := pageModusGrund(modus, version.wirksam == "2.0"); grund != "" {
		meldungen = append(meldungen, zeile("MODE", grund))
	}
	k := pageLies(t, env, meldungen...)
	if len(meldungen) == 0 {
		pageWerte(t, k, pageRangWirksameGroesse(version, groesse))
	}
}

func TestPageSizeInJedemModus(t *testing.T) {
	zahl := 0
	for _, datei := range []bool{false, true} {
		for _, modus := range []string{"record", "replay", "mock", "hybrid", "", "fremd"} {
			t.Run(fmt.Sprintf("Datei=%t/Modus=%q", datei, modus), func(t *testing.T) {
				groessen := pageRangGroessen(datei)
				for _, version := range pageRangVersionen(datei) {
					for _, groesse := range groessen {
						pruefePageSizeRang(t, datei, modus, version, groesse)
						zahl++
					}
				}
			})
		}
	}
	zaehle(t, "Modus × Version × Form je Quelle", zahl, 6*(6*26+11*31))
}

type pageDateiDienst struct {
	version pageRangVersion
	groesse pageRangGroesse
}

func pageDateiKontrollen(modus string, anzahl int) []pageDateiDienst {
	dienste := make([]pageDateiDienst, anzahl)
	for i := range dienste {
		dienste[i].version = pageRangVersion{wert: pageStartwert{text: "4.0"}, wirksam: "4.0"}
		if modus != "hybrid" && i%2 == 0 {
			wert := 71 + i
			dienste[i] = pageDateiDienst{
				version: pageRangVersion{wert: pageStartwert{text: "2.0"}, wirksam: "2.0"},
				groesse: pageRangGroesse{wert: pageStartwert{text: strconv.Itoa(wert)}, zahl: wert},
			}
		}
	}
	return dienste
}

func pruefePageDatei(t *testing.T, modus, pfad, daten string, dienste []pageDateiDienst) {
	t.Helper()
	eintraege := make([]string, len(dienste))
	var meldungen []string
	hatV2 := false
	for i, d := range dienste {
		id := fmt.Sprintf("s%d", i)
		felder := pageFeld(d.version.wert.json(t), d.groesse.wert.json(t))
		eintraege[i] = fmt.Sprintf(`{"id":%q,"service_root":%q,"upstream_url":"https://example.test/odata"%s}`, id, "/"+id, felder)
		ort := fmt.Sprintf("SERVICES_FILE[%d]", i)
		meldungen = append(meldungen, pageRangMeldungen(d.version, d.groesse, ort+".page_size", ort+".odata_version")...)
		hatV2 = hatV2 || d.version.wirksam == "2.0"
	}
	if grund := pageModusGrund(modus, hatV2); grund != "" {
		meldungen = append(meldungen, zeile("MODE", grund))
	}
	schreibeDatei(t, pfad, "["+strings.Join(eintraege, ",")+"]", 0o600)
	k := pageLies(t, []string{"MODE=" + modus, "DATA_DIR=" + daten, "SERVICES_FILE=" + pfad}, meldungen...)
	pruefePageDateiErgebnis(t, daten, dienste, k, len(meldungen) == 0)
}

func pruefePageDateiErgebnis(t *testing.T, daten string, dienste []pageDateiDienst, k bootstrap.Konfiguration, gueltig bool) {
	t.Helper()
	info, err := os.Stat(daten)
	if gueltig {
		if err != nil || !info.IsDir() {
			t.Errorf("Datei geladen: DATA_DIR kein Verzeichnis, Stat meldet %v", err)
		}
		if len(k.Dienste) != len(dienste) {
			t.Errorf("Dienste %d, erwartet %d", len(k.Dienste), len(dienste))
		} else {
			for i, d := range dienste {
				id := fmt.Sprintf("s%d", i)
				want := pageRangWirksameGroesse(d.version, d.groesse)
				if got := k.Dienste[i]; got.ID != id || got.Root != "/"+id || got.Version != d.version.wirksam || got.PageSize != want {
					t.Errorf("Dienst %d: id %q, Root %q, Version %q, Größe %d, erwartet %s, /%s, %q, %d",
						i, got.ID, got.Root, got.Version, got.PageSize, id, id, d.version.wirksam, want)
				}
			}
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("Datei abgewiesen: DATA_DIR wurde berührt, Stat meldet %v", err)
	}
	if err == nil {
		if err := os.Remove(daten); err != nil {
			t.Fatal(err)
		}
	}
}

func TestPageSizeDateiDienstposition(t *testing.T) {
	zahl := 0
	versionen, groessen := pageRangVersionen(true), pageRangGroessen(true)
	for _, modus := range []string{"record", "replay", "mock", "hybrid", "", "fremd"} {
		for n := 1; n <= 4; n++ {
			for pos := range n {
				t.Run(fmt.Sprintf("Modus=%q/Länge=%d/Index=%d", modus, n, pos), func(t *testing.T) {
					basis := t.TempDir()
					pfad, daten := filepath.Join(basis, "services.json"), filepath.Join(basis, "data")
					dienste := pageDateiKontrollen(modus, n)
					for _, version := range versionen {
						for _, groesse := range groessen {
							dienste[pos] = pageDateiDienst{version, groesse}
							pruefePageDatei(t, modus, pfad, daten, dienste)
							zahl++
						}
					}
				})
			}
		}
	}
	zaehle(t, "Modus × Version × Größe × Listenposition", zahl, 6*11*31*10)
}

func TestPageSizeDateiFehlerMehrererDienste(t *testing.T) {
	fehler := pageDateiDienst{
		version: pageRangVersion{wert: pageStartwert{datei: "[]"}, grund: "muss eine Zeichenkette sein"},
		groesse: pageRangGroesse{wert: pageStartwert{text: "01"}, grund: pageGrund},
	}
	v4 := pageDateiDienst{
		version: pageRangVersion{wert: pageStartwert{text: "4.0"}, wirksam: "4.0"},
		groesse: pageRangGroesse{wert: pageStartwert{text: "2"}, zahl: 2},
	}
	zahl := 0
	for _, modus := range []string{"record", "replay", "mock", "hybrid", "", "fremd"} {
		basis := t.TempDir()
		pfad, daten := filepath.Join(basis, "services.json"), filepath.Join(basis, "data")
		for n := 2; n <= 4; n++ {
			for i := range n {
				for j := range n {
					if i == j {
						continue
					}
					dienste := pageDateiKontrollen(modus, n)
					dienste[i], dienste[j] = fehler, v4
					pruefePageDatei(t, modus, pfad, daten, dienste)
					zahl++
				}
			}
		}
	}
	zaehle(t, "Modi × geordnete Paare verschiedener Positionen", zahl, 6*(2+6+12))
}

func TestBuildPageSizeDienste(t *testing.T) {
	versionen := []string{"2.0", "4.0", "2.0", "2.0"}
	werte := []int{7, 0, 0, 42}
	wirksam := []int{7, 0, 1000, 42}
	for _, tausch := range []bool{false, true} {
		if tausch {
			slices.Reverse(versionen)
			slices.Reverse(werte)
			slices.Reverse(wirksam)
		}
		ctx := context.Background()
		k := versionKonfig(t.TempDir(), "mock", versionen)
		for i, wert := range werte {
			k.Dienste[i].PageSize = wert
		}
		v := neuVersionHaken()
		h, err := bootstrap.BuildMit(ctx, k, nil, v.bauteile())
		if err != nil || h == nil {
			t.Fatalf("Build: Handle %t, Fehler %v", h != nil, err)
		}
		t.Cleanup(func() { _ = h.Herunterfahren(ctx) })
		for i, soll := range wirksam {
			if got := bootstrap.PageSizeVon(h, i); got != soll || k.Dienste[i].PageSize != werte[i] {
				t.Errorf("Dienst %d: größe %d, erwartet %d, Eingabe %d, erwartet %d", i, got, soll, k.Dienste[i].PageSize, werte[i])
			}
		}
	}
}

func TestBuildPageSizeUngueltigerDienst(t *testing.T) {
	zahl := 0
	for _, modus := range []string{"record", "replay", "mock", "hybrid"} {
		for _, version := range []string{"2.0", "4.0", "", "3.0"} {
			for _, groesse := range []int{-2, -1, 0, 1, 2, 999, 1000, 1001, 1002} {
				if buildPageSizeGueltig(modus, version, groesse) {
					continue
				}
				for n := 1; n <= 4; n++ {
					for pos := range n {
						pruefeUngueltigenPageDienst(t, modus, version, groesse, n, pos)
						zahl++
					}
				}
			}
		}
	}
	zaehle(t, "ungültige Modus-/Versions-/Werteformen × Listenpositionen", zahl, 121*10)
}

func buildPageSizeGueltig(modus, version string, groesse int) bool {
	switch version {
	case "2.0":
		return modus != "hybrid" && groesse >= 0 && groesse <= 1000
	case "4.0", "":
		return groesse == 0
	default:
		return false
	}
}

func pruefeUngueltigenPageDienst(t *testing.T, modus, version string, groesse, anzahl, position int) {
	t.Helper()
	versionen := slices.Repeat([]string{"4.0"}, anzahl)
	versionen[position] = version
	ctx := context.Background()
	k := versionKonfig(t.TempDir(), modus, versionen)
	k.Dienste[position].PageSize = groesse
	v := neuVersionHaken()
	h, err := bootstrap.BuildMit(ctx, k, nil, v.bauteile())
	if h != nil {
		_ = h.Herunterfahren(ctx)
	}
	if h != nil || !errors.Is(err, model.ErrUngueltig) || v.oeffnen != 0 {
		t.Errorf("Build(%s, Version %q, Größe %d, Position %d von %d): Handle %t, Fehler %v, Ablage %d-mal geöffnet",
			modus, version, groesse, position+1, anzahl, h != nil, err, v.oeffnen)
	}
}
