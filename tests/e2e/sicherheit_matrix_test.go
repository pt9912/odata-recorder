package e2e_test

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/bootstrap"
	"github.com/pt9912/odata-recorder/tests/e2e/fixture"
)

// Die Matrix Ort × Name am gebauten Binary (SPEC-041 Nr. 11, LH-QA-04, LH-FA-14): jede Zelle trägt genau einen Wert `MTX-<Nummer>-Z` und hat ein Soll. Nach
// Aufzeichnen, Import, Workspace, Snapshot und Abspielen steht kein Wert einer Zelle geschwärzt oder verworfen in einem Artefakt oder einer Antwort; jeder
// Wert einer Zelle Klartext steht nach der Aufzeichnung unter DATA_DIR. Die Namensmengen und die Zeilen sind Literale.

// Das Soll einer Zelle.
const (
	sicherheitGeschwaerzt = "geschwärzt"
	sicherheitVerworfen   = "verworfen"
	sicherheitKlartext    = "Klartext"
)

// Die Gründe einer Zelle Klartext.
const (
	sicherheitOffenURL    = "noch nicht geliefert: URL-Header und Query-Namen (SPEC-115 Nr. 3 und 8, SPEC-084)"
	sicherheitOffenString = "noch nicht geliefert: URL in Strings (SPEC-118 Nr. 13)"
	sicherheitUngelistet  = "nicht gelisteter Name"
	sicherheitGrenze      = "bestätigte Grenze (LH-FA-14.a)"
)

// sicherheitMatrixEnt ist der Wert unter einem Namen aus J in der Entity der Collection, die der Import liest; er ist keine Zelle und steht nirgends.
const sicherheitMatrixEnt = "MTX-9999-Z"

// sicherheitMatrixSpur ist der Wert der Property des Modells in dieser Entity.
const sicherheitMatrixSpur = "SPUR-MTX-ENTITY-Z"

// sicherheitMatrixEntities ist die `entity_count` der Import-Antwort: die eine Entity der Collection der Products (SPEC-041 Nr. 11 d).
const sicherheitMatrixEntities = 1

func sicherheitMatrixJ() []string {
	return []string{"password", "passwd", "secret", "client_secret", "access_token", "refresh_token", "api_key"}
}

// sicherheitMatrixQ sind die dreizehn Namen von SPEC-084; sicherheitMatrixQOffen die vier davon, die die wirksame Liste noch nicht trägt.
func sicherheitMatrixQ() []string {
	return []string{"access_token", "token", "api_key", "apikey", "key", "sig", "signature", "code", "client_secret", "password", "passwd", "secret", "refresh_token"}
}

func sicherheitMatrixQOffen() []string {
	return []string{"password", "passwd", "secret", "refresh_token"}
}

func sicherheitMatrixU() []string {
	return []string{"Location", "Content-Location", "Link", "Refresh", "OData-EntityId", "OData-Location", "Referer", "X-Original-URL"}
}

func sicherheitMatrixA() []string {
	return []string{"@odata.context", "@odata.nextLink", "@odata.deltaLink", "@odata.id", "@odata.editLink", "@odata.readLink", "@odata.mediaReadLink",
		"@odata.navigationLink", "@odata.associationLink", "__next", "__delta", "uri"}
}

// sicherheitMatrixZahlen sind die Zellen je Zeile und Soll. Die Summen: 99 geschwärzt, 41 verworfen, 451 Klartext, 591 Zellen.
func sicherheitMatrixZahlen() map[string]int {
	return map[string]int{
		"M1 geschwärzt": 7, "M2 geschwärzt": 7, "M3 geschwärzt": 14, "M4 geschwärzt": 7, "M5 verworfen": 7, "M6 verworfen": 27, "M7 verworfen": 7,
		"M8 geschwärzt": 36, "M8 Klartext": 172, "M9 Klartext": 32, "M10 geschwärzt": 28, "M11 Klartext": 180, "M12 Klartext": 15, "M13 Klartext": 15,
		"M14 Klartext": 6, "M15 Klartext": 14, "M16 Klartext": 6, "M17 Klartext": 8, "M18 Klartext": 3,
	}
}

type sicherheitZelle struct{ zeile, ort, soll, grund, wert string }

func (z sicherheitZelle) String() string {
	return fmt.Sprintf("Zelle %s %s (%s, Soll %s %s)", z.zeile, z.ort, z.wert, z.soll, z.grund)
}

