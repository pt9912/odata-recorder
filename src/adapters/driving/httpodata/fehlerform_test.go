package httpodata_test

import (
	"bufio"
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/pt9912/odata-recorder/src/adapters/driving/httpodata"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/inbound"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/support/supporttest"
)

// formFake ist die Funktion Fehlerform des Tests: sie hält jeden Aufruf fest und liefert ok wie gesetzt, Body und Darstellung je Code
// verschieden von der gemeinsamen Form, auch bei ok falsch.
type formFake struct {
	mu      sync.Mutex
	ok      bool
	pfade   []string
	objekte []model.Fehlerobjekt
}

// Die Darstellung des Fakes: kein Wert gleicht dem der gemeinsamen Form.
const (
	fakeTyp         = "text/probe;x=1"
	fakeKennzeichen = "X-Probe-Version"
	fakeWert        = "9.9"
)

func (f *formFake) form(pfad string, o model.Fehlerobjekt) ([]byte, model.Darstellung, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.pfade = append(f.pfade, pfad)
	f.objekte = append(f.objekte, o)
	return []byte("probe|" + o.Error.Code), model.Darstellung{ContentType: fakeTyp, Kennzeichen: model.Kopfzeile{Name: fakeKennzeichen, Wert: fakeWert}}, f.ok
}

func (f *formFake) aufrufe() ([]string, []model.Fehlerobjekt) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.pfade...), append([]model.Fehlerobjekt(nil), f.objekte...)
}

// neuFormProbe ist neuProbe mit der Funktion Fehlerform; form darf nil sein.
func neuFormProbe(t *testing.T, tu httpodata.Verarbeiter, form httpodata.Fehlerform) *probe {
	t.Helper()
	j := &journal{}
	tel := neuJTel(j)
	verarbeiten := func(ctx context.Context, a inbound.Anfrage) (inbound.Antwort, error) {
		if tu == nil {
			return inbound.Antwort{Status: 200, Body: leer()}, nil
		}
		return tu(ctx, a)
	}
	srv, err := httpodata.New(httpodata.Konfig{
		Verarbeiten: verarbeiten, IDs: &jIDs{FestIDs: supporttest.NewFestIDs(), j: j}, Listener: &zaehlListener{},
		Telemetrie: tel, Modus: "mock", Fehlerform: form,
	})
	if err != nil {
		t.Fatal(err)
	}
	return &probe{j: j, tel: tel, srv: srv, h: srv.HandlerFuerTest()}
}

// formStelle ist eine der vier Stellen, an denen der Adapter ein Fehlerobjekt schreibt (SPEC-136 Nr. 8): Herunterfahren (Nr. 13 b),
// rohes `#` (Nr. 4 j), Fehler des Dienstes (Nr. 7) und Verstoß gegen die Antwort (Nr. 5 a).
type formStelle struct {
	name    string
	ziel    string
	code    model.Code
	status  int
	anhalte bool
	tu      httpodata.Verarbeiter
}

func formStellen() []formStelle {
	return []formStelle{
		{"Herunterfahren", "/a/b?x=1", model.CodeE5010, 503, true, nil},
		{"rohes #", "/a/b?x=1#f", model.CodeE5006, 400, false, nil},
		{"Fehler des Dienstes", "/a/b?x=1", model.CodeE6008, 404, false,
			func(context.Context, inbound.Anfrage) (inbound.Antwort, error) {
				return inbound.Antwort{}, &inbound.Fehler{Code: model.CodeE6008, Status: 404}
			}},
		{"Verstoß gegen die Antwort", "/a/b?x=1", model.CodeE9001, 500, false,
			func(context.Context, inbound.Anfrage) (inbound.Antwort, error) {
				return inbound.Antwort{Status: 200}, nil
			}},
	}
}

// formLauf ist eine Antwort an einer Stelle: Status, Kopfzeilen und geschriebene Bytes.
type formLauf struct {
	status int
	kopf   http.Header
	body   string
	zaehl  []model.Code
}

func formRufe(t *testing.T, s formStelle, methode string, form httpodata.Fehlerform) formLauf {
	t.Helper()
	p := neuFormProbe(t, s.tu, form)
	if s.anhalte {
		p.srv.Anhalten()
	}
	w := neuJWriter(p.j)
	if p.ruf(w, jRequest(context.Background(), methode, s.ziel)) {
		t.Fatalf("%s %s: Abbruch statt Antwort", s.name, methode)
	}
	return formLauf{status: w.status, kopf: w.h.Clone(), body: w.body.String(), zaehl: zaehlerFolge(p.tel.FakeTelemetry)}
}

