package workspace_test

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

func linkObjekt(l model.Linkzustand) obj {
	ziele := make([]any, len(l.Zielschluessel))
	for i, k := range l.Zielschluessel {
		ziele[i] = k
	}
	return obj{
		"source_entity_set": l.QuellSet, "source_typed_key": l.Quellschluessel, "navigation": l.Navigation,
		"target_entity_set": l.ZielSet, "target_typed_keys": ziele, "status": string(l.Status),
	}
}

type linkWeg struct {
	operation, glied, fremd string
}

func linkWege() []linkWeg {
	return []linkWeg{
		{"Create", "link_evidence", "links"},
		{"Reset", "link_evidence", "links"},
		{"Restore", "links", "link_evidence"},
	}
}

func linkBeispiele() []model.Linkzustand {
	return []model.Linkzustand{
		{QuellSet: "Products", Quellschluessel: "Id=2", Navigation: "Z", ZielSet: "Products", Status: model.LinkPartial, Zielschluessel: []string{"Id=2", "id=1", "Id=1"}},
		{QuellSet: "Categories", Quellschluessel: "Id=1", Navigation: "Z", ZielSet: "Products", Status: model.LinkComplete, Zielschluessel: []string{"Id=1"}},
		{QuellSet: "Products", Quellschluessel: "Id=1", Navigation: "Z", ZielSet: "Categories", Status: model.LinkComplete, Zielschluessel: []string{}},
	}
}

func (weg linkWeg) baum(links []model.Linkzustand) obj {
	es := append(standardEnts(), ent{"Products", "id=1", "{}", nil, "complete"}, ent{"products", "Id=1", "{}", nil, "complete"})
	m := manifestBaum("bsl-1", "svc", es)
	if weg.operation == "Restore" {
		m = snapshotManifestBaum("svc", erwarteterState("ws-1", es))
	}
	if links != nil {
		liste := make([]any, len(links))
		for i, l := range links {
			liste[i] = linkObjekt(l)
		}
		m[weg.glied] = liste
	}
	return m
}

func (weg linkWeg) lauf(t *testing.T, m obj) (*welt, error) {
	t.Helper()
	w := neu(t)
	if weg.operation != "Create" {
		w.vorbelegen("ws-1", 2)
	}
	daten := []byte(schreibe(m))
	if weg.operation == "Restore" {
		w.snapshotBytesAblegen("ws-1", "snp-1", daten)
		_, err := restoreLauf(w)
		return w, err
	}
	w.baselineBytes("bsl-1", "svc", daten)
	snap := w.snaps.baselines["bsl-1"]
	snap.MetadataHash = "sha256:" + strings.Repeat("a", 64)
	w.snaps.baselines["bsl-1"] = snap
	if weg.operation == "Create" {
		_, err := w.v.Create(context.Background(), "bsl-1", "ws-1")
		return w, err
	}
	_, err := w.v.Reset(context.Background(), "ws-1")
	return w, err
}

func (weg linkWeg) erwartet(t *testing.T, m obj, soll []model.Linkzustand) {
	t.Helper()
	w, err := weg.lauf(t, m)
	if err != nil {
		t.Fatalf("%s: %v", weg.operation, err)
	}
	aufrufe := w.p.von("tx Links.ReplaceAll")
	if len(aufrufe) != 1 || !reflect.DeepEqual(aufrufe[0].args[1], soll) {
		t.Fatalf("%s: Links.ReplaceAll %+v, erwartet %#v", weg.operation, aufrufe, soll)
	}
}

func (weg linkWeg) abgewiesen(t *testing.T, m obj, ort string) {
	t.Helper()
	w, err := weg.lauf(t, m)
	manifestAbgewiesen(t, w, err, weg.operation)
	f, ok := codeVon(err)
	if !ok || f.Ursache == nil {
		t.Fatalf("%s: Ursache fehlt bei %s", weg.operation, ort)
	}
	text := f.Ursache.Error()
	if !strings.Contains(text, ort) || strings.Contains(text+err.Error(), kanarienWert) {
		t.Errorf("%s: Ort %s ohne Eingabewert erwartet, erhalten %s", weg.operation, ort, text)
	}
}

