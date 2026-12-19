package annotate_test

import (
	"errors"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/cardinalby/go-annotate"
	"github.com/cardinalby/go-annotate/internal/registry"
)

// Tests of the rules of adding. They add to a fresh private registry (see addType), with the same
// code that the public functions use for the global registry.

// ---------------------------------------------------------------------------
// Basic storage & retrieval round-trip
// ---------------------------------------------------------------------------

func TestType_StoresAndReturnsAnnotations(t *testing.T) {
	r := registry.New()
	addType[User](r, DbAnnotation{Table: "users"}, HttpAnnotation{Path: "/users"})

	all := allOfType[User](r)
	requireLen(t, all, 2)
	// insertion order is preserved
	requireEqual(t, DbAnnotation{Table: "users"}, all[0].(DbAnnotation))
	requireEqual(t, HttpAnnotation{Path: "/users"}, all[1].(HttpAnnotation))
}

func TestType_DifferentTargetsAreIsolated(t *testing.T) {
	r := registry.New()
	addType[User](r, DbAnnotation{Table: "users"})
	addType[Order](r, DbAnnotation{Table: "orders"})

	requireLen(t, allOfType[User](r), 1)
	requireLen(t, allOfType[Order](r), 1)
	requireEqual(t, "users", allOfType[User](r)[0].(DbAnnotation).Table)
	requireEqual(t, "orders", allOfType[Order](r)[0].(DbAnnotation).Table)
}

// ---------------------------------------------------------------------------
// Several adds to one target
// ---------------------------------------------------------------------------

func TestType_SecondAddAppends(t *testing.T) {
	r := registry.New()
	addType[User](r, DbAnnotation{Table: "users"})
	addType[User](r, HttpAnnotation{Path: "/users"}, RoleAnnotation{Role: "a"})
	addType[User](r, RoleAnnotation{Role: "b"})

	all := allOfType[User](r)
	requireLen(t, all, 4)
	requireEqual(t, DbAnnotation{Table: "users"}, all[0].(DbAnnotation))
	requireEqual(t, HttpAnnotation{Path: "/users"}, all[1].(HttpAnnotation))
	requireEqual(t, "a", all[2].(RoleAnnotation).Role)
	requireEqual(t, "b", all[3].(RoleAnnotation).Role)
}

func TestNonRepeatable_PanicsAcrossCalls(t *testing.T) {
	r := registry.New()
	addType[User](r, DbAnnotation{Table: "users"})
	requirePanicsContaining(t,
		"annotation annotate_test.DbAnnotation cannot be added to type annotate_test.User more than once: it is not Repeatable",
		func() { addType[User](r, HttpAnnotation{Path: "/users"}, DbAnnotation{Table: "again"}) })
	// the call that panicked stored nothing, also not its valid HttpAnnotation
	requireLen(t, allOfType[User](r), 1)
}

// hookByValueAnnotation is accepted by its add hook only if OK is true.
type hookByValueAnnotation struct {
	annotate.TypeAnnotation
	OK bool
}

func (a hookByValueAnnotation) OnAddToType(reflect.Type) error {
	if !a.OK {
		return errors.New("rejected by the hook")
	}
	return nil
}

func TestNonRepeatable_RepeatedIsReportedBeforeHookError(t *testing.T) {
	r := registry.New()
	addType[Order](r, hookByValueAnnotation{OK: true})
	requirePanicsContaining(t, "more than once", func() {
		addType[Order](r, hookByValueAnnotation{OK: false})
	})
}

func TestAdd_SameTargetFromManyGoroutines(t *testing.T) {
	r := registry.New()
	// a non-Repeatable annotation: exactly one add wins, the others panic
	var wins, panics int
	var mu sync.Mutex
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() {
				mu.Lock()
				defer mu.Unlock()
				if recover() != nil {
					panics++
				} else {
					wins++
				}
			}()
			addType[User](r, DbAnnotation{})
		}()
	}
	wg.Wait()
	requireEqual(t, 1, wins)
	requireEqual(t, 15, panics)
	requireLen(t, allOfType[User](r), 1)

	// a Repeatable annotation: every add is kept
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			addType[Order](r, RoleAnnotation{})
		}()
	}
	wg.Wait()
	requireLen(t, ofType[Order, RoleAnnotation](r), 16)
}

// ---------------------------------------------------------------------------
// Empty / missing lookups
// ---------------------------------------------------------------------------

func TestQueries_OnEmptyRegistry(t *testing.T) {
	r := registry.New()
	requireLen(t, allOfType[User](r), 0)
	requireLen(t, ofType[User, DbAnnotation](r), 0)
}

func TestGetForType_NoMatchReturnsNil(t *testing.T) {
	r := registry.New()
	addType[User](r, DbAnnotation{Table: "users"})
	requireLen(t, ofType[User, HttpAnnotation](r), 0)
}

// ---------------------------------------------------------------------------
// GetForType by concrete struct type
// ---------------------------------------------------------------------------

