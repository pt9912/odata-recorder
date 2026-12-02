package model

import (
	"errors"
	"io"
	"math"
	"strings"
)

// ErrUnsicher ist die Wurzel jedes Fehlers von RedigiereBody, der einen Body als nicht sicher
// redigierbar meldet (SPEC-118 Nr. 7). Ein Fehler, der mit ErrUngueltig endet, ist ein Fehler
// des Aufrufs und kein Befund über den Body.
var ErrUnsicher = errors.New("model: Body nicht sicher redigierbar")

// UnsicherGrund nennt, warum ein Body nicht sicher redigiert werden kann (SPEC-118 Nr. 7).
type UnsicherGrund string

// Die Gründe aus SPEC-118 Nr. 7.
const (
	GrundTyp            UnsicherGrund = "typ"
	GrundMismatch       UnsicherGrund = "mismatch"
	GrundSyntax         UnsicherGrund = "syntax"
	GrundUTF8           UnsicherGrund = "utf8"
	GrundTiefe          UnsicherGrund = "tiefe"
	GrundNichtstring    UnsicherGrund = "nichtstring"
	GrundZuGross        UnsicherGrund = "zu_gross"
	GrundUnvollstaendig UnsicherGrund = "unvollstaendig"
	GrundEingabe        UnsicherGrund = "eingabe"
	GrundAusgabe        UnsicherGrund = "ausgabe"
	GrundCharset        UnsicherGrund = "charset"
)

// UnsicherFehler ist der Fehler von RedigiereBody bei Status unsafe: ODR-E2401 mit Grund. Sein
// Text nennt den Grund und kein Byte der Eingabe; die Ursache eines Fehlers von src oder dst
// bleibt über errors.Is erreichbar.
type UnsicherFehler struct {
	Grund   UnsicherGrund
	ursache error
}

func unsicher(g UnsicherGrund, ursache error) *UnsicherFehler {
	return &UnsicherFehler{Grund: g, ursache: ursache}
}

// Error nennt den Code und den Grund.
func (e *UnsicherFehler) Error() string {
	return "ODR-E2401: Body nicht sicher redigierbar: " + string(e.Grund)
}

// Code liefert ODR-E2401 (SPEC-017).
func (*UnsicherFehler) Code() Code { return CodeE2401 }

// Unwrap macht ErrUnsicher und die Ursache eines Fehlers von src oder dst erreichbar.
func (e *UnsicherFehler) Unwrap() []error {
	if e.ursache == nil {
		return []error{ErrUnsicher}
	}
	return []error{ErrUnsicher, e.ursache}
}

// BodyEingang beschreibt den Body, den RedigiereBody liest (SPEC-118): ContentType sind alle
// Werte des Headers Content-Type, Metadata ist wahr genau für die Antwort auf `$metadata`.
// Zaehlung, Wert und Name sind die Ziele des Typs Text (TextZiel); höchstens eines der Ziele
// Metadata, Zaehlung, Wert ist wahr, Wert verlangt einen Namen und Name verlangt Wert.
// Pfad ist der OData-Pfad nach dem Service-Root mit seinen Escapes und ohne Query, in beiden
// Richtungen; ein leerer Pfad heißt: keine Regel aus dem Pfad (Nr. 3 `$batch`, Nr. 12).
type BodyEingang struct {
	ContentType []string
	Metadata    bool
	Zaehlung    bool
	Wert        bool
	Name        string
	Pfad        string
}

// Gueltig prüft die Kombination der Ziele (SPEC-118 Nr. 1).
func (e BodyEingang) Gueltig() bool {
	n := 0
	for _, z := range []bool{e.Metadata, e.Zaehlung, e.Wert} {
		if z {
			n++
		}
	}
	return n <= 1 && e.Wert == (e.Name != "")
}

// BodyRegeln sind die wirksamen Pfadmuster, die Query-Parameter der URL-Regel in Strings und im
// Text eines `$value` (SPEC-118 Nr. 13; leer: allein die Benutzerangabe entfällt) und die Grenze
// MAX_CAPTURE_BODY (SPEC-118).
type BodyRegeln struct {
	Pfade     []JSONPfad
	Parameter []string
	MaxBytes  int64
}

