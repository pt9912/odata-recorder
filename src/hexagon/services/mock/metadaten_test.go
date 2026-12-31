package mock_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/inbound"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
)

// metadatenInhalte sind die Inhalte von Z14, aus Bytewerten gebaut (AGENTS.md §3.18): kein UTF-8, mit BOM, 1 MiB.
func metadatenInhalte() map[string][]byte {
	gross := make([]byte, 1<<20)
	for i := range gross {
		gross[i] = byte(i*31 + i>>8)
	}
	bom := append([]byte{0xEF, 0xBB, 0xBF}, []byte("<?xml?><edmx/>")...)
	return map[string][]byte{
		"kein UTF-8": {0xFF, 0xFE, 0x00, 0x80, 0xC3, 0x28, '<', '/', 0xF0, 0x28, 0x8C, 0x28, 0x0D, 0x0A},
		"mit BOM":    bom,
		"1 MiB":      gross,
	}
}

// TestMetadaten hält Z14: Status 200, der Body ist der Strom des Blobs byte-gleich, Content-Type application/xml, das
// Kennzeichen unverändert aus der Darstellung von SchreibeAnzahl(ctx, dst, 0) und sonst kein Header; Content-Type und Body
// der Probe erscheinen nie, MetadatenCodec wird nicht gerufen.
func TestMetadaten(t *testing.T) {
	inhalte := metadatenInhalte()
	if len(inhalte) != 3 {
		t.Fatal("Z14: drei Inhalte")
	}
	for name, inhalt := range inhalte {
		for _, mitSatz := range []bool{false, true} {
			u := neueUmg(t)
			u.bl.inhalt[metaRef] = inhalt
			kennz := model.Kopfzeile{Name: "X-Fake-Kennzeichen", Wert: "kennzeichen-1"}
			if mitSatz {
				c := neueCodecs(u.p, model.Kopfzeile{Name: "X-Satz-Kennzeichen", Wert: "satz-2"})
				u.k.Dienste[0].Codecs = c.satz(false, "")
				kennz = c.sch.kopf.Kennzeichen
			}
			antwort, err := u.rufe(metadatenAnfrage())
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			ct := antwort.Header["Content-Type"]
			kz := antwort.Header[kennz.Name]
			if antwort.Status != 200 || len(ct) != 1 || ct[0] != "application/xml" || len(kz) != 1 || kz[0] != kennz.Wert || len(antwort.Header) != 2 {
				t.Errorf("%s (Satz %v): Status %d Header %v", name, mitSatz, antwort.Status, antwort.Header)
			}
			if got := lies(t, antwort); !bytes.Equal(got, inhalt) {
				t.Errorf("%s (Satz %v): Body %d Bytes, erwartet %d byte-gleich", name, mitSatz, len(got), len(inhalt))
			}
			proben := u.p.von("Schreiber.SchreibeAnzahl")
			if len(proben) != 1 || proben[0].args[0] == nil || proben[0].args[1] != int64(0) || proben[0].ctx != u.ctx {
				t.Errorf("%s: Probe %v", name, proben)
			}
			opens := u.p.von("Blobs.Open")
			if len(opens) != 1 || opens[0].args[0] != metaRef || opens[0].ctx != u.ctx {
				t.Errorf("%s: Open %v", name, opens)
			}
			if n := u.p.anzahl("MetadatenCodec.ParseMetadata"); n != 0 {
				t.Errorf("%s: ParseMetadata %d", name, n)
			}
			if s := u.bl.strome(); len(s) != 1 || s[0].geschlossen() != 1 {
				t.Errorf("%s: Ströme %v", name, s)
			}
		}
	}
}

