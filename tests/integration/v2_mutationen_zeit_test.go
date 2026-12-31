package integration_test

import (
	"context"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestV2ZeitSchreiben(t *testing.T) {
	for _, format := range []string{"sap", "iso8601"} {
		t.Run(format, func(t *testing.T) {
			w := v2ZeitStart(t, v2ZeitErster, v2ZeitZweiter)
			h, c := w.start("mock", "SERVICE_DATETIME_FORMAT="+format)
			frage := w.anfrageAn(c)
			ctx := context.Background()
			for i, weg := range v2Wege() {
				if weg.verb != "DELETE" {
					for _, roh := range []string{`"kein Datum"`, `"2024-02-31T03:04:05"`, `"2024-01-02T03:04:05+25:00"`} {
						vor := w.stand()
						r := weg.sende(w, c, fmt.Sprintf(`{"Id":%s,"Versetzt":%s}`, weg.id, roh), "-")
						if r.status != 400 || !strings.Contains(string(r.body), "ODR-E6007") || !reflect.DeepEqual(vor, w.stand()) {
							t.Fatalf("%+v Zeit %s: %d %s", weg, roh, r.status, r.body)
						}
					}
				}
				body := fmt.Sprintf(`{"Id":%s,"Versetzt":%q}`, weg.id, v2ZeitGeaendert)
				pruefeV2Schreibantwort(t, weg, weg.sende(w, c, body, "-"))
				pruefeV2Zeitstand(t, w, frage, weg)
				snap, err := h.Snapshots().Create(ctx, w.ws.ID, "Zeit"+strconv.Itoa(i))
				if err != nil {
					t.Fatal(err)
				}
				if _, err := h.Workspaces().Reset(ctx, w.ws.ID); err != nil {
					t.Fatal(err)
				}
				if _, err := h.Workspaces().Restore(ctx, w.ws.ID, snap.ID); err != nil {
					t.Fatal(err)
				}
				pruefeV2Zeitstand(t, w, frage, weg)
				if _, err := h.Workspaces().Reset(ctx, w.ws.ID); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

func pruefeV2Zeitstand(t *testing.T, w *v2Welt, frage func(string, string, ...string) antwort, weg v2Mutation) {
	t.Helper()
	r := frage("GET", "/odata/Products("+weg.id+")")
	for _, e := range w.stand().entities {
		if e.EntityKey != weg.id || e.EntitySet != "Products" {
			continue
		}
		if weg.verb == "DELETE" {
			if !e.Deleted || r.status != 404 {
				t.Errorf("DELETE %+v %d", e, r.status)
			}
			return
		}
		if r.status != 200 || !strings.Contains(e.Payload, strconv.Quote(v2ZeitGeaendert)) ||
			string(v2ProduktAus(t, r.body, -1)["Versetzt"]) != strconv.Quote(v2ZeitGeaendert) {
			t.Errorf("%+v Zeitwert %s %d %s", weg, e.Payload, r.status, r.body)
		}
		return
	}
	t.Fatalf("%+v Zustand fehlt", weg)
}

func zeitSchluesselWelt(t *testing.T) *v2Welt {
	t.Helper()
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
	return w
}

func TestV2ZeitSchluesselSchreiben(t *testing.T) {
	const set = "/odata/KDateTime"
	const zeit = "2024-01-02T01:04:05.123456789123Z"
	for _, format := range []string{"sap", "iso8601"} {
		w := zeitSchluesselWelt(t)
		h, c := w.start("mock", "SERVICE_DATETIME_FORMAT="+format)
		ctx := context.Background()
		frage := w.anfrageAn(c)
		for i, weg := range v2Wege() {
			key := v2ZeitErster
			weg.pfad = set + "(datetimeoffset'" + v2ZeitZweiter + "')"
			if weg.verb == "POST" && weg.tunnel == "" {
				key = v2ZeitGeaendert
				weg.pfad = set
			} else {
				falsch := weg
				for _, schlecht := range []string{"2024-02-31T12:00:00Z", "2024-01-02T01:04:05+25:00"} {
					falsch.pfad = set + "(datetimeoffset'" + schlecht + "')"
					vor := w.stand()
					r := falsch.sende(w, c, "{}", "-")
					if r.status != 400 || !strings.Contains(string(r.body), "ODR-E6005") || !reflect.DeepEqual(vor, w.stand()) {
						t.Fatalf("%+v Zeit-Schlüssel %d %s", falsch, r.status, r.body)
					}
				}
			}
			snap, err := h.Snapshots().Create(ctx, w.ws.ID, "VorZeit"+strconv.Itoa(i))
			if err != nil {
				t.Fatal(err)
			}
			body := fmt.Sprintf(`{"Id":%q,"Name":"versetzt"}`, key)
			if weg.verb == "DELETE" {
				body = "kein JSON"
			}
			r := weg.sende(w, c, body, "-")
			if r.status != weg.status {
				t.Fatalf("%+v %d %s", weg, r.status, r.body)
			}
			adresse := v2Basis + set + "(datetimeoffset'" + strings.ReplaceAll(zeit, ":", "%3A") + "')"
			if weg.status == 201 {
				adresse = strings.Replace(adresse, "01%3A04", "00%3A04", 1)
				if r.header.Get("Location") != adresse {
					t.Fatalf("Location %s erwartet %s", r.header.Get("Location"), adresse)
				}
			}
			lesen := frage("GET", strings.TrimPrefix(adresse, v2Basis))
			if weg.verb == "DELETE" {
				if lesen.status != 404 {
					t.Fatalf("DELETE %d %s", lesen.status, lesen.body)
				}
			} else if lesen.status != 200 || !strings.Contains(string(lesen.body), `"Name":"versetzt"`) {
				t.Fatalf("%+v GET %d %s", weg, lesen.status, lesen.body)
			}
			if _, err := h.Workspaces().Restore(ctx, w.ws.ID, snap.ID); err != nil {
				t.Fatal(err)
			}
			alt := frage("GET", set+"("+zeit+")")
			if alt.status != 200 || string(v2ProduktAus(t, alt.body, -1)["Id"]) != strconv.Quote(v2ZeitErster) {
				t.Fatalf("Restore %d %s", alt.status, alt.body)
			}
		}
	}
}

func TestV2ZeitMillisekunden(t *testing.T) {
	const iso = "1970-01-01T05:30:00.001+05:30"
	const sap = "/Date(1+0530)/"
	for _, format := range []string{"sap", "iso8601"} {
		w := v2ZeitStart(t, v2ZeitErster, v2ZeitZweiter)
		h, c := w.start("mock", "SERVICE_DATETIME_FORMAT="+format)
		ctx := context.Background()
		frage := w.anfrageAn(c)
		soll := iso
		if format == "sap" {
			soll = sap
		}
		for _, weg := range v2Wege() {
			if weg.verb == "DELETE" {
				continue
			}
			for i, wert := range []string{iso, sap, "1970-01-01T00:00:00.001"} {
				erwartet := soll
				if i == 2 {
					erwartet = "1970-01-01T00:00:00.001+00:00"
					if format == "sap" {
						erwartet = "/Date(1+0000)/"
					}
				}
				body := fmt.Sprintf(`{"Id":%s,"Versetzt":%q,"Created":"/Date(1)/"}`, weg.id, wert)
				pruefeV2Schreibantwort(t, weg, weg.sende(w, c, body, "-"))
				snap, err := h.Snapshots().Create(ctx, w.ws.ID, fmt.Sprintf("Millis%s%d%s", weg.verb, i, weg.tunnel))
				if err != nil {
					t.Fatal(err)
				}
				for _, restore := range []bool{false, true} {
					if restore {
						if _, err := h.Workspaces().Reset(ctx, w.ws.ID); err != nil {
							t.Fatal(err)
						}
						if _, err := h.Workspaces().Restore(ctx, w.ws.ID, snap.ID); err != nil {
							t.Fatal(err)
						}
					}
					r := frage("GET", "/odata/Products("+weg.id+")")
					if r.status != 200 {
						t.Fatalf("%+v Zeit %s %d %s", weg, wert, r.status, r.body)
					}
					felder := v2ProduktAus(t, r.body, -1)
					if strings.ReplaceAll(string(felder["Versetzt"]), `\/`, "/") != strconv.Quote(erwartet) {
						t.Fatalf("%+v %s Zeit %s statt %s", weg, format, felder["Versetzt"], erwartet)
					}
				}
				if _, err := h.Workspaces().Reset(ctx, w.ws.ID); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
}
