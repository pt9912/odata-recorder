package capture_test

import (
	"slices"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/services/record/capture"
)

// TestAufnahmeParameter (SPEC-119, SPEC-118 Nr. 13, LH-QA-04): die Pipeline gibt Parameter als
// BodyRegeln.Parameter weiter, in beiden Richtungen: im Blob und in den Request-Bytes für den
// Match-Key steht der Marker unter dem gelisteten Namen, und die Benutzerangabe entfällt. New
// kopiert die Liste; ohne Eintrag bleibt der Wert, und die Benutzerangabe entfällt dennoch.
func TestAufnahmeParameter(t *testing.T) {
	const ein = `{"@odata.nextLink":"http://u:pw@h/p?$skiptoken=1&token=S3CR3T-7f"}`
	const soll = `{"@odata.nextLink":"http://h/p?$skiptoken=1&token=[REDACTED]"}`
	const ohne = `{"@odata.nextLink":"http://h/p?$skiptoken=1&token=S3CR3T-7f"}`
	for _, f := range []struct {
		name      string
		parameter []string
		soll      string
	}{{"mit token", []string{"token"}, soll}, {"leer", nil, ohne}} {
		for richtung, eingang := range map[string]capture.Eingang{"Request": anfrage(), "Response": antwort()} {
			liste := slices.Clone(f.parameter)
			u := neu(t, func(k *capture.Konfig) { k.Parameter = liste })
			u.pipe()
			// Die Liste des Aufrufers ändert sich nach New: die Pipeline hält ihre Kopie.
			for i := range liste {
				liste[i] = "anders"
			}
			e := u.lauf(quelle(ein), eingang)
			if got := vollstaendig(t, u, e, model.RedactionApplied); got != f.soll {
				t.Errorf("%s %s: %q, erwartet %q", f.name, richtung, got, f.soll)
			}
			if richtung == "Request" && string(e.Redigiert) != f.soll {
				t.Errorf("%s: Bytes für den Match-Key %q, erwartet %q", f.name, e.Redigiert, f.soll)
			}
		}
	}
}
