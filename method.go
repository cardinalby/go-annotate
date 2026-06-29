package annotate

import (
	"fmt"
	"reflect"

	"cardinalby/go-annotate/internal/reflectx"
)

type MethodHandle interface {
	TargetHandle
	Add(annotations ...methodAnnotationInterface)
}

// Method returns a handle to the method given by the method-expression methodExpr, used to
// annotate it (it can also read annotations, but you would use ReflectMethod instead.
// methodExpr may target a concrete type (User.Save, (*User).Delete) or an interface (SomeInterface.Read).
// Panics if methodExpr is not a method expression of a named type (a plain function or a bound
// method value)
//
//	annotate.Method(User.Save).Add(TxAnnotation{})
func Method(methodExpr any) MethodHandle {
	recv, m, err := reflectx.MethodFromExpr(methodExpr)
	if err != nil {
		panic("annotate: " + err.Error())
	}
	return methodHandle{recv: recv, method: m}
}

// ReflectMethod is the reflect-based form of Method: it returns a handle to the method named name
// of recv. recv may be a concrete type or an interface (named or anonymous).
// Supposed to be used for reading annotations for the method.
// Returns an error if recv has no such method.
//
//	it := reflect.TypeOf(user) // or reflect.TypeFor[SomeInterface]()
//	for i := 0; i < it.NumMethod(); i++ {
//		h, _ := annotate.ReflectMethod(it, it.Method(i).Name)
//		anns := annotate.GetAll(h)
//	}
func ReflectMethod(recv reflect.Type, name string) (MethodHandle, error) {
	canonical := reflectx.CanonicalRecv(recv, name)
	m, ok := canonical.MethodByName(name)
	if !ok {
		return nil, fmt.Errorf("annotate: %s has no method %q", recv, name)
	}
	return methodHandle{recv: canonical, method: m}, nil
}

// methodKey is the comparable identity of a method target: its canonical receiver and name.
type methodKey struct {
	recv reflect.Type
	name string
}

type methodHandle struct {
	recv   reflect.Type
	method reflect.Method
}

func (h methodHandle) target() target {
	return target{
		key:    methodKey{recv: h.recv, name: h.method.Name},
		method: &h.method,
		desc:   "method " + h.recv.String() + "." + h.method.Name,
	}
}

func (h methodHandle) Add(annotations ...methodAnnotationInterface) {
	globalRegistry.add(h.target(), sliceOfAny(annotations))
}

func (h methodHandle) GetAll() []any {
	return globalRegistry.getAll(h.target().key)
}

func (h methodHandle) GetByReflectType(aType reflect.Type) []any {
	return globalRegistry.getByType(h.target().key, aType)
}
