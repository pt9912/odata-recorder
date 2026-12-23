package mock_test

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/inbound"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/support"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/support/supporttest"
	"github.com/pt9912/odata-recorder/src/hexagon/services/mock"
)

func snapshotUmg(t *testing.T, g int) *umg {
	u := pagingUmg(t, g)
	u.k.Dienste[0].SnapshotBlaettern = true
	u.paging = supporttest.NewPagingKoordination()
	u.paging.Vor = func(ctx context.Context) error { return u.p.beginn(ctx, "Paging.Mit") }
	u.pagingIDs = &pagingIDsFake{p: u.p}
	u.k.Paging, u.k.PagingIDs = u.paging, u.pagingIDs
	return u
}

func snapshotKennung(n int) string { return fmt.Sprintf("pgf-%032x", n) }
func snapshotTokenOrakel(dienst, roh, kennung, position string) string {
	finger := roh
	if roh != "" {
		finger += "&"
	}
	daten := []byte(fmt.Sprintf("snapshot:%q:%x:%s:%s", dienst, sha256.Sum256([]byte(finger)), kennung, position))
	return snapshotSignatur(daten)
}
func snapshotSignatur(daten []byte) string {
	summe := sha256.Sum256(daten)
	return base64.RawURLEncoding.EncodeToString(append(slices.Clone(daten), summe[:]...))
}
func snapshotAnfrage(methode, root, ws, set, roh string) inbound.Anfrage {
	a := anfrage(methode, root+"/"+set)
	a.Header["X-Recorder-Workspace"] = []string{ws}
	a.Header["Host"] = []string{"fremd.test"}
	a.RawQuery = roh
	return a
}
func snapshotRufe(u *umg, m *mock.Mocker, methode, root, ws, set, roh string, o model.Optionen) (inbound.Antwort, error) {
	u.p.leeren()
	ast := pagingURL(u.t, model.RessourceMenge, set, roh, o)
	u.c.url.f = func(string, string) (model.ODataURL, error) { return ast, nil }
	return m.Mock(u.ctx, snapshotAnfrage(methode, root, ws, set, roh))
}
func snapshotSeite(u *umg, m *mock.Mocker, methode, root, ws, set, roh string, o model.Optionen, erst bool, coverage ...model.CoverageStatus) model.CollectionAntwort {
	u.t.Helper()
	a, e := snapshotRufe(u, m, methode, root, ws, set, roh, o)
	if e != nil || a.Status != 200 {
		u.t.Fatalf("Snapshot %s %s %s: %v", methode, roh, ws, e)
	}
	pagingModusKopf(u.t, a, "snapshot")
	if len(coverage) > 0 && !slices.Equal(a.Header["X-Recorder-Coverage"], []string{string(coverage[0])}) {
		u.t.Errorf("Coverage %v, erwartet %s", a.Header["X-Recorder-Coverage"], coverage[0])
	}
	if b := lies(u.t, a); methode == "HEAD" && len(b) != 0 {
		u.t.Fatalf("HEAD-Body %q", b)
	}
	n := 0
	if erst {
		n = 1
	}
	for _, op := range []string{"Coverage.Get", "Entities.ListSet"} {
		if u.p.anzahl(op) != n {
			u.t.Errorf("Snapshot %s: %s = %d, erwartet %d", roh, op, u.p.anzahl(op), n)
		}
	}
	if u.p.anzahl("Paging.Mit") != 1 || u.p.von("Paging.Mit")[0].ctx != u.ctx {
		u.t.Errorf("Mit-Aufruf %v", u.p.ops())
	}
	if !erst && u.p.anzahl("PagingIDs.PagingID") != 0 {
		u.t.Error("Folgeseite zieht Kennung")
	}
	return u.letzteCollection()
}
func snapshotRoh(u *umg, m *mock.Mocker, methode, root, ws, set, roh string, o model.Optionen) string {
	u.t.Helper()
	c := snapshotSeite(u, m, methode, root, ws, set, roh, o, true)
	q, ok := strings.CutPrefix(c.FolgeLink, "https://recorder.test/basis"+root+"/"+set+"?")
	if !ok {
		u.t.Fatalf("Folgelink %q", c.FolgeLink)
	}
	return q
}

func TestSnapshotFenster(t *testing.T) {
	for _, methode := range []string{"GET", "HEAD"} {
		for _, g := range []int{1, 2, 1000} {
			for _, n := range []int{0, g - 1, g, g + 1, 2*g + 1} {
				t.Run(fmt.Sprintf("%s_%d_%d", methode, g, n), func(t *testing.T) {
					u := snapshotUmg(t, 3)
					m := u.mocker()
					var es []model.EntityState
					for i := n; i >= 1; i-- {
						es = append(es, produkt(i, "B"))
					}
					u.en.setze(setProducts, append(es, produkt(0, "A"))...)
					basis := fmt.Sprintf("sap-x=a%%2Bb&&paging=snapshot&customPageSize=%d&$filter=Id%%20gt%%200&$orderby=Id%%20desc&$select=Name&$inlinecount=allpages&", g)
					o := model.Optionen{Filter: idGroesser("0"), OrderBy: []model.Sortierung{{Name: "Id", Absteigend: true}}, Select: &model.SelectOption{Namen: []string{"Name"}}, Count: model.WahrOption{Gesetzt: true, Wert: true}}
					roh := basis
					for pos := 0; ; pos += g {
						c := snapshotSeite(u, m, methode, dienstRoot, wsID, setProducts, roh, o, pos == 0)
						ende := min(pos+g, n)
						var want []string
						for i := pos; i < ende; i++ {
							want = append(want, strconv.Itoa(n-i))
						}
						if ids(c.Entities) != strings.Join(want, ",") || c.Anzahl != (model.Anzahl{Vorhanden: true, Wert: int64(n)}) || !slices.Equal(c.Auswahl, []string{"Name"}) {
							t.Fatalf("Seite %d: %+v", pos, c)
						}
						for _, e := range c.Entities {
							if namenVon(e) != "Name" || e.Properties[0].Wert.Text != "B" {
								t.Fatalf("Projektion %+v", e)
							}
						}
						wantID := 0
						if pos == 0 && n > g {
							wantID = 1
						}
						if u.p.anzahl("PagingIDs.PagingID") != wantID {
							t.Fatalf("Kennungen %v", u.p.ops())
						}
						if pos > 0 {
							wieder := snapshotSeite(u, m, methode, dienstRoot, wsID, setProducts, roh, o, false)
							if !reflect.DeepEqual(c, wieder) {
								t.Fatalf("Wiederholung %+v != %+v", wieder, c)
							}
						}
						if ende == n {
							if c.FolgeLink != "" {
								t.Fatalf("Letzte Seite %q", c.FolgeLink)
							}
							break
						}
						roh = pagingQuery(t, c.FolgeLink)
						wantQuery := basis + "&$skiptoken=" + snapshotTokenOrakel(dienstID, basis, snapshotKennung(1), strconv.Itoa(ende))
						if roh != wantQuery {
							t.Fatalf("Folge %q, erwartet %q", roh, wantQuery)
						}
						if pos == 0 {
							u.en.setze(setProducts, produkt(10001, "neu"))
							u.co.setze(baselineID, setProducts, model.CoveragePartial)
						}
					}
				})
			}
		}
	}
}

func TestSnapshotBindung(t *testing.T) {
	for _, methode := range []string{"GET", "HEAD"} {
		u := snapshotUmg(t, 1)
		u.ws.setze(model.Workspace{ID: "ws2", ServiceID: dienstID, BaselineSnapshotID: baselineID})
		u.ws.setze(model.Workspace{ID: "ws3", ServiceID: "svc2", BaselineSnapshotID: baselineID})
		u.md.setze(model.Service{ID: "svc2", MetadataBlob: metaRef})
		u.k.Dienste = append(u.k.Dienste, mock.Dienst{ID: "svc2", Root: "/svc2", PageSize: 1, SnapshotBlaettern: true, Codecs: u.c.satz(true, "2.0")})
		u.en.setze("Kunden", produkt(9, "k"), produkt(10, "l"))
		m := u.mocker()
		basis := "paging=snapshot&sap-x=a%23b&&$inlinecount=allpages"
		o := model.Optionen{Count: model.WahrOption{Gesetzt: true, Wert: true}}
		q := snapshotRoh(u, m, methode, dienstRoot, wsID, setProducts, basis, o)
		_, token, _ := strings.Cut(q, "$skiptoken=")
		check := func(root, ws, set, roh string, ort int) {
			t.Helper()
			a, e := snapshotRufe(u, m, methode, root, ws, set, roh, o)
			pagingFehler(t, u, a, e, model.CodeE6005, pagingOrt(ort))
			if u.p.anzahl("PagingIDs.PagingID") != 0 || u.p.anzahl("Paging.Mit") != 1 {
				t.Errorf("Abweisung: %v", u.p.ops())
			}
		}
		check(dienstRoot, "ws2", setProducts, q, 3)
		check(dienstRoot, wsID, "Kunden", q, 3)
		check("/svc2", "ws3", setProducts, q, 3)
		check("/svc2", "ws3", setProducts, basis+"&$skiptoken="+snapshotTokenOrakel("svc2", basis, snapshotKennung(1), "1"), 3)
		check(dienstRoot, wsID, setProducts, basis+"&$skiptoken="+snapshotTokenOrakel("fremd", basis, snapshotKennung(1), "1"), 3)
		check(dienstRoot, wsID, setProducts, basis+"&$skiptoken="+snapshotTokenOrakel(dienstID, "paging=snapshot&sap-x=anderes", snapshotKennung(1), "1"), 3)
		for _, modus := range []string{"offset", "cursor"} {
			fremd := snapshotSignatur([]byte(fmt.Sprintf("%s:%q:%x:%s:1", modus, dienstID, sha256.Sum256([]byte(basis+"&")), snapshotKennung(1))))
			check(dienstRoot, wsID, setProducts, basis+"&$skiptoken="+fremd, 3)
		}
		for _, roh := range []string{strings.Replace(q, "a%23b", "a%23B", 1), strings.Replace(q, "a%23b", "a#b", 1), strings.Replace(q, "&&", "&", 1), strings.Replace(q, "paging=snapshot&sap-x=a%23b", "sap-x=a%23b&paging=snapshot", 1)} {
			check(dienstRoot, wsID, setProducts, roh, 3)
		}
		cases := []string{"A", "Abc", token[:len(token)-1], token + "=", cursorTokenOrakel(dienstID, basis, cursorIntPosition(1))}
		for _, kennung := range []string{"", "pgf-" + strings.Repeat("A", 32), "pgf-" + strings.Repeat("a", 31), "pgf-" + strings.Repeat("a", 33), snapshotKennung(999)} {
			cases = append(cases, snapshotTokenOrakel(dienstID, basis, kennung, "1"))
		}
		for _, pos := range []string{"", "01", "-1", "+1", "1.0", "3", "4", "9223372036854775808"} {
			cases = append(cases, snapshotTokenOrakel(dienstID, basis, snapshotKennung(1), pos))
		}
		raw, e := base64.RawURLEncoding.DecodeString(token)
		if e != nil {
			t.Fatal(e)
		}
		for i := range sha256.Size {
			falsch := slices.Clone(raw)
			falsch[len(falsch)-sha256.Size+i] ^= 1
			cases = append(cases, base64.RawURLEncoding.EncodeToString(falsch))
		}
		for _, bad := range cases {
			check(dienstRoot, wsID, setProducts, basis+"&$skiptoken="+bad, 3)
		}
		for _, pos := range []int{0, 1, 2} {
			c := snapshotSeite(u, m, methode, dienstRoot, wsID, setProducts, basis+"&$skiptoken="+snapshotTokenOrakel(dienstID, basis, snapshotKennung(1), strconv.Itoa(pos)), o, false)
			if ids(c.Entities) != strconv.Itoa(pos+1) {
				t.Fatalf("Position %d: %+v", pos, c)
			}
		}
	}
}

// TestSnapshotBase64Form führt alle letzten Alphabetzeichen bei jeder Rohdaten-Restlänge.
func TestSnapshotBase64Form(t *testing.T) {
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"
	const basis = "paging=snapshot"
	for _, methode := range []string{"GET", "HEAD"} {
		u := snapshotUmg(t, 1)
		var es []model.EntityState
		for i := 1; i <= 101; i++ {
			es = append(es, produkt(i, "B"))
		}
		u.en.setze(setProducts, es...)
		m := u.mocker()
		snapshotRoh(u, m, methode, dienstRoot, wsID, setProducts, basis, model.Optionen{})
		for _, pos := range []int{1, 10, 100} {
			token := snapshotTokenOrakel(dienstID, basis, snapshotKennung(1), strconv.Itoa(pos))
			raw, err := base64.RawURLEncoding.DecodeString(token)
			if err != nil {
				t.Fatal(err)
			}
			gleich := 0
			for _, c := range alphabet {
				alt := token[:len(token)-1] + string(c)
				dec, e := base64.RawURLEncoding.DecodeString(alt)
				if alt == token || e != nil || !slices.Equal(raw, dec) {
					continue
				}
				gleich++
				a, e := snapshotRufe(u, m, methode, dienstRoot, wsID, setProducts, basis+"&$skiptoken="+alt, model.Optionen{})
				pagingFehler(t, u, a, e, model.CodeE6005, "query/2")
			}
			if gleich != []int{0, 15, 3}[len(raw)%3] {
				t.Fatalf("Base64-Rest %d: alternative Formen %d", len(raw)%3, gleich)
			}
			snapshotSeite(u, m, methode, dienstRoot, wsID, setProducts, basis+"&$skiptoken="+token, model.Optionen{}, false)
		}
	}
}

