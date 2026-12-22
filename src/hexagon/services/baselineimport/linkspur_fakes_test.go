package baselineimport_test

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/inbound"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
)

const (
	linkSet         = "Quellen"
	linkZielSet     = "Ziele"
	linkBasis       = "Shop.Basis"
	linkKind        = "Shop.Kind"
	linkGeschwister = "Shop.Geschwister"
	mehr            = "Viele"
	ein             = "Ein"
	linkOp          = "ParseLinkseite"
)

func linkModell() model.ServiceModel {
	props := []model.Property{{Name: "Id", EdmType: "Edm.Int32"}, {Name: "Label", EdmType: "Edm.String", Nullable: true}}
	typen := []model.EntityType{
		{Name: "Shop.Quelle", Keys: []string{"Id"}, Properties: props, NavigationProperties: []model.NavigationProperty{
			{Name: mehr, Target: linkBasis, Collection: true}, {Name: ein, Target: linkBasis},
			{Name: "Bedingt", Target: linkBasis, Collection: true, ReferenzbedingungDeklariert: true},
			{Name: "Ohne", Target: linkBasis}, {Name: "Mehrdeutig", Target: linkBasis}, {Name: "Fremd", Target: linkBasis},
		}},
		{Name: linkBasis, Keys: []string{"Id"}, Properties: props},
		{Name: linkKind, BaseType: linkBasis, Keys: []string{"Id"}, Properties: props},
		{Name: linkGeschwister, BaseType: linkBasis, Keys: []string{"Id"}, Properties: props},
	}
	sets := []model.EntitySet{{Name: linkSet, EntityType: "Shop.Quelle"}, {Name: linkZielSet, EntityType: linkBasis}, {Name: "Andere", EntityType: linkBasis}}
	bindings := []model.NavigationBinding{
		{Set: linkSet, Path: mehr, Target: "Container/" + linkZielSet}, {Set: linkSet, Path: ein, Target: linkZielSet},
		{Set: linkSet, Path: "Bedingt", Target: linkZielSet}, {Set: linkSet, Path: "Mehrdeutig", Target: linkZielSet},
		{Set: linkSet, Path: "Mehrdeutig", Target: "Andere"}, {Set: "Andere", Path: "Fremd", Target: linkZielSet},
	}
	return model.NeuesServiceModel("2.0", []string{"Shop"}, typen, sets, bindings)
}

func linkEnt(typ, key string) model.Entity {
	return ent(typ, key, pw("Id", model.ArtInt32, key), pw("Label", model.ArtString, "normal-"+key))
}

func linkWelt(t *testing.T, komplett bool) (*welt, *bauer) {
	t.Helper()
	w := neu(t)
	w.meta.vorgabe.modell = linkModell()
	w.konfig.Dienste[0].Codecs = &outbound.CodecSatz{Version: "2.0", Metadaten: w.meta, Daten: w.daten, Linkseiten: w.daten}
	b := w.standard()
	query := ""
	if !komplett {
		query = "$top=2"
	}
	b.collection(linkSet, query, seite(linkEnt("Shop.Quelle", "1"), linkEnt("Shop.Quelle", "2")))
	b.collection(linkZielSet, "", seite(linkEnt(linkBasis, "11"), linkEnt(linkKind, "12"), linkEnt(linkGeschwister, "13")))
	b.collection("Andere", "", seite(linkEnt(linkBasis, "99")))
	return w, b
}

func linkZiel(key, typ string) model.Linkziel {
	return model.Linkziel{Schluessel: key, Typ: typ}
}

func teil(name string, status model.Linkstatus, ziele ...model.Linkziel) model.Linkteilbefund {
	return model.Linkteilbefund{Name: name, Status: status, Ziele: ziele}
}

func quelleLink(key string, teile ...model.Linkteilbefund) model.Linkquelle {
	return model.Linkquelle{Schluessel: key, Teilbefunde: teile}
}

func linkSeite(q ...model.Linkquelle) model.Linkseite {
	return model.Linkseite{Quellen: q, Fortsetzung: model.Linkfortsetzung{Art: model.LinkEnde}}
}

func linkMitFolge(s model.Linkseite, url string) model.Linkseite {
	s.Fortsetzung = model.Linkfortsetzung{Art: model.LinkURL, URL: url}
	return s
}

func linkMitAnzahl(s model.Linkseite, n int64) model.Linkseite {
	s.Anzahl = model.Anzahl{Vorhanden: true, Wert: n}
	return s
}

func (b *bauer) linkAufnahme(set, query string, s model.Linkseite, as ...aenderung) model.Exchange {
	e := b.roh("/"+set, query, as...)
	return b.vorgabe(e, datenVorgabe{linkseite: s, seite: seite()})
}

func linkImport(t *testing.T, w *welt) inbound.ImportErgebnis {
	t.Helper()
	r, err := w.importiere(anfrage())
	if err != nil || !r.Neu {
		t.Fatalf("Import neu = %v, Fehler %v", r.Neu, err)
	}
	return r
}

