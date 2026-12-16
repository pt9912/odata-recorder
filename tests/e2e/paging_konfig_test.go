package e2e_test

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func pagingKonfiguration(t *testing.T) {
	for _, quelle := range []string{"Einzelschlüssel", "Datei"} {
		for _, wert := range []string{"1", "1000", "0", "1001"} {
			t.Run(quelle+"/"+wert, func(t *testing.T) {
				basis := t.TempDir()
				daten := filepath.Join(basis, "daten")
				adresse := freierPort(t)
				env := []string{"MODE=mock", "LISTEN=" + adresse, "DATA_DIR=" + daten}
				var schluessel string
				if quelle == "Datei" {
					pfad := filepath.Join(basis, "services.json")
					inhalt := fmt.Sprintf(`[{"id":"e2e","service_root":"/odata","odata_version":"2.0","page_size":%q}]`, wert)
					if err := os.WriteFile(pfad, []byte(inhalt), 0o600); err != nil {
						t.Fatal(err)
					}
					env = append(env, "SERVICES_FILE="+pfad)
					schluessel = "SERVICES_FILE[0].page_size"
				} else {
					env = append(env, "SERVICE_ODATA_VERSION=2.0", "SERVICE_ROOT_PATH=/odata", "SERVICE_PAGE_SIZE="+wert)
					schluessel = "SERVICE_PAGE_SIZE"
				}
				p := startRoh(t, adresse, env)
				if wert == "1" || wert == "1000" {
					p.bereit()
					if code := p.beende(); code != 0 {
						t.Errorf("SIGTERM: Exit %d\nstderr: %s", code, p.fehl)
					}
					return
				}
				p.warteEnde()
				want := "ODR-E2001 " + schluessel + ": Ganzzahl von 1 bis 1000 erwartet"
				if p.exit != 1 || p.aus.String() != "" || strings.TrimSpace(p.fehl.String()) != want {
					t.Errorf("Exit %d, stdout %q, stderr %q, erwartet Exit 1, leeres stdout und %q", p.exit, p.aus, p.fehl, want)
				}
				if _, err := os.Stat(daten); !errors.Is(err, fs.ErrNotExist) {
					t.Errorf("DATA_DIR wurde berührt: Stat meldet %v", err)
				}
			})
		}
	}
}
