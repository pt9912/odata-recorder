package mock_test

import (
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/inbound"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
	"github.com/pt9912/odata-recorder/src/hexagon/services/mock"
)

func pagingUmg(t *testing.T, g int) *umg {
	t.Helper()
	u := leseUmg(t)
	u.k.Dienste[0].PageSize = g
	u.k.Dienste[0].Codecs = u.c.satz(true, "2.0")
	u.k.PublicBaseURL = "https://recorder.test/basis"
	u.c.sch.zeigeIDs = true
	return u
}

// pagingURL liefert den AST des Port-Fakes für die angegebene Ressource und die Blätteroptionen der Test-Query. Die übrigen
// Optionen kommen aus den Testfällen, damit die Ausführung unabhängig vom Adapter geprüft wird.
func pagingURL(t *testing.T, art model.RessourcenArt, set, roh string, o model.Optionen) model.ODataURL {
	t.Helper()
	q, err := url.ParseQuery(roh)
	if err != nil {
		t.Fatalf("Testquery: %v", err)
	}
	g, _ := strconv.Atoi(q.Get("customPageSize"))
	u := model.ODataURL{Ressource: model.Ressource{Art: art, EntitySet: set}, Optionen: o,
		Blaettern: model.Blaettern{Token: q.Get("$skiptoken"), Groesse: g, Modus: model.BlaetternModus(q.Get("paging"))}}
	if art == model.RessourceEntity {
		u.Ressource.Schluessel = []model.SchluesselTeil{zahl("", "1")}
	}
	return u
}

func pagingRufe(u *umg, m *mock.Mocker, methode, roh string, ast model.ODataURL) (inbound.Antwort, error) {
	u.p.leeren()
	u.c.url.f = func(string, string) (model.ODataURL, error) { return ast, nil }
	a := anfrage(methode, dienstRoot+"/Products")
	a.Header["Host"] = []string{"fremd.test"}
	a.RawQuery = roh
	return m.Mock(u.ctx, a)
}

func pagingKopf(t *testing.T, a inbound.Antwort, paging bool) {
	t.Helper()
	modus := ""
	if paging {
		modus = "offset"
	}
	pagingModusKopf(t, a, modus)
}

func pagingModusKopf(t *testing.T, a inbound.Antwort, modus string) {
	t.Helper()
	var werte []string
	for name, w := range a.Header {
		if strings.EqualFold(name, "X-SF-Paging") {
			werte = append(werte, w...)
		}
	}
	if modus != "" && !slices.Equal(werte, []string{modus}) || modus == "" && len(werte) != 0 {
		t.Errorf("Paging-Kopf %v, erwartet %q", werte, modus)
	}
}

func pagingCollection(u *umg, m *mock.Mocker, methode, roh string, o model.Optionen) (model.CollectionAntwort, []byte) {
	u.t.Helper()
	return pagingCollectionSet(u, m, methode, setProducts, roh, o)
}

func pagingCollectionSet(u *umg, m *mock.Mocker, methode, set, roh string, o model.Optionen) (model.CollectionAntwort, []byte) {
	u.t.Helper()
	ast := pagingURL(u.t, model.RessourceMenge, set, roh, o)
	a, err := pagingRufe(u, m, methode, roh, ast)
	if err != nil || a.Status != 200 {
		u.t.Fatalf("Collection %q: Status %d, %v", roh, a.Status, err)
	}
	modus := string(ast.Blaettern.Modus)
	if modus == "" {
		modus = "offset"
	}
	pagingModusKopf(u.t, a, modus)
	anzahlLesen := 1
	if modus == "snapshot" && ast.Blaettern.Token != "" {
		anzahlLesen = 0
	}
	if u.p.anzahl("Entities.ListSet") != anzahlLesen || u.p.anzahl("Coverage.Get") != anzahlLesen {
		u.t.Errorf("Collection las Bestand/Coverage nicht genau einmal: %v", u.p.ops())
	}
	return u.letzteCollection(), lies(u.t, a)
}

func pagingQuery(t *testing.T, link string) string {
	t.Helper()
	const prefix = "https://recorder.test/basis/svc/Products?"
	raw, ok := strings.CutPrefix(link, prefix)
	if !ok {
		t.Fatalf("Folge-Link %q, erwartet Wurzel %q", link, prefix)
	}
	return raw
}

// TestOffsetFenster (P03, P04, P07-P09, P11, P15) verfolgt die gefilterte, geordnete, begrenzte und projizierte Folge.
func TestOffsetFenster(t *testing.T) {
	for _, modus := range []string{"", "paging=offset&"} {
		for _, ordnung := range []struct {
			roh string
			opt []model.Sortierung
			ids []int
		}{{"", nil, []int{2, 3, 5, 8, 10}}, {"$orderby=Name%20desc&", []model.Sortierung{{Name: "Name", Absteigend: true}}, []int{3, 5, 10, 2, 8}}} {
			for _, skip := range []int{0, 1, 4, 5, 6} {
				for _, top := range []int{0, 1, 2, 3, 7} {
					for _, methode := range []string{"GET", "HEAD"} {
						u := pagingUmg(t, 2)
						u.en.setze(setProducts, produkt(8, "A"), produkt(1, "Z"), produkt(5, "B"), produkt(2, "A"), produkt(10, "B"), produkt(3, "B"))
						m := u.mocker()
						o := model.Optionen{Filter: idGroesser("1"), OrderBy: ordnung.opt, Select: &model.SelectOption{Namen: []string{"Name"}},
							Count: model.WahrOption{Gesetzt: true, Wert: true}, Top: model.ZahlOption{Gesetzt: true, Wert: top}, Skip: model.ZahlOption{Gesetzt: true, Wert: skip}}
						basis := modus + ordnung.roh + fmt.Sprintf("$filter=Id%%20gt%%201&$skip=%d&$top=%d&$select=Name&$inlinecount=allpages", skip, top)
						fenster := ordnung.ids[min(skip, len(ordnung.ids)):]
						fenster = fenster[:min(top, len(fenster))]
						roh := basis
						for pos := 0; ; pos += 2 {
							c, body := pagingCollection(u, m, methode, roh, o)
							wieder, body2 := pagingCollection(u, m, methode, roh, o)
							if !reflect.DeepEqual(c, wieder) || !slices.Equal(body, body2) || methode == "HEAD" && len(body) != 0 {
								t.Fatalf("Seite nicht wiederholbar oder HEAD-Body: %q", roh)
							}
							ende := min(pos+2, len(fenster))
							var want []string
							for _, id := range fenster[pos:ende] {
								want = append(want, strconv.Itoa(id))
							}
							if ids(c.Entities) != strings.Join(want, ",") || c.Anzahl != (model.Anzahl{Vorhanden: true, Wert: 5}) || !slices.Equal(c.Auswahl, []string{"Name"}) {
								t.Fatalf("Fenster %v an %d: %s, count %+v, Auswahl %v; erwartet %v", fenster, pos, ids(c.Entities), c.Anzahl, c.Auswahl, want)
							}
							for _, entity := range c.Entities {
								wantName := map[string]string{"2": "A", "3": "B", "5": "B", "8": "A", "10": "B"}[entity.Schluessel]
								if namenVon(entity) != "Name" || len(entity.Properties) != 1 || entity.Properties[0].Wert.Text != wantName {
									t.Errorf("Projektion an %s: %+v", roh, entity.Properties)
								}
							}
							if ende == len(fenster) {
								if c.FolgeLink != "" {
									t.Fatalf("Link am Ende des Fensters: %s", c.FolgeLink)
								}
								break
							}
							roh = pagingQuery(t, c.FolgeLink)
							if !strings.HasPrefix(roh, basis+"&$skiptoken=") || strings.Count(roh, "$skiptoken=") != 1 {
								t.Fatalf("Folgequery %q", roh)
							}
						}
					}
				}
			}
		}
	}
}

