package bootstrap_test

import (
	"fmt"
	"testing"

	"github.com/pt9912/odata-recorder/src/bootstrap"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
)

func pruefeLinksatz(t *testing.T, s outbound.CodecSatz, version string) {
	t.Helper()
	vergleicheSatz(t, "Link-Satz", s, version)
	switch version {
	case "4.0":
		if s.Linkseiten != nil {
			t.Errorf("V4 trägt Linkseiten: %T", s.Linkseiten)
		}
	case "2.0":
		if paketVon(s.Linkseiten) != "jsoncodecv2" || any(s.Linkseiten) != any(s.Daten) {
			t.Errorf("V2-Linkleser %T nicht die Instanz von %T", s.Linkseiten, s.Daten)
		}
	}
}

// M3: Tabelle, reale Import-Verdrahtung und Mischbelegungen.
func TestVersionLinknachweis(t *testing.T) {
	for version, s := range bootstrap.SatzTabelle() {
		pruefeLinksatz(t, s, version)
	}
	for _, b := range [][]string{{"4.0"}, {"2.0"}, {"2.0", "4.0"}, {"4.0", "2.0"}, {"2.0", "4.0", "2.0"}} {
		t.Run(fmt.Sprint(b), func(t *testing.T) {
			v, _ := versionBau(t, "record", b, false)
			if len(v.importKfg.Dienste) != len(b) {
				t.Fatalf("Import-Dienste: %v", v.importKfg.Dienste)
			}
			for i, d := range v.importKfg.Dienste {
				if d.Codecs == nil {
					t.Fatalf("Dienst %d ohne Satz", i)
				}
				pruefeLinksatz(t, *d.Codecs, b[i])
			}
		})
	}
}
