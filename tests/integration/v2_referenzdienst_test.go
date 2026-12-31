package integration_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"go/parser"
	"go/token"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

// Der Referenzdienst V2 liefert feste Bytes unter `/odata`. Er importiert keines der Pakete der V2-Codecs: die Bytes sind das Orakel
// (TestV2OrakelOhneCode). Datenrouten liefert er als JSON, wenn `Accept` `application/json` nennt oder die Query `$format=json`
// trägt, sonst als Atom; `$metadata` ist immer das Dokument.

// v2Metadaten ist das Dokument von `$metadata`: EDMX 1.0 mit CSDL 2008/09, im Container neben den Sets ein Funktionsimport
// `TopProducts` mit `m:HttpMethod`.
const v2Metadaten = `<?xml version="1.0" encoding="utf-8"?>
<edmx:Edmx Version="1.0" xmlns:edmx="http://schemas.microsoft.com/ado/2007/06/edmx">
  <edmx:DataServices m:DataServiceVersion="2.0" xmlns:m="http://schemas.microsoft.com/ado/2007/08/dataservices/metadata">
    <Schema Namespace="Ref" xmlns="http://schemas.microsoft.com/ado/2008/09/edm">
      <EntityType Name="Product">
        <Key><PropertyRef Name="Id"/></Key>
        <Property Name="Id" Type="Edm.Int32" Nullable="false"/>
        <Property Name="Name" Type="Edm.String"/>
        <Property Name="Active" Type="Edm.Boolean"/>
        <Property Name="Qty" Type="Edm.Int64"/>
        <Property Name="Price" Type="Edm.Decimal"/>
        <Property Name="Created" Type="Edm.DateTime"/>
        <Property Name="Ref" Type="Edm.Guid"/>
        <Property Name="Weight" Type="Edm.Double"/>
        <Property Name="Stock" Type="Edm.Int32"/>
      </EntityType>
      <EntityType Name="KString"><Key><PropertyRef Name="Id"/></Key><Property Name="Id" Type="Edm.String" Nullable="false"/><Property Name="Name" Type="Edm.String"/></EntityType>
      <EntityType Name="KBoolean"><Key><PropertyRef Name="Id"/></Key><Property Name="Id" Type="Edm.Boolean" Nullable="false"/><Property Name="Name" Type="Edm.String"/></EntityType>
      <EntityType Name="KInt32"><Key><PropertyRef Name="Id"/></Key><Property Name="Id" Type="Edm.Int32" Nullable="false"/><Property Name="Name" Type="Edm.String"/></EntityType>
      <EntityType Name="KInt64"><Key><PropertyRef Name="Id"/></Key><Property Name="Id" Type="Edm.Int64" Nullable="false"/><Property Name="Name" Type="Edm.String"/></EntityType>
      <EntityType Name="KDecimal"><Key><PropertyRef Name="Id"/></Key><Property Name="Id" Type="Edm.Decimal" Nullable="false"/><Property Name="Name" Type="Edm.String"/></EntityType>
      <EntityType Name="KGuid"><Key><PropertyRef Name="Id"/></Key><Property Name="Id" Type="Edm.Guid" Nullable="false"/><Property Name="Name" Type="Edm.String"/></EntityType>
      <EntityType Name="KDateTime"><Key><PropertyRef Name="Id"/></Key><Property Name="Id" Type="Edm.DateTime" Nullable="false"/><Property Name="Name" Type="Edm.String"/></EntityType>
      <EntityContainer Name="Container">
        <EntitySet Name="Products" EntityType="Ref.Product"/>
        <EntitySet Name="Archive" EntityType="Ref.Product"/>
        <EntitySet Name="KString" EntityType="Ref.KString"/>
        <EntitySet Name="KBoolean" EntityType="Ref.KBoolean"/>
        <EntitySet Name="KInt32" EntityType="Ref.KInt32"/>
        <EntitySet Name="KInt64" EntityType="Ref.KInt64"/>
        <EntitySet Name="KDecimal" EntityType="Ref.KDecimal"/>
        <EntitySet Name="KGuid" EntityType="Ref.KGuid"/>
        <EntitySet Name="KDateTime" EntityType="Ref.KDateTime"/>
        <FunctionImport Name="TopProducts" ReturnType="Collection(Ref.Product)" EntitySet="Products" m:HttpMethod="GET">
          <Parameter Name="anzahl" Type="Edm.Int32" Mode="In"/>
        </FunctionImport>
      </EntityContainer>
    </Schema>
  </edmx:DataServices>
</edmx:Edmx>
`