// TestMetadatenOptionen hält Z15: die sieben Optionen der URL haben an $metadata keine Wirkung.
func TestMetadatenOptionen(t *testing.T) {
	optionen := []model.Optionen{
		{Filter: &model.FilterOption{Text: "a eq 1"}},
		{OrderBy: []model.Sortierung{{Name: "a", Absteigend: true}}},
		{Top: model.ZahlOption{Gesetzt: true, Wert: 0}},
		{Skip: model.ZahlOption{Gesetzt: true, Wert: 5}},
		{Count: model.WahrOption{Gesetzt: true, Wert: true}},
		{Select: &model.SelectOption{Namen: []string{"a"}}},
		{Sonstige: []model.SonstigeOption{{Name: "$format", Wert: "json"}}},
	}
	if len(optionen) != 7 {
		t.Fatal("Z15: sieben Optionen")
	}
	lauf := func(o model.Optionen) (int, map[string][]string, []byte, []string) {
		u := neueUmg(t)
		u.c.url.f = func(string, string) (model.ODataURL, error) {
			return model.ODataURL{Ressource: model.Ressource{Art: model.RessourceMetadaten}, Optionen: o}, nil
		}
		antwort, err := u.rufe(metadatenAnfrage())
		if err != nil {
			t.Fatalf("Optionen %+v: %v", o, err)
		}
		return antwort.Status, antwort.Header, lies(t, antwort), u.p.ops()
	}
	s0, h0, b0, o0 := lauf(model.Optionen{})
	for _, o := range optionen {
		s, h, b, ops := lauf(o)
		if s != s0 || !reflect.DeepEqual(h, h0) || !bytes.Equal(b, b0) || !reflect.DeepEqual(ops, o0) {
			t.Errorf("Option %+v ändert die Antwort: %d %v %d Bytes %v", o, s, h, len(b), ops)
		}
	}
}

// fehlerFall ist ein Fehlerfall von $metadata: wie er entsteht, welcher Code folgt und ob ein Strom geöffnet wurde.
type fehlerFall struct {
	name  string
	bau   func(u *umg)
	code  model.Code
	strom bool
}

// metadatenFehlerFaelle sind die fünf Fehler von Z16: drei von Open, zwei der Probe.
func metadatenFehlerFaelle() []fehlerFall {
	return []fehlerFall{
		{"Blob fehlt", func(u *umg) { u.p.setzeFehler("Blobs.Open", outbound.ErrBlobFehlt) }, model.CodeE3001, false},
		{"Blob beschädigt", func(u *umg) { u.p.setzeFehler("Blobs.Open", outbound.ErrBlobBeschaedigt) }, model.CodeE3001, false},
		{"Open sonstiger", func(u *umg) { u.p.setzeFehler("Blobs.Open", errors.New("roh "+kanarienwert)) }, model.CodeE9001, false},
		{"Probe ErrUngueltig", func(u *umg) { u.p.setzeFehler("Schreiber.SchreibeAnzahl", model.ErrUngueltig) }, model.CodeE9001, true},
		{"Probe sonstiger", func(u *umg) { u.p.setzeFehler("Schreiber.SchreibeAnzahl", errors.New("roh "+kanarienwert)) }, model.CodeE9001, true},
	}
}

// kennzeichenFaelle sind die drei leeren Kennzeichen von Z16 (SPEC-198 Nr. 8): Name leer, Wert leer, beide leer; der Strom
// ist geöffnet, der Fehler ODR-E9001 hat keine Ursache.
func kennzeichenFaelle() []fehlerFall {
	leer := func(k model.Kopfzeile) func(u *umg) {
		return func(u *umg) { u.c.sch.kopf.Kennzeichen = k }
	}
	return []fehlerFall{
		{"Kennzeichen ohne Namen", leer(model.Kopfzeile{Wert: "w"}), model.CodeE9001, true},
		{"Kennzeichen ohne Wert", leer(model.Kopfzeile{Name: "X-Fake-Kennzeichen"}), model.CodeE9001, true},
		{"Kennzeichen leer", leer(model.Kopfzeile{}), model.CodeE9001, true},
	}
}

