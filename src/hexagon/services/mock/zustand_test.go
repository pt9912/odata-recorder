package mock_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"io"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/inbound"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
	"github.com/pt9912/odata-recorder/src/hexagon/services/mock"
)

// TestPaketOhneZustand hält Z22 in jedem Lauf (SPEC-195 Nr. 12): im Quelltext des Pakets steht keine Paketvariable außer
// der Prüfung der Schnittstelle, keine Sperre, keine Goroutine, kein Kanal, allein die Uhr an S31, kein Zufall, kein Typ mit Methoden
// außer Mocker; der Dienst importiert keinen Adapter, keinen anderen Dienst und kein Paket außerhalb von Domain und Ports.
func TestPaketOhneZustand(t *testing.T) {
	verboten := []string{"sync", "sync/atomic", "math/rand", "math/rand/v2", "crypto/rand", "os", "net", "net/http", "database/sql"}
	fset := token.NewFileSet()
	for _, d := range quelltext(t) {
		f, err := parser.ParseFile(fset, d, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		pruefeZeitstellen(t, d, f)
		for _, imp := range f.Imports {
			p, _ := strconv.Unquote(imp.Path.Value)
			if i := strings.Index(p, "/src/"); i >= 0 {
				rest := p[i+len("/src/"):]
				if !strings.HasPrefix(rest, "hexagon/model") && !strings.HasPrefix(rest, "hexagon/ports/") {
					t.Errorf("%s importiert %s", d, p)
				}
			}
			for _, v := range verboten {
				if p == v {
					t.Errorf("%s importiert %s", d, p)
				}
			}
		}
		for _, decl := range f.Decls {
			switch x := decl.(type) {
			case *ast.GenDecl:
				for _, s := range x.Specs {
					if v, ok := s.(*ast.ValueSpec); ok && x.Tok == token.VAR {
						for _, n := range v.Names {
							if n.Name != "_" {
								t.Errorf("%s: Paketvariable %s", d, n.Name)
							}
						}
					}
				}
			case *ast.FuncDecl:
				if x.Recv == nil {
					continue
				}
				typ := x.Recv.List[0].Type
				if st, ok := typ.(*ast.StarExpr); ok {
					typ = st.X
				}
				if id, ok := typ.(*ast.Ident); !ok || id.Name != "Mocker" {
					t.Errorf("%s: Methode %s an einem Typ außer Mocker", d, x.Name.Name)
				}
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n.(type) {
			case *ast.GoStmt:
				t.Errorf("%s: Goroutine", d)
			case *ast.ChanType, *ast.SendStmt:
				t.Errorf("%s: Kanal", d)
			}
			return true
		})
	}
}

// Alle Zugriffe des Zeitpakets dienen dem Ort und dem Tagesformat. Die einzige Zeitablesung ist S31.
func pruefeZeitstellen(t *testing.T, datei string, f *ast.File) {
	t.Helper()
	if err := zeitstellen(datei, f); err != nil {
		t.Errorf("%s: %v", datei, err)
	}
}

func zeitstellen(datei string, f *ast.File) error {
	soll := map[string][]string{
		"mock.go":        {"import", "Konfig: Zeitzone: *time.Location", "New: k.Zeitzone = time.UTC"},
		"zeitfenster.go": {"import", "heutigerTag: jetzt := m.k.Uhr.Now().UTC()", "heutigerTag: return ort.Format(time.DateOnly), nil"},
	}
	var ist []string
	for _, imp := range f.Imports {
		if pfad, _ := strconv.Unquote(imp.Path.Value); pfad == "time" {
			if imp.Name != nil {
				return fmt.Errorf("Zeitimport als %q", imp.Name)
			}
			ist = append(ist, "import")
		}
	}
	var fehler error
	ast.PreorderStack(f, nil, func(n ast.Node, eltern []ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok || fehler != nil {
			return fehler == nil
		}
		id, direkt := sel.X.(*ast.Ident)
		if sel.Sel.Name != "Now" && (!direkt || id.Name != "time") {
			return true
		}
		stelle, err := zeitstelle(eltern)
		if err != nil {
			fehler = err
			return false
		}
		ist = append(ist, stelle)
		return true
	})
	if fehler != nil {
		return fehler
	}
	if !slices.Equal(ist, soll[datei]) {
		return fmt.Errorf("Zeitstellen %v, erwartet %v", ist, soll[datei])
	}
	return nil
}

func zeitstelle(eltern []ast.Node) (string, error) {
	var stelle ast.Node
	var name string
	for _, n := range eltern {
		switch x := n.(type) {
		case *ast.FuncDecl:
			name = x.Name.Name
		case *ast.TypeSpec:
			name = x.Name.Name
		case *ast.Field:
			if len(x.Names) != 1 {
				return "", fmt.Errorf("Uhrfeld ohne eindeutigen Namen")
			}
			name += ": " + x.Names[0].Name
			stelle = x.Type
		case *ast.AssignStmt, *ast.ReturnStmt:
			stelle = x
		}
	}
	if stelle == nil {
		return "", fmt.Errorf("Zugriff ohne Feld, Zuweisung oder Rückgabe")
	}
	var text bytes.Buffer
	if err := format.Node(&text, token.NewFileSet(), stelle); err != nil {
		return "", err
	}
	return name + ": " + text.String(), nil
}

func TestZeitstellenRang(t *testing.T) {
	faelle := []string{
		`import uhr "time"; func f() { _ = uhr.Now() }`,
		`import . "time"; func f() { _ = Now() }`,
		`import _ "time"`,
		`import "time"; func f() { _ = time.Now() }`,
		`import "time"; func f() { jetzt := time.Now; _ = jetzt() }`,
		`import "time"; func f() { _ = time.Local }`,
		`import "time"; func f() { _ = time.LoadLocation }`,
		`func f() { _ = m.k.Uhr.Now() }`,
		`func f() { jetzt := m.k.Uhr.Now; _ = jetzt() }`,
		`func f() { _ = uhr.Now() }`,
	}
	for _, datei := range []string{"mock.go", "zeitfenster.go", "weiterer.go"} {
		quelle := "package mock"
		if datei != "weiterer.go" {
			daten, err := os.ReadFile(datei)
			if err != nil {
				t.Fatal(err)
			}
			quelle = string(daten)
		}
		for _, zusatz := range faelle {
			bild := strings.Replace(quelle, "package mock", "package mock\n"+zusatz, 1)
			if strings.HasPrefix(zusatz, "func") {
				bild = quelle + "\n" + zusatz
			} else if i := strings.Index(zusatz, ";"); i >= 0 {
				bild = strings.Replace(quelle, "package mock", "package mock\n"+zusatz[:i], 1) + "\n" + zusatz[i+1:]
			}
			astDatei, err := parser.ParseFile(token.NewFileSet(), datei, bild, 0)
			if err != nil {
				t.Fatalf("%s %s: %v", datei, zusatz, err)
			}
			if err = zeitstellen(datei, astDatei); err == nil {
				t.Errorf("%s akzeptiert %s", datei, zusatz)
			}
		}
	}
}

// ergebnis fasst Antwort oder Fehler in einen Text: der Code des Fehlers, sonst Status, Header und Body.
func ergebnis(a inbound.Antwort, err error) string {
	if err != nil {
		var f *inbound.Fehler
		if errors.As(err, &f) {
			return "fehler " + f.Code.String()
		}
		return "roh " + err.Error()
	}
	b, rerr := io.ReadAll(a.Body)
	if rerr != nil {
		return "lesefehler " + rerr.Error()
	}
	_ = a.Body.Close()
	return fmt.Sprintf("%d %v %q", a.Status, a.Header, b)
}

// urlFuerGleichzeitig liest die drei Pfade, die TestGleichzeitig stellt: $metadata, ein Set und alles andere (Segment).
func urlFuerGleichzeitig(p, _ string) (model.ODataURL, error) {
	switch p {
	case "/$metadata":
		return model.ODataURL{Ressource: model.Ressource{Art: model.RessourceMetadaten}}, nil
	case "/Set":
		return model.ODataURL{Ressource: model.Ressource{Art: model.RessourceMenge, EntitySet: "Set"}}, nil
	case "/art":
		return model.ODataURL{}, nil
	}
	return model.ODataURL{}, &model.URLFehler{Ursache: model.URLSegment}
}

// TestGleichzeitig hält Z22 für gleichzeitige Aufrufe: 64 Goroutinen × 19 Requests in vier Runden gegen einen Dienst mit acht Services
// (Standard, leere Metadaten, ohne Eintrag, fehlender Blob, Fehler der Probe, nur lesend, Root `/`, leeres Kennzeichen), in drei
// Klassen von Workspaces (unbekannt, fremd, eigen) und mit einem Kontextfehler des Ports, geben je Request die Antwort des Einzelaufrufs;
// unter `make test-race` meldet der Detektor einen ungeordneten Zugriff auf diesen Dienst. Die Aufrufe verwenden Dienste ohne Paging.
// Die aktiven Offset-Lesewege führt TestPagingGleichzeitig.
func TestGleichzeitig(t *testing.T) {
	const goroutinen, requests, runden = 64, 19, 4
	u := neueUmg(t)
	leerKz := neueCodecs(neuesProt(), model.Kopfzeile{})
	leerKz.url.f = urlFuerGleichzeitig
	u.c.url.f = urlFuerGleichzeitig
	probe := neueCodecs(neuesProt(), model.Kopfzeile{Name: "X-Probe", Wert: "p"})
	probe.url.f = urlFuerGleichzeitig
	probe.p.setzeFehler("Schreiber.SchreibeAnzahl", errors.New("roh "+kanarienwert))
	lesend := neueCodecs(neuesProt(), model.Kopfzeile{Name: "X-Lesend", Wert: "l"})
	lesend.url.f = urlFuerGleichzeitig
	u.k.Dienste = append(u.k.Dienste,
		mock.Dienst{ID: "leer", Root: "/leer"}, mock.Dienst{ID: "fehlt", Root: "/fehlt"}, mock.Dienst{ID: "kaputt", Root: "/kaputt"},
		mock.Dienst{ID: "probe", Root: "/probe", Codecs: probe.satz(false, "")}, mock.Dienst{ID: "lesend", Root: "/lesend", Codecs: lesend.satz(true, "")},
		mock.Dienst{ID: "wurzel", Root: "/"}, mock.Dienst{ID: "leerkz", Root: "/leerkz", Codecs: leerKz.satz(false, "")})
	u.md.setze(model.Service{ID: "leerkz", MetadataBlob: metaRef})
	u.md.setze(model.Service{ID: "leer"})
	u.md.setze(model.Service{ID: "kaputt", MetadataBlob: "sha256:fehlt"})
	u.md.setze(model.Service{ID: "probe", MetadataBlob: metaRef})
	u.md.setze(model.Service{ID: "lesend", MetadataBlob: metaRef})
	u.ws.ersatz = func(id string) (model.Workspace, error) {
		name, dienst, _ := strings.Cut(id, "|")
		if strings.HasPrefix(name, "k") {
			return model.Workspace{}, context.Canceled
		}
		g, _ := strconv.Atoi(strings.TrimPrefix(name, "w"))
		switch g % 3 {
		case 0:
			return model.Workspace{}, outbound.ErrNichtGefunden
		case 1:
			return model.Workspace{ID: id, ServiceID: "anderer"}, nil
		}
		return model.Workspace{ID: id, ServiceID: dienst, BaselineSnapshotID: "b"}, nil
	}
	anfragen := func(g, i int) inbound.Anfrage {
		dienst, root := dienstID, dienstRoot
		anders := map[int][2]string{8: {"leer", "/leer"}, 9: {"fehlt", "/fehlt"}, 10: {"kaputt", "/kaputt"}, 11: {"probe", "/probe"},
			12: {"lesend", "/lesend"}, 17: {"wurzel", "/x"}, 18: {"leerkz", "/leerkz"}}
		if r, da := anders[i]; da {
			dienst, root = r[0], r[1]
		}
		a := anfrage("GET", root+"/$metadata")
		a.Header[headerName] = []string{"w" + strconv.Itoa(g) + "|" + dienst}
		switch i {
		case 1:
			a.Methode = "HEAD"
		case 2, 12:
			a.Methode = "POST"
		case 3:
			a.Pfad = ""
		case 4:
			delete(a.Header, headerName)
		case 13:
			a.Laenge = -2
		case 14:
			a.Pfad = dienstRoot + "/art"
		case 15:
			a.Header[headerName] = []string{"k" + strconv.Itoa(g) + "|" + dienst}
		case 16:
			a.Pfad = dienstRoot
		case 5:
			a.Pfad = dienstRoot + "/Set"
		case 6:
			a.Pfad = dienstRoot + "/bad"
		case 7:
			a.RawQuery = "x=" + strconv.Itoa(g)
		}
		return a
	}
	m := u.mocker()
	var soll [goroutinen][requests]string
	for g := range soll {
		for i := range soll[g] {
			soll[g][i] = ergebnis(m.Mock(u.ctx, anfragen(g, i)))
		}
	}
	if soll[2][0] != soll[5][0] || soll[2][0] == soll[1][0] || soll[2][0] == soll[0][0] {
		t.Fatalf("Klassen der Workspaces nicht unterscheidbar: %q %q %q", soll[0][0], soll[1][0], soll[2][0])
	}
	verschieden := map[string]bool{}
	for _, s := range soll[2] {
		verschieden[s] = true
	}
	if len(verschieden) < 13 {
		t.Errorf("nur %d verschiedene Ergebnisse unter %d Requests: %q", len(verschieden), requests, soll[2])
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	var abweichungen []string
	start := make(chan struct{})
	for g := 0; g < goroutinen; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for r := 0; r < runden; r++ {
				for i := 0; i < requests; i++ {
					if got := ergebnis(m.Mock(u.ctx, anfragen(g, i))); got != soll[g][i] {
						mu.Lock()
						abweichungen = append(abweichungen, fmt.Sprintf("g%d i%d: %q, erwartet %q", g, i, got, soll[g][i]))
						mu.Unlock()
					}
				}
			}
		}()
	}
	close(start)
	wg.Wait()
	if len(abweichungen) != 0 {
		t.Errorf("%d Abweichungen, erste: %s", len(abweichungen), abweichungen[0])
	}
}

