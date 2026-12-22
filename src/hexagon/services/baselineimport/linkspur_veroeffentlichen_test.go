package baselineimport_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/pt9912/odata-recorder/src/hexagon/services/baselineimport"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/inbound"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/outbound"
)

// P1: Konfliktklassen am normalen Importweg und Vorrang des gewöhnlichen Bestands.
func TestLinkspurKonflikte(t *testing.T) {
	for _, f := range []struct {
		status1, status2 model.Linkstatus
		nav              string
		a, b             []model.Linkziel
	}{
		{model.LinkComplete, model.LinkComplete, mehr, nil, []model.Linkziel{linkZiel("11", "")}},
		{model.LinkComplete, model.LinkComplete, mehr, []model.Linkziel{linkZiel("11", "")}, []model.Linkziel{linkZiel("12", "")}},
		{model.LinkComplete, model.LinkPartial, mehr, []model.Linkziel{linkZiel("11", "")}, []model.Linkziel{linkZiel("12", "")}},
		{model.LinkPartial, model.LinkPartial, ein, []model.Linkziel{linkZiel("11", "")}, []model.Linkziel{linkZiel("12", "")}},
	} {
		for _, umgekehrt := range []bool{false, true} {
			for _, gewoehnlich := range []bool{false, true} {
				t.Run(fmt.Sprint(f, umgekehrt, gewoehnlich), func(t *testing.T) {
					w, b := linkWelt(t, false)
					teile := []model.Linkteilbefund{teil(f.nav, f.status1, f.a...), teil(f.nav, f.status2, f.b...)}
					if umgekehrt {
						slices.Reverse(teile)
					}
					exs := []model.Exchange{
						b.linkAufnahme(linkSet, "$expand="+f.nav, linkSeite(quelleLink("1", teile[0]))),
						b.linkAufnahme(linkSet, "$expand="+f.nav, linkSeite(quelleLink("1", teile[1]))),
					}
					if gewoehnlich {
						e := linkEnt("Shop.Quelle", "1")
						e.Properties[1].Wert.Text = "anderer-Name"
						b.collection(linkSet, "$top=1", seite(e))
					}
					r, err := w.importiere(anfrage())
					var fehler *inbound.Fehler
					var k *model.KonfliktFehler
					if r != (inbound.ImportErgebnis{}) || !errors.As(err, &fehler) || fehler.Code != model.CodeE6101 ||
						!errors.Is(err, model.ErrKonflikt) || !errors.Is(err, model.ErrDatenUngueltig) || !errors.As(err, &k) {
						t.Fatalf("Konflikt: %+v, %v", r, err)
					}
					if gewoehnlich {
						linkAufrufe(t, w)
						if k.Ursache != model.KonfliktWert {
							t.Errorf("gewöhnlicher Konflikt hat Vorrang: %+v", k)
						}
					} else {
						linkAufrufe(t, w, exs...)
						if k.Ursache != model.KonfliktNavigation || k.EntitySet != linkSet || k.Property != f.nav || k.Erste != exs[0].ID || k.Zweite != exs[1].ID {
							t.Errorf("Linkkonfliktfelder: %+v", k)
						}
					}
					for _, wert := range []string{"normal-", "anderer-Name"} {
						if strings.Contains(err.Error(), wert) {
							t.Errorf("Fehler enthält Payload-Wert: %v", err)
						}
					}
					linkKeineSchreibungen(t, w)
				})
			}
		}
	}
}

// P1/I6/I7: der gemeinsame Folgebefund wird in der Prüfungsfolge beider Ketten verglichen.
func TestLinkspurKonfliktrangGemeinsameSeite(t *testing.T) {
	for _, ersteTeilweise := range []bool{false, true} {
		w, b := linkWelt(t, false)
		q := linkFolgeQuery(1)
		s := linkMitFolge(linkSeite(quelleLink("2")), "?"+q)
		s.AnzahlUnbrauchbar = ersteTeilweise
		a := b.linkAufnahme(linkSet, "$expand=Viele", s)
		c := b.linkAufnahme(linkSet, "$expand=Viele&$orderby=Label", linkMitFolge(linkSeite(quelleLink("1", teil(mehr, model.LinkComplete, linkZiel("12", "")))), "?"+q))
		f := b.linkAufnahme(linkSet, q, linkSeite(quelleLink("1", teil(mehr, model.LinkComplete, linkZiel("11", "")))))
		_, err := w.importiere(anfrage())
		var k *model.KonfliktFehler
		if !errors.As(err, &k) || k.Erste != f.ID || k.Zweite != c.ID || k.Ursache != model.KonfliktNavigation {
			t.Errorf("Konfliktfolge gemeinsamer Seite: %v", err)
		}
		linkAufrufe(t, w, a, f, c)
		linkKeineSchreibungen(t, w)
	}
}

// P1: konkurrierende Konflikte auf derselben Seite folgen der Quellfolge
// und der vom Codec in Query-Reihenfolge gelieferten Mitgliedsfolge.
func TestLinkspurKonfliktrangQuellenUndNavigationen(t *testing.T) {
	for _, achse := range []string{"quellen", "navigationen"} {
		for _, umgekehrt := range []bool{false, true} {
			w, b := linkWelt(t, false)
			a := b.linkAufnahme(linkSet, "$expand=Viele,Ein", linkSeite(
				quelleLink("1", teil(mehr, model.LinkComplete), teil(ein, model.LinkComplete)),
				quelleLink("2", teil(mehr, model.LinkComplete), teil(ein, model.LinkComplete))))
			names := []string{mehr, ein}
			if umgekehrt {
				slices.Reverse(names)
			}
			var q []model.Linkquelle
			switch achse {
			case "quellen":
				keys := []string{"1", "2"}
				if umgekehrt {
					slices.Reverse(keys)
				}
				q = []model.Linkquelle{quelleLink(keys[0], teil(names[0], model.LinkComplete, linkZiel("11", ""))), quelleLink(keys[1], teil(names[1], model.LinkComplete, linkZiel("12", "")))}
			case "navigationen":
				q = []model.Linkquelle{quelleLink("1", teil(names[0], model.LinkComplete, linkZiel("11", "")), teil(names[1], model.LinkComplete, linkZiel("12", "")))}
			}
			e := b.linkAufnahme(linkSet, "$expand="+strings.Join(names, ",")+"&$orderby=Label", linkSeite(q...))
			_, err := w.importiere(anfrage())
			var k *model.KonfliktFehler
			if !errors.As(err, &k) || k.Property != names[0] || k.Erste != a.ID || k.Zweite != e.ID {
				t.Errorf("%s / %v: Konflikt %v", achse, names, err)
			}
			linkKeineSchreibungen(t, w)
		}
	}
}

