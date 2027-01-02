package workspace_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/inbound"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/support"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/support/supporttest"
	"github.com/pt9912/odata-recorder/src/hexagon/services/workspace"
)

func pagingWelt(t *testing.T, op string, veraendert bool) (*welt, *supporttest.PagingKoordination) {
	var w *welt
	if op == "Restore" {
		w = restoreWelt(t)
	} else {
		w = resetWelt(t, 3, veraendert)
	}
	return w, bindePaging(w)
}

func bindePaging(w *welt) *supporttest.PagingKoordination {
	p := supporttest.NewPagingKoordination()
	p.Vor = func(ctx context.Context) error { return w.p.beginn("Paging.Mit", ctx) }
	w.konfig.Paging = p
	v, e := workspace.New(w.konfig)
	if e != nil {
		w.t.Fatal(e)
	}
	w.v = v
	return p
}

func pagingVerwaltung(ctx context.Context, w *welt, op string) error {
	switch op {
	case "Reset":
		_, e := w.v.Reset(ctx, "ws-1")
		return e
	case "Restore":
		_, e := w.v.Restore(ctx, "ws-1", "snp-1")
		return e
	case "Delete":
		_, e := w.v.Delete(ctx, "ws-1")
		return e
	}
	panic(op)
}

func pagingFolgenFixture(t *testing.T, p *supporttest.PagingKoordination) []model.PagingFolge {
	t.Helper()
	var folgen []model.PagingFolge
	for i := range 8 {
		dienst := "svc"
		if i >= 4 {
			dienst = "fremd"
		}
		ws := fmt.Sprintf("ws-%d", i%2+1)
		set := fmt.Sprintf("Set%d", i/2%2)
		folgen = append(folgen, model.PagingFolge{Bindung: model.PagingBindung{DienstID: dienst, WorkspaceID: ws, Set: set}, Kennung: fmt.Sprintf("pgf-%032x", i+1), Entities: []model.Entity{{Schluessel: "a"}, {Schluessel: "b"}}, Coverage: model.CoverageComplete})
	}
	if e := p.Mit(context.Background(), func(bestand *model.PagingFolgen) error {
		for _, f := range folgen {
			if e := bestand.Veroeffentliche(f, 1); e != nil {
				return e
			}
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	return folgen
}

func pruefePagingFolgen(t *testing.T, p *supporttest.PagingKoordination, folgen []model.PagingFolge, want func(model.PagingFolge) bool) {
	t.Helper()
	if e := p.Mit(context.Background(), func(bestand *model.PagingFolgen) error {
		for _, f := range folgen {
			s, ok, e := bestand.NehmeAn(f.Bindung, f.Kennung, 1, 1)
			if e != nil || ok != want(f) || ok && (s.Anzahl != 2 || len(s.Entities) != 1 || s.Entities[0].Schluessel != "b") {
				t.Errorf("Folge %s %s/%s/%s angenommen %t, %v, erwartet %t", f.Kennung, f.Bindung.DienstID, f.Bindung.WorkspaceID, f.Bindung.Set, ok, e, want(f))
			}
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
}

func TestPagingVerwaltungsverfall(t *testing.T) {
	for _, op := range []string{"Reset", "Restore", "Delete"} {
		for _, veraendert := range []bool{false, true} {
			for _, fehler := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s_%t_%t", op, veraendert, fehler), func(t *testing.T) {
					w, p := pagingWelt(t, op, veraendert)
					if op != "Reset" {
						w.vorbelegen("ws-2", 1)
					}
					folgen := pagingFolgenFixture(t, p)
					vorher := w.st.stand()
					ctx := neuerKontext(context.Background())
					w.p.leeren()
					fallPort := "tx Workspaces.Advance"
					if op == "Delete" {
						fallPort = "Workspaces.Delete"
					}
					if fehler {
						w.p.setzeFehler(fallPort, errPlatte)
					}
					err := pagingVerwaltung(ctx, w, op)
					if (err != nil) != fehler {
						t.Fatalf("Verwaltung %s: %v", op, err)
					}
					ops := w.p.ops()
					if len(ops) == 0 || ops[0] != "Paging.Mit" || w.p.anzahl("Paging.Mit") != 1 || w.p.von("Paging.Mit")[0].ctx != ctx {
						t.Errorf("S21 %v", ops)
					}
					if op == "Delete" && (w.p.anzahl("Workspaces.Get") != 0 || w.p.anzahl("Workspaces.GetMitInstanz") != 0) {
						t.Errorf("Delete las Workspace %v", ops)
					}
					want := func(f model.PagingFolge) bool {
						if fehler {
							return true
						}
						if op == "Delete" {
							return f.Bindung.WorkspaceID != "ws-1"
						}
						return f.Bindung.DienstID != "svc"
					}
					pruefePagingFolgen(t, p, folgen, want)
					nachher := w.st.stand()
					if fehler {
						if !zustaendeGleich(vorher, nachher) {
							t.Errorf("Fehler veränderte Zustand")
						}
						return
					}
					if op == "Delete" {
						if _, da := nachher.ws["ws-1"]; da {
							t.Error("Workspace bleibt")
						}
						return
					}
					if nachher.ws["ws-1"].Revision != vorher.ws["ws-1"].Revision+1 || !equalState(nachher.ent["ws-2"], vorher.ent["ws-2"]) || !reflect.DeepEqual(nachher.snaps, vorher.snaps) {
						t.Error("Verwaltungszustand")
					}
					if op == "Reset" {
						if !equalState(nachher.ent["ws-1"], erwarteterState("ws-1", standardEnts())) || len(nachher.cur["ws-1"]) != len(vorher.cur["ws-1"]) {
							t.Error("Reset-Wirkung")
						}
						for _, c := range nachher.cur["ws-1"] {
							if c.Position != 0 || len(c.Consumed) != 0 {
								t.Error("Cursor-Reset")
							}
						}
					} else {
						if !equalState(nachher.ent["ws-1"], snapshotState("ws-1")) || !reflect.DeepEqual(nachher.cur, vorher.cur) {
							t.Error("Restore-Wirkung")
						}
					}
					// Wiederholter Erfolg muss auch eine inzwischen neu veröffentlichte Folge verwerfen.
					f := folgen[0]
					if e := p.Mit(ctx, func(b *model.PagingFolgen) error { return b.Veroeffentliche(f, 1) }); e != nil {
						t.Fatal(e)
					}
					if e := pagingVerwaltung(ctx, w, op); e != nil {
						t.Fatal(e)
					}
					pruefePagingFolgen(t, p, folgen, want)
				})
			}
		}
	}
}

func TestPagingBestaetigteDienstkennung(t *testing.T) {
	for _, op := range []string{"Reset", "Restore"} {
		w, p := pagingWelt(t, op, true)
		folgen := pagingFolgenFixture(t, p)
		w.p.nach = func(stelle string) {
			if stelle == "Workspaces.GetMitInstanz" {
				z := w.st.stand()
				ws := z.ws["ws-1"]
				ws.ServiceID = "fremd"
				z.ws["ws-1"] = ws
				w.st.setze(z)
			}
		}
		if e := pagingVerwaltung(context.Background(), w, op); e != nil {
			t.Fatal(e)
		}
		pruefePagingFolgen(t, p, folgen, func(f model.PagingFolge) bool { return f.Bindung.DienstID != "fremd" })
	}
}

func TestPagingVerwaltungsport(t *testing.T) {
	var fehler []error
	for _, fe := range tabellenFehlerListe() {
		fehler = append(fehler, fe.err, fmt.Errorf("Port: %w", fe.err))
		for _, ctxfe := range []error{context.Canceled, context.DeadlineExceeded} {
			for _, paar := range [][2]error{{ctxfe, fe.err}, {fe.err, ctxfe}} {
				for maske := range 8 {
					a, b := paar[0], paar[1]
					if maske&1 != 0 {
						a = fmt.Errorf("Links: %w", a)
					}
					if maske&2 != 0 {
						b = fmt.Errorf("Rechts: %w", b)
					}
					e := errors.Join(a, b)
					if maske&4 != 0 {
						e = fmt.Errorf("Port: %w", e)
					}
					fehler = append(fehler, e)
				}
			}
		}
	}
	for _, fe := range kontextFehler() {
		fehler = append(fehler, fe, fmt.Errorf("Port: %w", fe))
	}
	for _, op := range []string{"Reset", "Restore", "Delete"} {
		w, p := pagingWelt(t, op, true)
		folgen := pagingFolgenFixture(t, p)
		for _, e := range fehler {
			w.p.leeren()
			p.LeereEreignisse()
			w.p.setzeFehler("Paging.Mit", e)
			ctx := neuerKontext(context.Background())
			err := pagingVerwaltung(ctx, w, op)
			if errors.Is(e, context.Canceled) || errors.Is(e, context.DeadlineExceeded) {
				pruefeOhneCode(t, err, e)
				if err != e {
					t.Errorf("S21 Kontextfehler %v, erwartet identisch %v", err, e)
				}
			} else {
				code, ok := outbound.Abbilden(e, outbound.GegenstandSonstiges)
				if !ok {
					t.Fatal(e)
				}
				pruefeCode(t, err, code, e)
			}
			if !slices.Equal(w.p.ops(), []string{"Paging.Mit"}) || w.p.von("Paging.Mit")[0].ctx != ctx {
				t.Errorf("S21 nach %v: %v", e, w.p.ops())
			}
			ev := p.Ereignisse()
			if len(ev) == 0 || ev[len(ev)-1].Phase != supporttest.PagingAufruf || ev[len(ev)-1].Ctx() != ctx || ev[len(ev)-1].Callback() == nil {
				t.Errorf("S21 Callbackargument %v", ev)
			}
			w.p.setzeFehler("Paging.Mit", nil)
			pruefePagingFolgen(t, p, folgen, func(model.PagingFolge) bool { return true })
		}
		w, _ = pagingWelt(t, op, true)
		w.p.leeren()
		var kein context.Context
		err := pagingVerwaltung(kein, w, op)
		pruefeOhneCode(t, err, model.ErrUngueltig)
		if w.p.gesamt() != 0 {
			t.Errorf("nil ctx %v", w.p.ops())
		}
	}
}

func TestPagingVerwaltungCallbackfehler(t *testing.T) {
	for _, s := range stellen() {
		if s.op != "Reset" && s.op != "Restore" && s.op != "Delete" {
			continue
		}
		for _, fe := range []error{context.Canceled, context.DeadlineExceeded, fmt.Errorf("port: %w", context.DeadlineExceeded), errors.Join(context.Canceled, outbound.ErrNichtGefunden)} {
			w, o := s.vorbereitet(t)
			p := bindePaging(w)
			folgen := pagingFolgenFixture(t, p)
			w.p.leeren()
			w.p.setzeFehler(s.label, fe)
			ctx := neuerKontext(context.Background())
			err := o.lauf(w, ctx)
			if err != fe {
				t.Errorf("%s Kontextfehler %v, erwartet identisch %v", s, err, fe)
			}
			if w.p.anzahl("Paging.Mit") != 1 || w.p.von("Paging.Mit")[0].ctx != ctx {
				t.Errorf("S21 %s: %v", s, w.p.ops())
			}
			w.p.setzeFehler(s.label, nil)
			pruefePagingFolgen(t, p, folgen, func(model.PagingFolge) bool { return true })
		}

		for _, fe := range tabellenFehlerListe() {
			if s.nr == "S19" && errors.Is(fe.err, outbound.ErrFalscheArt) {
				continue
			}
			for _, verpackt := range []bool{false, true} {
				w, o := s.vorbereitet(t)
				p := bindePaging(w)
				folgen := pagingFolgenFixture(t, p)
				w.p.leeren()
				portfehler := fe.err
				if verpackt {
					portfehler = fmt.Errorf("port: %w", fe.err)
				}
				w.p.setzeFehler(s.label, portfehler)
				ctx := neuerKontext(context.Background())
				err := o.lauf(w, ctx)
				code, _ := outbound.Abbilden(fe.err, s.gegenstandVon(fe.err))
				if f, ok := codeVon(err); !ok || f.Code != code || !errors.Is(err, fe.err) {
					t.Errorf("%s %s: %v, erwartet %s", s, fe.name, err, code)
				}
				if w.p.anzahl("Paging.Mit") != 1 || w.p.von("Paging.Mit")[0].ctx != ctx {
					t.Errorf("S21 %s: %v", s, w.p.ops())
				}
				w.p.setzeFehler(s.label, nil)
				pruefePagingFolgen(t, p, folgen, func(model.PagingFolge) bool { return true })
			}
		}
	}
	// Auch bei aktiver Koordination rufen Create/Get/List den Port nicht.
	for _, o := range operationen() {
		if o.name == "Reset" || o.name == "Restore" || o.name == "Delete" {
			continue
		}
		w := neu(t)
		o.vor(w)
		bindePaging(w)
		w.p.leeren()
		if e := o.lauf(w, context.Background()); e != nil {
			t.Fatal(e)
		}
		if w.p.anzahl("Paging.Mit") != 0 {
			t.Errorf("%s: %v", o.name, w.p.ops())
		}
	}
}

type pagingAdminKontext struct{}

// TestPagingVerwaltungsfenster hält den bestätigten Commit und erzwingt die Beobachtung genau bei Freigabe.
func TestPagingVerwaltungsfenster(t *testing.T) {
	for _, op := range []string{"Reset", "Restore", "Delete"} {
		for _, nach := range []bool{false, true} {
			w, p := pagingWelt(t, op, true)
			folgen := pagingFolgenFixture(t, p)
			ctx := context.WithValue(context.Background(), pagingAdminKontext{}, op)
			f := folgen[0]
			fremd := folgen[1]
			neu := f
			neu.Kennung = "pgf-00000000000000000000000000000099"
			commit := make(chan struct{})
			weiter := make(chan struct{})
			angefragt := make(chan struct{})
			type leseresultat struct {
				alt bool
				err error
			}
			gelesen := make(chan leseresultat, 1)
			leseFertig := make(chan struct{})
			stelle := "Transaktion.Commit"
			if op == "Delete" {
				stelle = "Workspaces.Delete"
			}
			w.p.nach = func(s string) {
				if s == stelle {
					close(commit)
					<-weiter
				}
			}
			leser := context.WithValue(context.Background(), pagingAdminKontext{}, "Leser")
			p.Station = func(c context.Context, phase string) {
				if c == leser && phase == supporttest.PagingAufruf {
					close(angefragt)
				}
			}
			if nach {
				p.Station = func(c context.Context, phase string) {
					if c == leser && phase == supporttest.PagingAufruf {
						close(angefragt)
					}
					if c == ctx && phase == supporttest.PagingFreigabe {
						<-leseFertig
					}
				}
			}
			admin := make(chan error, 1)
			if nach {
				go func() { admin <- pagingVerwaltung(ctx, w, op) }()
				<-commit
			}
			go func() {
				defer close(leseFertig)
				var alt bool
				e := p.Mit(leser, func(b *model.PagingFolgen) error {
					_, ok, e := b.NehmeAn(f.Bindung, f.Kennung, 1, 1)
					alt = ok
					if e != nil {
						return e
					}
					// Der Leser verwendet allein den in dieser Ordnung sichtbaren Workspace-Zustand.
					if ws, da := w.st.stand().ws["ws-1"]; da {
						neu.Entities = []model.Entity{{Schluessel: fmt.Sprint(ws.Revision)}, {Schluessel: "Ende"}}
						return b.Veroeffentliche(neu, 1)
					}
					return nil
				})
				gelesen <- leseresultat{alt, e}
			}()
			<-angefragt
			if nach {
				close(weiter)
				if e := <-admin; e != nil {
					t.Fatal(e)
				}
				if r := <-gelesen; r.err != nil || r.alt {
					t.Error("Alte Folge über bestätigtem Verfall angenommen")
				}
			} else {
				if r := <-gelesen; r.err != nil || !r.alt {
					t.Error("Vor Commit alte Folge abgewiesen")
				}
				go func() { admin <- pagingVerwaltung(ctx, w, op) }()
				<-commit
				close(weiter)
				if e := <-admin; e != nil {
					t.Fatal(e)
				}
			}
			pruefePagingFolgen(t, p, []model.PagingFolge{f, fremd}, func(f model.PagingFolge) bool { return op == "Delete" && f.Bindung.WorkspaceID != "ws-1" })
			if e := p.Mit(context.Background(), func(b *model.PagingFolgen) error {
				s, ok, e := b.NehmeAn(neu.Bindung, neu.Kennung, 0, 1)
				want := nach && op != "Delete"
				if e != nil || ok != want || ok && (len(s.Entities) != 1 || s.Entities[0].Schluessel != fmt.Sprint(w.st.stand().ws["ws-1"].Revision)) {
					t.Errorf("Erstseite nach bestätigtem %s: %+v %t %v", op, s, ok, e)
				}
				return nil
			}); e != nil {
				t.Fatal(e)
			}
		}
	}
}

func TestPagingLoeschfreigabe(t *testing.T) {
	for _, stelle := range []string{"Audit", "Cleanup"} {
		for _, cleanupErr := range []error{nil, errPlatte, context.Canceled} {
			for _, abbruch := range []bool{false, true} {
				w, p := pagingWelt(t, "Delete", true)
				folgen := pagingFolgenFixture(t, p)
				w.wartung.setze(inbound.Loeschbericht{Entfernt: 2}, cleanupErr)
				w.audit.Fehler = cleanupErr
				ctx, cancel := context.WithCancel(context.Background())
				if abbruch {
					w.p.nach = func(op string) {
						if op == "Workspaces.Delete" {
							cancel()
						}
					}
				}
				neu := model.PagingFolge{Bindung: folgen[0].Bindung, Kennung: "pgf-00000000000000000000000000000099", Entities: folgen[0].Entities, Coverage: model.CoverageComplete}
				halt := func() {
					leseCtx, ende := context.WithCancel(context.Background())
					defer ende()
					letzte := p.Ereignisse()
					if len(letzte) == 0 || letzte[len(letzte)-1].Phase != supporttest.PagingFreigabe {
						t.Error("Audit/Cleanup vor Freigabe")
						ende()
					}
					if _, da := w.st.stand().ws["ws-1"]; da {
						t.Error("Workspace bleibt nach bestätigtem Delete")
					}
					if _, e := w.v.Create(leseCtx, "bsl-1", "ws-1"); e != nil {
						t.Errorf("Wiederanlage in %s: %v", stelle, e)
					}
					if e := p.Mit(leseCtx, func(b *model.PagingFolgen) error {
						for _, f := range folgen {
							_, ok, e := b.NehmeAn(f.Bindung, f.Kennung, 1, 1)
							if e != nil || ok != (f.Bindung.WorkspaceID != "ws-1") {
								t.Errorf("Verfall vor %s: %v %t", stelle, e, ok)
							}
						}
						return b.Veroeffentliche(neu, 1)
					}); e != nil {
						t.Errorf("Mit in %s: %v", stelle, e)
					}
				}
				if stelle == "Audit" {
					w.audit.Vor = func(e support.Eintrag) {
						if e.Art == support.ArtWorkspaceGeloescht {
							halt()
						}
					}
				} else {
					w.wartung.beiCleanup = halt
				}
				if e := pagingVerwaltung(ctx, w, "Delete"); e != nil {
					t.Fatal(e)
				}
				cancel()
				pruefePagingFolgen(t, p, folgen, func(f model.PagingFolge) bool { return f.Bindung.WorkspaceID != "ws-1" })
				pruefePagingFolgen(t, p, []model.PagingFolge{neu}, func(model.PagingFolge) bool { return true })
			}
		}
	}
}

func TestPagingBestaetigteKontextgrenze(t *testing.T) {
	for _, op := range []string{"Reset", "Restore", "Delete"} {
		w, p := pagingWelt(t, op, true)
		folgen := pagingFolgenFixture(t, p)
		ctx, cancel := context.WithCancel(context.Background())
		stelle := "Transaktion.Commit"
		if op == "Delete" {
			stelle = "Workspaces.Delete"
		}
		w.p.nach = func(s string) {
			if s == stelle {
				cancel()
			}
		}
		if e := pagingVerwaltung(ctx, w, op); e != nil {
			t.Errorf("Bestätigter %s trotz beendetem Kontext: %v", op, e)
		}
		cancel()
		pruefePagingFolgen(t, p, folgen, func(f model.PagingFolge) bool {
			if op == "Delete" {
				return f.Bindung.WorkspaceID != "ws-1"
			}
			return f.Bindung.DienstID != "svc"
		})
	}
}
