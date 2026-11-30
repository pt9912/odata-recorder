package integration_test

import (
	"bufio"
	"compress/zlib"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/pt9912/odata-recorder/src/bootstrap"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/inbound"
)

// Kopfzeilennamen mit Leerzeichen am Ende aus den Rohbytes eines Upstreams (SPEC-115 Nr. 2, SPEC-120 Nr. 5, LH-QA-04, LH-FA-14).
// Der Upstream ist ein TCP-Server, weil der Go-Server einen solchen Namen nicht schreibt.

// rohUpstream schreibt je Anfrage die Bytes antworte(Pfad) und schließt die Verbindung; er liefert seine Basis-URL.
func rohUpstream(t *testing.T, antworte func(pfad string) string) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var offen sync.WaitGroup
	t.Cleanup(func() {
		_ = l.Close()
		offen.Wait()
	})
	offen.Add(1)
	go func() {
		defer offen.Done()
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			offen.Add(1)
			go func() {
				defer offen.Done()
				defer func() { _ = c.Close() }()
				_ = c.SetDeadline(time.Now().Add(20 * time.Second))
				anfrage, err := http.ReadRequest(bufio.NewReader(c))
				if err != nil {
					return
				}
				_, _ = io.WriteString(c, antworte(anfrage.URL.Path))
			}()
		}
	}()
	return "http://" + l.Addr().String()
}

// rohAntwort ist eine Antwort 200 mit dem Typ, der Länge und den Kopfzeilen weitere, Byte für Byte.
func rohAntwort(typ, inhalt string, weitere ...string) string {
	crlf := string([]byte{0x0d, 0x0a})
	kopf := append([]string{"HTTP/1.1 200 OK", "Content-Type: " + typ,
		"Content-Length: " + strconv.Itoa(len(inhalt)), "Connection: close"}, weitere...)
	return strings.Join(kopf, crlf) + crlf + crlf + inhalt
}

// kopfUpstream beantwortet `$metadata` mit linkCSDL ohne zeilen, jede andere Anfrage mit den Kopfzeilen zeilen und dem JSON
// body, und liefert seine Basis-URL.
func kopfUpstream(t *testing.T, zeilen []string, body string) string {
	t.Helper()
	daten, metadaten := rohAntwort("application/json", body, zeilen...), rohAntwort("application/xml", linkCSDL)
	return rohUpstream(t, func(pfad string) string {
		if strings.HasSuffix(pfad, "/$metadata") {
			return metadaten
		}
		return daten
	})
}

// kopfAbspielen beendet die erste Session von rec, importiert sie, legt einen Workspace an, fährt rec herunter und fährt
// einen Replay auf dir hoch; spiele schickt ihm eine Anfrage. extra sind weitere Zeilen seiner Umgebung.
func kopfAbspielen(ctx context.Context, t *testing.T, rec *bootstrap.Handle, dir, upstream string, extra ...string) (spiele func(anfrage) antwort) {
	t.Helper()
	sitzung := ersteSitzung(ctx, t, rec)
	if _, err := rec.Sessions().Beenden(ctx, sitzung); err != nil {
		t.Fatalf("Beenden: %v", err)
	}
	hash := sha256.Sum256([]byte(linkCSDL))
	erg, err := rec.Import().Import(ctx, inbound.ImportAnfrage{
		ImportID: "kopf-import", ServiceID: serviceID, SourceSessionIDs: []string{sitzung}, MetadataHash: "sha256:" + hex.EncodeToString(hash[:]),
	})
	if err != nil {
		t.Fatalf("Import: %v", err)
	}
	ws, err := rec.Workspaces().Create(ctx, erg.Import.BaselineSnapshotID, "")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := rec.Herunterfahren(ctx); err != nil {
		t.Fatalf("Herunterfahren(record): %v", err)
	}
	rep := hochgefahren(ctx, t, konfig(t, "replay", dir, upstream, extra...))
	c := neuerClient(t, rep.Adresse())
	return func(a anfrage) antwort {
		return c.hole(a, map[string]string{
			"X-Recorder-Workspace": ws.ID, "X-Recorder-Recording-Session": sitzung, "X-Recorder-Replay-Session": "rep-kopf"})
	}
}