// sicherheitAustausch ist eine Anfrage des Clients mit der Antwort, die der Test-Server auf sie gibt.
type sicherheitAustausch struct {
	anfrage anfrage
	status  int
	kopf    map[string]string
	body    string
	gzip    bool
}

type sicherheitMatrix struct {
	zellen     []sicherheitZelle
	austausche []*sicherheitAustausch
}

// zelle legt eine Zelle an und liefert ihren Wert.
func (m *sicherheitMatrix) zelle(zeile, ort, soll, grund string) string {
	w := fmt.Sprintf("MTX-%04d-Z", len(m.zellen)+1)
	m.zellen = append(m.zellen, sicherheitZelle{zeile: zeile, ort: ort, soll: soll, grund: grund, wert: w})
	return w
}

// lege hängt einen Austausch mit dem Spurwert im Header X-Test-Marker an; der Pfad steht nach dem Service-Root.
func (m *sicherheitMatrix) lege(methode, pfad, typ, body string, status int, antwortTyp, antwort string) *sicherheitAustausch {
	h := map[string][]string{"X-Test-Marker": {m.spur(len(m.austausche))}}
	if typ != "" {
		h["Content-Type"] = []string{typ}
	}
	a := &sicherheitAustausch{anfrage: anfrage{methode: methode, pfad: "/odata" + pfad, header: h, body: body}, status: status, kopf: map[string]string{}, body: antwort}
	if antwortTyp != "" {
		a.kopf["Content-Type"] = antwortTyp
	}
	m.austausche = append(m.austausche, a)
	return a
}

func (*sicherheitMatrix) spur(i int) string { return fmt.Sprintf("SPUR-MTX-%03d-Z", i) }

func sicherheitGlied(name, wert string) string { return fmt.Sprintf("%q:%q", name, wert) }

func sicherheitObjekt(glieder ...string) string { return "{" + strings.Join(glieder, ",") + "}" }

// eigenschaften sind die Zeilen M1 bis M5: Eigenschaft im Pfad als JSON und als `$value`, in Anfrage und Antwort.
func (m *sicherheitMatrix) eigenschaften() {
	const js, text = "application/json", "text/plain"
	for _, n := range sicherheitMatrixJ() {
		pfad := "/Users(1)/" + n
		m.lege("PUT", pfad, js, sicherheitObjekt(sicherheitGlied("value", m.zelle("M1", n, sicherheitGeschwaerzt, ""))), 204, "", "")
		m.lege("GET", pfad, "", "", 200, js, sicherheitObjekt(sicherheitGlied("value", m.zelle("M2", n, sicherheitGeschwaerzt, ""))))
		user, pw := m.zelle("M3", n+" user", sicherheitGeschwaerzt, ""), m.zelle("M3", n+" alt.pw", sicherheitGeschwaerzt, "")
		m.lege("GET", pfad, "", "", 200, js, sicherheitObjekt(sicherheitGlied("user", user), `"alt":`+sicherheitObjekt(sicherheitGlied("pw", pw))))
		m.lege("GET", pfad+"/$value", "", "", 200, text, m.zelle("M4", n, sicherheitGeschwaerzt, ""))
		m.lege("PUT", pfad+"/$value", text, m.zelle("M5", n, sicherheitVerworfen, ""), 204, "", "")
	}
}

// batch sind die Zeilen M6 (`$batch` als JSON) und M7 (`multipart/mixed`).
func (m *sicherheitMatrix) batch() {
	kopf := func(seite string) string {
		var g []string
		for _, n := range sicherheitHeaderDefault() {
			g = append(g, sicherheitGlied(n, m.zelle("M6", seite+" "+n, sicherheitVerworfen, "")))
		}
		return sicherheitObjekt(g...)
	}
	anfrageKopf := kopf("Anfrage headers")
	var q []string
	for _, n := range sicherheitMatrixQ() {
		q = append(q, n+"="+m.zelle("M6", "Anfrage url "+n, sicherheitVerworfen, ""))
	}
	req := `{"requests":[{"id":"1","method":"GET","url":"Products?` + strings.Join(q, "&") + `","headers":` + anfrageKopf + `}]}`
	res := `{"responses":[{"id":"1","status":200,"headers":` + kopf("Antwort headers") + `}]}`
	m.lege("POST", "/$batch", "application/json", req, 200, "application/json", res)
	teil := "--b\r\nContent-Type: application/http\r\n\r\nGET Products HTTP/1.1\r\n"
	for _, n := range sicherheitHeaderDefault() {
		teil += n + ": " + m.zelle("M7", n, sicherheitVerworfen, "") + "\r\n"
	}
	m.lege("POST", "/$batch", "multipart/mixed; boundary=b", teil+"\r\n--b--\r\n", 200, "multipart/mixed; boundary=b", "--b--\r\n")
}

