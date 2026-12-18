package validators

import (
	"fmt"
	"reflect"

	"github.com/cardinalby/go-annotate"
)

type MaxLenValidator struct {
	annotate.FieldAnnotation
	Max int
}

var _ annotate.FieldAddHook = MaxLenValidator{}

func MaxLen(max int) MaxLenValidator {
	return MaxLenValidator{
		Max: max,
	}
}

// Validate works with reflect, not with a type switch: OnAddToField accepts named types too
// (type Email string), and a type switch on string would not match them.
func (v MaxLenValidator) Validate(value any) error {
	rv := reflect.ValueOf(value)
	switch {
	case rv.Kind() == reflect.String:
		if rv.Len() > v.Max {
			return fmt.Errorf("string length %d exceeds maximum length %d", rv.Len(), v.Max)
		}
	case isByteSlice(reflect.TypeOf(value)):
		if rv.Len() > v.Max {
			return fmt.Errorf("byte slice length %d exceeds maximum length %d", rv.Len(), v.Max)
		}
	default:
		// SHOULD NOT happen due to the OnAddToField check
		return fmt.Errorf("MaxLen validator only supports string and []byte types, got %T", value)
	}
	return nil
}

func isByteSlice(t reflect.Type) bool {
	return t != nil && t.Kind() == reflect.Slice && t.Elem().Kind() == reflect.Uint8
}

func (v MaxLenValidator) Introspect() (name string, params map[string]any) {
	return "max_len", map[string]any{
		"value": v.Max,
	}
}

func (v MaxLenValidator) OnAddToField(field reflect.StructField) error {
	if field.Type.Kind() != reflect.String && !isByteSlice(field.Type) {
		return fmt.Errorf(
			"MaxLen validator can only be applied to string or []byte fields, got %s",
			field.Type,
		)
	}
	return nil
}
