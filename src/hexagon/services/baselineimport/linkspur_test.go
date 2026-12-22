package baselineimport_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
	"github.com/pt9912/odata-recorder/src/hexagon/services/baselineimport"
)

// I1/M3: aktive Linkspur trennt gewöhnliche Daten und Report; ohne Fähigkeit gelten Nr. 8 bis 14.
func TestLinkspurTrennung(t *testing.T) {
	for _, leer := range []bool{false, true} {
		var report string
		var alt []byte
		for i, aktiv := range []bool{false, true} {
			w, b := linkWelt(t, true)
			query := "$apply=ignoriert"
			if aktiv {
				query = "$expand=Viele"
			}
			s := linkSeite()
			if !leer {
				s = linkSeite(quelleLink("1", teil(mehr, model.LinkComplete, linkZiel("11", ""))), quelleLink("2"))
			}
			ex := b.linkAufnahme(linkSet, query, s)
			v := w.daten.nachRef[ex.ResponseBlob]
			v.seite = seite(linkEnt("Shop.Quelle", "3"))
			w.daten.nachRef[ex.ResponseBlob] = v
			r := linkImport(t, w)
			m, _ := linkRaw(t, w)
			delete(m, "link_evidence")
			aktuell, err := jsonKanon(m)
			if err != nil {
				t.Fatal(err)
			}
			if i == 0 {
				alt, report = aktuell, r.Import.ReportJSON
			} else if !bytes.Equal(alt, aktuell) || report != r.Import.ReportJSON {
				t.Errorf("gewöhnlicher Bestand oder Report der Linkspur unterscheidet sich: %s", r.Import.ReportJSON)
			}
			if aktiv && !leer {
				linkPruefeManifest(t, w, linkSoll("1", mehr, "complete", []string{"11"}, ex))
			} else {
				linkPruefeManifest(t, w)
			}
			if got := uebersprungen(t, r); !reflect.DeepEqual(got, map[string]int{"query": 1}) {
				t.Errorf("Report: %v", got)
			}
		}
	}
	for _, variante := range []string{"nil-dienst", "nil-slot", "V4", "V2", "Fremd-mit-Faehigkeit"} {
		t.Run(variante, func(t *testing.T) {
			w, b := linkWelt(t, false)
			s := linkSeite(quelleLink("1", teil(mehr, model.LinkComplete)))
			ex := b.linkAufnahme(linkSet, "$expand=Viele", s)
			v := w.daten.nachRef[ex.ResponseBlob]
			v.seite = seite(linkEnt("Shop.Quelle", "3"))
			w.daten.nachRef[ex.ResponseBlob] = v
			satz := w.konfig.Dienste[0].Codecs
			switch variante {
			case "nil-dienst":
				w.konfig.Dienste[0].Codecs = nil
			case "nil-slot":
				satz.Linkseiten = nil
			case "V4":
				satz.Linkseiten = nil
				satz.Version = "4.0"
			case "Fremd-mit-Faehigkeit":
				satz.Version = "4.0"
			}
			r := linkImport(t, w)
			aktiv := variante == "V2" || variante == "Fremd-mit-Faehigkeit"
			if aktiv {
				linkAufrufe(t, w, ex)
				linkPruefeManifest(t, w, linkSoll("1", mehr, "complete", nil, ex))
				if got := uebersprungen(t, r); !reflect.DeepEqual(got, map[string]int{"query": 1}) {
					t.Errorf("Report aktiv: %v", got)
				}
			} else {
				linkAufrufe(t, w)
				linkPruefeManifest(t, w)
				if !slices.Contains(schluessel(entitaeten(manifest(t, w))), linkSet+"|3") || len(uebersprungen(t, r)) != 0 {
					t.Error("gewöhnliche Expand-Antwort am Bestandsweg fehlt")
				}
			}
		})
	}
}

// I2: Auswahlklassen, Randwerte und früherer Reportgrund bei Konkurrenz.
func TestLinkspurKandidaten(t *testing.T) {
	faelle := []struct {
		name, grund string
		a           aenderung
	}{
		{"methode", "methode", func(e *model.Exchange) { e.Method = "HEAD" }},
		{"klein", "methode", func(e *model.Exchange) { e.Method = "get" }},
		{"entity", "query", func(e *model.Exchange) { e.Path = "/Quellen(1)" }},
		{"fremd", "pfad", func(e *model.Exchange) { e.Path = "/Unbekannt" }},
		{"nav", "pfad", func(e *model.Exchange) { e.Path = "/Quellen(1)/Ein" }},
		{"capture-fehlgeschlagen", "capture", func(e *model.Exchange) { e.Capture = model.CaptureFailed }},
		{"capture-unvollstaendig", "capture", func(e *model.Exchange) { e.Capture = model.CaptureIncomplete }},
		{"capture-unbekannt", "capture", func(e *model.Exchange) { e.Capture = "fremd" }},
		{"status-unter", "status", status(199)},
		{"status-ueber", "status", status(201)},
		{"status-fehlt", "status", status(0)},
		{"body-fehlt", "body", func(e *model.Exchange) { e.ResponseBody = model.BodyAbsent }},
		{"body-verworfen", "body", func(e *model.Exchange) { e.ResponseBody = model.BodyDiscarded }},
		{"body-unbekannt", "body", func(e *model.Exchange) { e.ResponseBody = "fremd" }},
		{"key_redacted", "query", func(e *model.Exchange) { e.KeyRedacted = true }},
		{"query", "query", func(e *model.Exchange) { e.RawQuery += "&$inlinecount=allpages" }},
		{"mime", "query", ct("application/xml")},
		{"charset", "query", ct("application/json;charset=iso-8859-1")},
		{"kein_kopf", "query", ct()},
		{"zwei_kopf", "query", ct("application/json", "application/json")},
		{"kontext", "query", ct("application/json;odata.metadata=none")},
		{"projektion", "query", func(e *model.Exchange) { e.RawQuery += "&$select=Label" }},
	}
	rang := map[string]int{"methode": 1, "pfad": 2, "capture": 3, "status": 4, "body": 5, "query": 6}
	for i, a := range faelle {
		for j := i; j < len(faelle); j++ {
			c := faelle[j]
			t.Run(a.name+"/"+c.name, func(t *testing.T) {
				w, b := linkWelt(t, true)
				ex := b.linkAufnahme(linkSet, "$expand=Viele", linkSeite(), a.a, c.a)
				r := linkImport(t, w)
				linkAufrufe(t, w)
				for _, args := range w.p.argsVon("Blobs.Open") {
					if args[0] == ex.ResponseBlob && ex.ResponseBlob != "" {
						t.Error("ausgeschlossener Blob geöffnet")
					}
				}
				grund := a.grund
				if rang[c.grund] < rang[grund] {
					grund = c.grund
				}
				if got := uebersprungen(t, r); !reflect.DeepEqual(got, map[string]int{grund: 1}) {
					t.Errorf("Report %v, erwartet %s", got, grund)
				}
			})
		}
	}
	w, b := linkWelt(t, true)
	b.linkAufnahme(linkSet, "$expand=Viele", linkSeite())
	s := w.sessions.m[sitzungID]
	s.ServiceID = "fremder-dienst"
	w.sessions.m[sitzungID] = s
	if _, err := w.importiere(anfrage()); err == nil {
		t.Error("fremde Session angenommen")
	}
	linkAufrufe(t, w)
}

