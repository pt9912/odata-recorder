package baselineimport_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/inbound"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/support"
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

type zeitPortOrt struct {
	typ, property string
	markiert      bool
}

const portTypV4 = "Shop.V4"

func zeitPortWelt(t *testing.T) *welt {
	t.Helper()
	w := neu(t)
	basis := []model.Property{
		{Name: "ZeitKey", EdmType: "Edm.DateTimeOffset", VersatzErhalten: true},
		{Name: "Zeit", EdmType: "Edm.DateTimeOffset", VersatzErhalten: true, Nullable: true},
		{Name: "Legacy", EdmType: "Edm.DateTimeOffset", Nullable: true},
		{Name: "Name", EdmType: "Edm.String", Nullable: true},
	}
	abgeleitet := append(slices.Clone(basis), model.Property{Name: "EigeneZeit", EdmType: "Edm.DateTimeOffset", Nullable: true, VersatzErhalten: true})
	w.meta.vorgabe.modell = model.NeuesServiceModel("2.0", []string{"Shop"},
		[]model.EntityType{
			{Name: typProdukt, Keys: []string{"ZeitKey"}, Properties: basis},
			{Name: typGeschenk, BaseType: typProdukt, Keys: []string{"ZeitKey"}, Properties: abgeleitet},
		},
		[]model.EntitySet{{Name: "Products", EntityType: typProdukt}}, nil)
	return w
}

func portZeit(text, zone string) model.Wert {
	return model.Wert{Art: model.ArtDateTimeOffset, Text: text, Versatz: zone}
}

func zeitPortEntity(ort zeitPortOrt, w model.Wert, fehlt bool) model.Entity {
	e := ent(ort.typ, zeitImportUTC)
	if ort.typ == portTypV4 {
		e.Schluessel = "1"
		e.Properties = append(e.Properties, pw("Id", model.ArtInt32, "1"))
	}
	if ort.typ == typProdukt || ort.typ == typGeschenk {
		if ort.property != "ZeitKey" {
			e.Properties = append(e.Properties, model.PropertyWert{Name: "ZeitKey", Wert: portZeit(zeitImportUTC, "+00:00")})
		}
	}
	if !fehlt {
		e.Properties = append(e.Properties, model.PropertyWert{Name: ort.property, Wert: w})
	}
	return e
}

// zeitPortFall führt die Urteile über die markierte und die übrige Property-Klasse getrennt.
type zeitPortFall struct {
	w                    model.Wert
	markiert, unmarkiert bool
	fehlt                bool
	payload              any
}

