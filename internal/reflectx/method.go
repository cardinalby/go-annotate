package reflectx

import (
	"fmt"
	"reflect"
	"runtime"
	"strings"
)

// CanonicalRecv collapses a value-receiver method to its value type, so T and *T share one
// identity. Pointer-receiver methods exist only on *T and stay there.
func CanonicalRecv(recv reflect.Type, methodName string) reflect.Type {
	if recv.Kind() == reflect.Ptr {
		if _, ok := recv.Elem().MethodByName(methodName); ok {
			return recv.Elem()
		}
	}
	return recv
}

// MethodFromExpr resolves a method expression (e.g. User.Save, (*User).Delete or io.Reader.Read)
// into its canonical receiver and reflect.Method.
//
// For a concrete receiver it matches the expression's code pointer against the receiver's method
// set: reliable and free of name parsing. Interface methods have an invalid Func and so no code
// pointer to match, so for an interface receiver it recovers the name from the runtime symbol and
// re-verifies it against the interface's method set; a future change to the runtime name format
// therefore degrades to an error, never a wrong result.
//
// It returns an error if expr is not a method expression of a named type, e.g. a plain function or
// a bound method value such as s.Save.
func MethodFromExpr(expr any) (reflect.Type, reflect.Method, error) {
	v := reflect.ValueOf(expr)
	if v.Kind() != reflect.Func {
		return nil, reflect.Method{}, fmt.Errorf("expected a method expression like T.Method, got %T", expr)
	}
	if v.Type().NumIn() == 0 {
		return nil, reflect.Method{}, fmt.Errorf(
			"%s has no receiver parameter; pass a method expression like T.Method, not a bound value like s.Method",
			v.Type())
	}
	recv, pc := v.Type().In(0), v.Pointer()

	if recv.Kind() == reflect.Interface {
		return interfaceMethodFromExpr(recv, pc, v.Type())
	}
	return concreteMethodFromExpr(recv, pc, v.Type())
}

// concreteMethodFromExpr matches the expression's code pointer against recv's method set.
func concreteMethodFromExpr(recv reflect.Type, pc uintptr, exprType reflect.Type) (reflect.Type, reflect.Method, error) {
	for i := 0; i < recv.NumMethod(); i++ {
		if m := recv.Method(i); m.Func.Pointer() == pc {
			canonical := CanonicalRecv(recv, m.Name)
			cm, _ := canonical.MethodByName(m.Name)
			return canonical, cm, nil
		}
	}
	// A bound method value is compiled to a wrapper named "<method>-fm"; distinguish it from a
	// plain function for a clearer hint.
	if fn := runtime.FuncForPC(pc); fn != nil && strings.HasSuffix(fn.Name(), "-fm") {
		return nil, reflect.Method{}, fmt.Errorf(
			"%s is a bound method value; pass a method expression like T.Method, not s.Method", exprType)
	}
	return nil, reflect.Method{}, fmt.Errorf(
		"%s is not a method of %s; pass a method expression like T.Method, not a plain function", exprType, recv)
}

// interfaceMethodFromExpr recovers the method name from the runtime symbol and verifies it against
// recv's method set. recv is already canonical: interfaces have no value/pointer split.
func interfaceMethodFromExpr(recv reflect.Type, pc uintptr, exprType reflect.Type) (reflect.Type, reflect.Method, error) {
	var name string
	if fn := runtime.FuncForPC(pc); fn != nil {
		full := fn.Name()
		name = full[strings.LastIndex(full, ".")+1:]
	}
	m, ok := recv.MethodByName(name)
	if !ok {
		return nil, reflect.Method{}, fmt.Errorf(
			"%s does not name a method of interface %s; pass an interface method expression like I.Method",
			exprType, recv)
	}
	return recv, m, nil
}
