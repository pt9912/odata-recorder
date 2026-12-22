package model

// Linknavigation bezeichnet eine angeforderte, gebundene Navigation (SPEC-127 Nr. 19 j).
type Linknavigation struct {
	Name     string
	ZielSet  string
	Sammlung bool
}

// Linkziel nennt den kanonischen Schlüssel und den ausdrücklich gelesenen Typ des Ziels.
type Linkziel struct {
	Schluessel string
	Typ        string
}

// Linkteilbefund trägt den Kenntnisstand eines konkreten Navigationsmitglieds und die verwendbaren Ziele in Lesefolge.
type Linkteilbefund struct {
	Name   string
	Status Linkstatus
	Ziele  []Linkziel
}

// Linkquelle hält eine Position des gelesenen Ergebnisses. Ein leerer Schlüssel kennzeichnet eine unlesbare Identität.
type Linkquelle struct {
	Schluessel  string
	Teilbefunde []Linkteilbefund
}

// LinkfortsetzungArt bezeichnet den obersten Fortsetzungsbefund einer Linkseite.
type LinkfortsetzungArt string

const (
	// LinkEnde kennzeichnet das Fehlen des obersten Fortsetzungsmitglieds.
	LinkEnde LinkfortsetzungArt = "ende"
	// LinkURL trägt einen nichtleeren unredigierten Fortsetzungsverweis.
	LinkURL LinkfortsetzungArt = "url"
	// LinkUnbrauchbar kennzeichnet ein vorhandenes unbrauchbares Fortsetzungsmitglied.
	LinkUnbrauchbar LinkfortsetzungArt = "unbrauchbar"
)

// Linkfortsetzung trägt die unveränderte URL bei LinkURL.
type Linkfortsetzung struct {
	Art LinkfortsetzungArt
	URL string
}

// Linkseite ist der gelesene Befund einer aufgezeichneten Linkseite (SPEC-127 Nr. 19 j/k).
type Linkseite struct {
	Quellen           []Linkquelle
	Anzahl            Anzahl
	AnzahlUnbrauchbar bool
	Fortsetzung       Linkfortsetzung
}
