package jsoncodecv2_test

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// Die Zeilen B9, B10, B16 und B17 des Plans (SPEC-177 Nr. 3, SPEC-172 Nr. 6 b): der Folge-Link `__next` der Collection. Das Orakel
// baut die erwartete Ausgabe aus der Ausgabe ohne Link und kennt den Code des Schreibers nicht.

const folgeBasis = wurzel + "/Produkte?"

func mitLink(link string) model.CollectionAntwort {
	c := gutCollection()
	c.FolgeLink = link
	return c
}

// jsonText ist der JSON-String eines Links: `"` und `\` mit Backslash, sonst unverändert; jedes Zeichen unter U+0020 hat ein
// gültiger Link nie.
func jsonText(s string) string {
	return `"` + strings.NewReplacer(bs, bs+bs, `"`, bs+`"`).Replace(s) + `"`
}

// mitFolge ist die erwartete Ausgabe: die Ausgabe ohne Link, vor den schließenden Klammern um das letzte Mitglied `__next` ergänzt.
func mitFolge(ohne, link string) string {
	return strings.TrimSuffix(ohne, "]}}") + `],"__next":` + jsonText(link) + "}}"
}

// gueltigeLinks sind die Formen eines gültigen Links zur Wurzel `wurzel` und zum Set `Produkte`: leere Query, Optionen mit Escapes,
// Zeichen, die JSON escapen muss, Leerzeichen und U+007F (nicht unter U+0020), Zeichen jenseits von ASCII.
func gueltigeLinks() []string {
	return []string{
		folgeBasis, folgeBasis + "$skiptoken=abc", folgeBasis + "$top=5&$skip=2&$filter=Name%20eq%20%27a%27&$skiptoken=Zm9v",
		folgeBasis + `a"b`, folgeBasis + `a` + bs + `b`, folgeBasis + "a b", folgeBasis + "a\x7f", folgeBasis + "a/b?c#d",
		folgeBasis + string(rune(0xE9)), folgeBasis + string(rune(0x10FFFF)), folgeBasis + string(rune(0x2028)), folgeBasis + "[REDACTED]",
		folgeBasis + "paging=snapshot&customPageSize=3&$skiptoken=" + strings.Repeat("A", 4000),
	}
}

// TestFolgeLinkAusgabe (B9, B10): der Link steht als letztes Mitglied `__next` hinter `results`, mit und ohne `__count`, bei keiner,
// einer und drei Entities; die Bytes sind die der Ausgabe ohne Link plus das Mitglied. Menge 13 Links x 4 Anzahlen x 3 Entity-Zahlen.
func TestFolgeLinkAusgabe(t *testing.T) {
	n := 0
	for _, link := range gueltigeLinks() {
		for _, anzahl := range []model.Anzahl{{}, {Vorhanden: true, Wert: 0}, {Vorhanden: true, Wert: 17}, {Vorhanden: false, Wert: 5}} {
			for _, k := range []int{0, 1, 3} {
				c := gutCollection()
				c.Entities, c.Anzahl = c.Entities[:k], anzahl
				ohne := collectionBody(t, "ohne Link", c)
				c.FolgeLink = link
				z := neuesZiel()
				d, err := schreiber().SchreibeCollection(context.Background(), z, testModell(), c)
				if err != nil {
					t.Errorf("Link %q: %v", link, err)
					continue
				}
				z.nurEinWrite(t, "Link "+link)
				if got, want := z.body(), mitFolge(ohne, link); got != want {
					t.Errorf("Link %q, Anzahl %+v, %d Entities:\n got %s\nwant %s", link, anzahl, k, got, want)
				}
				if d.ContentType != "application/json;charset=utf-8" || d.Kennzeichen != (model.Kopfzeile{Name: "DataServiceVersion", Wert: "2.0"}) {
					t.Errorf("Darstellung %+v", d)
				}
				n++
			}
		}
	}
	if n != 13*4*3 {
		t.Errorf("Menge %d, erwartet %d", n, 13*4*3)
	}
	// Ganze Bytes der Ränder: leere Ergebnisse, mit und ohne Anzahl.
	c := mitLink(folgeBasis + "a")
	c.Entities = nil
	if got, want := collectionBody(t, "leer", c), `{"d":{"results":[],"__next":"`+folgeBasis+`a"}}`; got != want {
		t.Errorf("leer: %s, will %s", got, want)
	}
	c.Anzahl = model.Anzahl{Vorhanden: true}
	if got, want := collectionBody(t, "leer mit Anzahl", c), `{"d":{"__count":"0","results":[],"__next":"`+folgeBasis+`a"}}`; got != want {
		t.Errorf("leer mit Anzahl: %s, will %s", got, want)
	}
}

