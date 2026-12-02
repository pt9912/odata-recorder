package model_test

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// Fänger X2 bis X9 zum Durchgang des EDMX (SPEC-118 Nr. 3 a bis d, Nr. 2, 6 bis 9). Die Erwartungen
// sind Literale oder aus der Grammatik von Nr. 3 gerechnet, nie aus dem Code des Redaktors.

const (
	edmxDok      = `<edmx:Edmx Version="4.0"><edmx:DataServices/></edmx:Edmx>`
	edmxKopf     = `<edmx:Edmx ` // bis einschließlich des Entscheidungsbytes von edmxDok
	edmxBOM      = "\xEF\xBB\xBF"
	edmxGrenze   = 16384
	edmxDeklarat = `<?xml version="1.0" encoding="utf-8"?>`
)

// edmxBausteine sind die Bausteine des Vorlaufs außer dem BOM (Nr. 3 a): Leerraum, Deklaration, eine
// Anweisung mit `>` und `?` im Inhalt, ein Kommentar mit `->`, `--`, `>` und `<` im Inhalt, der leere
// Kommentar.
func edmxBausteine() []string {
	return []string{" \r\n\t", edmxDeklarat, `<?p a>b?c ?>`, `<!-- a->b--c>d<e -->`, `<!---->`}
}

// edmxDst zählt jeden Write und hält die Bytes.
type edmxDst struct {
	buf    bytes.Buffer
	writes int
}

func (d *edmxDst) Write(p []byte) (int, error) {
	d.writes++
	return d.buf.Write(p)
}

type edmxErgebnis struct {
	aus    string
	status model.RedactionStatus
	grund  model.UnsicherGrund
	err    error
	writes int
}

func edmxMeta(ct ...string) model.BodyEingang {
	return model.BodyEingang{ContentType: ct, Metadata: true}
}

func edmxLauf(t *testing.T, src io.Reader, ein model.BodyEingang, maxBytes int64) edmxErgebnis {
	t.Helper()
	d := &edmxDst{}
	regeln := bodyRegeln(t)
	regeln.MaxBytes = maxBytes
	st, err := model.RedigiereBody(d, src, ein, regeln)
	return edmxErgebnis{aus: d.buf.String(), status: st, grund: grundVon(err), err: err, writes: d.writes}
}

// edmxSoll prüft einen Durchgang (grund leer: byte-gleich und none) oder einen Verstoß ohne Ausgabe und ohne Write.
func edmxSoll(t *testing.T, wie, doc string, g edmxErgebnis, grund model.UnsicherGrund) {
	t.Helper()
	if grund == "" {
		if g.err != nil || g.status != model.RedactionNone || g.aus != doc {
			t.Errorf("%s: %q %q %v, erwartet byte-gleich und none", wie, kurz(g.aus), g.status, g.err)
		}
		return
	}
	if g.grund != grund || g.status != model.RedactionUnsafe || g.aus != "" || g.writes != 0 {
		t.Errorf("%s: Grund %q, Status %q, Ausgabe %q, Writes %d, erwartet %q ohne Ausgabe", wie, g.grund, g.status, kurz(g.aus), g.writes, grund)
	}
}

