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
			f.frueh, f.spaet = linkKopie(f.frueh), linkKopie(f.spaet)
			leer := linkBeobachtung(11, teil)
			leer.Sammlung, f.frueh.Sammlung, f.spaet.Sammlung = f.sammlung, f.sammlung, f.sammlung
			if f.frueh.Status == voll {
				f.frueh.Provenienz = append([]model.Linkbelegseite{linkSeite(30)}, f.frueh.Provenienz...)
			}
			linkAnnehmen(t, &l, leer, f.frueh, f.spaet)
			if f.abschluss != nil {
				linkAnnehmen(t, &l, linkKopie(*f.abschluss))
			}
			vorher := l.Eintraege()
			neu := linkBeobachtung(3, f.neuStatus, slices.Clone(f.neuZiele)...)
			neu.Sammlung = f.sammlung
			if neu.Status == voll {
				neu.Provenienz = append([]model.Linkbelegseite{linkSeite(8)}, neu.Provenienz...)
			}
			eingabe := linkKopie(neu)
			err := l.Beobachte(neu)
			linkKonflikt(t, err, f.frueh, eingabe)
			linkKonflikteingabe(t, neu, eingabe)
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

func linkUngueltigeUTF8Texte() []string {
	return append([]string{""}, linkUTF8Positionen([][]byte{
		{0xff}, {0x80}, {0xbf}, {0xc0, 0x80}, {0xc1, 0xbf}, {0xe0, 0x9f, 0xbf}, {0xf0, 0x8f, 0xbf, 0xbf},
		{0xed, 0xa0, 0x80}, {0xed, 0xbf, 0xbf}, {0xf4, 0x90, 0x80, 0x80}, {0xf5, 0x80, 0x80, 0x80},
		{0xc2}, {0xe2, 0x82}, {0xf0, 0x90, 0x80}, {0xc2, 0x41}, {0xe2, 0x41, 0xac}, {0xf0, 0x90, 0x41, 0x80}, {0xef, 0xbb},
	})...)
}

func TestLinkUngueltigeZeichenketten(t *testing.T) {
	// B9: Leere Zeichenketten und ungültige Rohbytefolgen an allen Text- und Listenpositionen.
	formen := linkUngueltigeUTF8Texte()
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
		for _, status := range []model.Linkstatus{model.LinkPartial, model.LinkComplete} {
			for i, feld := range felder {
				var leer model.Linknachweise
				b := linkBeobachtung(70, status, "ziel-a", "ziel-b", "ziel-c")
				feld(&b, wert)
				linkArgumentfehler(t, &leer, b)
				if i >= 3 {
					linkFehlerVorKonflikt(t, a, b)
				}
				n++
			}
			for pos := range 3 {
				b := linkBeobachtung(70, status, "ziel-a", "ziel-b", "ziel-c")
				b.Zielschluessel[pos] = wert
				linkFehlerVorKonflikt(t, a, b)
				n++
			}
			b := linkBeobachtung(70, status, "ziel-a")
			if status == model.LinkComplete {
				b.Provenienz = []model.Linkbelegseite{linkSeite(71), linkSeite(70), linkSeite(72)}
			}
			for pos := range b.Provenienz {
				kennung := linkKopie(b)
				kennung.Provenienz[pos].ExchangeID = wert
				linkFehlerVorKonflikt(t, a, kennung)
				session := linkKopie(b)
				session.Provenienz[pos].SessionID = wert
				linkFehlerVorKonflikt(t, a, session)
				n += 2
			}
			// Dieselbe ungültige Session muss ohne bestehenden Reducer abgewiesen werden.
			var leer model.Linknachweise
			b.Provenienz = []model.Linkbelegseite{linkSeite(70)}
			b.Provenienz[0].SessionID = wert
			linkArgumentfehler(t, &leer, b)
			n++
		}
	}
	if n != 1898 {
		t.Errorf("%d Repräsentationen, erwartet 1898", n)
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
	status := []model.Linkstatus{model.LinkPartial, model.LinkComplete}
	n := 0
	for _, sammlung := range []bool{false, true} {
		for _, alt := range status {
			for _, neu := range status {
				for bindung := range 3 {
					linkPruefeBindung(t, sammlung, alt, neu, bindung)
					n++
				}
			}
		}
	}
	if n != 24 {
		t.Errorf("Bindungswechsel %d, erwartet 24", n)
	}
}