// I2: die gültigen Formen des vorhandenen Content-Type- und Body-Vertrags
// bleiben an der tatsächlichen Aufrufstelle der Linkspur lesbar.
func TestLinkspurZulaessigeKandidaten(t *testing.T) {
	for _, a := range []aenderung{
		ct("application/json"),
		ct(" Application/JSON ; charset=UTF-8"),
		ct(`application/json; charset="utf-8"; odata.metadata=minimal`),
		func(e *model.Exchange) { e.ResponseHeaders = map[string][]string{"cOnTeNt-TyPe": {"application/json"}} },
		func(e *model.Exchange) { e.ResponseRedact = model.RedactionApplied },
	} {
		w, b := linkWelt(t, false)
		e := b.linkAufnahme(linkSet, "$expand=Viele", linkSeite(quelleLink("1", teil(mehr, model.LinkComplete))), a)
		r := linkImport(t, w)
		linkAufrufe(t, w, e)
		linkPruefeManifest(t, w, linkSoll("1", mehr, "complete", nil, e))
		if got := uebersprungen(t, r); !reflect.DeepEqual(got, map[string]int{"query": 1}) {
			t.Errorf("Report eines zulässigen Link-Exchange: %v", got)
		}
	}
}

// I3: strikte Query einschließlich einfacher Namen, Grenzen und die ausschließliche Nebenoptionsmenge.
func TestLinkspurStartquery(t *testing.T) {
	gut := []string{"$expand=Viele", "%24expand=%56iele", "$expand=Viele,Ein", "$expand=Viele%2CEin",
		"$format=json&$expand=Viele&$orderby=Label+asc", "$expand=Viele&$orderby=Label%20asc&$format=", "&&$expand=Viele&&"}
	schlecht := []string{"", "$expand", "$expand=", "$expand=Viele,", "$expand=Viele,,Ein", "$expand=,Viele", "$expand=Viele,Viele",
		"$expand=Viele&%24expand=Ein", "$expand=Viele,Ein/Mehr", "$expand=Viele,Ein($top=1)", "$expand=Viele,*", "$expand=Viele,Ein.Name",
		"$expand=Viele,9a", "$expand=Viele,Ein+X", "$expand=Viele,Ein%20X", "$expand=Viele,Ein%2BX", "$expand=Viele,Ein%252C",
		"$expand=Viele,Ein;X", "$expand=Viele,Ein%00", "$expand=Viele,Ein%FF", "$expand=Viele,Ein%", "$expand=Viele,Ein%4",
		"$expand=Viele," + strings.Repeat("X", 129), "$expand=Viele&$skiptoken=1"}
	for _, opt := range []string{"$top", "$select", "$count", "$skip", "$inlinecount", "$filter", "$search", "$apply", "$compute", "$deltatoken", "$levels", "$schemaversion", "$index", "$Top", "$id", "custom", "@alias", ""} {
		schlecht = append(schlecht, "$expand=Viele&"+opt+"=1")
	}
	for _, defekt := range []string{"%", "%A", "%GG", "%FF", "%C3", "%00"} {
		for _, opt := range []string{"$format", "$orderby"} {
			schlecht = append(schlecht, "$expand=Viele&"+opt+defekt+"=1", "$expand=Viele&"+opt+"="+defekt)
		}
	}
	// Der Name neben Viele macht auch ungebundene Namen als Syntaxfälle prüfbar.
	gut = append(gut, "$expand=Viele,"+string(rune(0x03b1))+string(rune(0x0661)))
	for _, zeichen := range []rune{0x20, 0xa0, 0xfeff, 0x0301, 0x1f642, '+', '/', '.', ';', '(', ')'} {
		for _, name := range []string{string(zeichen) + "Name", "Na" + string(zeichen) + "me", "Name" + string(zeichen)} {
			schlecht = append(schlecht, "$expand=Viele,"+name)
		}
	}
	// Der unabhängige Zeichenorakel führt Namensanfang, Mitte und Ende
	// jeweils roh und prozentkodiert. Ziffern sind nur nach dem Anfang
	// erlaubt; die Kategorien Nl und No sind keine dezimalen Ziffern.
	for _, symbol := range []struct {
		r            rune
		anfang, rest bool
	}{
		{'A', true, true}, {'z', true, true}, {'_', true, true},
		{0x03b1, true, true}, {0x4e00, true, true}, {0x10400, true, true},
		{'0', false, true}, {'9', false, true}, {0x0661, false, true},
		{0x2163, false, false}, {0x00b2, false, false}, {0x0301, false, false},
		{0x20, false, false}, {0xa0, false, false}, {0xfeff, false, false},
		{'?', false, false}, {'/', false, false}, {'+', false, false},
	} {
		for pos, name := range []string{string(symbol.r) + "Ab", "A" + string(symbol.r) + "b", "Ab" + string(symbol.r)} {
			gilt := symbol.rest
			if pos == 0 {
				gilt = symbol.anfang
			}
			for _, form := range []string{name, url.PathEscape(name)} {
				query := "$expand=Viele," + form
				if gilt {
					gut = append(gut, query)
				} else {
					schlecht = append(schlecht, query)
				}
			}
		}
	}
	gut = append(gut, "$expand=Viele,"+strings.Repeat(string(rune(0x03b1)), 128), "$expand=Viele,viele")
	schlecht = append(schlecht, "$expand=Viele,"+strings.Repeat(string(rune(0x03b1)), 129), "$expand=Viele,%56iele")
	var namen []string
	for i := 0; i < 32; i++ {
		namen = append(namen, fmt.Sprintf("N%d", i))
	}
	gut = append(gut, "$expand=Viele,"+strings.Join(namen[:31], ","), "$expand=Viele,"+strings.Repeat("X", 128))
	schlecht = append(schlecht, "$expand=Viele,"+strings.Join(namen, ","), "$expand=Viele&$select=Id")
	for _, faelle := range []struct {
		queries []string
		lese    bool
	}{{gut, true}, {schlecht, false}} {
		for _, query := range faelle.queries {
			t.Run(query, func(t *testing.T) {
				w, b := linkWelt(t, true)
				ex := b.linkAufnahme(linkSet, query, linkSeite(quelleLink("1"), quelleLink("2")))
				linkImport(t, w)
				if faelle.lese {
					linkAufrufe(t, w, ex)
				} else {
					linkAufrufe(t, w)
				}
				linkPruefeManifest(t, w)
			})
		}
	}
}

// prozentLinkname kodiert alle UTF-8-Bytes und lässt auch ASCII-Buchstaben
// den Vergleich erst nach der Dekodierung durchlaufen.
func prozentLinkname(text string) string {
	const hex = "0123456789ABCDEF"
	b := make([]byte, 0, 3*len(text))
	for i := 0; i < len(text); i++ {
		c := text[i]
		b = append(b, '%', hex[c>>4], hex[c&15])
	}
	return string(b)
}

// linkNamensformen stellt dasselbe Symbol allein und an die drei Positionsklassen.
// Im Mittelwort ergäbe ein Komma zwei identische Namen.
func linkNamensformen(symbol string) [4]string {
	return [4]string{symbol, symbol + "Ab", "Ab" + symbol + "Ab", "Ab" + symbol}
}