func zeitPortFaelle() []zeitPortFall {
	faelle := []zeitPortFall{
		{fehlt: true, markiert: true, unmarkiert: true},
		{w: portZeit("2024-01-02T03:04:05.123Z", ""), unmarkiert: true, payload: "2024-01-02T03:04:05.123Z"},
		{w: model.Wert{Art: model.ArtNull}, markiert: true, unmarkiert: true},
		{w: model.Wert{Art: model.ArtRedigiert}, markiert: true, unmarkiert: true},
	}
	for _, f := range []struct{ utc, zone, lokal string }{
		{zeitImportUTC, "+00:00", "2024-01-02T03:04:05.123456789123+00:00"},
		{zeitImportUTC, "+00:01", "2024-01-02T03:05:05.123456789123+00:01"},
		{zeitImportUTC, "-00:01", "2024-01-02T03:03:05.123456789123-00:01"},
		{zeitImportUTC, "+23:59", "2024-01-03T03:03:05.123456789123+23:59"},
		{zeitImportUTC, "-23:59", "2024-01-01T03:05:05.123456789123-23:59"},
		{"0001-01-01T00:01:00Z", "-00:01", "0001-01-01T00:00:00-00:01"},
		{"9999-12-31T23:58:59.999999999999Z", "+00:01", "9999-12-31T23:59:59.999999999999+00:01"},
	} {
		faelle = append(faelle, zeitPortFall{w: portZeit(f.utc, f.zone), markiert: true, payload: f.lokal})
	}
	for _, zone := range []string{"-00:00", "Z", "00:00", "+0530", "-0530", "+0:00", "+000:00", "+00:0", "+00:000",
		"+00-00", "+0a:00", "-00:a0", "+00:00 ", " +00:00", "+24:00", "-24:00", "+00:60", "-00:60"} {
		faelle = append(faelle, zeitPortFall{w: portZeit(zeitImportUTC, zone)})
	}
	for _, f := range []struct{ utc, zone string }{
		{"", "+00:00"}, {"2024-01-02T03:04Z", "+00:00"}, {"2024-01-02T03:04:05", "+00:00"},
		{"2024-01-02t03:04:05Z", "+00:00"}, {"2024-01-02T03:04:05+00:00", "+00:00"}, {"2024-01-02T03:04:05z", "+00:00"},
		{"2024-02-30T00:00:00Z", "+00:00"}, {"2024-01-02T24:00:00Z", "+00:00"}, {"2024-01-02T00:60:00Z", "+00:00"},
		{"2024-01-02T00:00:60Z", "+00:00"}, {"2024-01-02T00:00:00.0Z", "+00:00"}, {"2024-01-02T00:00:00.1aZ", "+00:00"},
		{"2024-01-02T00:00:00.1234567891234Z", "+00:00"}, {"0000-12-31T23:59:59Z", "+00:00"},
		{"10000-01-01T00:00:00Z", "+00:00"}, {"0001-01-01T00:00:00Z", "-00:01"}, {"9999-12-31T23:59:00Z", "+00:01"},
	} {
		faelle = append(faelle, zeitPortFall{w: portZeit(f.utc, f.zone)})
	}
	for _, f := range []struct {
		art     model.WertArt
		text    string
		payload any
	}{
		{model.ArtString, "Wert", "Wert"}, {model.ArtBoolean, "true", true}, {model.ArtInt32, "7", float64(7)},
		{model.ArtInt64, "17", "17"}, {model.ArtDecimal, "1.5", "1.5"}, {model.ArtGUID, "00000000-0000-0000-0000-000000000001", "00000000-0000-0000-0000-000000000001"},
		{model.ArtDate, "2024-01-02", "2024-01-02"}, {"fremd", "Wert", "Wert"}, {"", "Wert", "Wert"},
	} {
		faelle = append(faelle, zeitPortFall{w: model.Wert{Art: f.art, Text: f.text}, unmarkiert: true, payload: f.payload})
		for _, zone := range []string{"+00:00", "-05:30"} {
			faelle = append(faelle, zeitPortFall{w: model.Wert{Art: f.art, Text: f.text, Versatz: zone}})
		}
	}
	for _, art := range []model.WertArt{model.ArtNull, model.ArtRedigiert} {
		for _, zone := range []string{"+00:00", "-05:30"} {
			faelle = append(faelle, zeitPortFall{w: model.Wert{Art: art, Versatz: zone}})
		}
	}
	return faelle
}

func zeitPortFehler(t *testing.T, w *welt, r inbound.ImportErgebnis, err error, code model.Code, collections, entities int) {
	t.Helper()
	if r != (inbound.ImportErgebnis{}) {
		t.Errorf("Import-Ergebnis bei Fehler: %+v", r)
	}
	for _, op := range []string{"IDs.SnapshotID", "Uhr.Now", "Blobs.Begin", "Write", "Commit", "Abort", "Imports.Publish", "Metadaten.SetMetadata"} {
		if n := w.p.anzahl(op); n != 0 {
			t.Errorf("%s nach Fehler %v: %d Aufrufe", op, err, n)
		}
	}
	for op, want := range map[string]int{"ParseCollection": collections, "ParseEntity": entities, "Blobs.Open": collections + entities + 1, "Close": collections + entities + 1} {
		if n := w.p.anzahl(op); n != want {
			t.Errorf("%s nach Fehler %v: %d Aufrufe, erwartet %d", op, err, n, want)
		}
	}
	if len(w.blobs.writers) != 0 || len(w.imports.m) != 0 {
		t.Error("Fehler hat geschrieben oder veröffentlicht")
	}
	if code == 0 {
		if w.audit.Aufrufe() != 0 {
			t.Error("Audit beim Kontextfehler")
		}
	} else if w.audit.Aufrufe() != 1 || !slices.Equal(w.audit.Eintraege(), []support.Eintrag{fehlgeschlagen(dienstID, "imp-1", code)}) {
		t.Errorf("Audit bei Fehler %v", err)
	}
}

func istZeitPortFehler(err error) bool {
	var f *inbound.Fehler
	return errors.As(err, &f) && f.Code == model.CodeE9001 && f.Status == 500 &&
		errors.Is(err, model.ErrUngueltig) && !errors.Is(err, model.ErrDatenUngueltig) && !errors.Is(err, model.ErrKonflikt)
}

