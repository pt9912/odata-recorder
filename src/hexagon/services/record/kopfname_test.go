package record_test

import (
	"context"
	"errors"
	"io"
	"maps"
	"strconv"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// Die zwei Richtungen, wie das Protokoll sie nennt.
const (
	seiteAntwort = "response"
	seiteAnfrage = "request"
)

// durchlauf ist ein Austausch durch den Dienst: der angehängte Exchange, die Gründe und weiter, die Bytes, die der Client
// (Antwort) bzw. der Upstream (Anfrage) erhielt.
type durchlauf struct {
	u      *umgebung
	e      model.Exchange
	seite  string
	weiter string
}

// durchAntwort führt eine Antwort mit header und body auf methode pfad durch den Dienst.
func durchAntwort(t *testing.T, methode, pfad string, status int, header map[string][]string, body string) durchlauf {
	t.Helper()
	u := neu(t)
	u.upstream.plane(antwort(status, header, koerper(body)))
	_, gelesen := u.rundlauf(anfrage(methode, pfad))
	return durchlauf{u: u, e: u.letzter(), seite: seiteAntwort, weiter: gelesen}
}

// durchAnfrage führt eine Anfrage mit header und body der Länge laenge durch den Dienst; die Antwort ist leer.
func durchAnfrage(t *testing.T, header map[string][]string, body string, laenge int64) durchlauf {
	t.Helper()
	u := neu(t)
	u.upstream.plane(leer())
	a := anfrage("POST", "/a/x")
	a.Header = maps.Clone(header)
	a.Body, a.Laenge = strings.NewReader(body), laenge
	u.rundlauf(a)
	return durchlauf{u: u, e: u.letzter(), seite: seiteAnfrage, weiter: u.upstream.gesehen()[0].body}
}

// beide führt header und body als Antwort auf `GET /a/x` und als Anfrage durch den Dienst.
func beide(t *testing.T, header map[string][]string, body string) []durchlauf {
	t.Helper()
	return []durchlauf{
		durchAntwort(t, "GET", "/a/x", 200, header, body),
		durchAnfrage(t, header, body, int64(len(body))),
	}
}

func (d durchlauf) bodyStatus() model.BodyState {
	if d.seite == seiteAnfrage {
		return d.e.RequestBody
	}
	return d.e.ResponseBody
}

// verworfen verlangt: der Body der Richtung ist mit dem Grund encoding verworfen, kein Blob ist begonnen, und die Bytes
// gingen unverändert weiter.
func (d durchlauf) verworfen(t *testing.T, wo, body string) {
	t.Helper()
	if d.e.Capture != model.CaptureFailed || d.bodyStatus() != model.BodyDiscarded || d.u.gruende()[d.seite] != "encoding" ||
		d.u.blobs.anzahlBegin() != 0 || d.weiter != body {
		t.Errorf("%s %s: %s %s, Gründe %v, %d Blobs, weiter %q, erwartet verworfen mit encoding",
			d.seite, wo, d.e.Capture, d.bodyStatus(), d.u.gruende(), d.u.blobs.anzahlBegin(), d.weiter)
	}
}

// gespeichert verlangt: der Austausch ist vollständig, der Body der Richtung hat den Stand soll, und kein Grund steht.
func (d durchlauf) gespeichert(t *testing.T, wo, body string, soll model.BodyState) {
	t.Helper()
	if d.e.Capture != model.CaptureComplete || d.bodyStatus() != soll || len(d.u.gruende()) != 0 || d.weiter != body {
		t.Errorf("%s %s: %s %s, Gründe %v, weiter %q, erwartet vollständig mit %s",
			d.seite, wo, d.e.Capture, d.bodyStatus(), d.u.gruende(), d.weiter, soll)
	}
}

// TestInhaltstypMitLeerzeichenAmEnde (SPEC-115 Nr. 2, SPEC-118 Nr. 3, SPEC-121 Nr. 5, LH-FA-14, LH-QA-04): `Content-Type`
// mit Leerzeichen am Ende wird nicht gelesen; `Content-Encoding` und `Transfer-Encoding` so geschrieben verwerfen den Body
// der Richtung mit dem Grund encoding.
func TestInhaltstypMitLeerzeichenAmEnde(t *testing.T) {
	t.Run("Inhaltstyp", inhaltstypMitLeerzeichen)
	t.Run("der Name genuegt", rahmungsNameGenuegt)
	t.Run("daneben", rahmungsNameDaneben)
	t.Run("Abbruch", rahmungsNameBeimAbbruch)
	t.Run("jeder Body-Weg", rahmungsNameJederWeg)
	t.Run("andere Namen", rahmungsNameAndereNamen)
	t.Run("ohne Body", rahmungsNameOhneBody)
}

func inhaltstypMitLeerzeichen(t *testing.T) {
	json := `{"password":"` + geheim + `"}`
	gz := gzipt(t, json)
	for _, f := range []struct {
		name, body string
		header     map[string][]string
		soll       model.CaptureStatus
	}{
		{"Typ", json, map[string][]string{"Content-Type ": {"application/json"}}, model.CaptureFailed},
		{"Typ mit Tabulator", json, map[string][]string{"Content-Type\t": {"application/json"}}, model.CaptureFailed},
		{"Typ daneben", json, map[string][]string{"Content-Type": {"application/json"}, "Content-Type ": {"text/plain"}},
			model.CaptureComplete},
		{"allein der Typ ohne Leerzeichen gilt", json,
			map[string][]string{"Content-Type": {"text/plain"}, "Content-Type ": {"application/json"}}, model.CaptureFailed},
		{"Coding", gz, map[string][]string{"Content-Type": {"application/json"}, "Content-Encoding ": {"gzip"}}, model.CaptureFailed},
		{"Kontrolle Typ", json, map[string][]string{"Content-Type": {"application/json"}}, model.CaptureComplete},
		{"Kontrolle Coding", gz, map[string][]string{"Content-Type": {"application/json"}, "Content-Encoding": {"gzip"}},
			model.CaptureComplete},
	} {
		for _, d := range beide(t, f.header, f.body) {
			if d.e.Capture != f.soll || (d.bodyStatus() == model.BodyPresent) != (f.soll == model.CaptureComplete) {
				t.Errorf("%s %s: %s %s, Gründe %v", d.seite, f.name, d.e.Capture, d.bodyStatus(), d.u.gruende())
			}
		}
	}
}

// rahmungsNamen sind die zwei Namen der Regel in vier Schreibweisen.
func rahmungsNamen() []string {
	return []string{
		"Content-Encoding", "content-encoding", "CONTENT-ENCODING", "cOnTeNt-eNcOdInG",
		"Transfer-Encoding", "transfer-encoding", "TRANSFER-ENCODING", "tRaNsFeR-eNcOdInG",
	}
}

// Namen × Ende × Werte × Richtung: der Body ist lesbares JSON, ohne die Regel wäre er gespeichert.
func rahmungsNameGenuegt(t *testing.T) {
	const body = `{"a":"b"}`
	enden := []string{" ", "  ", "\t", " \t", "\t "}
	werte := [][]string{
		{"identity"}, {"gzip"}, {"deflate"}, {"br"}, {"chunked"}, {""}, {"gzip, identity"}, {"identity", "identity"}, {},
	}
	zahl := 0
	for _, name := range rahmungsNamen() {
		for _, ende := range enden {
			for _, w := range werte {
				header := map[string][]string{"Content-Type": {"application/json"}, name + ende: w}
				for _, d := range beide(t, header, body) {
					zahl++
					d.verworfen(t, strconv.Quote(name+ende)+" mit "+strings.Join(w, "|"), body)
				}
			}
		}
	}
	if soll := 8 * 5 * 9 * 2; zahl != soll {
		t.Fatalf("%d Durchläufe, erwartet %d", zahl, soll)
	}
}

// Keine Kopfzeile daneben ändert die Regel: der richtige Name, der Typ mit Leerzeichen, der zweite Name, die zweite
// Schreibweise.
func rahmungsNameDaneben(t *testing.T) {
	const json = `{"a":"b"}`
	gz := gzipt(t, json)
	typ := []string{"application/json"}
	for _, f := range []struct {
		name, body string
		header     map[string][]string
	}{
		{"richtiges gzip und Content-Encoding", gz,
			map[string][]string{"Content-Type": typ, "Content-Encoding": {"gzip"}, "Content-Encoding ": {"gzip"}}},
		{"richtiges gzip und Transfer-Encoding", gz,
			map[string][]string{"Content-Type": typ, "Content-Encoding": {"gzip"}, "Transfer-Encoding ": {"chunked"}}},
		{"richtiges identity", json,
			map[string][]string{"Content-Type": typ, "Content-Encoding": {"identity"}, "Content-Encoding ": {"identity"}}},
		{"richtiges Transfer-Encoding", json,
			map[string][]string{"Content-Type": typ, "Transfer-Encoding": {"chunked"}, "transfer-encoding\t": {"chunked"}}},
		{"Content-Encoding, allein der Typ mit Leerzeichen", json,
			map[string][]string{"Content-Type ": typ, "Content-Encoding ": {"identity"}}},
		{"Transfer-Encoding, allein der Typ mit Leerzeichen", json,
			map[string][]string{"Content-Type ": typ, "Transfer-Encoding ": {"chunked"}}},
		{"Typ mit Leerzeichen neben dem richtigen", json,
			map[string][]string{"Content-Type": typ, "Content-Type ": {"text/plain"}, "Transfer-Encoding ": {"chunked"}}},
		{"beide Namen", json,
			map[string][]string{"Content-Type": typ, "Content-Encoding ": {"gzip"}, "Transfer-Encoding ": {"chunked"}}},
		{"zwei Schreibweisen", json,
			map[string][]string{"Content-Type": typ, "Content-Encoding ": {"identity"}, "content-encoding ": {"identity"}}},
	} {
		for _, d := range beide(t, f.header, f.body) {
			d.verworfen(t, f.name, f.body)
		}
	}
}

// Der Grund encoding steht auch, wenn der Strom abbricht; der Fehler geht unverändert weiter. Ohne die Kopfzeile ist der
// Grund abbruch, und der Austausch mit abgebrochener Antwort ist incomplete.
func rahmungsNameBeimAbbruch(t *testing.T) {
	const teil = `{"a":`
	for _, f := range []struct {
		name, grund string
		antwort     model.CaptureStatus
		header      map[string][]string
	}{
		{"Content-Encoding", "encoding", model.CaptureFailed,
			map[string][]string{"Content-Type": {"application/json"}, "Content-Encoding ": {"gzip"}}},
		{"Transfer-Encoding", "encoding", model.CaptureFailed,
			map[string][]string{"Content-Type": {"application/json"}, "Transfer-Encoding ": {"chunked"}}},
		{"Kontrolle", "abbruch", model.CaptureIncomplete, map[string][]string{"Content-Type": {"application/json"}}},
	} {
		u := neu(t)
		u.upstream.plane(antwort(200, f.header, koerper(teil).dann(nil, "", errVerbindung)))
		ant, err := u.record(context.Background(), anfrage("GET", "/a/x"))
		if err != nil {
			t.Fatalf("Record: %v", err)
		}
		gelesen, lesefehler := io.ReadAll(ant.Body)
		schliesse(t, ant.Body)
		if !errors.Is(lesefehler, errVerbindung) || string(gelesen) != teil {
			t.Errorf("Antwort %s: der Client las %q, %v", f.name, gelesen, lesefehler)
		}
		if e := u.letzter(); e.Capture != f.antwort || u.gruende()[seiteAntwort] != f.grund {
			t.Errorf("Antwort %s: %s, Gründe %v, erwartet %s %s", f.name, e.Capture, u.gruende(), f.antwort, f.grund)
		}

		n := neu(t)
		a := anfrage("POST", "/a/x")
		a.Header = maps.Clone(f.header)
		a.Body, a.Laenge = io.MultiReader(strings.NewReader(teil), iotest.ErrReader(errVerbindung)), 20
		if _, err := n.record(context.Background(), a); !errors.Is(err, errVerbindung) {
			t.Errorf("Anfrage %s: Record: %v", f.name, err)
		}
		if e := n.letzter(); e.Capture != model.CaptureFailed || n.gruende()[seiteAnfrage] != f.grund {
			t.Errorf("Anfrage %s: %s, Gründe %v, erwartet %s", f.name, e.Capture, n.gruende(), f.grund)
		}
	}
}

// Jeder Weg eines Bodys, auch ohne Rohbyte; ohne die Kopfzeile ist derselbe Austausch vollständig.
func rahmungsNameJederWeg(t *testing.T) {
	const (
		json  = `{"a":"b"}`
		edmx  = `<edmx:Edmx Version="4.0" xmlns:edmx="http://docs.oasis-open.org/odata/ns/edmx"><edmx:DataServices/></edmx:Edmx>`
		wertP = "/a/Products(1)/Name/$value"
	)
	antwortAuf := func(pfad, typ, body string) func(*testing.T, map[string][]string) durchlauf {
		return func(t *testing.T, mehr map[string][]string) durchlauf {
			h := map[string][]string{"Content-Type": {typ}}
			maps.Copy(h, mehr)
			return durchAntwort(t, "GET", pfad, 200, h, body)
		}
	}
	anfrageMit := func(body string, laenge int64) func(*testing.T, map[string][]string) durchlauf {
		return func(t *testing.T, mehr map[string][]string) durchlauf {
			h := map[string][]string{"Content-Type": {"application/json"}}
			maps.Copy(h, mehr)
			return durchAnfrage(t, h, body, laenge)
		}
	}
	for _, w := range []struct {
		name, body string
		ohne       model.BodyState
		lauf       func(*testing.T, map[string][]string) durchlauf
	}{
		{"JSON", json, model.BodyPresent, antwortAuf("/a/x", "application/json", json)},
		{"$metadata", edmx, model.BodyPresent, antwortAuf("/a/$metadata", "application/xml", edmx)},
		{"$value", "Anvil", model.BodyPresent, antwortAuf(wertP, "text/plain", "Anvil")},
		{"$count", "42", model.BodyPresent, antwortAuf("/a/Products/$count", "text/plain", "42")},
		{"leere Antwort", "", model.BodyAbsent, antwortAuf("/a/x", "application/json", "")},
		{"leerer $value", "", model.BodyAbsent, antwortAuf(wertP, "text/plain", "")},
		{"Request-Body", json, model.BodyPresent, anfrageMit(json, int64(len(json)))},
		{"leerer Request-Body unbekannter Länge", "", model.BodyAbsent, anfrageMit("", -1)},
	} {
		w.lauf(t, nil).gespeichert(t, w.name+" ohne die Kopfzeile", w.body, w.ohne)
		for _, name := range []string{"Content-Encoding ", "Transfer-Encoding "} {
			w.lauf(t, map[string][]string{name: {"identity"}}).verworfen(t, w.name+" mit "+name, w.body)
		}
	}
}

// Kein anderer Name löst die Regel aus: die zwei Namen ohne Leerzeichen am Ende, führendes und inneres Leerzeichen, anderer
// Leerraum am Ende (aus Bytewerten) und Namen, die den zwei nur ähneln.
func rahmungsNameAndereNamen(t *testing.T) {
	const body = `{"a":"b"}`
	cr, lf, vt := string([]byte{0x0d}), string([]byte{0x0a}), string([]byte{0x0b})
	nbsp := string([]byte{0xc2, 0xa0})
	namen := []string{"Content-Length ", "Content-Transfer-Encoding ", "Content-Encod ", "Encoding "}
	for _, n := range []string{"Content-Encoding", "Transfer-Encoding"} {
		strich := strings.Index(n, "-")
		namen = append(namen, n, " "+n, n[:strich]+" "+n[strich:], n[:strich+1]+" "+n[strich+1:],
			n+cr, n+lf, n+vt, n+nbsp, n+" "+cr, n+" "+nbsp, n+"s ", "X-"+n+" ")
	}
	zahl := 0
	for _, name := range namen {
		wert := "br"
		if name == "Content-Encoding" || name == "Transfer-Encoding" {
			wert = "identity"
		}
		header := map[string][]string{"Content-Type": {"application/json"}, name: {wert}}
		for _, d := range beide(t, header, body) {
			zahl++
			d.gespeichert(t, strconv.Quote(name), body, model.BodyPresent)
		}
	}
	if soll := (4 + 2*12) * 2; zahl != soll {
		t.Fatalf("%d Durchläufe, erwartet %d", zahl, soll)
	}
}

// Ohne Aufnahme gibt es nichts zu verwerfen: eine Antwort ohne Body nach HTTP und eine Anfrage ohne Body bleiben
// vollständig.
func rahmungsNameOhneBody(t *testing.T) {
	for _, name := range []string{"Content-Encoding ", "Transfer-Encoding "} {
		header := map[string][]string{"Content-Type": {"application/json"}, name: {"gzip"}}
		for _, f := range []struct {
			methode string
			status  int
		}{{"HEAD", 200}, {"GET", 101}, {"GET", 204}, {"GET", 304}} {
			durchAntwort(t, f.methode, "/a/x", f.status, header, "").gespeichert(t, f.methode+" "+name, "", model.BodyAbsent)
		}
		for _, mitLeser := range []bool{false, true} {
			u := neu(t)
			u.upstream.plane(leer())
			a := anfrage("GET", "/a/x")
			a.Header = maps.Clone(header)
			if mitLeser {
				a.Body = strings.NewReader("")
			}
			u.rundlauf(a)
			d := durchlauf{u: u, e: u.letzter(), seite: seiteAnfrage}
			d.gespeichert(t, "Anfrage ohne Body "+name, "", model.BodyAbsent)
		}
	}
}
