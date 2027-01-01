package model_test

import (
	"slices"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

func TestLinkzustandForm(t *testing.T) {
	link := model.Linkzustand{
		QuellSet: "A", Quellschluessel: "q", Navigation: "N", ZielSet: "B",
		Status: model.LinkPartial, Zielschluessel: []string{"z", "a", "aa"},
	}
	for _, links := range [][]model.Linkzustand{nil, {}, {link}} {
		if err := model.ValidateLinkzustaende(links); err != nil {
			t.Fatalf("gültiger Bestand: %v", err)
		}
	}
	if !slices.Equal(link.Zielschluessel, []string{"z", "a", "aa"}) {
		t.Fatal("Validierung sortiert Eingabe um")
	}
	for _, status := range []model.Linkstatus{model.LinkComplete, model.LinkPartial} {
		link.Status = status
		for _, ziele := range [][]string{nil, {}, {"a"}, {"aa", "a"}} {
			link.Zielschluessel = ziele
			if err := model.ValidateLinkzustaende([]model.Linkzustand{link}); err != nil {
				t.Fatalf("gültige Form %s/%v: %v", status, ziele, err)
			}
		}
	}
	linkIdentitaeten(t, link)
	linkFelder(t, link)
	linkZieleUndStatus(t, link)
}

func linkIdentitaeten(t *testing.T, link model.Linkzustand) {
	t.Helper()
	for feld := range 3 {
		zweiter := link
		felder := []*string{&zweiter.QuellSet, &zweiter.Quellschluessel, &zweiter.Navigation}
		*felder[feld] += "X"
		if err := model.ValidateLinkzustaende([]model.Linkzustand{zweiter, link}); err != nil {
			t.Fatalf("verschiedene Tripel an Stelle %d: %v", feld, err)
		}
	}
	anderer := link
	anderer.Navigation += "X"
	for _, ziel := range []string{link.ZielSet, "C"} {
		gleich := link
		gleich.ZielSet = ziel
		gleich.Status = model.LinkComplete
		gleich.Zielschluessel = nil
		for _, links := range [][]model.Linkzustand{{link, gleich, anderer}, {link, anderer, gleich}, {anderer, link, gleich}} {
			linkFehler(t, model.ValidateLinkzustaende(links))
		}
	}
}

func linkFelder(t *testing.T, link model.Linkzustand) {
	t.Helper()
	for feld := range 4 {
		for _, wert := range []string{"", string([]byte{0xff})} {
			falsch := link
			falsch.Zielschluessel = []string{"x"}
			felder := []*string{&falsch.QuellSet, &falsch.Quellschluessel, &falsch.Navigation, &falsch.ZielSet}
			*felder[feld] = wert
			linkFehler(t, model.ValidateLinkzustaende([]model.Linkzustand{falsch}))
			falsch.Status = ""
			linkFehler(t, falsch.ValidateLoese())
		}
	}
	for i := range 3 {
		for _, wert := range []string{"", string([]byte{0xff}), "x"} {
			falsch := link
			falsch.Zielschluessel = []string{"a", "b", "c"}
			falsch.Zielschluessel[i] = wert
			if wert == "x" {
				falsch.Zielschluessel[(i+1)%3] = wert
			}
			linkFehler(t, model.ValidateLinkzustaende([]model.Linkzustand{falsch}))
		}
	}
}

func linkZieleUndStatus(t *testing.T, link model.Linkzustand) {
	t.Helper()
	for _, status := range []model.Linkstatus{"", model.LinkComplete, model.LinkPartial, "fremd"} {
		for _, ziele := range [][]string{nil, {}, {"a"}, {"a", "b"}, {""}, {string([]byte{0xff})}} {
			link.Status, link.Zielschluessel = status, ziele
			vorher := slices.Clone(ziele)
			err := link.ValidateLoese()
			if status == "" && len(ziele) == 1 && ziele[0] == "a" {
				if err != nil {
					t.Fatalf("Lösen: %v", err)
				}
			} else {
				linkFehler(t, err)
			}
			if !slices.Equal(ziele, vorher) {
				t.Fatal("Zielmenge geändert")
			}
			if status == "" || status == "fremd" {
				linkFehler(t, model.ValidateLinkzustaende([]model.Linkzustand{link}))
			}
		}
	}
}

func linkFehler(t *testing.T, err error) {
	t.Helper()
	if err != model.ErrUngueltig {
		t.Fatalf("erwarte wertfreien Formfehler, bekam %v", err)
	}
}
