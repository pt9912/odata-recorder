package bootstrap_test

import (
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/bootstrap"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// Die Header zum Überschreiben der Methode im Match-Key (SPEC-116 Nr. 5, SPEC-061): die Regeln kommen aus der geladenen
// Konfiguration, der Key aus model.BildeSchluessel. Jede Prüfung läuft als Schleife über die drei Namen.

// varyMethodenNamen ist die Menge von SPEC-116 Nr. 5.
func varyMethodenNamen() []string {
	return []string{"X-HTTP-Method", "X-HTTP-Method-Override", "X-Method-Override"}
}

// varyFuenf ist die Liste der fünf Namen ohne die drei, als Wert von MATCH_VARY_HEADERS.
const varyFuenf = "Accept,OData-Version,Content-Type,If-Match,Prefer"

// varyRegeln lädt die Konfiguration im Modus record mit den Zeilen env und bildet daraus die Regeln wie der Handle.
func varyRegeln(t *testing.T, env ...string) model.SchluesselRegeln {
	t.Helper()
	k := erwarteGueltig(t, append(basis(t), env...)...)
	return varyRegelnAus(k)
}

func varyRegelnAus(k bootstrap.Konfiguration) model.SchluesselRegeln {
	return model.SchluesselRegeln{
		VaryHeaders: k.MatchVaryHeaders, VolatileHeaders: k.VolatileHeaders,
		RedactHeaders: k.RedactHeaders, RedactQueryParams: k.RedactQueryParams,
		InvalidEncoding: model.KodierungsModus(k.MatchInvalidEncoding), BodyMode: model.BodyModus(k.MatchBodyMode),
	}
}

// varyKey bildet den Key einer Anfrage an `/odata/Links('a')` mit den Headern h; die Map wird nicht verändert.
func varyKey(t *testing.T, r model.SchluesselRegeln, methode string, h map[string][]string, body string) string {
	t.Helper()
	s, err := model.BildeSchluessel(model.SchluesselEingabe{
		Method: methode, ServiceID: "ref", Path: "/Links('a')", Header: h, Body: []byte(body), RequestRedaction: model.RedactionNone,
	}, r)
	if err != nil {
		t.Fatalf("BildeSchluessel(%s %v): %v", methode, h, err)
	}
	return s.MatchKey
}

// varyGrund sind die Header jeder Anfrage dieser Tests: je einer der fünf übrigen Namen der Vorgabe und ein Name außerhalb.
func varyGrund() map[string][]string {
	return map[string][]string{
		"Accept": {"application/json"}, "Odata-Version": {"4.0"}, "Content-Type": {"application/json"},
		"If-Match": {`W/"1"`}, "Prefer": {"return=minimal"}, "X-Anderer": {"MERGE"},
	}
}

// varyMit liefert varyGrund mit den Einträgen zusatz.
func varyMit(zusatz map[string][]string) map[string][]string {
	h := varyGrund()
	for n, w := range zusatz {
		h[n] = w
	}
	return h
}

// TestVaryMethodeVorgabe fängt R2: unter der Vorgabe haben 29 Anfragen gleicher Methode, Adresse und gleichen Bodys paarweise
// verschiedene Keys. Die Menge: fehlt (1); je Name × Wert leer, `MERGE`, `merge`, `PUT`, `DELETE`, `FOO` (18); je Name zwei
// Wertzeilen in beiden Folgen (6); je Paar zweier Namen (3) und alle drei (1) mit `MERGE`. Der Name zählt ohne Schreibweise, der
// Wert ohne Leerraum am Rand; die Methode des Keys bleibt die des Requests, auch an `GET`.
func TestVaryMethodeVorgabe(t *testing.T) {
	r := varyRegeln(t)
	namen := varyMethodenNamen()
	keys := map[string]string{}
	trage := func(was string, h map[string][]string) {
		t.Helper()
		k := varyKey(t, r, "POST", varyMit(h), `{"Ziel":"x"}`)
		if vorher, da := keys[k]; da {
			t.Errorf("%s hat denselben Key wie %s", was, vorher)
		}
		keys[k] = was
	}
	trage("fehlt", nil)
	for _, n := range namen {
		for _, w := range []string{"", "MERGE", "merge", "PUT", "DELETE", "FOO"} {
			trage(n+"="+w, map[string][]string{n: {w}})
		}
		trage(n+"=MERGE,PUT", map[string][]string{n: {"MERGE", "PUT"}})
		trage(n+"=PUT,MERGE", map[string][]string{n: {"PUT", "MERGE"}})
	}
	for i := range namen {
		for j := i + 1; j < len(namen); j++ {
			trage(namen[i]+"+"+namen[j], map[string][]string{namen[i]: {"MERGE"}, namen[j]: {"MERGE"}})
		}
	}
	trage("alle drei", map[string][]string{namen[0]: {"MERGE"}, namen[1]: {"MERGE"}, namen[2]: {"MERGE"}})
	if len(keys) != 29 {
		t.Errorf("%d verschiedene Keys, erwartet 29", len(keys))
	}

	for _, n := range namen {
		soll := varyKey(t, r, "POST", varyMit(map[string][]string{n: {"MERGE"}}), `{"Ziel":"x"}`)
		for _, schreibweise := range []string{strings.ToLower(n), strings.ToUpper(n), strings.ReplaceAll(n, "HTTP", "Http")} {
			if got := varyKey(t, r, "POST", varyMit(map[string][]string{schreibweise: {"MERGE"}}), `{"Ziel":"x"}`); got != soll {
				t.Errorf("Name %s: anderer Key als %s", schreibweise, n)
			}
		}
		for _, w := range []string{" MERGE", "MERGE\t", " \tMERGE \t"} {
			if got := varyKey(t, r, "POST", varyMit(map[string][]string{n: {w}}), `{"Ziel":"x"}`); got != soll {
				t.Errorf("%s=%q: anderer Key als MERGE", n, w)
			}
		}
		// Zwei Schreibweisen des Namens: die Werte folgen in der Bytefolge der Namen (SPEC-115 Nr. 2).
		zwei := varyMit(map[string][]string{strings.ToUpper(n): {"MERGE"}, strings.ToLower(n): {"PUT"}})
		if got := varyKey(t, r, "POST", zwei, `{"Ziel":"x"}`); got != varyKey(t, r, "POST", varyMit(map[string][]string{n: {"MERGE", "PUT"}}), `{"Ziel":"x"}`) {
			t.Errorf("%s in zwei Schreibweisen: nicht zusammengeführt", n)
		}
		// An GET: der Header geht ein, die Methode des Keys bleibt GET.
		get := varyKey(t, r, "GET", varyMit(map[string][]string{n: {"DELETE"}}), "")
		if get == varyKey(t, r, "GET", varyGrund(), "") || get == varyKey(t, r, "DELETE", varyGrund(), "") {
			t.Errorf("GET mit %s=DELETE: Key gleich GET ohne Header oder DELETE", n)
		}
	}
}

// TestVaryMethodeOhneHeader fängt R3: eine Anfrage ohne die drei Header hat unter der Vorgabe denselben Key wie unter den fünf
// Namen ohne die drei; Schleife über sieben Methoden × mit und ohne Body × mit und ohne die übrigen Header (28 Fälle).
func TestVaryMethodeOhneHeader(t *testing.T) {
	neu, alt := varyRegeln(t), varyRegeln(t, "MATCH_VARY_HEADERS="+varyFuenf)
	n := 0
	for _, m := range []string{"GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "MERGE"} {
		for _, body := range []string{"", `{"Ziel":"x"}`} {
			for _, h := range []map[string][]string{varyGrund(), {}} {
				if a, b := varyKey(t, neu, m, h, body), varyKey(t, alt, m, h, body); a != b {
					t.Errorf("%s mit Body %q, Header %v: Key unter der Vorgabe %s, unter den fünf %s", m, body, h, a, b)
				}
				n++
			}
		}
	}
	if n != 28 {
		t.Errorf("%d Fälle, erwartet 28", n)
	}
}

// TestVaryMethodeEigeneListe fängt R4: eine eigene Liste ersetzt die Vorgabe (SPEC-110 Nr. 1). Ohne die drei gehen sie nicht ein,
// `none` ergibt keinen Vary-Header, `Accept,X-HTTP-Method` nimmt allein diesen der drei auf; Schleife über die drei Namen.
func TestVaryMethodeEigeneListe(t *testing.T) {
	for _, f := range []struct {
		liste string
		ein   map[string]bool
	}{
		{"Accept", map[string]bool{}},
		{"none", map[string]bool{}},
		{"Accept,X-HTTP-Method", map[string]bool{"X-HTTP-Method": true}},
		{"Accept,x-http-method-override", map[string]bool{"X-HTTP-Method-Override": true}},
	} {
		r := varyRegeln(t, "MATCH_VARY_HEADERS="+f.liste)
		ohne := varyKey(t, r, "POST", varyGrund(), `{"Ziel":"x"}`)
		for _, n := range varyMethodenNamen() {
			mit := varyKey(t, r, "POST", varyMit(map[string][]string{n: {"MERGE"}}), `{"Ziel":"x"}`)
			if (mit != ohne) != f.ein[n] {
				t.Errorf("MATCH_VARY_HEADERS=%s, %s=MERGE: geht ein %v, erwartet %v", f.liste, n, mit != ohne, f.ein[n])
			}
		}
	}
	// none: auch die übrigen Header gehen nicht ein.
	r := varyRegeln(t, "MATCH_VARY_HEADERS=none")
	if varyKey(t, r, "POST", varyGrund(), "") != varyKey(t, r, "POST", map[string][]string{}, "") {
		t.Error("MATCH_VARY_HEADERS=none: ein Header geht ein")
	}
}

// TestVaryMethodeAusgenommen fängt R5: ein Name der drei in REDACT_HEADERS oder VOLATILE_HEADERS geht nicht ein, die beiden
// anderen Namen gehen weiter ein; Schleife über die drei Namen × die zwei Listen (6 Fälle), Schreibweise des Namens klein.
func TestVaryMethodeAusgenommen(t *testing.T) {
	namen := varyMethodenNamen()
	for _, liste := range []string{"REDACT_HEADERS", "VOLATILE_HEADERS"} {
		for _, aus := range namen {
			r := varyRegeln(t, liste+"="+strings.ToLower(aus))
			ohne := varyKey(t, r, "POST", varyGrund(), `{"Ziel":"x"}`)
			for _, n := range namen {
				mit := varyKey(t, r, "POST", varyMit(map[string][]string{n: {"MERGE"}}), `{"Ziel":"x"}`)
				if (mit != ohne) != (n != aus) {
					t.Errorf("%s=%s, %s=MERGE: geht ein %v, erwartet %v", liste, aus, n, mit != ohne, n != aus)
				}
			}
		}
	}
}