// TestKennzeichenLeer hält Z16 für ein leeres Kennzeichen der Probe: ODR-E9001/500 ohne Ursache, der Strom genau einmal
// geschlossen, GET wie HEAD, und kein Header mit leerem Namen.
func TestKennzeichenLeer(t *testing.T) {
	for _, f := range kennzeichenFaelle() {
		for _, methode := range []string{"GET", "HEAD"} {
			u := neueUmg(t)
			f.bau(u)
			antwort, err := u.rufe(anfrage(methode, dienstRoot+"/$metadata"))
			fe := erwarteFehler(t, f.name+" "+methode, err, f.code)
			if fe != nil && fe.Ursache != nil {
				t.Errorf("%s %s: Ursache %v", f.name, methode, fe.Ursache)
			}
			if st := u.bl.strome(); len(st) != 1 || st[0].geschlossen() != 1 {
				t.Errorf("%s %s: Ströme %v, erwartet einer, genau einmal geschlossen", f.name, methode, st)
			}
			if _, da := antwort.Header[""]; da || antwort.Body != nil {
				t.Errorf("%s %s: Antwort nicht der Nullwert: %+v", f.name, methode, antwort)
			}
		}
	}
}

// TestMetadatenFehler hält Z16: ErrBlobFehlt und ErrBlobBeschaedigt sind ODR-E3001, jeder andere Fehler ODR-E9001; bei einem
// Fehler der Probe wird der geöffnete Strom genau einmal geschlossen, bei einem Fehler von Open gibt es keinen.
func TestMetadatenFehler(t *testing.T) {
	faelle := metadatenFehlerFaelle()
	if len(faelle) != 5 {
		t.Fatal("Z16: fünf Fehler")
	}
	for _, f := range faelle {
		for _, methode := range []string{"GET", "HEAD"} {
			u := neueUmg(t)
			f.bau(u)
			_, err := u.rufe(anfrage(methode, dienstRoot+"/$metadata"))
			fe := erwarteFehler(t, f.name+" "+methode, err, f.code)
			if fe != nil && (fe.Ursache == nil || strings.Contains(fe.Error(), kanarienwert)) {
				t.Errorf("%s: Ursache %v", f.name, fe.Ursache)
			}
			stroeme := u.bl.strome()
			switch {
			case f.strom && (len(stroeme) != 1 || stroeme[0].geschlossen() != 1):
				t.Errorf("%s %s: Ströme %v, erwartet einer, genau einmal geschlossen", f.name, methode, stroeme)
			case !f.strom && len(stroeme) != 0:
				t.Errorf("%s %s: Strom geöffnet", f.name, methode)
			}
		}
	}
	u := neueUmg(t)
	antwort, err := u.rufe(metadatenAnfrage())
	if err != nil {
		t.Fatal(err)
	}
	if s := u.bl.strome(); len(s) != 1 || s[0].geschlossen() != 0 {
		t.Errorf("Erfolg: der Dienst schloss den Strom: %v", s)
	}
	lies(t, antwort)
}

// TestHeadMetadaten hält Z17: HEAD liefert Status und Header von GET und einen leeren Body (nicht nil), schließt den
// geöffneten Strom und meldet dieselben Fehler.
func TestHeadMetadaten(t *testing.T) {
	faelle := append([]fehlerFall{{"Erfolg", func(*umg) {}, 0, true}}, append(metadatenFehlerFaelle(), kennzeichenFaelle()...)...)
	for _, f := range faelle {
		type ergebnis struct {
			status int
			header map[string][]string
			code   model.Code
			body   []byte
			zu     int
		}
		var erg [2]ergebnis
		for i, methode := range []string{"GET", "HEAD"} {
			u := neueUmg(t)
			f.bau(u)
			antwort, err := u.rufe(anfrage(methode, dienstRoot+"/$metadata"))
			e := ergebnis{status: antwort.Status, header: antwort.Header}
			if err != nil {
				e.code = fehlerMitCode(t, err).Code
			} else {
				zu := 0
				if s := u.bl.strome(); len(s) == 1 {
					zu = s[0].geschlossen()
				}
				e.zu = zu
				e.body = lies(t, antwort)
			}
			erg[i] = e
		}
		get, head := erg[0], erg[1]
		if get.status != head.status || !reflect.DeepEqual(get.header, head.header) || get.code != head.code {
			t.Errorf("%s: HEAD %+v ungleich GET %+v", f.name, head, get)
		}
		if f.code == 0 {
			if len(get.body) == 0 || len(head.body) != 0 || get.zu != 0 || head.zu != 1 {
				t.Errorf("%s: Body GET %d Bytes, HEAD %d Bytes, geschlossen bei Rückkehr GET %d, HEAD %d", f.name, len(get.body), len(head.body), get.zu, head.zu)
			}
		}
	}
}

