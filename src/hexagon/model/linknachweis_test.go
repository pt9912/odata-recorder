package model_test

import (
	"errors"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

func linkSeite(n int) model.Linkbelegseite {
	return model.Linkbelegseite{SessionID: "session", ExchangeID: "exchange-" + strconv.Itoa(n), SequenceNo: n}
}

func linkBeobachtung(n int, status model.Linkstatus, ziele ...string) model.Linkbeobachtung {
	seite := linkSeite(n)
	return model.Linkbeobachtung{
		QuellSet: "Quellen", Quellschluessel: "quellwert-markiert", Navigation: "Kinder", ZielSet: "Ziele-markiert",
		Sammlung: true, Status: status, Zielschluessel: ziele, ExchangeID: seite.ExchangeID, Provenienz: []model.Linkbelegseite{seite},
	}
}

func linkAnnehmen(t *testing.T, l *model.Linknachweise, beobachtungen ...model.Linkbeobachtung) {
	t.Helper()
	for _, b := range beobachtungen {
		if err := l.Beobachte(b); err != nil {
			t.Fatalf("Beobachtung %+v: %v", b, err)
		}
	}
}

func linkGleich(t *testing.T, got, want []model.Linknachweis) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Eintraege() = %#v, erwartet %#v", got, want)
	}
}

// linkNachweis baut die erwartete Ausgabe aus bereits geordneten Schlüsseln und Belegen.
func linkNachweis(b model.Linkbeobachtung, status model.Linkstatus, ziele []string, nummern ...int) model.Linknachweis {
	belege := make([]model.Linkbelegseite, 0, len(nummern))
	for _, n := range nummern {
		belege = append(belege, linkSeite(n))
	}
	return model.Linknachweis{
		QuellSet: b.QuellSet, Quellschluessel: b.Quellschluessel, Navigation: b.Navigation, ZielSet: b.ZielSet,
		Status: status, Zielschluessel: ziele, Provenienz: belege,
	}
}

func TestLinkIdentitaet(t *testing.T) {
	// B1: Jede Achse trennt alle byteverschiedenen Varianten, auch bei gleicher dekodierter oder normalisierter Schreibwirkung.
	achsen := []func(*model.Linkbeobachtung, string){
		func(b *model.Linkbeobachtung, s string) { b.QuellSet = s },
		func(b *model.Linkbeobachtung, s string) { b.Quellschluessel = s },
		func(b *model.Linkbeobachtung, s string) { b.Navigation = s },
	}
	werte := []string{"A", "%41", "a", string([]byte{0xc3, 0xa9}), string([]byte{0x65, 0xcc, 0x81}), "A" + string([]byte{0})}
	n := 0
	for _, achse := range achsen {
		for _, x := range werte {
			for _, y := range werte {
				var l model.Linknachweise
				a, b := linkBeobachtung(1, model.LinkPartial, "a"), linkBeobachtung(2, model.LinkPartial, "b")
				achse(&a, x)
				achse(&b, y)
				linkAnnehmen(t, &l, a, b)
				wa := linkNachweis(a, model.LinkPartial, []string{"a"}, 1)
				wb := linkNachweis(b, model.LinkPartial, []string{"b"}, 2)
				switch {
				case x == y:
					linkGleich(t, l.Eintraege(), []model.Linknachweis{linkNachweis(a, model.LinkPartial, []string{"a", "b"}, 1, 2)})
				case x < y:
					linkGleich(t, l.Eintraege(), []model.Linknachweis{wa, wb})
				default:
					linkGleich(t, l.Eintraege(), []model.Linknachweis{wb, wa})
				}
				n++
			}
		}
	}
	if n != 108 {
		t.Errorf("%d Identitaetspaare, erwartet 108", n)
	}
}

