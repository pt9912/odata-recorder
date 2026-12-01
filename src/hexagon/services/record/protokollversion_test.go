package record_test

import (
	"bytes"
	"compress/gzip"
	"compress/zlib"
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"reflect"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/inbound"
)

// Die Fälle setzen UnterHTTP11 an der Anfrage und an der Antwort des Fakes; wie die Adapter den Wert bilden, führen ihre
// Pakete. Verworfen heißt hier auch, dass kein Blob begonnen ist (durchlauf.verworfen).

// versionLauf führt GET oder methode auf pfad mit einer Antwort mit UnterHTTP11 = unter durch den Dienst.
func versionLauf(t *testing.T, methode, pfad string, status int, header map[string][]string, body string, unter bool) durchlauf {
	t.Helper()
	u := neu(t)
	p := antwort(status, header, koerper(body))
	p.unterHTTP11 = unter
	u.upstream.plane(p)
	_, gelesen := u.rundlauf(anfrage(methode, pfad))
	return durchlauf{u: u, e: u.letzter(), seite: seiteAntwort, weiter: gelesen}
}

// versionAnfrage führt eine Anfrage mit methode, UnterHTTP11 = unter, header und body der Länge laenge durch den Dienst.
func versionAnfrage(t *testing.T, methode string, header map[string][]string, body string, laenge int64, unter bool) durchlauf {
	t.Helper()
	u := neu(t)
	u.upstream.plane(leer())
	a := anfrage(methode, "/a/x")
	a.Header = maps.Clone(header)
	a.Body, a.Laenge, a.UnterHTTP11 = strings.NewReader(body), laenge, unter
	u.rundlauf(a)
	return durchlauf{u: u, e: u.letzter(), seite: seiteAnfrage, weiter: u.upstream.gesehen()[0].body}
}

// TestProtokollversion (SPEC-121 Nr. 5, Protokollversion unter 1.1; LH-FA-14, LH-QA-04): record speichert den Body keiner
// Richtung unter einer Version unter 1.1 und leitet unverändert weiter.
func TestProtokollversion(t *testing.T) {
	t.Run("jeder Body der Antwort", versionJederBody)
	t.Run("ohne Aufnahme", versionOhneAufnahme)
	t.Run("Anfrage", versionAnfrageMitBody)
	t.Run("Richtungen", versionRichtungen)
	t.Run("Weiterleitung", versionWeiterleitung)
	t.Run("Protokoll", versionProtokoll)
	t.Run("Abbruch", versionAbbruch)
	t.Run("Kopfzeilen", versionKopfzeilenAendernNichts)
}

// versionVerbindungen sind die Werte von Connection: ohne die Zeile, close, keep-alive in drei Schreibweisen, in einer Liste
// vorn und hinten, neben close in zwei Zeilen, ein anderes Wort und der leere Wert.
func versionVerbindungen() [][]string {
	return [][]string{nil, {"close"}, {"keep-alive"}, {"Keep-Alive"}, {"KEEP-ALIVE"}, {"keep-alive, x-a"}, {"x-a,keep-alive"},
		{"keep-alive", "close"}, {"x-a"}, {""}}
}

// versionKette ist eine Kette von Content-Encoding: ihre Glieder und die Werte, wie sie in den Zeilen stehen.
type versionKette struct{ glieder, werte []string }

// versionKetten sind Ketten, die `Tee` entpackt (SPEC-119 Nr. 6): jede Folge aus einem oder zwei der Namen gzip, deflate und
// identity, je klein, groß und mit Großbuchstaben und Leerraum am Rand, in einem Wert und bei zwei Gliedern auch in zwei
// Werten.
func versionKetten() []versionKette {
	namen := []string{"gzip", "deflate", "identity"}
	var folgen [][]string
	for _, a := range namen {
		folgen = append(folgen, []string{a})
		for _, b := range namen {
			folgen = append(folgen, []string{a, b})
		}
	}
	rand := string([]byte{' ', 0x09})
	schreibweisen := []func(string) string{
		func(s string) string { return s },
		strings.ToUpper,
		func(s string) string { return rand + strings.ToUpper(s[:1]) + s[1:] + rand },
	}
	var ketten []versionKette
	for _, f := range folgen {
		for _, schreibe := range schreibweisen {
			teile := make([]string, len(f))
			for i, n := range f {
				teile[i] = schreibe(n)
			}
			ketten = append(ketten, versionKette{f, []string{strings.Join(teile, ",")}})
			if len(f) == 2 {
				ketten = append(ketten, versionKette{f, teile})
			}
		}
	}
	return ketten
}

