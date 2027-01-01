// Package outboundtest enthält die Vertragstests der Outbound Ports (SPEC-105): Sie laufen
// gegen jeden Adapter, der den Port erfüllt.
package outboundtest

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
)

// Verbindung ist eine frische, leere Persistenz mit den Hilfen, die der Vertrag braucht.
type Verbindung struct {
	Sessions  outbound.SessionRepository
	Recording outbound.RecordingRepository
	Metadata  outbound.MetadataRepository
	Snapshots outbound.SnapshotRepository
	Imports   outbound.ImportRepository
	Coverage  outbound.CoverageRepository
	// Workspaces, Entities, Cursors, Wartung und Transaktion tragen SPEC-108.
	Workspaces  outbound.WorkspaceRepository
	Entities    outbound.EntityRepository
	Links       outbound.LinkRepository
	Cursors     outbound.CursorRepository
	Wartung     outbound.StorageMaintenance
	Transaktion outbound.WorkspaceTransactor
	// Zeilen zählt die Zeilen einer Tabelle, auch die, die kein Port mehr erreicht.
	Zeilen func(t *testing.T, tabelle string) int
	// VerletzeFremdschluessel legt eine Zeile ohne Elternzeile an, an der kein Port etwas merkt.
	VerletzeFremdschluessel func(t *testing.T)
	// VerletzeCheck legt eine Zeile an, die ein CHECK-Constraint des Schemas verletzt.
	VerletzeCheck func(t *testing.T)
	// FuegeDienstHinzu legt einen Service an, den Sessions referenzieren dürfen.
	FuegeDienstHinzu func(t *testing.T, id string)
	// MacheZurBaselineQuelle trägt die Session als Quelle einer Baseline ein.
	MacheZurBaselineQuelle func(t *testing.T, sessionID string)
	// FuegeWorkspaceSnapshotHinzu legt einen Snapshot der Art workspace an, den kein Port der
	// Baselines sehen darf.
	FuegeWorkspaceSnapshotHinzu func(t *testing.T, id, serviceID string)
	// BrichNachLoeschenAb ruft abbruch, sobald die nächste Operation Zeilen aus der Tabelle
	// gelöscht hat und noch nicht fertig ist.
	BrichNachLoeschenAb func(t *testing.T, tabelle string, abbruch context.CancelFunc)
	// BrichNachImportAb ruft abbruch, sobald die nächste Publikation den Import-Eintrag
	// geschrieben hat und noch nicht fertig ist.
	BrichNachImportAb func(t *testing.T, abbruch context.CancelFunc)
}

// Neu liefert je Aufruf eine frische Verbindung.
type Neu func(t *testing.T) Verbindung

func t0() time.Time { return time.Date(2026, 10, 19, 10, 0, 0, 123456789, time.UTC) }

func session(id, dienst string, minuten int) model.Session {
	return model.Session{ID: id, ServiceID: dienst, CreatedAt: t0().Add(time.Duration(minuten) * time.Minute), Status: model.SessionOpen}
}

func exchange(sessionID, id string, seq int) model.Exchange {
	return model.Exchange{
		ID: id, SessionID: sessionID, SequenceNo: seq, Method: "GET", Path: "/Products", RawQuery: "$top=10",
		MatchKey: "sha256:abc", StartedAt: t0(), FinishedAt: t0().Add(time.Second),
		RequestHeaders: map[string][]string{"Accept": {"application/json"}}, RequestBody: model.BodyAbsent,
		ResponseStatus: 200, ResponseHeaders: map[string][]string{"Content-Type": {"application/json"}},
		ResponseBody: model.BodyPresent, ResponseBlob: "sha256:def", Capture: model.CaptureComplete,
		RequestRedact: model.RedactionNone, ResponseRedact: model.RedactionNone,
		Integrity: model.IntegrityVerified, Equivalence: model.EquivalenceByte,
	}
}

func erwarte(t *testing.T, err, soll error) {
	t.Helper()
	if !errors.Is(err, soll) {
		t.Fatalf("Fehler %v, erwartet %v", err, soll)
	}
}

func ok(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("Fehler %v", err)
	}
}

