package bootstrap_test

import (
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"reflect"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/pt9912/odata-recorder/src/bootstrap"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/support"
)

func pagingRoot(t *testing.T) support.PagingKoordination {
	t.Helper()
	v, h := versionBau(t, modusMock, []string{"2.0", "4.0"}, false)
	p := v.workspace.Paging
	if p == nil || p != v.mock[0].Paging || any(v.mock[0].PagingIDs) != any(bootstrap.IDsVon(h)) {
		t.Fatal("Paging-Port nicht gemeinsam")
	}
	return p
}

func pagingRootFolge(i int) model.PagingFolge {
	return model.PagingFolge{Bindung: model.PagingBindung{DienstID: "s0", WorkspaceID: "ws", Set: "Products"}, Kennung: fmt.Sprintf("pgf-%032x", i), Entities: []model.Entity{{Schluessel: "1"}, {Schluessel: "2"}}, Coverage: model.CoverageComplete}
}

func TestPagingRootGetrennteBuilds(t *testing.T) {
	p, q := pagingRoot(t), pagingRoot(t)
	if p == q {
		t.Fatal("Builds teilen Koordination")
	}
	f := pagingRootFolge(1)
	ctx := context.Background()
	if e := p.Mit(ctx, func(b *model.PagingFolgen) error { return b.Veroeffentliche(f, 1) }); e != nil {
		t.Fatal(e)
	}
	for i, k := range []support.PagingKoordination{p, q} {
		if e := k.Mit(ctx, func(b *model.PagingFolgen) error {
			s, ok, e := b.NehmeAn(f.Bindung, f.Kennung, 1, 1)
			if e != nil || ok != (i == 0) || i == 1 && !reflect.DeepEqual(s, model.PagingSeite{}) {
				t.Errorf("Build %d: %+v %t %v", i, s, ok, e)
			}
			return e
		}); e != nil {
			t.Fatal(e)
		}
	}
}

type pagingKontextMethoden interface {
	Deadline() (time.Time, bool)
	Done() <-chan struct{}
	Err() error
	Value(key any) any
}

type pagingWarteKontext struct {
	pagingKontextMethoden
	wartet chan struct{}
	einmal sync.Once
}

func (c *pagingWarteKontext) Done() <-chan struct{} {
	c.einmal.Do(func() { close(c.wartet) })
	return c.pagingKontextMethoden.Done()
}

func (c *pagingWarteKontext) Err() error {
	c.einmal.Do(func() { close(c.wartet) })
	return c.pagingKontextMethoden.Err()
}

type pagingAbbruchBeimEintritt struct {
	pagingKontextMethoden
	pruefungen atomic.Int32
	abbrechen  context.CancelFunc
}

func (c *pagingAbbruchBeimEintritt) Err() error {
	if c.pruefungen.Add(1) >= 2 {
		c.abbrechen()
	}
	return c.pagingKontextMethoden.Err()
}

