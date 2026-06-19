package annotate

import (
	"reflect"
)

// Type applies the given annotations to the type T. Uses provided registry
func Type[T any](registry *Registry, annotations ...Annotation) {
	addTypeAnnotations[T](registry, annotations...)
}

// GetAllForType returns all annotations that have been applied to the type T. Uses provided registry
func GetAllForType[T any](registry *Registry) []Annotation {
	return getAllTypeAnnotations[T](registry)
}

// GetAllForReflectType is the reflect-based form of GetAllForType: it returns all annotations applied
// to the type t. Uses the provided registry.
func GetAllForReflectType(registry *Registry, t reflect.Type) []Annotation {
	// todo
	// todo: global versions with G suffix and no registry arg
	return nil
}

// GetForType returns an annotations of type A (or annotations implementing interface A)
// applied to type T. Uses provided registry
func GetForType[T any, A Annotation](registry *Registry) []A {
	return getSpecificTypeAnnotations[T, A](registry)
}

// GetForReflectType is the reflect-based form of GetForType: it returns the annotations of type A
// (or annotations implementing interface A) applied to the type t. Uses the provided registry.
func GetForReflectType[A Annotation](registry *Registry, t reflect.Type) []A {
	// todo
	// todo: global versions with G suffix and no registry arg
	return nil
}

// FindTypesWith returns a "type -> found annotations" map containing all types that have annotations of type A
// (or annotations implementing interface A) applied to them together with the found annotations.
// Uses provided registry
func FindTypesWith[A Annotation](registry *Registry) map[reflect.Type][]A {
	return findTypeAnnotationsByAnnotationType[A](registry)
}

// TypeG applies the given annotations to the type T. Uses global registry
func TypeG[T any](annotations ...Annotation) {
	addTypeAnnotations[T](globalRegistry, annotations...)
}

// GetAllForTypeG returns all annotations that have been applied to the type T. Uses global registry
func GetAllForTypeG[T any]() []Annotation {
	return getAllTypeAnnotations[T](globalRegistry)
}

// GetForTypeG returns an annotations of type A (or annotations implementing interface A)
// applied to type T. Uses global registry
func GetForTypeG[T any, A Annotation]() []A {
	return getSpecificTypeAnnotations[T, A](globalRegistry)
}

// FindTypesWithG returns a "type -> found annotations" map containing all types that have annotations of type A
// (or annotations implementing interface A) applied to them together with the found annotations.
// Uses global registry
func FindTypesWithG[A Annotation]() map[reflect.Type][]A {
	return findTypeAnnotationsByAnnotationType[A](globalRegistry)
}
