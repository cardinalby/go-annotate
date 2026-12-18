package reflectx

import (
	"fmt"
	"go/token"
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
// a bound method value such as s.Save, or if it names an unexported method of a concrete type:
// reflect does not list such methods, so there is nothing to match the code pointer against.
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
// It returns an error if several methods match: see ambiguousMethodError.
func concreteMethodFromExpr(recv reflect.Type, pc uintptr, exprType reflect.Type) (reflect.Type, reflect.Method, error) {
	var matches []reflect.Method
	for i := 0; i < recv.NumMethod(); i++ {
		if m := recv.Method(i); m.Func.Pointer() == pc {
			matches = append(matches, m)
		}
	}
	if len(matches) > 1 {
		return nil, reflect.Method{}, ambiguousMethodError(recv, exprType, matches)
	}
	if len(matches) == 1 {
		name := matches[0].Name
		canonical := CanonicalRecv(recv, name)
		cm, _ := canonical.MethodByName(name)
		return canonical, cm, nil
	}
	if fn := runtime.FuncForPC(pc); fn != nil {
		// A bound method value is compiled to a wrapper named "<method>-fm"; distinguish it from
		// a plain function for a clearer hint.
		if strings.HasSuffix(fn.Name(), "-fm") {
			return nil, reflect.Method{}, fmt.Errorf(
				"%s is a bound method value; pass a method expression like T.Method, not s.Method", exprType)
		}
		if name, ok := unexportedMethodName(recv, fn.Name()); ok {
			return nil, reflect.Method{}, fmt.Errorf(
				"%s.%s is not exported: only exported methods of concrete types can be annotated "+
					"(reflect does not list unexported methods; unexported methods of interfaces are supported)",
				recv, name)
		}
	}
	return nil, reflect.Method{}, fmt.Errorf(
		"%s is not a method of %s; pass a method expression like T.Method, not a plain function", exprType, recv)
}

// unexportedMethodName reports whether symbol, the runtime name of a function, is an unexported
// method of recv, and returns the method name. The runtime names a method "pkg/path.T.m" or
// "pkg/path.(*T).m", and a method of a generic type "pkg/path.T[...].m". This is used only to
// choose an error message, so a change of the format only makes the message less precise.
func unexportedMethodName(recv reflect.Type, symbol string) (string, bool) {
	named := recv
	if named.Kind() == reflect.Pointer {
		named = named.Elem()
	}
	if named.Name() == "" {
		return "", false
	}
	rest, ok := strings.CutPrefix(symbol, named.PkgPath()+".")
	if !ok {
		return "", false
	}
	dot := strings.LastIndex(rest, ".")
	if dot < 0 {
		return "", false
	}
	typePart, method := rest[:dot], rest[dot+1:]
	if method == "" || token.IsExported(method) {
		return "", false
	}
	typePart = strings.TrimSuffix(strings.TrimPrefix(typePart, "(*"), ")")
	if baseTypeName(typePart) != baseTypeName(named.Name()) {
		return "", false
	}
	return method, true
}

// baseTypeName returns the name of a type without its type arguments: "Box" for "Box[int]".
func baseTypeName(name string) string {
	if i := strings.IndexByte(name, '['); i >= 0 {
		return name[:i]
	}
	return name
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

// ambiguousMethodError is the error for a method expression whose code pointer matches several
// methods of recv. It happens if the toolchain merges methods with identical code into one
// function. The expression then carries nothing that tells these methods apart: the runtime
// symbol of the pointer is also the same for all of them. So it is reported as an error and
// never resolved to one of the methods by a guess.
func ambiguousMethodError(recv reflect.Type, exprType reflect.Type, matches []reflect.Method) error {
	names := make([]string, len(matches))
	for i, m := range matches {
		names[i] = m.Name
	}
	return fmt.Errorf(
		"%s matches several methods of %s (%s): this toolchain compiled them to one function, "+
			"so the method can not be identified by a method expression",
		exprType, recv, strings.Join(names, ", "))
}