// TestSnapshotChecksumBits führt jedes Prüfsummenbit in beiden Änderungspolaritäten an jeder gültigen Position der Folge.
func TestSnapshotChecksumBits(t *testing.T) {
	for _, methode := range []string{"GET", "HEAD"} {
		u := snapshotUmg(t, 1)
		m := u.mocker()
		var gesehen [3][sha256.Size][8][2]bool
		anzahl := 0
		const gesamt = 3 * sha256.Size * 8 * 2
		for n := 1; n <= 32 && anzahl < gesamt; n++ {
			basis := fmt.Sprintf("paging=snapshot&sap-x=%d", n)
			snapshotRoh(u, m, methode, dienstRoot, wsID, setProducts, basis, model.Optionen{})
			for pos := range 3 {
				token := snapshotTokenOrakel(dienstID, basis, snapshotKennung(n), strconv.Itoa(pos))
				raw, err := base64.RawURLEncoding.DecodeString(token)
				if err != nil {
					t.Fatal(err)
				}
				for i := range sha256.Size {
					for bit := range 8 {
						index := len(raw) - sha256.Size + i
						polaritaet := (raw[index] >> bit) & 1
						if gesehen[pos][i][bit][polaritaet] {
							continue
						}
						gesehen[pos][i][bit][polaritaet] = true
						anzahl++
						falsch := slices.Clone(raw)
						falsch[index] ^= 1 << bit
						a, e := snapshotRufe(u, m, methode, dienstRoot, wsID, setProducts, basis+"&$skiptoken="+base64.RawURLEncoding.EncodeToString(falsch), model.Optionen{})
						pagingFehler(t, u, a, e, model.CodeE6005, "query/3")
						if anzahl%128 == 0 {
							u.journalAbschnitt()
						}
					}
				}
				snapshotSeite(u, m, methode, dienstRoot, wsID, setProducts, basis+"&$skiptoken="+token, model.Optionen{}, false)
			}
		}
		u.journalAbschnitt()
		if anzahl != gesamt {
			t.Fatalf("Prüfsummen-Bitformen %d von %d", anzahl, gesamt)
		}
	}
}

func TestSnapshotTokenNamen(t *testing.T) {
	seg := []string{"", "$filter=Id%20gt%200", "sap-sort=Id", "$select=Name", "sap-x=9", "sap-y=0", "$inlinecount=allpages", "$format=json", "paging=snapshot", "customPageSize=1", "sap-client=00%31", "sap-raute=a#b", "sap-escape=a%23b", "sap-language=DE", "sap-flag", "sap-z=%2b+%2B", "", ""}
	basis := strings.Join(seg, "&")
	namen := pagingTokenNamen()
	if len(namen) != 5184 || len(seg)+1 != 19 {
		t.Fatal("Namens-/Rohstellenklasse")
	}
	o := model.Optionen{Filter: idGroesser("0"), Select: &model.SelectOption{Namen: []string{"Name"}}, Count: model.WahrOption{Gesetzt: true, Wert: true}}
	parallel := make(chan struct{}, 2)
	for _, methode := range []string{"GET", "HEAD"} {
		for pos := 0; pos <= len(seg); pos++ {
			t.Run(fmt.Sprintf("%s_%d", methode, pos), func(t *testing.T) {
				t.Parallel()
				parallel <- struct{}{}
				t.Cleanup(func() { <-parallel })
				u := snapshotUmg(t, 1)
				t.Cleanup(u.journalAbschnitt)
				m := u.mocker()
				snapshotRoh(u, m, methode, dienstRoot, wsID, setProducts, basis, o)
				ordinal := 0
				for _, s := range seg[:pos] {
					if s != "" {
						ordinal++
					}
				}
				pruefeSnapshotNamensorte(t, u, m, methode, seg, pos, ordinal, namen, basis, snapshotKennung(1), o)
			})
		}
	}
}

func pruefeSnapshotNamensorte(t *testing.T, u *umg, m *mock.Mocker, methode string, seg []string, pos, ordinal int, namen []string, basis, kennung string, o model.Optionen) {
	t.Helper()
	vorn, hinten := strings.Join(seg[:pos], "&"), strings.Join(seg[pos:], "&")
	if pos > 0 {
		vorn += "&"
	}
	if pos < len(seg) {
		hinten = "&" + hinten
	}
	erwarteteFolge := basis + "&$skiptoken=" + snapshotTokenOrakel(dienstID, basis, kennung, "2")
	an := snapshotAnfrage(methode, dienstRoot, wsID, setProducts, "")
	wantBody := "Schreiber.SchreibeCollection:PROBE-" + kanarienwert + "|2"
	if methode == "HEAD" {
		wantBody = ""
	}
	for art, wert := range []string{snapshotTokenOrakel(dienstID, basis, kennung, "1"), "A", snapshotTokenOrakel(dienstID, basis, snapshotKennung(999999), "1")} {
		ast := pagingURL(t, model.RessourceMenge, setProducts, basis+"&$skiptoken="+wert, o)
		u.c.url.f = func(string, string) (model.ODataURL, error) { return ast, nil }
		for i, name := range namen {
			an.RawQuery = vorn + name + "=" + wert + hinten
			u.p.leeren()
			a, e := m.Mock(u.ctx, an)
			if art != 0 {
				pagingFehler(t, u, a, e, model.CodeE6005, pagingOrt(ordinal))
			} else {
				if e != nil || a.Status != 200 {
					t.Fatalf("Token %s an %d: %v", name, pos, e)
				}
				pagingModusKopf(t, a, "snapshot")
				c := u.letzteCollection()
				if ids(c.Entities) != "2" || pagingQuery(t, c.FolgeLink) != erwarteteFolge {
					t.Fatalf("Folge %s an %d: %+v", name, pos, c)
				}
				body := lies(t, a)
				if string(body) != wantBody || c.Anzahl != (model.Anzahl{Vorhanden: o.Count.Gesetzt && o.Count.Wert, Wert: 3}) || !slices.Equal(a.Header["X-Recorder-Coverage"], []string{"complete"}) || u.p.von("Schreiber.SchreibeCollection")[0].ctx != u.ctx {
					t.Fatalf("Ausgabe %s an %d: %+v, %q, %v", name, pos, c, body, a.Header)
				}
			}
			for _, op := range []string{"Workspaces.Get", "Metadaten.Get", "Blobs.Open", "MetadatenCodec.ParseMetadata"} {
				if u.p.anzahl(op) != 1 || u.p.von(op)[0].ctx != u.ctx {
					t.Errorf("%s: %v", op, u.p.ops())
				}
			}
			if u.p.anzahl("Coverage.Get") != 0 || u.p.anzahl("Entities.ListSet") != 0 || u.p.anzahl("PagingIDs.PagingID") != 0 || u.p.anzahl("Paging.Mit") != 1 {
				t.Errorf("Folgeseite %s an %d: %v", name, pos, u.p.ops())
			}
			if (i+1)%128 == 0 {
				u.journalAbschnitt()
			}
			if t.Failed() {
				t.Fatalf("Snapshot Tokenform %d, %s an Rohstelle %d/%d", art, name, pos, ordinal)
			}
		}
	}
}

func TestSnapshotTokenOrte(t *testing.T) {
	for _, methode := range []string{"GET", "HEAD"} {
		for n := 2; n <= 65; n++ {
			t.Run(fmt.Sprintf("%s_%d", methode, n), func(t *testing.T) {
				t.Parallel()
				u := snapshotUmg(t, 1)
				t.Cleanup(u.journalAbschnitt)
				m := u.mocker()
				for pos := 0; pos < n; pos++ {
					if n == 65 && pos != 64 {
						continue
					}
					seg := pagingOrtSegmente(n)
					modusPos := 0
					if pos == 0 {
						modusPos = 1
					}
					seg[2*modusPos] = "paging=snapshot"
					basisSeg := slices.Delete(slices.Clone(seg), 2*pos, 2*pos+1)
					basis := strings.Join(basisSeg, "&")
					snapshotRoh(u, m, methode, dienstRoot, wsID, setProducts, basis, model.Optionen{})
					namen := []string{"$skiptoken"}
					if n < 65 {
						namen = append(namen, "%24skiptoken")
					}
					pruefeSnapshotNamensorte(t, u, m, methode, basisSeg, 2*pos, pos, namen, basis, snapshotKennung(u.pagingIDs.n), model.Optionen{})
				}
			})
		}
	}
}

func TestSnapshotFIFO(t *testing.T) {
	for _, methode := range []string{"GET", "HEAD"} {
		u := snapshotUmg(t, 1)
		u.ws.setze(model.Workspace{ID: "ws2", ServiceID: dienstID, BaselineSnapshotID: baselineID})
		u.ws.setze(model.Workspace{ID: "ws3", ServiceID: "svc2", BaselineSnapshotID: baselineID})
		u.md.setze(model.Service{ID: "svc2", MetadataBlob: metaRef})
		u.k.Dienste = append(u.k.Dienste, mock.Dienst{ID: "svc2", Root: "/svc2", PageSize: 1, SnapshotBlaettern: true, Codecs: u.c.satz(true, "2.0")})
		u.en.setze("Kunden", produkt(1, "x"), produkt(2, "y"), produkt(3, "z"))
		m := u.mocker()
		const basis = "paging=snapshot"
		ws := []string{wsID, "ws2"}
		sets := []string{setProducts, "Kunden"}
		fremd := snapshotRoh(u, m, methode, "/svc2", "ws3", setProducts, basis, model.Optionen{})
		var qs []string
		for i := 0; i < 8; i++ {
			qs = append(qs, snapshotRoh(u, m, methode, dienstRoot, ws[i%2], sets[(i/2)%2], basis, model.Optionen{}))
		}
		aufruf := func(i int, ok bool) {
			t.Helper()
			if ok {
				snapshotSeite(u, m, methode, dienstRoot, ws[i%2], sets[(i/2)%2], qs[i], model.Optionen{}, false)
				return
			}
			a, e := snapshotRufe(u, m, methode, dienstRoot, ws[i%2], sets[(i/2)%2], qs[i], model.Optionen{})
			pagingFehler(t, u, a, e, model.CodeE6005, "query/2")
		}
		for _, i := range []int{0, 3, 7} {
			aufruf(i, true)
		}
		for _, n := range []int{0, 1} {
			u.en.setze(setProducts, []model.EntityState{produkt(1, "a")}[:n]...)
			c := snapshotSeite(u, m, methode, dienstRoot, wsID, setProducts, basis, model.Optionen{}, true)
			if c.FolgeLink != "" || u.p.anzahl("PagingIDs.PagingID") != 0 {
				t.Fatal("Einzelseite zieht Folge")
			}
		}
		u.en.setze(setProducts, produkt(1, "a"), produkt(2, "b"))
		u.p.setzeFehler("Entities.ListSet", errors.New("lesen"))
		_, err := snapshotRufe(u, m, methode, dienstRoot, wsID, setProducts, basis, model.Optionen{})
		if f := erwarteFehler(t, "Lesefehler", err, model.CodeE9001); f == nil || f.Code != model.CodeE9001 {
			t.Fatal("Fehler vor Publikation")
		}
		u.p.setzeFehler("Entities.ListSet", nil)
		for i := range qs {
			aufruf(i, true)
		}
		qs = append(qs, snapshotRoh(u, m, methode, dienstRoot, wsID, setProducts, basis, model.Optionen{}))
		aufruf(0, false)
		for i := 1; i < len(qs); i++ {
			aufruf(i, true)
		}
		snapshotSeite(u, m, methode, "/svc2", "ws3", setProducts, fremd, model.Optionen{}, false)
	}
}

func TestSnapshotNew(t *testing.T) {
	for _, aktiv := range []bool{false, true} {
		for _, g := range []int{-1, 0, 1, 1000, 1001} {
			for _, p := range []bool{false, true} {
				for _, ids := range []bool{false, true} {
					u := snapshotUmg(t, g)
					u.k.Dienste[0].SnapshotBlaettern = aktiv
					if !p {
						u.k.Paging = nil
					}
					if !ids {
						u.k.PagingIDs = nil
					}
					m, e := mock.New(u.k)
					want := g >= 0 && g <= 1000 && (!aktiv || g > 0 && p && ids)
					if (m != nil) != want || (e == nil) != want || !want && !errors.Is(e, model.ErrUngueltig) || len(u.p.ops()) != 0 {
						t.Fatalf("Konfig %t/%d/%t/%t: %v", aktiv, g, p, ids, e)
					}
				}
			}
		}
	}
}

// TestSnapshotNewDienstposition führt alle Fähigkeitsmasken bis sechs Dienste und jede Einzelposition bis 64 Dienste.
func TestSnapshotNewDienstposition(t *testing.T) {
	for n := 1; n <= 64; n++ {
		u := snapshotUmg(t, 1)
		konfig, d := u.k, u.k.Dienste[0]
		var masken []uint64
		if n <= 6 {
			for maske := range 1 << n {
				masken = append(masken, uint64(maske))
			}
		} else {
			masken = []uint64{0, ^uint64(0) >> (64 - n)}
			for i := range n {
				masken = append(masken, uint64(1)<<i)
			}
		}
		for _, maske := range masken {
			for ports := range 4 {
				k := konfig
				k.Dienste = make([]mock.Dienst, n)
				for i := range n {
					d.ID, d.Root = fmt.Sprintf("dienst-%d", i), fmt.Sprintf("/r%d", i)
					d.SnapshotBlaettern = maske&(uint64(1)<<i) != 0
					k.Dienste[i] = d
				}
				if ports&1 == 0 {
					k.Paging = nil
				}
				if ports&2 == 0 {
					k.PagingIDs = nil
				}
				m, e := mock.New(k)
				want := maske == 0 || ports == 3
				if (m != nil) != want || (e == nil) != want || !want && !errors.Is(e, model.ErrUngueltig) || len(u.p.ops()) != 0 {
					t.Fatalf("Dienstzahl %d Maske %b Ports %b: %v", n, maske, ports, e)
				}
			}
		}
	}
}

