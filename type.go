package annotate

import (
	"github.com/cardinalby/go-annotate/annotated"
	"github.com/cardinalby/go-annotate/internal/registry"
)

// Type adds the annotations to the type T and returns the target of T. It is the only way to
// annotate a type: a struct, an enum type, an interface, or a type declared in another package.
// A pointer type is the same target as the type it points to: Type[*User] annotates User.
//
//	var _ = annotate.Type[User](orm.Table("users"))
//	var _ = annotate.Type[Status](EnumAnnotation{})
//
// All instantiations of a generic type are one target: Type[Box[any]] annotates Box[int] and
// Box[string] too. See "Generic types" in the package doc.
//
// Type panics if: an annotation is nil or a pointer; an add hook of an annotation returns an
// error; or an annotation type that is not Repeatable would be on the type more than once.
func Type[T any](annotations ...AnyTypeAnnotation) annotated.TypeTarget {
	target := annotated.Type[T]()
	add(registry.Global, registry.TypeTarget(target.Type()), sliceOfAny(annotations))
	return target
}