// versionCodiert packt body mit den Gliedern in ihrer Reihenfolge; identity ändert nichts.
func versionCodiert(t *testing.T, glieder []string, body string) string {
	t.Helper()
	for _, g := range glieder {
		var (
			b bytes.Buffer
			w io.WriteCloser
		)
		switch g {
		case "gzip":
			w = gzip.NewWriter(&b)
		case "deflate":
			w = zlib.NewWriter(&b)
		default:
			continue
		}
		if _, err := io.WriteString(w, body); err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		body = b.String()
	}
	return body
}

// Kein Wert aus versionVerbindungen, keine Kette aus versionKetten und keine leere Werteliste ändert die Regel, in beiden
// Richtungen: unter 1.1 ist der Body verworfen; dieselbe Nachricht ab 1.1 ist gespeichert, die Kopfzeile allein verwirft
// also nicht.
func versionKopfzeilenAendernNichts(t *testing.T) {
	const json = `{"a":"b"}`
	type fall struct {
		header map[string][]string
		body   string
	}
	var faelle []fall
	mit := func(name string, werte []string, body string) {
		h := map[string][]string{"Content-Type": {"application/json"}}
		if werte != nil {
			h[name] = werte
		}
		faelle = append(faelle, fall{h, body})
	}
	for _, v := range versionVerbindungen() {
		mit("Connection", v, json)
	}
	for _, k := range versionKetten() {
		mit("Content-Encoding", k.werte, versionCodiert(t, k.glieder, json))
	}
	mit("Content-Encoding", []string{}, json)
	if len(faelle) != 10+63+1 {
		t.Fatalf("%d Fälle, erwartet 74", len(faelle))
	}
	for _, f := range faelle {
		name := fmt.Sprintf("%q", f.header)
		for _, unter := range []bool{false, true} {
			for _, d := range []durchlauf{
				versionLauf(t, "GET", "/a/x", 200, f.header, f.body, unter),
				versionAnfrage(t, "POST", f.header, f.body, int64(len(f.body)), unter),
			} {
				if !unter {
					d.gespeichert(t, name+" ab 1.1", f.body, model.BodyPresent)
					continue
				}
				d.verworfen(t, name+" unter 1.1", f.body)
				if len(d.u.gruende()) != 1 {
					t.Errorf("%s %s: Gründe %v", d.seite, name, d.u.gruende())
				}
			}
		}
	}
}

// Der Grund encoding steht auch, wenn der Strom in einer Richtung abbricht (SPEC-119 Nr. 9); der Fehler geht unverändert
// weiter.
func versionAbbruch(t *testing.T) {
	const teil = `{"a":`
	header := map[string][]string{"Content-Type": {"application/json"}}
	u := neu(t)
	p := antwort(200, header, koerper(teil).dann(nil, "", errVerbindung))
	p.unterHTTP11 = true
	u.upstream.plane(p)
	ant, err := u.record(context.Background(), anfrage("GET", "/a/x"))
	if err != nil {
		t.Fatalf("Record: %v", err)
	}
	gelesen, lesefehler := io.ReadAll(ant.Body)
	schliesse(t, ant.Body)
	if !errors.Is(lesefehler, errVerbindung) || string(gelesen) != teil {
		t.Errorf("Antwort: der Client las %q, %v", gelesen, lesefehler)
	}
	if e := u.letzter(); e.Capture != model.CaptureFailed || u.gruende()[seiteAntwort] != "encoding" {
		t.Errorf("Antwort: %s, Gründe %v", e.Capture, u.gruende())
	}

	n := neu(t)
	a := anfrage("POST", "/a/x")
	a.Header = maps.Clone(header)
	a.Body, a.Laenge, a.UnterHTTP11 = io.MultiReader(strings.NewReader(teil), iotest.ErrReader(errVerbindung)), 20, true
	if _, err := n.record(context.Background(), a); !errors.Is(err, errVerbindung) {
		t.Errorf("Anfrage: Record: %v", err)
	}
	if e := n.letzter(); e.Capture != model.CaptureFailed || n.gruende()[seiteAnfrage] != "encoding" {
		t.Errorf("Anfrage: %s, Gründe %v", e.Capture, n.gruende())
	}
}

