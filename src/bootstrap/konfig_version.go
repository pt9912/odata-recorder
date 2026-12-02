package bootstrap

import "slices"

// schluesselVersion ist der Einzelschlüssel der Version des einen Services (SPEC-110 Nr. 17, SPEC-176), feldVersion das Feld
// desselben Werts je Eintrag der SERVICES_FILE.
const (
	schluesselVersion = "SERVICE_ODATA_VERSION"
	feldVersion       = "odata_version"
)

// schluesselQueryPlus ist der Einzelschlüssel der Lesart von `+` in der Query des einen Services (SPEC-110 Nr. 18, SPEC-324),
// feldQueryPlus das Feld desselben Werts je Eintrag der SERVICES_FILE; plusLeerzeichen und plusWoertlich sind seine zwei Werte.
const (
	schluesselQueryPlus = "SERVICE_QUERY_PLUS"
	feldQueryPlus       = "query_plus"
	plusLeerzeichen     = "space"
	plusWoertlich       = "literal"
)

// Gründe der Verstöße von SPEC-110 Nr. 17 und 18; keiner nennt einen Wert.
const (
	grundVersion   = "Wert nicht in der Aufzählung: " + version4 + ", " + version2
	grundHybrid    = "Modus hybrid für Version " + version2 + " nicht unterstützt"
	grundQueryPlus = "Wert nicht in der Aufzählung: " + plusLeerzeichen + ", " + plusWoertlich
	grundNurV2     = "nur für Version " + version2
)

// liesVersion liefert die wirksame Version zu einem Wert ohne Leerraum am Rand: leer gilt 4.0, 4.0 und 2.0 gelten, jeder andere
// Wert ist ein Verstoß am schluessel und liefert leer, damit er weder als 2.0 noch als 4.0 zählt (SPEC-110 Nr. 17 a und b).
func (p *pruefer) liesVersion(schluessel, wert string) string {
	switch wert {
	case "":
		return version4
	case version4, version2:
		return wert
	}
	p.melde(schluessel, grundVersion)
	return ""
}

// liesQueryPlus liefert den wirksamen Wert der Lesart von `+` zu einem Wert ohne Leerraum am Rand und der wirksamen Version des
// Services (SPEC-110 Nr. 18): ein Wert außer leer, space und literal ist allein der Verstoß der Form; an 2.0 gilt leer als space,
// an 4.0 ist ein gesetzter Wert der Verstoß `nur für Version 2.0` und der wirksame Wert leer; an einer ungültigen Version (leer)
// meldet ein gültiger Wert nichts.
func (p *pruefer) liesQueryPlus(schluessel, wert, version string) string {
	switch {
	case wert != "" && wert != plusLeerzeichen && wert != plusWoertlich:
		p.melde(schluessel, grundQueryPlus)
	case version == version2 && wert == "":
		return plusLeerzeichen
	case version == version2:
		return wert
	case version == version4 && wert != "":
		p.melde(schluessel, grundNurV2)
	}
	return ""
}

// pruefeVersionModus meldet den Modus hybrid mit mindestens einem Service der Version 2.0 als einen Verstoß am Schlüssel MODE,
// gleich wie viele Services V2 sind; bei ungültigem MODE (leer) entfällt die Prüfung (SPEC-110 Nr. 8, 17 b).
func (p *pruefer) pruefeVersionModus(k *Konfiguration) {
	if k.Modus == modusHybrid && slices.ContainsFunc(k.Dienste, func(d Dienst) bool { return d.Version == version2 }) {
		p.melde("MODE", grundHybrid)
	}
}
