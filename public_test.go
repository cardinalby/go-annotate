package annotate

import (
	"reflect"
	"testing"

	"github.com/cardinalby/go-fieldsx"
)

// Dedicated types per test area: the public API uses the package-global registry, where each
// target may be annotated only once, so tests must not share target types.

type PubType struct {
	ID   string
	Name string
	Age  int
}

func TestPublic_TypeAddGetAll(t *testing.T) {
	Type[PubType]().Add(
		DbAnnotation{Table: "pub"},
		StrValidatorAnnotation{MaxLength: 8},
	)

	all := GetAll(Type[PubType]())
	requireLen(t, all, 2)
	requireEqual(t, DbAnnotation{Table: "pub"}, all[0].(DbAnnotation))

	// Get by concrete type
	db := Get[DbAnnotation](Type[PubType]())
	requireLen(t, db, 1)
	requireEqual(t, "pub", db[0].Table)

	// Get by interface
	validators := Get[Validator](Type[PubType]())
	requireLen(t, validators, 1)
}

func TestPublic_ReflectTypeReadsSameTarget(t *testing.T) {
	type ReflectPub struct{ X int }
	Type[ReflectPub]().Add(DbAnnotation{Table: "r"})

	// ReflectType and Type[T] address the same target key (reflect.Type).
	all := ReflectType(reflect.TypeFor[ReflectPub]()).GetAll()
	requireLen(t, all, 1)
}

func TestPublic_TypeSecondAddPanics(t *testing.T) {
	type DoubleAdd struct{ X int }
	Type[DoubleAdd]().Add(DbAnnotation{Table: "a"})
	requirePanicsContaining(t, "already added to type", func() {
		Type[DoubleAdd]().Add(HttpAnnotation{Path: "/b"})
	})
}

func TestPublic_GetOnUnannotatedTypeIsEmpty(t *testing.T) {
	type Untouched struct{ X int }
	requireLen(t, GetAll(Type[Untouched]()), 0)
	requireLen(t, Get[DbAnnotation](Type[Untouched]()), 0)
}

