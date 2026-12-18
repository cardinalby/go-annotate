package annotate

import (
	"fmt"

	"github.com/cardinalby/go-annotate/annotated"
	"github.com/cardinalby/go-annotate/internal/registry"
	"github.com/cardinalby/go-fieldsx"
)

// Field adds the annotations to the struct field referenced by ref and returns the target of the
// field. Use it for a field found at run time, or for a field of a struct declared in another
// package; annotate the fields of your own struct with Struct.
//
//	ref, _ := fieldsx.ByName(reflect.TypeOf(user), "Name")
//	annotate.Field(ref, ColumnAnnotation{Name: "name"})
//
// A field promoted from an embedded struct belongs to the struct that declares it (see
// annotated.FieldTarget): the annotations are seen by every struct that embeds it.
//
// Field panics if: ref is nil; ref is a field of a nested struct reached through a field that is
// not embedded (User.Address.City: annotate City as a field of Address instead); an annotation is
// nil or a pointer; an add hook of an annotation returns an error; or an annotation type that is
// not Repeatable would be on the field more than once.
func Field(ref fieldsx.Ref, annotations ...AnyFieldAnnotation) annotated.FieldTarget {
	if ref == nil {
		panic("annotate: Field needs a fieldsx.Ref, got nil")
	}
	checkNotNested(ref)
	target := annotated.Field(ref)
	add(registry.Global, registry.FieldTarget(target.Ref()), sliceOfAny(annotations))
	return target
}

// checkNotNested panics if ref is a field of a nested struct reached through a field that is not
// embedded. Readers of ref.StructType() (reflect.VisibleFields, TypeTarget.IterateFieldsWith) do
// not see such a field, so annotating it "through" the outer struct would be misleading: it
// would annotate the nested struct for all its uses.
func checkNotNested(ref fieldsx.Ref) {
	via, ok := registry.NotEmbeddedOnPath(ref)
	if !ok {
		return
	}
	declaring := registry.DeclaringField(ref)
	path := ref.StructType().String()
	for _, step := range ref.Unnest() {
		path += "." + step.Field().Name
	}
	panic(fmt.Sprintf(
		"annotate: field %s belongs to the nested struct %s, because the field %s is not embedded; "+
			"readers of %s do not see it: annotate %s as a field of %s",
		path, declaring.StructType(), via.Field().Name,
		ref.StructType(), declaring.Field().Name, declaring.StructType()))
}
