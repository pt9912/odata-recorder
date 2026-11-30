//go:build race

package model_test

// urlPrueflaenge ist unter dem Datenrennen-Detektor (`make test-race`) kürzer: die Regel ist eine reine Funktion ohne gemeinsamen
// Zustand, und die volle Länge führt `make test`.
const urlPrueflaenge = 5
