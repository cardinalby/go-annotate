package annotate

import (
	"fmt"

	"github.com/cardinalby/go-annotate/annotated"
	"github.com/cardinalby/go-annotate/internal/registry"
)

// Method adds the annotations to the method given by the method expression methodExpr and
// returns the target of the method. It is the only way to annotate methods. methodExpr names an
// exported method of a concrete type (User.Save, (*User).Delete) or a method of an interface
// (Repository.Find).
//
//	var _ = annotate.Method((*UserAPI).Get, RouteAnnotation{Pattern: "GET /users/{id}"})
//
// A method promoted from an embedded struct belongs to the type that declares it (see
// annotated.MethodTarget): the annotations are seen by every type that embeds it.
//
// A method of a generic type may be named through any instantiation, for example
// (*Page[any]).Next: the annotations are for the method of all instantiations. See "Generic
// types" in the package doc.
//
// Method panics if: methodExpr is not a method expression of a named type (for example a plain
// function or a bound method value user.Save); it names an unexported method of a concrete type
// (reflect does not list them); an annotation is nil or a pointer; an add hook of an annotation
// returns an error; or an annotation type that is not Repeatable would be on the method more than
// once.
func Method(methodExpr any, annotations ...AnyMethodAnnotation) annotated.MethodTarget {
	recv, name, err := registry.MethodExprRecv(methodExpr)
	if err != nil {
		panic("annotate: " + err.Error())
	}
	target, ok := annotated.ReflectMethod(recv, name)
	if !ok {
		// should never happen: MethodExprRecv has checked that recv has the method
		panic(fmt.Sprintf("annotate: method %s not found in %s", name, recv))
	}
	add(registry.Global, registry.MethodTarget(target.Recv(), target.Method()), sliceOfAny(annotations))
	return target
}
