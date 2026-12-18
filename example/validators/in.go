package validators

import (
	"fmt"
	"reflect"
	"slices"

	"github.com/cardinalby/go-annotate"
)

type InValidator struct {
	annotate.FieldAnnotation
	Values []any
}

func In(values ...any) InValidator {
	return InValidator{
		Values: values,
	}
}

func (v InValidator) Validate(value any) error {
	if slices.Contains(v.Values, value) {
		return nil
	}
	return fmt.Errorf("value '%v' is not in the allowed set %v", value, v.Values)
}

func (v InValidator) Introspect() (name string, params map[string]any) {
	return "in", map[string]any{
		"values": v.Values,
	}
}

// OnAddToField is called by annotate for each In(...) applied to a field. It sees the values of
// this instance, so it can check them against the field type.
func (v InValidator) OnAddToField(field reflect.StructField) error {
	if !field.Type.Comparable() {
		return fmt.Errorf("In validator can only be applied to fields of a comparable type, got %s", field.Type)
	}
	for _, value := range v.Values {
		// Validate compares with ==, so a value of another type could never match
		if reflect.TypeOf(value) != field.Type {
			return fmt.Errorf("value %#v is of type %T, but the field is of type %s", value, value, field.Type)
		}
	}
	return nil
}
