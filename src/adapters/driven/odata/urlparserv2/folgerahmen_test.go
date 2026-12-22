package urlparserv2_test

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/adapters/driven/odata/urlparserv2"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// rahmenQuery erzeugt genau n nichtleere Segmente und b rohe Bytes; die Zahl der Serveroptionen bleibt davon unberührt.
func rahmenQuery(n, b int) string {
	q := strings.Repeat("sap-x=x&", n-1) + "sap-x="
	return q + strings.Repeat("x", b-len(q))
}

func rahmenFehler(t *testing.T, p *urlparserv2.Parser, pfad, roh string, ursache model.URLUrsache, ort string) {
	t.Helper()
	u, err := p.ParseURL(pfad, roh)
	var f *model.URLFehler
	if !errors.As(err, &f) || f.Ursache != ursache || f.Ort != ort || u.Ressource.Art != 0 {
		t.Errorf("Pfad %d Bytes, Query %d Bytes: %v, Ressource %v; erwartet %s an %s", len(pfad), len(roh), err, u.Ressource, ursache, ort)
	}
}

func rahmenErfolg(t *testing.T, p *urlparserv2.Parser, roh string, n int, token string) {
	t.Helper()
	u, err := p.ParseURL("/S", roh)
	if err != nil || len(u.Optionen.Sonstige) != n || u.Blaettern.Token != token {
		t.Errorf("Query %d Bytes: %v, %d sonstige Optionen, Tokenlaenge %d; erwartet Erfolg, %d und %d", len(roh), err,
			len(u.Optionen.Sonstige), len(u.Blaettern.Token), n, len(token))
	}
}

// TestFolgerahmenGrenzen (P17/P18) führt beide Grenzen der übrigen Query unabhängig und gemeinsam, je drei Werte mit und ohne Token.
func TestFolgerahmenGrenzen(t *testing.T) {
	p := mitBlaettern()
	for _, token := range []string{"", "Az0-_"} {
		for _, n := range []int{63, 64, 65} {
			for _, b := range []int{32767, 32768, 32769} {
				roh := rahmenQuery(n, b-2) + "&&"
				if token != "" {
					roh += "&$skiptoken=" + token
				}
				switch {
				case b > 32768:
					rahmenFehler(t, p, "/S", roh, model.URLZuLang, "query")
				case n > 64:
					rahmenFehler(t, p, "/S", roh, model.URLZuViele, "query")
				default:
					rahmenErfolg(t, p, roh, n, token)
				}
			}
		}
	}
}

// TestFolgerahmenTokenGrenzen (P19) prüft kanonische Tokenwerte an beiden Grenzen der übrigen Query.
func TestFolgerahmenTokenGrenzen(t *testing.T) {
	p := mitBlaettern()
	for _, n := range []int{0, 1, 16383, 16384, 16385} {
		// Das ganze Alphabet gehört zum Zusatzbudget, nicht nur ein ausgewähltes Zeichen.
		token := strings.Repeat(tokenAlphabet, (n+63)/64)[:n]
		q := rahmenQuery(64, 32768) + "&$skiptoken=" + token
		if n == 0 || n > 16384 {
			rahmenFehler(t, p, "/S", q, model.URLZuLang, "query")
		} else {
			rahmenErfolg(t, p, q, 64, token)
			rahmenErfolg(t, p, "$skiptoken="+token, 0, token)
		}
	}
}

// rahmenKodiertePositionen bildet je ASCII-Zeichenposition den einmal kodierten Text in beiden Hex-Schreibweisen sowie den ganz kodierten Text.
func rahmenKodiertePositionen(text string) []string {
	var formen []string
	for i := range len(text) {
		for _, escape := range []string{pct(text[i : i+1]), strings.ToLower(pct(text[i : i+1]))} {
			f := text[:i] + escape + text[i+1:]
			if !slices.Contains(formen, f) {
				formen = append(formen, f)
			}
		}
	}
	for _, f := range []string{pct(text), strings.ToLower(pct(text))} {
		if !slices.Contains(formen, f) {
			formen = append(formen, f)
		}
	}
	return formen
}

