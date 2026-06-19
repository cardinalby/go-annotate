package annotate

import "cardinalby/go-annotate/structs"

// FieldAnnotationsBuilder records, in order, the annotations to apply to the fields of StructType.
// It is passed to the StructFields callback; its Add* methods append entries that StructFields later
// consumes, panicking if a field is referenced more than once.
type FieldAnnotationsBuilder[StructType any] struct {
	// P is a zero-value probe of StructType, used to reference fields by pointer via AddPtr(&b.P.Field, ...)
	P       StructType
	entries []FieldAnnotationsOf[StructType, Annotation]
}

// Add records the given annotations for the field identified by fieldRef (build one with the structs
// package: NamedFieldOf, IndexedFieldOf, or FieldPtrOf).
func (b *FieldAnnotationsBuilder[StructType]) Add(
	fieldRef structs.FieldRefOf[StructType],
	annotations ...Annotation,
) *FieldAnnotationsBuilder[StructType] {
	b.entries = append(b.entries, FieldAnnotationsOf[StructType, Annotation]{
		FieldRef:    fieldRef,
		Annotations: annotations,
	})
	return b
}

// AddPtr records the given annotations for the field that probeFieldPtr points to within P (e.g.
// b.AddPtr(&b.P.Name, ...)). It panics if the pointer does not identify a single top-level field of
// StructType (see structs.FieldPtrOf).
func (b *FieldAnnotationsBuilder[StructType]) AddPtr(
	probeFieldPtr any,
	annotations ...Annotation,
) *FieldAnnotationsBuilder[StructType] {
	b.entries = append(b.entries, FieldAnnotationsOf[StructType, Annotation]{
		FieldRef:    structs.FieldPtrOf(&b.P, probeFieldPtr),
		Annotations: annotations,
	})
	return b
}

// AddName records the given annotations for the field of StructType with the given name. It panics if
// no such field exists (see structs.NamedFieldOf).
func (b *FieldAnnotationsBuilder[StructType]) AddName(
	fieldName string,
	annotations ...Annotation,
) *FieldAnnotationsBuilder[StructType] {
	b.entries = append(b.entries, FieldAnnotationsOf[StructType, Annotation]{
		FieldRef:    structs.NamedFieldOf[StructType](fieldName),
		Annotations: annotations,
	})
	return b
}

// AddIndex records the given annotations for the top-level field of StructType at the given ordinal
// index. It panics if the index is out of range (see structs.IndexedFieldOf).
func (b *FieldAnnotationsBuilder[StructType]) AddIndex(
	fieldIndex int,
	annotations ...Annotation,
) *FieldAnnotationsBuilder[StructType] {
	b.entries = append(b.entries, FieldAnnotationsOf[StructType, Annotation]{
		FieldRef:    structs.IndexedFieldOf[StructType](fieldIndex),
		Annotations: annotations,
	})
	return b
}

// Apply applies the recorded annotations to the given registry, panicking if any field is annotated more than once
func (b *FieldAnnotationsBuilder[StructType]) Apply(registry *Registry) {
	// todo
}

// ApplyG applies the recorded annotations to the global registry, panicking if any field is annotated more than once
func (b *FieldAnnotationsBuilder[StructType]) ApplyG() {
	b.Apply(globalRegistry)
}