func TestManifestLinksWerte(t *testing.T) {
	for _, weg := range linkWege() {
		weg.erwartet(t, weg.baum(nil), []model.Linkzustand{})
		links := linkBeispiele()
		weg.erwartet(t, weg.baum(links), links)
		for _, status := range []model.Linkstatus{model.LinkComplete, model.LinkPartial} {
			for n := 0; n <= 3; n++ {
				l := linkBeispiele()[:1]
				l[0].Status = status
				l[0].Zielschluessel = l[0].Zielschluessel[:n]
				weg.erwartet(t, weg.baum(l), l)
			}
		}
		a := links[2]
		a.Navigation = "z"
		b := links[2]
		b.Quellschluessel = "id=1"
		a.ZielSet = "NichtBelegt"
		c := links[2]
		c.QuellSet = "products"
		links = append(links, a, b, c)
		weg.erwartet(t, weg.baum(links), links)
	}
}

func TestManifestLinksHerkunft(t *testing.T) {
	for _, weg := range linkWege() {
		l := linkBeispiele()[:1]
		m := weg.baum(l)
		m[weg.fremd] = 7
		e := m[weg.glied].([]any)[0].(obj)
		e["provenance"], e["extra"] = true, nil
		weg.erwartet(t, m, l)
		// Das letzte, auch mit Escape dekodierte Glied zählt.
		raw := schreibe(e)
		m[weg.glied] = []any{roh(`{"st` + esc("u0061") + `tus":null,` + raw[1:])}
		weg.erwartet(t, m, l)
		m[weg.glied] = []any{roh(raw[:len(raw)-1] + `,"st` + esc("u0061") + `tus":null}`)}
		weg.abgewiesen(t, m, weg.glied+"[0]")
		if weg.operation == "Restore" {
			continue
		}
		for _, v := range []any{fehlt, nil, true, 6, obj{}, []any{}, "", kanarienWert} {
			m = weg.baum(l)
			setze(m, "metadata_hash", v)
			weg.abgewiesen(t, m, "metadata_hash")
			delete(m, weg.glied)
			m[weg.fremd] = []any{linkObjekt(l[0])}
			weg.erwartet(t, m, []model.Linkzustand{})
		}
	}
}

func TestManifestLinksForm(t *testing.T) {
	for _, weg := range linkWege() {
		for _, v := range []any{nil, true, 12, obj{}, kanarienWert, []any{}} {
			m := weg.baum(nil)
			m[weg.glied] = v
			weg.abgewiesen(t, m, weg.glied)
		}
		for i := range linkBeispiele() {
			weg.feldformen(t, i)
			weg.ziele(t, i)
		}
		weg.tripeldoppel(t)
		weg.endpunkte(t)
	}
}

func (weg linkWeg) feldformen(t *testing.T, i int) {
	t.Helper()
	ort := fmt.Sprintf("%s[%d]", weg.glied, i)
	for _, v := range []any{nil, true, 123, kanarienWert, []any{}, obj{}} {
		m := weg.baum(linkBeispiele())
		m[weg.glied].([]any)[i] = v
		weg.abgewiesen(t, m, ort)
	}
	for name := range linkObjekt(linkBeispiele()[0]) {
		werte := []any{fehlt, nil, true, 123, "", obj{}}
		if name != "target_typed_keys" {
			werte = append(werte, []any{})
		}
		if name != "navigation" && (name != "target_entity_set" || len(linkBeispiele()[i].Zielschluessel) != 0) {
			werte = append(werte, kanarienWert)
		}
		for _, v := range werte {
			m := weg.baum(linkBeispiele())
			setze(m[weg.glied].([]any)[i].(obj), name, v)
			weg.abgewiesen(t, m, ort)
		}
	}
}