// TestEdmxTypen (X2, Nr. 3): jeder positive Typ in 45 Formen mit Metadata=true geht byte-gleich durch, mit Metadata=false ist er
// `typ` ohne Ausgabe und nach höchstens dem einen Read, der die leere Eingabe ausschließt (Nr. 2 vor Nr. 3); zwei Werte im Kopf sind `typ`; jeder negative Typ mit Metadata=true ist `typ`, JSON geht in
// die JSON-Prüfung (`syntax`).
func TestEdmxTypen(t *testing.T) {
	positiv := []string{"application/xml", "text/xml", "application/atom+xml", "text/a+xml", "application/x+xml"}
	negativ := []string{"application/xml-dtd", "application/+xml", "text/+xml", "image/svg+xml", "+xml", "xml",
		"application/xmlx", "application/a+xmlx", "text/plain", "application/json", ""}
	n := 0
	for _, mt := range positiv {
		for _, wert := range xmlTypFormen(mt) {
			for _, meta := range []bool{true, false} {
				n++
				r := einmal(edmxDok)
				g := edmxLauf(t, r, model.BodyEingang{ContentType: []string{wert}, Metadata: meta}, 1<<20)
				if meta {
					edmxSoll(t, wert, edmxDok, g, "")
					continue
				}
				edmxSoll(t, wert+" ohne Metadata", edmxDok, g, model.GrundTyp)
				if r.reads > 1 {
					t.Errorf("%q ohne Metadata: %d Reads, erwartet höchstens den einen für die leere Eingabe (Nr. 2)", wert, r.reads)
				}
			}
		}
		n++
		r := einmal(edmxDok)
		edmxSoll(t, mt+" zweimal", edmxDok, edmxLauf(t, r, edmxMeta(mt, mt), 1<<20), model.GrundTyp)
		if r.reads > 1 {
			t.Errorf("%s zweimal: %d Reads", mt, r.reads)
		}
	}
	for _, mt := range negativ {
		n++
		soll := model.GrundTyp
		if mt == "application/json" {
			soll = model.GrundSyntax
		}
		edmxSoll(t, mt+" mit Metadata", edmxDok, edmxLauf(t, einmal(edmxDok), edmxMeta(mt), 1<<20), soll)
	}
	if soll := 5*45*2 + 5 + 11; n != soll {
		t.Errorf("Menge %d, erwartet %d", n, soll)
	}
}

// TestEdmxWurzel (X3, Nr. 3 b): sieben gültige Namen und dreizehn ungültige, je mit sechs Entscheidungsbytes, ohne und mit
// Deklaration davor (240).
func TestEdmxWurzel(t *testing.T) {
	gueltig := []string{"Edmx", "edmx:Edmx", "a:Edmx", "_x:Edmx", "x-1.y:Edmx", "\xC3\xA9:Edmx", "\x80:Edmx"}
	ungueltig := []string{"", "edmx", "EDMX", "Edmx2", "Edm", "xEdmx", ":Edmx", "a:b:Edmx", "1a:Edmx", "-a:Edmx", ".a:Edmx", "feed", "html"}
	n := 0
	for _, vor := range []string{"", edmxDeklarat + "\n"} {
		for _, d := range []string{" ", "\t", "\n", "\r", "/", ">"} {
			for _, name := range gueltig {
				n++
				doc := vor + "<" + name + d + `Version="4.0"/>`
				edmxSoll(t, doc, doc, edmxLauf(t, einmal(doc), edmxMeta("application/xml"), 1<<20), "")
			}
			for _, name := range ungueltig {
				n++
				doc := vor + "<" + name + d + `Version="4.0"/>`
				edmxSoll(t, doc, doc, edmxLauf(t, einmal(doc), edmxMeta("application/xml"), 1<<20), model.GrundMismatch)
			}
		}
	}
	if n != 2*6*20 {
		t.Errorf("Menge %d, erwartet 240", n)
	}
}

// edmxFolgen sind alle Folgen der Länge 0 bis 3 über die fünf Bausteine (156).
func edmxFolgen() []string {
	folgen := []string{""}
	alle := []string{""}
	for range 3 {
		var naechste []string
		for _, f := range folgen {
			for _, b := range edmxBausteine() {
				naechste = append(naechste, f+b)
			}
		}
		folgen = naechste
		alle = append(alle, folgen...)
	}
	return alle
}

// TestEdmxVorlauf (X4, Nr. 3 a): jede Folge aus bis zu drei Bausteinen, ohne und mit BOM vorn, geht byte-gleich durch (312);
// `<!-->`, `<!--->` und `<?>` sind nicht geschlossen (3).
func TestEdmxVorlauf(t *testing.T) {
	folgen := edmxFolgen()
	if len(folgen) != 156 {
		t.Fatalf("Folgen %d, erwartet 156", len(folgen))
	}
	n := 0
	for _, bom := range []string{"", edmxBOM} {
		for _, f := range folgen {
			n++
			doc := bom + f + edmxDok
			edmxSoll(t, doc, doc, edmxLauf(t, einmal(doc), edmxMeta("text/xml"), 1<<20), "")
		}
	}
	for _, offen := range []string{"<!-->", "<!--->", "<?>"} {
		n++
		doc := offen + "<Edmx/>"
		edmxSoll(t, doc, doc, edmxLauf(t, einmal(doc), edmxMeta("text/xml"), 1<<20), model.GrundMismatch)
	}
	if n != 315 {
		t.Errorf("Menge %d, erwartet 315", n)
	}
}

