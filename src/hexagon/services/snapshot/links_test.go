package snapshot_test

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

func linkEntity(set, key string) model.EntityState {
	return model.EntityState{WorkspaceID: "ws-1", EntitySet: set, EntityKey: key, Payload: `{}`, Completeness: model.EntityComplete}
}

func mitLinks(ohne []byte, eintraege string) string {
	return strings.Replace(string(ohne), `,"manifest_version"`, `,"links":[`+eintraege+`],"manifest_version"`, 1)
}

func pruefeLinkSnapshot(t *testing.T, w *welt, soll string) {
	t.Helper()
	s, b, err := w.erzeuge("mit Links")
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != soll {
		t.Fatalf("Manifest %s, erwartet %s", b, soll)
	}
	hash := fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(soll)))
	if s.StateHash != hash || s.StateBlob != hash {
		t.Errorf("Hash %s, Blob %s, erwartet %s", s.StateHash, s.StateBlob, hash)
	}
}

// Die Kanonform gilt an allen fünf Textstellen auch für ein Anführungszeichen, einen Backslash,
// ein Steuerzeichen und ein UTF-8-Zeichen. Die Werte der einzelnen Felder sind verschieden.
func TestManifestLinks(t *testing.T) {
	roh := string([]byte{'"', '\\', 0x0F, 0xC3, 0xA9})
	kodiert := `\"\\` + esc("u000f") + string([]byte{0xC3, 0xA9})
	es := []model.EntityState{linkEntity("A"+roh, "K"+roh), linkEntity("B"+roh, "Z"+roh)}
	ohne := kopf(2, eintrag("complete", false, "A"+kodiert, `{}`, `[]`, "K"+kodiert, 0)+","+
		eintrag("complete", false, "B"+kodiert, `{}`, `[]`, "Z"+kodiert, 0), "svc")
	for _, leer := range [][]model.Linkzustand{nil, {}} {
		w := neu(t)
		w.ent.setze("ws-1", es)
		w.ent.links["ws-1"] = leer
		pruefeLinkSnapshot(t, w, ohne)
	}
	for _, status := range []model.Linkstatus{model.LinkComplete, model.LinkPartial} {
		for _, ziele := range [][]string{nil, {}, {"Z" + roh}} {
			w := neu(t)
			w.ent.setze("ws-1", es)
			w.ent.links["ws-1"] = []model.Linkzustand{{
				QuellSet: "A" + roh, Quellschluessel: "K" + roh, Navigation: "N" + roh,
				Status: status, ZielSet: "B" + roh, Zielschluessel: ziele,
			}}
			array := `[]`
			if len(ziele) != 0 {
				array = `["Z` + kodiert + `"]`
			}
			link := fmt.Sprintf(`{"navigation":"N%[1]s","source_entity_set":"A%[1]s","source_typed_key":"K%[1]s","status":"%[2]s","target_entity_set":"B%[1]s","target_typed_keys":%[3]s}`, kodiert, status, array)
			pruefeLinkSnapshot(t, w, mitLinks([]byte(ohne), link))
		}
	}
}

// Je zwei aufeinanderfolgende Tripel entscheiden nach einer anderen Komponente.
// Bei der ersten Abweichung laufen die nachfolgenden Komponenten in Gegenrichtung.
func TestManifestLinkfolge(t *testing.T) {
	es := []model.EntityState{linkEntity("A", "1"), linkEntity("A", "2"), linkEntity("B", "1")}
	for _, key := range []string{"1", "10", "2"} {
		es = append(es, linkEntity("Z", key))
	}
	_, ohne, _ := erzeugeMitState(t, es)
	tripel := [][3]string{{"A", "1", "X"}, {"A", "1", "Y"}, {"A", "2", "V"}, {"B", "1", "U"}}
	ziele := [][]string{{"2", "1"}, {"10", "1"}, {"2", "10"}, {"10", "2", "1"}}
	for _, folge := range linkPermutationen([]int{0, 1, 2, 3}) {
		for status := range 16 {
			pruefeLinkfolge(t, es, ohne, tripel, folge, ziele, status)
		}
	}

	// Jedes Paar von Zielarrays aus drei Schlüsseln ohne Wiederholung, einschließlich
	// der leeren Menge, in beiden Eingabefolgen und allen Kombinationen der beiden Status.
	folgen := zielFolgen()
	for _, links := range folgen {
		for _, rechts := range folgen {
			for _, folge := range [][]int{{0, 1}, {1, 0}} {
				for status := range 4 {
					pruefeLinkfolge(t, es, ohne, tripel[:2], folge, [][]string{links, rechts}, status)
				}
			}
		}
	}
}

