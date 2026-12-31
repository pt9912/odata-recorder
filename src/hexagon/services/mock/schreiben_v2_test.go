package mock_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/inbound"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
)

type schreibweg struct {
	verb      string
	operation string
	status    int
	tunnel    bool
}

func schreibwege() []schreibweg {
	return []schreibweg{
		{"POST", "POST", 201, false},
		{"PATCH", "PATCH", 200, false},
		{"MERGE", "PATCH", 200, false},
		{"POST", "PATCH", 200, true},
		{"PUT", "PUT", 204, false},
		{"DELETE", "DELETE", 200, false},
	}
}

// pruefeSchreibanfrage hält den Wert vor dem Aufruf fest. Die Kopie jeder Wertliste erhält
// Reihenfolge, leere Werte und den Unterschied zwischen nil und einer leeren Liste.
func pruefeSchreibanfrage(t *testing.T, a *inbound.Anfrage) func() {
	t.Helper()
	verb := a.Methode
	vor := maps.Clone(a.Header)
	for name, werte := range vor {
		vor[name] = slices.Clone(werte)
	}
	return func() {
		t.Helper()
		if verb != a.Methode || !reflect.DeepEqual(vor, a.Header) {
			t.Errorf("Eingabe vor dem Aufruf %s %#v, danach %s %#v", verb, vor, a.Methode, a.Header)
		}
	}
}

func rufeMitKopfprobe(t *testing.T, u *umg, a inbound.Anfrage) (inbound.Antwort, error) {
	t.Helper()
	defer pruefeSchreibanfrage(t, &a)()
	return u.rufe(a)
}

func TestSchreibwege(t *testing.T) {
	for _, weg := range schreibwege() {
		for _, prefer := range [][]string{nil, {""}, {"return=minimal"}, {"return=representation"}, {"x", "return=minimal"}} {
			u, a := schreibAnfrage(t, weg)
			if prefer != nil {
				a.Header["Prefer"] = prefer
			}
			a.Header["x-Test-Reihenfolge"] = []string{"erste", "zweite", "dritte"}
			a.Header["X-Null"] = nil
			a.Header["X-Leer"] = []string{}
			antwort, err := rufeMitKopfprobe(t, u, a)
			fall := fmt.Sprintf("%+v Prefer=%q", weg, prefer)
			erwarteStatus(t, fall, antwort, err, weg.status)
			if err != nil {
				continue
			}
			daten := lies(t, antwort)
			insert := weg.operation == "POST"
			if (len(daten) > 0) != insert {
				t.Errorf("%s Body=%q", fall, daten)
			}
			for _, name := range []string{"Location", "Content-Type", "ETag", "Preference-Applied", "OData-EntityId"} {
				_, da := antwort.Header[name]
				if da != (insert && (name == "Location" || name == "Content-Type")) {
					t.Errorf("%s Header=%v", fall, antwort.Header)
				}
			}
		}
	}
}

func schreibAnfrage(t *testing.T, weg schreibweg) (*umg, inbound.Anfrage) {
	t.Helper()
	u := schreibUmg(t)
	satz := u.c.satz(false, "2.0")
	satz.Mutation = outbound.MutationMerge
	u.k.Dienste[0].Codecs = satz
	id := "2"
	if weg.operation == "POST" {
		id = "7"
	}
	u.setzeMutation(weg.operation, id, eingabeIDName(id, "neu"))
	a := anfrage(weg.verb, dienstRoot+"/x")
	a.Body, a.Laenge = io.NopCloser(strings.NewReader("{}")), 2
	if weg.tunnel {
		a.Header["X-HTTP-Method"] = []string{"mErGe"}
	}
	return u, a
}

func vorWorkspace(t *testing.T, u *umg, a inbound.Anfrage, code model.Code) {
	t.Helper()
	_, err := rufeMitKopfprobe(t, u, a)
	fall := fmt.Sprintf("%s %v", a.Methode, a.Header)
	pruefeFehler(t, fall, err, code)
	if len(u.p.ops()) != u.p.anzahl("URL.ParseURL") {
		t.Errorf("%s Ports=%v Header=%v", fall, u.p.ops(), a.Header)
	}
}

