package registry

import (
	"fmt"
	"reflect"
	"sync"
	"testing"

	"github.com/cardinalby/go-fieldsx"
)

// The registry stores any values: the rules of adding (markers, Repeatable, Conditional, add
// hooks) are tested in package annotate. Here the annotations are plain structs.

type userT struct {
	ID   string
	Name string
}
type orderT struct{ ID string }
type productT struct{ SKU string }

func (userT) Save() {}

type dbAnn struct{ Table string }
type httpAnn struct{ Path string }

type validator interface{ Validate(value any) error }

// strValidator and intValidator implement validator with a value receiver.
type strValidator struct{ MaxLength int }

func (strValidator) Validate(any) error { return nil }

type intValidator struct{ Max int }

func (intValidator) Validate(any) error { return nil }

// ptrValidator implements validator with a pointer receiver: the stored value does not.
type ptrValidator struct{ Min int }

func (*ptrValidator) Validate(any) error { return nil }

func typeTarget[T any]() Target {
	return TypeTarget(reflect.TypeFor[T]())
}

func ofType[T any, A any](r *Registry) []A {
	return AllOf[A](r.Annotations(TypeKey(reflect.TypeFor[T]())))
}

// ---------------------------------------------------------------------------
// Add and read
// ---------------------------------------------------------------------------

// mustAdd adds annotations with no check and fails the test on an error.
func mustAdd(t *testing.T, r *Registry, target Target, annotations ...any) {
	t.Helper()
	if err := r.Add(target, annotations, nil); err != nil {
		t.Fatalf("Add: %v", err)
	}
}

func TestAdd_StoresAndReturnsAnnotations(t *testing.T) {
	r := New()
	mustAdd(t, r, typeTarget[userT](), dbAnn{Table: "users"}, httpAnn{Path: "/users"})

	all := ofType[userT, any](r)
	requireLen(t, all, 2)
	// insertion order is preserved
	requireEqual(t, dbAnn{Table: "users"}, all[0].(dbAnn))
	requireEqual(t, httpAnn{Path: "/users"}, all[1].(httpAnn))
}

func TestAdd_DifferentTargetsAreIsolated(t *testing.T) {
	r := New()
	mustAdd(t, r, typeTarget[userT](), dbAnn{Table: "users"})
	mustAdd(t, r, typeTarget[orderT](), dbAnn{Table: "orders"})

	requireLen(t, ofType[userT, any](r), 1)
	requireLen(t, ofType[orderT, any](r), 1)
	requireEqual(t, "users", ofType[userT, dbAnn](r)[0].Table)
	requireEqual(t, "orders", ofType[orderT, dbAnn](r)[0].Table)
}

func TestAdd_SecondAddAppends(t *testing.T) {
	r := New()
	mustAdd(t, r, typeTarget[userT](), dbAnn{Table: "users"})
	mustAdd(t, r, typeTarget[orderT](), dbAnn{Table: "orders"})
	before := r.Annotations(TypeKey(reflect.TypeFor[userT]()))
	mustAdd(t, r, typeTarget[userT](), httpAnn{Path: "/users"})

	all := ofType[userT, any](r)
	requireLen(t, all, 2)
	requireEqual(t, dbAnn{Table: "users"}, all[0].(dbAnn))
	requireEqual(t, httpAnn{Path: "/users"}, all[1].(httpAnn))
	// a slice returned before is not changed
	requireLen(t, before, 1)

	// the target keeps the position of its first add
	entries := r.Entries()
	requireLen(t, entries, 2)
	requireEqual(t, reflect.TypeFor[userT](), entries[0].Target.Type)
	requireLen(t, entries[0].Annotations, 2)
}

func TestAdd_CheckSeesExistingAndCanReject(t *testing.T) {
	r := New()
	mustAdd(t, r, typeTarget[userT](), dbAnn{Table: "users"})

	var seen []any
	err := r.Add(typeTarget[userT](), []any{httpAnn{}}, func(existing []any) error {
		seen = existing
		return fmt.Errorf("rejected")
	})
	if err == nil || err.Error() != "rejected" {
		t.Fatalf("expected the error of check, got %v", err)
	}
	requireLen(t, seen, 1)
	// nothing was stored
	requireLen(t, ofType[userT, any](r), 1)

	// check gets nil for a new target
	called := false
	err = r.Add(typeTarget[orderT](), []any{dbAnn{}}, func(existing []any) error {
		called = true
		requireLen(t, existing, 0)
		return nil
	})
	requireEqual(t, nil, err)
	requireEqual(t, true, called)
}

func TestAdd_NoAnnotationsStoresNothing(t *testing.T) {
	r := New()
	mustAdd(t, r, typeTarget[userT]())
	requireLen(t, r.Entries(), 0)
	requireLen(t, ofType[userT, any](r), 0)
}