// TestOffsetOhneCount prüft die explizite Abwahl des Count-Glieds auf jeder Seite, auch im leeren Fenster.
func TestOffsetOhneCount(t *testing.T) {
	for _, methode := range []string{"GET", "HEAD"} {
		for _, modus := range []string{"", "paging=offset&"} {
			for _, leer := range []bool{false, true} {
				u := pagingUmg(t, 1)
				m := u.mocker()
				roh := modus + "$inlinecount=none"
				o := model.Optionen{Count: model.WahrOption{Gesetzt: true}}
				want := []string{"1", "2", "3"}
				if leer {
					roh += "&$top=0"
					o.Top = model.ZahlOption{Gesetzt: true}
					want = []string{""}
				}
				for i, id := range want {
					c, body := pagingCollection(u, m, methode, roh, o)
					if c.Anzahl.Vorhanden || ids(c.Entities) != id || (c.FolgeLink != "") != (i+1 < len(want)) || methode == "HEAD" && len(body) != 0 {
						t.Fatalf("%s Seite %d von %q: %s, Count %+v, Link %q", methode, i, roh, ids(c.Entities), c.Anzahl, c.FolgeLink)
					}
					if c.FolgeLink != "" {
						roh = pagingQuery(t, c.FolgeLink)
					}
				}
			}
		}
	}
}

// TestOffsetSeitengroessen (P05/P06) prüft 0, G-1, G, G+1 und 2G, die Dienstgröße 1000 und die Anfragegröße in beiden Richtungen.
func TestOffsetSeitengroessen(t *testing.T) {
	for _, dienst := range []int{2, 1000} {
		for _, anfrage := range []int{0, 1, 2, 3, 1000} {
			g, roh := dienst, ""
			if anfrage != 0 {
				g, roh = anfrage, "customPageSize="+strconv.Itoa(anfrage)
			}
			for _, n := range []int{0, g - 1, g, g + 1, 2 * g} {
				u := pagingUmg(t, dienst)
				var es []model.EntityState
				for i := n; i > 0; i-- {
					es = append(es, produkt(i, "A"))
				}
				u.en.setze(setProducts, es...)
				m := u.mocker()
				c, _ := pagingCollection(u, m, "GET", roh, model.Optionen{})
				if len(c.Entities) != min(g, n) || (c.FolgeLink != "") != (n > g) {
					t.Fatalf("Dienst %d, Anfrage %d, Bestand %d: Seite %d, Link %q", dienst, anfrage, n, len(c.Entities), c.FolgeLink)
				}
				if c.FolgeLink != "" {
					c, _ = pagingCollection(u, m, "GET", pagingQuery(t, c.FolgeLink), model.Optionen{})
					if len(c.Entities) != n-g || c.FolgeLink != "" || c.Entities[0].Schluessel != strconv.Itoa(g+1) {
						t.Fatalf("Rest Dienst %d, Anfrage %d, Bestand %d: %d, %q", dienst, anfrage, n, len(c.Entities), c.FolgeLink)
					}
				}
			}
		}
	}
}

// TestOffsetBestandswechsel (P10/P14) verwendet denselben Mocker und denselben Folgeverweis, nachdem Entities geändert wurden.
func TestOffsetBestandswechsel(t *testing.T) {
	u := pagingUmg(t, 2)
	m := u.mocker()
	c, _ := pagingCollection(u, m, "GET", "", model.Optionen{})
	q := pagingQuery(t, c.FolgeLink)
	for _, idsNeu := range [][]int{{0, 1, 2, 3, 4}, {1, 2}, {1}, {}} {
		var es []model.EntityState
		for _, id := range idsNeu {
			es = append(es, produkt(id, "A"))
		}
		u.en.setze(setProducts, es...)
		c, _ = pagingCollection(u, m, "GET", q, model.Optionen{})
		want := ""
		if len(idsNeu) > 2 {
			want = "2,3"
		}
		if ids(c.Entities) != want || (c.FolgeLink != "") != (len(idsNeu) > 4) {
			t.Fatalf("Bestand %v: %s, Link %q", idsNeu, ids(c.Entities), c.FolgeLink)
		}
	}
}

func pagingTokenNamen() []string { return pagingNamen("$skiptoken") }

// pagingNamen bildet das kartesische Produkt der wörtlichen und einmal prozentkodierten Zeichen des Namens.
func pagingNamen(wort string) []string {
	namen := []string{""}
	for _, c := range []byte(wort) {
		escape := fmt.Sprintf("%%%02X", c)
		formen := []string{string(c), escape}
		if klein := strings.ToLower(escape); klein != escape {
			formen = append(formen, klein)
		}
		var erweitert []string
		for _, name := range namen {
			for _, form := range formen {
				erweitert = append(erweitert, name+form)
			}
		}
		namen = erweitert
	}
	return namen
}