// TestSnapshotNewDienstGroessen kreuzt jede Dienstposition mit beiden Fähigkeitszuständen, den Seitengrößengrenzen und allen Pflichtportformen.
func TestSnapshotNewDienstGroessen(t *testing.T) {
	for n := 1; n <= 64; n++ {
		u := snapshotUmg(t, 1)
		konfig, d := u.k, u.k.Dienste[0]
		konfig.Dienste = make([]mock.Dienst, n)
		for _, andereAktiv := range []bool{false, true} {
			for i := range n {
				d.ID, d.Root = fmt.Sprintf("dienst-%d", i), fmt.Sprintf("/r%d", i)
				d.SnapshotBlaettern = andereAktiv
				konfig.Dienste[i] = d
			}
			for pos := range n {
				vorher := konfig.Dienste[pos]
				for _, g := range []int{-1, 0, 1, 1000, 1001} {
					for _, aktiv := range []bool{false, true} {
						konfig.Dienste[pos].PageSize = g
						konfig.Dienste[pos].SnapshotBlaettern = aktiv
						for ports := range 4 {
							k := konfig
							if ports&1 == 0 {
								k.Paging = nil
							}
							if ports&2 == 0 {
								k.PagingIDs = nil
							}
							m, e := mock.New(k)
							pflicht := aktiv || andereAktiv && n > 1
							want := g >= 0 && g <= 1000 && (!aktiv || g > 0) && (!pflicht || ports == 3)
							if (m != nil) != want || (e == nil) != want || !want && !errors.Is(e, model.ErrUngueltig) || len(u.p.ops()) != 0 {
								t.Fatalf("Dienstzahl %d Position %d G %d aktiv %t andere %t Ports %b: %v", n, pos, g, aktiv, andereAktiv, ports, e)
							}
						}
					}
				}
				konfig.Dienste[pos] = vorher
			}
		}
	}
}

func TestSnapshotPortstellen(t *testing.T) {
	// Inaktive Wege führen S29/S30 auch dann nicht, wenn die Ports gebunden sind.
	for _, aktiv := range []bool{false, true} {
		for _, methode := range []string{"GET", "HEAD", "POST", "PATCH", "PUT", "DELETE", "OPTIONS"} {
			for _, art := range model.AlleRessourcenArten() {
				for _, modus := range []string{"", "offset", "cursor", "snapshot"} {
					u := snapshotUmg(t, 1)
					u.k.Dienste[0].SnapshotBlaettern = aktiv
					m := u.mocker()
					roh := ""
					if modus != "" {
						roh = "paging=" + modus
					}
					a, e := pagingRufe(u, m, methode, roh, pagingURL(t, art, setProducts, roh, model.Optionen{}))
					if e == nil {
						lies(t, a)
					}
					want := 0
					if aktiv && art == model.RessourceMenge && modus == "snapshot" && (methode == "GET" || methode == "HEAD") {
						want = 1
					}
					if u.p.anzahl("Paging.Mit") != want || u.p.anzahl("PagingIDs.PagingID") != want {
						t.Errorf("S29/S30 %t %s %v %s: %v", aktiv, methode, art, roh, u.p.ops())
					}
					if want == 1 {
						e := u.paging.Ereignisse()
						if len(e) == 0 || e[0].Phase != supporttest.PagingAufruf || e[0].Ctx() != u.ctx || e[0].Callback() == nil {
							t.Errorf("S29 Callbackargument %v", e)
						}
					}
				}
			}
		}
	}
	for _, methode := range []string{"GET", "HEAD"} {
		for _, folge := range []bool{false, true} {
			ops := []string{"URL.ParseURL", "Paging.Mit", "Workspaces.Get", "Metadaten.Get", "Blobs.Open", "MetadatenCodec.ParseMetadata"}
			if !folge {
				ops = append(ops, "Coverage.Get", "Entities.ListSet", "PagingIDs.PagingID")
			}
			ops = append(ops, "Schreiber.SchreibeCollection")
			fehler := []error{outbound.ErrNichtGefunden, outbound.ErrBereitsVorhanden, outbound.ErrBeschaedigt, outbound.ErrBlobFehlt, model.ErrUngueltig, errors.New("roh " + kanarienwert)}
			e30, e90, e71, e77, e55 := model.CodeE3001, model.CodeE9001, model.CodeE7001, model.CodeE7007, model.CodeE5005
			for i, op := range ops {
				if op == "PagingIDs.PagingID" {
					continue
				}
				soll := []model.Code{e90, e90, e30, e30, e90, e90}
				switch op {
				case "Workspaces.Get", "Entities.ListSet":
					soll = []model.Code{e71, e77, e30, e30, e90, e90}
				case "Metadaten.Get":
					soll = []model.Code{e55, e90, e30, e30, e90, e90}
				}
				pruefe := func(portfehler error, code model.Code, kontext, weiter bool) {
					t.Helper()
					u := snapshotUmg(t, 1)
					m := u.mocker()
					roh := "paging=snapshot"
					if folge {
						roh = snapshotRoh(u, m, methode, dienstRoot, wsID, setProducts, roh, model.Optionen{})
					}
					u.p.setzeFehler(op, portfehler)
					a, err := snapshotRufe(u, m, methode, dienstRoot, wsID, setProducts, roh, model.Optionen{})
					want := ops[:i+1]
					if weiter {
						want = ops
						if err != nil || a.Status != 200 {
							t.Fatalf("Coverage ohne Eintrag: %v", err)
						}
						lies(t, a)
					} else if kontext {
						if err != portfehler {
							t.Errorf("%s Kontextfehler %v, erwartet identisch %v", op, err, portfehler)
						}
					} else {
						if f := erwarteFehler(t, op, err, code); f != nil && !errors.Is(f, portfehler) {
							t.Errorf("%s Ursache %v", op, err)
						}
					}
					if !slices.Equal(u.p.ops(), want) {
						t.Errorf("%s: %v statt %v", op, u.p.ops(), want)
					}
					for _, p := range want {
						for _, ev := range u.p.von(p) {
							if p == "URL.ParseURL" || p == "PagingIDs.PagingID" {
								if ev.ctx != nil {
									t.Errorf("%s ctx gesetzt", p)
								}
							} else if ev.ctx != u.ctx {
								t.Errorf("%s ctx an %s verändert", op, p)
							}
						}
					}
					for _, strom := range u.bl.strome() {
						if strom.geschlossen() != 1 {
							t.Errorf("%s: Stromschluss %d", op, strom.geschlossen())
						}
					}
				}
				for j, e := range fehler {
					for _, verpackt := range []bool{false, true} {
						f := e
						if verpackt {
							f = fmt.Errorf("port: %w", e)
						}
						pruefe(f, soll[j], false, op == "Coverage.Get" && j == 0)
					}
				}
				for _, f := range kontextFormen(outbound.ErrNichtGefunden) {
					pruefe(f.err, 0, true, false)
				}
				if op == "MetadatenCodec.ParseMetadata" {
					pruefe(model.ErrMetadatenUngueltig, model.CodeE6004, false, false)
				}
			}
		}
	}
}

// snapshotErwerbsfehler führt alle benannten Tabellensentinel sowie einen Fremdfehler, einfache Kontextfehler und deren Paare.
func snapshotErwerbsfehler(t *testing.T) []error {
	t.Helper()
	tabelle := map[string]error{
		"ErrBlobFehlt": outbound.ErrBlobFehlt, "ErrBlobBeschaedigt": outbound.ErrBlobBeschaedigt, "ErrBeschaedigt": outbound.ErrBeschaedigt,
		"ErrPfad": outbound.ErrPfad, "ErrZuGross": outbound.ErrZuGross, "ErrUpstreamNichtErreichbar": outbound.ErrUpstreamNichtErreichbar,
		"ErrUpstreamZeit": outbound.ErrUpstreamZeit, "ErrFremderService": outbound.ErrFremderService, "ErrDienstUnbekannt": outbound.ErrDienstUnbekannt,
		"ErrFalscheArt": outbound.ErrFalscheArt, "ErrReferenziert": outbound.ErrReferenziert, "ErrSessionGeschlossen": outbound.ErrSessionGeschlossen,
		"ErrUngueltigerUebergang": outbound.ErrUngueltigerUebergang, "ErrNichtGefunden": outbound.ErrNichtGefunden, "ErrBereitsVorhanden": outbound.ErrBereitsVorhanden,
		"ErrUngueltig": model.ErrUngueltig, "ErrMetadatenUngueltig": model.ErrMetadatenUngueltig, "ErrDatenUngueltig": model.ErrDatenUngueltig,
		"ErrURLUngueltig": model.ErrURLUngueltig, "ErrURLNichtUnterstuetzt": model.ErrURLNichtUnterstuetzt, "ErrFilterNichtBeobachtet": model.ErrFilterNichtBeobachtet,
		"ErrKompatibilitaet": model.ErrKompatibilitaet, "ErrEingabeUngueltig": model.ErrEingabeUngueltig, "ErrEingabeNichtUnterstuetzt": model.ErrEingabeNichtUnterstuetzt,
		"ErrBatchUngueltig": model.ErrBatchUngueltig, "ErrBatchNichtUnterstuetzt": model.ErrBatchNichtUnterstuetzt, "ErrUngueltigeSequenz": outbound.ErrUngueltigeSequenz,
		"ErrAbgeschlossen": outbound.ErrAbgeschlossen, "ErrRevisionVeraltet": outbound.ErrRevisionVeraltet,
	}
	namen := outbound.EintraegeAbbildung()
	if len(namen) != len(tabelle) {
		t.Fatalf("Tabellenmenge %d gegen %d", len(namen), len(tabelle))
	}
	var sentinel []error
	for _, name := range namen {
		fe, ok := tabelle[name]
		if !ok {
			t.Fatalf("Tabellenfehler %s fehlt", name)
		}
		sentinel = append(sentinel, fe)
	}
	sentinel = append(sentinel, errors.New("roh "+kanarienwert))
	kontexte := []error{context.Canceled, context.DeadlineExceeded}
	var fehler []error
	for _, fe := range append(slices.Clone(sentinel), kontexte...) {
		fehler = append(fehler, fe, fmt.Errorf("Port: %w", fe))
	}
	for _, fe := range sentinel {
		for _, ctxfe := range kontexte {
			for _, paar := range [][2]error{{ctxfe, fe}, {fe, ctxfe}} {
				for maske := range 8 {
					a, b := paar[0], paar[1]
					if maske&1 != 0 {
						a = fmt.Errorf("Links: %w", a)
					}
					if maske&2 != 0 {
						b = fmt.Errorf("Rechts: %w", b)
					}
					e := errors.Join(a, b)
					if maske&4 != 0 {
						e = fmt.Errorf("Port: %w", e)
					}
					fehler = append(fehler, e)
				}
			}
		}
	}
	return fehler
}

// TestSnapshotS29Fehlerklasse führt die volle Einzel- und Kontextpaar-Klasse am tatsächlichen Erwerb je Erst-/Folgeseite.
func TestSnapshotS29Fehlerklasse(t *testing.T) {
	fehler := snapshotErwerbsfehler(t)
	for _, methode := range []string{"GET", "HEAD"} {
		for _, folge := range []bool{false, true} {
			u := snapshotUmg(t, 1)
			m := u.mocker()
			roh := "paging=snapshot"
			if folge {
				roh = snapshotRoh(u, m, methode, dienstRoot, wsID, setProducts, roh, model.Optionen{})
			}
			for i, fe := range fehler {
				u.paging.LeereEreignisse()
				u.p.setzeFehler("Paging.Mit", fe)
				a, e := snapshotRufe(u, m, methode, dienstRoot, wsID, setProducts, roh, model.Optionen{})
				if errors.Is(fe, context.Canceled) || errors.Is(fe, context.DeadlineExceeded) {
					if e != fe {
						t.Errorf("S29 %s Folge %t Fall %d: %v erwartet identisch %v", methode, folge, i, e, fe)
					}
				} else {
					code, ok := outbound.Abbilden(fe, outbound.GegenstandSonstiges)
					if !ok {
						t.Fatal(fe)
					}
					if f := erwarteFehler(t, fmt.Sprintf("S29 %s Folge %t Fall %d", methode, folge, i), e, code); f != nil && !errors.Is(f, fe) {
						t.Errorf("S29 Ursache %v, erwartet %v", e, fe)
					}
				}
				if !reflect.DeepEqual(a, inbound.Antwort{}) || !slices.Equal(u.p.ops(), []string{"URL.ParseURL", "Paging.Mit"}) || u.p.von("Paging.Mit")[0].ctx != u.ctx {
					t.Errorf("S29 Fall %d Rückweg %+v, Ports %v", i, a, u.p.ops())
				}
				journal := u.paging.Ereignisse()
				if len(journal) != 1 || journal[0].Phase != supporttest.PagingAufruf || journal[0].Ctx() != u.ctx || journal[0].Callback() == nil {
					t.Errorf("S29 Fall %d Callback-/Erwerbsgrenze %v", i, journal)
				}
			}
			u.p.setzeFehler("Paging.Mit", nil)
			snapshotSeite(u, m, methode, dienstRoot, wsID, setProducts, roh, model.Optionen{}, !folge)
		}
	}
}