func TestQueries_OnEmptyRegistry(t *testing.T) {
	r := New()
	requireLen(t, ofType[userT, any](r), 0)
	requireLen(t, ofType[userT, dbAnn](r), 0)
	requireLen(t, r.Entries(), 0)
	// a nil key (the zero type target) is valid and reads nothing
	requireLen(t, r.Annotations(TypeKey(nil)), 0)
}

func TestEntries_ResultDoesNotShareMemory(t *testing.T) {
	type fourthT struct{}
	r := New()
	mustAdd(t, r, typeTarget[userT](), dbAnn{})
	mustAdd(t, r, typeTarget[orderT](), dbAnn{})
	mustAdd(t, r, typeTarget[productT](), dbAnn{})
	entries := r.Entries()
	requireLen(t, entries, 3)

	// an append to the result must not write into the registry
	mine := append(entries, &Entry{Target: typeTarget[httpAnn]()})
	mustAdd(t, r, typeTarget[fourthT](), dbAnn{})
	requireEqual(t, reflect.TypeFor[httpAnn](), mine[3].Target.Type)
	requireEqual(t, reflect.TypeFor[fourthT](), r.Entries()[3].Target.Type)

	// a later add to a target does not change the result taken before
	mustAdd(t, r, typeTarget[userT](), httpAnn{})
	requireLen(t, entries[0].Annotations, 1)
	requireLen(t, r.Entries()[0].Annotations, 2)
}

// ---------------------------------------------------------------------------
// FirstOf, AllOf, HasOf
// ---------------------------------------------------------------------------

func TestGetters_ByConcreteType(t *testing.T) {
	anns := []any{dbAnn{Table: "users"}, httpAnn{Path: "/users"}, strValidator{MaxLength: 36}}

	db := AllOf[dbAnn](anns)
	requireLen(t, db, 1)
	requireEqual(t, "users", db[0].Table)

	str := AllOf[strValidator](anns)
	requireLen(t, str, 1)
	requireEqual(t, 36, str[0].MaxLength)

	first, ok := FirstOf[httpAnn](anns)
	requireEqual(t, true, ok)
	requireEqual(t, "/users", first.Path)
	requireEqual(t, true, HasOf[dbAnn](anns))
}

