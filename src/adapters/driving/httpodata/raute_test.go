package httpodata_test

// Die Abweisung eines rohen `#` im Request-Target (SPEC-136 Nr. 4 j, SPEC-294 Nr. 5, LH-QA-04).
// Der Go-Client sendet kein `#` (er liest es als Fragment): jede Anfrage geht als rohe Request-Zeile
// über TCP oder, ohne Verbindung, mit gesetztem RequestURI an den Handler.

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/inbound"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/support"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/support/supporttest"
)

// rauteZiel ist ein Request-Target und die Erwartung des Orakels.
type rauteZiel struct {
	target     string
	abzuweisen bool
}

// rauteKlasse ist jede Folge aus 0 bis 4 Symbolen hinter `/`. Das Orakel liest nicht den Text des
// Targets, sondern merkt sich beim Erzeugen, ob das Symbol `#` gewählt wurde; `%23` ist ein eigenes
// Symbol ohne rohes `#`. Prüfgrenze: 4 Symbole.
func rauteKlasse() []rauteZiel {
	symbole := []string{"#", "?", "/", "a", "%23"}
	var out []rauteZiel
	var baue func(text string, gewaehlt bool, rest int)
	baue = func(text string, gewaehlt bool, rest int) {
		out = append(out, rauteZiel{target: "/" + text, abzuweisen: gewaehlt})
		if rest == 0 {
			return
		}
		for i, s := range symbole {
			baue(text+s, gewaehlt || i == 0, rest-1)
		}
	}
	baue("", false, 4)
	return out
}

// pruefeAbweisung hält die rohe Antwort gegen die Abweisung: 400 mit dem Fehlerobjekt ODR-E5006,
// ohne Body bei HEAD, und der Korrelations-ID id.
func pruefeAbweisung(t *testing.T, was, methode, id string, roh []byte) {
	t.Helper()
	resp, err := http.ReadResponse(bufio.NewReader(bytes.NewReader(roh)), &http.Request{Method: methode})
	if err != nil {
		t.Errorf("%s: keine Antwort: %v (%q)", was, err, roh)
		return
	}
	body, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	soll := fehlerobjekt(t, model.CodeE5006)
	laenge := resp.Header.Get("Content-Length")
	if methode == http.MethodHead {
		_, rest := teile(roh)
		if len(rest) != 0 {
			t.Errorf("%s: HEAD mit Body %q", was, rest)
		}
		body = soll
	}
	if err != nil || resp.StatusCode != http.StatusBadRequest || !bytes.Equal(body, soll) ||
		resp.Header.Get("Content-Type") != "application/json" || laenge != fmt.Sprint(len(soll)) ||
		resp.Header.Get("X-Correlation-Id") != id {
		t.Errorf("%s: %d %q %v (%v), erwartet 400 mit %q und ID %s", was, resp.StatusCode, body, resp.Header, err, soll, id)
	}
}

// ohneAufruf verlangt, dass der Fake keine seiner Operationen sah.
func ohneAufruf(t *testing.T, was string, d *dienst) {
	t.Helper()
	record, replay, drain, gesamt := d.zaehler()
	if record != 0 || replay != 0 || drain != 0 || gesamt != 0 {
		t.Errorf("%s: Aufrufe record %d, replay %d, drain %d, gesamt %d; erwartet keinen", was, record, replay, drain, gesamt)
	}
}

// TestAnfrageRaute (SPEC-136 Nr. 4 j, LH-QA-04): jedes Target mit rohem `#` ist 400 ODR-E5006, der
// Dienst wird nicht gerufen; jedes Target ohne `#` erreicht ihn unverändert.
func TestAnfrageRaute(t *testing.T) {
	klasse := rauteKlasse()
	mit := 0
	for _, z := range klasse {
		if z.abzuweisen {
			mit++
		}
	}
	if len(klasse) != 781 || mit != 440 {
		t.Fatalf("Klasse: %d Targets, davon %d mit #; erwartet 781 und 440", len(klasse), mit)
	}
	for _, b := range bindungen() {
		t.Run("Klasse "+string(b), func(t *testing.T) { pruefeRauteKlasse(t, b, klasse) })
	}
	t.Run("Formen", pruefeRauteFormen)
	t.Run("Nachbarn", pruefeRauteNachbarn)
	t.Run("Methoden", pruefeRauteMethoden)
	t.Run("Body ungelesen", pruefeRauteBody)
}

