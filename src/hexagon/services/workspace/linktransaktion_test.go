package workspace_test

import (
	"context"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
)

const linkSchritt = "tx Links.ReplaceAll"

type linkOperation struct {
	name     string
	schritte []string
}

func linkOperationen() []linkOperation {
	return []linkOperation{
		{"Create", []string{"tx Workspaces.Create", "tx Entities.ReplaceAll", linkSchritt}},
		{"Reset", []string{"tx Workspaces.GetMitInstanz", "tx Entities.ReplaceAll", linkSchritt, "tx Cursors.ResetAll", "tx Workspaces.Advance"}},
		{"Restore", []string{"tx Workspaces.GetMitInstanz", "tx Entities.ReplaceAll", linkSchritt, "tx Workspaces.Advance"}},
	}
}

func (o linkOperation) rufe(ctx context.Context, w *welt) (model.Workspace, error) {
	switch o.name {
	case "Create":
		return w.v.Create(ctx, "bsl-1", "ws-1")
	case "Reset":
		return w.v.Reset(ctx, "ws-1")
	default:
		return w.v.Restore(ctx, "ws-1", "snp-1")
	}
}

func (w *welt) baselineMitLink(id string, es []ent, link model.Linkzustand) {
	b := manifestBaum(id, "svc", es)
	b["link_evidence"] = []any{linkObjekt(link)}
	w.baselineBytes(id, "svc", []byte(schreibe(b)))
	base := w.snaps.baselines[id]
	base.MetadataHash = b["metadata_hash"].(string)
	w.snaps.baselines[id] = base
}

// Der Vorzustand enthält eine andere Navigation. Beim Restore steht in der Baseline ein weiterer
// Befund, den weder ein Snapshot mit Links noch ein alter Snapshot übernehmen darf.
func (o linkOperation) vorbereiten(t *testing.T, belegt bool) (*welt, []model.Linkzustand) {
	t.Helper()
	w := neu(t)
	if o.name != "Create" {
		w.vorbelegen("ws-1", 3)
		w.veraendern("ws-1")
		z := w.st.stand()
		z.links["ws-1"] = []model.Linkzustand{{QuellSet: "Products", Quellschluessel: "Id=1",
			Navigation: "Alt", ZielSet: "Products", Zielschluessel: []string{"Id=99"}, Status: model.LinkPartial}}
		w.st.setze(z)
	}
	link := model.Linkzustand{QuellSet: "Products", Quellschluessel: "Id=1",
		Navigation: "Kategorie", ZielSet: "Categories", Zielschluessel: []string{"Id=1"}, Status: model.LinkComplete}
	if belegt || o.name == "Restore" {
		w.baselineMitLink("bsl-1", standardEnts(), link)
	}
	if o.name == "Restore" {
		link.Navigation, link.ZielSet, link.Status = "Bestellungen", "Orders", model.LinkPartial
		link.Zielschluessel = []string{"Id=7"}
		s := snapshotManifestBaum("svc", snapshotState("ws-1"))
		if belegt {
			s["links"] = []any{linkObjekt(link)}
		}
		w.snapshotBytesAblegen("ws-1", "snp-1", []byte(schreibe(s)))
	}
	if !belegt {
		return w, []model.Linkzustand{}
	}
	return w, []model.Linkzustand{link}
}

