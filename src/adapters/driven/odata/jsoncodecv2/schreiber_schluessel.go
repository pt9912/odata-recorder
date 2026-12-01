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
	typen := schluesselTypen(t)
	if !slices.Contains(typen, edmGUID) && !slices.Contains(typen, edmZeitpunkt) {
		return s, nil
	}
	var b strings.Builder
	rest := s
	for i, edm := range typen {
		// vor dem Literal steht bei mehreren Teilen `<Name>=`, ab dem zweiten mit `,` davor
		vorsatz := ""
		if len(typen) > 1 {
			vorsatz = t.Keys[i] + "="
			if i > 0 {
				vorsatz = "," + vorsatz
			}
		}
		hinten, ok := strings.CutPrefix(rest, vorsatz)
		if !ok {
			return "", schluesselForm()
		}
		n := teilEnde(edm, hinten)
		lit, ok := urlLiteral(edm, hinten[:n])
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

// schluesselTypen liefert zu jedem Key von t den EdmType seiner Property, leer bei einem Namen ohne Property.
func schluesselTypen(t model.EntityType) []string {
	typen := make([]string, len(t.Keys))
	for i, name := range t.Keys {
		if p := slices.IndexFunc(t.Properties, func(p model.Property) bool { return p.Name == name }); p >= 0 {
			typen[i] = t.Properties[p].EdmType
		}
	}
	return typen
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

// urlLiteral prüft lit als kanonische Schreibweise des Typs edm (SPEC-172 Nr. 5, Nr. 6 k) und liefert das Literal der V2-URL; ein
// Typ außerhalb der sieben hat keine Form.
func urlLiteral(edm, lit string) (string, bool) {
	switch edm {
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
		_, ok := zeitpunktMillis(lit)
		return "datetime'" + strings.TrimSuffix(lit, "Z") + "'", ok
	}
	return "", false
}
