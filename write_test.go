package annotate_test

import (
	"reflect"
	"testing"

	"github.com/cardinalby/go-annotate"
	"github.com/cardinalby/go-annotate/annotated"
	"github.com/cardinalby/go-fieldsx"
)

// Tests of the functions Type, Field and Method. They use the global registry, so each test
// annotates its own types.

// ---------------------------------------------------------------------------
// Type
// ---------------------------------------------------------------------------

func TestPublic_TypeSecondAddAppends(t *testing.T) {
	type DoubleAdd struct{ X int }
	annotate.Type[DoubleAdd](DbAnnotation{Table: "a"})
	// another package may add its own annotations to the same type
	target := annotate.Type[DoubleAdd](HttpAnnotation{Path: "/b"})
	requireLen(t, target.GetAll[any](), 2)
	requirePanicsContaining(t, "annotation annotate_test.DbAnnotation cannot be added to type annotate_test.DoubleAdd more than once", func() {
		annotate.Type[DoubleAdd](DbAnnotation{Table: "c"})
	})
}

func TestPublic_PointerAnnotationPanics(t *testing.T) {
	type PtrAnnType struct{ X int }
	requirePanicsContaining(t, "is a pointer", func() {
		annotate.Type[PtrAnnType](&DbAnnotation{Table: "x"})
	})
	// nothing was stored, so a correct add still works
	annotate.Type[PtrAnnType](DbAnnotation{Table: "x"})
	requireLen(t, annotated.Type[PtrAnnType]().GetAll[any](), 1)

	type PtrAnnField struct{ Name string }
	requirePanicsContaining(t, "is a pointer", func() {
		annotate.Field(fieldRef[PtrAnnField](t, "Name"), &DbAnnotation{Table: "x"})
	})
}

func TestPublic_TypeAddHookGetsElemType(t *testing.T) {
	// UserOnlyAnnotation accepts only reflect.TypeFor[User](); via *User it must still see User.
	// (User is not annotated through the global registry anywhere else.)
	requireNotPanics(t, func() {
		annotate.Type[*User](UserOnlyAnnotation{})
	})
	requireLen(t, annotated.Type[User]().GetAll[UserOnlyAnnotation](), 1)
}

func TestPublic_AddReturnsTarget(t *testing.T) {
	type AddResult struct{ Name string }

	typ := annotate.Type[AddResult](DbAnnotation{Table: "t"})
	requireEqual(t, annotated.Type[AddResult](), typ)
	requireEqual(t, reflect.TypeFor[AddResult](), typ.Type())

	field := annotate.Field(fieldRef[AddResult](t, "Name"), DbAnnotation{Table: "col"})
	requireEqual(t, reflect.TypeFor[AddResult](), field.StructType())
	requireEqual(t, "Name", field.Field().Name)

	method := annotate.Method(addResultSvc.Run, DbAnnotation{Table: "run"})
	requireEqual(t, reflect.TypeFor[addResultSvc](), method.Recv())
	requireEqual(t, "Run", method.Method().Name)

	// the returned targets read the annotations
	requireEqual(t, true, typ.Has[DbAnnotation]())
	requireEqual(t, true, field.Has[DbAnnotation]())
	requireEqual(t, true, method.Has[DbAnnotation]())
}

type addResultSvc struct{}

func (addResultSvc) Run() {}

// ---------------------------------------------------------------------------
// Field: for fields found at run time
// ---------------------------------------------------------------------------

func TestPublic_FieldAddByName(t *testing.T) {
	type ByNameStruct struct{ Title string }
	ref, err := fieldsx.ByNameFor[ByNameStruct]("Title")
	if err != nil {
		t.Fatalf("ByNameFor: %v", err)
	}
	annotate.Field(ref, DbAnnotation{Table: "title_col"})

	got := annotated.Field(ref).GetAll[DbAnnotation]()
	requireLen(t, got, 1)
	requireEqual(t, "title_col", got[0].Table)
}