// formKopf ist der erwartete Kopf: Content-Type, Content-Length und X-Correlation-Id, das Kennzeichen nur mit Namen, Connection: close
// allein beim Herunterfahren.
func formKopf(s formStelle, typ string, laenge int, kennzeichen bool) http.Header {
	h := http.Header{}
	h.Set("Content-Type", typ)
	h.Set("Content-Length", strconv.Itoa(laenge))
	h.Set("X-Correlation-Id", supporttest.NewFestIDs().KorrelationsID())
	if kennzeichen {
		h.Set(fakeKennzeichen, fakeWert)
	}
	if s.anhalte {
		h.Set("Connection", "close")
	}
	return h
}

// TestFehlerformStellen hält G1, G2 und G4 an den vier Stellen × GET und HEAD (SPEC-136 Nr. 8): mit ok wahr Body, Content-Type,
// Kennzeichen und Content-Length der Funktion; mit ok falsch und ohne Funktion Bytes und Kopf der gemeinsamen Form; Status,
// Korrelations-ID, Connection: close und die eine Zählung in jeder Form; bei HEAD kein Body; je Antwort genau ein Aufruf mit dem Pfad
// vor dem ersten `?` und dem Fehlerobjekt des Codes.
func TestFehlerformStellen(t *testing.T) {
	n := 0
	for _, s := range formStellen() {
		for _, methode := range []string{"GET", "HEAD"} {
			n++
			was := s.name + " " + methode
			gemeinsam := string(fehlerobjekt(t, s.code))
			ohne := formRufe(t, s, methode, nil)
			bodySoll := gemeinsam
			if methode == "HEAD" {
				bodySoll = ""
			}
			gleich(t, was+" ohne Funktion", ohne, formLauf{s.status, formKopf(s, "application/json", len(gemeinsam), false), bodySoll, []model.Code{s.code}})

			falsch := &formFake{}
			gleich(t, was+" ok falsch", formRufe(t, s, methode, falsch.form), ohne)
			pfade, objekte := falsch.aufrufe()
			obj, _ := model.NeuesFehlerobjekt(s.code)
			gleich(t, was+" ok falsch: Aufrufe", fmt.Sprint(pfade, objekte), fmt.Sprint([]string{"/a/b"}, []model.Fehlerobjekt{obj}))

			wahr := &formFake{ok: true}
			form := "probe|" + s.code.String()
			formSoll := form
			if methode == "HEAD" {
				formSoll = ""
			}
			gleich(t, was+" ok wahr", formRufe(t, s, methode, wahr.form), formLauf{s.status, formKopf(s, fakeTyp, len(form), true), formSoll, []model.Code{s.code}})
			pfade, objekte = wahr.aufrufe()
			gleich(t, was+" ok wahr: Aufrufe", fmt.Sprint(pfade, objekte), fmt.Sprint([]string{"/a/b"}, []model.Fehlerobjekt{obj}))
		}
	}
	if n != 4*2 {
		t.Fatalf("Stellen × Methoden: %d, erwartet 8", n)
	}
}

// zielForm ist eine Form des Request-Targets mit dem Pfad, den die Funktion erhält: der Teil vor dem ersten `?`, unverändert wie
// Anfrage.Pfad (SPEC-136 Nr. 4 b, c, 8); die Erwartung steht als eigene Zeichenfolge.
type zielForm struct {
	art, methode, ziel, pfad string
}

// zielFormen ist die Klasse der Formen des Request-Targets, die den Handler erreichen: Pfadform, mit Query (leer, mit zweitem `?`),
// mit rohem `#` (vor und hinter `?`), Prozentkodierung (kodierter `/`, unnötig kodiertes Zeichen, UTF-8), Punktsegmente und doppelter
// `/`, absolute Form (mit und ohne Query), authority-form und `*`.
func zielFormen() []zielForm {
	return []zielForm{
		{"Pfadform", "GET", "/v2/Products", "/v2/Products"},
		{"Root", "GET", "/", "/"},
		{"Query", "GET", "/v2/Products?$top=1", "/v2/Products"},
		{"leere Query", "GET", "/v2/Products?", "/v2/Products"},
		{"zweites ?", "GET", "/v2/Products?a=1?b=2", "/v2/Products"},
		{"# ohne Query", "GET", "/v2/Products#f", "/v2/Products#f"},
		{"# hinter Query", "GET", "/v2?x=1#f", "/v2"},
		{"# vor Query", "GET", "/v2#f?x=1", "/v2#f"},
		{"kodierter /", "GET", "/v2%2FProducts", "/v2%2FProducts"},
		{"unnötig kodiert", "GET", "/v2/Pro%64ucts?x", "/v2/Pro%64ucts"},
		{"UTF-8 kodiert", "GET", "/v2/%C3%A4", "/v2/%C3%A4"},
		{"Punktsegmente", "GET", "/v2/./a/../Products", "/v2/./a/../Products"},
		{"doppelter /", "GET", "//v2//Products", "//v2//Products"},
		{"absolute Form", "GET", "http://x/v2/Products", "http://x/v2/Products"},
		{"absolute Form mit Query", "GET", "http://x/v2/Products?$top=1", "http://x/v2/Products"},
		{"authority-form", "CONNECT", "h:443", "h:443"},
		{"Stern", "OPTIONS", "*", "*"},
	}
}

