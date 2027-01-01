package sqlite_test

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/adapters/driven/sqlite"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
)

func basisLink() model.Linkzustand {
	return model.Linkzustand{QuellSet: "Products", Quellschluessel: "alt", Navigation: "Bezug",
		ZielSet: "Products", Status: model.LinkComplete, Zielschluessel: []string{"alt"}}
}

func TestLinkBeschaedigt(t *testing.T) {
	ctx := context.Background()
	d := abbruchBasis(t)
	muss := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	muss(d.Entities().Put(ctx, abbruchEntity("w", "neu")))
	for _, spalte := range []string{"source_entity_set", "source_typed_key", "navigation", "target_entity_set", "status", "target_typed_keys_json"} {
		werte := []string{"", string([]byte{0xff})}
		switch spalte {
		case "source_entity_set", "source_typed_key", "target_entity_set":
			werte = append(werte, "unbekannt")
		case "status":
			werte = append(werte, "defekt")
		case "target_typed_keys_json":
			werte = append(werte, "null", "{}", "1", `"alt"`, "[", `[null]`, `[1]`, `[""]`, `["alt","alt"]`, `["neu","alt"]`, `["fremd"]`, `["`+string([]byte{0xff})+`"]`)
		}
		for i, wert := range werte {
			muss(d.Links().ReplaceAll(ctx, "w", []model.Linkzustand{basisLink()}))
			_, err := d.SQL().Exec("PRAGMA ignore_check_constraints = ON")
			muss(err)
			_, err = d.SQL().Exec("UPDATE workspace_links SET "+spalte+" = ?", wert)
			muss(err)
			es, ls, err := d.Links().ListMitLinks(ctx, "w")
			if err != outbound.ErrBeschaedigt || es != nil || ls != nil {
				t.Errorf("%s Fall %d: Fehler %v oder Teilergebnis", spalte, i, err)
			}
		}
	}
	for _, ende := range []string{"Quelle", "Ziel"} {
		for _, aktion := range []string{"DELETE FROM entities", "UPDATE entities SET deleted = 1"} {
			l := basisLink()
			l.Zielschluessel = []string{"neu"}
			muss(d.Entities().ReplaceAll(ctx, "w", []model.EntityState{abbruchEntity("w", "alt"), abbruchEntity("w", "neu")}))
			muss(d.Links().Setze(ctx, "w", l))
			key := "alt"
			if ende == "Ziel" {
				key = "neu"
			}
			_, err := d.SQL().Exec(aktion+" WHERE entity_key = ?", key)
			muss(err)
			es, ls, err := d.Links().ListMitLinks(ctx, "w")
			if err != outbound.ErrBeschaedigt || es != nil || ls != nil {
				t.Errorf("%s %s: Fehler %v oder Teilergebnis", ende, aktion, err)
			}
		}
	}
}

// Der JSON-Decoder ersetzt ungültige Bytes durch U+FFFD. Die ersetzte Form hat hier einen lebenden Endpunkt.
func TestLinkZielUTF8(t *testing.T) {
	ctx := context.Background()
	for _, paar := range [][2]string{{"", ""}, {"", "x"}, {"x", ""}, {"x", "y"}} {
		d := abbruchBasis(t)
		key := paar[0] + string(rune(0xfffd)) + paar[1]
		if err := d.Entities().Put(ctx, abbruchEntity("w", key)); err != nil {
			t.Fatal(err)
		}
		l := basisLink()
		l.Zielschluessel = []string{key}
		if err := d.Links().Setze(ctx, "w", l); err != nil {
			t.Fatal(err)
		}
		if _, ls, err := d.Links().ListMitLinks(ctx, "w"); err != nil || !reflect.DeepEqual(ls, []model.Linkzustand{l}) {
			t.Fatalf("gültiges Ersatzzeichen: %v, %v", ls, err)
		}
		for b := 128; b <= 255; b++ {
			roh := `["` + paar[0] + string([]byte{byte(b)}) + paar[1] + `"]`
			if _, err := d.SQL().Exec("UPDATE workspace_links SET target_typed_keys_json = ?", roh); err != nil {
				t.Fatal(err)
			}
			es, ls, err := d.Links().ListMitLinks(ctx, "w")
			if err != outbound.ErrBeschaedigt || es != nil || ls != nil {
				t.Fatalf("Position %v, Byte %02x: %v oder Teilmenge", paar, b, err)
			}
		}
	}
}

