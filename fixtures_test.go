package annotate

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"
)

// =====================================================================================
// Target types (the things being annotated)
// =====================================================================================

type User struct {
	ID   string
	Name string
	Age  int
}

type Order struct {
	ID     string
	Amount float64
}

// Product is a concrete type that does NOT implement Entity.
type Product struct {
	SKU string
}

// Guest implements neither Entity nor anything restricted, used as a "denied" target.
type Guest struct {
	Token string
}

// Entity is an interface implemented (with value receivers) by User and Order, but
// not by Product or Guest. Used to exercise interface-based RestrictToTypes.
type Entity interface {
	EntityName() string
}

func (User) EntityName() string  { return "user" }
func (Order) EntityName() string { return "order" }

// =====================================================================================
// Plain annotations (embed DefaultAnnotation -> default config:
// non-repeatable, any target, any type)
// =====================================================================================

type DbAnnotation struct {
	DefaultAnnotation
	Table string
}

type HttpAnnotation struct {
	DefaultAnnotation
	Path string
}

// =====================================================================================
// Validator interface + struct annotations implementing it.
// Used to exercise "struct annotation requested via interface type".
// =====================================================================================

type Validator interface {
	Annotation
	Validate(value any) error
}

// StrValidatorAnnotation implements Validator with a VALUE receiver, so both the value
// and a pointer to it satisfy Validator.
type StrValidatorAnnotation struct {
	DefaultAnnotation
	MaxLength int
}

func (StrValidatorAnnotation) Validate(any) error { return nil }

// IntValidatorAnnotation also implements Validator with a value receiver.
type IntValidatorAnnotation struct {
	DefaultAnnotation
	Max int
}

func (IntValidatorAnnotation) Validate(any) error { return nil }

// PtrValidatorAnnotation implements Validator with a POINTER receiver, so only
// *PtrValidatorAnnotation satisfies Validator (the bare value does not).
type PtrValidatorAnnotation struct {
	DefaultAnnotation
	Min int
}

func (*PtrValidatorAnnotation) Validate(any) error { return nil }

// =====================================================================================
// Configurable annotations
// =====================================================================================

// RoleAnnotation is repeatable: many instances may be applied to one target.
type RoleAnnotation struct {
	Role string
}

func (RoleAnnotation) AnnotationConfig() AnnotationConfig {
	return AnnotationConfig{Repeatable: true}
}

// IgnoredAnnotation is dropped at registration time and never stored.
type IgnoredAnnotation struct {
	Note string
}

func (IgnoredAnnotation) AnnotationConfig() AnnotationConfig {
	return AnnotationConfig{Ignore: true}
}

// FieldOnlyAnnotation may only target fields, so applying it to a type must panic.
type FieldOnlyAnnotation struct{}

func (FieldOnlyAnnotation) AnnotationConfig() AnnotationConfig {
	return AnnotationConfig{RestrictToTargets: AnnotationTargetField}
}

// TypeOnlyAnnotation may only target types (positive RestrictToTargets case).
type TypeOnlyAnnotation struct{}

func (TypeOnlyAnnotation) AnnotationConfig() AnnotationConfig {
	return AnnotationConfig{RestrictToTargets: AnnotationTargetType}
}

// UserOnlyAnnotation is restricted to the concrete struct type User.
type UserOnlyAnnotation struct{}

func (UserOnlyAnnotation) AnnotationConfig() AnnotationConfig {
	return AnnotationConfig{RestrictToTypes: []reflect.Type{reflect.TypeFor[User]()}}
}

// EntityOnlyAnnotation is restricted to the Entity interface (implementers only).
type EntityOnlyAnnotation struct{}

func (EntityOnlyAnnotation) AnnotationConfig() AnnotationConfig {
	return AnnotationConfig{RestrictToTypes: []reflect.Type{reflect.TypeFor[Entity]()}}
}

// MixedRestrictAnnotation mixes a concrete struct type (Product) and an interface
// type (Entity) in RestrictToTypes: allowed for Product OR any Entity implementer.
type MixedRestrictAnnotation struct{}

func (MixedRestrictAnnotation) AnnotationConfig() AnnotationConfig {
	return AnnotationConfig{RestrictToTypes: []reflect.Type{
		reflect.TypeFor[Product](),
		reflect.TypeFor[Entity](),
	}}
}

// configCallCount counts AnnotationConfig() invocations to verify memoization.
var configCallCount int

// CountingAnnotation records how many times its config was computed.
type CountingAnnotation struct {
	Tag string
}

func (CountingAnnotation) AnnotationConfig() AnnotationConfig {
	configCallCount++
	return AnnotationConfig{}
}

// =====================================================================================
// Helpers
// =====================================================================================

// requirePanicsContaining asserts fn panics and the panic value's string form
// contains substr.
func requirePanicsContaining(t *testing.T, substr string, fn func()) {
	t.Helper()
	defer func() {
		r := recover()
		require.NotNilf(t, r, "expected panic containing %q, got none", substr)
		require.Containsf(t, fmt.Sprint(r), substr, "panic message mismatch")
	}()
	fn()
}
