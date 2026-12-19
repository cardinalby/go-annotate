// Package registry is the shared code of the packages annotate and annotated: it stores the
// annotations of targets and finds the target of a type, a field or a method.
//
// The registry only stores values. The rules of adding (markers, Repeatable, Conditional, add
// hooks) are in package annotate, because the marker types and interfaces are declared there.
package registry

import (
	"reflect"
	"sync"

	"github.com/cardinalby/go-fieldsx"
)

// Registry stores the annotations of targets (types, fields and methods). It is safe for
// concurrent use.
//
// Annotations are added when the program starts and then only read, so they are kept in a
// sync.Map: reads take no lock and scale with the number of cores. Writes take mu.
type Registry struct {
	// target key -> []any. A stored slice is never changed: when annotations are added to a
	// target again, a new slice replaces it.
	targets sync.Map

	// mu serializes all writes
	mu sync.Mutex
}

// Global is the registry of the program: package annotate writes to it, package annotated reads
// from it.
var Global = New()

// New creates a new empty registry.
func New() *Registry {
	return &Registry{}
}

// Add appends annotations to the annotations of the target t. Before it changes anything, it
// calls check (if not nil) with the annotations t already has: if check returns an error, Add
// stores nothing and returns the error. check runs while the registry is locked, so it must not
// call the registry. Add with no annotations stores nothing. The caller must not change
// annotations after the call.
func (r *Registry) Add(t Target, annotations []any, check func(existing []any) error) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	existing := r.Annotations(t.Key)
	if check != nil {
		if err := check(existing); err != nil {
			return err
		}
	}
	if len(annotations) == 0 {
		return nil
	}
	if len(existing) == 0 {
		r.targets.Store(t.Key, annotations)
		return nil
	}
	merged := make([]any, 0, len(existing)+len(annotations))
	merged = append(append(merged, existing...), annotations...)
	r.targets.Store(t.Key, merged)
	return nil
}

// Annotations returns the annotations of the target with the given key, in the order they were
// added, or nil. The caller must not change the returned slice: it is the stored one.
func (r *Registry) Annotations(key any) []any {
	stored, ok := r.targets.Load(key)
	if !ok {
		return nil
	}
	return stored.([]any)
}

// The read functions below (TypeAnnotations, FieldAnnotations, MethodAnnotations) first look up
// the key made from the type itself. It is the key of every type that is not generic, so such a
// read needs one lookup and no TypeKey call. The targets of a generic type are stored only under
// the key of the generic type: it is looked up next. The keys are made in the read functions and
// not by a shared helper, so that they do not escape to the heap.

// TypeAnnotations returns the annotations of the type target t (see TypeKey). The caller must
// not change the returned slice.
func (r *Registry) TypeAnnotations(t reflect.Type) []any {
	if stored, ok := r.targets.Load(t); ok {
		return stored.([]any)
	}
	if generic := genericOf(t); generic != nil {
		return r.Annotations(generic)
	}
	return nil
}

// FieldAnnotations returns the annotations of the field target ref (see FieldKey). ref must be a
// result of DeclaringField or FieldOf. The caller must not change the returned slice.
func (r *Registry) FieldAnnotations(ref fieldsx.Ref) []any {
	structType, index := ref.StructType(), ref.Index()
	if stored, ok := r.targets.Load(fieldKey{owner: structType, index: index}); ok {
		return stored.([]any)
	}
	if generic := genericOf(structType); generic != nil {
		return r.Annotations(fieldKey{owner: generic, index: index})
	}
	return nil
}

// MethodAnnotations returns the annotations of the method target (see MethodKey). recv must be a
// result of ResolveMethod. The caller must not change the returned slice.
func (r *Registry) MethodAnnotations(recv reflect.Type, name string) []any {
	owner := DerefType(recv)
	if stored, ok := r.targets.Load(methodKey{owner: owner, name: name}); ok {
		return stored.([]any)
	}
	if generic := genericOf(owner); generic != nil {
		return r.Annotations(methodKey{owner: generic, name: name})
	}
	return nil
}

// genericOf returns the generic type of t (see TypeKey), or nil if t is not an instantiation of
// a generic type.
func genericOf(t reflect.Type) *genericType {
	generic, _ := TypeKey(t).(*genericType)
	return generic
}

// FirstOf returns the first annotation that is of type A (or implements A, if A is an
// interface).
func FirstOf[A any](annotations []any) (res A, ok bool) {
	for _, a := range annotations {
		if typed, ok := a.(A); ok {
			return typed, true
		}
	}
	return res, false
}

// AllOf returns the annotations that are of type A (or implement A, if A is an interface), in
// their original order. The result is a new slice (nil if nothing matches).
func AllOf[A any](annotations []any) []A {
	n := 0
	for _, a := range annotations {
		if _, ok := a.(A); ok {
			n++
		}
	}
	if n == 0 {
		return nil
	}
	res := make([]A, 0, n)
	for _, a := range annotations {
		if typed, ok := a.(A); ok {
			res = append(res, typed)
		}
	}
	return res
}

// HasOf reports whether there is an annotation that is of type A (or implements A, if A is an
// interface).
func HasOf[A any](annotations []any) bool {
	for _, a := range annotations {
		if _, ok := a.(A); ok {
			return true
		}
	}
	return false
}
