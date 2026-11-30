package integration_test

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/inbound"
)

// Die Redaction aus dem Pfad über beide Modi (LH-FA-14, LH-QA-04, SPEC-118 Nr. 3 und 12): Aufzeichnen und Abspielen bilden denselben Match-Key, und ein
// JSON-`$batch` wird unverändert weitergeleitet, aber nicht abgelegt.

const pfadBatch = `{"requests":[{"id":"1","method":"GET","url":"Products","headers":{"Authorization":"S3CR3T-BATCH"}}]}`

// pfadDienst liefert je Pfad einen festen Body und hält die Bodies, die er empfing.
type pfadDienst struct {
	srv     *httptest.Server
	mu      sync.Mutex
	gesehen []string
}

func pfadAntworten() map[string]string {
	return map[string]string{
		"/odata/Users(1)/password": `{"value":"S3CR3T-ANT"}`,
		"/odata/$batch":            `{"responses":[{"id":"1","status":200,"headers":{"Set-Cookie":"S3CR3T-COOKIE"}}]}`,
		"/odata/password":          `{"value":"offene-antwort"}`,
	}
}

func neuerPfadDienst(t *testing.T) *pfadDienst {
	t.Helper()
	d := &pfadDienst{}
	d.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		d.mu.Lock()
		d.gesehen = append(d.gesehen, string(b))
		d.mu.Unlock()
		if r.URL.Path == "/odata/$metadata" {
			w.Header().Set("Content-Type", "application/xml")
			_, _ = io.WriteString(w, csdlText)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, pfadAntworten()[r.URL.Path])
	}))
	t.Cleanup(d.srv.Close)
	return d
}

func (d *pfadDienst) bodies() []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return slices.Clone(d.gesehen)
}

// TestReplayPfadWieRecord (I10, I14): Aufzeichnen, Import, Workspace, Abspielen. Unter dem Geheimnis-Pfad trifft ein anderer Wert derselben Eigenschaft
// den aufgezeichneten Austausch, die Antwort trägt den Marker und `X-Recorder-Match-Redacted`; ein JSON-`$batch` ist ODR-E5001; im ersten Segment trifft
// nur der aufgezeichnete Wert. Keine Datei unter DATA_DIR trägt einen Wert des Geheimnis-Pfads oder des `$batch`.
func TestReplayPfadWieRecord(t *testing.T) {
	ctx := context.Background()
	ref := neuerPfadDienst(t)
	dir := t.TempDir()
	rec := hochgefahren(ctx, t, konfig(t, "record", dir, ref.srv.URL+"/odata"))
	sessions, err := rec.Sessions().List(ctx)
	if err != nil || len(sessions) != 1 {
		t.Fatalf("erste Session: %+v, %v", sessions, err)
	}
	rc := neuerClient(t, rec.Adresse())
	rc.hole(anfrage{"/odata/$metadata", acceptXML}, nil)
	rc.sende("PUT", "/odata/Users(1)/password", `{"value":"S3CR3T-ALT"}`, "", nil)
	rc.sende("GET", "/odata/Users(1)/password", "", "", nil)
	rc.sende("POST", "/odata/$batch", pfadBatch, "", nil)
	rc.sende("PUT", "/odata/password", `{"value":"offen-alt"}`, "", nil)
	if _, err := rec.Sessions().Beenden(ctx, sessions[0].ID); err != nil {
		t.Fatalf("Beenden: %v", err)
	}
	erg, err := rec.Import().Import(ctx, inbound.ImportAnfrage{
		ImportID: "pfad-import", ServiceID: serviceID, SourceSessionIDs: []string{sessions[0].ID}, MetadataHash: csdlHash(),
	})
	if err != nil || !erg.Neu {
		t.Fatalf("Import: %+v, %v", erg, err)
	}
	ws, err := rec.Workspaces().Create(ctx, erg.Import.BaselineSnapshotID, "")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := rec.Herunterfahren(ctx); err != nil {
		t.Fatalf("Herunterfahren(record): %v", err)
	}
	geheimnisse := []string{"S3CR3T-ALT", "S3CR3T-NEU", "S3CR3T-ANT", "S3CR3T-BATCH", "S3CR3T-COOKIE"}
	if _, funde := durchsuche(t, dir, geheimnisse); len(funde) != 0 {
		t.Errorf("nach der Aufnahme: %v", funde)
	}
	if _, funde := durchsuche(t, dir, []string{"offen-alt", "offene-antwort"}); len(funde) == 0 {
		t.Errorf("die Suche findet die Werte im ersten Segment nicht: ohne sie ist der Leerstand nichts wert")
	}

	rep := hochgefahren(ctx, t, konfig(t, "replay", dir, ref.srv.URL+"/odata", "REPLAY_REDACTED_BODIES=true"))
	vor := len(ref.bodies())
	pc := neuerClient(t, rep.Adresse())
	z := map[string]string{"X-Recorder-Workspace": ws.ID, "X-Recorder-Recording-Session": sessions[0].ID, "X-Recorder-Replay-Session": "rep-pfad"}
	for _, f := range []struct {
		methode, pfad, body string
		status              int
		antwort, redigiert  string
	}{
		{"PUT", "/odata/Users(1)/password", `{"value":"S3CR3T-NEU"}`, 200, `{"value":"[REDACTED]"}`, "true"},
		{"GET", "/odata/Users(1)/password", "", 200, `{"value":"[REDACTED]"}`, ""},
		{"PUT", "/odata/password", `{"value":"offen-alt"}`, 200, `{"value":"offene-antwort"}`, ""},
		{"PUT", "/odata/password", `{"value":"offen-neu"}`, 404, "ODR-E5001", ""},
		{"POST", "/odata/$batch", pfadBatch, 404, "ODR-E5001", ""},
	} {
		w := pc.sende(f.methode, f.pfad, f.body, "", z)
		ok := string(w.body) == f.antwort
		if f.status != 200 {
			ok = bytes.Contains(w.body, []byte(f.antwort))
		}
		if w.status != f.status || !ok || w.header.Get("X-Recorder-Match-Redacted") != f.redigiert {
			t.Errorf("%s %s %s: %d %s, X-Recorder-Match-Redacted %q", f.methode, f.pfad, f.body, w.status, w.body, w.header.Get("X-Recorder-Match-Redacted"))
		}
	}
	if err := rep.Herunterfahren(ctx); err != nil {
		t.Fatalf("Herunterfahren(replay): %v", err)
	}
	if n := len(ref.bodies()) - vor; n != 0 {
		t.Errorf("der Replay erreichte den Upstream %d-mal", n)
	}
	if _, funde := durchsuche(t, dir, geheimnisse); len(funde) != 0 {
		t.Errorf("nach dem Replay: %v", funde)
	}
}

