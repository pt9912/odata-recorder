package integration_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/adapters/driven/odata/jsoncodecv2"
	"github.com/pt9912/odata-recorder/src/adapters/driven/odata/urlparserv2"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// Der Schreiber und der URL-Leser der Version 2 als Paar: der Leser liest die Adresse zu genau dem Schlüssel, aus dem der
// Schreiber sie bildet (SPEC-172 Nr. 6 h, SPEC-173 Nr. 3). Die Datei steht nicht in der Menge von TestV2OrakelOhneCode.

const adrWurzel = "http://h:8080/odata"

// adrTeil ist ein Teil eines Schlüssels: sein EDM-Typ im Modell, sein Text in Entity.Schluessel und die Art, die der URL-Leser
// liest.
type adrTeil struct {
	edm, text string
	art       model.LiteralArt
}

func adrTeile() []adrTeil {
	return []adrTeil{
		{"Edm.String", "'x,y=''z'", model.LiteralZeichenkette},
		{"Edm.Boolean", "true", model.LiteralWahrheitswert},
		{"Edm.Int32", "-7", model.LiteralZahl},
		{"Edm.Int64", "-9007199254740993", model.LiteralZahl},
		{"Edm.Decimal", "-0.25", model.LiteralZahl},
		{"Edm.Guid", "0a1b2c3d-4e5f-6a7b-8c9d-0e1f2a3b4c5d", model.LiteralGUID},
		{"Edm.DateTimeOffset", "2020-01-02T03:04:05.5Z", model.LiteralZeitpunkt},
	}
}

// adrPruefe bildet die Adresse im Set S mit den Keys namen und den Teilen teile, liest sie mit dem URL-Leser und hält Namen,
// Arten und die wieder verbundenen Texte gegen den Schlüssel.
func adrPruefe(t *testing.T, namen []string, teile ...adrTeil) {
	t.Helper()
	typ := model.EntityType{Name: "Ns.T", Keys: namen}
	texte := make([]string, len(teile))
	for i, teil := range teile {
		typ.Properties = append(typ.Properties, model.Property{Name: namen[i], EdmType: teil.edm})
		texte[i] = teil.text
		if len(teile) > 1 {
			texte[i] = namen[i] + "=" + teil.text
		}
	}
	schluessel := strings.Join(texte, ",")
	m := model.NeuesServiceModel("2.0", []string{"Ns"}, []model.EntityType{typ}, []model.EntitySet{{Name: "S", EntityType: "Ns.T"}}, nil)
	adr, err := jsoncodecv2.NewSchreiber().Adresse(m, adrWurzel, "S", schluessel)
	if err != nil {
		t.Errorf("Adresse %q: %v", schluessel, err)
		return
	}
	u, err := urlparserv2.New().ParseURL(strings.TrimPrefix(adr, adrWurzel), "")
	if err != nil {
		t.Errorf("%q: der URL-Leser liest %q nicht: %v", schluessel, adr, err)
		return
	}
	r := u.Ressource
	if r.Art != model.RessourceEntity || r.EntitySet != "S" || len(r.Schluessel) != len(teile) {
		t.Errorf("%q: Ressource %+v", adr, r)
		return
	}
	var gelesen, gelesenNamen, sollNamen []string
	var arten, sollArten []model.LiteralArt
	for i, st := range r.Schluessel {
		name := ""
		if len(teile) > 1 {
			name = namen[i]
		}
		gelesenNamen, sollNamen = append(gelesenNamen, st.Name), append(sollNamen, name)
		arten, sollArten = append(arten, st.Literal.Art), append(sollArten, teile[i].art)
		text := st.Literal.Text
		if st.Name != "" {
			text = st.Name + "=" + text
		}
		gelesen = append(gelesen, text)
	}
	if !slices.Equal(gelesenNamen, sollNamen) || !slices.Equal(arten, sollArten) || strings.Join(gelesen, ",") != schluessel {
		t.Errorf("%q: Namen %q, Arten %v (will %v), Schlüssel %q, will %q", adr, gelesenNamen, arten, sollArten, strings.Join(gelesen, ","), schluessel)
	}
}

// adrWoerter sind alle Zeichenfolgen über alphabet bis zur Länge laenge, die leere eingeschlossen.
func adrWoerter(alphabet string, laenge int) []string {
	out := []string{""}
	for letzte, i := out, 0; i < laenge; i++ {
		var neu []string
		for _, w := range letzte {
			for j := range len(alphabet) {
				neu = append(neu, w+alphabet[j:j+1])
			}
		}
		out, letzte = append(out, neu...), neu
	}
	return out
}

// TestV2AdresseLiestDerURLLeser: Einzelschlüssel je Typ, die 49 geordneten Paare, und Zeichenketten über a ' , = bis Länge 4
// allein, vor und hinter einem Guid-Teil.
func TestV2AdresseLiestDerURLLeser(t *testing.T) {
	teile := adrTeile()
	einzel, paare := 0, 0
	for _, a := range teile {
		adrPruefe(t, []string{"K"}, a)
		einzel++
		for _, b := range teile {
			adrPruefe(t, []string{"B", "A"}, a, b)
			paare++
		}
	}
	guid, werte := teile[5], 0
	for _, v := range adrWoerter("a',=", 4) {
		s := adrTeil{"Edm.String", "'" + strings.ReplaceAll(v, "'", "''") + "'", model.LiteralZeichenkette}
		adrPruefe(t, []string{"K"}, s)
		adrPruefe(t, []string{"S", "G"}, s, guid)
		adrPruefe(t, []string{"G", "S"}, guid, s)
		werte++
	}
	if einzel != 7 || paare != 49 || werte != 341 || guid.edm != "Edm.Guid" {
		t.Errorf("Mengen: einzeln %d, Paare %d, Werte %d, Guid-Teil %q; will 7, 49, 341, Edm.Guid", einzel, paare, werte, guid.edm)
	}
}