func TestGetters_ByInterfaceMatchesAllImplementers(t *testing.T) {
	anns := []any{dbAnn{Table: "users"}, strValidator{MaxLength: 36}, intValidator{Max: 100}}

	validators := AllOf[validator](anns)
	requireLen(t, validators, 2)
	// both validators are returned as the interface type, in insertion order
	if _, ok := validators[0].(strValidator); !ok {
		t.Fatalf("expected strValidator, got %T", validators[0])
	}
	if _, ok := validators[1].(intValidator); !ok {
		t.Fatalf("expected intValidator, got %T", validators[1])
	}
	// the interface is actually usable
	if err := validators[0].Validate("x"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	v, ok := FirstOf[validator](anns)
	requireEqual(t, true, ok)
	requireEqual(t, validator(strValidator{MaxLength: 36}), v)

	// any matches everything
	requireLen(t, AllOf[any](anns), 3)
}

func TestGetters_NoMatch(t *testing.T) {
	anns := []any{dbAnn{Table: "users"}}
	if got := AllOf[httpAnn](anns); got != nil {
		t.Fatalf("expected nil, got %v", got)
	}
	requireLen(t, AllOf[validator](anns), 0)
	requireEqual(t, false, HasOf[validator](anns))
	v, ok := FirstOf[validator](anns)
	requireEqual(t, false, ok)
	requireEqual(t, nil, v)
	h, ok := FirstOf[httpAnn](nil)
	requireEqual(t, false, ok)
	requireEqual(t, httpAnn{}, h)
}

func TestGetters_PointerReceiverInterfaceIsNotMatched(t *testing.T) {
	// the value does NOT implement validator (pointer receiver method)
	anns := []any{ptrValidator{Min: 1}}
	requireLen(t, AllOf[validator](anns), 0)
	// but it is found by its concrete value type
	requireLen(t, AllOf[ptrValidator](anns), 1)
}

func TestGetters_AllOfReturnsNewSlice(t *testing.T) {
	r := New()
	mustAdd(t, r, typeTarget[userT](), dbAnn{Table: "users"})

	all := ofType[userT, any](r)
	all[0] = httpAnn{Path: "/hacked"}

	requireEqual(t, dbAnn{Table: "users"}, ofType[userT, any](r)[0].(dbAnn))
}

// ---------------------------------------------------------------------------
// TargetsWith
// ---------------------------------------------------------------------------

func TestTargetsWith_AnyYieldsEverything(t *testing.T) {
	r := New()
	mustAdd(t, r, typeTarget[userT](), dbAnn{Table: "users"}, httpAnn{Path: "/users"})
	mustAdd(t, r, typeTarget[orderT]()) // a target whose annotations were all skipped
	mustAdd(t, r, typeTarget[productT](), dbAnn{Table: "products"})
	ref, _ := fieldsx.ByNameFor[userT]("Name")
	mustAdd(t, r, FieldTarget(ref), dbAnn{Table: "name"})

	var types []string
	for target, a := range TargetsWith[any](r, KindType) {
		requireEqual(t, KindType, target.Kind)
		types = append(types, fmt.Sprintf("%s:%T", target.Type.Name(), a))
	}
	requireEqual(t,
		"[userT:registry.dbAnn userT:registry.httpAnn productT:registry.dbAnn]",
		fmt.Sprint(types))

	n := 0
	for target, a := range TargetsWith[dbAnn](r, KindField) {
		n++
		requireEqual(t, reflect.TypeFor[userT](), target.Field.StructType())
		requireEqual(t, "name", a.Table)
	}
	requireEqual(t, 1, n)

	for range TargetsWith[any](r, KindMethod) {
		t.Fatal("unexpected method")
	}
}

func TestTargetsWith_StopsWhenLoopBreaks(t *testing.T) {
	r := New()
	mustAdd(t, r, typeTarget[userT](), dbAnn{}, httpAnn{})
	mustAdd(t, r, typeTarget[orderT](), dbAnn{})
	n := 0
	for range TargetsWith[any](r, KindType) {
		n++
		break
	}
	requireEqual(t, 1, n)
}

// TestRegistry_ConcurrentUse is meaningful with the race detector: adds, reads and enumeration
// run at the same time.
func TestRegistry_ConcurrentUse(t *testing.T) {
	r := New()
	const writers, perWriter = 8, 200

	var wg sync.WaitGroup
	for w := 0; w < writers; w++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			for i := 0; i < perWriter; i++ {
				key := [2]int{w, i}
				_ = r.Add(Target{Kind: KindType, Key: key, Type: reflect.TypeFor[userT]()},
					[]any{dbAnn{Table: "t"}, httpAnn{}}, nil)
			}
		}()
		go func() {
			defer wg.Done()
			for i := 0; i < perWriter; i++ {
				_ = AllOf[dbAnn](r.Annotations([2]int{w, i}))
				n := 0
				for range TargetsWith[dbAnn](r, KindType) {
					n++
				}
				if n > writers*perWriter {
					t.Errorf("enumerated %d annotations, more than were stored", n)
				}
			}
		}()
	}
	wg.Wait()

	n := 0
	for range TargetsWith[dbAnn](r, KindType) {
		n++
	}
	requireEqual(t, writers*perWriter, n)

	// the same target from many goroutines: every add is kept, none is lost
	same := Target{Kind: KindType, Key: "same", Type: reflect.TypeFor[userT]()}
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = r.Add(same, []any{dbAnn{}}, nil)
		}()
	}
	wg.Wait()
	requireLen(t, r.Annotations("same"), 16)
}

// ---------------------------------------------------------------------------
// Targets
// ---------------------------------------------------------------------------

func TestTarget_String(t *testing.T) {
	ref, _ := fieldsx.ByNameFor[userT]("Name")
	m, _ := reflect.TypeFor[userT]().MethodByName("Save")
	requireEqual(t, "type registry.userT", typeTarget[userT]().String())
	requireEqual(t, "field registry.userT.Name", FieldTarget(ref).String())
	requireEqual(t, "method registry.userT.Save", MethodTarget(reflect.TypeFor[userT](), m).String())
}

func TestTarget_KeysOfSameTargetAreEqual(t *testing.T) {
	ref1, _ := fieldsx.ByNameFor[userT]("Name")
	ref2, _ := fieldsx.ByIndex(reflect.TypeFor[userT](), 1)
	requireEqual(t, FieldKey(ref1), FieldKey(ref2))
	requireEqual(t, FieldTarget(ref1).Key, FieldKey(ref2))

	m, _ := reflect.TypeFor[userT]().MethodByName("Save")
	requireEqual(t, MethodTarget(reflect.TypeFor[userT](), m).Key, MethodKey(reflect.TypeFor[userT](), "Save"))
	requireEqual(t, typeTarget[userT]().Key, TypeKey(reflect.TypeFor[userT]()))

	// different kinds never share a key
	if TypeKey(reflect.TypeFor[userT]()) == MethodKey(reflect.TypeFor[userT](), "") {
		t.Fatal("a type key equals a method key")
	}
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// requireLen asserts coll has length n.
func requireLen[T any](t *testing.T, coll []T, n int) {
	t.Helper()
	if len(coll) != n {
		t.Fatalf("expected length %d, got %d (%v)", n, len(coll), coll)
	}
}

// requireEqual asserts got == want.
func requireEqual[T comparable](t *testing.T, want, got T) {
	t.Helper()
	if got != want {
		t.Fatalf("expected %v, got %v", want, got)
	}
}