// seitenKette zeichnet die Seiten in ihrer Lesefolge auf. Ein zweiter Start
// verweist auf dieselbe erste Folgeseite und steht in der Session davor.
func seitenKette(b *bauer, nav string, seiten []model.Linkseite, ueberlappt *model.Linkseite) ([]model.Exchange, model.Exchange) {
	var exs []model.Exchange
	var zweiter model.Exchange
	query := func(i int) string {
		q := "$expand=" + nav
		if i > 0 {
			q += fmt.Sprintf("&$skiptoken=%d", i)
		}
		return q
	}
	for i, s := range seiten {
		if i+1 < len(seiten) {
			s = linkMitFolge(s, "?"+query(i+1))
		}
		exs = append(exs, b.linkAufnahme(linkSet, query(i), s))
		if i == 0 && ueberlappt != nil {
			zweiter = b.linkAufnahme(linkSet, query(0)+"&$orderby=Label", linkMitFolge(*ueberlappt, "?"+query(1)))
		}
	}
	return exs, zweiter
}

func linkSeitenKonflikt(t *testing.T, w *welt, nav string, erste, zweite model.Exchange, gelesen []model.Exchange) {
	t.Helper()
	r, err := w.importiere(anfrage())
	var f *inbound.Fehler
	var k *model.KonfliktFehler
	if r != (inbound.ImportErgebnis{}) || !errors.As(err, &f) || f.Code != model.CodeE6101 || f.Status != 422 ||
		!errors.Is(err, model.ErrKonflikt) || !errors.Is(err, model.ErrDatenUngueltig) || !errors.As(err, &k) ||
		k.Ursache != model.KonfliktNavigation || k.EntitySet != linkSet || k.Property != nav || k.Erste != erste.ID || k.Zweite != zweite.ID {
		t.Errorf("Konfliktfolge %s -> %s (%s): %v / %+v", erste.ID, zweite.ID, nav, err, k)
	}
	linkAufrufe(t, w, gelesen...)
	linkKeineSchreibungen(t, w)
}

// P1: alle früher/später-Paare innerhalb einer Kette mit zwei bis vier
// Seiten. Wiederholte gleichwertige Belege zwischen den Konfliktseiten und
// weitere kollidierende Mitglieder danach dürfen den ersten Rang nicht ändern.
func TestLinkspurKonfliktrangSeiten(t *testing.T) {
	ziele := func(key string) model.Linkziel { return linkZiel(key, "") }
	for _, f := range []struct {
		nav   string
		a, b  model.Linkteilbefund
		offen bool
	}{
		{mehr, teil(mehr, model.LinkComplete), teil(mehr, model.LinkComplete, ziele("11")), false},
		{mehr, teil(mehr, model.LinkComplete, ziele("11")), teil(mehr, model.LinkComplete, ziele("12")), false},
		{mehr, teil(mehr, model.LinkComplete, ziele("11")), teil(mehr, model.LinkPartial, ziele("12")), false},
		{mehr, teil(mehr, model.LinkComplete), teil(mehr, model.LinkPartial, ziele("11")), false},
		{ein, teil(ein, model.LinkComplete), teil(ein, model.LinkComplete, ziele("11")), false},
		{ein, teil(ein, model.LinkComplete, ziele("11")), teil(ein, model.LinkComplete, ziele("12")), false},
		{ein, teil(ein, model.LinkComplete, ziele("11")), teil(ein, model.LinkPartial, ziele("12")), false},
		{ein, teil(ein, model.LinkComplete), teil(ein, model.LinkPartial, ziele("11")), false},
		{ein, teil(ein, model.LinkPartial, ziele("11")), teil(ein, model.LinkPartial, ziele("12")), false},
		{ein, teil(ein, model.LinkComplete, ziele("11")), teil(ein, model.LinkComplete, ziele("12")), true},
	} {
		for n := 2; n <= 4; n++ {
			for i := 0; i < n; i++ {
				for j := i + 1; j < n; j++ {
					for _, umgekehrt := range []bool{false, true} {
						for _, ueberlappt := range []bool{false, true} {
							w, b := linkWelt(t, false)
							a, c := f.a, f.b
							if umgekehrt {
								a, c = c, a
							}
							seiten := make([]model.Linkseite, n)
							for pos := range seiten {
								q := quelleLink("2")
								if pos >= i && pos < j {
									q = quelleLink("1", a)
								}
								if pos >= j {
									q = quelleLink("1", c)
								}
								seiten[pos] = linkSeite(q)
							}
							if f.offen {
								seiten[n-1].Fortsetzung = model.Linkfortsetzung{Art: model.LinkUnbrauchbar}
							}
							var zweiter *model.Linkseite
							if ueberlappt {
								s := linkSeite(quelleLink("2"))
								zweiter = &s
							}
							exs, _ := seitenKette(b, f.nav, seiten, zweiter)
							linkSeitenKonflikt(t, w, f.nav, exs[i], exs[j], exs)
						}
					}
				}
			}
		}
	}
}