// Größe der festen Puffer je Richtung (SPEC-118 Nr. 6): sie hängen nicht vom Strom ab. Der
// Eingabepuffer ist bodyEinPuffer groß und jeder Read bietet höchstens so viel an; der
// Ausgabepuffer wird geleert, sobald er bodyAusSchwelle erreicht, und jeder Write an dst ist
// höchstens bodyAusSchwelle + bodyAusReserve lang. TestBodyPuffer hält beide Größen für JSON.
const (
	bodyEinPuffer   = 32 << 10
	bodyAusSchwelle = 32 << 10
	// bodyAusReserve ist der Spielraum über der Schwelle für das, was ein Eingabebyte nach ihr
	// anhängt (der Marker samt Anführungszeichen); der Ausgabepuffer wird erst nach dem Byte
	// geleert, das die Schwelle erreicht. Den Abschnitt, den der URL-Leser auf einmal freigibt,
	// leert block dazwischen.
	bodyAusReserve = len(Marker) + 2
)

// RedigiereBody liest einen Body aus src, schreibt den redigierten Body nach dst und liefert
// den Status der Redaction (SPEC-118). Jeder Verstoß ist unsafe mit einem *UnsicherFehler; der
// Aufrufer verwirft dann dst (Nr. 9).
func RedigiereBody(dst io.Writer, src io.Reader, ein BodyEingang, regeln BodyRegeln) (RedactionStatus, error) {
	if err := pruefeBodyArgumente(dst, src, ein, regeln); err != nil {
		return "", err
	}
	l := &bodyLauf{
		src:    src,
		max:    regeln.MaxBytes,
		aus:    &bodyAusgabe{dst: dst, puffer: make([]byte, 0, bodyAusSchwelle+bodyAusReserve)},
		puffer: make([]byte, bodyEinPuffer),
	}
	return l.lauf(ein, regeln)
}

func pruefeBodyArgumente(dst io.Writer, src io.Reader, ein BodyEingang, regeln BodyRegeln) error {
	switch {
	case !ein.Gueltig():
		return ungueltig("Ziele des Bodys widersprechen sich")
	case regeln.MaxBytes < 1:
		return ungueltig("MaxBytes ist kleiner als 1")
	case dst == nil || src == nil:
		return ungueltig("dst oder src fehlt")
	}
	for _, p := range regeln.Pfade {
		if p == (JSONPfad{}) {
			return ungueltig("Pfadmuster ist der Nullwert")
		}
	}
	return nil
}

// bodyVerarbeiter ist der Zustandsautomat über den Bytes eines Bodys.
type bodyVerarbeiter interface {
	schreibe(p []byte) *UnsicherFehler
	ende() *UnsicherFehler
	status() RedactionStatus
}

// bodyAusgabe puffert die Ausgabe und schreibt sie in dst; nach einem Fehler von dst schreibt sie
// nichts mehr und meldet ihn jedes Mal (SPEC-118 Nr. 7).
type bodyAusgabe struct {
	dst    io.Writer
	puffer []byte
	fehler error
}

func (a *bodyAusgabe) byte(c byte)   { a.puffer = append(a.puffer, c) }
func (a *bodyAusgabe) text(s string) { a.puffer = append(a.puffer, s...) }
func (a *bodyAusgabe) voll() bool    { return len(a.puffer) >= bodyAusSchwelle }

// block hängt p an und leert den Puffer, sooft er die Schwelle erreicht.
func (a *bodyAusgabe) block(p []byte) {
	for _, c := range p {
		a.byte(c)
		if a.voll() && a.leere() != nil {
			return
		}
	}
}

// leere schreibt den Puffer nach dst; ein kurzes Schreiben ohne Fehler ist io.ErrShortWrite.
func (a *bodyAusgabe) leere() error {
	if a.fehler != nil || len(a.puffer) == 0 {
		return a.fehler
	}
	n, err := a.dst.Write(a.puffer)
	if err == nil && n < len(a.puffer) {
		err = io.ErrShortWrite
	}
	a.puffer = a.puffer[:0]
	a.fehler = err
	return err
}

