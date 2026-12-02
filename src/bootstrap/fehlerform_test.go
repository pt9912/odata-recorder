package bootstrap_test

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/pt9912/odata-recorder/src/adapters/driving/httpodata"
	"github.com/pt9912/odata-recorder/src/bootstrap"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// v2FormSoll ist die Form von V2 zum Code (SPEC-172 Nr. 6 e), aus dem Vertrag abgeschrieben: `code`, `message` mit `lang` `de` und
// `value`, kein `target`.
func v2FormSoll(c model.Code) string {
	return `{"error":{"code":"` + c.String() + `","message":{"lang":"de","value":"` + c.Message() + `"}}}`
}

// v2Darstellung ist der Kopf der Form von V2 (SPEC-172 Nr. 6 g).
func v2Darstellung() model.Darstellung {
	return model.Darstellung{ContentType: "application/json;charset=utf-8", Kennzeichen: model.Kopfzeile{Name: "DataServiceVersion", Wert: "2.0"}}
}

// formErgebnis ist, was die Funktion zu einem Aufruf liefert.
type formErgebnis struct {
	body string
	d    model.Darstellung
	ok   bool
}

func rufeForm(f httpodata.Fehlerform, pfad string, o model.Fehlerobjekt) formErgebnis {
	b, d, ok := f(pfad, o)
	return formErgebnis{string(b), d, ok}
}

// formAuf ist die Funktion des Root zu den Diensten (Root, Version) im Modus mock; sie muss gesetzt sein. Der Kontext des Starts ist
// beim Aufruf schon abgebrochen: die Form hängt nicht an ihm.
func formAuf(t *testing.T, dienste ...[2]string) httpodata.Fehlerform {
	t.Helper()
	ds := make([]bootstrap.Dienst, len(dienste))
	for i, d := range dienste {
		ds[i] = bootstrap.Dienst{ID: fmt.Sprintf("s%d", i), Root: d[0], Version: d[1]}
	}
	start, abbruch := context.WithCancel(context.Background())
	abbruch()
	f, err := bootstrap.Fehlerform(start, "mock", ds)
	if err != nil || f == nil {
		t.Fatalf("Fehlerform zu %v: %v, gesetzt %v", dienste, err, f != nil)
	}
	return f
}

// formFall ist ein Pfad an einer Belegung und ob die Form von V2 gilt.
type formFall struct {
	name, pfad string
	v2         bool
}

// formBelegung ist eine Belegung der Dienste mit ihren Fällen (G6).
type formBelegung struct {
	dienste [][2]string
	faelle  []formFall
}

// formBelegungen sind die Elemente der Zuordnung von SPEC-195 Nr. 4: Pfad gleich dem Root, darunter, Präfix ohne Segmentgrenze,
// über dem Root, Root `/`, ein V4-Service daneben, kein Service, leerer Pfad, Pfad ohne führenden `/`, der längste Root je Seite.
func formBelegungen() []formBelegung {
	return []formBelegung{
		{[][2]string{{"/v2/a", "2.0"}, {"/v4", "4.0"}}, []formFall{
			{"gleich dem Root", "/v2/a", true}, {"darunter", "/v2/a/Products(1)", true}, {"Segment leer darunter", "/v2/a/", true},
			{"Präfix ohne Segmentgrenze", "/v2/ab", false}, {"über dem Root", "/v2", false},
			{"V4 daneben, gleich", "/v4", false}, {"V4 daneben, darunter", "/v4/Products", false},
			{"kein Service", "/x", false}, {"leer", "", false}, {"ohne führenden /", "v2/a", false},
			{"Schreibweise", "/V2/a", false}, {"Escape", "/v2%2Fa", false},
		}},
		{[][2]string{{"/", "2.0"}}, []formFall{
			{"Root / gleich", "/", true}, {"Root / darunter", "/x/y", true}, {"Root / leer", "", false},
			{"Root / ohne führenden /", "x", false}, {"Root / Stern", "*", false},
		}},
		{[][2]string{{"/", "4.0"}, {"/v2", "2.0"}}, []formFall{
			{"längster V2 unter /", "/v2/x", true}, {"/ als V4", "/y", false},
		}},
		{[][2]string{{"/a", "4.0"}, {"/a/b", "2.0"}}, []formFall{
			{"längster V2", "/a/b/c", true}, {"kürzerer V4", "/a/c", false}, {"V4 gleich", "/a", false},
		}},
		{[][2]string{{"/a/b", "4.0"}, {"/a", "2.0"}}, []formFall{
			{"längster V4", "/a/b/c", false}, {"kürzerer V2", "/a/c", true}, {"V2 gleich", "/a", true},
		}},
	}
}

// TestFehlerformZuordnung hält G6 (SPEC-136 Nr. 8, SPEC-195 Nr. 4): je Fall der Belegungen trägt genau ein Pfad unter dem Root eines
// V2-Service die Form von V2, jeder andere ok falsch ohne Body.
func TestFehlerformZuordnung(t *testing.T) {
	obj, err := model.NeuesFehlerobjekt(model.CodeE6008)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, b := range formBelegungen() {
		f := formAuf(t, b.dienste...)
		for _, fall := range b.faelle {
			n++
			soll := formErgebnis{}
			if fall.v2 {
				soll = formErgebnis{v2FormSoll(model.CodeE6008), v2Darstellung(), true}
			}
			if got := rufeForm(f, fall.pfad, obj); got != soll {
				t.Errorf("%v %s (%q): %+v, erwartet %+v", b.dienste, fall.name, fall.pfad, got, soll)
			}
		}
	}
	zaehle(t, "Fälle der Zuordnung", n, 12+5+2+3+3)
}