func TestTunnel(t *testing.T) {
	for _, verb := range []string{"GET", "HEAD", "POST", "PATCH", "MERGE", "PUT", "DELETE", "OPTIONS"} {
		for _, name := range []string{"X-HTTP-Method", "x-http-method", "X-HTTP-Method-Override", "X-Method-Override"} {
			for _, zeilen := range [][]string{{""}, {"MERGE "}, {" MERGE"}, {"MERGE,MERGE"}, {"PATCH"}, {"MERGE", "MERGE"}, {"MERGE", "x"}, {"x", "MERGE"}} {
				u, a := schreibAnfrage(t, schreibweg{verb: verb, operation: "PATCH"})
				a.Header[name] = zeilen
				vorWorkspace(t, u, a, model.CodeE6006)
			}
		}
		for _, name := range []string{"x-http-method", "X-HTTP-Method-Override", "X-Method-Override"} {
			u, a := schreibAnfrage(t, schreibweg{verb: verb, operation: "PATCH"})
			a.Header["X-HTTP-Method"] = []string{"MERGE"}
			a.Header[name] = []string{"MERGE"}
			vorWorkspace(t, u, a, model.CodeE6006)
		}
		u, a := schreibAnfrage(t, schreibweg{verb: strings.ToLower(verb), operation: "PATCH"})
		vorWorkspace(t, u, a, model.CodeE6006)
		for maske := range 32 {
			wort := []byte("MERGE")
			for i := range wort {
				if maske&(1<<i) != 0 {
					wort[i] += 'a' - 'A'
				}
			}
			u, a := schreibAnfrage(t, schreibweg{verb: verb, operation: "PATCH"})
			a.Header["x-HtTp-MeThOd"] = []string{string(wort)}
			if verb == "POST" {
				antwort, err := rufeMitKopfprobe(t, u, a)
				erwarteStatus(t, string(wort), antwort, err, 200)
			} else {
				vorWorkspace(t, u, a, model.CodeE6006)
			}
		}
	}
}

func TestSchreiboptionen(t *testing.T) {
	for _, weg := range schreibwege() {
		for _, art := range model.AlleRessourcenArten() {
			if weg.operation == "POST" && art == model.RessourceMenge || weg.operation != "POST" && art == model.RessourceEntity {
				continue
			}
			u, a := schreibAnfrage(t, weg)
			u.ressource(art, setProducts, model.Optionen{})
			a.Header["If-None-Match"] = []string{"*"}
			vorWorkspace(t, u, a, model.CodeE6002)
		}
		for _, o := range []model.Optionen{
			{Select: &model.SelectOption{}}, {OrderBy: []model.Sortierung{{}}},
			{Top: model.ZahlOption{Gesetzt: true}}, {Skip: model.ZahlOption{Gesetzt: true}},
			{Count: model.WahrOption{Gesetzt: true}}, {Sonstige: []model.SonstigeOption{{Name: "fremd"}}},
		} {
			u, a := schreibAnfrage(t, weg)
			if weg.operation == "POST" {
				u.menge(o)
			} else {
				u.entity(o, "2")
			}
			vorWorkspace(t, u, a, model.CodeE6006)
			o.Filter = &model.FilterOption{}
			if weg.operation == "POST" {
				u.menge(o)
			} else {
				u.entity(o, "2")
			}
			vorWorkspace(t, u, a, model.CodeE6002)
		}
		for _, name := range []string{"If-Match", "If-None-Match"} {
			for _, werte := range [][]string{nil, {}, {"*"}, {""}, {" *"}, {"tag"}, {"*,tag"}, {"*", "*"}} {
				u, a := schreibAnfrage(t, weg)
				a.Header[name] = werte
				if len(werte) == 0 || name == "If-Match" && weg.operation != "POST" && len(werte) == 1 && werte[0] == "*" {
					antwort, err := rufeMitKopfprobe(t, u, a)
					erwarteStatus(t, name, antwort, err, weg.status)
				} else {
					vorWorkspace(t, u, a, model.CodeE6006)
				}
			}
		}
	}
}

