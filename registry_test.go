package annotate

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// Basic storage & retrieval round-trip
// ---------------------------------------------------------------------------

func TestType_StoresAndReturnsAnnotations(t *testing.T) {
	r := NewRegistry()
	Type[User](r, DbAnnotation{Table: "users"}, HttpAnnotation{Path: "/users"})

	all := GetAllForType[User](r)
	require.Len(t, all, 2)
	// insertion order is preserved
	require.Equal(t, DbAnnotation{Table: "users"}, all[0])
	require.Equal(t, HttpAnnotation{Path: "/users"}, all[1])
}

func TestType_AccumulatesAcrossCalls(t *testing.T) {
	r := NewRegistry()
	Type[User](r, DbAnnotation{Table: "users"})
	Type[User](r, HttpAnnotation{Path: "/users"})

	require.Len(t, GetAllForType[User](r), 2)
}

func TestType_DifferentTargetsAreIsolated(t *testing.T) {
	r := NewRegistry()
	Type[User](r, DbAnnotation{Table: "users"})
	Type[Order](r, DbAnnotation{Table: "orders"})

	require.Len(t, GetAllForType[User](r), 1)
	require.Len(t, GetAllForType[Order](r), 1)
	require.Equal(t, DbAnnotation{Table: "users"}, GetAllForType[User](r)[0])
	require.Equal(t, DbAnnotation{Table: "orders"}, GetAllForType[Order](r)[0])
}

// ---------------------------------------------------------------------------
// Empty / missing lookups
// ---------------------------------------------------------------------------

func TestQueries_OnEmptyRegistry(t *testing.T) {
	r := NewRegistry()
	require.Nil(t, GetAllForType[User](r))
	require.Nil(t, GetForType[User, DbAnnotation](r))
	require.Nil(t, FindTypesWith[DbAnnotation](r))
}

func TestGetForType_NoMatchReturnsNil(t *testing.T) {
	r := NewRegistry()
	Type[User](r, DbAnnotation{Table: "users"})
	require.Nil(t, GetForType[User, HttpAnnotation](r))
}

// ---------------------------------------------------------------------------
// GetForType by concrete struct type
// ---------------------------------------------------------------------------

func TestGetForType_ByConcreteStructType(t *testing.T) {
	r := NewRegistry()
	Type[User](r,
		DbAnnotation{Table: "users"},
		HttpAnnotation{Path: "/users"},
		StrValidatorAnnotation{MaxLength: 36},
	)

	db := GetForType[User, DbAnnotation](r)
	require.Len(t, db, 1)
	require.Equal(t, "users", db[0].Table)

	str := GetForType[User, StrValidatorAnnotation](r)
	require.Len(t, str, 1)
	require.Equal(t, 36, str[0].MaxLength)
}

// ---------------------------------------------------------------------------
// GetForType by interface type (struct annotation requested via interface)
// ---------------------------------------------------------------------------

func TestGetForType_ByInterfaceType_MatchesAllImplementers(t *testing.T) {
	r := NewRegistry()
	Type[User](r,
		DbAnnotation{Table: "users"}, // not a Validator
		StrValidatorAnnotation{MaxLength: 36},
		IntValidatorAnnotation{Max: 100},
	)

	validators := GetForType[User, Validator](r)
	require.Len(t, validators, 2)

	// both validators are returned as the interface type, in insertion order
	require.IsType(t, StrValidatorAnnotation{}, validators[0])
	require.IsType(t, IntValidatorAnnotation{}, validators[1])
	// the interface is actually usable
	require.NoError(t, validators[0].Validate("x"))
}

func TestGetForType_ByInterfaceType_NoImplementers(t *testing.T) {
	r := NewRegistry()
	Type[User](r, DbAnnotation{Table: "users"})
	require.Nil(t, GetForType[User, Validator](r))
}

// ---------------------------------------------------------------------------
// Pointer vs value receiver subtlety for interface matching
// ---------------------------------------------------------------------------

func TestGetForType_PointerReceiverInterface(t *testing.T) {
	t.Run("registered by value -> not matched by interface", func(t *testing.T) {
		r := NewRegistry()
		// value does NOT implement Validator (pointer receiver method)
		Type[User](r, PtrValidatorAnnotation{Min: 1})
		require.Nil(t, GetForType[User, Validator](r))
		// but it is retrievable by its concrete value type
		require.Len(t, GetForType[User, PtrValidatorAnnotation](r), 1)
	})

	t.Run("registered as pointer -> matched by interface", func(t *testing.T) {
		r := NewRegistry()
		Type[User](r, &PtrValidatorAnnotation{Min: 1})
		validators := GetForType[User, Validator](r)
		require.Len(t, validators, 1)
		require.Len(t, GetForType[User, *PtrValidatorAnnotation](r), 1)
	})
}