func TestLinkRichtung(t *testing.T) {
	var l model.Linknachweise
	a := linkBeobachtung(1, model.LinkComplete, "zielwert")
	b := linkBeobachtung(2, model.LinkPartial, a.Quellschluessel)
	b.QuellSet, b.Quellschluessel, b.Navigation, b.ZielSet = a.ZielSet, a.Zielschluessel[0], "Eltern", a.QuellSet
	linkAnnehmen(t, &l, a)
	wa := linkNachweis(a, model.LinkComplete, []string{"zielwert"}, 1)
	linkGleich(t, l.Eintraege(), []model.Linknachweis{wa})
	linkAnnehmen(t, &l, b)
	linkGleich(t, l.Eintraege(), []model.Linknachweis{wa, linkNachweis(b, model.LinkPartial, []string{a.Quellschluessel}, 2)})
}

func TestLinkLeere(t *testing.T) {
	// B2: Fehlende Beobachtung, leerer Teilbeleg und leerer Vollbeleg sind verschiedene Ergebnisse.
	linkGleich(t, (model.Linknachweise{}).Eintraege(), []model.Linknachweis{})
	linkGleich(t, new(model.Linknachweise).Eintraege(), []model.Linknachweis{})
	for _, status := range []model.Linkstatus{model.LinkPartial, model.LinkComplete} {
		for _, leer := range [][]string{nil, {}} {
			var l model.Linknachweise
			b := linkBeobachtung(1, status, leer...)
			linkAnnehmen(t, &l, b)
			linkGleich(t, l.Eintraege(), []model.Linknachweis{linkNachweis(b, status, []string{}, 1)})
		}
	}
}

// linkTestMenge erzeugt die Teilmengen eines unabhängigen Drei-Elemente-Alphabets. Die Fixture enthält positive Dubletten.
func linkTestMenge(bits int) []string {
	var ziele []string
	for i, ziel := range []string{"ziel-c", "ziel-b", "ziel-a"} {
		if bits&(1<<i) != 0 {
			ziele = append(ziele, ziel, ziel)
		}
	}
	return ziele
}

func linkTeilpaare(sammlung bool) []int {
	if sammlung {
		return []int{0, 1, 2, 3, 4, 5, 6, 7}
	}
	return []int{0, 1, 2, 4}
}

func linkErwarteteZiele(bits int) []string {
	ziele := []string{}
	for i, ziel := range []string{"ziel-a", "ziel-b", "ziel-c"} {
		if bits&(4>>i) != 0 {
			ziele = append(ziele, ziel)
		}
	}
	return ziele
}

func TestLinkMengen(t *testing.T) {
	// B3 bis B6: Bitmengen sind das Orakel für Gleichheit, Teilmenge, Vereinigung und Einzelkardinalität.
	// Jede Eingabefolge wird über die geordneten Achsen Status, Menge und Kardinalität erzeugt.
	status := []model.Linkstatus{model.LinkPartial, model.LinkComplete}
	n := 0
	for _, sammlung := range []bool{false, true} {
		for _, aStatus := range status {
			for _, bStatus := range status {
				for _, aBits := range linkTeilpaare(sammlung) {
					for _, bBits := range linkTeilpaare(sammlung) {
						linkPruefeMengenpaar(t, sammlung, aStatus, bStatus, aBits, bBits)
						n++
					}
				}
			}
		}
	}
	if n != 320 {
		t.Errorf("%d Mengenpaare, erwartet 320", n)
	}
}

