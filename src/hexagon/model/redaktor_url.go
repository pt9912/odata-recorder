package model

// Die URL-Regel (SPEC-115 Nr. 4 und 8) als Leser von Einheiten: er liest einen Text in einem Durchlauf, ohne ihn als URL zu
// parsen. Eine Einheit ist ein Zeichen, wie die Regel es sieht, mit seinen Rohbytes für die Ausgabe: in einem Header ist beides
// dasselbe Byte, im String eines JSON-Bodys ist eine Escape-Folge eine Einheit (SPEC-118 Nr. 13 a). Namen und Werte erkennt er
// am Eingabetext, auch an dem, der als Benutzerangabe entfällt.

import "bytes"

// urlAbschnittGrenze ist die Grenze eines Abschnitts der Autorität ohne `@` in Rohbytes außerhalb ersetzter Werte
// (SPEC-115 Nr. 8 d).
const urlAbschnittGrenze = 4096

// urlAusnahmeLaenge ist die längste Schreibweise eines Schlüssels der Ausnahme (`$search`, jedes Byte als `%XX`); bis zu ihr
// hält der Leser einen Namen auch dann, wenn die Parameter kürzer sind.
const urlAusnahmeLaenge = 3 * len("$search")

// urlFragmentLaenge ist die Länge des längsten Anfangs, ohne den ein Name hinter `#` zusätzlich verglichen wird (`!/`); um so
// viel hält der Leser einen Namen über die Grenze hinaus, damit sie für den Rest dahinter gilt (SPEC-115 Nr. 8 a und d).
const urlFragmentLaenge = len("!/")

// urlProfil liefert für einen URL-Header (SPEC-115 Nr. 3), ob sein Profil eingebettet ist (Nr. 8 c); ok ist falsch für jeden
// anderen Header.
func urlProfil(name string) (eingebettet, ok bool) {
	switch asciiKlein(name) {
	case "link", "refresh":
		return true, true
	case "location", "content-location", "odata-entityid", "odata-location", "referer", "x-original-url":
		return false, true
	}
	return false, false
}

// urlRegel ist die Regel mit der Menge der Parameter-Namen und der Länge, ab der ein Name nie trifft (SPEC-115 Nr. 8 d).
type urlRegel struct {
	parameter  map[string]bool
	nameGrenze int
}

func neueURLRegel(parameter []string) urlRegel {
	r := urlRegel{parameter: mengeKlein(parameter)}
	for p := range r.parameter {
		r.nameGrenze = max(r.nameGrenze, 3*len(p))
	}
	return r
}

// trifft vergleicht einen Namen, wie er im Text steht, wie den Schlüssel der Query (SPEC-115 Nr. 4). Einen Namen ohne `%`
// setzt es dafür an Ort und Stelle in ASCII-Kleinschreibung und belegt keinen Speicher: der Body trägt viele Namen.
func (r urlRegel) trifft(name []byte) bool {
	if len(name) > r.nameGrenze {
		return false
	}
	if bytes.IndexByte(name, '%') >= 0 {
		return r.parameter[vergleichsName(string(name))]
	}
	for i, c := range name {
		if c >= 'A' && c <= 'Z' {
			name[i] = c + ('a' - 'A')
		}
	}
	return r.parameter[string(name)]
}

// trifftFragment ist der zusätzliche Vergleich eines Namens, den ein `#` beginnt: ohne ein `!` und danach ohne ein `/` am
// Anfang. Ein leerer Rest und ein Rest, der dann noch mit `/` beginnt, treffen nie (SPEC-115 Nr. 8 a).
func (r urlRegel) trifftFragment(name []byte) bool {
	rest := name
	if len(rest) > 0 && rest[0] == '!' {
		rest = rest[1:]
	}
	if len(rest) > 0 && rest[0] == '/' {
		rest = rest[1:]
	}
	return len(rest) > 0 && rest[0] != '/' && r.trifft(rest)
}

// redigiere wendet die Regel auf einen Text an und meldet, ob sie ihn änderte (SPEC-115 Nr. 8 e).
func (r urlRegel) redigiere(text string, eingebettet bool) (string, bool) {
	l := &urlLeser{regel: r, eingebettet: eingebettet, aus: make([]byte, 0, len(text))}
	for i := 0; i < len(text); i++ {
		l.liesByte(text[i])
	}
	l.ende()
	return string(l.aus), l.geaendert
}