// Paging-Fälle tragen ihr Soll im Protokoll des sequenziellen Einzelaufrufs und identifizieren jeden parallelen Portaufruf per ctx.
type pagingAufruf struct {
	methode, query, set string
	code                model.Code
	ids                 string
}

type pagingAufrufID struct{}

// TestPagingGleichzeitig führt 16 Goroutinen in vier Runden über beide Methoden und 23 Queryklassen mit aktiven Seitengrößen 1, 2 und 3. Der Detektor prüft
// gleichzeitige Aufrufe auf demselben Mocker, die Wirkungsprobe vergleicht Antwort, Collection-Schreiber und Datenport-Aufrufzahlen.
func TestPagingGleichzeitig(t *testing.T) {
	u := pagingUmg(t, 1)
	m := u.mocker()
	c, _ := pagingCollection(u, m, "GET", "", model.Optionen{})
	mitte := pagingQuery(t, c.FolgeLink)
	c, _ = pagingCollection(u, m, "GET", mitte, model.Optionen{})
	ende := pagingQuery(t, c.FolgeLink)
	cursorBasis := "paging=cursor"
	c, _ = pagingCollection(u, m, "GET", cursorBasis, model.Optionen{})
	cursorMitte := pagingQuery(t, c.FolgeLink)
	c, _ = pagingCollection(u, m, "GET", cursorMitte, model.Optionen{})
	cursorEnde := pagingQuery(t, c.FolgeLink)
	cursorLeer := cursorBasis + "&$skiptoken=" + cursorTokenOrakel(dienstID, cursorBasis, cursorIntPosition(3))
	cursorBasis2 := cursorBasis + "&customPageSize=2"
	c, _ = pagingCollection(u, m, "GET", cursorBasis2, model.Optionen{})
	cursorFolge2 := pagingQuery(t, c.FolgeLink)

	u.co.setze(baselineID, "Sks", model.CoverageComplete)
	u.en.setze("Sks", cursorStringEintrag("a", "a"), cursorStringEintrag("b", strings.Repeat("b", 13000)), cursorStringEintrag("z", "z"))
	const budgetBasis = "customPageSize=1&paging=cursor"
	c, _ = pagingCollectionSet(u, m, "GET", "Sks", budgetBasis, model.Optionen{})
	budgetFolge := cursorQuery(t, "Sks", c.FolgeLink)
	if ids(c.Entities) != "a" || budgetFolge != budgetBasis+"&$skiptoken="+cursorTokenOrakel(dienstID, budgetBasis, cursorBudgetPosition("Sks", "a", "a")) {
		t.Fatalf("F1-Folgeposition: %+v", c)
	}
	var faelle []pagingAufruf
	for _, methode := range []string{"GET", "HEAD"} {
		for _, f := range []pagingAufruf{
			{query: "", ids: "1"}, {query: mitte, ids: "2"}, {query: ende, ids: "3"},
			{query: "paging=offset", ids: "1"}, {query: "customPageSize=2", ids: "1,2"}, {query: "$top=0"},
			{query: cursorBasis, ids: "1"}, {query: cursorMitte, ids: "2"}, {query: cursorEnde, ids: "3"}, {query: cursorLeer},
			{query: cursorBasis2, ids: "1,2"}, {query: cursorFolge2, ids: "3"}, {query: "paging=cursor&customPageSize=3", ids: "1,2,3"},
			{query: "paging=cursor&$skiptoken=A", code: model.CodeE6005},
			{query: "customPageSize=2&paging=cursor", set: "Sks", code: model.CodeE6006},
			{query: budgetBasis, set: "Sks", ids: "a"}, {query: budgetFolge, set: "Sks", code: model.CodeE6006},
			{query: "customPageSize=3&paging=cursor", set: "Sks", ids: "a,b,z"},
			{query: budgetBasis + "&$skiptoken=" + cursorTokenOrakel(dienstID, budgetBasis, cursorBudgetPosition("Sks", "z", "z")), set: "Sks"},
			{query: "paging=snapshot&$skiptoken=A", code: model.CodeE6006},
			{query: "$skiptoken=A", code: model.CodeE6005}, {query: "$skiptoken=-_aZ", code: model.CodeE6005}, {query: "$skiptoken=+", code: model.CodeE6005},
		} {
			f.methode = methode
			if f.set == "" {
				f.set = setProducts
			}
			faelle = append(faelle, f)
		}
	}
	if len(faelle) != 2*23 {
		t.Fatalf("%d Methodenklassen, erwartet 46", len(faelle))
	}
	asts := make(map[string]model.ODataURL)
	for _, f := range faelle {
		o := model.Optionen{}
		if f.query == "$top=0" {
			o.Top = model.ZahlOption{Gesetzt: true}
		}
		asts[f.query] = pagingURL(t, model.RessourceMenge, f.set, f.query, o)
	}
	u.c.url.f = func(_, roh string) (model.ODataURL, error) {
		if roh == "$skiptoken=+" {
			return model.ODataURL{}, &model.URLFehler{Ursache: model.URLWert, Ort: "query/1"}
		}
		return asts[roh], nil
	}
	rufe := func(ctx context.Context, f pagingAufruf) (inbound.Antwort, error) {
		a := anfrage(f.methode, dienstRoot+"/Products")
		a.RawQuery = f.query
		return m.Mock(ctx, a)
	}
	sollAntwort := make([]string, len(faelle))
	sollCollection := make([]model.CollectionAntwort, len(faelle))
	for i, f := range faelle {
		u.p.leeren()
		a, err := rufe(u.ctx, f)
		if f.code != 0 {
			var fehler *inbound.Fehler
			if !errors.As(err, &fehler) || fehler.Code != f.code {
				t.Fatalf("Einzelaufruf %s %q: %v", f.methode, f.query, err)
			}
			if f.code == model.CodeE6006 && f.set == "Sks" {
				pruefeCursorAusgabefehlerOrt(t, u, a, err, f.code, "query/2")
			}
		} else {
			if err != nil || a.Status != 200 {
				t.Fatalf("Einzelaufruf %s %q: %d, %v", f.methode, f.query, a.Status, err)
			}
			modus := string(asts[f.query].Blaettern.Modus)
			if modus == "" {
				modus = "offset"
			}
			pagingModusKopf(t, a, modus)
			sollCollection[i] = u.letzteCollection()
			if ids(sollCollection[i].Entities) != f.ids {
				t.Fatalf("Einzelaufruf %q: Entities %s statt %s", f.query, ids(sollCollection[i].Entities), f.ids)
			}
		}
		sollAntwort[i] = ergebnis(a, err) + fmt.Sprint(err)
	}
	u.p.leeren()
	const goroutinen, runden = 16, 4
	var wg sync.WaitGroup
	start := make(chan struct{})
	for g := range goroutinen {
		wg.Go(func() {
			<-start
			for r := range runden {
				for i := range faelle {
					j := (i + g + r) % len(faelle)
					f := faelle[j]
					ctx := context.WithValue(u.ctx, pagingAufrufID{}, (g*runden+r)*len(faelle)+j)
					a, err := rufe(ctx, f)
					if got := ergebnis(a, err) + fmt.Sprint(err); got != sollAntwort[j] {
						t.Errorf("Paralleler Aufruf %d %q: %s statt %s", g, f.query, got, sollAntwort[j])
					}
				}
			}
		})
	}
	close(start)
	wg.Wait()
	pruefePagingPortaufrufe(t, u, faelle, sollCollection, goroutinen*runden)
	pruefePagingPortfolge(t, u, faelle, goroutinen*runden)
}