// Die drei Entities von `Products`, wie der Dienst sie liefert: jede Property des Dokuments, auch die nicht unterstützte `Weight`;
// die dritte trägt in jeder nullbaren Property `null`.
const (
	v2RefProdukt1 = `{"__metadata":{"uri":"http://ref.example/odata/Products(1)","type":"Ref.Product"},"Id":1,"Name":"Anvil","Active":true,"Qty":"7","Price":"1.5","Created":"\/Date(1577934245000)\/","Ref":"0a1b2c3d-4e5f-6a7b-8c9d-0e1f2a3b4c5d","Weight":"2.5","Stock":10}`
	v2RefProdukt2 = `{"__metadata":{"uri":"http://ref.example/odata/Products(2)","type":"Ref.Product"},"Id":2,"Name":"Bolt","Active":false,"Qty":"9007199254740993","Price":"12.25","Created":"\/Date(1609459200123)\/","Ref":"11111111-2222-3333-4444-555555555555","Weight":"0.25","Stock":-3}`
	v2RefProdukt3 = `{"__metadata":{"uri":"http://ref.example/odata/Products(3)","type":"Ref.Product"},"Id":3,"Name":null,"Active":null,"Qty":null,"Price":null,"Created":null,"Ref":null,"Weight":null,"Stock":null}`

	v2RefProducts    = `{"d":{"results":[` + v2RefProdukt1 + `,` + v2RefProdukt2 + `,` + v2RefProdukt3 + `]}}`
	v2RefProductsAll = `{"d":{"__count":"3","results":[` + v2RefProdukt1 + `,` + v2RefProdukt2 + `,` + v2RefProdukt3 + `]}}`
	v2RefProducts1   = `{"d":` + v2RefProdukt1 + `}`
	v2RefArchiv      = `{"d":{"results":[]}}`
	v2RefAtom        = `<?xml version="1.0" encoding="utf-8"?>
<feed xmlns="http://www.w3.org/2005/Atom"><title type="text">Products</title></feed>
`
)

const (
	v2TypJSON = "application/json;charset=utf-8"
	v2TypAtom = "application/atom+xml;charset=utf-8"
	v2TypXML  = "application/xml;charset=utf-8"
)

// v2Satz ist ein Entity-Set mit dem Schlüssel eines Typs: das Literal der Aufnahme-URL und die Antwort des Dienstes.
type v2Satz struct{ set, literal, antwort string }

func v2Einzel(set, literal, id, name string) v2Satz {
	return v2Satz{set: set, literal: literal, antwort: `{"d":{"__metadata":{"uri":"http://ref.example/odata/` + set + `(` + literal + `)","type":"Ref.` +
		set + `"},"Id":` + id + `,"Name":"` + name + `"}}`}
}

// v2Saetze sind die sieben Sätze der Schlüsseltypen in der Folge von E7 bis E13.
func v2Saetze() []v2Satz {
	return []v2Satz{
		v2Einzel("KString", `'a''b'`, `"a'b"`, "Zeichen"),
		v2Einzel("KBoolean", `true`, `true`, "Wahr"),
		v2Einzel("KInt32", `1`, `1`, "Ganz"),
		v2Einzel("KInt64", `7L`, `"7"`, "Lang"),
		v2Einzel("KDecimal", `1.5M`, `"1.5"`, "Dezimal"),
		v2Einzel("KGuid", `guid'0a1b2c3d-4e5f-6a7b-8c9d-0e1f2a3b4c5d'`, `"0a1b2c3d-4e5f-6a7b-8c9d-0e1f2a3b4c5d"`, "Kennung"),
		v2Einzel("KDateTime", `datetime'2020-01-02T03:04:05'`, `"\/Date(1577934245000)\/"`, "Zeit"),
	}
}

