package annotate

import (
	"fmt"
	"reflect"

	"github.com/cardinalby/go-annotate/annotated"
	"github.com/cardinalby/go-annotate/internal/registry"
	"github.com/cardinalby/go-fieldsx"
)

// FieldsOf adds annotations to the fields of the struct type S. It is the only way to annotate
// struct fields. It calls fn with a probe (a zero value of S) and a Fields: name a field by the
// address of the probe's field.
//
//	var _ = annotate.FieldsOf(func(u *User, f *annotate.Fields) {
//		f.Add(&u.Name, orm.Column("name"), validators.MaxLen(50))
//		f.Add(&u.Age, orm.Column("age"), validators.Required())
//	})
//
// FieldsOf annotates only the fields that S declares. A field that S gets from an embedded struct
// belongs to that struct, and a field of a nested struct belongs to the nested struct: annotate
// them in a FieldsOf call for the struct that declares them. Readers see the annotations of an
// embedded struct's field also through the structs that embed it (see annotated.FieldTarget).
//
// S may be declared in another package, for example a struct made by a code generator, where you
// can not add struct tags. Only the exported fields of such a struct can be named.
//
// S may be any instantiation of a generic struct, for example Page[any]: the annotations are for
// the fields of all its instantiations. See "Generic types" in the package doc.
//
// It returns the target of S. FieldsOf panics if S is not a struct type.
func FieldsOf[S any](fn func(probe *S, f *Fields)) annotated.TypeTarget {
	structType := reflect.TypeFor[S]()
	if structType.Kind() != reflect.Struct {
		panic(fmt.Sprintf("annotate: FieldsOf needs a struct type, got %s", structType))
	}
	var probe S
	fn(&probe, &Fields{structType: structType, probe: &probe})
	return annotated.ReflectType(structType)
}

// Fields adds annotations to the fields of a struct type inside a FieldsOf call.
type Fields struct {
	structType reflect.Type
	// probe is the *S passed to the callback: field pointers are resolved against it
	probe any
}

// Add adds the annotations to the field that fieldPtr points to in the probe, after the
// annotations the field already has. It does not add a field: the fields are the ones S declares.
//
// Add panics if: fieldPtr does not point to a field of the probe, or the match is ambiguous
// (for example fields of zero size that share an address); the field is not declared by S: a
// field promoted from an embedded struct (&u.Base.ID) or a field of a nested struct
// (&u.Address.City); an annotation is nil or a pointer; an add hook of an annotation returns an
// error; or an annotation type that is not Repeatable would be on the field more than once.
func (f *Fields) Add[F any](fieldPtr *F, annotations ...AnyFieldAnnotation) {
	ref, err := fieldsx.ByPtr(f.probe, fieldPtr)
	if err != nil {
		panic("annotate: " + err.Error())
	}
	checkNotNested(ref)
	declaring := registry.DeclaringField(ref)
	if declaring.StructType() != f.structType {
		panic(fmt.Sprintf(
			"annotate: field %s is promoted to %s from the embedded %s; "+
				"FieldsOf annotates only the fields that the struct declares: "+
				"annotate %s in a FieldsOf call for %s",
			declaring.Field().Name, f.structType, declaring.StructType(),
			declaring.Field().Name, declaring.StructType()))
	}
	add(registry.Global, registry.FieldTarget(declaring), sliceOfAny(annotations))
}

// checkNotNested panics if ref is a field of a nested struct reached through a field that is not
// embedded. Readers of ref.StructType() (reflect.VisibleFields) do not see such a field, so
// annotating it "through" the outer struct would be misleading: it would annotate the nested
// struct for all its uses.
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
			"readers of %s do not see it: annotate %s in a FieldsOf call for %s",
		path, declaring.StructType(), via.Field().Name,
		ref.StructType(), declaring.Field().Name, declaring.StructType()))
}
