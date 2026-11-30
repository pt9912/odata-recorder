package model_test

import (
	"errors"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

const geheimnis = "S3CR3T-7f"

func standardNamen() []string {
	return []string{"Authorization", "Proxy-Authorization", "Cookie", "Set-Cookie", "X-API-Key", "X-Auth-Token", "X-CSRF-Token"}
}

func standardParameter() []string { return []string{"token", "api_key"} }

type hmap = map[string][]string

func TestMarker(t *testing.T) {
	if model.Marker != "[REDACTED]" {
		t.Errorf("Marker = %q", model.Marker)
	}
}

func TestRedigiereHeaderWerte(t *testing.T) {
	for name, werte := range map[string][]string{"keiner": nil, "leer": {}, "leerer Wert": {""}, "einer": {"a"}, "mehrere": {"a", "b", ""}} {
		got := model.RedigiereHeader(hmap{"Authorization": werte}, standardNamen(), nil)
		if want := (hmap{"Authorization": {"[REDACTED]"}}); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %v, erwartet %v", name, got, want)
		}
	}
}

func TestRedigiereHeaderNamen(t *testing.T) {
	for _, n := range standardNamen() {
		for _, schreibweise := range []string{n, strings.ToUpper(n), strings.ToLower(n)} {
			got := model.RedigiereHeader(hmap{schreibweise: {geheimnis}}, standardNamen(), nil)
			if len(got) != 1 || !reflect.DeepEqual(got[http.CanonicalHeaderKey(n)], []string{"[REDACTED]"}) {
				t.Errorf("%s nicht redigiert: %v", schreibweise, got)
			}
		}
	}
	got := model.RedigiereHeader(hmap{"Authorisation": {"x"}, "X-Extra": {"y"}}, append(standardNamen(), "x-extra"), nil)
	if !reflect.DeepEqual(got, hmap{"Authorisation": {"x"}, "X-Extra": {"[REDACTED]"}}) {
		t.Errorf("Ergänzung oder ähnlicher Name: %v", got)
	}
	// Das Kelvin-Zeichen U+212A in einem Header-Namen gleicht dem k von Cookie nicht.
	kelvin := "Coo\u212Aie"
	if got := model.RedigiereHeader(hmap{kelvin: {"x"}}, []string{"Cookie"}, nil); !reflect.DeepEqual(got, hmap{kelvin: {"x"}}) {
		t.Errorf("Kelvin-Name redigiert: %v", got)
	}
}

func TestRedigiereHeaderUnveraendert(t *testing.T) {
	in := hmap{"Accept": {"b", "a"}, "X-Leer": {}, "X-Leerwert": {""}}
	if got := model.RedigiereHeader(in, standardNamen(), nil); !reflect.DeepEqual(got, in) {
		t.Errorf("%v, erwartet %v", got, in)
	}
}

func TestRedigiereHeaderSchreibweise(t *testing.T) {
	got := model.RedigiereHeader(hmap{"cookie": {"a"}, "Cookie": {"b"}}, standardNamen(), nil)
	if !reflect.DeepEqual(got, hmap{"Cookie": {"[REDACTED]"}}) {
		t.Errorf("redigiert: %v", got)
	}
	got = model.RedigiereHeader(hmap{"x-a": {"2"}, "X-A": {"1", "3"}, "X-a": {"4"}}, nil, nil)
	if !reflect.DeepEqual(got, hmap{"X-A": {"1", "3", "4", "2"}}) {
		t.Errorf("Bytefolge der Namen: %v", got)
	}
	got = model.RedigiereHeader(hmap{"x-api-key": {"a"}, "bad name": {"v"}}, nil, nil)
	if !reflect.DeepEqual(got, hmap{"X-Api-Key": {"a"}, "bad name": {"v"}}) {
		t.Errorf("kanonisch, Nicht-Token: %v", got)
	}
}

