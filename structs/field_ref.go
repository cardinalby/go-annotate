package structs

import (
	"reflect"
)

// FieldRef is a reference to a field in a struct type. Obtain one via NamedFieldOf, IndexedFieldOf,
// or FieldPtrOf (or their *E error-returning variants). FieldRef values are comparable and may be used
// as map keys.
type FieldRef interface {
	StructType() reflect.Type
	Field() reflect.StructField
	GetFieldValueFor(structValue any) (reflect.Value, error)
	String() string
}

// FieldRefOf is a reference to a field in a generic StructType struct. It is the type-safe form of
// FieldRef, carrying StructType so the field's owner is known at compile time.
type FieldRefOf[StructType any] interface {
	FieldRef
	isFieldRefOfMarker(StructType)
}

// fieldRef stores the field's index path encoded as a comparable string rather than embedding
// reflect.StructField directly: StructField contains an Index []int, which is not comparable, and
// FieldRefOf values must be usable as map keys (see FieldAnnotationsOf). The StructField is
// re-derived on demand from the index path.
type fieldRef[StructType any] struct {
	index comparableFieldIndex
}

// newFieldRef builds a fieldRef from a resolved StructField, encoding its index path.
func newFieldRef[StructType any](field reflect.StructField) fieldRef[StructType] {
	return fieldRef[StructType]{index: newFieldIndex(field.Index)}
}

func (r fieldRef[StructType]) StructType() reflect.Type {
	return reflect.TypeFor[StructType]()
}

func (r fieldRef[StructType]) Field() reflect.StructField {
	return getStructFieldByIndex(r.StructType(), r.index)
}

func (r fieldRef[StructType]) GetFieldValueFor(structValue any) (reflect.Value, error) {
	structType := r.StructType()
	if reflect.TypeOf(structValue) != structType {
		return reflect.Value{}, ErrUnexpectedStructType{Expected: structType, Actual: reflect.TypeOf(structValue)}
	}
	return getStructFieldValueByIndex(reflect.ValueOf(structValue), r.index), nil
}

func (r fieldRef[StructType]) String() string {
	return r.StructType().Name() + "." + r.Field().Name
}

func (r fieldRef[StructType]) isFieldRefOfMarker(_ StructType) {
}