// TestFehlerformJeCode hält G7: für jeden Code ist der Body die Form von V2 mit Code und Meldung des Codes, ohne `target`, mit dem
// Kopf von V2; ein Objekt, das der Schreiber abweist, ergibt ok falsch (SPEC-136 Nr. 8, SPEC-168 Nr. 5 f).
func TestFehlerformJeCode(t *testing.T) {
	f := formAuf(t, [2]string{"/v2", "2.0"}, [2]string{"/v4", "4.0"})
	codes := model.AlleCodes()
	zaehle(t, "Codes", len(codes), 41)
	for _, c := range codes {
		obj, err := model.NeuesFehlerobjekt(c)
		if err != nil {
			t.Fatal(err)
		}
		if got, soll := rufeForm(f, "/v2/Products", obj), (formErgebnis{v2FormSoll(c), v2Darstellung(), true}); got != soll {
			t.Errorf("%v: %+v, erwartet %+v", c, got, soll)
		}
		fremd := obj
		fremd.Error.Target = "anders"
		if got := rufeForm(f, "/v2/Products", fremd); got != (formErgebnis{}) {
			t.Errorf("%v mit fremdem target: %+v, erwartet ok falsch", c, got)
		}
	}
}

// TestFehlerformJeModus hält G5 und N1 am Root: Build und Hochfahren in den Modi record, replay, mock und hybrid mit den Belegungen
// {4.0}, {2.0} und {4.0, 2.0} (hybrid nur ohne 2.0, SPEC-110 Nr. 17 b); gesetzt ist die Funktion allein im Modus mock mit einem
// V2-Service, und sie ordnet die Pfade dieses Prozesses zu.
func TestFehlerformJeModus(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	obj, err := model.NeuesFehlerobjekt(model.CodeE6008)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, b := range [][]string{{"4.0"}, {"2.0"}, {"4.0", "2.0"}} {
		for _, modus := range versionModi(b) {
			n++
			v := neuVersionHaken()
			h, err := lauf(ctx, t, versionKonfig(t.TempDir(), modus, b), nil, v.bauteile())
			if err != nil {
				t.Fatalf("Modus %s, Belegung %v: Hochfahren: %v", modus, b, err)
			}
			v.mu.Lock()
			f := v.server.Fehlerform
			v.mu.Unlock()
			if gesetzt := f != nil; gesetzt != (modus == "mock" && mitV2(b)) {
				t.Errorf("Modus %s, Belegung %v: Fehlerform gesetzt %v", modus, b, gesetzt)
			}
			if f != nil {
				for i, version := range b {
					soll := formErgebnis{}
					if version == "2.0" {
						soll = formErgebnis{v2FormSoll(model.CodeE6008), v2Darstellung(), true}
					}
					if got := rufeForm(f, fmt.Sprintf("/s%d/Products", i), obj); got != soll {
						t.Errorf("Belegung %v, Dienst s%d: %+v, erwartet %+v", b, i, got, soll)
					}
				}
			}
			_ = h.Herunterfahren(ctx)
		}
	}
	zaehle(t, "Modi × Belegungen", n, 4+3+3)
}

// TestFehlerformGleichzeitig hält G10 (SPEC-136 Nr. 8): eine frische Funktion, je Fall der Zuordnung und je Code vier Goroutinen hinter
// einer Schranke, als erste Aufrufe dieser Funktion; jede liefert dasselbe wie der Einzelaufruf an einer zweiten Funktion derselben
// Dienste. Ein geteilter Schreibzugriff ohne Sperre ist ein Befund von `make test-race`.
func TestFehlerformGleichzeitig(t *testing.T) {
	dienste := [][2]string{{"/v2/a", "2.0"}, {"/v4", "4.0"}, {"/a", "4.0"}, {"/a/b", "2.0"}}
	f, einzelForm := formAuf(t, dienste...), formAuf(t, dienste...)
	type aufruf struct {
		pfad string
		obj  model.Fehlerobjekt
	}
	var aufrufe []aufruf
	e6008, _ := model.NeuesFehlerobjekt(model.CodeE6008)
	for _, b := range formBelegungen() {
		for _, fall := range b.faelle {
			aufrufe = append(aufrufe, aufruf{fall.pfad, e6008})
		}
	}
	for _, c := range model.AlleCodes() {
		o, _ := model.NeuesFehlerobjekt(c)
		aufrufe = append(aufrufe, aufruf{"/v2/a/x", o}, aufruf{"/v4/x", o})
	}
	zaehle(t, "Aufrufe", len(aufrufe), 25+2*41)
	einzeln := make([]formErgebnis, len(aufrufe))
	for i, a := range aufrufe {
		einzeln[i] = rufeForm(einzelForm, a.pfad, a.obj)
	}
	const je = 4
	los := make(chan struct{})
	gleichzeitig := make([]formErgebnis, len(aufrufe)*je)
	var wg sync.WaitGroup
	for i := range gleichzeitig {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-los
			a := aufrufe[i/je]
			gleichzeitig[i] = rufeForm(f, a.pfad, a.obj)
		}()
	}
	close(los)
	wg.Wait()
	for i, got := range gleichzeitig {
		if soll := einzeln[i/je]; got != soll {
			t.Errorf("Aufruf %d (%q): gleichzeitig %+v, einzeln %+v", i/je, aufrufe[i/je].pfad, got, soll)
		}
	}
}