func linkPruefeBindung(t *testing.T, sammlung bool, alt, neu model.Linkstatus, bindung int) {
	t.Helper()
	var l model.Linknachweise
	a := linkBeobachtung(1, alt, "geschlossen")
	b := linkBeobachtung(70, neu, "ungleich")
	a.Sammlung, b.Sammlung = sammlung, sammlung
	if bindung != 1 {
		b.ZielSet = "AnderesZiel"
	}
	if bindung != 0 {
		b.Sammlung = !sammlung
	}
	linkAnnehmen(t, &l, a)
	linkArgumentfehler(t, &l, b)
	b.Navigation = "Andere"
	linkAnnehmen(t, &l, b)
	linkGleich(t, l.Eintraege(), []model.Linknachweis{
		linkNachweis(b, neu, []string{"ungleich"}, 70),
		linkNachweis(a, alt, []string{"geschlossen"}, 1),
	})
}

func TestLinkEigenstaendigeDaten(t *testing.T) {
	for _, status := range []model.Linkstatus{model.LinkPartial, model.LinkComplete} {
		for _, sammlung := range []bool{false, true} {
			t.Run(string(status)+"/Sammlung="+strconv.FormatBool(sammlung), func(t *testing.T) {
				linkPruefeEigenstaendigeDaten(t, status, sammlung)
			})
		}
	}
}

func linkPruefeEigenstaendigeDaten(t *testing.T, status model.Linkstatus, sammlung bool) {
	t.Helper()
	var l model.Linknachweise
	b := linkBeobachtung(10, status, "z", "a", "m")
	b.Sammlung = sammlung
	ziele := []string{"a", "m", "z"}
	if !sammlung {
		b.Zielschluessel = []string{"m", "m", "m"}
		ziele = []string{"m"}
	}
	nummern := []int{10}
	b.Provenienz = []model.Linkbelegseite{linkSeite(10), linkSeite(10), linkSeite(10)}
	if status == model.LinkComplete {
		b.Provenienz = []model.Linkbelegseite{linkSeite(10), linkSeite(2), linkSeite(7)}
		nummern = []int{2, 7, 10}
	}
	original := linkKopie(b)
	linkAnnehmen(t, &l, b)
	if !reflect.DeepEqual(b, original) {
		t.Errorf("Eingabe geaendert: %+v, erwartet %+v", b, original)
	}
	want := []model.Linknachweis{linkNachweis(original, status, ziele, nummern...)}
	for i := range b.Zielschluessel {
		b.Zielschluessel[i] = "anders-" + strconv.Itoa(i)
	}
	for i := range b.Provenienz {
		b.Provenienz[i] = linkSeite(12 + i)
	}
	erste, zweite := l.Eintraege(), l.Eintraege()
	linkGleich(t, erste, want)
	erste[0].QuellSet, erste[0].Quellschluessel, erste[0].Navigation, erste[0].ZielSet = "Q", "K", "N", "Z"
	erste[0].Status = model.LinkPartial
	if status == model.LinkPartial {
		erste[0].Status = model.LinkComplete
	}
	erste[0].Zielschluessel[0], erste[0].Provenienz[0] = "unabhaengig", linkSeite(17)
	linkGleich(t, zweite, want)
	linkGleich(t, l.Eintraege(), want)
	falsch := linkBeobachtung(8, model.LinkComplete, "z", "a", "neu")
	falsch.Sammlung = sammlung
	if !sammlung {
		falsch.Zielschluessel = []string{"neu"}
	}
	falsch.Provenienz = []model.Linkbelegseite{linkSeite(8), linkSeite(5)}
	vorkonflikt := linkKopie(falsch)
	linkKonflikt(t, l.Beobachte(falsch), original, falsch)
	if !reflect.DeepEqual(falsch, vorkonflikt) {
		t.Errorf("Eingabe beim Konflikt geaendert: %+v, erwartet %+v", falsch, vorkonflikt)
	}
	linkGleich(t, l.Eintraege(), want)
	weiter := linkBeobachtung(9, model.LinkPartial, "m")
	weiter.Sammlung = sammlung
	linkAnnehmen(t, &l, weiter)
	linkGleich(t, zweite, want)
}

