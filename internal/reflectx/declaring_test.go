package reflectx

import (
	"io"
	"reflect"
	"testing"
)

type declInner struct{ pad int }

func (declInner) Val()  {}
func (*declInner) Ptr() {}

type declPad struct{ X int }

// declOuter embeds declInner at offset 0.
type declOuter struct {
	declInner
	C int
}

// declOuterOffset embeds declInner at a non-zero offset.
type declOuterOffset struct {
	declPad
	declInner
}

// declOuterPtr embeds a pointer to declInner.
type declOuterPtr struct{ *declInner }

// declShadow embeds declInner but declares its own Val.
type declShadow struct{ declInner }

func (declShadow) Val() {}

// declDeep gets Val through two embedding levels.
type declDeep struct{ declOuter }

// declShallowWins embeds declShadow (declares Val at depth 1) and declDeepHolder (gets Val from
// depth 3): the Go selector rules pick the shallowest one, declShadow.Val.
type declDeepHolder struct{ declDeep }
type declShallowWins struct {
	declShadow
	declDeepHolder
}

type declWithIface struct{ io.Reader }

// declWithIfaceOuter gets Read from declWithIface, which gets it from io.Reader.
type declWithIfaceOuter struct{ declWithIface }

// declWithIfacePtr embeds an interface and is used through a pointer.
type declWithIfacePtr struct{ io.Reader }

type declBox[T any] struct{ v T }

func (declBox[T]) Get() T { var zero T; return zero }

type declBoxOuter struct{ declBox[int] }

type declNamedInt int

func (declNamedInt) Val() {}

type declEmbedsNamedInt struct{ declNamedInt }

func TestDeclaringRecv(t *testing.T) {
	inner := reflect.TypeFor[declInner]()
	innerPtr := reflect.TypeFor[*declInner]()

	cases := []struct {
		name   string
		recv   reflect.Type
		method string
		want   reflect.Type
	}{
		{"own value method", inner, "Val", inner},
		{"own value method via pointer type", innerPtr, "Val", inner},
		{"own pointer method", innerPtr, "Ptr", innerPtr},

		{"promoted value method", reflect.TypeFor[declOuter](), "Val", inner},
		{"promoted value method via pointer type", reflect.TypeFor[*declOuter](), "Val", inner},
		{"promoted pointer method", reflect.TypeFor[*declOuter](), "Ptr", innerPtr},
		{"promoted from a non-zero offset", reflect.TypeFor[declOuterOffset](), "Val", inner},
		{"promoted from an embedded pointer, value method", reflect.TypeFor[declOuterPtr](), "Val", inner},
		{"promoted from an embedded pointer, pointer method", reflect.TypeFor[declOuterPtr](), "Ptr", innerPtr},
		{"promoted through two levels", reflect.TypeFor[declDeep](), "Val", inner},
		{"promoted from a named non-struct type", reflect.TypeFor[declEmbedsNamedInt](), "Val", reflect.TypeFor[declNamedInt]()},

		{"own method that shadows an embedded one", reflect.TypeFor[declShadow](), "Val", reflect.TypeFor[declShadow]()},
		{"shallowest depth wins", reflect.TypeFor[declShallowWins](), "Val", reflect.TypeFor[declShadow]()},

		// an embedded interface is not followed: the method belongs to the struct that embeds it
		{"from an embedded interface", reflect.TypeFor[declWithIface](), "Read", reflect.TypeFor[declWithIface]()},
		{"from an embedded interface via pointer type", reflect.TypeFor[*declWithIfacePtr](), "Read", reflect.TypeFor[declWithIfacePtr]()},
		{"promoted from a struct that embeds an interface", reflect.TypeFor[declWithIfaceOuter](), "Read", reflect.TypeFor[declWithIface]()},
		{"interface method", reflect.TypeFor[io.Reader](), "Read", reflect.TypeFor[io.Reader]()},

		{"own method of a generic type", reflect.TypeFor[declBox[int]](), "Get", reflect.TypeFor[declBox[int]]()},
		{"promoted method of a generic type", reflect.TypeFor[declBoxOuter](), "Get", reflect.TypeFor[declBox[int]]()},

		{"unknown method returns recv", inner, "Nope", inner},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := DeclaringRecv(tc.recv, tc.method); got != tc.want {
				t.Fatalf("DeclaringRecv(%s, %q) = %s, want %s", tc.recv, tc.method, got, tc.want)
			}
		})
	}
}
