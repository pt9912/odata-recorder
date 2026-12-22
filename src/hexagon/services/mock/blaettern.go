package mock

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// offsetSeite gilt für einen Aufruf: das Fenster beginnt an position und hat höchstens groesse Entities (SPEC-177 Nr. 4).
type offsetSeite struct {
	position int
	groesse  int
	segmente []string
}

// blaetterOrt nennt den Ort der ersten der aufgeführten Optionen nach erfolgreichem URL-Lesen (SPEC-177 Nr. 4 a und 9).
func blaetterOrt(roh string, namen ...string) string {
	for i, seg := range model.QuerySegmente(roh) {
		name, _ := url.PathUnescape(seg.Name)
		if slices.Contains(namen, name) {
			return "query/" + strconv.Itoa(i+1)
		}
	}
	return "query"
}

func optionBlaettern(ort string) error {
	return mitCode(model.CodeE6006, &model.KompatFehler{Ursache: model.KompatOption, Ort: ort})
}

// ohneToken erhält die rohen Segmente einschließlich leerer Segmente und entfernt allein den dekodierten Tokennamen (SPEC-177 Nr. 2).
func ohneToken(roh string) []string {
	if roh == "" {
		return nil
	}
	segmente := strings.Split(roh, "&")
	return slices.DeleteFunc(segmente, func(seg string) bool {
		name, _, _ := strings.Cut(seg, "=")
		dekodiert, _ := url.PathUnescape(name)
		return dekodiert == "$skiptoken"
	})
}

// offsetToken trägt den Modus, den Service, den Fingerabdruck der rohen übrigen Segmente und die Position (SPEC-177 Nr. 7).
// Ein abschließendes & je Segment unterscheidet beim Hash auch null Segmente von einem leeren Segment. Die Prüfsumme fängt
// versehentlich geänderte Bytes (SPEC-177 Nr. 7 c).
func offsetToken(dienst string, segmente []string, position int) string {
	fingerabdruck := ""
	if len(segmente) > 0 {
		fingerabdruck = strings.Join(segmente, "&") + "&"
	}
	daten := fmt.Appendf(nil, "offset:%q:%x:%d", dienst, sha256.Sum256([]byte(fingerabdruck)), position)
	pruefsumme := sha256.Sum256(daten)
	return base64.RawURLEncoding.EncodeToString(append(daten, pruefsumme[:]...))
}

// tokenPosition nimmt allein die kanonische Ausgabe für die gelesene Position und dieselben Bindungen an (SPEC-177 Nr. 7 c).
func tokenPosition(token, dienst string, segmente []string) (int, bool) {
	daten, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(daten) <= sha256.Size {
		return 0, false
	}
	text := string(daten[:len(daten)-sha256.Size])
	p, err := strconv.ParseUint(text[strings.LastIndexByte(text, ':')+1:], 10, strconv.IntSize-1)
	return int(p), err == nil && token == offsetToken(dienst, segmente, int(p))
}

// leseOffsetSeite prüft Modus und Token vor Coverage und Lesen von Entities (SPEC-177 Nr. 4 a und 7).
func leseOffsetSeite(l lauf) (offsetSeite, error) {
	if l.d.PageSize == 0 {
		return offsetSeite{}, nil
	}
	b := l.u.Blaettern
	if b.Modus != "" && b.Modus != model.BlaetternOffset {
		return offsetSeite{}, optionBlaettern(blaetterOrt(l.rohQuery, "paging"))
	}
	seite := offsetSeite{groesse: l.d.PageSize, segmente: ohneToken(l.rohQuery)}
	if b.Groesse != 0 {
		seite.groesse = b.Groesse
	}
	if b.Token != "" {
		p, ok := tokenPosition(b.Token, l.d.ID, seite.segmente)
		if !ok {
			return offsetSeite{}, mitCode(model.CodeE6005, &model.URLFehler{Ursache: model.URLWert, Ort: blaetterOrt(l.rohQuery, "$skiptoken")})
		}
		seite.position = p
	}
	return seite, nil
}

// schneideSeite schneidet aus dem bereits gefilterten, geordneten und begrenzten Fenster. Anzahl bleibt die Zahl vor dem Fenster.
func (m *Mocker) schneideSeite(l lauf, seite offsetSeite, erg *model.Ergebnis) string {
	anfang := min(seite.position, len(erg.Entities))
	rest := erg.Entities[anfang:]
	if len(rest) <= seite.groesse {
		erg.Entities = rest
		return ""
	}
	erg.Entities = rest[:seite.groesse]
	token := offsetToken(l.d.ID, seite.segmente, anfang+seite.groesse)
	query := strings.Join(append(seite.segmente, "$skiptoken="+token), "&")
	return m.wurzel(l.d) + "/" + l.set + "?" + query
}
