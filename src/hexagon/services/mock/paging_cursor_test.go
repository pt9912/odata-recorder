package mock_test

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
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

// cursorTokenOrakel bildet Bindung und Prüfsumme über die ausgeschriebene Positionsdarstellung.
func cursorTokenOrakel(dienst, roh, position string) string {
	finger := roh
	if roh != "" {
		finger += "&"
	}
	daten := []byte(fmt.Sprintf("cursor:%q:%x:%s", dienst, sha256.Sum256([]byte(finger)), position))
	summe := sha256.Sum256(daten)
	return base64.RawURLEncoding.EncodeToString(append(daten, summe[:]...))
}

func cursorIntPosition(id int) string {
	return fmt.Sprintf(`{"Werte":[{"Art":"int32","Text":"%d"}],"Schluessel":"%d"}`, id, id)
}

func cursorQuery(t *testing.T, set, link string) string {
	t.Helper()
	prefix := "https://recorder.test/basis/svc/" + set + "?"
	s, ok := strings.CutPrefix(link, prefix)
	if !ok {
		t.Fatalf("Folgelink %q, erwartet %q", link, prefix)
	}
	return s
}

func TestCursorFenster(t *testing.T) {
	for _, g := range []int{1, 2, 1000} {
		for _, anzahl := range []int{0, g - 1, g, g + 1, 2*g + 1} {
			for _, methode := range []string{"GET", "HEAD"} {
				for _, count := range []string{"", "none", "allpages"} {
					u := pagingUmg(t, g)
					m := u.mocker()
					var bestand []model.EntityState
					for i := anzahl; i >= 0; i-- {
						bestand = append(bestand, produkt(i, "a"))
					}
					u.en.setze(setProducts, bestand...)
					o := model.Optionen{Filter: idGroesser("0"), Select: &model.SelectOption{Namen: []string{"Name"}}, Count: model.WahrOption{Gesetzt: count != "", Wert: count == "allpages"}}
					basis := "paging=cursor&$filter=Id%20gt%200&$select=Name"
					if count != "" {
						basis += "&$inlinecount=" + count
					}
					roh := basis
					for pos := 0; ; pos += g {
						c, body := pagingCollection(u, m, methode, roh, o)
						ende := min(pos+g, anzahl)
						if c.Anzahl != (model.Anzahl{Vorhanden: count == "allpages", Wert: int64(anzahl)}) || len(c.Entities) != ende-pos || methode == "HEAD" && len(body) != 0 {
							t.Fatalf("Cursor %d/%d: %+v", pos, anzahl, c)
						}
						for i, e := range c.Entities {
							if e.Schluessel != strconv.Itoa(pos+i+1) || namenVon(e) != "Name" {
								t.Fatalf("Cursor Entity: %+v", e)
							}
						}
						if ende == anzahl {
							if c.FolgeLink != "" {
								t.Fatal("Link auf letzter Seite")
							}
							break
						}
						roh = cursorQuery(t, setProducts, c.FolgeLink)
						want := basis + "&$skiptoken=" + cursorTokenOrakel(dienstID, basis, cursorIntPosition(ende))
						if roh != want {
							t.Fatalf("Folge %q, erwartet %q", roh, want)
						}
					}
				}
			}
		}
	}
}

// TestCursorBestandswechsel führt vor, an und hinter der Position je fehlenden Eintrag, Filtertreffer und Nichttreffer.
func TestCursorBestandswechsel(t *testing.T) {
	for _, methode := range []string{"GET", "HEAD"} {
		for _, count := range []string{"", "none", "allpages"} {
			for _, mitFilter := range []bool{false, true} {
				for _, vor := range []string{"", "a", "b"} {
					for _, an := range []string{"", "a", "b"} {
						for _, hinter := range []string{"", "a", "b"} {
							pruefeCursorBestandswechsel(t, methode, count, mitFilter, [3]string{vor, an, hinter})
						}
					}
				}
			}
		}
	}
}

func pruefeCursorBestandswechsel(t *testing.T, methode, count string, mitFilter bool, zustand [3]string) {
	t.Helper()
	u := pagingUmg(t, 1)
	u.en.setze(setProducts, produkt(2, "a"), produkt(6, "a"))
	m := u.mocker()
	basis := "paging=cursor"
	o := model.Optionen{Count: model.WahrOption{Gesetzt: count != "", Wert: count == "allpages"}}
	if count != "" {
		basis += "&$inlinecount=" + count
	}
	if mitFilter {
		basis += "&$filter=Name%20eq%20%27a%27"
		o.Filter = filterOpt(nameGleich("a"))
	}
	c, _ := pagingCollection(u, m, methode, basis, o)
	if c.Anzahl.Vorhanden != o.Count.Wert || c.Anzahl.Wert != 2 || ids(c.Entities) != "2" {
		t.Fatalf("Erste Seite: %+v", c)
	}
	q := pagingQuery(t, c.FolgeLink)
	bestand := []model.EntityState{produkt(6, "a")}
	soll := []string{"6"}
	anzahl := int64(1)
	for i, id := range []int{1, 2, 4} {
		name := zustand[i]
		if name == "" {
			continue
		}
		bestand = append(bestand, produkt(id, name))
		if !mitFilter || name == "a" {
			anzahl++
			if i == 2 {
				soll = slices.Insert(soll, 0, "4")
			}
		}
	}
	u.en.setze(setProducts, bestand...)
	for i, id := range soll {
		// Die Position gilt auch in einer frisch gebauten Instanz.
		c, _ = pagingCollection(u, u.mocker(), methode, q, o)
		if ids(c.Entities) != id || c.Anzahl != (model.Anzahl{Vorhanden: o.Count.Wert, Wert: anzahl}) {
			t.Fatalf("Bestandswechsel %v, Filter %t: %+v", zustand, mitFilter, c)
		}
		if i < len(soll)-1 {
			q = pagingQuery(t, c.FolgeLink)
		} else if c.FolgeLink != "" {
			t.Fatal("Link am Ende")
		}
	}
	u.en.setze(setProducts, produkt(1, "a"))
	c, _ = pagingCollection(u, m, methode, q, o)
	if len(c.Entities) != 0 || c.Anzahl != (model.Anzahl{Vorhanden: o.Count.Wert, Wert: 1}) || c.FolgeLink != "" {
		t.Fatalf("Leere Restseite: %+v", c)
	}
}

// TestCursorFolgeSegmente führt alle einmal zu $skiptoken dekodierten Namensformen über den aktiven Cursor-Folgepfad.
func TestCursorFolgeSegmente(t *testing.T) { pruefeCursorTokenNamen(t, false) }

// TestCursorTokenFehlerNamen hält den Fehlerort je Tokennamensform und Rohposition am aktiven Cursor-Pfad.
func TestCursorTokenFehlerNamen(t *testing.T) { pruefeCursorTokenNamen(t, true) }

