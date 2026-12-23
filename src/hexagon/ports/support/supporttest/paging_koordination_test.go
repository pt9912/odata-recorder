package supporttest_test

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/support/supporttest"
)

func TestPagingFakeGrenzen(t *testing.T) {
	p := supporttest.NewPagingKoordination()
	ctx := context.Background()
	fe := errors.New("Portfehler")
	p.Vor = func(context.Context) error { return fe }
	if err := p.Mit(ctx, func(*model.PagingFolgen) error { t.Fatal("Callback trotz Fehler"); return nil }); err != fe {
		t.Fatal(err)
	}
	if e := p.Ereignisse(); len(e) != 1 || e[0].Phase != supporttest.PagingAufruf || e[0].Ctx() != ctx || e[0].Callback() == nil {
		t.Fatalf("Ereignisse %+v", e)
	}
	p.Vor = nil
	if err := p.Mit(ctx, func(*model.PagingFolgen) error { return fe }); err != fe {
		t.Fatal(err)
	}
	want := []string{supporttest.PagingAufruf, supporttest.PagingAufruf, supporttest.PagingEintritt, supporttest.PagingRueckkehr, supporttest.PagingFreigabe}
	es := p.Ereignisse()
	if len(es) != len(want) {
		t.Fatalf("Ereignisse %v", es)
	}
	for i, e := range es {
		if e.Ctx() != ctx || e.Phase != want[i] || (e.Callback() != nil) != (i < 2) {
			t.Errorf("Ereignis %+v", e)
		}
	}
}

func TestPagingFakeFreigabe(t *testing.T) {
	p := supporttest.NewPagingKoordination()
	type schluessel struct{}
	ctx := context.WithValue(context.Background(), schluessel{}, "eins")
	frei := make(chan struct{})
	weiter := make(chan struct{})
	p.Station = func(c context.Context, phase string) {
		if c == ctx && phase == supporttest.PagingFreigabe {
			close(frei)
			<-weiter
		}
	}
	resultat := make(chan error, 1)
	go func() { resultat <- p.Mit(ctx, func(*model.PagingFolgen) error { return nil }) }()
	<-frei
	if err := p.Mit(context.Background(), func(*model.PagingFolgen) error { return nil }); err != nil {
		t.Fatal(err)
	}
	close(weiter)
	if err := <-resultat; err != nil {
		t.Fatal(err)
	}
}