type sapPorts struct {
	p *prot
}

func (s sapPorts) Teilmenge(ctx context.Context, strom io.Reader, grenze int64, namen []string) ([]byte, error) {
	if err := s.p.beginn(ctx, "SAPMetadaten.Teilmenge", strom, grenze, namen); err != nil {
		return nil, err
	}
	return []byte("<Teil/>"), nil
}

func (s sapPorts) Geschaeftsschluessel(ctx context.Context, namen []string) ([]byte, error) {
	if err := s.p.beginn(ctx, "Geschaeftsschluessel.Geschaeftsschluessel", namen); err != nil {
		return nil, err
	}
	return []byte(`{"d":{"businessKeys":["Z","A"]}}`), nil
}

func sapSatz(u *umg) *outbound.CodecSatz {
	s := u.c.satz(true, "2.0")
	s.SAPMetadaten, s.Geschaeftsschluessel = sapPorts{u.p}, sapPorts{u.p}
	return s
}

func TestSAPKopf(t *testing.T) {
	for _, inhalt := range metadatenInhalte() {
		for _, methode := range []string{"GET", "HEAD"} {
			for _, sap := range []bool{false, true} {
				u := neueUmg(t)
				u.bl.inhalt[metaRef] = inhalt
				typ := "application/xml"
				u.k.Dienste[0].Codecs = u.c.satz(false, "2.0")
				if sap {
					typ = "application/atom+xml"
					u.k.Dienste[0].Codecs = sapSatz(u)
					u.k.Dienste[0].Codecs.Version = "4.0"
				}
				a := metadatenAnfrage()
				a.Methode = methode
				antwort, err := u.rufe(a)
				if err != nil {
					t.Fatalf("%s, SAP=%t: %v", methode, sap, err)
				}
				if methode == "HEAD" && u.bl.strome()[0].geschlossen() != 1 {
					t.Error("HEAD: Strom offen")
				}
				soll := inhalt
				if methode == "HEAD" {
					soll = nil
				}
				pruefeSAPDokument(t, u, antwort, typ, soll)
			}
		}
	}
}

func pruefeSAPDokument(t *testing.T, u *umg, a inbound.Antwort, typ string, soll []byte) {
	t.Helper()
	k := u.c.sch.kopf.Kennzeichen
	header := map[string][]string{"Content-Type": {typ}, k.Name: {k.Wert}}
	if a.Status != 200 || !reflect.DeepEqual(a.Header, header) || !bytes.Equal(lies(t, a), soll) {
		t.Fatalf("SAP-Dokument: Status %d, Kopf %v, erwartet %v und %d Bytes", a.Status, a.Header, header, len(soll))
	}
	proben := u.p.von("Schreiber.SchreibeAnzahl")
	if len(proben) != 1 || proben[0].ctx != u.ctx || proben[0].args[1] != int64(0) {
		t.Fatalf("Kopfprobe: %v", proben)
	}
	if st := u.bl.strome(); len(st) != 1 || st[0].geschlossen() != 1 {
		t.Errorf("Blob: %v", st)
	}
	for _, op := range []string{"MetadatenCodec.ParseMetadata", "SAPMetadaten.Teilmenge", "Geschaeftsschluessel.Geschaeftsschluessel", "Coverage.Get", "Entities.ListSet", "Entities.Get"} {
		if u.p.anzahl(op) != 0 {
			t.Errorf("Aufruf bei vollständigen Metadaten: %s", op)
		}
	}
}

