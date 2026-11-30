package record_test

import (
	"bytes"
	"compress/zlib"
	"fmt"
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

// pfadArt ist, was allein der Pfad an einem JSON- oder `$value`-Body bewirkt.
type pfadArt uint8

const (
	pfadGeheim pfadArt = iota // ein Teil ab dem zweiten ist gelistet: jeder Wert wird geschwärzt
	pfadFrei                  // gelistet ist allein der erste Teil: der Body bleibt
	pfadBatch                 // ein Teil ist `$batch`: JSON wird nicht gespeichert
)

type aufrufPfad struct {
	pfad string
	art  pfadArt
}

// aufrufPfade sind die Pfade der Aufrufstellen, ohne Suffix und mit dem Service-Root `/a`. In keinem nennt der Name vor `$value` ein gelistetes Wort:
// die Schwärzung hängt allein am Pfad, den der Dienst weiterreicht.
func aufrufPfade() []aufrufPfad {
	return []aufrufPfad{
		{"/a/Users(7)/password/hash", pfadGeheim},
		{"/a/Users(8)/password%20", pfadGeheim},
		{"/a/password/hash", pfadFrei},
		{"/a/x/$batch", pfadBatch},
	}
}

// kodierungen sind die Werte von Content-Encoding der Aufrufstellen des Records; leer heißt ohne Kopfzeile.
func kodierungen() []string { return []string{"", "identity", "gzip", "deflate"} }

// kodiert verpackt s nach dem Namen in Content-Encoding.
func kodiert(t *testing.T, name, s string) string {
	t.Helper()
	switch name {
	case "gzip":
		return gzipt(t, s)
	case "deflate":
		var b bytes.Buffer
		z := zlib.NewWriter(&b)
		if _, err := z.Write([]byte(s)); err != nil {
			t.Fatal(err)
		}
		if err := z.Close(); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	return s
}

// TestAufrufstelleAntwortPfad (SPEC-118 Nr. 3 und 12, SPEC-119 Nr. 8, SPEC-121 Nr. 5): die Aufnahme der Antwort trägt den OData-Pfad, auch wenn die Antwort
// Text eines `$value` oder gepackt ist: Schleife über Pfad × Form des Bodys × Content-Encoding × Status × Methode.
func TestAufrufstelleAntwortPfad(t *testing.T) {
	const json, jsonMarke = `{"value":"S3CR3T-W"}`, `{"value":"[REDACTED]"}`
	formen := []struct{ suffix, typ, body, marke string }{
		{"", "application/json", json, jsonMarke},
		{"/$count", "application/json", json, jsonMarke},
		{"/$value", "application/json", json, jsonMarke},
		{"/$value", "text/plain", "S3CR3T-W", model.Marker},
	}
	zahl := 0
	for _, p := range aufrufPfade() {
		for _, f := range formen {
			for _, ce := range kodierungen() {
				for _, status := range []int{200, 302, 404, 500} {
					for _, methode := range []string{"GET", "POST", "DELETE"} {
						zahl++
						was := fmt.Sprintf("%s %s%s, %s, %q, %d", methode, p.pfad, f.suffix, f.typ, ce, status)
						gesendet := kodiert(t, ce, f.body)
						kopf := textHeader(f.typ)
						if ce != "" {
							kopf["Content-Encoding"] = []string{ce}
						}
						u := neu(t)
						u.upstream.plane(antwort(status, kopf, koerper(gesendet)))
						_, gelesen := u.rundlauf(anfrage(methode, p.pfad+f.suffix))
						e := u.letzter()
						blob, _ := u.blobs.inhalt(e.ResponseBlob)
						if gelesen != gesendet {
							t.Errorf("%s: der Client las %q", was, gelesen)
						}
						switch p.art {
						case pfadGeheim:
							if e.Capture != model.CaptureComplete || blob != f.marke || e.ResponseRedact != model.RedactionApplied ||
								u.blobs.alleAngeboten() != f.marke {
								t.Errorf("%s: %s, Blob %q (%s), der Writer bekam %q", was, e.Capture, blob, e.ResponseRedact, u.blobs.alleAngeboten())
							}
						case pfadFrei:
							if e.Capture != model.CaptureComplete || blob != f.body || e.ResponseRedact != model.RedactionNone {
								t.Errorf("%s: %s, Blob %q (%s)", was, e.Capture, blob, e.ResponseRedact)
							}
						case pfadBatch:
							if e.Capture != model.CaptureFailed || u.gruende()["response"] != "typ" || e.ResponseBody != model.BodyDiscarded ||
								u.blobs.anzahlBegin() != 0 {
								t.Errorf("%s: %s, %s, Gründe %v, der Writer bekam %q", was, e.Capture, e.ResponseBody, u.gruende(), u.blobs.alleAngeboten())
							}
						}
					}
				}
			}
		}
	}
	if zahl != 768 {
		t.Errorf("%d Fälle", zahl)
	}
}

// TestAufrufstelleRequestPfad (SPEC-118 Nr. 3 und 12, SPEC-119 Nr. 8, SPEC-121 Nr. 5): die Aufnahme des Requests trägt den OData-Pfad, auch ohne Länge und
// gepackt: Schleife über Pfad × Suffix × Content-Encoding × Länge × Methode. Ein Text-Request ist auf jedem Pfad `typ` (TestTextRequestOhneZiel).
func TestAufrufstelleRequestPfad(t *testing.T) {
	const json, jsonMarke = `{"value":"S3CR3T-W"}`, `{"value":"[REDACTED]"}`
	zahl := 0
	for _, p := range aufrufPfade() {
		for _, suffix := range []string{"", "/$count", "/$value"} {
			for _, ce := range kodierungen() {
				for _, ohneLaenge := range []bool{false, true} {
					for _, methode := range []string{"POST", "PUT", "PATCH", "DELETE"} {
						zahl++
						was := fmt.Sprintf("%s %s%s, %q, ohne Länge %v", methode, p.pfad, suffix, ce, ohneLaenge)
						gesendet := kodiert(t, ce, json)
						a := mitBody(anfrage(methode, p.pfad+suffix), "application/json", gesendet)
						if ce != "" {
							a.Header["Content-Encoding"] = []string{ce}
						}
						if ohneLaenge {
							a.Laenge = -1
						}
						u := neu(t)
						u.upstream.plane(leer())
						u.rundlauf(a)
						e := u.letzter()
						blob, _ := u.blobs.inhalt(e.RequestBlob)
						if g := u.upstream.gesehen()[0].body; g != gesendet {
							t.Errorf("%s: der Upstream sah %q", was, g)
						}
						switch p.art {
						case pfadGeheim:
							if e.Capture != model.CaptureComplete || blob != jsonMarke || e.RequestRedact != model.RedactionApplied || !e.KeyRedacted ||
								e.MatchKey == "" || u.blobs.alleAngeboten() != jsonMarke {
								t.Errorf("%s: %s, Blob %q (%s), key_redacted %v, der Writer bekam %q", was, e.Capture, blob, e.RequestRedact, e.KeyRedacted,
									u.blobs.alleAngeboten())
							}
						case pfadFrei:
							if e.Capture != model.CaptureComplete || blob != json || e.RequestRedact != model.RedactionNone || e.KeyRedacted || e.MatchKey == "" {
								t.Errorf("%s: %s, Blob %q (%s), key_redacted %v", was, e.Capture, blob, e.RequestRedact, e.KeyRedacted)
							}
						case pfadBatch:
							if e.Capture != model.CaptureFailed || u.gruende()["request"] != "typ" || e.RequestBody != model.BodyDiscarded ||
								e.MatchKey != "" || u.blobs.anzahlBegin() != 0 {
								t.Errorf("%s: %s, %s, Gründe %v, Key %q", was, e.Capture, e.RequestBody, u.gruende(), e.MatchKey)
							}
						}
					}
				}
			}
		}
	}
	if zahl != 384 {
		t.Errorf("%d Fälle", zahl)
	}
}