func pruefeCursorTokenNamen(t *testing.T, fehler bool) {
	t.Helper()
	segmente := []string{"", "$filter=Id%20gt%200", "sap-sort=Id", "$select=Name", "sap-x=9", "sap-y=0", "$inlinecount=allpages", "$format=json", "paging=cursor", "customPageSize=1", "sap-client=00%31", "sap-raute=a#b", "sap-escape=a%23b", "sap-language=DE", "sap-flag", "sap-z=%2b+%2B", "", ""}
	basis := strings.Join(segmente, "&")
	o := model.Optionen{Filter: idGroesser("0"), Select: &model.SelectOption{Namen: []string{"Name"}}, Count: model.WahrOption{Gesetzt: true, Wert: true}}
	namen := pagingTokenNamen()
	if len(namen) != 5184 || len(segmente)+1 != 19 {
		t.Fatalf("Token-Namen %d und Positionen %d", len(namen), len(segmente)+1)
	}
	token := cursorTokenOrakel(dienstID, basis, cursorIntPosition(1))
	want := basis + "&$skiptoken=" + cursorTokenOrakel(dienstID, basis, cursorIntPosition(2))
	if fehler {
		token = "A"
	}
	ast := pagingURL(t, model.RessourceMenge, setProducts, basis+"&$skiptoken="+token, o)
	for _, methode := range []string{"GET", "HEAD"} {
		u := pagingUmg(t, 1)
		m := u.mocker()
		ordinal := 0
		for pos := 0; pos <= len(segmente); pos++ {
			if pos > 0 && segmente[pos-1] != "" {
				ordinal++
			}
			for _, name := range namen {
				roh := strings.Join(slices.Insert(slices.Clone(segmente), pos, name+"="+token), "&")
				a, err := pagingRufe(u, m, methode, roh, ast)
				if fehler {
					pagingFehler(t, u, a, err, model.CodeE6005, pagingOrt(ordinal))
					if t.Failed() {
						t.Fatalf("Cursor %s, fehlerhafter Tokenname %s an Rohstelle %d (%s)", methode, name, pos, pagingOrt(ordinal))
					}
					continue
				}
				if err != nil || a.Status != 200 {
					t.Fatalf("Cursor %s, Token %s an %d: %v", methode, name, pos, err)
				}
				pagingModusKopf(t, a, "cursor")
				c := u.letzteCollection()
				if ids(c.Entities) != "2" || pagingQuery(t, c.FolgeLink) != want || c.Anzahl != (model.Anzahl{Vorhanden: true, Wert: 3}) {
					t.Fatalf("Cursor %s: Token %s an %d: %+v", methode, name, pos, c)
				}
			}
		}
	}
}

func TestCursorTokenBindung(t *testing.T) {
	u := pagingUmg(t, 1)
	m := u.mocker()
	seg := []string{"paging=cursor", "customPageSize=1", "$select=Name", "$filter=Id%20gt%200", "$inlinecount=allpages", "$format=json", "sap-x=a%23b", "", "sap-flag"}
	basis := strings.Join(seg, "&")
	o := model.Optionen{Select: &model.SelectOption{Namen: []string{"Name"}}}
	c, body := pagingCollection(u, m, "GET", basis, o)
	for _, instanz := range []*mock.Mocker{m, u.mocker()} {
		wieder, b := pagingCollection(u, instanz, "GET", basis, o)
		if !reflect.DeepEqual(c, wieder) || !slices.Equal(body, b) {
			t.Fatal("Cursor-Token bei Wiederholung verändert")
		}
	}
	token := cursorTokenOrakel(dienstID, basis, cursorIntPosition(1))
	if pagingQuery(t, c.FolgeLink) != basis+"&$skiptoken="+token {
		t.Fatal("Cursor-Token mit falscher Bindung")
	}
	for _, methode := range []string{"GET", "HEAD"} {
		for i := 0; i <= len(seg); i++ {
			for _, name := range []string{"$skiptoken", "%24skiptoken"} {
				roh := strings.Join(slices.Insert(slices.Clone(seg), i, name+"="+token), "&")
				c, _ = pagingCollection(u, m, methode, roh, o)
				if ids(c.Entities) != "2" || pagingQuery(t, c.FolgeLink) != basis+"&$skiptoken="+cursorTokenOrakel(dienstID, basis, cursorIntPosition(2)) {
					t.Fatalf("Rohsegmente: %+v", c)
				}
			}
		}
		check := func(roh, tok, set string, dienst *mock.Mocker) {
			q := roh + "&$skiptoken=" + tok
			a, err := pagingRufe(u, dienst, methode, q, pagingURL(t, model.RessourceMenge, set, q, o))
			pagingFehler(t, u, a, err, model.CodeE6005, "query/"+strconv.Itoa(len(model.QuerySegmente(roh))+1))
		}
		check(strings.Join(slices.Delete(slices.Clone(seg), 7, 8), "&"), token, setProducts, m)
		check("&"+basis, token, setProducts, m)
		check(basis+"&", token, setProducts, m)
		alternativen := []string{"%70aging=cursor", "customPageSize=%31", "$select=N%61me", "$filter=Id%20gt%20%30", "$inlinecount=allp%61ges", "$format=%6ason", "sap-x=%61%23b", "", "sap-flag="}
		if len(alternativen) != len(seg) {
			t.Fatalf("Rohsegmente %d, Alternativen %d", len(seg), len(alternativen))
		}
		for i, alternative := range alternativen {
			if alternative == seg[i] {
				continue
			}
			roh := slices.Clone(seg)
			roh[i] = alternative
			check(strings.Join(roh, "&"), token, setProducts, m)
		}
		for i := range seg {
			geandert := slices.Clone(seg)
			geandert[i] += "x"
			if i == 0 {
				geandert[i] = "paging=offset"
			}
			if i == 1 {
				geandert[i] = "customPageSize=2"
			}
			check(strings.Join(geandert, "&"), token, setProducts, m)
			for j := i + 1; j < len(seg); j++ {
				gewechselt := slices.Clone(seg)
				gewechselt[i], gewechselt[j] = gewechselt[j], gewechselt[i]
				check(strings.Join(gewechselt, "&"), token, setProducts, m)
			}
		}
		daten, err := base64.RawURLEncoding.DecodeString(token)
		if err != nil {
			t.Fatal(err)
		}
		// Die falsche Modusbindung trägt dieselbe kanonische Position und eine passende Prüfsumme.
		for _, modus := range []string{"offset", "snapshot", "unbekannt"} {
			d := []byte(strings.Replace(string(daten[:len(daten)-sha256.Size]), "cursor:", modus+":", 1))
			summe := sha256.Sum256(d)
			check(basis, base64.RawURLEncoding.EncodeToString(append(d, summe[:]...)), setProducts, m)
		}
		daten[len(daten)-1] ^= 1
		for _, falsch := range []string{"A", "Abc", "-_aZ", token[:len(token)-1], base64.RawURLEncoding.EncodeToString(daten), strings.Repeat("A", 16384)} {
			check(basis, falsch, setProducts, m)
		}
		for _, position := range []string{"null", `{}`, `{"Werte":[],"Schluessel":"1"}`, `{"Werte":[{"Art":"int64","Text":"1"}],"Schluessel":"1"}`, `{"Werte":[{"Art":"int32","Text":"2147483648"}],"Schluessel":"1"}`, `{"Werte":[{"Art":"int32","Text":"1"}],"Schluessel":""}`, cursorIntPosition(1) + " ", strings.Replace(cursorIntPosition(1), `"Text":"1"`, `"Text":"1","Text":"1"`, 1)} {
			check(basis, cursorTokenOrakel(dienstID, basis, position), setProducts, m)
		}
		check(basis, cursorTokenOrakel("anders", basis, cursorIntPosition(1)), setProducts, m)
		check(basis, token, "Pairs", m)
		// Der kanonische Byteverbrauch unterscheidet Base64url-Texte mit ungenutzten letzten Bits.
		const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"
		geprueft := false
		for id := 1; id <= 100; id++ {
			kanonisch := cursorTokenOrakel(dienstID, basis, cursorIntPosition(id))
			if len(kanonisch)%4 == 0 {
				continue
			}
			idx := strings.IndexByte(alphabet, kanonisch[len(kanonisch)-1])
			abweichend := kanonisch[:len(kanonisch)-1] + string(alphabet[idx+1])
			b1, e1 := base64.RawURLEncoding.DecodeString(kanonisch)
			b2, e2 := base64.RawURLEncoding.DecodeString(abweichend)
			if e1 != nil || e2 != nil || !slices.Equal(b1, b2) {
				t.Fatal("Nichtkanonischer Base64url-Kontrollwert")
			}
			check(basis, abweichend, setProducts, m)
			geprueft = true
			break
		}
		if !geprueft {
			t.Fatal("Kein Base64url-Text mit ungenutzten Bits")
		}
		// Set identity is not in the binding when the effective typed key fits.
		u.co.setze(baselineID, "Kunden", model.CoverageComplete)
		u.en.setze("Kunden", eintrag("Kunden", "3", `{"Id":3,"Name":"b"}`, "Id", "Name"))
		c, _ = pagingCollectionSet(u, m, methode, "Kunden", basis+"&$skiptoken="+token, o)
		if ids(c.Entities) != "3" {
			t.Fatalf("Passender anderer Set-Key: %+v", c)
		}
		u.ws.setze(model.Workspace{ID: "w2", ServiceID: dienstID, BaselineSnapshotID: baselineID})
		roh := basis + "&$skiptoken=" + token
		ast := pagingURL(t, model.RessourceMenge, setProducts, roh, o)
		u.c.url.f = func(string, string) (model.ODataURL, error) { return ast, nil }
		u.p.leeren()
		a := anfrage(methode, dienstRoot+"/Products")
		a.RawQuery = roh
		a.Header[headerName] = []string{"w2"}
		antwort, err := m.Mock(u.ctx, a)
		if err != nil || antwort.Status != 200 {
			t.Fatalf("Anderer Workspace: %v", err)
		}
		if ids(u.letzteCollection().Entities) != "2" || u.p.von("Entities.ListSet")[0].args[0] != "w2" {
			t.Error("Falscher Workspace/Position")
		}
		lies(t, antwort)
	}
}