func linkPruefeMengenpaar(t *testing.T, sammlung bool, aStatus, bStatus model.Linkstatus, aBits, bBits int) {
	t.Helper()
	var l model.Linknachweise
	a := linkBeobachtung(10, aStatus, linkTestMenge(aBits)...)
	b := linkBeobachtung(2, bStatus, linkTestMenge(bBits)...)
	a.Sammlung, b.Sammlung = sammlung, sammlung
	slices.Reverse(b.Zielschluessel)
	linkAnnehmen(t, &l, a)
	vereinigt := aBits | bBits
	aVoll, bVoll := aStatus == model.LinkComplete, bStatus == model.LinkComplete
	konflikt := aVoll && vereinigt != aBits || bVoll && vereinigt != bBits
	konflikt = konflikt || !sammlung && aBits != 0 && bBits != 0 && aBits != bBits
	err := l.Beobachte(b)
	if konflikt {
		linkKonflikt(t, err, a, b)
		linkGleich(t, l.Eintraege(), []model.Linknachweis{linkNachweis(a, aStatus, linkErwarteteZiele(aBits), 10)})
		return
	}
	if err != nil {
		t.Errorf("kompatible Mengen %d/%d (%s/%s), Sammlung %t: %v", aBits, bBits, aStatus, bStatus, sammlung, err)
	}
	erwartet := model.LinkPartial
	if aVoll || bVoll {
		erwartet = model.LinkComplete
	}
	linkGleich(t, l.Eintraege(), []model.Linknachweis{linkNachweis(a, erwartet, linkErwarteteZiele(vereinigt), 2, 10)})
}

func TestLinkBelegfolge(t *testing.T) {
	// B7: Hauptseite, alle Kettenseiten und zusätzliche Teilbelege bleiben erhalten.
	a := linkBeobachtung(10, model.LinkComplete, "z", "z", "a", string([]byte{0xc3, 0xa9}), "%61")
	a.Provenienz = []model.Linkbelegseite{linkSeite(113), linkSeite(10), linkSeite(2), linkSeite(10)}
	b := linkBeobachtung(7, model.LinkPartial, "z", "a")
	c := linkBeobachtung(12, model.LinkComplete, "a", "%61", string([]byte{0xc3, 0xa9}), "z")
	c.Provenienz = []model.Linkbelegseite{linkSeite(2), linkSeite(12), linkSeite(113)}
	d := linkBeobachtung(15, model.LinkComplete)
	d.QuellSet, d.Quellschluessel, d.Navigation = "A", "A", "A"
	e := linkBeobachtung(19, model.LinkPartial, "a")
	e.Quellschluessel = "A"
	f := linkBeobachtung(21, model.LinkPartial, "b")
	f.Navigation = "A"
	want := []model.Linknachweis{
		linkNachweis(d, model.LinkComplete, []string{}, 15),
		linkNachweis(e, model.LinkPartial, []string{"a"}, 19),
		linkNachweis(f, model.LinkPartial, []string{"b"}, 21),
		linkNachweis(a, model.LinkComplete, []string{"%61", "a", "z", string([]byte{0xc3, 0xa9})}, 2, 7, 10, 12, 113),
	}
	for _, folge := range [][]model.Linkbeobachtung{{a, b, d, c, f, e, c}, {e, f, c, d, b, a, b}} {
		var l model.Linknachweise
		linkAnnehmen(t, &l, folge...)
		linkGleich(t, l.Eintraege(), want)
	}
}

func linkKonflikt(t *testing.T, err error, alt, neu model.Linkbeobachtung) {
	t.Helper()
	var konflikt *model.KonfliktFehler
	if !errors.As(err, &konflikt) || !errors.Is(err, model.ErrKonflikt) || !errors.Is(err, model.ErrDatenUngueltig) || errors.Is(err, model.ErrUngueltig) {
		t.Errorf("Konflikt zwischen %+v und %+v: %v", alt, neu, err)
		return
	}
	want := model.KonfliktFehler{
		Ursache: "navigation", EntitySet: alt.QuellSet, Property: alt.Navigation, Erste: alt.ExchangeID, Zweite: neu.ExchangeID,
	}
	if *konflikt != want || konflikt.Code() != model.CodeE6101 {
		t.Errorf("Konflikt = %+v, erwartet %+v mit ODR-E6101", *konflikt, want)
	}
}

