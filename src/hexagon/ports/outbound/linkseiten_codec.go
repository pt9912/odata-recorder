package outbound

import (
	"context"
	"io"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// LinkseitenCodec liest eine aufgezeichnete Linkseite gegen die gebundenen Navigationen des Modells (SPEC-127 Nr. 19 j/k).
type LinkseitenCodec interface {
	ParseLinkseite(ctx context.Context, src io.Reader, m model.ServiceModel, quellSet string, navigationen []model.Linknavigation, grenze int64) (model.Linkseite, error)
}