// TestZeitImportUngueltigerPortwert prüft den Versatzvertrag an beiden Leseraufrufen und den wirksamen Properties.
func TestZeitImportUngueltigerPortwert(t *testing.T) {
	orte := []zeitPortOrt{
		{typProdukt, "Zeit", true}, {typGeschenk, "Zeit", true}, {typGeschenk, "EigeneZeit", true},
		{typProdukt, "ZeitKey", true}, {typGeschenk, "ZeitKey", true},
		{typProdukt, "Legacy", false}, {typGeschenk, "Legacy", false}, {typProdukt, "Name", false},
		{typProdukt, "EigeneZeit", false}, {typGeschenk, "Unbekannt", false}, {"Shop.Fremd", "Zeit", false}, {portTypV4, "Zeit", false}, {portTypV4, "Unbekannt", false},
	}
	faelle := zeitPortFaelle()
	for _, collection := range []bool{false, true} {
		for _, ort := range orte {
			for n, f := range faelle {
				t.Run(fmt.Sprintf("%t/%s/%s/%d", collection, ort.typ, ort.property, n), func(t *testing.T) {
					w := zeitPortWelt(t)
					if ort.typ == portTypV4 {
						w.meta.vorgabe.modell = model.NeuesServiceModel("4.0", []string{"Shop"},
							[]model.EntityType{{Name: portTypV4, Keys: []string{"Id"}, Properties: []model.Property{
								{Name: "Id", EdmType: "Edm.Int32"}, {Name: "Zeit", EdmType: "Edm.DateTimeOffset", Nullable: true},
							}}}, []model.EntitySet{{Name: "Products", EntityType: portTypV4}}, nil)
					}
					e := zeitPortEntity(ort, f.w, f.fehlt)
					b := w.standard()
					b.beobachtung("Products", collection, e)
					erlaubt := f.markiert
					if !ort.markiert {
						erlaubt = f.unmarkiert
					}
					if erlaubt {
						mustImport(t, w, anfrage())
						p := entitaeten(manifest(t, w))[0]["payload"].(map[string]any)
						got, vorhanden := p[ort.property]
						genannt := !f.fehlt && f.w.Art != model.ArtRedigiert
						if vorhanden != genannt || got != f.payload {
							t.Errorf("Payload für %+v: %v, vorhanden %t; erwartet %v, vorhanden %t", f.w, got, vorhanden, f.payload, genannt)
						}
						return
					}
					b.beobachtung("Products", !collection, e)
					r, err := w.importiere(anfrage())
					if !istZeitPortFehler(err) {
						t.Errorf("Codec-Wert %+v: %v, erwartet ODR-E9001/500 mit ErrUngueltig", f.w, err)
					}
					if collection {
						zeitPortFehler(t, w, r, err, model.CodeE9001, 1, 0)
					} else {
						zeitPortFehler(t, w, r, err, model.CodeE9001, 0, 1)
					}
				})
			}
		}
	}
}

// TestZeitImportUngueltigerPortwertRang prüft den Fehler derselben Entity vor deren Konflikt und die Verarbeitungsfolge.
func TestZeitImportUngueltigerPortwertRang(t *testing.T) {
	gut := portZeit(zeitImportUTC, "+00:00")
	ort := zeitPortOrt{typProdukt, "Zeit", true}
	for _, ursache := range []model.KonfliktUrsache{model.KonfliktTyp, model.KonfliktWert} {
		for _, weg := range []string{"eine Collection", "Collections", "Entities"} {
			for _, umgekehrt := range []bool{false, true} {
				w := zeitPortWelt(t)
				a := zeitPortEntity(ort, gut, false)
				a.Properties = append(a.Properties, pw("Name", model.ArtString, "Erste"))
				b := zeitPortEntity(ort, portZeit(zeitImportUTC, ""), false)
				b.Properties = append(b.Properties, pw("Name", model.ArtString, "Zweite"))
				if ursache == model.KonfliktTyp {
					b.Typ = typGeschenk
				}
				if umgekehrt {
					slices.Reverse(b.Properties)
				}
				zeitPortRanglauf(t, w, weg, model.CodeE9001, []model.Entity{a, b}, 2, ursache)
			}
			for _, versatzZuerst := range []bool{false, true} {
				w := zeitPortWelt(t)
				a := zeitPortEntity(ort, gut, false)
				a.Properties = append(a.Properties, pw("Name", model.ArtString, "Erste"))
				b := zeitPortEntity(ort, gut, false)
				b.Properties = append(b.Properties, pw("Name", model.ArtString, "Zweite"))
				if ursache == model.KonfliktTyp {
					b.Typ = typGeschenk
				}
				c := zeitPortEntity(ort, portZeit(zeitImportUTC, ""), false)
				c.Schluessel = "2024-01-02T03:04:06Z"
				code := model.CodeE6101
				if versatzZuerst {
					b, c = c, b
					code = model.CodeE9001
				}
				zeitPortRanglauf(t, w, weg, code, []model.Entity{a, b, c}, 2, ursache)
			}
		}
	}
}