func TestRedigiereHeaderNichtToken(t *testing.T) {
	got := model.RedigiereHeader(hmap{"bad name": {"a"}, "BAD NAME": {"b"}, "": {"c"}}, nil, nil)
	if want := (hmap{"bad name": {"a"}, "BAD NAME": {"b"}, "": {"c"}}); !reflect.DeepEqual(got, want) {
		t.Errorf("nicht zusammengeführt: %v, erwartet %v", got, want)
	}
	got = model.RedigiereHeader(hmap{"bad name": {"a"}, "BAD NAME": {"b"}, "": {"c"}}, []string{"bad name"}, nil)
	if want := (hmap{"bad name": {"[REDACTED]"}, "BAD NAME": {"[REDACTED]"}, "": {"c"}}); !reflect.DeepEqual(got, want) {
		t.Errorf("einzeln verglichen: %v, erwartet %v", got, want)
	}
}

// leerzeichenEnden sind die Enden eines Namens, die für den Vergleich nicht zählen: ein und mehrere Leerzeichen, Tabulatoren und
// beide gemischt (SPEC-115 Nr. 2).
func leerzeichenEnden() []string {
	s, tab := string([]byte{0x20}), string([]byte{0x09})
	return []string{s, s + s, s + s + s, tab, tab + tab, s + tab, tab + s, s + tab + s + tab}
}

// kopfSchreibweisen sind drei ASCII-Schreibweisen eines Namens.
func kopfSchreibweisen(n string) []string { return []string{n, strings.ToUpper(n), strings.ToLower(n)} }

// TestRedigiereHeaderLeerzeichenAmEnde (SPEC-115 Nr. 2, LH-QA-04, LH-FA-14): ein Name mit Leerzeichen oder Tabulatoren am Ende
// gleicht einem Eintrag der Liste; er bleibt byte-gleich und trägt allein den Marker.
func TestRedigiereHeaderLeerzeichenAmEnde(t *testing.T) {
	namen := append(standardNamen(), "X-Extra")
	n := 0
	for _, name := range namen {
		for _, ende := range leerzeichenEnden() {
			for _, schreib := range kopfSchreibweisen(name) {
				for _, werte := range [][]string{nil, {geheimnis}, {geheimnis, "b"}} {
					n++
					kopf := schreib + ende
					got := model.RedigiereHeader(hmap{kopf: werte}, namen, nil)
					if want := (hmap{kopf: {model.Marker}}); !reflect.DeepEqual(got, want) {
						t.Errorf("%q: %q", kopf, got)
					}
				}
			}
		}
	}
	if n != 8*8*3*3 {
		t.Errorf("%d Fälle, erwartet 576", n)
	}
}

// TestRedigiereHeaderLeerzeichenURLHeader (SPEC-115 Nr. 2 und 3, LH-FA-14): ein URL-Header mit Leerzeichen am Ende folgt der
// URL-Regel mit dem Profil seines Namens; steht der Name ohne sie in REDACT_HEADERS, trägt er allein den Marker.
func TestRedigiereHeaderLeerzeichenURLHeader(t *testing.T) {
	m := model.Marker
	p := []string{"token"}
	in := "//u@h/?token=a b"
	n := 0
	for name, eingebettet := range urlHeaderNamen() {
		soll := "//h/?token=" + m
		if eingebettet {
			soll += " b"
		}
		for _, ende := range leerzeichenEnden() {
			for _, schreib := range kopfSchreibweisen(name) {
				n++
				kopf := schreib + ende
				got := model.RedigiereHeader(hmap{kopf: {in, in}}, standardNamen(), p)
				if want := (hmap{kopf: {soll, soll}}); !reflect.DeepEqual(got, want) {
					t.Errorf("%q: %q, erwartet %q", kopf, got, want)
				}
				got = model.RedigiereHeader(hmap{kopf: {in}}, append(standardNamen(), strings.ToLower(name)), p)
				if want := (hmap{kopf: {m}}); !reflect.DeepEqual(got, want) {
					t.Errorf("%q gelistet: %q", kopf, got)
				}
			}
		}
	}
	if n != 8*8*3 {
		t.Errorf("%d Fälle, erwartet 192", n)
	}
}