// TestOffsetFolgeSegmente (P12) hält die rohen übrigen Optionen samt Leersegmenten für jede Position des alten Tokennamens.
func TestOffsetFolgeSegmente(t *testing.T) {
	segmente := []string{"", "$filter=Id%20gt%200", "$orderby=Id", "$select=Name", "$top=9", "$skip=0", "$inlinecount=allpages", "$format=json", "paging=offset", "customPageSize=1", "sap-client=00%31", "sap-raute=a#b", "sap-escape=a%23b", "sap-language=DE", "sap-flag", "sap-x=%2b+%2B", "", ""}
	basis := strings.Join(segmente, "&")
	o := model.Optionen{Filter: idGroesser("0"), OrderBy: []model.Sortierung{{Name: "Id"}}, Select: &model.SelectOption{Namen: []string{"Name"}}, Top: model.ZahlOption{Gesetzt: true, Wert: 9}, Count: model.WahrOption{Gesetzt: true, Wert: true}}
	namen := pagingTokenNamen()
	if len(namen) != 5184 || len(segmente)+1 != 19 {
		t.Fatalf("Token-Namen %d und Positionen %d, erwartet 5184 und 19", len(namen), len(segmente)+1)
	}
	gesehen := make(map[string]bool, len(namen))
	for _, name := range namen {
		dekodiert, err := url.PathUnescape(name)
		if err != nil || dekodiert != "$skiptoken" || gesehen[name] {
			t.Fatalf("Token-Namensform %q: %q, %v", name, dekodiert, err)
		}
		gesehen[name] = true
	}
	parallel := make(chan struct{}, 2)
	for i := 0; i <= len(segmente); i++ {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			t.Parallel()
			parallel <- struct{}{}
			t.Cleanup(func() { <-parallel })
			u := pagingUmg(t, 1)
			t.Cleanup(u.journalAbschnitt)
			u.en.setze(setProducts, produkt(4, "D"), produkt(3, "C"), produkt(2, "B"), produkt(1, "A"))
			m := u.mocker()
			c, _ := pagingCollection(u, m, "GET", basis, o)
			q := pagingQuery(t, c.FolgeLink)
			prefix := basis + "&$skiptoken="
			token, ok := strings.CutPrefix(q, prefix)
			if !ok || token == "" {
				t.Fatalf("Folgequery %q, erwartet Präfix %q", q, prefix)
			}
			zweite, _ := pagingCollection(u, m, "GET", q, o)
			if ids(zweite.Entities) != "2" || !strings.HasPrefix(pagingQuery(t, zweite.FolgeLink), prefix) {
				t.Fatalf("Zweite Seite: %+v", zweite)
			}
			for j, name := range namen {
				roh := strings.Join(slices.Insert(slices.Clone(segmente), i, name+"="+token), "&")
				seite, _ := pagingCollection(u, m, "GET", roh, o)
				if !reflect.DeepEqual(seite, zweite) || strings.Count(seite.FolgeLink, "$skiptoken=") != 1 {
					t.Fatalf("Token %s an %d: Seite %s, Link %q", name, i, ids(seite.Entities), seite.FolgeLink)
				}
				if (j+1)%128 == 0 {
					u.journalAbschnitt()
				}
			}
		})
	}
}

func pagingFehler(t *testing.T, u *umg, a inbound.Antwort, err error, code model.Code, ort string) {
	t.Helper()
	f := erwarteFehler(t, "Paging", err, code)
	if f == nil {
		return
	}
	ops := u.p.ops()
	verboten := []string{"Coverage.Get", "Entities.ListSet", "Entities.Get", "Schreiber.SchreibeCollection", "Schreiber.SchreibeEntity", "Schreiber.SchreibeAnzahl"}
	if !reflect.DeepEqual(a, inbound.Antwort{}) || slices.ContainsFunc(ops, func(op string) bool { return slices.Contains(verboten, op) }) {
		t.Errorf("Abweisung: Antwort %v, Portaufrufe %v", a, ops)
	}
	if ort == "" {
		return
	}
	if code == model.CodeE6006 {
		var k *model.KompatFehler
		if f.Status != 501 || !errors.As(err, &k) || k.Ursache != model.KompatOption || k.Ort != ort {
			t.Errorf("Kompatibilität: %v, erwartet option an %s", f.Ursache, ort)
		}
	} else {
		var uf *model.URLFehler
		if f.Status != 400 || !errors.As(err, &uf) || uf.Ursache != model.URLWert || uf.Ort != ort {
			t.Errorf("Token: %v, erwartet wert an %s", f.Ursache, ort)
		}
	}
}

// TestOffsetToken (P13) prüft Ursprung, Prüfsumme, Position und jede Bindungsachse am Dienstport.
func TestOffsetToken(t *testing.T) {
	u := pagingUmg(t, 1)
	m := u.mocker()
	segmente := []string{"customPageSize=1", "$select=Id", "$filter=Id%20gt%200", "$orderby=Id", "$top=9", "$skip=0",
		"$inlinecount=allpages", "$format=json", "sap-x=a", "sap-y=b", "paging=offset"}
	alternativen := []string{"customPageSize=2", "$select=Name", "$filter=Id%20gt%201", "$orderby=Name", "$top=8", "$skip=1",
		"$inlinecount=none", "$format=application/json", "sap-x=%61", "sap-y=c", "paging=%6Fffset"}
	basis := strings.Join(segmente, "&")
	ortEnde := "query/" + strconv.Itoa(len(segmente)+1)
	o := model.Optionen{Select: &model.SelectOption{Namen: []string{"Id"}}}
	c, _ := pagingCollection(u, m, "GET", basis, o)
	q := pagingQuery(t, c.FolgeLink)
	token := strings.TrimPrefix(q, basis+"&$skiptoken=")
	check := func(roh string, dienst *mock.Mocker, ort string) {
		a, err := pagingRufe(u, dienst, "GET", roh, pagingURL(t, model.RessourceMenge, setProducts, roh, o))
		pagingFehler(t, u, a, err, model.CodeE6005, ort)
	}
	if len(segmente) != 11 || len(alternativen) != len(segmente) {
		t.Fatalf("Bindungsoptionen %d, Alternativen %d, erwartet je 11", len(segmente), len(alternativen))
	}
	for i, alternative := range alternativen {
		geandert := slices.Clone(segmente)
		geandert[i] = alternative
		check(strings.Join(geandert, "&")+"&%24skiptoken="+token, m, ortEnde)
	}
	paare := 0
	for i := range segmente {
		for j := i + 1; j < len(segmente); j++ {
			paare++
			geandert := slices.Clone(segmente)
			geandert[i], geandert[j] = geandert[j], geandert[i]
			check(strings.Join(geandert, "&")+"&%24skiptoken="+token, m, ortEnde)
		}
	}
	if paare != 55 {
		t.Errorf("%d Positionspaare, erwartet 55", paare)
	}
	check(basis+"&&%24skiptoken="+token, m, ortEnde)
	check("$skiptoken=x", m, "query/1")
	for _, tok := range []string{"A", "AbCd", token[:len(token)-1], "A" + token[1:]} {
		check(basis+"&$skiptoken="+tok, m, ortEnde)
	}
	// Die Prüfsumme bleibt beim Bearbeiten der Position unverändert; eine andere gültige Zahl ohne passenden Ursprung wird abgewiesen.
	daten, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(daten) <= sha256.Size {
		t.Fatalf("Ausgabe des Tokens nicht lesbar: %v", err)
	}
	text := string(daten[:len(daten)-sha256.Size])
	pos := strings.LastIndexByte(text, ':') + 1
	for _, wert := range []string{"2", "-1", "1.5", "9223372036854775808", "", "01"} {
		roh := []byte(text[:pos] + wert)
		if wert == "2" {
			roh = append(roh, daten[len(daten)-sha256.Size:]...)
		} else {
			sum := sha256.Sum256(roh)
			roh = append(roh, sum[:]...)
		}
		check("%24skiptoken="+base64.RawURLEncoding.EncodeToString(roh)+"&"+basis, m, "query/1")
	}
	for _, modus := range []string{"cursor", "snapshot"} {
		roh := []byte(strings.Replace(text, "offset:", modus+":", 1))
		sum := sha256.Sum256(roh)
		check(basis+"&$skiptoken="+base64.RawURLEncoding.EncodeToString(append(roh, sum[:]...)), m, ortEnde)
	}
	u.k.Dienste[0].ID = "fremd"
	u.ws.setze(model.Workspace{ID: wsID, ServiceID: "fremd", BaselineSnapshotID: baselineID})
	u.md.setze(model.Service{ID: "fremd", MetadataBlob: metaRef})
	check(q, u.mocker(), ortEnde)
}

