package annotated_test

import (
	"io"
	"reflect"
	"testing"

	"github.com/cardinalby/go-annotate"
	"github.com/cardinalby/go-annotate/annotated"
	"github.com/cardinalby/go-fieldsx"
)

// Tests for what counts as "the same target".

// ---------------------------------------------------------------------------
// Types: *T is the same target as T
// ---------------------------------------------------------------------------

type DerefNamedPtr *PubDeref
type PubDeref struct{ X int }

func TestPublic_PointerTypeIsSameTargetAsElem(t *testing.T) {
	annotate.Type[*PubDeref](DbAnnotation{Table: "deref"})

	for name, h := range map[string]annotated.TypeTarget{
		"Type[T]":              annotated.Type[PubDeref](),
		"Type[*T]":             annotated.Type[*PubDeref](),
		"Type[**T]":            annotated.Type[**PubDeref](),
		"ReflectType(value)":   annotated.ReflectType(reflect.TypeOf(PubDeref{})),
		"ReflectType(pointer)": annotated.ReflectType(reflect.TypeOf(&PubDeref{})),
	} {
		db, ok := h.GetOne[DbAnnotation]()
		if !ok || db.Table != "deref" {
			t.Fatalf("%s: got %v, %v", name, db, ok)
		}
		requireEqual(t, reflect.TypeFor[PubDeref](), h.Type())
	}

	requirePanicsContaining(t, "cannot be added to type annotated_test.PubDeref more than once", func() {
		annotate.Type[PubDeref](DbAnnotation{Table: "again"})
	})

	// a named pointer type is a type declaration of its own
	requireLen(t, annotated.Type[DerefNamedPtr]().GetAll[any](), 0)
}

// ---------------------------------------------------------------------------
// Fields: annotations belong to the declaring struct
// ---------------------------------------------------------------------------

type promInner struct {
	A int
	B string
}

type promOuter struct {
	X         int
	promInner            // embedded: B is promoted
	Named     promInner  // nested by name
	Ptr       *promInner // nested through a pointer
}

func TestPublic_FieldOfNestedStructIsSameTargetAsOwnField(t *testing.T) {
	annotate.FieldsOf(func(i *promInner, f *annotate.Fields) { f.Add(&i.B, DbAnnotation{Table: "inner_b"}) })

	outer := reflect.TypeFor[promOuter]()
	refs := map[string]func() (fieldsx.Ref, error){
		"own field of the inner struct":  func() (fieldsx.Ref, error) { return fieldsx.ByName(reflect.TypeFor[promInner](), "B") },
		"promoted field by name":         func() (fieldsx.Ref, error) { return fieldsx.ByName(outer, "B") },
		"promoted field by index path":   func() (fieldsx.Ref, error) { return fieldsx.ByIndex(outer, 1, 1) },
		"field of a named nested struct": func() (fieldsx.Ref, error) { return fieldsx.ByIndex(outer, 2, 1) },
		"field behind a nested pointer":  func() (fieldsx.Ref, error) { return fieldsx.ByIndex(outer, 3, 1) },
	}
	for name, makeRef := range refs {
		ref, err := makeRef()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		db, ok := annotated.Field(ref).GetOne[DbAnnotation]()
		if !ok || db.Table != "inner_b" {
			t.Fatalf("%s: got %v, %v", name, db, ok)
		}
	}

	// reflect.VisibleFields lists promoted fields with their index path from the outer struct
	found := false
	for _, sf := range reflect.VisibleFields(outer) {
		if sf.Name != "B" {
			continue
		}
		ref, err := fieldsx.ByIndex(outer, sf.Index...)
		if err != nil {
			t.Fatal(err)
		}
		_, found = annotated.Field(ref).GetOne[DbAnnotation]()
	}
	if !found {
		t.Fatal("annotation of the promoted field B was not found through reflect.VisibleFields")
	}

	// the embedded field itself and other fields are different targets
	embeddedRef, _ := fieldsx.ByIndex(outer, 1)
	requireLen(t, annotated.Field(embeddedRef).GetAll[any](), 0)
	otherRef, _ := fieldsx.ByIndex(outer, 1, 0)
	requireLen(t, annotated.Field(otherRef).GetAll[any](), 0)
}

// ---------------------------------------------------------------------------
// Methods: annotations belong to the declaring type
// ---------------------------------------------------------------------------

type promSvcInner struct{ pad int }

func (promSvcInner) Save() string    { return "" } // value receiver
func (*promSvcInner) Delete() string { return "" } // pointer receiver
func (promSvcInner) Shadowed() string {
	return "inner"
}

type promSvcOuter struct {
	Name string
	promSvcInner
}

// Shadowed is declared by promSvcOuter itself: it is not the promoted promSvcInner.Shadowed.
func (promSvcOuter) Shadowed() string { return "outer" }

type promSvcDeep struct{ *promSvcOuter }

type promReader struct{ io.Reader }