// I3: jedes Unicode-Skalarzeichen an jeder Namenspositionsklasse in roh
// und vollständig prozentkodiert. Das Orakel liest die Unicode-Kategorien
// L und Nd direkt. Die übrigen Kategorien und ungültigen Einzelbytes sind
// fremde Namenzeichen.
func TestLinkspurZeichenalphabet(t *testing.T) {
	anzahl := 0
	buchstaben, ziffern := unicode.Categories["L"], unicode.Categories["Nd"]
	for r := rune(0); r <= utf8.MaxRune; r++ {
		if !utf8.ValidRune(r) {
			continue
		}
		anzahl++
		letter := unicode.Is(buchstaben, r)
		digit := unicode.Is(ziffern, r)
		linkAlphabetZeichen(t, string(r), r == '_' || letter, digit)
	}
	if anzahl != 1112064 {
		t.Fatalf("Unicode-Skalare: %d", anzahl)
	}
	for i := 128; i <= 255; i++ {
		linkAlphabetZeichen(t, string([]byte{byte(i)}), false, false)
	}
}

func linkAlphabetZeichen(t *testing.T, symbol string, anfang, ziffer bool) {
	roh := linkNamensformen(symbol)
	kodiert := linkNamensformen(prozentLinkname(symbol))
	for i, name := range roh {
		for code, form := range []string{name, kodiert[i]} {
			gueltig := anfang || i > 1 && ziffer
			want := name
			// Ein rohes & am Ende trennt ein leeres Query-Segment (SPEC-162 Nr. 1).
			if symbol == "&" && i == 3 && code == 0 {
				gueltig, want = true, "Ab"
			}
			got, folge := baselineimport.LinkQuery("$expand=" + form)
			if folge || gueltig && !slices.Equal(got, []string{want}) || !gueltig && got != nil {
				t.Fatalf("Zeichenbytes %x, Position %d, Form %q: Namen %q, Folge %v, gültig %v", symbol, i, form, got, folge, gueltig)
			}
		}
	}
}

// I3: vollständige ASCII-Zeichenklasse auch am öffentlichen Importweg.
// Der gültige Name Viele macht die übrigen Namen als Syntaxfälle prüfbar.
func TestLinkspurASCIIZeichenAmImport(t *testing.T) {
	for r := rune(0); r < 128; r++ {
		anfang := r == '_' || r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z'
		ziffer := r >= '0' && r <= '9'
		roh := linkNamensformen(string(r))
		kodiert := linkNamensformen(prozentLinkname(string(r)))
		for i, name := range roh {
			for code, form := range []string{name, kodiert[i]} {
				t.Run(fmt.Sprint(r, "/", i, "/", code), func(t *testing.T) {
					w, b := linkWelt(t, false)
					e := b.linkAufnahme(linkSet, "$expand=Viele,"+form, linkSeite(quelleLink("1", teil(mehr, model.LinkComplete))))
					linkImport(t, w)
					if anfang || i > 1 && ziffer || r == '&' && i == 3 && code == 0 {
						linkOeffnungen(t, w, e)
						linkAufrufe(t, w, e)
						linkPruefeManifest(t, w, linkSoll("1", mehr, "complete", nil, e))
					} else {
						linkOeffnungen(t, w)
						linkAufrufe(t, w)
						linkPruefeManifest(t, w)
					}
				})
			}
		}
	}
}

// linkOeffnungen prüft die tatsächlichen Blob-Opens nach den vier
// gewöhnlichen Antworten (Metadaten und drei Collections).
func linkOeffnungen(t *testing.T, w *welt, exs ...model.Exchange) {
	t.Helper()
	args := w.p.argsVon("Blobs.Open")
	if len(args) != 4+len(exs) {
		t.Fatalf("Open-Anzahl %d, erwartet %d", len(args), 4+len(exs))
	}
	for i, e := range exs {
		if args[4+i][0] != e.ResponseBlob {
			t.Errorf("Open %d: %v, erwartet %s", i, args[4+i], e.ResponseBlob)
		}
	}
}

// I3: jede Länge von 0 bis zur ersten Überschreitung der 128-Zeichen-Grenze,
// mit einem ein-, zwei-, drei- und vierbyteigen Unicode-Buchstaben.
func TestLinkspurNamenslaengen(t *testing.T) {
	for n := 0; n <= 129; n++ {
		for _, symbol := range []string{"A", string(rune(0x03b1)), string(rune(0x4e00)), string(rune(0x10400))} {
			name := strings.Repeat(symbol, n)
			for _, form := range []string{name, prozentLinkname(name)} {
				got, folge := baselineimport.LinkQuery("$expand=" + form)
				if folge || n > 0 && n <= 128 && !slices.Equal(got, []string{name}) || (n == 0 || n > 128) && got != nil {
					t.Fatalf("Namenslänge %d, Rune %x: %v %v", n, symbol, got, folge)
				}
			}
		}
	}
}

func linkExpandNamen(laenge int) []string {
	namen := make([]string, laenge)
	namen[0] = mehr
	for i := 1; i < laenge; i++ {
		namen[i] = fmt.Sprintf("N%d", i)
	}
	return namen
}

// linkDuplikatQuery bildet ein Paar bytegleicher dekodierter Namen mit
// unabhängig gewählten Schreibweisen an beiden Positionen.
func linkDuplikatQuery(namen []string, a, b, ac, bc int, komma string) string {
	teile := slices.Clone(namen)
	codes := []string{namen[a], prozentLinkname(namen[a]), strings.ToLower(prozentLinkname(namen[a]))}
	teile[a], teile[b] = codes[ac], codes[bc]
	return "$expand=" + strings.Join(teile, komma)
}

// I3: alle Paarpositionen jeder zulässigen Listengröße bis 32, beide
// Namens-Schreibweisen unabhängig und roher oder kodierter Trenner.
func TestLinkspurDuplikatPositionen(t *testing.T) {
	paare := 0
	for n := 1; n <= 32; n++ {
		namen := linkExpandNamen(n)
		for _, komma := range []string{",", "%2C", "%2c"} {
			got, folge := baselineimport.LinkQuery("$expand=" + strings.Join(namen, komma))
			if folge || !slices.Equal(got, namen) {
				t.Fatalf("eindeutige Liste %d: %v, %v", n, got, folge)
			}
		}
		for a := 0; a < n; a++ {
			for b := a + 1; b < n; b++ {
				paare++
				for ac := 0; ac < 3; ac++ {
					for bc := 0; bc < 3; bc++ {
						for _, komma := range []string{",", "%2C", "%2c"} {
							query := linkDuplikatQuery(namen, a, b, ac, bc, komma)
							got, folge := baselineimport.LinkQuery(query)
							if got != nil || folge {
								t.Fatalf("Duplikat n=%d, Paar=(%d,%d), Query %q: %v %v", n, a, b, query, got, folge)
							}
						}
					}
				}
			}
		}
	}
	if paare != 5456 {
		t.Fatalf("Duplikatpaare: %d", paare)
	}
}