// TestOffsetTokenOrte prüft ungültige aber syntaktisch lesbare Token je Methode, Segmentzahl und Tokenposition. Die gültige
// Seite derselben Bindung ist zuvor tatsächlich ausgegeben und an der untersuchten Position wieder aufgerufen worden.
func TestOffsetTokenOrte(t *testing.T) {
	for _, methode := range []string{"GET", "HEAD"} {
		for n := 1; n <= 65; n++ {
			t.Run(fmt.Sprintf("%s_%d", methode, n), func(t *testing.T) {
				t.Parallel()
				u := pagingUmg(t, 1)
				m := u.mocker()
				for pos := range n {
					if n == 65 && pos != 64 {
						continue
					}
					pruefeOffsetTokenOrt(t, u, m, methode, n, pos)
				}
			})
		}
	}
}

func pruefeOffsetTokenOrt(t *testing.T, u *umg, m *mock.Mocker, methode string, n, pos int) {
	t.Helper()
	seg := pagingOrtSegmente(n)
	basis := strings.Join(slices.Delete(slices.Clone(seg), 2*pos, 2*pos+1), "&")
	c, _ := pagingCollection(u, m, methode, basis, model.Optionen{})
	q := pagingQuery(t, c.FolgeLink)
	_, token, ok := strings.Cut(q, "$skiptoken=")
	if !ok || token == "" {
		t.Fatalf("Token aus Query %q fehlt", q)
	}
	namen := []string{"$skiptoken"}
	if n < 65 {
		namen = append(namen, "%24skiptoken")
	}
	falsch := pagingFalscheToken(t, token)
	for _, name := range namen {
		seg[2*pos] = name + "=" + token
		seite, _ := pagingCollection(u, m, methode, strings.Join(seg, "&"), model.Optionen{})
		if ids(seite.Entities) != "2" || seite.FolgeLink == "" {
			t.Fatalf("Token an %s führt nicht zur zweiten Seite", pagingOrt(pos))
		}
		for _, wert := range falsch {
			seg[2*pos] = name + "=" + wert
			roh := strings.Join(seg, "&")
			a, err := pagingRufe(u, m, methode, roh, pagingURL(t, model.RessourceMenge, setProducts, roh, model.Optionen{}))
			pagingFehler(t, u, a, err, model.CodeE6005, pagingOrt(pos))
		}
	}
}

// pagingFalscheToken erzeugt Klassen aus demselben tatsächlich ausgegebenen Token: Struktur, Prüfsumme, Dienst-, Modus- und
// Querybindung sowie ungültige oder nicht kanonisch darstellbare Position. Jede Form bleibt im Alphabet des URL-Lesers.
func pagingFalscheToken(t *testing.T, token string) []string {
	t.Helper()
	daten, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(daten) <= sha256.Size {
		t.Fatalf("Ausgabetoken nicht lesbar: %v", err)
	}
	text := string(daten[:len(daten)-sha256.Size])
	pos := strings.LastIndexByte(text, ':') + 1
	bindung := strings.LastIndexByte(text[:pos-1], ':') + 1
	neu := func(text string) string {
		b := []byte(text)
		summe := sha256.Sum256(b)
		return base64.RawURLEncoding.EncodeToString(append(b, summe[:]...))
	}
	// Ein fremder Query-Fingerabdruck mit passender Prüfsumme und gültiger Position.
	andere := sha256.Sum256([]byte("sap-anderer=x&"))
	falsch := []string{"A", "Abc", "-_aZ", token[:len(token)-1], neu(strings.Replace(text, fmt.Sprintf("%q", dienstID), `"fremd"`, 1)),
		neu(strings.Replace(text, "offset:", "cursor:", 1)), neu(strings.Replace(text, "offset:", "snapshot:", 1)),
		neu(text[:bindung] + fmt.Sprintf("%x", andere) + text[pos-1:]), strings.Repeat("A", 16384)}
	// Gültige Bindung mit veränderter Prüfsumme und geänderter Position bei unveränderter Prüfsumme.
	geandert := slices.Clone(daten)
	geandert[len(geandert)-1] ^= 1
	falsch = append(falsch, base64.RawURLEncoding.EncodeToString(geandert), base64.RawURLEncoding.EncodeToString(append([]byte(text[:pos]+"2"), daten[len(daten)-sha256.Size:]...)))
	for _, position := range []string{"-1", "1.5", "9223372036854775808", "", "01"} {
		falsch = append(falsch, neu(text[:pos]+position))
	}
	return falsch
}

// TestOffsetTokenRang (P13) hält die URL-Lesefehler beider Reihenfolgen vor Workspace und Tokendeutung;
// ein gelesener ursprungsloser Token erreicht zunächst die Workspace-Prüfung.
func TestOffsetTokenRang(t *testing.T) {
	u := pagingUmg(t, 1)
	u.ws.entferne(wsID)
	m := u.mocker()
	const q = "$skiptoken=x"
	a, err := pagingRufe(u, m, "GET", q, pagingURL(t, model.RessourceMenge, setProducts, q, model.Optionen{}))
	pagingFehler(t, u, a, err, model.CodeE7001, "")
	if u.p.anzahl("Workspaces.Get") != 1 {
		t.Error("Workspace fehlt vor Tokendeutung")
	}
	for _, fall := range []struct{ roh, ort string }{
		{"$count=true", "query/1"},
		{"$count=true&$skiptoken=x", "query/1"},
		{"$skiptoken=x&$count=true", "query/2"},
	} {
		u.p.leeren()
		u.c.url.f = func(string, string) (model.ODataURL, error) {
			return model.ODataURL{}, &model.KompatFehler{Ursache: model.KompatOption, Ort: fall.ort}
		}
		an := anfrage("GET", dienstRoot+"/Products")
		an.RawQuery = fall.roh
		a, err := m.Mock(u.ctx, an)
		pagingFehler(t, u, a, err, model.CodeE6006, fall.ort)
		if u.p.anzahl("Workspaces.Get") != 0 {
			t.Error("Workspace vor URL-Fehler gelesen")
		}
	}
}

