package jsoncodecv2

import (
	"strings"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// eingabeHuelleName ist der Name der Hülle eines Bodys von V2 (SPEC-172 Nr. 8 d).
const eingabeHuelleName = "d"

// eingabeFehlerAn bildet den EingabeFehler am Ort aus dem Präfix (leer oder `/d`) und den Segmenten: ein JSON-Pointer
// (SPEC-180 Nr. 3), in dessen Segmenten `~0` für `~` und `~1` für `/` steht und sonst nichts ersetzt wird.
func eingabeFehlerAn(u model.EingabeUrsache, praefix string, segmente ...string) error {
	ersatz := strings.NewReplacer("~", "~0", "/", "~1")
	var b strings.Builder
	b.WriteString(praefix)
	for _, s := range segmente {
		b.WriteByte('/')
		b.WriteString(ersatz.Replace(s))
	}
	return &model.EingabeFehler{Ursache: u, Ort: b.String()}
}

// eingabeUnterstuetzt ist wahr für eine Property, deren Typ einer der sieben von V2 ist; `Edm.Date` gehört nicht dazu, auch
// wenn Unterstuetzt() wahr ist (SPEC-172 Nr. 3, Nr. 8 f).
func eingabeUnterstuetzt(p model.Property) bool { return p.Unterstuetzt() && p.EdmType != "Edm.Date" }

// eingabe deutet den Baum gegen das Modell in der Folge von SPEC-172 Nr. 8 i: die Wurzel als Objekt, die Hülle, `__metadata`
// und sein `type`, die übrigen Mitglieder in der Reihenfolge des Dokuments, die Pflicht am Ende.
func (d *deuter) eingabe(w *knoten, art model.EingabeArt) (model.EntityEingabe, error) {
	if w.art != artObjekt {
		return model.EntityEingabe{}, eingabeFehlerAn(model.EingabeStruktur, "")
	}
	e, praefix := d.eingabeHuelle(w)
	info, err := d.eingabeTyp(e, praefix)
	if err != nil {
		return model.EntityEingabe{}, err
	}
	out := model.EntityEingabe{Typ: info.typ.Name, Properties: make([]model.PropertyWert, 0, min(len(e.namen), len(info.typ.Properties)))}
	genannt := map[string]int{}
	for i, name := range e.namen {
		if name == metadataName {
			continue
		}
		if err := eingabeMitglied(info, &out, genannt, praefix, name, &e.kinder[i]); err != nil {
			return model.EntityEingabe{}, err
		}
	}
	if art != model.EingabePatch {
		if name, fehlt := eingabeErforderlichFehlt(info, genannt); fehlt {
			return model.EntityEingabe{}, eingabeFehlerAn(model.EingabeFehlend, praefix, name)
		}
	}
	out.Schluessel = eingabeSchluessel(info, &out, genannt)
	return out, nil
}

// eingabeHuelle liefert die Entity und das Präfix ihrer Orte (SPEC-172 Nr. 8 d): hat die Wurzel genau das eine Mitglied `d`
// mit einem Objekt und führt der Typ des Sets kein Mitglied `d`, ist dieses Objekt die Entity und das Präfix `/d`; sonst ist
// die Wurzel die Entity. Die Hülle fällt höchstens einmal.
func (d *deuter) eingabeHuelle(w *knoten) (*knoten, string) {
	if len(w.namen) != 1 || w.namen[0] != eingabeHuelleName || w.kinder[0].art != artObjekt {
		return w, ""
	}
	if _, ok := d.setTyp.props[eingabeHuelleName]; ok {
		return w, ""
	}
	if _, ok := d.setTyp.navs[eingabeHuelleName]; ok {
		return w, ""
	}
	return &w.kinder[0], "/" + eingabeHuelleName
}

// eingabeTyp liefert den Typ der Entity (SPEC-172 Nr. 8 e): den von `__metadata.type` genannten, sonst den Typ des Sets; ein
// abstrakter Typ legt keine Entity an. `__metadata` wird vor allen anderen Mitgliedern gedeutet, wo es auch steht.
func (d *deuter) eingabeTyp(e *knoten, praefix string) (*typInfo, error) {
	for i, name := range e.namen {
		if name != metadataName {
			continue
		}
		md := &e.kinder[i]
		if md.art != artObjekt {
			return nil, eingabeFehlerAn(model.EingabeStruktur, praefix, metadataName)
		}
		for j, n := range md.namen {
			if n != "type" {
				continue
			}
			info, ok := d.abgeleitet(&md.kinder[j])
			if !ok {
				return nil, eingabeFehlerAn(model.EingabeODataTyp, praefix, metadataName, "type")
			}
			return info, nil
		}
		break
	}
	if d.setTyp.typ.Abstract {
		return nil, eingabeFehlerAn(model.EingabeODataTyp, praefix, metadataName, "type")
	}
	return d.setTyp, nil
}

// eingabeMitglied deutet ein Mitglied der Entity außer `__metadata` nach seinem Namen (SPEC-172 Nr. 8 f): Property
// unterstützten Typs, Property anderen Typs, Navigation, anderer Name. V2 kennt keine Annotation und keinen offenen Typ.
func eingabeMitglied(info *typInfo, out *model.EntityEingabe, genannt map[string]int, praefix, name string, k *knoten) error {
	if n, ok := info.props[name]; ok {
		p := info.typ.Properties[n]
		if !eingabeUnterstuetzt(p) {
			return eingabeFehlerAn(model.EingabePropertyTyp, praefix, name)
		}
		return eingabeProperty(info, out, genannt, praefix, p, k)
	}
	if _, ok := info.navs[name]; ok {
		if eingabeDeferred(k) {
			return nil
		}
		return eingabeFehlerAn(model.EingabeNavigation, praefix, name)
	}
	return eingabeFehlerAn(model.EingabeUnbekannteProperty, praefix, name)
}

// eingabeDeferred ist wahr für den Wert einer nicht geladenen Navigation: ein Objekt mit genau dem einen Mitglied `__deferred`,
// dessen Wert ein Objekt ist.
func eingabeDeferred(k *knoten) bool {
	return k.art == artObjekt && len(k.namen) == 1 && k.namen[0] == "__deferred" && k.kinder[0].art == artObjekt
}

// eingabeProperty liest den Wert einer Property unterstützten Typs (SPEC-172 Nr. 8 g, h). Der Marker `[REDACTED]` ist ein
// gewöhnlicher String; ein Schlüssel ist weder `null` noch ein String mit U+0000.
func eingabeProperty(info *typInfo, out *model.EntityEingabe, genannt map[string]int, praefix string, p model.Property, k *knoten) error {
	_, istSchluessel := info.schluessel[p.Name]
	if istSchluessel && k.art == artNull {
		return eingabeFehlerAn(model.EingabeNull, praefix, p.Name)
	}
	gewoehnlich := *k
	gewoehnlich.marker = false
	w, u := lesWert(p, &gewoehnlich)
	if u != "" {
		return eingabeFehlerAn(model.EingabeUrsache(u), praefix, p.Name)
	}
	if istSchluessel && w.Art == model.ArtString && strings.Contains(w.Text, "\x00") {
		return eingabeFehlerAn(model.EingabeSchluessel, praefix, p.Name)
	}
	genannt[p.Name] = len(out.Properties)
	out.Properties = append(out.Properties, model.PropertyWert{Name: p.Name, Wert: w})
	return nil
}

// eingabeErforderlichFehlt liefert die erste erforderliche Property in der Reihenfolge des Modells, die der Body nicht nennt
// (SPEC-181 Nr. 7 a): jede Schlüssel-Property und jede nicht nullbare, jeweils eines der sieben Typen von V2.
func eingabeErforderlichFehlt(info *typInfo, genannt map[string]int) (string, bool) {
	for _, p := range info.typ.Properties {
		if !eingabeUnterstuetzt(p) {
			continue
		}
		if _, istSchluessel := info.schluessel[p.Name]; !istSchluessel && p.Nullable {
			continue
		}
		if _, ok := genannt[p.Name]; !ok {
			return p.Name, true
		}
	}
	return "", false
}

// eingabeSchluessel bildet die Literalform des Schlüssels in der Reihenfolge des Modells (SPEC-126 Nr. 11, SPEC-172 Nr. 5), wenn
// der Body alle Schlüssel-Properties nennt, sonst leer.
func eingabeSchluessel(info *typInfo, out *model.EntityEingabe, genannt map[string]int) string {
	if len(info.typ.Keys) == 0 {
		return ""
	}
	teile := make([]string, 0, len(info.typ.Keys))
	for _, name := range info.typ.Keys {
		i, ok := genannt[name]
		if !ok {
			return ""
		}
		w := out.Properties[i].Wert
		lit := w.Text
		if w.Art == model.ArtString {
			lit = "'" + strings.ReplaceAll(lit, "'", "''") + "'"
		}
		if len(info.typ.Keys) > 1 {
			lit = name + "=" + lit
		}
		teile = append(teile, lit)
	}
	return strings.Join(teile, ",")
}