// P1: zwei vorherige positive Gegenpaare widersprechen demselben späteren
// vollständigen Mitglied; der erste frühere Exchange bestimmt den Konflikt.
func TestLinkspurKonfliktrangMehrereGegenpaare(t *testing.T) {
	for n := 3; n <= 4; n++ {
		for i := 0; i < n; i++ {
			for j := i + 1; j < n; j++ {
				for k := j + 1; k < n; k++ {
					for _, tausche := range []bool{false, true} {
						w, b := linkWelt(t, false)
						seiten := make([]model.Linkseite, n)
						for p := range seiten {
							seiten[p] = linkSeite(quelleLink("2"))
						}
						keys := []string{"11", "12"}
						if tausche {
							slices.Reverse(keys)
						}
						seiten[i] = linkSeite(quelleLink("1", teil(mehr, model.LinkPartial, linkZiel(keys[0], ""))))
						seiten[j] = linkSeite(quelleLink("1", teil(mehr, model.LinkPartial, linkZiel(keys[1], ""))))
						seiten[k] = linkSeite(quelleLink("1", teil(mehr, model.LinkComplete)))
						exs, _ := seitenKette(b, mehr, seiten, nil)
						linkSeitenKonflikt(t, w, mehr, exs[i], exs[k], exs)
					}
				}
			}
		}
	}
}

// P1: die erste vorläufige Kette beobachtet zwei positive Paare. Ihre
// gemeinsame Seite wird in der zweiten geschlossenen Kette erneut
// ausgewertet und kollidiert mit dem früher geprüften späteren Exchange.
func TestLinkspurKonfliktrangAusCache(t *testing.T) {
	for n := 3; n <= 5; n++ {
		for i := 1; i < n; i++ {
			for j := i + 1; j < n; j++ {
				for _, tausche := range []bool{false, true} {
					w, b := linkWelt(t, false)
					seiten := make([]model.Linkseite, n)
					for pos := range seiten {
						seiten[pos] = linkSeite(quelleLink("2"))
					}
					seiten[0].AnzahlUnbrauchbar = true
					keys := []string{"11", "12"}
					if tausche {
						slices.Reverse(keys)
					}
					seiten[i] = linkSeite(quelleLink("1", teil(mehr, model.LinkComplete, linkZiel(keys[0], ""))))
					for k := j; k < n; k++ {
						seiten[k] = linkSeite(quelleLink("1", teil(mehr, model.LinkComplete, linkZiel(keys[1], ""))))
					}
					zweiter := linkSeite(quelleLink("2"))
					exs, c := seitenKette(b, mehr, seiten, &zweiter)
					linkSeitenKonflikt(t, w, mehr, exs[j], exs[i], append(slices.Clone(exs), c))
				}
			}
		}
	}
}

// P1/P3: ein konkretes Mitglied an jeder Seitenposition trägt bei
// complete den gesamten geschlossenen Kettenbeleg, bei partial seine Seite.
func TestLinkspurSeitenprovenienz(t *testing.T) {
	for n := 2; n <= 4; n++ {
		for i := 0; i < n; i++ {
			for _, offen := range []bool{false, true} {
				for _, status := range []model.Linkstatus{model.LinkComplete, model.LinkPartial} {
					for _, ueberlappt := range []bool{false, true} {
						w, b := linkWelt(t, false)
						seiten := make([]model.Linkseite, n)
						for pos := range seiten {
							seiten[pos] = linkSeite(quelleLink("2"))
						}
						seiten[i] = linkSeite(quelleLink("1", teil(mehr, status, linkZiel("11", ""))))
						if offen {
							seiten[n-1].Fortsetzung = model.Linkfortsetzung{Art: model.LinkUnbrauchbar}
						}
						var zweiter *model.Linkseite
						if ueberlappt {
							s := linkSeite(quelleLink("2"))
							zweiter = &s
						}
						exs, c := seitenKette(b, mehr, seiten, zweiter)
						linkImport(t, w)
						belege := []model.Exchange{exs[i]}
						wantStatus := "partial"
						if !offen && status == model.LinkComplete {
							wantStatus = "complete"
							belege = slices.Clone(exs)
							if ueberlappt && i > 0 {
								belege = slices.Insert(belege, 1, c)
							}
						}
						gelesen := slices.Clone(exs)
						if ueberlappt {
							gelesen = append(gelesen, c)
						}
						linkAufrufe(t, w, gelesen...)
						linkPruefeManifest(t, w, linkSoll("1", mehr, wantStatus, []string{"11"}, belege...))
					}
				}
			}
		}
	}
}

// P2/P3: alle Manifestzustände, Reihenfolge, Hash des tatsächlichen Blobs und gewöhnlicher Report.
func TestLinkspurManifestHash(t *testing.T) {
	w, b := linkWelt(t, true)
	e := b.linkAufnahme(linkSet, "$expand=Viele,Ein", linkSeite(
		quelleLink("2", teil(mehr, model.LinkPartial), teil(ein, model.LinkComplete)),
		quelleLink("1", teil(mehr, model.LinkComplete, linkZiel("13", ""), linkZiel("11", ""), linkZiel("13", "")), teil(ein, model.LinkComplete))))
	r := linkImport(t, w)
	linkPruefeManifest(t, w, linkSoll("1", ein, "complete", nil, e), linkSoll("1", mehr, "complete", []string{"11", "13"}, e),
		linkSoll("2", ein, "complete", nil, e), linkSoll("2", mehr, "partial", nil, e))
	m, raw := linkRaw(t, w)
	if len(m) != 13 || string(m["manifest_version"]) != "1" || strings.Contains(r.Import.ReportJSON, "link_evidence") {
		t.Errorf("Manifestglieder oder Report: %v / %s", m, r.Import.ReportJSON)
	}
	snap := w.snapshots.m[r.Import.BaselineSnapshotID]
	hash := refVon(raw)
	if snap.StateHash != hash || snap.StateBlob != hash || !bytes.Equal(w.blobs.inhalt[hash], raw) || len(w.imports.pubs) != 1 ||
		!reflect.DeepEqual(w.imports.pubs[0].Snapshot, snap) {
		t.Errorf("veröffentlichter Hash oder Blob != %s: %+v", hash, snap)
	}
	if snap.MetadataHash == hash {
		t.Error("Manifest-Hash ist keine Metadatenkennung")
	}
}