func TestSnapshotPortArgumente(t *testing.T) {
	for _, methode := range []string{"GET", "HEAD"} {
		u := snapshotUmg(t, 1)
		u.ws.ersatz = func(string) (model.Workspace, error) {
			return model.Workspace{ID: wsID, ServiceID: dienstID, BaselineSnapshotID: baselineID}, nil
		}
		u.md.setze(model.Service{ID: "fremd", MetadataBlob: metaRef})
		u.bl.setzeInhalt("fremd", metaInhalt())
		u.co.setze("fremd", setProducts, model.CoverageComplete)
		u.en.setze("fremd", produkt(1, "z"), produkt(2, "z"), produkt(3, "z"))
		m := u.mocker()
		q := "paging=snapshot&$select=Name&$inlinecount=allpages"
		o := model.Optionen{Select: &model.SelectOption{Namen: []string{"Name"}}, Count: model.WahrOption{Gesetzt: true, Wert: true}}
		for i, id := range []string{"1", "2", "3"} {
			ast := pagingURL(t, model.RessourceMenge, setProducts, q, o)
			u.p.leeren()
			u.c.url.f = func(string, string) (model.ODataURL, error) { return ast, nil }
			an := snapshotAnfrage(methode, dienstRoot, wsID, setProducts, q)
			an.Header["Accept"] = []string{"application/json", "application/json;odata=verbose"}
			a, e := m.Mock(u.ctx, an)
			if e != nil || a.Status != 200 {
				t.Fatalf("Portargumente %q: %v", q, e)
			}
			for _, soll := range []struct {
				op   string
				args []any
			}{{"URL.ParseURL", []any{"/Products", q}}, {"Workspaces.Get", []any{wsID}}, {"Metadaten.Get", []any{dienstID}}, {"Blobs.Open", []any{metaRef}}, {"Coverage.Get", []any{baselineID, setProducts}}, {"Entities.ListSet", []any{wsID, setProducts}}} {
				ev := u.p.von(soll.op)
				if i > 0 && (soll.op == "Coverage.Get" || soll.op == "Entities.ListSet") {
					if len(ev) != 0 {
						t.Errorf("Folgeseite rief %s", soll.op)
					}
					continue
				}
				if len(ev) != 1 || !reflect.DeepEqual(ev[0].args, soll.args) || soll.op != "URL.ParseURL" && ev[0].ctx != u.ctx {
					t.Errorf("%s %q: %v statt %v", soll.op, q, ev, soll.args)
				}
			}
			stroeme := u.bl.strome()
			parse := u.p.von("MetadatenCodec.ParseMetadata")
			if len(parse) != 1 || parse[0].ctx != u.ctx || !reflect.DeepEqual(parse[0].args, []any{stroeme[len(stroeme)-1], u.k.MaxBytes}) || stroeme[len(stroeme)-1].geschlossen() != 1 {
				t.Errorf("Modell-Leseport %q: %v", q, parse)
			}
			c := u.letzteCollection()
			ev := u.p.von("Schreiber.SchreibeCollection")
			if ev[0].ctx != u.ctx || ev[0].args[0] == nil || !reflect.DeepEqual(ev[0].args[1], u.c.mc.modell) || c.Wurzel != "https://recorder.test/basis/svc" || c.Set != setProducts || ids(c.Entities) != id || c.Anzahl != (model.Anzahl{Vorhanden: true, Wert: 3}) || !slices.Equal(c.Auswahl, []string{"Name"}) || !slices.Equal(c.Accept, an.Header["Accept"]) {
				t.Errorf("Schreiberargumente %q: %+v", q, c)
			}
			if id != "3" {
				q = pagingQuery(t, c.FolgeLink)
			} else if c.FolgeLink != "" {
				t.Error("Letzte Seite mit Link")
			}
			lies(t, a)
		}
	}
}

func TestSnapshotRang(t *testing.T) {
	for _, methode := range []string{"GET", "HEAD"} {
		for _, fall := range []struct {
			op   string
			e    error
			code model.Code
		}{{"Workspaces.Get", outbound.ErrNichtGefunden, model.CodeE7001}, {"Metadaten.Get", errors.New("Dienst"), model.CodeE9001}, {"Blobs.Open", errors.New("Blob"), model.CodeE9001}, {"MetadatenCodec.ParseMetadata", errors.New("Modell"), model.CodeE9001}} {
			u := snapshotUmg(t, 1)
			m := u.mocker()
			u.p.setzeFehler(fall.op, fall.e)
			a, e := snapshotRufe(u, m, methode, dienstRoot, wsID, setProducts, "paging=snapshot&$skiptoken=A", model.Optionen{})
			pagingFehler(t, u, a, e, fall.code, "")
		}
		u := snapshotUmg(t, 1)
		m := u.mocker()
		a, e := snapshotRufe(u, m, methode, dienstRoot, wsID, "Fehlt", "paging=snapshot&$skiptoken=A", model.Optionen{})
		pagingFehler(t, u, a, e, model.CodeE6008, "")
		u.p.setzeFehler("Coverage.Get", errors.New("Cover"))
		u.p.setzeFehler("Entities.ListSet", errors.New("Bestand"))
		a, e = snapshotRufe(u, m, methode, dienstRoot, wsID, setProducts, "paging=snapshot&$skiptoken=A", model.Optionen{})
		pagingFehler(t, u, a, e, model.CodeE6005, "query/2")
	}
}

func snapshotPositionsfehler(n int) []string {
	maxInt := uint64(^uint(0) >> 1)
	fehler := []string{"", "-0", "-1", strconv.FormatInt(-int64(maxInt)-1, 10), "+1", "01", "1.0", "1e1", "1 ",
		strconv.Itoa(n), strconv.Itoa(n + 1), strconv.FormatUint(maxInt-1, 10), strconv.FormatUint(maxInt, 10), strconv.FormatUint(maxInt+1, 10), strings.Repeat("9", 32)}
	// Das ganze Bytealphabet der einstelligen Position, getrennt von den Grenzen der Dezimallängen.
	for b := range 256 {
		if b >= '0' && b < '0'+n {
			continue
		}
		fehler = append(fehler, string([]byte{byte(b)}))
	}
	for stelle := 2; stelle <= len(strconv.FormatUint(maxInt, 10))+1; stelle++ {
		fehler = append(fehler, "1"+strings.Repeat("0", stelle-1), strings.Repeat("9", stelle))
	}
	slices.Sort(fehler)
	return slices.Compact(fehler)
}

// TestSnapshotRangFolge führt Bindungs- und Positionsfehler gegen vorgelagerte Portfehler und strikte Coverage.
func TestSnapshotRangFolge(t *testing.T) {
	const basis = "paging=snapshot"
	for _, methode := range []string{"GET", "HEAD"} {
		u := snapshotUmg(t, 1)
		u.k.StrictCoverage = true
		u.ws.setze(model.Workspace{ID: "ws2", ServiceID: dienstID, BaselineSnapshotID: baselineID})
		u.co.setze(baselineID, "Kunden", model.CoverageComplete)
		u.en.setze("Kunden", produkt(7, "a"), produkt(8, "b"))
		m := u.mocker()
		alt := snapshotRoh(u, m, methode, dienstRoot, wsID, setProducts, basis, model.Optionen{})
		var gehalten string
		for range 8 {
			gehalten = snapshotRoh(u, m, methode, dienstRoot, wsID, setProducts, basis, model.Optionen{})
		}
		type rangfall struct{ ws, set, roh string }
		faelle := []rangfall{
			{wsID, setProducts, basis + "&$skiptoken=" + snapshotTokenOrakel(dienstID, basis, snapshotKennung(999), "1")},
			{wsID, setProducts, alt}, {"ws2", setProducts, gehalten}, {wsID, "Kunden", gehalten},
		}
		for _, position := range snapshotPositionsfehler(3) {
			faelle = append(faelle, rangfall{wsID, setProducts, basis + "&$skiptoken=" + snapshotTokenOrakel(dienstID, basis, snapshotKennung(9), position)})
		}
		for _, fall := range faelle {
			for _, station := range []struct {
				op     string
				fehler error
				code   model.Code
			}{
				{"Workspaces.Get", outbound.ErrNichtGefunden, model.CodeE7001},
				{"Metadaten.Get", errors.New("Dienst"), model.CodeE9001},
				{"Blobs.Open", errors.New("Blob"), model.CodeE9001},
				{"MetadatenCodec.ParseMetadata", errors.New("Modell"), model.CodeE9001},
			} {
				u.p.setzeFehler(station.op, station.fehler)
				a, e := snapshotRufe(u, m, methode, dienstRoot, fall.ws, fall.set, fall.roh, model.Optionen{})
				pagingFehler(t, u, a, e, station.code, "")
				ops := u.p.ops()
				if !errors.Is(e, station.fehler) || len(ops) == 0 || ops[len(ops)-1] != station.op {
					t.Errorf("Vorgelagerter Port %s: Ursache %v, Ports %v", station.op, e, ops)
				}
				u.p.setzeFehler(station.op, nil)
			}
			for _, coverage := range []model.CoverageStatus{model.CoveragePartial, model.CoverageUnknown} {
				u.co.setze(baselineID, fall.set, coverage)
				a, e := snapshotRufe(u, m, methode, dienstRoot, fall.ws, fall.set, fall.roh, model.Optionen{})
				pagingFehler(t, u, a, e, model.CodeE6005, "query/2")
			}
			u.co.setze(baselineID, fall.set, model.CoverageComplete)
		}
		for _, coverage := range []model.CoverageStatus{model.CoveragePartial, model.CoverageUnknown} {
			u.co.setze(baselineID, setProducts, coverage)
			for pos := range 3 {
				roh := basis + "&$skiptoken=" + snapshotTokenOrakel(dienstID, basis, snapshotKennung(9), strconv.Itoa(pos))
				c := snapshotSeite(u, m, methode, dienstRoot, wsID, setProducts, roh, model.Optionen{}, false)
				if ids(c.Entities) != strconv.Itoa(pos+1) {
					t.Fatalf("Passende gehaltene Position %d: %+v", pos, c)
				}
			}
		}
	}
}

// TestSnapshotSetRang prüft die Setentscheidung bei gehaltenen und allen semantisch abgewiesenen Tokenklassen.
func TestSnapshotSetRang(t *testing.T) {
	const basis = "paging=snapshot"
	for _, methode := range []string{"GET", "HEAD"} {
		u := snapshotUmg(t, 1)
		u.c.mc.bericht.Funktionsimporte = []string{"NurImport"}
		m := u.mocker()
		alt := snapshotRoh(u, m, methode, dienstRoot, wsID, setProducts, basis, model.Optionen{})
		var gehalten string
		for range 8 {
			gehalten = snapshotRoh(u, m, methode, dienstRoot, wsID, setProducts, basis, model.Optionen{})
		}
		tokens := []string{"A", "Abc", snapshotTokenOrakel(dienstID, basis, snapshotKennung(999), "1"), snapshotTokenOrakel("fremd", basis, snapshotKennung(9), "1"), snapshotTokenOrakel(dienstID, "paging=snapshot&sap-x=fremd", snapshotKennung(9), "1"), cursorTokenOrakel(dienstID, basis, cursorIntPosition(1)), snapshotTokenOrakel(dienstID, basis, "fremd", "1")}
		_, altToken, _ := strings.Cut(alt, "$skiptoken=")
		tokens = append(tokens, altToken)
		for _, position := range append([]string{"0", "1", "2"}, snapshotPositionsfehler(3)...) {
			tokens = append(tokens, snapshotTokenOrakel(dienstID, basis, snapshotKennung(9), position))
		}
		_, token, _ := strings.Cut(gehalten, "$skiptoken=")
		daten, err := base64.RawURLEncoding.DecodeString(token)
		if err != nil {
			t.Fatal(err)
		}
		daten[len(daten)-1] ^= 1
		tokens = append(tokens, base64.RawURLEncoding.EncodeToString(daten))
		for _, token := range tokens {
			for _, fall := range []struct {
				set  string
				code model.Code
			}{{"Fehlt", model.CodeE6008}, {"products", model.CodeE6008}, {"NurImport", model.CodeE6001}, {"nurimport", model.CodeE6008}, {"Waise", model.CodeE9001}} {
				a, e := snapshotRufe(u, m, methode, dienstRoot, wsID, fall.set, basis+"&$skiptoken="+token, model.Optionen{})
				pagingFehler(t, u, a, e, fall.code, "")
			}
		}
		snapshotSeite(u, m, methode, dienstRoot, wsID, setProducts, gehalten, model.Optionen{}, false)
	}
}

func TestSnapshotKennungUndPublikation(t *testing.T) {
	// Jede Probe startet mit vollem FIFO; ein Fehler darf darin weder belegen noch verdrängen.
	falscheIDs := []string{"", "abc", "pgf-" + strings.Repeat("a", 31), "pgf-" + strings.Repeat("a", 33), snapshotKennung(1)}
	for pos := 0; pos < 36; pos++ {
		for _, zeichen := range []byte{'X', '/', 0, 255} {
			b := []byte(snapshotKennung(9))
			b[pos] = zeichen
			falscheIDs = append(falscheIDs, string(b))
		}
		b := []byte("pgf-" + strings.Repeat("a", 32))
		b[pos] = 'A'
		falscheIDs = append(falscheIDs, string(b))
	}
	type fall struct {
		name, id     string
		err          error
		dar, abbruch bool
	}
	var faelle []fall
	for i, id := range falscheIDs {
		faelle = append(faelle, fall{name: fmt.Sprintf("Kennung_%d", i), id: id})
	}
	for _, e := range []error{errors.New("Schreiber"), context.Canceled, context.DeadlineExceeded, model.ErrUngueltig} {
		faelle = append(faelle, fall{name: e.Error(), id: snapshotKennung(9), err: e})
	}
	faelle = append(faelle, fall{name: "Darstellung", id: snapshotKennung(9), dar: true}, fall{name: "Kontext_nach_Schreiber", id: snapshotKennung(9), abbruch: true})
	for _, methode := range []string{"GET", "HEAD"} {
		for _, f := range faelle {
			t.Run(methode+"_"+f.name, func(t *testing.T) {
				u := snapshotUmg(t, 1)
				u.pagingIDs.folge = make([]string, 9)
				for i := 0; i < 8; i++ {
					u.pagingIDs.folge[i] = snapshotKennung(i + 1)
				}
				u.pagingIDs.folge[8] = f.id
				m := u.mocker()
				var qs []string
				for i := 0; i < 8; i++ {
					qs = append(qs, snapshotRoh(u, m, methode, dienstRoot, wsID, setProducts, "paging=snapshot", model.Optionen{}))
				}
				ctx, cancel := context.WithCancel(u.ctx)
				defer cancel()
				u.ctx = ctx
				if f.err != nil {
					u.p.setzeFehler("Schreiber.SchreibeCollection", f.err)
				}
				if f.dar {
					u.c.sch.kopfe = map[string]model.Darstellung{"Schreiber.SchreibeCollection": {}}
				}
				if f.abbruch {
					u.p.haken = func(op string) {
						if op == "Schreiber.SchreibeCollection" {
							cancel()
						}
					}
				}
				a, e := snapshotRufe(u, m, methode, dienstRoot, wsID, setProducts, "paging=snapshot", model.Optionen{})
				if e == nil || !reflect.DeepEqual(a, inbound.Antwort{}) || u.p.anzahl("PagingIDs.PagingID") != 1 {
					t.Fatalf("Fehlende Ablehnung/ID: %+v %v %v", a, e, u.p.ops())
				}
				schreibe := f.err != nil || f.dar || f.abbruch
				if !schreibe {
					fe := erwarteFehler(t, "Kennung", e, model.CodeE9001)
					if fe == nil || !errors.Is(e, model.ErrUngueltig) {
						t.Errorf("Kennungsfehler %v", e)
					}
				} else if f.abbruch || errors.Is(f.err, context.Canceled) || errors.Is(f.err, context.DeadlineExceeded) {
					if !errors.Is(e, context.Canceled) && !errors.Is(e, context.DeadlineExceeded) {
						t.Errorf("Kontextfehler %v", e)
					}
				} else {
					if fe := erwarteFehler(t, "Darstellung", e, model.CodeE9001); fe == nil || fe.Code != model.CodeE9001 {
						t.Fatalf("Darstellungsfehler %v", e)
					}
				}
				if (u.p.anzahl("Schreiber.SchreibeCollection") == 1) != schreibe {
					t.Errorf("Schreiber nach %s: %v", f.name, u.p.ops())
				}
				if schreibe && slices.Index(u.p.ops(), "PagingIDs.PagingID") >= slices.Index(u.p.ops(), "Schreiber.SchreibeCollection") {
					t.Errorf("Kennungsrang %v", u.p.ops())
				}
				u.p.haken = nil
				u.c.sch.kopfe = nil
				u.p.setzeFehler("Schreiber.SchreibeCollection", nil)
				u.ctx = context.Background()
				for _, q := range qs {
					snapshotSeite(u, m, methode, dienstRoot, wsID, setProducts, q, model.Optionen{}, false)
				}
				if f.id == snapshotKennung(9) {
					a, e = snapshotRufe(u, m, methode, dienstRoot, wsID, setProducts, "paging=snapshot&$skiptoken="+snapshotTokenOrakel(dienstID, "paging=snapshot", f.id, "1"), model.Optionen{})
					pagingFehler(t, u, a, e, model.CodeE6005, "query/2")
				}
				q := snapshotRoh(u, m, methode, dienstRoot, wsID, setProducts, "paging=snapshot", model.Optionen{})
				snapshotSeite(u, m, methode, dienstRoot, wsID, setProducts, q, model.Optionen{}, false)
				a, e = snapshotRufe(u, m, methode, dienstRoot, wsID, setProducts, qs[0], model.Optionen{})
				pagingFehler(t, u, a, e, model.CodeE6005, "query/2")
			})
		}
	}
}

