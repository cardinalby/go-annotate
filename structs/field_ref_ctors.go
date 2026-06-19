package structs

import (
	"fmt"
	"reflect"
)

// NamedFieldOfE returns a reference to a named field in a struct type or error if the field does not exist
// or the type is not a struct
func NamedFieldOfE[StructType any](fieldName string) (FieldRefOf[StructType], error) {
	structType := reflect.TypeFor[StructType]()
	if structType.Kind() != reflect.Struct {
		return nil, ErrNotAStruct{Actual: structType}
	}
	field, found := structType.FieldByName(fieldName)
	if !found {
		return nil, fmt.Errorf("struct %s does not have field named %q", structType.String(), fieldName)
	}
	return newFieldRef[StructType](field), nil
}

// NamedFieldOf returns a reference to a named field in a struct type or panics if the field does not exist
// or the type is not a struct
func NamedFieldOf[StructType any](fieldName string) FieldRefOf[StructType] {
	ref, err := NamedFieldOfE[StructType](fieldName)
	if err != nil {
		panic(err)
	}
	return ref
}

// IndexedFieldOfE returns a reference to a field in a struct type by its index or error if the index is out of bounds
// or the type is not a struct
func IndexedFieldOfE[StructType any](fieldIndex int) (FieldRefOf[StructType], error) {
	structType := reflect.TypeFor[StructType]()
	if structType.Kind() != reflect.Struct {
		return nil, ErrNotAStruct{Actual: structType}
	}
	if fieldIndex < 0 || fieldIndex >= structType.NumField() {
		return nil, fmt.Errorf("struct %s does not have field at index %d", structType.String(), fieldIndex)
	}
	return newFieldRef[StructType](structType.Field(fieldIndex)), nil
}

// IndexedFieldOf returns a reference to a field in a struct type by its index or panics if the index is out of bounds
// or the type is not a struct
func IndexedFieldOf[StructType any](fieldIndex int) FieldRefOf[StructType] {
	ref, err := IndexedFieldOfE[StructType](fieldIndex)
	if err != nil {
		panic(err)
	}
	return ref
}

// FieldPtrOfE returns a reference to a field in a struct type by pointer to the field in probe struct object.
// Returns an error if the type is not a struct, the field is not found, or the pointer is ambiguous.
//
// Only top-level fields can be referenced by pointer:
//   - A pointer to a zero-size field (e.g. struct{}, [0]T, or a zero-size embedded struct) aliases a
//     same-typed sibling's address and yields ErrAmbiguousFieldPtr.
//   - A pointer to a promoted (nested) field of an embedded struct is not a top-level field and yields
//     a not-found error.
//
// Refer to such fields by name (NamedFieldOf) or index (IndexedFieldOf) instead.
func FieldPtrOfE[StructType any](probeStructPtr *StructType, probeFieldPtr any) (FieldRefOf[StructType], error) {
	probeStructType := reflect.TypeFor[StructType]()
	if probeStructType.Kind() != reflect.Struct {
		return nil, ErrNotAStruct{Actual: probeStructType}
	}
	probeFieldPtrValue := reflect.ValueOf(probeFieldPtr)
	if probeFieldPtrValue.Kind() != reflect.Pointer || probeFieldPtrValue.IsNil() {
		return nil, ErrNotAFieldPointer{Actual: reflect.TypeOf(probeFieldPtr)}
	}

	probeValue := reflect.ValueOf(probeStructPtr).Elem()
	// Compare address + static pointer type rather than using Interface(): this keeps the
	// type-safety (a *Inner can't match a *int at the same offset) while also working for
	// unexported fields, on which Value.Interface() would panic.
	targetPtr := probeFieldPtrValue.Pointer()
	targetType := probeFieldPtrValue.Type()

	var matches []int
	for i := 0; i < probeValue.NumField(); i++ {
		fieldAddr := probeValue.Field(i).Addr()
		if fieldAddr.Pointer() == targetPtr && fieldAddr.Type() == targetType {
			matches = append(matches, i)
		}
	}

	switch len(matches) {
	case 0:
		return nil, fmt.Errorf("struct %s does not have field with pointer %v", probeStructType.String(), probeFieldPtr)
	case 1:
		return newFieldRef[StructType](probeValue.Type().Field(matches[0])), nil
	default:
		names := make([]string, len(matches))
		for i, idx := range matches {
			names[i] = probeValue.Type().Field(idx).Name
		}
		return nil, ErrAmbiguousFieldPtr{StructType: probeStructType, Fields: names}
	}
}

// FieldPtrOf returns a reference to a field in a struct type by pointer to the field in probe struct object.
// Panics if the type is not a struct, the field is not found, or the pointer is ambiguous.
//
// Only top-level fields can be referenced by pointer (see FieldPtrOfE): pointers to zero-size fields
// are ambiguous and pointers to promoted/nested fields are not found. Use NamedFieldOf /
// IndexedFieldOf for such fields instead.
func FieldPtrOf[StructType any](probeStructPtr *StructType, probeFieldPtr any) FieldRefOf[StructType] {
	ref, err := FieldPtrOfE(probeStructPtr, probeFieldPtr)
	if err != nil {
		panic(err)
	}
	return ref
}