// v2Austausch ist eine Anfrage der Aufnahme-Folge an den Referenzdienst samt Antwort: nr ist E1 bis E13, accept der Header der
// Anfrage (leer: keiner), typ und body die Antwort.
type v2Austausch struct {
	nr, pfad, accept, typ, body string
}

// v2Austausche sind die 13 Austausche E1 bis E13 in der Folge der Aufnahme.
func v2Austausche() []v2Austausch {
	a := []v2Austausch{
		{"E1", "/odata/$metadata", "application/xml", v2TypXML, v2Metadaten},
		{"E2", "/odata/Products", acceptJSON, v2TypJSON, v2RefProducts},
		{"E3", "/odata/Products(1)", acceptJSON, v2TypJSON, v2RefProducts1},
		{"E4", "/odata/Products", "", v2TypAtom, v2RefAtom},
		{"E5", "/odata/Products?$inlinecount=allpages", acceptJSON, v2TypJSON, v2RefProductsAll},
		{"E6", "/odata/Archive", acceptJSON, v2TypJSON, v2RefArchiv},
	}
	for i, s := range v2Saetze() {
		a = append(a, v2Austausch{"E" + strconv.Itoa(7+i), "/odata/" + s.set + "(" + s.literal + ")", acceptJSON, v2TypJSON, s.antwort})
	}
	return a
}

// v2MetadatenHash ist das Orakel für MetadataHash: SHA-256 der Bytes der Fixture.
func v2MetadatenHash() string { return v2HashVon(v2Metadaten) }

// v2HashVon ist SHA-256 der Bytes von dokument, in der Schreibweise von MetadataHash.
func v2HashVon(dokument string) string {
	s := sha256.Sum256([]byte(dokument))
	return "sha256:" + hex.EncodeToString(s[:])
}

// v2Gesehen ist ein Request, den der Referenzdienst V2 erhielt, mit jedem Teil, den er trug.
type v2Gesehen struct {
	methode, pfad, query string
	header               http.Header
	body                 []byte
}

// v2Dienst ist der Referenzdienst V2: er zählt Verbindungen und Requests und hält jeden Request fest.
type v2Dienst struct {
	srv          *httptest.Server
	verbindungen atomic.Int64
	requests     atomic.Int64
	mu           sync.Mutex
	gesehen      []v2Gesehen
	antwort      func(pfad, query string, json bool) (typ, body string, ok bool)
}

func neuerV2Dienst(t *testing.T) *v2Dienst { return neuerV2DienstMit(t, v2Antwort) }

// neuerV2DienstMit ist der Referenzdienst V2 mit den Antworten, die antwort je Pfad liefert.
func neuerV2DienstMit(t *testing.T, antwort func(pfad, query string, json bool) (typ, body string, ok bool)) *v2Dienst {
	t.Helper()
	d := &v2Dienst{antwort: antwort}
	d.srv = httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		d.requests.Add(1)
		b, _ := io.ReadAll(req.Body)
		d.mu.Lock()
		d.gesehen = append(d.gesehen, v2Gesehen{req.Method, req.URL.Path, req.URL.RawQuery, req.Header.Clone(), b})
		d.mu.Unlock()
		d.bediene(w, req)
	}))
	d.srv.Config.ConnState = func(_ net.Conn, s http.ConnState) {
		if s == http.StateNew {
			d.verbindungen.Add(1)
		}
	}
	d.srv.Start()
	t.Cleanup(d.srv.Close)
	return d
}

// URL ist die Adresse des Servers, URL() + "/odata" der Dienst.
func (d *v2Dienst) URL() string { return d.srv.URL }

func (d *v2Dienst) alle() []v2Gesehen {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]v2Gesehen(nil), d.gesehen...)
}

// v2Antwort ist die Antwort des Dienstes auf einen Pfad: Typ und Body; ok ist falsch bei einem unbekannten Pfad.
func v2Antwort(pfad, query string, json bool) (typ, body string, ok bool) {
	if pfad == "/odata/$metadata" {
		return v2TypXML, v2Metadaten, true
	}
	daten := map[string]string{"/odata/Products": v2RefProducts, "/odata/Products(1)": v2RefProducts1, "/odata/Archive": v2RefArchiv}
	for _, s := range v2Saetze() {
		daten["/odata/"+s.set+"("+s.literal+")"] = s.antwort
	}
	body, ok = daten[pfad]
	if !ok {
		return "", "", false
	}
	if !json {
		return v2TypAtom, v2RefAtom, true
	}
	if pfad == "/odata/Products" && strings.Contains(query, "$inlinecount=allpages") {
		body = v2RefProductsAll
	}
	return v2TypJSON, body, true
}