// TestEdmxVerstoss (X5, Nr. 3 a): dreizehn Verstöße am Anfang und hinter jedem der fünf Bausteine samt BOM sind `mismatch` ohne
// Ausgabe; das BOM am Anfang ist kein Verstoß (77). Die Verstöße mit `<!` enden auf `-->`: als Kommentar gelesen gingen sie durch.
func TestEdmxVerstoss(t *testing.T) {
	verstoesse := []string{"<!DOCTYPE edmx -->", "<!doctype x -->", "<![CDATA[x]]-->", "<!x-->", "<!-x-->", "text", "&#32;", "&amp;",
		edmxBOM, "\xFF\xFE", "\xFE\xFF", "\x00", "{"}
	stellen := append([]string{"", edmxBOM}, edmxBausteine()[:4]...)
	n := 0
	for _, s := range stellen {
		for _, v := range verstoesse {
			if s == "" && v == edmxBOM {
				continue
			}
			n++
			doc := s + v + edmxDok
			edmxSoll(t, doc, doc, edmxLauf(t, einmal(doc), edmxMeta("application/atom+xml"), 1<<20), model.GrundMismatch)
		}
	}
	if n != 6*13-1 {
		t.Errorf("Menge %d, erwartet 77", n)
	}
}

// edmxOrt baut einen Strom, dessen Entscheidungsbyte das Byte pos ist (das BOM mitgezählt) und der dort endet; der Füllstoff
// liegt im Ort. Bei ueber liegt das Byte 16 385 im Füllstoff, und das Entscheidungsbyte folgt erst bei pos + 100.
type edmxOrt struct {
	name      string
	vor, nach string // um den Füllstoff aus fuell; nach endet mit dem Entscheidungsbyte
	fuell     string
}

func (o edmxOrt) strom(bom string, pos int) string {
	n := pos - len(bom) - len(o.vor) - len(o.nach)
	return bom + o.vor + wiederhole(o.fuell, n) + o.nach
}

// TestEdmxGrenze (X6, Nr. 3 c, Nr. 6): vier Orte mal BOM ja und nein mal drei Lagen des Entscheidungsbytes (16 384, 16 385, im
// Füllstoff überschritten) mal vier Werte von MaxBytes (96).
func TestEdmxGrenze(t *testing.T) {
	orte := []edmxOrt{
		{name: "Leerraum", fuell: " ", nach: "<Edmx>"},
		{name: "Kommentar", vor: "<!--", fuell: "x", nach: "--><Edmx>"},
		{name: "Anweisung", vor: "<?p ", fuell: "x", nach: "?><Edmx>"},
		{name: "Name", vor: "<", fuell: "a", nach: ":Edmx>"},
	}
	n := 0
	for _, o := range orte {
		for _, bom := range []string{"", edmxBOM} {
			for _, lage := range []int{edmxGrenze, edmxGrenze + 1, edmxGrenze + 100} {
				doc := o.strom(bom, lage)
				if len(doc) != lage {
					t.Fatalf("%s: %d Bytes, erwartet %d", o.name, len(doc), lage)
				}
				for _, maxBytes := range []int64{edmxGrenze - 1, edmxGrenze, edmxGrenze + 1, 1 << 20} {
					n++
					var soll model.UnsicherGrund
					switch {
					case maxBytes < int64(min(lage, edmxGrenze+1)):
						soll = model.GrundZuGross
					case lage > edmxGrenze:
						soll = model.GrundMismatch
					}
					wie := o.name + " BOM " + map[bool]string{true: "ja", false: "nein"}[bom != ""]
					edmxSoll(t, wie, doc, edmxLauf(t, einmal(doc), edmxMeta("application/xml"), maxBytes), soll)
				}
			}
		}
	}
	if n != 96 {
		t.Errorf("Menge %d, erwartet 96", n)
	}
}