func TestPublic_FieldAddByIndex(t *testing.T) {
	type ByIndexStruct struct {
		First  string
		Second string
	}
	ref, _ := fieldsx.ByIndexFor[ByIndexStruct](1)
	annotate.Field(ref, DbAnnotation{Table: "second_col"})

	got := fieldTargetByName[ByIndexStruct](t, "Second").GetAll[DbAnnotation]()
	requireLen(t, got, 1)
	requireEqual(t, "second_col", got[0].Table)
	requireLen(t, fieldTargetByName[ByIndexStruct](t, "First").GetAll[any](), 0)
}

func TestPublic_FieldNilRefPanics(t *testing.T) {
	requirePanicsContaining(t, "annotate: Field needs a fieldsx.Ref, got nil", func() {
		annotate.Field(nil, DbAnnotation{})
	})
}

func TestPublic_FieldRepeatable(t *testing.T) {
	type RepeatableField struct{ Role string }
	annotate.Field(fieldRef[RepeatableField](t, "Role"),
		RoleAnnotation{Role: "admin"},
		RoleAnnotation{Role: "auditor"},
	)

	roles := fieldTargetByName[RepeatableField](t, "Role").GetAll[RoleAnnotation]()
	requireLen(t, roles, 2)
	requireEqual(t, "admin", roles[0].Role)
	requireEqual(t, "auditor", roles[1].Role)
}

func TestPublic_FieldSecondAddAppends(t *testing.T) {
	type DoubleField struct{ Name string }
	annotate.Field(fieldRef[DoubleField](t, "Name"), DbAnnotation{Table: "a"})
	target := annotate.Field(fieldRef[DoubleField](t, "Name"), HttpAnnotation{Path: "/b"})
	requireLen(t, target.GetAll[any](), 2)
	requirePanicsContaining(t, "cannot be added to field annotate_test.DoubleField.Name more than once", func() {
		annotate.Field(fieldRef[DoubleField](t, "Name"), DbAnnotation{Table: "c"})
	})
}

func TestPublic_FieldIgnoredNotStored(t *testing.T) {
	type IgnoredField struct{ Name string }
	annotate.Field(fieldRef[IgnoredField](t, "Name"),
		IgnoredAnnotation{Note: "x"},
		DbAnnotation{Table: "kept"},
	)

	h := fieldTargetByName[IgnoredField](t, "Name")
	requireLen(t, h.GetAll[any](), 1)
	requireLen(t, h.GetAll[IgnoredAnnotation](), 0)
}

func TestPublic_FieldRestrictToFieldType(t *testing.T) {
	type RestrictField struct {
		Name string
		Age  int
	}
	// allowed: the field's type is string
	requireNotPanics(t, func() {
		annotate.Field(fieldRef[RestrictField](t, "Name"), StringFieldAnnotation{})
	})
	requireLen(t, fieldTargetByName[RestrictField](t, "Name").GetAll[StringFieldAnnotation](), 1)

	// rejected: the field's type is int, not string
	requirePanicsContaining(t, "cannot be added to field", func() {
		annotate.Field(fieldRef[RestrictField](t, "Age"), StringFieldAnnotation{})
	})
}

func TestPublic_FieldAddPromotedByIndexPath(t *testing.T) {
	type indexesInner struct {
		A int
		B string
	}
	type indexesOuter struct {
		X int
		indexesInner
	}
	// indexesInner (index 1) -> B (index 1)
	ref, err := fieldsx.ByIndexFor[indexesOuter](1, 1)
	if err != nil {
		t.Fatalf("ByIndexFor: %v", err)
	}
	annotate.Field(ref, DbAnnotation{Table: "promoted_col"})

	got := annotated.Field(ref).GetAll[DbAnnotation]()
	requireLen(t, got, 1)
	requireEqual(t, "promoted_col", got[0].Table)

	// the same target as the field in its own struct; the message names the declaring struct
	requireLen(t, fieldTargetByName[indexesInner](t, "B").GetAll[DbAnnotation](), 1)
	requirePanicsContaining(t, "cannot be added to field annotate_test.indexesInner.B more than once", func() {
		annotate.Field(fieldRef[indexesInner](t, "B"), DbAnnotation{Table: "x"})
	})
}

