package annotated_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/cardinalby/go-annotate"
	"github.com/cardinalby/go-annotate/annotated"
	"github.com/cardinalby/go-fieldsx"
)

// The tests of this package add annotations with package annotate and read them with package
// annotated. They use the global registry, which can not be reset, so tests must not share target
// types.

// =====================================================================================
// Target types (the things being annotated)
// =====================================================================================

type User struct {
	ID   string
	Name string
	Age  int
}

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

// MethodOnlyAnnotation may only target methods.
type MethodOnlyAnnotation struct{ annotate.MethodAnnotation }

// RoleAnnotation is repeatable: many instances may be applied to one target.
type RoleAnnotation struct {
	annotate.Annotation
	annotate.Repeatable
	Role string
}

// =====================================================================================
// Validator interface + struct annotations implementing it.
// Used to exercise "struct annotation requested via interface type".
// =====================================================================================

type Validator interface {
	Validate(value any) error
}

// StrValidatorAnnotation implements Validator with a value receiver.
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

// =====================================================================================
// Method targets (package-level so they can declare methods)
// =====================================================================================

type Service struct{ Name string }

func (Service) Save() string   { return "saved" } // value receiver
func (*Service) Reset() string { return "reset" } // pointer receiver, no args

// Repository is an interface whose methods are annotated directly (interface method targets).
type Repository interface {
	Find(id int) error
	List() []string
}

// ListService is a concrete type sharing the method name "List" with Repository, to show that an
// interface method and a concrete method of the same name are separate targets.
type ListService struct{}

func (ListService) List() []string { return nil }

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

// fieldTargetByName returns the target for the named field of StructT, failing the test on error.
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
