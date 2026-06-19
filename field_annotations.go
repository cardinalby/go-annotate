package annotate

import (
	"reflect"

	"cardinalby/go-annotate/structs"
)

// FieldAnnotationsOf is a single (field, annotations) entry: a reference to a field of StructType
// together with the annotations of type A applied to it. The "all fields" accessors return these as an
// ordered slice rather than a map, so that assignment can detect duplicate field references and panic.
type FieldAnnotationsOf[StructType any, A Annotation] struct {
	FieldRef    structs.FieldRefOf[StructType]
	Annotations []A
}

// FieldAnnotations is the reflect-based (non-generic) counterpart of FieldAnnotationsOf: a reference to
// a field together with the annotations of type A applied to it. Returned by the *ReflectType accessors.
type FieldAnnotations[A Annotation] struct {
	FieldRef    structs.FieldRef
	Annotations []A
}

// StructFields creates *FieldAnnotationsBuilder that allows applying annotations to fields of StructType struct.
// Use Add/AddName/AddIndex/AddPtr (chainable) and then call Apply() to apply the annotations to the registry.
func StructFields[StructType any]() *FieldAnnotationsBuilder[StructType] {
	return &FieldAnnotationsBuilder[StructType]{}
}

// GetAllForFieldsOf returns all annotations applied to every annotated field of StructType.
// Uses the provided registry.
func GetAllForFieldsOf[StructType any](registry *Registry) []FieldAnnotationsOf[StructType, Annotation] {
	//todo
	return nil
}

// GetAllForFieldOf returns all annotations applied to the top-level field of StructType at the given
// ordinal index. Uses the provided registry.
func GetAllForFieldOf[StructType any](registry *Registry, fieldIndex int) []Annotation {
	//todo
	return nil
}

// GetAllForFieldByIndexOf returns all annotations applied to the field of StructType at the given
// (possibly nested) index path. Uses the provided registry.
func GetAllForFieldByIndexOf[StructType any](registry *Registry, fieldIndex []int) []Annotation {
	//todo
	return nil
}

// GetAllForFieldsOfReflectType is the reflect-based form of GetAllForFieldsOf: it returns all
// annotations applied to every annotated field of structType. Uses the provided registry.
func GetAllForFieldsOfReflectType(registry *Registry, structType reflect.Type) []FieldAnnotations[Annotation] {
	//todo
	return nil
}

// GetAllForFieldOfReflectType is the reflect-based form of GetAllForFieldOf: it returns all annotations
// applied to the top-level field of structType at the given ordinal index. Uses the provided registry.
func GetAllForFieldOfReflectType(registry *Registry, structType reflect.Type, fieldIndex int) []Annotation {
	//todo
	return nil
}

// GetAllForFieldByIndexOfReflectType is the reflect-based form of GetAllForFieldByIndexOf: it returns
// all annotations applied to the field of structType at the given (possibly nested) index path.
// Uses the provided registry.
func GetAllForFieldByIndexOfReflectType(registry *Registry, structType reflect.Type, fieldIndex []int) []Annotation {
	//todo
	return nil
}

// GetForFieldsOf returns the annotations of type A (or annotations implementing interface A) applied to
// every annotated field of StructType. Uses the provided registry.
func GetForFieldsOf[StructType any, A Annotation](registry *Registry) []FieldAnnotationsOf[StructType, A] {
	//todo
	return nil
}

// GetForFieldOf returns the annotations of type A (or annotations implementing interface A) applied to
// the top-level field of StructType at the given ordinal index. Uses the provided registry.
func GetForFieldOf[StructType any, A Annotation](registry *Registry, fieldIndex int) []A {
	//todo
	return nil
}

// GetForFieldByIndexOf returns the annotations of type A (or annotations implementing interface A)
// applied to the field of StructType at the given (possibly nested) index path. Uses the provided registry.
func GetForFieldByIndexOf[StructType any, A Annotation](registry *Registry, fieldIndex []int) []A {
	//todo
	return nil
}

// GetForFieldsOfReflectType is the reflect-based form of GetForFieldsOf: it returns the annotations of
// type A (or annotations implementing interface A) applied to every annotated field of structType.
// Uses the provided registry.
func GetForFieldsOfReflectType[A Annotation](registry *Registry, structType reflect.Type) []FieldAnnotations[A] {
	//todo
	return nil
}

// GetForFieldOfReflectType is the reflect-based form of GetForFieldOf: it returns the annotations of
// type A (or annotations implementing interface A) applied to the top-level field of structType at the
// given ordinal index. Uses the provided registry.
func GetForFieldOfReflectType[A Annotation](registry *Registry, structType reflect.Type, fieldIndex int) []A {
	//todo
	return nil
}

// GetForFieldByIndexOfReflectType is the reflect-based form of GetForFieldByIndexOf: it returns the
// annotations of type A (or annotations implementing interface A) applied to the field of structType at
// the given (possibly nested) index path. Uses the provided registry.
func GetForFieldByIndexOfReflectType[A Annotation](registry *Registry, structType reflect.Type, fieldIndex []int) []A {
	//todo
	return nil
}

// todo: global versions with G suffix and no registry arg