// edmxStroeme sind die Ströme, deren Zerlegung X7 und X8 prüfen, mit ihrem Ergebnis (grund leer: Durchgang).
func edmxStroeme() []struct {
	doc   string
	grund model.UnsicherGrund
} {
	type strom = struct {
		doc   string
		grund model.UnsicherGrund
	}
	out := []strom{{edmxDok, ""}, {edmxBOM + edmxDok, ""}, {edmxBOM + strings.Join(edmxBausteine(), "") + edmxDok, ""}}
	for _, b := range edmxBausteine() {
		out = append(out, strom{b + edmxDok, ""})
	}
	return append(out,
		strom{"<a:Edmx>x</a:Edmx>", ""}, strom{"<Edmx2>", model.GrundMismatch}, strom{"<feed xmlns=\"a\"/>", model.GrundMismatch},
		strom{"<!DOCTYPE x -->" + edmxDok, model.GrundMismatch}, strom{"text" + edmxDok, model.GrundMismatch},
		strom{"<!--><Edmx/>", model.GrundMismatch}, strom{"<?><Edmx/>", model.GrundMismatch}, strom{edmxDeklarat, model.GrundMismatch},
	)
}

// TestEdmxZerlegung (X8, Nr. 8): jedes Ergebnis ist gleich bei jeder Zweiteilung und bei Einzelbytes, auch mit leeren Reads; ein
// Durchgang auf seiner eigenen Ausgabe liefert dieselben Bytes und none.
func TestEdmxZerlegung(t *testing.T) {
	n, soll := 0, 0
	for _, s := range edmxStroeme() {
		soll += len(s.doc) - 1 + 4
		for _, z := range zerlegungen(s.doc) {
			n++
			edmxSoll(t, z.name+" "+s.doc, s.doc, edmxLauf(t, z.leser(), edmxMeta("application/atom+xml"), 1<<20), s.grund)
		}
		if s.grund == "" {
			edmxSoll(t, "Ausgabe von "+s.doc, s.doc, edmxLauf(t, einmal(s.doc), edmxMeta("application/atom+xml"), 1<<20), "")
		}
	}
	if n != soll || n < 800 {
		t.Errorf("%d Zerlegungen, erwartet %d", n, soll)
	}
}

// TestEdmxAusgabe (X7, Nr. 3 d, 7, 9): bricht src nach k Bytes ab, ist es `eingabe`; vor dem Entscheidungsbyte ohne Write, danach
// mit den gelieferten Bytes, je in einem Read und Byte für Byte, der Fehler allein und zusammen mit den Daten. Ein Fehler von dst
// beim ersten Write ist `ausgabe`.
func TestEdmxAusgabe(t *testing.T) {
	n, soll := 0, 0
	for _, vor := range append([]string{"", edmxBOM}, edmxBausteine()...) {
		doc := vor + edmxDok
		entscheid := len(vor) + len(edmxKopf)
		soll += 4*(len(doc)+1) + 2
		for k := 0; k <= len(doc); k++ {
			for _, teil := range []int{0, 1} {
				for _, zusammen := range []bool{false, true} {
					n++
					g := edmxLauf(t, &abbruchReader{daten: doc, k: k, err: errTest, teil: teil, zusammen: zusammen}, edmxMeta("text/xml"), 1<<20)
					switch {
					case g.grund != model.GrundEingabe || !errors.Is(g.err, errTest):
						t.Errorf("%q nach %d Bytes: Grund %q, Fehler %v", vor, k, g.grund, g.err)
					case k < entscheid && (g.aus != "" || g.writes != 0):
						t.Errorf("%q nach %d Bytes: vor dem Entscheidungsbyte %q in %d Writes", vor, k, g.aus, g.writes)
					case k >= entscheid && g.aus != doc[:k]:
						t.Errorf("%q nach %d Bytes: %q, erwartet %q", vor, k, g.aus, doc[:k])
					}
				}
			}
		}
		for _, kurzerWrite := range []bool{false, true} {
			n++
			w := &scheiterWriter{bei: 1, err: errTest, kurz: kurzerWrite}
			regeln := bodyRegeln(t)
			st, err := model.RedigiereBody(w, einmal(doc), edmxMeta("text/xml"), regeln)
			ursache := errTest
			if kurzerWrite {
				ursache = io.ErrShortWrite
			}
			if st != model.RedactionUnsafe || grundVon(err) != model.GrundAusgabe || !errors.Is(err, ursache) || w.writes != 1 {
				t.Errorf("%q, dst scheitert (kurz %v): %q %v nach %d Writes", vor, kurzerWrite, st, err, w.writes)
			}
		}
	}
	if n != soll || n < 7*4*58 {
		t.Errorf("%d Läufe, erwartet %d", n, soll)
	}
}

