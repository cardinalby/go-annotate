package reflectx

import "reflect"

// TypeIs returns true if t is the same type as target or if target is an interface and t implements it.
func TypeIs(t reflect.Type, target reflect.Type) bool {
	return t == target || (target.Kind() == reflect.Interface && t.Implements(target))
}