func TestPagingRootMit(t *testing.T) {
	p := pagingRoot(t)
	ctx := context.Background()
	errProbe := errors.New("Callback")
	var kein context.Context
	if e := p.Mit(kein, func(*model.PagingFolgen) error { return nil }); !errors.Is(e, model.ErrUngueltig) {
		t.Fatal(e)
	}
	if e := p.Mit(ctx, nil); !errors.Is(e, model.ErrUngueltig) {
		t.Fatal(e)
	}
	grenzCtx, abbruchGrenze := context.WithCancel(ctx)
	defer abbruchGrenze()
	grenze := &pagingAbbruchBeimEintritt{pagingKontextMethoden: grenzCtx, abbrechen: abbruchGrenze}
	if e := p.Mit(grenze, func(*model.PagingFolgen) error { t.Error("Callback nach Abbruch am Erwerb"); return nil }); e != context.Canceled {
		t.Errorf("Kontext vor Callback: %v", e)
	}
	abbruch, cancel := context.WithCancel(ctx)
	cancel()
	if e := p.Mit(abbruch, func(*model.PagingFolgen) error { t.Error("Callback nach Abbruch"); return nil }); e != context.Canceled {
		t.Fatal(e)
	}
	gehalten, los := make(chan struct{}), make(chan struct{})
	erste := make(chan error, 1)
	go func() {
		erste <- p.Mit(ctx, func(*model.PagingFolgen) error { close(gehalten); <-los; return errProbe })
	}()
	<-gehalten
	wartend, ab := context.WithCancel(ctx)
	wc := &pagingWarteKontext{pagingKontextMethoden: wartend, wartet: make(chan struct{})}
	zweite := make(chan error, 1)
	unerwartet := make(chan struct{})
	go func() {
		zweite <- p.Mit(wc, func(*model.PagingFolgen) error { close(unerwartet); return errors.New("Callback beim Warten") })
	}()
	select {
	case <-wc.wartet:
	case <-unerwartet:
		t.Error("Callback vor Freigabe")
	}
	ab()
	zweiteFertig := false
	select {
	case e := <-zweite:
		zweiteFertig = true
		if e != context.Canceled {
			t.Errorf("Warteabbruch %v", e)
		}
	case <-time.After(2 * time.Second):
		t.Error("Beendeter wartender Kontext kehrt erst nach Freigabe des ersten Callbacks zurück")
	}
	close(los)
	if !zweiteFertig {
		<-zweite
	}
	if e := <-erste; e != errProbe {
		t.Errorf("Callbackfehler %v", e)
	}
	f := pagingRootFolge(1)
	innenBasis, freigabe := context.WithTimeout(ctx, 2*time.Second)
	defer freigabe()
	innen, ende := context.WithCancel(innenBasis)
	if e := p.Mit(innen, func(b *model.PagingFolgen) error { ende(); return b.Veroeffentliche(f, 1) }); e != nil {
		t.Fatalf("Bestätigter Callback: %v", e)
	}
	marker := &struct{ n int }{1}
	func() {
		defer func() {
			if recover() != marker {
				t.Error("Callbackpanik verändert")
			}
		}()
		panikCtx, beendePanik := context.WithTimeout(ctx, 2*time.Second)
		defer beendePanik()
		if e := p.Mit(panikCtx, func(*model.PagingFolgen) error { panic(marker) }); e != nil {
			t.Error(e)
		}
	}()
	nachPanik, freigabePanik := context.WithTimeout(ctx, 2*time.Second)
	defer freigabePanik()
	if e := p.Mit(nachPanik, func(b *model.PagingFolgen) error {
		s, ok, e := b.NehmeAn(f.Bindung, f.Kennung, 1, 1)
		if !ok || s.Anzahl != 2 {
			t.Error("Callback rückgängig")
		}
		return e
	}); e != nil {
		t.Fatal(e)
	}
}

func TestPagingRootParallel(t *testing.T) {
	p := pagingRoot(t)
	start := make(chan struct{})
	var wg sync.WaitGroup
	folge := make([]int, 0, 16)
	var protMu sync.Mutex
	for i := 1; i <= 16; i++ {
		wg.Go(func() {
			<-start
			f := pagingRootFolge(i)
			if e := p.Mit(context.Background(), func(b *model.PagingFolgen) error {
				protMu.Lock()
				folge = append(folge, i)
				protMu.Unlock()
				return b.Veroeffentliche(f, 1)
			}); e != nil {
				t.Error(e)
			}
		})
	}
	close(start)
	wg.Wait()
	if e := p.Mit(context.Background(), func(b *model.PagingFolgen) error {
		if len(folge) != 16 {
			t.Fatalf("Publikationsordnung %v", folge)
		}
		for pos, i := range folge {
			f := pagingRootFolge(i)
			_, ok, e := b.NehmeAn(f.Bindung, f.Kennung, 1, 1)
			if e != nil || ok != (pos >= 8) {
				t.Errorf("FIFO Position %d: %t %v", pos, ok, e)
			}
		}
		return nil
	}); e != nil {
		t.Error(e)
	}
}

