package annotate

import (
	"reflect"
)

type TypeHandle interface {
	TargetHandle

	// Add applies the annotations to the target. It may be called only once per target
	// (do it in an init function). Panics if: called a second time for the same target;
	// any annotation is nil; an annotation's config disallows the target's kind or type;
	// or a non-repeatable annotation type is supplied more than once.
	Add(annotations ...typeAnnotationInterface)
}

// Type returns a handle to the type T, used to annotate it or read its annotations.
//
//	annotate.Type[User]().Add(DbAnnotation{Table: "users"})
//	dbs := annotate.Get[DbAnnotation](annotate.Type[User]())
func Type[T any]() TypeHandle {
	return typeHandle{t: reflect.TypeFor[T]()}
}

// ReflectType is the reflect-based form of Type: it returns a handle to the type t.
//
//	all := annotate.ReflectType(reflect.TypeOf(user)).GetAll()
func ReflectType(t reflect.Type) TypeHandle {
	return typeHandle{t: t}
}

type typeHandle struct {
	t reflect.Type
}

func (h typeHandle) target() target {
	return target{
		key:  h.t,
		typ:  h.t,
		desc: "type " + h.t.String(),
	}
}

func (h typeHandle) Add(annotations ...typeAnnotationInterface) {
	globalRegistry.add(h.target(), sliceOfAny(annotations))
}

func (h typeHandle) GetAll() []any {
	return globalRegistry.getAll(h.t)
}

func (h typeHandle) GetByReflectType(aType reflect.Type) []any {
	return globalRegistry.getByType(h.t, aType)
}