// cursorStringEintrag baut den bestehenden Payload für ein Set mit String-Key.
func cursorStringEintrag(key, wert string) model.EntityState {
	b, _ := json.Marshal(map[string]string{"K": wert, "Name": "a"})
	return eintrag("Sks", key, string(b), "K", "Name")
}

func cursorBudgetPosition(set, key, wert string) string {
	teile := `{"Art":"string","Text":"` + wert + `"}`
	if set == "Pairs" {
		teile += `,{"Art":"string","Text":"x"}`
	}
	return `{"Werte":[` + teile + `],"Schluessel":"` + key + `"}`
}

func cursorBudgetWert(t *testing.T, basis, set string, laenge int) string {
	t.Helper()
	for n := 12000; n < 12500; n++ {
		wert := strings.Repeat("b", n)
		if len(cursorTokenOrakel(dienstID, basis, cursorBudgetPosition(set, "b", wert))) == laenge {
			return wert
		}
	}
	t.Fatalf("Testaufbau Tokenlänge %d", laenge)
	return ""
}

func TestCursorTokenBudget(t *testing.T) {
	const basis = "customPageSize=1&paging=cursor&$select=Name"
	for _, set := range []string{"Sks", "Pairs"} {
		for _, methode := range []string{"GET", "HEAD"} {
			for _, laenge := range []int{16383, 16384, 16386} {
				for _, folge := range []bool{false, true} {
					for _, letzter := range []bool{false, true} {
						pruefeCursorTokenBudget(t, basis, set, methode, laenge, folge, letzter)
					}
				}
			}
		}
	}
}

func pruefeCursorTokenBudget(t *testing.T, basis, set, methode string, laenge int, folge, letzter bool) {
	t.Helper()
	u := pagingUmg(t, 2)
	u.co.setze(baselineID, set, model.CoverageComplete)
	m := u.mocker()
	entity := func(key, wert string) model.EntityState {
		if set == "Sks" {
			return cursorStringEintrag(key, wert)
		}
		b, _ := json.Marshal(map[string]string{"A": wert, "B": "x", "Name": "a"})
		return eintrag(set, key, string(b), "A", "B", "Name")
	}
	wert := cursorBudgetWert(t, basis, set, laenge)
	bestand := []model.EntityState{entity("b", wert)}
	if !letzter {
		bestand = append(bestand, entity("z", "z"))
	}
	roh := basis
	if folge {
		bestand = append(bestand, entity("a", "a"))
		roh += "&$skiptoken=" + cursorTokenOrakel(dienstID, basis, cursorBudgetPosition(set, "a", "a"))
	}
	u.en.setze(set, bestand...)
	o := model.Optionen{Select: &model.SelectOption{Namen: []string{"Name"}}}
	if laenge > 16384 && !letzter {
		a, err := pagingRufe(u, m, methode, roh, pagingURL(t, model.RessourceMenge, set, roh, o))
		pruefeCursorAusgabefehler(t, u, a, err, model.CodeE6006)
		return
	}
	c, _ := pagingCollectionSet(u, m, methode, set, roh, o)
	if ids(c.Entities) != "b" || (c.FolgeLink == "") != letzter {
		t.Fatalf("Budget %d: %+v", laenge, c)
	}
	if !letzter {
		q, _ := url.ParseQuery(cursorQuery(t, set, c.FolgeLink))
		if len(q.Get("$skiptoken")) != laenge {
			t.Errorf("Tokenlänge %d", len(q.Get("$skiptoken")))
		}
	}
}