func sapDienst(t *testing.T, methode string, url model.ODataURL) (*umg, inbound.Anfrage) {
	t.Helper()
	u := neueUmg(t)
	u.k.Dienste[0].Codecs = sapSatz(u)
	u.c.url.f = func(string, string) (model.ODataURL, error) { return url, nil }
	a := metadatenAnfrage()
	a.Methode = methode
	return u, a
}

func TestSAPTeilantwort(t *testing.T) {
	for _, methode := range []string{"GET", "HEAD"} {
		url := model.ODataURL{Ressource: model.Ressource{Art: model.RessourceMetadaten, EntitySet: "A.Kind,Partner,A.Kind"}}
		u, a := sapDienst(t, methode, url)
		r, err := u.rufe(a)
		if err != nil {
			t.Fatalf("%s: %v", methode, err)
		}
		soll := []byte("<Teil/>")
		if methode == "HEAD" {
			soll = nil
		}
		k := u.c.sch.kopf.Kennzeichen
		kopf := map[string][]string{"Content-Type": {"application/atom+xml"}, k.Name: {k.Wert}}
		if r.Status != 200 || !reflect.DeepEqual(r.Header, kopf) || !bytes.Equal(lies(t, r), soll) {
			t.Fatalf("%s: %d, %v", methode, r.Status, r.Header)
		}
		str := u.bl.strome()
		aufrufe := u.p.von("SAPMetadaten.Teilmenge")
		if len(str) != 1 || str[0].geschlossen() != 1 || len(aufrufe) != 1 || aufrufe[0].ctx != u.ctx ||
			!reflect.DeepEqual(aufrufe[0].args, []any{str[0], u.k.MaxBytes, []string{"A.Kind", "Partner", "A.Kind"}}) {
			t.Fatalf("Stroeme oder Teilmengenaufruf: %v, %v", str, aufrufe)
		}
		sollOps := []string{"URL.ParseURL", "Workspaces.Get", "Metadaten.Get", "Blobs.Open", "SAPMetadaten.Teilmenge", "Schreiber.SchreibeAnzahl"}
		if !reflect.DeepEqual(u.p.ops(), sollOps) {
			t.Fatalf("Aufrufe: %v", u.p.ops())
		}
	}
}

func sapSchluesselURI(name string, format bool) model.ODataURL {
	return model.ODataURL{FormatJSON: format, Ressource: model.Ressource{
		Art:       model.RessourceEntity,
		EntitySet: "Entity",
		Schluessel: []model.SchluesselTeil{{Literal: model.Literal{
			Art: model.LiteralZeichenkette, Text: "'" + name + "'",
		}}},
	}}
}

