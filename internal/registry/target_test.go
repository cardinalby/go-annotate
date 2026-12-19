package registry

import (
	"reflect"
	"testing"

	"github.com/cardinalby/go-fieldsx"
)

type keyBox[T any] struct {
	V    T `json:"v"`
	Name string
}

func (*keyBox[T]) Get() T      { var zero T; return zero }
func (keyBox[T]) Kind() string { return "box" }

type keyGetter[T any] interface{ Get() T }

// keyOther has the same layout as keyBox but another name.
type keyOther[T any] struct {
	V    T `json:"v"`
	Name string
}

func (*keyOther[T]) Get() T      { var zero T; return zero }
func (keyOther[T]) Kind() string { return "box" }

// keyLocal returns a local type with the name keyBox but another layout.
func keyLocal[T any]() reflect.Type {
	type keyBox struct{ V T }
	return reflect.TypeFor[keyBox]()
}

func TestTypeKey_GenericInstantiationsShareKey(t *testing.T) {
	boxInt, boxStr := reflect.TypeFor[keyBox[int]](), reflect.TypeFor[keyBox[string]]()
	requireEqual(t, TypeKey(boxInt), TypeKey(boxStr))
	requireEqual(t, TypeKey(boxInt), TypeKey(reflect.TypeFor[keyBox[keyBox[int]]]()))
	requireEqual(t, TypeKey(reflect.TypeFor[keyGetter[int]]()), TypeKey(reflect.TypeFor[keyGetter[error]]()))
	requireEqual(t, TypeKey(keyLocal[int]()), TypeKey(keyLocal[string]()))

	for name, other := range map[string]reflect.Type{
		"another generic type with the same layout": reflect.TypeFor[keyOther[int]](),
		"a generic interface":                       reflect.TypeFor[keyGetter[int]](),
		"a local type with the same name":           keyLocal[int](),
		"a pointer to an instantiation":             reflect.TypeFor[*keyBox[int]](),
		"a slice of an instantiation":               reflect.TypeFor[[]keyBox[int]](),
	} {
		if TypeKey(boxInt) == TypeKey(other) {
			t.Fatalf("%s: %s has the key of %s", name, other, boxInt)
		}
	}

	// other types are their own key
	requireEqual[any](t, reflect.TypeFor[userT](), TypeKey(reflect.TypeFor[userT]()))
	requireEqual[any](t, reflect.TypeFor[[]keyBox[int]](), TypeKey(reflect.TypeFor[[]keyBox[int]]()))
	requireEqual(t, nil, TypeKey(nil))
}

func TestFieldAndMethodKeys_Generic(t *testing.T) {
	refInt, err := fieldsx.ByName(reflect.TypeFor[keyBox[int]](), "V")
	if err != nil {
		t.Fatal(err)
	}
	refStr, err := fieldsx.ByName(reflect.TypeFor[keyBox[string]](), "V")
	if err != nil {
		t.Fatal(err)
	}
	requireEqual(t, FieldKey(refInt), FieldKey(refStr))
	refName, _ := fieldsx.ByName(reflect.TypeFor[keyBox[int]](), "Name")
	if FieldKey(refInt) == FieldKey(refName) {
		t.Fatal("V and Name have the same key")
	}

	requireEqual(t,
		MethodKey(reflect.TypeFor[*keyBox[int]](), "Get"), MethodKey(reflect.TypeFor[*keyBox[string]](), "Get"))
	requireEqual(t,
		MethodKey(reflect.TypeFor[keyBox[int]](), "Kind"), MethodKey(reflect.TypeFor[keyBox[string]](), "Kind"))
	if MethodKey(reflect.TypeFor[*keyBox[int]](), "Get") == MethodKey(reflect.TypeFor[*keyOther[int]](), "Get") {
		t.Fatal("keyBox.Get and keyOther.Get have the same key")
	}
	if MethodKey(reflect.TypeFor[*keyBox[int]](), "Get") == MethodKey(reflect.TypeFor[keyGetter[int]](), "Get") {
		t.Fatal("keyBox.Get and keyGetter.Get have the same key")
	}
}

func TestRegistry_ReadsGenericTargetsThroughAnyInstantiation(t *testing.T) {
	r := New()
	mustAdd(t, r, TypeTarget(reflect.TypeFor[keyBox[any]]()), dbAnn{Table: "boxes"})
	ref, _ := fieldsx.ByName(reflect.TypeFor[keyBox[any]](), "V")
	mustAdd(t, r, FieldTarget(ref), dbAnn{Table: "v"})
	recv, m, _ := ResolveMethod(reflect.TypeFor[*keyBox[any]](), "Get")
	mustAdd(t, r, MethodTarget(recv, m), httpAnn{Path: "/get"})
	mustAdd(t, r, TypeTarget(reflect.TypeFor[userT]()), dbAnn{Table: "users"})

	requireLen(t, r.TypeAnnotations(reflect.TypeFor[keyBox[int]]()), 1)
	refInt, _ := fieldsx.ByName(reflect.TypeFor[keyBox[int]](), "V")
	requireLen(t, r.FieldAnnotations(refInt), 1)
	recvInt, _, _ := ResolveMethod(reflect.TypeFor[*keyBox[int]](), "Get")
	requireLen(t, r.MethodAnnotations(recvInt, "Get"), 1)

	// a type that is not generic
	requireLen(t, r.TypeAnnotations(reflect.TypeFor[userT]()), 1)
	requireLen(t, r.TypeAnnotations(reflect.TypeFor[orderT]()), 0)
	requireLen(t, r.TypeAnnotations(reflect.TypeFor[keyOther[int]]()), 0)
	requireLen(t, r.TypeAnnotations(nil), 0)
	requireLen(t, r.MethodAnnotations(nil, ""), 0)
}

func TestTarget_StringOfGenericTarget(t *testing.T) {
	const note = " (the same target for all instantiations of registry.keyBox)"
	requireEqual(t, "type registry.keyBox[int]"+note, TypeTarget(reflect.TypeFor[keyBox[int]]()).String())

	ref, _ := fieldsx.ByName(reflect.TypeFor[keyBox[string]](), "V")
	requireEqual(t, "field registry.keyBox[string].V"+note, FieldTarget(ref).String())

	recv, m, ok := ResolveMethod(reflect.TypeFor[*keyBox[int]](), "Get")
	if !ok {
		t.Fatal("Get not found")
	}
	requireEqual(t, "method *registry.keyBox[int].Get"+note, MethodTarget(recv, m).String())

	requireEqual(t, "type registry.userT", TypeTarget(reflect.TypeFor[userT]()).String())
}
