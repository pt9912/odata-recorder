package mock

import (
	"bytes"
	"context"
	"io"
	"strings"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/inbound"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
)

// metadaten liefert bei V2 mit Typenliste die Projektion, sonst die gespeicherten Bytes (SPEC-198 Nr. 4).
func (m *Mocker) metadaten(ctx context.Context, head bool, d Dienst, s model.Service, liste string) (inbound.Antwort, error) {
	if d.Codecs.SAPMetadaten != nil && liste != "" {
		return m.teilMetadaten(ctx, head, d, s, liste)
	}
	strom, err := m.k.Blobs.Open(ctx, s.MetadataBlob)
	if err != nil {
		return inbound.Antwort{}, abbilden(err, outbound.GegenstandSonstiges)
	}
	return metadatenAntwort(ctx, head, d, strom)
}

// teilMetadaten leiht den Blob an den Leser. Vor der Kopfprobe gehört die Ausgabe dem Aufrufer.
func (m *Mocker) teilMetadaten(ctx context.Context, head bool, d Dienst, s model.Service, liste string) (inbound.Antwort, error) {
	strom, err := m.k.Blobs.Open(ctx, s.MetadataBlob)
	if err != nil {
		return inbound.Antwort{}, abbilden(err, outbound.GegenstandSonstiges)
	}
	b, err := d.Codecs.SAPMetadaten.Teilmenge(ctx, strom, m.k.MaxBytes, strings.Split(liste, ","))
	_ = strom.Close()
	switch {
	case nichtGefunden(err):
		return inbound.Antwort{}, mitCode(model.CodeE6008, err)
	case err != nil:
		return inbound.Antwort{}, abbilden(err, outbound.GegenstandSonstiges)
	}
	return metadatenAntwort(ctx, head, d, io.NopCloser(bytes.NewReader(b)))
}

func metadatenKennzeichen(ctx context.Context, d Dienst) (model.Kopfzeile, error) {
	dar, err := d.Codecs.Schreiber.SchreibeAnzahl(ctx, io.Discard, 0)
	if err != nil {
		return model.Kopfzeile{}, abbilden(err, outbound.GegenstandSonstiges)
	}
	if dar.Kennzeichen.Name == "" || dar.Kennzeichen.Wert == "" {
		return model.Kopfzeile{}, mitCode(model.CodeE9001, nil)
	}
	return dar.Kennzeichen, nil
}

func metadatenAntwort(ctx context.Context, head bool, d Dienst, strom io.ReadCloser) (inbound.Antwort, error) {
	kennzeichen, err := metadatenKennzeichen(ctx, d)
	if err != nil {
		_ = strom.Close()
		return inbound.Antwort{}, err
	}
	medientyp := "application/xml"
	if d.Codecs.SAPMetadaten != nil {
		medientyp = "application/atom+xml"
	}
	if head {
		_ = strom.Close()
		strom = io.NopCloser(strings.NewReader(""))
	}
	return inbound.Antwort{
		Status: 200,
		Header: map[string][]string{
			"Content-Type":   {medientyp},
			kennzeichen.Name: {kennzeichen.Wert},
		},
		Body: strom,
	}, nil
}
