package jsoncodecv2_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/pt9912/odata-recorder/src/adapters/driven/odata/jsoncodecv2"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
)

// E1: der Leser erfüllt den Port (Prüfung zur Übersetzungszeit).
var _ outbound.ODataEingabe = (*jsoncodecv2.EingabeLeser)(nil)

// eGrenze ist die Grenze der meisten Fälle (die Standardgrenze von MAX_CAPTURE_BODY).
const eGrenze = int64(8 << 20)

// eArten sind die drei Arten; MERGE kommt als PATCH an (SPEC-172 Nr. 8 a).
func eArten() []model.EingabeArt {
	return []model.EingabeArt{model.EingabePost, model.EingabePatch, model.EingabePut}
}

// eHuelle ist eine Form des Bodys (SPEC-172 Nr. 8 d): ohne Hülle oder mit `{"d":…}`; der Ort jedes Fehlers des Deutens beginnt
// dann mit `/d`.
type eHuelle struct{ name, praefix string }

func eHuellen() []eHuelle { return []eHuelle{{"ohne Hülle", ""}, {"mit Hülle", "/d"}} }

func (h eHuelle) body(b string) string {
	if h.praefix == "" {
		return b
	}
	return `{"d":` + b + `}`
}

func (h eHuelle) ort(o string) string { return h.praefix + o }

// ---- Fakes -----------------------------------------------------------------------------------------------------------

// eSchritt ist ein Read von src: die Bytes und der Fehler, der mit dem letzten Byte kommt.
type eSchritt struct {
	daten []byte
	err   error
}

// eStrom ist der Fake von src: er hält jeden Read fest (angeforderte und gelieferte Bytes) und zählt jede Operation, die der
// Leser nie rufen darf (die sieben Leser-Schnittstellen außer Read und Close). Das Ereignisprotokoll teilt er mit dem Fake von ctx.
type eStrom struct {
	log                    *[]string
	schritte               []eSchritt
	i, off                 int
	readN, nachEnde        int
	angefordert, geliefert []int
	verbotenN              map[string]int
	beendet                bool
}

func eNeuerStrom(schritte ...eSchritt) *eStrom {
	return &eStrom{log: &[]string{}, schritte: schritte, verbotenN: map[string]int{}}
}

// eStromGeteilt liefert body in den Stücken der Längen laengen (der Rest als letztes Stück) und endet danach mit io.EOF.
func eStromGeteilt(body []byte, laengen ...int) *eStrom {
	var s []eSchritt
	for _, n := range laengen {
		n = min(n, len(body))
		s = append(s, eSchritt{daten: body[:n]})
		body = body[n:]
	}
	if len(body) > 0 {
		s = append(s, eSchritt{daten: body})
	}
	return eNeuerStrom(s...)
}

func eStromText(body string) *eStrom { return eStromGeteilt([]byte(body)) }

func (s *eStrom) Read(p []byte) (int, error) {
	s.readN++
	*s.log = append(*s.log, "Read")
	s.angefordert = append(s.angefordert, len(p))
	if s.beendet {
		s.nachEnde++
	}
	if s.i >= len(s.schritte) {
		s.beendet = true
		s.geliefert = append(s.geliefert, 0)
		return 0, io.EOF
	}
	st := s.schritte[s.i]
	n := copy(p, st.daten[s.off:])
	s.off += n
	var err error
	if s.off >= len(st.daten) {
		err = st.err
		s.i++
		s.off = 0
		s.beendet = err != nil
	}
	s.geliefert = append(s.geliefert, n)
	return n, err
}

func (s *eStrom) Close() error                      { s.verbotenN["Close"]++; return nil }
func (s *eStrom) WriteTo(io.Writer) (int64, error)  { s.verbotenN["WriteTo"]++; return 0, nil }
func (s *eStrom) ReadByte() (byte, error)           { s.verbotenN["ReadByte"]++; return 0, io.EOF }
func (s *eStrom) UnreadByte() error                 { s.verbotenN["UnreadByte"]++; return nil }
func (s *eStrom) ReadRune() (rune, int, error)      { s.verbotenN["ReadRune"]++; return 0, 0, io.EOF }
func (s *eStrom) UnreadRune() error                 { s.verbotenN["UnreadRune"]++; return nil }
func (s *eStrom) Seek(int64, int) (int64, error)    { s.verbotenN["Seek"]++; return 0, nil }
func (s *eStrom) ReadAt([]byte, int64) (int, error) { s.verbotenN["ReadAt"]++; return 0, io.EOF }

