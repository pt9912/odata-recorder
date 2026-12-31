package jsoncodecv2_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/adapters/driven/odata/jsoncodecv2"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
)

var _ outbound.SchluesselListe = (*jsoncodecv2.Schreiber)(nil)

func TestGeschaeftsschluessel(t *testing.T) {
	s := jsoncodecv2.NewSchreiber()
	ctx := context.Background()
	for _, fall := range []struct {
		namen []string
		want  string
	}{
		{nil, `{"d":{"businessKeys":[]}}`},
		{[]string{}, `{"d":{"businessKeys":[]}}`},
		{[]string{"key1", "key2"}, `{"d":{"businessKeys":["key1","key2"]}}`},
		{[]string{"Z", "_A", "A2"}, `{"d":{"businessKeys":["Z","_A","A2"]}}`},
	} {
		got, err := s.Geschaeftsschluessel(ctx, fall.namen)
		if err != nil || string(got) != fall.want {
			t.Fatalf("%q: %q, %v", fall.namen, got, err)
		}
		got[0] = '!'
		nochmal, err := s.Geschaeftsschluessel(ctx, fall.namen)
		if err != nil || string(nochmal) != fall.want {
			t.Fatalf("Wiederholung: %q, %v", nochmal, err)
		}
	}
	for _, name := range []string{"", "1Key", "a.b", "A ", "A/B", strings.Repeat("x", 129)} {
		for _, namen := range [][]string{{name, "B"}, {"B", name}} {
			got, err := s.Geschaeftsschluessel(ctx, namen)
			if got != nil || !errors.Is(err, model.ErrUngueltig) {
				t.Errorf("Ungültige Namen %q: %q, %v", namen, got, err)
			}
		}
	}
	abbruch, cancel := context.WithCancel(ctx)
	cancel()
	if got, err := s.Geschaeftsschluessel(abbruch, []string{""}); got != nil || err != context.Canceled {
		t.Errorf("Abbruch: %q, %v", got, err)
	}
}

func TestSchluesselNamenGrenzen(t *testing.T) {
	s := jsoncodecv2.NewSchreiber()
	for _, name := range []string{"_", "Ä", "字2", strings.Repeat("Ä", 128)} {
		got, err := s.Geschaeftsschluessel(context.Background(), []string{name})
		want := `{"d":{"businessKeys":["` + name + `"]}}`
		if err != nil || string(got) != want {
			t.Errorf("%q: %q, %v", name, got, err)
		}
	}
	for _, name := range []string{"9", ".", "a-b", string([]byte{0xff}), strings.Repeat("Ä", 129)} {
		got, err := s.Geschaeftsschluessel(context.Background(), []string{name})
		if got != nil || !errors.Is(err, model.ErrUngueltig) {
			t.Errorf("Ungültiger Name %q: %q, %v", name, got, err)
		}
	}
}

func TestSchluesselAntwortParallel(t *testing.T) {
	s := jsoncodecv2.NewSchreiber()
	los := make(chan struct{})
	antwort := make(chan string, 2)
	for _, name := range []string{"SchluesselA", "SchluesselB"} {
		go func() {
			<-los
			b, err := s.Geschaeftsschluessel(context.Background(), []string{name})
			if err != nil {
				t.Errorf("Name %q: %v", name, err)
			}
			antwort <- string(b)
		}()
	}
	close(los)
	a, b := <-antwort, <-antwort
	wantA := `{"d":{"businessKeys":["SchluesselA"]}}`
	wantB := `{"d":{"businessKeys":["SchluesselB"]}}`
	if (a != wantA || b != wantB) && (a != wantB || b != wantA) {
		t.Errorf("Unerwartete Schlüssellisten %q und %q", a, b)
	}
}
