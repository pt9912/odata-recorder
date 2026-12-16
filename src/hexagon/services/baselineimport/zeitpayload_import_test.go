package baselineimport_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/inbound"
)

const zeitImportUTC = "2024-01-02T03:04:05.123456789123Z"

func zeitImportEntity(text, versatz string) model.Entity {
	return ent(typProdukt, "1",
		pw("Id", model.ArtInt32, "1"),
		model.PropertyWert{Name: "Zeit", Wert: model.Wert{Art: model.ArtDateTimeOffset, Text: text, Versatz: versatz}},
		pw("Legacy", model.ArtDateTimeOffset, "2024-02-01T04:05:06Z"),
		pw("Leer", model.ArtNull, ""),
	)
}

func zeitImportWelt(t *testing.T) *welt {
	t.Helper()
	w := neu(t)
	p := []model.Property{
		{Name: "Id", EdmType: "Edm.Int32"}, {Name: "Zeit", EdmType: "Edm.DateTimeOffset", VersatzErhalten: true},
		{Name: "Legacy", EdmType: "Edm.DateTimeOffset"}, {Name: "Leer", EdmType: "Edm.DateTimeOffset", Nullable: true, VersatzErhalten: true},
	}
	w.meta.vorgabe.modell = model.NeuesServiceModel("2.0", []string{"Shop"},
		[]model.EntityType{{Name: typProdukt, Keys: []string{"Id"}, Properties: p}},
		[]model.EntitySet{{Name: "Products", EntityType: typProdukt}}, nil)
	return w
}

// TestZeitImportPayload prüft Nutzdaten und Provenienz mit lokaler ISO-Zeit, bisherigem Zeitpunkt und null.
func TestZeitImportPayload(t *testing.T) {
	faelle := []struct{ versatz, ortszeit string }{
		{"+00:00", "2024-01-02T03:04:05.123456789123+00:00"},
		{"+05:30", "2024-01-02T08:34:05.123456789123+05:30"},
		{"-05:30", "2024-01-01T21:34:05.123456789123-05:30"},
	}
	for _, f := range faelle {
		w := zeitImportWelt(t)
		e := zeitImportEntity(zeitImportUTC, f.versatz)
		b := w.standard()
		b.collection("Products", "", seite(e))
		b.entity("Products", "1", e)
		mustImport(t, w, anfrage())
		payload := `{"Id":1,"Leer":null,"Legacy":"2024-02-01T04:05:06Z","Zeit":"` + f.ortszeit + `"}`
		hash := sha256.Sum256([]byte(payload))
		manifest := w.blobs.writers[0].bytes()
		if !bytes.Contains(manifest, []byte(`"payload":`+payload)) || bytes.Count(manifest, []byte(`"hash":"sha256:`+hex.EncodeToString(hash[:])+`"`)) != 2 {
			t.Errorf("Versatz %s: Payload oder Beitrags-Hash fehlt: %s", f.versatz, manifest)
		}
	}
}

// TestZeitImportKonflikt prüft die Gleichheit der Beobachtungen über Zeitpunkt und Versatz (SPEC-127 Nr. 10).
func TestZeitImportKonflikt(t *testing.T) {
	for _, f := range []struct{ text, versatz string }{
		{zeitImportUTC, "+01:00"},
		{"2024-01-02T03:04:05.223456789123Z", "+00:00"},
		{"2024-01-02T02:04:05.123456789123Z", "+01:00"},
	} {
		w := zeitImportWelt(t)
		b := w.standard()
		erst := b.collection("Products", "", seite(zeitImportEntity(zeitImportUTC, "+00:00")))
		zweit := b.entity("Products", "1", zeitImportEntity(f.text, f.versatz))
		_, err := w.importiere(anfrage())
		var port *inbound.Fehler
		var konflikt *model.KonfliktFehler
		if !errors.As(err, &port) || port.Code != model.CodeE6101 || !errors.As(err, &konflikt) ||
			konflikt.Ursache != model.KonfliktWert || konflikt.Property != "Zeit" || konflikt.Erste != erst.ID || konflikt.Zweite != zweit.ID {
			t.Errorf("Zeit %s %s: %v, erwartet Konflikt an Zeit", f.text, f.versatz, err)
		}
		if len(w.blobs.writers) != 0 || strings.Contains(errText(err), f.versatz) {
			t.Errorf("Konflikt schreibt einen Blob oder nennt den Versatz: %v", err)
		}
	}
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func TestZeitImportUngueltigerPortwert(t *testing.T) {
	w := zeitImportWelt(t)
	w.standard().collection("Products", "", seite(zeitImportEntity(zeitImportUTC, "+24:00")))
	_, err := w.importiere(anfrage())
	var port *inbound.Fehler
	if !errors.As(err, &port) || port.Code != model.CodeE9001 || len(w.blobs.writers) != 0 {
		t.Errorf("ungültiger Zeitwert: %v, %d Blob-Schreiber", err, len(w.blobs.writers))
	}
}
