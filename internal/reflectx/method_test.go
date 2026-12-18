package reflectx

import (
	"reflect"
	"strings"
	"testing"
)

type recvT struct{}

func (recvT) Val() string        { return "v" } // value receiver
func (*recvT) Ptr() string       { return "p" } // pointer receiver
func (recvT) WithArg(int) string { return "" }  // value receiver, takes an arg

type ifaceT interface {
	Do() int
	DoArg(int) int
}

func (recvT) unexp()        {}
func (*recvT) unexpPtr()    {}
func plainFn(recvT) string  { return "x" }
func takesIface(ifaceT) int { return 0 }

type genT[T any] struct{}

func (genT[T]) unexp() {}

func TestCanonicalRecv(t *testing.T) {
	valT := reflect.TypeFor[recvT]()
	ptrT := reflect.TypeFor[*recvT]()

	cases := []struct {
		name   string
		recv   reflect.Type
		method string
		want   reflect.Type
	}{
		{"value type stays value", valT, "Val", valT},
		{"pointer collapses to value for value-receiver method", ptrT, "Val", valT},
		{"pointer stays pointer for pointer-receiver method", ptrT, "Ptr", ptrT},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := CanonicalRecv(tc.recv, tc.method); got != tc.want {
				t.Fatalf("CanonicalRecv(%s, %q) = %s, want %s", tc.recv, tc.method, got, tc.want)
			}
		})
	}
}

func TestMethodFromExpr_Concrete(t *testing.T) {
	valT := reflect.TypeFor[recvT]()
	ptrT := reflect.TypeFor[*recvT]()

	t.Run("value-receiver expression", func(t *testing.T) {
		recv, m, err := MethodFromExpr(recvT.Val)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if recv != valT || m.Name != "Val" {
			t.Fatalf("got recv=%s name=%q", recv, m.Name)
		}
	})

	t.Run("pointer-receiver expression", func(t *testing.T) {
		recv, m, err := MethodFromExpr((*recvT).Ptr)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if recv != ptrT || m.Name != "Ptr" {
			t.Fatalf("got recv=%s name=%q", recv, m.Name)
		}
	})

	t.Run("value method via pointer canonicalizes to value", func(t *testing.T) {
		recv, m, err := MethodFromExpr((*recvT).Val)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if recv != valT || m.Name != "Val" {
			t.Fatalf("got recv=%s name=%q, want value receiver", recv, m.Name)
		}
		// the returned method must be resolved on the canonical (value) receiver
		if m.Func.Type().In(0) != valT {
			t.Fatalf("method func receiver = %s, want %s", m.Func.Type().In(0), valT)
		}
	})
}

func TestMethodFromExpr_Interface(t *testing.T) {
	it := reflect.TypeFor[ifaceT]()

	t.Run("interface method expression", func(t *testing.T) {
		recv, m, err := MethodFromExpr(ifaceT.Do)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if recv != it || m.Name != "Do" {
			t.Fatalf("got recv=%s name=%q", recv, m.Name)
		}
		if m.Func.IsValid() {
			t.Fatal("interface method should have an invalid Func")
		}
	})

	t.Run("anonymous interface method expression", func(t *testing.T) {
		type anon = interface{ Do() int }
		recv, m, err := MethodFromExpr(anon.Do)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		// the anonymous interface type is structurally identical regardless of where it is written
		if recv != reflect.TypeOf((*interface{ Do() int })(nil)).Elem() || m.Name != "Do" {
			t.Fatalf("got recv=%s name=%q", recv, m.Name)
		}
	})

	t.Run("unexported interface method", func(t *testing.T) {
		type withUnexported interface{ hidden() }
		recv, m, err := MethodFromExpr(withUnexported.hidden)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if recv != reflect.TypeFor[withUnexported]() || m.Name != "hidden" {
			t.Fatalf("got recv=%s name=%q", recv, m.Name)
		}
	})

	t.Run("func with interface arg is not an interface method", func(t *testing.T) {
		_, _, err := MethodFromExpr(takesIface)
		if err == nil || !strings.Contains(err.Error(), "does not name a method of interface") {
			t.Fatalf("got err=%v", err)
		}
	})
}

func TestMethodFromExpr_Errors(t *testing.T) {
	cases := []struct {
		name   string
		expr   any
		substr string
	}{
		{"non-func", 42, "expected a method expression"},
		{"func without receiver", func() {}, "has no receiver parameter"},
		{"plain function", plainFn, "is not a method of"},
		{"bound method value with args", recvT{}.WithArg, "bound method value"},
		{"unexported value method", recvT.unexp, "reflectx.recvT.unexp is not exported"},
		{"unexported pointer method", (*recvT).unexpPtr, "*reflectx.recvT.unexpPtr is not exported"},
		{"unexported value method via pointer", (*recvT).unexp, "*reflectx.recvT.unexp is not exported"},
		{"unexported method of a generic type", genT[int].unexp, "reflectx.genT[int].unexp is not exported"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := MethodFromExpr(tc.expr)
			if err == nil || !strings.Contains(err.Error(), tc.substr) {
				t.Fatalf("MethodFromExpr(%s) err = %v, want containing %q", tc.name, err, tc.substr)
			}
		})
	}
}