func pruefeCursorAusgabefehler(t *testing.T, u *umg, a inbound.Antwort, err error, code model.Code) {
	t.Helper()
	pruefeCursorAusgabefehlerOrt(t, u, a, err, code, "query/2")
}

func pruefeCursorAusgabefehlerOrt(t *testing.T, u *umg, a inbound.Antwort, err error, code model.Code, ort string) {
	t.Helper()
	f := erwarteFehler(t, "Cursor", err, code)
	if !reflect.DeepEqual(a, inbound.Antwort{}) || u.p.anzahl("Coverage.Get") != 1 || u.p.anzahl("Entities.ListSet") != 1 || u.p.anzahl("Schreiber.SchreibeCollection") != 0 {
		t.Errorf("Cursor-Ausgabefehler: %+v %v", a, u.p.ops())
	}
	if f == nil {
		return
	}
	if code == model.CodeE6006 {
		var k *model.KompatFehler
		if !errors.As(f, &k) || k.Ursache != model.KompatOption || k.Ort != ort {
			t.Errorf("Paging-Ort: %v, erwartet %s", err, ort)
		}
	} else if !errors.Is(f, model.ErrUngueltig) {
		t.Errorf("Keine interne Fehlerursache: %v", err)
	}
}

func TestCursorNichtDarstellbarePosition(t *testing.T) {
	for _, methode := range []string{"GET", "HEAD"} {
		u := pagingUmg(t, 1)
		m := u.mocker()
		u.en.setze(setProducts, eintrag(setProducts, "a", `{"Id":-2147483649,"Name":"a"}`, "Id", "Name"), produkt(1, "b"))
		roh := "customPageSize=1&paging=cursor"
		a, err := pagingRufe(u, m, methode, roh, pagingURL(t, model.RessourceMenge, setProducts, roh, model.Optionen{}))
		pruefeCursorAusgabefehler(t, u, a, err, model.CodeE9001)
	}
}

// cursorTokenPruefgrenze begrenzt die Stelligkeit der Dienst-Komponentenproben.
const cursorTokenPruefgrenze = 32

// TestCursorTokenTypForm führt die Positionsdeutung am Dienst vor den Datenports, je Property und Komponentenposition.
func TestCursorTokenTypForm(t *testing.T) {
	typen := []struct {
		edm, art      string
		gut, schlecht []string
	}{
		{"Edm.String", "string", []string{"", model.Marker, "x"}, []string{string([]byte{0})}},
		{"Edm.Boolean", "boolean", []string{"false", "true"}, []string{"", "False", "1"}},
		{"Edm.Int32", "int32", []string{"-2147483648", "2147483647"}, []string{"-2147483649", "2147483648", "1.5", "01"}},
		{"Edm.Int64", "int64", []string{"-9223372036854775808", "9223372036854775807"}, []string{"-9223372036854775809", "9223372036854775808", "1.5", "01"}},
		{"Edm.Decimal", "decimal", []string{"-0.1", strings.Repeat("9", 1024)}, []string{"1.0", strings.Repeat("9", 1025)}},
		{"Edm.Guid", "guid", []string{"00000000-0000-0000-0000-00000000000a"}, []string{"00000000-0000-0000-0000-00000000000A", "x"}},
		{"Edm.Date", "date", []string{"0001-01-01", "2020-02-29", "9999-12-31"}, []string{"0000-01-01", "2021-02-29", "2020-12-32"}},
		{"Edm.DateTimeOffset", "datetimeoffset", []string{"0001-01-01T00:00:00Z", "2020-01-01T00:00:00.123456789012Z"}, []string{"0000-01-01T00:00:00Z", "2020-01-01T24:00:00Z", "2020-01-01T00:00:00+00:00"}},
	}
	var edmTypen []string
	for _, typ := range typen {
		edmTypen = append(edmTypen, typ.edm)
	}
	if !slices.Equal(edmTypen, model.UnterstuetzteEDMTypen()) {
		t.Fatalf("Cursor-Werttypen %v", edmTypen)
	}

	u := pagingUmg(t, 1)
	u.en.setze(setProducts)
	m := u.mocker()
	for _, typ := range typen {
		for n := 1; n <= cursorTokenPruefgrenze; n++ {
			for pos := range n {
				ent := model.EntityType{Name: "N.T"}
				teile := make([]string, n)
				for i := range n {
					name := "K" + strconv.Itoa(i)
					edm := "Edm.String"
					if i == pos {
						edm = typ.edm
					}
					ent.Keys = append(ent.Keys, name)
					ent.Properties = append(ent.Properties, model.Property{Name: name, EdmType: edm})
					teile[i] = `{"Art":"string","Text":"a"}`
				}
				u.c.mc.modell = model.NeuesServiceModel("2.0", []string{"N"}, []model.EntityType{ent}, []model.EntitySet{{Name: setProducts, EntityType: ent.Name}}, nil)
				check := func(teile []string, gueltig bool) {
					t.Helper()
					position := `{"Werte":[` + strings.Join(teile, ",") + `],"Schluessel":"k"}`
					q := "paging=cursor&$skiptoken=" + cursorTokenOrakel(dienstID, "paging=cursor", position)
					for _, methode := range []string{"GET", "HEAD"} {
						if gueltig {
							c, _ := pagingCollection(u, m, methode, q, model.Optionen{})
							if len(c.Entities) != 0 || c.FolgeLink != "" {
								t.Fatalf("Leere Restseite: %+v", c)
							}
						} else {
							a, err := pagingRufe(u, m, methode, q, pagingURL(t, model.RessourceMenge, setProducts, q, model.Optionen{}))
							if err == nil {
								t.Fatalf("Ungültige Cursor-Position %s, Stelle %d/%d: Wertezahl %d angenommen", typ.edm, pos, n, len(teile))
							}
							pagingFehler(t, u, a, err, model.CodeE6005, "query/2")
						}
					}
				}
				checkTeil := func(teil string, gueltig bool) {
					t.Helper()
					teile[pos] = teil
					check(teile, gueltig)
				}
				wert := func(art, text string) string {
					b, _ := json.Marshal(text)
					return fmt.Sprintf(`{"Art":%q,"Text":%s}`, art, b)
				}
				for _, text := range typ.gut {
					checkTeil(wert(typ.art, text), true)
				}
				for _, text := range typ.schlecht {
					checkTeil(wert(typ.art, text), false)
				}
				for _, fremd := range typen {
					if fremd.art != typ.art {
						checkTeil(wert(fremd.art, fremd.gut[0]), false)
					}
				}
				for _, teil := range []string{"null", `{}`, `{"Art":"null","Text":""}`, `{"Art":"redigiert","Text":""}`, `{"Art":` + strconv.Quote(typ.art) + `}`, `{"Text":"1"}`, strings.Replace(wert(typ.art, typ.gut[0]), "}", `,"Zusatz":0}`, 1)} {
					checkTeil(teil, false)
				}
				teile[pos] = wert(typ.art, typ.gut[0])
				check(slices.Delete(slices.Clone(teile), pos, pos+1), false)
				check(slices.Insert(slices.Clone(teile), pos, teile[pos]), false)
			}
		}
	}
}