// TestOffsetWeitereModi (P02) führt die 64 nichtleeren Segmentpositionen je Methode für Snapshot. Ein Token kann vor oder hinter dem
// Modus stehen, wenn an der jeweiligen Seite ein Platz frei ist. Leersegmente zählen bei der Ortsermittlung nicht mit.
func TestOffsetWeitereModi(t *testing.T) {
	for _, methode := range []string{"GET", "HEAD"} {
		for _, modus := range []string{"snapshot"} {
			pruefeModusRang(t, methode, "paging="+modus, "query/1")
			for _, token := range []string{"", "&$skiptoken=A", "&$skiptoken=-_aZ"} {
				pruefeModusRang(t, methode, "sap-x=a&%70aging="+modus+token, "query/2")
			}
			pruefeModusSyntaxrang(t, methode, "paging="+modus+"&$skiptoken=+", "query/2")
			for pos := range 64 {
				t.Run(fmt.Sprintf("%s_%s_%d", methode, modus, pos+1), func(t *testing.T) {
					segmente := make([]string, 64)
					for i := range segmente {
						segmente[i] = "sap-x=a"
					}
					segmente[pos] = "%70aging=" + modus
					ort := "query/" + strconv.Itoa(pos+1)
					pruefeModusRang(t, methode, strings.Join(segmente, "&&"), ort)
					for _, tokenPos := range []int{0, len(segmente) - 1} {
						if tokenPos == pos {
							continue
						}
						for _, token := range []string{"A", "-_aZ"} {
							segmente[tokenPos] = "$skiptoken=" + token
							pruefeModusRang(t, methode, strings.Join(segmente, "&&"), ort)
						}
						segmente[tokenPos] = "$skiptoken=+"
						pruefeModusSyntaxrang(t, methode, strings.Join(segmente, "&&"), "query/"+strconv.Itoa(tokenPos+1))
						segmente[tokenPos] = "sap-x=a"
					}
				})
			}
		}
	}
}

// pruefeModusRang hält die Abweisung nach syntaktischer URL, Workspace, Metadaten und Set und vor Coverage und Tokendeutung.
func pruefeModusRang(t *testing.T, methode, roh, ort string) {
	t.Helper()
	for _, rang := range []struct {
		code model.Code
		ort  string
		bau  func(*umg, *model.ODataURL)
	}{
		{model.CodeE6006, ort, func(u *umg, _ *model.ODataURL) {
			u.k.StrictCoverage = true
			u.co.setze(baselineID, setProducts, model.CoveragePartial)
		}},
		{model.CodeE7001, "", func(u *umg, _ *model.ODataURL) { u.ws.entferne(wsID) }},
		{model.CodeE5004, "", func(u *umg, _ *model.ODataURL) { u.ws.setze(model.Workspace{ID: wsID, ServiceID: "fremd"}) }},
		{model.CodeE6004, "", func(u *umg, _ *model.ODataURL) { u.md.setze(model.Service{ID: dienstID}) }},
		{model.CodeE6004, "", func(u *umg, _ *model.ODataURL) {
			u.p.setzeFehler("MetadatenCodec.ParseMetadata", model.ErrMetadatenUngueltig)
		}},
		{model.CodeE6008, "", func(_ *umg, ast *model.ODataURL) { ast.Ressource.EntitySet = "Unbekannt" }},
	} {
		u := pagingUmg(t, 1)
		ast := pagingURL(t, model.RessourceMenge, setProducts, roh, model.Optionen{})
		rang.bau(u, &ast)
		a, err := pagingRufe(u, u.mocker(), methode, roh, ast)
		pagingFehler(t, u, a, err, rang.code, rang.ort)
	}
}

// pruefeModusSyntaxrang gibt den Fehler des URL-Lesers am Token vor Workspace und Coverage weiter.
func pruefeModusSyntaxrang(t *testing.T, methode, roh, ort string) {
	t.Helper()
	u := pagingUmg(t, 1)
	u.ws.entferne(wsID)
	u.c.url.f = func(string, string) (model.ODataURL, error) {
		return model.ODataURL{}, &model.URLFehler{Ursache: model.URLWert, Ort: ort}
	}
	a := anfrage(methode, dienstRoot+"/Products")
	a.RawQuery = roh
	antwort, err := u.rufe(a)
	pagingFehler(t, u, antwort, err, model.CodeE6005, ort)
	if u.p.anzahl("Workspaces.Get") != 0 {
		t.Error("Workspace vor URL-Fehler gelesen")
	}
}

// TestPagingRessourcen (P16) führt alle Paging-Optionen an allen anderen Ressourcen, einschließlich jeder Reihenfolge.
func TestPagingRessourcen(t *testing.T) {
	for _, methode := range []string{"GET", "HEAD"} {
		pruefePagingEntityAuswahl(t, methode)
		for _, modus := range []string{"offset", "cursor", "snapshot"} {
			optionen := []string{"%24skiptoken=A", "%70aging=" + modus, "custom%50ageSize=1"}
			for _, i := range []int{0, 1, 2} {
				for _, j := range []int{0, 1, 2} {
					qs := []string{optionen[i]}
					if j != i {
						qs = append(qs, optionen[j])
						qs = append(qs, optionen[3-i-j])
					}
					for laenge := 1; laenge <= len(qs); laenge++ {
						q := qs[:laenge]
						roh := "sap-x=x&&" + strings.Join(q, "&")
						for _, art := range []model.RessourcenArt{model.RessourceEntity, model.RessourceAnzahl, model.RessourceMetadaten} {
							u := pagingUmg(t, 1)
							o := model.Optionen{}
							if art == model.RessourceAnzahl {
								o.Filter = idGroesser("1")
							}
							ast := pagingURL(t, art, setProducts, roh, o)
							a, err := pagingRufe(u, u.mocker(), methode, roh, ast)
							if art == model.RessourceEntity {
								pagingFehler(t, u, a, err, model.CodeE6006, "query/2")
								continue
							}
							if art == model.RessourceAnzahl && ast.Blaettern.Token != "" {
								ort := "query/" + strconv.Itoa(slices.Index(q, optionen[0])+2)
								pagingFehler(t, u, a, err, model.CodeE6006, ort)
								continue
							}
							if err != nil || a.Status != 200 {
								t.Fatalf("Ressource %v und %s: %v", art, roh, err)
							}
							pagingKopf(t, a, false)
							lies(t, a)
							if u.p.anzahl("Schreiber.SchreibeCollection") != 0 {
								t.Error("Collection-Schreiber an anderer Ressource")
							}
							if art == model.RessourceAnzahl && u.letzteAnzahl() != 2 {
								t.Error("Anzahl durch Paging verändert")
							}
						}
					}
				}
			}
		}
		for _, o := range []string{"paging=offset", "$skiptoken=A", "customPageSize=1"} {
			for _, keyFalsch := range []bool{false, true} {
				u := pagingUmg(t, 1)
				ast := pagingURL(t, model.RessourceEntity, setProducts, o, model.Optionen{Filter: idGroesser("1")})
				code := model.CodeE6001
				if keyFalsch {
					ast.Ressource.Schluessel = nil
					code = model.CodeE6005
				}
				a, err := pagingRufe(u, u.mocker(), methode, o, ast)
				pagingFehler(t, u, a, err, code, "")
			}
		}
	}
}

