package structs

import (
	"fmt"
	"reflect"
)

// ErrNotAStruct is returned when a type with Kind != struct is used where a struct type is expected
type ErrNotAStruct struct {
	Actual reflect.Type
}

func (e ErrNotAStruct) Error() string {
	return fmt.Sprintf("%s is %s, expected 'struct'", e.Actual.String(), e.Actual.Kind().String())
}

// ErrUnexpectedStructType is returned when a struct value is passed to a FieldRef whose owning struct
// type differs from the value's type
type ErrUnexpectedStructType struct {
	Expected reflect.Type
	Actual   reflect.Type
}

func (e ErrUnexpectedStructType) Error() string {
	return fmt.Sprintf("expected struct type %s, got %s", e.Expected.String(), e.Actual.String())
}

// ErrNotAFieldPointer is returned when the probe field reference passed to the pointer-based
// field resolution is not a non-nil pointer
type ErrNotAFieldPointer struct {
	Actual reflect.Type
}

func (e ErrNotAFieldPointer) Error() string {
	return fmt.Sprintf("probe field reference must be a non-nil pointer to a field, got %v", e.Actual)
}

// ErrAmbiguousFieldPtr is returned when a probe field pointer cannot be resolved to a single
// field because several same-typed fields share its address. This happens with zero-size fields
// (e.g. struct{}, [0]T, including zero-size embedded structs), which occupy no memory and so
// alias a sibling's address. Use NamedFieldOf / IndexedFieldOf for such fields instead.
type ErrAmbiguousFieldPtr struct {
	StructType reflect.Type
	Fields     []string
}

func (e ErrAmbiguousFieldPtr) Error() string {
	return fmt.Sprintf(
		"field pointer is ambiguous in struct %s: it matches fields %v that share an address "+
			"(zero-size or embedded fields); refer to the field by name or index instead",
		e.StructType.String(), e.Fields,
	)
}
