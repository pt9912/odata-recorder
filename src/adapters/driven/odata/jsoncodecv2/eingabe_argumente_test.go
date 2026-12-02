package jsoncodecv2_test

import (
	"context"
	"errors"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// eVerstoss ist ein Programmfehler des Aufrufers (E2): eine Änderung am gültigen Aufruf.
type eVerstoss struct {
	name string
	mach func(a *eAufruf)
}

// eVerstoesse sind die vierzehn Verstöße von E2 ohne `art`: ctx, src, grenze (3), entitySet (5), Nullwert-Modell und Version
// (`4.0`, leer, `2.0 ` mit Leerzeichen).
func eVerstoesse() []eVerstoss {
	return []eVerstoss{
		{"ctx nil", func(a *eAufruf) { a.ctx = nil }},
		{"src nil", func(a *eAufruf) { a.src = nil }},
		{"grenze 0", func(a *eAufruf) { a.grenze = 0 }},
		{"grenze -1", func(a *eAufruf) { a.grenze = -1 }},
		{"grenze MinInt64", func(a *eAufruf) { a.grenze = math.MinInt64 }},
		{"set leer", func(a *eAufruf) { a.set = "" }},
		{"set unbekannt", func(a *eAufruf) { a.set = "Unbekannt" }},
		{"set andere Schreibweise", func(a *eAufruf) { a.set = "ws" }},
		{"set mit Namensraum", func(a *eAufruf) { a.set = "Ns.Ws" }},
		{"set ohne Typ", func(a *eAufruf) { a.set = "OhneTyp" }},
		{"Nullwert-Modell", func(a *eAufruf) { a.m = model.ServiceModel{} }},
		{"Version 4.0", func(a *eAufruf) { a.m = eModellVersion("4.0") }},
		{"Version leer", func(a *eAufruf) { a.m = eModellVersion("") }},
		{"Version 2.0 mit Leerzeichen", func(a *eAufruf) { a.m = eModellVersion("2.0 ") }},
	}
}

// eFalscheArten sind die 25 `art`, die keine der drei Konstanten sind: je Konstante sieben Varianten (klein, Anfangsbuchstabe
// groß, Leerzeichen dahinter und davor, Tabulator dahinter, ein Zeichen zu viel, ein Zeichen zu wenig) und `DELETE`, `GET`,
// `MERGE` (MERGE kommt als PATCH, SPEC-172 Nr. 8 a), leer.
func eFalscheArten() []model.EingabeArt {
	var out []model.EingabeArt
	for _, k := range []string{"POST", "PATCH", "PUT"} {
		kl := strings.ToLower(k)
		for _, v := range []string{kl, strings.ToUpper(kl[:1]) + kl[1:], k + " ", " " + k, k + "\t", k + "X", k[:len(k)-1]} {
			out = append(out, model.EingabeArt(v))
		}
	}
	return append(out, "DELETE", "GET", "MERGE", "")
}

// TestEingabeProgrammfehler hält E2: Verstoß × Art, `src` wird nie gelesen, auch mit beendetem Kontext; die Gegenfälle `grenze`
// 1 und MaxInt64 sind keine Programmfehler. Menge 14 × 3 × 2 Kontexte + 25 × 2 + 2 × 3 = 140.
func TestEingabeProgrammfehler(t *testing.T) {
	beendet, cancel := context.WithCancel(context.Background())
	cancel()
	n := 0
	for _, ctx := range []context.Context{context.Background(), beendet} {
		for _, v := range eVerstoesse() {
			for _, art := range eArten() {
				s := eStromText(eObj("Id", "1"))
				a := eA("Ws", art, "")
				a.src, a.ctx = s, ctx
				v.mach(&a)
				got, err := a.los()
				eProg(t, v.name+" "+string(art), got, err)
				if s.readN != 0 {
					t.Errorf("%s %s: %d Reads", v.name, art, s.readN)
				}
				n++
			}
		}
		for _, art := range eFalscheArten() {
			s := eStromText(eObj("Id", "1"))
			a := eA("Ws", art, "")
			a.src, a.ctx = s, ctx
			got, err := a.los()
			eProg(t, "art "+string(art), got, err)
			if s.readN != 0 {
				t.Errorf("art %q: %d Reads", art, s.readN)
			}
			n++
		}
	}
	for _, g := range []int64{1, math.MaxInt64} {
		for _, art := range eArten() {
			s := eStromText("5")
			a := eA("Ws", art, "")
			a.src, a.grenze = s, g
			got, err := a.los()
			eFehler(t, "Gegenfall grenze "+string(art), got, err, model.EingabeStruktur, "")
			if s.readN == 0 {
				t.Errorf("grenze %d %s: kein Read", g, art)
			}
			n++
		}
	}
	if n != 140 {
		t.Errorf("Menge %d, erwartet 140", n)
	}
}

// TestEingabeKontextBeendet hält E3: bei gültigen Argumenten ist der Fehler `ctx.Err()` unverändert (`==`), ohne Code, ohne Read,
// auch bei falschem `Content-Type`. Menge 18 = 3 Zustände × 3 Arten × 2 Content-Types, dazu der Gegenfall.
func TestEingabeKontextBeendet(t *testing.T) {
	abgebrochen, c1 := context.WithCancel(context.Background())
	c1()
	frist, c2 := context.WithDeadline(context.Background(), time.Now().Add(-time.Hour))
	defer c2()
	ursache := errors.New("ursache")
	mitUrsache, c3 := context.WithCancelCause(context.Background())
	c3(ursache)
	n := 0
	for _, ctx := range []context.Context{abgebrochen, frist, mitUrsache} {
		for _, art := range eArten() {
			for _, ct := range [][]string{eJSONCT(), {"application/atom+xml"}} {
				s := eStromText(eObj("Id", "1"))
				a := eA("Ws", art, "")
				a.ctx, a.src, a.ct = ctx, s, ct
				got, err := a.los()
				var coded interface{ Code() model.Code }
				if err != ctx.Err() || errors.As(err, &coded) || errors.Is(err, ursache) || got.Properties != nil || s.readN != 0 {
					t.Errorf("%v %s: Fehler %v, Ergebnis %+v, %d Reads; erwartet ctx.Err() unverändert ohne Read", ctx.Err(), art, err, got, s.readN)
				}
				n++
			}
		}
	}
	if n != 18 {
		t.Errorf("Menge %d, erwartet 18", n)
	}
	got, err := eA("Ws", model.EingabePost, eObj("Id", "1")).los()
	eOK(t, "aktiver Kontext", got, err, model.EntityEingabe{Typ: "Ns.W", Schluessel: "1", Properties: []model.PropertyWert{pw("Id", model.ArtInt32, "1")}})
}

// eLueckenAufruf ist der Aufruf von E3: ein Body in drei Reads, der letzte mit io.EOF; `ab` ist die Nummer des Aufrufs von `Err`,
// ab dem der Kontext endet. Die Folge ist Err (Argumente), Err, Read, Err, Read, Err, Read, Err (nach dem letzten Read).
func eLueckenAufruf(art model.EingabeArt, teile [3]string, ab int, endet error) (eAufruf, *eStrom) {
	s := eNeuerStrom(eSchritt{daten: []byte(teile[0])}, eSchritt{daten: []byte(teile[1])}, eSchritt{daten: []byte(teile[2]), err: errEOF()})
	a := eA("Mitten", art, "")
	a.ctx, a.src = &eKontext{log: s.log, err: endet, ab: ab}, s
	return a, s
}

// TestEingabeKontextLuecken hält E3: der Kontext endet vor dem 1., 2., 3. Read oder nach dem letzten; Fehler des Kontexts
// unverändert, kein weiterer Read; ein Verstoß in schon erhaltenen Bytes geht vor. Menge 15 = (4 Stellen + Paar) × 3 Arten.
func TestEingabeKontextLuecken(t *testing.T) {
	gut := [3]string{`{"d":{"Id":1,"Na`, `me":"x"`, `}}`}
	endet := errors.New("kontext endet")
	n := 0
	for _, art := range eArten() {
		a, s := eLueckenAufruf(art, gut, 0, nil)
		got, err := a.los()
		eOK(t, "ohne Abbruch", got, err, model.EntityEingabe{Typ: "Ns.Mitte", Schluessel: "1", Properties: []model.PropertyWert{pw("Id", model.ArtInt32, "1"), pw("Name", model.ArtString, "x")}})
		if soll := []string{"Err", "Err", "Read", "Err", "Read", "Err", "Read", "Err"}; !slices.Equal(*s.log, soll) {
			t.Errorf("Ereignisse %v, erwartet %v", *s.log, soll)
		}
		for ab := 2; ab <= 5; ab++ {
			a, s := eLueckenAufruf(art, gut, ab, endet)
			got, err := a.los()
			if err != endet || got.Properties != nil {
				t.Errorf("%s ab %d: Fehler %v Ergebnis %+v, erwartet den Fehler des Kontexts unverändert", art, ab, err, got)
			}
			if reads := min(ab-2, 3); s.readN != reads {
				t.Errorf("%s ab %d: %d Reads, erwartet %d", art, ab, s.readN, reads)
			}
			s.verboten(t, "Lücke")
			n++
		}
		a, s = eLueckenAufruf(art, [3]string{`{x`, `"}`, ``}, 3, endet)
		got, err = a.los()
		eFehler(t, "syntax vor Abbruch "+string(art), got, err, model.EingabeSyntax, "")
		if s.readN != 1 {
			t.Errorf("syntax: %d Reads", s.readN)
		}
		n++
	}
	if n != 15 {
		t.Errorf("Menge %d, erwartet 15", n)
	}
}
