package integration_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/bootstrap"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/inbound"
)

// Folgen der URL-Regel in Bodies für das Weiterblättern und den Import (LH-QA-04, LH-FA-14, SPEC-118 Nr. 13, LH-FA-14.a):
// die Tests halten fest, was ein Client dort bekommt.

const folgeCSDL = `<?xml version="1.0" encoding="utf-8"?>
<edmx:Edmx Version="4.0" xmlns:edmx="http://docs.oasis-open.org/odata/ns/edmx">
  <edmx:DataServices>
    <Schema Namespace="Ref" xmlns="http://docs.oasis-open.org/odata/ns/edm">
      <EntityType Name="Link">
        <Key><PropertyRef Name="Url"/></Key>
        <Property Name="Url" Type="Edm.String" Nullable="false"/>
        <Property Name="Ziel" Type="Edm.String"/>
      </EntityType>
      <EntityContainer Name="Container">
        <EntitySet Name="Links" EntityType="Ref.Link"/>
        <EntitySet Name="Andere" EntityType="Ref.Link"/>
      </EntityContainer>
    </Schema>
  </edmx:DataServices>
</edmx:Edmx>
`

// folgeDienst liefert $metadata und je Anfrage den Body, den seite nennt; seite darf Header der Antwort setzen.
func folgeDienst(t *testing.T, seite func(basis string, r *http.Request, h http.Header) string) *httptest.Server {
	t.Helper()
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/odata/$metadata" {
			w.Header().Set("Content-Type", "application/xml")
			_, _ = io.WriteString(w, folgeCSDL)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"@odata.context":"`+srv.URL+`/odata/$metadata#`+r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]+`",`+
			seite(srv.URL, r, w.Header())+`}`)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func folgeImport(ctx context.Context, h *bootstrap.Handle, importID, sitzung string) (inbound.ImportErgebnis, error) {
	hash := sha256.Sum256([]byte(folgeCSDL))
	return h.Import().Import(ctx, inbound.ImportAnfrage{
		ImportID: importID, ServiceID: serviceID, SourceSessionIDs: []string{sitzung}, MetadataHash: "sha256:" + hex.EncodeToString(hash[:]),
	})
}

func ersteSitzung(ctx context.Context, t *testing.T, h *bootstrap.Handle) string {
	t.Helper()
	sessions, err := h.Sessions().List(ctx)
	if err != nil || len(sessions) != 1 {
		t.Fatalf("erste Session: %+v, %v", sessions, err)
	}
	return sessions[0].ID
}

// berichtLinks liefert Status und Enden der Ketten des Sets Links aus dem Report des Imports.
func berichtLinks(t *testing.T, report string) (status string, enden []string) {
	t.Helper()
	var r struct {
		Coverage []struct {
			EntitySet string `json:"entity_set"`
			Status    string `json:"status"`
			Evidence  struct {
				Chains []struct {
					End string `json:"end"`
				} `json:"chains"`
			} `json:"evidence"`
		} `json:"coverage"`
	}
	if err := json.Unmarshal([]byte(report), &r); err != nil {
		t.Fatalf("Report: %v", err)
	}
	for _, e := range r.Coverage {
		if e.EntitySet != "Links" {
			continue
		}
		for _, k := range e.Evidence.Chains {
			enden = append(enden, k.End)
		}
		return e.Status, enden
	}
	t.Fatalf("Report ohne Links: %s", report)
	return "", nil
}

// TestRundlaufLinkOhneTreffer (SPEC-115 Nr. 3 und SPEC-118 Nr. 13 *Folge im Betrieb*, LH-FA-14.a): ändert die URL-Regel den
// Pfad eines Links oder seine Query über SPEC-115 Nr. 4 hinaus, ist die Anfrage zur ausgelieferten Adresse ODR-E5001, aus dem
// Body wie aus jedem Header mit Adresse, die Kette des Body-Links endet im Import `seite_fehlt`, und der Wert der Folgeanfrage
// steht in DATA_DIR. Die übrigen Fälle treffen.
func TestRundlaufLinkOhneTreffer(t *testing.T) {
	faelle := []struct {
		name, query, angabe string
		trifft              bool
		status, ende        string
		bleibt, pfad        string
	}{
		{name: "gelisteter Name hinter & im Pfad", pfad: "/Kunden('M&Code=5')", query: "$skiptoken=1", status: "partial", ende: "seite_fehlt"},
		{name: "Benutzerangabe im Pfad", pfad: "//Nutzer('a@b.example')", query: "$skiptoken=1", status: "partial", ende: "seite_fehlt"},
		{name: "anderer Name im Pfad", pfad: "/Kunden('M&Land=5')", query: "$skiptoken=1&token=S3CR3T-L", trifft: true,
			status: "partial", ende: "seite_nicht_lesbar"},
		{name: "Benutzerangabe in der Query", query: "$skiptoken=1&cb=//S3CR3T-U@h.example", status: "partial", ende: "seite_fehlt", bleibt: "S3CR3T-U"},
		{name: "Filter in der Form einer Benutzerangabe", query: "$filter=Url%20eq%20'http://a.example'%20or%20Ziel%20eq%20'x@y.example'",
			status: "partial", ende: "seite_fehlt"},
		{name: "Name hinter ? in einem Wert", query: "$skiptoken=1&returnUrl=/cb?token=S3CR3T-R", status: "partial", ende: "seite_fehlt", bleibt: "S3CR3T-R"},
		{name: "zweites ? vor dem Namen", query: "?token=S3CR3T-D", status: "partial", ende: "seite_fehlt", bleibt: "S3CR3T-D"},
		{name: "Name hinter ? in $filter", query: "$filter=Ziel%20eq%20'/p?sig=S3CR3T-F'", status: "partial", ende: "seite_fehlt", bleibt: "S3CR3T-F"},
		{name: "gelisteter Name", query: "$skiptoken=1&token=S3CR3T-A", trifft: true, status: "partial", ende: "key_redacted"},
		{name: "Name hinter ;", query: "$skiptoken=1;access_token=S3CR3T-B", trifft: true, status: "partial", ende: "key_redacted"},
		{name: "? in einem ersetzten Wert", query: "token=a?password=S3CR3T-C", trifft: true, status: "partial", ende: "key_redacted"},
		{name: "Benutzerangabe in einem ersetzten Wert", query: "$skiptoken=1&token=//S3CR3T-W@h.example", trifft: true, status: "partial",
			ende: "key_redacted"},
		{name: "Benutzerangabe der Adresse selbst", query: "$skiptoken=1", angabe: "u:S3CR3T-P@", trifft: true, status: "complete", ende: "proven"},
	}
	// Die Header der Antwort mit Adresse, je mit dem Text davor und dahinter.
	kopfAdressen := map[string][2]string{"Location": {}, "Content-Location": {}, "Link": {"<", `>; rel="next"`},
		"Refresh": {"0; url=", ""}, "OData-EntityId": {}, "OData-Location": {}}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			ctx := context.Background()
			srv := folgeDienst(t, func(basis string, r *http.Request, h http.Header) string {
				if r.URL.RawQuery != "" {
					return `"value":[{"Url":"b"}]`
				}
				link := strings.Replace(basis, "http://", "http://"+f.angabe, 1) + "/odata" + f.pfad + "/Links?" + f.query
				for name, um := range kopfAdressen {
					h.Set(name, um[0]+link+um[1])
				}
				return `"value":[{"Url":"a"}],"@odata.nextLink":"` + link + `"`
			})
			dir := t.TempDir()
			rec := hochgefahren(ctx, t, konfig(t, "record", dir, srv.URL+"/odata"))
			sitzung := ersteSitzung(ctx, t, rec)
			rc := neuerClient(t, rec.Adresse())
			rc.hole(anfrage{"/odata/$metadata", acceptXML}, nil)
			erste := rc.hole(anfrage{"/odata/Links", acceptJSON}, nil)
			original := folgeLink(t, erste)
			if w := rc.hole(folgeAnfrage(t, original), nil); w.status != 200 {
				t.Fatalf("Folgeseite beim Aufzeichnen: %d %s", w.status, w.body)
			}
			if _, err := rec.Sessions().Beenden(ctx, sitzung); err != nil {
				t.Fatalf("Beenden: %v", err)
			}
			erg, err := folgeImport(ctx, rec, "folge-import", sitzung)
			if err != nil {
				t.Fatalf("Import: %v", err)
			}
			if status, enden := berichtLinks(t, erg.Import.ReportJSON); status != f.status || !slices.Equal(enden, []string{f.ende}) {
				t.Errorf("Coverage %s %v, erwartet %s %s", status, enden, f.status, f.ende)
			}
			ws, err := rec.Workspaces().Create(ctx, erg.Import.BaselineSnapshotID, "")
			if err != nil {
				t.Fatalf("Create: %v", err)
			}
			if err := rec.Herunterfahren(ctx); err != nil {
				t.Fatalf("Herunterfahren(record): %v", err)
			}
			if f.bleibt != "" {
				if _, funde := durchsuche(t, dir, []string{f.bleibt}); len(funde) == 0 {
					t.Errorf("%s steht nicht in DATA_DIR", f.bleibt)
				}
			}
			rep := hochgefahren(ctx, t, konfig(t, "replay", dir, srv.URL+"/odata", "REPLAY_REDACTED_BODIES=true", "REPLAY_STRATEGY=first"))
			pc := neuerClient(t, rep.Adresse())
			z := map[string]string{"X-Recorder-Workspace": ws.ID, "X-Recorder-Recording-Session": sitzung, "X-Recorder-Replay-Session": "rep-folge"}
			w := pc.hole(anfrage{"/odata/Links", acceptJSON}, z)
			if w.status != 200 {
				t.Fatalf("erste Seite beim Abspielen: %d %s", w.status, w.body)
			}
			ausgeliefert := folgeLink(t, w)
			if _, err := url.Parse(ausgeliefert); err != nil || ausgeliefert == original {
				t.Fatalf("ausgelieferter Link %q (%v), original %q", ausgeliefert, err, original)
			}
			ziele := map[string]string{"Body": ausgeliefert}
			for name, um := range kopfAdressen {
				ziele[name] = strings.TrimSuffix(strings.TrimPrefix(w.header.Get(name), um[0]), um[1])
			}
			for ort, ziel := range ziele {
				folge := pc.hole(folgeAnfrage(t, ziel), z)
				switch {
				case f.trifft && folge.status != 200:
					t.Errorf("%s %q: %d %s", ort, ziel, folge.status, folge.body)
				case !f.trifft && (folge.status != 404 || odrCode(folge.body) != "ODR-E5001"):
					t.Errorf("%s %q: %d %s, erwartet ODR-E5001", ort, ziel, folge.status, folge.body)
				}
			}
		})
	}
}

// mockLinks zählt die Entities, die der Mock unter /odata/Links aus der Baseline liefert; liefert er einen Fehler, nennt
// code ihn.
func mockLinks(ctx context.Context, t *testing.T, dir, baseline string) (n int, code string) {
	t.Helper()
	mock := hochgefahren(ctx, t, konfig(t, "mock", dir, "", "PUBLIC_BASE_URL=http://mock.example"))
	ws, err := mock.Workspaces().Create(ctx, baseline, "")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	w := neuerClient(t, mock.Adresse()).hole(anfrage{"/odata/Links", acceptJSON}, map[string]string{"X-Recorder-Workspace": ws.ID})
	var s struct {
		Value []map[string]any `json:"value"`
	}
	if w.status != 200 {
		return 0, odrCode(w.body)
	}
	if err := json.Unmarshal(w.body, &s); err != nil {
		t.Fatalf("Mock: %d %s (%v)", w.status, w.body, err)
	}
	return len(s.Value), ""
}

// linkEntity ist eine Entity, deren Schlüssel eine URL mit dem Parameter ist.
func linkEntity(parameter, ziel string) string {
	return `{"Url":"http://shop.example/p?` + parameter + `","Ziel":"` + ziel + `"}`
}

// TestImportSchluesselImGeschwaerztenTeil (LH-FA-14.a *Redaction und Import*): zwei Entities, deren Schlüssel sich allein im
// geschwärzten Teil unterscheiden, sind im Import dieselbe: mit verschiedenen Werten scheitert er (ODR-E6101), mit gleichen
// bleibt eine, auf einer Seite wie auf zwei. Unter einem nicht gelisteten Namen bleiben beide. Nennt die erste Seite
// `@odata.count` 2 und bleibt eine, ist die Collection `partial` (`anzahl_abweichend`) und der Mock antwortet ODR-E6003;
// sonst ist sie `complete`.
func TestImportSchluesselImGeschwaerztenTeil(t *testing.T) {
	faelle := []struct {
		name, parameter, ziel1, ziel2 string
		entities                      int // 0: der Import scheitert
	}{
		{"geschwärzt, verschiedene Werte", "code", "eins", "zwei", 0},
		{"geschwärzt, gleiche Werte", "code", "eins", "eins", 1},
		{"nicht gelistet", "land", "eins", "zwei", 2},
	}
	for _, f := range faelle {
		for _, lauf := range []struct {
			seiten int
			anzahl string
		}{{1, ""}, {2, ""}, {1, `"@odata.count":2,`}, {2, `"@odata.count":2,`}} {
			seiten := lauf.seiten
			t.Run(f.name+"/"+strings.Repeat("S", seiten)+lauf.anzahl, func(t *testing.T) {
				ctx := context.Background()
				eins, zwei := linkEntity(f.parameter+"=DE", f.ziel1), linkEntity(f.parameter+"=FR", f.ziel2)
				srv := folgeDienst(t, func(basis string, r *http.Request, _ http.Header) string {
					switch {
					case seiten == 1:
						return lauf.anzahl + `"value":[` + eins + `,` + zwei + `]`
					case r.URL.RawQuery == "":
						return lauf.anzahl + `"value":[` + eins + `],"@odata.nextLink":"` + basis + `/odata/Links?$skiptoken=1"`
					default:
						return `"value":[` + zwei + `]`
					}
				})
				dir := t.TempDir()
				rec := hochgefahren(ctx, t, konfig(t, "record", dir, srv.URL+"/odata"))
				sitzung := ersteSitzung(ctx, t, rec)
				rc := neuerClient(t, rec.Adresse())
				rc.hole(anfrage{"/odata/$metadata", acceptXML}, nil)
				w := rc.hole(anfrage{"/odata/Links", acceptJSON}, nil)
				if seiten == 2 {
					w = rc.hole(folgeAnfrage(t, folgeLink(t, w)), nil)
				}
				if w.status != 200 {
					t.Fatalf("Aufnahme: %d %s", w.status, w.body)
				}
				if _, err := rec.Sessions().Beenden(ctx, sitzung); err != nil {
					t.Fatalf("Beenden: %v", err)
				}
				erg, err := folgeImport(ctx, rec, "schluessel-import", sitzung)
				if f.entities == 0 {
					var fe *inbound.Fehler
					if !errors.As(err, &fe) || fe.Code != model.CodeE6101 {
						t.Fatalf("Import: %+v, %v, erwartet ODR-E6101", erg, err)
					}
					return
				}
				if err != nil {
					t.Fatalf("Import: %v", err)
				}
				status, ende, anzahl, code := "complete", "proven", f.entities, ""
				if lauf.anzahl != "" && f.entities == 1 {
					status, ende, anzahl, code = "partial", "anzahl_abweichend", 0, "ODR-E6003"
				}
				if s, e := berichtLinks(t, erg.Import.ReportJSON); s != status || !slices.Equal(e, []string{ende}) {
					t.Errorf("Coverage %s %v, erwartet %s %s", s, e, status, ende)
				}
				if err := rec.Herunterfahren(ctx); err != nil {
					t.Fatalf("Herunterfahren(record): %v", err)
				}
				if n, c := mockLinks(ctx, t, dir, erg.Import.BaselineSnapshotID); n != anzahl || c != code {
					t.Errorf("Mock: %d Entities, %q, erwartet %d, %q", n, c, anzahl, code)
				}
			})
		}
	}
}

// TestImportEigeneSession (LH-FA-14.a *Redaction und Import*): liegt das Entity-Set mit solchen Schlüsseln in einer eigenen
// Session, importiert die andere Session; die eigene scheitert (ODR-E6101).
func TestImportEigeneSession(t *testing.T) {
	ctx := context.Background()
	srv := folgeDienst(t, func(_ string, r *http.Request, _ http.Header) string {
		if r.URL.Path == "/odata/Links" {
			return `"value":[` + linkEntity("code=DE", "eins") + `,` + linkEntity("code=FR", "zwei") + `]`
		}
		return `"value":[{"Url":"a"}]`
	})
	rec := hochgefahren(ctx, t, konfig(t, "record", t.TempDir(), srv.URL+"/odata"))
	andere := ersteSitzung(ctx, t, rec)
	eigene, err := rec.Sessions().Create(ctx, serviceID, "")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	rc := neuerClient(t, rec.Adresse())
	for _, a := range []struct{ sitzung, pfad, accept string }{
		{andere, "/odata/$metadata", acceptXML}, {andere, "/odata/Andere", acceptJSON},
		{eigene.ID, "/odata/$metadata", acceptXML}, {eigene.ID, "/odata/Links", acceptJSON},
	} {
		if w := rc.hole(anfrage{a.pfad, a.accept}, map[string]string{"X-Recorder-Recording-Session": a.sitzung}); w.status != 200 {
			t.Fatalf("%s: %d %s", a.pfad, w.status, w.body)
		}
	}
	for _, id := range []string{andere, eigene.ID} {
		if _, err := rec.Sessions().Beenden(ctx, id); err != nil {
			t.Fatalf("Beenden: %v", err)
		}
	}
	if erg, err := folgeImport(ctx, rec, "andere-import", andere); err != nil || !erg.Neu {
		t.Errorf("andere Session: %+v, %v", erg, err)
	}
	_, err = folgeImport(ctx, rec, "eigene-import", eigene.ID)
	var fe *inbound.Fehler
	if !errors.As(err, &fe) || fe.Code != model.CodeE6101 {
		t.Errorf("eigene Session: %v, erwartet ODR-E6101", err)
	}
}

// leerraumAdressen sind Adressen mit Leerraum am Namen, roh (die ersten fünf) und kodiert; je Form ein Wert `<ort><Nummer>`.
func leerraumAdressen(ort string) (werte, marker []string) {
	for i, f := range []string{"a=1&password =", "a=1& token=", "? access_token=", "a=1&token\t=", "a=1&\ntoken=",
		"access_token%20=", "+token=", "%20token="} {
		marker = append(marker, ort+strconv.Itoa(i))
		werte = append(werte, "http://h.example/p?"+f+marker[i])
	}
	return werte, marker
}

// TestKlartextLeerraumAmNamen (LH-QA-04, LH-FA-14.a, SPEC-115 *Ungeprüft*): steht am Namen Leerraum, bleibt der Wert in
// DATA_DIR im Klartext: roh und kodiert im Body von Anfrage und Antwort und im Text von `$value`, kodiert in `raw_query` und
// in `Location`. Ohne Leerraum wird er ersetzt. Das hält das geltende Verhalten fest; bestätigte Klartext-Grenze ist es für
// Body, `$value` und `raw_query`, nicht für `Location`.
func TestKlartextLeerraumAmNamen(t *testing.T) {
	ctx := context.Background()
	antwortWerte, erwartet := leerraumAdressen("KL-A")
	anfrageWerte, anfrageMarker := leerraumAdressen("KL-R")
	textWerte, textMarker := leerraumAdressen("KL-V")
	erwartet = append(append(erwartet, anfrageMarker...), textMarker...)
	erwartet = append(erwartet, "KL-Q0", "KL-Q1", "KL-Q2", "KL-H0", "KL-H1", "KL-H2")
	alsJSON := func(werte []string) string {
		b, err := json.Marshal(append(werte, "http://h.example/p?token=KL-KONTROLLE"))
		if err != nil {
			t.Fatal(err)
		}
		return `{"v":` + string(b) + `}`
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/$value") {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			_, _ = io.WriteString(w, strings.Join(textWerte, " "))
			return
		}
		w.Header().Set("Location", "http://h.example/p?access_token%20=KL-H0&+token=KL-H1&%20token=KL-H2")
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, alsJSON(antwortWerte))
	}))
	t.Cleanup(srv.Close)
	dir := t.TempDir()
	rec := hochgefahren(ctx, t, konfig(t, "record", dir, srv.URL+"/odata"))
	rc := neuerClient(t, rec.Adresse())
	rc.sende(http.MethodPost, "/odata/Links?access_token%20=KL-Q0&+token=KL-Q1&%20token=KL-Q2&token=KL-KONTROLLE",
		alsJSON(anfrageWerte), "", nil)
	rc.hole(anfrage{"/odata/Links('a')/Url/$value", acceptText}, nil)
	if err := rec.Herunterfahren(ctx); err != nil {
		t.Fatalf("Herunterfahren: %v", err)
	}
	_, funde := durchsuche(t, dir, append(erwartet, "KL-KONTROLLE"))
	var da []string
	for _, f := range funde {
		da = append(da, f.geheimnis)
	}
	slices.Sort(da)
	slices.Sort(erwartet)
	if da = slices.Compact(da); !slices.Equal(da, erwartet) {
		t.Errorf("in DATA_DIR: %v, erwartet %v", da, erwartet)
	}
}
