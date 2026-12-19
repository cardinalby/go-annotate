package annotated_test

import (
	"reflect"
	"testing"

	"github.com/cardinalby/go-annotate"
	"github.com/cardinalby/go-annotate/annotated"
	"github.com/cardinalby/go-fieldsx"
)

// Tests of the read methods of the targets: GetOne, GetAll and Has.

type PubType struct {
	ID   string
	Name string
	Age  int
}

func TestPublic_TypeAddGetAll(t *testing.T) {
	annotate.Type[PubType](
		DbAnnotation{Table: "pub"},
		StrValidatorAnnotation{MaxLength: 8},
	)

	all := annotated.Type[PubType]().GetAll[any]()
	requireLen(t, all, 2)
	requireEqual(t, DbAnnotation{Table: "pub"}, all[0].(DbAnnotation))

	// Get by concrete type
	db := annotated.Type[PubType]().GetAll[DbAnnotation]()
	requireLen(t, db, 1)
	requireEqual(t, "pub", db[0].Table)

	// Get by interface
	validators := annotated.Type[PubType]().GetAll[Validator]()
	requireLen(t, validators, 1)
}

func TestPublic_ReflectTypeReadsSameTarget(t *testing.T) {
	type ReflectPub struct{ X int }
	annotate.Type[ReflectPub](DbAnnotation{Table: "r"})

	// ReflectType and Type[T] address the same target key (reflect.Type).
	all := annotated.ReflectType(reflect.TypeFor[ReflectPub]()).GetAll[any]()
	requireLen(t, all, 1)
}

func TestPublic_GetOnUnannotatedTypeIsEmpty(t *testing.T) {
	type Untouched struct{ X int }
	requireLen(t, annotated.Type[Untouched]().GetAll[any](), 0)
	requireLen(t, annotated.Type[Untouched]().GetAll[DbAnnotation](), 0)
}

