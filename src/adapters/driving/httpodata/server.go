// Package httpodata ist der Driving Adapter des OData-Listeners: Er bildet jeden HTTP-Request
// ohne rohes `#` im Request-Target unverändert auf eine inbound.Anfrage ab, ruft den Dienst des
// Betriebsmodus als Funktionswert und schreibt dessen Antwort oder Fehler als HTTP-Antwort; eine
// Anfrage mit `#` weist er ab (SPEC-136, LH-FA-01, LH-FA-02.b, LH-QA-04).
package httpodata

import (
	"context"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/inbound"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/support"
)

// Die festen Grenzen des Servers (SPEC-136 Nr. 11); ein ReadTimeout und ein WriteTimeout gibt es nicht.
const (
	kopfFrist     = 10 * time.Second
	leerlaufFrist = 120 * time.Second
	kopfBytes     = 65536
)

// ErrFristAbgelaufen meldet, dass Schliessen die Verbindungen schließen musste, weil Handler die
// Frist überschritten (SPEC-136 Nr. 14).
var ErrFristAbgelaufen = errors.New("httpodata: Frist von Schliessen abgelaufen")

// Verarbeiter ist der Dienst des Betriebsmodus; der Composition Root bindet Record oder Replay
// (SPEC-136 Nr. 2).
type Verarbeiter = func(ctx context.Context, a inbound.Anfrage) (inbound.Antwort, error)

// Fehlerform liefert zum Pfad vor dem ersten `?` und zum Fehlerobjekt des Codes Body und Darstellung der Fehlerantwort;
// ok falsch heißt die gemeinsame Form. Der Aufrufer ruft sie gleichzeitig (SPEC-136 Nr. 8).
type Fehlerform = func(pfad string, f model.Fehlerobjekt) (body []byte, d model.Darstellung, ok bool)

// Konfig trägt die Abhängigkeiten des Servers; die ersten fünf Felder sind Pflicht (SPEC-136 Nr. 1,
// SPEC-294 Nr. 1). Modus ist der Wert von recorder.mode; der Adapter wertet ihn nicht aus. Fehlerform darf
// nil sein: dann trägt jede Fehlerantwort die gemeinsame Form (SPEC-136 Nr. 8).
type Konfig struct {
	Verarbeiten Verarbeiter
	IDs         support.IDGenerator
	Listener    net.Listener
	Telemetrie  support.Telemetry
	Modus       string
	Fehlerform  Fehlerform
}

// verbindung hält, was Schliessen von einer Verbindung wissen muss: ob für die laufende Anfrage ein
// Handler begonnen hat (bis die Verbindung wieder im Leerlauf ist).
type verbindung struct {
	handler bool
}

// verbindungsSchluessel trägt die Verbindung im Kontext des Requests.
type verbindungsSchluessel struct{}

// Server bedient den Listener. Außer dem Zustand der Zulassung (SPEC-136 Nr. 13, 14) hält er
// nach New keinen Zustand zwischen Requests (SPEC-136 Nr. 10).
type Server struct {
	verarbeiten Verarbeiter
	ids         support.IDGenerator
	listener    net.Listener
	telemetrie  support.Telemetry
	modus       string
	fehlerform  Fehlerform
	http        *http.Server
	abbruch     context.CancelFunc

	// mu schützt die folgenden Felder; die Zulassung prüft angehalten und zählt unter einer Sperre
	// ohne Freigabe dazwischen.
	mu            sync.Mutex
	angehalten    bool
	durchAnhalten bool
	acceptFehler  error
	geschlossen   bool
	laufend       int
	leer          chan struct{}
	leerZu        bool
	verb          map[net.Conn]*verbindung
}

