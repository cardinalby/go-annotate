package annotate

import "reflect"

var globalRegistry = NewRegistry()

// TypeG applies the given annotations to the type T. Uses global registry
func TypeG[T any](annotations ...any) {
	addTypeAnnotations[T](globalRegistry, annotations...)
}

// GetAllForTypeG returns all annotations that have been applied to the type T. Uses global registry
func GetAllForTypeG[T any]() []any {
	return getAllTypeAnnotations[T](globalRegistry)
}

// GetForTypeG returns an annotations of type A (or annotations implementing interface A)
// applied to type T. Uses global registry
func GetForTypeG[T any, A any]() []A {
	return getSpecificTypeAnnotations[T, A](globalRegistry)
}

// FindTypesWithG returns a "type -> found annotations" map containing all types that have annotations of type A
// (or annotations implementing interface A) applied to them together with the found annotations.
// Uses global registry
func FindTypesWithG[A any]() map[reflect.Type][]A {
	return findTypeAnnotationsByAnnotationType[A](globalRegistry)
}