// RunSessionVertrag prüft SPEC-105 Nr. 1 bis 6.
func RunSessionVertrag(t *testing.T, neu Neu) {
	for _, f := range []struct {
		name string
		lauf func(*testing.T, Neu)
	}{
		{"Create und Get", sessionFall1},
		{"Create lehnt Ungültiges, Doppeltes und unbekannten Service ab", sessionFall2},
		{"Get einer unbekannten Kennung", sessionFall3},
		{"SetStatus erlaubt nur open nach complete oder incomplete", sessionFall4},
		{"List und FindOpen ordnen nach Zeit und Kennung", sessionFall5},
		{"Delete nimmt Exchanges mit und achtet Baseline-Quellen", sessionFall6},
		{"List ordnet nach Zeit, nicht nach Text", sessionFall7},
		{"Zeiten außerhalb der Jahre 1 bis 9999 sind ungültig", sessionFall8},
		{"abgebrochener Kontext beendet jede Operation ohne Änderung", sessionFall9},
	} {
		t.Run(f.name, func(t *testing.T) { f.lauf(t, neu) })
	}
}

func sessionFall1(t *testing.T, neu Neu) {
	ctx := context.Background()
	v := neu(t)
	v.FuegeDienstHinzu(t, "d")
	s := session("s1", "d", 0)
	ok(t, v.Sessions.Create(ctx, s))
	got, err := v.Sessions.Get(ctx, "s1")
	ok(t, err)
	if got.ID != s.ID || got.ServiceID != "d" || got.Status != model.SessionOpen || !got.CreatedAt.Equal(s.CreatedAt) {
		t.Fatalf("gelesen %+v, geschrieben %+v", got, s)
	}
}

func sessionFall2(t *testing.T, neu Neu) {
	ctx := context.Background()
	v := neu(t)
	v.FuegeDienstHinzu(t, "d")
	for name, s := range map[string]model.Session{
		"nicht open":   {ID: "x", ServiceID: "d", CreatedAt: t0(), Status: model.SessionComplete},
		"ohne Kennung": {ServiceID: "d", CreatedAt: t0(), Status: model.SessionOpen},
		"ohne Service": {ID: "x", CreatedAt: t0(), Status: model.SessionOpen},
	} {
		if err := v.Sessions.Create(ctx, s); !errors.Is(err, model.ErrUngueltig) {
			t.Fatalf("%s: Fehler %v", name, err)
		}
	}
	ok(t, v.Sessions.Create(ctx, session("s1", "d", 0)))
	erwarte(t, v.Sessions.Create(ctx, session("s1", "d", 1)), outbound.ErrBereitsVorhanden)
	erwarte(t, v.Sessions.Create(ctx, session("s2", "fremd", 1)), outbound.ErrDienstUnbekannt)
	// Reihenfolge: Kennung vor Service.
	erwarte(t, v.Sessions.Create(ctx, session("s1", "fremd", 2)), outbound.ErrBereitsVorhanden)
	if _, err := v.Sessions.Get(ctx, "s2"); !errors.Is(err, outbound.ErrNichtGefunden) {
		t.Fatalf("Session mit unbekanntem Service wurde angelegt: %v", err)
	}
}

func sessionFall3(t *testing.T, neu Neu) {
	ctx := context.Background()
	_, err := neu(t).Sessions.Get(ctx, "gibt-es-nicht")
	erwarte(t, err, outbound.ErrNichtGefunden)
}

func sessionFall4(t *testing.T, neu Neu) {
	ctx := context.Background()
	v := neu(t)
	v.FuegeDienstHinzu(t, "d")
	for i, ziel := range []model.SessionStatus{model.SessionComplete, model.SessionIncomplete} {
		id := fmt.Sprintf("s%d", i)
		ok(t, v.Sessions.Create(ctx, session(id, "d", i)))
		ok(t, v.Sessions.SetStatus(ctx, id, ziel))
		got, err := v.Sessions.Get(ctx, id)
		ok(t, err)
		if got.Status != ziel {
			t.Fatalf("Zustand %s, erwartet %s", got.Status, ziel)
		}
		for _, weiter := range []model.SessionStatus{model.SessionOpen, model.SessionComplete, model.SessionIncomplete} {
			erwarte(t, v.Sessions.SetStatus(ctx, id, weiter), outbound.ErrUngueltigerUebergang)
		}
		if got, _ := v.Sessions.Get(ctx, id); got.Status != ziel {
			t.Fatalf("abgelehnter Wechsel änderte den Zustand: %s", got.Status)
		}
	}
	ok(t, v.Sessions.Create(ctx, session("o", "d", 5)))
	erwarte(t, v.Sessions.SetStatus(ctx, "o", model.SessionOpen), outbound.ErrUngueltigerUebergang)
	erwarte(t, v.Sessions.SetStatus(ctx, "o", "kaputt"), outbound.ErrUngueltigerUebergang)
	erwarte(t, v.Sessions.SetStatus(ctx, "gibt-es-nicht", model.SessionComplete), outbound.ErrNichtGefunden)
}