// TestCursorTokenAusgabeTypen folgt den tatsächlich erzeugten Tokens aus dem ungeprojizierten Workspace-Payload.
func TestCursorTokenAusgabeTypen(t *testing.T) {
	typen := []struct {
		edm, art string
		texte    [2]string
		ortszeit [2]string
	}{
		{"Edm.String", "string", [2]string{"", "O'Hara"}, [2]string{}},
		{"Edm.Boolean", "boolean", [2]string{"false", "true"}, [2]string{}},
		{"Edm.Int32", "int32", [2]string{"2", "10"}, [2]string{}},
		{"Edm.Int64", "int64", [2]string{"9007199254740992", "9007199254740993"}, [2]string{}},
		{"Edm.Decimal", "decimal", [2]string{"0.1", "0.10000000000000001"}, [2]string{}},
		{"Edm.Guid", "guid", [2]string{"00000000-0000-0000-0000-000000000009", "00000000-0000-0000-0000-00000000000a"}, [2]string{}},
		{"Edm.Date", "date", [2]string{"2024-06-02", "2024-06-03"}, [2]string{}},
		{"Edm.DateTimeOffset", "datetimeoffset", [2]string{"2024-06-02T00:00:00Z", "2024-06-03T00:00:00Z"}, [2]string{}},
		{"Edm.DateTimeOffset", "datetimeoffset", [2]string{"2024-06-02T00:00:00Z", "2024-06-03T00:00:00Z"}, [2]string{"2024-06-02T01:00:00+01:00", "2024-06-02T23:00:00-01:00"}},
	}
	var edmTypen []string
	for _, f := range typen {
		edmTypen = append(edmTypen, f.edm)
	}
	if !slices.Equal(slices.Compact(edmTypen), model.UnterstuetzteEDMTypen()) {
		t.Fatalf("Cursor-Werttypen %v", edmTypen)
	}
	const basis = "paging=cursor&$select=Name"
	o := model.Optionen{Select: &model.SelectOption{Namen: []string{"Name"}}}
	u := pagingUmg(t, 1)
	m := u.mocker()
	for _, f := range typen {
		for n := 1; n <= cursorTokenPruefgrenze; n++ {
			for pos := range n {
				typ := model.EntityType{Name: "N.T", Properties: []model.Property{{Name: "Name", EdmType: "Edm.String"}}}
				for i := range n {
					name, edm := fmt.Sprintf("K%d", i), "Edm.String"
					if i == pos {
						edm = f.edm
					}
					typ.Keys = append(typ.Keys, name)
					typ.Properties = append(typ.Properties, model.Property{Name: name, EdmType: edm, VersatzErhalten: i == pos && f.ortszeit[0] != ""})
				}
				slices.Reverse(typ.Properties)
				u.c.mc.modell = model.NeuesServiceModel("2.0", []string{"N"}, []model.EntityType{typ}, []model.EntitySet{{Name: setProducts, EntityType: typ.Name}}, nil)
				var bestand []model.EntityState
				var positionen []string
				for j, text := range f.texte {
					payload, key, teile := []string{`"Name":"n"`}, []string{}, []string{}
					for i, name := range typ.Keys {
						art, wert := "string", "a"
						if i == pos {
							art, wert = f.art, text
						}
						literal, jsonWert := wert, strconv.Quote(wert)
						if art == "string" {
							literal = "'" + strings.ReplaceAll(wert, "'", "''") + "'"
						}
						if i == pos && f.ortszeit[j] != "" {
							jsonWert = strconv.Quote(f.ortszeit[j])
						}
						if art == "boolean" || art == "int32" {
							jsonWert = wert
						}
						if n > 1 {
							literal = name + "=" + literal
						}
						key = append(key, literal)
						payload = append(payload, strconv.Quote(name)+":"+jsonWert)
						teile = append(teile, fmt.Sprintf(`{"Art":%q,"Text":%q}`, art, wert))
					}
					schluessel := strings.Join(key, ",")
					bestand = append(bestand, eintrag(setProducts, schluessel, "{"+strings.Join(payload, ",")+"}", append(slices.Clone(typ.Keys), "Name")...))
					positionen = append(positionen, fmt.Sprintf(`{"Werte":[%s],"Schluessel":%q}`, strings.Join(teile, ","), schluessel))
				}
				u.en.setze(setProducts, bestand[1], bestand[0])
				for _, methode := range []string{"GET", "HEAD"} {
					roh := basis
					for i, e := range bestand {
						c, _ := pagingCollection(u, m, methode, roh, o)
						if len(c.Entities) != 1 || c.Entities[0].Schluessel != e.EntityKey || namenVon(c.Entities[0]) != "Name" {
							t.Fatalf("Cursor %s, Stelle %d/%d, Seite %d: %+v", f.edm, pos, n, i, c)
						}
						if i == 0 {
							roh = pagingQuery(t, c.FolgeLink)
							if want := basis + "&$skiptoken=" + cursorTokenOrakel(dienstID, basis, positionen[i]); roh != want {
								t.Fatalf("Cursor %s, Stelle %d/%d: Token %s, erwartet %s", f.edm, pos, n, roh, want)
							}
						} else if c.FolgeLink != "" {
							t.Fatalf("Cursor %s, letzte Seite: %s", f.edm, c.FolgeLink)
						}
					}
				}
			}
		}
	}
}

func TestCursorBudgetNurGrenze(t *testing.T) {
	for _, methode := range []string{"GET", "HEAD"} {
		u := pagingUmg(t, 2)
		u.co.setze(baselineID, "Pairs", model.CoverageComplete)
		paar := func(key, a, b string) model.EntityState {
			payload, _ := json.Marshal(map[string]string{"A": a, "B": b, "Name": "n"})
			return eintrag("Pairs", key, string(payload), "A", "B", "Name")
		}
		u.en.setze("Pairs", paar("a", "a", strings.Repeat("b", 13000)), paar("b", "b", "b"), paar("c", "c", "c"))
		roh := "customPageSize=2&paging=cursor&$select=Name"
		o := model.Optionen{Select: &model.SelectOption{Namen: []string{"Name"}}}
		m := u.mocker()
		c, _ := pagingCollectionSet(u, m, methode, "Pairs", roh, o)
		if ids(c.Entities) != "a,b" || c.FolgeLink == "" {
			t.Fatalf("Überlanger Nicht-Grenzschlüssel: %+v", c)
		}
		roh = "customPageSize=1&paging=cursor&$select=Name"
		a, err := pagingRufe(u, m, methode, roh, pagingURL(t, model.RessourceMenge, "Pairs", roh, o))
		pruefeCursorAusgabefehler(t, u, a, err, model.CodeE6006)
		// Bei nicht darstellbarer Art oder Bereich entscheidet der interne Positionsfehler vor dem Budget.
		u.co.setze(baselineID, "Bunt", model.CoverageComplete)
		p, _ := json.Marshal(strings.Repeat("a", 13000))
		u.en.setze("Bunt", eintrag("Bunt", "a", `{"I":-2147483649,"S":`+string(p)+`,"Name":"a"}`, "I", "S", "Name"), eintrag("Bunt", "b", `{"I":1,"S":"b","Name":"b"}`, "I", "S", "Name"))
		a, err = pagingRufe(u, m, methode, roh, pagingURL(t, model.RessourceMenge, "Bunt", roh, o))
		pruefeCursorAusgabefehler(t, u, a, err, model.CodeE9001)
	}
}

