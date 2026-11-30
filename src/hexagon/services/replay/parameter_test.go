package replay_test

import (
	"context"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// TestReplayParameter (SPEC-135 Nr. 7 c, SPEC-118 Nr. 13, LH-QA-04): der Replay gibt Regeln.RedactQueryParams als
// BodyRegeln.Parameter an den Redaktor: ein Request-Body mit anderem Wert unter dem gelisteten Namen in einer URL und mit
// anderer Benutzerangabe trifft den aufgezeichneten Austausch, dessen Key aus der redigierten Form gebildet ist.
func TestReplayParameter(t *testing.T) {
	u := neu(t)
	u.k.Regeln.RedactQueryParams = []string{"token"}
	redigiert := []byte(`{"next":"http://h/p?token=` + model.Marker + `"}`)
	aufnahme := mitBodyAnfrage([]byte(`{"next":"http://u:S3CR3T-1@h/p?token=S3CR3T-2"}`), "application/json")
	u.lege(u.austausch(1, u.keyMitBody(aufnahme, redigiert, model.RedactionApplied), true))
	resp, err := u.replay(context.Background(), mitBodyAnfrage([]byte(`{"next":"http://v:S3CR3T-3@h/p?token=S3CR3T-4"}`), "application/json"))
	if err != nil {
		t.Fatalf("Replay mit anderem Geheimnis: %v", err)
	}
	if got := seqVon(t, resp); got != 1 {
		t.Errorf("Austausch %d, erwartet 1", got)
	}
}
