package bootstrap

import (
	"bytes"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"unicode/utf8"
)

// maxServicesFile ist die größte lesbare SERVICES_FILE (SPEC-110 Nr. 9).
const maxServicesFile = 1 << 20

// felderDienst sind die Felder eines Eintrags der SERVICES_FILE.
func felderDienst() []string {
	return []string{"id", "service_root", "upstream_url", feldVersion, feldQueryPlus, feldDateTimeFormat, feldPageSize}
}

// liesTLS prüft die Widersprüche der Zertifikatsprüfung (SPEC-110 Nr. 10); ein formal ungültiger
// Wert meldet nur seine Form und nimmt am Zusammenhang nicht teil.
func (p *pruefer) liesTLS(k *Konfiguration) {
	verify, verifyGesetzt, verifyGueltig := p.optionalerWahrheitswert("UPSTREAM_TLS_VERIFY")
	skip, _, skipGueltig := p.optionalerWahrheitswert("UPSTREAM_TLS_INSECURE_SKIP_VERIFY")
	verifyGesetzt = verifyGesetzt && verifyGueltig
	if verifyGueltig && skipGueltig {
		switch {
		case verifyGesetzt && !verify && !skip:
			p.melde("UPSTREAM_TLS_VERIFY", "false braucht UPSTREAM_TLS_INSECURE_SKIP_VERIFY=true")
		case verifyGesetzt && verify && skip:
			p.melde("UPSTREAM_TLS_INSECURE_SKIP_VERIFY", "widerspricht UPSTREAM_TLS_VERIFY=true")
		}
	}
	k.UpstreamTLSVerify = !skip && (!verifyGesetzt || verify)
}

// pruefeCADatei verlangt eine lesbare Datei mit mindestens einem PEM-Zertifikat (SPEC-110 Nr. 11).
func (p *pruefer) pruefeCADatei(k *Konfiguration) {
	if k.UpstreamCAFile == "" {
		return
	}
	roh, err := os.ReadFile(k.UpstreamCAFile)
	switch {
	case err != nil:
		p.melde("UPSTREAM_CA_FILE", "Datei nicht lesbar")
	case !x509.NewCertPool().AppendCertsFromPEM(roh):
		p.melde("UPSTREAM_CA_FILE", "Datei enthält kein PEM-Zertifikat")
	}
}

// liesDienste bildet die Services aus SERVICES_FILE oder den Einzelschlüsseln (SPEC-110 Nr. 9).
func (p *pruefer) liesDienste(k *Konfiguration) {
	pflicht := upstreamPflicht(k)
	datei, hatDatei := p.wert("SERVICES_FILE")
	if hatDatei {
		for _, schluessel := range []string{"SERVICE_ID", "SERVICE_ROOT_PATH", "UPSTREAM_URL", schluesselVersion, schluesselQueryPlus, schluesselDateTimeFormat, schluesselPageSize} {
			if _, gesetzt := p.wert(schluessel); gesetzt {
				p.melde(schluessel, "zugleich mit SERVICES_FILE gesetzt")
			}
		}
		k.Dienste = p.dateiDienste(datei, pflicht)
		p.pruefeDienste(k.Dienste)
		return
	}
	k.Dienste = []Dienst{p.einzelDienst(pflicht)}
}

// upstreamPflicht ist der Grund, den ein fehlender Upstream meldet: derselbe Text `Pflichtfeld fehlt` im Modus record und im
// Modus hybrid bei HYBRID_FALLBACK=enabled (SPEC-110 Nr. 9, 16 f); leer heißt, die URL ist keine Pflicht. Ein ungültiger MODE
// hat keinen Modus und ein ungültiges HYBRID_FALLBACK kein Upstream, also keine Pflicht.
func upstreamPflicht(k *Konfiguration) string {
	if k.Modus == modusRecord || k.Modus == modusHybrid && k.Fallback.Upstream {
		return "Pflichtfeld fehlt"
	}
	return ""
}

