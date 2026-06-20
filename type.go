package annotate

import (
	"reflect"
)

// Type returns a handle to the type T, used to annotate it or read its annotations.
//
//	annotate.Type[User]().Add(DbAnnotation{Table: "users"})
//	dbs := annotate.Get[DbAnnotation](annotate.Type[User]())
func Type[T any]() TargetHandle {
	return typeHandle{t: reflect.TypeFor[T]()}
}

// ReflectType is the reflect-based form of Type: it returns a handle to the type t.
//
//	all := annotate.ReflectType(reflect.TypeOf(user)).GetAll()
func ReflectType(t reflect.Type) TargetHandle {
	return typeHandle{t: t}
}

type typeHandle struct {
	t reflect.Type
}

func (h typeHandle) target() target {
	return target{
		key:          h.t,
		kind:         TargetKindType,
		restrictType: h.t,
		desc:         "type " + h.t.String(),
	}
}

func (h typeHandle) Add(annotations ...Annotation) {
	globalRegistry.add(h.target(), annotations...)
}

func (h typeHandle) GetAll() []Annotation {
	return globalRegistry.getAll(h.t)
}

func (h typeHandle) GetByReflectType(aType reflect.Type) []Annotation {
	return globalRegistry.getByType(h.t, aType)
}
