package replay_test

import (
	"context"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// TestReplayPfadGeheimnisUndBatch (SPEC-135 Nr. 7 c, SPEC-118 Nr. 3 und 12): der Request-Body wird mit dem OData-Pfad nach dem Root redigiert. Unter einem
// Geheimnis-Pfad trifft jeder Wert den Key des redigierten Bodys, im ersten Segment nach dem Root nur der aufgezeichnete Wert. Ein JSON-`$batch` ist
// ODR-E5001, auch wenn die Ablage den Key trüge, den eine JSON-Redaction bildete.
func TestReplayPfadGeheimnisUndBatch(t *testing.T) {
	faelle := []struct {
		odata, abgelegt string
		status          model.RedactionStatus
		gesendet        string
		trifft          bool
	}{
		{"/Users(1)/password", `{"value":"[REDACTED]"}`, model.RedactionApplied, `{"value":"S1"}`, true},
		{"/Users(1)/password", `{"value":"[REDACTED]"}`, model.RedactionApplied, `{"value":"S2"}`, true},
		{"/Users(1)/pass%77ord", `{"value":"[REDACTED]"}`, model.RedactionApplied, `{"value":"S1"}`, true},
		{"/password", `{"value":"S1"}`, model.RedactionNone, `{"value":"S1"}`, true},
		{"/password", `{"value":"S1"}`, model.RedactionNone, `{"value":"S2"}`, false},
		{"/Products", `{"value":"S1"}`, model.RedactionNone, `{"value":"S2"}`, false},
		{"/$batch", `{"requests":[]}`, model.RedactionNone, `{"requests":[]}`, false},
		{"/%24batch", `{"requests":[]}`, model.RedactionNone, `{"requests":[]}`, false},
	}
	for _, f := range faelle {
		u := neu(t)
		u.k.Pfade = pfadPassword(t)
		a := mitBodyAnfrage([]byte(f.gesendet), "application/json")
		a.Pfad = root + f.odata
		s, err := model.BildeSchluessel(model.SchluesselEingabe{
			Method: a.Methode, ServiceID: svcID, Path: f.odata, Header: a.Header, Body: []byte(f.abgelegt), RequestRedaction: f.status,
		}, u.k.Regeln)
		if err != nil {
			t.Fatalf("BildeSchluessel: %v", err)
		}
		u.lege(u.austausch(1, s.MatchKey, true))
		_, err = u.replay(context.Background(), a)
		if f.trifft {
			if err != nil {
				t.Errorf("%s mit %s: %v", f.odata, f.gesendet, err)
			}
			continue
		}
		erwarteCode(t, f.odata+" mit "+f.gesendet, err, model.CodeE5001)
		if _, da := u.cursorStand(); da {
			t.Errorf("%s: Cursor", f.odata)
		}
	}
}