// I3: jede der 496 Paarpositionen der maximalen Liste am tatsächlichen
// Importpfad. Der gebundene Name Viele steht in jeder Liste.
func TestLinkspurDuplikateAmImport(t *testing.T) {
	namen := linkExpandNamen(32)
	for a := 0; a < len(namen); a++ {
		for b := a + 1; b < len(namen); b++ {
			for i, codes := range [][2]int{{0, 0}, {1, 0}, {0, 2}} {
				t.Run(fmt.Sprint(a, "/", b, "/", i), func(t *testing.T) {
					w, bauer := linkWelt(t, false)
					query := linkDuplikatQuery(namen, a, b, codes[0], codes[1], ",")
					bauer.linkAufnahme(linkSet, query, linkSeite(quelleLink("1", teil(mehr, model.LinkComplete, linkZiel("11", "")))))
					linkImport(t, w)
					linkOeffnungen(t, w)
					linkAufrufe(t, w)
					linkPruefeManifest(t, w)
				})
			}
		}
	}
}

// I4/I9: die Folgeseite hält dieselbe Namensmenge, bindet aber in ihrer eigenen Query-Folge.
func TestLinkspurFolgequery(t *testing.T) {
	for _, f := range []struct {
		set, query string
		folgen     bool
	}{
		{linkSet, "$expand=Ein,Ohne,Viele&$skiptoken=1", true},
		{linkSet, "$format=json&$expand=Viele,Ein,Ohne&$skiptoken=1", true},
		{linkSet, "$expand=Ein,Viele&$skiptoken=1", false},
		{linkSet, "$expand=Ein,Ohne,Viele,Bedingt&$skiptoken=1", false},
		{linkSet, "$expand=Ein,Bedingt,Viele&$skiptoken=1", false},
		{"Andere", "$expand=Ein,Ohne,Viele&$skiptoken=1", false},
		{linkSet, "$expand=Ein,Ohne,Viele&$skiptoken=1&$select=Id", false},
		{linkSet, "$expand=Ein,Ohne,Viele&$skiptoken=%XX", false},
	} {
		t.Run(f.query+f.set, func(t *testing.T) {
			w, b := linkWelt(t, false)
			if f.set == "Andere" {
				linkMutationSet(w, func(ts []model.EntityType, ss []model.EntitySet, bs []model.NavigationBinding) ([]model.EntityType, []model.EntitySet, []model.NavigationBinding) {
					ss[2].EntityType = "Shop.Quelle"
					bs = append(bs, model.NavigationBinding{Set: "Andere", Path: mehr, Target: linkZielSet}, model.NavigationBinding{Set: "Andere", Path: ein, Target: linkZielSet})
					return ts, ss, bs
				})
			}
			start := b.linkAufnahme(linkSet, "$expand=Viele,Ein,Ohne", linkMitFolge(linkSeite(quelleLink("1", teil(mehr, model.LinkComplete, linkZiel("11", "")))), "/"+f.set+"?"+f.query))
			// Der Folgelink wird vom Pfad der Quell-Collection aus aufgelöst.
			// Root-relative Links enthalten den OData-Root.
			v := w.daten.nachRef[start.ResponseBlob]
			v.linkseite.Fortsetzung.URL = "/odata/v4" + v.linkseite.Fortsetzung.URL
			w.daten.nachRef[start.ResponseBlob] = v
			folge := b.linkAufnahme(f.set, f.query, linkSeite(quelleLink("2", teil(ein, model.LinkComplete))))
			linkImport(t, w)
			if f.folgen {
				linkAufrufe(t, w, start, folge)
				linkPruefeManifest(t, w, linkSoll("1", mehr, "complete", []string{"11"}, start, folge), linkSoll("2", ein, "complete", nil, start, folge))
				var navs []model.Linknavigation
				if strings.Contains(f.query, "$expand=Ein") {
					navs = []model.Linknavigation{linkNav(ein), linkNav(mehr)}
				} else {
					navs = []model.Linknavigation{linkNav(mehr), linkNav(ein)}
				}
				linkArgs(context.Background(), t, w, folge, 1, navs...)
			} else {
				linkAufrufe(t, w, start)
				linkPruefeManifest(t, w, linkSoll("1", mehr, "partial", []string{"11"}, start))
			}
		})
	}
}

// I5: lokale URI-Auflösung und Fremdformen gemäß Nr. 12 e.
func TestLinkspurURI(t *testing.T) {
	q := linkFolgeQuery(1)
	for _, f := range []struct {
		url string
		gut bool
	}{
		{"?" + q, true}, {"Quellen?" + q, true}, {"/odata/v4/Quellen?" + q, true}, {"https://UP.EXAMPLE:443/odata/v4/Quellen?" + q, true},
		{"http://up.example:443/odata/v4/Quellen?" + q, true}, {"//up.example/odata/v4/Quellen?" + q, true},
		{"./../v4/Quellen?" + q, true}, {"https://up.example/odata/v3/Quellen?" + q, false}, {"https://anderer.example/odata/v4/Quellen?" + q, false},
		{"https://up.example:80/odata/v4/Quellen?" + q, false}, {"http://up.example/odata/v4/Quellen?" + q, false},
		{"ftp://up.example:443/odata/v4/Quellen?" + q, false}, {"https://up.example/odata/v4X/Quellen?" + q, false},
		{"https://up.example/odata/v4/Andere?" + q, false}, {" " + q, false}, {"[REDACTED]", false},
	} {
		t.Run(f.url, func(t *testing.T) {
			w, b := linkWelt(t, false)
			start := b.linkAufnahme(linkSet, "$expand=Viele", linkMitFolge(linkSeite(quelleLink("1", teil(mehr, model.LinkComplete, linkZiel("11", "")))), f.url))
			folge := b.linkAufnahme(linkSet, q, linkSeite(quelleLink("2", teil(mehr, model.LinkComplete))))
			linkImport(t, w)
			if f.gut {
				linkAufrufe(t, w, start, folge)
				linkPruefeManifest(t, w, linkSoll("1", mehr, "complete", []string{"11"}, start, folge), linkSoll("2", mehr, "complete", nil, start, folge))
			} else {
				linkAufrufe(t, w, start)
				linkPruefeManifest(t, w, linkSoll("1", mehr, "partial", []string{"11"}, start))
			}
			if w.p.verbotenGerufen() != 0 {
				t.Error("verbotener Port aufgerufen")
			}
		})
	}
}

// I5: der Vary-Header der Bezugsseite gehört zum Match-Key der Folge.
func TestLinkspurVaryHeader(t *testing.T) {
	w, b := linkWelt(t, false)
	q := linkFolgeQuery(1)
	kopf := func(wert string) aenderung {
		return func(e *model.Exchange) { e.RequestHeaders = map[string][]string{"Accept": {wert}} }
	}
	a := b.linkAufnahme(linkSet, "$expand=Viele", linkMitFolge(linkSeite(quelleLink("1", teil(mehr, model.LinkComplete))), "?"+q), kopf("application/json"))
	b.linkAufnahme(linkSet, q, linkSeite(quelleLink("2", teil(mehr, model.LinkComplete, linkZiel("13", "")))), kopf("application/xml"))
	f := b.linkAufnahme(linkSet, q, linkSeite(quelleLink("2", teil(mehr, model.LinkComplete, linkZiel("11", "")))), kopf("application/json"))
	linkImport(t, w)
	linkAufrufe(t, w, a, f)
	linkPruefeManifest(t, w, linkSoll("1", mehr, "complete", nil, a, f), linkSoll("2", mehr, "complete", []string{"11"}, a, f))
}

