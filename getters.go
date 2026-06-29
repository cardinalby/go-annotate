package annotate

import (
	"fmt"
	"reflect"
)

// TargetHandle points to a target (a type, a field or a method) that can be annotated and queried.
// Obtain one with Type, ReflectType, Field, Method, ReflectMethod or the FieldsOf accessor.
type TargetHandle interface {
	// GetAll returns all annotations applied to the target, in the order they were added.
	GetAll() []any

	// GetByReflectType returns the annotations whose type is aType, or that implement aType
	// when aType is an interface.
	GetByReflectType(aType reflect.Type) []any
}

// GetAll returns all annotations applied to the target.
//
//	all := annotate.GetAll(annotate.Type[User]())
func GetAll(target TargetHandle) []any {
	return target.GetAll()
}

// Get returns the annotations of type A applied to the target (or, if A is an interface,
// all annotations implementing it). It is a type-safe wrapper around TargetHandle.GetByReflectType.
//
//	dbs := annotate.Get[DbAnnotation](annotate.Type[User]())
func Get[A any](target TargetHandle) []A {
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