func TestLinkBytegleicheZiele(t *testing.T) {
	alphabet := []string{
		"A", "a", "e", "1", "%", " ", "'", string([]byte{0}),
		string([]byte{0xc3, 0xa9}), string([]byte{0xcc, 0x81}), string([]byte{0xef, 0xbf, 0xbd}),
	}
	woerter := slices.Clone(alphabet)
	for _, a := range alphabet {
		for _, b := range alphabet {
			woerter = append(woerter, a+b)
		}
	}
	n := 0
	for _, zitat := range []string{"", "'"} {
		for _, a := range woerter {
			for _, b := range woerter {
				linkPruefeBytepaar(t, zitat+a+zitat, zitat+b+zitat)
				n++
			}
		}
	}
	if len(woerter) != 132 || n != 34848 {
		t.Errorf("Wörter %d, Paare %d, erwartet 132 und 34848", len(woerter), n)
	}
}

func TestLinkZielBytevarianten(t *testing.T) {
	ascii := 0
	for c := byte('a'); c <= 'z'; c++ {
		klein, gross := linkZielpositionen(string([]byte{c})), linkZielpositionen(string([]byte{c - 'a' + 'A'}))
		for pos := range klein {
			for _, zitat := range []string{"", "'"} {
				for _, a := range []string{klein[pos], gross[pos]} {
					for _, b := range []string{klein[pos], gross[pos]} {
						linkPruefeBytepaar(t, zitat+a+zitat, zitat+b+zitat)
						ascii++
					}
				}
			}
		}
	}
	const hex = "0123456789ABCDEF"
	prozente := 0
	for c := range 128 {
		oben, unten := c>>4, c&15
		kodiert := "%" + hex[oben:oben+1] + hex[unten:unten+1]
		roh := linkZielpositionen(string([]byte{byte(c)}))
		for _, form := range []string{kodiert, strings.ToLower(kodiert)} {
			for pos, wert := range linkZielpositionen(form) {
				for _, zitat := range []string{"", "'"} {
					linkPruefeBytepaar(t, zitat+roh[pos]+zitat, zitat+wert+zitat)
					linkPruefeBytepaar(t, zitat+wert+zitat, zitat+roh[pos]+zitat)
					prozente += 2
				}
			}
		}
	}
	if ascii != 832 || prozente != 4096 {
		t.Errorf("ASCII-Paare %d, Prozentpaare %d, erwartet 832 und 4096", ascii, prozente)
	}
}

func linkZielpositionen(s string) [4]string {
	return [4]string{s, s + "x7", "x" + s + "7", "x7" + s}
}

func linkPruefeBytepaar(t *testing.T, a, b string) {
	t.Helper()
	ziele := []string{a}
	switch {
	case a < b:
		ziele = []string{a, b}
	case b < a:
		ziele = []string{b, a}
	}
	status := []model.Linkstatus{model.LinkPartial, model.LinkComplete}
	for _, sammlung := range []bool{false, true} {
		for _, vorher := range status {
			var gemeinsam model.Linknachweise
			beide := linkBeobachtung(1, vorher, a, b, a)
			beide.Sammlung = sammlung
			if !sammlung && a != b {
				linkArgumentfehler(t, &gemeinsam, beide)
			} else {
				linkAnnehmen(t, &gemeinsam, beide)
				linkGleich(t, gemeinsam.Eintraege(), []model.Linknachweis{linkNachweis(beide, vorher, ziele, 1)})
			}
			for _, nachher := range status {
				var einzeln model.Linknachweise
				erste, zweite := linkBeobachtung(1, vorher, a), linkBeobachtung(2, nachher, b)
				erste.Sammlung, zweite.Sammlung = sammlung, sammlung
				linkAnnehmen(t, &einzeln, erste)
				err := einzeln.Beobachte(zweite)
				if a != b && (!sammlung || vorher == model.LinkComplete || nachher == model.LinkComplete) {
					linkKonflikt(t, err, erste, zweite)
					linkGleich(t, einzeln.Eintraege(), []model.Linknachweis{linkNachweis(erste, vorher, []string{a}, 1)})
				} else {
					erwartet := nachher
					if vorher == model.LinkComplete {
						erwartet = vorher
					}
					if err != nil {
						t.Errorf("Ziele %q/%q (%s/%s), Sammlung %t: %v", a, b, vorher, nachher, sammlung, err)
					}
					linkGleich(t, einzeln.Eintraege(), []model.Linknachweis{linkNachweis(erste, erwartet, ziele, 1, 2)})
				}
			}
		}
	}
}

