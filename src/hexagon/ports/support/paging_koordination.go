package support

import (
	"context"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// PagingKoordination ordnet die gehaltenen Snapshot-Folgen des Prozesses (SPEC-177 Nr. 6 e/f).
// Mit gewährt f exklusiven Zugriff. Es gibt den Kontextfehler vor Eintritt oder das Ergebnis von f unverändert zurück.
type PagingKoordination interface {
	Mit(ctx context.Context, f func(*model.PagingFolgen) error) error
}