// New prüft die Konfiguration; es ruft keinen Port, keine Methode des Listeners und startet
// keine Goroutine (SPEC-136 Nr. 1, SPEC-294 Nr. 1).
func New(k Konfig) (*Server, error) {
	if k.Verarbeiten == nil {
		return nil, errors.Join(model.ErrUngueltig, errors.New("httpodata: Verarbeiten fehlt"))
	}
	if k.IDs == nil {
		return nil, errors.Join(model.ErrUngueltig, errors.New("httpodata: IDs fehlt"))
	}
	if k.Listener == nil {
		return nil, errors.Join(model.ErrUngueltig, errors.New("httpodata: Listener fehlt"))
	}
	if k.Telemetrie == nil {
		return nil, errors.Join(model.ErrUngueltig, errors.New("httpodata: Telemetrie fehlt"))
	}
	if k.Modus == "" {
		return nil, errors.Join(model.ErrUngueltig, errors.New("httpodata: Modus fehlt"))
	}
	basis, abbruch := context.WithCancel(context.Background())
	s := &Server{
		verarbeiten: k.Verarbeiten, ids: k.IDs, listener: k.Listener, telemetrie: k.Telemetrie, modus: k.Modus,
		fehlerform: k.Fehlerform,
		abbruch:    abbruch,
		leer:       make(chan struct{}),
		verb:       map[net.Conn]*verbindung{},
	}
	s.http = &http.Server{
		Handler:           http.HandlerFunc(s.bearbeite),
		ReadHeaderTimeout: kopfFrist,
		IdleTimeout:       leerlaufFrist,
		MaxHeaderBytes:    kopfBytes,
		// Der Kontext jedes Requests stammt von basis; Schliessen beendet ihn beim Ablauf der
		// Frist, auch für einen Request mit ungelesenem Body (SPEC-136 Nr. 4g, 14).
		BaseContext: func(net.Listener) context.Context { return basis },
		ConnContext: func(ctx context.Context, c net.Conn) context.Context {
			return context.WithValue(ctx, verbindungsSchluessel{}, c)
		},
		ConnState: s.merkeZustand,
		ErrorLog:  log.New(io.Discard, "", 0),
		// `OPTIONS *` geht wie jeder Request an den Handler und von dort an Verarbeiten
		// (SPEC-136 Nr. 2, 4c).
		DisableGeneralOptionsHandler: true,
	}
	return s, nil
}

// merkeZustand führt die Verbindungen: jede ist von der Annahme bis zum Ende bekannt, und ein
// Handler gilt nur, bis die Verbindung wieder im Leerlauf ist.
func (s *Server) merkeZustand(c net.Conn, st http.ConnState) {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch st {
	case http.StateNew:
		s.verb[c] = &verbindung{}
	case http.StateIdle:
		if v := s.verb[c]; v != nil {
			v.handler = false
		}
	case http.StateHijacked, http.StateClosed:
		delete(s.verb, c)
	case http.StateActive:
	}
}

// markiereHandler vermerkt, dass für die Verbindung des Requests ein Handler begonnen hat.
func (s *Server) markiereHandler(r *http.Request) {
	c, ok := r.Context().Value(verbindungsSchluessel{}).(net.Conn)
	if !ok {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if v := s.verb[c]; v != nil {
		v.handler = true
	}
}

// merkListener vermerkt das Ergebnis jedes Accept, das der Server vor dem Ende von Serve sieht.
type merkListener struct {
	net.Listener
	s *Server
}

// Accept reicht den inneren Accept durch. Ein Fehler gilt als vom Schließen verursacht, wenn
// Anhalten den Listener selbst schloss (dessen Close gelang) und der Fehler net.ErrClosed ist;
// jeder andere Fehler bleibt vermerkt, auch wenn Anhalten oder Schliessen vor der Rückkehr lief.
// Der letzte Fehler gilt; auf einen Fehler, den net/http wiederholt, folgt ein weiteres Accept.
func (l merkListener) Accept() (net.Conn, error) {
	c, err := l.Listener.Accept()
	if err == nil {
		return c, nil
	}
	l.s.mu.Lock()
	defer l.s.mu.Unlock()
	if l.s.durchAnhalten && errors.Is(err, net.ErrClosed) {
		l.s.acceptFehler = nil
	} else {
		l.s.acceptFehler = err
	}
	return c, err
}

// Serve bedient den Listener und blockiert. Die Rückgabe ist der letzte Fehler des Accept, außer er
// stammt vom Schließen durch Anhalten oder Schliessen selbst; dann, und wenn Serve erst danach
// begann, ist sie nil (SPEC-136 Nr. 12). Ob Anhalten den Listener schloss, entscheidet dessen
// Close: schlug es fehl, weil der Listener schon zu war, ging der Fehler voraus.
func (s *Server) Serve() error {
	_ = s.http.Serve(merkListener{Listener: s.listener, s: s})
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.acceptFehler
}

// Anhalten schließt den Listener und wartet auf keinen Request (SPEC-136 Nr. 13). Der Aufruf ist
// wirkungslos, wenn schon angehalten ist; nach seiner Rückkehr ist der Listener zu.
func (s *Server) Anhalten() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.haltAnLocked()
}

// haltAnLocked setzt angehalten und schließt den Listener unter der Sperre des Aufrufers: ein
// zweiter Aufruf kehrt erst zurück, wenn der Listener zu ist (SPEC-136 Nr. 13d).
func (s *Server) haltAnLocked() {
	if s.angehalten {
		return
	}
	s.angehalten = true
	defer s.meldeLeerLocked()
	s.durchAnhalten = !errors.Is(s.listener.Close(), net.ErrClosed)
}