type linkKettenlage struct {
	status   model.Linkstatus
	mitglied int
	seite    int
}

func linkKettenlagen() []linkKettenlage {
	lagen := []linkKettenlage{{status: model.LinkPartial}}
	for mitglied := range 3 {
		for seite := range 3 {
			lagen = append(lagen, linkKettenlage{model.LinkComplete, mitglied, seite})
		}
	}
	return lagen
}

func (l linkKettenlage) beobachtung(n int, ziel string) model.Linkbeobachtung {
	b := linkBeobachtung(n, l.status, ziel)
	if l.status == model.LinkComplete {
		b.Provenienz = []model.Linkbelegseite{linkSeite(n + 2), linkSeite(n), linkSeite(n + 1)}
		b.ExchangeID = b.Provenienz[l.mitglied].ExchangeID
	}
	return b
}

func TestLinkKettenBelegidentitaet(t *testing.T) {
	abweichungen := []func(*model.Linkbelegseite, model.Linkbelegseite){
		func(seite *model.Linkbelegseite, bekannt model.Linkbelegseite) { *seite = bekannt },
		func(seite *model.Linkbelegseite, bekannt model.Linkbelegseite) { seite.ExchangeID = bekannt.ExchangeID },
		func(seite *model.Linkbelegseite, bekannt model.Linkbelegseite) { seite.SequenceNo = bekannt.SequenceNo },
	}
	lagen := linkKettenlagen()
	n := 0
	for _, alt := range lagen {
		for _, neu := range lagen {
			for art, aendere := range abweichungen {
				for _, fremdesTripel := range []bool{false, true} {
					var l model.Linknachweise
					a := alt.beobachtung(11, "gemeinsam")
					b := neu.beobachtung(21, "gemeinsam")
					if fremdesTripel {
						b.Navigation = "Andere"
					}
					aendere(&b.Provenienz[neu.seite], a.Provenienz[alt.seite])
					b.ExchangeID = b.Provenienz[neu.mitglied].ExchangeID
					linkAnnehmen(t, &l, a)
					if art == 0 {
						linkAnnehmen(t, &l, b)
					} else {
						linkArgumentfehler(t, &l, b)
					}
					n++
				}
			}
		}
	}
	if n != 600 {
		t.Errorf("Belegpaare %d, erwartet 600", n)
	}
}

func TestLinkAblehnungBelegtKeineSeite(t *testing.T) {
	argumentfehler := []func(*model.Linkbeobachtung){
		nil,
		func(b *model.Linkbeobachtung) { b.Status = "fremd" },
		func(b *model.Linkbeobachtung) { b.ExchangeID = "fehlendes-mitglied" },
		func(b *model.Linkbeobachtung) { b.ZielSet = "AnderesZiel" },
	}
	n := 0
	for _, lage := range linkKettenlagen() {
		for _, fehler := range argumentfehler {
			for _, gleicheKennung := range []bool{false, true} {
				for _, fremdesTripel := range []bool{false, true} {
					linkPruefeIndexNachAblehnung(t, lage, fehler, gleicheKennung, fremdesTripel)
					n++
				}
			}
		}
	}
	if n != 160 {
		t.Errorf("Nachläufe %d, erwartet 160", n)
	}
}

