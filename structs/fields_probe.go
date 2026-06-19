package structs

// FieldsProbe is a helper for creating references to StructType struct fields
type FieldsProbe[StructType any] struct {
	V *StructType
}

// NewFieldsProbe creates a new FieldsProbe for the given struct value. It can be used to create references to fields in
// the struct
func NewFieldsProbe[StructType any]() FieldsProbe[StructType] {
	return FieldsProbe[StructType]{V: new(StructType)}
}

// Name returns a reference to a named field in the struct type. Panics if the field does not exist or the type
// is not a struct
func (p FieldsProbe[StructType]) Name(fieldName string) FieldRefOf[StructType] {
	return NamedFieldOf[StructType](fieldName)
}

// NameE returns a reference to a named field in the struct type or error if the field does not exist
func (p FieldsProbe[StructType]) NameE(fieldName string) (FieldRefOf[StructType], error) {
	return NamedFieldOfE[StructType](fieldName)
}

// Ptr returns a reference to a field in the struct type by pointer to the field in V.
// Panics if the field is not found or the pointer is ambiguous (see FieldPtrOf: zero-size and
// embedded first fields cannot be referenced by pointer — use Name / Index instead).
func (p FieldsProbe[StructType]) Ptr(probeFieldPtr any) FieldRefOf[StructType] {
	return FieldPtrOf(p.V, probeFieldPtr)
}

// PtrE returns a reference to a field in the struct type by pointer to the field in V, or an error
// if the field is not found or the pointer is ambiguous (see FieldPtrOfE).
func (p FieldsProbe[StructType]) PtrE(probeFieldPtr any) (FieldRefOf[StructType], error) {
	return FieldPtrOfE(p.V, probeFieldPtr)
}

// Index returns a reference to a field in the struct type by its index
func (p FieldsProbe[StructType]) Index(fieldIndex int) FieldRefOf[StructType] {
	return IndexedFieldOf[StructType](fieldIndex)
}

// IndexE returns a reference to a field in the struct type by its index or error if the index is out of bounds
func (p FieldsProbe[StructType]) IndexE(fieldIndex int) (FieldRefOf[StructType], error) {
	return IndexedFieldOfE[StructType](fieldIndex)
}