func TestSchreibziele(t *testing.T) {
	for _, weg := range schreibwege() {
		for _, importiert := range []bool{false, true} {
			for _, vorhanden := range []bool{false, true} {
				u, a := schreibAnfrage(t, weg)
				strom := &zaehlStrom{inhalt: "{}"}
				a.Body = strom
				a.Header["Content-Type"] = []string{"application/json"}
				if importiert {
					u.c.mc.bericht.Funktionsimporte = fiNamen()
				}
				if !vorhanden {
					if weg.operation == "POST" {
						u.ressource(model.RessourceMenge, "TopProducts", model.Optionen{})
					} else {
						u.ressource(model.RessourceEntity, "TopProducts", model.Optionen{}, zahl("", "2"))
					}
				}
				antwort, err := rufeMitKopfprobe(t, u, a)
				fall := fmt.Sprintf("%+v Import=%v Set=%v", weg, importiert, vorhanden)
				if vorhanden {
					erwarteStatus(t, fall, antwort, err, weg.status)
					erwarteMutationsSpan(t, fall, u, wsID, strings.ToLower(weg.operation))
				} else {
					code := model.CodeE6008
					if importiert {
						code = model.CodeE6001
					}
					pruefeFehler(t, fall, err, code)
					for _, op := range []string{"Coverage.Get", "Entities.Get", "Entities.Put", "Transaktion.WithWorkspaceTransaction"} {
						if u.p.anzahl(op) != 0 {
							t.Errorf("%s %v", fall, u.p.ops())
						}
					}
				}
				if !vorhanden || weg.operation == "DELETE" {
					if u.p.anzahl("Eingabe.LeseEntity") != 0 || strom.gelesen != 0 || strom.geschlossen != 0 {
						t.Errorf("%s Bodyzugriff", fall)
					}
					continue
				}
				ev := leseAufruf(t, u)
				if ev.ctx != u.ctx || ev.args[0] != strom || !reflect.DeepEqual(ev.args[1], a.Header["Content-Type"]) ||
					!reflect.DeepEqual(ev.args[2], u.c.mc.modell) || ev.args[3] != setProducts ||
					ev.args[4] != model.EingabeArt(weg.operation) || ev.args[5] != u.k.MaxBytes {
					t.Errorf("%s Leser=%v", fall, ev.args)
				}
			}
		}
	}
}

func TestSchreibzustand(t *testing.T) {
	codes := map[string][6]model.Code{
		"POST":   {e6009, e6009, 0, 0, 0, 0},
		"PATCH":  {0, e6003, e6008, e6008, e6003, e6003},
		"PUT":    {0, 0, e6008, e6008, e6003, e6003},
		"DELETE": {0, 0, e6008, e6008, e6003, e6003},
	}
	for _, weg := range schreibwege() {
		for s, code := range codes[weg.operation] {
			for _, strict := range []bool{false, true} {
				for _, stern := range []bool{false, true} {
					if stern && weg.operation == "POST" {
						continue
					}
					u, a := schreibAnfrage(t, weg)
					u.k.StrictCoverage = strict
					zustandsFall(u, s, "3")
					vorherCoverage := maps.Clone(u.co.m)
					u.setzeMutation(weg.operation, "3", eingabeIDName("3", "neu-"+weg.operation))
					if stern {
						a.Header["If-Match"] = []string{"*"}
					}
					fall := fmt.Sprintf("%+v Zustand=%d strict=%v Stern=%v", weg, s, strict, stern)
					vorher, rev := u.en.inhalt(), u.ws.revision(wsID)
					antwort, err := rufeMitKopfprobe(t, u, a)
					if !reflect.DeepEqual(vorherCoverage, u.co.m) {
						t.Errorf("%s Coverage=%v erwartet=%v", fall, u.co.m, vorherCoverage)
					}
					if code != 0 {
						pruefeFehler(t, fall, err, code)
						u.ohneSchreiben(fall)
						u.unveraendert(vorher, rev, fall)
						continue
					}
					erwarteStatus(t, fall, antwort, err, weg.status)
					soll := erwartetNach(weg.operation, s, "3")
					if !gleichEintrag(u.zustand()["3"], soll) || u.ws.revision(wsID) != rev+1 || u.p.anzahl("Entities.Put") != 1 || u.p.anzahl("Workspaces.Advance") != 1 {
						t.Errorf("%s Zustand=%+v erwartet=%+v Ports=%v", fall, u.zustand()["3"], soll, u.p.ops())
					}
				}
			}
		}
	}
}