// sicherheitURLKopf ist der Wert eines URL-Headers in seiner Form.
func sicherheitURLKopf(name, url string) string {
	switch name {
	case "Link":
		return "<" + url + `>; rel="next"`
	case "Refresh":
		return "0; url=" + url
	}
	return url
}

// urlHeader sind die Zeilen M8 (Q im Query-Teil) und M9 (Benutzerangabe und Fragment), je in Anfrage und Antwort. Geschwärzt ist heute allein die Query
// von Location und Content-Location mit den Namen der wirksamen Liste.
func (m *sicherheitMatrix) urlHeader() {
	m8 := m.lege("GET", "/Acht", "", "", 200, "application/json", "{}")
	m9 := m.lege("GET", "/Neun", "", "", 200, "application/json", "{}")
	for _, seite := range []string{"Anfrage", "Antwort"} {
		setze := func(a *sicherheitAustausch, name, wert string) {
			if seite == "Anfrage" {
				a.anfrage.header[name] = []string{sicherheitURLKopf(name, wert)}
				return
			}
			a.kopf[name] = sicherheitURLKopf(name, wert)
		}
		for _, h := range sicherheitMatrixU() {
			var q []string
			for _, n := range sicherheitMatrixQ() {
				soll, grund := sicherheitKlartext, sicherheitOffenURL
				if (h == "Location" || h == "Content-Location") && !slices.Contains(sicherheitMatrixQOffen(), n) {
					soll, grund = sicherheitGeschwaerzt, ""
				}
				q = append(q, n+"="+m.zelle("M8", seite+" "+h+" "+n, soll, grund))
			}
			setze(m8, h, "http://h.example/odata/x?"+strings.Join(q, "&"))
			angabe := m.zelle("M9", seite+" "+h+" Benutzerangabe", sicherheitKlartext, sicherheitOffenURL)
			fragment := m.zelle("M9", seite+" "+h+" Fragment", sicherheitKlartext, sicherheitOffenURL)
			setze(m9, h, "http://"+angabe+"@h.example/odata/p#access_token="+fragment)
		}
	}
}

// namensBodies ist die Zeile M10: ein gelisteter Name in der Hülle `d`, in einem `$expand`, im gzip-Body und im Fehler-Body.
func (m *sicherheitMatrix) namensBodies() {
	const js = "application/json"
	glieder := func(ort string) string {
		var g []string
		for _, n := range sicherheitMatrixJ() {
			g = append(g, sicherheitGlied(n, m.zelle("M10", ort+" "+n, sicherheitGeschwaerzt, "")))
		}
		return sicherheitObjekt(g...)
	}
	m.lege("GET", "/Zehn/huelle", "", "", 200, js, `{"d":`+glieder("Hülle d")+`}`)
	m.lege("GET", "/Orders?$expand=Customer", "", "", 200, js, `{"value":[{"Id":1,"Customer":`+glieder("$expand")+`}]}`)
	m.lege("GET", "/Zehn/gzip", "", "", 200, js, glieder("gzip")).gzip = true
	m.lege("GET", "/Zehn/fehler", "", "", 400, js, `{"error":{"code":"x","message":"m","innererror":`+glieder("Fehler-Body")+`}}`)
}

// sicherheitURL bildet eine URL mit jedem Namen aus Q im Query-Teil, Benutzerangabe und Fragment als Zellen einer Zeile.
func (m *sicherheitMatrix) sicherheitURL(zeile, ort string) string {
	var q []string
	for _, n := range sicherheitMatrixQ() {
		q = append(q, n+"="+m.zelle(zeile, ort+" "+n, sicherheitKlartext, sicherheitOffenString))
	}
	angabe := m.zelle(zeile, ort+" Benutzerangabe", sicherheitKlartext, sicherheitOffenString)
	fragment := m.zelle(zeile, ort+" Fragment", sicherheitKlartext, sicherheitOffenString)
	return "http://" + angabe + "@h.example/odata/p?" + strings.Join(q, "&") + "#access_token=" + fragment
}