func sessionFall5(t *testing.T, neu Neu) {
	ctx := context.Background()
	v := neu(t)
	v.FuegeDienstHinzu(t, "a")
	v.FuegeDienstHinzu(t, "b")
	ok(t, v.Sessions.Create(ctx, session("z", "a", 0)))
	ok(t, v.Sessions.Create(ctx, session("m", "a", 0)))
	ok(t, v.Sessions.Create(ctx, session("k", "b", 1)))
	ok(t, v.Sessions.Create(ctx, session("a1", "a", 2)))
	ok(t, v.Sessions.SetStatus(ctx, "m", model.SessionComplete))
	ids := func(l []model.Session) []string {
		out := []string{}
		for _, s := range l {
			out = append(out, s.ID)
		}
		return out
	}
	l, err := v.Sessions.List(ctx, "a")
	ok(t, err)
	if got := ids(l); !reflect.DeepEqual(got, []string{"m", "z", "a1"}) {
		t.Fatalf("List a: %v", got)
	}
	o, err := v.Sessions.FindOpen(ctx)
	ok(t, err)
	if got := ids(o); !reflect.DeepEqual(got, []string{"z", "k", "a1"}) {
		t.Fatalf("FindOpen: %v", got)
	}
	l, err = v.Sessions.List(ctx, "unbekannt")
	ok(t, err)
	if l == nil || len(l) != 0 {
		t.Fatalf("unbekannter Service: %v", l)
	}
	_, err = v.Sessions.List(ctx, "")
	erwarte(t, err, model.ErrUngueltig)
}

func sessionFall6(t *testing.T, neu Neu) {
	ctx := context.Background()
	v := neu(t)
	v.FuegeDienstHinzu(t, "d")
	ok(t, v.Sessions.Create(ctx, session("s", "d", 0)))
	ok(t, v.Recording.Append(ctx, exchange("s", "e1", 1)))
	ok(t, v.Sessions.Create(ctx, session("q", "d", 1)))
	ok(t, v.Recording.Append(ctx, exchange("q", "e2", 1)))
	v.MacheZurBaselineQuelle(t, "q")
	erwarte(t, v.Sessions.Delete(ctx, "q"), outbound.ErrReferenziert)
	if _, err := v.Recording.Get(ctx, "e2"); err != nil {
		t.Fatalf("Exchange einer referenzierten Session ging verloren: %v", err)
	}
	ok(t, v.Sessions.Delete(ctx, "s"))
	_, err := v.Recording.Get(ctx, "e1")
	erwarte(t, err, outbound.ErrNichtGefunden)
	if _, err := v.Recording.Get(ctx, "e2"); err != nil {
		t.Fatalf("Delete nahm den Exchange einer anderen Session mit: %v", err)
	}
	_, err = v.Sessions.Get(ctx, "s")
	erwarte(t, err, outbound.ErrNichtGefunden)
	erwarte(t, v.Sessions.Delete(ctx, "s"), outbound.ErrNichtGefunden)
}

// RunRecordingVertrag prüft SPEC-105 Nr. 7 bis 14; gleichzeitige Schreiber zu Nr. 14 gehören den Tests des Adapters.
func RunRecordingVertrag(t *testing.T, neu Neu) {
	for _, f := range []struct {
		name string
		lauf func(*testing.T, Neu)
	}{
		{"Append und Get tragen alle Felder", recordingFall1},
		{"Append prüft Session und Zustand", recordingFall2},
		{"sequence_no ist lückenlos", recordingFall3},
		{"gleichzeitige Anhänge ordnen sich", recordingFall4},
		{"doppelte Kennung ändert nichts", recordingFall5},
		{"ungültige Exchanges werden abgelehnt", recordingFall6},
		{"Get und ListBySession bei Unbekanntem und Leerem", recordingFall7},
		{"Header-Randformen", recordingFall8},
		{"abgebrochener Kontext beendet jede Operation ohne Änderung", recordingFall9},
		{"ListBySession ordnet nach sequence_no, nicht nach Kennung", recordingFall10},
		{"ListByMatchKey liefert die Treffer des Keys und die größte Nummer", recordingFall11},
		{"ListByMatchKey bei Unbekanntem, Leerem und ohne Treffer", recordingFall12},
	} {
		t.Run(f.name, func(t *testing.T) { f.lauf(t, neu) })
	}
}

func offeneSession(t *testing.T, neu Neu) Verbindung {
	t.Helper()
	v := neu(t)
	v.FuegeDienstHinzu(t, "d")
	ok(t, v.Sessions.Create(context.Background(), session("s", "d", 0)))
	return v
}