// P3: bei gewöhnlich gleichen Manifestgliedern ändern allein die Linkbytes den veröffentlichten Hash.
func TestLinkspurHashDecktEvidenz(t *testing.T) {
	var hash string
	var control []byte
	for i, key := range []string{"11", "12"} {
		w, b := linkWelt(t, false)
		e := b.linkAufnahme(linkSet, "$expand=Viele", linkSeite(quelleLink("1", teil(mehr, model.LinkComplete, linkZiel(key, "")))))
		r := linkImport(t, w)
		linkPruefeManifest(t, w, linkSoll("1", mehr, "complete", []string{key}, e))
		m, raw := linkRaw(t, w)
		snap := w.snapshots.m[r.Import.BaselineSnapshotID]
		if snap.StateHash != refVon(raw) || snap.StateBlob != snap.StateHash {
			t.Errorf("Hash der Linkbytes: %+v", snap)
		}
		delete(m, "link_evidence")
		grund, err := jsonKanon(m)
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			hash, control = snap.StateHash, grund
		} else if snap.StateHash == hash || !bytes.Equal(control, grund) {
			t.Errorf("Hash ohne eigenständige Linkbytes oder abweichende gewöhnliche Glieder: %q, %q", hash, snap.StateHash)
		}
	}
}

// P4: Erfolg, Datenformatfehler, technischer Fehler, Strom-/Open-Fehler, Kontext und Close.
func TestLinkspurLesefehler(t *testing.T) {
	format := &model.DatenFehler{Ursache: model.DatenSyntax, Ort: "/d"}
	for _, op := range []string{"Blobs.Open", "Read", linkOp, "Close"} {
		for _, fehler := range []error{
			errPlatte, outbound.ErrBlobFehlt, outbound.ErrBlobBeschaedigt, model.ErrUngueltig, format,
			context.Canceled, errors.Join(context.DeadlineExceeded, format),
		} {
			t.Run(op+"/"+fehler.Error(), func(t *testing.T) {
				w, b := linkWelt(t, false)
				q := linkFolgeQuery(1)
				a := b.linkAufnahme(linkSet, "$expand=Viele", linkMitFolge(linkSeite(quelleLink("1", teil(mehr, model.LinkComplete, linkZiel("11", "")))), "?"+q))
				f := b.linkAufnahme(linkSet, q, linkSeite(quelleLink("2", teil(mehr, model.LinkComplete))))
				n := 1
				if op == "Blobs.Open" || op == "Close" {
					n = 5
				}
				// Ein Stromfehler ist der vom Read stammende Fehler. Der Codec
				// liefert die Stromfehler unverändert; die echten Blob-Stromfehler
				// haben die technischen Klassen des Blob-Vertrags.
				if op == "Read" && fehler == format {
					return
				}
				w.p.scheitere(op, n, fehler)
				r, err := w.importiere(anfrage())
				switch {
				case op == "Close":
					if err != nil {
						t.Fatalf("Close ersetzt das Lesen nicht: %v", err)
					}
					linkPruefeManifest(t, w, linkSoll("1", mehr, "complete", []string{"11"}, a, f), linkSoll("2", mehr, "complete", nil, a, f))
					linkAufrufe(t, w, a, f)
				case op == linkOp && fehler == format:
					if err != nil {
						t.Fatalf("Formatfehler als fataler Portfehler: %v", err)
					}
					linkPruefeManifest(t, w)
					linkAufrufe(t, w, a)
				default:
					if r != (inbound.ImportErgebnis{}) || !errors.Is(err, fehler) {
						t.Errorf("fataler Fehler %v, Ergebnis %+v (erwartet %v)", err, r, fehler)
					}
					if errors.Is(fehler, context.Canceled) || errors.Is(fehler, context.DeadlineExceeded) {
						if err != fehler {
							t.Errorf("Kontextfehler umgeformt: %v", err)
						}
					}
					linkKeineSchreibungen(t, w)
					if op == "Blobs.Open" {
						linkAufrufe(t, w)
					} else {
						linkAufrufe(t, w, a)
					}
				}
			})
		}
	}
}

// P4: Fehler auf der von zwei Starts gemeinsam referenzierten Folgeseite.
func TestLinkspurFolgeLesefehler(t *testing.T) {
	for _, ziel := range []struct {
		op string
		n  int
	}{{"Blobs.Open", 6}, {"Read", 3}, {"Read", 4}, {linkOp, 2}, {"Close", 6}} {
		for _, fehler := range []error{errPlatte, context.Canceled} {
			t.Run(fmt.Sprint(ziel, fehler), func(t *testing.T) {
				w, b := linkWelt(t, false)
				q := linkFolgeQuery(1)
				a := b.linkAufnahme(linkSet, "$expand=Viele", linkMitFolge(linkSeite(quelleLink("1", teil(mehr, model.LinkComplete, linkZiel("11", "")))), "?"+q))
				c := b.linkAufnahme(linkSet, "$expand=Viele&$orderby=Label", linkMitFolge(linkSeite(quelleLink("1")), "?"+q))
				f := b.linkAufnahme(linkSet, q, linkSeite(quelleLink("2", teil(mehr, model.LinkComplete))))
				w.p.scheitere(ziel.op, ziel.n, fehler)
				r, err := w.importiere(anfrage())
				if ziel.op == "Close" {
					if err != nil {
						t.Fatalf("Close: %v", err)
					}
					linkAufrufe(t, w, a, f, c)
					linkPruefeManifest(t, w, linkSoll("1", mehr, "complete", []string{"11"}, a, f), linkSoll("2", mehr, "complete", nil, a, c, f))
					return
				}
				if r != (inbound.ImportErgebnis{}) || !errors.Is(err, fehler) {
					t.Errorf("Folgefehler: %+v %v", r, err)
				}
				if ziel.op == "Blobs.Open" {
					linkAufrufe(t, w, a)
				} else {
					linkAufrufe(t, w, a, f)
				}
				linkKeineSchreibungen(t, w)
			})
		}
	}
}

// linkFehlerKlasse trägt den Code und Status der Abbildung mit Gegenstand
// Sonstiges (SPEC-109 Nr. 5, SPEC-127 Nr. 17/19 g). Code 0 ist Kontext.
type linkFehlerKlasse struct {
	fehler error
	code   model.Code
	status int
}