func (p *pruefer) einzelDienst(pflicht string) Dienst {
	d := Dienst{ID: "default", Root: "/"}
	if w, ok := p.wert("SERVICE_ID"); ok {
		if !istDienstID(w) {
			p.melde("SERVICE_ID", "1 bis 64 Zeichen aus Buchstaben, Ziffern, ., _ und -")
		} else {
			d.ID = w
		}
	}
	if w, ok := p.wert("SERVICE_ROOT_PATH"); ok {
		if !istRoot(w) {
			p.melde("SERVICE_ROOT_PATH", "muss / sein oder Segmente /a/b ohne abschließenden Schrägstrich")
		} else {
			d.Root = w
		}
	}
	d.UpstreamURL = p.upstreamURL("UPSTREAM_URL", p.env["UPSTREAM_URL"], pflicht)
	w, _ := p.wert(schluesselVersion)
	d.Version = p.liesVersion(schluesselVersion, w)
	plus, _ := p.wert(schluesselQueryPlus)
	d.QueryPlus = p.liesQueryPlus(schluesselQueryPlus, plus, d.Version)
	format, _ := p.wert(schluesselDateTimeFormat)
	d.DateTimeFormat = p.liesDateTimeFormat(schluesselDateTimeFormat, format, d.Version)
	groesse, _ := p.wert(schluesselPageSize)
	d.PageSize = p.liesPageSize(schluesselPageSize, groesse, d.Version)
	return d
}

// upstreamURL prüft eine URL; fehlt sie und ist pflicht nicht leer, meldet sie pflicht als Grund.
func (p *pruefer) upstreamURL(schluessel, wert, pflicht string) string {
	wert = kappe(wert)
	if wert == "" {
		if pflicht != "" {
			p.melde(schluessel, pflicht)
		}
		return ""
	}
	u, ok := normalisiereURL(wert)
	if !ok {
		p.melde(schluessel, "keine absolute http- oder https-URL ohne Zugangsdaten, Query und Fragment")
		return ""
	}
	return u
}

// dateiDienste liest SERVICES_FILE; jede Verletzung ist ein Verstoß, nie der Wert.
func (p *pruefer) dateiDienste(pfad, pflicht string) []Dienst {
	roh, grund := leseBegrenzt(pfad)
	if grund != "" {
		p.melde("SERVICES_FILE", grund)
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(roh))
	var eintraege []json.RawMessage
	if err := dec.Decode(&eintraege); err != nil {
		p.melde("SERVICES_FILE", "kein JSON-Array")
		return nil
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		p.melde("SERVICES_FILE", "Inhalt nach dem Array")
		return nil
	}
	if len(eintraege) == 0 {
		p.melde("SERVICES_FILE", "das Array ist leer")
		return nil
	}
	dienste := make([]Dienst, len(eintraege))
	for i, e := range eintraege {
		dienste[i] = p.dateiEintrag(i, e, pflicht)
	}
	return dienste
}

func leseBegrenzt(pfad string) ([]byte, string) {
	f, err := os.Open(pfad)
	if err != nil {
		return nil, "Datei nicht lesbar"
	}
	defer func() { _ = f.Close() }()
	roh, err := io.ReadAll(io.LimitReader(f, maxServicesFile+1))
	switch {
	case err != nil:
		return nil, "Datei nicht lesbar"
	case len(roh) > maxServicesFile:
		return nil, "Datei größer als 1 MiB"
	case !utf8.Valid(roh):
		return nil, "Datei ist kein UTF-8"
	}
	return roh, ""
}