// verboten meldet jede Operation, die der Leser nie rufen darf, und jeden Read nach dem Ende.
func (s *eStrom) verboten(t *testing.T, was string) {
	t.Helper()
	if len(s.verbotenN) != 0 || s.nachEnde != 0 {
		t.Errorf("%s: verbotene Aufrufe %v, Read nach dem Ende %d", was, s.verbotenN, s.nachEnde)
	}
}

// eKontext ist der Fake von ctx: ab ist die Nummer des Aufrufs von Err, ab dem er err liefert (0: nie).
type eKontext struct {
	log  *[]string
	err  error
	ab   int
	errN int
}

func (*eKontext) Value(any) any               { return nil }
func (*eKontext) Done() <-chan struct{}       { return nil }
func (*eKontext) Deadline() (time.Time, bool) { return time.Time{}, false }

func (k *eKontext) Err() error {
	k.errN++
	*k.log = append(*k.log, "Err")
	if k.ab > 0 && k.errN >= k.ab {
		return k.err
	}
	return nil
}

// ---- Aufruf ----------------------------------------------------------------------------------------------------------

// eAufruf sind die Argumente von LeseEntity.
type eAufruf struct {
	ctx    any // ein context.Context oder nil; kontext() liefert ihn (ein Feld des Typs context.Context verbietet das Lint-Profil)
	src    io.Reader
	ct     []string
	m      model.ServiceModel
	set    string
	art    model.EingabeArt
	grenze int64
}

func eJSONCT() []string { return []string{"application/json"} }

// eA ist der gültige Aufruf mit dem Body gegen das Modell der Tests.
func eA(set string, art model.EingabeArt, body string) eAufruf { return eAm(eModell(), set, art, body) }

// eAm ist der gültige Aufruf mit dem Body gegen das Modell m.
func eAm(m model.ServiceModel, set string, art model.EingabeArt, body string) eAufruf {
	return eAufruf{ctx: context.Background(), src: strings.NewReader(body), ct: eJSONCT(), m: m, set: set, art: art, grenze: eGrenze}
}

func (a eAufruf) kontext() context.Context {
	c, _ := a.ctx.(context.Context)
	return c
}

func (a eAufruf) los() (model.EntityEingabe, error) { return a.mit(jsoncodecv2.NewEingabe()) }

func (a eAufruf) mit(l *jsoncodecv2.EingabeLeser) (model.EntityEingabe, error) {
	return l.LeseEntity(a.kontext(), a.src, a.ct, a.m, a.set, a.art, a.grenze)
}

// ---- Prüfungen -------------------------------------------------------------------------------------------------------

// eFehler prüft, dass der Fehler ein *EingabeFehler mit Ursache und Ort ist, den Sentinel genau seiner Klasse und den Code
// seiner Klasse trägt, und dass das Ergebnis der Nullwert ist.
func eFehler(t *testing.T, was string, got model.EntityEingabe, err error, u model.EingabeUrsache, ort string) {
	t.Helper()
	ef, ok := err.(*model.EingabeFehler)
	if !ok {
		t.Errorf("%s: Fehler %T %v, erwartet *EingabeFehler %s %q", was, err, err, u, ort)
		return
	}
	if ef.Ursache != u || ef.Ort != ort {
		t.Errorf("%s: Ursache %q Ort %q, erwartet %q %q", was, ef.Ursache, ef.Ort, u, ort)
	}
	nicht := u.NichtUnterstuetzt()
	if errors.Is(err, model.ErrEingabeNichtUnterstuetzt) != nicht || errors.Is(err, model.ErrEingabeUngueltig) == nicht {
		t.Errorf("%s: Sentinel der Klasse falsch (nicht_unterstuetzt %v)", was, nicht)
	}
	if (nicht && ef.Code() != model.CodeE6002) || (!nicht && ef.Code() != model.CodeE6007) {
		t.Errorf("%s: Code %v", was, ef.Code())
	}
	if got.Typ != "" || got.Schluessel != "" || got.Properties != nil {
		t.Errorf("%s: Ergebnis %+v, erwartet der Nullwert", was, got)
	}
}

// eOK prüft ein Ergebnis ohne Fehler; Properties nil in soll steht für die leere Liste.
func eOK(t *testing.T, was string, got model.EntityEingabe, err error, soll model.EntityEingabe) {
	t.Helper()
	if err != nil {
		t.Errorf("%s: Fehler %v", was, err)
		return
	}
	if soll.Properties == nil {
		soll.Properties = []model.PropertyWert{}
	}
	if got.Properties == nil || !reflect.DeepEqual(got, soll) {
		t.Errorf("%s: Ergebnis %+v, erwartet %+v", was, got, soll)
	}
}

