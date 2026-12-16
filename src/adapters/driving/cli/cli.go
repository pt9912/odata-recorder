// Package cli ist der Driving Adapter der Kommandozeile (SPEC-138): Er wählt das Kommando aus
// den Argumenten, übersetzt SIGTERM und SIGINT in den Abbruch des Kontexts von Start und bildet
// das Ergebnis auf den Exit-Code des Prozesses ab. Er importiert nur die Standardbibliothek.
package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
)

// Exit-Codes (SPEC-138 Nr. 5).
const (
	exitOK       = 0
	exitStart    = 1
	exitAufruf   = 2
	exitSIGINT   = 130
	exitSonstige = 143
)

// Namen der Kommandos und der Version (SPEC-138 Nr. 2, 3); die Schalter sind zwei Schreibweisen von help.
const (
	kommandoName    = "odata-recorder"
	kommandoStart   = "start"
	kommandoVersion = "version"
	kommandoHelp    = "help"
	schalterLang    = "--help"
	schalterKurz    = "-h"
)

// Die Kurzhilfe (SPEC-138 Nr. 3 b) ohne die Zeile (1): ein Abschnitt je Konstante in der Reihenfolge des Vertrags.
// Der Text ist fest und enthält keinen Wert aus der Umgebung.
const (
	hilfeAufruf = `
Aufruf: odata-recorder [Kommando]
`
	hilfeKommandos = `
Kommandos:
  start    Startet den Dienst mit den Einstellungen aus den Umgebungsvariablen.
  version  Gibt die Software-Version aus.
  help     Zeigt diese Hilfe; ebenso --help und -h.
Ohne Argument zeigt der Aufruf diese Hilfe. Hinter einem Kommando steht kein weiteres Argument.
`
	hilfeEinstellungen = `
Einstellungen (Umgebungsvariablen, Auswahl):
Es gibt keine Optionen für Adresse oder Port; sie kommen aus diesen Variablen.
  MODE                   Betriebsart: record, replay, mock oder hybrid. Standard: mock
  UPSTREAM_URL           URL des Upstreams; Pflicht in record.
  LISTEN                 Adresse und Port des OData-Listeners. Standard: 127.0.0.1:8080
  ADMIN_LISTEN           Adresse und Port der Verwaltungsschnittstelle. Standard: 127.0.0.1:8081
  ADMIN_TLS_CERT         PEM-Datei mit dem Zertifikat der Verwaltungsschnittstelle.
  ADMIN_TLS_KEY          PEM-Datei mit dem privaten Schlüssel dazu.
  ADMIN_ALLOW_PLAINTEXT  Erlaubt ADMIN_LISTEN außerhalb von Loopback ohne TLS. Standard: false
  DATA_DIR               Verzeichnis der Daten. Standard: data
  PUBLIC_BASE_URL        Öffentliche Basis der Links; Pflicht in mock und hybrid bei einem LISTEN außerhalb von Loopback.
`
	hilfeSchluss = `
Beispiel: LISTEN=127.0.0.1:9000 odata-recorder start
Alle Einstellungen: docs/user/benutzerhandbuch.md
`
	kurzhilfe = hilfeAufruf + hilfeKommandos + hilfeEinstellungen + hilfeSchluss
)

// hinweisZeile ist die zweite Zeile der Ablehnung (SPEC-138 Nr. 4).
const hinweisZeile = "Hilfe: " + kommandoName + " " + kommandoHelp + "\n"

// signalKanal ist die Größe des Kanals der Laufzeit-Anmeldung: Platz für das erste und das zweite Signal.
const signalKanal = 2

// Konfig trägt, was der Composition Root dem Adapter übergibt (SPEC-138 Nr. 1).
type Konfig struct {
	// Version ist die Software-Version.
	Version string
	// Start ist der Start des Dienstes; nil heißt: kein Kommando start.
	Start func(ctx context.Context, stdout, stderr io.Writer) int
	// Stdout und Stderr sind die Ausgabeströme; nil verwirft.
	Stdout, Stderr io.Writer
	// Signale meldet SIGTERM und SIGINT an und liefert Kanal und Abmeldung; nil ist die Laufzeit.
	Signale func() (<-chan os.Signal, func())
}

// Run führt das Kommando aus args (ohne Programmnamen) aus und liefert den Exit-Code (SPEC-138).
func Run(args []string, k Konfig) int {
	if k.Stdout == nil {
		k.Stdout = io.Discard
	}
	if k.Stderr == nil {
		k.Stderr = io.Discard
	}
	switch {
	case len(args) == 0 || (len(args) == 1 && istHilfe(args[0])):
		_, _ = fmt.Fprintf(k.Stdout, "%s %s\n%s", kommandoName, k.Version, kurzhilfe)
		return exitOK
	case len(args) == 1 && args[0] == kommandoVersion:
		_, _ = fmt.Fprintf(k.Stdout, "%s %s\n", kommandoName, k.Version)
		return exitOK
	case len(args) == 1 && args[0] == kommandoStart && k.Start != nil:
		return starten(k)
	}
	_, _ = fmt.Fprintf(k.Stderr, "Unbekanntes Kommando: %s\n%s", args[0], hinweisZeile)
	return exitAufruf
}

// istHilfe sagt, ob a eine der drei Schreibweisen von help ist; der Vergleich ist bytegleich.
func istHilfe(a string) bool {
	return a == kommandoHelp || a == schalterLang || a == schalterKurz
}

// starten meldet die Signale an, ruft Start und wartet auf dessen Rückkehr; das erste Signal bricht
// den Kontext ab, ein weiteres erzwingt das Ende (SPEC-138 Nr. 6, 7).
func starten(k Konfig) int {
	signale := k.Signale
	if signale == nil {
		signale = laufzeitSignale
	}
	kanal, abmelden := signale()
	defer abmelden()
	ctx, abbrechen := context.WithCancel(context.Background())
	defer abbrechen()

	erstes := false
	select {
	case <-kanal:
		abbrechen()
		erstes = true
	default:
	}
	ergebnis := make(chan int, 1)
	go func() { ergebnis <- k.Start(ctx, k.Stdout, k.Stderr) }()
	for {
		select {
		case code := <-ergebnis:
			return exitCode(code)
		case sig := <-kanal:
			if erstes {
				return erzwungen(sig)
			}
			erstes = true
			abbrechen()
		}
	}
}

// laufzeitSignale meldet SIGTERM und SIGINT bei der Laufzeit an.
func laufzeitSignale() (<-chan os.Signal, func()) {
	kanal := make(chan os.Signal, signalKanal)
	signal.Notify(kanal, syscall.SIGTERM, os.Interrupt)
	return kanal, func() { signal.Stop(kanal) }
}

// exitCode bildet die Rückgabe von Start ab: 0 bleibt 0, jede andere wird 1.
func exitCode(rueckgabe int) int {
	if rueckgabe == exitOK {
		return exitOK
	}
	return exitStart
}

// erzwungen liefert den Code des erzwungenen Endes: 130 bei SIGINT, sonst 143.
func erzwungen(sig os.Signal) int {
	if sig == os.Interrupt {
		return exitSIGINT
	}
	return exitSonstige
}