// I6: erster späterer Treffer, Schleifenstatus, gleiches Blob und eigener Start.
func TestLinkspurErsterTreffer(t *testing.T) {
	for _, fall := range []string{"erster-gut", "erster-unlesbar", "erster-nicht-qualified", "selbstschleife", "mehrgliedrig", "nur-frueher", "gemeinsames-blob"} {
		t.Run(fall, func(t *testing.T) {
			w, b := linkWelt(t, false)
			q := linkFolgeQuery(1)
			b.linkAufnahme(linkSet, q, linkSeite(quelleLink("1", teil(mehr, model.LinkComplete, linkZiel("13", "")))))
			link := "?" + q
			if fall == "selbstschleife" {
				link = "?$expand=Viele"
			}
			start := b.linkAufnahme(linkSet, "$expand=Viele", linkMitFolge(linkSeite(quelleLink("1", teil(mehr, model.LinkComplete, linkZiel("11", "")))), link))
			var exs []model.Exchange
			exs = append(exs, start)
			var want []map[string]any
			if fall == "nur-frueher" || fall == "selbstschleife" {
				want = append(want, linkSoll("1", mehr, "partial", []string{"11"}, start))
			} else {
				var as []aenderung
				if fall == "erster-nicht-qualified" {
					as = append(as, status(500))
				}
				folgeseite := linkSeite(quelleLink("2", teil(mehr, model.LinkComplete, linkZiel("12", ""))))
				if fall == "mehrgliedrig" {
					folgeseite = linkMitFolge(folgeseite, "?$expand=Viele")
				}
				folge := b.linkAufnahme(linkSet, q, folgeseite, as...)
				if fall == "erster-unlesbar" {
					v := w.daten.nachRef[folge.ResponseBlob]
					v.err = &model.DatenFehler{Ursache: model.DatenSyntax}
					w.daten.nachRef[folge.ResponseBlob] = v
				}
				if fall != "erster-nicht-qualified" {
					exs = append(exs, folge)
				}
				b.linkAufnahme(linkSet, q, linkSeite(quelleLink("2", teil(mehr, model.LinkComplete, linkZiel("13", "")))))
				switch fall {
				case "erster-gut", "gemeinsames-blob":
					want = append(want, linkSoll("1", mehr, "complete", []string{"11"}, start, folge), linkSoll("2", mehr, "complete", []string{"12"}, start, folge))
					if fall == "gemeinsames-blob" {
						neu := b.linkAufnahme(linkSet, "$expand=Viele&$orderby=Id", folgeseite, func(e *model.Exchange) { e.ResponseBlob = folge.ResponseBlob })
						exs = append(exs, neu)
						want[1] = linkSoll("2", mehr, "complete", []string{"12"}, start, folge, neu)
					}
				case "mehrgliedrig":
					want = append(want, linkSoll("1", mehr, "partial", []string{"11"}, start), linkSoll("2", mehr, "partial", []string{"12"}, folge))
				default:
					want = append(want, linkSoll("1", mehr, "partial", []string{"11"}, start))
				}
			}
			linkImport(t, w)
			linkAufrufe(t, w, exs...)
			linkPruefeManifest(t, w, want...)
		})
	}
}

// I6: ein späterer Exchange mit demselben Match-Key bleibt ein eigener Start,
// der wiederholte Match-Key in der laufenden Kette ist eine Schleife.
func TestLinkspurSchleifeMitSpaeteremTreffer(t *testing.T) {
	for _, mehrgliedrig := range []bool{false, true} {
		w, b := linkWelt(t, false)
		q := "$expand=Viele"
		link := "?" + q
		folgeQuery := linkFolgeQuery(1)
		if mehrgliedrig {
			link = "?" + folgeQuery
		}
		a := b.linkAufnahme(linkSet, q, linkMitFolge(linkSeite(quelleLink("1", teil(mehr, model.LinkComplete))), link))
		exs := []model.Exchange{a}
		if mehrgliedrig {
			f := b.linkAufnahme(linkSet, folgeQuery, linkMitFolge(linkSeite(quelleLink("2")), "?"+q))
			exs = append(exs, f)
		}
		c := b.linkAufnahme(linkSet, q, linkSeite(quelleLink("2", teil(mehr, model.LinkComplete))))
		exs = append(exs, c)
		linkImport(t, w)
		linkAufrufe(t, w, exs...)
		linkPruefeManifest(t, w, linkSoll("1", mehr, "partial", nil, a), linkSoll("2", mehr, "complete", nil, c))
	}
}

// I6/I7/I9/P4: zwei Starts und gemeinsame Lesung mit je eigenem Abschluss und Belegseiten.
func TestLinkspurGemeinsameSeiten(t *testing.T) {
	for _, ersteOK := range []bool{false, true} {
		for _, zweiteOK := range []bool{false, true} {
			for _, lesbar := range []bool{false, true} {
				t.Run(fmt.Sprint(ersteOK, zweiteOK, lesbar), func(t *testing.T) {
					w, b := linkWelt(t, false)
					q := "$expand=Ein,Ohne,Viele&$skiptoken=1"
					r := "$expand=Viele,Ein,Ohne&$skiptoken=2"
					startSeite := func(ok bool, key string) model.Linkseite {
						count := int64(2)
						if !ok {
							count = 3
						}
						return linkMitAnzahl(linkMitFolge(linkSeite(quelleLink(key, teil(mehr, model.LinkComplete, linkZiel("11", "")))), "?"+q), count)
					}
					a := b.linkAufnahme(linkSet, "$expand=Viele,Ein,Ohne", startSeite(ersteOK, "1"))
					c := b.linkAufnahme(linkSet, "$expand=Ein,Viele,Ohne&$orderby=Label", startSeite(zweiteOK, "1"))
					folge := b.linkAufnahme(linkSet, q, linkMitFolge(linkSeite(quelleLink("2", teil(ein, model.LinkComplete))), "?"+r))
					letzte := b.linkAufnahme(linkSet, r, linkSeite(quelleLink("2")))
					if !lesbar {
						v := w.daten.nachRef[folge.ResponseBlob]
						v.err = &model.DatenFehler{Ursache: model.DatenStruktur}
						w.daten.nachRef[folge.ResponseBlob] = v
					}
					ctx := context.WithValue(context.Background(), satzCtxSchluessel{}, "gemeinsam")
					w.start()
					if _, err := w.imp.Import(ctx, anfrage()); err != nil {
						t.Fatal(err)
					}
					if lesbar {
						linkAufrufe(t, w, a, folge, letzte, c)
						linkArgs(ctx, t, w, a, 0, linkNav(mehr), linkNav(ein))
						linkArgs(ctx, t, w, folge, 1, linkNav(ein), linkNav(mehr))
						linkArgs(ctx, t, w, letzte, 2, linkNav(mehr), linkNav(ein))
						linkArgs(ctx, t, w, c, 3, linkNav(ein), linkNav(mehr))
						status := "partial"
						belege := []model.Exchange{a, c}
						belegeFolge := []model.Exchange{folge}
						if ersteOK || zweiteOK {
							status = "complete"
							belege = append(belege, folge, letzte)
							belegeFolge = []model.Exchange{}
							if ersteOK {
								belegeFolge = append(belegeFolge, a)
							}
							if zweiteOK {
								belegeFolge = append(belegeFolge, c)
							}
							belegeFolge = append(belegeFolge, folge, letzte)
						}
						linkPruefeManifest(t, w, linkSoll("1", mehr, status, []string{"11"}, belege...), linkSoll("2", ein, status, nil, belegeFolge...))
					} else {
						linkAufrufe(t, w, a, folge, c)
						linkPruefeManifest(t, w, linkSoll("1", mehr, "partial", []string{"11"}, a, c))
					}
				})
			}
		}
	}
}