// nichtAbspielbar verlangt 422 mit ODR-E5008.
func nichtAbspielbar(t *testing.T, wo string, w antwort) {
	t.Helper()
	if w.status != 422 || !strings.Contains(string(w.body), "ODR-E5008") {
		t.Errorf("%s: %d %q, erwartet 422 ODR-E5008", wo, w.status, w.body)
	}
}

// TestKopfnameMitLeerzeichenAmEnde (SPEC-115 Nr. 2 und 8 a, LH-QA-04): kein Wert unter `Location : …`, `Set-Cookie : …` und
// `Link  : …` und hinter `#!/` steht in DATA_DIR; Namen und Werte ohne Treffer sind gespeichert.
func TestKopfnameMitLeerzeichenAmEnde(t *testing.T) {
	ctx := context.Background()
	basis := kopfUpstream(t, []string{
		"Location : https://h.example/cb?access_token=CANARY-KOPF-LOCATION",
		"Set-Cookie : s=CANARY-KOPF-COOKIE",
		`Link  : <https://h.example/p?token=CANARY-KOPF-LINK>; rel="next"`,
		"Content-Location: https://h.example/cb#!/access_token=CANARY-KOPF-FRAGMENT",
		"X-Kopfkontrolle : KOPF-KONTROLLE",
	}, `{"u":"https://h.example/cb#/access_token=CANARY-KOPF-BODY"}`)
	dir := t.TempDir()
	rec := hochgefahren(ctx, t, konfig(t, "record", dir, basis+"/odata"))
	w := neuerClient(t, rec.Adresse()).hole(anfrage{"/odata/Links", acceptJSON}, nil)
	if w.status != 200 || !strings.Contains(string(w.body), "CANARY-KOPF-BODY") {
		t.Fatalf("Aufnahme: %d %s", w.status, w.body)
	}
	if err := rec.Herunterfahren(ctx); err != nil {
		t.Fatalf("Herunterfahren: %v", err)
	}
	if _, funde := durchsuche(t, dir, []string{"CANARY-KOPF"}); len(funde) != 0 {
		t.Errorf("Geheimnis in DATA_DIR: %v", funde)
	}
	// Kontrolle zum Leerstand: die Header des Upstreams und der Body sind gespeichert.
	kontrollen := []string{"X-Kopfkontrolle ", "KOPF-KONTROLLE", "Location ", "Set-Cookie ", "Link  ",
		"cb?access_token=" + model.Marker, "cb#!/access_token=" + model.Marker, "cb#/access_token=" + model.Marker}
	_, funde := durchsuche(t, dir, kontrollen)
	gefunden := map[string]bool{}
	for _, f := range funde {
		gefunden[f.geheimnis] = true
	}
	for _, k := range kontrollen {
		if !gefunden[k] {
			t.Errorf("%q steht nicht in DATA_DIR", k)
		}
	}
}

