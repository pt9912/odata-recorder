package jsoncodecv2

import (
	"slices"
	"strings"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// Die EDM-Typen, deren Literal die V2-URL mit einem Präfix schreibt (SPEC-172 Nr. 6 h).
const (
	edmGUID      = "Edm.Guid"
	edmZeitpunkt = "Edm.DateTimeOffset"
)

// urlSchluessel liefert den Schlüssel s in der Literalform der V2-URL (SPEC-172 Nr. 6 h); s ist die Literalform von Nr. 5 für die
// Keys von t. Hat t keinen Schlüsselteil vom Typ `Edm.Guid` oder `Edm.DateTimeOffset`, bleibt s unzerlegt und unverändert; sonst
// hat jeder Teil die Form von Nr. 5, oder der Aufruf ist ErrUngueltig.
func urlSchluessel(t model.EntityType, s string) (string, error) {
	properties := schluesselProperties(t)
	if !slices.ContainsFunc(properties, func(p model.Property) bool { return p.EdmType == edmGUID || p.EdmType == edmZeitpunkt }) {
		return s, nil
	}
	var b strings.Builder
	rest := s
	for i, p := range properties {
		// vor dem Literal steht bei mehreren Teilen `<Name>=`, ab dem zweiten mit `,` davor
		vorsatz := ""
		if len(properties) > 1 {
			vorsatz = t.Keys[i] + "="
			if i > 0 {
				vorsatz = "," + vorsatz
			}
		}
		hinten, ok := strings.CutPrefix(rest, vorsatz)
		if !ok {
			return "", schluesselForm()
		}
		n := teilEnde(p.EdmType, hinten)
		lit, ok := urlLiteral(p, hinten[:n])
		if !ok {
			return "", schluesselForm()
		}
		b.WriteString(vorsatz)
		b.WriteString(lit)
		rest = hinten[n:]
	}
	if rest != "" {
		return "", schluesselForm()
	}
	return b.String(), nil
}

func schluesselForm() error {
	return ungueltig("Schlüssel hat nicht die Form von SPEC-172 Nr. 5 für die Keys des Typs")
}

// schluesselProperties liefert die Properties der Keys von t in ihrer Reihenfolge. Der Nullwert steht für einen unbekannten Namen.
func schluesselProperties(t model.EntityType) []model.Property {
	properties := make([]model.Property, len(t.Keys))
	for i, name := range t.Keys {
		if p := slices.IndexFunc(t.Properties, func(p model.Property) bool { return p.Name == name }); p >= 0 {
			properties[i] = t.Properties[p]
		}
	}
	return properties
}

// teilEnde liefert die Länge des Literals am Anfang von s: bei `Edm.String` bis zum schließenden Anführungszeichen (0 ohne
// ein solches Literal), bei jedem anderen Typ bis zum ersten `,`.
func teilEnde(edm, s string) int {
	if edm == "Edm.String" {
		return textEnde(s)
	}
	if i := strings.IndexByte(s, ','); i >= 0 {
		return i
	}
	return len(s)
}

// textEnde liefert die Länge des Literals `'…'` am Anfang von s, in dessen Inhalt jedes `'` doppelt steht; 0, wenn s nicht so
// beginnt.
func textEnde(s string) int {
	if !strings.HasPrefix(s, "'") {
		return 0
	}
	for i := 1; i < len(s); i++ {
		if s[i] != '\'' {
			continue
		}
		if i+1 < len(s) && s[i+1] == '\'' {
			i++
			continue
		}
		return i + 1
	}
	return 0
}

// urlLiteral prüft lit in der kanonischen Schreibweise der Property und liefert das Literal der V2-URL (SPEC-172 Nr. 5 und 6 h).
func urlLiteral(p model.Property, lit string) (string, bool) {
	switch p.EdmType {
	case "Edm.String":
		return lit, lit != "" && textEnde(lit) == len(lit)
	case "Edm.Boolean":
		return lit, lit == "true" || lit == "false"
	case "Edm.Int32":
		return lit, kanonGanz(lit, 32)
	case "Edm.Int64":
		return lit, kanonGanz(lit, 64)
	case "Edm.Decimal":
		return lit, kanonDezimal(lit)
	case edmGUID:
		return "guid'" + lit + "'", kanonGUID(lit)
	case edmZeitpunkt:
		if p.VersatzErhalten {
			return "datetimeoffset'" + lit + "'", model.KanonischerZeitpunkt(lit)
		}
		_, ok := zeitpunktMillis(lit)
		return "datetime'" + strings.TrimSuffix(lit, "Z") + "'", ok
	}
	return "", false
}