// I6/I7: ein Treffer ohne Folgetoken ist zugleich ein eigener Start.
func TestLinkspurFolgeIstStart(t *testing.T) {
	w, b := linkWelt(t, false)
	q := "$expand=Viele&$orderby=Label"
	a := b.linkAufnahme(linkSet, "$expand=Viele", linkMitAnzahl(linkMitFolge(linkSeite(quelleLink("1", teil(mehr, model.LinkComplete))), "?"+q), 3))
	f := b.linkAufnahme(linkSet, q, linkMitAnzahl(linkSeite(quelleLink("2", teil(mehr, model.LinkComplete))), 1))
	linkImport(t, w)
	linkAufrufe(t, w, a, f)
	linkPruefeManifest(t, w, linkSoll("1", mehr, "partial", nil, a), linkSoll("2", mehr, "complete", nil, f))
}

// I7: erste Anzahl, spätere Anzahl, Abbruch und unabhängige gewöhnliche Quellmenge.
func TestLinkspurAbschluss(t *testing.T) {
	for _, komplett := range []bool{false, true} {
		for _, erste := range []int64{-1, 0, 1, 2, 3} {
			for _, schluessel := range [][]string{{"1", "1"}, {"1", "2"}, {"1", "3"}} {
				t.Run(fmt.Sprint(komplett, erste, schluessel), func(t *testing.T) {
					w, b := linkWelt(t, komplett)
					q := linkFolgeQuery(1)
					s := linkMitFolge(linkSeite(quelleLink(schluessel[0], teil(mehr, model.LinkComplete, linkZiel("11", "")))), "?"+q)
					if erste >= 0 {
						s = linkMitAnzahl(s, erste)
					}
					a := b.linkAufnahme(linkSet, "$expand=Viele", s)
					f := b.linkAufnahme(linkSet, q, linkMitAnzahl(linkSeite(quelleLink(schluessel[1])), 99))
					linkImport(t, w)
					linkAufrufe(t, w, a, f)
					anzahl := int64(2)
					if schluessel[0] == schluessel[1] {
						anzahl = 1
					}
					if (erste < 0 || erste == anzahl) && (!komplett || slices.Equal(schluessel, []string{"1", "2"})) {
						linkPruefeManifest(t, w, linkSoll("1", mehr, "complete", []string{"11"}, a, f))
					} else {
						linkPruefeManifest(t, w, linkSoll("1", mehr, "partial", []string{"11"}, a))
					}
				})
			}
		}
	}
}

// I7/I8: AnzahlUnbrauchbar ist eine eigene Achse zur Fortsetzung und Quellidentität.
func TestLinkspurVorlaeufigeSeiten(t *testing.T) {
	for _, anzahlPosition := range []int{-1, 0, 1} {
		for _, art := range []model.LinkfortsetzungArt{model.LinkEnde, model.LinkURL, model.LinkUnbrauchbar} {
			for _, leererKey := range []int{-1, 0, 1, 2} {
				t.Run(fmt.Sprint(anzahlPosition, art, leererKey), func(t *testing.T) {
					w, b := linkWelt(t, false)
					q := linkFolgeQuery(1)
					r := linkFolgeQuery(2)
					start := linkMitFolge(linkSeite(quelleLink("1", teil(mehr, model.LinkComplete, linkZiel("11", "")))), "?"+q)
					start.AnzahlUnbrauchbar = anzahlPosition == 0
					a := b.linkAufnahme(linkSet, "$expand=Viele", start)
					quellen := []model.Linkquelle{quelleLink("1"), quelleLink("2", teil(mehr, model.LinkComplete)), quelleLink("2")}
					if leererKey >= 0 {
						quellen[leererKey] = quelleLink("", teil(mehr, model.LinkPartial, linkZiel("13", "")))
					}
					s := linkSeite(quellen...)
					s.AnzahlUnbrauchbar = anzahlPosition == 1
					s.Fortsetzung = model.Linkfortsetzung{Art: art}
					if art == model.LinkURL {
						s.Fortsetzung.URL = "?" + r
					}
					f := b.linkAufnahme(linkSet, q, s)
					g := b.linkAufnahme(linkSet, r, linkSeite(quelleLink("2", teil(mehr, model.LinkComplete))))
					linkImport(t, w)
					folgt := art == model.LinkURL && leererKey < 0
					status := "partial"
					belege := []model.Exchange{a}
					if anzahlPosition < 0 && art != model.LinkUnbrauchbar && leererKey < 0 {
						status = "complete"
						belege = append(belege, f)
						if folgt {
							belege = append(belege, g)
						}
					}
					want := []map[string]any{linkSoll("1", mehr, status, []string{"11"}, belege...)}
					if leererKey != 1 {
						bb := []model.Exchange{f}
						if folgt {
							bb = append(bb, g)
						}
						if status == "complete" {
							bb = belege
						}
						want = append(want, linkSoll("2", mehr, status, nil, bb...))
					}
					if folgt {
						linkAufrufe(t, w, a, f, g)
					} else {
						linkAufrufe(t, w, a, f)
					}
					linkPruefeManifest(t, w, want...)
				})
			}
		}
	}
}

const (
	anzahlFehlt = iota
	anzahlPasst
	anzahlZuKlein
	anzahlZuGross
	anzahlUnbrauchbar
)

const (
	linkBestandNichtComplete = iota
	linkBestandGleich
	linkBestandAbweichend
)

// linkAnzahlvarianten führt die fünf Zählbefundklassen unabhängig
// auf jeder der tatsächlich gelesenen Seiten.
func linkAnzahlvarianten(seiten int) [][]int {
	varianten := [][]int{{}}
	for range seiten {
		var weiter [][]int
		for _, v := range varianten {
			for _, z := range []int{anzahlFehlt, anzahlPasst, anzahlZuKlein, anzahlZuGross, anzahlUnbrauchbar} {
				weiter = append(weiter, append(slices.Clone(v), z))
			}
		}
		varianten = weiter
	}
	return varianten
}

