package workspace_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"unicode"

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
		{QuellSet: "Products", Quellschluessel: "Id=2", Navigation: "Zeta", ZielSet: "Products", Status: model.LinkPartial, Zielschluessel: []string{"Id=2", "id=1", "Id=1"}},
		{QuellSet: "Categories", Quellschluessel: "Id=1", Navigation: "Zeta", ZielSet: "Products", Status: model.LinkComplete, Zielschluessel: []string{"Id=1"}},
		{QuellSet: "Products", Quellschluessel: "Id=1", Navigation: "Zeta", ZielSet: "Categories", Status: model.LinkComplete, Zielschluessel: []string{}},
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
	weg.ohneWerte(t, m, err)
	if !strings.Contains(text, ort) {
		t.Errorf("%s: Ort %s ohne Eingabewert erwartet, erhalten %s", weg.operation, ort, text)
	}
}

// Jede Stufe der Fehlerkette bleibt frei von übergebenen Textwerten.
// Die Fixtures trennen Eingabewerte und Ortsangaben.
func (weg linkWeg) ohneWerte(t *testing.T, m obj, err error) {
	t.Helper()
	werte := []string{kanarienWert}
	if hash, ok := m["metadata_hash"].(string); ok && hash != "" {
		werte = append(werte, hash)
	}
	liste, _ := m[weg.glied].([]any)
	for _, eintrag := range liste {
		felder, _ := eintrag.(obj)
		for _, wert := range felder {
			if s, ok := wert.(string); ok && s != "" {
				werte = append(werte, s)
			}
		}
		ziele, _ := felder["target_typed_keys"].([]any)
		for _, ziel := range ziele {
			if s, ok := ziel.(string); ok && s != "" {
				werte = append(werte, s)
			}
		}
	}
	for u := err; u != nil; u = errors.Unwrap(u) {
		for _, wert := range werte {
			if strings.Contains(u.Error(), wert) {
				t.Fatalf("%s: Wert %q im Fehler %q", weg.operation, wert, u)
			}
		}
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
		a.Navigation = "zeta"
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

// Ein einzelnes Zeichen an jeder Stelle beider Wörter. Neben dem gesamten
// ASCII-Bereich stehen alle Unicode-Leerzeichen und die Grenzen der UTF-8-Längen.
func statusAlphabet() []rune {
	zeichen := []rune{0x80, 0x7ff, 0x800, 0xd7ff, 0xe000, 0xfffd, 0xffff, 0x10000, 0x10ffff}
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if r < 128 || unicode.IsSpace(r) {
			zeichen = append(zeichen, r)
		}
	}
	return zeichen
}

func TestManifestLinksStatus(t *testing.T) {
	alphabet := statusAlphabet()
	if len(alphabet) != 156 {
		t.Fatalf("Statusalphabet: %d Zeichen", len(alphabet))
	}
	for _, weg := range linkWege() {
		for _, wort := range []string{"complete", "partial"} {
			t.Run(weg.operation+"/"+wort, func(t *testing.T) {
				m := weg.baum(linkBeispiele()[:1])
				e := m[weg.glied].([]any)[0].(obj)
				abweisen := func(s string) {
					t.Helper()
					e["status"] = s
					weg.abgewiesen(t, m, weg.glied+"[0]")
				}
				for i := 0; i <= len(wort); i++ {
					if i < len(wort) {
						abweisen(wort[:i] + wort[i+1:])
					}
					for _, r := range alphabet {
						abweisen(wort[:i] + string(r) + wort[i:])
						if i < len(wort) && r != rune(wort[i]) {
							abweisen(wort[:i] + string(r) + wort[i+1:])
						}
					}
				}
			})
		}
	}
}

func TestManifestLinksHash(t *testing.T) {
	for _, weg := range linkWege() {
		t.Run(weg.operation, func(t *testing.T) {
			m := weg.baum(linkBeispiele()[:1])
			hash := m["metadata_hash"].(string)
			for i := len("sha256:"); i < len(hash); i++ {
				for _, z := range "0123456789abcdefABCDEF" {
					if rune(hash[i]) != z {
						m["metadata_hash"] = hash[:i] + string(z) + hash[i+1:]
						weg.abgewiesen(t, m, "metadata_hash")
					}
				}
			}
			for i := range "sha256:" {
				m["metadata_hash"] = hash[:i] + "-" + hash[i+1:]
				weg.abgewiesen(t, m, "metadata_hash")
			}
		})
	}
}

// Auch der erste gelöschte Eintrag belegt das Paar aus Set und Schlüssel.
// Der spätere Index entscheidet vor einem Fehler bei der Linkprüfung.
func TestManifestLinksDuplikate(t *testing.T) {
	for _, weg := range linkWege() {
		if weg.operation != "Restore" {
			continue
		}
		for _, links := range [][]model.Linkzustand{nil, linkBeispiele()} {
			for i := range eintraege(weg.baum(links)) {
				for j := range i {
					weg.doppelteEntity(t, links, j, i)
				}
			}
		}
	}
}

func (weg linkWeg) doppelteEntity(t *testing.T, links []model.Linkzustand, i, j int) {
	t.Helper()
	for _, vorher := range []bool{false, true} {
		for _, nachher := range []bool{false, true} {
			m := weg.baum(links)
			es := eintraege(m)
			a, b := es[i].(obj), es[j].(obj)
			b["entity_set"], b["typed_key"] = a["entity_set"], a["typed_key"]
			a["deleted"], b["deleted"] = vorher, nachher
			weg.abgewiesen(t, m, fmt.Sprintf("entities[%d] doppelt", j))
		}
	}
}

// Ein gültiger erster Eintrag ermöglicht ein Tripeldoppel an jeder der
// nächsten drei Stellen. Alle Fehlerklassen treten in beiden Rollen auf.
func TestManifestLinksEintragsrang(t *testing.T) {
	for _, weg := range linkWege() {
		links := linkBeispiele()[:1]
		for _, name := range []string{"Eins", "Zwei", "Drei"} {
			l := links[0]
			l.Navigation = name
			links = append(links, l)
		}
		for i := 1; i < len(links); i++ {
			for j := i + 1; j < len(links); j++ {
				weg.fehlerpaar(t, links, i, j)
			}
		}
	}
}

func (weg linkWeg) fehlerpaar(t *testing.T, links []model.Linkzustand, i, j int) {
	t.Helper()
	m := weg.baum(links)
	liste := m[weg.glied].([]any)
	for _, erster := range linkFehler(links[i], links[0]) {
		for _, zweiter := range linkFehler(links[j], links[0]) {
			liste[i], liste[j] = erster, zweiter
			weg.abgewiesen(t, m, fmt.Sprintf("%s[%d]", weg.glied, i))
		}
	}
}

func linkFehler(l, doppel model.Linkzustand) []any {
	faelle := []any{nil, linkObjekt(doppel)}
	for name := range linkObjekt(l) {
		ohne, leer := linkObjekt(l), linkObjekt(l)
		delete(ohne, name)
		leer[name] = ""
		faelle = append(faelle, ohne, leer)
	}
	for name, wert := range map[string]any{
		"source_typed_key":  kanarienWert,
		"target_typed_keys": []any{"Id=2", kanarienWert},
	} {
		e := linkObjekt(l)
		e[name] = wert
		faelle = append(faelle, e)
	}
	e := linkObjekt(l)
	e["target_typed_keys"] = []any{"Id=1", "Id=1"}
	return append(faelle, e)
}