// TestRedigiereHeaderLeerzeichenZweiEintraege (SPEC-115 Nr. 2 und 5): Namen mit und ohne Leerzeichen am Ende bleiben je ein
// Eintrag, byte-gleich und jeder für sich redigiert; die zweite Anwendung ist gleich, und ausgeliefert wird ohne die ganz
// redigierten.
func TestRedigiereHeaderLeerzeichenZweiEintraege(t *testing.T) {
	m := model.Marker
	p := []string{"token"}
	tab := string([]byte{0x09})
	in := hmap{
		"location": {"/a?token=1"}, "Location ": {"/b?token=2"}, "location  ": {"/c?token=3"}, "LOCATION" + tab: {"/d?token=4"},
		"Set-Cookie": {"x"}, "Set-Cookie ": {"y"}, "set-cookie ": {"z", "w"},
	}
	want := hmap{
		"Location": {"/a?token=" + m}, "Location ": {"/b?token=" + m}, "location  ": {"/c?token=" + m}, "LOCATION" + tab: {"/d?token=" + m},
		"Set-Cookie": {m}, "Set-Cookie ": {m}, "set-cookie ": {m},
	}
	got := model.RedigiereHeader(in, standardNamen(), p)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%q, erwartet %q", got, want)
	}
	if zwei := model.RedigiereHeader(got, standardNamen(), p); !reflect.DeepEqual(zwei, got) {
		t.Errorf("zweite Anwendung: %q", zwei)
	}
	aus := model.OhneRedigierte(got)
	for name := range want {
		if _, da := aus[name]; da == strings.HasPrefix(strings.ToLower(name), "set-cookie") {
			t.Errorf("ausgeliefert %q: %v", name, da)
		}
	}
}

// TestRedigiereHeaderLeerzeichenRandformen (SPEC-115 Nr. 2): Leerraum am Anfang oder im Inneren, ein Name nur aus Leerzeichen,
// anderer Leerraum am Ende (aus Bytewerten) und eine Kopfzeile ohne Doppelpunkt gleichen keinem Eintrag; Name und Werte bleiben.
func TestRedigiereHeaderLeerzeichenRandformen(t *testing.T) {
	namen := standardNamen()
	for name := range urlHeaderNamen() {
		namen = append(namen, name)
	}
	s, tab := string([]byte{0x20}), string([]byte{0x09})
	// CR, LF, VT, FF, U+0085, U+00A0, U+2003.
	andere := [][]byte{{0x0d}, {0x0a}, {0x0b}, {0x0c}, {0xc2, 0x85}, {0xc2, 0xa0}, {0xe2, 0x80, 0x83}}
	varianten := []string{s, s + s, tab, s + tab, "Location https", "Set-Cookie x", "Authorization https", "Referer https"}
	innen := 0
	for _, name := range namen {
		varianten = append(varianten, s+name, tab+name, s+name+s)
		for i := 1; i < len(name); i++ {
			innen++
			varianten = append(varianten, name[:i]+s+name[i:], name[:i]+tab+name[i:]+s)
		}
		for _, z := range andere {
			varianten = append(varianten, name+string(z), name+string(z)+s, name+s+string(z))
		}
	}
	for _, v := range varianten {
		in := hmap{v: {"//u@h/?token=1"}}
		if got := model.RedigiereHeader(in, standardNamen(), []string{"token"}); !reflect.DeepEqual(got, in) {
			t.Errorf("%q: %q", v, got)
		}
	}
	if len(namen) != 7+8 || innen != 150 || len(varianten) != 8+15*(3+3*7)+2*150 {
		t.Errorf("%d Namen, %d innere Stellen, %d Varianten", len(namen), innen, len(varianten))
	}
}