// urlLeser liest einen Text Einheit für Einheit; aus nimmt das Ergebnis auf, soweit es feststeht, und geaendert sagt nach ende,
// ob ein Wert, der nicht schon der Marker war, ersetzt wurde oder eine Benutzerangabe entfiel.
type urlLeser struct {
	regel       urlRegel
	eingebettet bool
	aus         []byte
	// letztes ist das Zeichen der letzten Einheit in aus; ein `/` dahinter beginnt eine Autorität (SPEC-115 Nr. 8 b).
	letztes byte

	// name sammelt den Namen hinter `?`, `&` oder `#`, teil den zusätzlichen hinter `;` (SPEC-115 Nr. 4); ein Name über der
	// Grenze trifft nie. nameAusnahme: der offene Name steht hinter `&` oder hinter dem ersten `?` und kann die Ausnahme setzen.
	// nameFragment: der offene Name steht hinter `#` und wird zusätzlich nach Nr. 8 a verglichen.
	name         []byte
	nameOffen    bool
	nameAusnahme bool
	nameFragment bool
	teil         []byte
	teilOffen    bool

	// frage und start: seit dem Textanfang oder dem letzten Begrenzer stand ein `?` bzw. ein `?` oder `#`, auch eines in einem
	// ersetzten Wert; ohne start beginnt kein `;` einen Namen. ausnahme: der Schlüssel war `$filter`, `$search` oder `$apply`,
	// und bis zu ihrem Ende beginnt kein `;` einen Namen.
	frage, start, ausnahme bool

	// imWert: die Einheiten gehören zu einem ersetzten Wert; wertLaenge und wertAbweichung sagen, ob seine Rohbytes schon der
	// Marker waren.
	imWert         bool
	wertLaenge     int
	wertAbweichung bool

	// inAutoritaet: zurueck hält die Rohbytes seit Beginn der Autorität bzw. ihrem letzten `@`, zurueckLetztes das Zeichen ihrer
	// letzten Einheit, gezaehlt die Zahl der Rohbytes außerhalb ersetzter Werte; marke: das letzte `@` lag in einem ersetzten
	// Wert (SPEC-115 Nr. 8 b).
	inAutoritaet   bool
	zurueck        []byte
	zurueckLetztes byte
	gezaehlt       int
	marke          bool

	geaendert bool
	einzel    [1]byte
}

// reset beginnt einen neuen Text mit derselben Regel und denselben Puffern.
func (l *urlLeser) reset() {
	*l = urlLeser{regel: l.regel, eingebettet: l.eingebettet, aus: l.aus[:0], name: l.name[:0], teil: l.teil[:0], zurueck: l.zurueck[:0]}
}

// haelt sagt, ob die Rohbytes der nächsten Einheit erst mit ihr feststehen: in einem ersetzten Wert und in der Autorität.
func (l *urlLeser) haelt() bool { return l.imWert || l.inAutoritaet }

// istURLBegrenzer sind die Zeichen, die im Profil eingebettet zusätzlich Name, Wert und Autorität beenden (SPEC-115 Nr. 8 c).
func istURLBegrenzer(c byte) bool {
	return c <= 0x20 || c == 0x7f || c == '"' || c == '<' || c == '>'
}

// liesByte liest ein Byte als Einheit.
func (l *urlLeser) liesByte(c byte) {
	l.einzel[0] = c
	l.lies(l.einzel[:], l.einzel[:])
}

// lies liest eine Einheit: zeichen sind ihre dekodierten Bytes (mindestens eines; ein Zeichen jenseits von ASCII ist für die
// Regel kein besonderes), roh ihre Rohbytes. roh ist leer, wenn der Aufrufer sie schon geschrieben hat; das darf er nur,
// solange haelt falsch ist.
func (l *urlLeser) lies(zeichen, roh []byte) {
	c := zeichen[0]
	begrenzer := l.eingebettet && istURLBegrenzer(c)
	if l.imWert && (c == '&' || c == '#' || begrenzer) {
		l.beendeWert()
	}
	// Die Autorität reicht über einen Wert hinweg, der in ihr beginnt: ein `/` oder `?` darin beendet sie nicht (Nr. 8 b).
	if l.inAutoritaet && !l.imWert && (c == '/' || c == '?' || c == '#' || begrenzer) {
		l.beendeAutoritaet()
	}
	if l.imWert {
		l.liesWert(c, roh)
		return
	}
	vorher := l.letztes
	l.gib(c, roh)
	l.liesName(zeichen, begrenzer)
	if c == '/' && vorher == '/' {
		l.inAutoritaet = true
	}
}

// gib schreibt eine Einheit außerhalb ersetzter Werte; in der Autorität hält der Leser sie zurück, bis ein `@` sie verwirft, die
// Autorität endet oder der Abschnitt über die Grenze wächst.
func (l *urlLeser) gib(c byte, roh []byte) {
	if !l.inAutoritaet {
		l.aus = append(l.aus, roh...)
		l.letztes = c
		return
	}
	if c == '@' {
		l.verwirf(false)
		return
	}
	l.zurueck = append(l.zurueck, roh...)
	l.zurueckLetztes = c
	l.gezaehlt += len(roh)
	if l.gezaehlt > urlAbschnittGrenze {
		l.beendeAutoritaet()
	}
}

// verwirf lässt den zurückgehaltenen Abschnitt bis zu einem `@` entfallen; imWert merkt den Marker vor, sonst entfällt auch
// ein vorgemerkter. Mit der entfallenden Benutzerangabe endet die Ausnahme (SPEC-115 Nr. 4).
func (l *urlLeser) verwirf(imWert bool) {
	l.zurueck, l.gezaehlt, l.marke = l.zurueck[:0], 0, imWert
	l.geaendert, l.ausnahme = true, false
}

