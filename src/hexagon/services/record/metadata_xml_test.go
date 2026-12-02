package record_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// xmlCanary steht im Feed und in der Fehlerantwort; sie darf weder in einem Blob noch in einem Exchange stehen.
const xmlCanary = "CANARY-xml-7f3c"

// TestMetadataXMLTypen (X11, SPEC-046 Nr. 3, SPEC-118 Nr. 3, SPEC-170 Nr. 6): `record` speichert ein `$metadata` mit Wurzel
// `Edmx` unter application/atom+xml und text/xml byte-gleich (complete); ein Atom-Feed und eine XML-Fehlerantwort auf
// `$metadata` sind failed mit `mismatch`, und die Canary erreicht weder Blob noch Exchange; ein EDMX als Atom auf einem anderen
// Pfad bleibt failed mit `typ`.
func TestMetadataXMLTypen(t *testing.T) {
	v2 := `<?xml version="1.0" encoding="utf-8"?><edmx:Edmx Version="1.0" xmlns:edmx="http://schemas.microsoft.com/ado/2007/06/edmx"/>`
	v4 := `<?xml version="1.0" encoding="utf-8"?><edmx:Edmx Version="4.0" xmlns:edmx="http://docs.oasis-open.org/odata/ns/edmx"/>`
	feed := `<?xml version="1.0"?><feed xmlns="http://www.w3.org/2005/Atom"><entry><title>` + xmlCanary + `</title></entry></feed>`
	fehler := `<?xml version="1.0"?><error><message>` + xmlCanary + `</message></error>`
	for _, f := range []struct {
		name, pfad, typ, body string
		status                int
		grund                 string
	}{
		{"V2 als Atom", "/a/$metadata", "application/atom+xml", v2, 200, ""},
		{"V4 als text/xml", "/a/$metadata", "text/xml; charset=utf-8", v4, 200, ""},
		{"Feed auf $metadata", "/a/$metadata", "application/atom+xml", feed, 200, "mismatch"},
		{"Fehlerantwort auf $metadata", "/a/$metadata", "application/xml", fehler, 500, "mismatch"},
		{"EDMX als Atom auf Products", "/a/Products", "application/atom+xml", v2, 200, "typ"},
	} {
		u := neu(t)
		u.upstream.plane(antwort(f.status, map[string][]string{"Content-Type": {f.typ}}, koerper(f.body)))
		if _, gesehen := u.rundlauf(anfrage("GET", f.pfad)); gesehen != f.body {
			t.Errorf("%s: der Client sah %q", f.name, gesehen)
		}
		e := u.letzter()
		if f.grund == "" {
			inhalt, ok := u.blobs.inhalt(e.ResponseBlob)
			if e.Capture != model.CaptureComplete || e.ResponseBody != model.BodyPresent || e.ResponseRedact != model.RedactionNone || !ok || inhalt != f.body {
				t.Errorf("%s: %s %s %s, Blob %q", f.name, e.Capture, e.ResponseBody, e.ResponseRedact, inhalt)
			}
			continue
		}
		if e.Capture != model.CaptureFailed || e.ResponseBlob != "" || u.gruende()["response"] != f.grund {
			t.Errorf("%s: %s, Blob %q, Gründe %v", f.name, e.Capture, e.ResponseBlob, u.gruende())
		}
		for wo, text := range map[string]string{"Blob": u.blobs.alleAngeboten(), "Exchange": fmt.Sprintf("%+v", u.exchanges.angehaengt())} {
			if strings.Contains(text, xmlCanary) {
				t.Errorf("%s: Canary im %s", f.name, wo)
			}
		}
	}
}