// urlStrings sind die Zeilen M11 bis M13: URLs in Strings der Antwort, der Anfrage und im Text von `$value`.
func (m *sicherheitMatrix) urlStrings() {
	const js = "application/json"
	var g []string
	for _, a := range sicherheitMatrixA() {
		g = append(g, sicherheitGlied(a, m.sicherheitURL("M11", a)))
	}
	m.lege("GET", "/Elf", "", "", 200, js, sicherheitObjekt(g...))
	m.lege("POST", "/Zwoelf", js, sicherheitObjekt(sicherheitGlied("@odata.nextLink", m.sicherheitURL("M12", "Anfrage"))), 204, "", "")
	m.lege("GET", "/Users(1)/avatar/$value", "", "", 200, "text/plain", m.sicherheitURL("M13", "$value"))
}

// grenzen sind die Zeilen M14 bis M16: nicht gelistete Namen und die bestätigten Klartext-Grenzen.
func (m *sicherheitMatrix) grenzen() {
	const js = "application/json"
	var g []string
	for _, n := range []string{"token", "apikey", "key", "sig", "signature", "code"} {
		g = append(g, sicherheitGlied(n, m.zelle("M14", n, sicherheitKlartext, sicherheitUngelistet)))
	}
	m.lege("GET", "/Vierzehn", "", "", 200, js, sicherheitObjekt(g...))
	var q, b []string
	for _, n := range sicherheitHeaderDefault() {
		q = append(q, n+"="+m.zelle("M15", "Query "+n, sicherheitKlartext, sicherheitUngelistet))
		b = append(b, sicherheitGlied(n, m.zelle("M15", "JSON "+n, sicherheitKlartext, sicherheitUngelistet)))
	}
	m.lege("POST", "/Fuenfzehn?"+strings.Join(q, "&"), js, sicherheitObjekt(b...), 204, "", "")
	grenze := func(ort string) string { return m.zelle("M16", ort, sicherheitKlartext, sicherheitGrenze) }
	m.lege("GET", "/Sechzehn/"+grenze("Pfadsegment"), "", "", 200, js, "{}")
	m.lege("GET", "/Zellen('"+grenze("Schlüssel")+"')", "", "", 200, js, "{}")
	m.lege("GET", "/Zellen?$filter=Name%20eq%20'"+grenze("$filter")+"'", "", "", 200, js, "{}")
	m.lege("GET", "/Sechzehn", "", "", 400, js, `{"error":{"code":"x","message":"Wert `+grenze("Freitext")+` ist ungueltig"}}`)
	frei := m.lege("GET", "/Sechzehn?frei="+grenze("Query-Name"), "", "", 200, js, "{}")
	frei.anfrage.header["X-Frei"] = []string{grenze("Header")}
}

// weitereGrenzen sind die Zeilen M17 und M18. Der Wert im `$metadata` steht in der Antwort, die zugleich das Modell des Imports ist.
func (m *sicherheitMatrix) weitereGrenzen() {
	const js = "application/json"
	z := func(zeile, ort string) string { return m.zelle(zeile, ort, sicherheitKlartext, sicherheitGrenze) }
	// `password` ist im Modell eine Property: ein Mitglied, das der Typ nicht nennt, wiese der Import ab (SPEC-126 Nr. 9 d).
	csdl := strings.Replace(fixture.CSDL, `<Property Name="Name" Type="Edm.String"/>`,
		`<Property Name="Name" Type="Edm.String" DefaultValue="`+z("M17", "DefaultValue")+`"/><Property Name="password" Type="Edm.String"/>`, 1)
	m.lege("GET", "/$metadata", "", "", 200, "application/xml", csdl)
	m.lege("GET", "/Zellen?$search="+z("M17", "$search"), "", "", 200, js, "{}")
	m.lege("GET", "/Zellen?@p="+z("M17", "Alias @p")+"&$filter=Name%20eq%20@p", "", "", 200, js, "{}")
	m.lege("GET", "/Zellen?$apply=filter(Name%20eq%20'"+z("M17", "$apply")+"')", "", "", 200, js, "{}")
	m.lege("PATCH", "/Zellen(1)", "application/json-patch+json", `[{"op":"replace","path":"/password","value":"`+z("M17", "JSON Patch")+`"}]`, 204, "", "")
	m.lege("POST", "/Siebzehn", js, `{"name":"password","value":"`+z("M17", "Name-Wert-Paar")+`"}`, 204, "", "")
	m.lege("POST", "/Siebzehn", js, `{"daten":"{\"password\":\"`+z("M17", "JSON in einem String")+`\"}"}`, 204, "", "")
	m.lege("GET", "/Zellen/abc/$value", "", "", 200, "text/plain", z("M17", "$value mit Schlüssel als Segment"))
	m.lege("POST", "/Achtzehn", js, `{"http://h.example/p?access_token=`+z("M18", "URL im Mitgliedsnamen")+`":true,`+
		`"a":"http://h.example/p?weiter=http%3A%2F%2Fh.example%2F%3Ftoken%3D`+z("M18", "kodierte URL")+`",`+
		`"b":"http://h.example/p?a=1&amp;token=`+z("M18", "&amp;token=")+`"}`, 204, "", "")
}