func linkFehlerKlassen() []linkFehlerKlasse {
	var faelle []linkFehlerKlasse
	for _, f := range portFehler() {
		code, status := erwarteterCode("Sonstiges", f.name)
		faelle = append(faelle, linkFehlerKlasse{f.err, code, status})
	}
	for _, fehler := range []error{errors.Join(model.ErrUngueltig, outbound.ErrBlobFehlt), errors.Join(outbound.ErrBlobFehlt, model.ErrUngueltig)} {
		faelle = append(faelle, linkFehlerKlasse{fehler, model.CodeE3001, 500})
	}
	for _, fehler := range kontextNebenFehler() {
		faelle = append(faelle, linkFehlerKlasse{fehler: fehler})
	}
	for _, ctxErr := range []error{context.Canceled, context.DeadlineExceeded} {
		faelle = append(faelle, linkFehlerKlasse{fehler: ctxErr})
		neben := &model.DatenFehler{Ursache: model.DatenSyntax}
		faelle = append(faelle, linkFehlerKlasse{fehler: errors.Join(ctxErr, neben)}, linkFehlerKlasse{fehler: errors.Join(neben, ctxErr)}, linkFehlerKlasse{fehler: fmt.Errorf("%w: %w", ctxErr, neben)})
	}
	return faelle
}

// linkFehlerKetten liefert einen Start, zwei Folgeseiten und einen zweiten,
// überlappenden Start. Das Ende belegt allein das erste konkrete Mitglied.
func linkFehlerKetten(t *testing.T) (*welt, []model.Exchange) {
	t.Helper()
	w, b := linkWelt(t, false)
	q, r := linkFolgeQuery(1), linkFolgeQuery(2)
	a := b.linkAufnahme(linkSet, "$expand=Viele", linkMitFolge(linkSeite(quelleLink("1", teil(mehr, model.LinkComplete, linkZiel("11", "")))), "?"+q))
	weiterer := b.linkAufnahme(linkSet, "$expand=Viele&$orderby=Label", linkMitFolge(linkSeite(quelleLink("2")), "?"+q))
	f := b.linkAufnahme(linkSet, q, linkMitFolge(linkSeite(quelleLink("2")), "?"+r))
	g := b.linkAufnahme(linkSet, r, linkSeite(quelleLink("2")))
	return w, []model.Exchange{a, f, g, weiterer}
}

// P4: jede Lesestelle an beiden Starts und an beiden Folgeschritten
// mit technischen und einfachen/zusammengesetzten Kontextfehlern.
func TestLinkspurFehlervertrag(t *testing.T) {
	for pos := range 4 {
		for _, op := range []string{"Blobs.Open", linkOp, "Read1", "Read2", "Close"} {
			for i, klasse := range linkFehlerKlassen() {
				for j, fehler := range []error{klasse.fehler, fmt.Errorf("Port: %w", klasse.fehler), errors.Join(klasse.fehler, errPlatte)} {
					t.Run(fmt.Sprint(pos, "/", op, "/", i, "/", j), func(t *testing.T) {
						w, seiten := linkFehlerKetten(t)
						ctx := context.WithValue(context.Background(), satzCtxSchluessel{}, "Fehlervertrag")
						w.start()
						aufruf, n := op, pos+1
						switch op {
						case "Blobs.Open", "Close":
							n = 5 + pos
						case "Read1", "Read2":
							aufruf, n = "Read", 2*pos+1
							if op == "Read2" {
								n++
							}
						}
						w.p.scheitere(aufruf, n, fehler)
						r, err := w.imp.Import(ctx, anfrage())
						if op == "Close" {
							if err != nil || !r.Neu {
								t.Fatalf("Close-Ergebnis %v %v", r.Neu, err)
							}
							linkAufrufe(t, w, seiten...)
							linkPruefeManifest(t, w, linkSoll("1", mehr, "complete", []string{"11"}, seiten[:3]...))
							return
						}
						linkPruefeLesefehler(t, r, err, fehler, klasse)
						linkPruefeFehleraufrufe(ctx, t, w, seiten, pos, op)
					})
				}
			}
		}
	}
}

func linkPruefeLesefehler(t *testing.T, r inbound.ImportErgebnis, err, ursache error, klasse linkFehlerKlasse) {
	t.Helper()
	if r != (inbound.ImportErgebnis{}) {
		t.Errorf("Ergebnis nach Lesefehler: %+v", r)
	}
	var f *inbound.Fehler
	if klasse.code == 0 {
		if err != ursache || errors.As(err, &f) {
			t.Errorf("Kontextfehler %v (%T), erwartet derselbe Fehlerwert %v (%T) ohne Code", err, err, ursache, ursache)
		}
		return
	}
	if !errors.As(err, &f) || f.Code != klasse.code || f.Status != klasse.status || !errors.Is(f.Ursache, ursache) {
		t.Errorf("Lesefehler %v (%+v), erwartet Code %v, Status %d und erreichbare Ursache %v", err, f, klasse.code, klasse.status, ursache)
	}
}

