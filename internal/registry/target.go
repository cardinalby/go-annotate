package registry

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"sync"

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
//
// All instantiations of a generic type have the same targets: Targets made from Box[int] and
// Box[string] have the same Key. Their Type, Field and Recv are of the instantiation they were
// made from: add hooks see it.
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
		return "type " + t.Type.String() + genericNote(t.Type)
	case KindField:
		st := t.Field.StructType()
		return "field " + st.String() + "." + t.Field.Field().Name + genericNote(st)
	case KindMethod:
		return "method " + t.Recv.String() + "." + t.Method.Name + genericNote(DerefType(t.Recv))
	}
	return fmt.Sprint(t.Key)
}

// genericNote returns, for an instantiation of a generic type, a note that the target is the same
// for all instantiations of the type. For other types it returns "".
func genericNote(t reflect.Type) string {
	if _, ok := TypeKey(t).(*genericType); !ok {
		return ""
	}
	s := t.String()
	return " (the same target for all instantiations of " + s[:strings.IndexByte(s, '[')] + ")"
}

// TypeKey returns the registry key of the type target t: t itself, or, for an instantiation of a
// generic type, the generic type (see genericType). So Box[int] and Box[string] are one target,
// like they have the same struct tags. nil gives nil.
func TypeKey(t reflect.Type) any {
	if t == nil {
		return nil
	}
	if cached, ok := typeKeys.Load(t); ok {
		return cached
	}
	var key any = t
	if name := t.Name(); strings.IndexByte(name, '[') >= 0 {
		key = internGeneric(genericType{
			pkgPath: t.PkgPath(),
			name:    name[:strings.IndexByte(name, '[')],
			layout:  genericLayout(t),
		})
	}
	typeKeys.Store(t, key)
	return key
}

// typeKeys caches the result of TypeKey: reflect.Type -> reflect.Type or *genericType.
var typeKeys sync.Map

// genericType is a generic type, the identity of all its instantiations. As a registry key it is
// a pointer from internGeneric: a pointer is faster to look up than a struct of strings.
//
// reflect does not report the generic type of an instantiation. Only the name shows it: reflect
// names an instantiation with its type arguments, "Box[int]". A type declared inside a generic
// function also gets them: "L[int]" is the local type L of the function instantiated with int. It
// is handled the same way: one declaration, many types.
//
// So a generic type is identified by its package path and its name without type arguments. Two
// different generic types can have the same name in one package only if they are declared inside
// functions. To keep them apart, the layout is also a part of the identity: such types are one
// generic type only if they also have the same layout.
type genericType struct {
	pkgPath string
	// name is the type name without type arguments: "Box" for "Box[int]"
	name   string
	layout string
}

var (
	genericsMu sync.Mutex
	// generics interns genericType values: genericType -> *genericType
	generics = map[genericType]*genericType{}
)

// internGeneric returns the one pointer for the generic type g.
func internGeneric(g genericType) *genericType {
	genericsMu.Lock()
	defer genericsMu.Unlock()
	p, ok := generics[g]
	if !ok {
		p = &g
		generics[g] = p
	}
	return p
}

// genericLayout describes the parts of the generic type of t that are the same in all its
// instantiations: the kind; for a struct, the names, tags and embedding of its fields; and the
// names of the methods of *t (of t, if t is an interface). It does not have the field types: they
// can depend on the type arguments.
func genericLayout(t reflect.Type) string {
	var b strings.Builder
	b.WriteString(t.Kind().String())
	if t.Kind() == reflect.Struct {
		for f := range t.Fields() {
			b.WriteString(";")
			if f.Anonymous {
				b.WriteString("embedded ")
			}
			b.WriteString(f.Name)
			if f.Tag != "" {
				b.WriteString(" " + strconv.Quote(string(f.Tag)))
			}
		}
	}
	methodSet := t
	if t.Kind() != reflect.Interface {
		methodSet = reflect.PointerTo(t)
	}
	for m := range methodSet.Methods() {
		b.WriteString(";" + m.Name + "()")
	}
	return b.String()
}

// FieldKey returns the registry key of the field target ref: the key of its struct type (see
// TypeKey) and the field index. ref must be a result of DeclaringField or FieldOf.
func FieldKey(ref fieldsx.Ref) any {
	return fieldKey{owner: TypeKey(ref.StructType()), index: ref.Index()}
}

// fieldKey is the comparable identity of a field: the key of its struct type and its index.
type fieldKey struct {
	owner any
	index fieldsx.Index
}

// MethodKey returns the registry key of the method target: the key of the type that declares the
// method (see TypeKey; *T gives the key of T: a type can not have two methods with one name) and
// the method name. recv must be a result of ResolveMethod.
func MethodKey(recv reflect.Type, name string) any {
	return methodKey{owner: TypeKey(DerefType(recv)), name: name}
}

// methodKey is the comparable identity of a method: the key of a type and a method name.
type methodKey struct {
	owner any
	name  string
}
