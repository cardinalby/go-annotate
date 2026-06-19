package structs

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

type zeroSize struct{}

type embedded struct{ Inner int }

// unexported field appears BEFORE the exported one we resolve
type withUnexported struct {
	hidden   int
	Exported int
}

// two same-typed zero-size fields share an address
type withZeroSize struct {
	A zeroSize
	B zeroSize
	C int
}

// non-zero embedded struct
type withEmbedded struct {
	embedded
	Tail int
}

// zero-size embedded struct + a same-typed sibling: both at the same address
type withZeroEmbedded struct {
	zeroSize
	Z zeroSize
}

func TestFieldPtr_UnexportedFieldDoesNotPanic(t *testing.T) {
	p := NewFieldsProbe[withUnexported]()
	ref := p.Ptr(&p.V.Exported) // must not panic on the preceding unexported field
	if got := ref.Field().Name; got != "Exported" {
		t.Fatalf("resolved to %q, want Exported", got)
	}
}

func TestFieldPtr_ZeroSizeIsAmbiguous(t *testing.T) {
	p := NewFieldsProbe[withZeroSize]()
	_, err := p.PtrE(&p.V.B)
	var ambErr ErrAmbiguousFieldPtr
	if !errors.As(err, &ambErr) {
		t.Fatalf("expected ErrAmbiguousFieldPtr, got %v", err)
	}
	// a normally-sized field after the zero-size ones still resolves
	ref := p.Ptr(&p.V.C)
	if ref.Field().Name != "C" {
		t.Fatalf("resolved to %q, want C", ref.Field().Name)
	}
}

func TestFieldPtr_EmbeddedField(t *testing.T) {
	p := NewFieldsProbe[withEmbedded]()

	// a pointer to a promoted (nested) field is not a top-level field -> not found
	_, err := p.PtrE(&p.V.Inner)
	var ambErr ErrAmbiguousFieldPtr
	if errors.As(err, &ambErr) {
		t.Fatalf("promoted field should be not-found, not ambiguous: %v", err)
	}
	if err == nil {
		t.Fatalf("expected not-found error for promoted field, got nil")
	}

	// a pointer to the embedded field itself resolves to it
	if ref := p.Ptr(&p.V.embedded); ref.Field().Name != "embedded" {
		t.Fatalf("resolved to %q, want embedded", ref.Field().Name)
	}
	// the non-aliasing tail field resolves fine
	if ref := p.Ptr(&p.V.Tail); ref.Field().Name != "Tail" {
		t.Fatalf("resolved to %q, want Tail", ref.Field().Name)
	}
}

func TestFieldPtr_ZeroSizeEmbeddedIsAmbiguous(t *testing.T) {
	p := NewFieldsProbe[withZeroEmbedded]()
	_, err := p.PtrE(&p.V.Z)
	var ambErr ErrAmbiguousFieldPtr
	if !errors.As(err, &ambErr) {
		t.Fatalf("expected ErrAmbiguousFieldPtr for zero-size embedded, got %v", err)
	}
}

func TestFieldPtr_NotAPointer(t *testing.T) {
	p := NewFieldsProbe[withUnexported]()
	_, err := p.PtrE(42)
	var notPtr ErrNotAFieldPointer
	if !errors.As(err, &notPtr) {
		t.Fatalf("expected ErrNotAFieldPointer, got %v", err)
	}
	_, err = p.PtrE(nil)
	if !errors.As(err, &notPtr) {
		t.Fatalf("expected ErrNotAFieldPointer for nil, got %v", err)
	}
}

type person struct {
	Name string
	Age  int
}

// embeds a non-zero struct so a promoted field can be resolved by name
type employee struct {
	person
	Salary int
}

// manager embeds employee (which embeds person), so person's fields are promoted two levels deep
// (index path of length 3). Used to exercise multi-element index encode/decode.
type manager struct {
	employee
	Reports int
}

func mustPanic(t *testing.T, what string, fn func()) {
	t.Helper()
	defer func() {
		if r := recover(); r == nil {
			t.Fatalf("%s: expected panic, got none", what)
		}
	}()
	fn()
}

// --------------------------------------------------------------------------
// NamedFieldOf / NamedFieldOfE
// --------------------------------------------------------------------------

func TestNamedFieldOfE(t *testing.T) {
	ref, err := NamedFieldOfE[person]("Age")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ref.Field().Name != "Age" || ref.Field().Type != reflect.TypeFor[int]() {
		t.Fatalf("got field %+v", ref.Field())
	}

	_, err = NamedFieldOfE[person]("Missing")
	if err == nil || !strings.Contains(err.Error(), "Missing") {
		t.Fatalf("expected not-found error mentioning the field, got %v", err)
	}

	_, err = NamedFieldOfE[int]("X")
	var notStruct ErrNotAStruct
	if !errors.As(err, &notStruct) {
		t.Fatalf("expected ErrNotAStruct, got %v", err)
	}
}