func linkPermutationen(werte []int) [][]int {
	if len(werte) == 0 {
		return [][]int{{}}
	}
	var folgen [][]int
	for i, v := range werte {
		rest := slices.Delete(slices.Clone(werte), i, i+1)
		for _, folge := range linkPermutationen(rest) {
			folgen = append(folgen, append(folge, v))
		}
	}
	return folgen
}

func zielFolgen() [][]string {
	alphabet := []string{"1", "10", "2"}
	folgen := [][]string{{}}
	for maske := 1; maske < 8; maske++ {
		var indizes []int
		for i := range alphabet {
			if maske&(1<<i) != 0 {
				indizes = append(indizes, i)
			}
		}
		for _, perm := range linkPermutationen(indizes) {
			var ziele []string
			for _, i := range perm {
				ziele = append(ziele, alphabet[i])
			}
			folgen = append(folgen, ziele)
		}
	}
	return folgen
}

// Das Orakel liest die Ziele in der vorgegebenen Byteordnung des Alphabets.
func pruefeLinkfolge(t *testing.T, es []model.EntityState, ohne []byte, tripel [][3]string, folge []int, ziele [][]string, status int) {
	t.Helper()
	var links []model.Linkzustand
	soll := make([]string, len(tripel))
	for _, i := range folge {
		id := tripel[i]
		art := model.LinkComplete
		if status&(1<<i) != 0 {
			art = model.LinkPartial
		}
		links = append(links, model.Linkzustand{
			QuellSet: id[0], Quellschluessel: id[1], Navigation: id[2], Status: art,
			ZielSet: "Z", Zielschluessel: slices.Clone(ziele[i]),
		})
		var erwartet []string
		for _, key := range []string{"1", "10", "2"} {
			if slices.Contains(ziele[i], key) {
				erwartet = append(erwartet, `"`+key+`"`)
			}
		}
		soll[i] = fmt.Sprintf(`{"navigation":"%s","source_entity_set":"%s","source_typed_key":"%s","status":"%s","target_entity_set":"Z","target_typed_keys":[%s]}`,
			id[2], id[0], id[1], art, strings.Join(erwartet, ","))
	}
	w := neu(t)
	w.ent.setze("ws-1", es)
	w.ent.links["ws-1"] = links
	pruefeLinkSnapshot(t, w, mitLinks(ohne, strings.Join(soll, ",")))
	if len(w.ent.linkAusgabe) != 1 || !reflect.DeepEqual(w.ent.linkAusgabe[0], links) {
		t.Fatalf("Linklisten des Ports verändert: %+v", w.ent.linkAusgabe)
	}
}

func TestLinkSicht(t *testing.T) {
	w := neu(t)
	_, ohne, _ := erzeugeMitState(t, standard("ws-1"))
	w.ent.links["ws-1"] = []model.Linkzustand{{
		QuellSet: "Products", Quellschluessel: "Id=1", Navigation: "Category",
		ZielSet: "Categories", Status: model.LinkComplete, Zielschluessel: []string{"Id=1"},
	}}
	w.p.nach = func(op string) {
		if op == "Links.ListMitLinks" {
			w.ent.mu.Lock()
			defer w.ent.mu.Unlock()
			w.ent.ent["ws-1"] = nil
			delete(w.ent.links, "ws-1")
		}
	}
	soll := mitLinks(ohne, `{"navigation":"Category","source_entity_set":"Products","source_typed_key":"Id=1","status":"complete","target_entity_set":"Categories","target_typed_keys":["Id=1"]}`)
	pruefeLinkSnapshot(t, w, soll)
	ev := w.p.von("Links.ListMitLinks")
	if len(ev) != 1 || ev[0].args[0] != "ws-1" {
		t.Fatalf("N3 %v", ev)
	}
	if bytes.Equal(ohne, []byte(soll)) {
		t.Fatal("Fixture ohne Link")
	}
}