// pruefeRauteKlasse fährt die Klasse über einen Server: abgewiesene Targets erreichen den Dienst nie,
// die übrigen unverändert.
func pruefeRauteKlasse(t *testing.T, b bindung, klasse []rauteZiel) {
	u := neuUmgebung(t, b, nil)
	ids := supporttest.NewFestIDs()
	durch := 0
	for _, z := range klasse {
		id := ids.KorrelationsID()
		roh := u.roh(t, zeile("GET", z.target))
		al := u.d.alle()
		if z.abzuweisen {
			pruefeAbweisung(t, z.target, "GET", id, roh)
			if len(al) != durch {
				t.Fatalf("%q: der Dienst wurde gerufen", z.target)
			}
			continue
		}
		durch++
		if len(al) != durch {
			t.Fatalf("%q: der Dienst wurde nicht gerufen: %q", z.target, roh)
		}
		pfad, query, _ := strings.Cut(z.target, "?")
		if a := al[durch-1].a; a.Pfad != pfad || a.RawQuery != query {
			t.Errorf("%q kam als (%q, %q) an", z.target, a.Pfad, a.RawQuery)
		}
	}
	if n := len(zaehlerFolge(u.tel)); n != 440 || durch != 341 {
		t.Errorf("%d gezählte Fehler und %d Aufrufe, erwartet 440 und 341", n, durch)
	}
}

// pruefeRauteFormen führt die Formen des Targets, die den Handler erreichen, ein Target hinter der
// Grenze des Alphabets (60000 Bytes) und die Kombination mit ungültiger Kodierung.
func pruefeRauteFormen(t *testing.T) {
	lang := strings.Repeat("a", 60000)
	faelle := []struct{ methode, target string }{
		{"GET", "/p?x=1#password=WERT"}, {"GET", "/p#"}, {"GET", "/p?#"}, {"GET", "/p##"}, {"GET", "/#?#"},
		{"GET", "/p?%zz#x"}, {"GET", "/p?a=%#x"}, {"GET", "/p?#%"}, {"GET", "/p?%C3%28#x"},
		{"GET", "/" + lang + "#"}, {"GET", "/p?" + lang + "#x"},
		{"GET", "http://h/p#x"}, {"GET", "http://h/#"}, {"GET", "http://h/p?a=1#x"}, {"GET", "http://h?a#x"},
		{"GET", "https://h:1/p#x"},
		{"CONNECT", "/p#x"}, {"CONNECT", "/p?a#x"},
		{"GET", "a:b#c"}, {"GET", "a:#"}, {"GET", "a:b?c#d"},
	}
	if len(faelle) != 21 {
		t.Fatalf("%d Formen, erwartet 21", len(faelle))
	}
	for _, b := range bindungen() {
		u := neuUmgebung(t, b, nil)
		ids := supporttest.NewFestIDs()
		for _, f := range faelle {
			was := fmt.Sprintf("%s %s %.40q (%d Bytes)", b, f.methode, f.target, len(f.target))
			pruefeAbweisung(t, was, f.methode, ids.KorrelationsID(), u.roh(t, zeile(f.methode, f.target)))
		}
		ohneAufruf(t, string(b), u.d)
		if n := len(zaehlerFolge(u.tel)); n != len(faelle) {
			t.Errorf("%s: %d gezählte Fehler, erwartet %d", b, n, len(faelle))
		}
	}
}

// pruefeRauteNachbarn führt jedes Rohbyte neben dem `#`: davor und dahinter im Pfad (ohne `%`, den
// net/http dort als ungültiges Escape abweist) und in der Query.
func pruefeRauteNachbarn(t *testing.T) {
	var targets []string
	for _, c := range rohBytes('%') {
		targets = append(targets, "/a"+string([]byte{c})+"#", "/a#"+string([]byte{c}))
	}
	for _, c := range rohBytes() {
		targets = append(targets, "/p?"+string([]byte{c})+"#", "/p?#"+string([]byte{c}))
	}
	if len(targets) != 221*2+222*2 {
		t.Fatalf("%d Targets, erwartet 886", len(targets))
	}
	u := neuUmgebung(t, "record", nil)
	ids := supporttest.NewFestIDs()
	for _, target := range targets {
		pruefeAbweisung(t, fmt.Sprintf("%q", target), "GET", ids.KorrelationsID(), u.roh(t, zeile("GET", target)))
	}
	ohneAufruf(t, "Nachbarn", u.d)
}

// pruefeRauteMethoden führt jede Methode des Satzes, auch HEAD und CONNECT.
func pruefeRauteMethoden(t *testing.T) {
	ms := methodenSatz()
	if len(ms) != 14 {
		t.Fatalf("%d Methoden, erwartet 14", len(ms))
	}
	for _, b := range bindungen() {
		u := neuUmgebung(t, b, nil)
		ids := supporttest.NewFestIDs()
		for _, m := range ms {
			for _, target := range []string{"/p#x", "/p?#x"} {
				pruefeAbweisung(t, m+" "+target, m, ids.KorrelationsID(), u.roh(t, zeile(m, target, "Content-Length: 0")))
			}
		}
		ohneAufruf(t, string(b), u.d)
	}
}