func TestSchreibabbruch(t *testing.T) {
	for _, weg := range schreibwege() {
		for _, dar := range []model.Darstellung{
			{ContentType: "application/json", Kennzeichen: model.Kopfzeile{Wert: "2.0"}},
			{ContentType: "application/json", Kennzeichen: model.Kopfzeile{Name: "DataServiceVersion"}},
			{Kennzeichen: model.Kopfzeile{Name: "DataServiceVersion", Wert: "2.0"}},
		} {
			u, a := schreibAnfrage(t, weg)
			u.c.sch.kopf = dar
			vor, rev := u.en.inhalt(), u.ws.revision(wsID)
			antwort, err := rufeMitKopfprobe(t, u, a)
			fall := fmt.Sprintf("%+v %+v", weg, dar)
			pruefeFehler(t, fall, err, e9001)
			u.unveraendert(vor, rev, fall)
			if antwort.Body != nil || u.p.anzahl("Entities.Put") != 1 || u.p.anzahl("Workspaces.Advance") != 1 {
				t.Errorf("%s Antwort=%+v Ports=%v", fall, antwort, u.p.ops())
			}
		}
	}
}

func TestSchreibportfehler(t *testing.T) {
	for _, weg := range schreibwege() {
		for _, stelle := range mutRueckwege() {
			insert := weg.operation == "POST"
			if stelle.stelle == "S17" && weg.operation == "DELETE" || stelle.stelle == "S21" && insert ||
				(stelle.stelle == "S24" || stelle.stelle == "S25") && !insert || stelle.stelle == "S26" && insert {
				continue
			}
			for _, fehler := range []error{errors.New("Portfehler"), context.Canceled, errors.Join(context.Canceled, outbound.ErrBeschaedigt)} {
				if stelle.ohneCtx && errors.Is(fehler, context.Canceled) {
					continue
				}
				u, a := schreibAnfrage(t, weg)
				if stelle.stelle == "S21" {
					u.setzeMutation(weg.operation, "99", eingabeIDName("99", "neu"))
				}
				if stelle.nr > 0 {
					u.p.setzeFehlerBeiNr(stelle.op, stelle.nr, fehler)
				} else {
					u.p.setzeFehler(stelle.op, fehler)
				}
				fall := fmt.Sprintf("%+v %s %v", weg, stelle.stelle, fehler)
				vor, rev := u.en.inhalt(), u.ws.revision(wsID)
				antwort, err := rufeMitKopfprobe(t, u, a)
				if errors.Is(fehler, context.Canceled) {
					if !errors.Is(err, context.Canceled) || fehlercode(err) != 0 {
						t.Errorf("%s Fehler=%v", fall, err)
					}
				} else {
					pruefeFehler(t, fall, err, model.CodeE9001)
				}
				if antwort.Body != nil || antwort.Status != 0 {
					t.Errorf("%s Antwort=%+v", fall, antwort)
				}
				u.unveraendert(vor, rev, fall)
				erwarteMutationsSpan(t, fall, u, wsID, strings.ToLower(weg.operation))
			}
		}
	}
}