// TestFehlerformPfad hält G3 über die Klasse der Formen des Request-Targets: der Request entsteht wie beim Server aus der
// Anfragezeile (http.ReadRequest), die Funktion erhält je Form genau einmal den Teil vor dem ersten `?`.
func TestFehlerformPfad(t *testing.T) {
	tu := func(context.Context, inbound.Anfrage) (inbound.Antwort, error) {
		return inbound.Antwort{}, &inbound.Fehler{Code: model.CodeE6008, Status: 404}
	}
	formen := zielFormen()
	if len(formen) != 17 {
		t.Fatalf("Formen des Request-Targets: %d, erwartet 17", len(formen))
	}
	for _, z := range formen {
		r, err := http.ReadRequest(bufio.NewReader(strings.NewReader(z.methode + " " + z.ziel + " HTTP/1.1\r\nHost: h\r\n\r\n")))
		if err != nil {
			t.Fatalf("%s: Anfragezeile %q nicht lesbar: %v", z.art, z.ziel, err)
		}
		if r.RequestURI != z.ziel {
			t.Fatalf("%s: RequestURI %q, erwartet %q", z.art, r.RequestURI, z.ziel)
		}
		f := &formFake{ok: true}
		p := neuFormProbe(t, tu, f.form)
		p.ruf(neuJWriter(p.j), r)
		pfade, _ := f.aufrufe()
		gleich(t, z.art+" ("+z.ziel+"): Pfade", pfade, []string{z.pfad})
	}
}

// TestFehlerformJeCode hält G3 über die Menge der Codes: jedes Paar aus Code und erlaubtem Status des Dienstes ruft die Funktion
// genau einmal mit dem Fehlerobjekt dieses Codes, und der Body ist ihre Ausgabe zu diesem Objekt.
func TestFehlerformJeCode(t *testing.T) {
	codes, stati := codeStatusPaare()
	if soll := len(model.AlleCodes()) - 2 + 1 + 2; len(codes) != soll {
		t.Fatalf("Zahl der Paare = %d, erwartet %d", len(codes), soll)
	}
	for i, c := range codes {
		f := &formFake{ok: true}
		p := neuFormProbe(t, func(context.Context, inbound.Anfrage) (inbound.Antwort, error) {
			return inbound.Antwort{}, &inbound.Fehler{Code: c, Status: stati[i]}
		}, f.form)
		w := neuJWriter(p.j)
		p.ruf(w, jRequest(context.Background(), "GET", "/s/x"))
		obj, _ := model.NeuesFehlerobjekt(c)
		_, objekte := f.aufrufe()
		gleich(t, c.String()+": Objekte", objekte, []model.Fehlerobjekt{obj})
		if w.status != stati[i] || w.body.String() != "probe|"+c.String() {
			t.Errorf("%v/%d: %d %q", c, stati[i], w.status, w.body.String())
		}
	}
}

// TestFehlerformKontextfehler hält G4: ein Kontextfehler bricht ab, ohne die Funktion zu rufen (SPEC-136 Nr. 9 a).
func TestFehlerformKontextfehler(t *testing.T) {
	for _, e := range []error{context.Canceled, context.DeadlineExceeded, fmt.Errorf("h: %w", context.Canceled)} {
		f := &formFake{ok: true}
		p := neuFormProbe(t, func(context.Context, inbound.Anfrage) (inbound.Antwort, error) { return inbound.Antwort{}, e }, f.form)
		if !p.ruf(neuJWriter(p.j), jRequest(context.Background(), "GET", "/a")) {
			t.Errorf("%v: kein Abbruch", e)
		}
		pfade, _ := f.aufrufe()
		gleich(t, fmt.Sprint(e)+": Aufrufe", len(pfade), 0)
	}
}
