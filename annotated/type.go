package annotated

import (
	"reflect"

	"github.com/cardinalby/go-annotate/internal/registry"
)

// TypeTarget is a type as an annotation target. Get one with Type or ReflectType.
type TypeTarget struct {
	t reflect.Type
}

// Type returns the target for the type T. A pointer type is the same target as the type it
// points to: Type[*User]() equals Type[User]().
//
//	db, ok := annotated.Type[User]().GetOne[DbAnnotation]()
func Type[T any]() TypeTarget {
	return ReflectType(reflect.TypeFor[T]())
}

// ReflectType returns the target for the type t. A pointer type is the same target as the type
// it points to. Only a named pointer type (type P *User) is a target of its own. All
// instantiations of a generic type are one target; Type returns the instantiation t.
//
//	all := annotated.ReflectType(reflect.TypeOf(user)).GetAll[any]()
func ReflectType(t reflect.Type) TypeTarget {
	return TypeTarget{t: registry.DerefType(t)}
}

// Type returns the type of the target. It is never an unnamed pointer type.
func (t TypeTarget) Type() reflect.Type {
	return t.t
}

func (t TypeTarget) annotations() []any {
	return registry.Global.TypeAnnotations(t.t)
}

// GetOne returns the first annotation of type A of the type and true, or the zero value and
// false if there is none. If A is an interface, it returns the first annotation that implements
// it. The order is the order in which the annotations were added (over all calls that added
// them).
//
//	db, ok := annotated.Type[User]().GetOne[DbAnnotation]()
func (t TypeTarget) GetOne[A any]() (A, bool) {
	return registry.FirstOf[A](t.annotations())
}

// GetAll returns the annotations of type A of the type, in the order in which they were added.
// If A is an interface, it returns the annotations that implement it: GetAll[any] returns all
// annotations. The result is a new slice.
//
//	validators := annotated.Type[User]().GetAll[Validator]()
func (t TypeTarget) GetAll[A any]() []A {
	return registry.AllOf[A](t.annotations())
}

// Has reports whether the type has an annotation of type A (or, if A is an interface, an
// annotation that implements it).
//
//	if annotated.Type[User]().Has[AuditedAnnotation]() { ... }
func (t TypeTarget) Has[A any]() bool {
	return registry.HasOf[A](t.annotations())
}