// TestEdmxLeer (X9, Nr. 2): ein leerer Body ist bei jedem positiven Typ mit Metadata=true none ohne Write, auch nur aus leeren Reads.
func TestEdmxLeer(t *testing.T) {
	positiv := []string{"application/xml", "text/xml", "application/atom+xml", "text/a+xml", "application/x+xml"}
	n := 0
	for _, mt := range positiv {
		for _, src := range []io.Reader{einmal(""), teile(true, false)} {
			n++
			g := edmxLauf(t, src, edmxMeta(mt), 1<<20)
			if g.err != nil || g.status != model.RedactionNone || g.aus != "" || g.writes != 0 {
				t.Errorf("%s leer: %+v", mt, g)
			}
		}
	}
	if n != 10 {
		t.Errorf("Menge %d, erwartet 10", n)
	}
}

// TestEdmxEnde (Nr. 3 c, Klasse „jedes Ende des Stroms vor dem Entscheidungsbyte“): ein Strom, der vor dem Entscheidungsbyte
// endet, ist `mismatch` ohne Ausgabe. (a) Je Zustand des Vorlaufs und des Namens nach dem ersten Byte (12) mindestens ein Ende,
// wo erreichbar auch hinter BOM und Deklaration; das leere Ende gehört Nr. 2 (none, X9). (b) Generator: jedes nichtleere Präfix
// vor dem Entscheidungsbyte jedes Dokuments aus BOM ja/nein, einer Folge von bis zu zwei Bausteinen und zwei Namen.
func TestEdmxEnde(t *testing.T) {
	d := edmxDeklarat
	zustaende := []struct {
		name  string
		enden []string
	}{
		{"erstes BOM-Byte", []string{"\xEF"}},
		{"zweites BOM-Byte", []string{"\xEF\xBB"}},
		{"zwischen den Bausteinen", []string{edmxBOM, " ", edmxBOM + " \r\n\t", d, "<!---->", "<?p?>"}},
		{"nach <", []string{"<", edmxBOM + "<", " <", d + "<"}},
		{"nach <!", []string{"<!", edmxBOM + "<!", d + "<!"}},
		{"nach <!-", []string{"<!-", edmxBOM + "<!-", d + "<!-"}},
		{"im Kommentar", []string{"<!--", "<!-- x", "<!-->", "<!-- a->b", d + "<!-- x"}},
		{"im Kommentar nach -", []string{"<!---", "<!-- x-", d + "<!-- x-"}},
		{"im Kommentar nach --", []string{"<!-- x--", "<!-- x---", d + "<!-- x--"}},
		{"in der Anweisung", []string{"<?", "<?xml", "<?>", edmxBOM + "<?xml version"}},
		{"in der Anweisung nach ?", []string{"<??", "<?xml ?", d[:len(d)-1]}},
		{"im Namen", []string{"<E", "<Edmx", "<edmx:Edmx", "<a:", "<Edmx2", edmxBOM + "<Edmx", d + "<edmx:Edmx", "<!---->" + "<Edmx"}},
	}
	n := 0
	for _, z := range zustaende {
		for _, s := range z.enden {
			n++
			edmxSoll(t, z.name+": "+s, s, edmxLauf(t, einmal(s), edmxMeta("application/xml"), 1<<20), model.GrundMismatch)
		}
	}
	if len(zustaende) != 12 || n != 44 {
		t.Errorf("Zustände %d, Enden %d, erwartet 12 und 44", len(zustaende), n)
	}
	praefixe, soll := 0, 0
	for _, bom := range []string{"", edmxBOM} {
		for _, f := range edmxFolgen()[:31] {
			for _, name := range []string{"Edmx", "edmx:Edmx"} {
				vor := bom + f + "<" + name
				doc := vor + ` Version="4.0"/>`
				edmxSoll(t, "ganz "+doc, doc, edmxLauf(t, einmal(doc), edmxMeta("text/xml"), 1<<20), "")
				soll += len(vor)
				for k := 1; k <= len(vor); k++ {
					praefixe++
					edmxSoll(t, "Präfix "+doc[:k], doc[:k], edmxLauf(t, einmal(doc[:k]), edmxMeta("text/xml"), 1<<20), model.GrundMismatch)
				}
			}
		}
	}
	if praefixe != soll || praefixe < 3000 {
		t.Errorf("%d Präfixe, erwartet %d", praefixe, soll)
	}
}

