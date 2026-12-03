package model_test

import (
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// TestBlaetternModi (SPEC-177 Nr. 1 b, Nr. 8): die drei Modi tragen den Text der URL und des Kopfes `X-SF-Paging`, klein geschrieben;
// der Nullwert von Blaettern und der ODataURL heißt: nichts angegeben.
func TestBlaetternModi(t *testing.T) {
	for m, want := range map[model.BlaetternModus]string{model.BlaetternOffset: "offset", model.BlaetternSnapshot: "snapshot", model.BlaetternCursor: "cursor"} {
		if string(m) != want {
			t.Errorf("Modus %q, erwartet %q", m, want)
		}
	}
	if (model.Blaettern{}) != (model.ODataURL{}).Blaettern {
		t.Error("der Nullwert der ODataURL trägt ein Blättern")
	}
	if b := (model.Blaettern{}); b.Modus != "" || b.Groesse != 0 || b.Token != "" {
		t.Errorf("Nullwert %+v", b)
	}
	if (model.CollectionAntwort{}).FolgeLink != "" {
		t.Error("der Nullwert der CollectionAntwort trägt einen Folge-Link")
	}
}
