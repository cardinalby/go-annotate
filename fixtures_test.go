package annotate

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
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
	Annotation
	Table string
}

type HttpAnnotation struct {
	Annotation
	Path string
}

// =====================================================================================
// Validator interface + struct annotations implementing it.
// Used to exercise "struct annotation requested via interface type".
// =====================================================================================

type Validator interface {
	Validate(value any) error
}

// StrValidatorAnnotation implements Validator with a VALUE receiver, so both the value
// and a pointer to it satisfy Validator.
type StrValidatorAnnotation struct {
	Annotation
	MaxLength int
}

func (StrValidatorAnnotation) Validate(any) error { return nil }

// IntValidatorAnnotation also implements Validator with a value receiver.
type IntValidatorAnnotation struct {
	Annotation
	Max int
}

func (IntValidatorAnnotation) Validate(any) error { return nil }

// PtrValidatorAnnotation implements Validator with a POINTER receiver, so only
// *PtrValidatorAnnotation satisfies Validator (the bare value does not).
type PtrValidatorAnnotation struct {
	Annotation
	Min int
}

func (*PtrValidatorAnnotation) Validate(any) error { return nil }

// =====================================================================================
// Configurable annotations
// =====================================================================================

// RoleAnnotation is repeatable: many instances may be applied to one target.
type RoleAnnotation struct {
	Annotation
	Role string
}

func (RoleAnnotation) AnnotationConfig() AnnotationConfig {
	return AnnotationConfig{Repeatable: true}
}

// IgnoredAnnotation is dropped at registration time and never stored.
type IgnoredAnnotation struct {
	Annotation
	Note string
}

func (IgnoredAnnotation) AnnotationConfig() AnnotationConfig {
	return AnnotationConfig{Ignore: true}
}

// FieldOnlyAnnotation may only target fields (compile-time enforced via the FieldAnnotation marker).
type FieldOnlyAnnotation struct{ FieldAnnotation }

// TypeOnlyAnnotation may only target types.
type TypeOnlyAnnotation struct{ TypeAnnotation }

// UserOnlyAnnotation is restricted to the concrete struct type User via ValidateType.
type UserOnlyAnnotation struct{ Annotation }

func (UserOnlyAnnotation) AnnotationConfig() AnnotationConfig {
	return AnnotationConfig{ValidateType: func(t reflect.Type) error {
		if t != reflect.TypeFor[User]() {
			return fmt.Errorf("type %s is not User", t)
		}
		return nil
	}}
}

// EntityOnlyAnnotation is restricted to Entity implementers via ValidateType.
type EntityOnlyAnnotation struct{ Annotation }

func (EntityOnlyAnnotation) AnnotationConfig() AnnotationConfig {
	return AnnotationConfig{ValidateType: func(t reflect.Type) error {
		if !t.Implements(reflect.TypeFor[Entity]()) {
			return fmt.Errorf("type %s does not implement Entity", t)
		}
		return nil
	}}
}

// MixedRestrictAnnotation allows Product OR any Entity implementer via ValidateType.
type MixedRestrictAnnotation struct{ Annotation }

func (MixedRestrictAnnotation) AnnotationConfig() AnnotationConfig {
	return AnnotationConfig{ValidateType: func(t reflect.Type) error {
		if t == reflect.TypeFor[Product]() || t.Implements(reflect.TypeFor[Entity]()) {
			return nil
		}
		return fmt.Errorf("type %s is not Product and does not implement Entity", t)
	}}
}

// StringFieldAnnotation is restricted to string-typed fields via ValidateField.
type StringFieldAnnotation struct{ Annotation }

func (StringFieldAnnotation) AnnotationConfig() AnnotationConfig {
	return AnnotationConfig{ValidateField: func(f reflect.StructField) error {
		if f.Type != reflect.TypeFor[string]() {
			return fmt.Errorf("field type %s is not string", f.Type)
		}
		return nil
	}}
}

// MethodOnlyAnnotation may only target methods.
type MethodOnlyAnnotation struct{ MethodAnnotation }

// NoArgsAnnotation rejects methods that take parameters (beyond the receiver) via ValidateMethod.
type NoArgsAnnotation struct{ MethodAnnotation }

func (NoArgsAnnotation) AnnotationConfig() AnnotationConfig {
	return AnnotationConfig{
		ValidateMethod: func(m reflect.Method) error {
			if m.Func.Type().NumIn() != 1 { // receiver only
				return fmt.Errorf("method %s must take no arguments", m.Name)
			}
			return nil
		},
	}
}

// =====================================================================================
// Method targets (package-level so they can declare methods)
// =====================================================================================

type Service struct{ Name string }

func (Service) Save() string         { return "saved" }  // value receiver
func (Service) Load() string         { return "loaded" } // value receiver
func (Service) Ping() string         { return "pong" }   // value receiver
func (*Service) Reset() string       { return "reset" }  // pointer receiver, no args
func (*Service) Delete(id int) error { return nil }      // pointer receiver, takes an arg

// Repository is an interface whose methods are annotated directly (interface method targets).
type Repository interface {
	Find(id int) error
	List() []string
}

// ListService is a concrete type sharing the method name "List" with Repository, to show that an
// interface method and a concrete method of the same name are separate targets.
type ListService struct{}

func (ListService) List() []string { return nil }

// configCallCount counts AnnotationConfig() invocations to verify memoization.
var configCallCount int

// CountingAnnotation records how many times its config was computed.
type CountingAnnotation struct {
	Annotation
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
		if r == nil {
			t.Fatalf("expected panic containing %q, got none", substr)
		}
		if msg := fmt.Sprint(r); !strings.Contains(msg, substr) {
			t.Fatalf("panic message %q does not contain %q", msg, substr)
		}
	}()
	fn()
}

// requireNotPanics asserts fn does not panic.
func requireNotPanics(t *testing.T, fn func()) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("unexpected panic: %v", r)
		}
	}()
	fn()
}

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
