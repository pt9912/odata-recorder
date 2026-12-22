package baselineimport

import (
	"net/url"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

const optionExpand = "$expand"

// linkQuellenurteil trennt Expand-Antworten bei aktiver Linkspur an der
// Query-Prüfung aus der gewöhnlichen Sicht (SPEC-127 Nr. 19 a/i).
func linkQuellenurteil(e model.Exchange, m model.ServiceModel, aktiv bool) urteil {
	u := klassifiziere(e, &m)
	if !aktiv {
		return u
	}
	switch u.grund {
	case "", grundKeinJSON, grundOhneKontext, grundOhneSchluessel:
		if u.spur != spurMetadaten && slices.ContainsFunc(optionen(e.RawQuery), func(o option) bool { return o.name == optionExpand }) {
			u.grund = grundQuery
		}
	}
	return u
}

type linkauswahl struct {
	set   string
	namen []string
	folge bool
}

// linkkandidat wendet die gewöhnlichen Collection-Kriterien und die eigene
// Query-Regel der Linkspur an (SPEC-127 Nr. 19 b).
func linkkandidat(e model.Exchange, m model.ServiceModel) linkauswahl {
	u := klassifiziere(e, &m)
	if u.grund != "" || u.spur != spurCollection || e.KeyRedacted {
		return linkauswahl{}
	}
	namen, folge := linkquery(e.RawQuery)
	return linkauswahl{set: u.set, namen: namen, folge: folge}
}

// linkquery behält die Reihenfolge der einfachen, eindeutigen Expand-Namen.
// Die erlaubten Nebenoptionen tragen keine Navigationsnamen.
func linkquery(raw string) ([]string, bool) {
	var namen []string
	var folge bool
	for _, s := range model.QuerySegmente(raw) {
		name, ok := strengDekodiere(s.Name)
		wert, wertOK := strengDekodiere(s.Wert)
		if !ok || !wertOK {
			return nil, false
		}
		switch name {
		case optionExpand:
			if namen != nil || strings.Count(wert, ",") >= 32 {
				return nil, false
			}
			namen = strings.Split(wert, ",")
			for i, n := range namen {
				if !einfacherLinkname(n) || slices.Contains(namen[:i], n) {
					return nil, false
				}
			}
		case "$skiptoken":
			folge = true
		case "$format", "$orderby":
		default:
			return nil, false
		}
	}
	return namen, folge
}

func strengDekodiere(text string) (string, bool) {
	s, err := url.PathUnescape(text)
	return s, err == nil && utf8.ValidString(s) && strings.IndexByte(s, 0) < 0
}

func einfacherLinkname(name string) bool {
	for i, r := range name {
		if r != '_' && !unicode.IsLetter(r) && (i == 0 || !unicode.IsDigit(r)) {
			return false
		}
	}
	n := utf8.RuneCountInString(name)
	return n >= 1 && n <= 128
}

func gleicheExpandMenge(a, b []string) bool {
	return len(a) == len(b) && !slices.ContainsFunc(a, func(n string) bool { return !slices.Contains(b, n) })
}