// ersteAntwort sendet die Bytes und liefert, was bis zum Ende der ersten Antwort ankam. Es wartet
// nicht auf das Ende der Verbindung: bei ungelesenem Body hält net/http sie offen, bis der Client
// trennt (SPEC-136 Ungeprüft).
func ersteAntwort(t *testing.T, addr string, gesendet []byte) []byte {
	t.Helper()
	c, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	_ = c.SetDeadline(time.Now().Add(10 * time.Second))
	if _, err := c.Write(gesendet); err != nil {
		t.Fatal(err)
	}
	var roh bytes.Buffer
	resp, err := http.ReadResponse(bufio.NewReader(io.TeeReader(c, &roh)), nil)
	if err != nil {
		t.Fatalf("keine Antwort: %v (%q)", err, roh.Bytes())
	}
	if _, err := io.ReadAll(resp.Body); err != nil {
		t.Fatalf("Body der Antwort: %v", err)
	}
	_ = resp.Body.Close()
	return roh.Bytes()
}

// pruefeRauteBody hält, dass der Body ungelesen bleibt: ohne `100 Continue` bei Expect, und am
// Handler ohne Verbindung ohne einen Aufruf von Read.
func pruefeRauteBody(t *testing.T) {
	faelle := []struct {
		name string
		kopf []string
		body string
	}{
		{"Expect mit Länge", []string{"Content-Length: 5", "Expect: 100-continue"}, ""},
		{"Expect chunked", []string{"Transfer-Encoding: chunked", "Expect: 100-continue"}, ""},
		{"gesendet", []string{"Content-Length: 5"}, "hallo"},
		{"gesendet chunked", []string{"Transfer-Encoding: chunked"}, "5\r\nhallo\r\n0\r\n\r\n"},
	}
	for _, f := range faelle {
		u := neuUmgebung(t, "record", nil)
		roh := ersteAntwort(t, u.addr, append(zeile("POST", "/p#x", f.kopf...), f.body...))
		if bytes.Contains(roh, []byte("100 Continue")) {
			t.Errorf("%s: der Adapter las den Body: %q", f.name, roh)
		}
		pruefeAbweisung(t, f.name, "POST", supporttest.NewFestIDs().KorrelationsID(), roh)
		ohneAufruf(t, f.name, u.d)
	}
	for _, target := range []string{"/p#x", "/p?a#x"} {
		p := neuProbe(t, "record", nil)
		body := ausBytes([]byte("hallo"))
		r := jRequest(context.Background(), "POST", target)
		r.Body, r.ContentLength = body, 5
		jw := neuJWriter(p.j)
		p.ruf(jw, r)
		if _, _, _, reads := body.stand(); reads != 0 || jw.status != http.StatusBadRequest {
			t.Errorf("%s: %d Reads am Body, Status %d; erwartet keinen Read und 400", target, reads, jw.status)
		}
		for _, schritt := range p.j.folge() {
			if schritt == "Verarbeiten" {
				t.Errorf("%s: Verarbeiten wurde gerufen", target)
			}
		}
	}
}

// TestAnfrageRauteAngehalten (SPEC-136 Nr. 3 b, 4 j): beim angehaltenen Server geht 503 ODR-E5010
// der Abweisung vor.
func TestAnfrageRauteAngehalten(t *testing.T) {
	for _, target := range []string{"/p#x", "/p?a=1#x", "/p?%zz#", "/p##"} {
		p := neuProbe(t, "record", nil)
		p.srv.Anhalten()
		jw := neuJWriter(p.j)
		p.ruf(jw, jRequest(context.Background(), "GET", target))
		gleich(t, target+" Status", jw.status, http.StatusServiceUnavailable)
		gleich(t, target+" Body", jw.body.String(), string(fehlerobjekt(t, model.CodeE5010)))
		gleich(t, target+" Zähler", zaehlerFolge(p.tel.FakeTelemetry), []model.Code{model.CodeE5010})
	}
}