func sicherheitNeueMatrix() *sicherheitMatrix {
	m := &sicherheitMatrix{}
	m.eigenschaften()
	m.batch()
	m.urlHeader()
	m.namensBodies()
	m.urlStrings()
	m.grenzen()
	m.weitereGrenzen()
	return m
}

// zaehle prüft die Zellen gegen die Literale (je Zeile und Soll) und die Namensmengen gegen die wirksamen Listen der Konfiguration; die Query trägt
// zusätzlich die vier noch nicht gelieferten Namen.
func (m *sicherheitMatrix) zaehle(t *testing.T) {
	t.Helper()
	ist, soll := map[string]int{}, map[string]int{}
	for _, z := range m.zellen {
		ist[z.zeile+" "+z.soll]++
		soll[z.soll]++
		if (z.soll == sicherheitKlartext) != (z.grund != "") {
			t.Errorf("%v: der Grund gehört genau zu Klartext", z)
		}
	}
	if fmt.Sprint(ist) != fmt.Sprint(sicherheitMatrixZahlen()) {
		t.Fatalf("Zellen je Zeile und Soll:\n%v\nerwartet\n%v", ist, sicherheitMatrixZahlen())
	}
	if len(m.zellen) != 591 || soll[sicherheitGeschwaerzt] != 99 || soll[sicherheitVerworfen] != 41 || soll[sicherheitKlartext] != 451 {
		t.Fatalf("%d Zellen, %v; erwartet 591 mit 99 geschwärzt, 41 verworfen, 451 Klartext", len(m.zellen), soll)
	}
	k, err := bootstrap.LadeKonfiguration(konfig{modus: "record", dir: t.TempDir(), upstream: "http://127.0.0.1:9"}.env("127.0.0.1:8080"))
	if err != nil {
		t.Fatalf("Konfiguration: %v", err)
	}
	gleich := func(was string, ist, soll []string) {
		a, b := slices.Clone(ist), slices.Clone(soll)
		for i := range a {
			a[i] = strings.ToLower(a[i])
		}
		for i := range b {
			b[i] = strings.ToLower(b[i])
		}
		slices.Sort(a)
		slices.Sort(b)
		if !slices.Equal(a, b) {
			t.Errorf("%s: %v, erwartet %v", was, a, b)
		}
	}
	var j []string
	for _, n := range sicherheitMatrixJ() {
		j = append(j, "$.."+n)
	}
	gleich("J gegen REDACT_JSON_PATHS", j, k.RedactJSONPaths)
	gleich("Q gegen REDACT_QUERY_PARAMS und die offenen Namen", sicherheitMatrixQ(), slices.Concat(k.RedactQueryParams, sicherheitMatrixQOffen()))
	gleich("H gegen REDACT_HEADERS", sicherheitHeaderDefault(), k.RedactHeaders)
	if len(sicherheitMatrixU()) != 8 || len(sicherheitMatrixA()) != 12 {
		t.Errorf("U hat %d und A %d Namen, erwartet 8 und 12", len(sicherheitMatrixU()), len(sicherheitMatrixA()))
	}
}

// aufbau verlangt, dass jede Zelle genau einen Wert in den Anfragen und Antworten trägt.
func (m *sicherheitMatrix) aufbau(t *testing.T) {
	t.Helper()
	var s strings.Builder
	for _, a := range m.austausche {
		s.WriteString(a.anfrage.pfad + "\n" + headerText(a.anfrage) + a.anfrage.body + "\n" + a.body + "\n")
		for n, v := range a.kopf {
			s.WriteString(n + ": " + v + "\n")
		}
	}
	text := s.String()
	for _, z := range m.zellen {
		if n := strings.Count(text, z.wert); n != 1 {
			t.Fatalf("Aufbau: %v trägt %d Werte, erwartet 1", z, n)
		}
	}
}

