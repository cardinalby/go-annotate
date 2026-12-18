// Package registry is the shared code of the packages annotate and annotated: it stores the
// annotations of targets and finds the target of a type, a field or a method.
//
// The registry only stores values. The rules of adding (markers, Repeatable, Conditional, add
// hooks) are in package annotate, because the marker types and interfaces are declared there.
package registry

import (
	"iter"
	"sync"
)

// Entry is what the registry stores for one target. An Entry is never changed after it is
// stored: when annotations are added to a target again, a new Entry replaces it.
type Entry struct {
	Target      Target
	Annotations []any
}

// Registry stores the annotations of targets (types, fields and methods). It is safe for
// concurrent use.
//
// Annotations are added when the program starts and then only read, so the targets are kept in a
// sync.Map: reads take no lock and scale with the number of cores. Writes take mu.
type Registry struct {
	// target key -> *Entry
	targets sync.Map

	// mu guards entries and positions, and serializes all writes
	mu sync.Mutex
	// entries holds the current Entry of each target, in the order of the first add to the target
	entries []*Entry
	// positions maps a target key to its index in entries
	positions map[any]int
}

// Global is the registry of the program: package annotate writes to it, package annotated reads
// from it.
var Global = New()

// New creates a new empty registry.
func New() *Registry {
	return &Registry{positions: make(map[any]int)}
}

// Add appends annotations to the annotations of the target t. Before it changes anything, it
// calls check (if not nil) with the annotations t already has: if check returns an error, Add
// stores nothing and returns the error. check runs while the registry is locked, so it must not
// call the registry. Add with no annotations stores nothing. The caller must not change
// annotations after the call.
func (r *Registry) Add(t Target, annotations []any, check func(existing []any) error) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	pos, exists := r.positions[t.Key]
	var existing []any
	if exists {
		existing = r.entries[pos].Annotations
	}
	if check != nil {
		if err := check(existing); err != nil {
			return err
		}
	}
	if len(annotations) == 0 {
		return nil
	}

	if !exists {
		e := &Entry{Target: t, Annotations: annotations}
		r.positions[t.Key] = len(r.entries)
		r.entries = append(r.entries, e)
		r.targets.Store(t.Key, e)
		return nil
	}
	merged := make([]any, 0, len(existing)+len(annotations))
	merged = append(append(merged, existing...), annotations...)
	// the first Target is kept: all Targets with the same key describe the same target
	e := &Entry{Target: r.entries[pos].Target, Annotations: merged}
	r.entries[pos] = e
	r.targets.Store(t.Key, e)
	return nil
}

// Annotations returns the annotations of the target with the given key, in the order they were
// added, or nil. The caller must not change the returned slice: it is the stored one.
func (r *Registry) Annotations(key any) []any {
	e, ok := r.targets.Load(key)
	if !ok {
		return nil
	}
	return e.(*Entry).Annotations
}

// Entries returns the entries of all targets stored so far, in the order of the first add to each
// target. The result is a new slice; the caller must not change the entries.
func (r *Registry) Entries() []*Entry {
	r.mu.Lock()
	defer r.mu.Unlock()
	// a copy: Add replaces the elements of r.entries
	res := make([]*Entry, len(r.entries))
	copy(res, r.entries)
	return res
}

// TargetsWith returns an iterator over the targets of the given kind in r that have an
// annotation of type A (or, if A is an interface, an annotation that implements it), together
// with that annotation. A target with several such annotations is yielded once for each of them.
// Targets come in the order of their first add, annotations in the order they were added.
// Only the annotations added before the iteration starts are yielded.
func TargetsWith[A any](r *Registry, kind Kind) iter.Seq2[Target, A] {
	return func(yield func(Target, A) bool) {
		for _, e := range r.Entries() {
			if e.Target.Kind != kind {
				continue
			}
			for _, a := range e.Annotations {
				if typed, ok := a.(A); ok {
					if !yield(e.Target, typed) {
						return
					}
				}
			}
		}
	}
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