// ---------------------------------------------------------------------------
// Repeatable vs non-repeatable
// ---------------------------------------------------------------------------

func TestRepeatable_AllowsMultiple(t *testing.T) {
	r := NewRegistry()
	Type[User](r, RoleAnnotation{Role: "admin"}, RoleAnnotation{Role: "auditor"})

	roles := GetForType[User, RoleAnnotation](r)
	require.Len(t, roles, 2)
	require.Equal(t, "admin", roles[0].Role)
	require.Equal(t, "auditor", roles[1].Role)
}

func TestNonRepeatable_PanicsWithinSingleCall(t *testing.T) {
	r := NewRegistry()
	requirePanicsContaining(t, "cannot be applied multiple times", func() {
		Type[User](r, DbAnnotation{Table: "a"}, DbAnnotation{Table: "b"})
	})
}

func TestNonRepeatable_PanicsAcrossCalls(t *testing.T) {
	r := NewRegistry()
	Type[User](r, DbAnnotation{Table: "a"})
	requirePanicsContaining(t, "cannot be applied multiple times", func() {
		Type[User](r, DbAnnotation{Table: "b"})
	})
}

func TestNonRepeatable_SameTypeOnDifferentTargetsIsFine(t *testing.T) {
	r := NewRegistry()
	require.NotPanics(t, func() {
		Type[User](r, DbAnnotation{Table: "users"})
		Type[Order](r, DbAnnotation{Table: "orders"})
	})
}

// ---------------------------------------------------------------------------
// Ignore
// ---------------------------------------------------------------------------

func TestIgnore_NotStored(t *testing.T) {
	r := NewRegistry()
	Type[User](r, IgnoredAnnotation{Note: "x"}, DbAnnotation{Table: "users"})

	all := GetAllForType[User](r)
	require.Len(t, all, 1)
	require.Equal(t, DbAnnotation{Table: "users"}, all[0])
	require.Nil(t, GetForType[User, IgnoredAnnotation](r))
}

// ---------------------------------------------------------------------------
// RestrictToTargets
// ---------------------------------------------------------------------------

func TestRestrictToTargets_FieldOnlyRejectedOnType(t *testing.T) {
	r := NewRegistry()
	requirePanicsContaining(t, "cannot be applied to types", func() {
		Type[User](r, FieldOnlyAnnotation{})
	})
}

func TestRestrictToTargets_TypeOnlyAllowedOnType(t *testing.T) {
	r := NewRegistry()
	require.NotPanics(t, func() {
		Type[User](r, TypeOnlyAnnotation{})
	})
	require.Len(t, GetForType[User, TypeOnlyAnnotation](r), 1)
}

// ---------------------------------------------------------------------------
// RestrictToTypes — concrete struct, interface, and mixed
// ---------------------------------------------------------------------------

func TestRestrictToTypes_ConcreteStruct(t *testing.T) {
	t.Run("allowed on the restricted type", func(t *testing.T) {
		r := NewRegistry()
		require.NotPanics(t, func() { Type[User](r, UserOnlyAnnotation{}) })
		require.Len(t, GetForType[User, UserOnlyAnnotation](r), 1)
	})

	t.Run("rejected on another type", func(t *testing.T) {
		r := NewRegistry()
		requirePanicsContaining(t, "cannot be applied to target type", func() {
			Type[Order](r, UserOnlyAnnotation{})
		})
	})
}

func TestRestrictToTypes_Interface(t *testing.T) {
	t.Run("allowed on implementers", func(t *testing.T) {
		r := NewRegistry()
		require.NotPanics(t, func() {
			Type[User](r, EntityOnlyAnnotation{})
			Type[Order](r, EntityOnlyAnnotation{})
		})
	})

	t.Run("rejected on non-implementers", func(t *testing.T) {
		r := NewRegistry()
		requirePanicsContaining(t, "cannot be applied to target type", func() {
			Type[Product](r, EntityOnlyAnnotation{})
		})
		requirePanicsContaining(t, "cannot be applied to target type", func() {
			Type[Guest](r, EntityOnlyAnnotation{})
		})
	})
}

func TestRestrictToTypes_MixedStructAndInterface(t *testing.T) {
	cases := []struct {
		name    string
		apply   func(r *Registry)
		allowed bool
	}{
		{"concrete match (Product)", func(r *Registry) { Type[Product](r, MixedRestrictAnnotation{}) }, true},
		{"interface match (User)", func(r *Registry) { Type[User](r, MixedRestrictAnnotation{}) }, true},
		{"interface match (Order)", func(r *Registry) { Type[Order](r, MixedRestrictAnnotation{}) }, true},
		{"no match (Guest)", func(r *Registry) { Type[Guest](r, MixedRestrictAnnotation{}) }, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := NewRegistry()
			if tc.allowed {
				require.NotPanics(t, func() { tc.apply(r) })
			} else {
				requirePanicsContaining(t, "cannot be applied to target type", func() { tc.apply(r) })
			}
		})
	}
}