func TestRedigiereHeaderKopie(t *testing.T) {
	for _, in := range []hmap{nil, {}} {
		if got := model.RedigiereHeader(in, standardNamen(), nil); got == nil || len(got) != 0 {
			t.Errorf("%v: %#v", in, got)
		}
	}
	in := hmap{"Authorization": {"a"}, "Accept": {"x", "y"}, "Location": {"/p?token=1"}}
	vorher := hmap{"Authorization": {"a"}, "Accept": {"x", "y"}, "Location": {"/p?token=1"}}
	got := model.RedigiereHeader(in, standardNamen(), standardParameter())
	got["Accept"][0] = "veraendert"
	if !reflect.DeepEqual(in, vorher) {
		t.Errorf("Eingabe verändert: %v", in)
	}
	got2 := model.OhneRedigierte(in)
	got2["Accept"][0] = "veraendert"
	if !reflect.DeepEqual(in, vorher) || got2 == nil {
		t.Errorf("OhneRedigierte verändert die Eingabe")
	}
	if got2 := model.OhneRedigierte(nil); got2 == nil || len(got2) != 0 {
		t.Errorf("OhneRedigierte(nil) = %#v", got2)
	}
}

type locationFall struct{ in, want string }

func locationFaelle() []locationFall {
	return []locationFall{
		{"/p?token=1&a=2", "/p?token=[REDACTED]&a=2"},
		{"/p", "/p"},
		{"", ""},
		{"?", "?"},
		{"http://x?", "http://x?"},
		{"http://x/p?a=1&api_key=k#frag?token=1", "http://x/p?a=1&api_key=[REDACTED]#frag?token=[REDACTED]"},
		{"/p?token=1#f", "/p?token=[REDACTED]#f"},
		{"/p#token=1", "/p#token=[REDACTED]"},
		{"/p#f?token=1", "/p#f?token=[REDACTED]"},
	}
}

func TestRedigiereLocation(t *testing.T) {
	for _, tc := range locationFaelle() {
		for _, name := range []string{"Location", "Content-Location", "location"} {
			got := model.RedigiereHeader(hmap{name: {tc.in}}, nil, standardParameter())
			if w := (hmap{http.CanonicalHeaderKey(name): {tc.want}}); !reflect.DeepEqual(got, w) {
				t.Errorf("%s %q: %v, erwartet %v", name, tc.in, got, w)
			}
		}
	}
	got := model.RedigiereHeader(hmap{"Location": {"/a?token=1", "/b?x=1&token=2"}}, nil, standardParameter())
	if !reflect.DeepEqual(got, hmap{"Location": {"/a?token=[REDACTED]", "/b?x=1&token=[REDACTED]"}}) {
		t.Errorf("mehrere Werte: %v", got)
	}
	got = model.RedigiereHeader(hmap{"Location": {"/a?token=1"}}, []string{"location"}, standardParameter())
	if !reflect.DeepEqual(got, hmap{"Location": {"[REDACTED]"}}) {
		t.Errorf("ganz redigiert gewinnt: %v", got)
	}
	if got := model.RedigiereHeader(hmap{"Origin": {"/a?token=1"}}, nil, standardParameter()); got["Origin"][0] != "/a?token=1" {
		t.Errorf("Origin ist kein URL-Header: %v", got)
	}
}

type queryFall struct{ in, want string }

func queryFaelle() []queryFall {
	return []queryFall{
		{"", ""}, {"?", "?"}, {"a", "a"}, {"a=", "a="}, {"=v", "=v"}, {"&&", "&&"},
		{"token=x&token=y", "token=[REDACTED]&token=[REDACTED]"},
		{"TOKEN=x", "TOKEN=[REDACTED]"}, {"tok%65n=x", "tok%65n=[REDACTED]"}, {"to%ken=x", "to%ken=x"},
		{"a=1;token=x", "a=1;token=[REDACTED]"}, {"token", "token"}, {"?token=x", "?token=x"},
		{"token=%zz", "token=[REDACTED]"}, {"token=", "token=[REDACTED]"},
		{"a=1&token=x&b=2&api_key=y&c", "a=1&token=[REDACTED]&b=2&api_key=[REDACTED]&c"},
		{"token=a=b", "token=[REDACTED]"}, {"a+b=1", "a+b=1"}, {"tok%2Bn=1", "tok%2Bn=1"},
	}
}