func TestLinkbestandDerTransaktion(t *testing.T) {
	for _, o := range linkOperationen() {
		t.Run(o.name, func(t *testing.T) {
			for _, belegt := range []bool{false, true} {
				w, soll := o.vorbereiten(t, belegt)
				for i := 0; i < 2; i++ {
					w.p.leeren()
					_, err := o.rufe(t.Context(), w)
					if i == 1 && o.name == "Create" {
						pruefeCode(t, err, model.CodeE7007, outbound.ErrBereitsVorhanden)
						if w.p.anzahl(linkSchritt) != 0 || !reflect.DeepEqual(w.st.stand().links["ws-1"], soll) {
							t.Fatal("Doppelte Anlage griff auf Links zu")
						}
						continue
					}
					if err != nil {
						t.Fatal(err)
					}
					folge := slices.DeleteFunc(w.p.ops(), func(op string) bool { return !strings.HasPrefix(op, "tx ") })
					if !slices.Equal(folge, o.schritte) || w.p.anzahl(lblTx) != 1 {
						t.Fatalf("Transaktionsfolge %v", w.p.ops())
					}
					args := w.p.von(linkSchritt)[0].args
					if args[0] != "ws-1" || !reflect.DeepEqual(args[1], soll) || !reflect.DeepEqual(w.st.stand().links["ws-1"], soll) {
						t.Fatalf("Linkargumente %v, erwartet ws-1 und %#v", args, soll)
					}
				}
			}
		})
	}
}

// Der Beobachter tritt nach jedem inneren Schritt in die FIFO-Schlange und liest im eigenen
// Transaktionsfenster die gemeinsam veröffentlichten Links, Entities, Cursors und Revision.
func TestLinkfenster(t *testing.T) {
	for _, o := range linkOperationen() {
		for _, punkt := range o.schritte[:len(o.schritte)-1] {
			t.Run(o.name+"/"+punkt, func(t *testing.T) {
				w, links := o.vorbereiten(t, true)
				var beobachtet zustand
				var fertig <-chan error
				w.p.nach = func(op string) {
					if op == punkt {
						fertig = w.st.eindringling(t.Context(), func(outbound.WorkspaceStores) error {
							beobachtet = w.st.stand()
							return nil
						})
					}
				}
				if _, err := o.rufe(t.Context(), w); err != nil {
					t.Fatal(err)
				}
				if fertig == nil {
					t.Fatal("Haltepunkt fehlt")
				}
				if err := <-fertig; err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(beobachtet.links["ws-1"], links) || !zustaendeGleich(beobachtet, w.st.stand()) {
					t.Fatalf("Beobachter sah Teilzustand nach %s", punkt)
				}
			})
		}
	}
}

func TestLinkRollback(t *testing.T) {
	for _, o := range linkOperationen() {
		for i, schritt := range o.schritte {
			for _, fehler := range []string{"Port", "Abbruch", "Panik"} {
				t.Run(o.name+"/"+schritt+"/"+fehler, func(t *testing.T) {
					w, _ := o.vorbereiten(t, true)
					vorher := w.st.stand()
					ctx, abbrechen := context.WithCancel(t.Context())
					defer abbrechen()
					switch fehler {
					case "Port":
						w.p.setzeFehler(schritt, outbound.ErrNichtGefunden)
					case "Abbruch":
						w.p.nach = func(op string) {
							if op == schritt {
								abbrechen()
							}
						}
					case "Panik":
						w.p.setzePanik(schritt, schritt)
					}
					defer func() {
						panik := recover()
						if fehler == "Panik" && panik != schritt || fehler != "Panik" && panik != nil {
							t.Errorf("Panik %v", panik)
						}
						if !zustaendeGleich(vorher, w.st.stand()) {
							t.Error("Teilzustand erhalten")
						}
					}()
					got, err := o.rufe(ctx, w)
					if got != (model.Workspace{}) {
						t.Errorf("Workspace bei Fehler: %+v", got)
					}
					if fehler == "Abbruch" {
						pruefeOhneCode(t, err, context.Canceled)
						return
					}
					code := model.CodeE7001
					if schritt == "tx Workspaces.Create" {
						code = model.CodeE7002
					}
					pruefeCode(t, err, code, outbound.ErrNichtGefunden)
					for _, spaeter := range o.schritte[i+1:] {
						if w.p.anzahl(spaeter) != 0 {
							t.Errorf("Nach Fehler noch %s gerufen", spaeter)
						}
					}
				})
			}
		}
	}
}