func recordingFall1(t *testing.T, neu Neu) {
	ctx := context.Background()
	v := offeneSession(t, neu)
	e := exchange("s", "e1", 1)
	ok(t, v.Recording.Append(ctx, e))
	got, err := v.Recording.Get(ctx, "e1")
	ok(t, err)
	if !got.StartedAt.Equal(e.StartedAt) || !got.FinishedAt.Equal(e.FinishedAt) {
		t.Fatalf("Zeiten: %v %v", got.StartedAt, got.FinishedAt)
	}
	got.StartedAt, got.FinishedAt = e.StartedAt, e.FinishedAt
	if !reflect.DeepEqual(got, e) {
		t.Fatalf("gelesen %+v\ngeschrieben %+v", got, e)
	}
}

func recordingFall2(t *testing.T, neu Neu) {
	ctx := context.Background()
	v := offeneSession(t, neu)
	erwarte(t, v.Recording.Append(ctx, exchange("fremd", "e1", 1)), outbound.ErrNichtGefunden)
	ok(t, v.Sessions.SetStatus(ctx, "s", model.SessionComplete))
	erwarte(t, v.Recording.Append(ctx, exchange("s", "e1", 1)), outbound.ErrSessionGeschlossen)
	ok(t, v.Sessions.Create(ctx, session("i", "d", 1)))
	ok(t, v.Sessions.SetStatus(ctx, "i", model.SessionIncomplete))
	erwarte(t, v.Recording.Append(ctx, exchange("i", "e2", 1)), outbound.ErrSessionGeschlossen)
	if _, err := v.Recording.Get(ctx, "e1"); !errors.Is(err, outbound.ErrNichtGefunden) {
		t.Fatalf("Exchange an geschlossene Session angehängt: %v", err)
	}
}

func recordingFall3(t *testing.T, neu Neu) {
	ctx := context.Background()
	v := offeneSession(t, neu)
	erwarte(t, v.Recording.Append(ctx, exchange("s", "e0", 0)), model.ErrUngueltig)
	erwarte(t, v.Recording.Append(ctx, exchange("s", "e2", 2)), outbound.ErrUngueltigeSequenz)
	ok(t, v.Recording.Append(ctx, exchange("s", "e1", 1)))
	erwarte(t, v.Recording.Append(ctx, exchange("s", "e1b", 1)), outbound.ErrUngueltigeSequenz)
	erwarte(t, v.Recording.Append(ctx, exchange("s", "e3", 3)), outbound.ErrUngueltigeSequenz)
	ok(t, v.Recording.Append(ctx, exchange("s", "e2", 2)))
	l, err := v.Recording.ListBySession(ctx, "s")
	ok(t, err)
	if len(l) != 2 || l[0].ID != "e1" || l[1].ID != "e2" {
		t.Fatalf("Reihenfolge: %v", l)
	}
}

func recordingFall4(t *testing.T, neu Neu) {
	ctx := context.Background()
	v := offeneSession(t, neu)
	const n = 8
	fehler := make([]error, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			fehler[i] = v.Recording.Append(ctx, exchange("s", fmt.Sprintf("e%d", i), 1))
		}()
	}
	wg.Wait()
	erfolge := 0
	for _, err := range fehler {
		switch {
		case err == nil:
			erfolge++
		case !errors.Is(err, outbound.ErrUngueltigeSequenz):
			t.Fatalf("unerwarteter Fehler %v", err)
		}
	}
	if erfolge != 1 {
		t.Fatalf("%d Anhänge mit sequence_no 1 gelangen", erfolge)
	}
}

func recordingFall5(t *testing.T, neu Neu) {
	ctx := context.Background()
	v := offeneSession(t, neu)
	ok(t, v.Recording.Append(ctx, exchange("s", "e1", 1)))
	anders := exchange("s", "e1", 5)
	anders.Path = "/Anders"
	erwarte(t, v.Recording.Append(ctx, anders), outbound.ErrBereitsVorhanden)
	// Reihenfolge: Session vor Kennung, Kennung vor Sequenz.
	erwarte(t, v.Recording.Append(ctx, exchange("fremd", "e1", 1)), outbound.ErrNichtGefunden)
	got, err := v.Recording.Get(ctx, "e1")
	ok(t, err)
	if got.Path != "/Products" || got.SequenceNo != 1 {
		t.Fatalf("gespeicherter Exchange wurde überschrieben: %+v", got)
	}
}