// sicherheitWerte sind die Werte der Form `MTX-<vier Ziffern>-Z` in b.
func sicherheitWerte(b []byte, in map[string]bool) {
	for {
		i := bytes.Index(b, []byte("MTX-"))
		if i < 0 {
			return
		}
		b = b[i:]
		if len(b) >= 10 && string(b[8:10]) == "-Z" {
			in[string(b[:10])] = true
		}
		b = b[4:]
	}
}

// artefakte liest jede Datei unter root und liefert die Werte je Artefakt; ein Lesefehler ist Fatal.
func sicherheitArtefakte(t *testing.T, root string) (alle map[string]string, daten map[string]bool, spuren []byte) {
	t.Helper()
	alle, daten = map[string]string{}, map[string]bool{}
	dateien, _ := durchsuche(t, root, nil)
	for _, d := range dateien {
		b, err := os.ReadFile(filepath.Join(root, d))
		if err != nil {
			t.Fatalf("Datei %s: %v", d, err)
		}
		hier := map[string]bool{}
		sicherheitWerte(b, hier)
		for w := range hier {
			alle[w] = d
			if strings.HasPrefix(d, "data"+string(filepath.Separator)) {
				daten[w] = true
			}
		}
		spuren = append(spuren, b...)
	}
	return alle, daten, spuren
}

// pruefeLeer meldet jeden Wert einer Zelle geschwärzt oder verworfen, den fund trägt (Wert → Ort).
func (m *sicherheitMatrix) pruefeLeer(t *testing.T, wann string, fund map[string]string) {
	t.Helper()
	for _, z := range m.zellen {
		if z.soll != sicherheitKlartext && fund[z.wert] != "" {
			t.Errorf("%s: %v steht in %s", wann, z, fund[z.wert])
		}
	}
	if fund[sicherheitMatrixEnt] != "" {
		t.Errorf("%s: der gelistete Name der importierten Entity steht in %s", wann, fund[sicherheitMatrixEnt])
	}
}

// pruefeAufnahme prüft jede Zelle nach der Aufzeichnung: geschwärzt und verworfen in keinem Artefakt, Klartext in mindestens einer Datei unter DATA_DIR.
func (m *sicherheitMatrix) pruefeAufnahme(t *testing.T, wann, root string, p *prozess) {
	t.Helper()
	fund, daten, _ := sicherheitArtefakte(t, root)
	for _, s := range []struct {
		name string
		b    []byte
	}{{"stdout", p.aus.bytes()}, {"stderr", p.fehl.bytes()}} {
		hier := map[string]bool{}
		sicherheitWerte(s.b, hier)
		for w := range hier {
			fund[w] = s.name
		}
	}
	m.pruefeLeer(t, wann, fund)
	for _, z := range m.zellen {
		if z.soll == sicherheitKlartext && !daten[z.wert] {
			t.Errorf("%s: %v steht in keiner Datei unter DATA_DIR", wann, z)
		}
	}
	if len(p.fehl.bytes()) == 0 {
		t.Errorf("%s: stderr ist leer: ohne Inhalt ist die Suche darin nichts wert", wann)
	}
}

