package annotate_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/cardinalby/go-annotate"
	"github.com/cardinalby/go-annotate/annotated"
	"github.com/cardinalby/go-annotate/internal/registry"
	"github.com/cardinalby/go-fieldsx"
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
// not by Product or Guest. Used to exercise an interface-based OnAddToType restriction.
type Entity interface {
	EntityName() string
}

func (User) EntityName() string  { return "user" }
func (Order) EntityName() string { return "order" }

// =====================================================================================
// Plain annotations (embed Annotation: allowed on all targets, not repeatable)
// =====================================================================================

type DbAnnotation struct {
	annotate.Annotation
	Table string
}

type HttpAnnotation struct {
	annotate.Annotation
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
	annotate.Annotation
	MaxLength int
}

func (StrValidatorAnnotation) Validate(any) error { return nil }

// IntValidatorAnnotation also implements Validator with a value receiver.
type IntValidatorAnnotation struct {
	annotate.Annotation
	Max int
}

func (IntValidatorAnnotation) Validate(any) error { return nil }

// PtrValidatorAnnotation implements Validator with a POINTER receiver, so only
// *PtrValidatorAnnotation satisfies Validator (the bare value does not). Annotations must be
// added by value, so such an annotation is never found by the Validator interface.
type PtrValidatorAnnotation struct {
	annotate.Annotation
	Min int
}

func (*PtrValidatorAnnotation) Validate(any) error { return nil }

// =====================================================================================
// Repeatable and Conditional annotations
// =====================================================================================

// RoleAnnotation is repeatable: many instances may be applied to one target.
type RoleAnnotation struct {
	annotate.Annotation
	annotate.Repeatable
	Role string
}

// IgnoredAnnotation is never enabled: it is dropped when it is added and never stored.
type IgnoredAnnotation struct {
	annotate.Annotation
	Note string
}

func (IgnoredAnnotation) AnnotationEnabled() bool { return false }

// OnlyEvenAnnotation is enabled by a value of the instance: only for an even N.
type OnlyEvenAnnotation struct {
	annotate.Annotation
	annotate.Repeatable
	N int
}

func (a OnlyEvenAnnotation) AnnotationEnabled() bool { return a.N%2 == 0 }

// =====================================================================================
// Annotations restricted by markers or by add hooks
// =====================================================================================

// FieldOnlyAnnotation may only target fields (compile-time enforced via the FieldAnnotation marker).
type FieldOnlyAnnotation struct{ annotate.FieldAnnotation }

// TypeOnlyAnnotation may only target types.
type TypeOnlyAnnotation struct{ annotate.TypeAnnotation }

// MethodOnlyAnnotation may only target methods.
type MethodOnlyAnnotation struct{ annotate.MethodAnnotation }

// UserOnlyAnnotation is restricted to the concrete struct type User via OnAddToType.
type UserOnlyAnnotation struct{ annotate.Annotation }

func (UserOnlyAnnotation) OnAddToType(t reflect.Type) error {
	if t != reflect.TypeFor[User]() {
		return fmt.Errorf("type %s is not User", t)
	}
	return nil
}

// EntityOnlyAnnotation is restricted to Entity implementers via OnAddToType.
type EntityOnlyAnnotation struct{ annotate.Annotation }

func (EntityOnlyAnnotation) OnAddToType(t reflect.Type) error {
	if !t.Implements(reflect.TypeFor[Entity]()) {
		return fmt.Errorf("type %s does not implement Entity", t)
	}
	return nil
}

// MixedRestrictAnnotation allows Product OR any Entity implementer via OnAddToType.
type MixedRestrictAnnotation struct{ annotate.Annotation }

func (MixedRestrictAnnotation) OnAddToType(t reflect.Type) error {
	if t == reflect.TypeFor[Product]() || t.Implements(reflect.TypeFor[Entity]()) {
		return nil
	}
	return fmt.Errorf("type %s is not Product and does not implement Entity", t)
}

// StringFieldAnnotation is restricted to string-typed fields via OnAddToField.
type StringFieldAnnotation struct{ annotate.Annotation }

func (StringFieldAnnotation) OnAddToField(f reflect.StructField) error {
	if f.Type != reflect.TypeFor[string]() {
		return fmt.Errorf("field type %s is not string", f.Type)
	}
	return nil
}

// NoArgsAnnotation rejects methods that take parameters (beyond the receiver) via OnAddToMethod.
type NoArgsAnnotation struct{ annotate.MethodAnnotation }

func (NoArgsAnnotation) OnAddToMethod(m reflect.Method) error {
	if m.Func.Type().NumIn() != 1 { // receiver only
		return fmt.Errorf("method %s must take no arguments", m.Name)
	}
	return nil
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
func (Service) hidden()              {}                  // unexported

// Repository is an interface whose methods are annotated directly (interface method targets).
type Repository interface {
	Find(id int) error
	List() []string
}

// =====================================================================================
// Private registry helpers: add with the rules of the public functions, but to a fresh
// registry for per-test isolation.
// =====================================================================================

func addType[T any](r *registry.Registry, anns ...any) {
	annotate.AddTo(r, registry.TypeTarget(reflect.TypeFor[T]()), anns...)
}

func allOfType[T any](r *registry.Registry) []any {
	return ofType[T, any](r)
}

func ofType[T any, A any](r *registry.Registry) []A {
	return registry.AllOf[A](r.Annotations(registry.TypeKey(reflect.TypeFor[T]())))
}

// =====================================================================================
// Helpers
// =====================================================================================

// fieldRef returns the reference to the named field of StructT, failing the test on error.
func fieldRef[StructT any](t *testing.T, name string) fieldsx.Ref {
	t.Helper()
	ref, err := fieldsx.ByNameFor[StructT](name)
	if err != nil {
		t.Fatalf("ByNameFor(%q): %v", name, err)
	}
	return ref
}

// fieldTargetByName returns the read target for the named field of StructT.
func fieldTargetByName[StructT any](t *testing.T, name string) annotated.FieldTarget {
	t.Helper()
	return annotated.Field(fieldRef[StructT](t, name))
}

func mustReflectMethod(t *testing.T, recv reflect.Type, name string) annotated.MethodTarget {
	t.Helper()
	h, ok := annotated.ReflectMethod(recv, name)
	if !ok {
		t.Fatalf("ReflectMethod(%s, %q): method not found", recv, name)
	}
	return h
}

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