type snapshotEndkontext struct {
	basis     func() context.Context
	endfehler error
}

func (c *snapshotEndkontext) Deadline() (time.Time, bool) { return c.basis().Deadline() }
func (c *snapshotEndkontext) Done() <-chan struct{}       { return c.basis().Done() }
func (c *snapshotEndkontext) Value(key any) any           { return c.basis().Value(key) }
func (c *snapshotEndkontext) Err() error {
	if c.basis().Err() != nil {
		return c.endfehler
	}
	return nil
}

// TestSnapshotNachPublikation beendet den Kontext an jeder beobachtbaren Station nach der bestätigten Veröffentlichung.
func TestSnapshotNachPublikation(t *testing.T) {
	const basis = "paging=snapshot"
	for _, methode := range []string{"GET", "HEAD"} {
		for _, phase := range []string{"Nach", supporttest.PagingRueckkehr, supporttest.PagingFreigabe} {
			for _, endfehler := range []error{context.Canceled, context.DeadlineExceeded} {
				u := snapshotUmg(t, 1)
				m := u.mocker()
				var qs []string
				for range 8 {
					qs = append(qs, snapshotRoh(u, m, methode, dienstRoot, wsID, setProducts, basis, model.Optionen{}))
				}
				basisctx, cancel := context.WithCancel(u.ctx)
				ctx := &snapshotEndkontext{basis: func() context.Context { return basisctx }, endfehler: endfehler}
				u.ctx = ctx
				publiziert := false
				u.paging.Nach = func(c context.Context, p *model.PagingFolgen) {
					bindung := model.PagingBindung{DienstID: dienstID, WorkspaceID: wsID, Set: setProducts, Fingerabdruck: sha256.Sum256([]byte(basis + "&"))}
					_, ok, e := p.NehmeAn(bindung, snapshotKennung(9), 1, 1)
					if c != ctx {
						return
					}
					if e != nil || !ok {
						t.Errorf("Bestätigung vor Freigabe: %t %v", ok, e)
					}
					publiziert = ok
					if phase == "Nach" {
						cancel()
					}
				}
				u.paging.Station = func(c context.Context, station string) {
					if c == ctx && phase == station {
						cancel()
					}
				}
				a, e := snapshotRufe(u, m, methode, dienstRoot, wsID, setProducts, basis, model.Optionen{})
				if e != nil || a.Status != 200 || !publiziert || ctx.Err() != endfehler {
					t.Errorf("Bestätigung %s: %v, publiziert %t, Kontext %v", phase, e, publiziert, ctx.Err())
				} else {
					lies(t, a)
				}
				q := basis + "&$skiptoken=" + snapshotTokenOrakel(dienstID, basis, snapshotKennung(9), "1")
				cancel()
				u.paging.Nach, u.paging.Station = nil, nil
				u.ctx = context.Background()
				for _, roh := range append(qs[1:], q) {
					snapshotSeite(u, m, methode, dienstRoot, wsID, setProducts, roh, model.Optionen{}, false)
				}
				a, e = snapshotRufe(u, m, methode, dienstRoot, wsID, setProducts, qs[0], model.Optionen{})
				pagingFehler(t, u, a, e, model.CodeE6005, "query/2")
			}
		}
	}
}

func TestSnapshotGehalteneKopie(t *testing.T) {
	for _, methode := range []string{"GET", "HEAD"} {
		for _, status := range model.AlleCoverageStatus() {
			u := snapshotUmg(t, 1)
			u.co.setze(baselineID, setProducts, status)
			m := u.mocker()
			const basis = "paging=snapshot&$inlinecount=allpages"
			o := model.Optionen{Count: model.WahrOption{Gesetzt: true, Wert: true}}
			q := snapshotRoh(u, m, methode, dienstRoot, wsID, setProducts, basis, o)
			erst := u.letzteCollection()
			erst.Entities[0].Properties[0].Wert.Text = "fremd"
			u.en.setze(setProducts, produkt(15, "neu"))
			u.co.setze(baselineID, setProducts, model.CoverageComplete)
			a, e := snapshotRufe(u, m, methode, dienstRoot, wsID, setProducts, q, o)
			if e != nil || !slices.Equal(a.Header["X-Recorder-Coverage"], []string{string(status)}) {
				t.Fatalf("Coverage %v, %v", a.Header, e)
			}
			lies(t, a)
			c := u.letzteCollection()
			want := c
			want.Entities = model.KopierePagingEntities(c.Entities)
			c.Entities[0].Schluessel = "fremd"
			c.Entities[0].Properties[0].Wert.Text = "fremd"
			wieder := snapshotSeite(u, m, methode, dienstRoot, wsID, setProducts, q, o, false)
			if !reflect.DeepEqual(want, wieder) || ids(wieder.Entities) != "2" || wieder.Anzahl.Wert != 3 {
				t.Fatalf("Kopie %+v, erwartet %+v", wieder, want)
			}
			null := basis + "&$skiptoken=" + snapshotTokenOrakel(dienstID, basis, snapshotKennung(1), "0")
			e1 := snapshotSeite(u, m, methode, dienstRoot, wsID, setProducts, null, o, false)
			if e1.Entities[0].Properties[0].Wert.Text == "fremd" {
				t.Fatal("erste Seite teilt Properties mit gehaltenem W")
			}
			for _, b := range buecher(u.tel.FakeTelemetry) {
				if got, ok := b.wert("recorder.coverage_status"); !ok || got != string(status) || b.sets != 2 {
					t.Errorf("Gehaltene Telemetrie %q", got)
				}
			}
		}
	}
}

