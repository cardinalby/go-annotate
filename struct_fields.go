package annotate

import (
	"errors"
	"reflect"

	"github.com/cardinalby/go-fieldsx"
)

// StructFields returns an accessor for annotating the fields of StructT by pointer, name or index.
// Reference fields by pointer through the accessor's probe struct P.
//
//	sf := annotate.StructFields[User]()
//	sf.Ptr(&sf.P.Name, MaxLenAnnotation{Max: 36})
//	sf.Name("Age", PositiveAnnotation{})
func StructFields[StructT any]() *StructFieldsAccessor[StructT] {
	return &StructFieldsAccessor[StructT]{}
}

// StructFieldsAccessor annotates the fields of StructT. P is a probe struct instance whose field
// pointers identify fields for the Ptr method. Always obtain it via StructFields.
type StructFieldsAccessor[StructT any] struct {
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
func (h *StructFieldsAccessor[StructT]) Ptr(probeFieldPtr any, annotations ...Annotation) {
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
func (h *StructFieldsAccessor[StructT]) Name(fieldName string, annotations ...Annotation) {
	h.addByRef(fieldsx.ByNameFor[StructT](fieldName))(annotations...)
}

// Index applies annotations to the field of StructT at the given top-level index.
// Panics if fieldIndex is out of range for StructT, if the field was already annotated, or if an
// annotation is not allowed on it.
//
//	annotate.StructFields[User]().Index(0, DbColumnAnnotation{Name: "id"})
func (h *StructFieldsAccessor[StructT]) Index(fieldIndex int, annotations ...Annotation) {
	h.addByRef(fieldsx.ByIndexFor[StructT](fieldIndex))(annotations...)
}

// Indexes applies annotations to the (possibly nested) field of StructT at the given index path.
// Note that nested fields are not listed by OwnRefs.
// Panics if path is not a valid field index path for StructT, if the field was already annotated,
// or if an annotation is not allowed on it.
//
//	annotate.StructFields[Outer].Indexes([]int{0, 1}, SomeAnnotation{})
func (h *StructFieldsAccessor[StructT]) Indexes(path []int, annotations ...Annotation) {
	h.addByRef(fieldsx.ByIndexFor[StructT](path...))(annotations...)
}

// OwnRefs returns a Ref for every own (top-level) field of StructT, e.g. to iterate and read
// their annotations via Field. Returns an error if StructT is not a struct type.
//
//	refs, _ := annotate.StructFields[User]().OwnRefs()
func (h *StructFieldsAccessor[StructT]) OwnRefs() ([]fieldsx.RefFor[StructT], error) {
	structType := reflect.TypeFor[StructT]()
	if structType.Kind() != reflect.Struct {
		return nil, errors.New("reflect: Field of non-struct type " + structType.String())
	}
	numField := structType.NumField()
	res := make([]fieldsx.RefFor[StructT], 0, numField)
	for i := 0; i < numField; i++ {
		ref, err := fieldsx.ByIndexFor[StructT](i)
		if err != nil {
			// should never happen: i is always a valid field index
			return nil, err
		}
		res = append(res, ref)
	}
	return res, nil
}

// addByRef panics if ref construction failed, otherwise returns a function that applies
// annotations to the referenced field.
func (h *StructFieldsAccessor[StructT]) addByRef(
	ref fieldsx.RefFor[StructT], err error,
) func(annotations ...Annotation) {
	if err != nil {
		panic(err)
	}
	return fieldHandle{ref: ref}.Add
}