func TestLinkErsterKonflikt(t *testing.T) {
	// B8: Zielschlüssel, vollständiger Beleg und belegte Leere liefern je einen frühesten Gegenbeleg.
	// Die Prüfungsfolge unterscheidet sich von der numerischen Sequenz und der jüngsten Bestätigung.
	teil := model.LinkPartial
	voll := model.LinkComplete
	a, b, c := []string{"zielwert-a-markiert"}, []string{"zielwert-b-markiert"}, []string{"zielwert-c-markiert"}
	ab := []string{a[0], b[0]}
	faelle := []struct {
		name      string
		frueh     model.Linkbeobachtung
		spaet     model.Linkbeobachtung
		abschluss *model.Linkbeobachtung
		neuStatus model.Linkstatus
		neuZiele  []string
		sammlung  bool
	}{
		{"Teil vor Voll bei Widerspruch", linkBeobachtung(40, teil, a...), linkBeobachtung(2, teil, b...), ptrLink(linkBeobachtung(10, voll, ab...)), voll, c, true},
		{"erste geschlossene Menge", linkBeobachtung(40, voll, a...), linkBeobachtung(2, voll, a...), nil, voll, ab, true},
		{"erste leere Menge", linkBeobachtung(40, voll), linkBeobachtung(2, voll), nil, teil, b, true},
		{"Einzelbelege", linkBeobachtung(40, teil, a...), linkBeobachtung(2, teil, a...), nil, teil, b, false},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			var l model.Linknachweise
			leer := linkBeobachtung(11, teil)
			leer.Sammlung, f.frueh.Sammlung, f.spaet.Sammlung = f.sammlung, f.sammlung, f.sammlung
			if f.frueh.Status == voll {
				f.frueh.Provenienz = append([]model.Linkbelegseite{linkSeite(30)}, f.frueh.Provenienz...)
			}
			linkAnnehmen(t, &l, leer, f.frueh, f.spaet)
			if f.abschluss != nil {
				linkAnnehmen(t, &l, *f.abschluss)
			}
			vorher := l.Eintraege()
			neu := linkBeobachtung(3, f.neuStatus, f.neuZiele...)
			neu.Sammlung = f.sammlung
			if neu.Status == voll {
				neu.Provenienz = append([]model.Linkbelegseite{linkSeite(8)}, neu.Provenienz...)
			}
			err := l.Beobachte(neu)
			linkKonflikt(t, err, f.frueh, neu)
			linkFehlerOhneWerte(t, err, append(slices.Clone(ab), c[0], neu.Quellschluessel, neu.ZielSet, neu.Provenienz[0].SessionID))
			linkGleich(t, l.Eintraege(), vorher)
			// Die fehlgeschlagene Beobachtung darf auch keine globale Belegkennung reservieren.
			wieder := linkBeobachtung(3, teil)
			wieder.Sammlung = f.sammlung
			wieder.ExchangeID = "spaeter-gueltig"
			wieder.Provenienz[0].ExchangeID = wieder.ExchangeID
			linkAnnehmen(t, &l, wieder)
			want := vorher[0]
			want.Provenienz = append([]model.Linkbelegseite{linkSeite(2), wieder.Provenienz[0]}, want.Provenienz[1:]...)
			if neu.Status == voll {
				kette := linkBeobachtung(8, teil)
				kette.Sammlung = f.sammlung
				kette.ExchangeID = "spaeterer-kettenbeleg"
				kette.Provenienz[0].ExchangeID = kette.ExchangeID
				linkAnnehmen(t, &l, kette)
				want.Provenienz = slices.Insert(want.Provenienz, 2, kette.Provenienz[0])
			}
			linkGleich(t, l.Eintraege(), []model.Linknachweis{want})
		})
	}
}

func ptrLink(b model.Linkbeobachtung) *model.Linkbeobachtung { return &b }

func linkFehlerOhneWerte(t *testing.T, err error, daten []string) {
	t.Helper()
	if err == nil {
		return
	}
	for _, wert := range daten {
		if wert != "" && strings.Contains(err.Error(), wert) {
			t.Errorf("Fehler %q enthaelt %q", err.Error(), wert)
		}
	}
}