// TestFolgerahmenKodierteNamen prüft das allgemeine Byte- und Segmentbudget für jede nicht-kanonische Namensform.
func TestFolgerahmenKodierteNamen(t *testing.T) {
	formen := []string{""}
	const name = "$skiptoken"
	for i := range len(name) {
		escape := pct(name[i : i+1])
		teile := []string{name[i : i+1], escape}
		if klein := strings.ToLower(escape); klein != escape {
			teile = append(teile, klein)
		}
		var erweitert []string
		for _, f := range formen {
			for _, teil := range teile {
				erweitert = append(erweitert, f+teil)
			}
		}
		formen = erweitert
	}
	if len(formen) != 5184 || formen[0] != name {
		t.Fatalf("Namensformen: %d, erste %q", len(formen), formen[0])
	}
	p := mitBlaettern()
	gesehen := make(map[string]bool, len(formen))
	for _, form := range formen[1:] {
		if gesehen[form] {
			t.Fatalf("Namensform doppelt: %q", form)
		}
		gesehen[form] = true
		t.Run(form, func(t *testing.T) {
			ende := "&" + form + "=Az"
			// Bei beiden Grenzen bleibt ein kodierter Name ein gewöhnliches Segment der Rohquery.
			basis := rahmenQuery(1, 32768-len(ende))
			rahmenErfolg(t, p, basis+ende, 1, "Az")
			rahmenFehler(t, p, "/S", basis+"x"+ende, model.URLZuLang, "query")
			basis = rahmenQuery(63, 512)
			rahmenErfolg(t, p, basis+ende, 63, "Az")
			rahmenFehler(t, p, "/S", basis+"&sap-x=x"+ende, model.URLZuViele, "query")
		})
	}
}

// TestFolgerahmenOhneZusatz (P20) führt jede ausgeschlossene Rohform mit allgemeinem Budget an beiden Grenzen.
func TestFolgerahmenOhneZusatz(t *testing.T) {
	type rohform struct {
		option, danach string
		vorne, aus     bool
		ursache        model.URLUrsache
		token          string
	}
	formen := []rohform{
		{option: "$skiptoken", ursache: model.URLWert},
		{option: "$skiptoken=", ursache: model.URLWert},
		{option: "$skiptoken=" + strings.Repeat("a", 16385), ursache: model.URLZuLang},
		{option: "$skiptoken=Az", danach: "&", token: "Az"},
		{option: "$skiptoken=Az", vorne: true, token: "Az"},
		{option: "$skiptoken=Az", aus: true},
	}
	namen, werte := rahmenKodiertePositionen("$skiptoken"), rahmenKodiertePositionen("Az0")
	if len(namen) != 16 || len(werte) != 6 {
		t.Fatalf("Kodierte Namen %d, Werte %d, erwartet 16 und 6", len(namen), len(werte))
	}
	for _, name := range namen {
		formen = append(formen, rohform{option: name + "=Az", token: "Az"})
	}
	for _, wert := range werte {
		formen = append(formen, rohform{option: "$skiptoken=" + wert, token: "Az0"})
	}
	for _, c := range []string{"+", "=", "/", " ", ".", "%", zeichen(0xe9)} {
		ursache := model.URLWert
		if c == "%" {
			ursache = model.URLKodierung
		}
		formen = append(formen, rohform{option: "$skiptoken=A" + c + "z", ursache: ursache})
	}
	if len(formen) != 35 {
		t.Fatalf("Ausgeschlossene Rohformen %d, erwartet 35", len(formen))
	}
	for _, f := range formen {
		for _, n := range []int{63, 64, 65} {
			for _, b := range []int{32767, 32768, 32769} {
				basis := rahmenQuery(n-1, b-len(f.option)-len(f.danach)-1)
				roh, ort := basis+"&"+f.option+f.danach, "query/"+strconv.Itoa(n)
				if f.vorne {
					roh, ort = f.option+"&"+basis, "query/1"
				}
				p := mitBlaettern()
				if f.aus {
					p = urlparserv2.New()
				}
				switch {
				case b > 32768:
					rahmenFehler(t, p, "/S", roh, model.URLZuLang, "query")
				case n > 64:
					rahmenFehler(t, p, "/S", roh, model.URLZuViele, "query")
				case f.ursache != "":
					rahmenFehler(t, p, "/S", roh, f.ursache, ort)
				case f.aus:
					pruefe(t, p, "/S", roh, kmp(model.KompatOption, ort))
				default:
					rahmenErfolg(t, p, roh, n-1, f.token)
				}
			}
		}
	}
}

