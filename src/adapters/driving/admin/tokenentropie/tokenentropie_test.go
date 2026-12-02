//go:build unix

package tokenentropie_test

import (
	"path/filepath"
	"strconv"
	"testing"

	"github.com/pt9912/odata-recorder/src/adapters/driving/admin"
)

// T29 (Nr. 3 a: 256 Bit). Menge: 1000 erzeugte Token; paarweise verschieden, keine der 32 Byte-Positionen konstant
// und keines der 496 Paare von Positionen in allen 1000 Token gleich (fängt Hälfte, Viertel und Spiegel).
// Grenze: Entropie ist nicht beweisbar; der Test fängt Abhängigkeit zwischen Positionen und Konstanten, nicht eine
// schwache, aber unabhängige Quelle. Falsch rot bei gleichverteilten Bytes: 256^-1000 je Position.
func TestEntropieDerPositionen(t *testing.T) {
	const n = 1000
	dir := t.TempDir()
	gesehen := map[string]bool{}
	var toks [][32]byte
	for i := 0; i < n; i++ {
		g, err := admin.LadeToken(filepath.Join(dir, "t"+strconv.Itoa(i)))
		if err != nil {
			t.Fatal(err)
		}
		if gesehen[string(g)] {
			t.Fatalf("Token doppelt: %q", g)
		}
		gesehen[string(g)] = true
		var b [32]byte
		for k := range b {
			v, err := strconv.ParseUint(string(g[2*k:2*k+2]), 16, 8)
			if err != nil {
				t.Fatal(err)
			}
			b[k] = byte(v)
		}
		toks = append(toks, b)
	}
	paare := 0
	for i := 0; i < 32; i++ {
		konstant := true
		for _, tk := range toks {
			if tk[i] != toks[0][i] {
				konstant = false
				break
			}
		}
		if konstant {
			t.Errorf("Position %d in %d Token konstant", i, n)
		}
		for j := i + 1; j < 32; j++ {
			paare++
			gleich := true
			for _, tk := range toks {
				if tk[i] != tk[j] {
					gleich = false
					break
				}
			}
			if gleich {
				t.Errorf("Positionen %d und %d in %d Token stets gleich", i, j, n)
			}
		}
	}
	if paare != 496 {
		t.Fatalf("%d Paare, erwartet 496", paare)
	}
}
