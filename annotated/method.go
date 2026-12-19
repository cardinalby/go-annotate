package annotated

import (
	"reflect"

	"github.com/cardinalby/go-annotate/internal/registry"
)

// MethodTarget is a method as an annotation target. Get one with Method or ReflectMethod.
//
// Annotations belong to the method of the type that declares it:
//   - A value-receiver method is the same target for T and *T.
//   - A method promoted from an embedded type (not an interface) is the same target as the
//     method of the embedded type. For `type Outer struct{ Inner }`, Outer.Save and Inner.Save
//     are the same target (unless Outer declares its own Save).
//   - An interface method is a target of its own: it is not connected to the methods of the types
//     that implement the interface, nor to the same method of an interface that embeds it.
//   - A method that a struct gets from an embedded interface belongs to the struct. For
//     `type Logged struct{ io.Reader }`, Logged.Read is a target of its own, not io.Reader.Read.
//   - All instantiations of a generic type have the same method targets: Box[int].Get and
//     Box[string].Get are the same target. Recv is the instantiation the target was got for.
//
// Promoted methods are found by a detail of the gc compiler (it marks the code it generates for
// a promoted method). If a future compiler changes it, promoted methods become targets of their
// own: Outer.Save then does not see the annotations of Inner.Save. It never connects unrelated
// methods.
type MethodTarget struct {
	recv   reflect.Type
	method reflect.Method
}

// Method returns the target for the method given by the method expression methodExpr: of a
// concrete type (User.Save, (*User).Delete) or of an interface (Repository.Find).
// Panics if methodExpr is not a method expression of a named type, for example if it is a plain
// function or a bound method value (user.Save), or if it names an unexported method of a
// concrete type.
//
//	route, ok := annotated.Method((*UserAPI).Get).GetOne[RouteAnnotation]()
func Method(methodExpr any) MethodTarget {
	recv, name, err := registry.MethodExprRecv(methodExpr)
	if err != nil {
		panic("annotated: " + err.Error())
	}
	t, _ := ReflectMethod(recv, name)
	return t
}

// ReflectMethod returns the target for the method name of recv, a concrete type or an interface.
// It reports false if recv has no such method. To find the annotated methods of a type, loop over
// the methods of the type and call ReflectMethod for each:
//
//	t := reflect.TypeOf(api) // api is a *UserAPI: the method set of *T has all methods
//	for i := range t.NumMethod() {
//		m, _ := annotated.ReflectMethod(t, t.Method(i).Name)
//		if route, ok := m.GetOne[RouteAnnotation](); ok { ... }
//	}
//
// Or find the method of a gRPC call in an interceptor:
//
//	// info is a grpc.UnaryServerInfo; FullMethod is "/pkg.Service/Method"
//	name := info.FullMethod[strings.LastIndex(info.FullMethod, "/")+1:]
//	m, _ := annotated.ReflectMethod(reflect.TypeOf(info.Server), name)
//	role, ok := m.GetOne[RoleAnnotation]()
func ReflectMethod(recv reflect.Type, name string) (MethodTarget, bool) {
	declaring, m, ok := registry.ResolveMethod(recv, name)
	if !ok {
		return MethodTarget{}, false
	}
	return MethodTarget{recv: declaring, method: m}, true
}

// Recv returns the type that declares the method: an interface type for an interface method;
// otherwise T for a value-receiver method and *T for a pointer-receiver method.
func (t MethodTarget) Recv() reflect.Type {
	return t.recv
}

// Method returns the method as reflect describes it for Recv. For an interface method its Func is
// invalid and its Type has no receiver parameter.
func (t MethodTarget) Method() reflect.Method {
	return t.method
}

func (t MethodTarget) annotations() []any {
	return registry.Global.MethodAnnotations(t.recv, t.method.Name)
}

// GetOne returns the first annotation of type A of the method and true, or the zero value and
// false if there is none. If A is an interface, it returns the first annotation that implements
// it. The order is the order in which the annotations were added.
//
//	route, ok := annotated.Method((*UserAPI).Get).GetOne[RouteAnnotation]()
func (t MethodTarget) GetOne[A any]() (A, bool) {
	return registry.FirstOf[A](t.annotations())
}

// GetAll returns the annotations of type A of the method, in the order in which they were added.
// If A is an interface, it returns the annotations that implement it: GetAll[any] returns all
// annotations. The result is a new slice.
func (t MethodTarget) GetAll[A any]() []A {
	return registry.AllOf[A](t.annotations())
}

// Has reports whether the method has an annotation of type A (or, if A is an interface, an
// annotation that implements it).
//
//	if annotated.Method((*UserAPI).Get).Has[RouteAnnotation]() { ... }
func (t MethodTarget) Has[A any]() bool {
	return registry.HasOf[A](t.annotations())
}