func recordingFall6(t *testing.T, neu Neu) {
	ctx := context.Background()
	v := offeneSession(t, neu)
	fehlerhaft := map[string]func(*model.Exchange){
		"ohne Kennung":                func(e *model.Exchange) { e.ID = "" },
		"ohne Methode":                func(e *model.Exchange) { e.Method = "" },
		"unbekannter Capture-Zustand": func(e *model.Exchange) { e.Capture = "kaputt" },
		"present ohne Blob":           func(e *model.Exchange) { e.ResponseBlob = "" },
		"Blob ohne present":           func(e *model.Exchange) { e.RequestBlob = "sha256:x" },
		"match_key leer bei complete": func(e *model.Exchange) { e.MatchKey = "" },
		"discarded bei complete":      func(e *model.Exchange) { e.ResponseBody, e.ResponseBlob = model.BodyDiscarded, "" },
		"unsafe Request ohne failed":  func(e *model.Exchange) { e.RequestRedact = model.RedactionUnsafe },
		"unsafe Response ohne none":   func(e *model.Exchange) { e.ResponseRedact = model.RedactionUnsafe },
		"ohne Startzeit":              func(e *model.Exchange) { e.StartedAt = time.Time{} },
		"Startzeit nach Jahr 9999":    func(e *model.Exchange) { e.StartedAt = time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC) },
		"finished_at vor started_at":  func(e *model.Exchange) { e.FinishedAt = e.StartedAt.Add(-time.Second) },
		"finished_at nach Jahr 9999":  func(e *model.Exchange) { e.FinishedAt = time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC) },
		"Status unter 100":            func(e *model.Exchange) { e.ResponseStatus = 99 },
		"Status über 599":             func(e *model.Exchange) { e.ResponseStatus = 600 },
		"negativer Status":            func(e *model.Exchange) { e.ResponseStatus = -1 },
		"Header kein UTF-8":           func(e *model.Exchange) { e.RequestHeaders = map[string][]string{"X": {"\xff"}} },
		"unsafe Request ohne failed, Body verworfen": func(e *model.Exchange) {
			e.RequestBody, e.RequestRedact, e.Capture = model.BodyDiscarded, model.RedactionUnsafe, model.CaptureIncomplete
		},
		"unsafe Request mit Body": func(e *model.Exchange) {
			e.MatchKey, e.Capture, e.RequestRedact = "", model.CaptureFailed, model.RedactionUnsafe
		},
	}
	for name, mut := range fehlerhaft {
		e := exchange("s", "x", 1)
		mut(&e)
		if err := v.Recording.Append(ctx, e); !errors.Is(err, model.ErrUngueltig) {
			t.Fatalf("%s: Fehler %v", name, err)
		}
	}
	if l, err := v.Recording.ListBySession(ctx, "s"); err != nil || len(l) != 0 {
		t.Fatalf("ungültige Exchanges wurden gespeichert: %v %v", l, err)
	}
	fehlgeschlagen := exchange("s", "f", 1)
	fehlgeschlagen.MatchKey, fehlgeschlagen.Capture = "", model.CaptureFailed
	fehlgeschlagen.RequestRedact, fehlgeschlagen.RequestBody = model.RedactionUnsafe, model.BodyDiscarded
	ok(t, v.Recording.Append(ctx, fehlgeschlagen))
}

func recordingFall7(t *testing.T, neu Neu) {
	ctx := context.Background()
	v := offeneSession(t, neu)
	_, err := v.Recording.Get(ctx, "gibt-es-nicht")
	erwarte(t, err, outbound.ErrNichtGefunden)
	_, err = v.Recording.ListBySession(ctx, "gibt-es-nicht")
	erwarte(t, err, outbound.ErrNichtGefunden)
	l, err := v.Recording.ListBySession(ctx, "s")
	ok(t, err)
	if l == nil || len(l) != 0 {
		t.Fatalf("leere Session: %v", l)
	}
}

func recordingFall8(t *testing.T, neu Neu) {
	ctx := context.Background()
	v := offeneSession(t, neu)
	a := exchange("s", "e1", 1)
	a.RequestHeaders, a.ResponseHeaders, a.ResponseStatus = nil, nil, 0
	b := exchange("s", "e2", 2)
	b.RequestHeaders, b.ResponseHeaders = map[string][]string{}, map[string][]string{}
	ok(t, v.Recording.Append(ctx, a))
	ok(t, v.Recording.Append(ctx, b))
	ga, err := v.Recording.Get(ctx, "e1")
	ok(t, err)
	gb, err := v.Recording.Get(ctx, "e2")
	ok(t, err)
	if ga.RequestHeaders == nil || len(ga.RequestHeaders) != 0 {
		t.Fatalf("Request-Header ohne Wert: %#v", ga.RequestHeaders)
	}
	if ga.ResponseHeaders != nil || ga.ResponseStatus != 0 {
		t.Fatalf("Response ohne Wert: %#v %d", ga.ResponseHeaders, ga.ResponseStatus)
	}
	if gb.ResponseHeaders == nil || len(gb.ResponseHeaders) != 0 {
		t.Fatalf("leere Response-Header: %#v", gb.ResponseHeaders)
	}
}