func linkKopie(b model.Linkbeobachtung) model.Linkbeobachtung {
	b.Zielschluessel = slices.Clone(b.Zielschluessel)
	b.Provenienz = slices.Clone(b.Provenienz)
	return b
}

func linkArgumentfehler(t *testing.T, l *model.Linknachweise, b model.Linkbeobachtung) {
	t.Helper()
	vorher := l.Eintraege()
	eingabe := linkKopie(b)
	err := l.Beobachte(b)
	if err != model.ErrUngueltig || errors.Is(err, model.ErrKonflikt) || errors.Is(err, model.ErrDatenUngueltig) {
		t.Errorf("Beobachtung %+v: %v, erwartet ErrUngueltig ohne Datenfehler", b, err)
	}
	linkGleich(t, l.Eintraege(), vorher)
	if !reflect.DeepEqual(b, eingabe) {
		t.Errorf("ungueltige Eingabe geaendert: %+v, erwartet %+v", b, eingabe)
	}
}

func linkFehlerVorKonflikt(t *testing.T, a, b model.Linkbeobachtung) {
	t.Helper()
	var l model.Linknachweise
	linkAnnehmen(t, &l, a)
	linkArgumentfehler(t, &l, b)
	// Dieselben Sequenzen mit neuen Kennungen zeigen, dass der Fehler keinen Index aktualisiert.
	for n := 70; n <= 72; n++ {
		frisch := linkBeobachtung(n, model.LinkPartial)
		frisch.ExchangeID = "spaeterer-linkbeleg-" + strconv.Itoa(n)
		frisch.Provenienz[0].ExchangeID = frisch.ExchangeID
		linkAnnehmen(t, &l, frisch)
	}
}

func TestLinkUngueltigeZeichenketten(t *testing.T) {
	// B9: Vier Identitäts- und Bindungsfelder, der Hauptbeleg und jede Stelle in einer Ziel- oder Belegliste.
	// Ungültige UTF-8-Folgen stammen aus Rohbytes und umfassen Fortsetzung, Überlänge, Surrogat, oberen Rand und Abbruch.
	formen := []string{
		"", string([]byte{0xff}), string([]byte{0x80}), string([]byte{0xc0, 0x80}),
		string([]byte{0xed, 0xa0, 0x80}), string([]byte{0xf4, 0x90, 0x80, 0x80}), string([]byte{0xe2, 0x82}),
	}
	felder := []func(*model.Linkbeobachtung, string){
		func(b *model.Linkbeobachtung, s string) { b.QuellSet = s },
		func(b *model.Linkbeobachtung, s string) { b.Quellschluessel = s },
		func(b *model.Linkbeobachtung, s string) { b.Navigation = s },
		func(b *model.Linkbeobachtung, s string) { b.ZielSet = s },
		func(b *model.Linkbeobachtung, s string) { b.ExchangeID = s },
	}
	a := linkBeobachtung(1, model.LinkComplete, "geschlossen")
	n := 0
	for _, wert := range formen {
		for i, feld := range felder {
			var leer model.Linknachweise
			b := linkBeobachtung(70, model.LinkComplete, "ziel-a", "ziel-b", "ziel-c")
			feld(&b, wert)
			linkArgumentfehler(t, &leer, b)
			if i >= 3 {
				linkFehlerVorKonflikt(t, a, b)
			}
			n++
		}
		for pos := range 3 {
			b := linkBeobachtung(70, model.LinkComplete, "ziel-a", "ziel-b", "ziel-c")
			b.Zielschluessel[pos] = wert
			linkFehlerVorKonflikt(t, a, b)
			b = linkBeobachtung(70, model.LinkComplete, "ziel-a")
			b.Provenienz = []model.Linkbelegseite{linkSeite(71), linkSeite(70), linkSeite(72)}
			b.Provenienz[pos].ExchangeID = wert
			linkFehlerVorKonflikt(t, a, b)
			b.Provenienz[pos] = linkSeite([]int{71, 70, 72}[pos])
			b.Provenienz[pos].SessionID = wert
			linkFehlerVorKonflikt(t, a, b)
			n += 3
		}
		// Eine ungültige Session muss auch beim ersten und einzig vorhandenen Beleg scheitern.
		var leer model.Linknachweise
		b := linkBeobachtung(70, model.LinkPartial)
		b.Provenienz[0].SessionID = wert
		linkArgumentfehler(t, &leer, b)
		n++
	}
	if n != 105 {
		t.Errorf("%d Repräsentationen, erwartet 105", n)
	}
}

