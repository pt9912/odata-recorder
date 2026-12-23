package baselineimport

import (
	"context"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/inbound"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
)

// CodeVon ist codeVon (SPEC-234 Nr. 4 d): der Code des Fehlers, auch verpackt, sonst ODR-E9001.
func CodeVon(err error) model.Code { return codeVon(err) }

// Hilfen für die externen Tests: die reinen Funktionen des Hashes der Anfrage, der Kanonform, der Ordnung von
// unsupported_features.entities, des Content-Type und der ASCII-Kleinschreibung.

// AnfrageHash ist anfrageHash (SPEC-127 Nr. 3 f).
func AnfrageHash(a inbound.ImportAnfrage) string { return anfrageHash(a) }

// Kanon ist kanon (SPEC-127 Nr. 14); v ist ein Wert aus nil, bool, int, int64, string, []any und map[string]any.
func Kanon(v any) []byte { return kanon(v) }

// VergleicheZeilen ist die Ordnung der Einträge von unsupported_features.entities (SPEC-127 Nr. 14 b); ein
// Eintrag ist (entity_set, name, reason).
func VergleicheZeilen(a, b [3]string) int {
	return vergleicheZeilen(zeile{a[0], a[1], a[2]}, zeile{b[0], b[1], b[2]})
}

// Inhaltstyp ist inhaltstypOK (SPEC-127 Nr. 8 g): h sind die Header der Antwort; medium `application/json` prüft wie bei
// Collection und Entity, jeder andere Wert wie bei Metadaten (ein XML-Typ nach model.XMLTyp).
func Inhaltstyp(h map[string][]string, medium string) (ok, ohneKontext bool) {
	return inhaltstypOK(h, medium != "application/json")
}

// ASCIIKlein ist asciiKlein (SPEC-127 Nr. 8 g, ASCII-klein).
func ASCIIKlein(s string) string { return asciiKlein(s) }

// OptionenPaare ist optionen (SPEC-127 Nr. 8 i, SPEC-162 Nr. 1): je Option der nachsichtig dekodierte Name und der Wert.
func OptionenPaare(raw string) [][2]string {
	var out [][2]string
	for _, o := range optionen(raw) {
		out = append(out, [2]string{o.name, o.wert})
	}
	return out
}

// LiesLinkseite ruft den Seitenleser mit dem gegebenen Cache auf (SPEC-127 Nr. 19 j).
func (i *Importer) LiesLinkseite(ctx context.Context, cache map[string]*model.Linkseite, e model.Exchange, m model.ServiceModel, set string, navs []model.Linknavigation, codec outbound.LinkseitenCodec) (*model.Linkseite, error) {
	return i.liesLinkseite(ctx, cache, e, m, set, navs, codec)
}

// LinkQuery ist die Query-Prüfung der Linkspur (SPEC-127 Nr. 19 b).
func LinkQuery(raw string) ([]string, bool) { return linkquery(raw) }