// TestAnfrageRauteTelemetrie (SPEC-136 Nr. 4 j, 16, SPEC-294 Nr. 5, 7 a, LH-QA-04): ein Span mit
// Status 400, ein End, CountError(ODR-E5006) einmal, kein Log; Antwort, Span und Zähler nennen
// nichts aus dem Target.
func TestAnfrageRauteTelemetrie(t *testing.T) {
	const marke = "CANARY"
	for _, target := range []string{
		"/CANARY-PFAD#x", "/p#CANARY-FRAGMENT", "/p#password=CANARY-WERT", "/p?CANARY-NAME=CANARY-WERT#x",
		"/p?x=1#password=CANARY-HINTER", "/CANARY-PFAD/x?a=CANARY-WERT#CANARY-FRAGMENT", "http://CANARY-host/p#x",
		"canary-schema:CANARY-OPAQUE#x",
	} {
		u := neuUmgebung(t, "record", nil)
		roh := u.roh(t, zeile("GET", target))
		pruefeAbweisung(t, target, "GET", supporttest.NewFestIDs().KorrelationsID(), roh)
		if strings.Contains(strings.ToUpper(string(roh)), marke) {
			t.Errorf("%s: die Antwort nennt das Target: %q", target, roh)
		}
		ohneAufruf(t, target, u.d)
		warte(t, target+": End", func() bool { return u.tel.Anzahl(supporttest.OpEnd) > 0 })
		b := buecher(u.tel)
		if len(b) != 1 || b[0].name != support.SpanGatewayRequest || b[0].ends != 1 {
			t.Fatalf("%s: Buch %+v, erwartet ein Gesamtspan mit einem End", target, b)
		}
		gleich(t, target+" Set", b[0].sets, [][]support.Attr{{support.Int("http.response.status_code", http.StatusBadRequest)}})
		gleich(t, target+" Zähler", zaehlerFolge(u.tel), []model.Code{model.CodeE5006})
		gleich(t, target+" Log", u.tel.Anzahl(supporttest.OpLog), 0)
		for _, a := range u.tel.Aufrufe() {
			text := fmt.Sprintf("%v %v %v %v", a.Name, a.Msg, a.Attrs, a.Code)
			if strings.Contains(strings.ToUpper(text), marke) {
				t.Errorf("%s: %v nennt das Target: %s", target, a.Op, text)
			}
		}
	}
}

// TestAnfrageRauteNichtBetroffen (SPEC-136 Nr. 4 j): `%23` im Target und ein `#` in Header-Wert oder
// Body weisen nichts ab; alles geht unverändert an den Dienst.
func TestAnfrageRauteNichtBetroffen(t *testing.T) {
	gelesen := make(chan string, 1)
	tu := func(_ context.Context, a inbound.Anfrage) (inbound.Antwort, error) {
		text := ""
		if a.Body != nil {
			b, err := io.ReadAll(a.Body)
			if err != nil {
				return inbound.Antwort{}, err
			}
			text = string(b)
		}
		gelesen <- text
		return inbound.Antwort{Status: 200, Body: leer()}, nil
	}
	teil := "--b\r\nContent-Type: application/http\r\n\r\nGET Products?x=1#password=WERT HTTP/1.1\r\n\r\n--b--\r\n"
	faelle := []struct {
		target, kopf, wert, body string
	}{
		{target: "/a%23b"}, {target: "/%23"}, {target: "/p?x=%23password=WERT"}, {target: "/p?%23=%23"},
		{target: "http://h/a%23b"},
		{target: "/p", kopf: "X-Frei", wert: "a#b"},
		{target: "/p", kopf: "Referer", wert: "http://h/x#token=1"},
		{target: "/p", kopf: "Cookie", wert: "a=#"},
		{target: "/p", body: "a#b"},
		{target: "/odata/$batch", kopf: "Content-Type", wert: "multipart/mixed; boundary=b", body: teil},
	}
	for _, b := range bindungen() {
		u := neuUmgebung(t, b, tu)
		for i, f := range faelle {
			kopf := []string{fmt.Sprintf("Content-Length: %d", len(f.body))}
			if f.kopf != "" {
				kopf = append(kopf, f.kopf+": "+f.wert)
			}
			zeilen, body := teile(u.roh(t, append(zeile("POST", f.target, kopf...), f.body...)))
			al := u.d.alle()
			if len(al) != i+1 || !strings.HasPrefix(zeilen[0], "HTTP/1.1 200 ") {
				t.Fatalf("%s %+v: %d Aufrufe, Antwort %q %q", b, f, len(al), zeilen[0], body)
			}
			pfad, query, _ := strings.Cut(f.target, "?")
			a := al[i].a
			if a.Pfad != pfad || a.RawQuery != query {
				t.Errorf("%s %q kam als (%q, %q) an", b, f.target, a.Pfad, a.RawQuery)
			}
			if f.kopf != "" {
				gleich(t, f.kopf, al[i].abbild[f.kopf], []string{f.wert})
			}
			gleich(t, f.target+" Body", <-gelesen, f.body)
		}
		gleich(t, string(b)+" Zähler", len(zaehlerFolge(u.tel)), 0)
	}
}
