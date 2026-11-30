//go:build !race

package model_test

// urlPrueflaenge ist die Länge, bis zu der die Generator-Tests der URL-Regel jeden Text ihres Alphabets führen (`make test`);
// urlPrueftexte ist die Zahl der Texte, die jeder von ihnen dabei führt, urlFragmentTexte die von
// TestURLRegelFragmentRoutingGrenzen. urlStromBytes ist die Länge der Ströme, an denen TestRedigiereBodyURLSpeicher den Speicher
// misst.
const (
	urlPrueflaenge   = 7
	urlPrueftexte    = 67547980
	urlFragmentTexte = 6119656
	urlStromBytes    = 9 << 20
)