func TestRedigiereQueryRandformen(t *testing.T) {
	for _, tc := range queryFaelle() {
		if got, _ := model.RedigiereQuery(tc.in, standardParameter()); got != tc.want {
			t.Errorf("%q: %q, erwartet %q", tc.in, got, tc.want)
		}
	}
	if got, _ := model.RedigiereQuery("token=x", nil); got != "token=x" {
		t.Errorf("leere Menge: %q", got)
	}
}

func TestRedigiereQueryGeaendert(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want bool
	}{{"token=x", true}, {"token=", true}, {"a=1", false}, {"token", false}, {"token=[REDACTED]", false}, {"", false}, {"a=1&token=[REDACTED]&api_key=z", true}} {
		if _, got := model.RedigiereQuery(tc.in, standardParameter()); got != tc.want {
			t.Errorf("%q: %v, erwartet %v", tc.in, got, tc.want)
		}
	}
	erst, _ := model.RedigiereQuery("token=x", standardParameter())
	if _, zweit := model.RedigiereQuery(erst, standardParameter()); zweit {
		t.Error("zweiter Lauf meldet eine Änderung")
	}
}

func TestRedigiereIdempotent(t *testing.T) {
	for _, tc := range queryFaelle() {
		eins, _ := model.RedigiereQuery(tc.in, standardParameter())
		zwei, geaendert := model.RedigiereQuery(eins, standardParameter())
		if eins != zwei || geaendert {
			t.Errorf("%q: %q dann %q (geändert %v)", tc.in, eins, zwei, geaendert)
		}
	}
	faelle := headerFaelle()
	for _, tc := range locationFaelle() {
		faelle = append(faelle, hmap{"Location": {tc.in}}, hmap{"Content-Location": {tc.in}})
	}
	for _, in := range faelle {
		eins := model.RedigiereHeader(in, standardNamen(), standardParameter())
		if zwei := model.RedigiereHeader(eins, standardNamen(), standardParameter()); !reflect.DeepEqual(eins, zwei) {
			t.Errorf("%v: %v dann %v", in, eins, zwei)
		}
	}
}

func headerFaelle() []hmap {
	return []hmap{
		nil, {}, {"Authorization": {geheimnis}}, {"cookie": {geheimnis, "b"}, "Cookie": {geheimnis}},
		{"Location": {"http://x/p?token=" + geheimnis + "#f"}}, {"Content-Location": {"/p?a=1&api_key=" + geheimnis}},
		{"X-Api-Key": {}, "Accept": {"a", "b"}, "set-cookie": {""}}, {"Location": {"/a?token=1", "/b"}},
	}
}

func TestRedigiereQueryUngueltigeKodierung(t *testing.T) {
	for _, in := range []string{"token=%zz", "token=%", "token=\xff", "a=%zz&token=x", "%=1&token=x", "\xff=1&token=x"} {
		got, _ := model.RedigiereQuery(in, standardParameter())
		if strings.HasPrefix(in, "token=") && got != "token=[REDACTED]" {
			t.Errorf("%q: %q", in, got)
		}
		if strings.HasSuffix(in, "token=x") && !strings.HasSuffix(got, "token=[REDACTED]") {
			t.Errorf("%q: %q", in, got)
		}
	}
}