func linkPruefeIndexNachAblehnung(t *testing.T, lage linkKettenlage, argumentfehler func(*model.Linkbeobachtung), gleicheKennung, fremdesTripel bool) {
	t.Helper()
	var l model.Linknachweise
	a := linkBeobachtung(1, model.LinkComplete, "gesichert")
	abgelehnt := lage.beobachtung(21, "widersprechend")
	linkAnnehmen(t, &l, a)
	if argumentfehler != nil {
		argumentfehler(&abgelehnt)
		linkArgumentfehler(t, &l, abgelehnt)
	} else {
		linkKonflikt(t, l.Beobachte(abgelehnt), a, abgelehnt)
		linkGleich(t, l.Eintraege(), []model.Linknachweis{linkNachweis(a, model.LinkComplete, []string{"gesichert"}, 1)})
	}
	ersatz := abgelehnt.Provenienz[lage.seite]
	if gleicheKennung {
		ersatz.SequenceNo += 20
	} else {
		ersatz.ExchangeID = "ersatz"
	}
	b := linkBeobachtung(ersatz.SequenceNo, model.LinkPartial, "gesichert")
	b.ExchangeID, b.Provenienz[0] = ersatz.ExchangeID, ersatz
	if fremdesTripel {
		b.Navigation = "Andere"
	}
	if err := l.Beobachte(b); err != nil {
		t.Errorf("Ersatz %+v nach Ablehnung %+v: %v", ersatz, abgelehnt, err)
	}
}

func linkUTF8Positionen(folgen [][]byte) []string {
	praefix := "A" + string([]byte{0xc3, 0xa9})
	suffix := string([]byte{0xc3, 0xb6}) + "z"
	positionen := make([]string, 0, 4*len(folgen))
	for _, folge := range folgen {
		text := string(folge)
		positionen = append(positionen, text, text+suffix, praefix+text+suffix, praefix+text)
	}
	return positionen
}

func TestLinkGueltigeUTF8Grenzen(t *testing.T) {
	texte := linkUTF8Positionen([][]byte{
		{0}, {0x7f}, {0xc2, 0x80}, {0xdf, 0xbf}, {0xe0, 0xa0, 0x80}, {0xed, 0x9f, 0xbf}, {0xee, 0x80, 0x80},
		{0xef, 0xbb, 0xbf}, {0xef, 0xbf, 0xbd}, {0xef, 0xbf, 0xbf}, {0xf0, 0x90, 0x80, 0x80}, {0xf4, 0x8f, 0xbf, 0xbf},
	})
	felder := []func(*model.Linkbeobachtung, string){
		func(b *model.Linkbeobachtung, s string) { b.QuellSet = s },
		func(b *model.Linkbeobachtung, s string) { b.Quellschluessel = s },
		func(b *model.Linkbeobachtung, s string) { b.Navigation = s },
		func(b *model.Linkbeobachtung, s string) { b.ZielSet = s },
		func(b *model.Linkbeobachtung, s string) {
			for i := range b.Provenienz {
				b.Provenienz[i].SessionID = s
			}
		},
	}
	n := 0
	for _, text := range texte {
		for _, status := range []model.Linkstatus{model.LinkPartial, model.LinkComplete} {
			for _, feld := range felder {
				b := linkUTF8Beobachtung(status)
				feld(&b, text)
				linkPruefeGueltigeUTF8(t, b)
				n++
			}
			for pos := range 3 {
				b := linkUTF8Beobachtung(status)
				b.Zielschluessel[pos] = text
				linkPruefeGueltigeUTF8(t, b)
				n++
			}
			muster := linkUTF8Beobachtung(status)
			for pos := range muster.Provenienz {
				b := linkKopie(muster)
				if b.Provenienz[pos].ExchangeID == b.ExchangeID {
					b.ExchangeID = text
				}
				b.Provenienz[pos].ExchangeID = text
				linkPruefeGueltigeUTF8(t, b)
				n++
			}
		}
	}
	if n != 960 {
		t.Errorf("gültige Repräsentationen %d, erwartet 960", n)
	}
}