// ---------------------------------------------------------------------------
// FindTypesWith — by concrete type and by interface, across many targets
// ---------------------------------------------------------------------------

func TestFindTypesWith_ByConcreteType(t *testing.T) {
	r := NewRegistry()
	Type[User](r, DbAnnotation{Table: "users"})
	Type[Order](r, DbAnnotation{Table: "orders"})
	Type[Product](r, DbAnnotation{Table: "products"})
	Type[User](r, HttpAnnotation{Path: "/users"}) // unrelated

	found := FindTypesWith[DbAnnotation](r)
	require.Len(t, found, 3)
	require.Equal(t, "users", found[reflect.TypeFor[User]()][0].Table)
	require.Equal(t, "orders", found[reflect.TypeFor[Order]()][0].Table)
	require.Equal(t, "products", found[reflect.TypeFor[Product]()][0].Table)
}

func TestFindTypesWith_ByInterface(t *testing.T) {
	r := NewRegistry()
	Type[User](r, StrValidatorAnnotation{MaxLength: 10})
	Type[Order](r, IntValidatorAnnotation{Max: 5})
	Type[Product](r, DbAnnotation{Table: "products"}) // not a Validator

	found := FindTypesWith[Validator](r)
	require.Len(t, found, 2)
	require.Contains(t, found, reflect.TypeFor[User]())
	require.Contains(t, found, reflect.TypeFor[Order]())
	require.NotContains(t, found, reflect.TypeFor[Product]())
}

func TestFindTypesWith_NoneReturnsNil(t *testing.T) {
	r := NewRegistry()
	Type[User](r, DbAnnotation{Table: "users"})
	require.Nil(t, FindTypesWith[HttpAnnotation](r))
}

// ---------------------------------------------------------------------------
// Nil annotation
// ---------------------------------------------------------------------------

func TestType_NilAnnotationPanics(t *testing.T) {
	r := NewRegistry()
	requirePanicsContaining(t, "nil annotation cannot be applied", func() {
		Type[User](r, nil)
	})
	requirePanicsContaining(t, "nil annotation cannot be applied", func() {
		Type[User](r, DbAnnotation{Table: "users"}, nil)
	})
}

// ---------------------------------------------------------------------------
// Returned slices are clones (mutating them must not corrupt the registry)
// ---------------------------------------------------------------------------

func TestGetAllForType_ReturnsClone(t *testing.T) {
	r := NewRegistry()
	Type[User](r, DbAnnotation{Table: "users"})

	all := GetAllForType[User](r)
	all[0] = HttpAnnotation{Path: "/hacked"}

	require.Equal(t, DbAnnotation{Table: "users"}, GetAllForType[User](r)[0])
}

// ---------------------------------------------------------------------------
// Config memoization
// ---------------------------------------------------------------------------

func TestConfig_MemoizedPerType(t *testing.T) {
	configCallCount = 0
	r := NewRegistry()
	// same annotation type applied to several targets -> config computed once
	Type[User](r, CountingAnnotation{Tag: "a"})
	Type[Order](r, CountingAnnotation{Tag: "b"})
	Type[Product](r, CountingAnnotation{Tag: "c"})

	require.Equal(t, 1, configCallCount)
}

// ---------------------------------------------------------------------------
// Global-registry variants
// ---------------------------------------------------------------------------

func TestGlobalRegistry(t *testing.T) {
	// Uses unique types so it cannot collide with other tests touching the
	// package-global registry.
	type GlobalUser struct{ ID string }
	type GlobalOrder struct{ ID string }

	TypeG[GlobalUser](
		DbAnnotation{Table: "g_users"},
		StrValidatorAnnotation{MaxLength: 8},
	)
	TypeG[GlobalOrder](DbAnnotation{Table: "g_orders"})

	require.Len(t, GetAllForTypeG[GlobalUser](), 2)

	db := GetForTypeG[GlobalUser, DbAnnotation]()
	require.Len(t, db, 1)
	require.Equal(t, "g_users", db[0].Table)

	validators := GetForTypeG[GlobalUser, Validator]()
	require.Len(t, validators, 1)

	found := FindTypesWithG[DbAnnotation]()
	require.Contains(t, found, reflect.TypeFor[GlobalUser]())
	require.Contains(t, found, reflect.TypeFor[GlobalOrder]())
}