func TestKeinGeheimnisImErgebnis(t *testing.T) {
	var eingaben []string
	for _, tc := range queryFaelle() {
		eingaben = append(eingaben, tc.in+"&token="+geheimnis, "api_key="+geheimnis+"&"+tc.in+"&token="+geheimnis, "token="+geheimnis+"&"+tc.in)
	}
	eingaben = append(eingaben, "token="+geheimnis+"&api_key="+geheimnis, "x=%zz&token="+geheimnis, "x=\xff&token="+geheimnis)
	regeln := schluesselRegeln()
	for _, in := range eingaben {
		if got, _ := model.RedigiereQuery(in, standardParameter()); strings.Contains(got, geheimnis) {
			t.Errorf("RedigiereQuery(%q) = %q", in, got)
		}
		for _, modus := range []model.KodierungsModus{model.KodierungLiteral, model.KodierungReject} {
			regeln.InvalidEncoding = modus
			s, err := model.BildeSchluessel(model.SchluesselEingabe{Method: "GET", ServiceID: "d", Path: "/p", RawQuery: in,
				Header: hmap{"Authorization": {geheimnis}, "Location": {"/p?token=" + geheimnis}}, RequestRedaction: model.RedactionNone}, regeln)
			if err != nil && strings.Contains(err.Error(), geheimnis) {
				t.Errorf("Fehlertext zu %q: %v", in, err)
			}
			if flach := s.RawQuery + "|" + flachHeader(s.Header); strings.Contains(flach, geheimnis) {
				t.Errorf("BildeSchluessel(%q): %s", in, flach)
			}
		}
	}
	for _, h := range headerFaelle() {
		if flach := flachHeader(model.RedigiereHeader(h, standardNamen(), standardParameter())); strings.Contains(flach, geheimnis) {
			t.Errorf("%v: %s", h, flach)
		}
	}
	_, err := model.BildeSchluessel(model.SchluesselEingabe{Method: "", ServiceID: "d", Path: "/p" + geheimnis, RawQuery: geheimnis}, regeln)
	if err == nil || strings.Contains(err.Error(), geheimnis) {
		t.Errorf("Fehler ohne Wert erwartet: %v", err)
	}
	regeln.InvalidEncoding = model.KodierungReject
	_, err = model.BildeSchluessel(model.SchluesselEingabe{Method: "GET", ServiceID: "d", Path: "/p%zz" + geheimnis, RequestRedaction: model.RedactionNone}, regeln)
	if !errors.Is(err, model.ErrKodierung) || strings.Contains(err.Error(), geheimnis) {
		t.Errorf("ErrKodierung ohne Wert erwartet: %v", err)
	}
	if _, err := model.ParseJSONPfad("$.." + geheimnis + " x"); err == nil || strings.Contains(err.Error(), geheimnis) {
		t.Errorf("Pfadmuster-Fehler: %v", err)
	}
}

func flachHeader(h hmap) string {
	var sb strings.Builder
	for n, ws := range h {
		sb.WriteString(n + "=" + strings.Join(ws, ",") + ";")
	}
	return sb.String()
}

func TestOhneRedigierte(t *testing.T) {
	in := hmap{
		"A": {"[REDACTED]"}, "B": {"[REDACTED]", "[REDACTED]"}, "C": {}, "D": {""}, "E": {"x[REDACTED]"},
		"F": {"[REDACTED]", "x"}, "G": {"x"},
	}
	want := hmap{"C": {}, "D": {""}, "E": {"x[REDACTED]"}, "F": {"[REDACTED]", "x"}, "G": {"x"}}
	if got := model.OhneRedigierte(in); !reflect.DeepEqual(got, want) {
		t.Errorf("%v, erwartet %v", got, want)
	}
}

func TestParseJSONPfad(t *testing.T) {
	for _, s := range []string{"$..password", "$..api_key", "$..A-b_1"} {
		if _, err := model.ParseJSONPfad(s); err != nil {
			t.Errorf("%q: %v", s, err)
		}
	}
	for _, s := range []string{"", "$", "$..", "$.a", "$...a", "..a", "$..a.b", "$..a b", " $..a", "$..a ", "$..*", "$..[0]", "$..a[0]", "$..ä", "$..a,b"} {
		if _, err := model.ParseJSONPfad(s); !errors.Is(err, model.ErrUngueltig) {
			t.Errorf("%q: %v, erwartet ErrUngueltig", s, err)
		}
	}
}

// semikolonParameter sind die Ausgangswerte von SPEC-084.
func semikolonParameter() []string {
	return []string{"access_token", "token", "api_key", "apikey", "key", "sig", "signature", "code", "client_secret", "password",
		"passwd", "secret", "refresh_token"}
}

