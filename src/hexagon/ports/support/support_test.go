package support_test

import (
	"context"
	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"reflect"
	"testing"
	"time"

	"github.com/pt9912/odata-recorder/src/hexagon/ports/support"
)

func TestPortSignaturen(t *testing.T) {
	clock := reflect.TypeFor[support.Clock]()
	if clock.NumMethod() != 1 {
		t.Fatalf("Clock hat %d Methoden, erwartet genau Now", clock.NumMethod())
	}
	if m, ok := clock.MethodByName("Now"); !ok || m.Type != reflect.TypeFor[func() time.Time]() {
		t.Errorf("Now hat die Form %v, erwartet func() time.Time", m.Type)
	}
	ids := reflect.TypeFor[support.IDGenerator]()
	if ids.NumMethod() != 5 {
		t.Fatalf("IDGenerator Methoden %d", ids.NumMethod())
	}
	for i := range ids.NumMethod() {
		if m := ids.Method(i); m.Type != reflect.TypeFor[func() string]() {
			t.Errorf("%s hat die Form %v, erwartet func() string", m.Name, m.Type)
		}
	}
	paging := reflect.TypeFor[support.PagingIDGenerator]()
	if paging.NumMethod() != 1 {
		t.Fatalf("PagingIDGenerator hat %d Methoden", paging.NumMethod())
	}
	if m, ok := paging.MethodByName("PagingID"); !ok || m.Type != reflect.TypeFor[func() string]() {
		t.Errorf("PagingID hat die Form %v, erwartet func() string", m.Type)
	}

	koord := reflect.TypeFor[support.PagingKoordination]()
	if koord.NumMethod() != 1 {
		t.Fatalf("PagingKoordination Methoden %d", koord.NumMethod())
	}
	if m, ok := koord.MethodByName("Mit"); !ok || m.Type != reflect.TypeFor[func(context.Context, func(*model.PagingFolgen) error) error]() {
		t.Errorf("Mit Signatur %v", m.Type)
	}
}