func sessionFall7(t *testing.T, neu Neu) {
	ctx := context.Background()
	v := neu(t)
	v.FuegeDienstHinzu(t, "d")
	ganz := time.Date(2026, 10, 19, 10, 0, 0, 0, time.UTC)
	zeiten := []struct {
		id string
		t  time.Time
	}{
		{"b-halb", ganz.Add(500 * time.Millisecond)},
		{"a-ganz", ganz},
		{"c-12", ganz.Add(120 * time.Millisecond)},
		{"d-1", ganz.Add(100 * time.Millisecond)},
		// 09:00 in UTC-5 sind 14:00 UTC: die Uhrzeit des Texts läge vor 10:00, die Zeit danach.
		{"e-zone", time.Date(2026, 10, 19, 9, 0, 0, 0, time.FixedZone("m5", -5*3600))},
	}
	for _, z := range zeiten {
		s := session(z.id, "d", 0)
		s.CreatedAt = z.t
		ok(t, v.Sessions.Create(ctx, s))
	}
	l, err := v.Sessions.List(ctx, "d")
	ok(t, err)
	var ids []string
	for _, s := range l {
		ids = append(ids, s.ID)
	}
	if want := []string{"a-ganz", "d-1", "c-12", "b-halb", "e-zone"}; !reflect.DeepEqual(ids, want) {
		t.Fatalf("Reihenfolge %v, erwartet %v", ids, want)
	}
}

func sessionFall8(t *testing.T, neu Neu) {
	ctx := context.Background()
	v := neu(t)
	v.FuegeDienstHinzu(t, "d")
	for name, z := range map[string]time.Time{
		"Jahr 10000": time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC),
		"Jahr 0":     time.Date(0, 1, 1, 0, 0, 0, 0, time.UTC),
	} {
		s := session("s", "d", 0)
		s.CreatedAt = z
		if err := v.Sessions.Create(ctx, s); !errors.Is(err, model.ErrUngueltig) {
			t.Fatalf("%s: Fehler %v", name, err)
		}
	}
	ok(t, v.Sessions.Create(ctx, session("s", "d", 0)))
	if l, err := v.Sessions.List(ctx, "d"); err != nil || len(l) != 1 {
		t.Fatalf("List nach ungültigen Zeiten: %v %v", l, err)
	}
}

func sessionFall9(t *testing.T, neu Neu) {
	bg := context.Background()
	v := neu(t)
	v.FuegeDienstHinzu(t, "d")
	ok(t, v.Sessions.Create(bg, session("s", "d", 0)))
	ok(t, v.Recording.Append(bg, exchange("s", "e", 1)))
	ctx, abbruch := context.WithCancel(bg)
	abbruch()
	erwarte(t, v.Sessions.Create(ctx, session("neu", "d", 1)), context.Canceled)
	_, err := v.Sessions.Get(ctx, "s")
	erwarte(t, err, context.Canceled)
	erwarte(t, v.Sessions.SetStatus(ctx, "s", model.SessionComplete), context.Canceled)
	_, err = v.Sessions.List(ctx, "d")
	erwarte(t, err, context.Canceled)
	_, err = v.Sessions.FindOpen(ctx)
	erwarte(t, err, context.Canceled)
	erwarte(t, v.Sessions.Delete(ctx, "s"), context.Canceled)
	if _, err := v.Sessions.Get(bg, "neu"); !errors.Is(err, outbound.ErrNichtGefunden) {
		t.Fatalf("Create trotz Abbruch: %v", err)
	}
	if got, err := v.Sessions.Get(bg, "s"); err != nil || got.Status != model.SessionOpen {
		t.Fatalf("SetStatus trotz Abbruch: %v %v", got, err)
	}
	if _, err := v.Recording.Get(bg, "e"); err != nil {
		t.Fatalf("Delete trotz Abbruch: %v", err)
	}
}

