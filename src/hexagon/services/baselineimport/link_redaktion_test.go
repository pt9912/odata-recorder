package baselineimport_test

import (
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// TestImportGeschwaerzterLink (LH-FA-14.a *Redaction und Import*, SPEC-115 Nr. 4): eine Kette, deren Folge-Link den Marker nur
// als Teil trägt, endet wie dieselbe Kette mit dem Wert im Link: der Marker ändert den Match-Key der Folgeseite nicht, mit
// `&` und mit `;`, gleich ob die Folgeseite als `key_redacted` aufgezeichnet ist.
func TestImportGeschwaerzterLink(t *testing.T) {
	m := model.Marker
	faelle := 0
	for _, trenner := range []string{"&", ";"} {
		for _, keyRedigiert := range []bool{false, true} {
			var enden []string
			var seiten []int
			for _, wert := range []string{"S3CR3T-7f", m} {
				w := neu(t)
				w.konfig.Regeln.RedactQueryParams = []string{"token"}
				b := w.standard()
				b.collection("Products", "", mitLink(seite(produkt(1, "P1", "1")), "Products?$skiptoken=1"+trenner+"token="+wert))
				b.collection("Products", "$skiptoken=1"+trenner+"token="+m, seite(produkt(2, "P2", "1")),
					func(e *model.Exchange) { e.KeyRedacted = keyRedigiert })
				mustImport(t, w, anfrage())
				status, grund, ketten := ketteVon(t, w)
				enden = append(enden, status+" "+grund+" "+endeVon(ketten[0]))
				seiten = append(seiten, len(ketten[0]["pages"].([]any)))
				faelle++
			}
			soll, sollSeiten := "complete kette_belegt proven", 2
			if keyRedigiert {
				soll, sollSeiten = "partial kette_nicht_belegt key_redacted", 1
			}
			if enden[0] != enden[1] || enden[1] != soll || seiten[1] != sollSeiten || seiten[0] != sollSeiten {
				t.Errorf("%q key_redacted %v: %q mit %v Seiten, erwartet %q mit %d", trenner, keyRedigiert, enden, seiten, soll, sollSeiten)
			}
		}
	}
	if faelle != 8 {
		t.Errorf("%d Fälle", faelle)
	}
}