// I7: Anzahl und Fortsetzung sind unabhängig. Der Fokus liegt auf dem
// Start oder einem der zwei Folgeschritte, mit allen Zählbefunden der
// benachbarten gelesenen Seiten. Eine weitere Aufnahme bleibt unverbunden.
func TestLinkspurAnzahlFortsetzung(t *testing.T) {
	faelle := 0
	for fokus := range 3 {
		for _, art := range []model.LinkfortsetzungArt{model.LinkEnde, model.LinkURL, model.LinkUnbrauchbar} {
			gelesen := fokus + 1
			if art == model.LinkURL {
				gelesen++
			}
			for _, zahlen := range linkAnzahlvarianten(gelesen) {
				for _, bestand := range []int{linkBestandNichtComplete, linkBestandGleich, linkBestandAbweichend} {
					for _, positiv := range []bool{false, true} {
						faelle++
						t.Run(fmt.Sprint(fokus, "/", art, "/", zahlen, "/", bestand, "/", positiv), func(t *testing.T) {
							linkPruefeAnzahlFortsetzung(t, fokus, art, zahlen, bestand, positiv)
						})
					}
				}
			}
		}
	}
	if faelle != 6510 {
		t.Fatalf("Anzahl-/Fortsetzungsraster: %d Fälle", faelle)
	}
}

func linkPruefeAnzahlFortsetzung(t *testing.T, fokus int, art model.LinkfortsetzungArt, zahlen []int, bestand int, positiv bool) {
	t.Helper()
	w, b := linkWelt(t, bestand != linkBestandNichtComplete)
	var fokusZiele, nachbarZiele []string
	fokusTeil, nachbarTeil := teil(mehr, model.LinkComplete), teil(ein, model.LinkComplete)
	if positiv {
		fokusTeil.Ziele, fokusZiele = []model.Linkziel{linkZiel("11", "")}, []string{"11"}
	} else {
		nachbarTeil.Ziele, nachbarZiele = []model.Linkziel{linkZiel("12", "")}, []string{"12"}
	}
	query := func(i int) string {
		if i == 0 {
			return "$expand=Viele,Ein"
		}
		return fmt.Sprintf("$expand=Viele,Ein&$skiptoken=%d", i)
	}
	var exs, nachbarBelege []model.Exchange
	for i := range len(zahlen) + 1 {
		mitglied := nachbarTeil
		if i == fokus {
			mitglied = fokusTeil
		}
		quellen := []model.Linkquelle{quelleLink("1", mitglied)}
		if bestand != linkBestandAbweichend {
			quellen = append(quellen, quelleLink("2"))
		}
		s := linkSeite(quellen...)
		if i < len(zahlen) {
			switch zahlen[i] {
			case anzahlPasst:
				s = linkMitAnzahl(s, int64(len(quellen)))
			case anzahlZuKlein:
				s = linkMitAnzahl(s, int64(len(quellen)-1))
			case anzahlZuGross:
				s = linkMitAnzahl(s, int64(len(quellen)+1))
			case anzahlUnbrauchbar:
				s.AnzahlUnbrauchbar = true
			}
		}
		if i < fokus || i == fokus && art == model.LinkURL {
			s = linkMitFolge(s, "?"+query(i+1))
		} else if i == fokus && art == model.LinkUnbrauchbar {
			s.Fortsetzung = model.Linkfortsetzung{Art: art}
		}
		e := b.linkAufnahme(linkSet, query(i), s)
		if i < len(zahlen) {
			exs = append(exs, e)
			if i != fokus {
				nachbarBelege = append(nachbarBelege, e)
			}
		}
	}
	linkImport(t, w)
	linkOeffnungen(t, w, exs...)
	linkAufrufe(t, w, exs...)
	status, fokusBelege := "partial", []model.Exchange{exs[fokus]}
	if art != model.LinkUnbrauchbar && bestand != linkBestandAbweichend && (zahlen[0] == anzahlFehlt || zahlen[0] == anzahlPasst) && !slices.Contains(zahlen, anzahlUnbrauchbar) {
		status, fokusBelege, nachbarBelege = "complete", exs, exs
	}
	var want []map[string]any
	if len(zahlen) > 1 {
		want = append(want, linkSoll("1", ein, status, nachbarZiele, nachbarBelege...))
	}
	want = append(want, linkSoll("1", mehr, status, fokusZiele, fokusBelege...))
	linkPruefeManifest(t, w, want...)
}

// I8: die unlesbare Quelle lässt die konkreten positiven Nachbarquellen
// an jeder Position derselben gelesenen Seite erhalten.
func TestLinkspurPositiveNachbarn(t *testing.T) {
	for pos := range 3 {
		for _, ende := range []bool{false, true} {
			w, b := linkWelt(t, false)
			q := []model.Linkquelle{
				quelleLink("1", teil(mehr, model.LinkComplete, linkZiel("11", ""))),
				quelleLink("2", teil(mehr, model.LinkComplete, linkZiel("12", ""))),
			}
			q = slices.Insert(q, pos, quelleLink("", teil(mehr, model.LinkPartial, linkZiel("13", ""))))
			s := linkSeite(q...)
			if !ende {
				s = linkMitFolge(s, "?"+linkFolgeQuery(1))
			}
			e := b.linkAufnahme(linkSet, "$expand=Viele", s)
			b.linkAufnahme(linkSet, linkFolgeQuery(1), linkSeite(quelleLink("1", teil(mehr, model.LinkComplete, linkZiel("13", "")))))
			linkImport(t, w)
			linkAufrufe(t, w, e)
			linkPruefeManifest(t, w, linkSoll("1", mehr, "partial", []string{"11"}, e), linkSoll("2", mehr, "partial", []string{"12"}, e))
		}
	}
}

// I9: je Bindungsachse auch bei ausdrücklicher Leere.
func TestLinkspurBindungen(t *testing.T) {
	for _, name := range []string{mehr, ein, "Bedingt", "Ohne", "Mehrdeutig", "Fremd", "Unmodelliert"} {
		for _, fall := range []string{"bestand", "zielset-fehlt", "zieltyp-fremd", "zieltyp-abgeleitet", "quelltyp-fehlt", "doppeltes-binding"} {
			t.Run(name+"/"+fall, func(t *testing.T) {
				w, b := linkWelt(t, false)
				linkMutationSet(w, func(ts []model.EntityType, ss []model.EntitySet, bs []model.NavigationBinding) ([]model.EntityType, []model.EntitySet, []model.NavigationBinding) {
					switch fall {
					case "zielset-fehlt":
						for i := range bs {
							if bs[i].Path == name {
								bs[i].Target = "Unbekannt"
							}
						}
					case "zieltyp-fremd":
						ss[1].EntityType = "Shop.Quelle"
					case "zieltyp-abgeleitet":
						ss[1].EntityType = linkKind
					case "quelltyp-fehlt":
						ss[0].EntityType = "Shop.Unbekannt"
					case "doppeltes-binding":
						bs = append(bs, model.NavigationBinding{Set: linkSet, Path: name, Target: linkZielSet}, model.NavigationBinding{Set: linkSet, Path: name, Target: linkZielSet})
					}
					return ts, ss, bs
				})
				e := b.linkAufnahme(linkSet, "$expand="+name, linkSeite(quelleLink("1", teil(name, model.LinkComplete))))
				linkImport(t, w)
				if (name == mehr || name == ein) && (fall == "bestand" || fall == "zieltyp-abgeleitet") {
					linkAufrufe(t, w, e)
					linkPruefeManifest(t, w, linkSoll("1", name, "complete", nil, e))
				} else {
					linkAufrufe(t, w)
					linkPruefeManifest(t, w)
				}
			})
		}
	}
}

