package jsoncodecv2_test

import (
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// eCT prüft eine Liste von Kopfzeilen mit einem Body mit Hülle: gültig liefert die Entity, ungültig `content_type` ohne Ort und
// ohne Read.
func eCT(t *testing.T, was string, art model.EingabeArt, ct []string, gueltig bool) {
	t.Helper()
	s := eStromText(`{"d":{"Id":1}}`)
	a := eA("Mitten", art, "")
	a.src, a.ct = s, ct
	got, err := a.los()
	if gueltig {
		eOK(t, was, got, err, model.EntityEingabe{Typ: "Ns.Mitte", Schluessel: "1", Properties: []model.PropertyWert{pw("Id", model.ArtInt32, "1")}})
		return
	}
	eFehler(t, was, got, err, model.EingabeContentType, "")
	if s.readN != 0 {
		t.Errorf("%s: %d Reads vor dem Content-Type", was, s.readN)
	}
}

// TestEingabeMedientyp hält E4: nur `application/json` ohne Beachtung der ASCII-Schreibweise, Rand getrimmt; Atom, XML und Text
// sind `content_type`, ebenso U+017F statt `s` (Bytewerte). Menge 19 × 3.
func TestEingabeMedientyp(t *testing.T) {
	gueltig := []string{"application/json", "Application/JSON", "APPLICATION/JSON", " \tapplication/json\t ", "application/json;"}
	ungueltig := []string{"", "   ", " \t", "text/plain", "application/xml", "application/atom+xml", "text/xml", "application/jsonx",
		"xapplication/json", "application/json/", "json", "application/json x", "application/j\xc5\xbfon", "application/atom+xml;type=entry"}
	n := 0
	for _, art := range eArten() {
		for _, ct := range gueltig {
			eCT(t, "gültig "+ct, art, []string{ct}, true)
			n++
		}
		for _, ct := range ungueltig {
			eCT(t, "ungültig "+ct, art, []string{ct}, false)
			n++
		}
	}
	if n != 19*3 {
		t.Errorf("Menge %d, erwartet 57", n)
	}
}

// TestEingabeCharset hält E4: jedes Vorkommen von `charset` muss `utf-8` sein (auch das zweite), der Name zählt ohne Beachtung der
// Schreibweise; `odata=verbose` und ein fremder Parameter sind ohne Wirkung. Menge 16 × 3.
func TestEingabeCharset(t *testing.T) {
	gueltig := []string{"application/json; charset=utf-8", "application/json;charset=UTF-8", "application/json;CHARSET=Utf-8",
		"application/json; charset = utf-8", "application/json;odata=verbose", "application/json;odata=verbose;charset=utf-8",
		"application/json;foo=bar", "application/json;;charset=utf-8"}
	ungueltig := []string{"application/json;charset=iso-8859-1", "application/json;charset=utf-16", `application/json;charset="utf-8"`,
		"application/json;charset=", "application/json;charset", "application/json;charset=utf-8;charset=utf-16",
		"application/json;charset=utf-16;charset=utf-8", "application/json;CHARSET=utf-16"}
	n := 0
	for _, art := range eArten() {
		for _, ct := range gueltig {
			eCT(t, "gültig "+ct, art, []string{ct}, true)
			n++
		}
		for _, ct := range ungueltig {
			eCT(t, "ungültig "+ct, art, []string{ct}, false)
			n++
		}
	}
	if n != 16*3 {
		t.Errorf("Menge %d, erwartet 48", n)
	}
}

// TestEingabeCharsetPositionen hält E4 für die Klasse „Parameter `charset` an jeder Position mit jedem Rand“ als Generator: 4
// Positionen × 81 Ränder (Leerzeichen, Tabulator oder keiner in den vier Lücken) × 4 Werte (`utf-8` gültig; `iso-8859-1`,
// `utf-16`, `iso-8859-1=x` ungültig) × 3 Arten = 3888. Dazu andere Randzeichen (CR, LF, FF, VT, NBSP als Bytewerte): am Medientyp
// und am Wert kein Rand, am Namen ist der Teil kein `charset`. Orakel ist die Konstruktion, nie der Leser.
func TestEingabeCharsetPositionen(t *testing.T) {
	raender := []string{"", " ", "\t"}
	n := 0
	for pos := range 4 {
		for _, wert := range []string{"utf-8", "iso-8859-1", "utf-16", "iso-8859-1=x"} {
			for _, r1 := range raender {
				for _, r2 := range raender {
					for _, r3 := range raender {
						for _, r4 := range raender {
							arg := r1 + "charset" + r2 + "=" + r3 + wert + r4
							ct := "application/json" + strings.Repeat(";odata=verbose", pos) + ";" + arg + strings.Repeat(";c=d", 3-pos)
							for _, art := range eArten() {
								eCT(t, ct, art, []string{ct}, wert == "utf-8")
								n++
							}
						}
					}
				}
			}
		}
	}
	if n != 4*4*81*3 {
		t.Errorf("Menge %d, erwartet %d", n, 4*4*81*3)
	}
	for _, c := range []string{"\r", "\n", "\f", "\v", "\xc2\xa0"} {
		for _, art := range eArten() {
			eCT(t, "Medientyp davor", art, []string{c + "application/json"}, false)
			eCT(t, "Medientyp dahinter", art, []string{"application/json" + c}, false)
			eCT(t, "Wert davor", art, []string{"application/json;charset=" + c + "utf-8"}, false)
			eCT(t, "Wert dahinter", art, []string{"application/json;charset=utf-8" + c}, false)
			eCT(t, "Name davor", art, []string{"application/json;" + c + "charset=utf-16"}, true)
			eCT(t, "Name dahinter", art, []string{"application/json;charset" + c + "=utf-16"}, true)
		}
	}
}

// TestEingabeKopfzeilen hält E4: genau eine Kopfzeile; keine und mehr als eine sind `content_type`, ohne Read. Menge 7 × 3.
func TestEingabeKopfzeilen(t *testing.T) {
	g := "application/json"
	listen := []struct {
		name    string
		ct      []string
		gueltig bool
	}{
		{"nil", nil, false}, {"leer", []string{}, false}, {"eine gültige", []string{g}, true}, {"zwei gültige", []string{g, g}, false},
		{"gültig und leer", []string{g, ""}, false}, {"leer und gültig", []string{"", g}, false}, {"drei gültige", []string{g, g, g}, false},
	}
	n := 0
	for _, art := range eArten() {
		for _, l := range listen {
			eCT(t, l.name, art, l.ct, l.gueltig)
			n++
		}
	}
	if n != 21 {
		t.Errorf("Menge %d, erwartet 21", n)
	}
}

// TestEingabeContentTypeLiestNicht hält das Paar `content_type` und `syntax`: `content_type` geht dem Body voraus, `src` wird nicht
// gelesen.
func TestEingabeContentTypeLiestNicht(t *testing.T) {
	for _, ct := range [][]string{nil, {"application/atom+xml"}, {"application/json;charset=utf-16"}, {"application/json", "application/json"}} {
		for _, art := range eArten() {
			s := eStromText(`<entry xmlns="http://www.w3.org/2005/Atom">`)
			a := eA("Mitten", art, "")
			a.src, a.ct = s, ct
			got, err := a.los()
			eFehler(t, "Verstoß im Body und im Content-Type", got, err, model.EingabeContentType, "")
			if s.readN != 0 {
				t.Errorf("%v: %d Reads", ct, s.readN)
			}
		}
	}
}
