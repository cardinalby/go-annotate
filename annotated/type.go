package annotated

import (
	"iter"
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
// it points to. Only a named pointer type (type P *User) is a target of its own. Each
// instantiation of a generic type is a target of its own.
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
	return registry.Global.Annotations(registry.TypeKey(t.t))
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

// IterateFieldsWith returns an iterator over the fields of the struct type that have an
// annotation of type A (or, if A is an interface, an annotation that implements it), together
// with that annotation. A field with several such annotations is yielded once for each of them.
//
// The fields are the ones of reflect.VisibleFields, in the same order: the fields of the struct
// and the promoted fields of its embedded structs. The Index of a yielded field is its path in
// this struct type, so it can be used with reflect.Value.FieldByIndex. If the type is not a
// struct, nothing is yielded.
//
//	v := reflect.ValueOf(user)
//	for field, validator := range annotated.ReflectType(v.Type()).IterateFieldsWith[Validator]() {
//		err := validator.Validate(v.FieldByIndex(field.Index).Interface())
//	}
func (t TypeTarget) IterateFieldsWith[A any]() iter.Seq2[reflect.StructField, A] {
	return func(yield func(reflect.StructField, A) bool) {
		for _, f := range registry.VisibleFields(t.t) {
			for _, a := range registry.Global.Annotations(f.Key) {
				if typed, ok := a.(A); ok {
					if !yield(f.Field, typed) {
						return
					}
				}
			}
		}
	}
}

// IterateMethodsWith returns an iterator over the methods of the type that have an annotation of
// type A (or, if A is an interface, an annotation that implements it), together with that
// annotation. A method with several such annotations is yielded once for each of them. Use it to
// find the methods to call through reflect, for example the handlers of a controller.
//
// The methods are the method set of *T (for an interface type, of T itself), in the order of
// reflect: sorted by name. So the value-receiver and the pointer-receiver methods are both
// yielded, and so are the methods promoted from embedded types, with the annotations of the
// method of the type that declares them. Only exported methods are listed for a concrete type.
//
// A yielded method is described for *T: its Func takes a *T receiver and its Index is the index
// in the method set of *T. Call it on a pointer:
//
//	v := reflect.ValueOf(api) // api is a *UserAPI
//	for m, route := range annotated.ReflectType(v.Type()).IterateMethodsWith[Route]() {
//		handler := v.Method(m.Index) // or v.MethodByName(m.Name)
//		mux.Handle(route.Pattern, makeHandler(handler))
//	}
func (t TypeTarget) IterateMethodsWith[A any]() iter.Seq2[reflect.Method, A] {
	return func(yield func(reflect.Method, A) bool) {
		for _, m := range registry.MethodSet(t.t) {
			for _, a := range registry.Global.Annotations(m.Key) {
				if typed, ok := a.(A); ok {
					if !yield(m.Method, typed) {
						return
					}
				}
			}
		}
	}
}
