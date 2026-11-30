package replay_test

import (
	"context"
	"reflect"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/inbound"
)

// TestReplayURLHeader (SPEC-135 Nr. 7 und 13, SPEC-116 Nr. 5, LH-FA-14): ein aufgezeichneter Austausch trägt die nach der
// URL-Regel redigierten Header; der Replay mit anderem Geheimnis in Query und Vary-Header findet ihn und liefert jeden der acht
// URL-Header (SPEC-115 Nr. 3) mit beiden Werten aus: mit dem Marker und ohne Benutzerangabe. Die erwarteten Werte sind Literale,
// die allein die URL-Regel erzeugt.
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
	faelle := []struct {
		name      string
		roh, soll []string
	}{
		{"Location", []string{"http://u:pw@a/p#secret=s", "//v@a2"}, []string{"http://a/p#secret=" + m, "//a2"}},
		{"Content-Location", []string{"/b?x=1#secret=", "//v@b2"}, []string{"/b?x=1#secret=" + m, "//b2"}},
		{"Link", []string{`<//x@c?secret=y>; rel="next"`, `<//v@c2>; rel="prev"`},
			[]string{`<//c?secret=` + m + `>; rel="next"`, `<//c2>; rel="prev"`}},
		{"Refresh", []string{"0; url=//x@d?password=y", "5; url=//v@d2"}, []string{"0; url=//d?password=" + m, "5; url=//d2"}},
		{"Odata-Entityid", []string{"//v@e/p?password=t", "//v@e2"}, []string{"//e/p?password=" + m, "//e2"}},
		{"Odata-Location", []string{"//v@f/q?secret=t", "//v@f2"}, []string{"//f/q?secret=" + m, "//f2"}},
		{"Referer", []string{"//v@g/r#password=t", "//v@g2"}, []string{"//g/r#password=" + m, "//g2"}},
		{"X-Original-Url", []string{"//w@i/s?secret=t", "//w@i2"}, []string{"//i/s?secret=" + m, "//i2"}},
	}
	roh := map[string][]string{"X-Seq": {"1"}}
	for _, f := range faelle {
		roh[f.name] = f.roh
	}
	if len(roh) != 8+1 {
		t.Fatalf("%d Header in der Fixture, erwartet acht URL-Header und X-Seq", len(roh))
	}
	e.ResponseHeaders = model.RedigiereHeader(roh, nil, u.k.Regeln.RedactQueryParams)
	e.KeyRedacted = true
	u.lege(e)
	resp, err := u.replay(context.Background(), anfrageMit("Password=zwei&x=1", "http://andere:x@h/s?secret=c#password=d"))
	if err != nil {
		t.Fatalf("Replay mit anderem Geheimnis: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	for _, f := range faelle {
		if !reflect.DeepEqual(resp.Header[f.name], f.soll) {
			t.Errorf("%s: %q, erwartet %q", f.name, resp.Header[f.name], f.soll)
		}
	}
}
