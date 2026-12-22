package jsoncodecv2

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// Die Millisekunden seit 1970-01-01T00:00:00Z, zwischen denen ein Zeitpunkt liegen darf: 0001-01-01T00:00:00.000Z bis
// 9999-12-31T23:59:59.999Z (SPEC-172 Nr. 4).
const (
	zeitMin = -62135596800000
	zeitMax = 253402300799999
)

// zeitpunktText ist die kanonische Schreibweise des Zeitpunkts in UTC zu einem Text der Form `/Date(<ms>)/` (SPEC-172 Nr. 4):
// `JJJJ-MM-TTThh:mm:ss`, bei Millisekunden ungleich null mit dem Bruchteil ohne Nullen am Ende, und `Z`. Die Zahl ist dezimal,
// `-` steht bei negativem Wert, eine führende Null außer `0` allein, `-0`, `+` und jeder Zusatz sind keine Zahl.
func zeitpunktText(text string) (string, bool) {
	ganz, ok := sapDatumInhalt(text)
	if !ok {
		return "", false
	}
	ms, ok := millisWert(ganz)
	if !ok {
		return "", false
	}
	out := time.UnixMilli(ms).UTC().Format("2006-01-02T15:04:05")
	if bruch := ((ms % 1000) + 1000) % 1000; bruch != 0 {
		out += "." + strings.TrimRight(fmt.Sprintf("%03d", bruch), "0")
	}
	return out + "Z", true
}

func sapDatumInhalt(text string) (string, bool) {
	rest, ok := strings.CutPrefix(text, "/Date(")
	if !ok {
		return "", false
	}
	return strings.CutSuffix(rest, ")/")
}

func millisWert(ganz string) (int64, bool) {
	negativ := strings.HasPrefix(ganz, "-")
	ziffern := strings.TrimPrefix(ganz, "-")
	if ziffern == "" || (ziffern[0] == '0' && (len(ziffern) > 1 || negativ)) {
		return 0, false
	}
	for i := range len(ziffern) {
		if !ziffer(ziffern[i]) {
			return 0, false
		}
	}
	ms, err := strconv.ParseInt(ganz, 10, 64)
	return ms, err == nil && ms >= zeitMin && ms <= zeitMax
}

// zeitwertMitVersatz liest die beiden Datenformen von SPEC-172 Nr. 9 a. In der SAP-Form steht der Versatz
// neben dem bereits in UTC ausgedrückten Zeitpunkt.
func zeitwertMitVersatz(text string) (model.Wert, bool) {
	ganz, ok := sapDatumInhalt(text)
	if !ok {
		return model.LeseZeitwertISO(text, false)
	}
	zone := ""
	if ganz != "" {
		if i := strings.IndexAny(ganz[1:], "+-"); i >= 0 {
			ganz, zone = ganz[:i+1], ganz[i+1:]
		}
	}
	ms, ok := millisWert(ganz)
	if !ok {
		return model.Wert{}, false
	}
	return model.ZeitwertAusMillisekunden(ms, zone)
}