func TestNamedFieldOf_Panics(t *testing.T) {
	if ref := NamedFieldOf[person]("Name"); ref.Field().Name != "Name" {
		t.Fatalf("got %q", ref.Field().Name)
	}
	mustPanic(t, "missing field", func() { NamedFieldOf[person]("Missing") })
	mustPanic(t, "not a struct", func() { NamedFieldOf[int]("X") })
}

func TestNamedFieldOf_PromotedField(t *testing.T) {
	// FieldByName resolves promoted fields; Index is a multi-element path
	ref, err := NamedFieldOfE[employee]("Name")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ref.Field().Index) < 2 {
		t.Fatalf("expected promoted field to have a multi-element index, got %v", ref.Field().Index)
	}
}

// --------------------------------------------------------------------------
// IndexedFieldOf / IndexedFieldOfE
// --------------------------------------------------------------------------

func TestIndexedFieldOfE(t *testing.T) {
	ref, err := IndexedFieldOfE[person](1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ref.Field().Name != "Age" {
		t.Fatalf("index 1 -> %q, want Age", ref.Field().Name)
	}

	for _, bad := range []int{-1, 2, 100} {
		if _, err := IndexedFieldOfE[person](bad); err == nil {
			t.Fatalf("index %d: expected out-of-bounds error", bad)
		}
	}

	_, err = IndexedFieldOfE[int](0)
	var notStruct ErrNotAStruct
	if !errors.As(err, &notStruct) {
		t.Fatalf("expected ErrNotAStruct, got %v", err)
	}
}

func TestIndexedFieldOf_Panics(t *testing.T) {
	if ref := IndexedFieldOf[person](0); ref.Field().Name != "Name" {
		t.Fatalf("got %q", ref.Field().Name)
	}
	mustPanic(t, "out of bounds", func() { IndexedFieldOf[person](5) })
	mustPanic(t, "not a struct", func() { IndexedFieldOf[int](0) })
}

// --------------------------------------------------------------------------
// FieldPtrOf (panic variant) + FieldPtrOfE not-a-struct
// --------------------------------------------------------------------------

func TestFieldPtrOf_Panics(t *testing.T) {
	p := new(person)
	if ref := FieldPtrOf(p, &p.Name); ref.Field().Name != "Name" {
		t.Fatalf("got %q", ref.Field().Name)
	}
	// a pointer not belonging to the probe struct -> not found -> panic
	other := new(person)
	mustPanic(t, "foreign pointer", func() { FieldPtrOf(p, &other.Name) })
}

func TestFieldPtrOfE_NotAStruct(t *testing.T) {
	_, err := FieldPtrOfE(new(int), new(int))
	var notStruct ErrNotAStruct
	if !errors.As(err, &notStruct) {
		t.Fatalf("expected ErrNotAStruct, got %v", err)
	}
}

// --------------------------------------------------------------------------
// fieldRef methods
// --------------------------------------------------------------------------

func TestFieldRef_Accessors(t *testing.T) {
	ref := NamedFieldOf[person]("Name")

	if ref.StructType() != reflect.TypeFor[person]() {
		t.Fatalf("StructType() = %v", ref.StructType())
	}
	if ref.Field().Name != "Name" {
		t.Fatalf("Field() = %+v", ref.Field())
	}
	if got := ref.String(); got != "person.Name" {
		t.Fatalf("String() = %q, want person.Name", got)
	}
}

func TestFieldRef_GetFieldValueFor(t *testing.T) {
	ref := NamedFieldOf[person]("Name")

	v, err := ref.GetFieldValueFor(person{Name: "Bob", Age: 30})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v.String() != "Bob" {
		t.Fatalf("got %q, want Bob", v.String())
	}

	// wrong dynamic type
	_, err = ref.GetFieldValueFor(42)
	var wrongType ErrUnexpectedStructType
	if !errors.As(err, &wrongType) {
		t.Fatalf("expected ErrUnexpectedStructType for int, got %v", err)
	}

	// a pointer to the struct is also the wrong type (the ref is for the value type)
	_, err = ref.GetFieldValueFor(&person{})
	if !errors.As(err, &wrongType) {
		t.Fatalf("expected ErrUnexpectedStructType for *person, got %v", err)
	}
}

func TestFieldRef_GetFieldValueFor_PromotedField(t *testing.T) {
	ref := NamedFieldOf[employee]("Salary")
	v, err := ref.GetFieldValueFor(employee{Salary: 99})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v.Int() != 99 {
		t.Fatalf("got %d, want 99", v.Int())
	}
}

// Salary above is a top-level field of employee (single index); Name is promoted from the
// embedded person (multi-element index), so this exercises the FieldByIndex value path.
func TestFieldRef_GetFieldValueFor_PromotedFromEmbedded(t *testing.T) {
	ref := NamedFieldOf[employee]("Name")
	if got := ref.Field().Index; len(got) < 2 {
		t.Fatalf("expected multi-element index for promoted field, got %v", got)
	}
	v, err := ref.GetFieldValueFor(employee{person: person{Name: "Bob"}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v.String() != "Bob" {
		t.Fatalf("got %q, want Bob", v.String())
	}
}

// Name in manager is promoted two levels deep (index path of length 3), so this verifies the
// comma-encoded multi-element index round-trips for paths longer than two, for both the
// reconstructed StructField and the resolved value.
func TestFieldRef_DeeplyPromotedField(t *testing.T) {
	ref := NamedFieldOf[manager]("Name")

	if got := ref.Field().Index; len(got) != 3 {
		t.Fatalf("expected 3-element index, got %v", got)
	}
	if ref.Field().Name != "Name" || ref.Field().Type != reflect.TypeFor[string]() {
		t.Fatalf("reconstructed field mismatch: %+v", ref.Field())
	}
	if got := ref.String(); got != "manager.Name" {
		t.Fatalf("String() = %q, want manager.Name", got)
	}

	v, err := ref.GetFieldValueFor(manager{employee: employee{person: person{Name: "Ann"}}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v.String() != "Ann" {
		t.Fatalf("got %q, want Ann", v.String())
	}
}

// A promoted field's multi-element (string) index must give a stable map-key identity: two
// independently created refs to the same promoted field must collide on one key.
func TestFieldRef_PromotedFieldMapKeyIdentity(t *testing.T) {
	m := map[FieldRefOf[manager]]int{}
	m[NamedFieldOf[manager]("Name")] = 1
	m[NamedFieldOf[manager]("Name")] = 2 // same promoted field -> same key, overwrites
	m[NamedFieldOf[manager]("Reports")] = 3

	if len(m) != 2 {
		t.Fatalf("expected 2 distinct keys, got %d", len(m))
	}
	if got := m[NamedFieldOf[manager]("Name")]; got != 2 {
		t.Fatalf("promoted-field key did not collide/overwrite: got %d, want 2", got)
	}
}

// --------------------------------------------------------------------------
// FieldsProbe delegators
// --------------------------------------------------------------------------

func TestFieldsProbe(t *testing.T) {
	p := NewFieldsProbe[person]()
	if p.V == nil {
		t.Fatal("probe value must be allocated")
	}

	// All four ways of referencing must resolve to the same field.
	refs := map[string]FieldRefOf[person]{
		"Named": p.Name("Age"),
		"Index": p.Index(1),
		"Ptr":   p.Ptr(&p.V.Age),
	}
	for kind, ref := range refs {
		if ref.Field().Name != "Age" {
			t.Fatalf("%s resolved to %q, want Age", kind, ref.Field().Name)
		}
	}

	if _, err := p.NameE("Missing"); err == nil {
		t.Fatal("NamedE: expected error")
	}
	if _, err := p.IndexE(99); err == nil {
		t.Fatal("IndexE: expected error")
	}
	if ref, err := p.IndexE(0); err != nil || ref.Field().Name != "Name" {
		t.Fatalf("IndexE(0) = %v, %v", ref, err)
	}
}

// --------------------------------------------------------------------------
// FieldRefOf must be usable as a map key (identity is comparable)
// --------------------------------------------------------------------------

func TestFieldRef_UsableAsMapKey(t *testing.T) {
	m := map[FieldRefOf[employee]][]string{}

	// promoted (multi-element index) and top-level refs must all be valid keys
	m[NamedFieldOf[employee]("Name")] = []string{"a"}
	m[IndexedFieldOf[employee](1)] = []string{"b"} // Salary

	// the same field referenced two different ways must collide on the same key
	p := NewFieldsProbe[employee]()
	m[p.Ptr(&p.V.Salary)] = append(m[IndexedFieldOf[employee](1)], "c")

	if got := m[NamedFieldOf[employee]("Salary")]; len(got) != 2 {
		t.Fatalf("expected Ptr and Index refs to share a key (len 2), got %v", got)
	}
	if len(m) != 2 {
		t.Fatalf("expected 2 distinct keys, got %d", len(m))
	}
}

// --------------------------------------------------------------------------
// Error types
// --------------------------------------------------------------------------

func TestErrorMessages(t *testing.T) {
	cases := []struct {
		name     string
		err      error
		contains string
	}{
		{"ErrNotAStruct", ErrNotAStruct{Actual: reflect.TypeFor[int]()}, "expected 'struct'"},
		{"ErrUnexpectedStructType", ErrUnexpectedStructType{
			Expected: reflect.TypeFor[person](), Actual: reflect.TypeFor[employee](),
		}, "expected struct type"},
		{"ErrNotAFieldPointer", ErrNotAFieldPointer{Actual: reflect.TypeFor[int]()}, "must be a non-nil pointer"},
		{"ErrNotAFieldPointer-nil", ErrNotAFieldPointer{Actual: nil}, "must be a non-nil pointer"},
		{"ErrAmbiguousFieldPtr", ErrAmbiguousFieldPtr{
			StructType: reflect.TypeFor[withZeroSize](), Fields: []string{"A", "B"},
		}, "ambiguous"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			msg := tc.err.Error()
			if !strings.Contains(msg, tc.contains) {
				t.Fatalf("Error() = %q, want it to contain %q", msg, tc.contains)
			}
		})
	}
}
