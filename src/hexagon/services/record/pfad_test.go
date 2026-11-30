package record_test

import (
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// TestAufnahmePfadJeRichtung (SPEC-119 Nr. 8, SPEC-121 Nr. 5, SPEC-118 Nr. 3 und 12): beide Aufnahmen tragen den OData-Pfad nach dem Service-Root `/a`
// mit seinen Escapes, und die Pipeline reicht ihn an den Redaktor: unter einem Geheimnis-Pfad steht in keinem der beiden Blobs ein Wert, ein JSON-`$batch`
// ist in beiden Richtungen `typ`, das erste Segment des OData-Pfads zählt nie, und die Antwort trägt den Pfad bei jedem Status mit Body.
func TestAufnahmePfadJeRichtung(t *testing.T) {
	const marke, anfrageWert, antwortWert = `{"value":"[REDACTED]"}`, `{"value":"S3CR3T-ANF"}`, `{"value":"S3CR3T-ANT"}`
	for _, pfad := range []string{"/a/Users(1)/password", "/a/Users(1)/pass%77ord", "/a/Users/password(1)/x"} {
		u := neu(t)
		u.upstream.plane(antwort(200, textHeader("application/json"), koerper(antwortWert)))
		u.rundlauf(mitBody(anfrage("PUT", pfad), "application/json", anfrageWert))
		e := u.letzter()
		req, _ := u.blobs.inhalt(e.RequestBlob)
		res, _ := u.blobs.inhalt(e.ResponseBlob)
		if e.Capture != model.CaptureComplete || req != marke || res != marke || e.RequestRedact != model.RedactionApplied ||
			e.ResponseRedact != model.RedactionApplied || !e.KeyRedacted || e.MatchKey == "" {
			t.Errorf("%s: %s, Request %q (%s), Response %q (%s), key_redacted %v", pfad, e.Capture, req, e.RequestRedact, res, e.ResponseRedact, e.KeyRedacted)
		}
		if angeboten := u.blobs.alleAngeboten(); strings.Contains(angeboten, "S3CR3T") {
			t.Errorf("%s: der Writer bekam %q", pfad, angeboten)
		}
		if g := u.upstream.gesehen()[0].body; g != anfrageWert {
			t.Errorf("%s: der Upstream sah %q", pfad, g)
		}
	}
	// Das erste Segment nach dem Root zählt nie: dort bleiben beide Bodies.
	u := neu(t)
	u.upstream.plane(antwort(200, textHeader("application/json"), koerper(antwortWert)))
	u.rundlauf(mitBody(anfrage("PUT", "/a/password"), "application/json", anfrageWert))
	e := u.letzter()
	req, _ := u.blobs.inhalt(e.RequestBlob)
	res, _ := u.blobs.inhalt(e.ResponseBlob)
	if e.Capture != model.CaptureComplete || req != anfrageWert || res != antwortWert || e.KeyRedacted {
		t.Errorf("/a/password: %s, Request %q, Response %q, key_redacted %v", e.Capture, req, res, e.KeyRedacted)
	}
	// JSON-`$batch`: je Richtung für sich `typ`, ohne Blob; ohne Request-Body bleibt allein die Antwort.
	for _, mitRequest := range []bool{true, false} {
		u := neu(t)
		u.upstream.plane(antwort(200, textHeader("application/json"), koerper(antwortWert)))
		a := anfrage("POST", "/a/%24batch")
		if mitRequest {
			a = mitBody(a, "application/json", anfrageWert)
		}
		_, gelesen := u.rundlauf(a)
		e := u.letzter()
		wunsch := map[bool]string{true: "typ", false: ""}[mitRequest]
		if gelesen != antwortWert || e.Capture != model.CaptureFailed || u.gruende()["response"] != "typ" || u.gruende()["request"] != wunsch ||
			e.ResponseBody != model.BodyDiscarded || u.blobs.anzahlBegin() != 0 || mitRequest && (e.RequestBody != model.BodyDiscarded || e.MatchKey != "") {
			t.Errorf("$batch, Request %v: %s, %s/%s, Gründe %v, Key %q, der Client las %q", mitRequest, e.Capture, e.RequestBody, e.ResponseBody, u.gruende(),
				e.MatchKey, gelesen)
		}
	}
	// Der Pfad der Antwort gilt für jeden Status mit Body, auch für Umleitungen und Fehler (I17).
	for _, status := range []int{200, 201, 299, 300, 399, 400, 401, 404, 499, 500, 599} {
		u := neu(t)
		u.upstream.plane(antwort(status, textHeader("application/json"), koerper(antwortWert)))
		_, gelesen := u.rundlauf(anfrage("GET", "/a/Users(1)/password"))
		e := u.letzter()
		res, _ := u.blobs.inhalt(e.ResponseBlob)
		if gelesen != antwortWert || e.ResponseStatus != status || res != marke || e.ResponseRedact != model.RedactionApplied ||
			strings.Contains(u.blobs.alleAngeboten(), "S3CR3T") {
			t.Errorf("Status %d auf einem Geheimnis-Pfad: Status %d, Response %q (%s), der Client las %q", status, e.ResponseStatus, res, e.ResponseRedact, gelesen)
		}
		v := neu(t)
		v.upstream.plane(antwort(status, textHeader("application/json"), koerper(antwortWert)))
		_, gelesen = v.rundlauf(anfrage("POST", "/a/$batch"))
		e = v.letzter()
		if gelesen != antwortWert || e.ResponseStatus != status || e.Capture != model.CaptureFailed || v.gruende()["response"] != "typ" ||
			e.ResponseBody != model.BodyDiscarded || v.blobs.anzahlBegin() != 0 {
			t.Errorf("Status %d auf `$batch`: Status %d, %s/%s, Gründe %v", status, e.ResponseStatus, e.Capture, e.ResponseBody, v.gruende())
		}
	}
	// Allein der Request als `$batch`: die Antwort ohne Body ändert nichts am Ausgang des Requests.
	v := neu(t)
	v.upstream.plane(leer())
	v.rundlauf(mitBody(anfrage("POST", "/a/$batch"), "application/json", anfrageWert))
	if e := v.letzter(); e.Capture != model.CaptureFailed || v.gruende()["request"] != "typ" || e.MatchKey != "" || v.blobs.anzahlBegin() != 0 ||
		v.upstream.gesehen()[0].body != anfrageWert {
		t.Errorf("$batch nur Request: %s, Gründe %v, Key %q", e.Capture, v.gruende(), e.MatchKey)
	}
}
