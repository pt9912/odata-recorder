package model

import (
	"strconv"
	"strings"
	"time"
)

const zeitLayout = "2006-01-02T15:04:05"

type zeitversatz struct {
	dauer time.Duration
	text  string
}

// LeseZeitwertISO liest lokale ISO-Zeit mit Sekunden oder Minuten und bis zu zwölf Bruchziffern (SPEC-172 Nr. 9 a).
// kompakterVersatz erlaubt zusätzlich die Zonenform ±hhmm. Ohne Zone gilt +00:00.
func LeseZeitwertISO(s string, kompakterVersatz bool) (Wert, bool) {
	const minutenLayout = "2006-01-02T15:04"
	if len(s) < len(minutenLayout) {
		return Wert{}, false
	}
	zeit, zone := s, ""
	if i := strings.IndexAny(s[len(minutenLayout):], "Z+-"); i >= 0 {
		grenze := len(minutenLayout) + i
		zeit, zone = s[:grenze], s[grenze:]
	}
	if zone == "Z" {
		zone = ""
	}
	versatz, ok := leseZeitversatz(zone, kompakterVersatz)
	if !ok {
		return Wert{}, false
	}
	ganz, bruch, hatBruch := strings.Cut(zeit, ".")
	layout := zeitLayout
	if len(ganz) == len(minutenLayout) && !hatBruch {
		layout = minutenLayout
	}
	if len(ganz) != len(layout) || (hatBruch && (bruch == "" || len(bruch) > 12 || !nurZiffern(bruch))) {
		return Wert{}, false
	}
	lokal, err := time.Parse(layout, ganz)
	if err != nil || !zeitJahrGueltig(lokal) {
		return Wert{}, false
	}
	return neuerZeitwert(lokal.Add(-versatz.dauer), strings.TrimRight(bruch, "0"), versatz)
}

// ZeitwertAusMillisekunden liest einen UTC-Zeitpunkt in Millisekunden und seine separat angegebene Zone ±hhmm
// (SPEC-172 Nr. 9 a). Eine leere Zone steht für +00:00.
func ZeitwertAusMillisekunden(ms int64, zone string) (Wert, bool) {
	if zone != "" && len(zone) != len("+0000") {
		return Wert{}, false
	}
	versatz, ok := leseZeitversatz(zone, true)
	if !ok {
		return Wert{}, false
	}
	utc := time.UnixMilli(ms).UTC()
	bruch := strings.TrimPrefix(utc.Format(".999"), ".")
	return neuerZeitwert(utc, bruch, versatz)
}

func neuerZeitwert(utc time.Time, bruch string, versatz zeitversatz) (Wert, bool) {
	if !zeitJahrGueltig(utc) || !zeitJahrGueltig(utc.Add(versatz.dauer)) {
		return Wert{}, false
	}
	text := utc.Format(zeitLayout)
	if bruch != "" {
		text += "." + bruch
	}
	return Wert{Art: ArtDateTimeOffset, Text: text + "Z", Versatz: versatz.text}, true
}

func zeitJahrGueltig(t time.Time) bool { return t.Year() >= 1 && t.Year() <= 9999 }

func leseZeitversatz(s string, kompakt bool) (zeitversatz, bool) {
	if s == "" {
		return zeitversatz{text: "+00:00"}, true
	}
	if kompakt && len(s) == len("+0000") {
		s = s[:3] + ":" + s[3:]
	}
	if len(s) != len("+00:00") || (s[0] != '+' && s[0] != '-') || s[3] != ':' || !nurZiffern(s[1:3]) || !nurZiffern(s[4:]) {
		return zeitversatz{}, false
	}
	stunden, _ := strconv.Atoi(s[1:3])
	minuten, _ := strconv.Atoi(s[4:])
	if stunden > 23 || minuten > 59 {
		return zeitversatz{}, false
	}
	dauer := time.Duration(stunden*60+minuten) * time.Minute
	if dauer == 0 {
		s = "+00:00"
	}
	if s[0] == '-' {
		dauer = -dauer
	}
	return zeitversatz{dauer: dauer, text: s}, true
}

// KanonischerZeitpunkt meldet einen kanonischen UTC-Zeitpunkt einschließlich des zulässigen Jahres (SPEC-126 Nr. 10 d).
func KanonischerZeitpunkt(s string) bool {
	_, ok := kanonischeUTCZeit(s)
	return ok
}

func kanonischeUTCZeit(s string) (time.Time, bool) {
	if !zeitpunktForm(s) {
		return time.Time{}, false
	}
	t, err := time.Parse(zeitLayout, s[:len(zeitLayout)])
	return t, err == nil && zeitJahrGueltig(t)
}

// OrtszeitMitVersatz liefert die kanonische lokale Schreibweise für einen konkreten Zeitwert mit Versatz (SPEC-172 Nr. 9 e).
func (w Wert) OrtszeitMitVersatz() (string, bool) {
	if w.Art != ArtDateTimeOffset {
		return "", false
	}
	utc, ok := kanonischeUTCZeit(w.Text)
	if !ok {
		return "", false
	}
	zone, ok := leseZeitversatz(w.Versatz, false)
	if !ok || zone.text != w.Versatz {
		return "", false
	}
	lokal := utc.Add(zone.dauer)
	if !zeitJahrGueltig(lokal) {
		return "", false
	}
	return lokal.Format(zeitLayout) + w.Text[len(zeitLayout):len(w.Text)-1] + w.Versatz, true
}

// LeseOrtszeitPayload liest ausschließlich die kanonische lokale Schreibweise mit explizitem Versatz (SPEC-172 Nr. 9 e).
func LeseOrtszeitPayload(s string) (Wert, bool) {
	w, ok := LeseZeitwertISO(s, false)
	if !ok {
		return Wert{}, false
	}
	kanonisch, ok := w.OrtszeitMitVersatz()
	if !ok || kanonisch != s {
		return Wert{}, false
	}
	return w, true
}