// linkPruefeFehleraufrufe prüft die Portfolge ab dem ersten Link-Open
// einschließlich des letzten Read und der einzigen zulässigen Bereinigung.
func linkPruefeFehleraufrufe(ctx context.Context, t *testing.T, w *welt, seiten []model.Exchange, pos int, op string) {
	t.Helper()
	gelesen := pos + 1
	if op == "Blobs.Open" {
		gelesen--
	}
	linkAufrufe(t, w, seiten[:gelesen]...)
	linkKeineSchreibungen(t, w)
	for i := 0; i < gelesen; i++ {
		linkArgs(ctx, t, w, seiten[i], i, linkNav(mehr))
	}
	openArgs, openCtxs := w.p.argsVon("Blobs.Open"), w.p.ctxVon("Blobs.Open")
	if len(openArgs) != 5+pos || len(openCtxs) != 5+pos {
		t.Errorf("Anzahl Open nach Fehler: %d / %d, erwartet %d", len(openArgs), len(openCtxs), 5+pos)
	} else {
		for i := 0; i <= pos; i++ {
			if openArgs[4+i][0] != seiten[i].ResponseBlob || openCtxs[4+i] != ctx {
				t.Errorf("Open-Argumente auf Linkseite %d: %v / %v", i, openArgs[4+i], openCtxs[4+i])
			}
		}
	}
	var want []string
	for range pos {
		want = append(want, "Blobs.Open", linkOp, "Read", "Read", "Close")
	}
	want = append(want, "Blobs.Open")
	if op != "Blobs.Open" {
		want = append(want, linkOp)
		if op == "Read1" || op == "Read2" {
			want = append(want, "Read")
		}
		if op == "Read2" {
			want = append(want, "Read")
		}
		want = append(want, "Close")
	}
	folge := w.p.folge()
	n := 0
	for i, ereignis := range folge {
		if ereignis == "Blobs.Open" {
			n++
		}
		if n == 5 {
			if !slices.Equal(folge[i:], want) {
				t.Errorf("Portfolge nach erster Linkseite: %v, erwartet %v", folge[i:], want)
			}
			return
		}
	}
	t.Errorf("Erster Link-Open fehlt in %v", folge)
}

func TestLinkspurKontextHaltepunkte(t *testing.T) {
	for _, op := range []string{"Blobs.Open", "Read", linkOp, "Close"} {
		for _, nebenfehler := range []error{nil, errPlatte, &model.DatenFehler{Ursache: model.DatenSyntax}} {
			t.Run(fmt.Sprint(op, "/", nebenfehler), func(t *testing.T) {
				w, b := linkWelt(t, false)
				q := linkFolgeQuery(1)
				a := b.linkAufnahme(linkSet, "$expand=Viele", linkMitFolge(linkSeite(quelleLink("1", teil(mehr, model.LinkComplete, linkZiel("11", "")))), "?"+q))
				b.linkAufnahme(linkSet, q, linkSeite(quelleLink("2")))
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				n := 1
				if op == "Blobs.Open" || op == "Close" {
					n = 5
				}
				w.p.setzeHaken(op, func(aufruf int) {
					if aufruf == n {
						cancel()
					}
				})
				if nebenfehler != nil {
					w.p.scheitere(op, n, nebenfehler)
				}
				w.start()
				r, err := w.imp.Import(ctx, anfrage())
				if r != (inbound.ImportErgebnis{}) || err != context.Canceled {
					t.Errorf("Kontext an %s: %v, %+v", op, err, r)
				}
				linkKeineSchreibungen(t, w)
				if op == "Blobs.Open" {
					linkAufrufe(t, w)
				} else {
					linkAufrufe(t, w, a)
				}
			})
		}
	}
}

// P4: der isolierte Cachetreffer trägt den übergebenen Kontext für beide gespeicherten Befundformen.
func TestLinkspurCacheKontext(t *testing.T) {
	for _, lesbar := range []bool{true, false} {
		w, b := linkWelt(t, false)
		ex := b.linkAufnahme(linkSet, "$expand=Viele", linkSeite(quelleLink("1", teil(mehr, model.LinkComplete))))
		if !lesbar {
			v := w.daten.nachRef[ex.ResponseBlob]
			v.err = &model.DatenFehler{Ursache: model.DatenSyntax}
			w.daten.nachRef[ex.ResponseBlob] = v
		}
		w.start()
		ctx, cancel := context.WithCancel(context.Background())
		cache := map[string]*model.Linkseite{}
		aufruf := func() (*model.Linkseite, error) {
			return w.imp.LiesLinkseite(ctx, cache, ex, w.meta.vorgabe.modell, linkSet, []model.Linknavigation{linkNav(mehr)}, w.daten)
		}
		got, err := aufruf()
		if err != nil || (got != nil) != lesbar {
			t.Fatalf("erste Lesung: %v, %v", got, err)
		}
		linkArgs(ctx, t, w, ex, 0, linkNav(mehr))
		folge := w.p.folge()
		wieder, err := aufruf()
		if err != nil || wieder != got || !slices.Equal(folge, w.p.folge()) {
			t.Errorf("Cachetreffer: %v, %v, %v", wieder, err, w.p.folge())
		}
		cancel()
		null, err := aufruf()
		if null != nil || err != context.Canceled || !slices.Equal(folge, w.p.folge()) {
			t.Errorf("abgebrochener Cachetreffer: %v, %v, %v", null, err, w.p.folge())
		}
		linkAufrufe(t, w, ex)
	}
}

// P4: auch am ersten Zugriff wird der Kontext vor dem Port und nach Close
// geprüft, bevor ein Lesebefund in den Cache gelangt.
func TestLinkspurCacheMissKontext(t *testing.T) {
	for _, op := range []string{"vorher", "Blobs.Open", linkOp, "Close"} {
		for _, lesbar := range []bool{true, false} {
			w, b := linkWelt(t, false)
			e := b.linkAufnahme(linkSet, "$expand=Viele", linkSeite(quelleLink("1", teil(mehr, model.LinkComplete))))
			if !lesbar {
				v := w.daten.nachRef[e.ResponseBlob]
				v.err = &model.DatenFehler{Ursache: model.DatenSyntax}
				w.daten.nachRef[e.ResponseBlob] = v
			}
			w.start()
			ctx, cancel := context.WithCancel(context.Background())
			if op == "vorher" {
				cancel()
			} else {
				w.p.setzeHaken(op, func(int) { cancel() })
			}
			cache := map[string]*model.Linkseite{}
			got, err := w.imp.LiesLinkseite(ctx, cache, e, w.meta.vorgabe.modell, linkSet, []model.Linknavigation{linkNav(mehr)}, w.daten)
			cancel()
			if got != nil || err != context.Canceled || len(cache) != 0 {
				t.Errorf("%s Erfolg=%v: %v %v, Cache %v", op, lesbar, got, err, cache)
			}
			switch op {
			case "vorher":
				if w.p.anzahl("Blobs.Open") != 0 {
					t.Error("Open nach Kontextfehler")
				}
			case "Blobs.Open":
				if w.p.anzahl("Blobs.Open") != 1 || w.p.anzahl(linkOp) != 0 || w.p.anzahl("Close") != 1 {
					t.Errorf("Abbruch nach Open: %v", w.p.folge())
				}
			default:
				linkAufrufe(t, w, e)
			}
		}
	}
}