func TestPublic_GetByInterfaceReturnsAllMatching(t *testing.T) {
	type IfaceType struct{ X int }
	annotate.Type[IfaceType](
		DbAnnotation{Table: "t"},             // not a Validator
		StrValidatorAnnotation{MaxLength: 1}, // Validator
		HttpAnnotation{Path: "/p"},           // not a Validator
		IntValidatorAnnotation{Max: 2},       // Validator
	)

	validators := annotated.Type[IfaceType]().GetAll[Validator]()
	requireLen(t, validators, 2)
	// returned as the interface type, in insertion order, and usable
	if _, ok := validators[0].(StrValidatorAnnotation); !ok {
		t.Fatalf("expected StrValidatorAnnotation first, got %T", validators[0])
	}
	if _, ok := validators[1].(IntValidatorAnnotation); !ok {
		t.Fatalf("expected IntValidatorAnnotation second, got %T", validators[1])
	}
	if err := validators[1].Validate(0); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestPublic_FieldByInterfaceReturnsAllMatching(t *testing.T) {
	type IfaceField struct{ Value string }
	annotate.FieldsOf(func(s *IfaceField, f *annotate.Fields) {
		f.Add(&s.Value,
			StrValidatorAnnotation{MaxLength: 3},
			DbAnnotation{Table: "ignored_for_iface"}, // not a Validator
			IntValidatorAnnotation{Max: 9},
		)
	})

	validators := fieldTargetByName[IfaceField](t, "Value").GetAll[Validator]()
	requireLen(t, validators, 2)
}

type readSvc struct{}

func (readSvc) Run() {}

func TestPublic_GetOneReturnsFirstMatch(t *testing.T) {
	type ReadType struct{ Name string }
	annotate.Type[ReadType](
		DbAnnotation{Table: "t"},
		RoleAnnotation{Role: "admin"},
		StrValidatorAnnotation{MaxLength: 1},
		RoleAnnotation{Role: "auditor"},
		IntValidatorAnnotation{Max: 2},
	)
	h := annotated.Type[ReadType]()

	// by concrete type
	db, ok := h.GetOne[DbAnnotation]()
	requireEqual(t, true, ok)
	requireEqual(t, "t", db.Table)

	// repeatable: the first one in the order of adding
	role, ok := h.GetOne[RoleAnnotation]()
	requireEqual(t, true, ok)
	requireEqual(t, "admin", role.Role)

	// by interface: the first implementer in the order of adding
	v, ok := h.GetOne[Validator]()
	requireEqual(t, true, ok)
	if _, isStr := v.(StrValidatorAnnotation); !isStr {
		t.Fatalf("expected StrValidatorAnnotation, got %T", v)
	}

	// no match: zero value and false
	http, ok := h.GetOne[HttpAnnotation]()
	requireEqual(t, false, ok)
	requireEqual(t, HttpAnnotation{}, http)
	nilValidator, ok := annotated.Type[struct{ unannotated int }]().GetOne[Validator]()
	requireEqual(t, false, ok)
	if nilValidator != nil {
		t.Fatalf("expected nil interface, got %v", nilValidator)
	}

	// GetOne[any] is the first annotation
	first, ok := h.GetOne[any]()
	requireEqual(t, true, ok)
	requireEqual(t, DbAnnotation{Table: "t"}, first.(DbAnnotation))
}

func TestPublic_GetOneOnFieldAndMethod(t *testing.T) {
	type ReadField struct{ Name string }
	annotate.FieldsOf(func(s *ReadField, f *annotate.Fields) { f.Add(&s.Name, DbAnnotation{Table: "col"}) })
	ref, _ := fieldsx.ByNameFor[ReadField]("Name")
	db, ok := annotated.Field(ref).GetOne[DbAnnotation]()
	requireEqual(t, true, ok)
	requireEqual(t, "col", db.Table)
	_, ok = annotated.Field(ref).GetOne[HttpAnnotation]()
	requireEqual(t, false, ok)

	annotate.Method(readSvc.Run, DbAnnotation{Table: "run"})
	db, ok = annotated.Method(readSvc.Run).GetOne[DbAnnotation]()
	requireEqual(t, true, ok)
	requireEqual(t, "run", db.Table)
	_, ok = annotated.Method(readSvc.Run).GetOne[HttpAnnotation]()
	requireEqual(t, false, ok)
}

func TestPublic_GetAllReturnsNewSlice(t *testing.T) {
	type AllSlice struct{ X int }
	annotate.Type[AllSlice](DbAnnotation{Table: "t"}, HttpAnnotation{Path: "/"})

	all := annotated.Type[AllSlice]().GetAll[any]()
	requireLen(t, all, 2)
	all[0] = HttpAnnotation{Path: "/hacked"}

	requireEqual(t, DbAnnotation{Table: "t"}, annotated.Type[AllSlice]().GetAll[any]()[0].(DbAnnotation))
}

type hasSvc struct{}

func (hasSvc) Run() {}

func TestPublic_Has(t *testing.T) {
	type HasType struct{ Name string }
	typ := annotate.Type[HasType](DbAnnotation{Table: "t"}, StrValidatorAnnotation{MaxLength: 1})
	annotate.FieldsOf(func(s *HasType, f *annotate.Fields) { f.Add(&s.Name, DbAnnotation{Table: "col"}) })
	field := fieldTargetByName[HasType](t, "Name")
	method := annotate.Method(hasSvc.Run, DbAnnotation{Table: "run"})

	// by concrete type
	requireEqual(t, true, typ.Has[DbAnnotation]())
	requireEqual(t, true, field.Has[DbAnnotation]())
	requireEqual(t, true, method.Has[DbAnnotation]())
	requireEqual(t, false, typ.Has[HttpAnnotation]())
	requireEqual(t, false, field.Has[HttpAnnotation]())
	requireEqual(t, false, method.Has[HttpAnnotation]())

	// by interface
	requireEqual(t, true, typ.Has[Validator]())
	requireEqual(t, false, field.Has[Validator]())
	requireEqual(t, true, typ.Has[any]())

	// a target without annotations
	requireEqual(t, false, annotated.Type[struct{ notAnnotated int }]().Has[any]())
}

func TestPublic_ReflectField(t *testing.T) {
	type rfInner struct{ B string }
	type rfOuter struct {
		A string
		rfInner
	}
	annotate.FieldsOf(func(o *rfOuter, f *annotate.Fields) {
		f.Add(&o.A, DbAnnotation{Table: "a"})
	})
	annotate.FieldsOf(func(i *rfInner, f *annotate.Fields) {
		f.Add(&i.B, DbAnnotation{Table: "b"})
	})
	outer := reflect.TypeFor[rfOuter]()

	// an own field, from the struct type and from a pointer to it
	for _, structType := range []reflect.Type{outer, reflect.PointerTo(outer)} {
		f, ok := annotated.ReflectField(structType, outer.Field(0))
		requireEqual(t, true, ok)
		db, _ := f.GetOne[DbAnnotation]()
		requireEqual(t, "a", db.Table)
	}

	// a promoted field is the same target as the field of the struct that declares it
	sf, _ := outer.FieldByName("B")
	promoted, ok := annotated.ReflectField(outer, sf)
	requireEqual(t, true, ok)
	requireEqual(t, reflect.TypeFor[rfInner](), promoted.Ref().StructType())
	db, _ := promoted.GetOne[DbAnnotation]()
	requireEqual(t, "b", db.Table)
	own, ok := annotated.ReflectField(reflect.TypeFor[rfInner](), reflect.TypeFor[rfInner]().Field(0))
	requireEqual(t, true, ok)
	requireEqual(t, true, own.Ref().Equal(promoted.Ref()))

	// every visible field can be found
	for _, vf := range reflect.VisibleFields(outer) {
		_, ok := annotated.ReflectField(outer, vf)
		requireEqual(t, true, ok)
	}

	// not found: reports false and a zero target that reads nothing
	notFound := map[string]func() (annotated.FieldTarget, bool){
		"nil type": func() (annotated.FieldTarget, bool) { return annotated.ReflectField(nil, outer.Field(0)) },
		"not a struct": func() (annotated.FieldTarget, bool) {
			return annotated.ReflectField(reflect.TypeFor[int](), outer.Field(0))
		},
		"zero StructField": func() (annotated.FieldTarget, bool) {
			return annotated.ReflectField(outer, reflect.StructField{})
		},
		"index out of range": func() (annotated.FieldTarget, bool) {
			return annotated.ReflectField(outer, reflect.StructField{Name: "X", Index: []int{9}})
		},
		"field of other type": func() (annotated.FieldTarget, bool) {
			return annotated.ReflectField(outer, reflect.TypeFor[User]().Field(0))
		},
	}
	for name, find := range notFound {
		f, ok := find()
		if ok {
			t.Fatalf("%s: expected false", name)
		}
		requireLen(t, f.GetAll[any](), 0)
	}
}

func TestPublic_ZeroTargetsReadNothing(t *testing.T) {
	requireLen(t, annotated.TypeTarget{}.GetAll[any](), 0)
	requireLen(t, annotated.FieldTarget{}.GetAll[any](), 0)
	requireLen(t, annotated.MethodTarget{}.GetAll[any](), 0)
	requireLen(t, annotated.ReflectType(nil).GetAll[any](), 0)
	requireLen(t, annotated.Field(nil).GetAll[any](), 0)
	requireEqual(t, false, annotated.TypeTarget{}.Has[any]())
	requireEqual(t, false, annotated.FieldTarget{}.Has[any]())
	requireEqual(t, false, annotated.MethodTarget{}.Has[any]())
	_, ok := annotated.MethodTarget{}.GetOne[any]()
	requireEqual(t, false, ok)
}
