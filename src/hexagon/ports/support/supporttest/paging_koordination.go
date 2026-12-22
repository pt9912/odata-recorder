package supporttest

import (
	"context"
	"slices"
	"sync"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/support"
)

// Die beobachteten Phasen eines Mit-Aufrufs.
const (
	PagingAufruf    = "Aufruf"
	PagingEintritt  = "Eintritt"
	PagingRueckkehr = "Rueckkehr"
	PagingFreigabe  = "Freigabe"
)

// PagingEreignis hält einen beobachteten Schritt der Koordination und die Identität des Kontextes.
type PagingEreignis struct {
	Phase string
	ctx   func() context.Context
}

// Ctx liefert die Identität des übergebenen Kontexts.
func (e PagingEreignis) Ctx() context.Context {
	if e.ctx == nil {
		return nil
	}
	return e.ctx()
}

// PagingKoordination ist der steuerbare Mit-Fake: Vor speist den Portfehler ein, Station hält an der tatsächlichen Grenze.
// Die Test-Haken werden vor den Aufrufen gesetzt. Nach beobachtet den Bestand innerhalb der Ordnung, die Freigabe-Station läuft erst danach.
type PagingKoordination struct {
	Vor        func(context.Context) error
	Station    func(context.Context, string)
	Nach       func(context.Context, *model.PagingFolgen)
	frei       chan struct{}
	bestand    model.PagingFolgen
	mu         sync.Mutex
	ereignisse []PagingEreignis
}

var _ support.PagingKoordination = (*PagingKoordination)(nil)

// NewPagingKoordination liefert einen leeren steuerbaren Mit-Fake.
func NewPagingKoordination() *PagingKoordination {
	p := &PagingKoordination{frei: make(chan struct{}, 1)}
	p.frei <- struct{}{}
	return p
}

// Ereignisse liefert die bisher aufgezeichneten Phasen.
func (p *PagingKoordination) Ereignisse() []PagingEreignis {
	p.mu.Lock()
	defer p.mu.Unlock()
	return slices.Clone(p.ereignisse)
}

func (p *PagingKoordination) protokoll(ctx context.Context, phase string) {
	p.mu.Lock()
	p.ereignisse = append(p.ereignisse, PagingEreignis{Phase: phase, ctx: halten(ctx)})
	p.mu.Unlock()
}

func (p *PagingKoordination) station(ctx context.Context, phase string) {
	p.protokoll(ctx, phase)
	if p.Station != nil {
		p.Station(ctx, phase)
	}
}

// Mit ordnet den Callback und ruft die übergebenen Haltepunkte.
func (p *PagingKoordination) Mit(ctx context.Context, f func(*model.PagingFolgen) error) error {
	p.station(ctx, PagingAufruf)
	if p.Vor != nil {
		if err := p.Vor(ctx); err != nil {
			return err
		}
	}
	if ctx == nil || f == nil {
		return model.ErrUngueltig
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-p.frei:
	}
	defer func() {
		p.protokoll(ctx, PagingFreigabe)
		p.frei <- struct{}{}
		if p.Station != nil {
			p.Station(ctx, PagingFreigabe)
		}
	}()
	if err := ctx.Err(); err != nil {
		return err
	}
	p.station(ctx, PagingEintritt)
	err := f(&p.bestand)
	if p.Nach != nil {
		p.Nach(ctx, &p.bestand)
	}
	p.station(ctx, PagingRueckkehr)
	return err
}