// TestKopfnameMitLeerzeichenBeimClient (SPEC-115 Nr. 2, SPEC-136 Ungeprüft, LH-FA-14): eine Kopfzeile des Upstreams mit
// Leerzeichen vor dem `:` erreicht den Client weder beim Aufzeichnen noch beim Abspielen; die ohne Leerzeichen erreicht ihn in
// beiden. Der erste Austausch führt einen Header mit Adresse, einen gelisteten, zwei nicht genannte (ein und zwei
// Leerzeichen) und `Content-Type`. Der zweite führt `Content-Encoding` und `Transfer-Encoding`; sein Body ist nicht
// gespeichert, er wird deshalb allein beim Aufzeichnen geprüft und beim Abspielen abgewiesen.
func TestKopfnameMitLeerzeichenBeimClient(t *testing.T) {
	ctx := context.Background()
	// Je Zeile steht im Wert ein Kennwort `WERT-…`, das keine Regel ersetzt.
	const kontrolle = "X-Ohne: WERT-KONTROLLE"
	body := `{"@odata.context":"$metadata#Links","value":[{"Url":"a"}]}`
	adressen := rohAntwort("application/json", body,
		"Location : https://h.example/WERT-ADRESSE?access_token=a",
		"Set-Cookie : s=WERT-GELISTET",
		"X-Frei : WERT-FREI",
		"X-Zwei  : WERT-ZWEI",
		"Content-Type : WERT-TYP",
		kontrolle,
	)
	rahmung := rohAntwort("application/json", body,
		"Content-Encoding : WERT-CODIERUNG",
		"Transfer-Encoding : WERT-RAHMUNG",
		kontrolle,
	)
	basis := rohUpstream(t, func(pfad string) string {
		switch {
		case strings.HasSuffix(pfad, "/$metadata"):
			return rohAntwort("application/xml", linkCSDL)
		case strings.HasSuffix(pfad, "/Andere"):
			return rahmung
		}
		return adressen
	})
	pruefe := func(wo string, w antwort) {
		if w.status != 200 || string(w.body) != body {
			t.Errorf("%s: %d %s", wo, w.status, w.body)
		}
		var gesehen []string
		for name, werte := range w.header {
			for _, wert := range werte {
				if strings.Contains(wert, "WERT-") {
					gesehen = append(gesehen, name+": "+wert)
				}
			}
		}
		slices.Sort(gesehen)
		if !slices.Equal(gesehen, []string{kontrolle}) {
			t.Errorf("%s: beim Client %q, erwartet allein %q", wo, gesehen, kontrolle)
		}
	}
	dir := t.TempDir()
	rec := hochgefahren(ctx, t, konfig(t, "record", dir, basis+"/odata"))
	rc := neuerClient(t, rec.Adresse())
	rc.hole(anfrage{"/odata/$metadata", acceptXML}, nil)
	pruefe("record", rc.hole(anfrage{"/odata/Links", acceptJSON}, nil))
	pruefe("record, zweiter Austausch", rc.hole(anfrage{"/odata/Andere", acceptJSON}, nil))
	spiele := kopfAbspielen(ctx, t, rec, dir, basis+"/odata")
	// Kontrolle: die nicht genannten Zeilen sind gespeichert, die Wiedergabe hat sie also wegzulassen; der zweite Austausch
	// ist angelegt.
	for _, marke := range []string{"WERT-FREI", "WERT-CODIERUNG", "WERT-RAHMUNG"} {
		if _, funde := durchsuche(t, dir, []string{marke}); len(funde) == 0 {
			t.Errorf("%s steht nicht in DATA_DIR", marke)
		}
	}
	pruefe("replay", spiele(anfrage{"/odata/Links", acceptJSON}))
	nichtAbspielbar(t, "replay, zweiter Austausch", spiele(anfrage{"/odata/Andere", acceptJSON}))
}

// TestRahmungMitLeerzeichenAmEnde (SPEC-115 Nr. 2, SPEC-121 Nr. 5, LH-QA-04, LH-FA-14): ein mit `deflate` gepackter `$value`
// unter `Content-Encoding : ` und ein `$value` mit Chunk-Rahmen unter `Transfer-Encoding : chunked`, der den Namen
// `access_token` zerteilt, stehen weder gepackt noch gerahmt in DATA_DIR; der Client erhält beim Aufzeichnen die Bytes des
// Upstreams, das Abspielen ist 422, auch mit `REPLAY_REDACTED_BODIES=true`. Der Lauf ohne diese zwei Kopfzeilen belegt,
// dass die Suche die Bytes fände.
func TestRahmungMitLeerzeichenAmEnde(t *testing.T) {
	// gepackt ist `?m=!!` in zlib; die Bytes sind gültiges UTF-8.
	gepackt := string([]byte{0x78, 0xda, 0xb3, 0xcf, 0xb5, 0x55, 0x54, 0x04, 0x00, 0x04, 0x0e, 0x01, 0x2c})
	z, err := zlib.NewReader(strings.NewReader(gepackt))
	if err != nil {
		t.Fatal(err)
	}
	if klar, err := io.ReadAll(z); err != nil || string(klar) != "?m=!!" || !utf8.ValidString(gepackt) {
		t.Fatalf("Aufbau: entpackt %q, %v", klar, err)
	}
	crlf := string([]byte{0x0d, 0x0a})
	chunk := func(s string) string { return strconv.FormatInt(int64(len(s)), 16) + crlf + s + crlf }
	gerahmt := chunk("https://h.example/cb?acces") + chunk("s_token=CANARY-RAHMUNG") + "0" + crlf + crlf
	if strings.Contains(gerahmt, "access_token") {
		t.Fatal("Aufbau: der Rahmen zerteilt den Namen nicht")
	}
	for _, mitZeile := range []bool{true, false} {
		rahmungLauf(t, mitZeile, gepackt, gerahmt)
	}
}

