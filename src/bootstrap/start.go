package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/inbound"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
)

// exitFehler ist die Rückgabe von Start bei einem Fehler, der nicht der Abbruch von ctx ist.
const exitFehler = 1

// Start ist der Start-Befehl des Adapters cli (SPEC-139 Nr. 8, SPEC-138 Nr. 8): Konfiguration laden,
// bauen, im Weg Klartext des Admin-Listeners einmal warnen (SPEC-299 Nr. 8 d, 9), hochfahren, auf Abbruch oder
// Ausfall des Listeners warten, herunterfahren. Meldungen und Log gehen nach stderr, nach stdout nichts; die
// Rückgabe ist 0 oder 1.
func Start(ctx context.Context, _, stderr io.Writer) int {
	return start(ctx, os.Environ(), stderr, standardBauteile())
}

func start(ctx context.Context, environ []string, stderr io.Writer, b bauteile) int {
	k, code := LadeOderMelde(environ, stderr)
	if code != exitOK {
		return code
	}
	if ctx.Err() != nil {
		return exitOK
	}
	k.Zeitzone = prozessZeitzone(environ)
	log := slog.New(slog.NewTextHandler(stderr, nil))
	if (k.Modus == modusRecord || k.Modus == modusHybrid && k.Fallback.Upstream) && !k.UpstreamTLSVerify {
		log.Warn("start: Zertifikatsprüfung zum Upstream abgeschaltet", "ereignis", "tls_pruefung_aus")
	}
	h, err := build(ctx, k, log, stderr, b)
	if err != nil {
		return abschluss(ctx, stderr, []error{err})
	}
	h.transport.warne(log)
	fehler, ausfall := betreibe(ctx, h, log)
	if err := h.Herunterfahren(ctx); err != nil {
		fehler = append(fehler, zerlege(err)...)
	}
	if ausfall == nil {
		ausfall = ausfallDanach(ctx, h.Fehler())
	}
	if ausfall != nil {
		fehler = append(fehler, &inbound.Fehler{Code: model.CodeE9001, Status: 500, Ursache: ausfall})
	}
	return abschluss(ctx, stderr, fehler)
}

// betreibe fährt h hoch und wartet auf den Abbruch von ctx oder den Ausfall eines Listeners; es liefert den
// Fehler des Hochfahrens und den Ausfall, wenn er vor dem Abbruch eintrat.
func betreibe(ctx context.Context, h *Handle, log *slog.Logger) (fehler []error, ausfall error) {
	if err := h.Hochfahren(ctx); err != nil {
		return []error{err}, nil
	}
	log.Info("start: bereit", "mode", h.k.Modus, "listen", h.Adresse())
	return nil, warte(ctx, h.Fehler())
}

// errServeBeendet ist der Ausfall, wenn Serve mit nil zurückkehrt, bevor Herunterfahren begonnen hat; start meldet ihn als
// ODR-E9001, bei beendetem ctx als Abbruch (SPEC-300 Nr. 9, SPEC-139 Nr. 8).
var errServeBeendet = errors.New("Serve ist ohne Anhalten zurückgekehrt")

// warte wartet auf den Abbruch von ctx oder den Wert oder das Schließen von fehler und liefert den Ausfall; ein Schließen ohne
// Wert wertet es wie errServeBeendet.
func warte(ctx context.Context, fehler <-chan error) error {
	select {
	case <-ctx.Done():
		return nil
	case e, offen := <-fehler:
		if !offen {
			e = errServeBeendet
		}
		return ausfall(ctx, e)
	}
}

// ausfallDanach liefert den Ausfall, der erst mit oder nach dem Abbruch von ctx eintrat.
func ausfallDanach(ctx context.Context, fehler <-chan error) error {
	select {
	case e, offen := <-fehler:
		if offen {
			return ausfall(ctx, e)
		}
	default:
	}
	return nil
}

// ausfall wertet e: errServeBeendet bei beendetem ctx ist der Abbruch, denn Rückkehr und Signal lassen sich dann nicht ordnen
// (SPEC-139 Nr. 8).
func ausfall(ctx context.Context, e error) error {
	if errors.Is(e, errServeBeendet) && ctx.Err() != nil {
		return nil
	}
	return e
}

// zerlege liefert die Fehler, die errors.Join gesammelt hat, einzeln.
func zerlege(err error) []error {
	if j, ok := err.(interface{ Unwrap() []error }); ok {
		return j.Unwrap()
	}
	return []error{err}
}

// abschluss schreibt je Fehler genau eine Zeile und liefert 1; ein Fehler, der der Abbruch von ctx
// ist, bleibt ohne Meldung und ohne Wirkung auf die Rückgabe (SPEC-138 Nr. 8 c, f).
func abschluss(ctx context.Context, stderr io.Writer, fehler []error) int {
	ergebnis := exitOK
	for _, e := range fehler {
		if ctx.Err() != nil && errors.Is(e, ctx.Err()) {
			continue
		}
		_, _ = fmt.Fprintln(stderr, meldung(e))
		ergebnis = exitFehler
	}
	return ergebnis
}

// meldung ist die Zeile zu einem Fehler: nie ein Wert der Konfiguration und nie der Text der Ursache.
func meldung(err error) string {
	var f *inbound.Fehler
	if errors.As(err, &f) {
		return f.Error()
	}
	var kf *KonfigFehler
	if errors.As(err, &kf) {
		return kf.Error()
	}
	code, ok := outbound.Abbilden(err, outbound.GegenstandSonstiges)
	if !ok {
		code = model.CodeE9001
	}
	return code.String() + ": " + code.Message()
}

// prozessZeitzone bindet den Ort beim Start vor dem Bau des Dienstes (SPEC-139 Nr. 2).
func prozessZeitzone(environ []string) *time.Location {
	for _, eintrag := range environ {
		if tz, ok := strings.CutPrefix(eintrag, "TZ="); ok && tz != "" {
			ort := time.Local
			_ = ort.String()
			return ort
		}
	}
	return time.UTC
}
