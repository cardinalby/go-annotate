package annotate

import (
	"reflect"
	"testing"
)

// ---------------------------------------------------------------------------
// Internal helpers: exercise the registry through the same target/add/get paths
// the public handles use, but against a fresh registry for per-test isolation.
// ---------------------------------------------------------------------------

func addType[T any](r *registry, anns ...Annotation) {
	r.add(typeHandle{t: reflect.TypeFor[T]()}.target(), anns...)
}

func allOfType[T any](r *registry) []Annotation {
	return r.getAll(reflect.TypeFor[T]())
}

func ofType[T any, A Annotation](r *registry) []A {
	coll := r.getByType(reflect.TypeFor[T](), reflect.TypeFor[A]())
	res := make([]A, len(coll))
	for i, a := range coll {
		res[i] = a.(A)
	}
	return res
}

// ---------------------------------------------------------------------------
// Basic storage & retrieval round-trip
// ---------------------------------------------------------------------------

func TestType_StoresAndReturnsAnnotations(t *testing.T) {
	r := newRegistry()
	addType[User](r, DbAnnotation{Table: "users"}, HttpAnnotation{Path: "/users"})

	all := allOfType[User](r)
	requireLen(t, all, 2)
	// insertion order is preserved
	requireEqual(t, DbAnnotation{Table: "users"}, all[0].(DbAnnotation))
	requireEqual(t, HttpAnnotation{Path: "/users"}, all[1].(HttpAnnotation))
}

func TestType_DifferentTargetsAreIsolated(t *testing.T) {
	r := newRegistry()
	addType[User](r, DbAnnotation{Table: "users"})
	addType[Order](r, DbAnnotation{Table: "orders"})

	requireLen(t, allOfType[User](r), 1)
	requireLen(t, allOfType[Order](r), 1)
	requireEqual(t, "users", allOfType[User](r)[0].(DbAnnotation).Table)
	requireEqual(t, "orders", allOfType[Order](r)[0].(DbAnnotation).Table)
}

// ---------------------------------------------------------------------------
// Single Add per target
// ---------------------------------------------------------------------------

func TestType_SecondAddPanics(t *testing.T) {
	r := newRegistry()
	addType[User](r, DbAnnotation{Table: "users"})
	requirePanicsContaining(t, "already added to type", func() {
		addType[User](r, HttpAnnotation{Path: "/users"})
	})
}

// ---------------------------------------------------------------------------
// Empty / missing lookups
// ---------------------------------------------------------------------------

func TestQueries_OnEmptyRegistry(t *testing.T) {
	r := newRegistry()
	requireLen(t, allOfType[User](r), 0)
	requireLen(t, ofType[User, DbAnnotation](r), 0)
}

func TestGetForType_NoMatchReturnsNil(t *testing.T) {
	r := newRegistry()
	addType[User](r, DbAnnotation{Table: "users"})
	requireLen(t, ofType[User, HttpAnnotation](r), 0)
}

// ---------------------------------------------------------------------------
// GetForType by concrete struct type
// ---------------------------------------------------------------------------

func TestGetForType_ByConcreteStructT(t *testing.T) {
	r := newRegistry()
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
	r := newRegistry()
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
	r := newRegistry()
	addType[User](r, DbAnnotation{Table: "users"})
	requireLen(t, ofType[User, Validator](r), 0)
}

// ---------------------------------------------------------------------------
// Pointer vs value receiver subtlety for interface matching
// ---------------------------------------------------------------------------

func TestGetForType_PointerReceiverInterface(t *testing.T) {
	t.Run("registered by value -> not matched by interface", func(t *testing.T) {
		r := newRegistry()
		// value does NOT implement Validator (pointer receiver method)
		addType[User](r, PtrValidatorAnnotation{Min: 1})
		requireLen(t, ofType[User, Validator](r), 0)
		// but it is retrievable by its concrete value type
		requireLen(t, ofType[User, PtrValidatorAnnotation](r), 1)
	})

	t.Run("registered as pointer -> matched by interface", func(t *testing.T) {
		r := newRegistry()
		addType[User](r, &PtrValidatorAnnotation{Min: 1})
		requireLen(t, ofType[User, Validator](r), 1)
		requireLen(t, ofType[User, *PtrValidatorAnnotation](r), 1)
	})
}

// ---------------------------------------------------------------------------
// Repeatable vs non-repeatable
// ---------------------------------------------------------------------------

func TestRepeatable_AllowsMultiple(t *testing.T) {
	r := newRegistry()
	addType[User](r, RoleAnnotation{Role: "admin"}, RoleAnnotation{Role: "auditor"})

	roles := ofType[User, RoleAnnotation](r)
	requireLen(t, roles, 2)
	requireEqual(t, "admin", roles[0].Role)
	requireEqual(t, "auditor", roles[1].Role)
}

func TestNonRepeatable_PanicsWithinSingleCall(t *testing.T) {
	r := newRegistry()
	requirePanicsContaining(t, "cannot be applied multiple times", func() {
		addType[User](r, DbAnnotation{Table: "a"}, DbAnnotation{Table: "b"})
	})
}