func linkRaw(t *testing.T, w *welt) (map[string]json.RawMessage, []byte) {
	t.Helper()
	if len(w.blobs.writers) == 0 {
		t.Fatal("kein Baseline-Blob")
	}
	raw := w.blobs.writers[len(w.blobs.writers)-1].bytes()
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	return m, raw
}

func linkSoll(key, navigation, status string, ziele []string, exs ...model.Exchange) map[string]any {
	belege := make([]map[string]any, 0, len(exs))
	for _, e := range exs {
		belege = append(belege, map[string]any{"exchange_id": e.ID, "sequence_no": e.SequenceNo, "session_id": e.SessionID})
	}
	return map[string]any{"source_entity_set": linkSet, "source_typed_key": key, "navigation": navigation,
		"target_entity_set": linkZielSet, "status": status, "target_typed_keys": append([]string{}, ziele...), "provenance": belege}
}

func linkPruefeManifest(t *testing.T, w *welt, eintraege ...map[string]any) {
	t.Helper()
	m, _ := linkRaw(t, w)
	if len(eintraege) == 0 {
		if got, ok := m["link_evidence"]; ok {
			t.Errorf("unbekannt mit Manifestglied: %s", got)
		}
		return
	}
	want, err := json.Marshal(eintraege)
	if err != nil || string(m["link_evidence"]) != string(want) {
		t.Errorf("link_evidence %s, erwartet %s (%v)", m["link_evidence"], want, err)
	}
}

func linkAufrufe(t *testing.T, w *welt, exs ...model.Exchange) {
	t.Helper()
	var got []string
	for _, a := range w.p.argsVon(linkOp) {
		got = append(got, a[0].(*strom).ref)
	}
	var want []string
	for _, e := range exs {
		want = append(want, e.ResponseBlob)
	}
	if !slices.Equal(got, want) {
		t.Errorf("Linkseiten gelesen %v, erwartet %v", got, want)
	}
	for _, s := range w.blobs.strome() {
		if s.geschlossen() != 1 {
			t.Errorf("Strom %s %d mal geschlossen", s.ref, s.geschlossen())
		}
	}
}

func linkArgs(ctx context.Context, t *testing.T, w *welt, ex model.Exchange, n int, navs ...model.Linknavigation) {
	t.Helper()
	args := w.p.argsVon(linkOp)
	if n >= len(args) {
		t.Fatalf("Link-Aufruf %d fehlt", n)
	}
	a := args[n]
	if w.p.ctxVon(linkOp)[n] != ctx || !reflect.DeepEqual(a[1], w.meta.vorgabe.modell) ||
		a[2] != linkSet || !reflect.DeepEqual(a[3], navs) || a[4] != w.konfig.MaxCaptureBody {
		t.Errorf("Link-Argumente Aufruf %d: %v", n, a[1:])
	}
	st, ok := a[0].(*strom)
	if !ok || st.ref != ex.ResponseBlob || !slices.Contains(w.blobs.strome(), st) {
		t.Errorf("Link-Aufruf %d: Strom nicht der Open-Strom für %s", n, ex.ID)
	}
	openCtxs := w.p.ctxVon("Blobs.Open")
	gefunden := false
	for i, args := range w.p.argsVon("Blobs.Open") {
		if args[0] == ex.ResponseBlob {
			gefunden = true
			if openCtxs[i] != ctx {
				t.Errorf("Open für %s mit fremdem Kontext", ex.ID)
			}
		}
	}
	if !gefunden {
		t.Errorf("kein Open für %s", ex.ID)
	}
}

func linkNav(name string) model.Linknavigation {
	return model.Linknavigation{Name: name, ZielSet: linkZielSet, Sammlung: name == mehr}
}

func linkMutationSet(w *welt, a func([]model.EntityType, []model.EntitySet, []model.NavigationBinding) ([]model.EntityType, []model.EntitySet, []model.NavigationBinding)) {
	m := w.meta.vorgabe.modell
	ts, ss, bs := a(m.EntityTypes(), m.EntitySets(), m.NavigationBindings())
	w.meta.vorgabe.modell = model.NeuesServiceModel(m.Version(), m.Namespaces(), ts, ss, bs)
}

func linkKeineSchreibungen(t *testing.T, w *welt) {
	t.Helper()
	for _, op := range []string{"IDs.SnapshotID", "Uhr.Now", "Blobs.Begin", "Write", "Commit", "Abort", "Imports.Publish", "Metadaten.SetMetadata"} {
		if n := w.p.anzahl(op); n != 0 {
			t.Errorf("%s %d mal aufgerufen", op, n)
		}
	}
	if n := w.p.verbotenGerufen(); n != 0 {
		t.Errorf("%d verbotene Portaufrufe", n)
	}
}

func linkFolgeQuery(n int) string {
	return fmt.Sprintf("$expand=%s&$skiptoken=%d", mehr, n)
}