func TestPublic_GetByInterfaceReturnsAllMatching(t *testing.T) {
	type IfaceType struct{ X int }
	Type[IfaceType]().Add(
		DbAnnotation{Table: "t"},             // not a Validator
		StrValidatorAnnotation{MaxLength: 1}, // Validator
		HttpAnnotation{Path: "/p"},           // not a Validator
		IntValidatorAnnotation{Max: 2},       // Validator
	)

	validators := Get[Validator](Type[IfaceType]())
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

// ---------------------------------------------------------------------------
// Fields via StructFields
// ---------------------------------------------------------------------------

func TestPublic_StructFieldsByPtr(t *testing.T) {
	type ByPtrStruct struct {
		Name string
		Age  int
	}
	sf := FieldsOf[ByPtrStruct]()
	// The probe pointer must resolve against the same accessor instance (pointer receiver).
	sf.Ptr(&sf.P.Name, DbAnnotation{Table: "name_col"})

	ref, err := fieldsx.ByNameFor[ByPtrStruct]("Name")
	if err != nil {
		t.Fatalf("ByNameFor: %v", err)
	}
	h := Field(ref)
	got := Get[DbAnnotation](h)
	requireLen(t, got, 1)
	requireEqual(t, "name_col", got[0].Table)

	// A different field of the same struct stays empty.
	ageRef, _ := fieldsx.ByNameFor[ByPtrStruct]("Age")
	ageH := Field(ageRef)
	requireLen(t, GetAll(ageH), 0)
}

func TestPublic_StructFieldsByName(t *testing.T) {
	type ByNameStruct struct{ Title string }
	FieldsOf[ByNameStruct]().Name("Title", DbAnnotation{Table: "title_col"})

	ref, _ := fieldsx.ByNameFor[ByNameStruct]("Title")
	h := Field(ref)
	got := Get[DbAnnotation](h)
	requireLen(t, got, 1)
	requireEqual(t, "title_col", got[0].Table)
}

func TestPublic_StructFieldsByIndex(t *testing.T) {
	type ByIndexStruct struct {
		First  string
		Second string
	}
	FieldsOf[ByIndexStruct]().Index(1, DbAnnotation{Table: "second_col"})

	ref, _ := fieldsx.ByIndexFor[ByIndexStruct](1)
	h := Field(ref)
	got := Get[DbAnnotation](h)
	requireLen(t, got, 1)
	requireEqual(t, "second_col", got[0].Table)
}

// fieldHandleByName builds a handle for the named field of StructT, failing the test on error.
func fieldHandleByName[StructT any](t *testing.T, name string) TargetHandle {
	t.Helper()
	ref, err := fieldsx.ByNameFor[StructT](name)
	if err != nil {
		t.Fatalf("ByNameFor(%q): %v", name, err)
	}
	return Field(ref)
}

func TestPublic_FieldRepeatable(t *testing.T) {
	type RepeatableField struct{ Role string }
	FieldsOf[RepeatableField]().Name("Role",
		RoleAnnotation{Role: "admin"},
		RoleAnnotation{Role: "auditor"},
	)

	roles := Get[RoleAnnotation](fieldHandleByName[RepeatableField](t, "Role"))
	requireLen(t, roles, 2)
	requireEqual(t, "admin", roles[0].Role)
	requireEqual(t, "auditor", roles[1].Role)
}

func TestPublic_FieldByInterfaceReturnsAllMatching(t *testing.T) {
	type IfaceField struct{ Value string }
	FieldsOf[IfaceField]().Name("Value",
		StrValidatorAnnotation{MaxLength: 3},
		DbAnnotation{Table: "ignored_for_iface"}, // not a Validator
		IntValidatorAnnotation{Max: 9},
	)

	validators := Get[Validator](fieldHandleByName[IfaceField](t, "Value"))
	requireLen(t, validators, 2)
}

func TestPublic_FieldSecondAddPanics(t *testing.T) {
	type DoubleField struct{ Name string }
	FieldsOf[DoubleField]().Name("Name", DbAnnotation{Table: "a"})
	requirePanicsContaining(t, "already added to field", func() {
		FieldsOf[DoubleField]().Name("Name", HttpAnnotation{Path: "/b"})
	})
}

func TestPublic_FieldIgnoredNotStored(t *testing.T) {
	type IgnoredField struct{ Name string }
	FieldsOf[IgnoredField]().Name("Name",
		IgnoredAnnotation{Note: "x"},
		DbAnnotation{Table: "kept"},
	)

	h := fieldHandleByName[IgnoredField](t, "Name")
	requireLen(t, GetAll(h), 1)
	requireLen(t, Get[IgnoredAnnotation](h), 0)
}

func TestPublic_FieldRestrictToFieldType(t *testing.T) {
	type RestrictField struct {
		Name string
		Age  int
	}
	// allowed: the field's type is string
	requireNotPanics(t, func() {
		FieldsOf[RestrictField]().Name("Name", StringFieldAnnotation{})
	})
	requireLen(t, Get[StringFieldAnnotation](fieldHandleByName[RestrictField](t, "Name")), 1)

	// rejected: the field's type is int, not string
	requirePanicsContaining(t, "cannot be applied to field", func() {
		FieldsOf[RestrictField]().Name("Age", StringFieldAnnotation{})
	})
}

func TestPublic_StructFieldsIndexesNested(t *testing.T) {
	type indexesInner struct {
		A int
		B string
	}
	type indexesOuter struct {
		X  int
		In indexesInner
	}
	// In (index 1) -> B (index 1)
	FieldsOf[indexesOuter]().Indexes([]int{1, 1}, DbAnnotation{Table: "nested_col"})

	ref, err := fieldsx.ByIndexFor[indexesOuter](1, 1)
	if err != nil {
		t.Fatalf("ByIndexFor: %v", err)
	}
	h := Field(ref)
	got := Get[DbAnnotation](h)
	requireLen(t, got, 1)
	requireEqual(t, "nested_col", got[0].Table)
}

func TestPublic_StructFieldsPtrUnknownPointerPanics(t *testing.T) {
	type PtrPanic struct{ Name string }
	sf := FieldsOf[PtrPanic]()
	var foreign int
	requirePanicsContaining(t, "not found", func() {
		sf.Ptr(&foreign, DbAnnotation{Table: "x"})
	})
}

func TestPublic_StructFieldsNameUnknownPanics(t *testing.T) {
	type NamePanic struct{ X int }
	requirePanicsContaining(t, "not found", func() {
		FieldsOf[NamePanic]().Name("Nope", DbAnnotation{Table: "x"})
	})
}