func TestLinkRollback(t *testing.T) {
	ctx := context.Background()
	d := abbruchBasis(t)
	soll := []model.Linkzustand{basisLink()}
	if err := d.Links().ReplaceAll(ctx, "w", soll); err != nil {
		t.Fatal(err)
	}
	pruefe := func() {
		t.Helper()
		es, ls, err := d.Links().ListMitLinks(ctx, "w")
		if err != nil || len(es) != 1 || es[0].Deleted || !reflect.DeepEqual(ls, soll) {
			t.Fatalf("Teilwirkung %+v %+v %v", es, ls, err)
		}
	}
	stop := errors.New("stop")
	for _, panik := range []bool{false, true} {
		func() {
			defer func() {
				if r := recover(); panik && r != stop || !panik && r != nil {
					t.Fatalf("Panik %v", r)
				}
			}()
			err := d.WithWorkspaceTransaction(ctx, func(s outbound.WorkspaceStores) error {
				if err := s.Entities.ReplaceAll(ctx, "w", nil); err != nil {
					return err
				}
				if panik {
					panic(stop)
				}
				return stop
			})
			if !errors.Is(err, stop) {
				t.Fatalf("Fehler %v", err)
			}
		}()
		pruefe()
	}
	for _, op := range []string{"BEFORE DELETE ON workspace_links", "AFTER DELETE ON workspace_links", "BEFORE INSERT ON entities", "AFTER INSERT ON entities", "BEFORE UPDATE ON entities", "AFTER UPDATE ON entities"} {
		if _, err := d.SQL().Exec("CREATE TRIGGER sperre " + op + " BEGIN SELECT RAISE(FAIL,'sperre'); END"); err != nil {
			t.Fatal(err)
		}
		err := d.WithWorkspaceTransaction(ctx, func(s outbound.WorkspaceStores) error {
			e := abbruchEntity("w", "alt")
			e.Deleted = true
			if !strings.Contains(op, "INSERT") && s.Entities.Put(ctx, e) == nil {
				t.Errorf("%s: Put gelungen", op)
			}
			if !strings.Contains(op, "UPDATE") && s.Entities.ReplaceAll(ctx, "w", []model.EntityState{e}) == nil {
				t.Errorf("%s: ReplaceAll gelungen", op)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		pruefe()
		if _, err := d.SQL().Exec("DROP TRIGGER sperre"); err != nil {
			t.Fatal(err)
		}
	}
}

func TestLinkNeustart(t *testing.T) {
	ctx := context.Background()
	d := abbruchBasis(t)
	var pfad, name string
	var nr int
	if err := d.SQL().QueryRow("PRAGMA database_list").Scan(&nr, &name, &pfad); err != nil {
		t.Fatal(err)
	}
	if err := d.WithWorkspaceTransaction(ctx, func(s outbound.WorkspaceStores) error {
		return s.Links.Setze(ctx, "w", basisLink())
	}); err != nil {
		t.Fatal(err)
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	neu := open(t, pfad)
	_, ls, err := neu.Links().ListMitLinks(ctx, "w")
	if err != nil || !reflect.DeepEqual(ls, []model.Linkzustand{basisLink()}) {
		t.Fatalf("Links %v, Fehler %v", ls, err)
	}
	if err := neu.Workspaces().Delete(ctx, "w"); err != nil {
		t.Fatal(err)
	}
	if n := skalar(t, neu.SQL(), "SELECT count(*) FROM workspace_links"); n != "0" {
		t.Fatalf("%s Zeilen nach Delete", n)
	}
}

func linkLesepaar(t *testing.T) (*sqlite.DB, *sqlite.DB) {
	t.Helper()
	d := abbruchBasis(t)
	var nr int
	var name, pfad string
	if err := d.SQL().QueryRow("PRAGMA database_list").Scan(&nr, &name, &pfad); err != nil {
		t.Fatal(err)
	}
	if err := d.Links().Setze(context.Background(), "w", basisLink()); err != nil {
		t.Fatal(err)
	}
	return d, open(t, pfad)
}

// TestLinkSicht legt den Commit auf jeden Kontextaufruf des Lesers.
func TestLinkSicht(t *testing.T) {
	bg := context.Background()
	d, _ := linkLesepaar(t)
	h := neueStufe(0, nil)
	if _, _, err := d.Links().ListMitLinks(h, "w"); err != nil {
		t.Fatal(err)
	}
	var alt, neu int
	for k := 1; k <= h.aufrufe(); k++ {
		leser, schreiber := linkLesepaar(t)
		geschrieben := false
		ctx := neueStufe(k, func() {
			if err := schreiber.Entities().ReplaceAll(bg, "w", []model.EntityState{abbruchEntity("w", "neu")}); err != nil {
				t.Fatal(err)
			}
			geschrieben = true
		})
		es, ls, err := leser.Links().ListMitLinks(ctx, "w")
		if !geschrieben || err != nil || len(es) != 1 {
			t.Fatalf("Stufe %d: geschrieben %v, Fehler %v, Entities %v", k, geschrieben, err, es)
		}
		switch {
		case es[0].EntityKey == "alt" && reflect.DeepEqual(ls, []model.Linkzustand{basisLink()}):
			alt++
		case es[0].EntityKey == "neu" && len(ls) == 0:
			neu++
		default:
			t.Fatalf("Stufe %d: Mischstand %+v %+v", k, es, ls)
		}
	}
	if alt == 0 || neu == 0 {
		t.Fatalf("Haltepunkte alt %d neu %d", alt, neu)
	}
}