// TestFolgerahmenRang (P21) führt die Fehlerpaare der Gesamtform, Pfadsyntax und Optionsprüfung mit und ohne Zusatzbudget.
func TestFolgerahmenRang(t *testing.T) {
	p := mitBlaettern()
	pruefe(t, p, "/S", "$count=true&$skiptoken=x", kmp(model.KompatOption, "query/1"))
	pruefe(t, p, "/S", "$skiptoken=x&$count=true", kmp(model.KompatOption, "query/2"))
	for _, suffix := range []string{"", "&$skiptoken=Az"} {
		for _, pf := range []struct {
			text  string
			stufe int
		}{{"/" + strings.Repeat("a", 2048), 0}, {strings.Repeat("/S", 17), 2}, {"/S.", 4}, {"/S", 6}} {
			for _, q := range []struct {
				text  string
				stufe int
			}{{rahmenQuery(1, 32769), 1}, {rahmenQuery(65, 800), 3}, {"$top=x", 5}} {
				stufe := min(pf.stufe, q.stufe)
				ursachen := []model.URLUrsache{model.URLZuLang, model.URLZuLang, model.URLZuViele, model.URLZuViele, model.URLSegment, model.URLWert}
				orte := []string{"pfad", "query", "pfad", "query", "pfad/1", "query/1"}
				rahmenFehler(t, p, pf.text, q.text+suffix, ursachen[stufe], orte[stufe])
			}
		}
		// Beide Query-Grenzen überschritten: die Bytegrenze geht vor (Stufe 0 b vor d).
		rahmenFehler(t, p, "/S", rahmenQuery(65, 32769)+suffix, model.URLZuLang, "query")
	}
	for _, alt := range []string{"$skiptoken=Az", "%24skiptoken=Az"} {
		for _, basis := range []string{"", rahmenQuery(63, 32768-len(alt)-1) + "&"} {
			roh := basis + alt + "&$skiptoken=By"
			n := 2
			if basis != "" {
				n = 65
			}
			rahmenFehler(t, p, "/S", roh, model.URLOptionDoppelt, "query/"+strconv.Itoa(n))
			rahmenFehler(t, p, "/S.", roh, model.URLSegment, "pfad/1")
		}
	}
}

// TestFolgerahmenAlphabet führt das rohe Alphabet an jeder Stelle bis Länge drei, je Byte- und Segmentgrenze der übrigen Query.
func TestFolgerahmenAlphabet(t *testing.T) {
	p := mitBlaettern()
	for c := byte(0x20); c < 0x7f; c++ {
		if c == '&' {
			continue
		}
		for _, token := range tokenStellen(string(c)) {
			for _, basis := range []struct {
				roh     string
				n       int
				ursache model.URLUrsache
			}{
				{rahmenQuery(1, 32768), 1, model.URLZuLang},
				{rahmenQuery(64, 512), 64, model.URLZuViele},
			} {
				q := basis.roh + "&$skiptoken=" + token
				if strings.ContainsRune(tokenAlphabet, rune(c)) {
					rahmenErfolg(t, p, q, basis.n, token)
				} else {
					rahmenFehler(t, p, "/S", q, basis.ursache, "query")
				}
			}
		}
	}
}