func recordingFall9(t *testing.T, neu Neu) {
	v := offeneSession(t, neu)
	bg := context.Background()
	ok(t, v.Recording.Append(bg, exchange("s", "e1", 1)))
	ctx, abbruch := context.WithCancel(bg)
	abbruch()
	erwarte(t, v.Recording.Append(ctx, exchange("s", "e2", 2)), context.Canceled)
	_, err := v.Recording.Get(ctx, "e1")
	erwarte(t, err, context.Canceled)
	_, err = v.Recording.ListBySession(ctx, "s")
	erwarte(t, err, context.Canceled)
	abgelaufen, ende := context.WithDeadline(bg, t0())
	defer ende()
	// Bekannte, unbekannte und leere Session, bekannter und leerer Key: der Fehler des Kontexts geht allem voraus.
	for beendet, soll := range map[context.Context]error{ctx: context.Canceled, abgelaufen: context.DeadlineExceeded} {
		for _, session := range []string{"s", "gibt-es-nicht", ""} {
			for _, key := range []string{"sha256:abc", ""} {
				l, n, err := v.Recording.ListByMatchKey(beendet, session, key)
				if !errors.Is(err, soll) || errors.Is(err, outbound.ErrNichtGefunden) || len(l) != 0 || n != 0 {
					t.Errorf("ListByMatchKey(%q, %q): %v %d %v, erwartet %v", session, key, l, n, err, soll)
				}
			}
		}
	}
	if l, err := v.Recording.ListBySession(bg, "s"); err != nil || len(l) != 1 {
		t.Fatalf("Append trotz Abbruch: %v %v", l, err)
	}
}

// gleichWieGeschrieben meldet, wo sich got von der geschriebenen und von der mit Get gelesenen Exchange unterscheidet.
func gleichWieGeschrieben(t *testing.T, v Verbindung, got, geschrieben model.Exchange) {
	t.Helper()
	gelesen, err := v.Recording.Get(context.Background(), geschrieben.ID)
	ok(t, err)
	if !reflect.DeepEqual(got, gelesen) {
		t.Errorf("ListByMatchKey %+v\nGet %+v", got, gelesen)
	}
	if !got.StartedAt.Equal(geschrieben.StartedAt) || !got.FinishedAt.Equal(geschrieben.FinishedAt) {
		t.Errorf("Zeiten: %v %v", got.StartedAt, got.FinishedAt)
	}
	got.StartedAt, got.FinishedAt = geschrieben.StartedAt, geschrieben.FinishedAt
	if !reflect.DeepEqual(got, geschrieben) {
		t.Errorf("gelesen %+v\ngeschrieben %+v", got, geschrieben)
	}
}

// vollerExchange trägt jedes Feld mit einem Wert, der nicht der Nullwert ist.
func vollerExchange(id string, seq int, key string) model.Exchange {
	e := exchange("s", id, seq)
	e.MatchKey, e.Method, e.Path, e.RawQuery = key, "POST", "/p/"+id, "q="+id
	e.KeyRedacted = true
	e.RequestHeaders = map[string][]string{"X-Id": {id, "zwei"}}
	e.RequestBody, e.RequestBlob = model.BodyPresent, "sha256:req-"+id
	e.ResponseStatus = 201
	e.ResponseHeaders = map[string][]string{"X-Antwort": {id}}
	e.ResponseBlob = "sha256:resp-" + id
	e.RequestRedact, e.ResponseRedact = model.RedactionApplied, model.RedactionApplied
	e.Integrity, e.Equivalence = model.IntegrityInvalid, model.EquivalenceSemantic
	return e
}

// mitKey ist exchange der Session s mit dem match_key key.
func mitKey(id string, seq int, key string) model.Exchange {
	e := exchange("s", id, seq)
	e.MatchKey = key
	return e
}

