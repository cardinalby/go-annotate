package annotate

import (
	"fmt"
	"reflect"

	"github.com/cardinalby/go-annotate/annotated"
	"github.com/cardinalby/go-annotate/internal/registry"
)

// Method adds the annotations to the method given by the method expression methodExpr and
// returns the target of the method. methodExpr names an exported method of a concrete type
// (User.Save, (*User).Delete) or a method of an interface (Repository.Find). For the methods of
// your own struct, Struct annotates them together with the struct.
//
//	var _ = annotate.Method(Repository.Find, RouteAnnotation{Path: "/items/{id}"})
//
// A method promoted from an embedded struct belongs to the type that declares it (see
// annotated.MethodTarget): the annotations are seen by every type that embeds it.
//
// Method panics if: methodExpr is not a method expression of a named type (for example a plain
// function or a bound method value user.Save); it names an unexported method of a concrete type
// (reflect does not list them); an annotation is nil or a pointer; an add hook of an annotation
// returns an error; or an annotation type that is not Repeatable would be on the method more than
// once.
func Method(methodExpr any, annotations ...AnyMethodAnnotation) annotated.MethodTarget {
	recv, name := methodExprRecv(methodExpr)
	target := resolveMethod(recv, name)
	addToMethod(target, annotations)
	return target
}

// methodExprRecv returns the receiver type of the method expression as it is written, and the
// method name. Panics if methodExpr is not a method expression of a named type.
func methodExprRecv(methodExpr any) (reflect.Type, string) {
	recv, name, err := registry.MethodExprRecv(methodExpr)
	if err != nil {
		panic("annotate: " + err.Error())
	}
	return recv, name
}

// resolveMethod returns the target of the method name of recv.
func resolveMethod(recv reflect.Type, name string) annotated.MethodTarget {
	target, ok := annotated.ReflectMethod(recv, name)
	if !ok {
		// should never happen: methodExprRecv has checked that recv has the method
		panic(fmt.Sprintf("annotate: method %s not found in %s", name, recv))
	}
	return target
}

// addToMethod adds the annotations to the method target.
func addToMethod(target annotated.MethodTarget, annotations []AnyMethodAnnotation) {
	add(registry.Global, registry.MethodTarget(target.Recv(), target.Method()), sliceOfAny(annotations))
}