// schreibeVoll leert den Puffer, wenn er die Schwelle erreicht hat, und meldet einen Fehler von dst,
// auch einen aus block.
func (a *bodyAusgabe) schreibeVoll() *UnsicherFehler {
	if a.fehler == nil && !a.voll() {
		return nil
	}
	if err := a.leere(); err != nil {
		return unsicher(GrundAusgabe, err)
	}
	return nil
}

type bodyLauf struct {
	src     io.Reader
	max     int64
	gelesen int64
	aus     *bodyAusgabe
	puffer  []byte
	v       bodyVerarbeiter
}

// leseDaten liest bis zu einem Read mit Daten oder Fehler; leere Reads ändern nichts. Es liest
// nie über MaxBytes + 1 Bytes hinaus (bei MaxBytes = math.MaxInt64 nie über diesen Wert).
func (l *bodyLauf) leseDaten() (int, error) {
	for {
		p := l.puffer
		rest := l.max - l.gelesen
		if rest < math.MaxInt64 {
			rest++
		}
		if int64(len(p)) > rest {
			p = p[:rest]
		}
		n, err := l.src.Read(p)
		l.gelesen += int64(n)
		if n > 0 || err != nil {
			return n, err
		}
	}
}

func (l *bodyLauf) lauf(ein BodyEingang, regeln BodyRegeln) (RedactionStatus, error) {
	n, rerr := l.leseDaten()
	if n == 0 {
		if rerr == io.EOF {
			return RedactionNone, nil
		}
		return RedactionUnsafe, unsicher(GrundEingabe, rerr)
	}
	if f := l.waehleVerarbeiter(ein, regeln); f != nil {
		return RedactionUnsafe, f
	}
	var verarbeitet int64
	for {
		chunk := l.puffer[:n]
		zuGross := verarbeitet+int64(n) > l.max
		if zuGross {
			chunk = chunk[:l.max-verarbeitet]
		}
		verarbeitet += int64(len(chunk))
		if f := l.v.schreibe(chunk); f != nil {
			return l.scheitere(f)
		}
		if zuGross {
			return l.scheitere(unsicher(GrundZuGross, nil))
		}
		if err := l.aus.leere(); err != nil {
			return RedactionUnsafe, unsicher(GrundAusgabe, err)
		}
		switch {
		case rerr == io.EOF:
			return l.beende()
		case rerr != nil:
			return l.scheitere(unsicher(GrundEingabe, rerr))
		}
		n, rerr = l.leseDaten()
	}
}

func (l *bodyLauf) beende() (RedactionStatus, error) {
	if f := l.v.ende(); f != nil {
		return l.scheitere(f)
	}
	if err := l.aus.leere(); err != nil {
		return RedactionUnsafe, unsicher(GrundAusgabe, err)
	}
	return l.v.status(), nil
}

// scheitere gibt den bis zum Verstoß redigierten Teil an dst, außer dst selbst ist der Verstoß.
// Das Präfix ist kein Body (SPEC-118 Nr. 9).
func (l *bodyLauf) scheitere(f *UnsicherFehler) (RedactionStatus, error) {
	if f.Grund != GrundAusgabe {
		_ = l.aus.leere()
	}
	return RedactionUnsafe, f
}

// waehleVerarbeiter wählt nach dem Typ (SPEC-118 Nr. 3) den Automaten; auf einem Geheimnis-Pfad
// (Nr. 12) ersetzt der JSON-Redaktor jeden Wert-String und der Text eines `$value` seinen Inhalt.
// Was nicht ganz ersetzt wird, folgt in beiden der URL-Regel (Nr. 13).
func (l *bodyLauf) waehleVerarbeiter(ein BodyEingang, regeln BodyRegeln) *UnsicherFehler {
	pfade := regeln.Pfade
	geheim := geheimnisPfad(ein.Pfad, pfade)
	switch klassifiziereBody(ein) {
	case bodyJSON:
		l.v = neuerJSONRedaktor(pfade, geheim, neueURLRegel(regeln.Parameter), l.aus)
	case bodyEDMX:
		l.v = &edmxPruefer{aus: l.aus}
	case bodyText:
		if !zeichensatzErlaubt(ein.ContentType[0]) {
			return unsicher(GrundCharset, nil)
		}
		if ein.Zaehlung {
			l.v = &zaehlungPruefer{aus: l.aus}
		} else {
			w := neuerWertRedaktor(ein.Name, pfade, neueURLRegel(regeln.Parameter), l.aus)
			w.trifft = w.trifft || geheim
			l.v = w
		}
	default:
		return unsicher(GrundTyp, nil)
	}
	return nil
}

