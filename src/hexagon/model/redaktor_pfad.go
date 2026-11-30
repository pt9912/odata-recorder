package model

import (
	"net/url"
	"slices"
	"strings"
)

// Die Regeln, die RedigiereBody aus dem OData-Pfad ableitet (SPEC-118 Nr. 3 und 12, LH-FA-14). Beide teilen den Pfad an `/` und
// dekodieren jedes Segment für sich einmal; ein leerer Pfad trifft keine von ihnen.

// segmentText ist das einmal %XX-dekodierte Segment; ist die Kodierung ungültig, bleibt der Text unverändert.
func segmentText(segment string) string {
	if d, err := url.PathUnescape(segment); err == nil {
		return d
	}
	return segment
}

// batchPfad sagt, ob ein Segment an beliebiger Stelle ohne Beachtung der ASCII-Schreibweise `$batch` ist (SPEC-118 Nr. 3).
func batchPfad(pfad string) bool {
	for s := range strings.SplitSeq(pfad, "/") {
		if asciiKlein(segmentText(s)) == "$batch" {
			return true
		}
	}
	return false
}

// geheimnisPfad sagt, ob ein Segment ab dem zweiten nichtleeren ein Muster trifft, mit dem Text vor dem ersten `(` (SPEC-118
// Nr. 12). Ein leerer Name und ein Name mit `$` am Anfang treffen kein Muster, weil die Form `$..name` beides nicht zulässt.
func geheimnisPfad(pfad string, pfade []JSONPfad) bool {
	erstes := true
	for s := range strings.SplitSeq(pfad, "/") {
		if s == "" {
			continue
		}
		if erstes {
			erstes = false
			continue
		}
		name, _, _ := strings.Cut(segmentText(s), "(")
		if slices.ContainsFunc(pfade, func(p JSONPfad) bool { return p.Passt(name) }) {
			return true
		}
	}
	return false
}