// pruefePagingEntityAuswahl führt den Erfolg ohne Auswahl, mit expliziter Propertyliste und mit Alle samt Namen. Jede
// nichtleere Teilmenge des vollständigen Product-Modells läuft in Modellreihenfolge und in umgekehrter Reihenfolge.
func pruefePagingEntityAuswahl(t *testing.T, methode string) {
	t.Helper()
	u := pagingUmg(t, 1)
	u.en.setze(setProducts, eintrag(setProducts, "1", `{"Id":1,"Name":"a","Flag":true,"Count":7,"Big":"8","Price":"2.5","Ref":"11111111-2222-3333-4444-555555555555","Day":"2020-05-06","Ts":"2020-05-06T07:08:09Z"}`, alleNamen()...))
	m := u.mocker()
	alle := alleNamen()
	if len(alle) != 9 {
		t.Fatalf("Testmodell: %d Properties statt 9", len(alle))
	}
	pruefePagingEntityAuswahlForm(t, u, m, methode, nil)
	pruefePagingEntityAuswahlForm(t, u, m, methode, &model.SelectOption{Alle: true})
	for maske := 1; maske < 1<<len(alle); maske++ {
		var namen []string
		for i, name := range alle {
			if maske&(1<<i) != 0 {
				namen = append(namen, name)
			}
		}
		ordnungen := [][]string{namen}
		if len(namen) > 1 {
			umgekehrt := slices.Clone(namen)
			slices.Reverse(umgekehrt)
			ordnungen = append(ordnungen, umgekehrt)
		}
		for _, ordnung := range ordnungen {
			for _, stern := range []bool{false, true} {
				pruefePagingEntityAuswahlForm(t, u, m, methode, &model.SelectOption{Alle: stern, Namen: slices.Clone(ordnung)})
			}
		}
	}
}

func pruefePagingEntityAuswahlForm(t *testing.T, u *umg, m *mock.Mocker, methode string, sel *model.SelectOption) {
	t.Helper()
	var auswahl []string
	want := alleNamen()
	roh := ""
	if sel != nil {
		if sel.Alle {
			auswahl = append(auswahl, "*")
		} else {
			want = slices.Clone(sel.Namen)
		}
		auswahl = append(auswahl, sel.Namen...)
		roh = "$select=" + strings.Join(auswahl, ",")
	}
	ast := pagingURL(t, model.RessourceEntity, setProducts, roh, model.Optionen{Select: sel})
	a, err := pagingRufe(u, m, methode, roh, ast)
	if err != nil || a.Status != 200 {
		t.Fatalf("Einzel-Entity %s %q: %d, %v", methode, roh, a.Status, err)
	}
	pagingKopf(t, a, false)
	if body := lies(t, a); methode == "HEAD" && len(body) != 0 {
		t.Error("HEAD Einzel-Entity mit Body")
	}
	e := u.letzteEntity()
	var namen []string
	for _, p := range e.Entity.Properties {
		namen = append(namen, p.Name)
	}
	if !slices.Equal(slices.Sorted(slices.Values(namen)), slices.Sorted(slices.Values(want))) || e.Entity.Schluessel != "1" || !slices.Equal(e.Auswahl, auswahl) {
		t.Errorf("Einzel-Entity %s %q: Schlüssel %q, Properties %v, Auswahl %v; erwartet %v und %v", methode, roh, e.Entity.Schluessel, namen, e.Auswahl, want, auswahl)
	}
	if u.p.anzahl("Entities.Get") != 1 || u.p.anzahl("Coverage.Get") != 0 || u.p.anzahl("Entities.ListSet") != 0 || u.p.anzahl("Schreiber.SchreibeCollection") != 0 || u.p.anzahl("Schreiber.SchreibeAnzahl") != 0 {
		t.Errorf("Einzel-Entity %s: %v", methode, u.p.ops())
	}
}

// TestPagingEntityPartialAuswahl hält SPEC-196 Nr. 7 e bei aktivem Paging: der vorhandene partial-Eintrag lässt seine
// bekannten Properties unabhängig von Set-Coverage und STRICT_COVERAGE lesen. Der Erfolgsweg und die anderen Auswahlformen
// tragen keinen Paging-Kopf (SPEC-177 Nr. 8).
func TestPagingEntityPartialAuswahl(t *testing.T) {
	for _, methode := range []string{"GET", "HEAD"} {
		for _, strict := range []bool{false, true} {
			for _, status := range model.AlleCoverageStatus() {
				u := pagingUmg(t, 1)
				u.k.StrictCoverage = strict
				u.co.setze(baselineID, setProducts, status)
				e := eintrag(setProducts, "1", `{"Id":1,"Name":"a"}`, "Id", "Name")
				e.Completeness = model.EntityPartial
				u.en.setze(setProducts, e)
				m := u.mocker()
				for _, namen := range [][]string{{"Id"}, {"Name"}, {"Id", "Name"}, {"Name", "Id"}} {
					pruefePagingEntityAuswahlForm(t, u, m, methode, &model.SelectOption{Namen: namen})
				}
				for _, f := range []struct {
					roh string
					sel *model.SelectOption
				}{
					{"", nil}, {"$select=*", &model.SelectOption{Alle: true}}, {"$select=*,Name", &model.SelectOption{Alle: true, Namen: []string{"Name"}}},
					{"$select=Flag", &model.SelectOption{Namen: []string{"Flag"}}}, {"$select=Id,Flag", &model.SelectOption{Namen: []string{"Id", "Flag"}}},
				} {
					pruefePagingEntityPartialFehler(t, u, m, methode, f.roh, f.sel)
				}
			}
		}
	}
}

func pruefePagingEntityPartialFehler(t *testing.T, u *umg, m *mock.Mocker, methode, roh string, sel *model.SelectOption) {
	t.Helper()
	ast := pagingURL(t, model.RessourceEntity, setProducts, roh, model.Optionen{Select: sel})
	a, err := pagingRufe(u, m, methode, roh, ast)
	f := erwarteFehler(t, "partial-Entity", err, model.CodeE6003)
	if f == nil || f.Status != 422 || !reflect.DeepEqual(a, inbound.Antwort{}) || u.p.anzahl("Entities.Get") != 1 || u.p.anzahl("Coverage.Get") != 0 || u.p.anzahl("Entities.ListSet") != 0 || u.p.anzahl("Schreiber.SchreibeEntity") != 0 || u.p.anzahl("Schreiber.SchreibeCollection") != 0 || u.p.anzahl("Schreiber.SchreibeAnzahl") != 0 {
		t.Errorf("partial-Entity %s %q: Antwort %v, Fehler %v, Aufrufe %v", methode, roh, a, err, u.p.ops())
	}
	pagingKopf(t, a, false)
}

// pagingOrtSegmente bildet n nichtleere Querysegmente mit Leersegmenten dazwischen. Die Position eines nichtleeren Segments
// ist sein Index/2+1; das Zusatzbudget erlaubt das 65. Segment nur als kanonisches letztes Token.
func pagingOrtSegmente(n int) []string {
	segmente := make([]string, 2*n-1)
	for i := 0; i < len(segmente); i += 2 {
		segmente[i] = "sap-x=x"
	}
	return segmente
}

func pagingOrt(pos int) string { return "query/" + strconv.Itoa(pos+1) }