func TestLinkUngueltigeRepraesentation(t *testing.T) {
	a := linkBeobachtung(1, model.LinkComplete, "geschlossen")
	for _, status := range []model.Linkstatus{"", "unknown", "fremd", "Complete"} {
		b := linkBeobachtung(70, status, "ungleich")
		linkFehlerVorKonflikt(t, a, b)
	}
	for _, leer := range [][]model.Linkbelegseite{nil, {}} {
		b := linkBeobachtung(70, model.LinkComplete, "ungleich")
		b.Provenienz = leer
		linkFehlerVorKonflikt(t, a, b)
	}
	for _, seq := range []int{0, -1} {
		for pos := range 3 {
			b := linkBeobachtung(70, model.LinkComplete, "ungleich")
			b.Provenienz = []model.Linkbelegseite{linkSeite(71), linkSeite(70), linkSeite(72)}
			b.Provenienz[pos].SequenceNo = seq
			linkFehlerVorKonflikt(t, a, b)
		}
	}
	b := linkBeobachtung(70, model.LinkComplete, "ungleich")
	b.Provenienz = []model.Linkbelegseite{linkSeite(71)}
	linkFehlerVorKonflikt(t, a, b)
	b.Status = model.LinkPartial
	for _, folge := range [][]model.Linkbelegseite{{linkSeite(70), linkSeite(71)}, {linkSeite(71), linkSeite(70)}} {
		b.Provenienz = folge
		linkFehlerVorKonflikt(t, a, b)
	}
	for _, status := range []model.Linkstatus{model.LinkPartial, model.LinkComplete} {
		var l model.Linknachweise
		einzel := linkBeobachtung(70, status, "einzel", "einzel")
		einzel.Sammlung = false
		einzel.Provenienz = append(einzel.Provenienz, einzel.Provenienz[0])
		linkAnnehmen(t, &l, einzel)
		linkGleich(t, l.Eintraege(), []model.Linknachweis{linkNachweis(einzel, status, []string{"einzel"}, 70)})
		for _, ziele := range [][]string{{"anders", "noch-anders"}, {"anders", "anders", "noch-anders"}} {
			neu := linkBeobachtung(71, status, ziele...)
			neu.Sammlung = false
			linkArgumentfehler(t, &l, neu)
		}
	}
}

func TestLinkGlobaleBelegidentitaet(t *testing.T) {
	// B10: Beide Injektivitätsrichtungen und die Sessiongrenze gelten innerhalb und zwischen Beobachtungen.
	abweichungen := []func(*model.Linkbelegseite, model.Linkbelegseite){
		func(seite *model.Linkbelegseite, _ model.Linkbelegseite) { seite.SessionID = "fremd" },
		func(seite *model.Linkbelegseite, bekannt model.Linkbelegseite) { seite.ExchangeID = bekannt.ExchangeID },
		func(seite *model.Linkbelegseite, bekannt model.Linkbelegseite) { seite.SequenceNo = bekannt.SequenceNo },
	}
	for _, abweichung := range abweichungen {
		fremd := linkSeite(71)
		abweichung(&fremd, linkSeite(70))
		a := linkBeobachtung(1, model.LinkComplete, "geschlossen")
		for _, folge := range [][]model.Linkbelegseite{{linkSeite(70), fremd}, {fremd, linkSeite(70)}} {
			var l model.Linknachweise
			b := linkBeobachtung(70, model.LinkComplete, "ungleich")
			b.Provenienz = folge
			linkArgumentfehler(t, &l, b)
			linkFehlerVorKonflikt(t, a, b)
		}
		for _, gleicheIdentitaet := range []bool{false, true} {
			var l model.Linknachweise
			a := linkBeobachtung(70, model.LinkComplete, "geschlossen")
			b := linkBeobachtung(71, model.LinkPartial, "ungleich")
			if !gleicheIdentitaet {
				b.Navigation = "Andere"
			}
			b.Provenienz = []model.Linkbelegseite{fremd}
			b.ExchangeID = fremd.ExchangeID
			linkAnnehmen(t, &l, a, a)
			linkArgumentfehler(t, &l, b)
			b.Provenienz = []model.Linkbelegseite{linkSeite(70)}
			b.ExchangeID, b.Zielschluessel = linkSeite(70).ExchangeID, []string{"geschlossen"}
			linkAnnehmen(t, &l, b)
		}
	}
}