func TestSchreibrang(t *testing.T) {
	for _, weg := range schreibwege() {
		for _, seite := range []model.Blaettern{{Modus: model.BlaetternOffset}, {Modus: model.BlaetternSnapshot}, {Modus: model.BlaetternCursor}, {Groesse: 2}, {Token: "x"}} {
			u, a := schreibAnfrage(t, weg)
			leser := u.c.url.f
			u.c.url.f = func(pfad, query string) (model.ODataURL, error) {
				url, err := leser(pfad, query)
				url.Blaettern = seite
				return url, err
			}
			vorWorkspace(t, u, a, model.CodeE6006)
		}
		for _, name := range []string{"If-Match", "If-None-Match"} {
			u, a := schreibAnfrage(t, weg)
			a.Header[name] = []string{"*"}
			a.Header[strings.ToLower(name)] = []string{"*"}
			vorWorkspace(t, u, a, model.CodeE6006)
			a.Header["X-Method-Override"] = []string{"MERGE"}
			u.anzahl(model.Optionen{Filter: &model.FilterOption{}})
			vorWorkspace(t, u, a, model.CodeE6006)
		}
		u, a := schreibAnfrage(t, weg)
		u.k.Dienste[0].Codecs.Eingabe = nil
		a.Header["If-None-Match"] = []string{"*"}
		vorWorkspace(t, u, a, model.CodeE6006)
	}
}

func TestSchreibbestaetigung(t *testing.T) {
	for _, weg := range schreibwege() {
		u, a := schreibAnfrage(t, weg)
		u.tx.nachF = errors.New("Bestätigung abgewiesen")
		vor, rev := u.en.inhalt(), u.ws.revision(wsID)
		antwort, err := rufeMitKopfprobe(t, u, a)
		fall := fmt.Sprintf("%+v", weg)
		pruefeFehler(t, fall, err, e9001)
		u.unveraendert(vor, rev, fall)
		op := "Schreiber.SchreibeAnzahl"
		if weg.operation == "POST" {
			op = "Schreiber.SchreibeEntity"
		}
		if antwort.Body != nil || antwort.Status != 0 || u.p.anzahl(op) != 1 {
			t.Errorf("%s Antwort=%+v Ports=%v", fall, antwort, u.p.ops())
		}
	}
}

func TestSchreibrevision(t *testing.T) {
	for _, weg := range schreibwege() {
		u, _ := schreibAnfrage(t, weg)
		u.dynamisch()
		sperreAmEingang(u, 32)
		var es []model.EntityState
		for i := 11; i < 43; i++ {
			es = append(es, voll(i, "alt"))
		}
		u.en.setze(setProducts, es...)
		dienst := u.mocker()
		var r ergebnisse
		aufEinmal(32, func(i int) {
			id := 11 + i
			if weg.operation == "POST" {
				id += 90
			}
			a := dynAnfrage(weg.operation, fmt.Sprint(id), "neu", wsID)
			a.Methode = weg.verb
			if weg.tunnel {
				a.Header["X-HTTP-Method"] = []string{"MERGE"}
			}
			defer pruefeSchreibanfrage(t, &a)()
			r.nimm(dienst.Mock(u.ctx, a))
		})
		if r.stati[weg.status] != 32 || len(r.codes) != 0 || r.anders != 0 || u.ws.revision(wsID) != 32 {
			t.Errorf("%+v Status=%v Fehler=%v Revision=%d", weg, r.stati, r.codes, u.ws.revision(wsID))
		}
	}
}

func TestSchreibsatzJeDienst(t *testing.T) {
	for _, weg := range schreibwege() {
		for _, v2 := range []bool{false, true} {
			u, a := schreibAnfrage(t, weg)
			if !v2 {
				u.k.Dienste[0].Codecs = u.c.satz(false, "4.0")
			}
			a.Header["X-Method-Override"] = nil
			a.Header["X-HTTP-Method-Override"] = []string{}
			a.Header["x-http-method"] = []string{}
			fall := fmt.Sprintf("%+v V2=%v", weg, v2)
			if !v2 && (weg.verb == "MERGE" || weg.tunnel) {
				vorWorkspace(t, u, a, model.CodeE6002)
				continue
			}
			status := weg.status
			if !v2 {
				status = sollStatus(weg.operation)
			}
			antwort, err := rufeMitKopfprobe(t, u, a)
			erwarteStatus(t, fall, antwort, err, status)
		}
	}
}

