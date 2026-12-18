package registry

import (
	"reflect"
	"sync"

	"github.com/cardinalby/go-annotate/internal/reflectx"
	"github.com/cardinalby/go-fieldsx"
)

// DerefType removes the unnamed pointers from t: *T is the same target as T. A named pointer type
// (type P *User) is a target of its own and stays.
func DerefType(t reflect.Type) reflect.Type {
	for t != nil && t.Kind() == reflect.Pointer && t.Name() == "" {
		t = t.Elem()
	}
	return t
}

// DeclaringField returns the reference to the same field in the struct that declares it: a field
// of a nested or embedded struct belongs to that struct, like a struct tag. nil stays nil.
// Reading resolves both cases; adding accepts only fields promoted through embedded fields (see
// NotEmbeddedOnPath).
func DeclaringField(ref fieldsx.Ref) fieldsx.Ref {
	if ref != nil && ref.Index().IsNested() {
		chain := ref.Unnest()
		ref = chain[len(chain)-1]
	}
	return ref
}

// NotEmbeddedOnPath returns the first field on the index path of ref, before the field itself,
// that is not embedded, as a reference to it in the struct that declares it. If there is one, ref
// points to a field of a nested struct (u.Address.City), not to a field of ref.StructType() or a
// field promoted to it, so reflect.VisibleFields(ref.StructType()) does not list it. It reports
// false if all fields on the path are embedded (or ref is not nested).
func NotEmbeddedOnPath(ref fieldsx.Ref) (fieldsx.Ref, bool) {
	if ref == nil || !ref.Index().IsNested() {
		return nil, false
	}
	chain := ref.Unnest()
	for _, step := range chain[:len(chain)-1] {
		if !step.Field().Anonymous {
			return step, true
		}
	}
	return nil, false
}

// FieldOf returns the reference to the field f of structType (or of the struct a pointer type
// points to), as DeclaringField returns it. f must be got from structType: by Field, FieldByName,
// reflect.VisibleFields, etc. It reports false if structType is not a struct or f is not its
// field.
func FieldOf(structType reflect.Type, f reflect.StructField) (fieldsx.Ref, bool) {
	structType = DerefType(structType)
	if structType == nil || structType.Kind() != reflect.Struct || len(f.Index) == 0 {
		return nil, false
	}
	ref, err := fieldsx.ByIndex(structType, f.Index...)
	if err != nil || ref.Field().Name != f.Name {
		return nil, false
	}
	return DeclaringField(ref), true
}

// VisibleField is a field of reflect.VisibleFields together with the registry key of its target
// (the field in the struct that declares it).
type VisibleField struct {
	Field reflect.StructField
	Key   any
}

// visibleFields caches the result of VisibleFields: struct type -> []VisibleField.
var visibleFields sync.Map

// VisibleFields returns the fields of reflect.VisibleFields(t) with the keys of their targets, or
// nil if t is not a struct. The result is cached: the caller must not change it.
func VisibleFields(t reflect.Type) []VisibleField {
	if t == nil || t.Kind() != reflect.Struct {
		return nil
	}
	if cached, ok := visibleFields.Load(t); ok {
		return cached.([]VisibleField)
	}
	fields := reflect.VisibleFields(t)
	res := make([]VisibleField, 0, len(fields))
	for _, f := range fields {
		if ref, ok := FieldOf(t, f); ok {
			res = append(res, VisibleField{Field: f, Key: FieldKey(ref)})
		}
	}
	visibleFields.Store(t, res)
	return res
}

// MethodExprRecv returns the receiver type of the method expression methodExpr as it is written
// in the expression, and the method name. The receiver is not changed to its canonical form and
// is not resolved to the declaring type: it is User for User.Save and *User for (*User).Save,
// also when Save is promoted from an embedded struct.
// It returns an error if methodExpr is not a method expression of a named type.
func MethodExprRecv(methodExpr any) (reflect.Type, string, error) {
	_, m, err := reflectx.MethodFromExpr(methodExpr)
	if err != nil {
		return nil, "", err
	}
	// MethodFromExpr has checked that methodExpr is a function with a receiver parameter
	return reflect.TypeOf(methodExpr).In(0), m.Name, nil
}

// resolvedMethod is a result of ResolveMethod.
type resolvedMethod struct {
	recv   reflect.Type
	method reflect.Method
}

// resolvedMethods caches the result of ResolveMethod: methodKey{recv as given, name} ->
// resolvedMethod. Finding the declaring type needs several reflect and runtime calls, and
// ResolveMethod is on the read path.
var resolvedMethods sync.Map

// ResolveMethod returns the type that declares the method name of recv (see
// reflectx.DeclaringRecv), and the method as reflect describes it for that type. recv may be a
// concrete type or an interface. It reports false if recv has no such method.
func ResolveMethod(recv reflect.Type, name string) (reflect.Type, reflect.Method, bool) {
	if recv == nil {
		return nil, reflect.Method{}, false
	}
	cacheKey := methodKey{recv: recv, name: name}
	if cached, ok := resolvedMethods.Load(cacheKey); ok {
		res := cached.(resolvedMethod)
		return res.recv, res.method, true
	}
	if _, ok := recv.MethodByName(name); !ok {
		return nil, reflect.Method{}, false
	}
	declaring := reflectx.DeclaringRecv(recv, name)
	m, ok := declaring.MethodByName(name)
	if !ok {
		// should never happen: DeclaringRecv returns a type that has the method
		return nil, reflect.Method{}, false
	}
	resolvedMethods.Store(cacheKey, resolvedMethod{recv: declaring, method: m})
	return declaring, m, true
}

// MethodSetType returns the type whose method set has all methods of the type target t: *t for
// a concrete type, so that pointer-receiver methods are included, and t itself for an interface.
// It returns nil for a nil t.
func MethodSetType(t reflect.Type) reflect.Type {
	if t == nil || t.Kind() == reflect.Interface {
		return t
	}
	return reflect.PointerTo(t)
}

// SetMethod is a method of the method set of a type together with the registry key of its target
// (the method of the type that declares it).
type SetMethod struct {
	Method reflect.Method
	Key    any
}

// methodSets caches the result of MethodSet: type -> []SetMethod.
var methodSets sync.Map

// MethodSet returns the methods of MethodSetType(t) with the keys of their targets, in the order
// of reflect (sorted by name), or nil for a nil t. The result is cached: the caller must not
// change it.
func MethodSet(t reflect.Type) []SetMethod {
	setType := MethodSetType(t)
	if setType == nil {
		return nil
	}
	if cached, ok := methodSets.Load(setType); ok {
		return cached.([]SetMethod)
	}
	res := make([]SetMethod, 0, setType.NumMethod())
	for i := range setType.NumMethod() {
		m := setType.Method(i)
		if declaring, _, ok := ResolveMethod(setType, m.Name); ok {
			res = append(res, SetMethod{Method: m, Key: MethodKey(declaring, m.Name)})
		}
	}
	methodSets.Store(setType, res)
	return res
}