func TestSAPTyp(t *testing.T) {
	typen := []model.EntityType{
		{Name: "A.Kind", Keys: []string{"Z", "A"}},
		{Name: "A.Kunde", Keys: []string{"K"}},
		{Name: "B.Kunde", Keys: []string{"F"}},
		{Name: "A.Abstrakt", Abstract: true},
		{Name: "A.Basis", Keys: []string{"Z", "A"}},
		{Name: "A.Abgeleitet", BaseType: "A.Basis", Keys: []string{"Z", "A"}},
	}
	modell := model.NeuesServiceModel("2.0", []string{"A", "B"}, typen, []model.EntitySet{{Name: "Firmen", EntityType: "A.Kind"}}, nil)
	for _, f := range []struct {
		name string
		keys []string
	}{
		{"A.Kind", []string{"Z", "A"}}, {"Kind", []string{"Z", "A"}}, {"Abgeleitet", []string{"Z", "A"}},
		{"A.Kunde", []string{"K"}}, {"B.Kunde", []string{"F"}}, {"A.Abstrakt", []string{}},
		{"", nil}, {"a.Kind", nil}, {"kind", nil}, {"Kunde", nil}, {"Unbekannt", nil}, {"Firmen", nil},
	} {
		for _, methode := range []string{"GET", "HEAD"} {
			for _, format := range []bool{false, true} {
				u, a := sapDienst(t, methode, sapSchluesselURI(f.name, format))
				u.c.mc.modell = modell
				r, err := u.rufe(a)
				if u.p.anzahl("MetadatenCodec.ParseMetadata") != 1 || u.p.anzahl("Blobs.Open") != 1 || u.bl.strome()[0].geschlossen() != 1 {
					t.Fatalf("Modell %v", u.p.ops())
				}
				if !format {
					if erwarteFehler(t, f.name, err, model.CodeE6005) == nil {
						return
					}
				} else if f.keys == nil {
					if erwarteFehler(t, f.name, err, model.CodeE6008) == nil {
						return
					}
				} else {
					pruefeSAPListe(t, u, r, err, methode, f.keys)
					continue
				}
				if u.p.anzahl("Schreiber.SchreibeAnzahl") != 0 || u.p.anzahl("Geschaeftsschluessel.Geschaeftsschluessel") != 0 {
					t.Fatalf("Zusatzaufruf bei Namensfehler: %v", u.p.ops())
				}
			}
		}
	}
}

func pruefeSAPListe(t *testing.T, u *umg, r inbound.Antwort, err error, methode string, keys []string) {
	t.Helper()
	want := `{"d":{"businessKeys":["Z","A"]}}`
	if methode == "HEAD" {
		want = ""
	}
	k := u.c.sch.kopf.Kennzeichen
	kopf := map[string][]string{"Content-Type": {"application/json;charset=utf-8"}, k.Name: {k.Wert}}
	if err != nil || r.Status != 200 || !reflect.DeepEqual(r.Header, kopf) || string(lies(t, r)) != want {
		t.Fatalf("Antwort %d, %v: %v", r.Status, r.Header, err)
	}
	schreiber := u.p.von("Geschaeftsschluessel.Geschaeftsschluessel")
	if len(schreiber) != 1 || schreiber[0].ctx != u.ctx || !reflect.DeepEqual(schreiber[0].args, []any{keys}) {
		t.Errorf("Liste %v, erwartet %v", schreiber, keys)
	}
	if u.p.anzahl("Schreiber.SchreibeAnzahl") != 1 {
		t.Errorf("Kopfprobe %v", u.p.ops())
	}
	for _, op := range []string{"Coverage.Get", "Entities.ListSet", "Entities.Get", "SAPMetadaten.Teilmenge"} {
		if u.p.anzahl(op) != 0 {
			t.Errorf("Aufruf bei Schlüsselliste: %s", op)
		}
	}
}

