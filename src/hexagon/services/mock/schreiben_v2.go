package mock

import (
	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
)

// wirksameMethode normalisiert beide MERGE-Wege vor der Ressourcenprüfung (SPEC-192 Nr. 10 a).
func wirksameMethode(d Dienst, verb string, kopf map[string][]string) (string, error) {
	if d.Codecs.Mutation != outbound.MutationMerge {
		return verb, nil
	}
	tunnel := werteVon(kopf, "x-http-method")
	if len(werteVon(kopf, "x-http-method-override")) != 0 || len(werteVon(kopf, "x-method-override")) != 0 {
		return "", methodenFehler()
	}
	if len(tunnel) > 0 {
		if len(tunnel) != 1 || verb != methodePost || asciiKlein(tunnel[0]) != "merge" {
			return "", methodenFehler()
		}
		return methodePatch, nil
	}
	if verb == "MERGE" {
		return methodePatch, nil
	}
	if istMutation(verb) || istLesemethode(verb) {
		return verb, nil
	}
	return "", methodenFehler()
}

func istLesemethode(verb string) bool {
	return verb == "GET" || verb == "HEAD"
}

func methodenFehler() error {
	return mitCode(model.CodeE6006, &model.KompatFehler{Ursache: model.KompatMethode})
}

// pruefeSchreiboptionen folgt der Paarungs- und Filterprüfung (SPEC-192 Nr. 10 c und d).
func pruefeSchreiboptionen(methode string, kopf map[string][]string, u model.ODataURL) error {
	o := u.Optionen
	if o.Select != nil || len(o.OrderBy) != 0 || o.Top.Gesetzt || o.Skip.Gesetzt || o.Count.Gesetzt ||
		len(o.Sonstige) != 0 || u.Blaettern != (model.Blaettern{}) {
		return optionBlaettern("")
	}
	match := werteVon(kopf, "if-match")
	if len(werteVon(kopf, "if-none-match")) > 0 || len(match) > 1 ||
		len(match) == 1 && (methode == methodePost || match[0] != "*") {
		return optionBlaettern("")
	}
	return nil
}
