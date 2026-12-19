package annotated

import (
	"reflect"

	"github.com/cardinalby/go-annotate/internal/registry"
	"github.com/cardinalby/go-fieldsx"
)

// FieldTarget is a struct field as an annotation target. Get one with Field or ReflectField.
//
// Annotations belong to the field of the struct that declares it, like struct tags. A promoted
// field of an embedded struct, or a field of a nested struct, is the same target as that field
// in its own struct: for
//
//	type Inner struct{ B int }
//	type Outer struct{ Inner }
//
// Outer.B and Inner.B are the same target.
//
// All instantiations of a generic struct have the same field targets: Box[int].V and
// Box[string].V are the same target. StructType is the instantiation the target was got for.
type FieldTarget struct {
	// ref always points to the field in the struct that declares it
	ref fieldsx.Ref
}

// Field returns the target for the struct field referenced by ref.
//
//	refs, _ := fieldsx.Refs(reflect.TypeOf(user))
//	for ref := range refs {
//		col, ok := annotated.Field(ref).GetOne[ColumnAnnotation]()
//	}
func Field(ref fieldsx.Ref) FieldTarget {
	return FieldTarget{ref: registry.DeclaringField(ref)}
}

// ReflectField returns the target for the field f of structType, where f was got from structType
// (or from a pointer to it): by Field, FieldByName, reflect.VisibleFields, etc. It reports false
// if structType is not a struct or f is not its field. Loop over reflect.VisibleFields to find
// the annotated fields of a struct type, including the promoted ones:
//
//	t := reflect.TypeOf(user)
//	for _, field := range reflect.VisibleFields(t) {
//		f, _ := annotated.ReflectField(t, field)
//		col, ok := f.GetOne[ColumnAnnotation]()
//	}
func ReflectField(structType reflect.Type, f reflect.StructField) (FieldTarget, bool) {
	ref, ok := registry.FieldOf(structType, f)
	return FieldTarget{ref: ref}, ok
}

// StructType returns the struct type that declares the field.
func (t FieldTarget) StructType() reflect.Type {
	if t.ref == nil {
		return nil
	}
	return t.ref.StructType()
}

// Field returns the field as reflect describes it for StructType.
func (t FieldTarget) Field() reflect.StructField {
	if t.ref == nil {
		return reflect.StructField{}
	}
	return t.ref.Field()
}

// Ref returns the fieldsx reference to the field in the struct that declares it.
func (t FieldTarget) Ref() fieldsx.Ref {
	return t.ref
}

func (t FieldTarget) annotations() []any {
	if t.ref == nil {
		return nil
	}
	return registry.Global.FieldAnnotations(t.ref)
}

// GetOne returns the first annotation of type A of the field and true, or the zero value and
// false if there is none. If A is an interface, it returns the first annotation that implements
// it. The order is the order in which the annotations were added.
//
//	col, ok := annotated.Field(ref).GetOne[ColumnAnnotation]()
func (t FieldTarget) GetOne[A any]() (A, bool) {
	return registry.FirstOf[A](t.annotations())
}

// GetAll returns the annotations of type A of the field, in the order in which they were added.
// If A is an interface, it returns the annotations that implement it: GetAll[any] returns all
// annotations. The result is a new slice.
//
//	validators := annotated.Field(ref).GetAll[Validator]()
func (t FieldTarget) GetAll[A any]() []A {
	return registry.AllOf[A](t.annotations())
}

// Has reports whether the field has an annotation of type A (or, if A is an interface, an
// annotation that implements it).
//
//	if annotated.Field(ref).Has[RequiredAnnotation]() { ... }
func (t FieldTarget) Has[A any]() bool {
	return registry.HasOf[A](t.annotations())
}
