package bootstrap

import (
	"bytes"
	"context"
	"strings"

	"github.com/pt9912/odata-recorder/src/adapters/driving/httpodata"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
)

// formDienst ist ein Dienst, wie die Fehlerform ihn sieht: sein Root und, nur für einen Dienst mit der Form von V2, der Schreiber
// seines Satzes; nil heißt die gemeinsame Form.
type formDienst struct {
	root      string
	schreiber outbound.ODataSchreiber
}

// fehlerform ist httpodata.Konfig.Fehlerform (SPEC-136 Nr. 8): nil außer im Modus mock mit mindestens einem Dienst, dessen Satz die
// Form von V2 trägt. saetze ist die Wahl je Dienst in der Reihenfolge von dienste. Die Funktion ordnet den Pfad einem Dienst zu wie
// der Mock (SPEC-195 Nr. 4) und liefert für einen Dienst der Form von V2 die Ausgabe von SchreibeFehler seines Schreibers mit ok
// wahr; für jeden anderen Pfad und bei einem Fehler des Schreibers ist ok falsch. SchreibeFehler erhält ctx ohne Abbruch und Frist:
// die Fehlerantwort hängt nicht am Kontext des Starts. Die gelieferte Funktion liest allein ihre Kopie der Dienste und schreibt keinen
// Zustand: gleichzeitige Aufrufe teilen nichts Veränderliches.
func fehlerform(ctx context.Context, modus string, dienste []Dienst, saetze []outbound.CodecSatz) httpodata.Fehlerform {
	if modus != modusMock {
		return nil
	}
	basis := context.WithoutCancel(ctx)
	form := make([]formDienst, len(dienste))
	mitV2 := false
	for i, d := range dienste {
		form[i].root = d.Root
		if v2FormFuerSatz(saetze[i]) {
			form[i].schreiber, mitV2 = saetze[i].Schreiber, true
		}
	}
	if !mitV2 {
		return nil
	}
	return func(pfad string, f model.Fehlerobjekt) ([]byte, model.Darstellung, bool) {
		d, ok := formDienstFuer(form, pfad)
		if !ok || d.schreiber == nil {
			return nil, model.Darstellung{}, false
		}
		var b bytes.Buffer
		dar, err := d.schreiber.SchreibeFehler(basis, &b, f)
		if err != nil {
			return nil, model.Darstellung{}, false
		}
		return b.Bytes(), dar, true
	}
}

// formDienstFuer wählt den Dienst, dessen Root gleich pfad ist oder ihm an einer Segmentgrenze vorausgeht (der Root `/` geht jedem
// Pfad voraus, der mit `/` beginnt), byteweise, bei mehreren den mit dem längsten Root (SPEC-195 Nr. 4).
func formDienstFuer(dienste []formDienst, pfad string) (formDienst, bool) {
	var (
		gewaehlt formDienst
		gefunden bool
	)
	for _, d := range dienste {
		if unterFormRoot(d.root, pfad) && (!gefunden || len(d.root) > len(gewaehlt.root)) {
			gewaehlt, gefunden = d, true
		}
	}
	return gewaehlt, gefunden
}

// unterFormRoot meldet, ob root gleich pfad ist oder ihm an einer Segmentgrenze vorausgeht.
func unterFormRoot(root, pfad string) bool {
	if root == "/" {
		return strings.HasPrefix(pfad, "/")
	}
	return pfad == root || strings.HasPrefix(pfad, root+"/")
}