// sicherheitMatrixUpstream ist der Test-Server: er antwortet nach dem Spurwert der Anfrage; die Collection der Products trägt den Kontext seiner Adresse.
func sicherheitMatrixUpstream(t *testing.T, m *sicherheitMatrix) *httptest.Server {
	t.Helper()
	je := map[string]*sicherheitAustausch{}
	for _, a := range m.austausche {
		je[a.anfrage.header["X-Test-Marker"][0]] = a
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a := je[r.Header.Get("X-Test-Marker")]
		if a == nil {
			w.WriteHeader(http.StatusTeapot)
			return
		}
		for n, v := range a.kopf {
			w.Header().Set(n, v)
		}
		body := []byte(a.body)
		if a.gzip {
			var b bytes.Buffer
			z := gzip.NewWriter(&b)
			_, _ = z.Write(body)
			_ = z.Close()
			w.Header().Set("Content-Encoding", "gzip")
			body = b.Bytes()
		}
		w.WriteHeader(a.status)
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// sicherheitStrom ist ein durchsuchter Strom mit seinem Namen.
type sicherheitStrom struct {
	name string
	b    []byte
}

// sicherheitStromFunde trägt jeden Wert eines Stroms mit dessen Namen in fund ein.
func sicherheitStromFunde(fund map[string]string, stroeme ...sicherheitStrom) {
	for _, s := range stroeme {
		hier := map[string]bool{}
		sicherheitWerte(s.b, hier)
		for w := range hier {
			fund[w] = s.name
		}
	}
}

// sicherheitMatrixLauf ist ein Durchgang der Matrix auf einer Arbeitswurzel.
type sicherheitMatrixLauf struct {
	m           *sicherheitMatrix
	root, data  string
	upstream    string
	umgebung    []string
	rec, rep    *prozess
	admin       *adminProz
	session, ws string
	antworten   bytes.Buffer
	ok          int
}

// nimmAuf fährt jeden Austausch im Modus record, wartet auf jeden Spurwert unter DATA_DIR und prüft jede Zelle.
func (l *sicherheitMatrixLauf) nimmAuf(t *testing.T) {
	t.Helper()
	m := l.m
	adminAdresse := freierPort(t)
	rec := starte(t, konfig{modus: "record", dir: l.data, upstream: l.upstream, extra: append(slices.Clone(l.umgebung), "ADMIN_LISTEN="+adminAdresse)})
	rec.bereitOhneRequest()
	for i, a := range m.austausche {
		if w := holen(t, rec.adresse, a.anfrage); w.status != a.status {
			t.Fatalf("Aufnahme %s %s: Status %d, erwartet %d\n%s", a.anfrage.methode, m.spur(i), w.status, a.status, w.body)
		}
	}
	sicherheitWarte(t, rec, "jeder Spurwert steht in einer Datei", func() bool {
		_, _, b := sicherheitArtefakte(t, l.data)
		return !slices.ContainsFunc(m.austausche, func(a *sicherheitAustausch) bool {
			return !bytes.Contains(b, []byte(a.anfrage.header["X-Test-Marker"][0]))
		})
	})
	sicherheitWarteStill(t, rec, []string{l.root})
	m.pruefeAufnahme(t, "nach der Aufzeichnung", l.root, rec)
	tok, err := os.ReadFile(filepath.Join(l.data, "admin.token"))
	if err != nil {
		t.Fatalf("Token-Datei: %v\nstderr: %s", err, rec.fehl)
	}
	l.rec, l.admin = rec, &adminProz{t: t, p: rec, dir: l.data, adresse: adminAdresse, token: strings.TrimSpace(string(tok))}
}

// uebernimm beendet die Session, importiert sie mit der `entity_count` sicherheitMatrixEntities, legt Workspace und Snapshot an, beendet den Prozess
// und prüft erneut jede Zelle.
func (l *sicherheitMatrixLauf) uebernimm(t *testing.T) {
	t.Helper()
	admin := l.admin
	l.session = admin.session()
	admin.rufe(200, "POST", "/__admin/sessions/"+l.session+"/close", "")
	if n := len(admin.exchanges(l.session)); n != len(l.m.austausche) {
		t.Errorf("%d Exchanges in der Liste, erwartet %d", n, len(l.m.austausche))
	}
	imp := admin.rufe(201, "POST", "/__admin/imports", `{"import_id":"matrix","service_id":"ref","source_session_ids":["`+l.session+`"]}`)
	var bericht struct {
		EntityCount *int `json:"entity_count"`
	}
	if err := json.Unmarshal(imp.body, &bericht); err != nil || bericht.EntityCount == nil || *bericht.EntityCount != sicherheitMatrixEntities {
		t.Errorf("Import: entity_count nicht %d (%v): %s", sicherheitMatrixEntities, err, imp.body)
	}
	l.ws = admin.feld(admin.rufe(201, "POST", "/__admin/workspaces", `{"baseline_snapshot_id":"`+admin.feld(imp, "baseline_snapshot_id")+`"}`), "id")
	admin.rufe(201, "POST", "/__admin/workspaces/"+l.ws+"/snapshots", `{"name":"matrix"}`)
	admin.rufe(200, "GET", "/__admin/workspaces/"+l.ws+"/snapshots", "")
	if code := l.rec.beende(); code != 0 {
		t.Fatalf("SIGTERM: Exit %d\nstderr: %s", code, l.rec.fehl)
	}
	l.m.pruefeAufnahme(t, "nach Import, Workspace, Snapshot und Herunterfahren", l.root, l.rec)
}

// spieleAb sendet jede Anfrage erneut an dasselbe DATA_DIR im Modus replay mit REPLAY_REDACTED_BODIES=true.
func (l *sicherheitMatrixLauf) spieleAb(t *testing.T) {
	t.Helper()
	m := l.m
	l.rep = starte(t, konfig{modus: "replay", dir: l.data, upstream: l.upstream, extra: append(slices.Clone(l.umgebung), "REPLAY_REDACTED_BODIES=true")})
	l.rep.bereit()
	zuordnung := map[string][]string{"X-Recorder-Workspace": {l.ws}, "X-Recorder-Recording-Session": {l.session}, "X-Recorder-Replay-Session": {"matrix"}}
	for _, a := range m.austausche {
		q := a.anfrage
		q.header = zusammen(q.header, zuordnung)
		w := holen(t, l.rep.adresse, q)
		if w.status == 200 {
			l.ok++
		}
		_ = w.header.Write(&l.antworten)
		l.antworten.Write(w.body)
		l.antworten.WriteString("\n")
	}
	if code := l.rep.beende(); code != 0 {
		t.Fatalf("SIGTERM des Replay: Exit %d\nstderr: %s", code, l.rep.fehl)
	}
}

// pruefeFolgen durchsucht nach dem Abspielen jede Datei, beide Ströme beider Prozesse und die Antworten. Kontrollen: eine Antwort des Replay ist 200,
// und die Suche findet in den Antworten der Verwaltungsschnittstelle und des Replay den Wert einer Zelle Klartext (Pfad in der Liste der Exchanges,
// Antwort-Body eines abgespielten Austauschs). Den Erfolg und die `entity_count` des Imports verlangt uebernimm.
func (l *sicherheitMatrixLauf) pruefeFolgen(t *testing.T) {
	t.Helper()
	admin, replay := sicherheitStrom{"Antworten der Verwaltungsschnittstelle", l.admin.antworten.Bytes()}, sicherheitStrom{"Antworten des Replay", l.antworten.Bytes()}
	fund, _, _ := sicherheitArtefakte(t, l.root)
	sicherheitStromFunde(fund, sicherheitStrom{"stderr der Aufnahme", l.rec.fehl.bytes()}, sicherheitStrom{"stdout der Aufnahme", l.rec.aus.bytes()},
		sicherheitStrom{"stderr des Replay", l.rep.fehl.bytes()}, sicherheitStrom{"stdout des Replay", l.rep.aus.bytes()}, admin, replay)
	l.m.pruefeLeer(t, "nach dem Abspielen", fund)
	if l.ok == 0 {
		t.Errorf("keine Antwort des Replay ist 200")
	}
	for _, s := range []sicherheitStrom{admin, replay} {
		hier := map[string]string{}
		sicherheitStromFunde(hier, s)
		if len(hier) == 0 {
			t.Errorf("die Suche findet in den %s keinen Wert: ohne ihn ist ihr Leerstand nichts wert", s.name)
		}
	}
}

// TestSicherheitMatrix (I12 bis I14): die Zählung der Zellen und Namensmengen, dann ein Prozess im Modus record mit jedem Austausch, die Prüfung jeder
// Zelle nach der Synchronisation und nach dem Herunterfahren, davor Import, Workspace und Snapshot über die Verwaltungsschnittstelle, danach dasselbe
// DATA_DIR im Modus replay mit REPLAY_REDACTED_BODIES=true und jeder Anfrage erneut.
func TestSicherheitMatrix(t *testing.T) {
	binaryPfad(t)
	m := sicherheitNeueMatrix()
	m.zaehle(t)
	root := t.TempDir()
	for _, d := range []string{"tmp", "home", "cwd", "data"} {
		if err := os.Mkdir(filepath.Join(root, d), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	// Die Collection der Products ist der eine Austausch, den der Import liest.
	products := m.lege("GET", "/Products", "", "", 200, "application/json", "")
	srv := sicherheitMatrixUpstream(t, m)
	products.body = `{"@odata.context":"` + srv.URL + `/odata/$metadata#Products","value":[{"Id":1,"Name":"` + sicherheitMatrixSpur + `","password":"` +
		sicherheitMatrixEnt + `"}]}`
	m.aufbau(t)
	t.Chdir(filepath.Join(root, "cwd"))
	l := &sicherheitMatrixLauf{m: m, root: root, data: filepath.Join(root, "data"), upstream: srv.URL,
		umgebung: []string{"TMPDIR=" + filepath.Join(root, "tmp"), "HOME=" + filepath.Join(root, "home")}}
	l.nimmAuf(t)
	l.uebernimm(t)
	l.spieleAb(t)
	l.pruefeFolgen(t)
}