// P5/P6: Fehler vor und nach Publish, Veröffentlichung und Wiederholung mit dem gespeicherten Hash.
func TestLinkspurPublikationsfolge(t *testing.T) {
	for i, op := range []string{"Blobs.Begin", "Write", "Commit", "Imports.Publish", "Metadaten.SetMetadata"} {
		for _, fehler := range []error{errPlatte, context.DeadlineExceeded} {
			t.Run(op+"/"+fehler.Error(), func(t *testing.T) {
				w, b := linkWelt(t, false)
				e := b.linkAufnahme(linkSet, "$expand=Viele", linkSeite(quelleLink("1", teil(mehr, model.LinkComplete))))
				w.p.scheitere(op, 1, fehler)
				r, err := w.importiere(anfrage())
				if r != (inbound.ImportErgebnis{}) || !errors.Is(err, fehler) {
					t.Errorf("Fehler der Schreibfolge: %v, %+v", err, r)
				}
				ops := []string{"Blobs.Begin", "Write", "Commit", "Imports.Publish", "Metadaten.SetMetadata"}
				for j, n := range ops {
					want := 0
					if j <= i {
						want = 1
					}
					if got := w.p.anzahl(n); got != want {
						t.Errorf("%s %d mal, erwartet %d", n, got, want)
					}
				}
				abort := 0
				if i == 1 || i == 2 {
					abort = 1
				}
				if got := w.p.anzahl("Abort"); got != abort {
					t.Errorf("Abort %d, erwartet %d", got, abort)
				}
				if i < 4 {
					if len(w.imports.m) != 0 {
						t.Error("vor Publish eine Baseline veröffentlicht")
					}
					return
				}
				imp := w.imports.m[anfrage().ImportID]
				snap := w.snapshots.m[imp.BaselineSnapshotID]
				linkPruefeManifest(t, w, linkSoll("1", mehr, "complete", nil, e))
				linkAufrufe(t, w, e)
				if snap.StateBlob != snap.StateHash || snap.StateHash != refVon(w.blobs.inhalt[snap.StateBlob]) {
					t.Errorf("bestätigter Hash ungültig: %+v", snap)
				}
				wieder, err := w.importiere(anfrage())
				if err != nil || wieder.Neu || wieder.Import != imp || w.p.anzahl("Metadaten.SetMetadata") != 2 || w.p.anzahl("Imports.Publish") != 1 {
					t.Errorf("Wiederholung: %+v %v", wieder, err)
				}
				linkAufrufe(t, w, e)
			})
		}
	}
}

func TestLinkspurWiederholungAltbestand(t *testing.T) {
	w, b := linkWelt(t, false)
	e := b.linkAufnahme(linkSet, "$expand=Viele", linkSeite(quelleLink("1", teil(mehr, model.LinkComplete))))
	satz := w.konfig.Dienste[0].Codecs
	w.konfig.Dienste[0].Codecs = nil
	alt := linkImport(t, w)
	linkPruefeManifest(t, w)
	altsnap := w.snapshots.m[alt.Import.BaselineSnapshotID]
	altraw := bytes.Clone(w.blobs.inhalt[altsnap.StateBlob])
	w.konfig.Dienste[0].Codecs = satz
	w.start()
	wieder, err := w.importiere(anfrage())
	if err != nil || wieder.Neu || wieder.Import != alt.Import || w.p.anzahl(linkOp) != 0 {
		t.Fatalf("Altimport erneut analysiert: %+v %v", wieder, err)
	}
	a := anfrage()
	a.MetadataHash = w.snapshots.m[alt.Import.BaselineSnapshotID].MetadataHash
	if r, err := w.importiere(a); r != (inbound.ImportErgebnis{}) || !errors.Is(err, outbound.ErrBereitsVorhanden) {
		t.Errorf("abweichende Anfrage gleicher ID: %+v %v", r, err)
	}
	for i := range 2 {
		a := anfrage()
		a.ImportID = fmt.Sprintf("neu-%d", i)
		r, err := w.importiere(a)
		if err != nil || !r.Neu {
			t.Fatalf("neue Kennung %d: %+v %v", i, r, err)
		}
		linkPruefeManifest(t, w, linkSoll("1", mehr, "complete", nil, e))
		snap := w.snapshots.m[r.Import.BaselineSnapshotID]
		if snap.StateHash == altsnap.StateHash || !bytes.Equal(altraw, w.blobs.inhalt[altsnap.StateBlob]) || snap.MetadataHash != altsnap.MetadataHash {
			t.Error("Hash oder Altbestand bei neuer Baseline")
		}
	}
	linkAufrufe(t, w, e, e)
}

