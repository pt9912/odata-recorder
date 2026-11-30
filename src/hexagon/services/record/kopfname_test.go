package record_test

import (
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// TestInhaltstypMitLeerzeichenAmEnde (SPEC-115 Nr. 2, SPEC-118 Nr. 3, LH-FA-14): `Content-Type` und `Content-Encoding` mit
// Leerzeichen am Ende sind nicht diese Header, in Anfrage und Antwort: ohne erkannten Typ und mit unerkanntem gzip wird der
// Body nicht gespeichert; unter den Namen ohne Leerzeichen wird er es.
func TestInhaltstypMitLeerzeichenAmEnde(t *testing.T) {
	json := `{"password":"` + geheim + `"}`
	gz := gzipt(t, json)
	for _, f := range []struct {
		name, body string
		header     map[string][]string
		soll       model.CaptureStatus
	}{
		{"Typ", json, map[string][]string{"Content-Type ": {"application/json"}}, model.CaptureFailed},
		{"Typ mit Tabulator", json, map[string][]string{"Content-Type\t": {"application/json"}}, model.CaptureFailed},
		{"Coding", gz, map[string][]string{"Content-Type": {"application/json"}, "Content-Encoding ": {"gzip"}}, model.CaptureFailed},
		{"Kontrolle Typ", json, map[string][]string{"Content-Type": {"application/json"}}, model.CaptureComplete},
		{"Kontrolle Coding", gz, map[string][]string{"Content-Type": {"application/json"}, "Content-Encoding": {"gzip"}},
			model.CaptureComplete},
	} {
		antwortSeite := neu(t)
		antwortSeite.upstream.plane(antwort(200, f.header, koerper(f.body)))
		antwortSeite.rundlauf(anfrage("GET", "/a/x"))
		e := antwortSeite.letzter()
		if e.Capture != f.soll || (e.ResponseBody == model.BodyPresent) != (f.soll == model.CaptureComplete) {
			t.Errorf("Antwort %s: %s %s, Gründe %v", f.name, e.Capture, e.ResponseBody, antwortSeite.gruende())
		}

		anfrageSeite := neu(t)
		anfrageSeite.upstream.plane(leer())
		a := mitBody(anfrage("POST", "/a/x"), "", f.body)
		a.Header = f.header
		anfrageSeite.rundlauf(a)
		e = anfrageSeite.letzter()
		if e.Capture != f.soll || (e.RequestBody == model.BodyPresent) != (f.soll == model.CaptureComplete) {
			t.Errorf("Anfrage %s: %s %s, Gründe %v", f.name, e.Capture, e.RequestBody, anfrageSeite.gruende())
		}
	}
}
