package mock

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
)

const maxCursorToken = 16384

// blaetterSeite führt die Seitengröße und genau die Position des aktiven Modus für einen Aufruf (SPEC-177 Nr. 4/5).
type blaetterSeite struct {
	modus    model.BlaetternModus
	position int
	cursor   *model.CursorPosition
	snapshot string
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

// tokenPraefix trägt Modus, Service und Fingerabdruck; ein abschließendes & je Segment unterscheidet null Segmente von einem leeren Segment.
func tokenPraefix(modus model.BlaetternModus, dienst string, segmente []string) []byte {
	return fmt.Appendf(nil, "%s:%q:%x:", modus, dienst, queryFingerabdruck(segmente))
}

func queryFingerabdruck(segmente []string) [32]byte {
	raw := ""
	if len(segmente) > 0 {
		raw = strings.Join(segmente, "&") + "&"
	}
	return sha256.Sum256([]byte(raw))
}

// kodiereToken ergänzt die Prüfsumme über die vollständigen Bindungsdaten (SPEC-177 Nr. 7 c).
func kodiereToken(daten []byte) string {
	pruefsumme := sha256.Sum256(daten)
	return base64.RawURLEncoding.EncodeToString(append(daten, pruefsumme[:]...))
}

func tokenDaten(token string) ([]byte, bool) {
	daten, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(daten) <= sha256.Size {
		return nil, false
	}
	return daten[:len(daten)-sha256.Size], true
}

func offsetToken(dienst string, segmente []string, position int) string {
	return kodiereToken(strconv.AppendInt(tokenPraefix(model.BlaetternOffset, dienst, segmente), int64(position), 10))
}

// tokenPosition nimmt allein die kanonische Ausgabe für die gelesene Position und dieselben Bindungen an (SPEC-177 Nr. 7 c).
func tokenPosition(token, dienst string, segmente []string) (int, bool) {
	daten, ok := tokenDaten(token)
	if !ok {
		return 0, false
	}
	text := string(daten)
	p, err := strconv.ParseUint(text[strings.LastIndexByte(text, ':')+1:], 10, strconv.IntSize-1)
	return int(p), err == nil && token == offsetToken(dienst, segmente, int(p))
}

func cursorToken(dienst string, segmente []string, position *model.CursorPosition) (string, error) {
	daten, err := json.Marshal(position)
	if err != nil {
		return "", model.ErrUngueltig
	}
	return kodiereToken(append(tokenPraefix(model.BlaetternCursor, dienst, segmente), daten...)), nil
}

func cursorTokenPosition(token, dienst string, segmente []string, typ model.EntityType) (*model.CursorPosition, bool) {
	daten, ok := tokenDaten(token)
	if !ok {
		return nil, false
	}
	position, ok := bytes.CutPrefix(daten, tokenPraefix(model.BlaetternCursor, dienst, segmente))
	var p model.CursorPosition
	if !ok || json.Unmarshal(position, &p) != nil || !p.GueltigFuer(typ) {
		return nil, false
	}
	kanonisch, err := cursorToken(dienst, segmente, &p)
	return &p, err == nil && token == kanonisch
}

// leseBlaetterSeite prüft Modus und Token vor Coverage und Lesen von Entities (SPEC-177 Nr. 4 a und 7).
func leseBlaetterSeite(l lauf) (blaetterSeite, error) {
	if l.d.PageSize == 0 {
		return blaetterSeite{}, nil
	}
	b := l.u.Blaettern
	if b.Modus == "" {
		b.Modus = model.BlaetternOffset
	}
	if b.Modus != model.BlaetternOffset && b.Modus != model.BlaetternCursor && (b.Modus != model.BlaetternSnapshot || !l.d.SnapshotBlaettern) {
		return blaetterSeite{}, optionBlaettern(blaetterOrt(l.rohQuery, "paging"))
	}
	seite := blaetterSeite{modus: b.Modus, groesse: l.d.PageSize, segmente: ohneToken(l.rohQuery)}
	if b.Groesse != 0 {
		seite.groesse = b.Groesse
	}
	if b.Token != "" {
		var ok bool
		switch seite.modus {
		case model.BlaetternCursor:
			seite.cursor, ok = cursorTokenPosition(b.Token, l.d.ID, seite.segmente, l.typ)
		case model.BlaetternSnapshot:
			seite.snapshot, seite.position, ok = snapshotTokenPosition(b.Token, l.d.ID, seite.segmente)
		default:
			seite.position, ok = tokenPosition(b.Token, l.d.ID, seite.segmente)
		}
		if !ok {
			return blaetterSeite{}, ungueltigesToken(l)
		}
	}
	return seite, nil
}

func ungueltigesToken(l lauf) error {
	return mitCode(model.CodeE6005, &model.URLFehler{Ursache: model.URLWert, Ort: blaetterOrt(l.rohQuery, "$skiptoken")})
}

// schneideSeite schneidet aus dem bereits gefilterten, geordneten und begrenzten Offset-Fenster. Anzahl bleibt vor dem Fenster.
func (m *Mocker) schneideSeite(l lauf, seite blaetterSeite, erg *model.Ergebnis) string {
	anfang := min(seite.position, len(erg.Entities))
	rest := erg.Entities[anfang:]
	if len(rest) <= seite.groesse {
		erg.Entities = rest
		return ""
	}
	erg.Entities = rest[:seite.groesse]
	return m.folgeLink(l, seite, offsetToken(l.d.ID, seite.segmente, anfang+seite.groesse))
}

// cursorErgebnis führt die Cursor-Auswertung mit der erforderlichen Positionsbildung vor dem Schreiber aus.
func (m *Mocker) cursorErgebnis(l lauf, seite blaetterSeite, entities []model.Entity, opt model.Optionen, beobachtet func(string) bool) (model.Ergebnis, string, error) {
	if !redigiertFrei(entities, opt) {
		return model.Ergebnis{}, "", mitCode(model.CodeE9001, nil)
	}
	erg, folge, err := model.FuehreCursorAus(l.typ, entities, opt, beobachtet, seite.cursor, seite.groesse)
	if err != nil {
		return model.Ergebnis{}, "", abbilden(err, outbound.GegenstandSonstiges)
	}
	erg.Entities = ohneRedigiert(erg.Entities)
	if folge == nil {
		return erg, "", nil
	}
	token, err := cursorToken(l.d.ID, seite.segmente, folge)
	if err != nil {
		return model.Ergebnis{}, "", abbilden(err, outbound.GegenstandSonstiges)
	}
	if len(token) > maxCursorToken {
		return model.Ergebnis{}, "", optionBlaettern(blaetterOrt(l.rohQuery, "paging"))
	}
	return erg, m.folgeLink(l, seite, token), nil
}

func (m *Mocker) folgeLink(l lauf, seite blaetterSeite, token string) string {
	query := strings.Join(append(seite.segmente, "$skiptoken="+token), "&")
	return m.wurzel(l.d) + "/" + l.set + "?" + query
}