// edmxPraefixErlaubt ist die Zeichenmenge des Präfixes nach Nr. 3 b, aus dem Wortlaut: ASCII-Buchstaben, Ziffern, `_`, `-`, `.`
// und Bytes ab 0x80; das erste Byte keine Ziffer, kein `-`, kein `.`.
func edmxPraefixErlaubt(b byte, erstes bool) bool {
	ziffer := b >= '0' && b <= '9'
	if erstes && (ziffer || b == '-' || b == '.') {
		return false
	}
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || ziffer || b == '_' || b == '-' || b == '.' || b >= 0x80
}

// TestEdmxPraefixAlphabet (Nr. 3 b, Klasse „Zeichenmenge des Präfixes“): jedes der 256 Bytes an der ersten, einer inneren und der
// letzten Stelle des Präfixes (768); gültig ist der Name genau, wenn das Byte an seiner Stelle erlaubt ist. Die Zahl der erlaubten
// Bytes je Stelle ist gezählt (erste 181, innere und letzte 193).
func TestEdmxPraefixAlphabet(t *testing.T) {
	gezaehlt := map[string]int{}
	n := 0
	for b := 0; b < 256; b++ {
		c := string([]byte{byte(b)})
		for _, s := range []struct {
			stelle, doc string
			erstes      bool
		}{
			{"erste", "<" + c + "x:Edmx>", true},
			{"innere", "<a" + c + "x:Edmx>", false},
			{"letzte", "<ab" + c + ":Edmx>", false},
		} {
			n++
			soll := model.GrundMismatch
			if edmxPraefixErlaubt(byte(b), s.erstes) {
				soll = ""
				gezaehlt[s.stelle]++
			}
			edmxSoll(t, s.stelle+" "+s.doc, s.doc, edmxLauf(t, einmal(s.doc), edmxMeta("application/xml"), 1<<20), soll)
		}
	}
	if n != 768 || gezaehlt["erste"] != 181 || gezaehlt["innere"] != 193 || gezaehlt["letzte"] != 193 {
		t.Errorf("Menge %d, erlaubt %v, erwartet 768 und 181/193/193", n, gezaehlt)
	}
}

// TestEdmxZustandAlphabet (Nr. 3 a, Klasse „jedes andere Byte ist das Verstoßbyte“, in den Zuständen mit genau einem erlaubten
// Byte): nach dem ersten BOM-Byte allein 0xBB, nach dem zweiten allein 0xBF, nach `<!` und nach `<!-` allein `-`. Jedes der 256
// Bytes in jedem dieser Zustände, die zwei mit `<!` auch hinter BOM und Deklaration (8 Stellen, 2048); der Rest des Stroms
// vervollständigt ein EDMX, wenn das Byte das erlaubte ist, so dass genau 8 Ströme durchgehen.
func TestEdmxZustandAlphabet(t *testing.T) {
	stellen := []struct {
		vor, nach string
		erlaubt   byte
	}{
		{"\xEF", "\xBF" + edmxDok, 0xBB},
		{"\xEF\xBB", edmxDok, 0xBF},
		{"<!", "- x -->" + edmxDok, '-'},
		{edmxBOM + "<!", "- x -->" + edmxDok, '-'},
		{edmxDeklarat + "<!", "- x -->" + edmxDok, '-'},
		{"<!-", " x -->" + edmxDok, '-'},
		{edmxBOM + "<!-", " x -->" + edmxDok, '-'},
		{edmxDeklarat + "<!-", " x -->" + edmxDok, '-'},
	}
	n, durch := 0, 0
	for _, s := range stellen {
		for b := 0; b < 256; b++ {
			n++
			doc := s.vor + string([]byte{byte(b)}) + s.nach
			soll := model.GrundMismatch
			if byte(b) == s.erlaubt {
				soll = ""
				durch++
			}
			edmxSoll(t, doc, doc, edmxLauf(t, einmal(doc), edmxMeta("application/xml"), 1<<20), soll)
		}
	}
	if n != 2048 || durch != 8 {
		t.Errorf("Menge %d, durch %d, erwartet 2048 und 8", n, durch)
	}
}