func (d *v2Dienst) bediene(w http.ResponseWriter, req *http.Request) {
	json := strings.Contains(req.Header.Get("Accept"), acceptJSON) || strings.Contains(req.URL.RawQuery, "$format=json")
	typ, body, ok := d.antwort(req.URL.Path, req.URL.RawQuery, json)
	if !ok || req.Method != http.MethodGet {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":{"code":"","message":{"lang":"de","value":"nicht gefunden"}}}`))
		return
	}
	w.Header().Set("Content-Type", typ)
	w.Header().Set("DataServiceVersion", "2.0")
	_, _ = w.Write([]byte(body))
}

// Der Dienst der Konten trägt eine Property `password`, die `REDACT_JSON_PATHS` in der Vorgabe (`$..password`) trifft: die Aufnahme
// ersetzt ihren Wert, der Import hält ihn als Wert der Art `redigiert`. Er ist ein eigener Dienst mit einem eigenen Entity-Set, damit
// die Mengen der übrigen Stufen von `v2Metadaten` unberührt bleiben.
const v2KontenMetadaten = `<?xml version="1.0" encoding="utf-8"?>
<edmx:Edmx Version="1.0" xmlns:edmx="http://schemas.microsoft.com/ado/2007/06/edmx">
  <edmx:DataServices m:DataServiceVersion="2.0" xmlns:m="http://schemas.microsoft.com/ado/2007/08/dataservices/metadata">
    <Schema Namespace="Ref" xmlns="http://schemas.microsoft.com/ado/2008/09/edm">
      <EntityType Name="Konto">
        <Key><PropertyRef Name="Id"/></Key>
        <Property Name="Id" Type="Edm.Int32" Nullable="false"/>
        <Property Name="Name" Type="Edm.String"/>
        <Property Name="password" Type="Edm.String"/>
      </EntityType>
      <EntityContainer Name="Container">
        <EntitySet Name="Konten" EntityType="Ref.Konto"/>
      </EntityContainer>
    </Schema>
  </edmx:DataServices>
</edmx:Edmx>
`

// Die Geheimnisse der zwei Konten; keines darf in einer Antwort des Mock stehen.
const (
	v2Geheimnis1 = "S3CR3T-EINS"
	v2Geheimnis2 = "S3CR3T-ZWEI"
)

const v2KontenCollection = `{"d":{"results":[` +
	`{"__metadata":{"uri":"http://ref.example/odata/Konten(1)","type":"Ref.Konto"},"Id":1,"Name":"Anvil","password":"` + v2Geheimnis1 + `"},` +
	`{"__metadata":{"uri":"http://ref.example/odata/Konten(2)","type":"Ref.Konto"},"Id":2,"Name":"Bolt","password":"` + v2Geheimnis2 + `"}]}}`

// v2KontenAustausche sind die zwei Austausche der Aufnahme des Dienstes der Konten.
func v2KontenAustausche() []v2Austausch {
	return []v2Austausch{
		{"K1", "/odata/$metadata", "application/xml", v2TypXML, v2KontenMetadaten},
		{"K2", "/odata/Konten", acceptJSON, v2TypJSON, v2KontenCollection},
	}
}

// v2KontenAntwort ist die Antwort des Dienstes der Konten auf einen Pfad.
func v2KontenAntwort(pfad, _ string, _ bool) (typ, body string, ok bool) {
	for _, a := range v2KontenAustausche() {
		if pfad == a.pfad {
			return a.typ, a.body, true
		}
	}
	return "", "", false
}