// P8: beide Aufrufe sehen neu; der Fake nimmt genau einen Publish an.
// Verschiedene IDs behalten je eigenen Linkleser-Aufruf auch bei gleicher Exchange-Identität.
func TestLinkspurParallel(t *testing.T) {
	for _, gleich := range []bool{true, false} {
		t.Run(fmt.Sprint(gleich), func(t *testing.T) {
			w, b := linkWelt(t, false)
			e := b.linkAufnahme(linkSet, "$expand=Viele", linkSeite(quelleLink("1", teil(mehr, model.LinkComplete, linkZiel("11", "")))))
			getTor := neueSchranke(2)
			pubTor := neueSchranke(2)
			w.p.setzeHaken("Imports.Get", func(int) { getTor.warte() })
			w.p.setzeHaken("Imports.Publish", func(int) { pubTor.warte() })
			w.start()
			var wg sync.WaitGroup
			out := make([]lauf, 2)
			ctxs := []context.Context{context.WithValue(context.Background(), satzCtxSchluessel{}, "A"), context.WithValue(context.Background(), satzCtxSchluessel{}, "B")}
			linkCacheFenster(ctxs[1], t, w)
			for i := range out {
				a := anfrage()
				if !gleich {
					a.ImportID = fmt.Sprintf("parallel-%d", i)
				}
				wg.Add(1)
				go func() {
					defer wg.Done()
					out[i].r, out[i].err = w.imp.Import(ctxs[i], a)
				}()
			}
			wg.Wait()
			getTor.pruefe(t, "Get")
			pubTor.pruefe(t, "Publish")
			publiziert := 0
			for i, l := range out {
				if l.err != nil {
					t.Fatalf("Import %d: %v", i, l.err)
				}
				if l.r.Neu {
					publiziert++
				}
				snap := w.snapshots.m[l.r.Import.BaselineSnapshotID]
				if snap.StateBlob == "" || refVon(w.blobs.inhalt[snap.StateBlob]) != snap.StateHash || !bytes.Contains(w.blobs.inhalt[snap.StateBlob], []byte(`"target_typed_keys":["11"]`)) {
					t.Errorf("inkonsistenter publizierter Zustand: %+v", snap)
				}
			}
			if gleich {
				if publiziert != 1 || out[0].r.Import != out[1].r.Import || len(w.imports.m) != 1 || len(w.snapshots.m) != 1 {
					t.Errorf("gleiche Kennung: %+v", out)
				}
			} else if publiziert != 2 || len(w.snapshots.m) != 2 {
				t.Errorf("verschiedene Kennungen: %+v", out)
			}
			linkAufrufe(t, w, e, e)
			got := w.p.ctxVon(linkOp)
			if len(got) != 2 || !slices.Contains(got, ctxs[0]) || !slices.Contains(got, ctxs[1]) {
				t.Errorf("Kontexte parallel: %v", got)
			}
		})
	}
}

// linkCacheFenster lässt den zweiten Aufruf bei gefülltem Cache des ersten
// aus seiner bereits begonnenen Session-Lesung zurückkehren.
func linkCacheFenster(zweiter context.Context, t *testing.T, w *welt) {
	t.Helper()
	tor := make(chan struct{})
	var einmal sync.Once
	w.p.setzeHaken("Exchanges.ListBySession", func(n int) {
		if w.p.ctxVon("Exchanges.ListBySession")[n-1] != zweiter {
			return
		}
		select {
		case <-tor:
		case <-time.After(fristSchranke):
			t.Error("erster Linklauf erreichte Begin nicht")
		}
	})
	w.p.setzeHaken("Blobs.Begin", func(int) { einmal.Do(func() { close(tor) }) })
}

func TestLinkspurParalleleDienste(t *testing.T) {
	w, b := linkWelt(t, false)
	a := b.linkAufnahme(linkSet, "$expand=Viele", linkSeite(quelleLink("1", teil(mehr, model.LinkComplete, linkZiel("11", "")))))
	s := neuerSatz(t, "zweiter", "zweiter", "ses-zwei", linkSet)
	s.modell = linkModell()
	s.meta.vorgabe.modell = s.modell
	s.satz.Linkseiten = s.daten
	w.konfig.Dienste = append(w.konfig.Dienste, baselineimport.Dienst{ID: s.id, UpstreamURL: upstream, Codecs: s.satz})
	w.sessions.m[s.ses] = model.Session{ID: s.ses, ServiceID: s.id, CreatedAt: t0(), Status: model.SessionComplete}
	b2 := &bauer{w: w, ses: s.ses}
	b2.metadaten("<edmx 1/>")
	for _, f := range []struct {
		set, query string
		v          datenVorgabe
	}{
		{linkSet, "$top=2", datenVorgabe{seite: seite(linkEnt("Shop.Quelle", "1"))}},
		{linkZielSet, "", datenVorgabe{seite: seite(linkEnt(linkBasis, "11"), linkEnt(linkKind, "12"))}},
		{"Andere", "", datenVorgabe{seite: seite()}},
		{linkSet, "$expand=Viele", datenVorgabe{linkseite: linkSeite(quelleLink("1", teil(mehr, model.LinkComplete, linkZiel("12", ""))))}},
	} {
		e := b2.roh("/"+f.set, f.query)
		s.daten.nachRef[e.ResponseBlob] = f.v
	}
	ctxs := []context.Context{context.WithValue(context.Background(), satzCtxSchluessel{}, "A"), context.WithValue(context.Background(), satzCtxSchluessel{}, "B")}
	linkCacheFenster(ctxs[1], t, w)
	getTor := neueSchranke(2)
	pubTor := neueSchranke(2)
	w.p.setzeHaken("Imports.Get", func(int) { getTor.warte() })
	w.p.setzeHaken("Imports.Publish", func(int) { pubTor.warte() })
	w.start()
	var wg sync.WaitGroup
	out := make([]lauf, 2)
	for i, anfrage := range []inbound.ImportAnfrage{anfrage(), s.anfrage()} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out[i].r, out[i].err = w.imp.Import(ctxs[i], anfrage)
		}()
	}
	wg.Wait()
	getTor.pruefe(t, "Get")
	pubTor.pruefe(t, "Publish")
	for i, l := range out {
		if l.err != nil || !l.r.Neu {
			t.Fatalf("Import je Dienst: %+v", l)
		}
		key := fmt.Sprint(i + 11)
		snap := w.snapshots.m[l.r.Import.BaselineSnapshotID]
		if !bytes.Contains(w.blobs.inhalt[snap.StateBlob], []byte(`"target_typed_keys":["`+key+`"]`)) {
			t.Errorf("Linkbeleg des Dienstes %d: %s", i, w.blobs.inhalt[snap.StateBlob])
		}
	}
	linkAufrufe(t, w, a)
	if s.p.anzahl(linkOp) != 1 || w.p.anzahl(linkOp) != 1 || s.p.ctxVon(linkOp)[0] != ctxs[1] || w.p.ctxVon(linkOp)[0] != ctxs[0] {
		t.Errorf("Linkslots je Dienst: %v / %v", w.p.folge(), s.p.folge())
	}
}