// TestFolgeLinkLeer (B9): der leere Link schreibt kein `__next`; die Ausgabe ist die ohne Feld. Menge 4 Anzahlen.
func TestFolgeLinkLeer(t *testing.T) {
	for _, anzahl := range []model.Anzahl{{}, {Vorhanden: true}, {Vorhanden: true, Wert: 17}, {Wert: 5}} {
		c := gutCollection()
		c.Anzahl = anzahl
		body := collectionBody(t, "leer", c)
		if strings.Contains(body, "__next") || !strings.HasSuffix(body, "]}}") {
			t.Errorf("Anzahl %+v: %s", anzahl, body)
		}
	}
}

// TestFolgeLinkSetUndWurzel (B9): `Wurzel`, `/`, `Set` und `?` des Aufrufs sind das Präfix des Links; jede Wurzel der Form von
// SPEC-169 Nr. 2 und jedes Set des Modells gelten, und der Link eines anderen Sets oder Hosts ist `ErrUngueltig`. Menge 3 x 3 gültig
// und 3 x 3 x 4 fremd.
func TestFolgeLinkSetUndWurzel(t *testing.T) {
	wurzeln := []string{wurzel, "http://h:8080", "https://example.org/a/b"}
	sets := []string{"Produkte", "Produkte2", "Alles"}
	n := 0
	for _, w := range wurzeln {
		for _, s := range sets {
			c := model.CollectionAntwort{Wurzel: w, Set: s, FolgeLink: w + "/" + s + "?x=1"}
			body := collectionBody(t, "gültig "+w+" "+s, c)
			if want := `{"d":{"results":[],"__next":` + jsonText(c.FolgeLink) + `}}`; body != want {
				t.Errorf("%s %s: %s, will %s", w, s, body, want)
			}
			n++
			for _, fremd := range []string{
				"http://fremd/" + s + "?x=1", w + "/" + sets[(indexVon(sets, s)+1)%3] + "?x=1", w + "x/" + s + "?x=1",
				strings.Replace(w, "http", "ftp", 1) + "/" + s + "?x=1",
			} {
				collectionScheitert(t, "fremd "+fremd, model.CollectionAntwort{Wurzel: w, Set: s, FolgeLink: fremd})
				n++
			}
		}
	}
	if n != 9+9*4 {
		t.Errorf("Menge %d, erwartet 45", n)
	}
}

func indexVon(liste []string, s string) int {
	for i, x := range liste {
		if x == s {
			return i
		}
	}
	return -1
}

// TestFolgeLinkAbgewiesen (B9): ein Link, der nicht mit `Wurzel/Set?` beginnt, mit ungültigem UTF-8 oder mit einem Zeichen unter
// U+0020 ist `ErrUngueltig`, dst bleibt leer. Menge 17 Präfixe + 4 UTF-8 + 32 Zeichen x 3 Stellen.
func TestFolgeLinkAbgewiesen(t *testing.T) {
	praefix := []string{
		"a", "?", "/", wurzel, wurzel + "/", wurzel + "/Produkte", wurzel + "/Produkte2?a", wurzel + "/Produkte/?a", wurzel + "/Produkte(1)?a",
		wurzel + "/produkte?a", wurzel + "?a", wurzel + "/?a", "https://h:8080/odata/Produkte?a", "http://h:8081/odata/Produkte?a",
		"http://x/odata/Produkte?a", "/odata/Produkte?a", " " + folgeBasis,
	}
	n := 0
	for _, l := range praefix {
		collectionScheitert(t, "Präfix "+l, mitLink(l))
		n++
	}
	for _, l := range []string{folgeBasis + "\xff", folgeBasis + "\xc3", folgeBasis + "\xed\xa0\x80", folgeBasis + "\xc0\x80"} {
		collectionScheitert(t, "UTF-8 "+l, mitLink(l))
		n++
	}
	for c := range 0x20 {
		z := string(rune(c))
		for _, l := range []string{folgeBasis + z + "ab", folgeBasis + "a" + z + "b", folgeBasis + "ab" + z} {
			collectionScheitert(t, "Zeichen", mitLink(l))
			n++
		}
	}
	if n != 17+4+32*3 {
		t.Errorf("Menge %d, erwartet 117", n)
	}
}