// TestV2OrakelOhneCode: die Dateien des Referenzdienstes und der Erwartungen importieren keines der Pakete der V2-Codecs, gleich
// unter welchem Namen (die Pfade zählen, nicht die Namen).
func TestV2OrakelOhneCode(t *testing.T) {
	dateien := []string{"v2_referenzdienst_test.go", "v2_rundlauf_test.go", "v2_mehrere_test.go", "../../src/bootstrap/v2_ursache_test.go"}
	verboten := []string{"/odata/csdlv2", "/odata/jsoncodecv2", "/odata/urlparserv2"}
	n := 0
	for _, datei := range dateien {
		f, err := parser.ParseFile(token.NewFileSet(), datei, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("%s: %v", datei, err)
		}
		n++
		for _, imp := range f.Imports {
			pfad, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				t.Fatalf("%s: %s: %v", datei, imp.Path.Value, err)
			}
			for _, v := range verboten {
				if strings.HasSuffix(pfad, v) || strings.Contains(pfad, v+"/") {
					t.Errorf("%s importiert %s", datei, pfad)
				}
			}
		}
	}
	if n != 4 || len(verboten) != 3 {
		t.Errorf("Menge: %d Dateien, %d Pakete; erwartet 4 und 3", n, len(verboten))
	}
}

func TestV2SAPAuswahl(t *testing.T) {
	roh := strings.Replace(v2Metadaten, "<Schema ", `<Schema xmlns:sap="http://www.sap.com/Protocols/SAPData" `, 1)
	roh = strings.Replace(roh, `Name="Product"`, `Name="Product" sap:updatable = 'fals&#x65;'`, 1)
	roh = strings.Replace(roh, `Name="Active"`, `Name="Active" sap:required="true"`, 1)
	roh = strings.Replace(roh, `Name="Products"`, `Name="Products" sap:upsertable="false"`, 1)
	ref := neuerV2DienstMit(t, func(pfad, query string, json bool) (string, string, bool) {
		if pfad == "/odata/$metadata" {
			return v2TypXML, roh, true
		}
		return v2Antwort(pfad, query, json)
	})
	w := v2AufbauVon(t, ref, v2Austausche(), v2HashVon(roh))
	h, c := w.start("mock")
	frage := w.anfrageAn(c)
	for _, weg := range v2Wege() {
		body := `{"Id":` + weg.id + `,"Name":"neu"}`
		pruefeV2Schreibantwort(t, weg, weg.sende(w, c, body, "-"))
		if _, err := h.Workspaces().Reset(context.Background(), w.ws.ID); err != nil {
			t.Fatal(err)
		}
	}
	for _, fall := range []struct {
		pfad, typ, soll string
	}{
		{"/odata/$metadata", "application/atom+xml", roh},
		{"/odata/Ref.Product/$metadata", "application/atom+xml", ""},
		{"/odata/Product,Product/$metadata", "application/atom+xml", ""},
		{"/odata/Entity('Product')?$format=json", "application/json;charset=utf-8", `{"d":{"businessKeys":["Id"]}}`},
	} {
		r := frage("GET", fall.pfad)
		if r.status != 200 || r.header.Get("Content-Type") != fall.typ || r.header.Get("DataServiceVersion") != "2.0" {
			t.Fatalf("%s: %d %v %s", fall.pfad, r.status, r.header, r.body)
		}
		if fall.soll != "" {
			if string(r.body) != fall.soll {
				t.Errorf("%s: %s", fall.pfad, r.body)
			}
			continue
		}
		for _, merkmal := range []string{`sap:updatable = 'fals&#x65;'`, `sap:required="true"`, `sap:upsertable="false"`, `Name="Product"`, `Name="Products"`, `Name="Archive"`} {
			if strings.Count(string(r.body), merkmal) != 1 {
				t.Fatalf("%s: erwartet genau einmal %s in %s", fall.pfad, merkmal, r.body)
			}
		}
		if strings.Contains(string(r.body), `Name="KBoolean"`) {
			t.Fatalf("%s: fremder Typ in Teilmenge", fall.pfad)
		}
	}
	for pfad, status := range map[string]int{
		"/odata/Products/$metadata":               404,
		"/odata/Product,,KString/$metadata":       400,
		"/odata/Entity('Product')":                400,
		"/odata/Entity('Unbekannt')?$format=json": 404,
	} {
		if r := frage("GET", pfad); r.status != status {
			t.Errorf("%s: %d, erwartet %d: %s", pfad, r.status, status, r.body)
		}
	}
}