func TestSnapshotMengengrenze(t *testing.T) {
	for _, methode := range []string{"GET", "HEAD"} {
		t.Run(methode, func(t *testing.T) {
			u := snapshotUmg(t, 1)
			idProp := model.Property{Name: "Id", EdmType: "Edm.Int32"}
			modell := func(ps []model.Property) model.ServiceModel {
				return model.NeuesServiceModel("2.0", []string{"N"}, []model.EntityType{{Name: typProduct, Keys: []string{"Id"}, Properties: ps}}, []model.EntitySet{{Name: setProducts, EntityType: typProduct}}, nil)
			}
			u.c.mc.modell = modell([]model.Property{idProp})
			es := make([]model.EntityState, 300001)
			known := []string{"Id"}
			for i := range es {
				id := strconv.Itoa(i + 1)
				es[i] = eintrag(setProducts, id, `{"Id":`+id+`}`, known...)
			}
			var bestand []model.EntityState
			u.en.ersatz = func(string) ([]model.EntityState, error) { return slices.Clone(bestand), nil }
			m := u.mocker()

			for _, fall := range []struct {
				n       int
				name    string
				pos     int
				auswahl string
				filter  bool
			}{{299999, "paging", 0, "", false}, {300000, "%70aging", 1, "", false}, {300001, "p%61ging", 2, "", false}, {300001, "pagin%67", 0, "Id", true}, {300001, "%70%61%67%69%6e%67", 1, "Name", true}} {
				n := fall.n
				if fall.auswahl == "Name" {
					u.c.mc.modell = modell([]model.Property{idProp, {Name: "Name", EdmType: "Edm.String"}})
					knownName := []string{"Id", "Name"}
					for i := range es {
						es[i].Payload = `{"Id":` + es[i].EntityKey + `,"Name":"a"}`
						es[i].KnownProperties = knownName
					}
				}
				bestand = es[:n]
				seg := []string{"sap-a=x", "$inlinecount=allpages"}
				seg = slices.Insert(seg, fall.pos, fall.name+"=snapshot")
				basis := strings.Join(seg, "&")
				o := model.Optionen{Count: model.WahrOption{Gesetzt: true, Wert: true}}
				if fall.filter {
					basis += "&$filter=Id%20gt%201&$select=" + fall.auswahl
					o.Filter = idGroesser("1")
					o.Select = &model.SelectOption{Namen: []string{fall.auswahl}}
				}
				var alte []string
				if n == 300001 && !fall.filter {
					bestand = es[:2]
					for i := 0; i < 8; i++ {
						alte = append(alte, snapshotRoh(u, m, methode, dienstRoot, wsID, setProducts, "paging=snapshot", model.Optionen{}))
					}
					bestand = es[:n]
					for _, op := range []string{"Coverage.Get", "Entities.ListSet"} {
						u.p.setzeFehler(op, errors.New("vor W"))
						a, e := snapshotRufe(u, m, methode, dienstRoot, wsID, setProducts, basis, o)
						if e == nil || !reflect.DeepEqual(a, inbound.Antwort{}) || u.p.anzahl("PagingIDs.PagingID") != 0 || u.p.anzahl("Schreiber.SchreibeCollection") != 0 {
							t.Errorf("Rang %s: %v", op, e)
						}
						u.p.setzeFehler(op, nil)
					}
				}
				a, e := snapshotRufe(u, m, methode, dienstRoot, wsID, setProducts, basis, o)
				if n == 300001 && !fall.filter {
					f := erwarteFehler(t, "W-Grenze", e, model.CodeE6006)
					var k *model.KompatFehler
					if f == nil || f.Status != 501 || !reflect.DeepEqual(a, inbound.Antwort{}) || !errors.As(e, &k) || k.Ort != pagingOrt(fall.pos) || k.Ursache != model.KompatOption || u.p.anzahl("PagingIDs.PagingID") != 0 || u.p.anzahl("Schreiber.SchreibeCollection") != 0 || u.p.anzahl("Coverage.Get") != 1 || u.p.anzahl("Entities.ListSet") != 1 {
						t.Fatalf("W-Grenze: %v %v", e, u.p.ops())
					}
					for _, q := range alte {
						snapshotSeite(u, m, methode, dienstRoot, wsID, setProducts, q, model.Optionen{}, false)
					}
					bestand = es[:2]
					snapshotRoh(u, m, methode, dienstRoot, wsID, setProducts, "paging=snapshot", model.Optionen{})
					a, e = snapshotRufe(u, m, methode, dienstRoot, wsID, setProducts, alte[0], model.Optionen{})
					pagingFehler(t, u, a, e, model.CodeE6005, "query/2")
					for _, q := range alte[1:] {
						snapshotSeite(u, m, methode, dienstRoot, wsID, setProducts, q, model.Optionen{}, false)
					}
				} else {
					if e != nil || a.Status != 200 {
						t.Fatalf("W %d Filter %t: %v", n, fall.filter, e)
					}
					lies(t, a)
					c := u.letzteCollection()
					want := n
					if fall.filter {
						want--
					}
					if c.Anzahl.Wert != int64(want) || len(c.Entities) != 1 || c.FolgeLink == "" || u.p.anzahl("PagingIDs.PagingID") != 1 || fall.filter && namenVon(c.Entities[0]) != fall.auswahl {
						t.Fatalf("W %d: %+v", n, c)
					}
				}
				// Große aufeinanderfolgende Werte prompt freigeben, die FIFO-Grenze führt TestSnapshotFIFO getrennt.
				if err := u.paging.Mit(u.ctx, func(p *model.PagingFolgen) error { p.VerwirfDienst(dienstID); return nil }); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

type snapshotKontext struct{}

// TestSnapshotFensterOrdnung hält die tatsächlichen Portgrenzen und erzwingt die Verfallsoperation an der ersten Freigabe.
func TestSnapshotFensterOrdnung(t *testing.T) {
	for _, op := range []string{"Reset", "Restore", "Delete"} {
		for _, methode := range []string{"GET", "HEAD"} {
			for _, folge := range []bool{false, true} {
				stellen := []string{"Workspaces.Get", "MetadatenCodec.ParseMetadata"}
				if !folge {
					stellen = append(stellen, "Entities.ListSet", "Schreiber.SchreibeCollection")
				}
				for _, stelle := range stellen {
					t.Run(op+"_"+methode+"_"+stelle+strconv.FormatBool(folge), func(t *testing.T) {
						u := snapshotUmg(t, 1)
						m := u.mocker()
						basis := "paging=snapshot"
						roh := basis
						if folge {
							roh = snapshotRoh(u, m, methode, dienstRoot, wsID, setProducts, basis, model.Optionen{})
						}
						u.p.leeren()
						ctx := context.WithValue(context.Background(), snapshotKontext{}, "Leser")
						u.ctx = ctx
						adminCtx := context.WithValue(context.Background(), snapshotKontext{}, op)
						ast := pagingURL(t, model.RessourceMenge, setProducts, roh, model.Optionen{})
						u.c.url.f = func(string, string) (model.ODataURL, error) { return ast, nil }
						adminStart, adminFertig := make(chan struct{}), make(chan struct{})
						adminErr := make(chan error, 1)
						var adminBegonnen atomic.Bool
						u.paging.Station = func(c context.Context, phase string) {
							if c == adminCtx && phase == supporttest.PagingAufruf {
								close(adminStart)
							}
							if c == ctx && phase == supporttest.PagingFreigabe && adminBegonnen.Load() {
								<-adminFertig
							}
						}
						var einmal sync.Once
						startAdmin := func() {
							adminBegonnen.Store(true)
							go func() {
								defer close(adminFertig)
								adminErr <- u.paging.Mit(adminCtx, func(p *model.PagingFolgen) error {
									if op == "Delete" {
										p.VerwirfWorkspace(wsID)
										u.ws.entferne(wsID)
										u.ws.setze(model.Workspace{ID: wsID, ServiceID: dienstID, BaselineSnapshotID: baselineID})
									} else {
										p.VerwirfDienst(dienstID)
									}
									u.en.setze(setProducts, produkt(8, "neu"), produkt(9, "neu"))
									return nil
								})
							}()
							<-adminStart
						}
						u.p.haken = func(s string) {
							if s != stelle {
								return
							}
							einmal.Do(func() {
								// Der übergebene Fake kennt seine tatsächlichen Eintritts- und Freigabegrenzen.
								aktiv := false
								for _, e := range u.paging.Ereignisse() {
									if e.Ctx() == ctx {
										if e.Phase == supporttest.PagingEintritt {
											aktiv = true
										}
										if e.Phase == supporttest.PagingFreigabe {
											aktiv = false
										}
									}
								}
								startAdmin()
								if !aktiv {
									<-adminFertig
									t.Errorf("Port %s außerhalb der gemeinsamen Ordnung", stelle)
								}
							})
						}
						a, e := m.Mock(ctx, snapshotAnfrage(methode, dienstRoot, wsID, setProducts, roh))
						if e != nil {
							t.Fatalf("Geordnete Ausgabe %s: %v", stelle, e)
						}
						lies(t, a)
						<-adminFertig
						if e := <-adminErr; e != nil {
							t.Fatal(e)
						}
						c := u.letzteCollection()
						want := "1"
						if folge {
							want = "2"
						}
						if ids(c.Entities) != want || c.FolgeLink == "" {
							t.Errorf("Geordnete Ausgabe %+v, erwartet %s", c, want)
						}
						u.p.haken = nil
						u.paging.Station = nil
						q := pagingQuery(t, c.FolgeLink)
						a, e = snapshotRufe(u, m, methode, dienstRoot, wsID, setProducts, q, model.Optionen{})
						pagingFehler(t, u, a, e, model.CodeE6005, "query/2")
						neu := snapshotRoh(u, m, methode, dienstRoot, wsID, setProducts, basis, model.Optionen{})
						c = snapshotSeite(u, m, methode, dienstRoot, wsID, setProducts, neu, model.Optionen{}, false)
						if ids(c.Entities) != "9" {
							t.Errorf("Neue Folge %+v", c)
						}
					})
				}
			}
		}
	}
}

// TestSnapshotAnnahmeFenster lässt die bereits angenommene Seite erst nach dem Verfall zum Schreiber gelangen.
func TestSnapshotAnnahmeFenster(t *testing.T) {
	for _, methode := range []string{"GET", "HEAD"} {
		for _, op := range []string{"Reset", "Restore", "Delete", "FIFO"} {
			for _, letzte := range []bool{false, true} {
				u := snapshotUmg(t, 1)
				m := u.mocker()
				basis := "paging=snapshot"
				q := snapshotRoh(u, m, methode, dienstRoot, wsID, setProducts, basis, model.Optionen{})
				if letzte {
					q = pagingQuery(t, snapshotSeite(u, m, methode, dienstRoot, wsID, setProducts, q, model.Optionen{}, false).FolgeLink)
				}
				u.p.leeren()
				ctx := context.WithValue(context.Background(), snapshotKontext{}, "Leser")
				u.ctx = ctx
				adminCtx := context.WithValue(context.Background(), snapshotKontext{}, op)
				u.paging.Station = func(c context.Context, phase string) {
					if c != ctx || phase != supporttest.PagingFreigabe {
						return
					}
					if err := u.paging.Mit(adminCtx, func(b *model.PagingFolgen) error {
						switch op {
						case "Delete":
							b.VerwirfWorkspace(wsID)
						case "FIFO":
							for i := 0; i < 8; i++ {
								f := model.PagingFolge{Bindung: model.PagingBindung{DienstID: dienstID, WorkspaceID: wsID, Set: setProducts}, Kennung: snapshotKennung(i + 10), Entities: []model.Entity{{Schluessel: "x"}, {Schluessel: "y"}}, Coverage: model.CoverageComplete}
								if e := b.Veroeffentliche(f, 1); e != nil {
									return e
								}
							}
						default:
							b.VerwirfDienst(dienstID)
						}
						return nil
					}); err != nil {
						t.Error(err)
					}
				}
				a, e := snapshotRufe(u, m, methode, dienstRoot, wsID, setProducts, q, model.Optionen{})
				if e != nil {
					t.Fatalf("Angenommene Seite nach %s: %v", op, e)
				}
				lies(t, a)
				c := u.letzteCollection()
				want := "2"
				if letzte {
					want = "3"
				}
				if ids(c.Entities) != want || c.Anzahl.Wert != 3 || (c.FolgeLink == "") != letzte {
					t.Errorf("Angenommene Seite %+v", c)
				}
				u.paging.Station = nil
				a, e = snapshotRufe(u, m, methode, dienstRoot, wsID, setProducts, q, model.Optionen{})
				pagingFehler(t, u, a, e, model.CodeE6005, "query/2")
			}
		}
	}
}

func TestSnapshotParallel(t *testing.T) {
	for _, methode := range []string{"GET", "HEAD"} {
		u := snapshotUmg(t, 1)
		m := u.mocker()
		basis := "paging=snapshot&$inlinecount=allpages"
		o := model.Optionen{Count: model.WahrOption{Gesetzt: true, Wert: true}}
		q := snapshotRoh(u, m, methode, dienstRoot, wsID, setProducts, basis, o)
		letzte := pagingQuery(t, snapshotSeite(u, m, methode, dienstRoot, wsID, setProducts, q, o, false).FolgeLink)
		asts := map[string]model.ODataURL{q: pagingURL(t, model.RessourceMenge, setProducts, q, o), letzte: pagingURL(t, model.RessourceMenge, setProducts, letzte, o)}
		u.c.url.f = func(_ string, roh string) (model.ODataURL, error) { return asts[roh], nil }
		u.p.leeren()
		start := make(chan struct{})
		var wg sync.WaitGroup
		for i := range 16 {
			wg.Go(func() {
				<-start
				roh := q
				id := "2"
				if i%2 == 1 {
					roh = letzte
					id = "3"
				}
				ctx := context.WithValue(context.Background(), snapshotKontext{}, i)
				a, e := m.Mock(ctx, snapshotAnfrage(methode, dienstRoot, wsID, setProducts, roh))
				if e != nil || a.Status != 200 || !slices.Equal(a.Header["X-Recorder-Coverage"], []string{"complete"}) {
					t.Errorf("Parallele Seite %d: %v", i, e)
					return
				}
				body := lies(t, a)
				if methode == "GET" && !strings.HasSuffix(string(body), "|"+id) || methode == "HEAD" && len(body) != 0 {
					t.Errorf("Parallele Seite %d, Body %q", i, body)
				}
			})
		}
		close(start)
		wg.Wait()
		ev := u.p.von("Schreiber.SchreibeCollection")
		if len(ev) != 16 || u.p.anzahl("Entities.ListSet") != 0 || u.p.anzahl("Coverage.Get") != 0 || u.p.anzahl("Paging.Mit") != 16 {
			t.Errorf("Parallele Folgeseiten %v", u.p.ops())
		}
		for _, e := range ev {
			i := e.ctx.Value(snapshotKontext{}).(int)
			c := e.args[2].(model.CollectionAntwort)
			if c.Anzahl != (model.Anzahl{Vorhanden: true, Wert: 3}) || ids(c.Entities) != strconv.Itoa(2+i%2) || (c.FolgeLink == "") != (i%2 == 1) {
				t.Errorf("Parallele Seite %d: %+v", i, c)
			}
		}
	}
}

// snapshotBestand bildet Eigentuemer, W-Position und Typ-, Boolean-, Null- und Versatzachsen in den Payloads und den erwarteten Entity-Werten ab.
func snapshotBestand(ws, set string, gruppe, achse int) ([]model.EntityState, []model.Entity) {
	var states []model.EntityState
	var want []model.Entity
	for pos := range 3 {
		n := 3*gruppe + pos + 1
		id := pos + 1
		if achse%2 == 0 {
			id += 10 * gruppe
		}
		name := fmt.Sprintf("%s/%s/%d", ws, set, pos)
		flag := (gruppe/(1+achse%2)+pos)%2 == 0
		typ := typProduct
		if flag || achse >= 2 {
			typ = typSpecial
		}
		big, price := strconv.Itoa(100+n), fmt.Sprintf("%d.5", n)
		ref := fmt.Sprintf("00000000-0000-0000-0000-%012x", n)
		day, ts := fmt.Sprintf("2025-01-%02d", n), fmt.Sprintf("2025-01-%02dT12:00:00Z", n)
		tsRaw, versatz := ts, ""
		if achse >= 2 {
			versatz = fmt.Sprintf("+%02d:00", n)
			ts = day + "T08:00:00Z"
			tsRaw = fmt.Sprintf("%sT%02d:00:00%s", day, 8+n, versatz)
		}
		data := fmt.Sprintf(`{"@odata.type":%q,"Id":%d,"Name":%q,"Flag":%t,"Count":%d,"Big":%q,"Price":%q,"Ref":%q,"Day":%q,"Ts":%q`, "#"+typ, id, name, flag, n, big, price, ref, day, tsRaw)
		props := []model.PropertyWert{
			{Name: "Id", Wert: model.Wert{Art: model.ArtInt32, Text: strconv.Itoa(id)}},
			{Name: "Name", Wert: model.Wert{Art: model.ArtString, Text: name}},
			{Name: "Flag", Wert: model.Wert{Art: model.ArtBoolean, Text: strconv.FormatBool(flag)}},
			{Name: "Count", Wert: model.Wert{Art: model.ArtInt32, Text: strconv.Itoa(n)}},
			{Name: "Big", Wert: model.Wert{Art: model.ArtInt64, Text: big}},
			{Name: "Price", Wert: model.Wert{Art: model.ArtDecimal, Text: price}},
			{Name: "Ref", Wert: model.Wert{Art: model.ArtGUID, Text: ref}},
			{Name: "Day", Wert: model.Wert{Art: model.ArtDate, Text: day}},
			{Name: "Ts", Wert: model.Wert{Art: model.ArtDateTimeOffset, Text: ts, Versatz: versatz}},
		}
		known := alleNamen()
		if typ == typSpecial {
			data += fmt.Sprintf(`,"Extra":%q`, name)
			known = append(known, "Extra")
			props = append(props, model.PropertyWert{Name: "Extra", Wert: model.Wert{Art: model.ArtString, Text: name}})
		}
		if achse >= 2 && flag {
			data = fmt.Sprintf(`{"@odata.type":%q,"Id":%d`, "#"+typ, id)
			for j := 1; j < len(props); j++ {
				data += fmt.Sprintf(",%q:null", props[j].Name)
				props[j].Wert = model.Wert{Art: model.ArtNull}
			}
		}
		states = append(states, model.EntityState{WorkspaceID: ws, EntitySet: set, EntityKey: strconv.Itoa(id), Payload: data + "}", Completeness: model.EntityComplete, KnownProperties: known, Version: int64(n)})
		want = append(want, model.Entity{Typ: typ, Schluessel: strconv.Itoa(id), Properties: props, Etag: etagLit(int64(n))})
	}
	return states, want
}

func TestSnapshotPublikationenParallel(t *testing.T) {
	for _, methode := range []string{"GET", "HEAD"} {
		for achse := range 4 {
			snapshotPublikationen(t, methode, achse)
		}
	}
}

func snapshotPublikationen(t *testing.T, methode string, achse int) {
	u := snapshotUmg(t, 1)
	u.k.Dienste[0].Etag = true
	if achse >= 2 {
		modell := u.c.mc.modell
		typen := modell.EntityTypes()
		for i := range typen {
			for j := range typen[i].Properties {
				if typen[i].Properties[j].Name == "Ts" {
					typen[i].Properties[j].VersatzErhalten = true
				}
			}
		}
		u.c.mc.modell = model.NeuesServiceModel(modell.Version(), modell.Namespaces(), typen, modell.EntitySets(), modell.NavigationBindings())
	}
	m := u.mocker()
	baselines := []string{baselineID, "b2"}
	u.ws.setze(model.Workspace{ID: "ws2", ServiceID: dienstID, BaselineSnapshotID: baselines[1]})
	sets := []string{setProducts, "Kunden"}
	workspaces := []string{wsID, "ws2"}
	u.en.jeWs = true
	var want [4][]model.Entity
	var coverage [4]model.CoverageStatus
	status := []model.CoverageStatus{model.CoverageComplete, model.CoveragePartial, model.CoverageUnknown}
	for wi, ws := range workspaces {
		for si, set := range sets {
			gruppe := 2*si + wi
			states, entities := snapshotBestand(ws, set, gruppe, achse)
			want[gruppe] = entities
			coverage[gruppe] = status[(wi+(1+achse%2)*si)%len(status)]
			u.en.setze(u.en.schl(ws, set), states...)
			u.co.setze(baselines[wi], set, coverage[gruppe])
		}
	}
	basis := "paging=snapshot&$inlinecount=allpages"
	o := model.Optionen{Count: model.WahrOption{Gesetzt: true, Wert: true}}
	asts := map[string]model.ODataURL{}
	for _, s := range sets {
		asts["/"+s] = pagingURL(t, model.RessourceMenge, s, basis, o)
	}
	u.c.url.f = func(pfad, _ string) (model.ODataURL, error) { return asts[pfad], nil }
	var publiziert []int
	u.paging.Nach = func(ctx context.Context, b *model.PagingFolgen) {
		i := ctx.Value(snapshotKontext{}).(int)
		publiziert = append(publiziert, i)
		for pos, ix := range publiziert {
			set, ws := sets[(ix/2)%2], workspaces[ix%2]
			bindung := model.PagingBindung{DienstID: dienstID, WorkspaceID: ws, Set: set, Fingerabdruck: sha256.Sum256([]byte(basis + "&"))}
			for seite := range 3 {
				s, ok, e := b.NehmeAn(bindung, snapshotKennung(pos+1), seite, 1)
				gehalten := pos >= len(publiziert)-8
				if e != nil || ok != gehalten || ok && (!reflect.DeepEqual(s.Entities, want[ix%4][seite:seite+1]) || s.Anzahl != 3 || s.Coverage != coverage[ix%4]) {
					t.Errorf("Eigene Publikation %d Position %d Seite %d: %+v %t %v, erwartet %t", len(publiziert), pos, seite, s, ok, e, gehalten)
				}
			}
		}
	}
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range 12 {
		wg.Go(func() {
			<-start
			ctx := context.WithValue(context.Background(), snapshotKontext{}, i)
			a, e := m.Mock(ctx, snapshotAnfrage(methode, dienstRoot, workspaces[i%2], sets[(i/2)%2], basis))
			if e != nil || a.Status != 200 {
				t.Errorf("Parallele Publikation %d: %v", i, e)
				return
			}
			if !slices.Equal(a.Header["X-Recorder-Coverage"], []string{string(coverage[i%4])}) {
				t.Errorf("Eigene Coverage %d: %v", i, a.Header)
			}
			lies(t, a)
		})
	}
	close(start)
	wg.Wait()
	u.paging.Nach = nil
	var ordnung []int
	for _, e := range u.paging.Ereignisse() {
		if e.Phase == supporttest.PagingRueckkehr {
			ordnung = append(ordnung, e.Ctx().Value(snapshotKontext{}).(int))
		}
	}
	if len(ordnung) != 12 || u.p.anzahl("PagingIDs.PagingID") != 12 {
		t.Fatalf("Publikationsordnung %v, Ports %v", ordnung, u.p.ops())
	}
	links := map[int]string{}
	for _, e := range u.p.von("Schreiber.SchreibeCollection") {
		i := e.ctx.Value(snapshotKontext{}).(int)
		c := e.args[2].(model.CollectionAntwort)
		if !reflect.DeepEqual(c.Entities, want[i%4][:1]) || c.Anzahl != (model.Anzahl{Vorhanden: true, Wert: 3}) {
			t.Errorf("Eigene Erstseite %d: %+v", i, c)
		}
		links[i] = c.FolgeLink
	}
	for pos, i := range ordnung {
		set, ws := sets[(i/2)%2], workspaces[i%2]
		q := cursorQuery(t, set, links[i])
		if pos < 4 {
			a, e := snapshotRufe(u, m, methode, dienstRoot, ws, set, q, o)
			pagingFehler(t, u, a, e, model.CodeE6005, "query/3")
			continue
		}
		for seite := 1; seite < 3; seite++ {
			c := snapshotSeite(u, m, methode, dienstRoot, ws, set, q, o, false, coverage[i%4])
			if !reflect.DeepEqual(c.Entities, want[i%4][seite:seite+1]) || c.Anzahl != (model.Anzahl{Vorhanden: true, Wert: 3}) || (c.FolgeLink == "") != (seite == 2) {
				t.Errorf("Eigene Folgeseite %d Position %d: %+v", i, seite, c)
			}
			if seite == 1 {
				q = cursorQuery(t, set, c.FolgeLink)
			}
		}
	}
}

func TestSnapshotAdminVorLesen(t *testing.T) {
	for _, op := range []string{"Reset", "Restore", "Delete"} {
		for _, methode := range []string{"GET", "HEAD"} {
			for _, folge := range []bool{false, true} {
				u := snapshotUmg(t, 1)
				m := u.mocker()
				basis := "paging=snapshot"
				q := basis
				if folge {
					q = snapshotRoh(u, m, methode, dienstRoot, wsID, setProducts, basis, model.Optionen{})
				}
				ast := pagingURL(t, model.RessourceMenge, setProducts, q, model.Optionen{})
				u.c.url.f = func(string, string) (model.ODataURL, error) { return ast, nil }
				u.p.leeren()
				adminCtx := context.WithValue(context.Background(), snapshotKontext{}, op)
				leseCtx := context.WithValue(context.Background(), snapshotKontext{}, "Leser")
				adminEintritt, leseWartet, adminWeiter := make(chan struct{}), make(chan struct{}), make(chan struct{})
				u.paging.Station = func(c context.Context, phase string) {
					if c == leseCtx && phase == supporttest.PagingAufruf {
						close(leseWartet)
					}
				}
				adminErr := make(chan error, 1)
				go func() {
					adminErr <- u.paging.Mit(adminCtx, func(p *model.PagingFolgen) error {
						close(adminEintritt)
						<-adminWeiter
						if op == "Delete" {
							p.VerwirfWorkspace(wsID)
							u.ws.entferne(wsID)
							u.ws.setze(model.Workspace{ID: wsID, ServiceID: dienstID, BaselineSnapshotID: baselineID})
						} else {
							p.VerwirfDienst(dienstID)
						}
						u.en.setze(setProducts, produkt(8, "neu"), produkt(9, "neu"))
						return nil
					})
				}()
				<-adminEintritt
				type result struct {
					a inbound.Antwort
					e error
				}
				antwort := make(chan result, 1)
				go func() {
					a, e := m.Mock(leseCtx, snapshotAnfrage(methode, dienstRoot, wsID, setProducts, q))
					antwort <- result{a, e}
				}()
				select {
				case <-leseWartet:
				case r := <-antwort:
					close(adminWeiter)
					<-adminErr
					t.Fatalf("Leser ohne Ordnung: %v", r.e)
				}
				close(adminWeiter)
				if e := <-adminErr; e != nil {
					t.Fatal(e)
				}
				r := <-antwort
				if folge {
					pagingFehler(t, u, r.a, r.e, model.CodeE6005, "query/2")
				} else {
					if r.e != nil || r.a.Status != 200 {
						t.Fatalf("Neu %s: %v", op, r.e)
					}
					lies(t, r.a)
					c := u.letzteCollection()
					if ids(c.Entities) != "8" {
						t.Errorf("Nach %s alte Ausgabe %+v", op, c)
					}
				}
			}
		}
	}
}

func TestSnapshotFehlerFenster(t *testing.T) {
	for _, op := range []string{"Reset", "Restore", "Delete"} {
		for _, methode := range []string{"GET", "HEAD"} {
			for _, form := range []string{"Schreiber", "Darstellung", "Kontext"} {
				u := snapshotUmg(t, 1)
				m := u.mocker()
				basis := "paging=snapshot"
				for i := 0; i < 8; i++ {
					snapshotRoh(u, m, methode, dienstRoot, wsID, setProducts, basis, model.Optionen{})
				}
				ctx, cancel := context.WithCancel(context.Background())
				u.ctx = ctx
				adminCtx := context.WithValue(context.Background(), snapshotKontext{}, op)
				ast := pagingURL(t, model.RessourceMenge, setProducts, basis, model.Optionen{})
				u.c.url.f = func(string, string) (model.ODataURL, error) { return ast, nil }
				u.p.leeren()
				if form == "Schreiber" {
					u.p.setzeFehler("Schreiber.SchreibeCollection", errors.New("Schreiber"))
				}
				if form == "Darstellung" {
					u.c.sch.kopfe = map[string]model.Darstellung{"Schreiber.SchreibeCollection": {}}
				}
				adminStart, adminFertig := make(chan struct{}), make(chan struct{})
				adminErr := make(chan error, 1)
				var begonnen atomic.Bool
				u.paging.Station = func(c context.Context, phase string) {
					if c == adminCtx && phase == supporttest.PagingAufruf {
						close(adminStart)
					}
					if c == ctx && phase == supporttest.PagingFreigabe && begonnen.Load() {
						<-adminFertig
					}
				}
				u.p.haken = func(stelle string) {
					if stelle != "Schreiber.SchreibeCollection" {
						return
					}
					if form == "Kontext" {
						cancel()
					}
					begonnen.Store(true)
					go func() {
						defer close(adminFertig)
						adminErr <- u.paging.Mit(adminCtx, func(b *model.PagingFolgen) error {
							bindung := model.PagingBindung{DienstID: dienstID, WorkspaceID: wsID, Set: setProducts, Fingerabdruck: sha256.Sum256([]byte(basis + "&"))}
							for i := 1; i <= 9; i++ {
								_, ok, e := b.NehmeAn(bindung, snapshotKennung(i), 1, 1)
								if e != nil || ok != (i <= 8) {
									t.Errorf("Fehlerfenster %s: Kennung%d angenommen %t, %v", form, i, ok, e)
								}
							}
							if op == "Delete" {
								b.VerwirfWorkspace(wsID)
							} else {
								b.VerwirfDienst(dienstID)
							}
							return nil
						})
					}()
					<-adminStart
				}
				a, e := m.Mock(ctx, snapshotAnfrage(methode, dienstRoot, wsID, setProducts, basis))
				cancel()
				if e == nil || !reflect.DeepEqual(a, inbound.Antwort{}) {
					t.Errorf("Fehlerfenster %s: %v", form, e)
				}
				if !begonnen.Load() {
					t.Fatal("Schreiber vor Fehler nicht erreicht")
				}
				<-adminFertig
				if e := <-adminErr; e != nil {
					t.Fatal(e)
				}
			}
		}
	}
}

func TestSnapshotVorrang(t *testing.T) {
	for _, methode := range []string{"GET", "HEAD"} {
		for _, token := range []string{"A", snapshotTokenOrakel(dienstID, "paging=snapshot", snapshotKennung(999), "1")} {
			u := snapshotUmg(t, 1)
			m := u.mocker()
			roh := "paging=snapshot&$skiptoken=" + token
			ast := pagingURL(t, model.RessourceMenge, setProducts, roh, model.Optionen{})
			u.c.url.f = func(string, string) (model.ODataURL, error) { return ast, nil }
			for _, kopf := range [][]string{nil, {}, {""}, {wsID, wsID}, {wsID, "fremd"}} {
				for _, root := range []string{"/unbekannt", dienstRoot} {
					a := snapshotAnfrage(methode, root, wsID, setProducts, roh)
					a.Header["X-Recorder-Workspace"] = kopf
					u.p.leeren()
					antwort, e := m.Mock(u.ctx, a)
					want := model.CodeE5003
					if root != dienstRoot {
						want = model.CodeE5005
					}
					pagingFehler(t, u, antwort, e, want, "")
					if len(u.p.ops()) != 0 {
						t.Errorf("Route/Header-Rang %v", u.p.ops())
					}
				}
			}
			for _, ws := range []string{"unbekannt", "fremd"} {
				u.ws.setze(model.Workspace{ID: "fremd", ServiceID: "svc2"})
				for _, cause := range []model.URLUrsache{model.URLWert, model.URLZuLang, model.URLOptionDoppelt} {
					u.p.setzeFehler("URL.ParseURL", &model.URLFehler{Ursache: cause, Ort: "query/2"})
					u.p.leeren()
					a, e := m.Mock(u.ctx, snapshotAnfrage(methode, dienstRoot, ws, setProducts, roh))
					pagingFehler(t, u, a, e, model.CodeE6005, "")
					if !slices.Equal(u.p.ops(), []string{"URL.ParseURL"}) {
						t.Errorf("URL-Rang %v", u.p.ops())
					}
					u.p.setzeFehler("URL.ParseURL", nil)
				}
				a, e := snapshotRufe(u, m, methode, dienstRoot, ws, setProducts, roh, model.Optionen{})
				want := model.CodeE7001
				if ws == "fremd" {
					want = model.CodeE5004
				}
				pagingFehler(t, u, a, e, want, "")
			}
			for _, method := range []string{"POST", "PATCH", "PUT", "DELETE", "OPTIONS"} {
				a, e := snapshotRufe(u, m, method, dienstRoot, wsID, setProducts, roh, model.Optionen{})
				pagingFehler(t, u, a, e, model.CodeE6006, "")
				if u.p.anzahl("Paging.Mit") != 0 {
					t.Errorf("Methodenrang %v", u.p.ops())
				}
			}
		}
	}
}

func TestSnapshotErsteKopie(t *testing.T) {
	for _, methode := range []string{"GET", "HEAD"} {
		u := snapshotUmg(t, 1)
		m := u.mocker()
		basis := "paging=snapshot"
		u.p.haken = func(op string) {
			if op != "Schreiber.SchreibeCollection" {
				return
			}
			ev := u.p.von(op)
			seite := ev[len(ev)-1].args[2].(model.CollectionAntwort)
			seite.Entities[0].Schluessel = "fremd"
			seite.Entities[0].Properties[0].Wert.Text = "fremd"
		}
		snapshotRoh(u, m, methode, dienstRoot, wsID, setProducts, basis, model.Optionen{})
		u.p.haken = nil
		c := snapshotSeite(u, m, methode, dienstRoot, wsID, setProducts, basis+"&$skiptoken="+snapshotTokenOrakel(dienstID, basis, snapshotKennung(1), "0"), model.Optionen{}, false)
		if ids(c.Entities) != "1" || c.Entities[0].Properties[0].Wert.Text == "fremd" {
			t.Errorf("Schreiber veränderte gehaltene erste Seite: %+v", c)
		}
	}
}

func TestSnapshotKennungJeDienst(t *testing.T) {
	for _, methode := range []string{"GET", "HEAD"} {
		u := snapshotUmg(t, 1)
		u.ws.setze(model.Workspace{ID: "ws2", ServiceID: "svc2", BaselineSnapshotID: baselineID})
		u.md.setze(model.Service{ID: "svc2", MetadataBlob: metaRef})
		u.k.Dienste = append(u.k.Dienste, mock.Dienst{ID: "svc2", Root: "/svc2", PageSize: 1, SnapshotBlaettern: true, Codecs: u.c.satz(true, "2.0")})
		u.pagingIDs.folge = []string{snapshotKennung(1), snapshotKennung(1)}
		m := u.mocker()
		basis := "paging=snapshot"
		q1 := snapshotRoh(u, m, methode, dienstRoot, wsID, setProducts, basis, model.Optionen{})
		u.en.setze(setProducts, produkt(8, "neu"), produkt(9, "neu"))
		q2 := snapshotRoh(u, m, methode, "/svc2", "ws2", setProducts, basis, model.Optionen{})
		c := snapshotSeite(u, m, methode, dienstRoot, wsID, setProducts, q1, model.Optionen{}, false)
		if ids(c.Entities) != "2" {
			t.Errorf("Dienst 1 %+v", c)
		}
		c = snapshotSeite(u, m, methode, "/svc2", "ws2", setProducts, q2, model.Optionen{}, false)
		if ids(c.Entities) != "9" {
			t.Errorf("Dienst 2 %+v", c)
		}
	}
}

func TestSnapshotCountFormen(t *testing.T) {
	for _, methode := range []string{"GET", "HEAD"} {
		for _, count := range []model.WahrOption{{}, {Gesetzt: true}, {Gesetzt: true, Wert: true}} {
			u := snapshotUmg(t, 1)
			m := u.mocker()
			basis := "paging=snapshot"
			if count.Gesetzt {
				if count.Wert {
					basis += "&$inlinecount=allpages"
				} else {
					basis += "&$inlinecount=none"
				}
			}
			o := model.Optionen{Count: count}
			roh := basis
			want := count.Gesetzt && count.Wert
			for pos := range 3 {
				c := snapshotSeite(u, m, methode, dienstRoot, wsID, setProducts, roh, o, pos == 0)
				if c.Anzahl.Vorhanden != want || want && c.Anzahl.Wert != 3 || ids(c.Entities) != strconv.Itoa(pos+1) || (c.FolgeLink == "") != (pos == 2) {
					t.Fatalf("Count %+v Seite %d: %+v", count, pos, c)
				}
				if pos < 2 {
					roh = pagingQuery(t, c.FolgeLink)
				}
			}
		}
	}
}

func TestSnapshotFolgeseiteSchreiberfehler(t *testing.T) {
	for _, methode := range []string{"GET", "HEAD"} {
		for _, letzte := range []bool{false, true} {
			u := snapshotUmg(t, 1)
			m := u.mocker()
			basis := "paging=snapshot&$inlinecount=allpages"
			o := model.Optionen{Count: model.WahrOption{Gesetzt: true, Wert: true}}
			q := snapshotRoh(u, m, methode, dienstRoot, wsID, setProducts, basis, o)
			if letzte {
				q = pagingQuery(t, snapshotSeite(u, m, methode, dienstRoot, wsID, setProducts, q, o, false).FolgeLink)
			}
			want := snapshotSeite(u, m, methode, dienstRoot, wsID, setProducts, q, o, false)
			for _, e := range []error{nil, errors.New("Schreiber"), context.Canceled, context.DeadlineExceeded, model.ErrUngueltig} {
				if e == nil {
					u.c.sch.kopfe = map[string]model.Darstellung{"Schreiber.SchreibeCollection": {}}
				} else {
					u.p.setzeFehler("Schreiber.SchreibeCollection", e)
				}
				a, err := snapshotRufe(u, m, methode, dienstRoot, wsID, setProducts, q, o)
				if !reflect.DeepEqual(a, inbound.Antwort{}) || u.p.anzahl("Schreiber.SchreibeCollection") != 1 || u.p.anzahl("Coverage.Get") != 0 || u.p.anzahl("Entities.ListSet") != 0 || u.p.anzahl("PagingIDs.PagingID") != 0 {
					t.Errorf("Fehler der angenommenen Seite: %+v %v %v", a, err, u.p.ops())
				}
				if errors.Is(e, context.Canceled) || errors.Is(e, context.DeadlineExceeded) {
					if err != e {
						t.Errorf("Kontextfehler %v, erwartet identisch %v", err, e)
					}
				} else {
					if f := erwarteFehler(t, "Schreiber Folgeseite", err, model.CodeE9001); f == nil || f.Code != model.CodeE9001 {
						t.Errorf("Folgeseitenfehler %v", err)
					}
				}
				u.c.sch.kopfe = nil
				u.p.setzeFehler("Schreiber.SchreibeCollection", nil)
				got := snapshotSeite(u, m, methode, dienstRoot, wsID, setProducts, q, o, false)
				if !reflect.DeepEqual(got, want) {
					t.Errorf("Folgeseite nach Schreiberfehler %+v, erwartet %+v", got, want)
				}
			}
		}
	}
}

func TestSnapshotSpanfolge(t *testing.T) {
	for _, methode := range []string{"GET", "HEAD"} {
		for _, fall := range []string{"Erste", "Folge", "Tokenform", "UnbekannteFolge", "Workspace", "Mit"} {
			u := snapshotUmg(t, 1)
			m := u.mocker()
			basis := "paging=snapshot"
			q := basis
			switch fall {
			case "Folge":
				q = snapshotRoh(u, m, methode, dienstRoot, wsID, setProducts, basis, model.Optionen{})
			case "Tokenform":
				q += "&$skiptoken=A"
			case "UnbekannteFolge":
				q += "&$skiptoken=" + snapshotTokenOrakel(dienstID, basis, snapshotKennung(999), "1")
			case "Workspace":
				u.ws.entferne(wsID)
			case "Mit":
				u.p.setzeFehler("Paging.Mit", model.ErrUngueltig)
			}
			u.tel.setzeMitProt()
			u.paging.Station = func(ctx context.Context, phase string) {
				if phase == supporttest.PagingFreigabe {
					if e := u.p.beginn(ctx, "Paging.Freigabe"); e != nil {
						t.Error(e)
					}
				}
			}
			a, e := snapshotRufe(u, m, methode, dienstRoot, wsID, setProducts, q, model.Optionen{})
			want := []string{"URL.ParseURL", "Paging.Mit"}
			if fall != "Mit" {
				want = append(want, "Workspaces.Get")
			}
			if fall == "Workspace" {
				want = append(want, "Paging.Freigabe")
			} else if fall != "Mit" {
				want = append(want, "Telemetrie.StartSpan", "Metadaten.Get", "Blobs.Open", "MetadatenCodec.ParseMetadata", "Span.Set recorder.entity_set")
				switch fall {
				case "Erste":
					want = append(want, "Coverage.Get", "Span.Set recorder.coverage_status", "Entities.ListSet", "PagingIDs.PagingID", "Schreiber.SchreibeCollection", "Paging.Freigabe")
				case "Folge":
					want = append(want, "Span.Set recorder.coverage_status", "Paging.Freigabe", "Schreiber.SchreibeCollection")
				default:
					want = append(want, "Paging.Freigabe")
				}
				want = append(want, "Span.End")
			}
			if !slices.Equal(u.p.ops(), want) {
				t.Errorf("%s %s: Span-/Mit-Folge %v, erwartet %v", methode, fall, u.p.ops(), want)
			}
			if fall == "Erste" || fall == "Folge" {
				if e != nil {
					t.Fatal(e)
				}
				lies(t, a)
			} else if e == nil || !reflect.DeepEqual(a, inbound.Antwort{}) {
				t.Errorf("Fehler %s: %+v %v", fall, a, e)
			}
			for _, ev := range u.p.von("Telemetrie.StartSpan") {
				if ev.ctx != u.ctx || !reflect.DeepEqual(ev.args, []any{support.SpanMockQuery}) {
					t.Errorf("Spanargumente %+v", ev)
				}
			}
		}
	}
}

func TestSnapshotEinzelseiteFenster(t *testing.T) {
	for _, methode := range []string{"GET", "HEAD"} {
		for n := 0; n <= 2; n++ {
			u := snapshotUmg(t, 2)
			u.en.setze(setProducts, []model.EntityState{produkt(1, "a"), produkt(2, "b")}[:n]...)
			m := u.mocker()
			ctx := context.WithValue(context.Background(), snapshotKontext{}, "einzeln")
			u.ctx = ctx
			adminCtx := context.WithValue(context.Background(), snapshotKontext{}, "Verfall")
			adminStart, adminFertig := make(chan struct{}), make(chan struct{})
			adminErr := make(chan error, 1)
			var begonnen atomic.Bool
			u.paging.Station = func(c context.Context, phase string) {
				if c == adminCtx && phase == supporttest.PagingAufruf {
					close(adminStart)
				}
				if c == ctx && phase == supporttest.PagingFreigabe && begonnen.Load() {
					<-adminFertig
				}
			}
			u.p.haken = func(stelle string) {
				if stelle != "Schreiber.SchreibeCollection" {
					return
				}
				aktiv := false
				for _, e := range u.paging.Ereignisse() {
					if e.Ctx() == ctx {
						if e.Phase == supporttest.PagingEintritt {
							aktiv = true
						}
						if e.Phase == supporttest.PagingFreigabe {
							aktiv = false
						}
					}
				}
				begonnen.Store(true)
				go func() {
					defer close(adminFertig)
					adminErr <- u.paging.Mit(adminCtx, func(b *model.PagingFolgen) error {
						b.VerwirfDienst(dienstID)
						u.en.setze(setProducts, produkt(8, "neu"), produkt(9, "neu"))
						return nil
					})
				}()
				<-adminStart
				if !aktiv {
					<-adminFertig
					t.Error("Ausgabe der Einzelseite außerhalb der Ordnung")
				}
			}
			a, e := snapshotRufe(u, m, methode, dienstRoot, wsID, setProducts, "paging=snapshot", model.Optionen{})
			if e != nil || a.Status != 200 {
				t.Fatalf("Einzelseite %v", e)
			}
			pagingModusKopf(t, a, "snapshot")
			body := lies(t, a)
			if methode == "HEAD" && len(body) != 0 {
				t.Errorf("HEAD-Body %q", body)
			}
			c := u.letzteCollection()
			if !begonnen.Load() {
				t.Fatal("Schreiber nicht erreicht")
			}
			<-adminFertig
			if e := <-adminErr; e != nil {
				t.Fatal(e)
			}
			if len(c.Entities) != n || c.FolgeLink != "" || u.p.anzahl("PagingIDs.PagingID") != 0 || u.p.anzahl("Paging.Mit") != 2 || u.p.anzahl("Coverage.Get") != 1 || u.p.anzahl("Entities.ListSet") != 1 {
				t.Errorf("Einzelseite nach geordnetem Verfall %+v", c)
			}
		}
	}
}

func TestSnapshotFolgeseiteFehlerParallel(t *testing.T) {
	for _, methode := range []string{"GET", "HEAD"} {
		u := snapshotUmg(t, 1)
		m := u.mocker()
		basis := "paging=snapshot"
		o := model.Optionen{}
		q := snapshotRoh(u, m, methode, dienstRoot, wsID, setProducts, basis, o)
		letzte := pagingQuery(t, snapshotSeite(u, m, methode, dienstRoot, wsID, setProducts, q, o, false).FolgeLink)
		asts := map[string]model.ODataURL{q: pagingURL(t, model.RessourceMenge, setProducts, q, o), letzte: pagingURL(t, model.RessourceMenge, setProducts, letzte, o)}
		for _, fe := range []error{nil, errors.New("Schreiber"), context.Canceled, context.DeadlineExceeded, model.ErrUngueltig} {
			u.c.url.f = func(_, roh string) (model.ODataURL, error) { return asts[roh], nil }
			if fe == nil {
				u.c.sch.kopfe = map[string]model.Darstellung{"Schreiber.SchreibeCollection": {}}
			}
			u.p.setzeFehler("Schreiber.SchreibeCollection", fe)
			u.p.leeren()
			start := make(chan struct{})
			angekommen := make(chan struct{}, 16)
			fertig := make(chan struct{}, 16)
			weiter := make(chan struct{})
			u.p.haken = func(op string) {
				if op == "Schreiber.SchreibeCollection" {
					angekommen <- struct{}{}
					<-weiter
				}
			}
			var wg sync.WaitGroup
			for i := range 16 {
				wg.Go(func() {
					defer func() { fertig <- struct{}{} }()
					<-start
					roh := q
					if i%2 == 1 {
						roh = letzte
					}
					ctx := context.WithValue(context.Background(), snapshotKontext{}, i)
					a, e := m.Mock(ctx, snapshotAnfrage(methode, dienstRoot, wsID, setProducts, roh))
					if !reflect.DeepEqual(a, inbound.Antwort{}) || e == nil {
						t.Errorf("Paralleler Schreiberfehler %d: %+v %v", i, a, e)
					} else if errors.Is(fe, context.Canceled) || errors.Is(fe, context.DeadlineExceeded) {
						if e != fe {
							t.Errorf("Paralleler Kontextfehler %v, erwartet %v", e, fe)
						}
					} else {
						if f := erwarteFehler(t, "Paralleler Schreiberfehler", e, model.CodeE9001); f != nil && fe != nil && !errors.Is(e, fe) {
							t.Errorf("Parallele Fehlerursache %v, erwartet %v", e, fe)
						}
					}
				})
			}
			close(start)
			for range 16 {
				select {
				case <-angekommen:
				case <-fertig:
					t.Error("Paralleler Aufruf vor Schreiber-Haltepunkt beendet")
				}
			}
			close(weiter)
			wg.Wait()
			u.p.haken = nil
			if u.p.anzahl("Schreiber.SchreibeCollection") != 16 || u.p.anzahl("Paging.Mit") != 16 || u.p.anzahl("Coverage.Get") != 0 || u.p.anzahl("Entities.ListSet") != 0 || u.p.anzahl("PagingIDs.PagingID") != 0 {
				t.Errorf("Parallele Fehlerports %v", u.p.ops())
			}
			u.p.setzeFehler("Schreiber.SchreibeCollection", nil)
			u.c.sch.kopfe = nil
			for i, roh := range []string{q, letzte} {
				c := snapshotSeite(u, m, methode, dienstRoot, wsID, setProducts, roh, o, false)
				if ids(c.Entities) != strconv.Itoa(i+2) || (c.FolgeLink == "") != (i == 1) {
					t.Errorf("Folgeseite nach parallelem Fehler: %+v", c)
				}
			}
		}
	}
}