// Jede Body-Art, der Status 500 und ein leerer Body: unter 1.1 verworfen mit encoding, ab 1.1 gespeichert.
func versionJederBody(t *testing.T) {
	const (
		json  = `{"a":"b"}`
		edmx  = `<edmx:Edmx Version="4.0" xmlns:edmx="http://docs.oasis-open.org/odata/ns/edmx"><edmx:DataServices/></edmx:Edmx>`
		wertP = "/a/Products(1)/Name/$value"
	)
	faelle := []struct {
		name, pfad, typ, body string
		status                int
		mehr                  map[string][]string
		ohne                  model.BodyState
	}{
		{"JSON", "/a/x", "application/json", json, 200, nil, model.BodyPresent},
		{"$value", wertP, "text/plain", "Anvil", 200, nil, model.BodyPresent},
		{"$metadata", "/a/$metadata", "application/xml", edmx, 200, nil, model.BodyPresent},
		{"$count", "/a/Products/$count", "text/plain", "42", 200, nil, model.BodyPresent},
		{"Status 500", "/a/x", "application/json", json, 500, nil, model.BodyPresent},
		{"leer mit Content-Length 0", "/a/x", "application/json", "", 200,
			map[string][]string{"Content-Length": {"0"}}, model.BodyAbsent},
		{"leerer $value", wertP, "text/plain", "", 200, nil, model.BodyAbsent},
	}
	for _, f := range faelle {
		header := map[string][]string{"Content-Type": {f.typ}}
		maps.Copy(header, f.mehr)
		versionLauf(t, "GET", f.pfad, f.status, header, f.body, false).gespeichert(t, f.name+" ab 1.1", f.body, f.ohne)
		d := versionLauf(t, "GET", f.pfad, f.status, header, f.body, true)
		d.verworfen(t, f.name+" unter 1.1", f.body)
		if d.e.RequestBody != model.BodyAbsent || len(d.u.gruende()) != 1 {
			t.Errorf("%s: Anfrage %s, Gründe %v", f.name, d.e.RequestBody, d.u.gruende())
		}
	}
}

// Ohne Aufnahme gibt es nichts zu verwerfen.
func versionOhneAufnahme(t *testing.T) {
	header := map[string][]string{"Content-Type": {"application/json"}}
	for _, f := range []struct {
		methode string
		status  int
	}{{"HEAD", 200}, {"GET", 101}, {"GET", 204}, {"GET", 304}} {
		versionLauf(t, f.methode, "/a/x", f.status, header, "", true).gespeichert(t, f.methode, "", model.BodyAbsent)
	}
	for _, mitLeser := range []bool{false, true} {
		u := neu(t)
		u.upstream.plane(leer())
		a := anfrage("GET", "/a/x")
		a.UnterHTTP11 = true
		if mitLeser {
			a.Body = strings.NewReader("")
		}
		u.rundlauf(a)
		d := durchlauf{u: u, e: u.letzter(), seite: seiteAnfrage}
		d.gespeichert(t, "Anfrage ohne Body", "", model.BodyAbsent)
		if d.e.MatchKey == "" {
			t.Errorf("Anfrage ohne Body, Leser %v: kein Match-Key", mitLeser)
		}
	}
}