func zeitPortRanglauf(t *testing.T, w *welt, weg string, code model.Code, es []model.Entity, fehlerBei int, ursache model.KonfliktUrsache) {
	t.Helper()
	b := w.standard()
	collections, entities := 0, 0
	if weg == "eine Collection" {
		b.collection("Products", "", seite(es...))
		collections = 1
	} else {
		collection := weg == "Collections"
		for _, e := range es {
			b.beobachtung("Products", collection, e)
		}
		if collection {
			collections = fehlerBei
		} else {
			entities = fehlerBei
		}
	}
	b.beobachtung("Products", false, es[0])
	r, err := w.importiere(anfrage())
	if code == model.CodeE9001 {
		if !istZeitPortFehler(err) {
			t.Errorf("%s: %v, erwartet Versatzfehler", weg, err)
		}
	} else {
		var f *inbound.Fehler
		var konflikt *model.KonfliktFehler
		if !errors.As(err, &f) || f.Code != code || f.Status != 422 || !errors.As(err, &konflikt) || konflikt.Ursache != ursache {
			t.Errorf("%s: %v, erwartet Konflikt %s", weg, err, ursache)
		}
	}
	zeitPortFehler(t, w, r, err, code, collections, entities)
}

// TestZeitImportUngueltigerPortwertCodecFehler prüft Daten- und Kontextfehler vor der Erfolgsprüfung sowie die Wiederholung.
func TestZeitImportUngueltigerPortwertCodecFehler(t *testing.T) {
	ort := zeitPortOrt{typProdukt, "Zeit", true}
	gut := zeitPortEntity(ort, portZeit(zeitImportUTC, "+00:00"), false)
	schlecht := zeitPortEntity(ort, portZeit(zeitImportUTC, ""), false)
	datenFehler := &model.DatenFehler{Ursache: model.DatenWert, Ort: "Zeit"}
	for _, collection := range []bool{false, true} {
		for _, f := range []struct {
			err  error
			code model.Code
		}{
			{datenFehler, model.CodeE6101}, {model.ErrUngueltig, model.CodeE9001},
			{outbound.ErrBlobFehlt, model.CodeE3001}, {outbound.ErrBlobBeschaedigt, model.CodeE3001},
			{errors.New("Codec-Fehler"), model.CodeE9001}, {context.Canceled, 0}, {context.DeadlineExceeded, 0},
			{fmt.Errorf("Codec: %w", context.DeadlineExceeded), 0}, {errors.Join(context.Canceled, datenFehler), 0},
		} {
			w := zeitPortWelt(t)
			b := w.standard()
			ex := b.beobachtung("Products", collection, schlecht)
			v := vorgabeFuer(!collection, schlecht)
			v.err = f.err
			b.vorgabe(ex, v)
			b.beobachtung("Products", !collection, gut)
			r, err := w.importiere(anfrage())
			code := f.code
			if code != 0 {
				var port *inbound.Fehler
				if !errors.As(err, &port) || port.Code != code || port.Status != code.Stati()[0] || port.Ursache != f.err {
					t.Errorf("Codec-Fehler %v: %v", f.err, err)
				}
			} else if err != f.err || !ohneCode(err) {
				t.Errorf("Codec-Kontextfehler: %v, erwartet %v", err, f.err)
			}
			if collection {
				zeitPortFehler(t, w, r, err, code, 1, 0)
			} else {
				zeitPortFehler(t, w, r, err, code, 0, 1)
			}
		}
		w := zeitPortWelt(t)
		b := w.standard()
		ex := b.beobachtung("Products", collection, schlecht)
		r, err := w.importiere(anfrage())
		if !istZeitPortFehler(err) || r != (inbound.ImportErgebnis{}) {
			t.Fatalf("Vor Wiederholung: %+v, %v", r, err)
		}
		b.vorgabe(ex, vorgabeFuer(!collection, gut))
		if r := mustImport(t, w, anfrage()); !r.Neu {
			t.Error("Import nach korrigiertem Codec-Wert nicht neu")
		}
	}
}