// TestPagingRessourcenOrte führt den Entity- und den Anzahl-Aufrufort über alle erreichbaren Kombinationen von Segmentzahl
// und nichtleerer Position (SPEC-160 Nr. 4, SPEC-173 Nr. 12, SPEC-177 Nr. 9). Bei 65 gilt nur das letzte kanonische Token.
func TestPagingRessourcenOrte(t *testing.T) {
	formen := []string{"paging=offset", "paging=cursor", "paging=snapshot", "%70aging=offset", "%70aging=cursor", "%70aging=snapshot",
		"customPageSize=1", "customPageSize=1000", "custom%50ageSize=1", "custom%50ageSize=1000", "$skiptoken=A", "$skiptoken=-_aZ", "%24skiptoken=A", "%24skiptoken=-_aZ"}
	for _, methode := range []string{"GET", "HEAD"} {
		for n := 1; n <= 65; n++ {
			t.Run(fmt.Sprintf("%s_%d", methode, n), func(t *testing.T) {
				u := pagingUmg(t, 1)
				u.k.StrictCoverage = true
				m := u.mocker()
				segmente := pagingOrtSegmente(n)
				for pos := range n {
					for _, form := range formen {
						if n == 65 && (pos != 64 || !strings.HasPrefix(form, "$skiptoken=")) {
							continue
						}
						segmente[2*pos] = form
						roh := strings.Join(segmente, "&")
						tokenOrt := ""
						if strings.Contains(form, "skiptoken=") {
							tokenOrt = pagingOrt(pos)
						}
						pruefePagingRessourceOrt(t, u, m, methode, roh, pagingOrt(pos), tokenOrt)
						if n >= 64 {
							pruefePagingEntityVorrang(t, u, m, methode, segmente, pos)
						}
						segmente[2*pos] = "sap-x=x"
					}
				}
			})
		}
	}
}

func pruefePagingRessourceOrt(t *testing.T, u *umg, m *mock.Mocker, methode, roh, entityOrt, tokenOrt string) {
	t.Helper()
	u.co.setze(baselineID, setProducts, model.CoveragePartial)
	a, err := pagingRufe(u, m, methode, roh, pagingURL(t, model.RessourceEntity, setProducts, roh, model.Optionen{}))
	pagingFehler(t, u, a, err, model.CodeE6006, entityOrt)
	if tokenOrt != "" {
		a, err := pagingRufe(u, m, methode, roh, pagingURL(t, model.RessourceAnzahl, setProducts, roh, model.Optionen{}))
		pagingFehler(t, u, a, err, model.CodeE6006, tokenOrt)
		return
	}
	u.co.setze(baselineID, setProducts, model.CoverageComplete)
	a, err = pagingRufe(u, m, methode, roh, pagingURL(t, model.RessourceAnzahl, setProducts, roh, model.Optionen{}))
	if err != nil || a.Status != 200 {
		t.Fatalf("Anzahl %s %q: %d, %v", methode, roh, a.Status, err)
	}
	pagingKopf(t, a, false)
	if body := lies(t, a); methode == "HEAD" && len(body) != 0 {
		t.Error("HEAD Anzahl mit Body")
	}
	if u.letzteAnzahl() != 3 || u.p.anzahl("Coverage.Get") != 1 || u.p.anzahl("Entities.ListSet") != 1 || u.p.anzahl("Entities.Get") != 0 || u.p.anzahl("Schreiber.SchreibeCollection") != 0 || u.p.anzahl("Schreiber.SchreibeEntity") != 0 {
		t.Errorf("Anzahl %s %q: %v", methode, roh, u.p.ops())
	}
}

// pruefePagingEntityVorrang führt Schlüssel und Filter vor der Blätteroption am Rand des Segmentbudgets.
func pruefePagingEntityVorrang(t *testing.T, u *umg, m *mock.Mocker, methode string, segmente []string, pos int) {
	t.Helper()
	q := slices.Clone(segmente)
	filterPos := 0
	if pos == 0 {
		filterPos = 2
	}
	q[filterPos] = "$filter=Id%20gt%201"
	roh := strings.Join(q, "&")
	ast := pagingURL(t, model.RessourceEntity, setProducts, roh, model.Optionen{Filter: idGroesser("1")})
	a, err := pagingRufe(u, m, methode, roh, ast)
	pagingFehler(t, u, a, err, model.CodeE6001, "")
	ast.Ressource.Schluessel = nil
	a, err = pagingRufe(u, m, methode, roh, ast)
	pagingFehler(t, u, a, err, model.CodeE6005, "")
}

// TestPagingRessourcenKonkurrierend führt die drei Optionen in jeder Reihenfolge (vorhandene Kurzqueries bleiben in
// TestPagingRessourcen) mit dem Ort der ersten betroffenen Option an jeder erreichbaren Position der vollen Query.
func TestPagingRessourcenKonkurrierend(t *testing.T) {
	for _, methode := range []string{"GET", "HEAD"} {
		for _, modus := range []string{"offset", "cursor", "snapshot"} {
			u := pagingUmg(t, 1)
			u.k.StrictCoverage = true
			m := u.mocker()
			formen := []string{"paging=" + modus, "customPageSize=1", "$skiptoken=A"}
			for i := range formen {
				for j := range formen {
					if i == j {
						continue
					}
					folge := []string{formen[i], formen[j], formen[3-i-j]}
					for _, n := range []int{2, 3} {
						maxPos := 64 - n
						if folge[n-1] == "$skiptoken=A" {
							maxPos++
						}
						for pos := 0; pos <= maxPos; pos++ {
							anzahl := 64
							if folge[n-1] == "$skiptoken=A" {
								anzahl = 65
							}
							seg := pagingOrtSegmente(anzahl)
							orte := []int{pos, anzahl - n + 1, anzahl - 1}
							if n == 2 {
								orte[1] = anzahl - 1
							}
							// Bei 65 ist die letzte Option stets das kanonische Token.
							tokenOrt := ""
							for k, form := range folge[:n] {
								seg[2*orte[k]] = form
								if form == "$skiptoken=A" {
									tokenOrt = pagingOrt(orte[k])
								}
							}
							pruefePagingRessourceOrt(t, u, m, methode, strings.Join(seg, "&"), pagingOrt(pos), tokenOrt)
						}
						pruefePagingAnzahlTokenZwischen(t, u, m, methode, folge[:n])
					}
				}
			}
		}
	}
}

// pruefePagingAnzahlTokenZwischen variiert auch die Position des für /$count allein betroffenen Tokens, wenn eine erlaubte
// Option vorausgeht. Die vorangehenden und nachfolgenden Optionen behalten ihre Reihenfolge.
func pruefePagingAnzahlTokenZwischen(t *testing.T, u *umg, m *mock.Mocker, methode string, folge []string) {
	t.Helper()
	token := slices.Index(folge, "$skiptoken=A")
	if token < 1 {
		return
	}
	for pos := token; pos < 64-(len(folge)-1-token); pos++ {
		seg := pagingOrtSegmente(64)
		for i, form := range folge {
			switch {
			case i < token:
				seg[2*i] = form
			case i == token:
				seg[2*pos] = form
			default:
				seg[2*(64-len(folge)+i)] = form
			}
		}
		pruefePagingRessourceOrt(t, u, m, methode, strings.Join(seg, "&"), "query/1", pagingOrt(pos))
	}
}