func TestLesekopf(t *testing.T) {
	for _, verb := range []string{"GET", "HEAD"} {
		for _, name := range []string{"If-Match", "If-None-Match"} {
			for _, werte := range [][]string{{""}, {"*"}, {"tag", "*"}} {
				u, a := schreibAnfrage(t, schreibweg{verb: verb, operation: "PATCH"})
				a.Header[name] = werte
				a.Header["X-HTTP-Method"] = nil
				antwort, err := rufeMitKopfprobe(t, u, a)
				if err != nil || antwort.Status != 200 || u.p.anzahl("Transaktion.WithWorkspaceTransaction") != 0 {
					t.Errorf("%s %v Status=%d Fehler=%v Ports=%v", verb, a.Header, antwort.Status, err, u.p.ops())
				}
			}
		}
	}
}

func TestSchreibursache(t *testing.T) {
	for _, weg := range schreibwege() {
		for _, fall := range []struct {
			name    string
			wert    string
			ursache model.KompatUrsache
		}{
			{"X-HTTP-Method", "PUT", model.KompatMethode},
			{"X-HTTP-Method-Override", "MERGE", model.KompatMethode},
			{"X-Method-Override", "MERGE", model.KompatMethode},
			{"If-Match", "tag", model.KompatOption},
			{"If-None-Match", "*", model.KompatOption},
		} {
			u, a := schreibAnfrage(t, weg)
			a.Header[fall.name] = []string{fall.wert}
			_, err := rufeMitKopfprobe(t, u, a)
			var k *model.KompatFehler
			if !errors.As(err, &k) || k.Ursache != fall.ursache || k.Ort != "" {
				t.Errorf("%+v %+v Kompatibilität=%+v Fehler=%v Header=%v", weg, fall, k, err, a.Header)
			}
		}
	}
}

func TestSchreibkonkurrenz(t *testing.T) {
	for _, weg := range schreibwege() {
		if weg.operation != "POST" && weg.operation != "DELETE" {
			continue
		}
		id, code := "7", e6009
		if weg.operation == "DELETE" {
			id, code = "2", e6008
		}
		for runde := range 4 {
			u, _ := schreibAnfrage(t, weg)
			u.dynamisch()
			sperreAmEingang(u, 32)
			dienst := u.mocker()
			var r ergebnisse
			aufEinmal(32, func(i int) {
				a := dynAnfrage(weg.verb, id, fmt.Sprint(i), wsID)
				if weg.operation == "DELETE" {
					a.Header["If-Match"] = []string{"*"}
				}
				defer pruefeSchreibanfrage(t, &a)()
				r.nimm(dienst.Mock(u.ctx, a))
			})
			if r.stati[weg.status] != 1 || r.codes[code] != 31 || r.anders != 0 || u.p.anzahl("Entities.Put") != 1 || u.ws.revision(wsID) != 1 {
				t.Errorf("%+v Runde=%d Status=%v Fehler=%v Revision=%d", weg, runde, r.stati, r.codes, u.ws.revision(wsID))
			}
		}
	}
}

func TestSchreibzuordnung(t *testing.T) {
	for _, weg := range schreibwege() {
		for _, entfernt := range []bool{false, true} {
			u, a := schreibAnfrage(t, weg)
			reset := gefuellt("2")
			reset.Version = 4
			u.ws.nach = func(n int) {
				if n != 1 {
					return
				}
				if entfernt {
					u.ws.entferne(wsID)
					return
				}
				u.ws.setze(model.Workspace{ID: wsID, ServiceID: dienstID, BaselineSnapshotID: baselineID, Revision: 5})
				u.en.setze(setProducts, reset)
			}
			antwort, err := rufeMitKopfprobe(t, u, a)
			fall := fmt.Sprintf("%+v entfernt=%v", weg, entfernt)
			if entfernt {
				pruefeFehler(t, fall, err, e7001)
				u.ohneSchreiben(fall)
				continue
			}
			erwarteStatus(t, fall, antwort, err, weg.status)
			adv := u.p.von("Workspaces.Advance")
			if len(adv) != 1 || adv[0].args[1] != int64(5) || u.ws.revision(wsID) != 6 {
				t.Errorf("%s Advance=%v Revision=%d", fall, adv, u.ws.revision(wsID))
			}
		}
	}
}