func TestNonRepeatable_SameTypeOnDifferentTargetsIsFine(t *testing.T) {
	r := newRegistry()
	requireNotPanics(t, func() {
		addType[User](r, DbAnnotation{Table: "users"})
		addType[Order](r, DbAnnotation{Table: "orders"})
	})
}

// ---------------------------------------------------------------------------
// Ignore
// ---------------------------------------------------------------------------

func TestIgnore_NotStored(t *testing.T) {
	r := newRegistry()
	addType[User](r, IgnoredAnnotation{Note: "x"}, DbAnnotation{Table: "users"})

	all := allOfType[User](r)
	requireLen(t, all, 1)
	requireEqual(t, DbAnnotation{Table: "users"}, all[0].(DbAnnotation))
	requireLen(t, ofType[User, IgnoredAnnotation](r), 0)
}

// ---------------------------------------------------------------------------
// RestrictToTargets
// ---------------------------------------------------------------------------

func TestRestrictToTargets_FieldOnlyRejectedOnType(t *testing.T) {
	r := newRegistry()
	requirePanicsContaining(t, "cannot be applied to types", func() {
		addType[User](r, FieldOnlyAnnotation{})
	})
}

func TestRestrictToTargets_TypeOnlyAllowedOnType(t *testing.T) {
	r := newRegistry()
	requireNotPanics(t, func() {
		addType[User](r, TypeOnlyAnnotation{})
	})
	requireLen(t, ofType[User, TypeOnlyAnnotation](r), 1)
}

// ---------------------------------------------------------------------------
// RestrictToTypes — concrete struct, interface, and mixed
// ---------------------------------------------------------------------------

func TestRestrictToTypes_ConcreteStruct(t *testing.T) {
	t.Run("allowed on the restricted type", func(t *testing.T) {
		r := newRegistry()
		requireNotPanics(t, func() { addType[User](r, UserOnlyAnnotation{}) })
		requireLen(t, ofType[User, UserOnlyAnnotation](r), 1)
	})

	t.Run("rejected on another type", func(t *testing.T) {
		r := newRegistry()
		requirePanicsContaining(t, "cannot be applied to type", func() {
			addType[Order](r, UserOnlyAnnotation{})
		})
	})
}

func TestRestrictToTypes_Interface(t *testing.T) {
	t.Run("allowed on implementers", func(t *testing.T) {
		r := newRegistry()
		requireNotPanics(t, func() {
			addType[User](r, EntityOnlyAnnotation{})
			addType[Order](r, EntityOnlyAnnotation{})
		})
	})

	t.Run("rejected on non-implementers", func(t *testing.T) {
		r := newRegistry()
		requirePanicsContaining(t, "cannot be applied to type", func() {
			addType[Product](r, EntityOnlyAnnotation{})
		})
		requirePanicsContaining(t, "cannot be applied to type", func() {
			addType[Guest](r, EntityOnlyAnnotation{})
		})
	})
}

func TestRestrictToTypes_MixedStructAndInterface(t *testing.T) {
	cases := []struct {
		name    string
		apply   func(r *registry)
		allowed bool
	}{
		{"concrete match (Product)", func(r *registry) { addType[Product](r, MixedRestrictAnnotation{}) }, true},
		{"interface match (User)", func(r *registry) { addType[User](r, MixedRestrictAnnotation{}) }, true},
		{"interface match (Order)", func(r *registry) { addType[Order](r, MixedRestrictAnnotation{}) }, true},
		{"no match (Guest)", func(r *registry) { addType[Guest](r, MixedRestrictAnnotation{}) }, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRegistry()
			if tc.allowed {
				requireNotPanics(t, func() { tc.apply(r) })
			} else {
				requirePanicsContaining(t, "cannot be applied to type", func() { tc.apply(r) })
			}
		})
	}
}

// ---------------------------------------------------------------------------
// Nil annotation
// ---------------------------------------------------------------------------

func TestType_NilAnnotationPanics(t *testing.T) {
	r := newRegistry()
	requirePanicsContaining(t, "nil annotation cannot be applied", func() {
		addType[User](r, nil)
	})
}

// ---------------------------------------------------------------------------
// Returned slices are clones (mutating them must not corrupt the registry)
// ---------------------------------------------------------------------------

func TestGetAllForType_ReturnsClone(t *testing.T) {
	r := newRegistry()
	addType[User](r, DbAnnotation{Table: "users"})

	all := allOfType[User](r)
	all[0] = HttpAnnotation{Path: "/hacked"}

	requireEqual(t, DbAnnotation{Table: "users"}, allOfType[User](r)[0].(DbAnnotation))
}

// ---------------------------------------------------------------------------
// Config memoization
// ---------------------------------------------------------------------------

func TestConfig_MemoizedPerType(t *testing.T) {
	configCallCount = 0
	r := newRegistry()
	// same annotation type applied to several targets -> config computed once
	addType[User](r, CountingAnnotation{Tag: "a"})
	addType[Order](r, CountingAnnotation{Tag: "b"})
	addType[Product](r, CountingAnnotation{Tag: "c"})

	requireEqual(t, 1, configCallCount)
}
