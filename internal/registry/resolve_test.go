package registry

import (
	"fmt"
	"io"
	"reflect"
	"testing"

	"github.com/cardinalby/go-fieldsx"
)

// Direct tests of target resolution. The public behavior is tested in package annotated.

type resInner struct{ B string }
type resOuter struct {
	A string
	resInner
}
type resNamedPtr *resInner

func (resInner) Get() string  { return "" }
func (*resInner) Set(string)  {}
func (resOuter) Own() string  { return "" }
func (resOuter) Get2() string { return "" }

func TestDerefType(t *testing.T) {
	inner := reflect.TypeFor[resInner]()
	requireEqual(t, inner, DerefType(inner))
	requireEqual(t, inner, DerefType(reflect.TypeFor[*resInner]()))
	requireEqual(t, inner, DerefType(reflect.TypeFor[**resInner]()))
	// a named pointer type stays
	requireEqual(t, reflect.TypeFor[resNamedPtr](), DerefType(reflect.TypeFor[resNamedPtr]()))
	requireEqual(t, nil, DerefType(nil))
}

func TestDeclaringFieldAndFieldOf(t *testing.T) {
	outer := reflect.TypeFor[resOuter]()
	promoted, _ := fieldsx.ByIndex(outer, 1, 0)
	own, _ := fieldsx.ByNameFor[resInner]("B")

	declaring := DeclaringField(promoted)
	requireEqual(t, reflect.TypeFor[resInner](), declaring.StructType())
	requireEqual(t, true, declaring.Equal(own))
	requireEqual(t, nil, DeclaringField(nil))

	sf, _ := outer.FieldByName("B")
	ref, ok := FieldOf(reflect.PointerTo(outer), sf)
	requireEqual(t, true, ok)
	requireEqual(t, FieldKey(own), FieldKey(ref))

	_, ok = FieldOf(outer, reflect.StructField{Name: "X", Index: []int{9}})
	requireEqual(t, false, ok)
	_, ok = FieldOf(reflect.TypeFor[int](), sf)
	requireEqual(t, false, ok)
}

func TestVisibleFields(t *testing.T) {
	fields := VisibleFields(reflect.TypeFor[resOuter]())
	// A, the embedded resInner, and the promoted B
	requireLen(t, fields, 3)
	own, _ := fieldsx.ByNameFor[resInner]("B")
	requireEqual(t, "B", fields[2].Field.Name)
	requireEqual(t, FieldKey(own), fields[2].Key)

	// the result is cached
	again := VisibleFields(reflect.TypeFor[resOuter]())
	requireEqual(t, &fields[0], &again[0])

	requireLen(t, VisibleFields(reflect.TypeFor[int]()), 0)
	requireLen(t, VisibleFields(nil), 0)
}

func TestMethodExprRecv(t *testing.T) {
	recv, name, err := MethodExprRecv((*resOuter).Get)
	if err != nil {
		t.Fatal(err)
	}
	// the receiver as written, not the declaring type
	requireEqual(t, reflect.TypeFor[*resOuter](), recv)
	requireEqual(t, "Get", name)

	recv, name, err = MethodExprRecv(io.Reader.Read)
	if err != nil {
		t.Fatal(err)
	}
	requireEqual(t, reflect.TypeFor[io.Reader](), recv)
	requireEqual(t, "Read", name)

	if _, _, err := MethodExprRecv(42); err == nil {
		t.Fatal("expected an error for a non-function")
	}
	if _, _, err := MethodExprRecv(func(resOuter) {}); err == nil {
		t.Fatal("expected an error for a plain function")
	}
}

