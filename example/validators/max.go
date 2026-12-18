package validators

import (
	"fmt"
	"reflect"

	"github.com/cardinalby/go-annotate"
)

type MaxValidator struct {
	annotate.FieldAnnotation
	Max int
}

func Max(max int) MaxValidator {
	return MaxValidator{Max: max}
}

func (v MaxValidator) Validate(value any) (err error) {
	rValue := reflect.ValueOf(value)
	defer func() {
		// should not happen due to the OnAddToField check
		if r := recover(); r != nil {
			err = fmt.Errorf("invalid value type: %v", r)
		}
	}()
	if rValue.Int() > int64(v.Max) {
		return fmt.Errorf("value %v exceeds maximum of %d", value, v.Max)
	}
	return nil
}

func (v MaxValidator) Introspect() (name string, params map[string]any) {
	return "max", map[string]any{
		"value": v.Max,
	}
}

// OnAddToField is called by annotate for each Max(...) applied to a field. It sees the value of
// this instance, so it can check it against the field type.
func (v MaxValidator) OnAddToField(field reflect.StructField) error {
	switch field.Type.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if field.Type.OverflowInt(int64(v.Max)) {
			return fmt.Errorf("maximum %d does not fit the field type %s", v.Max, field.Type)
		}
		return nil
	default:
		return fmt.Errorf("MaxValidator can only be applied to int types, got %s", field.Type.Kind())
	}
}
