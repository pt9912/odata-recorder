// Package jsoncodecv2 liest OData-V2-JSON-Antworten (Hülle `d`) auf Einzel-Entity- und Collection-Abfragen in typisierte
// Entities (SPEC-172); es ist der Driven Adapter des Ports outbound.ODataCodec für die Version 2.0, liest mit EingabeLeser die
// Client-Bodies (outbound.ODataEingabe, SPEC-172 Nr. 8) und nutzt allein die Standardbibliothek. Das Paket hat einen eigenen Scanner und importiert kein Paket der Version 4 (ADR-0011).
package jsoncodecv2

import (
	"context"
	"errors"
	"io"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// Leser setzt ODataCodec um. Er hat keinen Zustand: gleichzeitige Aufrufe beeinflussen sich nicht.
type Leser struct{}

// New liefert den Leser.
func New() *Leser { return &Leser{} }

// ParseEntity liest die Antwort auf eine Einzel-Entity-Abfrage (SPEC-172).
func (*Leser) ParseEntity(ctx context.Context, src io.Reader, m model.ServiceModel, entitySet string, grenze int64) (model.Entity, error) {
	d, wurzel, err := vorbereiten(ctx, src, m, entitySet, grenze)
	if err != nil {
		return model.Entity{}, err
	}
	e, err := d.einzel(&wurzel)
	if err != nil {
		return model.Entity{}, err
	}
	return e, nil
}

// ParseCollection liest die Antwort auf eine Collection-Abfrage (SPEC-172).
func (*Leser) ParseCollection(ctx context.Context, src io.Reader, m model.ServiceModel, entitySet string, grenze int64) (model.EntitySeite, error) {
	d, wurzel, err := vorbereiten(ctx, src, m, entitySet, grenze)
	if err != nil {
		return model.EntitySeite{}, err
	}
	s, err := d.sammlung(&wurzel)
	if err != nil {
		return model.EntitySeite{}, err
	}
	return s, nil
}

// vorbereiten prüft die Argumente (SPEC-172 Nr. 1, SPEC-126 Nr. 1), liest den Strom und liefert den Baum samt dem Deuter.
func vorbereiten(ctx context.Context, src io.Reader, m model.ServiceModel, entitySet string, grenze int64) (*deuter, knoten, error) {
	if err := pruefeArgumente(ctx, src, m, entitySet, grenze); err != nil {
		return nil, knoten{}, err
	}
	d, err := quellDeuter(ctx, m, entitySet)
	if err != nil {
		return nil, knoten{}, err
	}
	wurzel, err := liesBaum(ctx, src, grenze)
	return d, wurzel, err
}

func pruefeArgumente(ctx context.Context, src io.Reader, m model.ServiceModel, entitySet string, grenze int64) error {
	switch {
	case ctx == nil:
		return errors.Join(model.ErrUngueltig, errors.New("ctx fehlt"))
	case src == nil:
		return errors.Join(model.ErrUngueltig, errors.New("src fehlt"))
	case grenze < 1:
		return errors.Join(model.ErrUngueltig, errors.New("grenze kleiner 1"))
	case entitySet == "":
		return errors.Join(model.ErrUngueltig, errors.New("entitySet fehlt"))
	case m.Version() != "2.0":
		return errors.Join(model.ErrUngueltig, errors.New("das Modell hat nicht die Version 2.0"))
	}
	return nil
}

// quellDeuter prüft den Kontext vor der Auflösung des Quell-Sets.
func quellDeuter(ctx context.Context, m model.ServiceModel, entitySet string) (*deuter, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	d, ok := neuerDeuter(m, entitySet)
	if !ok {
		return nil, &model.DatenFehler{Ursache: model.DatenEntitySet, Ort: entitySet}
	}
	return d, nil
}

func liesBaum(ctx context.Context, src io.Reader, grenze int64) (knoten, error) {
	wurzel, err := lies(ctx, src, grenze)
	if err != nil {
		return knoten{}, err
	}
	if err := ctx.Err(); err != nil {
		return knoten{}, err
	}
	return wurzel, nil
}

// lies liest src bis io.EOF, höchstens grenze+1 Bytes, und liefert den Baum (SPEC-126 Nr. 2 bis 5). Der Kontext wird vor jedem
// Read geprüft; die Bytes eines Reads werden verarbeitet, bevor der Fehler dieses Reads gilt.
func lies(ctx context.Context, src io.Reader, grenze int64) (knoten, error) {
	s := &scanner{}
	puffer := make([]byte, 32<<10)
	var gelesen int64
	for {
		if err := ctx.Err(); err != nil {
			return knoten{}, err
		}
		rest := grenze - gelesen
		want := len(puffer)
		if rest < int64(want) {
			want = int(rest) + 1
		}
		n, err := src.Read(puffer[:want])
		chunk := puffer[:n]
		ueber := int64(n) > rest
		if ueber {
			chunk = chunk[:rest]
		}
		gelesen += int64(len(chunk))
		if u := s.fuettere(chunk); u != "" {
			return knoten{}, &model.DatenFehler{Ursache: u}
		}
		if ueber {
			return knoten{}, &model.DatenFehler{Ursache: model.DatenZuGross}
		}
		switch {
		case err == io.EOF:
			if u := s.ende(); u != "" {
				return knoten{}, &model.DatenFehler{Ursache: u}
			}
			return s.wurzel, nil
		case err != nil:
			return knoten{}, err
		}
	}
}
