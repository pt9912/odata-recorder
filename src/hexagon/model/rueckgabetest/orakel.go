// Package rueckgabetest trägt das Orakel der Grammatik von Prefer und die erschöpfenden Läufe, die die Tests von
// src/hexagon/model und der Verzeichnisse darunter gemeinsam nutzen (SPEC-122 Nr. 11 d). Der Produktcode importiert es nicht.
package rueckgabetest

import (
	"regexp"
	"strings"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// AlsRunen bildet jedes Byte auf eine Rune gleichen Werts ab.
func AlsRunen(s string) string {
	r := make([]rune, len(s))
	for i := 0; i < len(s); i++ {
		r[i] = rune(s[i])
	}
	return string(r)
}

// OrakelZeilen ist das Orakel über mehrere Kopfzeilen: die erste Zeile mit einem lesbaren Element `return` entscheidet; eine Zeile reicht nie in die nächste.
func OrakelZeilen(zeilen []string) model.Rueckgabe {
	for _, z := range zeilen {
		if r, entschieden := preferOrakelZeile(z); entschieden {
			return r
		}
	}
	return model.RueckgabeKeine
}

// Das Orakel der Grammatik (SPEC-285 Nr. 2, 3) ist ein regulärer Ausdruck je Schritt über der Zeile, in der jedes Byte eine Rune gleichen Werts ist; es
// teilt keinen Code mit dem Leser des Modells.
var (
	preferElement   = regexp.MustCompile(`(?s)((?:[^",]|"(?:\\.|[^"\\])*(?:"|\\?$))*)(?:,|$)`)
	preferReturn    = regexp.MustCompile(`(?s)^(?i:return)(?:[ \t]|=|;|$)`)
	preferWert      = regexp.MustCompile("(?s)^(?i:return)[ \t]*=[ \t]*(?:([-!#$%&'*+.^_`|~0-9A-Za-z]+)|\"((?:\\\\.|[^\"\\\\])*)\")[ \t]*(?:;|$)")
	preferBackslash = regexp.MustCompile(`(?s)\\(.)`)
)

// PreferOrakel ist die Wahl des Orakels für eine Zeile.
func PreferOrakel(zeile string) model.Rueckgabe {
	r, _ := preferOrakelZeile(zeile)
	return r
}

// preferOrakelZeile ist die Wahl einer Zeile und die Aussage, ob ein lesbares Element `return` darin stand.
func preferOrakelZeile(zeile string) (model.Rueckgabe, bool) {
	for _, m := range preferElement.FindAllStringSubmatch(AlsRunen(zeile), -1) {
		e := strings.TrimLeft(m[1], " \t")
		if !preferReturn.MatchString(e) {
			continue
		}
		w := preferWert.FindStringSubmatch(e)
		if w == nil {
			return model.RueckgabeKeine, true
		}
		wort := w[1]
		if w[2] != "" {
			wort = preferBackslash.ReplaceAllString(w[2], "$1")
		}
		switch {
		case strings.EqualFold(wort, "minimal"):
			return model.RueckgabeMinimal, true
		case strings.EqualFold(wort, "representation"):
			return model.RueckgabeEntity, true
		}
		return model.RueckgabeKeine, true
	}
	return model.RueckgabeKeine, false
}
