package annotate

import (
	"fmt"
	"reflect"

	"github.com/cardinalby/go-annotate/annotated"
	"github.com/cardinalby/go-annotate/internal/registry"
	"github.com/cardinalby/go-fieldsx"
)

// Struct annotates the struct type S, its fields and its methods in one place. It calls fn with
// a probe (a zero value of S) and a StructAnnotator: name a field by the address of the probe's
// field, and a method by its method expression.
//
//	var _ = annotate.Struct(func(u *User, a *annotate.StructAnnotator) {
//		a.Type(orm.Table("users"))
//		a.Field(&u.Name, orm.Column("name"), validators.MaxLen(50))
//		a.Field(&u.Age, orm.Column("age"), validators.Required())
//		a.Method(User.Save, AuditAnnotation{})
//		a.Method((*User).Delete, AuditAnnotation{})
//	})
//
// A Struct call annotates only what S declares: its own fields and its own methods. Annotate the
// fields and methods that S gets from an embedded type, and the fields of a nested struct, in a
// Struct call for the type that declares them.
//
// It returns the target of S. Struct panics if S is not a struct type.
func Struct[S any](fn func(probe *S, a *StructAnnotator)) annotated.TypeTarget {
	structType := reflect.TypeFor[S]()
	if structType.Kind() != reflect.Struct {
		panic(fmt.Sprintf("annotate: Struct needs a struct type, got %s", structType))
	}
	var probe S
	fn(&probe, &StructAnnotator{structType: structType, probe: &probe})
	return annotated.ReflectType(structType)
}

// StructAnnotator adds annotations to a struct type, its fields and its methods inside a Struct
// call.
type StructAnnotator struct {
	structType reflect.Type
	// probe is the *S passed to the callback: field pointers are resolved against it
	probe any
}

// Type adds annotations to the struct type itself, with the rules of the function Type.
func (a *StructAnnotator) Type(annotations ...AnyTypeAnnotation) {
	add(registry.Global, registry.TypeTarget(a.structType), sliceOfAny(annotations))
}

// Field adds annotations to the field that fieldPtr points to in the probe, with the rules of the
// function Field.
//
// Panics if fieldPtr does not point to a field of the probe, if the match is ambiguous (for
// example fields of zero size that share an address), or if the field is not declared by S: a
// field promoted from an embedded struct (&u.Base.ID) or a field of a nested struct
// (&u.Address.City).
func (a *StructAnnotator) Field[F any](fieldPtr *F, annotations ...AnyFieldAnnotation) {
	ref, err := fieldsx.ByPtr(a.probe, fieldPtr)
	if err != nil {
		panic("annotate: " + err.Error())
	}
	checkNotNested(ref)
	if declaring := registry.DeclaringField(ref); declaring.StructType() != a.structType {
		panic(fmt.Sprintf(
			"annotate: field %s is promoted to %s from the embedded %s; "+
				"a Struct call annotates only the fields that the struct declares: "+
				"annotate %s as a field of %s",
			declaring.Field().Name, a.structType, declaring.StructType(),
			declaring.Field().Name, declaring.StructType()))
	}
	Field(ref, annotations...)
}

// Method adds annotations to the method given by the method expression methodExpr, with the
// rules of the function Method. The receiver in the expression must be the struct of this call,
// S or *S:
//
//	a.Method(User.Save, AuditAnnotation{})
//	a.Method((*User).Delete, AuditAnnotation{})
//
// A method that S gets from an embedded struct is declared by that struct, so it can not be
// annotated here. A method that S gets from an embedded interface belongs to S (see
// annotated.MethodTarget), so it can.
//
// Panics if methodExpr is not a method expression, if its receiver is not S or *S, or if the
// method is promoted from an embedded type.
func (a *StructAnnotator) Method(methodExpr any, annotations ...AnyMethodAnnotation) {
	recv, name := methodExprRecv(methodExpr)
	ptrType := reflect.PointerTo(a.structType)
	if recv != a.structType && recv != ptrType {
		panic(fmt.Sprintf(
			"annotate: method %s has receiver %s, but this Struct call is for %s; "+
				"use a method expression of %s or *%s here",
			name, recv, a.structType, a.structType, a.structType))
	}
	target := resolveMethod(recv, name)
	if declaring := target.Recv(); declaring != a.structType && declaring != ptrType {
		panic(fmt.Sprintf(
			"annotate: method %s is promoted to %s from the embedded %s; "+
				"a Struct call annotates only the methods that the struct declares: "+
				"annotate %s as a method of %s",
			name, a.structType, declaring, name, declaring))
	}
	addToMethod(target, annotations)
}