func TestGetForType_ByConcreteStructT(t *testing.T) {
	r := registry.New()
	addType[User](r,
		DbAnnotation{Table: "users"},
		HttpAnnotation{Path: "/users"},
		StrValidatorAnnotation{MaxLength: 36},
	)

	db := ofType[User, DbAnnotation](r)
	requireLen(t, db, 1)
	requireEqual(t, "users", db[0].Table)

	str := ofType[User, StrValidatorAnnotation](r)
	requireLen(t, str, 1)
	requireEqual(t, 36, str[0].MaxLength)
}

// ---------------------------------------------------------------------------
// GetForType by interface type (struct annotation requested via interface)
// ---------------------------------------------------------------------------

func TestGetForType_ByInterfaceType_MatchesAllImplementers(t *testing.T) {
	r := registry.New()
	addType[User](r,
		DbAnnotation{Table: "users"}, // not a Validator
		StrValidatorAnnotation{MaxLength: 36},
		IntValidatorAnnotation{Max: 100},
	)

	validators := ofType[User, Validator](r)
	requireLen(t, validators, 2)
	// both validators are returned as the interface type, in insertion order
	if _, ok := validators[0].(StrValidatorAnnotation); !ok {
		t.Fatalf("expected StrValidatorAnnotation, got %T", validators[0])
	}
	if _, ok := validators[1].(IntValidatorAnnotation); !ok {
		t.Fatalf("expected IntValidatorAnnotation, got %T", validators[1])
	}
	// the interface is actually usable
	if err := validators[0].Validate("x"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestGetForType_ByInterfaceType_NoImplementers(t *testing.T) {
	r := registry.New()
	addType[User](r, DbAnnotation{Table: "users"})
	requireLen(t, ofType[User, Validator](r), 0)
}

// ---------------------------------------------------------------------------
// Pointer vs value receiver subtlety for interface matching
// ---------------------------------------------------------------------------

func TestGetForType_PointerReceiverInterface(t *testing.T) {
	t.Run("registered by value -> not matched by interface", func(t *testing.T) {
		r := registry.New()
		// value does NOT implement Validator (pointer receiver method)
		addType[User](r, PtrValidatorAnnotation{Min: 1})
		requireLen(t, ofType[User, Validator](r), 0)
		// but it is retrievable by its concrete value type
		requireLen(t, ofType[User, PtrValidatorAnnotation](r), 1)
	})

	t.Run("registered as pointer -> panics", func(t *testing.T) {
		r := registry.New()
		requirePanicsContaining(t, "is a pointer", func() {
			addType[User](r, &PtrValidatorAnnotation{Min: 1})
		})
		requireLen(t, allOfType[User](r), 0)
	})
}

// ---------------------------------------------------------------------------
// Repeatable vs non-repeatable
// ---------------------------------------------------------------------------

func TestRepeatable_AllowsMultiple(t *testing.T) {
	r := registry.New()
	addType[User](r, RoleAnnotation{Role: "admin"}, RoleAnnotation{Role: "auditor"})

	roles := ofType[User, RoleAnnotation](r)
	requireLen(t, roles, 2)
	requireEqual(t, "admin", roles[0].Role)
	requireEqual(t, "auditor", roles[1].Role)
}

func TestNonRepeatable_PanicsWithinSingleCall(t *testing.T) {
	r := registry.New()
	requirePanicsContaining(t, "cannot be added to type annotate_test.User more than once", func() {
		addType[User](r, DbAnnotation{Table: "a"}, DbAnnotation{Table: "b"})
	})
	requireLen(t, allOfType[User](r), 0)
}

func TestNonRepeatable_SameTypeOnDifferentTargetsIsFine(t *testing.T) {
	r := registry.New()
	requireNotPanics(t, func() {
		addType[User](r, DbAnnotation{Table: "users"})
		addType[Order](r, DbAnnotation{Table: "orders"})
	})
}

// ---------------------------------------------------------------------------
// Ignore
// ---------------------------------------------------------------------------

func TestIgnore_NotStored(t *testing.T) {
	r := registry.New()
	addType[User](r, IgnoredAnnotation{Note: "x"}, DbAnnotation{Table: "users"})

	all := allOfType[User](r)
	requireLen(t, all, 1)
	requireEqual(t, DbAnnotation{Table: "users"}, all[0].(DbAnnotation))
	requireLen(t, ofType[User, IgnoredAnnotation](r), 0)
}

func TestIgnore_DoesNotCountForRepeatable(t *testing.T) {
	r := registry.New()
	// IgnoredAnnotation is not Repeatable, but it is never stored, so it never conflicts
	addType[User](r, IgnoredAnnotation{Note: "x"}, IgnoredAnnotation{Note: "y"})
	requireLen(t, allOfType[User](r), 0)
	addType[User](r, IgnoredAnnotation{Note: "z"}, DbAnnotation{Table: "users"})
	requireLen(t, allOfType[User](r), 1)
}

// ---------------------------------------------------------------------------
// OnAddToType restrictions — concrete struct, interface, and mixed
// ---------------------------------------------------------------------------

func TestRestrictToTypes_ConcreteStruct(t *testing.T) {
	t.Run("allowed on the restricted type", func(t *testing.T) {
		r := registry.New()
		requireNotPanics(t, func() { addType[User](r, UserOnlyAnnotation{}) })
		requireLen(t, ofType[User, UserOnlyAnnotation](r), 1)
	})

	t.Run("rejected on another type", func(t *testing.T) {
		r := registry.New()
		requirePanicsContaining(t, "cannot be added to type", func() {
			addType[Order](r, UserOnlyAnnotation{})
		})
	})
}

func TestRestrictToTypes_Interface(t *testing.T) {
	t.Run("allowed on implementers", func(t *testing.T) {
		r := registry.New()
		requireNotPanics(t, func() {
			addType[User](r, EntityOnlyAnnotation{})
			addType[Order](r, EntityOnlyAnnotation{})
		})
	})

	t.Run("rejected on non-implementers", func(t *testing.T) {
		r := registry.New()
		requirePanicsContaining(t, "cannot be added to type", func() {
			addType[Product](r, EntityOnlyAnnotation{})
		})
		requirePanicsContaining(t, "cannot be added to type", func() {
			addType[Guest](r, EntityOnlyAnnotation{})
		})
	})
}

func TestRestrictToTypes_MixedStructAndInterface(t *testing.T) {
	cases := []struct {
		name    string
		apply   func(r *registry.Registry)
		allowed bool
	}{
		{"concrete match (Product)", func(r *registry.Registry) { addType[Product](r, MixedRestrictAnnotation{}) }, true},
		{"interface match (User)", func(r *registry.Registry) { addType[User](r, MixedRestrictAnnotation{}) }, true},
		{"interface match (Order)", func(r *registry.Registry) { addType[Order](r, MixedRestrictAnnotation{}) }, true},
		{"no match (Guest)", func(r *registry.Registry) { addType[Guest](r, MixedRestrictAnnotation{}) }, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := registry.New()
			if tc.allowed {
				requireNotPanics(t, func() { tc.apply(r) })
			} else {
				requirePanicsContaining(t, "cannot be added to type", func() { tc.apply(r) })
			}
		})
	}
}

// ---------------------------------------------------------------------------
// Nil annotation
// ---------------------------------------------------------------------------

func TestType_NilAnnotationPanics(t *testing.T) {
	r := registry.New()
	requirePanicsContaining(t, "nil annotation cannot be added", func() {
		addType[User](r, nil)
	})
}

// ---------------------------------------------------------------------------
// Returned slices are clones (mutating them must not corrupt the registry)
// ---------------------------------------------------------------------------

func TestGetAllForType_ReturnsClone(t *testing.T) {
	r := registry.New()
	addType[User](r, DbAnnotation{Table: "users"})

	all := allOfType[User](r)
	all[0] = HttpAnnotation{Path: "/hacked"}

	requireEqual(t, DbAnnotation{Table: "users"}, allOfType[User](r)[0].(DbAnnotation))
}

// ---------------------------------------------------------------------------
// Conditional is checked for each instance
// ---------------------------------------------------------------------------

func TestConditional_CheckedForEachAnnotation(t *testing.T) {
	r := registry.New()
	addType[User](r, OnlyEvenAnnotation{N: 1}, OnlyEvenAnnotation{N: 2}, OnlyEvenAnnotation{N: 3})
	addType[Order](r, OnlyEvenAnnotation{N: 4})

	got := ofType[User, OnlyEvenAnnotation](r)
	requireLen(t, got, 1)
	requireEqual(t, 2, got[0].N)
	requireLen(t, ofType[Order, OnlyEvenAnnotation](r), 1)
}

// ---------------------------------------------------------------------------
// Hooks may read the registry
// ---------------------------------------------------------------------------

// registryReadingAnnotation reads the registry from AnnotationEnabled and from its add hook,
// like an annotation that requires another annotation to be present.
type registryReadingAnnotation struct {
	annotate.Annotation
	r *registry.Registry
}

func (a registryReadingAnnotation) AnnotationEnabled() bool {
	_ = allOfType[User](a.r)
	return true
}

func (a registryReadingAnnotation) OnAddToType(reflect.Type) error {
	_ = allOfType[User](a.r)
	if len(ofType[User, DbAnnotation](a.r)) == 0 {
		return errors.New("User must have a DbAnnotation")
	}
	return nil
}

func TestAdd_HooksMayReadRegistry(t *testing.T) {
	r := registry.New()
	addType[User](r, DbAnnotation{Table: "users"})

	done := make(chan struct{})
	go func() {
		defer close(done)
		addType[Order](r, registryReadingAnnotation{r: r})
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("add deadlocked: a hook that reads the registry never returned")
	}
	requireLen(t, allOfType[Order](r), 1)
}