func TestLinkBindung(t *testing.T) {
	for maske := 1; maske <= 3; maske++ {
		var l model.Linknachweise
		a := linkBeobachtung(1, model.LinkComplete, "geschlossen")
		b := linkBeobachtung(70, model.LinkComplete, "ungleich")
		if maske&1 != 0 {
			b.ZielSet = "AnderesZiel"
		}
		if maske&2 != 0 {
			b.Sammlung = false
		}
		linkAnnehmen(t, &l, a)
		linkArgumentfehler(t, &l, b)
		b.Navigation = "Andere"
		linkAnnehmen(t, &l, b)
		linkGleich(t, l.Eintraege(), []model.Linknachweis{
			linkNachweis(b, model.LinkComplete, []string{"ungleich"}, 70),
			linkNachweis(a, model.LinkComplete, []string{"geschlossen"}, 1),
		})
	}
}

func TestLinkEigenstaendigeDaten(t *testing.T) {
	// B11: Weder Beobachten noch Eintraege umsortieren oder teilen die Listen des Aufrufers.
	var l model.Linknachweise
	b := linkBeobachtung(10, model.LinkComplete, "z", "a", "m")
	b.Provenienz = []model.Linkbelegseite{linkSeite(10), linkSeite(2), linkSeite(7)}
	original := linkKopie(b)
	linkAnnehmen(t, &l, b)
	if !reflect.DeepEqual(b, original) {
		t.Errorf("Eingabe geaendert: %+v, erwartet %+v", b, original)
	}
	want := []model.Linknachweis{linkNachweis(original, model.LinkComplete, []string{"a", "m", "z"}, 2, 7, 10)}
	b.Zielschluessel[0], b.Provenienz[0] = "anders", linkSeite(12)
	erste, zweite := l.Eintraege(), l.Eintraege()
	linkGleich(t, erste, want)
	erste[0].QuellSet, erste[0].Quellschluessel, erste[0].Navigation, erste[0].ZielSet = "Q", "K", "N", "Z"
	erste[0].Status = model.LinkPartial
	erste[0].Zielschluessel[0], erste[0].Provenienz[0] = "unabhaengig", linkSeite(17)
	linkGleich(t, zweite, want)
	linkGleich(t, l.Eintraege(), want)
	falsch := linkBeobachtung(8, model.LinkComplete, "z", "a", "neu")
	falsch.Provenienz = []model.Linkbelegseite{linkSeite(8), linkSeite(5)}
	vorkonflikt := linkKopie(falsch)
	linkKonflikt(t, l.Beobachte(falsch), original, falsch)
	if !reflect.DeepEqual(falsch, vorkonflikt) {
		t.Errorf("Eingabe beim Konflikt geaendert: %+v, erwartet %+v", falsch, vorkonflikt)
	}
	linkGleich(t, l.Eintraege(), want)
	linkAnnehmen(t, &l, linkBeobachtung(9, model.LinkPartial, "m"))
	linkGleich(t, zweite, want)
}