func queryPruefe(t *testing.T, parameter []string, in, soll string) {
	t.Helper()
	got, geaendert := model.RedigiereQuery(in, parameter)
	if got != soll || geaendert != (in != soll) {
		t.Errorf("%q: %q %v, erwartet %q %v", in, got, geaendert, soll, in != soll)
	}
	if zwei, nochmal := model.RedigiereQuery(got, parameter); zwei != got || nochmal {
		t.Errorf("zweite Anwendung %q: %q %v", in, zwei, nochmal)
	}
}

// queryOrakel ist der Name hinter `;` ohne Code der Funktion (SPEC-115 Nr. 4): je Segment das erste `=`, an dem der Schlüssel oder
// der Text hinter dem letzten `;` ohne `=` dazwischen trifft.
func queryOrakel(raw string, parameter []string) string {
	segmente := strings.Split(raw, "&")
	for i, s := range segmente {
		erstes := strings.Index(s, "=")
		if erstes < 0 {
			continue
		}
		for e := erstes; e < len(s); e++ {
			if s[e] != '=' {
				continue
			}
			vor := s[:e]
			semikolon := strings.LastIndex(vor, ";")
			hinter := semikolon >= 0 && semikolon >= strings.LastIndex(vor, "=") && semikolon+1 < e &&
				!urlOrakelAusnahme(s[:erstes]) && urlOrakelTrifft(vor[semikolon+1:], parameter)
			if e == erstes && urlOrakelTrifft(vor, parameter) || hinter {
				segmente[i] = s[:e+1] + model.Marker
				break
			}
		}
	}
	return strings.Join(segmente, "&")
}

// TestRedigiereQuerySemikolon (SPEC-115 Nr. 4, LH-FA-14): die Beispiele für raw_query, die Grenzformen und jeder Text über
// `; = & a t` bis zur Länge 8 mit zwei Parameter-Mengen gegen queryOrakel.
func TestRedigiereQuerySemikolon(t *testing.T) {
	m := model.Marker
	p := semikolonParameter()
	for _, f := range [][2]string{
		{"x=1;access_token=abc", "x=1;access_token=" + m},
		{"$top=1;api_key=abc", "$top=1;api_key=" + m},
		{"access_token=a;b&y=2", "access_token=" + m + "&y=2"},
		{"x=1;access_token=a;b&y=2", "x=1;access_token=" + m + "&y=2"},
		{"x;access" + pct('_', hexGross) + "token=abc", "x;access" + pct('_', hexGross) + "token=" + m},
		{"x=1;token", "x=1;token"},
		{"x=1%3Btoken=abc", "x=1%3Btoken=abc"},
		{"$expand=Items($select=Id;$top=1)", "$expand=Items($select=Id;$top=1)"},
		{"$filter=n%20eq%20'a;code=1'", "$filter=n%20eq%20'a;code=1'"},
		{"$expand=A($filter=n%20eq%20'a;code=1')", "$expand=A($filter=n%20eq%20'a;code=" + m},
		{";token=a", ";token=" + m},
		{"x;token=", "x;token=" + m},
		{"x;token=" + m, "x;token=" + m},
		{"x;;=a;=b", "x;;=a;=b"},
		{"x;to;token=a", "x;to;token=" + m},
		{"x;token;y=a", "x;token;y=a"},
		{"x=a=b;token=c=d", "x=a=b;token=" + m},
		{"x;y=1;z=2;password=3;4", "x;y=1;z=2;password=" + m},
		{"x;?token=a", "x;?token=a"},
		{"x;a?b;token=a#c", "x;a?b;token=" + m},
		{"x=1;TOKEN=a", "x=1;TOKEN=" + m},
		{"x;token&=a", "x;token&=a"},
		{"token=a;password=b", "token=" + m},
	} {
		queryPruefe(t, p, f[0], f[1])
	}
	// Ein leerer Name hinter `;` trifft auch dann nicht, wenn die Liste ihn führt.
	queryPruefe(t, []string{""}, "x;=a", "x;=a")
	for name := range urlHeaderNamen() {
		in := "/p?x;=a"
		if got := model.RedigiereHeader(hmap{name: {in}}, nil, []string{"", "t"}); got[http.CanonicalHeaderKey(name)][0] != in {
			t.Errorf("%s: leerer Name trifft: %q", name, got)
		}
	}
	// `;` beendet keinen Wert, der Segmentschlüssel wirkt daneben, auch mit `;` im gelisteten Namen.
	queryPruefe(t, []string{"a;t"}, "a;t=v;w&t=x", "a;t="+m+"&t=x")
	n, melder := 0, &urlMelder{t: t}
	for _, menge := range [][]string{{"t"}, {"t", "a;t"}} {
		n += urlWoerter([]string{";", "=", "&", "a", "t"}, 8, func(s string) {
			got, geaendert := model.RedigiereQuery(s, menge)
			if soll := queryOrakel(s, menge); got != soll || geaendert != (soll != s) {
				melder.melde("%v %q: %q %v, erwartet %q", menge, s, got, geaendert, soll)
			}
			if zwei, nochmal := model.RedigiereQuery(got, menge); zwei != got || nochmal {
				melder.melde("%v %q: zweite Anwendung %q %v", menge, s, zwei, nochmal)
			}
		})
	}
	if n != 2*urlAnzahl(5, 8) || melder.n > 10 {
		t.Errorf("%d Texte, %d Fehler; erwartet %d Texte", n, melder.n, 2*urlAnzahl(5, 8))
	}
}

