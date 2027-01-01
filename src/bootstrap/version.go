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

// satzVersion2 baut den Satz für einen V2-Dienst mit dessen Query-Lesart und Schreibform (SPEC-175 Nr. 8).
// Der Mock nutzt den Eingabeleser und die MERGE-Regeln gemeinsam (SPEC-175 Nr. 3).
func satzVersion2(d Dienst) outbound.CodecSatz {
	return v2Satz(d, false)
}

func v2Satz(d Dienst, mock bool) outbound.CodecSatz {
	var optionen []jsoncodecv2.SchreiberOption
	if d.DateTimeFormat == formatISO8601 {
		optionen = append(optionen, jsoncodecv2.WithISO8601())
	}
	urlOptionen := []urlparserv2.Option{urlparserv2.WithFilter(urlparserv2.NewFilterLeser()),
		urlparserv2.WithPlusLeerzeichen(d.QueryPlus != plusWoertlich), urlparserv2.WithBlaettern()}
	if mock {
		urlOptionen = append(urlOptionen, urlparserv2.WithZeit(), urlparserv2.WithFremdoptionen())
	}
	leser := jsoncodecv2.New()
	metadaten := csdlv2.New()
	schreiber := jsoncodecv2.NewSchreiber(optionen...)
	return outbound.CodecSatz{
		Version: version2, Metadaten: metadaten, Daten: leser, Linkseiten: leser,
		URL: urlparserv2.New(urlOptionen...), Schreiber: schreiber, Eingabe: jsoncodecv2.NewEingabe(),
		Mutation:     outbound.MutationMerge,
		SAPMetadaten: metadaten, Geschaeftsschluessel: schreiber,
	}
}

// satzTabelle ist die Tabelle Version → Satz mit genau zwei Einträgen; sie hat keinen Zustand und wird je Aufruf gebildet. Der
// Eintrag 4.0 liefert in einer Tabelle stets denselben Satz, unabhängig vom Dienst; der Eintrag 2.0 bildet je Aufruf einen eigenen
// Satz mit der Lesart von QueryPlus und der Schreibform aus DateTimeFormat (SPEC-175 Nr. 8).
func satzTabelle() map[string]func(Dienst) outbound.CodecSatz {
	satz4 := satzVersion4()
	return map[string]func(Dienst) outbound.CodecSatz{
		version4: func(Dienst) outbound.CodecSatz { return satz4 },
		version2: satzVersion2,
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

// zeitfensterFuerSatz bindet die Zeitauswahl an die V2-Dienste im Mock (SPEC-178 Nr. 4).
func zeitfensterFuerSatz(modus string, satz outbound.CodecSatz) bool {
	return modus == modusMock && satz.Version == version2
}

// wirksameDienste setzt die Standardwerte je Version in einer Kopie (SPEC-139 Nr. 2).
func wirksameDienste(dienste []Dienst) []Dienst {
	aus := slices.Clone(dienste)
	for i := range aus {
		if aus[i].Version == "" {
			aus[i].Version = version4
		}
		if aus[i].Version == version2 && aus[i].DateTimeFormat == "" {
			aus[i].DateTimeFormat = formatSAP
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

// waehle bestimmt den Codec-Satz je Dienst (SPEC-175 Nr. 3). Sie prüft Version, Modus und die
// Optionen der einzelnen Dienste, bevor Build die Ablage öffnet (SPEC-139 Nr. 2).
func waehle(k Konfiguration) (wahl, error) {
	tabelle := satzTabelle()
	if k.Modus == modusMock {
		tabelle[version2] = func(d Dienst) outbound.CodecSatz { return v2Satz(d, true) }
	}
	w := wahl{Dienste: make([]outbound.CodecSatz, len(k.Dienste)), Rueckfall: tabelle[version4](Dienst{})}
	for i, d := range k.Dienste {
		bilde, ok := tabelle[d.Version]
		switch {
		case !ok:
			return wahl{}, ungueltig("Version eines Dienstes nicht lieferbar")
		case k.Modus == modusHybrid && d.Version == version2:
			return wahl{}, ungueltig(grundHybrid)
		}
		if err := pruefeVersionseinstellungen(d); err != nil {
			return wahl{}, err
		}
		w.Dienste[i] = bilde(d)
	}
	return w, nil
}

// pruefeVersionseinstellungen prüft die typisierten Werte der versionsgebundenen Optionen (SPEC-139 Nr. 2).
func pruefeVersionseinstellungen(d Dienst) error {
	switch {
	case d.QueryPlus != "" && d.QueryPlus != plusLeerzeichen && d.QueryPlus != plusWoertlich:
		return ungueltig("QueryPlus eines Dienstes nicht lieferbar")
	case d.QueryPlus != "" && d.Version == version4:
		return ungueltig("QueryPlus " + grundNurV2)
	case !slices.Contains([]string{"", formatSAP, formatISO8601}, d.DateTimeFormat):
		return ungueltig("DateTimeFormat eines Dienstes nicht lieferbar")
	case d.DateTimeFormat != "" && d.Version == version4:
		return ungueltig("DateTimeFormat " + grundNurV2)
	case d.PageSize < 0 || d.PageSize > maxPageSize:
		return ungueltig("PageSize eines Dienstes nicht lieferbar")
	case d.PageSize != 0 && d.Version == version4:
		return ungueltig("PageSize " + grundNurV2)
	}
	return nil
}