func TestSAPPorts(t *testing.T) {
	fehlend := outbound.ErrNichtGefunden
	meta := model.ErrMetadatenUngueltig
	faelle := []struct {
		stelle string
		fehler error
		code   model.Code
	}{
		{"Metadaten.Get", fehlend, model.CodeE5005},
		{"Blobs.Open", outbound.ErrBlobFehlt, model.CodeE3001},
		{"SAPMetadaten.Teilmenge", fehlend, model.CodeE6008},
		{"SAPMetadaten.Teilmenge", errors.Join(fehlend, errors.New("Zusatz")), model.CodeE6008},
		{"SAPMetadaten.Teilmenge", meta, model.CodeE6004},
		{"SAPMetadaten.Teilmenge", errors.New(fehlend.Error()), model.CodeE9001},
		{"Schreiber.SchreibeAnzahl", fehlend, model.CodeE9001},
	}
	ops := []string{"URL.ParseURL", "Workspaces.Get", "Metadaten.Get", "Blobs.Open", "SAPMetadaten.Teilmenge", "Schreiber.SchreibeAnzahl"}
	for _, methode := range []string{"GET", "HEAD"} {
		for _, f := range faelle {
			for _, inj := range []error{f.fehler, errors.Join(f.fehler, context.DeadlineExceeded), errors.Join(context.Canceled, f.fehler)} {
				u, a := sapDienst(t, methode, model.ODataURL{Ressource: model.Ressource{Art: model.RessourceMetadaten, EntitySet: "Kind"}})
				u.p.setzeFehler(f.stelle, inj)
				r, err := u.rufe(a)
				if inj == f.fehler {
					if erwarteFehler(t, f.stelle, err, f.code) == nil {
						return
					}
				} else if err != inj {
					t.Fatalf("%s: Kontextfehler %v, erwartet %v", f.stelle, err, inj)
				}
				if r.Status != 0 || r.Header != nil || r.Body != nil {
					t.Fatalf("%s: Teilergebnis %+v", f.stelle, r)
				}
				for i, op := range ops {
					if op == f.stelle && !reflect.DeepEqual(u.p.ops(), ops[:i+1]) {
						t.Fatalf("%s: %v", op, u.p.ops())
					}
				}
				st := u.bl.strome()
				if f.stelle == ops[2] || f.stelle == ops[3] {
					if len(st) != 0 {
						t.Fatal("Strom trotz Fehler vor dem Lesen")
					}
				} else if len(st) != 1 || st[0].geschlossen() != 1 {
					t.Fatalf("Stromanzahl oder Schließung bei %s: %v", f.stelle, st)
				}
			}
		}
	}
}

func TestSAPGrenze(t *testing.T) {
	typ := model.EntityType{Name: "Ref.Kunde", Keys: []string{"Id"}, Properties: []model.Property{{Name: "Id", EdmType: "Edm.String"}}}
	sets := []model.EntitySet{{Name: "Entity", EntityType: typ.Name}}
	for _, format := range []bool{false, true} {
		u, a := sapDienst(t, "GET", sapSchluesselURI("Kunde", format))
		u.c.mc.modell = model.NeuesServiceModel("2.0", []string{"Ref"}, []model.EntityType{typ}, sets, nil)
		_, err := u.rufe(a)
		if u.p.anzahl("Entities.Get") != 1 || u.p.anzahl("Geschaeftsschluessel.Geschaeftsschluessel") != 0 ||
			u.p.anzahl("Blobs.Open") != 1 || u.p.anzahl("MetadatenCodec.ParseMetadata") != 1 {
			t.Fatalf("Vorrang Entity, Format %t: %v, %v", format, u.p.ops(), err)
		}
	}
}

func TestSAPKopfParallel(t *testing.T) {
	for _, aSAP := range []bool{false, true} {
		a := neueUmg(t)
		b := neueUmg(t)
		typ := func(u *umg, sap bool) string {
			if sap {
				u.k.Dienste[0].Codecs = sapSatz(u)
				return "application/atom+xml"
			}
			return "application/xml"
		}
		typA, typB := typ(a, aSAP), typ(b, !aSAP)
		halt := make(chan struct{})
		weiter := make(chan struct{})
		a.p.haken = func(op string) {
			if op == "Blobs.Open" {
				close(halt)
				<-weiter
			}
		}
		var erste inbound.Antwort
		var ursache error
		fertig := make(chan struct{})
		ma := a.mocker()
		go func() {
			defer close(fertig)
			erste, ursache = ma.Mock(a.ctx, metadatenAnfrage())
		}()
		select {
		case <-halt:
		case <-fertig:
			t.Fatalf("Ende vor Öffnen: %v", ursache)
		}
		zweite, err := b.rufe(metadatenAnfrage())
		close(weiter)
		<-fertig
		if ursache != nil || err != nil {
			t.Fatalf("Erste Probe %v, zweite %v", ursache, err)
		}
		pruefeSAPDokument(t, a, erste, typA, a.bl.inhalt[metaRef])
		pruefeSAPDokument(t, b, zweite, typB, b.bl.inhalt[metaRef])
	}
}