// meldeLeerLocked öffnet leer, sobald angehalten ist und kein Handler mehr läuft.
func (s *Server) meldeLeerLocked() {
	if s.angehalten && s.laufend == 0 && !s.leerZu {
		s.leerZu = true
		close(s.leer)
	}
}

// Schliessen hält an, schließt Verbindungen ohne laufenden Request und wartet höchstens frist auf
// die zugelassenen Handler; danach schließt es alle Verbindungen, beendet den Kontext der Requests
// und wartet ohne Frist auf die Rückkehr jedes Handlers (SPEC-136 Nr. 14).
func (s *Server) Schliessen(frist time.Duration) error {
	if frist < 0 {
		return errors.Join(model.ErrUngueltig, errors.New("httpodata: frist ist negativ"))
	}
	s.mu.Lock()
	s.haltAnLocked()
	schon := s.geschlossen
	s.geschlossen = true
	s.mu.Unlock()
	if schon {
		return nil
	}
	defer s.abbruch()

	// Mit einem beendeten Kontext schließt Shutdown die Verbindungen im Leerlauf und wartet auf
	// keine weitere; danach schließt der Server jede Verbindung nach ihrer Antwort.
	beendet, beende := context.WithCancel(context.Background())
	beende()
	_ = s.http.Shutdown(beendet)
	s.schliesseOhneHandler()

	select {
	case <-s.leer:
		return nil
	default:
	}
	timer := time.NewTimer(frist)
	defer timer.Stop()
	select {
	case <-s.leer:
		return nil
	case <-timer.C:
	}
	s.abbruch()
	_ = s.http.Close()
	<-s.leer
	return ErrFristAbgelaufen
}

// schliesseOhneHandler schließt jede Verbindung, für deren Anfrage kein Handler begonnen hat: neue
// ohne ein Byte, mit halbem Kopf und im Leerlauf.
func (s *Server) schliesseOhneHandler() {
	s.mu.Lock()
	var zu []net.Conn
	for c, v := range s.verb {
		if !v.handler {
			zu = append(zu, c)
		}
	}
	s.mu.Unlock()
	for _, c := range zu {
		_ = c.Close()
	}
}

// zulassen prüft angehalten und zählt den Handler in einem Abschnitt unter der Sperre; false heißt:
// der Request ist abzuweisen und zählt nicht als laufend (SPEC-136 Nr. 13b, 13c).
func (s *Server) zulassen() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.angehalten {
		return false
	}
	s.laufend++
	return true
}

// verlasse nimmt einen zugelassenen Handler aus dem Zähler.
func (s *Server) verlasse() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.laufend--
	s.meldeLeerLocked()
}

// bearbeite ist der Ablauf je Request (SPEC-136 Nr. 3): Korrelations-ID, Beginn des Gesamtspans,
// Zulassung, Abweisung eines rohen `#` im Request-Target (SPEC-136 Nr. 4 j), Anfrage, Dienst,
// Antwort oder Fehler; der Span endet vor WriteHeader, ohne Antwort beim Verlassen des Handlers
// (SPEC-294 Nr. 3), und zwar vor dem Abzug aus dem Zähler der laufenden Handler (SPEC-294 Nr. 7 f).
func (s *Server) bearbeite(w http.ResponseWriter, r *http.Request) {
	// Der Request-Body bleibt auf jedem Pfad bis Close lesbar (SPEC-136 Nr. 3, 4h); mit Vollduplex
	// verwirft net/http den ungelesenen Rest beim ersten Schreiben nicht. HTTP/1 kennt keinen Fehlerfall.
	_ = http.NewResponseController(w).EnableFullDuplex()
	s.markiereHandler(r)
	id := s.ids.KorrelationsID()
	ctx, sp := s.beginneSpan(r.Context(), r)
	if !s.zulassen() {
		w.Header().Set("Connection", "close")
		s.schreibeFehlerobjekt(w, r, id, sp, model.CodeE5010, http.StatusServiceUnavailable)
		return
	}
	defer s.verlasse()
	defer sp.ende()
	// Geprüft ist das Target, wie der Client es sandte: `%23` ist kein `#`. Vor dem Bilden der
	// Anfrage: der Body bleibt ungelesen und Verarbeiten ungerufen (LH-QA-04).
	if strings.Contains(r.RequestURI, "#") {
		s.schreibeFehlerobjekt(w, r, id, sp, model.CodeE5006, http.StatusBadRequest)
		return
	}
	antwort, err := s.verarbeiten(ctx, anfrageAus(r, id))
	if err != nil {
		s.schreibeFehler(w, r, id, sp, antwort, err)
		return
	}
	s.schreibeAntwort(w, r, id, sp, antwort)
}
