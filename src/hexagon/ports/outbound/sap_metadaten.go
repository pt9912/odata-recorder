package outbound

import (
	"context"
	"io"
)

// MetadatenProjektion liest die angeforderte EDMX-Teilmenge einschließlich ihrer Referenzen (SPEC-171 Nr. 11).
// Der Aufrufer behält den Strom und schließt ihn nach dem Aufruf.
type MetadatenProjektion interface {
	Teilmenge(ctx context.Context, src io.Reader, grenze int64, namen []string) ([]byte, error)
}

// SchluesselListe liefert die geordneten Geschäftsschlüssel als eigene JSON-Bytes (SPEC-198 Nr. 4 b).
type SchluesselListe interface {
	Geschaeftsschluessel(ctx context.Context, namen []string) ([]byte, error)
}
