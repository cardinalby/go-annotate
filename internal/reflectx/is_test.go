package reflectx

import (
	"reflect"
	"testing"
)

type stringer interface{ String() string }

type valImpl struct{}

func (valImpl) String() string { return "" }

type ptrImpl struct{}

func (*ptrImpl) String() string { return "" }

type notImpl struct{}

func TestTypeIs(t *testing.T) {
	cases := []struct {
		name   string
		t      reflect.Type
		target reflect.Type
		want   bool
	}{
		{"same concrete type", reflect.TypeFor[valImpl](), reflect.TypeFor[valImpl](), true},
		{"different concrete types", reflect.TypeFor[valImpl](), reflect.TypeFor[notImpl](), false},
		{"value implements interface", reflect.TypeFor[valImpl](), reflect.TypeFor[stringer](), true},
		{"value type does not implement pointer-receiver iface", reflect.TypeFor[ptrImpl](), reflect.TypeFor[stringer](), false},
		{"pointer implements pointer-receiver iface", reflect.TypeFor[*ptrImpl](), reflect.TypeFor[stringer](), true},
		{"type does not implement interface", reflect.TypeFor[notImpl](), reflect.TypeFor[stringer](), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := TypeIs(tc.t, tc.target); got != tc.want {
				t.Fatalf("TypeIs(%s, %s) = %v, want %v", tc.t, tc.target, got, tc.want)
			}
		})
	}
}
