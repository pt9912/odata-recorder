package replay_test

import (
	"context"
	"fmt"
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

// TestAufrufstelleReplayPfad (SPEC-135 Nr. 7, SPEC-118 Nr. 3 und 12): die Aufrufstelle des Replay trägt den OData-Pfad, mit und ohne Länge: Schleife über
// Pfad × Suffix × Länge × Content-Encoding × Methode. In keinem Pfad nennt der Name vor `$value` ein gelistetes Wort. Unter einem Geheimnis-Pfad liegt die
// Aufzeichnung unter dem Key des geschwärzten Bodys; wo allein der erste Teil gelistet ist, unter dem des Klartexts; bei `$batch` führt auch der Key des
// Klartexts zu keinem Treffer.
func TestAufrufstelleReplayPfad(t *testing.T) {
	const klar, marke = `{"value":"S3CR3T-W"}`, `{"value":"[REDACTED]"}`
	pfade := []struct {
		odata, abgelegt string
		status          model.RedactionStatus
		trifft          bool
	}{
		{"/Users(7)/password/hash", marke, model.RedactionApplied, true},
		{"/Users(8)/password%20", marke, model.RedactionApplied, true},
		{"/password/hash", klar, model.RedactionNone, true},
		{"/x/$batch", klar, model.RedactionNone, false},
	}
	zahl := 0
	for _, p := range pfade {
		for _, suffix := range []string{"", "/$count", "/$value"} {
			for _, ohneLaenge := range []bool{false, true} {
				for _, ce := range []string{"", "identity"} {
					for _, methode := range []string{"POST", "PUT", "PATCH", "DELETE"} {
						zahl++
						odata := p.odata + suffix
						was := fmt.Sprintf("%s %s, %q, ohne Länge %v", methode, odata, ce, ohneLaenge)
						u := neu(t)
						u.k.Pfade = pfadPassword(t)
						a := mitBodyAnfrage([]byte(klar), "application/json")
						a.Methode, a.Pfad = methode, root+odata
						if ce != "" {
							a.Header["Content-Encoding"] = []string{ce}
						}
						if ohneLaenge {
							a.Laenge = -1
						}
						s, err := model.BildeSchluessel(model.SchluesselEingabe{
							Method: methode, ServiceID: svcID, Path: odata, Header: a.Header, Body: []byte(p.abgelegt), RequestRedaction: p.status,
						}, u.k.Regeln)
						if err != nil {
							t.Fatalf("%s: BildeSchluessel: %v", was, err)
						}
						u.lege(u.austausch(1, s.MatchKey, true))
						_, err = u.replay(context.Background(), a)
						if !p.trifft {
							erwarteCode(t, was, err, model.CodeE5001)
						} else if err != nil {
							t.Errorf("%s: %v", was, err)
						}
					}
				}
			}
		}
	}
	if zahl != 192 {
		t.Errorf("%d Fälle", zahl)
	}
}
