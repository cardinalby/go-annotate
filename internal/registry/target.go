package registry

import (
	"fmt"
	"reflect"

	"github.com/cardinalby/go-fieldsx"
)

// Kind is the kind of an annotation target.
type Kind uint8

const (
	KindType Kind = iota + 1
	KindField
	KindMethod
)

// Target is an annotation target: a type, a struct field or a method. Make it with TypeTarget,
// FieldTarget or MethodTarget.
type Target struct {
	Kind Kind
	// Key is the comparable identity of the target: its key in the registry.
	Key any
	// Type is set for KindType. It is never an unnamed pointer type.
	Type reflect.Type
	// Field is set for KindField. It points to the field in the struct that declares it.
	Field fieldsx.Ref
	// Recv is set for KindMethod: the type that declares the method.
	Recv reflect.Type
	// Method is set for KindMethod: the method as reflect describes it for Recv.
	Method reflect.Method
}

// TypeTarget returns the target of the type t. t must be a result of DerefType.
func TypeTarget(t reflect.Type) Target {
	return Target{Kind: KindType, Key: TypeKey(t), Type: t}
}

// FieldTarget returns the target of the field ref. ref must be a result of DeclaringField or
// FieldOf.
func FieldTarget(ref fieldsx.Ref) Target {
	return Target{Kind: KindField, Key: FieldKey(ref), Field: ref}
}

// MethodTarget returns the target of the method m declared by recv. recv and m must be a result
// of ResolveMethod.
func MethodTarget(recv reflect.Type, m reflect.Method) Target {
	return Target{Kind: KindMethod, Key: MethodKey(recv, m.Name), Recv: recv, Method: m}
}

// String describes the target for panic messages, for example `field models.User.Name`.
func (t Target) String() string {
	switch t.Kind {
	case KindType:
		return "type " + t.Type.String()
	case KindField:
		return "field " + t.Field.StructType().String() + "." + t.Field.Field().Name
	case KindMethod:
		return "method " + t.Recv.String() + "." + t.Method.Name
	}
	return fmt.Sprint(t.Key)
}

// TypeKey returns the registry key of the type target t.
func TypeKey(t reflect.Type) any {
	return t
}

// FieldKey returns the registry key of the field target ref. ref must not be nil.
func FieldKey(ref fieldsx.Ref) any {
	return ref.Key()
}

// MethodKey returns the registry key of the method target: the type that declares the method
// and the method name.
func MethodKey(recv reflect.Type, name string) any {
	return methodKey{recv: recv, name: name}
}

// methodKey is the comparable identity of a method: a type and a method name.
type methodKey struct {
	recv reflect.Type
	name string
}