func linkUTF8Beobachtung(status model.Linkstatus) model.Linkbeobachtung {
	b := linkBeobachtung(11, status, "a", "m", "z")
	if status == model.LinkComplete {
		b.Provenienz = []model.Linkbelegseite{linkSeite(10), linkSeite(11), linkSeite(12)}
	}
	return b
}

func linkPruefeGueltigeUTF8(t *testing.T, b model.Linkbeobachtung) {
	t.Helper()
	var l model.Linknachweise
	ziele := slices.Clone(b.Zielschluessel)
	slices.Sort(ziele)
	want := linkNachweis(b, b.Status, ziele)
	want.Provenienz = slices.Clone(b.Provenienz)
	linkAnnehmen(t, &l, b)
	linkGleich(t, l.Eintraege(), []model.Linknachweis{want})
}

func TestLinkErsteAblehnungBindetKeineSession(t *testing.T) {
	gemeinsam := []func(*model.Linkbeobachtung){
		func(b *model.Linkbeobachtung) { b.QuellSet = "" },
		func(b *model.Linkbeobachtung) { b.Quellschluessel = "" },
		func(b *model.Linkbeobachtung) { b.Navigation = "" },
		func(b *model.Linkbeobachtung) { b.ZielSet = "" },
		func(b *model.Linkbeobachtung) { b.Status = "unbekannt" },
		func(b *model.Linkbeobachtung) { b.Zielschluessel[0] = "" },
		func(b *model.Linkbeobachtung) {
			b.Sammlung, b.Zielschluessel = false, []string{"ziel", "anderes-ziel"}
		},
		func(b *model.Linkbeobachtung) { b.Provenienz = nil },
		func(b *model.Linkbeobachtung) { b.Provenienz = []model.Linkbelegseite{} },
		func(b *model.Linkbeobachtung) { b.Provenienz[0].SequenceNo = 0 },
		func(b *model.Linkbeobachtung) { b.Provenienz[0].SequenceNo = -1 },
		func(b *model.Linkbeobachtung) { b.ExchangeID = "nicht-gelesen" },
		func(b *model.Linkbeobachtung) { b.Provenienz[0].SessionID = "" },
		func(b *model.Linkbeobachtung) { b.Provenienz[0].SessionID = string([]byte{0xff}) },
	}
	teil := []func(*model.Linkbeobachtung){
		func(b *model.Linkbeobachtung) { b.Provenienz = append(b.Provenienz, linkSeite(12)) },
	}
	voll := []func(*model.Linkbeobachtung){
		func(b *model.Linkbeobachtung) { b.Provenienz[2].SessionID = "fremde-kettenseite" },
		func(b *model.Linkbeobachtung) { b.Provenienz[2].SequenceNo = b.Provenienz[0].SequenceNo },
		func(b *model.Linkbeobachtung) { b.Provenienz[2].ExchangeID = b.Provenienz[0].ExchangeID },
		func(b *model.Linkbeobachtung) { b.Provenienz[2].SequenceNo = 0 },
		func(b *model.Linkbeobachtung) { b.Provenienz[2].ExchangeID = "" },
	}
	status := []model.Linkstatus{model.LinkPartial, model.LinkComplete}
	n := 0
	for _, alt := range status {
		fehler := teil
		if alt == model.LinkComplete {
			fehler = voll
		}
		for _, verletzung := range slices.Concat(gemeinsam, fehler) {
			for _, neu := range status {
				for _, session := range []string{"session", "andere-session"} {
					abgelehnt := linkKettenlage{status: alt, mitglied: 1}.beobachtung(11, "ziel")
					verletzung(&abgelehnt)
					linkPruefeErsteSession(t, abgelehnt, neu, session)
					n++
				}
			}
		}
	}
	if n != 136 {
		t.Errorf("Erstaufträge %d, erwartet 136", n)
	}
}

