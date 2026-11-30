package model

// Die URL-Regel (SPEC-115 Nr. 8) als Byte-Leser: er liest einen Text in einem Durchlauf, ohne ihn als URL zu parsen, und hält
// höchstens den Namen bis zur Grenze und den Abschnitt der Autorität seit ihrem Beginn bzw. dem letzten `@`; die Bytes eines
// ersetzten Werts hält er nicht. Namen und Werte erkennt er an den Eingabebytes, auch an denen, die als Benutzerangabe entfallen.

// urlAbschnittGrenze ist die Grenze eines Abschnitts der Autorität ohne `@` außerhalb ersetzter Werte (SPEC-115 Nr. 8 d).
const urlAbschnittGrenze = 4096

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

// trifft vergleicht einen Namen, wie er im Text steht, wie den Schlüssel der Query (SPEC-115 Nr. 4).
func (r urlRegel) trifft(name []byte) bool {
	if len(name) > r.nameGrenze {
		return false
	}
	s := string(name)
	if d, ok := dekodiereProzent(s); ok {
		s = d
	}
	return r.parameter[asciiKlein(s)]
}

// redigiere wendet die Regel auf einen Text an und meldet, ob sie ihn änderte (SPEC-115 Nr. 8 e).
func (r urlRegel) redigiere(text string, eingebettet bool) (string, bool) {
	l := &urlLeser{regel: r, eingebettet: eingebettet, aus: make([]byte, 0, len(text))}
	for i := 0; i < len(text); i++ {
		l.lies(text[i])
	}
	l.ende()
	return string(l.aus), l.geaendert
}

// urlLeser liest einen Text Byte für Byte; aus nimmt das Ergebnis auf, soweit es feststeht, und geaendert sagt nach ende,
// ob ein Wert, der nicht schon der Marker war, ersetzt wurde oder eine Benutzerangabe entfiel.
type urlLeser struct {
	regel       urlRegel
	eingebettet bool
	aus         []byte
	// letztes ist das letzte Byte in aus; ein `/` dahinter beginnt eine Autorität (SPEC-115 Nr. 8 b).
	letztes byte

	// name sammelt den offenen Namen, höchstens ein Byte über die Grenze der Regel.
	name      []byte
	nameOffen bool

	// imWert: die Bytes gehören zu einem ersetzten Wert; wertLaenge und wertAbweichung sagen, ob er schon der Marker war.
	imWert         bool
	wertLaenge     int
	wertAbweichung bool

	// inAutoritaet: zurueck hält den Abschnitt seit Beginn der Autorität bzw. ihrem letzten `@`, gezaehlt dessen Bytes
	// außerhalb ersetzter Werte; marke: das letzte `@` lag in einem ersetzten Wert (SPEC-115 Nr. 8 b).
	inAutoritaet bool
	zurueck      []byte
	gezaehlt     int
	marke        bool

	geaendert bool
}

// istURLBegrenzer sind die Zeichen, die im Profil eingebettet zusätzlich Name, Wert und Autorität beenden (SPEC-115 Nr. 8 c).
func istURLBegrenzer(c byte) bool {
	return c <= 0x20 || c == 0x7f || c == '"' || c == '<' || c == '>'
}

func (l *urlLeser) lies(c byte) {
	begrenzer := l.eingebettet && istURLBegrenzer(c)
	if l.imWert && (c == '&' || c == '#' || begrenzer) {
		l.beendeWert()
	}
	// Die Autorität reicht über einen Wert hinweg, der in ihr beginnt: ein `/` oder `?` darin beendet sie nicht (Nr. 8 b).
	if l.inAutoritaet && !l.imWert && (c == '/' || c == '?' || c == '#' || begrenzer) {
		l.beendeAutoritaet()
	}
	if l.imWert {
		l.liesWert(c)
		return
	}
	vorher := l.letztes
	l.gib(c)
	l.liesName(c, begrenzer)
	if c == '/' && vorher == '/' {
		l.inAutoritaet = true
	}
}

// gib schreibt ein Byte außerhalb ersetzter Werte; in der Autorität hält der Leser es zurück, bis ein `@` es verwirft, die
// Autorität endet oder der Abschnitt über die Grenze wächst.
func (l *urlLeser) gib(c byte) {
	if !l.inAutoritaet {
		l.schreibe(c)
		return
	}
	if c == '@' {
		l.verwirf(false)
		return
	}
	l.zurueck = append(l.zurueck, c)
	l.gezaehlt++
	if l.gezaehlt > urlAbschnittGrenze {
		l.beendeAutoritaet()
	}
}

func (l *urlLeser) schreibe(c byte) {
	l.aus = append(l.aus, c)
	l.letztes = c
}

// verwirf lässt den zurückgehaltenen Abschnitt bis zu einem `@` entfallen; imWert merkt den Marker vor, sonst entfällt auch
// ein vorgemerkter.
func (l *urlLeser) verwirf(imWert bool) {
	l.zurueck, l.gezaehlt, l.marke, l.geaendert = l.zurueck[:0], 0, imWert, true
}

// beendeAutoritaet schreibt den vorgemerkten Marker und den zurückgehaltenen Abschnitt.
func (l *urlLeser) beendeAutoritaet() {
	l.inAutoritaet = false
	if l.marke {
		l.schreibeMarker()
	}
	for _, c := range l.zurueck {
		l.schreibe(c)
	}
	l.zurueck, l.gezaehlt, l.marke = l.zurueck[:0], 0, false
}

func (l *urlLeser) schreibeMarker() {
	for i := 0; i < len(Marker); i++ {
		l.schreibe(Marker[i])
	}
}

// liesName führt den Namenszustand auf den Eingabebytes (SPEC-115 Nr. 8 a): `?`, `&` und `#` beginnen einen Namen, `=`
// beendet ihn, ein Begrenzer verwirft ihn.
func (l *urlLeser) liesName(c byte, begrenzer bool) {
	switch {
	case c == '?' || c == '&' || c == '#':
		l.name, l.nameOffen = l.name[:0], true
	case begrenzer:
		l.nameOffen = false
	case !l.nameOffen:
	case c == '=':
		l.nameOffen = false
		if l.regel.trifft(l.name) {
			l.beginneWert()
		}
	case len(l.name) <= l.regel.nameGrenze:
		l.name = append(l.name, c)
	}
}

// beginneWert schreibt an die Stelle des Werts den Marker, in der Autorität zurückgehalten und nicht gezählt.
func (l *urlLeser) beginneWert() {
	l.imWert, l.wertLaenge, l.wertAbweichung = true, 0, false
	if l.inAutoritaet {
		l.zurueck = append(l.zurueck, Marker...)
		return
	}
	l.schreibeMarker()
}

// liesWert liest ein Byte eines ersetzten Werts: er beginnt weder Name noch Autorität, ein `@` in ihm zählt für die
// laufende Autorität.
func (l *urlLeser) liesWert(c byte) {
	if l.wertLaenge >= len(Marker) || c != Marker[l.wertLaenge] {
		l.wertAbweichung = true
	}
	l.wertLaenge = min(l.wertLaenge+1, len(Marker)+1)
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
	l.nameOffen = false
}