// dateiEintrag prüft ein Objekt der Datei; ein fehlerhaftes Feld bleibt leer und ist gemeldet,
// ein Feld falschen Typs mit genau einer Zeile (SPEC-110 Nr. 9).
func (p *pruefer) dateiEintrag(i int, roh json.RawMessage, pflicht string) Dienst {
	eintrag := fmt.Sprintf("SERVICES_FILE[%d]", i)
	var felder map[string]json.RawMessage
	if err := json.Unmarshal(roh, &felder); err != nil || felder == nil {
		p.melde(eintrag, "Eintrag ist kein Objekt")
		return Dienst{}
	}
	for name := range felder {
		if !slices.Contains(felderDienst(), name) {
			p.melde(eintrag, "unbekanntes Feld")
		}
	}
	text := func(feld string) (string, bool) {
		return p.liesDienstFeld(eintrag+"."+feld, felder[feld])
	}
	var d Dienst
	if w, ok := text("id"); ok {
		d.ID = p.pflichtfeld(eintrag+".id", w, istDienstID, "1 bis 64 Zeichen aus Buchstaben, Ziffern, ., _ und -")
	}
	if w, ok := text("service_root"); ok {
		d.Root = p.pflichtfeld(eintrag+".service_root", w, istRoot, "muss / sein oder Segmente /a/b ohne abschließenden Schrägstrich")
	}
	if w, ok := text("upstream_url"); ok {
		d.UpstreamURL = p.upstreamURL(eintrag+".upstream_url", w, pflicht)
	}
	if w, ok := text(feldVersion); ok {
		d.Version = p.liesVersion(eintrag+"."+feldVersion, w)
	}
	if w, ok := text(feldQueryPlus); ok {
		d.QueryPlus = p.liesQueryPlus(eintrag+"."+feldQueryPlus, w, d.Version)
	}
	if w, ok := text(feldDateTimeFormat); ok {
		d.DateTimeFormat = p.liesDateTimeFormat(eintrag+"."+feldDateTimeFormat, w, d.Version)
	}
	if w, ok := text(feldPageSize); ok {
		d.PageSize = p.liesPageSize(eintrag+"."+feldPageSize, w, d.Version)
	}
	return d
}

// liesDienstFeld liefert ein optionales Zeichenkettenfeld des Service-Objekts (SPEC-110 Nr. 9).
func (p *pruefer) liesDienstFeld(schluessel string, roh json.RawMessage) (string, bool) {
	if len(roh) == 0 {
		return "", true
	}
	var s *string
	if err := json.Unmarshal(roh, &s); err != nil {
		p.melde(schluessel, "muss eine Zeichenkette sein")
		return "", false
	}
	if s == nil {
		return "", true
	}
	return kappe(*s), true
}

func (p *pruefer) pflichtfeld(schluessel, wert string, gueltig func(string) bool, grund string) string {
	switch {
	case wert == "":
		p.melde(schluessel, "Pflichtfeld fehlt")
	case !gueltig(wert):
		p.melde(schluessel, grund)
	default:
		return wert
	}
	return ""
}

// pruefeDienste meldet doppelte `id` und überlappende Roots (SPEC-110 Nr. 9).
func (p *pruefer) pruefeDienste(dienste []Dienst) {
	for j, d := range dienste {
		for i := 0; i < j; i++ {
			if d.ID != "" && d.ID == dienste[i].ID {
				p.melde(fmt.Sprintf("SERVICES_FILE[%d].id", j), "doppelte id")
			}
			if d.Root != "" && dienste[i].Root != "" && ueberlappen(d.Root, dienste[i].Root) {
				p.melde(fmt.Sprintf("SERVICES_FILE[%d].service_root", j), "überlappt den Root eines anderen Services")
			}
		}
	}
}

// ueberlappen: einer der Roots geht dem anderen an einer Segmentgrenze voraus, oder sie sind gleich.
func ueberlappen(a, b string) bool {
	sa, sb := segmente(a), segmente(b)
	n := min(len(sa), len(sb))
	return slices.Equal(sa[:n], sb[:n])
}

func segmente(root string) []string {
	if root == "/" {
		return nil
	}
	return strings.Split(strings.TrimPrefix(root, "/"), "/")
}
