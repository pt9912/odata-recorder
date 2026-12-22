package integration_test

import (
	"context"
	"encoding/json"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/adapters/driven/sqlite"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

const (
	v2ZeitErster    = "2024-01-02T03:04:05.123456789123+02:00"
	v2ZeitZweiter   = "2024-01-01T22:04:05.123456789123-03:00"
	v2ZeitDritter   = "2024-01-01T22:04:04.123456789123-03:00"
	v2ZeitGeaendert = "2024-01-02T03:04:05.123456789123+03:00"
)

func v2ZeitProdukt(produkt, id, wert string) string {
	name := `"Id":` + id + ","
	return strings.Replace(produkt, name, name+`"Versetzt":`+strconv.Quote(wert)+",", 1)
}

func v2ZeitStart(t *testing.T, erster, zweiter string) *v2Welt {
	t.Helper()
	meta := strings.Replace(v2Metadaten, `<Property Name="Created" Type="Edm.DateTime"/>`,
		`<Property Name="Created" Type="Edm.DateTime"/><Property Name="Versetzt" Type="Edm.DateTimeOffset"/>`, 1)
	collection := `{"d":{"results":[` + v2ZeitProdukt(v2Produkt1, "1", erster) + "," +
		v2ZeitProdukt(v2Produkt2, "2", zweiter) + "," + v2ZeitProdukt(v2Produkt3, "3", v2ZeitDritter) + `]}}`
	ref := neuerV2DienstMit(t, func(pfad, _ string, _ bool) (string, string, bool) {
		switch pfad {
		case "/odata/$metadata":
			return v2TypXML, meta, true
		case "/odata/Products":
			return v2TypJSON, collection, true
		}
		return "", "", false
	})
	a := []v2Austausch{
		{"Zeit-Metadaten", "/odata/$metadata", "application/xml", v2TypXML, meta},
		{"Zeitwerte", "/odata/Products", acceptJSON, v2TypJSON, collection},
	}
	w := v2AufbauVon(t, ref, a, v2HashVon(meta))
	if len(w.aufgenommen) != len(a) || w.aufgenommen[1].status != 200 || string(w.aufgenommen[1].body) != collection {
		t.Fatal("Aufzeichnung hat die JSON-Zeitwerte nicht unverändert geliefert")
	}
	return w
}

func v2ZeitLies(t *testing.T, frage func(string, string, ...string) antwort, id, will string) {
	t.Helper()
	r := frage("GET", "/odata/Products("+id+")")
	if r.status != 200 {
		t.Fatalf("Entity %s: %d %s", id, r.status, r.body)
	}
	props := v2ProduktAus(t, r.body, -1)
	if got := string(props["Versetzt"]); got != strconv.Quote(will) {
		t.Errorf("Versetzt %s: %q, erwartet %q", id, got, will)
	}
	if id == "1" && string(props["Created"]) != `"\/Date(1577934245000)\/"` {
		t.Errorf("Created: %s", props["Created"])
	}
}

// TestV2ZeitpayloadRundlauf prüft Aufzeichnung, Import, Mock-Lesen, Ansicht nach UTC und Wiederherstellung.
func TestV2ZeitpayloadRundlauf(t *testing.T) {
	w := v2ZeitStart(t, v2ZeitErster, v2ZeitZweiter)
	ctx := context.Background()
	h, c := w.start("mock")
	frage := w.anfrageAn(c)
	v2ZeitLies(t, frage, "1", v2ZeitErster)
	v2ZeitLies(t, frage, "2", v2ZeitZweiter)
	for _, f := range []struct{ query, ids string }{
		{"$filter=" + url.PathEscape("Versetzt eq 2024-01-02T01:04:05.123456789123Z"), "1,2"},
		{"$orderby=Versetzt", "3,1,2"},
	} {
		r := frage("GET", "/odata/Products?"+f.query)
		if r.status != 200 {
			t.Fatalf("%s: %d %s", f.query, r.status, r.body)
		}
		items, _ := v2Elemente(t, r.body)
		if ids := v2Ids(t, items); ids != f.ids {
			t.Errorf("%s: Ids %s, erwartet %s", f.query, ids, f.ids)
		}
	}
	db, err := sqlite.Open(ctx, filepath.Join(w.dir, "odata-recorder.db"), sqlite.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	es, err := db.Entities().Get(ctx, w.ws.ID, "Products", "1")
	if err != nil || !strings.Contains(es.Payload, `"Versetzt":`+strconv.Quote(v2ZeitErster)) {
		t.Fatalf("Baseline-Payload: %s %v", es.Payload, err)
	}
	snap, err := h.Snapshots().Create(ctx, w.ws.ID, "Zeitwerte")
	if err != nil {
		t.Fatal(err)
	}
	v2ZeitAenderePayload(t, db, es, v2ZeitGeaendert)
	v2ZeitLies(t, frage, "1", v2ZeitGeaendert)
	if _, err := h.Workspaces().Restore(ctx, w.ws.ID, snap.ID); err != nil {
		t.Fatal(err)
	}
	v2ZeitLies(t, frage, "1", v2ZeitErster)
	restauriert, err := db.Entities().Get(ctx, w.ws.ID, "Products", "1")
	if err != nil || restauriert.Payload != es.Payload {
		t.Errorf("Restaurierter Payload: %s %v, erwartet %s", restauriert.Payload, err, es.Payload)
	}

	v2ZeitAenderePayload(t, db, es, "2024-01-02T03:04:05")
	v2Fehlerobjekt(t, "versatzlose Speicherzeit", frage("GET", "/odata/Products(1)"), 500, "ODR-E9001", "2024-01-02T03:04:05")
}

func v2ZeitAenderePayload(t *testing.T, db *sqlite.DB, es model.EntityState, wert string) {
	t.Helper()
	es.Payload = strings.Replace(es.Payload, strconv.Quote(v2ZeitErster), strconv.Quote(wert), 1)
	if err := db.Entities().Put(context.Background(), es); err != nil {
		t.Fatal(err)
	}
}

// TestV2ZeitpayloadSchluessel verfolgt dieselbe Entity über unterscheidbare lokale Zeiten desselben Zeitpunkts.
func TestV2ZeitpayloadSchluessel(t *testing.T) {
	const utc = "2024-01-02T01:04:05.123456789123Z"
	const alt = `<EntityType Name="KDateTime"><Key><PropertyRef Name="Id"/></Key><Property Name="Id" Type="Edm.DateTime"`
	meta := strings.Replace(v2Metadaten, alt, strings.Replace(alt, `"Edm.DateTime"`, `"Edm.DateTimeOffset"`, 1), 1)
	collection := `{"d":{"results":[{"Id":` + strconv.Quote(v2ZeitErster) + `,"Name":"Versetzte Zeit"}]}}`
	ref := neuerV2DienstMit(t, func(pfad, _ string, _ bool) (string, string, bool) {
		switch pfad {
		case "/odata/$metadata":
			return v2TypXML, meta, true
		case "/odata/KDateTime":
			return v2TypJSON, collection, true
		}
		return "", "", false
	})
	w := v2AufbauVon(t, ref, []v2Austausch{
		{"Zeit-Metadaten", "/odata/$metadata", "application/xml", v2TypXML, meta},
		{"Zeitschlüssel", "/odata/KDateTime", acceptJSON, v2TypJSON, collection},
	}, v2HashVon(meta))
	frage := w.mock()
	wantURI := v2Basis + "/odata/KDateTime(datetimeoffset'2024-01-02T01%3A04%3A05.123456789123Z')"
	for _, schluessel := range []string{utc, "datetimeoffset'" + v2ZeitErster + "'", v2ZeitZweiter} {
		r := frage("GET", "/odata/KDateTime("+schluessel+")")
		if r.status != 200 {
			t.Fatalf("Schlüssel %s: %d %s", schluessel, r.status, r.body)
		}
		p := v2ProduktAus(t, r.body, -1)
		var m struct {
			URI string `json:"uri"`
		}
		if err := json.Unmarshal(p["__metadata"], &m); err != nil || m.URI != wantURI || string(p["Id"]) != strconv.Quote(v2ZeitErster) {
			t.Errorf("Schlüssel %s, URI %s, Id %s: %v", schluessel, m.URI, p["Id"], err)
		}
		uri := strings.TrimPrefix(m.URI, v2Basis)
		folge := frage("GET", uri)
		if folge.status != 200 || string(folge.body) != string(r.body) {
			t.Errorf("Folgeadresse %s: %d %s", uri, folge.status, folge.body)
		}
	}
}

// TestV2ZeitpayloadGleichstand prüft die sechs Vergleiche beidseitig bei UTC-Gleichheit und Ordnung,
// beide Sortierrichtungen und den unveränderten Versatz in den gelesenen Entities.
func TestV2ZeitpayloadGleichstand(t *testing.T) {
	for _, zeiten := range [][2]string{{v2ZeitErster, v2ZeitZweiter}, {v2ZeitZweiter, v2ZeitErster}} {
		w := v2ZeitStart(t, zeiten[0], zeiten[1])
		frage := w.mock()
		werte := map[string]string{"1": zeiten[0], "2": zeiten[1], "3": v2ZeitDritter}
		pruefe := func(query, want string) {
			t.Helper()
			r := frage("GET", "/odata/Products?"+query)
			if r.status != 200 {
				t.Fatalf("%s: %d %s", query, r.status, r.body)
			}
			items, _ := v2Elemente(t, r.body)
			if ids := v2Ids(t, items); ids != want {
				t.Errorf("%s: Ids %q, erwartet %q", query, ids, want)
			}
			for _, item := range items {
				p := v2Mitglieder(t, item)
				if got := string(p["Versetzt"]); got != strconv.Quote(werte[string(p["Id"])]) {
					t.Errorf("%s, Id %s: Versetzt %s", query, p["Id"], got)
				}
			}
		}
		for _, f := range []struct {
			op, invers, gleichErste, gleichDritte string
		}{
			{"eq", "eq", "1,2", "3"},
			{"ne", "ne", "3", "1,2"},
			{"lt", "gt", "3", ""},
			{"le", "ge", "1,2,3", "3"},
			{"gt", "lt", "", "1,2"},
			{"ge", "le", "1,2", "1,2,3"},
		} {
			for _, grenze := range []struct{ literal, ids string }{
				{"2024-01-02T01:04:05.123456789123Z", f.gleichErste},
				{"2024-01-02T01:04:04.123456789123Z", f.gleichDritte},
			} {
				pruefe("$filter="+url.PathEscape("Versetzt "+f.op+" "+grenze.literal), grenze.ids)
				pruefe("$filter="+url.PathEscape(grenze.literal+" "+f.invers+" Versetzt"), grenze.ids)
			}
		}
		pruefe("$orderby=Versetzt%20asc", "3,1,2")
		pruefe("$orderby=Versetzt%20desc", "1,2,3")
	}
}