// TestPagingNew führt jede wirksame Größe samt beiden ungültigen Nachbarn an allen sechs Dienstpositionen.
func TestPagingNew(t *testing.T) {
	var bestand []model.EntityState
	for i := 1; i <= 1001; i++ {
		bestand = append(bestand, produkt(i, "A"))
	}
	for n := 1; n <= 3; n++ {
		for i := range n {
			for g := -1; g <= 1001; g++ {
				t.Run(fmt.Sprintf("%d_%d_%d", n, i, g), func(t *testing.T) {
					pruefePagingNew(t, n, i, g, bestand)
				})
			}
		}
	}
}

func pruefePagingNew(t *testing.T, n, i, g int, bestand []model.EntityState) {
	t.Helper()
	u := leseUmg(t)
	u.k.Dienste = []mock.Dienst{{ID: "a", Root: "/a"}, {ID: "b", Root: "/b", PageSize: 1}, {ID: "c", Root: "/c", PageSize: 1000, Codecs: u.c.satz(false, "4.0")}}
	u.k.Dienste = u.k.Dienste[:n]
	u.k.Dienste[i].ID, u.k.Dienste[i].Root, u.k.Dienste[i].PageSize = dienstID, dienstRoot, g
	m, err := mock.New(u.k)
	if len(u.p.ops()) != 0 || len(u.tel.Aufrufe()) != 0 {
		t.Error("New rief einen Port")
	}
	if g < 0 || g > 1000 {
		var f *inbound.Fehler
		if m != nil || !errors.Is(err, model.ErrUngueltig) || errors.As(err, &f) || strings.Contains(err.Error(), strconv.Itoa(g)) {
			t.Errorf("New mit Größe %d an %d: %v, %v", g, i, m, err)
		}
		return
	}
	if m == nil || err != nil {
		t.Fatalf("New mit Größe %d an %d: %v, %v", g, i, m, err)
	}
	// Ein Bestand mit genau einem weiteren Treffer unterscheidet den Dienstwert von jeder anderen Größe.
	want := g
	if g == 0 {
		want = 2
	}
	u.en.setze(setProducts, bestand[:max(2, g+1)]...)
	a, err := pagingRufe(u, m, "GET", "", pagingURL(t, model.RessourceMenge, setProducts, "", model.Optionen{}))
	if err != nil || a.Status != 200 {
		t.Fatalf("Dienst %d/%d, Größe %d: %v, %v", i, n, g, a.Status, err)
	}
	pagingKopf(t, a, g > 0)
	c := u.letzteCollection()
	if len(c.Entities) != want || (c.FolgeLink != "") != (g > 0) {
		t.Errorf("Dienst %d/%d, Größe %d: %d Entities, Link vorhanden %t; erwartet %d", i, n, g, len(c.Entities), c.FolgeLink != "", want)
	}
	lies(t, a)
}

// TestPagingFehlerKopf (P15) prüft den fehlenden Kopf bei jedem Fehler der Collection nach der URL-Prüfung.
func TestPagingFehlerKopf(t *testing.T) {
	for _, fall := range lesefaelle() {
		u := pagingUmg(t, 1)
		fall.bau(u)
		a, err := u.leseGET()
		if err == nil || !reflect.DeepEqual(a, inbound.Antwort{}) {
			t.Errorf("Fehler %s: %v, %v", fall.name, a, err)
		}
		pagingKopf(t, a, false)
	}
	for _, op := range []string{"Workspaces.Get", "Metadaten.Get", "Blobs.Open", "MetadatenCodec.ParseMetadata", "Coverage.Get", "Entities.ListSet", "Schreiber.SchreibeCollection"} {
		u := pagingUmg(t, 1)
		u.p.setzeFehler(op, outbound.ErrBeschaedigt)
		a, err := pagingRufe(u, u.mocker(), "GET", "", pagingURL(t, model.RessourceMenge, setProducts, "", model.Optionen{}))
		if err == nil || !reflect.DeepEqual(a, inbound.Antwort{}) {
			t.Errorf("Fehler an %s: %v, %v", op, a, err)
		}
		pagingKopf(t, a, false)
	}
	u := pagingUmg(t, 0)
	u.k.Dienste[0].Codecs = u.c.satz(false, "4.0")
	a, err := pagingRufe(u, u.mocker(), "GET", "", pagingURL(t, model.RessourceMenge, setProducts, "", model.Optionen{}))
	if err != nil || a.Status != 200 {
		t.Fatalf("Dienst ohne Paging: %v", err)
	}
	pagingKopf(t, a, false)
	if c := u.letzteCollection(); len(c.Entities) != 3 || c.FolgeLink != "" {
		t.Errorf("Collection ohne Paging: %+v", c)
	}
	lies(t, a)
}

// TestOffsetTokenPruefsumme (P13) hält die ausgegebenen SHA-256-Werte gegen unabhängig gebildete Rohbytes und trennt
// ein einzelnes leeres übriges Segment von der leeren Ausgangsquery (SPEC-177 Nr. 7).
func TestOffsetTokenPruefsumme(t *testing.T) {
	u := pagingUmg(t, 1)
	m := u.mocker()
	for _, f := range []struct{ roh, hashText string }{
		{"", ""},
		{"&", "&&"},
		{"sap-x=a%23b&&", "sap-x=a%23b&&&"},
		{"sap-client=00%31&sap-flag&sap-x=%2b+%2B", "sap-client=00%31&sap-flag&sap-x=%2b+%2B&"},
	} {
		c, _ := pagingCollection(u, m, "GET", f.roh, model.Optionen{})
		q := pagingQuery(t, c.FolgeLink)
		vals, err := url.ParseQuery(q)
		if err != nil {
			t.Fatalf("Folgequery: %v", err)
		}
		token := vals.Get("$skiptoken")
		daten, err := base64.RawURLEncoding.DecodeString(token)
		if err != nil || len(daten) <= sha256.Size {
			t.Fatalf("Token nicht lesbar: %v", err)
		}
		fingerabdruck := sha256.Sum256([]byte(f.hashText))
		want := []byte(fmt.Sprintf("offset:%q:%x:1", dienstID, fingerabdruck))
		summe := sha256.Sum256(want)
		if !slices.Equal(daten, append(want, summe[:]...)) {
			t.Errorf("Token trägt falsche Bindungsdaten oder Prüfsumme für %q", f.roh)
		}
		if f.roh == "" {
			for _, roh := range []string{"&$skiptoken=" + token, "$skiptoken=" + token + "&"} {
				a, err := pagingRufe(u, m, "GET", roh, pagingURL(t, model.RessourceMenge, setProducts, roh, model.Optionen{}))
				pagingFehler(t, u, a, err, model.CodeE6005, "query/1")
			}
		}
	}
}