func TestResolveMethod(t *testing.T) {
	// a promoted value-receiver method resolves to the declaring type
	recv, m, ok := ResolveMethod(reflect.TypeFor[*resOuter](), "Get")
	requireEqual(t, true, ok)
	requireEqual(t, reflect.TypeFor[resInner](), recv)
	requireEqual(t, "Get", m.Name)

	// the second call is served from the cache and gives the same result
	recv2, m2, ok := ResolveMethod(reflect.TypeFor[*resOuter](), "Get")
	requireEqual(t, true, ok)
	requireEqual(t, recv, recv2)
	requireEqual(t, m.Name, m2.Name)

	// a promoted pointer-receiver method
	recv, _, ok = ResolveMethod(reflect.TypeFor[*resOuter](), "Set")
	requireEqual(t, true, ok)
	requireEqual(t, reflect.TypeFor[*resInner](), recv)

	// an own method
	recv, _, ok = ResolveMethod(reflect.TypeFor[*resOuter](), "Own")
	requireEqual(t, true, ok)
	requireEqual(t, reflect.TypeFor[resOuter](), recv)

	// not found
	_, _, ok = ResolveMethod(reflect.TypeFor[resOuter](), "Set")
	requireEqual(t, false, ok)
	_, _, ok = ResolveMethod(nil, "Get")
	requireEqual(t, false, ok)
}

type resNamed struct {
	A     string
	Inner resInner  // not embedded
	Ptr   *resInner // not embedded, a pointer
}

type resPtrEmbed struct{ *resInner }

func TestNotEmbeddedOnPath(t *testing.T) {
	cases := []struct {
		name    string
		root    reflect.Type
		index   []int
		wantVia string // "" if all fields on the path are embedded
	}{
		{"own field", reflect.TypeFor[resOuter](), []int{0}, ""},
		{"promoted through an embedded struct", reflect.TypeFor[resOuter](), []int{1, 0}, ""},
		{"promoted through an embedded pointer", reflect.TypeFor[resPtrEmbed](), []int{0, 0}, ""},
		{"field of a nested struct", reflect.TypeFor[resNamed](), []int{1, 0}, "Inner"},
		{"field behind a nested pointer", reflect.TypeFor[resNamed](), []int{2, 0}, "Ptr"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ref, err := fieldsx.ByIndex(tc.root, tc.index...)
			if err != nil {
				t.Fatal(err)
			}
			via, ok := NotEmbeddedOnPath(ref)
			requireEqual(t, tc.wantVia != "", ok)
			if ok {
				requireEqual(t, tc.wantVia, via.Field().Name)
				requireEqual(t, tc.root, via.StructType())
			}
		})
	}
	_, ok := NotEmbeddedOnPath(nil)
	requireEqual(t, false, ok)
}

func TestMethodSet(t *testing.T) {
	// *resOuter: own Get2, Own; promoted Get (value receiver) and Set (pointer receiver)
	var names []string
	for _, m := range MethodSet(reflect.TypeFor[resOuter]()) {
		names = append(names, m.Method.Name)
		// the method is described for *resOuter
		requireEqual(t, reflect.TypeFor[*resOuter](), m.Method.Type.In(0))
	}
	requireEqual(t, "[Get Get2 Own Set]", fmt.Sprint(names))

	set := MethodSet(reflect.TypeFor[resOuter]())
	requireEqual(t, MethodKey(reflect.TypeFor[resInner](), "Get"), set[0].Key)
	requireEqual(t, MethodKey(reflect.TypeFor[resOuter](), "Own"), set[2].Key)
	requireEqual(t, MethodKey(reflect.TypeFor[*resInner](), "Set"), set[3].Key)

	// the result is cached
	requireEqual(t, &set[0], &MethodSet(reflect.TypeFor[resOuter]())[0])

	// an interface: its own method set
	set = MethodSet(reflect.TypeFor[io.Reader]())
	requireLen(t, set, 1)
	requireEqual(t, MethodKey(reflect.TypeFor[io.Reader](), "Read"), set[0].Key)

	requireLen(t, MethodSet(nil), 0)
	requireLen(t, MethodSet(reflect.TypeFor[int]()), 0)
}