func linkPruefeErsteSession(t *testing.T, abgelehnt model.Linkbeobachtung, status model.Linkstatus, session string) {
	t.Helper()
	var l model.Linknachweise
	linkArgumentfehler(t, &l, abgelehnt)
	gueltig := linkBeobachtung(11, status, "ziel")
	gueltig.Provenienz[0].SessionID = session
	if err := l.Beobachte(gueltig); err != nil {
		t.Errorf("Erste Session %q nach abgelehnter Beobachtung %+v: %v", session, abgelehnt, err)
		return
	}
	want := linkNachweis(gueltig, status, []string{"ziel"})
	want.Provenienz = slices.Clone(gueltig.Provenienz)
	linkGleich(t, l.Eintraege(), []model.Linknachweis{want})
}

func TestLinkEingabeBeiTeilkonflikt(t *testing.T) {
	faelle := []struct {
		name      string
		altStatus model.Linkstatus
		sammlung  bool
	}{
		{"Einzel_Teilbeleg", model.LinkPartial, false},
		{"Einzel_Vollbeleg", model.LinkComplete, false},
		{"Sammlung_Vollbeleg", model.LinkComplete, true},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			for _, anzahl := range []int{1, 3} {
				var l model.Linknachweise
				alt := linkBeobachtung(1, f.altStatus, "vorhanden")
				neu := linkBeobachtung(2, model.LinkPartial, "widerspruch")
				alt.Sammlung, neu.Sammlung = f.sammlung, f.sammlung
				if anzahl == 3 {
					neu.Zielschluessel = []string{"widerspruch", "widerspruch", "widerspruch"}
					if f.sammlung {
						neu.Zielschluessel[1] = "vorhanden"
					}
					neu.Provenienz = []model.Linkbelegseite{linkSeite(2), linkSeite(2), linkSeite(2)}
				}
				linkAnnehmen(t, &l, alt)
				eingabe := linkKopie(neu)
				linkKonflikt(t, l.Beobachte(neu), alt, eingabe)
				linkKonflikteingabe(t, neu, eingabe)
				linkGleich(t, l.Eintraege(), []model.Linknachweis{linkNachweis(alt, f.altStatus, []string{"vorhanden"}, 1)})
			}
		})
	}
}

func linkKonflikteingabe(t *testing.T, got, want model.Linkbeobachtung) {
	t.Helper()
	if !slices.Equal(got.Zielschluessel, want.Zielschluessel) {
		t.Errorf("Abgewiesener %s: Zielliste geaendert: %q, erwartet %q", want.Status, got.Zielschluessel, want.Zielschluessel)
	}
	if !slices.Equal(got.Provenienz, want.Provenienz) {
		t.Errorf("Abgewiesener %s: Provenienzliste geaendert: %+v, erwartet %+v", want.Status, got.Provenienz, want.Provenienz)
	}
}

func TestLinkUngueltigeIdentischeMitgliedskennung(t *testing.T) {
	n := 0
	for _, text := range linkUngueltigeUTF8Texte() {
		for _, lage := range linkKettenlagen() {
			if lage.seite != lage.mitglied {
				continue
			}
			for zustand := range 4 {
				linkPruefeMitgliedskennung(t, lage, text, zustand)
				n++
			}
		}
	}
	if n != 1168 {
		t.Errorf("Mitgliedskennungen %d, erwartet 1168", n)
	}
}

func linkPruefeMitgliedskennung(t *testing.T, lage linkKettenlage, kennung string, zustand int) {
	t.Helper()
	var l model.Linknachweise
	gueltig := lage.beobachtung(21, "gemeinsam")
	alt := linkBeobachtung(1, model.LinkComplete, "gemeinsam")
	if zustand == 2 {
		alt.Zielschluessel = []string{"anderes"}
	}
	if zustand == 3 {
		alt.Navigation = "Andere"
	}
	if zustand != 0 {
		linkAnnehmen(t, &l, alt)
	}
	abgelehnt := linkKopie(gueltig)
	abgelehnt.ExchangeID, abgelehnt.Provenienz[lage.mitglied].ExchangeID = kennung, kennung
	linkArgumentfehler(t, &l, abgelehnt)
	if zustand == 2 {
		linkKonflikt(t, l.Beobachte(gueltig), alt, gueltig)
		return
	}
	linkAnnehmen(t, &l, gueltig)
}