func pruefePagingPortaufrufe(t *testing.T, u *umg, faelle []pagingAufruf, soll []model.CollectionAntwort, runden int) {
	t.Helper()
	for _, op := range []string{"Coverage.Get", "Entities.ListSet", "Schreiber.SchreibeCollection"} {
		zaehler := make([]int, runden*len(faelle))
		for _, e := range u.p.von(op) {
			id, ok := e.ctx.Value(pagingAufrufID{}).(int)
			if !ok || id < 0 || id >= len(zaehler) {
				t.Fatalf("%s ohne gültige Aufruf-ID", op)
			}
			zaehler[id]++
			if op == "Schreiber.SchreibeCollection" && !reflect.DeepEqual(e.args[2], soll[id%len(faelle)]) {
				got, want := e.args[2].(model.CollectionAntwort), soll[id%len(faelle)]
				t.Errorf("Collection bei Aufruf %d %q: Entities %s statt %s; Linklänge %d statt %d; Schreiberargumente weichen ab", id, faelle[id%len(faelle)].query, ids(got.Entities), ids(want.Entities), len(got.FolgeLink), len(want.FolgeLink))
			}
		}
		for id, n := range zaehler {
			want := 0
			f := faelle[id%len(faelle)]
			if f.code == 0 || f.set == "Sks" && op != "Schreiber.SchreibeCollection" {
				want = 1
			}
			if n != want {
				t.Errorf("%s bei Aufruf %d: %d statt %d", op, id, n, want)
			}
		}
	}
}