// TestRecordBatchJSONWeiterleitung (I11): ein JSON-`$batch` geht byte-gleich zum Upstream und seine Antwort byte-gleich zum Client; der Austausch ist
// `failed` und trägt keinen Wert in der Ablage. Bei beendetem Upstream ist die Antwort ODR-E4001 und der Austausch ebenfalls `failed`.
func TestRecordBatchJSONWeiterleitung(t *testing.T) {
	ctx := context.Background()
	ref := neuerPfadDienst(t)
	dir := t.TempDir()
	rec := hochgefahren(ctx, t, konfig(t, "record", dir, ref.srv.URL+"/odata"))
	sessions, err := rec.Sessions().List(ctx)
	if err != nil || len(sessions) != 1 {
		t.Fatalf("erste Session: %+v, %v", sessions, err)
	}
	rc := neuerClient(t, rec.Adresse())
	w := rc.sende("POST", "/odata/$batch", pfadBatch, "", nil)
	if w.status != 200 || string(w.body) != pfadAntworten()["/odata/$batch"] || !slices.Equal(ref.bodies(), []string{pfadBatch}) {
		t.Errorf("Weiterleitung: %d %s, der Upstream sah %q", w.status, w.body, ref.bodies())
	}
	ref.srv.Close()
	if w := rc.sende("POST", "/odata/$batch", pfadBatch, "", nil); w.status != 502 || !bytes.Contains(w.body, []byte("ODR-E4001")) {
		t.Errorf("toter Upstream: %d %s", w.status, w.body)
	}
	if _, err := rec.Sessions().Beenden(ctx, sessions[0].ID); err != nil {
		t.Fatalf("Beenden: %v", err)
	}
	seite, err := rec.Inspektion().Exchanges(ctx, sessions[0].ID, inbound.Seite{})
	if err != nil || len(seite.Eintraege) != 2 {
		t.Fatalf("Exchanges: %+v, %v", seite, err)
	}
	for _, e := range seite.Eintraege {
		if e.Capture != model.CaptureFailed || e.Path != "/$batch" {
			t.Errorf("Exchange %q: %s", e.Path, e.Capture)
		}
	}
	if err := rec.Herunterfahren(ctx); err != nil {
		t.Fatalf("Herunterfahren: %v", err)
	}
	if _, funde := durchsuche(t, dir, []string{"S3CR3T-BATCH", "S3CR3T-COOKIE"}); len(funde) != 0 {
		t.Errorf("Wert in der Ablage: %v", funde)
	}
}