// beendeAutoritaet schreibt den vorgemerkten Marker und den zurückgehaltenen Abschnitt.
func (l *urlLeser) beendeAutoritaet() {
	l.inAutoritaet = false
	if l.marke {
		l.schreibeMarker()
	}
	if len(l.zurueck) > 0 {
		l.aus = append(l.aus, l.zurueck...)
		l.letztes = l.zurueckLetztes
	}
	l.zurueck, l.gezaehlt, l.marke = l.zurueck[:0], 0, false
}

func (l *urlLeser) schreibeMarker() {
	l.aus = append(l.aus, Marker...)
	l.letztes = Marker[len(Marker)-1]
}

// liesName führt den Namenszustand auf dem Eingabetext (SPEC-115 Nr. 4 und 8 a): `?`, `&` und `#` beginnen einen Namen, `=`
// beendet ihn, ein Begrenzer verwirft ihn.
func (l *urlLeser) liesName(zeichen []byte, begrenzer bool) {
	switch c := zeichen[0]; {
	case c == '?' || c == '&' || c == '#':
		l.beginneName(c)
	case begrenzer:
		l.nameOffen, l.teilOffen = false, false
		l.frage, l.start, l.ausnahme = false, false, false
	case c == '=':
		l.beendeName()
	default:
		l.sammle(zeichen)
	}
}

// beginneName öffnet den Namen hinter `?`, `&` oder `#`; `&` und `#` beenden die Ausnahme (SPEC-115 Nr. 4).
func (l *urlLeser) beginneName(c byte) {
	l.name, l.nameOffen, l.teilOffen = l.name[:0], true, false
	l.nameAusnahme = c == '&' || c == '?' && !l.frage
	l.nameFragment = c == '#'
	l.frage = l.frage || c == '?'
	l.start = l.start || c != '&'
	l.ausnahme = l.ausnahme && c == '?'
}

// sammle hängt eine Einheit an die offenen Namen; ein `;` gehört zum Namen davor und beginnt zusätzlich einen (SPEC-115 Nr. 4).
func (l *urlLeser) sammle(zeichen []byte) {
	if l.nameOffen && len(l.name) <= max(l.regel.nameGrenze, urlAusnahmeLaenge)+urlFragmentLaenge {
		l.name = append(l.name, zeichen...)
	}
	switch {
	case zeichen[0] == ';':
		l.teil, l.teilOffen = l.teil[:0], l.start && !l.ausnahme
	case l.teilOffen && len(l.teil) <= l.regel.nameGrenze:
		l.teil = append(l.teil, zeichen...)
	}
}

// beendeName vergleicht am `=` beide offenen Namen, den hinter `#` zusätzlich ohne seinen Anfang (SPEC-115 Nr. 8 a); ein
// leerer Name hinter `;` trifft nie (Nr. 4).
func (l *urlLeser) beendeName() {
	treffer := l.nameOffen && (l.regel.trifft(l.name) || l.nameFragment && l.regel.trifftFragment(l.name)) ||
		l.teilOffen && len(l.teil) > 0 && l.regel.trifft(l.teil)
	// Ein Schlüssel der Ausnahme beginnt im Text mit `$` oder `%`.
	l.ausnahme = l.ausnahme || l.nameOffen && l.nameAusnahme && len(l.name) > 0 && (l.name[0] == '$' || l.name[0] == '%') &&
		ausnahmeSchluessel(string(l.name))
	l.nameOffen, l.teilOffen = false, false
	if treffer {
		l.beginneWert()
	}
}

// beginneWert schreibt an die Stelle des Werts den Marker, in der Autorität zurückgehalten und nicht gezählt.
func (l *urlLeser) beginneWert() {
	l.imWert, l.wertLaenge, l.wertAbweichung = true, 0, false
	if l.inAutoritaet {
		l.zurueck = append(l.zurueck, Marker...)
		l.zurueckLetztes = Marker[len(Marker)-1]
		return
	}
	l.schreibeMarker()
}

// liesWert liest eine Einheit eines ersetzten Werts: sie beginnt weder Name noch Autorität; ein `?` zählt für die Ausnahmen
// (SPEC-115 Nr. 4), ein `@` für die laufende Autorität.
func (l *urlLeser) liesWert(c byte, roh []byte) {
	for _, b := range roh {
		if l.wertLaenge >= len(Marker) || b != Marker[l.wertLaenge] {
			l.wertAbweichung = true
		}
		l.wertLaenge = min(l.wertLaenge+1, len(Marker)+1)
	}
	if c == '?' {
		l.frage, l.start = true, true
	}
	if c == '@' && l.inAutoritaet {
		l.verwirf(true)
	}
}

func (l *urlLeser) beendeWert() {
	l.imWert = false
	if l.wertAbweichung || l.wertLaenge != len(Marker) {
		l.geaendert = true
	}
}

// ende schließt den Text ab: er beendet Name, Wert und Autorität.
func (l *urlLeser) ende() {
	if l.imWert {
		l.beendeWert()
	}
	if l.inAutoritaet {
		l.beendeAutoritaet()
	}
	l.nameOffen, l.teilOffen = false, false
}
