package mock

import (
	"bytes"
	"context"
	"io"
	"strings"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/inbound"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
)

func istSAPAbruf(d Dienst, r model.Ressource) bool {
	if d.Codecs.Geschaeftsschluessel == nil || r.Art != model.RessourceEntity || r.EntitySet != "Entity" || len(r.Schluessel) != 1 {
		return false
	}
	teil := r.Schluessel[0]
	return teil.Name == "" && teil.Literal.Art == model.LiteralZeichenkette &&
		len(teil.Literal.Text) >= 2 && strings.HasPrefix(teil.Literal.Text, "'") && strings.HasSuffix(teil.Literal.Text, "'")
}

// sapTyp unterscheidet den qualifizierten Namen vom eindeutigen einfachen Namen (SPEC-171 Nr. 11 a).
func sapTyp(m model.ServiceModel, name string) (model.EntityType, bool) {
	if strings.Contains(name, ".") {
		return m.EntityType(name)
	}
	var gefunden model.EntityType
	for _, typ := range m.EntityTypes() {
		if typ.Name[strings.LastIndexByte(typ.Name, '.')+1:] != name {
			continue
		}
		if gefunden.Name != "" {
			return model.EntityType{}, false
		}
		gefunden = typ
	}
	return gefunden, gefunden.Name != ""
}

// sapSchluessel erhält das Modell des einmal geöffneten Dienstes. Seine Keys enthalten die geerbte Reihenfolge.
func sapSchluessel(ctx context.Context, head bool, d Dienst, m model.ServiceModel, name string) (inbound.Antwort, error) {
	typ, ok := sapTyp(m, name)
	if !ok {
		return inbound.Antwort{}, mitCode(model.CodeE6008, nil)
	}
	k, err := metadatenKennzeichen(ctx, d)
	if err != nil {
		return inbound.Antwort{}, err
	}
	b, err := d.Codecs.Geschaeftsschluessel.Geschaeftsschluessel(ctx, typ.Keys)
	if err != nil {
		return inbound.Antwort{}, abbilden(err, outbound.GegenstandSonstiges)
	}
	if head {
		b = nil
	}
	return inbound.Antwort{
		Status: 200,
		Header: map[string][]string{
			"Content-Type": {"application/json;charset=utf-8"},
			k.Name:         {k.Wert},
		},
		Body: io.NopCloser(bytes.NewReader(b)),
	}, nil
}
