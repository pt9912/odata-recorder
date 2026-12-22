package supporttest_test

import (
	"context"
	"errors"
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