type bodyTyp uint8

const (
	bodyUnbekannt bodyTyp = iota
	bodyJSON
	bodyEDMX
	bodyText
)

// klassifiziereBody liest genau einen Content-Type: den Media-Type bis zum ersten `;`, ohne
// Leerzeichen und Tabulatoren am Rand und ohne Beachtung der ASCII-Schreibweise. JSON auf einem
// Pfad mit einem Teil `$batch` ist unbekannt (SPEC-118 Nr. 3 und 14).
func klassifiziereBody(ein BodyEingang) bodyTyp {
	if len(ein.ContentType) != 1 {
		return bodyUnbekannt
	}
	mt := medienTyp(ein.ContentType[0])
	const anwendung, json = "application/", "+json"
	switch {
	case mt == "application/json",
		strings.HasPrefix(mt, anwendung) && strings.HasSuffix(mt, json) && len(mt) > len(anwendung)+len(json):
		if batchPfad(ein.Pfad) {
			return bodyUnbekannt
		}
		return bodyJSON
	case ein.Metadata && XMLTyp(ein.ContentType[0]):
		return bodyEDMX
	case textTyp(mt) && (ein.Zaehlung || ein.Wert):
		return bodyText
	}
	return bodyUnbekannt
}

func istLeerraum(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' }

// edmxGrenze ist das letzte Byte des Stroms, das das Entscheidungsbyte sein kann, das BOM
// mitgezählt (SPEC-118 Nr. 3 c); so viele Bytes hält edmxPruefer höchstens (Nr. 6).
const edmxGrenze = 16384

// edmxPruefer reicht EDMX byte-gleich durch, wenn die Wurzel `Edmx` oder `<p>:Edmx` heißt
// (SPEC-118 Nr. 3 a bis d). Vorlauf und Name hält er, bis das Entscheidungsbyte das Urteil
// bringt; vor ihm geht nichts an die Ausgabe. Nach dem Entscheidungsbyte prüft er nichts mehr.
type edmxPruefer struct {
	aus      *bodyAusgabe
	z        edmxZustand
	gehalten []byte
	name     int // Stelle in gehalten, an der der Name der Wurzel beginnt
}

type edmxZustand uint8

const (
	edmxStart          edmxZustand = iota // erstes Byte des Stroms
	edmxBom1                              // nach 0xEF als erstem Byte
	edmxBom2                              // nach 0xEF 0xBB
	edmxVor                               // zwischen den Bausteinen des Vorlaufs
	edmxTag                               // nach `<`
	edmxAusruf                            // nach `<!`
	edmxAusruf1                           // nach `<!-`
	edmxKommentar                         // im Kommentar
	edmxKommentar1                        // im Kommentar nach einem `-`
	edmxKommentar2                        // im Kommentar nach `--`
	edmxAnweisung                         // in der Verarbeitungsanweisung
	edmxAnweisungFrage                    // in der Verarbeitungsanweisung nach `?`
	edmxName                              // im Namen der Wurzel
	edmxFrei                              // nach dem Entscheidungsbyte
)

func (e *edmxPruefer) schreibe(p []byte) *UnsicherFehler {
	for i, c := range p {
		if e.z == edmxFrei {
			e.aus.block(p[i:])
			break
		}
		if len(e.gehalten) == edmxGrenze {
			return unsicher(GrundMismatch, nil)
		}
		e.gehalten = append(e.gehalten, c)
		if !e.schritt(c) {
			return unsicher(GrundMismatch, nil)
		}
		if e.z == edmxFrei {
			e.aus.block(e.gehalten)
			e.gehalten = nil
		}
	}
	return e.aus.schreibeVoll()
}

// schritt führt den Automaten des Vorlaufs und des Namens um ein Byte weiter; false ist ein
// Verstoß, auch ein ungültiger Name am Entscheidungsbyte.
func (e *edmxPruefer) schritt(c byte) bool {
	switch e.z {
	case edmxStart:
		if c == 0xEF {
			e.z = edmxBom1
			return true
		}
		return e.vorlauf(c)
	case edmxBom1:
		e.z = edmxBom2
		return c == 0xBB
	case edmxBom2:
		e.z = edmxVor
		return c == 0xBF
	case edmxVor:
		return e.vorlauf(c)
	case edmxTag:
		switch c {
		case '?':
			e.z = edmxAnweisung
		case '!':
			e.z = edmxAusruf
		default:
			e.z, e.name = edmxName, len(e.gehalten)-1
			return e.imNamen(c)
		}
		return true
	case edmxAusruf:
		e.z = edmxAusruf1
		return c == '-'
	case edmxAusruf1:
		e.z = edmxKommentar
		return c == '-'
	case edmxKommentar, edmxKommentar1, edmxKommentar2:
		e.z = kommentarFolge(e.z, c)
		return true
	case edmxAnweisung, edmxAnweisungFrage:
		e.z = anweisungFolge(e.z, c)
		return true
	case edmxName:
		return e.imNamen(c)
	}
	return false
}

// vorlauf liest ein Byte zwischen den Bausteinen: Leerraum oder `<`; jedes andere ist ein Verstoß.
func (e *edmxPruefer) vorlauf(c byte) bool {
	e.z = edmxVor
	if c == '<' {
		e.z = edmxTag
		return true
	}
	return istLeerraum(c)
}

// kommentarFolge endet den Kommentar am ersten `-->` hinter `<!--`.
func kommentarFolge(z edmxZustand, c byte) edmxZustand {
	switch {
	case c == '-' && z == edmxKommentar:
		return edmxKommentar1
	case c == '-':
		return edmxKommentar2
	case c == '>' && z == edmxKommentar2:
		return edmxVor
	}
	return edmxKommentar
}

// anweisungFolge endet die Verarbeitungsanweisung am ersten `?>` hinter `<?`.
func anweisungFolge(z edmxZustand, c byte) edmxZustand {
	switch {
	case c == '?':
		return edmxAnweisungFrage
	case c == '>' && z == edmxAnweisungFrage:
		return edmxVor
	}
	return edmxAnweisung
}

// imNamen liest ein Byte des Namens; am Entscheidungsbyte fällt das Urteil über den Namen.
func (e *edmxPruefer) imNamen(c byte) bool {
	switch c {
	case ' ', '\t', '\n', '\r', '/', '>':
		e.z = edmxFrei
		return edmxWurzel(e.gehalten[e.name : len(e.gehalten)-1])
	}
	return true
}

// edmxWurzel meldet, ob der Name `Edmx` oder `<p>:Edmx` ist, byte-gleich; <p> besteht aus
// ASCII-Buchstaben, Ziffern, `_`, `-`, `.` und Bytes ab 0x80 und beginnt nicht mit einer Ziffer,
// `-` oder `.` (SPEC-118 Nr. 3 b).
func edmxWurzel(name []byte) bool {
	p, mitPraefix := strings.CutSuffix(string(name), ":Edmx")
	if !mitPraefix {
		return string(name) == "Edmx"
	}
	if p == "" || p[0] >= '0' && p[0] <= '9' || p[0] == '-' || p[0] == '.' {
		return false
	}
	for i := 0; i < len(p); i++ {
		if c := p[i]; !buchstabeOderZiffer(c) && c != '_' && c != '-' && c != '.' && c < 0x80 {
			return false
		}
	}
	return true
}

func (e *edmxPruefer) ende() *UnsicherFehler {
	if e.z != edmxFrei {
		return unsicher(GrundMismatch, nil)
	}
	return nil
}

func (*edmxPruefer) status() RedactionStatus { return RedactionNone }