func TestPagingFakeJournal(t *testing.T) {
	p := supporttest.NewPagingKoordination()
	type schluessel struct{}
	ctx := context.WithValue(context.Background(), schluessel{}, "journal")
	bindung := model.PagingBindung{DienstID: "dienst", WorkspaceID: "arbeitsraum", Set: "menge"}
	kennung := "pgf-0123456789abcdef0123456789abcdef"
	vor, nach := 0, 0
	var stationen []string
	p.Vor = func(c context.Context) error {
		if c != ctx {
			t.Errorf("Vor-Kontext %v", c)
		}
		vor++
		return nil
	}
	p.Nach = func(c context.Context, bestand *model.PagingFolgen) {
		if c != ctx || bestand == nil {
			t.Error("Nach-Argumente")
		}
		nach++
	}
	p.Station = func(c context.Context, phase string) {
		if c != ctx {
			t.Errorf("Stationskontext %v", c)
		}
		stationen = append(stationen, phase)
	}
	if err := p.Mit(ctx, func(b *model.PagingFolgen) error {
		return b.Veroeffentliche(model.PagingFolge{Bindung: bindung, Kennung: kennung, Coverage: model.CoverageComplete, Entities: []model.Entity{{Schluessel: "1"}, {Schluessel: "2"}}}, 1)
	}); err != nil {
		t.Fatal(err)
	}
	erste := p.Ereignisse()
	p.LeereEreignisse()
	p.LeereEreignisse()
	if e := p.Ereignisse(); len(e) != 0 {
		t.Errorf("Journal nach Leerung: %v", e)
	}
	phasen := []string{supporttest.PagingAufruf, supporttest.PagingEintritt, supporttest.PagingRueckkehr, supporttest.PagingFreigabe}
	pruefe := func(es []supporttest.PagingEreignis) {
		t.Helper()
		if len(es) != len(phasen) {
			t.Fatalf("Journalabschnitt %v", es)
		}
		for i, e := range es {
			if e.Ctx() != ctx || e.Phase != phasen[i] || (e.Callback() != nil) != (i == 0) {
				t.Errorf("Journalphase %d: %+v", i, e)
			}
		}
	}
	pruefe(erste)
	if err := p.Mit(ctx, func(b *model.PagingFolgen) error {
		seite, ok, err := b.NehmeAn(bindung, kennung, 1, 1)
		if err != nil || !ok || seite.Anzahl != 2 || seite.Coverage != model.CoverageComplete || len(seite.Entities) != 1 || seite.Entities[0].Schluessel != "2" {
			t.Errorf("Bestand nach Journal-Leerung: %+v, %t, %v", seite, ok, err)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	pruefe(erste)
	pruefe(p.Ereignisse())
	if vor != 2 || nach != 2 || len(stationen) != 8 {
		t.Fatalf("Haltepunkte %d/%d/%v", vor, nach, stationen)
	}
	for i, phase := range stationen {
		if phase != phasen[i%len(phasen)] {
			t.Errorf("Haltepunkt %d: %s", i, phase)
		}
	}
}

// TestPagingFakeJournalParallel führt vollständige Journalkopien gleichzeitig mit der Leerung eines abgeschlossenen Aufrufs.
func TestPagingFakeJournalParallel(t *testing.T) {
	p := supporttest.NewPagingKoordination()
	ctx := context.Background()
	phasen := []string{supporttest.PagingAufruf, supporttest.PagingEintritt, supporttest.PagingRueckkehr, supporttest.PagingFreigabe}
	for range 64 {
		if err := p.Mit(ctx, func(*model.PagingFolgen) error { return nil }); err != nil {
			t.Fatal(err)
		}
		start := make(chan struct{})
		var wg sync.WaitGroup
		var kopie []supporttest.PagingEreignis
		wg.Go(func() { <-start; kopie = p.Ereignisse() })
		wg.Go(func() { <-start; p.LeereEreignisse() })
		close(start)
		wg.Wait()
		if len(kopie) == 0 {
			continue
		}
		if len(kopie) != len(phasen) {
			t.Fatalf("Unvollständige Journalkopie: %v", kopie)
		}
		for i, e := range kopie {
			if e.Phase != phasen[i] || e.Ctx() != ctx || (e.Callback() != nil) != (i == 0) {
				t.Fatalf("Gespaltene Journal-Leerung: %v", kopie)
			}
		}
	}
}

func TestPagingFakeJournalReferenzen(t *testing.T) {
	p := supporttest.NewPagingKoordination()
	type schluessel struct{}
	for _, fehler := range []error{nil, errors.New("Erwerbsfehler")} {
		p.Vor = func(context.Context) error { return fehler }
		for n := 1; n <= 128; n++ {
			aufrufe := n
			if fehler != nil {
				aufrufe *= 4
			}
			for i := range aufrufe {
				ctx := context.WithValue(context.Background(), schluessel{}, i)
				if err := p.Mit(ctx, func(*model.PagingFolgen) error { return nil }); err != fehler {
					t.Fatal(err)
				}
			}
			journal := reflect.ValueOf(p).Elem().FieldByName("ereignisse")
			if journal.Len() != n*4 {
				t.Fatalf("Journalabschnitt %d Länge %d", n, journal.Len())
			}
			p.LeereEreignisse()
			for i := range journal.Cap() {
				e := journal.Slice(0, journal.Cap()).Index(i)
				for _, feld := range []string{"ctx", "callback"} {
					if !e.FieldByName(feld).IsNil() {
						t.Fatalf("Journalabschnitt %d hält %s an Platz %d", n, feld, i)
					}
				}
			}
		}
	}
}