// TestRedigiereQuerySemikolonAusnahmen (SPEC-115 Nr. 4): im Wert von `$filter`, `$search` und `$apply`, in jeder Schreibweise des
// Schlüssels, beginnt bis zum nächsten `&` kein `;` einen Namen; dahinter wieder.
func TestRedigiereQuerySemikolonAusnahmen(t *testing.T) {
	m := model.Marker
	p := semikolonParameter()
	faelle := 0
	for _, option := range []string{"$filter", "$search", "$apply"} {
		gross := strings.ToUpper(option)
		for _, key := range []string{option, gross, "$" + strings.ToUpper(option[1:2]) + option[2:], pct('$', hexGross) + option[1:],
			pct('$', hexGross) + pct(option[1], hexKlein) + option[2:], pctAlle(option, hexGross), pctAlle(gross, hexKlein)} {
			faelle++
			queryPruefe(t, p, key+"=a;token=b", key+"=a;token=b")
			queryPruefe(t, p, key+"=a;code=1;token=b=c;password=d", key+"=a;code=1;token=b=c;password=d")
			queryPruefe(t, p, key+"=a&y;token=b", key+"=a&y;token="+m)
			queryPruefe(t, p, key+"=a;token=b&y;token=c", key+"=a;token=b&y;token="+m)
			queryPruefe(t, p, "y;token=c&"+key+"=a;token=b", "y;token="+m+"&"+key+"=a;token=b")
		}
		// Kein Schlüssel der Ausnahme.
		for _, key := range []string{option + "s", option[1:], "x;" + option, option + " "} {
			queryPruefe(t, p, key+"=a;token=b", key+"=a;token="+m)
		}
		// Ein Schlüssel der Ausnahme, den die Liste führt, wird ersetzt.
		queryPruefe(t, []string{option}, option+"=a;b=c", option+"="+m)
	}
	if faelle != 21 {
		t.Errorf("%d Schreibweisen", faelle)
	}
}

func TestJSONPfadPasst(t *testing.T) {
	p, err := model.ParseJSONPfad("$..Password")
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]bool{"password": true, "PASSWORD": true, "Password": true, "passwort": false, "": false, "password ": false, "passKword": false} {
		if got := p.Passt(name); got != want {
			t.Errorf("Passt(%q) = %v", name, got)
		}
	}
	k, err := model.ParseJSONPfad("$..k")
	if err != nil || k.Passt("\u212A") || !k.Passt("K") {
		t.Errorf("Kelvin-Zeichen oder ASCII-Schreibweise: %v", err)
	}
	if (model.JSONPfad{}).Passt("") {
		t.Error("Nullwert passt")
	}
}