// rahmungLauf zeichnet die zwei `$value` auf, mit oder ohne ihre Kopfzeile mit Leerzeichen, spielt sie ab und durchsucht
// DATA_DIR.
func rahmungLauf(t *testing.T, mitZeile bool, gepackt, gerahmt string) {
	t.Helper()
	ctx := context.Background()
	faelle := []struct {
		pfad, body, zeile, marke string
	}{
		{"/odata/Products(1)/Name/$value", gepackt, "Content-Encoding : deflate", "ANGELEGT-GEPACKT"},
		{"/odata/Products(2)/Name/$value", gerahmt, "Transfer-Encoding : chunked", "ANGELEGT-GERAHMT"},
	}
	antworten := map[string]string{"/odata/$metadata": rohAntwort("application/xml", linkCSDL)}
	for _, f := range faelle {
		weitere := []string{"X-Rahmung-Kontrolle: " + f.marke}
		if mitZeile {
			weitere = append(weitere, f.zeile)
		}
		antworten[f.pfad] = rohAntwort("text/plain", f.body, weitere...)
	}
	// Dieselben Bytes unter dem richtigen Namen: REDACT_QUERY_PARAMS mit `m` wirkt in diesem Lauf.
	const richtig = "/odata/Products(3)/Name/$value"
	antworten[richtig] = rohAntwort("text/plain", gepackt, "Content-Encoding: deflate")
	basis := rohUpstream(t, func(pfad string) string { return antworten[pfad] })

	dir := t.TempDir()
	rec := hochgefahren(ctx, t, konfig(t, "record", dir, basis+"/odata", "REDACT_QUERY_PARAMS=m"))
	rc := neuerClient(t, rec.Adresse())
	rc.hole(anfrage{"/odata/$metadata", acceptXML}, nil)
	for _, f := range faelle {
		if w := rc.hole(anfrage{f.pfad, acceptText}, nil); w.status != 200 || string(w.body) != f.body {
			t.Errorf("%s, mit Zeile %v: record %d %q, erwartet die Bytes des Upstreams", f.zeile, mitZeile, w.status, w.body)
		}
	}
	if w := rc.hole(anfrage{richtig, acceptText}, nil); w.status != 200 || string(w.body) != gepackt {
		t.Errorf("richtiger Name: record %d %q", w.status, w.body)
	}
	spiele := kopfAbspielen(ctx, t, rec, dir, basis+"/odata", "REDACT_QUERY_PARAMS=m", "REPLAY_REDACTED_BODIES=true")

	// roh sind die Bytes, die ohne die Regel in DATA_DIR stünden; die Kontrollen belegen die angelegten Austausche.
	roh := []string{gepackt, "?acces", "CANARY-RAHMUNG"}
	kontrollen := []string{faelle[0].marke, faelle[1].marke, "?m=" + model.Marker}
	_, funde := durchsuche(t, dir, slices.Concat(roh, kontrollen))
	gefunden := map[string]bool{}
	for _, f := range funde {
		gefunden[f.geheimnis] = true
	}
	for _, marke := range roh {
		if gefunden[marke] == mitZeile {
			t.Errorf("mit Zeile %v: %q in DATA_DIR: %v", mitZeile, marke, gefunden[marke])
		}
	}
	for _, k := range kontrollen {
		if !gefunden[k] {
			t.Errorf("mit Zeile %v: %q steht nicht in DATA_DIR", mitZeile, k)
		}
	}
	for _, f := range faelle {
		w := spiele(anfrage{f.pfad, acceptText})
		if mitZeile {
			nichtAbspielbar(t, f.zeile, w)
		} else if w.status != 200 || string(w.body) != f.body {
			t.Errorf("ohne %s: replay %d %q", f.zeile, w.status, w.body)
		}
	}
}
