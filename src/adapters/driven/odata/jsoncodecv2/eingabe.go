package jsoncodecv2

import (
	"context"
	"errors"
	"io"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// EingabeLeser setzt ODataEingabe für die Version 2.0 um (SPEC-172 Nr. 8, SPEC-180). Er hat keinen Zustand und kein Feld:
// gleichzeitige Aufrufe beeinflussen sich nicht. Er teilt weder Code noch Tabelle mit dem Leser der Version 4.
type EingabeLeser struct{}

// NewEingabe liefert den Leser der Client-Bodies der Version 2.0.
func NewEingabe() *EingabeLeser { return &EingabeLeser{} }

// LeseEntity liest den Body eines POST, MERGE, PATCH oder PUT in der Folge von SPEC-181 Nr. 8 a bis e und SPEC-172 Nr. 8 i:
// Argumente, Kontext, Content-Type, Lesen, Kontext, Deuten. MERGE kommt als EingabePatch an.
func (*EingabeLeser) LeseEntity(ctx context.Context, src io.Reader, contentType []string, m model.ServiceModel, entitySet string, art model.EingabeArt, grenze int64) (model.EntityEingabe, error) {
	d, wurzel, err := eingabeVorbereiten(ctx, src, contentType, m, entitySet, art, grenze)
	if err != nil {
		return model.EntityEingabe{}, err
	}
	e, err := d.eingabe(&wurzel, art)
	if err != nil {
		return model.EntityEingabe{}, err
	}
	return e, nil
}

// eingabeProgrammfehler ist model.ErrUngueltig ohne Code und ohne EingabeFehler (SPEC-180 Nr. 1 a, SPEC-172 Nr. 8 a).
func eingabeProgrammfehler(was string) error { return errors.Join(model.ErrUngueltig, errors.New(was)) }

// eingabeVorbereiten prüft die Argumente, den Kontext und den Content-Type, liest den Strom und liefert den Baum samt dem
// Deuter; src wird erst nach dem Content-Type gelesen.
func eingabeVorbereiten(ctx context.Context, src io.Reader, contentType []string, m model.ServiceModel, entitySet string, art model.EingabeArt, grenze int64) (*deuter, knoten, error) {
	var leer knoten
	switch {
	case ctx == nil:
		return nil, leer, eingabeProgrammfehler("ctx fehlt")
	case src == nil:
		return nil, leer, eingabeProgrammfehler("src fehlt")
	case grenze < 1:
		return nil, leer, eingabeProgrammfehler("grenze kleiner 1")
	case entitySet == "":
		return nil, leer, eingabeProgrammfehler("entitySet fehlt")
	case !art.Gueltig():
		return nil, leer, eingabeProgrammfehler("art unbekannt")
	case m.Version() != "2.0":
		return nil, leer, eingabeProgrammfehler("das Modell hat nicht die Version 2.0")
	}
	d, ok := neuerDeuter(m, entitySet)
	if !ok {
		return nil, leer, eingabeProgrammfehler("entitySet unbekannt oder ohne Typ")
	}
	if err := ctx.Err(); err != nil {
		return nil, leer, err
	}
	if !eingabeContentTypeGueltig(contentType) {
		return nil, leer, &model.EingabeFehler{Ursache: model.EingabeContentType}
	}
	wurzel, err := lies(ctx, &eingabeStrom{src: src}, grenze)
	if err != nil {
		return nil, leer, eingabeLesefehler(err)
	}
	if err := ctx.Err(); err != nil {
		return nil, leer, err
	}
	return d, wurzel, nil
}

// eingabeSrcFehler trägt einen Fehler von src durch lies, damit er vom Fehler des Lesens zu unterscheiden bleibt.
type eingabeSrcFehler struct{ err error }

func (e *eingabeSrcFehler) Error() string { return e.err.Error() }

// eingabeStrom reicht allein Read an src weiter und kennzeichnet jeden Fehler außer io.EOF.
type eingabeStrom struct{ src io.Reader }

func (s *eingabeStrom) Read(p []byte) (int, error) {
	n, err := s.src.Read(p)
	if err != nil && err != io.EOF {
		return n, &eingabeSrcFehler{err: err}
	}
	return n, err
}

// eingabeLesefehler bildet den Fehler des Lesens ab: ein Verstoß des Scanners ist ein EingabeFehler gleichen Namens ohne Ort,
// ein Fehler von src und der Fehler des Kontexts bleiben unverändert.
func eingabeLesefehler(err error) error {
	if f, ok := err.(*eingabeSrcFehler); ok {
		return f.err
	}
	if f, ok := err.(*model.DatenFehler); ok {
		return &model.EingabeFehler{Ursache: model.EingabeUrsache(f.Ursache)}
	}
	return err
}