// Je Link steht jeder ungültige Zielwert an allen Positionen, jedes Doppel an jedem Positionspaar.
func (weg linkWeg) ziele(t *testing.T, i int) {
	t.Helper()
	ort := fmt.Sprintf("%s[%d]", weg.glied, i)
	links := linkBeispiele()
	links[i].ZielSet = "Products"
	links[i].Zielschluessel = links[0].Zielschluessel
	for j := range links[i].Zielschluessel {
		werte := []any{nil, true, 123, "", kanarienWert, obj{}, []any{}}
		for _, k := range links[i].Zielschluessel[:j] {
			werte = append(werte, k)
		}
		for _, v := range werte {
			m := weg.baum(links)
			m[weg.glied].([]any)[i].(obj)["target_typed_keys"].([]any)[j] = v
			weg.abgewiesen(t, m, ort)
		}
	}
}

func (weg linkWeg) tripeldoppel(t *testing.T) {
	t.Helper()
	for _, paar := range [][2]int{{0, 1}, {0, 2}, {1, 2}} {
		i, j := paar[0], paar[1]
		links := linkBeispiele()
		links[j] = links[i]
		ort := fmt.Sprintf("%s[%d]", weg.glied, j)
		weg.abgewiesen(t, weg.baum(links), ort)
		links[j].ZielSet = "Categories"
		links[j].Zielschluessel = []string{}
		weg.abgewiesen(t, weg.baum(links), ort)
	}
}

func (weg linkWeg) endpunkte(t *testing.T) {
	t.Helper()
	// Id=2 lebt nur in Products. Allein die Schreibweise des Setnamens entscheidet.
	for _, feld := range []string{"source_entity_set", "target_entity_set"} {
		m := weg.baum(linkBeispiele())
		m[weg.glied].([]any)[0].(obj)[feld] = "products"
		weg.abgewiesen(t, m, weg.glied+"[0]")
	}
	if weg.operation != "Restore" {
		return
	}
	for _, fall := range []struct{ link, tombstone int }{
		{0, 1}, {0, 3}, {0, 0}, {1, 2}, {1, 0}, {2, 0},
	} {
		m := weg.baum(linkBeispiele()[fall.link : fall.link+1])
		eintraege(m)[fall.tombstone].(obj)["deleted"] = true
		weg.abgewiesen(t, m, weg.glied+"[0]")
	}
}

func TestManifestLinksRang(t *testing.T) {
	for _, weg := range linkWege() {
		m := weg.baum(nil)
		m[weg.glied] = nil
		eintraege(m)[3].(obj)["completeness"] = kanarienWert
		weg.abgewiesen(t, m, "entities[3]")
		if weg.operation != "Restore" {
			m["metadata_hash"] = kanarienWert
			weg.abgewiesen(t, m, "entities[3]")
			eintraege(m)[3].(obj)["completeness"] = "complete"
			weg.abgewiesen(t, m, "metadata_hash")
		}
		for _, paar := range [][2]int{{0, 1}, {0, 2}, {1, 2}} {
			m := weg.baum(linkBeispiele())
			liste := m[weg.glied].([]any)
			liste[paar[0]].(obj)["source_typed_key"] = kanarienWert
			liste[paar[1]] = nil
			weg.abgewiesen(t, m, fmt.Sprintf("%s[%d]", weg.glied, paar[0]))
		}
		weg.gleichrangigeFehler(t)
	}
}

func (weg linkWeg) gleichrangigeFehler(t *testing.T) {
	t.Helper()
	felder := []string{"source_entity_set", "source_typed_key", "target_entity_set", "navigation", "status", "target_typed_keys"}
	for i, a := range felder {
		for _, b := range felder[:i] {
			m := weg.baum(linkBeispiele())
			e := m[weg.glied].([]any)[1].(obj)
			e[a], e[b] = nil, nil
			weg.abgewiesen(t, m, weg.glied+"[1]")
		}
	}
}