// eProg prüft einen Programmfehler: model.ErrUngueltig ohne EingabeFehler und ohne Code, Nullwert.
func eProg(t *testing.T, was string, got model.EntityEingabe, err error) {
	t.Helper()
	var ef *model.EingabeFehler
	var coded interface{ Code() model.Code }
	switch {
	case !errors.Is(err, model.ErrUngueltig):
		t.Errorf("%s: kein ErrUngueltig: %v", was, err)
	case errors.As(err, &ef), errors.Is(err, model.ErrEingabeUngueltig), errors.Is(err, model.ErrEingabeNichtUnterstuetzt):
		t.Errorf("%s: ist ein EingabeFehler: %v", was, err)
	case errors.As(err, &coded):
		t.Errorf("%s: trägt einen Code: %v", was, err)
	}
	if got.Typ != "" || got.Schluessel != "" || got.Properties != nil {
		t.Errorf("%s: Ergebnis %+v", was, got)
	}
}

// ---- Bodys -----------------------------------------------------------------------------------------------------------

// eQuote schreibt s als JSON-String: Anführungszeichen, Backslash und Steuerzeichen als Escape, alles andere roh. Die
// Escape-Folge entsteht aus Bytewerten (AGENTS.md §3.18).
func eQuote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for i := range len(s) {
		switch c := s[i]; {
		case c == '"' || c == '\\':
			b.WriteString(bs + string(c))
		case c < 0x20:
			b.WriteString(esc(fmt.Sprintf("%04X", c)))
		default:
			b.WriteByte(c)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// eObj baut ein Objekt aus Paaren Name, Wert; der Name wird als JSON-String geschrieben, der Wert ist rohes JSON.
func eObj(paare ...string) string {
	var b strings.Builder
	b.WriteByte('{')
	for i := 0; i < len(paare); i += 2 {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(eQuote(paare[i]) + ":" + paare[i+1])
	}
	b.WriteByte('}')
	return b.String()
}

// eDt ist der JSON-String eines Zeitpunkts in der Schreibweise von V2 mit Backslash vor jedem Schrägstrich (Bytewerte, §3.18).
func eDt(ms string) string { return `"` + bs + "/Date(" + ms + ")" + bs + `/"` }

func eP(i int) string { return strconv.Itoa(i) }

// ---- Modell ----------------------------------------------------------------------------------------------------------

// eSieben sind die Typen von V2 (SPEC-170 Nr. 4) in der Reihenfolge der Namen S, B, I32, I64, Dec, G, T.
func eSieben() []string {
	t, _ := siebenTypen()
	return t
}

func eWNamen() []string {
	_, n := siebenTypen()
	return n
}

// eModell ist das Modell der Tests in der Version 2.0: Z (vier Zustände), W (Werte), M und MO (Mitglieder; MO trägt Open, ohne
// Wirkung), die Hierarchie mit Ringen, R (Pflicht), St (Stellen), K0 bis K6, KZ2, KZ3, KN (Schlüssel), OhneKey und die Typen mit
// einem Mitglied `d` (DP Property, DU Property anderen Typs, DN Navigation).
func eModell() model.ServiceModel { return eModellVersion("2.0") }

func eModellVersion(v string) model.ServiceModel {
	var typen []model.EntityType
	var sets []model.EntitySet
	add := func(set string, t model.EntityType) {
		typen = append(typen, t)
		if set != "" {
			sets = append(sets, model.EntitySet{Name: set, EntityType: t.Name})
		}
	}
	sieben := eSieben()
	zp := []model.Property{prop("K", "Edm.Int32", false)}
	for i, ty := range sieben {
		zp = append(zp, prop("P"+eP(i), ty, false))
	}
	for i, ty := range sieben {
		zp = append(zp, prop("Q"+eP(i), ty, true))
	}
	add("Zs", model.EntityType{Name: "Ns.Z", Keys: []string{"K"}, Properties: zp})

	wp := []model.Property{prop("Id", "Edm.Int32", false)}
	for i, n := range eWNamen() {
		wp = append(wp, prop(n, sieben[i], true))
	}
	add("Ws", model.EntityType{Name: "Ns.W", Keys: []string{"Id"}, Properties: wp})

	mp := []model.Property{prop("Id", "Edm.Int32", false), prop("Name", "Edm.String", true), prop("Dbl", "Edm.Double", true),
		prop("Bin", "Edm.Binary", true), prop("Col", "Collection(Edm.String)", true), prop("Kom", "Ns.Komplex", true),
		prop("Dat", "Edm.Date", true), prop("Alt", "Edm.DateTimeOffset(V2)", true), prop("Single", "Edm.Single", true)}
	navs := []model.NavigationProperty{{Name: "Einzel", Target: "Ns.M"}, {Name: "Liste", Target: "Ns.M", Collection: true}}
	add("Ms", model.EntityType{Name: "Ns.M", Keys: []string{"Id"}, Properties: mp, NavigationProperties: navs})
	add("Os", model.EntityType{Name: "Ns.MO", Open: true, Keys: []string{"Id"}, Properties: mp, NavigationProperties: navs})

	idp, namep, extrap := prop("Id", "Edm.Int32", false), prop("Name", "Edm.String", true), prop("Extra", "Edm.String", true)
	add("Wurzeln", model.EntityType{Name: "Ns.Wurzel", Abstract: true, Keys: []string{"Id"}, Properties: []model.Property{idp}})
	add("Mitten", model.EntityType{Name: "Ns.Mitte", BaseType: "Ns.Wurzel", Keys: []string{"Id"}, Properties: []model.Property{idp, namep}})
	add("", model.EntityType{Name: "Ns.Blatt", BaseType: "Ns.Mitte", Keys: []string{"Id"}, Properties: []model.Property{idp, namep, extrap}})
	add("", model.EntityType{Name: "Ns.Blatt2", BaseType: "Ns.Blatt", Keys: []string{"Id"}, Properties: []model.Property{idp, namep, extrap}})
	muss, muss2 := prop("Muss", "Edm.Int32", false), prop("Muss2", "Edm.Int32", false)
	add("", model.EntityType{Name: "Ns.Pflicht", BaseType: "Ns.Mitte", Keys: []string{"Id"}, Properties: []model.Property{idp, namep, muss}})
	add("", model.EntityType{Name: "Ns.Pflicht2", BaseType: "Ns.Pflicht", Keys: []string{"Id"}, Properties: []model.Property{idp, namep, muss, muss2}})
	add("", model.EntityType{Name: "Ns.Abs", BaseType: "Ns.Mitte", Abstract: true, Keys: []string{"Id"}, Properties: []model.Property{idp, namep}})
	add("Fremde", model.EntityType{Name: "Ns.Fremd", Keys: []string{"Id"}, Properties: []model.Property{idp}})
	add("", ringTyp("Ns.R1", "Ns.R1"))
	add("", ringTyp("Ns.R2a", "Ns.R2b"))
	add("", ringTyp("Ns.R2b", "Ns.R2a"))
	add("", ringTyp("Ns.R4a", "Ns.R4b"))
	add("", ringTyp("Ns.R4b", "Ns.R4c"))
	add("", ringTyp("Ns.R4c", "Ns.R4d"))
	add("", ringTyp("Ns.R4d", "Ns.R4a"))
	add("", model.EntityType{Name: "Ns.RingZuMitte", BaseType: "Ns.R2a", Keys: []string{"Id"}, Properties: []model.Property{idp, namep}})

	vp := []model.Property{prop("Id", "Edm.String", false), prop("Dbl", "Edm.Double", true), prop("N1", "Edm.Int32", true)}
	vn := []model.NavigationProperty{{Name: "Nav", Target: "Ns.VB"}}
	add("VB", model.EntityType{Name: "Ns.VB", Keys: []string{"Id"}, Properties: vp, NavigationProperties: vn})
	add("", model.EntityType{Name: "Ns.VD", BaseType: "Ns.VB", Keys: []string{"Id"}, Properties: vp, NavigationProperties: vn})
	add("", model.EntityType{Name: "Ns.VDO", BaseType: "Ns.VB", Open: true, Keys: []string{"Id"}, Properties: vp, NavigationProperties: vn})

	add("Rs", model.EntityType{Name: "Ns.R", Keys: []string{"Id"}, Properties: eRProps()})

	sp := []model.Property{prop("Id", "Edm.String", false), prop("an", "Edm.Int32", true), prop("bn", "Edm.Int32", true),
		prop("ap", "Edm.Int32", false), prop("bp", "Edm.Int32", false), prop("ad", "Edm.Double", true), prop("bd", "Edm.Double", true),
		prop("n1", "Edm.Int32", true), prop("n2", "Edm.Int32", true), prop("n3", "Edm.Int32", true)}
	sn := []model.NavigationProperty{{Name: "av", Target: "Ns.St"}, {Name: "bv", Target: "Ns.St"}}
	add("Sts", model.EntityType{Name: "Ns.St", Keys: []string{"Id"}, Properties: sp, NavigationProperties: sn})

	for i, ty := range sieben {
		add("K"+eP(i), model.EntityType{Name: "Ns.K" + eP(i), Keys: []string{"K"}, Properties: []model.Property{prop("K", ty, false)}})
	}
	add("KZ2", model.EntityType{Name: "Ns.KZ2", Keys: []string{"Region", "Id"}, Properties: []model.Property{prop("Id", "Edm.Int32", false), prop("Region", "Edm.String", false)}})
	add("KZ3", model.EntityType{Name: "Ns.KZ3", Keys: []string{"A", "B", "C"}, Properties: []model.Property{prop("A", "Edm.Int32", false), prop("B", "Edm.String", false), prop("C", "Edm.DateTimeOffset", false)}})
	add("KN", model.EntityType{Name: "Ns.KN", Keys: []string{"A", "B"}, Properties: []model.Property{prop("A", "Edm.Int32", true), prop("B", "Edm.String", true)}})
	add("KD", model.EntityType{Name: "Ns.KD", Keys: []string{"K"}, Properties: []model.Property{prop("K", "Edm.Date", false), prop("X", "Edm.String", true)}})
	add("OhneKey", model.EntityType{Name: "Ns.OhneKey", Properties: []model.Property{prop("X", "Edm.String", true)}})
	add("DP", model.EntityType{Name: "Ns.DP", Keys: []string{"Id"}, Properties: []model.Property{idp, prop("d", "Edm.String", true)}})
	add("DU", model.EntityType{Name: "Ns.DU", Keys: []string{"Id"}, Properties: []model.Property{idp, prop("d", "Edm.Double", true)}})
	add("DN", model.EntityType{Name: "Ns.DN", Keys: []string{"Id"}, Properties: []model.Property{idp}, NavigationProperties: []model.NavigationProperty{{Name: "d", Target: "Ns.DN"}}})
	sets = append(sets, model.EntitySet{Name: "OhneTyp", EntityType: "Ns.Fehlt"})
	return model.NeuesServiceModel(v, []string{"Ns"}, typen, sets, nil)
}

// eRProps sind die Properties des Typs R in der Reihenfolge des Modells: der Schlüssel Id (Nullable wahr), die sieben nicht
// nullbaren R0 bis R6, die sieben nullbaren N0 bis N6 und die drei nicht nullbaren U0 (`Edm.Double`), U1 (`Edm.Binary`) und U2
// (`Edm.Date`, kein Typ von V2), gemischt.
func eRProps() []model.Property {
	ps := []model.Property{prop("Id", "Edm.Int32", true)}
	for i, ty := range eSieben() {
		ps = append(ps, prop("N"+eP(i), ty, true), prop("R"+eP(i), ty, false))
		switch i {
		case 0:
			ps = append(ps, prop("U0", "Edm.Double", false))
		case 2:
			ps = append(ps, prop("U1", "Edm.Binary", false))
		case 4:
			ps = append(ps, prop("U2", "Edm.Date", false))
		}
	}
	return ps
}

const eGUID = "0f8fad5b-d9cb-469f-a165-70867728950e"

// eRErforderlich sind die acht erforderlichen Properties von R in der Reihenfolge des Modells mit einem gültigen Wert.
func eRErforderlich() [][2]string {
	werte := []string{`"x"`, `true`, `7`, `8`, `9.5`, `"` + eGUID + `"`, eDt("0")}
	out := [][2]string{{"Id", "1"}}
	for i := range werte {
		out = append(out, [2]string{"R" + eP(i), werte[i]})
	}
	return out
}

// eRWerte sind die Einträge der erforderlichen Properties von R.
func eRWerte() map[string]model.PropertyWert {
	return map[string]model.PropertyWert{
		"Id": pw("Id", model.ArtInt32, "1"), "R0": pw("R0", model.ArtString, "x"), "R1": pw("R1", model.ArtBoolean, "true"),
		"R2": pw("R2", model.ArtInt32, "7"), "R3": pw("R3", model.ArtInt64, "8"), "R4": pw("R4", model.ArtDecimal, "9.5"),
		"R5": pw("R5", model.ArtGUID, eGUID), "R6": pw("R6", model.ArtDateTimeOffset, "1970-01-01T00:00:00Z"),
	}
}