// TestCursorPortstellen führt alle kontexttragenden Leseportstellen für erste und folgende Seiten in beiden Methoden.
func TestCursorPortstellen(t *testing.T) {
	ops := []string{"URL.ParseURL", "Workspaces.Get", "Metadaten.Get", "Blobs.Open", "MetadatenCodec.ParseMetadata", "Coverage.Get", "Entities.ListSet", "Schreiber.SchreibeCollection"}
	fehler := []error{outbound.ErrNichtGefunden, outbound.ErrBereitsVorhanden, outbound.ErrBeschaedigt, outbound.ErrBlobFehlt, model.ErrUngueltig, errors.New("roh " + kanarienwert)}
	e30, e90, e71, e77, e55 := model.CodeE3001, model.CodeE9001, model.CodeE7001, model.CodeE7007, model.CodeE5005
	sonstiges := []model.Code{e90, e90, e30, e30, e90, e90}
	workspace := []model.Code{e71, e77, e30, e30, e90, e90}
	for _, modus := range []string{"offset", "cursor"} {
		for _, methode := range []string{"GET", "HEAD"} {
			for _, folge := range []bool{false, true} {
				u := pagingUmg(t, 1)
				basis := "paging=" + modus
				roh := basis
				if folge {
					c, _ := pagingCollection(u, u.mocker(), "GET", basis, model.Optionen{})
					roh = pagingQuery(t, c.FolgeLink)
				}
				ast := pagingURL(t, model.RessourceMenge, setProducts, roh, model.Optionen{})
				for i, op := range ops[1:] {
					soll := sonstiges
					switch op {
					case "Workspaces.Get", "Entities.ListSet":
						soll = workspace
					case "Metadaten.Get":
						soll = []model.Code{e55, e90, e30, e30, e90, e90}
					}
					pruefe := func(e error, code model.Code, kontext bool, weiter bool) {
						t.Helper()
						u := pagingUmg(t, 1)
						u.p.setzeFehler(op, e)
						a, err := pagingRufe(u, u.mocker(), methode, roh, ast)
						want := ops[:i+2]
						if weiter {
							want = ops
							if err != nil || a.Status != 200 {
								t.Fatalf("Kein Coverage-Eintrag: %v", err)
							}
							lies(t, a)
						} else if kontext {
							if err != e {
								t.Errorf("%s: Kontextfehler %v statt identisch %v", op, err, e)
							}
						} else {
							if f := erwarteFehler(t, op, err, code); f != nil && !errors.Is(f, e) {
								t.Errorf("%s Fehlerursache %v", op, err)
							}
						}
						if !slices.Equal(u.p.ops(), want) {
							t.Errorf("%s %v: Portfolge %v statt %v", op, e, u.p.ops(), want)
						}
						for _, p := range want[1:] {
							for _, ev := range u.p.von(p) {
								if ev.ctx != u.ctx {
									t.Errorf("%s: ctx an %s verändert", op, p)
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
}

func TestCursorSeitengroesse(t *testing.T) {
	for _, g := range []int{0, 1, 1000} {
		for _, override := range []int{0, 1, 1000} {
			u := pagingUmg(t, g)
			var bestand []model.EntityState
			for i := 1; i <= 1001; i++ {
				bestand = append(bestand, produkt(i, "a"))
			}
			u.en.setze(setProducts, bestand...)
			m := u.mocker()
			q := "paging=cursor"
			if override > 0 {
				q += "&customPageSize=" + strconv.Itoa(override)
			}
			for _, methode := range []string{"GET", "HEAD"} {
				a, err := pagingRufe(u, m, methode, q, pagingURL(t, model.RessourceMenge, setProducts, q, model.Optionen{}))
				if err != nil || a.Status != 200 {
					t.Fatalf("Cursor-Größe %d/%d: %v", g, override, err)
				}
				want := g
				modus := "cursor"
				if override > 0 {
					want = override
				}
				if g == 0 {
					want = len(bestand)
					modus = ""
				}
				pagingModusKopf(t, a, modus)
				c := u.letzteCollection()
				if len(c.Entities) != want || (c.FolgeLink != "") != (g > 0) {
					t.Fatalf("Cursor-Größe %d/%d: %d, Link %t", g, override, len(c.Entities), c.FolgeLink != "")
				}
				lies(t, a)
			}
		}
	}
}

type cursorRangAufbau struct {
	u                 *umg
	a                 inbound.Anfrage
	ast               model.ODataURL
	urlErr            error
	ordnung, position bool
}

// TestCursorRang führt jeden früheren Verstoß gegen jeden späteren vom Dienstpfad bis zum benötigten Token.
// Die gemeinsame Fixture trägt einen benötigten überlangen Verbundschlüssel. Die Stufen vor den Datenports führen dessen Zustand mit.
func TestCursorRang(t *testing.T) {
	kopf := []string{"URL.ParseURL", "Workspaces.Get", "Metadaten.Get", "Blobs.Open", "MetadatenCodec.ParseMetadata", "Coverage.Get", "Entities.ListSet"}
	type rang struct {
		name  string
		code  model.Code
		n     int
		grund string
		bau   func(*cursorRangAufbau)
	}
	stufen := []rang{
		{"Route", model.CodeE5005, 0, "", func(z *cursorRangAufbau) { z.a.Pfad = "/fremd" }},
		{"Header", model.CodeE5003, 0, "", func(z *cursorRangAufbau) { delete(z.a.Header, headerName) }},
		{"URL", model.CodeE6005, 1, "segment", func(z *cursorRangAufbau) { z.urlErr = &model.URLFehler{Ursache: model.URLSegment, Ort: "pfad/1"} }},
		{"Methode", model.CodeE6006, 1, "methode", func(z *cursorRangAufbau) { z.a.Methode = "OPTIONS" }},
		{"Workspace", model.CodeE7001, 2, "", func(z *cursorRangAufbau) { z.u.ws.entferne(wsID) }},
		{"Service", model.CodeE6004, 3, "", func(z *cursorRangAufbau) { z.u.md.setze(model.Service{ID: dienstID}) }},
		{"Blob", model.CodeE3001, 4, "", func(z *cursorRangAufbau) { z.u.p.setzeFehler("Blobs.Open", outbound.ErrBlobFehlt) }},
		{"Modell", model.CodeE6004, 5, "", func(z *cursorRangAufbau) {
			z.u.p.setzeFehler("MetadatenCodec.ParseMetadata", model.ErrMetadatenUngueltig)
		}},
		{"Set", model.CodeE6008, 5, "", func(z *cursorRangAufbau) { z.ast.Ressource.EntitySet = "Unbekannt" }},
		{"Set-Typ", model.CodeE9001, 5, "", func(z *cursorRangAufbau) { z.ast.Ressource.EntitySet = "Waise" }},
		{"Snapshot", model.CodeE6006, 5, "option", func(z *cursorRangAufbau) {
			z.ast.Blaettern.Modus = model.BlaetternSnapshot
			z.a.RawQuery = strings.Replace(z.a.RawQuery, "paging=cursor", "paging=snapshot", 1)
		}},
		{"Token", model.CodeE6005, 5, "wert", func(z *cursorRangAufbau) { z.ast.Blaettern.Token = "A"; z.a.RawQuery += "&$skiptoken=A" }},
		{"Coverage", model.CodeE6003, 6, "", func(z *cursorRangAufbau) {
			z.u.k.StrictCoverage = true
			z.u.co.setze(baselineID, "Bunt", model.CoveragePartial)
		}},
		{"Entity-Port", model.CodeE7001, 7, "", func(z *cursorRangAufbau) { z.u.p.setzeFehler("Entities.ListSet", outbound.ErrNichtGefunden) }},
		{"Filter", model.CodeE6005, 7, "eigenschaft_unbekannt", func(z *cursorRangAufbau) {
			z.ast.Optionen.Filter = filterOpt(model.FilterEigenschaft{Name: "Unbekannt"})
		}},
		{"Ordnung", model.CodeE9001, 7, "Form des Wertes", func(z *cursorRangAufbau) { z.ordnung = true }},
		{"Position", model.CodeE9001, 7, "Cursor-Position", func(z *cursorRangAufbau) { z.position = true }},
		{"F1", model.CodeE6006, 7, "option", func(*cursorRangAufbau) {}},
	}
	for _, methode := range []string{"GET", "HEAD"} {
		for i, erste := range stufen {
			for j := i; j < len(stufen); j++ {
				if erste.name == "Set" && stufen[j].name == "Set-Typ" {
					continue
				}
				u := pagingUmg(t, 1)
				u.co.setze(baselineID, "Bunt", model.CoverageComplete)
				z := cursorRangAufbau{u: u, a: anfrage(methode, dienstRoot+"/Bunt")}
				z.a.RawQuery = "customPageSize=1&paging=cursor"
				z.ast = pagingURL(t, model.RessourceMenge, "Bunt", z.a.RawQuery, model.Optionen{})
				if i != j {
					stufen[j].bau(&z)
				}
				erste.bau(&z)
				u.c.url.f = func(string, string) (model.ODataURL, error) { return z.ast, z.urlErr }
				i1, i2 := "1", "2"
				if z.position {
					i1 = "-2147483649"
				}
				if z.ordnung {
					i2 = "2e0"
				}
				p, _ := json.Marshal(strings.Repeat("a", 13000))
				u.en.setze("Bunt", eintrag("Bunt", "a", `{"I":`+i1+`,"S":`+string(p)+`,"Name":"a"}`, "I", "S", "Name"), eintrag("Bunt", "b", `{"I":`+i2+`,"S":"b","Name":"b"}`, "I", "S", "Name"))
				a, err := u.mocker().Mock(u.ctx, z.a)
				name := erste.name + " vor " + stufen[j].name
				f := erwarteFehler(t, name, err, erste.code)
				if !reflect.DeepEqual(a, inbound.Antwort{}) || !slices.Equal(u.p.ops(), kopf[:erste.n]) {
					t.Errorf("%s: %v, Ports %v statt %v", name, a, u.p.ops(), kopf[:erste.n])
				}
				if f != nil && erste.grund != "" && (f.Ursache == nil || !strings.Contains(f.Ursache.Error(), erste.grund)) {
					t.Errorf("%s: Ursache %v, erwartet %s", name, f.Ursache, erste.grund)
				}
			}
		}
	}
}

func TestCursorGeerbterKey(t *testing.T) {
	u := pagingUmg(t, 1)
	modell := testModell()
	const set = "Geerbt"
	u.c.mc.modell = model.NeuesServiceModel("2.0", modell.Namespaces(), modell.EntityTypes(), append(modell.EntitySets(), model.EntitySet{Name: set, EntityType: typSpecial}), nil)
	u.co.setze(baselineID, set, model.CoverageComplete)
	u.en.setze(set, eintrag(set, "10", `{"Id":10,"Name":"b"}`, "Id", "Name"), eintrag(set, "2", `{"Id":2,"Name":"a"}`, "Id", "Name"))
	basis := "paging=cursor&$select=Name"
	o := model.Optionen{Select: &model.SelectOption{Namen: []string{"Name"}}}
	m := u.mocker()
	c, _ := pagingCollectionSet(u, m, "GET", set, basis, o)
	if ids(c.Entities) != "2" || cursorQuery(t, set, c.FolgeLink) != basis+"&$skiptoken="+cursorTokenOrakel(dienstID, basis, cursorIntPosition(2)) {
		t.Fatalf("Geerbter Key: %+v", c)
	}
	c, _ = pagingCollectionSet(u, m, "GET", set, cursorQuery(t, set, c.FolgeLink), o)
	if ids(c.Entities) != "10" || c.FolgeLink != "" {
		t.Fatalf("Geerbter Key, Folgeseite: %+v", c)
	}
}

// TestCursorTokenOrte hält die Position des alten Tokens in jeder nichtleeren Segmentposition bis zur Querygrenze.
func TestCursorTokenOrte(t *testing.T) {
	for _, methode := range []string{"GET", "HEAD"} {
		u := pagingUmg(t, 1)
		m := u.mocker()
		for n := 2; n <= 65; n++ {
			for pos := range n {
				if n == 65 && pos != 64 {
					continue
				}
				seg := pagingOrtSegmente(n)
				modusPos := 0
				if pos == 0 {
					modusPos = 1
				}
				seg[2*modusPos] = "paging=cursor"
				basis := strings.Join(slices.Delete(slices.Clone(seg), 2*pos, 2*pos+1), "&")
				token := cursorTokenOrakel(dienstID, basis, cursorIntPosition(1))
				namen := []string{"$skiptoken"}
				if n < 65 {
					namen = append(namen, "%24skiptoken")
				}
				for _, name := range namen {
					seg[2*pos] = name + "=" + token
					roh := strings.Join(seg, "&")
					c, _ := pagingCollection(u, m, methode, roh, model.Optionen{})
					if ids(c.Entities) != "2" || pagingQuery(t, c.FolgeLink) != basis+"&$skiptoken="+cursorTokenOrakel(dienstID, basis, cursorIntPosition(2)) {
						t.Fatalf("Token %s an %d: %+v", name, pos, c)
					}
					seg[2*pos] = name + "=A"
					roh = strings.Join(seg, "&")
					a, err := pagingRufe(u, m, methode, roh, pagingURL(t, model.RessourceMenge, setProducts, roh, model.Optionen{}))
					pagingFehler(t, u, a, err, model.CodeE6005, pagingOrt(pos))
				}
			}
		}
	}
}

// TestCursorBudgetOrt führt F1 mit jeder Paging-Namensform an jeder Position bis zum Querybudget.
func TestCursorBudgetOrt(t *testing.T) {
	namen := pagingNamen("paging")
	if len(namen) != 96 {
		t.Fatalf("Paging-Namen %d, erwartet 96", len(namen))
	}
	gesehen := make(map[string]bool, len(namen))
	for _, name := range namen {
		dekodiert, err := url.PathUnescape(name)
		if err != nil || dekodiert != "paging" || gesehen[name] {
			t.Fatalf("Paging-Namensform %q: %q, %v", name, dekodiert, err)
		}
		gesehen[name] = true
	}
	u := pagingUmg(t, 1)
	u.co.setze(baselineID, "Sks", model.CoverageComplete)
	m := u.mocker()
	const grundQuery = "paging=cursor"
	wert := strings.Repeat("b", 6500)
	key := "'" + wert + "'"
	if len(cursorTokenOrakel(dienstID, grundQuery, cursorBudgetPosition("Sks", key, wert))) <= 16384 {
		t.Fatal("F1-Fixture ergibt kein überlanges Token")
	}
	vorher := cursorBudgetPosition("Sks", "'a'", "a")
	grundAST := pagingURL(t, model.RessourceMenge, "Sks", grundQuery, model.Optionen{})
	for _, folge := range []bool{false, true} {
		bestand := []model.EntityState{cursorStringEintrag(key, wert)}
		if folge {
			bestand = append(bestand, cursorStringEintrag("'a'", "a"))
		}
		u.en.setze("Sks", bestand...)
		for _, methode := range []string{"GET", "HEAD"} {
			roh := grundQuery
			if folge {
				c, _ := pagingCollectionSet(u, m, methode, "Sks", roh, model.Optionen{})
				roh = cursorQuery(t, "Sks", c.FolgeLink)
				if ids(c.Entities) != "'a'" || roh != grundQuery+"&$skiptoken="+cursorTokenOrakel(dienstID, grundQuery, vorher) {
					t.Fatalf("F1-Fixture: gültige Vorseite %s", methode)
				}
			}
			c, _ := pagingCollectionSet(u, m, methode, "Sks", roh, model.Optionen{})
			if ids(c.Entities) != key || c.FolgeLink != "" {
				t.Fatalf("F1-Fixture: letzte Seite %s ohne erforderliches Token", methode)
			}
		}
		u.en.setze("Sks", append(bestand, cursorStringEintrag("'z'", "z"))...)
		for _, name := range namen {
			for _, methode := range []string{"GET", "HEAD"} {
				t.Run(fmt.Sprintf("%s/Folge_%t/%s", methode, folge, name), func(t *testing.T) {
					ast := grundAST
					for pos := range 64 {
						seg := pagingOrtSegmente(64)
						seg[2*pos] = name + "=cursor"
						basis := strings.Join(seg, "&")
						roh := basis
						if folge {
							ast.Blaettern.Token = cursorTokenOrakel(dienstID, basis, vorher)
							roh += "&$skiptoken=" + ast.Blaettern.Token
						}
						a, err := pagingRufe(u, m, methode, roh, ast)
						pruefeCursorAusgabefehlerOrt(t, u, a, err, model.CodeE6006, pagingOrt(pos))
					}
				})
			}
		}
	}
}

// TestCursorPortArgumente hält die konkreten Argumente der Lese- und Schreiberports für beide Modi und Methoden.
func TestCursorPortArgumente(t *testing.T) {
	for _, modus := range []string{"offset", "cursor"} {
		for _, methode := range []string{"GET", "HEAD"} {
			u := pagingUmg(t, 1)
			// Die Fakes liefern auch am fremden Argument Daten, damit die Argumentprüfung selbst fängt.
			u.ws.ersatz = func(string) (model.Workspace, error) {
				return model.Workspace{ID: wsID, ServiceID: dienstID, BaselineSnapshotID: baselineID}, nil
			}
			u.md.setze(model.Service{ID: "fremd", MetadataBlob: metaRef})
			u.bl.setzeInhalt("fremd", metaInhalt())
			u.co.setze("fremd", setProducts, model.CoverageComplete)
			u.co.setze(baselineID, "fremd", model.CoverageComplete)
			u.en.setze("fremd", produkt(1, "a"), produkt(2, "b"), produkt(3, "c"))

			m := u.mocker()
			basis := "paging=" + modus + "&$select=Name&$inlinecount=allpages"
			q := basis
			o := model.Optionen{Select: &model.SelectOption{Namen: []string{"Name"}}, Count: model.WahrOption{Gesetzt: true, Wert: true}}
			for _, id := range []string{"1", "2", "3"} {
				ast := pagingURL(t, model.RessourceMenge, setProducts, q, o)
				u.p.leeren()
				u.c.url.f = func(string, string) (model.ODataURL, error) { return ast, nil }
				an := anfrage(methode, dienstRoot+"/Products")
				an.RawQuery = q
				an.Header["Accept"] = []string{"application/json", "application/json;odata=verbose"}
				a, err := m.Mock(u.ctx, an)
				if err != nil || a.Status != 200 {
					t.Fatalf("Portargumente %q: %v", q, err)
				}
				for _, soll := range []struct {
					op   string
					args []any
				}{{"URL.ParseURL", []any{"/Products", q}}, {"Workspaces.Get", []any{wsID}}, {"Metadaten.Get", []any{dienstID}}, {"Blobs.Open", []any{metaRef}}, {"Coverage.Get", []any{baselineID, setProducts}}, {"Entities.ListSet", []any{wsID, setProducts}}} {
					ev := u.p.von(soll.op)
					if len(ev) != 1 || !reflect.DeepEqual(ev[0].args, soll.args) || soll.op != "URL.ParseURL" && ev[0].ctx != u.ctx {
						t.Errorf("%s %q: Argumente %v statt %v", soll.op, q, ev, soll.args)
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
}
