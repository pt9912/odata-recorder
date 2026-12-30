package model_test

import (
	"errors"
	"fmt"
	"reflect"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

func pgID(n int) string { return fmt.Sprintf("pgf-%032x", n) }

func pgBindung(d, w, set string) model.PagingBindung {
	return model.PagingBindung{DienstID: d, WorkspaceID: w, Set: set, Fingerabdruck: [32]byte{1, 2, 3}}
}

func pgFolge(b model.PagingBindung, n int) model.PagingFolge {
	return model.PagingFolge{Bindung: b, Kennung: pgID(n), Coverage: model.CoveragePartial, Entities: []model.Entity{
		{Typ: "N.T", Schluessel: "z", Etag: `W/"17"`, Properties: []model.PropertyWert{abS("Name", "a"), {Name: "Zeit", Wert: model.Wert{Art: model.ArtDateTimeOffset, Text: "2020-01-01T00:00:00Z", Versatz: "+01:00"}}}, Uebersprungen: []model.Uebersprungen{{Name: "Fremd", Grund: model.UebersprungTyp}}},
		{Typ: "N.T", Schluessel: "a", Properties: []model.PropertyWert{}, Uebersprungen: nil},
		{Typ: "N.T", Schluessel: "b", Properties: nil, Uebersprungen: []model.Uebersprungen{}},
	}}
}

func pgVeroeffentliche(t *testing.T, p *model.PagingFolgen, f model.PagingFolge, g int) {
	t.Helper()
	if err := p.Veroeffentliche(f, g); err != nil {
		t.Fatalf("Veroeffentliche %s %s: %v", f.Bindung.DienstID, f.Kennung, err)
	}
}

func pgAnnahme(t *testing.T, p *model.PagingFolgen, f model.PagingFolge, pos, g int, da bool) model.PagingSeite {
	t.Helper()
	s, ok, err := p.NehmeAn(f.Bindung, f.Kennung, pos, g)
	if err != nil || ok != da {
		t.Fatalf("NehmeAn %s %s %d/%d: ok=%v Fehler=%v, erwartet %v", f.Bindung.DienstID, f.Kennung, pos, g, ok, err, da)
	}
	if !da && !reflect.DeepEqual(s, model.PagingSeite{}) {
		t.Errorf("Ungültiger Token lieferte %+v", s)
	}
	return s
}

// TestPagingFolgenKopie führt die drei Listenformen und die Positionen der kurzen Folge einschließlich letzter Seite.
func TestPagingFolgenKopie(t *testing.T) {
	var p model.PagingFolgen
	b := pgBindung("d", "w", "S")
	for i, coverage := range model.AlleCoverageStatus() {
		f, want := pgFolge(b, i+1), pgFolge(b, i+1)
		f.Coverage, want.Coverage = coverage, coverage
		pgVeroeffentliche(t, &p, f, 1)
		f.Entities[0].Properties[0].Wert.Text = "eingaenderung"
		f.Entities[0].Uebersprungen[0].Name = "aenderung"
		f.Entities[1].Schluessel = "aenderung"
		for pos := range want.Entities {
			for _, g := range []int{1, 2, 1000} {
				for range 2 {
					s := pgAnnahme(t, &p, want, pos, g, true)
					if s.Anzahl != 3 || s.Coverage != coverage || !reflect.DeepEqual(s.Entities, want.Entities[pos:min(pos+g, 3)]) {
						t.Fatalf("Kopie %s ab %d Umfang %d: %+v", coverage, pos, g, s)
					}
					if len(s.Entities[0].Properties) > 0 {
						s.Entities[0].Properties[0].Wert.Text = "ausgaenderung"
					}
					if len(s.Entities[0].Uebersprungen) > 0 {
						s.Entities[0].Uebersprungen[0].Name = "ausgaenderung"
					}
					s.Entities[0].Typ = "ausgaenderung"
				}
			}
		}
	}
}

// TestPagingFolgenFIFO prüft die gemeinsam gezählten Plätze über Workspaces/Sets und dienstbezogene FIFO-Ordnung.
func TestPagingFolgenFIFO(t *testing.T) {
	var p model.PagingFolgen
	var fs []model.PagingFolge
	for n := 1; n <= 9; n++ {
		b := pgBindung("d", fmt.Sprintf("w%d", n%2), fmt.Sprintf("S%d", n%3))
		fs = append(fs, pgFolge(b, n))
	}
	andere := pgFolge(pgBindung("e", "w1", "S1"), 1)
	pgVeroeffentliche(t, &p, andere, 1)
	for _, f := range fs[:8] {
		pgVeroeffentliche(t, &p, f, 1)
	}
	for _, i := range []int{0, 3} {
		pgAnnahme(t, &p, fs[i], 2, 1, true)
	}
	pgVeroeffentliche(t, &p, fs[8], 1)
	for i, f := range fs {
		pgAnnahme(t, &p, f, 0, 1, i != 0)
	}
	pgAnnahme(t, &p, andere, 0, 1, true)
	if err := p.PruefeKennung("d", fs[0].Kennung); err != nil {
		t.Errorf("Verfallene Kennung: %v", err)
	}
	pgVeroeffentliche(t, &p, fs[0], 1)
	pgAnnahme(t, &p, fs[0], 0, 1, true)
}

// TestPagingFolgenVerfall hält den dienstweiten und prozessweiten Workspace-Verfall einschließlich leerer und fremder Kennung.
func TestPagingFolgenVerfall(t *testing.T) {
	for _, ziel := range []string{"Dienst", "Workspace"} {
		var p model.PagingFolgen
		var fs []model.PagingFolge
		for _, dienst := range []string{"d", "e"} {
			for i := 0; i < 8; i++ {
				ws := "w"
				if i%2 == 1 {
					ws = "x"
				}
				f := pgFolge(pgBindung(dienst, ws, fmt.Sprintf("S%d", i%3)), len(fs)+1)
				fs = append(fs, f)
				pgVeroeffentliche(t, &p, f, 1)
			}
		}
		for _, id := range []string{"", "fremd", "D", "W", "d ", " w"} {
			p.VerwirfDienst(id)
			p.VerwirfWorkspace(id)
			pgAlleAlt(t, &p, fs)
		}
		betroffen := func(f model.PagingFolge) bool {
			return ziel == "Dienst" && f.Bindung.DienstID == "d" || ziel == "Workspace" && f.Bindung.WorkspaceID == "w"
		}
		verwerfen := func() {
			if ziel == "Dienst" {
				p.VerwirfDienst("d")
			} else {
				p.VerwirfWorkspace("w")
			}
		}
		for range 2 {
			verwerfen()
			for _, f := range fs {
				pgAnnahme(t, &p, f, 0, 1, !betroffen(f))
			}
		}
		for _, f := range fs {
			if betroffen(f) {
				if e := p.PruefeKennung(f.Bindung.DienstID, f.Kennung); e != nil {
					t.Fatal(e)
				}
				pgVeroeffentliche(t, &p, f, 1)
			}
		}
		verwerfen()
		for _, f := range fs {
			pgAnnahme(t, &p, f, 0, 1, !betroffen(f))
		}
		// Die verbliebenen Folgen gehen in unveränderter Reihenfolge in den nächsten FIFO-Überlauf ein.
		for _, dienst := range []string{"d", "e"} {
			var rest []model.PagingFolge
			for _, f := range fs {
				if f.Bindung.DienstID == dienst && !betroffen(f) {
					rest = append(rest, f)
				}
			}
			for i := len(rest); i <= 8; i++ {
				f := pgFolge(pgBindung(dienst, "neu", "S"), 100+i)
				pgVeroeffentliche(t, &p, f, 1)
				rest = append(rest, f)
			}
			for i, f := range rest {
				pgAnnahme(t, &p, f, 0, 1, i > 0)
			}
		}
	}
}

func pgFalscheKennungen() []string {
	gut := pgID(17)
	r := []string{"", "pgf-" + strings.Repeat("a", 31), "pgf-" + strings.Repeat("a", 33), "PGF-" + strings.Repeat("a", 32), "svc-" + strings.Repeat("a", 32)}
	for i := range gut {
		for _, c := range []byte{'G', 'g', '/', 0, 255} {
			if c == gut[i] {
				continue
			}
			r = append(r, gut[:i]+string([]byte{c})+gut[i+1:])
		}
	}
	for i := 4; i < len(gut); i++ {
		r = append(r, gut[:i]+"A"+gut[i+1:])
	}
	return r
}

func pgVoll(t *testing.T) (*model.PagingFolgen, []model.PagingFolge) {
	t.Helper()
	p := &model.PagingFolgen{}
	var alt []model.PagingFolge
	for i := 1; i <= 8; i++ {
		f := pgFolge(pgBindung("d", "w", "S"), i)
		pgVeroeffentliche(t, p, f, 1)
		alt = append(alt, f)
	}
	return p, alt
}

func pgAlleAlt(t *testing.T, p *model.PagingFolgen, alt []model.PagingFolge) {
	t.Helper()
	for _, f := range alt {
		pgAnnahme(t, p, f, 0, 1, true)
	}
}

func pgNaechste(t *testing.T, p *model.PagingFolgen, alt []model.PagingFolge) {
	t.Helper()
	neu := pgFolge(pgBindung("d", "w", "S"), 9)
	pgVeroeffentliche(t, p, neu, 1)
	for i, f := range alt {
		pgAnnahme(t, p, f, 0, 1, i != 0)
	}
	pgAnnahme(t, p, neu, 0, 1, true)
}

// TestPagingKennung prüft die reine Kennungsprüfung an leerem und vollem FIFO, einschließlich dienstfremder und verfallener ID.
func TestPagingKennung(t *testing.T) {
	for _, voll := range []bool{false, true} {
		p := &model.PagingFolgen{}
		var alt []model.PagingFolge
		if voll {
			p, alt = pgVoll(t)
		}
		for _, id := range append(pgFalscheKennungen(), pgID(9)) {
			for _, dienst := range []string{"", "d", "e"} {
				gut := id == pgID(9) && dienst != ""
				for range 2 {
					err := p.PruefeKennung(dienst, id)
					if gut && err != nil || !gut && !errors.Is(err, model.ErrUngueltig) {
						t.Errorf("Kennungsprüfung Dienst %q ID %q: %v", dienst, id, err)
					}
				}
				pgAlleAlt(t, p, alt)
			}
		}
		for _, f := range alt {
			if !errors.Is(p.PruefeKennung("d", f.Kennung), model.ErrUngueltig) || p.PruefeKennung("e", f.Kennung) != nil {
				t.Error("Kennungsprüfung unterscheidet den Dienst nicht")
			}
		}
		if voll {
			pgNaechste(t, p, alt)
			if err := p.PruefeKennung("d", alt[0].Kennung); err != nil {
				t.Fatalf("Verfallene Kennung: %v", err)
			}
		} else {
			pgVeroeffentliche(t, p, pgFolge(pgBindung("d", "w", "S"), 9), 1)
		}
	}
}

// TestPagingFolgenPublikation prüft jeden unzulässigen Programmparameter und jedes Paar vor Kopie und FIFO-Verdrängung.
func TestPagingFolgenPublikation(t *testing.T) {
	b := pgBindung("d", "w", "S")
	zuGross := make([]model.Entity, 300001)
	maxInt := int(^uint(0) >> 1)
	fehler := []func(*model.PagingFolge, *int){
		func(f *model.PagingFolge, _ *int) { f.Bindung.DienstID = "" },
		func(f *model.PagingFolge, _ *int) { f.Bindung.WorkspaceID = "" },
		func(f *model.PagingFolge, _ *int) { f.Bindung.Set = "" },
		func(f *model.PagingFolge, _ *int) { f.Kennung = pgID(1) },
		func(f *model.PagingFolge, _ *int) { f.Kennung = "" },
		func(f *model.PagingFolge, _ *int) { f.Entities = nil },
		func(f *model.PagingFolge, _ *int) { f.Entities = []model.Entity{} },
		func(f *model.PagingFolge, _ *int) { f.Entities = []model.Entity{{Schluessel: "eins"}} },
		func(f *model.PagingFolge, _ *int) { f.Entities = zuGross },
		func(f *model.PagingFolge, _ *int) { f.Coverage = "" },
		func(f *model.PagingFolge, _ *int) { f.Coverage = "fremd" },
	}
	for _, g := range []int{-maxInt - 1, -1, 0, 1001, maxInt} {
		fehler = append(fehler, func(_ *model.PagingFolge, p *int) { *p = g })
	}
	pruefe := func(p *model.PagingFolgen, alt []model.PagingFolge, f model.PagingFolge, g int) {
		t.Helper()
		if !errors.Is(p.Veroeffentliche(f, g), model.ErrUngueltig) {
			t.Errorf("Ungültige Veröffentlichung angenommen, G=%d W=%d", g, len(f.Entities))
		}
		pgAlleAlt(t, p, alt)
		pgNaechste(t, p, alt)
	}
	for i, a := range fehler {
		for j := i; j < len(fehler); j++ {
			p, alt := pgVoll(t)
			f, g := pgFolge(b, 9), 1
			a(&f, &g)
			fehler[j](&f, &g)
			pruefe(p, alt, f, g)
		}
	}
	for _, id := range pgFalscheKennungen() {
		p, alt := pgVoll(t)
		f := pgFolge(b, 9)
		f.Kennung = id
		pruefe(p, alt, f, 1)
	}
	for _, c := range model.AlleCoverageStatus() {
		var p model.PagingFolgen
		f := pgFolge(b, 1)
		f.Coverage = c
		pgVeroeffentliche(t, &p, f, 1)
		if s := pgAnnahme(t, &p, f, 0, 1, true); s.Coverage != c {
			t.Errorf("Coverage %v", s.Coverage)
		}
	}
	// Die direkte Formprüfung akzeptiert nichtleere Werte bytegleich, auch den Null-Digest.
	var p model.PagingFolgen
	f := pgFolge(model.PagingBindung{DienstID: " d ", WorkspaceID: "/", Set: "s"}, 9)
	pgVeroeffentliche(t, &p, f, 1)
	pgAnnahme(t, &p, f, 0, 1, true)
}

// TestPagingFolgenAnnahme bildet Programmargumente × Tokenform × Bindung × Position ab; Programmfehler haben Vorrang.
func TestPagingFolgenAnnahme(t *testing.T) {
	p, alt := pgVoll(t)
	pgNaechste(t, p, alt)
	alt = append(alt[1:], pgFolge(pgBindung("d", "w", "S"), 9))
	b := pgBindung("d", "w", "S")
	andere := pgFolge(pgBindung("e", "w", "S"), 2)
	pgVeroeffentliche(t, p, andere, 1)
	alt = append(alt, andere)
	finger := b
	finger.Fingerabdruck[31] = 17
	bindungen := []model.PagingBindung{b, andere.Bindung, pgBindung("d", "x", "S"), pgBindung("d", "w", "T"), finger,
		{WorkspaceID: "w", Set: "S"}, {DienstID: "d", Set: "S"}, {DienstID: "d", WorkspaceID: "w"}}
	ids := append(pgFalscheKennungen(), pgID(1), pgID(2), pgID(9), pgID(99))
	maxInt := int(^uint(0) >> 1)
	for pos := range 32 {
		fremd := b
		fremd.Fingerabdruck[pos] ^= 1
		bindungen = append(bindungen, fremd)
	}
	for maske := 1; maske < 8; maske++ {
		fremd := b
		if maske&1 != 0 {
			fremd.DienstID = ""
		}
		if maske&2 != 0 {
			fremd.WorkspaceID = ""
		}
		if maske&4 != 0 {
			fremd.Set = ""
		}
		bindungen = append(bindungen, fremd)
	}
	bindungen = append(bindungen, []model.PagingBindung{pgBindung("D", "w", "S"), pgBindung("d", "W", "S"), pgBindung("d", "w", "s"), pgBindung("d ", "w", "S"), pgBindung("d", "w ", "S"), pgBindung("d", "w", "S ")}...)
	for _, bindung := range bindungen {
		for _, g := range []int{-maxInt - 1, -1, 0, 1, 2, 1000, 1001, maxInt} {
			programmfehler := bindung.DienstID == "" || bindung.WorkspaceID == "" || bindung.Set == "" || g < 1 || g > 1000
			for _, id := range ids {
				for _, pos := range []int{-maxInt - 1, -1, 0, 1, 2, 3, 4, maxInt} {
					s, ok, err := p.NehmeAn(bindung, id, pos, g)
					var want model.PagingSeite
					if !programmfehler && pos >= 0 && pos < 3 {
						for _, f := range alt {
							if f.Kennung == id && f.Bindung == bindung {
								want = model.PagingSeite{Entities: f.Entities[pos:min(pos+g, 3)], Anzahl: 3, Coverage: f.Coverage}
							}
						}
					}
					if ok != (want.Entities != nil) || !reflect.DeepEqual(s, want) || programmfehler && !errors.Is(err, model.ErrUngueltig) || !programmfehler && err != nil {
						t.Fatalf("Annahme %+v %q Position%d G%d: %v %t %v", bindung, id, pos, g, s, ok, err)
					}
				}
			}
		}
	}
	pgAlleAlt(t, p, alt)
}

func TestPagingFolgenMengengrenzen(t *testing.T) {
	var p model.PagingFolgen
	zuGross := pgFolge(pgBindung("d", "w", "S"), 1)
	zuGross.Entities = slices.Repeat([]model.Entity{{Schluessel: "key"}}, 1002)
	if e := p.Veroeffentliche(zuGross, 1001); !errors.Is(e, model.ErrUngueltig) {
		t.Fatalf("G=1001 bei W=1002: %v", e)
	}

	for _, g := range []int{1, 1000} {
		for _, n := range []int{g - 1, g, g + 1, 299999, 300000, 300001} {
			var p model.PagingFolgen
			f := pgFolge(pgBindung("d", "w", "S"), 1)
			f.Entities = slices.Repeat([]model.Entity{{Schluessel: "key"}}, n)
			err := p.Veroeffentliche(f, g)
			if n > g && n <= 300000 {
				if err != nil {
					t.Fatal(err)
				}
				s := pgAnnahme(t, &p, f, n-1, g, true)
				if s.Anzahl != n || len(s.Entities) != 1 {
					t.Errorf("Grenze %d: %+v", n, s)
				}
			} else if !errors.Is(err, model.ErrUngueltig) {
				t.Fatalf("Grenze %d: %v", n, err)
			}
		}
	}
}

func TestPagingFolgenBindung(t *testing.T) {
	var p model.PagingFolgen
	for i, b := range []model.PagingBindung{{DienstID: " d ", WorkspaceID: "W", Set: "S"}, {DienstID: "d", WorkspaceID: " w ", Set: "S"}, {DienstID: "d", WorkspaceID: "w", Set: " s ", Fingerabdruck: [32]byte{}}} {
		if i == 0 {
			for j := range b.Fingerabdruck {
				b.Fingerabdruck[j] = 255
			}
		}
		f := pgFolge(b, i+1)
		pgVeroeffentliche(t, &p, f, 1)
		pgAnnahme(t, &p, f, 0, 1, true)
		for _, feld := range []string{"Dienst", "Workspace", "Set"} {
			fremd := f
			switch feld {
			case "Dienst":
				fremd.Bindung.DienstID += " "
			case "Workspace":
				fremd.Bindung.WorkspaceID += " "
			case "Set":
				fremd.Bindung.Set += " "
			}
			pgAnnahme(t, &p, fremd, 0, 1, false)
		}
		for pos := range f.Bindung.Fingerabdruck {
			for bit := range 8 {
				fremd := f
				fremd.Bindung.Fingerabdruck[pos] ^= 1 << bit
				s, ok, err := p.NehmeAn(fremd.Bindung, f.Kennung, 0, 1)
				if err != nil || ok || !reflect.DeepEqual(s, model.PagingSeite{}) {
					t.Fatalf("Digestfixture %d Byte %d Bit %d: %+v %t %v", i, pos, bit, s, ok, err)
				}
			}
		}
	}
}

func TestPagingFolgenZustand(t *testing.T) {
	typ := reflect.TypeFor[model.PagingFolgen]()
	if typ.NumField() != 1 || typ.Field(0).Type != reflect.TypeFor[map[string][]model.PagingFolge]() {
		t.Errorf("PagingFolgen Felder %d", typ.NumField())
	}
	fields := map[string]reflect.Type{"Bindung": reflect.TypeFor[model.PagingBindung](), "Kennung": reflect.TypeFor[string](), "Entities": reflect.TypeFor[[]model.Entity](), "Coverage": reflect.TypeFor[model.CoverageStatus]()}
	typ = reflect.TypeFor[model.PagingFolge]()
	if typ.NumField() != len(fields) {
		t.Errorf("Folgenfelder %d", typ.NumField())
	}
	for i := range typ.NumField() {
		f := typ.Field(i)
		if fields[f.Name] != f.Type {
			t.Errorf("Folgenfeld %s %s", f.Name, f.Type)
		}
	}
}

func TestPagingKennungsalphabet(t *testing.T) {
	for pos := 4; pos < 36; pos++ {
		for _, c := range []byte("0123456789abcdef") {
			b := []byte(pgID(1))
			b[pos] = c
			id := string(b)
			var p model.PagingFolgen
			f := pgFolge(pgBindung("d", "w", "S"), 1)
			f.Kennung = id
			if e := p.PruefeKennung("d", id); e != nil {
				t.Fatalf("Gültige Kennung Stelle %d Zeichen %c: %v", pos, c, e)
			}
			pgVeroeffentliche(t, &p, f, 1)
			pgAnnahme(t, &p, f, 0, 1, true)
		}
	}
}

// TestPagingKennungsbytes führt alle Bytewerte an jeder Stelle der Kennungsform.
func TestPagingKennungsbytes(t *testing.T) {
	b := pgBindung("d", "w", "S")
	basis := pgID(17)
	for pos := range len(basis) {
		for c := range 256 {
			id := []byte(basis)
			id[pos] = byte(c)
			gut := pos < 4 && id[pos] == basis[pos] || pos >= 4 && strings.ContainsRune("0123456789abcdef", rune(c))
			f := pgFolge(b, 17)
			f.Kennung = string(id)
			for _, voll := range []bool{false, true} {
				p := &model.PagingFolgen{}
				var alt []model.PagingFolge
				if voll {
					p, alt = pgVoll(t)
				}
				belegt := slices.ContainsFunc(alt, func(a model.PagingFolge) bool { return a.Kennung == f.Kennung })
				want := gut && !belegt
				for range 2 {
					err := p.PruefeKennung(b.DienstID, f.Kennung)
					if want && err != nil || !want && !errors.Is(err, model.ErrUngueltig) {
						t.Fatalf("Kennungsbyte Stelle %d Byte %02x: %v", pos, c, err)
					}
				}
				if want {
					pgVeroeffentliche(t, p, f, 1)
					pgAnnahme(t, p, f, 1, 1, true)
					for i, a := range alt {
						pgAnnahme(t, p, a, 0, 1, i != 0)
					}
				} else {
					if err := p.Veroeffentliche(f, 1); !errors.Is(err, model.ErrUngueltig) {
						t.Fatalf("Publikationsbyte Stelle %d Byte %02x: %v", pos, c, err)
					}
					pgAnnahme(t, p, f, 1, 1, belegt)
					pgAlleAlt(t, p, alt)
					if voll {
						pgNaechste(t, p, alt)
					}
				}
			}
		}
	}
}

// TestPagingCoverageRohform prüft alle einzelnen Byte-Edits jedes gültigen Status.
func TestPagingCoverageRohform(t *testing.T) {
	f := pgFolge(pgBindung("d", "w", "S"), 9)
	pruefe := func(wert string) {
		t.Helper()
		p, alt := pgVoll(t)
		f.Coverage = model.CoverageStatus(wert)
		if err := p.Veroeffentliche(f, 1); !errors.Is(err, model.ErrUngueltig) {
			t.Fatalf("Coverage-Rohwert %q: %v", wert, err)
		}
		pgAlleAlt(t, p, alt)
		pgNaechste(t, p, alt)
	}
	for _, status := range []string{"complete", "partial", "unknown"} {
		for pos := range len(status) + 1 {
			for c := range 256 {
				zeichen := string([]byte{byte(c)})
				pruefe(status[:pos] + zeichen + status[pos:])
				if pos < len(status) && byte(c) != status[pos] {
					pruefe(status[:pos] + zeichen + status[pos+1:])
				}
			}
			if pos < len(status) {
				pruefe(status[:pos] + status[pos+1:])
			}
		}
	}
}

func pgKopieFixture(pos, n, form int) []model.Entity {
	es := make([]model.Entity, n)
	for i := range es {
		e := model.Entity{Typ: "N.T", Schluessel: strconv.Itoa(pos + i), Etag: `W/"17"`}
		switch form {
		case 0:
			e.Properties = []model.PropertyWert{abS("Name", "a"), {Name: "Zeit", Wert: model.Wert{Art: model.ArtDateTimeOffset, Text: "2020-01-01T00:00:00Z", Versatz: "+01:00"}}}
			e.Uebersprungen = []model.Uebersprungen{{Name: "Fremd", Grund: model.UebersprungTyp}, {Name: "Navigation", Grund: model.UebersprungNavigation}}
		case 1:
			e.Properties = []model.PropertyWert{}
			e.Uebersprungen = []model.Uebersprungen{}
		}
		es[i] = e
	}
	return es
}

func pgAendereKopie(es []model.Entity) {
	for i := range es {
		e := &es[i]
		e.Typ, e.Schluessel, e.Etag = "fremd.T", "neu", "neu"
		for j := range e.Properties {
			e.Properties[j] = model.PropertyWert{Name: "neu", Wert: model.Wert{Art: model.ArtGUID, Text: "neu", Versatz: "-02:00"}}
		}
		for j := range e.Uebersprungen {
			e.Uebersprungen[j] = model.Uebersprungen{Name: "neu", Grund: model.UebersprungOffen}
		}
	}
}

// TestPagingFolgenKopierpositionen führt alle W- und Seitenpositionen der maximalen Folge.
func TestPagingFolgenKopierpositionen(t *testing.T) {
	for form := range 3 {
		var p model.PagingFolgen
		f := pgFolge(pgBindung("d", "w", "S"), 1)
		f.Entities = pgKopieFixture(0, model.MaxPagingEntities, form)
		pgVeroeffentliche(t, &p, f, 1000)
		pgAendereKopie(f.Entities)
		for pos := 0; pos < model.MaxPagingEntities; pos += 1000 {
			want := pgKopieFixture(pos, 1000, form)
			for range 2 {
				s := pgAnnahme(t, &p, f, pos, 1000, true)
				if !reflect.DeepEqual(s.Entities, want) || s.Anzahl != model.MaxPagingEntities || s.Coverage != f.Coverage {
					t.Fatalf("Kopiergrenze W ab %d Form %d", pos, form)
				}
				pgAendereKopie(s.Entities)
			}
		}
	}
}

// TestPagingLeereKapazitaeten führt nil, leere Listen und alle positiven Kapazitäten bis 17 kreuzweise;
// die maximale Folge trägt an jeder W-Position beide Listen mit einem beschreibbaren Element hinter Länge null.
func TestPagingLeereKapazitaeten(t *testing.T) {
	for propKap := -1; propKap <= 17; propKap++ {
		for skipKap := -1; skipKap <= 17; skipKap++ {
			for _, g := range []int{1, 2, 1000} {
				pgLeereKapazitaeten(t, g+2, g, propKap, skipKap)
			}
		}
	}
	pgLeereKapazitaeten(t, model.MaxPagingEntities, 1000, 1, 1)
}

func pgLeereKapazitaeten(t *testing.T, n, g, propKap, skipKap int) {
	t.Helper()
	var p model.PagingFolgen
	f := pgFolge(pgBindung("d", "w", "S"), 1)
	f.Entities = make([]model.Entity, n)
	for i := range f.Entities {
		e := &f.Entities[i]
		e.Schluessel = strconv.Itoa(i)
		if propKap >= 0 {
			e.Properties = make([]model.PropertyWert, 0, propKap)
		}
		if skipKap >= 0 {
			e.Uebersprungen = make([]model.Uebersprungen, 0, skipKap)
		}
		if propKap > 0 {
			e.Properties[:1][0].Name = "EingabeProp"
		}
		if skipKap > 0 {
			e.Uebersprungen[:1][0].Name = "EingabeSkip"
		}
	}
	pgVeroeffentliche(t, &p, f, g)
	// Die gespeicherte Liste braucht schon vor dem ersten Seitenabruf eigene beschreibbare Elemente.
	gehalten := reflect.ValueOf(&p).Elem().FieldByName("jeDienst").MapIndex(reflect.ValueOf(f.Bindung.DienstID)).Index(0).FieldByName("Entities")
	var besitz map[uintptr]struct{}
	eingabeReferenzen := func() {
		if besitz != nil {
			return
		}
		besitz = map[uintptr]struct{}{}
		for _, e := range f.Entities {
			for _, v := range []reflect.Value{reflect.ValueOf(e.Properties), reflect.ValueOf(e.Uebersprungen)} {
				if pgSchreibalias(v, nil, besitz) {
					t.Fatal("Eingabefixtures teilen Kapazität")
				}
			}
		}
	}
	for i := range f.Entities {
		for _, feld := range []string{"Properties", "Uebersprungen"} {
			v := gehalten.Index(i).FieldByName(feld)
			if v.Cap() > 0 {
				eingabeReferenzen()
				if pgSchreibalias(v, nil, besitz) {
					t.Fatalf("Publikationsalias W=%d, G=%d, Position=%d, Kapazitaeten %d/%d, %s", n, g, i, propKap, skipKap, feld)
				}
			}
		}
	}
	// Alle Seitenausgaben besitzen eigene schreibbare Elemente, auch bei verschiedenen Startpositionen.
	seitenBesitz := map[uintptr]struct{}{}
	var ausgabeReferenzen []reflect.Value
	pruefeReferenz := func(v reflect.Value, pos, leseg int) {
		ausgabeReferenzen = append(ausgabeReferenzen, v)
		eingabeReferenzen()
		if pgSchreibalias(v, besitz, seitenBesitz) {
			t.Fatalf("Ausgabereferenz W=%d, G=%d, Position=%d, Kapazitaeten %d/%d", n, leseg, pos, propKap, skipKap)
		}
	}
	pruefeSeitenBesitz := func(s model.PagingSeite, pos, leseg int) {
		for i, e := range s.Entities {
			if cap(e.Properties) > 0 {
				pruefeReferenz(reflect.ValueOf(e.Properties), pos+i, leseg)
			}
			if cap(e.Uebersprungen) > 0 {
				pruefeReferenz(reflect.ValueOf(e.Uebersprungen), pos+i, leseg)
			}
		}
	}
	schritt := g
	if g == 2 {
		schritt = 1
	}
	for pos := 0; pos < n; pos += schritt {
		a := pgAnnahme(t, &p, f, pos, g, true)
		b := pgAnnahme(t, &p, f, pos, g, true)
		if len(a.Entities) != min(g, n-pos) || len(b.Entities) != len(a.Entities) || a.Anzahl != n || b.Anzahl != n || a.Coverage != f.Coverage || b.Coverage != f.Coverage {
			t.Fatalf("Seitenumfang W=%d G=%d Position=%d", n, g, pos)
		}
		pruefeSeitenBesitz(a, pos, g)
		pruefeSeitenBesitz(b, pos, g)
		for i := range a.Entities {
			x, y, input := &a.Entities[i], &b.Entities[i], f.Entities[pos+i]
			if !reflect.DeepEqual(*x, input) || !reflect.DeepEqual(*y, input) {
				t.Fatalf("Leere Listenform an Position %d, Kapazitaeten %d/%d", pos+i, propKap, skipKap)
			}
			x.Properties = append(x.Properties, model.PropertyWert{Name: "AusgabeA"})
			x.Uebersprungen = append(x.Uebersprungen, model.Uebersprungen{Name: "AusgabeA"})
			y.Properties = append(y.Properties, model.PropertyWert{Name: "AusgabeB"})
			y.Uebersprungen = append(y.Uebersprungen, model.Uebersprungen{Name: "AusgabeB"})
			if x.Properties[0].Name != "AusgabeA" || x.Uebersprungen[0].Name != "AusgabeA" || y.Properties[0].Name != "AusgabeB" || y.Uebersprungen[0].Name != "AusgabeB" || propKap > 0 && input.Properties[:1][0].Name != "EingabeProp" || skipKap > 0 && input.Uebersprungen[:1][0].Name != "EingabeSkip" {
				t.Fatalf("Ausgabealias W=%d, G=%d, Position=%d, Kapazitaeten %d/%d", n, g, pos+i, propKap, skipKap)
			}
		}
	}
	// Beide Abrufrichtungen und überlappende Fenster nutzen dasselbe Besitzinventar.
	// Die vollständige Wert- und Append-Probe oben umfasst schon jedes Element der W-Liste.
	pruefeStart := func(pos, leseg int) {
		s := pgAnnahme(t, &p, f, pos, leseg, true)
		if len(s.Entities) != min(leseg, n-pos) || s.Anzahl != n || s.Coverage != f.Coverage {
			t.Fatalf("Seitenumfang W=%d G=%d Position=%d", n, leseg, pos)
		}
		pruefeSeitenBesitz(s, pos, leseg)
	}
	for pos := ((n - 1) / schritt) * schritt; pos >= 0; pos -= schritt {
		pruefeStart(pos, g)
	}
	leseg := 0
	if n == model.MaxPagingEntities {
		leseg = 1
	}
	if g == 1000 && n == g+2 && propKap == 1 && skipKap == 1 {
		leseg = g
	}
	if leseg > 0 {
		for pos := 0; pos < n; pos++ {
			pruefeStart(pos, leseg)
		}
		for pos := n - 1; pos >= 0; pos-- {
			pruefeStart(pos, leseg)
		}
		if leseg != g {
			for pos := 0; pos < n; pos += schritt {
				pruefeStart(pos, g)
			}
		}
	}

	// Nur die Ausgaben mit tatsächlich beschreibbarer Kapazität bleiben bis zum letzten Fenster erreichbar.
	runtime.KeepAlive(ausgabeReferenzen)
}

// pgSchreibalias betrachtet alle schreibbaren Elementadressen, auch eines verschobenen Teilslices.
// Die Slices bleiben während des Vergleichs erreichbar; die Adressen werden nur verglichen, nie dereferenziert.
func pgSchreibalias(v reflect.Value, gehalten, neu map[uintptr]struct{}) bool {
	if v.Cap() == 0 {
		return false
	}
	start, schritt := v.Pointer(), v.Type().Elem().Size()
	for i := range v.Cap() {
		adresse := start + uintptr(i)*schritt
		if _, da := gehalten[adresse]; da {
			return true
		}
		if _, da := neu[adresse]; da {
			return true
		}
		neu[adresse] = struct{}{}
	}
	return false
}

func TestPagingStrukturelleErweiterungen(t *testing.T) {
	var p model.PagingFolgen
	b := pgBindung("d", "w", "S")
	f := pgFolge(b, 1)
	for i := range f.Entities {
		zyklus := []model.Erweiterung{{Name: "Selbst", Set: "S", Entities: []model.Entity{f.Entities[i]}}}
		zyklus[0].Entities[0].Erweiterungen = zyklus
		for _, liste := range [][]model.Erweiterung{
			{{Name: "Partner", Set: "S", Entities: []model.Entity{f.Entities[i]}}},
			{{Name: "Fremd", Set: "X"}},
			zyklus,
		} {
			f.Entities[i].Erweiterungen = liste
			if err := p.Veroeffentliche(f, 1); !errors.Is(err, model.ErrUngueltig) {
				t.Fatalf("Position %d: %v", i, err)
			}
		}
		f.Entities[i].Erweiterungen = make([]model.Erweiterung, 0, 1)
	}
	pgVeroeffentliche(t, &p, f, 1)
	for i, e := range model.KopierePagingEntities(f.Entities) {
		if cap(e.Erweiterungen) != 0 {
			t.Errorf("Position %d: beschreibbarer Erweiterungsspeicher", i)
		}
		f.Entities[i].Erweiterungen = append(f.Entities[i].Erweiterungen, model.Erweiterung{Name: "Eingabe"})
		seite := pgAnnahme(t, &p, f, i, 1, true)
		if cap(seite.Entities[0].Erweiterungen) != 0 {
			t.Errorf("Position %d: Seite teilt Erweiterungsspeicher", i)
		}
		seite.Entities[0].Erweiterungen = append(seite.Entities[0].Erweiterungen, model.Erweiterung{Name: "Ausgabe"})
		if len(pgAnnahme(t, &p, f, i, 1, true).Entities[0].Erweiterungen) != 0 {
			t.Errorf("Position %d: Folge nach Seitenmutation", i)
		}
	}
}

func TestPagingErweiterungenAtomar(t *testing.T) {
	b := pgBindung("d", "w", "S")
	for i := range pgFolge(b, 9).Entities {
		var p model.PagingFolgen
		for n := 1; n <= 8; n++ {
			pgVeroeffentliche(t, &p, pgFolge(b, n), 1)
		}
		neunte := pgFolge(b, 9)
		neunte.Entities[i].Erweiterungen = []model.Erweiterung{{Name: "Unzulaessig"}}
		if err := p.Veroeffentliche(neunte, 1); !errors.Is(err, model.ErrUngueltig) {
			t.Fatalf("Position %d: %v", i, err)
		}
		pgAnnahme(t, &p, neunte, 1, 1, false)
		for n := 1; n <= 8; n++ {
			f := pgFolge(b, n)
			seite := pgAnnahme(t, &p, f, 1, 1, true)
			if !reflect.DeepEqual(seite.Entities, f.Entities[1:2]) {
				t.Fatalf("Position %d, Folge %d verändert", i, n)
			}
		}
		pgVeroeffentliche(t, &p, pgFolge(b, 9), 1)
		pgAnnahme(t, &p, pgFolge(b, 1), 1, 1, false)
		pgAnnahme(t, &p, pgFolge(b, 2), 1, 1, true)
	}
}