// recordingFall11 (SPEC-105 Nr. 14, 12): drei Treffer zwischen Exchanges anderer Keys, die Kennungen gegen die Folge der
// Nummern, Nachbar-Keys (Anfang, Verlängerung, andere Schreibweise); die größte Nummer liegt auf einem fremden Key, und eine
// zweite Session trägt denselben Key mit höheren Nummern.
func recordingFall11(t *testing.T, neu Neu) {
	ctx := context.Background()
	v := offeneSession(t, neu)
	const key = "sha256:abc"
	eins := vollerExchange("z", 1, key)
	drei := exchange("s", "m", 3)
	drei.RequestHeaders, drei.ResponseHeaders, drei.ResponseStatus = map[string][]string{}, nil, 0
	drei.ResponseBody, drei.ResponseBlob, drei.Capture = model.BodyAbsent, "", model.CaptureIncomplete
	sechs := vollerExchange("a", 6, key)
	for _, e := range []model.Exchange{eins, mitKey("y", 2, key+"d"), drei, mitKey("w", 4, "sha256:ab"), mitKey("v", 5, "sha256:ABC"),
		sechs, mitKey("q", 7, "sha256:fremd")} {
		ok(t, v.Recording.Append(ctx, e))
	}
	ok(t, v.Sessions.Create(ctx, session("t", "d", 1)))
	for seq := 1; seq <= 9; seq++ {
		ok(t, v.Recording.Append(ctx, exchange("t", fmt.Sprintf("t%d", seq), seq)))
	}
	l, hoechste, err := v.Recording.ListByMatchKey(ctx, "s", key)
	ok(t, err)
	if hoechste != 7 {
		t.Errorf("größte Nummer %d, erwartet 7", hoechste)
	}
	if len(l) != 3 || l[0].ID != "z" || l[1].ID != "m" || l[2].ID != "a" {
		t.Fatalf("Treffer: %+v, erwartet z, m, a", l)
	}
	for i, e := range []model.Exchange{eins, drei, sechs} {
		gleichWieGeschrieben(t, v, l[i], e)
	}
	if fremd, n, err := v.Recording.ListByMatchKey(ctx, "t", key); err != nil || len(fremd) != 9 || n != 9 || fremd[0].ID != "t1" {
		t.Errorf("zweite Session: %d Treffer, größte %d, %v", len(fremd), n, err)
	}
	// Jeder Nachbar-Key findet allein sich selbst; die größte Nummer hängt nicht am Key.
	nurEiner(t, v, 7, map[string]string{key + "d": "y", "sha256:ab": "w", "sha256:ABC": "v", "sha256:fremd": "q"})
}

// nurEiner prüft je Key, dass ListByMatchKey der Session s allein den Exchange id und die größte Nummer hoechste liefert.
func nurEiner(t *testing.T, v Verbindung, hoechste int, keys map[string]string) {
	t.Helper()
	for k, id := range keys {
		l, n, err := v.Recording.ListByMatchKey(context.Background(), "s", k)
		if err != nil || len(l) != 1 || l[0].ID != id || n != hoechste {
			t.Errorf("Key %q: %v %d %v, erwartet %s und %d", k, l, n, err, id, hoechste)
		}
	}
}

// recordingFall12 (SPEC-105 Nr. 14): unbekannte und leere Session sind ErrNichtGefunden, auch mit leerem Key; eine Session
// ohne Exchanges, ein Key ohne Treffer und der leere Key neben Exchanges mit und ohne Key sind eine leere Liste ohne Fehler.
func recordingFall12(t *testing.T, neu Neu) {
	ctx := context.Background()
	v := offeneSession(t, neu)
	for _, id := range []string{"gibt-es-nicht", ""} {
		for _, key := range []string{"sha256:abc", ""} {
			l, n, err := v.Recording.ListByMatchKey(ctx, id, key)
			if !errors.Is(err, outbound.ErrNichtGefunden) || len(l) != 0 || n != 0 {
				t.Errorf("ListByMatchKey(%q, %q): %v %d %v, erwartet ErrNichtGefunden", id, key, l, n, err)
			}
		}
	}
	leer := func(key string, hoechste int) {
		t.Helper()
		l, n, err := v.Recording.ListByMatchKey(ctx, "s", key)
		if err != nil || l == nil || len(l) != 0 || n != hoechste {
			t.Errorf("Key %q: %#v %d %v, erwartet leere Liste und %d", key, l, n, err, hoechste)
		}
	}
	leer("sha256:abc", 0)
	leer("", 0)
	ok(t, v.Recording.Append(ctx, exchange("s", "mit", 1)))
	ohne := exchange("s", "ohne", 2)
	ohne.MatchKey, ohne.Capture = "", model.CaptureFailed
	ok(t, v.Recording.Append(ctx, ohne))
	leer("", 2)
	leer("sha256:ohne-treffer", 2)
}

func recordingFall10(t *testing.T, neu Neu) {
	v := offeneSession(t, neu)
	ctx := context.Background()
	for i, id := range []string{"z", "m", "a"} {
		ok(t, v.Recording.Append(ctx, exchange("s", id, i+1)))
	}
	l, err := v.Recording.ListBySession(ctx, "s")
	ok(t, err)
	if len(l) != 3 || l[0].ID != "z" || l[1].ID != "m" || l[2].ID != "a" {
		t.Fatalf("Reihenfolge: %v", l)
	}
}