// Ein Body der Anfrage: unter 1.1 verworfen, ohne Match-Key; ab 1.1 gespeichert, mit Match-Key; bei jeder Methode.
func versionAnfrageMitBody(t *testing.T) {
	for _, methode := range []string{"GET", "POST", "PUT", "PATCH", "DELETE"} {
		versionAnfrageMitMethode(t, methode)
	}
}

func versionAnfrageMitMethode(t *testing.T, methode string) {
	const body = `{"a":"b"}`
	typ := []string{"application/json"}
	for _, f := range []struct {
		name, body string
		laenge     int64
		header     map[string][]string
	}{
		{"Content-Length", body, int64(len(body)), map[string][]string{"Content-Type": typ}},
		{"Content-Length und Transfer-Encoding", body, int64(len(body)),
			map[string][]string{"Content-Type": typ, "Transfer-Encoding": {"chunked"}}},
		{"Länge unbekannt", body, -1, map[string][]string{"Content-Type": typ}},
		{"leer, Länge unbekannt", "", -1, map[string][]string{"Content-Type": typ}},
	} {
		name := methode + " " + f.name
		d := versionAnfrage(t, methode, f.header, f.body, f.laenge, true)
		d.verworfen(t, name, f.body)
		if d.e.MatchKey != "" || len(d.u.gruende()) != 1 {
			t.Errorf("%s: Match-Key %q, Gründe %v", name, d.e.MatchKey, d.u.gruende())
		}
		soll := model.BodyPresent
		if f.body == "" {
			soll = model.BodyAbsent
		}
		k := versionAnfrage(t, methode, f.header, f.body, f.laenge, false)
		k.gespeichert(t, name+" ab 1.1", f.body, soll)
		if k.e.MatchKey == "" {
			t.Errorf("%s ab 1.1: kein Match-Key", name)
		}
	}
}

// Alle vier Kombinationen: jede Richtung für sich, je verworfener Richtung ein Eintrag.
func versionRichtungen(t *testing.T) {
	const anfrageText, antwortText = `{"q":1}`, `{"r":2}`
	zahl := 0
	for _, anfrageUnter := range []bool{false, true} {
		for _, antwortUnter := range []bool{false, true} {
			zahl++
			u := neu(t)
			p := antwort(200, map[string][]string{"Content-Type": {"application/json"}}, koerper(antwortText))
			p.unterHTTP11 = antwortUnter
			u.upstream.plane(p)
			a := mitBody(anfrage("POST", "/a/x"), "application/json", anfrageText)
			a.UnterHTTP11 = anfrageUnter
			_, gelesen := u.rundlauf(a)
			e := u.letzter()
			stand := map[bool]model.BodyState{false: model.BodyPresent, true: model.BodyDiscarded}
			soll := map[string]string{}
			if anfrageUnter {
				soll[seiteAnfrage] = "encoding"
			}
			if antwortUnter {
				soll[seiteAntwort] = "encoding"
			}
			eintraege := 0
			for _, x := range u.log.alle() {
				if x.attrs["ereignis"] == "capture" {
					eintraege++
				}
			}
			if e.RequestBody != stand[anfrageUnter] || e.ResponseBody != stand[antwortUnter] || !maps.Equal(u.gruende(), soll) ||
				eintraege != len(soll) || gelesen != antwortText || u.upstream.gesehen()[0].body != anfrageText {
				t.Errorf("Anfrage unter %v, Antwort unter %v: %s %s, Gründe %v in %d Einträgen, weiter %q %q", anfrageUnter,
					antwortUnter, e.RequestBody, e.ResponseBody, u.gruende(), eintraege, u.upstream.gesehen()[0].body, gelesen)
			}
		}
	}
	if zahl != 4 {
		t.Fatalf("%d Kombinationen, erwartet 4", zahl)
	}
}

// gesehenerAustausch ist, was Client und Upstream von einem Austausch sehen.
type gesehenerAustausch struct {
	status                  int
	antwortKopf, anfrageUp  map[string][]string
	client, upstream        string
	laenge                  int64
	methode, pfad, rawQuery string
}

