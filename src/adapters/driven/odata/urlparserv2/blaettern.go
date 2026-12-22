package urlparserv2

import (
	"strings"
	"unicode/utf8"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// Die Grenzen der Optionen des Blätterns (SPEC-177 Nr. 1); jede Zahl ist erlaubt, die nächste der Verstoß.
const (
	maxToken         = 16384
	maxSeitengroesse = 1000
)

// leseBlaettern liest den Wert von `$skiptoken`, `paging` oder `customPageSize` in b (SPEC-177 Nr. 1 a bis c); jeder Verstoß ist
// ein Verstoß der Klasse `ungueltig` am Ort der Option.
func leseBlaettern(idx int, wert, ort string, b *model.Blaettern) error {
	switch idx {
	case optSkipToken:
		if u, ok := pruefeToken(wert); !ok {
			return fehler(u, ort)
		}
		b.Token = wert
	case optPaging:
		m := model.BlaetternModus(wert)
		if m != model.BlaetternOffset && m != model.BlaetternSnapshot && m != model.BlaetternCursor {
			return fehler(model.URLWert, ort)
		}
		b.Modus = m
	case optPageSize:
		g, ok := leseSeitengroesse(wert)
		if !ok {
			return fehler(model.URLWert, ort)
		}
		b.Groesse = g
	}
	return nil
}

// pruefeToken prüft den dekodierten Wert von `$skiptoken`: 1 bis 16384 Zeichen aus `A-Z`, `a-z`, `0-9`, `-`, `_`; er deutet ihn nie
// (SPEC-177 Nr. 1 a). Die Länge in Zeichen geht der Form vor: ein Wert über der Grenze ist `zu_lang`, auch mit einem fremden Zeichen.
func pruefeToken(wert string) (model.URLUrsache, bool) {
	if utf8.RuneCountInString(wert) > maxToken {
		return model.URLZuLang, false
	}
	if wert == "" {
		return model.URLWert, false
	}
	for i := range len(wert) {
		if !tokenZeichen(wert[i]) {
			return model.URLWert, false
		}
	}
	return "", true
}

// tokenZeichen ist das Alphabet von base64url ohne Auffüllung.
func tokenZeichen(c byte) bool {
	return c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-' || c == '_'
}

// leseSeitengroesse liest `customPageSize`: ein bis vier ASCII-Ziffern ohne führende Null, Wert 1 bis 1000 (SPEC-177 Nr. 1 c).
func leseSeitengroesse(wert string) (int, bool) {
	if len(wert) > 4 || !nurZiffern(wert) || wert[0] == '0' {
		return 0, false
	}
	v := 0
	for i := range len(wert) {
		v = v*10 + int(wert[i]-'0')
	}
	return v, v <= maxSeitengroesse
}

// pruefeVertraeglichkeit meldet nach dem Lesen der Option idx die Kompatibilitätsursache `option` am Ort der späteren der beiden
// Optionen (SPEC-177 Nr. 1 e): `paging=snapshot` mit `$top` oder `$skip`, `paging=cursor` mit `$orderby`, `$top` oder `$skip`.
// b.Modus ist erst gesetzt, wenn `paging` gelesen ist; gesehen kennt die Optionen bis einschließlich idx.
func (l *lauf) pruefeVertraeglichkeit(idx int, gesehen [optAnzahl]bool, b *model.Blaettern, ort string) {
	haelt := b.Modus == model.BlaetternSnapshot || b.Modus == model.BlaetternCursor
	cursor := b.Modus == model.BlaetternCursor
	var verstoss bool
	switch idx {
	case optPaging:
		verstoss = haelt && (gesehen[optTop] || gesehen[optSkip]) || cursor && gesehen[optOrderBy]
	case optTop, optSkip:
		verstoss = haelt
	case optOrderBy:
		verstoss = cursor
	}
	if verstoss {
		l.kompat(model.KompatOption, ort)
	}
}

// queryBudget misst die rohe Query nach SPEC-173 Nr. 12. Nur das letzte Segment in Ausgabeform mit aktivem Blättern
// erhält ein Zusatzbudget; der Leser erhält anschließend alle Segmente.
func (p *Parser) queryBudget(roh string) (int, int) {
	if !p.blaettern || len(roh) > maxQuery+1+len("$skiptoken=")+maxToken {
		return len(roh), 0
	}
	trenner := strings.LastIndexByte(roh, '&')
	wert, ok := strings.CutPrefix(roh[trenner+1:], "$skiptoken=")
	if !ok || len(wert) == 0 || len(wert) > maxToken {
		return len(roh), 0
	}
	for i := range len(wert) {
		if !tokenZeichen(wert[i]) {
			return len(roh), 0
		}
	}
	return max(trenner, 0), 1
}
