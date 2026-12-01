package csdl_test

import (
	"context"
	"errors"
	"io"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/adapters/driven/odata/csdl"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// TestFunktionsimportBleibtLeer hält Z4 (SPEC-171 Nr. 9): der Leser der Version 4.0 füllt `Funktionsimporte` nie, auch
// nicht bei FunctionImport (auch mit dem Namensraum von CSDL V2) und ActionImport im Container, die er als Funde meldet.
func TestFunktionsimportBleibtLeer(t *testing.T) {
	doc := `<edmx:Edmx Version="4.0" xmlns:edmx="http://docs.oasis-open.org/odata/ns/edmx"><edmx:DataServices>` +
		`<Schema Namespace="Ns" xmlns="http://docs.oasis-open.org/odata/ns/edm">` +
		`<EntityType Name="Ding"><Key><PropertyRef Name="Id"/></Key><Property Name="Id" Type="Edm.Int32" Nullable="false"/></EntityType>` +
		`<EntityContainer Name="C"><FunctionImport Name="Eins" Function="Ns.F"/><EntitySet Name="Dinge" EntityType="Ns.Ding"/>` +
		`<ActionImport Name="Zwei" Action="Ns.A"/><FunctionImport xmlns="http://schemas.microsoft.com/ado/2008/09/edm" Name="Drei"/>` +
		`<FunctionImport Name="Vier" Function="Ns.F"/></EntityContainer></Schema></edmx:DataServices></edmx:Edmx>`
	_, b, err := csdl.New().ParseMetadata(context.Background(), strings.NewReader(doc), 1<<20)
	if err != nil {
		t.Fatalf("ParseMetadata: %v", err)
	}
	if len(b.Funktionsimporte) != 0 {
		t.Errorf("Funktionsimporte %q, erwartet keine", b.Funktionsimporte)
	}
	var gemeldet []string
	for _, f := range b.Funde {
		if f.Art == model.FundKonstrukt {
			gemeldet = append(gemeldet, f.Ort)
		}
	}
	if soll := []string{"Ns.C/Eins", "Ns.C/Zwei", "Ns.C/Vier"}; !slices.Equal(gemeldet, soll) {
		t.Errorf("Konstrukte an %v, erwartet %v", gemeldet, soll)
	}
}

// endeLeser liefert das Dokument mit io.EOF im selben Read und beendet dabei den Kontext.
type endeLeser struct {
	doc    string
	ende   context.CancelFunc
	fertig bool
}

func (l *endeLeser) Read(p []byte) (int, error) {
	if l.fertig {
		return 0, io.EOF
	}
	l.fertig = true
	n := copy(p, l.doc)
	l.ende()
	return n, io.EOF
}

// TestFunktionsimportKontextNachDemLesen hält „bei jedem Fehler sind Modell und Bericht Nullwerte“ (SPEC-125) am Rückweg
// „Kontext nach dem Lesen beendet“ des Lesers der Version 4.0, an einem Dokument mit Fund und Funktionsimport.
func TestFunktionsimportKontextNachDemLesen(t *testing.T) {
	doc := `<edmx:Edmx Version="4.0" xmlns:edmx="http://docs.oasis-open.org/odata/ns/edmx"><edmx:DataServices>` +
		`<Schema Namespace="Ns" xmlns="http://docs.oasis-open.org/odata/ns/edm">` +
		`<EntityType Name="Ding"><Key><PropertyRef Name="Id"/></Key><Property Name="Id" Type="Edm.Int32" Nullable="false"/></EntityType>` +
		`<EntityContainer Name="C"><FunctionImport Name="Eins" Function="Ns.F"/><EntitySet Name="Dinge" EntityType="Ns.Ding"/>` +
		`</EntityContainer></Schema></edmx:DataServices></edmx:Edmx>`
	if _, b, err := csdl.New().ParseMetadata(context.Background(), strings.NewReader(doc), 1<<20); err != nil || len(b.Funde) != 1 {
		t.Fatalf("Aufbau: %+v, %v", b, err)
	}
	ctx, ende := context.WithCancel(context.Background())
	defer ende()
	m, b, err := csdl.New().ParseMetadata(ctx, &endeLeser{doc: doc, ende: ende}, 1<<20)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("Fehler %v, erwartet context.Canceled", err)
	}
	if !reflect.ValueOf(m).IsZero() || !reflect.ValueOf(b).IsZero() {
		t.Errorf("Bericht %+v, erwartet Nullwerte", b)
	}
}
