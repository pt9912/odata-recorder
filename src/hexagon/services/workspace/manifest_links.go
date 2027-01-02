package workspace

import (
	"encoding/json"
	"fmt"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// leseLinks liest das optionale Linkglied in Manifestfolge. Nur die lebenden
// Entities dieses Manifests kommen als Endpunkte in Frage (SPEC-129 Nr. 6 e/f und 20 f).
func leseLinks(raw json.RawMessage, name string, lebend map[[2]string]bool) ([]model.Linkzustand, error) {
	if raw == nil {
		return []model.Linkzustand{}, nil
	}
	var elemente []json.RawMessage
	if json.Unmarshal(raw, &elemente) != nil || len(elemente) == 0 {
		return nil, verstoss("%s ist kein nichtleeres Array", name)
	}
	links := make([]model.Linkzustand, len(elemente))
	gesehen := make(map[[3]string]bool, len(elemente))
	for i, el := range elemente {
		ort := fmt.Sprintf("%s[%d]", name, i)
		link, err := leseLinkeintrag(el, ort)
		if err != nil {
			return nil, err
		}
		tripel := [3]string{link.QuellSet, link.Quellschluessel, link.Navigation}
		if gesehen[tripel] {
			return nil, verstoss("%s doppelt", ort)
		}
		if !lebend[[2]string{link.QuellSet, link.Quellschluessel}] {
			return nil, verstoss("%s ohne lebende Quelle", ort)
		}
		for _, ziel := range link.Zielschluessel {
			if !lebend[[2]string{link.ZielSet, ziel}] {
				return nil, verstoss("%s ohne lebendes Ziel", ort)
			}
		}
		gesehen[tripel] = true
		links[i] = link
	}
	return links, nil
}

// leseLinkeintrag prüft die Zustandsfelder. Die Herkunft der Beobachtung bleibt in der Baseline.
func leseLinkeintrag(raw json.RawMessage, ort string) (model.Linkzustand, error) {
	m, err := objekt(raw, ort)
	if err != nil {
		return model.Linkzustand{}, err
	}
	var link model.Linkzustand
	if link.QuellSet, err = zeichenkette(m, "source_entity_set", ort); err != nil {
		return model.Linkzustand{}, err
	}
	if link.Quellschluessel, err = zeichenkette(m, "source_typed_key", ort); err != nil {
		return model.Linkzustand{}, err
	}
	if link.Navigation, err = zeichenkette(m, "navigation", ort); err != nil {
		return model.Linkzustand{}, err
	}
	if link.ZielSet, err = zeichenkette(m, "target_entity_set", ort); err != nil {
		return model.Linkzustand{}, err
	}
	status, err := zeichenkette(m, "status", ort)
	if err != nil {
		return model.Linkzustand{}, err
	}
	link.Status = model.Linkstatus(status)
	if json.Unmarshal(m["target_typed_keys"], &link.Zielschluessel) != nil || link.Zielschluessel == nil {
		return model.Linkzustand{}, verstoss("%s.target_typed_keys ist kein Array", ort)
	}
	if model.ValidateLinkzustaende([]model.Linkzustand{link}) != nil {
		return model.Linkzustand{}, verstoss("%s verletzt die Form des Linkeintrags", ort)
	}
	return link, nil
}
