package integration_test

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

type v2Mutation struct {
	verb, tunnel, pfad, id string
	status                 int
}

func v2Wege() []v2Mutation {
	const set = "/odata/Products"
	const einzeln = set + "(1)"
	return []v2Mutation{
		{"POST", "", set, "7", 201},
		{"PATCH", "", einzeln, "1", 200},
		{"MERGE", "", einzeln, "1", 200},
		{"POST", "MERGE", einzeln, "1", 200},
		{"PUT", "", einzeln, "1", 204},
		{"DELETE", "", einzeln, "1", 200},
	}
}

func (weg v2Mutation) sende(w *v2Welt, c *client, body, prefer string) antwort {
	k := kopf(w.ws)
	k["Content-Type"] = "application/json"
	k["X-CSRF-Token"] = "fremd"
	if weg.tunnel != "" {
		k["X-HTTP-Method"] = weg.tunnel
	}
	if prefer != "-" {
		k["Prefer"] = prefer
	}
	return c.roh(weg.verb, weg.pfad, k, body)
}

func pruefeV2Schreibantwort(t *testing.T, weg v2Mutation, a antwort) {
	t.Helper()
	if a.status != weg.status || a.header.Get("DataServiceVersion") != "2.0" {
		t.Fatalf("%+v Status=%d Kopf=%v Body=%s", weg, a.status, a.header, a.body)
	}
	for _, name := range []string{"ETag", "Preference-Applied", "OData-EntityId", "X-CSRF-Token"} {
		if len(a.header.Values(name)) != 0 {
			t.Errorf("%+v %s=%v", weg, name, a.header.Values(name))
		}
	}
	if weg.status != 201 {
		if len(a.body) != 0 || len(a.header.Values("Content-Type")) != 0 || len(a.header.Values("Location")) != 0 {
			t.Errorf("%+v Kopf=%v Body=%q", weg, a.header, a.body)
		}
		return
	}
	var x struct {
		D struct {
			Meta struct{ URI string } `json:"__metadata"`
		}
	}
	ort := v2Basis + "/odata/Products(" + weg.id + ")"
	if json.Unmarshal(a.body, &x) != nil || x.D.Meta.URI != ort || a.header.Get("Location") != ort ||
		!strings.HasPrefix(a.header.Get("Content-Type"), "application/json") {
		t.Fatalf("Insert Kopf=%v Body=%s, erwartet %s", a.header, a.body, ort)
	}
}

func TestV2Mutationen(t *testing.T) {
	w := v2Aufbau(t)
	h, c := w.start("mock")
	frage := w.anfrageAn(c)
	zweiter, err := h.Workspaces().Create(context.Background(), w.ws.BaselineSnapshotID, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, weg := range v2Wege() {
		for _, prefer := range []string{"-", "", "return=minimal", "return=representation"} {
			body := fmt.Sprintf(`{"Id":%s,"Name":"neu"}`, weg.id)
			if weg.verb == "DELETE" {
				body = "kein JSON"
			}
			pruefeV2Schreibantwort(t, weg, weg.sende(w, c, body, prefer))
			pfad := "/odata/Products(" + weg.id + ")"
			einzel := frage("GET", pfad)
			menge := frage("GET", "/odata/Products")
			if weg.verb == "DELETE" {
				if einzel.status != 404 || strings.Contains(string(menge.body), `"Id":1`) {
					t.Fatalf("DELETE: %s %s", einzel.body, menge.body)
				}
			} else if einzel.status != 200 || !strings.Contains(string(einzel.body), `"Name":"neu"`) || !strings.Contains(string(menge.body), `"Name":"neu"`) {
				t.Fatalf("%+v: %s %s", weg, einzel.body, menge.body)
			}
			fremd := c.roh("GET", "/odata/Products", kopf(zweiter), "")
			if fremd.status != 200 || !strings.Contains(string(fremd.body), `"Name":"Anvil"`) || strings.Contains(string(fremd.body), `"Name":"neu"`) {
				t.Fatalf("Zweiter Workspace: %s", fremd.body)
			}
			wieder := weg.sende(w, c, body, prefer)
			switch {
			case weg.status == 201:
				v2Fehlerobjekt(t, "Insert doppelt", wieder, 409, "ODR-E6009")
			case weg.verb == "DELETE":
				v2Fehlerobjekt(t, "Delete doppelt", wieder, 404, "ODR-E6008")
			default:
				pruefeV2Schreibantwort(t, weg, wieder)
			}
			if _, err := h.Workspaces().Reset(context.Background(), w.ws.ID); err != nil {
				t.Fatal(err)
			}
			if r := frage("GET", "/odata/Products"); !strings.Contains(string(r.body), `"Name":"Anvil"`) || strings.Contains(string(r.body), `"Name":"neu"`) {
				t.Fatalf("Reset: %s", r.body)
			}
		}
	}
}

func TestV2MutationenNebenV4(t *testing.T) {
	g := v2GemischtAufbau(t)
	h := hochgefahren(context.Background(), t, g.konfig("mock", []string{"v4", "v2"}, "ETAG_ENABLED=true"))
	c := neuerClient(t, h.Adresse())
	for _, dienst := range []string{"v4", "v2"} {
		url := "/" + dienst + "/Products(1)"
		for _, verb := range []string{"PATCH", "MERGE", "POST"} {
			k := kopf(g.ws[dienst])
			k["Content-Type"] = "application/json"
			k["Prefer"] = "return=representation"
			k["If-Match"] = "*"
			if verb == "POST" {
				k["X-HTTP-Method"] = "MERGE"
			}
			r := c.roh(verb, url, k, `{"Name":"wechsel"}`)
			switch {
			case dienst == "v2":
				pruefeV2Schreibantwort(t, v2Mutation{verb: verb, pfad: url, status: 200}, r)
			case verb == "PATCH":
				if r.status != 200 || r.header.Get("ETag") == "" || r.header.Get("Preference-Applied") != "return=representation" || !strings.Contains(string(r.body), `"Name":"wechsel"`) {
					t.Errorf("%s %s %d %v %s", dienst, verb, r.status, r.header, r.body)
				}
			case r.status != 501 || !strings.Contains(string(r.body), "ODR-E6002"):
				t.Errorf("%s %s %d %s", dienst, verb, r.status, r.body)
			}
		}
	}
}
