package annotate

import (
	"reflect"
)

// Type applies the given annotations to the type T. Uses provided registry
func Type[T any](registry *Registry, annotations ...any) {
	addTypeAnnotations[T](registry, annotations...)
}

// GetAllForType returns all annotations that have been applied to the type T. Uses provided registry
func GetAllForType[T any](registry *Registry) []any {
	return getAllTypeAnnotations[T](registry)
}

// GetForType returns an annotations of type A (or annotations implementing interface A)
// applied to type T. Uses provided registry
func GetForType[T any, A any](registry *Registry) []A {
	return getSpecificTypeAnnotations[T, A](registry)
}

// FindTypesWith returns a "type -> found annotations" map containing all types that have annotations of type A
// (or annotations implementing interface A) applied to them together with the found annotations.
// Uses provided registry
func FindTypesWith[A any](registry *Registry) map[reflect.Type][]A {
	return findTypeAnnotationsByAnnotationType[A](registry)
}