// TestEdmxVorlaufAlphabet (Nr. 3 a, Klasse „jedes andere Byte ist das Verstoßbyte“): jedes der 256 Bytes am Anfang und hinter
// jedem Baustein außer dem leeren Kommentar (6 Stellen, 1536) vor einem EDMX; allein Leerzeichen, Tabulator, LF und CR gehen
// durch (24), jedes andere Byte ist `mismatch`, auch `<` (die Wurzel hieße dann `<edmx:Edmx`) und 0xEF (ein BOM ohne Rest).
func TestEdmxVorlaufAlphabet(t *testing.T) {
	stellen := append([]string{"", edmxBOM}, edmxBausteine()[:4]...)
	n, durch := 0, 0
	for _, s := range stellen {
		for b := 0; b < 256; b++ {
			n++
			doc := s + string([]byte{byte(b)}) + edmxDok
			soll := model.GrundMismatch
			if b == ' ' || b == '\t' || b == '\n' || b == '\r' {
				soll = ""
				durch++
			}
			edmxSoll(t, doc, doc, edmxLauf(t, einmal(doc), edmxMeta("application/xml"), 1<<20), soll)
		}
	}
	if n != 1536 || durch != 24 {
		t.Errorf("Menge %d, durch %d, erwartet 1536 und 24", n, durch)
	}
}

// TestEdmxBausteinEnde (Nr. 3 a, Klasse „Ende am ersten `-->` bzw. `?>`“): ein Kommentar mit 0 bis 6 `-` vor `>`, ohne und mit
// Inhalt, ist geschlossen genau ab zwei `-`; eine Anweisung mit 0 bis 6 `?` vor `>` genau ab einem `?`. Hinter dem ersten Ende
// gilt wieder der Vorlauf: Text danach ist `mismatch` (56 und 2).
func TestEdmxBausteinEnde(t *testing.T) {
	n := 0
	for k := 0; k <= 6; k++ {
		for _, inhalt := range []string{"", " x", "-", " a->b"} {
			n++
			doc := "<!--" + inhalt + strings.Repeat("-", k) + ">" + edmxDok
			soll := model.GrundMismatch
			if k >= 2 || inhalt == "-" && k >= 1 {
				soll = ""
			}
			edmxSoll(t, doc, doc, edmxLauf(t, einmal(doc), edmxMeta("application/xml"), 1<<20), soll)
		}
		for _, inhalt := range []string{"", "p", "p a>b", "xml ?x"} {
			n++
			doc := "<?" + inhalt + strings.Repeat("?", k) + ">" + edmxDok
			soll := model.GrundMismatch
			if k >= 1 {
				soll = ""
			}
			edmxSoll(t, doc, doc, edmxLauf(t, einmal(doc), edmxMeta("application/xml"), 1<<20), soll)
		}
	}
	for _, doc := range []string{"<!-- a -->b -->" + edmxDok, "<?p ?>x?>" + edmxDok} {
		n++
		edmxSoll(t, doc, doc, edmxLauf(t, einmal(doc), edmxMeta("application/xml"), 1<<20), model.GrundMismatch)
	}
	if n != 58 {
		t.Errorf("Menge %d, erwartet 58", n)
	}
}
