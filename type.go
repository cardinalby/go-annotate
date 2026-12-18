package annotate

import (
	"github.com/cardinalby/go-annotate/annotated"
	"github.com/cardinalby/go-annotate/internal/registry"
)

// Type adds the annotations to the type T and returns the target of T. Use it for a type that is
// not a struct, such as an enum type or an interface, or for a type declared in another package.
// For your own struct, Struct annotates the type, its fields and its methods in one place. A
// pointer type is the same target as the type it points to: Type[*Status] annotates Status.
//
//	var _ = annotate.Type[Status](EnumAnnotation{})
//
// Each instantiation of a generic type is a target of its own: Type[Box[int]] does not annotate
// Box[string].
//
// Type panics if: an annotation is nil or a pointer; an add hook of an annotation returns an
// error; or an annotation type that is not Repeatable would be on the type more than once.
func Type[T any](annotations ...AnyTypeAnnotation) annotated.TypeTarget {
	target := annotated.Type[T]()
	add(registry.Global, registry.TypeTarget(target.Type()), sliceOfAny(annotations))
	return target
}