func TestPublic_FieldOfNestedStructPanics(t *testing.T) {
	type nestedInner struct{ V int }
	type nestedOuter struct {
		In  nestedInner
		Ptr *nestedInner
	}
	for name, index := range map[string][]int{"by value": {0, 0}, "through a pointer": {1, 0}} {
		ref, err := fieldsx.ByIndexFor[nestedOuter](index...)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		requirePanicsContaining(t,
			"annotate: field annotate_test.nestedOuter."+ref.Unnest()[0].Field().Name+".V belongs to the nested struct "+
				"annotate_test.nestedInner, because the field "+ref.Unnest()[0].Field().Name+" is not embedded; "+
				"readers of annotate_test.nestedOuter do not see it: annotate V as a field of annotate_test.nestedInner",
			func() { annotate.Field(ref, DbAnnotation{Table: "x"}) })
	}
	// nothing was stored
	requireLen(t, fieldTargetByName[nestedInner](t, "V").GetAll[any](), 0)
}

// FieldRecordingAnnotation records the fields it was added to.
type FieldRecordingAnnotation struct{ annotate.FieldAnnotation }

var recordedFields []reflect.StructField

func (FieldRecordingAnnotation) OnAddToField(f reflect.StructField) error {
	recordedFields = append(recordedFields, f)
	return nil
}

func TestPublic_FieldAddHookGetsFieldOfDeclaringStruct(t *testing.T) {
	type inner struct {
		Skip int
		V    int
	}
	type outer struct {
		Skip1, Skip2 int
		inner
	}
	recordedFields = nil
	ref, err := fieldsx.ByIndexFor[outer](2, 1)
	if err != nil {
		t.Fatal(err)
	}
	annotate.Field(ref, FieldRecordingAnnotation{})

	requireLen(t, recordedFields, 1)
	got := recordedFields[0]
	requireEqual(t, "V", got.Name)
	// index inside the declaring struct, not the path from the outer one
	requireLen(t, got.Index, 1)
	requireEqual(t, 1, got.Index[0])
}

// ---------------------------------------------------------------------------
// Method
// ---------------------------------------------------------------------------

func TestPublic_MethodSecondAddAppends(t *testing.T) {
	annotate.Method(Service.Ping, DbAnnotation{Table: "a"})
	target := annotate.Method(Service.Ping, HttpAnnotation{Path: "/b"})
	requireLen(t, target.GetAll[any](), 2)
	requirePanicsContaining(t, "cannot be added to method annotate_test.Service.Ping more than once", func() {
		annotate.Method(Service.Ping, DbAnnotation{Table: "c"})
	})
}

func TestPublic_MethodUnexportedPanics(t *testing.T) {
	requirePanicsContaining(t, "annotate: annotate_test.Service.hidden is not exported", func() {
		annotate.Method(Service.hidden, DbAnnotation{Table: "x"})
	})
}

func TestPublic_MethodAddHookAccepts(t *testing.T) {
	// Load takes no arguments, so NoArgsAnnotation accepts it.
	requireNotPanics(t, func() {
		annotate.Method(Service.Load, NoArgsAnnotation{})
	})
	requireLen(t, annotated.Method(Service.Load).GetAll[NoArgsAnnotation](), 1)
}

func TestPublic_MethodAddHookRejects(t *testing.T) {
	// Delete takes an int argument, so NoArgsAnnotation rejects it.
	requirePanicsContaining(t, "must take no arguments", func() {
		annotate.Method((*Service).Delete, NoArgsAnnotation{})
	})
}

func TestPublic_MethodRejectsPlainFunc(t *testing.T) {
	plain := func(Service) {}
	requirePanicsContaining(t, "annotate: func(annotate_test.Service) is not a method", func() {
		annotate.Method(plain, DbAnnotation{Table: "x"})
	})
}

func TestPublic_MethodRejectsBoundValue(t *testing.T) {
	// A bound method value (s.Save) has no receiver parameter, so it cannot be a method expression.
	var s Service
	requirePanicsContaining(t, "bound value", func() {
		annotate.Method(s.Save, DbAnnotation{Table: "x"})
	})
}

func TestPublic_MethodRejectsNonFunc(t *testing.T) {
	requirePanicsContaining(t, "annotate: expected a method expression", func() {
		annotate.Method(42, DbAnnotation{Table: "x"})
	})
}
