package workspace_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
)

// Die zweite Anlage kann denselben öffentlich lesbaren Workspace haben. Ihr Bestand unterscheidet
// sich sowohl vom gelesenen Manifest als auch vom Zustand vor der Löschung.
func neueInstanz(t *testing.T, w *welt, andereBasis bool) zustand {
	t.Helper()
	ctx := t.Context()
	repo := w.st.workspaces()
	alt := w.st.stand()
	ws := alt.ws["ws-1"]
	if err := repo.Delete(ctx, ws.ID); err != nil {
		t.Fatal(err)
	}
	if andereBasis {
		ws.BaselineSnapshotID = "bsl-2"
	}
	frisch := ws
	frisch.Revision = 0
	if err := repo.Create(ctx, frisch); err != nil {
		t.Fatal(err)
	}
	for rev := range ws.Revision {
		if _, err := repo.Advance(ctx, ws.ID, rev); err != nil {
			t.Fatal(err)
		}
	}
	if err := (entRepo{w.st, false}).ReplaceAll(ctx, ws.ID, erwarteterState(ws.ID, standardEnts())); err != nil {
		t.Fatal(err)
	}
	w.veraendern(ws.ID)
	z := w.st.stand()
	z.links[ws.ID] = []model.Linkzustand{{QuellSet: "Products", Quellschluessel: "Id=1",
		Navigation: "Neu", ZielSet: "Products", Zielschluessel: []string{"Id=99"}, Status: model.LinkComplete}}
	w.st.setze(z)
	if alt.instanz[ws.ID] == z.instanz[ws.ID] || z.ws[ws.ID] != ws {
		t.Fatal("Aufbau der neuen Instanz")
	}
	return z
}

func pruefeWechsel(t *testing.T, w *welt, got model.Workspace, err error, soll zustand) {
	t.Helper()
	pruefeCode(t, err, model.CodeE7001, outbound.ErrNichtGefunden)
	if got != (model.Workspace{}) || !zustaendeGleich(soll, w.st.stand()) {
		t.Errorf("Ergebnis %+v oder neue Instanz verändert", got)
	}
	zaehler(t, w, map[string]int{
		"Workspaces.GetMitInstanz": 1, "tx Workspaces.GetMitInstanz": 1,
		"tx Entities.ReplaceAll": 0, linkSchritt: 0, "tx Cursors.ResetAll": 0, "tx Workspaces.Advance": 0,
	})
}

func TestWorkspaceInstanzwechsel(t *testing.T) {
	for _, o := range linkOperationen()[1:] {
		t.Run(o.name+"/S11", func(t *testing.T) {
			w, _ := o.vorbereiten(t, true)
			vorher := w.st.stand()
			w.p.setzeFehler("tx Workspaces.GetMitInstanz", errPlatte)
			w.p.setzeFehler("tx Entities.ReplaceAll", outbound.ErrNichtGefunden)
			_, err := o.rufe(t.Context(), w)
			pruefeCode(t, err, model.CodeE9001, errPlatte)
			if w.p.anzahl("tx Entities.ReplaceAll") != 0 || !zustaendeGleich(vorher, w.st.stand()) {
				t.Fatal("S11-Fehler übergangen")
			}
		})
		lesen := "Snapshots.Get"
		if o.name == "Restore" {
			lesen = "Snapshots.GetWorkspace"
		}
		for _, punkt := range []string{"Workspaces.GetMitInstanz", lesen, "Blobs.Open", "Strom.Close"} {
			for _, links := range []bool{false, true} {
				for _, andereBasis := range []bool{false, true} {
					t.Run(fmt.Sprintf("%s/%s/Links=%t/andereBasis=%t", o.name, punkt, links, andereBasis), func(t *testing.T) {
						w, _ := o.vorbereiten(t, links)
						w.baseline("bsl-2", "svc", genEnts(2, 1))
						p := bindePaging(w)
						folgen := pagingFolgenFixture(t, p)
						var soll zustand
						w.p.nach = func(op string) {
							if op == punkt {
								w.p.nach = nil
								soll = neueInstanz(t, w, andereBasis)
							}
						}
						got, err := o.rufe(t.Context(), w)
						pruefeWechsel(t, w, got, err, soll)
						pruefePagingFolgen(t, p, folgen, func(model.PagingFolge) bool { return true })
					})
				}
			}
		}
	}
}

// Der Vergleich verwendet die gesamte Instanznummer. Bei gleicher Nummer darf sich die Revision
// zwischen den Lesungen verändern. Den Fehler von S11 prüft TestFehlerAbbildungJedeStelle.
func TestInstanzvergleich(t *testing.T) {
	werte := []int64{math.MinInt64, -1, 0, 1, 1 + 1<<32, math.MaxInt64}
	for _, o := range linkOperationen()[1:] {
		for _, alt := range werte {
			for _, neu := range werte {
				t.Run(fmt.Sprintf("%s/%d/%d", o.name, alt, neu), func(t *testing.T) {
					w, _ := o.vorbereiten(t, true)
					z := w.st.stand()
					z.instanz["ws-1"] = alt
					w.st.setze(z)
					w.p.nach = func(op string) {
						if op == "Workspaces.GetMitInstanz" {
							z.instanz["ws-1"] = neu
							ws := z.ws["ws-1"]
							ws.Revision++
							z.ws[ws.ID] = ws
							w.st.setze(z)
						}
					}
					got, err := o.rufe(t.Context(), w)
					if alt != neu {
						pruefeWechsel(t, w, got, err, z)
					} else if err != nil || got.Revision != z.ws["ws-1"].Revision+1 {
						t.Errorf("Beständige Instanz: %+v, %v", got, err)
					}
				})
			}
		}
	}
}
