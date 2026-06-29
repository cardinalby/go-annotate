package validators

import (
	"fmt"
	"reflect"

	"cardinalby/go-annotate"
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
		// should not happen due to ValidateField config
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

func (v MaxValidator) AnnotationConfig() annotate.AnnotationConfig {
	return annotate.AnnotationConfig{
		ValidateField: func(field reflect.StructField) error {
			switch field.Type.Kind() {
			case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
				return nil
			default:
				return fmt.Errorf("MaxValidator can only be applied to int types, got %s", field.Type.Kind())
			}
		},
	}
}
