package bootstrap

import (
	"slices"

	"github.com/pt9912/odata-recorder/src/adapters/driven/odata/csdl"
	"github.com/pt9912/odata-recorder/src/adapters/driven/odata/csdlv2"
	"github.com/pt9912/odata-recorder/src/adapters/driven/odata/jsoncodec"
	"github.com/pt9912/odata-recorder/src/adapters/driven/odata/jsoncodecv2"
	"github.com/pt9912/odata-recorder/src/adapters/driven/odata/urlparser"
	"github.com/pt9912/odata-recorder/src/adapters/driven/odata/urlparserv2"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
)

// Die zwei Versionen, die der Root kennt (LH-FA-17.a, SPEC-175 Nr. 3); satzTabelle führt je Version einen Eintrag. Außer dieser
// Datei und konfig_version.go nennt keine Datei des Roots eine Version.
const (
	version4 = "4.0"
	version2 = "2.0"
)

// satzVersion4 ist der Satz der Codecs der Version 4.0 (SPEC-139 Nr. 11 b).
func satzVersion4() outbound.CodecSatz {
	return outbound.CodecSatz{
		Version: version4, Metadaten: csdl.New(), Daten: jsoncodec.New(),
		URL:       urlparser.New(urlparser.WithFilter(urlparser.NewFilterLeser())),
		Schreiber: jsoncodec.NewSchreiber(), Eingabe: jsoncodec.NewEingabe(),
	}
}

// satzVersion2 ist der Satz der Codecs der Version 2.0 mit der Lesart von `+` im URL-Leser (plusLeerzeichen, SPEC-173 Nr. 8): der
// Mock liest nur, und es gibt keine Eingabe (SPEC-139 Nr. 11 b, SPEC-174 Nr. 3).
func satzVersion2(plusLeerzeichen bool) outbound.CodecSatz {
	return outbound.CodecSatz{
		Version: version2, Metadaten: csdlv2.New(), Daten: jsoncodecv2.New(),
		URL: urlparserv2.New(urlparserv2.WithFilter(urlparserv2.NewFilterLeser()),
			urlparserv2.WithPlusLeerzeichen(plusLeerzeichen)),
		Schreiber: jsoncodecv2.NewSchreiber(), NurLesend: true,
	}
}

// satzTabelle ist die Tabelle Version → Satz mit genau zwei Einträgen; sie hat keinen Zustand und wird je Aufruf gebildet. Der
// Eintrag 4.0 liefert in einer Tabelle stets denselben Satz, unabhängig vom Dienst; der Eintrag 2.0 bildet je Aufruf einen eigenen
// Satz aus den Einstellungen des Dienstes, aus QueryPlus (leer und space sind Leerzeichen, literal wörtlich, SPEC-175 Nr. 8).
func satzTabelle() map[string]func(Dienst) outbound.CodecSatz {
	satz4 := satzVersion4()
	return map[string]func(Dienst) outbound.CodecSatz{
		version4: func(Dienst) outbound.CodecSatz { return satz4 },
		version2: func(d Dienst) outbound.CodecSatz { return satzVersion2(d.QueryPlus != plusWoertlich) },
	}
}

// etagFuerSatz ist `Dienst.Etag`: ETAG_ENABLED gilt nur für einen Dienst, dessen Satz die Version 4.0 hat; ein Dienst der
// Version 2.0 liefert keinen ETag (SPEC-280 Nr. 2).
func etagFuerSatz(satz outbound.CodecSatz, an bool) bool {
	return an && satz.Version == version4
}

// v2FormFuerSatz meldet, ob eine Fehlerantwort unter dem Root eines Dienstes mit diesem Satz die Form von V2 trägt: allein beim Satz
// der Version 2.0 (SPEC-136 Nr. 8).
func v2FormFuerSatz(satz outbound.CodecSatz) bool {
	return satz.Version == version2
}

// wirksameDienste setzt die Standardwerte für Version und Seitengröße in einer Kopie (SPEC-139 Nr. 2).
func wirksameDienste(dienste []Dienst) []Dienst {
	aus := slices.Clone(dienste)
	for i := range aus {
		if aus[i].Version == "" {
			aus[i].Version = version4
		}
		if aus[i].Version == version2 && aus[i].PageSize == 0 {
			aus[i].PageSize = standardPageSize
		}
	}
	return aus
}

// wahl ist die Wahl des Satzes je Dienst: Dienste trägt in der Reihenfolge der Dienste den Satz der Version des Dienstes, Rueckfall
// den Satz 4.0, den die Konfig von Mock und Import verlangt und der für keinen Dienst gilt (SPEC-139 Nr. 4, 11 b).
type wahl struct {
	Dienste   []outbound.CodecSatz
	Rueckfall outbound.CodecSatz
}

// waehle ist die eine Stelle, an der der Root nach der Version wählt (SPEC-175 Nr. 3). Eine Version ohne Eintrag, der Modus
// hybrid mit einem Dienst der Version 2.0, ein QueryPlus außer leer, space und literal und ein nichtleeres QueryPlus an einem Dienst
// der Version 4.0 sind model.ErrUngueltig (SPEC-139 Nr. 2). Das gilt auch für eine Seitengröße außerhalb des Bereichs oder eine
// gesetzte Seitengröße an Version 4.0. Jeder Dienst erhält einen eigenen Satz aus seiner Version und seinen
// Einstellungen, keiner den eines anderen (SPEC-175 Nr. 6, 8).
func waehle(k Konfiguration) (wahl, error) {
	tabelle := satzTabelle()
	w := wahl{Dienste: make([]outbound.CodecSatz, len(k.Dienste)), Rueckfall: tabelle[version4](Dienst{})}
	for i, d := range k.Dienste {
		bilde, ok := tabelle[d.Version]
		switch {
		case !ok:
			return wahl{}, ungueltig("Version eines Dienstes nicht lieferbar")
		case k.Modus == modusHybrid && d.Version == version2:
			return wahl{}, ungueltig(grundHybrid)
		case d.QueryPlus != "" && d.QueryPlus != plusLeerzeichen && d.QueryPlus != plusWoertlich:
			return wahl{}, ungueltig("QueryPlus eines Dienstes nicht lieferbar")
		case d.QueryPlus != "" && d.Version == version4:
			return wahl{}, ungueltig("QueryPlus " + grundNurV2)
		case d.PageSize < 0 || d.PageSize > maxPageSize:
			return wahl{}, ungueltig("PageSize eines Dienstes nicht lieferbar")
		case d.PageSize != 0 && d.Version == version4:
			return wahl{}, ungueltig("PageSize " + grundNurV2)
		}
		w.Dienste[i] = bilde(d)
	}
	return w, nil
}
