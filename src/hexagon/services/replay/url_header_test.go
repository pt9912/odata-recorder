package replay_test

import (
	"context"
	"reflect"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/inbound"
)

// TestReplayURLHeader (SPEC-135 Nr. 7 und 13, SPEC-116 Nr. 5, LH-FA-14): ein aufgezeichneter Austausch trägt die nach der
// URL-Regel redigierten Header; der Replay mit anderem Geheimnis in Query und Vary-Header findet ihn und liefert die URL-Header
// mit dem Marker und ohne Benutzerangabe aus. Die Response-Header sind Literale, die allein die URL-Regel erzeugt.
func TestReplayURLHeader(t *testing.T) {
	m := model.Marker
	u := neu(t)
	u.k.Regeln.VaryHeaders = []string{"Referer"}
	u.k.Regeln.RedactQueryParams = []string{"password", "secret"}
	anfrageMit := func(query, referer string) inbound.Anfrage {
		a := anf()
		a.RawQuery = query
		a.Header["Referer"] = []string{referer}
		return a
	}
	aufnahme := anfrageMit("Password=eins&x=1", "http://u:pw@h/s?secret=a#password=b")
	e := u.austausch(1, u.keyFuer(aufnahme, svcID, "/Products"), true)
	e.ResponseHeaders = model.RedigiereHeader(map[string][]string{
		"Location":         {"http://u:pw@h/p#secret=s"},
		"Odata-Entityid":   {"//v@h/p?password=t"},
		"X-Original-Url":   {"//w@h"},
		"Link":             {`<//x@h?secret=y>; rel="next"`},
		"Content-Location": {"/p?x=1#secret="},
		"X-Seq":            {"1"},
	}, nil, u.k.Regeln.RedactQueryParams)
	e.KeyRedacted = true
	u.lege(e)
	resp, err := u.replay(context.Background(), anfrageMit("Password=zwei&x=1", "http://andere:x@h/s?secret=c#password=d"))
	if err != nil {
		t.Fatalf("Replay mit anderem Geheimnis: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	for name, soll := range map[string]string{
		"Location": "http://h/p#secret=" + m, "Odata-Entityid": "//h/p?password=" + m, "X-Original-Url": "//h",
		"Link": `<//h?secret=` + m + `>; rel="next"`, "Content-Location": "/p?x=1#secret=" + m,
	} {
		if !reflect.DeepEqual(resp.Header[name], []string{soll}) {
			t.Errorf("%s: %q, erwartet %q", name, resp.Header[name], soll)
		}
	}
}