func TestPublic_PromotedMethodIsSameTargetAsDeclaredMethod(t *testing.T) {
	annotate.Method(promSvcInner.Save, DbAnnotation{Table: "inner_save"})
	annotate.Method((*promSvcInner).Delete, DbAnnotation{Table: "inner_delete"})

	targets := map[string]annotated.MethodTarget{
		"Method(Outer.Save)":    annotated.Method(promSvcOuter.Save),
		"Method((*Outer).Save)": annotated.Method((*promSvcOuter).Save),
		"Method(Deep.Save)":     annotated.Method(promSvcDeep.Save),
		"ReflectMethod(Outer)":  mustReflectMethod(t, reflect.TypeFor[promSvcOuter](), "Save"),
		"ReflectMethod(*Outer)": mustReflectMethod(t, reflect.TypeFor[*promSvcOuter](), "Save"),
		"ReflectMethod(Deep)":   mustReflectMethod(t, reflect.TypeFor[promSvcDeep](), "Save"),
		"ReflectMethod(Inner)":  mustReflectMethod(t, reflect.TypeFor[promSvcInner](), "Save"),
		"ReflectMethod(*Inner)": mustReflectMethod(t, reflect.TypeFor[*promSvcInner](), "Save"),
		"second call, cached":   mustReflectMethod(t, reflect.TypeFor[promSvcOuter](), "Save"),
		"Method(Inner.Save)":    annotated.Method(promSvcInner.Save),
		"Method((*Inner).Save)": annotated.Method((*promSvcInner).Save),
		"Method((*Deep).Save)":  annotated.Method((*promSvcDeep).Save),
		"ReflectMethod(*Deep)":  mustReflectMethod(t, reflect.TypeFor[*promSvcDeep](), "Save"),
	}
	for name, h := range targets {
		db, ok := h.GetOne[DbAnnotation]()
		if !ok || db.Table != "inner_save" {
			t.Fatalf("%s: got %v, %v", name, db, ok)
		}
		requireEqual(t, reflect.TypeFor[promSvcInner](), h.Recv())
		requireEqual(t, "Save", h.Method().Name)
	}

	// pointer-receiver method promoted to *Outer
	h := mustReflectMethod(t, reflect.TypeFor[*promSvcOuter](), "Delete")
	db, ok := h.GetOne[DbAnnotation]()
	if !ok || db.Table != "inner_delete" {
		t.Fatalf("promoted pointer method: got %v, %v", db, ok)
	}
	requireEqual(t, reflect.TypeFor[*promSvcInner](), h.Recv())

	requirePanicsContaining(t, "cannot be added to method annotated_test.promSvcInner.Save more than once", func() {
		annotate.Method(promSvcOuter.Save, DbAnnotation{Table: "again"})
	})
}

func TestPublic_ShadowingMethodIsSeparateTarget(t *testing.T) {
	annotate.Method(promSvcInner.Shadowed, DbAnnotation{Table: "inner_shadowed"})

	// promSvcOuter declares its own Shadowed: it has no annotations
	outer := annotated.Method(promSvcOuter.Shadowed)
	requireEqual(t, reflect.TypeFor[promSvcOuter](), outer.Recv())
	requireLen(t, outer.GetAll[any](), 0)

	annotate.Method(promSvcOuter.Shadowed, DbAnnotation{Table: "outer_shadowed"})
	db, _ := mustReflectMethod(t, reflect.TypeFor[promSvcOuter](), "Shadowed").GetOne[DbAnnotation]()
	requireEqual(t, "outer_shadowed", db.Table)
	db, _ = mustReflectMethod(t, reflect.TypeFor[promSvcInner](), "Shadowed").GetOne[DbAnnotation]()
	requireEqual(t, "inner_shadowed", db.Table)
	// promSvcDeep gets Shadowed from promSvcOuter, not from promSvcInner
	db, _ = mustReflectMethod(t, reflect.TypeFor[promSvcDeep](), "Shadowed").GetOne[DbAnnotation]()
	requireEqual(t, "outer_shadowed", db.Table)
}

// promReaderOuter gets Read from promReader, which gets it from io.Reader.
type promReaderOuter struct{ promReader }

func TestPublic_MethodFromEmbeddedInterfaceBelongsToStruct(t *testing.T) {
	annotate.Method(io.ReadCloser.Close, DbAnnotation{Table: "iface_close"})
	annotate.Method(promReader.Read, DbAnnotation{Table: "holder_read"})

	// the method of a struct that embeds an interface belongs to the struct
	for name, h := range map[string]annotated.MethodTarget{
		"Method(Holder.Read)":          annotated.Method(promReader.Read),
		"ReflectMethod(*Holder)":       mustReflectMethod(t, reflect.TypeFor[*promReader](), "Read"),
		"promoted from the holder":     annotated.Method(promReaderOuter.Read),
		"ReflectMethod(OuterOfHolder)": mustReflectMethod(t, reflect.TypeFor[promReaderOuter](), "Read"),
	} {
		requireEqual(t, reflect.TypeFor[promReader](), h.Recv())
		db, ok := h.GetOne[DbAnnotation]()
		if !ok || db.Table != "holder_read" {
			t.Fatalf("%s: got %v, %v", name, db, ok)
		}
	}

	// the interface method is a separate target
	requireLen(t, annotated.Method(io.Reader.Read).GetAll[any](), 0)
	type closerHolder struct{ io.ReadCloser }
	requireLen(t, mustReflectMethod(t, reflect.TypeFor[closerHolder](), "Close").GetAll[any](), 0)
}

func TestPublic_ReflectMethodNotFound(t *testing.T) {
	// a pointer-receiver method is not in the method set of the value type
	if _, ok := annotated.ReflectMethod(reflect.TypeFor[promSvcInner](), "Delete"); ok {
		t.Fatal("expected false for a pointer-receiver method on the value type")
	}
	if _, ok := annotated.ReflectMethod(nil, "Save"); ok {
		t.Fatal("expected false for a nil type")
	}
	h, _ := annotated.ReflectMethod(reflect.TypeFor[promSvcInner](), "Nope")
	requireLen(t, h.GetAll[any](), 0)
	requireEqual(t, nil, h.Recv())
}
