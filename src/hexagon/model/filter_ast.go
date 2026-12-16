package model

// VergleichOp ist der Operator eines FilterVergleich; der Wert ist sein Text in Kleinbuchstaben (SPEC-165).
type VergleichOp string

// Die sechs Vergleichsoperatoren.
const (
	VergleichEq VergleichOp = "eq"
	VergleichNe VergleichOp = "ne"
	VergleichGt VergleichOp = "gt"
	VergleichGe VergleichOp = "ge"
	VergleichLt VergleichOp = "lt"
	VergleichLe VergleichOp = "le"
)

// VerknuepfungOp ist der Operator einer FilterVerknuepfung; der Wert ist sein Text in Kleinbuchstaben (SPEC-165).
type VerknuepfungOp string

// Die zwei Verknüpfungsoperatoren.
const (
	VerknuepfungUnd  VerknuepfungOp = "and"
	VerknuepfungOder VerknuepfungOp = "or"
)

// FilterVergleich ist `Links Op Rechts` (SPEC-165). Links steht im Text vor Rechts.
type FilterVergleich struct {
	Op     VergleichOp
	Links  FilterAusdruck
	Rechts FilterAusdruck
}

// FilterVerknuepfung ist `Links and Rechts` bzw. `Links or Rechts` (SPEC-165).
type FilterVerknuepfung struct {
	Op     VerknuepfungOp
	Links  FilterAusdruck
	Rechts FilterAusdruck
}

// FilterNicht ist `not Operand` (SPEC-165).
type FilterNicht struct {
	Operand FilterAusdruck
}

// FilterEigenschaft ist der Name einer Property, wie geschrieben (SPEC-165).
type FilterEigenschaft struct {
	Name string
}

// FilterLiteral ist ein Literal; Literal.Text ist die kanonische Literalform des Schlüssels (SPEC-165).
type FilterLiteral struct {
	Literal Literal
}

// FilterNull ist das Wort `null` (SPEC-165).
type FilterNull struct{}

// FunktionName ist der Name einer Funktion des Filters; der Wert ist ihr Text (SPEC-165 Nr. 4).
type FunktionName string

// Die sechs Funktionen: drei mit einem Argument (FilterFunktion1), drei mit zwei (FilterFunktion2).
const (
	FunktionTolower     FunktionName = "tolower"
	FunktionToupper     FunktionName = "toupper"
	FunktionTrim        FunktionName = "trim"
	FunktionSubstringof FunktionName = "substringof"
	FunktionStartswith  FunktionName = "startswith"
	FunktionEndswith    FunktionName = "endswith"
)

// FilterFunktion1 ist `Name(Argument)` mit Name tolower, toupper oder trim; ihr Typ ist Text (SPEC-165 Nr. 4).
type FilterFunktion1 struct {
	Name     FunktionName
	Argument FilterAusdruck
}

// FilterFunktion2 ist `Name(Erstes,Zweites)` mit Name substringof, startswith oder endswith; ihr Typ ist Wahrheit. Erstes
// steht im Text vor Zweites (SPEC-165 Nr. 4).
type FilterFunktion2 struct {
	Name    FunktionName
	Erstes  FilterAusdruck
	Zweites FilterAusdruck
}

// MaxFilterInWerte ist die Obergrenze der Werte eines FilterIn (SPEC-165 Nr. 6, LH-FA-17).
const MaxFilterInWerte = 1000

// FilterIn ist `Eigenschaft in Werte`: der Wert der Property ist gleich einem der Werte (SPEC-165 Nr. 6). Werte hat 1 bis
// MaxFilterInWerte Elemente in der Folge des Textes, ein Duplikat bleibt stehen.
type FilterIn struct {
	Eigenschaft FilterEigenschaft
	Werte       []Literal
}

// IstFilterAusdruck macht FilterIn zu einem FilterAusdruck.
func (FilterIn) IstFilterAusdruck() {}

// IstFilterAusdruck macht FilterVergleich zu einem FilterAusdruck.
func (FilterVergleich) IstFilterAusdruck() {}

// IstFilterAusdruck macht FilterVerknuepfung zu einem FilterAusdruck.
func (FilterVerknuepfung) IstFilterAusdruck() {}

// IstFilterAusdruck macht FilterNicht zu einem FilterAusdruck.
func (FilterNicht) IstFilterAusdruck() {}

// IstFilterAusdruck macht FilterEigenschaft zu einem FilterAusdruck.
func (FilterEigenschaft) IstFilterAusdruck() {}

// IstFilterAusdruck macht FilterLiteral zu einem FilterAusdruck.
func (FilterLiteral) IstFilterAusdruck() {}

// IstFilterAusdruck macht FilterNull zu einem FilterAusdruck.
func (FilterNull) IstFilterAusdruck() {}

// IstFilterAusdruck macht FilterFunktion1 zu einem FilterAusdruck.
func (FilterFunktion1) IstFilterAusdruck() {}

// IstFilterAusdruck macht FilterFunktion2 zu einem FilterAusdruck.
func (FilterFunktion2) IstFilterAusdruck() {}

// FilterNamen liefert den Name jeder FilterEigenschaft des Baums an jeder Stelle, in der Folge des Textes und jedes Vorkommen
// einmal (SPEC-165 Nr. 5); die Eigenschaft eines FilterIn steht einmal an der Stelle des Knotens. Ein Kind nil und ein Knoten
// außerhalb der neun Typen tragen nichts bei; ohne Eigenschaft ist das Ergebnis leer. Interpreter und Mock-Dienst sammeln die Namen allein hier.
func FilterNamen(a FilterAusdruck) []string { return filterNamen(a, nil) }

// filterNamen hängt die Namen des Teilbaums an namen an: Links vor Rechts, Erstes vor Zweites.
func filterNamen(a FilterAusdruck, namen []string) []string {
	switch n := a.(type) {
	case FilterEigenschaft:
		return append(namen, n.Name)
	case FilterIn:
		return append(namen, n.Eigenschaft.Name)
	case FilterNicht:
		return filterNamen(n.Operand, namen)
	case FilterVerknuepfung:
		return filterNamen(n.Rechts, filterNamen(n.Links, namen))
	case FilterVergleich:
		return filterNamen(n.Rechts, filterNamen(n.Links, namen))
	case FilterFunktion1:
		return filterNamen(n.Argument, namen)
	case FilterFunktion2:
		return filterNamen(n.Zweites, filterNamen(n.Erstes, namen))
	}
	return namen
}
