package annotate

import (
	"fmt"
	"reflect"
)

// TargetHandle points to a target (a type or a field) that can be annotated and queried.
// Obtain one with Type, ReflectType, Field or the StructFields accessor.
type TargetHandle interface {
	// Add applies the annotations to the target. It may be called only once per target
	// (do it in an init function). Panics if: called a second time for the same target;
	// any annotation is nil; an annotation's config disallows the target's kind or type;
	// or a non-repeatable annotation type is supplied more than once.
	Add(annotations ...Annotation)

	// GetAll returns all annotations applied to the target, in the order they were added.
	GetAll() []Annotation

	// GetByReflectType returns the annotations whose type is aType, or that implement aType
	// when aType is an interface.
	GetByReflectType(aType reflect.Type) []Annotation
}

// GetAll returns all annotations applied to the target.
//
//	all := annotate.GetAll(annotate.Type[User]())
func GetAll(target TargetHandle) []Annotation {
	return target.GetAll()
}

// Get returns the annotations of type A applied to the target (or, if A is an interface,
// all annotations implementing it). It is a type-safe wrapper around TargetHandle.GetByReflectType.
//
//	dbs := annotate.Get[DbAnnotation](annotate.Type[User]())
func Get[A Annotation](target TargetHandle) []A {
	aType := reflect.TypeFor[A]()
	anyColl := target.GetByReflectType(aType)
	res := make([]A, len(anyColl))
	for i, a := range anyColl {
		typed, ok := a.(A)
		if !ok {
			// should never happen: GetByReflectType already filtered by aType
			panic(fmt.Sprintf("annotation type mismatch: expected %v, got %T", aType, a))
		}
		res[i] = typed
	}
	return res
}