// Weitergeleitet wird unter 1.1 wie ab 1.1: Status, Header und Bytes in beiden Richtungen, auch in mehreren Stücken und über
// MaxBytes hinaus.
func versionWeiterleitung(t *testing.T) {
	crlf := string([]byte{0x0d, 0x0a})
	rahmen := "4" + crlf + "abcd" + crlf + "0" + crlf + crlf
	lang := strings.Repeat("x", 400)
	var laeufe []gesehenerAustausch
	for _, unter := range []bool{false, true} {
		u := neu(t)
		p := antwort(201, map[string][]string{"Content-Type": {"application/json"}, "X-Frei": {"a", "b"}},
			koerper(rahmen, lang, rahmen))
		p.unterHTTP11 = unter
		u.upstream.plane(p)
		a := mitBody(anfrage("POST", "/a/x"), "application/json", rahmen+lang)
		a.RawQuery, a.UnterHTTP11 = "q=1", unter
		ant, gelesen := u.rundlauf(a)
		g := u.upstream.gesehen()[0]
		laeufe = append(laeufe, gesehenerAustausch{ant.Status, ant.Header, g.a.Header, gelesen, g.body, g.a.Laenge,
			g.a.Methode, g.a.Pfad, g.a.RawQuery})
	}
	if !reflect.DeepEqual(laeufe[0], laeufe[1]) {
		t.Errorf("unter 1.1 anders weitergeleitet:\n%+v\n%+v", laeufe[0], laeufe[1])
	}
	if l := laeufe[1]; l.client != rahmen+lang+rahmen || l.upstream != rahmen+lang || l.status != 201 {
		t.Errorf("unter 1.1: Status %d, Client %q, Upstream %q", l.status, l.client, l.upstream)
	}
}

// Ein Eintrag capture je verworfener Richtung mit dem Grund encoding, auch mit weiteren Anlässen; er trägt keinen Wert der
// Nachricht (pruefeEintraege hält die Attribute vollständig).
func versionProtokoll(t *testing.T) {
	const body = `{"password":"` + geheim + `"}`
	typ := []string{"application/json"}
	anlaesse := []struct {
		name   string
		header map[string][]string
	}{
		{"allein die Version", map[string][]string{"Content-Type": typ}},
		{"mit Content-Encoding br", map[string][]string{"Content-Type": typ, "Content-Encoding": {"br"}}},
		{"mit unbekanntem Typ", map[string][]string{"Content-Type": {"application/octet-stream"}}},
		{"mit Name mit Leerzeichen", map[string][]string{"Content-Type": typ, "Transfer-Encoding ": {"chunked"}}},
		{"mit allen drei", map[string][]string{"Content-Type": {"application/octet-stream"}, "Content-Encoding": {"br"},
			"Content-Encoding ": {"gzip"}}},
	}
	for _, f := range anlaesse {
		for _, richtung := range []string{seiteAntwort, seiteAnfrage} {
			u := neu(t)
			var a inbound.Anfrage
			if richtung == seiteAntwort {
				p := antwort(200, f.header, koerper(body))
				p.unterHTTP11 = true
				u.upstream.plane(p)
				a = anfrage("GET", "/a/x")
			} else {
				u.upstream.plane(leer())
				a = anfrage("POST", "/a/x")
				a.Header = maps.Clone(f.header)
				a.Body, a.Laenge, a.UnterHTTP11 = strings.NewReader(body), int64(len(body)), true
			}
			ant, err := u.record(context.Background(), a)
			if err != nil {
				t.Fatalf("%s %s: %v", richtung, f.name, err)
			}
			liesUndSchliesse(t, ant.Body)
			pruefeEintraege(t, richtung+" "+f.name, u.log.alle(), []map[string]string{
				{"ereignis": "capture", "error_code": "ODR-E2401", "richtung": richtung, "grund": "encoding"},
			})
		}
	}
}
