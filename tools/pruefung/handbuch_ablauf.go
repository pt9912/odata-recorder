package main

import (
	"bytes"
	"os"
	"regexp"
	"slices"
	"strings"
	"syscall"
)

// Der Lauf mit Ablauf (SPEC-200 Nr. 6 e, 7 f, 7 h): der Abschnitt `--- Ablauf` der Beispiel-Datei, der
// Dauerlauf, den ein Signal beendet, und die Maske der Zeit der Textzeile. Anfragen (`anfrage`,
// `header`, `body`) und die Masken M2 und M3 trägt dieses Programm nicht; eine solche Zeile ist ein
// Verstoß der Datei.

const (
	ablaufZeile = "--- Ablauf"
	// zeitFeld ist der Anfang der Textzeile, die vor dem Signal gezählt wird.
	zeitFeld = "time="
)

// leseAblauf nimmt den Abschnitt `--- Ablauf` unmittelbar hinter der Kopfzeile von zeilen ab. Er
// trägt allein die Zeile `signal`; ohne ihn ist signal 0 und rest gleich zeilen. Die Zeile
// `--- Ablauf` an jeder anderen Stelle ist ein Verstoß (SPEC-200 Nr. 6 b, 6 e).
func leseAblauf(zeilen []string) (signal syscall.Signal, rest []string, grund string) {
	rest = zeilen
	if len(zeilen) > 0 && zeilen[0] == ablaufZeile {
		if slices.Index(zeilen, trennzeilen()[0]) != 2 {
			return 0, nil, "Ablauf: genau eine Zeile vor " + trennzeilen()[0]
		}
		switch zeilen[1] {
		case "signal SIGTERM":
			signal = syscall.SIGTERM
		case "signal SIGINT":
			signal = syscall.SIGINT
		default:
			return 0, nil, "Ablauf: signal SIGTERM oder signal SIGINT erwartet"
		}
		rest = zeilen[2:]
	}
	if slices.Contains(rest, ablaufZeile) {
		return 0, nil, "Ablauf: " + ablaufZeile + " nur unmittelbar nach der Kopfzeile"
	}
	return signal, rest, ""
}

// zeitZeilen ist die Zahl der Zeilen, mit denen die erwartete Fehlerausgabe beginnt und die mit
// `time=` anfangen (SPEC-200 Nr. 7 f).
func zeitZeilen(erwartet string) int {
	n := 0
	for z := range strings.Lines(erwartet) {
		if !strings.HasPrefix(z, zeitFeld) {
			break
		}
		n++
	}
	return n
}

// bereitschaft sammelt die Fehlerausgabe und schließt bereit, sobald sie fehlt vollständige Zeilen
// (mit `\n`) trägt, die mit `time=` anfangen (SPEC-200 Nr. 7 f). Write ruft allein die Goroutine,
// die den Strom kopiert; inhalt liest der Aufrufer erst nach cmd.Wait.
type bereitschaft struct {
	inhalt bytes.Buffer
	zeile  int // Anfang der ersten nicht abgeschlossenen Zeile in inhalt
	fehlt  int
	bereit chan struct{}
}

func neueBereitschaft(zeilen int) *bereitschaft {
	return &bereitschaft{fehlt: zeilen, bereit: make(chan struct{})}
}

func (b *bereitschaft) Write(p []byte) (int, error) {
	n, _ := b.inhalt.Write(p)
	for {
		rest := b.inhalt.Bytes()[b.zeile:]
		ende := bytes.IndexByte(rest, '\n')
		if ende < 0 {
			return n, nil
		}
		b.zeile += ende + 1
		if b.fehlt > 0 && bytes.HasPrefix(rest[:ende], []byte(zeitFeld)) {
			b.fehlt--
			if b.fehlt == 0 {
				close(b.bereit)
			}
		}
	}
}

func (b *bereitschaft) istBereit() bool {
	select {
	case <-b.bereit:
		return true
	default:
		return false
	}
}

// fahreAblauf startet das Binary wie fahre, wartet auf die Zeilen des Starts, sendet danach das
// Signal des Beispiels genau einmal an den Prozess und wartet auf sein Ende. Die Zeitgrenze gilt
// dem ganzen Lauf. Endet das Binary vorher von selbst, trägt unbereit, ob die Zeilen fehlten
// (SPEC-200 Nr. 7 f, 14 k).
func fahreAblauf(u Umgebung, bin string, bsp beispiel, arbeit string) (ergebnis, error) {
	p, err := neuerProzess(bin, bsp.env, bsp.args, arbeit, u.Zeitgrenze)
	if err != nil {
		return ergebnis{}, err
	}
	defer p.cancel()
	var out bytes.Buffer
	errb := neueBereitschaft(zeitZeilen(bsp.stderr))
	p.cmd.Stdout, p.cmd.Stderr = &out, errb
	if err := p.cmd.Start(); err != nil {
		return ergebnis{}, err
	}
	ende := make(chan error, 1)
	go func() { ende <- p.cmd.Wait() }()
	select {
	case <-errb.bereit:
		// Ist der Prozess schon beendet, scheitert das Senden; sein Ende zählt (SPEC-200 Nr. 14 k).
		_ = u.sende(p.cmd.Process, bsp.signal)
		err = <-ende
	case err = <-ende:
	}
	l, err := p.werte(err, out.String(), errb.inhalt.String())
	l.unbereit = !errb.istBereit()
	return l, err
}

// sende richtet das Signal an den Prozess.
func (u Umgebung) sende(p *os.Process, s os.Signal) error {
	if u.Signal != nil {
		return u.Signal(p, s)
	}
	return p.Signal(s)
}

// maskeZeit ist die Regel M1 (SPEC-200 Nr. 7 h): die Zeit hinter `time=` am Zeilenanfang, vor einem
// Leerzeichen, mit drei Nachkommastellen und `Z`.
func maskeZeit() *regexp.Regexp {
	return regexp.MustCompile(`(?m)^time=\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}Z `)
}

// maskiere ersetzt in der Fehlerausgabe die Werte der Uhr durch ihren Platzhalter; alles andere
// bleibt byte-gleich.
func maskiere(s string) string {
	return maskeZeit().ReplaceAllString(s, zeitFeld+"<ZEIT> ")
}

// traegtPlatzhalter ist wahr, wenn die Ausgabe des Binary selbst einen Platzhalter trägt.
func traegtPlatzhalter(s string) bool {
	return strings.Contains(s, "<ZEIT>") || strings.Contains(s, "<DAUER>")
}