// I9: geerbte wirksame Navigation und endliche Zieltypkette.
func TestLinkspurGeerbteBindung(t *testing.T) {
	for _, zieltyp := range []string{linkKind, "Shop.Enkel", "Shop.ZyklusA", "Shop.Unbekannt"} {
		w, b := linkWelt(t, false)
		linkMutationSet(w, func(ts []model.EntityType, ss []model.EntitySet, bs []model.NavigationBinding) ([]model.EntityType, []model.EntitySet, []model.NavigationBinding) {
			q := ts[0]
			q.Name, q.BaseType = "Shop.QuelleKind", q.Name
			ts = append(ts, q, model.EntityType{Name: "Shop.Enkel", BaseType: linkKind},
				model.EntityType{Name: "Shop.ZyklusA", BaseType: "Shop.ZyklusB"}, model.EntityType{Name: "Shop.ZyklusB", BaseType: "Shop.ZyklusA"})
			ss[0].EntityType = q.Name
			ss[1].EntityType = zieltyp
			return ts, ss, bs
		})
		e := b.linkAufnahme(linkSet, "$expand=Viele", linkSeite(quelleLink("1", teil(mehr, model.LinkComplete))))
		linkImport(t, w)
		if zieltyp == linkKind || zieltyp == "Shop.Enkel" {
			linkAufrufe(t, w, e)
			linkPruefeManifest(t, w, linkSoll("1", mehr, "complete", nil, e))
		} else {
			linkAufrufe(t, w)
			linkPruefeManifest(t, w)
		}
	}
}

// I10: exakter tatsächlicher Typ und kanonischer Schlüssel im gebundenen Set.
func TestLinkspurEndpunkte(t *testing.T) {
	for _, key := range []string{"11", "12", "13", "99", "100", ""} {
		for _, typ := range []string{"", linkBasis, linkKind, linkGeschwister, "Shop.Fremd"} {
			for _, pos := range []int{0, 1, 2} {
				t.Run(fmt.Sprint(key, "/", typ, "/", pos), func(t *testing.T) {
					w, b := linkWelt(t, false)
					ziele := []model.Linkziel{linkZiel("11", ""), linkZiel("11", "")}
					ziele = slices.Insert(ziele, pos, linkZiel(key, typ))
					e := b.linkAufnahme(linkSet, "$expand=Viele", linkSeite(quelleLink("1", teil(mehr, model.LinkComplete, ziele...)), quelleLink("9", teil(mehr, model.LinkComplete, linkZiel("13", "")))))
					linkImport(t, w)
					typDesKeys := map[string]string{"11": linkBasis, "12": linkKind, "13": linkGeschwister}
					status := "partial"
					keys := []string{"11"}
					if tatsaechlich, ok := typDesKeys[key]; ok && (typ == "" || typ == tatsaechlich) {
						status = "complete"
						if key != "11" {
							keys = append(keys, key)
						}
					}
					linkPruefeManifest(t, w, linkSoll("1", mehr, status, keys, e))
				})
			}
		}
	}
	for _, key := range []string{"", "9", "99"} {
		w, b := linkWelt(t, false)
		e := b.linkAufnahme(linkSet, "$expand=Viele", linkSeite(quelleLink(key, teil(mehr, model.LinkComplete)), quelleLink("2", teil(mehr, model.LinkPartial))))
		linkImport(t, w)
		linkPruefeManifest(t, w, linkSoll("2", mehr, "partial", nil, e))
	}
}

// I10: ein ausgeschiedener Zielschlüssel wird kein Gegenpaar zu einer
// vollständig beobachteten Menge, in beiden Prüfungsfolgen.
func TestLinkspurAusgeschiedenesZiel(t *testing.T) {
	for _, ziel := range []model.Linkziel{linkZiel("12", linkBasis), linkZiel("12", linkGeschwister), linkZiel("99", ""), linkZiel("100", ""), linkZiel("", "")} {
		for _, teilZuerst := range []bool{false, true} {
			w, b := linkWelt(t, false)
			seiten := []model.Linkseite{
				linkSeite(quelleLink("1", teil(mehr, model.LinkComplete, linkZiel("11", ""), ziel))),
				linkSeite(quelleLink("1", teil(mehr, model.LinkComplete, linkZiel("11", "")))),
			}
			if !teilZuerst {
				slices.Reverse(seiten)
			}
			a := b.linkAufnahme(linkSet, "$expand=Viele", seiten[0])
			c := b.linkAufnahme(linkSet, "$expand=Viele&$orderby=Label", seiten[1])
			linkImport(t, w)
			linkPruefeManifest(t, w, linkSoll("1", mehr, "complete", []string{"11"}, a, c))
		}
	}
}

// M3: Daten-Slot und Link-Slot sind getrennte Instanzen derselben Fakeklasse.
func TestLinkspurGetrennteSlots(t *testing.T) {
	w, b := linkWelt(t, false)
	e := b.linkAufnahme(linkSet, "$expand=Viele", linkSeite(quelleLink("1", teil(mehr, model.LinkComplete))))
	p := neuesProtokoll()
	links := &fakeDatenCodec{p: p, nachRef: map[string]datenVorgabe{e.ResponseBlob: w.daten.nachRef[e.ResponseBlob]}, aufrufe: map[string][]datenAufruf{}}
	w.konfig.Dienste[0].Codecs.Linkseiten = links
	delete(w.daten.nachRef, e.ResponseBlob)
	linkImport(t, w)
	linkPruefeManifest(t, w, linkSoll("1", mehr, "complete", nil, e))
	if w.p.anzahl(linkOp) != 0 || p.anzahl(linkOp) != 1 || p.anzahl("ParseEntity")+p.anzahl("ParseCollection") != 0 || links.fremd+links.fehlt+links.verbraucht != 0 {
		t.Errorf("getrennte Codec-Aufrufe: %v", p.folge())
	}
}

// M3: Linkseiten ist optional; die vorhandenen Codec-Pflichten bleiben für
// Konfiguration und Dienstsatz erhalten (SPEC-127 Nr. 1/19 j).
func TestLinkspurPflichtCodecs(t *testing.T) {
	for _, a := range []struct {
		name  string
		leere func(*baselineimport.Konfig)
	}{
		{"Metadaten-Konfig", func(k *baselineimport.Konfig) { k.MetadatenCodec = nil }},
		{"Daten-Konfig", func(k *baselineimport.Konfig) { k.DatenCodec = nil }},
		{"Metadaten-Satz", func(k *baselineimport.Konfig) { k.Dienste[0].Codecs.Metadaten = nil }},
		{"Daten-Satz", func(k *baselineimport.Konfig) { k.Dienste[0].Codecs.Daten = nil }},
	} {
		t.Run(a.name, func(t *testing.T) {
			w, _ := linkWelt(t, false)
			a.leere(&w.konfig)
			i, err := baselineimport.New(w.konfig)
			if i != nil || !errors.Is(err, model.ErrUngueltig) || w.gesamt() != 0 {
				t.Errorf("New mit Linkfähigkeit: %v, %v, Aufrufe %v", i, err, w.p.folge())
			}
		})
	}
}

// Der Kontrollvergleich nutzt ausschließlich die kanonisch sortierten gewöhnlichen Manifestglieder.
func jsonKanon(m map[string]json.RawMessage) ([]byte, error) {
	return json.Marshal(m)
}

var _ outbound.LinkseitenCodec = (*fakeDatenCodec)(nil)