func TestPagingRootModi(t *testing.T) {
	for _, b := range alleBelegungen() {
		for _, modus := range versionModi(b) {
			v, h := versionBau(t, modus, b, false)
			aktiv := modus == modusMock && mitV2(b)
			if (v.workspace.Paging != nil) != aktiv {
				t.Errorf("Modus %s Versionen %v: Paging %v", modus, b, v.workspace.Paging)
			}
			if len(v.mock) > 0 {
				for i, d := range v.mock[0].Dienste {
					if d.SnapshotBlaettern != (aktiv && b[i] == "2.0") {
						t.Errorf("Fähigkeit Modus %s Dienst %d: %t", modus, i, d.SnapshotBlaettern)
					}
				}
				if v.mock[0].Paging != v.workspace.Paging || (v.mock[0].PagingIDs != nil) != aktiv || aktiv && any(v.mock[0].PagingIDs) != any(bootstrap.IDsVon(h)) {
					t.Errorf("Modus %s gemeinsame Bindung", modus)
				}
			}
		}
	}
}

func TestPagingRootZustand(t *testing.T) {
	f, e := parser.ParseFile(token.NewFileSet(), "paging_koordination.go", nil, 0)
	if e != nil {
		t.Fatal(e)
	}
	for _, imp := range f.Imports {
		p, e := strconv.Unquote(imp.Path.Value)
		if e != nil {
			t.Fatal(e)
		}
		switch p {
		case "context", "github.com/pt9912/odata-recorder/src/hexagon/model", "github.com/pt9912/odata-recorder/src/hexagon/ports/support":
		default:
			t.Errorf("Koordination importiert %s", p)
		}
	}
	for _, decl := range f.Decls {
		if x, ok := decl.(*ast.GenDecl); ok && x.Tok == token.VAR {
			t.Error("Koordination trägt Paketvariable")
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		if _, ok := n.(*ast.GoStmt); ok {
			t.Error("Koordination startet Goroutine")
		}
		return true
	})

	konstruktoren := map[string]int{}
	for _, datei := range quellDateien(t) {
		f, e := parser.ParseFile(token.NewFileSet(), datei, nil, 0)
		if e != nil {
			t.Fatal(e)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			x, ok := sel.X.(*ast.Ident)
			if ok && x.Name == "clock" && (sel.Sel.Name == "NewZufallsIDs" || sel.Sel.Name == "ZufallsIDs") {
				konstruktoren[datei+"/"+sel.Sel.Name]++
			}
			return true
		})
	}
	if !reflect.DeepEqual(konstruktoren, map[string]int{"wurzel.go/NewZufallsIDs": 1}) {
		t.Errorf("Generatorstellen %v", konstruktoren)
	}
}

func TestPagingRootMitWirkung(t *testing.T) {
	for _, verfall := range []bool{false, true} {
		for _, panik := range []bool{false, true} {
			p := pagingRoot(t)
			ctx := context.Background()
			f := pagingRootFolge(1)
			marker := errors.New("Callbackgrenze")
			if verfall {
				if e := p.Mit(ctx, func(b *model.PagingFolgen) error { return b.Veroeffentliche(f, 1) }); e != nil {
					t.Fatal(e)
				}
			}
			callback := func(b *model.PagingFolgen) error {
				if verfall {
					b.VerwirfDienst(f.Bindung.DienstID)
				} else {
					if e := b.Veroeffentliche(f, 1); e != nil {
						return e
					}
				}
				if panik {
					panic(marker)
				}
				return marker
			}
			if panik {
				func() {
					defer func() {
						if recover() != marker {
							t.Error("Callback-Panik verändert")
						}
					}()
					if e := p.Mit(ctx, callback); e != nil {
						t.Errorf("Callback-Panik als Fehler %v", e)
					}
				}()
			} else if e := p.Mit(ctx, callback); e != marker {
				t.Errorf("Callback-Fehler verändert %v", e)
			}
			begrenzt, ende := context.WithTimeout(ctx, 2*time.Second)
			e := p.Mit(begrenzt, func(b *model.PagingFolgen) error {
				_, ok, e := b.NehmeAn(f.Bindung, f.Kennung, 1, 1)
				if e != nil || ok == verfall {
					t.Errorf("Bestätigte Callbackwirkung Verfall %t Panik %t: %t %v", verfall, panik, ok, e)
				}
				return e
			})
			ende()
			if e != nil {
				t.Fatal(e)
			}
		}
	}
}