// TestFolgeLinkVertrag (B16): mit Link gelten die Zusagen von SPEC-168 Nr. 1 und 6 wie ohne: ein ungültiges Argument geht dem Kontext
// vor, ein beendeter Kontext liefert seinen Fehler und lässt dst leer, Err wird einmal unmittelbar vor dem einen Write gefragt, ein
// Fehler von dst und ein kurzer Write kommen unverändert. Menge 3 + 1 + 1 + 3 + 2.
func TestFolgeLinkVertrag(t *testing.T) {
	gut := mitLink(folgeBasis + "$skiptoken=a")
	schlecht := mitLink("http://fremd/Produkte?a")
	abgebrochen, cancel := context.WithCancel(context.Background())
	cancel()
	// ein beendeter Kontext: sein Fehler, dst unberührt
	z := neuesZiel()
	d, err := schreiber().SchreibeCollection(abgebrochen, z, testModell(), gut)
	if err != context.Canceled || d != (model.Darstellung{}) {
		t.Errorf("beendet: %v, %+v", err, d)
	}
	z.leer(t, "beendet mit Link")
	// Err einmal, vor dem einen Write
	z = neuesZiel()
	k := neuerKontext(z, nil)
	if _, err := schreiber().SchreibeCollection(k, z, testModell(), gut); err != nil {
		t.Fatalf("aktiv: %v", err)
	}
	if got := strings.Join(*z.log, ","); got != "Err,Write" || k.doneN != 0 || k.deadlN != 0 {
		t.Errorf("Ereignisse %q, Done %d, Deadline %d, will Err,Write", got, k.doneN, k.deadlN)
	}
	z.nurEinWrite(t, "aktiv mit Link")
	// ein ungültiger Link geht dem beendeten Kontext vor
	z = neuesZiel()
	k = neuerKontext(z, context.Canceled)
	_, err = schreiber().SchreibeCollection(k, z, testModell(), schlecht)
	istUngueltig(t, err, "ungültiger Link und beendeter Kontext")
	if len(*z.log) != 0 {
		t.Errorf("ungültiger Link und beendeter Kontext: Ereignisse %v", *z.log)
	}
	// ein Fehler von dst und ein kurzer Write
	sentinel := errors.New("dst kaputt")
	for was, f := range map[string]struct {
		z    *ziel
		want error
	}{
		"Fehler":  {&ziel{log: &[]string{}, kurz: -1, err: sentinel}, sentinel},
		"kurz 0":  {&ziel{log: &[]string{}, kurz: 0}, io.ErrShortWrite},
		"kurz -1": {&ziel{log: &[]string{}, kurz: -2}, io.ErrShortWrite},
	} {
		d, err := schreiber().SchreibeCollection(context.Background(), f.z, testModell(), gut)
		if err != f.want || d != (model.Darstellung{}) || len(f.z.writes) != 1 {
			t.Errorf("%s: %v, %+v, %d Writes", was, err, d, len(f.z.writes))
		}
	}
	// ein ungültiger Link und ein Fehler von dst: dst bleibt leer
	z = &ziel{log: &[]string{}, kurz: -1, err: sentinel}
	_, err = schreiber().SchreibeCollection(context.Background(), z, testModell(), schlecht)
	istUngueltig(t, err, "ungültiger Link und dst-Fehler")
	z.leer(t, "ungültiger Link und dst-Fehler")
}

// TestFolgeLinkWiederholung (B17): derselbe Aufruf gibt dieselben Bytes und dieselbe Darstellung, gleich darauf, nach einem anderen Link und mit einem
// zweiten Schreiber. Jeder Aufruf schreibt in ein frisches Ziel.
func TestFolgeLinkWiederholung(t *testing.T) {
	m := testModell()
	s := schreiber()
	type antwort struct {
		body        string
		darstellung model.Darstellung
	}
	schreibe := func(was string, c model.CollectionAntwort) antwort {
		t.Helper()
		z := neuesZiel()
		d, err := s.SchreibeCollection(context.Background(), z, m, c)
		if err != nil {
			t.Fatalf("%s: %v", was, err)
		}
		z.nurEinWrite(t, was)
		return antwort{body: z.body(), darstellung: d}
	}

	c := mitLink(folgeBasis + "$top=5&$skiptoken=Zm9v")
	erst := schreibe("erster Aufruf", c)
	if got := schreibe("direkte Wiederholung", c); got != erst {
		t.Errorf("direkte Wiederholung: %+v, erwartet %+v", got, erst)
	}
	schreibe("anderer Link", mitLink(folgeBasis+"x"))
	if got := schreibe("Wiederholung nach anderem Link", c); got != erst {
		t.Errorf("Wiederholung nach anderem Link: %+v, erwartet %+v", got, erst)
	}
	s = schreiber()
	if got := schreibe("zweiter Schreiber", c); got != erst {
		t.Errorf("zweiter Schreiber: %+v, erwartet %+v", got, erst)
	}
}
