package annotate

import (
	"github.com/cardinalby/go-fieldsx"
)

// FieldsOf returns an accessor for annotating the fields of StructT by pointer, name or index.
// Reference fields by pointer through the accessor's probe struct P.
//
//	sf := annotate.StructFields[User]()
//	sf.Ptr(&sf.P.Name, MaxLenAnnotation{Max: 36})
//	sf.Name("Age", PositiveAnnotation{})
func FieldsOf[StructT any]() *FieldsAccessor[StructT] {
	return &FieldsAccessor[StructT]{}
}

// FieldsAccessor annotates the fields of StructT. P is a probe struct instance whose field
// pointers identify fields for the Ptr method. Always obtain it via FieldsOf.
type FieldsAccessor[StructT any] struct {
	// P is the probe struct instance; take addresses of its fields for Ptr.
	P StructT
}

// Ptr applies annotations to the field that probeFieldPtr points to within the probe struct P.
// Panics if probeFieldPtr does not point to a field of P, or if the match is ambiguous (e.g. an
// embedded struct that aliases its offset-0 field, or zero-length fields sharing an address).
// Also panics if the field was already annotated or an annotation is not allowed on it.
//
//	sf := annotate.StructFields[User]()
//	sf.Ptr(&sf.P.Name, MaxLenAnnotation{Max: 36})
func (h *FieldsAccessor[StructT]) Ptr(probeFieldPtr any, annotations ...fieldAnnotationInterface) {
	ref, err := fieldsx.ByPtrFor(&h.P, probeFieldPtr)
	if err != nil {
		panic(err)
	}
	fieldHandle{ref: ref}.Add(annotations...)
}

// Name applies annotations to the field of StructT with the given name.
// Panics if StructT has no field named fieldName, if the field was already annotated, or if an
// annotation is not allowed on it.
//
//	annotate.StructFields[User]().Name("Age", PositiveAnnotation{})
func (h *FieldsAccessor[StructT]) Name(fieldName string, annotations ...fieldAnnotationInterface) {
	h.addByRef(fieldsx.ByNameFor[StructT](fieldName))(annotations...)
}

// Index applies annotations to the field of StructT at the given top-level index.
// Panics if fieldIndex is out of range for StructT, if the field was already annotated, or if an
// annotation is not allowed on it.
//
//	annotate.StructFields[User]().Index(0, DbColumnAnnotation{Name: "id"})
func (h *FieldsAccessor[StructT]) Index(fieldIndex int, annotations ...fieldAnnotationInterface) {
	h.addByRef(fieldsx.ByIndexFor[StructT](fieldIndex))(annotations...)
}

// Indexes applies annotations to the (possibly nested) field of StructT at the given index path.
// Note that nested fields are not listed by OwnRefs.
// Panics if path is not a valid field index path for StructT, if the field was already annotated,
// or if an annotation is not allowed on it.
//
//	annotate.StructFields[Outer].Indexes([]int{0, 1}, SomeAnnotation{})
func (h *FieldsAccessor[StructT]) Indexes(path []int, annotations ...fieldAnnotationInterface) {
	h.addByRef(fieldsx.ByIndexFor[StructT](path...))(annotations...)
}

// addByRef panics if ref construction failed, otherwise returns a function that applies
// annotations to the referenced field.
func (h *FieldsAccessor[StructT]) addByRef(
	ref fieldsx.RefFor[StructT], err error,
) func(annotations ...fieldAnnotationInterface) {
	if err != nil {
		panic(err)
	}
	return fieldHandle{ref: ref}.Add
}