// pruefePagingPortfolge zählt jeden kontexttragenden Port pro Aufruf, den Parser insgesamt und jede fremde Operation.
func pruefePagingPortfolge(t *testing.T, u *umg, faelle []pagingAufruf, runden int) {
	t.Helper()
	anzahl := runden * len(faelle)
	if u.p.anzahl("URL.ParseURL") != anzahl {
		t.Errorf("Parser-Aufrufe %d, erwartet %d", u.p.anzahl("URL.ParseURL"), anzahl)
	}
	vor := []string{"Workspaces.Get", "Metadaten.Get", "Blobs.Open", "MetadatenCodec.ParseMetadata"}
	alle := append(slices.Clone(vor), "Coverage.Get", "Entities.ListSet", "Schreiber.SchreibeCollection")
	for _, op := range u.p.ops() {
		if op != "URL.ParseURL" && !slices.Contains(alle, op) {
			t.Errorf("Unerwartete Operation %s", op)
		}
	}
	proID := make([][]string, anzahl)
	for _, ev := range u.p.ev {
		if ev.op == "URL.ParseURL" {
			continue
		}
		if ev.ctx == nil {
			t.Fatalf("%s ohne ctx", ev.op)
		}
		id, ok := ev.ctx.Value(pagingAufrufID{}).(int)
		if !ok || id < 0 || id >= anzahl {
			t.Fatalf("%s ohne Aufruf-ID", ev.op)
		}
		proID[id] = append(proID[id], ev.op)
	}
	for id, ops := range proID {
		f := faelle[id%len(faelle)]
		want := vor
		switch {
		case f.query == "$skiptoken=+":
			want = nil
		case f.code == 0:
			want = alle
		case f.set == "Sks":
			want = alle[:len(alle)-1]
		}
		if !slices.Equal(ops, want) {
			t.Errorf("Portfolge %d %q: %v statt %v", id, f.query, ops, want)
		}
	}
}
