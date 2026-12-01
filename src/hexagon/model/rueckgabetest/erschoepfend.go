package rueckgabetest

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// folgenParallel ruft f mit jeder Folge der Länge 0 bis n über den Symbolen (die Folge als Text, ihre Symbole aneinandergehängt), je erstes Symbol in einer
// Goroutine, und liefert die Zahl der Folgen; f ist nebenläufig aufrufbar.
func folgenParallel(symbole []string, n int, f func(s string)) int64 {
	var gezaehlt atomic.Int64
	f("")
	gezaehlt.Add(1)
	var wg sync.WaitGroup
	for _, erstes := range symbole {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var c int64
			var rek func(buf []byte, tiefe int)
			rek = func(buf []byte, tiefe int) {
				f(string(buf))
				c++
				if tiefe == n {
					return
				}
				for _, s := range symbole {
					rek(append(buf, s...), tiefe+1)
				}
			}
			rek([]byte(erstes), 1)
			gezaehlt.Add(c)
		}()
	}
	wg.Wait()
	return gezaehlt.Load()
}

// SummeHoch ist 1 + k + k² + … + kⁿ, die Zahl der Folgen der Länge 0 bis n über k Symbolen.
func SummeHoch(k, n int) int64 {
	var s, p int64 = 0, 1
	for i := 0; i <= n; i++ {
		s += p
		p *= int64(k)
	}
	return s
}

// Erschoepfend vergleicht model.LiesRueckgabe mit dem Orakel für jede Folge von rahmen(s), s jede Folge der Länge 0 bis n über den Symbolen, je erstes Symbol in
// einer Goroutine; meldet höchstens zehn Abweichungen und liefert die Zahl der Folgen und je Ergebnis des Orakels die Zahl der Fälle.
func Erschoepfend(t *testing.T, symbole []string, n int, rahmen func(s string) []string) (int64, [3]int64) {
	t.Helper()
	var fehler atomic.Int64
	var ergebnisse [3]atomic.Int64
	gezaehlt := folgenParallel(symbole, n, func(s string) {
		zeilen := rahmen(s)
		got := model.LiesRueckgabe(zeilen)
		soll := OrakelZeilen(zeilen)
		ergebnisse[soll].Add(1)
		if got != soll && fehler.Add(1) <= 10 {
			t.Errorf("%q: %d, Orakel %d", zeilen, got, soll)
		}
	})
	return gezaehlt, [3]int64{ergebnisse[0].Load(), ergebnisse[1].Load(), ergebnisse[2].Load()}
}
